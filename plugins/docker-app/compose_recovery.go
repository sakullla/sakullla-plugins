package dockerapp

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"time"
)

type composeImageInspector interface {
	ObserveComposeImage(context.Context, App, string) (string, error)
}

func (rollout hostRolloutRuntime) ObserveComposeImage(ctx context.Context, app App, service string) (string, error) {
	var result struct {
		Image string `json:"image"`
	}
	err := rollout.runtime.composeApp(ctx, app, map[string]any{"action": "observe-service", "service": service}, &result)
	return result.Image, err
}

func (controller *Controller) observeComposeService(ctx context.Context, root string, request composeCallRequest) ([]byte, error) {
	if !validID(request.Service) {
		return nil, ErrUnknownService
	}
	dir, err := AppWorkDir(root, request.AppID)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	output, err := controller.runCommand(ctx, dir, "docker", "compose", "ps", "--all", "--format=json", request.Service)
	if err != nil {
		return nil, composeCallFailure("inspect", output, err)
	}
	image, err := healthyComposeServiceImage(output, request.Service)
	if err != nil {
		return nil, err
	}
	return json.Marshal(map[string]string{"image": image})
}

type composeContainerStatus struct {
	Service  string
	State    string
	Health   string
	Status   string
	ExitCode int
	Image    string
}

func decodeComposeContainerStatuses(output []byte) ([]composeContainerStatus, error) {
	var rows []composeContainerStatus
	output = composeJSONOutput(output)
	if len(output) == 0 {
		return nil, nil
	}
	if output[0] == '[' {
		if err := json.Unmarshal(output, &rows); err != nil {
			return nil, err
		}
		return rows, nil
	}
	decoder := json.NewDecoder(bytes.NewReader(output))
	for {
		var row composeContainerStatus
		if err := decoder.Decode(&row); errors.Is(err, io.EOF) {
			break
		} else if err != nil {
			return nil, err
		}
		rows = append(rows, row)
	}
	return rows, nil
}

func healthyComposeServiceImage(output []byte, service string) (string, error) {
	rows, err := decodeComposeContainerStatuses(output)
	if err != nil {
		return "", err
	}
	var image string
	for _, row := range rows {
		if row.Service != service {
			continue
		}
		if row.State != "running" || (row.Health != "" && row.Health != "healthy") ||
			row.Image == "" || (image != "" && image != row.Image) {
			return "", nil
		}
		image = row.Image
	}
	return image, nil
}

func composeJSONOutput(output []byte) []byte {
	// The standard JSON and JSON-lines paths require no rewriting.
	if !bytes.Contains(output, []byte("WARN[")) && !bytes.Contains(output, []byte(" level=warning ")) {
		return bytes.TrimSpace(output)
	}
	// The Docker runner combines stdout and stderr. Compose may print a
	// warning about an obsolete version field before its JSON results.
	var payload []byte
	for line := range bytes.SplitSeq(output, []byte{'\n'}) {
		line = bytes.TrimSpace(line)
		if bytes.HasPrefix(line, []byte("WARN[")) ||
			(bytes.HasPrefix(line, []byte(`time="`)) && bytes.Contains(line, []byte(" level=warning "))) {
			continue
		}
		payload = append(append(payload, line...), '\n')
	}
	return bytes.TrimSpace(payload)
}

func (r Rollout) composeRecoveryService(app App, deployment Deployment) string {
	if _, ok := r.Executor.(composeImageInspector); !ok || deployment.PriorDigest == "" ||
		deployment.AppID != app.ID || deployment.AgentID != app.AgentID {
		return ""
	}
	if deployment.Generation != "" && deployment.Generation != app.Generation && deployment.Generation != app.restoredGeneration {
		return ""
	}
	// Previously installed versions used the Compose project name as the
	// candidate identity. Recover those records if the service is unambiguous.
	if deployment.Service == "" && (deployment.Phase != PhaseCleanupPending ||
		(deployment.PendingInstance != "" && deployment.PendingInstance != app.ID)) {
		return ""
	}
	if imageRefName(deployment.Image) != imageRefName(deployment.PriorImage) {
		return ""
	}
	return matchingComposeService(app, deployment.Image, deployment.Service)
}

