package dockerapp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"
)

const (
	pluginSchedulesStateKey = "schedules"

	DefaultBackupKeepLast          = 7
	MinBackupKeepLast              = 1
	MaxBackupKeepLast              = 64
	MaxBackupAgeDays               = 365
	DefaultAutoUpdateIntervalHours = 6
	MaxAutoUpdateIntervalHours     = 168
	MaxAutoUpdateDelayHours        = 168
	MaxFirstSeenEntries            = 1024
)

var (
	// ErrScheduleInvalid rejects malformed backup or auto-update schedule policies.
	ErrScheduleInvalid = errors.New("schedule configuration is invalid")
)

// BackupSchedulePolicy defines a global default or per-app scheduled backup policy.
type BackupSchedulePolicy struct {
	HostBinds          []string `json:"host_binds,omitempty"`
	Enabled            bool     `json:"enabled"`
	Cron               string   `json:"cron,omitempty"`
	RepositoryID       string   `json:"repository_id,omitempty"`
	KeepLast           int      `json:"keep_last,omitempty"`
	MaxAgeDays         int      `json:"max_age_days,omitempty"`
	StopForConsistency bool     `json:"stop_for_consistency,omitempty"`
	LastRunAt          string   `json:"last_run_at,omitempty"`
	LastStatus         string   `json:"last_status,omitempty"`
	LastError          string   `json:"last_error,omitempty"`
}

// AutoUpdateSchedulePolicy defines global or effective background auto-update rules.
type AutoUpdateSchedulePolicy struct {
	Enabled            bool   `json:"enabled"`
	Cron               string `json:"cron,omitempty"`
	IntervalHours      int    `json:"interval_hours,omitempty"`
	WindowStart        string `json:"window_start,omitempty"`
	WindowEnd          string `json:"window_end,omitempty"`
	DelayHours         int    `json:"delay_hours,omitempty"`
	BackupBeforeUpdate bool   `json:"backup_before_update,omitempty"`
	LastCheckAt        string `json:"last_check_at,omitempty"`
	LastUpdateAt       string `json:"last_update_at,omitempty"`
	LastStatus         string `json:"last_status,omitempty"`
	LastError          string `json:"last_error,omitempty"`
}

// AutoUpdateAppOverride defines per-app overrides on top of global AutoUpdateSchedulePolicy.
type AutoUpdateAppOverride struct {
	Enabled            *bool  `json:"enabled,omitempty"`
	Cron               string `json:"cron,omitempty"`
	IntervalHours      *int   `json:"interval_hours,omitempty"`
	WindowStart        string `json:"window_start,omitempty"`
	WindowEnd          string `json:"window_end,omitempty"`
	DelayHours         *int   `json:"delay_hours,omitempty"`
	BackupBeforeUpdate *bool  `json:"backup_before_update,omitempty"`
	LastCheckAt        string `json:"last_check_at,omitempty"`
	LastUpdateAt       string `json:"last_update_at,omitempty"`
	LastStatus         string `json:"last_status,omitempty"`
	LastError          string `json:"last_error,omitempty"`
}

// BackupRunStatus records the latest scheduled backup outcome for one app.
type BackupRunStatus struct {
	LastRunAt  string `json:"last_run_at,omitempty"`
	LastStatus string `json:"last_status,omitempty"`
	LastError  string `json:"last_error,omitempty"`
}

// ScheduleState is the persisted snapshot under the "schedules" control-plane KV key.
type ScheduleState struct {
	BackupDefault  BackupSchedulePolicy             `json:"backup_default"`
	BackupApps     map[string]BackupSchedulePolicy  `json:"backup_apps,omitempty"`
	BackupLastRuns map[string]BackupRunStatus       `json:"backup_last_runs,omitempty"`
	AutoUpdate     AutoUpdateSchedulePolicy         `json:"auto_update"`
	AutoUpdateApps map[string]AutoUpdateAppOverride `json:"auto_update_apps,omitempty"`
	FirstSeen      map[string]string                `json:"first_seen,omitempty"`
}

func emptyScheduleState() ScheduleState {
	return ScheduleState{
		BackupApps:     map[string]BackupSchedulePolicy{},
		BackupLastRuns: map[string]BackupRunStatus{},
		AutoUpdateApps: map[string]AutoUpdateAppOverride{},
		FirstSeen:      map[string]string{},
	}
}

func cloneIntPtr(v *int) *int {
	if v == nil {
		return nil
	}
	copied := *v
	return &copied
}

