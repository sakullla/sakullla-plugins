package dockerapp

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
)

const (
	migrateStagePreflight     = "preflight"
	migrateStageBackup        = "backup"
	migrateStageRestore       = "restore"
	migrateStageSwitchIngress = "switch_ingress"
	migrateStageStopSource    = "stop_source"
)

type migrateAppRequest struct {
	TargetAgentID      string `json:"target_agent_id"`
	TargetAppID        string `json:"target_app_id,omitempty"`
	RepositoryID       string `json:"repository_id,omitempty"`
	StopForConsistency bool   `json:"stop_for_consistency,omitempty"`
	SwitchIngress      bool   `json:"switch_ingress,omitempty"`
	StopSource         bool   `json:"stop_source,omitempty"`
	Note               string `json:"note,omitempty"`
}

// MigrationPreviewView summarizes migration scope, target readiness, port
// conflicts, and HTTP ingress rules before starting a cross-node migration.
type MigrationPreviewView struct {
	SourceAppID        string             `json:"source_app_id"`
	SourceAgentID      string             `json:"source_agent_id"`
	TargetAppID        string             `json:"target_app_id"`
	TargetAgentID      string             `json:"target_agent_id"`
	SameAppID          bool               `json:"same_app_id"`
	RepositoryID       string             `json:"repository_id,omitempty"`
	RepositoryName     string             `json:"repository_name,omitempty"`
	RepositoryReady    bool               `json:"repository_ready"`
	TargetAgentOnline  bool               `json:"target_agent_online"`
	TargetAgentReady   bool               `json:"target_agent_ready"`
	CanMigrate         bool               `json:"can_migrate"`
	BlockingReasons    []string           `json:"blocking_reasons,omitempty"`
	Warnings           []string           `json:"warnings,omitempty"`
	HasEnv             bool               `json:"has_env"`
	BackupScope        *backupScopeView   `json:"backup_scope,omitempty"`
	PortConflicts      []portConflictView `json:"port_conflicts,omitempty"`
	HTTPRules          []appHTTPRuleView  `json:"http_rules,omitempty"`
	HTTPRulesError     string             `json:"http_rules_error,omitempty"`
	IngressSwitchReady bool               `json:"ingress_switch_ready"`
}

func (controller *Controller) serveAppMigratePreview(writer http.ResponseWriter, request *http.Request, sourceApp App) {
	body, err := decodeStrictJSON[migrateAppRequest](request)
	if err != nil {
		writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: "迁移预检请求格式无效"})
		return
	}
	preview := controller.buildMigrationPreview(request.Context(), sourceApp, body)
	writeAppJSON(writer, http.StatusOK, appAPIResponse{MigrationPreview: &preview})
}

