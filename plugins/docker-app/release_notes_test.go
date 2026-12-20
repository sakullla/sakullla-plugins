package dockerapp

import (
	"context"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestResolveImageGitHubRepoAndReleaseNotesCacheAndRateLimit(t *testing.T) {
	t.Parallel()

	cases := []struct {
		image     string
		wantOwner string
		wantRepo  string
		wantOK    bool
	}{
		{"ghcr.io/immich-app/immich-server:v1.120.0", "immich-app", "immich", true},
		{"ghcr.io/open-webui/open-webui:main", "open-webui", "open-webui", true},
		{"lscr.io/linuxserver/jellyfin:latest", "linuxserver", "docker-jellyfin", true},
		{"vaultwarden/server:1.32.0", "dani-garcia", "vaultwarden", true},
		{"jellyfin/jellyfin:10.9.11", "jellyfin", "jellyfin", true},
		{"registry.private.corp/internal/app:1.0", "", "", false},
	}
	for _, tc := range cases {
		o, r, ok := ResolveImageGitHubRepo(tc.image)
		if ok != tc.wantOK || o != tc.wantOwner || r != tc.wantRepo {
			t.Errorf("ResolveImageGitHubRepo(%q) = (%q,%q,%v), want (%q,%q,%v)", tc.image, o, r, ok, tc.wantOwner, tc.wantRepo, tc.wantOK)
		}
	}

	var apiHits atomic.Int32
	var rateLimitMode atomic.Bool
	ghServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		apiHits.Add(1)
		if rateLimitMode.Load() {
			w.WriteHeader(http.StatusForbidden)
			_, _ = w.Write([]byte(`{"message":"API rate limit exceeded"}`))
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode([]githubReleaseAPIItem{
			{
				TagName:     "v2.0.0",
				Name:        "Release 2.0.0",
				Body:        "<b>Breaking:</b> API token=leakme123 removed\n- Faster startup",
				HTMLURL:     "https://github.com/open-webui/open-webui/releases/tag/v2.0.0",
				PublishedAt: "2026-12-19T12:00:00Z",
			},
			{
				TagName:     "v1.9.0",
				Name:        "Release 1.9.0",
				Body:        "Minor fixes",
				HTMLURL:     "https://github.com/open-webui/open-webui/releases/tag/v1.9.0",
				PublishedAt: "2026-12-01T12:00:00Z",
			},
		})
	}))
	defer ghServer.Close()

	now := time.Date(2026, 12, 20, 4, 0, 0, 0, time.UTC)
	ctrl := newTestUIController(t, ControllerConfig{
		SSRFPublicClient:    ghServer.Client(),
		ReleaseNotesAPIBase: ghServer.URL,
		SchedulerNow:        func() time.Time { return now },
	})

	// 1st request fetches live, strips HTML, redacts secret, marks major upgrade.
	rec1 := httptest.NewRecorder()
	ctrl.ServeHTTP(rec1, newAuthorizedUIRequest(http.MethodGet, "/api/images/release-notes?image=ghcr.io/open-webui/open-webui:v1.9.0&from=v1.9.0&to=v2.0.0", nil))
	if rec1.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec1.Code, rec1.Body.String())
	}
	var resp1 appAPIResponse
	if err := json.Unmarshal(rec1.Body.Bytes(), &resp1); err != nil {
		t.Fatal(err)
	}
	if resp1.ReleaseNotes == nil || !resp1.ReleaseNotes.Available || !resp1.ReleaseNotes.MajorUpgrade || resp1.ReleaseNotes.Cached {
		t.Fatalf("unexpected 1st release notes: %#v", resp1.ReleaseNotes)
	}
	if strings.Contains(resp1.ReleaseNotes.Summary, "<b>") || strings.Contains(resp1.ReleaseNotes.Summary, "leakme123") {
		t.Fatalf("release notes summary was not sanitized: %q", resp1.ReleaseNotes.Summary)
	}

	// 2nd request within 30m served from cache (apiHits stays 1).
	now = now.Add(10 * time.Minute)
	rec2 := httptest.NewRecorder()
	ctrl.ServeHTTP(rec2, newAuthorizedUIRequest(http.MethodGet, "/api/images/release-notes?image=ghcr.io/open-webui/open-webui:v1.9.0&from=v1.9.0&to=v2.0.0", nil))
	var resp2 appAPIResponse
	_ = json.Unmarshal(rec2.Body.Bytes(), &resp2)
	if !resp2.ReleaseNotes.Cached || apiHits.Load() != 1 {
		t.Fatalf("expected 30m cache hit (hits=%d cached=%v)", apiHits.Load(), resp2.ReleaseNotes.Cached)
	}

	// Rate-limited (403) response degrades gracefully and caches failure for 5m.
	rateLimitMode.Store(true)
	rec3 := httptest.NewRecorder()
	ctrl.ServeHTTP(rec3, newAuthorizedUIRequest(http.MethodGet, "/api/images/release-notes?image=jellyfin/jellyfin:10.9.11&from=10.9.11&to=10.10.0", nil))
	var resp3 appAPIResponse
	_ = json.Unmarshal(rec3.Body.Bytes(), &resp3)
	if resp3.ReleaseNotes.Available || resp3.ReleaseNotes.DegradedReason != "rate_limited" {
		t.Fatalf("expected graceful rate_limited degradation: %#v", resp3.ReleaseNotes)
	}
	hitsBefore := apiHits.Load()
	rec4 := httptest.NewRecorder()
	ctrl.ServeHTTP(rec4, newAuthorizedUIRequest(http.MethodGet, "/api/images/release-notes?image=jellyfin/jellyfin:10.9.11&from=10.9.11&to=10.10.0", nil))
	if apiHits.Load() != hitsBefore {
		t.Fatalf("expected 5m failure backoff cache hit; hits grew from %d to %d", hitsBefore, apiHits.Load())
	}
}

