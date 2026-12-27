package catalog

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/sakullla/sakullla-plugins/plugins/accelerator-sources/internal/upstream"
)

func TestTagPickerCachesOnlyNeededFields(t *testing.T) {
	const full = `{"count":2,"next":"page=2","results":[{"name":"RC","full_size":119,"last_updated":"2026-11-08T12:04:57Z","images":[{"architecture":"arm","variant":"v7","digest":"hidden"},{"architecture":"arm","variant":"v7"},{"architecture":"unknown"},{"architecture":"arm64"}]}]}`
	const short = `{"count":2,"next":true,"results":[{"name":"RC","full_size":119,"last_updated":"2026-11-08","images":[{"architecture":"arm","variant":"v7"},{"architecture":"arm64"}]}]}`
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Has("view") {
			t.Error("view parameter leaked to upstream")
		}
		calls.Add(1)
		w.Header().Set("Content-Length", strconv.Itoa(len(full)))
		_, _ = io.WriteString(w, full)
	}))
	defer srv.Close()
	endpoint, _ := url.Parse(srv.URL)
	manager, err := upstream.New(upstream.Options{Resolver: catalogResolver{}})
	if err != nil {
		t.Fatal(err)
	}
	defer manager.Close()
	h, err := NewHandler(Options{Upstream: manager, Endpoint: endpoint, AllowHTTP: true, AllowPrivate: true})
	if err != nil {
		t.Fatal(err)
	}
	const raw = "/api/tags?image=test"
	const compact = raw + "&view=compact"
	for _, tc := range []struct {
		method, path, body, size string
	}{
		{"HEAD", compact, "", ""},
		{"GET", compact, short, strconv.Itoa(len(short))},
		{"GET", raw, full, strconv.Itoa(len(full))},
		{"HEAD", compact, "", strconv.Itoa(len(short))},
		{"GET", compact, short, strconv.Itoa(len(short))},
		{"GET", raw, full, strconv.Itoa(len(full))},
	} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest(tc.method, tc.path, nil))
		if w.Code != 200 || w.Body.String() != tc.body || w.Header().Get("Content-Length") != tc.size {
			t.Fatalf("%v got %d headers %v body %s", tc, w.Code, w.Header(), w.Body)
		}
	}
	if calls.Load() != 3 {
		t.Fatalf("calls = %d", calls.Load())
	}
}

func TestCompactTagLimits(t *testing.T) {
	for _, data := range []string{`null`, `{}`, `{"count":1,"results":null}`, `{"results":[`, `{"count":-1,"results":[]}`} {
		if _, err := compactTags([]byte(data)); err == nil {
			t.Errorf("accepted %s", data)
		}
	}
	got, err := compactTags([]byte(`{"count":0,"next":null,"results":[]}`))
	if err != nil || string(got) != `{"count":0,"next":false,"results":[]}` {
		t.Errorf("empty page %s: %v", got, err)
	}
	platforms := make([]string, 55)
	for i := range platforms {
		platforms[i] = fmt.Sprintf(`{"architecture":"p%d"}`, i)
	}
	tag := `{"name":"sample","images":[` + strings.Join(platforms, ",") + `]}`
	got, err = compactTags([]byte(`{"count":101,"results":[` + strings.Repeat(tag+",", 100) + tag + `]}`))
	var page struct{ Results []tagSummary }
	if err != nil || json.Unmarshal(got, &page) != nil || len(page.Results) != 100 || len(page.Results[0].Images) != 48 {
		t.Fatalf("invalid bounded page: %v", err)
	}
}

func BenchmarkCompactTagPage(b *testing.B) {
	var body bytes.Buffer
	body.WriteString(`{"count":400,"next":"page=2","results":[`)
	for tag := range 36 {
		if tag != 0 {
			body.WriteByte(',')
		}
		fmt.Fprintf(&body, `{"name":"v%d","full_size":17432190,"last_updated":"2026-10-23T10:05:00Z","images":[`, tag)
		for i, arch := range []string{"amd64", "arm", "arm64", "ppc64le", "s390x", "riscv64", "unknown", "unknown"} {
			if i != 0 {
				body.WriteByte(',')
			}
			fmt.Fprintf(&body, `{"architecture":"%s","os":"linux","variant":null,"status":"active","digest":"sha256:%064x","last_pushed":"2026-10-23T10:05:00Z","last_pulled":"2026-12-26T16:52:33Z","size":12000123}`, arch, i)
		}
		body.WriteString("]}")
	}
	body.WriteString("]}")
	b.ReportAllocs()
	var output []byte
	for b.Loop() {
		var err error
		output, err = compactTags(body.Bytes())
		if err != nil {
			b.Fatal(err)
		}
	}
	b.ReportMetric(float64(body.Len()), "original-B/page")
	b.ReportMetric(float64(len(output)), "compact-B/page")
}
