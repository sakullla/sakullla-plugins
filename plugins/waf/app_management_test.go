package waf

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"

	pluginsdk "github.com/sakullla/nginx-reverse-emby/plugin-sdk/go"
	"gopkg.in/yaml.v3"
)

func TestNodeBulkModePreservesOtherNodesAndInstanceDefault(t *testing.T) {
	catalog := newMemoryCatalog()
	for _, id := range []string{"node-a", "node-b"} {
		catalog.entries[id] = []HTTPEntry{{RuleRef: "1", Enabled: true, Attached: true, Mode: ModeObserve}}
	}
	controller := newUIController(t, uiControllerOptions{catalog: catalog, overlays: catalog})
	response := httptest.NewRecorder()
	controller.ServeHTTP(response, uiJSONRequest(http.MethodPost, "/api/entries/mode-all", `{"agent_id":"node-a","mode":"deny"}`))
	if response.Code != http.StatusOK {
		t.Fatal(response.Body.String())
	}
	if catalog.entries["node-a"][0].Mode != ModeDeny || catalog.entries["node-b"][0].Mode != ModeObserve || controller.currentConfig().DefaultMode != ModeObserve {
		t.Fatal("node-only update leaked into another node or instance default")
	}
}

func TestWAFDeclaresCompleteOwnedDataCleanup(t *testing.T) {
	data, err := os.ReadFile("plugin.yaml")
	if err != nil {
		t.Fatal(err)
	}
	var manifest pluginsdk.Manifest
	if err := yaml.Unmarshal(data, &manifest); err != nil {
		t.Fatal(err)
	}
	cleanup := manifest.Cleanup
	if cleanup.Instances != "delete" || cleanup.Config != "delete" || cleanup.OwnedData != "delete" || cleanup.Grants != "delete" {
		t.Fatalf("plugin-owned state must be deleted on uninstall: %+v", cleanup)
	}
	controller := newUIController(t, uiControllerOptions{catalog: newMemoryCatalog()})
	if err := controller.addCustomRule(t.Context(), CustomRule{
		ID:         "temporary",
		Conditions: []RuleCondition{{Field: "path", Operator: "contains", Value: "/private"}},
	}); err != nil {
		t.Fatal(err)
	}
	if err := controller.stop(t.Context(), nil); err != nil {
		t.Fatal(err)
	}
	if controller.uiReady() || len(controller.currentConfig().CustomRules) != 0 {
		t.Fatal("stopped plugin retained a live management view or configuration")
	}
}

