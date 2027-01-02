package dockerapp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	pluginsdk "github.com/sakullla/nginx-reverse-emby/plugin-sdk/go"
	"go.yaml.in/yaml/v4"
)

// Backup run orchestration. The control plane (hostCapabilityRuntime) gates on
// a configured S3 repository and a managed app, then drives the Agent execution
// face: one volume-archive plugin call per operable volume, one backup-pack
// call that bundles compose + workspace + staged volume archives into a
// temporary .tar.zst artifact under the workspace backups/ directory, one
// backup-s3 upload call, and one backup-s3 put-meta call that writes the
// self-describing <artifact>.meta.json sidecar. The backups state record is
// written last and the local workspace .tar.zst is discarded once S3 upload
// and state persistence succeed, freeing node disk space. Any stage failure
// leaves no record, no staging residue, no partial local artifact, and no
// unrecorded S3 objects. Running apps are never stopped or started.

const (
	// backupPackActionPack bundles one artifact from staged inputs.
	backupPackActionPack = "pack"
	// backupPackActionClean removes the workspace staging tree of a failed run.
	backupPackActionClean = "clean"
	// backupPackActionDiscard removes one local artifact after upload or on failure.
	backupPackActionDiscard = "discard"
)

const (
	// backupArtifactDir is the app-workspace directory holding temporary packed
	// or downloaded backup artifacts.
	backupArtifactDir = "backups"
	// backupStagingDir is the workspace-local staging tree root written by
	// volume archive operations (SDK staging convention).
	backupStagingDir = "backup-staging"
)

// Agent execution-face pack failure stages. Closed strings: local paths and
// OS errors never reach them.
const (
	backupPackStageInvalid        = "pack request is invalid"
	backupPackStageUnavailable    = "workspace is not available"
	backupPackStageArchiveMissing = "staged volume archive is missing"
	backupPackStageArtifactFailed = "artifact could not be created"
)

// Control-plane run failure stages. Closed strings, wrapped with the failing
// sub-call error where one exists.
const (
	backupRunStageAppInvalid      = "app id is invalid"
	backupRunStageNoteInvalid     = "backup note is invalid"
	backupRunStageVolumeInvalid   = "volume name is invalid"
	backupRunStageUnmanagedBind   = "relative bind is not operable"
	backupRunStageStagingSource   = "bind source is inside the staging tree"
	backupRunStageConflict        = "volume archive names conflict"
	backupRunStageVolumeLimit     = "volume count exceeds limit"
	backupRunStageRecordStore     = "backup record could not be stored"
	backupRunStageObjectMismatch  = "uploaded object does not match the artifact"
	backupRunStageObjectReference = "backup object reference is invalid"
)

const backupRunCleanupTimeout = 15 * time.Second

var (
	// ErrBackupRunAppUnknown rejects backups for apps that are not stored.
	ErrBackupRunAppUnknown = errors.New("app is not managed")
)

// isBackupOwnedWorkspaceTree reports whether one top-level workspace entry is
// a plugin-owned backup tree: artifacts under backups/ and staged volume
// archives under backup-staging/. They never become workspace members.
func isBackupOwnedWorkspaceTree(rel string) bool {
	return rel == backupArtifactDir || rel == backupStagingDir
}

func backupRunFailure(stage string, args ...any) error {
	if len(args) == 0 {
		return fmt.Errorf("backup run failed: %s", stage)
	}
	return fmt.Errorf("backup run failed: %s (%s)", stage, fmt.Sprint(args...))
}

func backupPackFailure(stage string) error {
	return fmt.Errorf("backup pack failed: %s", stage)
}

// backupScopeBindView describes one Compose volume entry for the app backup
// scope preview.
type backupScopeBindView struct {
	Service string `json:"service"`
	Source  string `json:"source"`
	Target  string `json:"target,omitempty"`
}

// backupScopeView projects what a backup of one app will include vs skip.
type backupScopeView struct {
	Compose          bool                  `json:"compose"`
	RelativeBinds    []backupScopeBindView `json:"relative_binds"`
	NamedVolumes     []backupScopeBindView `json:"named_volumes"`
	SkippedHostBinds []backupScopeBindView `json:"skipped_host_binds"`
	Error            string                `json:"error,omitempty"`
}

