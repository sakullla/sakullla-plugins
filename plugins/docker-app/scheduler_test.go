package dockerapp

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	pluginsdk "github.com/sakullla/nginx-reverse-emby/plugin-sdk/go"
)

type recordingEventHostCaller struct {
	mu      sync.Mutex
	payload []HostEventPayload
}

func (c *recordingEventHostCaller) Call(_ context.Context, call pluginsdk.HostRuntimeCall, response any) error {
	if call.Operation != pluginsdk.HostRuntimeEventEmit {
		return nil
	}
	var decoded HostEventPayload
	if err := json.Unmarshal(call.Payload, &decoded); err != nil {
		return err
	}
	c.mu.Lock()
	c.payload = append(c.payload, decoded)
	c.mu.Unlock()
	if response != nil {
		_ = json.Unmarshal([]byte(`{"emitted":true}`), response)
	}
	return nil
}

func (c *recordingEventHostCaller) events() []HostEventPayload {
	c.mu.Lock()
	defer c.mu.Unlock()
	return append([]HostEventPayload(nil), c.payload...)
}

type fakeSchedulerImageObserver struct {
	mu          sync.Mutex
	tagsByImage map[string][]string
}

func (f *fakeSchedulerImageObserver) ObserveImage(context.Context, App) (UpdateObservation, error) {
	return UpdateObservation{}, nil
}

func (f *fakeSchedulerImageObserver) ListImageTags(_ context.Context, app App) ([]string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.tagsByImage[app.Image]...), nil
}

func newSchedulerTestController(t *testing.T, cfg ControllerConfig) *Controller {
	t.Helper()
	if cfg.PackageDigest == "" {
		cfg.PackageDigest = "pkg"
	}
	if cfg.ArtifactDigest == "" {
		cfg.ArtifactDigest = "art"
	}
	if cfg.Admission == nil {
		cfg.Admission = TypedHandleAdmissionFunc(func(context.Context, pluginsdk.RPCHandshakeRequest, []App) (PreparedAdmission, error) {
			return PreparedAdmissionFuncs{}, nil
		})
	}
	controller, err := NewController(cfg)
	if err != nil {
		t.Fatal(err)
	}
	handshake := pluginsdk.RPCHandshakeRequest{
		ABI: pluginsdk.RPCABIV1, PluginID: PluginID, PluginVersion: PluginVersion,
		PackageDigest: cfg.PackageDigest, ArtifactDigest: cfg.ArtifactDigest,
		GrantedScopes: requiredGrants(), Generation: "g1",
	}
	if _, err := controller.Handshake(context.Background(), handshake); err != nil {
		t.Fatal(err)
	}
	if resp := controller.Prepare(context.Background(), pluginsdk.LifecycleRequest{Generation: "g1", Config: []byte(`{"apps":[]}`)}); resp.Error != nil {
		t.Fatal(resp.Error)
	}
	if resp := controller.Activate(context.Background(), pluginsdk.LifecycleRequest{Generation: "g1"}); resp.Error != nil {
		t.Fatal(resp.Error)
	}
	t.Cleanup(func() {
		_ = controller.Stop(context.Background(), pluginsdk.LifecycleRequest{Generation: "g1"})
	})
	return controller
}

