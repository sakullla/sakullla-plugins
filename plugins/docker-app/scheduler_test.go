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
		t.Fatalf("debounced anomaly emitted duplicate event: %#v", eventHost.events())
	}
}

type fakeDigestSchedulerImageObserver struct {
	mu          sync.Mutex
	tagsByImage map[string][]string
	digestByApp map[string]UpdateObservation
}

func (f *fakeDigestSchedulerImageObserver) ObserveImage(_ context.Context, app App) (UpdateObservation, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if obs, ok := f.digestByApp[app.Image]; ok {
		return obs, nil
	}
	return UpdateObservation{LatestDigest: "sha256:newdigest"}, nil
}

func (f *fakeDigestSchedulerImageObserver) ListImageTags(_ context.Context, app App) ([]string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.tagsByImage[app.Image]...), nil
}

func TestSchedulerAutoUpdateFloatingTagHighRiskSkippedAndRecorded(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 12, 17, 3, 0, 0, 0, time.UTC)
	rolloutStub := &uiTestRollout{}
	catalog := NewReportedEngineCatalog()
	catalog.Replace(AgentEngineReport{AgentID: "agent-1", Online: true, Installed: true, Version: "test"})

	imgObserver := &fakeDigestSchedulerImageObserver{
		digestByApp: map[string]UpdateObservation{
			"nginx:latest": {
				CurrentDigest: "sha256:olddigest",
				LatestDigest:  "sha256:newdigest",
			},
		},
	}
	controller := newSchedulerTestController(t, ControllerConfig{
		UIEngineSource:    catalog,
		UIImageObserver:   imgObserver,
		UIRolloutExecutor: rolloutStub,
		SchedulerNow:      func() time.Time { return now },
	})
	autoTrue := true
	riskyFloating := App{
		ID:         "risky-latest",
		AgentID:    "agent-1",
		Generation: "g1",
		AutoUpdate: &autoTrue,
		Compose:    "services:\n  web:\n    image: nginx:latest\n    privileged: true\n",
	}
	if err := riskyFloating.bindCompose(); err != nil {
		t.Fatal(err)
	}
	controller.mu.Lock()
	controller.apps = append(controller.apps, riskyFloating)
	controller.mu.Unlock()

	if _, err := controller.scheduleStore.SetAutoUpdatePolicy(context.Background(), AutoUpdateSchedulePolicy{
		Enabled:       true,
		IntervalHours: 1,
		DelayHours:    0,
	}); err != nil {
		t.Fatal(err)
	}

	controller.RunSchedulerTick(context.Background())

	if len(rolloutStub.calls) != 0 {
		t.Fatalf("high-risk floating-tag app was auto-updated unattended: rolloutCalls=%v", rolloutStub.calls)
	}
	acts, _, err := controller.asyncJobs.ListActivities(context.Background(), ActivityFilter{
		Kind:   TaskKindAutoUpdate,
		Source: ActivitySourceSchedule,
		AppID:  "risky-latest",
		Status: ActivityStatusSkipped,
	})
	if err != nil || len(acts) != 1 {
		t.Fatalf("expected 1 skipped auto.update activity for risky-latest, got acts=%#v err=%v", acts, err)
	}
	if !strings.Contains(acts[0].Summary, "高风险") {
		t.Fatalf("expected high-risk skip reason in summary, got %+v", acts[0])
	}
}

