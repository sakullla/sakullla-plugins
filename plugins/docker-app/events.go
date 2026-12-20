package dockerapp

import (
	"context"
	"encoding/json"
	"errors"
	"sort"
	"strings"
	"sync"
	"time"

	pluginsdk "github.com/sakullla/nginx-reverse-emby/plugin-sdk/go"
)

const (
	MaxHostEventActionBytes        = 190
	MaxHostEventTargetBytes        = 128
	MaxHostEventMetadataBytes      = 4096
	DefaultEventTransitionDebounce = 15 * time.Minute
	maxEventTrackedKeys            = 2048

	HostEventResultSuccess = "success"
	HostEventResultFailure = "failure"
	HostEventResultPending = "pending"

	EventActionContainerAnomaly      = "docker-app.container.anomaly"
	EventActionContainerRecovered    = "docker-app.container.recovered"
	EventActionImageUpdateAvailable  = "docker-app.image.update-available"
	EventActionAutoUpdateSucceeded   = "docker-app.auto-update.succeeded"
	EventActionAutoUpdateFailed      = "docker-app.auto-update.failed"
	EventActionAutoUpdateRolledBack  = "docker-app.auto-update.rolled-back"
	EventActionScheduledBackupFailed = "docker-app.scheduled-backup.failed"
	EventActionBackupFailed          = "docker-app.backup.failed"
	EventActionMigrationCompleted    = "docker-app.migration.completed"
	EventActionMigrationFailed       = "docker-app.migration.failed"
	EventActionNodeOffline           = "docker-app.node.offline"
	EventActionNodeRecovered         = "docker-app.node.recovered"
)

var (
	// ErrHostEventInvalid rejects an event payload that violates host audit limits.
	ErrHostEventInvalid = errors.New("host event payload is invalid")
)

// HostEventPayload matches the host event.emit DisallowUnknownFields contract.
type HostEventPayload struct {
	Action     string          `json:"action"`
	Result     string          `json:"result"`
	TargetKind string          `json:"target_kind,omitempty"`
	TargetID   string          `json:"target_id,omitempty"`
	Metadata   json.RawMessage `json:"metadata,omitempty"`
}

// HostEvent is the ergonomic caller input converted into a redacted HostEventPayload.
type HostEvent struct {
	Action     string
	Result     string
	TargetKind string
	TargetID   string
	Metadata   map[string]any
}

func validHostEventResult(result string) bool {
	switch result {
	case HostEventResultSuccess, HostEventResultFailure, HostEventResultPending:
		return true
	default:
		return false
	}
}

func sanitizeEventHeaderText(raw string, maxBytes int) string {
	cleaned := sanitizeBoundedText(raw, maxBytes)
	for len(cleaned) > maxBytes {
		cleaned = truncateRunes(cleaned, len([]rune(cleaned))-1)
	}
	return cleaned
}

func redactMetadataValue(value any, depth int) any {
	if depth > 6 {
		return "[truncated]"
	}
	switch typed := value.(type) {
	case nil:
		return nil
	case bool, int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64, float32, float64:
		return typed
	case string:
		return sanitizeBoundedText(typed, 512)
	case []string:
		limit := len(typed)
		if limit > 32 {
			limit = 32
		}
		out := make([]string, limit)
		for i := 0; i < limit; i++ {
			out[i] = sanitizeBoundedText(typed[i], 256)
		}
		return out
	case []any:
		limit := len(typed)
		if limit > 32 {
			limit = 32
		}
		out := make([]any, limit)
		for i := 0; i < limit; i++ {
			out[i] = redactMetadataValue(typed[i], depth+1)
		}
		return out
	case map[string]string:
		out := make(map[string]any, len(typed))
		for k, v := range typed {
			cleanKey := sanitizeEventHeaderText(k, 64)
			if cleanKey == "" {
				continue
			}
			if sensitiveEnvironmentName(cleanKey) || isLocalDockerHandleKey(cleanKey) {
				out[cleanKey] = "[redacted]"
				continue
			}
			out[cleanKey] = sanitizeBoundedText(v, 512)
		}
		return out
	case map[string]any:
		out := make(map[string]any, len(typed))
		for k, v := range typed {
			cleanKey := sanitizeEventHeaderText(k, 64)
			if cleanKey == "" {
				continue
			}
			if sensitiveEnvironmentName(cleanKey) || isLocalDockerHandleKey(cleanKey) {
				out[cleanKey] = "[redacted]"
				continue
			}
			out[cleanKey] = redactMetadataValue(v, depth+1)
		}
		return out
	default:
		encoded, err := json.Marshal(typed)
		if err != nil {
			return "[unserializable]"
		}
		return sanitizeBoundedText(string(encoded), 256)
	}
}

