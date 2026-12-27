package dockerapp

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestSingleServiceLifecycleActionsAndLegacyFallback(t *testing.T) {
	t.Parallel()

	t.Run("executes exact allowlisted single-service commands", func(t *testing.T) {
		t.Parallel()
		var (
			mu       sync.Mutex
			recorded [][]string
		)
		ctrl := newCallController(t, t.TempDir(), CommandRunnerFunc(func(_ context.Context, _ string, name string, args ...string) ([]byte, error) {
			if name != "docker" {
				t.Fatalf("unexpected binary %q", name)
			}
			mu.Lock()
			recorded = append(recorded, append([]string(nil), args...))
			mu.Unlock()
			return []byte("ok\n"), nil
		}), nil)

		cases := []struct {
			action string
			wait   bool
			want   string
		}{
			{action: "service-start", want: "compose start web"},
			{action: "service-stop", want: "compose stop web"},
			{action: "service-restart", want: "compose restart web"},
			{action: "service-recreate", want: "compose up -d --no-deps --force-recreate web"},
			{action: "service-recreate", wait: true, want: "compose up -d --no-deps --force-recreate --wait web"},
		}
		for _, tc := range cases {
			payload, _ := json.Marshal(map[string]any{
				"action":  tc.action,
				"app_id":  "demo",
				"service": "web",
				"wait":    tc.wait,
			})
			raw, err := ctrl.Call(context.Background(), "gen-1", pluginCallComposeName, payload)
			if err != nil {
				t.Fatalf("%s failed: %v", tc.action, err)
			}
			var res ServiceActionResult
			if err := json.Unmarshal(raw, &res); err != nil {
				t.Fatalf("decode %s: %v", tc.action, err)
			}
			if !res.Accepted || !res.Supported || res.Service != "web" {
				t.Fatalf("unexpected result for %s: %+v", tc.action, res)
			}
		}

		if len(recorded) != len(cases) {
			t.Fatalf("recorded %d commands, want %d", len(recorded), len(cases))
		}
		for i, tc := range cases {
			if got := strings.Join(recorded[i], " "); got != tc.want {
				t.Fatalf("case %d args = %q, want %q", i, got, tc.want)
			}
		}
	})

	t.Run("rejects invalid service and undeclared service fail-closed", func(t *testing.T) {
		t.Parallel()
		ctrl := newCallController(t, t.TempDir(), CommandRunnerFunc(func(_ context.Context, _ string, _ string, args ...string) ([]byte, error) {
			t.Fatalf("runner must not be called for invalid service: %v", args)
			return nil, nil
		}), nil)
		for _, bad := range []string{"", "--all", "../etc", "web db"} {
			payload, _ := json.Marshal(map[string]any{
				"action":  "service-restart",
				"app_id":  "demo",
				"service": bad,
			})
			if _, err := ctrl.Call(context.Background(), "gen-1", pluginCallComposeName, payload); !errors.Is(err, ErrUnknownService) {
				t.Fatalf("service %q err=%v, want ErrUnknownService", bad, err)
			}
		}

		app := App{
			ID:      "demo",
			AgentID: "agent-1",
			Compose: "services:\n  web:\n    image: nginx:1.27\n  db:\n    image: postgres:16\n",
		}
		_, err := ctrl.ExecuteServiceAction(context.Background(), ServiceActionExecutorFunc(func(context.Context, App, string, string) (ServiceActionResult, error) {
			t.Fatal("executor must not run for undeclared service")
			return ServiceActionResult{}, nil
		}), app, "worker", ServiceActionRestart)
		if !errors.Is(err, ErrUnknownService) {
			t.Fatalf("undeclared service err=%v, want ErrUnknownService", err)
		}
	})

	t.Run("legacy proxy rejection degrades cleanly with supported=false", func(t *testing.T) {
		t.Parallel()
		ctrl := newCallController(t, t.TempDir(), CommandRunnerFunc(func(_ context.Context, _ string, _ string, _ ...string) ([]byte, error) {
			return []byte("Docker command is not allowed\n"), errors.New("exit status 1")
		}), nil)
		payload, _ := json.Marshal(map[string]any{
			"action":  "service-restart",
			"app_id":  "demo",
			"service": "web",
		})
		raw, err := ctrl.Call(context.Background(), "gen-1", pluginCallComposeName, payload)
		if err != nil {
			t.Fatalf("legacy fallback should not error: %v", err)
		}
		var res ServiceActionResult
		if err := json.Unmarshal(raw, &res); err != nil {
			t.Fatalf("decode: %v", err)
		}
		if res.Accepted || res.Supported || res.UnsupportedReason != "legacy_agent_proxy" {
			t.Fatalf("unexpected legacy response: %+v", res)
		}
	})

	t.Run("ExecuteServiceAction invalidates runtime and stats caches", func(t *testing.T) {
		t.Parallel()
		ctrl, err := NewController(ControllerConfig{})
		if err != nil {
			t.Fatalf("NewController: %v", err)
		}
		app := App{
			ID:      "demo",
			AgentID: "agent-1",
			Compose: "services:\n  web:\n    image: nginx:1.27\n",
		}
		ctrl.runtimeCache["demo"] = cachedAppRuntime{Observation: AppRuntimeObservation{
			Services: []ServiceRuntimeStatus{{Service: "web", State: RuntimeStateRunning}},
		}, ObservedAt: time.Now(), HasSuccess: true}
		var statsCalls atomic.Int32
		statsObs := NodeStatsObserverFunc(func(_ context.Context, agentID string, _ []App) (NodeStatsSnapshot, error) {
			statsCalls.Add(1)
			return NodeStatsSnapshot{AgentID: agentID, Supported: true, Available: true, Apps: map[string]AppStatsSnapshot{
				"demo": {AppID: "demo", Services: []ContainerResourceStat{{Service: "web", Available: true, CPUPercent: 1.5}}},
			}}, nil
		})
		if _, err := ctrl.ObserveNodeStatsCached(context.Background(), statsObs, "agent-1", []App{app}, false); err != nil {
			t.Fatalf("initial stats: %v", err)
		}
		if statsCalls.Load() != 1 {
			t.Fatalf("statsCalls=%d want 1", statsCalls.Load())
		}

		res, err := ctrl.ExecuteServiceAction(context.Background(), ServiceActionExecutorFunc(func(_ context.Context, target App, svc, act string) (ServiceActionResult, error) {
			return ServiceActionResult{Accepted: true, Supported: true, Action: act, Service: svc}, nil
		}), app, "web", ServiceActionRestart)
		if err != nil || !res.Accepted {
			t.Fatalf("ExecuteServiceAction: res=%+v err=%v", res, err)
		}
		ctrl.mu.Lock()
		_, stillCached := ctrl.runtimeCache["demo"]
		ctrl.mu.Unlock()
		if stillCached {
			t.Fatal("expected runtime cache for demo to be invalidated")
		}
		if _, err := ctrl.ObserveNodeStatsCached(context.Background(), statsObs, "agent-1", []App{app}, false); err != nil {
			t.Fatalf("post-invalidation stats: %v", err)
		}
		if statsCalls.Load() != 2 {
			t.Fatalf("expected stats cache invalidation to trigger fresh fetch, statsCalls=%d", statsCalls.Load())
		}
	})
}

