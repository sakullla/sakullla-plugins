package cloudflaredns

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// Reference signatures generated independently with volcengine Python SDK 1.0.233.
func TestVolcengineSDKSignatures(t *testing.T) {
	t.Parallel()
	cred := providerCredential{AccessKeyID: "example-id", SecretAccessKey: "example-secret"}
	for _, tc := range []struct{ method, query, body, headers, signature string }{
		{"GET", "Action=ListRecords&Host=%40&Line=default&PageNumber=1&PageSize=100&SearchMode=exact&Type=A&Version=2018-08-01&ZID=123", "", "host;x-content-sha256;x-date", "17d3b3ff2150b70db23175bd3994ba2670a3fa11a857715b76bd2d9e5e827e9f"},
		{"POST", "Action=DeleteRecord&Version=2018-08-01", `{"RecordID":"42"}`, "content-type;host;x-content-sha256;x-date", "48d4ae2438aaaefedd4c40ccaaaa76b4d38b6c6cb1ca686e9cdf0b90ffb35de2"},
	} {
		got := volcengineAuthorization(cred, tc.method, "dns.volcengineapi.com", tc.query, "20261215T120000Z", sha256Hex([]byte(tc.body)))
		if got != "HMAC-SHA256 Credential=example-id/20261215/cn-beijing/dns/request, SignedHeaders="+tc.headers+", Signature="+tc.signature {
			t.Errorf("SDK signature mismatch for %s", tc.method)
		}
	}
}

func TestVolcengineMappingAndRecords(t *testing.T) {
	t.Parallel()
	service, _ := newUIService(t, nil)
	// Each request below must match the public DNS API, including method and parent zone.
	var records []map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		action := q.Get("Action")
		raw, _ := io.ReadAll(r.Body)
		if q.Get("Version") != "2018-08-01" || r.URL.Path != "/" || !strings.HasPrefix(r.Header.Get("Authorization"), "HMAC-SHA256 Credential=rotated-id/") || r.Header.Get("X-Content-Sha256") != sha256Hex(raw) || r.Header.Get("X-Date") == "" {
			t.Error("incorrect request or stale credential")
		}
		var body map[string]any
		if strings.HasPrefix(action, "List") {
			if r.Method != "GET" || len(raw) != 0 {
				t.Error("expected GET")
			}
		} else if r.Method != "POST" || r.Header.Get("Content-Type") != volcengineJSON || json.Unmarshal(raw, &body) != nil {
			t.Error("expected JSON POST")
		}
		reply := map[string]any{"ResponseMetadata": map[string]string{"Action": action}}
		switch action {
		case "ListZones":
			if q.Get("Key") != "volc.test" || q.Get("SearchMode") != "exact" {
				t.Error("inexact zone")
			}
			reply["Result"] = map[string]any{"Zones": []any{map[string]any{"ZoneName": "volc.test", "ZID": 123, "TradeCode": "free_inner", "ProjectName": "team"}}}
		case "ListRecords":
			if q.Get("ZID") != "123" || q.Get("SearchMode") != "exact" || q.Get("Line") != "default" || q.Get("PageNumber") != "1" {
				t.Error("invalid record filters")
			}
			var selected []map[string]any
			for _, item := range records {
				if item["Type"] == q.Get("Type") && item["Host"] == q.Get("Host") {
					selected = append(selected, item)
				}
			}
			reply["Result"] = map[string]any{"TotalCount": len(selected), "Records": selected}
		case "CreateRecord", "UpdateRecord":
			if body["TTL"] != float64(600) || body["Line"] != "default" {
				t.Errorf("wrong free tier payload %v", body)
			}
			if action == "CreateRecord" {
				if body["ZID"] != float64(123) || body["RecordID"] != nil {
					t.Error("create must use ZID")
				}
				body["RecordID"] = body["Value"]
				records = append(records, body)
			} else {
				if body["RecordID"] != "192.0.2.1" || body["ProjectName"] != "team" || body["ZID"] != nil {
					t.Errorf("update selected wrong record %v", body)
				}
				records[0] = body
			}
			reply["Result"] = body
		case "DeleteRecord":
			if body["RecordID"] != "drop" || body["ProjectName"] != "team" || len(records) != 4 {
				t.Error("unexpected TXT removal")
			} else {
				records = records[:3]
			}
		default:
			t.Errorf("unexpected action %s", action)
		}
		_ = json.NewEncoder(w).Encode(reply)
	}))
	defer server.Close()
	service.domestic = newProviderDNSClient(map[string]string{ProviderVolcengine: server.URL})
	call := func(path, body, op, want string) {
		t.Helper()
		res := postRecord(t, service, path, body, "operation/volc-"+op)
		text := res.Body.String()
		if res.Code != 200 || !strings.Contains(text, want) || strings.Contains(text, "example-secret") || strings.Contains(text, "rotated-id") || strings.Contains(text, `"token"`) {
			t.Fatalf("%s status=%d response=%s", op, res.Code, text)
		}
	}
	call("/api/mappings", `{"suffix":"volc.test","provider":"volcengine","access_key_id":"example-id","secret_access_key":"example-secret"}`, "create", `"provider":"volcengine"`)
	call("/api/mappings/volc.test/rotate", `{"confirm":"volc.test","provider":"volcengine","access_key_id":"rotated-id","secret_access_key":"rotated-example-secret"}`, "rotate", `"provider":"volcengine"`)
	call(internalDNSResolvePath, `{"domain":"www.volc.test"}`, "resolve", `"provider":"volcengine"`)
	a := `{"domain":"www.volc.test","name":"www.volc.test","type":"A","content":"192.0.2.1","ttl":60}`
	call(internalDNSEnsurePath, a, "a", "created")
	call(internalDNSEnsurePath, a, "same", "unchanged")
	call(internalDNSEnsurePath, strings.Replace(a, "192.0.2.1", "192.0.2.2", 1), "update", "updated")
	call(internalDNSEnsurePath, `{"domain":"volc.test","name":"@","type":"AAAA","content":"2001:db8::1","ttl":600}`, "aaaa", "created")
	txt := `{"domain":"volc.test","name":"_acme-challenge.volc.test","type":"TXT","content":"drop"`
	call(internalDNSEnsurePath, strings.Replace(txt, "drop", "keep", 1)+`,"ttl":120}`, "keep", "created")
	call(internalDNSEnsurePath, txt+`,"ttl":120}`, "drop", "created")
	call(internalDNSDeletePath, txt+"}", "cleanup", "deleted")
	call(internalDNSDeletePath, txt+"}", "again", "absent")
	call(internalDNSEnsurePath, strings.Replace(txt, "drop", "keep", 1)+`,"ttl":120}`, "preserved", "unchanged")
}

