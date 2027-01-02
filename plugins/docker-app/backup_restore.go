package dockerapp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"
)

// Backup restore and delete orchestration (S3-only). The heavy restore work
// runs on the target Agent execution face through the "backup-restore" plugin
// call: the Agent downloads the artifact from S3 through its scoped-secret
// backed client, verifies its checksum and packed manifest app_id, rebuilds
// the workspace and compose document, restores named volumes, and cleans up
// the temporary downloaded .tar.zst on completion. The control plane gates
// (record exists, repository exists, target agent online & Docker-ready,
// overwrite confirm when an existing app shares the same ID), dispatches the
// restore, and applies/starts/records the restored app (including deleted apps
// and zero-app target nodes). Delete removes both the remote S3 artifact and
// its .meta.json sidecar first and the local record second; when localOnly is
// explicitly requested (e.g. deleted or unreachable repository), only the local
// record is removed after confirmation.

// Control-plane restore/delete failure stages. Closed strings; wrapped with
// the failing sub-call error where one exists.
const (
	backupRestoreStageRecord    = "backup record is invalid"
	backupRestoreStageRetrieve  = "artifact could not be retrieved"
	backupRestoreStageChecksum  = "artifact does not match its record"
	backupRestoreStageCorrupt   = "artifact is corrupt"
	backupRestoreStageWorkspace = "workspace could not be rebuilt"
	backupRestoreStageVolume    = "volume could not be restored"
	backupRestoreStageApply     = "app could not be applied"
	backupRestoreStageStart     = "app could not be started"
	backupRestoreStageAdopt     = "app could not be recorded as managed"

	backupDeleteStageDestination = "destination object could not be removed"
	backupDeleteStageRecord      = "backup record could not be removed"
)

// ErrTargetAppAlreadyExists rejects a renamed restore/migration when the
// requested target app ID is already managed by the control plane.
var ErrTargetAppAlreadyExists = errors.New("target app id already exists")

// pluginCallBackupRestoreName is the Agent execution-face restore entry.
const pluginCallBackupRestoreName = "backup-restore"

const backupRestoreActionRestore = "restore"

// Agent execution-face restore failure stages. Closed strings; local paths and
// OS errors never reach them.
const (
	backupRestoreFaceStageInvalid   = "restore request is invalid"
	backupRestoreFaceStageRetrieve  = "artifact could not be retrieved"
	backupRestoreFaceStageChecksum  = "artifact does not match its record"
	backupRestoreFaceStageCorrupt   = "artifact is corrupt"
	backupRestoreFaceStageWorkspace = "workspace could not be rebuilt"
	backupRestoreFaceStageVolume    = "volume could not be restored"
)

func backupRestoreFailure(stage string, args ...any) error {
	if len(args) == 0 {
		return fmt.Errorf("backup restore failed: %s", stage)
	}
	return fmt.Errorf("backup restore failed: %s (%s)", stage, fmt.Sprint(args...))
}

func backupRestoreFaceFailure(stage string, args ...any) error {
	if len(args) == 0 {
		return fmt.Errorf("backup-restore failed: %s", stage)
	}
	return fmt.Errorf("backup-restore failed: %s (%s)", stage, fmt.Sprint(args...))
}

func backupDeleteFailure(stage string, args ...any) error {
	if len(args) == 0 {
		return fmt.Errorf("backup delete failed: %s", stage)
	}
	return fmt.Errorf("backup delete failed: %s (%s)", stage, fmt.Sprint(args...))
}

// backupRestoreCallRequest is the wire shape of the agent-face restore call.
// The S3 fields carry reference strings only; credentials material never
// crosses the call boundary.
type backupRestoreCallRequest struct {
	Action      string `json:"action"`
	AgentID     string `json:"agent_id"`
	AppID       string `json:"app_id"`
	TargetAppID string `json:"target_app_id,omitempty"`
	WorkDir     string `json:"workdir,omitempty"`
	Source      string `json:"source,omitempty"`
	Path        string `json:"path"`

	Endpoint          string `json:"endpoint,omitempty"`
	Region            string `json:"region,omitempty"`
	Bucket            string `json:"bucket,omitempty"`
	Prefix            string `json:"prefix,omitempty"`
	CredentialsSecret string `json:"credentials_secret,omitempty"`
	Object            string `json:"object,omitempty"`
	ObjectKey         string `json:"object_key,omitempty"`
	SHA256            string `json:"sha256,omitempty"`
	SizeBytes         int64  `json:"size,omitempty"`
}

