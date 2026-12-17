package dockerapp

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestObserveAgentSWRCacheAndTransientRetry(t *testing.T) {
	now := time.Date(2026, 12, 16, 13, 0, 0, 0, time.UTC)
	var clockMu sync.Mutex
	var calls atomic.Int32
	var failFirst atomic.Bool
	failFirst.Store(true)

	source := AgentEngineSourceFunc(func(_ context.Context, agentID string) (AgentEngineReport, error) {
		n := calls.Add(1)
		if failFirst.Load() && n == 1 {
			return AgentEngineReport{}, errors.New("transient packet loss")
		}
		return AgentEngineReport{
			AgentID:   agentID,
			Online:    true,
			Installed: true,
			Version:   "27.5.1",
		}, nil
	})

	ctrl, err := NewController(ControllerConfig{
		UIEngineSource: source,
		EngineCacheTTL: 5 * time.Minute,
	})
	if err != nil {
		t.Fatalf("NewController: %v", err)
	}
	ctrl.runtimeNow = func() time.Time {
		clockMu.Lock()
		defer clockMu.Unlock()
		return now
	}

	// First call fails once then succeeds via automatic transient retry.
	report, err := ctrl.observeAgent(context.Background(), "agent-wan")
	if err != nil {
		t.Fatalf("observeAgent initial retry failed: %v", err)
	}
	if !report.Online || !report.Installed || report.Version != "27.5.1" {
		t.Fatalf("unexpected report: %+v", report)
	}
	if got := calls.Load(); got != 2 {
		t.Fatalf("expected 2 calls (initial + 1 retry), got %d", got)
	}

	// Subsequent calls within TTL hit cache without WAN RPC.
	for i := 0; i < 5; i++ {
		cachedReport, err := ctrl.observeAgent(context.Background(), "agent-wan")
		if err != nil || !cachedReport.Installed {
			t.Fatalf("cached observeAgent failed: %+v, %v", cachedReport, err)
		}
	}
	if got := calls.Load(); got != 2 {
		t.Fatalf("expected cache hits with 0 new RPCs, got total %d", got)
	}

	// Force refresh bypasses cache.
	failFirst.Store(false)
	refreshed, err := ctrl.observeAgentWithOptions(context.Background(), "agent-wan", true)
	if err != nil || !refreshed.Installed {
		t.Fatalf("forceRefresh observeAgent failed: %+v, %v", refreshed, err)
	}
	if got := calls.Load(); got != 3 {
		t.Fatalf("expected forceRefresh to issue 1 RPC, got total %d", got)
	}

	// Advance past TTL: stale-while-revalidate returns cached ready immediately
	// and refreshes in background.
	clockMu.Lock()
	now = now.Add(6 * time.Minute)
	clockMu.Unlock()

	staleReport, err := ctrl.observeAgent(context.Background(), "agent-wan")
	if err != nil || !staleReport.Installed {
		t.Fatalf("SWR observeAgent failed: %+v, %v", staleReport, err)
	}
	deadline := time.Now().Add(2 * time.Second)
	for calls.Load() < 4 && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if calls.Load() < 4 {
		t.Fatalf("expected background SWR refresh to run, total calls=%d", calls.Load())
	}
}

func TestRuntimeWarmupLoopPopulatesCacheAndStopsCleanly(t *testing.T) {
	var batchCalls atomic.Int32
	observer := BatchAppRuntimeObserverFunc(func(_ context.Context, agentID string, apps []App) (map[string]AppRuntimeObservation, error) {
		batchCalls.Add(1)
		out := make(map[string]AppRuntimeObservation, len(apps))
		for _, app := range apps {
			out[app.ID] = AppRuntimeObservation{
				Services: []ServiceRuntimeStatus{{Service: "web", State: RuntimeStateRunning}},
			}
		}
		return out, nil
	})
	ctrl, err := NewController(ControllerConfig{
		UIRuntimeObserver:         AppRuntimeObserverFunc(func(context.Context, App) (AppRuntimeObservation, error) { return AppRuntimeObservation{}, nil }),
		RuntimeWarmupInterval:     200 * time.Millisecond,
		RuntimeWarmupInitialDelay: 10 * time.Millisecond,
	})
	if err != nil {
		t.Fatalf("NewController: %v", err)
	}
	ctrl.uiRuntimeObserver = struct {
		AppRuntimeObserver
		BatchAppRuntimeObserver
	}{
		AppRuntimeObserver:      ctrl.uiRuntimeObserver,
		BatchAppRuntimeObserver: observer,
	}
	ctrl.apps = []App{{ID: "demo", AgentID: "agent-1", Compose: "services:\n  web:\n    image: nginx:1.27\n"}}
	epoch := &commitEpoch{generation: "gen-1"}
	epoch.live.Store(true)

	ctrl.mu.Lock()
	ctrl.epoch = epoch
	ctrl.startRuntimeWarmupLocked(epoch)
	ctrl.mu.Unlock()

	deadline := time.Now().Add(2 * time.Second)
	for batchCalls.Load() == 0 && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if batchCalls.Load() == 0 {
		t.Fatal("expected background warmup loop to run at least once")
	}

	// Runtime cache must already be warm.
	results := ctrl.observeAppsRuntimeCachedOrSchedule(ctrl.Apps())
	if res := results["demo"]; !res.OK || res.Checking {
		t.Fatalf("expected warm cached result, got %+v", res)
	}

	ctrl.mu.Lock()
	ctrl.stopRuntimeWarmupLocked()
	ctrl.mu.Unlock()
}