// projectBackupScope parses a Compose document (supporting both short scalar
// and long mapping volume syntax) and projects included relative binds,
// included named volumes, and skipped host binds for the UI backup preview.
func projectBackupScope(document string) *backupScopeView {
	scope := &backupScopeView{
		Compose:          strings.TrimSpace(document) != "",
		RelativeBinds:    []backupScopeBindView{},
		NamedVolumes:     []backupScopeBindView{},
		SkippedHostBinds: []backupScopeBindView{},
	}
	if !scope.Compose {
		return scope
	}
	var file composeBindDocument
	if err := yaml.Unmarshal([]byte(document), &file); err != nil {
		scope.Error = "Compose 配置解析失败，无法预览备份范围"
		return scope
	}
	serviceNames := make([]string, 0, len(file.Services))
	for name := range file.Services {
		serviceNames = append(serviceNames, name)
	}
	sort.Strings(serviceNames)
	for _, serviceName := range serviceNames {
		service := file.Services[serviceName]
		for _, entry := range service.Volumes {
			source := strings.TrimSpace(entry.Source)
			if source == "" {
				continue
			}
			item := backupScopeBindView{
				Service: serviceName,
				Source:  source,
				Target:  strings.TrimSpace(entry.Target),
			}
			switch classifyBindSource(source) {
			case bindRelative:
				scope.RelativeBinds = append(scope.RelativeBinds, item)
			case bindHost:
				scope.SkippedHostBinds = append(scope.SkippedHostBinds, item)
			default:
				scope.NamedVolumes = append(scope.NamedVolumes, item)
			}
		}
	}
	if _, err := planBackupVolumes(document); err != nil {
		scope.Error = backupPublicMessage(err, "backup-run")
		if scope.Error == "" {
			scope.Error = "Compose 卷配置存在备份冲突"
		}
	}
	return scope
}

// backupVolumePlan is one operable compose volume: the compose source spec,
// the staged archive member name (flatten form, staging convention), and the
// artifact member base name. Member names are prefixed per volume class (vol-
// for named volumes, bind- for relative binds) so a named volume and a
// relative bind can never collapse onto the same artifact member even when
// their staged names match.
type backupVolumePlan struct {
	Spec   string `json:"spec"`
	Staged string `json:"staged"`
	Member string `json:"member"`
}

// planBackupVolumes extracts the backup-operable volumes from a compose
// document: named volumes and workspace-relative binds. Host binds are host
// state, not app state, and stay outside the backup. Before anything runs,
// staged-name collisions across volume classes ("data" vs "./data",
// "configs/app" vs "configs_app") and binds whose source points into the
// staging tree fail explicitly instead of silently overwriting staged
// archives or archiving plugin-owned staging state.
func planBackupVolumes(document string) ([]backupVolumePlan, error) {
	if strings.TrimSpace(document) == "" {
		return nil, nil
	}
	var file composeBindDocument
	if err := yaml.Unmarshal([]byte(document), &file); err != nil {
		return nil, ErrInvalidCompose
	}
	sources := make([]string, 0, len(file.Services))
	for _, service := range file.Services {
		for _, entry := range service.Volumes {
			source := strings.TrimSpace(entry.Source)
			if source == "" {
				continue
			}
			sources = append(sources, source)
		}
	}
	sort.Strings(sources)
	stagedOwner := map[string]string{}
	plans := make([]backupVolumePlan, 0, len(sources))
	for index, source := range sources {
		if index > 0 && sources[index-1] == source {
			continue
		}
		switch classifyBindSource(source) {
		case bindHost:
			continue
		case bindNamed:
			if !validBackupVolumeName(source) || len(stagedNameWithSuffix(source)) > backupVolumeNameMax {
				return nil, backupRunFailure(backupRunStageVolumeInvalid, source)
			}
			plans = append(plans, backupVolumePlan{Spec: source, Staged: source, Member: "vol-" + source})
		default:
			flattened, ok := stagedVolumeMemberName(source)
			if !ok {
				return nil, backupRunFailure(backupRunStageUnmanagedBind, source)
			}
			if backupSourceInsideStaging(source) {
				return nil, backupRunFailure(backupRunStageStagingSource, source)
			}
			if len(stagedNameWithSuffix(flattened)) > backupVolumeNameMax {
				return nil, backupRunFailure(backupRunStageVolumeInvalid, source)
			}
			plans = append(plans, backupVolumePlan{Spec: source, Staged: flattened, Member: "bind-" + flattened})
		}
	}
	for _, plan := range plans {
		if owner, exists := stagedOwner[plan.Staged]; exists {
			return nil, backupRunFailure(backupRunStageConflict, owner+" and "+plan.Spec)
		}
		stagedOwner[plan.Staged] = plan.Spec
	}
	if len(plans) > backupVolumeMax {
		return nil, backupRunFailure(backupRunStageVolumeLimit)
	}
	sort.Slice(plans, func(i, j int) bool { return plans[i].Member < plans[j].Member })
	return plans, nil
}

// backupSourceInsideStaging reports whether a workspace-relative bind source
// resolves inside the plugin-owned staging tree.
func backupSourceInsideStaging(source string) bool {
	normalized := strings.ReplaceAll(strings.TrimSpace(source), "\\", "/")
	normalized = strings.TrimPrefix(normalized, "./")
	cleaned := path.Clean(normalized)
	return cleaned == backupStagingDir || strings.HasPrefix(cleaned, backupStagingDir+"/")
}

// stagedNameWithSuffix is the staged archive file name (member plus ".tar")
// the execution face writes for one planned volume.
func stagedNameWithSuffix(staged string) string {
	return staged + ".tar"
}

type backupPackRequest struct {
	Action  string             `json:"action"`
	AgentID string             `json:"agent_id"`
	AppID   string             `json:"app_id"`
	WorkDir string             `json:"workdir"`
	Compose string             `json:"compose"`
	Created string             `json:"created"`
	Path    string             `json:"path"`
	Volumes []backupVolumePlan `json:"volumes"`
}

