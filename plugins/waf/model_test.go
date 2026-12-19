package waf

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/santhosh-tekuri/jsonschema/v6"
)

func TestCustomRuleValidateRejectsDigitStartID(t *testing.T) {
	t.Parallel()
	conds := []RuleCondition{{Field: "path", Operator: "contains", Value: "/admin"}}
	rule := CustomRule{ID: "1admin", Conditions: conds}
	if err := rule.Validate(); !errors.Is(err, ErrInvalidRule) {
		t.Fatalf("digit-start custom id error=%v", err)
	}
	if err := (CustomRule{ID: "block-admin", Conditions: conds}).Validate(); err != nil {
		t.Fatalf("valid custom id error=%v", err)
	}
	if err := (CustomRule{ID: "no-conds"}).Validate(); !errors.Is(err, ErrInvalidRule) {
		t.Fatalf("empty conditions error=%v", err)
	}
}

func TestExclusionValidateRejectsInvalidRuleID(t *testing.T) {
	t.Parallel()
	for _, ruleID := range []string{"1admin", "BAD", "not_present", "-leading"} {
		if err := (Exclusion{RuleID: ruleID, PathPrefix: "/health"}).Validate(); !errors.Is(err, ErrInvalidExclusion) {
			t.Fatalf("rule_id %q error=%v", ruleID, err)
		}
	}
	if err := (Exclusion{}).Validate(); !errors.Is(err, ErrInvalidExclusion) {
		t.Fatalf("empty exclusion error=%v", err)
	}
	// Path-only exclusion (empty rule_id) is valid in v0.3.0 as an all-rules path exclusion.
	if err := (Exclusion{PathPrefix: "/health"}).Validate(); err != nil {
		t.Fatalf("path-only exclusion error=%v", err)
	}
	if err := (Exclusion{RuleID: "managed-path-traversal", PathPrefix: "/health"}).Validate(); err != nil {
		t.Fatalf("valid exclusion id error=%v", err)
	}
}

func TestConfigurationValidateRejectsUnknownExclusion(t *testing.T) {
	t.Parallel()
	unknown := Configuration{
		DefaultMode: ModeObserve,
		Exclusions:  []Exclusion{{RuleID: "not-present", PathPrefix: "/"}},
	}
	if err := unknown.Validate(); !errors.Is(err, ErrInvalidExclusion) {
		t.Fatalf("unknown exclusion error=%v", err)
	}
	if _, err := ParseConfiguration([]byte(`{"default_mode":"observe","exclusions":[{"rule_id":"not-present","path_prefix":"/"}]}`)); !errors.Is(err, ErrInvalidExclusion) {
		t.Fatalf("parse unknown exclusion error=%v", err)
	}
}

func TestConfigurationValidateAcceptsManagedAndCustomExclusions(t *testing.T) {
	t.Parallel()
	managed := Configuration{
		DefaultMode: ModeObserve,
		Exclusions:  []Exclusion{{RuleID: "managed-path-traversal", PathPrefix: "/health"}},
	}
	if err := managed.Validate(); err != nil {
		t.Fatalf("managed exclusion error=%v", err)
	}
	custom := Configuration{
		DefaultMode: ModeObserve,
		CustomRules: []CustomRule{{
			ID:         "block-admin",
			Conditions: []RuleCondition{{Field: "path", Operator: "contains", Value: "/admin"}},
		}},
		Exclusions: []Exclusion{{RuleID: "block-admin", PathPrefix: "/health"}},
	}
	if err := custom.Validate(); err != nil {
		t.Fatalf("custom exclusion error=%v", err)
	}
}

