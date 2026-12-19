package dockerapp

import (
	"context"
	"encoding/json"
	"errors"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

const (
	pluginActivitiesStateKey = "activities"

	MaxActivityRecords      = 200
	MaxActivityItems        = 128
	MaxActivityTextRunes    = 240
	MaxActivityStageLength  = 64
	MaxActivityLogTailBytes = 4096

	ActivitySourceManual   = "manual"
	ActivitySourceSchedule = "schedule"
	ActivitySourceSystem   = "system"

	ActivityStatusQueued    = "queued"
	ActivityStatusRunning   = "running"
	ActivityStatusSucceeded = "succeeded"
	ActivityStatusFailed    = "failed"
	ActivityStatusSkipped   = "skipped"
	ActivityStatusCanceled  = "canceled"
)

var (
	// ErrActivityRecordInvalid rejects malformed activity entries before storage.
	ErrActivityRecordInvalid = errors.New("activity record is invalid")

	activityKindPattern  = regexp.MustCompile(`^[a-z0-9][a-z0-9._:-]{0,63}$`)
	authHeaderPattern    = regexp.MustCompile(`(?i)\b(bearer|basic)\s+[A-Za-z0-9._~+/=-]+`)
	urlUserInfoPattern   = regexp.MustCompile(`(?i)(https?://)([^:@/\s]+):([^@/\s]+)@`)
	awsAccessKeyPattern  = regexp.MustCompile(`\bAKIA[0-9A-Z]{16}\b`)
	privateKeyPEMPattern = regexp.MustCompile(`(?s)-----BEGIN [A-Z0-9 ]*PRIVATE KEY-----.*?-----END [A-Z0-9 ]*PRIVATE KEY-----`)
)

// redactSecretText removes common secret material and local Docker socket markers
// from text persisted into control-plane stores or emitted to host audit events.
func redactSecretText(text string) string {
	if text == "" {
		return ""
	}
	cleaned := privateKeyPEMPattern.ReplaceAllString(text, "***")
	cleaned = urlUserInfoPattern.ReplaceAllString(cleaned, "${1}***:***@")
	cleaned = authHeaderPattern.ReplaceAllString(cleaned, "${1} ***")
	cleaned = awsAccessKeyPattern.ReplaceAllString(cleaned, "***")
	cleaned = secretAssignmentPattern.ReplaceAllString(cleaned, "${1}***")
	cleaned = redactLocalDockerMarkers(cleaned)
	return cleaned
}

// sanitizeBoundedText scrubs secrets, collapses control/whitespace characters,
// and truncates safely on UTF-8 rune boundaries to maxRunes.
func sanitizeBoundedText(text string, maxRunes int) string {
	if text == "" || maxRunes <= 0 {
		return ""
	}
	cleaned := redactSecretText(text)
	var b strings.Builder
	b.Grow(len(cleaned))
	for _, r := range cleaned {
		switch {
		case r == 0 || r == 0x7f:
			continue
		case r == '\r' || r == '\n' || r == '\t':
			b.WriteByte(' ')
		case r < 0x20:
			continue
		default:
			b.WriteRune(r)
		}
	}
	normalized := strings.Join(strings.Fields(b.String()), " ")
	return truncateRunes(normalized, maxRunes)
}

func truncateRunes(text string, maxRunes int) string {
	if maxRunes <= 0 || text == "" {
		return ""
	}
	if utf8.RuneCountInString(text) <= maxRunes {
		return text
	}
	var out strings.Builder
	count := 0
	for _, r := range text {
		if count >= maxRunes {
			break
		}
		out.WriteRune(r)
		count++
	}
	return strings.TrimSpace(out.String())
}

// sanitizeBoundedLogTail scrubs secrets and control bytes while preserving line
// breaks, keeping only the trailing maxBytes bytes on valid UTF-8 boundaries.
func sanitizeBoundedLogTail(text string, maxBytes int) string {
	if text == "" || maxBytes <= 0 {
		return ""
	}
	cleaned := redactDeployLog(redactSecretText(normalizeDeployLogChunk(text)))
	var b strings.Builder
	b.Grow(len(cleaned))
	for _, r := range cleaned {
		switch {
		case r == '\n' || r == '\t':
			b.WriteRune(r)
		case r < 0x20 || r == 0x7f:
			continue
		default:
			b.WriteRune(r)
		}
	}
	out := strings.TrimRight(b.String(), " \t\n")
	if len(out) <= maxBytes {
		return out
	}
	cut := len(out) - maxBytes
	for cut < len(out) && !utf8.RuneStart(out[cut]) {
		cut++
	}
	tail := out[cut:]
	if nl := strings.IndexByte(tail, '\n'); nl >= 0 && nl+1 < len(tail) {
		tail = tail[nl+1:]
	}
	return strings.TrimLeft(tail, "\n")
}

// ActivityItem records one per-app outcome inside a batch activity record.
type ActivityItem struct {
	AppID   string `json:"app_id"`
	AgentID string `json:"agent_id,omitempty"`
	Status  string `json:"status"`
	Summary string `json:"summary,omitempty"`
	Error   string `json:"error,omitempty"`
}

// ActivityRecord is one persisted activity or async task entry under the
// "activities" control-plane state key.
type ActivityRecord struct {
	ID         string         `json:"id"`
	Kind       string         `json:"kind"`
	Source     string         `json:"source"`
	Status     string         `json:"status"`
	Stage      string         `json:"stage,omitempty"`
	Progress   int            `json:"progress,omitempty"`
	AppID      string         `json:"app_id,omitempty"`
	AgentID    string         `json:"agent_id,omitempty"`
	Service    string         `json:"service,omitempty"`
	Summary    string         `json:"summary,omitempty"`
	Error      string         `json:"error,omitempty"`
	LogTail    string         `json:"log_tail,omitempty"`
	StartedAt  string         `json:"started_at"`
	UpdatedAt  string         `json:"updated_at,omitempty"`
	FinishedAt string         `json:"finished_at,omitempty"`
	DurationMS int64          `json:"duration_ms,omitempty"`
	Cancelable bool           `json:"cancelable,omitempty"`
	Items      []ActivityItem `json:"items,omitempty"`
}

// ActivityFilter narrows persisted activity listings.
type ActivityFilter struct {
	Kind    string
	Source  string
	Status  string
	AppID   string
	AgentID string
	Limit   int
}

func validActivitySource(source string) bool {
	switch source {
	case ActivitySourceManual, ActivitySourceSchedule, ActivitySourceSystem:
		return true
	default:
		return false
	}
}

func validActivityStatus(status string) bool {
	switch status {
	case ActivityStatusQueued, ActivityStatusRunning, ActivityStatusSucceeded,
		ActivityStatusFailed, ActivityStatusSkipped, ActivityStatusCanceled:
		return true
	default:
		return false
	}
}

// Normalized returns a secret-redacted copy of record with trimmed fields.
func (record ActivityRecord) Normalized() ActivityRecord {
	out := record
	out.ID = strings.TrimSpace(out.ID)
	out.Kind = strings.ToLower(strings.TrimSpace(out.Kind))
	out.Source = strings.ToLower(strings.TrimSpace(out.Source))
	if out.Source == "" {
		out.Source = ActivitySourceManual
	}
	out.Status = strings.ToLower(strings.TrimSpace(out.Status))
	out.Stage = sanitizeBoundedText(out.Stage, MaxActivityStageLength)
	out.AppID = strings.TrimSpace(out.AppID)
	out.AgentID = strings.TrimSpace(out.AgentID)
	out.Service = strings.TrimSpace(out.Service)
	out.Summary = sanitizeBoundedText(out.Summary, MaxActivityTextRunes)
	out.Error = sanitizeBoundedText(out.Error, MaxActivityTextRunes)
	out.LogTail = sanitizeBoundedLogTail(out.LogTail, MaxActivityLogTailBytes)
	out.StartedAt = strings.TrimSpace(out.StartedAt)
	out.UpdatedAt = strings.TrimSpace(out.UpdatedAt)
	out.FinishedAt = strings.TrimSpace(out.FinishedAt)
	if len(record.Items) > 0 {
		items := make([]ActivityItem, len(record.Items))
		for i, item := range record.Items {
			items[i] = ActivityItem{
				AppID:   strings.TrimSpace(item.AppID),
				AgentID: strings.TrimSpace(item.AgentID),
				Status:  strings.ToLower(strings.TrimSpace(item.Status)),
				Summary: sanitizeBoundedText(item.Summary, MaxActivityTextRunes),
				Error:   sanitizeBoundedText(item.Error, MaxActivityTextRunes),
			}
		}
		out.Items = items
	} else {
		out.Items = nil
	}
	return out
}

// Validate checks one activity record against bounded secret-free constraints.
func (record ActivityRecord) Validate() error {
	if !boundedText(record.ID, 128) {
		return ErrActivityRecordInvalid
	}
	if !activityKindPattern.MatchString(record.Kind) {
		return ErrActivityRecordInvalid
	}
	if !validActivitySource(record.Source) || !validActivityStatus(record.Status) {
		return ErrActivityRecordInvalid
	}
	if record.Stage != "" && !validPlainMetaText(record.Stage, MaxActivityStageLength) {
		return ErrActivityRecordInvalid
	}
	if record.Progress < 0 || record.Progress > 100 {
		return ErrActivityRecordInvalid
	}
	if record.AppID != "" && !validID(record.AppID) {
		return ErrActivityRecordInvalid
	}
	if record.AgentID != "" && !validAgentID(record.AgentID) {
		return ErrActivityRecordInvalid
	}
	if record.Service != "" && !boundedText(record.Service, 64) {
		return ErrActivityRecordInvalid
	}
	if _, err := time.Parse(time.RFC3339, record.StartedAt); err != nil {
		return ErrActivityRecordInvalid
	}
	if record.UpdatedAt != "" {
		if _, err := time.Parse(time.RFC3339, record.UpdatedAt); err != nil {
			return ErrActivityRecordInvalid
		}
	}
	if record.FinishedAt != "" {
		if _, err := time.Parse(time.RFC3339, record.FinishedAt); err != nil {
			return ErrActivityRecordInvalid
		}
	}
	if record.DurationMS < 0 {
		return ErrActivityRecordInvalid
	}
	if len(record.LogTail) > MaxActivityLogTailBytes {
		return ErrBoundExceeded
	}
	if len(record.Items) > MaxActivityItems {
		return ErrBoundExceeded
	}
	for _, item := range record.Items {
		if !validID(item.AppID) {
			return ErrActivityRecordInvalid
		}
		if item.AgentID != "" && !validAgentID(item.AgentID) {
			return ErrActivityRecordInvalid
		}
		if !validActivityStatus(item.Status) {
			return ErrActivityRecordInvalid
		}
	}
	return nil
}

func cloneActivityRecord(record ActivityRecord) ActivityRecord {
	cloned := record
	if len(record.Items) > 0 {
		cloned.Items = append([]ActivityItem(nil), record.Items...)
	}
	return cloned
}

type activityStoreSnapshot struct {
	Records []ActivityRecord `json:"records"`
}

func emptyActivityStoreSnapshot() activityStoreSnapshot {
	return activityStoreSnapshot{Records: []ActivityRecord{}}
}

func cloneActivityStoreSnapshot(snapshot activityStoreSnapshot) activityStoreSnapshot {
	if len(snapshot.Records) == 0 {
		return emptyActivityStoreSnapshot()
	}
	cloned := make([]ActivityRecord, len(snapshot.Records))
	for i, record := range snapshot.Records {
		cloned[i] = cloneActivityRecord(record)
	}
	return activityStoreSnapshot{Records: cloned}
}

func sortActivityRecordsNewestFirst(records []ActivityRecord) {
	sort.Slice(records, func(i, j int) bool {
		ti, erri := time.Parse(time.RFC3339, records[i].StartedAt)
		tj, errj := time.Parse(time.RFC3339, records[j].StartedAt)
		if erri == nil && errj == nil && !ti.Equal(tj) {
			return ti.After(tj)
		}
		if records[i].StartedAt != records[j].StartedAt {
			return records[i].StartedAt > records[j].StartedAt
		}
		return records[i].ID > records[j].ID
	})
}

func trimActivitiesFIFO(records []ActivityRecord) ([]ActivityRecord, error) {
	if len(records) == 0 {
		return []ActivityRecord{}, nil
	}
	ordered := make([]ActivityRecord, len(records))
	for i, r := range records {
		ordered[i] = cloneActivityRecord(r)
	}
	sortActivityRecordsNewestFirst(ordered)
	if len(ordered) > MaxActivityRecords {
		ordered = ordered[:MaxActivityRecords]
	}
	for len(ordered) > 0 {
		encoded, err := json.Marshal(activityStoreSnapshot{Records: ordered})
		if err != nil {
			return nil, ErrActivityRecordInvalid
		}
		if len(encoded) <= MaxConfigBytes {
			return ordered, nil
		}
		// Drop the oldest entry (at the tail since ordered newest-first).
		ordered = ordered[:len(ordered)-1]
	}
	return nil, ErrBoundExceeded
}

type activitySnapshotStore interface {
	LoadActivities(context.Context) (activityStoreSnapshot, bool, error)
	StoreActivities(context.Context, activityStoreSnapshot) error
}

// persistedActivityStore serializes activity ledger mutations over the
// control-plane host state store with strict FIFO and 1 MiB bounds.
type persistedActivityStore struct {
	mu      sync.Mutex
	backend activitySnapshotStore
}

func newPersistedActivityStore(backend activitySnapshotStore) *persistedActivityStore {
	if backend == nil {
		return nil
	}
	return &persistedActivityStore{backend: backend}
}

// List returns persisted activities sorted newest-first, optionally filtered.
func (s *persistedActivityStore) List(ctx context.Context, filter ActivityFilter) ([]ActivityRecord, error) {
	if s == nil {
		return nil, ErrTypedHandlesUnavailable
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	snapshot, err := s.loadSnapshot(ctx)
	if err != nil {
		return nil, err
	}
	kindFilter := strings.ToLower(strings.TrimSpace(filter.Kind))
	sourceFilter := strings.ToLower(strings.TrimSpace(filter.Source))
	statusFilter := strings.ToLower(strings.TrimSpace(filter.Status))
	appFilter := strings.TrimSpace(filter.AppID)
	agentFilter := strings.TrimSpace(filter.AgentID)

	result := make([]ActivityRecord, 0, len(snapshot.Records))
	for _, record := range snapshot.Records {
		if kindFilter != "" && record.Kind != kindFilter {
			continue
		}
		if sourceFilter != "" && record.Source != sourceFilter {
			continue
		}
		if statusFilter != "" && record.Status != statusFilter {
			continue
		}
		if appFilter != "" && record.AppID != appFilter {
			continue
		}
		if agentFilter != "" && record.AgentID != agentFilter {
			continue
		}
		result = append(result, cloneActivityRecord(record))
	}
	sortActivityRecordsNewestFirst(result)
	if filter.Limit > 0 && len(result) > filter.Limit {
		result = result[:filter.Limit]
	}
	return result, nil
}

// Get fetches one persisted activity record by ID.
func (s *persistedActivityStore) Get(ctx context.Context, id string) (ActivityRecord, bool, error) {
	if s == nil {
		return ActivityRecord{}, false, ErrTypedHandlesUnavailable
	}
	trimmed := strings.TrimSpace(id)
	if trimmed == "" {
		return ActivityRecord{}, false, nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	snapshot, err := s.loadSnapshot(ctx)
	if err != nil {
		return ActivityRecord{}, false, err
	}
	for _, record := range snapshot.Records {
		if record.ID == trimmed {
			return cloneActivityRecord(record), true, nil
		}
	}
	return ActivityRecord{}, false, nil
}

// Upsert validates, sanitizes, and inserts or updates one activity record,
// evicting the oldest entries FIFO when the ledger exceeds MaxActivityRecords
// or the 1 MiB snapshot budget.
func (s *persistedActivityStore) Upsert(ctx context.Context, raw ActivityRecord) (ActivityRecord, error) {
	if s == nil {
		return ActivityRecord{}, ErrTypedHandlesUnavailable
	}
	record := raw.Normalized()
	if err := record.Validate(); err != nil {
		return ActivityRecord{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	snapshot, err := s.loadSnapshot(ctx)
	if err != nil {
		return ActivityRecord{}, err
	}
	replaced := false
	for i := range snapshot.Records {
		if snapshot.Records[i].ID == record.ID {
			snapshot.Records[i] = cloneActivityRecord(record)
			replaced = true
			break
		}
	}
	if !replaced {
		snapshot.Records = append(snapshot.Records, cloneActivityRecord(record))
	}
	trimmed, err := trimActivitiesFIFO(snapshot.Records)
	if err != nil {
		return ActivityRecord{}, err
	}
	snapshot.Records = trimmed
	if err := s.persist(ctx, snapshot); err != nil {
		return ActivityRecord{}, err
	}
	return cloneActivityRecord(record), nil
}

func (s *persistedActivityStore) loadSnapshot(ctx context.Context) (activityStoreSnapshot, error) {
	if s.backend == nil {
		return activityStoreSnapshot{}, ErrTypedHandlesUnavailable
	}
	snapshot, found, err := s.backend.LoadActivities(ctx)
	if err != nil {
		return activityStoreSnapshot{}, err
	}
	if !found {
		return emptyActivityStoreSnapshot(), nil
	}
	if len(snapshot.Records) > MaxActivityRecords {
		return activityStoreSnapshot{}, ErrTypedHandlesUnavailable
	}
	return cloneActivityStoreSnapshot(snapshot), nil
}

func (s *persistedActivityStore) persist(ctx context.Context, snapshot activityStoreSnapshot) error {
	if s.backend == nil {
		return ErrTypedHandlesUnavailable
	}
	if len(snapshot.Records) > MaxActivityRecords {
		return ErrBoundExceeded
	}
	return s.backend.StoreActivities(ctx, cloneActivityStoreSnapshot(snapshot))
}

func (runtime *hostCapabilityRuntime) LoadActivities(ctx context.Context) (activityStoreSnapshot, bool, error) {
	if runtime == nil || runtime.client == nil {
		return activityStoreSnapshot{}, false, ErrTypedHandlesUnavailable
	}
	var response struct {
		Found bool            `json:"found"`
		Value json.RawMessage `json:"value"`
	}
	if err := callHost(ctx, runtime.client, "state.get", map[string]any{"key": pluginActivitiesStateKey}, &response); err != nil {
		return activityStoreSnapshot{}, false, err
	}
	if !response.Found {
		return activityStoreSnapshot{}, false, nil
	}
	var snapshot activityStoreSnapshot
	if len(response.Value) == 0 || json.Unmarshal(response.Value, &snapshot) != nil || len(snapshot.Records) > MaxActivityRecords {
		return activityStoreSnapshot{}, false, ErrTypedHandlesUnavailable
	}
	for i := range snapshot.Records {
		snapshot.Records[i] = snapshot.Records[i].Normalized()
		if snapshot.Records[i].Validate() != nil {
			return activityStoreSnapshot{}, false, ErrTypedHandlesUnavailable
		}
	}
	return cloneActivityStoreSnapshot(snapshot), true, nil
}

func (runtime *hostCapabilityRuntime) StoreActivities(ctx context.Context, snapshot activityStoreSnapshot) error {
	cloned := cloneActivityStoreSnapshot(snapshot)
	if runtime == nil || runtime.client == nil || len(cloned.Records) > MaxActivityRecords {
		return ErrTypedHandlesUnavailable
	}
	for i := range cloned.Records {
		cloned.Records[i] = cloned.Records[i].Normalized()
		if cloned.Records[i].Validate() != nil {
			return ErrActivityRecordInvalid
		}
	}
	value, err := json.Marshal(cloned)
	if err != nil {
		return ErrTypedHandlesUnavailable
	}
	if len(value) > MaxConfigBytes {
		return ErrBoundExceeded
	}
	var response struct {
		Stored bool `json:"stored"`
	}
	if err := callHost(ctx, runtime.client, "state.put", map[string]any{"key": pluginActivitiesStateKey, "value": json.RawMessage(value)}, &response); err != nil {
		return err
	}
	if !response.Stored {
		return ErrTypedHandlesUnavailable
	}
	return nil
}
