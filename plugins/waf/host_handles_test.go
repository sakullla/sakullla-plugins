package waf

import (
	"context"
	"encoding/json"
	"strings"
	"sync"
	"testing"

	pluginsdk "github.com/sakullla/nginx-reverse-emby/plugin-sdk/go"
)

func TestHostListProjectsAttachmentFromPolicyRef(t *testing.T) {
	t.Parallel()
	host := newFakeHostRuntime()
	host.rules["agent-1"] = []pluginsdk.HTTPRuleListItem{
		{RuleRef: "11", FrontendURL: "http://plain.example.com", Backend: "127.0.0.1:8096", Enabled: true},
		{
			RuleRef: "12", FrontendURL: "http://app.example.com", Backend: "127.0.0.1:8096", Enabled: true,
			PolicyRef: &pluginsdk.PolicyRef{ID: "waf-instance", Overlay: json.RawMessage(`{"mode":"observe"}`)},
		},
		{
			RuleRef: "13", FrontendURL: "http://deny.example.com", Enabled: true,
			PolicyRef: &pluginsdk.PolicyRef{ID: "waf-instance", Overlay: json.RawMessage(`{"mode":"deny"}`)},
		},
		{
			RuleRef: "14", FrontendURL: "http://broken.example.com", Enabled: true,
			PolicyRef: &pluginsdk.PolicyRef{ID: "waf-instance", Overlay: json.RawMessage(`{"mode":"block"}`)},
		},
	}
	runtime := newHostCapabilityRuntime(host)
	entries, err := runtime.List(context.Background(), "agent-1")
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 4 {
		t.Fatalf("entries=%#v", entries)
	}
	if entries[0].Attached || entries[0].Mode != "" {
		t.Fatalf("bare rule must not be fabricated as attached observe: %#v", entries[0])
	}
	if !entries[1].Attached || entries[1].Mode != ModeObserve || entries[1].OverlayInvalid {
		t.Fatalf("observe overlay = %#v", entries[1])
	}
	if !entries[2].Attached || entries[2].Mode != ModeDeny {
		t.Fatalf("deny overlay = %#v", entries[2])
	}
	if !entries[3].Attached || !entries[3].OverlayInvalid || entries[3].Notice != invalidOverlayNotice {
		t.Fatalf("invalid overlay = %#v", entries[3])
	}
	if host.lastHTTPRule.Action != pluginsdk.HTTPRuleActionList || len(host.lastHTTPRule.Overlay) != 0 {
		t.Fatalf("list must not carry overlay: %#v", host.lastHTTPRule)
	}
}

func TestHostRuntimePersistsConfigOverlayAndEvents(t *testing.T) {
	t.Parallel()
	host := newFakeHostRuntime()
	host.rules["agent-1"] = []pluginsdk.HTTPRuleListItem{{
		RuleRef: "12", FrontendURL: "http://app.example.com", Enabled: true,
		PolicyRef: &pluginsdk.PolicyRef{ID: "waf-instance", Overlay: json.RawMessage(`{"mode":"observe"}`)},
	}}
	host.events = []pluginsdk.PolicyEvent{{
		Site: "app.example.com", Path: "/api/v1/search", RuleID: "path-traversal", Digest: "abc",
		Disposition: ModeObserve, Reason: "rule_matched", Code: hostWAFRuleMatchCode,
		CreatedAt: "2026-10-17T08:12:00Z",
	}}
	runtime := newHostCapabilityRuntime(host)
	if err := runtime.SetMode(context.Background(), "agent-1", "12", ModeDeny); err != nil {
		t.Fatal(err)
	}
	if host.lastHTTPRule.Action != pluginsdk.HTTPRuleActionCutover || len(host.lastHTTPRule.Overlay) == 0 {
		t.Fatalf("cutover must carry overlay: %#v", host.lastHTTPRule)
	}
	entries, err := runtime.List(context.Background(), "agent-1")
	if err != nil || len(entries) != 1 || entries[0].Mode != ModeDeny || !entries[0].Attached {
		t.Fatalf("overlay persist entries=%#v err=%v", entries, err)
	}
	config := Configuration{Mode: ModeDeny, CustomRules: []CustomRule{{ID: "block-admin", Target: "path", Needle: "/admin"}}}
	if err := runtime.StoreConfig(context.Background(), config); err != nil {
		t.Fatal(err)
	}
	if host.stored.Mode != ModeDeny || len(host.stored.CustomRules) != 1 || host.stored.CustomRules[0].ID != "block-admin" {
		t.Fatalf("instance config = %#v", host.stored)
	}
	if len(host.lastConfig.Config) == 0 {
		t.Fatalf("instance.config request = %#v", host.lastConfig)
	}
	events, err := runtime.ListEvents(context.Background(), "agent-1")
	if err != nil || len(events) != 1 || events[0].RuleID != "path-traversal" || events[0].Reason != "rule_matched" || events[0].Path != "/api/v1/search" || events[0].CreatedAt != "2026-10-17T08:12:00Z" {
		t.Fatalf("events=%#v err=%v", events, err)
	}
	if host.lastEventList.AgentID != "agent-1" || host.lastEventList.Code != hostWAFRuleMatchCode {
		t.Fatalf("event.list request = %#v", host.lastEventList)
	}
}