func TestManagedRuleIDsComeFromManagedRulesFile(t *testing.T) {
	t.Parallel()
	raw, err := os.ReadFile("rules/managed.rules")
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := managedRuleIDs["managed-path-traversal"]; !ok {
		t.Fatalf("managed ids missing managed-path-traversal: %#v", managedRuleIDs)
	}
	categories := map[string]int{}
	count := 0
	for _, line := range strings.Split(string(raw), "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		fields := strings.Split(line, "\t")
		if len(fields) != 12 {
			t.Fatalf("unparsed managed rule line %q (fields=%d)", line, len(fields))
		}
		id := strings.TrimSpace(fields[0])
		rule, known := managedRuleByID[id]
		if !known {
			t.Fatalf("managed id %q missing from parse", id)
		}
		if rule.NameZH == "" || rule.NameEN == "" || rule.DescZH == "" || rule.DescEN == "" || len(rule.Targets) == 0 {
			t.Fatalf("managed rule %q missing metadata: %+v", id, rule)
		}
		categories[rule.Category]++
		count++
	}
	if count != len(cachedManagedRules) || count < 100 {
		t.Fatalf("managed rule count=%d cached=%d", count, len(cachedManagedRules))
	}
	if len(categories) != 10 {
		t.Fatalf("expected 10 managed rule categories, got %d: %v", len(categories), categories)
	}
}

func TestConfigSchemaIDPatternRejectsDigitStart(t *testing.T) {
	t.Parallel()
	raw, err := os.ReadFile("config.schema.json")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), `^[a-z0-9][a-z0-9-]{0,31}$`) {
		t.Fatal("schema still allows digit-start ids")
	}
	var schema struct {
		Properties struct {
			CustomRules struct {
				Items struct {
					Properties struct {
						ID struct {
							Pattern string `json:"pattern"`
						} `json:"id"`
					} `json:"properties"`
				} `json:"items"`
			} `json:"custom_rules"`
			Exclusions struct {
				Items struct {
					Properties struct {
						RuleID struct {
							Pattern string `json:"pattern"`
						} `json:"rule_id"`
					} `json:"properties"`
				} `json:"items"`
			} `json:"exclusions"`
		} `json:"properties"`
	}
	if err := json.Unmarshal(raw, &schema); err != nil {
		t.Fatal(err)
	}
	wantCustom := `^[a-z][a-z0-9-]{0,47}$`
	if schema.Properties.CustomRules.Items.Properties.ID.Pattern != wantCustom {
		t.Fatalf("custom id pattern = %q", schema.Properties.CustomRules.Items.Properties.ID.Pattern)
	}
	wantExcl := `^(\*|[a-z][a-z0-9-]{0,47})$`
	if schema.Properties.Exclusions.Items.Properties.RuleID.Pattern != wantExcl {
		t.Fatalf("exclusion rule_id pattern = %q", schema.Properties.Exclusions.Items.Properties.RuleID.Pattern)
	}
	compiled := regexp.MustCompile(wantCustom)
	if compiled.MatchString("1admin") || compiled.MatchString("BAD") || compiled.MatchString("") {
		t.Fatal("schema pattern still matches digit-start or invalid ids")
	}
	if !compiled.MatchString("block-admin") || !compiled.MatchString("managed-path-traversal") {
		t.Fatal("schema pattern rejected valid ids")
	}
}

