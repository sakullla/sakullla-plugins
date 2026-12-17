package dockerapp

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"net/http"
	"sort"
	"strings"
	"time"
)

const imageUpdateTimeout = 3 * time.Minute

type backgroundImageUpdateKey struct{}
type imageUpdateServicesKey struct{}

func imageUpdateServices(ctx context.Context) []string {
	services, _ := ctx.Value(imageUpdateServicesKey{}).([]string)
	return services
}

func withImageUpdateServices(ctx context.Context, services []string) context.Context {
	return context.WithValue(ctx, imageUpdateServicesKey{}, services)
}

func isBackgroundImageUpdate(ctx context.Context) bool {
	return ctx.Value(backgroundImageUpdateKey{}) == true
}

type imageUpdateJob struct {
	id       string
	done     chan struct{}
	response imageUpdateResponse
}

type imageUpdateResponse struct {
	body   bytes.Buffer
	header http.Header
	status int
}

func (response *imageUpdateResponse) Header() http.Header    { return response.header }
func (response *imageUpdateResponse) WriteHeader(status int) { response.status = status }
func (response *imageUpdateResponse) Write(data []byte) (int, error) {
	return response.body.Write(data)
}

func (controller *Controller) imageUpdateRunning(appID string) bool {
	controller.mu.Lock()
	defer controller.mu.Unlock()
	return imageUpdateInProgress(controller.imageUpdateJobs[appID])
}

func imageUpdateInProgress(job *imageUpdateJob) bool {
	if job == nil {
		return false
	}
	select {
	case <-job.done:
		return false
	default:
		return true
	}
}

type imageUpdateTaskIDKey struct{}

func imageUpdateTaskID(ctx context.Context) string {
	id, _ := ctx.Value(imageUpdateTaskIDKey{}).(string)
	return id
}

func (controller *Controller) startImageUpdate(writer http.ResponseWriter, request *http.Request, app App, body appWriteRequest) {
	controller.startImageOperationWithKind(writer, request, app, TaskKindAppUpdate, "更新应用镜像 "+app.ID, func(ctx context.Context, response *imageUpdateResponse) {
		controller.runImageUpdate(ctx, response, app, body)
	})
}

func (controller *Controller) startImageOperation(writer http.ResponseWriter, request *http.Request, app App, apply func(context.Context, *imageUpdateResponse)) {
	controller.startImageOperationWithKind(writer, request, app, TaskKindAppRollback, "回滚应用 "+app.ID, apply)
}

func (controller *Controller) startImageOperationWithKind(writer http.ResponseWriter, request *http.Request, app App, kind, summary string, apply func(context.Context, *imageUpdateResponse)) {
	releaseLock, locked := controller.asyncJobs.TryLockApp(app.ID, kind+":"+app.ID)
	if !locked {
		writeAppJSON(writer, http.StatusConflict, appAPIResponse{Error: "应用已有操作正在执行，请等待完成。"})
		return
	}
	controller.mu.Lock()
	if _, deploying := controller.pendingDeploys[app.ID]; deploying || imageUpdateInProgress(controller.imageUpdateJobs[app.ID]) {
		controller.mu.Unlock()
		releaseLock()
		writeAppJSON(writer, http.StatusConflict, appAPIResponse{Error: "应用已有操作正在执行，请等待完成。"})
		return
	}
	if controller.imageUpdateJobs == nil {
		controller.imageUpdateJobs = make(map[string]*imageUpdateJob)
	}
	job := &imageUpdateJob{id: rand.Text(), done: make(chan struct{}), response: imageUpdateResponse{header: make(http.Header)}}
	controller.imageUpdateJobs[app.ID] = job
	controller.mu.Unlock()

	base := context.WithoutCancel(request.Context())
	ctx, cancel := context.WithTimeout(base, imageUpdateTimeout)
	var taskPtr *ActivityRecord
	if controller.asyncJobs != nil {
		rec := controller.asyncJobs.RegisterExternal(asyncTaskSpec{
			ID:         job.id,
			Kind:       kind,
			Source:     ActivitySourceManual,
			AppID:      app.ID,
			AgentID:    app.AgentID,
			Summary:    summary,
			Cancelable: true,
		}, cancel)
		if rec.ID != "" {
			taskPtr = &rec
		}
	}
	go func() {
		defer cancel()
		defer close(job.done)
		defer releaseLock()
		runCtx := context.WithValue(ctx, backgroundImageUpdateKey{}, true)
		runCtx = context.WithValue(runCtx, imageUpdateTaskIDKey{}, job.id)
		apply(runCtx, &job.response)
		if controller.asyncJobs != nil {
			if errors.Is(runCtx.Err(), context.Canceled) {
				controller.asyncJobs.FinishExternal(job.id, ActivityStatusCanceled, summary+"（已取消）", "任务已取消")
			} else if job.response.status >= 400 || job.response.status == 0 {
				errMsg := extractErrorFromImageUpdateResponse(&job.response)
				if errMsg == "" {
					errMsg = "操作失败"
				}
				controller.asyncJobs.FinishExternal(job.id, ActivityStatusFailed, summary+"失败", errMsg)
			} else {
				controller.asyncJobs.FinishExternal(job.id, ActivityStatusSucceeded, summary+"完成", "")
			}
		}
	}()
	writeAppJSON(writer, http.StatusAccepted, appAPIResponse{UpdateJob: job.id, Task: taskPtr})
}

