package dockerapp

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestObserveComposeRuntimeStatusBoundedConcurrencyAndAllowlistedArgv(t *testing.T) {
	t.Parallel()
	root := t.TempDir()

	var (
		mu         sync.Mutex
		calls      [][]string
		inFlight   atomic.Int32
		maxFlight  atomic.Int32
		gate       = make(chan struct{})
		fourActive = make(chan struct{})
		closedGate sync.Once
	)

	runner := CommandRunnerFunc(func(_ context.Context, _ string, name string, args ...string) ([]byte, error) {
		if name != "docker" {
			t.Errorf("unexpected executable %q", name)
		}
		mu.Lock()
		calls = append(calls, append([]string{name}, args...))
		mu.Unlock()

		cur := inFlight.Add(1)
		for {
			prev := maxFlight.Load()
			if cur <= prev || maxFlight.CompareAndSwap(prev, cur) {
				break
			}
		}
		if cur == runtimeStatusConcurrency {
			closedGate.Do(func() { close(fourActive) })
		}
		select {
		case <-gate:
		case <-time.After(150 * time.Millisecond):
		}
		inFlight.Add(-1)

		service := args[len(args)-1]
		switch service {
		case "s1":
			return []byte(`time="2026-12-07T00:00:00Z" level=warning msg="version is obsolete"` + "\n" +
				`{"Service":"s1","State":"running","Health":"healthy","Status":"Up 2 hours (healthy)","ExitCode":0}`), nil
		case "s2":
			return []byte(`[{"Service":"s2","State":"exited","Status":"Exited (137) 10 seconds ago","ExitCode":137}]`), nil
		case "s3":
			return []byte(`WARN[0000] compose warning` + "\n"), nil
		case "s4":
			return []byte(`{"Service":"s4","State":"running","Health":"starting","Status":"Up 5 seconds (health: starting)","ExitCode":0}`), nil
		case "s5":
			return []byte(`{"Service":"s5","State":"restarting","Status":"Restarting (1) 2 seconds ago","ExitCode":1}`), nil
		case "s6":
			return []byte(`{"Service":"s6","State":"running","Health":"unhealthy","Status":"Up 1 hour (unhealthy)","ExitCode":0}`), nil
		default:
			return nil, nil
		}
	})

	go func() {
		select {
		case <-fourActive:
			close(gate)
		case <-time.After(300 * time.Millisecond):
			close(gate)
		}
	}()

	controller := newCallController(t, root, runner, nil)
	payload, err := json.Marshal(map[string]any{
		"action":   "runtime-status",
		"app_id":   "stack",
		"services": []string{"s1", "s2", "s3", "s4", "s5", "s6"},
	})
	if err != nil {
		t.Fatal(err)
	}
	raw, err := controller.Call(context.Background(), "generation-1", pluginCallComposeName, payload)
	if err != nil {
		t.Fatalf("runtime-status failed: %v", err)
	}
	if peak := maxFlight.Load(); peak > runtimeStatusConcurrency {
		t.Fatalf("peak concurrency = %d, want <= %d", peak, runtimeStatusConcurrency)
	}

	mu.Lock()
	defer mu.Unlock()
	if len(calls) != 6 {
		t.Fatalf("expected 6 compose ps calls, got %d", len(calls))
	}
	for _, argv := range calls {
		if len(argv) != 6 || argv[0] != "docker" || argv[1] != "compose" || argv[2] != "ps" || argv[3] != "--all" || argv[4] != "--format=json" {
			t.Fatalf("non-allowlisted argv: %v", argv)
		}
	}

	var obs AppRuntimeObservation
	if err := json.Unmarshal(raw, &obs); err != nil {
		t.Fatal(err)
	}
	want := []ServiceRuntimeStatus{
		{Service: "s1", State: RuntimeStateRunning, Health: "healthy", Status: "Up 2 hours (healthy)"},
		{Service: "s2", State: RuntimeStateExited, Status: "Exited (137) 10 seconds ago", ExitCode: 137},
		{Service: "s3", State: RuntimeStateMissing},
		{Service: "s4", State: RuntimeStateStarting, Health: "starting", Status: "Up 5 seconds (health: starting)"},
		{Service: "s5", State: RuntimeStateRestarting, Status: "Restarting (1) 2 seconds ago", ExitCode: 1},
		{Service: "s6", State: RuntimeStateUnhealthy, Health: "unhealthy", Status: "Up 1 hour (unhealthy)"},
	}
	if !reflect.DeepEqual(obs.Services, want) {
		t.Fatalf("services = %#v\nwant     = %#v", obs.Services, want)
	}
}

