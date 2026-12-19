package waf

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"

	pluginsdk "github.com/sakullla/nginx-reverse-emby/plugin-sdk/go"
)

const (
	localBanScopeNotice = "频控与临时封禁基于节点本地原子状态生效，不跨节点同步。"
	windowStatsNotice   = "统计聚合仅基于当前宿主事件窗口内返回的记录，不代表全历史统计。"
)

func managedRuleCatalog() []ManagedRule {
	return cachedManagedRules
}

// ============================================================================
// Scenario Presets (R10)
// ============================================================================

type PresetSettings struct {
	DefaultMode         string             `json:"default_mode,omitempty"`
	Profile             string             `json:"profile"`
	AnomalyThreshold    int                `json:"anomaly_threshold"`
	BodyInspectMaxBytes int                `json:"body_inspect_max_bytes"`
	BodyTruncatedAction string             `json:"body_truncated_action"`
	AdaptiveBan         *AdaptiveBanConfig `json:"adaptive_ban,omitempty"`
	Exclusions          []Exclusion        `json:"exclusions,omitempty"`
}

type PresetDefinition struct {
	ID       string         `json:"id"`
	NameZH   string         `json:"name_zh"`
	NameEN   string         `json:"name_en"`
	DescZH   string         `json:"desc_zh"`
	DescEN   string         `json:"desc_en"`
	Settings PresetSettings `json:"settings"`
}

func builtInPresets() []PresetDefinition {
	return []PresetDefinition{
		{
			ID:     "standard_web",
			NameZH: "标准 Web 防护",
			NameEN: "Standard Web Protection",
			DescZH: "平衡档位（阈值 5），开启前缀静默放行，适合常规反向代理站点与 Web 应用。",
			DescEN: "Balanced profile (threshold 5) with silent prefix body inspection for general web apps.",
			Settings: PresetSettings{
				DefaultMode:         ModeDeny,
				Profile:             ProfileBalanced,
				AnomalyThreshold:    5,
				BodyInspectMaxBytes: 8192,
				BodyTruncatedAction: TruncatedBodyAllowSilent,
				AdaptiveBan: &AdaptiveBanConfig{
					Enabled: false,
				},
			},
		},
		{
			ID:     "emby_media",
			NameZH: "Emby 媒体与大文件友好",
			NameEN: "Emby Media & Large Upload Friendly",
			DescZH: "宽松档位（阈值 8），4 KiB 请求体前缀静默检查，避免大文件上传与媒体流误报刷屏。",
			DescEN: "Relaxed profile (threshold 8) with 4 KiB silent body prefix inspection for Emby/media streaming and uploads.",
			Settings: PresetSettings{
				DefaultMode:         ModeDeny,
				Profile:             ProfileRelaxed,
				AnomalyThreshold:    8,
				BodyInspectMaxBytes: 4096,
				BodyTruncatedAction: TruncatedBodyAllowSilent,
				AdaptiveBan: &AdaptiveBanConfig{
					Enabled: false,
				},
				Exclusions: []Exclusion{
					{ID: "preset-emby-videos", RuleGroup: "xss", PathPrefix: "/Videos/"},
					{ID: "preset-emby-items", RuleGroup: "xss", PathPrefix: "/emby/Items"},
				},
			},
		},
		{
			ID:     "api_service",
			NameZH: "API 服务防护",
			NameEN: "API Service Protection",
			DescZH: "平衡档位，32 KiB JSON 请求体检查，开启异常分动态阶梯封禁保护 API 网关。",
			DescEN: "Balanced profile with 32 KiB body inspection and adaptive tiered bans for API services.",
			Settings: PresetSettings{
				DefaultMode:         ModeDeny,
				Profile:             ProfileBalanced,
				AnomalyThreshold:    5,
				BodyInspectMaxBytes: 32768,
				BodyTruncatedAction: TruncatedBodyObserveSkip,
				AdaptiveBan: &AdaptiveBanConfig{
					Enabled:            true,
					WindowSec:          60,
					ScoreThreshold:     25,
					ViolationThreshold: 5,
					BanDurationsSec:    []uint32{60, 300, 1800},
				},
			},
		},
		{
			ID:     "strict_admin",
			NameZH: "严格管理后台防护",
			NameEN: "Strict Admin Protection",
			DescZH: "严格档位（阈值 3），64 KiB 全窗口请求体检查，拒绝超窗请求体并开启严格动态封禁。",
			DescEN: "Strict profile (threshold 3) with 64 KiB body inspection, deny on truncated body, and strict adaptive bans.",
			Settings: PresetSettings{
				DefaultMode:         ModeDeny,
				Profile:             ProfileStrict,
				AnomalyThreshold:    3,
				BodyInspectMaxBytes: 65536,
				BodyTruncatedAction: TruncatedBodyDeny,
				AdaptiveBan: &AdaptiveBanConfig{
					Enabled:            true,
					WindowSec:          60,
					ScoreThreshold:     15,
					ViolationThreshold: 3,
					BanDurationsSec:    []uint32{300, 1800, 7200},
				},
			},
		},
		{
			ID:     "observe_audit",
			NameZH: "仅检测审计模式",
			NameEN: "Observe Audit Mode",
			DescZH: "仅观察不拦截，平衡档位 + 16 KiB 请求体窗口，适合新站点上线前排查误报。",
			DescEN: "Detect-only mode with balanced profile and 16 KiB body window for pre-rollout false-positive tuning.",
			Settings: PresetSettings{
				DefaultMode:         ModeObserve,
				Profile:             ProfileBalanced,
				AnomalyThreshold:    5,
				BodyInspectMaxBytes: 16384,
				BodyTruncatedAction: TruncatedBodyObserveSkip,
				AdaptiveBan: &AdaptiveBanConfig{
					Enabled: false,
				},
			},
		},
	}
}

func findPresetByID(id string) (PresetDefinition, bool) {
	trimmed := strings.TrimSpace(id)
	for _, p := range builtInPresets() {
		if p.ID == trimmed {
			return p, true
		}
	}
	return PresetDefinition{}, false
}

func applyPresetToConfig(base Configuration, preset PresetDefinition) Configuration {
	next := cloneConfiguration(base)
	s := preset.Settings
	if s.DefaultMode != "" {
		next.DefaultMode = s.DefaultMode
	}
	next.Profile = s.Profile
	next.AnomalyThreshold = s.AnomalyThreshold
	next.BodyInspectMaxBytes = s.BodyInspectMaxBytes
	next.BodyTruncatedAction = s.BodyTruncatedAction
	if s.AdaptiveBan != nil {
		ab := *s.AdaptiveBan
		if len(ab.BanDurationsSec) > 0 {
			ab.BanDurationsSec = append([]uint32(nil), ab.BanDurationsSec...)
		}
		next.AdaptiveBan = &ab
	}
	if len(s.Exclusions) > 0 {
		existingIDs := make(map[string]struct{}, len(next.Exclusions))
		for _, ex := range next.Exclusions {
			if ex.ID != "" {
				existingIDs[ex.ID] = struct{}{}
			}
		}
		for _, ex := range s.Exclusions {
			if _, exists := existingIDs[ex.ID]; !exists && len(next.Exclusions) < MaxExclusions {
				next.Exclusions = append(next.Exclusions, cloneExclusion(ex))
				existingIDs[ex.ID] = struct{}{}
			}
		}
	}
	return next
}

// ============================================================================
// Event Enrichment & Top Aggregations (R2, R10)
// ============================================================================

func enrichSecurityEvents(events []SecurityEvent, cfg Configuration) []SecurityEvent {
	if len(events) == 0 {
		return events
	}
	customSet := make(map[string]struct{}, len(cfg.CustomRules))
	for _, r := range cfg.CustomRules {
		customSet[r.ID] = struct{}{}
	}
	out := make([]SecurityEvent, len(events))
	for i, ev := range events {
		if ev.Category == "" && ev.RuleID != "" {
			if mr, ok := managedRuleByID[ev.RuleID]; ok {
				ev.Category = mr.Category
			} else if _, ok := customSet[ev.RuleID]; ok {
				ev.Category = "custom"
			}
		}
		out[i] = ev
	}
	return out
}

func computeEventAggregations(events []SecurityEvent, cfg Configuration) EventAggregations {
	ruleCounts := make(map[string]int)
	pathCounts := make(map[string]int)
	sourceCounts := make(map[string]int)
	catCounts := make(map[string]int)

	enriched := enrichSecurityEvents(events, cfg)
	for _, ev := range enriched {
		ruleKey := strings.TrimSpace(ev.RuleID)
		if ruleKey == "" {
			ruleKey = strings.TrimSpace(ev.Reason)
		}
		if ruleKey != "" {
			ruleCounts[ruleKey]++
		}
		if p := strings.TrimSpace(ev.Path); p != "" {
			pathCounts[p]++
		}
		srcKey := strings.TrimSpace(ev.SourceAddress)
		if srcKey == "" {
			srcKey = strings.TrimSpace(ev.Digest)
		}
		if srcKey != "" {
			sourceCounts[srcKey]++
		}
		catKey := strings.TrimSpace(ev.Category)
		if catKey == "" && ev.Reason != "" {
			catKey = ev.Reason
		}
		if catKey != "" {
			catCounts[catKey]++
		}
	}

	return EventAggregations{
		TopRules:      topBuckets(ruleCounts, 10),
		TopPaths:      topBuckets(pathCounts, 10),
		TopSources:    topBuckets(sourceCounts, 10),
		TopCategories: topBuckets(catCounts, 10),
	}
}

func topBuckets(counts map[string]int, limit int) []EventAggregationBucket {
	if len(counts) == 0 {
		return []EventAggregationBucket{}
	}
	items := make([]EventAggregationBucket, 0, len(counts))
	for k, c := range counts {
		items = append(items, EventAggregationBucket{Key: k, Count: c})
	}
	sort.Slice(items, func(i, j int) bool {
		if items[i].Count != items[j].Count {
			return items[i].Count > items[j].Count
		}
		return items[i].Key < items[j].Key
	})
	if len(items) > limit {
		items = items[:limit]
	}
	return items
}

// ============================================================================
// Existing v0.2.4 Bulk & Removal Helpers
// ============================================================================

func (controller *Controller) serveEntryModes(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodPost {
		writer.Header().Set("Allow", "POST")
		writeJSONAny(writer, http.StatusMethodNotAllowed, map[string]any{"error": "method not allowed"})
		return
	}
	if _, err := controller.uiIdentity(request); err != nil {
		writeJSONAny(writer, http.StatusForbidden, map[string]any{"error": deniedMessage})
		return
	}
	var body struct {
		AgentID string `json:"agent_id"`
		Mode    string `json:"mode"`
	}
	if err := decodeStrictJSON(request, 16<<10, &body); err != nil || !validConfigMode(body.Mode) || !validAgentID(body.AgentID) {
		writeJSONAny(writer, http.StatusBadRequest, map[string]any{"error": ErrInvalidConfig.Error()})
		return
	}
	entries, err := controller.listEntries(request.Context(), body.AgentID)
	if err == nil && controller.overlaysW == nil {
		err = ErrUnavailable
	}
	if err == nil {
		for _, entry := range entries {
			if !entry.Enabled || !entry.Attached || entry.OverlayInvalid || entry.RuleRef == "" {
				continue
			}
			if err = controller.writeEntryMode(request.Context(), body.AgentID, entry, body.Mode); err != nil {
				break
			}
		}
	}
	if err != nil {
		writeJSONAny(writer, wafStatus(err), map[string]any{"error": publicWAFError(err)})
		return
	}
	writeJSONAny(writer, http.StatusOK, map[string]any{"ready": true})
}

func (controller *Controller) removeCustomRule(ctx context.Context, id string) error {
	_, err := controller.mutateConfig(ctx, func(config *Configuration) error {
		found := false
		for i, rule := range config.CustomRules {
			if rule.ID == id {
				config.CustomRules = append(config.CustomRules[:i], config.CustomRules[i+1:]...)
				found = true
				break
			}
		}
		if !found {
			return ErrInvalidRule
		}
		// Removing a custom rule also removes its now-unused exclusions atomically.
		kept := config.Exclusions[:0]
		for _, rule := range config.Exclusions {
			if rule.RuleID != id {
				kept = append(kept, rule)
			}
		}
		config.Exclusions = kept
		return nil
	})
	return err
}