func TestSchedulerLifecycleStartsAndCancelsOnStop(t *testing.T) {
	t.Parallel()
	var tickCount atomic.Int32
	catalog := NewReportedEngineCatalog()
	catalog.Replace(AgentEngineReport{AgentID: "agent-1", Online: true, Installed: true, Version: "test"})
	eventHost := &recordingEventHostCaller{}
	emitter := NewHostEventEmitter(eventHost)
	countingSchedules := &countingScheduleBackend{ticks: &tickCount}

	controller := newSchedulerTestController(t, ControllerConfig{
		UIEngineSource:        catalog,
		UIApply:               AppApplyExecutorFunc(func(context.Context, App) error { return nil }),
		UIScheduleState:       countingSchedules,
		UIEventEmitter:        emitter,
		SchedulerInterval:     20 * time.Millisecond,
		SchedulerInitialDelay: 10 * time.Millisecond,
		UIRuntimeObserver: AppRuntimeObserverFunc(func(context.Context, App) (AppRuntimeObservation, error) {
			return AppRuntimeObservation{Services: []ServiceRuntimeStatus{{Service: "web", State: RuntimeStateRunning}}}, nil
		}),
	})
	uiDeployCompose(t, controller, "media", "agent-1", "services:\n  web:\n    image: nginx:1.27.0\n")

	deadline := time.Now().Add(time.Second)
	for tickCount.Load() == 0 && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if tickCount.Load() == 0 {
		t.Fatal("scheduler loop did not execute after Activate")
	}

	if resp := controller.Stop(context.Background(), pluginsdk.LifecycleRequest{Generation: "g1"}); resp.Error != nil {
		t.Fatal(resp.Error)
	}
	time.Sleep(40 * time.Millisecond)
	afterStop := tickCount.Load()
	time.Sleep(80 * time.Millisecond)
	if tickCount.Load() != afterStop {
		t.Fatalf("scheduler kept ticking after Stop: before=%d after=%d", afterStop, tickCount.Load())
	}
}

type countingScheduleBackend struct {
	memoryScheduleSnapshotStore
	ticks *atomic.Int32
}

func (c *countingScheduleBackend) LoadSchedules(ctx context.Context) (ScheduleState, bool, error) {
	if c.ticks != nil {
		c.ticks.Add(1)
	}
	return c.memoryScheduleSnapshotStore.LoadSchedules(ctx)
}

func TestSchedulerBackupDueStopForConsistencyRetentionAndSkip(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 12, 17, 3, 0, 0, 0, time.UTC)
	var stopCount, startCount atomic.Int32
	backup := &recordingBackupRuntime{
		records: []BackupRecord{
			{ID: "media-20261215T030000Z.tar.zst", AppID: "media", OriginAgentID: "agent-1", RepositoryID: "primary", ObjectKey: "media-20261215T030000Z.tar.zst", Created: "2026-12-15T03:00:00Z", SizeBytes: 100, SHA256: backupRunTestSHA256},
			{ID: "media-20261214T030000Z.tar.zst", AppID: "media", OriginAgentID: "agent-1", RepositoryID: "primary", ObjectKey: "media-20261214T030000Z.tar.zst", Created: "2026-12-14T03:00:00Z", SizeBytes: 100, SHA256: backupRunTestSHA256},
		},
	}
	catalog := NewReportedEngineCatalog()
	catalog.Replace(AgentEngineReport{AgentID: "agent-1", Online: true, Installed: true, Version: "test"})
	catalog.Replace(AgentEngineReport{AgentID: "agent-offline", Online: false, Installed: true, Version: "test"})

	controller := newSchedulerTestController(t, ControllerConfig{
		UIEngineSource: catalog,
		UIApply:        AppApplyExecutorFunc(func(context.Context, App) error { return nil }),
		UIStop:         StopExecutorFunc(func(context.Context, App) error { stopCount.Add(1); return nil }),
		UIStart:        StartExecutorFunc(func(context.Context, App) error { startCount.Add(1); return nil }),
		UIBackup:       backup,
		SchedulerNow:   func() time.Time { return now },
	})
	uiDeployCompose(t, controller, "media", "agent-1", "services:\n  web:\n    image: nginx:1.27.0\n")
	// Add a second app bound to an offline agent to verify skip recording.
	controller.mu.Lock()
	controller.apps = append(controller.apps, App{
		ID: "offline-app", AgentID: "agent-offline", Generation: "g1",
		Compose: "services:\n  web:\n    image: nginx:1.27.0\n",
	})
	controller.mu.Unlock()
	controller.setBackupSettings(backupRunTestSettings())

	if _, err := controller.scheduleStore.SetBackupDefault(context.Background(), BackupSchedulePolicy{
		Enabled:            true,
		Cron:               "0 3 * * *",
		RepositoryID:       "primary",
		KeepLast:           2,
		StopForConsistency: true,
	}); err != nil {
		t.Fatal(err)
	}

	controller.RunSchedulerTick(context.Background())

	// Wait for the scheduled async backup task for "media" to finish.
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		_, active, _ := controller.asyncJobs.ListActivities(context.Background(), ActivityFilter{})
		if len(active) == 0 {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}

	if stopCount.Load() != 1 || startCount.Load() != 1 {
		t.Fatalf("stop-for-consistency calls: stop=%d start=%d, want 1/1", stopCount.Load(), startCount.Load())
	}
	if len(backup.runCalls) != 1 || backup.runCalls[0].AppID != "media" {
		t.Fatalf("backup runs = %#v, want 1 run for media", backup.runCalls)
	}
	// With 2 pre-existing records + 1 newly created (3 total) and KeepLast=2, 1 oldest must be pruned.
	if len(backup.deletes) != 1 {
		t.Fatalf("retention deletes = %#v, want 1 expired record pruned", backup.deletes)
	}
	// Offline app must have a skipped activity record.
	acts, _, err := controller.asyncJobs.ListActivities(context.Background(), ActivityFilter{AppID: "offline-app", Source: ActivitySourceSchedule})
	if err != nil || len(acts) != 1 || acts[0].Status != ActivityStatusSkipped {
		t.Fatalf("offline-app activities = %#v err=%v, want 1 skipped", acts, err)
	}
}

