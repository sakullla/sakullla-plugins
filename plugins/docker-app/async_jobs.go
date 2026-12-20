package dockerapp

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"
)

const (
	defaultAsyncJobConcurrency = 4
	defaultAsyncJobTimeout     = 15 * time.Minute
	maxInMemoryCompletedTasks  = 200

	TaskKindBackupRun       = "backup.run"
	TaskKindBackupPrune     = "backup.prune"
	TaskKindBackupRestore   = "backup.restore"
	TaskKindAppsBatch       = "apps.batch"
	TaskKindAppDeploy       = "app.deploy"
	TaskKindAppStart        = "app.start"
	TaskKindAppStop         = "app.stop"
	TaskKindAppRestart      = "app.restart"
	TaskKindAppDelete       = "app.delete"
	TaskKindAppUpdate       = "app.update"
	TaskKindAppRollback     = "app.rollback"
	TaskKindAppMigrate      = "app.migrate"
	TaskKindAutoUpdate      = "auto.update"
	TaskKindServiceAction   = "service.action"
	TaskKindDiskCleanup     = "disk.cleanup"
	TaskKindNodeImageRemove = "node.image.remove"
	TaskKindUnmanagedStop   = "unmanaged.stop"
	TaskKindAutomationCheck = "automation.check"
	TaskKindScheduledBackup = "scheduled.backup"
)

var (
	// ErrAppOperationInProgress reports that another mutating operation already
	// holds the per-app write lock.
	ErrAppOperationInProgress = errors.New("app already has an operation in progress")
	// ErrTaskNotFound reports an unknown async task identifier.
	ErrTaskNotFound = errors.New("task is not found")
	// ErrTaskAlreadyFinished reports a cancel attempt on a completed task.
	ErrTaskAlreadyFinished = errors.New("task has already finished")
)

type asyncTaskSpec struct {
	ID         string
	Kind       string
	Source     string
	AppID      string
	AgentID    string
	Service    string
	Summary    string
	LockAppID  string
	LockAppIDs []string
	Cancelable bool
	Timeout    time.Duration
}

type asyncTaskResult struct {
	Record       ActivityRecord
	BackupRecord *backupRecordView
	App          *appView
}

type asyncTaskEntry struct {
	mu            sync.Mutex
	record        ActivityRecord
	backupRecord  *backupRecordView
	app           *appView
	cancel        context.CancelFunc
	cancelReq     bool
	startedAt     time.Time
	lastPersistAt time.Time
	done          chan struct{}
	lockAppID     string
	lockOwner     string
}

type taskProgressReporter struct {
	manager *asyncJobManager
	entry   *asyncTaskEntry
}

func (r *taskProgressReporter) Update(stage string, progress int, summary string) {
	if r == nil || r.manager == nil || r.entry == nil {
		return
	}
	r.manager.updateTaskProgress(r.entry, stage, progress, summary)
}

func (r *taskProgressReporter) SetItems(items []ActivityItem) {
	if r == nil || r.manager == nil || r.entry == nil {
		return
	}
	r.manager.setTaskItems(r.entry, items)
}

func (r *taskProgressReporter) SetBackupRecord(record *backupRecordView) {
	if r == nil || r.entry == nil || record == nil {
		return
	}
	copied := *record
	r.entry.mu.Lock()
	r.entry.backupRecord = &copied
	r.entry.mu.Unlock()
}

func (r *taskProgressReporter) SetApp(view *appView) {
	if r == nil || r.entry == nil || view == nil {
		return
	}
	copied := *view
	r.entry.mu.Lock()
	r.entry.app = &copied
	r.entry.mu.Unlock()
}

// asyncJobManager coordinates bounded-concurrency control-plane background tasks,
// per-app write exclusion, cancellation, and persistent activity ledger storage.
type asyncJobManager struct {
	mu        sync.Mutex
	sem       chan struct{}
	tasks     map[string]*asyncTaskEntry
	appLocks  map[string]string
	store     *persistedActivityStore
	now       func() time.Time
	baseCtx   context.Context
	cancelAll context.CancelFunc
}

