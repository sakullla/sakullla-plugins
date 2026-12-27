package ui_test

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/sakullla/sakullla-plugins/internal/ui/assetcache"
)

// Keep the real four pages aligned with the cache's sibling-only URL
// rewriting. Every linked asset must round-trip byte for byte.
func TestStaticAssetDelivery(t *testing.T) {
	links := regexp.MustCompile(`(?:src|href)="(/?[^"?]+\.(?:css|js))(\?v=[a-f0-9]{64})?"`)
	root := os.DirFS("../..")
	for _, folder := range []string{"docker-app/assets/ui", "waf/assets/ui", "doh/static", "accelerator-sources/web/static"} {
		t.Run(folder, func(t *testing.T) {
			dir := "plugins/" + folder
			bundle := assetcache.New(root, dir)
			total, wire := 0, 0
			load := func(route string) []byte {
				t.Helper()
				req := httptest.NewRequest("GET", route, nil)
				req.Header.Set("Accept-Encoding", "gzip, br")
				out := httptest.NewRecorder()
				if !bundle.Serve(out, req) || out.Code != http.StatusOK {
					t.Fatalf("failed to load %q, status=%d", route, out.Code)
				}
				wire += out.Body.Len()
				body := out.Body.Bytes()
				if out.Header().Get("Content-Encoding") == "gzip" {
					z, err := gzip.NewReader(out.Body)
					if err != nil {
						t.Fatal(route, err)
					}
					body, err = io.ReadAll(z)
					if err != nil {
						t.Fatal(route, err)
					}
					z.Close()
				}
				total += len(body)
				if strings.Contains(out.Header().Get("Cache-Control"), "immutable") != (route != "/") {
					t.Fatal("incorrect lifetime", route)
				}
				req.Header.Set("If-None-Match", out.Header().Get("ETag"))
				hit := httptest.NewRecorder()
				if !bundle.Serve(hit, req) || hit.Code != http.StatusNotModified || hit.Body.Len() != 0 {
					t.Fatal("retransmitted unchanged asset", route)
				}
				return body
			}
			html := load("/")
			all := links.FindAllSubmatch(html, -1)
			if len(all) < 4 {
				t.Fatal("missing scripts or styles")
			}
			for _, match := range all {
				name := strings.TrimPrefix(string(match[1]), "/")
				expected, err := fs.ReadFile(root, dir+"/"+name)
				if err != nil {
					t.Fatal(err)
				}
				version := fmt.Sprintf("?v=%x", sha256.Sum256(expected))
				if string(match[2]) != version {
					t.Fatalf("missing or incorrect version for %s", name)
				}
				if got := load("/" + name + version); !bytes.Equal(got, expected) {
					t.Fatalf("%s changed during delivery", name)
				}
			}
			if wire >= total {
				t.Fatal("compression did not reduce transfer size")
			}
			t.Logf("%d resources, identity=%d bytes, gzip=%d bytes (%.1f%% smaller), unchanged index=304", len(all)+1, total, wire, 100*(1-float64(wire)/float64(total)))
		})
	}
}
