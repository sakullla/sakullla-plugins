package ippolicy

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	pluginsdk "github.com/sakullla/nginx-reverse-emby/plugin-sdk/go"
)

func activeUIController(t *testing.T, runtime RuntimeClient) *Controller {
	t.Helper()
	return NewController(runtime, DefaultConfiguration())
}

func TestEntryRuleInteractionInspectsOnlySelectedEntry(t *testing.T) {
	for index, kind := range []string{pluginsdk.PolicyEntryHTTP, pluginsdk.PolicyEntryTCP, pluginsdk.PolicyEntryUDP, pluginsdk.PolicyEntryManagedTCP, pluginsdk.PolicyEntryManagedUDP} {
		t.Run(kind, func(t *testing.T) {
			token := fmt.Sprintf("entry-token-%012d", index+1)
			snapshot := entrySnapshot(kind, "entry-7", token)
			runtime := &runtimeStub{entries: []pluginsdk.PolicyEntrySnapshot{snapshot}}
			controller := activeUIController(t, runtime)
			body := fmt.Sprintf(`{"entry":{"node_id":"local","kind":%q,"id":"entry-7","token":%q},"rules":[{"id":"one","action":"deny","selector":{"type":"ip","value":"192.0.2.1"}},{"id":"two","action":"allow","selector":{"type":"cidr","value":"198.51.100.0/24"}}]}`, kind, token)
			stored := httptest.NewRecorder()
			controller.ServeHTTP(stored, uiRequest(http.MethodPost, "/api/ip/entry-rules", body))
			if stored.Code != http.StatusOK {
				t.Fatalf("store status=%d body=%s", stored.Code, stored.Body.String())
			}
			mutation := runtime.policyCalls[len(runtime.policyCalls)-1]
			if mutation.Action != pluginsdk.PolicyControlReplaceEntry || mutation.Entry == nil || mutation.Entry.Token != token || len(mutation.Overlay) == 0 {
				t.Fatalf("entry mutation=%+v", mutation)
			}
			deleted := httptest.NewRecorder()
			controller.ServeHTTP(deleted, uiRequest(http.MethodPost, "/api/ip/entry-rules", fmt.Sprintf(`{"entry":{"node_id":"local","kind":%q,"id":"entry-7","token":%q},"rules":[]}`, kind, token)))
			if deleted.Code != http.StatusOK {
				t.Fatalf("delete status=%d body=%s", deleted.Code, deleted.Body.String())
			}
		})
	}
}

func TestEntryWriteBeyondFirstPage(t *testing.T) {
	runtime := &runtimeStub{}
	for i := 1; i <= pluginsdk.PolicyControlListMaxEntries+1; i++ {
		runtime.entries = append(runtime.entries, entrySnapshot(pluginsdk.PolicyEntryTCP, fmt.Sprint(i), fmt.Sprintf("entry-token-%012d", i)))
	}
	controller := activeUIController(t, runtime)
	entry := runtime.entries[len(runtime.entries)-1].Entry
	for i, action := range []string{"entry-rules", "entry-mode", "entry-mode"} {
		expected := pluginsdk.PolicySettingsVersion{Revision: uint64(2 + i), InstanceVersion: uint64(7 + i)}
		body := writeRequest{Entry: &entry, ExpectedVersion: &expected}
		switch i {
		case 0:
			body.Rules = []Rule{{ID: "one", Action: DefaultActionDeny, Selector: Selector{Type: "ip", Value: "192.0.2.7"}}}
		case 1:
			body.Mode = "enforce"
		case 2:
			body.Reset = true
		}
		rec := httptest.NewRecorder()
		controller.ServeHTTP(rec, uiRequest(http.MethodPost, "/api/ip/"+action, string(mustJSON(body))))
		if rec.Code != http.StatusOK || len(runtime.policyCalls) != 2 {
			t.Fatalf("%s: HTTP %d: %s, calls=%v", action, rec.Code, rec.Body.String(), runtime.policyCalls)
		}
		inspect, write := runtime.policyCalls[0], runtime.policyCalls[1]
		if inspect.Action != pluginsdk.PolicyControlInspect || inspect.Entry == nil || *inspect.Entry != entry ||
			write.Entry == nil || *write.Entry != entry || *write.ExpectedRevision != expected.Revision || *write.ExpectedInstanceVersion != expected.InstanceVersion {
			t.Fatalf("wrong target or version: %+v", runtime.policyCalls)
		}
		runtime.policyCalls = nil
	}
}

