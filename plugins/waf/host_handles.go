package waf

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	pluginsdk "github.com/sakullla/nginx-reverse-emby/plugin-sdk/go"
)

type operationKeyContextKey struct{}

var (
	wafOperationBootNonce = newWAFOperationBootNonce()
	wafOperationSeq       atomic.Uint64
)

func newWAFOperationBootNonce() string {
	var raw [8]byte
	if _, err := rand.Read(raw[:]); err == nil {
		return hex.EncodeToString(raw[:])
	}
	return strconv.FormatInt(time.Now().UnixNano(), 16)
}

func withOperationKey(ctx context.Context, key string) context.Context {
	trimmed := strings.TrimSpace(key)
	if trimmed == "" {
		return ctx
	}
	return context.WithValue(ctx, operationKeyContextKey{}, trimmed)
}

func operationKeyFromContext(ctx context.Context) string {
	if ctx == nil {
		return ""
	}
	value, _ := ctx.Value(operationKeyContextKey{}).(string)
	return strings.TrimSpace(value)
}

const (
	hostHTTPRuleOperation   = pluginsdk.HostRuntimeHTTPRule
	hostHTTPRuleActionList  = pluginsdk.HTTPRuleActionList
	hostInstanceConfigOp    = pluginsdk.HostRuntimeInstanceConfig
	hostEventListOp         = pluginsdk.HostRuntimeEventList
	hostPolicyStateManageOp = pluginsdk.HostRuntimePolicyStateManage
	hostWAFRuleMatchCode    = "waf.rule_match"
)

type hostRuntimeCaller interface {
	Call(context.Context, pluginsdk.HostRuntimeCall, any) error
}

type hostCapabilityRuntime struct {
	client hostRuntimeCaller
}

func newHostCapabilityRuntime(client hostRuntimeCaller) *hostCapabilityRuntime {
	if client == nil {
		return nil
	}
	return &hostCapabilityRuntime{client: client}
}

func (runtime *hostCapabilityRuntime) List(ctx context.Context, agentID string) ([]HTTPEntry, error) {
	if runtime == nil || runtime.client == nil {
		return nil, ErrUnavailable
	}
	if !validAgentID(agentID) {
		return nil, ErrAgentRequired
	}
	request := pluginsdk.HTTPRuleRequest{Action: hostHTTPRuleActionList, AgentID: agentID}
	if err := request.Validate(); err != nil {
		return nil, ErrUnavailable
	}
	var response pluginsdk.HTTPRuleListResponse
	if err := callHost(ctx, runtime.client, "", hostHTTPRuleOperation, request, &response); err != nil {
		return nil, ErrUnavailable
	}
	entries := make([]HTTPEntry, 0, len(response.Rules))
	for _, item := range response.Rules {
		ref := strings.TrimSpace(item.RuleRef)
		if ref == "" {
			continue
		}
		entries = append(entries, projectHostHTTPEntry(item, ref))
	}
	return entries, nil
}

func projectHostHTTPEntry(item pluginsdk.HTTPRuleListItem, ref string) HTTPEntry {
	entry := HTTPEntry{
		RuleRef:     ref,
		FrontendURL: strings.TrimSpace(item.FrontendURL),
		Backend:     strings.TrimSpace(item.Backend),
		Enabled:     item.Enabled,
	}
	if item.PolicyRef == nil || strings.TrimSpace(item.PolicyRef.ID) == "" {
		return entry
	}
	entry.Attached = true
	overlay, err := ParseEntryOverlay(item.PolicyRef.Overlay)
	if err != nil {
		entry.OverlayInvalid = true
		entry.Notice = invalidOverlayNotice
		return entry
	}
	if overlay != nil {
		if overlay.Mode != "" && !validConfigMode(overlay.Mode) {
			entry.OverlayInvalid = true
			entry.Notice = invalidOverlayNotice
			return entry
		}
		entry.Mode = overlay.Mode
		entry.Overlay = overlay
	}
	return entry
}

