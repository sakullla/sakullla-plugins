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

	// 1. Cold fetch returns immediately via SWR (non-blocking) with RuntimeChecking=true,
	//    and kicks off a singleflight background probe.
	first := getList("/api/apps?agent_id=agent-1")
	if len(first.Apps) != 1 || first.Apps[0].Status != OpsStatusRunning || !first.Apps[0].RuntimeChecking {
		t.Fatalf("first SWR fetch apps=%+v", first.Apps)
	}
	// Joining /api/apps/runtime-status waits for the singleflight probe without duplicating RPCs.
	rtRec := httptest.NewRecorder()
	controller.ServeHTTP(rtRec, uiRequest(http.MethodGet, "/api/apps/runtime-status?agent_id=agent-1", ""))
	if rtRec.Code != http.StatusOK {
		t.Fatalf("GET runtime-status=%d body=%s", rtRec.Code, rtRec.Body.String())
	}
	var rtResp appAPIResponse
	if err := json.Unmarshal(rtRec.Body.Bytes(), &rtResp); err != nil {
		t.Fatal(err)
	}
	if probes.Load() != 1 || len(rtResp.Runtime) != 1 || rtResp.Runtime[0].RuntimeProbe != RuntimeProbeOK || rtResp.Runtime[0].Status != OpsStatusRunning {
		t.Fatalf("runtime-status probes=%d runtime=%+v", probes.Load(), rtResp.Runtime)
	}

	// 2. Within 60s TTL: cached (no new probe) and RuntimeProbeOK returned immediately.
	now = now.Add(30 * time.Second)
	cachedList := getList("/api/apps?agent_id=agent-1")
	if probes.Load() != 1 || len(cachedList.Apps) != 1 || cachedList.Apps[0].RuntimeProbe != RuntimeProbeOK || cachedList.Apps[0].RuntimeChecking {
		t.Fatalf("expected cache hit within 60s, probes=%d apps=%+v", probes.Load(), cachedList.Apps)
	}

	// 3. Explicit ?refresh=1 bypasses TTL and probes synchronously.
	refreshed := getList("/api/apps?agent_id=agent-1&refresh=1")
	if probes.Load() != 2 || len(refreshed.Apps) != 1 || refreshed.Apps[0].RuntimeProbe != RuntimeProbeOK {
		t.Fatalf("expected ?refresh=1 to bypass cache, probes=%d apps=%+v", probes.Load(), refreshed.Apps)
	}

	// 4. Advance past 60s TTL -> SWR serves stale observation immediately and refreshes via runtime-status.
	now = now.Add(runtimeObservationTTL + time.Second)
	staleList := getList("/api/apps?agent_id=agent-1")
	if len(staleList.Apps) != 1 || staleList.Apps[0].Status != OpsStatusRunning || !staleList.Apps[0].RuntimeChecking {
		t.Fatalf("expected stale-while-revalidate response, apps=%+v", staleList.Apps)
	}
	rtRec2 := httptest.NewRecorder()
	controller.ServeHTTP(rtRec2, uiRequest(http.MethodGet, "/api/apps/runtime-status?agent_id=agent-1", ""))
	if rtRec2.Code != http.StatusOK || probes.Load() != 3 {
		t.Fatalf("expected TTL expiry to re-probe once via singleflight, status=%d probes=%d", rtRec2.Code, probes.Load())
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
	now = now.Add(runtimeObservationTTL + 5*time.Second)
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
	now = now.Add(runtimeObservationTTL + 5*time.Second)
	partial := fetch()
	if partial.Status != OpsStatusPartialAnomaly {
		t.Fatalf("expected partial anomaly, got %+v", partial)
	}
	now = now.Add(runtimeObservationTTL + 5*time.Second)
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

	// 1. GET /api/apps returns immediately without blocking on agent-hang.
	swrStart := time.Now()
	swrRec := httptest.NewRecorder()
	controller.ServeHTTP(swrRec, uiRequest(http.MethodGet, "/api/apps", ""))
	if swrRec.Code != http.StatusOK {
		t.Fatalf("GET /api/apps status=%d body=%s", swrRec.Code, swrRec.Body.String())
	}
	if elapsed := time.Since(swrStart); elapsed > 100*time.Millisecond {
		t.Fatalf("GET /api/apps blocked for %v on hanging agent", elapsed)
	}

	// 2. Synchronous runtime-status probe serves z-cached from cache and probes online agent
	//    without being starved by agent-hang.
	ctx, cancel := context.WithTimeout(context.Background(), 150*time.Millisecond)
	defer cancel()
	req := uiRequest(http.MethodGet, "/api/apps/runtime-status", "").WithContext(ctx)
	rec := httptest.NewRecorder()
	controller.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/apps/runtime-status status=%d body=%s", rec.Code, rec.Body.String())
	}
	var resp appAPIResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	byID := make(map[string]appRuntimeStatusView, len(resp.Runtime))
	for _, view := range resp.Runtime {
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
		if got := byID[id]; got.RuntimeProbe != RuntimeProbeUnavailable || got.Status != OpsStatusRunning || got.RuntimeSummary != "状态待更新" {
			t.Fatalf("hanging agent app %s did not preserve running state with neutral probe indicator: %+v", id, got)
		}
	}
}

