package dockerapp

import (
	"context"
	"encoding/json"
	"errors"
	pluginsdk "github.com/sakullla/nginx-reverse-emby/plugin-sdk/go"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestPreviewRetriesOnlyTransientNodeChecks(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name    string
		failure error
		want    int
		reason  string
	}{
		{"recovered", errors.New("task stream closed"), 2, ""},
		{"denied", errors.New("permission denied"), 1, "check_unavailable"},
		{"unsupported", errors.New("unknown action"), 1, "legacy_agent"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			count := 0
			runtime := newHostCapabilityRuntime(hostCallFunc(func(ctx context.Context, call pluginsdk.HostRuntimeCall, target any) error {
				count++
				if deadline, ok := ctx.Deadline(); !ok || time.Until(deadline) <= 5*time.Second {
					t.Fatal("short node check budget")
				}
				req := decodePluginCallRequest(t, call)
				if decodePluginCallInner(t, req)["action"] != "config-check" {
					t.Fatal("preview attempted a write")
				}
				if count == 1 {
					return tc.failure
				}
				return copyHostResult(ComposeEngineCheckResult{Supported: true, Valid: true}, target)
			}))
			ctrl := newTestUIController(t, ControllerConfig{UIComposeConfigCheck: runtime})
			rec := httptest.NewRecorder()
			ctrl.ServeHTTP(rec, newJSONUIRequest(t, http.MethodPost, "/api/apps/preview", map[string]any{"id": "demo", "agent_id": "agent-1", "compose": "services: {demo: {image: nginx}}"}))
			var v appAPIResponse
			if json.Unmarshal(rec.Body.Bytes(), &v) != nil || count != tc.want || v.ComposeEngineCheck == nil || v.ComposeEngineCheck.UnsupportedReason != tc.reason || v.ComposeEngineCheck.Supported != (tc.reason == "") {
				t.Fatalf("count=%d body=%s", count, rec.Body.String())
			}
		})
	}
}

func TestComposeLintAndOneClickFixPreservesAdvancedFields(t *testing.T) {
	t.Parallel()

	compose := `services:
  app:
    image: ghcr.io/example/demo:latest
    privileged: true
    volumes:
      - /var/run/docker.sock:/var/run/docker.sock
      - ./data:/data
    environment:
      DB_PASSWORD: super-secret-password
      TZ: Asia/Shanghai
    networks:
      - backend
    labels:
      com.example.keep: "yes"
    depends_on:
      - db
    logging:
      driver: json-file
  db:
    image: postgres:16
    restart: unless-stopped
    mem_limit: 512m
    healthcheck:
      test: ["CMD", "pg_isready"]
networks:
  backend:
    driver: bridge
`

	findings := LintComposeDocument(compose, "")
	codes := map[string]bool{}
	for _, f := range findings {
		codes[f.Code] = true
		if strings.Contains(f.Message, "super-secret-password") {
			t.Fatalf("lint finding leaked plaintext secret: %#v", f)
		}
	}
	for _, want := range []string{
		LintCodePrivilegedMode,
		LintCodeSensitiveHostMount,
		LintCodePlaintextSecretEnv,
		LintCodeMissingRestartPolicy,
		LintCodeFloatingImageTag,
		LintCodeMissingHealthcheck,
		LintCodeMissingMemoryLimit,
	} {
		if !codes[want] {
			t.Errorf("missing expected lint rule %q; got %v", want, codes)
		}
	}

	// Apply one-click fix for both plaintext secret extraction and missing restart.
	ctrl := newTestUIController(t, ControllerConfig{
		UIComposeConfigCheck: ComposeConfigCheckerFunc(func(_ context.Context, _, _, _ string) (ComposeEngineCheckResult, error) {
			return ComposeEngineCheckResult{Supported: true, Valid: true}, nil
		}),
	})
	rec := httptest.NewRecorder()
	ctrl.ServeHTTP(rec, newJSONUIRequest(t, http.MethodPost, "/api/compose/lint-fix", map[string]any{
		"compose": compose,
		"env":     "EXISTING=1\n",
		"action":  LintFixAll,
	}))
	if rec.Code != http.StatusOK {
		t.Fatalf("POST /api/compose/lint-fix status=%d body=%s", rec.Code, rec.Body.String())
	}
	var resp appAPIResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if resp.LintFix == nil || resp.LintFix.AppliedCount < 2 {
		t.Fatalf("expected >= 2 fixes applied, got %#v", resp.LintFix)
	}
	fixedCompose := resp.LintFix.Compose
	fixedEnv := resp.LintFix.Env
	if strings.Contains(fixedCompose, "super-secret-password") {
		t.Fatalf("fixed compose still contains plaintext secret: %s", fixedCompose)
	}
	if !strings.Contains(fixedCompose, "${DB_PASSWORD}") || !strings.Contains(fixedCompose, "restart: unless-stopped") {
		t.Fatalf("expected ${DB_PASSWORD} and restart policy in fixed compose:\n%s", fixedCompose)
	}
	if !strings.Contains(fixedEnv, "DB_PASSWORD=super-secret-password") || !strings.Contains(fixedEnv, "EXISTING=1") {
		t.Fatalf("expected DB_PASSWORD extracted into .env while preserving EXISTING:\n%s", fixedEnv)
	}
	// Verify unrelated advanced fields were preserved losslessly.
	for _, keep := range []string{"networks:", "backend", "com.example.keep", "depends_on:", "logging:", "json-file"} {
		if !strings.Contains(fixedCompose, keep) {
			t.Fatalf("fixed compose dropped advanced field %q:\n%s", keep, fixedCompose)
		}
	}

	// Verify POST /api/apps/preview includes lint_findings and compose_engine_check.
	prevRec := httptest.NewRecorder()
	ctrl.ServeHTTP(prevRec, newJSONUIRequest(t, http.MethodPost, "/api/apps/preview", map[string]any{
		"id":       "demo",
		"agent_id": "agent-1",
		"compose":  fixedCompose,
		"env":      fixedEnv,
	}))
	if prevRec.Code != http.StatusOK {
		t.Fatalf("preview status=%d body=%s", prevRec.Code, prevRec.Body.String())
	}
	var prevResp appAPIResponse
	if err := json.Unmarshal(prevRec.Body.Bytes(), &prevResp); err != nil {
		t.Fatal(err)
	}
	if prevResp.ComposeEngineCheck == nil || !prevResp.ComposeEngineCheck.Supported || !prevResp.ComposeEngineCheck.Valid {
		t.Fatalf("expected valid compose_engine_check in preview, got %#v", prevResp.ComposeEngineCheck)
	}
	for _, f := range prevResp.LintFindings {
		if f.Code == LintCodePlaintextSecretEnv || f.Code == LintCodeMissingRestartPolicy {
			t.Fatalf("fixed rule %q still reported after lint-fix: %#v", f.Code, f)
		}
	}
}

