// Package sourceproxy provides the GitHub, Hugging Face, npm, PyPI, Go Proxy,
// and Cargo acceleration routes owned by accelerator-sources.
package sourceproxy

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"net/url"
	"os"
	"path"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/sakullla/sakullla-plugins/plugins/accelerator-sources/internal/streaming"
	"github.com/sakullla/sakullla-plugins/plugins/accelerator-sources/internal/upstream"
)

const (
	maxRedirects     = 5
	maxScriptBytes   = 4 << 20
	maxMetadataBytes = 16 << 20
	maxGitBodyBytes  = 32 << 20
	metadataCacheTTL = 60 * time.Second
	metadataCacheSWR = 30 * time.Second
	metadataCacheSIE = 2 * time.Minute
)

var scriptURLPattern = regexp.MustCompile(`https://(?:(?:www\.)?github\.com|api\.github\.com|codeload\.github\.com|raw\.githubusercontent\.com|gist\.github\.com|gist\.githubusercontent\.com|objects\.githubusercontent\.com|release-assets\.githubusercontent\.com|github\.githubassets\.com|(?:www\.)?huggingface\.co|hf\.co|registry\.npmjs\.org|pypi\.org|files\.pythonhosted\.org|proxy\.golang\.org|sum\.golang\.org|index\.crates\.io|static\.crates\.io)/[^\s"'<>]+`)

type Options struct {
	Upstream             *upstream.Manager
	Targets              map[string]*url.URL
	AllowHTTP            bool
	AllowPrivate         bool
	AllowAuthPassthrough bool
}

type Handler struct {
	upstream             *upstream.Manager
	targets              map[string]*url.URL
	allowHTTP            bool
	allowPrivate         bool
	allowAuthPassthrough bool
}

func NewHandler(options Options) (*Handler, error) {
	if options.Upstream == nil {
		return nil, errors.New("source proxy requires shared upstream manager")
	}
	targets := defaultTargets()
	if options.Targets != nil {
		targets = make(map[string]*url.URL, len(options.Targets))
		for host, target := range options.Targets {
			if target == nil || target.Hostname() == "" || (target.Scheme != "https" && !(options.AllowHTTP && target.Scheme == "http")) {
				return nil, errors.New("invalid source proxy target")
			}
			clone := *target
			targets[strings.ToLower(host)] = &clone
		}
	}
	return &Handler{
		upstream:             options.Upstream,
		targets:              targets,
		allowHTTP:            options.AllowHTTP,
		allowPrivate:         options.AllowPrivate,
		allowAuthPassthrough: options.AllowAuthPassthrough,
	}, nil
}

func defaultTargets() map[string]*url.URL {
	hosts := []string{
		"github.com",
		"api.github.com",
		"codeload.github.com",
		"raw.githubusercontent.com",
		"gist.github.com",
		"gist.githubusercontent.com",
		"objects.githubusercontent.com",
		"release-assets.githubusercontent.com",
		"github.githubassets.com",
		"huggingface.co",
		"registry.npmjs.org",
		"pypi.org",
		"files.pythonhosted.org",
		"proxy.golang.org",
		"sum.golang.org",
		"index.crates.io",
		"static.crates.io",
	}
	targets := make(map[string]*url.URL, len(hosts))
	for _, host := range hosts {
		targets[host] = &url.URL{Scheme: "https", Host: host}
	}
	return targets
}

func (handler *Handler) TargetURL(host string) (*url.URL, bool) {
	target, ok := handler.targets[strings.ToLower(host)]
	if !ok || target == nil {
		return nil, false
	}
	clone := *target
	return &clone, true
}

