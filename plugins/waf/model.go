package waf

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"

	pluginsdk "github.com/sakullla/nginx-reverse-emby/plugin-sdk/go"
)

//go:embed rules/managed.rules
var managedRulesSource string

const (
	PluginID      = "waf"
	PluginVersion = "0.3.1"

	MaxRules             = 1024
	MaxConditions        = 2048
	MaxConditionsPerRule = 8
	MaxExclusions        = 1024
	MaxRateRules         = 128
	MaxOverlayExclusions = 64
	MaxOverlayRateRules  = 16
	MaxOverlayJSONBytes  = pluginsdk.PolicyStageOverlayMaxBytes // 32 KiB
	maxStringPoolBytes   = 524288                               // Rust index.rs STRING_POOL_BYTES (512 KiB)
	overlayPoolBytes     = 8192                                 // Rust engine.rs OVERLAY_POOL_BYTES (8 KiB)
	maxConfigJSONBytes   = int(pluginsdk.PolicyV1MaxInitFrameBytes) - 4096

	DefaultBodyInspectMaxBytes = 8192
	MinBodyInspectMaxBytes     = 4096
	MaxBodyInspectMaxBytes     = 65536

	ModeObserve = "observe"
	ModeDeny    = "deny"
	ModeOff     = "off"

	ProfileRelaxed  = "relaxed"
	ProfileBalanced = "balanced"
	ProfileStrict   = "strict"

	TruncatedBodyAllowSilent = "allow_silent"
	TruncatedBodyObserveSkip = "observe_skip"
	TruncatedBodyDeny        = "deny"

	overrideInherit = "inherit"
	overrideDeny    = "deny"
	overrideObserve = "observe"
	overrideOff     = "off"
)

var (
	ErrUnauthorized         = errors.New("无权管理 Web 防火墙。")
	ErrUnavailable          = errors.New("暂时无法管理 Web 防火墙。")
	ErrPolicyUnavailable    = errors.New("防护执行面暂时不可用。")
	ErrNodeOffline          = errors.New("节点当前离线或不支持实时封禁状态查询。")
	ErrInvalidConfig        = errors.New("Web 防火墙设置无效。")
	ErrBoundExceeded        = errors.New("超出自定义规则或排除项上限。")
	ErrUnknownEntry         = errors.New("HTTP 入口不存在。")
	ErrInvalidMode          = errors.New("只能切换为观察或拦截。")
	ErrInvalidRule          = errors.New("自定义规则无效。")
	ErrInvalidExclusion     = errors.New("排除项无效。")
	ErrInvalidRateRule      = errors.New("频控规则无效。")
	ErrInvalidBanKey        = errors.New("封禁键必须以 waf:ban: 开头。")
	ErrDuplicateRule        = errors.New("自定义规则 ID 已存在。")
	ErrAgentRequired        = errors.New("请先选择一台节点。")
	ErrPresetNotFound       = errors.New("场景预设不存在。")
	cachedManagedRules      = parseManagedRules(managedRulesSource)
	managedRuleIDs          = buildManagedRuleIDSet(cachedManagedRules)
	managedRuleByID         = buildManagedRuleMap(cachedManagedRules)
	nullJSONBytes           = []byte("null")
	observeOverlayBytes     = []byte(`{"mode":"observe"}`)
	denyOverlayBytes        = []byte(`{"mode":"deny"}`)
	canonicalCategoriesList = []string{
		"sqli", "xss", "rce", "lfi", "ssrf",
		"xxe", "ssti", "sensitive_file", "scanner_ua", "protocol_anomaly",
	}
)

// ManagedRule represents one built-in rule parsed from the 12-column TSV `rules/managed.rules`.
type ManagedRule struct {
	ID         string   `json:"id"`
	Group      string   `json:"group"`
	Category   string   `json:"category"`
	Score      int      `json:"score"`
	MinProfile string   `json:"min_profile"`
	Targets    []string `json:"targets"`
	Target     string   `json:"target"` // first target for v0.2.4 UI compatibility
	View       string   `json:"view"`
	MatchKind  string   `json:"match_kind"`
	Pattern    string   `json:"pattern"`
	Needle     string   `json:"needle"` // pattern alias for v0.2.4 UI compatibility
	NameZH     string   `json:"name_zh"`
	NameEN     string   `json:"name_en"`
	DescZH     string   `json:"desc_zh"`
	DescEN     string   `json:"desc_en"`
}

// ManagedRuleView projects a ManagedRule with its effective status under the active config.
type ManagedRuleView struct {
	ManagedRule
	EffectiveMode    string `json:"effective_mode"`
	EffectiveScore   int    `json:"effective_score"`
	EffectiveEnabled bool   `json:"effective_enabled"`
	OverrideMode     string `json:"override_mode,omitempty"`
	OverrideScore    int    `json:"override_score,omitempty"`
	GroupOverride    string `json:"group_override,omitempty"`
}

// RuleOverride configures per-rule or per-group override settings matching `config_json.rs`.
type RuleOverride struct {
	Mode  string `json:"mode,omitempty"`
	Score int    `json:"score,omitempty"`
}

func (o RuleOverride) EffectiveMode() string {
	if o.Mode == "" {
		return overrideInherit
	}
	return o.Mode
}

func (o *RuleOverride) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 || bytes.Equal(trimmed, nullJSONBytes) {
		*o = RuleOverride{}
		return nil
	}
	if trimmed[0] == '"' {
		var raw string
		if err := json.Unmarshal(trimmed, &raw); err != nil {
			return err
		}
		mode, ok := normalizeOverrideMode(raw)
		if !ok {
			return fmt.Errorf("%w: invalid override mode %q", ErrInvalidConfig, raw)
		}
		*o = RuleOverride{Mode: mode}
		return nil
	}
	var rawObj struct {
		Mode    *string `json:"mode"`
		Enabled *bool   `json:"enabled"`
		Score   *int    `json:"score"`
	}
	dec := json.NewDecoder(bytes.NewReader(trimmed))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&rawObj); err != nil {
		return fmt.Errorf("%w: %v", ErrInvalidConfig, err)
	}
	if dec.More() {
		return fmt.Errorf("%w: trailing override tokens", ErrInvalidConfig)
	}
	var mode string
	if rawObj.Mode != nil {
		m, ok := normalizeOverrideMode(*rawObj.Mode)
		if !ok {
			return fmt.Errorf("%w: invalid override mode %q", ErrInvalidConfig, *rawObj.Mode)
		}
		mode = m
	}
	score := 0
	if rawObj.Score != nil {
		if *rawObj.Score < 1 || *rawObj.Score > 10 {
			return fmt.Errorf("%w: override score must be within 1..10", ErrInvalidConfig)
		}
		score = *rawObj.Score
	}
	switch {
	case rawObj.Enabled != nil && !*rawObj.Enabled:
		mode = overrideOff
	case mode != "":
		// explicit mode wins when enabled is nil or true
	case rawObj.Enabled != nil && *rawObj.Enabled:
		mode = overrideDeny
	case score > 0:
		mode = overrideInherit
	default:
		return fmt.Errorf("%w: override must specify mode, enabled, or score", ErrInvalidConfig)
	}
	*o = RuleOverride{Mode: mode, Score: score}
	return nil
}

func (o RuleOverride) MarshalJSON() ([]byte, error) {
	type wire struct {
		Mode  string `json:"mode,omitempty"`
		Score int    `json:"score,omitempty"`
	}
	w := wire{Score: o.Score}
	if o.Mode != "" && o.Mode != overrideInherit {
		w.Mode = o.Mode
	}
	return json.Marshal(w)
}

// GroupOverride configures a category-level override (no score field, matching Rust `parse_override_value(false)`).
type GroupOverride struct {
	Mode string `json:"mode"`
}

func (g GroupOverride) EffectiveMode() string {
	if g.Mode == "" {
		return overrideInherit
	}
	return g.Mode
}

func (g *GroupOverride) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 || bytes.Equal(trimmed, nullJSONBytes) {
		*g = GroupOverride{}
		return nil
	}
	if trimmed[0] == '"' {
		var raw string
		if err := json.Unmarshal(trimmed, &raw); err != nil {
			return err
		}
		mode, ok := normalizeOverrideMode(raw)
		if !ok {
			return fmt.Errorf("%w: invalid group override mode %q", ErrInvalidConfig, raw)
		}
		*g = GroupOverride{Mode: mode}
		return nil
	}
	var rawObj struct {
		Mode    *string `json:"mode"`
		Enabled *bool   `json:"enabled"`
	}
	dec := json.NewDecoder(bytes.NewReader(trimmed))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&rawObj); err != nil {
		return fmt.Errorf("%w: %v", ErrInvalidConfig, err)
	}
	if dec.More() {
		return fmt.Errorf("%w: trailing group override tokens", ErrInvalidConfig)
	}
	var mode string
	if rawObj.Mode != nil {
		m, ok := normalizeOverrideMode(*rawObj.Mode)
		if !ok {
			return fmt.Errorf("%w: invalid group override mode %q", ErrInvalidConfig, *rawObj.Mode)
		}
		mode = m
	}
	switch {
	case rawObj.Enabled != nil && !*rawObj.Enabled:
		mode = overrideOff
	case mode != "":
	case rawObj.Enabled != nil && *rawObj.Enabled:
		mode = overrideDeny
	default:
		return fmt.Errorf("%w: group override requires mode or enabled", ErrInvalidConfig)
	}
	*g = GroupOverride{Mode: mode}
	return nil
}