// callBackupPack is the Agent execution-face entry for backup packing: it
// bundles the staged volume archives, the compose document, and the workspace
// into one artifact under the workspace backups/ directory, or removes run
// residue (staging tree, temporary artifact).
func (controller *Controller) callBackupPack(ctx context.Context, payload []byte) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	var request backupPackRequest
	if err := json.Unmarshal(payload, &request); err != nil {
		return nil, backupPackFailure(backupPackStageInvalid)
	}
	if !validID(request.AppID) {
		return nil, backupPackFailure(backupPackStageInvalid)
	}
	switch strings.TrimSpace(request.Action) {
	case backupPackActionPack:
		return controller.backupPackArtifact(ctx, request)
	case backupPackActionClean:
		return controller.backupPackClean(request)
	case backupPackActionDiscard:
		return controller.backupPackDiscard(request)
	default:
		return nil, fmt.Errorf("backup-pack action %q is unknown", strings.TrimSpace(request.Action))
	}
}

// backupPackArtifact packs one artifact from the staged volume archives and
// the workspace. Staged archives are consumed and removed whether the run
// succeeds or fails, and the artifact library guarantees no partial product.
func (controller *Controller) backupPackArtifact(ctx context.Context, request backupPackRequest) ([]byte, error) {
	if !boundedCompose(request.Compose, MaxConfigBytes) {
		return nil, backupPackFailure(backupPackStageInvalid)
	}
	created := time.Now().UTC()
	if trimmed := strings.TrimSpace(request.Created); trimmed != "" {
		parsed, err := time.Parse(time.RFC3339, trimmed)
		if err != nil {
			return nil, backupPackFailure(backupPackStageInvalid)
		}
		created = parsed.UTC()
	}
	if len(request.Volumes) > backupVolumeMax {
		return nil, backupPackFailure(backupPackStageInvalid)
	}
	root := controller.callWorkDirRoot(request.WorkDir)
	workdir, err := AppWorkDir(root, request.AppID)
	if err != nil {
		return nil, backupPackFailure(backupPackStageUnavailable)
	}
	if err := os.MkdirAll(workdir, 0o755); err != nil {
		return nil, backupPackFailure(backupPackStageUnavailable)
	}
	files := make([]*os.File, 0, len(request.Volumes))
	defer func() {
		for _, file := range files {
			_ = file.Close()
			_ = os.Remove(file.Name())
		}
	}()
	stagedSeen := make(map[string]struct{}, len(request.Volumes))
	memberSeen := make(map[string]struct{}, len(request.Volumes))
	managed := map[string]bool{}
	volumes := make([]BackupVolumeSource, 0, len(request.Volumes))
	for _, volume := range request.Volumes {
		staged := strings.TrimSpace(volume.Staged)
		member := strings.TrimSpace(volume.Member)
		if staged == "" || !validBackupVolumeName(staged) || !validBackupVolumeName(member) {
			return nil, backupPackFailure(backupPackStageInvalid)
		}
		if _, duplicate := stagedSeen[staged]; duplicate {
			return nil, backupPackFailure(backupPackStageInvalid)
		}
		if _, duplicate := memberSeen[member]; duplicate {
			return nil, backupPackFailure(backupPackStageInvalid)
		}
		if member == bindArchiveID(volume.Spec) && staged == member && classifyBindSource(volume.Spec) == bindRelative {
			managed[path.Clean(volume.Spec)] = true
		}
		stagedSeen[staged] = struct{}{}
		memberSeen[member] = struct{}{}
		stagedPath := volumeStagedArchivePath(root, request.AppID, staged)
		file, err := os.Open(stagedPath)
		if err != nil {
			return nil, backupPackFailure(backupPackStageArchiveMissing)
		}
		info, statErr := file.Stat()
		if statErr != nil || info.Mode()&os.ModeSymlink != 0 || !info.Mode().IsRegular() {
			file.Close()
			return nil, backupPackFailure(backupPackStageArchiveMissing)
		}
		files = append(files, file)
		volumes = append(volumes, BackupVolumeSource{Name: member, Tar: file})
	}
	destDir := filepath.Join(workdir, backupArtifactDir)
	if err := os.MkdirAll(destDir, 0o755); err != nil {
		return nil, backupPackFailure(backupPackStageUnavailable)
	}
	info, err := createBackupArtifact(ctx, destDir, BackupSource{
		AppID: request.AppID, Compose: request.Compose, Workdir: workdir,
		Volumes: volumes, CreatedAt: created, ManagedBinds: managed,
	})
	if err != nil {
		return nil, backupPackFailure(backupPackStageArtifactFailed)
	}
	display, err := workspaceDisplayPath(workdir, info.Path)
	if err != nil {
		return nil, backupPackFailure(backupPackStageArtifactFailed)
	}
	return json.Marshal(map[string]any{
		"accepted": true, "path": display, "name": filepath.Base(info.Path),
		"size": info.Size, "sha256": info.SHA256, "created": info.Manifest.CreatedAt,
	})
}