func marshalBoundedEventMetadata(metadata map[string]any) json.RawMessage {
	if len(metadata) == 0 {
		return json.RawMessage(`{}`)
	}
	redacted, _ := redactMetadataValue(metadata, 0).(map[string]any)
	if len(redacted) == 0 {
		return json.RawMessage(`{}`)
	}
	if encoded, err := json.Marshal(redacted); err == nil && len(encoded) <= MaxHostEventMetadataBytes {
		return json.RawMessage(encoded)
	}

	// Pass 1: tighten string values in deterministic key order.
	keys := make([]string, 0, len(redacted))
	for k := range redacted {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	compact := make(map[string]any, len(redacted)+1)
	for _, k := range keys {
		switch v := redacted[k].(type) {
		case string:
			compact[k] = truncateRunes(v, 128)
		default:
			compact[k] = v
		}
	}
	compact["truncated"] = true
	if encoded, err := json.Marshal(compact); err == nil && len(encoded) <= MaxHostEventMetadataBytes {
		return json.RawMessage(encoded)
	}

	// Pass 2: greedily include keys in sorted order up to the 4096-byte budget.
	bounded := map[string]any{"truncated": true}
	for _, k := range keys {
		if k == "truncated" {
			continue
		}
		candidate := make(map[string]any, len(bounded)+1)
		for bk, bv := range bounded {
			candidate[bk] = bv
		}
		val := compact[k]
		if strVal, ok := val.(string); ok {
			val = truncateRunes(strVal, 64)
		}
		candidate[k] = val
		if encoded, err := json.Marshal(candidate); err == nil && len(encoded) <= MaxHostEventMetadataBytes {
			bounded = candidate
		}
	}
	encoded, err := json.Marshal(bounded)
	if err != nil || len(encoded) > MaxHostEventMetadataBytes {
		return json.RawMessage(`{"truncated":true}`)
	}
	return json.RawMessage(encoded)
}

// BuildHostEventPayload validates, redacts, and bounds a HostEvent into the wire payload.
func BuildHostEventPayload(event HostEvent) (HostEventPayload, error) {
	action := sanitizeEventHeaderText(event.Action, MaxHostEventActionBytes)
	result := strings.ToLower(strings.TrimSpace(event.Result))
	if action == "" || !validHostEventResult(result) {
		return HostEventPayload{}, ErrHostEventInvalid
	}
	payload := HostEventPayload{
		Action:     action,
		Result:     result,
		TargetKind: sanitizeEventHeaderText(event.TargetKind, MaxHostEventTargetBytes),
		TargetID:   sanitizeEventHeaderText(event.TargetID, MaxHostEventTargetBytes),
		Metadata:   marshalBoundedEventMetadata(event.Metadata),
	}
	if err := payload.Validate(); err != nil {
		return HostEventPayload{}, err
	}
	return payload, nil
}

// Validate checks a wire HostEventPayload against the host event.emit contract.
func (payload HostEventPayload) Validate() error {
	if payload.Action == "" || len(payload.Action) > MaxHostEventActionBytes || strings.ContainsAny(payload.Action, "\r\n\x00") {
		return ErrHostEventInvalid
	}
	if !validHostEventResult(payload.Result) {
		return ErrHostEventInvalid
	}
	if len(payload.TargetKind) > MaxHostEventTargetBytes || strings.ContainsAny(payload.TargetKind, "\r\n\x00") {
		return ErrHostEventInvalid
	}
	if len(payload.TargetID) > MaxHostEventTargetBytes || strings.ContainsAny(payload.TargetID, "\r\n\x00") {
		return ErrHostEventInvalid
	}
	if len(payload.Metadata) > MaxHostEventMetadataBytes {
		return ErrHostEventInvalid
	}
	if len(payload.Metadata) > 0 && !json.Valid(payload.Metadata) {
		return ErrHostEventInvalid
	}
	return nil
}

// EmitEvent sends one validated payload to the host event.emit endpoint.
func (runtime *hostCapabilityRuntime) EmitEvent(ctx context.Context, payload HostEventPayload) (bool, error) {
	if runtime == nil || runtime.client == nil {
		return false, ErrTypedHandlesUnavailable
	}
	if err := payload.Validate(); err != nil {
		return false, err
	}
	var response struct {
		Emitted bool `json:"emitted"`
	}
	if err := callHost(ctx, runtime.client, pluginsdk.HostRuntimeEventEmit, payload, &response); err != nil {
		return false, err
	}
	return response.Emitted, nil
}

// NewEventEmitter creates a HostEventEmitter bound to this runtime's host client.
func (runtime *hostCapabilityRuntime) NewEventEmitter() *HostEventEmitter {
	if runtime == nil || runtime.client == nil {
		return NewHostEventEmitter(nil)
	}
	return NewHostEventEmitter(runtime.client)
}

// HostEventEmitter emits redacted, bounded audit events through host event.emit
// with 15-minute transition debounce and graceful no-op fallback on failure.
type HostEventEmitter struct {
	mu            sync.Mutex
	client        hostRuntimeCaller
	debounce      time.Duration
	now           func() time.Time
	lastState     map[string]string
	lastNodeState map[string]bool
	lastEmittedAt map[string]time.Time
}

// NewHostEventEmitter constructs an emitter backed by client. A nil client is
// valid and degrades silently to a no-op.
func NewHostEventEmitter(client hostRuntimeCaller) *HostEventEmitter {
	return &HostEventEmitter{
		client:        client,
		debounce:      DefaultEventTransitionDebounce,
		now:           time.Now,
		lastState:     map[string]string{},
		lastNodeState: map[string]bool{},
		lastEmittedAt: map[string]time.Time{},
	}
}

func (e *HostEventEmitter) currentTime() time.Time {
	if e != nil && e.now != nil {
		return e.now()
	}
	return time.Now()
}

func (e *HostEventEmitter) debounceWindow() time.Duration {
	if e != nil && e.debounce > 0 {
		return e.debounce
	}
	return DefaultEventTransitionDebounce
}

// Emit redacts and emits event to the host. When the emitter/client is absent,
// the host rejects event.emit (e.g. unauthorized), or any transport error occurs,
// Emit degrades gracefully to a no-op and returns false.
func (e *HostEventEmitter) Emit(ctx context.Context, event HostEvent) bool {
	if e == nil || e.client == nil || ctx == nil {
		return false
	}
	payload, err := BuildHostEventPayload(event)
	if err != nil {
		return false
	}
	var response struct {
		Emitted bool `json:"emitted"`
	}
	if err := callHost(ctx, e.client, pluginsdk.HostRuntimeEventEmit, payload, &response); err != nil {
		return false
	}
	return response.Emitted
}

// EmitDebounced emits event at most once per debounceKey within the cooldown
// window (15 minutes by default).
func (e *HostEventEmitter) EmitDebounced(ctx context.Context, debounceKey string, event HostEvent) bool {
	if e == nil || e.client == nil || ctx == nil {
		return false
	}
	key := strings.TrimSpace(debounceKey)
	if key == "" {
		return e.Emit(ctx, event)
	}
	now := e.currentTime()
	window := e.debounceWindow()

	e.mu.Lock()
	if lastAt, exists := e.lastEmittedAt[key]; exists && now.Sub(lastAt) < window {
		e.mu.Unlock()
		return false
	}
	if len(e.lastEmittedAt) >= maxEventTrackedKeys {
		e.pruneCooldownLocked(now, window)
	}
	e.lastEmittedAt[key] = now
	e.mu.Unlock()

	return e.Emit(ctx, event)
}

func (e *HostEventEmitter) pruneCooldownLocked(now time.Time, window time.Duration) {
	for k, ts := range e.lastEmittedAt {
		if now.Sub(ts) >= window {
			delete(e.lastEmittedAt, k)
		}
	}
	if len(e.lastEmittedAt) >= maxEventTrackedKeys {
		e.lastEmittedAt = map[string]time.Time{}
	}
}

func isAnomalousContainerState(state string) bool {
	switch strings.ToLower(strings.TrimSpace(state)) {
	case "unhealthy", "exited", "dead":
		return true
	default:
		return false
	}
}

func isHealthyContainerState(state string) bool {
	switch strings.ToLower(strings.TrimSpace(state)) {
	case "running", "healthy":
		return true
	default:
		return false
	}
}

// ObserveServiceTransition tracks container state transitions for appID:service,
// returning ("anomaly", emitted) on normal->anomalous transitions and
// ("recovered", emitted) on anomalous->running/healthy transitions.
func (e *HostEventEmitter) ObserveServiceTransition(ctx context.Context, appID, service, state string, extra map[string]any, emitRecoveryHostEvent bool) (string, bool) {
	if e == nil {
		return "", false
	}
	normApp := strings.TrimSpace(appID)
	normSvc := strings.TrimSpace(service)
	normState := strings.ToLower(strings.TrimSpace(state))
	if normApp == "" || normSvc == "" || normState == "" {
		return "", false
	}
	key := normApp + ":" + normSvc
	now := e.currentTime()
	window := e.debounceWindow()

	e.mu.Lock()
	prev, seen := e.lastState[key]
	if !seen && len(e.lastState) >= maxEventTrackedKeys {
		e.lastState = map[string]string{}
	}
	e.lastState[key] = normState
	if !seen {
		e.mu.Unlock()
		return "", false
	}
	isAnomalyTransition := !isAnomalousContainerState(prev) && isAnomalousContainerState(normState)
	isRecoveryTransition := isAnomalousContainerState(prev) && isHealthyContainerState(normState)
	if !isAnomalyTransition && !isRecoveryTransition {
		e.mu.Unlock()
		return "", false
	}
	if isAnomalyTransition {
		if lastAt, exists := e.lastEmittedAt[key]; exists && now.Sub(lastAt) < window {
			e.mu.Unlock()
			return "", false
		}
		if len(e.lastEmittedAt) >= maxEventTrackedKeys {
			e.pruneCooldownLocked(now, window)
		}
		e.lastEmittedAt[key] = now
		e.mu.Unlock()

		meta := make(map[string]any, len(extra)+4)
		for k, v := range extra {
			meta[k] = v
		}
		meta["app_id"] = normApp
		meta["service"] = normSvc
		meta["previous_state"] = prev
		meta["state"] = normState

		emitted := e.Emit(ctx, HostEvent{
			Action:     EventActionContainerAnomaly,
			Result:     HostEventResultFailure,
			TargetKind: "service",
			TargetID:   normApp + "/" + normSvc,
			Metadata:   meta,
		})
		return "anomaly", emitted
	}

	// Recovery transition (anomalous -> running/healthy).
	recoveryKey := "recovery:" + key
	if lastAt, exists := e.lastEmittedAt[recoveryKey]; exists && now.Sub(lastAt) < window {
		e.mu.Unlock()
		return "", false
	}
	if len(e.lastEmittedAt) >= maxEventTrackedKeys {
		e.pruneCooldownLocked(now, window)
	}
	e.lastEmittedAt[recoveryKey] = now
	e.mu.Unlock()

	emitted := false
	if emitRecoveryHostEvent {
		meta := make(map[string]any, len(extra)+4)
		for k, v := range extra {
			meta[k] = v
		}
		meta["app_id"] = normApp
		meta["service"] = normSvc
		meta["previous_state"] = prev
		meta["state"] = normState
		emitted = e.Emit(ctx, HostEvent{
			Action:     EventActionContainerRecovered,
			Result:     HostEventResultSuccess,
			TargetKind: "service",
			TargetID:   normApp + "/" + normSvc,
			Metadata:   meta,
		})
	}
	return "recovered", emitted
}

// ObserveServiceState tracks container state transitions for appID:service and
// emits a redacted anomaly event when transitioning from a healthy/normal state
// into unhealthy, exited, or dead, subject to the 15-minute cooldown debounce.
func (e *HostEventEmitter) ObserveServiceState(ctx context.Context, appID, service, state string, extra map[string]any) bool {
	transition, emitted := e.ObserveServiceTransition(ctx, appID, service, state, extra, false)
	return transition == "anomaly" && emitted
}

// ObserveNodeAvailability tracks online/ready transitions per agentID and emits
// a debounced node offline or recovery event on state changes.
func (e *HostEventEmitter) ObserveNodeAvailability(ctx context.Context, agentID string, available bool, reason string) (string, bool) {
	if e == nil {
		return "", false
	}
	normAgent := strings.TrimSpace(agentID)
	if normAgent == "" {
		return "", false
	}
	now := e.currentTime()
	window := e.debounceWindow()

	e.mu.Lock()
	if e.lastNodeState == nil {
		e.lastNodeState = map[string]bool{}
	}
	prev, seen := e.lastNodeState[normAgent]
	if !seen && len(e.lastNodeState) >= maxEventTrackedKeys {
		e.lastNodeState = map[string]bool{}
	}
	e.lastNodeState[normAgent] = available
	if !seen || prev == available {
		e.mu.Unlock()
		return "", false
	}
	transition := "offline"
	if available {
		transition = "recovered"
	}
	cooldownKey := "node:" + transition + ":" + normAgent
	if lastAt, exists := e.lastEmittedAt[cooldownKey]; exists && now.Sub(lastAt) < window {
		e.mu.Unlock()
		return "", false
	}
	if len(e.lastEmittedAt) >= maxEventTrackedKeys {
		e.pruneCooldownLocked(now, window)
	}
	e.lastEmittedAt[cooldownKey] = now
	e.mu.Unlock()

	action := EventActionNodeOffline
	result := HostEventResultFailure
	if available {
		action = EventActionNodeRecovered
		result = HostEventResultSuccess
	}
	emitted := e.Emit(ctx, HostEvent{
		Action:     action,
		Result:     result,
		TargetKind: "node",
		TargetID:   normAgent,
		Metadata: map[string]any{
			"agent_id":  normAgent,
			"available": available,
			"reason":    reason,
		},
	})
	return transition, emitted
}

// EmitAutoUpdateSuccess emits a redacted audit event when background auto-update succeeds.
func (e *HostEventEmitter) EmitAutoUpdateSuccess(ctx context.Context, appID, agentID string, serviceCount int) bool {
	return e.Emit(ctx, HostEvent{
		Action:     EventActionAutoUpdateSucceeded,
		Result:     HostEventResultSuccess,
		TargetKind: "app",
		TargetID:   strings.TrimSpace(appID),
		Metadata: map[string]any{
			"app_id":        strings.TrimSpace(appID),
			"agent_id":      strings.TrimSpace(agentID),
			"service_count": serviceCount,
		},
	})
}

// EmitBackupFailure emits a redacted audit event when a manual backup fails.
func (e *HostEventEmitter) EmitBackupFailure(ctx context.Context, appID, agentID, repoID, errMsg string) bool {
	return e.Emit(ctx, HostEvent{
		Action:     EventActionBackupFailed,
		Result:     HostEventResultFailure,
		TargetKind: "app",
		TargetID:   strings.TrimSpace(appID),
		Metadata: map[string]any{
			"app_id":        strings.TrimSpace(appID),
			"agent_id":      strings.TrimSpace(agentID),
			"repository_id": strings.TrimSpace(repoID),
			"error":         errMsg,
		},
	})
}

// EmitAutoUpdateFailure emits a redacted audit event when background auto-update
// fails or triggers an automatic rollback.
func (e *HostEventEmitter) EmitAutoUpdateFailure(ctx context.Context, appID, agentID, stage, errMsg string, rolledBack bool) bool {
	action := EventActionAutoUpdateFailed
	if rolledBack {
		action = EventActionAutoUpdateRolledBack
	}
	return e.Emit(ctx, HostEvent{
		Action:     action,
		Result:     HostEventResultFailure,
		TargetKind: "app",
		TargetID:   strings.TrimSpace(appID),
		Metadata: map[string]any{
			"app_id":      strings.TrimSpace(appID),
			"agent_id":    strings.TrimSpace(agentID),
			"stage":       strings.TrimSpace(stage),
			"rolled_back": rolledBack,
			"error":       errMsg,
		},
	})
}

// EmitScheduledBackupFailure emits a redacted audit event when a scheduled backup fails.
func (e *HostEventEmitter) EmitScheduledBackupFailure(ctx context.Context, appID, agentID, repoID, errMsg string) bool {
	return e.Emit(ctx, HostEvent{
		Action:     EventActionScheduledBackupFailed,
		Result:     HostEventResultFailure,
		TargetKind: "app",
		TargetID:   strings.TrimSpace(appID),
		Metadata: map[string]any{
			"app_id":        strings.TrimSpace(appID),
			"agent_id":      strings.TrimSpace(agentID),
			"repository_id": strings.TrimSpace(repoID),
			"error":         errMsg,
		},
	})
}