func (request backupRestoreCallRequest) effectiveTargetAppID() (string, error) {
	if !validID(request.AppID) {
		return "", backupRestoreFaceFailure(backupRestoreFaceStageInvalid)
	}
	target := strings.TrimSpace(request.TargetAppID)
	if target == "" {
		return request.AppID, nil
	}
	if !validID(target) {
		return "", backupRestoreFaceFailure(backupRestoreFaceStageInvalid)
	}
	return target, nil
}

// callBackupRestore is the Agent execution-face restore entry. Only S3 restore
// is supported; legacy node-backup sources and probe actions are rejected.
func (controller *Controller) callBackupRestore(ctx context.Context, payload []byte) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	var request backupRestoreCallRequest
	if err := json.Unmarshal(payload, &request); err != nil {
		return nil, backupRestoreFaceFailure(backupRestoreFaceStageInvalid)
	}
	if _, err := request.effectiveTargetAppID(); err != nil || !sha256Hex(strings.TrimSpace(request.SHA256)) || request.SizeBytes <= 0 {
		return nil, backupRestoreFaceFailure(backupRestoreFaceStageInvalid)
	}
	if source := strings.TrimSpace(request.Source); source != "" && source != "s3" {
		return nil, backupRestoreFaceFailure(backupRestoreFaceStageInvalid)
	}
	switch strings.TrimSpace(request.Action) {
	case backupRestoreActionRestore:
		return controller.backupRestoreRun(ctx, request)
	default:
		return nil, fmt.Errorf("backup-restore action %q is unknown", strings.TrimSpace(request.Action))
	}
}

// backupRestoreArtifactPath validates the workspace-relative artifact
// reference and resolves it under the destination app workspace.
func (controller *Controller) backupRestoreArtifactPath(request backupRestoreCallRequest) (root, workdir, artifactPath string, err error) {
	targetAppID, err := request.effectiveTargetAppID()
	if err != nil {
		return "", "", "", err
	}
	rel, ok := safeBackupEntryName(strings.TrimSpace(request.Path))
	if !ok || path.Base(rel) == rel || path.Dir(rel) != backupArtifactDir || !strings.HasSuffix(rel, backupArtifactSuffix) {
		return "", "", "", backupRestoreFaceFailure(backupRestoreFaceStageInvalid)
	}
	root = controller.callWorkDirRoot(request.WorkDir)
	workdir, workErr := AppWorkDir(root, targetAppID)
	if workErr != nil {
		return "", "", "", backupRestoreFaceFailure(backupRestoreFaceStageWorkspace)
	}
	return root, workdir, filepath.Join(workdir, filepath.FromSlash(rel)), nil
}

func (controller *Controller) backupRestoreRun(ctx context.Context, request backupRestoreCallRequest) ([]byte, error) {
	targetAppID, err := request.effectiveTargetAppID()
	if err != nil {
		return nil, err
	}
	root, workdir, artifactPath, err := controller.backupRestoreArtifactPath(request)
	if err != nil {
		return nil, err
	}
	workdirExisted := false
	if _, statErr := os.Lstat(workdir); statErr == nil {
		workdirExisted = true
	}
	if retrieveErr := controller.backupRestoreRetrieve(ctx, request, targetAppID); retrieveErr != nil {
		controller.backupRestoreCleanResidue(root, targetAppID, artifactPath, workdir, workdirExisted)
		return nil, retrieveErr
	}
	digest, size, hashErr := hashFileContents(artifactPath)
	if hashErr != nil || size != request.SizeBytes || digest != strings.ToLower(strings.TrimSpace(request.SHA256)) {
		controller.backupRestoreCleanResidue(root, targetAppID, artifactPath, workdir, workdirExisted)
		return nil, backupRestoreFaceFailure(backupRestoreFaceStageChecksum)
	}
	compose, rebuildErr := controller.rebuildFromBackupArtifact(ctx, root, request, targetAppID, artifactPath)
	if rebuildErr != nil {
		controller.backupRestoreCleanResidue(root, targetAppID, artifactPath, workdir, workdirExisted)
		return nil, rebuildErr
	}
	// Remove temporary downloaded .tar.zst and staging residue once restore succeeds.
	_ = os.Remove(artifactPath)
	_ = os.RemoveAll(filepath.Join(workdir, backupStagingDir))
	return json.Marshal(map[string]any{
		"accepted": true, "compose": compose, "sha256": digest, "size": size,
	})
}

