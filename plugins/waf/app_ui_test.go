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
	"sync/atomic"
	"testing"
	"time"

	pluginsdk "github.com/sakullla/nginx-reverse-emby/plugin-sdk/go"
	"gopkg.in/yaml.v3"
)

func TestPluginYAMLDeclaresDedicatedManagementPage(t *testing.T) {
	t.Parallel()
	raw, err := os.ReadFile("plugin.yaml")
	if err != nil {
		t.Fatal(err)
	}
	text := string(raw)
	if strings.Contains(text, "ui_schema:") {
		t.Fatal("waf must not use ui.schema.json as the operator path")
	}
	if !strings.Contains(text, "ui.route") || !strings.Contains(text, "ui_route_id: waf") {
		t.Fatalf("plugin.yaml must declare ui.route: %s", text)
	}
	if !strings.Contains(text, "ui.nav.group: 安全") || !strings.Contains(text, "ui.nav.label: WAF 与 IP 访问控制") {
		t.Fatalf("plugin.yaml must declare host nav metadata: %s", text)
	}
	if !strings.Contains(text, "host_scope: control-plane") {
		t.Fatal("primary host_scope must be control-plane")
	}
	if !strings.Contains(text, "kind: wasm-policy") {
		t.Fatal("plugin.yaml must nest wasm-policy on the Agent face")
	}
	if !strings.Contains(text, "policy_kind: waf") {
		t.Fatal("plugin.yaml must declare policy_kind waf")
	}
	if !strings.Contains(text, "artifacts/waf.wasm") {
		t.Fatal("plugin.yaml must declare artifacts/waf.wasm")
	}
	if !strings.Contains(text, "http.request") {
		t.Fatal("plugin.yaml must declare http.request")
	}
	for _, asset := range []string{
		"assets/ui/index.html",
		"assets/ui/app.js",
		"assets/ui/style.css",
		"assets/ui/ui-kit.css",
		"assets/ui/ui-kit.js",
	} {
		if !strings.Contains(text, asset) {
			t.Fatalf("plugin.yaml must declare frontend asset %s below assets/", asset)
		}
	}
	var manifest pluginsdk.Manifest
	if err := yaml.Unmarshal(raw, &manifest); err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(manifest.UISchema) != "" {
		t.Fatalf("waf must not declare ui_schema: %q", manifest.UISchema)
	}
	if manifest.Runtime.Kind != pluginsdk.RuntimeRPCService || manifest.Runtime.HostScope != pluginsdk.HostScopeControlPlane {
		t.Fatalf("control-plane rpc face = %+v", manifest.Runtime)
	}
	if manifest.Runtime.PolicyKind != "waf" {
		t.Fatalf("policy_kind = %q", manifest.Runtime.PolicyKind)
	}
	if pluginsdk.RuntimeProjectsAgentRPC(manifest.Runtime) {
		t.Fatalf("waf must not project Agent RPC: %+v", manifest.Runtime)
	}
	if !pluginsdk.RuntimeProjectsControlPlaneUIAndAgentPolicy(manifest.Runtime) {
		t.Fatalf("dual-face runtime = %+v", manifest.Runtime)
	}
	if manifest.UIRouteID != "waf" {
		t.Fatalf("ui_route_id = %q", manifest.UIRouteID)
	}
	hasUIRoute, hasHTTPRequest := false, false
	for _, point := range manifest.ExtensionPoints {
		switch point {
		case pluginsdk.ExtensionUIRoute:
			hasUIRoute = true
		case pluginsdk.ExtensionHTTPRequest:
			hasHTTPRequest = true
		}
	}
	if !hasUIRoute || !hasHTTPRequest {
		t.Fatalf("extension_points = %v", manifest.ExtensionPoints)
	}
	projection, ok := pluginsdk.ProjectAgentPolicy(manifest)
	if !ok {
		t.Fatal("waf must project Agent policy")
	}
	if len(projection.ExtensionPoints) != 1 || projection.ExtensionPoints[0] != pluginsdk.ExtensionHTTPRequest {
		t.Fatalf("PolicyStage must keep http.request and omit ui.route: %#v", projection.ExtensionPoints)
	}
}

func TestManagementPageServesChineseCopy(t *testing.T) {
	t.Parallel()
	controller := newUIController(t, uiControllerOptions{})
	page := httptest.NewRecorder()
	controller.ServeHTTP(page, uiRequest(http.MethodGet, "/", ""))
	body := page.Body.String()
	if page.Code != http.StatusOK || !strings.Contains(body, `id="waf-app"`) || !strings.Contains(body, "WAF 与 IP 访问控制") {
		t.Fatalf("page status=%d body=%s", page.Code, body)
	}
	if strings.Contains(body, "{{") {
		t.Fatalf("page still has templates: %s", body)
	}
}

func TestManagementPageUsesSharedKitAndKeepsTaskAnchors(t *testing.T) {
	t.Parallel()

	rawPage, err := os.ReadFile("assets/ui/index.html")
	if err != nil {
		t.Fatal(err)
	}
	page := string(rawPage)
	for _, want := range []string{
		`src="ui-kit.js"`,
		`href="ui-kit.css"`,
		`data-theme-mode="host"`,
		`data-ui-tabs`,
		`id="event-dialog"`,
		`id="event-list"`,
		`id="event-empty"`,
		`id="entry-list"`,
		`id="rule-dialog"`,
		`ui-table`,
		`ui-dialog`,
	} {
		if !strings.Contains(page, want) {
			t.Fatalf("management page missing %q", want)
		}
	}

	rawScript, err := os.ReadFile("assets/ui/app.js")
	if err != nil {
		t.Fatal(err)
	}
	script := string(rawScript)
	if strings.Contains(script, "applyHostTheme") || strings.Contains(script, `document.documentElement.setAttribute("data-theme"`) {
		t.Fatal("page must defer theme resolution to ui-kit.js host mode")
	}

	rawStyle, err := os.ReadFile("assets/ui/style.css")
	if err != nil {
		t.Fatal(err)
	}
	style := string(rawStyle)
	if strings.Contains(style, "--color-") {
		t.Fatal("style.css must use --ui-* kit tokens instead of legacy --color-* tokens")
	}
	if !strings.Contains(style, "var(--ui-") {
		t.Fatal("style.css must consume kit tokens")
	}
}

