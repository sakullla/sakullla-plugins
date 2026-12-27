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

const inspectSingleEntry = "/api/ip/state?section=entry&node_id=local&entry_kind=http-rule&entry_id=1&entry_token=entry-token-000000000001"

func TestIPEntrySectionsReturnOnlySelectedRules(t *testing.T) {
	first := entrySnapshot(pluginsdk.PolicyEntryHTTP, "1", "entry-token-000000000001")
	first.Overlay = mustJSON(EntryOverlay{Schema: OverlaySchema, Rules: []Rule{
		{ID: "local-only", Action: DefaultActionDeny, Selector: Selector{Type: "ip", Value: "192.0.2.13"}},
	}})
	other := entrySnapshot(pluginsdk.PolicyEntryTCP, "2", "entry-token-000000000002")
	other.Entry.NodeID = "remote"
	other.Overlay = mustJSON(EntryOverlay{Schema: OverlaySchema, Rules: []Rule{
		{ID: "other-only", Action: DefaultActionDeny, Selector: Selector{Type: "ip", Value: "192.0.2.14"}},
	}})
	for _, tc := range []struct {
		name, path       string
		listed, selected bool
		want             int
	}{
		{"inspect", inspectSingleEntry, false, true, 0},
		{"choices", "/api/ip/state?section=entries&node_id=local", true, false, 1},
		{"refresh", "/api/ip/state?section=entries&node_id=local&entry_token=" + first.Entry.Token, true, true, 1},
		{"other_node_token", "/api/ip/state?section=entries&node_id=local&entry_token=" + other.Entry.Token, true, false, 1},
		{"empty", "/api/ip/state?section=entries&node_id=empty", true, false, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			runtime := &runtimeStub{entries: []pluginsdk.PolicyEntrySnapshot{first, other}}
			controller := activeUIController(t, runtime)
			rec := httptest.NewRecorder()
			controller.ServeHTTP(rec, uiRequest(http.MethodGet, tc.path, ""))
			var result entrySection
			if err := json.Unmarshal(rec.Body.Bytes(), &result); err != nil || rec.Code != http.StatusOK || !result.Ready {
				t.Fatalf("status=%d, error=%v, body=%s", rec.Code, err, rec.Body.String())
			}
			if len(runtime.policyCalls) != 1 || runtime.eventCalls != 0 || runtime.catalogCalls != 0 || len(runtime.bindingCalls) != 0 {
				t.Fatalf("unexpected host work: %+v", runtime)
			}
			call := runtime.policyCalls[0]
			if tc.listed {
				if call.Action != pluginsdk.PolicyControlListEntries || call.Entry != nil || result.Entries == nil || len(*result.Entries) != tc.want {
					t.Fatalf("invalid list: %+v, %s", call, rec.Body.String())
				}
			} else if call.Action != pluginsdk.PolicyControlInspect || call.Entry == nil || *call.Entry != first.Entry || result.Entries != nil {
				t.Fatalf("unexpected request: %+v, %s", call, rec.Body.String())
			}
			if tc.selected {
				if result.Entry == nil || result.Entry.Entry != first.Entry || result.Overlay == nil || len(result.Overlay.Rules) != 1 || result.Overlay.Rules[0].ID != "local-only" {
					t.Fatalf("missing selected overlay: %s", rec.Body.String())
				}
			} else if result.Entry != nil || result.Overlay != nil || strings.Contains(rec.Body.String(), "local-only") {
				t.Fatalf("unexpected selection: %s", rec.Body.String())
			}
			for _, field := range []string{"other-only", other.Entry.Token, "remote", `"config"`, `"provinces"`, `"overlay"`} {
				if strings.Contains(rec.Body.String(), field) {
					t.Fatalf("unexpected %q in %s", field, rec.Body.String())
				}
			}
		})
	}
}

type wrongEntryHost struct{ *runtimeStub }

func (host wrongEntryHost) ControlPolicy(ctx context.Context, request pluginsdk.PolicyControlRequest) (pluginsdk.PolicyControlResponse, error) {
	current, err := host.runtimeStub.ControlPolicy(ctx, request)
	if current.Entry != nil {
		target := *current.Entry
		target.Token = "entry-token-000000000099"
		current.Entry = &target
	}
	return current, err
}

