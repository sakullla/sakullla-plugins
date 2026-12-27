package dockerapp

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	pluginsdk "github.com/sakullla/nginx-reverse-emby/plugin-sdk/go"
)

type fakeNotifySecretStore struct {
	mu       sync.Mutex
	requests []pluginsdk.ScopedSecretRequest
	records  map[string]*pluginsdk.ScopedSecretRecord
	material map[string][]byte
}

func (f *fakeNotifySecretStore) ScopedSecret(_ context.Context, req pluginsdk.ScopedSecretRequest) (pluginsdk.ScopedSecretResponse, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.records == nil {
		f.records = map[string]*pluginsdk.ScopedSecretRecord{}
	}
	if f.material == nil {
		f.material = map[string][]byte{}
	}
	f.requests = append(f.requests, req)
	existing := f.records[req.Reference.ID]
	if err := pluginsdk.ValidateScopedSecretBinding(req, req.Binding, existing, requiredGrants(), []string{backupSecretScope}); err != nil {
		return pluginsdk.ScopedSecretResponse{}, err
	}
	switch req.Action {
	case pluginsdk.ScopedSecretCreate, pluginsdk.ScopedSecretRotate:
		ver := fmt.Sprintf("version-%020d", len(f.requests))
		ref := pluginsdk.ScopedSecretReference{
			InstanceID: req.Reference.InstanceID,
			ID:         req.Reference.ID,
			Scope:      req.Reference.Scope,
			Version:    ver,
		}
		var copied []byte
		if req.Material != nil {
			_ = req.Material.WithBytes(func(b []byte) error {
				copied = append([]byte(nil), b...)
				return nil
			})
		}
		f.records[ref.ID] = &pluginsdk.ScopedSecretRecord{Reference: ref, Active: true}
		f.material[ref.ID] = copied
		return pluginsdk.ScopedSecretResponse{Reference: ref}, nil
	case pluginsdk.ScopedSecretRead:
		raw, ok := f.material[req.Reference.ID]
		if !ok {
			return pluginsdk.ScopedSecretResponse{}, ErrOperationFailed
		}
		mat, err := pluginsdk.NewManagedSecretMaterial(append([]byte(nil), raw...))
		if err != nil {
			return pluginsdk.ScopedSecretResponse{}, err
		}
		return pluginsdk.ScopedSecretResponse{Reference: req.Reference, Material: mat}, nil
	case pluginsdk.ScopedSecretRevoke:
		delete(f.records, req.Reference.ID)
		delete(f.material, req.Reference.ID)
		return pluginsdk.ScopedSecretResponse{Reference: req.Reference, Revoked: true}, nil
	default:
		return pluginsdk.ScopedSecretResponse{}, fmt.Errorf("unexpected action %q", req.Action)
	}
}

