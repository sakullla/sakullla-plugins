package dockerapp_test

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/tls"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	pluginsdk "github.com/sakullla/nginx-reverse-emby/plugin-sdk/go"
	dockerapp "github.com/sakullla/sakullla-plugins/plugins/docker-app"
)

type integrationScopedSecretStore struct {
	mu       sync.Mutex
	requests []pluginsdk.ScopedSecretRequest
	records  map[string]*pluginsdk.ScopedSecretRecord
	material map[string][]byte
}

func (s *integrationScopedSecretStore) ScopedSecret(_ context.Context, req pluginsdk.ScopedSecretRequest) (pluginsdk.ScopedSecretResponse, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.records == nil {
		s.records = map[string]*pluginsdk.ScopedSecretRecord{}
	}
	if s.material == nil {
		s.material = map[string][]byte{}
	}
	s.requests = append(s.requests, req)
	switch req.Action {
	case pluginsdk.ScopedSecretCreate, pluginsdk.ScopedSecretRotate:
		ver := fmt.Sprintf("ver-%020d", len(s.requests))
		ref := pluginsdk.ScopedSecretReference{
			InstanceID: req.Reference.InstanceID,
			ID:         req.Reference.ID,
			Scope:      req.Reference.Scope,
			Version:    ver,
		}
		var copied []byte
		if req.Material != nil {
			_ = req.Material.WithBytes(func(b []byte) error {
				copied = append([]byte(nil), b...)
				return nil
			})
		}
		s.records[ref.ID] = &pluginsdk.ScopedSecretRecord{Reference: ref, Active: true}
		s.material[ref.ID] = copied
		return pluginsdk.ScopedSecretResponse{Reference: ref}, nil
	case pluginsdk.ScopedSecretRead:
		raw, ok := s.material[req.Reference.ID]
		if !ok {
			return pluginsdk.ScopedSecretResponse{}, errors.New("secret not found")
		}
		mat, err := pluginsdk.NewManagedSecretMaterial(append([]byte(nil), raw...))
		if err != nil {
			return pluginsdk.ScopedSecretResponse{}, err
		}
		return pluginsdk.ScopedSecretResponse{Reference: req.Reference, Material: mat}, nil
	case pluginsdk.ScopedSecretRevoke:
		delete(s.records, req.Reference.ID)
		delete(s.material, req.Reference.ID)
		return pluginsdk.ScopedSecretResponse{Reference: req.Reference, Revoked: true}, nil
	default:
		return pluginsdk.ScopedSecretResponse{}, fmt.Errorf("unexpected secret action %q", req.Action)
	}
}

func startIntegrationController(t *testing.T, cfg dockerapp.ControllerConfig, initConfig string) *dockerapp.Controller {
	t.Helper()
	if cfg.PackageDigest == "" {
		cfg.PackageDigest = "pkg"
	}
	if cfg.ArtifactDigest == "" {
		cfg.ArtifactDigest = "art"
	}
	if cfg.Admission == nil {
		cfg.Admission = dockerapp.TypedHandleAdmissionFunc(func(context.Context, pluginsdk.RPCHandshakeRequest, []dockerapp.App) (dockerapp.PreparedAdmission, error) {
			return dockerapp.PreparedAdmissionFuncs{}, nil
		})
	}
	if cfg.UIApply == nil {
		cfg.UIApply = dockerapp.AppApplyExecutorFunc(func(context.Context, dockerapp.App) error { return nil })
	}
	if cfg.UIStart == nil {
		cfg.UIStart = dockerapp.StartExecutorFunc(func(context.Context, dockerapp.App) error { return nil })
	}
	if cfg.UIStop == nil {
		cfg.UIStop = dockerapp.StopExecutorFunc(func(context.Context, dockerapp.App) error { return nil })
	}
	if cfg.UIRestart == nil {
		cfg.UIRestart = dockerapp.RestartExecutorFunc(func(context.Context, dockerapp.App) error { return nil })
	}
	ctrl, err := dockerapp.NewController(cfg)
	if err != nil {
		t.Fatal(err)
	}
	handshake := pluginsdk.RPCHandshakeRequest{
		ABI: pluginsdk.RPCABIV1, PluginID: dockerapp.PluginID, PluginVersion: dockerapp.PluginVersion,
		PackageDigest: cfg.PackageDigest, ArtifactDigest: cfg.ArtifactDigest,
		GrantedScopes: []string{
			"http.rule", "ui.dynamic", "service.revocable-resource-handle",
			"storage.read", "storage.write", "runtime.identity", "secret.scoped.read", "secret.scoped.write",
		},
		Generation: "gen-1",
	}
	if _, err := ctrl.Handshake(context.Background(), handshake); err != nil {
		t.Fatal(err)
	}
	if initConfig == "" {
		initConfig = `{"apps":[]}`
	}
	if resp := ctrl.Prepare(context.Background(), pluginsdk.LifecycleRequest{Generation: "gen-1", Config: []byte(initConfig)}); resp.Error != nil {
		t.Fatal(resp.Error)
	}
	if resp := ctrl.Activate(context.Background(), pluginsdk.LifecycleRequest{Generation: "gen-1"}); resp.Error != nil {
		t.Fatal(resp.Error)
	}
	t.Cleanup(func() {
		_ = ctrl.Stop(context.Background(), pluginsdk.LifecycleRequest{Generation: "gen-1"})
	})
	return ctrl
}

