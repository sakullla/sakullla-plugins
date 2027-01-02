package dockerapp

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	pluginsdk "github.com/sakullla/nginx-reverse-emby/plugin-sdk/go"
)

type jobBridge struct {
	node              *Controller
	loseReply         bool
	commands, queries int
}

func (b *jobBridge) Call(ctx context.Context, call pluginsdk.HostRuntimeCall, result any) error {
	var request pluginsdk.PluginCallRequest
	if err := json.Unmarshal(call.Payload, &request); err != nil {
		return err
	}
	if request.Name == agentJobQuery {
		b.queries++
	} else {
		b.commands++
	}
	rpc, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	output, err := b.node.Call(rpc, "generation", request.Name, request.Payload)
	if err != nil {
		return err
	}
	if b.loseReply {
		b.loseReply = false
		return errors.New("lost reply")
	}
	return json.Unmarshal(output, result)
}

func TestAgentJobLongArchiveAcrossRPCDeadlines(t *testing.T) {
	root := t.TempDir()
	const mount = "/mnt/fixture"
	const app = "sample"
	target := volumeStagedArchivePath(root, app, bindArchiveID(mount))
	synctest.Test(t, func(t *testing.T) {
		node := &Controller{uiWorkDirRoot: root}
		var calls atomic.Int32
		node.commandRunner = CommandRunnerFunc(func(ctx context.Context, dir, name string, args ...string) ([]byte, error) {
			calls.Add(1)
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(65 * time.Second):
				return nil, os.WriteFile(target, []byte("fixture"), 0600)
			}
		})
		bridge := &jobBridge{node: node, loseReply: true}
		runtime := &hostCapabilityRuntime{client: bridge, agentJobs: true}
		path, err := runtime.volumeOp(t.Context(), volumeActionBindArchive, App{ID: app, AgentID: "agent-1", WorkDir: root}, mount)
		if err != nil || path != volumeArchiveDisplayPath(app, bindArchiveID(mount)) || calls.Load() != 1 || bridge.commands != 1 || bridge.queries < 2 {
			t.Fatalf("archive: path=%q err=%v commands=%d queries=%d runs=%d", path, err, bridge.commands, bridge.queries, calls.Load())
		}
	})
}

func TestAgentJobLostDeleteReplyDoesNotRepeatComposeDown(t *testing.T) {
	node := &Controller{uiWorkDirRoot: t.TempDir()}
	var downs atomic.Int32
	node.commandRunner = CommandRunnerFunc(func(ctx context.Context, dir, name string, args ...string) ([]byte, error) {
		if strings.Contains(strings.Join(args, " "), "compose down") {
			downs.Add(1)
		}
		return nil, nil
	})
	bridge := &jobBridge{node: node, loseReply: true}
	runtime := &hostCapabilityRuntime{client: bridge, agentJobs: true}
	if err := runtime.RemoveApp(t.Context(), App{ID: "sample", AgentID: "agent-1", Compose: "services:\n  web:\n    image: example/web:1\n"}); err != nil {
		t.Fatal(err)
	}
	if downs.Load() != 1 || bridge.commands != 1 || bridge.queries != 1 {
		t.Fatalf("downs=%d commands=%d queries=%d", downs.Load(), bridge.commands, bridge.queries)
	}
}

func TestAgentJobGenerationAndOwnership(t *testing.T) {
	node := &Controller{}
	ticket := strings.Repeat("a", 32)
	job := &agentJob{generation: "g", app: "sample", agent: "agent-1", name: pluginCallComposeName, done: make(chan struct{}), result: []byte(`{"accepted":true}`)}
	close(job.done)
	node.agentJobs.jobs = map[string]*agentJob{ticket: job}
	input := agentJobRequest{Ticket: ticket, Agent: "agent-1", Name: job.name, App: "sample"}
	for _, field := range []string{"agent", "app", "name", "generation"} {
		other := input
		generation := "g"
		switch field {
		case "agent":
			other.Agent = "agent-2"
		case "app":
			other.App = "other"
		case "name":
			other.Name = pluginCallBackupPackName
		case "generation":
			generation = "g2"
		}
		raw, err := node.callAgentJob(t.Context(), generation, agentJobQuery, nil, other)
		if err != nil || !strings.Contains(string(raw), "unknown") {
			t.Fatalf("%s: %s %v", field, raw, err)
		}
	}
}

func TestAsyncLifecycleDeleteChecksConfirmationAndReportsCompletion(t *testing.T) {
	var removed atomic.Int32
	controller := newUIControllerWithOptions(t, uiControllerOptions{remove: AppRemoveExecutorFunc(func(context.Context, App) error { removed.Add(1); return nil })})
	post := func(path, body string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		controller.ServeHTTP(w, uiJSONRequest(http.MethodPost, path, body))
		return w
	}
	created := post("/api/apps", `{"id":"media","agent_id":"agent-1","compose":"services:\n  web:\n    image: nginx:1.27\n"}`)
	if created.Code != http.StatusOK {
		t.Fatal(created.Code)
	}
	path := "/api/apps/media/delete?async=1"
	if w := post(path, `{"confirm":"other"}`); w.Code < 400 || removed.Load() != 0 {
		t.Fatal("unconfirmed delete accepted")
	}
	w := post(path, `{"confirm":"media"}`)
	var response appAPIResponse
	if w.Code != http.StatusAccepted || json.Unmarshal(w.Body.Bytes(), &response) != nil || response.Task == nil {
		t.Fatalf("submission: %d %s", w.Code, w.Body.String())
	}
	result, err := controller.asyncJobs.WaitForTask(t.Context(), response.Task.ID)
	if err != nil || result.Record.Status != ActivityStatusSucceeded || removed.Load() != 1 || len(controller.Apps()) != 0 {
		t.Fatalf("deletion result: %s %v %s", result.Record.Status, err, result.Record.Error)
	}
}

func TestCanceledBackupPackLeavesNoArtifact(t *testing.T) {
	dir := t.TempDir()
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	_, err := createBackupArtifact(ctx, dir, BackupSource{AppID: "sample", Compose: backupRunTestCompose})
	if !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	if entries, err := os.ReadDir(filepath.Clean(dir)); err != nil || len(entries) != 0 {
		t.Fatal("partial backup retained")
	}
}