func TestQuickConfigMasksSecretsAndPreservesAST(t *testing.T) {
	t.Parallel()

	compose := `services:
  web:
    image: nginx:1.26
    ports:
      - "8080:80"
    restart: on-failure
    environment:
      APP_MODE: production
      API_SECRET: ${API_SECRET}
    networks:
      - front
    labels:
      traefik.enable: "true"
    depends_on:
      - cache
  cache:
    image: redis:7.2
networks:
  front: {}
`
	env := "API_SECRET=top-secret-token-xyz\nKEEP_ME=hello\n"
	app := App{
		ID:         "site",
		AgentID:    "agent-1",
		Generation: "gen-1",
		Compose:    compose,
		Env:        env,
	}
	ctrl := newTestUIControllerWithApps(t, []App{app}, ControllerConfig{})

	// GET quick-config must mask sensitive env values.
	getRec := httptest.NewRecorder()
	ctrl.ServeHTTP(getRec, newAuthorizedUIRequest(http.MethodGet, "/api/apps/site/quick-config", nil))
	if getRec.Code != http.StatusOK {
		t.Fatalf("GET quick-config status=%d body=%s", getRec.Code, getRec.Body.String())
	}
	if strings.Contains(getRec.Body.String(), "top-secret-token-xyz") {
		t.Fatalf("GET quick-config leaked sensitive .env value: %s", getRec.Body.String())
	}
	var getResp appAPIResponse
	if err := json.Unmarshal(getRec.Body.Bytes(), &getResp); err != nil {
		t.Fatal(err)
	}
	if getResp.QuickConfig == nil || !getResp.QuickConfig.Supported || len(getResp.QuickConfig.Services) != 2 {
		t.Fatalf("unexpected quick-config snapshot: %#v", getResp.QuickConfig)
	}

	// POST apply-draft updates image, ports, restart, cpus, memory_limit while preserving networks/labels/depends_on and masked secret.
	newImage := "nginx:1.27"
	newPorts := []string{"9090:80"}
	newRestart := "unless-stopped"
	newCPUs := "1.5"
	newMem := "512m"
	newEnv := []QuickConfigEnvEntry{
		{Key: "APP_MODE", Value: "staging"},
		{Key: "API_SECRET", Sensitive: true, InEnvFile: true, KeepValue: true},
		{Key: "NEW_TOKEN", Value: "fresh-secret-456", Sensitive: true},
	}
	postRec := httptest.NewRecorder()
	ctrl.ServeHTTP(postRec, newJSONUIRequest(t, http.MethodPost, "/api/apps/site/quick-config/apply-draft", QuickConfigApplyRequest{
		Services: []QuickConfigServicePatch{{
			Name:        "web",
			Image:       &newImage,
			Ports:       &newPorts,
			Restart:     &newRestart,
			CPUs:        &newCPUs,
			MemoryLimit: &newMem,
			Environment: &newEnv,
		}},
	}))
	if postRec.Code != http.StatusOK {
		t.Fatalf("POST quick-config apply-draft status=%d body=%s", postRec.Code, postRec.Body.String())
	}
	var postResp appAPIResponse
	if err := json.Unmarshal(postRec.Body.Bytes(), &postResp); err != nil {
		t.Fatal(err)
	}
	if postResp.LintFix == nil {
		t.Fatalf("missing draft result in response: %#v", postResp)
	}
	draftCompose := postResp.LintFix.Compose
	draftEnv := postResp.LintFix.Env
	for _, want := range []string{"nginx:1.27", "9090:80", "unless-stopped", "1.5", "512m", "staging", "${NEW_TOKEN}", "traefik.enable", "depends_on:", "networks:", "front"} {
		if !strings.Contains(draftCompose, want) {
			t.Fatalf("draft compose missing %q:\n%s", want, draftCompose)
		}
	}
	if strings.Contains(draftCompose, "fresh-secret-456") {
		t.Fatalf("sensitive env leaked into compose.yaml:\n%s", draftCompose)
	}
	if !strings.Contains(draftEnv, "API_SECRET=top-secret-token-xyz") || !strings.Contains(draftEnv, "NEW_TOKEN=fresh-secret-456") || !strings.Contains(draftEnv, "KEEP_ME=hello") {
		t.Fatalf("draft .env missing expected entries:\n%s", draftEnv)
	}

	// Complex YAML merge keys fail cleanly with 409 instead of corrupting YAML.
	mergeYAML := "x-common: &common\n  restart: always\nservices:\n  web:\n    <<: *common\n    image: nginx:1.27\n"
	if _, _, err := ApplyQuickConfigDraft(mergeYAML, "", []QuickConfigServicePatch{{Name: "web", Image: &newImage}}); err != ErrComposeComplexYAML {
		t.Fatalf("expected ErrComposeComplexYAML for merge key service, got %v", err)
	}
}