func (controller *Controller) removeExclusion(ctx context.Context, id, path string) error {
	_, err := controller.mutateConfig(ctx, func(config *Configuration) error {
		for i, rule := range config.Exclusions {
			if (rule.ID != "" && rule.ID == id && path == "") || (rule.RuleID == id && rule.PathPrefix == path) {
				config.Exclusions = append(config.Exclusions[:i], config.Exclusions[i+1:]...)
				return nil
			}
		}
		return ErrInvalidExclusion
	})
	return err
}

func (controller *Controller) removeExclusionByID(ctx context.Context, id string) error {
	_, err := controller.mutateConfig(ctx, func(config *Configuration) error {
		for i, rule := range config.Exclusions {
			if rule.ID == id {
				config.Exclusions = append(config.Exclusions[:i], config.Exclusions[i+1:]...)
				return nil
			}
		}
		return ErrInvalidExclusion
	})
	return err
}

func nextExclusionID(existing []Exclusion) string {
	used := make(map[string]struct{}, len(existing))
	for _, ex := range existing {
		if ex.ID != "" {
			used[ex.ID] = struct{}{}
		}
	}
	for n := len(existing) + 1; ; n++ {
		candidate := fmt.Sprintf("excl-%d", n)
		if _, dup := used[candidate]; !dup {
			return candidate
		}
	}
}

// ============================================================================
// Overview, Settings & Presets Endpoints
// ============================================================================

type overviewCounts struct {
	ManagedTotal      int `json:"managed_total"`
	ManagedEnabled    int `json:"managed_enabled"`
	ManagedActive     int `json:"managed_active"`
	ManagedOverridden int `json:"managed_overridden"`
	CustomTotal       int `json:"custom_total"`
	CustomEnabled     int `json:"custom_enabled"`
	ExclusionsTotal   int `json:"exclusions_total"`
	RateRulesTotal    int `json:"rate_rules_total"`
	RateRulesEnabled  int `json:"rate_rules_enabled"`
}

type overviewAccess struct {
	CanRead  bool `json:"can_read"`
	CanWrite bool `json:"can_write"`
}

type overviewResponse struct {
	Ready                     bool                     `json:"ready"`
	DefaultMode               string                   `json:"default_mode"`
	Profile                   string                   `json:"profile"`
	AnomalyThreshold          int                      `json:"anomaly_threshold"`
	EffectiveAnomalyThreshold int                      `json:"effective_anomaly_threshold"`
	BodyInspectMaxBytes       int                      `json:"body_inspect_max_bytes"`
	BodyTruncatedAction       string                   `json:"body_truncated_action"`
	RuleGroupOverrides        map[string]GroupOverride `json:"rule_group_overrides,omitempty"`
	AdaptiveBan               *AdaptiveBanConfig       `json:"adaptive_ban,omitempty"`
	BlockResponse             *BlockResponseConfig     `json:"block_response,omitempty"`
	Counts                    overviewCounts           `json:"counts"`
	Coverage                  map[string]int           `json:"coverage,omitempty"`
	EventsAvailable           bool                     `json:"events_available"`
	EventSummary              map[string]int           `json:"event_summary,omitempty"`
	RecentEvents              []SecurityEvent          `json:"recent_events,omitempty"`
	EventAggregations         EventAggregations        `json:"event_aggregations"`
	Aggregations              EventAggregations        `json:"aggregations"`
	TopRules                  []EventAggregationBucket `json:"top_rules"`
	TopPaths                  []EventAggregationBucket `json:"top_paths"`
	TopSources                []EventAggregationBucket `json:"top_sources"`
	TopCategories             []EventAggregationBucket `json:"top_categories"`
	WindowNote                string                   `json:"window_note"`
	BansAvailable             bool                     `json:"bans_available"`
	ActiveBansCount           int                      `json:"active_bans_count"`
	BansError                 string                   `json:"bans_error,omitempty"`
	Presets                   []PresetDefinition       `json:"presets"`
	Access                    overviewAccess           `json:"access"`
	Error                     string                   `json:"error,omitempty"`
	Notice                    string                   `json:"notice,omitempty"`
}

func (controller *Controller) serveOverview(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodGet && request.Method != http.MethodHead {
		writer.Header().Set("Allow", "GET, HEAD")
		writeJSONAny(writer, http.StatusMethodNotAllowed, map[string]any{"error": "method not allowed"})
		return
	}
	if _, err := controller.uiIdentity(request); err != nil {
		writeJSONAny(writer, http.StatusForbidden, map[string]any{"error": deniedMessage})
		return
	}
	cfg := controller.currentConfig()
	managedEnabled := 0
	managedOverridden := 0
	for _, r := range cachedManagedRules {
		if managedRuleEffectiveMode(cfg, r, nil) != overrideOff {
			managedEnabled++
		}
		if hasManagedRuleOverride(cfg, r) {
			managedOverridden++
		}
	}
	customEnabled := 0
	for _, r := range cfg.CustomRules {
		if r.IsEnabled() {
			customEnabled++
		}
	}
	rateEnabled := 0
	for _, rr := range cfg.RateRules {
		if rr.IsEnabled() {
			rateEnabled++
		}
	}

	emptyAggs := EventAggregations{
		TopRules:      []EventAggregationBucket{},
		TopPaths:      []EventAggregationBucket{},
		TopSources:    []EventAggregationBucket{},
		TopCategories: []EventAggregationBucket{},
	}
	resp := overviewResponse{
		Ready:                     true,
		DefaultMode:               cfg.EffectiveDefaultMode(),
		Profile:                   cfg.EffectiveProfile(),
		AnomalyThreshold:          cfg.AnomalyThreshold,
		EffectiveAnomalyThreshold: cfg.EffectiveAnomalyThreshold(),
		BodyInspectMaxBytes:       cfg.EffectiveBodyInspectMaxBytes(),
		BodyTruncatedAction:       cfg.EffectiveBodyTruncatedAction(),
		RuleGroupOverrides:        cfg.RuleGroupOverrides,
		AdaptiveBan:               cfg.AdaptiveBan,
		BlockResponse:             cfg.BlockResponse,
		Counts: overviewCounts{
			ManagedTotal:      len(cachedManagedRules),
			ManagedEnabled:    managedEnabled,
			ManagedActive:     managedEnabled,
			ManagedOverridden: managedOverridden,
			CustomTotal:       len(cfg.CustomRules),
			CustomEnabled:     customEnabled,
			ExclusionsTotal:   len(cfg.Exclusions),
			RateRulesTotal:    len(cfg.RateRules),
			RateRulesEnabled:  rateEnabled,
		},
		EventAggregations: emptyAggs,
		Aggregations:      emptyAggs,
		TopRules:          []EventAggregationBucket{},
		TopPaths:          []EventAggregationBucket{},
		TopSources:        []EventAggregationBucket{},
		TopCategories:     []EventAggregationBucket{},
		WindowNote:        windowStatsNotice,
		Presets:           builtInPresets(),
		Access:            overviewAccess{CanRead: true, CanWrite: true},
	}

	agentID := strings.TrimSpace(request.URL.Query().Get("agent_id"))
	if agentID != "" {
		if !validAgentID(agentID) {
			writeJSONAny(writer, http.StatusBadRequest, map[string]any{"error": ErrAgentRequired.Error()})
			return
		}
		state := controller.stateResponseWithOptions(request.Context(), agentID, "", wafStateOptions{
			includeEntries: true,
			includeEvents:  true,
			includeManaged: false,
		})
		resp.Coverage = state.Coverage
		resp.EventsAvailable = state.EventsAvailable
		resp.EventSummary = state.EventSummary
		resp.RecentEvents = state.RecentEvents
		if state.EventAggregations != nil {
			resp.EventAggregations = *state.EventAggregations
			resp.Aggregations = *state.EventAggregations
			resp.TopRules = state.EventAggregations.TopRules
			resp.TopPaths = state.EventAggregations.TopPaths
			resp.TopSources = state.EventAggregations.TopSources
			resp.TopCategories = state.EventAggregations.TopCategories
		}
		if state.Notice != "" {
			resp.Notice = state.Notice
		}
		if !state.Ready && state.Error != "" {
			resp.Error = state.Error
		}
		if controller.policyState != nil {
			bans, err := controller.policyState.ListBans(request.Context(), agentID, pluginsdk.PolicyStateManageMaxListLimit)
			if err == nil {
				resp.BansAvailable = true
				resp.ActiveBansCount = len(bans.Bans)
			} else {
				resp.BansError = publicWAFError(err)
			}
		}
	}
	writeJSONAny(writer, http.StatusOK, resp)
}

func hasManagedRuleOverride(cfg Configuration, r ManagedRule) bool {
	if ro, ok := cfg.RuleOverrides[r.ID]; ok {
		if ro.EffectiveMode() != overrideInherit || ro.Score > 0 {
			return true
		}
	}
	if goItem, ok := cfg.RuleGroupOverrides[r.Category]; ok {
		if goItem.EffectiveMode() != overrideInherit {
			return true
		}
	}
	return false
}

type settingsUpdateRequest struct {
	DefaultMode         *string                  `json:"default_mode"`
	Profile             *string                  `json:"profile"`
	AnomalyThreshold    *int                     `json:"anomaly_threshold"`
	BodyInspectMaxBytes *int                     `json:"body_inspect_max_bytes"`
	BodyTruncatedAction *string                  `json:"body_truncated_action"`
	AdaptiveBan         *AdaptiveBanConfig       `json:"adaptive_ban"`
	BlockResponse       *BlockResponseConfig     `json:"block_response"`
	RuleGroupOverrides  map[string]GroupOverride `json:"rule_group_overrides"`
	RuleOverrides       map[string]RuleOverride  `json:"rule_overrides"`
}

func (controller *Controller) serveSettings(writer http.ResponseWriter, request *http.Request) {
	if _, err := controller.uiIdentity(request); err != nil {
		writeJSONAny(writer, http.StatusForbidden, map[string]any{"error": deniedMessage})
		return
	}
	switch request.Method {
	case http.MethodGet:
		cfg := controller.currentConfig()
		writeJSONAny(writer, http.StatusOK, map[string]any{
			"ready":                       true,
			"default_mode":                cfg.EffectiveDefaultMode(),
			"profile":                     cfg.EffectiveProfile(),
			"anomaly_threshold":           cfg.AnomalyThreshold,
			"effective_anomaly_threshold": cfg.EffectiveAnomalyThreshold(),
			"body_inspect_max_bytes":      cfg.EffectiveBodyInspectMaxBytes(),
			"body_truncated_action":       cfg.EffectiveBodyTruncatedAction(),
			"adaptive_ban":                cfg.AdaptiveBan,
			"block_response":              cfg.BlockResponse,
			"rule_group_overrides":        cfg.RuleGroupOverrides,
			"rule_overrides":              cfg.RuleOverrides,
		})
	case http.MethodPut, http.MethodPost:
		var req settingsUpdateRequest
		if err := decodeStrictJSON(request, 1<<20, &req); err != nil {
			writeJSONAny(writer, http.StatusBadRequest, map[string]any{"error": fmt.Sprintf("%s: %v", ErrInvalidConfig.Error(), err)})
			return
		}
		saved, err := controller.mutateConfig(request.Context(), func(cfg *Configuration) error {
			if req.DefaultMode != nil {
				cfg.DefaultMode = strings.TrimSpace(*req.DefaultMode)
			}
			if req.Profile != nil {
				cfg.Profile = strings.TrimSpace(*req.Profile)
			}
			if req.AnomalyThreshold != nil {
				cfg.AnomalyThreshold = *req.AnomalyThreshold
			}
			if req.BodyInspectMaxBytes != nil {
				cfg.BodyInspectMaxBytes = *req.BodyInspectMaxBytes
			}
			if req.BodyTruncatedAction != nil {
				cfg.BodyTruncatedAction = strings.TrimSpace(*req.BodyTruncatedAction)
			}
			if req.AdaptiveBan != nil {
				ab := *req.AdaptiveBan
				cfg.AdaptiveBan = &ab
			}
			if req.BlockResponse != nil {
				if req.BlockResponse.StatusCode == 0 && req.BlockResponse.Message == "" {
					cfg.BlockResponse = nil
				} else {
					br := *req.BlockResponse
					cfg.BlockResponse = &br
				}
			}
			if req.RuleGroupOverrides != nil {
				cfg.RuleGroupOverrides = req.RuleGroupOverrides
			}
			if req.RuleOverrides != nil {
				cfg.RuleOverrides = req.RuleOverrides
			}
			return nil
		})
		if err != nil {
			writeJSONAny(writer, wafStatus(err), map[string]any{"error": publicWAFError(err)})
			return
		}
		writeJSONAny(writer, http.StatusOK, map[string]any{
			"ready":                       true,
			"default_mode":                saved.EffectiveDefaultMode(),
			"profile":                     saved.EffectiveProfile(),
			"anomaly_threshold":           saved.AnomalyThreshold,
			"effective_anomaly_threshold": saved.EffectiveAnomalyThreshold(),
			"body_inspect_max_bytes":      saved.EffectiveBodyInspectMaxBytes(),
			"body_truncated_action":       saved.EffectiveBodyTruncatedAction(),
			"adaptive_ban":                saved.AdaptiveBan,
			"block_response":              saved.BlockResponse,
		})
	default:
		writer.Header().Set("Allow", "GET, PUT, POST")
		writeJSONAny(writer, http.StatusMethodNotAllowed, map[string]any{"error": "method not allowed"})
	}
}

