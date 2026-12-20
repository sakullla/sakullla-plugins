package dockerapp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"

	pluginsdk "github.com/sakullla/nginx-reverse-emby/plugin-sdk/go"
)

const (
	pluginNotificationsStateKey = "notifications"
	notifySecretIDPrefix        = "notify-"

	MaxNotificationChannels       = 16
	MaxNotificationNameRunes      = 64
	MaxNotificationTemplateBytes  = 4096
	MaxNotificationCustomHeaders  = 8
	DefaultNotifyCooldownMinutes  = 15
	MaxNotifyCooldownMinutes      = 1440
	NotifyAppFilterAll            = "all"
	NotifyAppFilterApps           = "apps"
	NotifyAppFilterGroups         = "groups"

	NotifyChannelWebhook  = "webhook"
	NotifyChannelTelegram = "telegram"
	NotifyChannelDiscord  = "discord"
	NotifyChannelNtfy     = "ntfy"
	NotifyChannelBark     = "bark"
	NotifyChannelFeishu   = "feishu"
	NotifyChannelWeCom    = "wecom"
	NotifyChannelDingTalk = "dingtalk"

	NotifyEventContainerAnomaly     = "container.anomaly"
	NotifyEventContainerRecovered   = "container.recovered"
	NotifyEventImageUpdateAvailable = "image.update_available"
	NotifyEventAutoUpdateSucceeded  = "auto_update.succeeded"
	NotifyEventAutoUpdateFailed     = "auto_update.failed"
	NotifyEventBackupFailed         = "backup.failed"
	NotifyEventMigrationCompleted   = "migration.completed"
	NotifyEventMigrationFailed      = "migration.failed"
	NotifyEventNodeOffline          = "node.offline"
)

var (
	// ErrNotificationInvalid rejects malformed notification channel payloads.
	ErrNotificationInvalid = errors.New("notification channel configuration is invalid")
	// ErrNotificationNotFound reports a channel ID that does not exist.
	ErrNotificationNotFound = errors.New("notification channel is not found")
)

var allNotificationChannelTypes = []string{
	NotifyChannelWebhook,
	NotifyChannelTelegram,
	NotifyChannelDiscord,
	NotifyChannelNtfy,
	NotifyChannelBark,
	NotifyChannelFeishu,
	NotifyChannelWeCom,
	NotifyChannelDingTalk,
}

var allNotificationEvents = []string{
	NotifyEventContainerAnomaly,
	NotifyEventContainerRecovered,
	NotifyEventImageUpdateAvailable,
	NotifyEventAutoUpdateSucceeded,
	NotifyEventAutoUpdateFailed,
	NotifyEventBackupFailed,
	NotifyEventMigrationCompleted,
	NotifyEventMigrationFailed,
	NotifyEventNodeOffline,
}

// NotificationChannel is the persisted KV record for one notification channel.
// CredentialsSecret stores ONLY a JSON-encoded pluginsdk.ScopedSecretReference;
// plaintext tokens, URLs containing secrets, and signing secrets never enter KV.
type NotificationChannel struct {
	ID                string   `json:"id"`
	Name              string   `json:"name"`
	Type              string   `json:"type"`
	Enabled           bool     `json:"enabled"`
	AllowPrivateLAN   bool     `json:"allow_private_lan,omitempty"`
	Events            []string `json:"events"`
	AppFilterMode     string   `json:"app_filter_mode,omitempty"` // all | apps | groups
	AppIDs            []string `json:"app_ids,omitempty"`
	Groups            []string `json:"groups,omitempty"`
	CooldownMinutes   int      `json:"cooldown_minutes"`
	TargetSummary     string   `json:"target_summary,omitempty"`
	Method            string   `json:"method,omitempty"`
	BodyTemplate      string   `json:"body_template,omitempty"`
	ChatID            string   `json:"chat_id,omitempty"`
	ServerURL         string   `json:"server_url,omitempty"`
	Topic             string   `json:"topic,omitempty"`
	CredentialsSecret string   `json:"credentials_secret,omitempty"`
	CreatedAt         string   `json:"created_at,omitempty"`
	UpdatedAt         string   `json:"updated_at,omitempty"`
}

