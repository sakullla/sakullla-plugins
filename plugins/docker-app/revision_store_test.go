package dockerapp

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRevisionStoreZeroPlaintextAndBoundedRetention(t *testing.T) {
	t.Parallel()

	backend := &memoryRevisionSnapshotStore{}
	store := newPersistedRevisionStore(backend)
	ctx := context.Background()

	// Write 25 revisions for one app -> retains newest 20 and stores ZERO .env plaintext.
	for i := 1; i <= 25; i++ {
		compose := fmt.Sprintf("services:\n  web:\n    image: nginx:1.%d\n", i)
		env := fmt.Sprintf("DB_PASSWORD=ultra-secret-pw-%d\nAPP_PORT=8080\n", i)
		if _, err := store.Record(ctx, "blog", compose, env, "admin", RevisionSourceEdit, fmt.Sprintf("edit %d", i)); err != nil {
			t.Fatalf("Record %d failed: %v", i, err)
		}
	}

	items, err := store.List(ctx, "blog")
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != MaxAppRevisionsPerApp {
		t.Fatalf("len(revisions) = %d, want %d", len(items), MaxAppRevisionsPerApp)
	}
	if items[0].Version != 25 || items[len(items)-1].Version != 6 {
		t.Fatalf("unexpected version range: newest=%d oldest=%d", items[0].Version, items[len(items)-1].Version)
	}

	// Inspect raw persisted KV JSON to verify ZERO .env plaintext values exist.
	raw, err := json.Marshal(backend.data)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), "ultra-secret-pw") {
		t.Fatalf("revision store KV snapshot leaked plaintext .env password: %s", string(raw))
	}
	if len(items[0].EnvKeys) != 2 || items[0].EnvKeys[0] != "APP_PORT" || items[0].EnvKeys[1] != "DB_PASSWORD" || items[0].EnvSHA256 == "" {
		t.Fatalf("expected env_keys and env_sha256 metadata, got %#v", items[0])
	}
}

func TestAppRevisionHistoryListAndRollbackEndpoint(t *testing.T) {
	t.Parallel()

	ctrl := newTestUIController(t, ControllerConfig{})
	envSecret := "DB_PASS=keep-this-secret-value\n"

	// Deploy 3 consecutive versions of the same app via POST /api/apps.
	for i := 1; i <= 3; i++ {
		compose := fmt.Sprintf("services:\n  web:\n    image: nginx:1.2%d\n    environment:\n      DB_PASS: ${DB_PASS:?missing}\n", i)
		rec := httptest.NewRecorder()
		ctrl.ServeHTTP(rec, newJSONUIRequest(t, http.MethodPost, "/api/apps", map[string]any{
			"id":       "blog",
			"agent_id": "agent-1",
			"compose":  compose,
			"env":      envSecret,
		}))
		if rec.Code != http.StatusOK {
			t.Fatalf("deploy #%d status=%d body=%s", i, rec.Code, rec.Body.String())
		}
	}

	// GET /api/apps/blog/revisions returns 3 revisions with zero .env plaintext.
	listRec := httptest.NewRecorder()
	ctrl.ServeHTTP(listRec, newAuthorizedUIRequest(http.MethodGet, "/api/apps/blog/revisions", nil))
	if listRec.Code != http.StatusOK {
		t.Fatalf("GET revisions status=%d body=%s", listRec.Code, listRec.Body.String())
	}
	if strings.Contains(listRec.Body.String(), "keep-this-secret-value") {
		t.Fatalf("GET revisions leaked .env secret: %s", listRec.Body.String())
	}
	var listResp appAPIResponse
	if err := json.Unmarshal(listRec.Body.Bytes(), &listResp); err != nil {
		t.Fatal(err)
	}
	if len(listResp.Revisions) != 3 || listResp.Revisions[0].Version != 3 || listResp.Revisions[2].Version != 1 {
		t.Fatalf("unexpected revisions: %#v", listResp.Revisions)
	}

	// Rollback to version 1 reusing existing .env.
	rbRec := httptest.NewRecorder()
	ctrl.ServeHTTP(rbRec, newJSONUIRequest(t, http.MethodPost, "/api/apps/blog/revisions/rollback", map[string]any{
		"version": 1,
	}))
	if rbRec.Code != http.StatusOK {
		t.Fatalf("POST rollback status=%d body=%s", rbRec.Code, rbRec.Body.String())
	}
	rolledApp, ok := ctrl.appByID("blog")
	if !ok || !strings.Contains(rolledApp.Compose, "nginx:1.21") || !strings.Contains(rolledApp.Env, "keep-this-secret-value") {
		t.Fatalf("rollback did not restore v1 compose while keeping .env: %#v", rolledApp)
	}

	// Verify a 4th revision with source="rollback" was recorded.
	afterList, err := ctrl.revisionStore.List(context.Background(), "blog")
	if err != nil || len(afterList) != 4 || afterList[0].Source != RevisionSourceRollback {
		t.Fatalf("expected 4th rollback revision, got %#v (err=%v)", afterList, err)
	}

	// Rollback fails with 400 when required ${DB_PASS:?missing} is cleared via keep_env=false.
	keepFalse := false
	missingRec := httptest.NewRecorder()
	ctrl.ServeHTTP(missingRec, newJSONUIRequest(t, http.MethodPost, "/api/apps/blog/revisions/rollback", map[string]any{
		"version":  1,
		"keep_env": keepFalse,
		"env":      "",
	}))
	if missingRec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 when required env missing on rollback, got %d body=%s", missingRec.Code, missingRec.Body.String())
	}
}

