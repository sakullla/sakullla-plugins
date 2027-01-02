package dockerapp_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	pluginsdk "github.com/sakullla/nginx-reverse-emby/plugin-sdk/go"
	dockerapp "github.com/sakullla/sakullla-plugins/plugins/docker-app"
)

type integrationBackupRuntime struct {
	mu      sync.Mutex
	records []dockerapp.BackupRecord
	runs    int
	deletes []string
}

func (b *integrationBackupRuntime) ListBackups(context.Context) ([]dockerapp.BackupRecord, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return append([]dockerapp.BackupRecord(nil), b.records...), nil
}

func (b *integrationBackupRuntime) GetBackup(_ context.Context, recordID string) (dockerapp.BackupRecord, bool, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	for _, r := range b.records {
		if r.ID == recordID {
			return r, true, nil
		}
	}
	return dockerapp.BackupRecord{}, false, nil
}

func (b *integrationBackupRuntime) RunBackup(_ context.Context, appID string, repo dockerapp.BackupS3Repository, note string) (dockerapp.BackupRecord, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.runs++
	rec := dockerapp.BackupRecord{
		ID:            appID + "-20261217T030000Z.tar.zst",
		AppID:         appID,
		OriginAgentID: "agent-1",
		RepositoryID:  repo.ID,
		ObjectKey:     appID + "-20261217T030000Z.tar.zst",
		Created:       "2026-12-17T03:00:00Z",
		SizeBytes:     2048,
		SHA256:        strings.Repeat("a", 64),
		Note:          note,
	}
	b.records = append([]dockerapp.BackupRecord{rec}, b.records...)
	return rec, nil
}

func (b *integrationBackupRuntime) RestoreBackup(_ context.Context, _ string, targetAgentID, _, generation string, _ dockerapp.BackupSettings) (dockerapp.App, error) {
	return dockerapp.App{
		ID:         "restored-app",
		AgentID:    targetAgentID,
		Generation: generation,
		Compose:    "services:\n  web:\n    image: nginx:1.27.0\n",
	}, nil
}

func (b *integrationBackupRuntime) DeleteBackup(_ context.Context, recordID, _, _ string, _ bool, _ dockerapp.BackupSettings) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.deletes = append(b.deletes, recordID)
	kept := b.records[:0]
	for _, r := range b.records {
		if r.ID != recordID {
			kept = append(kept, r)
		}
	}
	b.records = kept
	return nil
}

func (b *integrationBackupRuntime) TestS3Repository(context.Context, string, dockerapp.BackupS3Repository) error {
	return nil
}

func (b *integrationBackupRuntime) SyncS3Repository(context.Context, string, dockerapp.BackupS3Repository) (dockerapp.BackupSyncResult, error) {
	return dockerapp.BackupSyncResult{}, nil
}

func (b *integrationBackupRuntime) StoreInstanceConfig(context.Context, json.RawMessage) error {
	return nil
}

type integrationInspector struct{}

func (integrationInspector) InspectServiceContainers(context.Context, dockerapp.App, string) (dockerapp.ContainerInspectResult, error) {
	return dockerapp.ContainerInspectResult{
		Supported: true,
		Containers: []dockerapp.ScrubbedContainerInspect{
			{ID: "1234567890abcdef", Name: "media-web-1", Image: "nginx:1.27.0", State: "running", EnvKeys: []string{"TZ"}},
		},
	}, nil
}

func (integrationInspector) InspectContainersByID(context.Context, string, []string) (dockerapp.ContainerInspectResult, error) {
	return dockerapp.ContainerInspectResult{
		Supported: true,
		Containers: []dockerapp.ScrubbedContainerInspect{
			{ID: "1234567890abcdef", Name: "standalone-web", Image: "nginx:1.27.0", State: "running", EnvKeys: []string{"TZ"}},
		},
	}, nil
}

type integrationResources struct{}

