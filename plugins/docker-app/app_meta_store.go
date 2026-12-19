package dockerapp

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

const (
	pluginAppMetaStateKey = "app-meta"

	MaxAppMetaEntries          = 256
	MaxAppMetaDisplayNameRunes = 64
	MaxAppMetaGroupRunes       = 32
	MaxAppMetaTags             = 8
	MaxAppMetaTagRunes         = 32
	MaxAppMetaNoteRunes        = 200
	MaxAppMetaIconRunes        = 32

	defaultAppMetaCacheTTL = 15 * time.Second
)

var (
	// ErrAppMetaInvalid rejects malformed workbench metadata before persistence.
	ErrAppMetaInvalid = errors.New("app metadata is invalid")
)

// AppMeta stores optional workbench presentation metadata per app under the
// "app-meta" control-plane state key.
type AppMeta struct {
	AppID       string   `json:"app_id"`
	DisplayName string   `json:"display_name,omitempty"`
	Group       string   `json:"group,omitempty"`
	Tags        []string `json:"tags,omitempty"`
	Note        string   `json:"note,omitempty"`
	Icon        string   `json:"icon,omitempty"`
	Pinned      bool     `json:"pinned,omitempty"`
	UpdatedAt   string   `json:"updated_at,omitempty"`
}

func validAppMetaIcon(value string) bool {
	if value == "" {
		return true
	}
	if len(value) > MaxAppMetaIconRunes {
		return false
	}
	for i := 0; i < len(value); i++ {
		c := value[i]
		if !((c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') || c == '-') {
			return false
		}
	}
	return value[0] != '-' && value[len(value)-1] != '-'
}

func validPlainMetaText(value string, maxRunes int) bool {
	if value == "" {
		return true
	}
	if !utf8.ValidString(value) || utf8.RuneCountInString(value) > maxRunes {
		return false
	}
	for _, r := range value {
		if r < 0x20 || r == 0x7f {
			return false
		}
	}
	return true
}

func normalizeAppMeta(raw AppMeta) (AppMeta, error) {
	out := AppMeta{
		AppID:       strings.TrimSpace(raw.AppID),
		DisplayName: strings.TrimSpace(raw.DisplayName),
		Group:       strings.TrimSpace(raw.Group),
		Note:        strings.TrimSpace(raw.Note),
		Icon:        strings.ToLower(strings.TrimSpace(raw.Icon)),
		Pinned:      raw.Pinned,
		UpdatedAt:   strings.TrimSpace(raw.UpdatedAt),
	}
	if !validID(out.AppID) {
		return AppMeta{}, ErrAppMetaInvalid
	}
	if !validPlainMetaText(out.DisplayName, MaxAppMetaDisplayNameRunes) {
		return AppMeta{}, ErrAppMetaInvalid
	}
	if !validPlainMetaText(out.Group, MaxAppMetaGroupRunes) {
		return AppMeta{}, ErrAppMetaInvalid
	}
	if !validPlainMetaText(out.Note, MaxAppMetaNoteRunes) {
		return AppMeta{}, ErrAppMetaInvalid
	}
	if !validAppMetaIcon(out.Icon) {
		return AppMeta{}, ErrAppMetaInvalid
	}
	if out.UpdatedAt != "" {
		if _, err := time.Parse(time.RFC3339, out.UpdatedAt); err != nil {
			return AppMeta{}, ErrAppMetaInvalid
		}
	}
	out.DisplayName = truncateRunes(redactSecretText(out.DisplayName), MaxAppMetaDisplayNameRunes)
	out.Group = truncateRunes(redactSecretText(out.Group), MaxAppMetaGroupRunes)
	out.Note = truncateRunes(redactSecretText(out.Note), MaxAppMetaNoteRunes)

	if len(raw.Tags) > MaxAppMetaTags {
		return AppMeta{}, ErrBoundExceeded
	}
	if len(raw.Tags) > 0 {
		seen := make(map[string]struct{}, len(raw.Tags))
		tags := make([]string, 0, len(raw.Tags))
		for _, rawTag := range raw.Tags {
			tag := strings.TrimSpace(rawTag)
			if tag == "" || !validPlainMetaText(tag, MaxAppMetaTagRunes) {
				return AppMeta{}, ErrAppMetaInvalid
			}
			tag = truncateRunes(redactSecretText(tag), MaxAppMetaTagRunes)
			if tag == "" {
				return AppMeta{}, ErrAppMetaInvalid
			}
			if _, exists := seen[tag]; exists {
				continue
			}
			seen[tag] = struct{}{}
			tags = append(tags, tag)
		}
		if len(tags) > MaxAppMetaTags {
			return AppMeta{}, ErrBoundExceeded
		}
		out.Tags = tags
	}
	return out, nil
}

// Validate checks one AppMeta record against length, character, and tag limits.
func (meta AppMeta) Validate() error {
	_, err := normalizeAppMeta(meta)
	return err
}

func cloneAppMeta(meta AppMeta) AppMeta {
	cloned := meta
	if len(meta.Tags) > 0 {
		cloned.Tags = append([]string(nil), meta.Tags...)
	} else {
		cloned.Tags = nil
	}
	return cloned
}

type appMetaStoreSnapshot struct {
	Items map[string]AppMeta `json:"items"`
}

func emptyAppMetaStoreSnapshot() appMetaStoreSnapshot {
	return appMetaStoreSnapshot{Items: map[string]AppMeta{}}
}

func cloneAppMetaStoreSnapshot(snapshot appMetaStoreSnapshot) appMetaStoreSnapshot {
	cloned := emptyAppMetaStoreSnapshot()
	for id, item := range snapshot.Items {
		cloned.Items[id] = cloneAppMeta(item)
	}
	return cloned
}

type appMetaSnapshotStore interface {
	LoadAppMeta(context.Context) (appMetaStoreSnapshot, bool, error)
	StoreAppMeta(context.Context, appMetaStoreSnapshot) error
}

// persistedAppMetaStore serializes app-meta updates over the host state store
// and keeps a bounded write-through read cache so high-frequency workspace
// polling does not repeat host state RPCs on every request.
type persistedAppMetaStore struct {
	mu       sync.Mutex
	backend  appMetaSnapshotStore
	cacheTTL time.Duration
	cached   appMetaStoreSnapshot
	cachedAt time.Time
	hasCache bool
}

func newPersistedAppMetaStore(backend appMetaSnapshotStore) *persistedAppMetaStore {
	if backend == nil {
		return nil
	}
	return &persistedAppMetaStore{
		backend:  backend,
		cacheTTL: defaultAppMetaCacheTTL,
	}
}

// List returns a deep copy of all stored app metadata keyed by app_id.
func (s *persistedAppMetaStore) List(ctx context.Context) (map[string]AppMeta, error) {
	if s == nil {
		return nil, ErrTypedHandlesUnavailable
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	snapshot, err := s.loadSnapshot(ctx)
	if err != nil {
		return nil, err
	}
	result := make(map[string]AppMeta, len(snapshot.Items))
	for id, item := range snapshot.Items {
		result[id] = cloneAppMeta(item)
	}
	return result, nil
}

// Get fetches one app's metadata by app_id.
func (s *persistedAppMetaStore) Get(ctx context.Context, appID string) (AppMeta, bool, error) {
	if s == nil {
		return AppMeta{}, false, ErrTypedHandlesUnavailable
	}
	trimmed := strings.TrimSpace(appID)
	if !validID(trimmed) {
		return AppMeta{}, false, nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	snapshot, err := s.loadSnapshot(ctx)
	if err != nil {
		return AppMeta{}, false, err
	}
	item, ok := snapshot.Items[trimmed]
	if !ok {
		return AppMeta{}, false, nil
	}
	return cloneAppMeta(item), true, nil
}

// Set validates, sanitizes, and persists workbench metadata for one app.
func (s *persistedAppMetaStore) Set(ctx context.Context, raw AppMeta) (AppMeta, error) {
	if s == nil {
		return AppMeta{}, ErrTypedHandlesUnavailable
	}
	meta, err := normalizeAppMeta(raw)
	if err != nil {
		return AppMeta{}, err
	}
	if meta.UpdatedAt == "" {
		meta.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	snapshot, err := s.loadSnapshot(ctx)
	if err != nil {
		return AppMeta{}, err
	}
	if _, exists := snapshot.Items[meta.AppID]; !exists && len(snapshot.Items) >= MaxAppMetaEntries {
		return AppMeta{}, ErrBoundExceeded
	}
	snapshot.Items[meta.AppID] = cloneAppMeta(meta)
	if err := s.persist(ctx, snapshot); err != nil {
		return AppMeta{}, err
	}
	return cloneAppMeta(meta), nil
}

// Delete removes stored metadata for appID if present (idempotent).
func (s *persistedAppMetaStore) Delete(ctx context.Context, appID string) error {
	if s == nil {
		return ErrTypedHandlesUnavailable
	}
	trimmed := strings.TrimSpace(appID)
	if !validID(trimmed) {
		return ErrAppMetaInvalid
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	snapshot, err := s.loadSnapshot(ctx)
	if err != nil {
		return err
	}
	if _, exists := snapshot.Items[trimmed]; !exists {
		return nil
	}
	delete(snapshot.Items, trimmed)
	return s.persist(ctx, snapshot)
}

func (s *persistedAppMetaStore) loadSnapshot(ctx context.Context) (appMetaStoreSnapshot, error) {
	if s.backend == nil {
		return appMetaStoreSnapshot{}, ErrTypedHandlesUnavailable
	}
	if s.hasCache && s.cacheTTL > 0 && time.Since(s.cachedAt) < s.cacheTTL {
		return cloneAppMetaStoreSnapshot(s.cached), nil
	}
	snapshot, found, err := s.backend.LoadAppMeta(ctx)
	if err != nil {
		return appMetaStoreSnapshot{}, err
	}
	if !found {
		empty := emptyAppMetaStoreSnapshot()
		s.cached = cloneAppMetaStoreSnapshot(empty)
		s.cachedAt = time.Now()
		s.hasCache = true
		return empty, nil
	}
	if len(snapshot.Items) > MaxAppMetaEntries {
		return appMetaStoreSnapshot{}, ErrTypedHandlesUnavailable
	}
	cloned := cloneAppMetaStoreSnapshot(snapshot)
	s.cached = cloneAppMetaStoreSnapshot(cloned)
	s.cachedAt = time.Now()
	s.hasCache = true
	return cloned, nil
}

func (s *persistedAppMetaStore) persist(ctx context.Context, snapshot appMetaStoreSnapshot) error {
	if s.backend == nil {
		return ErrTypedHandlesUnavailable
	}
	if len(snapshot.Items) > MaxAppMetaEntries {
		return ErrBoundExceeded
	}
	cloned := cloneAppMetaStoreSnapshot(snapshot)
	if err := s.backend.StoreAppMeta(ctx, cloned); err != nil {
		s.hasCache = false
		return err
	}
	s.cached = cloneAppMetaStoreSnapshot(cloned)
	s.cachedAt = time.Now()
	s.hasCache = true
	return nil
}

func (runtime *hostCapabilityRuntime) LoadAppMeta(ctx context.Context) (appMetaStoreSnapshot, bool, error) {
	if runtime == nil || runtime.client == nil {
		return appMetaStoreSnapshot{}, false, ErrTypedHandlesUnavailable
	}
	var response struct {
		Found bool            `json:"found"`
		Value json.RawMessage `json:"value"`
	}
	if err := callHost(ctx, runtime.client, "state.get", map[string]any{"key": pluginAppMetaStateKey}, &response); err != nil {
		return appMetaStoreSnapshot{}, false, err
	}
	if !response.Found {
		return appMetaStoreSnapshot{}, false, nil
	}
	var snapshot appMetaStoreSnapshot
	if len(response.Value) == 0 || json.Unmarshal(response.Value, &snapshot) != nil || len(snapshot.Items) > MaxAppMetaEntries {
		return appMetaStoreSnapshot{}, false, ErrTypedHandlesUnavailable
	}
	cleaned := emptyAppMetaStoreSnapshot()
	for id, item := range snapshot.Items {
		if item.AppID == "" {
			item.AppID = id
		}
		if item.AppID != id {
			return appMetaStoreSnapshot{}, false, ErrTypedHandlesUnavailable
		}
		norm, err := normalizeAppMeta(item)
		if err != nil {
			return appMetaStoreSnapshot{}, false, ErrTypedHandlesUnavailable
		}
		cleaned.Items[id] = norm
	}
	return cleaned, true, nil
}

func (runtime *hostCapabilityRuntime) StoreAppMeta(ctx context.Context, snapshot appMetaStoreSnapshot) error {
	if runtime == nil || runtime.client == nil || len(snapshot.Items) > MaxAppMetaEntries {
		return ErrTypedHandlesUnavailable
	}
	cleaned := emptyAppMetaStoreSnapshot()
	for id, item := range snapshot.Items {
		if item.AppID != id {
			return ErrAppMetaInvalid
		}
		norm, err := normalizeAppMeta(item)
		if err != nil {
			return err
		}
		cleaned.Items[id] = norm
	}
	value, err := json.Marshal(cleaned)
	if err != nil {
		return ErrTypedHandlesUnavailable
	}
	if len(value) > MaxConfigBytes {
		return ErrBoundExceeded
	}
	var response struct {
		Stored bool `json:"stored"`
	}
	if err := callHost(ctx, runtime.client, "state.put", map[string]any{"key": pluginAppMetaStateKey, "value": json.RawMessage(value)}, &response); err != nil {
		return err
	}
	if !response.Stored {
		return ErrTypedHandlesUnavailable
	}
	return nil
}