func TestAggregateServiceRuntimeStatusWorstSeverity(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name     string
		rows     []composeContainerStatus
		want     string
		wantExit int
	}{
		{
			name: "missing when empty",
			rows: nil,
			want: RuntimeStateMissing,
		},
		{
			name: "unhealthy beats restarting and exited",
			rows: []composeContainerStatus{
				{Service: "web", State: "running", Health: "healthy"},
				{Service: "web", State: "restarting", ExitCode: 1},
				{Service: "web", State: "running", Health: "unhealthy", Status: "Up 1m (unhealthy)"},
			},
			want: RuntimeStateUnhealthy,
		},
		{
			name: "restarting beats exited and dead",
			rows: []composeContainerStatus{
				{Service: "web", State: "exited", ExitCode: 137},
				{Service: "web", State: "restarting", ExitCode: 1},
			},
			want:     RuntimeStateRestarting,
			wantExit: 1,
		},
		{
			name: "exited beats paused and starting",
			rows: []composeContainerStatus{
				{Service: "web", State: "paused"},
				{Service: "web", State: "exited", ExitCode: 0},
				{Service: "web", State: "exited", ExitCode: 137},
			},
			want:     RuntimeStateExited,
			wantExit: 137,
		},
		{
			name: "paused beats starting",
			rows: []composeContainerStatus{
				{Service: "web", State: "running", Health: "starting"},
				{Service: "web", State: "paused"},
			},
			want: RuntimeStatePaused,
		},
		{
			name: "starting beats created and running",
			rows: []composeContainerStatus{
				{Service: "web", State: "running", Health: "healthy"},
				{Service: "web", State: "created"},
				{Service: "web", State: "running", Health: "starting"},
			},
			want: RuntimeStateStarting,
		},
		{
			name: "created beats running",
			rows: []composeContainerStatus{
				{Service: "web", State: "running"},
				{Service: "web", State: "created"},
			},
			want: RuntimeStateCreated,
		},
		{
			name: "ignores other service rows",
			rows: []composeContainerStatus{
				{Service: "db", State: "exited", ExitCode: 1},
				{Service: "web", State: "running", Health: "healthy"},
			},
			want: RuntimeStateRunning,
		},
		{
			name: "exited with stale unhealthy health preserves exited state",
			rows: []composeContainerStatus{
				{Service: "web", State: "exited", Health: "unhealthy", ExitCode: 137},
			},
			want:     RuntimeStateExited,
			wantExit: 137,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := aggregateServiceRuntimeStatus("web", tc.rows)
			if got.State != tc.want || got.ExitCode != tc.wantExit {
				t.Fatalf("got=%+v want state=%q exit=%d", got, tc.want, tc.wantExit)
			}
		})
	}
}