func TestSchedulerBackupFailureEmitsHostEvent(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 12, 17, 4, 0, 0, 0, time.UTC)
	backup := &recordingBackupRuntime{fail: errors.New("s3 upload timed out")}
	catalog := NewReportedEngineCatalog()
	catalog.Replace(AgentEngineReport{AgentID: "agent-1", Online: true, Installed: true, Version: "test"})
	eventHost := &recordingEventHostCaller{}

	controller := newSchedulerTestController(t, ControllerConfig{
		UIEngineSource: catalog,
		UIApply:        AppApplyExecutorFunc(func(context.Context, App) error { return nil }),
		UIBackup:       backup,
		UIEventEmitter: NewHostEventEmitter(eventHost),
		SchedulerNow:   func() time.Time { return now },
	})
	uiDeployCompose(t, controller, "media", "agent-1", "services:\n  web:\n    image: nginx:1.27.0\n")
	controller.setBackupSettings(backupRunTestSettings())
	if _, err := controller.scheduleStore.SetBackupDefault(context.Background(), BackupSchedulePolicy{
		Enabled: true, Cron: "0 4 * * *", RepositoryID: "primary", KeepLast: 3,
	}); err != nil {
		t.Fatal(err)
	}

	controller.RunSchedulerTick(context.Background())

	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if len(eventHost.events()) > 0 {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	events := eventHost.events()
	if len(events) != 1 || events[0].Action != EventActionScheduledBackupFailed || events[0].Result != HostEventResultFailure {
		t.Fatalf("scheduled backup failure events = %#v", events)
	}
}