func (g GroupOverride) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		Mode string `json:"mode"`
	}{Mode: g.EffectiveMode()})
}

// RuleCondition represents one predicate inside a multi-condition custom rule.
type RuleCondition struct {
	Field      string `json:"field"`
	Operator   string `json:"operator"`
	HeaderName string `json:"header_name,omitempty"`
	Value      string `json:"value"`
	Negate     bool   `json:"negate,omitempty"`
	Raw        bool   `json:"raw,omitempty"`
}

func (c *RuleCondition) UnmarshalJSON(data []byte) error {
	var raw struct {
		Field      string          `json:"field"`
		Target     string          `json:"target"`
		Operator   string          `json:"operator"`
		Op         string          `json:"op"`
		HeaderName string          `json:"header_name"`
		Value      json.RawMessage `json:"value"`
		Negate     bool            `json:"negate"`
		Raw        *bool           `json:"raw"`
		RawView    *bool           `json:"raw_view"`
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&raw); err != nil {
		return fmt.Errorf("%w: %v", ErrInvalidRule, err)
	}
	if raw.Field != "" && raw.Target != "" {
		return fmt.Errorf("%w: duplicate field/target", ErrInvalidRule)
	}
	if raw.Operator != "" && raw.Op != "" {
		return fmt.Errorf("%w: duplicate operator/op", ErrInvalidRule)
	}
	if raw.Raw != nil && raw.RawView != nil {
		return fmt.Errorf("%w: duplicate raw/raw_view", ErrInvalidRule)
	}
	field := raw.Field
	if field == "" {
		field = raw.Target
	}
	op := raw.Operator
	if op == "" {
		op = raw.Op
	}
	rawFlag := false
	if raw.Raw != nil {
		rawFlag = *raw.Raw
	} else if raw.RawView != nil {
		rawFlag = *raw.RawView
	}
	valTrimmed := bytes.TrimSpace(raw.Value)
	var valStr string
	if len(valTrimmed) > 0 && !bytes.Equal(valTrimmed, nullJSONBytes) {
		if valTrimmed[0] == '"' {
			if err := json.Unmarshal(valTrimmed, &valStr); err != nil {
				return fmt.Errorf("%w: invalid condition value", ErrInvalidRule)
			}
		} else {
			var n int64
			if err := json.Unmarshal(valTrimmed, &n); err != nil {
				return fmt.Errorf("%w: invalid condition numeric value", ErrInvalidRule)
			}
			valStr = strconv.FormatInt(n, 10)
		}
	}
	*c = RuleCondition{
		Field:      normalizeCondField(field),
		Operator:   normalizeCondOp(op),
		HeaderName: strings.ToLower(strings.TrimSpace(raw.HeaderName)),
		Value:      valStr,
		Negate:     raw.Negate,
		Raw:        rawFlag,
	}
	return nil
}

// CustomRule supports both v0.2.4 legacy `{id, target, needle}` and v0.3.0 multi-condition rules.
type CustomRule struct {
	ID          string          `json:"id"`
	Name        string          `json:"name,omitempty"`
	Description string          `json:"description,omitempty"`
	Target      string          `json:"target,omitempty"`
	Needle      string          `json:"needle,omitempty"`
	Logic       string          `json:"logic,omitempty"`
	Action      string          `json:"action,omitempty"`
	Score       int             `json:"score,omitempty"`
	Enabled     *bool           `json:"enabled,omitempty"`
	Priority    int             `json:"priority,omitempty"`
	SkipGroups  []string        `json:"skip_groups,omitempty"`
	SkipRuleID  string          `json:"skip_rule_id,omitempty"`
	Conditions  []RuleCondition `json:"conditions,omitempty"`
}

func (r CustomRule) IsEnabled() bool {
	return r.Enabled == nil || *r.Enabled
}

func (r CustomRule) EffectiveLogic() string {
	switch strings.ToLower(strings.TrimSpace(r.Logic)) {
	case "any", "or":
		return "any"
	default:
		return "all"
	}
}

func (r CustomRule) EffectiveAction() string {
	switch strings.ToLower(strings.TrimSpace(r.Action)) {
	case "observe":
		return "observe"
	case "allow_skip", "allow":
		return "allow_skip"
	case "score":
		return "score"
	default:
		return "deny"
	}
}

func (r CustomRule) EffectiveConditions() []RuleCondition {
	if len(r.Conditions) > 0 {
		return r.Conditions
	}
	if r.Target != "" && r.Needle != "" {
		return []RuleCondition{{
			Field:    normalizeCondField(r.Target),
			Operator: "contains",
			Value:    r.Needle,
		}}
	}
	return nil
}

func (r *CustomRule) UnmarshalJSON(data []byte) error {
	type alias struct {
		ID          string          `json:"id"`
		Name        string          `json:"name,omitempty"`
		Description string          `json:"description,omitempty"`
		Note        string          `json:"note,omitempty"`
		Target      string          `json:"target,omitempty"`
		Needle      string          `json:"needle,omitempty"`
		Logic       string          `json:"logic,omitempty"`
		Action      string          `json:"action,omitempty"`
		Score       int             `json:"score,omitempty"`
		Enabled     *bool           `json:"enabled,omitempty"`
		Priority    int             `json:"priority,omitempty"`
		SkipGroups  []string        `json:"skip_groups,omitempty"`
		SkipRuleID  string          `json:"skip_rule_id,omitempty"`
		Conditions  []RuleCondition `json:"conditions,omitempty"`
	}
	var raw alias
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&raw); err != nil {
		return fmt.Errorf("%w: %v", ErrInvalidRule, err)
	}
	if raw.Description != "" && raw.Note != "" {
		return fmt.Errorf("%w: duplicate description/note", ErrInvalidRule)
	}
	desc := raw.Description
	if desc == "" {
		desc = raw.Note
	}
	*r = CustomRule{
		ID:          raw.ID,
		Name:        raw.Name,
		Description: desc,
		Target:      raw.Target,
		Needle:      raw.Needle,
		Logic:       raw.Logic,
		Action:      raw.Action,
		Score:       raw.Score,
		Enabled:     raw.Enabled,
		Priority:    raw.Priority,
		SkipGroups:  raw.SkipGroups,
		SkipRuleID:  raw.SkipRuleID,
		Conditions:  raw.Conditions,
	}
	return nil
}

func (r CustomRule) canonicalize() CustomRule {
	out := r
	if out.Logic != "" {
		out.Logic = out.EffectiveLogic()
	}
	if out.Action != "" {
		out.Action = out.EffectiveAction()
	}
	if len(out.SkipGroups) > 0 {
		norm := make([]string, 0, len(out.SkipGroups))
		for _, g := range out.SkipGroups {
			if c, ok := normalizeCategory(g); ok {
				norm = append(norm, c)
			} else {
				norm = append(norm, g)
			}
		}
		out.SkipGroups = norm
	}
	if len(out.Conditions) > 0 {
		conds := make([]RuleCondition, len(out.Conditions))
		for i, c := range out.Conditions {
			c.Field = normalizeCondField(c.Field)
			c.Operator = normalizeCondOp(c.Operator)
			if c.HeaderName != "" {
				c.HeaderName = strings.ToLower(strings.TrimSpace(c.HeaderName))
			}
			if c.Operator == "gt" || c.Operator == "lt" {
				if n, err := strconv.ParseInt(strings.TrimSpace(c.Value), 10, 64); err == nil && n != math.MinInt64 {
					c.Value = strconv.FormatInt(n, 10)
				}
			}
			conds[i] = c
		}
		out.Conditions = conds
	} else if out.Target != "" {
		out.Target = normalizeCondField(out.Target)
	}
	return out
}

// Exclusion supports both v0.2.4 `{rule_id, path_prefix}` and v0.3.0 multi-dimensional exclusions.
type Exclusion struct {
	ID         string `json:"id,omitempty"`
	RuleID     string `json:"rule_id,omitempty"`
	RuleGroup  string `json:"rule_group,omitempty"`
	Path       string `json:"path,omitempty"`
	PathPrefix string `json:"path_prefix,omitempty"`
	Method     string `json:"method,omitempty"`
	EntryID    string `json:"entry_id,omitempty"`
	Host       string `json:"host,omitempty"`
	Enabled    *bool  `json:"enabled,omitempty"`
}

func (e Exclusion) IsEnabled() bool {
	return e.Enabled == nil || *e.Enabled
}

