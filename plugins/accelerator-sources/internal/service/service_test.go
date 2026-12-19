package service

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/sakullla/sakullla-plugins/plugins/accelerator-sources/internal/registry"
	"github.com/sakullla/sakullla-plugins/plugins/accelerator-sources/internal/sourceproxy"
	"github.com/sakullla/sakullla-plugins/plugins/accelerator-sources/internal/upstream"
)

type serviceResolver struct{}

func (serviceResolver) Lookup(context.Context, string) (upstream.DNSResult, error) {
	return upstream.DNSResult{Addresses: []net.IPAddr{{IP: net.ParseIP("8.8.8.8")}}, TTL: time.Minute}, nil
}

type loopbackResolver struct{}

func (loopbackResolver) Lookup(context.Context, string) (upstream.DNSResult, error) {
	return upstream.DNSResult{Addresses: []net.IPAddr{{IP: net.ParseIP("127.0.0.1")}}, TTL: time.Minute}, nil
}

func TestRegistryServiceExposesStandardV2Handler(t *testing.T) {
	endpoint, err := url.Parse("http://127.0.0.1")
	if err != nil {
		t.Fatal(err)
	}
	handler, err := NewHandler(Options{Registry: registry.Options{Sources: []registry.Source{{Name: "docker.io", Endpoint: endpoint, AllowHTTP: true, AllowPrivate: true}}}})
	if err != nil {
		t.Fatalf("new service: %v", err)
	}
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/v2/", nil))
	if recorder.Code != http.StatusOK || recorder.Header().Get("Docker-Distribution-Api-Version") != "registry/2.0" {
		t.Fatalf("unexpected v2 ping: status=%d headers=%v", recorder.Code, recorder.Header())
	}
}

func TestConnectionPoolServiceCloseIsIdempotent(t *testing.T) {
	endpoint, err := url.Parse("http://127.0.0.1")
	if err != nil {
		t.Fatal(err)
	}
	handler, err := NewHandler(Options{Registry: registry.Options{Sources: []registry.Source{{Name: "docker.io", Endpoint: endpoint, AllowHTTP: true, AllowPrivate: true}}}})
	if err != nil {
		t.Fatal(err)
	}
	if err := handler.Close(); err != nil {
		t.Fatal(err)
	}
	if err := handler.Close(); err != nil {
		t.Fatal(err)
	}
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/v2/example/app/manifests/latest", nil))
	if recorder.Code != http.StatusBadGateway {
		t.Fatalf("closed service used upstream state: status=%d body=%s", recorder.Code, recorder.Body.String())
	}
}

func TestServiceRoutesNpmPrefixesToSourceProxy(t *testing.T) {
	const fakeMetadata = `{"fake":"npm-metadata"}`
	var upstreamPaths []string
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		upstreamPaths = append(upstreamPaths, request.URL.Path)
		writer.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(writer, fakeMetadata)
	}))
	defer server.Close()
	endpoint, err := url.Parse(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	dockerEndpoint, err := url.Parse("http://127.0.0.1")
	if err != nil {
		t.Fatal(err)
	}
	manager, err := upstream.New(upstream.Options{Resolver: loopbackResolver{}})
	if err != nil {
		t.Fatal(err)
	}
	handler, err := NewHandler(Options{
		Upstream: manager,
		Registry: registry.Options{Sources: []registry.Source{{Name: "docker.io", Endpoint: dockerEndpoint, AllowHTTP: true, AllowPrivate: true}}},
		SourceProxy: sourceproxy.Options{
			Targets: map[string]*url.URL{
				"github.com":         endpoint,
				"registry.npmjs.org": endpoint,
			},
			AllowHTTP:    true,
			AllowPrivate: true,
		},
	})
	if err != nil {
		t.Fatalf("new service: %v", err)
	}
	defer func() { _ = handler.Close() }()
	for _, target := range []string{"/npm/express", "/registry.npmjs.org/express"} {
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, target, nil))
		if recorder.Code != http.StatusOK || recorder.Body.String() != fakeMetadata {
			t.Fatalf("%s did not stream fake npm upstream: status=%d body=%q", target, recorder.Code, recorder.Body.String())
		}
		if got := recorder.Header().Get("Content-Type"); got != "application/json" {
			t.Fatalf("%s did not hit source proxy passthrough headers: content-type=%q", target, got)
		}
	}
	if len(upstreamPaths) != 2 || upstreamPaths[0] != "/express" || upstreamPaths[1] != "/express" {
		t.Fatalf("npm prefixes did not resolve to the registry path: %v", upstreamPaths)
	}
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/github.com/owner/project", nil))
	if recorder.Code != http.StatusOK || recorder.Body.String() != fakeMetadata {
		t.Fatalf("existing github prefix regressed: status=%d body=%q", recorder.Code, recorder.Body.String())
	}
	recorder = httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/v2/", nil))
	if recorder.Code != http.StatusOK || recorder.Header().Get("Docker-Distribution-Api-Version") != "registry/2.0" {
		t.Fatalf("registry prefix regressed: status=%d headers=%v", recorder.Code, recorder.Header())
	}
	recorder = httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/", nil))
	if recorder.Code != http.StatusOK || recorder.Body.Len() == 0 || recorder.Header().Get("Content-Security-Policy") == "" {
		t.Fatalf("web fallback regressed: status=%d bytes=%d headers=%v", recorder.Code, recorder.Body.Len(), recorder.Header())
	}
}

