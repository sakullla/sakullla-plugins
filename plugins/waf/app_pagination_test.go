package waf

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	pluginsdk "github.com/sakullla/nginx-reverse-emby/plugin-sdk/go"
)

func TestManagementEntryPaginationAndSearch(t *testing.T) {
	t.Parallel()
	catalog := newMemoryCatalog()
	for index := 0; index < 25; index++ {
		catalog.entries["agent-1"] = append(catalog.entries["agent-1"], HTTPEntry{RuleRef: fmt.Sprint(index), FrontendURL: fmt.Sprintf("https://site-%02d.example.com", index), Attached: true, Mode: ModeObserve})
	}
	controller := newUIController(t, uiControllerOptions{catalog: catalog, omitEvents: true})
	for _, test := range []struct {
		query              string
		total, page, count int
		first              string
	}{
		{"page_size=10&entry_page=2", 25, 2, 10, "10"},
		{"page_size=10&entry_page=999", 25, 3, 5, "20"},
		{"page_size=10&entry_query=SITE-02", 1, 1, 1, "2"},
		{"page_size=10&entry_mode=deny", 0, 1, 0, ""},
	} {
		t.Run(test.query, func(t *testing.T) {
			listed := httptest.NewRecorder()
			controller.ServeHTTP(listed, uiRequest(http.MethodGet, "/api/state?agent_id=agent-1&include_events=false&"+test.query, ""))
			payload := decodeWAFState(t, listed.Body.Bytes())
			if listed.Code != http.StatusOK || payload.Error != "" || payload.EntriesPage == nil || payload.EntriesPage.Total != test.total || payload.EntriesPage.Page != test.page || len(payload.Entries) != test.count {
				t.Fatalf("response = %+v", payload)
			}
			if test.count > 0 && payload.Entries[0].RuleRef != test.first {
				t.Fatalf("first = %s", payload.Entries[0].RuleRef)
			}
		})
	}
	for _, query := range []string{"page_size=0", "page_size=101", "page_size=10&entry_page=-1", "page_size=10&entry_mode=invalid"} {
		listed := httptest.NewRecorder()
		controller.ServeHTTP(listed, uiRequest(http.MethodGet, "/api/state?agent_id=agent-1&"+query, ""))
		if listed.Code != http.StatusBadRequest {
			t.Fatalf("%s: %d", query, listed.Code)
		}
	}
}

func TestManagementEventsPageOnlyExistingSourceRecords(t *testing.T) {
	t.Parallel()
	catalog := newMemoryCatalog()
	for index := 0; index < 23; index++ {
		catalog.events = append(catalog.events, SecurityEvent{Site: "app.example.com", RuleID: fmt.Sprint(index), Disposition: ModeDeny, Reason: "rule_matched"})
	}
	controller := newUIController(t, uiControllerOptions{catalog: catalog, events: catalog})
	listed := httptest.NewRecorder()
	controller.ServeHTTP(listed, uiRequest(http.MethodGet, "/api/state?agent_id=agent-1&page_size=10&event_page=2", ""))
	payload := decodeWAFState(t, listed.Body.Bytes())
	if !payload.EventsAvailable || payload.EventSummary[ModeDeny] != 23 || len(payload.RecentEvents) != 5 || len(payload.Events) != 10 || payload.Events[0].RuleID != "10" {
		t.Fatalf("existing-source projection = %+v", payload)
	}
	controller.events = nil
	listed = httptest.NewRecorder()
	controller.ServeHTTP(listed, uiRequest(http.MethodGet, "/api/state?agent_id=agent-1&page_size=10", ""))
	payload = decodeWAFState(t, listed.Body.Bytes())
	if payload.EventsAvailable || payload.EventSummary != nil || payload.Error == "" {
		t.Fatal("unavailable source must not be projected as a healthy empty history")
	}
}