func (controller *Controller) servePresets(writer http.ResponseWriter, request *http.Request) {
	if _, err := controller.uiIdentity(request); err != nil {
		writeJSONAny(writer, http.StatusForbidden, map[string]any{"error": deniedMessage})
		return
	}
	if request.Method != http.MethodGet {
		writer.Header().Set("Allow", "GET")
		writeJSONAny(writer, http.StatusMethodNotAllowed, map[string]any{"error": "method not allowed"})
		return
	}
	writeJSONAny(writer, http.StatusOK, map[string]any{
		"ready":   true,
		"presets": builtInPresets(),
	})
}

func (controller *Controller) servePresetApply(writer http.ResponseWriter, request *http.Request) {
	if _, err := controller.uiIdentity(request); err != nil {
		writeJSONAny(writer, http.StatusForbidden, map[string]any{"error": deniedMessage})
		return
	}
	if request.Method != http.MethodPost {
		writer.Header().Set("Allow", "POST")
		writeJSONAny(writer, http.StatusMethodNotAllowed, map[string]any{"error": "method not allowed"})
		return
	}
	var req struct {
		PresetID string `json:"preset_id"`
		Preset   string `json:"preset"`
		DryRun   bool   `json:"dry_run"`
	}
	if err := decodeStrictJSON(request, 64<<10, &req); err != nil {
		writeJSONAny(writer, http.StatusBadRequest, map[string]any{"error": ErrInvalidConfig.Error()})
		return
	}
	id := strings.TrimSpace(req.PresetID)
	if id == "" {
		id = strings.TrimSpace(req.Preset)
	}
	preset, ok := findPresetByID(id)
	if !ok {
		writeJSONAny(writer, http.StatusBadRequest, map[string]any{"error": ErrPresetNotFound.Error()})
		return
	}
	if req.DryRun {
		current := controller.currentConfig()
		next := applyPresetToConfig(current, preset)
		if err := next.Validate(); err != nil {
			writeJSONAny(writer, http.StatusBadRequest, map[string]any{"error": publicWAFError(err)})
			return
		}
		writeJSONAny(writer, http.StatusOK, map[string]any{
			"ready":   true,
			"dry_run": true,
			"preset":  preset,
			"preview": map[string]any{
				"default_mode":           next.EffectiveDefaultMode(),
				"profile":                next.EffectiveProfile(),
				"anomaly_threshold":      next.EffectiveAnomalyThreshold(),
				"body_inspect_max_bytes": next.EffectiveBodyInspectMaxBytes(),
				"body_truncated_action":  next.EffectiveBodyTruncatedAction(),
				"adaptive_ban":           next.AdaptiveBan,
				"exclusions_added":       len(next.Exclusions) - len(current.Exclusions),
			},
		})
		return
	}
	saved, err := controller.mutateConfig(request.Context(), func(cfg *Configuration) error {
		*cfg = applyPresetToConfig(*cfg, preset)
		return nil
	})
	if err != nil {
		writeJSONAny(writer, wafStatus(err), map[string]any{"error": publicWAFError(err)})
		return
	}
	writeJSONAny(writer, http.StatusOK, map[string]any{
		"ready":                  true,
		"preset":                 preset,
		"default_mode":           saved.EffectiveDefaultMode(),
		"profile":                saved.EffectiveProfile(),
		"anomaly_threshold":      saved.EffectiveAnomalyThreshold(),
		"body_inspect_max_bytes": saved.EffectiveBodyInspectMaxBytes(),
		"body_truncated_action":  saved.EffectiveBodyTruncatedAction(),
		"adaptive_ban":           saved.AdaptiveBan,
		"exclusions_total":       len(saved.Exclusions),
	})
}

// ============================================================================
// Managed Rules Catalog & Overrides
// ============================================================================

func (controller *Controller) serveManagedRules(writer http.ResponseWriter, request *http.Request) {
	if _, err := controller.uiIdentity(request); err != nil {
		writeJSONAny(writer, http.StatusForbidden, map[string]any{"error": deniedMessage})
		return
	}
	if request.Method != http.MethodGet {
		writer.Header().Set("Allow", "GET")
		writeJSONAny(writer, http.StatusMethodNotAllowed, map[string]any{"error": "method not allowed"})
		return
	}
	cfg := controller.currentConfig()
	query := request.URL.Query()
	q := strings.ToLower(strings.TrimSpace(query.Get("q")))
	catFilter := strings.TrimSpace(query.Get("category"))
	if catFilter == "" {
		catFilter = strings.TrimSpace(query.Get("group"))
	}
	if catFilter != "" {
		norm, ok := normalizeCategory(catFilter)
		if !ok {
			writeJSONAny(writer, http.StatusBadRequest, map[string]any{"error": ErrInvalidConfig.Error()})
			return
		}
		catFilter = norm
	}
	profileFilter := strings.TrimSpace(query.Get("profile"))
	if profileFilter != "" && !validProfile(profileFilter) {
		writeJSONAny(writer, http.StatusBadRequest, map[string]any{"error": ErrInvalidConfig.Error()})
		return
	}
	targetFilter := strings.ToLower(strings.TrimSpace(query.Get("target")))
	enabledFilter := strings.ToLower(strings.TrimSpace(query.Get("enabled")))
	overrideFilter := strings.ToLower(strings.TrimSpace(query.Get("overridden")))
	if overrideFilter == "" {
		overrideFilter = strings.ToLower(strings.TrimSpace(query.Get("override")))
	}

	page, pageSize, err := parsePageParams(query, 50, 200)
	if err != nil {
		writeJSONAny(writer, http.StatusBadRequest, map[string]any{"error": "分页参数无效。"})
		return
	}

	catIdx := make(map[string]int, len(canonicalCategoriesList))
	categories := make([]ManagedCategorySummary, len(canonicalCategoriesList))
	for i, cat := range canonicalCategoriesList {
		catIdx[cat] = i
		grpOv := ""
		if goItem, ok := cfg.RuleGroupOverrides[cat]; ok {
			if m := goItem.EffectiveMode(); m != overrideInherit {
				grpOv = m
			}
		}
		categories[i] = ManagedCategorySummary{
			ID:            cat,
			GroupOverride: grpOv,
		}
	}

	items := make([]ManagedRuleView, 0, len(cachedManagedRules))
	for _, r := range cachedManagedRules {
		effMode := managedRuleEffectiveMode(cfg, r, nil)
		effScore := managedRuleEffectiveScore(cfg, r, nil)
		effEnabled := effMode != overrideOff
		var ovMode string
		var ovScore int
		if ro, ok := cfg.RuleOverrides[r.ID]; ok {
			if m := ro.EffectiveMode(); m != overrideInherit {
				ovMode = m
			}
			ovScore = ro.Score
		}
		var grpOv string
		if goItem, ok := cfg.RuleGroupOverrides[r.Category]; ok {
			if m := goItem.EffectiveMode(); m != overrideInherit {
				grpOv = m
			}
		}
		hasOv := ovMode != "" || ovScore > 0 || grpOv != ""
		if idx, ok := catIdx[r.Category]; ok {
			categories[idx].Total++
			if effEnabled {
				categories[idx].Enabled++
			}
			if hasOv {
				categories[idx].Overridden++
			}
		}

		if catFilter != "" && r.Category != catFilter {
			continue
		}
		if profileFilter != "" && r.MinProfile != profileFilter {
			continue
		}
		if targetFilter != "" {
			matchedT := false
			for _, t := range r.Targets {
				if t == targetFilter {
					matchedT = true
					break
				}
			}
			if !matchedT {
				continue
			}
		}
		if enabledFilter == "true" && !effEnabled {
			continue
		}
		if enabledFilter == "false" && effEnabled {
			continue
		}
		if overrideFilter != "" {
			switch overrideFilter {
			case "true":
				if !hasOv {
					continue
				}
			case "false":
				if hasOv {
					continue
				}
			default:
				if ovMode != overrideFilter && grpOv != overrideFilter {
					continue
				}
			}
		}
		if q != "" {
			hay := strings.ToLower(strings.Join([]string{r.ID, r.Category, r.Pattern, r.NameZH, r.NameEN, r.DescZH, r.DescEN}, " "))
			if !strings.Contains(hay, q) {
				continue
			}
		}
		displayMode := effMode
		if displayMode == overrideInherit {
			displayMode = cfg.EffectiveDefaultMode()
		}
		items = append(items, ManagedRuleView{
			ManagedRule:      r,
			EffectiveMode:    displayMode,
			EffectiveScore:   effScore,
			EffectiveEnabled: effEnabled,
			OverrideMode:     ovMode,
			OverrideScore:    ovScore,
			GroupOverride:    grpOv,
		})
	}

	total := len(items)
	start, end, clampedPage := slicePageBounds(total, page, pageSize)
	writeJSONAny(writer, http.StatusOK, map[string]any{
		"ready":           true,
		"items":           items[start:end],
		"total":           total,
		"page":            clampedPage,
		"page_size":       pageSize,
		"categories":      categories,
		"group_overrides": cfg.RuleGroupOverrides,
		"profile":         cfg.EffectiveProfile(),
	})
}

func (controller *Controller) serveManagedRuleGroupOverride(writer http.ResponseWriter, request *http.Request, group string) {
	if _, err := controller.uiIdentity(request); err != nil {
		writeJSONAny(writer, http.StatusForbidden, map[string]any{"error": deniedMessage})
		return
	}
	if request.Method != http.MethodPut {
		writer.Header().Set("Allow", "PUT")
		writeJSONAny(writer, http.StatusMethodNotAllowed, map[string]any{"error": "method not allowed"})
		return
	}
	normGroup, ok := normalizeCategory(group)
	if !ok {
		writeJSONAny(writer, http.StatusBadRequest, map[string]any{"error": ErrInvalidConfig.Error()})
		return
	}
	var req struct {
		Mode    *string `json:"mode"`
		Enabled *bool   `json:"enabled"`
	}
	if err := decodeStrictJSON(request, 16<<10, &req); err != nil {
		writeJSONAny(writer, http.StatusBadRequest, map[string]any{"error": ErrInvalidConfig.Error()})
		return
	}
	mode := overrideInherit
	if req.Mode != nil {
		m, ok := normalizeOverrideMode(*req.Mode)
		if !ok {
			writeJSONAny(writer, http.StatusBadRequest, map[string]any{"error": ErrInvalidConfig.Error()})
			return
		}
		mode = m
	}
	if req.Enabled != nil {
		if !*req.Enabled {
			mode = overrideOff
		} else if req.Mode == nil {
			mode = overrideDeny
		}
	}
	saved, err := controller.mutateConfig(request.Context(), func(cfg *Configuration) error {
		if cfg.RuleGroupOverrides == nil {
			cfg.RuleGroupOverrides = map[string]GroupOverride{}
		}
		if mode == overrideInherit {
			delete(cfg.RuleGroupOverrides, normGroup)
		} else {
			cfg.RuleGroupOverrides[normGroup] = GroupOverride{Mode: mode}
		}
		return nil
	})
	if err != nil {
		writeJSONAny(writer, wafStatus(err), map[string]any{"error": publicWAFError(err)})
		return
	}
	writeJSONAny(writer, http.StatusOK, map[string]any{
		"ready":           true,
		"group":           normGroup,
		"mode":            mode,
		"group_overrides": saved.RuleGroupOverrides,
	})
}

