package dockerapp

import (
	"context"
	"errors"
	"net/http"
	"time"
)

var lifecycleActions = map[string]struct{ kind, label string }{
	"delete":  {TaskKindAppDelete, "删除应用 "},
	"start":   {TaskKindAppStart, "启动应用 "},
	"stop":    {TaskKindAppStop, "停止应用 "},
	"restart": {TaskKindAppRestart, "重启应用 "},
}

func (controller *Controller) serveLifecycleAction(writer http.ResponseWriter, request *http.Request, app App, action string) {
	spec := lifecycleActions[action]
	if action == "delete" {
		body, err := decodeAppWrite(request)
		if err != nil || body.Confirm != app.ID {
			writeAppJSON(writer, appStatus(ErrDeleteUnconfirmed), appAPIResponse{Error: publicAppActionError(ErrDeleteUnconfirmed, "delete")})
			return
		}
	}
	summary := spec.label + app.ID
	key := request.Header.Get(appOperationHeader)
	if request.URL.Query().Get("async") == "1" {
		task, err := controller.asyncJobs.Submit(asyncTaskSpec{
			Kind: spec.kind, AppID: app.ID, AgentID: app.AgentID, LockAppID: app.ID, Summary: summary, Timeout: 4 * time.Minute,
		}, func(ctx context.Context, reporter *taskProgressReporter) error {
			reporter.Update("checking", 10, "正在等待节点确认")
			if runtime, ok := controller.uiEngineSource.(*hostCapabilityRuntime); ok && runtime.agentJobs {
				if err := runtime.waitForAgentJobs(ctx, app.AgentID); err != nil {
					return errors.New("节点任务通道暂不可用，未发送操作，请稍后重试")
				}
			}
			if err := controller.requireMutableAgent(ctx, app); err != nil {
				return errors.New(publicAppActionError(err, action))
			}
			// Recheck the target after queueing and reconnecting, before side effects.
			current, ok := controller.appByID(app.ID)
			if !ok || current.AgentID != app.AgentID || current.Generation != app.Generation || current.Compose != app.Compose || current.Env != app.Env {
				return errors.New("应用配置已变化，请刷新后重新确认")
			}
			reporter.Update("running", 40, summary)
			stage, err := controller.executeLifecycleAction(withHostOperationKey(ctx, key), current, action)
			if err != nil {
				return errors.New(publicAppActionError(err, stage))
			}
			reporter.Update("completed", 100, summary+" 完成")
			return nil
		})
		if err != nil {
			writeAppJSON(writer, appStatus(err), appAPIResponse{Error: publicAppActionError(err, action)})
			return
		}
		writeAppJSON(writer, http.StatusAccepted, appAPIResponse{Accepted: true, Task: &task})
		return
	}
	if err := controller.requireMutableAgent(request.Context(), app); err != nil {
		writeAppJSON(writer, appStatus(err), appAPIResponse{Error: publicAppActionError(err, action)})
		return
	}
	release, ok := controller.tryLockAppExclusive(app.ID, action+":"+app.ID)
	if !ok {
		writeAppJSON(writer, http.StatusConflict, appAPIResponse{Error: "应用已有操作正在执行，请等待完成。"})
		return
	}
	defer release()
	ctx := withHostOperationKey(request.Context(), key)
	started := controller.activityClock()
	stage, err := controller.executeLifecycleAction(ctx, app, action)
	if err != nil {
		message := publicAppActionError(err, stage)
		controller.recordSyncActivity(ctx, spec.kind, ActivitySourceManual, ActivityStatusFailed, app.ID, app.AgentID, summary+" 失败", message, started)
		response := appAPIResponse{}
		if action == "delete" && stage != "persist" {
			response = controller.appCollectionResponse(ctx, app.AgentID)
		}
		response.Error = message
		writeAppJSON(writer, appStatus(err), response)
		return
	}
	controller.recordSyncActivity(ctx, spec.kind, ActivitySourceManual, ActivityStatusSucceeded, app.ID, app.AgentID, summary+" 完成", "", started)
	writeAppJSON(writer, http.StatusOK, controller.appCollectionResponse(ctx, app.AgentID))
}

func (controller *Controller) executeLifecycleAction(ctx context.Context, app App, action string) (string, error) {
	if err := ctx.Err(); err != nil {
		return action, err
	}
	var err error
	switch action {
	case "delete":
		dropped, err := controller.deleteListedAppHTTPRules(ctx, app)
		if err != nil {
			return "http-rule-delete", err
		}
		controller.invalidateObservation(app.ID)
		if _, err := DeleteManagedApp(ctx, controller.Apps(), app.ID, true, controller.uiRemove, controller.uiAuditor); err != nil {
			controller.allowImageObservation(app.ID)
			if dropped {
				return "delete-after-rules", err
			}
			return action, err
		}
		if err := controller.deleteAppFromState(ctx, app.ID); err != nil {
			return "persist", err
		}
		if err := controller.clearAppRuntime(ctx, app.ID); err != nil {
			return "persist", err
		}
		if err := controller.clearAppDeployment(ctx, app.ID); err != nil {
			return "persist", err
		}
		if controller.appMetaStore != nil {
			_ = controller.appMetaStore.Delete(ctx, app.ID)
		}
		if controller.revisionStore != nil {
			_ = controller.revisionStore.DeleteApp(ctx, app.ID)
		}
	case "start":
		err = StartManaged(ctx, app, controller.uiStart, controller.uiAuditor)
	case "stop":
		err = StopManaged(ctx, app, controller.uiStop, controller.uiAuditor)
	case "restart":
		err = RestartManaged(ctx, app, controller.uiRestart, controller.uiAuditor)
	default:
		return action, ErrOperationFailed
	}
	if err != nil {
		return action, err
	}
	if action != "delete" {
		if err := controller.setAppRunning(ctx, app.ID, action != "stop"); err != nil {
			return "persist", err
		}
	}
	controller.publishHTTPBackendOffers(ctx)
	return "", nil
}