// backupPackClean removes the workspace staging tree of one app.
func (controller *Controller) backupPackClean(request backupPackRequest) ([]byte, error) {
	workdir, err := AppWorkDir(controller.callWorkDirRoot(request.WorkDir), request.AppID)
	if err != nil {
		return nil, backupPackFailure(backupPackStageUnavailable)
	}
	if err := os.RemoveAll(filepath.Join(workdir, backupStagingDir)); err != nil {
		return nil, backupPackFailure(backupPackStageUnavailable)
	}
	return json.Marshal(map[string]any{"accepted": true})
}

// backupPackDiscard removes one local artifact under workspace backups/. Only
// files inside backups/ with the artifact suffix are removable.
func (controller *Controller) backupPackDiscard(request backupPackRequest) ([]byte, error) {
	workdir, err := AppWorkDir(controller.callWorkDirRoot(request.WorkDir), request.AppID)
	if err != nil {
		return nil, backupPackFailure(backupPackStageUnavailable)
	}
	rel, ok := safeBackupEntryName(strings.TrimSpace(request.Path))
	if !ok || path.Base(rel) == rel || path.Dir(rel) != backupArtifactDir || !strings.HasSuffix(rel, backupArtifactSuffix) {
		return nil, backupPackFailure(backupPackStageInvalid)
	}
	if err := os.Remove(filepath.Join(workdir, filepath.FromSlash(rel))); err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, backupPackFailure(backupPackStageUnavailable)
	}
	return json.Marshal(map[string]any{"accepted": true})
}

// packedBackupArtifact is the verified pack result the control plane builds
// the record from.
type packedBackupArtifact struct {
	Name    string
	Path    string
	Size    int64
	SHA256  string
	Created string
}

// BackupRunOptions configures optional consistency and progress reporting for
// one backup execution.
type BackupRunOptions struct {
	HostBinds          []string
	StopForConsistency bool
	OnStage            func(stage string, progress int, summary string)
	OnRestartError     func(err error)
}

type backupRunOptionsRuntime interface {
	RunBackupWithOptions(ctx context.Context, appID string, repo BackupS3Repository, note string, opts BackupRunOptions) (BackupRecord, error)
}

// BackupRetentionPolicy configures post-backup S3 snapshot pruning for one app.
// At least the newest valid snapshot is always preserved regardless of limits.
type BackupRetentionPolicy struct {
	KeepLast   int `json:"keep_last,omitempty"`
	MaxAgeDays int `json:"max_age_days,omitempty"`
}

// BackupRetentionResult summarizes post-backup retention pruning outcomes.
type BackupRetentionResult struct {
	Kept      int      `json:"kept"`
	Deleted   []string `json:"deleted,omitempty"`
	Failed    []string `json:"failed,omitempty"`
	ListError string   `json:"list_error,omitempty"`
	Errors    []string `json:"errors,omitempty"`
}

// HasFailures reports whether retention pruning encountered a listing or
// deletion error.
func (r BackupRetentionResult) HasFailures() bool {
	return strings.TrimSpace(r.ListError) != "" || len(r.Failed) > 0 || len(r.Errors) > 0
}

const backupConsistencyRestartTimeout = 60 * time.Second

// RunBackup orchestrates one app backup into one named S3 repository.
// Gating: the repository must be valid and configured with credentials, and
// the app must be stored and bound to an Agent. When StopForConsistency is not
// requested, the app lifecycle is never touched; every stage failure returns a
// stage-named error and leaves no record, no staging residue, no local partial
// artifact, and no unrecorded S3 objects. After S3 upload (artifact +
// .meta.json sidecar) and record storage succeed, the temporary local workspace
// .tar.zst is removed.
func (runtime *hostCapabilityRuntime) RunBackup(ctx context.Context, appID string, repo BackupS3Repository, note string) (BackupRecord, error) {
	return runtime.RunBackupWithOptions(ctx, appID, repo, note, BackupRunOptions{})
}

