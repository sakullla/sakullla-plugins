package cloudflaredns

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestRoute53SigV4EnsureAndDeleteTXT(t *testing.T) {
	t.Parallel()
	var (
		zoneLookups int
		changes     []string
		existingTXT = []string{`"existing-token"`}
	)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth := r.Header.Get("Authorization")
		if !strings.HasPrefix(auth, "AWS4-HMAC-SHA256 Credential=AKIAEXAMPLE/20261215/us-east-1/route53/aws4_request, SignedHeaders=host;x-amz-content-sha256;x-amz-date, Signature=") {
			t.Errorf("unexpected Route53 SigV4 header: %s", auth)
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		if r.Header.Get("X-Amz-Date") != "20261215T120000Z" {
			t.Errorf("X-Amz-Date = %s", r.Header.Get("X-Amz-Date"))
		}
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/2013-04-01/hostedzonesbyname":
			zoneLookups++
			_, _ = w.Write([]byte(`<ListHostedZonesByNameResponse><HostedZones><HostedZone><Id>/hostedzone/Z123456789</Id><Name>example.com.</Name></HostedZone></HostedZones></ListHostedZonesByNameResponse>`))
		case r.Method == http.MethodGet && r.URL.Path == "/2013-04-01/hostedzone/Z123456789/rrset":
			var recordsXML strings.Builder
			for _, v := range existingTXT {
				recordsXML.WriteString("<ResourceRecord><Value>" + v + "</Value></ResourceRecord>")
			}
			_, _ = w.Write([]byte(`<ListResourceRecordSetsResponse><ResourceRecordSets><ResourceRecordSet><Name>_acme-challenge.example.com.</Name><Type>TXT</Type><TTL>60</TTL><ResourceRecords>` + recordsXML.String() + `</ResourceRecords></ResourceRecordSet></ResourceRecordSets></ListResourceRecordSetsResponse>`))
		case r.Method == http.MethodPost && r.URL.Path == "/2013-04-01/hostedzone/Z123456789/rrset":
			raw, _ := io.ReadAll(r.Body)
			changes = append(changes, string(raw))
			_, _ = w.Write([]byte(`<ChangeResourceRecordSetsResponse><ChangeInfo><Status>PENDING</Status></ChangeInfo></ChangeResourceRecordSetsResponse>`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	client := newProviderDNSClient(map[string]string{ProviderRoute53: server.URL})
	client.now = func() time.Time { return time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC) }
	cred := providerCredential{
		Provider:        ProviderRoute53,
		AccessKeyID:     "AKIAEXAMPLE",
		SecretAccessKey: "wJalrXUtnFEMI/K7MDENG/bPxRfiCYEXAMPLEKEY",
	}

	outcome, err := client.Ensure(context.Background(), cred, "example.com", domesticRecord{
		Type: "TXT", Name: "_acme-challenge", Content: "new-challenge-val", TTL: 120,
	})
	if err != nil || outcome != domesticOutcomeUpdated || zoneLookups != 1 {
		t.Fatalf("route53 ensure = %q err=%v lookups=%d", outcome, err, zoneLookups)
	}
	if len(changes) != 1 || !strings.Contains(changes[0], `<Action>UPSERT</Action>`) || !strings.Contains(changes[0], `&#34;existing-token&#34;`) || !strings.Contains(changes[0], `&#34;new-challenge-val&#34;`) {
		t.Fatalf("route53 ensure XML did not preserve existing TXT + add new: %v", changes)
	}

	// Simulate both values present and delete only new-challenge-val -> UPSERT remaining.
	existingTXT = []string{`"existing-token"`, `"new-challenge-val"`}
	outcome, err = client.DeleteTXT(context.Background(), cred, "example.com", domesticRecord{
		Type: "TXT", Name: "_acme-challenge", Content: "new-challenge-val",
	})
	if err != nil || outcome != domesticOutcomeDeleted {
		t.Fatalf("route53 delete partial = %q err=%v", outcome, err)
	}
	if len(changes) != 2 || !strings.Contains(changes[1], `<Action>UPSERT</Action>`) || strings.Contains(changes[1], `new-challenge-val`) {
		t.Fatalf("route53 partial delete XML = %s", changes[1])
	}

	// Deleting last remaining TXT value -> DELETE RRSet.
	existingTXT = []string{`"existing-token"`}
	outcome, err = client.DeleteTXT(context.Background(), cred, "example.com", domesticRecord{
		Type: "TXT", Name: "_acme-challenge", Content: "existing-token",
	})
	if err != nil || outcome != domesticOutcomeDeleted {
		t.Fatalf("route53 delete final = %q err=%v", outcome, err)
	}
	if len(changes) != 3 || !strings.Contains(changes[2], `<Action>DELETE</Action>`) {
		t.Fatalf("route53 final delete XML = %s", changes[2])
	}
}

func TestDigitalOceanEnsureUpdateAndDelete(t *testing.T) {
	t.Parallel()
	var records []map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer do-secret-token" {
			http.Error(w, `{"id":"unauthorized","message":"bad token"}`, http.StatusUnauthorized)
			return
		}
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/v2/domains/example.com/records":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"domain_records": records,
				"meta":           map[string]any{"total": len(records)},
			})
		case r.Method == http.MethodPost && r.URL.Path == "/v2/domains/example.com/records":
			var body map[string]any
			_ = json.NewDecoder(r.Body).Decode(&body)
			body["id"] = 42
			records = append(records, body)
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(map[string]any{"domain_record": body})
		case r.Method == http.MethodPut && r.URL.Path == "/v2/domains/example.com/records/42":
			var body map[string]any
			_ = json.NewDecoder(r.Body).Decode(&body)
			body["id"] = 42
			records[0] = body
			_ = json.NewEncoder(w).Encode(map[string]any{"domain_record": body})
		case r.Method == http.MethodDelete && r.URL.Path == "/v2/domains/example.com/records/42":
			records = nil
			w.WriteHeader(http.StatusNoContent)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	client := newProviderDNSClient(map[string]string{ProviderDigitalOcean: server.URL})
	cred := providerCredential{Provider: ProviderDigitalOcean, Token: "do-secret-token"}

	outcome, err := client.Ensure(context.Background(), cred, "example.com", domesticRecord{Type: "A", Name: "www", Content: "203.0.113.10", TTL: 300})
	if err != nil || outcome != domesticOutcomeCreated {
		t.Fatalf("DO create = %q err=%v", outcome, err)
	}
	outcome, err = client.Ensure(context.Background(), cred, "example.com", domesticRecord{Type: "A", Name: "www", Content: "203.0.113.10", TTL: 300})
	if err != nil || outcome != domesticOutcomeUnchanged {
		t.Fatalf("DO unchanged = %q err=%v", outcome, err)
	}
	outcome, err = client.Ensure(context.Background(), cred, "example.com", domesticRecord{Type: "A", Name: "www", Content: "203.0.113.11", TTL: 300})
	if err != nil || outcome != domesticOutcomeUpdated {
		t.Fatalf("DO update = %q err=%v", outcome, err)
	}
	records = []map[string]any{{"id": 42, "type": "TXT", "name": "_acme-challenge", "data": "tok-1"}}
	outcome, err = client.DeleteTXT(context.Background(), cred, "example.com", domesticRecord{Type: "TXT", Name: "_acme-challenge", Content: "tok-1"})
	if err != nil || outcome != domesticOutcomeDeleted {
		t.Fatalf("DO delete = %q err=%v", outcome, err)
	}
}

