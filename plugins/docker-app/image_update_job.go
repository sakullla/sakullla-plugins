package dockerapp

import (
	"bytes"
	"context"
	"crypto/rand"
	"errors"
	"net/http"
	"time"
)

const imageUpdateTimeout = 3 * time.Minute

type backgroundImageUpdateKey struct{}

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

func (controller *Controller) startImageUpdate(writer http.ResponseWriter, request *http.Request, app App, body appWriteRequest) {
	controller.mu.Lock()
	if _, deploying := controller.pendingDeploys[app.ID]; deploying || imageUpdateInProgress(controller.imageUpdateJobs[app.ID]) {
		controller.mu.Unlock()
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
	go func() {
		ctx, cancel := context.WithTimeout(base, imageUpdateTimeout)
		defer cancel()
		defer close(job.done)
		ctx = context.WithValue(ctx, backgroundImageUpdateKey{}, true)
		_ = controller.applyManualServiceUpdate(ctx, &job.response, app, body)
	}()
	writeAppJSON(writer, http.StatusAccepted, appAPIResponse{UpdateJob: job.id})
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
	progress, err := controller.uiDeploy.StartDeploy(ctx, app)
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	for err == nil && !deployTerminal(progress.Phase) {
		select {
		case <-ctx.Done():
			cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
			defer cancel()
			return errors.Join(ctx.Err(), controller.uiDeploy.CancelDeploy(cleanup, app))
		case <-ticker.C:
			progress, err = controller.uiDeploy.DeployStatus(ctx, app)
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