// NotificationChannelView is the redacted API projection returned to the UI.
// Secret references and secret material are never exposed.
type NotificationChannelView struct {
	ID                    string   `json:"id"`
	Name                  string   `json:"name"`
	Type                  string   `json:"type"`
	Enabled               bool     `json:"enabled"`
	AllowPrivateLAN       bool     `json:"allow_private_lan,omitempty"`
	Events                []string `json:"events"`
	AppFilterMode         string   `json:"app_filter_mode"`
	AppIDs                []string `json:"app_ids,omitempty"`
	Groups                []string `json:"groups,omitempty"`
	CooldownMinutes       int      `json:"cooldown_minutes"`
	TargetSummary         string   `json:"target_summary,omitempty"`
	Method                string   `json:"method,omitempty"`
	BodyTemplate          string   `json:"body_template,omitempty"`
	ChatID                string   `json:"chat_id,omitempty"`
	ServerURL             string   `json:"server_url,omitempty"`
	Topic                 string   `json:"topic,omitempty"`
	CredentialsConfigured bool     `json:"credentials_configured"`
	CreatedAt             string   `json:"created_at,omitempty"`
	UpdatedAt             string   `json:"updated_at,omitempty"`
}

// NotificationChannelWriteRequest is the create/update/test payload from the UI.
type NotificationChannelWriteRequest struct {
	ID              string            `json:"id"`
	Name            string            `json:"name"`
	Type            string            `json:"type"`
	Enabled         *bool             `json:"enabled,omitempty"`
	AllowPrivateLAN bool              `json:"allow_private_lan,omitempty"`
	Events          []string          `json:"events"`
	AppFilterMode   string            `json:"app_filter_mode,omitempty"`
	AppIDs          []string          `json:"app_ids,omitempty"`
	Groups          []string          `json:"groups,omitempty"`
	CooldownMinutes *int              `json:"cooldown_minutes,omitempty"`
	Method          string            `json:"method,omitempty"`
	BodyTemplate    string            `json:"body_template,omitempty"`
	ChatID          string            `json:"chat_id,omitempty"`
	ServerURL       string            `json:"server_url,omitempty"`
	Topic           string            `json:"topic,omitempty"`
	WebhookURL      string            `json:"webhook_url,omitempty"`
	BotToken        string            `json:"bot_token,omitempty"`
	AuthToken       string            `json:"auth_token,omitempty"`
	DeviceKey       string            `json:"device_key,omitempty"`
	SigningSecret   string            `json:"signing_secret,omitempty"`
	CustomHeaders   map[string]string `json:"custom_headers,omitempty"`
}

type notificationSecretMaterial struct {
	WebhookURL    string            `json:"webhook_url,omitempty"`
	BotToken      string            `json:"bot_token,omitempty"`
	AuthToken     string            `json:"auth_token,omitempty"`
	DeviceKey     string            `json:"device_key,omitempty"`
	SigningSecret string            `json:"signing_secret,omitempty"`
	CustomHeaders map[string]string `json:"custom_headers,omitempty"`
}

func (m notificationSecretMaterial) empty() bool {
	return strings.TrimSpace(m.WebhookURL) == "" &&
		strings.TrimSpace(m.BotToken) == "" &&
		strings.TrimSpace(m.AuthToken) == "" &&
		strings.TrimSpace(m.DeviceKey) == "" &&
		strings.TrimSpace(m.SigningSecret) == "" &&
		len(m.CustomHeaders) == 0
}

