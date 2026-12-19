package doh

import (
	"embed"
	"errors"
	"io"
	"io/fs"
	"net/http"
	"net/url"
	"path"
	"strings"

	pluginsdk "github.com/sakullla/nginx-reverse-emby/plugin-sdk/go"
)

const (
	pageIndexName     = "static/index.html"
	pageScriptName    = "static/app.js"
	pageStyleName     = "static/style.css"
	pageKitStyleName  = "static/ui-kit.css"
	pageKitScriptName = "static/ui-kit.js"
)

//go:embed static/index.html static/app.js static/style.css static/ui-kit.css static/ui-kit.js
var pageAssets embed.FS

func (service *Service) ServeHTTP(writer http.ResponseWriter, request *http.Request) {
	kind := classifyPublicPath(request.URL.Path)
	switch kind {
	case publicPathDNS:
		if request.Method == http.MethodGet && isDNSJSONQueryRequest(request) {
			service.serveDNSJSON(writer, request)
			return
		}
		body, err := readDNSBody(request)
		if err != nil {
			writeDoHError(writer, err)
			return
		}
		response, err := service.Serve(request.Context(), HTTPRequest{
			Method:      request.Method,
			Query:       request.URL.RawQuery,
			ContentType: request.Header.Get("Content-Type"),
			Accept:      request.Header.Get("Accept"),
			Forwarded:   singleForwarded(request.Header.Values("Forwarded")),
			Body:        body,
		})
		if err != nil {
			writeDoHError(writer, err)
			return
		}
		writer.Header().Set("Content-Type", response.ContentType)
		if response.CacheControl != "" {
			writer.Header().Set("Cache-Control", response.CacheControl)
		}
		writer.WriteHeader(http.StatusOK)
		_, _ = writer.Write(response.Body)
		return
	case publicPathResolve:
		service.serveDNSJSON(writer, request)
		return
	case publicPathNotFound:
		http.NotFound(writer, request)
		return
	default:
		service.servePage(writer, request, kind)
	}
}

func isDNSJSONQueryRequest(request *http.Request) bool {
	if !acceptsDNSJSON(request.Header.Get("Accept")) {
		return false
	}
	values, err := url.ParseQuery(request.URL.RawQuery)
	if err != nil {
		return false
	}
	return values.Has("name") && !values.Has("dns")
}

func (service *Service) serveDNSJSON(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodGet {
		writer.Header().Set("Allow", "GET")
		http.Error(writer, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	response, err := service.ServeJSON(
		request.Context(),
		request.URL.RawQuery,
		singleForwarded(request.Header.Values("Forwarded")),
	)
	if err != nil {
		writeDoHError(writer, err)
		return
	}
	writer.Header().Set("Content-Type", response.ContentType)
	writer.Header().Set("X-Content-Type-Options", "nosniff")
	if response.CacheControl != "" {
		writer.Header().Set("Cache-Control", response.CacheControl)
	}
	writer.WriteHeader(http.StatusOK)
	_, _ = writer.Write(response.Body)
}

const (
	publicPathDNS      = "dns"
	publicPathResolve  = "resolve"
	publicPathHTML     = "html"
	publicPathJS       = "js"
	publicPathCSS      = "css"
	publicPathKitJS    = "kit-js"
	publicPathKitCSS   = "kit-css"
	publicPathNotFound = "not-found"
)

func classifyPublicPath(raw string) string {
	if raw == "" {
		raw = "/"
	}
	cleaned := path.Clean(raw)
	if !strings.HasPrefix(cleaned, "/") {
		cleaned = "/" + cleaned
	}
	switch {
	case cleaned == DNSQueryPath || strings.HasSuffix(cleaned, DNSQueryPath):
		return publicPathDNS
	case cleaned == ResolvePath || strings.HasSuffix(cleaned, ResolvePath):
		return publicPathResolve
	case cleaned == "/app.js" || strings.HasSuffix(cleaned, "/app.js"):
		return publicPathJS
	case cleaned == "/style.css" || strings.HasSuffix(cleaned, "/style.css"):
		return publicPathCSS
	case cleaned == "/ui-kit.js" || strings.HasSuffix(cleaned, "/ui-kit.js"):
		return publicPathKitJS
	case cleaned == "/ui-kit.css" || strings.HasSuffix(cleaned, "/ui-kit.css"):
		return publicPathKitCSS
	case cleaned == "/" || cleaned == "/index.html" || strings.HasSuffix(cleaned, "/index.html"):
		return publicPathHTML
	}
	// Preserve subpath mounts such as /doh/ without redirecting arbitrary unknown paths.
	if strings.HasSuffix(raw, "/") && !strings.Contains(path.Base(cleaned), ".") {
		return publicPathHTML
	}
	return publicPathNotFound
}

func (service *Service) servePage(writer http.ResponseWriter, request *http.Request, kind string) {
	if request.Method != http.MethodGet && request.Method != http.MethodHead {
		writer.Header().Set("Allow", "GET, HEAD")
		http.Error(writer, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	pluginsdk.SetPluginUIResponseHeaders(writer.Header())
	name := pageIndexName
	switch kind {
	case publicPathJS:
		name = pageScriptName
	case publicPathCSS:
		name = pageStyleName
	case publicPathKitJS:
		name = pageKitScriptName
	case publicPathKitCSS:
		name = pageKitStyleName
	}
	serveEmbeddedPage(writer, request, name)
}

func serveEmbeddedPage(writer http.ResponseWriter, request *http.Request, name string) {
	file, err := pageAssets.Open(name)
	if err != nil {
		http.NotFound(writer, request)
		return
	}
	defer file.Close()
	info, err := fs.Stat(pageAssets, name)
	if err != nil {
		http.NotFound(writer, request)
		return
	}
	seeker, ok := file.(io.ReadSeeker)
	if !ok {
		http.Error(writer, "page asset is unavailable", http.StatusInternalServerError)
		return
	}
	http.ServeContent(writer, request, path.Base(name), info.ModTime(), seeker)
}

func readDNSBody(request *http.Request) ([]byte, error) {
	if request.Body == nil {
		return nil, nil
	}
	defer request.Body.Close()
	body, err := io.ReadAll(io.LimitReader(request.Body, int64(MaxDNSRequestBytes)+1))
	if err != nil {
		return nil, ErrInvalidRequest
	}
	if len(body) > MaxDNSRequestBytes {
		return nil, ErrRequestTooLarge
	}
	return body, nil
}

func singleForwarded(values []string) string {
	if len(values) != 1 {
		return ""
	}
	return values[0]
}

func writeDoHError(writer http.ResponseWriter, err error) {
	http.Error(writer, http.StatusText(dohStatus(err)), dohStatus(err))
}

func dohStatus(err error) int {
	switch {
	case errors.Is(err, ErrUnsupportedMediaType):
		return http.StatusUnsupportedMediaType
	case errors.Is(err, ErrRequestTooLarge):
		return http.StatusRequestEntityTooLarge
	case errors.Is(err, ErrInvalidRequest), errors.Is(err, ErrInvalidDNSMessage):
		return http.StatusBadRequest
	case errors.Is(err, ErrConcurrencyExhausted), errors.Is(err, ErrRevoked), errors.Is(err, ErrCacheUnavailable), errors.Is(err, ErrClockUnavailable):
		return http.StatusServiceUnavailable
	case errors.Is(err, ErrNoHealthyUpstream), errors.Is(err, ErrUpstreamFailed), errors.Is(err, ErrResponseMismatch), errors.Is(err, ErrResponseTooLarge):
		return http.StatusBadGateway
	default:
		return http.StatusBadGateway
	}
}
