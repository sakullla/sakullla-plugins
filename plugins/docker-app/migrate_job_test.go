package dockerapp

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	pluginsdk "github.com/sakullla/nginx-reverse-emby/plugin-sdk/go"
)

type migrateTestBackupRuntime struct {
	mu          sync.Mutex
	records     []BackupRecord
	failBackup  error
	failRestore error
	blockCh     chan struct{}
	startedCh   chan struct{}
	stopConsist bool
	lastTarget  string
	runCalls    int
	restoreCall int
}

func (m *migrateTestBackupRuntime) ListBackups(context.Context) ([]BackupRecord, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return append([]BackupRecord(nil), m.records...), nil
}

func (m *migrateTestBackupRuntime) GetBackup(_ context.Context, recordID string) (BackupRecord, bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, r := range m.records {
		if r.ID == recordID {
			return r, true, nil
		}
	}
	return BackupRecord{}, false, nil
}

func (m *migrateTestBackupRuntime) RunBackup(ctx context.Context, appID string, repo BackupS3Repository, note string) (BackupRecord, error) {
	return m.RunBackupWithOptions(ctx, appID, repo, note, BackupRunOptions{})
}

func (m *migrateTestBackupRuntime) RunBackupWithOptions(_ context.Context, appID string, repo BackupS3Repository, note string, opts BackupRunOptions) (BackupRecord, error) {
	m.mu.Lock()
	m.runCalls++
	m.stopConsist = opts.StopForConsistency
	blockCh := m.blockCh
	startedCh := m.startedCh
	failErr := m.failBackup
	m.mu.Unlock()

	if startedCh != nil {
		select {
		case <-startedCh:
		default:
			close(startedCh)
		}
	}
	if blockCh != nil {
		<-blockCh
	}
	if opts.OnStage != nil {
		opts.OnStage("packing", 50, "packing")
	}
	if failErr != nil {
		return BackupRecord{}, failErr
	}
	rec := BackupRecord{
		ID:            appID + "-20261220T040000Z.tar.zst",
		AppID:         appID,
		OriginAgentID: "agent-1",
		RepositoryID:  repo.ID,
		ObjectKey:     appID + "-20261220T040000Z.tar.zst",
		Created:       "2026-12-20T04:00:00Z",
		SizeBytes:     4096,
		SHA256:        strings.Repeat("a", 64),
		Note:          note,
	}
	m.mu.Lock()
	m.records = append([]BackupRecord{rec}, m.records...)
	m.mu.Unlock()
	return rec, nil
}

func (m *migrateTestBackupRuntime) RestoreBackup(ctx context.Context, recordID, targetAgentID, confirm, generation string, settings BackupSettings) (App, error) {
	return m.RestoreBackupWithOptions(ctx, recordID, targetAgentID, confirm, generation, settings, BackupRestoreOptions{})
}

func (m *migrateTestBackupRuntime) RestoreBackupWithOptions(_ context.Context, recordID, targetAgentID, _, generation string, _ BackupSettings, opts BackupRestoreOptions) (App, error) {
	m.mu.Lock()
	m.restoreCall++
	m.lastTarget = opts.TargetAppID
	failErr := m.failRestore
	var rec BackupRecord
	for _, r := range m.records {
		if r.ID == recordID {
			rec = r
			break
		}
	}
	m.mu.Unlock()

	if opts.OnStage != nil {
		opts.OnStage("restoring", 50, "restoring")
	}
	if failErr != nil {
		return App{}, failErr
	}
	targetID := strings.TrimSpace(opts.TargetAppID)
	if targetID == "" {
		targetID = rec.AppID
	}
	app := App{
		ID:         targetID,
		AgentID:    targetAgentID,
		Generation: generation,
		Compose:    migrateTestCompose,
	}
	_ = app.bindCompose()
	return app, nil
}

func (m *migrateTestBackupRuntime) DeleteBackup(context.Context, string, string, string, bool, BackupSettings) error {
	return nil
}

func (m *migrateTestBackupRuntime) TestS3Repository(context.Context, string, BackupS3Repository) error {
	return nil
}

func (m *migrateTestBackupRuntime) SyncS3Repository(context.Context, string, BackupS3Repository) (BackupSyncResult, error) {
	return BackupSyncResult{}, nil
}