func TestLoadAgentsKeepsLocalAgents(t *testing.T) {
	t.Parallel()
	script, err := os.ReadFile("assets/ui/app.js")
	if err != nil {
		t.Fatal(err)
	}
	text := string(script)
	if !strings.Contains(text, "const loadAgents") {
		t.Fatal("loadAgents missing")
	}
	if strings.Contains(text, "is_local") || strings.Contains(text, `mode !== "local"`) || strings.Contains(text, "mode != \"local\"") {
		t.Fatal("loadAgents must keep local agents that own HTTP entries")
	}
	if !strings.Contains(text, "agent.id") {
		t.Fatal("loadAgents must still require an agent id")
	}
}

func TestManagementPageListsHTTPEntriesAsObserve(t *testing.T) {
	t.Parallel()
	catalog := newMemoryCatalog()
	catalog.entries["agent-1"] = []HTTPEntry{{
		RuleRef: "12", FrontendURL: "http://app.example.com", Backend: "127.0.0.1:8096", Enabled: true, Mode: ModeObserve, Attached: true,
	}}
	controller := newUIController(t, uiControllerOptions{catalog: catalog})
	listed := httptest.NewRecorder()
	controller.ServeHTTP(listed, uiRequest(http.MethodGet, "/api/state?agent_id=agent-1", ""))
	if listed.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", listed.Code, listed.Body.String())
	}
	payload := decodeWAFState(t, listed.Body.Bytes())
	if payload.DefaultMode != ModeObserve || len(payload.Entries) != 1 || payload.Entries[0].Mode != ModeObserve || payload.Entries[0].FrontendURL != "http://app.example.com" {
		t.Fatalf("state=%#v", payload)
	}
	if !payload.Access.CanRead || !payload.Access.CanWrite {
		t.Fatalf("access=%#v", payload.Access)
	}
}

func TestManagementPageSwitchesEntryOverlayAndSettings(t *testing.T) {
	t.Parallel()
	catalog := newMemoryCatalog()
	catalog.entries["agent-1"] = []HTTPEntry{
		{RuleRef: "12", FrontendURL: "http://app.example.com", Enabled: true, Mode: ModeObserve, Attached: true},
		{RuleRef: "13", FrontendURL: "http://other.example.com", Enabled: true, Mode: ModeObserve, Attached: true},
	}
	controller := newUIController(t, uiControllerOptions{catalog: catalog, overlays: catalog})
	switched := httptest.NewRecorder()
	controller.ServeHTTP(switched, uiJSONRequest(http.MethodPut, "/api/entries/12/overlay?agent_id=agent-1", `{"mode":"deny"}`))
	if switched.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", switched.Code, switched.Body.String())
	}
	listed := httptest.NewRecorder()
	controller.ServeHTTP(listed, uiRequest(http.MethodGet, "/api/entries?agent_id=agent-1", ""))
	if listed.Code != http.StatusOK {
		t.Fatalf("entries status=%d body=%s", listed.Code, listed.Body.String())
	}
	var entriesPayload struct {
		Ready       bool           `json:"ready"`
		Entries     []HTTPEntry    `json:"entries"`
		EntriesPage *wafPage       `json:"entries_page"`
		Coverage    map[string]int `json:"coverage"`
	}
	if err := json.Unmarshal(listed.Body.Bytes(), &entriesPayload); err != nil {
		t.Fatal(err)
	}
	if !entriesPayload.Ready || len(entriesPayload.Entries) != 2 || entriesPayload.EntriesPage == nil || entriesPayload.EntriesPage.Total != 2 {
		t.Fatalf("entries payload = %+v", entriesPayload)
	}
	if entriesPayload.Entries[0].Mode != ModeDeny || entriesPayload.Entries[1].Mode != ModeObserve {
		t.Fatalf("per-entry switch = %#v", entriesPayload.Entries)
	}
	if entriesPayload.Coverage["deny"] != 1 || entriesPayload.Coverage["observe"] != 1 {
		t.Fatalf("coverage = %#v", entriesPayload.Coverage)
	}

	global := httptest.NewRecorder()
	controller.ServeHTTP(global, uiJSONRequest(http.MethodPut, "/api/settings", `{"default_mode":"deny"}`))
	if global.Code != http.StatusOK || controller.currentConfig().DefaultMode != ModeDeny {
		t.Fatalf("global settings switch status=%d body=%s", global.Code, global.Body.String())
	}

	// Removed legacy write endpoints must return 404.
	for _, tc := range []struct {
		method, path string
	}{
		{http.MethodPost, "/api/mode"},
		{http.MethodPost, "/api/entries/mode"},
		{http.MethodPost, "/api/custom-rules"},
	} {
		rec := httptest.NewRecorder()
		controller.ServeHTTP(rec, uiJSONRequest(tc.method, tc.path, `{}`))
		if rec.Code != http.StatusNotFound {
			t.Fatalf("removed endpoint %s %s returned %d, want 404", tc.method, tc.path, rec.Code)
		}
	}
}

