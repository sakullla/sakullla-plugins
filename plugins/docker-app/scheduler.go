package dockerapp

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const (
	defaultSchedulerInterval     = 60 * time.Second
	defaultSchedulerInitialDelay = 15 * time.Second
	schedulerTickTimeout         = 4 * time.Minute
)

// automationCheckUpdatesRequest is the JSON payload for POST /api/automation/check-updates.
type automationCheckUpdatesRequest struct {
	AgentID            string `json:"agent_id,omitempty"`
	AppID              string `json:"app_id,omitempty"`
	Apply              bool   `json:"apply,omitempty"`
	BackupBeforeUpdate *bool  `json:"backup_before_update,omitempty"`
}

// UpdateCheckItem summarizes the inspection result for one managed app.
type UpdateCheckItem struct {
	AppID           string             `json:"app_id"`
	AgentID         string             `json:"agent_id,omitempty"`
	Status          string             `json:"status"`
	SafeCandidates  []appServiceUpdate `json:"safe_candidates,omitempty"`
	DelayedServices []string           `json:"delayed_services,omitempty"`
	SkippedReasons  []string           `json:"skipped_reasons,omitempty"`
	Applied         bool               `json:"applied,omitempty"`
	TaskID          string             `json:"task_id,omitempty"`
	Error           string             `json:"error,omitempty"`
}

// UpdateCheckReport is returned by POST /api/automation/check-updates.
type UpdateCheckReport struct {
	CheckedAt        string            `json:"checked_at"`
	CheckedApps      int               `json:"checked_apps"`
	UpdatesAvailable int               `json:"updates_available"`
	Applied          int               `json:"applied"`
	Delayed          int               `json:"delayed"`
	Skipped          int               `json:"skipped"`
	Failed           int               `json:"failed"`
	Items            []UpdateCheckItem `json:"items"`
}

func (controller *Controller) schedulerClock() time.Time {
	if controller != nil && controller.schedulerNow != nil {
		return controller.schedulerNow().UTC()
	}
	return time.Now().UTC()
}

func (controller *Controller) startSchedulerLocked(epoch *commitEpoch) {
	if controller.schedulerInterval <= 0 || epoch == nil {
		return
	}
	controller.stopSchedulerLocked()
	schedCtx, cancel := context.WithCancel(context.Background())
	controller.schedulerCancel = cancel
	interval := controller.schedulerInterval
	initialDelay := controller.schedulerInitialDelay
	if initialDelay <= 0 {
		initialDelay = defaultSchedulerInitialDelay
	}
	go controller.runSchedulerLoop(schedCtx, epoch, interval, initialDelay)
}

func (controller *Controller) stopSchedulerLocked() {
	if controller.schedulerCancel != nil {
		controller.schedulerCancel()
		controller.schedulerCancel = nil
	}
}

func (controller *Controller) runSchedulerLoop(ctx context.Context, epoch *commitEpoch, interval, initialDelay time.Duration) {
	initialTimer := time.NewTimer(initialDelay)
	select {
	case <-ctx.Done():
		initialTimer.Stop()
		return
	case <-initialTimer.C:
		if epoch.live.Load() && ctx.Err() == nil {
			tickCtx, cancel := context.WithTimeout(ctx, schedulerTickTimeout)
			controller.RunSchedulerTick(tickCtx)
			cancel()
		}
	}

	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if !epoch.live.Load() || ctx.Err() != nil {
				return
			}
			tickCtx, cancel := context.WithTimeout(ctx, schedulerTickTimeout)
			controller.RunSchedulerTick(tickCtx)
			cancel()
		}
	}
}

// RunSchedulerTick executes one single-flight evaluation pass for container
// anomaly events, due scheduled backups, and due safe auto-updates.
func (controller *Controller) RunSchedulerTick(ctx context.Context) {
	if controller == nil || ctx.Err() != nil {
		return
	}
	if !controller.schedulerRunning.CompareAndSwap(false, true) {
		return
	}
	defer controller.schedulerRunning.Store(false)

	now := controller.schedulerClock()
	controller.monitorRuntimeAnomalies(ctx)

	if controller.scheduleStore == nil {
		return
	}
	state, err := controller.scheduleStore.Load(ctx)
	if err != nil {
		return
	}
	controller.runScheduledBackups(ctx, state, now)
	controller.runScheduledAutoUpdates(ctx, state, now)
}

