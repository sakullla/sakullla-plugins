package dockerapp

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
)

const (
	deployPhasePreparing = "preparing"
	deployPhasePulling   = "pulling"
	deployPhaseStarting  = "starting"
	deployPhaseSucceeded = "succeeded"
	deployPhaseFailed    = "failed"
	deployPhaseCancelled = "cancelled"

	deployLogName    = "deploy.log"
	deployStatusName = "deploy-status.json"
	deployLogTail    = 12 << 10
)

// DeployProgress is the public state of one Compose apply. The log is the
// tail of `docker compose up`, so a slow registry stays visible instead of
// looking like a stuck request.
type DeployProgress struct {
	AppID   string `json:"app_id,omitempty"`
	Phase   string `json:"phase"`
	Message string `json:"message,omitempty"`
	Logs    string `json:"logs,omitempty"`
	Error   string `json:"error,omitempty"`
}

// DeploySupervisor starts and watches a Compose apply on the target Agent.
// The apply keeps running after the plugin call that started it returns.
type DeploySupervisor interface {
	StartDeploy(context.Context, App) (DeployProgress, error)
	DeployStatus(context.Context, App) (DeployProgress, error)
	CancelDeploy(context.Context, App) error
}

type deployProcessStarter func(dir string, output io.Writer, args ...string) (wait func() error, stop func() error, err error)

type activeDeploy struct {
	stop     func() error
	cancel   bool
	finished chan struct{}
	target   [sha256.Size]byte
}

type deployStatusFile struct {
	Phase string `json:"phase"`
	Error string `json:"error,omitempty"`
}

// pendingDeploy remembers a Compose document until the background apply
// finishes, so the catalog is not marked running while the image is still pulling.
type pendingDeploy struct {
	spec       ComposeDeploySpec
	report     AgentEngineReport
	autoUpdate bool
	existing   App
}

type redactingWriter struct {
	mu        sync.Mutex
	dst       io.Writer
	pendingCR bool
}

func (writer *redactingWriter) Write(payload []byte) (int, error) {
	if len(payload) == 0 {
		return 0, nil
	}
	writer.mu.Lock()
	defer writer.mu.Unlock()
	text := string(payload)
	if writer.pendingCR {
		writer.pendingCR = false
		text = strings.TrimPrefix(text, "\n")
	}
	if strings.HasSuffix(text, "\r") {
		writer.pendingCR = true
	}
	text = redactDeployLog(normalizeDeployLogChunk(text))
	if text != "" {
		if _, err := io.WriteString(writer.dst, text); err != nil {
			return 0, err
		}
	}
	return len(payload), nil
}

func normalizeDeployLogChunk(text string) string {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	return strings.ReplaceAll(text, "\r", "\n")
}

var deploySecretPattern = regexp.MustCompile(`(?i)\b(password|passwd|secret|token|access_key)\s*[:=]\s*\S+`)

func redactDeployLog(text string) string {
	return deploySecretPattern.ReplaceAllString(text, "$1=***")
}

func deployPhaseMessage(phase string) string {
	switch phase {
	case deployPhasePulling:
		return "正在拉取镜像。仓库较慢时会一直停留在这一步，日志会继续刷新。"
	case deployPhaseStarting:
		return "镜像已就绪，正在创建并启动容器。"
	case deployPhaseSucceeded:
		return "部署完成。"
	case deployPhaseFailed:
		return "部署失败。"
	case deployPhaseCancelled:
		return "部署命令已停止。"
	default:
		return "正在准备应用工作区。"
	}
}

func refineDeployPhase(phase, logs string) string {
	switch phase {
	case deployPhaseSucceeded, deployPhaseFailed, deployPhaseCancelled:
		return phase
	}
	lines := strings.Split(normalizeDeployLogChunk(logs), "\n")
	for index := len(lines) - 1; index >= 0; index-- {
		line := lines[index]
		if strings.Contains(line, "Started") ||
			strings.Contains(line, "Starting") ||
			strings.Contains(line, "Creating") ||
			strings.Contains(line, "Created") ||
			strings.Contains(line, "Recreating") ||
			strings.Contains(line, "Recreated") ||
			strings.Contains(line, "Running") ||
			strings.Contains(line, "Healthy") ||
			strings.Contains(line, "Container ") {
			return deployPhaseStarting
		}
		if strings.Contains(line, "Pulling") ||
			strings.Contains(line, "Pulled") ||
			strings.Contains(line, "Downloading") ||
			strings.Contains(line, "Extracting") ||
			strings.Contains(line, "Verifying") ||
			strings.Contains(line, "Waiting") ||
			strings.Contains(line, "fs layer") {
			return deployPhasePulling
		}
	}
	if phase == "" {
		return deployPhasePreparing
	}
	return phase
}

