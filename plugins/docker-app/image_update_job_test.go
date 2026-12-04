package dockerapp

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestManualImageUpdateOutlivesRequest(t *testing.T) {
	t.Run("published", func(t *testing.T) { testManualImageUpdate(t, nil) })
	t.Run("pull failed", func(t *testing.T) { testManualImageUpdate(t, errors.New("registry unavailable")) })
}

type imageUpdateTestRollout struct {
	blockingUIRollout
	pullErr error
}

func (rollout *imageUpdateTestRollout) Pull(ctx context.Context, fence uint64, app App) error {
	if err := rollout.blockingUIRollout.Pull(ctx, fence, app); err != nil {
		return err
	}
	return rollout.pullErr
}

func testManualImageUpdate(t *testing.T, pullErr error) {
	t.Helper()
	current := "sha256:" + strings.Repeat("a", 64)
	latest := "sha256:" + strings.Repeat("b", 64)
	rollout := &imageUpdateTestRollout{
		blockingUIRollout: blockingUIRollout{started: make(chan struct{}, 1), release: make(chan struct{})},
		pullErr:           pullErr,
	}
	release := sync.OnceFunc(func() { close(rollout.release) })
	t.Cleanup(release)
	controller := newUIControllerWithOptions(t, uiControllerOptions{
		observer: &uiTestObserver{current: current, latest: latest},
		rollout:  rollout,
	})
	created := httptest.NewRecorder()
	controller.ServeHTTP(created, uiJSONRequest(http.MethodPost, "/api/apps", `{"id":"media","agent_id":"agent-1","compose":"services:\n  web:\n    image: nginx:latest\n"}`))
	if created.Code != http.StatusOK {
		t.Fatalf("create status=%d body=%s", created.Code, created.Body.String())
	}
	waitForDeployment(t, controller, "media", func(deployment Deployment) bool {
		return deployment.ImageDigest == current && deployment.AvailableDigest == latest
	})

	request := uiJSONRequest(http.MethodPost, "/api/apps/media/update?async=1", `{"services":[{"name":"web","tag":"latest"}]}`)
	ctx, cancel := context.WithCancel(request.Context())
	defer cancel()
	started := httptest.NewRecorder()
	controller.ServeHTTP(started, request.WithContext(ctx))
	cancel()
	var response appAPIResponse
	if err := json.Unmarshal(started.Body.Bytes(), &response); err != nil || started.Code != http.StatusAccepted || response.UpdateJob == "" {
		t.Fatalf("start status=%d body=%s error=%v", started.Code, started.Body.String(), err)
	}
	select {
	case <-rollout.started:
	case <-time.After(2 * time.Second):
		t.Fatal("rollout did not start after the HTTP request finished")
	}

	path := "/api/apps/media/update?job=" + response.UpdateJob
	pending := httptest.NewRecorder()
	controller.ServeHTTP(pending, uiJSONRequest(http.MethodPost, path, `{}`))
	if pending.Code != http.StatusAccepted {
		t.Fatalf("poll status=%d body=%s", pending.Code, pending.Body.String())
	}
	controller.mu.Lock()
	job := controller.imageUpdateJobs["media"]
	controller.mu.Unlock()
	release()
	select {
	case <-job.done:
	case <-time.After(2 * time.Second):
		t.Fatal("rollout did not finish")
	}
	finished := httptest.NewRecorder()
	controller.ServeHTTP(finished, uiJSONRequest(http.MethodPost, path, `{}`))
	deployment, ok := controllerDeployment(controller, "media")
	if pullErr != nil {
		if finished.Code != http.StatusInternalServerError || !ok || deployment.Phase != PhaseActive ||
			deployment.ImageDigest != current || deployment.AvailableDigest != latest || deployment.Lease != "" {
			t.Fatalf("failed pull status=%d deployment=%#v", finished.Code, deployment)
		}
		return
	}
	if finished.Code != http.StatusOK {
		t.Fatalf("final status=%d body=%s", finished.Code, finished.Body.String())
	}
	if !ok || deployment.ImageDigest != latest || len(deployment.History) != 1 || deployment.History[0].ImageDigest != current {
		t.Fatalf("update did not retain rollback history: %#v", deployment)
	}
}

func TestComposePullStartReturnsBeforeDockerCompletes(t *testing.T) {
	root := t.TempDir()
	controller := newCallController(t, root, nil, nil)
	started := make(chan struct{})
	release := make(chan struct{})
	unblock := sync.OnceFunc(func() { close(release) })
	t.Cleanup(unblock)
	controller.commandRunner = CommandRunnerFunc(func(_ context.Context, _, command string, args ...string) ([]byte, error) {
		if command != "docker" || strings.Join(args, " ") != "compose pull" {
			t.Errorf("unexpected command: %s %v", command, args)
		}
		close(started)
		<-release
		return nil, nil
	})
	request := composeCallRequest{AppID: "media", Fence: 7, Compose: "services:\n  web:\n    image: nginx:latest\n"}
	data, err := controller.startComposePull(root, request)
	if err != nil || string(data) != `{"finished":false}` {
		t.Fatalf("start body=%s error=%v", data, err)
	}
	select {
	case <-started:
	case <-time.After(2 * time.Second):
		t.Fatal("Docker pull did not start")
	}
	if _, err := controller.startComposePull(root, request); err != nil {
		t.Fatal(err)
	}
	unblock()
	select {
	case <-controller.pullJobs[request.AppID].done:
	case <-time.After(2 * time.Second):
		t.Fatal("Docker pull did not finish")
	}
	data, err = controller.composePullStatus(request)
	if err != nil || string(data) != `{"finished":true}` {
		t.Fatalf("final body=%s error=%v", data, err)
	}
}