func cloneAutoUpdateAppOverride(override AutoUpdateAppOverride) AutoUpdateAppOverride {
	out := override
	out.Enabled = cloneBool(override.Enabled)
	out.IntervalHours = cloneIntPtr(override.IntervalHours)
	out.DelayHours = cloneIntPtr(override.DelayHours)
	out.BackupBeforeUpdate = cloneBool(override.BackupBeforeUpdate)
	return out
}

func cloneScheduleState(state ScheduleState) ScheduleState {
	out := emptyScheduleState()
	out.BackupDefault = state.BackupDefault
	for id, policy := range state.BackupApps {
		policy.HostBinds = append([]string(nil), policy.HostBinds...)
		out.BackupApps[id] = policy
	}
	for id, run := range state.BackupLastRuns {
		out.BackupLastRuns[id] = run
	}
	out.AutoUpdate = state.AutoUpdate
	for id, override := range state.AutoUpdateApps {
		out.AutoUpdateApps[id] = cloneAutoUpdateAppOverride(override)
	}
	for k, v := range state.FirstSeen {
		out.FirstSeen[k] = v
	}
	return out
}

func validScheduleStatus(status string) bool {
	switch status {
	case "", ActivityStatusRunning, ActivityStatusSucceeded, ActivityStatusFailed, ActivityStatusSkipped:
		return true
	default:
		return false
	}
}

func normalizeBackupSchedulePolicy(raw BackupSchedulePolicy) (BackupSchedulePolicy, error) {
	out := raw
	if !validHostSelection(raw.HostBinds) {
		return BackupSchedulePolicy{}, ErrScheduleInvalid
	}
	out.HostBinds = append([]string(nil), raw.HostBinds...)
	out.Cron = strings.TrimSpace(out.Cron)
	out.RepositoryID = strings.TrimSpace(out.RepositoryID)
	out.LastRunAt = strings.TrimSpace(out.LastRunAt)
	out.LastStatus = strings.ToLower(strings.TrimSpace(out.LastStatus))
	out.LastError = sanitizeBoundedText(out.LastError, MaxActivityTextRunes)

	if out.Cron != "" {
		sched, err := ParseCron(out.Cron)
		if err != nil {
			return BackupSchedulePolicy{}, ErrScheduleInvalid
		}
		out.Cron = sched.String()
	} else if out.Enabled {
		return BackupSchedulePolicy{}, ErrScheduleInvalid
	}
	if out.RepositoryID != "" && !validBackupRepoID(out.RepositoryID) {
		return BackupSchedulePolicy{}, ErrScheduleInvalid
	}
	if out.KeepLast < 0 || out.KeepLast > MaxBackupKeepLast {
		return BackupSchedulePolicy{}, ErrScheduleInvalid
	}
	if out.Enabled && out.KeepLast == 0 {
		out.KeepLast = DefaultBackupKeepLast
	}
	if out.MaxAgeDays < 0 || out.MaxAgeDays > MaxBackupAgeDays {
		return BackupSchedulePolicy{}, ErrScheduleInvalid
	}
	if out.LastRunAt != "" {
		if _, err := time.Parse(time.RFC3339, out.LastRunAt); err != nil {
			return BackupSchedulePolicy{}, ErrScheduleInvalid
		}
	}
	if !validScheduleStatus(out.LastStatus) {
		return BackupSchedulePolicy{}, ErrScheduleInvalid
	}
	return out, nil
}

