package dockerapp

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	pluginsdk "github.com/sakullla/nginx-reverse-emby/plugin-sdk/go"
)

func TestHostEventEmitterRedactsAndEnforcesContract(t *testing.T) {
	t.Parallel()

	var mu sync.Mutex
	var recorded []pluginsdk.HostRuntimeCall
	client := hostCallFunc(func(_ context.Context, call pluginsdk.HostRuntimeCall, target any) error {
		mu.Lock()
		recorded = append(recorded, call)
		mu.Unlock()
		return copyHostResult(map[string]any{"emitted": true}, target)
	})

	emitter := NewHostEventEmitter(client)
	syntheticAWSKey := "AKIA" + "IOSFODNN7EXAMPLE"
	ok := emitter.Emit(context.Background(), HostEvent{
		Action:     EventActionScheduledBackupFailed,
		Result:     HostEventResultFailure,
		TargetKind: "app",
		TargetID:   "media",
		Metadata: map[string]any{
			"app_id":        "media",
			"db_password":   "super-secret-db-pw",
			"s3_secret_key": syntheticAWSKey,
			"error":         "upload failed https://user:pw123@s3.example.com token=xyz999 unix:///var/run/docker.sock",
			"oversized":     strings.Repeat("z", 6000),
		},
	})
	if !ok {
		t.Fatal("expected Emit to succeed")
	}

	mu.Lock()
	defer mu.Unlock()
	if len(recorded) != 1 {
		t.Fatalf("recorded calls = %d, want 1", len(recorded))
	}
	if recorded[0].Operation != pluginsdk.HostRuntimeEventEmit {
		t.Fatalf("operation = %q, want %q", recorded[0].Operation, pluginsdk.HostRuntimeEventEmit)
	}

	// Verify strict DisallowUnknownFields decoding matches host contract.
	dec := json.NewDecoder(bytes.NewReader(recorded[0].Payload))
	dec.DisallowUnknownFields()
	var wire HostEventPayload
	if err := dec.Decode(&wire); err != nil {
		t.Fatalf("wire payload failed strict decode: %v (payload=%s)", err, string(recorded[0].Payload))
	}
	if wire.Action != EventActionScheduledBackupFailed || wire.Result != HostEventResultFailure || wire.TargetKind != "app" || wire.TargetID != "media" {
		t.Fatalf("unexpected wire fields: %#v", wire)
	}
	if len(wire.Metadata) == 0 || len(wire.Metadata) > MaxHostEventMetadataBytes {
		t.Fatalf("metadata length = %d, want 1..%d", len(wire.Metadata), MaxHostEventMetadataBytes)
	}

	raw := string(recorded[0].Payload)
	for _, forbidden := range []string{"super-secret-db-pw", syntheticAWSKey, "pw123", "xyz999", "docker.sock"} {
		if strings.Contains(raw, forbidden) {
			t.Fatalf("event payload leaked %q: %s", forbidden, raw)
		}
	}
}