func TestComposeLogsOptionsValidationAndLegacyFallback(t *testing.T) {
	t.Parallel()

	t.Run("passes tail, since, timestamps, and color flags accurately", func(t *testing.T) {
		t.Parallel()
		var gotArgs []string
		ctrl := newCallController(t, t.TempDir(), CommandRunnerFunc(func(_ context.Context, _ string, _ string, args ...string) ([]byte, error) {
			gotArgs = append([]string(nil), args...)
			return []byte("2026-12-17T10:00:00Z \x1b[32mready\x1b[0m\n"), nil
		}), nil)
		payload, _ := json.Marshal(map[string]any{
			"action":     "logs",
			"app_id":     "demo",
			"service":    "web",
			"tail":       100,
			"since":      "1h",
			"timestamps": true,
			"color":      true,
		})
		raw, err := ctrl.Call(context.Background(), "gen-1", pluginCallComposeName, payload)
		if err != nil {
			t.Fatalf("logs call failed: %v", err)
		}
		want := "compose logs --timestamps --tail 100 --since 1h web"
		if got := strings.Join(gotArgs, " "); got != want {
			t.Fatalf("args = %q, want %q", got, want)
		}
		var res LogReadResult
		if err := json.Unmarshal(raw, &res); err != nil {
			t.Fatalf("decode: %v", err)
		}
		if !res.OptionsSupported || res.LegacyFallback || res.Tail != 100 || res.Since != "1h" || !res.Timestamps || !res.Color {
			t.Fatalf("unexpected log result: %+v", res)
		}
		if !strings.Contains(res.Logs, "\x1b[32m") {
			t.Fatalf("expected ANSI color preserved when color=true: %q", res.Logs)
		}
	})

	t.Run("falls back to legacy logs --no-color when proxy disallows new flags", func(t *testing.T) {
		t.Parallel()
		var invocations [][]string
		ctrl := newCallController(t, t.TempDir(), CommandRunnerFunc(func(_ context.Context, _ string, _ string, args ...string) ([]byte, error) {
			invocations = append(invocations, append([]string(nil), args...))
			if len(invocations) == 1 {
				return []byte("Docker command is not allowed\n"), errors.New("exit status 1")
			}
			return []byte("web-1 | legacy log line\n"), nil
		}), nil)
		payload, _ := json.Marshal(map[string]any{
			"action":     "logs",
			"app_id":     "demo",
			"service":    "web",
			"tail":       500,
			"since":      "15m",
			"timestamps": true,
		})
		raw, err := ctrl.Call(context.Background(), "gen-1", pluginCallComposeName, payload)
		if err != nil {
			t.Fatalf("expected legacy fallback to succeed, err=%v", err)
		}
		if len(invocations) != 2 {
			t.Fatalf("expected 2 invocations (upgraded + fallback), got %d", len(invocations))
		}
		if got := strings.Join(invocations[1], " "); got != "compose logs --no-color web" {
			t.Fatalf("fallback args = %q", got)
		}
		var res LogReadResult
		if err := json.Unmarshal(raw, &res); err != nil {
			t.Fatalf("decode: %v", err)
		}
		if res.OptionsSupported || !res.LegacyFallback || !strings.Contains(res.Logs, "legacy log line") {
			t.Fatalf("unexpected fallback result: %+v", res)
		}
	})

	t.Run("rejects invalid tail and since injection attempts", func(t *testing.T) {
		t.Parallel()
		ctrl := newCallController(t, t.TempDir(), CommandRunnerFunc(func(_ context.Context, _ string, _ string, args ...string) ([]byte, error) {
			t.Fatalf("runner must not be called for invalid options: %v", args)
			return nil, nil
		}), nil)
		badPayloads := []map[string]any{
			{"action": "logs", "app_id": "demo", "tail": -10},
			{"action": "logs", "app_id": "demo", "tail": 5001},
			{"action": "logs", "app_id": "demo", "since": "--follow"},
			{"action": "logs", "app_id": "demo", "since": "1h; rm -rf /"},
			{"action": "logs", "app_id": "demo", "since": "12345h"},
		}
		for _, p := range badPayloads {
			raw, _ := json.Marshal(p)
			if _, err := ctrl.Call(context.Background(), "gen-1", pluginCallComposeName, raw); !errors.Is(err, ErrInvalidLogOptions) {
				t.Fatalf("payload %+v err=%v, want ErrInvalidLogOptions", p, err)
			}
		}
	})
}

