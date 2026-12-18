package dockerapp

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"sync"
	"sync/atomic"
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
			name:  "observer waiting for image pull keeps pulling",
			phase: deployPhasePreparing,
			logs:  "[12:00:02] 等待镜像拉取：nginx:1.27\n",
			want:  deployPhasePulling,
		},
		{
			name:  "observer all images ready transitions to starting even after earlier pulling line",
			phase: deployPhasePulling,
			logs:  "web Pulling\n[12:00:04] 镜像已本地就绪：nginx:1.27\n[12:00:04] 镜像已全部就绪，正在创建或启动容器。\n",
			want:  deployPhaseStarting,
		},
		{
			name:  "observer container transition transitions to starting",
			phase: deployPhasePulling,
			logs:  "web Pulling\n[12:00:06] 容器 web：运行中 · 健康 (running / healthy)\n",
			want:  deployPhaseStarting,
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

func withFastDeployObserverConfig(t *testing.T, interval, silence, probe time.Duration) {
	t.Helper()
	deployObserverMu.Lock()
	prevInterval := deployObserverInterval
	prevSilence := deployObserverSilenceThreshold
	prevProbe := deployObserverProbeTimeout
	deployObserverInterval = interval
	deployObserverSilenceThreshold = silence
	deployObserverProbeTimeout = probe
	deployObserverMu.Unlock()
	t.Cleanup(func() {
		deployObserverMu.Lock()
		deployObserverInterval = prevInterval
		deployObserverSilenceThreshold = prevSilence
		deployObserverProbeTimeout = prevProbe
		deployObserverMu.Unlock()
	})
}

func TestComposeDeployWritesImmediateRedactedStartupLogs(t *testing.T) {
	root := t.TempDir()
	controller := newCallController(t, root, nil, nil)
	release := make(chan struct{})
	controller.deployStarter = func(_ string, _ io.Writer, _ ...string) (func() error, func() error, error) {
		// Simulate completely silent docker compose output at startup.
		return func() error { <-release; return nil }, func() error { return nil }, nil
	}

	raw, err := controller.Call(context.Background(), "generation-1", pluginCallComposeName, []byte(`{"action":"deploy-start","app_id":"halo","compose":"services:\n  web:\n    image: nginx:1.27\n  cache:\n    image: redis:7\n","env":"DB_PASSWORD=super-secret-env-value\n"}`))
	if err != nil {
		t.Fatal(err)
	}
	var progress DeployProgress
	if err := json.Unmarshal(raw, &progress); err != nil {
		t.Fatal(err)
	}
	if progress.Phase != deployPhasePulling {
		t.Fatalf("initial phase = %q, want %q", progress.Phase, deployPhasePulling)
	}
	tsLinePattern := regexp.MustCompile(`(?m)^\[\d{2}:\d{2}:\d{2}\] `)
	if !tsLinePattern.MatchString(progress.Logs) {
		t.Fatalf("expected timestamped startup milestone logs, got %q", progress.Logs)
	}
	for _, want := range []string{
		"工作区已同步（应用 halo，包含 .env）",
		"目标镜像（2）：nginx:1.27, redis:7",
		"执行命令：docker compose up -d",
	} {
		if !strings.Contains(progress.Logs, want) {
			t.Fatalf("startup logs missing %q; got:\n%s", want, progress.Logs)
		}
	}
	if strings.Contains(progress.Logs, "super-secret-env-value") {
		t.Fatalf("env secret leaked into startup logs: %q", progress.Logs)
	}

	close(release)
	controller.deployMu.Lock()
	run := controller.deployRuns["halo"]
	controller.deployMu.Unlock()
	if run != nil {
		<-run.finished
	}

	raw, err = controller.Call(context.Background(), "generation-1", pluginCallComposeName, []byte(`{"action":"deploy-status","app_id":"halo"}`))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &progress); err != nil {
		t.Fatal(err)
	}
	if progress.Phase != deployPhaseSucceeded {
		t.Fatalf("final phase = %q, want %q", progress.Phase, deployPhaseSucceeded)
	}
	if !strings.Contains(progress.Logs, "部署已完成。") {
		t.Fatalf("completion log line missing; got:\n%s", progress.Logs)
	}
}

