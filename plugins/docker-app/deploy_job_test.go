package dockerapp

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestComposeDeployStreamsLogUntilComplete(t *testing.T) {
	controller := newCallController(t, t.TempDir(), CommandRunnerFunc(func(context.Context, string, string, ...string) ([]byte, error) {
		t.Fatal("background deploy bookkeeping invoked docker")
		return nil, nil
	}), nil)
	release := make(chan struct{})
	controller.deployStarter = func(_ string, output io.Writer, _ ...string) (func() error, func() error, error) {
		_, _ = io.WriteString(output, "Image halo Pulling\npassword=open-secret\n")
		return func() error {
			<-release
			_, _ = io.WriteString(output, "Container halo Started\n")
			return nil
		}, func() error { return nil }, nil
	}
	raw, err := controller.Call(context.Background(), "generation-1", pluginCallComposeName, []byte(`{"action":"deploy-start","app_id":"halo","compose":"services:\n  halo:\n    image: nginx:1.27\n"}`))
	if err != nil {
		t.Fatal(err)
	}
	var progress DeployProgress
	if err := json.Unmarshal(raw, &progress); err != nil {
		t.Fatal(err)
	}
	if progress.Phase != deployPhasePulling || !strings.Contains(progress.Logs, "Pulling") || strings.Contains(progress.Logs, "open-secret") {
		t.Fatalf("progress=%#v", progress)
	}
	if !strings.Contains(progress.Logs, "password=***") {
		t.Fatalf("secret was not redacted: %q", progress.Logs)
	}
	close(release)
	deadline := time.Now().Add(2 * time.Second)
	for progress.Phase != deployPhaseSucceeded {
		if time.Now().After(deadline) {
			t.Fatalf("deploy did not finish: %#v", progress)
		}
		time.Sleep(10 * time.Millisecond)
		raw, err = controller.Call(context.Background(), "generation-1", pluginCallComposeName, []byte(`{"action":"deploy-status","app_id":"halo"}`))
		if err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(raw, &progress); err != nil {
			t.Fatal(err)
		}
	}
	if !strings.Contains(progress.Logs, "Started") {
		t.Fatalf("finished log=%q", progress.Logs)
	}
}

func TestDeployDeniedStopKeepsRunning(t *testing.T) {
	root := t.TempDir()
	controller := newCallController(t, root, nil, nil)
	release := make(chan struct{})
	controller.deployStarter = func(string, io.Writer, ...string) (func() error, func() error, error) {
		return func() error { <-release; return nil }, func() error { return os.ErrPermission }, nil
	}
	request := composeCallRequest{AppID: "shione", Compose: "services:\n  shione:\n    image: example:latest\n"}
	if _, err := controller.startComposeDeploy(root, request); err != nil {
		t.Fatal(err)
	}
	controller.deployMu.Lock()
	finished := controller.deployRuns[request.AppID].finished
	controller.deployMu.Unlock()
	if _, err := controller.cancelComposeDeploy(t.Context(), root, request); err != os.ErrPermission {
		t.Errorf("cancel returned %v, want permission error", err)
	}
	assertPhase := func(want string) {
		t.Helper()
		data, err := controller.composeDeployStatus(root, request)
		var progress DeployProgress
		if err != nil || json.Unmarshal(data, &progress) != nil || progress.Phase != want {
			t.Errorf("status = %s, %v; want %s", data, err, want)
		}
	}
	assertPhase(deployPhasePulling)
	close(release)
	<-finished
	assertPhase(deployPhaseSucceeded)
}