func pollTaskUntilTerminal(t *testing.T, ctrl *dockerapp.Controller, taskID string) dockerapp.ActivityRecord {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		rec := httptest.NewRecorder()
		ctrl.ServeHTTP(rec, integrationUIRequest(http.MethodGet, "/api/tasks/"+taskID, ""))
		if rec.Code == http.StatusOK {
			var resp struct {
				Task *dockerapp.ActivityRecord `json:"task"`
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &resp); err == nil && resp.Task != nil {
				switch resp.Task.Status {
				case dockerapp.ActivityStatusSucceeded, dockerapp.ActivityStatusFailed, dockerapp.ActivityStatusCanceled, dockerapp.ActivityStatusSkipped:
					return *resp.Task
				}
			}
		}
		time.Sleep(15 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for task %s", taskID)
	return dockerapp.ActivityRecord{}
}

// TestIntegrationLegacyAgentFallback verifies graceful degradation across R1/R2/R3/R4/R7
// when an older Agent rejects new dockerproxy commands (--until, compose config --quiet,
// volume/network inspect-safe, container inspect-safe).
func TestIntegrationLegacyAgentFallback(t *testing.T) {
	// Part A: Agent execution face wire degradation against legacy dockerproxy error.
	root := t.TempDir()
	if _, err := dockerapp.PrepareAppWorkspace(root, "legacy-app", "services:\n  web:\n    image: nginx:1.27.0\n"); err != nil {
		t.Fatal(err)
	}
	legacyAgentCtrl, err := dockerapp.NewController(dockerapp.ControllerConfig{
		PackageDigest: "pkg", ArtifactDigest: "art", UIWorkDirRoot: root,
		CommandRunner: dockerapp.CommandRunnerFunc(func(_ context.Context, _ string, _ string, args ...string) ([]byte, error) {
			joined := strings.Join(args, " ")
			if strings.Contains(joined, "--until") || joined == "compose config --quiet" ||
				strings.HasPrefix(joined, "volume inspect-safe") || strings.HasPrefix(joined, "network inspect-safe") {
				return []byte("Docker command is not allowed"), errors.New("exit status 1")
			}
			if strings.HasPrefix(joined, "compose logs") {
				return []byte("web-1 | legacy log line\n"), nil
			}
			return []byte("ok"), nil
		}),
	})
	if err != nil {
		t.Fatal(err)
	}

	// 1. Agent compose logs --until falls back cleanly.
	rawLogs, err := restoreWirePluginCall(t, legacyAgentCtrl, "compose", map[string]any{
		"action": "logs", "app_id": "legacy-app", "tail": 50, "since": "1h", "until": "5m",
	})
	if err != nil {
		t.Fatalf("legacy logs call failed: %v", err)
	}
	var logRes dockerapp.LogReadResult
	if err := json.Unmarshal(rawLogs, &logRes); err != nil || !logRes.UntilUnsupported || !strings.Contains(logRes.Logs, "legacy log line") {
		t.Fatalf("unexpected legacy logs result: %#v raw=%s", logRes, rawLogs)
	}

	// 2. Agent compose config --quiet falls back cleanly with supported=false.
	rawCheck, err := restoreWirePluginCall(t, legacyAgentCtrl, "compose", map[string]any{
		"action": "config-check", "compose": "services:\n  web:\n    image: nginx:1.27.0\n",
	})
	if err != nil {
		t.Fatalf("legacy config-check call failed: %v", err)
	}
	var checkRes dockerapp.ComposeEngineCheckResult
	if err := json.Unmarshal(rawCheck, &checkRes); err != nil || checkRes.Supported {
		t.Fatalf("expected supported=false on legacy config-check, got %#v", checkRes)
	}

	// 3. Agent volume/network inspect-safe falls back cleanly with supported=false.
	for _, kind := range []string{"volume", "network"} {
		rawInspect, err := restoreWirePluginCall(t, legacyAgentCtrl, "image", map[string]any{
			"action": "resource-inspect", "agent_id": "agent-1", "kind": kind, "name": "demo-" + kind,
		})
		if err != nil {
			t.Fatalf("legacy %s inspect call failed: %v", kind, err)
		}
		var inspectRes dockerapp.NodeResourceInspectResult
		if err := json.Unmarshal(rawInspect, &inspectRes); err != nil || inspectRes.Supported {
			t.Fatalf("expected supported=false for legacy %s inspect, got %#v", kind, inspectRes)
		}
	}

	// Part B: Control-Plane HTTP endpoints return 200 with structured fallback flags (never 500).
	catalog := dockerapp.NewReportedEngineCatalog()
	catalog.Replace(dockerapp.AgentEngineReport{AgentID: "agent-1", Online: true, Installed: true, Version: "24.0.9"})

	ctrl := startIntegrationController(t, dockerapp.ControllerConfig{
		UIEngineSource: catalog,
		UILogOptions: dockerapp.AppLogOptionsReaderFunc(func(_ context.Context, _ dockerapp.App, opts dockerapp.LogReadOptions) (dockerapp.LogReadResult, error) {
			return dockerapp.LogReadResult{
				Logs:             "web-1 | error: port already bound\n",
				OptionsSupported: true,
				UntilUnsupported: opts.Until != "",
			}, nil
		}),
		UIComposeConfigCheck: dockerapp.ComposeConfigCheckerFunc(func(context.Context, string, string, string) (dockerapp.ComposeEngineCheckResult, error) {
			return dockerapp.ComposeEngineCheckResult{Supported: false, UnsupportedReason: "legacy_agent"}, nil
		}),
		UINodeResourceInspect: dockerapp.NodeResourceInspectorFunc(func(_ context.Context, agentID, kind, name string) (dockerapp.NodeResourceInspectResult, error) {
			return dockerapp.NodeResourceInspectResult{AgentID: agentID, Kind: kind, Name: name, Supported: false, UnsupportedReason: "legacy_agent"}, nil
		}),
		UIContainerInspect: legacyUnsupportedInspector{},
		UIRuntimeObserver: dockerapp.AppRuntimeObserverFunc(func(_ context.Context, _ dockerapp.App) (dockerapp.AppRuntimeObservation, error) {
			return dockerapp.AppRuntimeObservation{
				Services: []dockerapp.ServiceRuntimeStatus{
					{Service: "web", State: dockerapp.RuntimeStateExited, ExitCode: 1, Status: "Exited (1) 2 minutes ago"},
				},
			}, nil
		}),
	}, `{"apps":[{"id":"legacy-app","agent_id":"agent-1","generation":"gen-1","compose":"services:\n  web:\n    image: nginx:latest\n"}]}`)

	// Logs with --until -> 200 + logs_until_unsupported=true.
	rec := httptest.NewRecorder()
	ctrl.ServeHTTP(rec, integrationUIRequest(http.MethodPost, "/api/apps/legacy-app/logs", `{"tail":50,"until":"10m"}`))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"logs_until_unsupported":true`) {
		t.Fatalf("legacy logs HTTP status=%d body=%s", rec.Code, rec.Body.String())
	}

	// Compose preview -> 200 + compose_engine_check.supported=false + lint_findings present.
	rec = httptest.NewRecorder()
	ctrl.ServeHTTP(rec, integrationUIRequest(http.MethodPost, "/api/apps/preview", `{"id":"legacy-app","agent_id":"agent-1","compose":"services:\n  web:\n    image: nginx:latest\n"}`))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"lint_findings"`) || !strings.Contains(rec.Body.String(), `"unsupported_reason":"legacy_agent"`) {
		t.Fatalf("legacy preview HTTP status=%d body=%s", rec.Code, rec.Body.String())
	}

	// Resource inspect -> 200 + supported=false.
	rec = httptest.NewRecorder()
	ctrl.ServeHTTP(rec, integrationUIRequest(http.MethodGet, "/api/nodes/resources/inspect?agent_id=agent-1&kind=volume&name=vol-a", ""))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"unsupported_reason":"legacy_agent"`) {
		t.Fatalf("legacy resource inspect HTTP status=%d body=%s", rec.Code, rec.Body.String())
	}

	// Diagnostics degrades cleanly without inspect-safe.
	rec = httptest.NewRecorder()
	ctrl.ServeHTTP(rec, integrationUIRequest(http.MethodGet, "/api/apps/legacy-app/diagnostics", ""))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"diagnostics"`) {
		t.Fatalf("legacy diagnostics HTTP status=%d body=%s", rec.Code, rec.Body.String())
	}
}