func TestManagementPageAddsExclusionAndCustomRule(t *testing.T) {
	t.Parallel()
	controller := newUIController(t, uiControllerOptions{catalog: newMemoryCatalog()})
	rule := httptest.NewRecorder()
	controller.ServeHTTP(rule, uiJSONRequest(http.MethodPost, "/api/rules", `{"id":"block-admin","conditions":[{"field":"path","operator":"contains","value":"/admin"}]}`))
	if rule.Code != http.StatusCreated || !strings.Contains(rule.Body.String(), `"id":"block-admin"`) {
		t.Fatalf("custom rule status=%d body=%s", rule.Code, rule.Body.String())
	}
	exclusion := httptest.NewRecorder()
	controller.ServeHTTP(exclusion, uiJSONRequest(http.MethodPost, "/api/exclusions", `{"rule_id":"block-admin","path_prefix":"/health"}`))
	if exclusion.Code != http.StatusCreated {
		t.Fatalf("exclusion status=%d body=%s", exclusion.Code, exclusion.Body.String())
	}
	cfg := controller.currentConfig()
	if len(cfg.CustomRules) != 1 || len(cfg.Exclusions) != 1 || cfg.Exclusions[0].PathPrefix != "/health" {
		t.Fatalf("config=%#v", cfg)
	}

	filled := newUIController(t, uiControllerOptions{catalog: newMemoryCatalog()})
	for index := 0; index < MaxRules; index++ {
		seeded := httptest.NewRecorder()
		filled.ServeHTTP(seeded, uiJSONRequest(http.MethodPost, "/api/rules", fmt.Sprintf(`{"id":"rule-%04d","conditions":[{"field":"path","operator":"contains","value":"ab"}]}`, index)))
		if seeded.Code != http.StatusCreated {
			t.Fatalf("seed %d status=%d body=%s", index, seeded.Code, seeded.Body.String())
		}
	}
	denied := httptest.NewRecorder()
	filled.ServeHTTP(denied, uiJSONRequest(http.MethodPost, "/api/rules", `{"id":"too-many-rules","conditions":[{"field":"path","operator":"contains","value":"ab"}]}`))
	if denied.Code != http.StatusBadRequest || !strings.Contains(denied.Body.String(), ErrBoundExceeded.Error()) {
		t.Fatalf("bound status=%d body=%s", denied.Code, denied.Body.String())
	}
	if len(filled.currentConfig().CustomRules) != MaxRules {
		t.Fatalf("bound mutated config=%#v", filled.currentConfig())
	}
}

func TestManagementPageShowsMatchAndSkipEvents(t *testing.T) {
	t.Parallel()
	catalog := newMemoryCatalog()
	catalog.events = []SecurityEvent{
		{Site: "app.example.com", RuleID: "path-traversal", Digest: "abc", Disposition: ModeObserve, Reason: "rule_matched"},
		{Site: "app.example.com", RuleID: "body-xss", Digest: "def", Disposition: ModeObserve, Reason: "body_window_skipped"},
	}
	controller := newUIController(t, uiControllerOptions{catalog: catalog, events: catalog})
	listed := httptest.NewRecorder()
	controller.ServeHTTP(listed, uiRequest(http.MethodGet, "/api/state?agent_id=agent-1", ""))
	body := listed.Body.String()
	if listed.Code != http.StatusOK || !strings.Contains(body, `"rule_id":"path-traversal"`) || !strings.Contains(body, `"reason":"body_window_skipped"`) {
		t.Fatalf("events status=%d body=%s", listed.Code, body)
	}
	payload := decodeWAFState(t, listed.Body.Bytes())
	eventsJSON, err := json.Marshal(payload.Events)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(eventsJSON), "<script") || strings.Contains(string(eventsJSON), "127.0.0.1") {
		t.Fatalf("event payload leaked request content: %s", eventsJSON)
	}
}

func TestManagementPageVisibleEmptyDeniedUnavailable(t *testing.T) {
	t.Parallel()
	empty := newUIController(t, uiControllerOptions{catalog: newMemoryCatalog()})
	listed := httptest.NewRecorder()
	empty.ServeHTTP(listed, uiRequest(http.MethodGet, "/api/state?agent_id=agent-1", ""))
	payload := decodeWAFState(t, listed.Body.Bytes())
	if listed.Code != http.StatusOK || payload.Notice != emptyEntriesNotice || len(payload.Entries) != 0 {
		t.Fatalf("empty status=%d payload=%#v", listed.Code, payload)
	}

	denied := httptest.NewRecorder()
	empty.ServeHTTP(denied, httptest.NewRequest(http.MethodGet, "/api/state?agent_id=agent-1", nil))
	if denied.Code != http.StatusForbidden || !strings.Contains(denied.Body.String(), deniedMessage) {
		t.Fatalf("denied status=%d body=%s", denied.Code, denied.Body.String())
	}

	unavailable := newUIController(t, uiControllerOptions{})
	failed := httptest.NewRecorder()
	unavailable.ServeHTTP(failed, uiRequest(http.MethodGet, "/api/state?agent_id=agent-1", ""))
	if failed.Code != http.StatusServiceUnavailable || !strings.Contains(failed.Body.String(), ErrPolicyUnavailable.Error()) {
		t.Fatalf("unavailable status=%d body=%s", failed.Code, failed.Body.String())
	}

	invalid := newMemoryCatalog()
	invalid.entries["agent-1"] = []HTTPEntry{{
		RuleRef: "12", FrontendURL: "http://app.example.com", OverlayInvalid: true, Notice: invalidOverlayNotice,
	}}
	broken := newUIController(t, uiControllerOptions{catalog: invalid})
	overlay := httptest.NewRecorder()
	broken.ServeHTTP(overlay, uiRequest(http.MethodGet, "/api/state?agent_id=agent-1", ""))
	got := decodeWAFState(t, overlay.Body.Bytes())
	if overlay.Code != http.StatusOK || len(got.Entries) != 1 || !got.Entries[0].OverlayInvalid || got.Entries[0].Notice != invalidOverlayNotice {
		t.Fatalf("invalid overlay=%#v", got.Entries)
	}

	detached := newMemoryCatalog()
	detached.entries["agent-1"] = []HTTPEntry{{
		RuleRef: "12", FrontendURL: "http://app.example.com", Enabled: true,
	}}
	unattached := newUIController(t, uiControllerOptions{catalog: detached})
	listedDetached := httptest.NewRecorder()
	unattached.ServeHTTP(listedDetached, uiRequest(http.MethodGet, "/api/state?agent_id=agent-1", ""))
	detachedPayload := decodeWAFState(t, listedDetached.Body.Bytes())
	if listedDetached.Code != http.StatusOK || len(detachedPayload.Entries) != 1 || detachedPayload.Entries[0].Attached || detachedPayload.Entries[0].Notice != notAttachedNotice {
		t.Fatalf("unattached=%#v", detachedPayload.Entries)
	}
}