func TestSchedulerAutoUpdateWindowDelayGuardRiskAndMajorSkip(t *testing.T) {
	t.Parallel()
	currentTime := time.Date(2026, 12, 17, 1, 0, 0, 0, time.UTC) // Outside 02:00-04:00 window
	var appliedApps []string
	var applyMu sync.Mutex
	catalog := NewReportedEngineCatalog()
	catalog.Replace(AgentEngineReport{AgentID: "agent-1", Online: true, Installed: true, Version: "test"})
	imgObserver := &fakeSchedulerImageObserver{
		tagsByImage: map[string][]string{
			"nginx:1.27.0":  {"1.27.0", "1.27.2", "2.0.0"},
			"redis:7.2.0":   {"7.2.0", "8.0.0"},
			"alpine:3.19.0": {"3.19.0", "3.19.1"},
		},
	}

	controller := newSchedulerTestController(t, ControllerConfig{
		UIEngineSource:  catalog,
		UIImageObserver: imgObserver,
		UIApply: AppApplyExecutorFunc(func(_ context.Context, app App) error {
			applyMu.Lock()
			appliedApps = append(appliedApps, app.ID+":"+app.Image)
			applyMu.Unlock()
			return nil
		}),
		SchedulerNow: func() time.Time { return currentTime },
	})

	// 1. Safe app with auto_update=true (has safe 1.27.2 and major 2.0.0 -> must pick 1.27.2, skip 2.0.0).
	uiDeployCompose(t, controller, "safe-app", "agent-1", "services:\n  web:\n    image: nginx:1.27.0\n")
	// 2. Major-only app (only 8.0.0 available -> must be skipped).
	uiDeployCompose(t, controller, "major-app", "agent-1", "services:\n  cache:\n    image: redis:7.2.0\n")
	applyMu.Lock()
	appliedApps = nil
	applyMu.Unlock()
	// 3. Privileged high-risk app -> must be skipped by unattended auto-update.
	autoTrue := true
	controller.mu.Lock()
	for i := range controller.apps {
		controller.apps[i].AutoUpdate = &autoTrue
	}
	risky := App{
		ID: "risky-app", AgentID: "agent-1", Generation: "g1", AutoUpdate: &autoTrue,
		Compose: "services:\n  tool:\n    image: alpine:3.19.0\n    privileged: true\n",
	}
	_ = risky.bindCompose()
	controller.apps = append(controller.apps, risky)
	controller.mu.Unlock()

	if _, err := controller.scheduleStore.SetAutoUpdatePolicy(context.Background(), AutoUpdateSchedulePolicy{
		Enabled:       true,
		IntervalHours: 1,
		WindowStart:   "02:00",
		WindowEnd:     "04:00",
		DelayHours:    24,
	}); err != nil {
		t.Fatal(err)
	}

	// Tick 1 at 01:00 -> outside maintenance window -> nothing checked or applied.
	controller.RunSchedulerTick(context.Background())
	if len(appliedApps) != 0 {
		t.Fatalf("applied outside maintenance window: %v", appliedApps)
	}

	// Tick 2 at 02:30 -> inside window, first observation of 1.27.2 -> delayed by 24h guard!
	currentTime = time.Date(2026, 12, 17, 2, 30, 0, 0, time.UTC)
	controller.RunSchedulerTick(context.Background())
	if len(appliedApps) != 0 {
		t.Fatalf("applied before delay_hours elapsed: %v", appliedApps)
	}

	// Tick 3 at next day 03:00 (24.5h later, inside window) -> safe-app updates to 1.27.2;
	// major-app and risky-app stay skipped!
	currentTime = time.Date(2026, 12, 18, 3, 0, 0, 0, time.UTC)
	controller.RunSchedulerTick(context.Background())

	applyMu.Lock()
	got := append([]string(nil), appliedApps...)
	applyMu.Unlock()
	if len(got) != 1 || got[0] != "safe-app:nginx:1.27.2" {
		t.Fatalf("auto-update applied = %v, want [safe-app:nginx:1.27.2]", got)
	}
	if updated, ok := controller.appByID("safe-app"); !ok || !strings.Contains(updated.Compose, "nginx:1.27.2") {
		t.Fatalf("safe-app compose not updated: %#v", updated)
	}
}

