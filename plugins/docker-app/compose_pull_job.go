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

type composePullProgress struct {
	Finished bool `json:"finished"`
	Failed   bool `json:"failed,omitempty"`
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
		return json.Marshal(composePullProgress{})
	}
	return json.Marshal(composePullProgress{Finished: true, Failed: job.err != nil})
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
	if err := validateComposeUpdateServices(request.Services); err != nil {
		return nil, err
	}
	var dir string
	var args []string
	pinned := len(request.Services) == 1 && imageDigestSuffix(request.Image) != ""
	if pinned {
		// Download without writing the candidate into the live Compose workspace.
		args = []string{"image", "pull", request.Image}
	} else {
		var err error
		dir, err = controller.prepareComposeCallWorkspace(root, request)
		if err != nil {
			return nil, err
		}
		args = append([]string{"compose", "pull"}, request.Services...)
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
		if pinned {
			if _, err := controller.runCommand(ctx, "", "docker", "image", "inspect", request.Image); err == nil {
				return
			}
		}
		output, err := controller.runCommand(ctx, dir, "docker", args...)
		if err != nil {
			job.err = composeCallFailure("pull", output, err)
		}
	}()
	return job.status()
}

func validateComposeUpdateServices(services []string) error {
	if len(services) > MaxComposeServices {
		return ErrBoundExceeded
	}
	for _, service := range services {
		if !validID(service) {
			return ErrUnknownService
		}
	}
	return nil
}

func scopedComposeUpArgs(services []string, pinned bool) ([]string, error) {
	if err := validateComposeUpdateServices(services); err != nil {
		return nil, err
	}
	args := []string{"compose", "up", "-d"}
	if len(services) > 0 {
		args = append(args, "--no-deps", "--wait")
		if pinned {
			args = append(args, "--pull=never")
		}
		args = append(args, services...)
	}
	return args, nil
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
