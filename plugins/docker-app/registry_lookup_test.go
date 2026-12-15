package dockerapp

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func daemonMirrorController(t *testing.T, mirror, current string) *Controller {
	t.Helper()
	controller := newCallController(t, t.TempDir(), nil, nil)
	controller.commandRunner = CommandRunnerFunc(func(_ context.Context, _, name string, args ...string) ([]byte, error) {
		if name == "docker" && len(args) == 3 && args[0] == "info" && args[2] == registryMirrorInfoFormat {
			return json.Marshal([]string{mirror})
		}
		if name == "docker" && len(args) == 5 && args[0] == "image" && args[1] == "inspect" && args[3] == localImageDigestFormat {
			return []byte("amd64\n" + current), nil
		}
		t.Errorf("unexpected command during mirror metadata lookup: %s %q", name, args)
		return nil, errors.New("unexpected Docker command")
	})
	return controller
}

func TestImageTagsUseDaemonMirrorCatalogAndKeepPaginationOnMirror(t *testing.T) {
	var pages []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/v2/example/gateway/tags/list" {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		if r.URL.Path != "/api/tags" || r.URL.Query().Get("image") != "example/gateway" {
			t.Errorf("unexpected mirror request %s", r.URL)
			http.NotFound(w, r)
			return
		}
		pages = append(pages, r.URL.Query().Get("page"))
		if r.URL.Query().Get("page") == "1" {
			_, _ = w.Write([]byte(`{"results":[{"name":"v1.2.3"}],"next":"https://hub.docker.com/v2/namespaces/example/repositories/gateway/tags?page=2&page_size=100"}`))
		} else {
			_, _ = w.Write([]byte(`{"results":[{"name":"v1.2.4"},{"name":"v1.2.3"}],"next":null}`))
		}
	}))
	defer server.Close()
	controller := daemonMirrorController(t, server.URL, "")
	controller.registryMirror = "https://unused-install-hint.invalid"
	tags, err := controller.dockerImageTags(context.Background(), "example/gateway:v1.2.3")
	if err != nil || strings.Join(tags, ",") != "v1.2.3,v1.2.4" || strings.Join(pages, ",") != "1,2" {
		t.Fatalf("mirror tags=%v pages=%v error=%v", tags, pages, err)
	}
	app := App{ID: "sample", Generation: "generation-1", Compose: "services:\n  gateway:\n    image: example/gateway:v1.2.3\n"}
	if err := app.bindCompose(); err != nil {
		t.Fatal(err)
	}
	view := projectAppView(app, true, Deployment{}, "", map[string]serviceTagListing{"gateway": {Tags: tags, Known: true}}, nil)
	if view.Notice != OpsStatusUpdateAvailable || !view.ServiceImages[0].Update {
		t.Fatalf("mirror candidate did not produce an update notice: %#v", view.ServiceImages)
	}
}

func TestConfiguredMirrorFailureFallsBackToDirectRegistry(t *testing.T) {
	mirrorServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusBadGateway)
	}))
	defer mirrorServer.Close()

	hubServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v2/repositories/example/worker/tags" {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write([]byte(`{"results":[{"name":"latest"},{"name":"v1.2.3"}],"next":null}`))
	}))
	defer hubServer.Close()

	previous := dockerHubTagListURL
	dockerHubTagListURL = func(repository string) string {
		return hubServer.URL + "/v2/repositories/" + repository + "/tags"
	}
	defer func() { dockerHubTagListURL = previous }()

	current := "example/worker@sha256:" + strings.Repeat("a", 64)
	latestDigest := "sha256:" + strings.Repeat("b", 64)
	controller := newCallController(t, t.TempDir(), nil, nil)
	controller.commandRunner = CommandRunnerFunc(func(_ context.Context, _, name string, args ...string) ([]byte, error) {
		if name == "docker" && len(args) == 3 && args[0] == "info" && args[2] == registryMirrorInfoFormat {
			return json.Marshal([]string{mirrorServer.URL})
		}
		if name == "docker" && len(args) == 5 && args[0] == "image" && args[1] == "inspect" && args[3] == localImageDigestFormat {
			return []byte("amd64\n" + current), nil
		}
		if name == "docker" && len(args) == 6 && args[0] == "buildx" && args[1] == "imagetools" {
			return []byte(latestDigest), nil
		}
		return nil, errors.New("not needed")
	})

	tags, err := controller.dockerImageTags(context.Background(), "example/worker:latest")
	if err != nil || strings.Join(tags, ",") != "latest,v1.2.3" {
		t.Fatalf("expected fallback to Docker Hub when mirror returns 502, got tags=%v err=%v", tags, err)
	}
	raw, err := controller.callImageObserve(context.Background(), imageCallRequest{Image: "example/worker:latest"})
	if err != nil {
		t.Fatalf("expected fallback to direct digest lookup when mirror returns 502: %v", err)
	}
	var observed struct {
		Current string `json:"current_digest"`
		Latest  string `json:"latest_digest"`
	}
	if err := json.Unmarshal(raw, &observed); err != nil {
		t.Fatal(err)
	}
	if observed.Latest != "example/worker@"+latestDigest {
		t.Fatalf("unexpected fallback digest: %#v", observed)
	}

	// Also verify docker info failure gracefully falls back to direct Docker Hub.
	controllerNoInfo := newCallController(t, t.TempDir(), nil, nil)
	controllerNoInfo.commandRunner = CommandRunnerFunc(func(_ context.Context, _, _ string, _ ...string) ([]byte, error) {
		return nil, errors.New("docker info timed out")
	})
	tags, err = controllerNoInfo.dockerImageTags(context.Background(), "example/worker:latest")
	if err != nil || strings.Join(tags, ",") != "latest,v1.2.3" {
		t.Fatalf("expected fallback to Docker Hub when docker info fails, got tags=%v err=%v", tags, err)
	}
}

