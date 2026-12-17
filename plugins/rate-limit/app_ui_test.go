package ratelimit

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	pluginsdk "github.com/sakullla/nginx-reverse-emby/plugin-sdk/go"
)

type stubEventSource struct {
	events []pluginsdk.PolicyEvent
	err    error
	calls  int
}

func (s *stubEventSource) ListEvents(_ context.Context, _ EventFilter) ([]pluginsdk.PolicyEvent, error) {
	s.calls++
	if s.err != nil {
		return nil, s.err
	}
	out := make([]pluginsdk.PolicyEvent, len(s.events))
	copy(out, s.events)
	return out, nil
}

type stubPolicyInspector struct {
	inspect      pluginsdk.PolicyControlResponse
	inspectErr   error
	entries      []pluginsdk.PolicyEntrySnapshot
	entriesErr   error
	inspectCalls int
	entriesCalls int
}

func (s *stubPolicyInspector) InspectPolicy(context.Context) (pluginsdk.PolicyControlResponse, error) {
	s.inspectCalls++
	return s.inspect, s.inspectErr
}

func (s *stubPolicyInspector) ListEntries(context.Context) ([]pluginsdk.PolicyEntrySnapshot, error) {
	s.entriesCalls++
	if s.entriesErr != nil {
		return nil, s.entriesErr
	}
	out := make([]pluginsdk.PolicyEntrySnapshot, len(s.entries))
	copy(out, s.entries)
	return out, nil
}

func actorRequest(method, target string, body []byte) *http.Request {
	req := httptest.NewRequest(method, target, bytes.NewReader(body))
	req.Header.Set(pluginsdk.HeaderPluginActor, "panel/admin")
	return req
}

func TestAppUIServesStaticAssets(t *testing.T) {
	controller, err := NewController(ControllerConfig{})
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"/", "/app.js", "/style.css", "/ui-kit.css", "/ui-kit.js"} {
		rec := httptest.NewRecorder()
		controller.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if rec.Code != http.StatusOK || rec.Body.Len() == 0 {
			t.Fatalf("GET %s = status %d len %d", path, rec.Code, rec.Body.Len())
		}
	}
}

func TestAppUIAuthAndNotReadyGuards(t *testing.T) {
	unready, err := NewController(ControllerConfig{})
	if err != nil {
		t.Fatal(err)
	}
	rec := httptest.NewRecorder()
	unready.ServeHTTP(rec, actorRequest(http.MethodGet, "/api/state", nil))
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("unready /api/state = %d, want 503", rec.Code)
	}

	ready := startReadyController(t, ControllerConfig{Configs: &memoryConfigStore{}})
	for _, tc := range []struct {
		method string
		path   string
	}{
		{http.MethodGet, "/api/state"},
		{http.MethodPost, "/api/config"},
		{http.MethodPost, "/api/reset"},
	} {
		rec := httptest.NewRecorder()
		ready.ServeHTTP(rec, httptest.NewRequest(tc.method, tc.path, nil))
		if rec.Code != http.StatusForbidden {
			t.Fatalf("unauthenticated %s %s = %d, want 403", tc.method, tc.path, rec.Code)
		}
	}
}

func TestAppUIStateConfigAndResetFlow(t *testing.T) {
	store := &memoryConfigStore{}
	events := &stubEventSource{
		events: []pluginsdk.PolicyEvent{
			{Code: "rate_limit.denied", Action: "deny", Path: "/api/items", AgentID: "node-1"},
		},
	}
	policy := &stubPolicyInspector{
		inspect: pluginsdk.PolicyControlResponse{
			InstanceID: "inst-1",
			Stage:      rateStage,
		},
		entries: []pluginsdk.PolicyEntrySnapshot{
			{Entry: pluginsdk.PolicyEntryTarget{NodeID: "node-1", Kind: pluginsdk.PolicyEntryHTTP, ID: "rule-1", Token: "tok-1"}},
		},
	}
	controller := startReadyController(t, ControllerConfig{
		Configs: store,
		Events:  events,
		Policy:  policy,
	})

	// GET /api/state with agent_id fetches policy, entries, and events.
	rec := httptest.NewRecorder()
	controller.ServeHTTP(rec, actorRequest(http.MethodGet, "/api/state?agent_id=node-1", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/state = %d body=%s", rec.Code, rec.Body.String())
	}
	var state APIResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &state); err != nil {
		t.Fatal(err)
	}
	if !state.Ready || !state.EntriesAvailable || !state.EventsAvailable || len(state.Entries) != 1 || len(state.Events) != 1 || len(state.Presets) != 4 {
		t.Fatalf("unexpected state response: %+v", state)
	}

	// Scoped GET /api/state skips entries & events when disabled.
	events.calls, policy.entriesCalls, policy.inspectCalls = 0, 0, 0
	rec = httptest.NewRecorder()
	controller.ServeHTTP(rec, actorRequest(http.MethodGet, "/api/state?agent_id=node-1&include_entries=false&include_events=false&include_policy=false", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("scoped GET /api/state = %d", rec.Code)
	}
	if events.calls != 0 || policy.entriesCalls != 0 || policy.inspectCalls != 0 {
		t.Fatalf("scoped flags did not skip host calls: events=%d entries=%d inspect=%d", events.calls, policy.entriesCalls, policy.inspectCalls)
	}

	// POST /api/config updates and persists valid strict config.
	updated := DefaultConfiguration()
	updated.MaxKeys = 8192
	updated.HTTP.Global.Enabled = true
	updated.HTTP.Global.EmissionIntervalNS = 25_000_000
	updated.HTTP.Global.Burst = 50
	raw, _ := json.Marshal(updated)
	rec = httptest.NewRecorder()
	controller.ServeHTTP(rec, actorRequest(http.MethodPost, "/api/config", raw))
	if rec.Code != http.StatusOK {
		t.Fatalf("POST /api/config = %d body=%s", rec.Code, rec.Body.String())
	}
	if controller.currentConfig() != updated {
		t.Fatalf("controller config not updated: %+v", controller.currentConfig())
	}

	// POST /api/config rejects partial or invalid payload.
	rec = httptest.NewRecorder()
	controller.ServeHTTP(rec, actorRequest(http.MethodPost, "/api/config", []byte(`{"enabled":false}`)))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("partial POST /api/config = %d, want 400", rec.Code)
	}

	// POST /api/reset restores defaults.
	rec = httptest.NewRecorder()
	controller.ServeHTTP(rec, actorRequest(http.MethodPost, "/api/reset", []byte(`{}`)))
	if rec.Code != http.StatusOK {
		t.Fatalf("POST /api/reset = %d body=%s", rec.Code, rec.Body.String())
	}
	if controller.currentConfig() != DefaultConfiguration() {
		t.Fatalf("POST /api/reset did not restore defaults: %+v", controller.currentConfig())
	}
}