func (controller *Controller) serveManagedRuleOverride(writer http.ResponseWriter, request *http.Request, ruleID string) {
	if _, err := controller.uiIdentity(request); err != nil {
		writeJSONAny(writer, http.StatusForbidden, map[string]any{"error": deniedMessage})
		return
	}
	if request.Method != http.MethodPut {
		writer.Header().Set("Allow", "PUT")
		writeJSONAny(writer, http.StatusMethodNotAllowed, map[string]any{"error": "method not allowed"})
		return
	}
	if _, ok := managedRuleIDs[ruleID]; !ok {
		writeJSONAny(writer, http.StatusNotFound, map[string]any{"error": ErrInvalidRule.Error()})
		return
	}
	var req struct {
		Mode    *string `json:"mode"`
		Enabled *bool   `json:"enabled"`
		Score   *int    `json:"score"`
	}
	if err := decodeStrictJSON(request, 16<<10, &req); err != nil {
		writeJSONAny(writer, http.StatusBadRequest, map[string]any{"error": ErrInvalidConfig.Error()})
		return
	}
	var explicitMode *string
	if req.Mode != nil {
		m, ok := normalizeOverrideMode(*req.Mode)
		if !ok {
			writeJSONAny(writer, http.StatusBadRequest, map[string]any{"error": ErrInvalidConfig.Error()})
			return
		}
		explicitMode = &m
	}
	if req.Score != nil && (*req.Score < 0 || *req.Score > 10) {
		writeJSONAny(writer, http.StatusBadRequest, map[string]any{"error": ErrInvalidConfig.Error()})
		return
	}
	saved, err := controller.mutateConfig(request.Context(), func(cfg *Configuration) error {
		cur := cfg.RuleOverrides[ruleID]
		mode := cur.EffectiveMode()
		score := cur.Score
		if explicitMode != nil {
			mode = *explicitMode
		}
		if req.Enabled != nil {
			if !*req.Enabled {
				mode = overrideOff
			} else if explicitMode == nil {
				mode = overrideDeny
			}
		}
		if req.Score != nil {
			score = *req.Score
		}
		if cfg.RuleOverrides == nil {
			cfg.RuleOverrides = map[string]RuleOverride{}
		}
		if mode == overrideInherit && score == 0 {
			delete(cfg.RuleOverrides, ruleID)
		} else {
			cfg.RuleOverrides[ruleID] = RuleOverride{Mode: mode, Score: score}
		}
		return nil
	})
	if err != nil {
		writeJSONAny(writer, wafStatus(err), map[string]any{"error": publicWAFError(err)})
		return
	}
	writeJSONAny(writer, http.StatusOK, map[string]any{
		"ready":    true,
		"rule_id":  ruleID,
		"override": saved.RuleOverrides[ruleID],
	})
}

// ============================================================================
// Custom Rules CRUD, Pagination, Bulk, Import & Export (Thousand-Rule Scale)
// ============================================================================

type importValidationError struct {
	Index int    `json:"index"`
	ID    string `json:"id,omitempty"`
	Error string `json:"error"`
}

func (controller *Controller) serveRulesCollection(writer http.ResponseWriter, request *http.Request) {
	if _, err := controller.uiIdentity(request); err != nil {
		writeJSONAny(writer, http.StatusForbidden, map[string]any{"error": deniedMessage})
		return
	}
	switch request.Method {
	case http.MethodGet:
		cfg := controller.currentConfig()
		query := request.URL.Query()
		q := strings.ToLower(strings.TrimSpace(query.Get("q")))
		actionFilter := strings.ToLower(strings.TrimSpace(query.Get("action")))
		enabledFilter := strings.ToLower(strings.TrimSpace(query.Get("enabled")))
		targetFilter := strings.ToLower(strings.TrimSpace(query.Get("target")))
		page, pageSize, err := parsePageParams(query, 20, 200)
		if err != nil {
			writeJSONAny(writer, http.StatusBadRequest, map[string]any{"error": "分页参数无效。"})
			return
		}
		filtered := make([]CustomRule, 0, len(cfg.CustomRules))
		for _, r := range cfg.CustomRules {
			if actionFilter != "" && r.EffectiveAction() != actionFilter {
				continue
			}
			if enabledFilter == "true" && !r.IsEnabled() {
				continue
			}
			if enabledFilter == "false" && r.IsEnabled() {
				continue
			}
			if targetFilter != "" {
				matchedT := false
				for _, c := range r.EffectiveConditions() {
					if normalizeCondField(c.Field) == targetFilter {
						matchedT = true
						break
					}
				}
				if !matchedT {
					continue
				}
			}
			if q != "" {
				var parts []string
				parts = append(parts, r.ID, r.Name, r.Description, r.EffectiveAction())
				for _, c := range r.Conditions {
					parts = append(parts, c.Field, c.Operator, c.HeaderName, c.Value)
				}
				if !strings.Contains(strings.ToLower(strings.Join(parts, " ")), q) {
					continue
				}
			}
			filtered = append(filtered, r)
		}
		total := len(filtered)
		start, end, clampedPage := slicePageBounds(total, page, pageSize)
		writeJSONAny(writer, http.StatusOK, map[string]any{
			"ready":     true,
			"items":     filtered[start:end],
			"total":     total,
			"page":      clampedPage,
			"page_size": pageSize,
			"quota":     map[string]int{"used": len(cfg.CustomRules), "limit": MaxRules},
		})
	case http.MethodPost:
		var rule CustomRule
		if err := decodeStrictJSON(request, 1<<20, &rule); err != nil {
			writeJSONAny(writer, http.StatusBadRequest, map[string]any{"error": publicWAFError(err)})
			return
		}
		if err := controller.addCustomRule(request.Context(), rule); err != nil {
			writeJSONAny(writer, wafStatus(err), map[string]any{"error": publicWAFError(err)})
			return
		}
		writeJSONAny(writer, http.StatusCreated, map[string]any{
			"ready": true,
			"item":  rule.canonicalize(),
			"total": len(controller.currentConfig().CustomRules),
		})
	default:
		writer.Header().Set("Allow", "GET, POST")
		writeJSONAny(writer, http.StatusMethodNotAllowed, map[string]any{"error": "method not allowed"})
	}
}

func (controller *Controller) serveRuleItem(writer http.ResponseWriter, request *http.Request, ruleID string) {
	if _, err := controller.uiIdentity(request); err != nil {
		writeJSONAny(writer, http.StatusForbidden, map[string]any{"error": deniedMessage})
		return
	}
	switch request.Method {
	case http.MethodPut:
		var updated CustomRule
		if err := decodeStrictJSON(request, 1<<20, &updated); err != nil {
			writeJSONAny(writer, http.StatusBadRequest, map[string]any{"error": publicWAFError(err)})
			return
		}
		if updated.ID == "" {
			updated.ID = ruleID
		}
		if updated.ID != ruleID {
			writeJSONAny(writer, http.StatusBadRequest, map[string]any{"error": ErrInvalidRule.Error()})
			return
		}
		if err := updated.Validate(); err != nil {
			writeJSONAny(writer, http.StatusBadRequest, map[string]any{"error": publicWAFError(err)})
			return
		}
		found := false
		_, err := controller.mutateConfig(request.Context(), func(cfg *Configuration) error {
			for i, existing := range cfg.CustomRules {
				if existing.ID == ruleID {
					cfg.CustomRules[i] = updated.canonicalize()
					found = true
					return nil
				}
			}
			return ErrInvalidRule
		})
		if err != nil {
			status := wafStatus(err)
			if !found && errors.Is(err, ErrInvalidRule) {
				status = http.StatusNotFound
			}
			writeJSONAny(writer, status, map[string]any{"error": publicWAFError(err)})
			return
		}
		writeJSONAny(writer, http.StatusOK, map[string]any{
			"ready": true,
			"item":  updated.canonicalize(),
		})
	case http.MethodDelete:
		if err := controller.removeCustomRule(request.Context(), ruleID); err != nil {
			status := wafStatus(err)
			if errors.Is(err, ErrInvalidRule) {
				status = http.StatusNotFound
			}
			writeJSONAny(writer, status, map[string]any{"error": publicWAFError(err)})
			return
		}
		writeJSONAny(writer, http.StatusOK, map[string]any{"ready": true, "deleted": ruleID})
	default:
		writer.Header().Set("Allow", "PUT, DELETE")
		writeJSONAny(writer, http.StatusMethodNotAllowed, map[string]any{"error": "method not allowed"})
	}
}

func (controller *Controller) serveRulesBulk(writer http.ResponseWriter, request *http.Request) {
	if _, err := controller.uiIdentity(request); err != nil {
		writeJSONAny(writer, http.StatusForbidden, map[string]any{"error": deniedMessage})
		return
	}
	if request.Method != http.MethodPost {
		writer.Header().Set("Allow", "POST")
		writeJSONAny(writer, http.StatusMethodNotAllowed, map[string]any{"error": "method not allowed"})
		return
	}
	var req struct {
		IDs        []string `json:"ids"`
		Action     string   `json:"action"`
		RuleAction string   `json:"rule_action"`
	}
	if err := decodeStrictJSON(request, 256<<10, &req); err != nil {
		writeJSONAny(writer, http.StatusBadRequest, map[string]any{"error": ErrInvalidConfig.Error()})
		return
	}
	if len(req.IDs) == 0 {
		writeJSONAny(writer, http.StatusBadRequest, map[string]any{"error": ErrInvalidRule.Error()})
		return
	}
	idSet := make(map[string]struct{}, len(req.IDs))
	for _, id := range req.IDs {
		idSet[id] = struct{}{}
	}
	if req.Action == "set_action" {
		switch strings.ToLower(strings.TrimSpace(req.RuleAction)) {
		case "deny", "observe", "allow_skip", "score":
		default:
			writeJSONAny(writer, http.StatusBadRequest, map[string]any{"error": ErrInvalidRule.Error()})
			return
		}
	} else if req.Action != "enable" && req.Action != "disable" && req.Action != "delete" {
		writeJSONAny(writer, http.StatusBadRequest, map[string]any{"error": ErrInvalidConfig.Error()})
		return
	}
	affected := 0
	saved, err := controller.mutateConfig(request.Context(), func(cfg *Configuration) error {
		affected = 0
		switch req.Action {
		case "enable", "disable":
			flag := req.Action == "enable"
			for i := range cfg.CustomRules {
				if _, ok := idSet[cfg.CustomRules[i].ID]; ok {
					v := flag
					cfg.CustomRules[i].Enabled = &v
					affected++
				}
			}
		case "set_action":
			for i := range cfg.CustomRules {
				if _, ok := idSet[cfg.CustomRules[i].ID]; ok {
					cfg.CustomRules[i].Action = req.RuleAction
					affected++
				}
			}
		case "delete":
			kept := make([]CustomRule, 0, len(cfg.CustomRules))
			for _, r := range cfg.CustomRules {
				if _, ok := idSet[r.ID]; ok {
					affected++
					continue
				}
				kept = append(kept, r)
			}
			cfg.CustomRules = kept
			keptExcl := make([]Exclusion, 0, len(cfg.Exclusions))
			for _, ex := range cfg.Exclusions {
				if ex.RuleID != "" {
					if _, deleted := idSet[ex.RuleID]; deleted {
						continue
					}
				}
				keptExcl = append(keptExcl, ex)
			}
			cfg.Exclusions = keptExcl
		}
		return nil
	})
	if err != nil {
		writeJSONAny(writer, wafStatus(err), map[string]any{"error": publicWAFError(err)})
		return
	}
	writeJSONAny(writer, http.StatusOK, map[string]any{
		"ready":    true,
		"affected": affected,
		"total":    len(saved.CustomRules),
	})
}