// RunBackupWithOptions orchestrates one app backup with optional stop-for-consistency
// (stopping a running app before archiving and always attempting to restart it in
// a defer block regardless of archive/pack/upload/metadata success or failure)
// and stage progress callbacks.
func (runtime *hostCapabilityRuntime) RunBackupWithOptions(ctx context.Context, appID string, repo BackupS3Repository, note string, opts BackupRunOptions) (BackupRecord, error) {
	if runtime == nil || runtime.client == nil || runtime.backups == nil {
		return BackupRecord{}, ErrTypedHandlesUnavailable
	}
	reportStage := func(stage string, progress int, summary string) {
		if opts.OnStage != nil {
			opts.OnStage(stage, progress, summary)
		}
	}
	appID = strings.TrimSpace(appID)
	if !validID(appID) {
		return BackupRecord{}, backupRunFailure(backupRunStageAppInvalid)
	}
	repo = repo.Normalized()
	if !repo.Configured() || !validBackupRepoID(repo.ID) {
		return BackupRecord{}, ErrBackupDestinationUnconfigured
	}
	if !repo.CredentialsConfigured() {
		return BackupRecord{}, ErrBackupS3CredentialsMissing
	}
	note = strings.TrimSpace(note)
	if !validBackupNote(note) {
		return BackupRecord{}, backupRunFailure(backupRunStageNoteInvalid)
	}
	unlock, busy := runtime.lockBackupRun(appID)
	defer unlock()
	if busy {
		return BackupRecord{}, ErrBackupRunBusy
	}
	reportStage("preparing", 10, "正在准备应用备份计划")
	apps, _, err := runtime.LoadApps(ctx)
	if err != nil {
		return BackupRecord{}, err
	}
	app := App{}
	managed := false
	for index := range apps {
		if apps[index].ID == appID {
			app, managed = apps[index], true
			break
		}
	}
	if !managed {
		return BackupRecord{}, ErrBackupRunAppUnknown
	}
	if !validAgentID(app.AgentID) {
		return BackupRecord{}, ErrAgentOffline
	}
	plans, err := selectedBindPlans(app.Compose, opts.HostBinds)
	if err != nil {
		return BackupRecord{}, err
	}
	stoppedForConsistency := false
	if opts.StopForConsistency {
		running, err := runtime.isAppRunningForBackup(ctx, app)
		if err != nil {
			return BackupRecord{}, fmt.Errorf("backup run failed at consistency probe: %w", err)
		}
		if running {
			reportStage("stopping", 15, "正在暂停应用以保证备份一致性")
			if err := runtime.Stop(ctx, app); err != nil {
				return BackupRecord{}, fmt.Errorf("backup run failed at consistency stop: %w", err)
			}
			stoppedForConsistency = true
		}
	}
	defer func() {
		if !stoppedForConsistency {
			return
		}
		reportStage("restarting", 92, "正在恢复启动应用")
		restartCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), backupConsistencyRestartTimeout)
		defer cancel()
		if startErr := runtime.Start(restartCtx, app); startErr != nil && opts.OnRestartError != nil {
			opts.OnRestartError(startErr)
		}
	}()

	created := time.Now().UTC()
	reportStage("archiving", 25, "正在归档应用数据卷")
	for index, plan := range plans {
		if err := ctx.Err(); err != nil {
			runtime.cleanBackupStaging(ctx, app)
			return BackupRecord{}, err
		}
		if len(plans) > 0 {
			pct := 25 + (25*(index+1))/len(plans)
			reportStage("archiving", pct, fmt.Sprintf("正在归档数据卷 %s (%d/%d)", plan.Spec, index+1, len(plans)))
		}
		var archivePath string
		if classifyBindSource(plan.Spec) == bindHost {
			archivePath, err = runtime.volumeOp(ctx, volumeActionBindArchive, app, plan.Spec)
		} else {
			archivePath, err = runtime.VolumeArchive(ctx, app, plan.Spec)
		}
		if err == nil && classifyBindSource(plan.Spec) == bindRelative && archivePath == volumeArchiveDisplayPath(app.ID, bindArchiveID(plan.Spec)) {
			plan.Staged = bindArchiveID(plan.Spec)
			plan.Member = plan.Staged
			plans[index] = plan
		}
		if err != nil {
			runtime.cleanBackupStaging(ctx, app)
			if classifyBindSource(plan.Spec) != bindNamed {
				return BackupRecord{}, fmt.Errorf("backup run failed at managed bind archive: %w", err)
			}
			return BackupRecord{}, fmt.Errorf("backup run failed at volume archive (%s): %w", plan.Spec, err)
		}
		if want := path.Join(app.ID, pluginsdk.DockerVolumeStagingDir, plan.Staged+".tar"); archivePath != want {
			runtime.cleanBackupStaging(ctx, app)
			return BackupRecord{}, fmt.Errorf("backup run failed at volume archive (%s): %w", plan.Spec, ErrTypedHandlesUnavailable)
		}
	}
	if err := ctx.Err(); err != nil {
		runtime.cleanBackupStaging(ctx, app)
		return BackupRecord{}, err
	}
	reportStage("packing", 55, "正在打包备份归档")
	packed, err := runtime.packBackup(ctx, app, plans, created)
	if err != nil {
		runtime.cleanBackupStaging(ctx, app)
		return BackupRecord{}, fmt.Errorf("backup run failed at pack: %w", err)
	}
	if err := ctx.Err(); err != nil {
		runtime.cleanBackupStaging(ctx, app)
		runtime.discardBackupArtifact(ctx, app, packed.Path)
		return BackupRecord{}, err
	}
	reportStage("uploading", 70, "正在上传快照到 S3 仓库")
	objectKey, err := runtime.uploadBackupArtifact(ctx, app, repo, packed)
	if err != nil {
		runtime.cleanBackupStaging(ctx, app)
		runtime.discardBackupArtifact(ctx, app, packed.Path)
		return BackupRecord{}, fmt.Errorf("backup run failed at upload: %w", err)
	}
	record := BackupRecord{
		ID:             packed.Name,
		AppID:          app.ID,
		OriginAgentID:  app.AgentID,
		RepositoryID:   repo.ID,
		ObjectKey:      objectKey,
		Created:        packed.Created,
		SizeBytes:      packed.Size,
		SHA256:         packed.SHA256,
		Note:           note,
		ComposePreview: sanitizeBoundedComposePreview(app.Compose, MaxBackupComposePreviewBytes),
	}
	reportStage("metadata", 82, "正在写入快照元数据")
	if err := runtime.putBackupSidecar(ctx, app.AgentID, repo, record); err != nil {
		runtime.cleanBackupStaging(ctx, app)
		runtime.discardBackupArtifact(ctx, app, packed.Path)
		if delErr := runtime.deleteBackupObject(ctx, app.AgentID, repo, objectKey, true); delErr != nil {
			return BackupRecord{}, fmt.Errorf("backup run failed at metadata upload: %v (uploaded artifact could not be removed: %v)", err, delErr)
		}
		return BackupRecord{}, fmt.Errorf("backup run failed at metadata upload: %w", err)
	}
	reportStage("recording", 88, "正在保存备份记录")
	if err := runtime.appendBackupRecord(ctx, record); err != nil {
		runtime.discardBackupArtifact(ctx, app, packed.Path)
		return BackupRecord{}, runtime.compensateFailedRecord(ctx, app, repo, record, err)
	}
	// Remove temporary workspace .tar.zst now that S3 and control-plane state hold the backup.
	runtime.discardBackupArtifact(ctx, app, packed.Path)
	return record, nil
}

