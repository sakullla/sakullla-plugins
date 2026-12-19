package hostfixture

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	pluginsdk "github.com/sakullla/nginx-reverse-emby/plugin-sdk/go"
	"github.com/sakullla/sakullla-plugins/plugins/waf"
)

func buildThousandRuleConfig(t testing.TB) []byte {
	t.Helper()
	type cond struct {
		Field    string `json:"field"`
		Operator string `json:"operator"`
		Value    string `json:"value"`
	}
	type customRule struct {
		ID         string `json:"id"`
		Priority   int    `json:"priority"`
		Action     string `json:"action"`
		Conditions []cond `json:"conditions"`
	}
	type exclusion struct {
		ID         string `json:"id"`
		RuleID     string `json:"rule_id"`
		PathPrefix string `json:"path_prefix"`
	}
	type rateRule struct {
		ID         string `json:"id"`
		PathPrefix string `json:"path_prefix"`
		Method     string `json:"method,omitempty"`
		QPS        uint32 `json:"qps"`
		Burst      uint32 `json:"burst"`
	}

	rules := make([]customRule, 0, waf.MaxRules)
	for i := 0; i < waf.MaxRules; i++ {
		var c cond
		switch {
		case i == waf.MaxRules-1:
			c = cond{Field: "path", Operator: "regex", Value: `^/scale/final/[0-9]{4}$`}
		case i%16 == 0:
			c = cond{Field: "query", Operator: "regex", Value: fmt.Sprintf(`scale_rx_%04d=[0-9]+`, i)}
		case i%5 == 0:
			c = cond{Field: "path", Operator: "prefix", Value: fmt.Sprintf("/scale/p%04d/", i)}
		case i%3 == 0:
			c = cond{Field: "path", Operator: "glob", Value: fmt.Sprintf("/scale/g%04d/*", i)}
		default:
			c = cond{Field: "query", Operator: "contains", Value: fmt.Sprintf("needle_%04d", i)}
		}
		rules = append(rules, customRule{
			ID:         fmt.Sprintf("scale-rule-%04d", i),
			Priority:   i + 1,
			Action:     "deny",
			Conditions: []cond{c},
		})
	}

	exclusions := make([]exclusion, 0, waf.MaxExclusions)
	for i := 0; i < waf.MaxExclusions; i++ {
		exclusions = append(exclusions, exclusion{
			ID:         fmt.Sprintf("scale-excl-%04d", i),
			RuleID:     fmt.Sprintf("scale-rule-%04d", i),
			PathPrefix: fmt.Sprintf("/exempt/e%04d", i),
		})
	}

	rateRules := make([]rateRule, 0, waf.MaxRateRules)
	for i := 0; i < waf.MaxRateRules; i++ {
		rateRules = append(rateRules, rateRule{
			ID:         fmt.Sprintf("scale-rl-%03d", i),
			PathPrefix: fmt.Sprintf("/rl/p%03d", i),
			Method:     "POST",
			QPS:        2,
			Burst:      2,
		})
	}

	payload, err := json.Marshal(map[string]any{
		"default_mode": "deny",
		"profile":      "balanced",
		"custom_rules": rules,
		"exclusions":   exclusions,
		"rate_rules":   rateRules,
	})
	if err != nil {
		t.Fatalf("marshal thousand-rule config: %v", err)
	}
	return payload
}

func fullWAFGrants() []string {
	return []string{
		"http.inspect",
		"event.emit",
		"policy.read",
		"policy.atomic-state",
		"policy.monotonic-clock",
		string(pluginsdk.CapabilityPolicyTrustedSource),
	}
}