func TestComposeDeployObserverStreamsLiveTransitionsAndHeartbeatWhenSilent(t *testing.T) {
	withFastDeployObserverConfig(t, 20*time.Millisecond, 70*time.Millisecond, time.Second)

	var (
		stageMu      sync.Mutex
		imageReady   bool
		psPayload    string = `[{"Service":"web","State":"running","Image":"nginx:1.26"}]`
		commandsSeen []string
	)
	setStage := func(ready bool, ps string) {
		stageMu.Lock()
		imageReady = ready
		psPayload = ps
		stageMu.Unlock()
	}

	runner := CommandRunnerFunc(func(_ context.Context, _ string, name string, args ...string) ([]byte, error) {
		cmdLine := name + " " + strings.Join(args, " ")
		stageMu.Lock()
		commandsSeen = append(commandsSeen, cmdLine)
		ready := imageReady
		ps := psPayload
		stageMu.Unlock()

		// Enforce strict allowlist: ONLY `docker image inspect --format {{.Id}} <img...>` and `docker compose ps --all --format=json`.
		if name == "docker" && len(args) == 5 && args[0] == "image" && args[1] == "inspect" && args[2] == "--format" && args[3] == "{{.Id}}" {
			if !ready {
				return nil, errors.New("Error: No such image")
			}
			return []byte("sha256:1111222233334444555566667777888899990000aaaabbbbccccddddeeeeffff\n"), nil
		}
		if name == "docker" && len(args) == 4 && args[0] == "compose" && args[1] == "ps" && args[2] == "--all" && args[3] == "--format=json" {
			return []byte(ps), nil
		}
		return nil, fmt.Errorf("disallowed observer command: %s", cmdLine)
	})

	root := t.TempDir()
	controller := newCallController(t, root, runner, nil)
	release := make(chan struct{})
	controller.deployStarter = func(_ string, _ io.Writer, _ ...string) (func() error, func() error, error) {
		return func() error { <-release; return nil }, func() error { return nil }, nil
	}

	if _, err := controller.Call(context.Background(), "generation-1", pluginCallComposeName, []byte(`{"action":"deploy-start","app_id":"halo","compose":"services:\n  web:\n    image: nginx:1.27\n"}`)); err != nil {
		t.Fatal(err)
	}

	pollUntil := func(desc string, pred func(DeployProgress) bool) DeployProgress {
		t.Helper()
		deadline := time.Now().Add(2 * time.Second)
		var last DeployProgress
		for time.Now().Before(deadline) {
			raw, err := controller.Call(context.Background(), "generation-1", pluginCallComposeName, []byte(`{"action":"deploy-status","app_id":"halo"}`))
			if err != nil {
				t.Fatal(err)
			}
			if err := json.Unmarshal(raw, &last); err != nil {
				t.Fatal(err)
			}
			if pred(last) {
				return last
			}
			time.Sleep(15 * time.Millisecond)
		}
		t.Fatalf("timed out waiting for %s; last progress=%#v", desc, last)
		return last
	}

	// Stage 1: Image is missing while pre-existing container runs old image; phase MUST remain pulling and heartbeat should appear while silent.
	p1 := pollUntil("missing image + silence heartbeat", func(p DeployProgress) bool {
		return strings.Contains(p.Logs, "等待镜像拉取：nginx:1.27") &&
			strings.Contains(p.Logs, "部署命令仍在执行中")
	})
	if p1.Phase != deployPhasePulling {
		t.Fatalf("phase during missing image with old container = %q, want %q (logs:\n%s)", p1.Phase, deployPhasePulling, p1.Logs)
	}
	if strings.Contains(p1.Logs, "容器 web：") {
		t.Fatalf("baseline pre-existing container should not prematurely log container transition while pulling; logs:\n%s", p1.Logs)
	}
	if count := strings.Count(p1.Logs, "部署命令仍在执行中"); count != 1 {
		t.Fatalf("silence heartbeat count = %d, want 1", count)
	}

	// Stage 2: Image finishes pulling and container is created -> phase transitions to starting.
	setStage(true, `[{"Service":"web","State":"created","Image":"nginx:1.27"}]`)
	p2 := pollUntil("image ready + created container", func(p DeployProgress) bool {
		return p.Phase == deployPhaseStarting &&
			strings.Contains(p.Logs, "镜像已本地就绪：nginx:1.27") &&
			strings.Contains(p.Logs, "镜像已全部就绪") &&
			strings.Contains(p.Logs, "容器 web：已创建 (created)")
	})
	if p2.Phase != deployPhaseStarting {
		t.Fatalf("phase after image ready = %q, want %q", p2.Phase, deployPhaseStarting)
	}

	// Stage 3: Container transitions to running + healthy.
	setStage(true, `[{"Service":"web","State":"running","Health":"healthy","Image":"nginx:1.27"}]`)
	pollUntil("running healthy container", func(p DeployProgress) bool {
		return strings.Contains(p.Logs, "容器 web：运行中 · 健康 (running / healthy)")
	})

	// Stage 4: Compose finishes cleanly -> completion log appended.
	close(release)
	pFinal := pollUntil("deploy succeeded", func(p DeployProgress) bool {
		return p.Phase == deployPhaseSucceeded
	})
	if !strings.Contains(pFinal.Logs, "部署已完成。") {
		t.Fatalf("missing completion milestone in logs:\n%s", pFinal.Logs)
	}

	stageMu.Lock()
	cmds := append([]string(nil), commandsSeen...)
	stageMu.Unlock()
	if len(cmds) == 0 {
		t.Fatal("expected observer commands to be invoked")
	}
	for _, cmd := range cmds {
		if cmd != "docker image inspect --format {{.Id}} nginx:1.27" && cmd != "docker compose ps --all --format=json" {
			t.Fatalf("unexpected non-allowlisted command invoked by observer: %q", cmd)
		}
	}
}