func TestDockerRegistryMirrorsCachedWithTTLAndSingleflight(t *testing.T) {
	now := time.Date(2026, 12, 15, 10, 0, 0, 0, time.UTC)
	var infoCalls atomic.Int32
	started := make(chan struct{})
	release := make(chan struct{})
	controller := newCallController(t, t.TempDir(), nil, nil)
	controller.commandRunner = CommandRunnerFunc(func(_ context.Context, _, name string, args ...string) ([]byte, error) {
		if name == "docker" && len(args) == 3 && args[0] == "info" {
			if infoCalls.Add(1) == 1 {
				close(started)
				<-release
			}
			return []byte(`["https://mirror.example.test"]`), nil
		}
		return nil, errors.New("unexpected command")
	})
	controller.runtimeNow = func() time.Time { return now }

	// Concurrent callers share a single docker info execution via singleflight.
	var wg sync.WaitGroup
	for range 4 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			mirrors, err := controller.dockerRegistryMirrors(context.Background())
			if err != nil || len(mirrors) != 1 || mirrors[0].String() != "https://mirror.example.test" {
				t.Errorf("mirrors=%v err=%v", mirrors, err)
			}
		}()
	}
	<-started
	time.Sleep(20 * time.Millisecond)
	close(release)
	wg.Wait()
	if infoCalls.Load() != 1 {
		t.Fatalf("expected 1 singleflight docker info call, got %d", infoCalls.Load())
	}

	// Repeated call within 10m TTL hits cache.
	now = now.Add(5 * time.Minute)
	if mirrors, err := controller.dockerRegistryMirrors(context.Background()); err != nil || len(mirrors) != 1 {
		t.Fatalf("cached mirrors=%v err=%v", mirrors, err)
	}
	if infoCalls.Load() != 1 {
		t.Fatalf("expected cache hit within 10m TTL, got %d calls", infoCalls.Load())
	}

	// Advancing past 10m TTL re-probes docker info.
	now = now.Add(registryMirrorCacheTTL)
	if mirrors, err := controller.dockerRegistryMirrors(context.Background()); err != nil || len(mirrors) != 1 {
		t.Fatalf("refreshed mirrors=%v err=%v", mirrors, err)
	}
	if infoCalls.Load() != 2 {
		t.Fatalf("expected re-probe after 10m TTL, got %d calls", infoCalls.Load())
	}
}