func TestWAFThousandRuleScaleAndInitFrameBudget(t *testing.T) {
	artifact := buildWAFArtifact(t)
	config := buildThousandRuleConfig(t)

	if len(config) <= int(pluginsdk.PolicyV1MaxInputFrameBytes) {
		t.Fatalf("thousand-rule config size = %d B, want > 128 KiB to exercise PolicyV1MaxInitFrameBytes", len(config))
	}
	if len(config) > int(pluginsdk.PolicyV1MaxInitFrameBytes) {
		t.Fatalf("thousand-rule config size = %d B, exceeds 1 MiB PolicyV1MaxInitFrameBytes", len(config))
	}
	if _, err := waf.ParseConfiguration(config); err != nil {
		t.Fatalf("Go ParseConfiguration rejected thousand-rule config: %v", err)
	}

	now := uint64(10_000_000_000)
	state := make(map[string][]byte)
	stateTTL := make(map[string]uint64)

	session, status := startWAFArtifact(t, artifact, wafArtifactOptions{
		config:         config,
		grants:         fullWAFGrants(),
		method:         "GET",
		path:           "/api/v1/catalog/items",
		query:          "page=1&limit=20",
		complete:       true,
		monotonicNow:   func() uint64 { return now },
		atomicState:    state,
		atomicStateTTL: stateTTL,
	})
	defer session.Close()
	if status != pluginsdk.PolicyStatusOK {
		t.Fatalf("thousand-rule nre_policy_init status = %d, want OK (config_bytes=%d)", status, len(config))
	}

	// 1. Clean request evaluated well within 20ms budget.
	start := time.Now()
	action := session.Evaluate()
	elapsed := time.Since(start)
	if action != pluginsdk.PolicyActionAllow {
		t.Fatalf("clean request with 1,024 rules action = %d, want Allow (payload=%s)", action, string(session.lastPayload))
	}
	if elapsed >= 20*time.Millisecond {
		t.Fatalf("clean request latency = %v, exceeds 20ms budget", elapsed)
	}

	// 2. Hit the very last custom rule (#1023, regex) and assert accuracy + <20ms latency.
	session.Reset()
	session.SetRequest(wafArtifactOptions{
		method:   "GET",
		path:     "/scale/final/9876",
		complete: true,
	})
	start = time.Now()
	action = session.Evaluate()
	elapsed = time.Since(start)
	if action != pluginsdk.PolicyActionDeny {
		t.Fatalf("last custom rule action = %d, want Deny", action)
	}
	if elapsed >= 20*time.Millisecond {
		t.Fatalf("rule hit latency = %v, exceeds 20ms budget", elapsed)
	}
	var payload wafEventPayload
	if err := json.Unmarshal(session.lastPayload, &payload); err != nil {
		t.Fatalf("unmarshal payload: %v", err)
	}
	if payload.RuleID != "scale-rule-1023" || payload.StatusCode != 403 {
		t.Fatalf("unexpected last custom rule payload: %+v", payload)
	}

	// 3. Hit rule #1001 on its matching exclusion path #1001 -> must be allowed!
	session.Reset()
	session.SetRequest(wafArtifactOptions{
		method:   "GET",
		path:     "/exempt/e1001/item",
		query:    "needle_1001=1",
		complete: true,
	})
	if action := session.Evaluate(); action != pluginsdk.PolicyActionAllow {
		t.Fatalf("excluded rule #1001 action = %d, want Allow (payload=%s)", action, string(session.lastPayload))
	}
	// Same query on non-exempt path -> denied by rule #1001!
	session.Reset()
	session.SetRequest(wafArtifactOptions{
		method:   "GET",
		path:     "/api/item",
		query:    "needle_1001=1",
		complete: true,
	})
	if action := session.Evaluate(); action != pluginsdk.PolicyActionDeny {
		t.Fatalf("non-excluded rule #1001 action = %d, want Deny", action)
	}
	if err := json.Unmarshal(session.lastPayload, &payload); err != nil || payload.RuleID != "scale-rule-1001" {
		t.Fatalf("non-excluded rule #1001 payload = %+v (err=%v)", payload, err)
	}

	// 4. Hit the 128th rate rule (#127) -> burst 2 allows, 3rd immediate request denied 429!
	for i := 1; i <= 3; i++ {
		session.Reset()
		session.SetRequest(wafArtifactOptions{
			method:   "POST",
			path:     "/rl/p127/submit",
			complete: true,
		})
		got := session.Evaluate()
		if i <= 2 && got != pluginsdk.PolicyActionAllow {
			t.Fatalf("rate rule #127 request %d action = %d, want Allow", i, got)
		}
		if i == 3 {
			if got != pluginsdk.PolicyActionDeny {
				t.Fatalf("rate rule #127 request 3 action = %d, want Deny", got)
			}
			if err := json.Unmarshal(session.lastPayload, &payload); err != nil {
				t.Fatalf("unmarshal rate payload: %v", err)
			}
			if payload.RuleID != "scale-rl-127" || payload.StatusCode != 429 || payload.RetryAfter < 1 {
				t.Fatalf("unexpected rate rule #127 payload: %+v", payload)
			}
		}
	}
}

