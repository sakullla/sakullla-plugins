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
	"net/url"
	"strconv"
	"strings"
	"time"
)

const registryMirrorInfoFormat = "{{json .RegistryConfig.Mirrors}}"
const registryLookupTimeout = 8 * time.Second

// Use the Agent daemon's effective mirrors. The plugin's registry_mirror
// setting is only an installation hint and may not match the running daemon.
func (controller *Controller) dockerRegistryMirrors(ctx context.Context) ([]*url.URL, error) {
	probeCtx, cancel := context.WithTimeout(ctx, time.Second)
	defer cancel()
	output, err := controller.runCommand(probeCtx, "", "docker", "info", "--format", registryMirrorInfoFormat)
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
		return nil, nil, registryHTTPStatus(response.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(response.Body, MaxConfigBytes+1))
	if err != nil || len(data) > MaxConfigBytes {
		return nil, nil, errors.New("registry response exceeds the read budget")
	}
	return data, response.Header, nil
}

// listMirrorTagEntries reads the tags of one repository from the configured
// mirror. The standard distribution endpoint answers first because every
// registry mirror serves it; the accelerator-sources catalog answers next and
// also publishes the digest of each tag.
func listMirrorTagEntries(ctx context.Context, mirror *url.URL, repository string) ([]ImageTagEntry, error) {
	endpoint := mirrorEndpoint(mirror, "/v2/"+repository+"/tags/list")
	if entries, err := listMirrorTagPages(ctx, endpoint, false); err == nil {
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

func listGHCRTagPages(ctx context.Context, endpoint *url.URL, repository string) ([]ImageTagEntry, error) {
	var token string
	return listTagPages(ctx, endpoint, false, func(ctx context.Context, page *url.URL, accept string) ([]byte, http.Header, error) {
		data, headers, err := fetchRegistryDocumentWithToken(ctx, page, accept, token)
		if err != registryHTTPStatus(http.StatusUnauthorized) || token != "" {
			return data, headers, err
		}
		tokenURL := &url.URL{Scheme: endpoint.Scheme, Host: endpoint.Host, Path: "/token"}
		tokenURL.RawQuery = url.Values{"service": {"ghcr.io"}, "scope": {"repository:" + repository + ":pull"}}.Encode()
		payload, _, err := fetchRegistryDocument(ctx, tokenURL, "application/json")
		if err != nil {
			return nil, nil, err
		}
		var credentials struct {
			Token string `json:"token"`
		}
		if json.Unmarshal(payload, &credentials) != nil || strings.TrimSpace(credentials.Token) == "" {
			return nil, nil, errors.New("registry token response is invalid")
		}
		token = credentials.Token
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
	data, headers, err := fetchRegistryDocument(ctx, endpoint, "application/vnd.oci.image.index.v1+json, application/vnd.docker.distribution.manifest.list.v2+json, application/vnd.oci.image.manifest.v1+json, application/vnd.docker.distribution.manifest.v2+json")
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
	data, headers, err := fetchRegistryDocument(ctx, endpoint, registryManifestAccept)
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