func TestStatsBatchSingleRPCMappingCacheAndLegacyFallback(t *testing.T) {
	t.Parallel()

	t.Run("maps single stats snapshot across multi-app services without faking stopped 0%", func(t *testing.T) {
		t.Parallel()
		var statsCalls, psCalls atomic.Int32
		ctrl := newCallController(t, t.TempDir(), CommandRunnerFunc(func(_ context.Context, _ string, _ string, args ...string) ([]byte, error) {
			cmd := strings.Join(args, " ")
			switch cmd {
			case "stats --no-stream --no-trunc --format {{json .}}":
				statsCalls.Add(1)
				return []byte(
					`{"ID":"aaaaaaaaaaaaaaaaaaaa","Name":"demo-web-1","CPUPerc":"12.50%","MemUsage":"128MiB / 1GiB","MemPerc":"12.50%","NetIO":"1.5MB / 500kB","BlockIO":"2MiB / 512KiB","PIDs":"18"}` + "\n" +
						`{"ID":"bbbbbbbbbbbbbbbbbbbb","Name":"other-api-1","CPUPerc":"3.25%","MemUsage":"64MiB / 512MiB","MemPerc":"12.50%","NetIO":"10kB / 20kB","BlockIO":"0B / 0B","PIDs":"7"}` + "\n",
				), nil
			case "ps --all --format {{json .}}":
				psCalls.Add(1)
				return []byte(
					`{"ID":"aaaaaaaaaaaa","Names":"demo-web-1","State":"running","Status":"Up 10 minutes","Labels":"com.docker.compose.project=demo,com.docker.compose.service=web"}` + "\n" +
						`{"ID":"cccccccccccc","Names":"demo-db-1","State":"exited","Status":"Exited (0)","Labels":"com.docker.compose.project=demo,com.docker.compose.service=db"}` + "\n" +
						`{"ID":"bbbbbbbbbbbb","Names":"other-api-1","State":"running","Status":"Up 5 minutes","Labels":"com.docker.compose.project=other,com.docker.compose.service=api"}` + "\n",
				), nil
			default:
				t.Fatalf("unexpected docker command: %q", cmd)
				return nil, nil
			}
		}), nil)
		ctrl.agentDockerPSCacheTTL = 3 * time.Second
		ctrl.setAgentAuxCacheTTLs(5*time.Second, 10*time.Second, 10*time.Minute)

		payload, _ := json.Marshal(map[string]any{
			"action":   "stats-batch",
			"agent_id": "agent-1",
			"apps": []map[string]any{
				{"app_id": "demo", "services": []string{"web", "db"}},
				{"app_id": "other", "services": []string{"api"}},
			},
		})
		raw1, err := ctrl.Call(context.Background(), "gen-1", pluginCallComposeName, payload)
		if err != nil {
			t.Fatalf("stats-batch failed: %v", err)
		}
		raw2, err := ctrl.Call(context.Background(), "gen-1", pluginCallComposeName, payload)
		if err != nil {
			t.Fatalf("second stats-batch failed: %v", err)
		}
		if statsCalls.Load() != 1 || psCalls.Load() != 1 {
			t.Fatalf("expected Agent-side caching (1 stats, 1 ps), got stats=%d ps=%d", statsCalls.Load(), psCalls.Load())
		}
		var snap NodeStatsSnapshot
		if err := json.Unmarshal(raw1, &snap); err != nil {
			t.Fatalf("decode: %v", err)
		}
		if !snap.Supported || !snap.Available {
			t.Fatalf("unexpected snapshot header: %+v", snap)
		}
		demoStats := snap.Apps["demo"]
		if len(demoStats.Services) != 2 {
			t.Fatalf("demo services = %+v", demoStats.Services)
		}
		web := demoStats.Services[0]
		if !web.Available || web.CPUPercent != 12.5 || web.MemUsageBytes != 128*1024*1024 || web.MemLimitBytes != 1024*1024*1024 || web.PIDs != 18 {
			t.Fatalf("unexpected web stat: %+v", web)
		}
		db := demoStats.Services[1]
		if db.Available || db.CPUPercent != 0 {
			t.Fatalf("stopped db container must have Available=false, got %+v", db)
		}
		_ = raw2
	})

	t.Run("legacy proxy rejection returns supported=false", func(t *testing.T) {
		t.Parallel()
		ctrl := newCallController(t, t.TempDir(), CommandRunnerFunc(func(_ context.Context, _ string, _ string, _ ...string) ([]byte, error) {
			return []byte("Docker command is not allowed\n"), errors.New("exit status 1")
		}), nil)
		payload, _ := json.Marshal(map[string]any{
			"action":   "stats-batch",
			"agent_id": "agent-1",
			"apps":     []map[string]any{{"app_id": "demo", "services": []string{"web"}}},
		})
		raw, err := ctrl.Call(context.Background(), "gen-1", pluginCallComposeName, payload)
		if err != nil {
			t.Fatalf("legacy stats-batch should not error: %v", err)
		}
		var snap NodeStatsSnapshot
		if err := json.Unmarshal(raw, &snap); err != nil {
			t.Fatalf("decode: %v", err)
		}
		if snap.Supported || snap.Available || snap.UnsupportedReason != "legacy_agent_proxy" {
			t.Fatalf("unexpected legacy stats snapshot: %+v", snap)
		}
	})

	t.Run("tolerates non-JSON Docker CLI warning lines and matches AppLabel containers", func(t *testing.T) {
		t.Parallel()
		ctrl := newCallController(t, t.TempDir(), CommandRunnerFunc(func(_ context.Context, _ string, _ string, args ...string) ([]byte, error) {
			cmd := strings.Join(args, " ")
			if cmd == "stats --no-stream --no-trunc --format {{json .}}" {
				return []byte("WARNING: bridge-nf-call-iptables is disabled\n" +
					`{"ID":"fedcba9876543210","Name":"custom-web","CPUPerc":"3.25%","MemUsage":"64MiB / 512MiB","MemPerc":"12.50%","NetIO":"1kB / 2kB","BlockIO":"0B / 0B","PIDs":"4"}` + "\n"), nil
			}
			if cmd == "ps --all --format {{json .}}" {
				return []byte(`{"ID":"fedcba987654","Names":"/custom-web","State":"running","Status":"Up 5m","Labels":"` + AppLabel + `=labeled-app,com.docker.compose.service=web"}` + "\n"), nil
			}
			return nil, errors.New("unexpected command")
		}), nil)
		payload, _ := json.Marshal(map[string]any{
			"action":   "stats-batch",
			"agent_id": "agent-1",
			"apps":     []map[string]any{{"app_id": "labeled-app", "services": []string{"web"}}},
		})
		raw, err := ctrl.Call(context.Background(), "gen-1", pluginCallComposeName, payload)
		if err != nil {
			t.Fatalf("stats-batch with warnings failed: %v", err)
		}
		var snap NodeStatsSnapshot
		if err := json.Unmarshal(raw, &snap); err != nil {
			t.Fatalf("decode: %v", err)
		}
		if !snap.Available || len(snap.Apps["labeled-app"].Services) != 1 || !snap.Apps["labeled-app"].Services[0].Available {
			t.Fatalf("expected AppLabel container stats to match despite warning line: %+v", snap)
		}
		if snap.Apps["labeled-app"].Services[0].CPUPercent != 3.25 {
			t.Fatalf("cpu = %v want 3.25", snap.Apps["labeled-app"].Services[0].CPUPercent)
		}
	})
}