func TestHetznerEnsureUpdateAndDelete(t *testing.T) {
	t.Parallel()
	var records []map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Auth-API-Token") != "hetzner-secret-token" {
			http.Error(w, `{"message":"unauthorized"}`, http.StatusUnauthorized)
			return
		}
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/zones":
			_ = json.NewEncoder(w).Encode(map[string]any{"zones": []map[string]any{{"id": "hz-1", "name": "example.com"}}})
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/records":
			_ = json.NewEncoder(w).Encode(map[string]any{"records": records})
		case r.Method == http.MethodPost && r.URL.Path == "/api/v1/records":
			var body map[string]any
			_ = json.NewDecoder(r.Body).Decode(&body)
			body["id"] = "rec-9"
			records = append(records, body)
			_ = json.NewEncoder(w).Encode(map[string]any{"record": body})
		case r.Method == http.MethodPut && r.URL.Path == "/api/v1/records/rec-9":
			var body map[string]any
			_ = json.NewDecoder(r.Body).Decode(&body)
			body["id"] = "rec-9"
			records[0] = body
			_ = json.NewEncoder(w).Encode(map[string]any{"record": body})
		case r.Method == http.MethodDelete && r.URL.Path == "/api/v1/records/rec-9":
			records = nil
			w.WriteHeader(http.StatusOK)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	client := newProviderDNSClient(map[string]string{ProviderHetzner: server.URL})
	cred := providerCredential{Provider: ProviderHetzner, Token: "hetzner-secret-token"}

	outcome, err := client.Ensure(context.Background(), cred, "example.com", domesticRecord{Type: "TXT", Name: "_acme-challenge", Content: "hz-val", TTL: 60})
	if err != nil || outcome != domesticOutcomeCreated {
		t.Fatalf("hetzner create = %q err=%v", outcome, err)
	}
	outcome, err = client.DeleteTXT(context.Background(), cred, "example.com", domesticRecord{Type: "TXT", Name: "_acme-challenge", Content: "hz-val"})
	if err != nil || outcome != domesticOutcomeDeleted {
		t.Fatalf("hetzner delete = %q err=%v", outcome, err)
	}
}

