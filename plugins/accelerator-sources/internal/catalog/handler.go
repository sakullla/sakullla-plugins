// Package catalog exposes the repository-owned Docker Hub search and tag API.
package catalog

import (
	"compress/gzip"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/sakullla/sakullla-plugins/plugins/accelerator-sources/internal/upstream"
)

const (
	maxCatalogBodyBytes = 4 << 20
	catalogCacheTTL     = 60 * time.Second
	catalogCacheSWR     = 30 * time.Second
	catalogCacheSIE     = 2 * time.Minute
)

var imagePartPattern = regexp.MustCompile(`^[a-z0-9]+(?:[._-][a-z0-9]+)*$`)

type Options struct {
	Upstream     *upstream.Manager
	Endpoint     *url.URL
	AllowHTTP    bool
	AllowPrivate bool
}

type Handler struct {
	upstream     *upstream.Manager
	endpoint     *url.URL
	allowHTTP    bool
	allowPrivate bool
}

func NewHandler(options Options) (*Handler, error) {
	if options.Upstream == nil {
		return nil, errors.New("catalog requires shared upstream manager")
	}
	if options.Endpoint == nil {
		options.Endpoint = &url.URL{Scheme: "https", Host: "hub.docker.com"}
	}
	if options.Endpoint.Hostname() == "" || options.Endpoint.User != nil || options.Endpoint.RawQuery != "" || options.Endpoint.Fragment != "" || (options.Endpoint.Scheme != "https" && !(options.AllowHTTP && options.Endpoint.Scheme == "http")) {
		return nil, errors.New("invalid catalog endpoint")
	}
	clone := *options.Endpoint
	return &Handler{upstream: options.Upstream, endpoint: &clone, allowHTTP: options.AllowHTTP, allowPrivate: options.AllowPrivate}, nil
}

func (handler *Handler) ServeHTTP(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodGet && request.Method != http.MethodHead {
		writer.Header().Set("Allow", "GET, HEAD")
		writeError(writer, http.StatusMethodNotAllowed, "catalog requests support GET and HEAD")
		return
	}
	target := *handler.endpoint
	compact := request.URL.Path == "/api/tags" && request.URL.Query().Get("view") == "compact"
	query := url.Values{}
	query.Set("page_size", strconv.Itoa(boundedInt(request.URL.Query().Get("page_size"), 25, 1, 100)))
	query.Set("page", strconv.Itoa(boundedInt(request.URL.Query().Get("page"), 1, 1, 10000)))
	switch request.URL.Path {
	case "/api/search":
		term := strings.TrimSpace(request.URL.Query().Get("q"))
		if term == "" || len(term) > 128 {
			writeError(writer, http.StatusBadRequest, "search query is required")
			return
		}
		target.Path = joinPath(handler.endpoint.Path, "/v2/search/repositories/")
		query.Set("query", term)
	case "/api/tags":
		namespace, repository, ok := parseImage(request.URL.Query().Get("image"))
		if !ok {
			writeError(writer, http.StatusBadRequest, "valid Docker Hub image is required")
			return
		}
		target.Path = joinPath(handler.endpoint.Path, "/v2/namespaces/"+namespace+"/repositories/"+repository+"/tags")
	default:
		http.NotFound(writer, request)
		return
	}
	target.RawQuery = query.Encode()

	cacheKey := strings.Join([]string{
		"catalog",
		target.String(),
		strconv.FormatBool(handler.allowHTTP),
		strconv.FormatBool(handler.allowPrivate),
	}, "\x00")

	if compact {
		cacheKey += "\x00compact"
	}
	if request.Method == http.MethodHead {
		if entry, ok := handler.upstream.Metadata().Peek(cacheKey); ok {
			writeCatalogEntry(writer, request.Method, entry)
			return
		}
		entry, _, err := handler.fetchCatalog(request.Context(), http.MethodHead, target.String())
		if err != nil {
			writeError(writer, http.StatusBadGateway, "catalog upstream failed")
			return
		}
		if compact && entry.Status == http.StatusOK {
			// The upstream length describes the unprojected response.
			entry.Header.Del("Content-Length")
		}
		writeCatalogEntry(writer, request.Method, entry)
		return
	}

	entry, err := handler.upstream.Metadata().GetOrLoad(request.Context(), cacheKey, func(ctx context.Context) (upstream.Loaded[upstream.MetadataEntry], error) {
		loaded, cacheable, loadErr := handler.fetchCatalog(ctx, http.MethodGet, target.String())
		if loadErr != nil {
			return upstream.Loaded[upstream.MetadataEntry]{}, loadErr
		}
		if compact && loaded.Status == http.StatusOK {
			body, err := compactTags(loaded.Body)
			if err != nil {
				return upstream.Loaded[upstream.MetadataEntry]{}, err
			}
			loaded.Body = body
		}
		ttl, swr, sie := catalogCacheTTL, catalogCacheSWR, catalogCacheSIE
		if !cacheable {
			ttl, swr, sie = 0, 0, 0
		}
		return upstream.Loaded[upstream.MetadataEntry]{
			Value:                loaded,
			Size:                 int64(len(loaded.Body)),
			TTL:                  ttl,
			StaleWhileRevalidate: swr,
			StaleIfError:         sie,
		}, nil
	})
	if err != nil {
		writeError(writer, http.StatusBadGateway, "catalog upstream failed")
		return
	}
	writeCatalogEntry(writer, request.Method, entry)
}

