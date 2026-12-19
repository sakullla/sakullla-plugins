package dockerapp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	pluginsdk "github.com/sakullla/nginx-reverse-emby/plugin-sdk/go"
)

func newMockHostStateClient(t *testing.T) (hostRuntimeCaller, func(string) json.RawMessage) {
	t.Helper()
	var mu sync.Mutex
	kv := map[string]json.RawMessage{}
	client := hostCallFunc(func(_ context.Context, call pluginsdk.HostRuntimeCall, target any) error {
		mu.Lock()
		defer mu.Unlock()
		switch call.Operation {
		case "state.get":
			var req struct {
				Key string `json:"key"`
			}
			if err := json.Unmarshal(call.Payload, &req); err != nil {
				return err
			}
			val, ok := kv[req.Key]
			if !ok {
				return copyHostResult(map[string]any{"found": false}, target)
			}
			return copyHostResult(map[string]any{"found": true, "value": val}, target)
		case "state.put":
			var req struct {
				Key   string          `json:"key"`
				Value json.RawMessage `json:"value"`
			}
			if err := json.Unmarshal(call.Payload, &req); err != nil {
				return err
			}
			if len(req.Value) > MaxConfigBytes {
				return errors.New("state value exceeds 1 MiB")
			}
			kv[req.Key] = append(json.RawMessage(nil), req.Value...)
			return copyHostResult(map[string]any{"stored": true}, target)
		default:
			return fmt.Errorf("unexpected operation %q", call.Operation)
		}
	})
	readRaw := func(key string) json.RawMessage {
		mu.Lock()
		defer mu.Unlock()
		return append(json.RawMessage(nil), kv[key]...)
	}
	return client, readRaw
}

func TestActivityStoreFIFOAndRedaction(t *testing.T) {
	t.Parallel()

	client, readRaw := newMockHostStateClient(t)
	runtime := newHostCapabilityRuntime(client)
	store := newPersistedActivityStore(runtime)
	ctx := context.Background()

	base := time.Date(2026, 12, 17, 10, 0, 0, 0, time.UTC)
	for i := 0; i < MaxActivityRecords+15; i++ {
		rec := ActivityRecord{
			ID:        fmt.Sprintf("task-%03d", i),
			Kind:      "backup",
			Source:    ActivitySourceSchedule,
			Status:    ActivityStatusSucceeded,
			Stage:     "done",
			Progress:  100,
			AppID:     "media",
			AgentID:   "agent-1",
			Summary:   fmt.Sprintf("completed backup #%d with password=supersecret123 https://admin:topsecret@s3.example.com /var/run/docker.sock", i),
			Error:     "Bearer eyJhbGciOiJIUzI1NiJ9.token.sig",
			StartedAt: base.Add(time.Duration(i) * time.Minute).Format(time.RFC3339),
		}
		if _, err := store.Upsert(ctx, rec); err != nil {
			t.Fatalf("Upsert(%d) failed: %v", i, err)
		}
	}

	listed, err := store.List(ctx, ActivityFilter{})
	if err != nil {
		t.Fatalf("List failed: %v", err)
	}
	if len(listed) != MaxActivityRecords {
		t.Fatalf("len(listed) = %d, want %d", len(listed), MaxActivityRecords)
	}
	// Newest must be task-214, oldest retained must be task-015 (FIFO evicted 000..014).
	if listed[0].ID != "task-214" {
		t.Fatalf("newest ID = %q, want task-214", listed[0].ID)
	}
	if listed[len(listed)-1].ID != "task-015" {
		t.Fatalf("oldest retained ID = %q, want task-015", listed[len(listed)-1].ID)
	}
	if _, found, err := store.Get(ctx, "task-000"); err != nil || found {
		t.Fatalf("evicted task-000 still present: found=%v err=%v", found, err)
	}

	// Verify persisted JSON has zero leaked secrets or docker.sock markers.
	raw := string(readRaw(pluginActivitiesStateKey))
	for _, secret := range []string{"supersecret123", "topsecret", "eyJhbGciOiJIUzI1NiJ9", "docker.sock"} {
		if strings.Contains(raw, secret) {
			t.Fatalf("persisted activities leaked %q: %s", secret, raw)
		}
	}
	if len(raw) > MaxConfigBytes {
		t.Fatalf("persisted activities size %d > %d", len(raw), MaxConfigBytes)
	}
}