// backupRestoreRetrieve downloads the artifact from S3 through the scoped-secret
// backed client (which verifies the checksum itself).
func (controller *Controller) backupRestoreRetrieve(ctx context.Context, request backupRestoreCallRequest, targetAppID string) error {
	inner, err := json.Marshal(backupS3CallRequest{
		Action:            backupS3ActionDownload,
		AgentID:           request.AgentID,
		AppID:             targetAppID,
		WorkDir:           request.WorkDir,
		Endpoint:          request.Endpoint,
		Region:            request.Region,
		Bucket:            request.Bucket,
		Prefix:            request.Prefix,
		CredentialsSecret: request.CredentialsSecret,
		Object:            request.Object,
		ObjectKey:         request.ObjectKey,
		Path:              request.Path,
		SHA256:            strings.TrimSpace(request.SHA256),
	})
	if err != nil {
		return backupRestoreFaceFailure(backupRestoreFaceStageInvalid)
	}
	if _, err := controller.callBackupS3(ctx, inner); err != nil {
		return fmt.Errorf("backup-restore failed: %s: %w", backupRestoreFaceStageRetrieve, err)
	}
	return nil
}

// rebuildFromBackupArtifact verifies the packed artifact, rebuilds the
// workspace and compose document under targetAppID, and restores every named
// volume from the artifact members through the local execution face.
func (controller *Controller) rebuildFromBackupArtifact(ctx context.Context, root string, request backupRestoreCallRequest, targetAppID, artifactPath string) (string, error) {
	reader, err := OpenBackupArtifact(artifactPath)
	if err != nil {
		return "", backupRestoreFaceFailure(backupRestoreFaceStageCorrupt)
	}
	if reader.Manifest().AppID != request.AppID {
		return "", backupRestoreFaceFailure(backupRestoreFaceStageCorrupt, "artifact app id does not match the record")
	}
	compose, err := reader.ReadCompose()
	if err != nil {
		return "", backupRestoreFaceFailure(backupRestoreFaceStageCorrupt)
	}
	compose, err = restoreManagedBinds(reader, root, targetAppID, compose)
	if err != nil {
		return "", backupRestoreFaceFailure(backupRestoreFaceStageVolume)
	}
	workspace, err := PrepareAppWorkspace(root, targetAppID, compose)
	if err != nil {
		return "", backupRestoreFaceFailure(backupRestoreFaceStageWorkspace)
	}
	if err := reader.ExtractWorkspace(workspace.Dir); err != nil {
		return "", backupRestoreFaceFailure(backupRestoreFaceStageWorkspace)
	}
	plans, err := planBackupVolumes(compose)
	if err != nil {
		return "", backupRestoreFaceFailure(backupRestoreFaceStageWorkspace)
	}
	for _, plan := range plans {
		if classifyBindSource(volumeSource(plan.Spec)) != bindNamed {
			continue
		}
		if err := stageBackupVolumeMember(reader, root, targetAppID, plan); err != nil {
			return "", err
		}
		if _, err := controller.runVolumeOp(ctx, volumeActionRestore, volumeCallRequest{
			Action: volumeActionRestore, AgentID: request.AgentID, AppID: targetAppID,
			WorkDir: root, Volume: plan.Spec,
		}); err != nil {
			return "", fmt.Errorf("backup-restore failed: %s (%s): %w", backupRestoreFaceStageVolume, plan.Spec, err)
		}
	}
	return compose, nil
}

// backupRestoreCleanResidue removes restore residue of a failed agent-face
// run: staged volume archives, downloaded artifact copy, and a rebuilt
// workspace that did not exist before this restore.
func (controller *Controller) backupRestoreCleanResidue(root, appID, artifactPath, workdir string, workdirExisted bool) {
	_ = os.RemoveAll(filepath.Join(workdir, backupStagingDir))
	_ = os.RemoveAll(filepath.Dir(volumeStagedArchivePath(root, appID, "restore")))
	if !workdirExisted {
		_ = os.RemoveAll(workdir)
		return
	}
	_ = os.Remove(artifactPath)
}

// BackupRestoreOptions configures optional stage progress callbacks and an
// optional destination TargetAppID for one backup restore execution.
type BackupRestoreOptions struct {
	TargetAppID string
	OnStage     func(stage string, progress int, summary string)
}

type backupRestoreOptionsRuntime interface {
	RestoreBackupWithOptions(ctx context.Context, recordID, targetAgentID, confirm, generation string, settings BackupSettings, opts BackupRestoreOptions) (App, error)
}

