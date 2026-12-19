package waf

import (
	"context"
	"encoding/json"
	"errors"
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
		{
			RuleRef: "15", FrontendURL: "http://off.example.com", Enabled: true,
			PolicyRef: &pluginsdk.PolicyRef{ID: "waf-instance", Overlay: json.RawMessage(`{"mode":"off"}`)},
		},
	}
	runtime := newHostCapabilityRuntime(host)
	entries, err := runtime.List(context.Background(), "agent-1")
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 5 {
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
	if !entries[4].Attached || entries[4].Mode != ModeOff || entries[4].OverlayInvalid {
		t.Fatalf("off overlay = %#v", entries[4])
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
	config := Configuration{
		DefaultMode: ModeDeny,
		CustomRules: []CustomRule{{
			ID:         "block-admin",
			Conditions: []RuleCondition{{Field: "path", Operator: "contains", Value: "/admin"}},
		}},
	}
	if err := runtime.StoreConfig(context.Background(), config); err != nil {
		t.Fatal(err)
	}
	if host.stored.DefaultMode != ModeDeny || len(host.stored.CustomRules) != 1 || host.stored.CustomRules[0].ID != "block-admin" {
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
	if err := runtime.StoreConfig(context.Background(), Configuration{DefaultMode: ModeObserve}); err != ErrUnavailable {
		t.Fatalf("StoreConfig error=%v", err)
	}
	if _, err := runtime.ListEvents(context.Background(), "agent-1"); err != ErrUnavailable {
		t.Fatalf("ListEvents error=%v", err)
	}
}

type fakeHostRuntime struct {
	mu                sync.Mutex
	rules             map[string][]pluginsdk.HTTPRuleListItem
	events            []pluginsdk.PolicyEvent
	nextCursor        string
	bans              map[string][]pluginsdk.PolicyStateEntry
	stateOffline      bool
	stored            Configuration
	reject            bool
	operationIDs      []string
	lastHTTPRule      pluginsdk.HTTPRuleRequest
	lastConfig        pluginsdk.InstanceConfigRequest
	lastEventList     pluginsdk.EventListRequest
	lastPolicyStateOp pluginsdk.PolicyStateManageRequest
}

func newFakeHostRuntime() *fakeHostRuntime {
	return &fakeHostRuntime{
		rules: map[string][]pluginsdk.HTTPRuleListItem{},
		bans:  map[string][]pluginsdk.PolicyStateEntry{},
	}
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
		return writeFakeHostResult(result, pluginsdk.EventListResponse{
			Events:     append([]pluginsdk.PolicyEvent(nil), host.events...),
			NextCursor: host.nextCursor,
		})
	case pluginsdk.HostRuntimePolicyStateManage:
		if host.stateOffline {
			return ErrNodeOffline
		}
		var request pluginsdk.PolicyStateManageRequest
		if err := json.Unmarshal(call.Payload, &request); err != nil {
			return err
		}
		if err := request.Validate(); err != nil {
			return err
		}
		host.lastPolicyStateOp = request
		switch request.Action {
		case pluginsdk.PolicyStateManageActionList:
			entries := append([]pluginsdk.PolicyStateEntry(nil), host.bans[request.AgentID]...)
			truncated := false
			if request.Limit > 0 && len(entries) > request.Limit {
				entries = entries[:request.Limit]
				truncated = true
			}
			return writeFakeHostResult(result, pluginsdk.PolicyStateManageResponse{
				Entries:   entries,
				Truncated: truncated,
			})
		case pluginsdk.PolicyStateManageActionDelete:
			entries := host.bans[request.AgentID]
			deleted := false
			kept := make([]pluginsdk.PolicyStateEntry, 0, len(entries))
			for _, e := range entries {
				if e.Key == request.Key {
					deleted = true
					continue
				}
				kept = append(kept, e)
			}
			host.bans[request.AgentID] = kept
			return writeFakeHostResult(result, pluginsdk.PolicyStateManageResponse{Deleted: deleted})
		default:
			return ErrUnavailable
		}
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
	cfgWithRule := Configuration{
		DefaultMode: ModeObserve,
		CustomRules: []CustomRule{{
			ID:         "sss3232",
			Conditions: []RuleCondition{{Field: "query", Operator: "contains", Value: "323232"}},
		}},
	}
	cfgEmpty := Configuration{DefaultMode: ModeObserve}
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

func TestHostRuntimeStructuredOverlayQueryEventsAndPolicyStateManage(t *testing.T) {
	t.Parallel()
	host := newFakeHostRuntime()
	host.rules["agent-1"] = []pluginsdk.HTTPRuleListItem{{
		RuleRef: "12", FrontendURL: "https://app.example.com", Enabled: true,
		PolicyRef: &pluginsdk.PolicyRef{ID: "waf-instance", Overlay: json.RawMessage(`{"mode":"observe"}`)},
	}}
	host.events = []pluginsdk.PolicyEvent{
		{
			EventID:       "evt-100",
			SourceAddress: "203.0.113.10",
			Site:          "app.example.com",
			Path:          "/api/login",
			Method:        "POST",
			Target:        "body",
			Category:      "sqli",
			Score:         8,
			MatchedSample: "q=1 union select [REDACTED]",
			RequestID:     "req-abc",
			RuleID:        "managed-sqli-union-body",
			RuleIDs:       "managed-sqli-union-body,managed-sqli-or-1equal",
			Digest:        "deadbeef",
			Disposition:   ModeDeny,
			Reason:        "rule_matched",
			Code:          hostWAFRuleMatchCode,
			CreatedAt:     "2026-12-17T10:00:00Z",
			AgentID:       "agent-1",
		},
		{
			// Legacy event with empty rule_id, reason, digest, and new fields.
			Site:        "app.example.com",
			Disposition: ModeObserve,
			Code:        hostWAFRuleMatchCode,
		},
	}
	host.nextCursor = "cursor-page-2"
	host.bans["agent-1"] = []pluginsdk.PolicyStateEntry{
		{
			Key:   "waf:ban:global:203.0.113.10",
			Value: []byte(`{"rule_id":"login-rl","reason":"rate_limited","source":"203.0.113.10","tier":2,"score":15,"expires_at_ms":1700000000000}`),
			TTLMs: 285000,
		},
	}

	runtime := newHostCapabilityRuntime(host)

	// 1. Streamlined structured overlay round-trip.
	ov := EntryOverlay{
		Mode:                ModeDeny,
		Profile:             ProfileStrict,
		AnomalyThreshold:    4,
		BodyInspectMaxBytes: 16384,
		BodyTruncatedAction: TruncatedBodyAllowSilent,
		DisabledGroups:      []string{"scanner_ua"},
		BlockResponse:       &BlockResponseConfig{StatusCode: 451, Message: "Blocked"},
	}
	if err := runtime.SetOverlay(context.Background(), "agent-1", "12", ov); err != nil {
		t.Fatal(err)
	}
	if _, err := ParseEntryOverlay(host.lastHTTPRule.Overlay); err != nil {
		t.Fatalf("host overlay failed canonical ParseEntryOverlay: %v", err)
	}
	entries, err := runtime.List(context.Background(), "agent-1")
	if err != nil || len(entries) != 1 || entries[0].Overlay == nil || entries[0].Overlay.Profile != ProfileStrict ||
		entries[0].Overlay.BodyInspectMaxBytes != 16384 || entries[0].OverlayInvalid {
		t.Fatalf("structured overlay list = %+v err=%v", entries, err)
	}

	// 2. QueryEvents forwards server-side filters/cursor and projects all R2 fields.
	page, err := runtime.QueryEvents(context.Background(), EventQuery{
		AgentID:     "agent-1",
		Path:        "/api/",
		Disposition: ModeDeny,
		Since:       "2026-12-17T00:00:00Z",
		Until:       "2026-12-18T00:00:00Z",
		Limit:       25,
		Cursor:      "cursor-page-1",
	})
	if err != nil {
		t.Fatal(err)
	}
	if page.NextCursor != "cursor-page-2" || len(page.Events) != 2 {
		t.Fatalf("page=%+v", page)
	}
	ev0 := page.Events[0]
	if ev0.EventID != "evt-100" || ev0.SourceAddress != "203.0.113.10" || ev0.Method != "POST" ||
		ev0.Target != "body" || ev0.Category != "sqli" || ev0.Score != 8 ||
		ev0.MatchedSample != "q=1 union select [REDACTED]" || ev0.RequestID != "req-abc" ||
		ev0.RuleIDs != "managed-sqli-union-body,managed-sqli-or-1equal" {
		t.Fatalf("projected R2 event = %+v", ev0)
	}
	if host.lastEventList.Path != "/api/" || host.lastEventList.Disposition != ModeDeny || host.lastEventList.Limit != 25 || host.lastEventList.Cursor != "cursor-page-1" {
		t.Fatalf("forwarded EventListRequest = %+v", host.lastEventList)
	}

	// 3. ListBans & DeleteBan with strict `waf:ban:` prefix enforcement.
	bans, err := runtime.ListBans(context.Background(), "agent-1", 50)
	if err != nil || len(bans.Bans) != 1 {
		t.Fatalf("ListBans=%+v err=%v", bans, err)
	}
	b0 := bans.Bans[0]
	if b0.Key != "waf:ban:global:203.0.113.10" || b0.Scope != "global" || b0.Source != "203.0.113.10" ||
		b0.RuleID != "login-rl" || b0.Tier != 2 || b0.Score != 15 || b0.TTLMs != 285000 {
		t.Fatalf("parsed active ban = %+v", b0)
	}
	if host.lastPolicyStateOp.Prefix != pluginsdk.PolicyStateManageAllowedKeyPrefix || host.lastPolicyStateOp.Limit != 50 {
		t.Fatalf("ListBans request = %+v", host.lastPolicyStateOp)
	}
	if _, err := runtime.ListBans(context.Background(), "agent-1", 201); !errors.Is(err, ErrInvalidConfig) {
		t.Fatalf("limit > 200 error = %v, want ErrInvalidConfig", err)
	}
	for _, badKey := range []string{"", "waf:ban:", "waf:rl:foo", "other:key", "waf:ban:bad key"} {
		if _, err := runtime.DeleteBan(context.Background(), "agent-1", badKey); !errors.Is(err, ErrInvalidBanKey) {
			t.Fatalf("DeleteBan(%q) error = %v, want ErrInvalidBanKey", badKey, err)
		}
	}
	deleted, err := runtime.DeleteBan(context.Background(), "agent-1", "waf:ban:global:203.0.113.10")
	if err != nil || !deleted {
		t.Fatalf("DeleteBan valid = (%v, %v)", deleted, err)
	}
	after, err := runtime.ListBans(context.Background(), "agent-1", 50)
	if err != nil || len(after.Bans) != 0 {
		t.Fatalf("after unban = %+v err=%v", after, err)
	}

	// 4. Offline node surfaces explicit ErrNodeOffline.
	host.stateOffline = true
	if _, err := runtime.ListBans(context.Background(), "agent-1", 50); !errors.Is(err, ErrNodeOffline) {
		t.Fatalf("offline ListBans error = %v, want ErrNodeOffline", err)
	}
	if _, err := runtime.DeleteBan(context.Background(), "agent-1", "waf:ban:global:1.2.3.4"); !errors.Is(err, ErrNodeOffline) {
		t.Fatalf("offline DeleteBan error = %v, want ErrNodeOffline", err)
	}

	// 5. Oversize StoreConfig maps cleanly to ErrBoundExceeded (HTTP 400) rather than ErrUnavailable.
	huge := Configuration{DefaultMode: ModeDeny}
	bigVal := strings.Repeat("z", 500)
	for i := 0; i < 2000; i++ {
		huge.CustomRules = append(huge.CustomRules, CustomRule{
			ID:          "r-big",
			Description: strings.Repeat("d", 250),
			Conditions:  []RuleCondition{{Field: "path", Operator: "contains", Value: bigVal}},
		})
	}
	if err := runtime.StoreConfig(context.Background(), huge); !errors.Is(err, ErrBoundExceeded) {
		t.Fatalf("oversize StoreConfig error = %v, want ErrBoundExceeded", err)
	}
}
