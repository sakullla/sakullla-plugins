package assetcache

import (
	"bytes"
	"compress/gzip"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
)

func bundleFixture(script string) *Bundle {
	return New(fstest.MapFS{
		"ui/index.html": &fstest.MapFile{Data: []byte(`<script src="app.js"></script><link rel="stylesheet" href="/kit.css"><a href="/api/list">list</a>`)},
		"ui/app.js":     &fstest.MapFile{Data: []byte(script)},
		"ui/kit.css":    &fstest.MapFile{Data: []byte("p {color: red}")},
	}, "ui")
}

func serve(t *testing.T, b *Bundle, method, url string, headers map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, url, nil)
	for key, value := range headers {
		req.Header.Set(key, value)
	}
	rec := httptest.NewRecorder()
	if !b.Serve(rec, req) {
		t.Fatalf("not served: %s", url)
	}
	return rec
}

func TestCacheUpdatesOnlyChangedAssets(t *testing.T) {
	v1, v2 := "window.test=1", "window.test=2"
	one, two := bundleFixture(v1), bundleFixture(v2)
	old := serve(t, one, "GET", "/", nil)
	if !strings.Contains(old.Body.String(), `src="app.js?v=`+digest([]byte(v1))+`"`) || !strings.Contains(old.Body.String(), `href="/api/list"`) {
		t.Fatal(old.Body.String())
	}
	if !strings.Contains(old.Header().Get("Cache-Control"), "no-cache") {
		t.Fatal(old.Header())
	}
	etag := old.Header().Get("ETag")
	if etag == "" {
		t.Fatal("missing index validator")
	}
	check := map[string]string{"If-None-Match": etag}
	same := serve(t, one, "GET", "/", check)
	if same.Code != http.StatusNotModified || same.Body.Len() != 0 {
		t.Fatalf("unchanged index: %d / %d", same.Code, same.Body.Len())
	}
	changed := serve(t, two, "GET", "/", check)
	if changed.Code != http.StatusOK || etag == changed.Header().Get("ETag") || !strings.Contains(changed.Body.String(), "?v="+digest([]byte(v2))) {
		t.Fatal("stale index after upgrade")
	}
	for _, rec := range []*httptest.ResponseRecorder{old, changed} {
		if !strings.Contains(rec.Body.String(), `href="/kit.css?v=`+digest([]byte("p {color: red}"))+`"`) {
			t.Fatal("unchanged stylesheet URL changed")
		}
	}
	for _, suffix := range []string{"", "?v=bad", "?v=" + digest([]byte(v1)), "?v=" + digest([]byte(v2)) + "&x=1", "?v=" + digest([]byte(v2))} {
		out := serve(t, two, "GET", "/app.js"+suffix, nil)
		immutable := strings.Contains(out.Header().Get("Cache-Control"), "immutable")
		if out.Body.String() != v2 || immutable != (suffix == "?v="+digest([]byte(v2))) {
			t.Fatalf("invalid immutable policy for %q", suffix)
		}
	}
}

func TestAssetNegotiationAndRouting(t *testing.T) {
	body := strings.Repeat("const word = 'test';\n", 600)
	b := bundleFixture(body)
	identity := serve(t, b, "GET", "/app.js", nil)
	for _, tc := range []struct {
		accept string
		gzip   bool
	}{
		{"gzip", true}, {"br, Gzip;q=0.8", true}, {"*", true}, {"", false}, {"br", false}, {"*;q=1, gzip;q=0", false}, {"gzip;q=broken", false},
	} {
		result := serve(t, b, "GET", "/app.js", map[string]string{"Accept-Encoding": tc.accept})
		if result.Code != 200 || result.Header().Get("Vary") != "Accept-Encoding" || (result.Header().Get("Content-Encoding") == "gzip") != tc.gzip || !strings.Contains(result.Header().Get("Content-Type"), "javascript") {
			t.Fatal(tc.accept, result.Header())
		}
		if tc.gzip {
			if result.Header().Get("ETag") == identity.Header().Get("ETag") || result.Body.Len() >= len(body) {
				t.Fatal("invalid compressed representation")
			}
			z, err := gzip.NewReader(result.Body)
			if err != nil {
				t.Fatal(err)
			}
			raw, err := io.ReadAll(z)
			if err != nil || string(raw) != body {
				t.Fatal("corrupt compressed body", err)
			}
			z.Close()
			head := serve(t, b, "HEAD", "/app.js", map[string]string{"Accept-Encoding": tc.accept})
			if head.Body.Len() != 0 || head.Header().Get("ETag") != result.Header().Get("ETag") {
				t.Fatal("HEAD differs from GET")
			}
			check := serve(t, b, "GET", "/app.js", map[string]string{"Accept-Encoding": tc.accept, "If-None-Match": head.Header().Get("ETag")})
			if check.Code != 304 || check.Body.Len() != 0 {
				t.Fatal("compressed response was retransmitted")
			}
		} else if result.Body.String() != body {
			t.Fatal("invalid identity response")
		}
	}
	partial := serve(t, b, "GET", "/app.js", map[string]string{"Range": "bytes=0-4", "Accept-Encoding": "gzip"})
	if partial.Code != http.StatusPartialContent || !bytes.Equal(partial.Body.Bytes(), []byte("const")) || partial.Header().Get("Content-Encoding") != "" {
		t.Fatal("bad byte range", partial.Header())
	}
	if status := serve(t, b, "POST", "/app.js", nil).Code; status != http.StatusMethodNotAllowed {
		t.Fatal(status)
	}
	for _, url := range []string{"/api/list", "/api/app.js", "/missing", "/../app.js"} {
		rec := httptest.NewRecorder()
		if b.Serve(rec, httptest.NewRequest("GET", url, nil)) || len(rec.Header()) != 0 {
			t.Fatalf("non-asset intercepted: %s", url)
		}
	}
	req := httptest.NewRequest("GET", "/doh/", nil)
	rec := httptest.NewRecorder()
	if !b.ServeFile(rec, req, "ui/index.html") || req.URL.Path != "/doh/" || rec.Code != 200 {
		t.Fatal("prefixed mount changed request or redirected")
	}
}