func (controller *Controller) serveRulesImport(writer http.ResponseWriter, request *http.Request) {
	if _, err := controller.uiIdentity(request); err != nil {
		writeJSONAny(writer, http.StatusForbidden, map[string]any{"error": deniedMessage})
		return
	}
	if request.Method != http.MethodPost {
		writer.Header().Set("Allow", "POST")
		writeJSONAny(writer, http.StatusMethodNotAllowed, map[string]any{"error": "method not allowed"})
		return
	}
	var req struct {
		Mode   string            `json:"mode"`
		DryRun bool              `json:"dry_run"`
		Rules  []json.RawMessage `json:"rules"`
		Items  []json.RawMessage `json:"items"`
	}
	if err := decodeStrictJSON(request, 2<<20, &req); err != nil {
		writeJSONAny(writer, http.StatusBadRequest, map[string]any{"error": ErrInvalidConfig.Error()})
		return
	}
	rawList := req.Rules
	if len(rawList) == 0 {
		rawList = req.Items
	}
	mode := strings.ToLower(strings.TrimSpace(req.Mode))
	if mode == "" {
		mode = "merge"
	}
	switch mode {
	case "merge", "replace", "append", "skip":
	default:
		writeJSONAny(writer, http.StatusBadRequest, map[string]any{"error": ErrInvalidConfig.Error()})
		return
	}

	var itemErrs []importValidationError
	parsed := make([]CustomRule, 0, len(rawList))
	seenInBatch := make(map[string]int, len(rawList))
	for i, raw := range rawList {
		var r CustomRule
		if err := json.Unmarshal(raw, &r); err != nil {
			itemErrs = append(itemErrs, importValidationError{Index: i, Error: err.Error()})
			continue
		}
		if err := r.Validate(); err != nil {
			itemErrs = append(itemErrs, importValidationError{Index: i, ID: r.ID, Error: err.Error()})
			continue
		}
		if prev, dup := seenInBatch[r.ID]; dup {
			itemErrs = append(itemErrs, importValidationError{Index: i, ID: r.ID, Error: fmt.Sprintf("duplicate rule id in import batch (first at index %d)", prev)})
			continue
		}
		seenInBatch[r.ID] = i
		parsed = append(parsed, r.canonicalize())
	}
	if len(itemErrs) > 0 {
		writeJSONAny(writer, http.StatusBadRequest, map[string]any{
			"ready":  false,
			"error":  ErrInvalidRule.Error(),
			"errors": itemErrs,
		})
		return
	}

	applyImport := func(next *Configuration) (int, int, int, []importValidationError) {
		var dupErrs []importValidationError
		added, updated, skipped := 0, 0, 0
		switch mode {
		case "replace":
			next.CustomRules = parsed
			added = len(parsed)
			newIDs := make(map[string]struct{}, len(parsed))
			for _, r := range parsed {
				newIDs[r.ID] = struct{}{}
			}
			keptExcl := make([]Exclusion, 0, len(next.Exclusions))
			for _, ex := range next.Exclusions {
				if ex.RuleID == "" || ex.RuleID == "*" || knownRule(newIDs, ex.RuleID) {
					keptExcl = append(keptExcl, ex)
				}
			}
			next.Exclusions = keptExcl
		case "merge", "append", "skip":
			idxByID := make(map[string]int, len(next.CustomRules))
			for i, r := range next.CustomRules {
				idxByID[r.ID] = i
			}
			for i, r := range parsed {
				if idx, exists := idxByID[r.ID]; exists {
					switch mode {
					case "merge":
						next.CustomRules[idx] = r
						updated++
					case "skip":
						skipped++
					case "append":
						dupErrs = append(dupErrs, importValidationError{Index: i, ID: r.ID, Error: ErrDuplicateRule.Error()})
					}
				} else {
					idxByID[r.ID] = len(next.CustomRules)
					next.CustomRules = append(next.CustomRules, r)
					added++
				}
			}
		}
		return added, updated, skipped, dupErrs
	}

	if req.DryRun {
		next := controller.currentConfig()
		added, updated, skipped, dupErrs := applyImport(&next)
		if len(dupErrs) > 0 {
			writeJSONAny(writer, http.StatusBadRequest, map[string]any{
				"ready":  false,
				"error":  ErrDuplicateRule.Error(),
				"errors": dupErrs,
			})
			return
		}
		if err := next.Validate(); err != nil {
			writeJSONAny(writer, http.StatusBadRequest, map[string]any{
				"ready": false,
				"error": publicWAFError(err),
			})
			return
		}
		writeJSONAny(writer, http.StatusOK, map[string]any{
			"ready":       true,
			"dry_run":     true,
			"added":       added,
			"updated":     updated,
			"skipped":     skipped,
			"total_after": len(next.CustomRules),
		})
		return
	}

	var added, updated, skipped int
	var dupErrs []importValidationError
	saved, err := controller.mutateConfig(request.Context(), func(next *Configuration) error {
		added, updated, skipped, dupErrs = applyImport(next)
		if len(dupErrs) > 0 {
			return ErrDuplicateRule
		}
		return nil
	})
	if len(dupErrs) > 0 {
		writeJSONAny(writer, http.StatusBadRequest, map[string]any{
			"ready":  false,
			"error":  ErrDuplicateRule.Error(),
			"errors": dupErrs,
		})
		return
	}
	if err != nil {
		writeJSONAny(writer, wafStatus(err), map[string]any{"ready": false, "error": publicWAFError(err)})
		return
	}
	writeJSONAny(writer, http.StatusOK, map[string]any{
		"ready":       true,
		"added":       added,
		"updated":     updated,
		"skipped":     skipped,
		"total_after": len(saved.CustomRules),
	})
}

func (controller *Controller) serveRulesExport(writer http.ResponseWriter, request *http.Request) {
	if _, err := controller.uiIdentity(request); err != nil {
		writeJSONAny(writer, http.StatusForbidden, map[string]any{"error": deniedMessage})
		return
	}
	if request.Method != http.MethodGet {
		writer.Header().Set("Allow", "GET")
		writeJSONAny(writer, http.StatusMethodNotAllowed, map[string]any{"error": "method not allowed"})
		return
	}
	cfg := controller.currentConfig()
	rules := cfg.CustomRules
	if rules == nil {
		rules = []CustomRule{}
	}
	writeJSONAny(writer, http.StatusOK, map[string]any{
		"version":     PluginVersion,
		"exported_at": time.Now().UTC().Format(time.RFC3339),
		"rules":       rules,
	})
}

// ============================================================================
// Multi-Dimensional Exclusions CRUD, Bulk, Import & Export
// ============================================================================

func (controller *Controller) serveExclusionsList(writer http.ResponseWriter, request *http.Request) {
	cfg := controller.currentConfig()
	query := request.URL.Query()
	q := strings.ToLower(strings.TrimSpace(query.Get("q")))
	ruleIDFilter := strings.TrimSpace(query.Get("rule_id"))
	groupFilter := strings.TrimSpace(query.Get("rule_group"))
	methodFilter := strings.ToUpper(strings.TrimSpace(query.Get("method")))
	entryFilter := strings.TrimSpace(query.Get("entry_id"))
	enabledFilter := strings.ToLower(strings.TrimSpace(query.Get("enabled")))

	page, pageSize, err := parsePageParams(query, 20, 200)
	if err != nil {
		writeJSONAny(writer, http.StatusBadRequest, map[string]any{"error": "分页参数无效。"})
		return
	}

	filtered := make([]Exclusion, 0, len(cfg.Exclusions))
	for _, ex := range cfg.Exclusions {
		if ruleIDFilter != "" && ex.RuleID != ruleIDFilter {
			continue
		}
		if groupFilter != "" && ex.RuleGroup != groupFilter {
			continue
		}
		if methodFilter != "" && !strings.EqualFold(ex.Method, methodFilter) {
			continue
		}
		if entryFilter != "" && ex.EntryID != entryFilter {
			continue
		}
		if enabledFilter == "true" && !ex.IsEnabled() {
			continue
		}
		if enabledFilter == "false" && ex.IsEnabled() {
			continue
		}
		if q != "" {
			hay := strings.ToLower(strings.Join([]string{ex.ID, ex.RuleID, ex.RuleGroup, ex.Path, ex.PathPrefix, ex.Method, ex.EntryID, ex.Host}, " "))
			if !strings.Contains(hay, q) {
				continue
			}
		}
		filtered = append(filtered, ex)
	}
	total := len(filtered)
	start, end, clampedPage := slicePageBounds(total, page, pageSize)
	writeJSONAny(writer, http.StatusOK, map[string]any{
		"ready":     true,
		"items":     filtered[start:end],
		"total":     total,
		"page":      clampedPage,
		"page_size": pageSize,
		"quota":     map[string]int{"used": len(cfg.Exclusions), "limit": MaxExclusions},
	})
}

func (controller *Controller) serveExclusionItem(writer http.ResponseWriter, request *http.Request, exclID string) {
	if _, err := controller.uiIdentity(request); err != nil {
		writeJSONAny(writer, http.StatusForbidden, map[string]any{"error": deniedMessage})
		return
	}
	switch request.Method {
	case http.MethodPut:
		var updated Exclusion
		if err := decodeStrictJSON(request, 64<<10, &updated); err != nil {
			writeJSONAny(writer, http.StatusBadRequest, map[string]any{"error": ErrInvalidExclusion.Error()})
			return
		}
		if updated.ID == "" {
			updated.ID = exclID
		}
		if updated.ID != exclID {
			writeJSONAny(writer, http.StatusBadRequest, map[string]any{"error": ErrInvalidExclusion.Error()})
			return
		}
		if err := updated.Validate(); err != nil {
			writeJSONAny(writer, http.StatusBadRequest, map[string]any{"error": publicWAFError(err)})
			return
		}
		found := false
		_, err := controller.mutateConfig(request.Context(), func(cfg *Configuration) error {
			for i, ex := range cfg.Exclusions {
				if ex.ID == exclID {
					cfg.Exclusions[i] = updated.canonicalize()
					found = true
					return nil
				}
			}
			return ErrInvalidExclusion
		})
		if err != nil {
			status := wafStatus(err)
			if !found && errors.Is(err, ErrInvalidExclusion) {
				status = http.StatusNotFound
			}
			writeJSONAny(writer, status, map[string]any{"error": publicWAFError(err)})
			return
		}
		writeJSONAny(writer, http.StatusOK, map[string]any{"ready": true, "item": updated.canonicalize()})
	case http.MethodDelete:
		if err := controller.removeExclusionByID(request.Context(), exclID); err != nil {
			status := wafStatus(err)
			if errors.Is(err, ErrInvalidExclusion) {
				status = http.StatusNotFound
			}
			writeJSONAny(writer, status, map[string]any{"error": publicWAFError(err)})
			return
		}
		writeJSONAny(writer, http.StatusOK, map[string]any{"ready": true, "deleted": exclID})
	default:
		writer.Header().Set("Allow", "PUT, DELETE")
		writeJSONAny(writer, http.StatusMethodNotAllowed, map[string]any{"error": "method not allowed"})
	}
}

func (controller *Controller) serveExclusionsBulk(writer http.ResponseWriter, request *http.Request) {
	if _, err := controller.uiIdentity(request); err != nil {
		writeJSONAny(writer, http.StatusForbidden, map[string]any{"error": deniedMessage})
		return
	}
	if request.Method != http.MethodPost {
		writer.Header().Set("Allow", "POST")
		writeJSONAny(writer, http.StatusMethodNotAllowed, map[string]any{"error": "method not allowed"})
		return
	}
	var req struct {
		IDs    []string `json:"ids"`
		Action string   `json:"action"`
	}
	if err := decodeStrictJSON(request, 256<<10, &req); err != nil {
		writeJSONAny(writer, http.StatusBadRequest, map[string]any{"error": ErrInvalidConfig.Error()})
		return
	}
	if len(req.IDs) == 0 {
		writeJSONAny(writer, http.StatusBadRequest, map[string]any{"error": ErrInvalidExclusion.Error()})
		return
	}
	idSet := make(map[string]struct{}, len(req.IDs))
	for _, id := range req.IDs {
		idSet[id] = struct{}{}
	}
	if req.Action != "enable" && req.Action != "disable" && req.Action != "delete" {
		writeJSONAny(writer, http.StatusBadRequest, map[string]any{"error": ErrInvalidConfig.Error()})
		return
	}
	affected := 0
	saved, err := controller.mutateConfig(request.Context(), func(cfg *Configuration) error {
		affected = 0
		switch req.Action {
		case "enable", "disable":
			flag := req.Action == "enable"
			for i := range cfg.Exclusions {
				if _, ok := idSet[cfg.Exclusions[i].ID]; ok {
					v := flag
					cfg.Exclusions[i].Enabled = &v
					affected++
				}
			}
		case "delete":
			kept := make([]Exclusion, 0, len(cfg.Exclusions))
			for _, ex := range cfg.Exclusions {
				if _, ok := idSet[ex.ID]; ok {
					affected++
					continue
				}
				kept = append(kept, ex)
			}
			cfg.Exclusions = kept
		}
		return nil
	})
	if err != nil {
		writeJSONAny(writer, wafStatus(err), map[string]any{"error": publicWAFError(err)})
		return
	}
	writeJSONAny(writer, http.StatusOK, map[string]any{
		"ready":    true,
		"affected": affected,
		"total":    len(saved.Exclusions),
	})
}

