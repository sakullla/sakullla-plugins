package ippolicy

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	pluginsdk "github.com/sakullla/nginx-reverse-emby/plugin-sdk/go"
)

func activeUIController(t *testing.T, runtime RuntimeClient) *Controller {
	t.Helper()
	controller, err := NewController(ControllerConfig{PackageDigest: "package", ArtifactDigest: "artifact", Runtime: runtime})
	if err != nil {
		t.Fatal(err)
	}
	features := controlPlaneFeatures()
	if _, err := controller.Handshake(t.Context(), pluginsdk.RPCHandshakeRequest{ABI: pluginsdk.RPCABIV1, PluginID: PluginID, PluginVersion: PluginVersion, PackageDigest: "package", ArtifactDigest: "artifact", Generation: "generation", GrantedScopes: requiredGrants(), RequiredFeatures: features}); err != nil {
		t.Fatal(err)
	}
	config, _ := EncodeConfiguration(DefaultConfiguration())
	if response := controller.Prepare(t.Context(), pluginsdk.LifecycleRequest{Generation: "generation", Config: config}); response.Error != nil {
		t.Fatal(response.Error)
	}
	if response := controller.Activate(t.Context(), pluginsdk.LifecycleRequest{Generation: "generation"}); response.Error != nil {
		t.Fatal(response.Error)
	}
	return controller
}

func TestEntryRuleInteractionUsesHostListedEntries(t *testing.T) {
	for index, kind := range []string{pluginsdk.PolicyEntryHTTP, pluginsdk.PolicyEntryTCP, pluginsdk.PolicyEntryUDP, pluginsdk.PolicyEntryManagedTCP, pluginsdk.PolicyEntryManagedUDP} {
		t.Run(kind, func(t *testing.T) {
			token := fmt.Sprintf("entry-token-%012d", index+1)
			snapshot := entrySnapshot(kind, "entry-7", token)
			runtime := &runtimeStub{entries: []pluginsdk.PolicyEntrySnapshot{snapshot}}
			controller := activeUIController(t, runtime)
			body := fmt.Sprintf(`{"entry":{"node_id":"local","kind":%q,"id":"entry-7","token":%q},"rules":[{"id":"one","action":"deny","selector":{"type":"ip","value":"192.0.2.1"}},{"id":"two","action":"allow","selector":{"type":"cidr","value":"198.51.100.0/24"}}]}`, kind, token)
			stored := httptest.NewRecorder()
			controller.ServeHTTP(stored, uiRequest(http.MethodPost, "/api/entry-rules", body))
			if stored.Code != http.StatusOK {
				t.Fatalf("store status=%d body=%s", stored.Code, stored.Body.String())
			}
			mutation := runtime.policyCalls[len(runtime.policyCalls)-1]
			if mutation.Action != pluginsdk.PolicyControlReplaceEntry || mutation.Entry == nil || mutation.Entry.Token != token || len(mutation.Overlay) == 0 {
				t.Fatalf("entry mutation=%+v", mutation)
			}
			deleted := httptest.NewRecorder()
			controller.ServeHTTP(deleted, uiRequest(http.MethodPost, "/api/entry-rules", fmt.Sprintf(`{"entry":{"node_id":"local","kind":%q,"id":"entry-7","token":%q},"rules":[]}`, kind, token)))
			if deleted.Code != http.StatusOK {
				t.Fatalf("delete status=%d body=%s", deleted.Code, deleted.Body.String())
			}
		})
	}
}

func uiRequest(method, path, body string) *http.Request {
	request := httptest.NewRequest(method, path, strings.NewReader(body))
	request.Header.Set(pluginsdk.HeaderPluginActor, "panel/admin")
	request.Header.Set(pluginsdk.HeaderPluginOperationKey, "operation/ui-test")
	request.Header.Set("Content-Type", "application/json")
	return request
}

