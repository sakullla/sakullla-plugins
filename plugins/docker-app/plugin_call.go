package dockerapp

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	pluginsdk "github.com/sakullla/nginx-reverse-emby/plugin-sdk/go"
)

var (
	_                  pluginsdk.RPCPluginCaller = (*Controller)(nil)
	removeAppWorkspace                           = os.RemoveAll
)

// CommandRunner executes Agent-local commands for the execution face.
// Tests inject a fake; production defaults to the process PATH.
type CommandRunner interface {
	Run(ctx context.Context, dir, name string, args ...string) ([]byte, error)
}

// CommandRunnerFunc adapts a function to CommandRunner.
type CommandRunnerFunc func(ctx context.Context, dir, name string, args ...string) ([]byte, error)

func (function CommandRunnerFunc) Run(ctx context.Context, dir, name string, args ...string) ([]byte, error) {
	return function(ctx, dir, name, args...)
}

type execCommandRunner struct{}

func (execCommandRunner) Run(ctx context.Context, dir, name string, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, name, args...)
	if strings.TrimSpace(dir) != "" {
		cmd.Dir = dir
	}
	return cmd.CombinedOutput()
}

type composeCallRequest struct {
	Action        string                    `json:"action"`
	AgentID       string                    `json:"agent_id"`
	AppID         string                    `json:"app_id"`
	Apps          []composeRuntimeBatchItem `json:"apps,omitempty"`
	Compose       string                    `json:"compose"`
	Env           string                    `json:"env"`
	WorkDir       string                    `json:"workdir"`
	Service       string                    `json:"service"`
	Services      []string                  `json:"services,omitempty"`
	Fence         uint64                    `json:"fence"`
	Image         string                    `json:"image"`
	Images        []string                  `json:"images"`
	KeepImages    []string                  `json:"keep_images"`
	InstanceID    string                    `json:"instance_id"`
	RuleRef       string                    `json:"rule_ref"`
	IfLogsTag     string                    `json:"if_logs_tag,omitempty"`
	Tail          int                       `json:"tail,omitempty"`
	Since         string                    `json:"since,omitempty"`
	Until         string                    `json:"until,omitempty"`
	Timestamps    bool                      `json:"timestamps,omitempty"`
	Color         bool                      `json:"color,omitempty"`
	Wait          bool                      `json:"wait,omitempty"`
	ContainerIDs  []string                  `json:"container_ids,omitempty"`
	ManagedAppIDs []string                  `json:"managed_app_ids,omitempty"`
}

type imageCallRequest struct {
	Action  string `json:"action"`
	AgentID string `json:"agent_id"`
	AppID   string `json:"app_id"`
	Image   string `json:"image"`
	Service string `json:"service"`
	Kind    string `json:"kind,omitempty"`
	Name    string `json:"name,omitempty"`
	Confirm bool   `json:"confirm"`
}

type filesCallRequest struct {
	Action   string `json:"action"`
	AgentID  string `json:"agent_id"`
	AppID    string `json:"app_id"`
	WorkDir  string `json:"workdir"`
	Path     string `json:"path"`
	Target   string `json:"target,omitempty"`
	Content  []byte `json:"content,omitempty"`
	UploadID string `json:"upload_id,omitempty"`
	Size     int64  `json:"size,omitempty"`
	Offset   int64  `json:"offset,omitempty"`
	Limit    int    `json:"limit,omitempty"`
	Data     []byte `json:"data,omitempty"`
	SHA256   string `json:"sha256,omitempty"`
}

type fileListEntry struct {
	Name string `json:"name"`
	Dir  bool   `json:"dir"`
}

const (
	localImageDigestFormat      = "{{.Architecture}}\n{{if .RepoDigests}}{{index .RepoDigests 0}}{{else}}{{.Id}}{{end}}"
	registryImagetoolsFormat    = "{{.Manifest.Digest}}"
	emptyImageDigestMessage     = "image digest is empty"
	imageObserveRequiredMessage = "image is required"
)