func TestConfigSchemaValidatesCanonicalConfigs(t *testing.T) {
	t.Parallel()
	schemaRaw, err := os.ReadFile("config.schema.json")
	if err != nil {
		t.Fatal(err)
	}
	doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(schemaRaw))
	if err != nil {
		t.Fatal(err)
	}
	c := jsonschema.NewCompiler()
	if err := c.AddResource("config.schema.json", doc); err != nil {
		t.Fatal(err)
	}
	compiled, err := c.Compile("config.schema.json")
	if err != nil {
		t.Fatal(err)
	}

	validSamples := map[string][]byte{
		"upgrade_032": []byte(`{
			"mode":"deny", "profile":"relaxed", "anomaly_threshold":8,
			"body_inspect_max_bytes":4096, "body_truncated_action":"allow_silent",
			"exclusions":[{"id":"example","rule_group":"sqli","path_prefix":"/example"}],
			"adaptive_ban":{"enabled":false}
		}`),
		"legacy_body_action": []byte(`{"mode":"off","truncated_body_action":"deny"}`),
		"minimal": []byte(`{
			"default_mode": "observe",
			"profile": "balanced",
			"body_inspect_max_bytes": 8192,
			"body_truncated_action": "observe_skip"
		}`),
		"canonical_full": []byte(`{
			"default_mode": "deny",
			"profile": "strict",
			"anomaly_threshold": 6,
			"body_inspect_max_bytes": 16384,
			"body_truncated_action": "allow_silent",
			"rule_group_overrides": {"sqli": {"mode": "deny"}, "scanner_ua": {"mode": "off"}},
			"rule_overrides": {"managed-git-config": {"mode": "observe", "score": 4}},
			"custom_rules": [{
				"id": "api-regex-block",
				"name": "Block API evil header",
				"description": "Blocks POST requests with malicious header",
				"logic": "all",
				"action": "deny",
				"score": 8,
				"enabled": true,
				"priority": 10,
				"conditions": [
					{"field": "method", "operator": "equals", "value": "POST"},
					{"field": "header", "header_name": "x-test", "operator": "regex", "value": "^bad-[0-9]+$"}
				]
			}],
			"exclusions": [
				{"id": "ex-1", "rule_group": "xss", "path_prefix": "/api/rich", "method": "POST", "enabled": true}
			],
			"rate_rules": [{
				"id": "login-rl",
				"path_prefix": "/api/login",
				"methods": ["POST"],
				"action": "deny",
				"qps": 5,
				"burst": 10,
				"penalty_factor": 2,
				"ban_durations_sec": [60, 300]
			}],
			"adaptive_ban": {
				"enabled": true,
				"window_sec": 60,
				"score_threshold": 20,
				"violation_threshold": 3,
				"ban_durations_sec": [60, 300, 1800],
				"slowdown_factor": 2
			},
			"block_response": {
				"status_code": 403,
				"message": "Access denied by WAF"
			}
		}`),
	}

	defaultRaw, err := os.ReadFile("config.default.json")
	if err != nil {
		t.Fatal(err)
	}
	validSamples["default_file"] = defaultRaw

	for name, raw := range validSamples {
		t.Run(name, func(t *testing.T) {
			inst, err := jsonschema.UnmarshalJSON(bytes.NewReader(raw))
			if err != nil {
				t.Fatal(err)
			}
			if err := compiled.Validate(inst); err != nil {
				t.Fatalf("schema rejected %s: %v", name, err)
			}
			cfg, err := ParseConfiguration(raw)
			if err != nil {
				t.Fatalf("ParseConfiguration rejected %s: %v", name, err)
			}
			// Canonicalized wire form must also remain valid and emit top-level default_mode (never legacy mode).
			wireBytes, err := json.Marshal(cfg.canonicalizeForWire())
			if err != nil {
				t.Fatal(err)
			}
			var wireTop map[string]any
			if err := json.Unmarshal(wireBytes, &wireTop); err != nil {
				t.Fatal(err)
			}
			if _, hasDefaultMode := wireTop["default_mode"]; !hasDefaultMode {
				t.Fatalf("wire JSON for %s missing top-level default_mode: %s", name, wireBytes)
			}
			if _, hasLegacyMode := wireTop["mode"]; hasLegacyMode {
				t.Fatalf("wire JSON for %s unexpectedly emitted top-level mode: %s", name, wireBytes)
			}
			if _, legacy := wireTop["truncated_body_action"]; legacy {
				t.Fatalf("wire JSON emitted legacy body action: %s", wireBytes)
			}
			if name == "upgrade_032" && (cfg.DefaultMode != ModeDeny || len(cfg.Exclusions) != 1 || cfg.BodyTruncatedAction != TruncatedBodyAllowSilent) {
				t.Fatalf("upgrade changed protection settings: %s", wireBytes)
			}
			if name == "legacy_body_action" && (cfg.DefaultMode != ModeOff || cfg.BodyTruncatedAction != TruncatedBodyDeny) {
				t.Fatalf("lost legacy settings: %s", wireBytes)
			}
			if _, err := ParseConfiguration(wireBytes); err != nil {
				t.Fatalf("wire round-trip failed for %s: %v (%s)", name, err, wireBytes)
			}
		})
	}
}

