package dockerapp

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	pluginsdk "github.com/sakullla/nginx-reverse-emby/plugin-sdk/go"
)

type hostCallFunc func(context.Context, pluginsdk.HostRuntimeCall, any) error

func (function hostCallFunc) Call(ctx context.Context, call pluginsdk.HostRuntimeCall, target any) error {
	return function(ctx, call, target)
}

func TestHostCapabilityRuntimeConsumesGenericAgentHandles(t *testing.T) {
	t.Parallel()
	var calls []pluginsdk.HostRuntimeCall
	client := hostCallFunc(func(_ context.Context, call pluginsdk.HostRuntimeCall, target any) error {
		calls = append(calls, call)
		request := decodePluginCallRequest(t, call)
		switch request.Name {
		case pluginCallEngineName:
			return copyHostResult(map[string]any{
				"agent_id": "agent-1", "online": true,
				"engine": map[string]any{"installed": true, "version": "27.1.1"},
			}, target)
		case pluginCallComposeName:
			payload := decodePluginCallInner(t, request)
			if payload["action"] == "logs" {
				return copyHostResult(map[string]any{"logs": "listening on :80\n"}, target)
			}
			return copyHostResult(map[string]any{"accepted": true}, target)
		default:
			t.Fatalf("unexpected plugin.call name %q", request.Name)
			return nil
		}
	})
	runtime := newHostCapabilityRuntime(client)

	report, err := runtime.Report(context.Background(), "agent-1")
	if err != nil || !report.Online || !report.Installed || report.Version != "27.1.1" {
		t.Fatalf("report=%#v err=%v", report, err)
	}
	if !ProjectEngine(ObservationFromReport(report)).Ready {
		t.Fatal("generic engine report did not project ready")
	}

	compose := "services:\n  web:\n    image: nginx:1.27\n    environment:\n      APP_MODE: production\n"
	environment := "DATABASE_PASSWORD=fixture-value\n"
	app := App{ID: "media", AgentID: "agent-1", Compose: compose, WorkDir: "/apps/media", Env: environment}
	if err := runtime.ApplyApp(context.Background(), app); err != nil {
		t.Fatal(err)
	}
	if err := runtime.Start(context.Background(), app); err != nil {
		t.Fatal(err)
	}
	if err := runtime.Stop(context.Background(), app); err != nil {
		t.Fatal(err)
	}
	if err := runtime.Restart(context.Background(), app); err != nil {
		t.Fatal(err)
	}
	logs, err := runtime.ReadLogs(context.Background(), app, "web")
	if err != nil || logs != "listening on :80\n" {
		t.Fatalf("logs=%q err=%v", logs, err)
	}
	if err := runtime.RemoveApp(context.Background(), app); err != nil {
		t.Fatal(err)
	}

	if len(calls) != 7 {
		t.Fatalf("host calls = %d", len(calls))
	}
	assertNoNamedAgentHostOps(t, calls)
	engine := decodePluginCallRequest(t, calls[0])
	if engine.Name != pluginCallEngineName || engine.AgentID != "agent-1" || !strings.Contains(string(engine.Payload), `"agent_id":"agent-1"`) {
		t.Fatalf("engine call = %#v", calls[0])
	}
	apply := decodePluginCallInner(t, decodePluginCallRequest(t, calls[1]))
	if calls[1].Operation != pluginsdk.HostRuntimePluginCall || apply["action"] != "apply" || apply["agent_id"] != "agent-1" || apply["app_id"] != "media" || apply["compose"] != compose || apply["env"] != environment {
		t.Fatalf("compose apply call = %#v payload=%#v", calls[1], apply)
	}
	for _, call := range calls[2:6] {
		payload := decodePluginCallInner(t, decodePluginCallRequest(t, call))
		if _, ok := payload["compose"]; ok {
			t.Fatalf("lifecycle call restaged compose: %#v", payload)
		}
	}
	remove := decodePluginCallInner(t, decodePluginCallRequest(t, calls[6]))
	if remove["action"] != "remove" || remove["compose"] != compose || remove["env"] != environment {
		t.Fatalf("remove omitted compose restage: %#v", remove)
	}
	for index, call := range calls[1:] {
		request := decodePluginCallRequest(t, call)
		if request.Name != pluginCallComposeName {
			t.Fatalf("compose call %d = %#v", index, call)
		}
		payload := decodePluginCallInner(t, request)
		if payload["agent_id"] != "agent-1" || payload["app_id"] != "media" {
			t.Fatalf("compose call %d omitted agent routing: %#v", index, payload)
		}
	}
	for _, marker := range []string{"docker.socket", "docker.sock", "unix://", "container.compose"} {
		for _, call := range calls {
			if call.Operation == marker {
				t.Fatalf("generic handle leaked local Docker target: %#v", call)
			}
		}
	}
}

func TestHostCapabilityRuntimePersistsAppsThroughHostState(t *testing.T) {
	stored := map[string]json.RawMessage{}
	var calls []pluginsdk.HostRuntimeCall
	client := hostCallFunc(func(_ context.Context, call pluginsdk.HostRuntimeCall, target any) error {
		calls = append(calls, call)
		var payload struct {
			Key   string          `json:"key"`
			Value json.RawMessage `json:"value"`
		}
		if err := json.Unmarshal(call.Payload, &payload); err != nil {
			return err
		}
		if payload.Key != pluginAppsStateKey && payload.Key != pluginRuntimeStateKey {
			t.Fatalf("state key=%q", payload.Key)
		}
		switch call.Operation {
		case "state.put":
			stored[payload.Key] = append(json.RawMessage(nil), payload.Value...)
			return copyHostResult(map[string]any{"stored": true}, target)
		case "state.get":
			return copyHostResult(map[string]any{"found": true, "value": stored[payload.Key]}, target)
		default:
			t.Fatalf("state operation=%q", call.Operation)
			return nil
		}
	})
	runtime := newHostCapabilityRuntime(client)
	want := []App{{ID: "hubproxy", AgentID: "agent-1", Generation: "generation-1", Compose: "services:\n  hubproxy:\n    image: registry.example.test/hubproxy:latest\n", Env: "DATABASE_PASSWORD=fixture-value\n"}}
	if err := runtime.StoreApps(context.Background(), want); err != nil {
		t.Fatal(err)
	}
	got, found, err := runtime.LoadApps(context.Background())
	if err != nil || !found || len(got) != 1 || got[0].ID != want[0].ID || got[0].AgentID != want[0].AgentID || got[0].Env != want[0].Env {
		t.Fatalf("LoadApps()=(%#v,%t,%v)", got, found, err)
	}
	if err := runtime.StoreRuntime(context.Background(), map[string]bool{"hubproxy": false}); err != nil {
		t.Fatal(err)
	}
	runtimeState, found, err := runtime.LoadRuntime(context.Background())
	if err != nil || !found || runtimeState["hubproxy"] {
		t.Fatalf("LoadRuntime()=(%#v,%t,%v)", runtimeState, found, err)
	}
	if len(calls) != 4 || calls[0].Operation != "state.put" || calls[1].Operation != "state.get" || calls[2].Operation != "state.put" || calls[3].Operation != "state.get" {
		t.Fatalf("state calls=%#v", calls)
	}
}

func TestParseConfigurationLockIgnoreStoreAppsRoundTrip(t *testing.T) {
	stored := map[string]json.RawMessage{}
	client := hostCallFunc(func(_ context.Context, call pluginsdk.HostRuntimeCall, target any) error {
		var payload struct {
			Key   string          `json:"key"`
			Value json.RawMessage `json:"value"`
		}
		if err := json.Unmarshal(call.Payload, &payload); err != nil {
			return err
		}
		switch call.Operation {
		case "state.put":
			stored[payload.Key] = append(json.RawMessage(nil), payload.Value...)
			return copyHostResult(map[string]any{"stored": true}, target)
		case "state.get":
			return copyHostResult(map[string]any{"found": true, "value": stored[payload.Key]}, target)
		default:
			t.Fatalf("state operation=%q", call.Operation)
			return nil
		}
	})
	runtime := newHostCapabilityRuntime(client)
	want := []App{{
		ID:         "media",
		Generation: "generation-1",
		Compose:    "services:\n  web:\n    image: nginx:1.27.1\n  db:\n    image: postgres:16.3\n",
		ImageLocks: map[string]string{"web": "^1.27.1", "db": "~16.3.0"},
		IgnoredUpdates: map[string][]string{
			"web": {"1.27.2"},
		},
	}}
	if err := runtime.StoreApps(context.Background(), want); err != nil {
		t.Fatal(err)
	}
	got, found, err := runtime.LoadApps(context.Background())
	if err != nil || !found || len(got) != 1 {
		t.Fatalf("LoadApps()=(%#v,%t,%v)", got, found, err)
	}
	if got[0].ImageLocks["web"] != "^1.27.1" || got[0].ImageLocks["db"] != "~16.3.0" {
		t.Fatalf("locks=%v", got[0].ImageLocks)
	}
	if len(got[0].IgnoredUpdates["web"]) != 1 || got[0].IgnoredUpdates["web"][0] != "1.27.2" {
		t.Fatalf("ignored=%v", got[0].IgnoredUpdates)
	}
	if err := got[0].bindCompose(); err != nil {
		t.Fatal(err)
	}
	if len(got[0].ServiceImages) != 2 || got[0].ServiceImages[0] != (ServiceImage{Name: "db", Image: "postgres:16.3"}) || got[0].ServiceImages[1] != (ServiceImage{Name: "web", Image: "nginx:1.27.1"}) {
		t.Fatalf("paired images=%v", got[0].ServiceImages)
	}
}

func TestHostCapabilityRuntimePersistsDeploymentStoreThroughHostState(t *testing.T) {
	t.Parallel()
	stored := map[string]json.RawMessage{}
	var calls []pluginsdk.HostRuntimeCall
	client := hostCallFunc(func(_ context.Context, call pluginsdk.HostRuntimeCall, target any) error {
		calls = append(calls, call)
		var payload struct {
			Key   string          `json:"key"`
			Value json.RawMessage `json:"value"`
		}
		if err := json.Unmarshal(call.Payload, &payload); err != nil {
			return err
		}
		if payload.Key != pluginDeploymentsStateKey {
			t.Fatalf("state key=%q", payload.Key)
		}
		switch call.Operation {
		case "state.put":
			stored[payload.Key] = append(json.RawMessage(nil), payload.Value...)
			return copyHostResult(map[string]any{"stored": true}, target)
		case "state.get":
			value, found := stored[payload.Key]
			return copyHostResult(map[string]any{"found": found, "value": value}, target)
		default:
			t.Fatalf("state operation=%q", call.Operation)
			return nil
		}
	})
	store := newPersistedDeploymentStore(newHostCapabilityRuntime(client))
	ctx := context.Background()
	seed := Deployment{
		AppID: "media", AgentID: "agent-1", Image: "nginx:latest", Generation: "generation-1",
		Phase: PhaseActive, ImageDigest: "sha256:current", AvailableDigest: "sha256:latest",
		History: []DeploymentRevision{{Image: "nginx:latest", ImageDigest: "sha256:prior"}},
	}
	leased, err := store.AcquireLease(ctx, "media", 0, seed, time.Now().Add(time.Second))
	if err != nil {
		t.Fatal(err)
	}
	active := leased.Value
	active.Lease, active.LeaseUntil = "", time.Time{}
	if _, err := store.CompareAndSwap(ctx, "media", leased.Version, leased.Value.FencingToken, active); err != nil {
		t.Fatal(err)
	}
	reloaded := newPersistedDeploymentStore(newHostCapabilityRuntime(client))
	got, ok, err := reloaded.Load(ctx, "media")
	if err != nil || !ok || got.Value.ImageDigest != "sha256:current" || got.Value.AvailableDigest != "sha256:latest" || len(got.Value.History) != 1 || got.Value.History[0].ImageDigest != "sha256:prior" {
		t.Fatalf("reloaded deployment=%#v ok=%v err=%v", got, ok, err)
	}
	if err := reloaded.DeleteCAS(ctx, "media", got.Version, got.Value.FencingToken); err != nil {
		t.Fatal(err)
	}
	if _, ok, err := store.Load(ctx, "media"); err != nil || ok {
		t.Fatalf("deleted deployment still present ok=%v err=%v", ok, err)
	}
	fresh := seed
	fresh.History = nil
	fresh.AvailableDigest = "sha256:latest"
	leased, err = store.AcquireLease(ctx, "media", 0, fresh, time.Now().Add(time.Second))
	if err != nil || leased.Value.ImageDigest != "sha256:current" || len(leased.Value.History) != 0 {
		t.Fatalf("same-id version-0 lease=%#v err=%v", leased, err)
	}
	if len(calls) == 0 {
		t.Fatal("deployment store did not use host state.get/put")
	}
	for _, call := range calls {
		if call.Operation != "state.get" && call.Operation != "state.put" {
			t.Fatalf("unexpected host operation %q", call.Operation)
		}
	}
}