func TestManagementPageFailsWhenExecutionContractsMissing(t *testing.T) {
	t.Parallel()
	catalog := newMemoryCatalog()
	catalog.entries["agent-1"] = []HTTPEntry{{
		RuleRef: "12", FrontendURL: "http://app.example.com", Enabled: true, Mode: ModeObserve, Attached: true,
	}}
	withoutOverlay := newUIController(t, uiControllerOptions{catalog: catalog})
	switched := httptest.NewRecorder()
	withoutOverlay.ServeHTTP(switched, uiJSONRequest(http.MethodPut, "/api/entries/12/overlay?agent_id=agent-1", `{"mode":"deny"}`))
	if switched.Code != http.StatusServiceUnavailable || !strings.Contains(switched.Body.String(), ErrUnavailable.Error()) {
		t.Fatalf("missing overlay writer status=%d body=%s", switched.Code, switched.Body.String())
	}

	withoutConfig := newUIController(t, uiControllerOptions{catalog: newMemoryCatalog(), omitConfig: true})
	rule := httptest.NewRecorder()
	withoutConfig.ServeHTTP(rule, uiJSONRequest(http.MethodPost, "/api/rules", `{"id":"block-admin","conditions":[{"field":"path","operator":"contains","value":"/admin"}]}`))
	if rule.Code != http.StatusServiceUnavailable || !strings.Contains(rule.Body.String(), ErrUnavailable.Error()) {
		t.Fatalf("missing config store status=%d body=%s", rule.Code, rule.Body.String())
	}
	if len(withoutConfig.currentConfig().CustomRules) != 0 {
		t.Fatalf("failed persist mutated config=%#v", withoutConfig.currentConfig())
	}

	withoutEvents := newUIController(t, uiControllerOptions{catalog: newMemoryCatalog(), omitEvents: true})
	listed := httptest.NewRecorder()
	withoutEvents.ServeHTTP(listed, uiRequest(http.MethodGet, "/api/state?agent_id=agent-1", ""))
	if listed.Code != http.StatusOK || !strings.Contains(listed.Body.String(), ErrUnavailable.Error()) {
		t.Fatalf("missing events status=%d body=%s", listed.Code, listed.Body.String())
	}
}

func TestModeAllWritesOnlyAttachedEnabledEntriesWithoutTouchingGlobalConfig(t *testing.T) {
	t.Parallel()

	t.Run("missing OverlayWriter", func(t *testing.T) {
		t.Parallel()
		catalog := newMemoryCatalog()
		catalog.entries["agent-1"] = []HTTPEntry{{
			RuleRef: "12", FrontendURL: "http://app.example.com", Enabled: true, Mode: ModeObserve, Attached: true,
		}}
		store := newMemoryConfigStore()
		controller := newUIController(t, uiControllerOptions{catalog: catalog, configs: store})
		failed := httptest.NewRecorder()
		controller.ServeHTTP(failed, uiJSONRequest(http.MethodPost, "/api/entries/mode-all", `{"agent_id":"agent-1","mode":"deny"}`))
		if failed.Code != http.StatusServiceUnavailable || !strings.Contains(failed.Body.String(), ErrUnavailable.Error()) {
			t.Fatalf("missing overlay writer status=%d body=%s", failed.Code, failed.Body.String())
		}
		if controller.currentConfig().DefaultMode != ModeObserve || store.snapshot().DefaultMode == ModeDeny {
			t.Fatalf("missing overlay writer persisted mode config=%#v store=%#v", controller.currentConfig(), store.snapshot())
		}
	})

	t.Run("SetMode error aborts cleanly", func(t *testing.T) {
		t.Parallel()
		catalog := newMemoryCatalog()
		catalog.entries["agent-1"] = []HTTPEntry{
			{RuleRef: "12", FrontendURL: "http://app.example.com", Enabled: true, Mode: ModeObserve, Attached: true},
			{RuleRef: "13", FrontendURL: "http://other.example.com", Enabled: true, Mode: ModeObserve, Attached: true},
		}
		store := newMemoryConfigStore()
		trace := &writeTrace{inner: catalog, store: store, fail: ErrUnavailable}
		controller := newUIController(t, uiControllerOptions{catalog: catalog, overlays: trace, configs: trace})
		failed := httptest.NewRecorder()
		controller.ServeHTTP(failed, uiJSONRequest(http.MethodPost, "/api/entries/mode-all", `{"agent_id":"agent-1","mode":"deny"}`))
		if failed.Code != http.StatusServiceUnavailable || !strings.Contains(failed.Body.String(), ErrUnavailable.Error()) {
			t.Fatalf("overlay error status=%d body=%s", failed.Code, failed.Body.String())
		}
		steps := trace.snapshot()
		if len(steps) == 0 || steps[0] != "overlay:12" {
			t.Fatalf("overlay error steps=%v", steps)
		}
		for _, step := range steps {
			if step == "config" {
				t.Fatalf("mode-all must not persist config steps=%v", steps)
			}
		}
	})

	t.Run("writes attached valid overlays including off", func(t *testing.T) {
		t.Parallel()
		catalog := newMemoryCatalog()
		catalog.entries["agent-1"] = []HTTPEntry{
			{RuleRef: "12", FrontendURL: "http://app.example.com", Enabled: true, Mode: ModeObserve, Attached: true},
			{RuleRef: "13", FrontendURL: "http://invalid.example.com", Enabled: true, OverlayInvalid: true, Notice: invalidOverlayNotice},
			{RuleRef: "", FrontendURL: "http://empty.example.com", Enabled: true, Mode: ModeObserve, Attached: true},
			{RuleRef: "14", FrontendURL: "http://detached.example.com", Enabled: true},
			{RuleRef: "15", FrontendURL: "http://other.example.com", Enabled: true, Mode: ModeObserve, Attached: true},
		}
		store := newMemoryConfigStore()
		trace := &writeTrace{inner: catalog, store: store}
		controller := newUIController(t, uiControllerOptions{catalog: catalog, overlays: trace, configs: trace})
		switched := httptest.NewRecorder()
		controller.ServeHTTP(switched, uiJSONRequest(http.MethodPost, "/api/entries/mode-all", `{"agent_id":"agent-1","mode":"off"}`))
		if switched.Code != http.StatusOK || controller.currentConfig().DefaultMode != ModeObserve {
			t.Fatalf("success status=%d body=%s config=%#v", switched.Code, switched.Body.String(), controller.currentConfig())
		}
		wantSteps := []string{"overlay:12", "overlay:15"}
		steps := trace.snapshot()
		if len(steps) != len(wantSteps) || steps[0] != wantSteps[0] || steps[1] != wantSteps[1] {
			t.Fatalf("success steps=%v want=%v", steps, wantSteps)
		}
		if catalog.entries["agent-1"][0].Mode != ModeOff || catalog.entries["agent-1"][4].Mode != ModeOff {
			t.Fatalf("success attached overlays=%#v", catalog.entries["agent-1"])
		}
	})
}