func TestDedicatedManagementPageAndVisibleRuntimeStates(t *testing.T) {
	entries := []pluginsdk.PolicyEntrySnapshot{
		entrySnapshot(pluginsdk.PolicyEntryHTTP, "http-1", "entry-token-000000000001"),
		entrySnapshot(pluginsdk.PolicyEntryTCP, "tcp-1", "entry-token-000000000002"),
		entrySnapshot(pluginsdk.PolicyEntryUDP, "udp-1", "entry-token-000000000003"),
		entrySnapshot(pluginsdk.PolicyEntryManagedTCP, "managed-tcp-1", "entry-token-000000000004"),
		entrySnapshot(pluginsdk.PolicyEntryManagedUDP, "managed-udp-1", "entry-token-000000000005"),
	}
	controller := activeUIController(t, &runtimeStub{entries: entries})
	page := httptest.NewRecorder()
	controller.ServeHTTP(page, httptest.NewRequest(http.MethodGet, "/", nil))
	for _, text := range []string{"IP 策略", "中国大陆省份白名单", "选择入口", "全局规则", "入口专属规则", "全局模式", "应用状态", "配置版本", "诊断事件"} {
		if page.Code != http.StatusOK || !strings.Contains(page.Body.String(), text) {
			t.Fatalf("page missing %q: %s", text, page.Body.String())
		}
	}
	html := page.Body.String()
	for _, text := range []string{
		`data-theme-mode="host"`,
		`script src="ui-kit.js"`,
		`href="ui-kit.css"`,
		`class="ip-status-strip"`,
		`id="dirty-badge"`,
		`id="readonly-badge"`,
		`id="save-bar"`,
		`class="ui-save-bar ip-save-bar"`,
		`<tbody id="rules">`,
		`<tbody id="entry-rules">`,
		`id="province-search"`,
		`id="entry-empty"`,
		`id="entry-empty-title"`,
		`id="denied-state"`,
		`id="load-error"`,
		`id="load-error-detail"`,
		`id="province-empty"`,
		`id="events-empty"`,
		`href="#global-behavior"`,
		`href="#global-rules"`,
		`href="#province-whitelist"`,
		`role="tablist"`,
		`aria-controls="tab-global"`,
		`aria-controls="tab-entry"`,
		`aria-controls="tab-data"`,
		`aria-controls="tab-events"`,
	} {
		if !strings.Contains(html, text) {
			t.Fatalf("page missing %q", text)
		}
	}
	order := []string{"ui-kit.js", "ui-kit.css", "style.css", "app.js"}
	for index := 1; index < len(order); index++ {
		if strings.Index(html, order[index-1]) >= strings.Index(html, order[index]) {
			t.Fatalf("asset load order must be ui-kit.js -> ui-kit.css -> style.css -> app.js")
		}
	}
	for _, asset := range []string{"/ui-kit.css", "/ui-kit.js"} {
		response := httptest.NewRecorder()
		controller.ServeHTTP(response, httptest.NewRequest(http.MethodGet, asset, nil))
		if response.Code != http.StatusOK || response.Body.Len() == 0 {
			t.Fatalf("asset %s status=%d body=%s", asset, response.Code, response.Body.String())
		}
	}
	css, err := uiAssets.ReadFile("assets/ui/style.css")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(css), `[data-theme-family="dark"]`) {
		t.Fatal("style.css must style dark details through data-theme-family")
	}
	if strings.Contains(string(css), `[data-theme="dark"]`) {
		t.Fatal("style.css must not declare its own data-theme dark palette")
	}

	denied := httptest.NewRecorder()
	controller.ServeHTTP(denied, httptest.NewRequest(http.MethodGet, "/api/state", nil))
	if denied.Code != http.StatusForbidden || !strings.Contains(denied.Body.String(), ErrUnauthorized.Error()) {
		t.Fatalf("denied=%d %s", denied.Code, denied.Body.String())
	}

	state := httptest.NewRecorder()
	controller.ServeHTTP(state, uiRequest(http.MethodGet, "/api/state?node_id=local", ""))
	var payload APIResponse
	if err := json.Unmarshal(state.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	if state.Code != http.StatusOK || !payload.Ready || len(payload.Provinces) != 31 || payload.Policy == nil || len(payload.Entries) != 5 || !payload.Access.CanRead || !payload.Access.CanWrite {
		t.Fatalf("state=%d %+v", state.Code, payload)
	}
	selected := httptest.NewRecorder()
	controller.ServeHTTP(selected, uiRequest(http.MethodGet, "/api/state?entry_token=entry-token-000000000001", ""))
	if err := json.Unmarshal(selected.Body.Bytes(), &payload); err != nil || payload.Entry == nil || payload.Entry.Entry == nil || payload.Entry.Entry.Token != entries[0].Entry.Token || payload.EntryOverlay == nil {
		t.Fatalf("selected entry state=%d %+v err=%v", selected.Code, payload, err)
	}
	stale := httptest.NewRecorder()
	controller.ServeHTTP(stale, uiRequest(http.MethodGet, "/api/state?entry_token=entry-token-000000000099", ""))
	payload = APIResponse{}
	if err := json.Unmarshal(stale.Body.Bytes(), &payload); err != nil || len(payload.Issues) == 0 || payload.Entry != nil {
		t.Fatalf("stale selected entry=%d %+v err=%v", stale.Code, payload, err)
	}
}