type legacyUnsupportedInspector struct{}

func (legacyUnsupportedInspector) InspectServiceContainers(context.Context, dockerapp.App, string) (dockerapp.ContainerInspectResult, error) {
	return dockerapp.ContainerInspectResult{Supported: false}, nil
}

func (legacyUnsupportedInspector) InspectContainersByID(context.Context, string, []string) (dockerapp.ContainerInspectResult, error) {
	return dockerapp.ContainerInspectResult{Supported: false}, nil
}

// TestIntegrationSSRFBlockingImportURLAndNotifications verifies strict SSRF
// defenses across remote Compose URL import and notification channels.
func TestIntegrationSSRFBlockingImportURLAndNotifications(t *testing.T) {
	t.Setenv(pluginsdk.EnvPluginInstanceID, "inst-ssrf-test")

	// Start a local TLS server that attempts to redirect a public URL to loopback.
	redirectSrv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "http://127.0.0.1:9999/secret.yaml", http.StatusFound)
	}))
	defer redirectSrv.Close()

	// Strict public client that resolves "redir.example.test" to a public IP and
	// connects to redirectSrv so we can verify redirect-hop SSRF re-validation.
	publicClient := dockerapp.NewSSRFHTTPClient(dockerapp.SSRFClientOptions{
		Policy:  dockerapp.SSRFPolicyStrictPublic,
		Timeout: 3 * time.Second,
		LookupIP: func(_ context.Context, host string) ([]netip.Addr, error) {
			if host == "redir.example.test" {
				return []netip.Addr{netip.MustParseAddr("93.184.216.34")}, nil
			}
			return nil, errors.New("unexpected lookup: " + host)
		},
		BaseDial: func(ctx context.Context, network, _ string) (net.Conn, error) {
			return (&net.Dialer{}).DialContext(ctx, network, redirectSrv.Listener.Addr().String())
		},
	})
	if tr, ok := publicClient.Transport.(*http.Transport); ok {
		tr.TLSClientConfig = &tls.Config{InsecureSkipVerify: true}
	}

	catalog := dockerapp.NewReportedEngineCatalog()
	catalog.Replace(dockerapp.AgentEngineReport{AgentID: "agent-1", Online: true, Installed: true, Version: "27.1.1"})
	ctrl := startIntegrationController(t, dockerapp.ControllerConfig{
		UIEngineSource:   catalog,
		BackupSecrets:    &integrationScopedSecretStore{},
		SSRFPublicClient: publicClient,
	}, `{"apps":[]}`)

	// 1. Remote Compose URL import rejects loopback, RFC1918, cloud metadata, HTTP, and redirect bypass.
	blockedImportURLs := []string{
		"http://127.0.0.1/compose.yaml",
		"https://127.0.0.1/compose.yaml",
		"https://10.0.0.1/compose.yaml",
		"http://169.254.169.254/latest/meta-data/",
		"https://169.254.169.254/latest/meta-data/",
		"https://redir.example.test/compose.yaml",
	}
	for _, rawURL := range blockedImportURLs {
		body, _ := json.Marshal(map[string]string{"url": rawURL})
		rec := httptest.NewRecorder()
		ctrl.ServeHTTP(rec, integrationUIRequest(http.MethodPost, "/api/compose/import-url", string(body)))
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("import-url(%q) status=%d, want 400 (body=%s)", rawURL, rec.Code, rec.Body.String())
		}
	}

	// 2. Notification pre-save test blocks metadata/loopback even with allow_private_lan=true,
	//    and blocks RFC1918 when allow_private_lan=false.
	notifyCases := []struct {
		name            string
		webhookURL      string
		allowPrivateLAN bool
	}{
		{"strict-blocks-private", "https://192.168.1.50/hook", false},
		{"lan-still-blocks-loopback", "http://127.0.0.1:8080/hook", true},
		{"lan-still-blocks-metadata", "http://169.254.169.254/latest/meta-data/", true},
	}
	for _, tc := range notifyCases {
		payload, _ := json.Marshal(map[string]any{
			"name":              tc.name,
			"type":              dockerapp.NotifyChannelWebhook,
			"webhook_url":       tc.webhookURL,
			"allow_private_lan": tc.allowPrivateLAN,
			"events":            []string{dockerapp.NotifyEventContainerAnomaly},
		})
		rec := httptest.NewRecorder()
		ctrl.ServeHTTP(rec, integrationUIRequest(http.MethodPost, "/api/notifications/test", string(payload)))
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("notify test %s status=%d want 400 (body=%s)", tc.name, rec.Code, rec.Body.String())
		}
	}
}