func TestStoredConfigPrefersCanonicalSettings(t *testing.T) {
	for _, raw := range []string{
		`{"default_mode":"deny","mode":"off","truncated_body_action":"observe_skip","body_truncated_action":"deny"}`,
		`{"mode":"off","default_mode":"deny","body_truncated_action":"deny","truncated_body_action":"observe_skip"}`,
	} {
		cfg, err := ParseConfiguration([]byte(raw))
		if err != nil || cfg.DefaultMode != ModeDeny || cfg.BodyTruncatedAction != TruncatedBodyDeny {
			t.Fatalf("canonical settings lost: %+v, %v", cfg, err)
		}
	}
}

func TestConfigValidationRejectsInvalidFieldsLegacyAliasesAndRegex(t *testing.T) {
	t.Parallel()
	badConfigs := []struct {
		name string
		raw  string
	}{
		{"invalid_legacy_mode", `{"default_mode":"deny","mode":"block"}`},
		{"invalid_legacy_truncated_body_action", `{"truncated_body_action":"ignore"}`},
		{"legacy_flat_custom_rule", `{"default_mode":"deny","custom_rules":[{"id":"r1","target":"path","needle":"/admin"}]}`},
		{"legacy_custom_rule_note", `{"default_mode":"deny","custom_rules":[{"id":"r1","note":"x","conditions":[{"field":"path","operator":"contains","value":"/a"}]}]}`},
		{"legacy_logic_and", `{"default_mode":"deny","custom_rules":[{"id":"r1","logic":"and","conditions":[{"field":"path","operator":"contains","value":"/a"}]}]}`},
		{"legacy_logic_or", `{"default_mode":"deny","custom_rules":[{"id":"r1","logic":"or","conditions":[{"field":"path","operator":"contains","value":"/a"}]}]}`},
		{"legacy_action_allow", `{"default_mode":"deny","custom_rules":[{"id":"r1","action":"allow","conditions":[{"field":"path","operator":"contains","value":"/a"}]}]}`},
		{"legacy_cond_target", `{"default_mode":"deny","custom_rules":[{"id":"r1","conditions":[{"target":"path","operator":"contains","value":"/a"}]}]}`},
		{"legacy_cond_op", `{"default_mode":"deny","custom_rules":[{"id":"r1","conditions":[{"field":"path","op":"contains","value":"/a"}]}]}`},
		{"legacy_cond_raw_view", `{"default_mode":"deny","custom_rules":[{"id":"r1","conditions":[{"field":"path","operator":"contains","value":"/a","raw_view":true}]}]}`},
		{"legacy_cond_exact_op", `{"default_mode":"deny","custom_rules":[{"id":"r1","conditions":[{"field":"method","operator":"exact","value":"POST"}]}]}`},
		{"invalid_profile", `{"default_mode":"deny","profile":"ultra"}`},
		{"zero_threshold", `{"default_mode":"deny","anomaly_threshold":101}`},
		{"body_limit_too_small", `{"default_mode":"deny","body_inspect_max_bytes":100}`},
		{"body_limit_too_large", `{"default_mode":"deny","body_inspect_max_bytes":65537}`},
		{"invalid_truncated_action", `{"default_mode":"deny","body_truncated_action":"drop"}`},
		{"unknown_group_override", `{"default_mode":"deny","rule_group_overrides":{"unknown":"off"}}`},
		{"unknown_rule_override", `{"default_mode":"deny","rule_overrides":{"no-such-rule":"off"}}`},
		{"backref_regex", `{"default_mode":"deny","custom_rules":[{"id":"r1","conditions":[{"field":"path","operator":"regex","value":"(a)\\1"}]}]}`},
		{"lookahead_regex", `{"default_mode":"deny","custom_rules":[{"id":"r1","conditions":[{"field":"path","operator":"regex","value":"foo(?=bar)"}]}]}`},
		{"excessive_rep_regex", `{"default_mode":"deny","custom_rules":[{"id":"r1","conditions":[{"field":"path","operator":"regex","value":"a{65}"}]}]}`},
		{"cidr_non_ip", `{"default_mode":"deny","custom_rules":[{"id":"r1","conditions":[{"field":"path","operator":"cidr","value":"10.0.0.0/8"}]}]}`},
		{"header_missing_name", `{"default_mode":"deny","custom_rules":[{"id":"r1","conditions":[{"field":"header","operator":"contains","value":"abc"}]}]}`},
		{"excl_both_path_and_prefix", `{"default_mode":"deny","exclusions":[{"rule_group":"xss","path":"/a","path_prefix":"/a"}]}`},
		{"rate_rule_zero_qps", `{"default_mode":"deny","rate_rules":[{"id":"rl-1","path_prefix":"/api"}]}`},
		{"rate_rule_bad_ban_tier", `{"default_mode":"deny","rate_rules":[{"id":"rl-1","qps":5,"ban_durations_sec":[0]}]}`},
		{"block_response_bad_status", `{"default_mode":"deny","block_response":{"status_code":200}}`},
	}
	for _, tc := range badConfigs {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := ParseConfiguration([]byte(tc.raw)); err == nil {
				t.Fatalf("expected ParseConfiguration error for %s", tc.name)
			}
		})
	}
}