func (controller *Controller) serveExclusionsImport(writer http.ResponseWriter, request *http.Request) {
	if _, err := controller.uiIdentity(request); err != nil {
		writeJSONAny(writer, http.StatusForbidden, map[string]any{"error": deniedMessage})
		return
	}
	if request.Method != http.MethodPost {
		writer.Header().Set("Allow", "POST")
		writeJSONAny(writer, http.StatusMethodNotAllowed, map[string]any{"error": "method not allowed"})
		return
	}
	var req struct {
		Mode       string            `json:"mode"`
		DryRun     bool              `json:"dry_run"`
		Exclusions []json.RawMessage `json:"exclusions"`
		Items      []json.RawMessage `json:"items"`
	}
	if err := decodeStrictJSON(request, 2<<20, &req); err != nil {
		writeJSONAny(writer, http.StatusBadRequest, map[string]any{"error": ErrInvalidConfig.Error()})
		return
	}
	rawList := req.Exclusions
	if len(rawList) == 0 {
		rawList = req.Items
	}
	mode := strings.ToLower(strings.TrimSpace(req.Mode))
	if mode == "" {
		mode = "merge"
	}
	switch mode {
	case "merge", "replace", "append", "skip":
	default:
		writeJSONAny(writer, http.StatusBadRequest, map[string]any{"error": ErrInvalidConfig.Error()})
		return
	}

	var itemErrs []importValidationError
	parsed := make([]Exclusion, 0, len(rawList))
	for i, raw := range rawList {
		var ex Exclusion
		dec := json.NewDecoder(bytes.NewReader(raw))
		dec.DisallowUnknownFields()
		if err := dec.Decode(&ex); err != nil {
			itemErrs = append(itemErrs, importValidationError{Index: i, Error: err.Error()})
			continue
		}
		if err := ex.Validate(); err != nil {
			itemErrs = append(itemErrs, importValidationError{Index: i, ID: ex.ID, Error: err.Error()})
			continue
		}
		parsed = append(parsed, ex.canonicalize())
	}
	if len(itemErrs) > 0 {
		writeJSONAny(writer, http.StatusBadRequest, map[string]any{
			"ready":  false,
			"error":  ErrInvalidExclusion.Error(),
			"errors": itemErrs,
		})
		return
	}

	applyImport := func(next *Configuration) (int, int, int, []importValidationError) {
		var dupErrs []importValidationError
		added, updated, skipped := 0, 0, 0
		switch mode {
		case "replace":
			next.Exclusions = nil
			for _, ex := range parsed {
				if ex.ID == "" {
					ex.ID = nextExclusionID(next.Exclusions)
				}
				next.Exclusions = append(next.Exclusions, ex)
				added++
			}
		case "merge", "append", "skip":
			idxByID := make(map[string]int, len(next.Exclusions))
			for i, ex := range next.Exclusions {
				if ex.ID != "" {
					idxByID[ex.ID] = i
				}
			}
			for i, ex := range parsed {
				if ex.ID != "" {
					if idx, exists := idxByID[ex.ID]; exists {
						switch mode {
						case "merge":
							next.Exclusions[idx] = ex
							updated++
						case "skip":
							skipped++
						case "append":
							dupErrs = append(dupErrs, importValidationError{Index: i, ID: ex.ID, Error: "duplicate exclusion id"})
						}
						continue
					}
				} else {
					ex.ID = nextExclusionID(next.Exclusions)
				}
				idxByID[ex.ID] = len(next.Exclusions)
				next.Exclusions = append(next.Exclusions, ex)
				added++
			}
		}
		return added, updated, skipped, dupErrs
	}

	if req.DryRun {
		next := controller.currentConfig()
		added, updated, skipped, dupErrs := applyImport(&next)
		if len(dupErrs) > 0 {
			writeJSONAny(writer, http.StatusBadRequest, map[string]any{
				"ready":  false,
				"error":  ErrInvalidExclusion.Error(),
				"errors": dupErrs,
			})
			return
		}
		if err := next.Validate(); err != nil {
			writeJSONAny(writer, http.StatusBadRequest, map[string]any{
				"ready": false,
				"error": publicWAFError(err),
			})
			return
		}
		writeJSONAny(writer, http.StatusOK, map[string]any{
			"ready":       true,
			"dry_run":     true,
			"added":       added,
			"updated":     updated,
			"skipped":     skipped,
			"total_after": len(next.Exclusions),
		})
		return
	}

	var added, updated, skipped int
	var dupErrs []importValidationError
	saved, err := controller.mutateConfig(request.Context(), func(next *Configuration) error {
		added, updated, skipped, dupErrs = applyImport(next)
		if len(dupErrs) > 0 {
			return ErrInvalidExclusion
		}
		return nil
	})
	if len(dupErrs) > 0 {
		writeJSONAny(writer, http.StatusBadRequest, map[string]any{
			"ready":  false,
			"error":  ErrInvalidExclusion.Error(),
			"errors": dupErrs,
		})
		return
	}
	if err != nil {
		writeJSONAny(writer, wafStatus(err), map[string]any{"ready": false, "error": publicWAFError(err)})
		return
	}
	writeJSONAny(writer, http.StatusOK, map[string]any{
		"ready":       true,
		"added":       added,
		"updated":     updated,
		"skipped":     skipped,
		"total_after": len(saved.Exclusions),
	})
}

func (controller *Controller) serveExclusionsExport(writer http.ResponseWriter, request *http.Request) {
	if _, err := controller.uiIdentity(request); err != nil {
		writeJSONAny(writer, http.StatusForbidden, map[string]any{"error": deniedMessage})
		return
	}
	if request.Method != http.MethodGet {
		writer.Header().Set("Allow", "GET")
		writeJSONAny(writer, http.StatusMethodNotAllowed, map[string]any{"error": "method not allowed"})
		return
	}
	cfg := controller.currentConfig()
	excls := cfg.Exclusions
	if excls == nil {
		excls = []Exclusion{}
	}
	writeJSONAny(writer, http.StatusOK, map[string]any{
		"version":     PluginVersion,
		"exported_at": time.Now().UTC().Format(time.RFC3339),
		"exclusions":  excls,
	})
}

// ============================================================================
// Entries & Structured Overlays
// ============================================================================

func (controller *Controller) serveEntriesList(writer http.ResponseWriter, request *http.Request) {
	if _, err := controller.uiIdentity(request); err != nil {
		writeJSONAny(writer, http.StatusForbidden, map[string]any{"error": deniedMessage})
		return
	}
	if request.Method != http.MethodGet {
		writer.Header().Set("Allow", "GET")
		writeJSONAny(writer, http.StatusMethodNotAllowed, map[string]any{"error": "method not allowed"})
		return
	}
	query := request.URL.Query()
	agentID := strings.TrimSpace(query.Get("agent_id"))
	if !validAgentID(agentID) {
		writeJSONAny(writer, http.StatusBadRequest, map[string]any{"error": ErrAgentRequired.Error()})
		return
	}
	entries, err := controller.listEntries(request.Context(), agentID)
	if err != nil {
		writeJSONAny(writer, wafStatus(err), map[string]any{"ready": false, "error": publicWAFError(err)})
		return
	}
	coverage := computeEntriesCoverage(entries)
	q := strings.ToLower(strings.TrimSpace(query.Get("q")))
	modeFilter := strings.TrimSpace(query.Get("mode"))
	if modeFilter == "unprotected" {
		modeFilter = "skip"
	}
	filtered := make([]HTTPEntry, 0, len(entries))
	for _, entry := range entries {
		m := entry.Mode
		if entry.OverlayInvalid || !entry.Attached {
			m = "skip"
		}
		if modeFilter != "" && m != modeFilter {
			continue
		}
		if q != "" {
			hay := strings.ToLower(strings.Join([]string{entry.RuleRef, entry.FrontendURL, entry.Backend}, " "))
			if !strings.Contains(hay, q) {
				continue
			}
		}
		filtered = append(filtered, entry)
	}
	page, pageSize, err := parsePageParams(query, 50, 200)
	if err != nil {
		writeJSONAny(writer, http.StatusBadRequest, map[string]any{"error": "分页参数无效。"})
		return
	}
	total := len(filtered)
	start, end, clampedPage := slicePageBounds(total, page, pageSize)
	paged := filtered[start:end]
	notice := ""
	if len(entries) == 0 {
		notice = emptyEntriesNotice
	}
	resp := map[string]any{
		"ready":        true,
		"default_mode": controller.currentMode(),
		"entries":      paged,
		"items":        paged,
		"entries_page": &wafPage{Page: clampedPage, PageSize: pageSize, Total: total},
		"total":        total,
		"page":         clampedPage,
		"page_size":    pageSize,
		"coverage":     coverage,
	}
	if notice != "" {
		resp["notice"] = notice
	}
	writeJSONAny(writer, http.StatusOK, resp)
}

func (controller *Controller) serveEntryOverlay(writer http.ResponseWriter, request *http.Request, pathRuleRef string) {
	if _, err := controller.uiIdentity(request); err != nil {
		writeJSONAny(writer, http.StatusForbidden, map[string]any{"error": deniedMessage})
		return
	}
	if request.Method != http.MethodPut && request.Method != http.MethodPost {
		writer.Header().Set("Allow", "PUT, POST")
		writeJSONAny(writer, http.StatusMethodNotAllowed, map[string]any{"error": "method not allowed"})
		return
	}
	rawBody, err := io.ReadAll(io.LimitReader(request.Body, MaxOverlayJSONBytes+4096))
	if err != nil {
		writeJSONAny(writer, http.StatusBadRequest, map[string]any{"error": ErrInvalidConfig.Error()})
		return
	}
	var wrapper struct {
		AgentID string          `json:"agent_id"`
		RuleRef string          `json:"rule_ref"`
		Reset   bool            `json:"reset"`
		Overlay json.RawMessage `json:"overlay"`
	}
	if err := json.Unmarshal(rawBody, &wrapper); err != nil {
		writeJSONAny(writer, http.StatusBadRequest, map[string]any{"error": ErrInvalidConfig.Error()})
		return
	}
	agentID := strings.TrimSpace(wrapper.AgentID)
	if agentID == "" {
		agentID = strings.TrimSpace(request.URL.Query().Get("agent_id"))
	}
	ruleRef := strings.TrimSpace(pathRuleRef)
	if ruleRef == "" {
		ruleRef = strings.TrimSpace(wrapper.RuleRef)
	}

	var overlay EntryOverlay
	if !wrapper.Reset {
		if len(bytes.TrimSpace(wrapper.Overlay)) > 0 {
			parsed, err := ParseEntryOverlay(wrapper.Overlay)
			if err != nil {
				writeJSONAny(writer, wafStatus(err), map[string]any{"error": publicWAFError(err)})
				return
			}
			if parsed != nil {
				overlay = *parsed
			}
		} else {
			// Accept flat overlay fields directly in the request body alongside agent_id/rule_ref/reset.
			var flat map[string]json.RawMessage
			if err := json.Unmarshal(rawBody, &flat); err != nil {
				writeJSONAny(writer, http.StatusBadRequest, map[string]any{"error": ErrInvalidConfig.Error()})
				return
			}
			delete(flat, "agent_id")
			delete(flat, "rule_ref")
			delete(flat, "reset")
			if len(flat) > 0 {
				reEncoded, err := json.Marshal(flat)
				if err != nil {
					writeJSONAny(writer, http.StatusBadRequest, map[string]any{"error": ErrInvalidConfig.Error()})
					return
				}
				parsed, err := ParseEntryOverlay(reEncoded)
				if err != nil {
					writeJSONAny(writer, wafStatus(err), map[string]any{"error": publicWAFError(err)})
					return
				}
				if parsed != nil {
					overlay = *parsed
				}
			}
		}
	}

	if err := controller.setEntryOverlay(request.Context(), agentID, ruleRef, overlay); err != nil {
		writeJSONAny(writer, wafStatus(err), map[string]any{"error": publicWAFError(err)})
		return
	}
	var respOverlay *EntryOverlay
	if !overlay.IsEmpty() {
		respOverlay = &overlay
	}
	writeJSONAny(writer, http.StatusOK, map[string]any{
		"ready":    true,
		"agent_id": agentID,
		"rule_ref": ruleRef,
		"overlay":  respOverlay,
	})
}

