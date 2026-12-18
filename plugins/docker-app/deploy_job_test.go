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
		argv := append([]string{name}, args...)
		cmdLine := strings.Join(argv, " ")
		stageMu.Lock()
		commandsSeen = append(commandsSeen, cmdLine)
		ready := imageReady
		ps := psPayload
		stageMu.Unlock()

		// Enforce the package's proven allowlisted argv shapes matching registry_lookup_test.go and runtime_status_test.go.
		if len(argv) == 6 && argv[0] == "docker" && argv[1] == "image" && argv[2] == "inspect" && argv[3] == "--format" && argv[4] == localImageDigestFormat {
			if !ready {
				return nil, errors.New("Error: No such image")
			}
			return []byte("amd64\nnginx@sha256:1111222233334444555566667777888899990000aaaabbbbccccddddeeeeffff\n"), nil
		}
		if len(argv) == 6 && argv[0] == "docker" && argv[1] == "compose" && argv[2] == "ps" && argv[3] == "--all" && argv[4] == "--format=json" && argv[5] == "web" {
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
	wantInspect := "docker image inspect --format " + localImageDigestFormat + " nginx:1.27"
	wantPS := "docker compose ps --all --format=json web"
	for _, cmd := range cmds {
		if cmd != wantInspect && cmd != wantPS {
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

func pollDeployProgressUntil(t *testing.T, controller *Controller, appID, desc string, pred func(DeployProgress) bool) DeployProgress {
	t.Helper()
	payload, err := json.Marshal(map[string]string{"action": "deploy-status", "app_id": appID})
	if err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(2 * time.Second)
	var last DeployProgress
	for time.Now().Before(deadline) {
		raw, err := controller.Call(context.Background(), "generation-1", pluginCallComposeName, payload)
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

func TestComposeDeployObserverHandlesProxyDenialAndTimeouts(t *testing.T) {
	t.Run("image_inspect_proxy_denial_disables_without_false_missing_and_keeps_ps", func(t *testing.T) {
		withFastDeployObserverConfig(t, 15*time.Millisecond, 200*time.Millisecond, time.Second)

		var (
			mu           sync.Mutex
			inspectCalls int
			psCalls      int
			psPayload    = `[{"Service":"web","State":"running","Image":"nginx:1.26"}]`
		)
		runner := CommandRunnerFunc(func(_ context.Context, _ string, name string, args ...string) ([]byte, error) {
			argv := append([]string{name}, args...)
			if len(argv) == 6 && argv[0] == "docker" && argv[1] == "image" && argv[2] == "inspect" && argv[3] == "--format" && argv[4] == localImageDigestFormat {
				mu.Lock()
				inspectCalls++
				mu.Unlock()
				return []byte("docker command is not allowed"), errors.New("exit status 1")
			}
			if len(argv) == 6 && argv[0] == "docker" && argv[1] == "compose" && argv[2] == "ps" && argv[3] == "--all" && argv[4] == "--format=json" && argv[5] == "web" {
				mu.Lock()
				psCalls++
				out := psPayload
				mu.Unlock()
				return []byte(out), nil
			}
			return nil, fmt.Errorf("unexpected command: %v", argv)
		})

		controller := newCallController(t, t.TempDir(), runner, nil)
		release := make(chan struct{})
		controller.deployStarter = func(_ string, _ io.Writer, _ ...string) (func() error, func() error, error) {
			return func() error { <-release; return nil }, func() error { return nil }, nil
		}

		if _, err := controller.Call(context.Background(), "generation-1", pluginCallComposeName, []byte(`{"action":"deploy-start","app_id":"halo","compose":"services:\n  web:\n    image: nginx:1.27\n"}`)); err != nil {
			t.Fatal(err)
		}

		// Wait until at least 2 ps ticks have run so we confirm baseline capture + no repeated denied inspect.
		deadline := time.Now().Add(2 * time.Second)
		for {
			mu.Lock()
			seenPS := psCalls
			mu.Unlock()
			if seenPS >= 2 {
				break
			}
			if time.Now().After(deadline) {
				t.Fatalf("timed out waiting for ps ticks; psCalls=%d", seenPS)
			}
			time.Sleep(10 * time.Millisecond)
		}

		mu.Lock()
		gotInspect := inspectCalls
		psPayload = `[{"Service":"web","State":"created","Image":"nginx:1.27"}]`
		mu.Unlock()
		if gotInspect != 1 {
			t.Fatalf("denied image inspect calls = %d, want 1 (should stop repeating denied command)", gotInspect)
		}

		p := pollDeployProgressUntil(t, controller, "halo", "container transition after denied inspect", func(p DeployProgress) bool {
			return p.Phase == deployPhaseStarting && strings.Contains(p.Logs, "容器 web：已创建 (created)")
		})
		if strings.Contains(p.Logs, "等待镜像拉取") {
			t.Fatalf("denied image inspect must not log false missing image; logs:\n%s", p.Logs)
		}

		close(release)
		pollDeployProgressUntil(t, controller, "halo", "deploy succeeded", func(p DeployProgress) bool {
			return p.Phase == deployPhaseSucceeded
		})
		mu.Lock()
		finalInspect := inspectCalls
		mu.Unlock()
		if finalInspect != 1 {
			t.Fatalf("final denied image inspect calls = %d, want 1", finalInspect)
		}
	})

	t.Run("compose_ps_proxy_denial_stops_repeating_denied_ps", func(t *testing.T) {
		withFastDeployObserverConfig(t, 15*time.Millisecond, 200*time.Millisecond, time.Second)

		var (
			mu           sync.Mutex
			inspectCalls int
			psCalls      int
		)
		runner := CommandRunnerFunc(func(_ context.Context, _ string, name string, args ...string) ([]byte, error) {
			argv := append([]string{name}, args...)
			if len(argv) == 6 && argv[0] == "docker" && argv[1] == "image" && argv[2] == "inspect" && argv[3] == "--format" && argv[4] == localImageDigestFormat {
				mu.Lock()
				inspectCalls++
				mu.Unlock()
				return []byte("amd64\nsha256:1111222233334444555566667777888899990000aaaabbbbccccddddeeeeffff\n"), nil
			}
			if len(argv) == 6 && argv[0] == "docker" && argv[1] == "compose" && argv[2] == "ps" && argv[3] == "--all" && argv[4] == "--format=json" && argv[5] == "web" {
				mu.Lock()
				psCalls++
				mu.Unlock()
				return []byte("command not allowed"), errors.New("exit status 1")
			}
			return nil, fmt.Errorf("unexpected command: %v", argv)
		})

		controller := newCallController(t, t.TempDir(), runner, nil)
		release := make(chan struct{})
		controller.deployStarter = func(_ string, _ io.Writer, _ ...string) (func() error, func() error, error) {
			return func() error { <-release; return nil }, func() error { return nil }, nil
		}

		if _, err := controller.Call(context.Background(), "generation-1", pluginCallComposeName, []byte(`{"action":"deploy-start","app_id":"halo","compose":"services:\n  web:\n    image: nginx:1.27\n"}`)); err != nil {
			t.Fatal(err)
		}

		deadline := time.Now().Add(2 * time.Second)
		for {
			mu.Lock()
			seenInspect := inspectCalls
			mu.Unlock()
			if seenInspect >= 3 {
				break
			}
			if time.Now().After(deadline) {
				t.Fatalf("timed out waiting for observer ticks; inspectCalls=%d", seenInspect)
			}
			time.Sleep(10 * time.Millisecond)
		}

		close(release)
		pollDeployProgressUntil(t, controller, "halo", "deploy succeeded", func(p DeployProgress) bool {
			return p.Phase == deployPhaseSucceeded
		})
		mu.Lock()
		finalPS := psCalls
		mu.Unlock()
		if finalPS != 1 {
			t.Fatalf("denied compose ps calls = %d, want 1 (should stop repeating denied command)", finalPS)
		}
	})

	t.Run("probe_timeout_does_not_emit_false_missing_and_recovers", func(t *testing.T) {
		withFastDeployObserverConfig(t, 15*time.Millisecond, 200*time.Millisecond, 25*time.Millisecond)

		var inspectAttempt atomic.Int32
		runner := CommandRunnerFunc(func(ctx context.Context, _ string, name string, args ...string) ([]byte, error) {
			argv := append([]string{name}, args...)
			if len(argv) == 6 && argv[0] == "docker" && argv[1] == "image" && argv[2] == "inspect" && argv[3] == "--format" && argv[4] == localImageDigestFormat {
				if inspectAttempt.Add(1) == 1 {
					<-ctx.Done()
					return nil, errors.New("signal: killed")
				}
				return []byte("amd64\nsha256:1111222233334444555566667777888899990000aaaabbbbccccddddeeeeffff\n"), nil
			}
			if len(argv) == 6 && argv[0] == "docker" && argv[1] == "compose" && argv[2] == "ps" && argv[3] == "--all" && argv[4] == "--format=json" && argv[5] == "web" {
				return []byte(`[]`), nil
			}
			return nil, fmt.Errorf("unexpected command: %v", argv)
		})

		controller := newCallController(t, t.TempDir(), runner, nil)
		release := make(chan struct{})
		controller.deployStarter = func(_ string, _ io.Writer, _ ...string) (func() error, func() error, error) {
			return func() error { <-release; return nil }, func() error { return nil }, nil
		}

		if _, err := controller.Call(context.Background(), "generation-1", pluginCallComposeName, []byte(`{"action":"deploy-start","app_id":"halo","compose":"services:\n  web:\n    image: nginx:1.27\n"}`)); err != nil {
			t.Fatal(err)
		}

		p := pollDeployProgressUntil(t, controller, "halo", "image ready after transient timeout", func(p DeployProgress) bool {
			return p.Phase == deployPhaseStarting &&
				strings.Contains(p.Logs, "镜像已本地就绪：nginx:1.27") &&
				strings.Contains(p.Logs, "镜像已全部就绪")
		})
		if strings.Contains(p.Logs, "等待镜像拉取") {
			t.Fatalf("probe timeout must not log false missing image; logs:\n%s", p.Logs)
		}

		close(release)
		pollDeployProgressUntil(t, controller, "halo", "deploy succeeded", func(p DeployProgress) bool {
			return p.Phase == deployPhaseSucceeded
		})
	})
}

func TestComposeDeployScopedServiceAndTemplatedImages(t *testing.T) {
	t.Run("scoped_single_service_logs_and_probes_only_target_service", func(t *testing.T) {
		withFastDeployObserverConfig(t, 15*time.Millisecond, 200*time.Millisecond, time.Second)

		var (
			mu       sync.Mutex
			commands []string
		)
		runner := CommandRunnerFunc(func(_ context.Context, _ string, name string, args ...string) ([]byte, error) {
			argv := append([]string{name}, args...)
			cmdLine := strings.Join(argv, " ")
			mu.Lock()
			commands = append(commands, cmdLine)
			mu.Unlock()

			if len(argv) == 6 && argv[0] == "docker" && argv[1] == "image" && argv[2] == "inspect" && argv[3] == "--format" && argv[4] == localImageDigestFormat {
				if argv[5] != "nginx:1.27" {
					t.Errorf("unexpected image inspected during scoped deploy: %q", argv[5])
					return nil, errors.New("Error: No such image")
				}
				return []byte("amd64\nnginx@sha256:2222333344445555666677778888999900001111aaaabbbbccccddddeeeeffff\n"), nil
			}
			if len(argv) == 6 && argv[0] == "docker" && argv[1] == "compose" && argv[2] == "ps" && argv[3] == "--all" && argv[4] == "--format=json" {
				if argv[5] != "web" {
					t.Errorf("unexpected service probed during scoped deploy: %q", argv[5])
					return []byte(`[]`), nil
				}
				return []byte(`[{"Service":"web","State":"running","Health":"healthy","Image":"nginx:1.27"}]`), nil
			}
			return nil, fmt.Errorf("unexpected command: %s", cmdLine)
		})

		root := t.TempDir()
		controller := newCallController(t, root, runner, nil)
		release := make(chan struct{})
		controller.deployStarter = func(_ string, _ io.Writer, _ ...string) (func() error, func() error, error) {
			return func() error { <-release; return nil }, func() error { return nil }, nil
		}

		req := `{"action":"deploy-start","app_id":"halo","services":["web"],"compose":"services:\n  web:\n    image: nginx:1.27\n  db:\n    image: postgres:16\n"}`
		raw, err := controller.Call(context.Background(), "generation-1", pluginCallComposeName, []byte(req))
		if err != nil {
			t.Fatal(err)
		}
		var initial DeployProgress
		if err := json.Unmarshal(raw, &initial); err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(initial.Logs, "目标服务：web") || !strings.Contains(initial.Logs, "目标镜像（1）：nginx:1.27") {
			t.Fatalf("scoped startup logs missing target service/image:\n%s", initial.Logs)
		}
		if strings.Contains(initial.Logs, "postgres:16") {
			t.Fatalf("scoped startup logs should not list unselected service image:\n%s", initial.Logs)
		}

		p := pollDeployProgressUntil(t, controller, "halo", "scoped service image ready and container observed", func(p DeployProgress) bool {
			return p.Phase == deployPhaseStarting &&
				strings.Contains(p.Logs, "镜像已本地就绪：nginx:1.27") &&
				strings.Contains(p.Logs, "镜像已全部就绪") &&
				strings.Contains(p.Logs, "容器 web：运行中 · 健康 (running / healthy)")
		})
		if strings.Contains(p.Logs, "postgres:16") || strings.Contains(p.Logs, "等待镜像拉取") {
			t.Fatalf("scoped observer logs included unselected image:\n%s", p.Logs)
		}

		close(release)
		pollDeployProgressUntil(t, controller, "halo", "deploy succeeded", func(p DeployProgress) bool {
			return p.Phase == deployPhaseSucceeded
		})

		// Verify full compose images are still retained in used-images tracking.
		used := loadUsedImages(root, "halo")
		if len(used) != 2 || used[0] != "nginx:1.27" || used[1] != "postgres:16" {
			t.Fatalf("used images = %v, want [nginx:1.27 postgres:16]", used)
		}
		mu.Lock()
		gotCmds := append([]string(nil), commands...)
		mu.Unlock()
		if len(gotCmds) == 0 {
			t.Fatal("expected observer commands during scoped deploy")
		}
	})

	t.Run("templated_image_refs_skip_inspect_while_concrete_images_and_containers_progress", func(t *testing.T) {
		withFastDeployObserverConfig(t, 15*time.Millisecond, 200*time.Millisecond, time.Second)

		runner := CommandRunnerFunc(func(_ context.Context, _ string, name string, args ...string) ([]byte, error) {
			argv := append([]string{name}, args...)
			if len(argv) == 6 && argv[0] == "docker" && argv[1] == "image" && argv[2] == "inspect" && argv[3] == "--format" && argv[4] == localImageDigestFormat {
				if strings.Contains(argv[5], "$") {
					t.Errorf("observer must not pass unexpanded template ref to image inspect: %q", argv[5])
					return nil, errors.New("Error: No such image")
				}
				if argv[5] == "redis:7" {
					return []byte("amd64\nredis@sha256:3333444455556666777788889999000011112222aaaabbbbccccddddeeeeffff\n"), nil
				}
				return nil, fmt.Errorf("unexpected image inspect: %q", argv[5])
			}
			if len(argv) == 6 && argv[0] == "docker" && argv[1] == "compose" && argv[2] == "ps" && argv[3] == "--all" && argv[4] == "--format=json" {
				if argv[5] == "web" {
					return []byte(`[{"Service":"web","State":"created","Image":"nginx:1.27"}]`), nil
				}
				if argv[5] == "cache" {
					return []byte(`[{"Service":"cache","State":"running","Image":"redis:7"}]`), nil
				}
			}
			return nil, fmt.Errorf("unexpected command: %v", argv)
		})

		controller := newCallController(t, t.TempDir(), runner, nil)
		release := make(chan struct{})
		controller.deployStarter = func(_ string, _ io.Writer, _ ...string) (func() error, func() error, error) {
			return func() error { <-release; return nil }, func() error { return nil }, nil
		}

		req := `{"action":"deploy-start","app_id":"halo","compose":"services:\n  web:\n    image: nginx:${NGINX_TAG}\n  cache:\n    image: redis:7\n"}`
		if _, err := controller.Call(context.Background(), "generation-1", pluginCallComposeName, []byte(req)); err != nil {
			t.Fatal(err)
		}

		p := pollDeployProgressUntil(t, controller, "halo", "concrete image ready and templated service container observed", func(p DeployProgress) bool {
			return p.Phase == deployPhaseStarting &&
				strings.Contains(p.Logs, "镜像已本地就绪：redis:7") &&
				strings.Contains(p.Logs, "镜像已全部就绪") &&
				strings.Contains(p.Logs, "容器 web：已创建 (created)")
		})
		if strings.Contains(p.Logs, "等待镜像拉取") {
			t.Fatalf("templated image ref must not trigger missing-image wait log:\n%s", p.Logs)
		}

		close(release)
		pollDeployProgressUntil(t, controller, "halo", "deploy succeeded", func(p DeployProgress) bool {
			return p.Phase == deployPhaseSucceeded
		})
	})

	t.Run("all_templated_images_skip_inspect_and_capture_baseline_before_transition", func(t *testing.T) {
		withFastDeployObserverConfig(t, 15*time.Millisecond, 200*time.Millisecond, time.Second)

		var (
			mu        sync.Mutex
			psCalls   int
			psPayload = `[{"Service":"web","State":"running","Image":"nginx:1.26"}]`
		)
		runner := CommandRunnerFunc(func(_ context.Context, _ string, name string, args ...string) ([]byte, error) {
			argv := append([]string{name}, args...)
			if len(argv) >= 3 && argv[0] == "docker" && argv[1] == "image" && argv[2] == "inspect" {
				t.Errorf("observer must not invoke image inspect when all target images are templated: %v", argv)
				return nil, errors.New("Error: No such image")
			}
			if len(argv) == 6 && argv[0] == "docker" && argv[1] == "compose" && argv[2] == "ps" && argv[3] == "--all" && argv[4] == "--format=json" && argv[5] == "web" {
				mu.Lock()
				psCalls++
				out := psPayload
				mu.Unlock()
				return []byte(out), nil
			}
			return nil, fmt.Errorf("unexpected command: %v", argv)
		})

		controller := newCallController(t, t.TempDir(), runner, nil)
		release := make(chan struct{})
		controller.deployStarter = func(_ string, _ io.Writer, _ ...string) (func() error, func() error, error) {
			return func() error { <-release; return nil }, func() error { return nil }, nil
		}

		req := `{"action":"deploy-start","app_id":"halo","compose":"services:\n  web:\n    image: nginx:${NGINX_TAG}\n"}`
		if _, err := controller.Call(context.Background(), "generation-1", pluginCallComposeName, []byte(req)); err != nil {
			t.Fatal(err)
		}

		deadline := time.Now().Add(2 * time.Second)
		for {
			mu.Lock()
			seenPS := psCalls
			mu.Unlock()
			if seenPS >= 2 {
				break
			}
			if time.Now().After(deadline) {
				t.Fatalf("timed out waiting for baseline ps ticks; psCalls=%d", seenPS)
			}
			time.Sleep(10 * time.Millisecond)
		}

		// Pre-existing container should not prematurely flip phase to starting.
		raw, err := controller.Call(context.Background(), "generation-1", pluginCallComposeName, []byte(`{"action":"deploy-status","app_id":"halo"}`))
		if err != nil {
			t.Fatal(err)
		}
		var before DeployProgress
		if err := json.Unmarshal(raw, &before); err != nil {
			t.Fatal(err)
		}
		if before.Phase != deployPhasePulling || strings.Contains(before.Logs, "容器 web：") {
			t.Fatalf("baseline pre-existing container should not prematurely transition; progress=%#v", before)
		}

		mu.Lock()
		psPayload = `[{"Service":"web","State":"created","Image":"nginx:1.27"}]`
		mu.Unlock()

		pollDeployProgressUntil(t, controller, "halo", "container transition after baseline", func(p DeployProgress) bool {
			return p.Phase == deployPhaseStarting && strings.Contains(p.Logs, "容器 web：已创建 (created)")
		})

		close(release)
		pollDeployProgressUntil(t, controller, "halo", "deploy succeeded", func(p DeployProgress) bool {
			return p.Phase == deployPhaseSucceeded
		})
	})
}