func (ch NotificationChannel) View() NotificationChannelView {
	mode := ch.AppFilterMode
	if mode == "" {
		mode = NotifyAppFilterAll
	}
	return NotificationChannelView{
		ID:                    ch.ID,
		Name:                  ch.Name,
		Type:                  ch.Type,
		Enabled:               ch.Enabled,
		AllowPrivateLAN:       ch.AllowPrivateLAN,
		Events:                slices.Clone(ch.Events),
		AppFilterMode:         mode,
		AppIDs:                slices.Clone(ch.AppIDs),
		Groups:                slices.Clone(ch.Groups),
		CooldownMinutes:       ch.CooldownMinutes,
		TargetSummary:         ch.TargetSummary,
		Method:                ch.Method,
		BodyTemplate:          ch.BodyTemplate,
		ChatID:                ch.ChatID,
		ServerURL:             ch.ServerURL,
		Topic:                 ch.Topic,
		CredentialsConfigured: ch.CredentialsConfigured(),
		CreatedAt:             ch.CreatedAt,
		UpdatedAt:             ch.UpdatedAt,
	}
}

func (ch NotificationChannel) CredentialsConfigured() bool {
	_, ok := decodeBackupS3Reference(ch.CredentialsSecret)
	return ok
}

func (ch NotificationChannel) SSRFPolicy() SSRFPolicy {
	if ch.AllowPrivateLAN {
		return SSRFPolicyAllowPrivateLAN
	}
	return SSRFPolicyStrictPublic
}

func validNotificationChannelType(value string) bool {
	return slices.Contains(allNotificationChannelTypes, strings.ToLower(strings.TrimSpace(value)))
}

func validNotificationEvent(value string) bool {
	return slices.Contains(allNotificationEvents, strings.ToLower(strings.TrimSpace(value)))
}

func normalizeNotificationEvents(events []string) ([]string, error) {
	if len(events) == 0 {
		return slices.Clone(allNotificationEvents), nil
	}
	seen := map[string]struct{}{}
	out := make([]string, 0, len(events))
	for _, raw := range events {
		e := strings.ToLower(strings.TrimSpace(raw))
		if !validNotificationEvent(e) {
			return nil, fmt.Errorf("%w: unsupported event %q", ErrNotificationInvalid, raw)
		}
		if _, dup := seen[e]; dup {
			continue
		}
		seen[e] = struct{}{}
		out = append(out, e)
	}
	sort.Strings(out)
	return out, nil
}

func (ch NotificationChannel) Validate() error {
	if !validID(ch.ID) {
		return fmt.Errorf("%w: id is invalid", ErrNotificationInvalid)
	}
	if strings.TrimSpace(ch.Name) == "" || !validPlainMetaText(ch.Name, MaxNotificationNameRunes) {
		return fmt.Errorf("%w: name is invalid", ErrNotificationInvalid)
	}
	if !validNotificationChannelType(ch.Type) {
		return fmt.Errorf("%w: type is invalid", ErrNotificationInvalid)
	}
	if ch.CooldownMinutes < 0 || ch.CooldownMinutes > MaxNotifyCooldownMinutes {
		return fmt.Errorf("%w: cooldown_minutes out of range", ErrNotificationInvalid)
	}
	if len(ch.BodyTemplate) > MaxNotificationTemplateBytes {
		return fmt.Errorf("%w: body_template exceeds limit", ErrNotificationInvalid)
	}
	switch ch.AppFilterMode {
	case "", NotifyAppFilterAll, NotifyAppFilterApps, NotifyAppFilterGroups:
	default:
		return fmt.Errorf("%w: app_filter_mode is invalid", ErrNotificationInvalid)
	}
	for _, appID := range ch.AppIDs {
		if !validID(appID) {
			return fmt.Errorf("%w: app_ids contains invalid id", ErrNotificationInvalid)
		}
	}
	for _, grp := range ch.Groups {
		if !validPlainMetaText(grp, MaxAppMetaGroupRunes) {
			return fmt.Errorf("%w: groups contains invalid entry", ErrNotificationInvalid)
		}
	}
	for _, evt := range ch.Events {
		if !validNotificationEvent(evt) {
			return fmt.Errorf("%w: events contains invalid entry", ErrNotificationInvalid)
		}
	}
	if ch.ServerURL != "" {
		if _, err := ValidateSSRFURL(ch.ServerURL, ch.SSRFPolicy()); err != nil {
			return fmt.Errorf("%w: server_url rejected: %v", ErrNotificationInvalid, err)
		}
	}
	return nil
}

