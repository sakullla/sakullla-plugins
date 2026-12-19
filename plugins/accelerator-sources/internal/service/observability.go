package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/sakullla/sakullla-plugins/plugins/accelerator-sources/internal/registry"
	"github.com/sakullla/sakullla-plugins/plugins/accelerator-sources/internal/sourceproxy"
	"github.com/sakullla/sakullla-plugins/plugins/accelerator-sources/internal/upstream"
)

const (
	probeCacheTTL        = 15 * time.Second
	probeRequestTimeout  = 5 * time.Second
	probeMaxConcurrency  = 4
	probeMaxTargetsQuery = 16
	probeRateWindow      = time.Minute
	probeRateLimitPerIP  = 12
	probeMaxTrackedIPs   = 256
)

type SourceRegistryInfo struct {
	ID      string   `json:"id"`
	Name    string   `json:"name"`
	Aliases []string `json:"host_aliases,omitempty"`
}

type EcosystemInfo struct {
	ID       string   `json:"id"`
	Label    string   `json:"label"`
	Kind     string   `json:"kind"`
	Prefixes []string `json:"prefixes,omitempty"`
	Hosts    []string `json:"hosts"`
}

type SourcesResponse struct {
	AllowAuthPassthrough bool                 `json:"allow_auth_passthrough"`
	Registries           []SourceRegistryInfo `json:"registries"`
	Ecosystems           []EcosystemInfo      `json:"ecosystems"`
	ProbeTargets         []string             `json:"probe_targets"`
}

type ProbeResult struct {
	ID         string `json:"id"`
	Label      string `json:"label"`
	OK         bool   `json:"ok"`
	StatusCode int    `json:"status_code,omitempty"`
	LatencyMS  int64  `json:"latency_ms"`
	Error      string `json:"error,omitempty"`
}

type ProbeResponse struct {
	CheckedAt string        `json:"checked_at"`
	Cached    bool          `json:"cached"`
	Results   []ProbeResult `json:"results"`
}

type probeTarget struct {
	id         string
	label      string
	method     string
	targetURL  *url.URL
	policy     upstream.Policy
	isRegistry bool
}

type cachedProbe struct {
	result    ProbeResult
	expiresAt time.Time
}

type probeFlight struct {
	done   chan struct{}
	result ProbeResult
}

type ipRateWindow struct {
	count   int
	resetAt time.Time
}

type probeController struct {
	upstream    *upstream.Manager
	closeCtx    context.Context
	closeCancel context.CancelFunc
	targets     map[string]probeTarget
	defaultIDs  []string
	semaphore   chan struct{}
	mu          sync.Mutex
	cache       map[string]cachedProbe
	flights     map[string]*probeFlight
	rateWindows map[string]ipRateWindow
}

func newProbeController(manager *upstream.Manager, registries []registry.Source, source *sourceproxy.Handler, sourceAllowHTTP, sourceAllowPrivate bool) *probeController {
	closeCtx, closeCancel := context.WithCancel(context.Background())
	ctrl := &probeController{
		upstream:    manager,
		closeCtx:    closeCtx,
		closeCancel: closeCancel,
		targets:     make(map[string]probeTarget),
		semaphore:   make(chan struct{}, probeMaxConcurrency),
		cache:       make(map[string]cachedProbe),
		flights:     make(map[string]*probeFlight),
		rateWindows: make(map[string]ipRateWindow),
	}
	if len(registries) > 0 {
		primary := registries[0]
		for _, item := range registries {
			if strings.EqualFold(item.Name, "docker.io") {
				primary = item
				break
			}
		}
		if primary.Endpoint != nil {
			u := *primary.Endpoint
			u.Path = strings.TrimSuffix(u.Path, "/") + "/v2/"
			ctrl.targets["docker"] = probeTarget{
				id:         "docker",
				label:      "Docker",
				method:     http.MethodGet,
				targetURL:  &u,
				policy:     upstream.Policy{AllowHTTP: primary.AllowHTTP, AllowPrivate: primary.AllowPrivate},
				isRegistry: true,
			}
			ctrl.defaultIDs = append(ctrl.defaultIDs, "docker")
		}
		for _, item := range registries {
			if item.Endpoint == nil {
				continue
			}
			id := strings.ToLower(item.Name)
			u := *item.Endpoint
			u.Path = strings.TrimSuffix(u.Path, "/") + "/v2/"
			ctrl.targets[id] = probeTarget{
				id:         id,
				label:      item.Name,
				method:     http.MethodGet,
				targetURL:  &u,
				policy:     upstream.Policy{AllowHTTP: item.AllowHTTP, AllowPrivate: item.AllowPrivate},
				isRegistry: true,
			}
		}
	}

	sourceProbes := []struct {
		id     string
		label  string
		host   string
		path   string
		method string
	}{
		{id: "github", label: "GitHub", host: "github.com", path: "/", method: http.MethodHead},
		{id: "huggingface", label: "Hugging Face", host: "huggingface.co", path: "/", method: http.MethodHead},
		{id: "npm", label: "npm", host: "registry.npmjs.org", path: "/-/ping", method: http.MethodGet},
		{id: "pypi", label: "PyPI", host: "pypi.org", path: "/simple/", method: http.MethodHead},
		{id: "goproxy", label: "Go Proxy", host: "proxy.golang.org", path: "/", method: http.MethodHead},
		{id: "cargo", label: "Cargo", host: "index.crates.io", path: "/config.json", method: http.MethodHead},
	}
	for _, spec := range sourceProbes {
		base, ok := source.TargetURL(spec.host)
		if !ok {
			continue
		}
		u := *base
		u.Path = strings.TrimSuffix(u.Path, "/") + spec.path
		ctrl.targets[spec.id] = probeTarget{
			id:        spec.id,
			label:     spec.label,
			method:    spec.method,
			targetURL: &u,
			policy:    upstream.Policy{AllowHTTP: sourceAllowHTTP, AllowPrivate: sourceAllowPrivate},
		}
		ctrl.defaultIDs = append(ctrl.defaultIDs, spec.id)
	}
	return ctrl
}