func normalizeAutoUpdateSchedulePolicy(raw AutoUpdateSchedulePolicy) (AutoUpdateSchedulePolicy, error) {
	out := raw
	out.Cron = strings.TrimSpace(out.Cron)
	out.WindowStart = strings.TrimSpace(out.WindowStart)
	out.WindowEnd = strings.TrimSpace(out.WindowEnd)
	out.LastCheckAt = strings.TrimSpace(out.LastCheckAt)
	out.LastUpdateAt = strings.TrimSpace(out.LastUpdateAt)
	out.LastStatus = strings.ToLower(strings.TrimSpace(out.LastStatus))
	out.LastError = sanitizeBoundedText(out.LastError, MaxActivityTextRunes)

	if out.Cron != "" {
		sched, err := ParseCron(out.Cron)
		if err != nil {
			return AutoUpdateSchedulePolicy{}, ErrScheduleInvalid
		}
		out.Cron = sched.String()
	}
	if out.IntervalHours < 0 || out.IntervalHours > MaxAutoUpdateIntervalHours {
		return AutoUpdateSchedulePolicy{}, ErrScheduleInvalid
	}
	if out.Enabled && out.Cron == "" && out.IntervalHours == 0 {
		out.IntervalHours = DefaultAutoUpdateIntervalHours
	}
	win, err := ParseMaintenanceWindow(out.WindowStart, out.WindowEnd)
	if err != nil {
		return AutoUpdateSchedulePolicy{}, ErrScheduleInvalid
	}
	out.WindowStart = win.Start
	out.WindowEnd = win.End
	if out.DelayHours < 0 || out.DelayHours > MaxAutoUpdateDelayHours {
		return AutoUpdateSchedulePolicy{}, ErrScheduleInvalid
	}
	if out.LastCheckAt != "" {
		if _, err := time.Parse(time.RFC3339, out.LastCheckAt); err != nil {
			return AutoUpdateSchedulePolicy{}, ErrScheduleInvalid
		}
	}
	if out.LastUpdateAt != "" {
		if _, err := time.Parse(time.RFC3339, out.LastUpdateAt); err != nil {
			return AutoUpdateSchedulePolicy{}, ErrScheduleInvalid
		}
	}
	if !validScheduleStatus(out.LastStatus) {
		return AutoUpdateSchedulePolicy{}, ErrScheduleInvalid
	}
	return out, nil
}

func normalizeAutoUpdateAppOverride(raw AutoUpdateAppOverride) (AutoUpdateAppOverride, error) {
	out := cloneAutoUpdateAppOverride(raw)
	out.Cron = strings.TrimSpace(out.Cron)
	out.WindowStart = strings.TrimSpace(out.WindowStart)
	out.WindowEnd = strings.TrimSpace(out.WindowEnd)
	out.LastCheckAt = strings.TrimSpace(out.LastCheckAt)
	out.LastUpdateAt = strings.TrimSpace(out.LastUpdateAt)
	out.LastStatus = strings.ToLower(strings.TrimSpace(out.LastStatus))
	out.LastError = sanitizeBoundedText(out.LastError, MaxActivityTextRunes)

	if out.Cron != "" {
		sched, err := ParseCron(out.Cron)
		if err != nil {
			return AutoUpdateAppOverride{}, ErrScheduleInvalid
		}
		out.Cron = sched.String()
	}
	if out.IntervalHours != nil && (*out.IntervalHours < 1 || *out.IntervalHours > MaxAutoUpdateIntervalHours) {
		return AutoUpdateAppOverride{}, ErrScheduleInvalid
	}
	win, err := ParseMaintenanceWindow(out.WindowStart, out.WindowEnd)
	if err != nil {
		return AutoUpdateAppOverride{}, ErrScheduleInvalid
	}
	out.WindowStart = win.Start
	out.WindowEnd = win.End
	if out.DelayHours != nil && (*out.DelayHours < 0 || *out.DelayHours > MaxAutoUpdateDelayHours) {
		return AutoUpdateAppOverride{}, ErrScheduleInvalid
	}
	if out.LastCheckAt != "" {
		if _, err := time.Parse(time.RFC3339, out.LastCheckAt); err != nil {
			return AutoUpdateAppOverride{}, ErrScheduleInvalid
		}
	}
	if out.LastUpdateAt != "" {
		if _, err := time.Parse(time.RFC3339, out.LastUpdateAt); err != nil {
			return AutoUpdateAppOverride{}, ErrScheduleInvalid
		}
	}
	if !validScheduleStatus(out.LastStatus) {
		return AutoUpdateAppOverride{}, ErrScheduleInvalid
	}
	return out, nil
}

func validFirstSeenKey(key string) bool {
	trimmed := strings.TrimSpace(key)
	if !boundedText(trimmed, 256) {
		return false
	}
	if containsLocalDockerMarker(strings.ToLower(trimmed)) {
		return false
	}
	return true
}

func normalizeBackupRunStatus(raw BackupRunStatus) (BackupRunStatus, error) {
	out := BackupRunStatus{
		LastRunAt:  strings.TrimSpace(raw.LastRunAt),
		LastStatus: strings.ToLower(strings.TrimSpace(raw.LastStatus)),
		LastError:  sanitizeBoundedText(raw.LastError, MaxActivityTextRunes),
	}
	if out.LastRunAt != "" {
		if _, err := time.Parse(time.RFC3339, out.LastRunAt); err != nil {
			return BackupRunStatus{}, ErrScheduleInvalid
		}
	}
	if !validScheduleStatus(out.LastStatus) {
		return BackupRunStatus{}, ErrScheduleInvalid
	}
	return out, nil
}