func TestObserveComposeRuntimeStatusRejectsInvalidServiceAndSanitizesFailure(t *testing.T) {
	t.Parallel()
	runner := CommandRunnerFunc(func(context.Context, string, string, ...string) ([]byte, error) {
		return []byte("cannot connect unix:///var/run/docker.sock secret=fixture"), errors.New("exit status 1")
	})
	controller := newCallController(t, t.TempDir(), runner, nil)

	invalid, _ := json.Marshal(map[string]any{"action": "runtime-status", "app_id": "stack", "services": []string{"--all"}})
	if _, err := controller.Call(context.Background(), "generation-1", pluginCallComposeName, invalid); !errors.Is(err, ErrUnknownService) {
		t.Fatalf("invalid service err=%v want ErrUnknownService", err)
	}

	valid, _ := json.Marshal(map[string]any{"action": "runtime-status", "app_id": "stack", "services": []string{"web"}})
	_, err := controller.Call(context.Background(), "generation-1", pluginCallComposeName, valid)
	if err == nil || !strings.Contains(err.Error(), "compose runtime-status failed") {
		t.Fatalf("runtime-status failure err=%v", err)
	}
	if strings.Contains(err.Error(), "docker.sock") || strings.Contains(err.Error(), "fixture") {
		t.Fatalf("runtime-status failure leaked details: %v", err)
	}
}

func TestControllerRuntimeCacheTTLRefreshAndWriteInvalidation(t *testing.T) {
	now := time.Date(2026, 12, 7, 12, 0, 0, 0, time.UTC)
	var probes atomic.Int32
	var stateMu sync.Mutex
	currentState := RuntimeStateRunning

	observer := AppRuntimeObserverFunc(func(_ context.Context, _ App) (AppRuntimeObservation, error) {
		probes.Add(1)
		stateMu.Lock()
		st := currentState
		stateMu.Unlock()
		return AppRuntimeObservation{
			Services: []ServiceRuntimeStatus{
				{Service: "web", State: st, Health: "healthy", Status: "Up 1m"},
			},
		}, nil
	})
	controller := newUIControllerWithOptions(t, uiControllerOptions{
		runtimeObserver: observer,
	})
	controller.runtimeNow = func() time.Time { return now }

	created := uiDeployCompose(t, controller, "media", "agent-1", "services:\n  web:\n    image: nginx:1.27\n")
	if created.Code != http.StatusOK {
		t.Fatalf("deploy status=%d body=%s", created.Code, created.Body.String())
	}
	probes.Store(0)
	controller.invalidateRuntimeCache("media")

	getList := func(path string) appAPIResponse {
		t.Helper()
		rec := httptest.NewRecorder()
		controller.ServeHTTP(rec, uiRequest(http.MethodGet, path, ""))
		if rec.Code != http.StatusOK {
			t.Fatalf("GET %s status=%d body=%s", path, rec.Code, rec.Body.String())
		}
		var resp appAPIResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
			t.Fatal(err)
		}
		return resp
	}

	// 1. Cold fetch probes once.
	first := getList("/api/apps?agent_id=agent-1")
	if probes.Load() != 1 || len(first.Apps) != 1 || first.Apps[0].RuntimeProbe != RuntimeProbeOK || first.Apps[0].Status != OpsStatusRunning {
		t.Fatalf("first fetch probes=%d apps=%+v", probes.Load(), first.Apps)
	}

	// 2. Within 15s TTL: cached (no new probe).
	now = now.Add(10 * time.Second)
	_ = getList("/api/apps?agent_id=agent-1")
	if probes.Load() != 1 {
		t.Fatalf("expected cache hit within 15s, probes=%d", probes.Load())
	}

	// 3. Explicit ?refresh=1 bypasses TTL.
	_ = getList("/api/apps?agent_id=agent-1&refresh=1")
	if probes.Load() != 2 {
		t.Fatalf("expected ?refresh=1 to bypass cache, probes=%d", probes.Load())
	}

	// 4. Advance past 15s TTL -> probes again.
	now = now.Add(16 * time.Second)
	_ = getList("/api/apps?agent_id=agent-1")
	if probes.Load() != 3 {
		t.Fatalf("expected TTL expiry to re-probe, probes=%d", probes.Load())
	}

	// 5. Write operation (stop) invalidates cache immediately.
	stateMu.Lock()
	currentState = RuntimeStateExited
	stateMu.Unlock()
	stopRec := httptest.NewRecorder()
	controller.ServeHTTP(stopRec, uiJSONRequest(http.MethodPost, "/api/apps/media/stop", `{}`))
	if stopRec.Code != http.StatusOK {
		t.Fatalf("stop status=%d body=%s", stopRec.Code, stopRec.Body.String())
	}
	if probes.Load() != 4 {
		t.Fatalf("expected stop write op to invalidate cache and re-probe, probes=%d", probes.Load())
	}
	var stopResp appAPIResponse
	if err := json.Unmarshal(stopRec.Body.Bytes(), &stopResp); err != nil {
		t.Fatal(err)
	}
	if len(stopResp.Apps) != 1 || stopResp.Apps[0].Status != OpsStatusStopped {
		t.Fatalf("stopped app view=%+v", stopResp.Apps)
	}

	// 6. Detail GET /api/apps/{id}?refresh=1 bypasses cache too.
	detailRec := httptest.NewRecorder()
	controller.ServeHTTP(detailRec, uiRequest(http.MethodGet, "/api/apps/media?refresh=1", ""))
	if detailRec.Code != http.StatusOK || probes.Load() != 5 {
		t.Fatalf("detail refresh status=%d probes=%d", detailRec.Code, probes.Load())
	}
}