func TestIPWriteRejectsStaleBrowserState(t *testing.T) {
	snapshot := entrySnapshot(pluginsdk.PolicyEntryTCP, "65", "entry-token-000000000065")
	config := validConfiguration()
	for _, tc := range []struct {
		path string
		body writeRequest
	}{
		{"entry-rules", writeRequest{Entry: &snapshot.Entry, Rules: []Rule{{ID: "one", Action: DefaultActionDeny, Selector: Selector{Type: "ip", Value: "192.0.2.7"}}}}},
		{"entry-mode", writeRequest{Entry: &snapshot.Entry, Mode: "enforce"}},
		{"entry-reset", writeRequest{Entry: &snapshot.Entry, Reset: true}},
		{"config", writeRequest{Config: config, Mode: "observe"}},
		{"binding", writeRequest{Binding: &BindingMutation{SourceID: "dbip-cn-province", DatasetID: "province-data", Mode: "observe", Config: config}}},
	} {
		t.Run(tc.path, func(t *testing.T) {
			path := tc.path
			if path == "entry-reset" {
				path = "entry-mode"
			}
			for _, old := range []pluginsdk.PolicySettingsVersion{{Revision: 1, InstanceVersion: 7}, {Revision: 2, InstanceVersion: 6}} {
				host := &runtimeStub{entries: []pluginsdk.PolicyEntrySnapshot{snapshot}}
				rec := httptest.NewRecorder()
				body := tc.body
				body.ExpectedVersion = &old
				activeUIController(t, host).ServeHTTP(rec, uiRequest(http.MethodPost, "/api/ip/"+path, string(mustJSON(body))))
				if rec.Code != http.StatusConflict || len(host.policyCalls) != 1 || host.policyCalls[0].Action != pluginsdk.PolicyControlInspect || len(host.bindingCalls) != 0 {
					t.Fatalf("version=%+v status=%d body=%s calls=%v", old, rec.Code, rec.Body.String(), host.policyCalls)
				}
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

func TestIPManagementStateAndEntryAuthorization(t *testing.T) {
	entries := []pluginsdk.PolicyEntrySnapshot{
		entrySnapshot(pluginsdk.PolicyEntryHTTP, "http-1", "entry-token-000000000001"),
		entrySnapshot(pluginsdk.PolicyEntryTCP, "tcp-1", "entry-token-000000000002"),
		entrySnapshot(pluginsdk.PolicyEntryUDP, "udp-1", "entry-token-000000000003"),
		entrySnapshot(pluginsdk.PolicyEntryManagedTCP, "managed-tcp-1", "entry-token-000000000004"),
		entrySnapshot(pluginsdk.PolicyEntryManagedUDP, "managed-udp-1", "entry-token-000000000005"),
	}
	controller := activeUIController(t, &runtimeStub{entries: entries})
	denied := httptest.NewRecorder()
	controller.ServeHTTP(denied, httptest.NewRequest(http.MethodGet, "/api/ip/state", nil))
	if denied.Code != http.StatusForbidden || !strings.Contains(denied.Body.String(), ErrUnauthorized.Error()) {
		t.Fatalf("denied=%d %s", denied.Code, denied.Body.String())
	}

	state := httptest.NewRecorder()
	controller.ServeHTTP(state, uiRequest(http.MethodGet, "/api/ip/state?node_id=local", ""))
	var payload APIResponse
	if err := json.Unmarshal(state.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	if state.Code != http.StatusOK || !payload.Ready || len(payload.Provinces) != 31 || payload.Policy == nil || len(payload.Entries) != 5 || !payload.Access.CanRead || !payload.Access.CanWrite {
		t.Fatalf("state=%d %+v", state.Code, payload)
	}
	selected := httptest.NewRecorder()
	controller.ServeHTTP(selected, uiRequest(http.MethodGet, "/api/ip/state?entry_token=entry-token-000000000001", ""))
	if err := json.Unmarshal(selected.Body.Bytes(), &payload); err != nil || payload.Entry == nil || payload.Entry.Entry == nil || payload.Entry.Entry.Token != entries[0].Entry.Token || payload.EntryOverlay == nil {
		t.Fatalf("selected entry state=%d %+v err=%v", selected.Code, payload, err)
	}
	stale := httptest.NewRecorder()
	controller.ServeHTTP(stale, uiRequest(http.MethodGet, "/api/ip/state?entry_token=entry-token-000000000099", ""))
	payload = APIResponse{}
	if err := json.Unmarshal(stale.Body.Bytes(), &payload); err != nil || len(payload.Issues) == 0 || payload.Entry != nil {
		t.Fatalf("stale selected entry=%d %+v err=%v", stale.Code, payload, err)
	}
}

func TestUIRejectsUnknownAndOversizedWritesWithoutMutation(t *testing.T) {
	controller := activeUIController(t, &runtimeStub{})
	unknown := httptest.NewRecorder()
	controller.ServeHTTP(unknown, uiRequest(http.MethodPost, "/api/ip/config", `{"mode":"observe","config":{},"unknown":true}`))
	if unknown.Code != http.StatusBadRequest {
		t.Fatalf("unknown=%d %s", unknown.Code, unknown.Body.String())
	}
	entryRules := httptest.NewRecorder()
	controller.ServeHTTP(entryRules, uiRequest(http.MethodPost, "/api/ip/config", `{"mode":"observe","config":{"schema":"sakullla.ip-policy/v1","default_action":"allow","datasets":[],"province_whitelist":[],"rules":[],"entry_rules":[]}}`))
	if entryRules.Code != http.StatusBadRequest {
		t.Fatalf("entry_rules config=%d %s", entryRules.Code, entryRules.Body.String())
	}
	oversized := httptest.NewRecorder()
	controller.ServeHTTP(oversized, uiRequest(http.MethodPost, "/api/ip/config", strings.Repeat("x", pluginsdk.PluginHostPayloadMaxBytes+1)))
	if oversized.Code != http.StatusBadRequest {
		t.Fatalf("oversized=%d", oversized.Code)
	}
}

func TestStateDistinguishesEmptyHostListAndPolicyDenial(t *testing.T) {
	empty := activeUIController(t, &runtimeStub{entries: []pluginsdk.PolicyEntrySnapshot{}})
	emptyResponse := httptest.NewRecorder()
	empty.ServeHTTP(emptyResponse, uiRequest(http.MethodGet, "/api/ip/state", ""))
	var payload APIResponse
	if err := json.Unmarshal(emptyResponse.Body.Bytes(), &payload); err != nil || emptyResponse.Code != http.StatusOK || payload.Entries == nil || len(payload.Entries) != 0 {
		t.Fatalf("empty list status=%d payload=%+v err=%v", emptyResponse.Code, payload, err)
	}

	denied := activeUIController(t, &runtimeStub{policyErr: &pluginsdk.RuntimeError{Code: pluginsdk.ErrorPermissionDenied, Message: "denied"}})
	deniedResponse := httptest.NewRecorder()
	denied.ServeHTTP(deniedResponse, uiRequest(http.MethodGet, "/api/ip/state", ""))
	if deniedResponse.Code != http.StatusForbidden || !strings.Contains(deniedResponse.Body.String(), ErrUnauthorized.Error()) {
		t.Fatalf("policy denial=%d %s", deniedResponse.Code, deniedResponse.Body.String())
	}
}

var _ = context.Background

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
	controller.ServeHTTP(rec, uiRequest(http.MethodGet, "/api/ip/state?node_id=local&path=/api/v1&since=2026-10-17T08:00:00Z&disposition=deny", ""))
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
	controller.ServeHTTP(rec, uiRequest(http.MethodGet, "/api/ip/state?node_id=local&include_entries=false&include_datasets=false&include_events=false", ""))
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
	controller.ServeHTTP(recFull, uiRequest(http.MethodGet, "/api/ip/state?node_id=local", ""))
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
	controller.ServeHTTP(recEntry, uiRequest(http.MethodGet, "/api/ip/state?entry_token=entry-token-000000000001&include_entries=false&include_datasets=false&include_events=false", ""))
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

func TestReadOnlyIPStateProjectsWritePermission(t *testing.T) {
	c := activeUIController(t, &runtimeStub{})
	req := uiRequest(http.MethodGet, "/api/ip/state?node_id=local", "")
	req.Header.Set(pluginsdk.HeaderPluginCanWrite, "false")
	rec := httptest.NewRecorder()
	c.ServeHTTP(rec, req)
	var state APIResponse
	if json.Unmarshal(rec.Body.Bytes(), &state) != nil || rec.Code != http.StatusOK || !state.Access.CanRead || state.Access.CanWrite {
		t.Fatalf("read-only state = %+v status %d", state.Access, rec.Code)
	}
	req = uiRequest(http.MethodPost, "/api/ip/config", `{}`)
	req.Header.Set(pluginsdk.HeaderPluginCanWrite, "false")
	rec = httptest.NewRecorder()
	c.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("read-only update = %d", rec.Code)
	}
}