func TestConnectionPoolExternalManagerSurvivesConstructionFailure(t *testing.T) {
	manager, err := upstream.New(upstream.Options{Resolver: serviceResolver{}})
	if err != nil {
		t.Fatal(err)
	}
	defer manager.Close()
	_, err = NewHandler(Options{
		Upstream: manager,
		SourceProxy: sourceproxy.Options{Targets: map[string]*url.URL{
			"github.com": {Scheme: "ftp", Host: "example.com"},
		}},
	})
	if err == nil {
		t.Fatal("invalid child handler unexpectedly constructed")
	}
	request := httptest.NewRequest(http.MethodGet, "https://example.com/file", nil)
	if _, prepareErr := manager.PrepareRequest(request, upstream.Policy{}); errors.Is(prepareErr, upstream.ErrClosed) {
		t.Fatal("service closed an externally owned manager after construction failure")
	}
}

func TestServiceSingleSlashNewEcosystemsAndSourcesAndProbeAPI(t *testing.T) {
	var upstreamHits atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		upstreamHits.Add(1)
		switch request.URL.Path {
		case "/v2/":
			writer.WriteHeader(http.StatusUnauthorized)
		default:
			writer.Header().Set("Content-Type", "text/plain")
			_, _ = io.WriteString(writer, "ok:"+request.URL.Path)
		}
	}))
	defer server.Close()
	endpoint, err := url.Parse(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	manager, err := upstream.New(upstream.Options{Resolver: loopbackResolver{}})
	if err != nil {
		t.Fatal(err)
	}
	handler, err := NewHandler(Options{
		Upstream: manager,
		Registry: registry.Options{Sources: []registry.Source{{Name: "docker.io", Endpoint: endpoint, AllowHTTP: true, AllowPrivate: true}}},
		SourceProxy: sourceproxy.Options{
			Targets: map[string]*url.URL{
				"github.com":             endpoint,
				"huggingface.co":         endpoint,
				"registry.npmjs.org":     endpoint,
				"pypi.org":               endpoint,
				"files.pythonhosted.org": endpoint,
				"proxy.golang.org":       endpoint,
				"sum.golang.org":         endpoint,
				"index.crates.io":        endpoint,
				"static.crates.io":       endpoint,
			},
			AllowHTTP:    true,
			AllowPrivate: true,
		},
	})
	if err != nil {
		t.Fatalf("new service: %v", err)
	}
	defer func() { _ = handler.Close() }()

	// Single-slash /https:/ and new ecosystems route cleanly.
	for _, route := range []string{
		"/https:/github.com/acme/repo/releases/download/v1/file",
		"/pypi/simple/requests/",
		"/goproxy/golang.org/x/text/@v/list",
		"/cargo/se/rd/serde",
	} {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, route, nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("route %s failed: status=%d body=%q", route, rec.Code, rec.Body.String())
		}
	}

	// /api/sources exposes active registries and ecosystems.
	sourcesRec := httptest.NewRecorder()
	handler.ServeHTTP(sourcesRec, httptest.NewRequest(http.MethodGet, "/api/sources", nil))
	if sourcesRec.Code != http.StatusOK {
		t.Fatalf("/api/sources failed: status=%d", sourcesRec.Code)
	}
	if !strings.Contains(sourcesRec.Body.String(), `"pypi"`) || !strings.Contains(sourcesRec.Body.String(), `"goproxy"`) || !strings.Contains(sourcesRec.Body.String(), `"cargo"`) {
		t.Fatalf("/api/sources missing ecosystems: %s", sourcesRec.Body.String())
	}

	// /api/probe rejects non-whitelisted / SSRF targets without hitting upstream.
	beforeReject := upstreamHits.Load()
	for _, bad := range []string{"/api/probe?target=http://127.0.0.1", "/api/probe?target=example.com"} {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, bad, nil))
		if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "UNSUPPORTED_PROBE_TARGET") {
			t.Fatalf("bad probe %s was not rejected: status=%d body=%s", bad, rec.Code, rec.Body.String())
		}
	}
	if upstreamHits.Load() != beforeReject {
		t.Fatalf("rejected probe hit upstream: before=%d after=%d", beforeReject, upstreamHits.Load())
	}

	// /api/probe succeeds for whitelisted targets and caches results for 15s.
	beforeProbe := upstreamHits.Load()
	probeRec := httptest.NewRecorder()
	handler.ServeHTTP(probeRec, httptest.NewRequest(http.MethodGet, "/api/probe?target=docker,github,pypi", nil))
	if probeRec.Code != http.StatusOK || !strings.Contains(probeRec.Body.String(), `"ok":true`) {
		t.Fatalf("probe failed: status=%d body=%s", probeRec.Code, probeRec.Body.String())
	}
	afterFirstProbe := upstreamHits.Load()
	if afterFirstProbe != beforeProbe+3 {
		t.Fatalf("expected 3 upstream probe calls, got %d", afterFirstProbe-beforeProbe)
	}
	cachedRec := httptest.NewRecorder()
	handler.ServeHTTP(cachedRec, httptest.NewRequest(http.MethodGet, "/api/probe?target=docker,github,pypi", nil))
	if cachedRec.Code != http.StatusOK || !strings.Contains(cachedRec.Body.String(), `"cached":true`) || upstreamHits.Load() != afterFirstProbe {
		t.Fatalf("second probe did not use cache: status=%d body=%s calls=%d", cachedRec.Code, cachedRec.Body.String(), upstreamHits.Load()-afterFirstProbe)
	}
}

