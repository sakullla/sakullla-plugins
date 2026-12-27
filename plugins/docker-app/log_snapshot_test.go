package dockerapp

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestUnchangedLogSnapshotFromAgentToBrowser(t *testing.T) {
	t.Parallel()
	calls := 0
	text := []byte(strings.Repeat("web | ready\n", 2048))
	agent := newCallController(t, t.TempDir(), CommandRunnerFunc(func(_ context.Context, _ string, _ string, args ...string) ([]byte, error) {
		calls++
		if strings.Join(args, " ") != "compose logs --no-color --tail 100 web" {
			t.Fatalf("unexpected log options: %v", args)
		}
		return text, nil
	}), nil)
	catalog := NewReportedEngineCatalog()
	catalog.Replace(AgentEngineReport{AgentID: "agent-1", Online: true, Installed: true, Version: "27.1.1"})
	panel := newSchedulerTestController(t, ControllerConfig{
		UIEngineSource: catalog,
		UIApply:        AppApplyExecutorFunc(func(context.Context, App) error { return nil }),
		UILogOptions: AppLogOptionsReaderFunc(func(ctx context.Context, app App, opts LogReadOptions) (LogReadResult, error) {
			payload, err := json.Marshal(composeCallRequest{Action: "logs", AppID: app.ID, Service: opts.Service, Tail: opts.Tail, IfLogsTag: opts.IfLogsTag})
			if err != nil {
				return LogReadResult{}, err
			}
			raw, err := agent.Call(ctx, "gen-1", pluginCallComposeName, payload)
			if err != nil {
				return LogReadResult{}, err
			}
			var result LogReadResult
			if err := json.Unmarshal(raw, &result); err != nil {
				return LogReadResult{}, err
			}
			if result.Unchanged && len(raw) > 256 {
				t.Fatalf("unchanged node frame too large: %d bytes", len(raw))
			}
			return result, nil
		}),
	})
	uiDeployCompose(t, panel, "media", "agent-1", "services:\n  web:\n    image: nginx:1.27.0\n")
	read := func(tag string, want int) appAPIResponse {
		t.Helper()
		rec := httptest.NewRecorder()
		panel.ServeHTTP(rec, uiJSONRequest(http.MethodPost, "/api/apps/media/logs", `{"service":"web","tail":100,"if_logs_tag":"`+tag+`"}`))
		if rec.Code != want {
			t.Fatalf("HTTP %d want %d, bytes %d", rec.Code, want, rec.Body.Len())
		}
		var response appAPIResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
			t.Fatal(err)
		}
		if response.LogsUnchanged && rec.Body.Len() > 256 {
			t.Fatalf("unchanged panel frame too large: %d bytes", rec.Body.Len())
		}
		return response
	}
	initial := read("", http.StatusOK)
	if initial.Logs != string(text) || initial.LogsUnchanged || !validLogTag(initial.LogsTag) {
		t.Fatal("did not receive initial snapshot")
	}
	next := read(initial.LogsTag, http.StatusOK)
	if next.Logs != "" || !next.LogsUnchanged || next.LogsTag != initial.LogsTag || !next.LogsOptionsSupported {
		t.Fatal("unchanged snapshot was not elided")
	}
	text = []byte("web | changed\n")
	changed := read(initial.LogsTag, http.StatusOK)
	if changed.Logs != string(text) || changed.LogsUnchanged || changed.LogsTag == initial.LogsTag {
		t.Fatal("missed a changed snapshot")
	}
	text = nil
	empty := read(changed.LogsTag, http.StatusOK)
	if empty.Logs != "" || empty.LogsUnchanged || empty.LogsTag == changed.LogsTag {
		t.Fatal("empty and unchanged must differ")
	}
	read("not-a-tag", http.StatusBadRequest)
	if calls != 4 {
		t.Fatalf("%d reads, expected 4", calls)
	}
}

func TestBoundedLogSnapshotTruncationIsIndependentOfTag(t *testing.T) {
	output := bytes.Repeat([]byte("a"), maxComposeLogBytes)
	var r LogReadResult
	r.setSnapshot(output, "")
	tag := r.LogsTag
	r.setSnapshot(append([]byte("discarded\n"), output...), tag)
	if !r.Unchanged || !r.Truncated || r.LogsTag != tag || r.Logs != "" {
		t.Fatal("truncation metadata lost")
	}
}

func BenchmarkLogSnapshotFrame(b *testing.B) {
	output := bytes.Repeat([]byte("web | container ready\n"), maxComposeLogBytes/22)
	var initial LogReadResult
	initial.setSnapshot(output, "")
	for _, tc := range []struct{ name, tag string }{{"full", ""}, {"unchanged", initial.LogsTag}} {
		b.Run(tc.name, func(b *testing.B) {
			b.ReportAllocs()
			var frame []byte
			for b.Loop() {
				result := LogReadResult{OptionsSupported: true, Tail: 2000}
				result.setSnapshot(output, tc.tag)
				var err error
				frame, err = json.Marshal(result)
				if err != nil {
					b.Fatal(err)
				}
			}
			b.ReportMetric(float64(len(frame)), "bytes/frame")
		})
	}
}
