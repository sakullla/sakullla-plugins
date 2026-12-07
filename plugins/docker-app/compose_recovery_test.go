package dockerapp

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestScopedComposeDeployPreservesPublishedSibling(t *testing.T) {
	root := t.TempDir()
	const compose = "services:\n  web:\n    image: nginx:latest\n  other:\n    image: postgres:latest\n"
	digest := "sha256:" + strings.Repeat("a", 64)
	prior := pinnedRuntimeApp(App{Image: "postgres:latest", Compose: compose}, digest)
	workspace, err := PrepareAppWorkspace(root, "media", prior.Compose)
	if err != nil {
		t.Fatal(err)
	}
	// Published metadata written by versions before the service-keyed format.
	file := publishedImagesFile(workspace.Dir)
	if err := os.MkdirAll(filepath.Dir(file), 0o700); err != nil {
		t.Fatal(err)
	}
	legacy, _ := json.Marshal(composeImageRefs(prior.Compose))
	if err := os.WriteFile(file, legacy, 0o600); err != nil {
		t.Fatal(err)
	}
	controller := newCallController(t, root, nil, nil)
	controller.deployStarter = func(_ string, _ io.Writer, args ...string) (func() error, func() error, error) {
		want := []string{"compose", "up", "-d", "--no-deps", "--wait", "--pull=never", "web"}
		if !reflect.DeepEqual(args, want) {
			t.Errorf("arguments %v, want %v", args, want)
		}
		return func() error { return nil }, func() error { return nil }, nil
	}
	app := pinnedRolloutApp(withImageUpdateServices(t.Context(), []string{"web"}), App{Image: "nginx:latest", Compose: compose}, digest)
	if _, err := controller.startComposeDeploy(root, composeCallRequest{AppID: "media", Compose: app.Compose, Image: app.Image, Services: []string{"web"}}); err != nil {
		t.Fatal(err)
	}
	controller.deployMu.Lock()
	run := controller.deployRuns["media"]
	controller.deployMu.Unlock()
	if run != nil {
		<-run.finished
	}
	if got := existingWorkspaceImages(root, "media"); len(got) != 2 || !strings.Contains(strings.Join(got, " "), "postgres:latest@"+digest) {
		t.Fatalf("workspace images %v", got)
	}
}

func TestScopedPinnedPullDoesNotRestageWorkspace(t *testing.T) {
	root := t.TempDir()
	const original = "services:\n  web:\n    image: nginx:latest\n"
	workspace, err := PrepareAppWorkspace(root, "media", original)
	if err != nil {
		t.Fatal(err)
	}
	pinned := "nginx:latest@sha256:" + strings.Repeat("a", 64)
	runner := CommandRunnerFunc(func(_ context.Context, dir, name string, args ...string) ([]byte, error) {
		if dir != "" || name != "docker" || len(args) != 3 || args[0] != "image" || args[2] != pinned {
			t.Errorf("unexpected pull command: %s %s %v", dir, name, args)
		}
		if args[1] == "inspect" {
			return nil, errors.New("image not cached")
		}
		if args[1] != "pull" {
			t.Errorf("unexpected pull command: %v", args)
		}
		return nil, errors.New("registry unavailable")
	})
	controller := newCallController(t, root, runner, nil)
	request := composeCallRequest{AppID: "media", Fence: 1, Services: []string{"web"}, Image: pinned, Compose: strings.Replace(original, "nginx:latest", pinned, 1)}
	if _, err := controller.startComposePull(root, request); err != nil {
		t.Fatal(err)
	}
	<-controller.pullJobs[request.AppID].done
	status, err := controller.composePullStatus(request)
	if err != nil || string(status) != `{"finished":true,"failed":true}` {
		t.Fatalf("pull status=%s, error=%v", status, err)
	}
	payload, err := os.ReadFile(workspace.ComposeFile)
	if err != nil || string(payload) != original {
		t.Fatalf("failed pull changed the live Compose file: %s, error=%v", payload, err)
	}
}

func TestHealthyComposeServiceImageRequiresHealthyReplicas(t *testing.T) {
	for _, test := range []struct {
		name, output, want string
	}{
		{"json lines", `{"Service":"web","State":"running","Health":"healthy","Image":"pinned"}` + "\n" +
			`{"Service":"web","State":"running","Image":"pinned"}`, "pinned"},
		{"json array", `[{"Service":"web","State":"running","Image":"pinned"}]`, "pinned"},
		{"compose warning", `time="2026-12-05T00:00:00Z" level=warning msg="version is obsolete"` + "\n" +
			`[{"Service":"web","State":"running","Image":"pinned"}]`, "pinned"},
		{"different replicas", `[{"Service":"web","State":"running","Image":"a"},{"Service":"web","State":"running","Image":"b"}]`, ""},
		{"stopped replica", `[{"Service":"web","State":"running","Image":"pinned"},{"Service":"web","State":"exited","Image":"pinned"}]`, ""},
		{"unhealthy", `[{"Service":"web","State":"running","Health":"unhealthy","Image":"pinned"}]`, ""},
	} {
		t.Run(test.name, func(t *testing.T) {
			got, err := healthyComposeServiceImage([]byte(test.output), "web")
			if err != nil || got != test.want {
				t.Fatalf("image=%q, error=%v", got, err)
			}
		})
	}
}