func (handler *Handler) fetchCatalog(ctx context.Context, method, rawURL string) (upstream.MetadataEntry, bool, error) {
	upstreamRequest, err := http.NewRequestWithContext(ctx, method, rawURL, nil)
	if err != nil {
		return upstream.MetadataEntry{}, false, err
	}
	upstreamRequest.Header.Set("Accept", "application/json")
	if method == http.MethodGet {
		upstreamRequest.Header.Set("Accept-Encoding", "gzip")
	}
	response, err := handler.upstream.Do(upstreamRequest, upstream.Policy{AllowHTTP: handler.allowHTTP, AllowPrivate: handler.allowPrivate})
	if err != nil {
		return upstream.MetadataEntry{}, false, err
	}
	defer response.Body.Close()

	if method == http.MethodHead {
		header := make(http.Header)
		if response.ContentLength >= 0 {
			header.Set("Content-Length", strconv.FormatInt(response.ContentLength, 10))
		}
		return upstream.MetadataEntry{Status: response.StatusCode, Header: header}, false, nil
	}

	reader := io.Reader(response.Body)
	if strings.EqualFold(strings.TrimSpace(response.Header.Get("Content-Encoding")), "gzip") {
		gz, gzErr := gzip.NewReader(response.Body)
		if gzErr != nil {
			return upstream.MetadataEntry{}, false, gzErr
		}
		defer gz.Close()
		reader = gz
	}
	body, err := io.ReadAll(io.LimitReader(reader, maxCatalogBodyBytes+1))
	if err != nil || len(body) > maxCatalogBodyBytes {
		return upstream.MetadataEntry{}, false, errors.New("catalog body read failed")
	}
	if response.ContentLength >= 0 && !strings.EqualFold(strings.TrimSpace(response.Header.Get("Content-Encoding")), "gzip") && int64(len(body)) != response.ContentLength {
		return upstream.MetadataEntry{}, false, errors.New("catalog body length mismatch")
	}
	cacheable := response.StatusCode == http.StatusOK && response.Header.Get("WWW-Authenticate") == ""
	return upstream.MetadataEntry{Status: response.StatusCode, Body: body}, cacheable, nil
}

func writeCatalogEntry(writer http.ResponseWriter, method string, entry upstream.MetadataEntry) {
	writer.Header().Set("Content-Type", "application/json")
	if len(entry.Body) > 0 {
		writer.Header().Set("Content-Length", strconv.Itoa(len(entry.Body)))
	} else if entry.Header != nil && entry.Header.Get("Content-Length") != "" {
		writer.Header().Set("Content-Length", entry.Header.Get("Content-Length"))
	}
	writer.WriteHeader(entry.Status)
	if method != http.MethodHead && len(entry.Body) > 0 {
		_, _ = writer.Write(entry.Body)
	}
}

func parseImage(value string) (string, string, bool) {
	value = strings.TrimSpace(strings.ToLower(value))
	if value == "" || strings.ContainsAny(value, "@:") {
		return "", "", false
	}
	parts := strings.Split(value, "/")
	if len(parts) == 1 {
		parts = []string{"library", parts[0]}
	}
	if len(parts) != 2 || !imagePartPattern.MatchString(parts[0]) || !imagePartPattern.MatchString(parts[1]) {
		return "", "", false
	}
	return parts[0], parts[1], true
}

func boundedInt(raw string, fallback, minimum, maximum int) int {
	value, err := strconv.Atoi(raw)
	if err != nil || value < minimum || value > maximum {
		return fallback
	}
	return value
}

func joinPath(prefix, suffix string) string {
	return strings.TrimSuffix(prefix, "/") + "/" + strings.TrimPrefix(suffix, "/")
}

func writeError(writer http.ResponseWriter, status int, message string) {
	writer.Header().Set("Content-Type", "application/json")
	writer.WriteHeader(status)
	_, _ = fmt.Fprintf(writer, `{"error":%q}`, message)
}