func TestActivityStoreUpsertUpdateFilterAndValidation(t *testing.T) {
	t.Parallel()

	client, _ := newMockHostStateClient(t)
	store := newPersistedActivityStore(newHostCapabilityRuntime(client))
	ctx := context.Background()
	started := time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC)

	created, err := store.Upsert(ctx, ActivityRecord{
		ID:         "batch-1",
		Kind:       "batch",
		Source:     ActivitySourceManual,
		Status:     ActivityStatusRunning,
		Stage:      "restarting",
		Progress:   50,
		StartedAt:  started.Format(time.RFC3339),
		Cancelable: true,
		Items: []ActivityItem{
			{AppID: "web", AgentID: "agent-1", Status: ActivityStatusSucceeded, Summary: "ok"},
			{AppID: "db", AgentID: "agent-1", Status: ActivityStatusFailed, Error: "token=abc123"},
		},
	})
	if err != nil {
		t.Fatalf("Upsert failed: %v", err)
	}
	if strings.Contains(created.Items[1].Error, "abc123") {
		t.Fatalf("item error leaked secret: %q", created.Items[1].Error)
	}

	// Update existing record in place.
	created.Status = ActivityStatusSucceeded
	created.Progress = 100
	created.FinishedAt = started.Add(12 * time.Second).Format(time.RFC3339)
	created.DurationMS = 12000
	if _, err := store.Upsert(ctx, created); err != nil {
		t.Fatalf("Upsert update failed: %v", err)
	}

	got, found, err := store.Get(ctx, "batch-1")
	if err != nil || !found {
		t.Fatalf("Get failed: found=%v err=%v", found, err)
	}
	if got.Status != ActivityStatusSucceeded || got.Progress != 100 || got.DurationMS != 12000 {
		t.Fatalf("updated record = %#v", got)
	}

	// Filtering.
	filtered, err := store.List(ctx, ActivityFilter{Kind: "batch", Status: ActivityStatusSucceeded, Limit: 5})
	if err != nil || len(filtered) != 1 {
		t.Fatalf("filtered = %#v err=%v", filtered, err)
	}
	empty, err := store.List(ctx, ActivityFilter{Status: ActivityStatusFailed})
	if err != nil || len(empty) != 0 {
		t.Fatalf("empty filter = %#v err=%v", empty, err)
	}

	// Validation rejects bad inputs.
	badCases := []ActivityRecord{
		{ID: "", Kind: "deploy", Status: ActivityStatusRunning, StartedAt: started.Format(time.RFC3339)},
		{ID: "x", Kind: "BAD KIND!", Status: ActivityStatusRunning, StartedAt: started.Format(time.RFC3339)},
		{ID: "x", Kind: "deploy", Status: "bogus", StartedAt: started.Format(time.RFC3339)},
		{ID: "x", Kind: "deploy", Status: ActivityStatusRunning, Progress: 101, StartedAt: started.Format(time.RFC3339)},
		{ID: "x", Kind: "deploy", Status: ActivityStatusRunning, AppID: "../evil", StartedAt: started.Format(time.RFC3339)},
		{ID: "x", Kind: "deploy", Status: ActivityStatusRunning, StartedAt: "not-a-time"},
		{ID: "x", Kind: "deploy", Status: ActivityStatusRunning, DurationMS: -1, StartedAt: started.Format(time.RFC3339)},
	}
	for i, bad := range badCases {
		if _, err := store.Upsert(ctx, bad); !errors.Is(err, ErrActivityRecordInvalid) {
			t.Fatalf("bad case %d err = %v, want ErrActivityRecordInvalid", i, err)
		}
	}

	// Localized CJK stage (>64 UTF-8 bytes, <=64 runes) must pass Normalized + Validate + Load.
	cjkStage := strings.Repeat("归档数据卷", 12) // 60 runes, 180 bytes
	savedCJK, err := store.Upsert(ctx, ActivityRecord{
		ID:        "cjk-stage-1",
		Kind:      "backup",
		Source:    ActivitySourceManual,
		Status:    ActivityStatusRunning,
		Stage:     cjkStage,
		StartedAt: started.Add(time.Minute).Format(time.RFC3339),
	})
	if err != nil {
		t.Fatalf("Upsert with 60-rune CJK stage failed: %v", err)
	}
	if savedCJK.Stage != cjkStage {
		t.Fatalf("savedCJK.Stage = %q, want %q", savedCJK.Stage, cjkStage)
	}
	// Over-64-rune CJK stage is truncated cleanly to 64 runes and still passes Validate.
	longCJKStage := strings.Repeat("备份阶段", 20) // 80 runes
	savedLongCJK, err := store.Upsert(ctx, ActivityRecord{
		ID:        "cjk-stage-2",
		Kind:      "backup",
		Source:    ActivitySourceManual,
		Status:    ActivityStatusRunning,
		Stage:     longCJKStage,
		StartedAt: started.Add(2 * time.Minute).Format(time.RFC3339),
	})
	if err != nil {
		t.Fatalf("Upsert with 80-rune CJK stage failed: %v", err)
	}
	if len([]rune(savedLongCJK.Stage)) != MaxActivityStageLength {
		t.Fatalf("truncated rune count = %d, want %d", len([]rune(savedLongCJK.Stage)), MaxActivityStageLength)
	}
}