func TestSchedulerAutoUpdateSkipsRecordActivityForBusyOfflineMajorAndDelay(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 12, 17, 3, 0, 0, 0, time.UTC)
	catalog := NewReportedEngineCatalog()
	catalog.Replace(AgentEngineReport{AgentID: "agent-1", Online: true, Installed: true, Version: "test"})
	catalog.Replace(AgentEngineReport{AgentID: "agent-offline", Online: false, Installed: true, Version: "test"})

	imgObserver := &fakeSchedulerImageObserver{
		tagsByImage: map[string][]string{
			"redis:7.2.0":  {"7.2.0", "8.0.0"},
			"nginx:1.27.0": {"1.27.0", "1.27.1"},
		},
	}
	controller := newSchedulerTestController(t, ControllerConfig{
		UIEngineSource:  catalog,
		UIImageObserver: imgObserver,
		UIApply:         AppApplyExecutorFunc(func(context.Context, App) error { return nil }),
		SchedulerNow:    func() time.Time { return now },
	})
	autoTrue := true
	makeApp := func(id, agentID, image string) App {
		a := App{
			ID: id, AgentID: agentID, Generation: "g1", AutoUpdate: &autoTrue,
			Compose: "services:\n  web:\n    image: " + image + "\n",
		}
		if err := a.bindCompose(); err != nil {
			t.Fatal(err)
		}
		return a
	}
	controller.mu.Lock()
	controller.apps = []App{
		makeApp("busy-app", "agent-1", "nginx:1.27.0"),
		makeApp("offline-app", "agent-offline", "nginx:1.27.0"),
		makeApp("major-app", "agent-1", "redis:7.2.0"),
		makeApp("delay-app", "agent-1", "nginx:1.27.0"),
	}
	controller.mu.Unlock()

	releaseBusy, locked := controller.asyncJobs.TryLockApp("busy-app", "test-holder")
	if !locked {
		t.Fatal("failed to lock busy-app")
	}
	defer releaseBusy()

	if _, err := controller.scheduleStore.SetAutoUpdatePolicy(context.Background(), AutoUpdateSchedulePolicy{
		Enabled:       true,
		IntervalHours: 1,
		DelayHours:    24,
	}); err != nil {
		t.Fatal(err)
	}

	controller.RunSchedulerTick(context.Background())

	for _, appID := range []string{"busy-app", "offline-app", "major-app", "delay-app"} {
		acts, _, err := controller.asyncJobs.ListActivities(context.Background(), ActivityFilter{
			Kind:   TaskKindAutoUpdate,
			Source: ActivitySourceSchedule,
			AppID:  appID,
			Status: ActivityStatusSkipped,
		})
		if err != nil || len(acts) != 1 {
			t.Fatalf("app %s expected 1 skipped auto.update activity, got acts=%#v err=%v", appID, acts, err)
		}
		if strings.Contains(acts[0].Summary, "major_version_bump") || strings.Contains(acts[0].Summary, "delay_guard_") {
			t.Fatalf("app %s summary leaked raw English skip token: %q", appID, acts[0].Summary)
		}
	}
}

type pruneFailingBackupRuntime struct {
	mu           sync.Mutex
	records      []BackupRecord
	listErr      error
	failDeleteID string
	deleted      []string
}

func (b *pruneFailingBackupRuntime) ListBackups(context.Context) ([]BackupRecord, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.listErr != nil {
		return nil, b.listErr
	}
	return append([]BackupRecord(nil), b.records...), nil
}

func (b *pruneFailingBackupRuntime) GetBackup(context.Context, string) (BackupRecord, bool, error) {
	return BackupRecord{}, false, nil
}

func (b *pruneFailingBackupRuntime) RunBackup(_ context.Context, appID string, repo BackupS3Repository, note string) (BackupRecord, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	rec := BackupRecord{
		ID:            appID + "-20261217T030000Z.tar.zst",
		AppID:         appID,
		OriginAgentID: "agent-1",
		RepositoryID:  repo.ID,
		ObjectKey:     appID + "-20261217T030000Z.tar.zst",
		Created:       "2026-12-17T03:00:00Z",
		SizeBytes:     512,
		SHA256:        backupRunTestSHA256,
		Note:          note,
	}
	b.records = append([]BackupRecord{rec}, b.records...)
	return rec, nil
}

func (b *pruneFailingBackupRuntime) RestoreBackup(context.Context, string, string, string, string, BackupSettings) (App, error) {
	return App{}, nil
}

func (b *pruneFailingBackupRuntime) DeleteBackup(_ context.Context, recordID, _, _ string, _ bool, _ BackupSettings) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if recordID == b.failDeleteID {
		return errors.New("s3 delete failed secret=my-s3-secret")
	}
	b.deleted = append(b.deleted, recordID)
	return nil
}

func (b *pruneFailingBackupRuntime) TestS3Repository(context.Context, string, BackupS3Repository) error {
	return nil
}

func (b *pruneFailingBackupRuntime) SyncS3Repository(context.Context, string, BackupS3Repository) (BackupSyncResult, error) {
	return BackupSyncResult{}, nil
}

func (b *pruneFailingBackupRuntime) StoreInstanceConfig(context.Context, json.RawMessage) error {
	return nil
}