func normalizeScheduleState(raw ScheduleState) (ScheduleState, error) {
	out := emptyScheduleState()
	if len(raw.BackupDefault.HostBinds) > 0 {
		return ScheduleState{}, ErrScheduleInvalid
	}
	backupDefault, err := normalizeBackupSchedulePolicy(raw.BackupDefault)
	if err != nil {
		return ScheduleState{}, err
	}
	out.BackupDefault = backupDefault

	if len(raw.BackupApps) > MaxApps {
		return ScheduleState{}, ErrBoundExceeded
	}
	for appID, policy := range raw.BackupApps {
		if !validID(appID) {
			return ScheduleState{}, ErrScheduleInvalid
		}
		norm, err := normalizeBackupSchedulePolicy(policy)
		if err != nil {
			return ScheduleState{}, err
		}
		out.BackupApps[appID] = norm
	}

	if len(raw.BackupLastRuns) > MaxApps {
		return ScheduleState{}, ErrBoundExceeded
	}
	for appID, run := range raw.BackupLastRuns {
		if !validID(appID) {
			return ScheduleState{}, ErrScheduleInvalid
		}
		norm, err := normalizeBackupRunStatus(run)
		if err != nil {
			return ScheduleState{}, err
		}
		out.BackupLastRuns[appID] = norm
	}

	autoUpdate, err := normalizeAutoUpdateSchedulePolicy(raw.AutoUpdate)
	if err != nil {
		return ScheduleState{}, err
	}
	out.AutoUpdate = autoUpdate

	if len(raw.AutoUpdateApps) > MaxApps {
		return ScheduleState{}, ErrBoundExceeded
	}
	for appID, override := range raw.AutoUpdateApps {
		if !validID(appID) {
			return ScheduleState{}, ErrScheduleInvalid
		}
		norm, err := normalizeAutoUpdateAppOverride(override)
		if err != nil {
			return ScheduleState{}, err
		}
		out.AutoUpdateApps[appID] = norm
	}

	if len(raw.FirstSeen) > MaxFirstSeenEntries {
		return ScheduleState{}, ErrBoundExceeded
	}
	for key, ts := range raw.FirstSeen {
		trimmedKey := strings.TrimSpace(key)
		trimmedTS := strings.TrimSpace(ts)
		if !validFirstSeenKey(trimmedKey) {
			return ScheduleState{}, ErrScheduleInvalid
		}
		if _, err := time.Parse(time.RFC3339, trimmedTS); err != nil {
			return ScheduleState{}, ErrScheduleInvalid
		}
		out.FirstSeen[trimmedKey] = trimmedTS
	}
	return out, nil
}

// Validate checks all policies, bounds, cron expressions, and maintenance windows.
func (state ScheduleState) Validate() error {
	_, err := normalizeScheduleState(state)
	return err
}

// FirstSeenKey constructs the canonical tracking key for an app/service/candidate tuple.
func FirstSeenKey(appID, service, candidate string) string {
	return strings.TrimSpace(appID) + "/" + strings.TrimSpace(service) + "/" + strings.TrimSpace(candidate)
}

// EffectiveBackupSchedule returns the per-app backup schedule if configured,
// falling back to the global default backup schedule. Per-app run status from
// BackupLastRuns is isolated per app so inheriting apps do not share LastRunAt.
func (state ScheduleState) EffectiveBackupSchedule(appID string) BackupSchedulePolicy {
	id := strings.TrimSpace(appID)
	policy, hasOverride := state.BackupApps[id]
	if !hasOverride {
		policy = state.BackupDefault
		if id != "" {
			policy.LastRunAt = ""
			policy.LastStatus = ""
			policy.LastError = ""
		}
	}
	if id != "" {
		if run, ok := state.BackupLastRuns[id]; ok {
			policy.LastRunAt = run.LastRunAt
			policy.LastStatus = run.LastStatus
			policy.LastError = run.LastError
		}
	}
	return policy
}

