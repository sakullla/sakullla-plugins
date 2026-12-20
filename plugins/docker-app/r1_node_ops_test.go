package dockerapp

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	pluginsdk "github.com/sakullla/nginx-reverse-emby/plugin-sdk/go"
)

func TestComposeLogsUntilValidationAndLegacyFallback(t *testing.T) {
	t.Parallel()

	// Valid --until options
	args, err := buildComposeLogsArgs(LogReadOptions{
		Service:    "web",
		Tail:       100,
		Since:      "1h",
		Until:      "2026-12-20T03:00:00Z",
		Timestamps: true,
	})
	if err != nil {
		t.Fatalf("buildComposeLogsArgs failed: %v", err)
	}
	joined := strings.Join(args, " ")
	if !strings.Contains(joined, "--since 1h") || !strings.Contains(joined, "--until 2026-12-20T03:00:00Z") || !strings.HasSuffix(joined, " web") {
		t.Fatalf("unexpected compose logs args: %q", joined)
	}

	// Invalid --until rejected fail-closed
	for _, bad := range []string{"10m;rm -rf /", "--until=5m", "10x", "2026-99-99"} {
		if _, err := validateLogReadOptions(LogReadOptions{Until: bad}); !errors.Is(err, ErrInvalidLogOptions) {
			t.Errorf("expected ErrInvalidLogOptions for until=%q, got %v", bad, err)
		}
	}

	// Legacy dockerproxy rejecting --until falls back cleanly while keeping --tail/--since
	root := t.TempDir()
	if _, err := PrepareAppWorkspace(root, "demo", "services:\n  web:\n    image: nginx:1.27\n"); err != nil {
		t.Fatal(err)
	}
	var seenCommands []string
	runner := CommandRunnerFunc(func(_ context.Context, _ string, _ string, args ...string) ([]byte, error) {
		cmd := strings.Join(args, " ")
		seenCommands = append(seenCommands, cmd)
		if strings.Contains(cmd, "--until") {
			return []byte("Docker command is not allowed"), errors.New("exit status 1")
		}
		return []byte("web-1 | hello world\n"), nil
	})
	controller := newCallController(t, root, runner, nil)
	payload, _ := json.Marshal(composeCallRequest{
		Action: "logs",
		AppID:  "demo",
		Tail:   50,
		Since:  "30m",
		Until:  "5m",
	})
	raw, err := controller.Call(context.Background(), "gen-1", pluginCallComposeName, payload)
	if err != nil {
		t.Fatalf("callComposeLogs failed on legacy --until fallback: %v", err)
	}
	var res LogReadResult
	if err := json.Unmarshal(raw, &res); err != nil {
		t.Fatal(err)
	}
	if !res.OptionsSupported || !res.UntilUnsupported || res.LegacyFallback || res.Until != "" || res.Tail != 50 {
		t.Fatalf("unexpected --until fallback result: %#v (commands=%v)", res, seenCommands)
	}
	if len(seenCommands) != 2 || !strings.Contains(seenCommands[0], "--until 5m") || strings.Contains(seenCommands[1], "--until") {
		t.Fatalf("unexpected retry commands: %v", seenCommands)
	}
}

func TestScrubbedContainerInspectCarriesBoundedStateErrorAndFailingStreak(t *testing.T) {
	t.Parallel()

	rawItems := []ScrubbedContainerInspect{{
		ID:                  "abc123456789",
		Name:                "/demo-web-1",
		State:               "exited",
		StateError:          "failed to bind port\x00\npassword=supersecret123 " + strings.Repeat("x", 400),
		Health:              "unhealthy",
		HealthFailingStreak: 5,
		EnvKeys:             []string{"DB_PASSWORD=plaintext-should-strip", "APP_ENV=prod"},
	}}
	cleaned := sanitizeScrubbedContainers(rawItems)
	if len(cleaned) != 1 {
		t.Fatalf("len=%d", len(cleaned))
	}
	item := cleaned[0]
	if item.HealthFailingStreak != 5 {
		t.Fatalf("HealthFailingStreak=%d, want 5", item.HealthFailingStreak)
	}
	if len(item.StateError) > maxStateErrorBytes || strings.Contains(item.StateError, "supersecret123") || strings.ContainsAny(item.StateError, "\x00\n") {
		t.Fatalf("StateError not properly scrubbed/bounded: %q", item.StateError)
	}
	if strings.Join(item.EnvKeys, ",") != "APP_ENV,DB_PASSWORD" {
		t.Fatalf("EnvKeys leaked values or unsorted: %v", item.EnvKeys)
	}
}

