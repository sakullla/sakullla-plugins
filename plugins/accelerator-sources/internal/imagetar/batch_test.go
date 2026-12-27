package imagetar

import (
	"archive/tar"
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync/atomic"
	"testing"
)

func TestPrepareValidatesOnceAndPinsImagesAcrossTagChanges(t *testing.T) {
	manifest, config := sampleImageMetadata(t)
	var tags, immutable, configs atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasSuffix(r.URL.Path, "/manifests/latest"):
			tags.Add(1)
		case strings.HasSuffix(r.URL.Path, "/manifests/"+digest(manifest)):
			immutable.Add(1)
		case strings.Contains(r.URL.Path, "/blobs/"):
			configs.Add(1)
		}
		serveImageMetadata(w, r, manifest, config)
	}))
	defer server.Close()
	handler, manager := newOfflineFixture(t, server.URL)
	defer manager.Close()
	post := httptest.NewRecorder()
	handler.ServeHTTP(post, httptest.NewRequest(http.MethodPost, "/api/offline/prepare", strings.NewReader(`{"images":["first","second"],"validate":true}`)))
	var prepared prepareResponse
	if err := json.Unmarshal(post.Body.Bytes(), &prepared); err != nil || post.Code != 200 || !prepared.Validated || prepared.LayerBytes != 4 || strings.Join(prepared.Platforms, ",") != "linux/amd64,linux/amd64" {
		t.Fatalf("prepare=%s err=%v", post.Body.String(), err)
	}
	if len(handler.plans) != 1 || tags.Load() != 2 || configs.Load() != 2 {
		t.Fatalf("plans=%d tags=%d configs=%d", len(handler.plans), tags.Load(), configs.Load())
	}
	head := func() {
		t.Helper()
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodHead, prepared.URL, nil))
		if rec.Code != 200 || len(handler.plans) != 1 {
			t.Fatalf("HEAD=%d plans=%d", rec.Code, len(handler.plans))
		}
	}
	head()
	if configs.Load() != 2 || tags.Load() != 2 || immutable.Load() != 0 {
		t.Fatal("redundant metadata requests after validation")
	}
	ref, _ := handler.parseImageRef("first")
	handler.upstream.Manifests().Delete(manifestKey(ref, "latest"))
	head()
	if immutable.Load() != 1 || tags.Load() != 2 || configs.Load() != 2 {
		t.Fatal("download did not use the checked digest")
	}
}

func TestPrepareListsAllFailuresInOrderWithoutIssuingPlan(t *testing.T) {
	manifest, config := sampleImageMetadata(t)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.URL.Path, "/missing/") {
			http.NotFound(w, r)
			return
		}
		if strings.Contains(r.URL.Path, "/badlayer/") {
			body := bytes.Replace(manifest, []byte("application/vnd.oci.image.layer.v1.tar+gzip"), []byte("application/octet-stream"), 1)
			serveImageMetadata(w, r, body, config)
			return
		}
		serveImageMetadata(w, r, manifest, config)
	}))
	defer server.Close()
	handler, manager := newOfflineFixture(t, server.URL)
	defer manager.Close()
	post := httptest.NewRecorder()
	handler.ServeHTTP(post, httptest.NewRequest(http.MethodPost, "/api/offline/prepare", strings.NewReader(`{"images":["missing","good","badlayer","unknown.invalid/example"],"validate":true}`)))
	var reply struct {
		Issues []offlineError `json:"issues"`
	}
	if err := json.Unmarshal(post.Body.Bytes(), &reply); err != nil || post.Code != 404 || len(handler.plans) != 0 || len(reply.Issues) != 3 {
		t.Fatalf("status=%d plans=%d body=%s err=%v", post.Code, len(handler.plans), post.Body.String(), err)
	}
	for i, want := range []struct{ image, code string }{{"missing", "IMAGE_NOT_FOUND"}, {"badlayer", "UPSTREAM_ERROR"}, {"unknown.invalid/example", "REGISTRY_UNSUPPORTED"}} {
		if issue := reply.Issues[i]; issue.Image != want.image || issue.Code != want.code {
			t.Fatalf("issue[%d]=%#v", i, issue)
		}
	}
	architecture := httptest.NewRecorder()
	handler.ServeHTTP(architecture, httptest.NewRequest(http.MethodPost, "/api/offline/prepare", strings.NewReader(`{"images":["good"],"validate":true,"platform":"linux/arm64","strict_platform":true}`)))
	if err := json.Unmarshal(architecture.Body.Bytes(), &reply); err != nil || len(reply.Issues) != 1 || reply.Issues[0].Code != "PLATFORM_UNSUPPORTED" || strings.Join(reply.Issues[0].AvailablePlatforms, ",") != "linux/amd64" {
		t.Fatalf("platform error =%s", architecture.Body.String())
	}
}

func TestOfflineLargeConfigSpoolReleasedEvenOnFailedBatch(t *testing.T) {
	_, config := sampleImageMetadata(t)
	config = append(config, bytes.Repeat([]byte(" "), inlineConfigBytes)...)
	manifest, _ := json.Marshal(manifestDocument{
		SchemaVersion: 2, MediaType: "application/vnd.oci.image.manifest.v1+json",
		Config: descriptor{MediaType: "application/vnd.oci.image.config.v1+json", Digest: digest(config), Size: int64(len(config))},
		Layers: []descriptor{{MediaType: "application/vnd.oci.image.layer.v1.tar+gzip", Digest: digest([]byte("blob")), Size: 4}},
	})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { serveImageMetadata(w, r, manifest, config) }))
	defer server.Close()
	handler, manager := newOfflineFixture(t, server.URL)
	defer manager.Close()
	images, issues := handler.resolveBatch(t.Context(), requestPayload{Images: []string{"large", "invalid?"}}, true)
	defer closeConfigSpools(images)
	if len(issues) != 1 || len(images) != 2 || images[0].configSpool == nil || images[0].configBody != nil {
		t.Fatalf("retained bytes=%d issues=%v", len(images[0].configBody), issues)
	}
	path := images[0].configSpool.Name()
	var data bytes.Buffer
	ar := tar.NewWriter(&data)
	if err := images[0].writeConfig(ar); err != nil {
		t.Fatal(err)
	}
	if err := ar.Close(); err != nil {
		t.Fatal(err)
	}
	contents := readTar(t, data.Bytes())
	if !bytes.Equal(contents[digestHex(digest(config))+".json"], config) {
		t.Fatal("config was truncated")
	}
	closeConfigSpools(images)
	if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("temporary file remaining: %v", err)
	}
}

func TestPrepareRefusesMalformedRequestBeforeTokenAllocation(t *testing.T) {
	handler, manager := newOfflineFixture(t, "http://127.0.0.1")
	defer manager.Close()
	for _, body := range []string{`{"image":"ok"}{}`, `{"image":"ok"}` + strings.Repeat(" ", 64<<10), `{"image":"ok","manifest_digests":["bad"]}`} {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/offline/prepare", strings.NewReader(body)))
		if rec.Code != 400 || len(handler.plans) != 0 {
			t.Fatalf("invalid request status=%d plans=%d", rec.Code, len(handler.plans))
		}
	}
}