func extractErrorFromImageUpdateResponse(response *imageUpdateResponse) string {
	if response == nil || response.body.Len() == 0 {
		return ""
	}
	var payload appAPIResponse
	if err := json.Unmarshal(response.body.Bytes(), &payload); err == nil && strings.TrimSpace(payload.Error) != "" {
		return strings.TrimSpace(payload.Error)
	}
	return ""
}

func (controller *Controller) runImageUpdate(ctx context.Context, response *imageUpdateResponse, app App, body appWriteRequest) {
	taskID := imageUpdateTaskID(ctx)
	if body.BackupBeforeUpdate && len(body.Services) > 0 {
		if _, err := controller.runPreUpdateBackup(ctx, app, body.BackupRepositoryID, func(stage string, pct int, msg string) {
			if controller.asyncJobs != nil && taskID != "" {
				controller.asyncJobs.UpdateExternal(taskID, stage, pct, msg)
			}
		}); err != nil {
			writeAppJSON(response, http.StatusConflict, appAPIResponse{Error: err.Error()})
			return
		}
	}
	body.BackupBeforeUpdate = false
	body.BackupRepositoryID = ""
	if controller.asyncJobs != nil && taskID != "" {
		controller.asyncJobs.UpdateExternal(taskID, "updating", 45, "正在拉取并应用更新")
	}
	batches := imageUpdateBatches(app, body)
	for index, batch := range batches {
		result := imageUpdateResponse{header: make(http.Header)}
		err := controller.applyManualServiceUpdate(ctx, &result, app, batch)
		if err != nil && index > 0 {
			var payload appAPIResponse
			_ = json.Unmarshal(result.body.Bytes(), &payload)
			payload.Error = "已更新部分服务，后续服务更新失败。" + payload.Error
			writeAppJSON(response, result.status, payload)
			return
		}
		if err != nil || index == len(batches)-1 {
			*response = result
			return
		}
		var ok bool
		app, ok = controller.appByID(app.ID)
		if !ok {
			writeAppJSON(response, http.StatusNotFound, appAPIResponse{Error: "应用已不存在。"})
			return
		}
	}
}

func imageUpdateBatches(app App, body appWriteRequest) []appWriteRequest {
	tagChanges := body
	tagChanges.Services = nil
	floating := make([]appWriteRequest, 0, len(body.Services))
	for _, selection := range body.Services {
		name, tag := strings.TrimSpace(selection.Name), strings.TrimSpace(selection.Tag)
		if !knownComposeService(app, name) || !boundedText(tag, 128) {
			return []appWriteRequest{body}
		}
		if floatingDigestUpdateRequested(app, map[string]string{name: tag}) {
			floating = append(floating, appWriteRequest{Services: []appServiceUpdate{selection}})
		} else {
			tagChanges.Services = append(tagChanges.Services, selection)
		}
	}
	if len(floating) == 0 {
		return []appWriteRequest{body}
	}
	if len(tagChanges.Services) > 0 {
		return append([]appWriteRequest{tagChanges}, floating...)
	}
	floating[0].Locks, floating[0].Ignore = body.Locks, body.Ignore
	return floating
}

func selectedImageUpdateServices(tags map[string]string) []string {
	services := make([]string, 0, len(tags))
	for service := range tags {
		services = append(services, service)
	}
	sort.Strings(services)
	return services
}

func (controller *Controller) serveImageUpdateStatus(writer http.ResponseWriter, appID, id string) {
	controller.mu.Lock()
	job := controller.imageUpdateJobs[appID]
	controller.mu.Unlock()
	if job == nil || job.id != id {
		writeAppJSON(writer, http.StatusNotFound, appAPIResponse{Error: "更新状态已失效，请刷新应用详情。"})
		return
	}
	if imageUpdateInProgress(job) {
		writeAppJSON(writer, http.StatusAccepted, appAPIResponse{UpdateJob: id})
		return
	}
	writer.Header().Set("Content-Type", "application/json; charset=utf-8")
	writer.WriteHeader(job.response.status)
	_, _ = writer.Write(job.response.body.Bytes())
}

func (controller *Controller) applyImageUpdateCompose(ctx context.Context, app App) error {
	return waitForImageComposeDeploy(ctx, controller.uiDeploy, app)
}

func waitForImageComposeDeploy(ctx context.Context, deploy DeploySupervisor, app App) error {
	progress, err := deploy.StartDeploy(ctx, app)
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	for err == nil && !deployTerminal(progress.Phase) {
		select {
		case <-ctx.Done():
			cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
			defer cancel()
			return errors.Join(ctx.Err(), deploy.CancelDeploy(cleanup, app))
		case <-ticker.C:
			next, pollErr := deploy.DeployStatus(ctx, app)
			if pollErr == nil {
				progress = next
			}
		}
	}
	if err != nil {
		return err
	}
	if progress.Phase != deployPhaseSucceeded || progress.Error != "" {
		return ErrOperationFailed
	}
	return nil
}