func newAsyncJobManager(store *persistedActivityStore, concurrency int, now func() time.Time) *asyncJobManager {
	if concurrency <= 0 {
		concurrency = defaultAsyncJobConcurrency
	}
	if now == nil {
		now = time.Now
	}
	baseCtx, cancelAll := context.WithCancel(context.Background())
	return &asyncJobManager{
		sem:       make(chan struct{}, concurrency),
		tasks:     map[string]*asyncTaskEntry{},
		appLocks:  map[string]string{},
		store:     store,
		now:       now,
		baseCtx:   baseCtx,
		cancelAll: cancelAll,
	}
}

func (m *asyncJobManager) currentTime() time.Time {
	if m != nil && m.now != nil {
		return m.now().UTC()
	}
	return time.Now().UTC()
}

func newAsyncTaskID(prefix string) string {
	var raw [8]byte
	_, _ = rand.Read(raw[:])
	cleanPrefix := strings.TrimSpace(prefix)
	if cleanPrefix == "" {
		cleanPrefix = "task"
	}
	return cleanPrefix + "-" + hex.EncodeToString(raw[:])
}

func isActivityTerminal(status string) bool {
	switch status {
	case ActivityStatusSucceeded, ActivityStatusFailed, ActivityStatusSkipped, ActivityStatusCanceled:
		return true
	default:
		return false
	}
}

// TryLockApp acquires the per-app write lock without blocking. Callers must
// invoke the returned release function when the write completes.
func (m *asyncJobManager) TryLockApp(appID, owner string) (release func(), ok bool) {
	return m.TryLockApps([]string{appID}, owner)
}