func TestUIRejectsUnknownAndOversizedWritesWithoutMutation(t *testing.T) {
	controller := activeUIController(t, &runtimeStub{})
	unknown := httptest.NewRecorder()
	controller.ServeHTTP(unknown, uiRequest(http.MethodPost, "/api/config", `{"mode":"observe","config":{},"unknown":true}`))
	if unknown.Code != http.StatusBadRequest {
		t.Fatalf("unknown=%d %s", unknown.Code, unknown.Body.String())
	}
	entryRules := httptest.NewRecorder()
	controller.ServeHTTP(entryRules, uiRequest(http.MethodPost, "/api/config", `{"mode":"observe","config":{"schema":"sakullla.ip-policy/v1","default_action":"allow","datasets":[],"province_whitelist":[],"rules":[],"entry_rules":[]}}`))
	if entryRules.Code != http.StatusBadRequest {
		t.Fatalf("entry_rules config=%d %s", entryRules.Code, entryRules.Body.String())
	}
	oversized := httptest.NewRecorder()
	controller.ServeHTTP(oversized, uiRequest(http.MethodPost, "/api/config", strings.Repeat("x", pluginsdk.PluginHostPayloadMaxBytes+1)))
	if oversized.Code != http.StatusBadRequest {
		t.Fatalf("oversized=%d", oversized.Code)
	}
}

func TestStateDistinguishesEmptyHostListAndPolicyDenial(t *testing.T) {
	empty := activeUIController(t, &runtimeStub{entries: []pluginsdk.PolicyEntrySnapshot{}})
	emptyResponse := httptest.NewRecorder()
	empty.ServeHTTP(emptyResponse, uiRequest(http.MethodGet, "/api/state", ""))
	var payload APIResponse
	if err := json.Unmarshal(emptyResponse.Body.Bytes(), &payload); err != nil || emptyResponse.Code != http.StatusOK || payload.Entries == nil || len(payload.Entries) != 0 {
		t.Fatalf("empty list status=%d payload=%+v err=%v", emptyResponse.Code, payload, err)
	}

	denied := activeUIController(t, &runtimeStub{policyErr: &pluginsdk.RuntimeError{Code: pluginsdk.ErrorPermissionDenied, Message: "denied"}})
	deniedResponse := httptest.NewRecorder()
	denied.ServeHTTP(deniedResponse, uiRequest(http.MethodGet, "/api/state", ""))
	if deniedResponse.Code != http.StatusForbidden || !strings.Contains(deniedResponse.Body.String(), ErrUnauthorized.Error()) {
		t.Fatalf("policy denial=%d %s", deniedResponse.Code, deniedResponse.Body.String())
	}
}

var _ = context.Background

func TestUIKeepsTouchTargetsAndFailureFeedbackReadable(t *testing.T) {
	css, err := uiAssets.ReadFile("assets/ui/style.css")
	if err != nil {
		t.Fatal(err)
	}
	for name, pattern := range map[string]string{
		"node option rows":   `(?s)\.picker-options button \{[^}]*min-height: var\(--ui-touch\);`,
		"node status chips":  `(?s)\.chips button \{[^}]*min-height: var\(--ui-touch\);`,
		"narrow rule layout": `\.ip-rule-table \.ip-type-col`,
	} {
		if !regexp.MustCompile(pattern).Match(css) {
			t.Fatalf("style.css is missing the %s contract", name)
		}
	}
	if strings.Contains(string(css), "--ui-control-height-sm") {
		t.Fatal("style.css must not override the kit control height for the node sort select")
	}
	app, err := uiAssets.ReadFile("assets/ui/app.js")
	if err != nil {
		t.Fatal(err)
	}
	for _, text := range []string{
		`setAttribute("aria-busy"`,
		`removeAttribute("aria-busy")`,
		"网络连接失败",
		"删除后立即对该入口生效，且无法撤销",
		`$("#load-error-detail")`,
		`$("#event-path")`,
		`$("#event-window")`,
	} {
		if !strings.Contains(string(app), text) {
			t.Fatalf("app.js is missing %q", text)
		}
	}
}

func TestStateForwardsEventPathAndTimeFilters(t *testing.T) {
	runtime := &runtimeStub{
		events: []pluginsdk.PolicyEvent{
			{
				Code:        "ip.rule_match",
				Disposition: "deny",
				Reason:      "rule_matched",
				CreatedAt:   "2026-10-17T08:15:00Z",
				Path:        "/api/v1/login",
				AgentID:     "local",
			},
		},
	}
	controller := activeUIController(t, runtime)
	rec := httptest.NewRecorder()
	controller.ServeHTTP(rec, uiRequest(http.MethodGet, "/api/state?node_id=local&path=/api/v1&since=2026-10-17T08:00:00Z&disposition=deny", ""))
	if rec.Code != http.StatusOK {
		t.Fatalf("state status=%d body=%s", rec.Code, rec.Body.String())
	}
	var payload APIResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	if runtime.lastEventCall.AgentID != "local" || runtime.lastEventCall.Path != "/api/v1" || runtime.lastEventCall.Since != "2026-10-17T08:00:00Z" || runtime.lastEventCall.Disposition != "deny" {
		t.Fatalf("event.list request = %+v", runtime.lastEventCall)
	}
	if len(payload.Events) != 1 || payload.Events[0].Path != "/api/v1/login" || payload.Events[0].CreatedAt != "2026-10-17T08:15:00Z" {
		t.Fatalf("events = %+v", payload.Events)
	}
}

