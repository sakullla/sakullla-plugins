package ippolicy

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	sdk "github.com/sakullla/nginx-reverse-emby/plugin-sdk/go"
)

type codeEventRuntime struct {
	*runtimeStub
	started chan string
	release chan struct{}
	fail    string
}

func (r *codeEventRuntime) Call(ctx context.Context, call sdk.HostRuntimeCall, result any) error {
	var req sdk.EventListRequest
	if call.Operation != sdk.HostRuntimeEventList || json.Unmarshal(call.Payload, &req) != nil || req.Validate() != nil ||
		req.AgentID != "local" || req.Limit != recentEventLimit || req.Path != "/media" || req.Disposition != "observe" {
		return errors.New("event filters or budget missing")
	}
	if r.started != nil {
		select {
		case r.started <- req.Code:
		case <-ctx.Done():
			return ctx.Err()
		}
		select {
		case <-r.release:
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	if r.fail == req.Code || r.fail == "all" {
		return errors.New("event unavailable")
	}
	resp := result.(*sdk.EventListResponse)
	// Mismatched rows must never reach the page, even on a partial failure.
	resp.Events = []sdk.PolicyEvent{
		{Code: "waf.rule_match", AgentID: "local"},
		{Code: req.Code, AgentID: "private"},
		{Code: req.Code, Context: &sdk.PolicyDiagnosticContext{NodeID: "other"}},
	}
	offset := 0
	if req.Code == "ip.check_failure" {
		offset = 1
	}
	for i := range recentEventLimit {
		index := 2*i + offset
		stamp := time.Unix(1900000000, -int64(index)*500000000).UTC()
		resp.Events = append(resp.Events, sdk.PolicyEvent{Code: req.Code, AgentID: "local", EventID: fmt.Sprint(index),
			Path: "/media/stream", CreatedAt: stamp.Format(time.RFC3339Nano)})
	}
	return nil
}

const ipEventURL = "/api/ip/state?section=events&node_id=local&path=%2Fmedia&disposition=observe&include_entries=false"

func TestIPEventsReadBothCodesConcurrentlyBeforeApplyingWindow(t *testing.T) {
	r := &codeEventRuntime{runtimeStub: &runtimeStub{}, started: make(chan string, 2), release: make(chan struct{})}
	controller := activeUIController(t, r)
	ctx, cancel := context.WithTimeout(t.Context(), 4*time.Second)
	defer cancel()
	done := make(chan *httptest.ResponseRecorder, 1)
	go func() {
		rec := httptest.NewRecorder()
		controller.ServeHTTP(rec, uiRequest(http.MethodGet, ipEventURL, "").WithContext(ctx))
		done <- rec
	}()
	seen := map[string]bool{}
	for range 2 {
		select {
		case code := <-r.started:
			seen[code] = true
		case <-ctx.Done():
			t.Fatal("IP event calls were not issued concurrently")
		}
	}
	close(r.release)
	rec := <-done
	var response APIResponse
	if rec.Code != http.StatusOK || json.Unmarshal(rec.Body.Bytes(), &response) != nil || !response.Ready ||
		!seen["ip.rule_match"] || !seen["ip.check_failure"] || len(response.Issues) > 0 ||
		len(response.Events) != recentEventLimit || len(r.policyCalls) != 1 || r.policyCalls[0].Action != sdk.PolicyControlInspect {
		t.Fatalf("code=%d reads=%v issues=%v events=%d policy=%v", rec.Code, seen, response.Issues, len(response.Events), r.policyCalls)
	}
	for i, event := range response.Events {
		if event.EventID != fmt.Sprint(i) || event.AgentID != "local" {
			t.Fatalf("event %d: %+v", i, event)
		}
	}
}

func TestIPEventsRetainAvailableCategoryAndReportIncompleteData(t *testing.T) {
	for _, failed := range []string{"ip.rule_match", "ip.check_failure", "all"} {
		t.Run(failed, func(t *testing.T) {
			r := &codeEventRuntime{runtimeStub: &runtimeStub{}, fail: failed}
			response := activeUIController(t, r).state(uiRequest(http.MethodGet, ipEventURL, ""))
			if len(response.Issues) != 1 || !strings.Contains(response.Issues[0], "诊断事件") ||
				(len(response.Events) == 0) != (failed == "all") {
				t.Fatalf("issues %v, events %d", response.Issues, len(response.Events))
			}
			for _, event := range response.Events {
				if event.Code == failed || event.AgentID != "local" || !strings.HasPrefix(event.Code, "ip.") {
					t.Fatalf("unexpected event %+v", event)
				}
			}
		})
	}
}