func TestManagementPageRejectsInvalidCustomRuleWithoutMutating(t *testing.T) {
	t.Parallel()
	controller := newUIController(t, uiControllerOptions{catalog: newMemoryCatalog()})
	denied := httptest.NewRecorder()
	controller.ServeHTTP(denied, uiJSONRequest(http.MethodPost, "/api/rules", `{"id":"BAD","conditions":[{"field":"path","operator":"contains","value":"ab"}]}`))
	if denied.Code != http.StatusBadRequest || !strings.Contains(denied.Body.String(), ErrInvalidRule.Error()) {
		t.Fatalf("status=%d body=%s", denied.Code, denied.Body.String())
	}
	if len(controller.currentConfig().CustomRules) != 0 {
		t.Fatalf("invalid rule mutated config=%#v", controller.currentConfig())
	}
}

func TestManagementPageRejectsInvalidIDsWithoutPersisting(t *testing.T) {
	t.Parallel()

	t.Run("digit-start custom ID", func(t *testing.T) {
		t.Parallel()
		store := newMemoryConfigStore()
		controller := newUIController(t, uiControllerOptions{catalog: newMemoryCatalog(), configs: store})
		denied := httptest.NewRecorder()
		controller.ServeHTTP(denied, uiJSONRequest(http.MethodPost, "/api/rules", `{"id":"1admin","conditions":[{"field":"path","operator":"contains","value":"ab"}]}`))
		if denied.Code != http.StatusBadRequest || !strings.Contains(denied.Body.String(), ErrInvalidRule.Error()) {
			t.Fatalf("status=%d body=%s", denied.Code, denied.Body.String())
		}
		if len(controller.currentConfig().CustomRules) != 0 || len(store.snapshot().CustomRules) != 0 {
			t.Fatalf("digit-start custom id persisted config=%#v store=%#v", controller.currentConfig(), store.snapshot())
		}
	})

	t.Run("invalid exclusion rule_id", func(t *testing.T) {
		t.Parallel()
		store := newMemoryConfigStore()
		controller := newUIController(t, uiControllerOptions{catalog: newMemoryCatalog(), configs: store})
		denied := httptest.NewRecorder()
		controller.ServeHTTP(denied, uiJSONRequest(http.MethodPost, "/api/exclusions", `{"rule_id":"1admin","path_prefix":"/health"}`))
		if denied.Code != http.StatusBadRequest || !strings.Contains(denied.Body.String(), ErrInvalidExclusion.Error()) {
			t.Fatalf("status=%d body=%s", denied.Code, denied.Body.String())
		}
		if len(controller.currentConfig().Exclusions) != 0 || len(store.snapshot().Exclusions) != 0 {
			t.Fatalf("invalid exclusion persisted config=%#v store=%#v", controller.currentConfig(), store.snapshot())
		}
	})

	t.Run("unknown exclusion rule_id", func(t *testing.T) {
		t.Parallel()
		store := newMemoryConfigStore()
		controller := newUIController(t, uiControllerOptions{catalog: newMemoryCatalog(), configs: store})
		denied := httptest.NewRecorder()
		controller.ServeHTTP(denied, uiJSONRequest(http.MethodPost, "/api/exclusions", `{"rule_id":"not-present","path_prefix":"/"}`))
		if denied.Code != http.StatusBadRequest || !strings.Contains(denied.Body.String(), ErrInvalidExclusion.Error()) {
			t.Fatalf("status=%d body=%s", denied.Code, denied.Body.String())
		}
		if len(controller.currentConfig().Exclusions) != 0 || len(store.snapshot().Exclusions) != 0 {
			t.Fatalf("unknown exclusion persisted config=%#v store=%#v", controller.currentConfig(), store.snapshot())
		}
	})

	t.Run("valid managed exclusion", func(t *testing.T) {
		t.Parallel()
		store := newMemoryConfigStore()
		controller := newUIController(t, uiControllerOptions{catalog: newMemoryCatalog(), configs: store})
		accepted := httptest.NewRecorder()
		controller.ServeHTTP(accepted, uiJSONRequest(http.MethodPost, "/api/exclusions", `{"rule_id":"managed-path-traversal","path_prefix":"/health"}`))
		if accepted.Code != http.StatusCreated {
			t.Fatalf("managed exclusion status=%d body=%s", accepted.Code, accepted.Body.String())
		}
		if len(store.snapshot().Exclusions) != 1 || store.snapshot().Exclusions[0].RuleID != "managed-path-traversal" {
			t.Fatalf("managed exclusion store=%#v", store.snapshot())
		}
	})

	t.Run("valid custom exclusion", func(t *testing.T) {
		t.Parallel()
		store := newMemoryConfigStore()
		controller := newUIController(t, uiControllerOptions{catalog: newMemoryCatalog(), configs: store})
		rule := httptest.NewRecorder()
		controller.ServeHTTP(rule, uiJSONRequest(http.MethodPost, "/api/rules", `{"id":"block-admin","conditions":[{"field":"path","operator":"contains","value":"/admin"}]}`))
		if rule.Code != http.StatusCreated {
			t.Fatalf("custom rule status=%d body=%s", rule.Code, rule.Body.String())
		}
		exclusion := httptest.NewRecorder()
		controller.ServeHTTP(exclusion, uiJSONRequest(http.MethodPost, "/api/exclusions", `{"rule_id":"block-admin","path_prefix":"/health"}`))
		if exclusion.Code != http.StatusCreated {
			t.Fatalf("custom exclusion status=%d body=%s", exclusion.Code, exclusion.Body.String())
		}
		stored := store.snapshot()
		if len(stored.CustomRules) != 1 || len(stored.Exclusions) != 1 || stored.Exclusions[0].RuleID != "block-admin" {
			t.Fatalf("custom exclusion store=%#v", stored)
		}
	})
}