func TestStreamlinedEntryOverlayValidationAndWireFormat(t *testing.T) {
	t.Parallel()
	ov := EntryOverlay{
		Mode:                ModeDeny,
		Profile:             ProfileStrict,
		AnomalyThreshold:    4,
		BodyInspectMaxBytes: 16384,
		BodyTruncatedAction: TruncatedBodyAllowSilent,
		DisabledGroups:      []string{"scanner_ua", "xss", "scanner_ua"},
		BlockResponse:       &BlockResponseConfig{StatusCode: 403, Message: "Blocked"},
	}
	if err := ov.Validate(); err != nil {
		t.Fatalf("overlay Validate error=%v", err)
	}
	hostJSON, err := ov.MarshalHostJSON()
	if err != nil {
		t.Fatalf("MarshalHostJSON error=%v", err)
	}
	if !strings.Contains(string(hostJSON), `"body_truncated_action":"allow_silent"`) ||
		!strings.Contains(string(hostJSON), `"body_inspect_max_bytes":16384`) {
		t.Fatalf("host JSON missing canonical fields: %s", hostJSON)
	}
	parsed, err := ParseEntryOverlay(hostJSON)
	if err != nil || parsed == nil || parsed.Profile != ProfileStrict || parsed.Mode != ModeDeny ||
		parsed.BodyInspectMaxBytes != 16384 || parsed.BodyTruncatedAction != TruncatedBodyAllowSilent ||
		len(parsed.DisabledGroups) != 2 {
		t.Fatalf("round-trip ParseEntryOverlay=%+v err=%v", parsed, err)
	}

	// ModeOff is supported in host entry overlays.
	offOv := EntryOverlay{Mode: ModeOff}
	offJSON, err := offOv.MarshalHostJSON()
	if err != nil || string(offJSON) != `{"mode":"off"}` {
		t.Fatalf("off overlay MarshalHostJSON=%s err=%v", offJSON, err)
	}
	parsedOff, err := ParseEntryOverlay(offJSON)
	if err != nil || parsedOff == nil || parsedOff.Mode != ModeOff {
		t.Fatalf("ParseEntryOverlay(off)=%+v err=%v", parsedOff, err)
	}

	// Empty overlay encodes to JSON null and parses back to nil (inherit).
	nullJSON, err := (EntryOverlay{}).MarshalHostJSON()
	if err != nil || string(nullJSON) != "null" {
		t.Fatalf("empty overlay MarshalHostJSON=%s err=%v", nullJSON, err)
	}
	if parsedEmpty, err := ParseEntryOverlay(json.RawMessage(`{}`)); err != nil || parsedEmpty != nil {
		t.Fatalf("ParseEntryOverlay({}) = (%+v, %v), want (nil, nil)", parsedEmpty, err)
	}

	// Removed overlay fields must be rejected cleanly.
	for _, legacyOverlay := range []string{
		`{"truncated_body_action":"allow_silent"}`,
		`{"disabled_rules":["managed-git-config"]}`,
		`{"rule_overrides":{"managed-git-config":{"mode":"off"}}}`,
		`{"exclusions":[{"rule_group":"xss","path_prefix":"/rich/"}]}`,
		`{"extra_exclusions":[{"rule_group":"xss","path_prefix":"/rich/"}]}`,
		`{"rate_rules":[{"id":"rl-1","qps":5}]}`,
	} {
		if _, err := ParseEntryOverlay(json.RawMessage(legacyOverlay)); err == nil {
			t.Fatalf("ParseEntryOverlay unexpectedly accepted removed overlay field: %s", legacyOverlay)
		}
	}
}