func (integrationResources) ObserveNodeResources(context.Context, string) (dockerapp.NodeResourcesSnapshot, error) {
	return dockerapp.NodeResourcesSnapshot{
		AgentID:          "agent-1",
		Supported:        true,
		DetailsSupported: true,
		Images:           []dockerapp.NodeImageItem{{ID: "sha256:1", Repository: "nginx", Tag: "1.27.0"}},
		Volumes:          []dockerapp.NodeVolumeItem{{Name: "vol-a", Driver: "local"}},
		Networks:         []dockerapp.NodeNetworkItem{{ID: "n1", Name: "bridge", Driver: "bridge"}},
	}, nil
}

func (integrationResources) RemoveUnusedImage(_ context.Context, _, imageRef string) (dockerapp.NodeImageRemoveResult, error) {
	return dockerapp.NodeImageRemoveResult{Accepted: true, Supported: true, Image: imageRef}, nil
}

type integrationUnmanaged struct{}

func (integrationUnmanaged) DiscoverUnmanagedContainers(context.Context, string, []string) (dockerapp.UnmanagedDiscoveryResult, error) {
	return dockerapp.UnmanagedDiscoveryResult{
		AgentID:   "agent-1",
		Supported: true,
		Groups: []dockerapp.UnmanagedGroup{
			{
				Key:            "container:1234567890abcdef",
				Kind:           dockerapp.UnmanagedGroupKindStandalone,
				Name:           "standalone-web",
				SuggestedAppID: "standalone-web",
				TotalCount:     1,
				RunningCount:   1,
				PublishedPorts: []uint16{8088},
			},
		},
	}, nil
}

func (integrationUnmanaged) StopContainers(_ context.Context, _ string, ids []string) (dockerapp.ContainerStopResult, error) {
	return dockerapp.ContainerStopResult{Accepted: true, Supported: true, Stopped: ids}, nil
}

