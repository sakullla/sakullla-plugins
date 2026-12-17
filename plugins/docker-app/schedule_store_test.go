package dockerapp

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"
)

func TestScheduleStoreBackupAndAutoUpdatePolicies(t *testing.T) {
	t.Parallel()

	client, readRaw := newMockHostStateClient(t)
	store := newPersistedScheduleStore(newHostCapabilityRuntime(client))
	ctx := context.Background()

	// Configure global backup default.
	state, err := store.SetBackupDefault(ctx, BackupSchedulePolicy{
		Enabled:            true,
		Cron:               "0 3 * * *",
		RepositoryID:       "s3-primary",
		KeepLast:           0, // defaults to DefaultBackupKeepLast when enabled
		MaxAgeDays:         30,
		StopForConsistency: true,
	})
	if err != nil {
		t.Fatalf("SetBackupDefault failed: %v", err)
	}
	if state.BackupDefault.KeepLast != DefaultBackupKeepLast {
		t.Fatalf("KeepLast = %d, want %d", state.BackupDefault.KeepLast, DefaultBackupKeepLast)
	}

	// App override for media.
	state, err = store.SetAppBackupSchedule(ctx, "media", BackupSchedulePolicy{
		Enabled:    true,
		Cron:       "@weekly",
		KeepLast:   12,
		MaxAgeDays: 90,
	})
	if err != nil {
		t.Fatalf("SetAppBackupSchedule failed: %v", err)
	}
	if eff := state.EffectiveBackupSchedule("media"); eff.Cron != "@weekly" || eff.KeepLast != 12 {
		t.Fatalf("EffectiveBackupSchedule(media) = %#v", eff)
	}
	if eff := state.EffectiveBackupSchedule("other-app"); eff.Cron != "0 3 * * *" || eff.KeepLast != DefaultBackupKeepLast {
		t.Fatalf("EffectiveBackupSchedule(other-app) = %#v", eff)
	}

	// Record backup failure with secret text -> must be redacted.
	now := time.Date(2026, 12, 17, 3, 0, 0, 0, time.UTC)
	if err := store.RecordBackupRun(ctx, "media", now, ActivityStatusFailed, "upload failed: secret=s3key123 unix:///var/run/docker.sock"); err != nil {
		t.Fatalf("RecordBackupRun failed: %v", err)
	}
	loaded, err := store.Load(ctx)
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}
	if strings.Contains(loaded.BackupApps["media"].LastError, "s3key123") || strings.Contains(loaded.BackupApps["media"].LastError, "docker.sock") {
		t.Fatalf("LastError leaked secret/docker.sock: %q", loaded.BackupApps["media"].LastError)
	}

	// Global auto-update policy + app override merging.
	_, err = store.SetAutoUpdatePolicy(ctx, AutoUpdateSchedulePolicy{
		Enabled:            true,
		IntervalHours:      12,
		WindowStart:        "02:00",
		WindowEnd:          "05:00",
		DelayHours:         24,
		BackupBeforeUpdate: true,
	})
	if err != nil {
		t.Fatalf("SetAutoUpdatePolicy failed: %v", err)
	}
	delay6 := 6
	backupOff := false
	state, err = store.SetAppAutoUpdateOverride(ctx, "media", AutoUpdateAppOverride{
		DelayHours:         &delay6,
		BackupBeforeUpdate: &backupOff,
		WindowStart:        "23:00",
		WindowEnd:          "03:00",
	})
	if err != nil {
		t.Fatalf("SetAppAutoUpdateOverride failed: %v", err)
	}
	effAuto := state.EffectiveAutoUpdatePolicy("media")
	if !effAuto.Enabled || effAuto.IntervalHours != 12 || effAuto.DelayHours != 6 || effAuto.BackupBeforeUpdate || effAuto.WindowStart != "23:00" || effAuto.WindowEnd != "03:00" {
		t.Fatalf("EffectiveAutoUpdatePolicy(media) = %#v", effAuto)
	}
	cronSched, err := effAuto.CronSchedule()
	if err != nil || cronSched.Interval() != 12*time.Hour {
		t.Fatalf("CronSchedule() = %v err=%v, want 12h", cronSched, err)
	}

	raw := string(readRaw(pluginSchedulesStateKey))
	if strings.Contains(raw, "s3key123") || strings.Contains(raw, "docker.sock") {
		t.Fatalf("persisted schedules leaked secret: %s", raw)
	}
}