// emitRuntimeAnomalies feeds live per-service states into the host event emitter
// and multi-channel notification dispatcher for both anomaly and recovery transitions.
func (controller *Controller) emitRuntimeAnomalies(ctx context.Context, app App, probe appRuntimeProbeResult) {
	if controller == nil || !probe.OK {
		return
	}
	emitter := controller.eventEmitter
	if emitter == nil {
		return
	}
	for _, svc := range probe.Observation.Services {
		state := strings.ToLower(strings.TrimSpace(svc.State))
		if strings.EqualFold(strings.TrimSpace(svc.Health), "unhealthy") {
			state = "unhealthy"
		}
		if state == "" {
			continue
		}
		isOOM := svc.ExitCode == 137 || strings.Contains(strings.ToLower(svc.Status), "oom")
		extra := map[string]any{
			"agent_id":   app.AgentID,
			"status":     svc.Status,
			"exit_code":  svc.ExitCode,
			"health":     svc.Health,
			"oom_killed": isOOM,
		}
		transition, _ := emitter.ObserveServiceTransition(ctx, app.ID, svc.Service, state, extra, false)
		switch transition {
		case "anomaly":
			reason := fmt.Sprintf("服务 %s 进入异常状态（%s）", svc.Service, state)
			if isOOM {
				reason = fmt.Sprintf("服务 %s 疑似内存溢出（OOMKilled / Exit %d）", svc.Service, svc.ExitCode)
			} else if svc.ExitCode != 0 {
				reason = fmt.Sprintf("服务 %s 异常退出（Exit %d，状态：%s）", svc.Service, svc.ExitCode, state)
			}
			controller.DispatchNotification(ctx, NotifyMessage{
				Event:    NotifyEventContainerAnomaly,
				Severity: "critical",
				Title:    fmt.Sprintf("容器异常：%s / %s", app.ID, svc.Service),
				Message:  reason,
				AppID:    app.ID,
				AgentID:  app.AgentID,
				Service:  svc.Service,
				Details:  extra,
			})
		case "recovered":
			controller.DispatchNotification(ctx, NotifyMessage{
				Event:    NotifyEventContainerRecovered,
				Severity: "recovery",
				Title:    fmt.Sprintf("容器已恢复：%s / %s", app.ID, svc.Service),
				Message:  fmt.Sprintf("服务 %s 已恢复正常运行（当前状态：%s）。", svc.Service, state),
				AppID:    app.ID,
				AgentID:  app.AgentID,
				Service:  svc.Service,
				Details:  extra,
			})
		}
	}
}

func (controller *Controller) monitorRuntimeAnomalies(ctx context.Context) {
	if controller == nil || controller.eventEmitter == nil {
		return
	}
	apps := controller.Apps()
	if len(apps) == 0 {
		return
	}
	// Track node availability transitions across agents hosting managed apps.
	seenAgents := map[string]struct{}{}
	for _, app := range apps {
		agentID := strings.TrimSpace(app.AgentID)
		if agentID == "" {
			continue
		}
		if _, dup := seenAgents[agentID]; dup {
			continue
		}
		seenAgents[agentID] = struct{}{}
		if controller.uiEngineSource != nil {
			report, err := controller.observeAgent(ctx, agentID)
			available := err == nil && report.Online && report.Installed
			reason := ""
			if err != nil {
				reason = "节点引擎探测失败"
			} else if !report.Online {
				reason = "节点离线"
			} else if !report.Installed {
				reason = "Docker 引擎不可用"
			}
			transition, _ := controller.eventEmitter.ObserveNodeAvailability(ctx, agentID, available, reason)
			if transition == "offline" {
				controller.DispatchNotification(ctx, NotifyMessage{
					Event:    NotifyEventNodeOffline,
					Severity: "critical",
					Title:    fmt.Sprintf("节点异常：%s", agentID),
					Message:  fmt.Sprintf("节点 %s 当前不可用：%s。", agentID, reason),
					AgentID:  agentID,
				})
			} else if transition == "recovered" {
				controller.DispatchNotification(ctx, NotifyMessage{
					Event:    NotifyEventNodeOffline,
					Severity: "recovery",
					Title:    fmt.Sprintf("节点已恢复：%s", agentID),
					Message:  fmt.Sprintf("节点 %s 已恢复在线并就绪。", agentID),
					AgentID:  agentID,
				})
			}
		}
	}
	if controller.uiRuntimeObserver == nil {
		return
	}
	probes := controller.observeAppsRuntime(ctx, apps, false)
	for _, app := range apps {
		controller.emitRuntimeAnomalies(ctx, app, probes[app.ID])
	}
}

// ============================================================================
// Scheduled Backups & Retention
// ============================================================================

func (controller *Controller) runScheduledBackups(ctx context.Context, state ScheduleState, now time.Time) {
	apps := controller.Apps()
	if len(apps) == 0 {
		return
	}
	settings := controller.BackupSettingsSnapshot()
	for _, app := range apps {
		if ctx.Err() != nil {
			return
		}
		policy := state.EffectiveBackupSchedule(app.ID)
		if !policy.Enabled || strings.TrimSpace(policy.Cron) == "" {
			continue
		}
		sched, err := ParseCron(policy.Cron)
		if err != nil {
			continue
		}
		var lastRun time.Time
		if strings.TrimSpace(policy.LastRunAt) != "" {
			if parsed, parseErr := time.Parse(time.RFC3339, policy.LastRunAt); parseErr == nil {
				lastRun = parsed
			}
		}
		if !sched.IsDue(lastRun, now) {
			continue
		}
		if controller.isAppBusy(app.ID) {
			continue
		}
		if controller.uiBackup == nil {
			controller.recordSkippedScheduledBackup(ctx, app, now, "备份服务不可用")
			continue
		}
		repo, repoErr := settings.ResolveRepository(policy.RepositoryID)
		if repoErr != nil || !repo.CredentialsConfigured() {
			reason := "未配置可用的 S3 备份仓库或凭证"
			if repoErr != nil {
				reason = publicAppActionError(repoErr, "backup-run")
			}
			controller.recordSkippedScheduledBackup(ctx, app, now, reason)
			continue
		}
		if readyErr := controller.requireReadyAgent(ctx, app.AgentID); readyErr != nil {
			controller.recordSkippedScheduledBackup(ctx, app, now, publicAppActionError(readyErr, "backup-run"))
			continue
		}
		if err := controller.scheduleStore.RecordBackupRun(ctx, app.ID, now, ActivityStatusRunning, ""); err != nil {
			continue
		}
		_, submitErr := controller.submitBackupRunTask(app, repo, "定时自动备份", ActivitySourceSchedule, policy.StopForConsistency, policy.HostBinds, BackupRetentionPolicy{
			KeepLast:   policy.KeepLast,
			MaxAgeDays: policy.MaxAgeDays,
		})
		if submitErr != nil {
			if errors.Is(submitErr, ErrAppOperationInProgress) {
				continue
			}
			errMsg := sanitizeBoundedText(submitErr.Error(), MaxActivityTextRunes)
			_ = controller.scheduleStore.RecordBackupRun(ctx, app.ID, now, ActivityStatusFailed, errMsg)
			if controller.eventEmitter != nil {
				controller.eventEmitter.EmitScheduledBackupFailure(ctx, app.ID, app.AgentID, repo.ID, errMsg)
			}
			controller.DispatchNotification(ctx, NotifyMessage{
				Event:    NotifyEventBackupFailed,
				Severity: "critical",
				Title:    fmt.Sprintf("定时备份失败：%s", app.ID),
				Message:  fmt.Sprintf("应用 %s 定时备份提交失败：%s", app.ID, errMsg),
				AppID:    app.ID,
				AgentID:  app.AgentID,
			})
		}
	}
}

