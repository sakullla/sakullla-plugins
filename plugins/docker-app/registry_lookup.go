package dockerapp

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/netip"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const (
	registryMirrorInfoFormat   = "{{json .RegistryConfig.Mirrors}}"
	registryMirrorInfoTimeout  = 5 * time.Second
	registryMirrorCacheTTL     = 10 * time.Minute
	registryMirrorFailCacheTTL = 2 * time.Minute
	registryLookupTimeout      = 25 * time.Second
)

type mirrorLookupFlight struct {
	done    chan struct{}
	mirrors []*url.URL
	err     error
}

func cloneURLSlice(items []*url.URL) []*url.URL {
	if len(items) == 0 {
		return nil
	}
	copied := make([]*url.URL, len(items))
	for i, item := range items {
		if item == nil {
			continue
		}
		dup := *item
		copied[i] = &dup
	}
	return copied
}

// Use the Agent daemon's effective mirrors, cached with a 10m TTL and
// singleflight deduplication so concurrent tag lookups do not trigger repeated
// `docker info` calls under high latency.
func (controller *Controller) dockerRegistryMirrors(ctx context.Context) ([]*url.URL, error) {
	now := controller.runtimeClock()
	controller.mirrorMu.Lock()
	if !controller.mirrorCacheAt.IsZero() {
		if controller.mirrorCacheOK && now.Sub(controller.mirrorCacheAt) < registryMirrorCacheTTL {
			cached := cloneURLSlice(controller.mirrorCache)
			controller.mirrorMu.Unlock()
			return cached, nil
		}
		if !controller.mirrorCacheOK && now.Sub(controller.mirrorCacheAt) < registryMirrorFailCacheTTL {
			cachedErr := controller.mirrorCacheErr
			controller.mirrorMu.Unlock()
			return nil, cachedErr
		}
	}
	if flight := controller.mirrorInFlight; flight != nil {
		controller.mirrorMu.Unlock()
		select {
		case <-flight.done:
			return cloneURLSlice(flight.mirrors), flight.err
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
	flight := &mirrorLookupFlight{done: make(chan struct{})}
	controller.mirrorInFlight = flight
	controller.mirrorMu.Unlock()

	go func() {
		probeCtx, cancel := context.WithTimeout(context.Background(), registryMirrorInfoTimeout)
		defer cancel()
		mirrors, err := controller.probeDockerRegistryMirrors(probeCtx)
		checkedAt := controller.runtimeClock()
		flight.mirrors = cloneURLSlice(mirrors)
		flight.err = err

		controller.mirrorMu.Lock()
		if err == nil {
			controller.mirrorCache = cloneURLSlice(mirrors)
			controller.mirrorCacheOK = true
			controller.mirrorCacheErr = nil
			controller.mirrorCacheAt = checkedAt
		} else {
			controller.mirrorCache = nil
			controller.mirrorCacheOK = false
			controller.mirrorCacheErr = err
			controller.mirrorCacheAt = checkedAt
		}
		if controller.mirrorInFlight == flight {
			controller.mirrorInFlight = nil
		}
		controller.mirrorMu.Unlock()
		close(flight.done)
	}()

	select {
	case <-flight.done:
		return cloneURLSlice(flight.mirrors), flight.err
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func (controller *Controller) probeDockerRegistryMirrors(ctx context.Context) ([]*url.URL, error) {
	output, err := controller.runCommand(ctx, "", "docker", "info", "--format", registryMirrorInfoFormat)
	if err != nil {
		return nil, errors.New("Docker registry mirrors are unavailable")
	}
	var configured []string
	if json.Unmarshal(bytes.TrimSpace(output), &configured) != nil {
		return nil, errors.New("Docker registry mirror response is invalid")
	}
	seen := map[string]bool{}
	var result []*url.URL
	for _, raw := range configured {
		endpoint, err := url.Parse(strings.TrimSpace(raw))
		if err != nil || endpoint.Host == "" || endpoint.User != nil || endpoint.RawQuery != "" || endpoint.Fragment != "" || (endpoint.Scheme != "https" && endpoint.Scheme != "http") {
			return nil, errors.New("Docker registry mirror endpoint is invalid")
		}
		endpoint.Path = strings.TrimRight(endpoint.Path, "/")
		if seen[endpoint.String()] {
			continue
		}
		seen[endpoint.String()] = true
		result = append(result, endpoint)
		if len(result) == 4 {
			break
		}
	}
	return result, nil
}

func mirrorEndpoint(base *url.URL, path string) *url.URL {
	endpoint := *base
	endpoint.Path = strings.TrimRight(base.Path, "/") + path
	endpoint.RawPath = ""
	return &endpoint
}

func fetchRegistryDocument(ctx context.Context, endpoint *url.URL, accept string) ([]byte, http.Header, error) {
	return fetchRegistryDocumentWithToken(ctx, endpoint, accept, "")
}

type registryHTTPStatus int

func (status registryHTTPStatus) Error() string {
	return fmt.Sprintf("registry lookup failed: %d", status)
}

func fetchRegistryDocumentWithToken(ctx context.Context, endpoint *url.URL, accept, token string) ([]byte, http.Header, error) {
	data, headers, err := fetchRegistryDocumentOnce(ctx, endpoint, accept, token)
	if err == nil || !shouldRetryRegistryLookup(ctx, err) {
		return data, headers, err
	}
	timer := time.NewTimer(500 * time.Millisecond)
	select {
	case <-ctx.Done():
		timer.Stop()
		return nil, headers, err
	case <-timer.C:
	}
	return fetchRegistryDocumentOnce(ctx, endpoint, accept, token)
}

func shouldRetryRegistryLookup(ctx context.Context, err error) bool {
	if err == nil || !hasRemainingRetryBudget(ctx, 4*time.Second) {
		return false
	}
	var status registryHTTPStatus
	if errors.As(err, &status) {
		return status == http.StatusBadGateway || status == http.StatusServiceUnavailable || status == http.StatusGatewayTimeout
	}
	return true
}

func fetchRegistryDocumentOnce(ctx context.Context, endpoint *url.URL, accept, token string) ([]byte, http.Header, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint.String(), nil)
	if err != nil {
		return nil, nil, err
	}
	request.Header.Set("Accept", accept)
	if token != "" {
		request.Header.Set("Authorization", "Bearer "+token)
	}
	client := imageTagHTTPClient
	if client == nil {
		client = http.DefaultClient
	}
	if token != "" {
		scoped := *client
		scoped.CheckRedirect = func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		}
		client = &scoped
	}
	response, err := client.Do(request)
	if err != nil {
		return nil, nil, err
	}
	defer response.Body.Close()
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return nil, response.Header.Clone(), registryHTTPStatus(response.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(response.Body, MaxConfigBytes+1))
	if err != nil || len(data) > MaxConfigBytes {
		return nil, nil, errors.New("registry response exceeds the read budget")
	}
	return data, response.Header, nil
}

type bearerChallenge struct {
	Realm   string
	Service string
	Scope   string
}

// parseBearerChallenge extracts realm, service, and scope from RFC 6750 / OCI
// Distribution WWW-Authenticate headers (e.g. Bearer realm="...",service="...",scope="...").
func parseBearerChallenge(headerValues []string) (bearerChallenge, bool) {
	for _, rawHeader := range headerValues {
		if challenge, ok := parseBearerChallengeValue(rawHeader); ok {
			return challenge, true
		}
	}
	return bearerChallenge{}, false
}

func parseBearerChallengeValue(header string) (bearerChallenge, bool) {
	s := strings.TrimSpace(header)
	for len(s) > 0 {
		// Find "Bearer" scheme token at start or after a comma separator.
		idx := findBearerScheme(s)
		if idx < 0 {
			return bearerChallenge{}, false
		}
		rest := strings.TrimSpace(s[idx+len("bearer"):])
		var challenge bearerChallenge
		for len(rest) > 0 {
			// Skip leading whitespace/commas.
			rest = strings.TrimLeft(rest, " \t,")
			if len(rest) == 0 {
				break
			}
			// Read parameter name up to '=' or whitespace.
			eq := strings.IndexByte(rest, '=')
			if eq <= 0 {
				break
			}
			key := strings.TrimSpace(rest[:eq])
			// If key contains whitespace, we've entered another auth scheme.
			if strings.ContainsAny(key, " \t") {
				break
			}
			rest = strings.TrimSpace(rest[eq+1:])
			var value string
			if len(rest) > 0 && rest[0] == '"' {
				rest = rest[1:]
				var buf strings.Builder
				escaped := false
				closed := false
				for i := 0; i < len(rest); i++ {
					ch := rest[i]
					if escaped {
						buf.WriteByte(ch)
						escaped = false
						continue
					}
					if ch == '\\' {
						escaped = true
						continue
					}
					if ch == '"' {
						rest = rest[i+1:]
						closed = true
						break
					}
					buf.WriteByte(ch)
				}
				if !closed {
					rest = ""
				}
				value = buf.String()
			} else {
				end := strings.IndexAny(rest, ", \t")
				if end < 0 {
					value = rest
					rest = ""
				} else {
					value = rest[:end]
					rest = rest[end:]
				}
			}
			switch strings.ToLower(key) {
			case "realm":
				challenge.Realm = strings.TrimSpace(value)
			case "service":
				challenge.Service = strings.TrimSpace(value)
			case "scope":
				challenge.Scope = strings.TrimSpace(value)
			}
		}
		if challenge.Realm != "" {
			return challenge, true
		}
		s = rest
	}
	return bearerChallenge{}, false
}

func findBearerScheme(header string) int {
	lower := strings.ToLower(header)
	offset := 0
	for offset < len(lower) {
		pos := strings.Index(lower[offset:], "bearer")
		if pos < 0 {
			return -1
		}
		idx := offset + pos
		after := idx + len("bearer")
		validBefore := idx == 0 || lower[idx-1] == ',' || lower[idx-1] == ' ' || lower[idx-1] == '\t'
		validAfter := after < len(lower) && (lower[after] == ' ' || lower[after] == '\t')
		if validBefore && validAfter {
			return idx
		}
		offset = after
	}
	return -1
}

func resolveBearerTokenURL(endpoint *url.URL, challenge bearerChallenge, repository string) (*url.URL, error) {
	realmURL, err := url.Parse(strings.TrimSpace(challenge.Realm))
	if err != nil || realmURL.Host == "" || realmURL.User != nil || realmURL.Fragment != "" {
		return nil, errors.New("registry auth realm is invalid")
	}
	if realmURL.Scheme != "https" && realmURL.Scheme != "http" {
		return nil, errors.New("registry auth realm scheme is invalid")
	}
	if endpoint != nil && endpoint.Scheme == "https" && realmURL.Scheme != "https" {
		return nil, errors.New("registry auth realm downgraded transport security")
	}
	if endpoint != nil && !strings.EqualFold(realmURL.Hostname(), endpoint.Hostname()) {
		if !isLocalTestHost(endpoint.Hostname()) && isRestrictedAuthHost(realmURL.Hostname()) {
			return nil, errors.New("registry auth realm host is not allowed")
		}
	}
	query := realmURL.Query()
	if challenge.Service != "" {
		query.Set("service", challenge.Service)
	}
	scope := strings.TrimSpace(challenge.Scope)
	if scope == "" && strings.TrimSpace(repository) != "" {
		scope = "repository:" + repository + ":pull"
	}
	if scope != "" {
		query.Set("scope", scope)
	}
	realmURL.RawQuery = query.Encode()
	return realmURL, nil
}

func isLocalTestHost(host string) bool {
	h := strings.ToLower(strings.TrimSpace(host))
	if h == "localhost" {
		return true
	}
	if addr, err := netip.ParseAddr(h); err == nil {
		return addr.IsLoopback()
	}
	return false
}

func isRestrictedAuthHost(host string) bool {
	h := strings.ToLower(strings.TrimSpace(host))
	if h == "" || h == "localhost" || strings.HasSuffix(h, ".localhost") || strings.HasSuffix(h, ".local") {
		return true
	}
	if addr, err := netip.ParseAddr(h); err == nil {
		addr = addr.Unmap()
		return addr.IsLoopback() || addr.IsPrivate() || addr.IsLinkLocalUnicast() || addr.IsLinkLocalMulticast() || addr.IsUnspecified()
	}
	return false
}

func fetchOCIBearerToken(ctx context.Context, endpoint *url.URL, headers http.Header, registry, repository string) (string, error) {
	var tokenURL *url.URL
	if headers != nil {
		if challenge, ok := parseBearerChallenge(headers.Values("WWW-Authenticate")); ok {
			resolved, err := resolveBearerTokenURL(endpoint, challenge, repository)
			if err != nil {
				return "", err
			}
			tokenURL = resolved
		}
	}
	if tokenURL == nil && registry == "ghcr.io" && endpoint != nil {
		tokenURL = &url.URL{Scheme: endpoint.Scheme, Host: endpoint.Host, Path: "/token"}
		tokenURL.RawQuery = url.Values{"service": {"ghcr.io"}, "scope": {"repository:" + repository + ":pull"}}.Encode()
	}
	if tokenURL == nil {
		return "", registryHTTPStatus(http.StatusUnauthorized)
	}
	payload, _, err := fetchRegistryDocument(ctx, tokenURL, "application/json")
	if err != nil {
		return "", err
	}
	var credentials struct {
		Token       string `json:"token"`
		AccessToken string `json:"access_token"`
	}
	if json.Unmarshal(payload, &credentials) != nil {
		return "", errors.New("registry token response is invalid")
	}
	token := strings.TrimSpace(credentials.Token)
	if token == "" {
		token = strings.TrimSpace(credentials.AccessToken)
	}
	if token == "" {
		return "", errors.New("registry token response is invalid")
	}
	return token, nil
}

func fetchOCIDocument(ctx context.Context, endpoint *url.URL, accept, registry, repository string) ([]byte, http.Header, error) {
	data, headers, err := fetchRegistryDocumentWithToken(ctx, endpoint, accept, "")
	if err != registryHTTPStatus(http.StatusUnauthorized) {
		return data, headers, err
	}
	token, tokenErr := fetchOCIBearerToken(ctx, endpoint, headers, registry, repository)
	if tokenErr != nil {
		return nil, headers, tokenErr
	}
	return fetchRegistryDocumentWithToken(ctx, endpoint, accept, token)
}

// listMirrorTagEntries reads the tags of one repository from the configured
// mirror. The standard distribution endpoint answers first because every
// registry mirror serves it; the accelerator-sources catalog answers next and
// also publishes the digest of each tag.
func listMirrorTagEntries(ctx context.Context, mirror *url.URL, repository string) ([]ImageTagEntry, error) {
	endpoint := mirrorEndpoint(mirror, "/v2/"+repository+"/tags/list")
	if entries, err := listOCITagPages(ctx, endpoint, "", repository); err == nil {
		return entries, nil
	}
	// accelerator-sources serves Docker Hub's catalog separately from its
	// distribution API. Keep pagination on that mirror, even when Hub's JSON
	// contains an absolute next-page URL pointing back to hub.docker.com.
	endpoint = mirrorEndpoint(mirror, "/api/tags")
	endpoint.RawQuery = url.Values{"image": {repository}, "page_size": {strconv.Itoa(maxListedTags)}, "page": {"1"}}.Encode()
	return listMirrorTagPages(ctx, endpoint, true)
}

func listMirrorTagPages(ctx context.Context, endpoint *url.URL, catalog bool) ([]ImageTagEntry, error) {
	return listTagPages(ctx, endpoint, catalog, fetchRegistryDocument)
}

func listTagPages(ctx context.Context, endpoint *url.URL, catalog bool, fetch func(context.Context, *url.URL, string) ([]byte, http.Header, error)) ([]ImageTagEntry, error) {
	seenPages, seenTags := map[string]bool{}, map[string]bool{}
	entries := make([]ImageTagEntry, 0, 32)
	for len(entries) < maxListedTags && len(seenPages) < maxListedTags {
		if seenPages[endpoint.String()] {
			return nil, errors.New("registry tag pagination repeated a page")
		}
		seenPages[endpoint.String()] = true
		data, headers, err := fetch(ctx, endpoint, "application/json")
		if err != nil {
			// A later page can time out or be refused after earlier tags were
			// read. Keep those tags. An alphabetical page whose maximum is
			// older than the running tag is not offered as an upgrade.
			if len(entries) > 0 {
				return entries, nil
			}
			return nil, err
		}
		var page struct {
			Tags    json.RawMessage     `json:"tags"`
			Results []registryTagResult `json:"results"`
			Next    string              `json:"next"`
		}
		if json.Unmarshal(data, &page) != nil || (!catalog && page.Tags == nil) || (catalog && page.Results == nil) {
			return nil, errors.New("registry tags payload is invalid")
		}
		var names []string
		if catalog {
			for _, item := range page.Results {
				names = append(names, item.Name)
			}
		} else if json.Unmarshal(page.Tags, &names) != nil {
			return nil, errors.New("registry tags payload is invalid")
		}
		for _, name := range names {
			name = strings.TrimSpace(name)
			if name == "" || seenTags[name] || len(entries) >= maxListedTags {
				continue
			}
			seenTags[name] = true
			entry := ImageTagEntry{Tag: name}
			if catalog {
				for _, item := range page.Results {
					if strings.TrimSpace(item.Name) != name {
						continue
					}
					entry.Digest = imageDigestValue(item.Digest)
					entry.UpdatedAt = strings.TrimSpace(item.LastUpdated)
					break
				}
			}
			entries = append(entries, entry)
		}
		if len(entries) >= maxListedTags {
			return entries, nil
		}
		if catalog {
			if page.Next == "" {
				return entries, nil
			}
			next, err := url.Parse(page.Next)
			if err != nil {
				return nil, errors.New("registry catalog pagination is invalid")
			}
			number, err := strconv.Atoi(next.Query().Get("page"))
			if err != nil || number < 1 || number > 10000 {
				return nil, errors.New("registry catalog pagination is invalid")
			}
			query := endpoint.Query()
			query.Set("page", strconv.Itoa(number))
			endpoint.RawQuery = query.Encode()
			continue
		}
		link := headers.Get("Link")
		if link == "" {
			return entries, nil
		}
		left, right := strings.Index(link, "<"), strings.Index(link, ">")
		if left < 0 || right <= left || !strings.Contains(link[right:], `rel="next"`) {
			return nil, errors.New("registry tag pagination is invalid")
		}
		next, err := endpoint.Parse(link[left+1 : right])
		if err != nil || next.Scheme != endpoint.Scheme || next.Host != endpoint.Host || next.Path != endpoint.Path || next.User != nil {
			return nil, errors.New("registry tag pagination left its repository")
		}
		endpoint = next
	}
	return entries, nil
}

// listOCITagPages lists tags from any OCI Distribution / Docker v2 registry,
// negotiating anonymous pull tokens automatically upon 401 WWW-Authenticate: Bearer.
func listOCITagPages(ctx context.Context, endpoint *url.URL, registry, repository string) ([]ImageTagEntry, error) {
	var token string
	return listTagPages(ctx, endpoint, false, func(ctx context.Context, page *url.URL, accept string) ([]byte, http.Header, error) {
		data, headers, err := fetchRegistryDocumentWithToken(ctx, page, accept, token)
		if err != registryHTTPStatus(http.StatusUnauthorized) {
			return data, headers, err
		}
		nextToken, tokenErr := fetchOCIBearerToken(ctx, page, headers, registry, repository)
		if tokenErr != nil || nextToken == "" || nextToken == token {
			if tokenErr != nil {
				return nil, nil, tokenErr
			}
			return nil, nil, err
		}
		token = nextToken
		return fetchRegistryDocumentWithToken(ctx, page, accept, token)
	})
}

// registryTagResult is one entry of a Docker Hub tag catalog page.
type registryTagResult struct {
	Name        string `json:"name"`
	Digest      string `json:"digest"`
	LastUpdated string `json:"last_updated"`
}

func mirrorImageDigest(ctx context.Context, mirror *url.URL, image, repository, current, arch string) (string, error) {
	reference := extractDockerTag(image)
	if reference == "" || !strings.Contains(image[strings.LastIndex(image, "/")+1:], ":") {
		reference = "latest"
	}
	if _, digest, ok := strings.Cut(image, "@"); ok {
		reference = digest
	}
	endpoint := mirrorEndpoint(mirror, "/v2/"+repository+"/manifests/"+reference)
	data, headers, err := fetchOCIDocument(ctx, endpoint, registryManifestAccept, "", repository)
	if err != nil {
		return "", err
	}
	var manifest struct {
		SchemaVersion int             `json:"schemaVersion"`
		Manifests     json.RawMessage `json:"manifests"`
		Config        json.RawMessage `json:"config"`
	}
	if json.Unmarshal(data, &manifest) != nil || manifest.SchemaVersion != 2 || (manifest.Manifests == nil && manifest.Config == nil) {
		return "", errors.New("registry manifest is invalid")
	}
	digest := fmt.Sprintf("sha256:%x", sha256.Sum256(data))
	if supplied := headers.Get("Docker-Content-Digest"); supplied != "" && supplied != digest {
		return "", errors.New("registry manifest digest does not match its body")
	}
	return resolveRegistryDigest(current, digest, parseRegistryPlatforms(data), arch), nil
}

// mirrorIndexDigest returns the manifest digest a mirror publishes for a
// reference. Unlike mirrorImageDigest it does not compare the reference to a
// locally installed image, so it also works for a tag the node never pulled.
func mirrorIndexDigest(ctx context.Context, mirror *url.URL, image, repository string) (string, error) {
	reference := extractDockerTag(image)
	if reference == "" || !strings.Contains(image[strings.LastIndex(image, "/")+1:], ":") {
		reference = "latest"
	}
	if _, digest, ok := strings.Cut(image, "@"); ok {
		reference = digest
	}
	endpoint := mirrorEndpoint(mirror, "/v2/"+repository+"/manifests/"+reference)
	data, headers, err := fetchOCIDocument(ctx, endpoint, registryManifestAccept, "", repository)
	if err != nil {
		return "", err
	}
	digest := fmt.Sprintf("sha256:%x", sha256.Sum256(data))
	if supplied := headers.Get("Docker-Content-Digest"); supplied != "" && supplied != digest {
		return "", errors.New("registry manifest digest does not match its body")
	}
	return digest, nil
}

// registryManifestAccept asks a registry for the widest set of manifest
// flavours so an image index is preferred over a single platform manifest.
const registryManifestAccept = "application/vnd.oci.image.index.v1+json, application/vnd.docker.distribution.manifest.list.v2+json, application/vnd.oci.image.manifest.v1+json, application/vnd.docker.distribution.manifest.v2+json"