func cloneNotificationChannel(ch NotificationChannel) NotificationChannel {
	out := ch
	out.Events = slices.Clone(ch.Events)
	out.AppIDs = slices.Clone(ch.AppIDs)
	out.Groups = slices.Clone(ch.Groups)
	return out
}

// maskURLForSummary builds a safe non-sensitive target summary (scheme + host +
// masked path suffix) without leaking webhook tokens or query secrets.
func maskURLForSummary(rawURL string) string {
	parsed, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil || parsed == nil || parsed.Host == "" {
		return ""
	}
	base := parsed.Scheme + "://" + parsed.Host
	p := strings.Trim(parsed.Path, "/")
	if p == "" {
		return base
	}
	if len(p) <= 6 {
		return base + "/***"
	}
	return base + "/..." + p[len(p)-4:]
}

func buildNotificationTargetSummary(ch NotificationChannel, mat notificationSecretMaterial) string {
	switch ch.Type {
	case NotifyChannelTelegram:
		if ch.ChatID != "" {
			return "telegram:chat=" + sanitizeBoundedText(ch.ChatID, 48)
		}
		return "telegram"
	case NotifyChannelNtfy:
		base := ch.ServerURL
		if base == "" {
			base = "https://ntfy.sh"
		}
		if parsed, err := url.Parse(base); err == nil && parsed.Host != "" {
			if ch.Topic != "" {
				return parsed.Scheme + "://" + parsed.Host + "/" + sanitizeBoundedText(ch.Topic, 48)
			}
			return parsed.Scheme + "://" + parsed.Host
		}
		return sanitizeBoundedText(ch.Topic, 64)
	case NotifyChannelBark:
		base := ch.ServerURL
		if base == "" {
			base = "https://api.day.app"
		}
		if parsed, err := url.Parse(base); err == nil && parsed.Host != "" {
			suffix := "***"
			if len(mat.DeviceKey) > 4 {
				suffix = "..." + mat.DeviceKey[len(mat.DeviceKey)-4:]
			}
			return parsed.Scheme + "://" + parsed.Host + "/" + suffix
		}
		return "bark"
	default:
		if summary := maskURLForSummary(mat.WebhookURL); summary != "" {
			return summary
		}
		return ch.TargetSummary
	}
}

// ============================================================================
// Notification KV Persistence
// ============================================================================

type notificationStoreSnapshot struct {
	Items map[string]NotificationChannel `json:"items"`
}

func emptyNotificationStoreSnapshot() notificationStoreSnapshot {
	return notificationStoreSnapshot{Items: map[string]NotificationChannel{}}
}

func cloneNotificationStoreSnapshot(src notificationStoreSnapshot) notificationStoreSnapshot {
	out := emptyNotificationStoreSnapshot()
	for id, ch := range src.Items {
		out.Items[id] = cloneNotificationChannel(ch)
	}
	return out
}

type notificationSnapshotStore interface {
	LoadNotifications(context.Context) (notificationStoreSnapshot, bool, error)
	StoreNotifications(context.Context, notificationStoreSnapshot) error
}

type memoryNotificationSnapshotStore struct {
	mu    sync.Mutex
	found bool
	data  notificationStoreSnapshot
}

func (m *memoryNotificationSnapshotStore) LoadNotifications(context.Context) (notificationStoreSnapshot, bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if !m.found {
		return notificationStoreSnapshot{}, false, nil
	}
	return cloneNotificationStoreSnapshot(m.data), true, nil
}