func (e Exclusion) canonicalize() Exclusion {
	out := e
	if out.RuleGroup != "" && out.RuleGroup != "*" {
		if norm, ok := normalizeCategory(out.RuleGroup); ok {
			out.RuleGroup = norm
		}
	}
	if out.Method != "" && out.Method != "*" {
		out.Method = strings.ToUpper(strings.TrimSpace(out.Method))
	}
	if out.Host != "" {
		out.Host = strings.ToLower(strings.TrimSpace(out.Host))
	}
	return out
}

// RateRule configures per-source and global QPS limits with dynamic degradation and tiered bans.
type RateRule struct {
	ID              string   `json:"id"`
	PathPrefix      string   `json:"path_prefix,omitempty"`
	EntryID         string   `json:"entry_id,omitempty"`
	Method          string   `json:"method,omitempty"`
	Methods         []string `json:"methods,omitempty"`
	Enabled         *bool    `json:"enabled,omitempty"`
	Action          string   `json:"action,omitempty"`
	QPS             uint32   `json:"qps,omitempty"`
	Burst           uint32   `json:"burst,omitempty"`
	GlobalQPS       uint32   `json:"global_qps,omitempty"`
	GlobalBurst     uint32   `json:"global_burst,omitempty"`
	PenaltyFactor   uint16   `json:"penalty_factor,omitempty"`
	BanDurationsSec []uint32 `json:"ban_durations_sec,omitempty"`
}

func (r RateRule) IsEnabled() bool {
	return r.Enabled == nil || *r.Enabled
}

func (r RateRule) EffectiveAction() string {
	if strings.EqualFold(strings.TrimSpace(r.Action), "observe") {
		return "observe"
	}
	return "deny"
}

func (r RateRule) canonicalize() RateRule {
	out := r
	if len(out.Methods) > 0 {
		out.Method = ""
		methods := make([]string, len(out.Methods))
		for i, m := range out.Methods {
			methods[i] = strings.ToUpper(strings.TrimSpace(m))
		}
		out.Methods = methods
	} else if out.Method != "" && out.Method != "*" {
		out.Method = strings.ToUpper(strings.TrimSpace(out.Method))
	}
	if out.Action != "" {
		out.Action = out.EffectiveAction()
	}
	return out
}

// AdaptiveBanConfig configures violation/score-driven temporary bans.
type AdaptiveBanConfig struct {
	Enabled            bool     `json:"enabled"`
	WindowSec          uint32   `json:"window_sec,omitempty"`
	ScoreThreshold     uint32   `json:"score_threshold,omitempty"`
	ViolationThreshold uint32   `json:"violation_threshold,omitempty"`
	BanDurationsSec    []uint32 `json:"ban_durations_sec,omitempty"`
	SlowdownFactor     uint16   `json:"slowdown_factor,omitempty"`
}

// BlockResponseConfig configures custom HTTP deny response status code & message.
type BlockResponseConfig struct {
	StatusCode int    `json:"status_code,omitempty"`
	Message    string `json:"message,omitempty"`
}

// Configuration is the full WAF plugin instance configuration (100% compatible with v0.2.4 & Rust config_json.rs).
type Configuration struct {
	Mode                string                   `json:"mode,omitempty"`
	DefaultMode         string                   `json:"default_mode,omitempty"`
	Profile             string                   `json:"profile,omitempty"`
	AnomalyThreshold    int                      `json:"anomaly_threshold,omitempty"`
	BodyInspectMaxBytes int                      `json:"body_inspect_max_bytes,omitempty"`
	BodyTruncatedAction string                   `json:"body_truncated_action,omitempty"`
	TruncatedBodyAction string                   `json:"truncated_body_action,omitempty"`
	RuleGroupOverrides  map[string]GroupOverride `json:"rule_group_overrides,omitempty"`
	RuleOverrides       map[string]RuleOverride  `json:"rule_overrides,omitempty"`
	CustomRules         []CustomRule             `json:"custom_rules,omitempty"`
	Exclusions          []Exclusion              `json:"exclusions,omitempty"`
	RateRules           []RateRule               `json:"rate_rules,omitempty"`
	AdaptiveBan         *AdaptiveBanConfig       `json:"adaptive_ban,omitempty"`
	BlockResponse       *BlockResponseConfig     `json:"block_response,omitempty"`
}

func (config Configuration) EffectiveDefaultMode() string {
	if strings.TrimSpace(config.DefaultMode) != "" {
		return strings.TrimSpace(config.DefaultMode)
	}
	if strings.TrimSpace(config.Mode) != "" {
		return strings.TrimSpace(config.Mode)
	}
	return ModeObserve
}

func (config Configuration) EffectiveProfile() string {
	if strings.TrimSpace(config.Profile) != "" {
		return strings.TrimSpace(config.Profile)
	}
	return ProfileBalanced
}

func (config Configuration) EffectiveAnomalyThreshold() int {
	if config.AnomalyThreshold > 0 {
		return config.AnomalyThreshold
	}
	return profileDefaultThreshold(config.EffectiveProfile())
}

func (config Configuration) EffectiveBodyInspectMaxBytes() int {
	if config.BodyInspectMaxBytes > 0 {
		return config.BodyInspectMaxBytes
	}
	return DefaultBodyInspectMaxBytes
}

func (config Configuration) EffectiveTruncatedBodyAction() string {
	if strings.TrimSpace(config.BodyTruncatedAction) != "" {
		return strings.TrimSpace(config.BodyTruncatedAction)
	}
	if strings.TrimSpace(config.TruncatedBodyAction) != "" {
		return strings.TrimSpace(config.TruncatedBodyAction)
	}
	return TruncatedBodyObserveSkip
}

// canonicalizeForWire prepares a clean Configuration matching Rust `config_json.rs` without alias duplication.
func (config Configuration) canonicalizeForWire() Configuration {
	out := cloneConfiguration(config)
	mode := out.EffectiveDefaultMode()
	out.Mode = mode
	out.DefaultMode = ""
	if out.TruncatedBodyAction != "" && out.BodyTruncatedAction == "" {
		out.BodyTruncatedAction = out.TruncatedBodyAction
	}
	out.TruncatedBodyAction = ""
	if len(out.RuleGroupOverrides) > 0 {
		norm := make(map[string]GroupOverride, len(out.RuleGroupOverrides))
		for k, v := range out.RuleGroupOverrides {
			if c, ok := normalizeCategory(k); ok && v.EffectiveMode() != overrideInherit {
				norm[c] = GroupOverride{Mode: v.EffectiveMode()}
			}
		}
		out.RuleGroupOverrides = norm
	}
	if len(out.RuleOverrides) > 0 {
		norm := make(map[string]RuleOverride, len(out.RuleOverrides))
		for k, v := range out.RuleOverrides {
			if v.EffectiveMode() != overrideInherit || v.Score > 0 {
				norm[k] = v
			}
		}
		out.RuleOverrides = norm
	}
	for i := range out.CustomRules {
		out.CustomRules[i] = out.CustomRules[i].canonicalize()
	}
	for i := range out.Exclusions {
		out.Exclusions[i] = out.Exclusions[i].canonicalize()
	}
	for i := range out.RateRules {
		out.RateRules[i] = out.RateRules[i].canonicalize()
	}
	return out
}

// EntryOverlay represents a per-HTTP-entry structured overlay (up to 32 KiB JSON),
// backward-compatible with v0.2.4 `{"mode":"observe"|"deny"}`.
type EntryOverlay struct {
	Mode                string                  `json:"mode,omitempty"`
	Profile             string                  `json:"profile,omitempty"`
	AnomalyThreshold    int                     `json:"anomaly_threshold,omitempty"`
	BodyInspectMaxBytes int                     `json:"body_inspect_max_bytes,omitempty"`
	TruncatedBodyAction string                  `json:"truncated_body_action,omitempty"`
	BodyTruncatedAction string                  `json:"body_truncated_action,omitempty"`
	DisabledGroups      []string                `json:"disabled_groups,omitempty"`
	DisabledRules       []string                `json:"disabled_rules,omitempty"`
	RuleOverrides       map[string]RuleOverride `json:"rule_overrides,omitempty"`
	Exclusions          []Exclusion             `json:"exclusions,omitempty"`
	ExtraExclusions     []Exclusion             `json:"extra_exclusions,omitempty"`
	RateRules           []RateRule              `json:"rate_rules,omitempty"`
	BlockResponse       *BlockResponseConfig    `json:"block_response,omitempty"`
}

func (o EntryOverlay) EffectiveTruncatedBodyAction() string {
	if o.TruncatedBodyAction != "" {
		return o.TruncatedBodyAction
	}
	return o.BodyTruncatedAction
}

func (o EntryOverlay) EffectiveExclusions() []Exclusion {
	if len(o.Exclusions) > 0 {
		return o.Exclusions
	}
	return o.ExtraExclusions
}