func integrationUIRequest(method, target, body string) *http.Request {
	req := httptest.NewRequest(method, target, bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set(pluginsdk.HeaderPluginActor, "panel/admin")
	req.Header.Set(pluginsdk.HeaderPluginOperationKey, "operation/integration-test")
	return req
}

func TestIntegrationAsyncJobsSchedulerAndV050Endpoints(t *testing.T) {
	now := time.Date(2026, 12, 17, 3, 0, 0, 0, time.UTC)
	catalog := dockerapp.NewReportedEngineCatalog()
	catalog.Replace(dockerapp.AgentEngineReport{AgentID: "agent-1", Online: true, Installed: true, Version: "27.1.1"})

	backup := &integrationBackupRuntime{
		records: []dockerapp.BackupRecord{
			{ID: "media-20261215T030000Z.tar.zst", AppID: "media", OriginAgentID: "agent-1", RepositoryID: "primary", ObjectKey: "media-20261215T030000Z.tar.zst", Created: "2026-12-15T03:00:00Z", SizeBytes: 1024, SHA256: strings.Repeat("b", 64)},
			{ID: "media-20261214T030000Z.tar.zst", AppID: "media", OriginAgentID: "agent-1", RepositoryID: "primary", ObjectKey: "media-20261214T030000Z.tar.zst", Created: "2026-12-14T03:00:00Z", SizeBytes: 1024, SHA256: strings.Repeat("c", 64)},
		},
	}

	controller, err := dockerapp.NewController(dockerapp.ControllerConfig{
		PackageDigest:  "pkg",
		ArtifactDigest: "art",
		Admission: dockerapp.TypedHandleAdmissionFunc(func(context.Context, pluginsdk.RPCHandshakeRequest, []dockerapp.App) (dockerapp.PreparedAdmission, error) {
			return dockerapp.PreparedAdmissionFuncs{}, nil
		}),
		UIEngineSource: catalog,
		UIApply:        dockerapp.AppApplyExecutorFunc(func(context.Context, dockerapp.App) error { return nil }),
		UIStart:        dockerapp.StartExecutorFunc(func(context.Context, dockerapp.App) error { return nil }),
		UIStop:         dockerapp.StopExecutorFunc(func(context.Context, dockerapp.App) error { return nil }),
		UIRestart:      dockerapp.RestartExecutorFunc(func(context.Context, dockerapp.App) error { return nil }),
		UIBackup:       backup,
		UIServiceAction: dockerapp.ServiceActionExecutorFunc(func(_ context.Context, _ dockerapp.App, service, action string) (dockerapp.ServiceActionResult, error) {
			return dockerapp.ServiceActionResult{Accepted: true, Supported: true, Action: action, Service: service}, nil
		}),
		UILogOptions: dockerapp.AppLogOptionsReaderFunc(func(_ context.Context, _ dockerapp.App, opts dockerapp.LogReadOptions) (dockerapp.LogReadResult, error) {
			return dockerapp.LogReadResult{Logs: "line-1\n", OptionsSupported: true, Tail: opts.Tail, Since: opts.Since, Timestamps: opts.Timestamps}, nil
		}),
		UINodeStats: dockerapp.NodeStatsObserverFunc(func(_ context.Context, agentID string, _ []dockerapp.App) (dockerapp.NodeStatsSnapshot, error) {
			return dockerapp.NodeStatsSnapshot{AgentID: agentID, Supported: true, Available: true, Apps: map[string]dockerapp.AppStatsSnapshot{}}, nil
		}),
		UIContainerInspect: integrationInspector{},
		UINodeResources:    integrationResources{},
		UIUnmanaged:        integrationUnmanaged{},
		SchedulerNow:       func() time.Time { return now },
	})
	if err != nil {
		t.Fatal(err)
	}
	handshake := pluginsdk.RPCHandshakeRequest{
		ABI: pluginsdk.RPCABIV1, PluginID: dockerapp.PluginID, PluginVersion: dockerapp.PluginVersion,
		PackageDigest: "pkg", ArtifactDigest: "art",
		GrantedScopes: []string{"http.rule", "ui.dynamic", "service.revocable-resource-handle", "storage.read", "storage.write", "runtime.identity", "secret.scoped.read", "secret.scoped.write"},
		Generation:    "gen-1",
	}
	if _, err := controller.Handshake(context.Background(), handshake); err != nil {
		t.Fatal(err)
	}
	initConfig := `{"apps":[],"backup":{"s3_repositories":[{"id":"primary","name":"Main","endpoint":"https://s3.example.test","region":"us-east-1","bucket":"backups","credentials_secret":"{\"ref\":\"secret-1\"}","is_default":true}]}}`
	if resp := controller.Prepare(context.Background(), pluginsdk.LifecycleRequest{Generation: "gen-1", Config: []byte(initConfig)}); resp.Error != nil {
		t.Fatal(resp.Error)
	}
	if resp := controller.Activate(context.Background(), pluginsdk.LifecycleRequest{Generation: "gen-1"}); resp.Error != nil {
		t.Fatal(resp.Error)
	}
	defer func() { _ = controller.Stop(context.Background(), pluginsdk.LifecycleRequest{Generation: "gen-1"}) }()

	// Deploy an app via HTTP API.
	rec := httptest.NewRecorder()
	controller.ServeHTTP(rec, integrationUIRequest(http.MethodPost, "/api/apps", `{"id":"media","agent_id":"agent-1","compose":"services:\n  web:\n    image: nginx:1.27.0\n"}`))
	if rec.Code != http.StatusOK {
		t.Fatalf("deploy status=%d body=%s", rec.Code, rec.Body.String())
	}

	// Configure scheduled backup policy via HTTP API and execute a scheduler tick.
	rec = httptest.NewRecorder()
	controller.ServeHTTP(rec, integrationUIRequest(http.MethodPut, "/api/schedules/backup/default", `{"enabled":true,"cron":"0 3 * * *","repository_id":"primary","keep_last":2,"stop_for_consistency":true}`))
	if rec.Code != http.StatusOK {
		t.Fatalf("schedule save status=%d body=%s", rec.Code, rec.Body.String())
	}

	controller.RunSchedulerTick(context.Background())

	// Poll /api/activities until scheduled backup task completes.
	deadline := time.Now().Add(3 * time.Second)
	var backupSucceeded bool
	for time.Now().Before(deadline) {
		actRec := httptest.NewRecorder()
		controller.ServeHTTP(actRec, integrationUIRequest(http.MethodGet, "/api/activities?source=schedule&kind=backup.run", ""))
		if actRec.Code == http.StatusOK && strings.Contains(actRec.Body.String(), `"status":"succeeded"`) {
			backupSucceeded = true
			break
		}
		time.Sleep(15 * time.Millisecond)
	}
	if !backupSucceeded {
		t.Fatal("scheduled backup did not complete in /api/activities")
	}
	backup.mu.Lock()
	runs, deletes := backup.runs, len(backup.deletes)
	backup.mu.Unlock()
	if runs != 1 || deletes != 1 {
		t.Fatalf("scheduled backup runs=%d deletes=%d, want 1/1", runs, deletes)
	}

	// Verify async manual backup returns 202 and completes via /api/tasks/{id}.
	rec = httptest.NewRecorder()
	controller.ServeHTTP(rec, integrationUIRequest(http.MethodPost, "/api/backup/run", `{"app_id":"media","repository_id":"primary","note":"manual-async"}`))
	if rec.Code != http.StatusAccepted {
		t.Fatalf("async backup status=%d body=%s", rec.Code, rec.Body.String())
	}
	var taskWrap struct {
		Task struct {
			ID string `json:"id"`
		} `json:"task"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &taskWrap); err != nil || taskWrap.Task.ID == "" {
		t.Fatalf("missing task id: %s", rec.Body.String())
	}
	deadline = time.Now().Add(3 * time.Second)
	var polledOK bool
	for time.Now().Before(deadline) {
		poll := httptest.NewRecorder()
		controller.ServeHTTP(poll, integrationUIRequest(http.MethodGet, "/api/tasks/"+taskWrap.Task.ID, ""))
		if poll.Code == http.StatusOK && strings.Contains(poll.Body.String(), `"status":"succeeded"`) {
			polledOK = true
			break
		}
		time.Sleep(15 * time.Millisecond)
	}
	if !polledOK {
		t.Fatal("async backup task did not finish on /api/tasks/{id}")
	}

	// Smoke-verify new REST endpoints end-to-end.
	for _, tc := range []struct {
		method string
		path   string
		body   string
		want   int
	}{
		{http.MethodPost, "/api/apps/media/service-action", `{"service":"web","action":"restart"}`, http.StatusOK},
		{http.MethodGet, "/api/apps/media/inspect?service=web", "", http.StatusOK},
		{http.MethodGet, "/api/apps/stats?agent_id=agent-1", "", http.StatusOK},
		{http.MethodPost, "/api/apps/media/logs", `{"service":"web","tail":100,"since":"10m","timestamps":true}`, http.StatusOK},
		{http.MethodPost, "/api/apps/media/logs", `{"service":"web","tail":-5}`, http.StatusBadRequest},
		{http.MethodPost, "/api/apps/media/restart", `{}`, http.StatusOK},
		{http.MethodPut, "/api/apps/media/meta", `{"display_name":"Media","group":"core","tags":["video"]}`, http.StatusOK},
		{http.MethodGet, "/api/nodes/resources?agent_id=agent-1", "", http.StatusOK},
		{http.MethodPost, "/api/nodes/images/remove", `{"agent_id":"agent-1","image":"nginx:1.27.0"}`, http.StatusOK},
		{http.MethodGet, "/api/nodes/unmanaged?agent_id=agent-1", "", http.StatusOK},
		{http.MethodPost, "/api/nodes/unmanaged/draft", `{"agent_id":"agent-1","container_ids":["1234567890abcdef"]}`, http.StatusOK},
		{http.MethodPost, "/api/nodes/unmanaged/stop", `{"agent_id":"agent-1","container_ids":["1234567890abcdef"],"confirm":true}`, http.StatusOK},
		{http.MethodPost, "/api/templates", `{"id":"web-tpl","name":"Web","compose":"services:\n  web:\n    image: nginx:1.27.0\n"}`, http.StatusOK},
		{http.MethodPost, "/api/automation/check-updates", `{"app_id":"media"}`, http.StatusOK},
	} {
		r := httptest.NewRecorder()
		controller.ServeHTTP(r, integrationUIRequest(tc.method, tc.path, tc.body))
		if r.Code != tc.want {
			t.Fatalf("%s %s status=%d want=%d body=%s", tc.method, tc.path, r.Code, tc.want, r.Body.String())
		}
	}

	// Verify /api/apps/preview detects unmanaged container port conflicts (8088).
	prevRec := httptest.NewRecorder()
	controller.ServeHTTP(prevRec, integrationUIRequest(http.MethodPost, "/api/apps/preview", `{"id":"fresh","agent_id":"agent-1","compose":"services:\n  web:\n    image: nginx:1.27.0\n    ports:\n      - \"8088:80\"\n"}`))
	if prevRec.Code != http.StatusOK || !strings.Contains(prevRec.Body.String(), `"port":8088`) || !strings.Contains(prevRec.Body.String(), `"unmanaged":true`) {
		t.Fatalf("preview unmanaged conflict status=%d body=%s", prevRec.Code, prevRec.Body.String())
	}

	// Verify sync deploy & whole-app restart appear in /api/activities.
	actList := httptest.NewRecorder()
	controller.ServeHTTP(actList, integrationUIRequest(http.MethodGet, "/api/activities", ""))
	if actList.Code != http.StatusOK || !strings.Contains(actList.Body.String(), `"app.deploy"`) || !strings.Contains(actList.Body.String(), `"app.restart"`) {
		t.Fatalf("activities missing sync lifecycle entries: status=%d body=%s", actList.Code, actList.Body.String())
	}

	// Verify async check-updates creates exactly one new automation.check entry (total 2 including sync call above).
	asyncCheck := httptest.NewRecorder()
	controller.ServeHTTP(asyncCheck, integrationUIRequest(http.MethodPost, "/api/automation/check-updates?async=1", `{"app_id":"media"}`))
	if asyncCheck.Code != http.StatusAccepted {
		t.Fatalf("async check-updates status=%d body=%s", asyncCheck.Code, asyncCheck.Body.String())
	}
	var checkTask struct {
		Task struct {
			ID string `json:"id"`
		} `json:"task"`
	}
	if err := json.Unmarshal(asyncCheck.Body.Bytes(), &checkTask); err != nil || checkTask.Task.ID == "" {
		t.Fatalf("missing async check task id: %s", asyncCheck.Body.String())
	}
	deadline = time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		poll := httptest.NewRecorder()
		controller.ServeHTTP(poll, integrationUIRequest(http.MethodGet, "/api/tasks/"+checkTask.Task.ID, ""))
		if poll.Code == http.StatusOK && strings.Contains(poll.Body.String(), `"status":"succeeded"`) {
			break
		}
		time.Sleep(15 * time.Millisecond)
	}
	checkActs := httptest.NewRecorder()
	controller.ServeHTTP(checkActs, integrationUIRequest(http.MethodGet, "/api/activities?kind=automation.check", ""))
	var checkActsBody struct {
		Activities []dockerapp.ActivityRecord `json:"activities"`
	}
	if err := json.Unmarshal(checkActs.Body.Bytes(), &checkActsBody); err != nil || len(checkActsBody.Activities) != 2 {
		t.Fatalf("expected 2 automation.check activities (1 sync + 1 async), got %d: %s", len(checkActsBody.Activities), checkActs.Body.String())
	}
}