func TestHostCapabilityRuntimeFailClosedWithoutClientOrOnLocalSocket(t *testing.T) {
	t.Parallel()
	if runtime := newHostCapabilityRuntime(nil); runtime != nil {
		t.Fatal("nil host client still constructed a runtime")
	}
	if _, err := (*hostCapabilityRuntime)(nil).Report(context.Background(), "agent-1"); !errors.Is(err, ErrTypedHandlesUnavailable) {
		t.Fatalf("nil runtime report err=%v", err)
	}
	if err := (*hostCapabilityRuntime)(nil).ApplyApp(context.Background(), App{ID: "media", AgentID: "agent-1"}); !errors.Is(err, ErrTypedHandlesUnavailable) {
		t.Fatalf("nil runtime apply err=%v", err)
	}
	if err := (*hostCapabilityRuntime)(nil).Files(context.Background(), App{ID: "media", AgentID: "agent-1"}, map[string]any{"action": "list"}, nil); !errors.Is(err, ErrTypedHandlesUnavailable) {
		t.Fatalf("nil runtime files err=%v", err)
	}

	client := hostCallFunc(func(_ context.Context, call pluginsdk.HostRuntimeCall, target any) error {
		if call.Operation != pluginsdk.HostRuntimePluginCall {
			t.Fatalf("unexpected host operation %q", call.Operation)
		}
		request := decodePluginCallRequest(t, call)
		switch request.Name {
		case pluginCallEngineName:
			return copyHostResult(map[string]any{
				"kind": "docker.socket", "id": "local", "path": "/var/run/docker.sock",
			}, target)
		default:
			return copyHostResult(map[string]any{"socket": "/var/run/docker.sock"}, target)
		}
	})
	runtime := newHostCapabilityRuntime(client)
	if _, err := runtime.Report(context.Background(), "agent-1"); !errors.Is(err, ErrTypedHandlesUnavailable) {
		t.Fatalf("local docker.socket report err=%v", err)
	}
	if err := runtime.ApplyApp(context.Background(), App{ID: "media", AgentID: "agent-1", Compose: "services:\n  web:\n    image: nginx:1.27\n"}); !errors.Is(err, ErrTypedHandlesUnavailable) {
		t.Fatalf("local docker.socket apply err=%v", err)
	}

	denied := hostCallFunc(func(context.Context, pluginsdk.HostRuntimeCall, any) error {
		return &pluginsdk.RuntimeError{Code: pluginsdk.ErrorPermissionDenied, Message: "unsupported"}
	})
	unavailable := newHostCapabilityRuntime(denied)
	if _, err := unavailable.Report(context.Background(), "agent-1"); !errors.Is(err, ErrTypedHandlesUnavailable) {
		t.Fatalf("unsupported engine handle err=%v", err)
	}
	if err := unavailable.Start(context.Background(), App{ID: "media", AgentID: "agent-1"}); !errors.Is(err, ErrTypedHandlesUnavailable) {
		t.Fatalf("unsupported compose handle err=%v", err)
	}
}

func TestHostCapabilityRuntimeForwardsFilesThroughPluginCall(t *testing.T) {
	t.Parallel()
	var request pluginsdk.PluginCallRequest
	client := hostCallFunc(func(_ context.Context, call pluginsdk.HostRuntimeCall, target any) error {
		if call.Operation != pluginsdk.HostRuntimePluginCall {
			t.Fatalf("unexpected host operation %q", call.Operation)
		}
		request = decodePluginCallRequest(t, call)
		return copyHostResult(map[string]any{"accepted": true}, target)
	})
	var result map[string]any
	if err := newHostCapabilityRuntime(client).files(context.Background(), map[string]any{
		"action": "write", "agent_id": "agent-1", "app_id": "media", "path": "config.yaml", "content": "listen: 80\n",
	}, &result); err != nil {
		t.Fatal(err)
	}
	if request.Name != pluginCallFilesName || request.AgentID != "agent-1" {
		t.Fatalf("plugin.call = %#v", request)
	}
	payload := decodePluginCallInner(t, request)
	if payload["action"] != "write" || payload["agent_id"] != "agent-1" || payload["app_id"] != "media" || payload["path"] != "config.yaml" || filesContentField(t, payload) != "listen: 80\n" {
		t.Fatalf("files handle payload = %#v", payload)
	}
	if result["accepted"] != true {
		t.Fatalf("files result=%#v", result)
	}
	if err := (*hostCapabilityRuntime)(nil).files(context.Background(), map[string]any{"agent_id": "agent-1"}, nil); !errors.Is(err, ErrTypedHandlesUnavailable) {
		t.Fatalf("nil runtime files err=%v", err)
	}
}

func TestHostCapabilityRuntimeAcceptsFilesPathNameAndEntriesWithDockerSock(t *testing.T) {
	t.Parallel()
	var request pluginsdk.PluginCallRequest
	client := hostCallFunc(func(_ context.Context, call pluginsdk.HostRuntimeCall, target any) error {
		request = decodePluginCallRequest(t, call)
		return copyHostResult(map[string]any{
			"path": "data",
			"entries": []map[string]any{
				{"name": "docker.sock", "path": "data/docker.sock", "dir": false},
			},
		}, target)
	})
	var result map[string]any
	if err := newHostCapabilityRuntime(client).Files(context.Background(), App{ID: "media", AgentID: "agent-1"}, map[string]any{
		"action": "list", "path": "data/docker.sock",
	}, &result); err != nil {
		t.Fatal(err)
	}
	if request.Name != pluginCallFilesName {
		t.Fatalf("plugin.call = %#v", request)
	}
	payload := decodePluginCallInner(t, request)
	if payload["path"] != "data/docker.sock" {
		t.Fatalf("files path was stripped: %#v", payload)
	}
	entries, _ := result["entries"].([]any)
	if result["path"] != "data" || len(entries) != 1 {
		t.Fatalf("files list result=%#v", result)
	}
}

func TestHostCapabilityRuntimeSendsFilesContentWithoutTreatingItAsLocalEngine(t *testing.T) {
	t.Parallel()
	var request pluginsdk.PluginCallRequest
	client := hostCallFunc(func(_ context.Context, call pluginsdk.HostRuntimeCall, target any) error {
		request = decodePluginCallRequest(t, call)
		return copyHostResult(map[string]any{"accepted": true}, target)
	})
	content := "volumes:\n  - /var/run/docker.sock:/var/run/docker.sock\n"
	if err := newHostCapabilityRuntime(client).files(context.Background(), map[string]any{
		"action": "write", "agent_id": "agent-1", "app_id": "media", "path": "compose.snippet.yaml", "content": content,
	}, nil); err != nil {
		t.Fatal(err)
	}
	if request.Name != pluginCallFilesName || request.AgentID != "agent-1" {
		t.Fatalf("plugin.call = %#v", request)
	}
	payload := decodePluginCallInner(t, request)
	if filesContentField(t, payload) != content {
		t.Fatalf("files content was stripped: %#v", payload)
	}
}

func TestHostCapabilityRuntimeForwardsFilesRenameAndChunkedDataWithoutLocalEngineFalsePositive(t *testing.T) {
	t.Parallel()
	var requests []pluginsdk.PluginCallRequest
	chunkBytes := []byte("prefix\x00unix:///var/run/docker.sock\xffsuffix")
	client := hostCallFunc(func(_ context.Context, call pluginsdk.HostRuntimeCall, target any) error {
		req := decodePluginCallRequest(t, call)
		requests = append(requests, req)
		inner := decodePluginCallInner(t, req)
		switch inner["action"] {
		case "rename":
			return copyHostResult(map[string]any{"accepted": true, "path": inner["target"]}, target)
		case "upload-chunk":
			return copyHostResult(map[string]any{"accepted": true, "offset": int64(len(chunkBytes))}, target)
		case "read-chunk":
			return copyHostResult(map[string]any{
				"path":     inner["path"],
				"size":     int64(len(chunkBytes)),
				"mod_time": "2026-12-05T00:00:00Z",
				"offset":   int64(0),
				"data":     base64.StdEncoding.EncodeToString(chunkBytes),
				"eof":      true,
			}, target)
		default:
			t.Fatalf("unexpected files action %v", inner["action"])
			return nil
		}
	})
	runtime := newHostCapabilityRuntime(client)
	app := App{ID: "media", AgentID: "agent-1", WorkDir: "/apps"}

	var renameResult map[string]any
	if err := runtime.Files(context.Background(), app, map[string]any{
		"action": "rename", "path": "old.txt", "target": "notes/docker.sock.bak",
	}, &renameResult); err != nil {
		t.Fatalf("rename through host runtime err = %v", err)
	}
	if renameResult["accepted"] != true || renameResult["path"] != "notes/docker.sock.bak" {
		t.Fatalf("rename result = %#v", renameResult)
	}

	var uploadResult map[string]any
	if err := runtime.Files(context.Background(), app, map[string]any{
		"action":    "upload-chunk",
		"path":      "blob.bin",
		"upload_id": "0123456789abcdef0123456789abcdef",
		"offset":    int64(0),
		"data":      chunkBytes,
	}, &uploadResult); err != nil {
		t.Fatalf("upload-chunk through host runtime err = %v", err)
	}
	if uploadResult["accepted"] != true {
		t.Fatalf("upload-chunk result = %#v", uploadResult)
	}

	var readChunk workspaceReadChunkResult
	if err := runtime.Files(context.Background(), app, map[string]any{
		"action": "read-chunk", "path": "blob.bin", "offset": int64(0), "limit": WorkspaceTransferChunkBytes,
	}, &readChunk); err != nil {
		t.Fatalf("read-chunk through host runtime err = %v", err)
	}
	if string(readChunk.Data) != string(chunkBytes) || !readChunk.EOF || readChunk.Size != int64(len(chunkBytes)) {
		t.Fatalf("read-chunk decoded = %+v", readChunk)
	}
	if len(requests) != 3 {
		t.Fatalf("plugin calls = %d want 3", len(requests))
	}
}