func (o EntryOverlay) mergedRuleOverrides() map[string]RuleOverride {
	if len(o.RuleOverrides) == 0 && len(o.DisabledRules) == 0 {
		return nil
	}
	merged := make(map[string]RuleOverride, len(o.RuleOverrides)+len(o.DisabledRules))
	for _, id := range o.DisabledRules {
		merged[id] = RuleOverride{Mode: overrideOff}
	}
	for id, ov := range o.RuleOverrides {
		if ov.EffectiveMode() == overrideInherit && ov.Score == 0 {
			delete(merged, id)
			continue
		}
		merged[id] = ov
	}
	if len(merged) == 0 {
		return nil
	}
	return merged
}

func (o EntryOverlay) hasStructuredFields() bool {
	return o.Profile != "" ||
		o.AnomalyThreshold != 0 ||
		o.BodyInspectMaxBytes != 0 ||
		o.EffectiveTruncatedBodyAction() != "" ||
		len(o.DisabledGroups) > 0 ||
		len(o.DisabledRules) > 0 ||
		len(o.mergedRuleOverrides()) > 0 ||
		len(o.EffectiveExclusions()) > 0 ||
		len(o.RateRules) > 0 ||
		o.BlockResponse != nil
}

func exclusionPooledBytes(ex Exclusion) int {
	n := 0
	if ex.RuleID != "" && ex.RuleID != "*" {
		n += len(ex.RuleID)
	}
	rawPath := ex.Path
	if rawPath == "" {
		rawPath = ex.PathPrefix
	}
	if rawPath != "" {
		n += len(normalizeBytes([]byte(rawPath), 256, normOptPathCanonical).bytes)
	}
	n += len(ex.EntryID)
	n += len(ex.Host)
	return n
}

func rateRulePooledBytes(rr RateRule) int {
	return len(rr.ID) + len(rr.PathPrefix) + len(rr.EntryID)
}

func (o EntryOverlay) stringPoolUsage() int {
	used := 0
	if o.BlockResponse != nil {
		used += len(o.BlockResponse.Message)
	}
	for _, ex := range o.EffectiveExclusions() {
		used += exclusionPooledBytes(ex)
	}
	for _, rr := range o.RateRules {
		used += rateRulePooledBytes(rr)
	}
	return used
}

func (o EntryOverlay) IsEmpty() bool {
	return o.Mode == "" &&
		o.Profile == "" &&
		o.AnomalyThreshold == 0 &&
		o.BodyInspectMaxBytes == 0 &&
		o.TruncatedBodyAction == "" &&
		o.BodyTruncatedAction == "" &&
		len(o.DisabledGroups) == 0 &&
		len(o.DisabledRules) == 0 &&
		len(o.RuleOverrides) == 0 &&
		len(o.Exclusions) == 0 &&
		len(o.ExtraExclusions) == 0 &&
		len(o.RateRules) == 0 &&
		o.BlockResponse == nil
}

func (o EntryOverlay) Validate(cfg *Configuration) error {
	if o.Mode != "" && !validConfigMode(o.Mode) {
		return ErrInvalidMode
	}
	if o.Profile != "" && !validProfile(o.Profile) {
		return fmt.Errorf("%w: invalid overlay profile %q", ErrInvalidConfig, o.Profile)
	}
	if o.AnomalyThreshold != 0 && (o.AnomalyThreshold < 1 || o.AnomalyThreshold > 100) {
		return fmt.Errorf("%w: overlay anomaly_threshold must be within 1..100", ErrInvalidConfig)
	}
	if o.BodyInspectMaxBytes != 0 && (o.BodyInspectMaxBytes < MinBodyInspectMaxBytes || o.BodyInspectMaxBytes > MaxBodyInspectMaxBytes) {
		return fmt.Errorf("%w: overlay body_inspect_max_bytes must be within %d..%d", ErrInvalidConfig, MinBodyInspectMaxBytes, MaxBodyInspectMaxBytes)
	}
	if o.TruncatedBodyAction != "" && o.BodyTruncatedAction != "" {
		return fmt.Errorf("%w: duplicate truncated_body_action", ErrInvalidConfig)
	}
	if ta := o.EffectiveTruncatedBodyAction(); ta != "" && !validTruncatedBodyAction(ta) {
		return fmt.Errorf("%w: invalid overlay truncated_body_action %q", ErrInvalidConfig, ta)
	}
	for _, g := range o.DisabledGroups {
		if _, ok := normalizeCategory(g); !ok {
			return fmt.Errorf("%w: unknown disabled_group %q", ErrInvalidConfig, g)
		}
	}
	for _, id := range o.DisabledRules {
		if _, ok := managedRuleIDs[id]; !ok {
			return fmt.Errorf("%w: unknown disabled_rule %q", ErrInvalidConfig, id)
		}
	}
	for id, ov := range o.RuleOverrides {
		if _, ok := managedRuleIDs[id]; !ok {
			return fmt.Errorf("%w: unknown rule_override %q", ErrInvalidConfig, id)
		}
		if ov.Score != 0 && (ov.Score < 1 || ov.Score > 10) {
			return fmt.Errorf("%w: invalid rule_override score for %q", ErrInvalidConfig, id)
		}
	}
	if len(o.Exclusions) > 0 && len(o.ExtraExclusions) > 0 {
		return fmt.Errorf("%w: duplicate exclusions/extra_exclusions", ErrInvalidConfig)
	}
	excls := o.EffectiveExclusions()
	if len(excls) > MaxOverlayExclusions {
		return ErrBoundExceeded
	}
	var customIDs map[string]struct{}
	if cfg != nil && len(cfg.CustomRules) > 0 {
		customIDs = make(map[string]struct{}, len(cfg.CustomRules))
		for _, r := range cfg.CustomRules {
			customIDs[r.ID] = struct{}{}
		}
	}
	for _, ex := range excls {
		if err := ex.Validate(); err != nil {
			return err
		}
		if ex.RuleID != "" && ex.RuleID != "*" && cfg != nil && !knownRule(customIDs, ex.RuleID) {
			return ErrInvalidExclusion
		}
	}
	if len(o.RateRules) > MaxOverlayRateRules {
		return ErrBoundExceeded
	}
	seenRate := make(map[string]struct{}, len(o.RateRules))
	for _, rr := range o.RateRules {
		if err := rr.Validate(); err != nil {
			return err
		}
		if _, dup := seenRate[rr.ID]; dup {
			return ErrInvalidRateRule
		}
		seenRate[rr.ID] = struct{}{}
	}
	if o.BlockResponse != nil {
		if err := o.BlockResponse.Validate(); err != nil {
			return err
		}
	}
	if o.stringPoolUsage() > overlayPoolBytes {
		return ErrBoundExceeded
	}
	return nil
}

// MarshalHostJSON encodes an EntryOverlay into canonical JSON accepted by BOTH
// `pluginsdk.ValidateWAFPolicyOverlay` AND Rust `decode_entry_overlay` (<= 32 KiB).
func (o EntryOverlay) MarshalHostJSON() (json.RawMessage, error) {
	if o.Mode == ModeOff {
		return nil, ErrInvalidMode
	}
	if o.BodyInspectMaxBytes != 0 {
		return nil, fmt.Errorf("%w: body_inspect_max_bytes is not supported in host entry overlays", ErrInvalidConfig)
	}
	if o.stringPoolUsage() > overlayPoolBytes {
		return nil, ErrBoundExceeded
	}
	type hostWire struct {
		Mode                string                  `json:"mode,omitempty"`
		Profile             string                  `json:"profile,omitempty"`
		AnomalyThreshold    int                     `json:"anomaly_threshold,omitempty"`
		TruncatedBodyAction string                  `json:"truncated_body_action,omitempty"`
		DisabledGroups      []string                `json:"disabled_groups,omitempty"`
		RuleOverrides       map[string]RuleOverride `json:"rule_overrides,omitempty"`
		Exclusions          []Exclusion             `json:"exclusions,omitempty"`
		RateRules           []RateRule              `json:"rate_rules,omitempty"`
		BlockResponse       *BlockResponseConfig    `json:"block_response,omitempty"`
	}
	w := hostWire{
		Mode:                o.Mode,
		Profile:             o.Profile,
		AnomalyThreshold:    o.AnomalyThreshold,
		TruncatedBodyAction: o.EffectiveTruncatedBodyAction(),
		RuleOverrides:       o.mergedRuleOverrides(),
		BlockResponse:       o.BlockResponse,
	}
	if len(o.DisabledGroups) > 0 {
		groups := make([]string, 0, len(o.DisabledGroups))
		seen := make(map[string]struct{}, len(o.DisabledGroups))
		for _, g := range o.DisabledGroups {
			if norm, ok := normalizeCategory(g); ok {
				if _, dup := seen[norm]; !dup {
					seen[norm] = struct{}{}
					groups = append(groups, norm)
				}
			}
		}
		sort.Strings(groups)
		w.DisabledGroups = groups
	}
	if excls := o.EffectiveExclusions(); len(excls) > 0 {
		w.Exclusions = make([]Exclusion, len(excls))
		for i, ex := range excls {
			w.Exclusions[i] = ex.canonicalize()
		}
	}
	if len(o.RateRules) > 0 {
		w.RateRules = make([]RateRule, len(o.RateRules))
		for i, rr := range o.RateRules {
			w.RateRules[i] = rr.canonicalize()
		}
	}
	// Empty host overlay -> explicit JSON null (inherit defaults).
	if w.Mode == "" && w.Profile == "" && w.AnomalyThreshold == 0 && w.TruncatedBodyAction == "" &&
		len(w.DisabledGroups) == 0 && len(w.RuleOverrides) == 0 && len(w.Exclusions) == 0 &&
		len(w.RateRules) == 0 && w.BlockResponse == nil {
		return json.RawMessage("null"), nil
	}
	encoded, err := json.Marshal(w)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidConfig, err)
	}
	if len(encoded) > MaxOverlayJSONBytes {
		return nil, ErrBoundExceeded
	}
	if err := pluginsdk.ValidateWAFPolicyOverlay(encoded); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidConfig, err)
	}
	return encoded, nil
}