func TestStateScopedIncludeFlagsAndParallelDatasetOrder(t *testing.T) {
	entries := []pluginsdk.PolicyEntrySnapshot{
		entrySnapshot(pluginsdk.PolicyEntryHTTP, "http-1", "entry-token-000000000001"),
	}
	runtime := &runtimeStub{
		entries: entries,
		events: []pluginsdk.PolicyEvent{
			{Code: "ip.rule_match", Disposition: "deny", AgentID: "local", CreatedAt: "2026-10-17T08:15:00Z"},
		},
	}
	controller := activeUIController(t, runtime)
	cfg := validConfiguration()
	cfg.Datasets = append(cfg.Datasets, DatasetDefinition{
		ID:       "country-data",
		SourceID: "dbip-country",
		Classifications: []ClassificationDefinition{
			{ID: "china", Name: "cn", Kind: pluginsdk.DatasetClassificationCountry},
		},
	})
	controller.rememberConfig(cfg)

	// 1) All flags false skips entries, datasets, and events host RPCs while keeping non-nil slices.
	rec := httptest.NewRecorder()
	controller.ServeHTTP(rec, uiRequest(http.MethodGet, "/api/state?node_id=local&include_entries=false&include_datasets=false&include_events=false", ""))
	if rec.Code != http.StatusOK {
		t.Fatalf("scoped state status=%d body=%s", rec.Code, rec.Body.String())
	}
	var payload APIResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	if !payload.Ready || payload.Policy == nil || payload.Entries == nil || len(payload.Entries) != 0 || payload.Datasets == nil || len(payload.Datasets) != 0 || payload.Bindings == nil || len(payload.Bindings) != 0 || payload.Events == nil || len(payload.Events) != 0 {
		t.Fatalf("scoped state payload = %+v", payload)
	}
	if len(runtime.policyCalls) != 1 || runtime.policyCalls[0].Action != pluginsdk.PolicyControlInspect || len(runtime.bindingCalls) != 0 || runtime.catalogCalls != 0 || runtime.statusCalls != 0 || runtime.eventCalls != 0 {
		t.Fatalf("scoped flags did not skip RPCs: policy=%d binding=%d catalog=%d status=%d events=%d", len(runtime.policyCalls), len(runtime.bindingCalls), runtime.catalogCalls, runtime.statusCalls, runtime.eventCalls)
	}

	// 2) Default (flags omitted) fetches all sections concurrently and preserves dataset order.
	recFull := httptest.NewRecorder()
	controller.ServeHTTP(recFull, uiRequest(http.MethodGet, "/api/state?node_id=local", ""))
	if recFull.Code != http.StatusOK {
		t.Fatalf("full state status=%d body=%s", recFull.Code, recFull.Body.String())
	}
	var full APIResponse
	if err := json.Unmarshal(recFull.Body.Bytes(), &full); err != nil {
		t.Fatal(err)
	}
	if len(full.Entries) != 1 || len(full.Datasets) != 2 || len(full.Bindings) != 2 || len(full.Events) != 1 {
		t.Fatalf("full state counts entries=%d datasets=%d bindings=%d events=%d", len(full.Entries), len(full.Datasets), len(full.Bindings), len(full.Events))
	}
	if full.Datasets[0].Definition.ID != "province-data" || full.Datasets[1].Definition.ID != "country-data" ||
		full.Bindings[0].SourceID != "dbip-cn-province" || full.Bindings[1].SourceID != "dbip-country" {
		t.Fatalf("dataset/binding order drifted: datasets=%+v bindings=%+v", full.Datasets, full.Bindings)
	}

	// 3) entry_token with include_entries=false still resolves entry safely via host list without returning entries slice.
	recEntry := httptest.NewRecorder()
	controller.ServeHTTP(recEntry, uiRequest(http.MethodGet, "/api/state?entry_token=entry-token-000000000001&include_entries=false&include_datasets=false&include_events=false", ""))
	if recEntry.Code != http.StatusOK {
		t.Fatalf("entry-only state status=%d body=%s", recEntry.Code, recEntry.Body.String())
	}
	var entryOnly APIResponse
	if err := json.Unmarshal(recEntry.Body.Bytes(), &entryOnly); err != nil {
		t.Fatal(err)
	}
	if entryOnly.Entry == nil || entryOnly.Entry.Entry == nil || entryOnly.Entry.Entry.Token != "entry-token-000000000001" || len(entryOnly.Entries) != 0 {
		t.Fatalf("entry-only payload = %+v", entryOnly)
	}
}