func TestComposeImportURLNormalizesGitHubAndBlocksSSRF(t *testing.T) {
	t.Parallel()

	normalized, err := NormalizeComposeImportURL("https://github.com/org/repo/blob/main/deploy/compose.yaml")
	if err != nil {
		t.Fatalf("NormalizeComposeImportURL failed: %v", err)
	}
	if normalized != "https://raw.githubusercontent.com/org/repo/main/deploy/compose.yaml" {
		t.Fatalf("normalized = %q", normalized)
	}

	// Mock HTTPS server reached via SSRF-safe client with pinned public IP test hook.
	var requestedPath string
	tlsServer := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestedPath = r.URL.Path
		if r.URL.Path == "/org/repo/main/big.yaml" {
			_, _ = w.Write([]byte(strings.Repeat("a", MaxConfigBytes+10)))
			return
		}
		_, _ = w.Write([]byte("services:\n  app:\n    image: nginx:1.27\n    environment:\n      TOKEN: ${TOKEN:?required}\n"))
	}))
	defer tlsServer.Close()

	// Build a StrictPublic client whose transport dials tlsServer with tlsServer's test TLS config.
	baseTransport := tlsServer.Client().Transport.(*http.Transport).Clone()
	ssrfClient := NewSSRFHTTPClient(SSRFClientOptions{
		Policy:  SSRFPolicyStrictPublic,
		Timeout: 5 * time.Second,
		LookupIP: func(_ context.Context, host string) ([]netip.Addr, error) {
			if host == "raw.githubusercontent.com" {
				return []netip.Addr{netip.MustParseAddr("185.199.108.133")}, nil
			}
			return []netip.Addr{netip.MustParseAddr("127.0.0.1")}, nil
		},
		BaseDial: func(ctx context.Context, network, _ string) (net.Conn, error) {
			return (&net.Dialer{}).DialContext(ctx, network, tlsServer.Listener.Addr().String())
		},
	})
	tlsCfg := baseTransport.TLSClientConfig.Clone()
	tlsCfg.ServerName = "example.com"
	ssrfClient.Transport.(*http.Transport).TLSClientConfig = tlsCfg

	ctrl := newTestUIController(t, ControllerConfig{SSRFPublicClient: ssrfClient})

	// Valid GitHub blob URL imports draft with variables and lint findings, and does NOT auto-deploy.
	okRec := httptest.NewRecorder()
	ctrl.ServeHTTP(okRec, newJSONUIRequest(t, http.MethodPost, "/api/compose/import-url", map[string]any{
		"url": "https://github.com/org/repo/blob/main/compose.yaml",
	}))
	if okRec.Code != http.StatusOK {
		t.Fatalf("import valid URL status=%d body=%s", okRec.Code, okRec.Body.String())
	}
	var okResp appAPIResponse
	if err := json.Unmarshal(okRec.Body.Bytes(), &okResp); err != nil {
		t.Fatal(err)
	}
	if okResp.ImportedCompose == nil || requestedPath != "/org/repo/main/compose.yaml" || len(okResp.ImportedCompose.Variables) != 1 {
		t.Fatalf("unexpected import result: %#v path=%q", okResp.ImportedCompose, requestedPath)
	}
	if len(ctrl.Apps()) != 0 {
		t.Fatal("import-url must not auto-deploy")
	}

	// SSRF URLs rejected with 400.
	for _, blocked := range []string{
		"http://127.0.0.1/compose.yaml",
		"https://10.0.0.5/compose.yaml",
		"https://169.254.169.254/latest/meta-data/",
		"http://raw.githubusercontent.com/org/repo/main/compose.yaml",
	} {
		badRec := httptest.NewRecorder()
		ctrl.ServeHTTP(badRec, newJSONUIRequest(t, http.MethodPost, "/api/compose/import-url", map[string]any{"url": blocked}))
		if badRec.Code != http.StatusBadRequest {
			t.Errorf("expected 400 for blocked URL %q, got %d body=%s", blocked, badRec.Code, badRec.Body.String())
		}
	}

	// Oversized payload > MaxConfigBytes rejected with 400.
	bigRec := httptest.NewRecorder()
	ctrl.ServeHTTP(bigRec, newJSONUIRequest(t, http.MethodPost, "/api/compose/import-url", map[string]any{
		"url": "https://raw.githubusercontent.com/org/repo/main/big.yaml",
	}))
	if bigRec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for oversized remote compose, got %d body=%s", bigRec.Code, bigRec.Body.String())
	}
}
