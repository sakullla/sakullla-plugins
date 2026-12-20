package dockerapp

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

func TestAppDiagnosticsCoversAllSignalsAndBoundsLogFetches(t *testing.T) {
	t.Parallel()

	compose := `services:
  api:
    image: ghcr.io/org/api:1.0
    ports:
      - "8080:8080"
  web:
    image: nginx:1.27
  worker:
    image: alpine:3.20
  cron:
    image: busybox:1.36
`
	peerApp := App{
		ID:         "peer",
		AgentID:    "agent-1",
		Generation: "gen-1",
		Compose:    "services:\n  proxy:\n    image: nginx:1.27\n    ports:\n      - \"8080:80\"\n",
	}
	targetApp := App{
		ID:         "demo",
		AgentID:    "agent-1",
		Generation: "gen-1",
		Compose:    compose,
	}

	var inspectCalls atomic.Int32
	var logCalls atomic.Int32

	ctrl := newTestUIControllerWithApps(t, []App{targetApp, peerApp}, ControllerConfig{
		UIRuntimeObserver: AppRuntimeObserverFunc(func(_ context.Context, app App) (AppRuntimeObservation, error) {
			if app.ID == "peer" {
				return AppRuntimeObservation{Services: []ServiceRuntimeStatus{{Service: "proxy", State: RuntimeStateRunning}}}, nil
			}
			return AppRuntimeObservation{
				Services: []ServiceRuntimeStatus{
					{Service: "api", State: RuntimeStateExited, ExitCode: 137, Status: "Exited (137) OOMKilled"},
					{Service: "web", State: RuntimeStateRunning, Health: RuntimeStateUnhealthy},
					{Service: "worker", State: RuntimeStateRestarting, ExitCode: 127},
					{Service: "cron", State: RuntimeStateExited, ExitCode: 1},
				},
			}, nil
		}),
		UIContainerInspect: testContainerInspectorFunc(func(_ context.Context, _ App, _ string) (ContainerInspectResult, error) {
			inspectCalls.Add(1)
			return ContainerInspectResult{
				Supported: true,
				Containers: []ScrubbedContainerInspect{
					{
						ID:          "c-api",
						Name:        "demo-api-1",
						State:       "exited",
						OOMKilled:   true,
						ExitCode:    137,
						StateError:  "failed to bind host port 8080: address already in use",
						MemoryLimit: 512 * 1000 * 1000,
						Labels:      map[string]string{"com.docker.compose.service": "api"},
					},
					{
						ID:                  "c-web",
						Name:                "demo-web-1",
						State:               "running",
						Health:              "unhealthy",
						HealthFailingStreak: 5,
						HealthLog:           []ScrubbedHealthLogEntry{{ExitCode: 1, Output: "curl: connection refused"}},
						Labels:              map[string]string{"com.docker.compose.service": "web"},
					},
					{
						ID:           "c-worker",
						Name:         "demo-worker-1",
						State:        "restarting",
						RestartCount: 7,
						ExitCode:     127,
						Labels:       map[string]string{"com.docker.compose.service": "worker"},
					},
					{
						ID:       "c-cron",
						Name:     "demo-cron-1",
						State:    "exited",
						ExitCode: 1,
						Labels:   map[string]string{"com.docker.compose.service": "cron"},
					},
				},
			}, nil
		}),
		UILogOptions: AppLogOptionsReaderFunc(func(_ context.Context, _ App, opts LogReadOptions) (LogReadResult, error) {
			logCalls.Add(1)
			return LogReadResult{
				Logs:             "ERROR fatal boot DB_PASSWORD=secret-log-pw\n" + strings.Repeat("line\n", 10),
				OptionsSupported: true,
			}, nil
		}),
	})

	// 1. Fleet list GET /api/apps/runtime-status must NOT trigger inspect or logs RPC (zero N+1),
	//    while still exposing lightweight anomaly_badges.
	listRec := httptest.NewRecorder()
	ctrl.ServeHTTP(listRec, newAuthorizedUIRequest(http.MethodGet, "/api/apps/runtime-status?agent_id=agent-1&refresh=1", nil))
	if listRec.Code != http.StatusOK {
		t.Fatalf("GET /api/apps/runtime-status status=%d body=%s", listRec.Code, listRec.Body.String())
	}
	if inspectCalls.Load() != 0 || logCalls.Load() != 0 {
		t.Fatalf("GET /api/apps/runtime-status triggered inspect=%d logs=%d (expected 0 N+1 calls)", inspectCalls.Load(), logCalls.Load())
	}
	var listResp appAPIResponse
	if err := json.Unmarshal(listRec.Body.Bytes(), &listResp); err != nil {
		t.Fatal(err)
	}
	var demoView *appRuntimeStatusView
	for i := range listResp.Runtime {
		if listResp.Runtime[i].ID == "demo" {
			demoView = &listResp.Runtime[i]
		}
	}
	if demoView == nil || len(demoView.AnomalyBadges) < 3 {
		t.Fatalf("expected anomaly_badges on demo runtime view, got %#v", demoView)
	}

	// 2. On-demand GET /api/apps/demo/diagnostics aggregates all signals and limits log calls to <= 2 services.
	diagRec := httptest.NewRecorder()
	ctrl.ServeHTTP(diagRec, newAuthorizedUIRequest(http.MethodGet, "/api/apps/demo/diagnostics", nil))
	if diagRec.Code != http.StatusOK {
		t.Fatalf("GET /api/apps/demo/diagnostics status=%d body=%s", diagRec.Code, diagRec.Body.String())
	}
	var diagResp appAPIResponse
	if err := json.Unmarshal(diagRec.Body.Bytes(), &diagResp); err != nil {
		t.Fatal(err)
	}
	if diagResp.Diagnostics == nil || diagResp.Diagnostics.Healthy {
		t.Fatalf("expected unhealthy diagnostics report, got %#v", diagResp.Diagnostics)
	}
	if logCalls.Load() > maxDiagnosticLogServices {
		t.Fatalf("diagnostic log fetches = %d, want <= %d", logCalls.Load(), maxDiagnosticLogServices)
	}

	codes := map[string]bool{}
	for _, f := range diagResp.Diagnostics.Findings {
		codes[f.Code] = true
		if strings.Contains(f.LogExcerpt, "secret-log-pw") {
			t.Fatalf("log excerpt leaked secret: %q", f.LogExcerpt)
		}
	}
	for _, want := range []string{
		DiagnosticCodeOOMKilled,
		DiagnosticCodePortConflict,
		DiagnosticCodeUnhealthy,
		DiagnosticCodeCrashLoop,
		DiagnosticCodeCommandNotFound,
		DiagnosticCodeExitedError,
	} {
		if !codes[want] {
			t.Errorf("missing diagnostic finding code %q; got %v", want, codes)
		}
	}
}