func TestAppRevisionRollbackPreservesRuleRefAndHighRiskConfirm(t *testing.T) {
	t.Parallel()

	v1HighRisk := "services:\n  web:\n    image: nginx:1.25\n    privileged: true\n"
	v2LowRisk := "services:\n  web:\n    image: nginx:1.26\n"
	v3Current := "services:\n  web:\n    image: nginx:1.27\n"

	_, initialApp, err := ParseComposeDocument(v3Current, "edge", "gen-1", "http-rule-42")
	if err != nil {
		t.Fatal(err)
	}
	initialApp.AgentID = "agent-1"
	revBackend := &memoryRevisionSnapshotStore{}
	ctrl := newTestUIControllerWithApps(t, []App{initialApp}, ControllerConfig{
		UIRevisionState: revBackend,
	})
	ctx := context.Background()
	if err := ctrl.upsertApp(ctx, initialApp); err != nil {
		t.Fatal(err)
	}
	if _, err := ctrl.revisionStore.Record(ctx, "edge", v1HighRisk, "", "admin", RevisionSourceDeploy, "v1 high risk"); err != nil {
		t.Fatal(err)
	}
	if _, err := ctrl.revisionStore.Record(ctx, "edge", v2LowRisk, "", "admin", RevisionSourceEdit, "v2 low risk"); err != nil {
		t.Fatal(err)
	}
	if _, err := ctrl.revisionStore.Record(ctx, "edge", v3Current, "", "admin", RevisionSourceEdit, "v3 current"); err != nil {
		t.Fatal(err)
	}

	// 1. Rollback to low-risk v2 must succeed and preserve RuleRef.
	lowRec := httptest.NewRecorder()
	ctrl.ServeHTTP(lowRec, newJSONUIRequest(t, http.MethodPost, "/api/apps/edge/revisions/rollback", map[string]any{
		"version": 2,
	}))
	if lowRec.Code != http.StatusOK {
		t.Fatalf("low-risk rollback status=%d body=%s", lowRec.Code, lowRec.Body.String())
	}
	afterLow, ok := ctrl.appByID("edge")
	if !ok || afterLow.RuleRef != "http-rule-42" || !strings.Contains(afterLow.Compose, "nginx:1.26") {
		t.Fatalf("low-risk rollback dropped RuleRef or compose: %#v", afterLow)
	}

	// 2. Rollback to high-risk v1 without confirm must return 400 with preview digest.
	denyRec := httptest.NewRecorder()
	ctrl.ServeHTTP(denyRec, newJSONUIRequest(t, http.MethodPost, "/api/apps/edge/revisions/rollback", map[string]any{
		"version": 1,
	}))
	if denyRec.Code != http.StatusBadRequest {
		t.Fatalf("unconfirmed high-risk rollback status=%d body=%s", denyRec.Code, denyRec.Body.String())
	}
	var denyResp appAPIResponse
	if err := json.Unmarshal(denyRec.Body.Bytes(), &denyResp); err != nil {
		t.Fatal(err)
	}
	if denyResp.Preview == nil || denyResp.Preview.Digest == "" {
		t.Fatalf("expected preview digest on 409, got %#v", denyResp)
	}

	// 3. Submitting returned preview digest must succeed and preserve RuleRef.
	confirmRec := httptest.NewRecorder()
	ctrl.ServeHTTP(confirmRec, newJSONUIRequest(t, http.MethodPost, "/api/apps/edge/revisions/rollback", map[string]any{
		"version": 1,
		"confirm": denyResp.Preview.Digest,
	}))
	if confirmRec.Code != http.StatusOK {
		t.Fatalf("confirmed high-risk rollback with RuleRef failed: status=%d body=%s", confirmRec.Code, confirmRec.Body.String())
	}
	afterHigh, ok := ctrl.appByID("edge")
	if !ok || afterHigh.RuleRef != "http-rule-42" || !strings.Contains(afterHigh.Compose, "privileged: true") {
		t.Fatalf("high-risk rollback did not preserve RuleRef or restore v1: %#v", afterHigh)
	}
}