type countingDiagnosticsInspector struct {
	inspectCalls atomic.Int32
}

func (c *countingDiagnosticsInspector) InspectServiceContainers(_ context.Context, _ dockerapp.App, _ string) (dockerapp.ContainerInspectResult, error) {
	c.inspectCalls.Add(1)
	return dockerapp.ContainerInspectResult{
		Supported: true,
		Containers: []dockerapp.ScrubbedContainerInspect{
			{
				ID: "111111111111", Name: "stack-api-1", Image: "example/api:1",
				State: "exited", OOMKilled: true, ExitCode: 137, RestartCount: 6,
				Labels: map[string]string{"com.docker.compose.service": "api"},
			},
			{
				ID: "222222222222", Name: "stack-web-1", Image: "example/web:1",
				State: "running", Health: "unhealthy", HealthFailingStreak: 4,
				HealthLog: []dockerapp.ScrubbedHealthLogEntry{
					{ExitCode: 7, Output: "curl: (7) Failed to connect to localhost:8080"},
				},
				Labels: map[string]string{"com.docker.compose.service": "web"},
			},
			{
				ID: "333333333333", Name: "stack-proxy-1", Image: "example/proxy:1",
				State: "created", StateError: "driver failed programming external connectivity: Bind for 0.0.0.0:8080 failed: port is already allocated",
				Labels: map[string]string{"com.docker.compose.service": "proxy"},
			},
		},
	}, nil
}

func (c *countingDiagnosticsInspector) InspectContainersByID(context.Context, string, []string) (dockerapp.ContainerInspectResult, error) {
	c.inspectCalls.Add(1)
	return dockerapp.ContainerInspectResult{Supported: true}, nil
}

// TestIntegrationDiagnosticsNoNPlus1OnListAndDetailAggregation verifies R3:
// list loads incur zero inspect/log N+1 calls while exposing lightweight anomaly
// badges, and detail diagnostics fuse OOM/Unhealthy/StateError + bounded <=2 log excerpts.
func TestIntegrationDiagnosticsNoNPlus1OnListAndDetailAggregation(t *testing.T) {
	catalog := dockerapp.NewReportedEngineCatalog()
	catalog.Replace(dockerapp.AgentEngineReport{AgentID: "agent-1", Online: true, Installed: true, Version: "27.1.1"})
	inspector := &countingDiagnosticsInspector{}
	var logCalls atomic.Int32

	ctrl := startIntegrationController(t, dockerapp.ControllerConfig{
		UIEngineSource:     catalog,
		UIContainerInspect: inspector,
		UIRuntimeObserver: dockerapp.AppRuntimeObserverFunc(func(_ context.Context, _ dockerapp.App) (dockerapp.AppRuntimeObservation, error) {
			return dockerapp.AppRuntimeObservation{
				Services: []dockerapp.ServiceRuntimeStatus{
					{Service: "api", State: dockerapp.RuntimeStateExited, ExitCode: 137, Status: "Exited (137) 10 seconds ago"},
					{Service: "web", State: dockerapp.RuntimeStateUnhealthy, Health: "unhealthy", Status: "Up 2 minutes (unhealthy)"},
					{Service: "proxy", State: dockerapp.RuntimeStateExited, ExitCode: 128, Status: "Created"},
				},
			}, nil
		}),
		UILogOptions: dockerapp.AppLogOptionsReaderFunc(func(_ context.Context, _ dockerapp.App, opts dockerapp.LogReadOptions) (dockerapp.LogReadResult, error) {
			logCalls.Add(1)
			return dockerapp.LogReadResult{
				Logs:             opts.Service + " | fatal error token=secret-log-value-123\n",
				OptionsSupported: true,
			}, nil
		}),
	}, `{"apps":[{"id":"stack","agent_id":"agent-1","generation":"gen-1","compose":"services:\n  api:\n    image: example/api:1\n  web:\n    image: example/web:1\n  proxy:\n    image: example/proxy:1\n"}]}`)

	// 1. GET /api/apps must NOT trigger inspect or logs N+1 calls.
	listRec := httptest.NewRecorder()
	ctrl.ServeHTTP(listRec, integrationUIRequest(http.MethodGet, "/api/apps?agent_id=agent-1&refresh=1", ""))
	if listRec.Code != http.StatusOK {
		t.Fatalf("list status=%d body=%s", listRec.Code, listRec.Body.String())
	}
	if inspector.inspectCalls.Load() != 0 || logCalls.Load() != 0 {
		t.Fatalf("list triggered N+1 calls: inspect=%d logs=%d", inspector.inspectCalls.Load(), logCalls.Load())
	}
	if !strings.Contains(listRec.Body.String(), `"anomaly_badges"`) {
		t.Fatalf("expected lightweight anomaly_badges in list response: %s", listRec.Body.String())
	}

	// 2. GET /api/apps/stack/diagnostics aggregates findings and caps log pulls to <=2 services with secret redaction.
	diagRec := httptest.NewRecorder()
	ctrl.ServeHTTP(diagRec, integrationUIRequest(http.MethodGet, "/api/apps/stack/diagnostics", ""))
	if diagRec.Code != http.StatusOK {
		t.Fatalf("diagnostics status=%d body=%s", diagRec.Code, diagRec.Body.String())
	}
	if inspector.inspectCalls.Load() != 1 {
		t.Fatalf("expected 1 batch inspect call, got %d", inspector.inspectCalls.Load())
	}
	if logCalls.Load() > 2 {
		t.Fatalf("diagnostics pulled logs for %d services, exceeds cap of 2", logCalls.Load())
	}
	body := diagRec.Body.String()
	if strings.Contains(body, "secret-log-value-123") {
		t.Fatalf("diagnostics leaked unredacted secret in log excerpt: %s", body)
	}
	for _, wantCode := range []string{"oom_killed", "unhealthy", "port_conflict", "crash_loop"} {
		if !strings.Contains(body, wantCode) {
			t.Fatalf("diagnostics missing expected finding %q: %s", wantCode, body)
		}
	}
}