func TestConfigRustDecodeParityValidation(t *testing.T) {
	t.Parallel()

	// 1. gt/lt canonicalizes "+100" and " 100 " to "100", and rejects math.MinInt64.
	cfg, err := ParseConfiguration([]byte(`{
		"default_mode": "deny",
		"custom_rules": [{
			"id": "num-rule",
			"conditions": [
				{"field": "body", "operator": "gt", "value": "+100"},
				{"field": "query", "operator": "lt", "value": " 200 "}
			]
		}]
	}`))
	if err != nil {
		t.Fatalf("valid signed/padded numeric conditions rejected: %v", err)
	}
	wire := cfg.canonicalizeForWire()
	if wire.CustomRules[0].Conditions[0].Value != "100" || wire.CustomRules[0].Conditions[1].Value != "200" {
		t.Fatalf("canonicalized numeric values = %+v", wire.CustomRules[0].Conditions)
	}
	if _, err := ParseConfiguration([]byte(`{
		"default_mode": "deny",
		"custom_rules": [{"id": "min-i64", "conditions": [{"field": "body", "operator": "gt", "value": "-9223372036854775808"}]}]
	}`)); err == nil {
		t.Fatal("math.MinInt64 must be rejected to match Rust parse_i64_ascii")
	}

	// 2. IPv6 zone ID rejected in CIDR condition.
	if _, err := ParseConfiguration([]byte(`{
		"default_mode": "deny",
		"custom_rules": [{"id": "zone-ip", "conditions": [{"field": "ip", "operator": "cidr", "value": "fe80::1%eth0"}]}]
	}`)); err == nil {
		t.Fatal("IPv6 zone ID must be rejected in CIDR condition")
	}

	// 3. Exceeding Rust's 512 KiB STRING_POOL_BYTES returns ErrBoundExceeded.
	poolCfg := Configuration{DefaultMode: ModeDeny}
	bigVal := strings.Repeat("x", 500)
	for i := 0; i < 600; i++ {
		poolCfg.CustomRules = append(poolCfg.CustomRules, CustomRule{
			ID: fmt.Sprintf("pool-rule-%04d", i),
			Conditions: []RuleCondition{
				{Field: "path", Operator: "contains", Value: bigVal},
				{Field: "query", Operator: "contains", Value: bigVal},
			},
		})
	}
	if err := poolCfg.Validate(); !errors.Is(err, ErrBoundExceeded) {
		t.Fatalf("string pool overflow error=%v, want ErrBoundExceeded", err)
	}

	// 4. Exceeding PolicyV1MaxInitFrameBytes - 4096 wire JSON returns ErrBoundExceeded
	// even while staying under 512 KiB string pool (using long descriptions/names/reasons which are not pooled in Rust).
	jsonCfg := Configuration{DefaultMode: ModeDeny}
	longDesc := strings.Repeat("d", 250)
	longName := strings.Repeat("n", 120)
	for i := 0; i < 1024; i++ {
		jsonCfg.CustomRules = append(jsonCfg.CustomRules, CustomRule{
			ID:          fmt.Sprintf("frame-rule-%04d", i),
			Name:        longName,
			Description: longDesc,
			Conditions: []RuleCondition{
				{Field: "path", Operator: "contains", Value: strings.Repeat("a", 210)},
				{Field: "query", Operator: "contains", Value: strings.Repeat("b", 210)},
			},
		})
	}
	for i := 0; i < 1024; i++ {
		jsonCfg.Exclusions = append(jsonCfg.Exclusions, Exclusion{
			ID:         fmt.Sprintf("excl-frame-%04d", i),
			RuleGroup:  "xss",
			PathPrefix: "/p",
			Method:     "POST",
		})
	}
	encoded2, _ := json.Marshal(jsonCfg.canonicalizeForWire())
	if len(encoded2) <= maxConfigJSONBytes {
		t.Fatalf("test setup error: expected wire JSON > %d, got %d", maxConfigJSONBytes, len(encoded2))
	}
	if err := jsonCfg.Validate(); !errors.Is(err, ErrBoundExceeded) {
		t.Fatalf("oversized init frame JSON error=%v, want ErrBoundExceeded", err)
	}
}