func (controller *Controller) recordSkippedScheduledBackup(ctx context.Context, app App, now time.Time, reason string) {
	cleanReason := sanitizeBoundedText(reason, MaxActivityTextRunes)
	if controller.scheduleStore != nil {
		_ = controller.scheduleStore.RecordBackupRun(ctx, app.ID, now, ActivityStatusSkipped, cleanReason)
	}
	if controller.asyncJobs != nil {
		controller.asyncJobs.RecordSync(ctx, ActivityRecord{
			Kind:       TaskKindBackupRun,
			Source:     ActivitySourceSchedule,
			Status:     ActivityStatusSkipped,
			Stage:      "skipped",
			AppID:      app.ID,
			AgentID:    app.AgentID,
			Summary:    "跳过定时备份：" + cleanReason,
			Error:      cleanReason,
			StartedAt:  now.UTC().Format(time.RFC3339),
			UpdatedAt:  now.UTC().Format(time.RFC3339),
			FinishedAt: now.UTC().Format(time.RFC3339),
		})
	}
}

// executeBackupWithOptions runs one backup supporting StopForConsistency across
// both *hostCapabilityRuntime and test BackupRuntime implementations.
func (controller *Controller) executeBackupWithOptions(ctx context.Context, app App, repo BackupS3Repository, note string, opts BackupRunOptions) (BackupRecord, error) {
	if controller == nil || controller.uiBackup == nil {
		return BackupRecord{}, ErrTypedHandlesUnavailable
	}
	if opts.StopForConsistency {
		defer func() {
			controller.invalidateRuntimeCache(app.ID)
			controller.InvalidateNodeStatsCache(app.AgentID)
		}()
	}
	if optRuntime, ok := controller.uiBackup.(backupRunOptionsRuntime); ok {
		return optRuntime.RunBackupWithOptions(ctx, app.ID, repo, note, opts)
	}
	if len(opts.HostBinds) > 0 {
		return BackupRecord{}, errHostSelection
	}
	reportStage := func(stage string, progress int, summary string) {
		if opts.OnStage != nil {
			opts.OnStage(stage, progress, summary)
		}
	}
	stoppedForConsistency := false
	if opts.StopForConsistency && controller.appIsRunning(app.ID) && controller.uiStop != nil {
		reportStage("stopping", 15, "正在暂停应用以保证备份一致性")
		if err := StopManaged(ctx, app, controller.uiStop, controller.uiAuditor); err != nil {
			return BackupRecord{}, fmt.Errorf("backup run failed at consistency stop: %w", err)
		}
		stoppedForConsistency = true
		controller.invalidateRuntimeCache(app.ID)
		controller.InvalidateNodeStatsCache(app.AgentID)
	}
	defer func() {
		if !stoppedForConsistency || controller.uiStart == nil {
			return
		}
		reportStage("restarting", 92, "正在恢复启动应用")
		restartCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), backupConsistencyRestartTimeout)
		defer cancel()
		if startErr := StartManaged(restartCtx, app, controller.uiStart, controller.uiAuditor); startErr != nil && opts.OnRestartError != nil {
			opts.OnRestartError(startErr)
		}
	}()
	reportStage("archiving", 35, "正在打包并上传备份快照")
	return controller.uiBackup.RunBackup(ctx, app.ID, repo, note)
}