func TestDeployJobStaysPendingUntilComposeFinishes(t *testing.T) {
	controller := newUIController(t)
	scripted := &scriptedDeploy{}
	controller.uiDeploy = scripted
	started := httptest.NewRecorder()
	controller.ServeHTTP(started, uiJSONRequest(http.MethodPost, "/api/deploy-jobs", `{"id":"halo","agent_id":"agent-1","compose":"services:\n  halo:\n    image: nginx:1.27\n"}`))
	var first struct {
		Deploy *DeployProgress `json:"deploy"`
		Apps   []appView       `json:"apps"`
		Error  string          `json:"error"`
	}
	if err := json.Unmarshal(started.Body.Bytes(), &first); err != nil {
		t.Fatal(err)
	}
	if started.Code != http.StatusOK || first.Error != "" || first.Deploy == nil || first.Deploy.Phase != deployPhasePulling {
		t.Fatalf("start status=%d body=%s", started.Code, started.Body.String())
	}
	if len(controller.Apps()) != 0 {
		t.Fatalf("running catalog changed before compose finished: %#v", controller.Apps())
	}
	polled := httptest.NewRecorder()
	controller.ServeHTTP(polled, uiJSONRequest(http.MethodPost, "/api/deploy-jobs", `{"action":"status","id":"halo","agent_id":"agent-1"}`))
	var second struct {
		Deploy *DeployProgress `json:"deploy"`
		Apps   []appView       `json:"apps"`
		Error  string          `json:"error"`
	}
	if err := json.Unmarshal(polled.Body.Bytes(), &second); err != nil {
		t.Fatal(err)
	}
	if polled.Code != http.StatusOK || second.Error != "" || second.Deploy == nil || second.Deploy.Phase != deployPhaseSucceeded || len(second.Apps) != 1 {
		t.Fatalf("status=%d body=%s", polled.Code, polled.Body.String())
	}
	if !strings.Contains(second.Deploy.Logs, "Started") {
		t.Fatalf("logs=%q", second.Deploy.Logs)
	}
}