func (m *migrateTestBackupRuntime) StoreInstanceConfig(context.Context, json.RawMessage) error {
	return nil
}

const migrateTestCompose = `services:
  web:
    image: nginx:1.27.0
    ports:
      - "8080:80"
    volumes:
      - ./data:/data
      - appvol:/var/lib/app
      - /host/abs:/mnt/host
`

type migrateTestHTTPRules struct {
	mu           sync.Mutex
	rulesByAgent map[string][]HostHTTPRule
	ops          []string
	failCreate   error
	failDelete   error
}

func (h *migrateTestHTTPRules) List(_ context.Context, agentID string) ([]HostHTTPRule, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	return append([]HostHTTPRule(nil), h.rulesByAgent[agentID]...), nil
}

func (h *migrateTestHTTPRules) Create(_ context.Context, spec HTTPRuleSpec) (HostHTTPRule, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.ops = append(h.ops, "create:"+spec.AgentID+":"+spec.Domain)
	if h.failCreate != nil {
		return HostHTTPRule{}, h.failCreate
	}
	rule := HostHTTPRule{
		Ref:     "rule-" + spec.AgentID + "-" + spec.Domain,
		Domain:  spec.Domain,
		AppID:   spec.AppID,
		AgentID: spec.AgentID,
		Port:    spec.Port,
		Enabled: true,
	}
	h.rulesByAgent[spec.AgentID] = append(h.rulesByAgent[spec.AgentID], rule)
	return rule, nil
}

func (h *migrateTestHTTPRules) Delete(_ context.Context, agentID, ruleRef string) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.ops = append(h.ops, "delete:"+agentID+":"+ruleRef)
	if h.failDelete != nil {
		return h.failDelete
	}
	kept := h.rulesByAgent[agentID][:0]
	for _, r := range h.rulesByAgent[agentID] {
		if r.Ref != ruleRef {
			kept = append(kept, r)
		}
	}
	h.rulesByAgent[agentID] = kept
	return nil
}