// submitBackupRunTask enqueues an asynchronous backup task (manual or scheduled)
// enforcing per-app write locking, optional stop-for-consistency, post-backup
// S3 retention pruning, and scheduled failure host event emission.
func (controller *Controller) submitBackupRunTask(app App, repo BackupS3Repository, note, source string, stopForConsistency bool, hostBinds []string, retention BackupRetentionPolicy) (ActivityRecord, error) {
	if controller == nil || controller.asyncJobs == nil || controller.uiBackup == nil {
		return ActivityRecord{}, ErrTypedHandlesUnavailable
	}
	if controller.isAppBusy(app.ID) {
		return ActivityRecord{}, ErrAppOperationInProgress
	}
	summary := "备份应用 " + app.ID
	if source == ActivitySourceSchedule {
		summary = "定时备份应用 " + app.ID
	}
	return controller.asyncJobs.Submit(asyncTaskSpec{
		Kind:       TaskKindBackupRun,
		Source:     source,
		AppID:      app.ID,
		AgentID:    app.AgentID,
		Summary:    summary,
		LockAppID:  app.ID,
		Cancelable: true,
	}, func(taskCtx context.Context, rep *taskProgressReporter) error {
		var restartErr error
		record, err := controller.executeBackupWithOptions(taskCtx, app, repo, note, BackupRunOptions{
			StopForConsistency: stopForConsistency,
			HostBinds:          hostBinds,
			OnStage: func(stage string, progress int, msg string) {
				rep.Update(stage, progress, msg)
			},
			OnRestartError: func(rErr error) {
				restartErr = rErr
			},
		})
		if err != nil {
			errMsg := publicAppActionError(err, "backup-run")
			if source == ActivitySourceSchedule {
				if controller.scheduleStore != nil {
					_ = controller.scheduleStore.RecordBackupRun(context.WithoutCancel(taskCtx), app.ID, controller.schedulerClock(), ActivityStatusFailed, errMsg)
				}
				if controller.eventEmitter != nil {
					controller.eventEmitter.EmitScheduledBackupFailure(context.WithoutCancel(taskCtx), app.ID, app.AgentID, repo.ID, errMsg)
				}
			} else if controller.eventEmitter != nil {
				controller.eventEmitter.EmitBackupFailure(context.WithoutCancel(taskCtx), app.ID, app.AgentID, repo.ID, errMsg)
			}
			backupTitle := fmt.Sprintf("备份失败：%s", app.ID)
			if source == ActivitySourceSchedule {
				backupTitle = fmt.Sprintf("定时备份失败：%s", app.ID)
			}
			controller.DispatchNotification(context.WithoutCancel(taskCtx), NotifyMessage{
				Event:    NotifyEventBackupFailed,
				Severity: "critical",
				Title:    backupTitle,
				Message:  fmt.Sprintf("应用 %s 备份至仓库 %s 失败：%s", app.ID, repo.ID, errMsg),
				AppID:    app.ID,
				AgentID:  app.AgentID,
			})
			return errors.New(errMsg)
		}

		repoNames := map[string]string{repo.ID: repo.Name}
		projected := projectBackupRecordView(record, true, repoNames)
		rep.SetBackupRecord(&projected)

		var (
			pruneResult BackupRetentionResult
			pruneErr    error
			pruneErrMsg string
		)
		if retention.KeepLast > 0 || retention.MaxAgeDays > 0 {
			pruneStartedAt := controller.schedulerClock()
			rep.Update("pruning", 94, "正在按保留策略清理过期快照")
			pruneResult, pruneErr = PruneBackups(context.WithoutCancel(taskCtx), controller.uiBackup, controller.BackupSettingsSnapshot(), app.ID, app.AgentID, retention, controller.schedulerClock())
			if pruneErr != nil || pruneResult.HasFailures() {
				switch {
				case pruneResult.ListError != "":
					pruneErrMsg = sanitizeBoundedText("保留清理列举快照失败："+pruneResult.ListError, MaxActivityTextRunes)
				case len(pruneResult.Failed) > 0:
					pruneErrMsg = sanitizeBoundedText(fmt.Sprintf("保留清理失败（%d 份未能删除：%s）", len(pruneResult.Failed), strings.Join(pruneResult.Failed, ", ")), MaxActivityTextRunes)
				default:
					pruneErrMsg = sanitizeBoundedText("保留清理失败："+pruneErr.Error(), MaxActivityTextRunes)
				}
				pruneSummary := fmt.Sprintf("备份保留清理失败（已清理 %d 份，失败 %d 份）", len(pruneResult.Deleted), len(pruneResult.Failed))
				if pruneResult.ListError != "" {
					pruneSummary = "备份保留清理失败（列举快照异常）"
				}
				controller.recordSyncActivity(context.WithoutCancel(taskCtx), TaskKindBackupPrune, source, ActivityStatusFailed, app.ID, app.AgentID, pruneSummary, pruneErrMsg, pruneStartedAt)
				if controller.eventEmitter != nil {
					controller.eventEmitter.Emit(context.WithoutCancel(taskCtx), HostEvent{
						Action:     EventActionScheduledBackupFailed,
						Result:     HostEventResultFailure,
						TargetKind: "app",
						TargetID:   app.ID,
						Metadata: map[string]any{
							"app_id":        app.ID,
							"agent_id":      app.AgentID,
							"repository_id": repo.ID,
							"stage":         "retention-prune",
							"source":        source,
							"deleted_count": len(pruneResult.Deleted),
							"failed_ids":    pruneResult.Failed,
							"error":         pruneErrMsg,
						},
					})
				}
				rep.Update("pruning", 97, pruneSummary)
			} else if len(pruneResult.Deleted) > 0 {
				rep.Update("pruning", 97, fmt.Sprintf("备份完成，已清理 %d 份过期快照", len(pruneResult.Deleted)))
			}
		}

		finalSummary := fmt.Sprintf("备份快照 %s 已上传", record.ID)
		if restartErr != nil {
			finalSummary = "备份已完成，但应用恢复启动失败，请检查容器状态"
		}
		if pruneErrMsg != "" {
			if len(pruneResult.Deleted) > 0 && len(pruneResult.Failed) > 0 {
				finalSummary += fmt.Sprintf("；已清理 %d 份过期快照，另有 %d 份清理失败", len(pruneResult.Deleted), len(pruneResult.Failed))
			} else if len(pruneResult.Failed) > 0 {
				finalSummary += fmt.Sprintf("；但 %d 份过期快照保留清理失败", len(pruneResult.Failed))
			} else {
				finalSummary += "；但过期快照保留清理失败"
			}
		} else if len(pruneResult.Deleted) > 0 {
			finalSummary += fmt.Sprintf("，已清理 %d 份过期快照", len(pruneResult.Deleted))
		}
		rep.Update("completed", 100, finalSummary)
		if source == ActivitySourceSchedule && controller.scheduleStore != nil {
			_ = controller.scheduleStore.RecordBackupRun(context.WithoutCancel(taskCtx), app.ID, controller.schedulerClock(), ActivityStatusSucceeded, pruneErrMsg)
		}
		return nil
	})
}