func TestWAFMultiChunk64KiBBodyInspectionAndTruncation(t *testing.T) {
	artifact := buildWAFArtifact(t)

	t.Run("clean_64KiB_multi_chunk_allow", func(t *testing.T) {
		body := bytes.Repeat([]byte("a"), 65536)
		session, status := startWAFArtifact(t, artifact, wafArtifactOptions{
			config:   []byte(`{"default_mode":"deny","body_inspect_max_bytes":65536,"body_truncated_action":"observe_skip"}`),
			grants:   fullWAFGrants(),
			method:   "POST",
			path:     "/api/upload",
			body:     body,
			complete: true,
		})
		defer session.Close()
		if status != pluginsdk.PolicyStatusOK {
			t.Fatalf("init status = %d", status)
		}
		if action := session.Evaluate(); action != pluginsdk.PolicyActionAllow {
			t.Fatalf("clean 64 KiB body action = %d, want Allow (payload=%s)", action, string(session.lastPayload))
		}
		// 65536 / 4088 = 16 full chunks + 1 tail chunk (128 bytes) = 17 calls.
		if calls := session.HostCalls(pluginsdk.PolicyHostReadBodyWindow); calls != 17 {
			t.Fatalf("read_body_window calls for 64 KiB body = %d, want 17", calls)
		}
	})

	t.Run("attack_deep_at_60KiB_caught", func(t *testing.T) {
		body := bytes.Repeat([]byte("z"), 65536)
		attack := []byte("<script>alert('deep60k')</script>")
		copy(body[60000:], attack)

		session, status := startWAFArtifact(t, artifact, wafArtifactOptions{
			config:   []byte(`{"default_mode":"deny","body_inspect_max_bytes":65536,"body_truncated_action":"allow_silent"}`),
			grants:   fullWAFGrants(),
			method:   "POST",
			path:     "/api/upload",
			body:     body,
			complete: true,
		})
		defer session.Close()
		if status != pluginsdk.PolicyStatusOK {
			t.Fatalf("init status = %d", status)
		}
		if action := session.Evaluate(); action != pluginsdk.PolicyActionDeny {
			t.Fatalf("deep 60 KiB attack action = %d, want Deny", action)
		}
		var payload wafEventPayload
		if err := json.Unmarshal(session.lastPayload, &payload); err != nil {
			t.Fatalf("unmarshal deep attack payload: %v", err)
		}
		if payload.RuleID != "managed-xss-script" || payload.Target != "body" || payload.StatusCode != 403 {
			t.Fatalf("unexpected deep 60 KiB attack payload: %+v", payload)
		}
	})

	t.Run("over_64KiB_truncation_three_actions", func(t *testing.T) {
		overBody := bytes.Repeat([]byte("b"), 70000)

		cases := []struct {
			truncAction string
			wantAction  pluginsdk.PolicyAction
			wantReason  string
			wantStatus  int
		}{
			{"allow_silent", pluginsdk.PolicyActionAllow, "", 0},
			{"observe_skip", pluginsdk.PolicyActionObserve, "body_window_skipped", 0},
			{"deny", pluginsdk.PolicyActionDeny, "body_truncated_denied", 403},
		}
		for _, tc := range cases {
			cfg := []byte(fmt.Sprintf(`{"default_mode":"deny","body_inspect_max_bytes":65536,"body_truncated_action":%q}`, tc.truncAction))
			session, status := startWAFArtifact(t, artifact, wafArtifactOptions{
				config:   cfg,
				grants:   fullWAFGrants(),
				method:   "POST",
				path:     "/api/large-upload",
				body:     overBody,
				complete: false,
			})
			if status != pluginsdk.PolicyStatusOK {
				session.Close()
				t.Fatalf("%s init status = %d", tc.truncAction, status)
			}
			got := session.Evaluate()
			if got != tc.wantAction {
				session.Close()
				t.Fatalf("%s action = %d, want %d (payload=%s)", tc.truncAction, got, tc.wantAction, string(session.lastPayload))
			}
			if tc.wantAction != pluginsdk.PolicyActionAllow {
				var payload wafEventPayload
				if err := json.Unmarshal(session.lastPayload, &payload); err != nil {
					session.Close()
					t.Fatalf("%s unmarshal payload: %v", tc.truncAction, err)
				}
				if payload.Reason != tc.wantReason || payload.StatusCode != tc.wantStatus {
					session.Close()
					t.Fatalf("%s payload = %+v, want reason=%q status=%d", tc.truncAction, payload, tc.wantReason, tc.wantStatus)
				}
			}
			session.Close()
		}

		// Under allow_silent, an attack at byte ~60 KiB inside a >64 KiB truncated upload is STILL caught!
		attackOverBody := bytes.Repeat([]byte("b"), 70000)
		copy(attackOverBody[60000:], []byte("1 UNION SELECT password FROM users"))
		session, status := startWAFArtifact(t, artifact, wafArtifactOptions{
			config:   []byte(`{"default_mode":"deny","body_inspect_max_bytes":65536,"body_truncated_action":"allow_silent"}`),
			grants:   fullWAFGrants(),
			method:   "POST",
			path:     "/api/large-upload",
			body:     attackOverBody,
			complete: false,
		})
		defer session.Close()
		if status != pluginsdk.PolicyStatusOK {
			t.Fatalf("init status = %d", status)
		}
		if got := session.Evaluate(); got != pluginsdk.PolicyActionDeny {
			t.Fatalf("truncated upload with 60KiB SQLi action = %d, want Deny", got)
		}
	})
}