func TestAgentDockerPSCacheAndInvalidation(t *testing.T) {
	var psCalls atomic.Int32
	runner := CommandRunnerFunc(func(_ context.Context, _ string, name string, args ...string) ([]byte, error) {
		if name == "docker" && len(args) >= 2 && args[0] == "ps" {
			psCalls.Add(1)
			return []byte(`{"ID":"c1","Names":"demo-web-1","State":"running","Status":"Up 2 minutes","Labels":"com.docker.compose.project=demo,com.docker.compose.service=web"}` + "\n"), nil
		}
		return []byte{}, nil
	})
	ctrl, err := NewController(ControllerConfig{
		CommandRunner:         runner,
		AgentDockerPSCacheTTL: 3 * time.Second,
	})
	if err != nil {
		t.Fatalf("NewController: %v", err)
	}
	req := composeCallRequest{
		Action: "runtime-status-batch",
		Apps:   []composeRuntimeBatchItem{{AppID: "demo", Services: []string{"web"}}},
	}
	raw1, err := ctrl.observeComposeRuntimeStatusBatch(context.Background(), t.TempDir(), req)
	if err != nil {
		t.Fatalf("first batch probe: %v", err)
	}
	raw2, err := ctrl.observeComposeRuntimeStatusBatch(context.Background(), t.TempDir(), req)
	if err != nil {
		t.Fatalf("second batch probe: %v", err)
	}
	if string(raw1) != string(raw2) {
		t.Fatalf("cached output mismatch: %s vs %s", raw1, raw2)
	}
	if got := psCalls.Load(); got != 1 {
		t.Fatalf("expected 1 docker ps call with cache hit, got %d", got)
	}

	ctrl.invalidateAgentDockerPSCache()
	if _, err := ctrl.observeComposeRuntimeStatusBatch(context.Background(), t.TempDir(), req); err != nil {
		t.Fatalf("post-invalidate batch probe: %v", err)
	}
	if got := psCalls.Load(); got != 2 {
		t.Fatalf("expected 2 docker ps calls after invalidation, got %d", got)
	}
}

