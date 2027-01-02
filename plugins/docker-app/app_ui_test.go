package dockerapp

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	pluginsdk "github.com/sakullla/nginx-reverse-emby/plugin-sdk/go"
)

var appCoreModularJSFiles = []string{
	"app-core.js",
	"app-authoring.js",
	"app-files.js",
	"app-detail.js",
	"app-backup.js",
	"app-logs.js",
	"app-ops-extra.js",
	"app-catalog.js",
	"app.js",
}

var appCoreModularCSSFiles = []string{
	"style.css",
	"style-workspace.css",
	"style-views.css",
	"style-console.css",
}

var appUIAssetGroups = []struct {
	name      string
	files     []string
	separator string
}{
	{"ui-kit.js", []string{"ui-kit.js"}, ""},
	{"console.css", append([]string{"ui-kit.css"}, appCoreModularCSSFiles...), "\n"},
	{"tools.js", []string{
		"i18n-dict.js", "catalog-icons.js", "console-ux.js", "editor.js", "compose-form.js",
		"views-resources.js", "views-automation.js", "views-notifications.js", "views-activity.js",
	}, "\n;\n"},
	{"applications.js", appCoreModularJSFiles, "\n;\n"},
}

func readAppJSBundle(t *testing.T) []byte {
	t.Helper()
	var buf bytes.Buffer
	for _, name := range append([]string{"editor.js"}, appCoreModularJSFiles...) {
		b, err := appUIAssets.ReadFile("assets/ui/" + name)
		if err != nil {
			t.Fatalf("read assets/ui/%s: %v", name, err)
		}
		buf.Write(b)
		buf.WriteByte('\n')
	}
	return buf.Bytes()
}

func readAppCSSBundle(t *testing.T) []byte {
	t.Helper()
	var buf bytes.Buffer
	for _, name := range appCoreModularCSSFiles {
		b, err := appUIAssets.ReadFile("assets/ui/" + name)
		if err != nil {
			t.Fatalf("read assets/ui/%s: %v", name, err)
		}
		buf.Write(b)
		buf.WriteByte('\n')
	}
	return buf.Bytes()
}

func serveAppJSBundle(t *testing.T, controller *Controller) string {
	t.Helper()
	var buf strings.Builder
	for _, name := range appCoreModularJSFiles {
		rec := httptest.NewRecorder()
		controller.ServeHTTP(rec, uiRequest(http.MethodGet, "/"+name, ""))
		if rec.Code != http.StatusOK {
			t.Fatalf("GET /%s status=%d", name, rec.Code)
		}
		buf.WriteString(rec.Body.String())
		buf.WriteByte('\n')
	}
	return buf.String()
}

func TestAppUIShipsModularConsoleAssets(t *testing.T) {
	t.Parallel()
	manifest, err := os.ReadFile("plugin.yaml")
	if err != nil {
		t.Fatal(err)
	}
	assetsJS, err := os.ReadFile("testing/ui/assets.mjs")
	if err != nil {
		t.Fatal(err)
	}
	controller := newUIController(t)
	var allModular []string
	for _, group := range appUIAssetGroups {
		allModular = append(allModular, group.files...)
	}
	for _, name := range allModular {
		t.Run(name, func(t *testing.T) {
			if !strings.Contains(string(manifest), "- assets/ui/"+name) {
				t.Fatalf("asset omitted from package: %s", name)
			}
			if !strings.Contains(string(assetsJS), `"`+name+`"`) {
				t.Fatalf("asset omitted from testing/ui/assets.mjs: %s", name)
			}
			want, err := appUIAssets.ReadFile("assets/ui/" + name)
			if err != nil {
				t.Fatal(err)
			}
			response := httptest.NewRecorder()
			controller.ServeHTTP(response, uiRequest(http.MethodGet, "/"+name, ""))
			if response.Code != http.StatusOK || !bytes.Equal(response.Body.Bytes(), want) {
				t.Fatalf("asset response status=%d bytes=%d", response.Code, response.Body.Len())
			}
			if len(want) >= 1<<20 {
				t.Fatalf("asset exceeds plugin response budget: %d", len(want))
			}
		})
	}
	for _, removed := range []string{"companion.js", "companion-idle.webp", "companion-blink.webp", "companion-wink.webp"} {
		if strings.Contains(string(manifest), removed) {
			t.Fatalf("deprecated companion asset still listed in plugin.yaml: %s", removed)
		}
	}
	page := httptest.NewRecorder()
	controller.ServeHTTP(page, uiRequest(http.MethodGet, "/", ""))
	// Check the delivered bytes against the modular sources in their exact
	// execution order, including the pre-paint theme script and ASI guards.
	links := regexp.MustCompile(`(?:src|href)="([^"]+\.(?:css|js)\?v=[a-f0-9]{64})"`).FindAllStringSubmatch(page.Body.String(), -1)
	if len(links) != len(appUIAssetGroups) {
		t.Fatalf("expected %d versioned files, got %v", len(appUIAssetGroups), links)
	}
	for i, group := range appUIAssetGroups {
		var sources [][]byte
		for _, name := range group.files {
			data, err := appUIAssets.ReadFile("assets/ui/" + name)
			if err != nil {
				t.Fatal(err)
			}
			sources = append(sources, data)
		}
		want := bytes.Join(sources, []byte(group.separator))
		url := fmt.Sprintf("%s?v=%x", group.name, sha256.Sum256(want))
		if got := links[i][1]; got != url {
			t.Fatalf("link %d = %s, want %s", i, got, url)
		}
		rec := httptest.NewRecorder()
		controller.ServeHTTP(rec, uiRequest(http.MethodGet, "/"+url, ""))
		if rec.Code != http.StatusOK || rec.Body.Len() >= 1<<20 || !bytes.Equal(rec.Body.Bytes(), want) {
			t.Fatalf("%s: status=%d bytes=%d, expected %d", group.name, rec.Code, rec.Body.Len(), len(want))
		}
	}
	if strings.Contains(page.Body.String(), "companion") {
		t.Fatal("page still references removed companion assistant")
	}
	if page.Header().Get("Content-Security-Policy") != appUIContentSecurityPolicy {
		t.Fatal("plugin UI CSP not applied")
	}
}

func TestImageReleaseURL(t *testing.T) {
	t.Parallel()
	cases := map[string]string{
		"nginx:1.27-alpine":                   "https://hub.docker.com/_/nginx/tags",
		"library/postgres:16":                 "https://hub.docker.com/_/postgres/tags",
		"jellyfin/jellyfin:latest":            "https://hub.docker.com/r/jellyfin/jellyfin/tags",
		"ghcr.io/immich-app/immich-server:v1": "https://github.com/immich-app/immich-server/releases",
		"lscr.io/linuxserver/qbittorrent":     "https://github.com/linuxserver/docker-qbittorrent/releases",
		"quay.io/prometheus/node-exporter:v1": "https://quay.io/repository/prometheus/node-exporter?tab=tags",
		"localhost:5000/internal/app:1":       "",
		"10.0.0.1:5000/private/app:latest":    "",
		"":                                    "",
	}
	for image, want := range cases {
		if got := imageReleaseURL(image); got != want {
			t.Errorf("imageReleaseURL(%q) = %q, want %q", image, got, want)
		}
	}
}

func TestPluginYAMLDeclaresUIRouteNotHostPage(t *testing.T) {
	t.Parallel()
	raw, err := os.ReadFile("plugin.yaml")
	if err != nil {
		t.Fatal(err)
	}
	text := string(raw)
	if !strings.Contains(text, "ui.route") || !strings.Contains(text, "ui_route_id: docker-app") {
		t.Fatalf("plugin.yaml must declare ui.route support: %s", text)
	}
	if !strings.Contains(text, "ui.nav.group: 基础设施") || !strings.Contains(text, "ui.nav.label: Docker 应用") {
		t.Fatalf("plugin.yaml must declare host nav metadata: %s", text)
	}
	if !strings.Contains(text, "- resource.group") || !strings.Contains(text, "resource_group_id: docker-app") {
		t.Fatalf("plugin.yaml must declare resource.group support: %s", text)
	}
	if !strings.Contains(text, "host_scope: control-plane") {
		t.Fatalf("plugin.yaml must declare control-plane host_scope: %s", text)
	}
	if !strings.Contains(text, "host_scopes:") || (!strings.Contains(text, "- agent") && !strings.Contains(text, "[agent]")) {
		t.Fatalf("plugin.yaml must declare host_scopes including agent: %s", text)
	}
	if regexp.MustCompile(`(?m)^[[:space:]]*host_scope:[[:space:]]*agent[[:space:]]*$`).MatchString(text) {
		t.Fatal("docker-app primary host_scope must not be agent")
	}
	if strings.Contains(text, "container.provider") {
		t.Fatal("docker-app must not declare container.provider")
	}
	if strings.Contains(text, "http.backend-provider") || strings.Contains(text, "http_backend_providers") {
		t.Fatal("docker-app must not use install-time HTTP backend publish")
	}
	if !strings.Contains(text, "assets/ui/index.html") || !strings.Contains(text, "assets/ui/app.js") {
		t.Fatal("plugin.yaml must declare frontend files below assets/")
	}
	for _, permission := range []string{"storage.read", "storage.write"} {
		if !strings.Contains(text, "- name: "+permission) {
			t.Fatalf("plugin.yaml must declare %s for durable app state", permission)
		}
	}
	if !strings.Contains(text, "resource: docker-compose:managed") {
		t.Fatal("plugin.yaml must request the scoped managed Docker Compose handle")
	}
	if strings.Contains(text, "ui_schema:") {
		t.Fatal("compose UI must not use host config ui_schema")
	}
}

func TestPluginYAMLDeclaresResourceGroupForHostCatalog(t *testing.T) {
	t.Parallel()
	raw, err := os.ReadFile("plugin.yaml")
	if err != nil {
		t.Fatal(err)
	}
	text := string(raw)
	for _, want := range []string{
		"resource.group.ref: resource-group/docker-app",
		"resource.group.label: Docker 应用",
		"resource.group.description: 在组内管理 compose 应用与 HTTP 入口",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("plugin.yaml must declare %q: %s", want, text)
		}
	}
	if !strings.Contains(text, "- resource.group") || !strings.Contains(text, "resource_group_id: docker-app") {
		t.Fatal("plugin.yaml must declare resource.group as an SDK extension point")
	}
}

func TestAppUIReflectsHostWritePermissionsAndSeparatesListValidators(t *testing.T) {
	t.Parallel()
	controller := newUIController(t)
	read := func(path, signal, etag string) *httptest.ResponseRecorder {
		t.Helper()
		req := uiRequest(http.MethodGet, path, "")
		if signal != "" {
			req.Header.Set(pluginsdk.HeaderPluginCanWrite, signal)
		}
		req.Header.Set("If-None-Match", etag)
		out := httptest.NewRecorder()
		controller.ServeHTTP(out, req)
		return out
	}
	const path = "/api/apps?agent_id=agent-1"
	admin := read(path, "true", "")
	tag := admin.Header().Get("ETag")
	if admin.Code != http.StatusOK || tag == "" || !strings.Contains(admin.Body.String(), `"can_write":true`) {
		t.Fatalf("admin response %d %q", admin.Code, tag)
	}
	if out := read(path, "", tag); out.Code != http.StatusNotModified {
		t.Fatalf("legacy projection mismatch: %d", out.Code)
	}
	for _, signal := range []string{"false", "unrecognized"} {
		for _, endpoint := range []string{path, "/api/engine?agent_id=agent-1", "/api/backup/center"} {
			out := read(endpoint, signal, tag)
			if out.Code != http.StatusOK || !strings.Contains(out.Body.String(), `"can_read":true,"can_write":false`) {
				t.Fatalf("read-only %s: %d %s", endpoint, out.Code, out.Body.String())
			}
		}
		for _, tc := range []struct{ method, path string }{
			{http.MethodPost, "/api/apps"},
			{http.MethodPost, "/api/apps/test/restart"},
			{http.MethodPost, "/api/nodes/images/remove"},
			{http.MethodPost, "/api/apps/test/logs"},
			{http.MethodPut, "/api/schedules/auto-update"},
			{http.MethodDelete, "/api/templates/test"},
		} {
			req := uiJSONRequest(tc.method, tc.path, "{}")
			req.Header.Set(pluginsdk.HeaderPluginCanWrite, signal)
			out := httptest.NewRecorder()
			controller.ServeHTTP(out, req)
			if out.Code != http.StatusForbidden {
				t.Fatalf("%s %s with %q: status %d", tc.method, tc.path, signal, out.Code)
			}
		}
	}
}

func TestAppUIAuthorizedDeployListsAndRequiresDeleteConfirm(t *testing.T) {
	t.Parallel()
	controller := newUIController(t)
	compose := "services:\n  web:\n    image: nginx:1.27\n    ports:\n      - \"8080:80\"\n"
	created := httptest.NewRecorder()
	controller.ServeHTTP(created, uiJSONRequest(http.MethodPost, "/api/apps", `{"id":"media","agent_id":"agent-1","compose":`+jsonString(compose)+`}`))
	if created.Code != http.StatusOK || !strings.Contains(created.Body.String(), `"id":"media"`) {
		t.Fatalf("create status=%d body=%s", created.Code, created.Body.String())
	}
	if !strings.Contains(created.Body.String(), `"8080"`) && !strings.Contains(created.Body.String(), "8080") {
		t.Fatalf("create omitted published port: %s", created.Body.String())
	}

	page := httptest.NewRecorder()
	controller.ServeHTTP(page, uiRequest(http.MethodGet, "/", ""))
	if page.Code != http.StatusOK || !strings.Contains(page.Body.String(), `id="app-workspace"`) || !strings.Contains(page.Body.String(), `id="deploy-toggle"`) || !strings.Contains(page.Body.String(), `id="engine-guide"`) || strings.Contains(page.Body.String(), "{{") {
		t.Fatalf("page status=%d body=%s", page.Code, page.Body.String())
	}

	listed := httptest.NewRecorder()
	controller.ServeHTTP(listed, uiRequest(http.MethodGet, "/api/apps?agent_id=agent-1", ""))
	if listed.Code != http.StatusOK || !strings.Contains(listed.Body.String(), `"id":"media"`) || !strings.Contains(listed.Body.String(), `"status":"运行中"`) {
		t.Fatalf("list status=%d body=%s", listed.Code, listed.Body.String())
	}

	denied := httptest.NewRecorder()
	controller.ServeHTTP(denied, uiJSONRequest(http.MethodPost, "/api/apps/media/delete", `{"confirm":""}`))
	if denied.Code != http.StatusBadRequest || !strings.Contains(denied.Body.String(), ErrDeleteUnconfirmed.Error()) {
		t.Fatalf("unconfirmed delete status=%d body=%s", denied.Code, denied.Body.String())
	}
	if len(controller.Apps()) != 1 {
		t.Fatalf("unconfirmed delete changed apps: %#v", controller.Apps())
	}

	emptyDomain := httptest.NewRecorder()
	controller.ServeHTTP(emptyDomain, uiJSONRequest(http.MethodPost, "/api/apps/media/http-rule", `{"domain":"","port":8080}`))
	if emptyDomain.Code != http.StatusBadRequest || !strings.Contains(emptyDomain.Body.String(), ErrEmptyIngressDomain.Error()) {
		t.Fatalf("empty domain status=%d body=%s", emptyDomain.Code, emptyDomain.Body.String())
	}
	if len(controller.Apps()) != 1 {
		t.Fatalf("empty domain mutated apps=%#v", controller.Apps())
	}

	deleted := httptest.NewRecorder()
	controller.ServeHTTP(deleted, uiJSONRequest(http.MethodPost, "/api/apps/media/delete", `{"confirm":"media"}`))
	if deleted.Code != http.StatusOK || strings.Contains(deleted.Body.String(), `"id":"media"`) {
		t.Fatalf("delete status=%d body=%s", deleted.Code, deleted.Body.String())
	}
	if len(controller.Apps()) != 0 {
		t.Fatalf("delete left apps: %#v", controller.Apps())
	}
}

func TestAppUIRejectsMissingRequiredComposeEnvironmentBeforeDeploy(t *testing.T) {
	t.Parallel()
	controller := newUIController(t)
	compose := "services:\n  web:\n    image: nginx:1.27\n    environment:\n      DATABASE_PASSWORD: ${DATABASE_PASSWORD:?set DATABASE_PASSWORD in .env}\n"
	response := httptest.NewRecorder()
	controller.ServeHTTP(response, uiJSONRequest(http.MethodPost, "/api/apps", `{"id":"media","agent_id":"agent-1","compose":`+jsonString(compose)+`}`))
	if response.Code != http.StatusBadRequest {
		t.Fatalf("status=%d body=%s", response.Code, response.Body.String())
	}
	if !strings.Contains(response.Body.String(), "DATABASE_PASSWORD") || !strings.Contains(response.Body.String(), "set DATABASE_PASSWORD in .env") {
		t.Fatalf("missing-variable response is not actionable: %s", response.Body.String())
	}
	if len(controller.Apps()) != 0 {
		t.Fatalf("rejected deployment mutated apps: %#v", controller.Apps())
	}
	corrected := httptest.NewRecorder()
	controller.ServeHTTP(corrected, uiJSONRequest(http.MethodPost, "/api/apps", `{"id":"media","agent_id":"agent-1","compose":`+jsonString(compose)+`,"env":"DATABASE_PASSWORD=fixture-corrected-value"}`))
	if corrected.Code != http.StatusOK || len(controller.Apps()) != 1 {
		t.Fatalf("corrected draft could not deploy: status=%d body=%s", corrected.Code, corrected.Body.String())
	}
	if controller.Apps()[0].Env != "DATABASE_PASSWORD=fixture-corrected-value" {
		t.Fatalf("successful deployment did not persist env: %#v", controller.Apps()[0])
	}
	if strings.Contains(corrected.Body.String(), "fixture-corrected-value") || strings.Contains(corrected.Body.String(), `"compose"`) || strings.Contains(corrected.Body.String(), `"env"`) {
		t.Fatal("application collection response exposed detail-only configuration")
	}
}

type uiMemoryAppState struct {
	apps         []App
	runtime      map[string]bool
	deployments  deploymentSnapshot
	found        bool
	deployFound  bool
	stores       int
	deployStores int
	deployErr    error
}

func (state *uiMemoryAppState) LoadApps(context.Context) ([]App, bool, error) {
	return cloneApps(state.apps), state.found, nil
}

func (state *uiMemoryAppState) StoreApps(_ context.Context, apps []App) error {
	state.apps = cloneApps(apps)
	state.found = true
	state.stores++
	return nil
}

func (state *uiMemoryAppState) LoadRuntime(context.Context) (map[string]bool, bool, error) {
	return cloneAppRuntime(state.runtime), state.found, nil
}

func (state *uiMemoryAppState) StoreRuntime(_ context.Context, values map[string]bool) error {
	state.runtime = cloneAppRuntime(values)
	state.found = true
	return nil
}

func (state *uiMemoryAppState) LoadDeployments(context.Context) (deploymentSnapshot, bool, error) {
	if state.deployErr != nil {
		return deploymentSnapshot{}, false, state.deployErr
	}
	return cloneDeploymentSnapshot(state.deployments), state.deployFound, nil
}

func (state *uiMemoryAppState) StoreDeployments(_ context.Context, snapshot deploymentSnapshot) error {
	if state.deployErr != nil {
		return state.deployErr
	}
	state.deployments = cloneDeploymentSnapshot(snapshot)
	state.deployFound = true
	state.deployStores++
	return nil
}

func TestAppUIRestoresPersistedAppsAfterControllerRestart(t *testing.T) {
	state := &uiMemoryAppState{}
	first := newUIControllerWithOptions(t, uiControllerOptions{appState: state})
	created := httptest.NewRecorder()
	compose := "services:\n  hubproxy:\n    image: registry.example.test/hubproxy:latest\n    environment:\n      APP_TOKEN: inline-fixture-value\n    ports:\n      - \"5000:5000\"\n"
	first.ServeHTTP(created, uiJSONRequest(http.MethodPost, "/api/apps", `{"id":"hubproxy","agent_id":"agent-1","compose":`+jsonString(compose)+`,"env":"DATABASE_PASSWORD=dotenv-fixture-value\n"}`))
	if created.Code != http.StatusOK || state.stores != 1 || len(state.apps) != 1 {
		t.Fatalf("create status=%d stores=%d apps=%#v body=%s", created.Code, state.stores, state.apps, created.Body.String())
	}
	if state.apps[0].Compose != compose || state.apps[0].Env != "DATABASE_PASSWORD=dotenv-fixture-value\n" {
		t.Fatalf("compose environment was not persisted: app=%#v", state.apps[0])
	}
	if strings.Contains(created.Body.String(), "fixture-value") || strings.Contains(created.Body.String(), `"compose"`) || strings.Contains(created.Body.String(), `"env"`) {
		t.Fatalf("application collection response exposed detail-only configuration: %s", created.Body.String())
	}
	stopped := httptest.NewRecorder()
	first.ServeHTTP(stopped, uiJSONRequest(http.MethodPost, "/api/apps/hubproxy/stop", `{}`))
	if stopped.Code != http.StatusOK || state.runtime["hubproxy"] {
		t.Fatalf("stop status=%d runtime=%#v body=%s", stopped.Code, state.runtime, stopped.Body.String())
	}

	restarted := newUIControllerWithOptions(t, uiControllerOptions{appState: state})
	listed := httptest.NewRecorder()
	restarted.ServeHTTP(listed, uiRequest(http.MethodGet, "/api/apps?agent_id=agent-1", ""))
	apps := decodeAppList(t, listed.Body.Bytes())
	if listed.Code != http.StatusOK || len(apps) != 1 || apps[0].ID != "hubproxy" || apps[0].Status != OpsStatusStopped || restarted.Apps()[0].AgentID != "agent-1" {
		t.Fatalf("restored status=%d apps=%#v body=%s", listed.Code, apps, listed.Body.String())
	}
	if restarted.Apps()[0].Generation != "generation-1" {
		t.Fatalf("restored generation=%q", restarted.Apps()[0].Generation)
	}
	if strings.Contains(listed.Body.String(), "fixture-value") || strings.Contains(listed.Body.String(), `"compose"`) || strings.Contains(listed.Body.String(), `"env"`) {
		t.Fatalf("application list exposed detail-only configuration: %s", listed.Body.String())
	}
	detail := httptest.NewRecorder()
	restarted.ServeHTTP(detail, uiRequest(http.MethodGet, "/api/apps/hubproxy", ""))
	if detail.Code != http.StatusOK || !strings.Contains(detail.Body.String(), "inline-fixture-value") || !strings.Contains(detail.Body.String(), "dotenv-fixture-value") || !strings.Contains(detail.Body.String(), `"compose"`) || !strings.Contains(detail.Body.String(), `"env"`) {
		t.Fatalf("detail did not restore compose and env: status=%d body=%s", detail.Code, detail.Body.String())
	}

	updatedCompose := "services:\n  hubproxy:\n    image: registry.example.test/hubproxy:stable\n    ports:\n      - \"5000:5000\"\n"
	updated := httptest.NewRecorder()
	restarted.ServeHTTP(updated, uiJSONRequest(http.MethodPost, "/api/apps", `{"id":"hubproxy","agent_id":"agent-1","compose":`+jsonString(updatedCompose)+`,"env":""}`))
	if updated.Code != http.StatusOK || state.apps[0].Env != "DATABASE_PASSWORD=dotenv-fixture-value\n" || state.apps[0].Compose != updatedCompose {
		t.Fatalf("blank env update did not reuse persisted value: status=%d app=%#v body=%s", updated.Code, state.apps[0], updated.Body.String())
	}
}

func TestAppUICreatesHTTPRuleFromPublishedPortAndDomain(t *testing.T) {
	t.Parallel()
	assertDetailWorkspacePage(t)
	handle := &recordingHTTPRuleCreate{}
	controller := newUIControllerWithOptions(t, uiControllerOptions{httpRule: handle})
	created := httptest.NewRecorder()
	controller.ServeHTTP(created, uiJSONRequest(http.MethodPost, "/api/apps", `{"id":"media","agent_id":"agent-1","compose":"services:\n  web:\n    image: nginx:1.27\n    ports:\n      - \"8080:80\"\n"}`))
	if created.Code != http.StatusOK || len(controller.Apps()) != 1 {
		t.Fatalf("create status=%d body=%s", created.Code, created.Body.String())
	}

	rule := httptest.NewRecorder()
	controller.ServeHTTP(rule, uiJSONRequest(http.MethodPost, "/api/apps/media/http-rule", `{"domain":"https://app.example.com","port":8080}`))
	if rule.Code != http.StatusOK {
		t.Fatalf("http-rule status=%d body=%s", rule.Code, rule.Body.String())
	}
	if len(handle.specs) != 1 || handle.specs[0].AppID != "media" || handle.specs[0].AgentID != "agent-1" || handle.specs[0].Domain != "https://app.example.com" || handle.specs[0].Port != 8080 {
		t.Fatalf("host create spec=%#v", handle.specs)
	}
	if !strings.Contains(rule.Body.String(), `"domain":"https://app.example.com"`) || !strings.Contains(rule.Body.String(), `"backend":"http://127.0.0.1:8080"`) {
		t.Fatalf("http-rule response omitted host rule: %s", rule.Body.String())
	}
	listed := httptest.NewRecorder()
	controller.ServeHTTP(listed, uiRequest(http.MethodGet, "/api/apps?agent_id=agent-1", ""))
	if listed.Code != http.StatusOK || !strings.Contains(listed.Body.String(), `"domain":"https://app.example.com"`) || !strings.Contains(listed.Body.String(), `"port":8080`) || !strings.Contains(listed.Body.String(), `"enabled":true`) {
		t.Fatalf("list did not project host rule summary: %s", listed.Body.String())
	}
	detail := httptest.NewRecorder()
	controller.ServeHTTP(detail, uiRequest(http.MethodGet, "/api/apps/media", ""))
	if detail.Code != http.StatusOK || !strings.Contains(detail.Body.String(), `"domain":"https://app.example.com"`) || !strings.Contains(detail.Body.String(), `"ref":`) {
		t.Fatalf("detail omitted openable host rule: status=%d body=%s", detail.Code, detail.Body.String())
	}
	handle.rules = nil
	stale := httptest.NewRecorder()
	controller.ServeHTTP(stale, uiRequest(http.MethodGet, "/api/apps?agent_id=agent-1", ""))
	if stale.Code != http.StatusOK || strings.Contains(stale.Body.String(), "https://app.example.com") {
		t.Fatalf("app page kept process-local host rules after list emptied: %s", stale.Body.String())
	}
	if len(controller.Apps()) != 1 || controller.Apps()[0].ID != "media" || controller.Apps()[0].Image != "nginx:1.27" {
		t.Fatalf("http-rule mutated apps=%#v", controller.Apps())
	}
	if controller.Apps()[0].RuleRef != "" {
		t.Fatalf("http-rule bound App.RuleRef=%q", controller.Apps()[0].RuleRef)
	}
}

func TestAppUIDeletesHTTPRuleFromHostList(t *testing.T) {
	t.Parallel()
	assertDetailWorkspacePage(t)
	handle := &recordingHTTPRuleCreate{}
	controller := newUIControllerWithOptions(t, uiControllerOptions{httpRule: handle})
	created := httptest.NewRecorder()
	controller.ServeHTTP(created, uiJSONRequest(http.MethodPost, "/api/apps", `{"id":"media","agent_id":"agent-1","compose":"services:\n  web:\n    image: nginx:1.27\n    ports:\n      - \"8080:80\"\n"}`))
	if created.Code != http.StatusOK {
		t.Fatalf("create status=%d body=%s", created.Code, created.Body.String())
	}
	rule := httptest.NewRecorder()
	controller.ServeHTTP(rule, uiJSONRequest(http.MethodPost, "/api/apps/media/http-rule", `{"domain":"https://app.example.com","port":8080}`))
	if rule.Code != http.StatusOK || len(handle.rules) != 1 {
		t.Fatalf("http-rule status=%d rules=%#v body=%s", rule.Code, handle.rules, rule.Body.String())
	}
	ref := handle.rules[0].Ref

	emptyRef := httptest.NewRecorder()
	controller.ServeHTTP(emptyRef, uiJSONRequest(http.MethodPost, "/api/apps/media/http-rule-delete", `{"rule_ref":""}`))
	if emptyRef.Code != http.StatusBadRequest || !strings.Contains(emptyRef.Body.String(), ErrEmptyHTTPRuleRef.Error()) {
		t.Fatalf("empty ref status=%d body=%s", emptyRef.Code, emptyRef.Body.String())
	}
	if len(handle.deletes) != 0 || len(handle.rules) != 1 {
		t.Fatalf("empty ref mutated host rules: deletes=%#v rules=%#v", handle.deletes, handle.rules)
	}

	unknown := httptest.NewRecorder()
	controller.ServeHTTP(unknown, uiJSONRequest(http.MethodPost, "/api/apps/media/http-rule-delete", `{"rule_ref":"rule-other"}`))
	if unknown.Code != http.StatusBadRequest || !strings.Contains(unknown.Body.String(), ErrUnknownHTTPRule.Error()) {
		t.Fatalf("unknown ref status=%d body=%s", unknown.Code, unknown.Body.String())
	}
	if len(handle.deletes) != 0 || len(handle.rules) != 1 {
		t.Fatalf("unknown ref mutated host rules: deletes=%#v rules=%#v", handle.deletes, handle.rules)
	}

	deleted := httptest.NewRecorder()
	controller.ServeHTTP(deleted, uiJSONRequest(http.MethodPost, "/api/apps/media/http-rule-delete", `{"rule_ref":`+jsonString(ref)+`}`))
	if deleted.Code != http.StatusOK {
		t.Fatalf("delete status=%d body=%s", deleted.Code, deleted.Body.String())
	}
	if len(handle.deletes) != 1 || handle.deletes[0] != (recordedHTTPRuleDelete{AgentID: "agent-1", RuleRef: ref, OperationID: "operation/ui-test"}) || len(handle.rules) != 0 {
		t.Fatalf("host delete deletes=%#v rules=%#v", handle.deletes, handle.rules)
	}
	if strings.Contains(deleted.Body.String(), "https://app.example.com") {
		t.Fatalf("delete still projected host rule: %s", deleted.Body.String())
	}
	listed := httptest.NewRecorder()
	controller.ServeHTTP(listed, uiRequest(http.MethodGet, "/api/apps?agent_id=agent-1", ""))
	if listed.Code != http.StatusOK || strings.Contains(listed.Body.String(), "https://app.example.com") {
		t.Fatalf("list kept deleted host rule: %s", listed.Body.String())
	}
	if len(controller.Apps()) != 1 || controller.Apps()[0].ID != "media" {
		t.Fatalf("http-rule-delete mutated apps=%#v", controller.Apps())
	}
}

func TestAppUIHTTPRuleDeleteFailureKeepsHostRule(t *testing.T) {
	t.Parallel()
	handle := &recordingHTTPRuleCreate{deleteErr: errors.New("upstream rejected fixture-value")}
	controller := newUIControllerWithOptions(t, uiControllerOptions{httpRule: handle})
	created := httptest.NewRecorder()
	controller.ServeHTTP(created, uiJSONRequest(http.MethodPost, "/api/apps", `{"id":"media","agent_id":"agent-1","compose":"services:\n  web:\n    image: nginx:1.27\n    ports:\n      - \"8080:80\"\n"}`))
	rule := httptest.NewRecorder()
	controller.ServeHTTP(rule, uiJSONRequest(http.MethodPost, "/api/apps/media/http-rule", `{"domain":"https://app.example.com","port":8080}`))
	if rule.Code != http.StatusOK || len(handle.rules) != 1 {
		t.Fatalf("seed rule status=%d rules=%#v body=%s", rule.Code, handle.rules, rule.Body.String())
	}
	ref := handle.rules[0].Ref
	deleted := httptest.NewRecorder()
	controller.ServeHTTP(deleted, uiJSONRequest(http.MethodPost, "/api/apps/media/http-rule-delete", `{"rule_ref":`+jsonString(ref)+`}`))
	if deleted.Code != http.StatusInternalServerError {
		t.Fatalf("delete status=%d body=%s", deleted.Code, deleted.Body.String())
	}
	if !strings.Contains(deleted.Body.String(), "HTTP 规则删除失败") || strings.Contains(deleted.Body.String(), "fixture-value") {
		t.Fatalf("delete failure is not actionable and safe: %s", deleted.Body.String())
	}
	if len(handle.rules) != 1 || handle.rules[0].Ref != ref {
		t.Fatalf("failed delete removed host rule: %#v", handle.rules)
	}
}

func TestAppUIHTTPRuleDeleteSucceedsWhenHostAlreadyRemovedRule(t *testing.T) {
	t.Parallel()
	handle := &recordingHTTPRuleCreate{deleteErr: errors.New("upstream rejected fixture-value"), deleteDropsRule: true}
	controller := newUIControllerWithOptions(t, uiControllerOptions{httpRule: handle})
	created := httptest.NewRecorder()
	controller.ServeHTTP(created, uiJSONRequest(http.MethodPost, "/api/apps", `{"id":"media","agent_id":"agent-1","compose":"services:\n  web:\n    image: nginx:1.27\n    ports:\n      - \"8080:80\"\n"}`))
	rule := httptest.NewRecorder()
	controller.ServeHTTP(rule, uiJSONRequest(http.MethodPost, "/api/apps/media/http-rule", `{"domain":"https://app.example.com","port":8080}`))
	if rule.Code != http.StatusOK || len(handle.rules) != 1 {
		t.Fatalf("seed rule status=%d rules=%#v body=%s", rule.Code, handle.rules, rule.Body.String())
	}
	ref := handle.rules[0].Ref
	deleted := httptest.NewRecorder()
	controller.ServeHTTP(deleted, uiJSONRequest(http.MethodPost, "/api/apps/media/http-rule-delete", `{"rule_ref":`+jsonString(ref)+`}`))
	if deleted.Code != http.StatusOK {
		t.Fatalf("idempotent delete status=%d body=%s", deleted.Code, deleted.Body.String())
	}
	if len(handle.deletes) != 1 || handle.deletes[0].OperationID != "operation/ui-test" || len(handle.rules) != 0 {
		t.Fatalf("idempotent delete deletes=%#v rules=%#v", handle.deletes, handle.rules)
	}
	if strings.Contains(deleted.Body.String(), "https://app.example.com") {
		t.Fatalf("idempotent delete still projected host rule: %s", deleted.Body.String())
	}
}

func TestAppUIConfirmedDeleteRemovesListedHTTPRules(t *testing.T) {
	t.Parallel()
	handle := &recordingHTTPRuleCreate{}
	controller := newUIControllerWithOptions(t, uiControllerOptions{httpRule: handle})
	created := httptest.NewRecorder()
	controller.ServeHTTP(created, uiJSONRequest(http.MethodPost, "/api/apps", `{"id":"media","agent_id":"agent-1","compose":"services:\n  web:\n    image: nginx:1.27\n    ports:\n      - \"8080:80\"\n"}`))
	if created.Code != http.StatusOK || !hasAppAction(decodeAppList(t, created.Body.Bytes())[0], OpsActionDelete) {
		t.Fatalf("running create omitted delete: status=%d body=%s", created.Code, created.Body.String())
	}
	rule := httptest.NewRecorder()
	controller.ServeHTTP(rule, uiJSONRequest(http.MethodPost, "/api/apps/media/http-rule", `{"domain":"https://app.example.com","port":8080}`))
	if rule.Code != http.StatusOK || len(handle.rules) != 1 {
		t.Fatalf("http-rule status=%d rules=%#v body=%s", rule.Code, handle.rules, rule.Body.String())
	}
	ref := handle.rules[0].Ref

	denied := httptest.NewRecorder()
	controller.ServeHTTP(denied, uiJSONRequest(http.MethodPost, "/api/apps/media/delete", `{"confirm":""}`))
	if denied.Code != http.StatusBadRequest || len(controller.Apps()) != 1 || len(handle.rules) != 1 || len(handle.deletes) != 0 {
		t.Fatalf("unconfirmed delete mutated state apps=%#v rules=%#v deletes=%#v body=%s", controller.Apps(), handle.rules, handle.deletes, denied.Body.String())
	}

	deleted := httptest.NewRecorder()
	controller.ServeHTTP(deleted, uiJSONRequest(http.MethodPost, "/api/apps/media/delete", `{"confirm":"media"}`))
	if deleted.Code != http.StatusOK || len(controller.Apps()) != 0 {
		t.Fatalf("confirmed delete status=%d apps=%#v body=%s", deleted.Code, controller.Apps(), deleted.Body.String())
	}
	if len(handle.deletes) != 1 || handle.deletes[0] != (recordedHTTPRuleDelete{AgentID: "agent-1", RuleRef: ref, OperationID: "operation/ui-test"}) || len(handle.rules) != 0 {
		t.Fatalf("confirmed delete left host rules deletes=%#v rules=%#v", handle.deletes, handle.rules)
	}
	if strings.Contains(deleted.Body.String(), `"id":"media"`) || strings.Contains(deleted.Body.String(), "https://app.example.com") {
		t.Fatalf("confirmed delete still listed app or rule: %s", deleted.Body.String())
	}
}

func TestAppUICascadeHTTPRuleDeleteFailureKeepsApp(t *testing.T) {
	t.Parallel()
	handle := &recordingHTTPRuleCreate{deleteErr: errors.New("upstream rejected fixture-value")}
	controller := newUIControllerWithOptions(t, uiControllerOptions{httpRule: handle})
	created := httptest.NewRecorder()
	controller.ServeHTTP(created, uiJSONRequest(http.MethodPost, "/api/apps", `{"id":"media","agent_id":"agent-1","compose":"services:\n  web:\n    image: nginx:1.27\n    ports:\n      - \"8080:80\"\n"}`))
	rule := httptest.NewRecorder()
	controller.ServeHTTP(rule, uiJSONRequest(http.MethodPost, "/api/apps/media/http-rule", `{"domain":"https://app.example.com","port":8080}`))
	if rule.Code != http.StatusOK || len(handle.rules) != 1 {
		t.Fatalf("seed rule status=%d rules=%#v", rule.Code, handle.rules)
	}
	deleted := httptest.NewRecorder()
	controller.ServeHTTP(deleted, uiJSONRequest(http.MethodPost, "/api/apps/media/delete", `{"confirm":"media"}`))
	if deleted.Code != http.StatusInternalServerError || len(controller.Apps()) != 1 {
		t.Fatalf("cascade failure status=%d apps=%#v body=%s", deleted.Code, controller.Apps(), deleted.Body.String())
	}
	if !strings.Contains(deleted.Body.String(), "HTTP 规则删除失败") || strings.Contains(deleted.Body.String(), "fixture-value") {
		t.Fatalf("cascade failure is not actionable and safe: %s", deleted.Body.String())
	}
	if len(handle.rules) != 1 {
		t.Fatalf("cascade failure removed host rule: %#v", handle.rules)
	}
	if len(handle.deletes) != 1 || handle.deletes[0].OperationID != "operation/ui-test" {
		t.Fatalf("cascade delete omitted operation key: %#v", handle.deletes)
	}
}

func TestAppUIDeleteFailureMessageDependsOnHTTPRuleCleanup(t *testing.T) {
	t.Parallel()
	compose := "services:\n  web:\n    image: nginx:1.27\n    ports:\n      - \"8080:80\"\n"

	t.Run("without-rules", func(t *testing.T) {
		t.Parallel()
		controller := newUIControllerWithOptions(t, uiControllerOptions{remove: failingAppRemove{err: errors.New("agent rejected fixture-value")}})
		created := httptest.NewRecorder()
		controller.ServeHTTP(created, uiJSONRequest(http.MethodPost, "/api/apps", `{"id":"media","agent_id":"agent-1","compose":`+jsonString(compose)+`}`))
		if created.Code != http.StatusOK {
			t.Fatalf("create status=%d body=%s", created.Code, created.Body.String())
		}
		deleted := httptest.NewRecorder()
		controller.ServeHTTP(deleted, uiJSONRequest(http.MethodPost, "/api/apps/media/delete", `{"confirm":"media"}`))
		if deleted.Code != http.StatusInternalServerError || len(controller.Apps()) != 1 {
			t.Fatalf("delete status=%d apps=%#v body=%s", deleted.Code, controller.Apps(), deleted.Body.String())
		}
		if !strings.Contains(deleted.Body.String(), "删除应用失败") || strings.Contains(deleted.Body.String(), "入口规则已按宿主结果删除") || strings.Contains(deleted.Body.String(), "fixture-value") {
			t.Fatalf("generic delete failure is not actionable and safe: %s", deleted.Body.String())
		}
	})

	t.Run("after-rules", func(t *testing.T) {
		t.Parallel()
		handle := &recordingHTTPRuleCreate{}
		controller := newUIControllerWithOptions(t, uiControllerOptions{httpRule: handle, remove: failingAppRemove{err: errors.New("agent rejected fixture-value")}})
		created := httptest.NewRecorder()
		controller.ServeHTTP(created, uiJSONRequest(http.MethodPost, "/api/apps", `{"id":"media","agent_id":"agent-1","compose":`+jsonString(compose)+`}`))
		rule := httptest.NewRecorder()
		controller.ServeHTTP(rule, uiJSONRequest(http.MethodPost, "/api/apps/media/http-rule", `{"domain":"https://app.example.com","port":8080}`))
		if rule.Code != http.StatusOK || len(handle.rules) != 1 {
			t.Fatalf("seed rule status=%d rules=%#v", rule.Code, handle.rules)
		}
		deleted := httptest.NewRecorder()
		controller.ServeHTTP(deleted, uiJSONRequest(http.MethodPost, "/api/apps/media/delete", `{"confirm":"media"}`))
		if deleted.Code != http.StatusInternalServerError || len(controller.Apps()) != 1 {
			t.Fatalf("delete status=%d apps=%#v body=%s", deleted.Code, controller.Apps(), deleted.Body.String())
		}
		if !strings.Contains(deleted.Body.String(), "入口规则已按宿主结果删除") || strings.Contains(deleted.Body.String(), "fixture-value") {
			t.Fatalf("delete-after-rules is not actionable and safe: %s", deleted.Body.String())
		}
		if len(handle.rules) != 0 || len(handle.deletes) != 1 || handle.deletes[0].OperationID != "operation/ui-test" {
			t.Fatalf("rules after failed app delete deletes=%#v rules=%#v", handle.deletes, handle.rules)
		}
	})
}

func TestNormalizeHTTPRuleFrontendPreservesHTTPSAndRejectsInvalid(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		input string
		want  string
	}{
		{input: "app.example.com", want: "http://app.example.com"},
		{input: "https://app.example.com", want: "https://app.example.com"},
		{input: "https://app.example.com/path?q=1", want: "https://app.example.com"},
		{input: "https://app.example.com:8443/ingress", want: "https://app.example.com:8443"},
	} {
		got, ok := normalizeIngressDomain(test.input)
		if !ok || got != test.want {
			t.Fatalf("normalizeIngressDomain(%q)=(%q,%t) want %q", test.input, got, ok, test.want)
		}
	}
	for _, input := range []string{"", "   ", "https://", "ftp://app.example.com", "/app.example.com"} {
		if _, ok := normalizeIngressDomain(input); ok {
			t.Fatalf("normalizeIngressDomain(%q) was accepted", input)
		}
	}
}

func TestAppUIPublishesHTTPBackendOffersAfterDeployAndStop(t *testing.T) {
	t.Parallel()
	offers := &recordingHTTPBackendOffers{}
	controller := newUIControllerWithOptions(t, uiControllerOptions{httpOffers: offers})
	created := httptest.NewRecorder()
	controller.ServeHTTP(created, uiJSONRequest(http.MethodPost, "/api/apps", `{"id":"hubproxy","agent_id":"agent-1","compose":"services:\n  hubproxy:\n    image: registry.example.test/hubproxy:latest\n    ports:\n      - \"5000:5000\"\n"}`))
	if created.Code != http.StatusOK || len(offers.offers) == 0 {
		t.Fatalf("deploy status=%d offers=%#v body=%s", created.Code, offers.offers, created.Body.String())
	}
	last := offers.offers[len(offers.offers)-1]
	if len(last) != 1 || last[0].ResourceID != "hubproxy" || last[0].AgentID != "agent-1" || last[0].Port != 5000 || last[0].DisplayName != "hubproxy" || !last[0].Available {
		t.Fatalf("deploy catalog=%#v", last)
	}

	stopped := httptest.NewRecorder()
	controller.ServeHTTP(stopped, uiJSONRequest(http.MethodPost, "/api/apps/hubproxy/stop", `{}`))
	if stopped.Code != http.StatusOK {
		t.Fatalf("stop status=%d body=%s", stopped.Code, stopped.Body.String())
	}
	stoppedOffers := offers.offers[len(offers.offers)-1]
	if len(stoppedOffers) != 1 || stoppedOffers[0].Available {
		t.Fatalf("stopped catalog=%#v", stoppedOffers)
	}
}

func TestAppUIPublishesHTTPBackendOffersAvailableWhenRuntimeOverlayIsMissing(t *testing.T) {
	t.Parallel()
	offers := &recordingHTTPBackendOffers{}
	controller := newUIControllerWithOptions(t, uiControllerOptions{
		httpOffers: offers,
		config:     `{"apps":[{"id":"hubproxy","agent_id":"agent-1","compose":"services:\n  hubproxy:\n    image: registry.example.test/hubproxy:latest\n    ports:\n      - \"5000:5000\"\n","generation":"generation-1"}]}`,
	})
	if len(controller.Apps()) != 1 || controller.appIsRunning("hubproxy") != true {
		t.Fatalf("seeded app should project running without overlay: apps=%#v", controller.Apps())
	}
	listed := httptest.NewRecorder()
	controller.ServeHTTP(listed, uiRequest(http.MethodGet, "/api/apps?agent_id=agent-1", ""))
	if listed.Code != http.StatusOK || len(offers.offers) == 0 {
		t.Fatalf("list status=%d offers=%#v body=%s", listed.Code, offers.offers, listed.Body.String())
	}
	last := offers.offers[len(offers.offers)-1]
	if len(last) != 1 || last[0].ResourceID != "hubproxy" || last[0].Port != 5000 || !last[0].Available {
		t.Fatalf("missing overlay catalog=%#v", last)
	}
}

func TestAppUIDetailReportsIndependentHTTPRuleReadFailure(t *testing.T) {
	t.Parallel()
	handle := &recordingHTTPRuleCreate{listErr: errors.New("host failed at C:/private/fixture-value " + ErrTypedHandlesUnavailable.Error())}
	controller := newUIControllerWithOptions(t, uiControllerOptions{httpRule: handle})
	created := httptest.NewRecorder()
	controller.ServeHTTP(created, uiJSONRequest(http.MethodPost, "/api/apps", `{"id":"media","agent_id":"agent-1","compose":"services:\n  web:\n    image: nginx:1.27\n    ports:\n      - \"8080:80\"\n"}`))
	if created.Code != http.StatusOK {
		t.Fatalf("seed app status=%d body=%s", created.Code, created.Body.String())
	}
	for _, path := range []string{"/api/apps/media", "/api/apps?agent_id=agent-1"} {
		rec := httptest.NewRecorder()
		controller.ServeHTTP(rec, uiRequest(http.MethodGet, path, ""))
		var payload appAPIResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
			t.Fatal(err)
		}
		view := payload.App
		if view == nil && len(payload.Apps) == 1 {
			view = &payload.Apps[0]
			if payload.Error == "" {
				t.Fatal("partial list omitted its error")
			}
		}
		wantCompose := strings.Contains(path, "/api/apps/media")
		if rec.Code != http.StatusOK || view == nil || view.ID != "media" || view.RulesError == "" || (view.Compose != "") != wantCompose || len(view.Ports) != 1 {
			t.Fatalf("independent rule error lost useful app data: status=%d body=%s", rec.Code, rec.Body.String())
		}
		for _, forbidden := range []string{"fixture-value", "C:/private", ErrTypedHandlesUnavailable.Error()} {
			if strings.Contains(rec.Body.String(), forbidden) {
				t.Fatalf("rule read failure leaked %q", forbidden)
			}
		}
	}
}

func TestAppUIHTTPRuleListFailureDoesNotRecordLocalSuccess(t *testing.T) {
	t.Parallel()
	handle := &recordingHTTPRuleCreate{listErr: errors.New("host list rejected fixture-value")}
	controller := newUIControllerWithOptions(t, uiControllerOptions{httpRule: handle})
	created := httptest.NewRecorder()
	controller.ServeHTTP(created, uiJSONRequest(http.MethodPost, "/api/apps", `{"id":"media","agent_id":"agent-1","compose":"services:\n  web:\n    image: nginx:1.27\n    ports:\n      - \"8080:80\"\n"}`))
	if created.Code != http.StatusOK {
		t.Fatalf("create status=%d body=%s", created.Code, created.Body.String())
	}
	rule := httptest.NewRecorder()
	controller.ServeHTTP(rule, uiJSONRequest(http.MethodPost, "/api/apps/media/http-rule", `{"domain":"https://app.example.com","port":8080}`))
	if rule.Code != http.StatusBadGateway {
		t.Fatalf("http-rule list status=%d body=%s", rule.Code, rule.Body.String())
	}
	if len(handle.specs) != 1 {
		t.Fatalf("list failure skipped create: %#v", handle.specs)
	}
	if !strings.Contains(rule.Body.String(), "HTTP 规则列表对账失败") || strings.Contains(rule.Body.String(), "fixture-value") || strings.Contains(rule.Body.String(), `"domain":"https://app.example.com"`) {
		t.Fatalf("list failure is not independent and safe: %s", rule.Body.String())
	}
}

func TestAppUIHTTPRuleFailureNamesStageWithoutLeakingCause(t *testing.T) {
	t.Parallel()
	handle := &recordingHTTPRuleCreate{err: errors.New("upstream rejected fixture-value")}
	controller := newUIControllerWithOptions(t, uiControllerOptions{httpRule: handle})
	created := httptest.NewRecorder()
	controller.ServeHTTP(created, uiJSONRequest(http.MethodPost, "/api/apps", `{"id":"media","agent_id":"agent-1","compose":"services:\n  web:\n    image: nginx:1.27\n    ports:\n      - \"8080:80\"\n"}`))
	if created.Code != http.StatusOK {
		t.Fatalf("create status=%d body=%s", created.Code, created.Body.String())
	}

	rule := httptest.NewRecorder()
	controller.ServeHTTP(rule, uiJSONRequest(http.MethodPost, "/api/apps/media/http-rule", `{"domain":"https://app.example.com","port":8080}`))
	if rule.Code != http.StatusInternalServerError {
		t.Fatalf("http-rule status=%d body=%s", rule.Code, rule.Body.String())
	}
	if !strings.Contains(rule.Body.String(), "HTTP 规则创建失败") || strings.Contains(rule.Body.String(), ErrOperationFailed.Error()) || strings.Contains(rule.Body.String(), "fixture-value") {
		t.Fatalf("http-rule response is not actionable and safe: %s", rule.Body.String())
	}
}

func TestAppUIDoesNotCreateHTTPRuleWithoutPortOrDomain(t *testing.T) {
	t.Parallel()
	handle := &recordingHTTPRuleCreate{}
	controller := newUIControllerWithOptions(t, uiControllerOptions{httpRule: handle})
	seeded := httptest.NewRecorder()
	controller.ServeHTTP(seeded, uiJSONRequest(http.MethodPost, "/api/apps", `{"id":"media","agent_id":"agent-1","compose":"services:\n  web:\n    image: nginx:1.27\n    ports:\n      - \"8080:80\"\n"}`))
	if seeded.Code != http.StatusOK {
		t.Fatalf("seed status=%d body=%s", seeded.Code, seeded.Body.String())
	}
	created := httptest.NewRecorder()
	controller.ServeHTTP(created, uiJSONRequest(http.MethodPost, "/api/apps/media/http-rule", `{"domain":"kept.example.com","port":8080}`))
	if created.Code != http.StatusOK || len(handle.rules) != 1 {
		t.Fatalf("seed rule status=%d rules=%#v body=%s", created.Code, handle.rules, created.Body.String())
	}
	existing := append([]HostHTTPRule(nil), handle.rules...)
	apps := controller.Apps()

	emptyDomain := httptest.NewRecorder()
	controller.ServeHTTP(emptyDomain, uiJSONRequest(http.MethodPost, "/api/apps/media/http-rule", `{"domain":"","port":8080}`))
	if emptyDomain.Code != http.StatusBadRequest || !strings.Contains(emptyDomain.Body.String(), ErrEmptyIngressDomain.Error()) {
		t.Fatalf("empty domain status=%d body=%s", emptyDomain.Code, emptyDomain.Body.String())
	}

	worker := httptest.NewRecorder()
	controller.ServeHTTP(worker, uiJSONRequest(http.MethodPost, "/api/apps", `{"id":"worker","agent_id":"agent-1","compose":"services:\n  job:\n    image: batch:latest\n"}`))
	if worker.Code != http.StatusOK {
		t.Fatalf("worker status=%d body=%s", worker.Code, worker.Body.String())
	}
	apps = controller.Apps()
	noPort := httptest.NewRecorder()
	controller.ServeHTTP(noPort, uiJSONRequest(http.MethodPost, "/api/apps/worker/http-rule", `{"domain":"app.example.com","port":8080}`))
	if noPort.Code != http.StatusBadRequest || !strings.Contains(noPort.Body.String(), ErrNoPublishedPort.Error()) {
		t.Fatalf("no-port status=%d body=%s", noPort.Code, noPort.Body.String())
	}

	if len(handle.specs) != 1 {
		t.Fatalf("denied creates still invoked host: %#v", handle.specs)
	}
	if len(handle.rules) != 1 || handle.rules[0] != existing[0] {
		t.Fatalf("denied creates changed rules: %#v", handle.rules)
	}
	got := controller.Apps()
	if len(got) != len(apps) || got[0].ID != apps[0].ID || got[0].Image != apps[0].Image || got[0].Compose != apps[0].Compose || got[1].ID != "worker" || got[1].Image != apps[1].Image {
		t.Fatalf("denied creates mutated apps=%#v want=%#v", got, apps)
	}
}

func TestAppUIPageOffersGroupHTTPIngressOnPublishedPorts(t *testing.T) {
	t.Parallel()
	page := httptest.NewRecorder()
	newUIController(t).ServeHTTP(page, uiRequest(http.MethodGet, "/", ""))
	html := page.Body.String()
	script := serveAppJSBundle(t, newUIController(t))
	if !strings.Contains(html, "入口域名") {
		t.Fatalf("page missing group HTTP ingress copy: %s", html)
	}
	if strings.Contains(html, `name="domain"`) && strings.Contains(html, `id="create-form"`) {
		t.Fatal("create form still requires an ingress domain")
	}
	for _, token := range []string{
		"入口域名",
		"无发布端口",
		"没有发布端口，暂不能添加入口",
		`"http-rule"`,
		`"http-rule-delete"`,
		`name = "domain"`,
		`name = "port"`,
		"app.rules",
		"http-rules",
		"已取消，规则未更改",
		"app-actions-primary",
		"app-actions-secondary",
		"app-actions-danger",
		`isPrimary ? "ui-btn ui-btn--sm" : "ui-btn ui-btn--secondary ui-btn--sm"`,
	} {
		if !strings.Contains(script, token) {
			t.Fatalf("app.js missing %q", token)
		}
	}
	if strings.Contains(script, "挂 HTTP") {
		t.Fatal("HTTP create is still hidden behind a 挂 HTTP toggle")
	}
}

func TestAppUIRejectsMissingActor(t *testing.T) {
	t.Parallel()
	handle := &recordingDiskCleanup{
		preview: DiskCleanupReport{Accepted: true, Preview: true, Empty: false, Images: "untagged: nginx:old"},
		apply:   DiskCleanupReport{Accepted: true, Images: "Deleted Images:\nuntagged: nginx:old"},
	}
	controller := newUIControllerWithOptions(t, uiControllerOptions{diskCleanup: handle})
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/apps", nil)
	controller.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	engine := httptest.NewRecorder()
	controller.ServeHTTP(engine, httptest.NewRequest(http.MethodGet, "/api/engine?agent_id=agent-1", nil))
	if engine.Code != http.StatusForbidden {
		t.Fatalf("engine status=%d body=%s", engine.Code, engine.Body.String())
	}
	preview := httptest.NewRecorder()
	controller.ServeHTTP(preview, httptest.NewRequest(http.MethodGet, "/api/disk-cleanup?agent_id=agent-1", nil))
	if preview.Code != http.StatusForbidden || !strings.Contains(preview.Body.String(), ErrUnauthorized.Error()) {
		t.Fatalf("disk-cleanup preview missing actor status=%d body=%s", preview.Code, preview.Body.String())
	}
	cleanup := httptest.NewRecorder()
	controller.ServeHTTP(cleanup, httptest.NewRequest(http.MethodPost, "/api/disk-cleanup", strings.NewReader(`{"agent_id":"agent-1","confirm":true}`)))
	if cleanup.Code != http.StatusForbidden || !strings.Contains(cleanup.Body.String(), ErrUnauthorized.Error()) {
		t.Fatalf("disk-cleanup status=%d body=%s", cleanup.Code, cleanup.Body.String())
	}
	if strings.Contains(preview.Body.String(), diskCleanupUnavailableMessage) || strings.Contains(cleanup.Body.String(), "清理节点磁盘失败") {
		t.Fatalf("missing actor reused another disk-cleanup public error: preview=%s apply=%s", preview.Body.String(), cleanup.Body.String())
	}
	assertDiskCleanupHandleIdle(t, handle)
}

func TestAppUIDiskCleanupPreviewConfirmAndUnconfirmedNoOp(t *testing.T) {
	t.Parallel()
	assertDetailWorkspacePage(t)
	handle := &recordingDiskCleanup{
		preview: DiskCleanupReport{
			Accepted: true, Preview: true, Empty: false,
			Status: "success", ImagesStatus: "success", BuilderCacheStatus: "success",
			Images: "untagged: nginx:old", BuilderCache: "Total: 4MB",
		},
		apply: DiskCleanupReport{
			Accepted: true, Preview: false, Empty: false,
			Status: "success", ImagesStatus: "success", BuilderCacheStatus: "success",
			Images: "Deleted Images:\nuntagged: nginx:old", BuilderCache: "Total: 4MB",
		},
	}
	controller := newUIControllerWithOptions(t, uiControllerOptions{diskCleanup: handle})

	missing := httptest.NewRecorder()
	controller.ServeHTTP(missing, httptest.NewRequest(http.MethodPost, "/api/disk-cleanup", strings.NewReader(`{"agent_id":"agent-1","confirm":true}`)))
	if missing.Code != http.StatusForbidden {
		t.Fatalf("missing actor status=%d body=%s", missing.Code, missing.Body.String())
	}

	preview := httptest.NewRecorder()
	controller.ServeHTTP(preview, uiRequest(http.MethodGet, "/api/disk-cleanup?agent_id=agent-1", ""))
	if preview.Code != http.StatusOK || !strings.Contains(preview.Body.String(), `"preview":true`) || !strings.Contains(preview.Body.String(), "untagged: nginx:old") {
		t.Fatalf("preview status=%d body=%s", preview.Code, preview.Body.String())
	}

	canceled := httptest.NewRecorder()
	controller.ServeHTTP(canceled, uiJSONRequest(http.MethodPost, "/api/disk-cleanup", `{"agent_id":"agent-1"}`))
	if canceled.Code != http.StatusOK || !strings.Contains(canceled.Body.String(), `"unchanged":true`) {
		t.Fatalf("unconfirmed status=%d body=%s", canceled.Code, canceled.Body.String())
	}

	applied := httptest.NewRecorder()
	controller.ServeHTTP(applied, uiJSONRequest(http.MethodPost, "/api/disk-cleanup", `{"agent_id":"agent-1","confirm":true}`))
	if applied.Code != http.StatusOK || !strings.Contains(applied.Body.String(), "Deleted Images") || strings.Contains(applied.Body.String(), `"unchanged":true`) {
		t.Fatalf("confirmed status=%d body=%s", applied.Code, applied.Body.String())
	}
	for _, want := range []string{`"status":"success"`, `"images_status":"success"`, `"builder_cache_status":"success"`} {
		if !strings.Contains(applied.Body.String(), want) {
			t.Fatalf("confirmed missing %s: %s", want, applied.Body.String())
		}
	}

	handle.mu.Lock()
	defer handle.mu.Unlock()
	if len(handle.previews) != 1 || handle.previews[0] != "agent-1" {
		t.Fatalf("previews=%#v", handle.previews)
	}
	if len(handle.applies) != 2 || handle.applies[0] != false || handle.applies[1] != true {
		t.Fatalf("applies=%#v", handle.applies)
	}
	if strings.Contains(preview.Body.String(), "-v") || strings.Contains(preview.Body.String(), "--volumes") || strings.Contains(preview.Body.String(), "volume prune") {
		t.Fatalf("preview leaked volume deletion: %s", preview.Body.String())
	}
}

func TestAppUIDiskCleanupPreviewConfirmAndUnconfirmedNoOpEligibility(t *testing.T) {
	t.Parallel()
	generic := "清理节点磁盘失败，请检查目标 Agent 的 Docker 状态"
	sdkText := ErrTypedHandlesUnavailable.Error()

	t.Run("empty-agent-id", func(t *testing.T) {
		t.Parallel()
		handle := &recordingDiskCleanup{apply: DiskCleanupReport{Accepted: true, Images: "Deleted Images"}}
		controller := newUIControllerWithOptions(t, uiControllerOptions{diskCleanup: handle})
		get := httptest.NewRecorder()
		controller.ServeHTTP(get, uiRequest(http.MethodGet, "/api/disk-cleanup", ""))
		post := httptest.NewRecorder()
		controller.ServeHTTP(post, uiJSONRequest(http.MethodPost, "/api/disk-cleanup", `{"confirm":true}`))
		for _, rec := range []*httptest.ResponseRecorder{get, post} {
			if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), diskCleanupAgentIDRequiredError) {
				t.Fatalf("empty agent_id status=%d body=%s", rec.Code, rec.Body.String())
			}
			if strings.Contains(rec.Body.String(), diskCleanupAgentIDInvalidError) || strings.Contains(rec.Body.String(), generic) {
				t.Fatalf("empty agent_id reused another public error: %s", rec.Body.String())
			}
		}
		assertDiskCleanupHandleIdle(t, handle)
	})

	t.Run("invalid-agent-id", func(t *testing.T) {
		t.Parallel()
		handle := &recordingDiskCleanup{apply: DiskCleanupReport{Accepted: true, Images: "Deleted Images"}}
		controller := newUIControllerWithOptions(t, uiControllerOptions{diskCleanup: handle})
		invalidID := strings.Repeat("a", 129)
		get := httptest.NewRecorder()
		controller.ServeHTTP(get, uiRequest(http.MethodGet, "/api/disk-cleanup?agent_id="+invalidID, ""))
		post := httptest.NewRecorder()
		controller.ServeHTTP(post, uiJSONRequest(http.MethodPost, "/api/disk-cleanup", `{"agent_id":"`+invalidID+`","confirm":true}`))
		for _, rec := range []*httptest.ResponseRecorder{get, post} {
			if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), diskCleanupAgentIDInvalidError) {
				t.Fatalf("invalid agent_id status=%d body=%s", rec.Code, rec.Body.String())
			}
			if strings.Contains(rec.Body.String(), diskCleanupAgentIDRequiredError) || strings.Contains(rec.Body.String(), generic) {
				t.Fatalf("invalid agent_id reused another public error: %s", rec.Body.String())
			}
		}
		assertDiskCleanupHandleIdle(t, handle)
	})

	t.Run("offline", func(t *testing.T) {
		t.Parallel()
		handle := &recordingDiskCleanup{apply: DiskCleanupReport{Accepted: true, Images: "Deleted Images"}}
		catalog := NewReportedEngineCatalog()
		catalog.Replace(AgentEngineReport{AgentID: "agent-1", Online: false, Installed: true, Version: "27.1.1"})
		controller := newUIControllerWithOptions(t, uiControllerOptions{source: catalog, diskCleanup: handle})
		rec := httptest.NewRecorder()
		controller.ServeHTTP(rec, uiJSONRequest(http.MethodPost, "/api/disk-cleanup", `{"agent_id":"agent-1","confirm":true}`))
		if rec.Code != http.StatusConflict || !strings.Contains(rec.Body.String(), ErrAgentOffline.Error()) {
			t.Fatalf("offline status=%d body=%s", rec.Code, rec.Body.String())
		}
		if strings.Contains(rec.Body.String(), generic) || strings.Contains(rec.Body.String(), ErrEngineNotReady.Error()) {
			t.Fatalf("offline reused another public error: %s", rec.Body.String())
		}
		assertDiskCleanupHandleIdle(t, handle)
	})

	t.Run("engine-not-ready", func(t *testing.T) {
		t.Parallel()
		handle := &recordingDiskCleanup{apply: DiskCleanupReport{Accepted: true, Images: "Deleted Images"}}
		catalog := NewReportedEngineCatalog()
		catalog.Replace(AgentEngineReport{AgentID: "agent-1", Online: true, Installed: false})
		controller := newUIControllerWithOptions(t, uiControllerOptions{source: catalog, diskCleanup: handle})
		rec := httptest.NewRecorder()
		controller.ServeHTTP(rec, uiJSONRequest(http.MethodPost, "/api/disk-cleanup", `{"agent_id":"agent-1","confirm":true}`))
		if rec.Code != http.StatusServiceUnavailable || !strings.Contains(rec.Body.String(), ErrEngineNotReady.Error()) {
			t.Fatalf("engine-not-ready status=%d body=%s", rec.Code, rec.Body.String())
		}
		if strings.Contains(rec.Body.String(), generic) || strings.Contains(rec.Body.String(), ErrAgentOffline.Error()) {
			t.Fatalf("engine-not-ready reused another public error: %s", rec.Body.String())
		}
		assertDiskCleanupHandleIdle(t, handle)
	})

	t.Run("typed-handle-unavailable", func(t *testing.T) {
		t.Parallel()
		controller := newUIControllerWithOptions(t, uiControllerOptions{})
		rec := httptest.NewRecorder()
		controller.ServeHTTP(rec, uiJSONRequest(http.MethodPost, "/api/disk-cleanup", `{"agent_id":"agent-1","confirm":true}`))
		if rec.Code != http.StatusServiceUnavailable || !strings.Contains(rec.Body.String(), diskCleanupUnavailableMessage) {
			t.Fatalf("typed-handle unavailable status=%d body=%s", rec.Code, rec.Body.String())
		}
		if strings.Contains(rec.Body.String(), sdkText) || strings.Contains(rec.Body.String(), generic) || strings.Contains(rec.Body.String(), ErrEngineNotReady.Error()) {
			t.Fatalf("typed-handle unavailable reused another public error: %s", rec.Body.String())
		}
		if strings.Contains(rec.Body.String(), diskCleanupDockerUnavailableMessage) || strings.Contains(rec.Body.String(), diskCleanupReadonlyStatsMessage) {
			t.Fatalf("typed-handle unavailable reused a df-failure public error: %s", rec.Body.String())
		}
	})

	t.Run("preview-docker-unavailable", func(t *testing.T) {
		t.Parallel()
		handle := &recordingDiskCleanup{
			preview: DiskCleanupReport{
				Accepted: true, Preview: true, Empty: false,
				Status: diskCleanupStatusFailed, FailureKind: diskCleanupFailureDockerUnavailable,
				Images: "Cannot connect to the Docker daemon", ImagesStatus: diskCleanupStatusFailed,
				BuilderCache: "Cannot connect to the Docker daemon", BuilderCacheStatus: diskCleanupStatusFailed,
			},
		}
		controller := newUIControllerWithOptions(t, uiControllerOptions{diskCleanup: handle})
		rec := httptest.NewRecorder()
		controller.ServeHTTP(rec, uiRequest(http.MethodGet, "/api/disk-cleanup?agent_id=agent-1", ""))
		body := rec.Body.String()
		if rec.Code != http.StatusOK || !strings.Contains(body, `"failure_kind":"docker-unavailable"`) {
			t.Fatalf("docker-unavailable preview status=%d body=%s", rec.Code, body)
		}
		if strings.Contains(body, diskCleanupUnavailableMessage) || strings.Contains(body, diskCleanupReadonlyStatsMessage) {
			t.Fatalf("docker-unavailable reused another public error: %s", body)
		}
		if diskCleanupFailurePublicMessage(diskCleanupFailureDockerUnavailable) == diskCleanupUnavailableMessage {
			t.Fatal("docker-unavailable public message collided with typed-handle loss")
		}
	})

	t.Run("preview-readonly-stats", func(t *testing.T) {
		t.Parallel()
		handle := &recordingDiskCleanup{
			preview: DiskCleanupReport{
				Accepted: true, Preview: true, Empty: false,
				Status: diskCleanupStatusFailed, FailureKind: diskCleanupFailureReadonlyStats,
				Images: "permission denied", ImagesStatus: diskCleanupStatusFailed,
				BuilderCache: "permission denied", BuilderCacheStatus: diskCleanupStatusFailed,
			},
		}
		controller := newUIControllerWithOptions(t, uiControllerOptions{diskCleanup: handle})
		rec := httptest.NewRecorder()
		controller.ServeHTTP(rec, uiRequest(http.MethodGet, "/api/disk-cleanup?agent_id=agent-1", ""))
		body := rec.Body.String()
		if rec.Code != http.StatusOK || !strings.Contains(body, `"failure_kind":"readonly-stats"`) {
			t.Fatalf("readonly-stats preview status=%d body=%s", rec.Code, body)
		}
		if strings.Contains(body, diskCleanupUnavailableMessage) || strings.Contains(body, diskCleanupDockerUnavailableMessage) {
			t.Fatalf("readonly-stats reused another public error: %s", body)
		}
		if diskCleanupFailurePublicMessage(diskCleanupFailureReadonlyStats) == diskCleanupFailurePublicMessage(diskCleanupFailureDockerUnavailable) {
			t.Fatal("readonly-stats public message collided with docker-unavailable")
		}
	})

	t.Run("empty-preview", func(t *testing.T) {
		t.Parallel()
		handle := &recordingDiskCleanup{
			preview: DiskCleanupReport{Accepted: true, Preview: true, Empty: true, Status: "success", ImagesStatus: "success", BuilderCacheStatus: "success"},
			apply:   DiskCleanupReport{Accepted: true, Images: "Deleted Images"},
		}
		controller := newUIControllerWithOptions(t, uiControllerOptions{diskCleanup: handle})
		preview := httptest.NewRecorder()
		controller.ServeHTTP(preview, uiRequest(http.MethodGet, "/api/disk-cleanup?agent_id=agent-1", ""))
		if preview.Code != http.StatusOK || !strings.Contains(preview.Body.String(), `"empty":true`) || !strings.Contains(preview.Body.String(), `"preview":true`) {
			t.Fatalf("empty preview status=%d body=%s", preview.Code, preview.Body.String())
		}
		handle.mu.Lock()
		defer handle.mu.Unlock()
		if len(handle.previews) != 1 || len(handle.applies) != 0 {
			t.Fatalf("empty preview mutated disk: previews=%#v applies=%#v", handle.previews, handle.applies)
		}
	})

	t.Run("partial-status", func(t *testing.T) {
		t.Parallel()
		handle := &recordingDiskCleanup{
			preview: DiskCleanupReport{Accepted: true, Preview: true, Empty: false, Status: "success"},
			apply: DiskCleanupReport{
				Accepted: true, Preview: false, Empty: false,
				Status: "partial", Images: "permission denied", ImagesStatus: "failed",
				BuilderCache: "Total: 4MB", BuilderCacheStatus: "success",
			},
		}
		controller := newUIControllerWithOptions(t, uiControllerOptions{diskCleanup: handle})
		applied := httptest.NewRecorder()
		controller.ServeHTTP(applied, uiJSONRequest(http.MethodPost, "/api/disk-cleanup", `{"agent_id":"agent-1","confirm":true}`))
		body := applied.Body.String()
		if applied.Code != http.StatusOK {
			t.Fatalf("partial status=%d body=%s", applied.Code, body)
		}
		for _, want := range []string{`"status":"partial"`, `"images_status":"failed"`, `"builder_cache_status":"success"`, "permission denied", "Total: 4MB"} {
			if !strings.Contains(body, want) {
				t.Fatalf("partial missing %s: %s", want, body)
			}
		}
	})

	t.Run("public-errors-are-distinct", func(t *testing.T) {
		want := []string{
			diskCleanupAgentIDRequiredError,
			diskCleanupAgentIDInvalidError,
			ErrUnauthorized.Error(),
			ErrAgentOffline.Error(),
			ErrEngineNotReady.Error(),
			diskCleanupUnavailableMessage,
			diskCleanupDockerUnavailableMessage,
			diskCleanupReadonlyStatsMessage,
		}
		seen := map[string]string{}
		for _, msg := range want {
			if other, ok := seen[msg]; ok {
				t.Fatalf("public errors collide: %q also used by %s", msg, other)
			}
			seen[msg] = msg
		}
		if generic == diskCleanupUnavailableMessage {
			t.Fatal("typed-handle unavailable reused the generic disk-cleanup failure")
		}
		if diskCleanupDockerUnavailableMessage == diskCleanupUnavailableMessage || diskCleanupReadonlyStatsMessage == diskCleanupUnavailableMessage {
			t.Fatal("preview df failures reused diskCleanupUnavailableMessage")
		}
	})
}

func TestAppUIInstallGuideBlocksDeployUntilEngineReady(t *testing.T) {
	t.Parallel()
	catalog := NewReportedEngineCatalog()
	if err := catalog.Consume([]byte(`{"id":"agent-1","online":true,"engine":{"installed":false}}`)); err != nil {
		t.Fatal(err)
	}
	controller := newUIControllerWithSource(t, catalog, `{"apps":[],"registry_mirror":"https://mirror.example"}`)
	compose := `{"id":"media","agent_id":"agent-1","compose":"services:\n  web:\n    image: nginx:1.27\n"}`

	unready := httptest.NewRecorder()
	controller.ServeHTTP(unready, uiRequest(http.MethodGet, "/api/engine?agent_id=agent-1", ""))
	if unready.Code != http.StatusOK || !strings.Contains(unready.Body.String(), `"ready":false`) || !strings.Contains(unready.Body.String(), OfficialInstallScript) || !strings.Contains(unready.Body.String(), "registry-mirrors") {
		t.Fatalf("unready engine status=%d body=%s", unready.Code, unready.Body.String())
	}
	if strings.Contains(unready.Body.String(), `"ready":true`) {
		t.Fatalf("unready engine projected ready: %s", unready.Body.String())
	}

	denied := httptest.NewRecorder()
	controller.ServeHTTP(denied, uiJSONRequest(http.MethodPost, "/api/apps", compose))
	if denied.Code != http.StatusServiceUnavailable || !strings.Contains(denied.Body.String(), ErrEngineNotReady.Error()) {
		t.Fatalf("unready deploy status=%d body=%s", denied.Code, denied.Body.String())
	}
	if len(controller.Apps()) != 0 {
		t.Fatalf("unready deploy mutated apps: %#v", controller.Apps())
	}

	catalog.Replace(AgentEngineReport{AgentID: "agent-1", Online: true, Installed: true, Version: "27.1.1"})
	ready := httptest.NewRecorder()
	controller.ServeHTTP(ready, uiRequest(http.MethodGet, "/api/engine?agent_id=agent-1", ""))
	if ready.Code != http.StatusOK || !strings.Contains(ready.Body.String(), `"ready":true`) || !strings.Contains(ready.Body.String(), `"version":"27.1.1"`) || strings.Contains(ready.Body.String(), OfficialInstallScript) {
		t.Fatalf("ready engine status=%d body=%s", ready.Code, ready.Body.String())
	}

	created := httptest.NewRecorder()
	controller.ServeHTTP(created, uiJSONRequest(http.MethodPost, "/api/apps", compose))
	if created.Code != http.StatusOK || !strings.Contains(created.Body.String(), `"id":"media"`) {
		t.Fatalf("ready deploy status=%d body=%s", created.Code, created.Body.String())
	}
	if len(controller.Apps()) != 1 || controller.Apps()[0].AgentID != "agent-1" {
		t.Fatalf("ready deploy apps=%#v", controller.Apps())
	}
}

func TestAppUIEngineReportFailureReturnsDetectionFailureWithoutSDKText(t *testing.T) {
	t.Parallel()
	sdkText := ErrTypedHandlesUnavailable.Error()
	cases := []struct {
		name   string
		source AgentEngineSource
	}{
		{
			name: "typed-handles-unavailable",
			source: AgentEngineSourceFunc(func(context.Context, string) (AgentEngineReport, error) {
				return AgentEngineReport{}, ErrTypedHandlesUnavailable
			}),
		},
		{
			name: "generic-probe-error",
			source: AgentEngineSourceFunc(func(context.Context, string) (AgentEngineReport, error) {
				return AgentEngineReport{}, errors.New("engine probe failed")
			}),
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			controller := newUIControllerWithSource(t, tc.source, `{"apps":[]}`)
			engine := httptest.NewRecorder()
			controller.ServeHTTP(engine, uiRequest(http.MethodGet, "/api/engine?agent_id=agent-1", ""))
			body := engine.Body.String()
			if engine.Code != http.StatusOK || !strings.Contains(body, `"ready":false`) || !strings.Contains(body, `"state":"detection-failed"`) {
				t.Fatalf("probe failure engine status=%d body=%s", engine.Code, body)
			}
			if strings.Contains(body, `"ready":true`) || strings.Contains(body, sdkText) || strings.Contains(body, OfficialInstallScript) {
				t.Fatalf("probe failure leaked readiness, SDK text, or install command: %s", body)
			}

			denied := httptest.NewRecorder()
			controller.ServeHTTP(denied, uiJSONRequest(http.MethodPost, "/api/apps", `{"id":"media","agent_id":"agent-1","compose":"services:\n  web:\n    image: nginx:1.27\n"}`))
			if denied.Code == http.StatusOK || strings.Contains(denied.Body.String(), sdkText) {
				t.Fatalf("probe failure deploy status=%d body=%s", denied.Code, denied.Body.String())
			}
			if len(controller.Apps()) != 0 {
				t.Fatalf("probe failure deploy mutated apps: %#v", controller.Apps())
			}
		})
	}
}

func TestAppUIEngineStatesRequirePositiveInstallationEvidence(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name   string
		report AgentEngineReport
		state  string
		guide  bool
	}{
		{"ready", AgentEngineReport{AgentID: "agent-1", Online: true, Installed: true, Version: "27.1.1"}, "ready", false},
		{"missing", AgentEngineReport{AgentID: "agent-1", Online: true}, "missing", true},
		{"offline-stale-installed", AgentEngineReport{AgentID: "agent-1", Online: false, Installed: true}, "report-offline", false},
		{"offline-missing", AgentEngineReport{AgentID: "agent-1", Online: false}, "report-offline", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			controller := newUIControllerWithSource(t, AgentEngineSourceFunc(func(context.Context, string) (AgentEngineReport, error) {
				return tc.report, nil
			}), `{"apps":[]}`)
			rec := httptest.NewRecorder()
			controller.ServeHTTP(rec, uiRequest(http.MethodGet, "/api/engine?agent_id=agent-1", ""))
			var payload appAPIResponse
			if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
				t.Fatal(err)
			}
			if rec.Code != http.StatusOK || payload.Engine == nil || payload.Engine.State != tc.state {
				t.Fatalf("state status=%d body=%s", rec.Code, rec.Body.String())
			}
			if (payload.Engine.Command != nil) != tc.guide {
				t.Fatalf("installation evidence mismatch: %s", rec.Body.String())
			}
		})
	}
}

func TestAppUIUnavailableDoesNotLeakSDKTextOrInstallCommand(t *testing.T) {
	t.Parallel()
	controller, err := NewController(ControllerConfig{
		PackageDigest: "package", ArtifactDigest: "artifact",
		UIEngineSource: AgentEngineSourceFunc(func(context.Context, string) (AgentEngineReport, error) {
			return AgentEngineReport{}, ErrTypedHandlesUnavailable
		}),
	})
	if err != nil {
		t.Fatal(err)
	}
	engine := httptest.NewRecorder()
	controller.ServeHTTP(engine, uiRequest(http.MethodGet, "/api/engine?agent_id=agent-1", ""))
	body := engine.Body.String()
	if engine.Code != http.StatusServiceUnavailable || !strings.Contains(body, appUnavailableMessage) {
		t.Fatalf("uiReady engine status=%d body=%s", engine.Code, body)
	}
	if strings.Contains(body, ErrTypedHandlesUnavailable.Error()) || strings.Contains(body, OfficialInstallScript) {
		t.Fatalf("uiReady engine leaked SDK text or install command: %s", body)
	}
	apps := httptest.NewRecorder()
	controller.ServeHTTP(apps, uiRequest(http.MethodGet, "/api/apps?agent_id=agent-1", ""))
	if apps.Code != http.StatusServiceUnavailable || strings.Contains(apps.Body.String(), ErrTypedHandlesUnavailable.Error()) {
		t.Fatalf("uiReady apps status=%d body=%s", apps.Code, apps.Body.String())
	}
}

func TestAppUIRejectsSameAppIDOnAnotherAgent(t *testing.T) {
	t.Parallel()
	catalog := NewReportedEngineCatalog()
	catalog.Replace(AgentEngineReport{AgentID: "agent-1", Online: true, Installed: true, Version: "27.1.1"})
	catalog.Replace(AgentEngineReport{AgentID: "agent-2", Online: true, Installed: true, Version: "27.1.1"})
	controller := newUIControllerWithSource(t, catalog, `{"apps":[]}`)
	created := httptest.NewRecorder()
	controller.ServeHTTP(created, uiJSONRequest(http.MethodPost, "/api/apps", `{"id":"media","agent_id":"agent-1","compose":"services:\n  web:\n    image: nginx:1.27\n"}`))
	if created.Code != http.StatusOK || !strings.Contains(created.Body.String(), `"agent_id":"agent-1"`) {
		t.Fatalf("create status=%d body=%s", created.Code, created.Body.String())
	}

	stolen := httptest.NewRecorder()
	controller.ServeHTTP(stolen, uiJSONRequest(http.MethodPost, "/api/apps", `{"id":"media","agent_id":"agent-2","compose":"services:\n  web:\n    image: nginx:1.28\n"}`))
	if stolen.Code != http.StatusConflict || !strings.Contains(stolen.Body.String(), ErrAppAgentConflict.Error()) {
		t.Fatalf("cross-agent deploy status=%d body=%s", stolen.Code, stolen.Body.String())
	}
	apps := controller.Apps()
	if len(apps) != 1 || apps[0].ID != "media" || apps[0].AgentID != "agent-1" || apps[0].Image != "nginx:1.27" {
		t.Fatalf("cross-agent deploy mutated apps=%#v", apps)
	}

	listed := httptest.NewRecorder()
	controller.ServeHTTP(listed, uiRequest(http.MethodGet, "/api/apps?agent_id=agent-2", ""))
	if listed.Code != http.StatusOK || strings.Contains(listed.Body.String(), `"id":"media"`) {
		t.Fatalf("agent-2 listed foreign app: %s", listed.Body.String())
	}
}

func TestAppUIRejectsOfflineAgentDeploy(t *testing.T) {
	t.Parallel()
	catalog := NewReportedEngineCatalog()
	catalog.Replace(AgentEngineReport{AgentID: "agent-2", Online: false, Installed: true, Version: "27.1.1"})
	controller := newUIControllerWithSource(t, catalog, `{"apps":[]}`)
	engine := httptest.NewRecorder()
	controller.ServeHTTP(engine, uiRequest(http.MethodGet, "/api/engine?agent_id=agent-2", ""))
	if engine.Code != http.StatusOK || !strings.Contains(engine.Body.String(), `"online":false`) || strings.Contains(engine.Body.String(), `"ready":true`) {
		t.Fatalf("offline engine status=%d body=%s", engine.Code, engine.Body.String())
	}
	denied := httptest.NewRecorder()
	controller.ServeHTTP(denied, uiJSONRequest(http.MethodPost, "/api/apps", `{"id":"media","agent_id":"agent-2","compose":"services:\n  web:\n    image: nginx:1.27\n"}`))
	if denied.Code != http.StatusConflict || !strings.Contains(denied.Body.String(), ErrAgentOffline.Error()) {
		t.Fatalf("offline deploy status=%d body=%s", denied.Code, denied.Body.String())
	}
	if len(controller.Apps()) != 0 {
		t.Fatalf("offline deploy mutated apps: %#v", controller.Apps())
	}
}

func TestAppUIDoesNotConfigurePluginOntoAgentOrOfferRemoteInstall(t *testing.T) {
	t.Parallel()
	page := httptest.NewRecorder()
	newUIController(t).ServeHTTP(page, uiRequest(http.MethodGet, "/", ""))
	html := page.Body.String()
	script := serveAppJSBundle(t, newUIController(t))
	combined := html + script
	for _, token := range []string{
		"/panel-api/plugins/docker-app/configure",
		"第一次部署会把本插件装到该节点",
		"由面板安装",
		"控制面安装",
		"一键安装",
		"id=\"engine-install\"",
		"data-action=\"install-engine\"",
	} {
		if strings.Contains(combined, token) {
			t.Fatalf("product page still has %q", token)
		}
	}
	if !strings.Contains(html, `id="engine-guide"`) || !strings.Contains(html, "复制命令") || !strings.Contains(script, "api/engine") || !strings.Contains(script, "api/apps") {
		t.Fatalf("install guide or plugin-local deploy path missing: html=%s", html)
	}
	if strings.Contains(script, "/panel-api/plugins/docker-app/configure") || strings.Contains(script, "/configure") {
		t.Fatal("plugin page still configures docker-app onto the selected Agent")
	}
	assertLoadAgentsKeepsDeployedInstanceTargets(t, html, script)
}

func TestAppUIRejectsInvalidComposeWithoutMutatingExisting(t *testing.T) {
	t.Parallel()
	controller := newUIController(t)
	created := httptest.NewRecorder()
	controller.ServeHTTP(created, uiJSONRequest(http.MethodPost, "/api/apps", `{"id":"media","agent_id":"agent-1","compose":"services:\n  web:\n    image: nginx:1.27\n"}`))
	if created.Code != http.StatusOK || !strings.Contains(created.Body.String(), `"id":"media"`) {
		t.Fatalf("create status=%d body=%s", created.Code, created.Body.String())
	}

	invalid := httptest.NewRecorder()
	controller.ServeHTTP(invalid, uiJSONRequest(http.MethodPost, "/api/apps", `{"id":"broken","agent_id":"agent-1","compose":"::: not yaml"}`))
	if invalid.Code != http.StatusBadRequest || !strings.Contains(invalid.Body.String(), ErrInvalidCompose.Error()) {
		t.Fatalf("invalid YAML status=%d body=%s", invalid.Code, invalid.Body.String())
	}

	missing := httptest.NewRecorder()
	controller.ServeHTTP(missing, uiJSONRequest(http.MethodPost, "/api/apps", `{"id":"broken","agent_id":"agent-1","compose":"services:\n  web:\n    command: echo hi\n"}`))
	if missing.Code != http.StatusBadRequest || !strings.Contains(missing.Body.String(), ErrMissingComposeImage.Error()) {
		t.Fatalf("missing image status=%d body=%s", missing.Code, missing.Body.String())
	}

	apps := controller.Apps()
	if len(apps) != 1 || apps[0].ID != "media" || apps[0].Image != "nginx:1.27" {
		t.Fatalf("rejected compose mutated apps=%#v", apps)
	}
	invalidEdit := httptest.NewRecorder()
	controller.ServeHTTP(invalidEdit, uiJSONRequest(http.MethodPost, "/api/apps", `{"id":"media","agent_id":"agent-1","compose":"::: not yaml","auto_update":true,"env":"FIXTURE_VALUE=do-not-echo"}`))
	if invalidEdit.Code != http.StatusBadRequest || strings.Contains(invalidEdit.Body.String(), "do-not-echo") {
		t.Fatalf("invalid edit status=%d body=%s", invalidEdit.Code, invalidEdit.Body.String())
	}
	unchanged := controller.Apps()
	if len(unchanged) != 1 || unchanged[0].Compose != apps[0].Compose || unchanged[0].AutoUpdate == nil || apps[0].AutoUpdate == nil || *unchanged[0].AutoUpdate != *apps[0].AutoUpdate {
		t.Fatalf("rejected edit changed the existing Compose or update policy: before=%#v after=%#v", apps, unchanged)
	}
}

func TestAppUIDeploysRelativeBindsAgainstWorkDir(t *testing.T) {
	t.Parallel()
	controller := newUIController(t)
	compose := "services:\n  web:\n    image: nginx:1.27\n    volumes:\n      - ./data:/data\n"
	created := httptest.NewRecorder()
	controller.ServeHTTP(created, uiJSONRequest(http.MethodPost, "/api/apps", `{"id":"media","agent_id":"agent-1","compose":`+jsonString(compose)+`}`))
	if created.Code != http.StatusOK || !strings.Contains(created.Body.String(), `"id":"media"`) {
		t.Fatalf("relative bind deploy status=%d body=%s", created.Code, created.Body.String())
	}
	apps := controller.Apps()
	if len(apps) != 1 || apps[0].ID != "media" {
		t.Fatalf("relative bind apps=%#v", apps)
	}
	if apps[0].WorkDir != "" {
		t.Fatalf("management-face deploy materialized a control-plane workdir: %#v", apps[0])
	}

	emptyRoot := newUIControllerWithOptions(t, uiControllerOptions{workDirRoot: stringPtr("")})
	accepted := httptest.NewRecorder()
	emptyRoot.ServeHTTP(accepted, uiJSONRequest(http.MethodPost, "/api/apps", `{"id":"media","agent_id":"agent-1","compose":`+jsonString(compose)+`}`))
	if accepted.Code != http.StatusOK {
		t.Fatalf("./ bind was rejected without workdir root: status=%d body=%s", accepted.Code, accepted.Body.String())
	}
}

func TestAppUIRejectsOfflineAgentMutations(t *testing.T) {
	t.Parallel()
	catalog := NewReportedEngineCatalog()
	catalog.Replace(AgentEngineReport{AgentID: "agent-1", Online: true, Installed: true, Version: "27.1.1"})
	controller := newUIControllerWithSource(t, catalog, `{"apps":[]}`)
	created := httptest.NewRecorder()
	controller.ServeHTTP(created, uiJSONRequest(http.MethodPost, "/api/apps", `{"id":"media","agent_id":"agent-1","compose":"services:\n  web:\n    image: nginx:1.27\n"}`))
	if created.Code != http.StatusOK || len(controller.Apps()) != 1 {
		t.Fatalf("create status=%d body=%s", created.Code, created.Body.String())
	}
	catalog.Replace(AgentEngineReport{AgentID: "agent-1", Online: false, Installed: true, Version: "27.1.1"})

	for _, path := range []string{
		"/api/apps/media/stop",
		"/api/apps/media/start",
		"/api/apps/media/restart",
		"/api/apps/media/update",
	} {
		denied := httptest.NewRecorder()
		controller.ServeHTTP(denied, uiJSONRequest(http.MethodPost, path, `{}`))
		if denied.Code != http.StatusConflict || !strings.Contains(denied.Body.String(), ErrAgentOffline.Error()) {
			t.Fatalf("%s status=%d body=%s", path, denied.Code, denied.Body.String())
		}
	}
	logs := httptest.NewRecorder()
	controller.ServeHTTP(logs, uiJSONRequest(http.MethodPost, "/api/apps/media/logs", `{"service":"web"}`))
	if logs.Code != http.StatusConflict || !strings.Contains(logs.Body.String(), ErrAgentOffline.Error()) {
		t.Fatalf("logs status=%d body=%s", logs.Code, logs.Body.String())
	}
	files := httptest.NewRecorder()
	controller.ServeHTTP(files, uiJSONRequest(http.MethodPost, "/api/apps/media/files", `{"action":"list","path":"."}`))
	if files.Code != http.StatusConflict || !strings.Contains(files.Body.String(), ErrAgentOffline.Error()) {
		t.Fatalf("files status=%d body=%s", files.Code, files.Body.String())
	}
	deleted := httptest.NewRecorder()
	controller.ServeHTTP(deleted, uiJSONRequest(http.MethodPost, "/api/apps/media/delete", `{"confirm":"media"}`))
	if deleted.Code != http.StatusConflict || !strings.Contains(deleted.Body.String(), ErrAgentOffline.Error()) {
		t.Fatalf("delete status=%d body=%s", deleted.Code, deleted.Body.String())
	}
	if len(controller.Apps()) != 1 || controller.Apps()[0].ID != "media" || controller.Apps()[0].Image != "nginx:1.27" {
		t.Fatalf("offline mutations changed apps=%#v", controller.Apps())
	}
}

func TestAppUIStartStopRestartLogsAndConfirmedDelete(t *testing.T) {
	t.Parallel()
	assertDetailWorkspacePage(t)
	controller := newUIController(t)
	created := httptest.NewRecorder()
	controller.ServeHTTP(created, uiJSONRequest(http.MethodPost, "/api/apps", `{"id":"media","agent_id":"agent-1","compose":"services:\n  web:\n    image: nginx:1.27\n"}`))
	if created.Code != http.StatusOK {
		t.Fatalf("create status=%d body=%s", created.Code, created.Body.String())
	}
	listed := decodeAppList(t, created.Body.Bytes())
	if len(listed) != 1 || listed[0].Status != OpsStatusRunning || !hasAppAction(listed[0], OpsActionStop) || !hasAppAction(listed[0], OpsActionRestart) || !hasAppAction(listed[0], OpsActionDelete) {
		t.Fatalf("deployed view=%#v", listed)
	}

	stopped := httptest.NewRecorder()
	controller.ServeHTTP(stopped, uiJSONRequest(http.MethodPost, "/api/apps/media/stop", `{}`))
	if stopped.Code != http.StatusOK {
		t.Fatalf("stop status=%d body=%s", stopped.Code, stopped.Body.String())
	}
	listed = decodeAppList(t, stopped.Body.Bytes())
	if listed[0].Status != OpsStatusStopped || !hasAppAction(listed[0], OpsActionStart) || !hasAppAction(listed[0], OpsActionDelete) {
		t.Fatalf("stopped view=%#v", listed)
	}

	started := httptest.NewRecorder()
	controller.ServeHTTP(started, uiJSONRequest(http.MethodPost, "/api/apps/media/start", `{}`))
	if started.Code != http.StatusOK || decodeAppList(t, started.Body.Bytes())[0].Status != OpsStatusRunning {
		t.Fatalf("start status=%d body=%s", started.Code, started.Body.String())
	}

	restarted := httptest.NewRecorder()
	controller.ServeHTTP(restarted, uiJSONRequest(http.MethodPost, "/api/apps/media/restart", `{}`))
	if restarted.Code != http.StatusOK {
		t.Fatalf("restart status=%d body=%s", restarted.Code, restarted.Body.String())
	}

	logs := httptest.NewRecorder()
	controller.ServeHTTP(logs, uiJSONRequest(http.MethodPost, "/api/apps/media/logs", `{"service":"web"}`))
	if logs.Code != http.StatusOK || !strings.Contains(logs.Body.String(), "listening on :80") {
		t.Fatalf("logs status=%d body=%s", logs.Code, logs.Body.String())
	}

	denied := httptest.NewRecorder()
	controller.ServeHTTP(denied, uiJSONRequest(http.MethodPost, "/api/apps/media/delete", `{"confirm":""}`))
	if denied.Code != http.StatusBadRequest || len(controller.Apps()) != 1 {
		t.Fatalf("unconfirmed delete status=%d apps=%#v body=%s", denied.Code, controller.Apps(), denied.Body.String())
	}
	deleted := httptest.NewRecorder()
	controller.ServeHTTP(deleted, uiJSONRequest(http.MethodPost, "/api/apps/media/delete", `{"confirm":"media"}`))
	if deleted.Code != http.StatusOK || len(controller.Apps()) != 0 {
		t.Fatalf("confirmed delete status=%d apps=%#v body=%s", deleted.Code, controller.Apps(), deleted.Body.String())
	}
}

func TestAppUIShowsImageVersionSeparateFromEngineAndManualUpdate(t *testing.T) {
	t.Parallel()
	current := "sha256:0123456789abcdef0123456789abcdef"
	latest := "sha256:fedcba9876543210fedcba9876543210"
	observer := &uiTestObserver{current: current, latest: latest, tags: nginxSemverTags()}
	controller := newUIControllerWithOptions(t, uiControllerOptions{
		engineVersion: "27.1.1",
		observer:      observer,
		rollout:       &uiTestRollout{},
	})
	created := httptest.NewRecorder()
	controller.ServeHTTP(created, uiJSONRequest(http.MethodPost, "/api/apps", `{"id":"media","agent_id":"agent-1","compose":"services:\n  web:\n    image: nginx:1.27.1\n"}`))
	if created.Code != http.StatusOK {
		t.Fatalf("create status=%d body=%s", created.Code, created.Body.String())
	}

	listed := httptest.NewRecorder()
	controller.ServeHTTP(listed, uiRequest(http.MethodGet, "/api/apps?agent_id=agent-1", ""))
	if listed.Code != http.StatusOK {
		t.Fatalf("list status=%d body=%s", listed.Code, listed.Body.String())
	}
	apps := decodeAppList(t, listed.Body.Bytes())
	if len(apps) != 1 || apps[0].Status != OpsStatusRunning || apps[0].Notice != OpsStatusUpdateAvailable || !hasAppAction(apps[0], OpsActionUpdate) {
		t.Fatalf("update view=%#v", apps)
	}
	if !hasAppAction(apps[0], OpsActionStop) || !hasAppAction(apps[0], OpsActionRestart) {
		t.Fatalf("running ops dropped from appView: %#v", apps)
	}
	if hasAppAction(apps[0], OpsActionRollback) {
		t.Fatalf("app view offered rollback: %#v", apps)
	}
	if !strings.Contains(apps[0].Version, "nginx:1.27.1") {
		t.Fatalf("app version = %q", apps[0].Version)
	}
	if len(apps[0].Services) != 1 || apps[0].Services[0] != "web" {
		t.Fatalf("services name array=%v", apps[0].Services)
	}
	if len(apps[0].ServiceImages) != 1 || apps[0].ServiceImages[0].Name != "web" || apps[0].ServiceImages[0].Tag != "1.27.1" || !apps[0].ServiceImages[0].Update {
		t.Fatalf("service projection=%#v", apps[0].ServiceImages)
	}
	if strings.Contains(listed.Body.String(), "27.1.1") {
		t.Fatalf("engine version leaked into app list: %s", listed.Body.String())
	}

	engine := httptest.NewRecorder()
	controller.ServeHTTP(engine, uiRequest(http.MethodGet, "/api/engine?agent_id=agent-1", ""))
	if engine.Code != http.StatusOK || !strings.Contains(engine.Body.String(), `"version":"27.1.1"`) {
		t.Fatalf("engine status=%d body=%s", engine.Code, engine.Body.String())
	}

	before := controller.Apps()[0]
	empty := httptest.NewRecorder()
	controller.ServeHTTP(empty, uiJSONRequest(http.MethodPost, "/api/apps/media/update", `{}`))
	if empty.Code != http.StatusOK {
		t.Fatalf("empty update status=%d body=%s", empty.Code, empty.Body.String())
	}
	if controller.Apps()[0].Compose != before.Compose || controller.Apps()[0].Image != before.Image {
		t.Fatalf("empty POST mutated compose: before=%q after=%q", before.Compose, controller.Apps()[0].Compose)
	}
	if record, ok := controllerDeployment(controller, "media"); ok && record.ImageDigest == latest {
		t.Fatalf("empty POST published digest: %#v", record)
	}

	updated := httptest.NewRecorder()
	controller.ServeHTTP(updated, uiJSONRequest(http.MethodPost, "/api/apps/media/update", `{"services":[{"name":"web","tag":"1.27.2"}]}`))
	if updated.Code != http.StatusOK {
		t.Fatalf("update status=%d body=%s", updated.Code, updated.Body.String())
	}
	published := decodeAppList(t, updated.Body.Bytes())
	if len(published) != 1 || published[0].Status != OpsStatusRunning || !strings.Contains(published[0].Version, "nginx:1.27.2") {
		t.Fatalf("confirm did not switch tag: %#v", published)
	}
	if !strings.Contains(controller.Apps()[0].Compose, "nginx:1.27.2") {
		t.Fatalf("catalog compose=%q", controller.Apps()[0].Compose)
	}
}

func TestAppUIUpdateSelectedServiceLeavesOtherImage(t *testing.T) {
	t.Parallel()
	observer := &uiTestObserver{
		tagsByImage: map[string][]string{
			"nginx:1.27.1":  nginxSemverTags(),
			"postgres:16.3": {"16.4", "17.0"},
		},
	}
	controller := newUIControllerWithOptions(t, uiControllerOptions{observer: observer})
	created := httptest.NewRecorder()
	controller.ServeHTTP(created, uiJSONRequest(http.MethodPost, "/api/apps", `{"id":"media","agent_id":"agent-1","compose":"services:\n  web:\n    image: nginx:1.27.1\n  db:\n    image: postgres:16.3\n"}`))
	if created.Code != http.StatusOK {
		t.Fatalf("create status=%d body=%s", created.Code, created.Body.String())
	}
	listed := decodeAppList(t, created.Body.Bytes())
	if len(listed) != 1 || listed[0].Notice != OpsStatusUpdateAvailable || listed[0].Version != "2 个服务 · 部分有更新" {
		t.Fatalf("multi-service view=%#v", listed)
	}
	if len(listed[0].Services) != 2 || listed[0].Services[0] != "db" || listed[0].Services[1] != "web" {
		t.Fatalf("services=%v", listed[0].Services)
	}
	updated := httptest.NewRecorder()
	controller.ServeHTTP(updated, uiJSONRequest(http.MethodPost, "/api/apps/media/update", `{"services":[{"name":"web","tag":"1.27.2"}]}`))
	if updated.Code != http.StatusOK {
		t.Fatalf("update status=%d body=%s", updated.Code, updated.Body.String())
	}
	if serviceImageRef(controller.Apps()[0].Compose, "web") != "nginx:1.27.2" {
		t.Fatalf("web=%q", serviceImageRef(controller.Apps()[0].Compose, "web"))
	}
	if serviceImageRef(controller.Apps()[0].Compose, "db") != "postgres:16.3" {
		t.Fatalf("db=%q", serviceImageRef(controller.Apps()[0].Compose, "db"))
	}
}

func TestAppUIIgnoreCandidateHidesNoticeUntilHigherLockMatch(t *testing.T) {
	t.Parallel()
	observer := &uiTestObserver{tags: []string{"1.27.2"}}
	controller := newUIControllerWithOptions(t, uiControllerOptions{observer: observer})
	created := httptest.NewRecorder()
	controller.ServeHTTP(created, uiJSONRequest(http.MethodPost, "/api/apps", `{"id":"media","agent_id":"agent-1","compose":"services:\n  web:\n    image: nginx:1.27.1\n"}`))
	if created.Code != http.StatusOK {
		t.Fatalf("create status=%d body=%s", created.Code, created.Body.String())
	}
	ignored := httptest.NewRecorder()
	controller.ServeHTTP(ignored, uiJSONRequest(http.MethodPost, "/api/apps/media/update", `{"ignore":[{"service":"web","tag":"1.27.2"}]}`))
	if ignored.Code != http.StatusOK {
		t.Fatalf("ignore status=%d body=%s", ignored.Code, ignored.Body.String())
	}
	hidden := decodeAppList(t, ignored.Body.Bytes())
	if len(hidden) != 1 || hidden[0].Notice == OpsStatusUpdateAvailable || hasAppAction(hidden[0], OpsActionUpdate) {
		t.Fatalf("ignored 1.27.2 still advertised: %#v", hidden)
	}
	if serviceImageRef(controller.Apps()[0].Compose, "web") != "nginx:1.27.1" {
		t.Fatalf("ignore mutated compose=%q", controller.Apps()[0].Compose)
	}
	waitForImageObservation(t, controller, "media")
	observer.tags = []string{"1.27.2", "1.27.3"}
	stale := httptest.NewRecorder()
	controller.ServeHTTP(stale, uiRequest(http.MethodGet, "/api/apps?agent_id=agent-1", ""))
	stillHidden := decodeAppList(t, stale.Body.Bytes())
	if stale.Code != http.StatusOK || len(stillHidden) != 1 || stillHidden[0].Notice == OpsStatusUpdateAvailable {
		t.Fatalf("fresh tag cache should keep ignored 1.27.2 hidden: %#v", stillHidden)
	}
	expireImageObservation(controller, "media")
	refreshing := httptest.NewRecorder()
	controller.ServeHTTP(refreshing, uiRequest(http.MethodGet, "/api/apps?agent_id=agent-1", ""))
	if refreshing.Code != http.StatusOK {
		t.Fatalf("refresh trigger status=%d body=%s", refreshing.Code, refreshing.Body.String())
	}
	waitForImageObservation(t, controller, "media")
	refreshed := httptest.NewRecorder()
	controller.ServeHTTP(refreshed, uiRequest(http.MethodGet, "/api/apps?agent_id=agent-1", ""))
	shown := decodeAppList(t, refreshed.Body.Bytes())
	if refreshed.Code != http.StatusOK || len(shown) != 1 || shown[0].Notice != OpsStatusUpdateAvailable {
		t.Fatalf("higher tag did not restore notice: %#v", shown)
	}
	if len(shown[0].ServiceImages) != 1 || shown[0].ServiceImages[0].DefaultTag != "1.27.3" {
		t.Fatalf("default candidate=%#v", shown[0].ServiceImages)
	}
}

func TestAppUIClearIgnoredCandidateRestoresNotice(t *testing.T) {
	t.Parallel()
	observer := &uiTestObserver{tags: []string{"1.27.2"}}
	controller := newUIControllerWithOptions(t, uiControllerOptions{observer: observer})
	created := httptest.NewRecorder()
	controller.ServeHTTP(created, uiJSONRequest(http.MethodPost, "/api/apps", `{"id":"media","agent_id":"agent-1","compose":"services:\n  web:\n    image: nginx:1.27.1\n"}`))
	if created.Code != http.StatusOK {
		t.Fatalf("create status=%d body=%s", created.Code, created.Body.String())
	}
	ignored := httptest.NewRecorder()
	controller.ServeHTTP(ignored, uiJSONRequest(http.MethodPost, "/api/apps/media/update", `{"ignore":[{"service":"web","tag":"1.27.2"}]}`))
	if ignored.Code != http.StatusOK {
		t.Fatalf("ignore status=%d body=%s", ignored.Code, ignored.Body.String())
	}
	hidden := decodeAppList(t, ignored.Body.Bytes())
	if len(hidden) != 1 || hidden[0].Notice == OpsStatusUpdateAvailable || hasAppAction(hidden[0], OpsActionUpdate) {
		t.Fatalf("ignored 1.27.2 still advertised: %#v", hidden)
	}
	cleared := httptest.NewRecorder()
	controller.ServeHTTP(cleared, uiJSONRequest(http.MethodPost, "/api/apps/media/update", `{"ignore":[{"service":"web","tag":"1.27.2","clear":true}]}`))
	if cleared.Code != http.StatusOK {
		t.Fatalf("clear ignore status=%d body=%s", cleared.Code, cleared.Body.String())
	}
	shown := decodeAppList(t, cleared.Body.Bytes())
	if len(shown) != 1 || shown[0].Notice != OpsStatusUpdateAvailable || !hasAppAction(shown[0], OpsActionUpdate) {
		t.Fatalf("un-ignore did not restore notice: %#v", shown)
	}
	if len(shown[0].ServiceImages) != 1 || len(shown[0].ServiceImages[0].Ignored) != 0 {
		t.Fatalf("cleared ignored=%#v", shown[0].ServiceImages)
	}
}

func TestAppUILockAndIgnoreEditorsWithoutUpdateAction(t *testing.T) {
	t.Parallel()
	observer := &uiTestObserver{tags: []string{"1.27.2"}}
	controller := newUIControllerWithOptions(t, uiControllerOptions{observer: observer})
	created := httptest.NewRecorder()
	controller.ServeHTTP(created, uiJSONRequest(http.MethodPost, "/api/apps", `{"id":"media","agent_id":"agent-1","compose":"services:\n  web:\n    image: nginx:1.27.1\n"}`))
	if created.Code != http.StatusOK {
		t.Fatalf("create status=%d body=%s", created.Code, created.Body.String())
	}
	ignored := httptest.NewRecorder()
	controller.ServeHTTP(ignored, uiJSONRequest(http.MethodPost, "/api/apps/media/update", `{"ignore":[{"service":"web","tag":"1.27.2"}]}`))
	if ignored.Code != http.StatusOK {
		t.Fatalf("ignore status=%d body=%s", ignored.Code, ignored.Body.String())
	}
	hidden := decodeAppList(t, ignored.Body.Bytes())
	if len(hidden) != 1 || hasAppAction(hidden[0], OpsActionUpdate) {
		t.Fatalf("expected no update action: %#v", hidden)
	}
	if len(hidden[0].ServiceImages) != 1 || len(hidden[0].ServiceImages[0].LockOptions) == 0 {
		t.Fatalf("lock editor missing without update: %#v", hidden[0].ServiceImages)
	}
	if strings.Join(hidden[0].ServiceImages[0].Ignored, ",") != "1.27.2" {
		t.Fatalf("ignored=%v", hidden[0].ServiceImages[0].Ignored)
	}
	locked := httptest.NewRecorder()
	controller.ServeHTTP(locked, uiJSONRequest(http.MethodPost, "/api/apps/media/update", `{"locks":{"web":"~1.27.1"}}`))
	if locked.Code != http.StatusOK {
		t.Fatalf("lock status=%d body=%s", locked.Code, locked.Body.String())
	}
	apps := decodeAppList(t, locked.Body.Bytes())
	if len(apps) != 1 || len(apps[0].ServiceImages) != 1 || apps[0].ServiceImages[0].Lock != "~1.27.1" {
		t.Fatalf("lock not persisted without update action: %#v", apps)
	}
	if hasAppAction(apps[0], OpsActionUpdate) {
		t.Fatalf("lock POST restored update action: %#v", apps)
	}
}

func TestAppUIObservationRelistsTagsByImage(t *testing.T) {
	observer := &uiTestObserver{tags: []string{"1.27.2"}}
	controller := newUIControllerWithOptions(t, uiControllerOptions{observer: observer})
	created := httptest.NewRecorder()
	controller.ServeHTTP(created, uiJSONRequest(http.MethodPost, "/api/apps", `{"id":"media","agent_id":"agent-1","compose":"services:\n  web:\n    image: nginx:1.27.1\n"}`))
	if created.Code != http.StatusOK {
		t.Fatalf("create status=%d body=%s", created.Code, created.Body.String())
	}
	waitForImageObservation(t, controller, "media")
	observer.tags = []string{"1.27.2", "1.27.3"}
	expireImageObservation(controller, "media")
	controller.scheduleImageObservation(controller.Apps()[0])
	waitForImageObservation(t, controller, "media")
	refreshed := httptest.NewRecorder()
	controller.ServeHTTP(refreshed, uiRequest(http.MethodGet, "/api/apps?agent_id=agent-1", ""))
	shown := decodeAppList(t, refreshed.Body.Bytes())
	if refreshed.Code != http.StatusOK || len(shown) != 1 || shown[0].Notice != OpsStatusUpdateAvailable {
		t.Fatalf("observation cadence did not restore 有新版本: %#v", shown)
	}
	if len(shown[0].ServiceImages) != 1 || shown[0].ServiceImages[0].DefaultTag != "1.27.3" {
		t.Fatalf("observation tags=%#v", shown[0].ServiceImages)
	}
}

func TestAppUILockShortcutHidesMajorCandidate(t *testing.T) {
	t.Parallel()
	observer := &uiTestObserver{tags: nginxSemverTags()}
	controller := newUIControllerWithOptions(t, uiControllerOptions{observer: observer})
	created := httptest.NewRecorder()
	controller.ServeHTTP(created, uiJSONRequest(http.MethodPost, "/api/apps", `{"id":"media","agent_id":"agent-1","compose":"services:\n  web:\n    image: nginx:1.27.1\n"}`))
	if created.Code != http.StatusOK {
		t.Fatalf("create status=%d body=%s", created.Code, created.Body.String())
	}
	locked := httptest.NewRecorder()
	controller.ServeHTTP(locked, uiJSONRequest(http.MethodPost, "/api/apps/media/update", `{"locks":{"web":"~1.27.1"}}`))
	if locked.Code != http.StatusOK {
		t.Fatalf("lock status=%d body=%s", locked.Code, locked.Body.String())
	}
	apps := decodeAppList(t, locked.Body.Bytes())
	if len(apps) != 1 || len(apps[0].ServiceImages) != 1 {
		t.Fatalf("locked view=%#v", apps)
	}
	got := make([]string, 0, len(apps[0].ServiceImages[0].Candidates))
	for _, candidate := range apps[0].ServiceImages[0].Candidates {
		got = append(got, candidate.Tag)
	}
	if strings.Join(got, ",") != "1.27.2" {
		t.Fatalf("patch lock candidates=%v", got)
	}
}

type blockingImageObserver struct {
	started chan struct{}
	release chan struct{}
}

func (observer *blockingImageObserver) ObserveImage(ctx context.Context, _ App) (UpdateObservation, error) {
	select {
	case observer.started <- struct{}{}:
	default:
	}
	select {
	case <-observer.release:
		return UpdateObservation{}, errors.New("registry unavailable")
	case <-ctx.Done():
		return UpdateObservation{}, ctx.Err()
	}
}

type blockingImageTagObserver struct {
	started chan struct{}
	release <-chan struct{}
}

func (*blockingImageTagObserver) ObserveImage(context.Context, App) (UpdateObservation, error) {
	return UpdateObservation{}, nil
}

func (observer *blockingImageTagObserver) ListImageTags(ctx context.Context, _ App) ([]string, error) {
	select {
	case observer.started <- struct{}{}:
	default:
	}
	select {
	case <-observer.release:
		return nil, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

type delayedImageObserver struct {
	mu              sync.Mutex
	current, latest string
	block           bool
	started         chan struct{}
	release         chan struct{}
}

func (observer *delayedImageObserver) ObserveImage(ctx context.Context, _ App) (UpdateObservation, error) {
	observer.mu.Lock()
	block := observer.block
	observer.mu.Unlock()
	if block {
		select {
		case observer.started <- struct{}{}:
		default:
		}
		select {
		case <-observer.release:
		case <-ctx.Done():
			return UpdateObservation{}, ctx.Err()
		}
	}
	observer.mu.Lock()
	defer observer.mu.Unlock()
	return UpdateObservation{CurrentDigest: observer.current, LatestDigest: observer.latest}, nil
}

func TestAppUIDeployDoesNotWaitForRegistryObservation(t *testing.T) {
	observer := &blockingImageObserver{started: make(chan struct{}, 1), release: make(chan struct{})}
	defer close(observer.release)
	controller := newUIControllerWithOptions(t, uiControllerOptions{observer: observer})
	created := httptest.NewRecorder()
	started := time.Now()
	controller.ServeHTTP(created, uiJSONRequest(http.MethodPost, "/api/apps", `{"id":"media","agent_id":"agent-1","compose":"services:\n  web:\n    image: registry.example.test/media:latest\n"}`))
	if created.Code != http.StatusOK || time.Since(started) > 500*time.Millisecond {
		t.Fatalf("deploy waited for registry: status=%d elapsed=%s body=%s", created.Code, time.Since(started), created.Body.String())
	}
	select {
	case <-observer.started:
	case <-time.After(time.Second):
		t.Fatal("background registry observation did not start")
	}
}

func TestAppUIScriptReportsDeployBeforeRefreshingList(t *testing.T) {
	script := readAppJSBundle(t)
	text := string(script)
	success := strings.Index(text, `showStatus(updating ? "已更新应用。" : "已部署应用。", false);`)
	refresh := -1
	if success >= 0 {
		if relative := strings.Index(text[success:], "await renderWorkspace();"); relative >= 0 {
			refresh = success + relative
		}
	}
	failure := strings.Index(text, "但列表刷新失败")
	if success < 0 || refresh < 0 || failure < 0 || success > refresh {
		t.Fatalf("deploy success/refresh ordering is missing: success=%d refresh=%d failure=%d", success, refresh, failure)
	}
	baseline := strings.Index(text, "draft.capture();")
	if baseline < 0 || baseline > success {
		t.Fatal("successful persisted configuration must become the draft baseline before refresh")
	}
	if strings.Contains(text, `form.elements.namedItem("env").value = ""`) || !strings.Contains(text, `detailEnvInput.value = app.env || ""`) {
		t.Fatal("saved env must remain visible and be restored from app detail")
	}
	if !strings.Contains(text, "confirmDiscardDrafts") || !strings.Contains(text, "beforeunload") {
		t.Fatal("Compose drafts lack shared navigation and document-unload protection")
	}
	page, err := os.ReadFile("assets/ui/index.html")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(page), `textarea name="env"`) || !strings.Contains(text, `env: String(data.get("env") || "")`) {
		t.Fatal("Compose .env input is not wired through the deployment form")
	}
	if !strings.Contains(string(page), ".env 会保存在应用配置和目标 Agent，并在编辑时回显") {
		t.Fatal("Compose .env persistence copy is missing")
	}
}

func TestAppUIRollbackRequiresHistoryAndRestoresPrior(t *testing.T) {
	t.Parallel()
	current := "sha256:0123456789abcdef0123456789abcdef"
	latest := "sha256:fedcba9876543210fedcba9876543210"
	compose := "services:\n  web:\n    image: nginx:latest\n"
	controller := newUIControllerWithOptions(t, uiControllerOptions{
		observer: &uiTestObserver{current: current, latest: latest},
		rollout:  &uiTestRollout{},
	})
	created := httptest.NewRecorder()
	controller.ServeHTTP(created, uiJSONRequest(http.MethodPost, "/api/apps", `{"id":"media","agent_id":"agent-1","compose":`+jsonString(compose)+`}`))
	if created.Code != http.StatusOK {
		t.Fatalf("create status=%d body=%s", created.Code, created.Body.String())
	}
	waitForDeployment(t, controller, "media", func(deployment Deployment) bool {
		return deployment.ImageDigest == current && deployment.AvailableDigest == latest
	})
	observed := httptest.NewRecorder()
	controller.ServeHTTP(observed, uiRequest(http.MethodGet, "/api/apps?agent_id=agent-1", ""))
	listed := decodeAppList(t, observed.Body.Bytes())
	if observed.Code != http.StatusOK || len(listed) != 1 || hasAppAction(listed[0], OpsActionRollback) {
		t.Fatalf("unconfirmed view offered rollback: %#v body=%s", listed, observed.Body.String())
	}

	before := controller.Apps()[0]
	running := controller.appIsRunning("media")
	denied := httptest.NewRecorder()
	controller.ServeHTTP(denied, uiJSONRequest(http.MethodPost, "/api/apps/media/rollback", `{}`))
	if denied.Code != http.StatusBadRequest {
		t.Fatalf("missing history rollback status=%d body=%s", denied.Code, denied.Body.String())
	}
	after := controller.Apps()[0]
	if after.Compose != before.Compose || after.Image != before.Image || controller.appIsRunning("media") != running {
		t.Fatalf("rejected rollback mutated app: before=%#v after=%#v running=%v", before, after, controller.appIsRunning("media"))
	}
	record, ok := controllerDeployment(controller, "media")
	if !ok || record.ImageDigest != current || record.AvailableDigest != latest || len(record.History) != 0 {
		t.Fatalf("rejected rollback mutated deployment: %#v ok=%v", record, ok)
	}

	confirmDigestUpdate(t, controller, "media")
	listedAfter := httptest.NewRecorder()
	controller.ServeHTTP(listedAfter, uiRequest(http.MethodGet, "/api/apps?agent_id=agent-1", ""))
	published := decodeAppList(t, listedAfter.Body.Bytes())
	if listedAfter.Code != http.StatusOK || len(published) != 1 || !hasAppAction(published[0], OpsActionRollback) {
		t.Fatalf("confirmed update omitted rollback: %#v", published)
	}
	got, ok := controllerDeployment(controller, "media")
	if !ok || got.ImageDigest != latest || len(got.History) == 0 || got.History[0].ImageDigest != current {
		t.Fatalf("confirm history=%#v ok=%v", got, ok)
	}

	restored := httptest.NewRecorder()
	controller.ServeHTTP(restored, uiJSONRequest(http.MethodPost, "/api/apps/media/rollback", `{}`))
	if restored.Code != http.StatusOK {
		t.Fatalf("rollback status=%d body=%s", restored.Code, restored.Body.String())
	}
	rolled := decodeAppList(t, restored.Body.Bytes())
	if len(rolled) != 1 || rolled[0].Status != OpsStatusRunning {
		t.Fatalf("rollback view=%#v", rolled)
	}
	afterRoll, ok := controllerDeployment(controller, "media")
	if !ok || afterRoll.ImageDigest != current {
		t.Fatalf("rollback digest=%#v ok=%v", afterRoll, ok)
	}
	if controller.Apps()[0].Compose != before.Compose || controller.Apps()[0].Image != before.Image || !controller.appIsRunning("media") {
		t.Fatalf("rollback changed compose or running state: app=%#v running=%v", controller.Apps()[0], controller.appIsRunning("media"))
	}
}

func TestAppUIComposeSaveKeepsImageLocksAndIgnoredUpdates(t *testing.T) {
	t.Parallel()
	observer := &uiTestObserver{tags: []string{"1.27.2"}}
	controller := newUIControllerWithOptions(t, uiControllerOptions{observer: observer})
	created := httptest.NewRecorder()
	controller.ServeHTTP(created, uiJSONRequest(http.MethodPost, "/api/apps", `{"id":"media","agent_id":"agent-1","compose":"services:\n  web:\n    image: nginx:1.27.1\n"}`))
	if created.Code != http.StatusOK {
		t.Fatalf("create status=%d body=%s", created.Code, created.Body.String())
	}
	locked := httptest.NewRecorder()
	controller.ServeHTTP(locked, uiJSONRequest(http.MethodPost, "/api/apps/media/update", `{"locks":{"web":"~1.27.1"},"ignore":[{"service":"web","tag":"1.27.2"}]}`))
	if locked.Code != http.StatusOK {
		t.Fatalf("lock status=%d body=%s", locked.Code, locked.Body.String())
	}
	saved := httptest.NewRecorder()
	controller.ServeHTTP(saved, uiJSONRequest(http.MethodPost, "/api/apps", `{"id":"media","agent_id":"agent-1","compose":"services:\n  web:\n    image: nginx:1.27.1-alpine\n"}`))
	if saved.Code != http.StatusOK {
		t.Fatalf("save status=%d body=%s", saved.Code, saved.Body.String())
	}
	apps := decodeAppList(t, saved.Body.Bytes())
	if len(apps) != 1 || len(apps[0].ServiceImages) != 1 {
		t.Fatalf("saved view=%#v", apps)
	}
	if apps[0].ServiceImages[0].Lock != "~1.27.1" {
		t.Fatalf("compose save dropped lock: %#v", apps[0].ServiceImages)
	}
	if strings.Join(apps[0].ServiceImages[0].Ignored, ",") != "1.27.2" {
		t.Fatalf("compose save dropped ignored: %#v", apps[0].ServiceImages)
	}
	stored := controller.Apps()[0]
	if stored.ImageLocks["web"] != "~1.27.1" {
		t.Fatalf("stored locks=%v", stored.ImageLocks)
	}
	if len(stored.IgnoredUpdates["web"]) != 1 || stored.IgnoredUpdates["web"][0] != "1.27.2" {
		t.Fatalf("stored ignored=%v", stored.IgnoredUpdates)
	}
}

func TestAppUIComposeSaveDropsRollbackHistory(t *testing.T) {
	t.Parallel()
	current := "sha256:0123456789abcdef0123456789abcdef"
	latest := "sha256:fedcba9876543210fedcba9876543210"
	controller := newUIControllerWithOptions(t, uiControllerOptions{
		observer: &uiTestObserver{current: current, latest: latest},
		rollout:  &uiTestRollout{},
	})
	created := httptest.NewRecorder()
	controller.ServeHTTP(created, uiJSONRequest(http.MethodPost, "/api/apps", `{"id":"media","agent_id":"agent-1","compose":"services:\n  web:\n    image: nginx:latest\n"}`))
	if created.Code != http.StatusOK {
		t.Fatalf("create status=%d body=%s", created.Code, created.Body.String())
	}
	waitForDeployment(t, controller, "media", func(deployment Deployment) bool {
		return deployment.ImageDigest == current && deployment.AvailableDigest == latest
	})
	confirmDigestUpdate(t, controller, "media")
	listedAfter := httptest.NewRecorder()
	controller.ServeHTTP(listedAfter, uiRequest(http.MethodGet, "/api/apps?agent_id=agent-1", ""))
	if published := decodeAppList(t, listedAfter.Body.Bytes()); listedAfter.Code != http.StatusOK || len(published) != 1 || !hasAppAction(published[0], OpsActionRollback) {
		t.Fatalf("confirmed update omitted rollback: %#v", published)
	}

	saved := httptest.NewRecorder()
	controller.ServeHTTP(saved, uiJSONRequest(http.MethodPost, "/api/apps", `{"id":"media","agent_id":"agent-1","compose":"services:\n  web:\n    image: nginx:1.28\n"}`))
	if saved.Code != http.StatusOK {
		t.Fatalf("save status=%d body=%s", saved.Code, saved.Body.String())
	}
	apps := decodeAppList(t, saved.Body.Bytes())
	if len(apps) != 1 || hasAppAction(apps[0], OpsActionRollback) {
		t.Fatalf("compose save still offered rollback: %#v", apps)
	}
	if record, exists := controllerDeployment(controller, "media"); exists && len(record.History) > 0 {
		t.Fatalf("compose save kept history: %#v", record)
	}
}

func TestAppUIComposeSaveBumpsEpochSkipsOverlappingStart(t *testing.T) {
	current := "sha256:0123456789abcdef0123456789abcdef"
	latest := "sha256:fedcba9876543210fedcba9876543210"
	pullStarted := make(chan struct{}, 1)
	pullRelease := make(chan struct{})
	defer close(pullRelease)
	rollout := &blockingUIRollout{started: pullStarted, release: pullRelease}
	controller := newUIControllerWithOptions(t, uiControllerOptions{
		observer: &uiTestObserver{current: current, latest: latest},
		rollout:  rollout,
	})
	created := httptest.NewRecorder()
	controller.ServeHTTP(created, uiJSONRequest(http.MethodPost, "/api/apps", `{"id":"media","agent_id":"agent-1","compose":"services:\n  web:\n    image: nginx:latest\n","auto_update":true}`))
	if created.Code != http.StatusOK {
		t.Fatalf("create status=%d body=%s", created.Code, created.Body.String())
	}
	select {
	case <-pullStarted:
	case <-time.After(2 * time.Second):
		t.Fatal("auto_update pull did not start")
	}
	controller.mu.Lock()
	epochBefore := controller.imageDeleteEpoch["media"]
	controller.mu.Unlock()
	applyStarted := make(chan struct{}, 1)
	applyRelease := make(chan struct{})
	controller.uiApply = &blockingAppApply{inner: controller.uiApply, started: applyStarted, release: applyRelease}
	saved := httptest.NewRecorder()
	done := make(chan struct{})
	go func() {
		controller.ServeHTTP(saved, uiJSONRequest(http.MethodPost, "/api/apps", `{"id":"media","agent_id":"agent-1","compose":"services:\n  web:\n    image: nginx:1.28\n","auto_update":true}`))
		close(done)
	}()
	select {
	case <-applyStarted:
	case <-time.After(2 * time.Second):
		t.Fatal("ApplyApp did not start")
	}
	controller.mu.Lock()
	epochDuring := controller.imageDeleteEpoch["media"]
	refreshDuring := controller.imageRefresh["media"]
	controller.mu.Unlock()
	if epochDuring <= epochBefore {
		t.Fatalf("compose save did not bump delete epoch before ApplyApp: before=%d during=%d", epochBefore, epochDuring)
	}
	if !refreshDuring {
		t.Fatal("compose save did not pin imageRefresh before ApplyApp")
	}
	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		if rolloutCallHas(rollout.calls, "start") {
			t.Fatalf("overlapping AutoUpdate restaged previous YAML: %v", rollout.calls)
		}
		time.Sleep(5 * time.Millisecond)
	}
	close(applyRelease)
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("compose save did not finish")
	}
	if saved.Code != http.StatusOK {
		t.Fatalf("save status=%d body=%s", saved.Code, saved.Body.String())
	}
	if !strings.Contains(controller.Apps()[0].Compose, "nginx:1.28") {
		t.Fatalf("catalog compose not saved: %q", controller.Apps()[0].Compose)
	}
}

func TestAppUIConfirmUpdateAndRollbackMarkRunningAfterStop(t *testing.T) {
	t.Parallel()
	current := "sha256:0123456789abcdef0123456789abcdef"
	latest := "sha256:fedcba9876543210fedcba9876543210"
	controller := newUIControllerWithOptions(t, uiControllerOptions{
		observer: &uiTestObserver{current: current, latest: latest},
		rollout:  &uiTestRollout{},
	})
	created := httptest.NewRecorder()
	controller.ServeHTTP(created, uiJSONRequest(http.MethodPost, "/api/apps", `{"id":"media","agent_id":"agent-1","compose":"services:\n  web:\n    image: nginx:latest\n"}`))
	if created.Code != http.StatusOK {
		t.Fatalf("create status=%d body=%s", created.Code, created.Body.String())
	}
	waitForDeployment(t, controller, "media", func(deployment Deployment) bool {
		return deployment.ImageDigest == current && deployment.AvailableDigest == latest
	})
	stopped := httptest.NewRecorder()
	controller.ServeHTTP(stopped, uiJSONRequest(http.MethodPost, "/api/apps/media/stop", `{}`))
	if stopped.Code != http.StatusOK || decodeAppList(t, stopped.Body.Bytes())[0].Status != OpsStatusStopped {
		t.Fatalf("stop status=%d body=%s", stopped.Code, stopped.Body.String())
	}
	confirmDigestUpdate(t, controller, "media")
	listedAfter := httptest.NewRecorder()
	controller.ServeHTTP(listedAfter, uiRequest(http.MethodGet, "/api/apps?agent_id=agent-1", ""))
	published := decodeAppList(t, listedAfter.Body.Bytes())
	if listedAfter.Code != http.StatusOK || len(published) != 1 || published[0].Status != OpsStatusRunning || !controller.appIsRunning("media") {
		t.Fatalf("confirm left stopped: %#v running=%v", published, controller.appIsRunning("media"))
	}

	controller.ServeHTTP(httptest.NewRecorder(), uiJSONRequest(http.MethodPost, "/api/apps/media/stop", `{}`))
	restored := httptest.NewRecorder()
	controller.ServeHTTP(restored, uiJSONRequest(http.MethodPost, "/api/apps/media/rollback", `{}`))
	if restored.Code != http.StatusOK {
		t.Fatalf("rollback status=%d body=%s", restored.Code, restored.Body.String())
	}
	rolled := decodeAppList(t, restored.Body.Bytes())
	if len(rolled) != 1 || rolled[0].Status != OpsStatusRunning || !controller.appIsRunning("media") {
		t.Fatalf("rollback left stopped: %#v running=%v", rolled, controller.appIsRunning("media"))
	}
}

func TestAppUIAutoUpdatePublishMarksRunningAfterStop(t *testing.T) {
	t.Parallel()
	current := "sha256:0123456789abcdef0123456789abcdef"
	latest := "sha256:fedcba9876543210fedcba9876543210"
	newer := "sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	observer := &delayedImageObserver{current: current, latest: latest}
	controller := newUIControllerWithOptions(t, uiControllerOptions{
		observer: observer,
		rollout:  &uiTestRollout{},
	})
	created := httptest.NewRecorder()
	controller.ServeHTTP(created, uiJSONRequest(http.MethodPost, "/api/apps", `{"id":"media","agent_id":"agent-1","compose":"services:\n  web:\n    image: nginx:latest\n","auto_update":true}`))
	if created.Code != http.StatusOK {
		t.Fatalf("create status=%d body=%s", created.Code, created.Body.String())
	}
	waitForDeployment(t, controller, "media", func(deployment Deployment) bool {
		return deployment.ImageDigest == latest && deployment.Phase == PhaseActive && controller.appIsRunning("media")
	})
	stopped := httptest.NewRecorder()
	controller.ServeHTTP(stopped, uiJSONRequest(http.MethodPost, "/api/apps/media/stop", `{}`))
	if stopped.Code != http.StatusOK || decodeAppList(t, stopped.Body.Bytes())[0].Status != OpsStatusStopped {
		t.Fatalf("stop status=%d body=%s", stopped.Code, stopped.Body.String())
	}
	observer.mu.Lock()
	observer.current = latest
	observer.latest = newer
	observer.mu.Unlock()
	controller.mu.Lock()
	delete(controller.imageCache, "media")
	controller.imageRefresh["media"] = false
	controller.mu.Unlock()
	listed := httptest.NewRecorder()
	controller.ServeHTTP(listed, uiRequest(http.MethodGet, "/api/apps?agent_id=agent-1", ""))
	if listed.Code != http.StatusOK {
		t.Fatalf("list status=%d body=%s", listed.Code, listed.Body.String())
	}
	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		record, ok := controllerDeployment(controller, "media")
		if ok && record.ImageDigest == newer && record.Phase == PhaseActive && controller.appIsRunning("media") {
			refreshed := httptest.NewRecorder()
			controller.ServeHTTP(refreshed, uiRequest(http.MethodGet, "/api/apps?agent_id=agent-1", ""))
			apps := decodeAppList(t, refreshed.Body.Bytes())
			if refreshed.Code == http.StatusOK && len(apps) == 1 && apps[0].Status == OpsStatusRunning {
				return
			}
		}
		time.Sleep(time.Millisecond)
	}
	record, _ := controllerDeployment(controller, "media")
	t.Fatalf("auto_update publish did not return to running: deployment=%#v running=%v", record, controller.appIsRunning("media"))
}

func TestAppUIRestoresPersistedRollbackHistoryAfterRestart(t *testing.T) {
	current := "sha256:0123456789abcdef0123456789abcdef"
	latest := "sha256:fedcba9876543210fedcba9876543210"
	state := &uiMemoryAppState{}
	first := newUIControllerWithOptions(t, uiControllerOptions{
		appState: state,
		observer: &uiTestObserver{current: current, latest: latest},
		rollout:  &uiTestRollout{},
	})
	created := httptest.NewRecorder()
	first.ServeHTTP(created, uiJSONRequest(http.MethodPost, "/api/apps", `{"id":"media","agent_id":"agent-1","compose":"services:\n  web:\n    image: nginx:latest\n"}`))
	if created.Code != http.StatusOK {
		t.Fatalf("create status=%d body=%s", created.Code, created.Body.String())
	}
	waitForDeployment(t, first, "media", func(deployment Deployment) bool {
		return deployment.ImageDigest == current && deployment.AvailableDigest == latest
	})
	confirmDigestUpdate(t, first, "media")
	got, ok := controllerDeployment(first, "media")
	if !ok || got.ImageDigest != latest || len(got.History) == 0 || got.History[0].ImageDigest != current {
		t.Fatalf("first confirm history=%#v ok=%v", got, ok)
	}
	if state.deployStores == 0 || !state.deployFound {
		t.Fatalf("confirm did not persist deployment snapshot: stores=%d found=%v", state.deployStores, state.deployFound)
	}

	restarted := newUIControllerWithOptions(t, uiControllerOptions{
		appState: state,
		rollout:  &uiTestRollout{},
	})
	listed := httptest.NewRecorder()
	restarted.ServeHTTP(listed, uiRequest(http.MethodGet, "/api/apps?agent_id=agent-1", ""))
	apps := decodeAppList(t, listed.Body.Bytes())
	if listed.Code != http.StatusOK || len(apps) != 1 || !hasAppAction(apps[0], OpsActionRollback) {
		t.Fatalf("restored rollback action missing: %#v body=%s", apps, listed.Body.String())
	}
	restored := httptest.NewRecorder()
	restarted.ServeHTTP(restored, uiJSONRequest(http.MethodPost, "/api/apps/media/rollback", `{}`))
	if restored.Code != http.StatusOK {
		t.Fatalf("restarted rollback status=%d body=%s", restored.Code, restored.Body.String())
	}
	rolled, ok := controllerDeployment(restarted, "media")
	if !ok || rolled.ImageDigest != current {
		t.Fatalf("restarted rollback digest=%#v ok=%v", rolled, ok)
	}
}

func TestAppUIRollbackInFlightObserveAfterDeleteDoesNotRestoreHistory(t *testing.T) {
	current := "sha256:0123456789abcdef0123456789abcdef"
	latest := "sha256:fedcba9876543210fedcba9876543210"
	observer := &delayedImageObserver{
		current: current, latest: latest,
		started: make(chan struct{}, 2),
		release: make(chan struct{}),
	}
	state := &uiMemoryAppState{}
	controller := newUIControllerWithOptions(t, uiControllerOptions{
		appState: state,
		observer: observer,
		rollout:  &uiTestRollout{},
	})
	created := httptest.NewRecorder()
	controller.ServeHTTP(created, uiJSONRequest(http.MethodPost, "/api/apps", `{"id":"media","agent_id":"agent-1","compose":"services:\n  web:\n    image: nginx:latest\n"}`))
	if created.Code != http.StatusOK {
		t.Fatalf("create status=%d body=%s", created.Code, created.Body.String())
	}
	waitForDeployment(t, controller, "media", func(deployment Deployment) bool {
		return deployment.ImageDigest == current && deployment.AvailableDigest == latest
	})
	confirmDigestUpdate(t, controller, "media")
	got, ok := controllerDeployment(controller, "media")
	if !ok || len(got.History) == 0 || got.History[0].ImageDigest != current {
		t.Fatalf("precondition history=%#v ok=%v", got, ok)
	}

	observer.mu.Lock()
	observer.block = true
	observer.mu.Unlock()
	controller.mu.Lock()
	delete(controller.imageCache, "media")
	delete(controller.imageRefresh, "media")
	controller.mu.Unlock()
	listed := httptest.NewRecorder()
	controller.ServeHTTP(listed, uiRequest(http.MethodGet, "/api/apps?agent_id=agent-1", ""))
	if listed.Code != http.StatusOK {
		t.Fatalf("list status=%d body=%s", listed.Code, listed.Body.String())
	}
	select {
	case <-observer.started:
	case <-time.After(time.Second):
		t.Fatal("in-flight ObserveImage did not start")
	}

	deleted := httptest.NewRecorder()
	controller.ServeHTTP(deleted, uiJSONRequest(http.MethodPost, "/api/apps/media/delete", `{"confirm":"media"}`))
	if deleted.Code != http.StatusOK || len(controller.Apps()) != 0 {
		t.Fatalf("delete status=%d apps=%#v body=%s", deleted.Code, controller.Apps(), deleted.Body.String())
	}

	close(observer.release)
	waitForImageObservation(t, controller, "media")
	if _, exists := controllerDeployment(controller, "media"); exists {
		t.Fatal("stale observe persisted a deployments record after delete")
	}

	recreated := httptest.NewRecorder()
	controller.ServeHTTP(recreated, uiJSONRequest(http.MethodPost, "/api/apps", `{"id":"media","agent_id":"agent-1","compose":"services:\n  web:\n    image: nginx:latest\n"}`))
	if recreated.Code != http.StatusOK {
		t.Fatalf("redeploy status=%d body=%s", recreated.Code, recreated.Body.String())
	}
	apps := decodeAppList(t, recreated.Body.Bytes())
	if len(apps) != 1 || hasAppAction(apps[0], OpsActionRollback) {
		t.Fatalf("same-id redeploy offered rollback: %#v", apps)
	}
	refreshed := httptest.NewRecorder()
	controller.ServeHTTP(refreshed, uiRequest(http.MethodGet, "/api/apps?agent_id=agent-1", ""))
	listedApps := decodeAppList(t, refreshed.Body.Bytes())
	if refreshed.Code != http.StatusOK || len(listedApps) != 1 || hasAppAction(listedApps[0], OpsActionRollback) {
		t.Fatalf("list after same-id redeploy offered rollback: %#v body=%s", listedApps, refreshed.Body.String())
	}
	if record, exists := controllerDeployment(controller, "media"); exists && len(record.History) > 0 {
		t.Fatalf("same-id redeploy restored history: %#v", record)
	}
	got = waitForDeployment(t, controller, "media", func(deployment Deployment) bool {
		return deployment.ImageDigest == current && deployment.AvailableDigest == latest && len(deployment.History) == 0
	})
	if len(got.History) != 0 {
		t.Fatalf("same-id observe restored history: %#v", got)
	}
}

func TestAppUIDeleteOverlappingAutoUpdatePersistDoesNotRestoreHistory(t *testing.T) {
	current := "sha256:0123456789abcdef0123456789abcdef"
	latest := "sha256:fedcba9876543210fedcba9876543210"
	newer := "sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	observer := &delayedImageObserver{current: current, latest: latest}
	store := &delayedDeploymentStore{
		base:    NewDeploymentStore(),
		started: make(chan struct{}, 1),
		release: make(chan struct{}),
	}
	controller := newUIControllerWithOptions(t, uiControllerOptions{
		observer:    observer,
		rollout:     &uiTestRollout{},
		deployments: store,
	})
	created := httptest.NewRecorder()
	controller.ServeHTTP(created, uiJSONRequest(http.MethodPost, "/api/apps", `{"id":"media","agent_id":"agent-1","compose":"services:\n  web:\n    image: nginx:latest\n"}`))
	if created.Code != http.StatusOK {
		t.Fatalf("create status=%d body=%s", created.Code, created.Body.String())
	}
	waitForDeployment(t, controller, "media", func(deployment Deployment) bool {
		return deployment.ImageDigest == current && deployment.AvailableDigest == latest
	})
	confirmDigestUpdate(t, controller, "media")
	got, ok := controllerDeployment(controller, "media")
	if !ok || len(got.History) == 0 || got.History[0].ImageDigest != current {
		t.Fatalf("precondition history=%#v ok=%v", got, ok)
	}

	observer.mu.Lock()
	observer.latest = newer
	observer.mu.Unlock()
	store.mu.Lock()
	store.block = true
	store.mu.Unlock()
	controller.mu.Lock()
	delete(controller.imageCache, "media")
	delete(controller.imageRefresh, "media")
	controller.mu.Unlock()
	listed := httptest.NewRecorder()
	controller.ServeHTTP(listed, uiRequest(http.MethodGet, "/api/apps?agent_id=agent-1", ""))
	if listed.Code != http.StatusOK {
		t.Fatalf("list status=%d body=%s", listed.Code, listed.Body.String())
	}
	select {
	case <-store.started:
	case <-time.After(2 * time.Second):
		t.Fatal("AutoUpdate persist did not start")
	}

	deleted := httptest.NewRecorder()
	controller.ServeHTTP(deleted, uiJSONRequest(http.MethodPost, "/api/apps/media/delete", `{"confirm":"media"}`))
	if deleted.Code != http.StatusOK || len(controller.Apps()) != 0 {
		t.Fatalf("delete status=%d apps=%#v body=%s", deleted.Code, controller.Apps(), deleted.Body.String())
	}
	close(store.release)
	waitForImageObservation(t, controller, "media")
	if record, exists := controllerDeployment(controller, "media"); exists {
		t.Fatalf("overlapping AutoUpdate persist restored deployments: %#v", record)
	}
}

func TestAppUIDeleteInvalidatesObserveBeforeRemoveAppSkipsStart(t *testing.T) {
	current := "sha256:0123456789abcdef0123456789abcdef"
	latest := "sha256:fedcba9876543210fedcba9876543210"
	pullStarted := make(chan struct{}, 1)
	pullRelease := make(chan struct{})
	removeStarted := make(chan struct{}, 1)
	removeRelease := make(chan struct{})
	rollout := &blockingUIRollout{started: pullStarted, release: pullRelease}
	controller := newUIControllerWithOptions(t, uiControllerOptions{
		observer: &uiTestObserver{current: current, latest: latest},
		rollout:  rollout,
		remove:   &blockingAppRemove{started: removeStarted, release: removeRelease},
	})
	created := httptest.NewRecorder()
	controller.ServeHTTP(created, uiJSONRequest(http.MethodPost, "/api/apps", `{"id":"media","agent_id":"agent-1","compose":"services:\n  web:\n    image: nginx:latest\n","auto_update":true}`))
	if created.Code != http.StatusOK {
		t.Fatalf("create status=%d body=%s", created.Code, created.Body.String())
	}
	select {
	case <-pullStarted:
	case <-time.After(2 * time.Second):
		t.Fatal("auto_update pull did not start")
	}
	controller.mu.Lock()
	observeToken := controller.imageObserveToken["media"]
	controller.mu.Unlock()
	deleted := httptest.NewRecorder()
	done := make(chan struct{})
	go func() {
		controller.ServeHTTP(deleted, uiJSONRequest(http.MethodPost, "/api/apps/media/delete", `{"confirm":"media"}`))
		close(done)
	}()
	select {
	case <-removeStarted:
	case <-time.After(2 * time.Second):
		t.Fatal("RemoveApp did not start")
	}
	if apps := controller.Apps(); len(apps) != 1 || apps[0].ID != "media" {
		t.Fatalf("live catalog dropped before replaceApps: %#v", apps)
	}
	controller.mu.Lock()
	token := controller.imageObserveToken["media"]
	epoch := controller.imageDeleteEpoch["media"]
	controller.mu.Unlock()
	if token <= observeToken {
		t.Fatalf("observe token not bumped before RemoveApp: before=%d during=%d", observeToken, token)
	}
	if epoch == 0 {
		t.Fatal("delete epoch not bumped before RemoveApp")
	}
	listed := httptest.NewRecorder()
	controller.ServeHTTP(listed, uiRequest(http.MethodGet, "/api/apps?agent_id=agent-1", ""))
	if listed.Code != http.StatusOK {
		t.Fatalf("list during compose down status=%d body=%s", listed.Code, listed.Body.String())
	}
	close(pullRelease)
	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		if rolloutCallHas(rollout.calls, "start") {
			t.Fatalf("Start ran during compose down: %v", rollout.calls)
		}
		time.Sleep(5 * time.Millisecond)
	}
	close(removeRelease)
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("delete did not finish")
	}
	if deleted.Code != http.StatusOK || len(controller.Apps()) != 0 {
		t.Fatalf("delete status=%d apps=%#v body=%s", deleted.Code, controller.Apps(), deleted.Body.String())
	}
	if rolloutCallHas(rollout.calls, "start") {
		t.Fatalf("Start ran after delete: %v", rollout.calls)
	}
}

func TestAppUIFullSlotClearsRefreshOnlyWhenScheduleStillCurrent(t *testing.T) {
	controller := newUIControllerWithOptions(t, uiControllerOptions{
		observer: &uiTestObserver{current: "sha256:0123456789abcdef0123456789abcdef", latest: "sha256:fedcba9876543210fedcba9876543210"},
	})
	created := httptest.NewRecorder()
	controller.ServeHTTP(created, uiJSONRequest(http.MethodPost, "/api/apps", `{"id":"media","agent_id":"agent-1","compose":"services:\n  web:\n    image: nginx:latest\n"}`))
	if created.Code != http.StatusOK {
		t.Fatalf("create status=%d body=%s", created.Code, created.Body.String())
	}
	waitForImageObservation(t, controller, "media")
	controller.imageSlots <- struct{}{}
	controller.imageSlots <- struct{}{}
	controller.mu.Lock()
	delete(controller.imageCache, "media")
	controller.imageRefresh["media"] = false
	controller.mu.Unlock()
	controller.scheduleImageObservation(controller.Apps()[0])
	controller.mu.Lock()
	if controller.imageRefresh["media"] {
		controller.mu.Unlock()
		t.Fatal("matching full-slot schedule left refresh pinned")
	}
	controller.mu.Unlock()

	controller.mu.Lock()
	delete(controller.imageCache, "media")
	controller.imageRefresh["media"] = false
	controller.mu.Unlock()
	controller.invalidateObservation("media")
	controller.mu.Lock()
	token := controller.imageObserveToken["media"]
	epoch := controller.imageDeleteEpoch["media"]
	controller.imageObserveToken["media"]++
	controller.imageDeleteEpoch["media"]++
	controller.clearImageRefreshIfCurrentLocked("media", token, epoch)
	if !controller.imageRefresh["media"] {
		controller.mu.Unlock()
		t.Fatal("full-slot path cleared refresh after delete epoch")
	}
	controller.mu.Unlock()
}

func rolloutCallHas(calls []string, want string) bool {
	for _, call := range calls {
		if call == want {
			return true
		}
	}
	return false
}

func expireImageObservation(controller *Controller, appID string) {
	controller.mu.Lock()
	defer controller.mu.Unlock()
	cached := controller.imageCache[appID]
	cached.ObservedAt = time.Now().Add(-imageObservationTTL)
	controller.imageCache[appID] = cached
	controller.imageRefresh[appID] = false
}

func waitForImageObservation(t *testing.T, controller *Controller, appID string) {
	t.Helper()
	deadline := time.Now().Add(time.Second)
	idleSince := time.Time{}
	for time.Now().Before(deadline) {
		controller.mu.Lock()
		refreshing := controller.imageRefresh[appID]
		controller.mu.Unlock()
		if refreshing {
			idleSince = time.Time{}
			time.Sleep(time.Millisecond)
			continue
		}
		if idleSince.IsZero() {
			idleSince = time.Now()
		}
		if time.Since(idleSince) > 20*time.Millisecond {
			return
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatal("in-flight observation did not finish")
}

func TestPersistedDeploymentStoreWriteFailureKeepsPrior(t *testing.T) {
	t.Parallel()
	state := &uiMemoryAppState{}
	store := newPersistedDeploymentStore(state)
	ctx := context.Background()
	seed := Deployment{
		AppID: "media", AgentID: "agent-1", Image: "nginx:latest", Generation: "generation-1",
		Phase: PhaseActive, ImageDigest: "sha256:current",
		History: []DeploymentRevision{{Image: "nginx:latest", ImageDigest: "sha256:prior"}},
	}
	leased, err := store.AcquireLease(ctx, "media", 0, seed, time.Now().Add(time.Second))
	if err != nil {
		t.Fatal(err)
	}
	active := leased.Value
	active.Lease, active.LeaseUntil = "", time.Time{}
	if _, err := store.CompareAndSwap(ctx, "media", leased.Version, leased.Value.FencingToken, active); err != nil {
		t.Fatal(err)
	}
	state.deployErr = errors.New("storage.write failed")
	mutated := active
	mutated.ImageDigest = "sha256:latest"
	if _, err := store.CompareAndSwap(ctx, "media", leased.Version+1, leased.Value.FencingToken, mutated); err == nil {
		t.Fatal("write failure still swapped deployment")
	}
	state.deployErr = nil
	got, ok, err := store.Load(ctx, "media")
	if err != nil || !ok || got.Value.ImageDigest != "sha256:current" || len(got.Value.History) != 1 || got.Value.History[0].ImageDigest != "sha256:prior" {
		t.Fatalf("failed write mutated history: %#v ok=%v err=%v", got, ok, err)
	}
}

func TestAppUIUpdateReconcilesExpiredCleanupPendingDeployment(t *testing.T) {
	store := NewDeploymentStore()
	store.Put(Deployment{
		AppID: "media", AgentID: "agent-1", InstanceID: "new", Image: "nginx:latest",
		Phase: PhaseCleanupPending, FencingToken: 1, Lease: "expired", LeaseUntil: time.Now().Add(-time.Minute),
		PriorInstance: "new", PriorImage: "nginx:latest", PriorDigest: "sha256:current", ImageDigest: "sha256:latest",
	})
	controller := &Controller{uiRollout: Rollout{
		Store: store, Executor: &uiTestRollout{}, Auditor: AuditorFunc(func(AuditRecord) {}),
	}}
	if err := controller.reconcileAppUpdate(t.Context(), "media"); err != nil {
		t.Fatalf("reconcileAppUpdate() error = %v", err)
	}
	got, ok := store.Get("media")
	if !ok || got.Phase != PhaseActive || got.ImageDigest != "sha256:current" || got.Lease != "" {
		t.Fatalf("reconciled deployment = %+v, exists=%t", got, ok)
	}
}

func TestAppUIHighRiskComposeRequiresMatchingConfirm(t *testing.T) {
	t.Parallel()
	controller := newUIController(t)
	highRisk := "services:\n  web:\n    image: nginx:latest\n    privileged: true\n    cap_add:\n      - NET_ADMIN\n    volumes:\n      - /host:/data\n"
	before := cloneApps(controller.Apps())

	denied := httptest.NewRecorder()
	controller.ServeHTTP(denied, uiJSONRequest(http.MethodPost, "/api/apps", `{"id":"media","agent_id":"agent-1","compose":`+jsonString(highRisk)+`}`))
	if denied.Code != http.StatusBadRequest || !strings.Contains(denied.Body.String(), ErrInvalidPreview.Error()) {
		t.Fatalf("unconfirmed high-risk status=%d body=%s", denied.Code, denied.Body.String())
	}
	if len(controller.Apps()) != len(before) {
		t.Fatalf("unconfirmed high-risk mutated apps=%#v", controller.Apps())
	}
	var deniedPayload struct {
		Preview riskPreviewView `json:"preview"`
	}
	if err := json.Unmarshal(denied.Body.Bytes(), &deniedPayload); err != nil {
		t.Fatal(err)
	}
	if deniedPayload.Preview.Digest == "" || !previewHasRisk(deniedPayload.Preview, "privileged") || !previewHasRisk(deniedPayload.Preview, "host-mount") || !previewHasRisk(deniedPayload.Preview, "capability") {
		t.Fatalf("unconfirmed high-risk preview=%#v", deniedPayload.Preview)
	}

	preview := httptest.NewRecorder()
	controller.ServeHTTP(preview, uiJSONRequest(http.MethodPost, "/api/apps/preview", `{"id":"media","agent_id":"agent-1","compose":`+jsonString(highRisk)+`}`))
	if preview.Code != http.StatusOK {
		t.Fatalf("preview status=%d body=%s", preview.Code, preview.Body.String())
	}
	var previewPayload struct {
		Preview riskPreviewView `json:"preview"`
	}
	if err := json.Unmarshal(preview.Body.Bytes(), &previewPayload); err != nil {
		t.Fatal(err)
	}
	if previewPayload.Preview.Digest == "" || previewPayload.Preview.Digest != deniedPayload.Preview.Digest {
		t.Fatalf("preview digest=%q denied=%q", previewPayload.Preview.Digest, deniedPayload.Preview.Digest)
	}

	mismatch := httptest.NewRecorder()
	controller.ServeHTTP(mismatch, uiJSONRequest(http.MethodPost, "/api/apps", `{"id":"media","agent_id":"agent-1","compose":`+jsonString(highRisk)+`,"confirm":"deadbeef"}`))
	if mismatch.Code != http.StatusBadRequest || len(controller.Apps()) != len(before) {
		t.Fatalf("mismatched digest status=%d apps=%#v body=%s", mismatch.Code, controller.Apps(), mismatch.Body.String())
	}

	created := httptest.NewRecorder()
	controller.ServeHTTP(created, uiJSONRequest(http.MethodPost, "/api/apps", `{"id":"media","agent_id":"agent-1","compose":`+jsonString(highRisk)+`,"confirm":`+jsonString(previewPayload.Preview.Digest)+`}`))
	if created.Code != http.StatusOK {
		t.Fatalf("confirmed high-risk status=%d body=%s", created.Code, created.Body.String())
	}
	listed := decodeAppList(t, created.Body.Bytes())
	if len(listed) != 1 || listed[0].ID != "media" || listed[0].Status != OpsStatusRunning {
		t.Fatalf("confirmed high-risk view=%#v", listed)
	}

	current := "sha256:0123456789abcdef0123456789abcdef"
	latest := "sha256:fedcba9876543210fedcba9876543210"
	updating := newUIControllerWithOptions(t, uiControllerOptions{
		observer: &uiTestObserver{current: current, latest: latest},
		rollout:  &uiTestRollout{},
	})
	seeded := httptest.NewRecorder()
	updating.ServeHTTP(seeded, uiJSONRequest(http.MethodPost, "/api/apps", `{"id":"media","agent_id":"agent-1","compose":`+jsonString(highRisk)+`,"confirm":`+jsonString(previewPayload.Preview.Digest)+`}`))
	if seeded.Code != http.StatusOK {
		t.Fatalf("update seed status=%d body=%s", seeded.Code, seeded.Body.String())
	}
	emptyUpdate := httptest.NewRecorder()
	updating.ServeHTTP(emptyUpdate, uiJSONRequest(http.MethodPost, "/api/apps/media/update", `{}`))
	if emptyUpdate.Code != http.StatusOK {
		t.Fatalf("empty high-risk update status=%d body=%s", emptyUpdate.Code, emptyUpdate.Body.String())
	}
	if !strings.Contains(updating.Apps()[0].Compose, "nginx:latest") {
		t.Fatalf("empty POST mutated high-risk compose=%q", updating.Apps()[0].Compose)
	}
	unconfirmedUpdate := httptest.NewRecorder()
	updating.ServeHTTP(unconfirmedUpdate, uiJSONRequest(http.MethodPost, "/api/apps/media/update", `{"services":[{"name":"web","tag":"1.27.2"}]}`))
	if unconfirmedUpdate.Code != http.StatusBadRequest {
		t.Fatalf("unconfirmed update status=%d body=%s", unconfirmedUpdate.Code, unconfirmedUpdate.Body.String())
	}
	if !strings.Contains(updating.Apps()[0].Compose, "nginx:latest") {
		t.Fatalf("unconfirmed tag update mutated compose=%q", updating.Apps()[0].Compose)
	}
	var updatePreview struct {
		Preview riskPreviewView `json:"preview"`
	}
	if err := json.Unmarshal(unconfirmedUpdate.Body.Bytes(), &updatePreview); err != nil {
		t.Fatal(err)
	}
	if updatePreview.Preview.Digest == "" {
		t.Fatalf("unconfirmed tag update preview=%#v", updatePreview.Preview)
	}
	confirmedUpdate := httptest.NewRecorder()
	updating.ServeHTTP(confirmedUpdate, uiJSONRequest(http.MethodPost, "/api/apps/media/update", `{"services":[{"name":"web","tag":"1.27.2"}],"confirm":`+jsonString(updatePreview.Preview.Digest)+`}`))
	if confirmedUpdate.Code != http.StatusOK {
		t.Fatalf("confirmed update status=%d body=%s", confirmedUpdate.Code, confirmedUpdate.Body.String())
	}
	if serviceImageRef(updating.Apps()[0].Compose, "web") != "nginx:1.27.2" {
		t.Fatalf("confirmed high-risk tag=%q", serviceImageRef(updating.Apps()[0].Compose, "web"))
	}
}

func previewHasRisk(preview riskPreviewView, kind string) bool {
	for _, item := range preview.Items {
		if item.Kind == kind {
			return true
		}
	}
	return false
}

func TestAppUIManualUpdateFollowsFloatingDigest(t *testing.T) {
	t.Parallel()
	current := "sha256:0123456789abcdef0123456789abcdef"
	latest := "sha256:fedcba9876543210fedcba9876543210"
	controller := newUIControllerWithOptions(t, uiControllerOptions{
		observer: &uiTestObserver{current: current, latest: latest},
		rollout:  &uiTestRollout{},
	})
	created := httptest.NewRecorder()
	controller.ServeHTTP(created, uiJSONRequest(http.MethodPost, "/api/apps", `{"id":"media","agent_id":"agent-1","compose":"services:\n  web:\n    image: nginx:latest\n"}`))
	if created.Code != http.StatusOK {
		t.Fatalf("create status=%d body=%s", created.Code, created.Body.String())
	}
	waitForDeployment(t, controller, "media", func(deployment Deployment) bool {
		return deployment.ImageDigest == current && deployment.AvailableDigest == latest
	})
	listed := httptest.NewRecorder()
	controller.ServeHTTP(listed, uiRequest(http.MethodGet, "/api/apps?agent_id=agent-1", ""))
	apps := decodeAppList(t, listed.Body.Bytes())
	if listed.Code != http.StatusOK || len(apps) != 1 || apps[0].Notice != OpsStatusUpdateAvailable {
		t.Fatalf("floating digest view=%#v body=%s", apps, listed.Body.String())
	}
	if len(apps[0].ServiceImages) != 1 || !apps[0].ServiceImages[0].Update || apps[0].ServiceImages[0].DefaultTag != "latest" {
		t.Fatalf("floating digest candidate=%#v", apps[0].ServiceImages)
	}
	if len(apps[0].ServiceImages[0].Candidates) != 1 || !apps[0].ServiceImages[0].Candidates[0].Digest || apps[0].ServiceImages[0].Candidates[0].Tag != "latest" {
		t.Fatalf("digest candidate=%#v", apps[0].ServiceImages[0].Candidates)
	}

	empty := httptest.NewRecorder()
	controller.ServeHTTP(empty, uiJSONRequest(http.MethodPost, "/api/apps/media/update", `{}`))
	if empty.Code != http.StatusOK {
		t.Fatalf("empty update status=%d body=%s", empty.Code, empty.Body.String())
	}
	if record, ok := controllerDeployment(controller, "media"); !ok || record.ImageDigest == latest {
		t.Fatalf("empty POST published digest: %#v ok=%v", record, ok)
	}

	updated := httptest.NewRecorder()
	controller.ServeHTTP(updated, uiJSONRequest(http.MethodPost, "/api/apps/media/update", `{"services":[{"name":"web","tag":"latest"}]}`))
	if updated.Code != http.StatusOK {
		t.Fatalf("same-tag latest update status=%d body=%s", updated.Code, updated.Body.String())
	}
	got, ok := controllerDeployment(controller, "media")
	if !ok || got.ImageDigest != latest {
		t.Fatalf("same-tag latest did not follow digest: %#v ok=%v", got, ok)
	}
	if serviceImageRef(controller.Apps()[0].Compose, "web") != "nginx:latest" {
		t.Fatalf("floating tag rewritten: %q", controller.Apps()[0].Compose)
	}
}

func TestAppUIManualDigestUpdateRepairsStaleDeployment(t *testing.T) {
	t.Parallel()
	current, latest := "sha256:old", "sha256:new"
	executor := &uiTestRollout{}
	controller := newUIControllerWithOptions(t, uiControllerOptions{
		observer: &uiTestObserver{current: current, latest: latest}, rollout: executor,
	})
	created := uiDeployCompose(t, controller, "media", "agent-1", "services:\n  web:\n    image: example/worker:latest\n")
	if created.Code != http.StatusOK {
		t.Fatal(created.Body.String())
	}
	waitForDeployment(t, controller, "media", func(d Deployment) bool { return d.AvailableDigest == latest })
	unlock := controller.lockImageUpdate("media")
	record, _, err := controller.uiRollout.Store.Load(context.Background(), "media")
	if err != nil {
		t.Fatal(err)
	}
	record.Value.ImageDigest, record.Value.AvailableDigest = latest, ""
	_, err = controller.uiRollout.Store.CompareAndSwap(context.Background(), "media", record.Version, record.Value.FencingToken, record.Value)
	unlock()
	if err != nil {
		t.Fatal(err)
	}
	controller.storeServiceDigest("media", ServiceImage{Name: "web", Image: "example/worker:latest"}, current, latest)
	detail := httptest.NewRecorder()
	controller.ServeHTTP(detail, uiRequest(http.MethodGet, "/api/apps/media", ""))
	view := decodeAppDetail(t, detail.Body.Bytes())
	if !view.ServiceImages[0].Update {
		t.Errorf("actual old image lost its candidate: %#v", view.ServiceImages[0])
	}
	updated := httptest.NewRecorder()
	controller.ServeHTTP(updated, uiJSONRequest(http.MethodPost, "/api/apps/media/update", `{"services":[{"name":"web","tag":"latest"}]}`))
	if updated.Code != http.StatusOK {
		t.Fatalf("stale deployment update: %d %s", updated.Code, updated.Body.String())
	}
	if len(executor.started) != 1 {
		t.Fatalf("published %d times", len(executor.started))
	}
	repeated := httptest.NewRecorder()
	controller.ServeHTTP(repeated, uiJSONRequest(http.MethodPost, "/api/apps/media/update", `{"services":[{"name":"web","tag":"latest"}]}`))
	if repeated.Code != http.StatusOK || len(executor.started) != 1 {
		t.Fatalf("already current confirmation: %d %s, published %d times", repeated.Code, repeated.Body.String(), len(executor.started))
	}
}

func TestAppUIDetailListsFrpcHubTagsAndMiaospeedDigest(t *testing.T) {
	t.Parallel()
	miaospeedCurrent := "sha256:0123456789abcdef0123456789abcdef"
	miaospeedLatest := "sha256:c170021a597490ffd29c96426440c394b65333bc67ac557d8a0e30569765bba9"
	executor := &uiTestRollout{}
	controller := newUIControllerWithOptions(t, uiControllerOptions{
		observer: &uiTestObserver{
			tagsByImage: map[string][]string{
				"fatedier/frpc:v0.68.1": {"v0.68.1", "v0.71.0", "v0.71.1", "latest"},
			},
			digestByImage: map[string]uiTestDigest{
				"fatedier/frpc:v0.68.1": {current: "sha256:frpc", latest: "sha256:frpc"},
				"example/worker:latest": {current: miaospeedCurrent, latest: miaospeedLatest},
			},
		},
		rollout: executor,
	})
	created := httptest.NewRecorder()
	controller.ServeHTTP(created, uiJSONRequest(http.MethodPost, "/api/apps", `{"id":"proxy","agent_id":"agent-1","compose":"services:\n  frpc:\n    image: fatedier/frpc:v0.68.1\n  miaospeed:\n    image: example/worker:latest\n"}`))
	if created.Code != http.StatusOK {
		t.Fatalf("create status=%d body=%s", created.Code, created.Body.String())
	}
	if len(controller.Apps()) != 1 || AutoUpdateEnabled(controller.Apps()[0].AutoUpdate) {
		t.Fatalf("auto_update must default off: %#v", controller.Apps()[0].AutoUpdate)
	}
	controller.mu.Lock()
	delete(controller.imageCache, "proxy")
	controller.mu.Unlock()

	detail := httptest.NewRecorder()
	controller.ServeHTTP(detail, uiRequest(http.MethodGet, "/api/apps/proxy", ""))
	app := decodeAppDetail(t, detail.Body.Bytes())
	if detail.Code != http.StatusOK || app.Notice != OpsStatusUpdateAvailable {
		t.Fatalf("detail view=%#v body=%s", app, detail.Body.String())
	}
	if len(app.ServiceImages) != 2 {
		t.Fatalf("services=%#v", app.ServiceImages)
	}
	frpc := serviceViewByName(t, app.ServiceImages, "frpc")
	if frpc.Unknown || frpc.Listing != "" || frpc.DefaultTag != "v0.71.1" {
		t.Fatalf("frpc view=%#v", frpc)
	}
	got := make([]string, 0, len(frpc.Candidates))
	for _, candidate := range frpc.Candidates {
		got = append(got, candidate.Tag)
	}
	if strings.Join(got, ",") != "v0.71.1,v0.71.0" {
		t.Fatalf("frpc candidates=%v", got)
	}
	miaospeed := serviceViewByName(t, app.ServiceImages, "miaospeed")
	if !miaospeed.Update || len(miaospeed.Candidates) != 1 || !miaospeed.Candidates[0].Digest || miaospeed.Candidates[0].Tag != "latest" {
		t.Fatalf("miaospeed view=%#v", miaospeed)
	}

	updated := httptest.NewRecorder()
	controller.ServeHTTP(updated, uiJSONRequest(http.MethodPost, "/api/apps/proxy/update", `{"services":[{"name":"miaospeed","tag":"latest"}]}`))
	if updated.Code != http.StatusOK {
		t.Fatalf("miaospeed digest update status=%d body=%s", updated.Code, updated.Body.String())
	}
	if serviceImageRef(controller.Apps()[0].Compose, "miaospeed") != "example/worker:latest" {
		t.Fatalf("floating tag rewritten: %q", controller.Apps()[0].Compose)
	}
	if serviceImageRef(controller.Apps()[0].Compose, "frpc") != "fatedier/frpc:v0.68.1" {
		t.Fatalf("frpc tag rewritten: %q", controller.Apps()[0].Compose)
	}
	if len(executor.started) == 0 {
		t.Fatal("digest confirm did not publish a runtime app")
	}
	runtime := executor.started[len(executor.started)-1]
	if strings.Contains(runtime.Compose, "4.7.4") {
		t.Fatalf("published compose rewrote latest to semver: %q", runtime.Compose)
	}
	if serviceImageRef(runtime.Compose, "frpc") != "fatedier/frpc:v0.68.1" {
		t.Fatalf("published compose pinned or rewrote frpc: %q", runtime.Compose)
	}
	miaospeedRuntime := serviceImageRef(runtime.Compose, "miaospeed")
	if !strings.HasPrefix(miaospeedRuntime, "example/worker:latest") || !strings.Contains(miaospeedRuntime, miaospeedLatest) {
		t.Fatalf("published compose did not pin miaospeed digest: %q", runtime.Compose)
	}

	after := httptest.NewRecorder()
	controller.ServeHTTP(after, uiRequest(http.MethodGet, "/api/apps/proxy", ""))
	confirmed := decodeAppDetail(t, after.Body.Bytes())
	if after.Code != http.StatusOK {
		t.Fatalf("after-confirm status=%d body=%s", after.Code, after.Body.String())
	}
	miaospeed = serviceViewByName(t, confirmed.ServiceImages, "miaospeed")
	if miaospeed.Update || len(miaospeed.Candidates) != 0 || miaospeed.Message != serviceDigestCurrentMessage {
		t.Fatalf("miaospeed after confirm still advertised: %#v", miaospeed)
	}
}

func TestAppUIManualDigestUpdateDiscardsInFlightObservation(t *testing.T) {
	t.Parallel()
	current := "sha256:0123456789abcdef0123456789abcdef"
	latest := "sha256:fedcba9876543210fedcba9876543210"
	controller := newUIControllerWithOptions(t, uiControllerOptions{rollout: &uiTestRollout{}})
	created := uiDeployCompose(t, controller, "sample-app", "agent-1", "services:\n  sidecar:\n    image: registry.example.test/sidecar:v1.0.0\n  worker:\n    image: registry.example.test/worker:latest\n")
	if created.Code != http.StatusOK {
		t.Fatalf("create status=%d body=%s", created.Code, created.Body.String())
	}
	observer := &heldServiceDigestObserver{
		uiTestObserver: uiTestObserver{digestByImage: map[string]uiTestDigest{
			"registry.example.test/sidecar:v1.0.0": {current: "sha256:sidecar", latest: "sha256:sidecar"},
			"registry.example.test/worker:latest":  {current: current, latest: latest},
		}},
		started: make(chan struct{}), release: make(chan struct{}),
	}
	controller.uiImageObserver = observer
	app := controller.Apps()[0]
	controller.imageCache[app.ID] = cachedImageObservation{
		Image: app.Image, ObservedAt: time.Now(),
		DigestsByService: map[ServiceImage]cachedImageDigest{
			{Name: "worker", Image: "registry.example.test/worker:latest"}: {Current: current, Latest: latest},
		},
	}
	controller.imageRefresh[app.ID] = true
	token, epoch := controller.imageObserveToken[app.ID], controller.imageDeleteEpoch[app.ID]
	controller.imageSlots <- struct{}{}
	done := make(chan struct{})
	go func() {
		defer close(done)
		controller.observeImageInBackground(app, token, epoch)
	}()
	release := sync.OnceFunc(func() { close(observer.release) })
	t.Cleanup(release)
	select {
	case <-observer.started:
	case <-time.After(2 * time.Second):
		t.Fatal("background service digest observation did not start")
	}
	updated := httptest.NewRecorder()
	controller.ServeHTTP(updated, uiJSONRequest(http.MethodPost, "/api/apps/sample-app/update", `{"services":[{"name":"worker","tag":"latest"}]}`))
	if updated.Code != http.StatusOK {
		t.Fatalf("update status=%d body=%s", updated.Code, updated.Body.String())
	}
	release()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("background observation did not finish")
	}
	gotCurrent, gotLatest, ok := controller.cachedServiceDigest(app.ID, ServiceImage{Name: "worker", Image: "registry.example.test/worker:latest"})
	if !ok || gotCurrent != latest || gotLatest != latest {
		t.Fatalf("stale observation overwrote published digest: current=%q latest=%q cached=%v", gotCurrent, gotLatest, ok)
	}
	deployment, ok := controllerDeployment(controller, app.ID)
	if !ok || deployment.ImageDigest != latest || deployment.AvailableDigest != "" {
		t.Fatalf("stale observation changed published deployment: %#v exists=%v", deployment, ok)
	}
}

type heldServiceDigestObserver struct {
	uiTestObserver
	started chan struct{}
	release chan struct{}
}

func (observer *heldServiceDigestObserver) ObserveImage(ctx context.Context, app App) (UpdateObservation, error) {
	observed, err := observer.uiTestObserver.ObserveImage(ctx, app)
	if app.Image == "registry.example.test/worker:latest" {
		close(observer.started)
		select {
		case <-observer.release:
		case <-ctx.Done():
			return UpdateObservation{}, ctx.Err()
		}
	}
	return observed, err
}

func TestAppUIDetailFailedDigestCompareIsTemporary(t *testing.T) {
	t.Parallel()
	controller := newUIControllerWithOptions(t, uiControllerOptions{
		observer: &uiTestObserver{
			observeErr: errors.New("inspect unavailable"),
			tagsByImage: map[string][]string{
				"fatedier/frpc:v0.68.1": {"v0.68.1", "v0.71.1"},
			},
		},
	})
	created := httptest.NewRecorder()
	controller.ServeHTTP(created, uiJSONRequest(http.MethodPost, "/api/apps", `{"id":"proxy","agent_id":"agent-1","compose":"services:\n  frpc:\n    image: fatedier/frpc:v0.68.1\n  miaospeed:\n    image: example/worker:latest\n"}`))
	if created.Code != http.StatusOK {
		t.Fatalf("create status=%d body=%s", created.Code, created.Body.String())
	}
	controller.mu.Lock()
	delete(controller.imageCache, "proxy")
	controller.mu.Unlock()
	detail := httptest.NewRecorder()
	controller.ServeHTTP(detail, uiRequest(http.MethodGet, "/api/apps/proxy", ""))
	app := decodeAppDetail(t, detail.Body.Bytes())
	if detail.Code != http.StatusOK || len(app.ServiceImages) != 2 {
		t.Fatalf("detail status=%d body=%s", detail.Code, detail.Body.String())
	}
	miaospeed := serviceViewByName(t, app.ServiceImages, "miaospeed")
	if miaospeed.Unknown || miaospeed.Update || miaospeed.Listing != serviceListingFailed || miaospeed.Message != serviceListingFailedMessage {
		t.Fatalf("failed digest view=%#v", miaospeed)
	}
	if strings.Contains(detail.Body.String(), "候选未知") {
		t.Fatalf("failed digest still used unknown copy: %s", detail.Body.String())
	}
}

func TestAppUIDetailFailedTagListingIsTemporary(t *testing.T) {
	t.Parallel()
	controller := newUIControllerWithOptions(t, uiControllerOptions{
		observer: &uiTestObserver{listErr: errors.New("hub unavailable")},
	})
	created := httptest.NewRecorder()
	controller.ServeHTTP(created, uiJSONRequest(http.MethodPost, "/api/apps", `{"id":"media","agent_id":"agent-1","compose":"services:\n  web:\n    image: nginx:1.27.1\n"}`))
	if created.Code != http.StatusOK {
		t.Fatalf("create status=%d body=%s", created.Code, created.Body.String())
	}
	controller.mu.Lock()
	delete(controller.imageCache, "media")
	controller.mu.Unlock()
	detail := httptest.NewRecorder()
	controller.ServeHTTP(detail, uiRequest(http.MethodGet, "/api/apps/media", ""))
	app := decodeAppDetail(t, detail.Body.Bytes())
	if detail.Code != http.StatusOK || len(app.ServiceImages) != 1 {
		t.Fatalf("detail status=%d body=%s", detail.Code, detail.Body.String())
	}
	view := app.ServiceImages[0]
	if view.Unknown || view.Listing != serviceListingFailed || view.Message != serviceListingFailedMessage {
		t.Fatalf("failed listing view=%#v", view)
	}
	if strings.Contains(detail.Body.String(), "候选未知") {
		t.Fatalf("failed listing still used unknown copy: %s", detail.Body.String())
	}
}

func TestProjectServiceViewFloatingDigestCandidate(t *testing.T) {
	t.Parallel()
	app := App{
		ID:            "media",
		Image:         "nginx:latest",
		ServiceImages: []ServiceImage{{Name: "web", Image: "nginx:latest"}},
		Compose:       "services:\n  web:\n    image: nginx:latest\n",
	}
	views, hasUpdate := projectServiceViews(app, nil, map[string]serviceDigestState{"web": {Available: true}})
	if !hasUpdate || len(views) != 1 || !views[0].Update || views[0].DefaultTag != "latest" {
		t.Fatalf("digest-available view=%#v hasUpdate=%v", views, hasUpdate)
	}
	if len(views[0].Candidates) != 1 || !views[0].Candidates[0].Digest || views[0].Candidates[0].Tag != "latest" {
		t.Fatalf("digest candidate=%#v", views[0].Candidates)
	}
	hidden, noUpdate := projectServiceViews(app, nil, nil)
	if noUpdate || hidden[0].Update || len(hidden[0].Candidates) != 0 {
		t.Fatalf("digest-unavailable still advertised: %#v hasUpdate=%v", hidden, noUpdate)
	}
	current, currentUpdate := projectServiceViews(app, nil, map[string]serviceDigestState{"web": {Current: true}})
	if currentUpdate || current[0].Update || current[0].Message != serviceDigestCurrentMessage {
		t.Fatalf("current digest view=%#v hasUpdate=%v", current, currentUpdate)
	}
	failed, failedUpdate := projectServiceViews(app, nil, map[string]serviceDigestState{"web": {Failed: true}})
	if failedUpdate || failed[0].Update || failed[0].Unknown || failed[0].Listing != serviceListingFailed || failed[0].Message != serviceListingFailedMessage {
		t.Fatalf("failed digest view=%#v hasUpdate=%v", failed, failedUpdate)
	}
	ignored := app
	ignored.IgnoredUpdates = map[string][]string{"web": {"latest"}}
	skipped, skippedUpdate := projectServiceViews(ignored, nil, map[string]serviceDigestState{"web": {Available: true}})
	if skippedUpdate || skipped[0].Update {
		t.Fatalf("ignored latest still advertised: %#v hasUpdate=%v", skipped, skippedUpdate)
	}
}

func TestProjectServiceViewUnlockedFrpcIncludesHubMinorBump(t *testing.T) {
	t.Parallel()
	app := App{
		ID:    "proxy",
		Image: "fatedier/frpc:v0.68.1",
		ServiceImages: []ServiceImage{
			{Name: "frpc", Image: "fatedier/frpc:v0.68.1"},
			{Name: "miaospeed", Image: "example/worker:latest"},
		},
		Compose: "services:\n  frpc:\n    image: fatedier/frpc:v0.68.1\n  miaospeed:\n    image: example/worker:latest\n",
	}
	tags := map[string]serviceTagListing{
		"frpc": {Tags: []string{"v0.68.1", "v0.71.0", "v0.71.1", "latest"}, Known: true},
	}
	views, hasUpdate := projectServiceViews(app, tags, map[string]serviceDigestState{
		"miaospeed": {Available: true},
	})
	if !hasUpdate || len(views) != 2 {
		t.Fatalf("mixed view=%#v hasUpdate=%v", views, hasUpdate)
	}
	if views[0].Name != "frpc" || !views[0].Update || views[0].Unknown || views[0].Listing != "" {
		t.Fatalf("frpc view=%#v", views[0])
	}
	got := make([]string, 0, len(views[0].Candidates))
	for _, candidate := range views[0].Candidates {
		got = append(got, candidate.Tag)
	}
	if strings.Join(got, ",") != "v0.71.1,v0.71.0" {
		t.Fatalf("frpc candidates=%v", got)
	}
	if views[1].Name != "miaospeed" || !views[1].Update || len(views[1].Candidates) != 1 || !views[1].Candidates[0].Digest || views[1].Candidates[0].Tag != "latest" {
		t.Fatalf("miaospeed view=%#v", views[1])
	}
}

func TestProjectServiceViewFailedListingIsTemporary(t *testing.T) {
	t.Parallel()
	app := App{
		ID:            "media",
		Image:         "nginx:1.27.1",
		ServiceImages: []ServiceImage{{Name: "web", Image: "nginx:1.27.1"}},
	}
	failed, hasUpdate := projectServiceViews(app, map[string]serviceTagListing{"web": {Failed: true}}, nil)
	if hasUpdate || failed[0].Unknown || failed[0].Listing != serviceListingFailed || failed[0].Message != serviceListingFailedMessage {
		t.Fatalf("failed listing view=%#v hasUpdate=%v", failed, hasUpdate)
	}
	pending, pendingUpdate := projectServiceViews(app, nil, nil)
	if pendingUpdate || pending[0].Unknown || pending[0].Listing != serviceListingPending || pending[0].Message != serviceListingPendingMessage {
		t.Fatalf("pending listing view=%#v hasUpdate=%v", pending, pendingUpdate)
	}
}

func TestAppUIAutoUpdateTrueObserveFollowsDigest(t *testing.T) {
	t.Parallel()
	current := "sha256:0123456789abcdef0123456789abcdef"
	latest := "sha256:fedcba9876543210fedcba9876543210"
	controller := newUIControllerWithOptions(t, uiControllerOptions{
		observer: &uiTestObserver{current: current, latest: latest},
		rollout:  &uiTestRollout{},
	})
	created := httptest.NewRecorder()
	controller.ServeHTTP(created, uiJSONRequest(http.MethodPost, "/api/apps", `{"id":"media","agent_id":"agent-1","compose":"services:\n  web:\n    image: nginx:latest\n","auto_update":true}`))
	if created.Code != http.StatusOK {
		t.Fatalf("create status=%d body=%s", created.Code, created.Body.String())
	}
	waitForDeployment(t, controller, "media", func(deployment Deployment) bool {
		return deployment.ImageDigest == latest
	})
	listed := httptest.NewRecorder()
	controller.ServeHTTP(listed, uiRequest(http.MethodGet, "/api/apps?agent_id=agent-1", ""))
	apps := decodeAppList(t, listed.Body.Bytes())
	if len(apps) != 1 || apps[0].Notice == OpsStatusUpdateAvailable || !strings.Contains(apps[0].Version, "sha256:fedcba987654") {
		t.Fatalf("auto_update did not follow digest: %#v", apps)
	}
	got, ok := controllerDeployment(controller, "media")
	if !ok || got.ImageDigest != latest {
		t.Fatalf("auto_update digest=%#v ok=%v", got, ok)
	}
	if serviceImageRef(controller.Apps()[0].Compose, "web") != "nginx:latest" {
		t.Fatalf("floating tag rewritten: %q", controller.Apps()[0].Compose)
	}
}

func TestAppUIAutoUpdateAppliesCaretNotMajor(t *testing.T) {
	t.Parallel()
	controller := newUIControllerWithOptions(t, uiControllerOptions{
		observer: &uiTestObserver{tags: []string{"1.27.2", "2.0.0"}},
		rollout:  &uiTestRollout{},
	})
	created := httptest.NewRecorder()
	controller.ServeHTTP(created, uiJSONRequest(http.MethodPost, "/api/apps", `{"id":"media","agent_id":"agent-1","compose":"services:\n  web:\n    image: nginx:1.27.1\n","auto_update":true}`))
	if created.Code != http.StatusOK {
		t.Fatalf("create status=%d body=%s", created.Code, created.Body.String())
	}
	waitForServiceImage(t, controller, "media", "web", "nginx:1.27.2")
	if serviceImageRef(controller.Apps()[0].Compose, "web") == "nginx:2.0.0" {
		t.Fatal("auto_update applied major 2.0.0")
	}
}

func TestAppUIAutoUpdateSkipsPinnedAndIgnoredServices(t *testing.T) {
	t.Parallel()
	observer := &uiTestObserver{
		tagsByImage: map[string][]string{
			"nginx:1.27.1":  {"1.27.2", "2.0.0"},
			"postgres:16.3": {"16.4", "17.0"},
		},
	}
	controller := newUIControllerWithOptions(t, uiControllerOptions{
		observer: observer,
		rollout:  &uiTestRollout{},
	})
	created := httptest.NewRecorder()
	controller.ServeHTTP(created, uiJSONRequest(http.MethodPost, "/api/apps", `{"id":"media","agent_id":"agent-1","compose":"services:\n  web:\n    image: nginx:1.27.1\n  db:\n    image: postgres:16.3\n"}`))
	if created.Code != http.StatusOK {
		t.Fatalf("create status=%d body=%s", created.Code, created.Body.String())
	}
	waitForImageObservation(t, controller, "media")
	locked := httptest.NewRecorder()
	controller.ServeHTTP(locked, uiJSONRequest(http.MethodPost, "/api/apps/media/update", `{"locks":{"db":"16.3"},"ignore":[{"service":"web","tag":"1.27.2"}]}`))
	if locked.Code != http.StatusOK {
		t.Fatalf("lock/ignore status=%d body=%s", locked.Code, locked.Body.String())
	}
	enabled := httptest.NewRecorder()
	controller.ServeHTTP(enabled, uiJSONRequest(http.MethodPost, "/api/apps", `{"id":"media","agent_id":"agent-1","compose":"services:\n  web:\n    image: nginx:1.27.1\n  db:\n    image: postgres:16.3\n","auto_update":true}`))
	if enabled.Code != http.StatusOK {
		t.Fatalf("enable auto_update status=%d body=%s", enabled.Code, enabled.Body.String())
	}
	waitForImageObservation(t, controller, "media")
	if serviceImageRef(controller.Apps()[0].Compose, "web") != "nginx:1.27.1" {
		t.Fatalf("ignored web rewritten: %q", controller.Apps()[0].Compose)
	}
	if serviceImageRef(controller.Apps()[0].Compose, "db") != "postgres:16.3" {
		t.Fatalf("pinned db rewritten: %q", controller.Apps()[0].Compose)
	}
}

func TestAppUIAutoUpdateDisabledDoesNotRewriteCompose(t *testing.T) {
	t.Parallel()
	controller := newUIControllerWithOptions(t, uiControllerOptions{
		observer: &uiTestObserver{
			current: "sha256:0123456789abcdef0123456789abcdef",
			latest:  "sha256:fedcba9876543210fedcba9876543210",
			tags:    []string{"1.27.2", "2.0.0"},
		},
		rollout: &uiTestRollout{},
	})
	created := httptest.NewRecorder()
	controller.ServeHTTP(created, uiJSONRequest(http.MethodPost, "/api/apps", `{"id":"media","agent_id":"agent-1","compose":"services:\n  web:\n    image: nginx:1.27.1\n"}`))
	if created.Code != http.StatusOK {
		t.Fatalf("create status=%d body=%s", created.Code, created.Body.String())
	}
	waitForImageObservation(t, controller, "media")
	listed := httptest.NewRecorder()
	controller.ServeHTTP(listed, uiRequest(http.MethodGet, "/api/apps?agent_id=agent-1", ""))
	apps := decodeAppList(t, listed.Body.Bytes())
	if listed.Code != http.StatusOK || len(apps) != 1 || apps[0].Notice != OpsStatusUpdateAvailable {
		t.Fatalf("disabled auto_update hid notice: %#v", apps)
	}
	if serviceImageRef(controller.Apps()[0].Compose, "web") != "nginx:1.27.1" {
		t.Fatalf("disabled auto_update rewrote compose=%q", controller.Apps()[0].Compose)
	}
	record, ok := controllerDeployment(controller, "media")
	if ok && record.ImageDigest == "sha256:fedcba9876543210fedcba9876543210" && record.Phase == PhaseActive && record.InstanceID == "new" {
		t.Fatalf("disabled auto_update published digest: %#v", record)
	}
}

func TestAppUIAutoUpdateObserveDoesNotBlockManagementPage(t *testing.T) {
	current := "sha256:0123456789abcdef0123456789abcdef"
	latest := "sha256:fedcba9876543210fedcba9876543210"
	started := make(chan struct{}, 1)
	release := make(chan struct{})
	defer close(release)
	controller := newUIControllerWithOptions(t, uiControllerOptions{
		observer: &uiTestObserver{current: current, latest: latest},
		rollout:  &blockingUIRollout{started: started, release: release},
	})
	created := httptest.NewRecorder()
	controller.ServeHTTP(created, uiJSONRequest(http.MethodPost, "/api/apps", `{"id":"media","agent_id":"agent-1","compose":"services:\n  web:\n    image: nginx:latest\n","auto_update":true}`))
	if created.Code != http.StatusOK {
		t.Fatalf("create status=%d body=%s", created.Code, created.Body.String())
	}
	select {
	case <-started:
	case <-time.After(2 * time.Second):
		t.Fatal("auto_update observe did not start")
	}
	listed := httptest.NewRecorder()
	done := make(chan struct{})
	go func() {
		controller.ServeHTTP(listed, uiRequest(http.MethodGet, "/api/apps?agent_id=agent-1", ""))
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(500 * time.Millisecond):
		t.Fatal("management page blocked by auto_update observe")
	}
	if listed.Code != http.StatusOK {
		t.Fatalf("list status=%d body=%s", listed.Code, listed.Body.String())
	}
}

func TestAppUIListDoesNotBlockOnImageTagRefresh(t *testing.T) {
	started := make(chan struct{}, 2)
	release := make(chan struct{})
	defer close(release)
	controller := newUIControllerWithOptions(t, uiControllerOptions{
		config:   `{"apps":[{"id":"media","agent_id":"agent-1","compose":"services:\n  web:\n    image: nginx:1.27.1\n","generation":"generation-1"}]}`,
		observer: &blockingImageTagObserver{started: started, release: release},
	})

	listed := httptest.NewRecorder()
	done := make(chan struct{})
	go func() {
		controller.ServeHTTP(listed, uiRequest(http.MethodGet, "/api/apps?agent_id=agent-1", ""))
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(500 * time.Millisecond):
		t.Fatal("app list blocked on image tag refresh")
	}
	if listed.Code != http.StatusOK || len(decodeAppList(t, listed.Body.Bytes())) != 1 {
		t.Fatalf("list status=%d body=%s", listed.Code, listed.Body.String())
	}
	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("background image tag refresh did not start")
	}
}

func TestAppUIDetailBoundsImageRefreshWait(t *testing.T) {
	for _, kind := range []string{"tags", "digests"} {
		t.Run(kind, func(t *testing.T) {
			started := make(chan struct{}, 2)
			release := make(chan struct{})
			defer close(release)
			var observer ImageUpdateObserver = &blockingImageTagObserver{started: started, release: release}
			if kind == "digests" {
				observer = &blockingImageObserver{started: started, release: release}
			}
			controller := newUIControllerWithOptions(t, uiControllerOptions{
				config:   `{"apps":[{"id":"media","agent_id":"agent-1","compose":"services:\n  web:\n    image: nginx:latest\n  worker:\n    image: example/worker:latest\n","env":"MODE=fixture","generation":"generation-1"}]}`,
				observer: observer,
			})
			detail := httptest.NewRecorder()
			done := make(chan struct{})
			go func() {
				controller.ServeHTTP(detail, uiRequest(http.MethodGet, "/api/apps/media", ""))
				close(done)
			}()
			select {
			case <-done:
			case <-time.After(2 * time.Second):
				t.Fatal("detail blocked on registry checks instead of returning application data")
			}
			app := decodeAppDetail(t, detail.Body.Bytes())
			if detail.Code != http.StatusOK || app.ID != "media" || app.Env != "MODE=fixture" || len(app.ServiceImages) != 2 || app.Compose == "" {
				t.Fatalf("detail lost configuration while image checks were unavailable: status=%d", detail.Code)
			}
		})
	}
}

func TestAppUIKeepsComposeOpsWhenDigestDrifts(t *testing.T) {
	t.Parallel()
	current := "sha256:0123456789abcdef0123456789abcdef"
	latest := "sha256:fedcba9876543210fedcba9876543210"
	controller := newUIControllerWithOptions(t, uiControllerOptions{
		observer: &uiTestObserver{current: current, latest: latest, tags: nginxSemverTags()},
		rollout:  &uiTestRollout{},
	})
	created := httptest.NewRecorder()
	controller.ServeHTTP(created, uiJSONRequest(http.MethodPost, "/api/apps", `{"id":"media","agent_id":"agent-1","compose":"services:\n  web:\n    image: nginx:1.27.1\n"}`))
	if created.Code != http.StatusOK {
		t.Fatalf("create status=%d body=%s", created.Code, created.Body.String())
	}
	if createdApps := decodeAppList(t, created.Body.Bytes()); len(createdApps) != 1 || createdApps[0].Status != OpsStatusRunning || createdApps[0].Notice != OpsStatusUpdateAvailable {
		t.Fatalf("create response did not return immediately: %#v", createdApps)
	}
	record := waitForDeployment(t, controller, "media", func(deployment Deployment) bool {
		return deployment.ImageDigest == current && deployment.AvailableDigest == latest
	})
	refreshed := httptest.NewRecorder()
	controller.ServeHTTP(refreshed, uiRequest(http.MethodGet, "/api/apps?agent_id=agent-1", ""))
	refreshedApps := decodeAppList(t, refreshed.Body.Bytes())
	if len(refreshedApps) != 1 || refreshedApps[0].Notice != OpsStatusUpdateAvailable {
		t.Fatalf("background observation hid update notice: %#v", refreshedApps)
	}
	_, ok := controllerDeployment(controller, "media")
	if !ok || record.ImageDigest != current || record.AvailableDigest != latest {
		t.Fatalf("digest drift published without confirm: %#v ok=%v", record, ok)
	}

	stopped := httptest.NewRecorder()
	controller.ServeHTTP(stopped, uiJSONRequest(http.MethodPost, "/api/apps/media/stop", `{}`))
	if stopped.Code != http.StatusOK {
		t.Fatalf("stop status=%d body=%s", stopped.Code, stopped.Body.String())
	}
	listed := decodeAppList(t, stopped.Body.Bytes())
	if len(listed) != 1 || listed[0].Status != OpsStatusStopped || listed[0].Notice != OpsStatusUpdateAvailable {
		t.Fatalf("stop with digest drift view=%#v", listed)
	}
	if !hasAppAction(listed[0], OpsActionStart) || !hasAppAction(listed[0], OpsActionDelete) || !hasAppAction(listed[0], OpsActionUpdate) {
		t.Fatalf("stopped update view dropped start/delete/update: %#v", listed)
	}
	if hasAppAction(listed[0], OpsActionRollback) {
		t.Fatalf("stopped update view offered rollback: %#v", listed)
	}

	started := httptest.NewRecorder()
	controller.ServeHTTP(started, uiJSONRequest(http.MethodPost, "/api/apps/media/start", `{}`))
	if started.Code != http.StatusOK {
		t.Fatalf("start status=%d body=%s", started.Code, started.Body.String())
	}
	running := decodeAppList(t, started.Body.Bytes())
	if running[0].Status != OpsStatusRunning || running[0].Notice != OpsStatusUpdateAvailable || !hasAppAction(running[0], OpsActionRestart) {
		t.Fatalf("start with digest drift view=%#v", running)
	}

	restarted := httptest.NewRecorder()
	controller.ServeHTTP(restarted, uiJSONRequest(http.MethodPost, "/api/apps/media/restart", `{}`))
	if restarted.Code != http.StatusOK {
		t.Fatalf("restart status=%d body=%s", restarted.Code, restarted.Body.String())
	}

	denied := httptest.NewRecorder()
	controller.ServeHTTP(denied, uiJSONRequest(http.MethodPost, "/api/apps/media/delete", `{"confirm":""}`))
	if denied.Code != http.StatusBadRequest || len(controller.Apps()) != 1 {
		t.Fatalf("unconfirmed delete status=%d apps=%#v body=%s", denied.Code, controller.Apps(), denied.Body.String())
	}
	deleted := httptest.NewRecorder()
	controller.ServeHTTP(deleted, uiJSONRequest(http.MethodPost, "/api/apps/media/delete", `{"confirm":"media"}`))
	if deleted.Code != http.StatusOK || len(controller.Apps()) != 0 {
		t.Fatalf("confirmed delete status=%d apps=%#v body=%s", deleted.Code, controller.Apps(), deleted.Body.String())
	}
}

func waitForServiceImage(t *testing.T, controller *Controller, appID, service, image string) {
	t.Helper()
	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		app, ok := controller.appByID(appID)
		if ok && serviceImageRef(app.Compose, service) == image {
			return
		}
		time.Sleep(time.Millisecond)
	}
	app, _ := controller.appByID(appID)
	t.Fatalf("auto_update did not rewrite %s to %s: compose=%q", service, image, app.Compose)
}

func waitForDeployment(t *testing.T, controller *Controller, appID string, ready func(Deployment) bool) Deployment {
	t.Helper()
	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		if record, ok := controllerDeployment(controller, appID); ok && ready(record) {
			return record
		}
		time.Sleep(time.Millisecond)
	}
	record, _ := controllerDeployment(controller, appID)
	t.Fatalf("deployment observation did not reach expected state: %#v", record)
	return Deployment{}
}

func controllerDeployment(controller *Controller, appID string) (Deployment, bool) {
	if controller == nil || controller.uiRollout.Store == nil {
		return Deployment{}, false
	}
	record, ok, err := controller.uiRollout.Store.Load(context.Background(), appID)
	if err != nil || !ok {
		return Deployment{}, false
	}
	return record.Value, true
}

func TestProjectAppViewKeepsLifecycleOpsAlongsideUpdateNotice(t *testing.T) {
	t.Parallel()
	app := App{
		ID: "media", AgentID: "agent-1", Image: "nginx:1.27.1",
		ServiceImages: []ServiceImage{{Name: "web", Image: "nginx:1.27.1"}},
		Compose:       "services:\n  web:\n    image: nginx:1.27.1\n",
	}
	tags := map[string]serviceTagListing{"web": {Tags: nginxSemverTags(), Known: true}}
	deployment := Deployment{
		Phase: PhaseActive, ImageDigest: "sha256:current", AvailableDigest: "sha256:latest",
		History: []DeploymentRevision{{InstanceID: "old", Image: "old-image"}},
	}

	running := projectAppView(app, true, deployment, "sha256:latest", tags, nil)
	if running.Status != OpsStatusRunning || running.Notice != OpsStatusUpdateAvailable {
		t.Fatalf("running update view=%#v", running)
	}
	if !hasOpsAction(running.Actions, OpsActionUpdate) || !hasOpsAction(running.Actions, OpsActionStop) || !hasOpsAction(running.Actions, OpsActionRestart) || !hasOpsAction(running.Actions, OpsActionDelete) {
		t.Fatalf("running update dropped ops: %#v", running.Actions)
	}
	if !hasOpsAction(running.Actions, OpsActionRollback) {
		t.Fatalf("running update omitted rollback: %#v", running.Actions)
	}

	stopped := projectAppView(app, false, deployment, "sha256:latest", tags, nil)
	if stopped.Status != OpsStatusStopped || stopped.Notice != OpsStatusUpdateAvailable {
		t.Fatalf("stopped update view=%#v", stopped)
	}
	if !hasOpsAction(stopped.Actions, OpsActionStart) || !hasOpsAction(stopped.Actions, OpsActionDelete) || !hasOpsAction(stopped.Actions, OpsActionUpdate) {
		t.Fatalf("stopped update dropped start/delete/update: %#v", stopped.Actions)
	}
	if !hasOpsAction(stopped.Actions, OpsActionRollback) {
		t.Fatalf("stopped update omitted rollback: %#v", stopped.Actions)
	}

	withoutHistory := projectAppView(app, true, Deployment{Phase: PhaseActive, ImageDigest: "sha256:current", AvailableDigest: "sha256:latest"}, "sha256:latest", tags, nil)
	if hasOpsAction(withoutHistory.Actions, OpsActionRollback) {
		t.Fatalf("view without history offered rollback: %#v", withoutHistory.Actions)
	}

	enabled := true
	auto := app
	auto.AutoUpdate = &enabled
	ignored := projectAppView(auto, true, deployment, "sha256:latest", tags, nil)
	if ignored.Notice != OpsStatusUpdateAvailable || !hasOpsAction(ignored.Actions, OpsActionUpdate) {
		t.Fatalf("auto_update hid 有新版本: %#v", ignored)
	}

	pinned := app
	pinned.IgnoredUpdates = map[string][]string{"web": {"1.27.2", "1.28.0", "2.0.0"}}
	hidden := projectAppView(pinned, true, deployment, "sha256:latest", tags, nil)
	if hidden.Notice == OpsStatusUpdateAvailable || hasOpsAction(hidden.Actions, OpsActionUpdate) {
		t.Fatalf("ignored candidates still advertised: %#v", hidden)
	}
}

func TestAppUIPageSeparatesEngineStatusFromAppVersion(t *testing.T) {
	t.Parallel()
	page := httptest.NewRecorder()
	newUIController(t).ServeHTTP(page, uiRequest(http.MethodGet, "/", ""))
	html := page.Body.String()
	script := serveAppJSBundle(t, newUIController(t))
	if !strings.Contains(html, `id="engine-status"`) || !strings.Contains(html, "应用镜像版本") {
		t.Fatalf("page missing engine/app version split: %s", html)
	}
	for _, token := range []string{
		`className = "chip app-version"`,
		"api/apps/",
		"postAppAction",
		`dataset.action = "logs"`,
		"/logs",
		"有新版本",
		"app.notice",
		`className = "chip app-status-update"`,
		"确认高风险配置",
		"api/apps/preview",
		"privileged",
		"host-mount",
		"capability",
		"dataset.updateHint",
		"askServiceUpdate",
	} {
		if !strings.Contains(script, token) {
			t.Fatalf("app.js missing %q", token)
		}
	}
	if strings.Contains(script, "chip(engine") || strings.Contains(script, "engine.version") && strings.Contains(script, "app.version = engine") {
		t.Fatal("app.js still treats engine version as the app image version")
	}
}

func TestAppUIPageLabelsManagementAndAgentExecutionFaces(t *testing.T) {
	t.Parallel()
	html, err := appUIAssets.ReadFile("assets/ui/index.html")
	if err != nil {
		t.Fatal(err)
	}
	script := readAppJSBundle(t)
	page := string(html)
	js := string(script)
	if strings.Contains(page, "本地管理面") || strings.Contains(page, `class="face-summary"`) {
		t.Fatal("dedicated UI still leads with management/execution-face summary")
	}
	if strings.Contains(page, "Agent 执行面") {
		t.Fatal("first screen still presents Agent 执行面 as primary copy")
	}
	if !strings.Contains(page, `id="agent-select"`) || !strings.Contains(page, `data-agent-picker="workspace"`) || !strings.Contains(page, `class="ui-page-actions page-head-agent"`) {
		t.Fatal("node picker is no longer in the page head")
	}
	if !strings.Contains(page, `id="app-list"`) || !strings.Contains(page, `data-card-wall="apps"`) || !strings.Contains(page, `id="app-detail"`) {
		t.Fatal("page is missing card wall / 详情 regions")
	}
	templateStart := strings.Index(page, `id="app-card-template"`)
	templateEnd := strings.Index(page, `id="app-files-template"`)
	if templateStart < 0 || templateEnd <= templateStart {
		t.Fatal("card wall template is missing")
	}
	cardTemplate := page[templateStart:templateEnd]
	for _, want := range []string{
		`data-app-name`, `data-app-status`, `data-action="detail"`, "详情",
	} {
		if !strings.Contains(cardTemplate, want) {
			t.Fatalf("card template missing hook %q", want)
		}
	}
	if !strings.Contains(page, `id="detail-open"`) || !strings.Contains(js, "dataset.updateHint") {
		t.Fatal("open and update entries must stay reachable from the detail header and the row update hint")
	}
	for _, forbidden := range []string{"删除", "日志", "files-list", "compose-form", "http-form", "logs-view", `data-action="start"`, `data-action="stop"`, `data-action="restart"`} {
		if strings.Contains(cardTemplate, forbidden) {
			t.Fatalf("cards still expose %q as list primary", forbidden)
		}
	}
	if !strings.Contains(page, `id="app-execution-unavailable"`) || !strings.Contains(page, "该节点暂时无法执行应用") {
		t.Fatal("dedicated UI omits execution-unavailable guide")
	}
	if !strings.Contains(page, `id="app-node-empty"`) || !strings.Contains(page, `id="app-offline"`) || !strings.Contains(page, `id="engine-guide"`) {
		t.Fatal("dedicated UI omits node-first empty/offline/unready guides")
	}
	if !strings.Contains(page, `id="app-undeployed"`) || !strings.Contains(page, "请先到插件详情页部署执行面") {
		t.Fatal("empty copy does not tell the operator to deploy the execution face on the plugin detail page first")
	}
	if !strings.Contains(js, "api/apps?agent_id=") {
		t.Fatal("list load is not node-scoped")
	}
	for _, marker := range []string{"Agent 执行面 · 节点离线", "Agent 执行面 · 引擎未就绪", "Agent 执行面 · 执行面未就绪", "Agent 执行面 · ${app.status}", "Agent 执行面 · 有新版本"} {
		if strings.Contains(js, marker) {
			t.Fatalf("dedicated UI still prefixes status with %q", marker)
		}
	}
	renderStart := strings.Index(js, "const renderApp = (app, record) => {")
	renderEnd := strings.Index(js, "const fillCompose = (app, revision = composeDraft.revision) => {")
	if renderStart < 0 || renderEnd <= renderStart {
		t.Fatal("card renderer is missing")
	}
	listRender := js[renderStart:renderEnd]
	if !strings.Contains(listRender, `className = "ui-card app-card"`) {
		t.Fatal("application list is not a card wall")
	}
	if !strings.Contains(listRender, "[data-app-name]") || !strings.Contains(listRender, "[data-app-status]") {
		t.Fatal("card renderer does not fill name/status hooks")
	}
	if !strings.Contains(listRender, `textContent = "详情"`) || !strings.Contains(listRender, `[data-action="detail"]`) || !strings.Contains(listRender, "showDetail(app.id") {
		t.Fatal("cards do not open detail from 详情 or click")
	}
	if !strings.Contains(listRender, "dataset.updateHint") || !strings.Contains(listRender, "dataset.updateAvailable") || !strings.Contains(listRender, "record.updateAvailable") || !strings.Contains(js, "updateAvailable: appHasUpdate(app)") {
		t.Fatal("card renderer does not fill the update hint")
	}
	if !strings.Contains(js, `detailOpen.setAttribute("href", openURL)`) {
		t.Fatal("detail header cannot open an enabled HTTP entry")
	}
	if strings.Contains(listRender, `["start", "stop", "restart", "update"]`) {
		t.Fatal("card wall still exposes start/stop/restart as list primaries")
	}
	for _, forbidden := range []string{"删除", "日志", "mountAppFiles", "http-form", "openCreate("} {
		if strings.Contains(listRender, forbidden) {
			t.Fatalf("card wall still embeds %q", forbidden)
		}
	}
	runStart := strings.Index(js, "const runAppAction = async (app, action) => {")
	runEnd := strings.Index(js, "const actionGroups = (app, options = {}) => {")
	if runStart < 0 || runEnd <= runStart {
		t.Fatal("runAppAction is missing")
	}
	runFn := js[runStart:runEnd]
	logsGate := strings.Index(runFn, `action.id === "logs"`)
	logsOpen := strings.Index(runFn, `showDetail(app.id, "logs")`)
	logsPost := strings.Index(runFn, "postAppAction")
	if logsGate < 0 || logsOpen < 0 || logsOpen < logsGate {
		t.Fatal("logs action does not open the detail logs section")
	}
	if logsPost >= 0 && logsPost < logsGate {
		t.Fatal("logs still posts as a list RPC before opening detail")
	}
	logsReturn := strings.Index(runFn[logsOpen:], "return;")
	if logsReturn < 0 {
		t.Fatal("logs action does not return after opening detail")
	}
	logsBranch := runFn[logsGate : logsOpen+logsReturn]
	if strings.Contains(logsBranch, "已执行操作") || strings.Contains(logsBranch, "postAppAction") {
		t.Fatal("list page still treats logs as 已执行操作 RPC from the card")
	}
	if strings.Contains(js, "/panel-api/plugins/docker-app/configure") {
		t.Fatal("dedicated UI must not configure a second plugin instance")
	}
	if !strings.Contains(page, `id="detail-back"`) || !strings.Contains(page, "返回列表") {
		t.Fatal("detail view is missing a return to the card wall")
	}
}

func TestAppUIPageUsesSearchableAgentPickerAndViewportBreakpoints(t *testing.T) {
	t.Parallel()
	html, err := appUIAssets.ReadFile("assets/ui/index.html")
	if err != nil {
		t.Fatal(err)
	}
	script := readAppJSBundle(t)
	css := readAppCSSBundle(t)
	page := string(html)
	js := string(script)
	stylesheet := string(css)
	if strings.Contains(page, `<select id="agent-select"`) {
		t.Fatal("management page still uses a native agent <select>")
	}
	if strings.Contains(page, `class="toolbar-bar"`) || strings.Contains(stylesheet, ".toolbar-bar") {
		t.Fatal("node picker is still in a toolbar-bar")
	}
	contextStart := strings.Index(page, `id="app-context"`)
	guideStart := strings.Index(page, `id="engine-guide"`)
	workspaceStart := strings.Index(page, `id="app-workspace"`)
	if contextStart < 0 || guideStart < 0 || workspaceStart < 0 || !(contextStart < guideStart && guideStart < workspaceStart) {
		t.Fatal("engine-guide is not a sibling between context and workspace")
	}
	if !strings.Contains(page, OfficialInstallScript) {
		t.Fatal("engine-guide markup is missing the official install command")
	}
	if !strings.Contains(js, OfficialInstallScript) || !strings.Contains(js, "command.script || OFFICIAL_INSTALL_SCRIPT") {
		t.Fatal("script does not fall back to the official install command")
	}
	if !strings.Contains(js, "showUnreadyGuide") {
		t.Fatal("deploy no longer reveals the install guide when the engine is unready")
	}
	if !strings.Contains(page, `data-lang="yaml"`) || !strings.Contains(page, `data-lang="env"`) {
		t.Fatal("compose YAML/.env editors are missing highlighter shells")
	}
	for _, want := range []string{"highlightYaml", "highlightEnv", "mountCodeEditor", "indentCodeEditor", `event.key !== "Tab"`, "ctrlKey", "metaKey"} {
		if !strings.Contains(js, want) {
			t.Fatalf("script missing syntax highlighter %q", want)
		}
	}
	if !strings.Contains(js, "indentCodeEditor(textarea, event.shiftKey)") {
		t.Fatal("code editors do not intercept Tab indent")
	}
	if !strings.Contains(js, `event.key !== "s"`) || !strings.Contains(js, "composeForm.requestSubmit") || !strings.Contains(js, `#files-save`) {
		t.Fatal("Ctrl/Cmd+S does not save the file or Compose editor")
	}
	if strings.Contains(js, "候选未知") {
		t.Fatal("script still hardcodes 候选未知")
	}
	if !strings.Contains(stylesheet, "tok-key") || !strings.Contains(stylesheet, ".code-editor") {
		t.Fatal("stylesheet missing syntax highlighter colors")
	}
	selection := cssRule(stylesheet, ".code-editor__input::selection")
	if selection == "" {
		t.Fatal("YAML/.env editors are missing a selection rule")
	}
	if strings.Contains(selection, "color: transparent") || !strings.Contains(selection, "-webkit-text-fill-color: var(--ui-text)") {
		t.Fatal("selected YAML/.env text is still invisible")
	}
	if !strings.Contains(stylesheet, "max-height: 22rem") || !strings.Contains(stylesheet, "max-height: 14rem") || !strings.Contains(stylesheet, "field-sizing: fixed") {
		t.Fatal("YAML/.env editors can still grow with content instead of scrolling")
	}
	headStart := strings.Index(page, `class="page-head ui-page-head app-commandbar"`)
	headEnd := strings.Index(page, `id="app-loading"`)
	if headStart < 0 || headEnd < 0 || headEnd < headStart {
		t.Fatal("page is missing page-head / loading regions")
	}
	head := page[headStart:headEnd]
	for _, want := range []string{
		`id="agent-select"`,
		`data-agent-picker="workspace"`,
		`class="agent-search-select"`,
		`class="ui-page-actions page-head-agent"`,
		`id="engine-status"`,
	} {
		if !strings.Contains(head, want) {
			t.Fatalf("page-head missing agent picker markup %q", want)
		}
	}
	for _, want := range []string{
		`id="app-context"`,
		`class="context-region"`,
		`class="state-panel ui-empty"`,
		`id="app-undeployed"`,
		`id="app-node-empty"`,
		`id="app-offline"`,
		`id="app-execution-unavailable"`,
		`id="engine-guide"`,
		`id="app-workspace"`,
		`class="workspace-region"`,
	} {
		if !strings.Contains(page, want) {
			t.Fatalf("page missing layout region %q", want)
		}
	}
	for _, want := range []string{
		"mountAgentSearchSelect",
		"搜索节点",
		"最近活跃",
		"/panel-api/agents",
		"/panel-api/plugins/docker-app",
		"agentPicker.onChange",
		"引擎就绪",
		"引擎未就绪",
	} {
		if !strings.Contains(js, want) {
			t.Fatalf("script missing agent picker behavior %q", want)
		}
	}
	for _, want := range []string{
		".agent-search-select",
		"@media (max-width: 720px)",
		"@media (min-width: 1920px)",
		"@media (min-width: 2560px)",
		"@media (min-width: 3840px)",
		"width: calc(100% - 2.5rem)",
	} {
		if !strings.Contains(stylesheet, want) {
			t.Fatalf("stylesheet missing viewport rule %q", want)
		}
	}
	if strings.Contains(stylesheet, "min(52rem") || strings.Contains(stylesheet, "min(64rem") || strings.Contains(stylesheet, "min(880px") {
		t.Fatal("stylesheet still caps main at 52rem, 64rem, or 880px")
	}
	assertConsoleSkin(t, page, js, stylesheet)
	workspaceHead := cssRule(stylesheet, ".workspace-head")
	if strings.Contains(workspaceHead, "space-between") {
		t.Fatal(".workspace-head still uses space-between to fill main")
	}
	if !strings.Contains(workspaceHead, "justify-content: flex-start") {
		t.Fatal(".workspace-head is not a left-aligned operation group")
	}
	createForm := cssRule(stylesheet, "#create-form")
	if !strings.Contains(createForm, "max-width: none") {
		t.Fatal("#create-form does not offer the full editor width")
	}
	appList := cssRule(stylesheet, ".app-list")
	if !strings.Contains(appList, "display: grid") || !strings.Contains(appList, "repeat(auto-fill, minmax(") {
		t.Fatal("application inventory must be a responsive card wall")
	}
	workspaceLayout := cssRule(stylesheet, ".workspace-layout")
	if !strings.Contains(workspaceLayout, "grid-template-columns: minmax(") {
		t.Fatal("workspace must pair the inventory with a detail work area")
	}
	if !strings.Contains(stylesheet, ".app-list { max-height: none; }") {
		t.Fatal("narrow application list must release its bounded scroll height")
	}
	refresh := cssRule(stylesheet, "#workspace-refresh")
	if !strings.Contains(refresh, "justify-self: start") || !strings.Contains(refresh, "width: auto") {
		t.Fatal("refresh is still a stretched node-grid child")
	}
	if !strings.Contains(page, `class="node-strip"`) {
		t.Fatal("refresh is not beside the node picker")
	}
	selectedMark := cssRule(stylesheet, `.files-list li[aria-selected="true"] .files-list-name::before`)
	if !strings.Contains(selectedMark, "var(--ui-primary") || !strings.Contains(selectedMark, "background-image") {
		t.Fatal("selected file row does not check the leading control")
	}
	for _, want := range []string{
		"font-size: 16px",
		"font-size: 17px",
		"font-size: 18px",
		"font-size: 19px",
		"max-width: 100rem",
	} {
		if !strings.Contains(stylesheet, want) {
			t.Fatalf("stylesheet missing wide-viewport rule %q", want)
		}
	}
	sdkText := ErrTypedHandlesUnavailable.Error()
	if strings.Contains(page, sdkText) || strings.Contains(js, sdkText) || strings.Contains(stylesheet, sdkText) {
		t.Fatal("management page still exposes the typed-handles SDK sentence")
	}
	renderStart := strings.Index(js, "const renderWorkspace = async () => {")
	loadEngineCall := strings.Index(js, "engine = await loadEngine(forceRefresh);")
	if renderStart < 0 || loadEngineCall < 0 || loadEngineCall < renderStart {
		t.Fatal("renderWorkspace no longer loads the engine")
	}
	beforeLoad := js[renderStart:loadEngineCall]
	for _, want := range []string{
		"workspaceNode.hidden = true",
		"renderApps([])",
		"closeCreate()",
		`showStatus("", false)`,
	} {
		if !strings.Contains(beforeLoad, want) {
			t.Fatalf("app.js does not clear workspace before loadEngine: missing %q", want)
		}
	}
	catchStart := strings.Index(js[loadEngineCall:], "catch (error)")
	if catchStart < 0 {
		t.Fatal("loadEngine failure is not handled inside renderWorkspace")
	}
	loadCatch := js[loadEngineCall:]
	endCatch := strings.Index(loadCatch, "engineReady = engine?.ready === true;")
	if endCatch < 0 {
		t.Fatal("renderWorkspace lost the ready projection after loadEngine")
	}
	if strings.Contains(loadCatch[:endCatch], "showStatus(error.message") {
		t.Fatal("loadEngine failure still writes the error payload into #app-status")
	}
	if !strings.Contains(loadCatch[:endCatch], `showContext(error.denied ? "denied" : "detection-failed")`) {
		t.Fatal("engine failure must distinguish explicit permission denial from unknown probe failure")
	}
	assertLoadAgentsKeepsDeployedInstanceTargets(t, page, js)
}

func assertLoadAgentsKeepsDeployedInstanceTargets(t *testing.T, page, script string) {
	t.Helper()
	start := strings.Index(script, "const loadAgents = async () => {")
	end := strings.Index(script, "agentPicker.onChange")
	if start < 0 || end <= start {
		t.Fatal("loadAgents is missing")
	}
	load := script[start:end]
	for _, want := range []string{
		"/panel-api/agents",
		"/panel-api/plugins/docker-app",
		"plugin.instances",
		"instance.targets",
		`agent.is_local !== true`,
		`agent.mode !== "local"`,
		"agentsCache = remotes.filter((agent) => deployed.has(agent.id))",
	} {
		if !strings.Contains(load, want) {
			t.Fatalf("loadAgents missing %q", want)
		}
	}
	if strings.Contains(load, "configure") {
		t.Fatal("loadAgents still configures docker-app onto agents")
	}
	if strings.Contains(load, "? remotes") || strings.Contains(load, ": remotes") || strings.Contains(load, "|| remotes") {
		t.Fatal("loadAgents treats all remotes as operable when the deployed list is empty")
	}
	if !strings.Contains(script, `showContext(agentsCache.length ? "empty" : "undeployed")`) {
		t.Fatal("empty deployed list does not lock the picker and workspace")
	}
	if !strings.Contains(page, `id="app-undeployed"`) || !strings.Contains(page, "请先到插件详情页部署执行面") || !strings.Contains(page, "再回到本页部署或改动 Compose") {
		t.Fatal("empty copy does not tell the operator to deploy the execution face on the plugin detail page first")
	}
	if !strings.Contains(script, "请先在插件详情页部署执行面") {
		t.Fatal("empty picker copy does not point at the plugin detail page")
	}
}

func assertConsoleSkin(t *testing.T, page, script, style string) {
	t.Helper()
	if strings.Contains(style, "#d94880") || strings.Contains(style, "#f4a0c0") || strings.Contains(style, "#f5f4f2") {
		t.Fatal("stylesheet still contains sakura theme colors")
	}
	if strings.Contains(page, `data-theme="sakura-day"`) || strings.Contains(style, `[data-theme="sakura-day"]`) {
		t.Fatal("page still uses sakura-day as the rendered theme")
	}
	if !strings.Contains(page, `data-theme="light"`) {
		t.Fatal("page default theme is not light")
	}
	if !strings.Contains(page, `data-theme-mode="host"`) {
		t.Fatal("page does not follow the host theme mode")
	}
	if !strings.Contains(page, `src="ui-kit.js"`) || !strings.Contains(page, `href="ui-kit.css"`) {
		t.Fatal("page does not load the shared ui-kit")
	}
	if !strings.Contains(style, "var(--ui-primary)") || !strings.Contains(style, "var(--ui-text)") {
		t.Fatal("stylesheet does not use ui-kit tokens")
	}
	if strings.Contains(style, `[data-theme=`) {
		t.Fatal("stylesheet duplicates theme blocks instead of using ui-kit")
	}
	if strings.Contains(script, "applyHostTheme") {
		t.Fatal("script still owns host theme mapping instead of ui-kit")
	}
}

func cssRule(css, selector string) string {
	needle := selector + " {"
	start := strings.Index(css, needle)
	if start < 0 {
		return ""
	}
	rest := css[start:]
	end := strings.Index(rest, "}")
	if end < 0 {
		return rest
	}
	return rest[:end]
}

func assertFilesManagerPage(t *testing.T) {
	t.Helper()
	htmlBytes, err := appUIAssets.ReadFile("assets/ui/index.html")
	if err != nil {
		t.Fatal(err)
	}
	scriptBytes := readAppJSBundle(t)
	cssBytes := readAppCSSBundle(t)
	html := string(htmlBytes)
	js := string(scriptBytes)
	style := string(cssBytes)

	templateStart := strings.Index(html, `id="app-files-template"`)
	if templateStart < 0 {
		t.Fatal("files template is missing")
	}
	template := html[templateStart:]
	if end := strings.Index(template, "</template>"); end > 0 {
		template = template[:end+len("</template>")]
	}
	mountsStart := strings.Index(template, `id="files-mounts"`)
	toolbarStart := strings.Index(template, `class="files-toolbar"`)
	transfersStart := strings.Index(template, `id="files-transfers"`)
	listStart := strings.Index(template, `id="files-list"`)
	editorStart := strings.Index(template, `id="files-editor"`)
	if mountsStart < 0 || toolbarStart < 0 || transfersStart < 0 || listStart < 0 || editorStart < 0 ||
		!(mountsStart < toolbarStart && toolbarStart < transfersStart && transfersStart < listStart && listStart < editorStart) {
		t.Fatal("files mounts/toolbar/transfers/list/editor layout order is invalid")
	}
	if strings.Contains(template, `id="files-selection"`) {
		t.Fatal("legacy intermediate files-selection bar should be removed in favor of direct-click and inline row actions")
	}
	for _, want := range []string{
		`id="files-breadcrumb"`,
		`aria-label="工作区路径"`,
		`id="files-up"`,
		"上一级",
		`id="files-search"`,
		`id="files-mkdir"`,
		`id="files-new-text"`,
		`id="files-upload"`,
		`multiple`,
		`id="files-drop-overlay"`,
		`<dialog id="files-mkdir-dialog" class="ui-dialog files-dialog"`,
		`id="files-new-dialog"`,
		`id="files-rename-dialog"`,
		`id="files-editor-expand"`,
		`id="files-editor-download"`,
		`id="files-editor-close"`,
		`id="files-text-pane"`,
		`id="files-binary-card"`,
		`id="files-binary-download"`,
		`id="files-binary-replace"`,
		`id="files-binary-rename"`,
		`id="files-binary-delete"`,
		`id="files-save"`,
	} {
		if !strings.Contains(template, want) {
			t.Fatalf("files template missing %q", want)
		}
	}

	parentStart := strings.Index(js, "const parentWorkspacePath = (path) => {")
	parentEnd := strings.Index(js, "const looksLikeText = (value) => {")
	if parentStart < 0 || parentEnd <= parentStart {
		t.Fatal("parentWorkspacePath is missing")
	}
	parentFn := js[parentStart:parentEnd]
	if strings.Contains(parentFn, `".."`) || strings.Contains(parentFn, "'..'") {
		t.Fatal("breadcrumb up uses .. host paths")
	}

	crumbStart := strings.Index(js, "const renderBreadcrumb = () => {")
	crumbEnd := strings.Index(js, "const openFile = async (path, name) => {")
	if crumbStart < 0 || crumbEnd <= crumbStart {
		t.Fatal("renderBreadcrumb is missing")
	}
	crumbFn := js[crumbStart:crumbEnd]
	if !strings.Contains(crumbFn, `addCrumb("工作区", ".", parts.length === 0)`) {
		t.Fatal("breadcrumb is missing the workspace root")
	}
	if !strings.Contains(crumbFn, `button.addEventListener("click", () => { if (snapshotCurrent(snapshot)) requestList(path); })`) {
		t.Fatal("breadcrumb cannot return to a parent directory")
	}
	if !strings.Contains(crumbFn, "upBtn.hidden = currentPath === \".\"") {
		t.Fatal("上一级 is not bound to the current breadcrumb path")
	}
	if !strings.Contains(js, "requestList(parentWorkspacePath(currentPath))") {
		t.Fatal("上一级 does not open the parent workspace directory")
	}

	renderEntriesStart := strings.Index(js, "const renderEntries = () => {")
	renderEntriesEnd := strings.Index(js, "const loadList = async (path, options = {}) => {")
	if renderEntriesStart < 0 || renderEntriesEnd <= renderEntriesStart {
		t.Fatal("renderEntries is missing")
	}
	renderEntriesFn := js[renderEntriesStart:renderEntriesEnd]
	for _, want := range []string{
		"if (!entryPath) return;",
		"if (entry.dir) requestList(entryPath)",
		"openEntry(entryPath",
		`dataset.fileAction = "rename"`,
		`dataset.fileAction = "download"`,
		`dataset.fileAction = "delete"`,
		"entry.mod_time",
	} {
		if !strings.Contains(renderEntriesFn, want) {
			t.Fatalf("renderEntries missing %q", want)
		}
	}

	// The editor owns the path it opened, so switching files while editing
	// never writes one file's draft into another path.
	if !strings.Contains(js, `let editorPath = "";`) {
		t.Fatal("the files editor does not record the path it opened")
	}
	entryStart := strings.Index(js, "const openEntry = async (path, name, owner, binding) => {")
	entryEnd := strings.Index(js, "const openNewFile = async (path, name, target) => {")
	if entryStart < 0 || entryEnd <= entryStart {
		t.Fatal("openEntry is missing")
	}
	entryFn := js[entryStart:entryEnd]
	if !strings.Contains(entryFn, "if (await openFile(path, name)) return;") || !strings.Contains(entryFn, "selectEntry(editorPath, editorLabel, false, owner, binding)") {
		t.Fatal("picking another file does not keep the editor and the row selection on one path")
	}
	saveStart := strings.Index(js, "if (saveBtn) {")
	saveEnd := strings.Index(js, "if (upBtn) {")
	if saveStart < 0 || saveEnd <= saveStart {
		t.Fatal("files save handler is missing")
	}
	saveFn := js[saveStart:saveEnd]
	if !strings.Contains(saveFn, "const path = editorPath;") || strings.Contains(saveFn, "const path = selectedPath;") {
		t.Fatal("the file save does not write the path the editor opened")
	}

	hideStart := strings.Index(js, "const hideEditor = () => {")
	hideEnd := strings.Index(js, "fileDraft = makeDraft")
	if hideStart < 0 || hideEnd <= hideStart {
		t.Fatal("hideEditor is missing")
	}
	hideFn := js[hideStart:hideEnd]
	if !strings.Contains(hideFn, "browser.hidden = false") || !strings.Contains(hideFn, "editor.hidden = true") {
		t.Fatal("closing the editor does not restore the current directory")
	}
	if strings.Contains(hideFn, "leaveDetail") || strings.Contains(hideFn, "setDetailSection") || strings.Contains(hideFn, "currentPath =") {
		t.Fatal("hideEditor leaves the files section or resets the current path")
	}

	showStart := strings.Index(js, "const showEditor = (path, name, content, meta = {}) => {")
	showEnd := strings.Index(js, "const renderMounts = () => {")
	if showStart < 0 || showEnd <= showStart {
		t.Fatal("showEditor is missing")
	}
	showFn := js[showStart:showEnd]
	if strings.Contains(showFn, "detail-head") || strings.Contains(showFn, "detailBack") || strings.Contains(showFn, "detailNav") || strings.Contains(showFn, "leaveDetail") {
		t.Fatal("opening the files editor hides detail chrome")
	}

	closeStart := strings.Index(js, "if (closeBtn) {")
	if closeStart < 0 {
		t.Fatal("files editor close is missing")
	}
	closeRest := js[closeStart:]
	closeEnd := strings.Index(closeRest, "if (editorInput)")
	if closeEnd <= 0 {
		t.Fatal("files editor close handler is missing")
	}
	closeFn := closeRest[:closeEnd]
	if !strings.Contains(closeFn, "confirmLeaveDraft") || !strings.Contains(closeFn, "browser.hidden = false") || !strings.Contains(closeFn, "loadList(currentPath") {
		t.Fatal("closing the editor does not stay on the current files directory with draft-only guard")
	}
	if strings.Contains(closeFn, "leaveDetail") || strings.Contains(closeFn, "setDetailSection") {
		t.Fatal("closing the editor leaves the files section")
	}

	for _, want := range []string{
		"relativeWorkspacePath",
		"openFile(",
		"showBinaryCard(",
		"downloadWorkspaceFile",
		"/files/download",
		`action: "rename"`,
		`action: "upload-init"`,
		`action: "upload-chunk"`,
		`action: "upload-commit"`,
		`action: "upload-abort"`,
		"MAX_WORKSPACE_BINARY_BYTES",
		"files-mkdir-dialog",
		"files-new-dialog",
		"files-rename-dialog",
		"highlightJson",
		"highlightIni",
		"highlightShell",
		"highlightMarkdown",
		`data-binary-meta="path"`,
		`kind: "download"`,
		"confirmLeaveDraft",
	} {
		if !strings.Contains(html+js, want) {
			t.Fatalf("redesigned files manager missing %q", want)
		}
	}
	renameStart := strings.Index(js, "if (renameForm) {")
	renameEnd := strings.Index(js, "if (uploadBtn && uploadInput) {")
	if renameStart < 0 || renameEnd <= renameStart {
		t.Fatal("renameForm handler is missing")
	}
	renameFn := js[renameStart:renameEnd]
	if !strings.Contains(renameFn, "paintCodeEditor(editorInput)") {
		t.Fatal("renaming an open text file does not repaint syntax highlighting")
	}
	if !strings.Contains(renameFn, `[data-binary-meta="path"]`) {
		t.Fatal("renaming an open binary file does not update #files-binary-meta path")
	}
	dlStart := strings.Index(js, "const downloadWorkspaceFile = async")
	dlEnd := strings.Index(js, "const mountAppFiles = () => {")
	if dlStart < 0 || dlEnd <= dlStart {
		t.Fatal("downloadWorkspaceFile is missing")
	}
	dlFn := js[dlStart:dlEnd]
	if !strings.Contains(dlFn, "signal") || !strings.Contains(dlFn, "AbortError") || !strings.Contains(dlFn, "reader.cancel()") {
		t.Fatal("downloadWorkspaceFile does not support AbortSignal cancellation cleanly")
	}

	setBusyStart := strings.Index(js, "const toggleControlsDisabled = (root, disabled) => {")
	setBusyEnd := strings.Index(js, "const parseAgentTime = (value) => {")
	if setBusyStart < 0 || setBusyEnd <= setBusyStart {
		t.Fatal("scoped busy helpers are missing")
	}
	setBusyFn := js[setBusyStart:setBusyEnd]
	if !strings.Contains(setBusyFn, `node.disabled = node.dataset.beforeBusy === "true"`) {
		t.Fatal("scoped busy release must restore controls that were already disabled")
	}
	if !strings.Contains(setBusyFn, "node.disabled = true") {
		t.Fatal("scoped busy helper no longer toggles scoped controls")
	}
	if strings.Contains(setBusyFn, "agentPicker.setDisabled") {
		t.Fatal("scoped busy helper must not lock agentPicker globally")
	}

	mkdirStart := strings.Index(js, "if (mkdirBtn) {")
	mkdirEnd := strings.Index(js, "if (newTextBtn) {")
	if mkdirStart < 0 || mkdirEnd <= mkdirStart {
		t.Fatal("mkdir handler is missing")
	}
	mkdirFn := js[mkdirStart:mkdirEnd]
	if !strings.Contains(mkdirFn, "openNamedDialog") && !strings.Contains(js, "showModal") {
		t.Fatal("new directory is not opened from a dialog")
	}
	if !strings.Contains(js, `action: "mkdir"`) {
		t.Fatal("mkdir does not write a workspace directory")
	}
	if !strings.Contains(mkdirFn, `setScopeBusy("files", section, true)`) || !strings.Contains(mkdirFn, `setScopeBusy("files", section, false)`) {
		t.Fatal("mkdir does not go through scoped files busy guard")
	}

	runStart := strings.Index(js, "const runAppAction = async (app, action) => {")
	runEnd := strings.Index(js, "const actionGroups = (app, options = {}) => {")
	if runStart < 0 || runEnd <= runStart {
		t.Fatal("runAppAction is missing")
	}
	runFn := js[runStart:runEnd]
	if !strings.Contains(runFn, "setAppBusy(app.id, true)") || !strings.Contains(runFn, "setAppBusy(app.id, false)") {
		t.Fatal("detail start/stop does not go through per-app busy guard")
	}
	if !strings.Contains(js, "runAppAction(detailApp, action)") {
		t.Fatal("detail start/stop does not call runAppAction")
	}
	if strings.Contains(js, "/mnt/data/komga") {
		t.Fatal("files UI lists an absolute host mount")
	}
	for _, want := range []string{".files-mounts", ".files-breadcrumb", ".files-path", ".files-browser", ".files-transfers", ".files-binary-card", `li[aria-selected="true"]`} {
		if !strings.Contains(style, want) {
			t.Fatalf("stylesheet missing files-manager rule %q", want)
		}
	}
	if !strings.Contains(cssRule(style, `.files-list li[aria-selected="true"]`), "var(--ui-primary") {
		t.Fatal("selected file row does not use theme variables")
	}
	if !strings.Contains(cssRule(style, ".files-path"), "var(--ui-sunken)") || !strings.Contains(cssRule(style, ".files-browser"), "var(--ui-surface)") {
		t.Fatal("file browser chrome does not keep theme variables")
	}

	editorClose := strings.Index(template, `id="files-editor-close"`)
	templateEnd := strings.Index(template, "</template>")
	if editorClose < 0 || templateEnd <= editorClose {
		t.Fatal("files editor close is missing from the files template")
	}
	if strings.Contains(template[editorClose:templateEnd], "返回列表") {
		t.Fatal("files editor close is 返回列表 instead of returning to the current directory")
	}
	detailStart := strings.Index(html, `id="app-detail"`)
	filesPanel := strings.Index(html, `id="detail-files"`)
	if detailStart < 0 || filesPanel < 0 || filesPanel < detailStart {
		t.Fatal("files panel is not kept under persistent detail chrome")
	}
	detailChrome := html[detailStart:filesPanel]
	if !strings.Contains(detailChrome, `id="detail-back"`) || !strings.Contains(detailChrome, `id="detail-nav"`) {
		t.Fatal("files are not under the persistent detail identity bar")
	}
}

func TestPageWorkspaceFiles(t *testing.T) {
	t.Parallel()
	assertFilesManagerPage(t)
	if appID, action, ok := parseAppAPIPath("/api/apps/media/files"); !ok || appID != "media" || action != "files" {
		t.Fatalf("parseAppAPIPath files = %q %q %t", appID, action, ok)
	}
	if appID, action, ok := parseAppAPIPath("/api/apps/media/files/download"); !ok || appID != "media" || action != "files/download" {
		t.Fatalf("parseAppAPIPath files/download = %q %q %t", appID, action, ok)
	}
	page := httptest.NewRecorder()
	newUIController(t).ServeHTTP(page, uiRequest(http.MethodGet, "/", ""))
	html := page.Body.String()
	script := serveAppJSBundle(t, newUIController(t))
	combined := html + script
	for _, token := range []string{
		`id="app-files"`,
		`id="files-mounts"`,
		`id="files-breadcrumb"`,
		`id="files-up"`,
		"上一级",
		`id="files-search"`,
		`id="files-list"`,
		`id="files-mkdir"`,
		`id="files-upload"`,
		`id="files-transfers"`,
		`id="files-editor"`,
		`id="files-editor-close"`,
		`id="files-binary-card"`,
		`id="files-rename-dialog"`,
		`id="files-save"`,
		`id="files-new-text"`,
		"目录名称",
		"新建文本文件",
		"/files",
		"/files/download",
		"postAppFiles",
		"relativeWorkspacePath",
		"parentWorkspacePath",
		`addCrumb("工作区", ".", parts.length === 0)`,
	} {
		if !strings.Contains(combined, token) {
			t.Fatalf("workspace files UI missing %q", token)
		}
	}
	if !strings.Contains(html, `id="create-form"`) || !strings.Contains(html, `name="compose"`) || !strings.Contains(html, `id="app-files-template"`) {
		t.Fatal("compose editor was replaced by the workspace files tree")
	}
	if strings.Contains(script, "/mnt/data/komga") {
		t.Fatal("files UI lists an absolute host mount")
	}
}

func TestAppUIBackupCenterAndS3PoolContract(t *testing.T) {
	t.Parallel()
	htmlBytes, err := appUIAssets.ReadFile("assets/ui/index.html")
	if err != nil {
		t.Fatal(err)
	}
	scriptBytes := readAppJSBundle(t)
	cssBytes := readAppCSSBundle(t)
	html := string(htmlBytes)
	js := string(scriptBytes)
	css := string(cssBytes)

	for _, want := range []string{
		`id="nav-tab-automation"`,
		`id="backup-center-view"`,
		`id="backup-center-offline-notice"`,
		`id="backup-tab-snapshots"`,
		`id="backup-tab-repos"`,
		`id="backup-repo-dialog"`,
		`id="backup-repo-http-warning"`,
		`id="backup-repo-offline-notice"`,
		`id="backup-repo-test"`,
		`id="restore-dialog"`,
		`id="restore-overwrite-box"`,
		`id="restore-confirm-input"`,
	} {
		if !strings.Contains(html, want) {
			t.Fatalf("index.html missing backup redesign hook %q", want)
		}
	}
	if strings.Contains(html, `id="backup-center-toggle"`) {
		t.Fatal("index.html still contains redundant topbar backup-center-toggle button")
	}
	for _, want := range []string{
		`api/backup/center`,
		`api/backup/repositories`,
		`api/backup/repositories/test`,
		`/sync`,
		`api/backup/run`,
		`api/backup/restore`,
		`api/backup/delete`,
		`backup_scope`,
		`plaintext_http`,
		`app_exists`,
		`openBackupCenter`,
		`openRestoreDialog`,
		`openBackupRepoDialog`,
		`Number(repo.record_count || 0)`,
		`preserveSelection`,
		`view === "backup-center"`,
		`backupCenterOfflineNotice`,
		`backupRepoOfflineNotice`,
	} {
		if !strings.Contains(js, want) {
			t.Fatalf("app.js missing backup redesign API/handler %q", want)
		}
	}
	// Legacy node-backup and single-slot settings must be completely absent from UI assets.
	combined := html + "\n" + js + "\n" + css
	for _, forbidden := range []string{
		"backup-settings-form",
		"api/backup-settings",
		"node_enabled",
		"managed_agents",
		"/backup-run",
		"/backup-restore",
		"/backup-delete",
		"backup-node-toggle",
	} {
		if strings.Contains(combined, forbidden) {
			t.Fatalf("UI assets still contain legacy node-backup/single-slot token %q", forbidden)
		}
	}
}

func assertDetailWorkspacePage(t *testing.T) {
	t.Helper()
	htmlBytes, err := appUIAssets.ReadFile("assets/ui/index.html")
	if err != nil {
		t.Fatal(err)
	}
	scriptBytes := readAppJSBundle(t)
	html := string(htmlBytes)
	js := string(scriptBytes)

	detailStart := strings.Index(html, `id="app-detail"`)
	navStart := strings.Index(html, `id="detail-nav"`)
	sectionStart := strings.Index(html, `data-section-panel="overview"`)
	if detailStart < 0 || navStart <= detailStart || sectionStart <= navStart {
		t.Fatal("detail identity/return is not above section nav and panels")
	}
	detailHead := html[detailStart:navStart]
	for _, want := range []string{
		`id="detail-back"`,
		"返回列表",
		`id="detail-title"`,
		`id="detail-status"`,
		`id="detail-open"`,
		`id="detail-start"`,
		`id="detail-stop"`,
		`id="detail-restart"`,
		`data-action="open"`,
		`data-action="start"`,
		`data-action="stop"`,
		`data-action="restart"`,
	} {
		if !strings.Contains(detailHead, want) {
			t.Fatalf("detail any-section head missing %q", want)
		}
	}
	if strings.Contains(detailHead, "data-section-panel") {
		t.Fatal("detail identity/return is inside a section panel")
	}
	if strings.Contains(detailHead, "删除") {
		t.Fatal("detail head still exposes delete")
	}
	if strings.Contains(html, "同一时间只展示一个分区") {
		t.Fatal("detail still leads with 同一时间只展示一个分区")
	}

	paintStart := strings.Index(js, "const paintDetail = (app, composeRevision) => {")
	paintEnd := strings.Index(js, "const setDetailSection = async (section) => {")
	if paintStart < 0 || paintEnd <= paintStart {
		t.Fatal("paintDetail is missing")
	}
	paintFn := js[paintStart:paintEnd]
	if !strings.Contains(paintFn, "detailTitle.textContent = app.name || app.id") || !strings.Contains(paintFn, `document.querySelector("#detail-context").textContent = [agentDisplayName(effectiveAgentFor(app)) || app.agent_id, app.id]`) {
		t.Fatal("detail must show the application name and explicit identity")
	}
	if !strings.Contains(paintFn, "detailStatus") || !strings.Contains(paintFn, "detailOpen") {
		t.Fatal("detail head does not paint status or open")
	}

	setStart := strings.Index(js, "const setDetailSection = async (section) => {")
	setEnd := strings.Index(js, "const leaveDetail = async ({ force } = {}) => {")
	if setStart < 0 || setEnd <= setStart {
		t.Fatal("setDetailSection is missing")
	}
	setFn := js[setStart:setEnd]
	if !strings.Contains(setFn, `panel.hidden = panel.getAttribute("data-section-panel") !== next`) {
		t.Fatal("section switch no longer toggles only detail-section panels")
	}
	if strings.Contains(setFn, "detail-head") || strings.Contains(setFn, "detailBack.hidden") || strings.Contains(setFn, "detailTitle.hidden") {
		t.Fatal("switching sections hides 返回列表 or app identity")
	}

	runStart := strings.Index(js, "const runAppAction = async (app, action) => {")
	runEnd := strings.Index(js, "const actionGroups = (app, options = {}) => {")
	if runStart < 0 || runEnd <= runStart {
		t.Fatal("runAppAction is missing")
	}
	runFn := js[runStart:runEnd]
	logsGate := strings.Index(runFn, `action.id === "logs"`)
	logsOpen := strings.Index(runFn, `showDetail(app.id, "logs")`)
	if logsGate < 0 || logsOpen < 0 || logsOpen < logsGate {
		t.Fatal("logs entry does not open the detail logs section")
	}
	logsReturn := strings.Index(runFn[logsOpen:], "return;")
	if logsReturn < 0 {
		t.Fatal("logs entry does not return after opening the logs section")
	}
	logsBranch := runFn[logsGate : logsOpen+logsReturn]
	if strings.Contains(logsBranch, "已执行操作") || strings.Contains(logsBranch, "postAppAction") {
		t.Fatal("logs entry still treats logs as 已执行操作")
	}
	if !strings.Contains(js, "logsRawText = nextRaw") || !strings.Contains(js, "logsView.replaceChildren(frag)") {
		t.Fatal("logs section does not display log text")
	}

	httpStart := strings.Index(js, "const renderHTTP = (app) => {")
	httpEnd := strings.Index(js, "const fillLogServices = (app) => {")
	if httpStart < 0 || httpEnd <= httpStart {
		t.Fatal("renderHTTP is missing")
	}
	httpFn := js[httpStart:httpEnd]
	if !strings.Contains(httpFn, `createElement("a")`) || !strings.Contains(httpFn, `target = "_blank"`) || !strings.Contains(httpFn, "link.href") {
		t.Fatal("HTTP entries are not openable links")
	}
	if strings.Contains(httpFn, `${domain}${port}`) {
		t.Fatal("HTTP rule rows still glue the backend published port onto the public URL")
	}
	if !strings.Contains(httpFn, "发布端口 ") || !strings.Contains(js, "publicURLFromRule") {
		t.Fatal("HTTP rule rows do not keep the public URL separate from the backend published port")
	}
	if !strings.Contains(httpFn, "runHTTPAction") || !strings.Contains(js, `title: deleting ? "删除入口" : "添加入口"`) {
		t.Fatal("HTTP delete is missing confirmation")
	}

	if !strings.Contains(runFn, `title: "删除应用"`) || !strings.Contains(runFn, "关联 HTTP 规则") || !strings.Contains(runFn, "confirm: app.id") {
		t.Fatal("app delete is missing confirmation in detail")
	}
	if !strings.Contains(runFn, `title: "回滚应用"`) || !strings.Contains(runFn, "服务端记录的上一部署版本") || !strings.Contains(runFn, "appVersion(app)") {
		t.Fatal("rollback is missing confirmation")
	}
	if !strings.Contains(js, "askServiceUpdate") || !strings.Contains(html, `id="update-dialog"`) {
		t.Fatal("update is missing the per-service dialog")
	}
	overviewStart := strings.Index(js, "const renderOverview = (app) => {")
	overviewEnd := strings.Index(js, "const renderHTTP = (app) => {")
	if overviewStart < 0 || overviewEnd <= overviewStart {
		t.Fatal("renderOverview is missing")
	}
	if !strings.Contains(js[overviewStart:overviewEnd], "overview: true") {
		t.Fatal("delete is not offered from the detail overview")
	}
	cardStart := strings.Index(html, `id="app-card-template"`)
	cardEnd := strings.Index(html, `id="app-files-template"`)
	if cardStart < 0 || cardEnd <= cardStart {
		t.Fatal("card wall template is missing")
	}
	if strings.Contains(html[cardStart:cardEnd], "删除") {
		t.Fatal("delete is still on the card wall")
	}

	if !strings.Contains(html, `id="create-cancel"`) || !strings.Contains(html, "取消") {
		t.Fatal("deploy form is missing cancel")
	}
	if !strings.Contains(html, `id="create-back"`) || !strings.Contains(html, "返回") {
		t.Fatal("deploy form is missing 返回")
	}
	if !strings.Contains(js, `createCancel.addEventListener("click", requestCloseCreate)`) {
		t.Fatal("deploy cancel is not wired back to the card wall")
	}
	if !strings.Contains(js, `createBack.addEventListener("click", requestCloseCreate)`) {
		t.Fatal("deploy 返回 is not wired back to the card wall")
	}
	if strings.Count(html, `id="create-templates"`) != 1 {
		t.Fatal("optional templates are missing or duplicated")
	}
	for _, want := range []string{
		`data-template="blank"`,
		`data-template="site"`,
		`data-template="media"`,
		"空白",
		"静态站点",
		"媒体",
	} {
		if !strings.Contains(html, want) {
			t.Fatalf("optional template %q is missing", want)
		}
	}
	if !strings.Contains(js, "COMPOSE_TEMPLATES") || !strings.Contains(js, "applyCreateTemplate") || !strings.Contains(js, "composeInput.value = template.compose") {
		t.Fatal("optional templates do not fill YAML")
	}
	if strings.Contains(html, "应用商店目录") || strings.Contains(html, "应用市场") || strings.Contains(html, "上架") || strings.Contains(js, "应用商店目录") {
		t.Fatal("page grew an app store catalog")
	}
}

func TestAppUIListDetailFilesLogsAndConfirm(t *testing.T) {
	t.Parallel()
	assertDetailWorkspacePage(t)
	assertFilesManagerPage(t)
	htmlBytes, err := appUIAssets.ReadFile("assets/ui/index.html")
	if err != nil {
		t.Fatal(err)
	}
	scriptBytes := readAppJSBundle(t)
	cssBytes := readAppCSSBundle(t)
	html := string(htmlBytes)
	js := string(scriptBytes)
	style := string(cssBytes)
	for _, want := range []string{
		`id="app-detail"`,
		`id="detail-back"`,
		"返回列表",
		`id="detail-title"`,
		`id="detail-status"`,
		`id="detail-open"`,
		`id="detail-start"`,
		`id="detail-stop"`,
		`id="detail-restart"`,
		`data-section="overview"`,
		`data-section="compose"`,
		`data-section="files"`,
		`data-section="logs"`,
		`data-section="http"`,
		"概览",
		"Compose",
		"HTTP 入口",
		"新建文本文件",
		`id="files-mounts"`,
		`id="files-rename-dialog"`,
		"自动刷新",
		`id="compose-form"`,
		`id="create-cancel"`,
		"取消",
		`id="create-back"`,
		"返回",
		`id="create-templates"`,
		`data-template="blank"`,
		`data-template="site"`,
		`data-template="media"`,
		`data-template="files"`,
	} {
		if !strings.Contains(html, want) {
			t.Fatalf("page missing list/detail markup %q", want)
		}
	}
	if strings.Contains(html, "同一时间只展示一个分区") {
		t.Fatal("detail still presents 同一时间只展示一个分区 as primary copy")
	}
	if strings.Contains(html, "应用商店目录") || strings.Contains(html, "应用市场") || strings.Contains(html, "上架") {
		t.Fatal("deploy form presents an application market")
	}
	templateCount := strings.Count(html, `data-template="`)
	if templateCount < 3 || templateCount > 5 {
		t.Fatalf("compose templates should stay a small fill-in set, got %d", templateCount)
	}
	for _, want := range []string{
		`id="app-card-template"`, `data-app-name`, `data-app-status`,
		`data-action="open"`, `data-action="detail"`, "详情",
		`id="update-dialog"`, `id="update-cancel"`,
	} {
		if !strings.Contains(html, want) {
			t.Fatalf("page missing card-wall hook %q", want)
		}
	}
	for _, want := range []string{"忽略此版本", "将更新到", "askServiceUpdate", "取消忽略", "clear: true", "saveServicePolicy", "renderServiceLockSelect", "overview-service-tools", "新 digest", "candidate.digest", "overview-service-flag"} {
		if !strings.Contains(js, want) {
			t.Fatalf("update dialog missing %q", want)
		}
	}
	overviewStart := strings.Index(js, "const renderOverview = (app) => {")
	overviewEnd := strings.Index(js, "const renderHTTP = (app) => {")
	if overviewStart < 0 || overviewEnd <= overviewStart {
		t.Fatal("renderOverview is missing")
	}
	overview := js[overviewStart:overviewEnd]
	if !strings.Contains(overview, "service-policy-summary") || !strings.Contains(overview, "persistedIgnoredTags") || !strings.Contains(overview, "saveServicePolicy") {
		t.Fatal("详情 overview must show lock/ignore state and provide confirmed policy editing")
	}
	if !strings.Contains(overview, "if (service.lock)") || !strings.Contains(overview, "if (ignored.length)") || !strings.Contains(overview, "if (candidateTags.length)") {
		t.Fatal("service image cards still show empty lock/ignore/candidate lines")
	}
	if !strings.Contains(js, "serviceImageStatus") || !strings.Contains(js, "暂时无法列出仓库版本") || !strings.Contains(js, "正在列出仓库版本") || !strings.Contains(js, "已是该 tag 当前镜像") {
		t.Fatal("service image cards do not use listing/digest copy from the API")
	}
	collectStart := strings.Index(js, "const collectUpdatePayload = () => {")
	collectEnd := strings.Index(js, "const actionGroups = (app, options = {}) => {")
	if collectStart < 0 || collectEnd <= collectStart {
		t.Fatal("collectUpdatePayload is missing")
	}
	if !strings.Contains(js[collectStart:collectEnd], "clear: true") {
		t.Fatal("update dialog does not send ignore clear")
	}
	renderStart := strings.Index(js, "const renderApp = (app, record) => {")
	renderEnd := strings.Index(js, "const fillCompose = (app, revision = composeDraft.revision) => {")
	if renderStart < 0 || renderEnd < 0 || renderEnd <= renderStart {
		t.Fatal("card wall renderer is missing")
	}
	listRender := js[renderStart:renderEnd]
	for _, forbidden := range []string{"mountAppFiles", "http-form", "app-logs", "查看日志", "openCreate("} {
		if strings.Contains(listRender, forbidden) {
			t.Fatalf("application list still embeds %q", forbidden)
		}
	}
	if !strings.Contains(listRender, `className = "ui-card app-card"`) {
		t.Fatal("application list is not a card wall")
	}
	if !strings.Contains(js, `textContent = "详情"`) || !strings.Contains(js, "无发布端口") {
		t.Fatal("application list is missing detail entry or published-port copy")
	}
	if strings.Contains(js, "openCreate(app)") || strings.Contains(js, `loadLogs.textContent = "查看日志"`) {
		t.Fatal("list still opens the deploy form for existing apps or gates logs behind 查看日志")
	}
	if !strings.Contains(js, "openFile(") || !strings.Contains(html, `id="files-rename-dialog"`) {
		t.Fatal("workspace files are missing direct open or rename support")
	}
	if !strings.Contains(js, "openEntry(entryPath") {
		t.Fatal("clicking a file does not route through openEntry")
	}
	if !strings.Contains(js, "改动尚未保存") || !strings.Contains(js, "取消则保留输入和当前位置") || !strings.Contains(js, `confirmDiscardDrafts(["file"])`) {
		t.Fatal("unsaved editor leave confirmation is missing")
	}
	if !strings.Contains(js, "自动刷新失败，已保留上次快照") {
		t.Fatal("log refresh failure no longer keeps the previous snapshot copy")
	}
	if !strings.Contains(js, "LOG_REFRESH_MS = 4000") || !strings.Contains(js, "scheduleNextLogPoll") || !strings.Contains(js, "setTimeout(") {
		t.Fatal("logs do not auto-refresh with non-overlapping 4s polling")
	}
	if !strings.Contains(js, `addEventListener("visibilitychange"`) || !strings.Contains(js, "clearTimeout(logsTimer)") {
		t.Fatal("log polling is not stopped on hide or leave")
	}
	resetStart := strings.Index(js, "const resetLogsTerminal = () => {")
	if resetStart < 0 || !strings.Contains(js[resetStart:], `logsView.textContent = "";`) {
		t.Fatal("logs terminal reset does not clear #logs-view")
	}
	leaveStart := strings.Index(js, "const leaveDetail = async ({ force } = {}) => {")
	leaveEnd := strings.Index(js, "const showDetail = async (appID, section, composeRevision = composeDraft.revision) => {")
	if leaveStart < 0 || leaveEnd <= leaveStart {
		t.Fatal("leaveDetail is missing")
	}
	leaveFn := js[leaveStart:leaveEnd]
	if !strings.Contains(leaveFn, "resetLogsTerminal();") {
		t.Fatal("leaveDetail does not reset the logs terminal")
	}
	paintStart := strings.Index(js, "const paintDetail = (app, composeRevision) => {")
	paintEnd := strings.Index(js, "const setDetailSection = async (section) => {")
	if paintStart < 0 || paintEnd <= paintStart {
		t.Fatal("paintDetail is missing")
	}
	paintFn := js[paintStart:paintEnd]
	if !strings.Contains(paintFn, "appChanged") || !strings.Contains(paintFn, "resetLogsTerminal();") {
		t.Fatal("changing apps does not reset the logs terminal")
	}
	if !strings.Contains(paintFn, "detailTitle.textContent = app.name || app.id") || !strings.Contains(paintFn, "detailStatus") {
		t.Fatal("detail head does not keep app id and status across sections")
	}
	for _, want := range []string{
		"detailTitle.textContent = app.name || app.id",
		"detailStatus.textContent",
		"firstEnabledRuleURL(app)",
		"detailOpen.hidden",
		`["start", detailStart]`,
		`["stop", detailStop]`,
		`["restart", detailRestart]`,
	} {
		if !strings.Contains(paintFn, want) {
			t.Fatalf("detail chrome missing %q", want)
		}
	}
	fetchStart := strings.Index(js, "const fetchLogs = async () => {")
	fetchEnd := strings.Index(js, "const startLogPolling = () => {")
	if fetchStart < 0 || fetchEnd <= fetchStart {
		t.Fatal("fetchLogs is missing")
	}
	fetchFn := js[fetchStart:fetchEnd]
	if !strings.Contains(fetchFn, `if (!service)`) || !strings.Contains(fetchFn, "resetLogsTerminal();") || !strings.Contains(fetchFn, "没有可查看的服务") {
		t.Fatal("fetchLogs does not clear #logs-view when there is no current service")
	}
	if !strings.Contains(fetchFn, "logsRawText = nextRaw") || !strings.Contains(fetchFn, "paintLogsView()") {
		t.Fatal("logs section does not display log text")
	}
	pollStart := strings.Index(js, "const startLogPolling = () => {")
	pollEnd := strings.Index(js, "const paintDetail = (app, composeRevision) => {")
	if pollStart < 0 || pollEnd <= pollStart {
		t.Fatal("startLogPolling is missing")
	}
	pollFn := js[pollStart:pollEnd]
	fetchCall := strings.Index(pollFn, "fetchLogs();")
	pauseGate := strings.Index(pollFn, "logsPaused")
	if fetchCall < 0 || pauseGate < 0 || pauseGate > fetchCall {
		t.Fatal("paused log polling still fetches an automatic snapshot")
	}
	if !strings.Contains(pollFn[:fetchCall], `document.visibilityState === "hidden"`) || !strings.Contains(js, `logsRefresh.addEventListener("click"`) {
		t.Fatal("hidden polling must stop while manual snapshot refresh remains available")
	}
	if !strings.Contains(js, "panelJSON(`api/apps/${encodeURIComponent(appID)}`)") {
		t.Fatal("detail view does not load GET /api/apps/{id}")
	}
	if strings.Contains(js, "实时跟随") || strings.Contains(html, "实时跟随") {
		t.Fatal("page claims Docker follow")
	}
	if strings.Contains(js, "from \"react") || strings.Contains(js, "from 'vue") || strings.Contains(html, "react") && strings.Contains(html, "createRoot") {
		t.Fatal("management page imported a UI framework")
	}
	if strings.Contains(js, `if (action.id === "rollback") return;`) {
		t.Fatal("management page still skips rollback")
	}
	if !strings.Contains(js, `await postAppAction(app, action.id)`) || !strings.Contains(js, `action.id === "rollback"`) {
		t.Fatal("management page does not execute projected rollback")
	}
	if !strings.Contains(html, `id="disk-cleanup"`) || !strings.Contains(html, "清理磁盘") || !strings.Contains(html, `id="disk-cleanup-dialog"`) {
		t.Fatal("workspace is missing the structured node disk cleanup drawer")
	}
	cleanupStart := strings.Index(js, "const diskCleanupFailureKindLabel = (kind) => {")
	bodyStart := strings.Index(js, "const formatDiskCleanupBody = (cleanup) => {")
	previewStart := strings.Index(js, "const loadDiskCleanupPreview = async (agentID) => {")
	applyStart := strings.Index(js, "const applyDiskCleanup = async () => {")
	diskRunStart := strings.Index(js, `const runDiskCleanup = async (preferredAgentID = "") => {`)
	cleanupEnd := strings.Index(js, "if (diskCleanup) {")
	if cleanupStart < 0 || bodyStart < cleanupStart || previewStart < bodyStart || applyStart < previewStart || diskRunStart < applyStart || cleanupEnd <= diskRunStart {
		t.Fatal("structured disk cleanup drawer handlers are missing")
	}
	cleanupSection := js[previewStart:cleanupEnd]
	copyFn := js[cleanupStart:cleanupEnd]
	previewFn := js[previewStart:applyStart]
	applyFn := js[applyStart:diskRunStart]
	if !strings.Contains(previewFn, `api/disk-cleanup?agent_id=`) || !strings.Contains(applyFn, `sendPluginJSON("api/disk-cleanup"`) || !strings.Contains(applyFn, `confirm: true`) {
		t.Fatal("node cleanup is not wired to PreviewDiskCleanup/ApplyDiskCleanup")
	}
	if !strings.Contains(cleanupSection, "diskCleanupConfirm.addEventListener(\"click\"") || !strings.Contains(cleanupSection, "openDialog(diskCleanupDialog") {
		t.Fatal("node cleanup does not require explicit confirmation inside #disk-cleanup-dialog before prune")
	}
	if strings.Contains(cleanupSection, "image prune") || strings.Contains(cleanupSection, "builder prune") || strings.Contains(cleanupSection, "--volumes") {
		t.Fatal("management page still issues prune commands from the browser")
	}
	if !strings.Contains(applyFn, "if (!agentID || empty || diskCleanupPreviewFailed(previewed)) return;") {
		t.Fatal("empty or failed preview can still POST a deleting confirm")
	}
	if !strings.Contains(previewFn, "diskCleanupConfirm.hidden = empty;") || !strings.Contains(previewFn, "if (diskCleanupPreviewFailed(previewed))") {
		t.Fatal("empty or failed preview still shows a deleting confirm action")
	}
	for _, want := range []string{"failure_kind", "docker-unavailable", "readonly-stats"} {
		if !strings.Contains(copyFn, want) {
			t.Fatalf("cleanup preview missing %q", want)
		}
	}
	for _, want := range []string{"估算值", "闲置镜像", "2GB", "数据卷"} {
		if !strings.Contains(copyFn, want) || !strings.Contains(html, want) {
			t.Fatalf("cleanup confirm copy missing %q", want)
		}
	}
	for _, forbidden := range []string{"dangling", "keep-storage", "SIZE ", "RECLAIMABLE "} {
		if strings.Contains(copyFn, forbidden) || strings.Contains(html, forbidden) {
			t.Fatalf("cleanup copy still uses raw docker jargon %q", forbidden)
		}
	}
	for _, want := range []string{"formatDiskCleanupResult", "summarizeCleanupDetail", "images_status", "builder_cache_status", "失败阶段", "已完成"} {
		if !strings.Contains(copyFn, want) {
			t.Fatalf("cleanup result copy missing %q", want)
		}
	}
	// Backup Center & App Backup Tab: top-level Backup Center with global S3
	// repository pool, Compose backup scope preview, single-layer restore
	// dialog with inline overwrite confirm, and confirm-gated delete.
	if !strings.Contains(html, `data-section="backup"`) || !strings.Contains(html, `id="detail-backup"`) {
		t.Fatal("detail page is missing the backup section")
	}
	if !strings.Contains(html, `id="nav-tab-automation"`) || !strings.Contains(html, `id="backup-center-view"`) {
		t.Fatal("page is missing the top-level Backup Center view")
	}
	if !strings.Contains(html, `id="restore-dialog"`) || !strings.Contains(html, `id="restore-agent"`) || !strings.Contains(html, `id="restore-overwrite-box"`) {
		t.Fatal("unified restore dialog with target agent select and inline overwrite confirm is missing")
	}
	backupStart := strings.Index(js, "const renderBackup = (app) => {")
	backupEnd := strings.Index(js, "const fillLogServices = (app) => {")
	if backupStart < 0 || backupEnd <= backupStart {
		t.Fatal("renderBackup is missing")
	}
	backupFn := js[backupStart:backupEnd]
	for _, want := range []string{"api/backup/center", "api/backup/repositories", "api/backup/run", "api/backup/restore", "api/backup/delete", "renderBackupScopeCard"} {
		if !strings.Contains(js, want) {
			t.Fatalf("backup panel missing %q wiring", want)
		}
	}
	if !strings.Contains(backupFn, "renderBackupScopeCard(app.backup_scope") {
		t.Fatal("app backup tab does not render Compose backup_scope preview")
	}
	if strings.Contains(backupFn, "node_enabled") || strings.Contains(backupFn, "backup-settings-form") {
		t.Fatal("app backup tab still embeds legacy node-backup or global settings form")
	}
	delStart := strings.Index(js, "const runBackupDelete")
	if delStart < 0 {
		t.Fatal("runBackupDelete is missing")
	}
	delBody := js[delStart : delStart+2500]
	delAsk := strings.Index(delBody, "askConfirm")
	delDispatch := strings.Index(delBody, "sendPluginJSON")
	if delAsk < 0 || delDispatch < 0 || delDispatch < delAsk {
		t.Fatal("runBackupDelete does not confirm before dispatching")
	}
	if !strings.Contains(delBody, "confirm: record.app_id") {
		t.Fatal("runBackupDelete does not carry the server-side confirm token")
	}
	for _, want := range []string{".backup-center-region", ".backup-repo-grid", ".backup-scope-card", ".backup-run-form", ".backup-list", ".restore-overwrite-box"} {
		if !strings.Contains(style, want) {
			t.Fatalf("stylesheet missing backup rule %q", want)
		}
	}
	// Backups and restore are supported capabilities; the historical blanket
	// ban on "备份还原" copy no longer applies to the backup panel.
	for _, forbidden := range []string{"应用商店", "应用市场", "上架", "实时跟随", "容器终端", "docker exec", "资源监控"} {
		if strings.Contains(html, forbidden) || strings.Contains(js, forbidden) {
			t.Fatalf("management page grew %q copy", forbidden)
		}
	}
	for _, want := range []string{".app-card", ".detail-nav", ".logs-terminal", ".files-browser", ".files-breadcrumb", ".files-path", ".files-mounts", ".files-transfers", ".files-row-actions", ".files-binary-card", `li[aria-selected="true"]`, "--ui-focus-ring", ".detail-head", ".http-rule-open", ".create-templates", ".ui-page", ".ui-tab"} {
		if !strings.Contains(style, want) {
			t.Fatalf("stylesheet missing workspace rule %q", want)
		}
	}
	detailHeadCSS := cssRule(style, ".detail-head")
	if !strings.Contains(detailHeadCSS, "position: sticky") || !strings.Contains(detailHeadCSS, "background: var(--ui-surface)") {
		t.Fatal("detail header is not a persistent theme-aware chrome")
	}
	if !strings.Contains(html, `class="ui-dialog ui-dialog--drawer"`) || !strings.Contains(html, `id="app-create"`) {
		t.Fatal("deploy form is not a drawer")
	}
	setStart := strings.Index(js, "const setDetailSection = async (section) => {")
	setEnd := strings.Index(js, "const leaveDetail = async ({ force } = {}) => {")
	if setStart < 0 || setEnd <= setStart {
		t.Fatal("setDetailSection is missing")
	}
	setFn := js[setStart:setEnd]
	if !strings.Contains(setFn, "[data-section-panel]") {
		t.Fatal("section switch no longer keeps the detail head mounted")
	}
	if strings.Contains(setFn, "detail-head") && strings.Contains(setFn, ".hidden") {
		t.Fatal("switching sections hides the detail identity bar")
	}
	httpStart := strings.Index(js, "const renderHTTP = (app) => {")
	httpEnd := strings.Index(js, "const fillLogServices = (app) => {")
	if httpStart < 0 || httpEnd <= httpStart {
		t.Fatal("renderHTTP is missing")
	}
	httpFn := js[httpStart:httpEnd]
	if !strings.Contains(httpFn, `className = "http-rule-open"`) || !strings.Contains(httpFn, `createElement("a")`) || !strings.Contains(httpFn, "link.href") {
		t.Fatal("existing HTTP entries are not openable in markup")
	}
	if !strings.Contains(httpFn, `runHTTPAction(app, "http-rule-delete"`) || !strings.Contains(js, "取消不会更改规则。") {
		t.Fatal("HTTP rule delete no longer requires confirmation")
	}
	runStart := strings.Index(js, "const runAppAction = async (app, action) => {")
	runEnd := strings.Index(js, "const actionGroups = (app, options = {}) => {")
	if runStart < 0 || runEnd <= runStart {
		t.Fatal("runAppAction is missing")
	}
	runFn := js[runStart:runEnd]
	logsGate := strings.Index(runFn, `action.id === "logs"`)
	logsOpen := strings.Index(runFn, `showDetail(app.id, "logs")`)
	if logsGate < 0 || logsOpen < 0 || logsOpen < logsGate {
		t.Fatal("named logs entry does not open the detail logs section")
	}
	logsReturn := strings.Index(runFn[logsOpen:], "return;")
	if logsReturn < 0 {
		t.Fatal("logs action does not return after opening detail")
	}
	if strings.Contains(runFn[logsGate:logsOpen+logsReturn], "已执行操作") || strings.Contains(runFn[logsGate:logsOpen+logsReturn], "postAppAction") {
		t.Fatal("logs still reports 已执行操作 without opening the logs section")
	}
	if !strings.Contains(runFn, `title: "删除应用"`) || !strings.Contains(runFn, "confirm: app.id") || !strings.Contains(runFn, "规则清理失败会中止应用删除") {
		t.Fatal("app delete no longer requires confirmation")
	}
	if strings.Contains(listRender, "删除") {
		t.Fatal("card wall still exposes delete")
	}
	if !strings.Contains(js, `options.overview && (action.id === "start" || action.id === "stop" || action.id === "restart")`) {
		t.Fatal("detail overview still repeats start/stop/restart from the identity bar")
	}
	if !strings.Contains(js, "COMPOSE_TEMPLATES") || !strings.Contains(js, "applyCreateTemplate") || !strings.Contains(js, "composeInput.value = template.compose") {
		t.Fatal("deploy form cannot fill a small YAML template")
	}
	if !strings.Contains(js, `createCancel.addEventListener("click", requestCloseCreate)`) {
		t.Fatal("deploy form cannot cancel back to the card wall")
	}
	if !strings.Contains(js, `createBack.addEventListener("click", requestCloseCreate)`) {
		t.Fatal("deploy form cannot return back to the card wall")
	}
	syncStart := strings.Index(js, "const syncListPanel = () => {")
	syncEnd := strings.Index(js, "const parsePublishedPorts = (compose) => {")
	if syncStart < 0 || syncEnd <= syncStart {
		t.Fatal("syncListPanel is missing")
	}
	syncFn := js[syncStart:syncEnd]
	if !strings.Contains(syncFn, "listPanel.hidden = inDetail") || !strings.Contains(syncFn, "syncDetailAppSwitcher()") || !strings.Contains(syncFn, `workspaceNode.dataset.view = inDetail ? "detail" : "list"`) {
		t.Fatal("detail view must enter full-width immersive mode with quick app switcher")
	}
	if !strings.Contains(fetchFn, "logsRawText = nextRaw") || !strings.Contains(fetchFn, "paintLogsView()") {
		t.Fatal("logs section does not display log text")
	}
}

func TestAppUIFilesListsRelativeWorkspaceAndRejectsAbsolutePath(t *testing.T) {
	t.Parallel()
	files := &recordingUIFiles{result: map[string]any{
		"path": ".",
		"entries": []map[string]any{
			{"name": "config.yaml", "path": "config.yaml", "dir": false, "size": 12},
			{"name": "data", "path": "data", "dir": true},
			{"name": "komga", "path": "/mnt/data/komga", "dir": true},
		},
	}}
	controller := newUIControllerWithOptions(t, uiControllerOptions{files: files})
	compose := "services:\n  web:\n    image: nginx:1.27\n    volumes:\n      - ./config.yaml:/config.yaml\n      - /mnt/data/komga:/data\n"
	created := uiDeployCompose(t, controller, "media", "agent-1", compose)
	if created.Code != http.StatusOK || !strings.Contains(created.Body.String(), `"id":"media"`) {
		t.Fatalf("compose deploy status=%d body=%s", created.Code, created.Body.String())
	}

	listed := httptest.NewRecorder()
	controller.ServeHTTP(listed, uiJSONRequest(http.MethodPost, "/api/apps/media/files", `{"action":"list","path":"."}`))
	if listed.Code != http.StatusOK {
		t.Fatalf("list status=%d body=%s", listed.Code, listed.Body.String())
	}
	body := listed.Body.String()
	if !strings.Contains(body, `"path":"."`) || !strings.Contains(body, `"name":"config.yaml"`) || !strings.Contains(body, `"path":"data"`) {
		t.Fatalf("list omitted relative workspace entries: %s", body)
	}
	if strings.Contains(body, "/mnt/data/komga") {
		t.Fatalf("list projected an absolute host mount: %s", body)
	}
	if len(files.calls) != 1 || files.calls[0].Payload["action"] != "list" || files.calls[0].Payload["path"] != "." || files.calls[0].App.ID != "media" {
		t.Fatalf("list files calls=%#v", files.calls)
	}

	denied := httptest.NewRecorder()
	controller.ServeHTTP(denied, uiJSONRequest(http.MethodPost, "/api/apps/media/files", `{"action":"list","path":"/mnt/data/komga"}`))
	if denied.Code != http.StatusBadRequest || !strings.Contains(denied.Body.String(), errWorkspaceFilePath.Error()) {
		t.Fatalf("absolute list status=%d body=%s", denied.Code, denied.Body.String())
	}
	parent := httptest.NewRecorder()
	controller.ServeHTTP(parent, uiJSONRequest(http.MethodPost, "/api/apps/media/files", `{"action":"read","path":"../secret"}`))
	if parent.Code != http.StatusBadRequest || !strings.Contains(parent.Body.String(), errWorkspaceFilePath.Error()) {
		t.Fatalf("parent read status=%d body=%s", parent.Code, parent.Body.String())
	}
	if len(files.calls) != 1 {
		t.Fatalf("rejected paths still called Files: %#v", files.calls)
	}

	written := httptest.NewRecorder()
	files.result = map[string]any{"accepted": true}
	controller.ServeHTTP(written, uiJSONRequest(http.MethodPost, "/api/apps/media/files", `{"action":"write","path":"config.yaml","content":"listen: 80\n"}`))
	if written.Code != http.StatusOK || !strings.Contains(written.Body.String(), `"accepted":true`) {
		t.Fatalf("write status=%d body=%s", written.Code, written.Body.String())
	}
	if len(files.calls) != 2 || files.calls[1].Payload["action"] != "write" || files.calls[1].Payload["path"] != "config.yaml" || files.calls[1].Payload["content"] != "listen: 80\n" {
		t.Fatalf("write files calls=%#v", files.calls)
	}

	again := uiDeployCompose(t, controller, "media", "agent-1", compose)
	if again.Code != http.StatusOK || !strings.Contains(again.Body.String(), `"id":"media"`) {
		t.Fatalf("compose post after files status=%d body=%s", again.Code, again.Body.String())
	}
	if len(controller.Apps()) != 1 || controller.Apps()[0].ID != "media" {
		t.Fatalf("files mutated apps=%#v", controller.Apps())
	}
	assertFilesManagerPage(t)
}

func TestAppUIFilesSurfacesHandleErrorWithoutHostPath(t *testing.T) {
	t.Parallel()
	files := &recordingUIFiles{err: errors.New("file path is not relative to app workdir")}
	controller := newUIControllerWithOptions(t, uiControllerOptions{files: files})
	created := httptest.NewRecorder()
	controller.ServeHTTP(created, uiJSONRequest(http.MethodPost, "/api/apps", `{"id":"media","agent_id":"agent-1","compose":"services:\n  web:\n    image: nginx:1.27\n"}`))
	if created.Code != http.StatusOK {
		t.Fatalf("create status=%d body=%s", created.Code, created.Body.String())
	}
	denied := httptest.NewRecorder()
	controller.ServeHTTP(denied, uiJSONRequest(http.MethodPost, "/api/apps/media/files", `{"action":"read","path":"config.yaml"}`))
	if denied.Code != http.StatusBadRequest || !strings.Contains(denied.Body.String(), errWorkspaceFilePath.Error()) {
		t.Fatalf("files error status=%d body=%s", denied.Code, denied.Body.String())
	}
	if strings.Contains(denied.Body.String(), "/mnt/") || strings.Contains(denied.Body.String(), "fixture-value") {
		t.Fatalf("files error leaked a host path: %s", denied.Body.String())
	}
}

func TestAppUIFilesProductionHandleMapsOversizeReadToSizeError(t *testing.T) {
	t.Parallel()
	agentRoot := t.TempDir()
	agent := newCallController(t, agentRoot, unusedDockerRunner(t), nil)
	workdir, err := AppWorkDir(agentRoot, "media")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(workdir, "data"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(workdir, "huge.txt"), []byte(strings.Repeat("x", MaxConfigBytes+1)), 0o644); err != nil {
		t.Fatal(err)
	}
	client := hostCallFunc(func(ctx context.Context, call pluginsdk.HostRuntimeCall, target any) error {
		request := decodePluginCallRequest(t, call)
		if request.Name != pluginCallFilesName {
			t.Fatalf("unexpected plugin.call name %q", request.Name)
		}
		raw, err := agent.Call(ctx, "generation-1", request.Name, request.Payload)
		if err != nil {
			return err
		}
		var decoded any
		if err := json.Unmarshal(raw, &decoded); err != nil {
			return err
		}
		return copyHostResult(decoded, target)
	})
	controller := newUIControllerWithOptions(t, uiControllerOptions{files: newHostCapabilityRuntime(client)})
	created := httptest.NewRecorder()
	controller.ServeHTTP(created, uiJSONRequest(http.MethodPost, "/api/apps", `{"id":"media","agent_id":"agent-1","compose":"services:\n  web:\n    image: nginx:1.27\n"}`))
	if created.Code != http.StatusOK {
		t.Fatalf("create status=%d body=%s", created.Code, created.Body.String())
	}

	oversize := httptest.NewRecorder()
	controller.ServeHTTP(oversize, uiJSONRequest(http.MethodPost, "/api/apps/media/files", `{"action":"read","path":"huge.txt"}`))
	if oversize.Code != http.StatusOK {
		t.Fatalf("oversize read status=%d body=%s", oversize.Code, oversize.Body.String())
	}
	var oversizeResp appAPIResponse
	if err := json.Unmarshal(oversize.Body.Bytes(), &oversizeResp); err != nil {
		t.Fatal(err)
	}
	if !oversizeResp.TooLarge || oversizeResp.Binary || oversizeResp.Content != "" || oversizeResp.Size == nil || *oversizeResp.Size != MaxWorkspaceTextBytes+1 || oversizeResp.ModTime == "" {
		t.Fatalf("oversize read resp=%+v body=%s", oversizeResp, oversize.Body.String())
	}
	if strings.Contains(oversize.Body.String(), "xxxxx") || strings.Contains(oversize.Body.String(), ErrTypedHandlesUnavailable.Error()) {
		t.Fatalf("oversize read leaked content or generic handle error: %s", oversize.Body.String())
	}

	oversizeWrite := httptest.NewRecorder()
	writeBody, _ := json.Marshal(map[string]any{"action": "write", "path": "too-big.txt", "content": strings.Repeat("x", MaxWorkspaceTextBytes+1)})
	controller.ServeHTTP(oversizeWrite, uiJSONRequest(http.MethodPost, "/api/apps/media/files", string(writeBody)))
	if oversizeWrite.Code != http.StatusBadRequest || !strings.Contains(oversizeWrite.Body.String(), "文件超过 1MiB 上限") {
		t.Fatalf("oversize write status=%d body=%s", oversizeWrite.Code, oversizeWrite.Body.String())
	}

	directory := httptest.NewRecorder()
	controller.ServeHTTP(directory, uiJSONRequest(http.MethodPost, "/api/apps/media/files", `{"action":"read","path":"data"}`))
	if directory.Code != http.StatusBadRequest || !strings.Contains(directory.Body.String(), "路径是目录") {
		t.Fatalf("directory read status=%d body=%s", directory.Code, directory.Body.String())
	}

	missing := httptest.NewRecorder()
	controller.ServeHTTP(missing, uiJSONRequest(http.MethodPost, "/api/apps/media/files", `{"action":"read","path":"missing.txt"}`))
	if missing.Code != http.StatusNotFound || !strings.Contains(missing.Body.String(), "文件不存在") {
		t.Fatalf("missing read status=%d body=%s", missing.Code, missing.Body.String())
	}
	if strings.Contains(missing.Body.String(), workdir) || strings.Contains(missing.Body.String(), agentRoot) {
		t.Fatalf("missing read leaked a host path: %s", missing.Body.String())
	}
}

func TestAppUIDetailProjectsComposeMounts(t *testing.T) {
	t.Parallel()
	controller := newUIController(t)
	compose := strings.Join([]string{
		"services:",
		"  web:",
		"    image: nginx:1.27",
		"    volumes:",
		"      - ./config:/etc/nginx/conf.d",
		"      - ./data/db.sqlite:/app/db.sqlite",
		"      - appdata:/var/lib/app",
		"      - /host/var:/var/host",
		"",
	}, "\n")
	created := uiDeployCompose(t, controller, "media", "agent-1", compose)
	if created.Code != http.StatusOK {
		t.Fatalf("deploy status=%d body=%s", created.Code, created.Body.String())
	}
	detail := httptest.NewRecorder()
	controller.ServeHTTP(detail, uiRequest(http.MethodGet, "/api/apps/media", ""))
	if detail.Code != http.StatusOK {
		t.Fatalf("detail status=%d body=%s", detail.Code, detail.Body.String())
	}
	view := decodeAppDetail(t, detail.Body.Bytes())
	want := []appMountView{
		{Service: "web", Source: "./config", Target: "/etc/nginx/conf.d", Kind: ComposeMountRelative, WorkspacePath: "config"},
		{Service: "web", Source: "./data/db.sqlite", Target: "/app/db.sqlite", Kind: ComposeMountRelative, WorkspacePath: "data/db.sqlite"},
		{Service: "web", Source: "appdata", Target: "/var/lib/app", Kind: ComposeMountNamed},
		{Service: "web", Source: "/host/var", Target: "/var/host", Kind: ComposeMountHost},
	}
	if len(view.Mounts) != len(want) {
		t.Fatalf("mounts = %#v want %#v", view.Mounts, want)
	}
	for i := range want {
		if view.Mounts[i] != want[i] {
			t.Fatalf("mounts[%d] = %#v want %#v", i, view.Mounts[i], want[i])
		}
	}

	// Long-syntax YAML mounts also project cleanly onto appView.Mounts.
	longCompose := strings.Join([]string{
		"services:",
		"  app:",
		"    image: nginx:1.27",
		"    volumes:",
		"      - type: bind",
		"        source: ./cfg/app.toml",
		"        target: /etc/app.toml",
		"      - type: volume",
		"        source: cache",
		"        target: /var/cache",
		"",
	}, "\n")
	longView := projectAppView(App{ID: "long-app", AgentID: "agent-1", Compose: longCompose}, true, Deployment{}, "", nil, nil)
	wantLong := []appMountView{
		{Service: "app", Source: "./cfg/app.toml", Target: "/etc/app.toml", Kind: ComposeMountRelative, WorkspacePath: "cfg/app.toml"},
		{Service: "app", Source: "cache", Target: "/var/cache", Kind: ComposeMountNamed},
	}
	if len(longView.Mounts) != len(wantLong) {
		t.Fatalf("long mounts = %#v want %#v", longView.Mounts, wantLong)
	}
	for i := range wantLong {
		if longView.Mounts[i] != wantLong[i] {
			t.Fatalf("longView.Mounts[%d] = %#v want %#v", i, longView.Mounts[i], wantLong[i])
		}
	}
}

func TestAppUIFilesRenameChunkedUploadAndStreamingDownload(t *testing.T) {
	t.Parallel()
	if appID, action, ok := parseAppAPIPath("/api/apps/media/files/download"); !ok || appID != "media" || action != "files/download" {
		t.Fatalf("parseAppAPIPath download = %q,%q,%v", appID, action, ok)
	}
	agentRoot := t.TempDir()
	agent := newCallController(t, agentRoot, unusedDockerRunner(t), nil)
	workdir, err := AppWorkDir(agentRoot, "media")
	if err != nil {
		t.Fatal(err)
	}
	for _, dir := range []string{"backups", "backup-staging", ".nre-used-images", ".nre-published-images", "Zdir", "adir"} {
		if err := os.MkdirAll(filepath.Join(workdir, dir), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(workdir, "note.txt"), []byte("hello-utf8"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(workdir, "empty.bin"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(workdir, ".nre-files-hidden"), []byte("tmp"), 0o644); err != nil {
		t.Fatal(err)
	}

	client := hostCallFunc(func(ctx context.Context, call pluginsdk.HostRuntimeCall, target any) error {
		request := decodePluginCallRequest(t, call)
		if request.Name != pluginCallFilesName {
			t.Fatalf("unexpected plugin.call name %q", request.Name)
		}
		raw, err := agent.Call(ctx, "generation-1", request.Name, request.Payload)
		if err != nil {
			return err
		}
		var decoded any
		if err := json.Unmarshal(raw, &decoded); err != nil {
			return err
		}
		return copyHostResult(decoded, target)
	})
	controller := newUIControllerWithOptions(t, uiControllerOptions{files: newHostCapabilityRuntime(client)})
	created := uiDeployCompose(t, controller, "media", "agent-1", "services:\n  web:\n    image: nginx:1.27\n")
	if created.Code != http.StatusOK {
		t.Fatalf("deploy status=%d body=%s", created.Code, created.Body.String())
	}

	// 1. List: directory-first, filtered internal dirs/temp files, mod_time present.
	listed := httptest.NewRecorder()
	controller.ServeHTTP(listed, uiJSONRequest(http.MethodPost, "/api/apps/media/files", `{"action":"list","path":"."}`))
	if listed.Code != http.StatusOK {
		t.Fatalf("list status=%d body=%s", listed.Code, listed.Body.String())
	}
	var listResp appAPIResponse
	if err := json.Unmarshal(listed.Body.Bytes(), &listResp); err != nil {
		t.Fatal(err)
	}
	wantNames := []string{"adir", "Zdir", "empty.bin", "note.txt"}
	if len(listResp.Entries) != len(wantNames) {
		t.Fatalf("entries = %#v want %v", listResp.Entries, wantNames)
	}
	for i, name := range wantNames {
		if listResp.Entries[i].Name != name || listResp.Entries[i].ModTime == "" {
			t.Fatalf("entry[%d] = %#v want name=%q with mod_time", i, listResp.Entries[i], name)
		}
	}

	// 2. Rename: success, collision (409), traversal (400).
	renamed := httptest.NewRecorder()
	controller.ServeHTTP(renamed, uiJSONRequest(http.MethodPost, "/api/apps/media/files", `{"action":"rename","path":"note.txt","target":"adir/renamed.txt"}`))
	if renamed.Code != http.StatusOK {
		t.Fatalf("rename status=%d body=%s", renamed.Code, renamed.Body.String())
	}
	var renameResp appAPIResponse
	if err := json.Unmarshal(renamed.Body.Bytes(), &renameResp); err != nil || !renameResp.Accepted || renameResp.Path != "adir/renamed.txt" {
		t.Fatalf("rename resp = %+v body=%s", renameResp, renamed.Body.String())
	}
	collision := httptest.NewRecorder()
	controller.ServeHTTP(collision, uiJSONRequest(http.MethodPost, "/api/apps/media/files", `{"action":"rename","path":"adir/renamed.txt","target":"empty.bin"}`))
	if collision.Code != http.StatusConflict || !strings.Contains(collision.Body.String(), "目标路径已存在") {
		t.Fatalf("collision status=%d body=%s", collision.Code, collision.Body.String())
	}
	traversal := httptest.NewRecorder()
	controller.ServeHTTP(traversal, uiJSONRequest(http.MethodPost, "/api/apps/media/files", `{"action":"rename","path":"adir/renamed.txt","target":"../outside.txt"}`))
	if traversal.Code != http.StatusBadRequest || !strings.Contains(traversal.Body.String(), errWorkspaceFilePath.Error()) {
		t.Fatalf("traversal rename status=%d body=%s", traversal.Code, traversal.Body.String())
	}

	// 3. >1MiB binary chunked upload -> SHA-256 verified streaming download round-trip.
	const total = (1 << 20) + (300 << 10) + 73
	binaryPayload := make([]byte, total)
	for i := range binaryPayload {
		binaryPayload[i] = byte((i*17 + (i >> 7)) & 0xff)
	}
	binaryPayload[0] = 0x00
	binaryPayload[1] = 0xfe
	binaryPayload[2] = 0xff
	wantSum := sha256.Sum256(binaryPayload)
	wantHex := hex.EncodeToString(wantSum[:])

	initRec := httptest.NewRecorder()
	controller.ServeHTTP(initRec, uiJSONRequest(http.MethodPost, "/api/apps/media/files", fmt.Sprintf(`{"action":"upload-init","path":"uploads/archive.bin","size":%d}`, total)))
	if initRec.Code != http.StatusOK {
		t.Fatalf("upload-init status=%d body=%s", initRec.Code, initRec.Body.String())
	}
	var initResp appAPIResponse
	if err := json.Unmarshal(initRec.Body.Bytes(), &initResp); err != nil || !initResp.Accepted || initResp.UploadID == "" || initResp.ChunkSize != WorkspaceTransferChunkBytes {
		t.Fatalf("upload-init resp = %+v", initResp)
	}
	for offset := 0; offset < total; offset += initResp.ChunkSize {
		end := min(offset+initResp.ChunkSize, total)
		chunkReq, _ := json.Marshal(map[string]any{
			"action":    "upload-chunk",
			"path":      "uploads/archive.bin",
			"upload_id": initResp.UploadID,
			"offset":    offset,
			"data":      base64.StdEncoding.EncodeToString(binaryPayload[offset:end]),
		})
		chunkRec := httptest.NewRecorder()
		controller.ServeHTTP(chunkRec, uiJSONRequest(http.MethodPost, "/api/apps/media/files", string(chunkReq)))
		if chunkRec.Code != http.StatusOK {
			t.Fatalf("upload-chunk offset=%d status=%d body=%s", offset, chunkRec.Code, chunkRec.Body.String())
		}
	}
	commitRec := httptest.NewRecorder()
	controller.ServeHTTP(commitRec, uiJSONRequest(http.MethodPost, "/api/apps/media/files", fmt.Sprintf(
		`{"action":"upload-commit","path":"uploads/archive.bin","upload_id":%q,"size":%d,"sha256":%q}`,
		initResp.UploadID, total, wantHex,
	)))
	if commitRec.Code != http.StatusOK {
		t.Fatalf("upload-commit status=%d body=%s", commitRec.Code, commitRec.Body.String())
	}
	if leftovers := leftoverTempFiles(t, filepath.Join(workdir, "uploads")); len(leftovers) != 0 {
		t.Fatalf("upload left temp files: %v", leftovers)
	}

	// Read metadata shows binary + too_large without content.
	readBin := httptest.NewRecorder()
	controller.ServeHTTP(readBin, uiJSONRequest(http.MethodPost, "/api/apps/media/files", `{"action":"read","path":"uploads/archive.bin"}`))
	if readBin.Code != http.StatusOK {
		t.Fatalf("read binary status=%d body=%s", readBin.Code, readBin.Body.String())
	}
	var readBinResp appAPIResponse
	if err := json.Unmarshal(readBin.Body.Bytes(), &readBinResp); err != nil || !readBinResp.Binary || !readBinResp.TooLarge || readBinResp.Content != "" {
		t.Fatalf("read binary resp = %+v", readBinResp)
	}

	// Streaming download returns exact bytes & headers.
	dlRec := httptest.NewRecorder()
	controller.ServeHTTP(dlRec, uiJSONRequest(http.MethodPost, "/api/apps/media/files/download", `{"path":"uploads/archive.bin"}`))
	if dlRec.Code != http.StatusOK {
		t.Fatalf("download status=%d body=%s", dlRec.Code, dlRec.Body.String())
	}
	if got := dlRec.Header().Get("Content-Type"); got != "application/octet-stream" {
		t.Fatalf("Content-Type = %q", got)
	}
	if got := dlRec.Header().Get("Content-Length"); got != strconv.Itoa(total) {
		t.Fatalf("Content-Length = %q want %d", got, total)
	}
	if got := dlRec.Header().Get("Content-Disposition"); !strings.Contains(got, "attachment") || !strings.Contains(got, "archive.bin") {
		t.Fatalf("Content-Disposition = %q", got)
	}
	gotSum := sha256.Sum256(dlRec.Body.Bytes())
	if gotSum != wantSum {
		t.Fatalf("download SHA-256 mismatch: got %x want %x (len=%d want=%d)", gotSum, wantSum, dlRec.Body.Len(), total)
	}

	// 0-byte download succeeds with Content-Length: 0.
	emptyDL := httptest.NewRecorder()
	controller.ServeHTTP(emptyDL, uiJSONRequest(http.MethodPost, "/api/apps/media/files/download", `{"path":"empty.bin"}`))
	if emptyDL.Code != http.StatusOK || emptyDL.Header().Get("Content-Length") != "0" || emptyDL.Body.Len() != 0 {
		t.Fatalf("empty download status=%d headers=%v len=%d", emptyDL.Code, emptyDL.Header(), emptyDL.Body.Len())
	}

	// 4. >32MiB upload-init and >32MiB download rejected with 32MiB message.
	over32Init := httptest.NewRecorder()
	controller.ServeHTTP(over32Init, uiJSONRequest(http.MethodPost, "/api/apps/media/files", fmt.Sprintf(`{"action":"upload-init","path":"huge.bin","size":%d}`, MaxWorkspaceBinaryBytes+1)))
	if over32Init.Code != http.StatusBadRequest || !strings.Contains(over32Init.Body.String(), "文件超过 32MiB 上限") {
		t.Fatalf("over-32mib init status=%d body=%s", over32Init.Code, over32Init.Body.String())
	}
	hugeFile, err := os.Create(filepath.Join(workdir, "huge.bin"))
	if err != nil {
		t.Fatal(err)
	}
	if err := hugeFile.Truncate(MaxWorkspaceBinaryBytes + 1); err != nil {
		_ = hugeFile.Close()
		t.Fatal(err)
	}
	_ = hugeFile.Close()
	over32DL := httptest.NewRecorder()
	controller.ServeHTTP(over32DL, uiJSONRequest(http.MethodPost, "/api/apps/media/files/download", `{"path":"huge.bin"}`))
	if over32DL.Code != http.StatusBadRequest || !strings.Contains(over32DL.Body.String(), "文件超过 32MiB 上限") {
		t.Fatalf("over-32mib download status=%d body=%s", over32DL.Code, over32DL.Body.String())
	}

	// 5. upload-abort cleans up partial temp file.
	abortInit := httptest.NewRecorder()
	controller.ServeHTTP(abortInit, uiJSONRequest(http.MethodPost, "/api/apps/media/files", `{"action":"upload-init","path":"uploads/cancelled.bin","size":100}`))
	if abortInit.Code != http.StatusOK {
		t.Fatalf("abort init status=%d body=%s", abortInit.Code, abortInit.Body.String())
	}
	var abortInitResp appAPIResponse
	if err := json.Unmarshal(abortInit.Body.Bytes(), &abortInitResp); err != nil {
		t.Fatal(err)
	}
	abortRec := httptest.NewRecorder()
	controller.ServeHTTP(abortRec, uiJSONRequest(http.MethodPost, "/api/apps/media/files", fmt.Sprintf(
		`{"action":"upload-abort","path":"uploads/cancelled.bin","upload_id":%q}`, abortInitResp.UploadID,
	)))
	if abortRec.Code != http.StatusOK {
		t.Fatalf("upload-abort status=%d body=%s", abortRec.Code, abortRec.Body.String())
	}
	if leftovers := leftoverTempFiles(t, filepath.Join(workdir, "uploads")); len(leftovers) != 0 {
		t.Fatalf("upload-abort left temp files: %v", leftovers)
	}

	// 6. Download guards: traversal, absolute path, root, symlink, directory, missing file.
	for _, bad := range []string{"../secret", "/etc/passwd", "."} {
		rec := httptest.NewRecorder()
		controller.ServeHTTP(rec, uiJSONRequest(http.MethodPost, "/api/apps/media/files/download", fmt.Sprintf(`{"path":%q}`, bad)))
		if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), errWorkspaceFilePath.Error()) {
			t.Fatalf("download bad path %q status=%d body=%s", bad, rec.Code, rec.Body.String())
		}
	}
	dirDL := httptest.NewRecorder()
	controller.ServeHTTP(dirDL, uiJSONRequest(http.MethodPost, "/api/apps/media/files/download", `{"path":"adir"}`))
	if dirDL.Code != http.StatusBadRequest || !strings.Contains(dirDL.Body.String(), "路径是目录") {
		t.Fatalf("dir download status=%d body=%s", dirDL.Code, dirDL.Body.String())
	}
	missingDL := httptest.NewRecorder()
	controller.ServeHTTP(missingDL, uiJSONRequest(http.MethodPost, "/api/apps/media/files/download", `{"path":"does-not-exist.bin"}`))
	if missingDL.Code != http.StatusNotFound || !strings.Contains(missingDL.Body.String(), "文件不存在") {
		t.Fatalf("missing download status=%d body=%s", missingDL.Code, missingDL.Body.String())
	}
	outsideFile := filepath.Join(t.TempDir(), "secret.bin")
	if err := os.WriteFile(outsideFile, []byte("secret"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outsideFile, filepath.Join(workdir, "evil-link")); err == nil {
		symDL := httptest.NewRecorder()
		controller.ServeHTTP(symDL, uiJSONRequest(http.MethodPost, "/api/apps/media/files/download", `{"path":"evil-link"}`))
		if symDL.Code != http.StatusBadRequest || !strings.Contains(symDL.Body.String(), errWorkspaceFilePath.Error()) {
			t.Fatalf("symlink download status=%d body=%s", symDL.Code, symDL.Body.String())
		}
	}
}

func TestAppUIFiles1MiBMultilineTextBudgetDotsAndDownloadActionError(t *testing.T) {
	t.Parallel()
	// 1. Segment-based rejectedWorkspaceAPIPath allows legitimate consecutive dots while rejecting ".." segments.
	for _, allowed := range []string{"archive..v2.tar.gz", "dir/foo..bar.yaml", "./sub/file..1.txt"} {
		if rejectedWorkspaceAPIPath(allowed) {
			t.Fatalf("rejectedWorkspaceAPIPath falsely rejected legitimate filename %q", allowed)
		}
	}
	for _, denied := range []string{"..", "../secret", "dir/../secret", "dir/..", `dir\..\secret`, "/abs/path"} {
		if !rejectedWorkspaceAPIPath(denied) {
			t.Fatalf("rejectedWorkspaceAPIPath allowed traversal path %q", denied)
		}
	}

	// 2. publicAppActionError maps "files/download" cleanly (including when requireMutableAgent fails).
	if got := publicAppActionError(ErrTypedHandlesUnavailable, "files/download"); !strings.Contains(got, "工作区文件操作失败") {
		t.Fatalf("publicAppActionError(files/download) = %q, want Chinese files message", got)
	}
	offlineController := newUIControllerWithOptions(t, uiControllerOptions{
		source: AgentEngineSourceFunc(func(context.Context, string) (AgentEngineReport, error) {
			return AgentEngineReport{}, ErrTypedHandlesUnavailable
		}),
	})
	offlineController.mu.Lock()
	offlineController.apps = []App{{ID: "media", AgentID: "agent-1", Compose: "services:\n  web:\n    image: nginx:1.27\n"}}
	offlineController.mu.Unlock()
	unavailableDL := httptest.NewRecorder()
	offlineController.ServeHTTP(unavailableDL, uiJSONRequest(http.MethodPost, "/api/apps/media/files/download", `{"path":"note.txt"}`))
	if unavailableDL.Code != http.StatusServiceUnavailable || !strings.Contains(unavailableDL.Body.String(), "工作区文件操作失败") {
		t.Fatalf("unavailable download status=%d body=%s", unavailableDL.Code, unavailableDL.Body.String())
	}

	// 3. Exact 1 MiB multi-line UTF-8 text write & read through HTTP + hostCapabilityRuntime with strict 1 MiB RPC budget.
	agentRoot := t.TempDir()
	agent := newCallController(t, agentRoot, unusedDockerRunner(t), nil)
	client := hostCallFunc(func(ctx context.Context, call pluginsdk.HostRuntimeCall, target any) error {
		if len(call.Payload) > pluginsdk.PluginHostPayloadMaxBytes {
			t.Fatalf("RPC request payload %d exceeds PluginHostPayloadMaxBytes %d", len(call.Payload), pluginsdk.PluginHostPayloadMaxBytes)
		}
		request := decodePluginCallRequest(t, call)
		if len(request.Payload) > pluginsdk.PluginHostPayloadMaxBytes {
			t.Fatalf("inner RPC request payload %d exceeds PluginHostPayloadMaxBytes %d", len(request.Payload), pluginsdk.PluginHostPayloadMaxBytes)
		}
		raw, err := agent.Call(ctx, "generation-1", request.Name, request.Payload)
		if err != nil {
			return err
		}
		if len(raw) > pluginsdk.PluginHostPayloadMaxBytes {
			t.Fatalf("RPC response payload %d exceeds PluginHostPayloadMaxBytes %d", len(raw), pluginsdk.PluginHostPayloadMaxBytes)
		}
		var decoded any
		if err := json.Unmarshal(raw, &decoded); err != nil {
			return err
		}
		return copyHostResult(decoded, target)
	})
	controller := newUIControllerWithOptions(t, uiControllerOptions{files: newHostCapabilityRuntime(client)})
	if created := uiDeployCompose(t, controller, "media", "agent-1", "services:\n  web:\n    image: nginx:1.27\n"); created.Code != http.StatusOK {
		t.Fatalf("deploy status=%d body=%s", created.Code, created.Body.String())
	}

	// Heavy newlines + quotes cause >128 KiB JSON escaping expansion (>1.15 MiB HTTP body for 1 MiB raw text).
	chunkLine := "\"k\":\"v\"\n"
	var builder strings.Builder
	for builder.Len()+len(chunkLine) <= MaxWorkspaceTextBytes {
		builder.WriteString(chunkLine)
	}
	for builder.Len() < MaxWorkspaceTextBytes {
		builder.WriteByte('\n')
	}
	text1MiB := builder.String()
	if len(text1MiB) != MaxWorkspaceTextBytes {
		t.Fatalf("text1MiB len = %d want %d", len(text1MiB), MaxWorkspaceTextBytes)
	}

	writeReqBody, err := json.Marshal(map[string]any{
		"action":  "write",
		"path":    "archive..v2.yaml",
		"content": text1MiB,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(writeReqBody) <= MaxWorkspaceTextBytes+(64<<10) {
		t.Fatalf("expected JSON-escaped body > 1MiB+64KiB to exercise escaping headroom, got %d", len(writeReqBody))
	}
	writeRec := httptest.NewRecorder()
	controller.ServeHTTP(writeRec, uiJSONRequest(http.MethodPost, "/api/apps/media/files", string(writeReqBody)))
	if writeRec.Code != http.StatusOK || !strings.Contains(writeRec.Body.String(), `"accepted":true`) {
		t.Fatalf("1MiB write status=%d body=%s", writeRec.Code, writeRec.Body.String())
	}

	readRec := httptest.NewRecorder()
	controller.ServeHTTP(readRec, uiJSONRequest(http.MethodPost, "/api/apps/media/files", `{"action":"read","path":"archive..v2.yaml"}`))
	if readRec.Code != http.StatusOK {
		t.Fatalf("1MiB read status=%d body=%s", readRec.Code, readRec.Body.String())
	}
	var readResp appAPIResponse
	if err := json.Unmarshal(readRec.Body.Bytes(), &readResp); err != nil {
		t.Fatal(err)
	}
	if readResp.Binary || readResp.TooLarge || readResp.Size == nil || *readResp.Size != MaxWorkspaceTextBytes || readResp.Content != text1MiB {
		t.Fatalf("1MiB read mismatch: binary=%v too_large=%v size=%v contentLen=%d", readResp.Binary, readResp.TooLarge, readResp.Size, len(readResp.Content))
	}
}

type recordingUIFiles struct {
	calls  []recordedFilesCall
	result map[string]any
	err    error
}

type recordedFilesCall struct {
	App     App
	Payload map[string]any
}

func (files *recordingUIFiles) Files(_ context.Context, app App, payload map[string]any, result any) error {
	copied := map[string]any{}
	for key, value := range payload {
		copied[key] = value
	}
	files.calls = append(files.calls, recordedFilesCall{App: app, Payload: copied})
	if files.err != nil {
		return files.err
	}
	if result == nil || files.result == nil {
		return nil
	}
	raw, err := json.Marshal(files.result)
	if err != nil {
		return err
	}
	return json.Unmarshal(raw, result)
}

func TestProductionRuntimeWiresReportedEngineSource(t *testing.T) {
	t.Setenv(pluginsdk.EnvPluginHostEndpoint, "")
	t.Setenv("NRE_PLUGIN_COOKIE_FILE", "")
	config := productionControllerConfig()
	if config.UIEngineSource == nil {
		t.Fatal("production runtime still treats a zero UIEngine as the only observation path")
	}
	controller, err := NewController(config)
	if err != nil {
		t.Fatal(err)
	}
	report, err := controller.observeAgent(context.Background(), "agent-1")
	if err != nil {
		t.Fatal(err)
	}
	if report.Online || report.Installed || ProjectEngine(ObservationFromReport(report)).Ready {
		t.Fatalf("empty catalog leaked readiness: %#v", report)
	}
}

func newUIController(t *testing.T) *Controller {
	t.Helper()
	return newUIControllerWithOptions(t, uiControllerOptions{})
}

func newUIControllerWithSource(t *testing.T, source AgentEngineSource, config string) *Controller {
	t.Helper()
	return newUIControllerWithOptions(t, uiControllerOptions{source: source, config: config})
}

type uiControllerOptions struct {
	source          AgentEngineSource
	config          string
	engineVersion   string
	workDirRoot     *string
	observer        ImageUpdateObserver
	runtimeObserver AppRuntimeObserver
	logs            ServiceLogReader
	rollout         RolloutExecutor
	httpRule        HTTPRuleCreateHandle
	httpRuleList    HTTPRuleListHandle
	httpOffers      HTTPBackendOfferReplaceHandle
	appState        AppStateStore
	deployments     DeploymentStateStore
	files           AppFilesHandle
	remove          AppRemoveExecutor
	diskCleanup     DiskCleanupHandle
	backup          BackupRuntime
	backupSecrets   ScopedSecretSource
}

func newUIControllerWithOptions(t *testing.T, opts uiControllerOptions) *Controller {
	t.Helper()
	source := opts.source
	if source == nil {
		catalog := NewReportedEngineCatalog()
		version := opts.engineVersion
		if version == "" {
			version = "test"
		}
		catalog.Replace(AgentEngineReport{AgentID: "agent-1", Online: true, Installed: true, Version: version})
		source = catalog
	}
	config := opts.config
	if config == "" {
		config = `{"apps":[]}`
	}
	runtime := newUITestRuntime()
	workDirRoot := t.TempDir()
	if opts.workDirRoot != nil {
		workDirRoot = *opts.workDirRoot
	}
	runtime.filesRoot = workDirRoot
	logsHandle := opts.logs
	if logsHandle == nil {
		logsHandle = runtime
	}
	filesHandle := opts.files
	if filesHandle == nil {
		filesHandle = runtime
	}
	removeHandle := opts.remove
	if removeHandle == nil {
		removeHandle = runtime
	}
	httpRuleList := opts.httpRuleList
	if httpRuleList == nil {
		if lister, ok := opts.httpRule.(HTTPRuleListHandle); ok {
			httpRuleList = lister
		}
	}
	deployments := opts.deployments
	if deployments == nil {
		if backend, ok := opts.appState.(deploymentSnapshotStore); ok {
			deployments = newPersistedDeploymentStore(backend)
		}
	}
	controller, err := NewController(ControllerConfig{
		PackageDigest: "package", ArtifactDigest: "artifact",
		Admission: TypedHandleAdmissionFunc(func(context.Context, pluginsdk.RPCHandshakeRequest, []App) (PreparedAdmission, error) {
			return PreparedAdmissionFuncs{}, nil
		}),
		UIEngineSource:     source,
		UIApply:            runtime,
		UIStart:            runtime,
		UIStop:             runtime,
		UIRestart:          runtime,
		UILogs:             logsHandle,
		UIFiles:            filesHandle,
		UIRemove:           removeHandle,
		UIDiskCleanup:      opts.diskCleanup,
		UIHTTPRule:         opts.httpRule,
		UIHTTPRuleList:     httpRuleList,
		UIHTTPBackendOffer: opts.httpOffers,
		UIWorkDirRoot:      workDirRoot,
		UIImageObserver:    opts.observer,
		UIRuntimeObserver:  opts.runtimeObserver,
		UIRolloutExecutor:  opts.rollout,
		UIAppState:         opts.appState,
		UIDeploymentState:  deployments,
		UIBackup:           opts.backup,
		BackupSecrets:      opts.backupSecrets,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := controller.Handshake(context.Background(), pluginsdk.RPCHandshakeRequest{
		ABI: pluginsdk.RPCABIV1, PluginID: PluginID, PluginVersion: PluginVersion,
		PackageDigest: "package", ArtifactDigest: "artifact", GrantedScopes: requiredGrants(), Generation: "generation-1",
	}); err != nil {
		t.Fatal(err)
	}
	if response := controller.Prepare(context.Background(), pluginsdk.LifecycleRequest{
		Generation: "generation-1", Config: []byte(config),
	}); response.Error != nil {
		t.Fatal(response.Error)
	}
	if response := controller.Activate(context.Background(), pluginsdk.LifecycleRequest{Generation: "generation-1"}); response.Error != nil {
		t.Fatal(response.Error)
	}
	return controller
}

func uiRequest(method, path, body string) *http.Request {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set(appActorHeader, "panel/admin")
	req.Header.Set(appOperationHeader, "operation/ui-test")
	return req
}

func uiJSONRequest(method, path, body string) *http.Request {
	req := uiRequest(method, path, body)
	req.Header.Set("Content-Type", "application/json")
	return req
}

func jsonString(value string) string {
	encoded, _ := jsonQuote(value)
	return encoded
}

func uiDeployCompose(t *testing.T, controller *Controller, id, agentID, compose string) *httptest.ResponseRecorder {
	t.Helper()
	preview := httptest.NewRecorder()
	controller.ServeHTTP(preview, uiJSONRequest(http.MethodPost, "/api/apps/preview", `{"id":`+jsonString(id)+`,"agent_id":`+jsonString(agentID)+`,"compose":`+jsonString(compose)+`}`))
	confirm := ""
	if preview.Code == http.StatusOK {
		var payload struct {
			Preview riskPreviewView `json:"preview"`
		}
		if err := json.Unmarshal(preview.Body.Bytes(), &payload); err != nil {
			t.Fatalf("decode preview: %v body=%s", err, preview.Body.String())
		}
		confirm = payload.Preview.Digest
	}
	body := `{"id":` + jsonString(id) + `,"agent_id":` + jsonString(agentID) + `,"compose":` + jsonString(compose)
	if confirm != "" {
		body += `,"confirm":` + jsonString(confirm)
	}
	body += `}`
	created := httptest.NewRecorder()
	controller.ServeHTTP(created, uiJSONRequest(http.MethodPost, "/api/apps", body))
	return created
}

func jsonQuote(value string) (string, error) {
	var b strings.Builder
	b.WriteByte('"')
	for _, r := range value {
		switch r {
		case '\\', '"':
			b.WriteByte('\\')
			b.WriteRune(r)
		case '\n':
			b.WriteString(`\n`)
		case '\r':
			b.WriteString(`\r`)
		case '\t':
			b.WriteString(`\t`)
		default:
			b.WriteRune(r)
		}
	}
	b.WriteByte('"')
	return b.String(), nil
}

type uiAppView struct {
	ID            string
	Status        string
	Notice        string
	Version       string
	Compose       string
	Services      []string
	ServiceImages []appServiceView `json:"service_images"`
	Actions       []OpsAction
}

func decodeAppList(t *testing.T, payload []byte) []uiAppView {
	t.Helper()
	var decoded struct {
		Apps []uiAppView `json:"apps"`
	}
	if err := json.Unmarshal(payload, &decoded); err != nil {
		t.Fatalf("decode apps: %v body=%s", err, payload)
	}
	return decoded.Apps
}

func decodeAppDetail(t *testing.T, payload []byte) appView {
	t.Helper()
	var decoded appAPIResponse
	if err := json.Unmarshal(payload, &decoded); err != nil {
		t.Fatalf("decode app: %v body=%s", err, payload)
	}
	if decoded.App == nil {
		t.Fatalf("missing app: %s", payload)
	}
	return *decoded.App
}

func serviceViewByName(t *testing.T, views []appServiceView, name string) appServiceView {
	t.Helper()
	for _, view := range views {
		if view.Name == name {
			return view
		}
	}
	t.Fatalf("service %s missing: %#v", name, views)
	return appServiceView{}
}

func hasAppAction(view uiAppView, id string) bool {
	for _, action := range view.Actions {
		if action.ID == id {
			return true
		}
	}
	return false
}

func stringPtr(value string) *string {
	return &value
}

type recordedHTTPRuleDelete struct {
	AgentID     string
	RuleRef     string
	OperationID string
}

type recordingHTTPRuleCreate struct {
	specs           []HTTPRuleSpec
	rules           []HostHTTPRule
	deletes         []recordedHTTPRuleDelete
	err             error
	listErr         error
	deleteErr       error
	deleteDropsRule bool
}

func (handle *recordingHTTPRuleCreate) Create(_ context.Context, spec HTTPRuleSpec) (HostHTTPRule, error) {
	handle.specs = append(handle.specs, spec)
	if handle.err != nil {
		return HostHTTPRule{}, handle.err
	}
	rule := HostHTTPRule{
		Ref:     fmt.Sprintf("rule-%s-%d", spec.AppID, spec.Port),
		Domain:  spec.Domain,
		Port:    spec.Port,
		Backend: "http://127.0.0.1:" + strconv.Itoa(int(spec.Port)),
		AppID:   spec.AppID,
		AgentID: spec.AgentID,
		Enabled: true,
	}
	handle.rules = append(handle.rules, rule)
	return rule, nil
}

func (handle *recordingHTTPRuleCreate) List(_ context.Context, agentID string) ([]HostHTTPRule, error) {
	if handle.listErr != nil {
		return nil, handle.listErr
	}
	listed := make([]HostHTTPRule, 0, len(handle.rules))
	for _, rule := range handle.rules {
		if rule.AgentID == "" || rule.AgentID == agentID {
			listed = append(listed, rule)
		}
	}
	return listed, nil
}

func (handle *recordingHTTPRuleCreate) Delete(ctx context.Context, agentID, ruleRef string) error {
	handle.deletes = append(handle.deletes, recordedHTTPRuleDelete{
		AgentID: agentID, RuleRef: ruleRef, OperationID: hostOperationKeyFromContext(ctx),
	})
	if handle.deleteErr != nil && !handle.deleteDropsRule {
		return handle.deleteErr
	}
	kept := make([]HostHTTPRule, 0, len(handle.rules))
	for _, rule := range handle.rules {
		if rule.Ref != ruleRef {
			kept = append(kept, rule)
		}
	}
	handle.rules = kept
	return handle.deleteErr
}

type failingAppRemove struct {
	err error
}

func (executor failingAppRemove) RemoveApp(context.Context, App) error {
	return executor.err
}

type blockingAppRemove struct {
	started chan struct{}
	release chan struct{}
}

type blockingAppApply struct {
	inner   AppApplyExecutor
	started chan struct{}
	release chan struct{}
}

func (executor *blockingAppApply) ApplyApp(ctx context.Context, app App) error {
	select {
	case executor.started <- struct{}{}:
	default:
	}
	select {
	case <-executor.release:
	case <-ctx.Done():
		return ctx.Err()
	}
	if executor.inner != nil {
		return executor.inner.ApplyApp(ctx, app)
	}
	return nil
}

func (executor *blockingAppRemove) RemoveApp(ctx context.Context, _ App) error {
	select {
	case executor.started <- struct{}{}:
	default:
	}
	select {
	case <-executor.release:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

type recordingHTTPBackendOffers struct {
	offers [][]HTTPBackendCatalogOffer
	err    error
}

func (handle *recordingHTTPBackendOffers) ReplaceHTTPBackendOffers(_ context.Context, offers []HTTPBackendCatalogOffer) error {
	copied := append([]HTTPBackendCatalogOffer(nil), offers...)
	handle.offers = append(handle.offers, copied)
	return handle.err
}

type uiTestRuntime struct {
	applied   map[string]App
	running   map[string]bool
	restarts  map[string]int
	logs      map[string]string
	filesRoot string
}

func newUITestRuntime() *uiTestRuntime {
	return &uiTestRuntime{
		applied:  map[string]App{},
		running:  map[string]bool{},
		restarts: map[string]int{},
		logs:     map[string]string{},
	}
}

func (runtime *uiTestRuntime) ApplyApp(_ context.Context, app App) error {
	runtime.applied[app.ID] = app
	runtime.running[app.ID] = true
	runtime.logs[app.ID+"/web"] = "listening on :80\n"
	if runtime.filesRoot != "" {
		if dir, err := AppWorkDir(runtime.filesRoot, app.ID); err == nil {
			_ = os.MkdirAll(dir, 0o755)
		}
	}
	return nil
}

func (runtime *uiTestRuntime) Files(_ context.Context, app App, payload map[string]any, result any) error {
	if runtime == nil || strings.TrimSpace(runtime.filesRoot) == "" {
		return ErrTypedHandlesUnavailable
	}
	raw, err := json.Marshal(filesPluginCallPayload(payload))
	if err != nil {
		return err
	}
	var request filesCallRequest
	if err := json.Unmarshal(raw, &request); err != nil {
		return errors.New("files payload is invalid")
	}
	request.AppID = app.ID
	encoded, err := executeWorkspaceFiles(runtime.filesRoot, request)
	if err != nil {
		return err
	}
	if result == nil || len(encoded) == 0 {
		return nil
	}
	if err := json.Unmarshal(encoded, result); err != nil {
		return err
	}
	decodeFilesCallResult(result)
	return nil
}

func (runtime *uiTestRuntime) Start(_ context.Context, app App) error {
	if _, ok := runtime.applied[app.ID]; !ok {
		return errors.New("app is not deployed")
	}
	runtime.running[app.ID] = true
	return nil
}

func (runtime *uiTestRuntime) Stop(_ context.Context, app App) error {
	if _, ok := runtime.applied[app.ID]; !ok {
		return errors.New("app is not deployed")
	}
	runtime.running[app.ID] = false
	return nil
}

func (runtime *uiTestRuntime) Restart(_ context.Context, app App) error {
	if _, ok := runtime.applied[app.ID]; !ok {
		return errors.New("app is not deployed")
	}
	runtime.running[app.ID] = true
	runtime.restarts[app.ID]++
	return nil
}

func (runtime *uiTestRuntime) ReadLogs(_ context.Context, app App, service string) (string, error) {
	return runtime.logs[app.ID+"/"+service], nil
}

func (runtime *uiTestRuntime) RemoveApp(_ context.Context, app App) error {
	delete(runtime.applied, app.ID)
	delete(runtime.running, app.ID)
	delete(runtime.logs, app.ID+"/web")
	return nil
}

type recordingDiskCleanup struct {
	mu       sync.Mutex
	preview  DiskCleanupReport
	apply    DiskCleanupReport
	previews []string
	applies  []bool
	err      error
}

func (handle *recordingDiskCleanup) PreviewDiskCleanup(_ context.Context, agentID string) (DiskCleanupReport, error) {
	handle.mu.Lock()
	defer handle.mu.Unlock()
	handle.previews = append(handle.previews, agentID)
	if handle.err != nil {
		return DiskCleanupReport{}, handle.err
	}
	return handle.preview, nil
}

func (handle *recordingDiskCleanup) ApplyDiskCleanup(_ context.Context, agentID string, confirm bool) (DiskCleanupReport, error) {
	handle.mu.Lock()
	defer handle.mu.Unlock()
	handle.applies = append(handle.applies, confirm)
	if handle.err != nil {
		return DiskCleanupReport{}, handle.err
	}
	if !confirm {
		return DiskCleanupReport{Accepted: true, Unchanged: true, Empty: true}, nil
	}
	return handle.apply, nil
}

func assertDiskCleanupHandleIdle(t *testing.T, handle *recordingDiskCleanup) {
	t.Helper()
	handle.mu.Lock()
	defer handle.mu.Unlock()
	if len(handle.previews) != 0 || len(handle.applies) != 0 {
		t.Fatalf("eligibility failure mutated disk cleanup: previews=%#v applies=%#v", handle.previews, handle.applies)
	}
}

type uiTestDigest struct {
	current, latest string
}

type uiTestObserver struct {
	current, latest   string
	tags              []string
	tagsByImage       map[string][]string
	digestByImage     map[string]uiTestDigest
	listErr           error
	listErrByImage    map[string]error
	observeErr        error
	observeErrByImage map[string]error
}

func (observer *uiTestObserver) ObserveImage(_ context.Context, app App) (UpdateObservation, error) {
	if observer.observeErrByImage != nil {
		if err, ok := observer.observeErrByImage[app.Image]; ok {
			return UpdateObservation{}, err
		}
	}
	if observer.observeErr != nil {
		return UpdateObservation{}, observer.observeErr
	}
	if observer.digestByImage != nil {
		if pair, ok := observer.digestByImage[app.Image]; ok {
			return UpdateObservation{CurrentDigest: pair.current, LatestDigest: pair.latest}, nil
		}
	}
	return UpdateObservation{CurrentDigest: observer.current, LatestDigest: observer.latest}, nil
}

func (observer *uiTestObserver) ListImageTags(_ context.Context, app App) ([]string, error) {
	if observer.listErrByImage != nil {
		if err, ok := observer.listErrByImage[app.Image]; ok {
			return nil, err
		}
	}
	if observer.listErr != nil {
		return nil, observer.listErr
	}
	if observer.tagsByImage != nil {
		if tags, ok := observer.tagsByImage[app.Image]; ok {
			return append([]string(nil), tags...), nil
		}
	}
	return append([]string(nil), observer.tags...), nil
}

func confirmDigestUpdate(t *testing.T, controller *Controller, appID string) {
	t.Helper()
	app, ok := controller.appByID(appID)
	if !ok {
		t.Fatalf("app %s is missing", appID)
	}
	if err := controller.uiRollout.ConfirmUpdate(t.Context(), app); err != nil {
		t.Fatalf("ConfirmUpdate: %v", err)
	}
	if err := controller.setAppRunning(t.Context(), appID, true); err != nil {
		t.Fatalf("setAppRunning: %v", err)
	}
}

func nginxSemverTags() []string {
	return []string{"1.27.2", "1.28.0", "2.0.0", "1.27.2-rc.1"}
}

type uiTestRollout struct {
	calls   []string
	started []App
}

func (fake *uiTestRollout) Pull(context.Context, uint64, App) error {
	fake.calls = append(fake.calls, "pull")
	return nil
}
func (fake *uiTestRollout) Start(_ context.Context, _ uint64, app App) (string, error) {
	fake.calls = append(fake.calls, "start")
	fake.started = append(fake.started, app)
	return "new", nil
}
func (fake *uiTestRollout) Ready(context.Context, uint64, App, string) error {
	fake.calls = append(fake.calls, "ready")
	return nil
}
func (fake *uiTestRollout) Cutover(_ context.Context, _ uint64, _ string, target string) error {
	fake.calls = append(fake.calls, "cutover:"+target)
	return nil
}
func (fake *uiTestRollout) Drain(_ context.Context, _ uint64, _ App, target string) error {
	fake.calls = append(fake.calls, "drain:"+target)
	return nil
}
func (fake *uiTestRollout) Remove(_ context.Context, _ uint64, _ App, target string) error {
	fake.calls = append(fake.calls, "remove:"+target)
	return nil
}
func (fake *uiTestRollout) Inspect(context.Context, uint64, App, string) (RuntimeState, error) {
	return RuntimeState{Instances: map[string]bool{"new": true}}, nil
}

type blockingUIRollout struct {
	uiTestRollout
	started chan struct{}
	release chan struct{}
}

func (fake *blockingUIRollout) Pull(ctx context.Context, _ uint64, _ App) error {
	select {
	case fake.started <- struct{}{}:
	default:
	}
	select {
	case <-fake.release:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

type delayedDeploymentStore struct {
	base    DeploymentStateStore
	mu      sync.Mutex
	block   bool
	started chan struct{}
	release chan struct{}
}

func (store *delayedDeploymentStore) wait() {
	store.mu.Lock()
	block := store.block
	store.mu.Unlock()
	if !block {
		return
	}
	select {
	case store.started <- struct{}{}:
	default:
	}
	<-store.release
}

func (store *delayedDeploymentStore) Load(ctx context.Context, id string) (DeploymentRecord, bool, error) {
	return store.base.Load(ctx, id)
}

func (store *delayedDeploymentStore) AcquireLease(ctx context.Context, id string, version uint64, value Deployment, until time.Time) (DeploymentRecord, error) {
	store.wait()
	return store.base.AcquireLease(ctx, id, version, value, until)
}

func (store *delayedDeploymentStore) CompareAndSwap(ctx context.Context, id string, version, fence uint64, value Deployment) (DeploymentRecord, error) {
	store.wait()
	return store.base.CompareAndSwap(ctx, id, version, fence, value)
}

func (store *delayedDeploymentStore) DeleteCAS(ctx context.Context, id string, version, fence uint64) error {
	return store.base.DeleteCAS(ctx, id, version, fence)
}

func TestAppUIPageUsesSharedKitHostThemeAndDeployDrawer(t *testing.T) {
	t.Parallel()
	htmlBytes, err := appUIAssets.ReadFile("assets/ui/index.html")
	if err != nil {
		t.Fatal(err)
	}
	scriptBytes := readAppJSBundle(t)
	cssBytes := readAppCSSBundle(t)
	manifest, err := os.ReadFile("plugin.yaml")
	if err != nil {
		t.Fatal(err)
	}
	page := string(htmlBytes)
	js := string(scriptBytes)
	css := string(cssBytes)

	for _, want := range []string{
		`data-theme-mode="host"`,
		`src="ui-kit.js"`,
		`href="ui-kit.css"`,
		`class="page-head ui-page-head app-commandbar"`,
		`class="ui-dialog ui-dialog--drawer"`,
		`id="app-create"`,
		`id="command-palette-dialog"`,
		`id="detail-domain"`,
		`class="ui-tabs detail-nav"`,
		`role="tablist"`,
		`role="tab"`,
		`class="ui-tab detail-nav-item"`,
		`class="ui-card app-card"`,
		`class="ui-card panel"`,
		`class="ui-input"`,
		`class="ui-select"`,
	} {
		if !strings.Contains(page, want) {
			t.Fatalf("page missing shared-kit hook %q", want)
		}
	}
	for _, want := range []string{
		`openDialog(createPanel, idInput)`,
		`createPanel.close()`,
		`createCommandPalette`,
		`className = "ui-card app-card"`,
		`ui-btn ui-btn--danger-soft`,
	} {
		if !strings.Contains(js, want) {
			t.Fatalf("app.js missing kit behavior %q", want)
		}
	}
	if strings.Contains(js, "applyHostTheme") {
		t.Fatal("app.js still owns host theme mapping instead of ui-kit")
	}
	if strings.Contains(css, "[data-theme=") || strings.Contains(css, "--color-") {
		t.Fatal("style.css duplicates theme tokens instead of using ui-kit tokens")
	}
	for _, want := range []string{"var(--ui-primary)", "var(--ui-text)", "var(--ui-surface)", "var(--ui-border", "@media (max-width: 420px)"} {
		if !strings.Contains(css, want) {
			t.Fatalf("style.css missing ui-kit token/rule %q", want)
		}
	}
	if !strings.Contains(page, `id="deploy-toggle"`) || !strings.Contains(page, `id="app-search"`) || !strings.Contains(page, `id="app-filter"`) {
		t.Fatal("list first screen lost search/filter/deploy hooks")
	}
	for _, section := range []string{"overview", "compose", "files", "logs", "http"} {
		if !strings.Contains(page, `data-section-panel="`+section+`"`) {
			t.Fatalf("detail section %q is missing", section)
		}
	}
	controller := newUIController(t)
	for _, name := range []string{"ui-kit.css", "ui-kit.js"} {
		if !strings.Contains(string(manifest), "- assets/ui/"+name) {
			t.Fatalf("ui-kit asset omitted from package: %s", name)
		}
		want, err := appUIAssets.ReadFile("assets/ui/" + name)
		if err != nil {
			t.Fatal(err)
		}
		response := httptest.NewRecorder()
		controller.ServeHTTP(response, uiRequest(http.MethodGet, "/"+name, ""))
		if response.Code != http.StatusOK || response.Body.String() != string(want) {
			t.Fatalf("ui-kit asset response status=%d bytes=%d", response.Code, response.Body.Len())
		}
	}
}

// recordingBackupRuntime stands in for the control-plane backup handle.
type recordingBackupRuntime struct {
	mu         sync.Mutex
	records    []BackupRecord
	fail       error
	failConfig error
	testErr    error
	syncRes    BackupSyncResult
	runCalls   []struct{ AppID, RepoID, Note string }
	restores   []struct{ Record, Target, Confirm, Generation string }
	deletes    []struct {
		Record, Confirm, Agent string
		LocalOnly              bool
	}
	testCalls []struct {
		AgentID string
		Repo    BackupS3Repository
	}
	syncCalls []struct {
		AgentID string
		Repo    BackupS3Repository
	}
	configs      []json.RawMessage
	requireConf  bool
	restoredApps map[string]App
}

func (fake *recordingBackupRuntime) ListBackups(context.Context) ([]BackupRecord, error) {
	fake.mu.Lock()
	defer fake.mu.Unlock()
	if fake.fail != nil {
		return nil, fake.fail
	}
	return append([]BackupRecord(nil), fake.records...), nil
}

func (fake *recordingBackupRuntime) GetBackup(_ context.Context, recordID string) (BackupRecord, bool, error) {
	fake.mu.Lock()
	defer fake.mu.Unlock()
	for _, rec := range fake.records {
		if rec.ID == recordID {
			return rec, true, nil
		}
	}
	return BackupRecord{}, false, nil
}

func (fake *recordingBackupRuntime) RunBackup(_ context.Context, appID string, repo BackupS3Repository, note string) (BackupRecord, error) {
	fake.mu.Lock()
	defer fake.mu.Unlock()
	fake.runCalls = append(fake.runCalls, struct{ AppID, RepoID, Note string }{appID, repo.ID, note})
	if fake.fail != nil {
		return BackupRecord{}, fake.fail
	}
	objKey := "media-20261022T080910Z.tar.zst"
	if repo.Prefix != "" {
		objKey = repo.Prefix + "/" + objKey
	}
	rec := BackupRecord{
		ID: "media-20261022T080910Z.tar.zst", AppID: appID, OriginAgentID: "agent-1",
		RepositoryID: repo.ID, ObjectKey: objKey,
		Created: "2026-10-22T08:09:10Z", SizeBytes: 4096, SHA256: backupRunTestSHA256, Note: note,
	}
	fake.records = append([]BackupRecord{rec}, fake.records...)
	return rec, nil
}

func (fake *recordingBackupRuntime) RestoreBackup(_ context.Context, recordID, targetAgentID, confirm, generation string, _ BackupSettings) (App, error) {
	fake.mu.Lock()
	defer fake.mu.Unlock()
	if fake.requireConf && confirm != "media" {
		return App{}, ErrDeleteUnconfirmed
	}
	if fake.fail != nil {
		return App{}, fake.fail
	}
	fake.restores = append(fake.restores, struct{ Record, Target, Confirm, Generation string }{recordID, targetAgentID, confirm, generation})
	if app, ok := fake.restoredApps[recordID]; ok {
		app.AgentID = targetAgentID
		if app.Generation == "" {
			app.Generation = generation
		}
		_ = app.bindCompose()
		return app, nil
	}
	app := App{ID: "media", AgentID: targetAgentID, Compose: backupRunTestCompose, Generation: generation}
	_ = app.bindCompose()
	return app, nil
}

func (fake *recordingBackupRuntime) DeleteBackup(_ context.Context, recordID, confirm, agentID string, localOnly bool, _ BackupSettings) error {
	fake.mu.Lock()
	defer fake.mu.Unlock()
	if confirm != "media" {
		return ErrDeleteUnconfirmed
	}
	if fake.fail != nil {
		return fake.fail
	}
	fake.deletes = append(fake.deletes, struct {
		Record, Confirm, Agent string
		LocalOnly              bool
	}{recordID, confirm, agentID, localOnly})
	return nil
}

func (fake *recordingBackupRuntime) TestS3Repository(_ context.Context, agentID string, repo BackupS3Repository) error {
	fake.mu.Lock()
	defer fake.mu.Unlock()
	fake.testCalls = append(fake.testCalls, struct {
		AgentID string
		Repo    BackupS3Repository
	}{agentID, repo})
	if fake.testErr != nil {
		return fake.testErr
	}
	return fake.fail
}

func (fake *recordingBackupRuntime) SyncS3Repository(_ context.Context, agentID string, repo BackupS3Repository) (BackupSyncResult, error) {
	fake.mu.Lock()
	defer fake.mu.Unlock()
	fake.syncCalls = append(fake.syncCalls, struct {
		AgentID string
		Repo    BackupS3Repository
	}{agentID, repo})
	if fake.fail != nil {
		return BackupSyncResult{}, fake.fail
	}
	if len(fake.syncRes.Records) > 0 {
		fake.records = append([]BackupRecord(nil), fake.syncRes.Records...)
	}
	return fake.syncRes, nil
}

func (fake *recordingBackupRuntime) StoreInstanceConfig(_ context.Context, config json.RawMessage) error {
	fake.mu.Lock()
	defer fake.mu.Unlock()
	if fake.failConfig != nil {
		return fake.failConfig
	}
	fake.configs = append(fake.configs, append(json.RawMessage(nil), config...))
	return nil
}

// fakeBackupSecretWriter stands in for the Host scoped-secret transport and
// enforces the real pluginsdk.ValidateScopedSecretBinding contract (unique ID
// on Create, exact active version on Rotate/Revoke, no reuse after revoke).
type fakeBackupSecretWriter struct {
	mu       sync.Mutex
	requests []pluginsdk.ScopedSecretRequest
	records  map[string]*pluginsdk.ScopedSecretRecord
	fail     error
}

func (fake *fakeBackupSecretWriter) ScopedSecret(_ context.Context, request pluginsdk.ScopedSecretRequest) (pluginsdk.ScopedSecretResponse, error) {
	fake.mu.Lock()
	defer fake.mu.Unlock()
	fake.requests = append(fake.requests, request)
	if fake.fail != nil {
		return pluginsdk.ScopedSecretResponse{}, fake.fail
	}
	if fake.records == nil {
		fake.records = map[string]*pluginsdk.ScopedSecretRecord{}
	}
	existing := fake.records[request.Reference.ID]
	if err := pluginsdk.ValidateScopedSecretBinding(request, request.Binding, existing, requiredGrants(), []string{backupSecretScope}); err != nil {
		return pluginsdk.ScopedSecretResponse{}, err
	}
	switch request.Action {
	case pluginsdk.ScopedSecretCreate, pluginsdk.ScopedSecretRotate:
		version := fmt.Sprintf("version-%020d", len(fake.requests))
		ref := pluginsdk.ScopedSecretReference{
			InstanceID: request.Reference.InstanceID, ID: request.Reference.ID,
			Version: version, Scope: backupSecretScope,
		}
		fake.records[request.Reference.ID] = &pluginsdk.ScopedSecretRecord{Reference: ref, Active: true}
		return pluginsdk.ScopedSecretResponse{Reference: ref}, nil
	case pluginsdk.ScopedSecretRevoke:
		existing.Active = false
		return pluginsdk.ScopedSecretResponse{Reference: request.Reference, Revoked: true}, nil
	default:
		return pluginsdk.ScopedSecretResponse{}, fmt.Errorf("unexpected scoped secret action %q", request.Action)
	}
}

func newBackupUITestController(t *testing.T, backup BackupRuntime) *Controller {
	t.Helper()
	controller := newUIControllerWithOptions(t, uiControllerOptions{backup: backup})
	uiDeployCompose(t, controller, "media", "agent-1", "services:\n  web:\n    image: nginx:1.27\n    ports:\n      - \"8080:80\"\n    volumes:\n      - ./config:/etc/nginx/conf.d\n      - appdata:/var/lib/app\n      - /host/var:/var/host\n")
	return controller
}

func TestAppUIDetailDecoratesBackupPoolScopeAndRecords(t *testing.T) {
	backup := &recordingBackupRuntime{
		records: []BackupRecord{{
			ID: "media-20261022T080910Z.tar.zst", AppID: "media", OriginAgentID: "agent-1",
			RepositoryID: "primary", ObjectKey: "docker-app/media-20261022T080910Z.tar.zst",
			Created: "2026-10-22T08:09:10Z", SizeBytes: 4096, SHA256: backupRunTestSHA256, Note: "升级前",
		}},
	}
	controller := newBackupUITestController(t, backup)
	controller.setBackupSettings(backupRunTestSettings())
	recorder := httptest.NewRecorder()
	controller.ServeHTTP(recorder, uiRequest(http.MethodGet, "/api/apps/media", ""))
	if recorder.Code != http.StatusOK {
		t.Fatalf("detail status = %d body=%s", recorder.Code, recorder.Body.String())
	}
	view := decodeAppDetail(t, recorder.Body.Bytes())
	if view.Backup == nil || view.Backup.RepositoryCount != 1 || view.Backup.DefaultRepositoryID != "primary" {
		t.Fatalf("backup panel view = %#v", view.Backup)
	}
	if view.BackupScope == nil || !view.BackupScope.Compose ||
		len(view.BackupScope.RelativeBinds) != 1 || len(view.BackupScope.NamedVolumes) != 1 || len(view.BackupScope.SkippedHostBinds) != 1 {
		t.Fatalf("backup scope = %#v", view.BackupScope)
	}
	if len(view.Backups) != 1 {
		t.Fatalf("backup records = %#v", view.Backups)
	}
	record := view.Backups[0]
	if record.AppID != "media" || !record.AppExists || record.RepositoryID != "primary" || record.RepositoryName != "主仓库" || record.RepositoryMissing || record.Note != "升级前" {
		t.Fatalf("backup record view = %#v", record)
	}
}

func TestAppUIBackupCenterRepositoriesCRUDTestAndSync(t *testing.T) {
	t.Setenv(pluginsdk.EnvPluginInstanceID, "instance-a")
	secrets := &fakeBackupSecretWriter{}
	backup := &recordingBackupRuntime{
		syncRes: BackupSyncResult{
			Added: 1, Existing: 0, Skipped: 1,
			Records: []BackupRecord{{
				ID: "deleted-app-20261022T080910Z.tar.zst", AppID: "deleted-app", OriginAgentID: "agent-9",
				RepositoryID: "lan", ObjectKey: "lan/deleted-app-20261022T080910Z.tar.zst",
				Created: "2026-10-22T08:09:10Z", SizeBytes: 2048, SHA256: backupRunTestSHA256, Note: "同步发现",
			}},
		},
	}
	// Start with ZERO deployed apps to verify Backup Center works even on an empty cluster.
	controller := newUIControllerWithOptions(t, uiControllerOptions{backup: backup, backupSecrets: secrets})

	// 1. Pre-save connection test writes a unique transient probe secret
	// (backup-s3-probe-*) without touching instance.config, and revokes it immediately after.
	recorder := httptest.NewRecorder()
	controller.ServeHTTP(recorder, uiJSONRequest(http.MethodPost, "/api/backup/repositories/test",
		`{"agent_id":"agent-1","endpoint":"http://192.168.1.20:9000","region":"local","bucket":"lan-backups","prefix":"lan","access_key_id":"KEY","secret_access_key":"SECRET"}`))
	if recorder.Code != http.StatusOK {
		t.Fatalf("pre-save test status = %d body=%s", recorder.Code, recorder.Body.String())
	}
	if len(secrets.requests) != 2 ||
		secrets.requests[0].Action != pluginsdk.ScopedSecretCreate ||
		!strings.HasPrefix(secrets.requests[0].Reference.ID, backupS3ProbeSecretID+"-") ||
		secrets.requests[1].Action != pluginsdk.ScopedSecretRevoke ||
		secrets.requests[1].Reference.ID != secrets.requests[0].Reference.ID {
		t.Fatalf("probe create+revoke requests = %#v", secrets.requests)
	}
	firstProbeID := secrets.requests[0].Reference.ID
	if secrets.records[firstProbeID].Active {
		t.Fatal("probe secret was not revoked after pre-save test")
	}
	if len(backup.configs) != 0 {
		t.Fatalf("pre-save test persisted config: %d", len(backup.configs))
	}
	if len(backup.testCalls) != 1 || backup.testCalls[0].AgentID != "agent-1" || !strings.Contains(backup.testCalls[0].Repo.CredentialsSecret, firstProbeID) {
		t.Fatalf("test calls = %#v", backup.testCalls)
	}

	// 1b. Second pre-save test on a freshly restarted controller (sharing the same Host secret store)
	// allocates a fresh unique probe secret ID, revokes it on failure, and maps S3 stage errors to Chinese without leaking credentials.
	controller = newUIControllerWithOptions(t, uiControllerOptions{backup: backup, backupSecrets: secrets})
	backup.testErr = &SafeError{Class: ErrTypedHandlesUnavailable, Message: "backup-s3 failed: credentials were rejected"}
	recorder = httptest.NewRecorder()
	controller.ServeHTTP(recorder, uiJSONRequest(http.MethodPost, "/api/backup/repositories/test",
		`{"agent_id":"agent-1","endpoint":"http://192.168.1.20:9000","bucket":"lan-backups","access_key_id":"KEY2","secret_access_key":"SUPERSECRET"}`))
	backup.testErr = nil
	if recorder.Code != http.StatusBadGateway || !strings.Contains(recorder.Body.String(), "S3 凭证被拒绝") || strings.Contains(recorder.Body.String(), "SUPERSECRET") {
		t.Fatalf("failed test response = %d %s", recorder.Code, recorder.Body.String())
	}
	if len(secrets.requests) != 4 ||
		secrets.requests[2].Action != pluginsdk.ScopedSecretCreate ||
		secrets.requests[2].Reference.ID == firstProbeID ||
		secrets.requests[3].Action != pluginsdk.ScopedSecretRevoke ||
		secrets.requests[3].Reference.ID != secrets.requests[2].Reference.ID {
		t.Fatalf("second probe create+revoke requests = %#v", secrets.requests[2:])
	}

	// 1c. Offline agent is rejected before dispatching test or creating probe secret.
	recorder = httptest.NewRecorder()
	controller.ServeHTTP(recorder, uiJSONRequest(http.MethodPost, "/api/backup/repositories/test",
		`{"agent_id":"agent-offline","endpoint":"http://192.168.1.20:9000","bucket":"lan-backups","access_key_id":"KEY2","secret_access_key":"SECRET2"}`))
	if recorder.Code != http.StatusConflict || !strings.Contains(recorder.Body.String(), "在线节点") {
		t.Fatalf("offline test response = %d %s", recorder.Code, recorder.Body.String())
	}

	// 2. Create two named S3 repositories (https + http plaintext, testing uppercase scheme normalization too).
	recorder = httptest.NewRecorder()
	controller.ServeHTTP(recorder, uiJSONRequest(http.MethodPost, "/api/backup/repositories",
		`{"id":"primary","name":"主仓库","endpoint":"HTTPS://s3.example.test/","region":"us-east-1","bucket":"backups","prefix":"/docker-app/","access_key_id":"K1","secret_access_key":"S1"}`))
	if recorder.Code != http.StatusOK {
		t.Fatalf("create primary status = %d body=%s", recorder.Code, recorder.Body.String())
	}
	recorder = httptest.NewRecorder()
	controller.ServeHTTP(recorder, uiJSONRequest(http.MethodPost, "/api/backup/repositories",
		`{"id":"lan","name":"内网 MinIO","endpoint":"http://192.168.1.20:9000","bucket":"lan-backups","prefix":"lan","access_key_id":"K2","secret_access_key":"S2"}`))
	if recorder.Code != http.StatusOK {
		t.Fatalf("create lan status = %d body=%s", recorder.Code, recorder.Body.String())
	}
	if len(secrets.requests) != 6 ||
		!strings.HasPrefix(secrets.requests[4].Reference.ID, "backup-s3-primary-") ||
		!strings.HasPrefix(secrets.requests[5].Reference.ID, "backup-s3-lan-") {
		t.Fatalf("per-repo secret ids = %#v", secrets.requests[4:])
	}
	lanSecretID := secrets.requests[5].Reference.ID

	// 3. Edit repository without re-entering credentials keeps existing secret and switches default.
	recorder = httptest.NewRecorder()
	controller.ServeHTTP(recorder, uiJSONRequest(http.MethodPost, "/api/backup/repositories",
		`{"id":"lan","name":"内网 MinIO-新","endpoint":"http://192.168.1.20:9000","bucket":"lan-backups","prefix":"lan","test_agent_id":"agent-1","is_default":true}`))
	if recorder.Code != http.StatusOK {
		t.Fatalf("edit lan status = %d body=%s", recorder.Code, recorder.Body.String())
	}
	if len(secrets.requests) != 6 {
		t.Fatalf("edit without credentials unexpectedly wrote secret: %d", len(secrets.requests))
	}

	// 3b. Edit repository with new credentials rotates its existing secret ID in place; half-filled credentials are rejected.
	recorder = httptest.NewRecorder()
	controller.ServeHTTP(recorder, uiJSONRequest(http.MethodPost, "/api/backup/repositories",
		`{"id":"lan","name":"内网 MinIO-新","endpoint":"http://192.168.1.20:9000","bucket":"lan-backups","access_key_id":"ONLY_KEY"}`))
	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("half-filled credentials status = %d body=%s", recorder.Code, recorder.Body.String())
	}
	recorder = httptest.NewRecorder()
	controller.ServeHTTP(recorder, uiJSONRequest(http.MethodPost, "/api/backup/repositories",
		`{"id":"lan","name":"内网 MinIO-新","endpoint":"http://192.168.1.20:9000","bucket":"lan-backups","prefix":"lan","access_key_id":"K2_NEW","secret_access_key":"S2_NEW"}`))
	if recorder.Code != http.StatusOK {
		t.Fatalf("rotate lan creds status = %d body=%s", recorder.Code, recorder.Body.String())
	}
	if len(secrets.requests) != 7 || secrets.requests[6].Reference.ID != lanSecretID || secrets.requests[6].Action != pluginsdk.ScopedSecretRotate {
		t.Fatalf("rotate lan secret requests = %#v", secrets.requests[6:])
	}
	settings := controller.BackupSettingsSnapshot()
	def, ok := settings.DefaultRepository()
	if !ok || def.TestAgentID != "agent-1" || def.ID != "lan" || def.Name != "内网 MinIO-新" || !def.IsPlaintextHTTP() {
		t.Fatalf("default repo = %#v ok=%v", def, ok)
	}
	primaryRepo, _ := settings.RepositoryByID("primary")
	if primaryRepo.Endpoint != "https://s3.example.test" {
		t.Fatalf("uppercase scheme was not normalized: %q", primaryRepo.Endpoint)
	}

	// 4. Sync remote S3 repository discovers deleted-app snapshot.
	recorder = httptest.NewRecorder()
	controller.ServeHTTP(recorder, uiJSONRequest(http.MethodPost, "/api/backup/repositories/lan/sync", `{"agent_id":"agent-1"}`))
	if recorder.Code != http.StatusOK {
		t.Fatalf("sync status = %d body=%s", recorder.Code, recorder.Body.String())
	}
	var syncPayload struct {
		Sync         *backupSyncView   `json:"sync"`
		BackupCenter *backupCenterView `json:"backup_center"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &syncPayload); err != nil || syncPayload.Sync == nil || syncPayload.Sync.Added != 1 || syncPayload.Sync.Skipped != 1 {
		t.Fatalf("sync response = %s err=%v", recorder.Body.String(), err)
	}
	if len(syncPayload.BackupCenter.Records) != 1 || syncPayload.BackupCenter.Records[0].AppExists {
		t.Fatalf("synced deleted-app record = %#v", syncPayload.BackupCenter.Records)
	}

	// 5. Delete repository revokes its scoped secret, promotes remaining default, and marks referencing records repository_missing.
	recorder = httptest.NewRecorder()
	controller.ServeHTTP(recorder, uiRequest(http.MethodDelete, "/api/backup/repositories/lan", ""))
	if recorder.Code != http.StatusOK {
		t.Fatalf("delete repo status = %d body=%s", recorder.Code, recorder.Body.String())
	}
	if secrets.records[lanSecretID].Active {
		t.Fatal("deleted repo secret was not revoked")
	}
	var delPayload struct {
		BackupCenter *backupCenterView `json:"backup_center"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &delPayload); err != nil || delPayload.BackupCenter == nil {
		t.Fatalf("delete repo payload = %s err=%v", recorder.Body.String(), err)
	}
	if delPayload.BackupCenter.DefaultRepositoryID != "primary" || len(delPayload.BackupCenter.Repositories) != 1 {
		t.Fatalf("remaining repos = %#v", delPayload.BackupCenter)
	}
	if len(delPayload.BackupCenter.Records) != 1 || !delPayload.BackupCenter.Records[0].RepositoryMissing {
		t.Fatalf("expected repository_missing on orphaned record: %#v", delPayload.BackupCenter.Records)
	}

	// 6. Recreating a deleted repo ID ("lan") succeeds even after a transient StoreInstanceConfig failure
	// (which revokes the orphaned secret cleanly).
	backup.failConfig = ErrOperationFailed
	recorder = httptest.NewRecorder()
	controller.ServeHTTP(recorder, uiJSONRequest(http.MethodPost, "/api/backup/repositories",
		`{"id":"lan","name":"重建内网仓","endpoint":"http://192.168.1.20:9000","bucket":"lan-backups","access_key_id":"K3","secret_access_key":"S3"}`))
	backup.failConfig = nil
	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf("transient config fail status = %d body=%s", recorder.Code, recorder.Body.String())
	}
	failedCreateID := secrets.requests[len(secrets.requests)-2].Reference.ID
	if secrets.records[failedCreateID].Active {
		t.Fatal("orphaned secret from failed StoreInstanceConfig was not revoked")
	}
	recorder = httptest.NewRecorder()
	controller.ServeHTTP(recorder, uiJSONRequest(http.MethodPost, "/api/backup/repositories",
		`{"id":"lan","name":"重建内网仓","endpoint":"http://192.168.1.20:9000","bucket":"lan-backups","access_key_id":"K3","secret_access_key":"S3"}`))
	if recorder.Code != http.StatusOK {
		t.Fatalf("recreate lan after delete+retry status = %d body=%s", recorder.Code, recorder.Body.String())
	}

	// 7. A repository with valid ID "test" can be created, synced, and deleted (DELETE /api/backup/repositories/test).
	recorder = httptest.NewRecorder()
	controller.ServeHTTP(recorder, uiJSONRequest(http.MethodPost, "/api/backup/repositories",
		`{"id":"test","name":"测试仓库","endpoint":"https://s3.example.test","bucket":"test-bucket","access_key_id":"KT","secret_access_key":"ST"}`))
	if recorder.Code != http.StatusOK {
		t.Fatalf("create repo id=test status = %d body=%s", recorder.Code, recorder.Body.String())
	}
	recorder = httptest.NewRecorder()
	controller.ServeHTTP(recorder, uiRequest(http.MethodDelete, "/api/backup/repositories/test", ""))
	if recorder.Code != http.StatusOK {
		t.Fatalf("DELETE /api/backup/repositories/test status = %d body=%s", recorder.Code, recorder.Body.String())
	}
	if _, exists := controller.BackupSettingsSnapshot().RepositoryByID("test"); exists {
		t.Fatal("repo id=test still exists after DELETE")
	}
}

func TestBackupRepositoryWritesForwardHostOperationID(t *testing.T) {
	t.Setenv(pluginsdk.EnvPluginInstanceID, "instance-a")
	var keys []string
	runtime := newHostCapabilityRuntime(hostCallFunc(func(_ context.Context, call pluginsdk.HostRuntimeCall, target any) error {
		if call.Operation == "state.get" {
			return copyHostResult(map[string]any{"found": false}, target)
		}
		if call.Operation != pluginsdk.HostRuntimeInstanceConfig || call.OperationID == "" {
			return errors.New("expected instance.config with an operation ID")
		}
		if bytes.Contains(call.Payload, []byte("private-test-value")) {
			t.Fatal("configuration includes raw repository credentials")
		}
		keys = append(keys, call.OperationID)
		return copyHostResult(pluginsdk.InstanceConfigResponse{Stored: true}, target)
	}))
	controller := newUIControllerWithOptions(t, uiControllerOptions{backup: runtime, backupSecrets: &fakeBackupSecretWriter{}})
	const path = "/api/backup/repositories"
	for _, tc := range []struct {
		key, method, suffix, body string
	}{
		{"operation/ui/create", http.MethodPost, "", `{"id":"primary","name":"Main","endpoint":"https://s3.example.test","bucket":"backups","access_key_id":"test","secret_access_key":"private-test-value"}`},
		{"operation/ui/edit", http.MethodPost, "", `{"id":"primary","name":"Renamed","endpoint":"https://s3.example.test","bucket":"backups"}`},
		{"operation/ui/delete", http.MethodDelete, "/primary", ""},
	} {
		req := uiJSONRequest(tc.method, path+tc.suffix, tc.body)
		req.Header.Set(appOperationHeader, tc.key)
		recorder := httptest.NewRecorder()
		controller.ServeHTTP(recorder, req)
		if recorder.Code != http.StatusOK || len(keys) != 1 || keys[0] != tc.key {
			t.Fatalf("%s: status %d, instance.config keys %v", tc.key, recorder.Code, keys)
		}
		keys = nil
	}
	for range 2 {
		if err := runtime.StoreInstanceConfig(t.Context(), json.RawMessage(`{"apps":[]}`)); err != nil {
			t.Fatal(err)
		}
	}
	if len(keys) != 2 || keys[0] == keys[1] {
		t.Fatalf("expected distinct write IDs without a UI header, got %v", keys)
	}
}

func TestAppUIBackupTestWithRealHostRuntimeReturnsStaged502Error(t *testing.T) {
	t.Setenv(pluginsdk.EnvPluginInstanceID, "instance-a")
	secrets := &fakeBackupSecretWriter{}
	runtime := newHostCapabilityRuntime(hostCallFunc(func(_ context.Context, call pluginsdk.HostRuntimeCall, _ any) error {
		if call.Operation == pluginsdk.HostRuntimePluginCall {
			return errors.New("backup-s3 test failed: credentials were rejected; echo RAW_SECRET")
		}
		return nil
	}))
	controller := newUIControllerWithOptions(t, uiControllerOptions{backup: runtime, backupSecrets: secrets})
	recorder := httptest.NewRecorder()
	controller.ServeHTTP(recorder, uiJSONRequest(http.MethodPost, "/api/backup/repositories/test",
		`{"agent_id":"agent-1","endpoint":"https://s3.example.test","bucket":"backups","access_key_id":"AK","secret_access_key":"RAW_SECRET"}`))
	if recorder.Code != http.StatusBadGateway {
		t.Fatalf("status = %d want 502; body=%s", recorder.Code, recorder.Body.String())
	}
	if !strings.Contains(recorder.Body.String(), "S3 凭证被拒绝") || strings.Contains(recorder.Body.String(), "RAW_SECRET") {
		t.Fatalf("body = %s", recorder.Body.String())
	}
}

func TestAppUIBackupRunRestoreDeletedAppAndDelete(t *testing.T) {
	backup := &recordingBackupRuntime{requireConf: true}
	catalog := NewReportedEngineCatalog()
	catalog.Replace(AgentEngineReport{AgentID: "agent-1", Online: true, Installed: true, Version: "test"})
	catalog.Replace(AgentEngineReport{AgentID: "agent-2", Online: true, Installed: true, Version: "test"})
	controller := newUIControllerWithOptions(t, uiControllerOptions{backup: backup, source: catalog})
	uiDeployCompose(t, controller, "media", "agent-1", "services:\n  web:\n    image: nginx:1.27\n    ports:\n      - \"8080:80\"\n")
	controller.setBackupSettings(backupRunTestSettings())

	// 1. Run backup via top-level /api/backup/run with note (async 202 + task).
	recorder := httptest.NewRecorder()
	controller.ServeHTTP(recorder, uiJSONRequest(http.MethodPost, "/api/backup/run", `{"app_id":"media","repository_id":"primary","note":"发布前"}`))
	if recorder.Code != http.StatusAccepted {
		t.Fatalf("backup run status = %d body=%s", recorder.Code, recorder.Body.String())
	}
	var runResp appAPIResponse
	if err := json.Unmarshal(recorder.Body.Bytes(), &runResp); err != nil || runResp.Task == nil || runResp.Task.ID == "" {
		t.Fatalf("backup run task response invalid: err=%v body=%s", err, recorder.Body.String())
	}
	runResult, waitErr := controller.asyncJobs.WaitForTask(context.Background(), runResp.Task.ID)
	if waitErr != nil || runResult.Record.Status != ActivityStatusSucceeded {
		t.Fatalf("backup run task failed: err=%v result=%#v", waitErr, runResult)
	}
	if len(backup.runCalls) != 1 || backup.runCalls[0].RepoID != "primary" || backup.runCalls[0].Note != "发布前" {
		t.Fatalf("run calls = %#v", backup.runCalls)
	}
	// Polling GET /api/tasks/{id} returns the finished task and backup_record.
	taskRec := httptest.NewRecorder()
	controller.ServeHTTP(taskRec, uiRequest(http.MethodGet, "/api/tasks/"+runResp.Task.ID, ""))
	if taskRec.Code != http.StatusOK || !strings.Contains(taskRec.Body.String(), `"backup_record"`) {
		t.Fatalf("task poll status = %d body=%s", taskRec.Code, taskRec.Body.String())
	}

	// 2. Overwrite restore without confirm is rejected synchronously before queuing.
	recorder = httptest.NewRecorder()
	controller.ServeHTTP(recorder, uiJSONRequest(http.MethodPost, "/api/backup/restore", `{"record_id":"media-20261022T080910Z.tar.zst","target_agent_id":"agent-1"}`))
	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("unconfirmed restore status = %d body=%s", recorder.Code, recorder.Body.String())
	}

	// 3. Restore deleted app onto a zero-app ready agent succeeds asynchronously and updates controller.Apps().
	backup.requireConf = false
	backup.restoredApps = map[string]App{
		"deleted-app-20261022T080910Z.tar.zst": {ID: "deleted-app", Compose: backupRunTestCompose},
	}
	recorder = httptest.NewRecorder()
	controller.ServeHTTP(recorder, uiJSONRequest(http.MethodPost, "/api/backup/restore", `{"record_id":"deleted-app-20261022T080910Z.tar.zst","target_agent_id":"agent-2"}`))
	if recorder.Code != http.StatusAccepted {
		t.Fatalf("deleted-app restore status = %d body=%s", recorder.Code, recorder.Body.String())
	}
	var restoreResp appAPIResponse
	if err := json.Unmarshal(recorder.Body.Bytes(), &restoreResp); err != nil || restoreResp.Task == nil || restoreResp.Task.ID == "" {
		t.Fatalf("restore task response invalid: err=%v body=%s", err, recorder.Body.String())
	}
	restoreResult, waitErr := controller.asyncJobs.WaitForTask(context.Background(), restoreResp.Task.ID)
	if waitErr != nil || restoreResult.Record.Status != ActivityStatusSucceeded {
		t.Fatalf("restore task failed: err=%v result=%#v", waitErr, restoreResult)
	}
	if restored, ok := controller.appByID("deleted-app"); !ok || restored.AgentID != "agent-2" {
		t.Fatalf("controller did not adopt restored deleted-app: ok=%v app=%#v", ok, restored)
	}

	// 4. Delete backup enforces confirm and forwards agent_id / local_only.
	recorder = httptest.NewRecorder()
	controller.ServeHTTP(recorder, uiJSONRequest(http.MethodPost, "/api/backup/delete", `{"record_id":"media-20261022T080910Z.tar.zst","confirm":"wrong"}`))
	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("unconfirmed delete status = %d body=%s", recorder.Code, recorder.Body.String())
	}
	recorder = httptest.NewRecorder()
	controller.ServeHTTP(recorder, uiJSONRequest(http.MethodPost, "/api/backup/delete", `{"record_id":"media-20261022T080910Z.tar.zst","confirm":"media","agent_id":"agent-2","local_only":true}`))
	if recorder.Code != http.StatusOK {
		t.Fatalf("delete status = %d body=%s", recorder.Code, recorder.Body.String())
	}
	if len(backup.deletes) != 1 || !backup.deletes[0].LocalOnly || backup.deletes[0].Agent != "agent-2" {
		t.Fatalf("delete calls = %#v", backup.deletes)
	}

	// 5. Legacy node/single-slot routes are completely removed (404).
	for _, legacyPath := range []string{"/api/backup-settings", "/api/apps/media/backup-run", "/api/apps/media/backup-restore", "/api/apps/media/backup-delete"} {
		recorder = httptest.NewRecorder()
		controller.ServeHTTP(recorder, uiJSONRequest(http.MethodPost, legacyPath, `{}`))
		if recorder.Code != http.StatusNotFound {
			t.Fatalf("legacy route %s status = %d want 404", legacyPath, recorder.Code)
		}
	}
}

func TestAppUIBackupActionsWithoutHandleFailClosed(t *testing.T) {
	controller := newBackupUITestController(t, nil)
	for _, path := range []string{"/api/backup/repositories", "/api/backup/repositories/test", "/api/backup/repositories/primary/sync", "/api/backup/run", "/api/backup/restore", "/api/backup/delete"} {
		recorder := httptest.NewRecorder()
		controller.ServeHTTP(recorder, uiJSONRequest(http.MethodPost, path, `{}`))
		if recorder.Code != http.StatusServiceUnavailable {
			t.Fatalf("%s without handle status = %d", path, recorder.Code)
		}
	}
	recorder := httptest.NewRecorder()
	controller.ServeHTTP(recorder, uiRequest(http.MethodGet, "/api/backup/center", ""))
	if recorder.Code != http.StatusOK || !strings.Contains(recorder.Body.String(), "备份服务不可用") {
		t.Fatalf("center without handle status = %d body=%s", recorder.Code, recorder.Body.String())
	}
}

func TestMergeBackupSettingsConfigKeepsHostFields(t *testing.T) {
	document := []byte(`{"apps":[{"id":"media","compose":"services: {}","generation":"g1"}],"registry_mirror":"https://mirror.example.test","resource_group_ref":"resource-group/docker-app"}`)
	merged, err := mergeBackupSettingsConfig(document, backupRunTestSettings())
	if err != nil {
		t.Fatal(err)
	}
	var decoded map[string]json.RawMessage
	if err := json.Unmarshal(merged, &decoded); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"apps", "registry_mirror", "resource_group_ref", "backup"} {
		if _, exists := decoded[key]; !exists {
			t.Fatalf("merged config lost %q: %s", key, merged)
		}
	}
	if string(decoded["registry_mirror"]) != `"https://mirror.example.test"` {
		t.Fatalf("registry mirror changed: %s", merged)
	}
	if !strings.Contains(string(decoded["backup"]), `"s3_repositories"`) || strings.Contains(string(decoded["backup"]), `"node"`) {
		t.Fatalf("backup config unexpected shape: %s", decoded["backup"])
	}
}

type snapshotLogReaderStub struct {
	seenServices []string
	snapshot     LogSnapshot
	err          error
}

func (stub *snapshotLogReaderStub) ReadLogs(ctx context.Context, app App, service string) (string, error) {
	snapshot, err := stub.ReadLogsSnapshot(ctx, app, service)
	return snapshot.Logs, err
}

func (stub *snapshotLogReaderStub) ReadLogsSnapshot(_ context.Context, _ App, service string) (LogSnapshot, error) {
	stub.seenServices = append(stub.seenServices, service)
	if stub.err != nil {
		return LogSnapshot{}, stub.err
	}
	return stub.snapshot, nil
}

func TestAppUILogsSupportsAllServicesAndTruncationFlag(t *testing.T) {
	stub := &snapshotLogReaderStub{
		snapshot: LogSnapshot{
			Logs:      "web-1  | GET / 200\ndb-1   | ready to accept connections\n",
			Truncated: true,
		},
	}
	controller := newUIControllerWithOptions(t, uiControllerOptions{
		logs: stub,
		config: `{"apps":[{"id":"stack","agent_id":"agent-1","generation":"generation-1",` +
			`"compose":"services:\n  web:\n    image: nginx:1.27\n  db:\n    image: postgres:16\n"}]}`,
	})

	// All-services merged log request via service="__all__".
	allRec := httptest.NewRecorder()
	controller.ServeHTTP(allRec, uiJSONRequest(http.MethodPost, "/api/apps/stack/logs", `{"service":"__all__"}`))
	if allRec.Code != http.StatusOK {
		t.Fatalf("all-services logs status=%d body=%s", allRec.Code, allRec.Body.String())
	}
	var allPayload appAPIResponse
	if err := json.Unmarshal(allRec.Body.Bytes(), &allPayload); err != nil {
		t.Fatal(err)
	}
	if !allPayload.LogsTruncated || !strings.Contains(allPayload.Logs, "web-1") || !strings.Contains(allPayload.Logs, "db-1") {
		t.Fatalf("all-services payload=%+v", allPayload)
	}
	if len(stub.seenServices) != 1 || stub.seenServices[0] != "" {
		t.Fatalf("expected empty service forwarded to reader for __all__, got %q", stub.seenServices)
	}

	// Single-service request also carries logs_truncated.
	oneRec := httptest.NewRecorder()
	controller.ServeHTTP(oneRec, uiJSONRequest(http.MethodPost, "/api/apps/stack/logs", `{"service":"web"}`))
	if oneRec.Code != http.StatusOK {
		t.Fatalf("single-service logs status=%d body=%s", oneRec.Code, oneRec.Body.String())
	}
	var onePayload appAPIResponse
	if err := json.Unmarshal(oneRec.Body.Bytes(), &onePayload); err != nil {
		t.Fatal(err)
	}
	if !onePayload.LogsTruncated || len(stub.seenServices) != 2 || stub.seenServices[1] != "web" {
		t.Fatalf("single-service payload=%+v seen=%q", onePayload, stub.seenServices)
	}

	// Empty or unknown service remains rejected with 400.
	for _, body := range []string{`{}`, `{"service":""}`, `{"service":"unknown"}`} {
		badRec := httptest.NewRecorder()
		controller.ServeHTTP(badRec, uiJSONRequest(http.MethodPost, "/api/apps/stack/logs", body))
		if badRec.Code != http.StatusBadRequest {
			t.Fatalf("invalid logs body %s status=%d want 400", body, badRec.Code)
		}
	}
}

func TestAppUIConvertDockerRunEndpoint(t *testing.T) {
	controller := newUIController(t)

	// Method enforcement.
	getRec := httptest.NewRecorder()
	controller.ServeHTTP(getRec, uiRequest(http.MethodGet, "/api/compose/convert-run", ""))
	if getRec.Code != http.StatusMethodNotAllowed || getRec.Header().Get("Allow") != http.MethodPost {
		t.Fatalf("GET convert-run status=%d allow=%q", getRec.Code, getRec.Header().Get("Allow"))
	}

	// Actor auth enforcement.
	unauthReq := httptest.NewRequest(http.MethodPost, "/api/compose/convert-run", strings.NewReader(`{"command":"docker run nginx:1.27"}`))
	unauthReq.Header.Set("Content-Type", "application/json")
	unauthRec := httptest.NewRecorder()
	controller.ServeHTTP(unauthRec, unauthReq)
	if unauthRec.Code != http.StatusForbidden {
		t.Fatalf("unauthenticated convert-run status=%d want 403", unauthRec.Code)
	}

	// Strict JSON enforcement (unknown field, trailing JSON, malformed JSON).
	for _, rawBody := range []string{
		`{"command":"docker run nginx:1.27","extra":true}`,
		`{"command":"docker run nginx:1.27"}{"command":"x"}`,
		`{not-json`,
	} {
		rec := httptest.NewRecorder()
		controller.ServeHTTP(rec, uiJSONRequest(http.MethodPost, "/api/compose/convert-run", rawBody))
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("bad json %s status=%d want 400 body=%s", rawBody, rec.Code, rec.Body.String())
		}
	}

	// MaxConfigBytes enforcement.
	oversized := `{"command":"docker run nginx ` + strings.Repeat("a", MaxConfigBytes) + `"}`
	overRec := httptest.NewRecorder()
	controller.ServeHTTP(overRec, uiJSONRequest(http.MethodPost, "/api/compose/convert-run", oversized))
	if overRec.Code != http.StatusBadRequest || !strings.Contains(overRec.Body.String(), "1MiB") {
		t.Fatalf("oversized convert-run status=%d body=%s", overRec.Code, overRec.Body.String())
	}

	// Invalid command returns clear Chinese error without leaking secrets.
	badCmdRec := httptest.NewRecorder()
	controller.ServeHTTP(badCmdRec, uiJSONRequest(http.MethodPost, "/api/compose/convert-run", `{"command":"docker run -e DB_PASSWORD=secret-do-not-leak"}`))
	if badCmdRec.Code != http.StatusBadRequest {
		t.Fatalf("invalid command status=%d body=%s", badCmdRec.Code, badCmdRec.Body.String())
	}
	if strings.Contains(badCmdRec.Body.String(), "secret-do-not-leak") {
		t.Fatalf("error body leaked secret: %s", badCmdRec.Body.String())
	}

	// Valid multi-line docker run converts cleanly and output passes /api/apps/preview.
	cmd := "sudo docker container run -d \\\n  --name demo-web \\\n  -p 8080:80 \\\n  -e TZ=Asia/Shanghai \\\n  -e DB_PASSWORD=my-secret-pass \\\n  --unknown-flag=hidden-token \\\n  nginx:1.27"
	okRec := httptest.NewRecorder()
	controller.ServeHTTP(okRec, uiJSONRequest(http.MethodPost, "/api/compose/convert-run", `{"command":`+jsonString(cmd)+`}`))
	if okRec.Code != http.StatusOK {
		t.Fatalf("convert-run status=%d body=%s", okRec.Code, okRec.Body.String())
	}
	var converted DockerRunConversion
	if err := json.Unmarshal(okRec.Body.Bytes(), &converted); err != nil {
		t.Fatalf("decode convert-run: %v body=%s", err, okRec.Body.String())
	}
	if converted.AppID != "demo-web" {
		t.Fatalf("app_id=%q want demo-web", converted.AppID)
	}
	if !strings.Contains(converted.Compose, "DB_PASSWORD=${DB_PASSWORD}") || strings.Contains(converted.Compose, "my-secret-pass") {
		t.Fatalf("compose=%s", converted.Compose)
	}
	if !strings.Contains(converted.Env, "DB_PASSWORD=my-secret-pass") {
		t.Fatalf("env=%s", converted.Env)
	}
	if len(converted.Warnings) == 0 || !strings.Contains(strings.Join(converted.Warnings, ","), "--unknown-flag") || strings.Contains(strings.Join(converted.Warnings, ","), "hidden-token") {
		t.Fatalf("warnings=%#v", converted.Warnings)
	}

	previewRec := httptest.NewRecorder()
	controller.ServeHTTP(previewRec, uiJSONRequest(http.MethodPost, "/api/apps/preview",
		`{"id":`+jsonString(converted.AppID)+`,"agent_id":"agent-1","compose":`+jsonString(converted.Compose)+`,"env":`+jsonString(converted.Env)+`}`))
	if previewRec.Code != http.StatusOK {
		t.Fatalf("preview of converted compose status=%d body=%s", previewRec.Code, previewRec.Body.String())
	}
}

func TestAppUIPreviewPreFlightDiagnostics(t *testing.T) {
	controller := newUIControllerWithOptions(t, uiControllerOptions{
		config: `{"apps":[` +
			`{"id":"existing-run","agent_id":"agent-1","generation":"generation-1","compose":"services:\n  web:\n    image: nginx:1.27\n    ports:\n      - \"8080:80\"\n"},` +
			`{"id":"existing-stop","agent_id":"agent-1","generation":"generation-1","compose":"services:\n  api:\n    image: alpine:3\n    ports:\n      - \"${CUSTOM_PORT:-9090}:90\"\n"},` +
			`{"id":"other-node","agent_id":"agent-2","generation":"generation-1","compose":"services:\n  web:\n    image: nginx:1.27\n    ports:\n      - \"8080:80\"\n"}` +
			`]}`,
	})
	controller.mu.Lock()
	controller.appRuntime["existing-run"] = true
	controller.appRuntime["existing-stop"] = false
	controller.appRuntime["other-node"] = true
	controller.mu.Unlock()

	candidate := strings.Join([]string{
		"services:",
		"  app:",
		"    image: nginx:1.27",
		"    privileged: true",
		"    ports:",
		`      - "8080:80"`,
		`      - "9090:90"`,
		"    environment:",
		"      - DB_PASSWORD=${DB_PASSWORD:?password required}",
		"      - TZ=${TZ:-UTC}",
		"      - OPT_KEY=${OPT_KEY}",
	}, "\n")

	// 1. Valid compose with risk preview + same-node port conflicts + variable diagnostics.
	rec := httptest.NewRecorder()
	controller.ServeHTTP(rec, uiJSONRequest(http.MethodPost, "/api/apps/preview",
		`{"id":"new-app","agent_id":"agent-1","compose":`+jsonString(candidate)+`}`))
	if rec.Code != http.StatusOK {
		t.Fatalf("preview status=%d body=%s", rec.Code, rec.Body.String())
	}
	var payload appAPIResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	if payload.Preview == nil || payload.Preview.Digest == "" || !previewHasRisk(*payload.Preview, "privileged") {
		t.Fatalf("unexpected preview=%+v", payload.Preview)
	}
	if payload.YAMLError != nil {
		t.Fatalf("unexpected yaml_error=%+v", payload.YAMLError)
	}
	if len(payload.PortConflicts) != 2 {
		t.Fatalf("port_conflicts=%+v, want 2 conflicts on agent-1 only", payload.PortConflicts)
	}
	if payload.PortConflicts[0].Port != 8080 || payload.PortConflicts[0].AppID != "existing-run" || !payload.PortConflicts[0].Running || payload.PortConflicts[0].Status != OpsStatusRunning {
		t.Fatalf("conflict[0]=%+v", payload.PortConflicts[0])
	}
	if payload.PortConflicts[1].Port != 9090 || payload.PortConflicts[1].AppID != "existing-stop" || payload.PortConflicts[1].Running || payload.PortConflicts[1].Status != OpsStatusStopped {
		t.Fatalf("conflict[1]=%+v", payload.PortConflicts[1])
	}
	if len(payload.Variables) != 3 {
		t.Fatalf("variables=%+v, want 3", payload.Variables)
	}
	varMap := map[string]ComposeVariable{}
	for _, v := range payload.Variables {
		varMap[v.Name] = v
	}
	if varMap["DB_PASSWORD"].Status != ComposeVarStatusMissingRequired || !varMap["DB_PASSWORD"].Sensitive {
		t.Fatalf("DB_PASSWORD=%+v", varMap["DB_PASSWORD"])
	}
	if varMap["TZ"].Status != ComposeVarStatusDefaulted || varMap["TZ"].Default != "UTC" {
		t.Fatalf("TZ=%+v", varMap["TZ"])
	}
	if varMap["OPT_KEY"].Status != ComposeVarStatusMissingOptional {
		t.Fatalf("OPT_KEY=%+v", varMap["OPT_KEY"])
	}

	// 2. Providing .env marks variables defined and never leaks secret values.
	envRec := httptest.NewRecorder()
	controller.ServeHTTP(envRec, uiJSONRequest(http.MethodPost, "/api/apps/preview",
		`{"id":"new-app","agent_id":"agent-1","compose":`+jsonString(candidate)+`,"env":"DB_PASSWORD=top-secret-pw\nOPT_KEY=val1\n"}`))
	if envRec.Code != http.StatusOK {
		t.Fatalf("preview with env status=%d body=%s", envRec.Code, envRec.Body.String())
	}
	if strings.Contains(envRec.Body.String(), "top-secret-pw") {
		t.Fatalf("preview leaked .env secret: %s", envRec.Body.String())
	}
	var envPayload appAPIResponse
	if err := json.Unmarshal(envRec.Body.Bytes(), &envPayload); err != nil {
		t.Fatal(err)
	}
	for _, v := range envPayload.Variables {
		if (v.Name == "DB_PASSWORD" || v.Name == "OPT_KEY") && v.Status != ComposeVarStatusDefined {
			t.Fatalf("expected %s defined, got %+v", v.Name, v)
		}
	}

	// 3. Editing existing app excludes itself from same-node port conflicts (even when agent_id is omitted).
	selfCompose := "services:\n  web:\n    image: nginx:1.27\n    ports:\n      - \"8080:80\"\n"
	selfRec := httptest.NewRecorder()
	controller.ServeHTTP(selfRec, uiJSONRequest(http.MethodPost, "/api/apps/preview",
		`{"id":"existing-run","compose":`+jsonString(selfCompose)+`}`))
	if selfRec.Code != http.StatusOK {
		t.Fatalf("self preview status=%d body=%s", selfRec.Code, selfRec.Body.String())
	}
	var selfPayload appAPIResponse
	if err := json.Unmarshal(selfRec.Body.Bytes(), &selfPayload); err != nil {
		t.Fatal(err)
	}
	if len(selfPayload.PortConflicts) != 0 {
		t.Fatalf("self app should be excluded from port_conflicts, got %+v", selfPayload.PortConflicts)
	}

	// 4. YAML syntax error returns 400 and populates yaml_error with line number.
	badYAML := "services:\n  web:\n    image: nginx:1.27\n    ports: [8080:80\n"
	badRec := httptest.NewRecorder()
	controller.ServeHTTP(badRec, uiJSONRequest(http.MethodPost, "/api/apps/preview",
		`{"id":"new-app","agent_id":"agent-1","compose":`+jsonString(badYAML)+`}`))
	if badRec.Code != http.StatusBadRequest {
		t.Fatalf("bad YAML status=%d want 400 body=%s", badRec.Code, badRec.Body.String())
	}
	var badPayload appAPIResponse
	if err := json.Unmarshal(badRec.Body.Bytes(), &badPayload); err != nil {
		t.Fatal(err)
	}
	if badPayload.Preview != nil || badPayload.Error == "" {
		t.Fatalf("bad YAML should return error without preview: %+v", badPayload)
	}
	if badPayload.YAMLError == nil || badPayload.YAMLError.Line <= 0 || badPayload.YAMLError.Message == "" {
		t.Fatalf("expected yaml_error with line number, got %+v", badPayload.YAMLError)
	}

	// 5. Structural YAML error (services is a sequence instead of mapping) and multi-doc YAML.
	structBadYAML := "services:\n  - web\n"
	structRec := httptest.NewRecorder()
	controller.ServeHTTP(structRec, uiJSONRequest(http.MethodPost, "/api/apps/preview",
		`{"id":"new-app","agent_id":"agent-1","compose":`+jsonString(structBadYAML)+`}`))
	if structRec.Code != http.StatusBadRequest {
		t.Fatalf("structural bad YAML status=%d want 400 body=%s", structRec.Code, structRec.Body.String())
	}
	var structPayload appAPIResponse
	if err := json.Unmarshal(structRec.Body.Bytes(), &structPayload); err != nil {
		t.Fatal(err)
	}
	if structPayload.YAMLError == nil || structPayload.YAMLError.Line <= 0 || structPayload.YAMLError.Message == "" {
		t.Fatalf("expected yaml_error with line for structural mismatch, got %+v", structPayload.YAMLError)
	}

	multiDocYAML := "services:\n  web:\n    image: nginx:1.27\n---\nservices:\n  db:\n    image: postgres:16\n"
	multiRec := httptest.NewRecorder()
	controller.ServeHTTP(multiRec, uiJSONRequest(http.MethodPost, "/api/apps/preview",
		`{"id":"new-app","agent_id":"agent-1","compose":`+jsonString(multiDocYAML)+`}`))
	if multiRec.Code != http.StatusBadRequest {
		t.Fatalf("multi-doc YAML status=%d want 400 body=%s", multiRec.Code, multiRec.Body.String())
	}
	var multiPayload appAPIResponse
	if err := json.Unmarshal(multiRec.Body.Bytes(), &multiPayload); err != nil {
		t.Fatal(err)
	}
	if multiPayload.YAMLError == nil || multiPayload.YAMLError.Line <= 0 {
		t.Fatalf("expected yaml_error with line for multi-doc YAML, got %+v", multiPayload.YAMLError)
	}

	// 6. Live pre-flight without app ID still surfaces port_conflicts and variables while preserving 400 status.
	noIDRec := httptest.NewRecorder()
	controller.ServeHTTP(noIDRec, uiJSONRequest(http.MethodPost, "/api/apps/preview",
		`{"agent_id":"agent-1","compose":`+jsonString(candidate)+`}`))
	if noIDRec.Code != http.StatusBadRequest {
		t.Fatalf("empty id preview status=%d want 400 body=%s", noIDRec.Code, noIDRec.Body.String())
	}
	var noIDPayload appAPIResponse
	if err := json.Unmarshal(noIDRec.Body.Bytes(), &noIDPayload); err != nil {
		t.Fatal(err)
	}
	if len(noIDPayload.PortConflicts) != 2 || len(noIDPayload.Variables) != 3 {
		t.Fatalf("empty id pre-flight should still return conflicts & variables: conflicts=%+v vars=%+v", noIDPayload.PortConflicts, noIDPayload.Variables)
	}

	// 7. Empty compose for existing app continues to return 200 with existing digest.
	emptyComposeRec := httptest.NewRecorder()
	controller.ServeHTTP(emptyComposeRec, uiJSONRequest(http.MethodPost, "/api/apps/preview", `{"id":"existing-run"}`))
	if emptyComposeRec.Code != http.StatusOK {
		t.Fatalf("empty compose existing app status=%d body=%s", emptyComposeRec.Code, emptyComposeRec.Body.String())
	}
}

func TestAppUILiveRuntimeFleetBatchAndDiskCleanupContract(t *testing.T) {
	t.Parallel()
	htmlBytes, err := appUIAssets.ReadFile("assets/ui/index.html")
	if err != nil {
		t.Fatal(err)
	}
	scriptBytes := readAppJSBundle(t)
	cssBytes := readAppCSSBundle(t)
	html := string(htmlBytes)
	js := string(scriptBytes)
	css := string(cssBytes)

	// R1: live container/health states, 部分异常 badge, probe-unavailable retry, service-row log jump.
	for _, want := range []string{
		`id="runtime-probe-banner"`,
		`id="runtime-probe-retry"`,
		`data-app-runtime`,
	} {
		if !strings.Contains(html, want) {
			t.Fatalf("index.html missing R1 runtime hook %q", want)
		}
	}
	for _, want := range []string{
		"appRuntimeUnavailable",
		"runtimeStateMeta",
		"serviceHealthMeta",
		"部分异常",
		"实时状态暂不可用（显示上次已知状态）",
		"service-runtime-badge",
		"service-health-badge",
		"service-runtime-text",
		`id: "service-logs"`,
		"openServiceLogs",
		"查看日志",
		"?refresh=1",
	} {
		if !strings.Contains(js, want) {
			t.Fatalf("app.js missing R1 runtime behavior %q", want)
		}
	}
	for _, want := range []string{
		`.app-card-status[data-status="部分异常"]`,
		`.app-card-runtime`,
		`.runtime-probe-banner`,
		`.overview-runtime-notice`,
		`.overview-service-runtime`,
		`.service-runtime-badge`,
		`.service-health-badge`,
	} {
		if !strings.Contains(css, want) {
			t.Fatalf("style.css missing R1 runtime rule %q", want)
		}
	}

	// R4: cross-node 全部节点 (__all__) fleet view, metrics, node badges & target-node selectors.
	for _, want := range []string{
		`id="fleet-summary"`,
		`id="create-agent-wrap"`,
		`id="create-agent"`,
		`id="disk-cleanup-agent-wrap"`,
		`id="disk-cleanup-agent"`,
	} {
		if !strings.Contains(html, want) {
			t.Fatalf("index.html missing R4 fleet hook %q", want)
		}
	}
	for _, want := range []string{
		`ALL_NODES_ID = "__all__"`,
		"全部节点",
		"renderFleetSummary",
		"renderFleetWorkspace",
		"ui-metric-grid fleet-metrics",
		"fleet-node-alert",
		"fleet-node-chip",
		"app-card-node",
		"populateReadyAgentSelect",
		`forceRefresh ? "api/apps?refresh=1" : "api/apps"`,
		"api/apps/runtime-status",
		"workspaceAbortController",
	} {
		if !strings.Contains(js, want) {
			t.Fatalf("app.js missing R4 fleet behavior %q", want)
		}
	}

	// R4: batch mode, batch lifecycle bar, and safe Batch Update dialog (#batch-update-dialog).
	for _, want := range []string{
		`id="batch-mode-toggle"`,
		`id="batch-update-toggle"`,
		`id="batch-bar"`,
		`id="batch-select-all"`,
		`id="batch-clear"`,
		`id="batch-start"`,
		`id="batch-restart"`,
		`id="batch-stop"`,
		`id="batch-result"`,
		`data-batch-checkbox`,
		`id="batch-update-dialog"`,
		`id="batch-update-safe-list"`,
		`id="batch-update-skipped-list"`,
		`id="batch-update-progress"`,
	} {
		if !strings.Contains(html, want) {
			t.Fatalf("index.html missing R4 batch hook %q", want)
		}
	}
	for _, want := range []string{
		"runBatchLifecycle",
		"classifyBatchUpdateApp",
		"probeBatchUpdateRisks",
		"syncBatchUpdateConfirm",
		"pollAsyncAppUpdate",
		"openBatchUpdateDialog",
		"runBatchUpdate",
		`sendPluginJSON("api/apps/preview", { id: item.app.id })`,
		"?async=1",
		"?job=",
		"requiresRiskConfirm(error.preview)",
		"(isFleetMode() || app.agent_id === selectedAgentID)",
		"filesWritable",
		"httpWritable",
		"backupWritable",
		`engineStatus.dataset.fleet = "true"`,
	} {
		if !strings.Contains(js, want) {
			t.Fatalf("app.js missing R4 batch/fleet contract %q", want)
		}
	}

	// R4: structured 4-category visual Disk Cleanup drawer (#disk-cleanup-dialog).
	for _, want := range []string{
		`id="disk-cleanup-dialog"`,
		`class="ui-dialog ui-dialog--drawer disk-cleanup-dialog"`,
		`id="disk-cleanup-metrics"`,
		`class="ui-metric-grid disk-cleanup-metrics"`,
		`id="disk-cleanup-scope"`,
		`id="disk-cleanup-result"`,
		"本次安全清理范围",
		"仅展示，不自动删除",
	} {
		if !strings.Contains(html, want) {
			t.Fatalf("index.html missing R4 disk cleanup drawer hook %q", want)
		}
	}
	for _, want := range []string{
		"renderDiskCleanupMetrics",
		"renderDiskCleanupResult",
		`label: "镜像"`,
		`label: "构建缓存"`,
		`label: "容器"`,
		`label: "本地卷"`,
	} {
		if !strings.Contains(js, want) {
			t.Fatalf("app.js missing R4 disk cleanup behavior %q", want)
		}
	}

	// R5: CSP compliance (no inline style/event attributes) and mobile touch target coverage.
	for _, forbidden := range []string{"onclick=", "onchange=", "onsubmit=", " style=\""} {
		if strings.Contains(html, forbidden) {
			t.Fatalf("index.html violates FIXTURE_ASSET_CSP with %q", forbidden)
		}
	}
	for _, want := range []string{
		".fleet-node-chip",
		".batch-bar .ui-btn",
		".disk-cleanup-footer .ui-btn",
		".batch-update-dialog .ui-btn",
	} {
		if !strings.Contains(css, want) {
			t.Fatalf("style.css missing mobile/component rule %q", want)
		}
	}
}

func TestAppUIComposeAuthoringLogsDiagnosticsAndUIKitContract(t *testing.T) {
	t.Parallel()
	htmlBytes, err := appUIAssets.ReadFile("assets/ui/index.html")
	if err != nil {
		t.Fatal(err)
	}
	scriptBytes := readAppJSBundle(t)
	cssBytes := readAppCSSBundle(t)
	html := string(htmlBytes)
	js := string(scriptBytes)
	css := string(cssBytes)

	// R2: docker run converter, categorized offline templates, local file import,
	// dual-mode .env KV editor, ${VAR} status strip, pre-flight, risk & diff dialogs, clone/export.
	for _, want := range []string{
		`id="docker-run-panel"`,
		`id="docker-run-input"`,
		`id="docker-run-convert"`,
		`id="docker-run-error"`,
		`id="docker-run-warnings"`,
		`id="create-template-categories"`,
		`data-template-category="all"`,
		`data-template-category="web"`,
		`data-template-category="media"`,
		`data-template-category="data"`,
		`data-template-category="tools"`,
		`id="create-import-compose"`,
		`id="create-import-env"`,
		`id="compose-import-compose"`,
		`id="compose-import-env"`,
		`id="create-preflight"`,
		`id="compose-preflight"`,
		`id="create-env-vars"`,
		`id="compose-env-vars"`,
		`data-env-editor="create"`,
		`data-env-editor="compose"`,
		`data-env-mode="raw"`,
		`data-env-mode="kv"`,
		`data-env-kv-list`,
		`data-env-add`,
		`id="compose-clone-app"`,
		`id="compose-export-yaml"`,
		`id="compose-export-env"`,
		`id="risk-confirm-dialog"`,
		`id="risk-confirm-groups"`,
		`id="compose-diff-dialog"`,
		`id="compose-diff-content"`,
	} {
		if !strings.Contains(html, want) {
			t.Fatalf("index.html missing R2 authoring hook %q", want)
		}
	}
	for _, want := range []string{
		"api/compose/convert-run",
		"convertDockerRunCommand",
		"renderDockerRunWarnings",
		"TEMPLATE_CATEGORY_ORDER",
		"renderCreateTemplates",
		"bindLocalFileImport",
		`new TextDecoder("utf-8", { fatal: true })`,
		"isSensitiveEnvName",
		"parseDotEnvEntries",
		"serializeDotEnvEntries",
		"redactDotEnvLine",
		"analyzeComposeVariablesLocal",
		"createEnvEditorController",
		"补齐缺失变量",
		"data-ui-password-toggle",
		"ui-input-group__btn",
		"schedulePreflight",
		"renderPreflight",
		"renderRiskConfirmGroups",
		"confirmComposeDiff",
		"computeLineDiff",
		"openCloneApp",
		"exportAppCompose",
		"exportAppEnv",
		"cloneSourceID",
		"await probeEngines(onlineIDs)",
		"await probeEngine(targetAgentID)",
		"克隆应用必须输入与原应用不同的新应用 ID",
	} {
		if !strings.Contains(js, want) {
			t.Fatalf("app.js missing R2 authoring behavior %q", want)
		}
	}

	// R3: all-services merged logs, search/regex/jump, level segmented filter,
	// wrap/fullscreen (Escape exits fullscreen only), truncation banner, filtered/full copy & download.
	for _, want := range []string{
		`id="logs-panel"`,
		`id="logs-copy-full"`,
		`id="logs-download-full"`,
		`id="logs-wrap"`,
		`id="logs-fullscreen"`,
		`class="ui-input-group logs-search-group"`,
		`id="logs-search"`,
		`id="logs-regex"`,
		`id="logs-match-count"`,
		`id="logs-match-prev"`,
		`id="logs-match-next"`,
		`id="logs-matches-only"`,
		`id="logs-regex-error"`,
		`id="logs-level-filter"`,
		`class="ui-segmented logs-level-filter"`,
		`data-logs-level="all"`,
		`data-logs-level="error"`,
		`data-logs-level="warn"`,
		`id="logs-truncated-banner"`,
		`id="logs-filter-banner"`,
		`id="logs-filter-clear"`,
	} {
		if !strings.Contains(html, want) {
			t.Fatalf("index.html missing R3 logs diagnostics hook %q", want)
		}
	}
	for _, want := range []string{
		`ALL_SERVICES_LOG_TARGET = "__all__"`,
		"全部服务",
		"log-service-badge",
		"compileLogsMatcher",
		"!compileLogsMatcher().invalid",
		"jumpLogsMatch",
		"setLogsFullscreen",
		"syncLogsWrap",
		"logsFullPlainText",
		"logsFilterActive",
		"payload.logs_truncated",
		"if (logsFullscreen)",
	} {
		if !strings.Contains(js, want) {
			t.Fatalf("app.js missing R3 logs diagnostics behavior %q", want)
		}
	}

	// R5: all auto_update checkboxes use .ui-switch and stay CSP-clean.
	autoUpdateSwitches := strings.Count(html, `<input class="ui-switch__input" name="auto_update" type="checkbox" role="switch">`)
	if autoUpdateSwitches != 2 {
		t.Fatalf("expected 2 auto_update .ui-switch controls, got %d", autoUpdateSwitches)
	}
	if strings.Contains(html, `<label class="inline-check"><input name="auto_update"`) {
		t.Fatal("legacy inline-check auto_update checkbox remains in index.html")
	}
	for _, want := range []string{
		".docker-run-panel",
		".env-kv-row",
		".env-vars-strip",
		".preflight-alert",
		".risk-dialog",
		".compose-diff-dialog",
		".logs-diagnostics-bar",
		".logs-panel.is-fullscreen",
		".log-service-badge",
		".log-hit",
		".env-mode-switch .ui-segmented__btn,\n  .create-template-categories .ui-segmented__btn,\n  .logs-level-filter .ui-segmented__btn",
		".env-kv-row .ui-input,\n  .logs-search-group > .ui-input",
		"height: var(--app-touch);",
	} {
		if !strings.Contains(css, want) {
			t.Fatalf("style.css missing R2/R3/R5 rule %q", want)
		}
	}
	if strings.Contains(css, "calc(var(--app-touch) - 0.5rem)") {
		t.Fatal("style.css shrinks mobile touch targets below --app-touch")
	}
}

func TestPendingImageObservationQueueSettlesAllAppsWithoutHanging(t *testing.T) {
	observer := &uiTestObserver{
		tagsByImage: map[string][]string{
			"nginx:1.27.0":                  {"1.27.0", "1.27.1"},
			"postgres:16.1":                 {"16.1", "16.2"},
			"redis:7.2.0":                   {"7.2.0"},
			"docker.gitea.com/gitea:1.23.0": {"1.23.0", "1.23.1"},
			"ghcr.io/example/worker:2.0.0":  {"2.0.0"},
		},
		listErrByImage: map[string]error{
			"broken.example/app:1.0.0": errors.New("registry unavailable"),
		},
	}
	config := `{"apps":[` +
		`{"id":"app-1","agent_id":"agent-1","generation":"generation-1","compose":"services:\n  web:\n    image: nginx:1.27.0\n"},` +
		`{"id":"app-2","agent_id":"agent-1","generation":"generation-1","compose":"services:\n  db:\n    image: postgres:16.1\n"},` +
		`{"id":"app-3","agent_id":"agent-1","generation":"generation-1","compose":"services:\n  cache:\n    image: redis:7.2.0\n"},` +
		`{"id":"app-4","agent_id":"agent-1","generation":"generation-1","compose":"services:\n  git:\n    image: docker.gitea.com/gitea:1.23.0\n"},` +
		`{"id":"app-5","agent_id":"agent-1","generation":"generation-1","compose":"services:\n  worker:\n    image: ghcr.io/example/worker:2.0.0\n"},` +
		`{"id":"app-6","agent_id":"agent-1","generation":"generation-1","compose":"services:\n  broken:\n    image: broken.example/app:1.0.0\n"}` +
		`]}`
	controller := newUIControllerWithOptions(t, uiControllerOptions{
		observer: observer,
		config:   config,
	})

	// Initial GET /api/apps schedules all 6 apps across the bounded 2-slot worker pool + pending queue.
	rec := httptest.NewRecorder()
	controller.ServeHTTP(rec, uiRequest(http.MethodGet, "/api/apps?agent_id=agent-1", ""))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/apps status=%d body=%s", rec.Code, rec.Body.String())
	}

	// Wait until every single app finishes draining from the pending queue.
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		controller.mu.Lock()
		active := false
		for _, id := range []string{"app-1", "app-2", "app-3", "app-4", "app-5", "app-6"} {
			if controller.imageRefresh[id] || controller.imagePending[id] {
				active = true
				break
			}
			if _, ok := controller.imageCache[id]; !ok {
				active = true
				break
			}
		}
		controller.mu.Unlock()
		if !active {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}

	// Second GET /api/apps must show every single app settled (zero stuck on "pending").
	settledRec := httptest.NewRecorder()
	controller.ServeHTTP(settledRec, uiRequest(http.MethodGet, "/api/apps?agent_id=agent-1", ""))
	if settledRec.Code != http.StatusOK {
		t.Fatalf("settled GET /api/apps status=%d", settledRec.Code)
	}
	var resp appAPIResponse
	if err := json.Unmarshal(settledRec.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if len(resp.Apps) != 6 {
		t.Fatalf("expected 6 apps, got %d", len(resp.Apps))
	}
	byID := make(map[string]appView, len(resp.Apps))
	for _, app := range resp.Apps {
		byID[app.ID] = app
		if app.ImageChecking {
			t.Fatalf("app %s still marked image_checking after queue drained", app.ID)
		}
		for _, svc := range app.ServiceImages {
			if svc.Listing == serviceListingPending {
				t.Fatalf("app %s service %s stuck on pending: %+v", app.ID, svc.Name, svc)
			}
		}
	}
	if !byID["app-1"].ServiceImages[0].Update || !byID["app-4"].ServiceImages[0].Update {
		t.Fatalf("expected app-1 and app-4 updates settled: app1=%+v app4=%+v", byID["app-1"].ServiceImages, byID["app-4"].ServiceImages)
	}
	if byID["app-6"].ServiceImages[0].Listing != serviceListingFailed {
		t.Fatalf("expected app-6 failed listing to settle to failed state, got %+v", byID["app-6"].ServiceImages)
	}
}

func TestDrainNextPendingImageObservationSkipsAlreadyCachedApps(t *testing.T) {
	observer := &uiTestObserver{
		tagsByImage: map[string][]string{
			"nginx:1.27.0": {"1.27.0", "1.27.1"},
			"redis:7.2.0":  {"7.2.0", "7.2.1"},
		},
	}
	config := `{"apps":[` +
		`{"id":"app-cached","agent_id":"agent-1","generation":"generation-1","compose":"services:\n  web:\n    image: nginx:1.27.0\n"},` +
		`{"id":"app-queued","agent_id":"agent-1","generation":"generation-1","compose":"services:\n  cache:\n    image: redis:7.2.0\n"}` +
		`]}`
	controller := newUIControllerWithOptions(t, uiControllerOptions{
		observer: observer,
		config:   config,
	})
	controller.mu.Lock()
	controller.imageCache["app-cached"] = cachedImageObservation{
		Image:       "nginx:1.27.0",
		TagsByImage: map[string][]string{"nginx:1.27.0": {"1.27.0", "1.27.1"}},
		ObservedAt:  time.Now(),
	}
	controller.enqueuePendingImageObservationLocked("app-cached")
	controller.enqueuePendingImageObservationLocked("app-queued")
	controller.mu.Unlock()

	controller.drainNextPendingImageObservation()

	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if tags, _, ok := controller.cachedImageTags("app-queued", "redis:7.2.0"); ok && len(tags) == 2 {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatal("drainNextPendingImageObservation exited after skipping already-cached app without launching app-queued")
}

type uiStubContainerInspector struct {
	serviceRes ContainerInspectResult
	byIDRes    ContainerInspectResult
}

func (s *uiStubContainerInspector) InspectServiceContainers(context.Context, App, string) (ContainerInspectResult, error) {
	return s.serviceRes, nil
}

func (s *uiStubContainerInspector) InspectContainersByID(context.Context, string, []string) (ContainerInspectResult, error) {
	return s.byIDRes, nil
}

type uiStubNodeResourcesHandle struct {
	snap    NodeResourcesSnapshot
	rmRes   NodeImageRemoveResult
	removed []string
}

func (s *uiStubNodeResourcesHandle) ObserveNodeResources(context.Context, string) (NodeResourcesSnapshot, error) {
	return s.snap, nil
}

func (s *uiStubNodeResourcesHandle) RemoveUnusedImage(_ context.Context, _ string, imageRef string) (NodeImageRemoveResult, error) {
	s.removed = append(s.removed, imageRef)
	return s.rmRes, nil
}

type uiStubUnmanagedHandle struct {
	disc    UnmanagedDiscoveryResult
	stopRes ContainerStopResult
	stopped [][]string
}

func (s *uiStubUnmanagedHandle) DiscoverUnmanagedContainers(context.Context, string, []string) (UnmanagedDiscoveryResult, error) {
	return s.disc, nil
}

func (s *uiStubUnmanagedHandle) StopContainers(_ context.Context, _ string, ids []string) (ContainerStopResult, error) {
	s.stopped = append(s.stopped, append([]string(nil), ids...))
	return s.stopRes, nil
}

func TestAppUIV050ControlPlaneEndpointsEndToEnd(t *testing.T) {
	t.Parallel()
	catalog := NewReportedEngineCatalog()
	catalog.Replace(AgentEngineReport{AgentID: "agent-1", Online: true, Installed: true, Version: "test"})

	var gotLogOpts LogReadOptions
	var serviceActionCalls []string
	var batchStarted []string
	var batchMu sync.Mutex

	inspector := &uiStubContainerInspector{
		serviceRes: ContainerInspectResult{
			Supported: true,
			Containers: []ScrubbedContainerInspect{
				{ID: "abcdef1234567890", Name: "media-web-1", Image: "nginx:1.27.0", State: "running", EnvKeys: []string{"TZ", "APP_MODE"}},
			},
		},
		byIDRes: ContainerInspectResult{
			Supported: true,
			Containers: []ScrubbedContainerInspect{
				{
					ID:      "abcdef1234567890",
					Name:    "legacy-web",
					Image:   "nginx:1.27.0",
					State:   "running",
					EnvKeys: []string{"TZ", "DB_HOST"},
					Ports:   []ScrubbedContainerPort{{HostPort: "8090", ContainerPort: "80", Protocol: "tcp"}},
				},
			},
		},
	}
	nodeRes := &uiStubNodeResourcesHandle{
		snap: NodeResourcesSnapshot{
			AgentID:          "agent-1",
			Supported:        true,
			DetailsSupported: true,
			Images:           []NodeImageItem{{ID: "sha256:1111", Repository: "nginx", Tag: "1.27.0", InUse: false}},
			Volumes:          []NodeVolumeItem{{Name: "appdata", Driver: "local", InUse: true}},
			Networks:         []NodeNetworkItem{{ID: "net1", Name: "bridge", Driver: "bridge"}},
		},
		rmRes: NodeImageRemoveResult{Accepted: true, Supported: true, Image: "nginx:1.27.0"},
	}
	unmanaged := &uiStubUnmanagedHandle{
		disc: UnmanagedDiscoveryResult{
			AgentID:   "agent-1",
			Supported: true,
			Groups: []UnmanagedGroup{
				{Key: "container:abcdef1234567890", Kind: UnmanagedGroupKindStandalone, Name: "legacy-web", SuggestedAppID: "legacy-web", TotalCount: 1, RunningCount: 1},
			},
		},
		stopRes: ContainerStopResult{Accepted: true, Supported: true, Stopped: []string{"abcdef1234567890"}},
	}

	controller := newSchedulerTestController(t, ControllerConfig{
		UIEngineSource: catalog,
		UIApply:        AppApplyExecutorFunc(func(context.Context, App) error { return nil }),
		UIStart: StartExecutorFunc(func(_ context.Context, app App) error {
			batchMu.Lock()
			batchStarted = append(batchStarted, app.ID)
			batchMu.Unlock()
			return nil
		}),
		UIStop:    StopExecutorFunc(func(context.Context, App) error { return nil }),
		UIRestart: RestartExecutorFunc(func(context.Context, App) error { return nil }),
		UIRemove:  AppRemoveExecutorFunc(func(context.Context, App) error { return nil }),
		UIServiceAction: ServiceActionExecutorFunc(func(_ context.Context, _ App, service, action string) (ServiceActionResult, error) {
			serviceActionCalls = append(serviceActionCalls, service+":"+action)
			return ServiceActionResult{Accepted: true, Supported: true, Action: action, Service: service}, nil
		}),
		UILogOptions: AppLogOptionsReaderFunc(func(_ context.Context, _ App, opts LogReadOptions) (LogReadResult, error) {
			gotLogOpts = opts
			return LogReadResult{Logs: "2026-12-17 line1\n", OptionsSupported: true, Tail: opts.Tail, Since: opts.Since, Timestamps: opts.Timestamps, Color: opts.Color}, nil
		}),
		UINodeStats: NodeStatsObserverFunc(func(_ context.Context, agentID string, _ []App) (NodeStatsSnapshot, error) {
			return NodeStatsSnapshot{
				AgentID:   agentID,
				Supported: true,
				Available: true,
				Apps: map[string]AppStatsSnapshot{
					"media": {AppID: "media", Services: []ContainerResourceStat{{Service: "web", CPUPercent: 12.5, MemUsageBytes: 64 << 20}}},
				},
			}, nil
		}),
		UIContainerInspect: inspector,
		UINodeResources:    nodeRes,
		UIUnmanaged:        unmanaged,
		UIImageObserver: &fakeSchedulerImageObserver{
			tagsByImage: map[string][]string{"nginx:1.27.0": {"1.27.0", "1.27.1"}},
		},
	})
	uiDeployCompose(t, controller, "media", "agent-1", "services:\n  web:\n    image: nginx:1.27.0\n")
	uiDeployCompose(t, controller, "blog", "agent-1", "services:\n  web:\n    image: nginx:1.27.0\n")

	// 1. Single-service action.
	rec := httptest.NewRecorder()
	controller.ServeHTTP(rec, uiJSONRequest(http.MethodPost, "/api/apps/media/service-action", `{"service":"web","action":"restart"}`))
	if rec.Code != http.StatusOK || len(serviceActionCalls) != 1 || serviceActionCalls[0] != "web:restart" {
		t.Fatalf("service-action status=%d calls=%v body=%s", rec.Code, serviceActionCalls, rec.Body.String())
	}

	// 2. Container inspect (scrubbed).
	rec = httptest.NewRecorder()
	controller.ServeHTTP(rec, uiRequest(http.MethodGet, "/api/apps/media/inspect?service=web", ""))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"env_keys":["APP_MODE","TZ"]`) {
		t.Fatalf("inspect status=%d body=%s", rec.Code, rec.Body.String())
	}

	// 3. Stats (single node & fleet).
	rec = httptest.NewRecorder()
	controller.ServeHTTP(rec, uiRequest(http.MethodGet, "/api/apps/stats?agent_id=agent-1", ""))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"cpu_percent":12.5`) {
		t.Fatalf("stats status=%d body=%s", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	controller.ServeHTTP(rec, uiRequest(http.MethodGet, "/api/apps/stats", ""))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"agent-1"`) {
		t.Fatalf("fleet stats status=%d body=%s", rec.Code, rec.Body.String())
	}

	// 4. Upgraded logs with tail, since, timestamps, color + invalid tail rejected.
	rec = httptest.NewRecorder()
	controller.ServeHTTP(rec, uiJSONRequest(http.MethodPost, "/api/apps/media/logs", `{"service":"web","tail":500,"since":"15m","timestamps":true,"color":true}`))
	if rec.Code != http.StatusOK || gotLogOpts.Tail != 500 || gotLogOpts.Since != "15m" || !gotLogOpts.Timestamps || !gotLogOpts.Color {
		t.Fatalf("logs status=%d opts=%#v body=%s", rec.Code, gotLogOpts, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	controller.ServeHTTP(rec, uiJSONRequest(http.MethodPost, "/api/apps/media/logs", `{"service":"web","tail":99999}`))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("invalid tail status=%d want 400", rec.Code)
	}

	// 5. Async batch action (202 + items completion).
	rec = httptest.NewRecorder()
	controller.ServeHTTP(rec, uiJSONRequest(http.MethodPost, "/api/apps/batch", `{"action":"start","app_ids":["media","blog"]}`))
	if rec.Code != http.StatusAccepted {
		t.Fatalf("batch status=%d body=%s", rec.Code, rec.Body.String())
	}
	var batchResp appAPIResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &batchResp); err != nil || batchResp.Task == nil {
		t.Fatalf("batch task invalid: %s", rec.Body.String())
	}
	batchDone, waitErr := controller.asyncJobs.WaitForTask(context.Background(), batchResp.Task.ID)
	if waitErr != nil || batchDone.Record.Status != ActivityStatusSucceeded || len(batchDone.Record.Items) != 2 {
		t.Fatalf("batch task done = (%#v, %v)", batchDone, waitErr)
	}

	// 6. App metadata GET/PUT + embedded on /api/apps.
	rec = httptest.NewRecorder()
	controller.ServeHTTP(rec, uiJSONRequest(http.MethodPut, "/api/apps/media/meta", `{"display_name":"Media Stack","group":"prod","tags":["core","web"],"note":"primary","pinned":true}`))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"display_name":"Media Stack"`) {
		t.Fatalf("put meta status=%d body=%s", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	controller.ServeHTTP(rec, uiRequest(http.MethodGet, "/api/apps?agent_id=agent-1", ""))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"Media Stack"`) {
		t.Fatalf("list apps missing meta: status=%d body=%s", rec.Code, rec.Body.String())
	}

	// 7. Node resources + safe image removal (and in-use 409).
	rec = httptest.NewRecorder()
	controller.ServeHTTP(rec, uiRequest(http.MethodGet, "/api/nodes/resources?agent_id=agent-1", ""))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"appdata"`) {
		t.Fatalf("node resources status=%d body=%s", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	controller.ServeHTTP(rec, uiJSONRequest(http.MethodPost, "/api/nodes/images/remove", `{"agent_id":"agent-1","image":"nginx:1.27.0"}`))
	if rec.Code != http.StatusOK || len(nodeRes.removed) != 1 {
		t.Fatalf("image remove status=%d body=%s", rec.Code, rec.Body.String())
	}
	nodeRes.rmRes = NodeImageRemoveResult{Accepted: false, Supported: true, Image: "nginx:1.27.0", InUse: true}
	rec = httptest.NewRecorder()
	controller.ServeHTTP(rec, uiJSONRequest(http.MethodPost, "/api/nodes/images/remove", `{"agent_id":"agent-1","image":"nginx:1.27.0"}`))
	if rec.Code != http.StatusConflict {
		t.Fatalf("in-use image remove status=%d want 409", rec.Code)
	}

	// 8. Unmanaged discover, draft, and confirmed stop.
	rec = httptest.NewRecorder()
	controller.ServeHTTP(rec, uiRequest(http.MethodGet, "/api/nodes/unmanaged?agent_id=agent-1", ""))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"legacy-web"`) {
		t.Fatalf("unmanaged discover status=%d body=%s", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	controller.ServeHTTP(rec, uiJSONRequest(http.MethodPost, "/api/nodes/unmanaged/draft", `{"agent_id":"agent-1","container_ids":["abcdef1234567890"],"project_name":"legacy-web"}`))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"suggested_app_id":"legacy-web"`) {
		t.Fatalf("unmanaged draft status=%d body=%s", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	controller.ServeHTTP(rec, uiJSONRequest(http.MethodPost, "/api/nodes/unmanaged/stop", `{"agent_id":"agent-1","container_ids":["abcdef1234567890"],"confirm":false}`))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("unconfirmed unmanaged stop status=%d want 400", rec.Code)
	}
	rec = httptest.NewRecorder()
	controller.ServeHTTP(rec, uiJSONRequest(http.MethodPost, "/api/nodes/unmanaged/stop", `{"agent_id":"agent-1","container_ids":["abcdef1234567890"],"confirm":true}`))
	if rec.Code != http.StatusOK || len(unmanaged.stopped) != 1 {
		t.Fatalf("confirmed unmanaged stop status=%d body=%s", rec.Code, rec.Body.String())
	}

	// 9. Custom templates CRUD (env values stripped to env_keys).
	rec = httptest.NewRecorder()
	controller.ServeHTTP(rec, uiJSONRequest(http.MethodPost, "/api/templates", `{"id":"my-tpl","name":"My Template","compose":"services:\n  app:\n    image: nginx:1.27\n","env":"APP_PORT=8080\nSAMPLE_KEY=placeholder-val\n"}`))
	if rec.Code != http.StatusOK || strings.Contains(rec.Body.String(), "placeholder-val") || !strings.Contains(rec.Body.String(), `"SAMPLE_KEY"`) {
		t.Fatalf("create template status=%d body=%s", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	controller.ServeHTTP(rec, uiRequest(http.MethodGet, "/api/templates", ""))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"my-tpl"`) {
		t.Fatalf("list templates status=%d body=%s", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	controller.ServeHTTP(rec, uiRequest(http.MethodDelete, "/api/templates/my-tpl", ""))
	if rec.Code != http.StatusOK {
		t.Fatalf("delete template status=%d body=%s", rec.Code, rec.Body.String())
	}

	// 10. Schedules & Check-Updates.
	rec = httptest.NewRecorder()
	controller.ServeHTTP(rec, uiJSONRequest(http.MethodPut, "/api/schedules/backup/default", `{"enabled":true,"cron":"0 3 * * *","keep_last":5,"stop_for_consistency":true}`))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"keep_last":5`) {
		t.Fatalf("put backup default schedule status=%d body=%s", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	controller.ServeHTTP(rec, uiJSONRequest(http.MethodPut, "/api/schedules/auto-update", `{"enabled":true,"interval_hours":6,"window_start":"02:00","window_end":"04:00","delay_hours":12}`))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"delay_hours":12`) {
		t.Fatalf("put auto-update schedule status=%d body=%s", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	controller.ServeHTTP(rec, uiRequest(http.MethodGet, "/api/schedules", ""))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"0 3 * * *"`) {
		t.Fatalf("get schedules status=%d body=%s", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	controller.ServeHTTP(rec, uiJSONRequest(http.MethodPost, "/api/automation/check-updates", `{"app_id":"media","apply":false}`))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"checked_apps":1`) {
		t.Fatalf("check-updates status=%d body=%s", rec.Code, rec.Body.String())
	}

	// 11. Activities listing.
	rec = httptest.NewRecorder()
	controller.ServeHTTP(rec, uiRequest(http.MethodGet, "/api/activities", ""))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"apps.batch"`) || !strings.Contains(rec.Body.String(), `"service.action"`) {
		t.Fatalf("activities status=%d body=%s", rec.Code, rec.Body.String())
	}
}

type stubAsyncDeploySupervisor struct {
	mu          sync.Mutex
	startPhase  string
	statusPhase string
	statusErr   string
}

func (s *stubAsyncDeploySupervisor) StartDeploy(_ context.Context, app App) (DeployProgress, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	phase := s.startPhase
	if phase == "" {
		phase = deployPhasePulling
	}
	return DeployProgress{AppID: app.ID, Phase: phase, Message: deployPhaseMessage(phase)}, nil
}

func (s *stubAsyncDeploySupervisor) DeployStatus(_ context.Context, app App) (DeployProgress, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	phase := s.statusPhase
	if phase == "" {
		phase = deployPhasePulling
	}
	return DeployProgress{AppID: app.ID, Phase: phase, Message: deployPhaseMessage(phase), Error: s.statusErr}, nil
}

func (s *stubAsyncDeploySupervisor) CancelDeploy(context.Context, App) error {
	return nil
}

type failingAppStateStore struct {
	mu           sync.Mutex
	apps         []App
	runtime      map[string]bool
	failStoreApp error
}

func (s *failingAppStateStore) LoadApps(context.Context) ([]App, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.apps == nil {
		return nil, false, nil
	}
	return cloneApps(s.apps), true, nil
}

func (s *failingAppStateStore) StoreApps(_ context.Context, apps []App) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.failStoreApp != nil {
		return s.failStoreApp
	}
	s.apps = cloneApps(apps)
	return nil
}

func (s *failingAppStateStore) LoadRuntime(context.Context) (map[string]bool, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.runtime == nil {
		return nil, false, nil
	}
	return cloneAppRuntime(s.runtime), true, nil
}

func (s *failingAppStateStore) StoreRuntime(_ context.Context, runtime map[string]bool) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.runtime = cloneAppRuntime(runtime)
	return nil
}

func TestAsyncDeployConcurrencyGateAndTerminalCleanup(t *testing.T) {
	t.Parallel()
	catalog := NewReportedEngineCatalog()
	catalog.Replace(AgentEngineReport{AgentID: "agent-1", Online: true, Installed: true, Version: "27.1.1"})
	deployStub := &stubAsyncDeploySupervisor{startPhase: deployPhasePulling, statusPhase: deployPhasePulling}
	appState := &failingAppStateStore{}

	controller := newSchedulerTestController(t, ControllerConfig{
		UIEngineSource: catalog,
		UIApply:        AppApplyExecutorFunc(func(context.Context, App) error { return nil }),
		UIStart:        StartExecutorFunc(func(context.Context, App) error { return nil }),
		UIStop:         StopExecutorFunc(func(context.Context, App) error { return nil }),
		UIRestart:      RestartExecutorFunc(func(context.Context, App) error { return nil }),
		UIRemove:       AppRemoveExecutorFunc(func(context.Context, App) error { return nil }),
		UIDeploy:       deployStub,
		UIAppState:     appState,
		UIServiceAction: ServiceActionExecutorFunc(func(_ context.Context, _ App, svc, act string) (ServiceActionResult, error) {
			return ServiceActionResult{Accepted: true, Supported: true, Service: svc, Action: act}, nil
		}),
	})
	// Seed existing app "media".
	uiDeployCompose(t, controller, "media", "agent-1", "services:\n  web:\n    image: nginx:1.27.0\n")

	// Start async re-deploy of "media" -> stays in pulling phase.
	startRec := httptest.NewRecorder()
	controller.ServeHTTP(startRec, uiJSONRequest(http.MethodPost, "/api/deploy-jobs", `{"id":"media","agent_id":"agent-1","compose":"services:\n  web:\n    image: nginx:1.27.1\n"}`))
	if startRec.Code != http.StatusOK {
		t.Fatalf("deploy start status=%d body=%s", startRec.Code, startRec.Body.String())
	}
	var startPayload appAPIResponse
	if err := json.Unmarshal(startRec.Body.Bytes(), &startPayload); err != nil || startPayload.Task == nil {
		t.Fatalf("missing deploy task: %s", startRec.Body.String())
	}
	taskID := startPayload.Task.ID

	// While async deploy is pending, all mutating endpoints and duplicate deploys MUST return 409 Conflict.
	for _, tc := range []struct {
		path string
		body string
	}{
		{"/api/apps/media/service-action", `{"service":"web","action":"restart"}`},
		{"/api/apps/media/start", `{}`},
		{"/api/apps/media/stop", `{}`},
		{"/api/apps/media/restart", `{}`},
		{"/api/apps/media/delete", `{"confirm":"media"}`},
		{"/api/apps/media/update", `{"services":[{"name":"web","tag":"1.27.2"}]}`},
		{"/api/apps/media/rollback", `{}`},
		{"/api/apps", `{"id":"media","agent_id":"agent-1","compose":"services:\n  web:\n    image: nginx:1.27.2\n"}`},
		{"/api/deploy-jobs", `{"id":"media","agent_id":"agent-1","compose":"services:\n  web:\n    image: nginx:1.27.2\n"}`},
	} {
		rec := httptest.NewRecorder()
		controller.ServeHTTP(rec, uiJSONRequest(http.MethodPost, tc.path, tc.body))
		if rec.Code != http.StatusConflict {
			t.Fatalf("%s during pending deploy got status=%d want=409 body=%s", tc.path, rec.Code, rec.Body.String())
		}
	}

	// Read-only GET must still succeed while deploy is pending.
	getRec := httptest.NewRecorder()
	controller.ServeHTTP(getRec, uiRequest(http.MethodGet, "/api/apps/media", ""))
	if getRec.Code != http.StatusOK {
		t.Fatalf("GET /api/apps/media during pending deploy got %d", getRec.Code)
	}

	// Poll status returning deployPhaseFailed -> must clean up pendingDeploys/pendingDeployTasks & finish external task!
	deployStub.mu.Lock()
	deployStub.statusPhase = deployPhaseFailed
	deployStub.statusErr = "pull rate limit exceeded"
	deployStub.mu.Unlock()

	pollRec := httptest.NewRecorder()
	controller.ServeHTTP(pollRec, uiJSONRequest(http.MethodPost, "/api/deploy-jobs", `{"action":"status","id":"media","agent_id":"agent-1"}`))
	if pollRec.Code != http.StatusOK {
		t.Fatalf("deploy status failed poll got %d body=%s", pollRec.Code, pollRec.Body.String())
	}
	if controller.isAppBusy("media") {
		t.Fatal("media remained busy after failed async deploy")
	}
	res, found, err := controller.asyncJobs.GetTask(context.Background(), taskID)
	if err != nil || !found || res.Record.Status != ActivityStatusFailed || !strings.Contains(res.Record.Error, "pull rate limit exceeded") {
		t.Fatalf("failed deploy task = (%+v, %v, %v)", res.Record, found, err)
	}

	// Subsequent mutation must now succeed.
	restartRec := httptest.NewRecorder()
	controller.ServeHTTP(restartRec, uiJSONRequest(http.MethodPost, "/api/apps/media/restart", `{}`))
	if restartRec.Code != http.StatusOK {
		t.Fatalf("restart after failed deploy got %d body=%s", restartRec.Code, restartRec.Body.String())
	}

	// Poll status returning deployPhaseCancelled -> cleans up and marks task canceled.
	deployStub.mu.Lock()
	deployStub.startPhase = deployPhasePulling
	deployStub.statusPhase = deployPhaseCancelled
	deployStub.statusErr = ""
	deployStub.mu.Unlock()

	startRec2 := httptest.NewRecorder()
	controller.ServeHTTP(startRec2, uiJSONRequest(http.MethodPost, "/api/deploy-jobs", `{"id":"media","agent_id":"agent-1","compose":"services:\n  web:\n    image: nginx:1.27.2\n"}`))
	var startPayload2 appAPIResponse
	_ = json.Unmarshal(startRec2.Body.Bytes(), &startPayload2)
	pollCancel := httptest.NewRecorder()
	controller.ServeHTTP(pollCancel, uiJSONRequest(http.MethodPost, "/api/deploy-jobs", `{"action":"status","id":"media","agent_id":"agent-1"}`))
	if controller.isAppBusy("media") {
		t.Fatal("media remained busy after canceled async deploy status")
	}
	res2, found2, _ := controller.asyncJobs.GetTask(context.Background(), startPayload2.Task.ID)
	if !found2 || res2.Record.Status != ActivityStatusCanceled {
		t.Fatalf("canceled deploy task = (%+v, %v)", res2.Record, found2)
	}

	// Persist failure in completePendingDeploy -> must clean up pendingDeploys/pendingDeployTasks and finish failed.
	deployStub.mu.Lock()
	deployStub.startPhase = deployPhasePulling
	deployStub.statusPhase = deployPhaseSucceeded
	deployStub.mu.Unlock()
	appState.mu.Lock()
	appState.failStoreApp = errors.New("state store write failed")
	appState.mu.Unlock()

	startRec3 := httptest.NewRecorder()
	controller.ServeHTTP(startRec3, uiJSONRequest(http.MethodPost, "/api/deploy-jobs", `{"id":"media","agent_id":"agent-1","compose":"services:\n  web:\n    image: nginx:1.27.3\n"}`))
	var startPayload3 appAPIResponse
	_ = json.Unmarshal(startRec3.Body.Bytes(), &startPayload3)
	pollPersistFail := httptest.NewRecorder()
	controller.ServeHTTP(pollPersistFail, uiJSONRequest(http.MethodPost, "/api/deploy-jobs", `{"action":"status","id":"media","agent_id":"agent-1"}`))
	if controller.isAppBusy("media") {
		t.Fatal("media remained busy after completePendingDeploy persist error")
	}
	res3, found3, _ := controller.asyncJobs.GetTask(context.Background(), startPayload3.Task.ID)
	if !found3 || res3.Record.Status != ActivityStatusFailed {
		t.Fatalf("persist-failed deploy task = (%+v, %v)", res3.Record, found3)
	}

	// Controller Stop while deploy is pending -> clears pendingDeploys and cancels orphaned deploy task.
	appState.mu.Lock()
	appState.failStoreApp = nil
	appState.mu.Unlock()
	deployStub.mu.Lock()
	deployStub.startPhase = deployPhasePulling
	deployStub.mu.Unlock()
	startRec4 := httptest.NewRecorder()
	controller.ServeHTTP(startRec4, uiJSONRequest(http.MethodPost, "/api/deploy-jobs", `{"id":"media","agent_id":"agent-1","compose":"services:\n  web:\n    image: nginx:1.27.4\n"}`))
	var startPayload4 appAPIResponse
	_ = json.Unmarshal(startRec4.Body.Bytes(), &startPayload4)
	if resp := controller.Stop(context.Background(), pluginsdk.LifecycleRequest{Generation: "g1"}); resp.Error != nil {
		t.Fatal(resp.Error)
	}
	if controller.hasPendingDeploy("media") {
		t.Fatal("pending deploy was not cleared on controller stop")
	}
	res4, found4, _ := controller.asyncJobs.GetTask(context.Background(), startPayload4.Task.ID)
	if !found4 || res4.Record.Status != ActivityStatusCanceled {
		t.Fatalf("orphaned deploy task on stop = (%+v, %v)", res4.Record, found4)
	}
}

func TestSyncOperationsRecordActivitiesInLedger(t *testing.T) {
	t.Parallel()
	catalog := NewReportedEngineCatalog()
	catalog.Replace(AgentEngineReport{AgentID: "agent-1", Online: true, Installed: true, Version: "27.1.1"})
	var failStart, failCleanup atomic.Bool
	var cleanupCalls atomic.Int32

	controller := newSchedulerTestController(t, ControllerConfig{
		UIEngineSource: catalog,
		UIApply:        AppApplyExecutorFunc(func(context.Context, App) error { return nil }),
		UIStart: StartExecutorFunc(func(context.Context, App) error {
			if failStart.Load() {
				return errors.New("start failed password=secret-start")
			}
			return nil
		}),
		UIStop:            StopExecutorFunc(func(context.Context, App) error { return nil }),
		UIRestart:         RestartExecutorFunc(func(context.Context, App) error { return nil }),
		UIRemove:          AppRemoveExecutorFunc(func(context.Context, App) error { return nil }),
		UIRolloutExecutor: &uiTestRollout{},
		UIDiskCleanup: &funcDiskCleanupHandle{
			applyFn: func(_ context.Context, _ string, confirm bool) (DiskCleanupReport, error) {
				cleanupCalls.Add(1)
				if failCleanup.Load() {
					return DiskCleanupReport{}, errors.New("prune failed")
				}
				return DiskCleanupReport{Accepted: confirm, Status: "succeeded"}, nil
			},
		},
	})

	// 1. POST /api/apps (sync deploy) -> app.deploy succeeded.
	uiDeployCompose(t, controller, "media", "agent-1", "services:\n  web:\n    image: nginx:1.27.0\n")

	// 2. Whole-app start (success + failure), stop, restart.
	for _, tc := range []struct {
		path string
		want int
	}{
		{"/api/apps/media/start", http.StatusOK},
		{"/api/apps/media/stop", http.StatusOK},
		{"/api/apps/media/restart", http.StatusOK},
	} {
		rec := httptest.NewRecorder()
		controller.ServeHTTP(rec, uiJSONRequest(http.MethodPost, tc.path, `{}`))
		if rec.Code != tc.want {
			t.Fatalf("%s status=%d body=%s", tc.path, rec.Code, rec.Body.String())
		}
	}
	failStart.Store(true)
	failStartRec := httptest.NewRecorder()
	controller.ServeHTTP(failStartRec, uiJSONRequest(http.MethodPost, "/api/apps/media/start", `{}`))
	if failStartRec.Code != http.StatusInternalServerError {
		t.Fatalf("failing start status=%d body=%s", failStartRec.Code, failStartRec.Body.String())
	}
	failStart.Store(false)

	// 3. Sync update (success) & sync rollback (failure -> no active rollout, still recorded!).
	updRec := httptest.NewRecorder()
	controller.ServeHTTP(updRec, uiJSONRequest(http.MethodPost, "/api/apps/media/update", `{"services":[{"name":"web","tag":"1.27.1"}]}`))
	if updRec.Code != http.StatusOK {
		t.Fatalf("sync update status=%d body=%s", updRec.Code, updRec.Body.String())
	}
	rbRec := httptest.NewRecorder()
	controller.ServeHTTP(rbRec, uiJSONRequest(http.MethodPost, "/api/apps/media/rollback", `{}`))
	if rbRec.Code < 400 {
		t.Fatalf("expected rollback failure without prior deployment, got %d", rbRec.Code)
	}

	// 4. POST /api/disk-cleanup (success + failure).
	cleanRec := httptest.NewRecorder()
	controller.ServeHTTP(cleanRec, uiJSONRequest(http.MethodPost, "/api/disk-cleanup", `{"agent_id":"agent-1","confirm":true}`))
	if cleanRec.Code != http.StatusOK {
		t.Fatalf("disk-cleanup status=%d body=%s", cleanRec.Code, cleanRec.Body.String())
	}
	failCleanup.Store(true)
	cleanFailRec := httptest.NewRecorder()
	controller.ServeHTTP(cleanFailRec, uiJSONRequest(http.MethodPost, "/api/disk-cleanup", `{"agent_id":"agent-1","confirm":true}`))
	if cleanFailRec.Code < 400 {
		t.Fatalf("expected disk-cleanup error, got %d", cleanFailRec.Code)
	}

	// 5. Whole-app delete.
	delRec := httptest.NewRecorder()
	controller.ServeHTTP(delRec, uiJSONRequest(http.MethodPost, "/api/apps/media/delete", `{"confirm":"media"}`))
	if delRec.Code != http.StatusOK {
		t.Fatalf("delete status=%d body=%s", delRec.Code, delRec.Body.String())
	}

	// Verify all required kinds & statuses exist in /api/activities and no secret leaked.
	acts, _, err := controller.asyncJobs.ListActivities(context.Background(), ActivityFilter{})
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, a := range acts {
		seen[a.Kind+":"+a.Status] = true
		if strings.Contains(a.Error, "secret-start") || strings.Contains(a.Summary, "secret-start") {
			t.Fatalf("secret leaked in activity record: %+v", a)
		}
	}
	for _, want := range []string{
		TaskKindAppDeploy + ":" + ActivityStatusSucceeded,
		TaskKindAppStart + ":" + ActivityStatusSucceeded,
		TaskKindAppStart + ":" + ActivityStatusFailed,
		TaskKindAppStop + ":" + ActivityStatusSucceeded,
		TaskKindAppRestart + ":" + ActivityStatusSucceeded,
		TaskKindAppUpdate + ":" + ActivityStatusSucceeded,
		TaskKindAppRollback + ":" + ActivityStatusFailed,
		TaskKindDiskCleanup + ":" + ActivityStatusSucceeded,
		TaskKindDiskCleanup + ":" + ActivityStatusFailed,
		TaskKindAppDelete + ":" + ActivityStatusSucceeded,
	} {
		if !seen[want] {
			t.Fatalf("missing expected activity %q in %#v", want, seen)
		}
	}
}

type funcDiskCleanupHandle struct {
	previewFn func(context.Context, string) (DiskCleanupReport, error)
	applyFn   func(context.Context, string, bool) (DiskCleanupReport, error)
}

func (f *funcDiskCleanupHandle) PreviewDiskCleanup(ctx context.Context, agentID string) (DiskCleanupReport, error) {
	if f.previewFn != nil {
		return f.previewFn(ctx, agentID)
	}
	return DiskCleanupReport{Preview: true}, nil
}

func (f *funcDiskCleanupHandle) ApplyDiskCleanup(ctx context.Context, agentID string, confirm bool) (DiskCleanupReport, error) {
	if f.applyFn != nil {
		return f.applyFn(ctx, agentID, confirm)
	}
	return DiskCleanupReport{Accepted: confirm}, nil
}

type stubUnmanagedPreviewHandle struct {
	mu     sync.Mutex
	result UnmanagedDiscoveryResult
	err    error
}

func (s *stubUnmanagedPreviewHandle) DiscoverUnmanagedContainers(context.Context, string, []string) (UnmanagedDiscoveryResult, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.err != nil {
		return UnmanagedDiscoveryResult{}, s.err
	}
	return s.result, nil
}

func (s *stubUnmanagedPreviewHandle) StopContainers(context.Context, string, []string) (ContainerStopResult, error) {
	return ContainerStopResult{Accepted: true, Supported: true}, nil
}

func TestPreviewDetectsUnmanagedContainerPortConflictsAndFailsOpen(t *testing.T) {
	t.Parallel()
	catalog := NewReportedEngineCatalog()
	catalog.Replace(AgentEngineReport{AgentID: "agent-1", Online: true, Installed: true, Version: "27.1.1"})
	unmanaged := &stubUnmanagedPreviewHandle{
		result: UnmanagedDiscoveryResult{
			AgentID:   "agent-1",
			Supported: true,
			Groups: []UnmanagedGroup{
				{
					Key:          "container:abc123456789",
					Kind:         UnmanagedGroupKindStandalone,
					Name:         "legacy-proxy",
					TotalCount:   1,
					RunningCount: 1,
					Containers: []UnmanagedContainerSummary{
						{
							ID:    "abc123456789",
							Name:  "legacy-proxy",
							State: RuntimeStateRunning,
							Ports: []UnmanagedPublishedPort{
								{HostIP: "0.0.0.0", HostPort: 8088, ContainerPort: "80", Protocol: "tcp"},
								{HostIP: "::", HostPort: 8088, ContainerPort: "80", Protocol: "tcp"},
							},
						},
					},
				},
				{
					Key:          "container:def123456789",
					Kind:         UnmanagedGroupKindStandalone,
					Name:         "stopped-old",
					TotalCount:   1,
					RunningCount: 0,
					Containers: []UnmanagedContainerSummary{
						{
							ID:    "def123456789",
							Name:  "stopped-old",
							State: RuntimeStateExited,
							Ports: []UnmanagedPublishedPort{{HostPort: 8089, ContainerPort: "80", Protocol: "tcp"}},
						},
					},
				},
			},
		},
	}

	controller := newSchedulerTestController(t, ControllerConfig{
		UIEngineSource: catalog,
		UIApply:        AppApplyExecutorFunc(func(context.Context, App) error { return nil }),
		UIUnmanaged:    unmanaged,
	})
	uiDeployCompose(t, controller, "managed-web", "agent-1", "services:\n  web:\n    image: nginx:1.27.0\n    ports:\n      - \"8080:80\"\n")

	// Preview checks both managed apps (8080) and active unmanaged containers (8088), skipping exited (8089).
	rec := httptest.NewRecorder()
	controller.ServeHTTP(rec, uiJSONRequest(http.MethodPost, "/api/apps/preview", `{"id":"new-app","agent_id":"agent-1","compose":"services:\n  web:\n    image: nginx:1.27.0\n    ports:\n      - \"8080:80\"\n      - \"8088:8088\"\n      - \"8089:8089\"\n"}`))
	if rec.Code != http.StatusOK {
		t.Fatalf("preview status=%d body=%s", rec.Code, rec.Body.String())
	}
	var payload appAPIResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	if len(payload.PortConflicts) != 2 {
		t.Fatalf("port_conflicts = %+v, want 2 (8080 managed + 8088 unmanaged)", payload.PortConflicts)
	}
	if payload.PortConflicts[0].Port != 8080 || payload.PortConflicts[0].AppID != "managed-web" || payload.PortConflicts[0].Unmanaged {
		t.Fatalf("conflict[0] = %+v", payload.PortConflicts[0])
	}
	if payload.PortConflicts[1].Port != 8088 || payload.PortConflicts[1].AppID != "legacy-proxy" || !payload.PortConflicts[1].Unmanaged || !payload.PortConflicts[1].Running {
		t.Fatalf("conflict[1] = %+v", payload.PortConflicts[1])
	}

	// Unmanaged discovery errors must fail open without breaking preview or managed conflicts.
	controller.InvalidateUnmanagedCache("agent-1")
	unmanaged.mu.Lock()
	unmanaged.err = errors.New("agent rpc timeout")
	unmanaged.mu.Unlock()
	rec2 := httptest.NewRecorder()
	controller.ServeHTTP(rec2, uiJSONRequest(http.MethodPost, "/api/apps/preview", `{"id":"new-app","agent_id":"agent-1","compose":"services:\n  web:\n    image: nginx:1.27.0\n    ports:\n      - \"8080:80\"\n      - \"8088:8088\"\n"}`))
	if rec2.Code != http.StatusOK {
		t.Fatalf("preview fail-open status=%d body=%s", rec2.Code, rec2.Body.String())
	}
	var payload2 appAPIResponse
	if err := json.Unmarshal(rec2.Body.Bytes(), &payload2); err != nil {
		t.Fatal(err)
	}
	if len(payload2.PortConflicts) != 1 || payload2.PortConflicts[0].Port != 8080 {
		t.Fatalf("fail-open port_conflicts = %+v, want [8080]", payload2.PortConflicts)
	}
}

func TestLogsNegativeTailValidationAndAppStatusMapping(t *testing.T) {
	t.Parallel()
	if got := appStatus(ErrInvalidLogOptions); got != http.StatusBadRequest {
		t.Fatalf("appStatus(ErrInvalidLogOptions) = %d, want 400", got)
	}
	if got := appStatus(ErrInvalidServiceAction); got != http.StatusBadRequest {
		t.Fatalf("appStatus(ErrInvalidServiceAction) = %d, want 400", got)
	}

	catalog := NewReportedEngineCatalog()
	catalog.Replace(AgentEngineReport{AgentID: "agent-1", Online: true, Installed: true, Version: "27.1.1"})

	// Test both uiLogOptions == nil and uiLogOptions != nil.
	for _, withOptionsReader := range []bool{false, true} {
		cfg := ControllerConfig{
			UIEngineSource: catalog,
			UIApply:        AppApplyExecutorFunc(func(context.Context, App) error { return nil }),
			UILogs: ServiceLogReaderFunc(func(context.Context, App, string) (string, error) {
				return "ok\n", nil
			}),
		}
		if withOptionsReader {
			cfg.UILogOptions = AppLogOptionsReaderFunc(func(_ context.Context, _ App, opts LogReadOptions) (LogReadResult, error) {
				if _, err := validateLogReadOptions(opts); err != nil {
					return LogReadResult{}, err
				}
				return LogReadResult{Logs: "ok\n", OptionsSupported: true}, nil
			})
		}
		controller := newSchedulerTestController(t, cfg)
		uiDeployCompose(t, controller, "media", "agent-1", "services:\n  web:\n    image: nginx:1.27.0\n")

		for _, tc := range []struct {
			name string
			path string
			body string
		}{
			{"json negative tail", "/api/apps/media/logs", `{"service":"web","tail":-5}`},
			{"query negative tail", "/api/apps/media/logs?tail=-5", `{"service":"web"}`},
			{"tail over max", "/api/apps/media/logs", `{"service":"web","tail":99999}`},
		} {
			rec := httptest.NewRecorder()
			controller.ServeHTTP(rec, uiJSONRequest(http.MethodPost, tc.path, tc.body))
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("withOptionsReader=%v %s status=%d want=400 body=%s", withOptionsReader, tc.name, rec.Code, rec.Body.String())
			}
		}
	}
}

func TestOperationalPolishBatchCheckUpdatesDiskCleanupCacheAndConcurrency(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 12, 17, 3, 0, 0, 0, time.UTC)
	catalog := NewReportedEngineCatalog()
	for _, id := range []string{"agent-1", "agent-2", "agent-3", "agent-4"} {
		catalog.Replace(AgentEngineReport{AgentID: id, Online: true, Installed: true, Version: "27.1.1"})
	}
	eventHost := &recordingEventHostCaller{}
	var resourceCalls atomic.Int32
	var applyFail atomic.Bool
	imgObserver := &fakeSchedulerImageObserver{
		tagsByImage: map[string][]string{"nginx:1.27.0": {"1.27.0", "1.27.1"}},
	}

	// Barrier to prove multi-node batch restart executes concurrently across nodes.
	var inFlight atomic.Int32
	var maxConcurrent atomic.Int32
	bothRunning := make(chan struct{})
	var closeOnce sync.Once

	controller := newSchedulerTestController(t, ControllerConfig{
		UIEngineSource:  catalog,
		UIImageObserver: imgObserver,
		UIEventEmitter:  NewHostEventEmitter(eventHost),
		UIApply: AppApplyExecutorFunc(func(context.Context, App) error {
			if applyFail.Load() {
				return errors.New("apply failed")
			}
			return nil
		}),
		UIRestart: RestartExecutorFunc(func(ctx context.Context, _ App) error {
			cur := inFlight.Add(1)
			defer inFlight.Add(-1)
			for {
				prev := maxConcurrent.Load()
				if cur <= prev || maxConcurrent.CompareAndSwap(prev, cur) {
					break
				}
			}
			if cur >= 2 {
				closeOnce.Do(func() { close(bothRunning) })
			}
			select {
			case <-bothRunning:
			case <-time.After(300 * time.Millisecond):
			case <-ctx.Done():
				return ctx.Err()
			}
			return nil
		}),
		UINodeResources: &funcNodeResourcesHandle{
			observeFn: func(_ context.Context, agentID string) (NodeResourcesSnapshot, error) {
				resourceCalls.Add(1)
				return NodeResourcesSnapshot{AgentID: agentID, Supported: true, DetailsSupported: true}, nil
			},
		},
		UIDiskCleanup: &funcDiskCleanupHandle{
			applyFn: func(_ context.Context, _ string, confirm bool) (DiskCleanupReport, error) {
				return DiskCleanupReport{Accepted: confirm, Status: "succeeded"}, nil
			},
		},
		SchedulerNow: func() time.Time { return now },
	})
	controller.runtimeNow = func() time.Time { return now }

	uiDeployCompose(t, controller, "app-1", "agent-1", "services:\n  web:\n    image: nginx:1.27.0\n")
	uiDeployCompose(t, controller, "app-2", "agent-2", "services:\n  web:\n    image: nginx:1.27.0\n")
	uiDeployCompose(t, controller, "app-3", "agent-3", "services:\n  web:\n    image: nginx:1.27.0\n")

	// (a) Manual batch update failure must NOT create duplicate auto.update activity,
	// must NOT mutate scheduleStore, and must NOT emit EventActionAutoUpdateFailed.
	applyFail.Store(true)
	batchUpdRec := httptest.NewRecorder()
	controller.ServeHTTP(batchUpdRec, uiJSONRequest(http.MethodPost, "/api/apps/batch", `{"action":"update","app_ids":["app-1"]}`))
	if batchUpdRec.Code != http.StatusAccepted {
		t.Fatalf("batch update status=%d body=%s", batchUpdRec.Code, batchUpdRec.Body.String())
	}
	var batchUpdWrap appAPIResponse
	_ = json.Unmarshal(batchUpdRec.Body.Bytes(), &batchUpdWrap)
	if _, err := controller.asyncJobs.WaitForTask(context.Background(), batchUpdWrap.Task.ID); err != nil {
		t.Fatal(err)
	}
	applyFail.Store(false)

	autoActs, _, _ := controller.asyncJobs.ListActivities(context.Background(), ActivityFilter{Kind: TaskKindAutoUpdate})
	if len(autoActs) != 0 {
		t.Fatalf("manual batch update created duplicate auto.update activities: %#v", autoActs)
	}
	if len(eventHost.events()) != 0 {
		t.Fatalf("manual batch update emitted host event: %#v", eventHost.events())
	}
	schedState, _ := controller.scheduleStore.Load(context.Background())
	if schedState.AutoUpdate.LastCheckAt != "" || len(schedState.AutoUpdateApps) != 0 {
		t.Fatalf("manual batch update mutated scheduleStore: %+v", schedState)
	}

	// (b) POST /api/automation/check-updates?async=1 must record exactly 1 automation.check activity.
	checkRec := httptest.NewRecorder()
	controller.ServeHTTP(checkRec, uiJSONRequest(http.MethodPost, "/api/automation/check-updates?async=1", `{"app_id":"app-1","apply":false}`))
	if checkRec.Code != http.StatusAccepted {
		t.Fatalf("async check-updates status=%d body=%s", checkRec.Code, checkRec.Body.String())
	}
	var checkWrap appAPIResponse
	_ = json.Unmarshal(checkRec.Body.Bytes(), &checkWrap)
	if _, err := controller.asyncJobs.WaitForTask(context.Background(), checkWrap.Task.ID); err != nil {
		t.Fatal(err)
	}
	checkActs, _, _ := controller.asyncJobs.ListActivities(context.Background(), ActivityFilter{Kind: TaskKindAutomationCheck})
	if len(checkActs) != 1 {
		t.Fatalf("async check-updates recorded %d automation.check activities, want 1: %#v", len(checkActs), checkActs)
	}

	// (c) POST /api/disk-cleanup must invalidate NodeResourcesCache for agent-1.
	resRec1 := httptest.NewRecorder()
	controller.ServeHTTP(resRec1, uiRequest(http.MethodGet, "/api/nodes/resources?agent_id=agent-1", ""))
	if resRec1.Code != http.StatusOK || resourceCalls.Load() != 1 {
		t.Fatalf("initial resources status=%d calls=%d", resRec1.Code, resourceCalls.Load())
	}
	cleanRec := httptest.NewRecorder()
	controller.ServeHTTP(cleanRec, uiJSONRequest(http.MethodPost, "/api/disk-cleanup", `{"agent_id":"agent-1","confirm":true}`))
	if cleanRec.Code != http.StatusOK {
		t.Fatalf("disk-cleanup status=%d body=%s", cleanRec.Code, cleanRec.Body.String())
	}
	resRec2 := httptest.NewRecorder()
	controller.ServeHTTP(resRec2, uiRequest(http.MethodGet, "/api/nodes/resources?agent_id=agent-1", ""))
	if resRec2.Code != http.StatusOK || resourceCalls.Load() != 2 {
		t.Fatalf("resources cache not invalidated after disk-cleanup: status=%d calls=%d", resRec2.Code, resourceCalls.Load())
	}

	// (d) POST /api/apps/batch restart across multiple nodes runs with bounded concurrency.
	batchRec := httptest.NewRecorder()
	controller.ServeHTTP(batchRec, uiJSONRequest(http.MethodPost, "/api/apps/batch", `{"action":"restart","app_ids":["app-1","app-2","app-3"]}`))
	if batchRec.Code != http.StatusAccepted {
		t.Fatalf("batch restart status=%d body=%s", batchRec.Code, batchRec.Body.String())
	}
	var batchWrap appAPIResponse
	_ = json.Unmarshal(batchRec.Body.Bytes(), &batchWrap)
	doneRes, err := controller.asyncJobs.WaitForTask(context.Background(), batchWrap.Task.ID)
	if err != nil || doneRes.Record.Status != ActivityStatusSucceeded {
		t.Fatalf("batch restart result = (%+v, %v)", doneRes.Record, err)
	}
	if maxConcurrent.Load() < 2 {
		t.Fatalf("expected multi-node batch restart to execute concurrently, maxConcurrent=%d", maxConcurrent.Load())
	}
}

type funcNodeResourcesHandle struct {
	observeFn func(context.Context, string) (NodeResourcesSnapshot, error)
	removeFn  func(context.Context, string, string) (NodeImageRemoveResult, error)
}

func (f *funcNodeResourcesHandle) ObserveNodeResources(ctx context.Context, agentID string) (NodeResourcesSnapshot, error) {
	if f.observeFn != nil {
		return f.observeFn(ctx, agentID)
	}
	return NodeResourcesSnapshot{AgentID: agentID, Supported: true}, nil
}

func (f *funcNodeResourcesHandle) RemoveUnusedImage(ctx context.Context, agentID, ref string) (NodeImageRemoveResult, error) {
	if f.removeFn != nil {
		return f.removeFn(ctx, agentID, ref)
	}
	return NodeImageRemoveResult{Accepted: true, Supported: true, Image: ref}, nil
}

type concurrentMemoryAppState struct {
	mu                        sync.Mutex
	apps                      []App
	runtime                   map[string]bool
	deployments               deploymentSnapshot
	found                     bool
	deployFound               bool
	storeAppsDelay            time.Duration
	storeRuntimeDelay         time.Duration
	inFlightStoreApps         atomic.Int32
	maxConcurrentStoreApps    atomic.Int32
	inFlightStoreRuntime      atomic.Int32
	maxConcurrentStoreRuntime atomic.Int32
}

func recordMaxAtomic(maxCounter *atomic.Int32, cur int32) {
	for {
		prev := maxCounter.Load()
		if cur <= prev || maxCounter.CompareAndSwap(prev, cur) {
			return
		}
	}
}

func (s *concurrentMemoryAppState) LoadApps(context.Context) ([]App, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return cloneApps(s.apps), s.found, nil
}

func (s *concurrentMemoryAppState) StoreApps(_ context.Context, apps []App) error {
	cur := s.inFlightStoreApps.Add(1)
	defer s.inFlightStoreApps.Add(-1)
	recordMaxAtomic(&s.maxConcurrentStoreApps, cur)
	if s.storeAppsDelay > 0 {
		time.Sleep(s.storeAppsDelay)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.apps = cloneApps(apps)
	s.found = true
	return nil
}

func (s *concurrentMemoryAppState) LoadRuntime(context.Context) (map[string]bool, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return cloneAppRuntime(s.runtime), s.found, nil
}

func (s *concurrentMemoryAppState) StoreRuntime(_ context.Context, values map[string]bool) error {
	cur := s.inFlightStoreRuntime.Add(1)
	defer s.inFlightStoreRuntime.Add(-1)
	recordMaxAtomic(&s.maxConcurrentStoreRuntime, cur)
	if s.storeRuntimeDelay > 0 {
		time.Sleep(s.storeRuntimeDelay)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.runtime = cloneAppRuntime(values)
	s.found = true
	return nil
}

func (s *concurrentMemoryAppState) LoadDeployments(context.Context) (deploymentSnapshot, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return cloneDeploymentSnapshot(s.deployments), s.deployFound, nil
}

func (s *concurrentMemoryAppState) StoreDeployments(_ context.Context, snapshot deploymentSnapshot) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.deployments = cloneDeploymentSnapshot(snapshot)
	s.deployFound = true
	return nil
}

func TestConcurrentBatchUpdatePreservesAllAppStateAndFinalActivityItems(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 12, 17, 4, 0, 0, 0, time.UTC)
	catalog := NewReportedEngineCatalog()
	for _, id := range []string{"agent-1", "agent-2", "agent-3", "agent-4"} {
		catalog.Replace(AgentEngineReport{AgentID: id, Online: true, Installed: true, Version: "27.1.1"})
	}
	appState := &concurrentMemoryAppState{
		storeAppsDelay:    10 * time.Millisecond,
		storeRuntimeDelay: 10 * time.Millisecond,
	}
	imgObserver := &fakeSchedulerImageObserver{
		tagsByImage: map[string][]string{
			"nginx:1.27.0":    {"1.27.0", "1.27.1"},
			"redis:7.2.0":     {"7.2.0", "7.2.1"},
			"caddy:2.8.0":     {"2.8.0", "2.8.1"},
			"postgres:16.1.0": {"16.1.0", "16.1.1"},
		},
	}

	var batchPhase atomic.Bool
	var applyEntered atomic.Int32
	allEntered := make(chan struct{})
	var closeBarrier sync.Once

	controller := newSchedulerTestController(t, ControllerConfig{
		UIEngineSource:  catalog,
		UIImageObserver: imgObserver,
		UIAppState:      appState,
		UIApply: AppApplyExecutorFunc(func(ctx context.Context, app App) error {
			if !batchPhase.Load() {
				return nil
			}
			// Wait until all 4 batch update goroutines have taken their pre-I/O snapshots and entered remote apply I/O.
			if applyEntered.Add(1) == 4 {
				closeBarrier.Do(func() { close(allEntered) })
			}
			select {
			case <-allEntered:
			case <-time.After(3 * time.Second):
				return errors.New("timed out waiting for concurrent batch apply barrier")
			case <-ctx.Done():
				return ctx.Err()
			}
			// Stagger exit order so later finishers would overwrite earlier finishers if full-slice replacement occurred.
			switch app.ID {
			case "app-2":
				time.Sleep(15 * time.Millisecond)
			case "app-3":
				time.Sleep(30 * time.Millisecond)
			case "app-4":
				time.Sleep(20 * time.Millisecond)
				return errors.New("simulated remote apply failure for app-4")
			}
			return nil
		}),
		SchedulerNow: func() time.Time { return now },
	})

	uiDeployCompose(t, controller, "app-1", "agent-1", "services:\n  web:\n    image: nginx:1.27.0\n")
	uiDeployCompose(t, controller, "app-2", "agent-2", "services:\n  web:\n    image: redis:7.2.0\n")
	uiDeployCompose(t, controller, "app-3", "agent-3", "services:\n  web:\n    image: caddy:2.8.0\n")
	uiDeployCompose(t, controller, "app-4", "agent-4", "services:\n  web:\n    image: postgres:16.1.0\n")

	// Start with app-1..app-3 marked stopped so we also verify runtime flags survive concurrent updates.
	for _, id := range []string{"app-1", "app-2", "app-3", "app-4"} {
		if err := controller.setAppRunning(context.Background(), id, false); err != nil {
			t.Fatalf("setAppRunning(%s, false): %v", id, err)
		}
	}

	batchPhase.Store(true)
	rec := httptest.NewRecorder()
	controller.ServeHTTP(rec, uiJSONRequest(http.MethodPost, "/api/apps/batch", `{"action":"update","app_ids":["app-1","app-2","app-3","app-4"]}`))
	if rec.Code != http.StatusAccepted {
		t.Fatalf("batch update status=%d body=%s", rec.Code, rec.Body.String())
	}
	var resp appAPIResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil || resp.Task == nil || resp.Task.ID == "" {
		t.Fatalf("batch update response invalid: err=%v body=%s", err, rec.Body.String())
	}

	done, err := controller.asyncJobs.WaitForTask(context.Background(), resp.Task.ID)
	if err != nil {
		t.Fatalf("WaitForTask: %v", err)
	}
	if done.Record.Status != ActivityStatusFailed {
		t.Fatalf("batch update status=%s want=%s", done.Record.Status, ActivityStatusFailed)
	}
	if applyEntered.Load() != 4 {
		t.Fatalf("expected all 4 apps to enter apply concurrently, entered=%d", applyEntered.Load())
	}
	if got := appState.maxConcurrentStoreApps.Load(); got != 1 {
		t.Fatalf("StoreApps was entered concurrently: max=%d want=1", got)
	}
	if got := appState.maxConcurrentStoreRuntime.Load(); got != 1 {
		t.Fatalf("StoreRuntime was entered concurrently: max=%d want=1", got)
	}

	wantImages := map[string]string{
		"app-1": "nginx:1.27.1",
		"app-2": "redis:7.2.1",
		"app-3": "caddy:2.8.1",
		"app-4": "postgres:16.1.0",
	}
	assertAppsImages := func(label string, apps []App) {
		t.Helper()
		if len(apps) != 4 {
			t.Fatalf("%s len(apps)=%d want=4", label, len(apps))
		}
		for _, app := range apps {
			want, ok := wantImages[app.ID]
			if !ok {
				t.Fatalf("%s unexpected app %s", label, app.ID)
			}
			if !strings.Contains(app.Compose, want) || app.Image != want {
				t.Fatalf("%s app %s lost update: image=%q compose=%q want=%q", label, app.ID, app.Image, app.Compose, want)
			}
		}
	}
	assertAppsImages("controller.Apps()", controller.Apps())
	storedApps, found, loadErr := appState.LoadApps(context.Background())
	if loadErr != nil || !found {
		t.Fatalf("appState.LoadApps: found=%v err=%v", found, loadErr)
	}
	assertAppsImages("appState.LoadApps()", storedApps)

	wantRuntime := map[string]bool{
		"app-1": true,
		"app-2": true,
		"app-3": true,
		"app-4": false,
	}
	controller.mu.Lock()
	memRuntime := cloneAppRuntime(controller.appRuntime)
	controller.mu.Unlock()
	storedRuntime, _, _ := appState.LoadRuntime(context.Background())
	for id, want := range wantRuntime {
		if memRuntime[id] != want {
			t.Fatalf("controller.appRuntime[%s]=%v want=%v (all=%v)", id, memRuntime[id], want, memRuntime)
		}
		if storedRuntime[id] != want {
			t.Fatalf("appState.runtime[%s]=%v want=%v (all=%v)", id, storedRuntime[id], want, storedRuntime)
		}
	}

	assertFinalBatchItems := func(label string, items []ActivityItem) {
		t.Helper()
		if len(items) != 4 {
			t.Fatalf("%s len(items)=%d want=4 items=%+v", label, len(items), items)
		}
		byID := make(map[string]ActivityItem, len(items))
		for _, item := range items {
			if item.Status == ActivityStatusRunning || item.Status == ActivityStatusQueued {
				t.Fatalf("%s retained stale non-terminal item: %+v", label, item)
			}
			byID[item.AppID] = item
		}
		for _, id := range []string{"app-1", "app-2", "app-3"} {
			if byID[id].Status != ActivityStatusSucceeded {
				t.Fatalf("%s item %s status=%s want=succeeded (item=%+v)", label, id, byID[id].Status, byID[id])
			}
		}
		if byID["app-4"].Status != ActivityStatusFailed || strings.TrimSpace(byID["app-4"].Error) == "" {
			t.Fatalf("%s item app-4=%+v want failed with non-empty error", label, byID["app-4"])
		}
	}
	assertFinalBatchItems("WaitForTask", done.Record.Items)

	taskRec := httptest.NewRecorder()
	controller.ServeHTTP(taskRec, uiRequest(http.MethodGet, "/api/tasks/"+resp.Task.ID, ""))
	if taskRec.Code != http.StatusOK {
		t.Fatalf("GET /api/tasks status=%d body=%s", taskRec.Code, taskRec.Body.String())
	}
	var taskResp appAPIResponse
	if err := json.Unmarshal(taskRec.Body.Bytes(), &taskResp); err != nil || taskResp.Task == nil {
		t.Fatalf("GET /api/tasks decode failed: err=%v body=%s", err, taskRec.Body.String())
	}
	assertFinalBatchItems("GET /api/tasks/{id}", taskResp.Task.Items)

	acts, _, listErr := controller.asyncJobs.ListActivities(context.Background(), ActivityFilter{Kind: TaskKindAppsBatch})
	if listErr != nil || len(acts) == 0 {
		t.Fatalf("ListActivities: len=%d err=%v", len(acts), listErr)
	}
	assertFinalBatchItems("persisted activityStore", acts[0].Items)
}

func TestConcurrentBatchStartStopPreservesRuntimeStateAndFinalItems(t *testing.T) {
	t.Parallel()
	catalog := NewReportedEngineCatalog()
	for _, id := range []string{"agent-1", "agent-2", "agent-3", "agent-4"} {
		catalog.Replace(AgentEngineReport{AgentID: id, Online: true, Installed: true, Version: "27.1.1"})
	}
	appState := &concurrentMemoryAppState{
		storeRuntimeDelay: 15 * time.Millisecond,
	}

	var startEntered atomic.Int32
	startBarrier := make(chan struct{})
	var closeStart sync.Once

	var stopEntered atomic.Int32
	stopBarrier := make(chan struct{})
	var closeStop sync.Once

	controller := newSchedulerTestController(t, ControllerConfig{
		UIEngineSource: catalog,
		UIAppState:     appState,
		UIApply:        AppApplyExecutorFunc(func(context.Context, App) error { return nil }),
		UIStart: StartExecutorFunc(func(ctx context.Context, app App) error {
			if startEntered.Add(1) == 4 {
				closeStart.Do(func() { close(startBarrier) })
			}
			select {
			case <-startBarrier:
			case <-time.After(3 * time.Second):
				return errors.New("timed out waiting for concurrent batch start barrier")
			case <-ctx.Done():
				return ctx.Err()
			}
			return nil
		}),
		UIStop: StopExecutorFunc(func(ctx context.Context, app App) error {
			if stopEntered.Add(1) == 4 {
				closeStop.Do(func() { close(stopBarrier) })
			}
			select {
			case <-stopBarrier:
			case <-time.After(3 * time.Second):
				return errors.New("timed out waiting for concurrent batch stop barrier")
			case <-ctx.Done():
				return ctx.Err()
			}
			if app.ID == "app-4" {
				time.Sleep(15 * time.Millisecond)
				return errors.New("simulated remote stop failure for app-4")
			}
			return nil
		}),
	})

	for i, id := range []string{"app-1", "app-2", "app-3", "app-4"} {
		agentID := fmt.Sprintf("agent-%d", i+1)
		uiDeployCompose(t, controller, id, agentID, "services:\n  web:\n    image: nginx:1.27.0\n")
		if err := controller.setAppRunning(context.Background(), id, false); err != nil {
			t.Fatalf("init setAppRunning(%s, false): %v", id, err)
		}
	}

	// Phase 1: Concurrent batch start of all 4 apps.
	startRec := httptest.NewRecorder()
	controller.ServeHTTP(startRec, uiJSONRequest(http.MethodPost, "/api/apps/batch", `{"action":"start","app_ids":["app-1","app-2","app-3","app-4"]}`))
	if startRec.Code != http.StatusAccepted {
		t.Fatalf("batch start status=%d body=%s", startRec.Code, startRec.Body.String())
	}
	var startResp appAPIResponse
	if err := json.Unmarshal(startRec.Body.Bytes(), &startResp); err != nil || startResp.Task == nil {
		t.Fatalf("batch start decode: err=%v body=%s", err, startRec.Body.String())
	}
	startDone, err := controller.asyncJobs.WaitForTask(context.Background(), startResp.Task.ID)
	if err != nil || startDone.Record.Status != ActivityStatusSucceeded {
		t.Fatalf("batch start WaitForTask: err=%v record=%+v", err, startDone.Record)
	}
	if startEntered.Load() != 4 {
		t.Fatalf("expected 4 concurrent starts, got %d", startEntered.Load())
	}
	if got := appState.maxConcurrentStoreRuntime.Load(); got != 1 {
		t.Fatalf("StoreRuntime was entered concurrently during batch start: max=%d want=1", got)
	}

	controller.mu.Lock()
	memRuntime := cloneAppRuntime(controller.appRuntime)
	controller.mu.Unlock()
	storedRuntime, _, _ := appState.LoadRuntime(context.Background())
	for _, id := range []string{"app-1", "app-2", "app-3", "app-4"} {
		if !memRuntime[id] {
			t.Fatalf("after batch start controller.appRuntime[%s]=false (all=%v)", id, memRuntime)
		}
		if !storedRuntime[id] {
			t.Fatalf("after batch start appState.runtime[%s]=false (all=%v)", id, storedRuntime)
		}
	}
	if len(startDone.Record.Items) != 4 {
		t.Fatalf("batch start items=%+v want 4", startDone.Record.Items)
	}
	for _, item := range startDone.Record.Items {
		if item.Status != ActivityStatusSucceeded {
			t.Fatalf("batch start item %+v want succeeded", item)
		}
	}

	// Phase 2: Concurrent batch stop of all 4 apps where app-4 fails.
	stopRec := httptest.NewRecorder()
	controller.ServeHTTP(stopRec, uiJSONRequest(http.MethodPost, "/api/apps/batch", `{"action":"stop","app_ids":["app-1","app-2","app-3","app-4"]}`))
	if stopRec.Code != http.StatusAccepted {
		t.Fatalf("batch stop status=%d body=%s", stopRec.Code, stopRec.Body.String())
	}
	var stopResp appAPIResponse
	if err := json.Unmarshal(stopRec.Body.Bytes(), &stopResp); err != nil || stopResp.Task == nil {
		t.Fatalf("batch stop decode: err=%v body=%s", err, stopRec.Body.String())
	}
	stopDone, err := controller.asyncJobs.WaitForTask(context.Background(), stopResp.Task.ID)
	if err != nil || stopDone.Record.Status != ActivityStatusFailed {
		t.Fatalf("batch stop WaitForTask: err=%v record=%+v", err, stopDone.Record)
	}
	if stopEntered.Load() != 4 {
		t.Fatalf("expected 4 concurrent stops, got %d", stopEntered.Load())
	}
	if got := appState.maxConcurrentStoreRuntime.Load(); got != 1 {
		t.Fatalf("StoreRuntime was entered concurrently during batch stop: max=%d want=1", got)
	}

	controller.mu.Lock()
	memRuntime = cloneAppRuntime(controller.appRuntime)
	controller.mu.Unlock()
	storedRuntime, _, _ = appState.LoadRuntime(context.Background())
	for _, id := range []string{"app-1", "app-2", "app-3"} {
		if memRuntime[id] {
			t.Fatalf("after batch stop controller.appRuntime[%s]=true want=false (all=%v)", id, memRuntime)
		}
		if storedRuntime[id] {
			t.Fatalf("after batch stop appState.runtime[%s]=true want=false (all=%v)", id, storedRuntime)
		}
	}
	if !memRuntime["app-4"] || !storedRuntime["app-4"] {
		t.Fatalf("after failed stop app-4 should remain running: mem=%v stored=%v", memRuntime, storedRuntime)
	}

	checkStopItems := func(label string, items []ActivityItem) {
		t.Helper()
		if len(items) != 4 {
			t.Fatalf("%s len(items)=%d want=4 items=%+v", label, len(items), items)
		}
		byID := make(map[string]ActivityItem, len(items))
		for _, item := range items {
			if item.Status == ActivityStatusRunning || item.Status == ActivityStatusQueued {
				t.Fatalf("%s retained stale non-terminal item: %+v", label, item)
			}
			byID[item.AppID] = item
		}
		for _, id := range []string{"app-1", "app-2", "app-3"} {
			if byID[id].Status != ActivityStatusSucceeded {
				t.Fatalf("%s item %s status=%s want=succeeded", label, id, byID[id].Status)
			}
		}
		if byID["app-4"].Status != ActivityStatusFailed || strings.TrimSpace(byID["app-4"].Error) == "" {
			t.Fatalf("%s item app-4=%+v want failed with non-empty error", label, byID["app-4"])
		}
	}
	checkStopItems("WaitForTask", stopDone.Record.Items)

	taskRec := httptest.NewRecorder()
	controller.ServeHTTP(taskRec, uiRequest(http.MethodGet, "/api/tasks/"+stopResp.Task.ID, ""))
	if taskRec.Code != http.StatusOK {
		t.Fatalf("GET /api/tasks status=%d body=%s", taskRec.Code, taskRec.Body.String())
	}
	var taskResp appAPIResponse
	if err := json.Unmarshal(taskRec.Body.Bytes(), &taskResp); err != nil || taskResp.Task == nil {
		t.Fatalf("GET /api/tasks decode failed: err=%v body=%s", err, taskRec.Body.String())
	}
	checkStopItems("GET /api/tasks/{id}", taskResp.Task.Items)
}

func TestAppUIV050ModularAssetsAndWorkbenchContract(t *testing.T) {
	t.Parallel()
	if !strings.HasPrefix(PluginVersion, "0.8.") {
		t.Fatalf("PluginVersion = %q, want 0.8.x", PluginVersion)
	}
	manifestBytes, err := os.ReadFile("plugin.yaml")
	if err != nil {
		t.Fatal(err)
	}
	manifest := string(manifestBytes)
	if !strings.Contains(manifest, "version: "+PluginVersion) {
		t.Fatalf("plugin.yaml missing version: %s", PluginVersion)
	}

	modularAssets := []string{
		"index.html",
		"i18n-dict.js",
		"catalog-icons.js",
		"console-ux.js",
		"editor.js",
		"compose-form.js",
		"views-resources.js",
		"views-automation.js",
		"views-notifications.js",
		"views-activity.js",
		"app-core.js",
		"app-authoring.js",
		"app-files.js",
		"app-detail.js",
		"app-backup.js",
		"app-logs.js",
		"app-ops-extra.js",
		"app-catalog.js",
		"app.js",
		"style.css",
		"style-workspace.css",
		"style-views.css",
		"style-console.css",
	}
	controller := newUIController(t)
	for _, name := range modularAssets {
		t.Run(name, func(t *testing.T) {
			if !strings.Contains(manifest, "- assets/ui/"+name) {
				t.Fatalf("plugin.yaml missing modular asset assets/ui/%s", name)
			}
			want, readErr := appUIAssets.ReadFile("assets/ui/" + name)
			if readErr != nil {
				t.Fatalf("embedded asset assets/ui/%s missing: %v", name, readErr)
			}
			if len(want) == 0 || len(want) >= 1<<20 {
				t.Fatalf("assets/ui/%s size=%d out of valid (0, 1MiB) range", name, len(want))
			}
			reqPath := "/" + name
			if name == "index.html" {
				reqPath = "/"
			}
			rec := httptest.NewRecorder()
			controller.ServeHTTP(rec, uiRequest(http.MethodGet, reqPath, ""))
			body := rec.Body.Bytes()
			if name == "index.html" {
				body = regexp.MustCompile(`\?v=[0-9a-f]{64}`).ReplaceAll(body, nil)
				// Reverse only the named group tags. All other HTML, the
				// original module order and the theme script must be intact.
				for _, group := range appUIAssetGroups {
					if len(group.files) == 1 {
						continue
					}
					tag := `<script src="%s" defer></script>`
					if strings.HasSuffix(group.name, ".css") {
						tag = `<link rel="stylesheet" href="%s">`
					}
					var tags []string
					for _, file := range group.files {
						tags = append(tags, fmt.Sprintf(tag, file))
					}
					delivered := strings.Replace(tag, " defer>", ` defer fetchpriority="high">`, 1)
					body = bytes.Replace(body, []byte(fmt.Sprintf(delivered, group.name)), []byte(strings.Join(tags, "\n  ")), 1)
				}
			}
			if rec.Code != http.StatusOK || !bytes.Equal(body, want) {
				t.Fatalf("GET %s status=%d bytes=%d want=%d", reqPath, rec.Code, rec.Body.Len(), len(want))
			}
			ct := strings.ToLower(rec.Header().Get("Content-Type"))
			if strings.HasSuffix(name, ".js") && !strings.Contains(ct, "javascript") {
				t.Fatalf("GET /%s unexpected Content-Type %q", name, ct)
			}
			if strings.HasSuffix(name, ".css") && !strings.Contains(ct, "text/css") {
				t.Fatalf("GET /%s unexpected Content-Type %q", name, ct)
			}
		})
	}

	readAsset := func(name string) string {
		t.Helper()
		b, readErr := appUIAssets.ReadFile("assets/ui/" + name)
		if readErr != nil {
			t.Fatal(readErr)
		}
		return string(b)
	}

	html := readAsset("index.html")
	appJS := string(readAppJSBundle(t))
	i18nJS := readAsset("i18n-dict.js")
	editorJS := readAsset("editor.js")
	formJS := readAsset("compose-form.js")
	resJS := readAsset("views-resources.js")
	autoJS := readAsset("views-automation.js")
	notifyJS := readAsset("views-notifications.js")
	actJS := readAsset("views-activity.js")
	viewsCSS := readAsset("style-views.css")

	for _, want := range []string{
		`href="style-workspace.css"`,
		`href="style-views.css"`,
		`src="i18n-dict.js"`,
		`src="editor.js"`,
		`src="compose-form.js"`,
		`src="views-resources.js"`,
		`src="views-automation.js"`,
		`src="views-notifications.js"`,
		`src="views-activity.js"`,
		`src="app-core.js"`,
		`src="app-authoring.js"`,
		`src="app-files.js"`,
		`src="app-detail.js"`,
		`src="app-backup.js"`,
		`src="app-logs.js"`,
		`src="app-ops-extra.js"`,
		`src="app-catalog.js"`,
		`src="app.js"`,
		`id="backup-tab-notifications"`,
		`id="backup-center-notifications"`,
		`id="notify-channel-dialog"`,
		`id="migrate-dialog"`,
		`id="bundle-export-dialog"`,
		`id="bundle-import-panel"`,
		`id="quick-logs-dialog"`,
		`id="quick-config-dialog"`,
		`id="revisions-dialog"`,
		`id="resource-inspect-dialog"`,
		`id="primary-nav"`,
		`data-primary-nav="apps"`,
		`data-primary-nav="resources"`,
		`data-primary-nav="automation"`,
		`data-primary-nav="activity"`,
		`id="view-mode-switch"`,
		`id="app-table-wrap"`,
		`id="app-group-filter"`,
		`id="app-sort"`,
		`id="logs-tail"`,
		`id="logs-since"`,
		`id="logs-timestamps"`,
		`id="logs-color"`,
		`id="logs-legacy-banner"`,
		`id="inspect-dialog"`,
		`id="app-meta-dialog"`,
		`id="save-template-dialog"`,
		`id="create-mode-switch"`,
		`id="create-ingress-panel"`,
		`id="ingress-retry-banner"`,
		`id="create-unmanaged-banner"`,
		`id="section-resources"`,
		`id="section-activity"`,
		`id="task-dock"`,
	} {
		if !strings.Contains(html, want) {
			t.Fatalf("index.html missing v0.5.0 workbench hook %q", want)
		}
	}
	for _, forbidden := range []string{"onclick=", "onchange=", "onsubmit=", ` style="`} {
		if strings.Contains(html, forbidden) {
			t.Fatalf("index.html violates strict CSP with %q", forbidden)
		}
	}

	if strings.Contains(viewsCSS, "[data-theme=") || strings.Contains(viewsCSS, "--color-") {
		t.Fatal("style-views.css must use canonical --ui-* tokens without duplicating theme selectors")
	}
	for _, want := range []string{".primary-nav", ".task-dock", ".code-editor--gutter", ".code-editor__findbar", ".micro-stats", ".inspect-dialog"} {
		if !strings.Contains(viewsCSS, want) {
			t.Fatalf("style-views.css missing rule %q", want)
		}
	}

	if !strings.Contains(appJS, "NREUI.i18n.registerPhrases") || !strings.Contains(i18nJS, "window.DockerAppI18n") {
		t.Fatal("modular i18n registration contract broken")
	}
	for _, check := range []struct {
		name string
		src  string
		want []string
	}{
		{"editor.js", editorJS, []string{"code-editor__gutter", "setEditorErrorLine", "code-editor__findbar", "openFindBar", "tok-interp", `tok("keyword"`, "textarea.offsetHeight"}},
		{"compose-form.js", formJS, []string{"formToYaml", "yamlToForm", "stripEnvValuesToKeys", "mountCreateFormWizard"}},
		{"views-resources.js", resJS, []string{"api/nodes/resources", "api/nodes/images/remove", "api/nodes/unmanaged", "api/nodes/unmanaged/draft", "resourcesAbort", "unmanagedAbort", "btn.tabIndex"}},
		{"views-automation.js", autoJS, []string{"api/schedules", "api/schedules/backup/default", "api/schedules/auto-update", "api/automation/check-updates"}},
		{"views-notifications.js", notifyJS, []string{"api/notifications", "allow_private_lan", "credentials_configured", "DockerAppNotificationsView"}},
		{"views-activity.js", actJS, []string{"api/activities", "api/tasks/", "/cancel", "task-dock-item", "visibilitychange", "reconcileMissingTasks", "app.migrate", "notification.send"}},
		{"app.js", appJS, []string{"api/apps/stats", "service-action", "/inspect", "/meta", "api/apps/batch", "api/templates", "api/nodes/unmanaged/stop", "isTransientTransferError", "c.ports", "c.health_log", "api/backup/repositories", "openDiskCleanup: (agentID) => runDiskCleanup(agentID)", "nodeStatsStatus"}},
		{"i18n-dict.js", i18nJS, []string{"单服务操作", "使用默认 S3 仓库", "后台任务 · 进行中", "健康检查记录", "端口映射"}},
	} {
		for _, token := range check.want {
			if !strings.Contains(check.src, token) {
				t.Fatalf("%s missing v0.5.0 token %q", check.name, token)
			}
		}
	}
	for _, want := range []string{
		`id="primary-nav" class="ui-tabs primary-nav" role="tablist" data-ui-tabs`,
		`id="resources-tabs" class="ui-tabs" role="tablist" data-ui-tabs`,
	} {
		if !strings.Contains(html, want) {
			t.Fatalf("index.html missing data-ui-tabs hook %q", want)
		}
	}
	for _, want := range []string{"line-height: 1.7;", "max-height: 22rem;", "max-height: 14rem;", "max-height: 40rem;", ".inspect-health-log__output"} {
		if !strings.Contains(viewsCSS, want) {
			t.Fatalf("style-views.css missing editor/inspect rule %q", want)
		}
	}

	// Regression checks for T5-A3 P2 fixes:
	// 1. leaveDetail preserves view === "backup-center", backupCenterToggle routes via setPrimarySection,
	//    and openBackupCenter deactivates Resources/Activity views.
	leaveIdx := strings.Index(appJS, "const leaveDetail = async ({ force } = {}) => {")
	if leaveIdx < 0 {
		t.Fatal("leaveDetail not found in app.js")
	}
	leaveSnippet := appJS[leaveIdx:min(len(appJS), leaveIdx+220)]
	if !strings.Contains(leaveSnippet, `view === "backup-center" || primarySection === "automation"`) {
		t.Fatal("leaveDetail must guard view === \"backup-center\" || primarySection === \"automation\"")
	}
	if !strings.Contains(appJS, `setPrimarySection("automation", { tab: "snapshots" })`) {
		t.Fatal("backupCenterToggle must route open branch through setPrimarySection(\"automation\", ...)")
	}
	openBackupIdx := strings.Index(appJS, "const openBackupCenter = async (tab = \"snapshots\") => {")
	if openBackupIdx < 0 {
		t.Fatal("openBackupCenter not found in app.js")
	}
	openBackupSnippet := appJS[openBackupIdx:min(len(appJS), openBackupIdx+420)]
	if !strings.Contains(openBackupSnippet, "resourcesView?.deactivate") || !strings.Contains(openBackupSnippet, "activityView?.deactivate") {
		t.Fatal("openBackupCenter must deactivate resourcesView and activityView when leaving those sections")
	}
	onChangeIdx := strings.Index(appJS, "agentPicker.onChange = async (value) => {")
	if onChangeIdx < 0 {
		t.Fatal("agentPicker.onChange not found in app.js")
	}
	onChangeSnippet := appJS[onChangeIdx:min(len(appJS), onChangeIdx+420)]
	if !strings.Contains(onChangeSnippet, `if (view === "detail") leaveDetail({ force: true });`) {
		t.Fatal("agentPicker.onChange must only call leaveDetail when view === \"detail\"")
	}

	// 2. askServiceUpdate hydrates api/backup/repositories and selects default_repository_id.
	askIdx := strings.Index(appJS, "const askServiceUpdate = async (app, options = {}) => {")
	if askIdx < 0 {
		t.Fatal("askServiceUpdate not found in app.js")
	}
	askEnd := strings.Index(appJS[askIdx:], "const renderServiceLockSelect")
	if askEnd < 0 {
		t.Fatal("renderServiceLockSelect marker not found after askServiceUpdate")
	}
	askBody := appJS[askIdx : askIdx+askEnd]
	for _, want := range []string{`panelJSON("api/backup/repositories")`, "default_repository_id", "updateBackupRepo.value = defaultRepoID"} {
		if !strings.Contains(askBody, want) {
			t.Fatalf("askServiceUpdate missing pre-update backup repo hydration token %q", want)
		}
	}

	// Regression checks for T7: #inspect-dialog hidden lifecycle and deploy progress UX/weak-WAN resilience.
	inspectOpenIdx := strings.Index(appJS, "async function openDetailInspectDrawer(app, serviceName) {")
	if inspectOpenIdx < 0 {
		t.Fatal("openDetailInspectDrawer not found in bundle")
	}
	inspectOpenEnd := strings.Index(appJS[inspectOpenIdx:], "try {")
	if inspectOpenEnd < 0 {
		t.Fatal("openDetailInspectDrawer try block not found in bundle")
	}
	inspectOpenHead := appJS[inspectOpenIdx : inspectOpenIdx+inspectOpenEnd]
	unhidePos := strings.Index(inspectOpenHead, "dialog.hidden = false;")
	openPos := strings.Index(inspectOpenHead, "openDialog(dialog, closeBtn || doneBtn);")
	if unhidePos < 0 || openPos < 0 || unhidePos > openPos {
		t.Fatalf("openDetailInspectDrawer must set dialog.hidden = false before openDialog: %s", inspectOpenHead)
	}
	if !strings.Contains(appJS, `inspectDialog?.addEventListener("close", () => {`) || !strings.Contains(appJS, `inspectRequest?.abort();`) || !strings.Contains(appJS, `inspectDialog.hidden = true;`) {
		t.Fatal("app.js must restore inspectDialog.hidden = true on close event")
	}

	hideDeployIdx := strings.Index(appJS, "const hideDeployDialog = () => {")
	if hideDeployIdx < 0 {
		t.Fatal("hideDeployDialog not found in app.js")
	}
	hideDeployEnd := strings.Index(appJS[hideDeployIdx:], "const finishDeployWatch = async")
	if hideDeployEnd < 0 {
		t.Fatal("finishDeployWatch marker not found after hideDeployDialog")
	}
	hideDeploySnippet := appJS[hideDeployIdx : hideDeployIdx+hideDeployEnd]
	for _, want := range []string{"deployMinimized = true;", "activityView.expandDock()", "releaseDeployBusy(deployWatch);"} {
		if !strings.Contains(hideDeploySnippet, want) {
			t.Fatalf("hideDeployDialog missing %q: %s", want, hideDeploySnippet)
		}
	}
	if strings.Contains(hideDeploySnippet, "setBusy(false)") {
		t.Fatalf("hideDeployDialog must release busy via releaseDeployBusy, not unconditional setBusy(false): %s", hideDeploySnippet)
	}

	// Regression checks for unified task center & scoped local busy (R8).
	releaseBusyIdx := strings.Index(appJS, "const releaseDeployBusy = (watch) => {")
	if releaseBusyIdx < 0 {
		t.Fatal("releaseDeployBusy helper not found in app.js")
	}
	releaseBusySnippet := appJS[releaseBusyIdx:min(len(appJS), releaseBusyIdx+320)]
	for _, want := range []string{"watch && watch.ownsBusy", "watch.ownsBusy = false;", "setScopeBusy(", "setAppBusy(watch.id, false)"} {
		if !strings.Contains(releaseBusySnippet, want) {
			t.Fatalf("releaseDeployBusy missing %q: %s", want, releaseBusySnippet)
		}
	}

	finishDeployIdx := strings.Index(appJS, "const finishDeployWatch = async (deploy, updating, watch = deployWatch) => {")
	if finishDeployIdx < 0 {
		t.Fatal("finishDeployWatch not found in app.js")
	}
	finishDeployEnd := strings.Index(appJS[finishDeployIdx:], "const pollDeploy = async () => {")
	if finishDeployEnd < 0 {
		t.Fatal("pollDeploy marker not found after finishDeployWatch")
	}
	finishDeployBody := appJS[finishDeployIdx : finishDeployIdx+finishDeployEnd]
	for _, want := range []string{
		"if (watch && deployWatch !== watch) return;",
		"releaseDeployBusy(activeWatch);",
		"detailApp?.id === deployedID &&",
		"composeFilledFor === deployedID || composeDraftOwner === `${detailApp.agent_id}/${deployedID}`",
		"createPanel && !createPanel.hidden && createForm?.elements?.id?.value?.trim() === deployedID",
		"if (sameFormContext) {\n      draft.capture();\n      updateDraftIndicators();",
		"else closeCreate();",
	} {
		if !strings.Contains(finishDeployBody, want) {
			t.Fatalf("finishDeployWatch missing T7-A2 guard %q", want)
		}
	}
	if strings.Contains(finishDeployBody, "setBusy(false)") {
		t.Fatal("finishDeployWatch must release busy via releaseDeployBusy(activeWatch), not unconditional setBusy(false)")
	}

	pollDeployIdx := strings.Index(appJS, "const pollDeploy = async () => {")
	if pollDeployIdx < 0 {
		t.Fatal("pollDeploy not found in app.js")
	}
	pollDeployEnd := strings.Index(appJS[pollDeployIdx:], "if (deployProgress) {")
	if pollDeployEnd < 0 {
		t.Fatal("pollDeploy end marker not found in app.js")
	}
	pollDeployBody := appJS[pollDeployIdx : pollDeployIdx+pollDeployEnd]
	for _, want := range []string{"deployPollInFlight", "scheduleDeployPoll()", "deployProgressClose.hidden = false", "releaseDeployBusy(watch);"} {
		if !strings.Contains(pollDeployBody, want) {
			t.Fatalf("pollDeploy missing weak-WAN resilience token %q", want)
		}
	}
	if strings.Contains(pollDeployBody, "setBusy(false)") {
		t.Fatal("pollDeploy must release busy via releaseDeployBusy(watch) once, not unconditional setBusy(false)")
	}
	if strings.Contains(pollDeployBody, "if (deployFailures >= 3) {\n      if (deployProgressClose) deployProgressClose.hidden = false;\n      releaseDeployBusy(watch);\n      return;") {
		t.Fatal("pollDeploy must not permanently abandon polling after 3 transient errors")
	}

	if strings.Contains(appJS, "ensureDeployDockObserver") || strings.Contains(appJS, "task-dock-deploy") {
		t.Fatal("legacy MutationObserver #task-dock-deploy hack must remain removed after R8 unification")
	}
	for _, want := range []string{
		"const syncDeployActivityTask = (watch, deploy) => {",
		"const openDeployTaskModal = (task) => {",
		"onOpenDeployTask: (task) => openDeployTaskModal(task),",
		"activityView.updateTask(watch.taskID, patch);",
	} {
		if !strings.Contains(appJS, want) {
			t.Fatalf("unified deploy task center missing %q", want)
		}
	}

	submitIdx := strings.Index(appJS, "const submitCompose = async (form, updating) => {")
	if submitIdx < 0 {
		t.Fatal("submitCompose not found in app.js")
	}
	submitEnd := strings.Index(appJS[submitIdx:], "[ [composeForm, true], [createForm, false] ]")
	if submitEnd < 0 {
		t.Fatal("submitCompose end marker not found in app.js")
	}
	submitBody := appJS[submitIdx : submitIdx+submitEnd]
	for _, want := range []string{
		"if (deployWatch && !deployTerminalPhase(deployWatch.phase)) {",
		"nextApp.id === deployWatch.id && nextApp.agent_id === deployWatch.agent_id",
		"ownsBusy: true",
		"if (deployWatch !== currentWatch) return;",
		"releaseDeployBusy(currentWatch);",
	} {
		if !strings.Contains(submitBody, want) {
			t.Fatalf("submitCompose missing T7-A2 guard %q", want)
		}
	}

	for _, want := range []string{
		"const deployPollDelayMs = (failures) => {",
		"Math.min(10000, 1500 * Math.pow(2, Math.min(failures, 3)))",
		"const startDeployTick = () => {",
		"const stopDeployTick = () => {",
		"clearInterval(deployTickTimer);",
		"deployProgressHide.hidden = terminal || !deployWatch?.accepted;",
		`document.addEventListener("visibilitychange"`,
	} {
		if !strings.Contains(appJS, want) {
			t.Fatalf("app.js missing T7 deploy UX token %q", want)
		}
	}
}

func TestServiceActionLocalizedActivitySummariesAndPayloadCompatibility(t *testing.T) {
	t.Parallel()
	catalog := NewReportedEngineCatalog()
	catalog.Replace(AgentEngineReport{AgentID: "agent-1", Online: true, Installed: true, Version: "27.1.1"})

	var (
		mu             sync.Mutex
		nextResult     ServiceActionResult
		nextErr        error
		recordedAction string
	)
	controller := newSchedulerTestController(t, ControllerConfig{
		UIEngineSource: catalog,
		UIApply:        AppApplyExecutorFunc(func(context.Context, App) error { return nil }),
		UIServiceAction: ServiceActionExecutorFunc(func(_ context.Context, _ App, service, action string) (ServiceActionResult, error) {
			mu.Lock()
			defer mu.Unlock()
			recordedAction = action
			if nextErr != nil {
				return ServiceActionResult{}, nextErr
			}
			res := nextResult
			if res.Service == "" {
				res.Service = service
			}
			if res.Action == "" {
				res.Action = action
			}
			return res, nil
		}),
	})
	uiDeployCompose(t, controller, "media", "agent-1", "services:\n  web:\n    image: nginx:1.27.0\n")

	seenActivityIDs := map[string]struct{}{}
	nextServiceActionActivity := func(t *testing.T, label string) ActivityRecord {
		t.Helper()
		acts, _, err := controller.asyncJobs.ListActivities(context.Background(), ActivityFilter{Kind: TaskKindServiceAction, AppID: "media"})
		if err != nil {
			t.Fatalf("%s list activities: %v", label, err)
		}
		var fresh []ActivityRecord
		for _, act := range acts {
			if _, ok := seenActivityIDs[act.ID]; !ok {
				fresh = append(fresh, act)
			}
		}
		if len(fresh) != 1 {
			t.Fatalf("%s expected 1 new service.action activity, got %d (%#v)", label, len(fresh), fresh)
		}
		seenActivityIDs[fresh[0].ID] = struct{}{}
		return fresh[0]
	}

	// 1. All four actions succeed: JSON response retains canonical English action;
	// activity summary uses localized Chinese label without raw English verbs.
	cases := []struct {
		inputAction string
		wireAction  string
		wantSummary string
	}{
		{inputAction: "start", wireAction: "start", wantSummary: "服务 web 已执行启动"},
		{inputAction: "stop", wireAction: "stop", wantSummary: "服务 web 已执行停止"},
		{inputAction: "restart", wireAction: "restart", wantSummary: "服务 web 已执行重启"},
		{inputAction: "recreate", wireAction: "recreate", wantSummary: "服务 web 已执行重建"},
	}
	for _, tc := range cases {
		mu.Lock()
		nextResult = ServiceActionResult{Accepted: true, Supported: true}
		nextErr = nil
		mu.Unlock()

		rec := httptest.NewRecorder()
		controller.ServeHTTP(rec, uiJSONRequest(http.MethodPost, "/api/apps/media/service-action", `{"service":"web","action":"`+tc.inputAction+`"}`))
		if rec.Code != http.StatusOK {
			t.Fatalf("action=%s status=%d body=%s", tc.inputAction, rec.Code, rec.Body.String())
		}
		var payload appAPIResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
			t.Fatalf("action=%s unmarshal: %v", tc.inputAction, err)
		}
		if !payload.Accepted || payload.ServiceAction == nil || !payload.ServiceAction.Accepted || !payload.ServiceAction.Supported || payload.ServiceAction.Action != tc.wireAction || payload.ServiceAction.Service != "web" {
			t.Fatalf("action=%s payload=%+v, want unchanged canonical service_action fields", tc.inputAction, payload)
		}
		mu.Lock()
		gotRecorded := recordedAction
		mu.Unlock()
		if gotRecorded != tc.wireAction {
			t.Fatalf("executor received action=%q, want %q", gotRecorded, tc.wireAction)
		}

		latest := nextServiceActionActivity(t, "action="+tc.inputAction)
		if latest.Status != ActivityStatusSucceeded || latest.Summary != tc.wantSummary {
			t.Fatalf("action=%s activity=(status=%q summary=%q), want (succeeded, %q)", tc.inputAction, latest.Status, latest.Summary, tc.wantSummary)
		}
		for _, rawVerb := range []string{"start", "stop", "restart", "recreate"} {
			if strings.Contains(strings.ToLower(latest.Summary), rawVerb) {
				t.Fatalf("action=%s summary %q leaked raw English verb %q", tc.inputAction, latest.Summary, rawVerb)
			}
		}
	}

	// 2. Execution failure: summary uses Chinese label and keeps SafeError/redaction intact.
	mu.Lock()
	nextResult = ServiceActionResult{}
	nextErr = &SafeError{Class: ErrOperationFailed, Message: "broker operation failed"}
	mu.Unlock()

	failRec := httptest.NewRecorder()
	controller.ServeHTTP(failRec, uiJSONRequest(http.MethodPost, "/api/apps/media/service-action", `{"service":"web","action":"restart"}`))
	if failRec.Code != http.StatusInternalServerError {
		t.Fatalf("failed service-action status=%d body=%s", failRec.Code, failRec.Body.String())
	}
	failAct := nextServiceActionActivity(t, "failed restart")
	if failAct.Status != ActivityStatusFailed || failAct.Summary != "服务 web 执行重启失败" {
		t.Fatalf("failed activity = %+v, want localized failure summary", failAct)
	}

	// 3. Unsupported legacy Agent: JSON payload preserves supported=false & canonical action;
	// activity summary uses Chinese label.
	mu.Lock()
	nextResult = ServiceActionResult{Accepted: false, Supported: false, UnsupportedReason: "legacy_agent"}
	nextErr = nil
	mu.Unlock()

	unsupRec := httptest.NewRecorder()
	controller.ServeHTTP(unsupRec, uiJSONRequest(http.MethodPost, "/api/apps/media/service-action", `{"service":"web","action":"recreate"}`))
	if unsupRec.Code != http.StatusOK {
		t.Fatalf("unsupported service-action status=%d body=%s", unsupRec.Code, unsupRec.Body.String())
	}
	var unsupPayload appAPIResponse
	if err := json.Unmarshal(unsupRec.Body.Bytes(), &unsupPayload); err != nil {
		t.Fatalf("unmarshal unsupported payload: %v", err)
	}
	if unsupPayload.Accepted || unsupPayload.ServiceAction == nil || unsupPayload.ServiceAction.Supported || unsupPayload.ServiceAction.Action != "recreate" || unsupPayload.ServiceAction.UnsupportedReason != "legacy_agent" {
		t.Fatalf("unsupported payload = %+v, want preserved fields", unsupPayload)
	}
	unsupAct := nextServiceActionActivity(t, "unsupported recreate")
	if unsupAct.Status != ActivityStatusSkipped || unsupAct.Summary != "目标节点暂不支持单服务重建，请升级 Agent" {
		t.Fatalf("unsupported activity = %+v, want localized unsupported summary", unsupAct)
	}

	// 4. Helper alias & fallback check.
	for _, tc := range []struct {
		raw  string
		want string
	}{
		{raw: "service-start", want: "启动"},
		{raw: "service-stop", want: "停止"},
		{raw: "service-restart", want: "重启"},
		{raw: "service-recreate", want: "重建"},
		{raw: "custom", want: "custom"},
		{raw: "", want: ""},
	} {
		if got := serviceActionLabel(tc.raw); got != tc.want {
			t.Fatalf("serviceActionLabel(%q) = %q, want %q", tc.raw, got, tc.want)
		}
	}
}

type stubTrackedDeploySupervisor struct {
	mu          sync.Mutex
	startPhase  string
	startLogs   string
	statusPhase string
	statusLogs  string
	cancelCalls int
}

func (s *stubTrackedDeploySupervisor) StartDeploy(_ context.Context, app App) (DeployProgress, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return DeployProgress{
		AppID:   app.ID,
		Phase:   s.startPhase,
		Message: deployPhaseMessage(s.startPhase),
		Logs:    s.startLogs,
	}, nil
}

func (s *stubTrackedDeploySupervisor) DeployStatus(_ context.Context, app App) (DeployProgress, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return DeployProgress{
		AppID:   app.ID,
		Phase:   s.statusPhase,
		Message: deployPhaseMessage(s.statusPhase),
		Logs:    s.statusLogs,
	}, nil
}

func (s *stubTrackedDeploySupervisor) CancelDeploy(context.Context, App) error {
	s.mu.Lock()
	s.cancelCalls++
	s.statusPhase = deployPhaseCancelled
	s.mu.Unlock()
	return nil
}

func TestUnifiedDeployTaskCenterObserverLogTailAndCancel(t *testing.T) {
	deployTaskPollMu.Lock()
	prevInterval := deployTaskPollInterval
	deployTaskPollInterval = 15 * time.Millisecond
	deployTaskPollMu.Unlock()
	t.Cleanup(func() {
		deployTaskPollMu.Lock()
		deployTaskPollInterval = prevInterval
		deployTaskPollMu.Unlock()
	})

	catalog := NewReportedEngineCatalog()
	catalog.Replace(AgentEngineReport{AgentID: "agent-1", Online: true, Installed: true, Version: "27.1.1"})
	deployStub := &stubTrackedDeploySupervisor{
		startPhase:  deployPhasePulling,
		startLogs:   "web Pulling\nTOKEN=secret-tok-123\n",
		statusPhase: deployPhaseStarting,
		statusLogs:  "web Pulled\nContainer web Starting\n",
	}
	appState := &failingAppStateStore{}
	controller := newSchedulerTestController(t, ControllerConfig{
		UIEngineSource: catalog,
		UIApply:        AppApplyExecutorFunc(func(context.Context, App) error { return nil }),
		UIDeploy:       deployStub,
		UIAppState:     appState,
	})

	// 1. Start deploy -> returns cancelable task with redacted log_tail; background observer updates & finishes without client poll.
	startRec := httptest.NewRecorder()
	controller.ServeHTTP(startRec, uiJSONRequest(http.MethodPost, "/api/deploy-jobs", `{"id":"demo","agent_id":"agent-1","compose":"services:\n  web:\n    image: nginx:1.27\n"}`))
	if startRec.Code != http.StatusOK {
		t.Fatalf("deploy start status=%d body=%s", startRec.Code, startRec.Body.String())
	}
	var startPayload appAPIResponse
	if err := json.Unmarshal(startRec.Body.Bytes(), &startPayload); err != nil || startPayload.Task == nil {
		t.Fatalf("missing deploy task: %s", startRec.Body.String())
	}
	if !startPayload.Task.Cancelable {
		t.Fatalf("deploy task should be cancelable: %+v", startPayload.Task)
	}
	if strings.Contains(startPayload.Task.LogTail, "secret-tok-123") {
		t.Fatalf("deploy task log_tail leaked secret: %q", startPayload.Task.LogTail)
	}

	// Wait for background observer to pick up starting stage + updated log_tail.
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		res, found, _ := controller.asyncJobs.GetTask(context.Background(), startPayload.Task.ID)
		if found && res.Record.Stage == deployPhaseStarting && strings.Contains(res.Record.LogTail, "Container web Starting") {
			break
		}
		time.Sleep(15 * time.Millisecond)
	}
	resMid, foundMid, _ := controller.asyncJobs.GetTask(context.Background(), startPayload.Task.ID)
	if !foundMid || resMid.Record.Stage != deployPhaseStarting || !strings.Contains(resMid.Record.LogTail, "Container web Starting") {
		t.Fatalf("observer did not update deploy task: %+v found=%v", resMid.Record, foundMid)
	}

	// Transition supervisor to succeeded -> background observer finalizes app & task without any /api/deploy-jobs status call.
	deployStub.mu.Lock()
	deployStub.statusPhase = deployPhaseSucceeded
	deployStub.statusLogs = "web Pulled\nContainer web Started\n"
	deployStub.mu.Unlock()

	deadline = time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		res, found, _ := controller.asyncJobs.GetTask(context.Background(), startPayload.Task.ID)
		if found && res.Record.Status == ActivityStatusSucceeded {
			break
		}
		time.Sleep(15 * time.Millisecond)
	}
	resDone, foundDone, _ := controller.asyncJobs.GetTask(context.Background(), startPayload.Task.ID)
	if !foundDone || resDone.Record.Status != ActivityStatusSucceeded || !strings.Contains(resDone.Record.LogTail, "Container web Started") {
		t.Fatalf("observer did not finalize deploy task: %+v found=%v", resDone.Record, foundDone)
	}
	if _, ok := controller.appByID("demo"); !ok {
		t.Fatal("background deploy observer did not persist deployed app")
	}

	// 2. Start a second deploy and cancel it via unified POST /api/tasks/{id}/cancel!
	deployStub.mu.Lock()
	deployStub.startPhase = deployPhasePulling
	deployStub.statusPhase = deployPhasePulling
	deployStub.mu.Unlock()
	startRec2 := httptest.NewRecorder()
	controller.ServeHTTP(startRec2, uiJSONRequest(http.MethodPost, "/api/deploy-jobs", `{"id":"demo2","agent_id":"agent-1","compose":"services:\n  web:\n    image: nginx:1.27\n"}`))
	var startPayload2 appAPIResponse
	if err := json.Unmarshal(startRec2.Body.Bytes(), &startPayload2); err != nil || startPayload2.Task == nil {
		t.Fatalf("second deploy task missing: %s", startRec2.Body.String())
	}

	cancelRec := httptest.NewRecorder()
	controller.ServeHTTP(cancelRec, uiJSONRequest(http.MethodPost, "/api/tasks/"+startPayload2.Task.ID+"/cancel", `{}`))
	if cancelRec.Code != http.StatusOK {
		t.Fatalf("cancel deploy task status=%d body=%s", cancelRec.Code, cancelRec.Body.String())
	}
	deadline = time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		deployStub.mu.Lock()
		calls := deployStub.cancelCalls
		deployStub.mu.Unlock()
		res, found, _ := controller.asyncJobs.GetTask(context.Background(), startPayload2.Task.ID)
		if calls > 0 && found && res.Record.Status == ActivityStatusCanceled && !controller.isAppBusy("demo2") {
			break
		}
		time.Sleep(15 * time.Millisecond)
	}
	deployStub.mu.Lock()
	cancelCalls := deployStub.cancelCalls
	deployStub.mu.Unlock()
	resCanceled, _, _ := controller.asyncJobs.GetTask(context.Background(), startPayload2.Task.ID)
	if cancelCalls == 0 || resCanceled.Record.Status != ActivityStatusCanceled || controller.isAppBusy("demo2") {
		t.Fatalf("task cancel did not forward to uiDeploy: calls=%d status=%s busy=%v", cancelCalls, resCanceled.Record.Status, controller.isAppBusy("demo2"))
	}
}

func TestWatchPendingDeployTimeoutAndCancelTaskIsolation(t *testing.T) {
	deployTaskPollMu.Lock()
	prevInterval := deployTaskPollInterval
	prevTimeout := deployTaskWatchTimeout
	deployTaskPollInterval = 15 * time.Millisecond
	deployTaskWatchTimeout = 70 * time.Millisecond
	deployTaskPollMu.Unlock()
	t.Cleanup(func() {
		deployTaskPollMu.Lock()
		deployTaskPollInterval = prevInterval
		deployTaskWatchTimeout = prevTimeout
		deployTaskPollMu.Unlock()
	})

	catalog := NewReportedEngineCatalog()
	catalog.Replace(AgentEngineReport{AgentID: "agent-1", Online: true, Installed: true, Version: "27.1.1"})
	deployStub := &stubTrackedDeploySupervisor{
		startPhase:  deployPhasePulling,
		startLogs:   "web Pulling\n",
		statusPhase: deployPhasePulling,
		statusLogs:  "web Pulling\n",
	}
	controller := newSchedulerTestController(t, ControllerConfig{
		UIEngineSource: catalog,
		UIApply:        AppApplyExecutorFunc(func(context.Context, App) error { return nil }),
		UIDeploy:       deployStub,
		UIAppState:     &failingAppStateStore{},
	})

	// 1. Stuck deploy must time out, clear pendingDeploys/busy lock, and fail the task.
	startRec := httptest.NewRecorder()
	controller.ServeHTTP(startRec, uiJSONRequest(http.MethodPost, "/api/deploy-jobs", `{"id":"stuck-app","agent_id":"agent-1","compose":"services:\n  web:\n    image: nginx:1.27\n"}`))
	if startRec.Code != http.StatusOK {
		t.Fatalf("deploy start status=%d body=%s", startRec.Code, startRec.Body.String())
	}
	var startPayload appAPIResponse
	if err := json.Unmarshal(startRec.Body.Bytes(), &startPayload); err != nil || startPayload.Task == nil {
		t.Fatalf("missing deploy task: %s", startRec.Body.String())
	}

	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		res, found, _ := controller.asyncJobs.GetTask(context.Background(), startPayload.Task.ID)
		if found && res.Record.Status == ActivityStatusFailed && !controller.isAppBusy("stuck-app") {
			break
		}
		time.Sleep(15 * time.Millisecond)
	}
	resTimedOut, foundTimedOut, _ := controller.asyncJobs.GetTask(context.Background(), startPayload.Task.ID)
	if !foundTimedOut || resTimedOut.Record.Status != ActivityStatusFailed || controller.isAppBusy("stuck-app") {
		t.Fatalf("watchPendingDeployAsync did not clean up on timeout: found=%v status=%s busy=%v", foundTimedOut, resTimedOut.Record.Status, controller.isAppBusy("stuck-app"))
	}
	if !strings.Contains(resTimedOut.Record.Error, "超时") {
		t.Fatalf("expected timeout error message, got %q", resTimedOut.Record.Error)
	}

	// 2. Stale task cancel callback must not clear a newer deploy for the same app.
	deployTaskPollMu.Lock()
	deployTaskWatchTimeout = 5 * time.Second
	deployTaskPollMu.Unlock()

	rec1 := httptest.NewRecorder()
	controller.ServeHTTP(rec1, uiJSONRequest(http.MethodPost, "/api/deploy-jobs", `{"id":"iso-app","agent_id":"agent-1","compose":"services:\n  web:\n    image: nginx:1.27\n"}`))
	var p1 appAPIResponse
	if err := json.Unmarshal(rec1.Body.Bytes(), &p1); err != nil || p1.Task == nil {
		t.Fatalf("first iso-app deploy failed: %s", rec1.Body.String())
	}
	// Replace pending deploy with a newer task ID (simulating task 1 superseded while its cancelFn is invoked late).
	controller.mu.Lock()
	controller.pendingDeployTasks["iso-app"] = "task-newer-deploy"
	controller.mu.Unlock()

	cancelRec := httptest.NewRecorder()
	controller.ServeHTTP(cancelRec, uiJSONRequest(http.MethodPost, "/api/tasks/"+p1.Task.ID+"/cancel", `{}`))
	if cancelRec.Code != http.StatusOK {
		t.Fatalf("cancel stale deploy status=%d body=%s", cancelRec.Code, cancelRec.Body.String())
	}
	deadline = time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		res, found, _ := controller.asyncJobs.GetTask(context.Background(), p1.Task.ID)
		if found && res.Record.Status == ActivityStatusCanceled {
			break
		}
		time.Sleep(15 * time.Millisecond)
	}
	controller.mu.Lock()
	stillNewer := controller.pendingDeployTasks["iso-app"] == "task-newer-deploy"
	_, hasPending := controller.pendingDeploys["iso-app"]
	controller.mu.Unlock()
	if !stillNewer || !hasPending {
		t.Fatalf("stale cancelFn clobbered newer deploy: stillNewer=%v hasPending=%v", stillNewer, hasPending)
	}
	controller.clearPendingDeploy("iso-app")

	// 3. Backend Compose preview redaction covers DB_PASSWD, POSTGRES_PASSWORD, and API_KEY.
	preview := sanitizeBoundedComposePreview("services:\n  db:\n    environment:\n      - POSTGRES_PASSWORD=topsecret\n      - DB_PASSWD=passwdsecret\n      API_KEY: apikeysecret\n", MaxBackupComposePreviewBytes)
	for _, secret := range []string{"topsecret", "passwdsecret", "apikeysecret"} {
		if strings.Contains(preview, secret) {
			t.Fatalf("sanitizeBoundedComposePreview leaked %q in %q", secret, preview)
		}
	}
}