func TestAppViewRuntimeStatusDerivationPartialAnomalyAndOpsDocumentInvariant(t *testing.T) {
	t.Parallel()
	app := App{
		ID:      "stack",
		AgentID: "agent-1",
		Compose: "services:\n  web:\n    image: nginx:1.27\n  db:\n    image: postgres:16\n",
	}

	cases := []struct {
		name           string
		running        bool
		deployment     Deployment
		services       []ServiceRuntimeStatus
		wantStatus     string
		wantSummarySub string
	}{
		{
			name:    "all running",
			running: true,
			services: []ServiceRuntimeStatus{
				{Service: "web", State: RuntimeStateRunning, Health: "healthy", Status: "Up 3h (healthy)"},
				{Service: "db", State: RuntimeStateRunning, Status: "Up 3h"},
			},
			wantStatus:     OpsStatusRunning,
			wantSummarySub: "2/2 运行中",
		},
		{
			name:    "partial anomaly when one exited",
			running: true,
			services: []ServiceRuntimeStatus{
				{Service: "web", State: RuntimeStateRunning, Health: "healthy"},
				{Service: "db", State: RuntimeStateExited, ExitCode: 137, Status: "Exited (137) 1m ago"},
			},
			wantStatus:     OpsStatusPartialAnomaly,
			wantSummarySub: "db 异常退出(137)",
		},
		{
			name:    "partial anomaly when one unhealthy",
			running: true,
			services: []ServiceRuntimeStatus{
				{Service: "web", State: RuntimeStateRunning},
				{Service: "db", State: RuntimeStateUnhealthy, Health: "unhealthy"},
			},
			wantStatus:     OpsStatusPartialAnomaly,
			wantSummarySub: "db 不健康",
		},
		{
			name:    "unhealthy when expected running and all crashed",
			running: true,
			services: []ServiceRuntimeStatus{
				{Service: "web", State: RuntimeStateExited, ExitCode: 1},
				{Service: "db", State: RuntimeStateRestarting, ExitCode: 1},
			},
			wantStatus:     OpsStatusUnhealthy,
			wantSummarySub: "0/2 运行中",
		},
		{
			name:    "stopped when all missing",
			running: true,
			services: []ServiceRuntimeStatus{
				{Service: "web", State: RuntimeStateMissing},
				{Service: "db", State: RuntimeStateMissing},
			},
			wantStatus:     OpsStatusStopped,
			wantSummarySub: "容器未创建",
		},
		{
			name:    "stopped when user stopped and containers exited with SIGTERM 143",
			running: false,
			services: []ServiceRuntimeStatus{
				{Service: "web", State: RuntimeStateExited, ExitCode: 143},
				{Service: "db", State: RuntimeStateExited, ExitCode: 0},
			},
			wantStatus:     OpsStatusStopped,
			wantSummarySub: "已停止",
		},
		{
			name:    "stopped when user stopped even if exited container carries stale unhealthy health",
			running: false,
			services: []ServiceRuntimeStatus{
				{Service: "web", State: RuntimeStateExited, Health: "unhealthy", ExitCode: 137},
				{Service: "db", State: RuntimeStateExited, ExitCode: 0},
			},
			wantStatus:     OpsStatusStopped,
			wantSummarySub: "已停止",
		},
		{
			name:       "publishing deployment overrides container states",
			running:    true,
			deployment: Deployment{Phase: PhaseStarting},
			services: []ServiceRuntimeStatus{
				{Service: "web", State: RuntimeStateExited, ExitCode: 1},
				{Service: "db", State: RuntimeStateMissing},
			},
			wantStatus: OpsStatusPublishing,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			view := projectAppView(app, tc.running, tc.deployment, "", nil, nil)
			applyRuntimeObservation(&view, tc.running, tc.deployment, appRuntimeProbeResult{
				Enabled:     true,
				OK:          true,
				Observation: AppRuntimeObservation{Services: tc.services},
			})
			if view.Status != tc.wantStatus {
				t.Fatalf("status=%q want %q (summary=%q)", view.Status, tc.wantStatus, view.RuntimeSummary)
			}
			if view.RuntimeProbe != RuntimeProbeOK {
				t.Fatalf("runtime_probe=%q want %q", view.RuntimeProbe, RuntimeProbeOK)
			}
			if tc.wantSummarySub != "" && !strings.Contains(view.RuntimeSummary, tc.wantSummarySub) {
				t.Fatalf("runtime_summary=%q missing %q", view.RuntimeSummary, tc.wantSummarySub)
			}
			if tc.wantStatus == OpsStatusPartialAnomaly {
				if !hasOpsAction(view.Actions, OpsActionRestart) || !hasOpsAction(view.Actions, OpsActionStop) {
					t.Fatalf("partial anomaly actions=%+v", view.Actions)
				}
			}
			if tc.wantStatus == OpsStatusUnhealthy && tc.deployment.publicationStatus() != AppStatusUnhealthy {
				if !hasOpsAction(view.Actions, OpsActionStart) || !hasOpsAction(view.Actions, OpsActionRestart) || !hasOpsAction(view.Actions, OpsActionStop) || hasOpsAction(view.Actions, OpsActionUpdate) {
					t.Fatalf("runtime unhealthy actions=%+v want start/restart/stop without rollout-only update", view.Actions)
				}
			}
		})
	}

	// Verify OpsDocument closed 6-field / 5-status contract remains untouched.
	doc := ProjectOpsDocumentFromRuntime(app, true, false, Deployment{}, UpdatePolicy{}, "")
	encoded, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	var fields map[string]any
	if err := json.Unmarshal(encoded, &fields); err != nil {
		t.Fatal(err)
	}
	if len(fields) != len(DefaultOpsFields()) || doc.Status != OpsStatusRunning {
		t.Fatalf("OpsDocument drifted: %s", encoded)
	}
}