// RestoreBackup restores one stored backup record onto targetAgentID.
// Gating: the runtime must be bound, the record and its S3 repository must
// exist, the target agent must be online and Docker-ready (including zero-app
// nodes), and overwriting an existing managed app with the same id requires
// confirm == appID. Deleted apps (absent from apps) are created and adopted
// without requiring overwrite confirmation.
func (runtime *hostCapabilityRuntime) RestoreBackup(ctx context.Context, recordID, targetAgentID, confirm, generation string, settings BackupSettings) (App, error) {
	return runtime.RestoreBackupWithOptions(ctx, recordID, targetAgentID, confirm, generation, settings, BackupRestoreOptions{})
}

// RestoreBackupWithOptions restores one stored backup record onto targetAgentID
// while reporting stage transitions via opts.OnStage.
func (runtime *hostCapabilityRuntime) RestoreBackupWithOptions(ctx context.Context, recordID, targetAgentID, confirm, generation string, settings BackupSettings, opts BackupRestoreOptions) (App, error) {
	if runtime == nil || runtime.client == nil || runtime.backups == nil {
		return App{}, ErrTypedHandlesUnavailable
	}
	reportStage := func(stage string, progress int, summary string) {
		if opts.OnStage != nil {
			opts.OnStage(stage, progress, summary)
		}
	}
	reportStage("validating", 10, "正在校验快照与目标节点")
	recordID = strings.TrimSpace(recordID)
	if !boundedText(recordID, 160) {
		return App{}, backupRestoreFailure(backupRestoreStageRecord)
	}
	targetAgentID = strings.TrimSpace(targetAgentID)
	if !validAgentID(targetAgentID) {
		return App{}, ErrAgentOffline
	}
	record, found, err := runtime.backups.Get(ctx, recordID)
	if err != nil {
		return App{}, err
	}
	if !found {
		return App{}, ErrBackupRecordUnknown
	}
	repo, ok := settings.RepositoryByID(record.RepositoryID)
	if !ok {
		return App{}, ErrBackupRepositoryNotFound
	}
	repo = repo.Normalized()
	if !repo.Configured() {
		return App{}, ErrBackupS3Unconfigured
	}
	if !repo.CredentialsConfigured() {
		return App{}, ErrBackupS3CredentialsMissing
	}
	targetAppID := strings.TrimSpace(opts.TargetAppID)
	if targetAppID == "" {
		targetAppID = record.AppID
	} else if !validID(targetAppID) {
		return App{}, backupRestoreFailure(backupRestoreStageRecord, "target app id is invalid")
	}
	renameTarget := targetAppID != record.AppID
	apps, _, err := runtime.LoadApps(ctx)
	if err != nil {
		return App{}, err
	}
	existing := App{}
	sourceExisting := App{}
	overwrite := false
	fallbackGen := ""
	for index := range apps {
		if fallbackGen == "" && strings.TrimSpace(apps[index].Generation) != "" {
			fallbackGen = apps[index].Generation
		}
		if apps[index].ID == record.AppID {
			sourceExisting = cloneApp(apps[index])
		}
		if apps[index].ID == targetAppID {
			existing, overwrite = cloneApp(apps[index]), true
		}
	}
	if renameTarget && overwrite {
		return App{}, fmt.Errorf("%w: %s", ErrTargetAppAlreadyExists, targetAppID)
	}
	// Overwriting an existing managed app of the same name requires the app id
	// as the confirm token. Checked before any agent probe, download, or write
	// so an unconfirmed restore has zero side effects.
	if !renameTarget && overwrite && strings.TrimSpace(confirm) != existing.ID {
		return App{}, ErrDeleteUnconfirmed
	}
	// Verify target agent is online and Docker-ready (supports zero-app nodes).
	report, err := runtime.Report(ctx, targetAgentID)
	if err != nil {
		return App{}, err
	}
	if !report.Online {
		return App{}, ErrAgentOffline
	}
	if !ProjectEngine(ObservationFromReport(report)).Ready {
		return App{}, ErrEngineNotReady
	}
	effectiveGen := strings.TrimSpace(generation)
	if overwrite && strings.TrimSpace(existing.Generation) != "" {
		effectiveGen = existing.Generation
	} else if renameTarget && strings.TrimSpace(sourceExisting.Generation) != "" && effectiveGen == "" {
		effectiveGen = sourceExisting.Generation
	}
	if effectiveGen == "" {
		effectiveGen = fallbackGen
	}
	if effectiveGen == "" {
		return App{}, backupRestoreFailure(backupRestoreStageAdopt, "lifecycle generation is unavailable")
	}
	reportStage("restoring", 35, "正在从 S3 下载快照并重建工作区与数据卷")
	result, err := runtime.dispatchAgentBackupRestore(ctx, record, repo, targetAgentID, targetAppID, existing)
	if err != nil {
		return App{}, err
	}
	reportStage("adopting", 75, "正在应用配置并启动恢复的应用")
	return runtime.adoptRestoredApp(ctx, apps, record, targetAppID, existing, sourceExisting, overwrite, targetAgentID, effectiveGen, result.Compose)
}