// runPreUpdateBackup executes an automatic pre-update snapshot before modifying
// images or Compose definitions. Failure aborts the update immediately.
func (controller *Controller) runPreUpdateBackup(ctx context.Context, app App, repoID string, onStage func(stage string, progress int, summary string)) (BackupRecord, error) {
	if controller == nil || controller.uiBackup == nil {
		return BackupRecord{}, errors.New("更新前自动备份失败：备份服务不可用")
	}
	settings := controller.BackupSettingsSnapshot()
	repo, err := settings.ResolveRepository(strings.TrimSpace(repoID))
	if err != nil {
		return BackupRecord{}, fmt.Errorf("更新前自动备份失败：%s", publicAppActionError(err, "backup-run"))
	}
	if !repo.CredentialsConfigured() {
		return BackupRecord{}, errors.New("更新前自动备份失败：S3 仓库未配置凭证")
	}
	if onStage != nil {
		onStage("pre-backup", 15, "正在执行更新前自动备份")
	}
	record, err := controller.executeBackupWithOptions(ctx, app, repo, "更新前自动备份", BackupRunOptions{
		OnStage: func(_ string, pct int, msg string) {
			if onStage != nil {
				mapped := 15 + (pct * 20 / 100)
				onStage("pre-backup", mapped, msg)
			}
		},
	})
	if err != nil {
		return BackupRecord{}, fmt.Errorf("更新前自动备份失败：%s", publicAppActionError(err, "backup-run"))
	}
	return record, nil
}

// ============================================================================
// Scheduled Auto-Update & Manual Check-Updates
// ============================================================================

func appAutoUpdateEnabled(app App, state ScheduleState) (AutoUpdateSchedulePolicy, bool) {
	effective := state.EffectiveAutoUpdatePolicy(app.ID)
	if override, hasOverride := state.AutoUpdateApps[app.ID]; hasOverride && override.Enabled != nil {
		return effective, *override.Enabled
	}
	if !effective.Enabled {
		return effective, false
	}
	return effective, app.AutoUpdate != nil && *app.AutoUpdate
}

func (controller *Controller) runScheduledAutoUpdates(ctx context.Context, state ScheduleState, now time.Time) {
	apps := controller.Apps()
	if len(apps) == 0 {
		return
	}
	for _, app := range apps {
		if ctx.Err() != nil {
			return
		}
		policy, enabled := appAutoUpdateEnabled(app, state)
		if !enabled {
			continue
		}
		win, err := ParseMaintenanceWindow(policy.WindowStart, policy.WindowEnd)
		if err != nil || !win.Contains(now) {
			continue
		}
		sched, err := policy.CronSchedule()
		if err != nil {
			continue
		}
		var lastCheck time.Time
		if strings.TrimSpace(policy.LastCheckAt) != "" {
			if parsed, parseErr := time.Parse(time.RFC3339, policy.LastCheckAt); parseErr == nil {
				lastCheck = parsed
			}
		}
		if !sched.IsDue(lastCheck, now) {
			continue
		}
		if controller.isAppBusy(app.ID) {
			controller.recordSkippedAutoUpdate(ctx, app, now, "应用已有操作正在执行")
			continue
		}
		if readyErr := controller.requireReadyAgent(ctx, app.AgentID); readyErr != nil {
			controller.recordSkippedAutoUpdate(ctx, app, now, publicAppActionError(readyErr, "update"))
			continue
		}
		_ = controller.evaluateAndMaybeApplyAutoUpdate(ctx, app, policy, now, true, ActivitySourceSchedule)
	}
}

func formatAutoUpdateSkipReason(reason string) string {
	trimmed := strings.TrimSpace(reason)
	if trimmed == "" {
		return ""
	}
	svc := ""
	code := trimmed
	if idx := strings.LastIndex(trimmed, ":"); idx >= 0 {
		svc = strings.TrimSpace(trimmed[:idx])
		code = strings.TrimSpace(trimmed[idx+1:])
	}
	switch {
	case trimmed == "offline_or_not_ready":
		return "节点离线或未就绪"
	case trimmed == "high_risk_confirmation_required":
		return "包含高风险确认项"
	case code == "major_version_bump":
		if svc != "" {
			return fmt.Sprintf("服务 %s 仅存在跨主版本更新", svc)
		}
		return "仅存在跨主版本更新"
	case strings.HasPrefix(code, "delay_guard_") && strings.HasSuffix(code, "h"):
		rawHours := strings.TrimSuffix(strings.TrimPrefix(code, "delay_guard_"), "h")
		if hours, err := strconv.Atoi(rawHours); err == nil && hours >= 0 {
			if svc != "" {
				return fmt.Sprintf("服务 %s 处于新版本 %d 小时延迟观察期", svc, hours)
			}
			return fmt.Sprintf("处于新版本 %d 小时延迟观察期", hours)
		}
	}
	return trimmed
}

func formatAutoUpdateSkipReasons(reasons []string) string {
	formatted := make([]string, 0, len(reasons))
	for _, reason := range reasons {
		if text := formatAutoUpdateSkipReason(reason); text != "" {
			formatted = append(formatted, text)
		}
	}
	if len(formatted) == 0 {
		return "暂无满足条件的安全更新"
	}
	return sanitizeBoundedText(strings.Join(formatted, "；"), MaxActivityTextRunes)
}