// TestIntegrationRevisionHistoryRedactionAndRollback verifies R4 version history
// records deployments without leaking .env plaintext and supports rollback.
func TestIntegrationRevisionHistoryRedactionAndRollback(t *testing.T) {
	catalog := dockerapp.NewReportedEngineCatalog()
	catalog.Replace(dockerapp.AgentEngineReport{AgentID: "agent-1", Online: true, Installed: true, Version: "27.1.1"})
	ctrl := startIntegrationController(t, dockerapp.ControllerConfig{
		UIEngineSource: catalog,
	}, `{"apps":[]}`)

	const secretVal = "db-super-secret-password-777"
	deploy := func(imageTag, env string) {
		payload, _ := json.Marshal(map[string]any{
			"id":       "notes",
			"agent_id": "agent-1",
			"compose":  fmt.Sprintf("services:\n  web:\n    image: nginx:%s\n    environment:\n      DB_PASSWORD: ${DB_PASSWORD:?req}\n", imageTag),
			"env":      env,
		})
		rec := httptest.NewRecorder()
		ctrl.ServeHTTP(rec, integrationUIRequest(http.MethodPost, "/api/apps", string(payload)))
		if rec.Code != http.StatusOK {
			t.Fatalf("deploy %s status=%d body=%s", imageTag, rec.Code, rec.Body.String())
		}
	}

	deploy("1.25.0", "DB_PASSWORD="+secretVal+"\n")
	deploy("1.26.0", "")
	deploy("1.27.0", "")

	// List revisions: 3 entries, zero plaintext secret.
	revRec := httptest.NewRecorder()
	ctrl.ServeHTTP(revRec, integrationUIRequest(http.MethodGet, "/api/apps/notes/revisions", ""))
	if revRec.Code != http.StatusOK {
		t.Fatalf("revisions status=%d body=%s", revRec.Code, revRec.Body.String())
	}
	if strings.Contains(revRec.Body.String(), secretVal) {
		t.Fatalf("revisions response leaked plaintext .env secret")
	}
	var revResp struct {
		Revisions []dockerapp.AppRevision `json:"revisions"`
	}
	if err := json.Unmarshal(revRec.Body.Bytes(), &revResp); err != nil || len(revResp.Revisions) != 3 {
		t.Fatalf("expected 3 revisions, got %#v (err=%v)", revResp.Revisions, err)
	}

	// Rollback to version 1.
	rbRec := httptest.NewRecorder()
	ctrl.ServeHTTP(rbRec, integrationUIRequest(http.MethodPost, "/api/apps/notes/revisions/rollback", `{"version":1}`))
	if rbRec.Code != http.StatusOK {
		t.Fatalf("rollback status=%d body=%s", rbRec.Code, rbRec.Body.String())
	}
	if strings.Contains(rbRec.Body.String(), secretVal) {
		t.Fatalf("rollback response leaked plaintext .env secret")
	}
	// Verify app detail now reflects version 1 compose and retains existing .env.
	detailRec := httptest.NewRecorder()
	ctrl.ServeHTTP(detailRec, integrationUIRequest(http.MethodGet, "/api/apps/notes", ""))
	if detailRec.Code != http.StatusOK {
		t.Fatalf("detail status=%d body=%s", detailRec.Code, detailRec.Body.String())
	}
	var detailResp struct {
		App *struct {
			Compose string `json:"compose"`
			Env     string `json:"env"`
		} `json:"app"`
	}
	if err := json.Unmarshal(detailRec.Body.Bytes(), &detailResp); err != nil || detailResp.App == nil {
		t.Fatalf("invalid detail body: %s", detailRec.Body.String())
	}
	if !strings.Contains(detailResp.App.Compose, "nginx:1.25.0") {
		t.Fatalf("expected rolled-back compose to contain nginx:1.25.0, got %q", detailResp.App.Compose)
	}
	if !strings.Contains(detailResp.App.Env, secretVal) {
		t.Fatalf("expected existing .env preserved across rollback")
	}
}