type uiControllerOptions struct {
	catalog     HTTPEntryCatalog
	overlays    OverlayWriter
	events      EventSource
	configs     PolicyConfigStore
	policyState PolicyStateManager
	config      string
	omitConfig  bool
	omitEvents  bool
}

func newUIController(t *testing.T, opts uiControllerOptions) *Controller {
	t.Helper()
	config := opts.config
	if config == "" {
		config = `{"default_mode":"observe"}`
	}
	events := opts.events
	if events == nil && !opts.omitEvents {
		events = emptyEvents{}
	}
	configs := opts.configs
	if configs == nil && !opts.omitConfig {
		configs = newMemoryConfigStore()
	}
	controller, err := NewController(ControllerConfig{
		PackageDigest: "package", ArtifactDigest: "artifact",
		Catalog: opts.catalog, Overlays: opts.overlays, Events: events, Configs: configs, PolicyState: opts.policyState,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := controller.Handshake(context.Background(), pluginsdk.RPCHandshakeRequest{
		ABI: pluginsdk.RPCABIV1, PluginID: PluginID, PluginVersion: PluginVersion,
		PackageDigest: "package", ArtifactDigest: "artifact", GrantedScopes: requiredGrants(), RequiredFeatures: controlPlaneFeatures(), Generation: "generation-1",
	}); err != nil {
		t.Fatal(err)
	}
	if response := controller.Prepare(context.Background(), pluginsdk.LifecycleRequest{
		Generation: "generation-1", Config: []byte(config),
	}); response.Error != nil {
		t.Fatal(response.Error)
	}
	if response := controller.Activate(context.Background(), pluginsdk.LifecycleRequest{Generation: "generation-1"}); response.Error != nil {
		t.Fatal(response.Error)
	}
	return controller
}

func uiRequest(method, path, body string) *http.Request {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set(pluginsdk.HeaderPluginActor, "panel/admin")
	req.Header.Set(pluginsdk.HeaderPluginOperationKey, "operation/ui-test")
	return req
}

func uiJSONRequest(method, path, body string) *http.Request {
	req := uiRequest(method, path, body)
	req.Header.Set("Content-Type", "application/json")
	return req
}

func decodeWAFState(t *testing.T, raw []byte) wafAPIResponse {
	t.Helper()
	var payload wafAPIResponse
	if err := json.Unmarshal(raw, &payload); err != nil {
		t.Fatalf("decode %s: %v", raw, err)
	}
	return payload
}

type memoryCatalog struct {
	mu      sync.Mutex
	entries map[string][]HTTPEntry
	events  []SecurityEvent
}

func newMemoryCatalog() *memoryCatalog {
	return &memoryCatalog{entries: map[string][]HTTPEntry{}}
}

func (catalog *memoryCatalog) List(_ context.Context, agentID string) ([]HTTPEntry, error) {
	catalog.mu.Lock()
	defer catalog.mu.Unlock()
	return cloneEntries(catalog.entries[agentID]), nil
}

func (catalog *memoryCatalog) SetMode(_ context.Context, agentID, ruleRef, mode string) error {
	catalog.mu.Lock()
	defer catalog.mu.Unlock()
	entries := catalog.entries[agentID]
	for index := range entries {
		if entries[index].RuleRef == ruleRef {
			entries[index].Mode = mode
			catalog.entries[agentID] = entries
			return nil
		}
	}
	return ErrUnknownEntry
}

func (catalog *memoryCatalog) SetOverlay(_ context.Context, agentID, ruleRef string, overlay EntryOverlay) error {
	catalog.mu.Lock()
	defer catalog.mu.Unlock()
	entries := catalog.entries[agentID]
	for index := range entries {
		if entries[index].RuleRef == ruleRef {
			if overlay.IsEmpty() {
				entries[index].Overlay = nil
				entries[index].Mode = ""
			} else {
				cp := cloneEntryOverlay(&overlay)
				entries[index].Overlay = cp
				entries[index].Mode = overlay.Mode
			}
			catalog.entries[agentID] = entries
			return nil
		}
	}
	return ErrUnknownEntry
}

func (catalog *memoryCatalog) ListEvents(_ context.Context, _ string) ([]SecurityEvent, error) {
	catalog.mu.Lock()
	defer catalog.mu.Unlock()
	return cloneEvents(catalog.events), nil
}

type emptyEvents struct{}

func (emptyEvents) ListEvents(context.Context, string) ([]SecurityEvent, error) {
	return nil, nil
}

type memoryConfigStore struct {
	mu     sync.Mutex
	config Configuration
}

func newMemoryConfigStore() *memoryConfigStore {
	return &memoryConfigStore{}
}

func (store *memoryConfigStore) StoreConfig(_ context.Context, config Configuration) error {
	store.mu.Lock()
	defer store.mu.Unlock()
	store.config = cloneConfiguration(config)
	return nil
}

func (store *memoryConfigStore) snapshot() Configuration {
	store.mu.Lock()
	defer store.mu.Unlock()
	return cloneConfiguration(store.config)
}

type writeTrace struct {
	mu    sync.Mutex
	steps []string
	fail  error
	inner OverlayWriter
	store PolicyConfigStore
}

func (trace *writeTrace) SetMode(ctx context.Context, agentID, ruleRef, mode string) error {
	trace.mu.Lock()
	trace.steps = append(trace.steps, "overlay:"+ruleRef)
	fail := trace.fail
	inner := trace.inner
	trace.mu.Unlock()
	if fail != nil {
		return fail
	}
	if inner != nil {
		return inner.SetMode(ctx, agentID, ruleRef, mode)
	}
	return nil
}

func (trace *writeTrace) StoreConfig(ctx context.Context, config Configuration) error {
	trace.mu.Lock()
	trace.steps = append(trace.steps, "config")
	store := trace.store
	trace.mu.Unlock()
	if store != nil {
		return store.StoreConfig(ctx, config)
	}
	return nil
}

func (trace *writeTrace) snapshot() []string {
	trace.mu.Lock()
	defer trace.mu.Unlock()
	copied := make([]string, len(trace.steps))
	copy(copied, trace.steps)
	return copied
}

type countingConcurrentSource struct {
	listCalls  atomic.Int32
	eventCalls atomic.Int32
	barrier    bool
	listReady  chan struct{}
	eventReady chan struct{}
	entries    []HTTPEntry
	events     []SecurityEvent
}

func (s *countingConcurrentSource) List(ctx context.Context, _ string) ([]HTTPEntry, error) {
	s.listCalls.Add(1)
	if s.barrier {
		close(s.listReady)
		select {
		case <-s.eventReady:
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(2 * time.Second):
			return nil, fmt.Errorf("List did not overlap concurrently with ListEvents")
		}
	}
	return cloneEntries(s.entries), nil
}

func (s *countingConcurrentSource) ListEvents(ctx context.Context, _ string) ([]SecurityEvent, error) {
	s.eventCalls.Add(1)
	if s.barrier {
		close(s.eventReady)
		select {
		case <-s.listReady:
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(2 * time.Second):
			return nil, fmt.Errorf("ListEvents did not overlap concurrently with List")
		}
	}
	return cloneEvents(s.events), nil
}

func TestStateResponseFetchesEntriesAndEventsConcurrently(t *testing.T) {
	t.Parallel()
	source := &countingConcurrentSource{
		barrier:    true,
		listReady:  make(chan struct{}),
		eventReady: make(chan struct{}),
		entries:    []HTTPEntry{{RuleRef: "1", FrontendURL: "https://app.example.com", Enabled: true, Attached: true, Mode: ModeDeny}},
		events:     []SecurityEvent{{Site: "app.example.com", RuleID: "managed-sqli-union", Disposition: ModeDeny, Reason: "rule_matched"}},
	}
	controller := newUIController(t, uiControllerOptions{catalog: source, events: source})
	rec := httptest.NewRecorder()
	controller.ServeHTTP(rec, uiRequest(http.MethodGet, "/api/state?agent_id=agent-1", ""))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d body = %s", rec.Code, rec.Body.String())
	}
	payload := decodeWAFState(t, rec.Body.Bytes())
	if !payload.Ready || payload.Error != "" || len(payload.Entries) != 1 || !payload.EventsAvailable || len(payload.Events) != 1 {
		t.Fatalf("concurrent state = %+v", payload)
	}
	if source.listCalls.Load() != 1 || source.eventCalls.Load() != 1 {
		t.Fatalf("calls list=%d events=%d, want 1/1", source.listCalls.Load(), source.eventCalls.Load())
	}
}

func TestStateResponseScopedIncludeFlags(t *testing.T) {
	t.Parallel()
	source := &countingConcurrentSource{
		entries: []HTTPEntry{{RuleRef: "1", FrontendURL: "https://app.example.com", Enabled: true, Attached: true, Mode: ModeDeny}},
		events:  []SecurityEvent{{Site: "app.example.com", RuleID: "managed-sqli-union", Disposition: ModeDeny, Reason: "rule_matched"}},
	}
	controller := newUIController(t, uiControllerOptions{catalog: source, events: source})

	// 1. include_managed=false omits managed_rules while keeping entries & events.
	rec := httptest.NewRecorder()
	controller.ServeHTTP(rec, uiRequest(http.MethodGet, "/api/state?agent_id=agent-1&include_managed=false", ""))
	payload := decodeWAFState(t, rec.Body.Bytes())
	if rec.Code != http.StatusOK || len(payload.ManagedRules) != 0 || len(payload.Entries) != 1 || !payload.EventsAvailable || len(payload.Events) != 1 {
		t.Fatalf("include_managed=false payload = %+v", payload)
	}

	// 2. include_entries=false skips catalog.List and omits entries/coverage/entries_page.
	source.listCalls.Store(0)
	source.eventCalls.Store(0)
	rec = httptest.NewRecorder()
	controller.ServeHTTP(rec, uiRequest(http.MethodGet, "/api/state?agent_id=agent-1&include_entries=false&include_managed=false&page_size=10", ""))
	payload = decodeWAFState(t, rec.Body.Bytes())
	if rec.Code != http.StatusOK || source.listCalls.Load() != 0 || source.eventCalls.Load() != 1 {
		t.Fatalf("include_entries=false status=%d list=%d events=%d", rec.Code, source.listCalls.Load(), source.eventCalls.Load())
	}
	if len(payload.Entries) != 0 || payload.Coverage != nil || payload.EntriesPage != nil || !payload.EventsAvailable || payload.EventsPage == nil || payload.EventsPage.Total != 1 {
		t.Fatalf("include_entries=false payload = %+v", payload)
	}

	// 3. include_events=false skips events.ListEvents and omits events/events_page.
	source.listCalls.Store(0)
	source.eventCalls.Store(0)
	rec = httptest.NewRecorder()
	controller.ServeHTTP(rec, uiRequest(http.MethodGet, "/api/state?agent_id=agent-1&include_events=false&page_size=10", ""))
	payload = decodeWAFState(t, rec.Body.Bytes())
	if rec.Code != http.StatusOK || source.listCalls.Load() != 1 || source.eventCalls.Load() != 0 {
		t.Fatalf("include_events=false status=%d list=%d events=%d", rec.Code, source.listCalls.Load(), source.eventCalls.Load())
	}
	if len(payload.Entries) != 1 || payload.EntriesPage == nil || payload.EventsAvailable || payload.EventsPage != nil {
		t.Fatalf("include_events=false payload = %+v", payload)
	}

	// 4. Both include_entries=false and include_events=false perform zero host RPCs.
	source.listCalls.Store(0)
	source.eventCalls.Store(0)
	rec = httptest.NewRecorder()
	controller.ServeHTTP(rec, uiRequest(http.MethodGet, "/api/state?agent_id=agent-1&include_entries=false&include_events=false&include_managed=false", ""))
	payload = decodeWAFState(t, rec.Body.Bytes())
	if rec.Code != http.StatusOK || !payload.Ready || source.listCalls.Load() != 0 || source.eventCalls.Load() != 0 || len(payload.ManagedRules) != 0 {
		t.Fatalf("all false payload = %+v list=%d events=%d", payload, source.listCalls.Load(), source.eventCalls.Load())
	}
}

func TestProtectionSwitchesPreserveModesAndRules(t *testing.T) {
	store := newMemoryConfigStore()
	controller := newUIController(t, uiControllerOptions{catalog: newMemoryCatalog(), configs: store})
	for _, step := range []struct {
		body    string
		web, ip bool
	}{
		{`{"default_mode":"deny","profile":"strict","ip_enabled":false}`, true, false},
		{`{"web_enabled":false}`, false, false},
		{`{"ip_enabled":true}`, false, true},
		{`{"web_enabled":true}`, true, true},
	} {
		out := httptest.NewRecorder()
		controller.ServeHTTP(out, uiJSONRequest(http.MethodPut, "/api/settings", step.body))
		var result wafAPIResponse
		if out.Code != http.StatusOK || json.Unmarshal(out.Body.Bytes(), &result) != nil || result.WebEnabled != step.web || result.IPEnabled != step.ip {
			t.Fatalf("settings %s returned %d %s", step.body, out.Code, out.Body)
		}
		raw, err := json.Marshal(store.snapshot())
		if err != nil {
			t.Fatal(err)
		}
		roundTrip, err := ParseConfiguration(raw)
		if err != nil || roundTrip.WebDisabled == step.web || roundTrip.IPDisabled == step.ip || roundTrip.DefaultMode != ModeDeny || roundTrip.Profile != ProfileStrict {
			t.Fatalf("config after %s = %s, %v", step.body, raw, err)
		}
	}
}

func TestReadOnlyManagementRetainsInspectionAndRejectsMutations(t *testing.T) {
	t.Parallel()
	source := &countingConcurrentSource{}
	c := newUIController(t, uiControllerOptions{catalog: source, events: source, policyState: &overviewBanCounter{}})
	for _, projection := range []string{"false", "invalid"} {
		for _, tc := range []struct{ method, path string }{
			{http.MethodPut, "/api/settings"},
			{http.MethodPost, "/api/presets/apply"},
			{http.MethodDelete, "/api/rules/one"},
			{http.MethodPost, "/api/ip/entry-rules"},
			{http.MethodPost, "/api/ip/dataset"},
		} {
			req := uiJSONRequest(tc.method, tc.path, `{"web_enabled":false,"ip_enabled":false}`)
			req.Header.Set(pluginsdk.HeaderPluginCanWrite, projection)
			rec := httptest.NewRecorder()
			c.ServeHTTP(rec, req)
			if rec.Code != http.StatusForbidden {
				t.Fatalf("%s %s under %q: %d", tc.method, tc.path, projection, rec.Code)
			}
		}
	}
	for _, path := range []string{"/api/overview?section=controls", "/api/overview", "/api/state?agent_id=agent-1"} {
		req := uiRequest(http.MethodGet, path, "")
		req.Header.Set(pluginsdk.HeaderPluginCanWrite, "false")
		rec := httptest.NewRecorder()
		c.ServeHTTP(rec, req)
		var result struct {
			Access overviewAccess `json:"access"`
		}
		if json.Unmarshal(rec.Body.Bytes(), &result) != nil || rec.Code != http.StatusOK || !result.Access.CanRead || result.Access.CanWrite {
			t.Fatalf("read permission on %s = %+v status %d", path, result.Access, rec.Code)
		}
	}
	req := uiJSONRequest(http.MethodPost, "/api/simulate", `{"method":"GET","path":"/"}`)
	req.Header.Set(pluginsdk.HeaderPluginCanWrite, "false")
	rec := httptest.NewRecorder()
	c.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("read-only simulation = %d %s", rec.Code, rec.Body.String())
	}
}