func TestQuickConfigPreservesAliasedEnvBindingsSharedDotEnvAndRejectsSubnodeAliases(t *testing.T) {
	t.Parallel()

	t.Run("preserves-custom-env-ref-name-on-keep-value", func(t *testing.T) {
		t.Parallel()
		compose := `services:
  api:
    image: app:1.0
    environment:
      DATABASE_URL: ${MY_DB_URL}
      LOG_LEVEL: info
`
		env := "MY_DB_URL=postgres://user:pass@db/app\n"
		patchEnv := []QuickConfigEnvEntry{
			{Key: "DATABASE_URL", InEnvFile: true, KeepValue: true, Value: ""},
			{Key: "LOG_LEVEL", Value: "debug"},
		}
		nextCompose, nextEnv, err := ApplyQuickConfigDraft(compose, env, []QuickConfigServicePatch{{
			Name:        "api",
			Environment: &patchEnv,
		}})
		if err != nil {
			t.Fatalf("ApplyQuickConfigDraft failed: %v", err)
		}
		if !strings.Contains(nextCompose, "DATABASE_URL: ${MY_DB_URL}") {
			t.Fatalf("expected DATABASE_URL: ${MY_DB_URL} preserved, got:\n%s", nextCompose)
		}
		if strings.Contains(nextCompose, "${DATABASE_URL}") {
			t.Fatalf("unexpectedly rewrote aliased ref to ${DATABASE_URL}:\n%s", nextCompose)
		}
		if !strings.Contains(nextEnv, "MY_DB_URL=postgres://user:pass@db/app") {
			t.Fatalf("expected MY_DB_URL preserved in .env, got:\n%s", nextEnv)
		}
	})

	t.Run("deleting-shared-env-keeps-dotenv-entry-while-other-service-references-it", func(t *testing.T) {
		t.Parallel()
		compose := `services:
  api:
    image: app:1.0
    environment:
      SHARED_SECRET: ${SHARED_SECRET}
      BARE_KEY: ${BARE_KEY}
      ONLY_API: ${ONLY_API}
  worker:
    image: app:1.0
    environment:
      - SHARED_SECRET=${SHARED_SECRET}
      - BARE_KEY
`
		env := "SHARED_SECRET=s1\nBARE_KEY=b1\nONLY_API=o1\n"
		apiEnv := []QuickConfigEnvEntry{
			{Key: "SHARED_SECRET", Delete: true},
			{Key: "BARE_KEY", Delete: true},
			{Key: "ONLY_API", Delete: true},
		}
		nextCompose, nextEnv, err := ApplyQuickConfigDraft(compose, env, []QuickConfigServicePatch{{
			Name:        "api",
			Environment: &apiEnv,
		}})
		if err != nil {
			t.Fatalf("ApplyQuickConfigDraft failed: %v", err)
		}
		if !strings.Contains(nextEnv, "SHARED_SECRET=s1") {
			t.Fatalf("deleting SHARED_SECRET from api removed shared key still used by worker:\n%s", nextEnv)
		}
		if !strings.Contains(nextEnv, "BARE_KEY=b1") {
			t.Fatalf("deleting BARE_KEY from api removed bare pass-through key still used by worker:\n%s", nextEnv)
		}
		if strings.Contains(nextEnv, "ONLY_API=") {
			t.Fatalf("unreferenced ONLY_API should have been removed from .env:\n%s", nextEnv)
		}
		if !strings.Contains(nextCompose, "SHARED_SECRET=${SHARED_SECRET}") {
			t.Fatalf("worker env was unexpectedly modified:\n%s", nextCompose)
		}
	})

	t.Run("rejects-subnode-yaml-aliases-without-mutating-shared-anchors", func(t *testing.T) {
		t.Parallel()
		cpus := "2.0"
		mem := "1g"
		ports := []string{"8081:80"}
		envs := []QuickConfigEnvEntry{{Key: "FOO", Value: "bar"}}

		deployAliasYAML := `x-deploy: &shared_deploy
  resources:
    limits:
      cpus: "0.5"
      memory: 256m
services:
  api:
    image: app:1.0
    deploy: *shared_deploy
  worker:
    image: app:1.0
    deploy: *shared_deploy
`
		if _, _, err := ApplyQuickConfigDraft(deployAliasYAML, "", []QuickConfigServicePatch{{Name: "api", CPUs: &cpus}}); err != ErrComposeComplexYAML {
			t.Fatalf("expected ErrComposeComplexYAML for aliased deploy on CPUs patch, got %v", err)
		}
		if _, _, err := ApplyQuickConfigDraft(deployAliasYAML, "", []QuickConfigServicePatch{{Name: "api", MemoryLimit: &mem}}); err != ErrComposeComplexYAML {
			t.Fatalf("expected ErrComposeComplexYAML for aliased deploy on MemoryLimit patch, got %v", err)
		}

		limitsAliasYAML := `x-limits: &shared_limits
  cpus: "0.5"
  memory: 256m
services:
  api:
    image: app:1.0
    deploy:
      resources:
        limits: *shared_limits
`
		if _, _, err := ApplyQuickConfigDraft(limitsAliasYAML, "", []QuickConfigServicePatch{{Name: "api", MemoryLimit: &mem}}); err != ErrComposeComplexYAML {
			t.Fatalf("expected ErrComposeComplexYAML for aliased deploy.resources.limits, got %v", err)
		}

		envAliasYAML := `x-env: &shared_env
  A: "1"
services:
  api:
    image: app:1.0
    environment: *shared_env
`
		if _, _, err := ApplyQuickConfigDraft(envAliasYAML, "", []QuickConfigServicePatch{{Name: "api", Environment: &envs}}); err != ErrComposeComplexYAML {
			t.Fatalf("expected ErrComposeComplexYAML for aliased environment, got %v", err)
		}

		portsAliasYAML := `x-ports: &shared_ports
  - "8080:80"
services:
  api:
    image: app:1.0
    ports: *shared_ports
`
		if _, _, err := ApplyQuickConfigDraft(portsAliasYAML, "", []QuickConfigServicePatch{{Name: "api", Ports: &ports}}); err != ErrComposeComplexYAML {
			t.Fatalf("expected ErrComposeComplexYAML for aliased ports, got %v", err)
		}
	})
}
