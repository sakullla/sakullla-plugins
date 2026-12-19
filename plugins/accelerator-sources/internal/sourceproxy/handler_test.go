package sourceproxy

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/base64"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/sakullla/sakullla-plugins/plugins/accelerator-sources/internal/upstream"
)

type fixtureResolver struct{ address net.IP }

func (resolver fixtureResolver) Lookup(context.Context, string) (upstream.DNSResult, error) {
	return upstream.DNSResult{Addresses: []net.IPAddr{{IP: resolver.address}}, TTL: time.Minute}, nil
}

func fixtureHandler(t *testing.T, serve http.HandlerFunc) (*Handler, *upstream.Manager) {
	t.Helper()
	server := httptest.NewServer(serve)
	t.Cleanup(server.Close)
	endpoint, err := url.Parse(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	manager, err := upstream.New(upstream.Options{Resolver: fixtureResolver{address: net.ParseIP("127.0.0.1")}})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = manager.Close() })
	targets := map[string]*url.URL{}
	for _, host := range []string{"github.com", "api.github.com", "raw.githubusercontent.com", "gist.github.com", "gist.githubusercontent.com", "huggingface.co", "registry.npmjs.org"} {
		targets[host] = endpoint
	}
	handler, err := NewHandler(Options{Upstream: manager, Targets: targets, AllowHTTP: true, AllowPrivate: true})
	if err != nil {
		t.Fatal(err)
	}
	return handler, manager
}

func TestGitHubBlobToRawStreaming(t *testing.T) {
	payload := strings.Repeat("release-byte-", 4096)
	handler, manager := fixtureHandler(t, func(writer http.ResponseWriter, request *http.Request) {
		if request.URL.Path != "/owner/project/main/dist.bin" || request.Header.Get("Range") != "bytes=10-" {
			t.Errorf("unexpected upstream request: path=%q range=%q", request.URL.Path, request.Header.Get("Range"))
		}
		writer.Header().Set("Content-Length", "53248")
		_, _ = io.WriteString(writer, payload)
	})
	request := httptest.NewRequest(http.MethodGet, "/github.com/owner/project/blob/main/dist.bin", nil)
	request.Header.Set("Range", "bytes=10-")
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusOK || recorder.Body.String() != payload {
		t.Fatalf("unexpected proxy response: status=%d bytes=%d", recorder.Code, recorder.Body.Len())
	}
	if manager.Snapshot().UpstreamCalls != 1 || manager.Snapshot().TransferredBytes != uint64(len(payload)) {
		t.Fatalf("source request did not use shared metrics: %+v", manager.Snapshot())
	}
}

func TestGitHubOriginalURLPrefix(t *testing.T) {
	handler, _ := fixtureHandler(t, func(writer http.ResponseWriter, request *http.Request) {
		if request.URL.Path != "/owner/project/releases/download/v1/tool" {
			t.Errorf("unexpected original URL target %q", request.URL.Path)
		}
		_, _ = io.WriteString(writer, "release")
	})
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/https://github.com/owner/project/releases/download/v1/tool", nil))
	if recorder.Code != http.StatusOK || recorder.Body.String() != "release" {
		t.Fatalf("original URL prefix failed: %d %q", recorder.Code, recorder.Body.String())
	}
}

func TestGitHubHTTPSHTTP2ConcurrencyReuse(t *testing.T) {
	server := httptest.NewUnstartedServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if request.ProtoMajor != 2 {
			t.Errorf("source request did not negotiate HTTP/2: %s", request.Proto)
		}
		_, _ = io.WriteString(writer, "ok")
	}))
	server.EnableHTTP2 = true
	server.StartTLS()
	defer server.Close()
	endpoint, _ := url.Parse(server.URL)
	manager, err := upstream.New(upstream.Options{Client: server.Client(), Resolver: fixtureResolver{address: net.ParseIP("127.0.0.1")}, MaxConnsPerHost: 8})
	if err != nil {
		t.Fatal(err)
	}
	defer manager.Close()
	handler, err := NewHandler(Options{Upstream: manager, Targets: map[string]*url.URL{"github.com": endpoint}, AllowPrivate: true})
	if err != nil {
		t.Fatal(err)
	}
	var wait sync.WaitGroup
	errorsFound := make(chan string, 100)
	for range 100 {
		wait.Add(1)
		go func() {
			defer wait.Done()
			recorder := httptest.NewRecorder()
			handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/github.com/acme/project/releases/latest", nil))
			if recorder.Code != http.StatusOK || recorder.Body.String() != "ok" {
				errorsFound <- recorder.Body.String()
			}
		}()
	}
	wait.Wait()
	close(errorsFound)
	if len(errorsFound) != 0 {
		t.Fatalf("concurrent source requests failed: %q", <-errorsFound)
	}
	metrics := manager.Snapshot()
	if metrics.HTTP2Requests != 100 || metrics.NewConnections > 8 || metrics.TLSHandshakes > 8 {
		t.Fatalf("source path did not reuse bounded HTTP/2 pool: %+v", metrics)
	}
}