func buildSourcesResponse(registries []registry.Source, source *sourceproxy.Handler, allowAuth bool, probeIDs []string) SourcesResponse {
	regList := make([]SourceRegistryInfo, 0, len(registries))
	regHosts := make([]string, 0, len(registries))
	for _, item := range registries {
		regList = append(regList, SourceRegistryInfo{
			ID:      strings.ToLower(item.Name),
			Name:    item.Name,
			Aliases: append([]string(nil), item.Aliases...),
		})
		regHosts = append(regHosts, strings.ToLower(item.Name))
	}

	ecosystems := make([]EcosystemInfo, 0, 7)
	if len(regHosts) > 0 {
		ecosystems = append(ecosystems, EcosystemInfo{
			ID:    "docker",
			Label: "Docker",
			Kind:  "registry",
			Hosts: regHosts,
		})
	}
	addEco := func(id, label string, prefixes []string, candidateHosts []string) {
		active := make([]string, 0, len(candidateHosts))
		for _, host := range candidateHosts {
			if _, ok := source.TargetURL(host); ok {
				active = append(active, host)
			}
		}
		if len(active) == 0 {
			return
		}
		ecosystems = append(ecosystems, EcosystemInfo{
			ID:       id,
			Label:    label,
			Kind:     "proxy",
			Prefixes: prefixes,
			Hosts:    active,
		})
	}
	addEco("github", "GitHub", []string{"/github/", "/github.com/"}, []string{
		"github.com", "api.github.com", "codeload.github.com", "raw.githubusercontent.com",
		"gist.github.com", "gist.githubusercontent.com", "objects.githubusercontent.com",
		"release-assets.githubusercontent.com", "github.githubassets.com",
	})
	addEco("huggingface", "Hugging Face", []string{"/huggingface/", "/huggingface.co/"}, []string{"huggingface.co"})
	addEco("npm", "npm", []string{"/npm/", "/registry.npmjs.org/"}, []string{"registry.npmjs.org"})
	addEco("pypi", "PyPI", []string{"/pypi/", "/pypi.org/", "/files.pythonhosted.org/"}, []string{"pypi.org", "files.pythonhosted.org"})
	addEco("goproxy", "Go Proxy", []string{"/goproxy/", "/proxy.golang.org/", "/sum.golang.org/"}, []string{"proxy.golang.org", "sum.golang.org"})
	addEco("cargo", "Cargo", []string{"/cargo/", "/index.crates.io/", "/static.crates.io/"}, []string{"index.crates.io", "static.crates.io"})

	return SourcesResponse{
		AllowAuthPassthrough: allowAuth,
		Registries:           regList,
		Ecosystems:           ecosystems,
		ProbeTargets:         append([]string(nil), probeIDs...),
	}
}

func (handler *Handler) serveSources(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodGet && request.Method != http.MethodHead {
		writer.Header().Set("Allow", "GET, HEAD")
		writeJSONError(writer, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "sources endpoint supports GET and HEAD")
		return
	}
	writer.Header().Set("Content-Type", "application/json")
	writer.Header().Set("Cache-Control", "no-store")
	writer.WriteHeader(http.StatusOK)
	if request.Method == http.MethodHead {
		return
	}
	_ = json.NewEncoder(writer).Encode(handler.sourcesInfo)
}