func (handler *Handler) ServeHTTP(writer http.ResponseWriter, request *http.Request) {
	target, class, host, err := handler.resolve(request.URL)
	if err != nil {
		writeError(writer, http.StatusBadRequest, "unsupported source target")
		return
	}
	if request.Method != http.MethodGet && request.Method != http.MethodHead && !allowedPostPath(class, target.Path, request.Method) {
		writer.Header().Set("Allow", "GET, HEAD")
		writeError(writer, http.StatusMethodNotAllowed, "unsupported source method")
		return
	}
	clientAuth := ""
	if handler.allowAuthPassthrough {
		clientAuth = strings.TrimSpace(request.Header.Get("Authorization"))
	}
	isScript := (class == "github" || class == "huggingface") && (request.Method == http.MethodGet || request.Method == http.MethodHead) && (strings.EqualFold(path.Ext(target.Path), ".sh") || strings.EqualFold(path.Ext(target.Path), ".ps1"))
	var authority *url.URL
	if isScript {
		authority, err = ExternalAuthority(request)
		if err != nil {
			writeError(writer, http.StatusBadRequest, "trusted external authority is required for script rewriting")
			return
		}
	} else {
		authority, _ = ExternalAuthority(request)
	}

	metaKind := metadataRewriteKind(class, host, target.Path, request.Method)
	if metaKind != "" {
		handler.serveMetadata(writer, request, target, class, metaKind, authority, clientAuth)
		return
	}

	response, err := handler.follow(request, target, class, isScript, false, clientAuth)
	if err != nil {
		writeError(writer, http.StatusBadGateway, "source upstream request failed")
		return
	}
	defer response.Body.Close()
	if isScript && response.StatusCode >= 200 && response.StatusCode < 300 {
		handler.serveScript(writer, request.Method, response, authority)
		return
	}
	copyHeaders(writer.Header(), response.Header)
	writer.WriteHeader(response.StatusCode)
	if request.Method != http.MethodHead {
		if _, err := streaming.Copy(writer, response.Body, streaming.CopyOptions{ExpectedLength: response.ContentLength, Flush: streaming.FlushFunc(writer)}); err != nil {
			panic(http.ErrAbortHandler)
		}
	}
}

func allowedPostPath(class, targetPath, method string) bool {
	if method != http.MethodPost {
		return false
	}
	if class != "github" && class != "huggingface" {
		return false
	}
	return strings.HasSuffix(targetPath, "/git-upload-pack") || strings.HasSuffix(targetPath, "/info/lfs/objects/batch")
}

func metadataRewriteKind(class, host, targetPath, method string) string {
	if method != http.MethodGet {
		return ""
	}
	switch {
	case class == "npm" && !strings.HasSuffix(strings.ToLower(targetPath), ".tgz"):
		return "npm"
	case host == "pypi.org" && (targetPath == "/simple" || strings.HasPrefix(targetPath, "/simple/")):
		return "pypi-simple"
	case host == "index.crates.io" && (targetPath == "/config.json" || strings.HasSuffix(targetPath, "/config.json")):
		return "cargo-config"
	default:
		return ""
	}
}

func (handler *Handler) serveMetadata(writer http.ResponseWriter, request *http.Request, target *url.URL, class, metaKind string, authority *url.URL, clientAuth string) {
	conditional := request.Header.Get("If-None-Match") != "" || request.Header.Get("If-Modified-Since") != ""
	allowCache := clientAuth == "" && !conditional && request.Header.Get("Range") == ""

	if allowCache {
		authorityKey := ""
		if authority != nil {
			authorityKey = authority.String()
		}
		cacheKey := strings.Join([]string{
			"sourceproxy",
			metaKind,
			request.URL.EscapedPath(),
			target.RawQuery,
			authorityKey,
			request.Header.Get("Accept"),
			strconv.FormatBool(handler.allowHTTP),
			strconv.FormatBool(handler.allowPrivate),
		}, "\x00")
		entry, err := handler.upstream.Metadata().GetOrLoad(request.Context(), cacheKey, func(ctx context.Context) (upstream.Loaded[upstream.MetadataEntry], error) {
			reqCopy := request.Clone(ctx)
			entry, cacheable, loadErr := handler.fetchMetadataEntry(reqCopy, target, class, metaKind, authority, "")
			if loadErr != nil {
				return upstream.Loaded[upstream.MetadataEntry]{}, loadErr
			}
			ttl := metadataCacheTTL
			swr := metadataCacheSWR
			sie := metadataCacheSIE
			if !cacheable {
				ttl, swr, sie = 0, 0, 0
			}
			return upstream.Loaded[upstream.MetadataEntry]{
				Value:                entry,
				Size:                 int64(len(entry.Body) + headerSize(entry.Header)),
				TTL:                  ttl,
				StaleWhileRevalidate: swr,
				StaleIfError:         sie,
			}, nil
		})
		if err != nil {
			writeError(writer, http.StatusBadGateway, "source upstream request failed")
			return
		}
		writeMetadataEntry(writer, entry)
		return
	}

	entry, _, err := handler.fetchMetadataEntry(request, target, class, metaKind, authority, clientAuth)
	if err != nil {
		writeError(writer, http.StatusBadGateway, "source upstream request failed")
		return
	}
	writeMetadataEntry(writer, entry)
}