func (controller *Controller) buildMigrationPreview(ctx context.Context, sourceApp App, req migrateAppRequest) MigrationPreviewView {
	targetAgentID := strings.TrimSpace(req.TargetAgentID)
	targetAppID := strings.TrimSpace(req.TargetAppID)
	if targetAppID == "" {
		targetAppID = sourceApp.ID
	}
	sameAppID := targetAppID == sourceApp.ID

	preview := MigrationPreviewView{
		SourceAppID:        sourceApp.ID,
		SourceAgentID:      sourceApp.AgentID,
		TargetAppID:        targetAppID,
		TargetAgentID:      targetAgentID,
		SameAppID:          sameAppID,
		HasEnv:             strings.TrimSpace(sourceApp.Env) != "",
		BackupScope:        projectBackupScope(sourceApp.Compose),
		IngressSwitchReady: controller.uiHTTPRule != nil && controller.uiHTTPRuleList != nil && controller.uiHTTPRuleDelete != nil,
	}

	if !validAgentID(targetAgentID) {
		preview.BlockingReasons = append(preview.BlockingReasons, "请选择有效的目标节点")
	} else if targetAgentID == sourceApp.AgentID {
		preview.BlockingReasons = append(preview.BlockingReasons, "目标节点不能与当前源节点相同")
	} else {
		report, err := controller.observeAgent(ctx, targetAgentID)
		if err != nil {
			preview.BlockingReasons = append(preview.BlockingReasons, "无法检测目标节点状态，请确认节点在线后重试")
		} else {
			preview.TargetAgentOnline = report.Online
			preview.TargetAgentReady = report.Online && ProjectEngine(ObservationFromReport(report)).Ready
			if !preview.TargetAgentOnline {
				preview.BlockingReasons = append(preview.BlockingReasons, "目标节点当前离线，无法执行迁移")
			} else if !preview.TargetAgentReady {
				preview.BlockingReasons = append(preview.BlockingReasons, "目标节点 Docker 引擎未就绪，请先安装或启动 Docker")
			}
		}
	}

	if !validID(targetAppID) {
		preview.BlockingReasons = append(preview.BlockingReasons, "目标应用 ID 格式无效（仅允许小写字母、数字和连字符）")
	} else if !sameAppID {
		if _, exists := controller.appByID(targetAppID); exists {
			preview.BlockingReasons = append(preview.BlockingReasons, fmt.Sprintf("目标应用 ID %q 已存在，请更换其他名称", targetAppID))
		}
	}

	if controller.isAppBusy(sourceApp.ID) {
		preview.BlockingReasons = append(preview.BlockingReasons, "源应用正在执行其他任务，请等待完成后再迁移")
	} else if !sameAppID && validID(targetAppID) && controller.isAppBusy(targetAppID) {
		preview.BlockingReasons = append(preview.BlockingReasons, fmt.Sprintf("目标应用 %q 正在执行其他任务，请稍后重试", targetAppID))
	}

	if controller.uiBackup == nil {
		preview.BlockingReasons = append(preview.BlockingReasons, "备份执行面不可用，请确认宿主连接后重试")
	} else {
		settings := controller.BackupSettingsSnapshot()
		repo, repoErr := settings.ResolveRepository(req.RepositoryID)
		if repoErr != nil {
			preview.BlockingReasons = append(preview.BlockingReasons, "请先在备份设置中配置可用的 S3 中转仓库")
		} else {
			repo = repo.Normalized()
			preview.RepositoryID = repo.ID
			preview.RepositoryName = repo.Name
			if !repo.Configured() || !repo.CredentialsConfigured() {
				preview.BlockingReasons = append(preview.BlockingReasons, "所选 S3 仓库配置不完整或缺少访问凭据")
			} else {
				preview.RepositoryReady = true
			}
		}
	}

	if preview.BackupScope != nil {
		if preview.BackupScope.Error != "" {
			preview.BlockingReasons = append(preview.BlockingReasons, preview.BackupScope.Error)
		}
		if len(preview.BackupScope.SkippedHostBinds) > 0 {
			preview.Warnings = append(preview.Warnings, fmt.Sprintf("检测到 %d 处宿主机绝对路径挂载，迁移快照将跳过这些路径，迁移后请在目标节点人工同步", len(preview.BackupScope.SkippedHostBinds)))
		}
	}

	if validAgentID(targetAgentID) && targetAgentID != sourceApp.AgentID {
		conflicts := controller.detectPortConflicts(ctx, targetAgentID, "", sourceApp.Compose, sourceApp.Env)
		if len(conflicts) > 0 {
			preview.PortConflicts = conflicts
			preview.Warnings = append(preview.Warnings, fmt.Sprintf("目标节点检测到 %d 个宿主机端口可能冲突，请确认目标端口可用", len(conflicts)))
		}
	}

	listed, listErr := controller.listHostHTTPRules(ctx, sourceApp.AgentID)
	if listErr != nil {
		preview.HTTPRulesError = publicAppActionError(listErr, "http-rule-list")
		preview.Warnings = append(preview.Warnings, "无法读取源节点关联 HTTP 入口，自动切换入口可能失败")
	} else {
		ports, _ := ListPublishedPorts(sourceApp, nil)
		filtered := FilterHTTPRulesForApp(listed, sourceApp, ports)
		preview.HTTPRules = projectHTTPRuleViews(filtered)
		if len(preview.HTTPRules) > 0 && !preview.IngressSwitchReady {
			preview.Warnings = append(preview.Warnings, "当前宿主未授予完整的 HTTP 入口读写权限，无法自动切换入口")
		}
	}

	if sameAppID {
		preview.Warnings = append(preview.Warnings, "同名迁移完成后控制面托管归属将切换至目标节点；源节点旧容器与数据绝不会被删除，将保留在未纳管容器中作为安全回退")
	} else {
		preview.Warnings = append(preview.Warnings, fmt.Sprintf("改名迁移将在目标节点创建新应用 %q；源节点应用 %q 及其数据绝不会被删除", targetAppID, sourceApp.ID))
	}

	preview.CanMigrate = len(preview.BlockingReasons) == 0
	return preview
}