func TestHostEventEmitterTransitionDebounce15Minutes(t *testing.T) {
	t.Parallel()

	var emittedCount int
	client := hostCallFunc(func(_ context.Context, call pluginsdk.HostRuntimeCall, target any) error {
		emittedCount++
		return copyHostResult(map[string]any{"emitted": true}, target)
	})

	now := time.Date(2026, 12, 17, 10, 0, 0, 0, time.UTC)
	emitter := NewHostEventEmitter(client)
	emitter.now = func() time.Time { return now }
	ctx := context.Background()

	// Initial observation (already running) does not emit.
	if emitter.ObserveServiceState(ctx, "media", "web", "running", nil) {
		t.Fatal("initial healthy state must not emit")
	}
	// Initial observation of another service already exited must not spam on startup.
	if emitter.ObserveServiceState(ctx, "legacy", "worker", "exited", nil) {
		t.Fatal("initial exited state on startup must not emit")
	}

	// Transition running -> unhealthy emits once.
	if !emitter.ObserveServiceState(ctx, "media", "web", "unhealthy", map[string]any{"agent_id": "agent-1"}) {
		t.Fatal("running -> unhealthy transition should emit")
	}
	if emittedCount != 1 {
		t.Fatalf("emittedCount = %d, want 1", emittedCount)
	}

	// Staying unhealthy does not emit.
	now = now.Add(2 * time.Minute)
	if emitter.ObserveServiceState(ctx, "media", "web", "unhealthy", nil) {
		t.Fatal("steady unhealthy must not re-emit")
	}

	// Flapping running -> unhealthy within 15 minutes is debounced.
	now = now.Add(3 * time.Minute) // t = +5m
	if emitter.ObserveServiceState(ctx, "media", "web", "running", nil) {
		t.Fatal("recovery to running must not emit anomaly")
	}
	now = now.Add(1 * time.Minute) // t = +6m
	if emitter.ObserveServiceState(ctx, "media", "web", "unhealthy", nil) {
		t.Fatal("flap within 15-minute debounce window must be suppressed")
	}
	if emittedCount != 1 {
		t.Fatalf("emittedCount = %d, want 1", emittedCount)
	}

	// Independent service on same app is NOT suppressed by media:web cooldown.
	if emitter.ObserveServiceState(ctx, "media", "db", "running", nil) {
		t.Fatal("db initial running must not emit")
	}
	if !emitter.ObserveServiceState(ctx, "media", "db", "dead", nil) {
		t.Fatal("db running -> dead transition should emit independently")
	}
	if emittedCount != 2 {
		t.Fatalf("emittedCount = %d, want 2", emittedCount)
	}

	// After 15 minutes have elapsed, recovery -> anomaly for media:web emits again.
	now = now.Add(10 * time.Minute) // t = +16m (>15m since t=0)
	_ = emitter.ObserveServiceState(ctx, "media", "web", "running", nil)
	if !emitter.ObserveServiceState(ctx, "media", "web", "exited", nil) {
		t.Fatal("transition after 15-minute cooldown should emit")
	}
	if emittedCount != 3 {
		t.Fatalf("emittedCount = %d, want 3", emittedCount)
	}
}

func TestHostEventEmitterGracefulNoOpOnUnauthorizedOrFailure(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	// Nil emitter and nil client degrade silently.
	var nilEmitter *HostEventEmitter
	if nilEmitter.Emit(ctx, HostEvent{Action: "test", Result: HostEventResultFailure}) {
		t.Fatal("nil emitter should return false")
	}
	if NewHostEventEmitter(nil).Emit(ctx, HostEvent{Action: "test", Result: HostEventResultFailure}) {
		t.Fatal("nil client emitter should return false")
	}

	// Unauthorized host error degrades silently without panic or blocking.
	unauthClient := hostCallFunc(func(_ context.Context, _ pluginsdk.HostRuntimeCall, _ any) error {
		return errors.New("permission event.emit is not granted")
	})
	emitter := NewHostEventEmitter(unauthClient)
	if emitter.EmitAutoUpdateFailure(ctx, "media", "agent-1", "rollout", "failed password=abc", true) {
		t.Fatal("unauthorized host should return false")
	}
	if emitter.EmitScheduledBackupFailure(ctx, "media", "agent-1", "s3-1", "s3 timeout") {
		t.Fatal("failing host should return false")
	}

	// Metadata > 4096 bytes with many keys still produces valid <= 4096B JSON.
	bigMeta := map[string]any{}
	for i := 0; i < 80; i++ {
		bigMeta[strings.Repeat("k", 20)+string(rune('a'+i%26))+string(rune('0'+i/26))] = strings.Repeat("v", 120)
	}
	payload, err := BuildHostEventPayload(HostEvent{
		Action:   EventActionAutoUpdateFailed,
		Result:   HostEventResultFailure,
		Metadata: bigMeta,
	})
	if err != nil {
		t.Fatalf("BuildHostEventPayload failed: %v", err)
	}
	if len(payload.Metadata) > MaxHostEventMetadataBytes || !json.Valid(payload.Metadata) {
		t.Fatalf("bounded metadata invalid or too large: len=%d", len(payload.Metadata))
	}
	if !strings.Contains(string(payload.Metadata), `"truncated":true`) {
		t.Fatalf("expected truncated marker in oversized metadata: %s", string(payload.Metadata))
	}
}