func TestScheduleStoreFirstSeenTrackingAndEviction(t *testing.T) {
	t.Parallel()

	client, _ := newMockHostStateClient(t)
	store := newPersistedScheduleStore(newHostCapabilityRuntime(client))
	ctx := context.Background()

	t0 := time.Date(2026, 12, 17, 10, 0, 0, 0, time.UTC)
	key := FirstSeenKey("media", "web", "nginx:1.27.4")

	seen1, isNew1, err := store.ObserveCandidate(ctx, key, t0)
	if err != nil || !isNew1 || !seen1.Equal(t0) {
		t.Fatalf("first ObserveCandidate = (%v, %v, %v)", seen1, isNew1, err)
	}
	// Observing again later preserves original first_seen timestamp.
	seen2, isNew2, err := store.ObserveCandidate(ctx, key, t0.Add(5*time.Hour))
	if err != nil || isNew2 || !seen2.Equal(t0) {
		t.Fatalf("second ObserveCandidate = (%v, %v, %v)", seen2, isNew2, err)
	}

	// Delay guard evaluation.
	if IsCandidateDelayElapsed(seen2, t0.Add(23*time.Hour), 24) {
		t.Fatal("23h should not satisfy 24h delay")
	}
	if !IsCandidateDelayElapsed(seen2, t0.Add(24*time.Hour), 24) {
		t.Fatal("24h should satisfy 24h delay")
	}
	if !IsCandidateDelayElapsed(time.Time{}, t0, 0) {
		t.Fatal("0h delay should always be elapsed")
	}

	// Prune stale entries.
	if err := store.PruneFirstSeen(ctx, nil, 12*time.Hour, t0.Add(24*time.Hour)); err != nil {
		t.Fatalf("PruneFirstSeen failed: %v", err)
	}
	loaded, err := store.Load(ctx)
	if err != nil || len(loaded.FirstSeen) != 0 {
		t.Fatalf("expected FirstSeen pruned, got %#v err=%v", loaded.FirstSeen, err)
	}

	// Eviction keeps FirstSeen strictly <= MaxFirstSeenEntries.
	state := emptyScheduleState()
	for i := 0; i < MaxFirstSeenEntries; i++ {
		state.FirstSeen[fmt.Sprintf("app/svc/v%04d", i)] = t0.Add(time.Duration(i) * time.Minute).Format(time.RFC3339)
	}
	if _, err := store.Save(ctx, state); err != nil {
		t.Fatalf("Save max FirstSeen failed: %v", err)
	}
	if _, _, err := store.ObserveCandidate(ctx, "app/svc/v-newest", t0.Add(2000*time.Minute)); err != nil {
		t.Fatalf("ObserveCandidate at cap failed: %v", err)
	}
	loaded, err = store.Load(ctx)
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}
	if len(loaded.FirstSeen) != MaxFirstSeenEntries {
		t.Fatalf("len(FirstSeen) = %d, want %d", len(loaded.FirstSeen), MaxFirstSeenEntries)
	}
	if _, stillHasOldest := loaded.FirstSeen["app/svc/v0000"]; stillHasOldest {
		t.Fatal("oldest first_seen entry was not evicted")
	}
	if _, hasNewest := loaded.FirstSeen["app/svc/v-newest"]; !hasNewest {
		t.Fatal("newest first_seen entry missing after eviction")
	}
}

func TestScheduleStoreValidationRejectsInvalidInputs(t *testing.T) {
	t.Parallel()

	client, _ := newMockHostStateClient(t)
	store := newPersistedScheduleStore(newHostCapabilityRuntime(client))
	ctx := context.Background()

	if _, err := store.SetBackupDefault(ctx, BackupSchedulePolicy{Enabled: true, Cron: ""}); !errors.Is(err, ErrScheduleInvalid) {
		t.Fatalf("enabled without cron err = %v", err)
	}
	if _, err := store.SetBackupDefault(ctx, BackupSchedulePolicy{Enabled: true, Cron: "not a cron"}); !errors.Is(err, ErrScheduleInvalid) {
		t.Fatalf("invalid cron err = %v", err)
	}
	if _, err := store.SetBackupDefault(ctx, BackupSchedulePolicy{Enabled: true, Cron: "@daily", KeepLast: 65}); !errors.Is(err, ErrScheduleInvalid) {
		t.Fatalf("keep_last > 64 err = %v", err)
	}
	if _, err := store.SetBackupDefault(ctx, BackupSchedulePolicy{Enabled: true, Cron: "@daily", MaxAgeDays: 366}); !errors.Is(err, ErrScheduleInvalid) {
		t.Fatalf("max_age_days > 365 err = %v", err)
	}
	if _, err := store.SetAutoUpdatePolicy(ctx, AutoUpdateSchedulePolicy{Enabled: true, DelayHours: 169}); !errors.Is(err, ErrScheduleInvalid) {
		t.Fatalf("delay_hours > 168 err = %v", err)
	}
	if _, err := store.SetAutoUpdatePolicy(ctx, AutoUpdateSchedulePolicy{Enabled: true, WindowStart: "02:00"}); !errors.Is(err, ErrScheduleInvalid) {
		t.Fatalf("half maintenance window err = %v", err)
	}
	if _, err := store.SetAppBackupSchedule(ctx, "BAD_APP!", BackupSchedulePolicy{Enabled: false}); !errors.Is(err, ErrScheduleInvalid) {
		t.Fatalf("invalid app id err = %v", err)
	}
}