type composeRecoveryExecutor struct {
	uiTestRollout
	observed string
}

func (executor *composeRecoveryExecutor) ObserveComposeImage(context.Context, App, string) (string, error) {
	return executor.observed, nil
}

func TestExpiredLegacyComposePublicationCompletesFromRunningImage(t *testing.T) {
	old := "sha256:" + strings.Repeat("a", 64)
	newDigest := "sha256:" + strings.Repeat("b", 64)
	app := App{ID: "sample", AgentID: "agent-1", Generation: "generation-1", Image: "example/web:latest", Compose: "services:\n  web:\n    image: example/web:latest\n"}
	store := NewDeploymentStore()
	store.Put(Deployment{
		AppID: app.ID, AgentID: app.AgentID, Image: app.Image, PriorImage: app.Image, Generation: app.Generation,
		PriorGeneration: app.Generation, PendingInstance: app.ID, Phase: PhaseCleanupPending,
		ImageDigest: newDigest, PriorDigest: old, FencingToken: 1,
	})
	executor := &composeRecoveryExecutor{observed: app.Image + "@" + newDigest}
	rollout := Rollout{Store: store, Executor: executor}
	record, _, _ := store.Load(t.Context(), app.ID)
	service := rollout.composeRecoveryService(app, record.Value)
	if service != "web" {
		t.Fatalf("recovery service=%q", service)
	}
	if err := rollout.recoverComposeDeployment(t.Context(), app, record, service); err != nil {
		t.Fatal(err)
	}
	got, _ := store.Get(app.ID)
	if got.Phase != PhaseActive || got.ImageDigest != newDigest || len(got.History) != 1 ||
		got.History[0].ImageDigest != old || got.History[0].Service != "web" || len(executor.calls) != 0 {
		t.Fatalf("deployment=%+v, Docker mutations=%v", got, executor.calls)
	}
}

func TestComposeRecoveryAfterCatalogGenerationRebind(t *testing.T) {
	app := App{ID: "sample", AgentID: "agent-1", Generation: "previous-generation",
		Compose: "services:\n  web:\n    image: example/web:latest\n  helper:\n    image: example/helper:1\n"}
	digest := "sha256:" + strings.Repeat("a", 64)
	executor := &composeRecoveryExecutor{observed: "example/web:latest@" + digest}
	store := NewDeploymentStore()
	pending := Deployment{AppID: app.ID, AgentID: app.AgentID, Generation: app.Generation,
		Phase: PhaseCleanupPending, LastFailure: "failed", PendingInstance: app.ID,
		Image: "example/web:latest", PriorImage: "example/web:latest", ImageDigest: digest, PriorDigest: "sha256:" + strings.Repeat("b", 64)}
	store.Put(pending)
	controller := newUIControllerWithOptions(t, uiControllerOptions{
		appState: &uiMemoryAppState{apps: []App{app}, found: true}, rollout: executor, deployments: store,
	})
	restored := controller.Apps()[0]
	if restored.Generation == app.Generation {
		t.Fatal("expected the restored catalog to be bound to the new generation")
	}
	for _, mutate := range []func(*Deployment){
		func(d *Deployment) { d.Generation = "unrelated" },
		func(d *Deployment) { d.AgentID = "another-node" },
		func(d *Deployment) { d.AppID = "another-project" },
	} {
		other := pending
		mutate(&other)
		if service := controller.uiRollout.composeRecoveryService(restored, other); service != "" {
			t.Fatalf("unrelated record selected service %q", service)
		}
	}
	view := projectAppView(restored, true, pending, "", nil, nil)
	if view.Status != OpsStatusUnhealthy || len(view.Actions) != 1 || view.Actions[0].ID != OpsActionConfigure {
		t.Fatalf("failed release view: status=%q actions=%v", view.Status, view.Actions)
	}
	if err := controller.reconcileAppUpdate(t.Context(), app.ID); err != nil {
		t.Fatal(err)
	}
	active, _ := store.Get(app.ID)
	if active.Phase != PhaseActive || active.Generation != restored.Generation || active.Service != "web" || len(executor.calls) != 0 {
		t.Fatalf("recovered state=%+v Docker calls=%v", active, executor.calls)
	}
}

