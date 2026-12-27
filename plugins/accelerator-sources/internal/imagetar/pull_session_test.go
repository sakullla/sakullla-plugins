package imagetar

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

func readPullPart(t testing.TB, handler *Handler, ref imageRef, name string) {
	t.Helper()
	resp, err := handler.fetch(context.Background(), ref, "/v2/"+ref.Repository+"/blobs/"+name, "application/octet-stream")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if _, err := io.Copy(io.Discard, resp.Body); err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("status=%d err=%v", resp.StatusCode, err)
	}
}

func BenchmarkLayerPullSession(b *testing.B) {
	var calls atomic.Int64
	srv := httptest.NewUnstartedServer(nil)
	srv.Config.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		time.Sleep(12 * time.Millisecond)
		if r.URL.Path == "/token" {
			_, _ = io.WriteString(w, `{"token":"fixture","expires_in":300}`)
			return
		}
		if r.Header.Get("Authorization") != "Bearer fixture" {
			w.Header().Set("WWW-Authenticate", `Bearer realm="`+srv.URL+`/token",service="fixture",scope="repository:example/app:pull"`)
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		_, _ = io.WriteString(w, "layer")
	})
	srv.Start()
	defer srv.Close()
	h, m := newOfflineFixture(b, srv.URL)
	defer m.Close()
	warm, _ := h.parseImageRef("example/app:latest")
	readPullPart(b, h, warm, "initial")
	calls.Store(0)
	b.ReportAllocs()
	for b.Loop() {
		ref, _ := h.parseImageRef("example/app:latest")
		for i := range 8 {
			readPullPart(b, h, ref, fmt.Sprint(i))
		}
	}
	b.ReportMetric(float64(calls.Load())/float64(b.N), "requests/pull")
}

func TestLayerPullSessionReusesOnlyAcceptedCredentials(t *testing.T) {
	var challenges, tokens, leaked atomic.Int32
	var rotated, noChallenge atomic.Bool
	cdn := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "" {
			leaked.Add(1)
		}
		_, _ = io.WriteString(w, "layer")
	}))
	defer cdn.Close()
	srv := httptest.NewUnstartedServer(nil)
	srv.Config.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/token", "/rotate":
			tokens.Add(1)
			_, _ = fmt.Fprintf(w, `{"token":%q,"expires_in":300}`, r.URL.Path)
			return
		case "/v2/example/other/blobs/independent":
			if r.Header.Get("Authorization") != "" {
				leaked.Add(1)
			}
			_, _ = io.WriteString(w, "public")
			return
		}
		wanted := "/token"
		if rotated.Load() {
			wanted = "/rotate"
		}
		if r.Header.Get("Authorization") != "Bearer "+wanted {
			challenges.Add(1)
			if !noChallenge.Load() || r.Header.Get("Authorization") == "" {
				w.Header().Set("WWW-Authenticate", `Bearer realm="`+srv.URL+wanted+`",scope="repository:example/app:pull"`)
			}
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		http.Redirect(w, r, cdn.URL+"/file", http.StatusTemporaryRedirect)
	})
	srv.Start()
	defer srv.Close()
	h, m := newOfflineFixture(t, srv.URL)
	defer m.Close()
	ref, _ := h.parseImageRef("example/app:latest")
	ref.Source.BlobHosts = []string{"127.0.0.1"}
	for i := range 4 {
		readPullPart(t, h, ref, fmt.Sprint(i))
	}
	if challenges.Load() != 1 || tokens.Load() != 1 {
		t.Fatalf("initial challenges=%d token calls=%d", challenges.Load(), tokens.Load())
	}
	other := ref
	other.Repository = "example/other"
	readPullPart(t, h, other, "independent")
	rotated.Store(true)
	readPullPart(t, h, ref, "rotated")
	readPullPart(t, h, ref, "reuse")
	if challenges.Load() != 2 || tokens.Load() != 2 {
		t.Fatalf("rotated challenges=%d token calls=%d", challenges.Load(), tokens.Load())
	}
	rotated.Store(false)
	noChallenge.Store(true)
	readPullPart(t, h, ref, "rediscover")
	readPullPart(t, h, ref, "again")
	if challenges.Load() != 4 || tokens.Load() != 3 || leaked.Load() != 0 {
		t.Fatalf("rediscovery challenges=%d tokens=%d cross-scope=%d", challenges.Load(), tokens.Load(), leaked.Load())
	}
	m.Tokens().Delete(ref.pull.Load().key)
	readPullPart(t, h, ref, "evicted")
	if challenges.Load() != 5 || tokens.Load() != 4 {
		t.Fatal("ignored eviction of cached token")
	}
}

func TestLayerPullSessionStopsAfterRepeatedChallenge(t *testing.T) {
	var calls atomic.Int32
	srv := httptest.NewUnstartedServer(nil)
	srv.Config.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/token" {
			_, _ = io.WriteString(w, `{"token":"rejected","expires_in":300}`)
			return
		}
		calls.Add(1)
		w.Header().Set("WWW-Authenticate", `Bearer realm="`+srv.URL+`/token",scope="repository:example/app:pull"`)
		w.WriteHeader(http.StatusUnauthorized)
	})
	srv.Start()
	defer srv.Close()
	h, m := newOfflineFixture(t, srv.URL)
	defer m.Close()
	ref, _ := h.parseImageRef("example/app:latest")
	resp, err := h.fetch(t.Context(), ref, "/v2/example/app/manifests/latest", manifestAccept)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized || calls.Load() != 3 || ref.pull.Load() != nil {
		t.Fatalf("status=%d attempts=%d", resp.StatusCode, calls.Load())
	}
}