func TestHostRuntimeFailsVisiblyWhenContractsReject(t *testing.T) {
	t.Parallel()
	host := newFakeHostRuntime()
	host.reject = true
	runtime := newHostCapabilityRuntime(host)
	if err := runtime.SetMode(context.Background(), "agent-1", "12", ModeDeny); err != ErrUnavailable {
		t.Fatalf("SetMode error=%v", err)
	}
	if err := runtime.StoreConfig(context.Background(), Configuration{Mode: ModeObserve}); err != ErrUnavailable {
		t.Fatalf("StoreConfig error=%v", err)
	}
	if _, err := runtime.ListEvents(context.Background(), "agent-1"); err != ErrUnavailable {
		t.Fatalf("ListEvents error=%v", err)
	}
}

type fakeHostRuntime struct {
	mu            sync.Mutex
	rules         map[string][]pluginsdk.HTTPRuleListItem
	events        []pluginsdk.PolicyEvent
	stored        Configuration
	reject        bool
	operationIDs  []string
	lastHTTPRule  pluginsdk.HTTPRuleRequest
	lastConfig    pluginsdk.InstanceConfigRequest
	lastEventList pluginsdk.EventListRequest
}

func newFakeHostRuntime() *fakeHostRuntime {
	return &fakeHostRuntime{rules: map[string][]pluginsdk.HTTPRuleListItem{}}
}

func (host *fakeHostRuntime) Call(_ context.Context, call pluginsdk.HostRuntimeCall, result any) error {
	host.mu.Lock()
	defer host.mu.Unlock()
	if host.reject {
		return ErrUnavailable
	}
	if call.OperationID != "" {
		host.operationIDs = append(host.operationIDs, call.OperationID)
	}
	switch call.Operation {
	case pluginsdk.HostRuntimeHTTPRule:
		var request pluginsdk.HTTPRuleRequest
		if err := json.Unmarshal(call.Payload, &request); err != nil {
			return err
		}
		if err := request.Validate(); err != nil {
			return err
		}
		host.lastHTTPRule = request
		if request.Action == pluginsdk.HTTPRuleActionList {
			return writeFakeHostResult(result, pluginsdk.HTTPRuleListResponse{Rules: append([]pluginsdk.HTTPRuleListItem(nil), host.rules[request.AgentID]...)})
		}
		if request.Action != pluginsdk.HTTPRuleActionCutover || len(request.Overlay) == 0 {
			return ErrUnavailable
		}
		rules := host.rules[request.AgentID]
		for index := range rules {
			if rules[index].RuleRef != request.RuleRef {
				continue
			}
			if rules[index].PolicyRef == nil {
				rules[index].PolicyRef = &pluginsdk.PolicyRef{ID: "waf-instance"}
			}
			rules[index].PolicyRef.Overlay = append(json.RawMessage(nil), request.Overlay...)
			host.rules[request.AgentID] = rules
			return writeFakeHostResult(result, map[string]string{"rule_ref": request.RuleRef})
		}
		return ErrUnknownEntry
	case pluginsdk.HostRuntimeInstanceConfig:
		var request pluginsdk.InstanceConfigRequest
		if err := json.Unmarshal(call.Payload, &request); err != nil {
			return err
		}
		if err := request.Validate(); err != nil {
			return err
		}
		host.lastConfig = request
		config, err := ParseConfiguration(request.Config)
		if err != nil {
			return err
		}
		host.stored = config
		return writeFakeHostResult(result, pluginsdk.InstanceConfigResponse{Stored: true})
	case pluginsdk.HostRuntimeEventList:
		var request pluginsdk.EventListRequest
		if err := json.Unmarshal(call.Payload, &request); err != nil {
			return err
		}
		if err := request.Validate(); err != nil {
			return err
		}
		host.lastEventList = request
		return writeFakeHostResult(result, pluginsdk.EventListResponse{Events: append([]pluginsdk.PolicyEvent(nil), host.events...)})
	default:
		return ErrUnavailable
	}
}