func (runtime *hostCapabilityRuntime) isAppRunningForBackup(ctx context.Context, app App) (bool, error) {
	// Persisted lifecycle state may be stale after an external start or stop.
	obs, err := runtime.ObserveAppRuntime(ctx, app)
	if err != nil {
		return false, err
	}
	if len(obs.Services) == 0 {
		return false, ErrTypedHandlesUnavailable
	}
	running := false
	for _, svc := range obs.Services {
		switch svc.State {
		case RuntimeStateRunning, RuntimeStateStarting, RuntimeStateUnhealthy, RuntimeStateRestarting:
			running = true
		case RuntimeStateExited, RuntimeStateCreated, RuntimeStateDead, RuntimeStateMissing:
		default:
			return false, ErrTypedHandlesUnavailable
		}
	}
	return running, nil
}

// SelectExpiredBackups selects stored snapshots for appID that exceed policy's
// KeepLast or MaxAgeDays bounds while unconditionally preserving at least the
// newest valid snapshot.
func SelectExpiredBackups(records []BackupRecord, appID string, policy BackupRetentionPolicy, now time.Time) []BackupRecord {
	targetID := strings.TrimSpace(appID)
	if targetID == "" || (policy.KeepLast <= 0 && policy.MaxAgeDays <= 0) {
		return nil
	}
	matching := make([]BackupRecord, 0, len(records))
	for _, rec := range records {
		if rec.AppID == targetID {
			matching = append(matching, rec)
		}
	}
	if len(matching) <= 1 {
		return nil
	}
	sort.Slice(matching, func(i, j int) bool {
		ti, erri := time.Parse(time.RFC3339, matching[i].Created)
		tj, errj := time.Parse(time.RFC3339, matching[j].Created)
		if erri == nil && errj == nil && !ti.Equal(tj) {
			return ti.After(tj)
		}
		if matching[i].Created != matching[j].Created {
			return matching[i].Created > matching[j].Created
		}
		return matching[i].ID > matching[j].ID
	})
	if now.IsZero() {
		now = time.Now().UTC()
	}
	maxAge := time.Duration(policy.MaxAgeDays) * 24 * time.Hour
	var expired []BackupRecord
	// Index 0 is always preserved so at least the latest valid snapshot remains.
	for i := 1; i < len(matching); i++ {
		rec := matching[i]
		tooMany := policy.KeepLast > 0 && i >= policy.KeepLast
		tooOld := false
		if policy.MaxAgeDays > 0 {
			if createdAt, err := time.Parse(time.RFC3339, rec.Created); err == nil && now.Sub(createdAt) > maxAge {
				tooOld = true
			}
		}
		if tooMany || tooOld {
			expired = append(expired, rec)
		}
	}
	return expired
}