func TestHostCapabilityRuntimeFiles1MiBTextReadWriteWithinPluginHostPayloadBudget(t *testing.T) {
	t.Parallel()
	agentRoot := t.TempDir()
	agent := newCallController(t, agentRoot, unusedDockerRunner(t), nil)
	var actions []string
	client := hostCallFunc(func(ctx context.Context, call pluginsdk.HostRuntimeCall, target any) error {
		if len(call.Payload) > pluginsdk.PluginHostPayloadMaxBytes {
			t.Fatalf("host request payload %d exceeds PluginHostPayloadMaxBytes %d", len(call.Payload), pluginsdk.PluginHostPayloadMaxBytes)
		}
		request := decodePluginCallRequest(t, call)
		if request.Name != pluginCallFilesName {
			t.Fatalf("unexpected plugin.call name %q", request.Name)
		}
		if len(request.Payload) > pluginsdk.PluginHostPayloadMaxBytes {
			t.Fatalf("inner files request payload %d exceeds PluginHostPayloadMaxBytes %d", len(request.Payload), pluginsdk.PluginHostPayloadMaxBytes)
		}
		inner := decodePluginCallInner(t, request)
		if action, _ := inner["action"].(string); action != "" {
			actions = append(actions, action)
		}
		raw, err := agent.Call(ctx, "generation-1", request.Name, request.Payload)
		if err != nil {
			return err
		}
		if len(raw) > pluginsdk.PluginHostPayloadMaxBytes {
			t.Fatalf("files response payload %d exceeds PluginHostPayloadMaxBytes %d (action=%v)", len(raw), pluginsdk.PluginHostPayloadMaxBytes, inner["action"])
		}
		var decoded any
		if err := json.Unmarshal(raw, &decoded); err != nil {
			return err
		}
		return copyHostResult(decoded, target)
	})

	runtime := newHostCapabilityRuntime(client)
	app := App{ID: "media", AgentID: "agent-1"}

	// Build an exact 1 MiB multi-line UTF-8 text payload with newlines and quotes.
	line := "service=\"web\" # 配置行\n"
	var builder strings.Builder
	for builder.Len()+len(line) <= MaxWorkspaceTextBytes {
		builder.WriteString(line)
	}
	for builder.Len() < MaxWorkspaceTextBytes {
		builder.WriteByte('a')
	}
	want := builder.String()
	if len(want) != MaxWorkspaceTextBytes {
		t.Fatalf("fixture len = %d want %d", len(want), MaxWorkspaceTextBytes)
	}

	var writeResult map[string]any
	if err := runtime.Files(context.Background(), app, map[string]any{
		"action": "write", "path": "large..config.yaml", "content": want,
	}, &writeResult); err != nil {
		t.Fatalf("1MiB text write err = %v", err)
	}
	if writeResult["accepted"] != true {
		t.Fatalf("write result = %#v", writeResult)
	}
	workdir := filepath.Join(agentRoot, "media")
	if leftovers := leftoverTempFiles(t, workdir); len(leftovers) != 0 {
		t.Fatalf("1MiB write left temp files: %v", leftovers)
	}
	onDisk, err := os.ReadFile(filepath.Join(workdir, "large..config.yaml"))
	if err != nil || string(onDisk) != want {
		t.Fatalf("on-disk len=%d err=%v", len(onDisk), err)
	}

	var readResult map[string]any
	if err := runtime.Files(context.Background(), app, map[string]any{
		"action": "read", "path": "large..config.yaml",
	}, &readResult); err != nil {
		t.Fatalf("1MiB text read err = %v", err)
	}
	if readResult["content"] != want {
		got, _ := readResult["content"].(string)
		t.Fatalf("1MiB text read mismatch: len=%d want=%d", len(got), len(want))
	}
	if readResult["binary"] != false || readResult["too_large"] != false {
		t.Fatalf("unexpected read metadata: binary=%v too_large=%v", readResult["binary"], readResult["too_large"])
	}
	if _, leaked := readResult["chunked"]; leaked {
		t.Fatalf("internal chunked flag leaked into readResult: %#v", readResult)
	}

	// Verify chunked write cleans up temp file via upload-abort when a chunk fails.
	failChunkCalls := 0
	var aborted bool
	abortClient := hostCallFunc(func(ctx context.Context, call pluginsdk.HostRuntimeCall, target any) error {
		request := decodePluginCallRequest(t, call)
		inner := decodePluginCallInner(t, request)
		switch inner["action"] {
		case "upload-chunk":
			failChunkCalls++
			if failChunkCalls == 2 {
				return errors.New("simulated chunk transport error")
			}
		case "upload-abort":
			aborted = true
		}
		raw, err := agent.Call(ctx, "generation-1", request.Name, request.Payload)
		if err != nil {
			return err
		}
		var decoded any
		if err := json.Unmarshal(raw, &decoded); err != nil {
			return err
		}
		return copyHostResult(decoded, target)
	})
	abortRuntime := newHostCapabilityRuntime(abortClient)
	if err := abortRuntime.Files(context.Background(), app, map[string]any{
		"action": "write", "path": "aborted.txt", "content": want,
	}, nil); err == nil {
		t.Fatal("expected mid-transfer chunk error")
	}
	if !aborted {
		t.Fatal("failed chunked write did not invoke upload-abort")
	}
	if leftovers := leftoverTempFiles(t, workdir); len(leftovers) != 0 {
		t.Fatalf("aborted chunked write left temp files: %v", leftovers)
	}
}

func TestHostCapabilityRuntimeSendsFilesThroughPluginCall(t *testing.T) {
	t.Parallel()
	var calls []pluginsdk.HostRuntimeCall
	client := hostCallFunc(func(_ context.Context, call pluginsdk.HostRuntimeCall, target any) error {
		calls = append(calls, call)
		request := decodePluginCallRequest(t, call)
		switch request.Name {
		case pluginCallFilesName:
			return copyHostResult(map[string]any{"accepted": true, "path": "config.yaml"}, target)
		case pluginCallComposeName:
			return copyHostResult(map[string]any{"accepted": true}, target)
		default:
			t.Fatalf("unexpected plugin.call name %q", request.Name)
			return nil
		}
	})
	runtime := newHostCapabilityRuntime(client)
	app := App{
		ID: "media", AgentID: "agent-1", WorkDir: "/apps",
		Compose: "services:\n  web:\n    image: nginx:1.27\n    volumes:\n      - ./config.yaml:/app/config.yaml\n",
	}
	if err := runtime.ApplyApp(context.Background(), app); err != nil {
		t.Fatal(err)
	}
	var result map[string]any
	if err := runtime.Files(context.Background(), app, map[string]any{
		"action": "write", "path": "config.yaml", "content": "listen: 80\n",
	}, &result); err != nil {
		t.Fatal(err)
	}
	if result["accepted"] != true {
		t.Fatalf("files result=%#v", result)
	}
	if len(calls) != 2 {
		t.Fatalf("host calls = %d", len(calls))
	}
	assertNoNamedAgentHostOps(t, calls)
	applyRequest := decodePluginCallRequest(t, calls[0])
	if calls[0].Operation != pluginsdk.HostRuntimePluginCall || applyRequest.Name != pluginCallComposeName || applyRequest.AgentID != "agent-1" {
		t.Fatalf("compose plugin.call = %#v", calls[0])
	}
	apply := decodePluginCallInner(t, applyRequest)
	if apply["action"] != "apply" || apply["workdir"] != app.WorkDir {
		t.Fatalf("compose apply payload = %#v", apply)
	}
	if calls[1].Operation != pluginsdk.HostRuntimePluginCall {
		t.Fatalf("files must use plugin.call envelope: %#v", calls[1])
	}
	request := decodePluginCallRequest(t, calls[1])
	if request.Name != pluginCallFilesName || request.AgentID != "agent-1" {
		t.Fatalf("files plugin.call = %#v", request)
	}
	payload := decodePluginCallInner(t, request)
	if payload["action"] != "write" || payload["agent_id"] != "agent-1" || payload["app_id"] != "media" || payload["path"] != "config.yaml" || payload["workdir"] != apply["workdir"] || filesContentField(t, payload) != "listen: 80\n" {
		t.Fatalf("files handle payload = %#v compose workdir=%#v", payload, apply["workdir"])
	}
	if err := runtime.Files(context.Background(), App{ID: "media"}, map[string]any{"action": "list"}, nil); !errors.Is(err, ErrAgentOffline) {
		t.Fatalf("files without agent_id err=%v", err)
	}
	if len(calls) != 2 {
		t.Fatalf("empty agent_id dispatched files: %#v", calls)
	}
}

func TestHostCapabilityRuntimeSendsComposeVolumeBindWithoutTreatingItAsLocalEngine(t *testing.T) {
	t.Parallel()
	var request pluginsdk.PluginCallRequest
	client := hostCallFunc(func(_ context.Context, call pluginsdk.HostRuntimeCall, target any) error {
		request = decodePluginCallRequest(t, call)
		return copyHostResult(map[string]any{"accepted": true}, target)
	})
	compose := "services:\n  dind:\n    image: docker:27\n    volumes:\n      - /var/run/docker.sock:/var/run/docker.sock\n"
	environment := "DOCKER_HOST=unix:///var/run/docker.sock\n"
	if err := newHostCapabilityRuntime(client).ApplyApp(context.Background(), App{ID: "dind", AgentID: "agent-1", Compose: compose, Env: environment}); err != nil {
		t.Fatal(err)
	}
	if request.Name != pluginCallComposeName || request.AgentID != "agent-1" {
		t.Fatalf("plugin.call = %#v", request)
	}
	payload := decodePluginCallInner(t, request)
	if payload["action"] != "apply" || payload["agent_id"] != "agent-1" || payload["app_id"] != "dind" {
		t.Fatalf("compose handle payload = %#v", payload)
	}
	if !strings.Contains(payload["compose"].(string), "/var/run/docker.sock") {
		t.Fatalf("compose YAML was stripped: %#v", payload)
	}
	if payload["env"] != environment {
		t.Fatalf("compose env was stripped: %#v", payload)
	}
}