func TestManagementEventsFilterByPathAndTimeRange(t *testing.T) {
	t.Parallel()
	catalog := newMemoryCatalog()
	catalog.events = []SecurityEvent{
		{Site: "app.example.com", Path: "/api/v1/login", RuleID: "managed-sqli-union", Disposition: ModeDeny, Reason: "rule_matched", CreatedAt: "2026-10-17T08:00:00Z"},
		{Site: "app.example.com", Path: "/admin/export", RuleID: "managed-xss-script", Disposition: ModeObserve, Reason: "rule_matched", CreatedAt: "2026-10-17T10:00:00Z"},
		{Site: "app.example.com", Path: "/api/v1/items", RuleID: "managed-sqli-union", Disposition: ModeDeny, Reason: "rule_matched", CreatedAt: "2026-10-17T12:00:00Z"},
	}
	controller := newUIController(t, uiControllerOptions{catalog: catalog, events: catalog})

	rec := httptest.NewRecorder()
	controller.ServeHTTP(rec, uiRequest(http.MethodGet, "/api/state?agent_id=agent-1&page_size=10&event_path=/api/v1/&event_since=2026-10-17T09:00:00Z&event_until=2026-10-17T13:00:00Z", ""))
	payload := decodeWAFState(t, rec.Body.Bytes())
	if rec.Code != http.StatusOK || len(payload.Events) != 1 || payload.Events[0].Path != "/api/v1/items" || payload.Events[0].CreatedAt != "2026-10-17T12:00:00Z" {
		t.Fatalf("filtered events = %+v (status %d)", payload.Events, rec.Code)
	}

	bad := httptest.NewRecorder()
	controller.ServeHTTP(bad, uiRequest(http.MethodGet, "/api/state?agent_id=agent-1&page_size=10&event_since=not-a-timestamp", ""))
	if bad.Code != http.StatusBadRequest {
		t.Fatalf("invalid event_since status = %d, want 400", bad.Code)
	}
}

