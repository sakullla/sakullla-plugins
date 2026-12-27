package waf

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type overviewBanCounter struct {
	PolicyStateManager
	calls int
}

func (b *overviewBanCounter) ListBans(context.Context, string, int) (BanListResult, error) {
	b.calls++
	return BanListResult{Bans: []ActiveBan{{Key: "internal-key", Source: "192.0.2.221"}}, Truncated: true}, nil
}

func TestOverviewSectionsAreIndependent(t *testing.T) {
	t.Parallel()
	source := &countingConcurrentSource{
		entries: []HTTPEntry{{RuleRef: "1", FrontendURL: "https://app.example.com", Enabled: true, Attached: true, Mode: ModeDeny}},
		events:  []SecurityEvent{{Site: "app.example.com", RuleID: "managed-sqli-union", Disposition: ModeDeny, Reason: "rule_matched"}},
	}
	bans := &overviewBanCounter{}
	controller := newUIController(t, uiControllerOptions{catalog: source, events: source, policyState: bans})
	get := func(section string) map[string]any {
		t.Helper()
		rec := httptest.NewRecorder()
		controller.ServeHTTP(rec, uiRequest(http.MethodGet, "/api/overview?agent_id=agent-1&section="+section, ""))
		var result map[string]any
		if err := json.Unmarshal(rec.Body.Bytes(), &result); err != nil || rec.Code != http.StatusOK || result["ready"] != true || strings.Contains(rec.Body.String(), "internal-key") || strings.Contains(rec.Body.String(), "192.0.2.221") {
			t.Fatalf("overview section %s: %d %s", section, rec.Code, rec.Body.String())
		}
		return result
	}
	config := get("controls")
	if config["web_enabled"] != true || config["ip_enabled"] != true || config["access"] == nil || config["rule_overrides"] != nil || config["recent_events"] != nil || source.listCalls.Load() != 0 || source.eventCalls.Load() != 0 || bans.calls != 0 {
		t.Fatalf("controls should read only settings: %+v", config)
	}
	activity := get("activity")
	if activity["events_available"] != true || activity["event_summary"] == nil || activity["coverage"] == nil || activity["recent_events"] == nil || activity["web_enabled"] != nil || activity["aggregations"] != nil || activity["top_rules"] != nil || source.listCalls.Load() != 1 || source.eventCalls.Load() != 1 || bans.calls != 0 {
		t.Fatalf("activity: %+v", activity)
	}
	summary := get("bans")
	if summary["bans_available"] != true || summary["active_bans_count"] != float64(1) || summary["truncated"] != true || source.listCalls.Load() != 1 || source.eventCalls.Load() != 1 || bans.calls != 1 {
		t.Fatalf("summary: %+v", summary)
	}
	controller.mu.Lock()
	controller.config.WebDisabled = true
	controller.mu.Unlock()
	if config := get("controls"); config["web_enabled"] != false || config["ip_enabled"] != true {
		t.Fatalf("wrong settings %+v", config)
	}
	if summary := get("bans"); summary["bans_available"] != false || bans.calls != 1 {
		t.Fatalf("disabled Web started a live Agent read %+v", summary)
	}
	for _, path := range []string{"?section=activity", "?section=bans", "?section=unknown&agent_id=agent-1"} {
		rec := httptest.NewRecorder()
		controller.ServeHTTP(rec, uiRequest(http.MethodGet, "/api/overview"+path, ""))
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("invalid %s accepted", path)
		}
	}
	rec := httptest.NewRecorder()
	controller.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/overview?section=controls", nil))
	if rec.Code != http.StatusForbidden {
		t.Fatal("missing UI permission")
	}
}

func TestOverviewSeparatesEmptyEventsFromUnavailableCoverage(t *testing.T) {
	t.Parallel()
	controller := newUIController(t, uiControllerOptions{catalog: newMemoryCatalog(), events: emptyEvents{}})
	controller.catalog = nil
	rec := httptest.NewRecorder()
	controller.ServeHTTP(rec, uiRequest(http.MethodGet, "/api/overview?section=activity&agent_id=agent-1", ""))
	var result overviewResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &result); err != nil || rec.Code != http.StatusOK || !result.EventsAvailable || result.RecentEvents == nil || result.Coverage != nil {
		t.Fatalf("unavailable coverage should not hide a valid empty history: %v %d %s", err, rec.Code, rec.Body.String())
	}
}

func BenchmarkOverviewControls(b *testing.B) {
	config := Configuration{}
	for i := range 512 {
		config.CustomRules = append(config.CustomRules, CustomRule{ID: fmt.Sprintf("test-%04d", i)})
	}
	controller := &Controller{config: config}
	for _, test := range []struct{ name, path string }{
		{"full", "/api/overview"},
		{"controls", "/api/overview?section=controls"},
	} {
		b.Run(test.name, func(b *testing.B) {
			req := uiRequest(http.MethodGet, test.path, "")
			var size int
			b.ReportAllocs()
			for b.Loop() {
				rec := httptest.NewRecorder()
				controller.serveOverview(rec, req)
				if rec.Code != http.StatusOK {
					b.Fatal(rec.Code)
				}
				size = rec.Body.Len()
			}
			b.ReportMetric(float64(size), "bytes/response")
		})
	}
}