func TestComposeRollbackUsesHistoryServiceAndItsRunningDigest(t *testing.T) {
	old := "sha256:" + strings.Repeat("a", 64)
	running := "sha256:" + strings.Repeat("b", 64)
	sibling := "sha256:" + strings.Repeat("c", 64)
	app := App{ID: "sample", AgentID: "agent-1", Generation: "generation-1", Image: "example/web:latest",
		Compose: "services:\n  web:\n    image: example/web:latest\n  worker:\n    image: example/worker:latest\n"}
	for _, test := range []struct {
		name, image, digest, service, historyService string
	}{
		{"legacy", app.Image, running, "", ""},
		{"record for sibling", "example/worker:latest", sibling, "worker", "web"},
	} {
		t.Run(test.name, func(t *testing.T) {
			store := NewDeploymentStore()
			store.Put(Deployment{
				AppID: app.ID, AgentID: app.AgentID, Image: test.image, Service: test.service, Generation: app.Generation,
				InstanceID: app.ID, Phase: PhaseActive, ImageDigest: test.digest, FencingToken: 1,
				History: []DeploymentRevision{{InstanceID: app.ID, Image: app.Image, ImageDigest: old, Service: test.historyService}},
			})
			executor := &composeRecoveryExecutor{observed: app.Image + "@" + running}
			rollout := Rollout{Store: store, Executor: executor, Auditor: AuditorFunc(func(AuditRecord) {})}
			if err := rollout.Rollback(t.Context(), app); err != nil {
				t.Fatal(err)
			}
			got, _ := store.Get(app.ID)
			if got.Phase != PhaseActive || got.Service != "web" || got.ImageDigest != old ||
				len(got.History) != 1 || got.History[0].ImageDigest != running ||
				!reflect.DeepEqual(executor.calls, []string{"pull", "start", "ready"}) ||
				!strings.Contains(executor.started[0].Compose, app.Image+"@"+old) || strings.Contains(executor.started[0].Compose, "worker:latest@") {
				t.Fatalf("deployment=%+v, rollout calls=%v, started=%+v", got, executor.calls, executor.started)
			}
		})
	}
}

type registryIsolationObserver struct {
	slow    chan struct{}
	release chan struct{}
}

func (observer registryIsolationObserver) ObserveImage(context.Context, App) (UpdateObservation, error) {
	return UpdateObservation{}, nil
}

func (observer registryIsolationObserver) ListImageTags(ctx context.Context, app App) ([]string, error) {
	if app.Image == "slow.example/example:latest" {
		close(observer.slow)
		select {
		case <-observer.release:
			return nil, errors.New("first registry timed out")
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
	<-observer.slow
	close(observer.release)
	return []string{"2.0.0"}, nil
}

func TestSlowRepositoryDoesNotBlockAnotherServiceCatalog(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), registryLookupTimeout)
	defer cancel()
	observer := registryIsolationObserver{slow: make(chan struct{}), release: make(chan struct{})}
	controller := &Controller{uiImageObserver: observer}
	app := App{ServiceImages: []ServiceImage{
		{Name: "slow", Image: "slow.example/example:latest"},
		{Name: "fast", Image: "example/fast:latest"},
	}}
	tags, _, failed := controller.listAppImageTags(ctx, app)
	if !reflect.DeepEqual(tags["example/fast:latest"], []string{"2.0.0"}) ||
		!reflect.DeepEqual(failed, []string{"slow.example/example:latest"}) {
		t.Fatalf("tags=%v, failed=%v", tags, failed)
	}
}

func TestDecodeComposeContainerStatusesParsesStatusAndExitCode(t *testing.T) {
	t.Parallel()
	ndjson := `WARN[0000] /app/compose.yaml: version is obsolete` + "\n" +
		`{"Service":"web","State":"running","Health":"healthy","Status":"Up 10 minutes (healthy)","ExitCode":0,"Image":"nginx:1.27"}` + "\n" +
		`{"Service":"db","State":"exited","Status":"Exited (137) 5 seconds ago","ExitCode":137,"Image":"postgres:16"}`
	rows, err := decodeComposeContainerStatuses([]byte(ndjson))
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 2 || rows[0].Status != "Up 10 minutes (healthy)" || rows[0].Health != "healthy" ||
		rows[1].State != "exited" || rows[1].ExitCode != 137 || rows[1].Status != "Exited (137) 5 seconds ago" {
		t.Fatalf("rows=%+v", rows)
	}
	empty, err := decodeComposeContainerStatuses([]byte("WARN[0000] only warning\n"))
	if err != nil || len(empty) != 0 {
		t.Fatalf("empty rows=%+v err=%v", empty, err)
	}
}
