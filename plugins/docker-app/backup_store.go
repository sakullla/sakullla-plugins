package dockerapp

import (
	"context"
	"encoding/json"
	"errors"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

// MaxBackupRecords bounds the persisted backup record set, keeping the state
// snapshot well below MaxConfigBytes.
const (
	MaxBackupRecords             = 256
	MaxBackupNoteLength          = 160
	MaxBackupComposePreviewBytes = 3072
)

var (
	// ErrBackupDestinationUnconfigured gates backup dispatch when no S3
	// repository is configured.
	ErrBackupDestinationUnconfigured = errors.New("backup destination is not configured")
	// ErrBackupRepositoryNotFound reports a repository id that is not in the
	// global S3 repository pool.
	ErrBackupRepositoryNotFound = errors.New("backup repository is not found")
	// ErrBackupRecordInvalid rejects records that do not match the stored
	// shape before they reach the state snapshot.
	ErrBackupRecordInvalid = errors.New("backup record is invalid")
	// ErrBackupRecordUnknown reports a record id that is not stored.
	ErrBackupRecordUnknown = errors.New("backup record is unknown")
)

// BackupRecord is one persisted S3 backup entry under the "backups" state key.
type BackupRecord struct {
	ID             string `json:"id"`
	AppID          string `json:"app_id"`
	OriginAgentID  string `json:"origin_agent_id"`
	RepositoryID   string `json:"repository_id"`
	ObjectKey      string `json:"object_key"`
	Created        string `json:"created"`
	SizeBytes      int64  `json:"size_bytes"`
	SHA256         string `json:"sha256"`
	Note           string `json:"note,omitempty"`
	ComposePreview string `json:"compose_preview,omitempty"`
}

// sanitizeBoundedComposePreview redacts secret-like assignments and caps a
// Compose YAML snapshot to maxBytes on valid UTF-8 line boundaries.
func sanitizeBoundedComposePreview(text string, maxBytes int) string {
	if strings.TrimSpace(text) == "" || maxBytes <= 0 {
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
	cut := maxBytes
	for cut > 0 && !utf8.RuneStart(out[cut]) {
		cut--
	}
	head := out[:cut]
	if nl := strings.LastIndexByte(head, '\n'); nl > 0 {
		head = head[:nl]
	}
	return strings.TrimRight(head, " \t\n")
}

// BackupSyncResult reports the idempotent outcome of merging remote S3
// snapshots into the local backups store.
type BackupSyncResult struct {
	Added    int            `json:"added"`
	Existing int            `json:"existing"`
	Skipped  int            `json:"skipped"`
	Records  []BackupRecord `json:"records"`
}

func validBackupNote(note string) bool {
	if note == "" {
		return true
	}
	if !utf8.ValidString(note) || len(note) > MaxBackupNoteLength*4 || utf8.RuneCountInString(note) > MaxBackupNoteLength {
		return false
	}
	for _, r := range note {
		if r < 0x20 || r == 0x7f {
			return false
		}
	}
	return true
}

func safeBackupObjectKey(key string) bool {
	trimmed := strings.TrimSpace(key)
	if !boundedText(trimmed, 512) {
		return false
	}
	if strings.HasPrefix(trimmed, "/") || strings.HasSuffix(trimmed, "/") || strings.Contains(trimmed, "//") || strings.Contains(trimmed, "\\") {
		return false
	}
	for _, part := range strings.Split(trimmed, "/") {
		if part == "" || part == "." || part == ".." {
			return false
		}
	}
	return true
}

// Validate checks one record against the bounded S3-only stored shape.
func (record BackupRecord) Validate() error {
	if !boundedText(record.ID, 160) || !validID(record.AppID) || !validAgentID(record.OriginAgentID) {
		return ErrBackupRecordInvalid
	}
	if !validBackupRepoID(record.RepositoryID) || !safeBackupObjectKey(record.ObjectKey) {
		return ErrBackupRecordInvalid
	}
	if _, err := time.Parse(time.RFC3339, record.Created); err != nil {
		return ErrBackupRecordInvalid
	}
	if record.SizeBytes < 0 || !sha256Hex(record.SHA256) {
		return ErrBackupRecordInvalid
	}
	if !validBackupNote(record.Note) {
		return ErrBackupRecordInvalid
	}
	if len(record.ComposePreview) > MaxBackupComposePreviewBytes || !utf8.ValidString(record.ComposePreview) {
		return ErrBackupRecordInvalid
	}
	return nil
}

type backupStoreSnapshot struct {
	Records map[string]BackupRecord `json:"records"`
}

func emptyBackupStoreSnapshot() backupStoreSnapshot {
	return backupStoreSnapshot{Records: map[string]BackupRecord{}}
}

func cloneBackupStoreSnapshot(snapshot backupStoreSnapshot) backupStoreSnapshot {
	cloned := emptyBackupStoreSnapshot()
	for id, record := range snapshot.Records {
		cloned.Records[id] = record
	}
	return cloned
}

func sortedBackupRecordsNewestFirst(values map[string]BackupRecord) []BackupRecord {
	records := make([]BackupRecord, 0, len(values))
	for _, record := range values {
		records = append(records, record)
	}
	sort.Slice(records, func(i, j int) bool {
		ti, erri := time.Parse(time.RFC3339, records[i].Created)
		tj, errj := time.Parse(time.RFC3339, records[j].Created)
		if erri == nil && errj == nil && !ti.Equal(tj) {
			return ti.After(tj)
		}
		if records[i].Created != records[j].Created {
			return records[i].Created > records[j].Created
		}
		return records[i].ID > records[j].ID
	})
	return records
}

type backupSnapshotStore interface {
	LoadBackups(context.Context) (backupStoreSnapshot, bool, error)
	StoreBackups(context.Context, backupStoreSnapshot) error
}

// persistedBackupStore serializes backup record edits on top of the
// host-state backed snapshot store, following the deployment store precedent.
type persistedBackupStore struct {
	mu      sync.Mutex
	backend backupSnapshotStore
}

func newPersistedBackupStore(backend backupSnapshotStore) *persistedBackupStore {
	if backend == nil {
		return nil
	}
	return &persistedBackupStore{backend: backend}
}

// List returns every stored record sorted newest-first by creation time, then id.
func (s *persistedBackupStore) List(ctx context.Context) ([]BackupRecord, error) {
	if s == nil {
		return nil, ErrTypedHandlesUnavailable
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	snapshot, err := s.loadSnapshot(ctx)
	if err != nil {
		return nil, err
	}
	return sortedBackupRecordsNewestFirst(snapshot.Records), nil
}

// Get returns one stored record.
func (s *persistedBackupStore) Get(ctx context.Context, id string) (BackupRecord, bool, error) {
	if s == nil {
		return BackupRecord{}, false, ErrTypedHandlesUnavailable
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	snapshot, err := s.loadSnapshot(ctx)
	if err != nil {
		return BackupRecord{}, false, err
	}
	record, ok := snapshot.Records[strings.TrimSpace(id)]
	if !ok {
		return BackupRecord{}, false, nil
	}
	return record, true, nil
}

// Append validates and adds one record; a duplicated id conflicts.
func (s *persistedBackupStore) Append(ctx context.Context, record BackupRecord) error {
	if s == nil {
		return ErrTypedHandlesUnavailable
	}
	record.ID = strings.TrimSpace(record.ID)
	record.ObjectKey = strings.TrimSpace(record.ObjectKey)
	record.Note = strings.TrimSpace(record.Note)
	if err := record.Validate(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	snapshot, err := s.loadSnapshot(ctx)
	if err != nil {
		return err
	}
	if len(snapshot.Records) >= MaxBackupRecords {
		return ErrBoundExceeded
	}
	if _, exists := snapshot.Records[record.ID]; exists {
		return ErrStateConflict
	}
	snapshot.Records[record.ID] = record
	return s.persist(ctx, snapshot)
}

type backupRecordRepoObjectKey struct {
	repoID    string
	objectKey string
}

// UpsertMany merges candidate records idempotently by ID and (RepositoryID, ObjectKey).
// Existing records are never overwritten; invalid records or records beyond
// MaxBackupRecords are counted as skipped.
func (s *persistedBackupStore) UpsertMany(ctx context.Context, candidates []BackupRecord) (BackupSyncResult, error) {
	if s == nil {
		return BackupSyncResult{}, ErrTypedHandlesUnavailable
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	snapshot, err := s.loadSnapshot(ctx)
	if err != nil {
		return BackupSyncResult{}, err
	}
	seenRepoObject := make(map[backupRecordRepoObjectKey]struct{}, len(snapshot.Records))
	for _, record := range snapshot.Records {
		seenRepoObject[backupRecordRepoObjectKey{repoID: record.RepositoryID, objectKey: record.ObjectKey}] = struct{}{}
	}
	result := BackupSyncResult{}
	for _, raw := range candidates {
		candidate := raw
		candidate.ID = strings.TrimSpace(candidate.ID)
		candidate.RepositoryID = strings.TrimSpace(candidate.RepositoryID)
		candidate.ObjectKey = strings.TrimSpace(candidate.ObjectKey)
		candidate.SHA256 = strings.ToLower(strings.TrimSpace(candidate.SHA256))
		candidate.Note = strings.TrimSpace(candidate.Note)
		if candidate.Validate() != nil {
			result.Skipped++
			continue
		}
		key := backupRecordRepoObjectKey{repoID: candidate.RepositoryID, objectKey: candidate.ObjectKey}
		if _, existsByID := snapshot.Records[candidate.ID]; existsByID {
			result.Existing++
			continue
		}
		if _, existsByObject := seenRepoObject[key]; existsByObject {
			result.Existing++
			continue
		}
		if len(snapshot.Records) >= MaxBackupRecords {
			result.Skipped++
			continue
		}
		snapshot.Records[candidate.ID] = candidate
		seenRepoObject[key] = struct{}{}
		result.Added++
	}
	if result.Added > 0 {
		if err := s.persist(ctx, snapshot); err != nil {
			return BackupSyncResult{}, err
		}
	}
	result.Records = sortedBackupRecordsNewestFirst(snapshot.Records)
	return result, nil
}

// Remove deletes one stored record.
func (s *persistedBackupStore) Remove(ctx context.Context, id string) error {
	if s == nil {
		return ErrTypedHandlesUnavailable
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	snapshot, err := s.loadSnapshot(ctx)
	if err != nil {
		return err
	}
	trimmed := strings.TrimSpace(id)
	if _, exists := snapshot.Records[trimmed]; !exists {
		return ErrBackupRecordUnknown
	}
	delete(snapshot.Records, trimmed)
	return s.persist(ctx, snapshot)
}

func (s *persistedBackupStore) loadSnapshot(ctx context.Context) (backupStoreSnapshot, error) {
	if s.backend == nil {
		return backupStoreSnapshot{}, ErrTypedHandlesUnavailable
	}
	snapshot, found, err := s.backend.LoadBackups(ctx)
	if err != nil {
		return backupStoreSnapshot{}, err
	}
	if !found {
		return emptyBackupStoreSnapshot(), nil
	}
	if len(snapshot.Records) > MaxBackupRecords {
		return backupStoreSnapshot{}, ErrTypedHandlesUnavailable
	}
	return cloneBackupStoreSnapshot(snapshot), nil
}

func (s *persistedBackupStore) persist(ctx context.Context, snapshot backupStoreSnapshot) error {
	if s.backend == nil {
		return ErrTypedHandlesUnavailable
	}
	if len(snapshot.Records) > MaxBackupRecords {
		return ErrTypedHandlesUnavailable
	}
	return s.backend.StoreBackups(ctx, cloneBackupStoreSnapshot(snapshot))
}

func (runtime *hostCapabilityRuntime) LoadBackups(ctx context.Context) (backupStoreSnapshot, bool, error) {
	if runtime == nil || runtime.client == nil {
		return backupStoreSnapshot{}, false, ErrTypedHandlesUnavailable
	}
	var response struct {
		Found bool            `json:"found"`
		Value json.RawMessage `json:"value"`
	}
	if err := callHost(ctx, runtime.client, "state.get", map[string]any{"key": pluginBackupsStateKey}, &response); err != nil {
		return backupStoreSnapshot{}, false, err
	}
	if !response.Found {
		return backupStoreSnapshot{}, false, nil
	}
	var snapshot backupStoreSnapshot
	if len(response.Value) == 0 || json.Unmarshal(response.Value, &snapshot) != nil || len(snapshot.Records) > MaxBackupRecords {
		return backupStoreSnapshot{}, false, ErrTypedHandlesUnavailable
	}
	for _, record := range snapshot.Records {
		if record.Validate() != nil {
			return backupStoreSnapshot{}, false, ErrTypedHandlesUnavailable
		}
	}
	return cloneBackupStoreSnapshot(snapshot), true, nil
}

func (runtime *hostCapabilityRuntime) StoreBackups(ctx context.Context, snapshot backupStoreSnapshot) error {
	cloned := cloneBackupStoreSnapshot(snapshot)
	if runtime == nil || runtime.client == nil || len(cloned.Records) > MaxBackupRecords {
		return ErrTypedHandlesUnavailable
	}
	value, err := json.Marshal(cloned)
	if err != nil {
		return ErrTypedHandlesUnavailable
	}
	if len(value) > MaxConfigBytes {
		ordered := sortedBackupRecordsNewestFirst(cloned.Records)
		for i := len(ordered) - 1; i >= 0 && len(value) > MaxConfigBytes; i-- {
			rec := ordered[i]
			if rec.ComposePreview == "" {
				continue
			}
			rec.ComposePreview = ""
			cloned.Records[rec.ID] = rec
			value, err = json.Marshal(cloned)
			if err != nil {
				return ErrTypedHandlesUnavailable
			}
		}
	}
	if len(value) > MaxConfigBytes {
		return ErrTypedHandlesUnavailable
	}
	var response struct {
		Stored bool `json:"stored"`
	}
	if err := callHost(ctx, runtime.client, "state.put", map[string]any{"key": pluginBackupsStateKey, "value": json.RawMessage(value)}, &response); err != nil {
		return err
	}
	if !response.Stored {
		return ErrTypedHandlesUnavailable
	}
	return nil
}