func (handler *Handler) fetchMetadataEntry(request *http.Request, target *url.URL, class, metaKind string, authority *url.URL, clientAuth string) (upstream.MetadataEntry, bool, error) {
	response, err := handler.follow(request, target, class, false, true, clientAuth)
	if err != nil {
		return upstream.MetadataEntry{}, false, err
	}
	defer response.Body.Close()

	header := make(http.Header)
	copyHeaders(header, response.Header)

	if response.StatusCode == http.StatusNotModified {
		drainAndClose(response.Body)
		return upstream.MetadataEntry{Status: response.StatusCode, Header: header}, false, nil
	}

	bodyReader := io.Reader(response.Body)
	wasGzip := false
	encoding := strings.TrimSpace(strings.ToLower(response.Header.Get("Content-Encoding")))
	if encoding == "gzip" {
		gz, gzErr := gzip.NewReader(response.Body)
		if gzErr != nil {
			return upstream.MetadataEntry{}, false, gzErr
		}
		defer gz.Close()
		bodyReader = gz
		wasGzip = true
	} else if encoding != "" && encoding != "identity" {
		// Pass through unknown encodings untouched without attempting rewrite.
		raw, readErr := io.ReadAll(io.LimitReader(response.Body, maxMetadataBytes+1))
		if readErr != nil || len(raw) > maxMetadataBytes {
			return upstream.MetadataEntry{}, false, errors.New("metadata response exceeds limit")
		}
		header.Set("Content-Length", strconv.Itoa(len(raw)))
		cacheable := response.StatusCode == http.StatusOK && clientAuth == "" && !isPrivateResponse(response.Header)
		return upstream.MetadataEntry{Status: response.StatusCode, Header: header, Body: raw}, cacheable, nil
	}

	raw, readErr := io.ReadAll(io.LimitReader(bodyReader, maxMetadataBytes+1))
	if readErr != nil || len(raw) > maxMetadataBytes {
		return upstream.MetadataEntry{}, false, errors.New("metadata response exceeds limit")
	}

	transformed := false
	if response.StatusCode == http.StatusOK && authority != nil {
		var rewritten []byte
		switch metaKind {
		case "npm":
			if isJSONContentType(response.Header.Get("Content-Type")) {
				rewritten, transformed = rewriteNpmPackument(raw, authority)
			}
		case "pypi-simple":
			rewritten, transformed = rewritePyPISimple(raw, authority)
		case "cargo-config":
			rewritten, transformed = rewriteCargoConfig(raw, authority)
		}
		if transformed {
			raw = rewritten
		}
	}

	if transformed || wasGzip {
		header.Del("Content-Encoding")
		header.Del("Accept-Ranges")
		header.Del("Content-Range")
		if transformed {
			header.Del("ETag")
		}
		header.Set("Content-Length", strconv.Itoa(len(raw)))
	} else if len(raw) > 0 || header.Get("Content-Length") != "" {
		header.Set("Content-Length", strconv.Itoa(len(raw)))
	}

	cacheable := response.StatusCode == http.StatusOK && clientAuth == "" && !isPrivateResponse(response.Header)
	return upstream.MetadataEntry{Status: response.StatusCode, Header: header, Body: raw}, cacheable, nil
}

func writeMetadataEntry(writer http.ResponseWriter, entry upstream.MetadataEntry) {
	for key, values := range entry.Header {
		for _, value := range values {
			writer.Header().Add(key, value)
		}
	}
	writer.WriteHeader(entry.Status)
	if len(entry.Body) > 0 {
		_, _ = writer.Write(entry.Body)
	}
}

