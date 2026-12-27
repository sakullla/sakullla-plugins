package imagetar

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func sampleImageMetadata(t testing.TB) (manifest, config []byte) {
	t.Helper()
	config = []byte(fmt.Sprintf(`{"architecture":"amd64","os":"linux","rootfs":{"type":"layers","diff_ids":[%q]}}`, digest([]byte("diff"))))
	image := manifestDocument{
		SchemaVersion: 2, MediaType: "application/vnd.oci.image.manifest.v1+json",
		Config: descriptor{MediaType: "application/vnd.oci.image.config.v1+json", Digest: digest(config), Size: int64(len(config))},
		Layers: []descriptor{{MediaType: "application/vnd.oci.image.layer.v1.tar+gzip", Digest: digest([]byte("blob")), Size: 4}},
	}
	manifest, err := json.Marshal(image)
	if err != nil {
		t.Fatal(err)
	}
	return manifest, config
}

func serveImageMetadata(w http.ResponseWriter, r *http.Request, manifest, config []byte) {
	switch {
	case strings.Contains(r.URL.Path, "/manifests/"):
		w.Header().Set("Content-Type", "application/vnd.oci.image.manifest.v1+json")
		_, _ = w.Write(manifest)
	case strings.HasSuffix(r.URL.Path, "/blobs/"+digest(config)):
		_, _ = w.Write(config)
	default:
		http.NotFound(w, r)
	}
}

// Measure a cold batch of eight distinct repositories. No layer data is transferred.
func BenchmarkOfflineBatch(b *testing.B) {
	manifest, config := sampleImageMetadata(b)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(15 * time.Millisecond)
		serveImageMetadata(w, r, manifest, config)
	}))
	defer server.Close()
	handler, manager := newOfflineFixture(b, server.URL)
	defer manager.Close()
	n := 0
	b.ReportAllocs()
	for b.Loop() {
		var query strings.Builder
		for i := range 8 {
			fmt.Fprintf(&query, "&image=example/app%d-%d:latest", n, i)
		}
		n++
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodHead, "/api/offline?"+query.String(), nil))
		if rec.Code != 200 {
			b.Fatalf("HEAD %d %s", rec.Code, rec.Body.String())
		}
	}
}