// Call is the Agent execution face. Host forwards plugin.call Name+Payload here.
func (controller *Controller) Call(ctx context.Context, generation, name string, payload []byte) ([]byte, error) {
	if controller == nil {
		return nil, ErrTypedHandlesUnavailable
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if name == agentJobReady {
		return json.Marshal(map[string]bool{"ready": true})
	}
	var job agentJobRequest
	if name == agentJobQuery || name == agentJobCancel || bytes.Contains(payload, []byte(`"agent_job_id"`)) {
		if json.Unmarshal(payload, &job) != nil {
			return nil, ErrTypedHandlesUnavailable
		}
		if job.Ticket != "" || name == agentJobQuery || name == agentJobCancel {
			return controller.callAgentJob(ctx, generation, name, payload, job)
		}
	}
	return controller.callDirect(ctx, name, payload)
}

func (controller *Controller) callDirect(ctx context.Context, name string, payload []byte) ([]byte, error) {
	switch strings.TrimSpace(name) {
	case pluginCallEngineName:
		return controller.callEngineReport(ctx, payload)
	case pluginCallComposeName:
		return controller.callCompose(ctx, payload)
	case pluginCallImageName:
		return controller.callImage(ctx, payload)
	case pluginCallFilesName:
		return controller.callFiles(ctx, payload)
	case pluginCallVolumeName:
		return controller.callVolume(ctx, payload)
	case pluginCallBackupPackName:
		return controller.callBackupPack(ctx, payload)
	case pluginCallBackupS3Name:
		return controller.callBackupS3(ctx, payload)
	case pluginCallBackupRestoreName:
		return controller.callBackupRestore(ctx, payload)
	default:
		return nil, fmt.Errorf("%w: plugin call name %q is unknown", ErrTypedHandlesUnavailable, name)
	}
}

func (controller *Controller) callEngineReport(ctx context.Context, payload []byte) ([]byte, error) {
	agentID, err := agentIDFromPayload(payload)
	if err != nil {
		return nil, err
	}
	report := AgentEngineReport{AgentID: agentID, Online: true}
	var (
		version string
	)
	if controller.agentEngineCacheTTL > 0 {
		raw, verErr := controller.runCachedAgentCommand(ctx, &controller.agentEngineVersionCache, controller.agentEngineCacheTTL, func(cmdCtx context.Context) ([]byte, error) {
			v, e := controller.dockerServerVersion(cmdCtx)
			if e != nil {
				return nil, e
			}
			return []byte(v), nil
		})
		if verErr != nil {
			err = verErr
		} else {
			version = string(raw)
		}
	} else {
		version, err = controller.dockerServerVersion(ctx)
	}
	if err != nil {
		if dockerExecutableMissing(err) {
			return marshalEngineReport(report)
		}
		return nil, fmt.Errorf("%w: docker engine probe failed", ErrTypedHandlesUnavailable)
	}
	report.Installed = true
	report.Version = version
	return marshalEngineReport(report)
}

func marshalEngineReport(report AgentEngineReport) ([]byte, error) {
	return json.Marshal(map[string]any{
		"agent_id": report.AgentID,
		"online":   report.Online,
		"engine": map[string]any{
			"installed": report.Installed,
			"version":   report.Version,
		},
	})
}

func dockerExecutableMissing(err error) bool {
	return errors.Is(err, exec.ErrNotFound)
}

func (controller *Controller) callCompose(ctx context.Context, payload []byte) ([]byte, error) {
	var request composeCallRequest
	if err := json.Unmarshal(payload, &request); err != nil {
		return nil, errors.New("compose payload is invalid")
	}
	action := strings.TrimSpace(request.Action)
	root := controller.callWorkDirRoot(request.WorkDir)
	switch action {
	case "runtime-status-batch":
		return controller.observeComposeRuntimeStatusBatch(ctx, root, request)
	case "stats-batch":
		return controller.callComposeStatsBatch(ctx, root, request)
	case "container-inspect":
		return controller.callComposeContainerInspect(ctx, root, request)
	case "unmanaged-discover":
		return controller.callComposeUnmanagedDiscover(ctx, root, request)
	case "container-stop":
		return controller.callComposeContainerStop(ctx, request)
	case "config-check":
		return controller.callComposeConfigCheck(ctx, root, request)
	}
	switch action {
	case "apply", "drain", "start", "stop", "restart", "remove", "deploy-start",
		"service-start", "service-stop", "service-restart", "service-recreate":
		controller.invalidateAgentDockerPSCache()
		controller.invalidateAgentStatsCache()
	}
	if !validID(request.AppID) {
		return nil, errors.New("compose app id is invalid")
	}
	switch action {
	case "apply":
		if strings.TrimSpace(request.Compose) == "" {
			return nil, ErrInvalidCompose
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
		if output, err := controller.runCommand(ctx, workspace.Dir, "docker", "compose", "up", "-d"); err != nil {
			return nil, composeCallFailure("apply", output, err)
		}
		if err := recordPublishedImages(workspace.Dir); err != nil {
			return nil, err
		}
		controller.reclaimUnusedImages(ctx, root, "", staleImageRefs(previous, current), append(append([]string{}, current...), request.KeepImages...))
		rewriteUsedImages(root, request.AppID, current)
		return json.Marshal(map[string]any{"accepted": true, "workdir": workspace.Dir})
	case "drain":
		return controller.callComposeDrain(ctx, root, request)
	case "start":
		dir, err := controller.composeActionWorkspace(root, request)
		if err != nil {
			return nil, err
		}
		// Compose up creates missing containers, starts stopped containers, and
		// recreates services whose image or configuration changed. Unlike
		// restart, it also applies the current Compose declaration.
		if output, err := controller.runCommand(ctx, dir, "docker", "compose", "up", "-d"); err != nil {
			return nil, composeCallFailure("start", output, err)
		}
		if err := recordPublishedImages(dir); err != nil {
			return nil, err
		}
		return json.Marshal(map[string]any{"accepted": true})
	case "stop", "restart", "remove", "pull", "ready", "remove-instance":
		dir, err := controller.composeActionWorkspace(root, request)
		if err != nil {
			return nil, err
		}
		args, err := composeCommandArgs(action)
		if err != nil {
			return nil, err
		}
		var reclaimCandidates []string
		if action == "remove" {
			reclaimCandidates = request.reclaimImageRefs(root, dir)
		}
		if output, err := controller.runCommand(ctx, dir, "docker", args...); err != nil {
			return nil, composeCallFailure(action, output, err)
		}
		if action == "remove" {
			controller.deployMu.Lock()
			delete(controller.pullJobs, request.AppID)
			controller.deployMu.Unlock()
			_ = removeAppWorkspace(dir)
			_ = os.Remove(publishedImagesFile(dir))
			removeUsedImagesFile(root, request.AppID)
			controller.reclaimUnusedImages(ctx, root, request.AppID, reclaimCandidates, request.KeepImages)
		}
		return json.Marshal(map[string]any{"accepted": true})
	case "service-start", "service-stop", "service-restart", "service-recreate":
		return controller.callComposeServiceAction(ctx, root, request)
	case "logs":
		return controller.callComposeLogs(ctx, root, request)
	case "start-instance":
		dir, err := controller.prepareComposeCallWorkspace(root, request)
		if err != nil {
			return nil, err
		}
		if output, err := controller.runCommand(ctx, dir, "docker", "compose", "up", "-d"); err != nil {
			return nil, composeCallFailure("start-instance", output, err)
		}
		if err := recordPublishedImages(dir); err != nil {
			return nil, err
		}
		instanceID := strings.TrimSpace(request.InstanceID)
		if instanceID == "" {
			instanceID = request.AppID
		}
		return json.Marshal(map[string]any{"accepted": true, "instance_id": instanceID})
	case "deploy-start":
		if strings.TrimSpace(request.Compose) == "" {
			return nil, ErrInvalidCompose
		}
		return controller.startComposeDeploy(root, request)
	case "deploy-status":
		return controller.composeDeployStatus(root, request)
	case "deploy-cancel":
		return controller.cancelComposeDeploy(ctx, root, request)
	case "pull-start":
		return controller.startComposePull(root, request)
	case "pull-status":
		return controller.composePullStatus(request)
	case "observe-service":
		return controller.observeComposeService(ctx, root, request)
	case "runtime-status":
		return controller.observeComposeRuntimeStatus(ctx, root, request)
	case "inspect":
		dir, err := controller.prepareComposeCallWorkspace(root, request)
		if err != nil {
			return nil, err
		}
		if output, err := controller.runCommand(ctx, dir, "docker", "compose", "ps"); err != nil {
			return nil, composeCallFailure("inspect", output, err)
		}
		instanceID := strings.TrimSpace(request.InstanceID)
		if instanceID == "" {
			instanceID = request.AppID
		}
		return json.Marshal(RuntimeState{
			CandidateInstance: instanceID,
			Instances:         map[string]bool{instanceID: true},
		})
	default:
		return nil, fmt.Errorf("compose action %q is unknown", action)
	}
}

func (controller *Controller) composeActionWorkspace(root string, request composeCallRequest) (string, error) {
	if !composeRestageAction(request.Action) {
		return AppWorkDir(root, request.AppID)
	}
	return controller.prepareComposeCallWorkspace(root, request)
}

func composeRestageAction(action string) bool {
	switch strings.TrimSpace(action) {
	case "apply", "pull", "pull-start", "start-instance", "inspect", "remove":
		return true
	default:
		return false
	}
}

func (controller *Controller) callComposeDrain(ctx context.Context, root string, request composeCallRequest) ([]byte, error) {
	dir, err := AppWorkDir(root, request.AppID)
	if err != nil {
		return nil, err
	}
	reclaimCandidates := request.reclaimImageRefs(root, dir)
	current := request.currentImageRefs(dir)
	keep := append(append([]string{}, current...), request.KeepImages...)
	if len(keep) > 0 {
		controller.reclaimUnusedImages(ctx, root, "", reclaimCandidates, keep)
		if len(current) > 0 {
			rewriteUsedImages(root, request.AppID, current)
		}
	}
	return json.Marshal(map[string]any{"accepted": true})
}

func (controller *Controller) prepareComposeCallWorkspace(root string, request composeCallRequest) (string, error) {
	request.Compose = request.composeForWorkspace(root)
	if len(request.Services) > 0 {
		dir, err := AppWorkDir(root, request.AppID)
		if err != nil {
			return "", err
		}
		request.Compose = preserveUnselectedPublishedPins(dir, request.Compose, request.Services)
	}
	previous := existingWorkspaceImages(root, request.AppID)
	if strings.TrimSpace(request.Compose) == "" {
		recordUsedImages(root, request.AppID, previous)
		return AppWorkDir(root, request.AppID)
	}
	workspace, err := PrepareAppWorkspace(root, request.AppID, request.Compose)
	if err != nil {
		if strings.TrimSpace(request.Action) == "remove" {
			if dir, dirErr := existingComposeWorkDir(root, request.AppID); dirErr == nil {
				recordUsedImages(root, request.AppID, previous)
				return dir, nil
			}
		}
		return "", err
	}
	if strings.TrimSpace(request.Env) != "" {
		if err := writeAppEnvironment(workspace.Dir, request.Env); err != nil {
			if strings.TrimSpace(request.Action) == "remove" {
				recordUsedImages(root, request.AppID, append(previous, composeImageRefs(request.Compose)...))
				return workspace.Dir, nil
			}
			return "", err
		}
	}
	recordUsedImages(root, request.AppID, append(previous, composeImageRefs(request.Compose)...))
	return workspace.Dir, nil
}

func existingComposeWorkDir(root, appID string) (string, error) {
	dir, err := AppWorkDir(root, appID)
	if err != nil {
		return "", err
	}
	if _, err := os.Stat(filepath.Join(dir, ComposeFileName)); err != nil {
		return "", err
	}
	return dir, nil
}

func composeCommandArgs(action string) ([]string, error) {
	switch action {
	case "stop":
		return []string{"compose", "stop"}, nil
	case "restart":
		return []string{"compose", "restart"}, nil
	case "remove":
		return []string{"compose", "down"}, nil
	case "pull":
		return []string{"compose", "pull"}, nil
	case "ready":
		return []string{"compose", "ps"}, nil
	case "remove-instance":
		return []string{"compose", "rm", "-f"}, nil
	default:
		return nil, fmt.Errorf("compose action %q is unknown", action)
	}
}

func (request composeCallRequest) composeForWorkspace(root string) string {
	compose := request.Compose
	digest := imageDigestSuffix(request.Image)
	if digest == "" {
		return compose
	}
	if strings.TrimSpace(compose) == "" {
		if dir, err := AppWorkDir(root, request.AppID); err == nil {
			if payload, err := os.ReadFile(filepath.Join(dir, ComposeFileName)); err == nil {
				compose = string(payload)
			}
		}
	}
	if len(request.Services) > 0 {
		pins := make(map[string]string, len(request.Services))
		for _, service := range request.Services {
			pins[service] = digest
		}
		return pinComposeImages(compose, pins)
	}
	return pinComposeImagesForRef(compose, request.Image, digest)
}

func (request composeCallRequest) reclaimImageRefs(root, dir string) []string {
	images := append([]string{}, request.Images...)
	if strings.TrimSpace(request.Image) != "" {
		images = append(images, request.Image)
	}
	images = append(images, composeImageRefs(request.Compose)...)
	if dir != "" {
		if payload, err := os.ReadFile(filepath.Join(dir, ComposeFileName)); err == nil {
			images = append(images, composeImageRefs(string(payload))...)
		}
	}
	images = append(images, existingWorkspaceImages(root, request.AppID)...)
	return uniqueImageRefs(images)
}

func (request composeCallRequest) currentImageRefs(dir string) []string {
	images := composeImageRefs(request.Compose)
	if dir != "" {
		if payload, err := os.ReadFile(filepath.Join(dir, ComposeFileName)); err == nil {
			images = append(images, composeImageRefs(string(payload))...)
		}
	}
	if strings.TrimSpace(request.Image) != "" {
		images = append(images, request.Image)
	}
	return uniqueImageRefs(images)
}

func (controller *Controller) reclaimUnusedImages(ctx context.Context, root, excludeAppID string, candidates, keep []string) {
	candidates = uniqueImageRefs(candidates)
	if len(candidates) == 0 {
		return
	}
	keepSet := make(map[string]struct{})
	for _, image := range uniqueImageRefs(append(append([]string{}, keep...), siblingComposeImages(root, excludeAppID)...)) {
		keepSet[image] = struct{}{}
	}
	for _, image := range candidates {
		if _, kept := keepSet[image]; kept {
			continue
		}
		if controller.imageReferencedByContainer(ctx, image) {
			continue
		}
		_, _ = controller.runCommand(ctx, "", "docker", "image", "rm", image)
	}
}

func (controller *Controller) imageReferencedByContainer(ctx context.Context, image string) bool {
	image = strings.TrimSpace(image)
	if image == "" {
		return true
	}
	output, err := controller.runCommand(ctx, "", "docker", "ps", "-a", "--filter", "ancestor="+image, "--format", "{{.ID}}")
	if err != nil {
		return true
	}
	for _, line := range strings.Split(normalizeCommandOutput(output), "\n") {
		if containerReferenceLine(strings.TrimSpace(line)) {
			return true
		}
	}
	return false
}

func containerReferenceLine(line string) bool {
	if line == "" {
		return false
	}
	if strings.HasPrefix(strings.ToLower(line), "sha256:") {
		return digestCore(line) != ""
	}
	if len(line) < 12 {
		return false
	}
	return isHexDigest(line)
}

const (
	diskCleanupStatusSuccess = "success"
	diskCleanupStatusPartial = "partial"
	diskCleanupStatusFailed  = "failed"
	builderPruneKeepStorage  = "2GB"
)

func (controller *Controller) callDiskPrune(ctx context.Context, preview, confirm bool) ([]byte, error) {
	if !preview && !confirm {
		return json.Marshal(DiskCleanupReport{
			Accepted:  true,
			Unchanged: true,
			Empty:     true,
			Preview:   false,
		})
	}
	if preview {
		return controller.previewDiskCleanup(ctx)
	}
	return controller.applyDiskCleanup(ctx)
}

func (controller *Controller) previewDiskCleanup(ctx context.Context) ([]byte, error) {
	output, err := controller.runAgentSystemDF(ctx)
	if err != nil {
		text, _ := diskCleanupStepReport(output, err)
		kind := classifyDiskCleanupPreviewFailure(output, err)
		return json.Marshal(DiskCleanupReport{
			Accepted:           true,
			Preview:            true,
			Empty:              false,
			Status:             diskCleanupStatusFailed,
			FailureKind:        kind,
			Images:             text,
			ImagesStatus:       diskCleanupStatusFailed,
			BuilderCache:       text,
			BuilderCacheStatus: diskCleanupStatusFailed,
		})
	}
	df := parseSystemDf(normalizeCommandOutput(output))
	imageText := sanitizePruneReport(formatDfEstimate(df.images))
	builderText := sanitizePruneReport(formatDfEstimate(df.buildCache))
	return json.Marshal(DiskCleanupReport{
		Accepted:           true,
		Preview:            true,
		Empty:              dfReclaimableZero(df.images.reclaimable) && dfReclaimableZero(df.buildCache.reclaimable),
		Status:             diskCleanupStatusSuccess,
		Images:             imageText,
		ImagesStatus:       diskCleanupStatusSuccess,
		BuilderCache:       builderText,
		BuilderCacheStatus: diskCleanupStatusSuccess,
		Usage:              df.diskCleanupUsage(),
	})
}

func (controller *Controller) callComposeConfigCheck(ctx context.Context, root string, request composeCallRequest) ([]byte, error) {
	compose := request.Compose
	if strings.TrimSpace(compose) == "" || len(compose) > MaxConfigBytes {
		return nil, ErrInvalidCompose
	}
	if len(request.Env) > MaxConfigBytes || strings.ContainsRune(request.Env, '\x00') {
		return nil, ErrInvalidCompose
	}
	var suffix [8]byte
	if _, err := rand.Read(suffix[:]); err != nil {
		return nil, ErrOperationFailed
	}
	ephemeralID := "preview-check-" + hex.EncodeToString(suffix[:])
	workDir, err := AppWorkDir(root, ephemeralID)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(workDir, 0o755); err != nil {
		return nil, err
	}
	defer func() {
		cleanupCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 3*time.Second)
		defer cancel()
		_, _ = controller.runCommand(cleanupCtx, workDir, "docker", "workspace", "remove")
		_ = removeAppWorkspace(workDir)
	}()
	if err := writeComposeDocument(filepath.Join(workDir, ComposeFileName), compose); err != nil {
		return nil, err
	}
	if strings.TrimSpace(request.Env) != "" {
		if err := writeAppEnvironment(workDir, request.Env); err != nil {
			return nil, err
		}
	}
	output, runErr := controller.runCommand(ctx, workDir, "docker", "compose", "config", "--quiet")
	if runErr == nil {
		return json.Marshal(ComposeEngineCheckResult{
			Supported: true,
			Valid:     true,
		})
	}
	if ctx.Err() == nil && dockerCommandDisallowed(output, runErr) {
		return json.Marshal(ComposeEngineCheckResult{
			Supported:         false,
			Valid:             true,
			UnsupportedReason: "legacy_agent_proxy",
		})
	}
	msg := scrubComposeCheckFailure(string(output), request.Env)
	if msg == "" {
		msg = "Compose 配置未通过 Docker Compose 引擎校验"
	}
	return json.Marshal(ComposeEngineCheckResult{
		Supported: true,
		Valid:     false,
		Message:   msg,
	})
}

func scrubComposeCheckFailure(rawOutput, rawEnv string) string {
	cleaned := strings.TrimSpace(normalizeCommandOutput([]byte(rawOutput)))
	if cleaned == "" {
		return ""
	}
	if strings.TrimSpace(rawEnv) != "" {
		parsed := parseComposeEnvironment(rawEnv)
		vals := make([]string, 0, len(parsed))
		for k, v := range parsed {
			v = strings.TrimSpace(v)
			if v == "" || len(v) < 4 {
				continue
			}
			if !sensitiveEnvironmentName(k) && len(v) < 8 {
				continue
			}
			vals = append(vals, v)
		}
		sort.Slice(vals, func(i, j int) bool { return len(vals[i]) > len(vals[j]) })
		for _, v := range vals {
			cleaned = strings.ReplaceAll(cleaned, v, "[REDACTED]")
		}
	}
	cleaned = redactLocalDockerMarkers(cleaned)
	return sanitizeBoundedText(cleaned, 400)
}

func (controller *Controller) applyDiskCleanup(ctx context.Context) ([]byte, error) {
	var beforeUsage *DiskCleanupUsage
	if beforeOut, beforeErr := controller.runCommand(ctx, "", "docker", systemDfArgs()...); beforeErr == nil {
		beforeUsage = parseSystemDf(normalizeCommandOutput(beforeOut)).diskCleanupUsage()
	}
	controller.invalidateAgentSystemDFCache()
	imageOut, imageErr := controller.runCommand(ctx, "", "docker", imagePruneArgs()...)
	builderOut, builderErr := controller.runCommand(ctx, "", "docker", builderPruneArgs()...)
	controller.invalidateAgentSystemDFCache()
	var afterUsage *DiskCleanupUsage
	if afterOut, afterErr := controller.runCommand(ctx, "", "docker", systemDfArgs()...); afterErr == nil {
		afterUsage = parseSystemDf(normalizeCommandOutput(afterOut)).diskCleanupUsage()
	}
	imageRaw := sanitizePruneReport(normalizeCommandOutput(imageOut))
	builderRaw := sanitizePruneReport(normalizeCommandOutput(builderOut))
	imageText, imageStatus := diskCleanupStepFromRaw(imageRaw, imageErr)
	builderText, builderStatus := diskCleanupStepFromRaw(builderRaw, builderErr)
	status := diskCleanupOverallStatus(imageStatus, builderStatus)
	empty := status == diskCleanupStatusSuccess && pruneOutputEmpty(imageRaw) && pruneOutputEmpty(builderRaw)
	usage := afterUsage
	if usage == nil {
		usage = beforeUsage
	}
	delta := computeDiskCleanupUsageDelta(beforeUsage, afterUsage, imageRaw, builderRaw)
	return json.Marshal(DiskCleanupReport{
		Accepted:           true,
		Preview:            false,
		Empty:              empty,
		Status:             status,
		Images:             imageText,
		ImagesStatus:       imageStatus,
		BuilderCache:       builderText,
		BuilderCacheStatus: builderStatus,
		Usage:              usage,
		BeforeUsage:        beforeUsage,
		AfterUsage:         afterUsage,
		UsageDelta:         delta,
	})
}

func computeDiskCleanupUsageDelta(before, after *DiskCleanupUsage, imageRaw, builderRaw string) *DiskCleanupUsageDelta {
	catDelta := func(b, a *DiskUsageCategory) int64 {
		if b == nil || a == nil {
			return 0
		}
		bBytes, bOK := parseDockerByteSize(b.Size)
		aBytes, aOK := parseDockerByteSize(a.Size)
		if !bOK || !aOK || bBytes <= aBytes {
			return 0
		}
		return bBytes - aBytes
	}
	if before != nil && after != nil {
		d := &DiskCleanupUsageDelta{
			ImagesBytes:       catDelta(before.Images, after.Images),
			ContainersBytes:   catDelta(before.Containers, after.Containers),
			LocalVolumesBytes: catDelta(before.LocalVolumes, after.LocalVolumes),
			BuildCacheBytes:   catDelta(before.BuildCache, after.BuildCache),
		}
		d.TotalReclaimedBytes = d.ImagesBytes + d.ContainersBytes + d.LocalVolumesBytes + d.BuildCacheBytes
		if d.TotalReclaimedBytes == 0 {
			// Fall back to prune stdout reclaimed estimates when df rounding hid small reclamations.
			d.TotalReclaimedBytes = extractReclaimedBytesFromPrune(imageRaw) + extractReclaimedBytesFromPrune(builderRaw)
		}
		d.TotalReclaimedText = formatByteSizeHuman(d.TotalReclaimedBytes)
		return d
	}
	est := extractReclaimedBytesFromPrune(imageRaw) + extractReclaimedBytesFromPrune(builderRaw)
	if est > 0 {
		return &DiskCleanupUsageDelta{
			TotalReclaimedBytes: est,
			TotalReclaimedText:  formatByteSizeHuman(est),
		}
	}
	return nil
}

func extractReclaimedBytesFromPrune(raw string) int64 {
	for _, line := range strings.Split(raw, "\n") {
		trimmed := strings.TrimSpace(line)
		lower := strings.ToLower(trimmed)
		var sizePart string
		switch {
		case strings.HasPrefix(lower, "total reclaimed space:"):
			sizePart = strings.TrimSpace(trimmed[len("total reclaimed space:"):])
		case strings.HasPrefix(lower, "total:"):
			sizePart = strings.TrimSpace(trimmed[len("total:"):])
		default:
			continue
		}
		if bytesVal, ok := parseDockerByteSize(sizePart); ok && bytesVal > 0 {
			return bytesVal
		}
	}
	return 0
}

func formatByteSizeHuman(value int64) string {
	if value <= 0 {
		return "0B"
	}
	const unit = 1000.0
	if float64(value) < unit {
		return fmt.Sprintf("%dB", value)
	}
	v := float64(value)
	for _, suffix := range []string{"kB", "MB", "GB", "TB"} {
		v /= unit
		if v < unit || suffix == "TB" {
			if v >= 100 {
				return fmt.Sprintf("%.0f%s", v, suffix)
			}
			if v >= 10 {
				return fmt.Sprintf("%.1f%s", v, suffix)
			}
			return fmt.Sprintf("%.2f%s", v, suffix)
		}
	}
	return fmt.Sprintf("%dB", value)
}

// These argv shapes must stay exact: the Agent docker command proxy allowlists
// system df, image prune -f, and builder prune -f --keep-storage <size>.
// keep-storage is plugin policy (2GB); the proxy only requires a positive
// k/m/g/t size so unbounded or zero prunes stay denied.
func systemDfArgs() []string {
	return []string{"system", "df"}
}

func imagePruneArgs() []string {
	return []string{"image", "prune", "-f"}
}

func builderPruneArgs() []string {
	return []string{"builder", "prune", "-f", "--keep-storage", builderPruneKeepStorage}
}

const maxComposeLogBytes = 512 * 1024

func truncateComposeLogsTail(output []byte, limit int) ([]byte, bool) {
	if limit <= 0 || len(output) <= limit {
		return output, false
	}
	start := len(output) - limit
	if nl := bytes.IndexByte(output[start:], '\n'); nl >= 0 && start+nl+1 < len(output) {
		start += nl + 1
	} else {
		for start < len(output) && !utf8.RuneStart(output[start]) {
			start++
		}
	}
	return output[start:], true
}

type systemDfUsage struct {
	present     bool
	total       int
	active      int
	size        string
	reclaimable string
}

type systemDfReport struct {
	images       systemDfUsage
	containers   systemDfUsage
	localVolumes systemDfUsage
	buildCache   systemDfUsage
}

func (report systemDfReport) diskCleanupUsage() *DiskCleanupUsage {
	if !report.images.present && !report.containers.present && !report.localVolumes.present && !report.buildCache.present {
		return nil
	}
	usage := &DiskCleanupUsage{}
	if report.images.present {
		usage.Images = report.images.toCategory()
	}
	if report.containers.present {
		usage.Containers = report.containers.toCategory()
	}
	if report.localVolumes.present {
		usage.LocalVolumes = report.localVolumes.toCategory()
	}
	if report.buildCache.present {
		usage.BuildCache = report.buildCache.toCategory()
	}
	return usage
}

func (usage systemDfUsage) toCategory() *DiskUsageCategory {
	return &DiskUsageCategory{
		Total:       usage.total,
		Active:      usage.active,
		Size:        sanitizePruneReport(strings.TrimSpace(usage.size)),
		Reclaimable: sanitizePruneReport(strings.TrimSpace(usage.reclaimable)),
	}
}

func parseSystemDf(text string) systemDfReport {
	var report systemDfReport
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		upper := strings.ToUpper(line)
		if strings.HasPrefix(upper, "TYPE") && strings.Contains(upper, "RECLAIMABLE") {
			continue
		}
		switch {
		case dfRowHasType(line, "Images"):
			report.images = parseDfUsage(strings.TrimSpace(line[len("Images"):]))
		case dfRowHasType(line, "Containers"):
			report.containers = parseDfUsage(strings.TrimSpace(line[len("Containers"):]))
		case dfRowHasType(line, "Local Volumes"):
			report.localVolumes = parseDfUsage(strings.TrimSpace(line[len("Local Volumes"):]))
		case dfRowHasType(line, "Build Cache"):
			report.buildCache = parseDfUsage(strings.TrimSpace(line[len("Build Cache"):]))
		}
	}
	return report
}