func TestComposeConfigQuietCheckEphemeralWorkspaceAndLegacyFallback(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	// Pre-create a live app workspace to ensure config-check NEVER modifies it.
	liveCompose := "services:\n  web:\n    image: nginx:1.27\n"
	liveWS, err := PrepareAppWorkspace(root, "live-app", liveCompose)
	if err != nil {
		t.Fatal(err)
	}

	t.Run("valid-compose-and-cleans-ephemeral-dir", func(t *testing.T) {
		var sawConfigQuiet, sawRemove bool
		var checkDir string
		runner := CommandRunnerFunc(func(_ context.Context, dir string, _ string, args ...string) ([]byte, error) {
			cmd := strings.Join(args, " ")
			if cmd == "compose config --quiet" {
				sawConfigQuiet = true
				checkDir = dir
				if dir == liveWS.Dir {
					t.Fatal("config-check touched live app workspace!")
				}
				return nil, nil
			}
			if cmd == "workspace remove" {
				sawRemove = true
				return nil, nil
			}
			return nil, errors.New("unexpected command: " + cmd)
		})
		ctrl := newCallController(t, root, runner, nil)
		payload, _ := json.Marshal(composeCallRequest{
			Action:  "config-check",
			Compose: "services:\n  app:\n    image: caddy:2.8\n",
			Env:     "API_SECRET=top-secret-val\n",
		})
		raw, err := ctrl.Call(context.Background(), "gen-1", pluginCallComposeName, payload)
		if err != nil {
			t.Fatalf("config-check failed: %v", err)
		}
		var res ComposeEngineCheckResult
		if err := json.Unmarshal(raw, &res); err != nil {
			t.Fatal(err)
		}
		if !res.Supported || !res.Valid || !sawConfigQuiet || !sawRemove {
			t.Fatalf("unexpected result=%#v sawConfig=%v sawRemove=%v", res, sawConfigQuiet, sawRemove)
		}
		if _, statErr := os.Stat(checkDir); !os.IsNotExist(statErr) {
			t.Fatalf("ephemeral checkDir %q was not cleaned up", checkDir)
		}
		afterLive, _ := os.ReadFile(filepath.Join(liveWS.Dir, ComposeFileName))
		if string(afterLive) != liveCompose {
			t.Fatal("live app compose.yaml was altered")
		}
	})

	t.Run("invalid-compose-redacts-env-secrets", func(t *testing.T) {
		runner := CommandRunnerFunc(func(_ context.Context, _ string, _ string, args ...string) ([]byte, error) {
			if strings.Join(args, " ") == "compose config --quiet" {
				return []byte("services.app.ports invalid: leaked super-secret-pw-999"), errors.New("exit status 1")
			}
			return nil, nil
		})
		ctrl := newCallController(t, root, runner, nil)
		payload, _ := json.Marshal(composeCallRequest{
			Action:  "config-check",
			Compose: "services:\n  app:\n    image: caddy:2.8\n",
			Env:     "DB_PASSWORD=super-secret-pw-999\n",
		})
		raw, err := ctrl.Call(context.Background(), "gen-1", pluginCallComposeName, payload)
		if err != nil {
			t.Fatalf("config-check error: %v", err)
		}
		var res ComposeEngineCheckResult
		if err := json.Unmarshal(raw, &res); err != nil {
			t.Fatal(err)
		}
		if !res.Supported || res.Valid || strings.Contains(res.Message, "super-secret-pw-999") {
			t.Fatalf("expected invalid result without secret leak: %#v", res)
		}
	})

	t.Run("legacy-proxy-degrades-gracefully", func(t *testing.T) {
		runner := CommandRunnerFunc(func(_ context.Context, _ string, _ string, args ...string) ([]byte, error) {
			if strings.Join(args, " ") == "compose config --quiet" {
				return []byte("Docker command is not allowed"), errors.New("exit status 1")
			}
			return nil, nil
		})
		ctrl := newCallController(t, root, runner, nil)
		payload, _ := json.Marshal(composeCallRequest{
			Action:  "config-check",
			Compose: "services:\n  app:\n    image: caddy:2.8\n",
		})
		raw, err := ctrl.Call(context.Background(), "gen-1", pluginCallComposeName, payload)
		if err != nil {
			t.Fatalf("legacy fallback returned error: %v", err)
		}
		var res ComposeEngineCheckResult
		if err := json.Unmarshal(raw, &res); err != nil {
			t.Fatal(err)
		}
		if res.Supported || !res.Valid || res.UnsupportedReason != "legacy_agent_proxy" {
			t.Fatalf("unexpected legacy fallback result: %#v", res)
		}
	})

	t.Run("invalid-relative-bind-does-not-leak-preview-dir", func(t *testing.T) {
		var sawConfigQuiet, sawRemove bool
		runner := CommandRunnerFunc(func(_ context.Context, _ string, _ string, args ...string) ([]byte, error) {
			cmd := strings.Join(args, " ")
			if cmd == "compose config --quiet" {
				sawConfigQuiet = true
				return []byte("services.app.volumes invalid path"), errors.New("exit status 1")
			}
			if cmd == "workspace remove" {
				sawRemove = true
				return nil, nil
			}
			return nil, nil
		})
		ctrl := newCallController(t, root, runner, nil)
		payload, _ := json.Marshal(composeCallRequest{
			Action:  "config-check",
			Compose: "services:\n  app:\n    image: caddy:2.8\n    volumes:\n      - ../escape:/data\n",
		})
		raw, err := ctrl.Call(context.Background(), "gen-1", pluginCallComposeName, payload)
		if err != nil {
			t.Fatalf("config-check failed unexpectedly: %v", err)
		}
		var res ComposeEngineCheckResult
		if err := json.Unmarshal(raw, &res); err != nil {
			t.Fatal(err)
		}
		if !sawConfigQuiet || !sawRemove || !res.Supported || res.Valid {
			t.Fatalf("unexpected result=%#v sawConfig=%v sawRemove=%v", res, sawConfigQuiet, sawRemove)
		}
		entries, err := os.ReadDir(root)
		if err != nil {
			t.Fatal(err)
		}
		for _, entry := range entries {
			if strings.HasPrefix(entry.Name(), "preview-check-") {
				t.Fatalf("leaked ephemeral preview directory: %s", entry.Name())
			}
		}
	})

	t.Run("error-mentioning-docker-sock-redacted-and-not-misclassified-as-legacy", func(t *testing.T) {
		runner := CommandRunnerFunc(func(_ context.Context, _ string, _ string, args ...string) ([]byte, error) {
			if strings.Join(args, " ") == "compose config --quiet" {
				return []byte("invalid mount unix:///var/run/docker.sock and /var/run/docker.sock"), errors.New("exit status 1")
			}
			return nil, nil
		})
		agentCtrl := newCallController(t, root, runner, nil)
		rt := &hostCapabilityRuntime{
			client: hostCallFunc(func(ctx context.Context, call pluginsdk.HostRuntimeCall, out any) error {
				var req struct {
					Payload json.RawMessage `json:"payload"`
				}
				if err := json.Unmarshal(call.Payload, &req); err != nil {
					return err
				}
				raw, err := agentCtrl.Call(ctx, "gen-1", pluginCallComposeName, req.Payload)
				if err != nil {
					return err
				}
				return json.Unmarshal(raw, out)
			}),
		}
		res, err := rt.CheckComposeConfig(context.Background(), "agent-1", "services:\n  app:\n    image: caddy:2.8\n", "")
		if err != nil {
			t.Fatalf("CheckComposeConfig returned error: %v", err)
		}
		if !res.Supported || res.Valid || res.UnsupportedReason != "" {
			t.Fatalf("docker.sock error was misclassified as legacy_agent: %#v", res)
		}
		if strings.Contains(strings.ToLower(res.Message), "docker.sock") || strings.Contains(strings.ToLower(res.Message), "unix://") {
			t.Fatalf("expected docker.sock markers redacted, got %q", res.Message)
		}
	})
}