func TestWAFQPSDynamicDegradationTieredBanAndAdaptiveBan(t *testing.T) {
	artifact := buildWAFArtifact(t)

	t.Run("qps_gcra_and_source_isolation", func(t *testing.T) {
		now := uint64(10_000_000_000)
		state := make(map[string][]byte)
		stateTTL := make(map[string]uint64)
		cfg := []byte(`{"default_mode":"deny","rate_rules":[{"id":"rl-login","path_prefix":"/api/login","method":"POST","qps":2,"burst":2}]}`)

		session, status := startWAFArtifact(t, artifact, wafArtifactOptions{
			config:         cfg,
			grants:         fullWAFGrants(),
			method:         "POST",
			path:           "/api/login",
			source:         "198.51.100.10",
			complete:       true,
			monotonicNow:   func() uint64 { return now },
			atomicState:    state,
			atomicStateTTL: stateTTL,
		})
		defer session.Close()
		if status != pluginsdk.PolicyStatusOK {
			t.Fatalf("init status = %d", status)
		}

		// Burst of 2 allowed, 3rd immediate denied with 429 + retry_after >= 1.
		for i := 1; i <= 2; i++ {
			if i > 1 {
				session.Reset()
			}
			if got := session.Evaluate(); got != pluginsdk.PolicyActionAllow {
				t.Fatalf("req %d action = %d, want Allow", i, got)
			}
		}
		session.Reset()
		if got := session.Evaluate(); got != pluginsdk.PolicyActionDeny {
			t.Fatalf("req 3 action = %d, want Deny", got)
		}
		var payload wafEventPayload
		if err := json.Unmarshal(session.lastPayload, &payload); err != nil {
			t.Fatalf("unmarshal 429 payload: %v", err)
		}
		if payload.StatusCode != 429 || payload.RetryAfter < 1 || payload.Reason != "rate_limited" || payload.Target != "rate_limit" {
			t.Fatalf("unexpected 429 payload: %+v", payload)
		}

		// Different source IP is unaffected.
		session.Reset()
		session.SetRequest(wafArtifactOptions{method: "POST", path: "/api/login", source: "198.51.100.20", complete: true})
		if got := session.Evaluate(); got != pluginsdk.PolicyActionAllow {
			t.Fatalf("different source IP action = %d, want Allow", got)
		}

		// Different path for limited IP is unaffected.
		session.Reset()
		session.SetRequest(wafArtifactOptions{method: "GET", path: "/api/health", source: "198.51.100.10", complete: true})
		if got := session.Evaluate(); got != pluginsdk.PolicyActionAllow {
			t.Fatalf("different path action = %d, want Allow", got)
		}

		// Advance clock by 500ms (1 / 2 QPS) -> original IP allowed again.
		now += 500_000_000
		session.Reset()
		session.SetRequest(wafArtifactOptions{method: "POST", path: "/api/login", source: "198.51.100.10", complete: true})
		if got := session.Evaluate(); got != pluginsdk.PolicyActionAllow {
			t.Fatalf("after 500ms refill action = %d, want Allow", got)
		}
	})

	t.Run("dynamic_qps_degradation", func(t *testing.T) {
		now := uint64(20_000_000_000)
		state := make(map[string][]byte)
		stateTTL := make(map[string]uint64)
		// Base: QPS=4 (interval=250ms), burst=2. penalty_factor=2 -> tier 1 interval=500ms, burst=1.
		cfg := []byte(`{"default_mode":"deny","rate_rules":[{"id":"rl-search","path_prefix":"/api/search","qps":4,"burst":2,"penalty_factor":2}]}`)

		session, status := startWAFArtifact(t, artifact, wafArtifactOptions{
			config:         cfg,
			grants:         fullWAFGrants(),
			method:         "GET",
			path:           "/api/search",
			source:         "198.51.100.25",
			complete:       true,
			monotonicNow:   func() uint64 { return now },
			atomicState:    state,
			atomicStateTTL: stateTTL,
		})
		defer session.Close()
		if status != pluginsdk.PolicyStatusOK {
			t.Fatalf("init status = %d", status)
		}

		// Consume burst=2, then trigger breach #1 to activate degrade_tier=1.
		if got := session.Evaluate(); got != pluginsdk.PolicyActionAllow {
			t.Fatalf("req 1 = %d, want Allow", got)
		}
		session.Reset()
		if got := session.Evaluate(); got != pluginsdk.PolicyActionAllow {
			t.Fatalf("req 2 = %d, want Allow", got)
		}
		session.Reset()
		if got := session.Evaluate(); got != pluginsdk.PolicyActionDeny {
			t.Fatalf("breach req 3 = %d, want Deny", got)
		}

		// After 250ms (which would suffice at base QPS=4), degraded QPS=2 (500ms interval, burst=1) must STILL deny!
		now += 300_000_000
		session.Reset()
		if got := session.Evaluate(); got != pluginsdk.PolicyActionDeny {
			t.Fatalf("at +300ms under dynamic degradation action = %d, want Deny", got)
		}

		// After full recovery (> 1s elapsed since TAT), request is allowed again.
		now += 1_000_000_000
		session.Reset()
		if got := session.Evaluate(); got != pluginsdk.PolicyActionAllow {
			t.Fatalf("after full degraded interval recovery action = %d, want Allow", got)
		}
	})

	t.Run("tiered_temp_ban_short_circuit_manual_unban_and_ttl_expiry", func(t *testing.T) {
		now := uint64(30_000_000_000)
		state := make(map[string][]byte)
		stateTTL := make(map[string]uint64)
		cfg := []byte(`{"default_mode":"deny","rate_rules":[{"id":"rl-auth","path_prefix":"/api/auth","qps":1,"burst":1,"ban_durations_sec":[30,120]}]}`)

		session, status := startWAFArtifact(t, artifact, wafArtifactOptions{
			config:         cfg,
			grants:         fullWAFGrants(),
			method:         "POST",
			path:           "/api/auth",
			source:         "198.51.100.30",
			complete:       true,
			monotonicNow:   func() uint64 { return now },
			atomicState:    state,
			atomicStateTTL: stateTTL,
		})
		defer session.Close()
		if status != pluginsdk.PolicyStatusOK {
			t.Fatalf("init status = %d", status)
		}

		// Req 1 allowed, Req 2 breaches and installs Tier 1 ban (30s).
		if got := session.Evaluate(); got != pluginsdk.PolicyActionAllow {
			t.Fatalf("req 1 = %d, want Allow", got)
		}
		session.Reset()
		if got := session.Evaluate(); got != pluginsdk.PolicyActionDeny {
			t.Fatalf("req 2 = %d, want Deny", got)
		}
		var payload wafEventPayload
		if err := json.Unmarshal(session.lastPayload, &payload); err != nil {
			t.Fatalf("unmarshal tier 1 ban payload: %v", err)
		}
		if payload.StatusCode != 429 || payload.RetryAfter < 30 {
			t.Fatalf("tier 1 ban payload = %+v, want status=429 retry_after>=30", payload)
		}
		banKey := "waf:ban:global:198.51.100.30"
		if _, exists := state[banKey]; !exists {
			t.Fatalf("expected %q in atomic state, got keys=%v", banKey, mapKeys(state))
		}

		// Clean request to completely unrelated path is immediately short-circuited with 429 active_ban & 0 body reads!
		session.Reset()
		session.ResetHostCalls()
		session.SetRequest(wafArtifactOptions{
			method:   "POST",
			path:     "/public/ping",
			source:   "198.51.100.30",
			body:     []byte("hello"),
			complete: true,
		})
		if got := session.Evaluate(); got != pluginsdk.PolicyActionDeny {
			t.Fatalf("short-circuit active ban action = %d, want Deny", got)
		}
		if err := json.Unmarshal(session.lastPayload, &payload); err != nil {
			t.Fatalf("unmarshal active ban payload: %v", err)
		}
		if payload.StatusCode != 429 || payload.Reason != "active_ban" || payload.RetryAfter < 29 {
			t.Fatalf("active ban payload = %+v, want active_ban 429", payload)
		}
		if calls := session.HostCalls(pluginsdk.PolicyHostReadBodyWindow); calls != 0 {
			t.Fatalf("active ban must short-circuit before body read, got %d read_body_window calls", calls)
		}

		// Manual unban via deleting `waf:ban:` key restores immediate access!
		delete(state, banKey)
		delete(stateTTL, banKey)
		session.Reset()
		if got := session.Evaluate(); got != pluginsdk.PolicyActionAllow {
			t.Fatalf("after manual unban action = %d, want Allow", got)
		}

		// Advance 2s (within 60s dyn decay window) and trigger Tier 2 ban (120s)!
		now += 2_000_000_000
		session.Reset()
		session.SetRequest(wafArtifactOptions{method: "POST", path: "/api/auth", source: "198.51.100.30", complete: true})
		if got := session.Evaluate(); got != pluginsdk.PolicyActionAllow {
			t.Fatalf("post-unban req 1 = %d, want Allow", got)
		}
		session.Reset()
		if got := session.Evaluate(); got != pluginsdk.PolicyActionDeny {
			t.Fatalf("tier 2 breach = %d, want Deny", got)
		}
		if err := json.Unmarshal(session.lastPayload, &payload); err != nil {
			t.Fatalf("unmarshal tier 2 payload: %v", err)
		}
		if payload.StatusCode != 429 || payload.RetryAfter < 120 {
			t.Fatalf("tier 2 ban payload = %+v, want retry_after>=120", payload)
		}

		// Advance monotonic clock past 120s TTL -> ban expires automatically!
		now += 121_000_000_000
		session.Reset()
		session.SetRequest(wafArtifactOptions{method: "GET", path: "/public/ping", source: "198.51.100.30", complete: true})
		if got := session.Evaluate(); got != pluginsdk.PolicyActionAllow {
			t.Fatalf("after 120s TTL expiry action = %d, want Allow", got)
		}
	})

	t.Run("adaptive_ban_and_observe_rule_isolation", func(t *testing.T) {
		now := uint64(40_000_000_000)
		state := make(map[string][]byte)
		stateTTL := make(map[string]uint64)
		cfg := []byte(`{
			"default_mode": "deny",
			"custom_rules": [
				{"id": "shadow-canary", "action": "observe", "conditions": [{"field": "path", "operator": "prefix", "value": "/shadow"}]}
			],
			"adaptive_ban": {
				"enabled": true,
				"window_sec": 60,
				"violation_threshold": 3,
				"ban_durations_sec": [60, 300]
			}
		}`)

		session, status := startWAFArtifact(t, artifact, wafArtifactOptions{
			config:         cfg,
			grants:         fullWAFGrants(),
			method:         "GET",
			path:           "/shadow/check",
			source:         "198.51.100.50",
			complete:       true,
			monotonicNow:   func() uint64 { return now },
			atomicState:    state,
			atomicStateTTL: stateTTL,
		})
		defer session.Close()
		if status != pluginsdk.PolicyStatusOK {
			t.Fatalf("init status = %d", status)
		}

		// 5 hits to an observe-only rule must NEVER trigger adaptive ban!
		for i := 0; i < 5; i++ {
			if i > 0 {
				session.Reset()
			}
			if got := session.Evaluate(); got != pluginsdk.PolicyActionObserve {
				t.Fatalf("shadow hit %d action = %d, want Observe", i+1, got)
			}
		}
		banKey := "waf:ban:global:198.51.100.50"
		if _, exists := state[banKey]; exists {
			t.Fatalf("observe-only rule must not install adaptive ban key %q", banKey)
		}

		// 3 real deny violations install `waf:ban:global:198.51.100.50`.
		attacks := []string{"/etc/passwd", "/.env", "/.git/config"}
		for i, p := range attacks {
			session.Reset()
			session.SetRequest(wafArtifactOptions{method: "GET", path: p, source: "198.51.100.50", complete: true})
			if got := session.Evaluate(); got != pluginsdk.PolicyActionDeny {
				t.Fatalf("violation %d (%s) action = %d, want Deny", i+1, p, got)
			}
		}
		if _, exists := state[banKey]; !exists {
			t.Fatalf("expected adaptive ban key %q after 3 violations, got keys=%v", banKey, mapKeys(state))
		}

		// Subsequent benign request is short-circuited with 429 adaptive_ban!
		session.Reset()
		session.SetRequest(wafArtifactOptions{method: "GET", path: "/api/health", source: "198.51.100.50", complete: true})
		if got := session.Evaluate(); got != pluginsdk.PolicyActionDeny {
			t.Fatalf("clean request under adaptive ban action = %d, want Deny", got)
		}
		var payload wafEventPayload
		if err := json.Unmarshal(session.lastPayload, &payload); err != nil {
			t.Fatalf("unmarshal adaptive ban payload: %v", err)
		}
		if payload.StatusCode != 429 || payload.Reason != "active_ban" || payload.Category != "adaptive_ban" || payload.RetryAfter < 59 {
			t.Fatalf("unexpected adaptive ban payload: %+v", payload)
		}

		// Advance clock past 60s TTL -> unbanned automatically.
		now += 61_000_000_000
		session.Reset()
		if got := session.Evaluate(); got != pluginsdk.PolicyActionAllow {
			t.Fatalf("after adaptive ban TTL expiry action = %d, want Allow", got)
		}
	})

	t.Run("fail_closed_boundaries", func(t *testing.T) {
		// 1. Unauthenticated source -> Observe + trusted_source_unavailable, 0 state calls.
		now := uint64(50_000_000_000)
		state := make(map[string][]byte)
		cfg := []byte(`{"default_mode":"deny","rate_rules":[{"id":"rl-1","path_prefix":"/api","qps":1,"burst":1}]}`)
		session, status := startWAFArtifact(t, artifact, wafArtifactOptions{
			config:          cfg,
			grants:          fullWAFGrants(),
			method:          "GET",
			path:            "/api/test",
			unauthenticated: true,
			complete:        true,
			monotonicNow:    func() uint64 { return now },
			atomicState:     state,
		})
		if status != pluginsdk.PolicyStatusOK {
			session.Close()
			t.Fatalf("init status = %d", status)
		}
		if got := session.Evaluate(); got != pluginsdk.PolicyActionObserve {
			session.Close()
			t.Fatalf("unauthenticated source action = %d, want Observe", got)
		}
		var payload wafEventPayload
		if err := json.Unmarshal(session.lastPayload, &payload); err != nil || payload.Reason != "trusted_source_unavailable" {
			session.Close()
			t.Fatalf("unauthenticated payload = %+v (err=%v)", payload, err)
		}
		if session.HostCalls(pluginsdk.PolicyHostStateCAS) != 0 || session.HostCalls(pluginsdk.PolicyHostMonotonicNow) != 0 {
			session.Close()
			t.Fatalf("unauthenticated request should make 0 rate-limit calls")
		}

		// 2. Monotonic clock regression -> fail closed 429 clock_regressed.
		session.Reset()
		session.SetRequest(wafArtifactOptions{method: "GET", path: "/api/test", source: "198.51.100.60", complete: true})
		if got := session.Evaluate(); got != pluginsdk.PolicyActionAllow {
			session.Close()
			t.Fatalf("initial clock req = %d, want Allow", got)
		}
		now -= 1_000_000 // clock moves backwards!
		session.Reset()
		if got := session.Evaluate(); got != pluginsdk.PolicyActionDeny {
			session.Close()
			t.Fatalf("clock regression action = %d, want Deny", got)
		}
		if err := json.Unmarshal(session.lastPayload, &payload); err != nil || payload.Reason != "clock_regressed" || payload.StatusCode != 429 {
			session.Close()
			t.Fatalf("clock regression payload = %+v (err=%v)", payload, err)
		}
		session.Close()

		// 3. Atomic state capacity exhaustion -> fail closed 429 state_capacity_exhausted.
		now2 := uint64(60_000_000_000)
		cappedState := map[string][]byte{"existing": []byte("1")}
		s2, status2 := startWAFArtifact(t, artifact, wafArtifactOptions{
			config:             cfg,
			grants:             fullWAFGrants(),
			method:             "GET",
			path:               "/api/test",
			source:             "198.51.100.70",
			complete:           true,
			monotonicNow:       func() uint64 { return now2 },
			atomicState:        cappedState,
			atomicStateMaxKeys: 1,
		})
		defer s2.Close()
		if status2 != pluginsdk.PolicyStatusOK {
			t.Fatalf("init status = %d", status2)
		}
		if got := s2.Evaluate(); got != pluginsdk.PolicyActionDeny {
			t.Fatalf("state exhausted action = %d, want Deny", got)
		}
		if err := json.Unmarshal(s2.lastPayload, &payload); err != nil || payload.Reason != "state_capacity_exhausted" || payload.StatusCode != 429 {
			t.Fatalf("state exhausted payload = %+v (err=%v)", payload, err)
		}
	})
}

func mapKeys(m map[string][]byte) string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	return strings.Join(keys, ", ")
}