func (m *memoryNotificationSnapshotStore) StoreNotifications(_ context.Context, snap notificationStoreSnapshot) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.data = cloneNotificationStoreSnapshot(snap)
	m.found = true
	return nil
}

type persistedNotificationStore struct {
	mu      sync.Mutex
	backend notificationSnapshotStore
	now     func() time.Time
}

func newPersistedNotificationStore(backend notificationSnapshotStore) *persistedNotificationStore {
	return &persistedNotificationStore{backend: backend, now: time.Now}
}

func (s *persistedNotificationStore) List(ctx context.Context) ([]NotificationChannel, error) {
	if s == nil {
		return nil, ErrTypedHandlesUnavailable
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	snap, err := s.loadSnapshot(ctx)
	if err != nil {
		return nil, err
	}
	items := make([]NotificationChannel, 0, len(snap.Items))
	for _, item := range snap.Items {
		items = append(items, cloneNotificationChannel(item))
	}
	sort.Slice(items, func(i, j int) bool {
		if items[i].Name != items[j].Name {
			return items[i].Name < items[j].Name
		}
		return items[i].ID < items[j].ID
	})
	return items, nil
}

func (s *persistedNotificationStore) Get(ctx context.Context, id string) (NotificationChannel, bool, error) {
	if s == nil {
		return NotificationChannel{}, false, ErrTypedHandlesUnavailable
	}
	id = strings.TrimSpace(id)
	if !validID(id) {
		return NotificationChannel{}, false, nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	snap, err := s.loadSnapshot(ctx)
	if err != nil {
		return NotificationChannel{}, false, err
	}
	ch, ok := snap.Items[id]
	if !ok {
		return NotificationChannel{}, false, nil
	}
	return cloneNotificationChannel(ch), true, nil
}

func (s *persistedNotificationStore) Upsert(ctx context.Context, ch NotificationChannel) (NotificationChannel, error) {
	if s == nil {
		return NotificationChannel{}, ErrTypedHandlesUnavailable
	}
	if err := ch.Validate(); err != nil {
		return NotificationChannel{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	snap, err := s.loadSnapshot(ctx)
	if err != nil {
		return NotificationChannel{}, err
	}
	existing, exists := snap.Items[ch.ID]
	if !exists && len(snap.Items) >= MaxNotificationChannels {
		return NotificationChannel{}, ErrBoundExceeded
	}
	nowFn := s.now
	if nowFn == nil {
		nowFn = time.Now
	}
	ts := nowFn().UTC().Format(time.RFC3339)
	if exists && existing.CreatedAt != "" {
		ch.CreatedAt = existing.CreatedAt
	} else if ch.CreatedAt == "" {
		ch.CreatedAt = ts
	}
	ch.UpdatedAt = ts
	snap.Items[ch.ID] = cloneNotificationChannel(ch)
	encoded, err := json.Marshal(snap)
	if err != nil || len(encoded) > MaxConfigBytes {
		return NotificationChannel{}, ErrBoundExceeded
	}
	if err := s.persist(ctx, snap); err != nil {
		return NotificationChannel{}, err
	}
	return cloneNotificationChannel(ch), nil
}

func (s *persistedNotificationStore) Delete(ctx context.Context, id string) (NotificationChannel, error) {
	if s == nil {
		return NotificationChannel{}, ErrTypedHandlesUnavailable
	}
	id = strings.TrimSpace(id)
	if !validID(id) {
		return NotificationChannel{}, ErrNotificationNotFound
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	snap, err := s.loadSnapshot(ctx)
	if err != nil {
		return NotificationChannel{}, err
	}
	existing, exists := snap.Items[id]
	if !exists {
		return NotificationChannel{}, ErrNotificationNotFound
	}
	delete(snap.Items, id)
	if err := s.persist(ctx, snap); err != nil {
		return NotificationChannel{}, err
	}
	return cloneNotificationChannel(existing), nil
}

func (s *persistedNotificationStore) loadSnapshot(ctx context.Context) (notificationStoreSnapshot, error) {
	if s.backend == nil {
		return notificationStoreSnapshot{}, ErrTypedHandlesUnavailable
	}
	snap, found, err := s.backend.LoadNotifications(ctx)
	if err != nil {
		return notificationStoreSnapshot{}, err
	}
	if !found {
		return emptyNotificationStoreSnapshot(), nil
	}
	if len(snap.Items) > MaxNotificationChannels {
		return notificationStoreSnapshot{}, ErrTypedHandlesUnavailable
	}
	return cloneNotificationStoreSnapshot(snap), nil
}

func (s *persistedNotificationStore) persist(ctx context.Context, snap notificationStoreSnapshot) error {
	if s.backend == nil {
		return ErrTypedHandlesUnavailable
	}
	if len(snap.Items) > MaxNotificationChannels {
		return ErrBoundExceeded
	}
	return s.backend.StoreNotifications(ctx, cloneNotificationStoreSnapshot(snap))
}

func (runtime *hostCapabilityRuntime) LoadNotifications(ctx context.Context) (notificationStoreSnapshot, bool, error) {
	if runtime == nil || runtime.client == nil {
		return notificationStoreSnapshot{}, false, ErrTypedHandlesUnavailable
	}
	var response struct {
		Found bool            `json:"found"`
		Value json.RawMessage `json:"value"`
	}
	if err := callHost(ctx, runtime.client, "state.get", map[string]any{"key": pluginNotificationsStateKey}, &response); err != nil {
		return notificationStoreSnapshot{}, false, err
	}
	if !response.Found {
		return notificationStoreSnapshot{}, false, nil
	}
	var snap notificationStoreSnapshot
	if len(response.Value) == 0 || json.Unmarshal(response.Value, &snap) != nil || len(snap.Items) > MaxNotificationChannels {
		return notificationStoreSnapshot{}, false, ErrTypedHandlesUnavailable
	}
	cleaned := emptyNotificationStoreSnapshot()
	for id, item := range snap.Items {
		if item.ID != id || item.Validate() != nil {
			continue
		}
		cleaned.Items[id] = cloneNotificationChannel(item)
	}
	return cleaned, true, nil
}

func (runtime *hostCapabilityRuntime) StoreNotifications(ctx context.Context, snap notificationStoreSnapshot) error {
	if runtime == nil || runtime.client == nil || len(snap.Items) > MaxNotificationChannels {
		return ErrTypedHandlesUnavailable
	}
	cloned := cloneNotificationStoreSnapshot(snap)
	for id, item := range cloned.Items {
		if item.ID != id || item.Validate() != nil {
			return ErrNotificationInvalid
		}
	}
	value, err := json.Marshal(cloned)
	if err != nil || len(value) > MaxConfigBytes {
		return ErrBoundExceeded
	}
	var response struct {
		Stored bool `json:"stored"`
	}
	if err := callHost(ctx, runtime.client, "state.put", map[string]any{"key": pluginNotificationsStateKey, "value": json.RawMessage(value)}, &response); err != nil {
		return err
	}
	if !response.Stored {
		return ErrTypedHandlesUnavailable
	}
	return nil
}

// ============================================================================
// Scoped-Secret Credential Management (reuses secret-scope:docker-app-backup
// with notify-* key prefix isolation per ADR-3)
// ============================================================================

func notifyNewSecretID(channelID string) (string, error) {
	suffix, err := backupS3RandomHex(6)
	if err != nil {
		return "", err
	}
	base := notifySecretIDPrefix + strings.TrimSpace(channelID)
	maxBase := 64 - 1 - len(suffix)
	if len(base) > maxBase {
		base = strings.TrimRight(base[:maxBase], "-")
	}
	return base + "-" + suffix, nil
}

func (controller *Controller) storeNotificationCredentials(ctx context.Context, channelID string, mat notificationSecretMaterial, existingRef string) (string, bool, error) {
	if controller == nil || controller.backupSecrets == nil {
		return "", false, ErrTypedHandlesUnavailable
	}
	instanceID, err := pluginsdk.PluginInstanceIDFromEnvironment()
	if err != nil {
		return "", false, ErrTypedHandlesUnavailable
	}
	encoded, err := json.Marshal(mat)
	if err != nil {
		return "", false, ErrNotificationInvalid
	}
	material, err := pluginsdk.NewManagedSecretMaterial(encoded)
	if err != nil {
		return "", false, ErrNotificationInvalid
	}
	defer material.Close()

	var (
		secretID string
		action   = pluginsdk.ScopedSecretCreate
		version  string
		created  = true
	)
	if current, ok := decodeBackupS3Reference(existingRef); ok && current.InstanceID == instanceID && strings.HasPrefix(current.ID, notifySecretIDPrefix) {
		secretID = current.ID
		version = current.Version
		action = pluginsdk.ScopedSecretRotate
		created = false
	} else {
		secretID, err = notifyNewSecretID(channelID)
		if err != nil {
			return "", false, ErrOperationFailed
		}
	}

	reference := pluginsdk.ScopedSecretReference{
		InstanceID: instanceID,
		ID:         secretID,
		Scope:      backupSecretScope,
		Version:    version,
	}
	request := pluginsdk.ScopedSecretRequest{
		Action:    action,
		Reference: reference,
		Material:  material,
		Binding:   pluginsdk.ManagedBinding{InstanceID: instanceID, Generation: controller.backupS3Generation(), EntryID: instanceID},
	}
	if err := request.Validate(); err != nil {
		return "", false, ErrNotificationInvalid
	}
	response, err := controller.backupSecrets.ScopedSecret(ctx, request)
	if response.Material != nil {
		response.Material.Close()
	}
	if err != nil {
		return "", false, safeFailure(ErrOperationFailed, err)
	}
	if err := response.ValidateFor(request); err != nil {
		return "", false, ErrOperationFailed
	}
	persisted, err := json.Marshal(response.Reference)
	if err != nil {
		return "", false, ErrOperationFailed
	}
	return string(persisted), created, nil
}

func (controller *Controller) readNotificationCredentials(ctx context.Context, rawRef string) (notificationSecretMaterial, error) {
	if strings.TrimSpace(rawRef) == "" {
		return notificationSecretMaterial{}, nil
	}
	if controller == nil || controller.backupSecrets == nil {
		return notificationSecretMaterial{}, ErrTypedHandlesUnavailable
	}
	reference, ok := decodeBackupS3Reference(rawRef)
	if !ok || !strings.HasPrefix(reference.ID, notifySecretIDPrefix) {
		return notificationSecretMaterial{}, ErrNotificationInvalid
	}
	request := pluginsdk.ScopedSecretRequest{
		Action:    pluginsdk.ScopedSecretRead,
		Reference: reference,
		Binding:   pluginsdk.ManagedBinding{InstanceID: reference.InstanceID, Generation: controller.backupS3Generation(), EntryID: reference.InstanceID},
	}
	if err := request.Validate(); err != nil {
		return notificationSecretMaterial{}, ErrNotificationInvalid
	}
	response, err := controller.backupSecrets.ScopedSecret(ctx, request)
	if response.Material != nil {
		defer response.Material.Close()
	}
	if err != nil {
		return notificationSecretMaterial{}, safeFailure(ErrOperationFailed, err)
	}
	if err := response.ValidateFor(request); err != nil || response.Material == nil {
		return notificationSecretMaterial{}, ErrOperationFailed
	}
	var mat notificationSecretMaterial
	if err := response.Material.WithBytes(func(value []byte) error {
		return json.Unmarshal(value, &mat)
	}); err != nil {
		return notificationSecretMaterial{}, ErrNotificationInvalid
	}
	return mat, nil
}