func TestHuggingFaceLargeFileStreaming(t *testing.T) {
	payload := strings.Repeat("hf-lfs", 16384)
	handler, _ := fixtureHandler(t, func(writer http.ResponseWriter, request *http.Request) {
		if request.URL.Path != "/org/model/resolve/main/model.bin" {
			t.Errorf("unexpected path %q", request.URL.Path)
		}
		_, _ = io.WriteString(writer, payload)
	})
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/huggingface.co/org/model/resolve/main/model.bin", nil))
	if recorder.Code != http.StatusOK || recorder.Body.String() != payload {
		t.Fatalf("unexpected Hugging Face response: status=%d bytes=%d", recorder.Code, recorder.Body.Len())
	}
}

func TestScriptHEADUsesTransformedRepresentationWithoutRangeMetadata(t *testing.T) {
	handler, _ := fixtureHandler(t, func(writer http.ResponseWriter, request *http.Request) {
		if request.Method != http.MethodHead || request.Header.Get("Range") != "" || request.Header.Get("If-Range") != "" {
			t.Errorf("HEAD script forwarded source range semantics: method=%s range=%q if-range=%q", request.Method, request.Header.Get("Range"), request.Header.Get("If-Range"))
		}
		writer.Header().Set("Accept-Ranges", "bytes")
		writer.Header().Set("Content-Range", "bytes 0-9/100")
		writer.Header().Set("Content-Length", "100")
		writer.Header().Set("ETag", `"source-etag"`)
		writer.WriteHeader(http.StatusOK)
	})
	request := httptest.NewRequest(http.MethodHead, "/raw.githubusercontent.com/acme/tool/main/install.sh", nil)
	request.Header.Set("Range", "bytes=10-")
	request.Header.Set("If-Range", `"source-etag"`)
	request.Header.Set("Forwarded", `proto=https;host=mirror.example.com`)
	request.Header.Set("X-Forwarded-Proto", "https")
	request.Header.Set("X-Forwarded-Host", "mirror.example.com")
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusOK || recorder.Body.Len() != 0 {
		t.Fatalf("HEAD script response failed: status=%d body=%q", recorder.Code, recorder.Body.String())
	}
	for _, header := range []string{"Accept-Ranges", "Content-Range", "Content-Length", "ETag"} {
		if value := recorder.Header().Get(header); value != "" {
			t.Fatalf("HEAD transformed response retained %s=%q", header, value)
		}
	}
}

func TestScriptRejectsPartialUpstreamAndClearsRangeHeaders(t *testing.T) {
	handler, _ := fixtureHandler(t, func(writer http.ResponseWriter, request *http.Request) {
		if request.Header.Get("Range") != "" || request.Header.Get("If-Range") != "" {
			t.Errorf("script forwarded range headers: %v", request.Header)
		}
		writer.Header().Set("Accept-Ranges", "bytes")
		writer.Header().Set("Content-Range", "bytes 0-9/100")
		writer.WriteHeader(http.StatusPartialContent)
		_, _ = io.WriteString(writer, "partial")
	})
	request := httptest.NewRequest(http.MethodGet, "/raw.githubusercontent.com/acme/tool/main/install.ps1", nil)
	request.Header.Set("Range", "bytes=0-9")
	request.Header.Set("If-Range", `"source"`)
	request.Header.Set("Forwarded", `proto=https;host=mirror.example.com`)
	request.Header.Set("X-Forwarded-Proto", "https")
	request.Header.Set("X-Forwarded-Host", "mirror.example.com")
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusBadGateway {
		t.Fatalf("partial script upstream was accepted: status=%d", recorder.Code)
	}
	if recorder.Header().Get("Accept-Ranges") != "" || recorder.Header().Get("Content-Range") != "" {
		t.Fatalf("partial script leaked range metadata: %v", recorder.Header())
	}
}

func TestScriptRejectsOversizedKnownContentLengthForGETAndHEAD(t *testing.T) {
	for _, method := range []string{http.MethodGet, http.MethodHead} {
		t.Run(method, func(t *testing.T) {
			handler, _ := fixtureHandler(t, func(writer http.ResponseWriter, _ *http.Request) {
				writer.Header().Set("Content-Length", strconv.Itoa(maxScriptBytes+1))
				writer.WriteHeader(http.StatusOK)
			})
			request := httptest.NewRequest(method, "/raw.githubusercontent.com/acme/tool/main/install.sh", nil)
			request.Header.Set("Forwarded", `proto=https;host=mirror.example.com`)
			request.Header.Set("X-Forwarded-Proto", "https")
			request.Header.Set("X-Forwarded-Host", "mirror.example.com")
			recorder := httptest.NewRecorder()
			handler.ServeHTTP(recorder, request)
			if recorder.Code != http.StatusBadGateway {
				t.Fatalf("oversized script was accepted: status=%d", recorder.Code)
			}
		})
	}
}

func TestScriptRejectsOversizedUnknownContentLength(t *testing.T) {
	handler, _ := fixtureHandler(t, func(writer http.ResponseWriter, _ *http.Request) {
		writer.(http.Flusher).Flush()
		_, _ = io.WriteString(writer, strings.Repeat("x", maxScriptBytes+1))
	})
	request := httptest.NewRequest(http.MethodGet, "/raw.githubusercontent.com/acme/tool/main/install.sh", nil)
	request.Header.Set("Forwarded", `proto=https;host=mirror.example.com`)
	request.Header.Set("X-Forwarded-Proto", "https")
	request.Header.Set("X-Forwarded-Host", "mirror.example.com")
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusBadGateway {
		t.Fatalf("unknown-length oversized script was accepted: status=%d", recorder.Code)
	}
}