// EffectiveAutoUpdatePolicy merges any per-app override onto the global policy.
func (state ScheduleState) EffectiveAutoUpdatePolicy(appID string) AutoUpdateSchedulePolicy {
	effective := state.AutoUpdate
	override, ok := state.AutoUpdateApps[strings.TrimSpace(appID)]
	if !ok {
		return effective
	}
	if override.Enabled != nil {
		effective.Enabled = *override.Enabled
	}
	if override.Cron != "" {
		effective.Cron = override.Cron
		if override.IntervalHours == nil {
			effective.IntervalHours = 0
		}
	}
	if override.IntervalHours != nil {
		effective.IntervalHours = *override.IntervalHours
		if override.Cron == "" {
			effective.Cron = ""
		}
	}
	if override.WindowStart != "" && override.WindowEnd != "" {
		effective.WindowStart = override.WindowStart
		effective.WindowEnd = override.WindowEnd
	}
	if override.DelayHours != nil {
		effective.DelayHours = *override.DelayHours
	}
	if override.BackupBeforeUpdate != nil {
		effective.BackupBeforeUpdate = *override.BackupBeforeUpdate
	}
	if override.LastCheckAt != "" || override.LastStatus != "" {
		effective.LastCheckAt = override.LastCheckAt
		effective.LastUpdateAt = override.LastUpdateAt
		effective.LastStatus = override.LastStatus
		effective.LastError = override.LastError
	} else {
		if override.LastUpdateAt != "" {
			effective.LastUpdateAt = override.LastUpdateAt
		}
		if override.LastError != "" {
			effective.LastError = override.LastError
		}
	}
	return effective
}

// CronSchedule resolves the effective CronSchedule for an auto-update policy.
func (policy AutoUpdateSchedulePolicy) CronSchedule() (CronSchedule, error) {
	if strings.TrimSpace(policy.Cron) != "" {
		return ParseCron(policy.Cron)
	}
	hours := policy.IntervalHours
	if hours <= 0 {
		hours = DefaultAutoUpdateIntervalHours
	}
	return ParseCron(fmt.Sprintf("@every %dh", hours))
}

// IsCandidateDelayElapsed reports whether a candidate first observed at firstSeen
// has satisfied the configured delayHours guard at now.
func IsCandidateDelayElapsed(firstSeen, now time.Time, delayHours int) bool {
	if delayHours <= 0 {
		return true
	}
	if firstSeen.IsZero() || now.IsZero() || now.Before(firstSeen) {
		return false
	}
	return now.Sub(firstSeen) >= time.Duration(delayHours)*time.Hour
}

func evictOldestFirstSeen(entries map[string]string, limit int) {
	if len(entries) <= limit {
		return
	}
	type pair struct {
		key string
		ts  time.Time
		raw string
	}
	items := make([]pair, 0, len(entries))
	for k, v := range entries {
		parsed, _ := time.Parse(time.RFC3339, v)
		items = append(items, pair{key: k, ts: parsed, raw: v})
	}
	sort.Slice(items, func(i, j int) bool {
		if !items[i].ts.Equal(items[j].ts) {
			return items[i].ts.Before(items[j].ts)
		}
		if items[i].raw != items[j].raw {
			return items[i].raw < items[j].raw
		}
		return items[i].key < items[j].key
	})
	drop := len(entries) - limit
	for i := 0; i < drop; i++ {
		delete(entries, items[i].key)
	}
}

type scheduleSnapshotStore interface {
	LoadSchedules(context.Context) (ScheduleState, bool, error)
	StoreSchedules(context.Context, ScheduleState) error
}

// persistedScheduleStore serializes scheduled backup, auto-update, and candidate
// first_seen persistence under the "schedules" control-plane state key.
type persistedScheduleStore struct {
	mu      sync.Mutex
	backend scheduleSnapshotStore
}

func newPersistedScheduleStore(backend scheduleSnapshotStore) *persistedScheduleStore {
	if backend == nil {
		return nil
	}
	return &persistedScheduleStore{backend: backend}
}