func TestSchedulerAutoUpdatePreBackupFailureAbortsAndEmitsEvent(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 12, 17, 3, 0, 0, 0, time.UTC)
	var applyCalled atomic.Int32
	catalog := NewReportedEngineCatalog()
	catalog.Replace(AgentEngineReport{AgentID: "agent-1", Online: true, Installed: true, Version: "test"})
	imgObserver := &fakeSchedulerImageObserver{
		tagsByImage: map[string][]string{"nginx:1.27.0": {"1.27.0", "1.27.1"}},
	}
	backup := &recordingBackupRuntime{fail: errors.New("s3 bucket unreachable")}
	eventHost := &recordingEventHostCaller{}

	controller := newSchedulerTestController(t, ControllerConfig{
		UIEngineSource:  catalog,
		UIImageObserver: imgObserver,
		UIBackup:        backup,
		UIEventEmitter:  NewHostEventEmitter(eventHost),
		UIApply: AppApplyExecutorFunc(func(context.Context, App) error {
			applyCalled.Add(1)
			return nil
		}),
		SchedulerNow: func() time.Time { return now },
	})
	uiDeployCompose(t, controller, "media", "agent-1", "services:\n  web:\n    image: nginx:1.27.0\n")
	applyCalled.Store(0) // reset after initial deploy
	autoTrue := true
	controller.mu.Lock()
	controller.apps[0].AutoUpdate = &autoTrue
	controller.mu.Unlock()
	controller.setBackupSettings(backupRunTestSettings())

	if _, err := controller.scheduleStore.SetAutoUpdatePolicy(context.Background(), AutoUpdateSchedulePolicy{
		Enabled:            true,
		IntervalHours:      1,
		DelayHours:         0,
		BackupBeforeUpdate: true,
	}); err != nil {
		t.Fatal(err)
	}

	controller.RunSchedulerTick(context.Background())

	if applyCalled.Load() != 0 {
		t.Fatalf("auto-update proceeded despite pre-backup failure: applyCalled=%d", applyCalled.Load())
	}
	events := eventHost.events()
	if len(events) != 1 || events[0].Action != EventActionAutoUpdateFailed {
		t.Fatalf("auto-update failure events = %#v", events)
	}
}

func TestSchedulerRuntimeAnomalyTransitionDebouncedEvent(t *testing.T) {
	t.Parallel()
	currentTime := time.Date(2026, 12, 17, 10, 0, 0, 0, time.UTC)
	state := RuntimeStateRunning
	var stateMu sync.Mutex
	catalog := NewReportedEngineCatalog()
	catalog.Replace(AgentEngineReport{AgentID: "agent-1", Online: true, Installed: true, Version: "test"})
	eventHost := &recordingEventHostCaller{}
	emitter := NewHostEventEmitter(eventHost)
	emitter.now = func() time.Time { return currentTime }

	controller := newSchedulerTestController(t, ControllerConfig{
		UIEngineSource: catalog,
		UIApply:        AppApplyExecutorFunc(func(context.Context, App) error { return nil }),
		UIEventEmitter: emitter,
		SchedulerNow:   func() time.Time { return currentTime },
		UIRuntimeObserver: AppRuntimeObserverFunc(func(context.Context, App) (AppRuntimeObservation, error) {
			stateMu.Lock()
			s := state
			stateMu.Unlock()
			return AppRuntimeObservation{
				Services: []ServiceRuntimeStatus{{Service: "web", State: s, Status: s}},
			}, nil
		}),
	})
	controller.runtimeNow = func() time.Time { return currentTime }
	uiDeployCompose(t, controller, "media", "agent-1", "services:\n  web:\n    image: nginx:1.27.0\n")

	// Observation 1: running -> baseline established, no anomaly emitted.
	controller.RunSchedulerTick(context.Background())
	if len(eventHost.events()) != 0 {
		t.Fatalf("unexpected event on healthy baseline: %#v", eventHost.events())
	}

	// Observation 2 (+2m, expired runtime cache): transition running -> unhealthy -> emits 1 event.
	currentTime = currentTime.Add(2 * time.Minute)
	stateMu.Lock()
	state = RuntimeStateUnhealthy
	stateMu.Unlock()
	controller.RunSchedulerTick(context.Background())
	if len(eventHost.events()) != 1 || eventHost.events()[0].Action != EventActionContainerAnomaly {
		t.Fatalf("expected 1 anomaly event, got %#v", eventHost.events())
	}

	// Observation 3 (+4m, back to running then +6m unhealthy again within 15m debounce) -> suppressed!
	currentTime = currentTime.Add(2 * time.Minute)
	stateMu.Lock()
	state = RuntimeStateRunning
	stateMu.Unlock()
	controller.RunSchedulerTick(context.Background())
	currentTime = currentTime.Add(2 * time.Minute)
	stateMu.Lock()
	state = RuntimeStateExited
	stateMu.Unlock()
	controller.RunSchedulerTick(context.Background())
	if len(eventHost.events()) != 1 {
		t.Fatalf("expected debounce to suppress duplicate anomaly within 15m, got %d", len(eventHost.events()))
	}
}