func projectHTTPRuleViews(rules []HostHTTPRule) []appHTTPRuleView {
	if len(rules) == 0 {
		return nil
	}
	views := make([]appHTTPRuleView, 0, len(rules))
	for _, rule := range rules {
		views = append(views, appHTTPRuleView{
			Ref:     rule.Ref,
			Domain:  rule.Domain,
			Backend: rule.Backend,
			Port:    rule.Port,
			Enabled: rule.Enabled,
		})
	}
	return views
}

func (controller *Controller) serveAppMigrate(writer http.ResponseWriter, request *http.Request, sourceApp App) {
	if controller.uiBackup == nil || controller.asyncJobs == nil {
		writeAppJSON(writer, http.StatusServiceUnavailable, appAPIResponse{Error: "备份或异步任务执行面不可用"})
		return
	}
	body, err := decodeStrictJSON[migrateAppRequest](request)
	if err != nil {
		writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: "迁移请求格式无效"})
		return
	}
	targetAgentID := strings.TrimSpace(body.TargetAgentID)
	if !validAgentID(targetAgentID) {
		writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: "请选择有效的目标节点"})
		return
	}
	if targetAgentID == sourceApp.AgentID {
		writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: "目标节点不能与当前源节点相同"})
		return
	}
	targetAppID := strings.TrimSpace(body.TargetAppID)
	if targetAppID == "" {
		targetAppID = sourceApp.ID
	}
	if !validID(targetAppID) {
		writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: "目标应用 ID 格式无效"})
		return
	}
	if targetAppID != sourceApp.ID {
		if _, exists := controller.appByID(targetAppID); exists {
			writeAppJSON(writer, http.StatusConflict, appAPIResponse{Error: fmt.Sprintf("目标应用 ID %q 已存在，请更换其他名称", targetAppID)})
			return
		}
	}
	body.TargetAgentID = targetAgentID
	body.TargetAppID = targetAppID
	body.Note = strings.TrimSpace(body.Note)
	if !validBackupNote(body.Note) {
		writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: "迁移备注过长或包含非法字符"})
		return
	}
	if _, err := planBackupVolumes(sourceApp.Compose); err != nil {
		writeAppJSON(writer, backupErrorStatus(err), appAPIResponse{Error: publicAppActionError(err, "backup-run")})
		return
	}

	settings := controller.BackupSettingsSnapshot()
	repo, err := settings.ResolveRepository(body.RepositoryID)
	if err != nil {
		writeAppJSON(writer, backupErrorStatus(err), appAPIResponse{Error: publicAppActionError(err, "backup-run")})
		return
	}
	repo = repo.Normalized()
	if !repo.Configured() {
		writeAppJSON(writer, backupErrorStatus(ErrBackupS3Unconfigured), appAPIResponse{Error: publicAppActionError(ErrBackupS3Unconfigured, "backup-run")})
		return
	}
	if !repo.CredentialsConfigured() {
		writeAppJSON(writer, backupErrorStatus(ErrBackupS3CredentialsMissing), appAPIResponse{Error: publicAppActionError(ErrBackupS3CredentialsMissing, "backup-run")})
		return
	}

	if err := controller.requireReadyAgent(request.Context(), targetAgentID); err != nil {
		writeAppJSON(writer, appStatus(err), appAPIResponse{Error: publicAppActionError(err, "backup-restore")})
		return
	}
	if controller.isAppBusy(sourceApp.ID) || (targetAppID != sourceApp.ID && controller.isAppBusy(targetAppID)) {
		writeAppJSON(writer, http.StatusConflict, appAPIResponse{Error: "源应用或目标应用已有操作正在执行，请等待完成。"})
		return
	}

	actor := strings.TrimSpace(request.Header.Get(appActorHeader))
	opKey := request.Header.Get(appOperationHeader)
	task, err := controller.submitAppMigrateTask(sourceApp, body, repo, actor, opKey)
	if err != nil {
		status := backupErrorStatus(err)
		if errors.Is(err, ErrAppOperationInProgress) {
			status = http.StatusConflict
		}
		writeAppJSON(writer, status, appAPIResponse{Error: publicAppActionError(err, "backup-restore")})
		return
	}
	writeAppJSON(writer, http.StatusAccepted, appAPIResponse{
		Accepted: true,
		Task:     &task,
	})
}