func matchingComposeService(app App, image, selected string) string {
	var name string
	for _, service := range appServiceImages(app) {
		if imageRefName(service.Image) != imageRefName(image) || (selected != "" && service.Name != selected) {
			continue
		}
		if name != "" {
			return ""
		}
		name = service.Name
	}
	return name
}

func (r Rollout) recoverComposeDeployment(ctx context.Context, app App, record DeploymentRecord, service string) error {
	v := record.Value
	leased, err := r.Store.AcquireLease(ctx, app.ID, record.Version, v, r.now().Add(imageUpdateTimeout+time.Minute))
	if err != nil {
		return ErrReconcilePending
	}
	v = leased.Value
	v.Service = service
	inspector := r.Executor.(composeImageInspector)
	observed, err := inspector.ObserveComposeImage(ctx, app, service)
	if err != nil {
		return r.release(leased, err)
	}
	digest, image, history, available := v.ImageDigest, v.Image, publishedHistory(v), ""
	if actual := imageDigestSuffix(observed); actual == "" || actual != digestCore(v.ImageDigest) ||
		imageRefName(observed) != imageRefName(v.Image) {
		digest, image, history, available = v.PriorDigest, v.PriorImage, cloneRevisions(v.History), v.AvailableDigest
		app.Image = image
		scoped := withImageUpdateServices(context.WithValue(ctx, backgroundImageUpdateKey{}, true), []string{service})
		prior := pinnedRolloutApp(scoped, app, digest)
		if err := r.Executor.Pull(scoped, v.FencingToken, prior); err != nil {
			return r.release(leased, err)
		}
		// Restage the previous definition even if the old container is still
		// running. A failed start can leave the candidate in compose.yaml.
		if _, err := r.Executor.Start(scoped, v.FencingToken, prior); err != nil {
			return r.release(leased, err)
		}
	}
	active := Deployment{
		AppID: app.ID, AgentID: v.AgentID, InstanceID: app.ID, Image: image, RuleRef: v.RuleRef,
		RuleTarget: app.ID, Generation: app.Generation, Phase: PhaseActive, Service: service,
		ImageDigest: digest, AvailableDigest: available, History: history,
	}
	_, err = r.Store.CompareAndSwap(ctx, app.ID, leased.Version, v.FencingToken, active)
	return err
}

func (controller *Controller) scheduleComposeRecovery(app App, deployment Deployment) bool {
	rollout := controller.uiRollout
	if deployment.Phase == "" || deployment.Phase == PhaseActive ||
		rollout.composeRecoveryService(app, deployment) == "" {
		return false
	}
	if deployment.Lease != "" && deployment.LeaseUntil.After(rollout.now()) || controller.imageUpdateRunning(app.ID) {
		return true
	}
	controller.mu.Lock()
	cached := controller.imageCache[app.ID]
	if time.Since(cached.RecoveryAt) < 15*time.Second {
		controller.mu.Unlock()
		return true
	}
	select {
	case controller.imageSlots <- struct{}{}:
		cached.RecoveryAt = time.Now()
		controller.imageCache[app.ID] = cached
	default:
		controller.mu.Unlock()
		return true
	}
	controller.mu.Unlock()
	go func() {
		defer func() { <-controller.imageSlots }()
		unlock := controller.lockImageUpdate(app.ID)
		defer unlock()
		ctx, cancel := context.WithTimeout(context.Background(), imageUpdateTimeout)
		defer cancel()
		live, found := controller.appByID(app.ID)
		if !found || live.Generation != app.Generation || live.Compose != app.Compose || controller.imageUpdateRunning(app.ID) {
			return
		}
		record, exists, err := rollout.Store.Load(ctx, app.ID)
		if err != nil || !exists || record.Value.Phase == PhaseActive ||
			(record.Value.Lease != "" && record.Value.LeaseUntil.After(rollout.now())) {
			return
		}
		if service := rollout.composeRecoveryService(live, record.Value); service != "" {
			if err := rollout.recoverComposeDeployment(ctx, live, record, service); err == nil {
				controller.mu.Lock()
				delete(controller.imageCache, app.ID)
				controller.imageObserveToken[app.ID]++
				controller.imageRefresh[app.ID] = false
				controller.invalidateRuntimeLocked(app.ID)
				controller.mu.Unlock()
			}
		}
	}()
	return true
}