func TestFetchRegistryDocumentRetriesTransientGatewayError(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if hits.Add(1) == 1 {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"tags": []string{"v1.0.0"}})
	}))
	defer srv.Close()

	prev := imageTagHTTPClient
	imageTagHTTPClient = srv.Client()
	defer func() { imageTagHTTPClient = prev }()

	parsed, err := url.Parse(srv.URL)
	if err != nil {
		t.Fatalf("parse server url: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	body, _, err := fetchRegistryDocumentWithToken(ctx, parsed, "application/json", "")
	if err != nil {
		t.Fatalf("expected retry to recover from transient 503, got err=%v", err)
	}
	if hits.Load() != 2 {
		t.Fatalf("expected 2 attempts, got %d", hits.Load())
	}
	if len(body) == 0 {
		t.Fatal("expected non-empty body")
	}
}

func TestHighLatencySWRCacheSingleflightRetryAndFailureBackoff(t *testing.T) {
	t.Parallel()

	t.Run("concurrent callers deduplicate via singleflight under simulated WAN latency", func(t *testing.T) {
		t.Parallel()
		var rpcCalls atomic.Int32
		ctrl, err := NewController(ControllerConfig{})
		if err != nil {
			t.Fatalf("NewController: %v", err)
		}
		app := App{ID: "demo", AgentID: "agent-wan", Compose: "services:\n  web:\n    image: nginx:1.27\n"}
		observer := NodeStatsObserverFunc(func(_ context.Context, agentID string, _ []App) (NodeStatsSnapshot, error) {
			rpcCalls.Add(1)
			time.Sleep(120 * time.Millisecond) // simulated high-RTT WAN round-trip
			return NodeStatsSnapshot{
				AgentID:   agentID,
				Supported: true,
				Available: true,
				Apps: map[string]AppStatsSnapshot{
					"demo": {AppID: "demo", Services: []ContainerResourceStat{{Service: "web", Available: true, CPUPercent: 4.2}}},
				},
			}, nil
		})

		const callers = 8
		var wg sync.WaitGroup
		errs := make(chan error, callers)
		for i := 0; i < callers; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				snap, callErr := ctrl.ObserveNodeStatsCached(context.Background(), observer, "agent-wan", []App{app}, false)
				if callErr != nil || !snap.Available || snap.Apps["demo"].Services[0].CPUPercent != 4.2 {
					errs <- errors.New("unexpected stats result")
				}
			}()
		}
		wg.Wait()
		close(errs)
		for e := range errs {
			t.Fatal(e)
		}
		if got := rpcCalls.Load(); got != 1 {
			t.Fatalf("expected singleflight to coalesce %d callers into 1 RPC, got %d", callers, got)
		}
	})

	t.Run("transient packet loss auto-retries once and persistent failure engages 15s failure cache", func(t *testing.T) {
		t.Parallel()
		now := time.Date(2026, 12, 17, 10, 0, 0, 0, time.UTC)
		var clockMu sync.Mutex
		ctrl, err := NewController(ControllerConfig{})
		if err != nil {
			t.Fatalf("NewController: %v", err)
		}
		ctrl.runtimeNow = func() time.Time {
			clockMu.Lock()
			defer clockMu.Unlock()
			return now
		}
		// Use short retry delay in unit test for speed while preserving real budget check.
		aux := ctrl.auxCaches()
		aux.resourcesCache.retryDelay = 10 * time.Millisecond

		var calls atomic.Int32
		handle := &stubNodeResourcesHandle{
			observe: func(_ context.Context, agentID string) (NodeResourcesSnapshot, error) {
				if calls.Add(1) == 1 {
					return NodeResourcesSnapshot{}, errors.New("simulated packet loss")
				}
				return NodeResourcesSnapshot{
					AgentID:          agentID,
					Supported:        true,
					DetailsSupported: true,
					Images:           []NodeImageItem{{ID: "img1", Ref: "nginx:1.27"}},
					Volumes:          []NodeVolumeItem{},
					Networks:         []NodeNetworkItem{},
				}, nil
			},
		}
		snap, err := ctrl.ObserveNodeResourcesCached(context.Background(), handle, "agent-lossy", false)
		if err != nil || !snap.Supported || len(snap.Images) != 1 {
			t.Fatalf("expected transient packet-loss retry to succeed, snap=%+v err=%v", snap, err)
		}
		if got := calls.Load(); got != 2 {
			t.Fatalf("expected strictly 2 calls (initial + 1 retry), got %d", got)
		}

		// Advance past 60s TTL -> SWR returns stale immediately and refreshes in background.
		clockMu.Lock()
		now = now.Add(65 * time.Second)
		clockMu.Unlock()
		staleSnap, err := ctrl.ObserveNodeResourcesCached(context.Background(), handle, "agent-lossy", false)
		if err != nil || !staleSnap.Stale || !staleSnap.Refreshing {
			t.Fatalf("expected SWR stale+refreshing hit, got %+v err=%v", staleSnap, err)
		}
		deadline := time.Now().Add(2 * time.Second)
		for calls.Load() < 3 && time.Now().Before(deadline) {
			time.Sleep(10 * time.Millisecond)
		}
		if calls.Load() < 3 {
			t.Fatalf("expected background SWR refresh to fire, calls=%d", calls.Load())
		}

		// Persistent failure on a separate node engages 15s short failure cache.
		var failCalls atomic.Int32
		failing := &stubNodeResourcesHandle{
			observe: func(_ context.Context, _ string) (NodeResourcesSnapshot, error) {
				failCalls.Add(1)
				return NodeResourcesSnapshot{}, errors.New("wan blackhole")
			},
		}
		if _, err := ctrl.ObserveNodeResourcesCached(context.Background(), failing, "agent-blackhole", false); err == nil {
			t.Fatal("expected blackhole error")
		}
		initialFailCalls := failCalls.Load()
		if initialFailCalls != 2 {
			t.Fatalf("expected initial + 1 retry = 2 calls, got %d", initialFailCalls)
		}
		// Immediate repeated requests within 15s failure cache trigger 0 new RPCs.
		for i := 0; i < 4; i++ {
			if _, err := ctrl.ObserveNodeResourcesCached(context.Background(), failing, "agent-blackhole", false); err == nil {
				t.Fatal("expected cached failure")
			}
		}
		if failCalls.Load() != initialFailCalls {
			t.Fatalf("failure short cache did not prevent retry storm: calls=%d want %d", failCalls.Load(), initialFailCalls)
		}

		// Offline / unsupported errors are NEVER retried.
		var offlineCalls atomic.Int32
		offline := &stubNodeResourcesHandle{
			observe: func(_ context.Context, _ string) (NodeResourcesSnapshot, error) {
				offlineCalls.Add(1)
				return NodeResourcesSnapshot{}, ErrAgentOffline
			},
		}
		if _, err := ctrl.ObserveNodeResourcesCached(context.Background(), offline, "agent-offline", false); !errors.Is(err, ErrAgentOffline) {
			t.Fatalf("expected ErrAgentOffline, got %v", err)
		}
		if offlineCalls.Load() != 1 {
			t.Fatalf("offline error must not be retried, got %d calls", offlineCalls.Load())
		}
	})

	t.Run("fleet stats isolates hanging node timeout without stalling healthy nodes", func(t *testing.T) {
		t.Parallel()
		ctrl, err := NewController(ControllerConfig{})
		if err != nil {
			t.Fatalf("NewController: %v", err)
		}
		aux := ctrl.auxCaches()
		aux.fleetPerNodeTimeout = 120 * time.Millisecond
		aux.statsCache.probeTimeout = 2 * time.Second
		aux.statsCache.retryDelay = 10 * time.Millisecond

		apps := []App{
			{ID: "a1", AgentID: "agent-fast-1", Compose: "services:\n  web:\n    image: nginx:1.27\n"},
			{ID: "a2", AgentID: "agent-fast-2", Compose: "services:\n  web:\n    image: nginx:1.27\n"},
			{ID: "a3", AgentID: "agent-hang", Compose: "services:\n  web:\n    image: nginx:1.27\n"},
		}
		observer := NodeStatsObserverFunc(func(ctx context.Context, agentID string, _ []App) (NodeStatsSnapshot, error) {
			if agentID == "agent-hang" {
				select {
				case <-ctx.Done():
					return NodeStatsSnapshot{}, ctx.Err()
				case <-time.After(2 * time.Second):
					return NodeStatsSnapshot{}, errors.New("too slow")
				}
			}
			time.Sleep(20 * time.Millisecond)
			return NodeStatsSnapshot{
				AgentID:   agentID,
				Supported: true,
				Available: true,
				Apps: map[string]AppStatsSnapshot{
					apps[0].ID: {AppID: apps[0].ID, Services: []ContainerResourceStat{{Service: "web", Available: true, CPUPercent: 1.0}}},
				},
			}, nil
		})

		started := time.Now()
		fleet := ctrl.ObserveFleetStatsCached(context.Background(), observer, apps, true)
		elapsed := time.Since(started)
		if elapsed > 1*time.Second {
			t.Fatalf("fleet stats stalled on hanging node: elapsed=%v", elapsed)
		}
		if !fleet["agent-fast-1"].Available || !fleet["agent-fast-2"].Available {
			t.Fatalf("expected healthy nodes to succeed despite hanging peer: %+v", fleet)
		}
		if fleet["agent-hang"].Available || fleet["agent-hang"].Error == "" {
			t.Fatalf("expected hanging node to fail cleanly with error: %+v", fleet["agent-hang"])
		}
	})
}

type stubNodeResourcesHandle struct {
	observe func(context.Context, string) (NodeResourcesSnapshot, error)
	remove  func(context.Context, string, string) (NodeImageRemoveResult, error)
}

func (s *stubNodeResourcesHandle) ObserveNodeResources(ctx context.Context, agentID string) (NodeResourcesSnapshot, error) {
	return s.observe(ctx, agentID)
}

func (s *stubNodeResourcesHandle) RemoveUnusedImage(ctx context.Context, agentID, imageRef string) (NodeImageRemoveResult, error) {
	if s.remove == nil {
		return NodeImageRemoveResult{}, nil
	}
	return s.remove(ctx, agentID, imageRef)
}