// Load returns a deep copy of the stored schedule state.
func (s *persistedScheduleStore) Load(ctx context.Context) (ScheduleState, error) {
	if s == nil {
		return ScheduleState{}, ErrTypedHandlesUnavailable
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.loadSnapshot(ctx)
}

// Save validates, normalizes, and persists the full schedule state.
func (s *persistedScheduleStore) Save(ctx context.Context, raw ScheduleState) (ScheduleState, error) {
	if s == nil {
		return ScheduleState{}, ErrTypedHandlesUnavailable
	}
	state, err := normalizeScheduleState(raw)
	if err != nil {
		return ScheduleState{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.persist(ctx, state); err != nil {
		return ScheduleState{}, err
	}
	return cloneScheduleState(state), nil
}

// SetBackupDefault updates the global default backup schedule policy.
func (s *persistedScheduleStore) SetBackupDefault(ctx context.Context, policy BackupSchedulePolicy) (ScheduleState, error) {
	if len(policy.HostBinds) > 0 {
		return ScheduleState{}, ErrScheduleInvalid
	}
	if s == nil {
		return ScheduleState{}, ErrTypedHandlesUnavailable
	}
	norm, err := normalizeBackupSchedulePolicy(policy)
	if err != nil {
		return ScheduleState{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	state, err := s.loadSnapshot(ctx)
	if err != nil {
		return ScheduleState{}, err
	}
	state.BackupDefault = norm
	if err := s.persist(ctx, state); err != nil {
		return ScheduleState{}, err
	}
	return cloneScheduleState(state), nil
}

// SetAppBackupSchedule sets or updates one app's backup schedule override.
func (s *persistedScheduleStore) SetAppBackupSchedule(ctx context.Context, appID string, policy BackupSchedulePolicy) (ScheduleState, error) {
	if s == nil {
		return ScheduleState{}, ErrTypedHandlesUnavailable
	}
	id := strings.TrimSpace(appID)
	if !validID(id) {
		return ScheduleState{}, ErrScheduleInvalid
	}
	norm, err := normalizeBackupSchedulePolicy(policy)
	if err != nil {
		return ScheduleState{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	state, err := s.loadSnapshot(ctx)
	if err != nil {
		return ScheduleState{}, err
	}
	if _, exists := state.BackupApps[id]; !exists && len(state.BackupApps) >= MaxApps {
		return ScheduleState{}, ErrBoundExceeded
	}
	state.BackupApps[id] = norm
	if err := s.persist(ctx, state); err != nil {
		return ScheduleState{}, err
	}
	return cloneScheduleState(state), nil
}

// DeleteAppBackupSchedule removes one app's backup schedule override (idempotent).
func (s *persistedScheduleStore) DeleteAppBackupSchedule(ctx context.Context, appID string) (ScheduleState, error) {
	if s == nil {
		return ScheduleState{}, ErrTypedHandlesUnavailable
	}
	id := strings.TrimSpace(appID)
	if !validID(id) {
		return ScheduleState{}, ErrScheduleInvalid
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	state, err := s.loadSnapshot(ctx)
	if err != nil {
		return ScheduleState{}, err
	}
	if _, exists := state.BackupApps[id]; exists {
		delete(state.BackupApps, id)
		if err := s.persist(ctx, state); err != nil {
			return ScheduleState{}, err
		}
	}
	return cloneScheduleState(state), nil
}

// RecordBackupRun updates per-app backup run status in BackupLastRuns (and on
// BackupApps[appID] if an app override exists) without mutating BackupDefault.
// When appID is empty, updates BackupDefault run status directly.
func (s *persistedScheduleStore) RecordBackupRun(ctx context.Context, appID string, ranAt time.Time, status, errMsg string) error {
	if s == nil {
		return ErrTypedHandlesUnavailable
	}
	id := strings.TrimSpace(appID)
	if id != "" && !validID(id) {
		return ErrScheduleInvalid
	}
	normStatus := strings.ToLower(strings.TrimSpace(status))
	if !validScheduleStatus(normStatus) {
		return ErrScheduleInvalid
	}
	ts := ranAt.UTC().Format(time.RFC3339)
	sanitizedErr := sanitizeBoundedText(errMsg, MaxActivityTextRunes)

	s.mu.Lock()
	defer s.mu.Unlock()
	state, err := s.loadSnapshot(ctx)
	if err != nil {
		return err
	}
	if id == "" {
		state.BackupDefault.LastRunAt = ts
		state.BackupDefault.LastStatus = normStatus
		state.BackupDefault.LastError = sanitizedErr
	} else {
		if _, exists := state.BackupLastRuns[id]; !exists && len(state.BackupLastRuns) >= MaxApps {
			return ErrBoundExceeded
		}
		state.BackupLastRuns[id] = BackupRunStatus{
			LastRunAt:  ts,
			LastStatus: normStatus,
			LastError:  sanitizedErr,
		}
		if policy, exists := state.BackupApps[id]; exists {
			policy.LastRunAt = ts
			policy.LastStatus = normStatus
			policy.LastError = sanitizedErr
			state.BackupApps[id] = policy
		}
	}
	return s.persist(ctx, state)
}

// SetAutoUpdatePolicy updates the global auto-update schedule policy.
func (s *persistedScheduleStore) SetAutoUpdatePolicy(ctx context.Context, policy AutoUpdateSchedulePolicy) (ScheduleState, error) {
	if s == nil {
		return ScheduleState{}, ErrTypedHandlesUnavailable
	}
	norm, err := normalizeAutoUpdateSchedulePolicy(policy)
	if err != nil {
		return ScheduleState{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	state, err := s.loadSnapshot(ctx)
	if err != nil {
		return ScheduleState{}, err
	}
	state.AutoUpdate = norm
	if err := s.persist(ctx, state); err != nil {
		return ScheduleState{}, err
	}
	return cloneScheduleState(state), nil
}

// SetAppAutoUpdateOverride sets or updates one app's auto-update override.
func (s *persistedScheduleStore) SetAppAutoUpdateOverride(ctx context.Context, appID string, override AutoUpdateAppOverride) (ScheduleState, error) {
	if s == nil {
		return ScheduleState{}, ErrTypedHandlesUnavailable
	}
	id := strings.TrimSpace(appID)
	if !validID(id) {
		return ScheduleState{}, ErrScheduleInvalid
	}
	norm, err := normalizeAutoUpdateAppOverride(override)
	if err != nil {
		return ScheduleState{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	state, err := s.loadSnapshot(ctx)
	if err != nil {
		return ScheduleState{}, err
	}
	if _, exists := state.AutoUpdateApps[id]; !exists && len(state.AutoUpdateApps) >= MaxApps {
		return ScheduleState{}, ErrBoundExceeded
	}
	state.AutoUpdateApps[id] = norm
	if err := s.persist(ctx, state); err != nil {
		return ScheduleState{}, err
	}
	return cloneScheduleState(state), nil
}

// DeleteAppAutoUpdateOverride removes one app's auto-update override (idempotent).
func (s *persistedScheduleStore) DeleteAppAutoUpdateOverride(ctx context.Context, appID string) (ScheduleState, error) {
	if s == nil {
		return ScheduleState{}, ErrTypedHandlesUnavailable
	}
	id := strings.TrimSpace(appID)
	if !validID(id) {
		return ScheduleState{}, ErrScheduleInvalid
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	state, err := s.loadSnapshot(ctx)
	if err != nil {
		return ScheduleState{}, err
	}
	if _, exists := state.AutoUpdateApps[id]; exists {
		delete(state.AutoUpdateApps, id)
		if err := s.persist(ctx, state); err != nil {
			return ScheduleState{}, err
		}
	}
	return cloneScheduleState(state), nil
}

// RecordAutoUpdateCheck records the latest check/update status globally or for one app.
func (s *persistedScheduleStore) RecordAutoUpdateCheck(ctx context.Context, appID string, checkedAt time.Time, updated bool, status, errMsg string) error {
	if s == nil {
		return ErrTypedHandlesUnavailable
	}
	id := strings.TrimSpace(appID)
	if id != "" && !validID(id) {
		return ErrScheduleInvalid
	}
	normStatus := strings.ToLower(strings.TrimSpace(status))
	if !validScheduleStatus(normStatus) {
		return ErrScheduleInvalid
	}
	ts := checkedAt.UTC().Format(time.RFC3339)
	sanitizedErr := sanitizeBoundedText(errMsg, MaxActivityTextRunes)

	s.mu.Lock()
	defer s.mu.Unlock()
	state, err := s.loadSnapshot(ctx)
	if err != nil {
		return err
	}
	if id == "" {
		state.AutoUpdate.LastCheckAt = ts
		if updated {
			state.AutoUpdate.LastUpdateAt = ts
		}
		state.AutoUpdate.LastStatus = normStatus
		state.AutoUpdate.LastError = sanitizedErr
	} else {
		override, exists := state.AutoUpdateApps[id]
		if !exists && len(state.AutoUpdateApps) >= MaxApps {
			return ErrBoundExceeded
		}
		override.LastCheckAt = ts
		if updated {
			override.LastUpdateAt = ts
		}
		override.LastStatus = normStatus
		override.LastError = sanitizedErr
		state.AutoUpdateApps[id] = override
	}
	return s.persist(ctx, state)
}

// ObserveCandidate records the first observation timestamp for a candidate key
// (e.g. app/service/candidate) if not already tracked, returning the canonical
// first-seen timestamp and whether this call inserted a new entry.
func (s *persistedScheduleStore) ObserveCandidate(ctx context.Context, key string, now time.Time) (time.Time, bool, error) {
	if s == nil {
		return time.Time{}, false, ErrTypedHandlesUnavailable
	}
	trimmedKey := strings.TrimSpace(key)
	if !validFirstSeenKey(trimmedKey) || now.IsZero() {
		return time.Time{}, false, ErrScheduleInvalid
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	state, err := s.loadSnapshot(ctx)
	if err != nil {
		return time.Time{}, false, err
	}
	if existingRaw, exists := state.FirstSeen[trimmedKey]; exists {
		if parsed, parseErr := time.Parse(time.RFC3339, existingRaw); parseErr == nil {
			return parsed, false, nil
		}
	}
	observed := now.UTC().Truncate(time.Second)
	state.FirstSeen[trimmedKey] = observed.Format(time.RFC3339)
	evictOldestFirstSeen(state.FirstSeen, MaxFirstSeenEntries)
	if err := s.persist(ctx, state); err != nil {
		return time.Time{}, false, err
	}
	return observed, true, nil
}

// PruneFirstSeen removes stale first_seen entries older than maxAge or not in keepKeys
// (when keepKeys is non-nil).
func (s *persistedScheduleStore) PruneFirstSeen(ctx context.Context, keepKeys map[string]struct{}, maxAge time.Duration, now time.Time) error {
	if s == nil {
		return ErrTypedHandlesUnavailable
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	state, err := s.loadSnapshot(ctx)
	if err != nil {
		return err
	}
	changed := false
	for k, rawTS := range state.FirstSeen {
		remove := false
		if keepKeys != nil {
			if _, ok := keepKeys[k]; !ok {
				remove = true
			}
		}
		if !remove && maxAge > 0 && !now.IsZero() {
			parsed, parseErr := time.Parse(time.RFC3339, rawTS)
			if parseErr != nil || now.Sub(parsed) > maxAge {
				remove = true
			}
		}
		if remove {
			delete(state.FirstSeen, k)
			changed = true
		}
	}
	if !changed {
		return nil
	}
	return s.persist(ctx, state)
}

func (s *persistedScheduleStore) loadSnapshot(ctx context.Context) (ScheduleState, error) {
	if s.backend == nil {
		return ScheduleState{}, ErrTypedHandlesUnavailable
	}
	state, found, err := s.backend.LoadSchedules(ctx)
	if err != nil {
		return ScheduleState{}, err
	}
	if !found {
		return emptyScheduleState(), nil
	}
	return cloneScheduleState(state), nil
}

func (s *persistedScheduleStore) persist(ctx context.Context, state ScheduleState) error {
	if s.backend == nil {
		return ErrTypedHandlesUnavailable
	}
	norm, err := normalizeScheduleState(state)
	if err != nil {
		return err
	}
	return s.backend.StoreSchedules(ctx, norm)
}

func (runtime *hostCapabilityRuntime) LoadSchedules(ctx context.Context) (ScheduleState, bool, error) {
	if runtime == nil || runtime.client == nil {
		return ScheduleState{}, false, ErrTypedHandlesUnavailable
	}
	var response struct {
		Found bool            `json:"found"`
		Value json.RawMessage `json:"value"`
	}
	if err := callHost(ctx, runtime.client, "state.get", map[string]any{"key": pluginSchedulesStateKey}, &response); err != nil {
		return ScheduleState{}, false, err
	}
	if !response.Found {
		return ScheduleState{}, false, nil
	}
	var state ScheduleState
	if len(response.Value) == 0 || json.Unmarshal(response.Value, &state) != nil {
		return ScheduleState{}, false, ErrTypedHandlesUnavailable
	}
	norm, err := normalizeScheduleState(state)
	if err != nil {
		return ScheduleState{}, false, ErrTypedHandlesUnavailable
	}
	return norm, true, nil
}

func (runtime *hostCapabilityRuntime) StoreSchedules(ctx context.Context, state ScheduleState) error {
	if runtime == nil || runtime.client == nil {
		return ErrTypedHandlesUnavailable
	}
	norm, err := normalizeScheduleState(state)
	if err != nil {
		return err
	}
	value, err := json.Marshal(norm)
	if err != nil || len(value) > MaxConfigBytes {
		return ErrBoundExceeded
	}
	var response struct {
		Stored bool `json:"stored"`
	}
	if err := callHost(ctx, runtime.client, "state.put", map[string]any{"key": pluginSchedulesStateKey, "value": json.RawMessage(value)}, &response); err != nil {
		return err
	}
	if !response.Stored {
		return ErrTypedHandlesUnavailable
	}
	return nil
}