// ParseEntryOverlay decodes a standalone WAF entry overlay (<= 32 KiB) with full v0.2.4 compat.
func ParseEntryOverlay(raw json.RawMessage) (*EntryOverlay, error) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, nullJSONBytes) {
		return nil, nil
	}
	if len(trimmed) > MaxOverlayJSONBytes {
		return nil, ErrBoundExceeded
	}
	if bytes.Equal(trimmed, observeOverlayBytes) {
		return &EntryOverlay{Mode: ModeObserve}, nil
	}
	if bytes.Equal(trimmed, denyOverlayBytes) {
		return &EntryOverlay{Mode: ModeDeny}, nil
	}
	var overlay EntryOverlay
	dec := json.NewDecoder(bytes.NewReader(trimmed))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&overlay); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidConfig, err)
	}
	if dec.More() {
		return nil, fmt.Errorf("%w: trailing overlay tokens", ErrInvalidConfig)
	}
	if err := overlay.Validate(nil); err != nil {
		return nil, err
	}
	return &overlay, nil
}

type HTTPEntry struct {
	RuleRef        string        `json:"rule_ref"`
	FrontendURL    string        `json:"frontend_url"`
	Backend        string        `json:"backend,omitempty"`
	Enabled        bool          `json:"enabled"`
	Mode           string        `json:"mode"`
	Attached       bool          `json:"attached"`
	OverlayInvalid bool          `json:"overlay_invalid,omitempty"`
	Notice         string        `json:"notice,omitempty"`
	Overlay        *EntryOverlay `json:"overlay,omitempty"`
}

type SecurityEvent struct {
	EventID       string `json:"event_id,omitempty"`
	SourceAddress string `json:"source_address,omitempty"`
	Site          string `json:"site"`
	Path          string `json:"path,omitempty"`
	Method        string `json:"method,omitempty"`
	Target        string `json:"target,omitempty"`
	Category      string `json:"category,omitempty"`
	Score         uint32 `json:"score,omitempty"`
	MatchedSample string `json:"matched_sample,omitempty"`
	RequestID     string `json:"request_id,omitempty"`
	RuleID        string `json:"rule_id"`
	RuleIDs       string `json:"rule_ids,omitempty"`
	Digest        string `json:"digest"`
	Disposition   string `json:"disposition"`
	Reason        string `json:"reason,omitempty"`
	CreatedAt     string `json:"created_at,omitempty"`
	AgentID       string `json:"agent_id,omitempty"`
}

type EventQuery struct {
	AgentID     string
	Path        string
	Disposition string
	Since       string
	Until       string
	Limit       int
	Cursor      string
}

type EventPageResult struct {
	Events     []SecurityEvent
	NextCursor string
}

type EventAggregationBucket struct {
	Key   string `json:"key"`
	Count int    `json:"count"`
}

type EventAggregations struct {
	TopRules      []EventAggregationBucket `json:"top_rules"`
	TopPaths      []EventAggregationBucket `json:"top_paths"`
	TopSources    []EventAggregationBucket `json:"top_sources"`
	TopCategories []EventAggregationBucket `json:"top_categories"`
}

type ActiveBan struct {
	Key         string `json:"key"`
	Scope       string `json:"scope,omitempty"`
	Source      string `json:"source,omitempty"`
	RuleID      string `json:"rule_id,omitempty"`
	Reason      string `json:"reason,omitempty"`
	Tier        uint8  `json:"tier,omitempty"`
	Score       uint32 `json:"score,omitempty"`
	ExpiresAtMs uint64 `json:"expires_at_ms,omitempty"`
	TTLMs       uint64 `json:"ttl_ms"`
	RawValue    string `json:"raw_value,omitempty"`
}

type BanListResult struct {
	Bans      []ActiveBan `json:"bans"`
	Truncated bool        `json:"truncated,omitempty"`
}

// ParseConfiguration decodes and validates a WAF JSON configuration (v0.2.4 and v0.3.0).
func ParseConfiguration(raw []byte) (Configuration, error) {
	config := Configuration{}
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 {
		config.Mode = ModeObserve
		return config, nil
	}
	decoder := json.NewDecoder(bytes.NewReader(trimmed))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&config); err != nil {
		return Configuration{}, fmt.Errorf("%w: %v", ErrInvalidConfig, err)
	}
	if decoder.More() {
		return Configuration{}, fmt.Errorf("%w: trailing tokens", ErrInvalidConfig)
	}
	if config.BodyTruncatedAction != "" && config.TruncatedBodyAction != "" {
		return Configuration{}, fmt.Errorf("%w: duplicate body_truncated_action", ErrInvalidConfig)
	}
	if config.BodyTruncatedAction == "" && config.TruncatedBodyAction != "" {
		config.BodyTruncatedAction = config.TruncatedBodyAction
		config.TruncatedBodyAction = ""
	}
	mode := config.EffectiveDefaultMode()
	config.Mode = mode
	if err := config.Validate(); err != nil {
		return Configuration{}, err
	}
	return config, nil
}