func TestParseConfigurationAndOverlayModeFastPaths(t *testing.T) {
	t.Parallel()
	cfg, err := ParseConfiguration([]byte("  \n\t  "))
	if err != nil || cfg.DefaultMode != ModeObserve {
		t.Fatalf("empty config = %+v, err=%v", cfg, err)
	}
	cfg, err = ParseConfiguration([]byte(`  {"default_mode":"deny","custom_rules":[{"id":"r1","conditions":[{"field":"path","operator":"contains","value":"/admin"}]}]}  `))
	if err != nil || cfg.DefaultMode != ModeDeny || len(cfg.CustomRules) != 1 {
		t.Fatalf("padded config = %+v, err=%v", cfg, err)
	}
	for _, tc := range []struct {
		raw      string
		wantMode string
		wantOK   bool
	}{
		{"", "", true},
		{"  null  ", "", true},
		{`{}`, "", true},
		{`{"mode":"observe"}`, ModeObserve, true},
		{`{"mode":"deny"}`, ModeDeny, true},
		{`{"mode":"off"}`, ModeOff, true},
		{`  { "mode" : "deny" }  `, ModeDeny, true},
		{`{"mode":"deny","profile":"strict"}`, ModeDeny, true},
		{`{"mode":"block"}`, "", false},
		{`{"mode":"deny","extra":1}`, "", false},
		{`{"mode":"deny"} trailing`, "", false},
	} {
		got, ok := parseOverlayMode(json.RawMessage(tc.raw))
		if ok != tc.wantOK || got != tc.wantMode {
			t.Fatalf("parseOverlayMode(%q) = (%q, %v), want (%q, %v)", tc.raw, got, ok, tc.wantMode, tc.wantOK)
		}
	}
	if !boundedLiteral("hello\tworld", 2, 32) {
		t.Fatal("tab in ASCII literal should be accepted")
	}
	for _, bad := range []string{"a", "line\nbreak", "cr\rbreak", "null\x00byte", "中文"} {
		if boundedLiteral(bad, 2, 32) {
			t.Fatalf("boundedLiteral(%q) unexpectedly accepted", bad)
		}
	}
}