func TestActivityStoreConcurrentAccess(t *testing.T) {
	t.Parallel()

	client, _ := newMockHostStateClient(t)
	store := newPersistedActivityStore(newHostCapabilityRuntime(client))
	ctx := context.Background()
	base := time.Date(2026, 12, 17, 8, 0, 0, 0, time.UTC)

	var wg sync.WaitGroup
	for g := 0; g < 16; g++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			_, err := store.Upsert(ctx, ActivityRecord{
				ID:        fmt.Sprintf("concurrent-%02d", idx),
				Kind:      "restart",
				Source:    ActivitySourceManual,
				Status:    ActivityStatusSucceeded,
				StartedAt: base.Add(time.Duration(idx) * time.Second).Format(time.RFC3339),
			})
			if err != nil {
				t.Errorf("concurrent upsert %d failed: %v", idx, err)
			}
		}(g)
	}
	wg.Wait()

	records, err := store.List(ctx, ActivityFilter{})
	if err != nil || len(records) != 16 {
		t.Fatalf("len(records) = %d err=%v, want 16", len(records), err)
	}
}

func TestActivityLogTailRedactsSecretsAndRespects4KiBBudget(t *testing.T) {
	t.Parallel()

	client, _ := newMockHostStateClient(t)
	store := newPersistedActivityStore(newHostCapabilityRuntime(client))
	ctx := context.Background()
	started := time.Date(2026, 12, 19, 9, 0, 0, 0, time.UTC)

	longPrefix := strings.Repeat("pulling layer 1234567890abcdef\n", 200) // > 6 KiB
	secretLine := "env DB_PASSWORD=super-secret-value Bearer topsecret-jwt /var/run/docker.sock\n"
	tailMarker := "Container web Started\n"
	saved, err := store.Upsert(ctx, ActivityRecord{
		ID:        "deploy-log-1",
		Kind:      TaskKindAppDeploy,
		Source:    ActivitySourceManual,
		Status:    ActivityStatusRunning,
		Stage:     "pulling",
		Progress:  45,
		LogTail:   longPrefix + secretLine + tailMarker,
		StartedAt: started.Format(time.RFC3339),
	})
	if err != nil {
		t.Fatalf("Upsert with LogTail failed: %v", err)
	}
	if len(saved.LogTail) == 0 || len(saved.LogTail) > MaxActivityLogTailBytes {
		t.Fatalf("saved.LogTail len=%d, want (0, %d]", len(saved.LogTail), MaxActivityLogTailBytes)
	}
	if !strings.Contains(saved.LogTail, "Container web Started") {
		t.Fatalf("saved.LogTail missing trailing marker: %q", saved.LogTail)
	}
	for _, leaked := range []string{"super-secret-value", "topsecret-jwt", "/var/run/docker.sock"} {
		if strings.Contains(saved.LogTail, leaked) {
			t.Fatalf("saved.LogTail leaked %q: %q", leaked, saved.LogTail)
		}
	}
}