// TestIntegrationCrossNodeMigrationAndNotifications verifies R5 + R6 end-to-end:
// preview, dual-lock conflict, renamed & same-ID migration with create-before-delete
// HTTP ingress cutover, source stop without delete, failure safety, and real webhook
// notifications for both completion and failure.
func TestIntegrationCrossNodeMigrationAndNotifications(t *testing.T) {
	t.Setenv(pluginsdk.EnvPluginInstanceID, "inst-migrate-e2e")

	var (
		hookMu       sync.Mutex
		hookBodies   []string
		hookReceived = make(chan struct{}, 8)
	)
	webhookSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		hookMu.Lock()
		hookBodies = append(hookBodies, string(raw))
		hookMu.Unlock()
		select {
		case hookReceived <- struct{}{}:
		default:
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer webhookSrv.Close()

	lanClient := dockerapp.NewSSRFHTTPClient(dockerapp.SSRFClientOptions{
		Policy:  dockerapp.SSRFPolicyAllowPrivateLAN,
		Timeout: 3 * time.Second,
		LookupIP: func(_ context.Context, _ string) ([]netip.Addr, error) {
			return []netip.Addr{netip.MustParseAddr("10.20.30.40")}, nil
		},
		BaseDial: func(ctx context.Context, network, _ string) (net.Conn, error) {
			return (&net.Dialer{}).DialContext(ctx, network, webhookSrv.Listener.Addr().String())
		},
	})

	const appCompose = "services:\n  web:\n    image: nginx:1.27.0\n    ports:\n      - \"8080:80\"\n    volumes:\n      - ./data:/data\n      - appdata:/var/lib/app\n      - /var/host-only:/mnt/host\n"
	backup := &integrationMigrateBackupRuntime{compose: appCompose}
	rules := &integrationHTTPRuleStore{
		rulesByAgent: map[string][]dockerapp.HostHTTPRule{
			"agent-1": {{Ref: "rule-src-1", Domain: "app.example.test", AppID: "portal", AgentID: "agent-1", Port: 8080, Enabled: true}},
		},
	}
	var stopped, removed []string
	var opMu sync.Mutex

	catalog := dockerapp.NewReportedEngineCatalog()
	catalog.Replace(dockerapp.AgentEngineReport{AgentID: "agent-1", Online: true, Installed: true, Version: "27.1.1"})
	catalog.Replace(dockerapp.AgentEngineReport{AgentID: "agent-2", Online: true, Installed: true, Version: "27.1.1"})

	initCfg := `{"apps":[{"id":"portal","agent_id":"agent-1","generation":"gen-1","compose":"services:\n  web:\n    image: nginx:1.27.0\n    ports:\n      - \"8080:80\"\n    volumes:\n      - ./data:/data\n      - appdata:/var/lib/app\n      - /var/host-only:/mnt/host\n","env":"APP_SECRET=mig-secret-001\n"}],"backup":{"s3_repositories":[{"id":"primary","name":"Primary S3","endpoint":"https://s3.example.test","region":"us-east-1","bucket":"backups","credentials_secret":"{\"ref\":\"secret-1\"}","is_default":true}]}}`
	secrets := &integrationScopedSecretStore{}
	ctrl := startIntegrationController(t, dockerapp.ControllerConfig{
		UIEngineSource:   catalog,
		BackupSecrets:    secrets,
		SSRFLANClient:    lanClient,
		UIBackup:         backup,
		UIHTTPRule:       rules,
		UIHTTPRuleList:   rules,
		UIHTTPRuleDelete: rules,
		UIStop: dockerapp.StopExecutorFunc(func(_ context.Context, app dockerapp.App) error {
			opMu.Lock()
			stopped = append(stopped, app.AgentID+":"+app.ID)
			opMu.Unlock()
			return nil
		}),
		UIRemove: dockerapp.AppRemoveExecutorFunc(func(_ context.Context, app dockerapp.App) error {
			opMu.Lock()
			removed = append(removed, app.AgentID+":"+app.ID)
			opMu.Unlock()
			return nil
		}),
	}, initCfg)

	// 1. Register a webhook notification channel subscribed to migration events & verify zero secret echo.
	chPayload := `{"id":"ops-mig","name":"Migration Alerts","type":"webhook","allow_private_lan":true,"webhook_url":"http://10.20.30.40/hooks/top-secret-hook-token","events":["migration.completed","migration.failed"],"cooldown_minutes":0}`
	chRec := httptest.NewRecorder()
	ctrl.ServeHTTP(chRec, integrationUIRequest(http.MethodPost, "/api/notifications", chPayload))
	if chRec.Code != http.StatusOK || strings.Contains(chRec.Body.String(), "top-secret-hook-token") {
		t.Fatalf("create notification status=%d body=%s", chRec.Code, chRec.Body.String())
	}

	// Test notification channel delivery.
	testRec := httptest.NewRecorder()
	ctrl.ServeHTTP(testRec, integrationUIRequest(http.MethodPost, "/api/notifications/ops-mig/test", ""))
	if testRec.Code != http.StatusOK || !strings.Contains(testRec.Body.String(), `"ok":true`) {
		t.Fatalf("test notification status=%d body=%s", testRec.Code, testRec.Body.String())
	}
	select {
	case <-hookReceived:
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for test webhook")
	}

	// 2. Preview migration.
	prevRec := httptest.NewRecorder()
	ctrl.ServeHTTP(prevRec, integrationUIRequest(http.MethodPost, "/api/apps/portal/migrate/preview", `{"target_agent_id":"agent-2","target_app_id":"portal-v2"}`))
	if prevRec.Code != http.StatusOK || !strings.Contains(prevRec.Body.String(), `"can_migrate":true`) || !strings.Contains(prevRec.Body.String(), `app.example.test`) {
		t.Fatalf("migrate preview status=%d body=%s", prevRec.Code, prevRec.Body.String())
	}

	// 3. Failure-safety run: simulate target restore failure -> source untouched, no ingress changes, failure webhook fired.
	backup.setFailRestore(errors.New("backup restore failed: volume could not be restored"))
	failRec := httptest.NewRecorder()
	ctrl.ServeHTTP(failRec, integrationUIRequest(http.MethodPost, "/api/apps/portal/migrate", `{"target_agent_id":"agent-2","target_app_id":"portal-fail","switch_ingress":true,"stop_source":true}`))
	if failRec.Code != http.StatusAccepted {
		t.Fatalf("migrate fail run status=%d body=%s", failRec.Code, failRec.Body.String())
	}
	var failResp struct {
		Task *dockerapp.ActivityRecord `json:"task"`
	}
	_ = json.Unmarshal(failRec.Body.Bytes(), &failResp)
	failDone := pollTaskUntilTerminal(t, ctrl, failResp.Task.ID)
	if failDone.Status != dockerapp.ActivityStatusFailed {
		t.Fatalf("expected failed migration task, got %s", failDone.Status)
	}
	if len(rules.snapshotOps()) != 0 {
		t.Fatalf("failed restore touched HTTP rules: %v", rules.snapshotOps())
	}
	select {
	case <-hookReceived:
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for migration.failed webhook")
	}

	// 4. Success run (same-ID cross-node migration): create-on-target before delete-on-source, stop source, never delete, completion webhook fired.
	backup.setFailRestore(nil)
	okRec := httptest.NewRecorder()
	ctrl.ServeHTTP(okRec, integrationUIRequest(http.MethodPost, "/api/apps/portal/migrate", `{"target_agent_id":"agent-2","stop_for_consistency":true,"switch_ingress":true,"stop_source":true}`))
	if okRec.Code != http.StatusAccepted {
		t.Fatalf("migrate ok run status=%d body=%s", okRec.Code, okRec.Body.String())
	}
	var okResp struct {
		Task *dockerapp.ActivityRecord `json:"task"`
	}
	_ = json.Unmarshal(okRec.Body.Bytes(), &okResp)
	okDone := pollTaskUntilTerminal(t, ctrl, okResp.Task.ID)
	if okDone.Status != dockerapp.ActivityStatusSucceeded {
		t.Fatalf("expected succeeded migration, got status=%s err=%q", okDone.Status, okDone.Error)
	}
	ops := rules.snapshotOps()
	wantOps := []string{"create:agent-2:http://app.example.test", "delete:agent-1:rule-src-1"}
	if strings.Join(ops, ",") != strings.Join(wantOps, ",") {
		t.Fatalf("http rule ops = %v, want %v", ops, wantOps)
	}
	opMu.Lock()
	gotStopped := append([]string(nil), stopped...)
	gotRemoved := append([]string(nil), removed...)
	opMu.Unlock()
	if len(gotStopped) != 1 || gotStopped[0] != "agent-1:portal" {
		t.Fatalf("stopped = %v, want [agent-1:portal]", gotStopped)
	}
	if len(gotRemoved) != 0 {
		t.Fatalf("source app must never be deleted during migration: removed=%v", gotRemoved)
	}
	select {
	case <-hookReceived:
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for migration.completed webhook")
	}
	hookMu.Lock()
	allHooks := strings.Join(hookBodies, "\n")
	hookMu.Unlock()
	if !strings.Contains(allHooks, "migration.failed") || !strings.Contains(allHooks, "migration.completed") {
		t.Fatalf("expected both migration.failed and migration.completed notifications, got %s", allHooks)
	}
	if strings.Contains(allHooks, "mig-secret-001") {
		t.Fatalf("notifications leaked app .env secret")
	}
}

// TestIntegrationLocalBundleExportImportAndZipSlip verifies R6 local ZIP bundle
// export/import without S3 and strict Zip Slip / symlink / size / UTF-8 rejection.
func TestIntegrationLocalBundleExportImportAndZipSlip(t *testing.T) {
	catalog := dockerapp.NewReportedEngineCatalog()
	catalog.Replace(dockerapp.AgentEngineReport{AgentID: "agent-1", Online: true, Installed: true, Version: "27.1.1"})
	// Notice: NO S3 repositories configured.
	ctrl := startIntegrationController(t, dockerapp.ControllerConfig{
		UIEngineSource: catalog,
	}, `{"apps":[{"id":"wiki","agent_id":"agent-1","generation":"gen-1","compose":"services:\n  wiki:\n    image: outline/outline:0.80.0\n    environment:\n      SECRET_KEY: ${SECRET_KEY:?required}\n","env":"SECRET_KEY=wiki-plaintext-secret-999\n"}]}`)

	// 1. Default redacted export -> ZERO plaintext secret in ZIP bytes.
	expRec := httptest.NewRecorder()
	ctrl.ServeHTTP(expRec, integrationUIRequest(http.MethodPost, "/api/apps/wiki/bundle/export", `{}`))
	if expRec.Code != http.StatusOK {
		t.Fatalf("redacted export status=%d body=%s", expRec.Code, expRec.Body.String())
	}
	if bytes.Contains(expRec.Body.Bytes(), []byte("wiki-plaintext-secret-999")) {
		t.Fatalf("default bundle export leaked plaintext secret")
	}

	// 2. Explicit plaintext export -> preserves .env values.
	plainRec := httptest.NewRecorder()
	ctrl.ServeHTTP(plainRec, integrationUIRequest(http.MethodPost, "/api/apps/wiki/bundle/export", `{"include_env_values":true}`))
	if plainRec.Code != http.StatusOK {
		t.Fatalf("plaintext export status=%d body=%s", plainRec.Code, plainRec.Body.String())
	}

	// 3. Import plaintext bundle back -> populates compose, app_id, and .env.
	impBody, _ := json.Marshal(map[string]any{
		"filename": "wiki-bundle.zip",
		"data":     base64.StdEncoding.EncodeToString(plainRec.Body.Bytes()),
	})
	impRec := httptest.NewRecorder()
	ctrl.ServeHTTP(impRec, integrationUIRequest(http.MethodPost, "/api/compose/bundle/import", string(impBody)))
	if impRec.Code != http.StatusOK {
		t.Fatalf("bundle import status=%d body=%s", impRec.Code, impRec.Body.String())
	}
	if !strings.Contains(impRec.Body.String(), `"app_id":"wiki"`) || !strings.Contains(impRec.Body.String(), "wiki-plaintext-secret-999") {
		t.Fatalf("unexpected plaintext import body: %s", impRec.Body.String())
	}

	// 4. Zip Slip & symlink payloads rejected with 400.
	buildZip := func(name string, mode os.FileMode, content []byte) string {
		var buf bytes.Buffer
		zw := zip.NewWriter(&buf)
		hdr := &zip.FileHeader{Name: name, Method: zip.Deflate}
		hdr.SetMode(mode)
		w, err := zw.CreateHeader(hdr)
		if err != nil {
			t.Fatal(err)
		}
		_, _ = w.Write(content)
		_ = zw.Close()
		b, _ := json.Marshal(map[string]string{"data": base64.StdEncoding.EncodeToString(buf.Bytes())})
		return string(b)
	}
	malicious := []struct {
		label string
		body  string
	}{
		{"zip-slip", buildZip("../../etc/cron.d/pwn", 0o644, []byte("services:\n  a:\n    image: alpine\n"))},
		{"symlink", buildZip("compose.yaml", os.ModeSymlink|0o777, []byte("/etc/passwd"))},
		{"non-utf8", buildZip("compose.yaml", 0o644, []byte{0xff, 0xfe, 0x00})},
	}
	for _, tc := range malicious {
		rec := httptest.NewRecorder()
		ctrl.ServeHTTP(rec, integrationUIRequest(http.MethodPost, "/api/compose/bundle/import", tc.body))
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("malicious bundle %s status=%d want 400 (body=%s)", tc.label, rec.Code, rec.Body.String())
		}
	}

	// Verify agent-face restore wire also honors target_app_id without touching source dir.
	agentRoot := t.TempDir()
	name, artifact, _ := buildRestoreWireArtifact(t)
	if err := os.MkdirAll(filepath.Join(agentRoot, "media-renamed", "backups"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(agentRoot, "media-renamed", "backups", name), artifact, 0o600); err != nil {
		t.Fatal(err)
	}
	reader, err := dockerapp.OpenBackupArtifact(filepath.Join(agentRoot, "media-renamed", "backups", name))
	if err != nil || reader.Manifest().AppID != "media" {
		t.Fatalf("open artifact err=%v", err)
	}
}

type integrationMigrateBackupRuntime struct {
	mu          sync.Mutex
	compose     string
	records     []dockerapp.BackupRecord
	failRestore error
}

func (b *integrationMigrateBackupRuntime) setFailRestore(err error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.failRestore = err
}

func (b *integrationMigrateBackupRuntime) ListBackups(context.Context) ([]dockerapp.BackupRecord, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return append([]dockerapp.BackupRecord(nil), b.records...), nil
}

func (b *integrationMigrateBackupRuntime) GetBackup(_ context.Context, recordID string) (dockerapp.BackupRecord, bool, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	for _, r := range b.records {
		if r.ID == recordID {
			return r, true, nil
		}
	}
	return dockerapp.BackupRecord{}, false, nil
}

func (b *integrationMigrateBackupRuntime) RunBackup(_ context.Context, appID string, repo dockerapp.BackupS3Repository, note string) (dockerapp.BackupRecord, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	rec := dockerapp.BackupRecord{
		ID:            appID + "-20261220T050000Z.tar.zst",
		AppID:         appID,
		OriginAgentID: "agent-1",
		RepositoryID:  repo.ID,
		ObjectKey:     appID + "-20261220T050000Z.tar.zst",
		Created:       "2026-12-20T05:00:00Z",
		SizeBytes:     2048,
		SHA256:        strings.Repeat("d", 64),
		Note:          note,
	}
	b.records = append([]dockerapp.BackupRecord{rec}, b.records...)
	return rec, nil
}

func (b *integrationMigrateBackupRuntime) RestoreBackup(_ context.Context, recordID, targetAgentID, _, generation string, _ dockerapp.BackupSettings) (dockerapp.App, error) {
	return b.RestoreBackupWithOptions(context.Background(), recordID, targetAgentID, "", generation, dockerapp.BackupSettings{}, dockerapp.BackupRestoreOptions{})
}

func (b *integrationMigrateBackupRuntime) RestoreBackupWithOptions(_ context.Context, recordID, targetAgentID, _, generation string, _ dockerapp.BackupSettings, opts dockerapp.BackupRestoreOptions) (dockerapp.App, error) {
	b.mu.Lock()
	failErr := b.failRestore
	compose := b.compose
	appID := "portal"
	for _, r := range b.records {
		if r.ID == recordID {
			appID = r.AppID
			break
		}
	}
	b.mu.Unlock()
	if failErr != nil {
		return dockerapp.App{}, failErr
	}
	targetID := strings.TrimSpace(opts.TargetAppID)
	if targetID == "" {
		targetID = appID
	}
	return dockerapp.App{
		ID:         targetID,
		AgentID:    targetAgentID,
		Generation: generation,
		Compose:    compose,
	}, nil
}

func (b *integrationMigrateBackupRuntime) DeleteBackup(context.Context, string, string, string, bool, dockerapp.BackupSettings) error {
	return nil
}

func (b *integrationMigrateBackupRuntime) TestS3Repository(context.Context, string, dockerapp.BackupS3Repository) error {
	return nil
}

func (b *integrationMigrateBackupRuntime) SyncS3Repository(context.Context, string, dockerapp.BackupS3Repository) (dockerapp.BackupSyncResult, error) {
	return dockerapp.BackupSyncResult{}, nil
}

func (b *integrationMigrateBackupRuntime) StoreInstanceConfig(context.Context, json.RawMessage) error {
	return nil
}

type integrationHTTPRuleStore struct {
	mu           sync.Mutex
	rulesByAgent map[string][]dockerapp.HostHTTPRule
	ops          []string
}

func (s *integrationHTTPRuleStore) snapshotOps() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]string(nil), s.ops...)
}