// PruneBackups deletes expired snapshots for appID (S3 artifact + .meta.json
// sidecar + local record) according to policy while keeping at least the newest
// valid snapshot. Listing and deletion errors are recorded in the returned
// BackupRetentionResult and surfaced via the returned error so callers can
// persist activity details and emit alerts without invalidating the preceding
// backup snapshot.
func PruneBackups(ctx context.Context, runtime BackupRuntime, settings BackupSettings, appID, execAgentID string, policy BackupRetentionPolicy, now time.Time) (BackupRetentionResult, error) {
	result := BackupRetentionResult{}
	if runtime == nil || (policy.KeepLast <= 0 && policy.MaxAgeDays <= 0) {
		return result, nil
	}
	records, err := runtime.ListBackups(ctx)
	if err != nil {
		cleanErr := sanitizeBoundedText(err.Error(), MaxActivityTextRunes)
		result.ListError = cleanErr
		result.Errors = append(result.Errors, cleanErr)
		return result, fmt.Errorf("backup retention list failed: %w", err)
	}
	totalForApp := 0
	for _, rec := range records {
		if rec.AppID == strings.TrimSpace(appID) {
			totalForApp++
		}
	}
	expired := SelectExpiredBackups(records, appID, policy, now)
	result.Kept = totalForApp - len(expired)
	var deleteErrs []error
	for _, rec := range expired {
		agent := strings.TrimSpace(execAgentID)
		if agent == "" {
			agent = rec.OriginAgentID
		}
		if err := runtime.DeleteBackup(ctx, rec.ID, rec.AppID, agent, false, settings); err != nil {
			result.Failed = append(result.Failed, rec.ID)
			result.Errors = append(result.Errors, sanitizeBoundedText(rec.ID+": "+err.Error(), MaxActivityTextRunes))
			result.Kept++
			deleteErrs = append(deleteErrs, fmt.Errorf("%s: %w", rec.ID, err))
			continue
		}
		result.Deleted = append(result.Deleted, rec.ID)
	}
	if len(deleteErrs) > 0 {
		return result, fmt.Errorf("backup retention prune failed for %d snapshot(s): %w", len(deleteErrs), errors.Join(deleteErrs...))
	}
	return result, nil
}

// backupRunLocks serializes backup runs per app: two concurrent runs of one
// app would interleave their staging trees inside the same workspace.
var backupRunLocks sync.Map // app ID -> *sync.Mutex

// lockBackupRun fails fast when another backup of the same app is already
// running; busy then reports that fast failure and unlock is a no-op.
func (runtime *hostCapabilityRuntime) lockBackupRun(appID string) (unlock func(), busy bool) {
	value, _ := backupRunLocks.LoadOrStore(appID, &sync.Mutex{})
	mutex := value.(*sync.Mutex)
	if !mutex.TryLock() {
		return func() {}, true
	}
	return mutex.Unlock, false
}

// ErrBackupRunBusy reports a backup rejected because another backup of the
// same app is already running.
var ErrBackupRunBusy = errors.New("backup run failed: another backup of this app is already running")

// compensateFailedRecord removes both uploaded S3 objects (artifact and
// .meta.json sidecar) of a run whose record could not be stored, surfacing any
// cleanup failure alongside the store error.
func (runtime *hostCapabilityRuntime) compensateFailedRecord(ctx context.Context, app App, repo BackupS3Repository, record BackupRecord, cause error) error {
	if err := runtime.deleteBackupObject(ctx, app.AgentID, repo, record.ObjectKey, true); err != nil {
		return fmt.Errorf("backup run failed: %s: %v (destination object could not be removed: %v)", backupRunStageRecordStore, cause, err)
	}
	return fmt.Errorf("backup run failed: %s: %w", backupRunStageRecordStore, cause)
}

func (runtime *hostCapabilityRuntime) packBackup(ctx context.Context, app App, plans []backupVolumePlan, created time.Time) (packedBackupArtifact, error) {
	volumes := make([]backupVolumePlan, len(plans))
	copy(volumes, plans)
	payload := map[string]any{
		"action": backupPackActionPack, "agent_id": app.AgentID, "app_id": app.ID,
		"workdir": app.WorkDir, "compose": app.Compose, "created": created.Format(time.RFC3339),
		"volumes": volumes,
	}
	var result struct {
		Accepted bool   `json:"accepted"`
		Path     string `json:"path"`
		Name     string `json:"name"`
		Size     int64  `json:"size"`
		SHA256   string `json:"sha256"`
		Created  string `json:"created"`
	}
	if err := runtime.pluginCall(ctx, app.AgentID, pluginCallBackupPackName, payload, &result); err != nil {
		return packedBackupArtifact{}, err
	}
	if !result.Accepted || !boundedText(result.Name, 160) || !boundedText(result.Path, 512) ||
		result.Size <= 0 || !sha256Hex(result.SHA256) || !boundedText(result.Created, 64) {
		return packedBackupArtifact{}, ErrTypedHandlesUnavailable
	}
	return packedBackupArtifact{
		Name: result.Name, Path: result.Path, Size: result.Size,
		SHA256: result.SHA256, Created: result.Created,
	}, nil
}

func (runtime *hostCapabilityRuntime) uploadBackupArtifact(ctx context.Context, app App, repo BackupS3Repository, packed packedBackupArtifact) (string, error) {
	payload := map[string]any{
		"action": backupS3ActionUpload, "agent_id": app.AgentID, "app_id": app.ID,
		"workdir": app.WorkDir, "endpoint": repo.Endpoint, "region": repo.Region,
		"bucket": repo.Bucket, "prefix": repo.Prefix, "credentials_secret": repo.CredentialsSecret,
		"object": packed.Name, "path": packed.Path,
	}
	var result struct {
		Accepted bool   `json:"accepted"`
		Object   string `json:"object"`
		Size     int64  `json:"size"`
		SHA256   string `json:"sha256"`
	}
	if err := runtime.pluginCall(ctx, app.AgentID, pluginCallBackupS3Name, payload, &result); err != nil {
		return "", err
	}
	if !result.Accepted || !safeBackupObjectKey(result.Object) {
		return "", ErrTypedHandlesUnavailable
	}
	if result.Size != packed.Size || result.SHA256 != packed.SHA256 {
		return "", backupRunFailure(backupRunStageObjectMismatch)
	}
	return result.Object, nil
}