func (config Configuration) Validate() error {
	if config.Mode != "" && !validConfigMode(config.Mode) {
		return ErrInvalidMode
	}
	if config.DefaultMode != "" && !validConfigMode(config.DefaultMode) {
		return ErrInvalidMode
	}
	if config.Profile != "" && !validProfile(config.Profile) {
		return fmt.Errorf("%w: invalid profile %q", ErrInvalidConfig, config.Profile)
	}
	if config.AnomalyThreshold != 0 && (config.AnomalyThreshold < 1 || config.AnomalyThreshold > 100) {
		return fmt.Errorf("%w: anomaly_threshold must be within 1..100", ErrInvalidConfig)
	}
	if config.BodyInspectMaxBytes != 0 && (config.BodyInspectMaxBytes < MinBodyInspectMaxBytes || config.BodyInspectMaxBytes > MaxBodyInspectMaxBytes) {
		return fmt.Errorf("%w: body_inspect_max_bytes must be within %d..%d", ErrInvalidConfig, MinBodyInspectMaxBytes, MaxBodyInspectMaxBytes)
	}
	if config.BodyTruncatedAction != "" && config.TruncatedBodyAction != "" {
		return fmt.Errorf("%w: duplicate body_truncated_action", ErrInvalidConfig)
	}
	if ta := config.EffectiveTruncatedBodyAction(); ta != "" && !validTruncatedBodyAction(ta) {
		return fmt.Errorf("%w: invalid body_truncated_action %q", ErrInvalidConfig, ta)
	}
	if len(config.CustomRules) > MaxRules || len(config.Exclusions) > MaxExclusions || len(config.RateRules) > MaxRateRules {
		return ErrBoundExceeded
	}

	if len(config.RuleGroupOverrides) > 0 {
		seenGroups := make(map[string]struct{}, len(config.RuleGroupOverrides))
		for k, v := range config.RuleGroupOverrides {
			norm, ok := normalizeCategory(k)
			if !ok {
				return fmt.Errorf("%w: unknown rule group %q", ErrInvalidConfig, k)
			}
			if _, dup := seenGroups[norm]; dup {
				return fmt.Errorf("%w: duplicate rule group %q", ErrInvalidConfig, norm)
			}
			seenGroups[norm] = struct{}{}
			if m := v.EffectiveMode(); m != overrideInherit && m != overrideDeny && m != overrideObserve && m != overrideOff {
				return fmt.Errorf("%w: invalid group override mode %q", ErrInvalidConfig, m)
			}
		}
	}

	for id, ov := range config.RuleOverrides {
		if _, ok := managedRuleIDs[id]; !ok {
			return fmt.Errorf("%w: unknown managed rule override %q", ErrInvalidConfig, id)
		}
		if ov.Score != 0 && (ov.Score < 1 || ov.Score > 10) {
			return fmt.Errorf("%w: invalid rule override score for %q", ErrInvalidConfig, id)
		}
		if m := ov.EffectiveMode(); m != overrideInherit && m != overrideDeny && m != overrideObserve && m != overrideOff {
			return fmt.Errorf("%w: invalid rule override mode %q", ErrInvalidConfig, m)
		}
	}

	var (
		seenCustom      map[string]struct{}
		totalConditions int
		totalRegexes    int
		totalRegexInsts int
		totalRegexCls   int
		totalCIDRs      int
		stringPoolUsed  int
	)
	if len(config.CustomRules) > 0 {
		seenCustom = make(map[string]struct{}, len(config.CustomRules))
		for _, rule := range config.CustomRules {
			if err := rule.Validate(); err != nil {
				return err
			}
			if _, duplicate := seenCustom[rule.ID]; duplicate {
				return ErrDuplicateRule
			}
			seenCustom[rule.ID] = struct{}{}
			stringPoolUsed += len(rule.ID) + len(rule.SkipRuleID)
			conds := rule.EffectiveConditions()
			totalConditions += len(conds)
			if totalConditions > MaxConditions {
				return ErrBoundExceeded
			}
			for _, cond := range conds {
				stringPoolUsed += len(cond.HeaderName)
				op := normalizeCondOp(cond.Operator)
				switch op {
				case "regex":
					compiled, err := compileSafeRegex([]byte(cond.Value))
					if err != nil {
						return fmt.Errorf("%w: %v", ErrInvalidRule, err)
					}
					totalRegexes++
					totalRegexInsts += len(compiled.insts)
					totalRegexCls += len(compiled.classes)
					if totalRegexes > maxPooledRegexes || totalRegexInsts > regexInstPoolCap || totalRegexCls > regexClassPoolCap {
						return ErrBoundExceeded
					}
				case "cidr":
					totalCIDRs++
					if totalCIDRs > maxCIDRs {
						return ErrBoundExceeded
					}
				case "contains", "equals", "prefix", "suffix", "glob":
					stringPoolUsed += len(cond.Value)
				}
			}
		}
		for _, rule := range config.CustomRules {
			if rule.SkipRuleID != "" && !knownRule(seenCustom, rule.SkipRuleID) {
				return fmt.Errorf("%w: unknown skip_rule_id %q", ErrInvalidRule, rule.SkipRuleID)
			}
		}
	}

	for _, exclusion := range config.Exclusions {
		if err := exclusion.Validate(); err != nil {
			return err
		}
		if exclusion.RuleID != "" && exclusion.RuleID != "*" && !knownRule(seenCustom, exclusion.RuleID) {
			return ErrInvalidExclusion
		}
		stringPoolUsed += exclusionPooledBytes(exclusion)
	}

	if len(config.RateRules) > 0 {
		seenRates := make(map[string]struct{}, len(config.RateRules))
		for _, rr := range config.RateRules {
			if err := rr.Validate(); err != nil {
				return err
			}
			if _, dup := seenRates[rr.ID]; dup {
				return fmt.Errorf("%w: duplicate rate rule id %q", ErrInvalidRateRule, rr.ID)
			}
			seenRates[rr.ID] = struct{}{}
			stringPoolUsed += rateRulePooledBytes(rr)
		}
	}

	if config.AdaptiveBan != nil {
		if err := config.AdaptiveBan.Validate(); err != nil {
			return err
		}
	}
	if config.BlockResponse != nil {
		if err := config.BlockResponse.Validate(); err != nil {
			return err
		}
		stringPoolUsed += len(config.BlockResponse.Message)
	}

	if stringPoolUsed > maxStringPoolBytes {
		return ErrBoundExceeded
	}
	wireJSON, err := json.Marshal(config.canonicalizeForWire())
	if err != nil {
		return fmt.Errorf("%w: %v", ErrInvalidConfig, err)
	}
	if len(wireJSON) > maxConfigJSONBytes {
		return ErrBoundExceeded
	}

	return nil
}

func (rule CustomRule) Validate() error {
	if !validID(rule.ID) {
		return ErrInvalidRule
	}
	if len(rule.Name) > 128 || !utf8.ValidString(rule.Name) {
		return ErrInvalidRule
	}
	if len(rule.Description) > 256 || !utf8.ValidString(rule.Description) {
		return ErrInvalidRule
	}
	if rule.Logic != "" {
		switch strings.ToLower(strings.TrimSpace(rule.Logic)) {
		case "all", "and", "any", "or":
		default:
			return ErrInvalidRule
		}
	}
	if rule.Action != "" {
		switch strings.ToLower(strings.TrimSpace(rule.Action)) {
		case "deny", "observe", "allow_skip", "allow", "score":
		default:
			return ErrInvalidRule
		}
	}
	if rule.Score != 0 && (rule.Score < 1 || rule.Score > 100) {
		return ErrInvalidRule
	}
	if rule.Priority < -10000 || rule.Priority > 10000 {
		return ErrInvalidRule
	}
	for _, g := range rule.SkipGroups {
		if _, ok := normalizeCategory(g); !ok {
			return ErrInvalidRule
		}
	}
	if rule.SkipRuleID != "" && !validID(rule.SkipRuleID) {
		return ErrInvalidRule
	}

	hasConditions := len(rule.Conditions) > 0
	hasLegacy := rule.Target != "" || rule.Needle != ""
	if hasConditions && hasLegacy {
		return ErrInvalidRule
	}
	if !hasConditions {
		if !validCondField(rule.Target) {
			return ErrInvalidRule
		}
		if !boundedLiteral(rule.Needle, 2, 256) {
			return ErrInvalidRule
		}
		return nil
	}
	if len(rule.Conditions) > MaxConditionsPerRule {
		return ErrInvalidRule
	}
	for _, cond := range rule.Conditions {
		if err := cond.Validate(); err != nil {
			return err
		}
	}
	return nil
}

func (cond RuleCondition) Validate() error {
	field := normalizeCondField(cond.Field)
	if !validCondField(field) {
		return ErrInvalidRule
	}
	op := normalizeCondOp(cond.Operator)
	if !validCondOp(op) {
		return ErrInvalidRule
	}
	if field == "header" {
		if !boundedASCII(cond.HeaderName, 1, 64) {
			return ErrInvalidRule
		}
	} else if cond.HeaderName != "" && !boundedASCII(cond.HeaderName, 1, 64) {
		return ErrInvalidRule
	}
	if len(cond.Value) > 512 || !utf8.ValidString(cond.Value) {
		return ErrInvalidRule
	}
	switch op {
	case "gt", "lt":
		n, err := strconv.ParseInt(strings.TrimSpace(cond.Value), 10, 64)
		if err != nil || n == math.MinInt64 {
			return fmt.Errorf("%w: numeric operator %s requires integer value", ErrInvalidRule, op)
		}
	case "cidr":
		if field != "ip" {
			return fmt.Errorf("%w: cidr operator only applies to ip field", ErrInvalidRule)
		}
		if _, err := parseCIDRPrefix(cond.Value); err != nil {
			return fmt.Errorf("%w: invalid cidr %q", ErrInvalidRule, cond.Value)
		}
	case "regex":
		if err := ValidateSafeRegex(cond.Value); err != nil {
			return fmt.Errorf("%w: %v", ErrInvalidRule, err)
		}
	default:
		if len(cond.Value) == 0 {
			return ErrInvalidRule
		}
	}
	return nil
}

func (exclusion Exclusion) Validate() error {
	if exclusion.ID != "" && !boundedASCII(exclusion.ID, 1, 48) {
		return ErrInvalidExclusion
	}
	if exclusion.Path != "" && exclusion.PathPrefix != "" {
		return ErrInvalidExclusion
	}
	if exclusion.RuleID != "" && exclusion.RuleID != "*" && !validID(exclusion.RuleID) {
		return ErrInvalidExclusion
	}
	if exclusion.RuleGroup != "" && exclusion.RuleGroup != "*" {
		if _, ok := normalizeCategory(exclusion.RuleGroup); !ok {
			return ErrInvalidExclusion
		}
	}
	if exclusion.Path != "" {
		if !strings.HasPrefix(exclusion.Path, "/") || !boundedLiteral(exclusion.Path, 1, 256) {
			return ErrInvalidExclusion
		}
	}
	if exclusion.PathPrefix != "" {
		if !strings.HasPrefix(exclusion.PathPrefix, "/") || !boundedLiteral(exclusion.PathPrefix, 1, 256) {
			return ErrInvalidExclusion
		}
	}
	if exclusion.Method != "" && !boundedASCII(exclusion.Method, 1, 16) {
		return ErrInvalidExclusion
	}
	if exclusion.EntryID != "" && !boundedASCII(exclusion.EntryID, 1, 64) {
		return ErrInvalidExclusion
	}
	if exclusion.Host != "" && !boundedASCII(exclusion.Host, 1, 128) {
		return ErrInvalidExclusion
	}
	if exclusion.RuleID == "" && exclusion.RuleGroup == "" &&
		exclusion.Path == "" && exclusion.PathPrefix == "" &&
		exclusion.Method == "" && exclusion.EntryID == "" && exclusion.Host == "" {
		return ErrInvalidExclusion
	}
	return nil
}