func TestAppViewRuntimeProbeFailureNeverFakesRunning(t *testing.T) {
	now := time.Date(2026, 12, 7, 12, 0, 0, 0, time.UTC)
	var failProbe atomic.Bool
	var obsMu sync.Mutex
	obsResult := AppRuntimeObservation{
		Services: []ServiceRuntimeStatus{
			{Service: "web", State: RuntimeStateRunning, Health: "healthy"},
			{Service: "db", State: RuntimeStateRunning, Health: "healthy"},
		},
	}

	observer := AppRuntimeObserverFunc(func(_ context.Context, _ App) (AppRuntimeObservation, error) {
		if failProbe.Load() {
			return AppRuntimeObservation{}, ErrAgentOffline
		}
		obsMu.Lock()
		defer obsMu.Unlock()
		return obsResult, nil
	})

	controller := newUIControllerWithOptions(t, uiControllerOptions{
		runtimeObserver: observer,
		config: `{"apps":[{"id":"stack","agent_id":"agent-1","generation":"generation-1",` +
			`"compose":"services:\n  web:\n    image: nginx:1.27\n  db:\n    image: postgres:16\n"}]}`,
	})
	controller.runtimeNow = func() time.Time { return now }

	fetch := func() appView {
		t.Helper()
		rec := httptest.NewRecorder()
		controller.ServeHTTP(rec, uiRequest(http.MethodGet, "/api/apps/stack", ""))
		if rec.Code != http.StatusOK {
			t.Fatalf("GET detail status=%d body=%s", rec.Code, rec.Body.String())
		}
		var resp appAPIResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
			t.Fatal(err)
		}
		return *resp.App
	}

	// 1. Cold start offline: must NOT fake "运行中", and still exposes start/restart/stop (not rollout-only update).
	failProbe.Store(true)
	cold := fetch()
	if cold.RuntimeProbe != RuntimeProbeUnavailable || cold.RuntimeError == "" || cold.Status == OpsStatusRunning {
		t.Fatalf("cold offline view faked running or missed error: %+v", cold)
	}
	if !hasOpsAction(cold.Actions, OpsActionStart) || !hasOpsAction(cold.Actions, OpsActionRestart) || hasOpsAction(cold.Actions, OpsActionUpdate) {
		t.Fatalf("cold offline actions=%+v want start/restart without rollout-only update", cold.Actions)
	}

	// 2. Node comes online and is running, then goes offline after TTL expires: still must NOT fake "运行中".
	failProbe.Store(false)
	online := fetch()
	if online.RuntimeProbe != RuntimeProbeOK || online.Status != OpsStatusRunning {
		t.Fatalf("online view=%+v", online)
	}
	now = now.Add(20 * time.Second)
	failProbe.Store(true)
	afterOffline := fetch()
	if afterOffline.RuntimeProbe != RuntimeProbeUnavailable || afterOffline.Status == OpsStatusRunning {
		t.Fatalf("offline after online faked running: %+v", afterOffline)
	}
	for _, svc := range afterOffline.ServiceImages {
		if svc.RuntimeState == RuntimeStateRunning {
			t.Fatalf("stale running service badge retained on offline probe: %+v", svc)
		}
	}

	// 3. Previously partial-anomaly, then offline: preserves partial-anomaly without faking "运行中".
	failProbe.Store(false)
	obsMu.Lock()
	obsResult = AppRuntimeObservation{
		Services: []ServiceRuntimeStatus{
			{Service: "web", State: RuntimeStateRunning},
			{Service: "db", State: RuntimeStateUnhealthy, Health: "unhealthy"},
		},
	}
	obsMu.Unlock()
	now = now.Add(20 * time.Second)
	partial := fetch()
	if partial.Status != OpsStatusPartialAnomaly {
		t.Fatalf("expected partial anomaly, got %+v", partial)
	}
	now = now.Add(20 * time.Second)
	failProbe.Store(true)
	partialOffline := fetch()
	if partialOffline.RuntimeProbe != RuntimeProbeUnavailable || partialOffline.Status != OpsStatusPartialAnomaly {
		t.Fatalf("expected retained partial anomaly on probe failure, got %+v", partialOffline)
	}
}