func (handler *Handler) serveProbe(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodGet && request.Method != http.MethodHead {
		writer.Header().Set("Allow", "GET, HEAD")
		writeJSONError(writer, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "probe endpoint supports GET and HEAD")
		return
	}
	selected, err := handler.probe.selectTargets(request.URL.Query()["target"])
	if err != nil {
		writeJSONError(writer, http.StatusBadRequest, "UNSUPPORTED_PROBE_TARGET", err.Error())
		return
	}
	if request.Method == http.MethodHead {
		writer.Header().Set("Content-Type", "application/json")
		writer.Header().Set("Cache-Control", "no-store")
		writer.WriteHeader(http.StatusOK)
		return
	}
	results, allCached, rateLimited := handler.probe.run(request.Context(), clientIP(request), selected)
	if rateLimited {
		writer.Header().Set("Retry-After", "60")
		writeJSONError(writer, http.StatusTooManyRequests, "RATE_LIMITED", "probe rate limit exceeded")
		return
	}
	writer.Header().Set("Content-Type", "application/json")
	writer.Header().Set("Cache-Control", "no-store")
	writer.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(writer).Encode(ProbeResponse{
		CheckedAt: handler.upstream.Now().UTC().Format(time.RFC3339),
		Cached:    allCached,
		Results:   results,
	})
}

func (ctrl *probeController) selectTargets(raw []string) ([]probeTarget, error) {
	if len(raw) == 0 {
		selected := make([]probeTarget, 0, len(ctrl.defaultIDs))
		for _, id := range ctrl.defaultIDs {
			if target, ok := ctrl.targets[id]; ok {
				selected = append(selected, target)
			}
		}
		return selected, nil
	}
	var ids []string
	seen := make(map[string]struct{})
	for _, entry := range raw {
		for _, part := range strings.Split(entry, ",") {
			id := strings.ToLower(strings.TrimSpace(part))
			if id == "" {
				continue
			}
			if len(ids) >= probeMaxTargetsQuery {
				return nil, errors.New("too many probe targets")
			}
			if _, dup := seen[id]; dup {
				continue
			}
			seen[id] = struct{}{}
			ids = append(ids, id)
		}
	}
	if len(ids) == 0 {
		return nil, errors.New("unsupported probe target")
	}
	selected := make([]probeTarget, 0, len(ids))
	for _, id := range ids {
		target, ok := ctrl.targets[id]
		if !ok {
			return nil, fmt.Errorf("unsupported probe target %q", id)
		}
		selected = append(selected, target)
	}
	return selected, nil
}

func (ctrl *probeController) run(ctx context.Context, ip string, targets []probeTarget) ([]ProbeResult, bool, bool) {
	now := ctrl.upstream.Now()
	results := make([]ProbeResult, len(targets))
	misses := make([]int, 0, len(targets))

	ctrl.mu.Lock()
	for index, target := range targets {
		if entry, ok := ctrl.cache[target.id]; ok && now.Before(entry.expiresAt) {
			results[index] = entry.result
		} else {
			misses = append(misses, index)
		}
	}
	if len(misses) == 0 {
		ctrl.mu.Unlock()
		return results, true, false
	}
	if !ctrl.allowRateLocked(ip, now) {
		ctrl.mu.Unlock()
		return nil, false, true
	}
	ctrl.mu.Unlock()

	var wg sync.WaitGroup
	for _, index := range misses {
		wg.Add(1)
		go func(idx int, target probeTarget) {
			defer wg.Done()
			results[idx] = ctrl.probeOne(ctx, target)
		}(index, targets[index])
	}
	wg.Wait()
	return results, false, false
}

func (ctrl *probeController) allowRateLocked(ip string, now time.Time) bool {
	if len(ctrl.rateWindows) >= probeMaxTrackedIPs {
		for key, window := range ctrl.rateWindows {
			if !now.Before(window.resetAt) {
				delete(ctrl.rateWindows, key)
			}
		}
		if len(ctrl.rateWindows) >= probeMaxTrackedIPs {
			for key := range ctrl.rateWindows {
				delete(ctrl.rateWindows, key)
				break
			}
		}
	}
	window := ctrl.rateWindows[ip]
	if window.resetAt.IsZero() || !now.Before(window.resetAt) {
		ctrl.rateWindows[ip] = ipRateWindow{count: 1, resetAt: now.Add(probeRateWindow)}
		return true
	}
	if window.count >= probeRateLimitPerIP {
		return false
	}
	window.count++
	ctrl.rateWindows[ip] = window
	return true
}