func (r RateRule) Validate() error {
	if !validID(r.ID) {
		return ErrInvalidRateRule
	}
	if r.PathPrefix != "" && (!strings.HasPrefix(r.PathPrefix, "/") || !boundedLiteral(r.PathPrefix, 1, 256)) {
		return ErrInvalidRateRule
	}
	if r.EntryID != "" && !boundedASCII(r.EntryID, 1, 64) {
		return ErrInvalidRateRule
	}
	if r.Method != "" && len(r.Methods) > 0 {
		return ErrInvalidRateRule
	}
	if r.Method != "" && !boundedASCII(r.Method, 1, 16) {
		return ErrInvalidRateRule
	}
	for _, m := range r.Methods {
		if !boundedASCII(m, 1, 16) {
			return ErrInvalidRateRule
		}
	}
	if r.Action != "" && r.Action != ModeDeny && r.Action != ModeObserve {
		return ErrInvalidRateRule
	}
	if r.QPS == 0 && r.GlobalQPS == 0 {
		return ErrInvalidRateRule
	}
	if r.PenaltyFactor > 1000 {
		return ErrInvalidRateRule
	}
	if err := validateBanDurations(r.BanDurationsSec); err != nil {
		return ErrInvalidRateRule
	}
	return nil
}

func (a AdaptiveBanConfig) Validate() error {
	if a.WindowSec > 86400 {
		return fmt.Errorf("%w: adaptive_ban window_sec exceeds 86400", ErrInvalidConfig)
	}
	if a.SlowdownFactor > 1000 {
		return fmt.Errorf("%w: adaptive_ban slowdown_factor exceeds 1000", ErrInvalidConfig)
	}
	if err := validateBanDurations(a.BanDurationsSec); err != nil {
		return fmt.Errorf("%w: %v", ErrInvalidConfig, err)
	}
	return nil
}

func (b BlockResponseConfig) Validate() error {
	if b.StatusCode != 0 {
		switch b.StatusCode {
		case 400, 403, 406, 429, 451:
		default:
			return fmt.Errorf("%w: unsupported block status_code %d", ErrInvalidConfig, b.StatusCode)
		}
	}
	if len(b.Message) > 256 || !utf8.ValidString(b.Message) {
		return fmt.Errorf("%w: block_response message invalid or exceeds 256 bytes", ErrInvalidConfig)
	}
	for i := 0; i < len(b.Message); i++ {
		if b.Message[i] < 0x20 && b.Message[i] != '\t' {
			return fmt.Errorf("%w: block_response message contains control character", ErrInvalidConfig)
		}
	}
	return nil
}

func validateBanDurations(tiers []uint32) error {
	if len(tiers) > 4 {
		return errors.New("at most 4 ban_durations_sec tiers allowed")
	}
	for _, sec := range tiers {
		if sec == 0 || sec > 86400*7 {
			return errors.New("ban_durations_sec tier must be within 1..604800")
		}
	}
	return nil
}

func validID(value string) bool {
	if value == "" || len(value) > 48 {
		return false
	}
	if value[0] < 'a' || value[0] > 'z' {
		return false
	}
	for i := 0; i < len(value); i++ {
		b := value[i]
		if (b < 'a' || b > 'z') && (b < '0' || b > '9') && b != '-' {
			return false
		}
	}
	return true
}

func knownRule(customIDs map[string]struct{}, ruleID string) bool {
	if _, ok := managedRuleIDs[ruleID]; ok {
		return true
	}
	_, ok := customIDs[ruleID]
	return ok
}

func parseManagedRules(source string) []ManagedRule {
	var rules []ManagedRule
	seen := make(map[string]struct{})
	for lineNum, rawLine := range strings.Split(source, "\n") {
		trimmed := strings.TrimSpace(rawLine)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		fields := strings.Split(rawLine, "\t")
		if len(fields) != 12 {
			panic(fmt.Sprintf("plugins/waf: managed.rules line %d must have 12 tab-separated fields, got %d", lineNum+1, len(fields)))
		}
		for i := range fields {
			fields[i] = strings.TrimSpace(fields[i])
		}
		id := fields[0]
		if !validID(id) {
			panic(fmt.Sprintf("plugins/waf: invalid managed rule id %q at line %d", id, lineNum+1))
		}
		if _, dup := seen[id]; dup {
			panic(fmt.Sprintf("plugins/waf: duplicate managed rule id %q", id))
		}
		seen[id] = struct{}{}

		category, ok := normalizeCategory(fields[1])
		if !ok {
			panic(fmt.Sprintf("plugins/waf: unknown category %q at line %d", fields[1], lineNum+1))
		}
		score, err := strconv.Atoi(fields[2])
		if err != nil || score < 1 || score > 10 {
			panic(fmt.Sprintf("plugins/waf: invalid score %q at line %d", fields[2], lineNum+1))
		}
		minProfile := fields[3]
		if !validProfile(minProfile) {
			panic(fmt.Sprintf("plugins/waf: invalid min_profile %q at line %d", minProfile, lineNum+1))
		}
		rawTargets := strings.Split(fields[4], ",")
		targets := make([]string, 0, len(rawTargets))
		for _, t := range rawTargets {
			t = strings.TrimSpace(t)
			switch t {
			case "path", "query", "headers", "body", "method":
				targets = append(targets, t)
			default:
				panic(fmt.Sprintf("plugins/waf: unknown target %q at line %d", t, lineNum+1))
			}
		}
		if len(targets) == 0 {
			panic(fmt.Sprintf("plugins/waf: empty targets for %q", id))
		}
		view := fields[5]
		switch view {
		case "norm", "raw", "canon", "both":
		default:
			panic(fmt.Sprintf("plugins/waf: unknown view %q at line %d", view, lineNum+1))
		}
		matchKind := fields[6]
		switch matchKind {
		case "lit", "tokens", "regex":
		default:
			panic(fmt.Sprintf("plugins/waf: unknown match_kind %q at line %d", matchKind, lineNum+1))
		}
		pattern := fields[7]
		if len(pattern) < 2 {
			panic(fmt.Sprintf("plugins/waf: pattern too short for %q", id))
		}
		for col := 8; col < 12; col++ {
			if fields[col] == "" {
				panic(fmt.Sprintf("plugins/waf: missing metadata column %d for %q", col, id))
			}
		}
		rules = append(rules, ManagedRule{
			ID:         id,
			Group:      category,
			Category:   category,
			Score:      score,
			MinProfile: minProfile,
			Targets:    targets,
			Target:     targets[0],
			View:       view,
			MatchKind:  matchKind,
			Pattern:    pattern,
			Needle:     pattern,
			NameZH:     fields[8],
			NameEN:     fields[9],
			DescZH:     fields[10],
			DescEN:     fields[11],
		})
	}
	if len(rules) == 0 {
		panic("plugins/waf: managed.rules produced no rules")
	}
	sort.Slice(rules, func(i, j int) bool {
		return rules[i].ID < rules[j].ID
	})
	return rules
}

func buildManagedRuleIDSet(rules []ManagedRule) map[string]struct{} {
	ids := make(map[string]struct{}, len(rules))
	for _, r := range rules {
		ids[r.ID] = struct{}{}
	}
	return ids
}

func buildManagedRuleMap(rules []ManagedRule) map[string]ManagedRule {
	m := make(map[string]ManagedRule, len(rules))
	for _, r := range rules {
		m[r.ID] = r
	}
	return m
}

func normalizeCategory(raw string) (string, bool) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "sqli":
		return "sqli", true
	case "xss":
		return "xss", true
	case "rce":
		return "rce", true
	case "lfi", "path-traversal", "path_traversal":
		return "lfi", true
	case "ssrf":
		return "ssrf", true
	case "xxe":
		return "xxe", true
	case "ssti":
		return "ssti", true
	case "sensitive_file", "sensitive-file":
		return "sensitive_file", true
	case "scanner_ua", "scanner-ua":
		return "scanner_ua", true
	case "protocol_anomaly", "protocol-anomaly":
		return "protocol_anomaly", true
	default:
		return "", false
	}
}

func normalizeOverrideMode(raw string) (string, bool) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "inherit":
		return overrideInherit, true
	case "deny", "enabled":
		return overrideDeny, true
	case "observe":
		return overrideObserve, true
	case "off", "disabled":
		return overrideOff, true
	default:
		return "", false
	}
}

func normalizeCondField(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "path":
		return "path"
	case "query":
		return "query"
	case "uri":
		return "uri"
	case "headers":
		return "headers"
	case "header":
		return "header"
	case "cookie":
		return "cookie"
	case "user_agent", "user-agent", "ua":
		return "user_agent"
	case "body":
		return "body"
	case "method":
		return "method"
	case "host":
		return "host"
	case "ip", "source_ip":
		return "ip"
	default:
		return strings.ToLower(strings.TrimSpace(raw))
	}
}

