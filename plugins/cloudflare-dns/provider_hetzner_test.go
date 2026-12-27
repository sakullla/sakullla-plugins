package cloudflaredns

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHetznerCloudRRSetActions(t *testing.T) {
	t.Parallel()
	const base = "/v1/zones/example.com/rrsets"
	const txt = base + "/_acme-challenge/TXT"
	const ip = base + "/www/A"
	for _, tc := range []struct {
		name, path, existing, action, expected, body string
		remove                                       bool
	}{
		{"create", txt, "", base, "created", `{"name":"_acme-challenge","records":[{"value":"\"proof\""}],"ttl":600,"type":"TXT"}`, false},
		{"unchanged", txt, `[{"value":"\"proof\""}]`, "", "unchanged", "", false},
		{"add", txt, `[{"value":"\"keep\""}]`, txt + "/actions/add_records", "created", `{"records":[{"value":"\"proof\""}]}`, false},
		{"remove", txt, `[{"value":"\"keep\""},{"value":"\"proof\""}]`, txt + "/actions/remove_records", "deleted", `{"records":[{"value":"\"proof\""}]}`, true},
		{"absent", txt, `[{"value":"\"keep\""}]`, "", "absent", "", true},
		{"update", ip, `[{"value":"192.0.2.1","comment":"edge"},{"value":"192.0.2.3"}]`, ip + "/actions/set_records", "updated", `{"records":[{"value":"192.0.2.2","comment":"edge"},{"value":"192.0.2.3"}]}`, false},
		{"failure", txt, "", base, "error", `{"name":"_acme-challenge","records":[{"value":"\"proof\""}],"ttl":600,"type":"TXT"}`, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			record := domesticRecord{Type: "TXT", Name: "_acme-challenge", Content: "proof", TTL: 600}
			if tc.path == ip {
				record = domesticRecord{Type: "A", Name: "www", Content: "192.0.2.2", TTL: 600}
			}
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Header.Get("Authorization") != "Bearer mock-token" || r.Header.Get("Auth-API-Token") != "" {
					t.Error("wrong Cloud API authorization")
				}
				switch {
				case r.Method == "GET" && r.URL.Path == tc.path:
					if tc.existing == "" {
						http.Error(w, `{"error":{"code":"not_found"}}`, 404)
						return
					}
					_ = json.NewEncoder(w).Encode(map[string]any{"rrset": map[string]any{"type": record.Type, "name": record.Name, "records": json.RawMessage(tc.existing)}})
				case r.Method == "POST" && r.URL.Path == tc.action:
					raw, _ := io.ReadAll(r.Body)
					if string(raw) != tc.body {
						t.Errorf("got %s want %s", raw, tc.body)
					}
					status := "success"
					if tc.name == "failure" {
						status = "error"
					}
					if tc.name == "create" {
						status = "running"
					}
					io.WriteString(w, `{"action":{"id":44,"status":"`+status+`"}}`)
				case r.Method == "GET" && r.URL.Path == "/v1/zones/actions/44" && tc.name == "create":
					io.WriteString(w, `{"action":{"id":44,"status":"success"}}`)
				default:
					t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
					http.NotFound(w, r)
				}
			}))
			defer server.Close()
			client := newProviderDNSClient(map[string]string{ProviderHetzner: server.URL})
			cred := providerCredential{Provider: ProviderHetzner, Token: "mock-token"}
			change := client.Ensure
			if tc.remove {
				change = client.DeleteTXT
			}
			got, err := change(t.Context(), cred, "example.com", record)
			if tc.expected == "error" {
				if err == nil || got != "" || strings.Contains(err.Error(), cred.Token) {
					t.Fatalf("action failure %q %v", got, err)
				}
			} else if err != nil || got != tc.expected {
				t.Fatalf("got %q %v", got, err)
			}
		})
	}
}