func TestGitHubStreamingChunkedTruncationAbortsClientRead(t *testing.T) {
	upstreamServer := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		connection, buffered, err := writer.(http.Hijacker).Hijack()
		if err != nil {
			t.Errorf("hijack upstream: %v", err)
			return
		}
		defer connection.Close()
		_, _ = buffered.WriteString("HTTP/1.1 200 OK\r\nContent-Type: application/octet-stream\r\nTransfer-Encoding: chunked\r\n\r\n5\r\nhello\r\n5\r\nworld\r\n")
		_ = buffered.Flush()
	}))
	defer upstreamServer.Close()
	endpoint, _ := url.Parse(upstreamServer.URL)
	manager, err := upstream.New(upstream.Options{Resolver: fixtureResolver{address: net.ParseIP("127.0.0.1")}})
	if err != nil {
		t.Fatal(err)
	}
	defer manager.Close()
	handler, err := NewHandler(Options{Upstream: manager, Targets: map[string]*url.URL{"github.com": endpoint}, AllowHTTP: true, AllowPrivate: true})
	if err != nil {
		t.Fatal(err)
	}
	service := httptest.NewServer(handler)
	defer service.Close()
	response, err := http.Get(service.URL + "/github.com/acme/project/releases/download/v1/file.bin")
	if err != nil {
		t.Fatal(err)
	}
	body, readErr := io.ReadAll(response.Body)
	response.Body.Close()
	if readErr == nil || string(body) != "helloworld" {
		t.Fatalf("truncated chunked stream appeared complete: body=%q err=%v", body, readErr)
	}
}

func TestScriptRewriteRequiresTrustedAuthority(t *testing.T) {
	handler, _ := fixtureHandler(t, func(writer http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(writer, "curl https://github.com/acme/tool/releases/download/v1/tool\n")
	})
	missing := httptest.NewRecorder()
	handler.ServeHTTP(missing, httptest.NewRequest(http.MethodGet, "/raw.githubusercontent.com/acme/tool/main/install.sh", nil))
	if missing.Code != http.StatusBadRequest {
		t.Fatalf("missing authority was accepted: %d", missing.Code)
	}
	request := httptest.NewRequest(http.MethodGet, "/raw.githubusercontent.com/acme/tool/main/install.sh", nil)
	request.Header.Set("Forwarded", `for=203.0.113.8;proto=https;host=mirror.example.com`)
	request.Header.Set("X-Forwarded-Proto", "https")
	request.Header.Set("X-Forwarded-Host", "mirror.example.com")
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusOK || !strings.Contains(recorder.Body.String(), "https://mirror.example.com/github.com/acme/tool/") {
		t.Fatalf("script was not safely rewritten: status=%d body=%q", recorder.Code, recorder.Body.String())
	}
}

func TestScriptRequestsIdentityEncoding(t *testing.T) {
	handler, _ := fixtureHandler(t, func(writer http.ResponseWriter, request *http.Request) {
		if request.Header.Get("Accept-Encoding") != "identity" {
			t.Errorf("script accepted encoded upstream body: %q", request.Header.Get("Accept-Encoding"))
		}
		_, _ = io.WriteString(writer, "curl https://github.com/acme/tool/archive/main.tar.gz\n")
	})
	request := httptest.NewRequest(http.MethodGet, "/raw.githubusercontent.com/acme/tool/main/install.sh", nil)
	request.Header.Set("Accept-Encoding", "gzip")
	request.Header.Set("Forwarded", `proto=https;host=mirror.example.com`)
	request.Header.Set("X-Forwarded-Proto", "https")
	request.Header.Set("X-Forwarded-Host", "mirror.example.com")
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusOK {
		t.Fatalf("script failed: %d %s", recorder.Code, recorder.Body.String())
	}
}

func TestScriptRejectsActualCompressedEncoding(t *testing.T) {
	var compressed bytes.Buffer
	zipper := gzip.NewWriter(&compressed)
	_, _ = io.WriteString(zipper, "curl https://github.com/acme/tool/archive/main.tar.gz\n")
	_ = zipper.Close()
	brotli, err := base64.StdEncoding.DecodeString("GzYAAMTcRqka0q7bknPIFF70LKZBCkFV53rYOz1Uct8IeGN9+cIPtVHAtTrcRWBom0I94j9N")
	if err != nil {
		t.Fatal(err)
	}
	for _, fixture := range []struct {
		encoding string
		body     []byte
	}{{"gzip", compressed.Bytes()}, {"br", brotli}} {
		t.Run(fixture.encoding, func(t *testing.T) {
			handler, _ := fixtureHandler(t, func(writer http.ResponseWriter, _ *http.Request) {
				writer.Header().Set("Content-Encoding", fixture.encoding)
				_, _ = writer.Write(fixture.body)
			})
			request := httptest.NewRequest(http.MethodGet, "/raw.githubusercontent.com/acme/tool/main/install.sh", nil)
			request.Header.Set("Forwarded", `proto=https;host=mirror.example.com`)
			request.Header.Set("X-Forwarded-Proto", "https")
			request.Header.Set("X-Forwarded-Host", "mirror.example.com")
			recorder := httptest.NewRecorder()
			handler.ServeHTTP(recorder, request)
			if recorder.Code != http.StatusBadGateway || bytes.Contains(recorder.Body.Bytes(), fixture.body) {
				t.Fatalf("encoded script was treated as plaintext: status=%d body=%q", recorder.Code, recorder.Body.String())
			}
		})
	}
}