func newMigrateTestController(t *testing.T, backup *migrateTestBackupRuntime, rules *migrateTestHTTPRules, stopped *[]string, removed *[]string) *Controller {
	t.Helper()
	catalog := NewReportedEngineCatalog()
	catalog.Replace(AgentEngineReport{AgentID: "agent-1", Online: true, Installed: true, Version: "27.1.1"})
	catalog.Replace(AgentEngineReport{AgentID: "agent-2", Online: true, Installed: true, Version: "27.1.1"})
	controller, err := NewController(ControllerConfig{
		PackageDigest: "pkg", ArtifactDigest: "art",
		Admission: TypedHandleAdmissionFunc(func(context.Context, pluginsdk.RPCHandshakeRequest, []App) (PreparedAdmission, error) {
			return PreparedAdmissionFuncs{}, nil
		}),
		UIEngineSource:   catalog,
		UIApply:          AppApplyExecutorFunc(func(context.Context, App) error { return nil }),
		UIStart:          StartExecutorFunc(func(context.Context, App) error { return nil }),
		UIStop:           StopExecutorFunc(func(_ context.Context, app App) error { *stopped = append(*stopped, app.AgentID+":"+app.ID); return nil }),
		UIRemove:         AppRemoveExecutorFunc(func(_ context.Context, app App) error { *removed = append(*removed, app.AgentID+":"+app.ID); return nil }),
		UIBackup:         backup,
		UIHTTPRule:       rules,
		UIHTTPRuleList:   rules,
		UIHTTPRuleDelete: rules,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := controller.Handshake(context.Background(), pluginsdk.RPCHandshakeRequest{
		ABI: pluginsdk.RPCABIV1, PluginID: PluginID, PluginVersion: PluginVersion,
		PackageDigest: "pkg", ArtifactDigest: "art",
		GrantedScopes: []string{"http.rule", "ui.dynamic", "service.revocable-resource-handle", "storage.read", "storage.write", "runtime.identity", "secret.scoped.read", "secret.scoped.write"},
		Generation:    "gen-1",
	}); err != nil {
		t.Fatal(err)
	}
	initCfg := `{"apps":[{"id":"media","agent_id":"agent-1","generation":"gen-1","compose":"services:\n  web:\n    image: nginx:1.27.0\n    ports:\n      - \"8080:80\"\n    volumes:\n      - ./data:/data\n      - appvol:/var/lib/app\n      - /host/abs:/mnt/host\n","env":"SECRET_TOKEN=topsecret\n"}],"backup":{"s3_repositories":[{"id":"primary","name":"Main S3","endpoint":"https://s3.example.test","region":"us-east-1","bucket":"backups","credentials_secret":"{\"ref\":\"secret-1\"}","is_default":true}]}}`
	if resp := controller.Prepare(context.Background(), pluginsdk.LifecycleRequest{Generation: "gen-1", Config: []byte(initCfg)}); resp.Error != nil {
		t.Fatal(resp.Error)
	}
	if resp := controller.Activate(context.Background(), pluginsdk.LifecycleRequest{Generation: "gen-1"}); resp.Error != nil {
		t.Fatal(resp.Error)
	}
	t.Cleanup(func() { _ = controller.Stop(context.Background(), pluginsdk.LifecycleRequest{Generation: "gen-1"}) })
	return controller
}

func migrateHTTPRequest(method, target, body string) *http.Request {
	req := httptest.NewRequest(method, target, bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set(appActorHeader, "panel/admin")
	req.Header.Set(appOperationHeader, "op-migrate")
	return req
}

func waitTaskTerminal(t *testing.T, controller *Controller, taskID string) ActivityRecord {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	res, err := controller.asyncJobs.WaitForTask(ctx, taskID)
	if err != nil {
		t.Fatalf("WaitForTask(%s) err = %v", taskID, err)
	}
	return res.Record
}

func TestAppMigratePreview(t *testing.T) {
	backup := &migrateTestBackupRuntime{}
	rules := &migrateTestHTTPRules{
		rulesByAgent: map[string][]HostHTTPRule{
			"agent-1": {{Ref: "r1", Domain: "media.example.com", AppID: "media", AgentID: "agent-1", Port: 8080, Enabled: true}},
		},
	}
	var stopped, removed []string
	controller := newMigrateTestController(t, backup, rules, &stopped, &removed)

	rec := httptest.NewRecorder()
	controller.ServeHTTP(rec, migrateHTTPRequest(http.MethodPost, "/api/apps/media/migrate/preview", `{"target_agent_id":"agent-2","target_app_id":"media-copy"}`))
	if rec.Code != http.StatusOK {
		t.Fatalf("preview status=%d body=%s", rec.Code, rec.Body.String())
	}
	var resp appAPIResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	p := resp.MigrationPreview
	if p == nil || !p.CanMigrate || p.SameAppID || p.TargetAppID != "media-copy" || !p.RepositoryReady || !p.TargetAgentReady {
		t.Fatalf("unexpected preview = %#v", p)
	}
	if p.BackupScope == nil || len(p.BackupScope.SkippedHostBinds) != 1 || len(p.BackupScope.RelativeBinds) != 1 || len(p.BackupScope.NamedVolumes) != 1 {
		t.Fatalf("unexpected backup scope = %#v", p.BackupScope)
	}
	if len(p.HTTPRules) != 1 || p.HTTPRules[0].Domain != "media.example.com" {
		t.Fatalf("unexpected http rules = %#v", p.HTTPRules)
	}

	// Same agent should be blocked in preview.
	recSame := httptest.NewRecorder()
	controller.ServeHTTP(recSame, migrateHTTPRequest(http.MethodPost, "/api/apps/media/migrate/preview", `{"target_agent_id":"agent-1"}`))
	var respSame appAPIResponse
	_ = json.Unmarshal(recSame.Body.Bytes(), &respSame)
	if respSame.MigrationPreview == nil || respSame.MigrationPreview.CanMigrate || len(respSame.MigrationPreview.BlockingReasons) == 0 {
		t.Fatalf("expected same-agent blocking reason, got %#v", respSame.MigrationPreview)
	}
}

func TestAppMigrateSuccessRenamedCreateBeforeDeleteAndDualLock(t *testing.T) {
	blockCh := make(chan struct{})
	startedCh := make(chan struct{})
	backup := &migrateTestBackupRuntime{blockCh: blockCh, startedCh: startedCh}
	rules := &migrateTestHTTPRules{
		rulesByAgent: map[string][]HostHTTPRule{
			"agent-1": {{Ref: "r1", Domain: "media.example.com", AppID: "media", AgentID: "agent-1", Port: 8080, Enabled: true}},
		},
	}
	var stopped, removed []string
	controller := newMigrateTestController(t, backup, rules, &stopped, &removed)

	// Start async migration (renamed target_app_id = media-2).
	rec := httptest.NewRecorder()
	controller.ServeHTTP(rec, migrateHTTPRequest(http.MethodPost, "/api/apps/media/migrate", `{"target_agent_id":"agent-2","target_app_id":"media-2","stop_for_consistency":true,"switch_ingress":true,"stop_source":true}`))
	if rec.Code != http.StatusAccepted {
		t.Fatalf("migrate status=%d body=%s", rec.Code, rec.Body.String())
	}
	var resp appAPIResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil || !resp.Accepted || resp.Task == nil {
		t.Fatalf("unexpected response: %s", rec.Body.String())
	}
	<-startedCh

	// Verify dual lock holds BOTH source ("media") and target ("media-2").
	if !controller.isAppBusy("media") || !controller.isAppBusy("media-2") {
		t.Fatalf("expected both source and target locked: media=%v media-2=%v", controller.isAppBusy("media"), controller.isAppBusy("media-2"))
	}
	// Concurrent mutation on source fails with 409 Conflict.
	conflictRec := httptest.NewRecorder()
	controller.ServeHTTP(conflictRec, migrateHTTPRequest(http.MethodPost, "/api/apps/media/stop", `{}`))
	if conflictRec.Code != http.StatusConflict {
		t.Fatalf("expected 409 on locked source app, got %d", conflictRec.Code)
	}
	// Concurrent deploy targeting media-2 fails with 409 Conflict.
	conflictTarget := httptest.NewRecorder()
	controller.ServeHTTP(conflictTarget, migrateHTTPRequest(http.MethodPost, "/api/apps", `{"id":"media-2","agent_id":"agent-2","compose":"services:\n  web:\n    image: nginx:1.27.0\n"}`))
	if conflictTarget.Code != http.StatusConflict {
		t.Fatalf("expected 409 on locked target app, got %d", conflictTarget.Code)
	}

	// Unblock backup and wait for migration completion.
	close(blockCh)
	done := waitTaskTerminal(t, controller, resp.Task.ID)
	if done.Status != ActivityStatusSucceeded {
		t.Fatalf("migration failed: status=%s err=%q items=%#v", done.Status, done.Error, done.Items)
	}
	if backup.lastTarget != "media-2" || !backup.stopConsist {
		t.Fatalf("backup opts mismatch: target=%q stopConsist=%v", backup.lastTarget, backup.stopConsist)
	}
	// Verify create-on-target strictly preceded delete-on-source.
	wantOps := []string{"create:agent-2:http://media.example.com", "delete:agent-1:r1"}
	if strings.Join(rules.ops, ",") != strings.Join(wantOps, ",") {
		t.Fatalf("http rule ops = %v, want %v", rules.ops, wantOps)
	}
	// Verify source was stopped on agent-1 and NEVER deleted.
	if len(stopped) != 1 || stopped[0] != "agent-1:media" {
		t.Fatalf("stopped = %v, want [agent-1:media]", stopped)
	}
	if len(removed) != 0 {
		t.Fatalf("migration must never delete source app, got removed=%v", removed)
	}
	// Locks must be released.
	if controller.isAppBusy("media") || controller.isAppBusy("media-2") {
		t.Fatalf("locks not released after migration")
	}
	// Both source and renamed target apps exist in controller.
	if _, ok := controller.appByID("media"); !ok {
		t.Fatalf("source app media disappeared")
	}
	migrated, ok := controller.appByID("media-2")
	if !ok || migrated.AgentID != "agent-2" || migrated.Env != "SECRET_TOKEN=topsecret\n" {
		t.Fatalf("migrated app = %#v ok=%v", migrated, ok)
	}
}

func TestAppMigrateFailureSafety(t *testing.T) {
	t.Run("restore failure keeps source app and ingress untouched", func(t *testing.T) {
		backup := &migrateTestBackupRuntime{failRestore: errors.New("backup restore failed: volume could not be restored")}
		rules := &migrateTestHTTPRules{
			rulesByAgent: map[string][]HostHTTPRule{
				"agent-1": {{Ref: "r1", Domain: "media.example.com", AppID: "media", AgentID: "agent-1", Port: 8080, Enabled: true}},
			},
		}
		var stopped, removed []string
		controller := newMigrateTestController(t, backup, rules, &stopped, &removed)

		rec := httptest.NewRecorder()
		controller.ServeHTTP(rec, migrateHTTPRequest(http.MethodPost, "/api/apps/media/migrate", `{"target_agent_id":"agent-2","switch_ingress":true,"stop_source":true}`))
		if rec.Code != http.StatusAccepted {
			t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
		}
		var resp appAPIResponse
		_ = json.Unmarshal(rec.Body.Bytes(), &resp)
		done := waitTaskTerminal(t, controller, resp.Task.ID)
		if done.Status != ActivityStatusFailed {
			t.Fatalf("expected failed migration, got %s", done.Status)
		}
		if len(rules.ops) != 0 {
			t.Fatalf("restore failure must not touch HTTP rules, got %v", rules.ops)
		}
		if len(stopped) != 0 || len(removed) != 0 {
			t.Fatalf("restore failure must not stop/remove source: stopped=%v removed=%v", stopped, removed)
		}
		src, ok := controller.appByID("media")
		if !ok || src.AgentID != "agent-1" {
			t.Fatalf("source app mutated on restore failure: %#v", src)
		}
	})

	t.Run("ingress create failure keeps target running and does not delete source rule or stop source", func(t *testing.T) {
		backup := &migrateTestBackupRuntime{}
		rules := &migrateTestHTTPRules{
			rulesByAgent: map[string][]HostHTTPRule{
				"agent-1": {{Ref: "r1", Domain: "media.example.com", AppID: "media", AgentID: "agent-1", Port: 8080, Enabled: true}},
			},
			failCreate: errors.New("host refused domain"),
		}
		var stopped, removed []string
		controller := newMigrateTestController(t, backup, rules, &stopped, &removed)

		rec := httptest.NewRecorder()
		controller.ServeHTTP(rec, migrateHTTPRequest(http.MethodPost, "/api/apps/media/migrate", `{"target_agent_id":"agent-2","target_app_id":"media-next","switch_ingress":true,"stop_source":true}`))
		if rec.Code != http.StatusAccepted {
			t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
		}
		var resp appAPIResponse
		_ = json.Unmarshal(rec.Body.Bytes(), &resp)
		done := waitTaskTerminal(t, controller, resp.Task.ID)
		if done.Status != ActivityStatusFailed {
			t.Fatalf("expected failed migration on ingress failure, got %s", done.Status)
		}
		// Only attempted create on target; MUST NOT delete source rule r1.
		if len(rules.ops) != 1 || rules.ops[0] != "create:agent-2:http://media.example.com" {
			t.Fatalf("unexpected http rule ops = %v", rules.ops)
		}
		if len(rules.rulesByAgent["agent-1"]) != 1 {
			t.Fatalf("source http rule was removed on failed target create")
		}
		// Must NOT rollback target app or stop/remove source app.
		if _, ok := controller.appByID("media-next"); !ok {
			t.Fatalf("target app was rolled back on ingress failure")
		}
		if len(stopped) != 0 || len(removed) != 0 {
			t.Fatalf("source app must remain running when ingress switch fails: stopped=%v removed=%v", stopped, removed)
		}
	})
}

func TestTryLockAppsLexicographicalOrder(t *testing.T) {
	mgr := newAsyncJobManager(nil, 2, time.Now)
	rel1, ok := mgr.TryLockApps([]string{"beta", "alpha"}, "owner-1")
	if !ok {
		t.Fatalf("expected dual lock acquisition to succeed")
	}
	// Partial conflict on either ID fails cleanly without acquiring remaining ID.
	if _, ok2 := mgr.TryLockApps([]string{"gamma", "alpha"}, "owner-2"); ok2 {
		t.Fatalf("expected conflict on alpha")
	}
	if mgr.IsAppLocked("gamma") {
		t.Fatalf("failed TryLockApps leaked lock on gamma")
	}
	rel1()
	if mgr.IsAppLocked("alpha") || mgr.IsAppLocked("beta") {
		t.Fatalf("locks not released")
	}
}