func isJSONContentType(raw string) bool {
	if raw == "" {
		return false
	}
	mediaType, _, err := mime.ParseMediaType(raw)
	if err != nil {
		return false
	}
	mediaType = strings.ToLower(mediaType)
	return mediaType == "application/json" || strings.HasSuffix(mediaType, "+json")
}

func isPrivateResponse(header http.Header) bool {
	if header.Get("WWW-Authenticate") != "" {
		return true
	}
	cc := strings.ToLower(header.Get("Cache-Control"))
	if cc == "" {
		return false
	}
	for _, token := range strings.Split(cc, ",") {
		directive := strings.TrimSpace(token)
		if directive == "private" || strings.HasPrefix(directive, "private=") || directive == "no-store" {
			return true
		}
	}
	return false
}

func rewriteNpmPackument(body []byte, authority *url.URL) ([]byte, bool) {
	if !bytes.Contains(body, []byte("registry.npmjs.org")) {
		return body, false
	}
	var payload map[string]any
	if err := json.Unmarshal(body, &payload); err != nil {
		return body, false
	}
	prefix := strings.TrimSuffix(authority.String(), "/") + "/npm/"
	changed := false
	rewriteDist := func(obj map[string]any) {
		dist, ok := obj["dist"].(map[string]any)
		if !ok {
			return
		}
		tarball, ok := dist["tarball"].(string)
		if !ok {
			return
		}
		if rest, ok := trimNpmOrigin(tarball); ok {
			dist["tarball"] = prefix + rest
			changed = true
		}
	}
	rewriteDist(payload)
	if versions, ok := payload["versions"].(map[string]any); ok {
		for _, item := range versions {
			if versionObj, ok := item.(map[string]any); ok {
				rewriteDist(versionObj)
			}
		}
	}
	if !changed {
		return body, false
	}
	encoded, err := json.Marshal(payload)
	if err != nil {
		return body, false
	}
	return encoded, true
}

func trimNpmOrigin(raw string) (string, bool) {
	for _, originPrefix := range []string{"https://registry.npmjs.org/", "http://registry.npmjs.org/"} {
		if strings.HasPrefix(raw, originPrefix) {
			return raw[len(originPrefix):], true
		}
	}
	return "", false
}

func rewritePyPISimple(body []byte, authority *url.URL) ([]byte, bool) {
	const needle = "https://files.pythonhosted.org/"
	if !bytes.Contains(body, []byte(needle)) {
		return body, false
	}
	replacement := strings.TrimSuffix(authority.String(), "/") + "/files.pythonhosted.org/"
	return bytes.ReplaceAll(body, []byte(needle), []byte(replacement)), true
}

func rewriteCargoConfig(body []byte, authority *url.URL) ([]byte, bool) {
	var payload map[string]any
	if err := json.Unmarshal(body, &payload); err != nil {
		return body, false
	}
	dl, ok := payload["dl"].(string)
	if !ok {
		return body, false
	}
	const staticPrefix = "https://static.crates.io/"
	if !strings.HasPrefix(dl, staticPrefix) {
		return body, false
	}
	payload["dl"] = strings.TrimSuffix(authority.String(), "/") + "/static.crates.io/" + strings.TrimPrefix(dl, staticPrefix)
	encoded, err := json.Marshal(payload)
	if err != nil {
		return body, false
	}
	return encoded, true
}

func headerSize(header http.Header) int {
	size := 0
	for key, values := range header {
		size += len(key)
		for _, value := range values {
			size += len(value)
		}
	}
	return size
}