func TestGitHubPOSTRedirectReplaysBodyOnlyFor307And308(t *testing.T) {
	for _, status := range []int{http.StatusTemporaryRedirect, http.StatusPermanentRedirect} {
		t.Run(http.StatusText(status), func(t *testing.T) {
			payload := strings.Repeat("git-want-line\n", 128)
			var bodies []string
			handler, _ := fixtureHandler(t, func(writer http.ResponseWriter, request *http.Request) {
				body, _ := io.ReadAll(request.Body)
				bodies = append(bodies, string(body))
				if len(bodies) == 1 {
					writer.Header().Set("Location", "/replayed/git-upload-pack")
					writer.WriteHeader(status)
					return
				}
				_, _ = io.WriteString(writer, "result")
			})
			request := httptest.NewRequest(http.MethodPost, "/github.com/acme/project.git/git-upload-pack", strings.NewReader(payload))
			request.Header.Set("Content-Type", "application/x-git-upload-pack-request")
			recorder := httptest.NewRecorder()
			handler.ServeHTTP(recorder, request)
			if recorder.Code != http.StatusOK || recorder.Body.String() != "result" || len(bodies) != 2 || bodies[0] != payload || bodies[1] != payload {
				t.Fatalf("POST body was not replayed: status=%d bodies=%d", recorder.Code, len(bodies))
			}
		})
	}
}

func TestGitHubPOSTRedirectRejectsMethodChangingStatuses(t *testing.T) {
	for _, status := range []int{http.StatusMovedPermanently, http.StatusFound, http.StatusSeeOther} {
		t.Run(http.StatusText(status), func(t *testing.T) {
			var calls atomic.Int32
			handler, _ := fixtureHandler(t, func(writer http.ResponseWriter, _ *http.Request) {
				calls.Add(1)
				writer.Header().Set("Location", "/must-not-run/git-upload-pack")
				writer.WriteHeader(status)
				_, _ = io.WriteString(writer, "redirect")
			})
			recorder := httptest.NewRecorder()
			handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodPost, "/github.com/acme/project.git/git-upload-pack", strings.NewReader("want")))
			if recorder.Code != http.StatusBadGateway || calls.Load() != 1 {
				t.Fatalf("method-changing POST redirect was followed: status=%d calls=%d", recorder.Code, calls.Load())
			}
		})
	}
}

type cancelingBody struct {
	cancel context.CancelFunc
	done   bool
}

func (body *cancelingBody) Read(buffer []byte) (int, error) {
	if body.done {
		return 0, io.EOF
	}
	body.done = true
	copy(buffer, "partial-git-body")
	body.cancel()
	return len("partial-git-body"), nil
}

func (*cancelingBody) Close() error { return nil }

func TestGitHubPOSTCancellationCleansReplaySpool(t *testing.T) {
	temporary := t.TempDir()
	t.Setenv("TMP", temporary)
	t.Setenv("TEMP", temporary)
	handler, _ := fixtureHandler(t, func(http.ResponseWriter, *http.Request) { t.Fatal("canceled request reached upstream") })
	ctx, cancel := context.WithCancel(context.Background())
	request := httptest.NewRequest(http.MethodPost, "/github.com/acme/project.git/git-upload-pack", nil).WithContext(ctx)
	request.Body = &cancelingBody{cancel: cancel}
	request.ContentLength = -1
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	entries, err := os.ReadDir(temporary)
	if err != nil || len(entries) != 0 {
		t.Fatalf("canceled POST left replay spool: entries=%v err=%v", entries, err)
	}
}

func TestGitHubRedirectBodyIsDrainedForConnectionReuse(t *testing.T) {
	var newConnections atomic.Int32
	server := httptest.NewUnstartedServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if request.URL.Path == "/start" {
			writer.Header().Set("Location", "/final")
			writer.WriteHeader(http.StatusFound)
			_, _ = io.WriteString(writer, strings.Repeat("redirect", 1024))
			return
		}
		_, _ = io.WriteString(writer, "ok")
	}))
	server.Config.ConnState = func(_ net.Conn, state http.ConnState) {
		if state == http.StateNew {
			newConnections.Add(1)
		}
	}
	server.Start()
	defer server.Close()
	endpoint, _ := url.Parse(server.URL)
	manager, err := upstream.New(upstream.Options{Resolver: fixtureResolver{address: net.ParseIP("127.0.0.1")}})
	if err != nil {
		t.Fatal(err)
	}
	defer manager.Close()
	handler, err := NewHandler(Options{Upstream: manager, Targets: map[string]*url.URL{"github.com": endpoint}, AllowHTTP: true, AllowPrivate: true})
	if err != nil {
		t.Fatal(err)
	}
	for range 2 {
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/github.com/start", nil))
		if recorder.Code != http.StatusOK || recorder.Body.String() != "ok" {
			t.Fatalf("redirect failed: %d %q", recorder.Code, recorder.Body.String())
		}
	}
	if newConnections.Load() != 1 {
		t.Fatalf("redirect body prevented connection reuse: connections=%d", newConnections.Load())
	}
}