func dfRowHasType(line, typeName string) bool {
	if len(line) < len(typeName) || !strings.EqualFold(line[:len(typeName)], typeName) {
		return false
	}
	if len(line) == len(typeName) {
		return true
	}
	switch line[len(typeName)] {
	case ' ', '\t':
		return true
	default:
		return false
	}
}

func parseDfUsage(rest string) systemDfUsage {
	fields := strings.Fields(rest)
	if len(fields) < 3 {
		return systemDfUsage{}
	}
	total, errTotal := strconv.Atoi(fields[0])
	active, errActive := strconv.Atoi(fields[1])
	if errTotal != nil || errActive != nil {
		return systemDfUsage{}
	}
	usage := systemDfUsage{
		present: true,
		total:   total,
		active:  active,
		size:    fields[2],
	}
	if len(fields) > 3 {
		usage.reclaimable = strings.Join(fields[3:], " ")
	}
	return usage
}

func formatDfEstimate(usage systemDfUsage) string {
	size := strings.TrimSpace(usage.size)
	reclaim := strings.TrimSpace(usage.reclaimable)
	switch {
	case size != "" && reclaim != "":
		if dfReclaimableZero(reclaim) {
			return "占用 " + size + "，没有可回收空间"
		}
		return "占用 " + size + "，约可回收 " + reclaim
	case reclaim != "":
		if dfReclaimableZero(reclaim) {
			return "没有可回收空间"
		}
		return "约可回收 " + reclaim
	case size != "":
		return "占用 " + size
	default:
		return ""
	}
}

func dfReclaimableZero(reclaimable string) bool {
	fields := strings.Fields(strings.ToLower(strings.TrimSpace(reclaimable)))
	if len(fields) == 0 {
		return true
	}
	switch fields[0] {
	case "0", "0b", "0ib":
		return true
	default:
		return false
	}
}

func diskCleanupStepReport(output []byte, err error) (string, string) {
	return diskCleanupStepFromRaw(sanitizePruneReport(normalizeCommandOutput(output)), err)
}

func diskCleanupStepFromRaw(raw string, err error) (string, string) {
	if err == nil {
		return summarizePruneReport(raw), diskCleanupStatusSuccess
	}
	if raw == "" {
		raw = sanitizePruneReport(publicCause(err))
	}
	return pruneFailureDetail(raw), diskCleanupStatusFailed
}

func diskCleanupOverallStatus(imageStatus, builderStatus string) string {
	if imageStatus == diskCleanupStatusSuccess && builderStatus == diskCleanupStatusSuccess {
		return diskCleanupStatusSuccess
	}
	if imageStatus == diskCleanupStatusFailed && builderStatus == diskCleanupStatusFailed {
		return diskCleanupStatusFailed
	}
	return diskCleanupStatusPartial
}

func pruneOutputEmpty(text string) bool {
	lower := strings.ToLower(strings.TrimSpace(text))
	if lower == "" || lower == "ok" {
		return true
	}
	if strings.Contains(lower, "untagged:") || strings.Contains(lower, "deleted:") {
		return false
	}
	if strings.Contains(lower, "nothing to") {
		return true
	}
	return pruneOutputZeroTotal(lower)
}

func pruneOutputZeroTotal(lower string) bool {
	if strings.Contains(lower, "total reclaimed space: 0") {
		return true
	}
	for _, line := range strings.Split(lower, "\n") {
		fields := strings.Fields(line)
		if len(fields) == 0 || fields[0] != "total:" {
			continue
		}
		for index, field := range fields[1:] {
			if field == "0b" || field == "0ib" {
				return true
			}
			if field == "0" && index+2 < len(fields) {
				unit := fields[index+2]
				if unit == "b" || strings.HasPrefix(unit, "b") {
					return true
				}
			}
		}
	}
	return false
}