func TestEventsAPICursorPaginationFiltersAggregationsAndLegacyFallback(t *testing.T) {
	t.Parallel()
	host := newFakeHostRuntime()
	host.nextCursor = "next-cur-9"
	host.events = []pluginsdk.PolicyEvent{
		{
			EventID: "ev-1", SourceAddress: "198.51.100.1", Site: "app.example.com",
			Path: "/api/v1/login", Method: "POST", Target: "body", Category: "sqli",
			Score: 8, MatchedSample: "q=union select", RequestID: "req-1",
			RuleID: "managed-sqli-union-body", RuleIDs: "managed-sqli-union-body",
			Digest: "d1", Disposition: ModeDeny, Reason: "rule_matched",
			Code: hostWAFRuleMatchCode, CreatedAt: "2026-12-17T10:00:00Z",
		},
		{
			// Legacy event: empty rule_id, reason, digest, category, source_address.
			Site: "app.example.com", Path: "/legacy", Disposition: ModeObserve,
			Code: hostWAFRuleMatchCode, CreatedAt: "2026-12-17T10:01:00Z",
		},
	}
	rt := newHostCapabilityRuntime(host)
	controller := newUIController(t, uiControllerOptions{catalog: rt, events: rt})

	// 1. Unfiltered query returns both enriched R2 event and legacy event cleanly + cursor + aggregations.
	rec := httptest.NewRecorder()
	controller.ServeHTTP(rec, uiRequest(http.MethodGet, "/api/events?agent_id=agent-1&limit=20&cursor=cur-0", ""))
	if rec.Code != http.StatusOK {
		t.Fatalf("events status=%d body=%s", rec.Code, rec.Body.String())
	}
	var payload struct {
		Ready           bool              `json:"ready"`
		EventsAvailable bool              `json:"events_available"`
		NextCursor      string            `json:"next_cursor"`
		Events          []SecurityEvent   `json:"events"`
		Aggregations    EventAggregations `json:"aggregations"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	if !payload.Ready || !payload.EventsAvailable || payload.NextCursor != "next-cur-9" || len(payload.Events) != 2 {
		t.Fatalf("events payload = %+v", payload)
	}
	if host.lastEventList.Cursor != "cur-0" || host.lastEventList.Limit != 20 {
		t.Fatalf("server cursor/limit not forwarded: %+v", host.lastEventList)
	}
	if len(payload.Aggregations.TopRules) == 0 || payload.Aggregations.TopRules[0].Key != "managed-sqli-union-body" {
		t.Fatalf("top_rules = %+v", payload.Aggregations.TopRules)
	}

	// 2. Filter by category + source + rule_id.
	rec = httptest.NewRecorder()
	controller.ServeHTTP(rec, uiRequest(http.MethodGet, "/api/events?agent_id=agent-1&category=sqli&source=198.51.100.1&rule_id=sqli-union", ""))
	if rec.Code != http.StatusOK {
		t.Fatalf("filtered events status=%d body=%s", rec.Code, rec.Body.String())
	}
	payload = struct {
		Ready           bool              `json:"ready"`
		EventsAvailable bool              `json:"events_available"`
		NextCursor      string            `json:"next_cursor"`
		Events          []SecurityEvent   `json:"events"`
		Aggregations    EventAggregations `json:"aggregations"`
	}{}
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	if len(payload.Events) != 1 || payload.Events[0].EventID != "ev-1" {
		t.Fatalf("filtered events = %+v", payload.Events)
	}
}

func TestEntriesFiltersMatchOverview(t *testing.T) {
	t.Parallel()
	catalog := newMemoryCatalog()
	catalog.entries["agent-1"] = []HTTPEntry{
		{RuleRef: "1", Enabled: false, Attached: true, Mode: ModeDeny},
		{RuleRef: "2", Enabled: true, Attached: true, Mode: ModeOff},
		{RuleRef: "3", Enabled: true, Attached: true, Mode: ModeDeny},
		{RuleRef: "4", Enabled: true, Attached: true, Mode: ModeObserve},
		{RuleRef: "5", Enabled: true, Attached: false},
	}
	c := newUIController(t, uiControllerOptions{catalog: catalog, omitEvents: true})
	for mode, ref := range map[string]string{"disabled": "1", "off": "2", "deny": "3", "observe": "4", "skip": "5"} {
		for _, path := range []string{
			"/api/entries?agent_id=agent-1&mode=" + mode,
			"/api/state?agent_id=agent-1&include_events=false&page_size=10&entry_mode=" + mode,
		} {
			rec := httptest.NewRecorder()
			c.ServeHTTP(rec, uiRequest(http.MethodGet, path, ""))
			var got struct {
				Entries  []HTTPEntry    `json:"entries"`
				Coverage map[string]int `json:"coverage"`
			}
			if json.Unmarshal(rec.Body.Bytes(), &got) != nil || rec.Code != http.StatusOK || len(got.Entries) != 1 || got.Entries[0].RuleRef != ref {
				t.Errorf("%s: got %d %+v", path, rec.Code, got.Entries)
			}
			if got.Coverage != nil && (got.Coverage["total"] != 5 || got.Coverage["disabled"] != 1 || got.Coverage["deny"] != 1 || got.Coverage["unprotected"] != 1) {
				t.Errorf("%s: coverage = %v", path, got.Coverage)
			}
		}
	}
}

func TestModeAllOnlySkipsExplicitIdenticalOverrides(t *testing.T) {
	t.Parallel()
	catalog := newMemoryCatalog()
	catalog.entries["agent-1"] = []HTTPEntry{
		{RuleRef: "12", Enabled: true, Attached: true, Mode: ModeObserve, Overlay: &EntryOverlay{Mode: ModeObserve}},
		{RuleRef: "13", Enabled: true, Attached: true, Mode: ModeObserve},
	}
	trace := &writeTrace{inner: catalog, store: newMemoryConfigStore()}
	c := newUIController(t, uiControllerOptions{catalog: catalog, overlays: trace, configs: trace})
	rec := httptest.NewRecorder()
	c.ServeHTTP(rec, uiJSONRequest(http.MethodPost, "/api/entries/mode-all", `{"agent_id":"agent-1","mode":"observe"}`))
	if steps := trace.snapshot(); rec.Code != http.StatusOK || len(steps) != 1 || steps[0] != "overlay:13" {
		t.Fatalf("mode-all status=%d steps=%v", rec.Code, steps)
	}
}