func TestSchedulerBackupRetentionPruneFailureRecordsActivityPreservesSummaryAndEmitsEvent(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 12, 17, 3, 0, 0, 0, time.UTC)
	catalog := NewReportedEngineCatalog()
	catalog.Replace(AgentEngineReport{AgentID: "agent-1", Online: true, Installed: true, Version: "test"})
	eventHost := &recordingEventHostCaller{}
	backup := &pruneFailingBackupRuntime{
		records: []BackupRecord{
			{ID: "media-20261216T030000Z.tar.zst", AppID: "media", OriginAgentID: "agent-1", RepositoryID: "primary", ObjectKey: "k2", Created: "2026-12-16T03:00:00Z", SizeBytes: 100, SHA256: backupRunTestSHA256},
			{ID: "media-20261215T030000Z.tar.zst", AppID: "media", OriginAgentID: "agent-1", RepositoryID: "primary", ObjectKey: "k1", Created: "2026-12-15T03:00:00Z", SizeBytes: 100, SHA256: backupRunTestSHA256},
		},
		failDeleteID: "media-20261216T030000Z.tar.zst",
	}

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
		Enabled:      true,
		Cron:         "0 3 * * *",
		RepositoryID: "primary",
		KeepLast:     1,
	}); err != nil {
		t.Fatal(err)
	}

	controller.RunSchedulerTick(context.Background())

	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		_, active, _ := controller.asyncJobs.ListActivities(context.Background(), ActivityFilter{})
		if len(active) == 0 {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}

	// Backup run completes as succeeded while preserving deleted + failed prune summary.
	runActs, _, err := controller.asyncJobs.ListActivities(context.Background(), ActivityFilter{Kind: TaskKindBackupRun, AppID: "media"})
	if err != nil || len(runActs) != 1 || runActs[0].Status != ActivityStatusSucceeded {
		t.Fatalf("backup.run activities = %#v err=%v", runActs, err)
	}
	if !strings.Contains(runActs[0].Summary, "已清理 1 份过期快照") || !strings.Contains(runActs[0].Summary, "1 份清理失败") {
		t.Fatalf("completion summary lost prune details: %q", runActs[0].Summary)
	}

	// Failed prune activity must be recorded with redacted error.
	pruneActs, _, err := controller.asyncJobs.ListActivities(context.Background(), ActivityFilter{Kind: TaskKindBackupPrune, AppID: "media"})
	if err != nil || len(pruneActs) != 1 || pruneActs[0].Status != ActivityStatusFailed {
		t.Fatalf("backup.prune activities = %#v err=%v", pruneActs, err)
	}
	if !strings.Contains(pruneActs[0].Error, "media-20261216T030000Z.tar.zst") {
		t.Fatalf("prune activity missing failed snapshot id: %+v", pruneActs[0])
	}

	// Host event emitter must receive a redacted failure alert.
	events := eventHost.events()
	if len(events) != 1 || events[0].Action != EventActionScheduledBackupFailed || events[0].Result != HostEventResultFailure {
		t.Fatalf("prune failure events = %#v", events)
	}
	if strings.Contains(string(events[0].Metadata), "my-s3-secret") {
		t.Fatalf("secret leaked in prune failure event metadata: %s", string(events[0].Metadata))
	}
	if !strings.Contains(string(events[0].Metadata), "retention-prune") {
		t.Fatalf("prune failure event missing stage=retention-prune: %s", string(events[0].Metadata))
	}
}