func (controller *Controller) recordSkippedAutoUpdate(ctx context.Context, app App, now time.Time, reason string) {
	cleanReason := sanitizeBoundedText(reason, MaxActivityTextRunes)
	if controller.scheduleStore != nil {
		_ = controller.scheduleStore.RecordAutoUpdateCheck(ctx, app.ID, now, false, ActivityStatusSkipped, cleanReason)
	}
	if controller.asyncJobs != nil {
		ts := now.UTC().Format(time.RFC3339)
		controller.asyncJobs.RecordSync(ctx, ActivityRecord{
			Kind:       TaskKindAutoUpdate,
			Source:     ActivitySourceSchedule,
			Status:     ActivityStatusSkipped,
			Stage:      "skipped",
			AppID:      app.ID,
			AgentID:    app.AgentID,
			Summary:    "跳过自动更新：" + cleanReason,
			Error:      cleanReason,
			StartedAt:  ts,
			UpdatedAt:  ts,
			FinishedAt: ts,
		})
	}
}

// CheckUpdatesNow executes an immediate image update inspection across matching
// apps (optionally applying eligible safe updates) for POST /api/automation/check-updates.
func (controller *Controller) CheckUpdatesNow(ctx context.Context, req automationCheckUpdatesRequest) (UpdateCheckReport, error) {
	return controller.checkUpdatesNow(ctx, req, true)
}

func (controller *Controller) checkUpdatesNow(ctx context.Context, req automationCheckUpdatesRequest, recordSync bool) (UpdateCheckReport, error) {
	now := controller.schedulerClock()
	report := UpdateCheckReport{
		CheckedAt: now.Format(time.RFC3339),
		Items:     []UpdateCheckItem{},
	}
	var state ScheduleState
	if controller.scheduleStore != nil {
		if loaded, err := controller.scheduleStore.Load(ctx); err == nil {
			state = loaded
		}
	}
	agentFilter := strings.TrimSpace(req.AgentID)
	appFilter := strings.TrimSpace(req.AppID)
	apps := controller.Apps()
	for _, app := range apps {
		if ctx.Err() != nil {
			return report, ctx.Err()
		}
		if agentFilter != "" && app.AgentID != agentFilter {
			continue
		}
		if appFilter != "" && app.ID != appFilter {
			continue
		}
		policy := state.EffectiveAutoUpdatePolicy(app.ID)
		if req.BackupBeforeUpdate != nil {
			policy.BackupBeforeUpdate = *req.BackupBeforeUpdate
		}
		item := controller.evaluateAndMaybeApplyAutoUpdate(ctx, app, policy, now, req.Apply, ActivitySourceManual)
		report.CheckedApps++
		if len(item.SafeCandidates) > 0 || len(item.DelayedServices) > 0 {
			report.UpdatesAvailable++
		}
		switch item.Status {
		case ActivityStatusSucceeded:
			if item.Applied {
				report.Applied++
			}
		case ActivityStatusSkipped:
			if len(item.DelayedServices) > 0 {
				report.Delayed++
			} else {
				report.Skipped++
			}
		case ActivityStatusFailed:
			report.Failed++
		}
		report.Items = append(report.Items, item)
	}
	if recordSync && controller.asyncJobs != nil {
		finishedAt := controller.schedulerClock()
		durationMS := finishedAt.Sub(now).Milliseconds()
		if durationMS < 0 {
			durationMS = 0
		}
		controller.asyncJobs.RecordSync(ctx, ActivityRecord{
			Kind:       TaskKindAutomationCheck,
			Source:     ActivitySourceManual,
			Status:     ActivityStatusSucceeded,
			Stage:      "completed",
			Progress:   100,
			AppID:      appFilter,
			AgentID:    agentFilter,
			Summary:    fmt.Sprintf("已巡检 %d 个应用，发现 %d 个可更新，应用 %d 个", report.CheckedApps, report.UpdatesAvailable, report.Applied),
			StartedAt:  now.Format(time.RFC3339),
			UpdatedAt:  finishedAt.Format(time.RFC3339),
			FinishedAt: finishedAt.Format(time.RFC3339),
			DurationMS: durationMS,
		})
	}
	return report, nil
}