func TestLocalDockerEngineTargetTreatsEnvAsOpaqueButRejectsRoutingMetadata(t *testing.T) {
	t.Parallel()
	environment, err := json.Marshal(map[string]any{
		"agent_id": "agent-1",
		"payload": map[string]any{
			"action": "apply",
			"env":    "DOCKER_HOST=unix:///var/run/docker.sock\n",
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if localDockerEngineTarget(environment) {
		t.Fatal("opaque compose env was treated as local Docker routing metadata")
	}

	routing, err := json.Marshal(map[string]any{
		"agent_id": "agent-1",
		"payload": map[string]any{
			"action":      "apply",
			"docker_host": "unix:///var/run/docker.sock",
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if !localDockerEngineTarget(routing) {
		t.Fatal("local Docker routing metadata was accepted")
	}
}

func TestProductionRuntimeWiresGenericHostHandlesAndOmitsComposeGrant(t *testing.T) {
	t.Setenv(pluginsdk.EnvPluginHostEndpoint, "")
	t.Setenv("NRE_PLUGIN_COOKIE_FILE", "")
	t.Setenv("DOCKER_HOST", "unix:///var/run/docker.sock")

	config := productionControllerConfig()
	if config.UIEngineSource == nil {
		t.Fatal("production runtime still treats a zero UIEngine as the only observation path")
	}
	if _, isHost := config.UIEngineSource.(*hostCapabilityRuntime); isHost {
		t.Fatal("missing host runtime still bound a compose/engine handle")
	}
	if config.UIApply != nil || config.UIStart != nil || config.UIStop != nil || config.UIRestart != nil || config.UILogs != nil || config.UIFiles != nil || config.UIRemove != nil || config.UIDiskCleanup != nil {
		t.Fatal("missing host runtime still bound compose executors")
	}
	if config.UIHTTPRule != nil || config.UIHTTPRuleList != nil || config.UIHTTPBackendOffer != nil || config.UIImageObserver != nil || config.UIRuntimeObserver != nil || config.UIRolloutExecutor != nil || config.UIDeploymentState != nil {
		t.Fatal("missing host runtime still bound http/image/runtime/rollout handles")
	}
	if config.Admission == nil {
		t.Fatal("production admission must not require container.compose")
	}

	controller, err := NewController(config)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := controller.Handshake(context.Background(), pluginsdk.RPCHandshakeRequest{
		ABI: pluginsdk.RPCABIV1, PluginID: PluginID, PluginVersion: PluginVersion,
		PackageDigest: "package", ArtifactDigest: "artifact",
		GrantedScopes: requiredGrants(), Generation: "generation-1",
	}); err != nil {
		t.Fatalf("handshake without container.compose: %v", err)
	}
	if response := controller.Prepare(context.Background(), pluginsdk.LifecycleRequest{
		Generation: "generation-1", Config: []byte(`{"apps":[{"id":"media","compose":"services:\n  web:\n    image: nginx:1.27\n","generation":"generation-1"}]}`),
	}); response.Error != nil {
		t.Fatalf("prepare without container.compose: %#v", response.Error)
	}
	if response := controller.Activate(context.Background(), pluginsdk.LifecycleRequest{Generation: "generation-1"}); response.Error != nil {
		t.Fatalf("activate without container.compose: %#v", response.Error)
	}
	report, err := controller.observeAgent(context.Background(), "agent-1")
	if err != nil || report.Online || report.Installed || ProjectEngine(ObservationFromReport(report)).Ready {
		t.Fatalf("missing host observation leaked readiness: %#v err=%v", report, err)
	}
	next, err := DeployComposeAppForAgent(context.Background(), nil, ComposeDeploySpec{
		AppID: "media", Generation: "generation-1", Compose: "services:\n  web:\n    image: nginx:1.27\n",
	}, AgentEngineReport{AgentID: "agent-1", Online: true, Installed: true, Version: "27.1.1"}, config.UIApply, AuditorFunc(func(AuditRecord) {}))
	if !errors.Is(err, ErrTypedHandlesUnavailable) || len(next) != 0 {
		t.Fatalf("missing compose handle err=%v apps=%#v", err, next)
	}
}

func TestProductionRuntimeBindsHostCapabilityWhenClientExists(t *testing.T) {
	t.Setenv(pluginsdk.EnvPluginExecutionScope, pluginsdk.HostScopeControlPlane)
	client := hostCallFunc(func(context.Context, pluginsdk.HostRuntimeCall, any) error {
		t.Fatal("production bind must not call the host while constructing")
		return nil
	})
	config := bindHostCapabilityClient(ControllerConfig{}, func() (hostRuntimeCaller, error) {
		return client, nil
	})
	runtime, ok := config.UIEngineSource.(*hostCapabilityRuntime)
	if !ok || runtime == nil || runtime.client == nil {
		t.Fatalf("engine source = %#v", config.UIEngineSource)
	}
	if config.UIApply != runtime || config.UIDeploy != runtime || config.UIStart != runtime || config.UIStop != runtime || config.UIRestart != runtime || config.UILogs != runtime || config.UIFiles != runtime || config.UIRemove != runtime || config.UIDiskCleanup != runtime {
		t.Fatal("compose executors were not bound to the generic host handle")
	}
	if config.UIHTTPRule != runtime || config.UIHTTPRuleList != runtime || config.UIHTTPRuleDelete != runtime || config.UIHTTPBackendOffer != runtime || config.UIImageObserver != runtime || config.UIRuntimeObserver != runtime {
		t.Fatal("http.rule, catalog, image, and runtime observer were not bound to the generic host handle")
	}
	if rollout, ok := config.UIRolloutExecutor.(hostRolloutRuntime); !ok || rollout.runtime != runtime {
		t.Fatalf("rollout executor = %#v", config.UIRolloutExecutor)
	}
	store, ok := config.UIDeploymentState.(*persistedDeploymentStore)
	if !ok || store == nil || store.backend != runtime {
		t.Fatalf("deployment store = %#v", config.UIDeploymentState)
	}
}

func TestAgentExecutionRuntimeDoesNotBindControlPlaneStateHandles(t *testing.T) {
	t.Setenv(pluginsdk.EnvPluginExecutionScope, pluginsdk.HostScopeAgent)
	client := hostCallFunc(func(context.Context, pluginsdk.HostRuntimeCall, any) error {
		t.Fatal("Agent execution prepare must not read control-plane state")
		return nil
	})
	config := bindHostCapabilityClient(ControllerConfig{}, func() (hostRuntimeCaller, error) {
		return client, nil
	})
	if config.UIAppState != nil {
		t.Fatal("Agent execution face bound the control-plane app state store")
	}
	if config.UIDeploymentState != nil {
		t.Fatal("Agent execution face bound the control-plane deployment state store")
	}
	if config.UIApply == nil || config.UIBackup == nil {
		t.Fatal("Agent execution face lost execution host handles")
	}
}

func TestHostCapabilityRuntimeWiresHTTPImageAndRolloutHandles(t *testing.T) {
	t.Parallel()
	var calls []pluginsdk.HostRuntimeCall
	client := hostCallFunc(func(_ context.Context, call pluginsdk.HostRuntimeCall, target any) error {
		calls = append(calls, call)
		switch call.Operation {
		case hostHTTPRuleOperation:
			var payload map[string]any
			if err := json.Unmarshal(call.Payload, &payload); err != nil {
				return err
			}
			if payload["action"] == "create" {
				if _, exists := payload["app_id"]; exists {
					t.Fatal("http.rule create must not send app_id")
				}
				return copyHostResult(map[string]any{
					"rule_ref": "rule-media-8080", "frontend_url": "https://app.example.com",
					"backend": "http://127.0.0.1:8080", "agent_id": "agent-1",
				}, target)
			}
			if payload["action"] == "list" {
				return copyHostResult(map[string]any{"rules": []map[string]any{{
					"rule_ref": "rule-media-8080", "frontend_url": "https://app.example.com",
					"backend": "http://127.0.0.1:8080", "enabled": true,
				}}}, target)
			}
			return copyHostResult(map[string]any{"accepted": true}, target)
		case hostHTTPBackendOfferOperation:
			return copyHostResult(map[string]any{"stored": true, "count": 1}, target)
		case pluginsdk.HostRuntimePluginCall:
			request := decodePluginCallRequest(t, call)
			switch request.Name {
			case pluginCallImageName:
				payload := decodePluginCallInner(t, request)
				if payload["action"] == "list-tags" {
					return copyHostResult(map[string]any{"tags": []string{"1.27.2", "1.28.0"}}, target)
				}
				return copyHostResult(map[string]any{
					"current_digest": "sha256:current", "latest_digest": "sha256:latest",
				}, target)
			case pluginCallComposeName:
				payload := decodePluginCallInner(t, request)
				if payload["action"] == "start-instance" {
					return copyHostResult(map[string]any{"instance_id": "new"}, target)
				}
				return copyHostResult(map[string]any{"accepted": true}, target)
			default:
				t.Fatalf("unexpected plugin.call name %q", request.Name)
				return nil
			}
		default:
			t.Fatalf("unexpected host operation %q", call.Operation)
			return nil
		}
	})
	config := bindHostCapabilityClient(ControllerConfig{}, func() (hostRuntimeCaller, error) {
		return client, nil
	})
	app := App{ID: "media", AgentID: "agent-1", Image: "nginx:latest"}
	ruleContext := withHostOperationKey(context.Background(), "operation/ui-test")
	rule, err := config.UIHTTPRule.Create(ruleContext, HTTPRuleSpec{
		AppID: "media", AgentID: "agent-1", Domain: "https://app.example.com", Port: 8080,
	})
	if err != nil || rule.Backend != "http://127.0.0.1:8080" || rule.AgentID != "agent-1" || rule.Domain != "https://app.example.com" || rule.Port != 8080 {
		t.Fatalf("http rule=%#v err=%v", rule, err)
	}
	listed, err := config.UIHTTPRuleList.List(context.Background(), "agent-1")
	if err != nil || len(listed) != 1 || listed[0].Ref != "rule-media-8080" || listed[0].Port != 8080 || !listed[0].Enabled {
		t.Fatalf("http list=%#v err=%v", listed, err)
	}
	if err := config.UIHTTPBackendOffer.ReplaceHTTPBackendOffers(context.Background(), []HTTPBackendCatalogOffer{{
		ResourceID: "media", AgentID: "agent-1", Port: 8080, DisplayName: "media", Available: true,
	}}); err != nil {
		t.Fatal(err)
	}
	observed, err := config.UIImageObserver.ObserveImage(context.Background(), app)
	if err != nil || observed.CurrentDigest != "sha256:current" || observed.LatestDigest != "sha256:latest" {
		t.Fatalf("image observe=%#v err=%v", observed, err)
	}
	lister, ok := config.UIImageObserver.(ImageTagLister)
	if !ok {
		t.Fatal("image observer does not list tags")
	}
	tags, err := lister.ListImageTags(context.Background(), app)
	if err != nil || len(tags) != 2 || tags[0] != "1.27.2" || tags[1] != "1.28.0" {
		t.Fatalf("image tags=%v err=%v", tags, err)
	}
	if err := config.UIRolloutExecutor.Pull(context.Background(), 1, app); err != nil {
		t.Fatal(err)
	}
	instance, err := config.UIRolloutExecutor.Start(context.Background(), 1, app)
	if err != nil || instance != "new" {
		t.Fatalf("rollout start instance=%q err=%v", instance, err)
	}
	if err := config.UIRolloutExecutor.Ready(context.Background(), 1, app, instance); err != nil {
		t.Fatal(err)
	}
	if err := config.UIRolloutExecutor.Drain(context.Background(), 1, app, "old"); err != nil {
		t.Fatal(err)
	}
	if err := config.UIRolloutExecutor.Remove(context.Background(), 1, app, "old"); err != nil {
		t.Fatal(err)
	}
	if _, err := config.UIRolloutExecutor.Inspect(context.Background(), 1, app, "rule-media"); err != nil {
		t.Fatal(err)
	}

	if len(calls) != 11 {
		t.Fatalf("host calls = %d", len(calls))
	}
	assertNoNamedAgentHostOps(t, calls)
	if calls[0].Operation != hostHTTPRuleOperation || calls[0].OperationID != "operation/ui-test" || !strings.Contains(string(calls[0].Payload), `"agent_id":"agent-1"`) {
		t.Fatalf("http.rule call = %#v", calls[0])
	}
	if calls[1].Operation != hostHTTPRuleOperation || !strings.Contains(string(calls[1].Payload), `"action":"list"`) {
		t.Fatalf("http.rule list call = %#v", calls[1])
	}
	if calls[2].Operation != hostHTTPBackendOfferOperation || !strings.Contains(string(calls[2].Payload), `"resource_id":"media"`) {
		t.Fatalf("http.backend-offer call = %#v", calls[2])
	}
	image := decodePluginCallRequest(t, calls[3])
	if calls[3].Operation != pluginsdk.HostRuntimePluginCall || image.Name != pluginCallImageName || image.AgentID != "agent-1" {
		t.Fatalf("image plugin.call = %#v", calls[3])
	}
	tagCall := decodePluginCallRequest(t, calls[4])
	if tagCall.Name != pluginCallImageName || decodePluginCallInner(t, tagCall)["action"] != "list-tags" {
		t.Fatalf("image list-tags plugin.call = %#v", calls[4])
	}
	for index, call := range calls[5:] {
		request := decodePluginCallRequest(t, call)
		if request.Name != pluginCallComposeName {
			t.Fatalf("rollout compose call %d = %#v", index, call)
		}
		payload := decodePluginCallInner(t, request)
		if payload["agent_id"] != "agent-1" || payload["app_id"] != "media" {
			t.Fatalf("rollout compose call %d omitted agent routing: %#v", index, payload)
		}
	}
	if err := config.UIRolloutExecutor.Ready(context.Background(), 1, App{ID: "media"}, "new"); !errors.Is(err, ErrAgentOffline) {
		t.Fatalf("ready without agent_id err=%v", err)
	}
}

func TestHostCapabilityRuntimeDeletesHTTPRuleByRef(t *testing.T) {
	t.Parallel()
	var calls []pluginsdk.HostRuntimeCall
	client := hostCallFunc(func(_ context.Context, call pluginsdk.HostRuntimeCall, target any) error {
		calls = append(calls, call)
		if call.Operation != hostHTTPRuleOperation {
			t.Fatalf("unexpected host operation %q", call.Operation)
		}
		var payload map[string]any
		if err := json.Unmarshal(call.Payload, &payload); err != nil {
			return err
		}
		if payload["action"] != "delete" {
			t.Fatalf("payload=%#v", payload)
		}
		if _, exists := payload["domain"]; exists {
			t.Fatal("http.rule delete must not send domain")
		}
		if _, exists := payload["port"]; exists {
			t.Fatal("http.rule delete must not send port")
		}
		if payload["rule_ref"] != "rule-media-8080" || payload["agent_id"] != "agent-1" {
			t.Fatalf("payload=%#v", payload)
		}
		return copyHostResult(map[string]any{"accepted": true}, target)
	})
	config := bindHostCapabilityClient(ControllerConfig{}, func() (hostRuntimeCaller, error) {
		return client, nil
	})
	if err := config.UIHTTPRuleDelete.Delete(withHostOperationKey(context.Background(), "operation/ui-test"), "agent-1", "rule-media-8080"); err != nil {
		t.Fatal(err)
	}
	if len(calls) != 1 || calls[0].Operation != hostHTTPRuleOperation || calls[0].OperationID != "operation/ui-test" {
		t.Fatalf("http.rule delete call = %#v", calls)
	}
	if !strings.Contains(string(calls[0].Payload), `"action":"delete"`) || !strings.Contains(string(calls[0].Payload), `"rule_ref":"rule-media-8080"`) || !strings.Contains(string(calls[0].Payload), `"agent_id":"agent-1"`) {
		t.Fatalf("http.rule delete payload = %s", calls[0].Payload)
	}
	if err := config.UIHTTPRuleDelete.Delete(context.Background(), "", "rule-media-8080"); !errors.Is(err, ErrAgentOffline) {
		t.Fatalf("delete without agent_id err=%v", err)
	}
	if len(calls) != 1 {
		t.Fatalf("empty agent_id dispatched http.rule: %#v", calls)
	}
}

func TestHostRolloutRuntimeSkipsHTTPRuleCutoverWithoutRuleRef(t *testing.T) {
	t.Parallel()
	var calls []pluginsdk.HostRuntimeCall
	client := hostCallFunc(func(_ context.Context, call pluginsdk.HostRuntimeCall, _ any) error {
		calls = append(calls, call)
		return nil
	})
	if err := (hostRolloutRuntime{}).Cutover(context.Background(), 1, "", "new"); err != nil {
		t.Fatalf("empty rule_ref without runtime err=%v", err)
	}
	rollout := hostRolloutRuntime{runtime: newHostCapabilityRuntime(client)}
	if err := rollout.Cutover(context.Background(), 1, "", "new"); err != nil {
		t.Fatal(err)
	}
	if err := rollout.Cutover(context.Background(), 1, "   ", "new"); err != nil {
		t.Fatal(err)
	}
	if len(calls) != 0 {
		t.Fatalf("empty rule_ref dispatched http.rule: %#v", calls)
	}
	if err := rollout.Cutover(context.Background(), 1, "rule-media", "new"); err != nil {
		t.Fatal(err)
	}
	if len(calls) != 1 || calls[0].Operation != hostHTTPRuleOperation {
		t.Fatalf("cutover calls=%#v", calls)
	}
	if !strings.Contains(string(calls[0].Payload), `"rule_ref":"rule-media"`) || !strings.Contains(string(calls[0].Payload), `"action":"cutover"`) {
		t.Fatalf("cutover payload=%s", calls[0].Payload)
	}
}

func TestHostCapabilityRuntimeRemoveAppSendsImagesForReclaim(t *testing.T) {
	t.Parallel()
	var payload map[string]any
	client := hostCallFunc(func(_ context.Context, call pluginsdk.HostRuntimeCall, target any) error {
		request := decodePluginCallRequest(t, call)
		if request.Name != pluginCallComposeName {
			t.Fatalf("plugin.call = %#v", request)
		}
		payload = decodePluginCallInner(t, request)
		return copyHostResult(map[string]any{"accepted": true}, target)
	})
	app := App{ID: "media", AgentID: "agent-1", Image: "nginx:1.27", Compose: "services:\n  web:\n    image: nginx:1.27\n"}
	if err := newHostCapabilityRuntime(client).RemoveApp(context.Background(), app); err != nil {
		t.Fatal(err)
	}
	if payload["action"] != "remove" {
		t.Fatalf("payload=%#v", payload)
	}
	images, _ := payload["images"].([]any)
	if len(images) != 1 || images[0] != "nginx:1.27" {
		t.Fatalf("remove images=%#v", payload["images"])
	}
}

func TestHostRolloutRuntimeRemoveKeepsCurrentImages(t *testing.T) {
	t.Parallel()
	var payload map[string]any
	client := hostCallFunc(func(_ context.Context, call pluginsdk.HostRuntimeCall, target any) error {
		request := decodePluginCallRequest(t, call)
		payload = decodePluginCallInner(t, request)
		return copyHostResult(map[string]any{"accepted": true}, target)
	})
	app := App{ID: "media", AgentID: "agent-1", Image: "nginx:1.28", Compose: "services:\n  web:\n    image: nginx:1.28\n"}
	if err := (hostRolloutRuntime{runtime: newHostCapabilityRuntime(client)}).Remove(context.Background(), 1, app, "old"); err != nil {
		t.Fatal(err)
	}
	if payload["action"] != "remove-instance" || payload["instance_id"] != "old" {
		t.Fatalf("payload=%#v", payload)
	}
	keep, _ := payload["keep_images"].([]any)
	if len(keep) != 1 || keep[0] != "nginx:1.28" {
		t.Fatalf("keep_images=%#v", payload["keep_images"])
	}
}

func TestHostRolloutRuntimePullAndStartSendCompose(t *testing.T) {
	t.Parallel()
	var payloads []map[string]any
	client := hostCallFunc(func(_ context.Context, call pluginsdk.HostRuntimeCall, target any) error {
		request := decodePluginCallRequest(t, call)
		payload := decodePluginCallInner(t, request)
		payloads = append(payloads, payload)
		if payload["action"] == "start-instance" {
			return copyHostResult(map[string]any{"accepted": true, "instance_id": "new"}, target)
		}
		return copyHostResult(map[string]any{"accepted": true}, target)
	})
	app := App{ID: "media", AgentID: "agent-1", Image: "nginx:latest@sha256:current", Compose: "services:\n  web:\n    image: nginx:latest@sha256:current\n", Env: "DOCKER_HOST=unix:///var/run/docker.sock\n"}
	rollout := hostRolloutRuntime{runtime: newHostCapabilityRuntime(client)}
	if err := rollout.Pull(context.Background(), 1, app); err != nil {
		t.Fatal(err)
	}
	instance, err := rollout.Start(context.Background(), 1, app)
	if err != nil || instance != "new" {
		t.Fatalf("start instance=%q err=%v", instance, err)
	}
	if len(payloads) != 2 {
		t.Fatalf("payloads=%#v", payloads)
	}
	if payloads[0]["action"] != "pull" || payloads[0]["compose"] != app.Compose || payloads[0]["env"] != app.Env || payloads[0]["image"] != app.Image {
		t.Fatalf("pull payload=%#v", payloads[0])
	}
	if payloads[1]["action"] != "start-instance" || payloads[1]["compose"] != app.Compose || payloads[1]["env"] != app.Env || payloads[1]["image"] != app.Image {
		t.Fatalf("start payload=%#v", payloads[1])
	}
}

func TestHostRolloutRuntimeDrainPassesKeepImagesForReclaim(t *testing.T) {
	t.Parallel()
	var payload map[string]any
	client := hostCallFunc(func(_ context.Context, call pluginsdk.HostRuntimeCall, target any) error {
		request := decodePluginCallRequest(t, call)
		payload = decodePluginCallInner(t, request)
		return copyHostResult(map[string]any{"accepted": true}, target)
	})
	app := App{ID: "media", AgentID: "agent-1", Image: "nginx:1.28", Compose: "services:\n  web:\n    image: nginx:1.28\n"}
	if err := (hostRolloutRuntime{runtime: newHostCapabilityRuntime(client)}).Drain(context.Background(), 1, app, "old"); err != nil {
		t.Fatal(err)
	}
	if payload["action"] != "drain" || payload["instance_id"] != "old" {
		t.Fatalf("payload=%#v", payload)
	}
	keep, _ := payload["keep_images"].([]any)
	if len(keep) != 1 || keep[0] != "nginx:1.28" {
		t.Fatalf("keep_images=%#v", payload["keep_images"])
	}
}

func TestHostCapabilityRuntimeDiskCleanupPreviewCancelAndPrune(t *testing.T) {
	t.Parallel()
	var payloads []map[string]any
	client := hostCallFunc(func(_ context.Context, call pluginsdk.HostRuntimeCall, target any) error {
		request := decodePluginCallRequest(t, call)
		if request.Name != pluginCallImageName {
			t.Fatalf("plugin.call = %#v", request)
		}
		payload := decodePluginCallInner(t, request)
		payloads = append(payloads, payload)
		action, _ := payload["action"].(string)
		confirm, _ := payload["confirm"].(bool)
		if action == "preview" {
			return copyHostResult(map[string]any{
				"accepted": true, "preview": true, "empty": false, "status": "success",
				"images": "SIZE 1.2GB\nRECLAIMABLE 12MB", "images_status": "success",
				"builder_cache": "SIZE 4MB\nRECLAIMABLE 4MB", "builder_cache_status": "success",
			}, target)
		}
		if action == "prune" && !confirm {
			return copyHostResult(map[string]any{"accepted": true, "unchanged": true, "empty": true}, target)
		}
		if action == "prune" && confirm {
			return copyHostResult(map[string]any{
				"accepted": true, "preview": false, "empty": false, "status": "success",
				"images": "Deleted Images:\nuntagged: nginx:old", "images_status": "success",
				"builder_cache": "Total: 4MB", "builder_cache_status": "success",
			}, target)
		}
		t.Fatalf("unexpected disk cleanup payload %#v", payload)
		return nil
	})
	runtime := newHostCapabilityRuntime(client)
	preview, err := runtime.PreviewDiskCleanup(context.Background(), "agent-1")
	if err != nil || !preview.Preview || preview.Empty || preview.Images == "" || preview.BuilderCache == "" || preview.Status != "success" {
		t.Fatalf("preview=%#v err=%v", preview, err)
	}
	canceled, err := runtime.ApplyDiskCleanup(context.Background(), "agent-1", false)
	if err != nil || !canceled.Unchanged || canceled.Preview {
		t.Fatalf("cancel=%#v err=%v", canceled, err)
	}
	applied, err := runtime.ApplyDiskCleanup(context.Background(), "agent-1", true)
	if err != nil || applied.Unchanged || applied.Empty || applied.Images == "" || applied.Status != "success" || applied.ImagesStatus != "success" || applied.BuilderCacheStatus != "success" {
		t.Fatalf("confirm=%#v err=%v", applied, err)
	}
	if len(payloads) != 3 {
		t.Fatalf("payloads=%#v", payloads)
	}
	if payloads[0]["action"] != "preview" {
		t.Fatalf("preview payload=%#v", payloads[0])
	}
	if payloads[1]["action"] != "prune" || payloads[1]["confirm"] != false {
		t.Fatalf("cancel payload=%#v", payloads[1])
	}
	if payloads[2]["action"] != "prune" || payloads[2]["confirm"] != true {
		t.Fatalf("confirm payload=%#v", payloads[2])
	}
	if _, err := runtime.PreviewDiskCleanup(context.Background(), ""); !errors.Is(err, ErrAgentOffline) {
		t.Fatalf("missing agent err=%v", err)
	}

	t.Run("preview-docker-unavailable-is-not-typed-handle-loss", func(t *testing.T) {
		t.Parallel()
		client := hostCallFunc(func(_ context.Context, call pluginsdk.HostRuntimeCall, target any) error {
			request := decodePluginCallRequest(t, call)
			if request.Name != pluginCallImageName {
				t.Fatalf("plugin.call = %#v", request)
			}
			return copyHostResult(map[string]any{
				"accepted": true, "preview": true, "empty": false, "status": "failed",
				"failure_kind": diskCleanupFailureDockerUnavailable,
				"images":       "Cannot connect to the Docker daemon", "images_status": "failed",
				"builder_cache": "Cannot connect to the Docker daemon", "builder_cache_status": "failed",
			}, target)
		})
		report, err := newHostCapabilityRuntime(client).PreviewDiskCleanup(context.Background(), "agent-1")
		if err != nil {
			t.Fatalf("docker-unavailable wrapped as %v", err)
		}
		if errors.Is(err, ErrTypedHandlesUnavailable) || report.FailureKind != diskCleanupFailureDockerUnavailable || report.Status != diskCleanupStatusFailed {
			t.Fatalf("docker-unavailable report=%#v err=%v", report, err)
		}
		if report.FailureKind == diskCleanupUnavailableMessage {
			t.Fatal("docker-unavailable reused diskCleanupUnavailableMessage")
		}
	})

	t.Run("preview-readonly-stats-is-not-typed-handle-loss", func(t *testing.T) {
		t.Parallel()
		client := hostCallFunc(func(_ context.Context, call pluginsdk.HostRuntimeCall, target any) error {
			request := decodePluginCallRequest(t, call)
			if request.Name != pluginCallImageName {
				t.Fatalf("plugin.call = %#v", request)
			}
			return copyHostResult(map[string]any{
				"accepted": true, "preview": true, "empty": false, "status": "failed",
				"failure_kind": diskCleanupFailureReadonlyStats,
				"images":       "permission denied", "images_status": "failed",
				"builder_cache": "permission denied", "builder_cache_status": "failed",
			}, target)
		})
		report, err := newHostCapabilityRuntime(client).PreviewDiskCleanup(context.Background(), "agent-1")
		if err != nil {
			t.Fatalf("readonly-stats wrapped as %v", err)
		}
		if errors.Is(err, ErrTypedHandlesUnavailable) || report.FailureKind != diskCleanupFailureReadonlyStats || report.Status != diskCleanupStatusFailed {
			t.Fatalf("readonly-stats report=%#v err=%v", report, err)
		}
		if report.FailureKind == diskCleanupFailureDockerUnavailable || report.FailureKind == diskCleanupUnavailableMessage {
			t.Fatal("readonly-stats reused another public failure class")
		}
	})

	t.Run("preview-transport-error-is-typed-handle-unavailable", func(t *testing.T) {
		t.Parallel()
		client := hostCallFunc(func(context.Context, pluginsdk.HostRuntimeCall, any) error {
			return errors.New("plugin.call transport lost")
		})
		_, err := newHostCapabilityRuntime(client).PreviewDiskCleanup(context.Background(), "agent-1")
		if !errors.Is(err, ErrTypedHandlesUnavailable) {
			t.Fatalf("transport err=%v", err)
		}
		if publicAppActionError(err, "disk-cleanup") != diskCleanupUnavailableMessage {
			t.Fatalf("transport public=%q", publicAppActionError(err, "disk-cleanup"))
		}
	})
}

func decodePluginCallRequest(t *testing.T, call pluginsdk.HostRuntimeCall) pluginsdk.PluginCallRequest {
	t.Helper()
	if call.Operation != pluginsdk.HostRuntimePluginCall {
		t.Fatalf("host operation = %q want %q", call.Operation, pluginsdk.HostRuntimePluginCall)
	}
	var request pluginsdk.PluginCallRequest
	if err := json.Unmarshal(call.Payload, &request); err != nil {
		t.Fatalf("plugin.call envelope: %v payload=%s", err, call.Payload)
	}
	return request
}

func decodePluginCallInner(t *testing.T, request pluginsdk.PluginCallRequest) map[string]any {
	t.Helper()
	var payload map[string]any
	if len(request.Payload) == 0 {
		return payload
	}
	if err := json.Unmarshal(request.Payload, &payload); err != nil {
		t.Fatalf("plugin.call payload: %v", err)
	}
	return payload
}

func filesContentField(t *testing.T, payload map[string]any) string {
	t.Helper()
	raw, ok := payload["content"].(string)
	if !ok {
		t.Fatalf("content=%#v", payload["content"])
	}
	decoded, err := base64.StdEncoding.DecodeString(raw)
	if err != nil {
		t.Fatalf("content base64: %v value=%q", err, raw)
	}
	return string(decoded)
}

func assertNoNamedAgentHostOps(t *testing.T, calls []pluginsdk.HostRuntimeCall) {
	t.Helper()
	for _, call := range calls {
		switch call.Operation {
		case "agent.engine.report", "agent.compose", "agent.image":
			t.Fatalf("production still emits %q: %#v", call.Operation, call)
		case pluginsdk.HostRuntimePluginCall, pluginsdk.HostRuntimeHTTPRule, hostHTTPBackendOfferOperation:
		default:
			t.Fatalf("unexpected host operation %q", call.Operation)
		}
	}
}

func copyHostResult(value, target any) error {
	if target == nil {
		return nil
	}
	encoded, err := json.Marshal(value)
	if err != nil {
		return err
	}
	return json.Unmarshal(encoded, target)
}

func TestHostCapabilityRuntimePreservesClosedBackupStagesAcrossRPC(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name           string
		rpcName        string
		rawErr         error
		action         string
		wantStatus     int
		wantMessageSub string
	}{
		{
			name:           "s3 credentials rejected",
			rpcName:        pluginCallBackupS3Name,
			rawErr:         errors.New("plugin.call failed: backup-s3 test failed: credentials were rejected; echo SECRET_TOKEN"),
			action:         "backup-test",
			wantStatus:     502,
			wantMessageSub: "S3 凭证被拒绝",
		},
		{
			name:           "s3 credentials secret invalid not mangled",
			rpcName:        pluginCallBackupS3Name,
			rawErr:         errors.New("backup-s3 test failed: credentials secret is invalid"),
			action:         "backup-test",
			wantStatus:     502,
			wantMessageSub: "S3 凭证读取失败",
		},
		{
			name:           "s3 bucket missing",
			rpcName:        pluginCallBackupS3Name,
			rawErr:         errors.New("backup-s3 test failed: destination bucket was not found"),
			action:         "backup-test",
			wantStatus:     502,
			wantMessageSub: "目标 Bucket 不存在",
		},
		{
			name:           "s3 access denied",
			rpcName:        pluginCallBackupS3Name,
			rawErr:         errors.New("backup-s3 sync failed: access was denied"),
			action:         "backup-sync",
			wantStatus:     502,
			wantMessageSub: "S3 访问被拒绝",
		},
		{
			name:           "s3 endpoint unreachable",
			rpcName:        pluginCallBackupS3Name,
			rawErr:         errors.New("backup-s3 upload failed: endpoint is unreachable"),
			action:         "backup-run",
			wantStatus:     502,
			wantMessageSub: "无法连接到 S3 端点",
		},
		{
			name:           "s3 timeout",
			rpcName:        pluginCallBackupS3Name,
			rawErr:         errors.New("backup-s3 sync failed: operation timed out"),
			action:         "backup-sync",
			wantStatus:     502,
			wantMessageSub: "S3 操作超时",
		},
		{
			name:           "restore missing remote s3 object",
			rpcName:        pluginCallBackupRestoreName,
			rawErr:         errors.New("backup-restore failed: artifact could not be retrieved: backup-s3 download failed: object was not found"),
			action:         "backup-restore",
			wantStatus:     502,
			wantMessageSub: "远端 S3 备份对象不存在",
		},
		{
			name:           "restore corrupt artifact",
			rpcName:        pluginCallBackupRestoreName,
			rawErr:         errors.New("backup-restore failed: artifact is corrupt"),
			action:         "backup-restore",
			wantStatus:     502,
			wantMessageSub: "备份归档文件已损坏",
		},
		{
			name:           "restore checksum mismatch",
			rpcName:        pluginCallBackupRestoreName,
			rawErr:         errors.New("backup-restore failed: artifact does not match its record"),
			action:         "backup-restore",
			wantStatus:     502,
			wantMessageSub: "备份产物校验失败",
		},
		{
			name:           "restore volume failure",
			rpcName:        pluginCallBackupRestoreName,
			rawErr:         errors.New("backup-restore failed: volume could not be restored (appdata)"),
			action:         "backup-restore",
			wantStatus:     502,
			wantMessageSub: "目标节点恢复命名卷失败",
		},
		{
			name:           "pack artifact failure",
			rpcName:        pluginCallBackupPackName,
			rawErr:         errors.New("backup pack failed: artifact could not be created"),
			action:         "backup-run",
			wantStatus:     502,
			wantMessageSub: "生成备份归档文件失败",
		},
		{
			name:           "genuine transport unavailability keeps 503",
			rpcName:        pluginCallBackupS3Name,
			rawErr:         errors.New("agent tunnel disconnected unexpectedly"),
			action:         "backup-test",
			wantStatus:     503,
			wantMessageSub: "S3 仓库连接测试失败",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			runtime := newHostCapabilityRuntime(hostCallFunc(func(context.Context, pluginsdk.HostRuntimeCall, any) error {
				return tc.rawErr
			}))
			err := runtime.pluginCall(context.Background(), "agent-1", tc.rpcName, map[string]any{"action": "test"}, nil)
			if err == nil {
				t.Fatal("expected error")
			}
			if strings.Contains(err.Error(), "SECRET_TOKEN") {
				t.Fatalf("raw secret text leaked into error: %v", err)
			}
			if gotStatus := backupErrorStatus(err); gotStatus != tc.wantStatus {
				t.Fatalf("backupErrorStatus(%v) = %d want %d", err, gotStatus, tc.wantStatus)
			}
			msg := publicAppActionError(err, tc.action)
			if !strings.Contains(msg, tc.wantMessageSub) || strings.Contains(msg, "SECRET_TOKEN") {
				t.Fatalf("publicAppActionError(%v, %q) = %q want substring %q", err, tc.action, msg, tc.wantMessageSub)
			}
		})
	}
}

func TestHostCapabilityRuntimeReadLogsSnapshotExemptsLogsValueAndPreservesTruncated(t *testing.T) {
	t.Parallel()
	var seenAction, seenService string
	client := hostCallFunc(func(_ context.Context, call pluginsdk.HostRuntimeCall, target any) error {
		var envelope struct {
			Name    string          `json:"name"`
			Payload json.RawMessage `json:"payload"`
		}
		if err := json.Unmarshal(call.Payload, &envelope); err != nil {
			t.Fatal(err)
		}
		var inner map[string]any
		if err := json.Unmarshal(envelope.Payload, &inner); err != nil {
			t.Fatal(err)
		}
		seenAction, _ = inner["action"].(string)
		seenService, _ = inner["service"].(string)
		return copyHostResult(map[string]any{
			"logs":      "web-1 | error connecting to unix:///var/run/docker.sock\n",
			"truncated": true,
		}, target)
	})
	runtime := newHostCapabilityRuntime(client)
	snapshot, err := runtime.ReadLogsSnapshot(context.Background(), App{ID: "media", AgentID: "agent-1"}, "")
	if err != nil {
		t.Fatalf("ReadLogsSnapshot failed when logs contained docker.sock: %v", err)
	}
	if seenAction != "logs" || seenService != "" || !snapshot.Truncated || !strings.Contains(snapshot.Logs, "docker.sock") {
		t.Fatalf("snapshot=%+v action=%q service=%q", snapshot, seenAction, seenService)
	}

	// Non-log local Docker socket routing keys must still fail closed.
	blocked := newHostCapabilityRuntime(hostCallFunc(func(_ context.Context, _ pluginsdk.HostRuntimeCall, target any) error {
		return copyHostResult(map[string]any{
			"logs":          "ok",
			"docker_socket": "/var/run/docker.sock",
		}, target)
	}))
	if _, err := blocked.ReadLogsSnapshot(context.Background(), App{ID: "media", AgentID: "agent-1"}, "web"); !errors.Is(err, ErrTypedHandlesUnavailable) {
		t.Fatalf("docker_socket handle in logs response was not rejected: %v", err)
	}
}

func TestHostCapabilityRuntimeObserveAppRuntimeSendsRuntimeStatusAction(t *testing.T) {
	t.Parallel()
	var seen map[string]any
	client := hostCallFunc(func(_ context.Context, call pluginsdk.HostRuntimeCall, target any) error {
		var envelope struct {
			AgentID string          `json:"agent_id"`
			Name    string          `json:"name"`
			Payload json.RawMessage `json:"payload"`
		}
		if err := json.Unmarshal(call.Payload, &envelope); err != nil {
			t.Fatal(err)
		}
		if envelope.Name != pluginCallComposeName || envelope.AgentID != "agent-1" {
			t.Fatalf("unexpected envelope: %+v", envelope)
		}
		if err := json.Unmarshal(envelope.Payload, &seen); err != nil {
			t.Fatal(err)
		}
		return copyHostResult(AppRuntimeObservation{
			Services: []ServiceRuntimeStatus{
				{Service: "web", State: RuntimeStateRunning, Health: "healthy", Status: "Up 5m (healthy)"},
				{Service: "db", State: RuntimeStateExited, ExitCode: 137, Status: "Exited (137) 1m ago"},
			},
		}, target)
	})
	runtime := newHostCapabilityRuntime(client)
	app := App{
		ID:      "stack",
		AgentID: "agent-1",
		Compose: "services:\n  web:\n    image: nginx:1.27\n  db:\n    image: postgres:16\n",
	}
	obs, err := runtime.ObserveAppRuntime(context.Background(), app)
	if err != nil {
		t.Fatalf("ObserveAppRuntime err=%v", err)
	}
	if seen["action"] != "runtime-status" || len(obs.Services) != 2 || obs.Services[1].ExitCode != 137 {
		t.Fatalf("seen=%#v obs=%+v", seen, obs)
	}
}

func TestHostCapabilityRuntimeObserveAppsRuntimeBatchSendsSingleRPCAndFallsBack(t *testing.T) {
	t.Parallel()
	var (
		batchCalls int
		seenAction string
	)
	client := hostCallFunc(func(_ context.Context, call pluginsdk.HostRuntimeCall, target any) error {
		batchCalls++
		var envelope struct {
			AgentID string          `json:"agent_id"`
			Name    string          `json:"name"`
			Payload json.RawMessage `json:"payload"`
		}
		if err := json.Unmarshal(call.Payload, &envelope); err != nil {
			t.Fatal(err)
		}
		var body composeCallRequest
		if err := json.Unmarshal(envelope.Payload, &body); err != nil {
			t.Fatal(err)
		}
		seenAction = body.Action
		return copyHostResult(AppRuntimeBatchObservation{
			Apps: map[string]AppRuntimeObservation{
				"app-1": {Services: []ServiceRuntimeStatus{{Service: "web", State: RuntimeStateRunning}}},
				"app-2": {Services: []ServiceRuntimeStatus{{Service: "db", State: RuntimeStateRunning}}},
			},
		}, target)
	})
	runtime := newHostCapabilityRuntime(client)
	apps := []App{
		{ID: "app-1", AgentID: "agent-1", Compose: "services:\n  web:\n    image: nginx:1.27\n"},
		{ID: "app-2", AgentID: "agent-1", Compose: "services:\n  db:\n    image: postgres:16\n"},
	}
	got, err := runtime.ObserveAppsRuntimeBatch(context.Background(), "agent-1", apps)
	if err != nil {
		t.Fatalf("ObserveAppsRuntimeBatch err=%v", err)
	}
	if batchCalls != 1 || seenAction != "runtime-status-batch" || len(got) != 2 {
		t.Fatalf("batchCalls=%d action=%q got=%+v", batchCalls, seenAction, got)
	}

	// Older agent fallback: unknown runtime-status-batch falls back to per-app runtime-status.
	var actions []string
	fallbackClient := hostCallFunc(func(_ context.Context, call pluginsdk.HostRuntimeCall, target any) error {
		var envelope struct {
			Payload json.RawMessage `json:"payload"`
		}
		if err := json.Unmarshal(call.Payload, &envelope); err != nil {
			t.Fatal(err)
		}
		var body composeCallRequest
		if err := json.Unmarshal(envelope.Payload, &body); err != nil {
			t.Fatal(err)
		}
		actions = append(actions, body.Action)
		if body.Action == "runtime-status-batch" {
			return errors.New(`compose action "runtime-status-batch" is unknown`)
		}
		return copyHostResult(AppRuntimeObservation{
			Services: []ServiceRuntimeStatus{{Service: body.Services[0], State: RuntimeStateRunning}},
		}, target)
	})
	fallbackRuntime := newHostCapabilityRuntime(fallbackClient)
	got, err = fallbackRuntime.ObserveAppsRuntimeBatch(context.Background(), "agent-1", apps)
	if err != nil {
		t.Fatalf("fallback ObserveAppsRuntimeBatch err=%v", err)
	}
	if len(actions) != 3 || actions[0] != "runtime-status-batch" || actions[1] != "runtime-status" || len(got) != 2 {
		t.Fatalf("actions=%v got=%+v", actions, got)
	}
}

func TestHostCapabilityRuntimeBatchFallbackIsolatesPerAppErrorAndPreservesDeadlineExceeded(t *testing.T) {
	t.Parallel()
	apps := []App{
		{ID: "app-1", AgentID: "agent-1", Compose: "services:\n  web:\n    image: nginx:1.27\n"},
		{ID: "app-2", AgentID: "agent-1", Compose: "services:\n  broken:\n    image: nginx:1.27\n"},
		{ID: "app-3", AgentID: "agent-1", Compose: "services:\n  db:\n    image: postgres:16\n"},
	}

	// 1. Scrubbed host error on runtime-status-batch triggers canary + per-app fallback,
	//    and a failure in app-2 does NOT poison healthy sibling apps app-1 and app-3.
	scrubbedClient := hostCallFunc(func(_ context.Context, call pluginsdk.HostRuntimeCall, target any) error {
		var envelope struct {
			Payload json.RawMessage `json:"payload"`
		}
		if err := json.Unmarshal(call.Payload, &envelope); err != nil {
			t.Fatal(err)
		}
		var body composeCallRequest
		if err := json.Unmarshal(envelope.Payload, &body); err != nil {
			t.Fatal(err)
		}
		if body.Action == "runtime-status-batch" {
			return errors.New("UNAVAILABLE: host resource operation failed")
		}
		if body.AppID == "app-2" {
			return errors.New("compose runtime-status failed")
		}
		return copyHostResult(AppRuntimeObservation{
			Services: []ServiceRuntimeStatus{{Service: body.Services[0], State: RuntimeStateRunning}},
		}, target)
	})
	runtime := newHostCapabilityRuntime(scrubbedClient)
	got, err := runtime.ObserveAppsRuntimeBatch(context.Background(), "agent-1", apps)
	if err != nil {
		t.Fatalf("per-app failure poisoned fallback batch: %v", err)
	}
	if got["app-1"].Error != "" || got["app-1"].Services[0].State != RuntimeStateRunning {
		t.Fatalf("app-1 expected healthy, got %+v", got["app-1"])
	}
	if got["app-3"].Error != "" || got["app-3"].Services[0].State != RuntimeStateRunning {
		t.Fatalf("app-3 expected healthy, got %+v", got["app-3"])
	}
	if got["app-2"].Error == "" {
		t.Fatalf("app-2 expected isolated per-app error, got %+v", got["app-2"])
	}

	// 2. Timeout inside host client.Call preserves context.DeadlineExceeded before safeFailure
	//    so publicRuntimeProbeError surfaces accurate timeout messaging.
	timeoutClient := hostCallFunc(func(_ context.Context, _ pluginsdk.HostRuntimeCall, _ any) error {
		return context.DeadlineExceeded
	})
	timeoutRuntime := newHostCapabilityRuntime(timeoutClient)
	if _, err := timeoutRuntime.ObserveAppsRuntimeBatch(context.Background(), "agent-1", apps); !errors.Is(err, context.DeadlineExceeded) || !errors.Is(err, ErrTypedHandlesUnavailable) {
		t.Fatalf("expected wrapped DeadlineExceeded + ErrTypedHandlesUnavailable, got %v", err)
	} else if msg := publicRuntimeProbeError(err); !strings.Contains(msg, "超时") {
		t.Fatalf("expected timeout probe message, got %q", msg)
	}
	if _, err := timeoutRuntime.ObserveAppRuntime(context.Background(), apps[0]); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("ObserveAppRuntime lost DeadlineExceeded: %v", err)
	}
	if err := callHostWithOperation(context.Background(), timeoutClient, "state.get", "", map[string]any{"key": "apps"}, nil); !errors.Is(err, context.DeadlineExceeded) || !errors.Is(err, ErrTypedHandlesUnavailable) {
		t.Fatalf("callHostWithOperation lost DeadlineExceeded: %v", err)
	}
}

func TestCachedResourceSnapshotRetriesBeforeAcceptingDiskOnlyFallback(t *testing.T) {
	for _, failures := range []int{1, 2} {
		t.Run(fmt.Sprintf("failures=%d", failures), func(t *testing.T) {
			ctrl, err := NewController(ControllerConfig{})
			if err != nil {
				t.Fatal(err)
			}
			ctrl.auxCaches().resourcesCache.retryDelay = time.Millisecond
			var attempts int
			rt := newHostCapabilityRuntime(hostCallFunc(func(_ context.Context, call pluginsdk.HostRuntimeCall, target any) error {
				req := decodePluginCallRequest(t, call)
				switch decodePluginCallInner(t, req)["action"] {
				case "resources-snapshot":
					attempts++
					if attempts <= failures {
						return errors.New("UNAVAILABLE: host resource operation failed")
					}
					return copyHostResult(NodeResourcesSnapshot{
						Supported: true, DetailsSupported: true,
						Images: []NodeImageItem{{ID: "img1"}},
					}, target)
				case "preview":
					return copyHostResult(DiskCleanupReport{
						Status: diskCleanupStatusSuccess,
						Usage:  &DiskCleanupUsage{Images: &DiskUsageCategory{Total: 56}},
					}, target)
				default:
					return errors.New("unexpected action")
				}
			}))
			read := func(force bool) NodeResourcesSnapshot {
				snap, err := ctrl.ObserveNodeResourcesCached(context.Background(), rt, "agent-1", force)
				if err != nil {
					t.Fatal(err)
				}
				return snap
			}
			snap := read(false)
			if attempts != 2 {
				t.Fatalf("expected one retry of the details RPC, got %d attempts", attempts)
			}
			if failures == 2 {
				if snap.DetailsSupported || snap.UnsupportedReason != "details_unavailable" || snap.DiskUsage == nil || snap.DiskUsage.Images == nil || snap.DiskUsage.Images.Total != 56 {
					t.Fatalf("expected disk overview without a version diagnosis: %+v", snap)
				}
				if cached := read(false); cached.UnsupportedReason != "details_unavailable" || attempts != 2 {
					t.Fatalf("failure cache missed: %+v, attempts=%d", cached, attempts)
				}
				snap = read(true)
			}
			if !snap.DetailsSupported || len(snap.Images) != 1 || snap.UnsupportedReason != "" {
				t.Fatalf("expected recovered details: %+v", snap)
			}
			if cached := read(false); !cached.DetailsSupported || attempts != failures+1 {
				t.Fatalf("recovered details not cached: %+v, attempts=%d", cached, attempts)
			}
		})
	}
}

func TestHostCapabilityRuntimeV050CapabilitiesAndLegacyDegradation(t *testing.T) {
	t.Parallel()

	app := App{
		ID:      "stack",
		AgentID: "agent-1",
		Compose: "services:\n  web:\n    image: nginx:1.27\n  db:\n    image: postgres:16\n",
	}

	t.Run("legacy v0.4.0 Agent degrades cleanly with supported=false across all new handles", func(t *testing.T) {
		t.Parallel()
		legacyClient := hostCallFunc(func(_ context.Context, call pluginsdk.HostRuntimeCall, target any) error {
			req := decodePluginCallRequest(t, call)
			inner := decodePluginCallInner(t, req)
			action, _ := inner["action"].(string)
			switch req.Name {
			case pluginCallComposeName:
				if action == "logs" {
					// v0.4.0 Agent ignores tail/since/timestamps/color and returns legacy shape without options_supported.
					return copyHostResult(map[string]any{"logs": "legacy output\n", "truncated": false}, target)
				}
				return fmt.Errorf("compose action %q is unknown", action)
			case pluginCallImageName:
				if action == "preview" {
					return copyHostResult(DiskCleanupReport{
						Accepted: true,
						Preview:  true,
						Status:   diskCleanupStatusSuccess,
						Usage: &DiskCleanupUsage{
							Images: &DiskUsageCategory{Total: 3, Active: 1, Size: "300MB", Reclaimable: "100MB"},
						},
					}, target)
				}
				return fmt.Errorf("image action %q is unknown", action)
			default:
				return fmt.Errorf("plugin call name %q is unknown", req.Name)
			}
		})
		rt := newHostCapabilityRuntime(legacyClient)

		svcRes, err := rt.ServiceAction(context.Background(), app, "web", ServiceActionRestart)
		if err != nil || svcRes.Accepted || svcRes.Supported || svcRes.UnsupportedReason != "legacy_agent" {
			t.Fatalf("legacy ServiceAction = %+v, err=%v", svcRes, err)
		}

		logRes, err := rt.ReadLogsWithOptions(context.Background(), app, LogReadOptions{Service: "web", Tail: 100, Since: "1h", Timestamps: true, Color: true})
		if err != nil || logRes.OptionsSupported || !logRes.LegacyFallback || logRes.Logs != "legacy output\n" {
			t.Fatalf("legacy ReadLogsWithOptions = %+v, err=%v", logRes, err)
		}

		statsRes, err := rt.ObserveNodeStatsBatch(context.Background(), "agent-1", []App{app})
		if err != nil || statsRes.Supported || statsRes.Available || statsRes.UnsupportedReason != "legacy_agent" {
			t.Fatalf("legacy ObserveNodeStatsBatch = %+v, err=%v", statsRes, err)
		}

		inspectRes, err := rt.InspectServiceContainers(context.Background(), app, "web")
		if err != nil || inspectRes.Supported || inspectRes.UnsupportedReason != "legacy_agent" {
			t.Fatalf("legacy InspectServiceContainers = %+v, err=%v", inspectRes, err)
		}

		// Legacy ObserveNodeResources falls back to PreviewDiskCleanup so 4-category df stays available!
		resSnap, err := rt.ObserveNodeResources(context.Background(), "agent-1")
		if err != nil || !resSnap.Supported || resSnap.DetailsSupported || resSnap.UnsupportedReason != "legacy_agent" || resSnap.DiskUsage == nil || resSnap.DiskUsage.Images == nil {
			t.Fatalf("legacy ObserveNodeResources = %+v, err=%v", resSnap, err)
		}

		rmRes, err := rt.RemoveUnusedImage(context.Background(), "agent-1", "redis:7")
		if err != nil || rmRes.Accepted || rmRes.Supported || rmRes.UnsupportedReason != "legacy_agent" {
			t.Fatalf("legacy RemoveUnusedImage = %+v, err=%v", rmRes, err)
		}

		unmanagedRes, err := rt.DiscoverUnmanagedContainers(context.Background(), "agent-1", []string{"stack"})
		if err != nil || unmanagedRes.Supported || unmanagedRes.UnsupportedReason != "legacy_agent" {
			t.Fatalf("legacy DiscoverUnmanagedContainers = %+v, err=%v", unmanagedRes, err)
		}

		stopRes, err := rt.StopContainers(context.Background(), "agent-1", []string{"0123456789abcdef"})
		if err != nil || stopRes.Accepted || stopRes.Supported || stopRes.UnsupportedReason != "legacy_agent" {
			t.Fatalf("legacy StopContainers = %+v, err=%v", stopRes, err)
		}
	})

	t.Run("inspect allows docker.sock bind mounts while blocking docker_socket routing and scrubbing secrets", func(t *testing.T) {
		t.Parallel()
		client := hostCallFunc(func(_ context.Context, _ pluginsdk.HostRuntimeCall, target any) error {
			return copyHostResult(ContainerInspectResult{
				Supported: true,
				Containers: []ScrubbedContainerInspect{{
					ID:      "0123456789abcdef",
					Name:    "/portainer",
					Image:   "portainer/portainer-ce:latest",
					EnvKeys: []string{"ADMIN_PASSWORD=leaked_value", "TZ"},
					Mounts: []ScrubbedContainerMount{{
						Type:        "bind",
						Source:      "/var/run/docker.sock",
						Destination: "/var/run/docker.sock",
						RW:          true,
					}},
				}},
			}, target)
		})
		rt := newHostCapabilityRuntime(client)
		res, err := rt.InspectContainersByID(context.Background(), "agent-1", []string{"0123456789abcdef"})
		if err != nil {
			t.Fatalf("InspectContainersByID failed on docker.sock mount: %v", err)
		}
		if !res.Supported || len(res.Containers) != 1 || len(res.Containers[0].Mounts) != 1 {
			t.Fatalf("unexpected inspect result: %+v", res)
		}
		// Control plane double-scrubs EnvKeys so leaked_value is stripped.
		for _, k := range res.Containers[0].EnvKeys {
			if strings.Contains(k, "leaked_value") || strings.Contains(k, "=") {
				t.Fatalf("control plane failed to scrub env key: %q", k)
			}
		}

		// A rogue host injecting docker_socket routing metadata MUST still be rejected fail-closed!
		rogue := newHostCapabilityRuntime(hostCallFunc(func(_ context.Context, _ pluginsdk.HostRuntimeCall, target any) error {
			return copyHostResult(map[string]any{
				"supported":     true,
				"docker_socket": "/var/run/docker.sock",
			}, target)
		}))
		if _, err := rogue.InspectContainersByID(context.Background(), "agent-1", []string{"0123456789abcdef"}); !errors.Is(err, ErrTypedHandlesUnavailable) {
			t.Fatalf("rogue docker_socket response was not rejected: %v", err)
		}
	})

	t.Run("inspect allows docker.sock and unix:// inside health_log while keeping top-level routing blocked", func(t *testing.T) {
		t.Parallel()
		client := hostCallFunc(func(_ context.Context, _ pluginsdk.HostRuntimeCall, target any) error {
			return copyHostResult(ContainerInspectResult{
				Supported: true,
				Containers: []ScrubbedContainerInspect{{
					ID:     "0123456789abcdef",
					Name:   "/health-probe",
					Image:  "curlimages/curl:8.10.1",
					Health: "unhealthy",
					HealthLog: []ScrubbedHealthLogEntry{{
						ExitCode: 7,
						Output:   "curl: failed to connect to unix:///var/run/docker.sock token=supersecretvalue",
					}},
				}},
			}, target)
		})
		rt := newHostCapabilityRuntime(client)
		res, err := rt.InspectContainersByID(context.Background(), "agent-1", []string{"0123456789abcdef"})
		if err != nil {
			t.Fatalf("InspectContainersByID failed on docker.sock/unix:// in health_log: %v", err)
		}
		if !res.Supported || len(res.Containers) != 1 || len(res.Containers[0].HealthLog) != 1 {
			t.Fatalf("unexpected inspect result: %+v", res)
		}
		gotOut := res.Containers[0].HealthLog[0].Output
		if !strings.Contains(gotOut, "unix:///var/run/docker.sock") {
			t.Fatalf("expected health_log output preserved, got %q", gotOut)
		}
		if strings.Contains(gotOut, "supersecretvalue") {
			t.Fatalf("expected secret in health_log output scrubbed, got %q", gotOut)
		}

		// Top-level routing fields containing unix:// or docker.sock must remain rejected.
		rogue := newHostCapabilityRuntime(hostCallFunc(func(_ context.Context, _ pluginsdk.HostRuntimeCall, target any) error {
			return copyHostResult(map[string]any{
				"supported":   true,
				"docker_host": "unix:///var/run/docker.sock",
				"containers":  []any{},
			}, target)
		}))
		if _, err := rogue.InspectContainersByID(context.Background(), "agent-1", []string{"0123456789abcdef"}); !errors.Is(err, ErrTypedHandlesUnavailable) {
			t.Fatalf("top-level docker_host routing field was not rejected: %v", err)
		}
	})

	t.Run("ObserveNodeResources falls back to PreviewDiskCleanup on host-scrubbed UNAVAILABLE error", func(t *testing.T) {
		t.Parallel()
		var actions []string
		scrubbedClient := hostCallFunc(func(_ context.Context, call pluginsdk.HostRuntimeCall, target any) error {
			req := decodePluginCallRequest(t, call)
			if req.Name != pluginCallImageName {
				t.Fatalf("unexpected plugin call name %q", req.Name)
			}
			inner := decodePluginCallInner(t, req)
			action, _ := inner["action"].(string)
			actions = append(actions, action)
			if action == "resources-snapshot" {
				return errors.New("UNAVAILABLE: host resource operation failed")
			}
			if action == "preview" {
				return copyHostResult(DiskCleanupReport{
					Accepted: true,
					Preview:  true,
					Status:   diskCleanupStatusSuccess,
					Usage: &DiskCleanupUsage{
						Images: &DiskUsageCategory{Total: 4, Active: 2, Size: "420MB", Reclaimable: "150MB"},
					},
				}, target)
			}
			t.Fatalf("unexpected image action %q", action)
			return nil
		})
		rt := newHostCapabilityRuntime(scrubbedClient)
		// Tight deadline (<4s) skips the 500ms transient retry so test runs fast while ctx.Err() remains nil.
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		snap, err := rt.ObserveNodeResources(ctx, "agent-1")
		if err != nil {
			t.Fatalf("ObserveNodeResources scrubbed fallback err=%v", err)
		}
		if !snap.Supported || snap.DetailsSupported || snap.UnsupportedReason != "details_unavailable" {
			t.Fatalf("unexpected fallback snapshot: %+v", snap)
		}
		if snap.DiskUsage == nil || snap.DiskUsage.Images == nil || snap.DiskUsage.Images.Total != 4 || snap.DiskReport == nil {
			t.Fatalf("expected df DiskUsage/DiskReport preserved, got %+v", snap)
		}
		if len(actions) != 2 || actions[0] != "resources-snapshot" || actions[1] != "preview" {
			t.Fatalf("unexpected actions sequence: %v", actions)
		}

		// Genuine node/host outage where canary PreviewDiskCleanup also fails must still return an error.
		outageRT := newHostCapabilityRuntime(hostCallFunc(func(_ context.Context, _ pluginsdk.HostRuntimeCall, _ any) error {
			return errors.New("UNAVAILABLE: host resource operation failed")
		}))
		if _, err := outageRT.ObserveNodeResources(ctx, "agent-1"); !errors.Is(err, ErrTypedHandlesUnavailable) {
			t.Fatalf("expected error when canary PreviewDiskCleanup also fails, got %v", err)
		}

		// Host-scrubbed UNAVAILABLE + PreviewDiskCleanup returning Status="failed" (e.g. Docker
		// daemon unavailable) must return an error instead of being misclassified as legacy_agent
		// or cached as a successful legacy snapshot.
		var failedCanaryActions []string
		failedCanaryRT := newHostCapabilityRuntime(hostCallFunc(func(_ context.Context, call pluginsdk.HostRuntimeCall, target any) error {
			req := decodePluginCallRequest(t, call)
			inner := decodePluginCallInner(t, req)
			action, _ := inner["action"].(string)
			failedCanaryActions = append(failedCanaryActions, action)
			if action == "resources-snapshot" {
				return errors.New("UNAVAILABLE: host resource operation failed")
			}
			if action == "preview" {
				return copyHostResult(DiskCleanupReport{
					Accepted:           true,
					Preview:            true,
					Status:             diskCleanupStatusFailed,
					FailureKind:        diskCleanupFailureDockerUnavailable,
					Images:             "Cannot connect to the Docker daemon",
					ImagesStatus:       diskCleanupStatusFailed,
					BuilderCache:       "Cannot connect to the Docker daemon",
					BuilderCacheStatus: diskCleanupStatusFailed,
				}, target)
			}
			t.Fatalf("unexpected image action %q", action)
			return nil
		}))
		if got, err := failedCanaryRT.ObserveNodeResources(ctx, "agent-1"); !errors.Is(err, ErrTypedHandlesUnavailable) || got.UnsupportedReason != "" {
			t.Fatalf("expected error (not legacy_agent) when PreviewDiskCleanup status=failed, got snap=%+v err=%v", got, err)
		}
		if len(failedCanaryActions) != 2 || failedCanaryActions[0] != "resources-snapshot" || failedCanaryActions[1] != "preview" {
			t.Fatalf("unexpected failed-canary actions sequence: %v", failedCanaryActions)
		}

		// Un-scrubbed legacy Agent error + PreviewDiskCleanup Status="failed" still degrades to Supported=false legacy_agent.
		unscrubbedFailedCanaryRT := newHostCapabilityRuntime(hostCallFunc(func(_ context.Context, call pluginsdk.HostRuntimeCall, target any) error {
			req := decodePluginCallRequest(t, call)
			inner := decodePluginCallInner(t, req)
			action, _ := inner["action"].(string)
			if action == "resources-snapshot" {
				return errors.New(`image action "resources-snapshot" is unknown`)
			}
			if action == "preview" {
				return copyHostResult(DiskCleanupReport{
					Accepted:    true,
					Preview:     true,
					Status:      diskCleanupStatusFailed,
					FailureKind: diskCleanupFailureDockerUnavailable,
				}, target)
			}
			t.Fatalf("unexpected image action %q", action)
			return nil
		}))
		legacyFailedSnap, err := unscrubbedFailedCanaryRT.ObserveNodeResources(ctx, "agent-1")
		if err != nil || legacyFailedSnap.Supported || legacyFailedSnap.DetailsSupported || legacyFailedSnap.UnsupportedReason != "legacy_agent" {
			t.Fatalf("expected unscrubbed legacy_agent with supported=false when preview fails, got snap=%+v err=%v", legacyFailedSnap, err)
		}

		// DeadlineExceeded and ErrAgentOffline must NOT invoke PreviewDiskCleanup canary.
		var previewCalled atomic.Bool
		timeoutRT := newHostCapabilityRuntime(hostCallFunc(func(_ context.Context, call pluginsdk.HostRuntimeCall, _ any) error {
			req := decodePluginCallRequest(t, call)
			inner := decodePluginCallInner(t, req)
			if inner["action"] == "preview" {
				previewCalled.Store(true)
			}
			return context.DeadlineExceeded
		}))
		if _, err := timeoutRT.ObserveNodeResources(ctx, "agent-1"); !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("expected DeadlineExceeded, got %v", err)
		}
		if previewCalled.Load() {
			t.Fatal("PreviewDiskCleanup canary must not run on DeadlineExceeded")
		}
	})

	t.Run("transient retry never double-multiplies when wrapped in control-plane SWR cache", func(t *testing.T) {
		t.Parallel()
		var attempts atomic.Int32
		client := hostCallFunc(func(_ context.Context, _ pluginsdk.HostRuntimeCall, target any) error {
			if attempts.Add(1) == 1 {
				return errors.New("transient packet loss")
			}
			return copyHostResult(NodeStatsSnapshot{
				AgentID:   "agent-1",
				Supported: true,
				Available: true,
				Apps: map[string]AppStatsSnapshot{
					"stack": {AppID: "stack", Services: []ContainerResourceStat{{Service: "web", Available: true, CPUPercent: 2.0}}},
				},
			}, target)
		})
		rt := newHostCapabilityRuntime(client)
		ctrl, err := NewController(ControllerConfig{})
		if err != nil {
			t.Fatalf("NewController: %v", err)
		}
		ctrl.auxCaches().statsCache.retryDelay = 10 * time.Millisecond

		snap, err := ctrl.ObserveNodeStatsCached(context.Background(), rt, "agent-1", []App{app}, false)
		if err != nil || !snap.Available {
			t.Fatalf("ObserveNodeStatsCached err=%v snap=%+v", err, snap)
		}
		if got := attempts.Load(); got != 2 {
			t.Fatalf("expected strictly 2 total RPCs (no double retry), got %d", got)
		}
	})
}