func TestSchedulerStopForConsistencyInvalidatesRuntimeAndStatsCaches(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 12, 17, 3, 0, 0, 0, time.UTC)
	var runtimeCalls, statsCalls atomic.Int32
	catalog := NewReportedEngineCatalog()
	catalog.Replace(AgentEngineReport{AgentID: "agent-1", Online: true, Installed: true, Version: "test"})
	backup := &recordingBackupRuntime{}

	controller := newSchedulerTestController(t, ControllerConfig{
		UIEngineSource: catalog,
		UIApply:        AppApplyExecutorFunc(func(context.Context, App) error { return nil }),
		UIStop:         StopExecutorFunc(func(context.Context, App) error { return nil }),
		UIStart:        StartExecutorFunc(func(context.Context, App) error { return nil }),
		UIBackup:       backup,
		UIRuntimeObserver: AppRuntimeObserverFunc(func(context.Context, App) (AppRuntimeObservation, error) {
			runtimeCalls.Add(1)
			return AppRuntimeObservation{Services: []ServiceRuntimeStatus{{Service: "web", State: RuntimeStateRunning}}}, nil
		}),
		UINodeStats: NodeStatsObserverFunc(func(_ context.Context, agentID string, _ []App) (NodeStatsSnapshot, error) {
			statsCalls.Add(1)
			return NodeStatsSnapshot{AgentID: agentID, Supported: true, Available: true, Apps: map[string]AppStatsSnapshot{}}, nil
		}),
		SchedulerNow: func() time.Time { return now },
	})
	controller.runtimeNow = func() time.Time { return now }
	uiDeployCompose(t, controller, "media", "agent-1", "services:\n  web:\n    image: nginx:1.27.0\n")
	controller.setBackupSettings(backupRunTestSettings())

	app, ok := controller.appByID("media")
	if !ok {
		t.Fatal("media app missing")
	}
	// Prime runtime and stats caches.
	_ = controller.observeSingleAppRuntime(context.Background(), app, false)
	if _, err := controller.ObserveNodeStatsCached(context.Background(), controller.uiNodeStats, "agent-1", []App{app}, false); err != nil {
		t.Fatal(err)
	}
	beforeRuntime, beforeStats := runtimeCalls.Load(), statsCalls.Load()
	if beforeRuntime < 1 || beforeStats < 1 {
		t.Fatalf("expected caches primed, runtime=%d stats=%d", beforeRuntime, beforeStats)
	}

	// Execute stop-for-consistency backup.
	repo, err := controller.BackupSettingsSnapshot().ResolveRepository("primary")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := controller.executeBackupWithOptions(context.Background(), app, repo, "consistency", BackupRunOptions{StopForConsistency: true}); err != nil {
		t.Fatal(err)
	}

	// Next non-forced reads must miss cache and re-probe observers!
	_ = controller.observeSingleAppRuntime(context.Background(), app, false)
	if _, err := controller.ObserveNodeStatsCached(context.Background(), controller.uiNodeStats, "agent-1", []App{app}, false); err != nil {
		t.Fatal(err)
	}
	if runtimeCalls.Load() <= beforeRuntime {
		t.Fatalf("runtimeCache was not invalidated after stop-for-consistency backup: before=%d after=%d", beforeRuntime, runtimeCalls.Load())
	}
	if statsCalls.Load() <= beforeStats {
		t.Fatalf("NodeStatsCache was not invalidated after stop-for-consistency backup: before=%d after=%d", beforeStats, statsCalls.Load())
	}
}