func writeFakeHostResult(result any, payload any) error {
	if result == nil {
		return nil
	}
	encoded, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	return json.Unmarshal(encoded, result)
}

func TestProjectHostPolicyEventIgnoresForeignCodes(t *testing.T) {
	t.Parallel()
	if _, ok := projectHostPolicyEvent(pluginsdk.PolicyEvent{Code: "other.event", Action: ModeDeny}); ok {
		t.Fatal("foreign event codes must not be listed")
	}
	event, ok := projectHostPolicyEvent(pluginsdk.PolicyEvent{Code: hostWAFRuleMatchCode, Action: ModeDeny, Site: "app.example.com"})
	if !ok || event.Disposition != ModeDeny || strings.Contains(event.Site, "<") {
		t.Fatalf("event=%#v ok=%v", event, ok)
	}
}

func TestHostRuntimeOperationIDsAreUniquePerMutationAndDeterministicWithKey(t *testing.T) {
	t.Parallel()
	host := newFakeHostRuntime()
	host.rules["agent-1"] = []pluginsdk.HTTPRuleListItem{
		{RuleRef: "12", FrontendURL: "http://a.example.com", Enabled: true, PolicyRef: &pluginsdk.PolicyRef{ID: "waf-instance", Overlay: json.RawMessage(`{"mode":"observe"}`)}},
		{RuleRef: "13", FrontendURL: "http://b.example.com", Enabled: true, PolicyRef: &pluginsdk.PolicyRef{ID: "waf-instance", Overlay: json.RawMessage(`{"mode":"observe"}`)}},
	}
	runtime := newHostCapabilityRuntime(host)

	// Without X-NRE-Operation-Key: add -> delete -> re-add config writes and
	// observe -> deny -> observe -> deny overlay toggles must all emit distinct OperationIDs.
	cfgWithRule := Configuration{Mode: ModeObserve, CustomRules: []CustomRule{{ID: "sss3232", Target: "query", Needle: "323232"}}}
	cfgEmpty := Configuration{Mode: ModeObserve}
	if err := runtime.StoreConfig(context.Background(), cfgWithRule); err != nil {
		t.Fatal(err)
	}
	if err := runtime.StoreConfig(context.Background(), cfgEmpty); err != nil {
		t.Fatal(err)
	}
	if err := runtime.StoreConfig(context.Background(), cfgWithRule); err != nil {
		t.Fatal(err)
	}
	for _, mode := range []string{ModeDeny, ModeObserve, ModeDeny} {
		if err := runtime.SetMode(context.Background(), "agent-1", "12", mode); err != nil {
			t.Fatal(err)
		}
	}
	seen := make(map[string]struct{}, len(host.operationIDs))
	for _, id := range host.operationIDs {
		if id == "" || id == "waf.instance.config" {
			t.Fatalf("unexpected static or empty operation id %q", id)
		}
		if _, duplicate := seen[id]; duplicate {
			t.Fatalf("duplicate operation id %q across distinct mutations: %v", id, host.operationIDs)
		}
		seen[id] = struct{}{}
	}

	// With X-NRE-Operation-Key: retries reuse the same OperationID, while
	// distinct entries within one mode-all request stay distinct.
	host.operationIDs = nil
	retryCtx := withOperationKey(context.Background(), "req-retry-42")
	if err := runtime.StoreConfig(retryCtx, cfgEmpty); err != nil {
		t.Fatal(err)
	}
	if err := runtime.StoreConfig(retryCtx, cfgEmpty); err != nil {
		t.Fatal(err)
	}
	if len(host.operationIDs) != 2 || host.operationIDs[0] != host.operationIDs[1] {
		t.Fatalf("expected deterministic retry config OperationIDs, got %v", host.operationIDs)
	}

	host.operationIDs = nil
	if err := runtime.SetMode(retryCtx, "agent-1", "12", ModeDeny); err != nil {
		t.Fatal(err)
	}
	if err := runtime.SetMode(retryCtx, "agent-1", "13", ModeDeny); err != nil {
		t.Fatal(err)
	}
	if err := runtime.SetMode(retryCtx, "agent-1", "12", ModeDeny); err != nil {
		t.Fatal(err)
	}
	if len(host.operationIDs) != 3 || host.operationIDs[0] == host.operationIDs[1] || host.operationIDs[0] != host.operationIDs[2] {
		t.Fatalf("expected distinct per-entry and deterministic retry overlay OperationIDs, got %v", host.operationIDs)
	}
}