func TestPorkbunEnsureAndDelete(t *testing.T) {
	t.Parallel()
	var records []map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		if body["apikey"] != "pk1_key" || body["secretapikey"] != "sk1_secret" {
			w.WriteHeader(http.StatusForbidden)
			_ = json.NewEncoder(w).Encode(map[string]any{"status": "ERROR", "message": "bad auth"})
			return
		}
		switch r.URL.Path {
		case "/api/json/v3/dns/retrieveByNameType/example.com/A":
			_ = json.NewEncoder(w).Encode(map[string]any{"status": "SUCCESS", "records": records})
		case "/api/json/v3/dns/create/example.com":
			if body["name"] != "" {
				t.Errorf("expected empty subdomain for @ root, got %v", body["name"])
			}
			records = []map[string]any{{"id": "101", "name": "example.com", "type": "A", "content": body["content"]}}
			_ = json.NewEncoder(w).Encode(map[string]any{"status": "SUCCESS", "id": "101"})
		case "/api/json/v3/dns/edit/example.com/101":
			records[0]["content"] = body["content"]
			_ = json.NewEncoder(w).Encode(map[string]any{"status": "SUCCESS"})
		case "/api/json/v3/dns/retrieveByNameType/example.com/TXT/_acme-challenge":
			_ = json.NewEncoder(w).Encode(map[string]any{"status": "SUCCESS", "records": records})
		case "/api/json/v3/dns/delete/example.com/101":
			records = nil
			_ = json.NewEncoder(w).Encode(map[string]any{"status": "SUCCESS"})
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	client := newProviderDNSClient(map[string]string{ProviderPorkbun: server.URL})
	cred := providerCredential{Provider: ProviderPorkbun, APIKey: "pk1_key", SecretAPIKey: "sk1_secret"}

	outcome, err := client.Ensure(context.Background(), cred, "example.com", domesticRecord{Type: "A", Name: "@", Content: "203.0.113.5", TTL: 600})
	if err != nil || outcome != domesticOutcomeCreated {
		t.Fatalf("porkbun create = %q err=%v", outcome, err)
	}
	outcome, err = client.Ensure(context.Background(), cred, "example.com", domesticRecord{Type: "A", Name: "@", Content: "203.0.113.6", TTL: 600})
	if err != nil || outcome != domesticOutcomeUpdated {
		t.Fatalf("porkbun edit = %q err=%v", outcome, err)
	}
	records = []map[string]any{{"id": "101", "name": "_acme-challenge.example.com", "type": "TXT", "content": "pb-tok"}}
	outcome, err = client.DeleteTXT(context.Background(), cred, "example.com", domesticRecord{Type: "TXT", Name: "_acme-challenge", Content: "pb-tok"})
	if err != nil || outcome != domesticOutcomeDeleted {
		t.Fatalf("porkbun delete = %q err=%v", outcome, err)
	}
}

func TestWebhookSSRFGuardrailsAndSignedDispatch(t *testing.T) {
	t.Parallel()
	disallowed := []string{
		"http://dns-hook.example.com/records",
		"https://localhost/records",
		"https://sub.localhost/records",
		"https://dns.local/records",
		"https://service.internal/records",
		"https://127.0.0.1/records",
		"https://10.0.0.1/records",
		"https://172.16.0.5/records",
		"https://192.168.1.1/records",
		"https://169.254.169.254/latest/meta-data",
		"https://100.64.0.1/records",
		"https://[::1]/records",
		"https://[fe80::1]/records",
		"https://user:pass@dns-hook.example.com/records",
		"https://dns-hook.example.com/records#frag",
	}
	for _, raw := range disallowed {
		if _, err := validateWebhookURL(raw, false); err == nil {
			t.Errorf("validateWebhookURL(%q) succeeded, want SSRF/HTTPS rejection", raw)
		}
	}
	if _, err := validateWebhookURL("https://dns-hook.example.com/v1/records", false); err != nil {
		t.Fatalf("valid public HTTPS webhook rejected: %v", err)
	}

	var gotAction, gotFQDN, gotSig, gotAuth string
	var gotBody []byte
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		gotSig = r.Header.Get("X-NRE-Webhook-Signature")
		gotBody, _ = io.ReadAll(r.Body)
		var payload struct {
			Action string `json:"action"`
			FQDN   string `json:"fqdn"`
		}
		_ = json.Unmarshal(gotBody, &payload)
		gotAction = payload.Action
		gotFQDN = payload.FQDN
		_ = json.NewEncoder(w).Encode(map[string]string{"outcome": "created"})
	}))
	defer server.Close()

	client := newProviderDNSClient(map[string]string{ProviderWebhook: server.URL})
	cred := providerCredential{
		Provider:      ProviderWebhook,
		WebhookURL:    "https://dns-hook.example.com/v1/records",
		WebhookSecret: "whsec_super_secret",
	}
	outcome, err := client.Ensure(context.Background(), cred, "example.com", domesticRecord{Type: "TXT", Name: "_acme-challenge", Content: "hook-tok", TTL: 120})
	if err != nil || outcome != domesticOutcomeCreated {
		t.Fatalf("webhook ensure = %q err=%v", outcome, err)
	}
	if gotAction != "ensure" || gotFQDN != "_acme-challenge.example.com" || gotAuth != "Bearer whsec_super_secret" {
		t.Fatalf("unexpected webhook dispatch: action=%q fqdn=%q auth=%q", gotAction, gotFQDN, gotAuth)
	}
	mac := hmac.New(sha256.New, []byte("whsec_super_secret"))
	_, _ = mac.Write(gotBody)
	wantSig := "sha256=" + hex.EncodeToString(mac.Sum(nil))
	if gotSig != wantSig {
		t.Fatalf("webhook signature = %q, want %q", gotSig, wantSig)
	}
}