func TestObserveComposeRuntimeStatusBatchSingleDockerPS(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	var (
		mu    sync.Mutex
		calls [][]string
	)
	runner := CommandRunnerFunc(func(_ context.Context, _ string, name string, args ...string) ([]byte, error) {
		mu.Lock()
		calls = append(calls, append([]string{name}, args...))
		mu.Unlock()
		if name == "docker" && len(args) == 4 && args[0] == "ps" && args[1] == "--all" && args[2] == "--format" && args[3] == "{{json .}}" {
			lines := []string{
				`{"ID":"c1","Names":"media-web-1","State":"running","Status":"Up 2 hours (healthy)","Labels":"com.docker.compose.project=media,com.docker.compose.service=web"}`,
				`{"ID":"c2","Names":"media-db-1","State":"exited","Status":"Exited (137) 5 seconds ago","Labels":"com.docker.compose.project=media,com.docker.compose.service=db"}`,
				`{"ID":"c3","Names":"git-server-1","State":"running","Status":"Up 10 seconds (health: starting)","Labels":"com.docker.compose.project=git,com.docker.compose.service=server"}`,
				`{"ID":"c4","Names":"vault-app-1","State":"running","Status":"Up 1 hour (unhealthy)","Labels":"com.docker.compose.project=vault,com.docker.compose.service=app"}`,
				`{"ID":"c5","Names":"vault-worker-1","State":"restarting","Status":"Restarting (1) 2 seconds ago","Labels":"com.docker.compose.project=vault,com.docker.compose.service=worker"}`,
			}
			return []byte(strings.Join(lines, "\n")), nil
		}
		t.Errorf("unexpected command: %s %v", name, args)
		return nil, errors.New("unexpected command")
	})

	controller := newCallController(t, root, runner, nil)
	payload, err := json.Marshal(map[string]any{
		"action": "runtime-status-batch",
		"apps": []map[string]any{
			{"app_id": "media", "services": []string{"web", "db"}},
			{"app_id": "git", "services": []string{"server"}},
			{"app_id": "vault", "services": []string{"app", "worker"}},
			{"app_id": "stopped-app", "services": []string{"api"}},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	raw, err := controller.Call(context.Background(), "generation-1", pluginCallComposeName, payload)
	if err != nil {
		t.Fatalf("runtime-status-batch failed: %v", err)
	}
	mu.Lock()
	callCount := len(calls)
	mu.Unlock()
	if callCount != 1 {
		t.Fatalf("expected exactly 1 docker ps call, got %d: %v", callCount, calls)
	}

	var batch AppRuntimeBatchObservation
	if err := json.Unmarshal(raw, &batch); err != nil {
		t.Fatal(err)
	}
	wantMedia := []ServiceRuntimeStatus{
		{Service: "web", State: RuntimeStateRunning, Health: "healthy", Status: "Up 2 hours (healthy)"},
		{Service: "db", State: RuntimeStateExited, Status: "Exited (137) 5 seconds ago", ExitCode: 137},
	}
	if !reflect.DeepEqual(batch.Apps["media"].Services, wantMedia) {
		t.Fatalf("media=%#v want=%#v", batch.Apps["media"].Services, wantMedia)
	}
	wantGit := []ServiceRuntimeStatus{
		{Service: "server", State: RuntimeStateStarting, Health: RuntimeStateStarting, Status: "Up 10 seconds (health: starting)"},
	}
	if !reflect.DeepEqual(batch.Apps["git"].Services, wantGit) {
		t.Fatalf("git=%#v want=%#v", batch.Apps["git"].Services, wantGit)
	}
	wantVault := []ServiceRuntimeStatus{
		{Service: "app", State: RuntimeStateUnhealthy, Health: "unhealthy", Status: "Up 1 hour (unhealthy)"},
		{Service: "worker", State: RuntimeStateRestarting, Status: "Restarting (1) 2 seconds ago", ExitCode: 1},
	}
	if !reflect.DeepEqual(batch.Apps["vault"].Services, wantVault) {
		t.Fatalf("vault=%#v want=%#v", batch.Apps["vault"].Services, wantVault)
	}
	wantStopped := []ServiceRuntimeStatus{
		{Service: "api", State: RuntimeStateMissing},
	}
	if !reflect.DeepEqual(batch.Apps["stopped-app"].Services, wantStopped) {
		t.Fatalf("stopped-app=%#v want=%#v", batch.Apps["stopped-app"].Services, wantStopped)
	}
}

func TestObserveComposeRuntimeStatusBatchFallsBackWhenDockerPSDisallowed(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	var composeCalls atomic.Int32
	runner := CommandRunnerFunc(func(_ context.Context, _ string, name string, args ...string) ([]byte, error) {
		if name == "docker" && len(args) > 0 && args[0] == "ps" {
			return []byte("Docker command is not allowed\n"), errors.New("exit status 1")
		}
		if name == "docker" && len(args) == 5 && args[0] == "compose" && args[1] == "ps" && args[2] == "--all" && args[3] == "--format=json" {
			composeCalls.Add(1)
			return []byte(`{"Service":"` + args[4] + `","State":"running","Health":"healthy","Status":"Up 1m (healthy)"}`), nil
		}
		t.Errorf("unexpected command: %s %v", name, args)
		return nil, errors.New("unexpected")
	})

	controller := newCallController(t, root, runner, nil)
	payload, _ := json.Marshal(map[string]any{
		"action": "runtime-status-batch",
		"apps": []map[string]any{
			{"app_id": "app-1", "services": []string{"web"}},
			{"app_id": "app-2", "services": []string{"api"}},
		},
	})
	raw, err := controller.Call(context.Background(), "generation-1", pluginCallComposeName, payload)
	if err != nil {
		t.Fatalf("fallback batch failed: %v", err)
	}
	if composeCalls.Load() != 2 {
		t.Fatalf("expected 2 allowlisted compose ps fallback calls, got %d", composeCalls.Load())
	}
	var batch AppRuntimeBatchObservation
	if err := json.Unmarshal(raw, &batch); err != nil {
		t.Fatal(err)
	}
	if batch.Apps["app-1"].Services[0].State != RuntimeStateRunning || batch.Apps["app-2"].Services[0].State != RuntimeStateRunning {
		t.Fatalf("unexpected fallback result: %#v", batch)
	}
}

type batchTestRuntimeObserver struct {
	batchCalls  atomic.Int32
	singleCalls atomic.Int32
	delay       time.Duration
	err         error
	states      map[string]string
}

func (observer *batchTestRuntimeObserver) ObserveAppRuntime(ctx context.Context, app App) (AppRuntimeObservation, error) {
	observer.singleCalls.Add(1)
	if observer.delay > 0 {
		select {
		case <-time.After(observer.delay):
		case <-ctx.Done():
			return AppRuntimeObservation{}, ctx.Err()
		}
	}
	if observer.err != nil {
		return AppRuntimeObservation{}, observer.err
	}
	state := observer.states[app.ID]
	if state == "" {
		state = RuntimeStateRunning
	}
	return AppRuntimeObservation{Services: []ServiceRuntimeStatus{{Service: "web", State: state, Health: "healthy"}}}, nil
}

func (observer *batchTestRuntimeObserver) ObserveAppsRuntimeBatch(ctx context.Context, _ string, apps []App) (map[string]AppRuntimeObservation, error) {
	observer.batchCalls.Add(1)
	if observer.delay > 0 {
		select {
		case <-time.After(observer.delay):
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
	if observer.err != nil {
		return nil, observer.err
	}
	out := make(map[string]AppRuntimeObservation, len(apps))
	for _, app := range apps {
		state := observer.states[app.ID]
		if state == "" {
			state = RuntimeStateRunning
		}
		out[app.ID] = AppRuntimeObservation{Services: []ServiceRuntimeStatus{{Service: "web", State: state, Health: "healthy", Status: "Up 5m (healthy)"}}}
	}
	return out, nil
}

func TestHighLatencyBatchObserverSingleflightAndNonBlockingGETApps(t *testing.T) {
	observer := &batchTestRuntimeObserver{delay: 250 * time.Millisecond}
	const compose = `services:\n  web:\n    image: nginx:1.27\n`
	config := `{"apps":[` +
		`{"id":"app-1","agent_id":"agent-wan","generation":"generation-1","compose":"` + compose + `"},` +
		`{"id":"app-2","agent_id":"agent-wan","generation":"generation-1","compose":"` + compose + `"},` +
		`{"id":"app-3","agent_id":"agent-wan","generation":"generation-1","compose":"` + compose + `"},` +
		`{"id":"app-4","agent_id":"agent-wan","generation":"generation-1","compose":"` + compose + `"},` +
		`{"id":"app-5","agent_id":"agent-wan","generation":"generation-1","compose":"` + compose + `"},` +
		`{"id":"app-6","agent_id":"agent-wan","generation":"generation-1","compose":"` + compose + `"}` +
		`]}`
	catalog := NewReportedEngineCatalog()
	catalog.Replace(AgentEngineReport{AgentID: "agent-wan", Online: true, Installed: true, Version: "27.1.1"})
	controller := newUIControllerWithOptions(t, uiControllerOptions{
		source:          catalog,
		runtimeObserver: observer,
		config:          config,
	})
	for _, id := range []string{"app-1", "app-2", "app-3", "app-4", "app-5", "app-6"} {
		_ = controller.setAppRunning(context.Background(), id, true)
	}

	// 1. GET /api/apps returns immediately (<100ms) without blocking on the 250ms WAN batch RPC.
	start := time.Now()
	listRec := httptest.NewRecorder()
	controller.ServeHTTP(listRec, uiRequest(http.MethodGet, "/api/apps?agent_id=agent-wan", ""))
	if listRec.Code != http.StatusOK {
		t.Fatalf("GET /api/apps status=%d body=%s", listRec.Code, listRec.Body.String())
	}
	if elapsed := time.Since(start); elapsed >= 150*time.Millisecond {
		t.Fatalf("GET /api/apps blocked on WAN RPC for %v", elapsed)
	}
	var listResp appAPIResponse
	if err := json.Unmarshal(listRec.Body.Bytes(), &listResp); err != nil {
		t.Fatal(err)
	}
	if len(listResp.Apps) != 6 {
		t.Fatalf("expected 6 apps, got %d", len(listResp.Apps))
	}
	for _, app := range listResp.Apps {
		if app.Status != OpsStatusRunning || !app.RuntimeChecking {
			t.Fatalf("app %s expected running+checking on SWR cold start, got %+v", app.ID, app)
		}
	}

	// 2. Two concurrent GET /api/apps/runtime-status calls join the SAME singleflight batch RPC.
	var wg sync.WaitGroup
	for range 2 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			rtRec := httptest.NewRecorder()
			controller.ServeHTTP(rtRec, uiRequest(http.MethodGet, "/api/apps/runtime-status?agent_id=agent-wan", ""))
			if rtRec.Code != http.StatusOK {
				t.Errorf("runtime-status status=%d", rtRec.Code)
				return
			}
			var rtResp appAPIResponse
			if err := json.Unmarshal(rtRec.Body.Bytes(), &rtResp); err != nil {
				t.Errorf("decode runtime-status: %v", err)
				return
			}
			if len(rtResp.Runtime) != 6 {
				t.Errorf("expected 6 runtime entries, got %d", len(rtResp.Runtime))
			}
			for _, item := range rtResp.Runtime {
				if item.RuntimeProbe != RuntimeProbeOK || item.Status != OpsStatusRunning {
					t.Errorf("unexpected runtime item: %+v", item)
				}
			}
		}()
	}
	wg.Wait()

	if observer.batchCalls.Load() != 1 || observer.singleCalls.Load() != 0 {
		t.Fatalf("expected exactly 1 batch RPC and 0 per-app RPCs, got batch=%d single=%d", observer.batchCalls.Load(), observer.singleCalls.Load())
	}
}

func TestTransientRuntimeProbeTimeoutPreservesRunningState(t *testing.T) {
	t.Parallel()
	app := App{
		ID:      "media",
		AgentID: "agent-wan",
		Compose: "services:\n  web:\n    image: nginx:1.27\n",
	}

	// Case 1: last-known running observation + transient deadline exceeded.
	viewWithHistory := projectAppView(app, true, Deployment{}, "", nil, nil)
	applyRuntimeObservation(&viewWithHistory, true, Deployment{}, appRuntimeProbeResult{
		Enabled:      true,
		OK:           false,
		AgentOffline: false,
		HasLastKnown: true,
		Observation: AppRuntimeObservation{
			Services: []ServiceRuntimeStatus{{Service: "web", State: RuntimeStateRunning, Health: "healthy"}},
		},
		Error: publicRuntimeProbeError(context.DeadlineExceeded),
	})
	if viewWithHistory.RuntimeProbe != RuntimeProbeUnavailable {
		t.Fatalf("expected RuntimeProbeUnavailable, got %q", viewWithHistory.RuntimeProbe)
	}
	if viewWithHistory.Status != OpsStatusRunning {
		t.Fatalf("transient timeout overwrote running status to %q", viewWithHistory.Status)
	}
	if viewWithHistory.RuntimeSummary != "状态待更新" {
		t.Fatalf("expected neutral summary 状态待更新, got %q", viewWithHistory.RuntimeSummary)
	}

	// Case 2: cold running app (no cache yet) + transient deadline exceeded.
	viewColdRunning := projectAppView(app, true, Deployment{}, "", nil, nil)
	applyRuntimeObservation(&viewColdRunning, true, Deployment{}, appRuntimeProbeResult{
		Enabled:      true,
		OK:           false,
		AgentOffline: false,
		Error:        publicRuntimeProbeError(context.DeadlineExceeded),
	})
	if viewColdRunning.Status != OpsStatusRunning || viewColdRunning.RuntimeProbe != RuntimeProbeUnavailable {
		t.Fatalf("cold running app degraded falsely on transient timeout: %+v", viewColdRunning)
	}

	// Case 3: confirmed ErrAgentOffline still never fakes running.
	viewOffline := projectAppView(app, true, Deployment{}, "", nil, nil)
	applyRuntimeObservation(&viewOffline, true, Deployment{}, appRuntimeProbeResult{
		Enabled:      true,
		OK:           false,
		AgentOffline: true,
		Error:        publicRuntimeProbeError(ErrAgentOffline),
	})
	if viewOffline.Status == OpsStatusRunning || viewOffline.RuntimeProbe != RuntimeProbeUnavailable {
		t.Fatalf("confirmed offline node faked running: %+v", viewOffline)
	}
}

func TestObserveComposeRuntimeStatusBatchFallbackIsolatesPerAppFailuresAndBoundsConcurrency(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	var (
		inFlight  atomic.Int32
		maxFlight atomic.Int32
	)
	runner := CommandRunnerFunc(func(_ context.Context, dir string, name string, args ...string) ([]byte, error) {
		if name == "docker" && len(args) > 0 && args[0] == "ps" {
			return []byte("Docker command is not allowed\n"), errors.New("exit status 1")
		}
		if name == "docker" && len(args) == 5 && args[0] == "compose" && args[1] == "ps" && args[2] == "--all" && args[3] == "--format=json" {
			cur := inFlight.Add(1)
			for {
				prev := maxFlight.Load()
				if cur <= prev || maxFlight.CompareAndSwap(prev, cur) {
					break
				}
			}
			time.Sleep(25 * time.Millisecond)
			inFlight.Add(-1)

			svc := args[4]
			switch {
			case strings.HasSuffix(dir, "/uninit-b"):
				return []byte("Docker compose workspace is not initialized\n"), errors.New("exit status 1")
			case strings.HasSuffix(dir, "/broken-c"):
				return []byte("services.web must be a mapping\n"), errors.New("exit status 1")
			default:
				return []byte(`{"Service":"` + svc + `","State":"running","Health":"healthy","Status":"Up 2m (healthy)"}`), nil
			}
		}
		return nil, errors.New("unexpected command")
	})

	controller := newCallController(t, root, runner, nil)
	payload, err := json.Marshal(map[string]any{
		"action": "runtime-status-batch",
		"apps": []map[string]any{
			{"app_id": "healthy-a", "services": []string{"web", "worker"}},
			{"app_id": "uninit-b", "services": []string{"web", "db"}},
			{"app_id": "broken-c", "services": []string{"web", "api"}},
			{"app_id": "healthy-d", "services": []string{"web", "cache"}},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	raw, err := controller.Call(context.Background(), "generation-1", pluginCallComposeName, payload)
	if err != nil {
		t.Fatalf("per-app errors poisoned batch fallback: %v", err)
	}
	if peak := maxFlight.Load(); peak > runtimeStatusConcurrency {
		t.Fatalf("nested semaphores exceeded shared bound: peak=%d want <= %d", peak, runtimeStatusConcurrency)
	}

	var batch AppRuntimeBatchObservation
	if err := json.Unmarshal(raw, &batch); err != nil {
		t.Fatal(err)
	}
	for _, healthyID := range []string{"healthy-a", "healthy-d"} {
		obs := batch.Apps[healthyID]
		if obs.Error != "" || len(obs.Services) != 2 || obs.Services[0].State != RuntimeStateRunning || obs.Services[1].State != RuntimeStateRunning {
			t.Fatalf("healthy app %s was poisoned: %+v", healthyID, obs)
		}
	}
	uninit := batch.Apps["uninit-b"]
	if uninit.Error != "" || len(uninit.Services) != 2 || uninit.Services[0].State != RuntimeStateMissing || uninit.Services[1].State != RuntimeStateMissing {
		t.Fatalf("uninitialized workspace expected RuntimeStateMissing, got %+v", uninit)
	}
	broken := batch.Apps["broken-c"]
	if broken.Error == "" {
		t.Fatalf("broken app expected isolated per-app error, got %+v", broken)
	}

	// Verify control-plane batch execution isolates broken-c while keeping healthy siblings OK.
	uiController := newUIControllerWithOptions(t, uiControllerOptions{
		runtimeObserver: &perAppBatchMockObserver{batch: batch.Apps},
	})
	apps := []App{
		{ID: "healthy-a", AgentID: "agent-1", Compose: "services:\n  web:\n    image: nginx:1.27\n  worker:\n    image: nginx:1.27\n"},
		{ID: "uninit-b", AgentID: "agent-1", Compose: "services:\n  web:\n    image: nginx:1.27\n  db:\n    image: postgres:16\n"},
		{ID: "broken-c", AgentID: "agent-1", Compose: "services:\n  web:\n    image: nginx:1.27\n  api:\n    image: nginx:1.27\n"},
		{ID: "healthy-d", AgentID: "agent-1", Compose: "services:\n  web:\n    image: nginx:1.27\n  cache:\n    image: redis:7\n"},
	}
	res := uiController.executeAgentAppsRuntimeBatch(context.Background(), "agent-1", apps, true)
	if !res["healthy-a"].OK || !res["healthy-d"].OK || !res["uninit-b"].OK {
		t.Fatalf("healthy/uninit apps should remain OK: %+v", res)
	}
	if res["broken-c"].OK || res["broken-c"].Error == "" {
		t.Fatalf("broken-c should carry isolated failure: %+v", res["broken-c"])
	}

	// Verify daemon-wide failure still fails the whole batch cleanly.
	daemonDownController := newCallController(t, t.TempDir(), CommandRunnerFunc(func(_ context.Context, _ string, _ string, args ...string) ([]byte, error) {
		if len(args) > 0 && args[0] == "ps" {
			return []byte("Docker command is not allowed\n"), errors.New("exit status 1")
		}
		return []byte("Cannot connect to the Docker daemon at unix:///var/run/docker.sock. Is the docker daemon running?\n"), errors.New("exit status 1")
	}), nil)
	if _, err := daemonDownController.Call(context.Background(), "generation-1", pluginCallComposeName, payload); err == nil {
		t.Fatal("expected daemon-wide failure to fail batch")
	}
}

type perAppBatchMockObserver struct {
	batch map[string]AppRuntimeObservation
}

func (*perAppBatchMockObserver) ObserveAppRuntime(context.Context, App) (AppRuntimeObservation, error) {
	return AppRuntimeObservation{}, errors.New("unexpected single call")
}

func (m *perAppBatchMockObserver) ObserveAppsRuntimeBatch(context.Context, string, []App) (map[string]AppRuntimeObservation, error) {
	return m.batch, nil
}

func TestObserveAppsRuntimeFleetIsolatesHangingNodeAndMarksStale(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 12, 17, 11, 0, 0, 0, time.UTC)
	var clockMu sync.Mutex

	batchObs := BatchAppRuntimeObserverFunc(func(ctx context.Context, agentID string, apps []App) (map[string]AppRuntimeObservation, error) {
		if agentID == "agent-hang" {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(2 * time.Second):
				return nil, errors.New("stalled")
			}
		}
		out := make(map[string]AppRuntimeObservation, len(apps))
		for _, app := range apps {
			out[app.ID] = AppRuntimeObservation{
				Services: []ServiceRuntimeStatus{{Service: "web", State: RuntimeStateRunning}},
			}
		}
		return out, nil
	})
	ctrl, err := NewController(ControllerConfig{
		UIRuntimeObserver: AppRuntimeObserverFunc(func(context.Context, App) (AppRuntimeObservation, error) {
			return AppRuntimeObservation{}, nil
		}),
	})
	if err != nil {
		t.Fatalf("NewController: %v", err)
	}
	ctrl.runtimeNow = func() time.Time {
		clockMu.Lock()
		defer clockMu.Unlock()
		return now
	}
	ctrl.uiRuntimeObserver = struct {
		AppRuntimeObserver
		BatchAppRuntimeObserver
	}{
		AppRuntimeObserver:      ctrl.uiRuntimeObserver,
		BatchAppRuntimeObserver: batchObs,
	}

	apps := []App{
		{ID: "app-fast", AgentID: "agent-fast", Compose: "services:\n  web:\n    image: nginx:1.27\n"},
		{ID: "app-hang", AgentID: "agent-hang", Compose: "services:\n  web:\n    image: nginx:1.27\n"},
	}

	started := time.Now()
	results := ctrl.observeAppsRuntimeFleet(context.Background(), apps, 100*time.Millisecond, true)
	if elapsed := time.Since(started); elapsed > 1*time.Second {
		t.Fatalf("fleet runtime probe stalled on hanging node: %v", elapsed)
	}
	if !results["app-fast"].OK || results["app-fast"].ObservedAt.IsZero() {
		t.Fatalf("expected app-fast healthy with ObservedAt, got %+v", results["app-fast"])
	}
	if results["app-hang"].OK || results["app-hang"].Error == "" {
		t.Fatalf("expected app-hang isolated timeout failure, got %+v", results["app-hang"])
	}

	// Advance past 90s runtime TTL and verify SWR marks Stale=true + Checking=true + preserves ObservedAt.
	clockMu.Lock()
	now = now.Add(runtimeObservationTTL + 5*time.Second)
	clockMu.Unlock()
	swr := ctrl.observeAppsRuntimeCachedOrSchedule([]App{apps[0]})
	if !swr["app-fast"].OK || !swr["app-fast"].Stale || !swr["app-fast"].Checking || swr["app-fast"].ObservedAt.IsZero() {
		t.Fatalf("expected SWR stale+checking+observedAt metadata, got %+v", swr["app-fast"])
	}
}