func sanitizePruneReport(text string) string {
	text = secretAssignmentPattern.ReplaceAllString(strings.TrimSpace(text), "${1}***")
	lines := strings.Split(text, "\n")
	kept := make([]string, 0, len(lines))
	for _, line := range lines {
		line = strings.TrimRight(line, " \t")
		if line == "" {
			continue
		}
		line = redactLocalDockerMarkers(line)
		line = stripPruneDeprecation(line)
		if line == "" || line == "***" {
			continue
		}
		kept = append(kept, line)
	}
	report := strings.Join(kept, "\n")
	if len(report) > 4096 {
		report = strings.TrimSpace(report[:4096])
	}
	return report
}

func stripPruneDeprecation(line string) string {
	lower := strings.ToLower(line)
	if !strings.Contains(lower, "deprecated") && !(strings.Contains(lower, "keep-storage") && strings.Contains(lower, "reserved-space")) {
		return line
	}
	if idx := strings.LastIndex(lower, "total reclaimed space:"); idx >= 0 {
		return strings.TrimSpace(line[idx:])
	}
	if idx := strings.LastIndex(lower, "total:"); idx >= 0 {
		return strings.TrimSpace(line[idx:])
	}
	return ""
}

func summarizePruneReport(text string) string {
	text = strings.TrimSpace(text)
	if text == "" || strings.EqualFold(text, "ok") {
		return ""
	}
	if pruneOutputEmpty(text) {
		return "没有可回收空间"
	}
	untagged, deleted := countPruneRemovals(text)
	reclaimed := pruneReclaimedSpace(text)
	var parts []string
	if untagged > 0 {
		parts = append(parts, fmt.Sprintf("已清理 %d 个闲置镜像", untagged))
	} else if deleted > 0 {
		parts = append(parts, fmt.Sprintf("已删除 %d 项", deleted))
	}
	if reclaimed != "" {
		parts = append(parts, "回收 "+reclaimed)
	}
	if len(parts) == 0 {
		return "已完成清理"
	}
	return strings.Join(parts, "，")
}

func pruneFailureDetail(text string) string {
	var kept []string
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		lower := strings.ToLower(line)
		switch {
		case strings.HasPrefix(lower, "untagged:"), strings.HasPrefix(lower, "deleted:"), strings.HasPrefix(lower, "deleted images"), strings.HasPrefix(lower, "deleted build cache"):
			continue
		case strings.HasPrefix(lower, "sha256:"), containerReferenceLine(line):
			continue
		case strings.HasPrefix(lower, "id") && strings.Contains(lower, "reclaimable"):
			continue
		default:
			kept = append(kept, line)
		}
	}
	return strings.Join(kept, "\n")
}

func countPruneRemovals(text string) (untagged, deleted int) {
	for _, line := range strings.Split(text, "\n") {
		lower := strings.ToLower(strings.TrimSpace(line))
		switch {
		case strings.HasPrefix(lower, "untagged:"):
			untagged++
		case strings.HasPrefix(lower, "deleted:"):
			deleted++
		}
	}
	return untagged, deleted
}

func pruneReclaimedSpace(text string) string {
	lower := strings.ToLower(text)
	for _, marker := range []string{"total reclaimed space:", "total:"} {
		idx := strings.LastIndex(lower, marker)
		if idx < 0 {
			continue
		}
		rest := strings.TrimSpace(text[idx+len(marker):])
		fields := strings.Fields(rest)
		if len(fields) == 0 {
			continue
		}
		return fields[0]
	}
	return ""
}

func classifyDiskCleanupPreviewFailure(output []byte, err error) string {
	lower := strings.ToLower(strings.TrimSpace(string(output)))
	if err != nil {
		lower += "\n" + strings.ToLower(err.Error())
	}
	if diskCleanupDockerUnavailable(lower) {
		return diskCleanupFailureDockerUnavailable
	}
	return diskCleanupFailureReadonlyStats
}

func diskCleanupDockerUnavailable(lower string) bool {
	switch {
	case strings.Contains(lower, "cannot connect"):
		return true
	case strings.Contains(lower, "error during connect"):
		return true
	case strings.Contains(lower, "docker daemon") && (strings.Contains(lower, "connect") || strings.Contains(lower, "not running") || strings.Contains(lower, "is the docker daemon")):
		return true
	default:
		return false
	}
}

func commandHasVolumeDeletion(command string) bool {
	lower := strings.ToLower(strings.TrimSpace(command))
	if strings.Contains(lower, "volume prune") || strings.Contains(lower, "--volumes") {
		return true
	}
	for _, field := range strings.Fields(lower) {
		if field == "-v" {
			return true
		}
	}
	return false
}

func (controller *Controller) callImage(ctx context.Context, payload []byte) ([]byte, error) {
	var request imageCallRequest
	if len(payload) > 0 {
		if err := json.Unmarshal(payload, &request); err != nil {
			return nil, errors.New("image payload is invalid")
		}
	}
	switch strings.TrimSpace(request.Action) {
	case "", "observe":
		return controller.callImageObserve(ctx, request)
	case "list-tags":
		return controller.callImageListTags(ctx, request)
	case "digest":
		return controller.callImageDigest(ctx, request)
	case "preview", "preview-prune":
		return controller.callDiskPrune(ctx, true, false)
	case "prune":
		return controller.callDiskPrune(ctx, false, request.Confirm)
	case "resources-snapshot":
		return controller.callImageResourcesSnapshot(ctx, request)
	case "remove-image":
		return controller.callImageRemove(ctx, request)
	case "resource-inspect":
		return controller.callImageResourceInspect(ctx, request)
	default:
		return nil, fmt.Errorf("image action %q is unknown", request.Action)
	}
}

// callImageDigest answers the digest the registry publishes for one reference.
// The node does not need the image locally, so a moving tag can be matched to
// a release the service may move to.
func (controller *Controller) callImageDigest(ctx context.Context, request imageCallRequest) ([]byte, error) {
	image := strings.TrimSpace(request.Image)
	if image == "" {
		return nil, errors.New(imageObserveRequiredMessage)
	}
	digest := controller.registryIndexDigest(ctx, image)
	if digest == "" {
		return nil, errors.New("registry did not publish a digest for the image")
	}
	return json.Marshal(map[string]any{"digest": digest})
}

// registryIndexDigest resolves a reference to the digest the registry
// publishes for it.
func (controller *Controller) registryIndexDigest(ctx context.Context, image string) string {
	ctx, cancel := context.WithTimeout(ctx, registryLookupTimeout)
	defer cancel()
	if registry, repository := splitDockerRepository(image); registry == "docker.io" {
		if mirrors, err := controller.dockerRegistryMirrors(ctx); err == nil {
			for _, mirror := range mirrors {
				if digest, err := mirrorIndexDigest(ctx, mirror, image, repository); err == nil && digest != "" {
					return digest
				}
			}
		}
	}
	if output, err := controller.runCommand(ctx, "", "docker", "buildx", "imagetools", "inspect", "--format", registryImagetoolsFormat, image); err == nil {
		if digest := parseRegistryDigest(output); digest != "" {
			return digest
		}
	}
	if output, err := controller.runCommand(ctx, "", "docker", "manifest", "inspect", "--verbose", image); err == nil {
		if digest := parseRegistryDigest(output); digest != "" {
			return digest
		}
	}
	return ""
}

func (controller *Controller) callImageListTags(ctx context.Context, request imageCallRequest) ([]byte, error) {
	if lister := asImageTagEntryLister(controller.callImages); lister != nil {
		entries, err := lister.ListImageTagEntries(ctx, App{
			ID: request.AppID, AgentID: request.AgentID, Image: request.Image,
		})
		if err != nil {
			return nil, err
		}
		return marshalImageTags(entries)
	}
	if lister := asImageTagLister(controller.callImages); lister != nil {
		tags, err := lister.ListImageTags(ctx, App{
			ID: request.AppID, AgentID: request.AgentID, Image: request.Image,
		})
		if err != nil {
			return nil, err
		}
		return marshalImageTags(imageTagEntriesFromNames(tags))
	}
	if strings.TrimSpace(request.Image) == "" {
		return nil, errors.New(imageObserveRequiredMessage)
	}
	entries, err := controller.dockerImageTagEntries(ctx, request.Image)
	if err != nil {
		return nil, err
	}
	return marshalImageTags(entries)
}

// imageTagEntriesFromNames adapts a plain tag list to the entry form.
func imageTagEntriesFromNames(tags []string) []ImageTagEntry {
	entries := make([]ImageTagEntry, 0, len(tags))
	for _, tag := range tags {
		name := strings.TrimSpace(tag)
		if name == "" {
			continue
		}
		entries = append(entries, ImageTagEntry{Tag: name})
	}
	return entries
}

func marshalImageTags(entries []ImageTagEntry) ([]byte, error) {
	if entries == nil {
		entries = []ImageTagEntry{}
	}
	tags := make([]string, 0, len(entries))
	for _, entry := range entries {
		tags = append(tags, entry.Tag)
	}
	return json.Marshal(map[string]any{"tags": tags, "entries": entries})
}

var (
	imageTagHTTPClient  = http.DefaultClient
	dockerHubTagListURL = func(repository string) string {
		return "https://hub.docker.com/v2/repositories/" + repository + "/tags?page_size=20"
	}
	registryTagListURL = func(registry, repository string) string {
		return "https://" + registry + "/v2/" + repository + "/tags/list"
	}
)

// dockerImageTags keeps the plain tag listing for callers that only need the
// tag names.
func (controller *Controller) dockerImageTags(ctx context.Context, image string) ([]string, error) {
	entries, err := controller.dockerImageTagEntries(ctx, image)
	if err != nil {
		return nil, err
	}
	return imageTagNames(entries), nil
}

func (controller *Controller) dockerImageTagEntries(ctx context.Context, image string) ([]ImageTagEntry, error) {
	ctx, cancel := context.WithTimeout(ctx, registryLookupTimeout)
	defer cancel()
	registry, repository := splitDockerRepository(image)
	if repository == "" {
		return nil, errors.New(imageObserveRequiredMessage)
	}
	if registry == "docker.io" {
		if mirrors, err := controller.dockerRegistryMirrors(ctx); err == nil {
			for _, mirror := range mirrors {
				if entries, err := listMirrorTagEntries(ctx, mirror, repository); err == nil {
					return entries, nil
				}
			}
		}
		return listDockerHubTagEntries(ctx, repository)
	}
	return listRegistryTagEntries(ctx, registry, repository)
}

func listDockerHubTagEntries(ctx context.Context, repository string) ([]ImageTagEntry, error) {
	url := dockerHubTagListURL(repository)
	seen := map[string]struct{}{}
	entries := make([]ImageTagEntry, 0, 32)
	for url != "" && len(entries) < maxListedTags {
		payload, err := fetchImageTagJSON(ctx, url)
		if err != nil {
			// Docker Hub stops anonymous catalog pages after roughly a thousand
			// tags. The newest releases are on the first pages, so a later
			// refusal must not discard the versions already read.
			if len(entries) > 0 {
				return entries, nil
			}
			return nil, err
		}
		var document struct {
			Next    string `json:"next"`
			Results []struct {
				Name        string `json:"name"`
				Digest      string `json:"digest"`
				LastUpdated string `json:"last_updated"`
			} `json:"results"`
		}
		if json.Unmarshal(payload, &document) != nil {
			return entries, errors.New("image tags payload is invalid")
		}
		for _, item := range document.Results {
			name := strings.TrimSpace(item.Name)
			if name == "" {
				continue
			}
			if _, dup := seen[name]; dup {
				continue
			}
			seen[name] = struct{}{}
			entries = append(entries, ImageTagEntry{
				Tag:       name,
				Digest:    imageDigestValue(item.Digest),
				UpdatedAt: strings.TrimSpace(item.LastUpdated),
			})
			if len(entries) >= maxListedTags {
				break
			}
		}
		url = strings.TrimSpace(document.Next)
	}
	return entries, nil
}