func (ctrl *probeController) close() {
	if ctrl.closeCancel != nil {
		ctrl.closeCancel()
	}
}

func (ctrl *probeController) probeOne(ctx context.Context, target probeTarget) ProbeResult {
	ctrl.mu.Lock()
	now := ctrl.upstream.Now()
	if entry, ok := ctrl.cache[target.id]; ok && now.Before(entry.expiresAt) {
		ctrl.mu.Unlock()
		return entry.result
	}
	flight, ok := ctrl.flights[target.id]
	if !ok {
		if ctx.Err() != nil {
			ctrl.mu.Unlock()
			return ProbeResult{ID: target.id, Label: target.label, OK: false, Error: "canceled"}
		}
		flight = &probeFlight{done: make(chan struct{})}
		ctrl.flights[target.id] = flight
		go func(flight *probeFlight, target probeTarget) {
			result, cacheable := ctrl.executeProbe(ctrl.closeCtx, target)
			ctrl.mu.Lock()
			if cacheable {
				ctrl.cache[target.id] = cachedProbe{result: result, expiresAt: ctrl.upstream.Now().Add(probeCacheTTL)}
			}
			flight.result = result
			delete(ctrl.flights, target.id)
			close(flight.done)
			ctrl.mu.Unlock()
		}(flight, target)
	}
	ctrl.mu.Unlock()

	select {
	case <-ctx.Done():
		return ProbeResult{ID: target.id, Label: target.label, OK: false, Error: "canceled"}
	case <-flight.done:
		return flight.result
	}
}

func (ctrl *probeController) executeProbe(ctx context.Context, target probeTarget) (ProbeResult, bool) {
	select {
	case ctrl.semaphore <- struct{}{}:
		defer func() { <-ctrl.semaphore }()
	case <-ctx.Done():
		return ProbeResult{ID: target.id, Label: target.label, OK: false, Error: "canceled"}, false
	}
	probeCtx, cancel := context.WithTimeout(ctx, probeRequestTimeout)
	defer cancel()

	started := time.Now()
	request, err := http.NewRequestWithContext(probeCtx, target.method, target.targetURL.String(), nil)
	if err != nil {
		return ProbeResult{ID: target.id, Label: target.label, OK: false, LatencyMS: time.Since(started).Milliseconds(), Error: "probe failed"}, false
	}
	request.Header.Set("User-Agent", "accelerator-sources-probe/1")
	response, err := ctrl.upstream.Do(request, target.policy)
	latency := time.Since(started).Milliseconds()
	if latency < 1 {
		latency = 1
	}
	if err != nil {
		if ctx.Err() == context.Canceled || errors.Is(err, context.Canceled) || errors.Is(err, upstream.ErrClosed) {
			return ProbeResult{ID: target.id, Label: target.label, OK: false, LatencyMS: latency, Error: "canceled"}, false
		}
		msg := "upstream unreachable"
		if errors.Is(err, context.DeadlineExceeded) || probeCtx.Err() == context.DeadlineExceeded {
			msg = "timeout"
		}
		return ProbeResult{ID: target.id, Label: target.label, OK: false, LatencyMS: latency, Error: msg}, true
	}
	_, _ = io.CopyN(io.Discard, response.Body, 4096)
	_ = response.Body.Close()

	ok := response.StatusCode >= 200 && response.StatusCode < 400
	if target.isRegistry && response.StatusCode == http.StatusUnauthorized {
		ok = true
	}
	result := ProbeResult{
		ID:         target.id,
		Label:      target.label,
		OK:         ok,
		StatusCode: response.StatusCode,
		LatencyMS:  latency,
	}
	if !ok {
		result.Error = fmt.Sprintf("http %d", response.StatusCode)
	}
	return result, true
}

func clientIP(request *http.Request) string {
	if xff := request.Header.Get("X-Forwarded-For"); xff != "" {
		first := strings.TrimSpace(strings.Split(xff, ",")[0])
		if first != "" {
			return first
		}
	}
	host, _, err := net.SplitHostPort(strings.TrimSpace(request.RemoteAddr))
	if err == nil && host != "" {
		return host
	}
	if request.RemoteAddr != "" {
		return request.RemoteAddr
	}
	return "unknown"
}

func writeJSONError(writer http.ResponseWriter, status int, code, message string) {
	writer.Header().Set("Content-Type", "application/json")
	writer.WriteHeader(status)
	_ = json.NewEncoder(writer).Encode(map[string]string{"code": code, "error": message})
}
