package dockerapp

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestAsyncJobManagerBoundedConcurrencyAndQueueing(t *testing.T) {
	t.Parallel()
	backend := &memoryActivitySnapshotStore{}
	store := newPersistedActivityStore(backend)
	mgr := newAsyncJobManager(store, 2, nil)
	defer mgr.ResetLifecycle()

	var current int32
	var peak int32
	release := make(chan struct{})
	started := make(chan string, 5)

	ids := make([]string, 0, 5)
	for i := 0; i < 5; i++ {
		appID := fmt.Sprintf("app-%d", i)
		rec, err := mgr.Submit(asyncTaskSpec{
			Kind:       TaskKindBackupRun,
			Source:     ActivitySourceManual,
			AppID:      appID,
			AgentID:    "agent-1",
			Summary:    "backup " + appID,
			LockAppID:  appID,
			Cancelable: true,
		}, func(ctx context.Context, rep *taskProgressReporter) error {
			n := atomic.AddInt32(&current, 1)
			for {
				p := atomic.LoadInt32(&peak)
				if n <= p || atomic.CompareAndSwapInt32(&peak, p, n) {
					break
				}
			}
			started <- appID
			rep.Update("working", 50, "running "+appID)
			select {
			case <-release:
			case <-ctx.Done():
				atomic.AddInt32(&current, -1)
				return ctx.Err()
			}
			atomic.AddInt32(&current, -1)
			return nil
		})
		if err != nil {
			t.Fatalf("submit %d failed: %v", i, err)
		}
		ids = append(ids, rec.ID)
	}

	// Exactly 2 tasks should start while semaphore is held.
	<-started
	<-started
	select {
	case extra := <-started:
		t.Fatalf("semaphore limit exceeded: %s started concurrently", extra)
	case <-time.After(40 * time.Millisecond):
	}

	close(release)
	for _, id := range ids {
		res, err := mgr.WaitForTask(context.Background(), id)
		if err != nil {
			t.Fatalf("wait %s: %v", id, err)
		}
		if res.Record.Status != ActivityStatusSucceeded || res.Record.Progress != 100 {
			t.Fatalf("task %s = %#v, want succeeded/100", id, res.Record)
		}
	}
	if got := atomic.LoadInt32(&peak); got > 2 {
		t.Fatalf("peak concurrency = %d, want <= 2", got)
	}
}

func TestAsyncJobManagerPerAppMutexAndPersistenceAcrossReload(t *testing.T) {
	t.Parallel()
	backend := &memoryActivitySnapshotStore{}
	store := newPersistedActivityStore(backend)
	mgr := newAsyncJobManager(store, 4, nil)
	defer mgr.ResetLifecycle()

	block := make(chan struct{})
	running := make(chan struct{})
	first, err := mgr.Submit(asyncTaskSpec{
		Kind:       TaskKindBackupRun,
		Source:     ActivitySourceManual,
		AppID:      "media",
		AgentID:    "agent-1",
		Summary:    "backup media",
		LockAppID:  "media",
		Cancelable: true,
	}, func(ctx context.Context, rep *taskProgressReporter) error {
		close(running)
		<-block
		rep.Update("uploading", 80, "uploading")
		return nil
	})
	if err != nil {
		t.Fatalf("first submit failed: %v", err)
	}
	<-running

	// Second task for same app must fail fast with ErrAppOperationInProgress.
	if _, err := mgr.Submit(asyncTaskSpec{
		Kind:      TaskKindBackupRun,
		AppID:     "media",
		LockAppID: "media",
	}, func(context.Context, *taskProgressReporter) error { return nil }); !errors.Is(err, ErrAppOperationInProgress) {
		t.Fatalf("concurrent same-app submit err = %v, want ErrAppOperationInProgress", err)
	}

	// Task for a different app succeeds concurrently.
	other, err := mgr.Submit(asyncTaskSpec{
		Kind:      TaskKindBackupRun,
		AppID:     "blog",
		AgentID:   "agent-1",
		LockAppID: "blog",
	}, func(context.Context, *taskProgressReporter) error { return nil })
	if err != nil {
		t.Fatalf("different-app submit failed: %v", err)
	}
	if _, err := mgr.WaitForTask(context.Background(), other.ID); err != nil {
		t.Fatalf("wait other: %v", err)
	}

	close(block)
	if _, err := mgr.WaitForTask(context.Background(), first.ID); err != nil {
		t.Fatalf("wait first: %v", err)
	}

	// Lock is released once the task finishes.
	if mgr.IsAppLocked("media") {
		t.Fatal("media lock leaked after completion")
	}

	// Simulate page reload / controller restart with a brand new asyncJobManager
	// pointing at the same persisted activity store.
	reloaded := newAsyncJobManager(newPersistedActivityStore(backend), 4, nil)
	defer reloaded.ResetLifecycle()
	got, found, err := reloaded.GetTask(context.Background(), first.ID)
	if err != nil || !found || got.Record.Status != ActivityStatusSucceeded {
		t.Fatalf("reloaded GetTask = (%#v, %v, %v), want succeeded", got, found, err)
	}
	list, active, err := reloaded.ListActivities(context.Background(), ActivityFilter{AppID: "media"})
	if err != nil || len(active) != 0 || len(list) != 1 || list[0].ID != first.ID {
		t.Fatalf("reloaded ListActivities = (%#v, %#v, %v)", list, active, err)
	}
}