func TestGenericOCIBearerChallengeNegotiation(t *testing.T) {
	var tokenRequests atomic.Int32
	var server *httptest.Server
	server = httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v2/token":
			tokenRequests.Add(1)
			if r.URL.Query().Get("service") != "container_registry" || r.URL.Query().Get("scope") != "repository:gitea/gitea:pull" {
				t.Errorf("unexpected token query: %s", r.URL.RawQuery)
			}
			_, _ = w.Write([]byte(`{"access_token":"gitea-anon-jwt"}`))
		case "/v2/gitea/gitea/tags/list":
			if r.Header.Get("Authorization") != "Bearer gitea-anon-jwt" {
				w.Header().Set("WWW-Authenticate", `Bearer realm="`+server.URL+`/v2/token",service="container_registry",scope="repository:gitea/gitea:pull"`)
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			_, _ = w.Write([]byte(`{"name":"gitea/gitea","tags":["1.22.0","1.23.1","1.23.2"]}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	previousURL, previousClient := registryTagListURL, imageTagHTTPClient
	registryTagListURL = func(_, repository string) string {
		return server.URL + "/v2/" + repository + "/tags/list"
	}
	imageTagHTTPClient = server.Client()
	t.Cleanup(func() { registryTagListURL, imageTagHTTPClient = previousURL, previousClient })

	controller := newCallController(t, t.TempDir(), nil, nil)
	tags, err := controller.dockerImageTags(context.Background(), "docker.gitea.com/gitea/gitea:1.23.1")
	if err != nil {
		t.Fatalf("generic OCI Bearer tag lookup failed: %v", err)
	}
	if strings.Join(tags, ",") != "1.22.0,1.23.1,1.23.2" || tokenRequests.Load() != 1 {
		t.Fatalf("tags=%v tokenRequests=%d", tags, tokenRequests.Load())
	}

	// Verify HTTPS->HTTP scheme downgrade and SSRF private realm are rejected.
	httpsEndpoint, _ := url.Parse("https://docker.gitea.com/v2/gitea/gitea/tags/list")
	if _, err := resolveBearerTokenURL(httpsEndpoint, bearerChallenge{Realm: "http://docker.gitea.com/v2/token"}, "gitea/gitea"); err == nil {
		t.Fatal("expected HTTPS->HTTP realm downgrade to be rejected")
	}
	if _, err := resolveBearerTokenURL(httpsEndpoint, bearerChallenge{Realm: "https://169.254.169.254/latest/meta-data"}, "gitea/gitea"); err == nil {
		t.Fatal("expected link-local SSRF realm to be rejected")
	}
}

func TestImageObserveUsesMirrorManifestWithoutRewritingImageIdentity(t *testing.T) {
	body := []byte(`{"schemaVersion":2,"manifests":[{"digest":"sha256:` + strings.Repeat("b", 64) + `","platform":{"architecture":"amd64","os":"linux"}}]}`)
	digest := fmt.Sprintf("sha256:%x", sha256.Sum256(body))
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v2/example/worker/manifests/latest" || !strings.Contains(r.Header.Get("Accept"), "image.index") {
			t.Errorf("unexpected manifest request %s", r.URL)
		}
		w.Header().Set("Docker-Content-Digest", digest)
		_, _ = w.Write(body)
	}))
	defer server.Close()
	current := "example/worker@sha256:" + strings.Repeat("a", 64)
	controller := daemonMirrorController(t, server.URL, current)
	raw, err := controller.callImageObserve(context.Background(), imageCallRequest{Image: "example/worker:latest"})
	if err != nil {
		t.Fatal(err)
	}
	var observed struct {
		Current string `json:"current_digest"`
		Latest  string `json:"latest_digest"`
	}
	if err := json.Unmarshal(raw, &observed); err != nil {
		t.Fatal(err)
	}
	if observed.Current != current || observed.Latest != "example/worker@"+digest {
		t.Fatalf("mirror comparison changed image identity or hid an update: %#v", observed)
	}
}

func TestDockerHubLaterPageRefusalKeepsEarlierTags(t *testing.T) {
	var server *httptest.Server
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v2/repositories/xream/sub-store/tags" {
			t.Errorf("unexpected hub request %s", r.URL)
			http.NotFound(w, r)
			return
		}
		if r.URL.Query().Get("page") == "2" {
			w.WriteHeader(http.StatusForbidden)
			return
		}
		next := server.URL + "/v2/repositories/xream/sub-store/tags?page=2"
		_, _ = w.Write([]byte(`{"next":"` + next + `","results":[{"name":"latest"},{"name":"2.44.2"},{"name":"2.44.2-http-meta"}]}`))
	}))
	defer server.Close()
	previous := dockerHubTagListURL
	dockerHubTagListURL = func(repository string) string {
		return server.URL + "/v2/repositories/" + repository + "/tags"
	}
	defer func() { dockerHubTagListURL = previous }()

	entries, err := listDockerHubTagEntries(context.Background(), "xream/sub-store")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(imageTagNames(entries), ",") != "latest,2.44.2,2.44.2-http-meta" {
		t.Fatalf("entries=%v", entries)
	}
}

func TestDockerHubFirstPageRefusalReturnsError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusForbidden)
	}))
	defer server.Close()
	previous := dockerHubTagListURL
	dockerHubTagListURL = func(repository string) string {
		return server.URL + "/v2/repositories/" + repository + "/tags"
	}
	defer func() { dockerHubTagListURL = previous }()
	if _, err := listDockerHubTagEntries(context.Background(), "xream/sub-store"); err == nil {
		t.Fatal("first page refusal looked like an empty repository")
	}
}

func TestRegistryTagListFollowsAlphabeticalPages(t *testing.T) {
	var server *httptest.Server
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v2/gitea/tags/list" {
			t.Errorf("unexpected registry request %s", r.URL)
			http.NotFound(w, r)
			return
		}
		if r.URL.Query().Get("n") != "20" {
			t.Errorf("n=%s", r.URL.Query().Get("n"))
		}
		if r.URL.Query().Get("last") == "" {
			next := server.URL + "/v2/gitea/tags/list?n=20&last=1.11.0"
			w.Header().Set("Link", `<`+next+`>; rel="next"`)
			_, _ = w.Write([]byte(`{"name":"gitea","tags":["1.10.0","1.11.0"]}`))
			return
		}
		_, _ = w.Write([]byte(`{"name":"gitea","tags":["1.27.3","1.28.0"]}`))
	}))
	defer server.Close()
	previous := registryTagListURL
	registryTagListURL = func(_, repository string) string {
		return server.URL + "/v2/" + repository + "/tags/list"
	}
	defer func() { registryTagListURL = previous }()

	entries, err := listRegistryTagEntries(context.Background(), "docker.gitea.com", "gitea")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(imageTagNames(entries), ",") != "1.10.0,1.11.0,1.27.3,1.28.0" {
		t.Fatalf("entries=%v", entries)
	}
	listing := serviceTagListing{Tags: imageTagNames(entries), Entries: entries, Known: true}
	view := projectServiceView(App{ID: "git"}, ServiceImage{Name: "server", Image: "docker.gitea.com/gitea:1.27.3"}, listing, serviceDigestState{})
	if view.VersionState != VersionStateOutdated || view.Latest != "1.28.0" || !view.Update || view.DefaultTag != "1.28.0" {
		t.Fatalf("view=%#v", view)
	}
	if strings.Contains(view.Latest, "1.11.0") || view.Message == serviceListingFailedMessage {
		t.Fatalf("older alphabetical tag was offered: %#v", view)
	}
}

func TestGHCRTagListUsesAnonymousPullToken(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/token":
			if r.URL.Query().Get("service") != "ghcr.io" || r.URL.Query().Get("scope") != "repository:example/worker:pull" {
				t.Errorf("token request has unexpected query: %s", r.URL.RawQuery)
			}
			_, _ = w.Write([]byte(`{"token":"fixture-token"}`))
		case "/v2/example/worker/tags/list":
			if r.Header.Get("Authorization") != "Bearer fixture-token" {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			if r.URL.Query().Get("last") == "" {
				w.Header().Set("Link", `<?n=20&last=latest>; rel="next"`)
				_, _ = w.Write([]byte(`{"tags":["latest"]}`))
				return
			}
			_, _ = w.Write([]byte(`{"tags":["v1.2.3"]}`))
		default:
			t.Errorf("unexpected endpoint: %s", r.URL.Path)
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	previousURL, previousClient := registryTagListURL, imageTagHTTPClient
	registryTagListURL = func(_, repository string) string {
		return server.URL + "/v2/" + repository + "/tags/list"
	}
	imageTagHTTPClient = server.Client()
	t.Cleanup(func() { registryTagListURL, imageTagHTTPClient = previousURL, previousClient })
	controller := newCallController(t, t.TempDir(), nil, nil)
	tags, err := controller.dockerImageTags(context.Background(), "ghcr.io/example/worker:latest")
	if err != nil || strings.Join(tags, ",") != "latest,v1.2.3" {
		t.Fatalf("GHCR tags=%v error=%v", tags, err)
	}
}

func TestRegistryTagListStopsAfterTwentyTags(t *testing.T) {
	var pages int
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		pages++
		if pages > 1 {
			t.Errorf("listed past the first twenty tags: %s", r.URL)
		}
		tags := make([]string, maxListedTags)
		for i := range tags {
			tags[i] = fmt.Sprintf("1.0.%d", i)
		}
		w.Header().Set("Link", `<`+serverPlaceholder(r)+`>; rel="next"`)
		_ = json.NewEncoder(w).Encode(map[string]any{"name": "app", "tags": tags})
	}))
	defer server.Close()
	previous := registryTagListURL
	registryTagListURL = func(_, repository string) string {
		return server.URL + "/v2/" + repository + "/tags/list"
	}
	defer func() { registryTagListURL = previous }()
	entries, err := listRegistryTagEntries(context.Background(), "registry.example", "library/app")
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != maxListedTags || pages != 1 {
		t.Fatalf("entries=%d pages=%d", len(entries), pages)
	}
}

func serverPlaceholder(r *http.Request) string {
	return "http://" + r.Host + r.URL.Path + "?n=20&last=more"
}

func TestRegistryLaterPageFailureKeepsEarlierTags(t *testing.T) {
	var server *httptest.Server
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("last") != "" {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		next := server.URL + r.URL.Path + "?n=1000&last=1.11.0"
		w.Header().Set("Link", `<`+next+`>; rel="next"`)
		_, _ = w.Write([]byte(`{"name":"gitea","tags":["1.11.0","1.27.3"]}`))
	}))
	defer server.Close()
	previous := registryTagListURL
	registryTagListURL = func(_, repository string) string {
		return server.URL + "/v2/" + repository + "/tags/list"
	}
	defer func() { registryTagListURL = previous }()

	entries, err := listRegistryTagEntries(context.Background(), "docker.gitea.com", "gitea")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(imageTagNames(entries), ",") != "1.11.0,1.27.3" {
		t.Fatalf("entries=%v", entries)
	}
}

func TestRegistryTagPaginationRejectsOtherOrigins(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Link", `<https://unrelated.invalid/v2/example/worker/tags/list?n=100>; rel="next"`)
		_, _ = w.Write([]byte(`{"tags":["latest"]}`))
	}))
	defer server.Close()
	endpoint, _ := url.Parse(server.URL + "/v2/example/worker/tags/list")
	if _, err := listMirrorTagPages(context.Background(), endpoint, false); err == nil {
		t.Fatal("pagination left the configured mirror")
	}
}