func (controller *Controller) evaluateAndMaybeApplyAutoUpdate(ctx context.Context, app App, policy AutoUpdateSchedulePolicy, now time.Time, apply bool, source string) UpdateCheckItem {
	item := UpdateCheckItem{
		AppID:   app.ID,
		AgentID: app.AgentID,
		Status:  ActivityStatusSucceeded,
	}
	if err := controller.requireReadyAgent(ctx, app.AgentID); err != nil {
		item.Status = ActivityStatusSkipped
		item.SkippedReasons = append(item.SkippedReasons, "offline_or_not_ready")
		if source == ActivitySourceSchedule {
			controller.recordSkippedAutoUpdate(ctx, app, now, publicAppActionError(err, "update"))
		}
		return item
	}

	var deployment Deployment
	if controller.uiRollout.Store != nil {
		if rec, ok, err := controller.uiRollout.Store.Load(ctx, app.ID); err == nil && ok {
			deployment = rec.Value
		}
	}
	// Force fresh tag & digest observation for this check pass.
	controller.clearImageObservationForCheck(app.ID)
	tags := controller.tagsForApp(ctx, app, true)
	digests := controller.serviceDigestAvailability(ctx, app, deployment, true)
	serviceViews, hasUpdate := projectServiceViews(app, tags, digests)
	if !hasUpdate {
		if source == ActivitySourceSchedule && controller.scheduleStore != nil {
			_ = controller.scheduleStore.RecordAutoUpdateCheck(ctx, app.ID, now, false, ActivityStatusSucceeded, "")
		}
		return item
	}

	var updatableNames []string
	for _, svc := range serviceViews {
		if svc.Update {
			updatableNames = append(updatableNames, svc.Name)
		}
	}
	if len(updatableNames) > 0 {
		controller.DispatchNotification(ctx, NotifyMessage{
			Event:    NotifyEventImageUpdateAvailable,
			Severity: "info",
			Title:    fmt.Sprintf("发现新镜像版本：%s", app.ID),
			Message:  fmt.Sprintf("应用 %s 检测到 %d 个服务有可用更新：%s。", app.ID, len(updatableNames), strings.Join(updatableNames, ", ")),
			AppID:    app.ID,
			AgentID:  app.AgentID,
		})
	}

	selected := make([]appServiceUpdate, 0, len(serviceViews))
	serviceTags := make(map[string]string, len(serviceViews))
	for _, svc := range serviceViews {
		if !svc.Update || len(svc.Candidates) == 0 {
			continue
		}
		var chosen *appCandidate
		sawMajorOnly := false
		for i := range svc.Candidates {
			cand := svc.Candidates[i]
			if cand.Major {
				sawMajorOnly = true
				continue
			}
			chosen = &cand
			break
		}
		if chosen == nil {
			if sawMajorOnly {
				item.SkippedReasons = append(item.SkippedReasons, svc.Name+":major_version_bump")
			}
			continue
		}
		candidateToken := chosen.Tag
		if chosen.Digest {
			if dig := digests[svc.Name]; dig.Latest != "" {
				candidateToken = chosen.Tag + "@" + dig.Latest
			}
		}
		firstSeenKey := FirstSeenKey(app.ID, svc.Name, candidateToken)
		firstSeen := now
		if controller.scheduleStore != nil {
			if observed, _, obsErr := controller.scheduleStore.ObserveCandidate(ctx, firstSeenKey, now); obsErr == nil {
				firstSeen = observed
			}
		}
		if !IsCandidateDelayElapsed(firstSeen, now, policy.DelayHours) {
			item.DelayedServices = append(item.DelayedServices, svc.Name)
			item.SkippedReasons = append(item.SkippedReasons, fmt.Sprintf("%s:delay_guard_%dh", svc.Name, policy.DelayHours))
			continue
		}
		selected = append(selected, appServiceUpdate{Name: svc.Name, Tag: chosen.Tag})
		serviceTags[svc.Name] = chosen.Tag
	}

	if len(selected) == 0 {
		item.Status = ActivityStatusSkipped
		if source == ActivitySourceSchedule {
			controller.recordSkippedAutoUpdate(ctx, app, now, formatAutoUpdateSkipReasons(item.SkippedReasons))
		}
		return item
	}

	// Verify Compose risk gate: unattended auto-update must skip high-risk apps,
	// including floating-tag digest refreshes where nextCompose == app.Compose.
	nextCompose := rewriteComposeServiceTags(app.Compose, serviceTags)
	preview, previewErr := PreviewComposeDocument(app.ID, app.Generation, nextCompose, app.RuleRef)
	if previewErr != nil || RequiresRiskConfirmation(preview) {
		item.Status = ActivityStatusSkipped
		item.SkippedReasons = append(item.SkippedReasons, "high_risk_confirmation_required")
		if source == ActivitySourceSchedule {
			controller.recordSkippedAutoUpdate(ctx, app, now, "包含高风险确认项，已跳过自动更新")
		}
		return item
	}

	item.SafeCandidates = selected
	if !apply {
		return item
	}

	err := controller.applySafeAutoUpdate(ctx, app, selected, policy.BackupBeforeUpdate, source)
	if err != nil {
		item.Status = ActivityStatusFailed
		item.Error = sanitizeBoundedText(err.Error(), MaxActivityTextRunes)
		return item
	}
	item.Applied = true
	item.Status = ActivityStatusSucceeded
	return item
}

func (controller *Controller) clearImageObservationForCheck(appID string) {
	controller.mu.Lock()
	delete(controller.imageCache, appID)
	controller.mu.Unlock()
}

func (controller *Controller) applySafeAutoUpdate(ctx context.Context, app App, services []appServiceUpdate, backupBeforeUpdate bool, source string) error {
	return controller.applySafeAutoUpdateCore(ctx, app, services, backupBeforeUpdate, "", source, true)
}