func TestMappingUICreatesResolvesAndRedactsOverseasProviders(t *testing.T) {
	t.Parallel()
	service, _ := newUIService(t, nil)

	cases := []struct {
		name     string
		suffix   string
		provider string
		body     string
		secret   string
	}{
		{
			name:     "route53",
			suffix:   "aws.example.com",
			provider: ProviderRoute53,
			body:     `{"suffix":"aws.example.com","provider":"route53","access_key_id":"AKIA12345","secret_access_key":"aws-secret-value","hosted_zone_id":"Z987654"}`,
			secret:   "aws-secret-value",
		},
		{
			name:     "digitalocean",
			suffix:   "do.example.com",
			provider: ProviderDigitalOcean,
			body:     `{"suffix":"do.example.com","provider":"digitalocean","token":"dop_v1_secret_token"}`,
			secret:   "dop_v1_secret_token",
		},
		{
			name:     "hetzner",
			suffix:   "hz.example.com",
			provider: ProviderHetzner,
			body:     `{"suffix":"hz.example.com","provider":"hetzner","token":"hetzner_secret_tok"}`,
			secret:   "hetzner_secret_tok",
		},
		{
			name:     "porkbun",
			suffix:   "pb.example.com",
			provider: ProviderPorkbun,
			body:     `{"suffix":"pb.example.com","provider":"porkbun","api_key":"pk1_abc","secret_api_key":"sk1_secret_val"}`,
			secret:   "sk1_secret_val",
		},
		{
			name:     "webhook",
			suffix:   "wh.example.com",
			provider: ProviderWebhook,
			body:     `{"suffix":"wh.example.com","provider":"webhook","webhook_url":"https://dns-hook.example.com/records","webhook_secret":"whsec_val"}`,
			secret:   "whsec_val",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			created := httptest.NewRecorder()
			service.ServeHTTP(created, uiJSONRequest(http.MethodPost, "/api/mappings", tc.body, "operation/ui-create-"+tc.name))
			if created.Code != http.StatusOK {
				t.Fatalf("create %s status=%d body=%s", tc.name, created.Code, created.Body.String())
			}
			if strings.Contains(created.Body.String(), tc.secret) {
				t.Fatalf("create %s leaked secret in response", tc.name)
			}
			resolved := httptest.NewRecorder()
			service.ServeHTTP(resolved, uiJSONRequest(http.MethodPost, internalDNSResolvePath, `{"domain":"app.`+tc.suffix+`"}`, "operation/resolve-"+tc.name))
			if resolved.Code != http.StatusOK {
				t.Fatalf("resolve %s status=%d body=%s", tc.name, resolved.Code, resolved.Body.String())
			}
			var res internalDNSResolveResponse
			if err := json.Unmarshal(resolved.Body.Bytes(), &res); err != nil {
				t.Fatal(err)
			}
			if res.Provider != tc.provider || len(res.Token) != 0 {
				t.Fatalf("resolve %s = %+v, want provider=%q empty token", tc.name, res, tc.provider)
			}
		})
	}

	// SSRF webhook creation must be rejected with 400.
	ssrf := httptest.NewRecorder()
	service.ServeHTTP(ssrf, uiJSONRequest(http.MethodPost, "/api/mappings", `{"suffix":"bad.example.com","provider":"webhook","webhook_url":"https://127.0.0.1/hook"}`, "operation/ui-ssrf"))
	if ssrf.Code != http.StatusBadRequest {
		t.Fatalf("SSRF webhook create status=%d, want 400", ssrf.Code)
	}
}