func (controller *Controller) setEntryOverlay(ctx context.Context, agentID, ruleRef string, overlay EntryOverlay) error {
	if !validAgentID(agentID) {
		return ErrAgentRequired
	}
	if strings.TrimSpace(ruleRef) == "" {
		return ErrUnknownEntry
	}
	if err := overlay.Validate(); err != nil {
		return err
	}
	if _, err := overlay.MarshalHostJSON(); err != nil {
		return err
	}
	entries, err := controller.listEntries(ctx, agentID)
	if err != nil {
		return err
	}
	found := false
	for _, entry := range entries {
		if entry.RuleRef == ruleRef {
			found = true
			break
		}
	}
	if !found {
		return ErrUnknownEntry
	}
	if controller.overlaysW == nil {
		return ErrUnavailable
	}
	if writer, ok := controller.overlaysW.(StructuredOverlayWriter); ok {
		return writer.SetOverlay(ctx, agentID, ruleRef, overlay)
	}
	if overlay.Mode != "" && !overlay.hasStructuredFields() {
		return controller.overlaysW.SetMode(ctx, agentID, ruleRef, overlay.Mode)
	}
	return ErrUnavailable
}

// ============================================================================
// Rate-Limit Rules, Adaptive Ban & Active Bans
// ============================================================================

func (controller *Controller) serveRateRulesCollection(writer http.ResponseWriter, request *http.Request) {
	if _, err := controller.uiIdentity(request); err != nil {
		writeJSONAny(writer, http.StatusForbidden, map[string]any{"error": deniedMessage})
		return
	}
	switch request.Method {
	case http.MethodGet:
		cfg := controller.currentConfig()
		query := request.URL.Query()
		entryFilter := strings.TrimSpace(query.Get("entry_id"))
		q := strings.ToLower(strings.TrimSpace(query.Get("q")))
		items := make([]RateRule, 0, len(cfg.RateRules))
		for _, rr := range cfg.RateRules {
			if entryFilter != "" && rr.EntryID != entryFilter {
				continue
			}
			if q != "" {
				hay := strings.ToLower(strings.Join([]string{rr.ID, rr.PathPrefix, rr.EntryID, rr.Method, strings.Join(rr.Methods, " ")}, " "))
				if !strings.Contains(hay, q) {
					continue
				}
			}
			items = append(items, rr)
		}
		writeJSONAny(writer, http.StatusOK, map[string]any{
			"ready":              true,
			"items":              items,
			"total":              len(items),
			"adaptive_ban":       cfg.AdaptiveBan,
			"local_scope_notice": localBanScopeNotice,
			"quota":              map[string]int{"used": len(cfg.RateRules), "limit": MaxRateRules},
		})
	case http.MethodPost:
		var rr RateRule
		if err := decodeStrictJSON(request, 64<<10, &rr); err != nil {
			writeJSONAny(writer, http.StatusBadRequest, map[string]any{"error": ErrInvalidRateRule.Error()})
			return
		}
		if err := rr.Validate(); err != nil {
			writeJSONAny(writer, http.StatusBadRequest, map[string]any{"error": publicWAFError(err)})
			return
		}
		saved, err := controller.mutateConfig(request.Context(), func(cfg *Configuration) error {
			if len(cfg.RateRules) >= MaxRateRules {
				return ErrBoundExceeded
			}
			for _, existing := range cfg.RateRules {
				if existing.ID == rr.ID {
					return ErrInvalidRateRule
				}
			}
			cfg.RateRules = append(cfg.RateRules, rr.canonicalize())
			return nil
		})
		if err != nil {
			writeJSONAny(writer, wafStatus(err), map[string]any{"error": publicWAFError(err)})
			return
		}
		writeJSONAny(writer, http.StatusCreated, map[string]any{
			"ready": true,
			"item":  rr.canonicalize(),
			"total": len(saved.RateRules),
		})
	default:
		writer.Header().Set("Allow", "GET, POST")
		writeJSONAny(writer, http.StatusMethodNotAllowed, map[string]any{"error": "method not allowed"})
	}
}

func (controller *Controller) serveRateRuleItem(writer http.ResponseWriter, request *http.Request, ruleID string) {
	if _, err := controller.uiIdentity(request); err != nil {
		writeJSONAny(writer, http.StatusForbidden, map[string]any{"error": deniedMessage})
		return
	}
	switch request.Method {
	case http.MethodPut:
		var updated RateRule
		if err := decodeStrictJSON(request, 64<<10, &updated); err != nil {
			writeJSONAny(writer, http.StatusBadRequest, map[string]any{"error": ErrInvalidRateRule.Error()})
			return
		}
		if updated.ID == "" {
			updated.ID = ruleID
		}
		if updated.ID != ruleID {
			writeJSONAny(writer, http.StatusBadRequest, map[string]any{"error": ErrInvalidRateRule.Error()})
			return
		}
		if err := updated.Validate(); err != nil {
			writeJSONAny(writer, http.StatusBadRequest, map[string]any{"error": publicWAFError(err)})
			return
		}
		found := false
		_, err := controller.mutateConfig(request.Context(), func(cfg *Configuration) error {
			for i, existing := range cfg.RateRules {
				if existing.ID == ruleID {
					cfg.RateRules[i] = updated.canonicalize()
					found = true
					return nil
				}
			}
			return ErrInvalidRateRule
		})
		if err != nil {
			status := wafStatus(err)
			if !found && errors.Is(err, ErrInvalidRateRule) {
				status = http.StatusNotFound
			}
			writeJSONAny(writer, status, map[string]any{"error": publicWAFError(err)})
			return
		}
		writeJSONAny(writer, http.StatusOK, map[string]any{"ready": true, "item": updated.canonicalize()})
	case http.MethodDelete:
		found := false
		_, err := controller.mutateConfig(request.Context(), func(cfg *Configuration) error {
			for i, existing := range cfg.RateRules {
				if existing.ID == ruleID {
					cfg.RateRules = append(cfg.RateRules[:i], cfg.RateRules[i+1:]...)
					found = true
					return nil
				}
			}
			return ErrInvalidRateRule
		})
		if err != nil {
			status := wafStatus(err)
			if !found && errors.Is(err, ErrInvalidRateRule) {
				status = http.StatusNotFound
			}
			writeJSONAny(writer, status, map[string]any{"error": publicWAFError(err)})
			return
		}
		writeJSONAny(writer, http.StatusOK, map[string]any{"ready": true, "deleted": ruleID})
	default:
		writer.Header().Set("Allow", "PUT, DELETE")
		writeJSONAny(writer, http.StatusMethodNotAllowed, map[string]any{"error": "method not allowed"})
	}
}

func (controller *Controller) serveAdaptiveBan(writer http.ResponseWriter, request *http.Request) {
	if _, err := controller.uiIdentity(request); err != nil {
		writeJSONAny(writer, http.StatusForbidden, map[string]any{"error": deniedMessage})
		return
	}
	switch request.Method {
	case http.MethodGet:
		cfg := controller.currentConfig()
		writeJSONAny(writer, http.StatusOK, map[string]any{
			"ready":              true,
			"adaptive_ban":       cfg.AdaptiveBan,
			"local_scope_notice": localBanScopeNotice,
		})
	case http.MethodPut:
		var ab AdaptiveBanConfig
		if err := decodeStrictJSON(request, 16<<10, &ab); err != nil {
			writeJSONAny(writer, http.StatusBadRequest, map[string]any{"error": ErrInvalidConfig.Error()})
			return
		}
		if err := ab.Validate(); err != nil {
			writeJSONAny(writer, http.StatusBadRequest, map[string]any{"error": publicWAFError(err)})
			return
		}
		saved, err := controller.mutateConfig(request.Context(), func(cfg *Configuration) error {
			abCopy := ab
			cfg.AdaptiveBan = &abCopy
			return nil
		})
		if err != nil {
			writeJSONAny(writer, wafStatus(err), map[string]any{"error": publicWAFError(err)})
			return
		}
		writeJSONAny(writer, http.StatusOK, map[string]any{
			"ready":        true,
			"adaptive_ban": saved.AdaptiveBan,
		})
	default:
		writer.Header().Set("Allow", "GET, PUT")
		writeJSONAny(writer, http.StatusMethodNotAllowed, map[string]any{"error": "method not allowed"})
	}
}

func (controller *Controller) serveBans(writer http.ResponseWriter, request *http.Request) {
	if _, err := controller.uiIdentity(request); err != nil {
		writeJSONAny(writer, http.StatusForbidden, map[string]any{"error": deniedMessage})
		return
	}
	switch request.Method {
	case http.MethodGet:
		query := request.URL.Query()
		agentID := strings.TrimSpace(query.Get("agent_id"))
		if !validAgentID(agentID) {
			writeJSONAny(writer, http.StatusBadRequest, map[string]any{"error": ErrAgentRequired.Error()})
			return
		}
		limit := pluginsdk.PolicyStateManageMaxListLimit
		if rawLimit := strings.TrimSpace(query.Get("limit")); rawLimit != "" {
			parsed, err := strconv.Atoi(rawLimit)
			if err != nil || parsed < 1 || parsed > pluginsdk.PolicyStateManageMaxListLimit {
				writeJSONAny(writer, http.StatusBadRequest, map[string]any{"error": ErrInvalidConfig.Error()})
				return
			}
			limit = parsed
		}
		if controller.policyState == nil {
			writeJSONAny(writer, http.StatusOK, map[string]any{
				"ready":              true,
				"agent_id":           agentID,
				"available":          false,
				"degraded":           true,
				"bans":               []ActiveBan{},
				"error":              ErrNodeOffline.Error(),
				"local_scope_notice": localBanScopeNotice,
			})
			return
		}
		res, err := controller.policyState.ListBans(request.Context(), agentID, limit)
		if err != nil {
			writeJSONAny(writer, http.StatusOK, map[string]any{
				"ready":              true,
				"agent_id":           agentID,
				"available":          false,
				"degraded":           true,
				"bans":               []ActiveBan{},
				"error":              publicWAFError(err),
				"local_scope_notice": localBanScopeNotice,
			})
			return
		}
		bans := res.Bans
		if bans == nil {
			bans = []ActiveBan{}
		}
		writeJSONAny(writer, http.StatusOK, map[string]any{
			"ready":              true,
			"agent_id":           agentID,
			"available":          true,
			"bans":               bans,
			"truncated":          res.Truncated,
			"local_scope_notice": localBanScopeNotice,
		})
	case http.MethodDelete:
		controller.handleUnban(writer, request)
	default:
		writer.Header().Set("Allow", "GET, DELETE")
		writeJSONAny(writer, http.StatusMethodNotAllowed, map[string]any{"error": "method not allowed"})
	}
}

func (controller *Controller) serveBansUnban(writer http.ResponseWriter, request *http.Request) {
	if _, err := controller.uiIdentity(request); err != nil {
		writeJSONAny(writer, http.StatusForbidden, map[string]any{"error": deniedMessage})
		return
	}
	if request.Method != http.MethodPost {
		writer.Header().Set("Allow", "POST")
		writeJSONAny(writer, http.StatusMethodNotAllowed, map[string]any{"error": "method not allowed"})
		return
	}
	controller.handleUnban(writer, request)
}