func TestGitHubRejectsUnsupportedAndPrivateTargets(t *testing.T) {
	manager, err := upstream.New(upstream.Options{Resolver: fixtureResolver{address: net.ParseIP("127.0.0.1")}})
	if err != nil {
		t.Fatal(err)
	}
	defer manager.Close()
	handler, err := NewHandler(Options{Upstream: manager})
	if err != nil {
		t.Fatal(err)
	}
	for _, target := range []string{"/example.com/file", "/proxy/127.0.0.1/file"} {
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, target, nil))
		if recorder.Code != http.StatusBadRequest {
			t.Fatalf("unsupported target %q returned %d", target, recorder.Code)
		}
	}
}

func TestNpmShortNameAndHostTargetResolution(t *testing.T) {
	var upstreamPaths []string
	handler, _ := fixtureHandler(t, func(writer http.ResponseWriter, request *http.Request) {
		upstreamPaths = append(upstreamPaths, request.Method+" "+request.URL.Path)
		writer.Header().Set("Content-Type", "application/json")
		writer.Header().Set("ETag", `"express-metadata"`)
		writer.WriteHeader(http.StatusOK)
		_, _ = io.WriteString(writer, `{"name":"express"}`)
	})
	for _, method := range []string{http.MethodGet, http.MethodHead} {
		for _, target := range []string{"/npm/express", "/registry.npmjs.org/express"} {
			recorder := httptest.NewRecorder()
			handler.ServeHTTP(recorder, httptest.NewRequest(method, target, nil))
			if recorder.Code != http.StatusOK {
				t.Fatalf("%s %s failed: status=%d body=%q", method, target, recorder.Code, recorder.Body.String())
			}
			if recorder.Header().Get("Content-Type") != "application/json" || recorder.Header().Get("ETag") != `"express-metadata"` {
				t.Fatalf("%s %s metadata headers were not passed through: %v", method, target, recorder.Header())
			}
			if method == http.MethodGet && recorder.Body.String() != `{"name":"express"}` {
				t.Fatalf("%s %s body mismatch: %q", method, target, recorder.Body.String())
			}
			if method == http.MethodHead && recorder.Body.Len() != 0 {
				t.Fatalf("HEAD %s returned a body: %q", target, recorder.Body.String())
			}
		}
	}
	if len(upstreamPaths) != 4 {
		t.Fatalf("unexpected upstream call count: %v", upstreamPaths)
	}
	for _, call := range upstreamPaths {
		if !strings.HasSuffix(call, " /express") {
			t.Fatalf("npm target did not resolve to the registry path: %v", upstreamPaths)
		}
	}
}

func TestNpmTarballStreamingPassthrough(t *testing.T) {
	payload := strings.Repeat("tarball-bytes-", 8192)
	handler, _ := fixtureHandler(t, func(writer http.ResponseWriter, request *http.Request) {
		if request.URL.Path != "/express/-/express-4.21.2.tgz" {
			t.Errorf("unexpected tarball path %q", request.URL.Path)
		}
		writer.Header().Set("Content-Type", "application/octet-stream")
		_, _ = io.WriteString(writer, payload)
	})
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/npm/express/-/express-4.21.2.tgz", nil))
	if recorder.Code != http.StatusOK || recorder.Body.String() != payload {
		t.Fatalf("npm tarball was not streamed: status=%d bytes=%d", recorder.Code, recorder.Body.Len())
	}
	if recorder.Header().Get("Content-Type") != "application/octet-stream" {
		t.Fatalf("tarball content type was not passed through: %q", recorder.Header().Get("Content-Type"))
	}
}

func TestNpmWriteMethodsRejected(t *testing.T) {
	handler, _ := fixtureHandler(t, func(http.ResponseWriter, *http.Request) {
		t.Error("npm write method reached upstream")
	})
	for _, method := range []string{http.MethodPut, http.MethodPost, http.MethodDelete} {
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, httptest.NewRequest(method, "/npm/express", strings.NewReader("publish")))
		if recorder.Code != http.StatusMethodNotAllowed {
			t.Fatalf("%s was not rejected: status=%d", method, recorder.Code)
		}
		if allow := recorder.Header().Get("Allow"); allow != "GET, HEAD" {
			t.Fatalf("%s response missing Allow header: %q", method, allow)
		}
	}
}

func TestNpmConditionalHeaderForwarding(t *testing.T) {
	handler, _ := fixtureHandler(t, func(writer http.ResponseWriter, request *http.Request) {
		if authorization := request.Header.Get("Authorization"); authorization != "" {
			t.Errorf("Authorization was forwarded to npm upstream: %q", authorization)
		}
		if accept := request.Header.Get("Accept"); accept != "application/vnd.npm.install-v1+json" {
			t.Errorf("Accept was not forwarded: %q", accept)
		}
		if match := request.Header.Get("If-None-Match"); match != `"express-metadata"` {
			t.Errorf("If-None-Match was not forwarded: %q", match)
		}
		writer.Header().Set("ETag", `"express-metadata"`)
		_, _ = io.WriteString(writer, `{"name":"express"}`)
	})
	request := httptest.NewRequest(http.MethodGet, "/npm/express", nil)
	request.Header.Set("Authorization", "Bearer npm-token")
	request.Header.Set("Accept", "application/vnd.npm.install-v1+json")
	request.Header.Set("If-None-Match", `"express-metadata"`)
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusOK {
		t.Fatalf("conditional npm request failed: status=%d body=%q", recorder.Code, recorder.Body.String())
	}
}