func TestIPEntryReadRejectsPartialOrUntrustedResponses(t *testing.T) {
	for _, path := range []string{
		strings.Replace(inspectSingleEntry, "node_id=local", "node_id=", 1),
		strings.Replace(inspectSingleEntry, "entry_kind=http-rule", "entry_kind=invalid", 1),
		strings.Replace(inspectSingleEntry, "entry_id=1", "entry_id=", 1),
		strings.Split(inspectSingleEntry, "&entry_token")[0],
		"/api/ip/state?section=entries",
		"/api/ip/state?section=unknown",
	} {
		host := &runtimeStub{}
		rec := httptest.NewRecorder()
		activeUIController(t, host).ServeHTTP(rec, uiRequest(http.MethodGet, path, ""))
		if rec.Code != http.StatusBadRequest || len(host.policyCalls) != 0 {
			t.Fatalf("accepted malformed request %s: %d", path, rec.Code)
		}
	}
	snapshot := entrySnapshot(pluginsdk.PolicyEntryHTTP, "1", "entry-token-000000000001")
	snapshot.Overlay = json.RawMessage(`{"schema":"sakullla.ip-policy-overlay/v1"}`)
	for _, tc := range []struct {
		name string
		host RuntimeClient
		code int
	}{
		{"no permission", &runtimeStub{policyErr: &pluginsdk.RuntimeError{Code: pluginsdk.ErrorPermissionDenied}}, http.StatusForbidden},
		{"wrong entry", wrongEntryHost{&runtimeStub{}}, http.StatusServiceUnavailable},
		{"missing rules", &runtimeStub{entries: []pluginsdk.PolicyEntrySnapshot{snapshot}}, http.StatusServiceUnavailable},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			activeUIController(t, tc.host).ServeHTTP(rec, uiRequest(http.MethodGet, inspectSingleEntry, ""))
			if rec.Code != tc.code || strings.Contains(rec.Body.String(), "entry_overlay") {
				t.Fatalf("%d %s", rec.Code, rec.Body.String())
			}
		})
	}
	host := &runtimeStub{}
	controller := activeUIController(t, host)
	rec := httptest.NewRecorder()
	controller.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, inspectSingleEntry, nil))
	if rec.Code != http.StatusForbidden || len(host.policyCalls) > 0 {
		t.Fatal("UI authorization bypass")
	}
	rec = httptest.NewRecorder()
	controller.ServeHTTP(rec, uiRequest(http.MethodGet, inspectSingleEntry, ""))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"rules":[]`) {
		t.Fatalf("unset overlay: %d %s", rec.Code, rec.Body.String())
	}
}

func BenchmarkIPEntryRead(b *testing.B) {
	for _, tc := range []struct{ name, path string }{
		{"legacy", "/api/ip/state?include_entries=false&include_datasets=false&include_events=false&node_id=local&entry_token=entry-token-000000000001"},
		{"selected", inspectSingleEntry},
	} {
		b.Run(tc.name, func(b *testing.B) {
			host := &runtimeStub{}
			for i := 1; i <= pluginsdk.PolicyControlListMaxEntries; i++ {
				host.entries = append(host.entries, entrySnapshot(pluginsdk.PolicyEntryHTTP, fmt.Sprint(i), fmt.Sprintf("entry-token-%012d", i)))
			}
			controller := NewController(host, DefaultConfiguration())
			req := uiRequest(http.MethodGet, tc.path, "")
			var size, calls int
			b.ReportAllocs()
			for b.Loop() {
				host.policyCalls = host.policyCalls[:0]
				rec := httptest.NewRecorder()
				controller.ServeHTTP(rec, req)
				if rec.Code != http.StatusOK {
					b.Fatal(rec.Code, rec.Body.String())
				}
				size, calls = rec.Body.Len(), len(host.policyCalls)
			}
			b.ReportMetric(float64(size), "bytes/response")
			b.ReportMetric(float64(calls), "rpc/read")
		})
	}
}

func TestIPEntryLimitIsReportedBeforeFilteringByNode(t *testing.T) {
	host := &runtimeStub{}
	for i := 1; i <= pluginsdk.PolicyControlListMaxEntries; i++ {
		host.entries = append(host.entries, entrySnapshot(pluginsdk.PolicyEntryHTTP, fmt.Sprint(i), fmt.Sprintf("entry-token-%012d", i)))
	}
	rec := httptest.NewRecorder()
	activeUIController(t, host).ServeHTTP(rec, uiRequest(http.MethodGet, "/api/ip/state?section=entries&node_id=other", ""))
	var got entrySection
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil || rec.Code != http.StatusOK || !got.AtLimit || got.Entries == nil || len(*got.Entries) != 0 {
		t.Fatalf("capped response: %d %s", rec.Code, rec.Body.String())
	}
}
