package dockerapp

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"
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

	defaultDeployObserverInterval         = 2 * time.Second
	defaultDeployObserverSilenceThreshold = 5 * time.Second
	defaultDeployObserverProbeTimeout     = 4 * time.Second
)

var (
	deployObserverMu               sync.RWMutex
	deployObserverInterval         = defaultDeployObserverInterval
	deployObserverSilenceThreshold = defaultDeployObserverSilenceThreshold
	deployObserverProbeTimeout     = defaultDeployObserverProbeTimeout
	deployClock                    = time.Now
)

func currentDeployObserverConfig() (interval, silenceThreshold, probeTimeout time.Duration) {
	deployObserverMu.RLock()
	interval = deployObserverInterval
	silenceThreshold = deployObserverSilenceThreshold
	probeTimeout = deployObserverProbeTimeout
	deployObserverMu.RUnlock()
	if interval <= 0 {
		interval = defaultDeployObserverInterval
	}
	if silenceThreshold <= 0 {
		silenceThreshold = defaultDeployObserverSilenceThreshold
	}
	if probeTimeout <= 0 {
		probeTimeout = defaultDeployObserverProbeTimeout
	}
	return interval, silenceThreshold, probeTimeout
}

func deployNowTime() time.Time {
	deployObserverMu.RLock()
	clock := deployClock
	deployObserverMu.RUnlock()
	if clock == nil {
		return time.Now()
	}
	return clock()
}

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
	stop           func() error
	cancelObserver context.CancelFunc
	cancel         bool
	finished       chan struct{}
	target         [sha256.Size]byte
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
	mu                 sync.Mutex
	dst                io.Writer
	pendingCR          bool
	needLeadingNewline bool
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
		writer.needLeadingNewline = !strings.HasSuffix(text, "\n")
	}
	return len(payload), nil
}

func (writer *redactingWriter) writeMilestone(at time.Time, message string) {
	message = strings.TrimSpace(message)
	if writer == nil || message == "" {
		return
	}
	line := fmt.Sprintf("[%s] %s\n", at.Format("15:04:05"), message)
	line = redactDeployLog(normalizeDeployLogChunk(line))
	writer.mu.Lock()
	defer writer.mu.Unlock()
	writer.pendingCR = false
	if writer.needLeadingNewline {
		_, _ = io.WriteString(writer.dst, "\n")
	}
	_, _ = io.WriteString(writer.dst, line)
	writer.needLeadingNewline = false
}

type deployChildWriter struct {
	writer             *redactingWriter
	lastOutputUnixNano atomic.Int64
}

func (child *deployChildWriter) Write(payload []byte) (int, error) {
	if len(payload) > 0 {
		child.lastOutputUnixNano.Store(deployNowTime().UnixNano())
	}
	return child.writer.Write(payload)
}