// adoptRestoredApp applies, starts, and records the restored app. It runs
// only after the target Agent face reported a verified restore.
func (runtime *hostCapabilityRuntime) adoptRestoredApp(ctx context.Context, apps []App, record BackupRecord, targetAppID string, existing, sourceExisting App, overwrite bool, targetAgentID, generation, compose string) (App, error) {
	restored := App{ID: targetAppID, Generation: generation, Compose: compose}
	if overwrite {
		// Preserve the managed app's generation, environment, bound secrets,
		// and update policies; replace the compose document.
		restored = existing
		restored.Compose = compose
		if existing.AgentID != targetAgentID {
			restored.WorkDir = ""
		}
		if strings.TrimSpace(restored.Generation) == "" {
			restored.Generation = generation
		}
	} else if targetAppID != record.AppID && sourceExisting.ID != "" {
		// Preserve environment and update policies from the source app when
		// restoring under a renamed target app ID.
		restored.Env = sourceExisting.Env
		restored.AutoUpdate = cloneBool(sourceExisting.AutoUpdate)
		restored.ImageLocks = cloneStringMap(sourceExisting.ImageLocks)
		restored.IgnoredUpdates = cloneStringSlicesMap(sourceExisting.IgnoredUpdates)
		restored.SecretRefs = append([]string(nil), sourceExisting.SecretRefs...)
	}
	if err := restored.bindCompose(); err != nil {
		return App{}, backupRestoreFailure(backupRestoreStageWorkspace, err)
	}
	restored.AgentID = targetAgentID
	if err := runtime.ApplyApp(ctx, restored); err != nil {
		return App{}, fmt.Errorf("backup restore failed: %s: %w", backupRestoreStageApply, err)
	}
	if err := runtime.Start(ctx, restored); err != nil {
		return App{}, fmt.Errorf("backup restore failed: %s: %w", backupRestoreStageStart, err)
	}
	latestApps := apps
	if loaded, found, loadErr := runtime.LoadApps(ctx); loadErr == nil && found {
		latestApps = loaded
	}
	next, err := UpsertManaged(latestApps, restored)
	if err != nil {
		return App{}, backupRestoreFailure(backupRestoreStageAdopt, err)
	}
	if err := runtime.StoreApps(ctx, next); err != nil {
		return App{}, backupRestoreFailure(backupRestoreStageAdopt, err)
	}
	return restored, nil
}

// agentBackupRestoreResult is the verified agent-face restore answer the
// control plane builds the adoption from.
type agentBackupRestoreResult struct {
	Accepted bool   `json:"accepted"`
	Compose  string `json:"compose"`
	SHA256   string `json:"sha256"`
	Size     int64  `json:"size"`
}

// dispatchAgentBackupRestore runs the S3 restore pipeline on the target Agent
// execution face and checks the reported artifact against the record.
func (runtime *hostCapabilityRuntime) dispatchAgentBackupRestore(ctx context.Context, record BackupRecord, repo BackupS3Repository, targetAgentID, targetAppID string, existing App) (agentBackupRestoreResult, error) {
	if !safeBackupObjectKey(record.ObjectKey) {
		return agentBackupRestoreResult{}, backupRestoreFailure(backupRunStageObjectReference)
	}
	workdir := ""
	if targetAppID == record.AppID && existing.AgentID == targetAgentID {
		workdir = existing.WorkDir
	}
	payload := map[string]any{
		"action":             backupRestoreActionRestore,
		"agent_id":           targetAgentID,
		"app_id":             record.AppID,
		"workdir":            workdir,
		"source":             "s3",
		"path":               backupArtifactDir + "/" + record.ID,
		"endpoint":           repo.Endpoint,
		"region":             repo.Region,
		"bucket":             repo.Bucket,
		"prefix":             repo.Prefix,
		"credentials_secret": repo.CredentialsSecret,
		"object":             record.ID,
		"object_key":         record.ObjectKey,
		"sha256":             record.SHA256,
		"size":               record.SizeBytes,
	}
	if targetAppID != "" && targetAppID != record.AppID {
		payload["target_app_id"] = targetAppID
	}
	var result agentBackupRestoreResult
	if err := runtime.pluginCall(ctx, targetAgentID, pluginCallBackupRestoreName, payload, &result); err != nil {
		return agentBackupRestoreResult{}, fmt.Errorf("backup restore failed: %s: %w", backupRestoreStageRetrieve, err)
	}
	if !result.Accepted || !boundedCompose(result.Compose, MaxConfigBytes) ||
		result.SHA256 != record.SHA256 || result.Size != record.SizeBytes {
		return agentBackupRestoreResult{}, backupRestoreFailure(backupRestoreStageChecksum)
	}
	return result, nil
}