func TestObserveAppsRuntimeHangingAgentDoesNotStarveCachedOrOnlineAgents(t *testing.T) {
	now := time.Date(2026, 12, 7, 12, 0, 0, 0, time.UTC)
	var cachedProbed atomic.Bool
	observer := AppRuntimeObserverFunc(func(ctx context.Context, app App) (AppRuntimeObservation, error) {
		if app.ID == "z-cached" {
			cachedProbed.Store(true)
		}
		if app.AgentID == "agent-hang" {
			<-ctx.Done()
			return AppRuntimeObservation{}, ctx.Err()
		}
		return AppRuntimeObservation{
			Services: []ServiceRuntimeStatus{
				{Service: "web", State: RuntimeStateRunning, Health: "healthy", Status: "Up 2m"},
			},
		}, nil
	})

	catalog := NewReportedEngineCatalog()
	catalog.Replace(AgentEngineReport{AgentID: "agent-hang", Online: true, Installed: true, Version: "27.1.1"})
	catalog.Replace(AgentEngineReport{AgentID: "agent-online", Online: true, Installed: true, Version: "27.1.1"})

	const compose = `services:\n  web:\n    image: nginx:1.27\n`
	config := `{"apps":[` +
		`{"id":"a1","agent_id":"agent-hang","generation":"generation-1","compose":"` + compose + `"},` +
		`{"id":"a2","agent_id":"agent-hang","generation":"generation-1","compose":"` + compose + `"},` +
		`{"id":"a3","agent_id":"agent-hang","generation":"generation-1","compose":"` + compose + `"},` +
		`{"id":"a4","agent_id":"agent-hang","generation":"generation-1","compose":"` + compose + `"},` +
		`{"id":"a5","agent_id":"agent-hang","generation":"generation-1","compose":"` + compose + `"},` +
		`{"id":"z-cached","agent_id":"agent-hang","generation":"generation-1","compose":"` + compose + `"},` +
		`{"id":"z-online-1","agent_id":"agent-online","generation":"generation-1","compose":"` + compose + `"},` +
		`{"id":"z-online-2","agent_id":"agent-online","generation":"generation-1","compose":"` + compose + `"}` +
		`]}`
	controller := newUIControllerWithOptions(t, uiControllerOptions{
		source:          catalog,
		runtimeObserver: observer,
		config:          config,
	})
	controller.runtimeNow = func() time.Time { return now }

	// Seed unexpired cache entry for z-cached (even though it sits on agent-hang after 5 hanging apps).
	controller.mu.Lock()
	controller.runtimeCache["z-cached"] = cachedAppRuntime{
		Observation: AppRuntimeObservation{
			Services: []ServiceRuntimeStatus{{Service: "web", State: RuntimeStateRunning, Health: "healthy"}},
		},
		ObservedAt: now.Add(-5 * time.Second),
		HasSuccess: true,
	}
	controller.mu.Unlock()

	ctx, cancel := context.WithTimeout(context.Background(), 150*time.Millisecond)
	defer cancel()
	req := uiRequest(http.MethodGet, "/api/apps", "").WithContext(ctx)
	rec := httptest.NewRecorder()
	controller.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/apps status=%d body=%s", rec.Code, rec.Body.String())
	}
	var resp appAPIResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	byID := make(map[string]appView, len(resp.Apps))
	for _, view := range resp.Apps {
		byID[view.ID] = view
	}

	if cachedProbed.Load() {
		t.Fatal("freshly cached app was re-probed instead of served from cache before semaphore")
	}
	if got := byID["z-cached"]; got.RuntimeProbe != RuntimeProbeOK || got.Status != OpsStatusRunning {
		t.Fatalf("cached app starved by hanging agent: %+v", got)
	}
	for _, id := range []string{"z-online-1", "z-online-2"} {
		if got := byID[id]; got.RuntimeProbe != RuntimeProbeOK || got.Status != OpsStatusRunning {
			t.Fatalf("online agent app %s starved by hanging agent: %+v", id, got)
		}
	}
	for _, id := range []string{"a1", "a2", "a3", "a4", "a5"} {
		if got := byID[id]; got.RuntimeProbe != RuntimeProbeUnavailable || got.Status == OpsStatusRunning {
			t.Fatalf("hanging agent app %s did not degrade safely: %+v", id, got)
		}
	}
}