func (controller *Controller) deployRunMap() map[string]*activeDeploy {
	if controller.deployRuns == nil {
		controller.deployRuns = map[string]*activeDeploy{}
	}
	return controller.deployRuns
}

func deployTerminal(phase string) bool {
	switch phase {
	case deployPhaseSucceeded, deployPhaseFailed, deployPhaseCancelled:
		return true
	default:
		return false
	}
}

func (controller *Controller) startComposeDeploy(root string, request composeCallRequest) ([]byte, error) {
	args, err := scopedComposeUpArgs(request.Services, imageDigestSuffix(request.Image) != "")
	if err != nil {
		return nil, err
	}
	controller.deployMu.Lock()
	defer controller.deployMu.Unlock()
	var target [sha256.Size]byte
	if len(request.Services) > 0 {
		target = sha256.Sum256([]byte(strings.Join(request.Services, ",") + "\x00" + request.Compose + "\x00" + request.Env))
	}
	if pull := controller.pullJobs[request.AppID]; pull != nil && !pull.finished() {
		return nil, ErrReconcilePending
	}
	if active := controller.deployRuns[request.AppID]; active != nil {
		if active.target != target {
			return nil, ErrReconcilePending
		}
		return controller.deployProgressJSON(root, request.AppID)
	}
	if len(request.Services) > 0 {
		dir, err := AppWorkDir(root, request.AppID)
		if err != nil {
			return nil, err
		}
		request.Compose = preserveUnselectedPublishedPins(dir, request.Compose, request.Services)
	}
	previous := existingWorkspaceImages(root, request.AppID)
	workspace, err := PrepareAppWorkspace(root, request.AppID, request.Compose)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(request.Env) != "" {
		if err := writeAppEnvironment(workspace.Dir, request.Env); err != nil {
			return nil, err
		}
	}
	current := composeImageRefs(request.Compose)
	recordUsedImages(root, request.AppID, append(previous, current...))

	logFile, err := os.Create(filepath.Join(workspace.Dir, deployLogName))
	if err != nil {
		return nil, err
	}
	if err := writeDeployStatus(workspace.Dir, deployStatusFile{Phase: deployPhasePreparing}); err != nil {
		_ = logFile.Close()
		return nil, err
	}
	starter := controller.deployStarter
	if starter == nil {
		starter = defaultDeployStarter
	}
	wait, stop, err := starter(workspace.Dir, &redactingWriter{dst: logFile}, args...)
	if err != nil || wait == nil || stop == nil {
		_ = logFile.Close()
		_ = writeDeployStatus(workspace.Dir, deployStatusFile{Phase: deployPhaseFailed, Error: "未能启动 docker compose"})
		if err == nil {
			err = errors.New("compose deploy did not start")
		}
		return nil, err
	}
	run := &activeDeploy{stop: stop, finished: make(chan struct{}), target: target}
	controller.deployRunMap()[request.AppID] = run
	_ = writeDeployStatus(workspace.Dir, deployStatusFile{Phase: deployPhasePulling})
	go controller.finishComposeDeploy(run, wait, logFile, root, workspace.Dir, request.AppID, previous, current, request.KeepImages)
	return json.Marshal(controller.readDeployProgress(request.AppID, workspace.Dir))
}