func (runtime *hostCapabilityRuntime) SetMode(ctx context.Context, agentID, ruleRef, mode string) error {
	if runtime == nil || runtime.client == nil {
		return ErrUnavailable
	}
	if !validAgentID(agentID) {
		return ErrAgentRequired
	}
	if strings.TrimSpace(ruleRef) == "" {
		return ErrUnknownEntry
	}
	if !validConfigMode(mode) {
		return ErrInvalidMode
	}
	overlay, err := json.Marshal(struct {
		Mode string `json:"mode"`
	}{Mode: mode})
	if err != nil {
		return ErrUnavailable
	}
	request := pluginsdk.HTTPRuleRequest{
		Action:  pluginsdk.HTTPRuleActionCutover,
		AgentID: agentID,
		RuleRef: ruleRef,
		Overlay: overlay,
	}
	if err := request.Validate(); err != nil {
		return ErrUnavailable
	}
	if err := callHost(ctx, runtime.client, overlayOperationID(ctx, agentID, ruleRef, mode), hostHTTPRuleOperation, request, nil); err != nil {
		return ErrUnavailable
	}
	return nil
}

func (runtime *hostCapabilityRuntime) SetOverlay(ctx context.Context, agentID, ruleRef string, overlay EntryOverlay) error {
	if runtime == nil || runtime.client == nil {
		return ErrUnavailable
	}
	if !validAgentID(agentID) {
		return ErrAgentRequired
	}
	if strings.TrimSpace(ruleRef) == "" {
		return ErrUnknownEntry
	}
	if err := overlay.Validate(); err != nil {
		return err
	}
	encoded, err := overlay.MarshalHostJSON()
	if err != nil {
		return err
	}
	request := pluginsdk.HTTPRuleRequest{
		Action:  pluginsdk.HTTPRuleActionCutover,
		AgentID: agentID,
		RuleRef: ruleRef,
		Overlay: encoded,
	}
	if err := request.Validate(); err != nil {
		return ErrInvalidConfig
	}
	if err := callHost(ctx, runtime.client, overlayOperationID(ctx, agentID, ruleRef, string(encoded)), hostHTTPRuleOperation, request, nil); err != nil {
		return ErrUnavailable
	}
	return nil
}

func (runtime *hostCapabilityRuntime) StoreConfig(ctx context.Context, config Configuration) error {
	if runtime == nil || runtime.client == nil {
		return ErrUnavailable
	}
	wire := config.canonicalizeForWire()
	encoded, err := json.Marshal(wire)
	if err != nil {
		return ErrUnavailable
	}
	if len(encoded) > maxConfigJSONBytes {
		return ErrBoundExceeded
	}
	request := pluginsdk.InstanceConfigRequest{Config: encoded}
	if err := request.Validate(); err != nil {
		if len(encoded) >= pluginsdk.PluginHostPayloadMaxBytes || len(encoded) > maxConfigJSONBytes {
			return ErrBoundExceeded
		}
		return ErrInvalidConfig
	}
	var response pluginsdk.InstanceConfigResponse
	if err := callHost(ctx, runtime.client, configOperationID(ctx), hostInstanceConfigOp, request, &response); err != nil {
		return ErrUnavailable
	}
	if !response.Stored {
		return ErrUnavailable
	}
	return nil
}

func (runtime *hostCapabilityRuntime) ListEvents(ctx context.Context, agentID string) ([]SecurityEvent, error) {
	page, err := runtime.QueryEvents(ctx, EventQuery{AgentID: agentID})
	if err != nil {
		return nil, err
	}
	return page.Events, nil
}

func (runtime *hostCapabilityRuntime) QueryEvents(ctx context.Context, query EventQuery) (EventPageResult, error) {
	if runtime == nil || runtime.client == nil {
		return EventPageResult{}, ErrUnavailable
	}
	if !validAgentID(query.AgentID) {
		return EventPageResult{}, ErrAgentRequired
	}
	request := pluginsdk.EventListRequest{
		AgentID:     query.AgentID,
		Code:        hostWAFRuleMatchCode,
		Path:        strings.TrimSpace(query.Path),
		Disposition: strings.TrimSpace(query.Disposition),
		Since:       strings.TrimSpace(query.Since),
		Until:       strings.TrimSpace(query.Until),
		Limit:       query.Limit,
		Cursor:      strings.TrimSpace(query.Cursor),
	}
	if err := request.Validate(); err != nil {
		return EventPageResult{}, ErrInvalidConfig
	}
	var response pluginsdk.EventListResponse
	if err := callHost(ctx, runtime.client, "", hostEventListOp, request, &response); err != nil {
		return EventPageResult{}, ErrUnavailable
	}
	events := make([]SecurityEvent, 0, len(response.Events))
	for _, item := range response.Events {
		if event, ok := projectHostPolicyEvent(item); ok {
			events = append(events, event)
		}
	}
	return EventPageResult{
		Events:     events,
		NextCursor: strings.TrimSpace(response.NextCursor),
	}, nil
}