func TestVolcengineOnlyDeletesDefaultLineOnLaterPage(t *testing.T) {
	t.Parallel()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		switch q.Get("Action") {
		case "ListZones":
			io.WriteString(w, `{"ResponseMetadata":{"Action":"ListZones"},"Result":{"Zones":[{"ZoneName":"volc.test","ZID":123}]}}`)
		case "ListRecords":
			id, line := "111", "telecom"
			if q.Get("PageNumber") == "2" {
				id, line = "222", "default"
			}
			io.WriteString(w, `{"ResponseMetadata":{"Action":"ListRecords"},"Result":{"TotalCount":2,"Records":[{"RecordID":"`+id+`","Line":"`+line+`","Host":"@","Type":"TXT","Value":"proof"}]}}`)
		case "DeleteRecord":
			body, _ := io.ReadAll(r.Body)
			if string(body) != `{"RecordID":"222"}` {
				t.Errorf("unexpected removal %s", body)
			}
			io.WriteString(w, `{"ResponseMetadata":{"Action":"DeleteRecord"}}`)
		default:
			t.Errorf("unexpected action %s", q.Get("Action"))
		}
	}))
	defer server.Close()
	client := newProviderDNSClient(map[string]string{ProviderVolcengine: server.URL})
	cred := providerCredential{Provider: ProviderVolcengine, AccessKeyID: "example-id", SecretAccessKey: "example-secret"}
	got, err := client.DeleteTXT(t.Context(), cred, "volc.test", domesticRecord{Type: "TXT", Name: "@", Content: "proof"})
	if err != nil || got != domesticOutcomeDeleted {
		t.Fatalf("cleanup = %q, %v", got, err)
	}
}

func TestVolcengineRejectsUncertainResponses(t *testing.T) {
	t.Parallel()
	for name, body := range map[string]string{
		"wrong-zone":     `{"ResponseMetadata":{"Action":"ListZones"},"Result":{"Zones":[{"ZoneName":"bad.test","ZID":2}]}}`,
		"provider-error": `{"ResponseMetadata":{"Action":"ListZones","Error":{"Code":"example-id","Message":"example-secret"}}}`,
		"missing-list":   `{"ResponseMetadata":{"Action":"ListRecords"},"Result":{}}`,
		"truncated":      `{"ResponseMetadata":{"Action":"ListRecords"},"Result":{"TotalCount":1,"Records":[]}}`,
	} {
		t.Run(name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != "GET" {
					t.Error("mutation after uncertain read")
				}
				if r.URL.Query().Get("Action") == "ListZones" && strings.Contains(body, "ListRecords") {
					io.WriteString(w, `{"ResponseMetadata":{"Action":"ListZones"},"Result":{"Zones":[{"ZoneName":"volc.test","ZID":2}]}}`)
					return
				}
				io.WriteString(w, body)
			}))
			defer server.Close()
			client := newProviderDNSClient(map[string]string{ProviderVolcengine: server.URL})
			cred := providerCredential{Provider: ProviderVolcengine, AccessKeyID: "example-id", SecretAccessKey: "example-secret"}
			_, err := client.Ensure(t.Context(), cred, "volc.test", domesticRecord{Type: "A", Name: "@", Content: "192.0.2.1", TTL: 600})
			if err == nil || strings.Contains(err.Error(), "example-") {
				t.Fatalf("unsafe result %v", err)
			}
		})
	}
}