func TestNodeResourceInspectSafeAndManagedAppsOnImages(t *testing.T) {
	t.Parallel()

	t.Run("volume-and-network-inspect-safe-and-legacy-fallback", func(t *testing.T) {
		t.Parallel()
		runner := CommandRunnerFunc(func(_ context.Context, _ string, _ string, args ...string) ([]byte, error) {
			cmd := strings.Join(args, " ")
			switch cmd {
			case "volume inspect-safe pgdata":
				return []byte(`[{"name":"pgdata","driver":"local","scope":"local","mountpoint":"/var/lib/docker/volumes/pgdata/_data","options":{"password":"secret-val","type":"nfs"}}]`), nil
			case "network inspect-safe app_default":
				return []byte(`[{"id":"net123","name":"app_default","driver":"bridge","scope":"local","subnets":[{"subnet":"172.19.0.0/16","gateway":"172.19.0.1"}],"containers":[{"id":"c1","name":"app-web-1","ipv4_address":"172.19.0.2/16"}]}]`), nil
			case "volume inspect-safe legacy-vol":
				return []byte("Docker command is not allowed"), errors.New("exit status 1")
			default:
				return nil, errors.New("unexpected " + cmd)
			}
		})
		ctrl := newCallController(t, t.TempDir(), runner, nil)

		volPayload, _ := json.Marshal(imageCallRequest{Action: "resource-inspect", AgentID: "agent-1", Kind: "volume", Name: "pgdata"})
		rawVol, err := ctrl.Call(context.Background(), "gen-1", pluginCallImageName, volPayload)
		if err != nil {
			t.Fatal(err)
		}
		var volRes NodeResourceInspectResult
		if err := json.Unmarshal(rawVol, &volRes); err != nil {
			t.Fatal(err)
		}
		if !volRes.Supported || !volRes.Found || volRes.Volume == nil || volRes.Volume.Options["password"] != "[REDACTED]" {
			t.Fatalf("unexpected volume inspect result: %#v", volRes)
		}

		netPayload, _ := json.Marshal(imageCallRequest{Action: "resource-inspect", AgentID: "agent-1", Kind: "network", Name: "app_default"})
		rawNet, err := ctrl.Call(context.Background(), "gen-1", pluginCallImageName, netPayload)
		if err != nil {
			t.Fatal(err)
		}
		var netRes NodeResourceInspectResult
		if err := json.Unmarshal(rawNet, &netRes); err != nil {
			t.Fatal(err)
		}
		if !netRes.Supported || !netRes.Found || netRes.Network == nil || len(netRes.Network.Containers) != 1 || netRes.Network.Subnets[0].Subnet != "172.19.0.0/16" {
			t.Fatalf("unexpected network inspect result: %#v", netRes)
		}

		legacyPayload, _ := json.Marshal(imageCallRequest{Action: "resource-inspect", AgentID: "agent-1", Kind: "volume", Name: "legacy-vol"})
		rawLegacy, err := ctrl.Call(context.Background(), "gen-1", pluginCallImageName, legacyPayload)
		if err != nil {
			t.Fatal(err)
		}
		var legacyRes NodeResourceInspectResult
		if err := json.Unmarshal(rawLegacy, &legacyRes); err != nil {
			t.Fatal(err)
		}
		if legacyRes.Supported || legacyRes.UnsupportedReason != "legacy_agent_proxy" {
			t.Fatalf("expected legacy fallback, got %#v", legacyRes)
		}
	})

	t.Run("http-endpoint-validates-and-returns-resource-inspect", func(t *testing.T) {
		t.Parallel()
		ctrl := newTestUIController(t, ControllerConfig{
			UINodeResourceInspect: NodeResourceInspectorFunc(func(_ context.Context, agentID, kind, name string) (NodeResourceInspectResult, error) {
				return NodeResourceInspectResult{
					AgentID:   agentID,
					Kind:      kind,
					Name:      name,
					Supported: true,
					Found:     true,
					Volume:    &ScrubbedVolumeInspect{Name: name, Driver: "local"},
				}, nil
			}),
		})
		rec := httptest.NewRecorder()
		req := newAuthorizedUIRequest(http.MethodGet, "/api/nodes/resources/inspect?agent_id=agent-1&kind=volume&name=pgdata", nil)
		ctrl.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
		}
		var body appAPIResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatal(err)
		}
		if body.ResourceInspect == nil || !body.ResourceInspect.Supported || body.ResourceInspect.Volume == nil || body.ResourceInspect.Volume.Name != "pgdata" {
			t.Fatalf("unexpected HTTP resource inspect: %#v", body.ResourceInspect)
		}

		// Invalid kind rejected
		badRec := httptest.NewRecorder()
		ctrl.ServeHTTP(badRec, newAuthorizedUIRequest(http.MethodGet, "/api/nodes/resources/inspect?agent_id=agent-1&kind=container&name=pgdata", nil))
		if badRec.Code != http.StatusBadRequest {
			t.Fatalf("expected 400 for invalid kind, got %d", badRec.Code)
		}
	})

	t.Run("node-images-include-managed-apps", func(t *testing.T) {
		t.Parallel()
		containers := []dockerPSContainer{
			{Image: "nginx:1.27", Labels: AppLabel + "=blog"},
			{Image: "docker.io/library/nginx:1.27", Labels: "com.docker.compose.project=docs"},
		}
		usedImages, _, imageApps := indexContainerResourceUsage(containers)
		rows := []rawDockerImageLSRow{{ID: "sha256:abcdef123456", Repository: "nginx", Tag: "1.27", Size: "120MB"}}
		items := buildNodeImageItems(rows, usedImages, imageApps)
		if len(items) != 1 || strings.Join(items[0].ManagedApps, ",") != "blog,docs" {
			t.Fatalf("expected managed_apps=[blog,docs], got %#v", items)
		}
	})
}

