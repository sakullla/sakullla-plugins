package dockerapp

import (
	"context"
	"encoding/json"
	"time"
)

const composePullTimeout = 2 * time.Minute

type composePullJob struct {
	fence uint64
	done  chan struct{}
	err   error
}

func (job *composePullJob) finished() bool {
	select {
	case <-job.done:
		return true
	default:
		return false
	}
}

func (job *composePullJob) status() ([]byte, error) {
	if !job.finished() {
		return json.Marshal(map[string]bool{"finished": false})
	}
	if job.err != nil {
		return nil, job.err
	}
	return json.Marshal(map[string]bool{"finished": true})
}

func (controller *Controller) startComposePull(root string, request composeCallRequest) ([]byte, error) {
	controller.deployMu.Lock()
	defer controller.deployMu.Unlock()
	if request.Fence == 0 || controller.deployRuns[request.AppID] != nil {
		return nil, ErrReconcilePending
	}
	if prior := controller.pullJobs[request.AppID]; prior != nil {
		if prior.fence == request.Fence {
			return prior.status()
		}
		if prior.fence > request.Fence || !prior.finished() {
			return nil, ErrReconcilePending
		}
	}
	dir, err := controller.prepareComposeCallWorkspace(root, request)
	if err != nil {
		return nil, err
	}
	job := &composePullJob{fence: request.Fence, done: make(chan struct{})}
	if controller.pullJobs == nil {
		controller.pullJobs = make(map[string]*composePullJob)
	}
	controller.pullJobs[request.AppID] = job
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), composePullTimeout)
		defer cancel()
		defer close(job.done)
		output, err := controller.runCommand(ctx, dir, "docker", "compose", "pull")
		if err != nil {
			job.err = composeCallFailure("pull", output, err)
		}
	}()
	return job.status()
}

func (controller *Controller) composePullStatus(request composeCallRequest) ([]byte, error) {
	controller.deployMu.Lock()
	job := controller.pullJobs[request.AppID]
	controller.deployMu.Unlock()
	if job == nil || job.fence != request.Fence {
		return nil, ErrReconcilePending
	}
	return job.status()
}
