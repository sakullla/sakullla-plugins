package dockerapp

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
)

func TestUnmanagedContainerDiscoveryGroupsAndExcludesManaged(t *testing.T) {
	t.Parallel()

	// Create a real external directory with a secret file to prove discovery NEVER reads it.
	externalDir := t.TempDir()
	labels, err := json.Marshal("com.docker.compose.project=extstack,com.docker.compose.service=app,com.docker.compose.project.working_dir=" + externalDir)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(externalDir, ".env"), []byte("EXT_SECRET=must_never_be_read\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(externalDir, "compose.yaml"), []byte("services:\n  secret:\n    image: alpine\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	ctrl := newCallController(t, t.TempDir(), CommandRunnerFunc(func(_ context.Context, _ string, _ string, args ...string) ([]byte, error) {
		if strings.Join(args, " ") != "ps --all --format {{json .}}" {
			t.Fatalf("unexpected docker command: %v", args)
		}
		return []byte(
			`{"ID":"111111111111aaaa","Names":"managed-app-web-1","Image":"nginx:1.27","State":"running","Status":"Up 1h","Ports":"0.0.0.0:8080->80/tcp","Labels":"com.docker.compose.project=managed-app,com.docker.compose.service=web"}` + "\n" +
				`{"ID":"222222222222bbbb","Names":"extstack-app-1","Image":"ghcr.io/example/app:1.2","State":"running","Status":"Up 2h (healthy)","Ports":"0.0.0.0:9000->8080/tcp, [::]:9000->8080/tcp","Networks":"ext_net","Mounts":"ext_data","Labels":` + string(labels) + `}` + "\n" +
				`{"ID":"333333333333cccc","Names":"extstack-db-1","Image":"postgres:16","State":"running","Status":"Up 2h","Ports":"5432/tcp","Networks":"ext_net","Mounts":"ext_pg","Labels":"com.docker.compose.project=extstack,com.docker.compose.service=db"}` + "\n" +
				`{"ID":"444444444444dddd","Names":"standalone-redis","Image":"redis:7","State":"exited","Status":"Exited (0) 3m ago","Ports":"127.0.0.1:6379->6379/tcp","Networks":"bridge"}` + "\n",
		), nil
	}), nil)

	payload, _ := json.Marshal(map[string]any{
		"action":          "unmanaged-discover",
		"agent_id":        "agent-1",
		"managed_app_ids": []string{"managed-app"},
	})
	raw, err := ctrl.Call(context.Background(), "gen-1", pluginCallComposeName, payload)
	if err != nil {
		t.Fatalf("unmanaged-discover failed: %v", err)
	}
	if strings.Contains(string(raw), "must_never_be_read") {
		t.Fatalf("discovery read external host file: %s", string(raw))
	}
	var res UnmanagedDiscoveryResult
	if err := json.Unmarshal(raw, &res); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if !res.Supported || len(res.Groups) != 2 {
		t.Fatalf("expected 2 unmanaged groups (1 compose + 1 standalone), got %+v", res)
	}
	composeGroup := res.Groups[0]
	if composeGroup.Kind != UnmanagedGroupKindCompose || composeGroup.Name != "extstack" || composeGroup.TotalCount != 2 || composeGroup.RunningCount != 2 {
		t.Fatalf("unexpected compose group: %+v", composeGroup)
	}
	if !slices.Equal(composeGroup.PublishedPorts, []uint16{9000}) {
		t.Fatalf("unexpected compose ports: %v", composeGroup.PublishedPorts)
	}
	standalone := res.Groups[1]
	if standalone.Kind != UnmanagedGroupKindStandalone || standalone.Name != "standalone-redis" || standalone.RunningCount != 0 {
		t.Fatalf("unexpected standalone group: %+v", standalone)
	}
	// OccupiedPorts only includes running unmanaged containers (9000, not exited 6379).
	if !slices.Equal(res.OccupiedPorts, []uint16{9000}) {
		t.Fatalf("unexpected occupied ports: %v", res.OccupiedPorts)
	}
}

func TestBuildUnmanagedComposeDraftIsSecretFreeAndValid(t *testing.T) {
	t.Parallel()

	containers := []ScrubbedContainerInspect{
		{
			ID:            "aaaaaaaaaaaaaaaa1111111111111111",
			Name:          "/myblog-web-1",
			Image:         "ghost:5",
			State:         "running",
			RestartPolicy: "unless-stopped",
			EnvKeys:       []string{"PATH", "HOME", "DB_PASSWORD=super_secret_should_strip", "API_TOKEN", "TZ"},
			Ports: []ScrubbedContainerPort{
				{ContainerPort: "2368", Protocol: "tcp", HostIP: "0.0.0.0", HostPort: "8080"},
			},
			Mounts: []ScrubbedContainerMount{
				{Type: "volume", Name: "ghost_content", Destination: "/var/lib/ghost/content", RW: true},
				{Type: "bind", Source: "/srv/custom/config.json", Destination: "/etc/ghost/config.json", RW: false},
			},
			Networks: []ScrubbedContainerNetwork{
				{Name: "bridge"},
				{Name: "proxy_net"},
			},
			Labels: map[string]string{
				"com.docker.compose.project": "myblog",
				"com.docker.compose.service": "web",
			},
		},
	}

	managedApps := []App{
		{ID: "existing", AgentID: "agent-1", Compose: "services:\n  app:\n    image: nginx:1.27\n    ports:\n      - \"8080:80\"\n"},
	}

	draft, err := BuildUnmanagedComposeDraft(containers, "myblog", managedApps, nil)
	if err != nil {
		t.Fatalf("BuildUnmanagedComposeDraft failed: %v", err)
	}
	if !draft.Supported || draft.SuggestedAppID != "myblog" {
		t.Fatalf("unexpected draft metadata: %+v", draft)
	}
	// Secret values must NEVER appear anywhere in the draft.
	if strings.Contains(draft.Compose, "super_secret_should_strip") || strings.Contains(draft.Env, "super_secret_should_strip") {
		t.Fatalf("secret leaked into draft:\ncompose:\n%s\nenv:\n%s", draft.Compose, draft.Env)
	}
	// Generated compose.yaml must pass ParseComposeDocument!
	plan, app, err := ParseComposeDocument(draft.Compose, draft.SuggestedAppID, "gen-1", "")
	if err != nil {
		t.Fatalf("generated compose failed ParseComposeDocument: %v\n%s", err, draft.Compose)
	}
	if len(app.ServiceImages) != 1 || app.ServiceImages[0].Name != "web" || app.ServiceImages[0].Image != "ghost:5" {
		t.Fatalf("unexpected parsed app services: %+v", app.ServiceImages)
	}
	// Bind mount must trigger risk plan detection.
	preview, err := PreviewCompose(plan)
	if err != nil {
		t.Fatalf("PreviewCompose: %v", err)
	}
	hasHostMount := false
	for _, item := range preview.Items {
		if item.Kind == RiskHostMount {
			hasHostMount = true
			break
		}
	}
	if !hasHostMount {
		t.Fatalf("expected bind mount in generated draft to trigger RiskHostMount preview, got %+v", preview.Items)
	}
	// Env template must have placeholder keys with EMPTY values and exclude boilerplate PATH/HOME.
	if !slices.Equal(draft.EnvKeys, []string{"API_TOKEN", "DB_PASSWORD", "TZ"}) {
		t.Fatalf("unexpected env keys: %v", draft.EnvKeys)
	}
	if !slices.Equal(draft.SensitiveEnvKeys, []string{"API_TOKEN", "DB_PASSWORD"}) {
		t.Fatalf("unexpected sensitive env keys: %v", draft.SensitiveEnvKeys)
	}
	for _, line := range strings.Split(draft.Env, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if !strings.HasSuffix(line, "=") {
			t.Fatalf("env placeholder must have empty value, got %q", line)
		}
	}
	// Port 8080 conflict must be detected.
	if !slices.Equal(draft.PortConflicts, []uint16{8080}) {
		t.Fatalf("expected port conflict 8080, got %v", draft.PortConflicts)
	}
}

func TestSanitizeComposeServiceNameNormalizesUnderscores(t *testing.T) {
	t.Parallel()

	cases := []struct {
		raw      string
		fallback int
		want     string
	}{
		{raw: "postgres_db", fallback: 1, want: "postgres-db"},
		{raw: "Web_API.v2", fallback: 2, want: "web-api-v2"},
		{raw: "__worker__queue__", fallback: 3, want: "worker-queue"},
		{raw: "___", fallback: 1, want: "service-1"},
	}
	for _, tc := range cases {
		if got := sanitizeComposeServiceName(tc.raw, tc.fallback); got != tc.want {
			t.Fatalf("sanitizeComposeServiceName(%q, %d) = %q, want %q", tc.raw, tc.fallback, got, tc.want)
		}
	}

	draft, err := BuildUnmanagedComposeDraft([]ScrubbedContainerInspect{{
		ID:     "bbbbbbbbbbbb22222222222222222222",
		Name:   "/app-postgres_db-1",
		Image:  "postgres:16",
		State:  "exited",
		Labels: map[string]string{"com.docker.compose.project": "app", "com.docker.compose.service": "postgres_db"},
	}}, "app", nil, nil)
	if err != nil {
		t.Fatalf("BuildUnmanagedComposeDraft: %v", err)
	}
	_, app, err := ParseComposeDocument(draft.Compose, draft.SuggestedAppID, "gen-1", "")
	if err != nil {
		t.Fatalf("ParseComposeDocument: %v\n%s", err, draft.Compose)
	}
	if len(app.ServiceImages) != 1 || app.ServiceImages[0].Name != "postgres-db" {
		t.Fatalf("expected normalized service name postgres-db, got %+v", app.ServiceImages)
	}
}

func TestUnmanagedDraftPortConflictAgentScopingAndStoppedSiblings(t *testing.T) {
	t.Parallel()

	ctrl, err := NewController(ControllerConfig{})
	if err != nil {
		t.Fatalf("NewController: %v", err)
	}
	inspector := &stubContainerInspector{
		byID: func(_ context.Context, _ string, _ []string) (ContainerInspectResult, error) {
			return ContainerInspectResult{
				Supported: true,
				Containers: []ScrubbedContainerInspect{{
					ID:    "cccccccccccc33333333333333333333",
					Name:  "/import-web",
					Image: "nginx:1.27",
					State: "exited",
					Ports: []ScrubbedContainerPort{
						{ContainerPort: "80", Protocol: "tcp", HostPort: "8080"},
						{ContainerPort: "81", Protocol: "tcp", HostPort: "8081"},
						{ContainerPort: "82", Protocol: "tcp", HostPort: "9090"},
						{ContainerPort: "83", Protocol: "tcp", HostPort: "9091"},
					},
				}},
			}, nil
		},
	}

	managedApps := []App{
		// Different agent: port 8080 must NOT conflict on agent-1.
		{ID: "remote-app", AgentID: "agent-2", Compose: "services:\n  web:\n    image: nginx:1.27\n    ports:\n      - \"8080:80\"\n"},
		// Same agent: port 8081 MUST conflict on agent-1.
		{ID: "local-app", AgentID: "agent-1", Compose: "services:\n  web:\n    image: nginx:1.27\n    ports:\n      - \"8081:80\"\n"},
	}
	discoveredGroups := []UnmanagedGroup{
		{
			Key:            "compose:mixed",
			Kind:           UnmanagedGroupKindCompose,
			Name:           "mixed",
			RunningCount:   1,
			TotalCount:     2,
			PublishedPorts: []uint16{9090, 9091},
			Containers: []UnmanagedContainerSummary{
				// Stopped sibling container publishes 9090 -> must NOT be marked occupied.
				{ID: "dddddddddddd", Name: "mixed-stopped-1", State: RuntimeStateExited, Ports: []UnmanagedPublishedPort{{HostPort: 9090}}},
				// Running sibling container publishes 9091 -> MUST be marked occupied.
				{ID: "eeeeeeeeeeee", Name: "mixed-running-1", State: RuntimeStateRunning, Ports: []UnmanagedPublishedPort{{HostPort: 9091}}},
			},
		},
	}

	draft, err := ctrl.BuildUnmanagedDraftFromAgent(
		context.Background(),
		inspector,
		"agent-1",
		[]string{"cccccccccccc33333333333333333333"},
		"import-web",
		managedApps,
		discoveredGroups,
	)
	if err != nil {
		t.Fatalf("BuildUnmanagedDraftFromAgent failed: %v", err)
	}
	wantConflicts := []uint16{8081, 9091}
	if !slices.Equal(draft.PortConflicts, wantConflicts) {
		t.Fatalf("PortConflicts = %v, want %v", draft.PortConflicts, wantConflicts)
	}
}

type stubContainerInspector struct {
	byID func(context.Context, string, []string) (ContainerInspectResult, error)
}

func (s *stubContainerInspector) InspectServiceContainers(context.Context, App, string) (ContainerInspectResult, error) {
	return ContainerInspectResult{}, errors.New("not implemented")
}

func (s *stubContainerInspector) InspectContainersByID(ctx context.Context, agentID string, ids []string) (ContainerInspectResult, error) {
	return s.byID(ctx, agentID, ids)
}

func TestControlledContainerStopValidationAndLegacyFallback(t *testing.T) {
	t.Parallel()

	t.Run("stops strictly validated hex container IDs without rm or kill", func(t *testing.T) {
		t.Parallel()
		var cmds []string
		ctrl := newCallController(t, t.TempDir(), CommandRunnerFunc(func(_ context.Context, _ string, _ string, args ...string) ([]byte, error) {
			cmds = append(cmds, strings.Join(args, " "))
			return []byte(args[2] + "\n"), nil
		}), nil)

		validID1 := "0123456789abcdef"
		validID2 := "fedcba9876543210"
		payload, _ := json.Marshal(map[string]any{
			"action":        "container-stop",
			"agent_id":      "agent-1",
			"container_ids": []string{validID1, validID2},
		})
		raw, err := ctrl.Call(context.Background(), "gen-1", pluginCallComposeName, payload)
		if err != nil {
			t.Fatalf("container-stop failed: %v", err)
		}
		var res ContainerStopResult
		if err := json.Unmarshal(raw, &res); err != nil {
			t.Fatalf("decode: %v", err)
		}
		if !res.Accepted || !res.Supported || len(res.Stopped) != 2 {
			t.Fatalf("unexpected stop result: %+v", res)
		}
		want := []string{"container stop " + validID1, "container stop " + validID2}
		if !slices.Equal(cmds, want) {
			t.Fatalf("cmds = %v, want %v", cmds, want)
		}
	})

	t.Run("rejects non-hex, short, or flag container IDs", func(t *testing.T) {
		t.Parallel()
		ctrl := newCallController(t, t.TempDir(), CommandRunnerFunc(func(_ context.Context, _ string, _ string, args ...string) ([]byte, error) {
			t.Fatalf("runner must not be called for invalid container id: %v", args)
			return nil, nil
		}), nil)
		for _, bad := range [][]string{{"short"}, {"--all"}, {"zzzzzzzzzzzz"}, {"0123456789ab;rm"}} {
			payload, _ := json.Marshal(map[string]any{
				"action":        "container-stop",
				"agent_id":      "agent-1",
				"container_ids": bad,
			})
			if _, err := ctrl.Call(context.Background(), "gen-1", pluginCallComposeName, payload); err == nil {
				t.Fatalf("expected error for invalid container_ids=%v", bad)
			}
		}
	})

	t.Run("legacy proxy rejection returns supported=false", func(t *testing.T) {
		t.Parallel()
		ctrl := newCallController(t, t.TempDir(), CommandRunnerFunc(func(_ context.Context, _ string, _ string, _ ...string) ([]byte, error) {
			return []byte("Docker command is not allowed\n"), errors.New("exit status 1")
		}), nil)
		payload, _ := json.Marshal(map[string]any{
			"action":        "container-stop",
			"agent_id":      "agent-1",
			"container_ids": []string{"0123456789abcdef"},
		})
		raw, err := ctrl.Call(context.Background(), "gen-1", pluginCallComposeName, payload)
		if err != nil {
			t.Fatalf("unexpected err: %v", err)
		}
		var res ContainerStopResult
		if err := json.Unmarshal(raw, &res); err != nil {
			t.Fatalf("decode: %v", err)
		}
		if res.Accepted || res.Supported || res.UnsupportedReason != "legacy_agent_proxy" {
			t.Fatalf("unexpected legacy stop result: %+v", res)
		}
	})
}

func TestUnmanagedDiscoverySWRCacheAndInvalidation(t *testing.T) {
	t.Parallel()

	ctrl, err := NewController(ControllerConfig{})
	if err != nil {
		t.Fatalf("NewController: %v", err)
	}
	var discoverCalls atomic.Int32
	handle := &stubUnmanagedHandle{
		discover: func(_ context.Context, agentID string, _ []string) (UnmanagedDiscoveryResult, error) {
			discoverCalls.Add(1)
			return UnmanagedDiscoveryResult{
				AgentID:   agentID,
				Supported: true,
				Groups: []UnmanagedGroup{
					{Key: "compose:ext", Kind: UnmanagedGroupKindCompose, Name: "ext", SuggestedAppID: "ext", TotalCount: 1, RunningCount: 1},
				},
			}, nil
		},
		stop: func(_ context.Context, _ string, ids []string) (ContainerStopResult, error) {
			return ContainerStopResult{Accepted: true, Supported: true, Stopped: ids}, nil
		},
	}

	res1, err := ctrl.ObserveUnmanagedContainersCached(context.Background(), handle, "agent-1", nil, false)
	if err != nil || len(res1.Groups) != 1 {
		t.Fatalf("first discover: res=%+v err=%v", res1, err)
	}
	// Cached hit filters out newly-managed "ext" without issuing another WAN RPC.
	res2, err := ctrl.ObserveUnmanagedContainersCached(context.Background(), handle, "agent-1", []string{"ext"}, false)
	if err != nil || len(res2.Groups) != 0 {
		t.Fatalf("cached filtered discover: res=%+v err=%v", res2, err)
	}
	if discoverCalls.Load() != 1 {
		t.Fatalf("expected 1 RPC due to 45s SWR cache, got %d", discoverCalls.Load())
	}

	// Stopping containers invalidates unmanaged cache.
	stopRes, err := ctrl.StopUnmanagedContainersAndInvalidate(context.Background(), handle, "agent-1", []string{"0123456789abcdef"})
	if err != nil || !stopRes.Accepted {
		t.Fatalf("stop: res=%+v err=%v", stopRes, err)
	}
	if _, err := ctrl.ObserveUnmanagedContainersCached(context.Background(), handle, "agent-1", nil, false); err != nil {
		t.Fatalf("post-stop discover: %v", err)
	}
	if discoverCalls.Load() != 2 {
		t.Fatalf("expected cache invalidation to trigger 2nd RPC, got %d", discoverCalls.Load())
	}
}

type stubUnmanagedHandle struct {
	discover func(context.Context, string, []string) (UnmanagedDiscoveryResult, error)
	stop     func(context.Context, string, []string) (ContainerStopResult, error)
}

func (s *stubUnmanagedHandle) DiscoverUnmanagedContainers(ctx context.Context, agentID string, managed []string) (UnmanagedDiscoveryResult, error) {
	return s.discover(ctx, agentID, managed)
}

func (s *stubUnmanagedHandle) StopContainers(ctx context.Context, agentID string, ids []string) (ContainerStopResult, error) {
	return s.stop(ctx, agentID, ids)
}