func TestComposeDeployObserverCancelsCleanlyAndLogsCancelLine(t *testing.T) {
	withFastDeployObserverConfig(t, 15*time.Millisecond, 50*time.Millisecond, time.Second)

	var probeCalls atomic.Int32
	firstProbe := make(chan struct{})
	var firstOnce sync.Once
	runner := CommandRunnerFunc(func(ctx context.Context, _ string, _ string, _ ...string) ([]byte, error) {
		probeCalls.Add(1)
		firstOnce.Do(func() { close(firstProbe) })
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		default:
			return nil, errors.New("not ready yet")
		}
	})

	root := t.TempDir()
	controller := newCallController(t, root, runner, nil)
	stopped := make(chan struct{})
	var stopOnce sync.Once
	controller.deployStarter = func(_ string, _ io.Writer, _ ...string) (func() error, func() error, error) {
		wait := func() error {
			<-stopped
			return errors.New("signal: terminated")
		}
		stop := func() error {
			stopOnce.Do(func() { close(stopped) })
			return nil
		}
		return wait, stop, nil
	}

	if _, err := controller.Call(context.Background(), "generation-1", pluginCallComposeName, []byte(`{"action":"deploy-start","app_id":"halo","compose":"services:\n  web:\n    image: nginx:1.27\n"}`)); err != nil {
		t.Fatal(err)
	}

	select {
	case <-firstProbe:
	case <-time.After(2 * time.Second):
		t.Fatal("observer did not start probing")
	}

	raw, err := controller.Call(context.Background(), "generation-1", pluginCallComposeName, []byte(`{"action":"deploy-cancel","app_id":"halo"}`))
	if err != nil {
		t.Fatal(err)
	}
	var progress DeployProgress
	if err := json.Unmarshal(raw, &progress); err != nil {
		t.Fatal(err)
	}
	if progress.Phase != deployPhaseCancelled {
		t.Fatalf("cancel phase = %q, want %q", progress.Phase, deployPhaseCancelled)
	}
	if !strings.Contains(progress.Logs, "部署已取消。") {
		t.Fatalf("missing cancel log line:\n%s", progress.Logs)
	}

	// Verify observer is completely stopped and makes zero further probes after cancel returns.
	callsAfterCancel := probeCalls.Load()
	time.Sleep(60 * time.Millisecond)
	if after := probeCalls.Load(); after != callsAfterCancel {
		t.Fatalf("observer continued probing after cancel: before=%d after=%d", callsAfterCancel, after)
	}
}

func TestComposeDeployFailureAppendsTimestampedFailureLog(t *testing.T) {
	root := t.TempDir()
	controller := newCallController(t, root, nil, nil)
	controller.deployStarter = func(_ string, output io.Writer, _ ...string) (func() error, func() error, error) {
		_, _ = io.WriteString(output, "partial line without newline")
		return func() error { return errors.New("exit status 1") }, func() error { return nil }, nil
	}

	if _, err := controller.Call(context.Background(), "generation-1", pluginCallComposeName, []byte(`{"action":"deploy-start","app_id":"halo","compose":"services:\n  web:\n    image: nginx:1.27\n"}`)); err != nil {
		t.Fatal(err)
	}
	controller.deployMu.Lock()
	run := controller.deployRuns["halo"]
	controller.deployMu.Unlock()
	if run != nil {
		<-run.finished
	}

	raw, err := controller.Call(context.Background(), "generation-1", pluginCallComposeName, []byte(`{"action":"deploy-status","app_id":"halo"}`))
	if err != nil {
		t.Fatal(err)
	}
	var progress DeployProgress
	if err := json.Unmarshal(raw, &progress); err != nil {
		t.Fatal(err)
	}
	if progress.Phase != deployPhaseFailed || progress.Error != "部署失败" {
		t.Fatalf("failure progress = %#v", progress)
	}
	if !strings.Contains(progress.Logs, "partial line without newline\n[") || !strings.Contains(progress.Logs, "部署失败。") {
		t.Fatalf("expected newline-separated timestamped failure log, got:\n%s", progress.Logs)
	}
}