func (controller *Controller) submitAppMigrateTask(sourceApp App, req migrateAppRequest, repo BackupS3Repository, actor, opKey string) (ActivityRecord, error) {
	if controller == nil || controller.asyncJobs == nil || controller.uiBackup == nil {
		return ActivityRecord{}, ErrTypedHandlesUnavailable
	}
	targetAgentID := req.TargetAgentID
	targetAppID := req.TargetAppID
	if targetAppID == "" {
		targetAppID = sourceApp.ID
	}
	generation := controller.lifecycleGeneration()
	settings := controller.BackupSettingsSnapshot()
	lockIDs := []string{sourceApp.ID, targetAppID}

	summary := fmt.Sprintf("迁移应用 %s (%s -> %s)", sourceApp.ID, sourceApp.AgentID, targetAgentID)
	if targetAppID != sourceApp.ID {
		summary = fmt.Sprintf("迁移应用 %s -> %s (%s -> %s)", sourceApp.ID, targetAppID, sourceApp.AgentID, targetAgentID)
	}

	return controller.asyncJobs.Submit(asyncTaskSpec{
		Kind:       TaskKindAppMigrate,
		Source:     ActivitySourceManual,
		AppID:      sourceApp.ID,
		AgentID:    targetAgentID,
		Summary:    summary,
		LockAppIDs: lockIDs,
		Cancelable: true,
	}, func(taskCtx context.Context, rep *taskProgressReporter) error {
		return controller.runAppMigrateWorkflow(taskCtx, rep, sourceApp, req, repo, settings, generation, actor, opKey)
	})
}