func (handler *Handler) resolve(incoming *url.URL) (*url.URL, string, string, error) {
	clean := strings.TrimPrefix(incoming.EscapedPath(), "/")
	if strings.HasPrefix(clean, "https:/") && !strings.HasPrefix(clean, "https://") {
		clean = "https://" + strings.TrimPrefix(clean, "https:/")
	}
	if strings.HasPrefix(clean, "https://") {
		nested, err := url.Parse(clean)
		if err != nil || nested.Scheme != "https" || nested.Hostname() == "" || nested.User != nil || nested.Fragment != "" {
			return nil, "", "", errors.New("invalid source URL")
		}
		clean = strings.ToLower(nested.Hostname()) + nested.EscapedPath()
	}
	segments := strings.Split(clean, "/")
	if len(segments) < 2 {
		return nil, "", "", errors.New("missing source path")
	}
	host := canonicalHost(strings.ToLower(segments[0]))
	if host == "proxy" && len(segments) >= 3 {
		host = canonicalHost(strings.ToLower(segments[1]))
		segments = segments[1:]
	}
	base, found := handler.targets[host]
	if !found {
		return nil, "", "", errors.New("unsupported source host")
	}
	rawSuffix := "/" + strings.Join(segments[1:], "/")
	decodedPath, err := url.PathUnescape(rawSuffix)
	if err != nil || strings.Contains(decodedPath, "\\") || strings.Contains(decodedPath, "\x00") {
		return nil, "", "", errors.New("invalid source path")
	}
	target := *base
	target.Path = joinPath(base.Path, decodedPath)
	joinedRaw := joinPath(base.Path, rawSuffix)
	if joinedRaw != target.EscapedPath() {
		target.RawPath = joinedRaw
	}
	target.RawQuery = incoming.RawQuery
	class := sourceClass(host)
	if host == "github.com" {
		parts := strings.Split(strings.TrimPrefix(decodedPath, "/"), "/")
		if len(parts) >= 5 && parts[2] == "blob" {
			rawBase, ok := handler.targets["raw.githubusercontent.com"]
			if !ok {
				return nil, "", "", errors.New("raw target unavailable")
			}
			target = *rawBase
			target.Path = joinPath(rawBase.Path, "/"+strings.Join(append(parts[:2], parts[3:]...), "/"))
			target.RawPath = ""
			target.RawQuery = incoming.RawQuery
			host = "raw.githubusercontent.com"
		}
	}
	return &target, class, host, nil
}

func canonicalHost(raw string) string {
	switch raw {
	case "github", "www.github.com":
		return "github.com"
	case "github-api":
		return "api.github.com"
	case "github-raw":
		return "raw.githubusercontent.com"
	case "github-gist":
		return "gist.github.com"
	case "huggingface", "hf.co", "www.huggingface.co":
		return "huggingface.co"
	case "npm":
		return "registry.npmjs.org"
	case "pypi":
		return "pypi.org"
	case "goproxy":
		return "proxy.golang.org"
	case "cargo":
		return "index.crates.io"
	default:
		return raw
	}
}

func sourceClass(host string) string {
	switch host {
	case "huggingface.co":
		return "huggingface"
	case "registry.npmjs.org":
		return "npm"
	case "pypi.org", "files.pythonhosted.org":
		return "pypi"
	case "proxy.golang.org", "sum.golang.org":
		return "goproxy"
	case "index.crates.io", "static.crates.io":
		return "cargo"
	default:
		return "github"
	}
}

func (handler *Handler) follow(incoming *http.Request, target *url.URL, class string, transformed bool, acceptGzip bool, clientAuth string) (*http.Response, error) {
	var replay *requestReplay
	if incoming.Method == http.MethodPost {
		var err error
		replay, err = spoolRequest(incoming)
		if err != nil {
			return nil, err
		}
		defer replay.Close()
	}
	current := target
	activeAuth := clientAuth
	for redirects := 0; redirects <= maxRedirects; redirects++ {
		var body io.ReadCloser
		if replay != nil {
			body = replay.Reader()
		}
		request, err := http.NewRequestWithContext(incoming.Context(), incoming.Method, current.String(), body)
		if err != nil {
			return nil, err
		}
		if replay != nil {
			request.ContentLength = replay.size
		}
		copyRequestHeaders(request.Header, incoming.Header, transformed, acceptGzip, activeAuth)
		response, err := handler.upstream.Do(request, upstream.Policy{AllowHTTP: handler.allowHTTP, AllowPrivate: handler.allowPrivate})
		if err != nil {
			return nil, err
		}
		if !isRedirect(response.StatusCode) || response.Header.Get("Location") == "" {
			return response, nil
		}
		location, err := response.Location()
		drainAndClose(response.Body)
		if err != nil || !handler.allowedRedirect(location, class) {
			return nil, errors.New("unsafe source redirect")
		}
		if incoming.Method == http.MethodPost && response.StatusCode != http.StatusTemporaryRedirect && response.StatusCode != http.StatusPermanentRedirect {
			return nil, errors.New("git POST redirect does not preserve method")
		}
		if incoming.Method == http.MethodPost && !allowedPostPath(class, location.Path, incoming.Method) {
			return nil, errors.New("git POST redirect target is unsupported")
		}
		// Never leak client credentials across authorities on redirect.
		if !sameAuthority(current, location) {
			activeAuth = ""
		}
		current = location
	}
	return nil, errors.New("too many source redirects")
}