func TestGroupDeliveryAndFallback(t *testing.T) {
	const first = `<script src="one.js" defer></script>`
	const last = `<script src="two.js" defer></script>`
	const middle = `<script src="middle.js" defer></script>`
	spec := Group{Name: "pack.js", First: "one.js", Last: "two.js"}
	prefix := strings.Repeat("a(); // comment\n", 100)
	member := "(function() {})()"
	bundle := func(inner, second string) *Bundle {
		return New(fstest.MapFS{
			"ui/index.html": {Data: []byte(first + "\n " + inner + " " + last)},
			"ui/one.js":     {Data: []byte(prefix)},
			"ui/middle.js":  {Data: []byte(second)},
			"ui/two.js":     {Data: []byte(member)},
		}, "ui", spec)
	}
	b := bundle(middle, member)
	want := prefix + "\n;\n" + member + "\n;\n" + member
	url := "pack.js?v=" + digest([]byte(want))
	index := serve(t, b, "GET", "/", nil)
	if index.Body.String() != `<script src="`+url+`" defer fetchpriority="high"></script>` {
		t.Fatal(index.Body.String())
	}
	updated := serve(t, bundle(middle, "changed()"), "GET", "/", map[string]string{"If-None-Match": index.Header().Get("ETag")})
	if updated.Code != 200 || strings.Contains(updated.Body.String(), url) {
		t.Fatal("a changed middle file did not invalidate the page and bundle")
	}
	if len(b.index()) != 2 || serve(t, b, "GET", "/middle.js", nil).Body.String() != member {
		t.Fatal("original paths must remain accessible without duplicate cache entries")
	}
	if got := serve(t, b, "GET", "/"+url, nil); got.Body.String() != want || !strings.Contains(got.Header().Get("Cache-Control"), "immutable") {
		t.Fatal("bad grouped identity response")
	}
	partial := serve(t, b, "GET", "/"+url, map[string]string{"Range": "bytes=-8", "Accept-Encoding": "gzip"})
	if partial.Code != 206 || partial.Body.String() != want[len(want)-8:] {
		t.Fatal("bad range across grouped assets")
	}
	packed := serve(t, b, "GET", "/"+url, map[string]string{"Accept-Encoding": "gzip"})
	z, err := gzip.NewReader(packed.Body)
	if err != nil {
		t.Fatal(err)
	}
	got, err := io.ReadAll(z)
	z.Close()
	if err != nil || string(got) != want {
		t.Fatal("gzip differs from identity")
	}
	if serve(t, b, "POST", "/"+url, nil).Code != http.StatusMethodNotAllowed {
		t.Fatal("group did not preserve SDK method checks")
	}
	for _, tc := range []struct{ inner, body string }{
		{`<script src="middle.js" async></script>`, member},
		{`<script src="missing.js" defer></script>`, member},
		{`<meta name="theme-color" content="black">`, member},
		{middle, strings.Repeat("a", maxGroupBytes)},
	} {
		plain := bundle(tc.inner, tc.body)
		html := serve(t, plain, "GET", "/", nil).Body.String()
		if !strings.Contains(html, "one.js?v=") || !strings.Contains(html, "two.js?v=") || strings.Contains(html, "pack.js") {
			t.Fatalf("expected safe fallback, got %s", html)
		}
	}
}