// TryLockApps acquires write locks for one or more app IDs atomically in
// lexicographical order without blocking. If any requested app is already
// locked, no locks are held and ok is false.
func (m *asyncJobManager) TryLockApps(appIDs []string, owner string) (release func(), ok bool) {
	if m == nil {
		return func() {}, true
	}
	ids := normalizeLockAppIDs(appIDs)
	if len(ids) == 0 {
		return func() {}, true
	}
	token := strings.TrimSpace(owner)
	if token == "" {
		token = newAsyncTaskID("lock")
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, id := range ids {
		if _, held := m.appLocks[id]; held {
			return func() {}, false
		}
	}
	for _, id := range ids {
		m.appLocks[id] = token
	}
	var once sync.Once
	return func() {
		once.Do(func() {
			m.mu.Lock()
			for _, id := range ids {
				if m.appLocks[id] == token {
					delete(m.appLocks, id)
				}
			}
			m.mu.Unlock()
		})
	}, true
}

func normalizeLockAppIDs(appIDs []string) []string {
	if len(appIDs) == 0 {
		return nil
	}
	seen := make(map[string]struct{}, len(appIDs))
	ids := make([]string, 0, len(appIDs))
	for _, raw := range appIDs {
		id := strings.TrimSpace(raw)
		if id == "" {
			continue
		}
		if _, exists := seen[id]; exists {
			continue
		}
		seen[id] = struct{}{}
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids
}

// IsAppLocked reports whether any mutating operation holds appID's write lock.
func (m *asyncJobManager) IsAppLocked(appID string) bool {
	if m == nil {
		return false
	}
	id := strings.TrimSpace(appID)
	if id == "" {
		return false
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	_, held := m.appLocks[id]
	return held
}

// ResetLifecycle cancels any running tasks tied to the previous generation and
// refreshes the base context for the next activation.
func (m *asyncJobManager) ResetLifecycle() {
	if m == nil {
		return
	}
	m.mu.Lock()
	oldCancel := m.cancelAll
	baseCtx, cancelAll := context.WithCancel(context.Background())
	m.baseCtx = baseCtx
	m.cancelAll = cancelAll
	m.mu.Unlock()
	if oldCancel != nil {
		oldCancel()
	}
}

// Submit registers an async task, acquires the optional per-app write lock
// synchronously, persists the initial queued state, and executes work under
// the bounded global concurrency semaphore.
func (m *asyncJobManager) Submit(spec asyncTaskSpec, work func(ctx context.Context, reporter *taskProgressReporter) error) (ActivityRecord, error) {
	if m == nil || work == nil {
		return ActivityRecord{}, ErrTypedHandlesUnavailable
	}
	taskID := strings.TrimSpace(spec.ID)
	if taskID == "" {
		taskID = newAsyncTaskID("task")
	}
	source := strings.ToLower(strings.TrimSpace(spec.Source))
	if source == "" {
		source = ActivitySourceManual
	}
	lockIDs := make([]string, 0, 1+len(spec.LockAppIDs))
	if lockAppID := strings.TrimSpace(spec.LockAppID); lockAppID != "" {
		lockIDs = append(lockIDs, lockAppID)
	}
	lockIDs = append(lockIDs, spec.LockAppIDs...)
	lockIDs = normalizeLockAppIDs(lockIDs)
	lockAppID := ""
	if len(lockIDs) > 0 {
		lockAppID = strings.Join(lockIDs, ",")
	}
	releaseLock := func() {}
	if len(lockIDs) > 0 {
		var ok bool
		releaseLock, ok = m.TryLockApps(lockIDs, taskID)
		if !ok {
			return ActivityRecord{}, ErrAppOperationInProgress
		}
	}

	now := m.currentTime()
	ts := now.Format(time.RFC3339)
	record := ActivityRecord{
		ID:         taskID,
		Kind:       strings.ToLower(strings.TrimSpace(spec.Kind)),
		Source:     source,
		Status:     ActivityStatusQueued,
		Stage:      "queued",
		Progress:   0,
		AppID:      strings.TrimSpace(spec.AppID),
		AgentID:    strings.TrimSpace(spec.AgentID),
		Service:    strings.TrimSpace(spec.Service),
		Summary:    spec.Summary,
		StartedAt:  ts,
		UpdatedAt:  ts,
		Cancelable: spec.Cancelable,
	}.Normalized()
	if err := record.Validate(); err != nil {
		releaseLock()
		return ActivityRecord{}, err
	}

	m.mu.Lock()
	baseCtx := m.baseCtx
	if baseCtx == nil {
		baseCtx = context.Background()
	}
	timeout := spec.Timeout
	if timeout <= 0 {
		timeout = defaultAsyncJobTimeout
	}
	taskCtx, cancel := context.WithTimeout(baseCtx, timeout)
	entry := &asyncTaskEntry{
		record:    record,
		cancel:    cancel,
		startedAt: now,
		done:      make(chan struct{}),
		lockAppID: lockAppID,
		lockOwner: taskID,
	}
	m.tasks[taskID] = entry
	m.pruneCompletedTasksLocked()
	m.mu.Unlock()

	m.persistBestEffort(record)

	go func() {
		defer close(entry.done)
		defer cancel()
		defer releaseLock()

		// Acquire global background concurrency slot without starving interactive reads.
		select {
		case m.sem <- struct{}{}:
			defer func() { <-m.sem }()
		case <-taskCtx.Done():
			m.finishTask(entry, taskCtx.Err())
			return
		}

		// Re-check cancellation right after obtaining the semaphore slot.
		if err := taskCtx.Err(); err != nil {
			m.finishTask(entry, err)
			return
		}

		m.markTaskRunning(entry)

		var runErr error
		func() {
			defer func() {
				if recovered := recover(); recovered != nil {
					runErr = fmt.Errorf("async task panic: %v", recovered)
				}
			}()
			runErr = work(taskCtx, &taskProgressReporter{manager: m, entry: entry})
		}()

		m.finishTask(entry, runErr)
	}()

	return cloneActivityRecord(record), nil
}

func (m *asyncJobManager) markTaskRunning(entry *asyncTaskEntry) {
	now := m.currentTime()
	entry.mu.Lock()
	if !isActivityTerminal(entry.record.Status) {
		entry.record.Status = ActivityStatusRunning
		if entry.record.Stage == "" || entry.record.Stage == "queued" {
			entry.record.Stage = "running"
		}
		if entry.record.Progress < 5 {
			entry.record.Progress = 5
		}
		entry.record.UpdatedAt = now.Format(time.RFC3339)
	}
	snapshot := cloneActivityRecord(entry.record)
	entry.mu.Unlock()
	m.persistBestEffort(snapshot)
}

func (m *asyncJobManager) updateTaskProgress(entry *asyncTaskEntry, stage string, progress int, summary string) {
	m.updateTaskProgressWithLog(entry, stage, progress, summary, "")
}

func (m *asyncJobManager) updateTaskProgressWithLog(entry *asyncTaskEntry, stage string, progress int, summary, logTail string) {
	now := m.currentTime()
	entry.mu.Lock()
	if isActivityTerminal(entry.record.Status) {
		entry.mu.Unlock()
		return
	}
	stageChanged := false
	logChanged := false
	if cleanStage := sanitizeBoundedText(stage, MaxActivityStageLength); cleanStage != "" && cleanStage != entry.record.Stage {
		entry.record.Stage = cleanStage
		stageChanged = true
	}
	if progress >= 0 && progress <= 100 && progress != entry.record.Progress {
		entry.record.Progress = progress
	}
	if strings.TrimSpace(summary) != "" {
		entry.record.Summary = sanitizeBoundedText(summary, MaxActivityTextRunes)
	}
	if strings.TrimSpace(logTail) != "" {
		cleanLog := sanitizeBoundedLogTail(logTail, MaxActivityLogTailBytes)
		if cleanLog != "" && cleanLog != entry.record.LogTail {
			entry.record.LogTail = cleanLog
			logChanged = true
		}
	}
	entry.record.UpdatedAt = now.Format(time.RFC3339)
	shouldPersist := stageChanged || (logChanged && (entry.lastPersistAt.IsZero() || now.Sub(entry.lastPersistAt) >= time.Second))
	if shouldPersist {
		entry.lastPersistAt = now
	}
	snapshot := cloneActivityRecord(entry.record)
	entry.mu.Unlock()
	if shouldPersist {
		m.persistBestEffort(snapshot)
	}
}

func (m *asyncJobManager) setTaskItems(entry *asyncTaskEntry, items []ActivityItem) {
	now := m.currentTime()
	entry.mu.Lock()
	if isActivityTerminal(entry.record.Status) {
		entry.mu.Unlock()
		return
	}
	if len(items) > MaxActivityItems {
		items = items[:MaxActivityItems]
	}
	cloned := make([]ActivityItem, len(items))
	for i, item := range items {
		cloned[i] = ActivityItem{
			AppID:   strings.TrimSpace(item.AppID),
			AgentID: strings.TrimSpace(item.AgentID),
			Status:  strings.ToLower(strings.TrimSpace(item.Status)),
			Summary: sanitizeBoundedText(item.Summary, MaxActivityTextRunes),
			Error:   sanitizeBoundedText(item.Error, MaxActivityTextRunes),
		}
	}
	entry.record.Items = cloned
	entry.record.UpdatedAt = now.Format(time.RFC3339)
	snapshot := cloneActivityRecord(entry.record)
	entry.mu.Unlock()
	m.persistBestEffort(snapshot)
}

func (m *asyncJobManager) finishTask(entry *asyncTaskEntry, runErr error) {
	now := m.currentTime()
	ts := now.Format(time.RFC3339)
	durationMS := now.Sub(entry.startedAt).Milliseconds()
	if durationMS < 0 {
		durationMS = 0
	}

	entry.mu.Lock()
	canceled := entry.cancelReq || errors.Is(runErr, context.Canceled)
	switch {
	case canceled:
		entry.record.Status = ActivityStatusCanceled
		entry.record.Stage = "canceled"
		if runErr != nil && !errors.Is(runErr, context.Canceled) {
			entry.record.Error = sanitizeBoundedText(runErr.Error(), MaxActivityTextRunes)
		} else {
			entry.record.Error = "任务已取消"
		}
	case runErr != nil:
		entry.record.Status = ActivityStatusFailed
		entry.record.Stage = "failed"
		entry.record.Error = sanitizeBoundedText(runErr.Error(), MaxActivityTextRunes)
	default:
		entry.record.Status = ActivityStatusSucceeded
		entry.record.Stage = "completed"
		entry.record.Progress = 100
		entry.record.Error = ""
	}
	entry.record.Cancelable = false
	entry.record.UpdatedAt = ts
	entry.record.FinishedAt = ts
	entry.record.DurationMS = durationMS
	snapshot := cloneActivityRecord(entry.record)
	entry.mu.Unlock()

	m.persistBestEffort(snapshot)
}

// RegisterExternal tracks a task orchestrated outside Submit (such as existing
// async deploy or image update jobs) so it appears in /api/activities and
// /api/tasks/{id} and persists to the activity ledger.
func (m *asyncJobManager) RegisterExternal(spec asyncTaskSpec, cancel context.CancelFunc) ActivityRecord {
	if m == nil {
		return ActivityRecord{}
	}
	taskID := strings.TrimSpace(spec.ID)
	if taskID == "" {
		taskID = newAsyncTaskID("task")
	}
	source := strings.ToLower(strings.TrimSpace(spec.Source))
	if source == "" {
		source = ActivitySourceManual
	}
	now := m.currentTime()
	ts := now.Format(time.RFC3339)
	record := ActivityRecord{
		ID:         taskID,
		Kind:       strings.ToLower(strings.TrimSpace(spec.Kind)),
		Source:     source,
		Status:     ActivityStatusRunning,
		Stage:      "running",
		Progress:   10,
		AppID:      strings.TrimSpace(spec.AppID),
		AgentID:    strings.TrimSpace(spec.AgentID),
		Service:    strings.TrimSpace(spec.Service),
		Summary:    spec.Summary,
		StartedAt:  ts,
		UpdatedAt:  ts,
		Cancelable: spec.Cancelable && cancel != nil,
	}.Normalized()
	if err := record.Validate(); err != nil {
		return ActivityRecord{}
	}
	entry := &asyncTaskEntry{
		record:    record,
		cancel:    cancel,
		startedAt: now,
		done:      make(chan struct{}),
	}
	m.mu.Lock()
	m.tasks[taskID] = entry
	m.pruneCompletedTasksLocked()
	m.mu.Unlock()
	m.persistBestEffort(record)
	return cloneActivityRecord(record)
}

func (m *asyncJobManager) UpdateExternal(taskID, stage string, progress int, summary string) {
	m.UpdateExternalWithLog(taskID, stage, progress, summary, "")
}

func (m *asyncJobManager) UpdateExternalWithLog(taskID, stage string, progress int, summary, logTail string) {
	if m == nil || strings.TrimSpace(taskID) == "" {
		return
	}
	m.mu.Lock()
	entry := m.tasks[strings.TrimSpace(taskID)]
	m.mu.Unlock()
	if entry == nil {
		return
	}
	m.updateTaskProgressWithLog(entry, stage, progress, summary, logTail)
}

func (m *asyncJobManager) FinishExternal(taskID, status, summary, errMsg string) {
	m.FinishExternalWithLog(taskID, status, summary, errMsg, "")
}

func (m *asyncJobManager) FinishExternalWithLog(taskID, status, summary, errMsg, logTail string) {
	if m == nil || strings.TrimSpace(taskID) == "" {
		return
	}
	m.mu.Lock()
	entry := m.tasks[strings.TrimSpace(taskID)]
	m.mu.Unlock()
	if entry == nil {
		return
	}
	now := m.currentTime()
	ts := now.Format(time.RFC3339)
	durationMS := now.Sub(entry.startedAt).Milliseconds()
	if durationMS < 0 {
		durationMS = 0
	}
	normStatus := strings.ToLower(strings.TrimSpace(status))
	if !isActivityTerminal(normStatus) {
		normStatus = ActivityStatusSucceeded
	}
	entry.mu.Lock()
	alreadyTerminal := isActivityTerminal(entry.record.Status)
	entry.record.Status = normStatus
	entry.record.Stage = normStatus
	if normStatus == ActivityStatusSucceeded {
		entry.record.Progress = 100
		entry.record.Stage = "completed"
	}
	if strings.TrimSpace(summary) != "" {
		entry.record.Summary = sanitizeBoundedText(summary, MaxActivityTextRunes)
	}
	entry.record.Error = sanitizeBoundedText(errMsg, MaxActivityTextRunes)
	if strings.TrimSpace(logTail) != "" {
		if cleanLog := sanitizeBoundedLogTail(logTail, MaxActivityLogTailBytes); cleanLog != "" {
			entry.record.LogTail = cleanLog
		}
	}
	entry.record.Cancelable = false
	entry.record.UpdatedAt = ts
	entry.record.FinishedAt = ts
	entry.record.DurationMS = durationMS
	snapshot := cloneActivityRecord(entry.record)
	entry.mu.Unlock()
	if !alreadyTerminal {
		close(entry.done)
	}
	m.persistBestEffort(snapshot)
}

// RecordSync persists a completed/skipped synchronous activity record directly
// into the activity ledger.
func (m *asyncJobManager) RecordSync(ctx context.Context, record ActivityRecord) ActivityRecord {
	if m == nil {
		return ActivityRecord{}
	}
	now := m.currentTime()
	ts := now.Format(time.RFC3339)
	if strings.TrimSpace(record.ID) == "" {
		record.ID = newAsyncTaskID("act")
	}
	if strings.TrimSpace(record.Source) == "" {
		record.Source = ActivitySourceManual
	}
	if strings.TrimSpace(record.StartedAt) == "" {
		record.StartedAt = ts
	}
	if strings.TrimSpace(record.UpdatedAt) == "" {
		record.UpdatedAt = ts
	}
	if isActivityTerminal(record.Status) && strings.TrimSpace(record.FinishedAt) == "" {
		record.FinishedAt = ts
	}
	if record.Status == ActivityStatusSucceeded && record.Progress == 0 {
		record.Progress = 100
	}
	norm := record.Normalized()
	if err := norm.Validate(); err != nil {
		return ActivityRecord{}
	}
	if m.store != nil {
		writeCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()
		if saved, err := m.store.Upsert(writeCtx, norm); err == nil {
			return saved
		}
	}
	return norm
}

func (m *asyncJobManager) persistBestEffort(record ActivityRecord) {
	if m == nil || m.store == nil {
		return
	}
	writeCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_, _ = m.store.Upsert(writeCtx, record)
}

// CancelTask signals cancellation for a queued or running task.
func (m *asyncJobManager) CancelTask(ctx context.Context, taskID string) (ActivityRecord, error) {
	if m == nil {
		return ActivityRecord{}, ErrTaskNotFound
	}
	id := strings.TrimSpace(taskID)
	if id == "" {
		return ActivityRecord{}, ErrTaskNotFound
	}
	m.mu.Lock()
	entry := m.tasks[id]
	m.mu.Unlock()
	if entry == nil {
		if m.store != nil {
			if persisted, found, err := m.store.Get(ctx, id); err == nil && found {
				return persisted, ErrTaskAlreadyFinished
			}
		}
		return ActivityRecord{}, ErrTaskNotFound
	}
	entry.mu.Lock()
	if isActivityTerminal(entry.record.Status) {
		snap := cloneActivityRecord(entry.record)
		entry.mu.Unlock()
		return snap, ErrTaskAlreadyFinished
	}
	if !entry.record.Cancelable || entry.cancel == nil {
		snap := cloneActivityRecord(entry.record)
		entry.mu.Unlock()
		return snap, ErrTaskAlreadyFinished
	}
	entry.cancelReq = true
	entry.record.Stage = "canceling"
	entry.record.UpdatedAt = m.currentTime().Format(time.RFC3339)
	cancelFn := entry.cancel
	snap := cloneActivityRecord(entry.record)
	entry.mu.Unlock()

	cancelFn()
	return snap, nil
}

// GetTask fetches live in-memory task status (including optional typed result)
// or falls back to the persisted activity store so tasks survive page reload.
func (m *asyncJobManager) GetTask(ctx context.Context, taskID string) (asyncTaskResult, bool, error) {
	if m == nil {
		return asyncTaskResult{}, false, nil
	}
	id := strings.TrimSpace(taskID)
	if id == "" {
		return asyncTaskResult{}, false, nil
	}
	m.mu.Lock()
	entry := m.tasks[id]
	m.mu.Unlock()
	if entry != nil {
		entry.mu.Lock()
		res := asyncTaskResult{
			Record: cloneActivityRecord(entry.record),
		}
		if entry.backupRecord != nil {
			copied := *entry.backupRecord
			res.BackupRecord = &copied
		}
		if entry.app != nil {
			copied := *entry.app
			res.App = &copied
		}
		entry.mu.Unlock()
		return res, true, nil
	}
	if m.store != nil {
		rec, found, err := m.store.Get(ctx, id)
		if err != nil {
			return asyncTaskResult{}, false, err
		}
		if found {
			return asyncTaskResult{Record: rec}, true, nil
		}
	}
	return asyncTaskResult{}, false, nil
}

// WaitForTask blocks until taskID finishes or ctx expires.
func (m *asyncJobManager) WaitForTask(ctx context.Context, taskID string) (asyncTaskResult, error) {
	if m == nil {
		return asyncTaskResult{}, ErrTaskNotFound
	}
	m.mu.Lock()
	entry := m.tasks[strings.TrimSpace(taskID)]
	m.mu.Unlock()
	if entry != nil {
		select {
		case <-entry.done:
		case <-ctx.Done():
			return asyncTaskResult{}, ctx.Err()
		}
	}
	res, found, err := m.GetTask(ctx, taskID)
	if err != nil {
		return asyncTaskResult{}, err
	}
	if !found {
		return asyncTaskResult{}, ErrTaskNotFound
	}
	return res, nil
}

// ListActivities merges persisted activity history with live in-memory tasks,
// returning filtered records newest-first alongside the active task slice.
func (m *asyncJobManager) ListActivities(ctx context.Context, filter ActivityFilter) (records []ActivityRecord, active []ActivityRecord, err error) {
	if m == nil {
		return []ActivityRecord{}, []ActivityRecord{}, nil
	}
	byID := map[string]ActivityRecord{}
	if m.store != nil {
		persisted, loadErr := m.store.List(ctx, ActivityFilter{})
		if loadErr != nil {
			err = loadErr
		} else {
			for _, rec := range persisted {
				byID[rec.ID] = rec
			}
		}
	}

	m.mu.Lock()
	entries := make([]*asyncTaskEntry, 0, len(m.tasks))
	for _, entry := range m.tasks {
		entries = append(entries, entry)
	}
	m.mu.Unlock()

	active = []ActivityRecord{}
	for _, entry := range entries {
		entry.mu.Lock()
		rec := cloneActivityRecord(entry.record)
		entry.mu.Unlock()
		byID[rec.ID] = rec
		if !isActivityTerminal(rec.Status) {
			active = append(active, rec)
		}
	}
	sortActivityRecordsNewestFirst(active)

	kindFilter := strings.ToLower(strings.TrimSpace(filter.Kind))
	sourceFilter := strings.ToLower(strings.TrimSpace(filter.Source))
	statusFilter := strings.ToLower(strings.TrimSpace(filter.Status))
	appFilter := strings.TrimSpace(filter.AppID)
	agentFilter := strings.TrimSpace(filter.AgentID)

	records = make([]ActivityRecord, 0, len(byID))
	for _, rec := range byID {
		if kindFilter != "" && rec.Kind != kindFilter {
			continue
		}
		if sourceFilter != "" && rec.Source != sourceFilter {
			continue
		}
		if statusFilter != "" && rec.Status != statusFilter {
			continue
		}
		if appFilter != "" && rec.AppID != appFilter {
			continue
		}
		if agentFilter != "" && rec.AgentID != agentFilter {
			continue
		}
		records = append(records, rec)
	}
	sortActivityRecordsNewestFirst(records)
	if filter.Limit > 0 && len(records) > filter.Limit {
		records = records[:filter.Limit]
	}
	return records, active, err
}

func (m *asyncJobManager) pruneCompletedTasksLocked() {
	if len(m.tasks) <= maxInMemoryCompletedTasks {
		return
	}
	type completedItem struct {
		id        string
		startedAt time.Time
	}
	var completed []completedItem
	for id, entry := range m.tasks {
		entry.mu.Lock()
		terminal := isActivityTerminal(entry.record.Status)
		started := entry.startedAt
		entry.mu.Unlock()
		if terminal {
			completed = append(completed, completedItem{id: id, startedAt: started})
		}
	}
	if len(completed) <= maxInMemoryCompletedTasks/2 {
		return
	}
	// Drop oldest completed entries first while keeping all active tasks.
	for i := 0; i < len(completed); i++ {
		for j := i + 1; j < len(completed); j++ {
			if completed[j].startedAt.Before(completed[i].startedAt) {
				completed[i], completed[j] = completed[j], completed[i]
			}
		}
	}
	drop := len(completed) - (maxInMemoryCompletedTasks / 2)
	for i := 0; i < drop; i++ {
		delete(m.tasks, completed[i].id)
	}
}

// ============================================================================
// In-memory snapshot backends used when no host state store is injected
// (standalone unit tests; production control plane binds hostCapabilityRuntime)
// ============================================================================

type memoryActivitySnapshotStore struct {
	mu       sync.Mutex
	found    bool
	snapshot activityStoreSnapshot
}

func (s *memoryActivitySnapshotStore) LoadActivities(context.Context) (activityStoreSnapshot, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.found {
		return activityStoreSnapshot{}, false, nil
	}
	return cloneActivityStoreSnapshot(s.snapshot), true, nil
}

func (s *memoryActivitySnapshotStore) StoreActivities(_ context.Context, snapshot activityStoreSnapshot) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.snapshot = cloneActivityStoreSnapshot(snapshot)
	s.found = true
	return nil
}

type memoryAppMetaSnapshotStore struct {
	mu       sync.Mutex
	found    bool
	snapshot appMetaStoreSnapshot
}

func (s *memoryAppMetaSnapshotStore) LoadAppMeta(context.Context) (appMetaStoreSnapshot, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.found {
		return appMetaStoreSnapshot{}, false, nil
	}
	return cloneAppMetaStoreSnapshot(s.snapshot), true, nil
}

func (s *memoryAppMetaSnapshotStore) StoreAppMeta(_ context.Context, snapshot appMetaStoreSnapshot) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.snapshot = cloneAppMetaStoreSnapshot(snapshot)
	s.found = true
	return nil
}

type memoryTemplateSnapshotStore struct {
	mu       sync.Mutex
	found    bool
	snapshot templateStoreSnapshot
}

func (s *memoryTemplateSnapshotStore) LoadTemplates(context.Context) (templateStoreSnapshot, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.found {
		return templateStoreSnapshot{}, false, nil
	}
	return cloneTemplateStoreSnapshot(s.snapshot), true, nil
}

func (s *memoryTemplateSnapshotStore) StoreTemplates(_ context.Context, snapshot templateStoreSnapshot) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.snapshot = cloneTemplateStoreSnapshot(snapshot)
	s.found = true
	return nil
}

type memoryScheduleSnapshotStore struct {
	mu    sync.Mutex
	found bool
	state ScheduleState
}

func (s *memoryScheduleSnapshotStore) LoadSchedules(context.Context) (ScheduleState, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.found {
		return ScheduleState{}, false, nil
	}
	return cloneScheduleState(s.state), true, nil
}

func (s *memoryScheduleSnapshotStore) StoreSchedules(_ context.Context, state ScheduleState) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.state = cloneScheduleState(state)
	s.found = true
	return nil
}