func sameAuthority(left, right *url.URL) bool {
	if left == nil || right == nil {
		return false
	}
	return strings.EqualFold(left.Scheme, right.Scheme) && strings.EqualFold(left.Host, right.Host)
}

func (handler *Handler) allowedRedirect(target *url.URL, class string) bool {
	if target == nil || target.User != nil || target.Fragment != "" || (target.Scheme != "https" && !(handler.allowHTTP && target.Scheme == "http")) {
		return false
	}
	if handler.allowPrivate {
		for _, configured := range handler.targets {
			if strings.EqualFold(configured.Host, target.Host) {
				return true
			}
		}
	}
	host := strings.ToLower(target.Hostname())
	switch class {
	case "github":
		return host == "github.com" || host == "www.github.com" || host == "api.github.com" || host == "codeload.github.com" || host == "github.githubassets.com" || host == "objects.githubusercontent.com" || host == "release-assets.githubusercontent.com" || strings.HasSuffix(host, ".githubusercontent.com")
	case "npm":
		return host == "registry.npmjs.org"
	case "pypi":
		return host == "pypi.org" || host == "files.pythonhosted.org" || strings.HasSuffix(host, ".pythonhosted.org")
	case "goproxy":
		return host == "proxy.golang.org" || host == "sum.golang.org" || host == "storage.googleapis.com"
	case "cargo":
		return host == "index.crates.io" || host == "static.crates.io" || host == "crates.io" || strings.HasSuffix(host, ".crates.io") || strings.HasSuffix(host, ".cloudfront.net")
	default:
		return host == "huggingface.co" || strings.HasSuffix(host, ".huggingface.co") || host == "hf.co" || strings.HasSuffix(host, ".hf.co")
	}
}

func (handler *Handler) serveScript(writer http.ResponseWriter, method string, response *http.Response, authority *url.URL) {
	if response.StatusCode == http.StatusPartialContent {
		drainAndClose(response.Body)
		writeError(writer, http.StatusBadGateway, "script upstream returned a partial representation")
		return
	}
	encoding := strings.TrimSpace(strings.ToLower(response.Header.Get("Content-Encoding")))
	if encoding != "" && encoding != "identity" {
		drainAndClose(response.Body)
		writeError(writer, http.StatusBadGateway, "script upstream returned unsupported content encoding")
		return
	}
	if response.ContentLength > maxScriptBytes {
		writeError(writer, http.StatusBadGateway, "script exceeds rewrite limit")
		return
	}
	if method == http.MethodHead {
		copyHeaders(writer.Header(), response.Header)
		clearTransformedHeaders(writer.Header())
		writer.WriteHeader(response.StatusCode)
		return
	}
	body, err := io.ReadAll(io.LimitReader(response.Body, maxScriptBytes+1))
	if err != nil || len(body) > maxScriptBytes {
		writeError(writer, http.StatusBadGateway, "script exceeds rewrite limit")
		return
	}
	prefix := strings.TrimSuffix(authority.String(), "/") + "/"
	rewritten := scriptURLPattern.ReplaceAllFunc(body, func(value []byte) []byte { return append([]byte(prefix), value[len("https://"):]...) })
	copyHeaders(writer.Header(), response.Header)
	clearTransformedHeaders(writer.Header())
	writer.Header().Set("Content-Length", strconv.Itoa(len(rewritten)))
	writer.WriteHeader(response.StatusCode)
	_, _ = io.Copy(writer, bytes.NewReader(rewritten))
}