func projectHostPolicyEvent(item pluginsdk.PolicyEvent) (SecurityEvent, bool) {
	code := strings.TrimSpace(item.Code)
	if code != "" && code != hostWAFRuleMatchCode {
		return SecurityEvent{}, false
	}
	disposition := strings.TrimSpace(item.Disposition)
	if disposition == "" {
		disposition = strings.TrimSpace(item.Action)
	}
	if disposition != "" && !validMode(disposition) {
		return SecurityEvent{}, false
	}
	return SecurityEvent{
		EventID:       strings.TrimSpace(item.EventID),
		SourceAddress: strings.TrimSpace(item.SourceAddress),
		Site:          strings.TrimSpace(item.Site),
		Path:          strings.TrimSpace(item.Path),
		Method:        strings.TrimSpace(item.Method),
		Target:        strings.TrimSpace(item.Target),
		Category:      strings.TrimSpace(item.Category),
		Score:         item.Score,
		MatchedSample: strings.TrimSpace(item.MatchedSample),
		RequestID:     strings.TrimSpace(item.RequestID),
		RuleID:        strings.TrimSpace(item.RuleID),
		RuleIDs:       strings.TrimSpace(item.RuleIDs),
		Digest:        strings.TrimSpace(item.Digest),
		Disposition:   disposition,
		Reason:        strings.TrimSpace(item.Reason),
		CreatedAt:     strings.TrimSpace(item.CreatedAt),
		AgentID:       strings.TrimSpace(item.AgentID),
	}, true
}

func validateBanKey(key string) error {
	trimmed := strings.TrimSpace(key)
	if trimmed != key || !strings.HasPrefix(key, pluginsdk.PolicyStateManageAllowedKeyPrefix) {
		return ErrInvalidBanKey
	}
	if len(key) <= len(pluginsdk.PolicyStateManageAllowedKeyPrefix) || len(key) > pluginsdk.PolicyStateManageMaxKeyBytes {
		return ErrInvalidBanKey
	}
	for i := 0; i < len(key); i++ {
		if key[i] <= 0x20 || key[i] >= 0x7f {
			return ErrInvalidBanKey
		}
	}
	return nil
}

func (runtime *hostCapabilityRuntime) ListBans(ctx context.Context, agentID string, limit int) (BanListResult, error) {
	if runtime == nil || runtime.client == nil {
		return BanListResult{}, ErrUnavailable
	}
	if !validAgentID(agentID) {
		return BanListResult{}, ErrAgentRequired
	}
	if limit == 0 {
		limit = pluginsdk.PolicyStateManageMaxListLimit
	}
	if limit < 0 || limit > pluginsdk.PolicyStateManageMaxListLimit {
		return BanListResult{}, ErrInvalidConfig
	}
	request := pluginsdk.PolicyStateManageRequest{
		Action:  pluginsdk.PolicyStateManageActionList,
		AgentID: agentID,
		Prefix:  pluginsdk.PolicyStateManageAllowedKeyPrefix,
		Limit:   limit,
	}
	if err := request.Validate(); err != nil {
		return BanListResult{}, ErrInvalidConfig
	}
	var response pluginsdk.PolicyStateManageResponse
	if err := callHostRaw(ctx, runtime.client, "", hostPolicyStateManageOp, request, &response); err != nil {
		return BanListResult{}, fmt.Errorf("%w: %v", ErrNodeOffline, err)
	}
	bans := make([]ActiveBan, 0, len(response.Entries))
	for _, entry := range response.Entries {
		if !strings.HasPrefix(entry.Key, pluginsdk.PolicyStateManageAllowedKeyPrefix) {
			continue
		}
		bans = append(bans, projectActiveBan(entry))
	}
	return BanListResult{
		Bans:      bans,
		Truncated: response.Truncated,
	}, nil
}

func (runtime *hostCapabilityRuntime) DeleteBan(ctx context.Context, agentID, key string) (bool, error) {
	if runtime == nil || runtime.client == nil {
		return false, ErrUnavailable
	}
	if !validAgentID(agentID) {
		return false, ErrAgentRequired
	}
	if err := validateBanKey(key); err != nil {
		return false, err
	}
	request := pluginsdk.PolicyStateManageRequest{
		Action:  pluginsdk.PolicyStateManageActionDelete,
		AgentID: agentID,
		Key:     key,
	}
	if err := request.Validate(); err != nil {
		return false, ErrInvalidBanKey
	}
	var response pluginsdk.PolicyStateManageResponse
	if err := callHostRaw(ctx, runtime.client, banOperationID(ctx, agentID, key), hostPolicyStateManageOp, request, &response); err != nil {
		return false, fmt.Errorf("%w: %v", ErrNodeOffline, err)
	}
	return response.Deleted, nil
}