func TestDeployJobWithoutSupervisorStillApplies(t *testing.T) {
	controller := newUIController(t)
	recorder := httptest.NewRecorder()
	controller.ServeHTTP(recorder, uiJSONRequest(http.MethodPost, "/api/deploy-jobs", `{"id":"halo","agent_id":"agent-1","compose":"services:\n  halo:\n    image: nginx:1.27\n"}`))
	var payload struct {
		Deploy *DeployProgress `json:"deploy"`
		Apps   []appView       `json:"apps"`
		Error  string          `json:"error"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	if recorder.Code != http.StatusOK || payload.Error != "" || payload.Deploy == nil || payload.Deploy.Phase != deployPhaseSucceeded || len(payload.Apps) != 1 {
		t.Fatalf("status=%d body=%s", recorder.Code, recorder.Body.String())
	}
}

type scriptedDeploy struct {
	mu    sync.Mutex
	phase string
	logs  string
}

func (deploy *scriptedDeploy) StartDeploy(context.Context, App) (DeployProgress, error) {
	deploy.mu.Lock()
	defer deploy.mu.Unlock()
	deploy.phase = deployPhasePulling
	deploy.logs = "Image halo Pulling\n"
	return DeployProgress{Phase: deploy.phase, Message: deployPhaseMessage(deploy.phase), Logs: deploy.logs}, nil
}

func (deploy *scriptedDeploy) DeployStatus(context.Context, App) (DeployProgress, error) {
	deploy.mu.Lock()
	defer deploy.mu.Unlock()
	deploy.phase = deployPhaseSucceeded
	deploy.logs += "Container halo Started\n"
	return DeployProgress{Phase: deploy.phase, Message: deployPhaseMessage(deploy.phase), Logs: deploy.logs}, nil
}

func (deploy *scriptedDeploy) CancelDeploy(context.Context, App) error {
	deploy.mu.Lock()
	defer deploy.mu.Unlock()
	deploy.phase = deployPhaseCancelled
	return nil
}

func TestRedactingWriterNormalizesCRRedactsSecretsAndIsThreadSafe(t *testing.T) {
	var buf bytes.Buffer
	writer := &redactingWriter{dst: &buf}

	chunks := []string{
		"a1b2c3d4 Downloading 10%\ra1b2c3d4 Downloading 50%\r\n",
		"password=top-secret-value\r",
		"\ntoken=another-secret\raccess_key:raw-key-123\r\n",
	}
	for _, chunk := range chunks {
		n, err := writer.Write([]byte(chunk))
		if err != nil || n != len(chunk) {
			t.Fatalf("Write(%q) = (%d, %v)", chunk, n, err)
		}
	}
	got := buf.String()
	if strings.Contains(got, "\r") {
		t.Fatalf("normalized output still contains CR: %q", got)
	}
	for _, forbidden := range []string{"top-secret-value", "another-secret", "raw-key-123"} {
		if strings.Contains(got, forbidden) {
			t.Fatalf("secret %q leaked in output: %q", forbidden, got)
		}
	}
	want := "a1b2c3d4 Downloading 10%\na1b2c3d4 Downloading 50%\npassword=***\ntoken=***\naccess_key=***\n"
	if got != want {
		t.Fatalf("normalized+redacted output = %q, want %q", got, want)
	}

	// Verify concurrent writes from multiple goroutines do not corrupt or drop lines.
	var concurrentBuf bytes.Buffer
	concurrentWriter := &redactingWriter{dst: &concurrentBuf}
	var wg sync.WaitGroup
	const workers = 8
	const perWorker = 25
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for i := 0; i < perWorker; i++ {
				line := fmt.Sprintf("worker-%d line-%d secret=val-%d-%d\r\n", id, i, id, i)
				if _, err := concurrentWriter.Write([]byte(line)); err != nil {
					t.Errorf("concurrent write failed: %v", err)
				}
			}
		}(w)
	}
	wg.Wait()
	out := concurrentBuf.String()
	if strings.Contains(out, "\r") || strings.Contains(out, "val-") {
		t.Fatalf("concurrent output leaked CR or secret")
	}
	lines := strings.Split(strings.TrimSuffix(out, "\n"), "\n")
	if len(lines) != workers*perWorker {
		t.Fatalf("concurrent line count=%d, want %d", len(lines), workers*perWorker)
	}
}

func TestRefineDeployPhasePlainModeTransitionsAndTerminalImmutability(t *testing.T) {
	cases := []struct {
		name  string
		phase string
		logs  string
		want  string
	}{
		{
			name:  "empty defaults to preparing",
			phase: "",
			logs:  "",
			want:  deployPhasePreparing,
		},
		{
			name:  "pulling fs layer",
			phase: deployPhasePreparing,
			logs:  "a1b2c3d4 Pulling fs layer\n",
			want:  deployPhasePulling,
		},
		{
			name:  "verifying and pulled remain pulling",
			phase: deployPhasePreparing,
			logs:  "web Pulling\na1b2c3d4 Downloading\na1b2c3d4 Verifying Checksum\nweb Pulled\n",
			want:  deployPhasePulling,
		},
		{
			name:  "creating transitions to starting",
			phase: deployPhasePulling,
			logs:  "web Pulling\nweb Pulled\nNetwork demo_default Creating\n",
			want:  deployPhaseStarting,
		},
		{
			name:  "container starting and healthy transition to starting",
			phase: deployPhasePulling,
			logs:  "web Pulling\nContainer demo-web-1 Starting\nContainer demo-web-1 Healthy\n",
			want:  deployPhaseStarting,
		},
		{
			name:  "recreating and running transition to starting",
			phase: deployPhasePulling,
			logs:  "web Pulled\nContainer demo-web-1 Recreating\nContainer demo-web-1 Running\n",
			want:  deployPhaseStarting,
		},
		{
			name:  "later pulling line after earlier container line reflects latest state",
			phase: deployPhasePreparing,
			logs:  "Container old Created\nworker Downloading 12MB/20MB\n",
			want:  deployPhasePulling,
		},
		{
			name:  "terminal succeeded stays immutable",
			phase: deployPhaseSucceeded,
			logs:  "web Pulling\n",
			want:  deployPhaseSucceeded,
		},
		{
			name:  "terminal failed stays immutable",
			phase: deployPhaseFailed,
			logs:  "Container demo-web-1 Started\n",
			want:  deployPhaseFailed,
		},
		{
			name:  "terminal cancelled stays immutable",
			phase: deployPhaseCancelled,
			logs:  "Container demo-web-1 Starting\n",
			want:  deployPhaseCancelled,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := refineDeployPhase(tc.phase, tc.logs); got != tc.want {
				t.Fatalf("refineDeployPhase(%q, %q) = %q, want %q", tc.phase, tc.logs, got, tc.want)
			}
		})
	}
}