func clearTransformedHeaders(header http.Header) {
	for _, name := range []string{"Accept-Ranges", "Content-Encoding", "Content-Range", "Content-Length", "ETag"} {
		header.Del(name)
	}
}

func isRedirect(status int) bool {
	switch status {
	case http.StatusMovedPermanently, http.StatusFound, http.StatusSeeOther, http.StatusTemporaryRedirect, http.StatusPermanentRedirect:
		return true
	default:
		return false
	}
}

type requestReplay struct {
	file *os.File
	size int64
}

func spoolRequest(request *http.Request) (*requestReplay, error) {
	if request.Body == nil || request.ContentLength > maxGitBodyBytes {
		return nil, errors.New("git POST body is missing or too large")
	}
	if err := request.Context().Err(); err != nil {
		return nil, err
	}
	file, err := os.CreateTemp("", "accelerator-git-request-*.body")
	if err != nil {
		return nil, err
	}
	replay := &requestReplay{file: file}
	cleanup := func(err error) (*requestReplay, error) {
		replay.Close()
		return nil, err
	}
	buffer := make([]byte, 32*1024)
	limited := io.LimitReader(request.Body, maxGitBodyBytes+1)
	for {
		if err := request.Context().Err(); err != nil {
			return cleanup(err)
		}
		count, readErr := limited.Read(buffer)
		if count > 0 {
			written, writeErr := file.Write(buffer[:count])
			replay.size += int64(written)
			if writeErr != nil || written != count {
				if writeErr == nil {
					writeErr = io.ErrShortWrite
				}
				return cleanup(writeErr)
			}
			if replay.size > maxGitBodyBytes {
				return cleanup(errors.New("git POST body is too large"))
			}
		}
		if readErr == io.EOF {
			break
		}
		if readErr != nil {
			return cleanup(readErr)
		}
	}
	_ = request.Body.Close()
	if request.ContentLength >= 0 && replay.size != request.ContentLength {
		return cleanup(errors.New("git POST body length mismatch"))
	}
	return replay, nil
}

func (replay *requestReplay) Reader() io.ReadCloser {
	return io.NopCloser(io.NewSectionReader(replay.file, 0, replay.size))
}

func (replay *requestReplay) Close() error {
	if replay == nil || replay.file == nil {
		return nil
	}
	name := replay.file.Name()
	closeErr := replay.file.Close()
	removeErr := os.Remove(name)
	replay.file = nil
	if closeErr != nil {
		return closeErr
	}
	if removeErr != nil && !errors.Is(removeErr, os.ErrNotExist) {
		return removeErr
	}
	return nil
}

func joinPath(prefix, suffix string) string {
	return strings.TrimSuffix(prefix, "/") + "/" + strings.TrimPrefix(suffix, "/")
}

func copyRequestHeaders(destination, source http.Header, transformed bool, acceptGzip bool, auth string) {
	names := []string{"Accept", "Content-Type", "If-Modified-Since", "If-None-Match", "User-Agent"}
	if !transformed {
		names = append(names, "Range", "If-Range")
	}
	for _, name := range names {
		if value := source.Get(name); value != "" {
			destination.Set(name, value)
		}
	}
	if auth != "" {
		destination.Set("Authorization", auth)
	}
	if acceptGzip && !transformed {
		destination.Set("Accept-Encoding", "gzip")
	} else {
		destination.Set("Accept-Encoding", "identity")
	}
}

func drainAndClose(body io.ReadCloser) {
	if body == nil {
		return
	}
	_, _ = io.CopyN(io.Discard, body, (64<<10)+1)
	_ = body.Close()
}

func copyHeaders(destination, source http.Header) {
	for _, name := range []string{"Accept-Ranges", "Cache-Control", "Content-Disposition", "Content-Encoding", "Content-Language", "Content-Length", "Content-Range", "Content-Type", "ETag", "Last-Modified"} {
		if value := source.Get(name); value != "" {
			destination.Set(name, value)
		}
	}
}

func writeError(writer http.ResponseWriter, status int, message string) {
	writer.Header().Set("Content-Type", "application/json")
	writer.WriteHeader(status)
	_, _ = fmt.Fprintf(writer, `{"error":%q}`, message)
}