func projectActiveBan(entry pluginsdk.PolicyStateEntry) ActiveBan {
	ban := ActiveBan{
		Key:   entry.Key,
		TTLMs: entry.TTLMs,
	}
	// Parse `waf:ban:<scope>:<source>` suffix.
	suffix := strings.TrimPrefix(entry.Key, pluginsdk.PolicyStateManageAllowedKeyPrefix)
	if scope, src, ok := strings.Cut(suffix, ":"); ok {
		ban.Scope = scope
		ban.Source = src
	} else {
		ban.Source = suffix
	}
	if len(entry.Value) > 0 {
		var rec struct {
			RuleID      string `json:"rule_id"`
			Reason      string `json:"reason"`
			Source      string `json:"source"`
			Tier        uint8  `json:"tier"`
			Score       uint32 `json:"score"`
			ExpiresAtMs uint64 `json:"expires_at_ms"`
		}
		if err := json.Unmarshal(entry.Value, &rec); err == nil {
			ban.RuleID = rec.RuleID
			ban.Reason = rec.Reason
			if rec.Source != "" {
				ban.Source = rec.Source
			}
			ban.Tier = rec.Tier
			ban.Score = rec.Score
			ban.ExpiresAtMs = rec.ExpiresAtMs
		} else {
			ban.RawValue = string(entry.Value)
		}
	}
	return ban
}

func bindProductionHostCapabilities(config ControllerConfig) ControllerConfig {
	client, err := pluginsdk.NewHostRuntimeClientFromEnvironment()
	if err != nil || client == nil {
		return config
	}
	runtime := newHostCapabilityRuntime(client)
	if config.IPRuntime == nil {
		config.IPRuntime = client
	}
	if config.Catalog == nil {
		config.Catalog = runtime
	}
	if config.Overlays == nil {
		config.Overlays = runtime
	}
	if config.Events == nil {
		config.Events = runtime
	}
	if config.Configs == nil {
		config.Configs = runtime
	}
	if config.PolicyState == nil {
		config.PolicyState = runtime
	}
	return config
}

func overlayOperationID(ctx context.Context, agentID, ruleRef, mode string) string {
	if key := operationKeyFromContext(ctx); key != "" {
		sum := sha256.Sum256([]byte(key + "\x00" + strings.TrimSpace(agentID) + "\x00" + strings.TrimSpace(ruleRef) + "\x00" + strings.TrimSpace(mode)))
		return "waf.overlay.key." + hex.EncodeToString(sum[:12])
	}
	return "waf.overlay." + wafOperationBootNonce + "." + strconv.FormatUint(wafOperationSeq.Add(1), 10)
}

func configOperationID(ctx context.Context) string {
	if key := operationKeyFromContext(ctx); key != "" {
		sum := sha256.Sum256([]byte(key))
		return "waf.config.key." + hex.EncodeToString(sum[:12])
	}
	return "waf.config." + wafOperationBootNonce + "." + strconv.FormatUint(wafOperationSeq.Add(1), 10)
}

func banOperationID(ctx context.Context, agentID, key string) string {
	if opKey := operationKeyFromContext(ctx); opKey != "" {
		sum := sha256.Sum256([]byte(opKey + "\x00" + strings.TrimSpace(agentID) + "\x00" + key))
		return "waf.ban.key." + hex.EncodeToString(sum[:12])
	}
	return "waf.ban." + wafOperationBootNonce + "." + strconv.FormatUint(wafOperationSeq.Add(1), 10)
}

func callHost(ctx context.Context, client hostRuntimeCaller, operationID, operation string, payload any, result any) error {
	if err := callHostRaw(ctx, client, operationID, operation, payload, result); err != nil {
		return ErrUnavailable
	}
	return nil
}

func callHostRaw(ctx context.Context, client hostRuntimeCaller, operationID, operation string, payload any, result any) error {
	if client == nil {
		return ErrUnavailable
	}
	encoded, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	var raw json.RawMessage
	if err := client.Call(ctx, pluginsdk.HostRuntimeCall{Operation: operation, OperationID: operationID, Payload: encoded}, &raw); err != nil {
		return err
	}
	if result == nil || len(raw) == 0 {
		return nil
	}
	if err := json.Unmarshal(raw, result); err != nil {
		return err
	}
	return nil
}