func TestWAFConfigSchemaConformsToHostBoundedSubset(t *testing.T) {
	t.Parallel()
	rawSchema, err := os.ReadFile("config.schema.json")
	if err != nil {
		t.Fatalf("read config.schema.json: %v", err)
	}
	var root map[string]any
	if err := json.Unmarshal(rawSchema, &root); err != nil {
		t.Fatalf("unmarshal config.schema.json: %v", err)
	}

	allowedKeywords := map[string]bool{
		"$schema": true, "type": true, "enum": true, "const": true, "oneOf": true,
		"title": true, "description": true, "default": true, "properties": true,
		"required": true, "additionalProperties": true, "items": true,
		"minItems": true, "maxItems": true, "uniqueItems": true,
		"minLength": true, "maxLength": true, "pattern": true,
		"minimum": true, "maximum": true, "multipleOf": true,
		"readOnly": true, "writeOnly": true, "hostInjected": true,
	}
	allowedTypes := map[string]bool{
		"object": true, "array": true, "string": true, "integer": true,
		"number": true, "boolean": true, "null": true,
	}

	var walk func(node map[string]any, isRoot, namedProp bool, path string)
	walk = func(node map[string]any, isRoot, namedProp bool, path string) {
		for k := range node {
			if !allowedKeywords[k] {
				t.Fatalf("%s: unsupported host JSON Schema keyword %q", path, k)
			}
		}
		if dialect, ok := node["$schema"]; ok {
			if !isRoot || dialect != "https://json-schema.org/draft/2020-12/schema" {
				t.Fatalf("%s: invalid $schema %v", path, dialect)
			}
		}
		typeName, hasType := "", false
		if rawType, ok := node["type"]; ok {
			s, ok := rawType.(string)
			if !ok || !allowedTypes[s] {
				t.Fatalf("%s: host schema type must be a single supported string, got %T (%v)", path, rawType, rawType)
			}
			typeName, hasType = s, true
		}
		if isRoot && (!hasType || typeName != "object") {
			t.Fatalf("%s: root schema type must be object", path)
		}
		if rawPattern, ok := node["pattern"]; ok {
			pat, ok := rawPattern.(string)
			if !ok || !hasType || typeName != "string" || len(pat) > 1024 {
				t.Fatalf("%s: invalid pattern constraint", path)
			}
			if _, err := regexp.Compile(pat); err != nil {
				t.Fatalf("%s: invalid pattern %q: %v", path, pat, err)
			}
		}
		if rawAP, ok := node["additionalProperties"]; ok {
			if _, ok := rawAP.(bool); !ok || !hasType || typeName != "object" {
				t.Fatalf("%s: additionalProperties must be boolean on an object schema, got %T", path, rawAP)
			}
		}
		if rawHI, ok := node["hostInjected"]; ok {
			b, ok := rawHI.(bool)
			if !ok || (b && (isRoot || !namedProp)) {
				t.Fatalf("%s: hostInjected must be boolean on a named object property", path)
			}
		}
		for _, kw := range []string{"minLength", "maxLength"} {
			if _, ok := node[kw]; ok && typeName != "string" {
				t.Fatalf("%s: %s is only valid for schema type \"string\", got %q", path, kw, typeName)
			}
		}
		for _, kw := range []string{"minItems", "maxItems", "uniqueItems"} {
			if _, ok := node[kw]; ok && typeName != "array" {
				t.Fatalf("%s: %s is only valid for schema type \"array\", got %q", path, kw, typeName)
			}
		}
		for _, kw := range []string{"minimum", "maximum", "multipleOf"} {
			if _, ok := node[kw]; ok && typeName != "integer" && typeName != "number" {
				t.Fatalf("%s: %s is only valid for integer/number, got %q", path, kw, typeName)
			}
		}
		if props, ok := node["properties"]; ok {
			children, ok := props.(map[string]any)
			if !ok || !hasType || typeName != "object" {
				t.Fatalf("%s: properties requires an object schema", path)
			}
			for name, child := range children {
				childObj, ok := child.(map[string]any)
				if !ok {
					t.Fatalf("%s.%s: property schema must be an object", path, name)
				}
				walk(childObj, false, true, path+"."+name)
			}
		}
		if items, ok := node["items"]; ok {
			childObj, ok := items.(map[string]any)
			if !ok || !hasType || typeName != "array" {
				t.Fatalf("%s: items requires an array schema", path)
			}
			walk(childObj, false, false, path+"[]")
		}
		if oneOf, ok := node["oneOf"]; ok {
			branches, ok := oneOf.([]any)
			if !ok || len(branches) == 0 {
				t.Fatalf("%s: oneOf must be a non-empty array", path)
			}
			for i, b := range branches {
				branchObj, ok := b.(map[string]any)
				if !ok {
					t.Fatalf("%s.oneOf[%d]: branch must be an object schema", path, i)
				}
				walk(branchObj, false, false, fmt.Sprintf("%s.oneOf[%d]", path, i))
			}
		}
	}

	walk(root, true, false, "$")
}