func TestNpmUpstreamNotModifiedPassthrough(t *testing.T) {
	handler, _ := fixtureHandler(t, func(writer http.ResponseWriter, request *http.Request) {
		if request.Header.Get("If-None-Match") != `"express-metadata"` {
			t.Errorf("conditional request was not forwarded: %q", request.Header.Get("If-None-Match"))
		}
		writer.Header().Set("ETag", `"express-metadata"`)
		writer.WriteHeader(http.StatusNotModified)
	})
	request := httptest.NewRequest(http.MethodGet, "/npm/express", nil)
	request.Header.Set("If-None-Match", `"express-metadata"`)
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusNotModified {
		t.Fatalf("upstream 304 was not passed through: status=%d body=%q", recorder.Code, recorder.Body.String())
	}
	if recorder.Body.Len() != 0 {
		t.Fatalf("304 response carried a body: %q", recorder.Body.String())
	}
}

func TestNpmSameHostRedirectFollowedCrossHostRejected(t *testing.T) {
	var calls atomic.Int32
	handler, _ := fixtureHandler(t, func(writer http.ResponseWriter, _ *http.Request) {
		if calls.Add(1) == 1 {
			writer.Header().Set("Location", "/express/-/express-4.21.2.tgz")
			writer.WriteHeader(http.StatusFound)
			return
		}
		_, _ = io.WriteString(writer, "tarball")
	})
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/npm/express", nil))
	if recorder.Code != http.StatusOK || recorder.Body.String() != "tarball" {
		t.Fatalf("same-host npm redirect was not followed: status=%d body=%q", recorder.Code, recorder.Body.String())
	}
	crossHandler, _ := fixtureHandler(t, func(writer http.ResponseWriter, _ *http.Request) {
		writer.Header().Set("Location", "https://cdn.example.com/express-4.21.2.tgz")
		writer.WriteHeader(http.StatusFound)
	})
	crossRecorder := httptest.NewRecorder()
	crossHandler.ServeHTTP(crossRecorder, httptest.NewRequest(http.MethodGet, "/npm/express", nil))
	if crossRecorder.Code != http.StatusBadGateway {
		t.Fatalf("cross-host npm redirect was not rejected: status=%d body=%q", crossRecorder.Code, crossRecorder.Body.String())
	}
}

func TestNpmScriptSuffixPathIsNotRewritten(t *testing.T) {
	payload := "curl https://github.com/acme/tool/releases/download/v1/tool\n"
	handler, _ := fixtureHandler(t, func(writer http.ResponseWriter, request *http.Request) {
		if request.URL.Path != "/weird-package.sh" {
			t.Errorf("unexpected npm script-suffix path %q", request.URL.Path)
		}
		writer.Header().Set("Content-Type", "application/json")
		writer.Header().Set("ETag", `"weird-package"`)
		_, _ = io.WriteString(writer, payload)
	})
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/npm/weird-package.sh", nil))
	if recorder.Code != http.StatusOK {
		t.Fatalf("npm .sh path required script authority or failed: status=%d body=%q", recorder.Code, recorder.Body.String())
	}
	if recorder.Body.String() != payload {
		t.Fatalf("npm .sh body was rewritten: %q", recorder.Body.String())
	}
	if etag := recorder.Header().Get("ETag"); etag != `"weird-package"` {
		t.Fatalf("npm .sh response was treated as a transformed script: ETag=%q", etag)
	}
}

func TestHuggingFaceEndpointGitUploadPackAndLFSBatch(t *testing.T) {
	var seen []string
	handler, _ := fixtureHandler(t, func(writer http.ResponseWriter, request *http.Request) {
		body, _ := io.ReadAll(request.Body)
		seen = append(seen, request.Method+" "+request.URL.Path+" "+string(body))
		writer.Header().Set("Content-Type", "application/vnd.git-lfs+json")
		_, _ = io.WriteString(writer, `{"transfer":"basic","objects":[]}`)
	})

	for _, tc := range []struct {
		method string
		path   string
		body   string
	}{
		{http.MethodGet, "/huggingface.co/api/models/org/model", ""},
		{http.MethodPost, "/huggingface.co/org/model.git/git-upload-pack", "want-pack"},
		{http.MethodPost, "/huggingface.co/org/model.git/info/lfs/objects/batch", `{"operation":"download"}`},
		{http.MethodPost, "/github.com/acme/repo.git/info/lfs/objects/batch", `{"operation":"download"}`},
	} {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body)))
		if rec.Code != http.StatusOK {
			t.Fatalf("%s %s failed: status=%d body=%q", tc.method, tc.path, rec.Code, rec.Body.String())
		}
	}
	if len(seen) != 4 {
		t.Fatalf("expected 4 upstream requests, got %v", seen)
	}
}