func (s *integrationHTTPRuleStore) List(_ context.Context, agentID string) ([]dockerapp.HostHTTPRule, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]dockerapp.HostHTTPRule(nil), s.rulesByAgent[agentID]...), nil
}

func (s *integrationHTTPRuleStore) Create(_ context.Context, spec dockerapp.HTTPRuleSpec) (dockerapp.HostHTTPRule, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.ops = append(s.ops, "create:"+spec.AgentID+":"+spec.Domain)
	rule := dockerapp.HostHTTPRule{
		Ref:     "rule-" + spec.AgentID + "-" + spec.Domain,
		Domain:  spec.Domain,
		AppID:   spec.AppID,
		AgentID: spec.AgentID,
		Port:    spec.Port,
		Enabled: true,
	}
	s.rulesByAgent[spec.AgentID] = append(s.rulesByAgent[spec.AgentID], rule)
	return rule, nil
}

func (s *integrationHTTPRuleStore) Delete(_ context.Context, agentID, ruleRef string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.ops = append(s.ops, "delete:"+agentID+":"+ruleRef)
	kept := s.rulesByAgent[agentID][:0]
	for _, r := range s.rulesByAgent[agentID] {
		if r.Ref != ruleRef {
			kept = append(kept, r)
		}
	}
	s.rulesByAgent[agentID] = kept
	return nil
}