func (child *deployChildWriter) lastOutputTime() time.Time {
	if child == nil {
		return time.Time{}
	}
	nanos := child.lastOutputUnixNano.Load()
	if nanos == 0 {
		return time.Time{}
	}
	return time.Unix(0, nanos)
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
			strings.Contains(line, "Container ") ||
			strings.Contains(line, "镜像已全部就绪") ||
			strings.Contains(line, "容器 ") {
			return deployPhaseStarting
		}
		if strings.Contains(line, "Pulling") ||
			strings.Contains(line, "Pulled") ||
			strings.Contains(line, "Downloading") ||
			strings.Contains(line, "Extracting") ||
			strings.Contains(line, "Verifying") ||
			strings.Contains(line, "Waiting") ||
			strings.Contains(line, "fs layer") ||
			strings.Contains(line, "等待镜像拉取") {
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
	targetImages := dedupeDeployStrings(current)
	writer := &redactingWriter{dst: logFile}
	writeDeployStartupLogs(writer, request.AppID, strings.TrimSpace(request.Env) != "", targetImages, request.Services, args)
	childOut := &deployChildWriter{writer: writer}
	starter := controller.deployStarter
	if starter == nil {
		starter = defaultDeployStarter
	}
	wait, stop, err := starter(workspace.Dir, childOut, args...)
	if err != nil || wait == nil || stop == nil {
		writer.writeMilestone(deployNowTime(), "未能启动 docker compose。")
		_ = logFile.Close()
		_ = writeDeployStatus(workspace.Dir, deployStatusFile{Phase: deployPhaseFailed, Error: "未能启动 docker compose"})
		if err == nil {
			err = errors.New("compose deploy did not start")
		}
		return nil, err
	}
	obsCtx, obsCancel := context.WithCancel(context.Background())
	run := &activeDeploy{stop: stop, cancelObserver: obsCancel, finished: make(chan struct{}), target: target}
	controller.deployRunMap()[request.AppID] = run
	_ = writeDeployStatus(workspace.Dir, deployStatusFile{Phase: deployPhasePulling})
	services := append([]string(nil), request.Services...)
	go controller.finishComposeDeploy(obsCtx, obsCancel, run, wait, writer, childOut, logFile, root, workspace.Dir, request.AppID, previous, current, targetImages, services, request.KeepImages)
	return json.Marshal(controller.readDeployProgress(request.AppID, workspace.Dir))
}

func (controller *Controller) finishComposeDeploy(
	obsCtx context.Context,
	obsCancel context.CancelFunc,
	run *activeDeploy,
	wait func() error,
	writer *redactingWriter,
	childOut *deployChildWriter,
	logFile *os.File,
	root, dir, appID string,
	previous, current, targetImages, services, keep []string,
) {
	obsDone := make(chan struct{})
	go func() {
		defer close(obsDone)
		controller.observeDeployProgress(obsCtx, run, writer, childOut, dir, appID, targetImages, services)
	}()
	err := wait()
	obsCancel()
	<-obsDone
	controller.deployMu.Lock()
	cancelled := run.cancel
	controller.deployMu.Unlock()
	status := deployStatusFile{Phase: deployPhaseSucceeded}
	if cancelled && err != nil {
		status.Phase = deployPhaseCancelled
		writer.writeMilestone(deployNowTime(), "部署已取消。")
	} else if err != nil {
		status.Phase = deployPhaseFailed
		status.Error = "部署失败"
		writer.writeMilestone(deployNowTime(), "部署失败。")
	} else if recErr := recordPublishedImages(dir); recErr != nil {
		status.Phase = deployPhaseFailed
		status.Error = "容器已启动，但记录发布镜像失败"
		writer.writeMilestone(deployNowTime(), "容器已启动，但记录发布镜像失败。")
	} else {
		retained := append(append([]string{}, current...), keep...)
		controller.reclaimUnusedImages(context.Background(), root, "", staleImageRefs(previous, current), retained)
		rewriteUsedImages(root, appID, current)
		writer.writeMilestone(deployNowTime(), "部署已完成。")
	}
	_ = logFile.Close()
	controller.deployMu.Lock()
	defer controller.deployMu.Unlock()
	_ = writeDeployStatus(dir, status)
	delete(controller.deployRuns, appID)
	close(run.finished)
}

func writeDeployStartupLogs(writer *redactingWriter, appID string, hasEnv bool, targetImages, services, args []string) {
	now := deployNowTime()
	if hasEnv {
		writer.writeMilestone(now, fmt.Sprintf("工作区已同步（应用 %s，包含 .env）", appID))
	} else {
		writer.writeMilestone(now, fmt.Sprintf("工作区已同步（应用 %s）", appID))
	}
	if len(services) > 0 {
		writer.writeMilestone(now, fmt.Sprintf("目标服务：%s", strings.Join(services, ", ")))
	}
	if len(targetImages) > 0 {
		writer.writeMilestone(now, fmt.Sprintf("目标镜像（%d）：%s", len(targetImages), strings.Join(targetImages, ", ")))
	}
	if len(args) > 0 {
		writer.writeMilestone(now, fmt.Sprintf("执行命令：docker %s", strings.Join(args, " ")))
	}
}

func dedupeDeployStrings(values []string) []string {
	if len(values) == 0 {
		return nil
	}
	seen := make(map[string]struct{}, len(values))
	result := make([]string, 0, len(values))
	for _, value := range values {
		trimmed := strings.TrimSpace(value)
		if trimmed == "" {
			continue
		}
		if _, ok := seen[trimmed]; ok {
			continue
		}
		seen[trimmed] = struct{}{}
		result = append(result, trimmed)
	}
	return result
}

func (controller *Controller) updateActiveDeployPhase(run *activeDeploy, dir, appID, phase string) {
	controller.deployMu.Lock()
	defer controller.deployMu.Unlock()
	if controller.deployRuns[appID] != run || run.cancel {
		return
	}
	_ = writeDeployStatus(dir, deployStatusFile{Phase: phase})
}

func parseInspectImageID(output []byte) string {
	lines := strings.Split(normalizeDeployLogChunk(string(output)), "\n")
	for i := len(lines) - 1; i >= 0; i-- {
		line := strings.TrimSpace(lines[i])
		if line == "" || strings.HasPrefix(line, "WARN[") || line == "<no value>" {
			continue
		}
		return line
	}
	return ""
}

type observedComposeServiceState struct {
	signature string
	summary   string
}

func formatDeployContainerState(row composeContainerStatus) string {
	state := strings.ToLower(strings.TrimSpace(row.State))
	health := strings.ToLower(strings.TrimSpace(row.Health))
	switch state {
	case "created":
		return "已创建 (created)"
	case "running":
		switch health {
		case "healthy":
			return "运行中 · 健康 (running / healthy)"
		case "starting":
			return "运行中 · 健康检查中 (running / starting)"
		case "unhealthy":
			return "运行中 · 不健康 (running / unhealthy)"
		default:
			return "运行中 (running)"
		}
	case "restarting":
		return "重启中 (restarting)"
	case "exited":
		if row.ExitCode != 0 {
			return fmt.Sprintf("已退出 (exited, code=%d)", row.ExitCode)
		}
		return "已退出 (exited)"
	case "paused":
		return "已暂停 (paused)"
	case "removing":
		return "移除中 (removing)"
	case "dead":
		return "异常终止 (dead)"
	default:
		if state != "" {
			return state
		}
		return "状态更新中"
	}
}

func summarizeObservedComposeContainers(rows []composeContainerStatus, serviceFilter map[string]struct{}) map[string]observedComposeServiceState {
	grouped := make(map[string][]composeContainerStatus)
	for _, row := range rows {
		svc := strings.TrimSpace(row.Service)
		if svc == "" {
			continue
		}
		if len(serviceFilter) > 0 {
			if _, ok := serviceFilter[svc]; !ok {
				continue
			}
		}
		grouped[svc] = append(grouped[svc], row)
	}
	result := make(map[string]observedComposeServiceState, len(grouped))
	for svc, items := range grouped {
		sort.Slice(items, func(i, j int) bool {
			if items[i].State != items[j].State {
				return items[i].State < items[j].State
			}
			if items[i].Health != items[j].Health {
				return items[i].Health < items[j].Health
			}
			if items[i].ExitCode != items[j].ExitCode {
				return items[i].ExitCode < items[j].ExitCode
			}
			return items[i].Image < items[j].Image
		})
		sigs := make([]string, 0, len(items))
		summaries := make([]string, 0, len(items))
		for _, item := range items {
			sigs = append(sigs, fmt.Sprintf("%s|%s|%d|%s",
				strings.ToLower(strings.TrimSpace(item.State)),
				strings.ToLower(strings.TrimSpace(item.Health)),
				item.ExitCode,
				strings.TrimSpace(item.Image),
			))
			summaries = append(summaries, formatDeployContainerState(item))
		}
		result[svc] = observedComposeServiceState{
			signature: strings.Join(sigs, ";"),
			summary:   strings.Join(summaries, " / "),
		}
	}
	return result
}

func (controller *Controller) observeDeployProgress(
	ctx context.Context,
	run *activeDeploy,
	writer *redactingWriter,
	childOut *deployChildWriter,
	dir, appID string,
	targetImages, scopedServices []string,
) {
	interval, silenceThreshold, probeTimeout := currentDeployObserverConfig()
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	serviceFilter := make(map[string]struct{}, len(scopedServices))
	for _, svc := range scopedServices {
		if trimmed := strings.TrimSpace(svc); trimmed != "" {
			serviceFilter[trimmed] = struct{}{}
		}
	}

	startedAt := deployNowTime()
	lastChildActivity := startedAt
	silenceNotified := false

	imageState := make(map[string]string, len(targetImages))
	allImagesReady := len(targetImages) == 0
	allImagesReadyAnnounced := len(targetImages) == 0
	containerBaselineCaptured := false
	lastContainerSig := make(map[string]string)

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
		if ctx.Err() != nil {
			return
		}

		if childLast := childOut.lastOutputTime(); !childLast.IsZero() && childLast.After(lastChildActivity) {
			lastChildActivity = childLast
			silenceNotified = false
		}

		progressed := false

		if len(targetImages) > 0 {
			readyCount := 0
			for _, img := range targetImages {
				if ctx.Err() != nil {
					return
				}
				probeCtx, cancel := context.WithTimeout(ctx, probeTimeout)
				output, err := controller.runCommand(probeCtx, "", "docker", "image", "inspect", "--format", "{{.Id}}", img)
				cancel()
				if ctx.Err() != nil {
					return
				}
				imgID := parseInspectImageID(output)
				if err == nil && imgID != "" {
					readyCount++
					prev := imageState[img]
					if prev == "" || prev == "missing" {
						imageState[img] = imgID
						writer.writeMilestone(deployNowTime(), fmt.Sprintf("镜像已本地就绪：%s", img))
						progressed = true
					} else if prev != imgID {
						imageState[img] = imgID
						writer.writeMilestone(deployNowTime(), fmt.Sprintf("镜像已更新：%s", img))
						progressed = true
					}
				} else if imageState[img] == "" {
					imageState[img] = "missing"
					writer.writeMilestone(deployNowTime(), fmt.Sprintf("等待镜像拉取：%s", img))
					progressed = true
				}
			}
			if readyCount == len(targetImages) {
				allImagesReady = true
				if !allImagesReadyAnnounced {
					allImagesReadyAnnounced = true
					writer.writeMilestone(deployNowTime(), "镜像已全部就绪，正在创建或启动容器。")
					controller.updateActiveDeployPhase(run, dir, appID, deployPhaseStarting)
					progressed = true
				}
			}
		}

		if ctx.Err() != nil {
			return
		}
		probeCtx, cancel := context.WithTimeout(ctx, probeTimeout)
		psOut, psErr := controller.runCommand(probeCtx, dir, "docker", "compose", "ps", "--all", "--format=json")
		cancel()
		if ctx.Err() != nil {
			return
		}
		if psErr == nil {
			if rows, decErr := decodeComposeContainerStatuses(psOut); decErr == nil {
				observed := summarizeObservedComposeContainers(rows, serviceFilter)
				if !allImagesReady && !containerBaselineCaptured {
					for svc, state := range observed {
						lastContainerSig[svc] = state.signature
					}
					containerBaselineCaptured = true
				} else {
					containerBaselineCaptured = true
					serviceNames := make([]string, 0, len(observed))
					for svc := range observed {
						serviceNames = append(serviceNames, svc)
					}
					sort.Strings(serviceNames)
					for _, svc := range serviceNames {
						cur := observed[svc]
						if lastContainerSig[svc] == cur.signature {
							continue
						}
						lastContainerSig[svc] = cur.signature
						writer.writeMilestone(deployNowTime(), fmt.Sprintf("容器 %s：%s", svc, cur.summary))
						controller.updateActiveDeployPhase(run, dir, appID, deployPhaseStarting)
						progressed = true
					}
				}
			}
		}

		if childLast := childOut.lastOutputTime(); !childLast.IsZero() && childLast.After(lastChildActivity) {
			lastChildActivity = childLast
			silenceNotified = false
		}
		now := deployNowTime()
		if !progressed && !silenceNotified && now.Sub(lastChildActivity) >= silenceThreshold {
			if !allImagesReady && len(targetImages) > 0 {
				writer.writeMilestone(now, "部署命令仍在执行中（镜像拉取或校验阶段暂无新输出，继续等待中）。")
			} else {
				writer.writeMilestone(now, "部署命令仍在执行中（容器创建或停止等待阶段暂无新输出，继续等待中）。")
			}
			silenceNotified = true
		}
	}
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
		if run.cancelObserver != nil {
			run.cancelObserver()
		}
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
		"NO_COLOR=1",
	)
	command.Stdout = output
	command.Stderr = output
	detachProcess(command)
	if err := command.Start(); err != nil {
		return nil, nil, err
	}
	return command.Wait, func() error { return stopProcess(command) }, nil
}