func newAuthorizedUIRequest(method, target string, body io.Reader) *http.Request {
	bodyStr := ""
	if body != nil {
		raw, _ := io.ReadAll(body)
		bodyStr = string(raw)
	}
	req := uiRequest(method, target, bodyStr)
	if bodyStr != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	return req
}

func newJSONUIRequest(t *testing.T, method, target string, payload any) *http.Request {
	t.Helper()
	raw, err := json.Marshal(payload)
	if err != nil {
		t.Fatal(err)
	}
	return newAuthorizedUIRequest(method, target, bytes.NewReader(raw))
}

func newTestUIController(t *testing.T, cfg ControllerConfig) *Controller {
	t.Helper()
	return newTestUIControllerWithApps(t, nil, cfg)
}

func newTestUIControllerWithApps(t *testing.T, apps []App, cfg ControllerConfig) *Controller {
	t.Helper()
	if cfg.UIEngineSource == nil {
		catalog := NewReportedEngineCatalog()
		catalog.Replace(AgentEngineReport{AgentID: "agent-1", Online: true, Installed: true, Version: "27.0.0"})
		cfg.UIEngineSource = catalog
	}
	if cfg.UIApply == nil {
		cfg.UIApply = AppApplyExecutorFunc(func(_ context.Context, _ App) error { return nil })
	}
	if cfg.UIWorkDirRoot == "" {
		cfg.UIWorkDirRoot = t.TempDir()
	}
	if cfg.PackageDigest == "" {
		cfg.PackageDigest = "pkg"
	}
	if cfg.ArtifactDigest == "" {
		cfg.ArtifactDigest = "art"
	}
	if cfg.Admission == nil {
		cfg.Admission = TypedHandleAdmissionFunc(func(context.Context, pluginsdk.RPCHandshakeRequest, []App) (PreparedAdmission, error) {
			return PreparedAdmissionFuncs{}, nil
		})
	}
	controller, err := NewController(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := controller.Handshake(context.Background(), pluginsdk.RPCHandshakeRequest{
		ABI: pluginsdk.RPCABIV1, PluginID: PluginID, PluginVersion: PluginVersion,
		PackageDigest: cfg.PackageDigest, ArtifactDigest: cfg.ArtifactDigest,
		GrantedScopes: requiredGrants(), Generation: "gen-1",
	}); err != nil {
		t.Fatal(err)
	}
	cfgObj := map[string]any{"apps": apps}
	if apps == nil {
		cfgObj["apps"] = []App{}
	}
	rawCfg, err := json.Marshal(cfgObj)
	if err != nil {
		t.Fatal(err)
	}
	if resp := controller.Prepare(context.Background(), pluginsdk.LifecycleRequest{Generation: "gen-1", Config: rawCfg}); resp.Error != nil {
		t.Fatal(resp.Error)
	}
	if resp := controller.Activate(context.Background(), pluginsdk.LifecycleRequest{Generation: "gen-1"}); resp.Error != nil {
		t.Fatal(resp.Error)
	}
	t.Cleanup(func() {
		_ = controller.Stop(context.Background(), pluginsdk.LifecycleRequest{Generation: "gen-1"})
	})
	return controller
}