func TestSchedulerAutoUpdateSkipSummariesLocalizedAndPreserveSkippedReasons(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 12, 17, 3, 0, 0, 0, time.UTC)
	catalog := NewReportedEngineCatalog()
	catalog.Replace(AgentEngineReport{AgentID: "agent-1", Online: true, Installed: true, Version: "test"})
	catalog.Replace(AgentEngineReport{AgentID: "agent-offline", Online: false, Installed: true, Version: "test"})

	imgObserver := &fakeSchedulerImageObserver{
		tagsByImage: map[string][]string{
			"redis:7.2.0":  {"7.2.0", "8.0.0"},
			"nginx:1.27.0": {"1.27.0", "1.27.1"},
		},
	}
	controller := newSchedulerTestController(t, ControllerConfig{
		UIEngineSource:  catalog,
		UIImageObserver: imgObserver,
		UIApply:         AppApplyExecutorFunc(func(context.Context, App) error { return nil }),
		SchedulerNow:    func() time.Time { return now },
	})
	autoTrue := true
	makeComposeApp := func(id, agentID, compose string) App {
		a := App{
			ID:         id,
			AgentID:    agentID,
			Generation: "g1",
			AutoUpdate: &autoTrue,
			Compose:    compose,
		}
		if err := a.bindCompose(); err != nil {
			t.Fatal(err)
		}
		return a
	}
	controller.mu.Lock()
	controller.apps = []App{
		makeComposeApp("major-app", "agent-1", "services:\n  cache:\n    image: redis:7.2.0\n"),
		makeComposeApp("delay-app", "agent-1", "services:\n  web:\n    image: nginx:1.27.0\n"),
		makeComposeApp("mixed-app", "agent-1", "services:\n  web:\n    image: nginx:1.27.0\n  cache:\n    image: redis:7.2.0\n"),
		makeComposeApp("offline-app", "agent-offline", "services:\n  web:\n    image: nginx:1.27.0\n"),
	}
	controller.mu.Unlock()

	if _, err := controller.scheduleStore.SetAutoUpdatePolicy(context.Background(), AutoUpdateSchedulePolicy{
		Enabled:       true,
		IntervalHours: 1,
		DelayHours:    24,
	}); err != nil {
		t.Fatal(err)
	}

	// 1. Manual CheckUpdatesNow MUST preserve machine-readable skipped_reasons semantics.
	report, err := controller.CheckUpdatesNow(context.Background(), automationCheckUpdatesRequest{Apply: false})
	if err != nil {
		t.Fatalf("CheckUpdatesNow: %v", err)
	}
	reasonsByApp := map[string][]string{}
	for _, item := range report.Items {
		reasonsByApp[item.AppID] = item.SkippedReasons
	}
	if got := strings.Join(reasonsByApp["major-app"], ","); got != "cache:major_version_bump" {
		t.Fatalf("major-app skipped_reasons = %q, want cache:major_version_bump", got)
	}
	if got := strings.Join(reasonsByApp["delay-app"], ","); got != "web:delay_guard_24h" {
		t.Fatalf("delay-app skipped_reasons = %q, want web:delay_guard_24h", got)
	}
	if got := strings.Join(reasonsByApp["offline-app"], ","); got != "offline_or_not_ready" {
		t.Fatalf("offline-app skipped_reasons = %q, want offline_or_not_ready", got)
	}

	// 2. Scheduled tick MUST record readable Chinese skip summaries without raw English skip tokens.
	controller.RunSchedulerTick(context.Background())

	wantSummaries := map[string][]string{
		"major-app": {"跳过自动更新：服务 cache 仅存在跨主版本更新"},
		"delay-app": {"跳过自动更新：服务 web 处于新版本 24 小时延迟观察期"},
		"mixed-app": {"跳过自动更新：", "服务 web 处于新版本 24 小时延迟观察期", "服务 cache 仅存在跨主版本更新"},
	}
	for appID, wantParts := range wantSummaries {
		acts, _, err := controller.asyncJobs.ListActivities(context.Background(), ActivityFilter{
			Kind:   TaskKindAutoUpdate,
			Source: ActivitySourceSchedule,
			AppID:  appID,
			Status: ActivityStatusSkipped,
		})
		if err != nil || len(acts) != 1 {
			t.Fatalf("app %s expected 1 skipped activity, got acts=%#v err=%v", appID, acts, err)
		}
		summary := acts[0].Summary
		for _, part := range wantParts {
			if !strings.Contains(summary, part) {
				t.Fatalf("app %s summary = %q, want substring %q", appID, summary, part)
			}
		}
		for _, rawToken := range []string{"major_version_bump", "delay_guard_", "offline_or_not_ready", "high_risk_confirmation_required"} {
			if strings.Contains(summary, rawToken) {
				t.Fatalf("app %s summary %q leaked raw token %q", appID, summary, rawToken)
			}
		}
	}

	// 3. Direct formatter coverage: bare tokens, empty fallback, and secret/SafeError sanitization.
	if got := formatAutoUpdateSkipReasons(nil); got != "暂无满足条件的安全更新" {
		t.Fatalf("formatAutoUpdateSkipReasons(nil) = %q", got)
	}
	if got := formatAutoUpdateSkipReasons([]string{"offline_or_not_ready", "high_risk_confirmation_required", "major_version_bump", "delay_guard_12h"}); got != "节点离线或未就绪；包含高风险确认项；仅存在跨主版本更新；处于新版本 12 小时延迟观察期" {
		t.Fatalf("formatAutoUpdateSkipReasons(bare tokens) = %q", got)
	}
	sanitized := formatAutoUpdateSkipReasons([]string{"custom failure password=super-secret-value /var/run/docker.sock"})
	if strings.Contains(sanitized, "super-secret-value") || strings.Contains(sanitized, "docker.sock") {
		t.Fatalf("formatAutoUpdateSkipReasons leaked sensitive content: %q", sanitized)
	}
}