func TestAsyncJobManagerCancelRunningAndQueuedTasks(t *testing.T) {
	t.Parallel()
	backend := &memoryActivitySnapshotStore{}
	store := newPersistedActivityStore(backend)
	mgr := newAsyncJobManager(store, 1, nil)
	defer mgr.ResetLifecycle()

	started := make(chan struct{})
	first, err := mgr.Submit(asyncTaskSpec{
		Kind:       TaskKindBackupRestore,
		AppID:      "media",
		AgentID:    "agent-1",
		LockAppID:  "media",
		Cancelable: true,
	}, func(ctx context.Context, _ *taskProgressReporter) error {
		close(started)
		<-ctx.Done()
		return ctx.Err()
	})
	if err != nil {
		t.Fatalf("submit first: %v", err)
	}
	<-started

	// Queue a second task while concurrency=1 slot is occupied.
	second, err := mgr.Submit(asyncTaskSpec{
		Kind:       TaskKindBackupRun,
		AppID:      "blog",
		AgentID:    "agent-1",
		LockAppID:  "blog",
		Cancelable: true,
	}, func(ctx context.Context, _ *taskProgressReporter) error {
		return nil
	})
	if err != nil {
		t.Fatalf("submit second: %v", err)
	}

	// Cancel the queued task first.
	if _, err := mgr.CancelTask(context.Background(), second.ID); err != nil {
		t.Fatalf("cancel queued task: %v", err)
	}
	res2, err := mgr.WaitForTask(context.Background(), second.ID)
	if err != nil || res2.Record.Status != ActivityStatusCanceled {
		t.Fatalf("queued task after cancel = (%#v, %v), want canceled", res2, err)
	}

	// Cancel the running task.
	if _, err := mgr.CancelTask(context.Background(), first.ID); err != nil {
		t.Fatalf("cancel running task: %v", err)
	}
	res1, err := mgr.WaitForTask(context.Background(), first.ID)
	if err != nil || res1.Record.Status != ActivityStatusCanceled {
		t.Fatalf("running task after cancel = (%#v, %v), want canceled", res1, err)
	}

	// Canceling an already-finished task returns ErrTaskAlreadyFinished.
	if _, err := mgr.CancelTask(context.Background(), first.ID); !errors.Is(err, ErrTaskAlreadyFinished) {
		t.Fatalf("re-cancel err = %v, want ErrTaskAlreadyFinished", err)
	}
	// Unknown task returns ErrTaskNotFound.
	if _, err := mgr.CancelTask(context.Background(), "missing-task"); !errors.Is(err, ErrTaskNotFound) {
		t.Fatalf("unknown cancel err = %v, want ErrTaskNotFound", err)
	}

	// Verify both locks were released after cancellation.
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		if mgr.IsAppLocked("media") || mgr.IsAppLocked("blog") {
			t.Errorf("app lock leaked after cancel")
		}
	}()
	wg.Wait()
}

type slowTerminalLedger struct {
	memoryActivitySnapshotStore
	writing chan struct{}
	resume  chan struct{}
}

func (s *slowTerminalLedger) StoreActivities(ctx context.Context, snapshot activityStoreSnapshot) error {
	if len(snapshot.Records) == 1 && isActivityTerminal(snapshot.Records[0].Status) {
		close(s.writing)
		select {
		case <-s.resume:
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	return s.memoryActivitySnapshotStore.StoreActivities(ctx, snapshot)
}

func TestAsyncJobManagerAllowsImmediateRetryDuringTerminalSave(t *testing.T) {
	t.Parallel()
	ledger := &slowTerminalLedger{writing: make(chan struct{}), resume: make(chan struct{})}
	mgr := newAsyncJobManager(newPersistedActivityStore(ledger), 1, nil)
	defer mgr.ResetLifecycle()
	releaseWrite := sync.OnceFunc(func() { close(ledger.resume) })
	defer releaseWrite()
	apps := []string{"source", "destination"}
	task, err := mgr.Submit(asyncTaskSpec{Kind: TaskKindAppMigrate, AppID: apps[0], LockAppIDs: apps, Summary: "migrate"},
		func(context.Context, *taskProgressReporter) error {
			return errors.New("transfer interrupted")
		})
	if err != nil {
		t.Fatal(err)
	}
	select {
	case <-ledger.writing:
	case <-time.After(3 * time.Second):
		t.Fatal("terminal save never started")
	}
	current, found, err := mgr.GetTask(t.Context(), task.ID)
	if err != nil || !found || current.Record.Status != ActivityStatusFailed {
		t.Fatalf("task during save = %+v, %v, %v", current, found, err)
	}
	unlock, ok := mgr.TryLockApps(apps, "retry")
	if !ok {
		t.Fatal("terminal task still holds app locks")
	}
	defer unlock()
	releaseWrite()
	if _, err := mgr.WaitForTask(t.Context(), task.ID); err != nil {
		t.Fatal(err)
	}
}