func TestSingleSlashHTTPSPrefixAndScopedNpmPercent2F(t *testing.T) {
	var gotRawPaths []string
	handler, _ := fixtureHandler(t, func(writer http.ResponseWriter, request *http.Request) {
		gotRawPaths = append(gotRawPaths, request.URL.EscapedPath())
		writer.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(writer, `{"name":"@scope/pkg","versions":{"1.0.0":{"dist":{"tarball":"https://registry.npmjs.org/@scope/pkg/-/pkg-1.0.0.tgz"}}}}`)
	})

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/https:/github.com/acme/tool/releases/download/v1/app.tgz", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("single-slash /https:/ failed: status=%d body=%q", rec.Code, rec.Body.String())
	}

	npmReq := httptest.NewRequest(http.MethodGet, "/npm/@scope%2fpkg", nil)
	npmReq.Header.Set("X-Forwarded-Proto", "https")
	npmReq.Header.Set("X-Forwarded-Host", "mirror.example.com:8443")
	npmRec := httptest.NewRecorder()
	handler.ServeHTTP(npmRec, npmReq)
	if npmRec.Code != http.StatusOK {
		t.Fatalf("scoped npm %%2f failed: status=%d body=%q", npmRec.Code, npmRec.Body.String())
	}
	if !strings.Contains(npmRec.Body.String(), `"https://mirror.example.com:8443/npm/@scope/pkg/-/pkg-1.0.0.tgz"`) {
		t.Fatalf("npm dist.tarball was not rewritten: %q", npmRec.Body.String())
	}
	if len(gotRawPaths) != 2 || gotRawPaths[1] != "/@scope%2fpkg" {
		t.Fatalf("scoped npm %%2f was decoded instead of preserved: %v", gotRawPaths)
	}
}

func TestExternalAuthorityRelaxedHeadersAndScriptRewrites(t *testing.T) {
	handler, _ := fixtureHandler(t, func(writer http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(writer, "curl https://hf.co/a/b https://www.github.com/a/b https://registry.npmjs.org/x https://pypi.org/simple/p/\n")
	})

	for _, tc := range []struct {
		name     string
		proto    string
		host     string
		wantPref string
	}{
		{"xf_only_custom_port", "https", "mirror.example.com:8443", "https://mirror.example.com:8443/"},
		{"xf_only_ip_port", "http", "192.168.10.5:8080", "http://192.168.10.5:8080/"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/raw.githubusercontent.com/acme/tool/main/install.sh", nil)
			req.Header.Set("X-Forwarded-Proto", tc.proto)
			req.Header.Set("X-Forwarded-Host", tc.host)
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)
			if rec.Code != http.StatusOK {
				t.Fatalf("status=%d body=%q", rec.Code, rec.Body.String())
			}
			body := rec.Body.String()
			for _, sub := range []string{tc.wantPref + "hf.co/a/b", tc.wantPref + "www.github.com/a/b", tc.wantPref + "registry.npmjs.org/x", tc.wantPref + "pypi.org/simple/p/"} {
				if !strings.Contains(body, sub) {
					t.Fatalf("missing rewritten URL %q in %q", sub, body)
				}
			}
		})
	}
}

func TestPyPIGoProxyAndCargoEcosystemsAndRewrites(t *testing.T) {
	var upstreamCalls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		upstreamCalls.Add(1)
		switch request.URL.Path {
		case "/simple/requests/":
			writer.Header().Set("Content-Type", "text/html")
			_, _ = io.WriteString(writer, `<a href="https://files.pythonhosted.org/packages/requests-2.32.3.whl">requests</a>`)
		case "/config.json":
			writer.Header().Set("Content-Type", "application/json")
			_, _ = io.WriteString(writer, `{"dl":"https://static.crates.io/crates","api":"https://crates.io"}`)
		default:
			_, _ = io.WriteString(writer, "ok:"+request.URL.Path)
		}
	}))
	defer server.Close()
	endpoint, _ := url.Parse(server.URL)
	manager, err := upstream.New(upstream.Options{Resolver: fixtureResolver{address: net.ParseIP("127.0.0.1")}})
	if err != nil {
		t.Fatal(err)
	}
	defer manager.Close()
	targets := map[string]*url.URL{
		"pypi.org":               endpoint,
		"files.pythonhosted.org": endpoint,
		"proxy.golang.org":       endpoint,
		"sum.golang.org":         endpoint,
		"index.crates.io":        endpoint,
		"static.crates.io":       endpoint,
	}
	handler, err := NewHandler(Options{Upstream: manager, Targets: targets, AllowHTTP: true, AllowPrivate: true})
	if err != nil {
		t.Fatal(err)
	}

	pypiReq := httptest.NewRequest(http.MethodGet, "/pypi/simple/requests/", nil)
	pypiReq.Header.Set("X-Forwarded-Proto", "https")
	pypiReq.Header.Set("X-Forwarded-Host", "mirror.example.com")
	pypiRec := httptest.NewRecorder()
	handler.ServeHTTP(pypiRec, pypiReq)
	if pypiRec.Code != http.StatusOK || !strings.Contains(pypiRec.Body.String(), "https://mirror.example.com/files.pythonhosted.org/packages/requests-2.32.3.whl") {
		t.Fatalf("PyPI simple rewrite failed: status=%d body=%q", pypiRec.Code, pypiRec.Body.String())
	}
	// Second PyPI simple request should hit metadata cache.
	pypiRec2 := httptest.NewRecorder()
	handler.ServeHTTP(pypiRec2, pypiReq.Clone(t.Context()))
	if pypiRec2.Code != http.StatusOK || upstreamCalls.Load() != 1 {
		t.Fatalf("PyPI simple index was not cached: calls=%d", upstreamCalls.Load())
	}

	cargoReq := httptest.NewRequest(http.MethodGet, "/cargo/config.json", nil)
	cargoReq.Header.Set("X-Forwarded-Proto", "https")
	cargoReq.Header.Set("X-Forwarded-Host", "mirror.example.com")
	cargoRec := httptest.NewRecorder()
	handler.ServeHTTP(cargoRec, cargoReq)
	if cargoRec.Code != http.StatusOK || !strings.Contains(cargoRec.Body.String(), `"dl":"https://mirror.example.com/static.crates.io/crates"`) {
		t.Fatalf("Cargo config.json rewrite failed: status=%d body=%q", cargoRec.Code, cargoRec.Body.String())
	}

	for _, path := range []string{"/goproxy/github.com/pkg/errors/@v/list", "/sum.golang.org/lookup/github.com/pkg/errors@v0.9.1", "/files.pythonhosted.org/packages/a.whl", "/static.crates.io/crates/serde/serde-1.0.0.crate"} {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if rec.Code != http.StatusOK || !strings.HasPrefix(rec.Body.String(), "ok:") {
			t.Fatalf("ecosystem path %s failed: status=%d body=%q", path, rec.Code, rec.Body.String())
		}
	}
}