func TestSSRFGuardedWebhookClientDualStackFallbackAndReuse(t *testing.T) {
	t.Parallel()

	// 1. Dual-stack fallback: first validated IP fails to dial, second succeeds.
	var dialed []string
	client := newSSRFGuardedWebhookClientWithDeps(
		func(_ context.Context, host string) ([]net.IPAddr, error) {
			if host != "dns-hook.example.com" {
				t.Errorf("unexpected lookup host = %q", host)
			}
			return []net.IPAddr{
				{IP: net.ParseIP("2606:4700:4700::1111")},
				{IP: net.ParseIP("93.184.216.34")},
			}, nil
		},
		func(_ context.Context, _ string, addr string) (net.Conn, error) {
			dialed = append(dialed, addr)
			if len(dialed) == 1 {
				return nil, errors.New("ipv6 unreachable")
			}
			c1, c2 := net.Pipe()
			_ = c2.Close()
			return c1, nil
		},
	)
	transport, ok := client.Transport.(*http.Transport)
	if !ok || transport.DialContext == nil {
		t.Fatalf("expected *http.Transport with DialContext")
	}
	conn, err := transport.DialContext(context.Background(), "tcp", "dns-hook.example.com:443")
	if err != nil {
		t.Fatalf("dual-stack fallback dial failed: %v", err)
	}
	_ = conn.Close()
	if len(dialed) != 2 || dialed[0] != "[2606:4700:4700::1111]:443" || dialed[1] != "93.184.216.34:443" {
		t.Fatalf("unexpected dial sequence: %v", dialed)
	}

	// 2. Fail closed before dialing ANY IP if any resolved IP is disallowed.
	var blockedDialed []string
	mixedClient := newSSRFGuardedWebhookClientWithDeps(
		func(_ context.Context, _ string) ([]net.IPAddr, error) {
			return []net.IPAddr{
				{IP: net.ParseIP("93.184.216.34")},
				{IP: net.ParseIP("127.0.0.1")},
			}, nil
		},
		func(_ context.Context, _ string, addr string) (net.Conn, error) {
			blockedDialed = append(blockedDialed, addr)
			return nil, errors.New("should not be dialed")
		},
	)
	mixedTransport := mixedClient.Transport.(*http.Transport)
	if _, err := mixedTransport.DialContext(context.Background(), "tcp", "dns-hook.example.com:443"); !errors.Is(err, errSSRFBlocked) {
		t.Fatalf("mixed public+loopback dial err = %v, want errSSRFBlocked", err)
	}
	if len(blockedDialed) != 0 {
		t.Fatalf("disallowed resolution must not dial any address, got %v", blockedDialed)
	}

	// 3. providerDNSClient reuses a single SSRF-guarded http.Client instance across calls.
	providerClient := newProviderDNSClient(nil)
	first := providerClient.webhookHTTPClient()
	second := providerClient.webhookHTTPClient()
	if first == nil || first != second {
		t.Fatalf("expected providerDNSClient to reuse a single webhook http.Client instance")
	}
}