func (runtime *hostCapabilityRuntime) putBackupSidecar(ctx context.Context, agentID string, repo BackupS3Repository, record BackupRecord) error {
	meta := BackupSidecarMeta{
		Version:        backupSidecarVersion,
		ID:             record.ID,
		AppID:          record.AppID,
		OriginAgentID:  record.OriginAgentID,
		Created:        record.Created,
		SizeBytes:      record.SizeBytes,
		SHA256:         record.SHA256,
		Note:           record.Note,
		ObjectKey:      record.ObjectKey,
		ComposePreview: sanitizeBoundedComposePreview(record.ComposePreview, MaxBackupComposePreviewBytes),
	}
	payload := map[string]any{
		"action":             backupS3ActionPutMeta,
		"agent_id":           agentID,
		"endpoint":           repo.Endpoint,
		"region":             repo.Region,
		"bucket":             repo.Bucket,
		"prefix":             repo.Prefix,
		"credentials_secret": repo.CredentialsSecret,
		"object_key":         backupSidecarObjectKey(record.ObjectKey),
		"meta":               meta,
	}
	var result struct {
		Accepted bool `json:"accepted"`
	}
	if err := runtime.pluginCall(ctx, agentID, pluginCallBackupS3Name, payload, &result); err != nil {
		return err
	}
	if !result.Accepted {
		return ErrTypedHandlesUnavailable
	}
	return nil
}

func (runtime *hostCapabilityRuntime) deleteBackupObject(ctx context.Context, agentID string, repo BackupS3Repository, objectKey string, deleteMeta bool) error {
	objectKey = strings.TrimSpace(objectKey)
	if !safeBackupObjectKey(objectKey) {
		return backupRunFailure(backupRunStageObjectReference)
	}
	payload := map[string]any{
		"action":             backupS3ActionDelete,
		"agent_id":           agentID,
		"endpoint":           repo.Endpoint,
		"region":             repo.Region,
		"bucket":             repo.Bucket,
		"prefix":             repo.Prefix,
		"credentials_secret": repo.CredentialsSecret,
		"object_key":         objectKey,
		"delete_meta":        deleteMeta,
	}
	var result struct {
		Accepted bool `json:"accepted"`
	}
	cleanupCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), backupS3ControlTimeout)
	defer cancel()
	if err := runtime.pluginCall(cleanupCtx, agentID, pluginCallBackupS3Name, payload, &result); err != nil {
		return err
	}
	if !result.Accepted {
		return ErrTypedHandlesUnavailable
	}
	return nil
}

func (runtime *hostCapabilityRuntime) appendBackupRecord(ctx context.Context, record BackupRecord) error {
	return runtime.backups.Append(ctx, record)
}

// cleanBackupStaging asks the Agent face to remove the staging tree of a
// failed run. Best-effort: cleanup failures never mask the run failure.
func (runtime *hostCapabilityRuntime) cleanBackupStaging(ctx context.Context, app App) {
	if runtime == nil || runtime.client == nil || !validAgentID(app.AgentID) {
		return
	}
	cleanupCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), backupRunCleanupTimeout)
	defer cancel()
	_ = runtime.pluginCall(cleanupCtx, app.AgentID, pluginCallBackupPackName, map[string]any{
		"action": backupPackActionClean, "agent_id": app.AgentID, "app_id": app.ID, "workdir": app.WorkDir,
	}, nil)
}

// discardBackupArtifact asks the Agent face to remove one temporary workspace
// artifact after S3 upload or on run failure. Best-effort.
func (runtime *hostCapabilityRuntime) discardBackupArtifact(ctx context.Context, app App, artifactPath string) {
	if runtime == nil || runtime.client == nil || !validAgentID(app.AgentID) || strings.TrimSpace(artifactPath) == "" {
		return
	}
	cleanupCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), backupRunCleanupTimeout)
	defer cancel()
	_ = runtime.pluginCall(cleanupCtx, app.AgentID, pluginCallBackupPackName, map[string]any{
		"action": backupPackActionDiscard, "agent_id": app.AgentID, "app_id": app.ID,
		"workdir": app.WorkDir, "path": artifactPath,
	}, nil)
}

// ListBackups returns every stored backup record, newest first.
func (runtime *hostCapabilityRuntime) ListBackups(ctx context.Context) ([]BackupRecord, error) {
	if runtime == nil || runtime.client == nil || runtime.backups == nil {
		return nil, ErrTypedHandlesUnavailable
	}
	return runtime.backups.List(ctx)
}

// GetBackup returns one stored backup record by id.
func (runtime *hostCapabilityRuntime) GetBackup(ctx context.Context, recordID string) (BackupRecord, bool, error) {
	if runtime == nil || runtime.client == nil || runtime.backups == nil {
		return BackupRecord{}, false, ErrTypedHandlesUnavailable
	}
	return runtime.backups.Get(ctx, recordID)
}