func TestScrubbedContainerInspectDefenseInDepthAndLegacyFallback(t *testing.T) {
	t.Parallel()

	t.Run("resolves app service container and double-scrubs any leaked secret values", func(t *testing.T) {
		t.Parallel()
		var inspectArgs []string
		ctrl := newCallController(t, t.TempDir(), CommandRunnerFunc(func(_ context.Context, _ string, _ string, args ...string) ([]byte, error) {
			cmd := strings.Join(args, " ")
			if cmd == "ps --all --format {{json .}}" {
				return []byte(`{"ID":"0123456789abcdef","Names":"demo-web-1","State":"running","Status":"Up 1m","Labels":"com.docker.compose.project=demo,com.docker.compose.service=web"}` + "\n"), nil
			}
			if len(args) >= 2 && args[0] == "container" && args[1] == "inspect-safe" {
				inspectArgs = append([]string(nil), args...)
				return json.Marshal([]ScrubbedContainerInspect{{
					ID:           "0123456789abcdef0123456789abcdef",
					Name:         "/demo-web-1",
					Image:        "nginx:1.27",
					State:        "running",
					Health:       "healthy",
					RestartCount: 2,
					OOMKilled:    false,
					EnvKeys:      []string{"DB_PASSWORD=secret123", "APP_ENV=prod", "DB_PASSWORD"},
					HealthLog: []ScrubbedHealthLogEntry{{
						ExitCode: 0,
						Output:   "ok password=topsecretvalue",
					}},
					Networks: []ScrubbedContainerNetwork{{Name: "demo_default", IPAddress: "172.18.0.2"}},
					Mounts:   []ScrubbedContainerMount{{Type: "volume", Name: "demo_data", Destination: "/data", RW: true}},
				}})
			}
			t.Fatalf("unexpected command: %q", cmd)
			return nil, nil
		}), nil)

		payload, _ := json.Marshal(map[string]any{
			"action":   "container-inspect",
			"agent_id": "agent-1",
			"app_id":   "demo",
			"service":  "web",
		})
		raw, err := ctrl.Call(context.Background(), "gen-1", pluginCallComposeName, payload)
		if err != nil {
			t.Fatalf("container-inspect failed: %v", err)
		}
		if got := strings.Join(inspectArgs, " "); got != "container inspect-safe 0123456789abcdef" {
			t.Fatalf("inspectArgs = %q", got)
		}
		if strings.Contains(string(raw), "secret123") || strings.Contains(string(raw), "topsecretvalue") {
			t.Fatalf("secret leaked in inspect output: %s", string(raw))
		}
		var res ContainerInspectResult
		if err := json.Unmarshal(raw, &res); err != nil {
			t.Fatalf("decode: %v", err)
		}
		if !res.Supported || len(res.Containers) != 1 {
			t.Fatalf("unexpected inspect result: %+v", res)
		}
		got := res.Containers[0]
		if got.Name != "demo-web-1" || len(got.EnvKeys) != 2 || got.EnvKeys[0] != "APP_ENV" || got.EnvKeys[1] != "DB_PASSWORD" {
			t.Fatalf("unexpected scrubbed container: %+v", got)
		}
	})

	t.Run("legacy proxy rejection returns supported=false", func(t *testing.T) {
		t.Parallel()
		ctrl := newCallController(t, t.TempDir(), CommandRunnerFunc(func(_ context.Context, _ string, _ string, args ...string) ([]byte, error) {
			if args[0] == "container" && args[1] == "inspect-safe" {
				return []byte("Docker command is not allowed\n"), errors.New("exit status 1")
			}
			return nil, errors.New("unexpected")
		}), nil)
		payload, _ := json.Marshal(map[string]any{
			"action":        "container-inspect",
			"agent_id":      "agent-1",
			"container_ids": []string{"0123456789abcdef"},
		})
		raw, err := ctrl.Call(context.Background(), "gen-1", pluginCallComposeName, payload)
		if err != nil {
			t.Fatalf("unexpected err: %v", err)
		}
		var res ContainerInspectResult
		if err := json.Unmarshal(raw, &res); err != nil {
			t.Fatalf("decode: %v", err)
		}
		if res.Supported || res.UnsupportedReason != "legacy_agent_proxy" {
			t.Fatalf("unexpected legacy inspect result: %+v", res)
		}
	})
}