func (controller *Controller) finishComposeDeploy(run *activeDeploy, wait func() error, logFile *os.File, root, dir, appID string, previous, current, keep []string) {
	err := wait()
	_ = logFile.Close()
	controller.deployMu.Lock()
	cancelled := run.cancel
	controller.deployMu.Unlock()
	status := deployStatusFile{Phase: deployPhaseSucceeded}
	if cancelled && err != nil {
		status.Phase = deployPhaseCancelled
	} else if err != nil {
		status.Phase = deployPhaseFailed
		status.Error = "部署失败"
	} else if recErr := recordPublishedImages(dir); recErr != nil {
		status.Phase = deployPhaseFailed
		status.Error = "容器已启动，但记录发布镜像失败"
	} else {
		retained := append(append([]string{}, current...), keep...)
		controller.reclaimUnusedImages(context.Background(), root, "", staleImageRefs(previous, current), retained)
		rewriteUsedImages(root, appID, current)
	}
	controller.deployMu.Lock()
	defer controller.deployMu.Unlock()
	_ = writeDeployStatus(dir, status)
	delete(controller.deployRuns, appID)
	close(run.finished)
}

func (controller *Controller) composeDeployStatus(root string, request composeCallRequest) ([]byte, error) {
	controller.deployMu.Lock()
	defer controller.deployMu.Unlock()
	return controller.deployProgressJSON(root, request.AppID)
}

func (controller *Controller) deployProgressJSON(root, appID string) ([]byte, error) {
	dir, err := AppWorkDir(root, appID)
	if err != nil {
		return nil, err
	}
	return json.Marshal(controller.readDeployProgress(appID, dir))
}

func (controller *Controller) cancelComposeDeploy(ctx context.Context, root string, request composeCallRequest) ([]byte, error) {
	controller.deployMu.Lock()
	run := controller.deployRuns[request.AppID]
	if run != nil && !run.cancel {
		if err := run.stop(); err != nil {
			controller.deployMu.Unlock()
			return nil, err
		}
		run.cancel = true
	}
	controller.deployMu.Unlock()
	if run != nil {
		select {
		case <-run.finished:
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
	return controller.composeDeployStatus(root, request)
}

func (controller *Controller) readDeployProgress(appID, dir string) DeployProgress {
	status := deployStatusFile{Phase: deployPhasePreparing}
	if payload, err := os.ReadFile(filepath.Join(dir, deployStatusName)); err == nil {
		_ = json.Unmarshal(payload, &status)
	}
	logs := tailDeployLog(filepath.Join(dir, deployLogName))
	phase := refineDeployPhase(status.Phase, logs)
	progress := DeployProgress{
		AppID:   appID,
		Phase:   phase,
		Message: deployPhaseMessage(phase),
		Logs:    logs,
		Error:   strings.TrimSpace(status.Error),
	}
	if phase == deployPhaseFailed && progress.Error == "" {
		progress.Error = "部署失败"
	}
	return progress
}

func writeDeployStatus(dir string, status deployStatusFile) error {
	payload, err := json.Marshal(status)
	if err != nil {
		return err
	}
	target := filepath.Join(dir, deployStatusName)
	temporary := target + ".tmp"
	if err := os.WriteFile(temporary, payload, 0o644); err != nil {
		return err
	}
	return os.Rename(temporary, target)
}

func tailDeployLog(path string) string {
	file, err := os.Open(path)
	if err != nil {
		return ""
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil || info.Size() == 0 {
		return ""
	}
	start := int64(0)
	if info.Size() > deployLogTail {
		start = info.Size() - deployLogTail
	}
	buffer := make([]byte, info.Size()-start)
	if _, err := file.ReadAt(buffer, start); err != nil && !errors.Is(err, io.EOF) {
		return ""
	}
	text := redactDeployLog(normalizeDeployLogChunk(string(buffer)))
	if start > 0 {
		if index := strings.IndexByte(text, '\n'); index >= 0 {
			text = text[index+1:]
		}
		text = "…\n" + text
	}
	return text
}

func defaultDeployStarter(dir string, output io.Writer, args ...string) (func() error, func() error, error) {
	command := exec.Command("docker", args...)
	command.Dir = dir
	command.Env = append(os.Environ(),
		"COMPOSE_PROGRESS=plain",
		"COMPOSE_ANSI=never",
		"BUILDKIT_PROGRESS=plain",
	)
	command.Stdout = output
	command.Stderr = output
	detachProcess(command)
	if err := command.Start(); err != nil {
		return nil, nil, err
	}
	return command.Wait, func() error { return stopProcess(command) }, nil
}