func TestNotificationsCRUDZeroPlaintextEchoAndAll8Adapters(t *testing.T) {
	t.Setenv(pluginsdk.EnvPluginInstanceID, "inst-notify-1")

	var mu sync.Mutex
	var received []struct {
		Path   string
		Header http.Header
		Body   string
	}
	mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		mu.Lock()
		received = append(received, struct {
			Path   string
			Header http.Header
			Body   string
		}{Path: r.URL.RequestURI(), Header: r.Header.Clone(), Body: string(raw)})
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true,"code":0,"errcode":0}`))
	}))
	defer mockServer.Close()

	lanClient := NewSSRFHTTPClient(SSRFClientOptions{
		Policy:  SSRFPolicyAllowPrivateLAN,
		Timeout: 3 * time.Second,
		LookupIP: func(_ context.Context, host string) ([]netip.Addr, error) {
			return []netip.Addr{netip.MustParseAddr("10.10.10.20")}, nil
		},
		BaseDial: func(ctx context.Context, network, _ string) (net.Conn, error) {
			return (&net.Dialer{}).DialContext(ctx, network, mockServer.Listener.Addr().String())
		},
	})

	secrets := &fakeNotifySecretStore{}
	notifyBackend := &memoryNotificationSnapshotStore{}
	ctrl := newTestUIController(t, ControllerConfig{
		BackupSecrets:       secrets,
		UINotificationState: notifyBackend,
		SSRFLANClient:       lanClient,
	})

	// 1. Create a Webhook channel with secret signing key & private LAN enabled.
	createRec := httptest.NewRecorder()
	ctrl.ServeHTTP(createRec, newJSONUIRequest(t, http.MethodPost, "/api/notifications", map[string]any{
		"id":                "ops-hook",
		"name":              "Ops Webhook",
		"type":              NotifyChannelWebhook,
		"allow_private_lan": true,
		"webhook_url":       "http://10.10.10.20/hook/super-secret-path-token",
		"signing_secret":    "my-hmac-signing-secret",
		"events":            []string{NotifyEventContainerAnomaly, NotifyEventBackupFailed},
		"cooldown_minutes":  15,
	}))
	if createRec.Code != http.StatusOK {
		t.Fatalf("create webhook status=%d body=%s", createRec.Code, createRec.Body.String())
	}
	// Verify ZERO plaintext secret echo in API response AND in KV storage.
	kvBytes, _ := json.Marshal(notifyBackend.data)
	for _, secretStr := range []string{"super-secret-path-token", "my-hmac-signing-secret"} {
		if strings.Contains(createRec.Body.String(), secretStr) {
			t.Fatalf("create response leaked %q: %s", secretStr, createRec.Body.String())
		}
		if strings.Contains(string(kvBytes), secretStr) {
			t.Fatalf("KV store leaked %q: %s", secretStr, string(kvBytes))
		}
	}
	// Verify scoped secret uses backupSecretScope and notify-* ID prefix.
	secrets.mu.Lock()
	if len(secrets.requests) != 1 || secrets.requests[0].Reference.Scope != backupSecretScope || !strings.HasPrefix(secrets.requests[0].Reference.ID, notifySecretIDPrefix) {
		t.Fatalf("unexpected scoped secret request: %#v", secrets.requests)
	}
	secrets.mu.Unlock()

	// 2. Test-send saved webhook channel -> verifies HMAC signature header and sanitized body.
	testRec := httptest.NewRecorder()
	ctrl.ServeHTTP(testRec, newAuthorizedUIRequest(http.MethodPost, "/api/notifications/ops-hook/test", nil))
	if testRec.Code != http.StatusOK {
		t.Fatalf("test webhook status=%d body=%s", testRec.Code, testRec.Body.String())
	}
	var testResp appAPIResponse
	if err := json.Unmarshal(testRec.Body.Bytes(), &testResp); err != nil {
		t.Fatal(err)
	}
	if testResp.NotifyTest == nil || !testResp.NotifyTest.OK {
		t.Fatalf("expected OK test send, got %#v", testResp.NotifyTest)
	}
	mu.Lock()
	if len(received) != 1 || !strings.HasPrefix(received[0].Header.Get("X-Signature-256"), "sha256=") {
		t.Fatalf("expected signed webhook request, got %#v", received)
	}
	mu.Unlock()

	// 3. Test all 7 remaining adapters (telegram, discord, ntfy, bark, feishu, wecom, dingtalk) via pre-save test.
	adapterPayloads := []map[string]any{
		{"name": "TG", "type": NotifyChannelTelegram, "allow_private_lan": true, "server_url": "http://10.10.10.20", "bot_token": "123:secret-bot", "chat_id": "999"},
		{"name": "DC", "type": NotifyChannelDiscord, "allow_private_lan": true, "webhook_url": "http://10.10.10.20/discord"},
		{"name": "NF", "type": NotifyChannelNtfy, "allow_private_lan": true, "server_url": "http://10.10.10.20", "topic": "alerts", "auth_token": "tk_123"},
		{"name": "BK", "type": NotifyChannelBark, "allow_private_lan": true, "server_url": "http://10.10.10.20", "device_key": "devkey999"},
		{"name": "FS", "type": NotifyChannelFeishu, "allow_private_lan": true, "webhook_url": "http://10.10.10.20/feishu", "signing_secret": "fs-sec"},
		{"name": "WC", "type": NotifyChannelWeCom, "allow_private_lan": true, "webhook_url": "http://10.10.10.20/wecom"},
		{"name": "DT", "type": NotifyChannelDingTalk, "allow_private_lan": true, "webhook_url": "http://10.10.10.20/dingtalk?access_token=abc", "signing_secret": "dt-sec"},
	}
	for _, payload := range adapterPayloads {
		rec := httptest.NewRecorder()
		ctrl.ServeHTTP(rec, newJSONUIRequest(t, http.MethodPost, "/api/notifications/test", payload))
		if rec.Code != http.StatusOK {
			t.Errorf("adapter %v test status=%d body=%s", payload["type"], rec.Code, rec.Body.String())
			continue
		}
		var r appAPIResponse
		_ = json.Unmarshal(rec.Body.Bytes(), &r)
		if r.NotifyTest == nil || !r.NotifyTest.OK {
			t.Errorf("adapter %v test not OK: %#v", payload["type"], r.NotifyTest)
		}
	}

	// 4. SSRF blocked even with allow_private_lan=true for cloud metadata and loopback.
	for _, badURL := range []string{"http://169.254.169.254/latest/meta-data/", "http://127.0.0.1:8080/hook"} {
		badRec := httptest.NewRecorder()
		ctrl.ServeHTTP(badRec, newJSONUIRequest(t, http.MethodPost, "/api/notifications/test", map[string]any{
			"name":              "Blocked",
			"type":              NotifyChannelWebhook,
			"allow_private_lan": true,
			"webhook_url":       badURL,
		}))
		if badRec.Code != http.StatusBadRequest {
			t.Errorf("expected 400 for blocked notify URL %q, got %d", badURL, badRec.Code)
		}
	}

	// 5. Delete channel revokes scoped secret.
	delRec := httptest.NewRecorder()
	ctrl.ServeHTTP(delRec, newAuthorizedUIRequest(http.MethodDelete, "/api/notifications/ops-hook", nil))
	if delRec.Code != http.StatusOK {
		t.Fatalf("delete channel status=%d body=%s", delRec.Code, delRec.Body.String())
	}
	secrets.mu.Lock()
	if len(secrets.records) != 0 {
		t.Fatalf("expected scoped secret to be revoked on delete, remaining=%#v", secrets.records)
	}
	secrets.mu.Unlock()
}

func TestNotificationDispatcherDebounceAndEventHooks(t *testing.T) {
	t.Setenv(pluginsdk.EnvPluginInstanceID, "inst-notify-2")

	var mu sync.Mutex
	var delivered []NotifyMessage
	doneCh := make(chan struct{}, 10)
	mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var msg NotifyMessage
		_ = json.NewDecoder(r.Body).Decode(&msg)
		mu.Lock()
		delivered = append(delivered, msg)
		mu.Unlock()
		doneCh <- struct{}{}
		w.WriteHeader(http.StatusOK)
	}))
	defer mockServer.Close()

	lanClient := NewSSRFHTTPClient(SSRFClientOptions{
		Policy:  SSRFPolicyAllowPrivateLAN,
		Timeout: 3 * time.Second,
		BaseDial: func(ctx context.Context, network, _ string) (net.Conn, error) {
			return (&net.Dialer{}).DialContext(ctx, network, mockServer.Listener.Addr().String())
		},
	})

	secrets := &fakeNotifySecretStore{}
	now := time.Date(2026, 12, 20, 4, 0, 0, 0, time.UTC)
	ctrl := newTestUIController(t, ControllerConfig{
		BackupSecrets:  secrets,
		SSRFLANClient:  lanClient,
		UIEventEmitter: NewHostEventEmitter(nil),
		SchedulerNow:   func() time.Time { return now },
	})
	ctrl.notifier.now = func() time.Time { return now }
	ctrl.notifier.retryBackoff = 10 * time.Millisecond

	// Create enabled channel subscribed to anomaly + recovery + backup.failed with 15m cooldown.
	createRec := httptest.NewRecorder()
	ctrl.ServeHTTP(createRec, newJSONUIRequest(t, http.MethodPost, "/api/notifications", map[string]any{
		"id":                "alerts",
		"name":              "Alerts",
		"type":              NotifyChannelWebhook,
		"allow_private_lan": true,
		"webhook_url":       "http://10.10.10.20/alerts",
		"events":            []string{NotifyEventContainerAnomaly, NotifyEventContainerRecovered, NotifyEventBackupFailed},
		"cooldown_minutes":  15,
	}))
	if createRec.Code != http.StatusOK {
		t.Fatalf("create channel failed: %d %s", createRec.Code, createRec.Body.String())
	}

	// Enqueue duplicate anomaly alerts within 15m -> only 1 delivered, and secrets/host paths redacted.
	msg := NotifyMessage{
		Event:    NotifyEventContainerAnomaly,
		Severity: "critical",
		Title:    "容器异常：demo / web",
		Message:  "Failed reading /var/lib/docker/secret.env DB_PASSWORD=leak999",
		AppID:    "demo",
		AgentID:  "agent-1",
		Service:  "web",
	}
	q1 := ctrl.notifier.Enqueue(context.Background(), msg)
	q2 := ctrl.notifier.Enqueue(context.Background(), msg)
	if q1 != 1 || q2 != 0 {
		t.Fatalf("expected debounce q1=1 q2=0, got q1=%d q2=%d", q1, q2)
	}

	// Recovery event uses distinct event key -> delivered immediately.
	q3 := ctrl.notifier.Enqueue(context.Background(), NotifyMessage{
		Event:    NotifyEventContainerRecovered,
		Severity: "recovery",
		Title:    "容器已恢复：demo / web",
		Message:  "服务 web 恢复运行",
		AppID:    "demo",
		AgentID:  "agent-1",
		Service:  "web",
	})
	if q3 != 1 {
		t.Fatalf("expected recovery event queued=1, got %d", q3)
	}

	for i := 0; i < 2; i++ {
		select {
		case <-doneCh:
		case <-time.After(3 * time.Second):
			t.Fatalf("timed out waiting for notification %d", i+1)
		}
	}

	mu.Lock()
	defer mu.Unlock()
	if len(delivered) != 2 {
		t.Fatalf("delivered = %d, want 2", len(delivered))
	}
	for _, d := range delivered {
		if strings.Contains(d.Message, "leak999") || strings.Contains(d.Message, "/var/lib/docker") {
			t.Fatalf("notification payload leaked secret or host path: %#v", d)
		}
	}
}

func TestNodeOfflineAndImmediateRecoveryWithinCooldownBothDelivered(t *testing.T) {
	t.Setenv(pluginsdk.EnvPluginInstanceID, "inst-notify-node-rec")

	var mu sync.Mutex
	var delivered []NotifyMessage
	doneCh := make(chan struct{}, 10)
	mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var msg NotifyMessage
		_ = json.NewDecoder(r.Body).Decode(&msg)
		mu.Lock()
		delivered = append(delivered, msg)
		mu.Unlock()
		doneCh <- struct{}{}
		w.WriteHeader(http.StatusOK)
	}))
	defer mockServer.Close()

	lanClient := NewSSRFHTTPClient(SSRFClientOptions{
		Policy:  SSRFPolicyAllowPrivateLAN,
		Timeout: 3 * time.Second,
		BaseDial: func(ctx context.Context, network, _ string) (net.Conn, error) {
			return (&net.Dialer{}).DialContext(ctx, network, mockServer.Listener.Addr().String())
		},
	})

	secrets := &fakeNotifySecretStore{}
	base := time.Date(2026, 12, 20, 4, 0, 0, 0, time.UTC)
	var elapsed atomic.Int64
	now := func() time.Time { return base.Add(time.Duration(elapsed.Load())) }
	online := true
	app := App{
		ID:         "blog",
		AgentID:    "agent-1",
		Generation: "gen-1",
		Compose:    "services:\n  web:\n    image: nginx:1.27\n",
	}
	ctrl := newTestUIControllerWithApps(t, []App{app}, ControllerConfig{
		BackupSecrets:  secrets,
		SSRFLANClient:  lanClient,
		UIEventEmitter: NewHostEventEmitter(nil),
		SchedulerNow:   now,
		UIEngineSource: AgentEngineSourceFunc(func(_ context.Context, agentID string) (AgentEngineReport, error) {
			return AgentEngineReport{AgentID: agentID, Online: online, Installed: online, Version: "27.1.1"}, nil
		}),
	})
	ctrl.notifier.now = now
	ctrl.notifier.retryBackoff = 10 * time.Millisecond

	createRec := httptest.NewRecorder()
	ctrl.ServeHTTP(createRec, newJSONUIRequest(t, http.MethodPost, "/api/notifications", map[string]any{
		"id":                "node-alerts",
		"name":              "Node Alerts",
		"type":              NotifyChannelWebhook,
		"allow_private_lan": true,
		"webhook_url":       "http://10.10.10.20/node-alerts",
		"events":            []string{NotifyEventNodeOffline},
		"cooldown_minutes":  15,
	}))
	if createRec.Code != http.StatusOK {
		t.Fatalf("create channel failed: %d %s", createRec.Code, createRec.Body.String())
	}

	ctx := context.Background()
	// Prime baseline as healthy online node.
	ctrl.monitorRuntimeAnomalies(ctx)

	// Transition to offline -> critical alert delivered.
	online = false
	ctrl.monitorRuntimeAnomalies(ctx)

	// Immediately recover 1 minute later (well within 15m cooldown) -> recovery alert MUST also be delivered.
	elapsed.Add(int64(time.Minute))
	online = true
	ctrl.monitorRuntimeAnomalies(ctx)

	for i := 0; i < 2; i++ {
		select {
		case <-doneCh:
		case <-time.After(3 * time.Second):
			t.Fatalf("timed out waiting for node notification %d", i+1)
		}
	}

	mu.Lock()
	defer mu.Unlock()
	if len(delivered) != 2 {
		t.Fatalf("delivered = %d, want 2: %#v", len(delivered), delivered)
	}
	severities := map[string]bool{}
	for _, msg := range delivered {
		if msg.Event != NotifyEventNodeOffline || msg.AgentID != "agent-1" {
			t.Fatalf("unexpected node message: %#v", msg)
		}
		severities[msg.Severity] = true
	}
	if !severities["critical"] || !severities["recovery"] {
		t.Fatalf("expected both critical and recovery severities delivered, got %#v", delivered)
	}
}