func listRegistryTagEntries(ctx context.Context, registry, repository string) ([]ImageTagEntry, error) {
	endpoint, err := url.Parse(registryTagListURL(registry, repository))
	if err != nil || endpoint.Host == "" {
		return nil, errors.New("image tags URL is empty")
	}
	// Distribution registries answer in alphabetical order, a page at a time.
	// Follow the Link only until maxListedTags. A short first page is not the
	// whole repository, and a long catalog is not walked. An older maximum
	// is not offered as an upgrade.
	query := endpoint.Query()
	if query.Get("n") == "" {
		query.Set("n", strconv.Itoa(maxListedTags))
	}
	endpoint.RawQuery = query.Encode()
	return listOCITagPages(ctx, endpoint, registry, repository)
}

func fetchImageTagJSON(ctx context.Context, url string) ([]byte, error) {
	if strings.TrimSpace(url) == "" {
		return nil, errors.New("image tags URL is empty")
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	request.Header.Set("Accept", "application/json")
	client := imageTagHTTPClient
	if client == nil {
		client = http.DefaultClient
	}
	response, err := client.Do(request)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	payload, err := io.ReadAll(io.LimitReader(response.Body, MaxConfigBytes))
	if err != nil {
		return nil, err
	}
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return nil, fmt.Errorf("image tags lookup failed: %d", response.StatusCode)
	}
	return payload, nil
}

func (controller *Controller) callImageObserve(ctx context.Context, request imageCallRequest) ([]byte, error) {
	if controller.callImages != nil {
		observed, err := controller.callImages.ObserveImage(ctx, App{
			ID: request.AppID, AgentID: request.AgentID, Image: request.Image, observationService: request.Service,
		})
		if err != nil {
			return nil, err
		}
		return json.Marshal(map[string]any{
			"current_digest": observed.CurrentDigest,
			"latest_digest":  observed.LatestDigest,
		})
	}
	if strings.TrimSpace(request.Image) == "" {
		return nil, errors.New(imageObserveRequiredMessage)
	}
	var current, arch string
	var err error
	if request.Service != "" {
		current, arch, err = controller.inspectComposeServiceImage(ctx, request)
	} else {
		current, arch, err = controller.dockerImageInspect(ctx, controller.publishedImageRef(request))
	}
	if err != nil {
		return nil, err
	}
	registry := controller.dockerRegistryDigest(ctx, request.Image, current, arch)
	latest := sameFormDigest(current, registry)
	if latest == "" {
		return nil, errors.New("registry image digest lookup failed")
	}
	return json.Marshal(map[string]any{
		"current_digest": current,
		"latest_digest":  latest,
	})
}

func (controller *Controller) inspectComposeServiceImage(ctx context.Context, request imageCallRequest) (string, string, error) {
	if !validID(request.Service) {
		return "", "", ErrUnknownService
	}
	dir, err := AppWorkDir(controller.executionWorkDirRoot(), request.AppID)
	if err != nil {
		return "", "", err
	}
	output, err := controller.runCommand(ctx, dir, "docker", "compose", "images", "--format=json", request.Service)
	if err != nil {
		return "", "", composeCallFailure("inspect", output, err)
	}
	var images []struct{ ID string }
	if err := json.Unmarshal(composeJSONOutput(output), &images); err != nil {
		return "", "", errors.New("compose service images response is invalid")
	}
	var imageID string
	for _, image := range images {
		hash, ok := strings.CutPrefix(image.ID, "sha256:")
		if !ok || !sha256Hex(hash) || (imageID != "" && image.ID != imageID) {
			return "", "", errors.New("compose service image is ambiguous")
		}
		imageID = image.ID
	}
	if imageID == "" {
		return "", "", errors.New("compose service has no container image")
	}
	output, err = controller.runCommand(ctx, "", "docker", "image", "inspect", "--format", "{{json .}}", imageID)
	if err != nil {
		return "", "", sanitizeDockerError(err, emptyImageDigestMessage)
	}
	var inspected struct {
		Architecture string
		RepoDigests  []string
	}
	if err := json.Unmarshal(output, &inspected); err != nil {
		return "", "", errors.New(emptyImageDigestMessage)
	}
	registry, repository := splitDockerRepository(request.Image)
	for _, ref := range inspected.RepoDigests {
		actualRegistry, actualRepository := splitDockerRepository(ref)
		if actualRegistry == registry && actualRepository == repository {
			if digest := imageDigestValue(ref); digest != "" {
				return digest, normalizeDockerArch(inspected.Architecture), nil
			}
		}
	}
	return "", "", errors.New(emptyImageDigestMessage)
}

func publishedImagesFile(dir string) string {
	return filepath.Join(filepath.Dir(dir), ".nre-published-images", filepath.Base(dir)+".json")
}

func recordPublishedImages(dir string) error {
	document, err := os.ReadFile(filepath.Join(dir, ComposeFileName))
	if err != nil {
		return err
	}
	images := make(map[string]string)
	for _, service := range composeServiceImages(string(document)) {
		images[service.Name] = service.Image
	}
	payload, err := json.Marshal(images)
	if err != nil {
		return err
	}
	file := publishedImagesFile(dir)
	if err := os.MkdirAll(filepath.Dir(file), 0o700); err != nil {
		return err
	}
	temporary, err := os.CreateTemp(filepath.Dir(file), ".images-")
	if err != nil {
		return err
	}
	defer os.Remove(temporary.Name())
	_, writeErr := temporary.Write(payload)
	if err := errors.Join(writeErr, temporary.Close()); err != nil {
		return err
	}
	return os.Rename(temporary.Name(), file)
}

func preserveUnselectedPublishedPins(dir, compose string, selected []string) string {
	var pins map[string]string
	document, err := os.ReadFile(publishedImagesFile(dir))
	if err != nil {
		return compose
	}
	if json.Unmarshal(document, &pins) != nil {
		var legacy []string
		if json.Unmarshal(document, &legacy) != nil {
			return compose
		}
		pins = make(map[string]string)
		for _, service := range composeServiceImages(compose) {
			pins[service.Name] = publishedRefForImage(legacy, service.Image)
		}
	}
	retained := make(map[string]string)
	for _, service := range composeServiceImages(compose) {
		if slices.Contains(selected, service.Name) || imageRefName(service.Image) != imageRefName(pins[service.Name]) {
			continue
		}
		if digest := imageDigestSuffix(pins[service.Name]); digest != "" {
			retained[service.Name] = digest
		}
	}
	return pinComposeImages(compose, retained)
}

func (controller *Controller) publishedImageRef(request imageCallRequest) string {
	// Pulling a digest-pinned Compose image does not move Docker's local tag.
	// Inspect the published reference while continuing to query the tag remotely.
	dir, err := AppWorkDir(controller.executionWorkDirRoot(), request.AppID)
	if err != nil {
		return request.Image
	}
	document, err := os.ReadFile(publishedImagesFile(dir))
	if err != nil {
		return request.Image
	}
	var images []string
	if json.Unmarshal(document, &images) != nil {
		var published map[string]string
		if json.Unmarshal(document, &published) != nil {
			return request.Image
		}
		for _, image := range published {
			images = append(images, image)
		}
	}
	return publishedRefForImage(images, request.Image)
}

func publishedRefForImage(images []string, original string) string {
	result := original
	for _, image := range images {
		if imageRefName(image) != imageRefName(original) {
			continue
		}
		if result != original && result != image {
			return original
		}
		result = image
	}
	if result != original && slices.Contains(images, original) {
		return original
	}
	return result
}

func (controller *Controller) callFiles(ctx context.Context, payload []byte) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	var request filesCallRequest
	if err := json.Unmarshal(payload, &request); err != nil {
		return nil, errors.New("files payload is invalid")
	}
	if !validID(request.AppID) {
		return nil, errors.New("files app id is invalid")
	}
	output, err := executeWorkspaceFiles(controller.callWorkDirRoot(request.WorkDir), request)
	if err != nil {
		return nil, filesCallFailure(request.Action, err)
	}
	return output, nil
}

func executeWorkspaceFiles(root string, request filesCallRequest) ([]byte, error) {
	action := strings.TrimSpace(request.Action)
	workdir, resolved, err := resolveWorkspaceFilePath(root, request.AppID, request.Path)
	if err != nil {
		return nil, err
	}
	switch action {
	case "list":
		return marshalWorkspaceList(workdir, resolved)
	case "mkdir":
		return marshalFilesAccepted(mkdirWorkspacePath(resolved))
	case "read":
		return marshalWorkspaceRead(workdir, resolved)
	case "read-chunk":
		return marshalWorkspaceReadChunk(workdir, resolved, request.Offset, request.Limit)
	case "write":
		if len(request.Content) > MaxWorkspaceTextBytes {
			return nil, fmt.Errorf("%w: file exceeds %d bytes", ErrBoundExceeded, MaxWorkspaceTextBytes)
		}
		return marshalFilesAccepted(writeWorkspaceFile(workdir, resolved, request.Content))
	case "delete":
		return marshalFilesAccepted(deleteWorkspacePath(workdir, resolved))
	case "rename":
		return marshalWorkspaceRename(root, request.AppID, workdir, resolved, request.Target)
	case "upload-init":
		return marshalWorkspaceUploadInit(workdir, resolved, request.Size)
	case "upload-chunk":
		return marshalWorkspaceUploadChunk(workdir, resolved, request.UploadID, request.Offset, request.Data)
	case "upload-commit":
		return marshalWorkspaceUploadCommit(workdir, resolved, request.UploadID, request.Size, request.SHA256)
	case "upload-abort":
		return marshalFilesAccepted(abortWorkspaceUpload(workdir, resolved, request.UploadID))
	default:
		return nil, fmt.Errorf("files action %q is unknown", action)
	}
}

func marshalFilesAccepted(err error) ([]byte, error) {
	if err != nil {
		return nil, err
	}
	return json.Marshal(map[string]any{"accepted": true})
}

func isWorkspaceTempName(name string) bool {
	return strings.HasPrefix(name, ".nre-files-") || strings.HasPrefix(name, ".nre-upload-")
}

func isWorkspaceInternalEntry(isRoot bool, name string) bool {
	if isWorkspaceTempName(name) {
		return true
	}
	if !isRoot {
		return false
	}
	switch name {
	case "backups", "backup-staging", usedImagesDirName, publishedImagesDirName:
		return true
	default:
		return false
	}
}

func marshalWorkspaceList(workdir, resolved string) ([]byte, error) {
	info, err := os.Lstat(resolved)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, errors.New("file does not exist")
		}
		return nil, err
	}
	if info.Mode()&os.ModeSymlink != 0 {
		return nil, errors.New("file path is not relative to app workdir")
	}
	if !info.IsDir() {
		return nil, errors.New("path is not a directory")
	}
	items, err := os.ReadDir(resolved)
	if err != nil {
		return nil, err
	}
	display, err := workspaceDisplayPath(workdir, resolved)
	if err != nil {
		return nil, err
	}
	isRoot := filepath.Clean(resolved) == filepath.Clean(workdir)
	entries := make([]workspaceFileEntry, 0, len(items))
	for _, item := range items {
		if isWorkspaceInternalEntry(isRoot, item.Name()) {
			continue
		}
		child := filepath.Join(resolved, item.Name())
		childRel, err := workspaceDisplayPath(workdir, child)
		if err != nil {
			return nil, err
		}
		entry := workspaceFileEntry{Name: item.Name(), Path: childRel, Dir: item.IsDir()}
		if details, err := item.Info(); err == nil {
			if !item.IsDir() {
				entry.Size = details.Size()
			}
			if !details.ModTime().IsZero() {
				entry.ModTime = details.ModTime().UTC().Format(time.RFC3339)
			}
		}
		entries = append(entries, entry)
	}
	sort.Slice(entries, func(i, j int) bool {
		if entries[i].Dir != entries[j].Dir {
			return entries[i].Dir
		}
		left := strings.ToLower(entries[i].Name)
		right := strings.ToLower(entries[j].Name)
		if left != right {
			return left < right
		}
		return entries[i].Name < entries[j].Name
	})
	return json.Marshal(map[string]any{"path": display, "entries": entries})
}

func mkdirWorkspacePath(resolved string) error {
	info, err := os.Lstat(resolved)
	if err == nil {
		if info.Mode()&os.ModeSymlink != 0 {
			return errors.New("file path is not relative to app workdir")
		}
		if info.IsDir() {
			return nil
		}
		return errors.New("path is not a directory")
	}
	if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return os.MkdirAll(resolved, 0o755)
}