// Explicit, read-only field diagnostic. Real image names are supplied by the
// operator, never embedded in fixtures; ordinary test runs stay offline.
func TestLiveDockerImageMetadata(t *testing.T) {
	images := strings.Fields(os.Getenv("NRE_DOCKER_APP_LIVE_IMAGES"))
	if len(images) == 0 {
		t.Skip("set NRE_DOCKER_APP_LIVE_IMAGES for the read-only Agent diagnostic")
	}
	controller, err := NewController(ControllerConfig{PackageDigest: "diagnostic", ArtifactDigest: "diagnostic"})
	if err != nil {
		t.Fatal(err)
	}
	for _, image := range images {
		t.Run(image, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
			defer cancel()
			tags, err := controller.dockerImageTags(ctx, image)
			if err != nil || len(tags) == 0 {
				t.Fatalf("tag enumeration failed: %v", err)
			}
			raw, err := controller.callImageObserve(ctx, imageCallRequest{Image: image})
			if err != nil {
				t.Fatal(err)
			}
			var observed struct {
				Current string `json:"current_digest"`
				Latest  string `json:"latest_digest"`
			}
			if err := json.Unmarshal(raw, &observed); err != nil {
				t.Fatal(err)
			}
			app := App{ID: "diagnostic", Generation: "generation-1", Compose: "services:\n  service:\n    image: " + image + "\n"}
			if err := app.bindCompose(); err != nil {
				t.Fatal(err)
			}
			view := projectAppView(app, true, Deployment{}, "", map[string]serviceTagListing{"service": {Tags: tags, Known: true}}, map[string]serviceDigestState{"service": {Available: observed.Current != observed.Latest, Current: observed.Current == observed.Latest}})
			t.Logf("tags=%d current=%s latest=%s update=%t default_tag=%s", len(tags), observed.Current, observed.Latest, view.Notice == OpsStatusUpdateAvailable, view.ServiceImages[0].DefaultTag)
			if view.ServiceImages[0].Listing == serviceListingFailed {
				t.Fatal("successful metadata still displayed as unavailable")
			}
		})
	}
}