// stageBackupVolumeMember streams one artifact volume member onto the SDK
// staging path the volume-restore proxy operation reads, re-verifying the
// member checksum while copying and committing atomically.
func stageBackupVolumeMember(reader *BackupArtifactReader, root, appID string, plan backupVolumePlan) error {
	staged := volumeStagedArchivePath(root, appID, plan.Staged)
	if err := os.MkdirAll(filepath.Dir(staged), 0o755); err != nil {
		return backupRestoreFailure(backupRestoreStageVolume, err)
	}
	temporary, err := os.CreateTemp(filepath.Dir(staged), ".restore-stage-*")
	if err != nil {
		return backupRestoreFailure(backupRestoreStageVolume, err)
	}
	tempName := temporary.Name()
	committed := false
	defer func() {
		if !committed {
			_ = os.Remove(tempName)
		}
	}()
	err = reader.withMember(backupVolumeMember(plan.Member), func(content io.Reader) error {
		_, err := io.Copy(temporary, content)
		return err
	})
	if closeErr := temporary.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		if errors.Is(err, ErrBackupArtifactCorrupt) {
			return fmt.Errorf("backup restore failed: %s: %w", backupRestoreStageCorrupt, err)
		}
		return backupRestoreFailure(backupRestoreStageVolume, err)
	}
	if err := os.Rename(tempName, staged); err != nil {
		return backupRestoreFailure(backupRestoreStageVolume, err)
	}
	committed = true
	return nil
}

// DeleteBackup removes one stored backup record and (unless localOnly is true)
// its remote S3 artifact and .meta.json sidecar via the selected online agent
// (falling back to record.OriginAgentID). Deletion enforces confirm == appID.
func (runtime *hostCapabilityRuntime) DeleteBackup(ctx context.Context, recordID, confirm, agentID string, localOnly bool, settings BackupSettings) error {
	if runtime == nil || runtime.client == nil || runtime.backups == nil {
		return ErrTypedHandlesUnavailable
	}
	recordID = strings.TrimSpace(recordID)
	if !boundedText(recordID, 160) {
		return backupDeleteFailure(backupRestoreStageRecord)
	}
	record, found, err := runtime.backups.Get(ctx, recordID)
	if err != nil {
		return err
	}
	if !found {
		return ErrBackupRecordUnknown
	}
	if strings.TrimSpace(confirm) != record.AppID {
		return ErrDeleteUnconfirmed
	}
	if !localOnly {
		repo, ok := settings.RepositoryByID(record.RepositoryID)
		if !ok {
			return ErrBackupRepositoryNotFound
		}
		repo = repo.Normalized()
		if !repo.Configured() {
			return ErrBackupS3Unconfigured
		}
		if !repo.CredentialsConfigured() {
			return ErrBackupS3CredentialsMissing
		}
		execAgent := strings.TrimSpace(agentID)
		if execAgent == "" {
			execAgent = record.OriginAgentID
		}
		if !validAgentID(execAgent) {
			return ErrAgentOffline
		}
		if err := runtime.deleteBackupObject(ctx, execAgent, repo, record.ObjectKey, true); err != nil {
			return fmt.Errorf("backup delete failed: %s: %w", backupDeleteStageDestination, err)
		}
	}
	if err := runtime.backups.Remove(ctx, recordID); err != nil {
		return backupDeleteFailure(backupDeleteStageRecord, err.Error()+"; the destination object is already removed and the delete can be retried")
	}
	return nil
}