func marshalWorkspaceRead(workdir, resolved string) ([]byte, error) {
	info, err := os.Lstat(resolved)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, errors.New("file does not exist")
		}
		return nil, err
	}
	if info.Mode()&os.ModeSymlink != 0 {
		return nil, errors.New("file path is not relative to app workdir")
	}
	if info.IsDir() {
		return nil, errors.New("path is a directory")
	}
	display, err := workspaceDisplayPath(workdir, resolved)
	if err != nil {
		return nil, err
	}
	modTime := ""
	if !info.ModTime().IsZero() {
		modTime = info.ModTime().UTC().Format(time.RFC3339)
	}
	size := info.Size()
	file, err := os.Open(resolved)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, errors.New("file does not exist")
		}
		return nil, err
	}
	defer file.Close()
	if size > MaxWorkspaceTextBytes {
		sample, err := io.ReadAll(io.LimitReader(file, 8192))
		if err != nil {
			return nil, err
		}
		binary := isBinaryWorkspacePrefix(sample, size > int64(len(sample)))
		return json.Marshal(map[string]any{
			"path":      display,
			"size":      size,
			"mod_time":  modTime,
			"binary":    binary,
			"too_large": true,
		})
	}
	payload, err := io.ReadAll(io.LimitReader(file, MaxWorkspaceTextBytes+1))
	if err != nil {
		return nil, err
	}
	if int64(len(payload)) > MaxWorkspaceTextBytes {
		sample := payload[:min(len(payload), 8192)]
		binary := isBinaryWorkspacePrefix(sample, true)
		return json.Marshal(map[string]any{
			"path":      display,
			"size":      int64(len(payload)),
			"mod_time":  modTime,
			"binary":    binary,
			"too_large": true,
		})
	}
	size = int64(len(payload))
	binary := isBinaryWorkspaceContent(payload)
	response := map[string]any{
		"path":      display,
		"size":      size,
		"mod_time":  modTime,
		"binary":    binary,
		"too_large": false,
	}
	if !binary {
		if size > WorkspaceTransferChunkBytes {
			response["chunked"] = true
		} else {
			if payload == nil {
				payload = []byte{}
			}
			response["content"] = payload
		}
	}
	return json.Marshal(response)
}

func isBinaryWorkspaceContent(data []byte) bool {
	if bytes.IndexByte(data, 0) >= 0 {
		return true
	}
	return !utf8.Valid(data)
}

func isBinaryWorkspacePrefix(sample []byte, truncated bool) bool {
	if bytes.IndexByte(sample, 0) >= 0 {
		return true
	}
	if truncated {
		for trim := 0; trim < 3 && len(sample) > 0; trim++ {
			if utf8.Valid(sample) {
				return false
			}
			if sample[len(sample)-1] < 0x80 {
				break
			}
			sample = sample[:len(sample)-1]
		}
	}
	return !utf8.Valid(sample)
}

func marshalWorkspaceReadChunk(workdir, resolved string, offset int64, limit int) ([]byte, error) {
	info, err := os.Lstat(resolved)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, errors.New("file does not exist")
		}
		return nil, err
	}
	if info.Mode()&os.ModeSymlink != 0 {
		return nil, errors.New("file path is not relative to app workdir")
	}
	if info.IsDir() {
		return nil, errors.New("path is a directory")
	}
	if info.Size() > MaxWorkspaceBinaryBytes {
		return nil, fmt.Errorf("%w: file exceeds %d bytes", ErrBoundExceeded, MaxWorkspaceBinaryBytes)
	}
	if offset < 0 {
		return nil, errors.New("read offset is invalid")
	}
	if limit == 0 {
		limit = WorkspaceTransferChunkBytes
	}
	if limit < 0 || limit > WorkspaceTransferChunkBytes {
		return nil, errors.New("read limit is invalid")
	}
	display, err := workspaceDisplayPath(workdir, resolved)
	if err != nil {
		return nil, err
	}
	file, err := os.Open(resolved)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, errors.New("file does not exist")
		}
		return nil, err
	}
	defer file.Close()
	stat, err := file.Stat()
	if err != nil {
		return nil, err
	}
	size := stat.Size()
	if size > MaxWorkspaceBinaryBytes {
		return nil, fmt.Errorf("%w: file exceeds %d bytes", ErrBoundExceeded, MaxWorkspaceBinaryBytes)
	}
	if offset > size {
		return nil, errors.New("read offset is invalid")
	}
	modTime := ""
	if !stat.ModTime().IsZero() {
		modTime = stat.ModTime().UTC().Format(time.RFC3339)
	}
	toRead := min(int64(limit), size-offset)
	buf := make([]byte, toRead)
	if toRead > 0 {
		n, readErr := file.ReadAt(buf, offset)
		if readErr != nil && !errors.Is(readErr, io.EOF) {
			return nil, readErr
		}
		buf = buf[:n]
	}
	eof := offset+int64(len(buf)) >= size
	return json.Marshal(map[string]any{
		"path":     display,
		"size":     size,
		"mod_time": modTime,
		"offset":   offset,
		"data":     buf,
		"eof":      eof,
	})
}

func writeWorkspaceFile(workdir, resolved string, content []byte) error {
	if filepath.Clean(resolved) == filepath.Clean(workdir) {
		return errors.New("path is a directory")
	}
	if isWorkspaceTempName(filepath.Base(resolved)) {
		return errors.New("file path is not relative to app workdir")
	}
	if info, err := os.Lstat(resolved); err == nil {
		if info.Mode()&os.ModeSymlink != 0 {
			return errors.New("file path is not relative to app workdir")
		}
		if info.IsDir() {
			if err := ensureBindFilePath(resolved); err != nil {
				return errors.New("path is a directory")
			}
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	dir := filepath.Dir(resolved)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	temporary, err := os.CreateTemp(dir, ".nre-files-*")
	if err != nil {
		return err
	}
	tmpName := temporary.Name()
	success := false
	defer func() {
		if !success {
			_ = os.Remove(tmpName)
		}
	}()
	if err := temporary.Chmod(0o644); err != nil {
		_ = temporary.Close()
		return err
	}
	if _, err := temporary.Write(content); err != nil {
		_ = temporary.Close()
		return err
	}
	if err := temporary.Sync(); err != nil {
		_ = temporary.Close()
		return err
	}
	if err := temporary.Close(); err != nil {
		return err
	}
	if err := atomicReplaceWorkspaceFile(tmpName, resolved); err != nil {
		return err
	}
	success = true
	return nil
}

func atomicReplaceWorkspaceFile(tmpName, target string) error {
	if err := os.Rename(tmpName, target); err != nil {
		if removeErr := os.Remove(target); removeErr != nil && !errors.Is(removeErr, os.ErrNotExist) {
			return err
		}
		if err := os.Rename(tmpName, target); err != nil {
			return err
		}
	}
	return nil
}

func deleteWorkspacePath(workdir, resolved string) error {
	if filepath.Clean(resolved) == filepath.Clean(workdir) {
		return errors.New("app workdir cannot be deleted")
	}
	info, err := os.Lstat(resolved)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return errors.New("file does not exist")
		}
		return err
	}
	if info.Mode()&os.ModeSymlink != 0 {
		return errors.New("file path is not relative to app workdir")
	}
	return os.RemoveAll(resolved)
}

func marshalWorkspaceRename(root, appID, workdir, srcResolved, targetPath string) ([]byte, error) {
	_, dstResolved, err := resolveWorkspaceFilePath(root, appID, targetPath)
	if err != nil {
		return nil, err
	}
	cleanWorkdir := filepath.Clean(workdir)
	cleanSrc := filepath.Clean(srcResolved)
	cleanDst := filepath.Clean(dstResolved)
	if cleanSrc == cleanWorkdir || cleanDst == cleanWorkdir {
		return nil, errors.New("app workdir cannot be renamed")
	}
	if isWorkspaceTempName(filepath.Base(cleanSrc)) || isWorkspaceTempName(filepath.Base(cleanDst)) {
		return nil, errors.New("file path is not relative to app workdir")
	}
	if cleanSrc == cleanDst {
		return nil, errors.New("target path already exists")
	}
	if rel, err := filepath.Rel(cleanSrc, cleanDst); err == nil && rel != "." && relativePathInside(rel) {
		return nil, errors.New("cannot move directory into itself")
	}
	srcInfo, err := os.Lstat(cleanSrc)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, errors.New("source path does not exist")
		}
		return nil, err
	}
	if srcInfo.Mode()&os.ModeSymlink != 0 {
		return nil, errors.New("file path is not relative to app workdir")
	}
	if _, err := os.Lstat(cleanDst); err == nil {
		return nil, errors.New("target path already exists")
	} else if !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	dstParent := filepath.Dir(cleanDst)
	if err := os.MkdirAll(dstParent, 0o755); err != nil {
		return nil, err
	}
	if parentRel, err := filepath.Rel(cleanWorkdir, dstParent); err != nil || !relativePathInside(parentRel) {
		return nil, errors.New("file path is not relative to app workdir")
	} else if err := rejectSymlinkTraversal(cleanWorkdir, parentRel); err != nil {
		return nil, err
	}
	if err := os.Rename(cleanSrc, cleanDst); err != nil {
		return nil, err
	}
	display, err := workspaceDisplayPath(workdir, cleanDst)
	if err != nil {
		return nil, err
	}
	return json.Marshal(map[string]any{"accepted": true, "path": display})
}

func newWorkspaceUploadID() (string, error) {
	var raw [16]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(raw[:]), nil
}

func validWorkspaceUploadID(uploadID string) bool {
	if len(uploadID) < 16 || len(uploadID) > 64 {
		return false
	}
	for i := 0; i < len(uploadID); i++ {
		c := uploadID[i]
		if (c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') {
			continue
		}
		return false
	}
	return true
}

func validWorkspaceSHA256(sum string) bool {
	if len(sum) != 64 {
		return false
	}
	return isHexDigest(sum)
}

func workspaceUploadPartPath(workdir, resolved, uploadID string) (string, error) {
	if filepath.Clean(resolved) == filepath.Clean(workdir) {
		return "", errors.New("path is a directory")
	}
	if isWorkspaceTempName(filepath.Base(resolved)) {
		return "", errors.New("file path is not relative to app workdir")
	}
	if !validWorkspaceUploadID(uploadID) {
		return "", errors.New("upload id is invalid")
	}
	return filepath.Join(filepath.Dir(resolved), ".nre-upload-"+uploadID+".part"), nil
}