func TestAppDiagnosticsDegradesOnLegacyAgentAndHealthyAppClean(t *testing.T) {
	t.Parallel()

	app := App{
		ID:         "web",
		AgentID:    "agent-1",
		Generation: "gen-1",
		Compose:    "services:\n  web:\n    image: nginx:1.27\n",
	}

	t.Run("legacy-agent-without-inspect", func(t *testing.T) {
		ctrl := newTestUIControllerWithApps(t, []App{app}, ControllerConfig{
			UIRuntimeObserver: AppRuntimeObserverFunc(func(_ context.Context, _ App) (AppRuntimeObservation, error) {
				return AppRuntimeObservation{
					Services: []ServiceRuntimeStatus{{Service: "web", State: RuntimeStateExited, ExitCode: 137}},
				}, nil
			}),
			UIContainerInspect: testContainerInspectorFunc(func(_ context.Context, _ App, _ string) (ContainerInspectResult, error) {
				return ContainerInspectResult{Supported: false, UnsupportedReason: "legacy_agent"}, nil
			}),
		})
		rec := httptest.NewRecorder()
		ctrl.ServeHTTP(rec, newAuthorizedUIRequest(http.MethodGet, "/api/apps/web/diagnostics", nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
		}
		var resp appAPIResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
			t.Fatal(err)
		}
		if resp.Diagnostics == nil || !resp.Diagnostics.Degraded || resp.Diagnostics.Healthy || len(resp.Diagnostics.Findings) == 0 {
			t.Fatalf("expected degraded non-empty diagnosis on legacy agent: %#v", resp.Diagnostics)
		}
	})

	t.Run("healthy-app-returns-empty-findings", func(t *testing.T) {
		ctrl := newTestUIControllerWithApps(t, []App{app}, ControllerConfig{
			UIRuntimeObserver: AppRuntimeObserverFunc(func(_ context.Context, _ App) (AppRuntimeObservation, error) {
				return AppRuntimeObservation{
					Services: []ServiceRuntimeStatus{{Service: "web", State: RuntimeStateRunning, Health: "healthy"}},
				}, nil
			}),
			UIContainerInspect: testContainerInspectorFunc(func(_ context.Context, _ App, _ string) (ContainerInspectResult, error) {
				return ContainerInspectResult{
					Supported:  true,
					Containers: []ScrubbedContainerInspect{{ID: "c1", Name: "web-web-1", State: "running", Health: "healthy"}},
				}, nil
			}),
		})
		rec := httptest.NewRecorder()
		ctrl.ServeHTTP(rec, newAuthorizedUIRequest(http.MethodGet, "/api/apps/web/diagnostics", nil))
		var resp appAPIResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
			t.Fatal(err)
		}
		if resp.Diagnostics == nil || !resp.Diagnostics.Healthy || len(resp.Diagnostics.Findings) != 0 {
			t.Fatalf("expected healthy empty diagnostics: %#v", resp.Diagnostics)
		}
	})
}

type testContainerInspectorFunc func(ctx context.Context, app App, service string) (ContainerInspectResult, error)

func (fn testContainerInspectorFunc) InspectServiceContainers(ctx context.Context, app App, service string) (ContainerInspectResult, error) {
	return fn(ctx, app, service)
}

func (fn testContainerInspectorFunc) InspectContainersByID(context.Context, string, []string) (ContainerInspectResult, error) {
	return ContainerInspectResult{Supported: true}, nil
}