func TestAppUIStateDegradesGracefullyWhenOptionalHostCapabilitiesFail(t *testing.T) {
	controller := startReadyController(t, ControllerConfig{
		Configs: &memoryConfigStore{},
		Events:  &stubEventSource{err: errors.New("events unavailable")},
		Policy:  &stubPolicyInspector{inspectErr: errors.New("no grant"), entriesErr: errors.New("no grant")},
	})
	rec := httptest.NewRecorder()
	controller.ServeHTTP(rec, actorRequest(http.MethodGet, "/api/state?agent_id=node-1", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("degraded GET /api/state = %d, want 200", rec.Code)
	}
	var state APIResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &state); err != nil {
		t.Fatal(err)
	}
	if !state.Ready || state.EntriesAvailable || state.EventsAvailable || len(state.Issues) != 3 {
		t.Fatalf("unexpected degraded state: %+v", state)
	}
}

func TestAppUIPropagatesOperationKeyAndSeparatesRepeatedMutations(t *testing.T) {
	client := &fakeHostRuntimeClient{callResp: json.RawMessage(`{"stored":true}`)}
	runtime := newHostCapabilityRuntime(client)
	controller := startReadyController(t, ControllerConfig{Configs: runtime})

	cfgA, _ := json.Marshal(DefaultConfiguration())
	cfgBModel := DefaultConfiguration()
	cfgBModel.MaxKeys = 2048
	cfgB, _ := json.Marshal(cfgBModel)

	// Without X-NRE-Operation-Key: A -> B -> A and repeated /api/reset all get distinct OperationIDs.
	post := func(path string, body []byte, opKey string) string {
		req := actorRequest(http.MethodPost, path, body)
		if opKey != "" {
			req.Header.Set(pluginsdk.HeaderPluginOperationKey, opKey)
		}
		rec := httptest.NewRecorder()
		controller.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("POST %s = %d body=%s", path, rec.Code, rec.Body.String())
		}
		return client.lastCall.OperationID
	}

	opA1 := post("/api/config", cfgA, "")
	opB := post("/api/config", cfgB, "")
	opA2 := post("/api/config", cfgA, "")
	opReset1 := post("/api/reset", []byte(`{}`), "")
	opReset2 := post("/api/reset", []byte(`{}`), "")

	seen := map[string]bool{}
	for _, op := range []string{opA1, opB, opA2, opReset1, opReset2} {
		if op == "" || seen[op] {
			t.Fatalf("duplicate or empty OperationID %q across distinct mutations", op)
		}
		seen[op] = true
	}

	// With X-NRE-Operation-Key: retries reuse the same OperationID.
	retry1 := post("/api/config", cfgB, "host-op/save-1")
	retry2 := post("/api/config", cfgB, "host-op/save-1")
	if retry1 == "" || retry1 != retry2 {
		t.Fatalf("retried /api/config with same X-NRE-Operation-Key got %q vs %q", retry1, retry2)
	}

	resetRetry1 := post("/api/reset", []byte(`{}`), "host-op/reset-1")
	resetRetry2 := post("/api/reset", []byte(`{}`), "host-op/reset-1")
	if resetRetry1 == "" || resetRetry1 != resetRetry2 {
		t.Fatalf("retried /api/reset with same X-NRE-Operation-Key got %q vs %q", resetRetry1, resetRetry2)
	}
}