func TestServiceProbeCancellationDoesNotPoisonSharedCache(t *testing.T) {
	var githubHits atomic.Int32
	var pypiHits atomic.Int32
	githubStarted := make(chan struct{}, 1)
	releaseGithub := make(chan struct{})

	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		switch request.URL.Path {
		case "/":
			githubHits.Add(1)
			select {
			case githubStarted <- struct{}{}:
			default:
			}
			select {
			case <-releaseGithub:
				writer.WriteHeader(http.StatusOK)
			case <-request.Context().Done():
				return
			}
		case "/simple/":
			pypiHits.Add(1)
			writer.WriteHeader(http.StatusOK)
		default:
			writer.WriteHeader(http.StatusOK)
		}
	}))
	defer server.Close()
	endpoint, err := url.Parse(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	manager, err := upstream.New(upstream.Options{Resolver: loopbackResolver{}})
	if err != nil {
		t.Fatal(err)
	}
	handler, err := NewHandler(Options{
		Upstream: manager,
		Registry: registry.Options{Sources: []registry.Source{{Name: "docker.io", Endpoint: endpoint, AllowHTTP: true, AllowPrivate: true}}},
		SourceProxy: sourceproxy.Options{
			Targets: map[string]*url.URL{
				"github.com": endpoint,
				"pypi.org":   endpoint,
			},
			AllowHTTP:    true,
			AllowPrivate: true,
		},
	})
	if err != nil {
		t.Fatalf("new service: %v", err)
	}
	defer func() { _ = handler.Close() }()

	// Caller A initiates the probe and cancels while upstream is in flight.
	ctxA, cancelA := context.WithCancel(context.Background())
	reqA := httptest.NewRequest(http.MethodGet, "/api/probe?target=github", nil).WithContext(ctxA)
	reqA.RemoteAddr = "203.0.113.10:1234"
	recA := httptest.NewRecorder()
	doneA := make(chan struct{})
	go func() {
		defer close(doneA)
		handler.ServeHTTP(recA, reqA)
	}()

	select {
	case <-githubStarted:
	case <-time.After(2 * time.Second):
		t.Fatal("probe did not reach upstream")
	}

	// Caller B joins the active singleflight before Caller A cancels.
	reqB := httptest.NewRequest(http.MethodGet, "/api/probe?target=github", nil)
	reqB.RemoteAddr = "203.0.113.11:1234"
	recB := httptest.NewRecorder()
	var wgB sync.WaitGroup
	wgB.Add(1)
	go func() {
		defer wgB.Done()
		handler.ServeHTTP(recB, reqB)
	}()

	// Give Caller B a brief moment to attach to the in-flight probe, then abort Caller A.
	time.Sleep(25 * time.Millisecond)
	cancelA()

	select {
	case <-doneA:
	case <-time.After(2 * time.Second):
		t.Fatal("canceled caller A did not return promptly")
	}

	// Release upstream; the detached singleflight probe must succeed for Caller B and populate cache.
	close(releaseGithub)
	wgB.Wait()

	var respB ProbeResponse
	if err := json.Unmarshal(recB.Body.Bytes(), &respB); err != nil {
		t.Fatalf("decode caller B response: %v body=%s", err, recB.Body.String())
	}
	if recB.Code != http.StatusOK || len(respB.Results) != 1 || !respB.Results[0].OK || respB.Results[0].StatusCode != http.StatusOK {
		t.Fatalf("concurrent waiter B got poisoned result: status=%d resp=%+v", recB.Code, respB)
	}

	// Subsequent Caller C must observe the cached healthy probe, not a canceled error.
	reqC := httptest.NewRequest(http.MethodGet, "/api/probe?target=github", nil)
	reqC.RemoteAddr = "203.0.113.12:1234"
	recC := httptest.NewRecorder()
	handler.ServeHTTP(recC, reqC)
	var respC ProbeResponse
	if err := json.Unmarshal(recC.Body.Bytes(), &respC); err != nil {
		t.Fatalf("decode caller C response: %v body=%s", err, recC.Body.String())
	}
	if !respC.Cached || len(respC.Results) != 1 || !respC.Results[0].OK || githubHits.Load() != 1 {
		t.Fatalf("subsequent caller C did not hit healthy cache: resp=%+v githubHits=%d", respC, githubHits.Load())
	}

	// An already-canceled request on an uncached target must not spawn upstream traffic or poison cache.
	preCanceledCtx, preCancel := context.WithCancel(context.Background())
	preCancel()
	reqPreCanceled := httptest.NewRequest(http.MethodGet, "/api/probe?target=pypi", nil).WithContext(preCanceledCtx)
	reqPreCanceled.RemoteAddr = "203.0.113.13:1234"
	recPreCanceled := httptest.NewRecorder()
	handler.ServeHTTP(recPreCanceled, reqPreCanceled)
	if pypiHits.Load() != 0 {
		t.Fatalf("already-canceled probe hit upstream: pypiHits=%d", pypiHits.Load())
	}
	reqLive := httptest.NewRequest(http.MethodGet, "/api/probe?target=pypi", nil)
	reqLive.RemoteAddr = "203.0.113.14:1234"
	recLive := httptest.NewRecorder()
	handler.ServeHTTP(recLive, reqLive)
	var respLive ProbeResponse
	if err := json.Unmarshal(recLive.Body.Bytes(), &respLive); err != nil {
		t.Fatalf("decode live pypi response: %v body=%s", err, recLive.Body.String())
	}
	if respLive.Cached || len(respLive.Results) != 1 || !respLive.Results[0].OK || pypiHits.Load() != 1 {
		t.Fatalf("live pypi probe after pre-canceled request failed: resp=%+v pypiHits=%d", respLive, pypiHits.Load())
	}
}