func TestSourceProxyAuthPassthroughBypassCacheAndCrossAuthorityStrip(t *testing.T) {
	var redirectTargetAuth string
	secondServer := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		redirectTargetAuth = request.Header.Get("Authorization")
		_, _ = io.WriteString(writer, "redirected-object")
	}))
	defer secondServer.Close()

	var upstreamAuths []string
	firstServer := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		auth := request.Header.Get("Authorization")
		upstreamAuths = append(upstreamAuths, auth)
		if request.URL.Path == "/redirect" {
			writer.Header().Set("Location", secondServer.URL+"/object")
			writer.WriteHeader(http.StatusFound)
			return
		}
		writer.Header().Set("Content-Type", "application/json")
		if auth != "" {
			_, _ = io.WriteString(writer, `{"secret":true}`)
			return
		}
		_, _ = io.WriteString(writer, `{"public":true}`)
	}))
	defer firstServer.Close()

	firstURL, _ := url.Parse(firstServer.URL)
	secondURL, _ := url.Parse(secondServer.URL)
	manager, err := upstream.New(upstream.Options{Resolver: fixtureResolver{address: net.ParseIP("127.0.0.1")}})
	if err != nil {
		t.Fatal(err)
	}
	defer manager.Close()
	targets := map[string]*url.URL{
		"registry.npmjs.org":            firstURL,
		"github.com":                    firstURL,
		"objects.githubusercontent.com": secondURL,
	}

	// Default: allow_auth_passthrough is false -> Authorization stripped.
	disabledHandler, err := NewHandler(Options{Upstream: manager, Targets: targets, AllowHTTP: true, AllowPrivate: true})
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodGet, "/npm/private-pkg", nil)
	req.Header.Set("Authorization", "Bearer secret-token")
	rec := httptest.NewRecorder()
	disabledHandler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || rec.Body.String() != `{"public":true}` {
		t.Fatalf("disabled auth passthrough leaked auth: status=%d body=%q", rec.Code, rec.Body.String())
	}

	// Enabled: forwards auth, bypasses cache (0 cache hits), and strips on cross-authority redirect.
	enabledHandler, err := NewHandler(Options{Upstream: manager, Targets: targets, AllowHTTP: true, AllowPrivate: true, AllowAuthPassthrough: true})
	if err != nil {
		t.Fatal(err)
	}
	beforeHits := manager.Snapshot().CacheHits
	for range 2 {
		authReq := httptest.NewRequest(http.MethodGet, "/npm/private-pkg", nil)
		authReq.Header.Set("Authorization", "Bearer secret-token")
		authRec := httptest.NewRecorder()
		enabledHandler.ServeHTTP(authRec, authReq)
		if authRec.Code != http.StatusOK || authRec.Body.String() != `{"secret":true}` {
			t.Fatalf("enabled auth passthrough failed: status=%d body=%q", authRec.Code, authRec.Body.String())
		}
	}
	if manager.Snapshot().CacheHits != beforeHits {
		t.Fatalf("authenticated requests hit shared cache: before=%d after=%d", beforeHits, manager.Snapshot().CacheHits)
	}
	// Anonymous caller must still see public response (no cross-caller cache pollution).
	anonRec := httptest.NewRecorder()
	enabledHandler.ServeHTTP(anonRec, httptest.NewRequest(http.MethodGet, "/npm/private-pkg", nil))
	if anonRec.Code != http.StatusOK || anonRec.Body.String() != `{"public":true}` {
		t.Fatalf("anonymous caller received private response: status=%d body=%q", anonRec.Code, anonRec.Body.String())
	}

	// Cross-authority redirect must strip Authorization.
	redirReq := httptest.NewRequest(http.MethodGet, "/github.com/redirect", nil)
	redirReq.Header.Set("Authorization", "Bearer ghp_secret")
	redirRec := httptest.NewRecorder()
	enabledHandler.ServeHTTP(redirRec, redirReq)
	if redirRec.Code != http.StatusOK || redirRec.Body.String() != "redirected-object" {
		t.Fatalf("redirect failed: status=%d body=%q", redirRec.Code, redirRec.Body.String())
	}
	if redirectTargetAuth != "" {
		t.Fatalf("Authorization leaked across authority redirect: %q", redirectTargetAuth)
	}
}