func TestNodeResourcesSnapshotAndSafeImageRemove(t *testing.T) {
	t.Parallel()

	t.Run("single-RPC resources-snapshot aggregates df, images, volumes, networks with in-use correlation", func(t *testing.T) {
		t.Parallel()
		var dfCalls atomic.Int32
		ctrl := newCallController(t, t.TempDir(), CommandRunnerFunc(func(_ context.Context, _ string, _ string, args ...string) ([]byte, error) {
			switch strings.Join(args, " ") {
			case "system df":
				dfCalls.Add(1)
				return []byte("TYPE            TOTAL     ACTIVE    SIZE      RECLAIMABLE\nImages          2         1         500MB     200MB (40%)\nContainers      1         1         12MB      0B (0%)\nLocal Volumes   1         1         100MB     0B (0%)\nBuild Cache     3         0         3.5GB     3.5GB\n"), nil
			case "image ls --format {{json .}}":
				return []byte(
					`{"ID":"sha256:111111111111","Repository":"nginx","Tag":"1.27","Size":"180MB","CreatedSince":"2 weeks ago"}` + "\n" +
						`{"ID":"sha256:222222222222","Repository":"redis","Tag":"7.2","Size":"120MB","CreatedSince":"1 month ago"}` + "\n",
				), nil
			case "volume ls --format {{json .}}":
				return []byte(`{"Name":"demo_pgdata","Driver":"local","Scope":"local","Labels":"com.docker.compose.project=demo"}` + "\n"), nil
			case "network ls --format {{json .}}":
				return []byte(`{"ID":"net123","Name":"demo_default","Driver":"bridge","Scope":"local","Internal":"false","IPv6":"false","Labels":"com.docker.compose.project=demo"}` + "\n"), nil
			case "ps --all --format {{json .}}":
				return []byte(`{"ID":"c1","Names":"demo-web-1","Image":"nginx:1.27","State":"running","Mounts":"demo_pgdata","Labels":"com.docker.compose.project=demo,com.docker.compose.service=web"}` + "\n"), nil
			default:
				t.Fatalf("unexpected docker command: %v", args)
				return nil, nil
			}
		}), nil)
		ctrl.setAgentAuxCacheTTLs(5*time.Second, 10*time.Second, 10*time.Minute)

		payload, _ := json.Marshal(map[string]any{"action": "resources-snapshot", "agent_id": "agent-1"})
		raw, err := ctrl.Call(context.Background(), "gen-1", pluginCallImageName, payload)
		if err != nil {
			t.Fatalf("resources-snapshot failed: %v", err)
		}
		// Second snapshot hits 10s Agent df cache.
		if _, err := ctrl.Call(context.Background(), "gen-1", pluginCallImageName, payload); err != nil {
			t.Fatalf("second resources-snapshot failed: %v", err)
		}
		if dfCalls.Load() != 1 {
			t.Fatalf("expected cached system df (1 call), got %d", dfCalls.Load())
		}

		var snap NodeResourcesSnapshot
		if err := json.Unmarshal(raw, &snap); err != nil {
			t.Fatalf("decode: %v", err)
		}
		if !snap.Supported || !snap.DetailsSupported || snap.DiskUsage == nil || snap.DiskUsage.Images == nil {
			t.Fatalf("unexpected snapshot: %+v", snap)
		}
		if len(snap.Images) != 2 || len(snap.Volumes) != 1 || len(snap.Networks) != 1 {
			t.Fatalf("unexpected counts images=%d volumes=%d networks=%d", len(snap.Images), len(snap.Volumes), len(snap.Networks))
		}
		// Unused image (redis:7.2) sorted first, in-use image (nginx:1.27) flagged InUse=true.
		if snap.Images[0].Ref != "redis:7.2" || snap.Images[0].InUse {
			t.Fatalf("expected unused redis:7.2 first, got %+v", snap.Images[0])
		}
		if snap.Images[1].Ref != "nginx:1.27" || !snap.Images[1].InUse {
			t.Fatalf("expected in-use nginx:1.27 second, got %+v", snap.Images[1])
		}
		if !snap.Volumes[0].InUse || snap.Volumes[0].ManagedApp != "demo" {
			t.Fatalf("unexpected volume item: %+v", snap.Volumes[0])
		}
		if snap.Networks[0].ManagedApp != "demo" {
			t.Fatalf("unexpected network item: %+v", snap.Networks[0])
		}
	})

	t.Run("legacy proxy degrades details while preserving system df", func(t *testing.T) {
		t.Parallel()
		ctrl := newCallController(t, t.TempDir(), CommandRunnerFunc(func(_ context.Context, _ string, _ string, args ...string) ([]byte, error) {
			if strings.Join(args, " ") == "system df" {
				return []byte("TYPE            TOTAL     ACTIVE    SIZE      RECLAIMABLE\nImages          1         1         100MB     0B (0%)\n"), nil
			}
			return []byte("Docker command is not allowed\n"), errors.New("exit status 1")
		}), nil)
		payload, _ := json.Marshal(map[string]any{"action": "resources-snapshot", "agent_id": "agent-1"})
		raw, err := ctrl.Call(context.Background(), "gen-1", pluginCallImageName, payload)
		if err != nil {
			t.Fatalf("legacy resources-snapshot failed: %v", err)
		}
		var snap NodeResourcesSnapshot
		if err := json.Unmarshal(raw, &snap); err != nil {
			t.Fatalf("decode: %v", err)
		}
		if !snap.Supported || snap.DetailsSupported || snap.UnsupportedReason != "legacy_agent_proxy" {
			t.Fatalf("unexpected degraded snapshot: %+v", snap)
		}
		if snap.DiskUsage == nil || snap.DiskUsage.Images == nil {
			t.Fatalf("expected system df DiskUsage preserved on legacy proxy: %+v", snap)
		}
	})

	t.Run("does not swallow ls failure or timeout when cached system df succeeds", func(t *testing.T) {
		t.Parallel()
		var (
			failImageLS atomic.Bool
			timeoutLS   atomic.Bool
			dfCalls     atomic.Int32
		)
		ctrl := newCallController(t, t.TempDir(), CommandRunnerFunc(func(cmdCtx context.Context, _ string, _ string, args ...string) ([]byte, error) {
			switch strings.Join(args, " ") {
			case "system df":
				dfCalls.Add(1)
				return []byte("TYPE            TOTAL     ACTIVE    SIZE      RECLAIMABLE\nImages          1         1         100MB     0B (0%)\n"), nil
			case "image ls --format {{json .}}":
				if timeoutLS.Load() {
					<-cmdCtx.Done()
					return nil, cmdCtx.Err()
				}
				if failImageLS.Load() {
					return []byte("Cannot connect to the Docker daemon\n"), errors.New("exit status 1")
				}
				return []byte(`{"ID":"sha256:111111111111","Repository":"nginx","Tag":"1.27","Size":"180MB"}` + "\n"), nil
			case "volume ls --format {{json .}}":
				return []byte(`{"Name":"demo_data","Driver":"local","Scope":"local"}` + "\n"), nil
			case "network ls --format {{json .}}":
				return []byte(`{"ID":"net123","Name":"bridge","Driver":"bridge","Scope":"local"}` + "\n"), nil
			case "ps --all --format {{json .}}":
				return []byte(`{"ID":"c1","Names":"demo-web-1","Image":"nginx:1.27","State":"running","Mounts":"demo_data"}` + "\n"), nil
			default:
				t.Fatalf("unexpected docker command: %v", args)
				return nil, nil
			}
		}), nil)
		ctrl.setAgentAuxCacheTTLs(5*time.Second, 10*time.Second, 10*time.Minute)

		payload, _ := json.Marshal(map[string]any{"action": "resources-snapshot", "agent_id": "agent-1"})
		// Prime the 10s system df cache.
		if _, err := ctrl.Call(context.Background(), "gen-1", pluginCallImageName, payload); err != nil {
			t.Fatalf("priming resources-snapshot failed: %v", err)
		}
		if dfCalls.Load() != 1 {
			t.Fatalf("dfCalls=%d want 1", dfCalls.Load())
		}

		// With cached system df succeeding, a failed image ls must return an error.
		failImageLS.Store(true)
		if _, err := ctrl.Call(context.Background(), "gen-1", pluginCallImageName, payload); err == nil {
			t.Fatal("expected error when image ls fails despite cached system df")
		}
		if dfCalls.Load() != 1 {
			t.Fatalf("expected system df to stay served from cache, dfCalls=%d", dfCalls.Load())
		}

		// With cached system df succeeding, a timed-out ls must return context.DeadlineExceeded.
		failImageLS.Store(false)
		timeoutLS.Store(true)
		timeoutCtx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
		defer cancel()
		if _, err := ctrl.Call(timeoutCtx, "gen-1", pluginCallImageName, payload); !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("expected context.DeadlineExceeded when ls times out, got %v", err)
		}
	})

	t.Run("returns error when docker ps fails so images and volumes are not falsely unused", func(t *testing.T) {
		t.Parallel()
		ctrl := newCallController(t, t.TempDir(), CommandRunnerFunc(func(_ context.Context, _ string, _ string, args ...string) ([]byte, error) {
			switch strings.Join(args, " ") {
			case "system df":
				return []byte("TYPE            TOTAL     ACTIVE    SIZE      RECLAIMABLE\nImages          1         1         100MB     0B (0%)\n"), nil
			case "image ls --format {{json .}}":
				return []byte(`{"ID":"sha256:111111111111","Repository":"nginx","Tag":"1.27","Size":"180MB"}` + "\n"), nil
			case "volume ls --format {{json .}}":
				return []byte(`{"Name":"demo_data","Driver":"local","Scope":"local"}` + "\n"), nil
			case "network ls --format {{json .}}":
				return []byte(`{"ID":"net123","Name":"bridge","Driver":"bridge","Scope":"local"}` + "\n"), nil
			case "ps --all --format {{json .}}":
				return []byte("Cannot connect to the Docker daemon\n"), errors.New("exit status 1")
			default:
				t.Fatalf("unexpected docker command: %v", args)
				return nil, nil
			}
		}), nil)
		payload, _ := json.Marshal(map[string]any{"action": "resources-snapshot", "agent_id": "agent-1"})
		if _, err := ctrl.Call(context.Background(), "gen-1", pluginCallImageName, payload); err == nil {
			t.Fatal("expected resources-snapshot to fail when docker ps fails")
		}
	})

	t.Run("invalidates agentSystemDFCache on non-legacy ls or ps failure so subsequent canary probes Docker live", func(t *testing.T) {
		t.Parallel()
		for _, failTarget := range []string{"image_ls", "ps"} {
			t.Run(failTarget, func(t *testing.T) {
				t.Parallel()
				var (
					daemonDown atomic.Bool
					failLS     atomic.Bool
					failPS     atomic.Bool
					dfCalls    atomic.Int32
				)
				ctrl := newCallController(t, t.TempDir(), CommandRunnerFunc(func(_ context.Context, _ string, _ string, args ...string) ([]byte, error) {
					switch strings.Join(args, " ") {
					case "system df":
						dfCalls.Add(1)
						if daemonDown.Load() {
							return []byte("Cannot connect to the Docker daemon at unix:///var/run/docker.sock\n"), errors.New("exit status 1")
						}
						return []byte("TYPE            TOTAL     ACTIVE    SIZE      RECLAIMABLE\nImages          1         1         100MB     0B (0%)\n"), nil
					case "image ls --format {{json .}}":
						if failLS.Load() {
							return []byte("Cannot connect to the Docker daemon\n"), errors.New("exit status 1")
						}
						return []byte(`{"ID":"sha256:111111111111","Repository":"nginx","Tag":"1.27","Size":"180MB"}` + "\n"), nil
					case "volume ls --format {{json .}}":
						return []byte(`{"Name":"demo_data","Driver":"local","Scope":"local"}` + "\n"), nil
					case "network ls --format {{json .}}":
						return []byte(`{"ID":"net123","Name":"bridge","Driver":"bridge","Scope":"local"}` + "\n"), nil
					case "ps --all --format {{json .}}":
						if failPS.Load() {
							return []byte("Cannot connect to the Docker daemon\n"), errors.New("exit status 1")
						}
						return []byte(`{"ID":"c1","Names":"demo-web-1","Image":"nginx:1.27","State":"running","Mounts":"demo_data"}` + "\n"), nil
					default:
						t.Fatalf("unexpected docker command: %v", args)
						return nil, nil
					}
				}), nil)
				ctrl.setAgentAuxCacheTTLs(5*time.Second, 10*time.Second, 10*time.Minute)

				snapshotPayload, _ := json.Marshal(map[string]any{"action": "resources-snapshot", "agent_id": "agent-1"})
				previewPayload, _ := json.Marshal(map[string]any{"action": "preview", "agent_id": "agent-1", "confirm": false})

				// Prime the 10s agentSystemDFCache.
				if _, err := ctrl.Call(context.Background(), "gen-1", pluginCallImageName, snapshotPayload); err != nil {
					t.Fatalf("priming resources-snapshot failed: %v", err)
				}
				if dfCalls.Load() != 1 {
					t.Fatalf("dfCalls=%d want 1", dfCalls.Load())
				}

				// Docker daemon goes down while system df is still cached for 10s;
				// resources-snapshot fails on ls/ps and must invalidate agentSystemDFCache.
				daemonDown.Store(true)
				if failTarget == "image_ls" {
					failLS.Store(true)
				} else {
					failPS.Store(true)
				}
				if _, err := ctrl.Call(context.Background(), "gen-1", pluginCallImageName, snapshotPayload); err == nil {
					t.Fatalf("expected resources-snapshot error when %s fails", failTarget)
				}
				if dfCalls.Load() != 1 {
					t.Fatalf("expected cached system df during failing resources-snapshot, dfCalls=%d", dfCalls.Load())
				}

				// Subsequent PreviewDiskCleanup canary must NOT receive the stale cached df;
				// it must probe docker system df live and report status=failed.
				rawPreview, err := ctrl.Call(context.Background(), "gen-1", pluginCallImageName, previewPayload)
				if err != nil {
					t.Fatalf("preview canary returned RPC err=%v", err)
				}
				if dfCalls.Load() != 2 {
					t.Fatalf("expected preview canary to probe docker system df live after invalidation, dfCalls=%d want 2", dfCalls.Load())
				}
				var report DiskCleanupReport
				if err := json.Unmarshal(rawPreview, &report); err != nil {
					t.Fatalf("decode preview report: %v", err)
				}
				if report.Status != diskCleanupStatusFailed || report.FailureKind != diskCleanupFailureDockerUnavailable {
					t.Fatalf("expected failed docker-unavailable preview report, got %+v", report)
				}
			})
		}
	})

	t.Run("safe remove-image blocks in-use image and never passes -f", func(t *testing.T) {
		t.Parallel()
		var rmArgs []string
		ctrl := newCallController(t, t.TempDir(), CommandRunnerFunc(func(_ context.Context, _ string, _ string, args ...string) ([]byte, error) {
			if strings.Join(args, " ") == "ps --all --format {{json .}}" {
				return []byte(`{"ID":"c1","Names":"demo-web-1","Image":"nginx:1.27","State":"running"}` + "\n"), nil
			}
			if len(args) >= 2 && args[0] == "image" && args[1] == "rm" {
				for _, a := range args {
					if a == "-f" || a == "--force" {
						t.Fatalf("force flag must never be passed: %v", args)
					}
				}
				rmArgs = append([]string(nil), args...)
				return []byte("Untagged: redis:7.2\nDeleted: sha256:222222222222\n"), nil
			}
			return nil, errors.New("unexpected")
		}), nil)

		// In-use image must be blocked before calling docker image rm.
		inUsePayload, _ := json.Marshal(map[string]any{"action": "remove-image", "agent_id": "agent-1", "image": "nginx:1.27"})
		rawInUse, err := ctrl.Call(context.Background(), "gen-1", pluginCallImageName, inUsePayload)
		if err != nil {
			t.Fatalf("in-use remove-image err=%v", err)
		}
		var inUseRes NodeImageRemoveResult
		if err := json.Unmarshal(rawInUse, &inUseRes); err != nil {
			t.Fatalf("decode: %v", err)
		}
		if inUseRes.Accepted || !inUseRes.InUse || len(rmArgs) > 0 {
			t.Fatalf("expected in-use image blocked, res=%+v rmArgs=%v", inUseRes, rmArgs)
		}

		// Flag injection rejected.
		badPayload, _ := json.Marshal(map[string]any{"action": "remove-image", "agent_id": "agent-1", "image": "-f"})
		if _, err := ctrl.Call(context.Background(), "gen-1", pluginCallImageName, badPayload); err == nil {
			t.Fatal("expected flag injection to fail")
		}

		// Unused image removed cleanly without -f.
		unusedPayload, _ := json.Marshal(map[string]any{"action": "remove-image", "agent_id": "agent-1", "image": "redis:7.2"})
		rawUnused, err := ctrl.Call(context.Background(), "gen-1", pluginCallImageName, unusedPayload)
		if err != nil {
			t.Fatalf("unused remove-image err=%v", err)
		}
		var unusedRes NodeImageRemoveResult
		if err := json.Unmarshal(rawUnused, &unusedRes); err != nil {
			t.Fatalf("decode: %v", err)
		}
		if !unusedRes.Accepted || !unusedRes.Supported || strings.Join(rmArgs, " ") != "image rm redis:7.2" {
			t.Fatalf("unexpected remove result=%+v args=%v", unusedRes, rmArgs)
		}
	})
}