func validCondField(field string) bool {
	switch normalizeCondField(field) {
	case "path", "query", "uri", "headers", "header", "cookie", "user_agent", "body", "method", "host", "ip":
		return true
	default:
		return false
	}
}

func normalizeCondOp(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "contains":
		return "contains"
	case "equals", "exact":
		return "equals"
	case "prefix":
		return "prefix"
	case "suffix":
		return "suffix"
	case "glob":
		return "glob"
	case "regex":
		return "regex"
	case "cidr":
		return "cidr"
	case "gt":
		return "gt"
	case "lt":
		return "lt"
	default:
		return strings.ToLower(strings.TrimSpace(raw))
	}
}

func validCondOp(op string) bool {
	switch normalizeCondOp(op) {
	case "contains", "equals", "prefix", "suffix", "glob", "regex", "cidr", "gt", "lt":
		return true
	default:
		return false
	}
}

func validMode(value string) bool {
	return value == ModeObserve || value == ModeDeny
}

func validConfigMode(value string) bool {
	return value == ModeObserve || value == ModeDeny || value == ModeOff
}

func validProfile(value string) bool {
	return value == ProfileRelaxed || value == ProfileBalanced || value == ProfileStrict
}

func validTruncatedBodyAction(value string) bool {
	return value == TruncatedBodyAllowSilent || value == TruncatedBodyObserveSkip || value == TruncatedBodyDeny
}

func profileRank(profile string) int {
	switch profile {
	case ProfileRelaxed:
		return 0
	case ProfileStrict:
		return 2
	default:
		return 1
	}
}

func profileDefaultThreshold(profile string) int {
	switch profile {
	case ProfileRelaxed:
		return 8
	case ProfileStrict:
		return 3
	default:
		return 5
	}
}

func profileAllowsRule(activeProfile, minProfile string) bool {
	return profileRank(minProfile) <= profileRank(activeProfile)
}

func validAgentID(value string) bool {
	return pluginsdk.ValidatePolicyIdentity(value) == nil
}

func boundedLiteral(value string, minimum, maximum int) bool {
	if len(value) < minimum || len(value) > maximum {
		return false
	}
	for i := 0; i < len(value); i++ {
		b := value[i]
		if (b < 0x20 || b > 0x7e) && b != '\t' && b != '\v' && b != '\f' {
			return false
		}
	}
	return true
}

func boundedASCII(value string, minimum, maximum int) bool {
	if len(value) < minimum || len(value) > maximum {
		return false
	}
	for i := 0; i < len(value); i++ {
		if value[i] < 0x20 || value[i] > 0x7e {
			return false
		}
	}
	return true
}

func overlayKey(agentID, ruleRef string) string {
	return strings.TrimSpace(agentID) + "/" + strings.TrimSpace(ruleRef)
}

func parseOverlayMode(overlay json.RawMessage) (string, bool) {
	trimmed := bytes.TrimSpace(overlay)
	if len(trimmed) == 0 || bytes.Equal(trimmed, nullJSONBytes) {
		return "", true
	}
	if bytes.Equal(trimmed, observeOverlayBytes) {
		return ModeObserve, true
	}
	if bytes.Equal(trimmed, denyOverlayBytes) {
		return ModeDeny, true
	}
	parsed, err := ParseEntryOverlay(trimmed)
	if err != nil {
		return "", false
	}
	if parsed == nil {
		return "", true
	}
	if parsed.Mode != "" && !validMode(parsed.Mode) {
		return "", false
	}
	return parsed.Mode, true
}

func cloneBoolPtr(v *bool) *bool {
	if v == nil {
		return nil
	}
	c := *v
	return &c
}

func cloneCustomRule(r CustomRule) CustomRule {
	cloned := r
	cloned.Enabled = cloneBoolPtr(r.Enabled)
	if len(r.SkipGroups) > 0 {
		cloned.SkipGroups = append([]string(nil), r.SkipGroups...)
	}
	if len(r.Conditions) > 0 {
		cloned.Conditions = append([]RuleCondition(nil), r.Conditions...)
	}
	return cloned
}

func cloneExclusion(e Exclusion) Exclusion {
	cloned := e
	cloned.Enabled = cloneBoolPtr(e.Enabled)
	return cloned
}

func cloneRateRule(r RateRule) RateRule {
	cloned := r
	cloned.Enabled = cloneBoolPtr(r.Enabled)
	if len(r.Methods) > 0 {
		cloned.Methods = append([]string(nil), r.Methods...)
	}
	if len(r.BanDurationsSec) > 0 {
		cloned.BanDurationsSec = append([]uint32(nil), r.BanDurationsSec...)
	}
	return cloned
}

func cloneEntryOverlay(o *EntryOverlay) *EntryOverlay {
	if o == nil {
		return nil
	}
	cloned := *o
	if len(o.DisabledGroups) > 0 {
		cloned.DisabledGroups = append([]string(nil), o.DisabledGroups...)
	}
	if len(o.DisabledRules) > 0 {
		cloned.DisabledRules = append([]string(nil), o.DisabledRules...)
	}
	if len(o.RuleOverrides) > 0 {
		cloned.RuleOverrides = make(map[string]RuleOverride, len(o.RuleOverrides))
		for k, v := range o.RuleOverrides {
			cloned.RuleOverrides[k] = v
		}
	}
	if len(o.Exclusions) > 0 {
		cloned.Exclusions = make([]Exclusion, len(o.Exclusions))
		for i, ex := range o.Exclusions {
			cloned.Exclusions[i] = cloneExclusion(ex)
		}
	}
	if len(o.ExtraExclusions) > 0 {
		cloned.ExtraExclusions = make([]Exclusion, len(o.ExtraExclusions))
		for i, ex := range o.ExtraExclusions {
			cloned.ExtraExclusions[i] = cloneExclusion(ex)
		}
	}
	if len(o.RateRules) > 0 {
		cloned.RateRules = make([]RateRule, len(o.RateRules))
		for i, rr := range o.RateRules {
			cloned.RateRules[i] = cloneRateRule(rr)
		}
	}
	if o.BlockResponse != nil {
		br := *o.BlockResponse
		cloned.BlockResponse = &br
	}
	return &cloned
}

func cloneConfiguration(config Configuration) Configuration {
	cloned := Configuration{
		Mode:                config.Mode,
		DefaultMode:         config.DefaultMode,
		Profile:             config.Profile,
		AnomalyThreshold:    config.AnomalyThreshold,
		BodyInspectMaxBytes: config.BodyInspectMaxBytes,
		BodyTruncatedAction: config.BodyTruncatedAction,
		TruncatedBodyAction: config.TruncatedBodyAction,
	}
	if len(config.RuleGroupOverrides) > 0 {
		cloned.RuleGroupOverrides = make(map[string]GroupOverride, len(config.RuleGroupOverrides))
		for k, v := range config.RuleGroupOverrides {
			cloned.RuleGroupOverrides[k] = v
		}
	}
	if len(config.RuleOverrides) > 0 {
		cloned.RuleOverrides = make(map[string]RuleOverride, len(config.RuleOverrides))
		for k, v := range config.RuleOverrides {
			cloned.RuleOverrides[k] = v
		}
	}
	if len(config.CustomRules) > 0 {
		cloned.CustomRules = make([]CustomRule, len(config.CustomRules))
		for i, r := range config.CustomRules {
			cloned.CustomRules[i] = cloneCustomRule(r)
		}
	}
	if len(config.Exclusions) > 0 {
		cloned.Exclusions = make([]Exclusion, len(config.Exclusions))
		for i, ex := range config.Exclusions {
			cloned.Exclusions[i] = cloneExclusion(ex)
		}
	}
	if len(config.RateRules) > 0 {
		cloned.RateRules = make([]RateRule, len(config.RateRules))
		for i, rr := range config.RateRules {
			cloned.RateRules[i] = cloneRateRule(rr)
		}
	}
	if config.AdaptiveBan != nil {
		ab := *config.AdaptiveBan
		if len(ab.BanDurationsSec) > 0 {
			ab.BanDurationsSec = append([]uint32(nil), ab.BanDurationsSec...)
		}
		cloned.AdaptiveBan = &ab
	}
	if config.BlockResponse != nil {
		br := *config.BlockResponse
		cloned.BlockResponse = &br
	}
	return cloned
}

func cloneOverlays(values map[string]string) map[string]string {
	if len(values) == 0 {
		return map[string]string{}
	}
	cloned := make(map[string]string, len(values))
	for key, value := range values {
		cloned[key] = value
	}
	return cloned
}

func cloneEntries(entries []HTTPEntry) []HTTPEntry {
	if entries == nil {
		return nil
	}
	cloned := make([]HTTPEntry, len(entries))
	for i, e := range entries {
		e.Overlay = cloneEntryOverlay(e.Overlay)
		cloned[i] = e
	}
	return cloned
}

func cloneEvents(events []SecurityEvent) []SecurityEvent {
	if events == nil {
		return nil
	}
	cloned := make([]SecurityEvent, len(events))
	copy(cloned, events)
	return cloned
}