func (controller *Controller) handleUnban(writer http.ResponseWriter, request *http.Request) {
	var req struct {
		AgentID string `json:"agent_id"`
		Key     string `json:"key"`
	}
	rawBody, err := io.ReadAll(io.LimitReader(request.Body, 16<<10))
	if err != nil {
		writeJSONAny(writer, http.StatusBadRequest, map[string]any{"error": ErrInvalidConfig.Error()})
		return
	}
	if len(bytes.TrimSpace(rawBody)) > 0 {
		dec := json.NewDecoder(bytes.NewReader(rawBody))
		dec.DisallowUnknownFields()
		if err := dec.Decode(&req); err != nil {
			writeJSONAny(writer, http.StatusBadRequest, map[string]any{"error": ErrInvalidConfig.Error()})
			return
		}
	}
	if req.AgentID == "" {
		req.AgentID = request.URL.Query().Get("agent_id")
	}
	if req.Key == "" {
		req.Key = request.URL.Query().Get("key")
	}
	req.AgentID = strings.TrimSpace(req.AgentID)
	if !validAgentID(req.AgentID) {
		writeJSONAny(writer, http.StatusBadRequest, map[string]any{"error": ErrAgentRequired.Error()})
		return
	}
	if err := validateBanKey(req.Key); err != nil {
		writeJSONAny(writer, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	if controller.policyState == nil {
		writeJSONAny(writer, http.StatusServiceUnavailable, map[string]any{"ready": false, "error": ErrNodeOffline.Error()})
		return
	}
	deleted, err := controller.policyState.DeleteBan(request.Context(), req.AgentID, req.Key)
	if err != nil {
		writeJSONAny(writer, wafStatus(err), map[string]any{"ready": false, "error": publicWAFError(err)})
		return
	}
	writeJSONAny(writer, http.StatusOK, map[string]any{
		"ready":    true,
		"agent_id": req.AgentID,
		"key":      req.Key,
		"deleted":  deleted,
	})
}

// ============================================================================
// Events API with Server-Side Cursor Pagination & Top Aggregations
// ============================================================================

func (controller *Controller) serveEvents(writer http.ResponseWriter, request *http.Request) {
	if _, err := controller.uiIdentity(request); err != nil {
		writeJSONAny(writer, http.StatusForbidden, map[string]any{"error": deniedMessage})
		return
	}
	if request.Method != http.MethodGet {
		writer.Header().Set("Allow", "GET")
		writeJSONAny(writer, http.StatusMethodNotAllowed, map[string]any{"error": "method not allowed"})
		return
	}
	query := request.URL.Query()
	agentID := strings.TrimSpace(query.Get("agent_id"))
	if !validAgentID(agentID) {
		writeJSONAny(writer, http.StatusBadRequest, map[string]any{"error": ErrAgentRequired.Error()})
		return
	}
	limit := 50
	if rawLimit := strings.TrimSpace(query.Get("limit")); rawLimit != "" {
		n, err := strconv.Atoi(rawLimit)
		if err != nil || n < 1 || n > 200 {
			writeJSONAny(writer, http.StatusBadRequest, map[string]any{"error": "分页参数无效。"})
			return
		}
		limit = n
	}
	modeFilter := strings.TrimSpace(query.Get("mode"))
	dispFilter := strings.TrimSpace(query.Get("disposition"))
	if modeFilter == "" && dispFilter != "" {
		modeFilter = dispFilter
	}
	if modeFilter != "" && modeFilter != ModeDeny && modeFilter != ModeObserve && modeFilter != "skip" {
		writeJSONAny(writer, http.StatusBadRequest, map[string]any{"error": ErrInvalidMode.Error()})
		return
	}
	since := strings.TrimSpace(query.Get("since"))
	until := strings.TrimSpace(query.Get("until"))
	var sinceT, untilT *time.Time
	if since != "" {
		parsed, err := time.Parse(time.RFC3339Nano, since)
		if err != nil {
			writeJSONAny(writer, http.StatusBadRequest, map[string]any{"error": ErrInvalidConfig.Error()})
			return
		}
		u := parsed.UTC()
		sinceT = &u
	}
	if until != "" {
		parsed, err := time.Parse(time.RFC3339Nano, until)
		if err != nil {
			writeJSONAny(writer, http.StatusBadRequest, map[string]any{"error": ErrInvalidConfig.Error()})
			return
		}
		u := parsed.UTC()
		untilT = &u
	}

	if controller.events == nil {
		writeJSONAny(writer, http.StatusServiceUnavailable, map[string]any{
			"ready":            false,
			"events_available": false,
			"error":            ErrUnavailable.Error(),
		})
		return
	}

	pathFilter := strings.TrimSpace(query.Get("path"))
	cursor := strings.TrimSpace(query.Get("cursor"))
	serverDisp := ""
	if modeFilter == ModeDeny || modeFilter == ModeObserve {
		serverDisp = modeFilter
	}

	var (
		rawEvents  []SecurityEvent
		nextCursor string
		err        error
	)
	if qsrc, ok := controller.events.(EventQuerySource); ok {
		res, qerr := qsrc.QueryEvents(request.Context(), EventQuery{
			AgentID:     agentID,
			Path:        pathFilter,
			Disposition: serverDisp,
			Since:       since,
			Until:       until,
			Limit:       limit,
			Cursor:      cursor,
		})
		rawEvents = res.Events
		nextCursor = res.NextCursor
		err = qerr
	} else {
		rawEvents, err = controller.events.ListEvents(request.Context(), agentID)
	}
	if err != nil {
		writeJSONAny(writer, wafStatus(err), map[string]any{
			"ready":            false,
			"events_available": false,
			"error":            publicWAFError(err),
		})
		return
	}

	cfg := controller.currentConfig()
	enriched := enrichSecurityEvents(rawEvents, cfg)

	ruleFilter := strings.ToLower(strings.TrimSpace(query.Get("rule_id")))
	catFilter := strings.ToLower(strings.TrimSpace(query.Get("category")))
	sourceFilter := strings.ToLower(strings.TrimSpace(query.Get("source")))
	qFilter := strings.ToLower(strings.TrimSpace(query.Get("q")))
	pathLower := strings.ToLower(pathFilter)

	filtered := make([]SecurityEvent, 0, len(enriched))
	summary := map[string]int{"deny": 0, "observe": 0, "skip": 0}
	for _, ev := range enriched {
		evMode := ModeObserve
		if ev.Disposition == ModeDeny {
			evMode = ModeDeny
		} else if ev.Reason != "" && ev.Reason != "rule_matched" {
			evMode = "skip"
		}
		if modeFilter != "" && evMode != modeFilter {
			continue
		}
		if pathLower != "" && !strings.Contains(strings.ToLower(ev.Path), pathLower) {
			continue
		}
		if ruleFilter != "" && !strings.Contains(strings.ToLower(ev.RuleID), ruleFilter) && !strings.Contains(strings.ToLower(ev.RuleIDs), ruleFilter) {
			continue
		}
		if catFilter != "" && strings.ToLower(ev.Category) != catFilter {
			continue
		}
		if sourceFilter != "" && !strings.Contains(strings.ToLower(ev.SourceAddress), sourceFilter) && !strings.Contains(strings.ToLower(ev.Digest), sourceFilter) {
			continue
		}
		if sinceT != nil || untilT != nil {
			pt, err := time.Parse(time.RFC3339Nano, strings.TrimSpace(ev.CreatedAt))
			if err != nil {
				continue
			}
			utc := pt.UTC()
			if sinceT != nil && utc.Before(*sinceT) {
				continue
			}
			if untilT != nil && utc.After(*untilT) {
				continue
			}
		}
		if qFilter != "" {
			hay := strings.ToLower(strings.Join([]string{
				ev.EventID, ev.RequestID, ev.Site, ev.Path, ev.Method, ev.SourceAddress,
				ev.RuleID, ev.RuleIDs, ev.Category, ev.Target, ev.Reason, ev.Digest, ev.MatchedSample,
			}, " "))
			if !strings.Contains(hay, qFilter) {
				continue
			}
		}
		summary[evMode]++
		filtered = append(filtered, ev)
	}

	aggs := computeEventAggregations(filtered, cfg)

	// If backed by legacy EventSource without native cursor, apply limit cleanly.
	if _, hasQuerySource := controller.events.(EventQuerySource); !hasQuerySource && len(filtered) > limit {
		filtered = filtered[:limit]
	}

	writeJSONAny(writer, http.StatusOK, map[string]any{
		"ready":            true,
		"events_available": true,
		"events":           filtered,
		"next_cursor":      nextCursor,
		"total":            len(filtered),
		"summary":          summary,
		"aggregations":     aggs,
		"window_note":      windowStatsNotice,
	})
}

// ============================================================================
// Dry-Run Request Simulator Endpoint (POST /api/simulate — ZERO Side Effects)
// ============================================================================

func (controller *Controller) serveSimulate(writer http.ResponseWriter, request *http.Request) {
	if _, err := controller.uiIdentity(request); err != nil {
		writeJSONAny(writer, http.StatusForbidden, map[string]any{"error": deniedMessage})
		return
	}
	if request.Method != http.MethodPost {
		writer.Header().Set("Allow", "POST")
		writeJSONAny(writer, http.StatusMethodNotAllowed, map[string]any{"error": "method not allowed"})
		return
	}
	var req SimulateRequest
	if err := decodeStrictJSON(request, 256<<10, &req); err != nil {
		writeJSONAny(writer, http.StatusBadRequest, map[string]any{"error": ErrInvalidConfig.Error()})
		return
	}
	if len(req.Path) > 8192 || len(req.Query) > 8192 || len(req.Headers) > 32768 || len(req.Body) > 128*1024 {
		writeJSONAny(writer, http.StatusBadRequest, map[string]any{"error": ErrBoundExceeded.Error()})
		return
	}
	cfg := controller.currentConfig()
	if req.OverlayOverride != nil {
		if err := req.OverlayOverride.Validate(); err != nil {
			writeJSONAny(writer, wafStatus(err), map[string]any{"error": publicWAFError(err)})
			return
		}
	} else if req.EntryID != "" && req.AgentID != "" && validAgentID(req.AgentID) && controller.catalog != nil {
		// Read-only lookup of the selected entry's active overlay when no override was passed.
		if entries, err := controller.listEntries(request.Context(), req.AgentID); err == nil {
			for _, e := range entries {
				if e.RuleRef == req.EntryID && !e.OverlayInvalid {
					if e.Overlay != nil {
						req.OverlayOverride = cloneEntryOverlay(e.Overlay)
					} else if validConfigMode(e.Mode) {
						req.OverlayOverride = &EntryOverlay{Mode: e.Mode}
					}
					break
				}
			}
		}
	}
	result := SimulateEvaluation(cfg, req)
	writeJSONAny(writer, http.StatusOK, result)
}

// ============================================================================
// Shared HTTP / Pagination Helpers
// ============================================================================

func decodeStrictJSON(request *http.Request, maxBytes int64, dst any) error {
	body, err := io.ReadAll(io.LimitReader(request.Body, maxBytes))
	if err != nil {
		return err
	}
	trimmed := bytes.TrimSpace(body)
	if len(trimmed) == 0 {
		return errors.New("empty request body")
	}
	dec := json.NewDecoder(bytes.NewReader(trimmed))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return err
	}
	if dec.More() {
		return errors.New("unexpected trailing JSON data")
	}
	return nil
}

func writeJSONAny(writer http.ResponseWriter, status int, payload any) {
	_ = pluginsdk.WritePluginUIJSON(writer, status, payload)
}

func parsePageParams(query url.Values, defaultSize, maxSize int) (int, int, error) {
	page := 1
	pageSize := defaultSize
	if raw := strings.TrimSpace(query.Get("page")); raw != "" {
		v, err := strconv.Atoi(raw)
		if err != nil || v < 1 {
			return 0, 0, ErrInvalidConfig
		}
		page = v
	}
	if raw := strings.TrimSpace(query.Get("page_size")); raw != "" {
		v, err := strconv.Atoi(raw)
		if err != nil || v < 1 || v > maxSize {
			return 0, 0, ErrInvalidConfig
		}
		pageSize = v
	}
	return page, pageSize, nil
}

func slicePageBounds(total, page, pageSize int) (int, int, int) {
	pages := max(1, (total+pageSize-1)/pageSize)
	clamped := min(max(1, page), pages)
	start := (clamped - 1) * pageSize
	end := min(start+pageSize, total)
	return start, end, clamped
}