func (controller *Controller) runAppMigrateWorkflow(
	taskCtx context.Context,
	rep *taskProgressReporter,
	sourceApp App,
	req migrateAppRequest,
	repo BackupS3Repository,
	settings BackupSettings,
	generation, actor, opKey string,
) error {
	runCtx := withHostOperationKey(taskCtx, opKey)
	syncCtx := context.WithoutCancel(taskCtx)
	targetAgentID := req.TargetAgentID
	targetAppID := req.TargetAppID
	if targetAppID == "" {
		targetAppID = sourceApp.ID
	}
	renameTarget := targetAppID != sourceApp.ID

	stageItems := []ActivityItem{
		{AppID: migrateStagePreflight, AgentID: targetAgentID, Status: ActivityStatusRunning, Summary: "正在执行迁移前预检"},
		{AppID: migrateStageBackup, AgentID: sourceApp.AgentID, Status: ActivityStatusQueued, Summary: "等待创建源节点迁移快照"},
		{AppID: migrateStageRestore, AgentID: targetAgentID, Status: ActivityStatusQueued, Summary: "等待在目标节点恢复并启动"},
		{AppID: migrateStageSwitchIngress, AgentID: targetAgentID, Status: ActivityStatusQueued, Summary: "等待切换关联 HTTP 入口"},
		{AppID: migrateStageStopSource, AgentID: sourceApp.AgentID, Status: ActivityStatusQueued, Summary: "等待按需停止源节点旧应用"},
	}
	setStage := func(idx int, status, summary, errMsg string) {
		stageItems[idx].Status = status
		if summary != "" {
			stageItems[idx].Summary = summary
		}
		stageItems[idx].Error = errMsg
		rep.SetItems(stageItems)
	}
	failMigration := func(idx int, errMsg string) error {
		setStage(idx, ActivityStatusFailed, "", errMsg)
		controller.NotifyMigrationResult(syncCtx, sourceApp.ID, sourceApp.AgentID, targetAgentID, targetAppID, false, errMsg)
		return errors.New(errMsg)
	}

	// Stage 1: preflight
	rep.Update(migrateStagePreflight, 10, "正在校验目标节点、仓库与源入口配置")
	rep.SetItems(stageItems)

	latestSource, exists := controller.appByID(sourceApp.ID)
	if !exists || latestSource.AgentID != sourceApp.AgentID {
		return failMigration(0, "源应用状态已变化，请刷新后重试迁移")
	}
	sourceApp = latestSource
	if renameTarget {
		if _, dup := controller.appByID(targetAppID); dup {
			return failMigration(0, fmt.Sprintf("目标应用 ID %q 已存在，迁移已中止", targetAppID))
		}
	}
	if err := controller.requireReadyAgent(runCtx, targetAgentID); err != nil {
		return failMigration(0, publicAppActionError(err, "backup-restore"))
	}

	var sourceRules []HostHTTPRule
	if req.SwitchIngress {
		listed, listErr := controller.listHostHTTPRules(runCtx, sourceApp.AgentID)
		if listErr != nil {
			return failMigration(0, "预检读取源节点 HTTP 入口失败，请确认宿主规则服务可用后重试")
		}
		ports, _ := ListPublishedPorts(sourceApp, nil)
		sourceRules = FilterHTTPRulesForApp(listed, sourceApp, ports)
		if len(sourceRules) > 0 && (controller.uiHTTPRule == nil || controller.uiHTTPRuleList == nil || controller.uiHTTPRuleDelete == nil) {
			return failMigration(0, "宿主未授予完整 HTTP 入口管理权限，无法自动切换入口")
		}
	}

	var sourceMeta *AppMeta
	if controller.appMetaStore != nil {
		if meta, ok, err := controller.appMetaStore.Get(runCtx, sourceApp.ID); err == nil && ok {
			copied := meta
			sourceMeta = &copied
		}
	}
	setStage(0, ActivityStatusSucceeded, "预检通过", "")

	// Stage 2: backup
	setStage(1, ActivityStatusRunning, "正在创建源节点快照并上传至 S3", "")
	rep.Update(migrateStageBackup, 20, "正在创建源节点迁移快照")
	backupNote := strings.TrimSpace(req.Note)
	if backupNote == "" {
		backupNote = fmt.Sprintf("migrate %s -> %s", sourceApp.AgentID, targetAgentID)
		if !validBackupNote(backupNote) {
			backupNote = "migrate"
		}
	}
	var (
		record     BackupRecord
		backupErr  error
		restartErr error
	)
	if optRuntime, ok := controller.uiBackup.(backupRunOptionsRuntime); ok {
		record, backupErr = optRuntime.RunBackupWithOptions(runCtx, sourceApp.ID, repo, backupNote, BackupRunOptions{
			StopForConsistency: req.StopForConsistency,
			OnStage: func(_ string, pct int, msg string) {
				mapped := 20 + (pct * 25 / 100)
				if mapped > 45 {
					mapped = 45
				}
				rep.Update(migrateStageBackup, mapped, msg)
			},
			OnRestartError: func(err error) {
				restartErr = err
			},
		})
	} else {
		record, backupErr = controller.uiBackup.RunBackup(runCtx, sourceApp.ID, repo, backupNote)
	}
	if backupErr != nil {
		errMsg := "创建源节点迁移快照失败：" + publicAppActionError(backupErr, "backup-run")
		if restartErr != nil {
			errMsg += "（源应用恢复启动也失败，请检查源节点状态）"
		}
		return failMigration(1, errMsg)
	}
	repoNames := map[string]string{repo.ID: repo.Name}
	recView := projectBackupRecordView(record, true, repoNames)
	rep.SetBackupRecord(&recView)
	backupSummary := fmt.Sprintf("快照 %s 已上传至 %s", record.ID, repo.Name)
	if restartErr != nil {
		backupSummary += "（注意：一致性暂停后重启源应用失败）"
	}
	setStage(1, ActivityStatusSucceeded, backupSummary, "")

	// Stage 3: restore on target node
	setStage(2, ActivityStatusRunning, fmt.Sprintf("正在目标节点 %s 恢复并启动 %s", targetAgentID, targetAppID), "")
	rep.Update(migrateStageRestore, 50, fmt.Sprintf("正在目标节点 %s 恢复工作区、数据卷并启动应用", targetAgentID))

	confirmToken := ""
	if !renameTarget {
		confirmToken = sourceApp.ID
	}
	var (
		restored   App
		restoreErr error
	)
	if optRuntime, ok := controller.uiBackup.(backupRestoreOptionsRuntime); ok {
		restored, restoreErr = optRuntime.RestoreBackupWithOptions(runCtx, record.ID, targetAgentID, confirmToken, generation, settings, BackupRestoreOptions{
			TargetAppID: targetAppID,
			OnStage: func(_ string, pct int, msg string) {
				mapped := 50 + (pct * 25 / 100)
				if mapped > 75 {
					mapped = 75
				}
				rep.Update(migrateStageRestore, mapped, msg)
			},
		})
	} else {
		restored, restoreErr = controller.uiBackup.RestoreBackup(runCtx, record.ID, targetAgentID, confirmToken, generation, settings)
		if restoreErr == nil && renameTarget && restored.ID != targetAppID {
			restored.ID = targetAppID
		}
	}
	if restoreErr != nil {
		// Failure safety: source app and HTTP ingress are completely untouched.
		errMsg := fmt.Sprintf("目标节点恢复失败（源应用与 HTTP 入口未受影响）：%s", publicAppActionError(restoreErr, "backup-restore"))
		setStage(3, ActivityStatusSkipped, "目标恢复失败，未切换 HTTP 入口", "")
		setStage(4, ActivityStatusSkipped, "目标恢复失败，已保留源应用运行", "")
		return failMigration(2, errMsg)
	}

	// Ensure control-plane state reflects the restored target app cleanly.
	if renameTarget && strings.TrimSpace(restored.Env) == "" && strings.TrimSpace(sourceApp.Env) != "" {
		restored.Env = sourceApp.Env
	}
	controller.syncRestoredAppInMemory(syncCtx, restored)
	if renameTarget && sourceMeta != nil && controller.appMetaStore != nil {
		clonedMeta := *sourceMeta
		clonedMeta.AppID = restored.ID
		_, _ = controller.appMetaStore.Set(syncCtx, clonedMeta)
	}
	controller.recordAppRevisionBestEffort(syncCtx, restored, actor, RevisionSourceMigrate, fmt.Sprintf("跨节点迁移自 %s (%s)", sourceApp.ID, sourceApp.AgentID))
	setStage(2, ActivityStatusSucceeded, fmt.Sprintf("目标应用 %s 已在节点 %s 启动", restored.ID, targetAgentID), "")

	// Stage 4: switch_ingress (ALWAYS create target rule FIRST, then delete source rule)
	var ingressErrors []string
	if !req.SwitchIngress {
		setStage(3, ActivityStatusSkipped, "未启用自动切换 HTTP 入口", "")
	} else if len(sourceRules) == 0 {
		setStage(3, ActivityStatusSkipped, "源应用无关联 HTTP 入口需要切换", "")
	} else {
		setStage(3, ActivityStatusRunning, fmt.Sprintf("正在切换 %d 条 HTTP 入口（先建目标后删源）", len(sourceRules)), "")
		rep.Update(migrateStageSwitchIngress, 82, "正在切换关联 HTTP 入口至目标节点")
		switchedCount := 0
		for _, rule := range sourceRules {
			port := rule.Port
			if port == 0 {
				if parsed, ok := parseBackendPort(rule.Backend); ok {
					port = parsed
				}
			}
			if port == 0 || strings.TrimSpace(rule.Domain) == "" {
				ingressErrors = append(ingressErrors, fmt.Sprintf("入口 %s 缺少域名或端口信息，请手动切换", rule.Ref))
				continue
			}
			// Step 4a: Create rule on target node FIRST.
			if _, createErr := CreateHTTPRuleFromPublishedPort(runCtx, controller.uiHTTPRule, controller.uiHTTPRuleList, restored, nil, rule.Domain, port, controller.uiAuditor); createErr != nil {
				// Never delete the source rule if target creation failed.
				ingressErrors = append(ingressErrors, fmt.Sprintf("在目标节点创建入口 %s 失败（源入口已保留，可稍后重试）：%s", rule.Domain, publicAppActionError(createErr, "http-rule")))
				continue
			}
			// Step 4b: Delete old rule on source node ONLY AFTER target rule succeeded.
			if strings.TrimSpace(rule.Ref) != "" {
				if _, delErr := DeleteHTTPRule(runCtx, controller.uiHTTPRuleDelete, controller.uiHTTPRuleList, sourceApp, nil, rule.Ref, controller.uiAuditor); delErr != nil {
					ingressErrors = append(ingressErrors, fmt.Sprintf("目标入口 %s 已创建，但清理源节点旧入口失败（请手动删除旧入口）：%s", rule.Domain, publicAppActionError(delErr, "http-rule-delete")))
					continue
				}
			}
			switchedCount++
		}
		controller.publishHTTPBackendOffers(syncCtx)
		if len(ingressErrors) > 0 {
			setStage(3, ActivityStatusFailed, fmt.Sprintf("已切换 %d/%d 条入口，其余需要手动重试（目标应用已保留运行）", switchedCount, len(sourceRules)), strings.Join(ingressErrors, "；"))
		} else {
			setStage(3, ActivityStatusSucceeded, fmt.Sprintf("已切换 %d 条 HTTP 入口至目标节点 %s", switchedCount, targetAgentID), "")
		}
	}

	// Stage 5: stop_source (optional; NEVER delete source app or data)
	var stopSourceErr error
	switch {
	case !req.StopSource:
		setStage(4, ActivityStatusSkipped, "按选项保留源节点旧应用运行（未删除源数据）", "")
	case len(ingressErrors) > 0:
		setStage(4, ActivityStatusSkipped, "因 HTTP 入口切换未完全成功，已跳过停止源节点应用以防服务中断", "")
	default:
		setStage(4, ActivityStatusRunning, fmt.Sprintf("正在停止源节点 %s 的旧应用（保留数据）", sourceApp.AgentID), "")
		rep.Update(migrateStageStopSource, 94, "正在停止源节点旧应用（绝不删除源数据）")
		if err := StopManaged(runCtx, sourceApp, controller.uiStop, controller.uiAuditor); err != nil {
			stopSourceErr = err
			setStage(4, ActivityStatusFailed, "目标应用已就绪，但停止源节点旧应用失败，请手动停止", publicAppActionError(err, "stop"))
		} else {
			if renameTarget {
				_ = controller.setAppRunning(syncCtx, sourceApp.ID, false)
			}
			setStage(4, ActivityStatusSucceeded, fmt.Sprintf("已停止源节点 %s 的旧应用（源数据完整保留）", sourceApp.AgentID), "")
		}
	}

	// Populate target app view on task result regardless of post-restore partial warnings.
	listedTarget, _ := controller.listHostHTTPRules(syncCtx, targetAgentID)
	probe := controller.observeSingleAppRuntime(syncCtx, restored, false)
	view := controller.appViewForWithRuntime(syncCtx, restored, listedTarget, false, false, probe)
	controller.decorateBackupPanel(syncCtx, restored, &view)
	controller.decorateSingleAppMeta(syncCtx, &view)
	rep.SetApp(&view)

	if len(ingressErrors) > 0 {
		errMsg := "目标应用已在目标节点启动且未回滚，但 HTTP 入口切换部分失败：" + strings.Join(ingressErrors, "；")
		controller.NotifyMigrationResult(syncCtx, sourceApp.ID, sourceApp.AgentID, targetAgentID, restored.ID, false, errMsg)
		return errors.New(errMsg)
	}
	if stopSourceErr != nil {
		errMsg := "目标应用已启动，但停止源节点旧应用失败：" + publicAppActionError(stopSourceErr, "stop")
		controller.NotifyMigrationResult(syncCtx, sourceApp.ID, sourceApp.AgentID, targetAgentID, restored.ID, false, errMsg)
		return errors.New(errMsg)
	}

	controller.NotifyMigrationResult(syncCtx, sourceApp.ID, sourceApp.AgentID, targetAgentID, restored.ID, true, "")
	rep.Update("completed", 100, fmt.Sprintf("应用 %s 已迁移至节点 %s（目标应用：%s）", sourceApp.ID, targetAgentID, restored.ID))
	return nil
}