func (controller *Controller) applySafeAutoUpdateCore(ctx context.Context, app App, services []appServiceUpdate, backupBeforeUpdate bool, backupRepoID, source string, recordActivity bool) error {
	if controller == nil {
		return ErrTypedHandlesUnavailable
	}
	release, ok := controller.tryLockAppExclusive(app.ID, "auto-update:"+app.ID)
	if !ok {
		return ErrAppOperationInProgress
	}
	defer release()

	now := controller.schedulerClock()
	isScheduled := source == ActivitySourceSchedule
	taskID := ""
	if recordActivity && controller.asyncJobs != nil {
		taskID = newAsyncTaskID("autoupdate")
		controller.asyncJobs.RegisterExternal(asyncTaskSpec{
			ID:      taskID,
			Kind:    TaskKindAutoUpdate,
			Source:  source,
			AppID:   app.ID,
			AgentID: app.AgentID,
			Summary: fmt.Sprintf("自动更新应用 %s（%d 个服务）", app.ID, len(services)),
		}, nil)
	}

	if backupBeforeUpdate {
		if _, backupErr := controller.runPreUpdateBackup(ctx, app, backupRepoID, func(stage string, pct int, msg string) {
			if taskID != "" && controller.asyncJobs != nil {
				controller.asyncJobs.UpdateExternal(taskID, stage, pct, msg)
			}
		}); backupErr != nil {
			errMsg := sanitizeBoundedText(backupErr.Error(), MaxActivityTextRunes)
			if taskID != "" && controller.asyncJobs != nil {
				controller.asyncJobs.FinishExternal(taskID, ActivityStatusFailed, "更新前自动备份失败，已中止更新", errMsg)
			}
			if isScheduled {
				if controller.scheduleStore != nil {
					_ = controller.scheduleStore.RecordAutoUpdateCheck(ctx, app.ID, now, false, ActivityStatusFailed, errMsg)
				}
				if controller.eventEmitter != nil {
					controller.eventEmitter.EmitAutoUpdateFailure(ctx, app.ID, app.AgentID, "pre-backup", errMsg, false)
				}
			}
			controller.DispatchNotification(ctx, NotifyMessage{
				Event:    NotifyEventAutoUpdateFailed,
				Severity: "critical",
				Title:    fmt.Sprintf("自动更新失败：%s", app.ID),
				Message:  fmt.Sprintf("应用 %s 更新前备份失败，已中止更新：%s", app.ID, errMsg),
				AppID:    app.ID,
				AgentID:  app.AgentID,
			})
			return backupErr
		}
	}

	if taskID != "" && controller.asyncJobs != nil {
		controller.asyncJobs.UpdateExternal(taskID, "updating", 45, "正在应用安全镜像更新")
	}

	reqBody := appWriteRequest{Services: services}
	updateCtx := context.WithValue(ctx, backgroundImageUpdateKey{}, true)
	response := &imageUpdateResponse{header: make(http.Header)}
	controller.runImageUpdate(updateCtx, response, app, reqBody)

	if response.status >= 400 || response.status == 0 {
		errMsg := extractErrorFromImageUpdateResponse(response)
		if errMsg == "" {
			errMsg = "自动更新执行失败"
		}
		rolledBack := controller.detectAutoUpdateRollback(ctx, app.ID)
		if taskID != "" && controller.asyncJobs != nil {
			controller.asyncJobs.FinishExternal(taskID, ActivityStatusFailed, "自动更新失败", errMsg)
		}
		if isScheduled {
			if controller.scheduleStore != nil {
				_ = controller.scheduleStore.RecordAutoUpdateCheck(ctx, app.ID, now, false, ActivityStatusFailed, errMsg)
			}
			if controller.eventEmitter != nil {
				controller.eventEmitter.EmitAutoUpdateFailure(ctx, app.ID, app.AgentID, "update", errMsg, rolledBack)
			}
		}
		failTitle := fmt.Sprintf("自动更新失败：%s", app.ID)
		if rolledBack {
			failTitle = fmt.Sprintf("自动更新失败并已回滚：%s", app.ID)
		}
		controller.DispatchNotification(ctx, NotifyMessage{
			Event:    NotifyEventAutoUpdateFailed,
			Severity: "critical",
			Title:    failTitle,
			Message:  fmt.Sprintf("应用 %s 自动更新失败：%s", app.ID, errMsg),
			AppID:    app.ID,
			AgentID:  app.AgentID,
			Details:  map[string]any{"rolled_back": rolledBack},
		})
		return errors.New(errMsg)
	}

	if taskID != "" && controller.asyncJobs != nil {
		controller.asyncJobs.FinishExternal(taskID, ActivityStatusSucceeded, fmt.Sprintf("已完成 %d 个服务的安全自动更新", len(services)), "")
	}
	if isScheduled && controller.scheduleStore != nil {
		_ = controller.scheduleStore.RecordAutoUpdateCheck(ctx, app.ID, now, true, ActivityStatusSucceeded, "")
	}
	if controller.eventEmitter != nil {
		controller.eventEmitter.EmitAutoUpdateSuccess(ctx, app.ID, app.AgentID, len(services))
	}
	controller.DispatchNotification(ctx, NotifyMessage{
		Event:    NotifyEventAutoUpdateSucceeded,
		Severity: "info",
		Title:    fmt.Sprintf("自动更新成功：%s", app.ID),
		Message:  fmt.Sprintf("应用 %s 已成功完成 %d 个服务的安全镜像更新。", app.ID, len(services)),
		AppID:    app.ID,
		AgentID:  app.AgentID,
	})
	return nil
}

func (controller *Controller) detectAutoUpdateRollback(ctx context.Context, appID string) bool {
	if controller == nil || controller.uiRollout.Store == nil {
		return false
	}
	rec, ok, err := controller.uiRollout.Store.Load(ctx, appID)
	if err != nil || !ok {
		return false
	}
	return rec.Value.LastFailure != "" || rec.Value.Phase == PhaseCleanupPending || rec.Value.Phase == PhaseRouteReconcile
}

func (controller *Controller) tryLockAppExclusive(appID, owner string) (func(), bool) {
	if controller == nil {
		return func() {}, true
	}
	release, ok := controller.asyncJobs.TryLockApp(appID, owner)
	if !ok {
		return func() {}, false
	}
	if controller.imageUpdateRunning(appID) || controller.hasPendingDeploy(appID) {
		release()
		return func() {}, false
	}
	return release, true
}

func (controller *Controller) isAppBusy(appID string) bool {
	if controller == nil {
		return false
	}
	if controller.asyncJobs != nil && controller.asyncJobs.IsAppLocked(appID) {
		return true
	}
	return controller.imageUpdateRunning(appID) || controller.hasPendingDeploy(appID)
}

func (controller *Controller) hasPendingDeploy(appID string) bool {
	controller.mu.Lock()
	defer controller.mu.Unlock()
	_, ok := controller.pendingDeploys[appID]
	return ok
}