func TestScheduleStorePerAppBackupRunIsolationAndAutoUpdateOverridePrecedence(t *testing.T) {
	t.Parallel()

	client, _ := newMockHostStateClient(t)
	store := newPersistedScheduleStore(newHostCapabilityRuntime(client))
	ctx := context.Background()

	// Both app-a and app-b inherit global BackupDefault.
	if _, err := store.SetBackupDefault(ctx, BackupSchedulePolicy{
		Enabled:  true,
		Cron:     "@daily",
		KeepLast: 7,
	}); err != nil {
		t.Fatalf("SetBackupDefault failed: %v", err)
	}
	t1 := time.Date(2026, 12, 17, 0, 0, 0, 0, time.UTC)
	if err := store.RecordBackupRun(ctx, "app-a", t1, ActivityStatusSucceeded, ""); err != nil {
		t.Fatalf("RecordBackupRun(app-a) failed: %v", err)
	}

	state, err := store.Load(ctx)
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}
	if state.BackupDefault.LastRunAt != "" || state.BackupDefault.LastStatus != "" {
		t.Fatalf("BackupDefault must not be mutated by per-app run: %#v", state.BackupDefault)
	}
	effA := state.EffectiveBackupSchedule("app-a")
	if effA.LastRunAt != t1.Format(time.RFC3339) || effA.LastStatus != ActivityStatusSucceeded {
		t.Fatalf("EffectiveBackupSchedule(app-a) = %#v", effA)
	}
	effB := state.EffectiveBackupSchedule("app-b")
	if effB.LastRunAt != "" || effB.LastStatus != "" {
		t.Fatalf("EffectiveBackupSchedule(app-b) must not inherit app-a run status: %#v", effB)
	}

	// Global auto-update uses Cron and has a stale LastError.
	if _, err := store.SetAutoUpdatePolicy(ctx, AutoUpdateSchedulePolicy{
		Enabled:    true,
		Cron:       "0 2 * * *",
		LastCheckAt: t1.Format(time.RFC3339),
		LastStatus: ActivityStatusFailed,
		LastError:  "global registry timeout",
	}); err != nil {
		t.Fatalf("SetAutoUpdatePolicy failed: %v", err)
	}

	// app-a overrides with IntervalHours=12 and records a clean check.
	interval12 := 12
	if _, err := store.SetAppAutoUpdateOverride(ctx, "app-a", AutoUpdateAppOverride{
		IntervalHours: &interval12,
	}); err != nil {
		t.Fatalf("SetAppAutoUpdateOverride(app-a) failed: %v", err)
	}
	t2 := t1.Add(time.Hour)
	if err := store.RecordAutoUpdateCheck(ctx, "app-a", t2, false, ActivityStatusSucceeded, ""); err != nil {
		t.Fatalf("RecordAutoUpdateCheck(app-a) failed: %v", err)
	}

	state, err = store.Load(ctx)
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}
	effAutoA := state.EffectiveAutoUpdatePolicy("app-a")
	if effAutoA.Cron != "" || effAutoA.IntervalHours != 12 {
		t.Fatalf("app-a IntervalHours override must clear global Cron: %#v", effAutoA)
	}
	schedA, err := effAutoA.CronSchedule()
	if err != nil || schedA.Interval() != 12*time.Hour {
		t.Fatalf("app-a CronSchedule = %v err=%v, want @every 12h", schedA, err)
	}
	if effAutoA.LastStatus != ActivityStatusSucceeded || effAutoA.LastError != "" {
		t.Fatalf("app-a clean check must clear stale global LastError: %#v", effAutoA)
	}

	// Conversely, global IntervalHours overridden by app-b Cron clears IntervalHours.
	if _, err := store.SetAutoUpdatePolicy(ctx, AutoUpdateSchedulePolicy{
		Enabled:       true,
		IntervalHours: 12,
	}); err != nil {
		t.Fatalf("SetAutoUpdatePolicy(interval) failed: %v", err)
	}
	if _, err := store.SetAppAutoUpdateOverride(ctx, "app-b", AutoUpdateAppOverride{
		Cron: "0 4 * * *",
	}); err != nil {
		t.Fatalf("SetAppAutoUpdateOverride(app-b) failed: %v", err)
	}
	state, err = store.Load(ctx)
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}
	effAutoB := state.EffectiveAutoUpdatePolicy("app-b")
	if effAutoB.Cron != "0 4 * * *" || effAutoB.IntervalHours != 0 {
		t.Fatalf("app-b Cron override must clear global IntervalHours: %#v", effAutoB)
	}
}