func marshalWorkspaceUploadInit(workdir, resolved string, size int64) ([]byte, error) {
	if filepath.Clean(resolved) == filepath.Clean(workdir) {
		return nil, errors.New("path is a directory")
	}
	if isWorkspaceTempName(filepath.Base(resolved)) {
		return nil, errors.New("file path is not relative to app workdir")
	}
	if size < 0 {
		return nil, errors.New("upload size is invalid")
	}
	if size > MaxWorkspaceBinaryBytes {
		return nil, fmt.Errorf("%w: file exceeds %d bytes", ErrBoundExceeded, MaxWorkspaceBinaryBytes)
	}
	if info, err := os.Lstat(resolved); err == nil {
		if info.Mode()&os.ModeSymlink != 0 {
			return nil, errors.New("file path is not relative to app workdir")
		}
		if info.IsDir() {
			entries, readErr := os.ReadDir(resolved)
			if readErr != nil || len(entries) > 0 {
				return nil, errors.New("path is a directory")
			}
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	dir := filepath.Dir(resolved)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	uploadID, err := newWorkspaceUploadID()
	if err != nil {
		return nil, err
	}
	partPath, err := workspaceUploadPartPath(workdir, resolved, uploadID)
	if err != nil {
		return nil, err
	}
	file, err := os.OpenFile(partPath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return nil, err
	}
	if err := file.Close(); err != nil {
		_ = os.Remove(partPath)
		return nil, err
	}
	display, err := workspaceDisplayPath(workdir, resolved)
	if err != nil {
		_ = os.Remove(partPath)
		return nil, err
	}
	return json.Marshal(map[string]any{
		"accepted":   true,
		"path":       display,
		"upload_id":  uploadID,
		"chunk_size": WorkspaceTransferChunkBytes,
	})
}

func marshalWorkspaceUploadChunk(workdir, resolved, uploadID string, offset int64, data []byte) ([]byte, error) {
	partPath, err := workspaceUploadPartPath(workdir, resolved, uploadID)
	if err != nil {
		return nil, err
	}
	if offset < 0 || offset > MaxWorkspaceBinaryBytes {
		return nil, errors.New("upload offset mismatch")
	}
	if len(data) > WorkspaceTransferChunkBytes {
		return nil, fmt.Errorf("%w: upload chunk exceeds %d bytes", ErrBoundExceeded, WorkspaceTransferChunkBytes)
	}
	if int64(len(data)) > MaxWorkspaceBinaryBytes-offset {
		return nil, fmt.Errorf("%w: file exceeds %d bytes", ErrBoundExceeded, MaxWorkspaceBinaryBytes)
	}
	info, err := os.Lstat(partPath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, errors.New("upload session not found")
		}
		return nil, err
	}
	if info.Mode()&os.ModeSymlink != 0 || info.IsDir() {
		return nil, errors.New("upload id is invalid")
	}
	if info.Size() != offset {
		return nil, errors.New("upload offset mismatch")
	}
	if len(data) > 0 {
		file, err := os.OpenFile(partPath, os.O_WRONLY|os.O_APPEND, 0o600)
		if err != nil {
			return nil, err
		}
		written, writeErr := file.Write(data)
		closeErr := file.Close()
		if writeErr != nil {
			return nil, writeErr
		}
		if closeErr != nil {
			return nil, closeErr
		}
		if written != len(data) {
			return nil, io.ErrShortWrite
		}
	}
	display, err := workspaceDisplayPath(workdir, resolved)
	if err != nil {
		return nil, err
	}
	return json.Marshal(map[string]any{
		"accepted":  true,
		"path":      display,
		"upload_id": uploadID,
		"offset":    offset + int64(len(data)),
	})
}

func marshalWorkspaceUploadCommit(workdir, resolved, uploadID string, expectedSize int64, expectedSHA256 string) ([]byte, error) {
	partPath, err := workspaceUploadPartPath(workdir, resolved, uploadID)
	if err != nil {
		return nil, err
	}
	if expectedSize < 0 {
		return nil, errors.New("upload size is invalid")
	}
	if expectedSize > MaxWorkspaceBinaryBytes {
		return nil, fmt.Errorf("%w: file exceeds %d bytes", ErrBoundExceeded, MaxWorkspaceBinaryBytes)
	}
	checksum := strings.ToLower(strings.TrimSpace(expectedSHA256))
	if checksum != "" && !validWorkspaceSHA256(checksum) {
		return nil, errors.New("upload checksum mismatch")
	}
	info, err := os.Lstat(partPath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, errors.New("upload session not found")
		}
		return nil, err
	}
	if info.Mode()&os.ModeSymlink != 0 || info.IsDir() {
		return nil, errors.New("upload id is invalid")
	}
	committed := false
	defer func() {
		if !committed {
			_ = os.Remove(partPath)
		}
	}()
	if info.Size() > MaxWorkspaceBinaryBytes {
		return nil, fmt.Errorf("%w: file exceeds %d bytes", ErrBoundExceeded, MaxWorkspaceBinaryBytes)
	}
	if info.Size() != expectedSize {
		return nil, errors.New("upload size mismatch")
	}
	if checksum != "" {
		actual, err := hashWorkspaceFileSHA256(partPath)
		if err != nil {
			return nil, err
		}
		if actual != checksum {
			return nil, errors.New("upload checksum mismatch")
		}
	}
	if targetInfo, err := os.Lstat(resolved); err == nil {
		if targetInfo.Mode()&os.ModeSymlink != 0 {
			return nil, errors.New("file path is not relative to app workdir")
		}
		if targetInfo.IsDir() {
			if err := ensureBindFilePath(resolved); err != nil {
				return nil, errors.New("path is a directory")
			}
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	file, err := os.OpenFile(partPath, os.O_RDWR, 0o600)
	if err != nil {
		return nil, err
	}
	if err := file.Sync(); err != nil {
		_ = file.Close()
		return nil, err
	}
	if err := file.Chmod(0o644); err != nil {
		_ = file.Close()
		return nil, err
	}
	if err := file.Close(); err != nil {
		return nil, err
	}
	if err := atomicReplaceWorkspaceFile(partPath, resolved); err != nil {
		return nil, err
	}
	committed = true
	display, err := workspaceDisplayPath(workdir, resolved)
	if err != nil {
		return nil, err
	}
	modTime := ""
	finalSize := expectedSize
	if finalInfo, err := os.Lstat(resolved); err == nil {
		finalSize = finalInfo.Size()
		if !finalInfo.ModTime().IsZero() {
			modTime = finalInfo.ModTime().UTC().Format(time.RFC3339)
		}
	}
	return json.Marshal(map[string]any{
		"accepted": true,
		"path":     display,
		"size":     finalSize,
		"mod_time": modTime,
	})
}

func hashWorkspaceFileSHA256(filePath string) (string, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return "", err
	}
	defer file.Close()
	hasher := sha256.New()
	if _, err := io.Copy(hasher, file); err != nil {
		return "", err
	}
	return hex.EncodeToString(hasher.Sum(nil)), nil
}

func abortWorkspaceUpload(workdir, resolved, uploadID string) error {
	partPath, err := workspaceUploadPartPath(workdir, resolved, uploadID)
	if err != nil {
		return err
	}
	info, err := os.Lstat(partPath)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if info.Mode()&os.ModeSymlink != 0 || info.IsDir() {
		return errors.New("upload id is invalid")
	}
	if err := os.Remove(partPath); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}

func (controller *Controller) dockerServerVersion(ctx context.Context) (string, error) {
	output, err := controller.runCommand(ctx, "", "docker", "version", "--format", "{{.Server.Version}}")
	if err != nil {
		return "", err
	}
	return parseDockerServerVersion(output)
}

func parseDockerServerVersion(output []byte) (string, error) {
	text := normalizeCommandOutput(output)
	if text == "" {
		return "", errors.New("docker server version is missing")
	}
	line := text
	if i := strings.IndexByte(text, '\n'); i >= 0 {
		line = strings.TrimSpace(text[:i])
	}
	if unusableDockerVersion(line) {
		return "", errors.New("docker server version is missing")
	}
	return strings.TrimPrefix(line, "v"), nil
}

func unusableDockerVersion(line string) bool {
	lower := strings.ToLower(strings.TrimSpace(line))
	if lower == "" || lower == "<no value>" {
		return true
	}
	if containsLocalDockerMarker(lower) || strings.Contains(lower, "cannot connect") {
		return true
	}
	return false
}

func (controller *Controller) dockerImageDigest(ctx context.Context, image string) (string, error) {
	digest, _, err := controller.dockerImageInspect(ctx, image)
	return digest, err
}

func (controller *Controller) dockerImageInspect(ctx context.Context, image string) (digest, arch string, err error) {
	output, err := controller.runCommand(ctx, "", "docker", "image", "inspect", "--format", localImageDigestFormat, image)
	if err != nil {
		return "", "", sanitizeDockerError(err, emptyImageDigestMessage)
	}
	digest, arch = parseLocalImageInspect(output)
	if digest == "" {
		return "", "", errors.New(emptyImageDigestMessage)
	}
	return digest, arch, nil
}

func (controller *Controller) dockerRegistryDigest(ctx context.Context, image, current, arch string) string {
	ctx, cancel := context.WithTimeout(ctx, registryLookupTimeout)
	defer cancel()
	if registry, repository := splitDockerRepository(image); registry == "docker.io" {
		if mirrors, err := controller.dockerRegistryMirrors(ctx); err == nil {
			for _, mirror := range mirrors {
				if digest, err := mirrorImageDigest(ctx, mirror, image, repository, current, arch); err == nil && digest != "" {
					return digest
				}
			}
		}
	}
	var index string
	output, err := controller.runCommand(ctx, "", "docker", "buildx", "imagetools", "inspect", "--format", registryImagetoolsFormat, image)
	if err == nil {
		index = parseRegistryDigest(output)
	}
	var platforms []registryPlatformDigest
	output, err = controller.runCommand(ctx, "", "docker", "manifest", "inspect", "--verbose", image)
	if err == nil {
		platforms = parseRegistryPlatforms(output)
		if index == "" {
			index = parseRegistryDigest(output)
		}
	}
	if resolved := resolveRegistryDigest(current, index, platforms, arch); resolved != "" {
		return resolved
	}
	return index
}

func (controller *Controller) runCommand(ctx context.Context, dir, name string, args ...string) ([]byte, error) {
	runner := controller.commandRunner
	if runner == nil {
		runner = execCommandRunner{}
	}
	return runner.Run(ctx, dir, name, args...)
}

func (controller *Controller) callWorkDirRoot(payloadWorkDir string) string {
	if strings.TrimSpace(payloadWorkDir) != "" {
		return payloadWorkDir
	}
	return controller.executionWorkDirRoot()
}

func (controller *Controller) executionWorkDirRoot() string {
	if controller != nil && strings.TrimSpace(controller.uiWorkDirRoot) != "" {
		return controller.uiWorkDirRoot
	}
	return defaultExecutionWorkDirRoot()
}

func defaultExecutionWorkDirRoot() string {
	if env := strings.TrimSpace(os.Getenv("NRE_PLUGIN_APP_WORKDIR")); env != "" {
		return env
	}
	if home, err := os.UserHomeDir(); err == nil {
		if home = strings.TrimSpace(home); home != "" {
			// Linux RPC plugin sandboxes deliberately use /nonexistent as HOME.
			// Compose files are only staging input there: the Agent's Docker
			// proxy persists them below its managed workspace root. Keep the
			// staging copy in the sandbox's writable temporary directory.
			if root, ok := sandboxExecutionWorkDirRoot(runtime.GOOS, home, os.TempDir()); ok {
				return root
			}
			return filepath.Join(home, ".nre", "docker-app")
		}
	}
	if runtime.GOOS == "windows" {
		base := strings.TrimSpace(os.Getenv("ProgramData"))
		if base == "" {
			base = `C:\ProgramData`
		}
		return filepath.Join(base, "nre-docker-app")
	}
	return "/var/lib/nre-docker-app"
}

func sandboxExecutionWorkDirRoot(goos, home, temporary string) (string, bool) {
	if goos == "windows" || strings.TrimSpace(home) != "/nonexistent" {
		return "", false
	}
	temporary = strings.TrimSpace(temporary)
	if temporary == "" {
		return "", false
	}
	return filepath.Join(temporary, "nre-docker-app"), true
}

func composeCallFailure(action string, _ []byte, _ error) error {
	// Docker output and runner errors may echo values resolved from the submitted
	// Compose document or .env. Keep only the validated operation stage public.
	return fmt.Errorf("compose %s failed", action)
}

func filesCallFailure(action string, err error) error {
	if err == nil {
		return nil
	}
	text := sanitizePublicText(err.Error())
	if strings.HasPrefix(text, "files ") {
		return err
	}
	cause := publicFilesCause(err)
	action = strings.TrimSpace(action)
	if action == "" {
		action = "call"
	}
	if cause == "" {
		return fmt.Errorf("files %s failed", action)
	}
	return fmt.Errorf("files %s failed: %s", action, cause)
}

func publicFilesCause(err error) string {
	if err == nil {
		return ""
	}
	text := sanitizePublicText(err.Error())
	if text == "" {
		return ""
	}
	if strings.HasPrefix(text, "files ") || filesPublicCauseAllowed(text) {
		return text
	}
	return ""
}

func filesPublicCauseAllowed(text string) bool {
	return strings.Contains(text, "file path is not relative") ||
		strings.Contains(text, "relative bind escapes") ||
		strings.Contains(text, "file exceeds") ||
		strings.Contains(text, "file content is invalid") ||
		strings.Contains(text, "file does not exist") ||
		strings.Contains(text, "path is not a directory") ||
		strings.Contains(text, "path is a directory") ||
		strings.Contains(text, "app workdir cannot be deleted") ||
		strings.Contains(text, "app workdir cannot be renamed") ||
		strings.Contains(text, "target path already exists") ||
		strings.Contains(text, "source path does not exist") ||
		strings.Contains(text, "cannot move directory into itself") ||
		strings.Contains(text, "upload id is invalid") ||
		strings.Contains(text, "upload size is invalid") ||
		strings.Contains(text, "upload offset mismatch") ||
		strings.Contains(text, "upload size mismatch") ||
		strings.Contains(text, "upload checksum mismatch") ||
		strings.Contains(text, "upload chunk exceeds") ||
		strings.Contains(text, "upload session not found") ||
		strings.Contains(text, "read offset is invalid") ||
		strings.Contains(text, "read limit is invalid")
}

func writeAppEnvironment(dir, value string) error {
	if len(value) > MaxConfigBytes || strings.ContainsRune(value, '\x00') {
		return errors.New("compose environment is invalid")
	}
	temporary, err := os.CreateTemp(dir, ".env-*")
	if err != nil {
		return err
	}
	path := temporary.Name()
	defer func() { _ = os.Remove(path) }()
	if err := temporary.Chmod(0o600); err != nil {
		_ = temporary.Close()
		return err
	}
	if _, err := temporary.WriteString(value); err != nil {
		_ = temporary.Close()
		return err
	}
	if err := temporary.Sync(); err != nil {
		_ = temporary.Close()
		return err
	}
	if err := temporary.Close(); err != nil {
		return err
	}
	return os.Rename(path, filepath.Join(dir, ".env"))
}

func agentIDFromPayload(payload []byte) (string, error) {
	if len(payload) == 0 {
		return "", errors.New("agent id is invalid")
	}
	var raw map[string]any
	if err := json.Unmarshal(payload, &raw); err != nil {
		return "", errors.New("engine report payload is invalid")
	}
	agentID := stringField(raw, "agent_id")
	if agentID == "" {
		agentID = stringField(raw, "id")
	}
	if !validAgentID(agentID) {
		return "", errors.New("agent id is invalid")
	}
	return agentID, nil
}

func parseLocalImageDigest(output []byte) string {
	digest, _ := parseLocalImageInspect(output)
	return digest
}

func parseLocalImageInspect(output []byte) (digest, arch string) {
	text := normalizeCommandOutput(output)
	var payload any
	if json.Unmarshal([]byte(text), &payload) == nil {
		return localDigestFromInspectJSON(payload), architectureFromInspectJSON(payload)
	}
	lines := strings.Split(text, "\n")
	rest := text
	if len(lines) > 1 {
		first := strings.TrimSpace(lines[0])
		if first != "" && first != "<no value>" && imageDigestValue(first) == "" {
			arch = normalizeDockerArch(first)
			rest = strings.TrimSpace(strings.Join(lines[1:], "\n"))
		}
	}
	if digest = imageDigestValue(rest); digest != "" {
		return digest, arch
	}
	return firstLineDigest(rest), arch
}

type registryPlatformDigest struct {
	Arch   string
	Digest string
}

func parseRegistryPlatforms(output []byte) []registryPlatformDigest {
	text := normalizeCommandOutput(output)
	var payload any
	if json.Unmarshal([]byte(text), &payload) != nil {
		return nil
	}
	return registryPlatformsFromJSON(payload)
}

func registryPlatformsFromJSON(payload any) []registryPlatformDigest {
	switch typed := payload.(type) {
	case []any:
		out := make([]registryPlatformDigest, 0, len(typed))
		for _, item := range typed {
			out = append(out, registryPlatformsFromJSON(item)...)
		}
		return out
	case map[string]any:
		if manifests, ok := typed["manifests"].([]any); ok {
			return registryPlatformsFromJSON(manifests)
		}
		if nested, ok := typed["Descriptor"].(map[string]any); ok {
			if platform := registryPlatformFromDescriptor(nested); platform.Digest != "" {
				return []registryPlatformDigest{platform}
			}
		}
		if nested, ok := typed["descriptor"].(map[string]any); ok {
			if platform := registryPlatformFromDescriptor(nested); platform.Digest != "" {
				return []registryPlatformDigest{platform}
			}
		}
		if platform := registryPlatformFromDescriptor(typed); platform.Digest != "" && platform.Arch != "" {
			return []registryPlatformDigest{platform}
		}
	}
	return nil
}

func registryPlatformFromDescriptor(payload map[string]any) registryPlatformDigest {
	digest := imageDigestValue(stringField(payload, "digest"))
	if digest == "" {
		digest = imageDigestValue(stringField(payload, "Digest"))
	}
	arch := architectureFromInspectJSON(payload)
	if nested, ok := payload["platform"].(map[string]any); ok {
		if value := architectureFromInspectJSON(nested); value != "" {
			arch = value
		}
	}
	if nested, ok := payload["Platform"].(map[string]any); ok {
		if value := architectureFromInspectJSON(nested); value != "" {
			arch = value
		}
	}
	return registryPlatformDigest{Arch: arch, Digest: digest}
}

func architectureFromInspectJSON(payload any) string {
	typed, ok := payload.(map[string]any)
	if !ok {
		return ""
	}
	for _, key := range []string{"Architecture", "architecture", "Arch", "arch"} {
		if arch := normalizeDockerArch(stringField(typed, key)); arch != "" {
			return arch
		}
	}
	return ""
}

func normalizeDockerArch(arch string) string {
	switch strings.ToLower(strings.TrimSpace(arch)) {
	case "":
		return ""
	case "x86_64", "x86-64", "amd64":
		return "amd64"
	case "aarch64", "arm64":
		return "arm64"
	case "armhf", "armv7l", "arm/v7":
		return "arm"
	default:
		return strings.ToLower(strings.TrimSpace(arch))
	}
}

func resolveRegistryDigest(current, index string, platforms []registryPlatformDigest, arch string) string {
	currentCore := digestCore(current)
	if currentCore == "" {
		return ""
	}
	if indexCore := digestCore(index); indexCore != "" && indexCore == currentCore {
		return sameFormDigest(current, index)
	}
	// Production inspect always prints Architecture before RepoDigests[0] (the
	// multi-arch index). Compare a platform digest only when current already is
	// one; otherwise keep index-to-index so an index is not mixed with a child.
	matchedPlatform := false
	for _, platform := range platforms {
		if digestCore(platform.Digest) == currentCore {
			matchedPlatform = true
			break
		}
	}
	if !matchedPlatform {
		return sameFormDigest(current, index)
	}
	arch = normalizeDockerArch(arch)
	if arch != "" {
		for _, platform := range platforms {
			if platform.Arch == arch {
				if formed := sameFormDigest(current, platform.Digest); formed != "" {
					return formed
				}
			}
		}
	}
	for _, platform := range platforms {
		if digestCore(platform.Digest) == currentCore {
			return sameFormDigest(current, platform.Digest)
		}
	}
	return sameFormDigest(current, index)
}

func parseRegistryDigest(output []byte) string {
	text := normalizeCommandOutput(output)
	var payload any
	if json.Unmarshal([]byte(text), &payload) == nil {
		return registryDigestFromJSON(payload)
	}
	if !strings.ContainsAny(text, " \t\r\n") {
		return imageDigestValue(text)
	}
	// Some Buildx versions ignore the format and print the full report.
	// Only the header describes the tag. Child Name lines can point to
	// other platforms or attestations, neither of which is the tag digest.
	for line := range strings.Lines(text) {
		if strings.HasPrefix(line, "Manifests:") {
			break
		}
		if value, ok := strings.CutPrefix(line, "Digest:"); ok {
			hex, ok := strings.CutPrefix(strings.TrimSpace(value), "sha256:")
			if !ok || !sha256Hex(hex) {
				return ""
			}
			return "sha256:" + hex
		}
	}
	return ""
}

func localDigestFromInspectJSON(payload any) string {
	switch typed := payload.(type) {
	case []any:
		for _, item := range typed {
			if digest := localDigestFromInspectJSON(item); digest != "" {
				return digest
			}
		}
	case map[string]any:
		if digest := firstRepoDigest(typed["RepoDigests"]); digest != "" {
			return digest
		}
		if digest := firstRepoDigest(typed["repoDigests"]); digest != "" {
			return digest
		}
		if digest := imageDigestValue(stringField(typed, "Id")); digest != "" {
			return digest
		}
		if digest := imageDigestValue(stringField(typed, "id")); digest != "" {
			return digest
		}
	}
	return ""
}

func firstRepoDigest(value any) string {
	switch typed := value.(type) {
	case []any:
		for _, item := range typed {
			text, ok := item.(string)
			if !ok {
				continue
			}
			if digest := imageDigestValue(text); digest != "" {
				return digest
			}
		}
	case []string:
		for _, text := range typed {
			if digest := imageDigestValue(text); digest != "" {
				return digest
			}
		}
	case string:
		return imageDigestValue(typed)
	}
	return ""
}

func registryDigestFromJSON(payload any) string {
	switch typed := payload.(type) {
	case []any:
		// Verbose multi-arch inspect is a platform descriptor array, not the tag digest.
		return ""
	case map[string]any:
		for _, key := range []string{"Manifest", "manifest"} {
			nested, ok := typed[key].(map[string]any)
			if !ok {
				continue
			}
			if digest := registryDigestFromJSON(nested); digest != "" {
				return digest
			}
		}
		for _, key := range []string{"Descriptor", "descriptor"} {
			nested, ok := typed[key].(map[string]any)
			if !ok {
				continue
			}
			if digest := imageDigestValue(stringField(nested, "digest")); digest != "" {
				return digest
			}
			if digest := imageDigestValue(stringField(nested, "Digest")); digest != "" {
				return digest
			}
		}
		if digest := imageDigestValue(stringField(typed, "digest")); digest != "" {
			return digest
		}
		if digest := imageDigestValue(stringField(typed, "Digest")); digest != "" {
			return digest
		}
	case string:
		return imageDigestValue(typed)
	}
	return ""
}

func sameFormDigest(current, latest string) string {
	core := digestCore(latest)
	if core == "" {
		return ""
	}
	if at := strings.LastIndex(current, "@"); at >= 0 {
		prefix := strings.TrimSpace(current[:at])
		if prefix != "" && imageDigestValue(prefix+"@"+core) != "" {
			return prefix + "@" + core
		}
	}
	return core
}

func firstLineDigest(text string) string {
	lines := strings.Split(text, "\n")
	for i := len(lines) - 1; i >= 0; i-- {
		if digest := imageDigestValue(lines[i]); digest != "" {
			return digest
		}
	}
	return ""
}

func imageDigestValue(raw string) string {
	value := strings.TrimSpace(raw)
	value = strings.Trim(value, `"'`)
	if value == "" || value == "<no value>" {
		return ""
	}
	if containsLocalDockerMarker(strings.ToLower(value)) {
		return ""
	}
	if digestCore(value) == "" {
		return ""
	}
	if at := strings.LastIndex(value, "@"); at >= 0 {
		prefix := strings.TrimSpace(value[:at])
		if prefix == "" {
			return digestCore(value)
		}
		return prefix + "@" + digestCore(value)
	}
	return digestCore(value)
}

func digestCore(value string) string {
	value = strings.TrimSpace(value)
	value = strings.Trim(value, `"'`)
	if at := strings.LastIndex(value, "@"); at >= 0 {
		value = value[at+1:]
	}
	algo, hex, ok := strings.Cut(value, ":")
	if !ok {
		return ""
	}
	algo = strings.ToLower(strings.TrimSpace(algo))
	hex = strings.ToLower(strings.TrimSpace(hex))
	if algo != "sha256" || len(hex) < 8 || !isHexDigest(hex) {
		return ""
	}
	return algo + ":" + hex
}

func isHexDigest(value string) bool {
	if value == "" {
		return false
	}
	for i := 0; i < len(value); i++ {
		c := value[i]
		if c >= '0' && c <= '9' || c >= 'a' && c <= 'f' || c >= 'A' && c <= 'F' {
			continue
		}
		return false
	}
	return true
}

func normalizeCommandOutput(output []byte) string {
	return strings.ReplaceAll(string(bytes.TrimSpace(output)), "\r\n", "\n")
}

func sanitizeDockerError(err error, fallback string) error {
	if err == nil {
		return errors.New(fallback)
	}
	if containsLocalDockerMarker(strings.ToLower(err.Error())) {
		return errors.New(fallback)
	}
	return err
}