func TestCustomRuleRemovalRemovesRelatedExclusions(t *testing.T) {
	controller := newUIController(t, uiControllerOptions{catalog: newMemoryCatalog()})
	if err := controller.addCustomRule(t.Context(), CustomRule{
		ID:         "test-rule",
		Conditions: []RuleCondition{{Field: "path", Operator: "contains", Value: "/private"}},
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := controller.addExclusion(t.Context(), Exclusion{RuleID: "test-rule", PathPrefix: "/public"}); err != nil {
		t.Fatal(err)
	}
	response := httptest.NewRecorder()
	controller.ServeHTTP(response, uiRequest(http.MethodDelete, "/api/rules/test-rule", ""))
	config := controller.currentConfig()
	if response.Code != http.StatusOK || len(config.CustomRules) != 0 || len(config.Exclusions) != 0 {
		t.Fatalf("response=%s config=%+v", response.Body.String(), config)
	}
	if len(managedRuleCatalog()) != len(managedRuleIDs) {
		t.Fatal("managed catalog drifted from compiled rules")
	}
}

func TestOverviewSettingsAndPresetsEndpoints(t *testing.T) {
	t.Parallel()
	host := newFakeHostRuntime()
	host.rules["agent-1"] = []pluginsdk.HTTPRuleListItem{
		{RuleRef: "1", FrontendURL: "https://app.example.com", Enabled: true, PolicyRef: &pluginsdk.PolicyRef{ID: "waf-1", Overlay: json.RawMessage(`{"mode":"deny"}`)}},
	}
	host.events = []pluginsdk.PolicyEvent{
		{EventID: "e1", SourceAddress: "198.51.100.1", Site: "app.example.com", Path: "/login", RuleID: "managed-sqli-union", Category: "sqli", Disposition: ModeDeny, Reason: "rule_matched", Code: hostWAFRuleMatchCode},
		{EventID: "e2", SourceAddress: "198.51.100.1", Site: "app.example.com", Path: "/login", RuleID: "managed-sqli-union", Category: "sqli", Disposition: ModeDeny, Reason: "rule_matched", Code: hostWAFRuleMatchCode},
		{EventID: "e3", SourceAddress: "198.51.100.2", Site: "app.example.com", Path: "/search", RuleID: "managed-xss-script", Disposition: ModeObserve, Reason: "rule_matched", Code: hostWAFRuleMatchCode},
	}
	host.bans["agent-1"] = []pluginsdk.PolicyStateEntry{
		{Key: "waf:ban:global:198.51.100.1", Value: []byte(`{"rule_id":"login-rl","reason":"rate_limited","source":"198.51.100.1","tier":1}`), TTLMs: 50000},
	}
	rt := newHostCapabilityRuntime(host)
	controller := newUIController(t, uiControllerOptions{
		catalog: rt, overlays: rt, events: rt, configs: rt, policyState: rt,
	})

	// 1. GET /api/overview returns counts, coverage, Top aggregations, active bans count & presets.
	rec := httptest.NewRecorder()
	controller.ServeHTTP(rec, uiRequest(http.MethodGet, "/api/overview?agent_id=agent-1", ""))
	if rec.Code != http.StatusOK {
		t.Fatalf("overview status=%d body=%s", rec.Code, rec.Body.String())
	}
	var ov overviewResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &ov); err != nil {
		t.Fatal(err)
	}
	if !ov.Ready || ov.Profile != ProfileBalanced || ov.Counts.ManagedTotal != len(cachedManagedRules) ||
		ov.Counts.ManagedEnabled == 0 || !ov.Access.CanRead || !ov.Access.CanWrite ||
		!ov.BansAvailable || ov.ActiveBansCount != 1 || len(ov.EventAggregations.TopRules) < 2 ||
		ov.EventAggregations.TopRules[0].Key != "managed-sqli-union" || ov.TopRules[0].Count != 2 ||
		len(ov.TopSources) == 0 || ov.TopSources[0].Key != "198.51.100.1" || len(ov.Presets) < 4 {
		t.Fatalf("overview=%+v", ov)
	}

	// 2. PUT /api/settings updates global settings atomically.
	rec = httptest.NewRecorder()
	controller.ServeHTTP(rec, uiJSONRequest(http.MethodPut, "/api/settings", `{
		"default_mode": "deny",
		"profile": "strict",
		"anomaly_threshold": 4,
		"body_inspect_max_bytes": 32768,
		"body_truncated_action": "allow_silent",
		"block_response": {"status_code": 403, "message": "Blocked by WAF"}
	}`))
	if rec.Code != http.StatusOK {
		t.Fatalf("settings status=%d body=%s", rec.Code, rec.Body.String())
	}
	cfg := controller.currentConfig()
	if cfg.EffectiveDefaultMode() != ModeDeny || cfg.Profile != ProfileStrict || cfg.AnomalyThreshold != 4 ||
		cfg.BodyInspectMaxBytes != 32768 || cfg.BodyTruncatedAction != TruncatedBodyAllowSilent {
		t.Fatalf("updated settings cfg=%+v", cfg)
	}

	// 3. POST /api/presets/apply dry-run then apply `emby_media`.
	dry := httptest.NewRecorder()
	controller.ServeHTTP(dry, uiJSONRequest(http.MethodPost, "/api/presets/apply", `{"preset_id":"emby_media","dry_run":true}`))
	if dry.Code != http.StatusOK || !strings.Contains(dry.Body.String(), `"dry_run":true`) {
		t.Fatalf("preset dry-run status=%d body=%s", dry.Code, dry.Body.String())
	}
	if controller.currentConfig().Profile != ProfileStrict {
		t.Fatal("preset dry-run mutated config")
	}

	apply := httptest.NewRecorder()
	controller.ServeHTTP(apply, uiJSONRequest(http.MethodPost, "/api/presets/apply", `{"preset_id":"emby_media"}`))
	if apply.Code != http.StatusOK {
		t.Fatalf("preset apply status=%d body=%s", apply.Code, apply.Body.String())
	}
	cfg = controller.currentConfig()
	if cfg.Profile != ProfileRelaxed || cfg.AnomalyThreshold != 8 || cfg.BodyInspectMaxBytes != 4096 ||
		cfg.BodyTruncatedAction != TruncatedBodyAllowSilent || len(cfg.Exclusions) < 2 {
		t.Fatalf("emby_media preset cfg=%+v", cfg)
	}

	badPreset := httptest.NewRecorder()
	controller.ServeHTTP(badPreset, uiJSONRequest(http.MethodPost, "/api/presets/apply", `{"preset_id":"unknown"}`))
	if badPreset.Code != http.StatusBadRequest {
		t.Fatalf("unknown preset status=%d", badPreset.Code)
	}
}

func TestManagedRulesSearchAndOverrides(t *testing.T) {
	t.Parallel()
	controller := newUIController(t, uiControllerOptions{catalog: newMemoryCatalog()})

	// Override sqli group to observe.
	rec := httptest.NewRecorder()
	controller.ServeHTTP(rec, uiJSONRequest(http.MethodPut, "/api/managed-rules/groups/sqli", `{"mode":"observe"}`))
	if rec.Code != http.StatusOK {
		t.Fatalf("group override status=%d body=%s", rec.Code, rec.Body.String())
	}

	// Override single rule to off + custom score.
	rec = httptest.NewRecorder()
	controller.ServeHTTP(rec, uiJSONRequest(http.MethodPut, "/api/managed-rules/managed-git-config", `{"enabled":false,"score":6}`))
	if rec.Code != http.StatusOK {
		t.Fatalf("rule override status=%d body=%s", rec.Code, rec.Body.String())
	}

	// Search & filter managed rules and verify 10-category summary matrix.
	rec = httptest.NewRecorder()
	controller.ServeHTTP(rec, uiRequest(http.MethodGet, "/api/managed-rules?category=sqli&q=union&page=1&page_size=10", ""))
	if rec.Code != http.StatusOK {
		t.Fatalf("managed rules status=%d body=%s", rec.Code, rec.Body.String())
	}
	var payload struct {
		Total      int                      `json:"total"`
		Items      []ManagedRuleView        `json:"items"`
		Categories []ManagedCategorySummary `json:"categories"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	if payload.Total < 2 || len(payload.Items) == 0 || payload.Items[0].GroupOverride != "observe" || payload.Items[0].NameZH == "" || payload.Items[0].DescEN == "" {
		t.Fatalf("managed rules search=%+v", payload)
	}
	if len(payload.Categories) != 10 {
		t.Fatalf("expected 10 category summaries, got %d: %+v", len(payload.Categories), payload.Categories)
	}
	var sqliCat ManagedCategorySummary
	for _, c := range payload.Categories {
		if c.ID == "sqli" {
			sqliCat = c
		}
	}
	if sqliCat.Total == 0 || sqliCat.GroupOverride != "observe" || sqliCat.Overridden != sqliCat.Total {
		t.Fatalf("sqli category summary = %+v", sqliCat)
	}

	// Filter overridden managed rules using canonical ?overridden=true.
	rec = httptest.NewRecorder()
	controller.ServeHTTP(rec, uiRequest(http.MethodGet, "/api/managed-rules?overridden=true&q=managed-git-config", ""))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"managed-git-config"`) {
		t.Fatalf("overridden managed rule filter=%d %s", rec.Code, rec.Body.String())
	}

	// Filter disabled managed rules.
	rec = httptest.NewRecorder()
	controller.ServeHTTP(rec, uiRequest(http.MethodGet, "/api/managed-rules?q=managed-git-config&enabled=false", ""))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"managed-git-config"`) {
		t.Fatalf("disabled managed rule filter=%d %s", rec.Code, rec.Body.String())
	}
}

func TestThousandRuleImportSearchEditBulkAndExport(t *testing.T) {
	t.Parallel()
	controller := newUIController(t, uiControllerOptions{catalog: newMemoryCatalog()})

	// 1. Atomic rejection when one rule in batch has an unsafe ReDoS/backref regex.
	badBatch := httptest.NewRecorder()
	controller.ServeHTTP(badBatch, uiJSONRequest(http.MethodPost, "/api/rules/import", `{
		"mode": "merge",
		"rules": [
			{"id": "good-rule", "conditions": [{"field": "path", "operator": "prefix", "value": "/ok"}]},
			{"id": "bad-regex", "conditions": [{"field": "path", "operator": "regex", "value": "(a)\\1"}]}
		]
	}`))
	if badBatch.Code != http.StatusBadRequest || !strings.Contains(badBatch.Body.String(), `"index":1`) || len(controller.currentConfig().CustomRules) != 0 {
		t.Fatalf("bad batch should reject atomically: code=%d body=%s count=%d", badBatch.Code, badBatch.Body.String(), len(controller.currentConfig().CustomRules))
	}

	// 2. Import 1,000 rules (mixed operators including safe regex).
	rules := make([]CustomRule, 0, 1000)
	for i := 0; i < 1000; i++ {
		if i%10 == 0 {
			rules = append(rules, CustomRule{
				ID:     fmt.Sprintf("rule-re-%04d", i),
				Name:   fmt.Sprintf("Regex Rule %d", i),
				Action: "deny",
				Conditions: []RuleCondition{
					{Field: "path", Operator: "regex", Value: fmt.Sprintf(`^/api/v%d/secret$`, i)},
				},
			})
		} else {
			rules = append(rules, CustomRule{
				ID:     fmt.Sprintf("rule-lit-%04d", i),
				Action: "observe",
				Conditions: []RuleCondition{
					{Field: "path", Operator: "prefix", Value: fmt.Sprintf("/bulk/%04d/", i)},
				},
			})
		}
	}
	importBody, err := json.Marshal(map[string]any{"mode": "replace", "rules": rules})
	if err != nil {
		t.Fatal(err)
	}
	imp := httptest.NewRecorder()
	controller.ServeHTTP(imp, uiJSONRequest(http.MethodPost, "/api/rules/import", string(importBody)))
	if imp.Code != http.StatusOK || len(controller.currentConfig().CustomRules) != 1000 {
		t.Fatalf("1000-rule import code=%d count=%d body=%s", imp.Code, len(controller.currentConfig().CustomRules), imp.Body.String())
	}

	// 3. Server-side search, filter & pagination.
	search := httptest.NewRecorder()
	controller.ServeHTTP(search, uiRequest(http.MethodGet, "/api/rules?q=rule-re-&action=deny&page=2&page_size=25", ""))
	if search.Code != http.StatusOK {
		t.Fatalf("rules search code=%d body=%s", search.Code, search.Body.String())
	}
	var pageResp struct {
		Total int          `json:"total"`
		Page  int          `json:"page"`
		Items []CustomRule `json:"items"`
	}
	if err := json.Unmarshal(search.Body.Bytes(), &pageResp); err != nil {
		t.Fatal(err)
	}
	if pageResp.Total != 100 || pageResp.Page != 2 || len(pageResp.Items) != 25 {
		t.Fatalf("rules pageResp=%+v", pageResp)
	}

	// 4. In-place edit & disable toggle via PUT /api/rules/{id}.
	edit := httptest.NewRecorder()
	controller.ServeHTTP(edit, uiJSONRequest(http.MethodPut, "/api/rules/rule-re-0000", `{
		"id": "rule-re-0000",
		"name": "Updated Rule 0",
		"action": "score",
		"score": 4,
		"enabled": false,
		"conditions": [{"field": "path", "operator": "prefix", "value": "/updated"}]
	}`))
	if edit.Code != http.StatusOK {
		t.Fatalf("edit rule code=%d body=%s", edit.Code, edit.Body.String())
	}
	if controller.currentConfig().CustomRules[0].IsEnabled() || controller.currentConfig().CustomRules[0].Action != "score" {
		t.Fatalf("edited rule = %+v", controller.currentConfig().CustomRules[0])
	}

	// 5. Bulk enable / delete.
	bulk := httptest.NewRecorder()
	controller.ServeHTTP(bulk, uiJSONRequest(http.MethodPost, "/api/rules/bulk", `{"ids":["rule-re-0000","rule-lit-0001"],"action":"delete"}`))
	if bulk.Code != http.StatusOK || len(controller.currentConfig().CustomRules) != 998 {
		t.Fatalf("bulk delete code=%d count=%d body=%s", bulk.Code, len(controller.currentConfig().CustomRules), bulk.Body.String())
	}

	// 6. Export JSON.
	exp := httptest.NewRecorder()
	controller.ServeHTTP(exp, uiRequest(http.MethodGet, "/api/rules/export", ""))
	if exp.Code != http.StatusOK || !strings.Contains(exp.Body.String(), `"rule-lit-0002"`) {
		t.Fatalf("export code=%d", exp.Code)
	}
}

func TestExclusionsRateRulesOverlaysAndBansEndpoints(t *testing.T) {
	t.Parallel()
	host := newFakeHostRuntime()
	host.rules["agent-1"] = []pluginsdk.HTTPRuleListItem{
		{RuleRef: "12", FrontendURL: "https://site.example.com", Enabled: true, PolicyRef: &pluginsdk.PolicyRef{ID: "waf-1", Overlay: json.RawMessage(`{"mode":"observe"}`)}},
	}
	host.bans["agent-1"] = []pluginsdk.PolicyStateEntry{
		{Key: "waf:ban:global:198.51.100.77", Value: []byte(`{"rule_id":"login-rl","reason":"rate_limited","source":"198.51.100.77","tier":1}`), TTLMs: 42000},
	}
	rt := newHostCapabilityRuntime(host)
	controller := newUIController(t, uiControllerOptions{
		catalog: rt, overlays: rt, events: rt, configs: rt, policyState: rt,
	})

	// 1. Multi-dimensional exclusions import, list, edit, bulk, export, delete.
	rec := httptest.NewRecorder()
	controller.ServeHTTP(rec, uiJSONRequest(http.MethodPost, "/api/exclusions/import", `{
		"mode": "merge",
		"exclusions": [
			{"id": "ex-xss", "rule_group": "xss", "path_prefix": "/editor/", "method": "POST"},
			{"id": "ex-git", "rule_id": "managed-git-config", "path": "/.git/info", "host": "site.example.com"}
		]
	}`))
	if rec.Code != http.StatusOK || len(controller.currentConfig().Exclusions) != 2 {
		t.Fatalf("exclusions import code=%d body=%s", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	controller.ServeHTTP(rec, uiRequest(http.MethodGet, "/api/exclusions?q=editor&page=1&page_size=10", ""))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"ex-xss"`) {
		t.Fatalf("exclusions list code=%d body=%s", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	controller.ServeHTTP(rec, uiJSONRequest(http.MethodPut, "/api/exclusions/ex-xss", `{"id":"ex-xss","rule_group":"xss","path_prefix":"/editor/v2/","enabled":false}`))
	if rec.Code != http.StatusOK || controller.currentConfig().Exclusions[0].IsEnabled() {
		t.Fatalf("exclusion edit code=%d body=%s", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	controller.ServeHTTP(rec, uiJSONRequest(http.MethodPost, "/api/exclusions/bulk", `{"ids":["ex-git"],"action":"delete"}`))
	if rec.Code != http.StatusOK || len(controller.currentConfig().Exclusions) != 1 {
		t.Fatalf("exclusions bulk code=%d body=%s", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	controller.ServeHTTP(rec, uiRequest(http.MethodGet, "/api/exclusions/export", ""))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"ex-xss"`) {
		t.Fatalf("exclusions export code=%d", rec.Code)
	}

	// 2. Streamlined entry overlay via PUT /api/entries/{id}/overlay (including body_inspect_max_bytes and reset).
	rec = httptest.NewRecorder()
	controller.ServeHTTP(rec, uiJSONRequest(http.MethodPut, "/api/entries/12/overlay", `{
		"agent_id": "agent-1",
		"mode": "deny",
		"profile": "strict",
		"anomaly_threshold": 4,
		"body_inspect_max_bytes": 16384,
		"body_truncated_action": "allow_silent",
		"disabled_groups": ["scanner_ua"],
		"block_response": {"status_code": 451, "message": "Entry blocked"}
	}`))
	if rec.Code != http.StatusOK {
		t.Fatalf("entry overlay code=%d body=%s", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	controller.ServeHTTP(rec, uiRequest(http.MethodGet, "/api/entries?agent_id=agent-1", ""))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"profile":"strict"`) || !strings.Contains(rec.Body.String(), `"entries_page"`) || !strings.Contains(rec.Body.String(), `"coverage"`) {
		t.Fatalf("entries list code=%d body=%s", rec.Code, rec.Body.String())
	}

	// Reject removed overlay fields cleanly with 400.
	badOverlay := httptest.NewRecorder()
	controller.ServeHTTP(badOverlay, uiJSONRequest(http.MethodPut, "/api/entries/12/overlay?agent_id=agent-1", `{
		"disabled_rules": ["managed-git-config"]
	}`))
	if badOverlay.Code != http.StatusBadRequest {
		t.Fatalf("removed overlay field disabled_rules must return 400, got %d body=%s", badOverlay.Code, badOverlay.Body.String())
	}

	// Reset overlay to inherit via reset:true.
	resetRec := httptest.NewRecorder()
	controller.ServeHTTP(resetRec, uiJSONRequest(http.MethodPut, "/api/entries/12/overlay?agent_id=agent-1", `{"reset":true}`))
	if resetRec.Code != http.StatusOK {
		t.Fatalf("reset overlay code=%d body=%s", resetRec.Code, resetRec.Body.String())
	}
	listedAfterReset, err := rt.List(t.Context(), "agent-1")
	if err != nil || len(listedAfterReset) != 1 || listedAfterReset[0].Overlay != nil {
		t.Fatalf("overlay not cleared after reset: %+v err=%v", listedAfterReset, err)
	}

	// 3. Rate rules (including ?entry_id= filter) & adaptive ban CRUD.
	rec = httptest.NewRecorder()
	controller.ServeHTTP(rec, uiJSONRequest(http.MethodPost, "/api/rate-rules", `{
		"id": "login-limit",
		"entry_id": "12",
		"path_prefix": "/api/login",
		"methods": ["POST"],
		"qps": 2,
		"burst": 4,
		"ban_durations_sec": [60, 300]
	}`))
	if rec.Code != http.StatusCreated {
		t.Fatalf("create rate rule code=%d body=%s", rec.Code, rec.Body.String())
	}
	filteredRates := httptest.NewRecorder()
	controller.ServeHTTP(filteredRates, uiRequest(http.MethodGet, "/api/rate-rules?entry_id=12", ""))
	if filteredRates.Code != http.StatusOK || !strings.Contains(filteredRates.Body.String(), `"login-limit"`) {
		t.Fatalf("rate rules entry_id=12 code=%d body=%s", filteredRates.Code, filteredRates.Body.String())
	}
	otherRates := httptest.NewRecorder()
	controller.ServeHTTP(otherRates, uiRequest(http.MethodGet, "/api/rate-rules?entry_id=99", ""))
	if otherRates.Code != http.StatusOK || strings.Contains(otherRates.Body.String(), `"login-limit"`) {
		t.Fatalf("rate rules entry_id=99 should be empty: code=%d body=%s", otherRates.Code, otherRates.Body.String())
	}
	rec = httptest.NewRecorder()
	controller.ServeHTTP(rec, uiJSONRequest(http.MethodPut, "/api/rate-rules/login-limit", `{
		"id": "login-limit",
		"path_prefix": "/api/login",
		"qps": 5,
		"burst": 10
	}`))
	if rec.Code != http.StatusOK || controller.currentConfig().RateRules[0].QPS != 5 {
		t.Fatalf("update rate rule code=%d body=%s", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	controller.ServeHTTP(rec, uiJSONRequest(http.MethodPut, "/api/adaptive-ban", `{"enabled":true,"window_sec":60,"score_threshold":20,"violation_threshold":3,"ban_durations_sec":[60,300]}`))
	if rec.Code != http.StatusOK || controller.currentConfig().AdaptiveBan == nil || !controller.currentConfig().AdaptiveBan.Enabled {
		t.Fatalf("adaptive ban code=%d body=%s", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	controller.ServeHTTP(rec, uiRequest(http.MethodDelete, "/api/rate-rules/login-limit", ""))
	if rec.Code != http.StatusOK || len(controller.currentConfig().RateRules) != 0 {
		t.Fatalf("delete rate rule code=%d body=%s", rec.Code, rec.Body.String())
	}

	// 4. Active bans list & unban + prefix validation + offline graceful degradation.
	rec = httptest.NewRecorder()
	controller.ServeHTTP(rec, uiRequest(http.MethodGet, "/api/bans?agent_id=agent-1", ""))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"198.51.100.77"`) || !strings.Contains(rec.Body.String(), `"available":true`) {
		t.Fatalf("list bans code=%d body=%s", rec.Code, rec.Body.String())
	}
	badUnban := httptest.NewRecorder()
	controller.ServeHTTP(badUnban, uiJSONRequest(http.MethodPost, "/api/bans/unban", `{"agent_id":"agent-1","key":"waf:rl:not-a-ban"}`))
	if badUnban.Code != http.StatusBadRequest {
		t.Fatalf("non-ban prefix unban code=%d body=%s", badUnban.Code, badUnban.Body.String())
	}
	unban := httptest.NewRecorder()
	controller.ServeHTTP(unban, uiJSONRequest(http.MethodPost, "/api/bans/unban", `{"agent_id":"agent-1","key":"waf:ban:global:198.51.100.77"}`))
	if unban.Code != http.StatusOK || !strings.Contains(unban.Body.String(), `"deleted":true`) {
		t.Fatalf("unban code=%d body=%s", unban.Code, unban.Body.String())
	}

	// Offline node degrades gracefully on GET /api/bans and returns 503 on unban.
	host.stateOffline = true
	offlineList := httptest.NewRecorder()
	controller.ServeHTTP(offlineList, uiRequest(http.MethodGet, "/api/bans?agent_id=agent-1", ""))
	if offlineList.Code != http.StatusOK || !strings.Contains(offlineList.Body.String(), `"degraded":true`) || !strings.Contains(offlineList.Body.String(), `"available":false`) {
		t.Fatalf("offline bans list code=%d body=%s", offlineList.Code, offlineList.Body.String())
	}
	offlineUnban := httptest.NewRecorder()
	controller.ServeHTTP(offlineUnban, uiJSONRequest(http.MethodDelete, "/api/bans?agent_id=agent-1&key=waf:ban:global:1.2.3.4", ""))
	if offlineUnban.Code != http.StatusServiceUnavailable {
		t.Fatalf("offline unban code=%d body=%s", offlineUnban.Code, offlineUnban.Body.String())
	}
}

func TestModeAllPreservesStreamlinedStructuredOverlays(t *testing.T) {
	t.Parallel()
	host := newFakeHostRuntime()
	host.rules["agent-1"] = []pluginsdk.HTTPRuleListItem{{
		RuleRef: "12", FrontendURL: "https://site.example.com", Enabled: true,
		PolicyRef: &pluginsdk.PolicyRef{ID: "waf-1", Overlay: json.RawMessage(`{"mode":"observe"}`)},
	}}
	rt := newHostCapabilityRuntime(host)
	controller := newUIController(t, uiControllerOptions{
		catalog: rt, overlays: rt, events: rt, configs: rt,
	})

	// Seed streamlined structured overlay on entry 12.
	rec := httptest.NewRecorder()
	controller.ServeHTTP(rec, uiJSONRequest(http.MethodPut, "/api/entries/12/overlay", `{
		"agent_id": "agent-1",
		"mode": "observe",
		"profile": "strict",
		"anomaly_threshold": 4,
		"body_inspect_max_bytes": 16384,
		"body_truncated_action": "allow_silent",
		"disabled_groups": ["scanner_ua"],
		"block_response": {"status_code": 451, "message": "Compliance"}
	}`))
	if rec.Code != http.StatusOK {
		t.Fatalf("seed overlay code=%d body=%s", rec.Code, rec.Body.String())
	}

	assertStructuredIntact := func(wantMode string) {
		t.Helper()
		entries, err := rt.List(t.Context(), "agent-1")
		if err != nil || len(entries) != 1 || entries[0].Overlay == nil {
			t.Fatalf("entries=%+v err=%v", entries, err)
		}
		ov := entries[0].Overlay
		if ov.Mode != wantMode || ov.Profile != ProfileStrict || ov.AnomalyThreshold != 4 ||
			ov.BodyInspectMaxBytes != 16384 || ov.BodyTruncatedAction != TruncatedBodyAllowSilent ||
			len(ov.DisabledGroups) != 1 || ov.BlockResponse == nil || ov.BlockResponse.StatusCode != 451 {
			t.Fatalf("structured overlay wiped on mode=%s toggle: %+v", wantMode, ov)
		}
	}

	// Node bulk mode-all toggle preserves structured overlay across deny, observe, and off.
	for _, nextMode := range []string{ModeDeny, ModeOff, ModeObserve} {
		rec = httptest.NewRecorder()
		controller.ServeHTTP(rec, uiJSONRequest(http.MethodPost, "/api/entries/mode-all", fmt.Sprintf(`{"agent_id":"agent-1","mode":%q}`, nextMode)))
		if rec.Code != http.StatusOK {
			t.Fatalf("mode-all %s code=%d body=%s", nextMode, rec.Code, rec.Body.String())
		}
		assertStructuredIntact(nextMode)
	}
}

func TestManagedRuleEnabledTrueActivatesStrictRuleUnderBalanced(t *testing.T) {
	t.Parallel()
	controller := newUIController(t, uiControllerOptions{
		catalog: newMemoryCatalog(),
		config:  `{"default_mode":"deny","profile":"balanced"}`,
	})
	// Find a strict-only managed rule (e.g. managed-xss-expression).
	strictRuleID := "managed-xss-expression"
	if r, ok := managedRuleByID[strictRuleID]; !ok || r.MinProfile != ProfileStrict {
		t.Fatalf("expected %s to be strict-only", strictRuleID)
	}
	before := SimulateEvaluation(controller.currentConfig(), SimulateRequest{
		Method: "GET", Path: "/", Query: "q=expression(alert(1))",
	})
	if before.Action != "allow" {
		t.Fatalf("strict rule should be inactive under balanced before override: %+v", before)
	}

	// PUT {"enabled": true} activates it with mode=deny.
	rec := httptest.NewRecorder()
	controller.ServeHTTP(rec, uiJSONRequest(http.MethodPut, "/api/managed-rules/"+strictRuleID, `{"enabled":true}`))
	if rec.Code != http.StatusOK {
		t.Fatalf("enable strict rule code=%d body=%s", rec.Code, rec.Body.String())
	}
	if got := controller.currentConfig().RuleOverrides[strictRuleID].Mode; got != overrideDeny {
		t.Fatalf("enabled:true override mode = %q, want deny", got)
	}

	// PUT {"mode": "inherit"} reverts/deletes the override.
	rec = httptest.NewRecorder()
	controller.ServeHTTP(rec, uiJSONRequest(http.MethodPut, "/api/managed-rules/"+strictRuleID, `{"mode":"inherit"}`))
	if rec.Code != http.StatusOK {
		t.Fatalf("inherit strict rule code=%d body=%s", rec.Code, rec.Body.String())
	}
	if _, exists := controller.currentConfig().RuleOverrides[strictRuleID]; exists {
		t.Fatalf("mode:inherit should remove override: %+v", controller.currentConfig().RuleOverrides)
	}
}

type blockingConfigStore struct {
	started chan struct{}
	release chan struct{}
}

func (s *blockingConfigStore) StoreConfig(_ context.Context, _ Configuration) error {
	close(s.started)
	<-s.release
	return nil
}

func TestConcurrentConfigMutationsAndPostStopResurrectionGuard(t *testing.T) {
	t.Parallel()

	// 1. Concurrent rule additions must serialize without losing any updates.
	controller := newUIController(t, uiControllerOptions{catalog: newMemoryCatalog()})
	const workers = 20
	var wg sync.WaitGroup
	errs := make(chan error, workers)
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			rec := httptest.NewRecorder()
			body := fmt.Sprintf(`{"id":"conc-rule-%02d","conditions":[{"field":"path","operator":"prefix","value":"/c/%02d"}]}`, idx, idx)
			controller.ServeHTTP(rec, uiJSONRequest(http.MethodPost, "/api/rules", body))
			if rec.Code != http.StatusCreated {
				errs <- fmt.Errorf("worker %d code=%d body=%s", idx, rec.Code, rec.Body.String())
			}
		}(i)
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Fatal(err)
	}
	if got := len(controller.currentConfig().CustomRules); got != workers {
		t.Fatalf("concurrent mutations lost updates: got %d rules, want %d", got, workers)
	}

	// 2. Post-stop resurrection guard: in-flight StoreConfig completing after stop() must NOT repopulate c.config.
	store := &blockingConfigStore{started: make(chan struct{}), release: make(chan struct{})}
	stoppedCtrl := newUIController(t, uiControllerOptions{catalog: newMemoryCatalog(), configs: store})
	done := make(chan error, 1)
	go func() {
		done <- stoppedCtrl.addCustomRule(context.Background(), CustomRule{
			ID:         "late-rule",
			Conditions: []RuleCondition{{Field: "path", Operator: "contains", Value: "/late"}},
		})
	}()
	<-store.started
	if err := stoppedCtrl.stop(context.Background(), nil); err != nil {
		t.Fatal(err)
	}
	close(store.release)
	if err := <-done; err != ErrUnavailable {
		t.Fatalf("in-flight mutation across stop() error = %v, want ErrUnavailable", err)
	}
	if stoppedCtrl.uiReady() || len(stoppedCtrl.currentConfig().CustomRules) != 0 {
		t.Fatalf("stopped controller resurrected config: ready=%v cfg=%+v", stoppedCtrl.uiReady(), stoppedCtrl.currentConfig())
	}
}
