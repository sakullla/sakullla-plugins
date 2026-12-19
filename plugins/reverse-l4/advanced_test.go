package reversel4

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	pluginsdk "github.com/sakullla/nginx-reverse-emby/plugin-sdk/go"
)

func TestAdvancedFeaturesPersistAndDispatchToHost(t *testing.T) {
	t.Parallel()
	controller, host := newManagementController(t)

	createBody := `{
		"id":"adv-map",
		"name":"Edge HTTPS",
		"entry_agent_id":"entry-agent",
		"exit_agent_id":"exit-agent",
		"protocol":"tcp",
		"listen_host":"0.0.0.0",
		"listen_port":443,
		"backend_host":"10.0.0.10",
		"backend_port":8443,
		"backends":[
			{"host":"10.0.0.10","port":8443},
			{"host":"10.0.0.11","port":8443}
		],
		"load_balancing":"round_robin",
		"relay_chain":[7,8],
		"proxy_protocol":{"decode":true,"send":true,"trusted_peers":["10.0.0.0/8","192.168.1.1"]},
		"ip_acl":{"allow_cidrs":["203.0.113.0/24"],"deny_cidrs":["203.0.113.99/32"]},
		"sni_hosts":["app.example.com","*.api.example.com"],
		"sni_default":true,
		"access_log_enabled":true,
		"limits":{"max_connections":500,"idle_timeout_seconds":120},
		"note":"Primary ingress",
		"tags":["prod","https","prod"]
	}`
	resp := serveManagement(controller, managementJSONRequest(http.MethodPost, "/api/mappings", createBody))
	if resp.Code != http.StatusOK {
		t.Fatalf("create advanced mapping status=%d body=%s", resp.Code, resp.Body.String())
	}
	decoded := decodeManagement(t, resp)
	if len(decoded.Mappings) != 1 {
		t.Fatalf("mappings = %#v", decoded.Mappings)
	}
	view := decoded.Mappings[0]
	if len(view.Backends) != 2 || view.LoadBalancing != LoadBalancingRoundRobin {
		t.Fatalf("view backends/lb = %#v / %q", view.Backends, view.LoadBalancing)
	}
	if view.ProxyProtocol == nil || !view.ProxyProtocol.Decode || !view.ProxyProtocol.Send || len(view.ProxyProtocol.TrustedPeers) != 2 {
		t.Fatalf("view proxy_protocol = %#v", view.ProxyProtocol)
	}
	if view.IPACL == nil || len(view.IPACL.AllowCIDRs) != 1 || len(view.IPACL.DenyCIDRs) != 1 {
		t.Fatalf("view ip_acl = %#v", view.IPACL)
	}
	if len(view.SNIHosts) != 2 || !view.SNIDefault || !view.AccessLogEnabled {
		t.Fatalf("view sni/log = %v %t %t", view.SNIHosts, view.SNIDefault, view.AccessLogEnabled)
	}
	if view.Limits == nil || view.Limits.MaxConnections != 500 || view.Limits.IdleTimeoutSeconds != 120 {
		t.Fatalf("view limits = %#v", view.Limits)
	}
	if view.Note != "Primary ingress" || len(view.Tags) != 2 || view.CreatedAt == "" || view.UpdatedAt == "" {
		t.Fatalf("view metadata = note:%q tags:%v created:%q updated:%q", view.Note, view.Tags, view.CreatedAt, view.UpdatedAt)
	}

	// Verify host channel.reverse and l4.rule received the extended payloads.
	session := host.session("channel/entry-agent/exit-agent")
	if session == nil || len(session.backends) != 2 || session.loadBalancingStrategy != LoadBalancingRoundRobin {
		t.Fatalf("host session multi-backend = %#v", session)
	}
	rule := host.rule("1")
	if rule == nil || rule.listenMode != "tls_sni" || rule.tuning == nil || !rule.tuning.ProxyProtocol.Decode || !rule.tuning.ProxyProtocol.Send {
		t.Fatalf("host rule tuning/sni = %#v", rule)
	}
	if rule.ipACL == nil || len(rule.ipACL.AllowCIDRs) != 1 || len(rule.ipACL.DenyCIDRs) != 1 {
		t.Fatalf("host rule ip_acl = %#v", rule.ipACL)
	}
	if rule.sniHosts == nil || len(*rule.sniHosts) != 2 || rule.sniDefault == nil || !*rule.sniDefault {
		t.Fatalf("host rule sni = %#v %#v", rule.sniHosts, rule.sniDefault)
	}
	if rule.accessLogEnabled == nil || !*rule.accessLogEnabled {
		t.Fatalf("host rule access_log = %#v", rule.accessLogEnabled)
	}
	if rule.limits == nil || rule.limits.MaxConnections != 500 || rule.limits.IdleTimeoutSeconds != 120 {
		t.Fatalf("host rule limits = %#v", rule.limits)
	}

	// Clearing optional advanced fields on update must explicitly clear them on the host rule.
	host.resetCalls()
	clearBody := `{
		"name":"Edge HTTPS",
		"entry_agent_id":"entry-agent",
		"exit_agent_id":"exit-agent",
		"protocol":"tcp",
		"listen_host":"0.0.0.0",
		"listen_port":443,
		"backend_host":"10.0.0.10",
		"backend_port":8443
	}`
	cleared := serveManagement(controller, managementJSONRequest(http.MethodPost, "/api/mappings/adv-map/update", clearBody))
	if cleared.Code != http.StatusOK {
		t.Fatalf("clear advanced fields status=%d body=%s", cleared.Code, cleared.Body.String())
	}
	updateCall := host.onlyCall(t, pluginsdk.HostRuntimeL4Rule, pluginsdk.L4RuleActionUpdate)
	var ruleUpdate pluginsdk.L4RuleRequest
	if err := json.Unmarshal([]byte(updateCall.Payload), &ruleUpdate); err != nil {
		t.Fatal(err)
	}
	if ruleUpdate.IPACL == nil || len(ruleUpdate.IPACL.AllowCIDRs) != 0 || len(ruleUpdate.IPACL.DenyCIDRs) != 0 {
		t.Fatalf("expected explicit empty IPACL clear, got %#v", ruleUpdate.IPACL)
	}
	if ruleUpdate.Limits == nil || ruleUpdate.Limits.MaxConnections != 0 || ruleUpdate.Limits.IdleTimeoutSeconds != 0 {
		t.Fatalf("expected explicit empty Limits clear, got %#v", ruleUpdate.Limits)
	}
	if ruleUpdate.SNIHosts == nil || len(*ruleUpdate.SNIHosts) != 0 || ruleUpdate.SNIDefault == nil || *ruleUpdate.SNIDefault {
		t.Fatalf("expected explicit SNI clear, got %#v %#v", ruleUpdate.SNIHosts, ruleUpdate.SNIDefault)
	}
	if ruleUpdate.ListenMode != "tcp" {
		t.Fatalf("expected ListenMode=tcp when clearing SNI, got %q", ruleUpdate.ListenMode)
	}
	if ruleUpdate.AccessLogEnabled == nil || *ruleUpdate.AccessLogEnabled {
		t.Fatalf("expected explicit access_log clear, got %#v", ruleUpdate.AccessLogEnabled)
	}
	if host.ruleCount() != 1 || host.executions(pluginsdk.HostRuntimeL4Rule, pluginsdk.L4RuleActionCreate) != 0 {
		t.Fatalf("clearing SNI must update in place without leaking/recreating L4 rules: ruleCount=%d creates=%d",
			host.ruleCount(), host.executions(pluginsdk.HostRuntimeL4Rule, pluginsdk.L4RuleActionCreate))
	}
	clearedRule := host.rule("1")
	if clearedRule == nil || clearedRule.listenMode != "tcp" || clearedRule.sniHosts != nil || clearedRule.sniDefault != nil {
		t.Fatalf("host rule after SNI clear = %#v", clearedRule)
	}
}

func TestActiveSNIToUDPUpdateClearsListenModeInPlace(t *testing.T) {
	t.Parallel()
	controller, host := newManagementController(t)

	createBody := `{
		"id":"sni-to-udp",
		"name":"TLS Service",
		"entry_agent_id":"entry-agent",
		"exit_agent_id":"exit-agent",
		"protocol":"tcp",
		"listen_host":"0.0.0.0",
		"listen_port":443,
		"backend_host":"10.0.0.10",
		"backend_port":8443,
		"sni_hosts":["tls.example.com"],
		"sni_default":true
	}`
	if resp := serveManagement(controller, managementJSONRequest(http.MethodPost, "/api/mappings", createBody)); resp.Code != http.StatusOK {
		t.Fatalf("create status=%d body=%s", resp.Code, resp.Body.String())
	}
	host.resetCalls()

	// Switch active TCP+SNI mapping to UDP (no SNI). Must update existing rule with ListenMode="tcp".
	udpBody := `{
		"name":"UDP Service",
		"entry_agent_id":"entry-agent",
		"exit_agent_id":"exit-agent",
		"protocol":"udp",
		"listen_host":"0.0.0.0",
		"listen_port":443,
		"backend_host":"10.0.0.10",
		"backend_port":5353
	}`
	updated := serveManagement(controller, managementJSONRequest(http.MethodPost, "/api/mappings/sni-to-udp/update", udpBody))
	if updated.Code != http.StatusOK {
		t.Fatalf("switch to udp status=%d body=%s", updated.Code, updated.Body.String())
	}
	if host.ruleCount() != 1 || host.executions(pluginsdk.HostRuntimeL4Rule, pluginsdk.L4RuleActionCreate) != 0 {
		t.Fatalf("switching TCP+SNI to UDP must update in place without fallback create: ruleCount=%d creates=%d",
			host.ruleCount(), host.executions(pluginsdk.HostRuntimeL4Rule, pluginsdk.L4RuleActionCreate))
	}
	rule := host.rule("1")
	if rule == nil || rule.protocol != ProtocolUDP || rule.listenMode != "tcp" || rule.sniHosts != nil || rule.sniDefault != nil {
		t.Fatalf("host rule after TCP+SNI->UDP = %#v", rule)
	}
}

func TestDisableClearAdvancedFieldsAndReenableSynchronizesHostRule(t *testing.T) {
	t.Parallel()
	controller, host := newManagementController(t)

	// Create mapping with all optional L4 fields populated.
	createBody := `{
		"id":"dis-clear",
		"name":"Edge Guarded",
		"entry_agent_id":"entry-agent",
		"exit_agent_id":"exit-agent",
		"protocol":"tcp",
		"listen_host":"0.0.0.0",
		"listen_port":8443,
		"backend_host":"10.0.0.10",
		"backend_port":9443,
		"proxy_protocol":{"decode":true,"send":true,"trusted_peers":["10.0.0.0/8"]},
		"ip_acl":{"allow_cidrs":["203.0.113.0/24"],"deny_cidrs":["203.0.113.9/32"]},
		"sni_hosts":["app.example.com"],
		"sni_default":true,
		"access_log_enabled":true,
		"limits":{"max_connections":300,"idle_timeout_seconds":60}
	}`
	if resp := serveManagement(controller, managementJSONRequest(http.MethodPost, "/api/mappings", createBody)); resp.Code != http.StatusOK {
		t.Fatalf("create status=%d body=%s", resp.Code, resp.Body.String())
	}

	// Disable the mapping.
	if resp := serveManagement(controller, managementJSONRequest(http.MethodPost, "/api/mappings/dis-clear/disable", `{}`)); resp.Code != http.StatusOK {
		t.Fatalf("disable status=%d body=%s", resp.Code, resp.Body.String())
	}

	// Clear all optional L4 fields while disabled.
	clearBody := `{
		"name":"Edge Plain",
		"entry_agent_id":"entry-agent",
		"exit_agent_id":"exit-agent",
		"protocol":"tcp",
		"listen_host":"0.0.0.0",
		"listen_port":8443,
		"backend_host":"10.0.0.10",
		"backend_port":9443
	}`
	if resp := serveManagement(controller, managementJSONRequest(http.MethodPost, "/api/mappings/dis-clear/update", clearBody)); resp.Code != http.StatusOK {
		t.Fatalf("disabled update status=%d body=%s", resp.Code, resp.Body.String())
	}

	// Re-enable must dispatch explicit zero clears and ListenMode="tcp" on l4.rule update.
	host.resetCalls()
	if resp := serveManagement(controller, managementJSONRequest(http.MethodPost, "/api/mappings/dis-clear/enable", `{}`)); resp.Code != http.StatusOK {
		t.Fatalf("re-enable status=%d body=%s", resp.Code, resp.Body.String())
	}
	updateCall := host.onlyCall(t, pluginsdk.HostRuntimeL4Rule, pluginsdk.L4RuleActionUpdate)
	var req pluginsdk.L4RuleRequest
	if err := json.Unmarshal([]byte(updateCall.Payload), &req); err != nil {
		t.Fatal(err)
	}
	if req.Tuning == nil || req.Tuning.ProxyProtocol.Decode || req.Tuning.ProxyProtocol.Send || len(req.Tuning.ProxyProtocol.TrustedPeers) != 0 {
		t.Fatalf("expected explicit empty Tuning clear on re-enable, got %#v", req.Tuning)
	}
	if req.IPACL == nil || len(req.IPACL.AllowCIDRs) != 0 || len(req.IPACL.DenyCIDRs) != 0 {
		t.Fatalf("expected explicit empty IPACL clear on re-enable, got %#v", req.IPACL)
	}
	if req.SNIHosts == nil || len(*req.SNIHosts) != 0 || req.SNIDefault == nil || *req.SNIDefault || req.ListenMode != "tcp" {
		t.Fatalf("expected explicit SNI clear + ListenMode=tcp on re-enable, got hosts=%#v default=%#v mode=%q", req.SNIHosts, req.SNIDefault, req.ListenMode)
	}
	if req.AccessLogEnabled == nil || *req.AccessLogEnabled {
		t.Fatalf("expected explicit AccessLog clear on re-enable, got %#v", req.AccessLogEnabled)
	}
	if req.Limits == nil || req.Limits.MaxConnections != 0 || req.Limits.IdleTimeoutSeconds != 0 {
		t.Fatalf("expected explicit empty Limits clear on re-enable, got %#v", req.Limits)
	}
	if host.ruleCount() != 1 || host.executions(pluginsdk.HostRuntimeL4Rule, pluginsdk.L4RuleActionCreate) != 0 {
		t.Fatalf("re-enable should update existing rule without creating a new one: ruleCount=%d creates=%d",
			host.ruleCount(), host.executions(pluginsdk.HostRuntimeL4Rule, pluginsdk.L4RuleActionCreate))
	}

	// Verify subsequent disable -> enable on the now-basic mapping omits optional v0.17+ clear pointers (legacy-host compatibility).
	if resp := serveManagement(controller, managementJSONRequest(http.MethodPost, "/api/mappings/dis-clear/disable", `{}`)); resp.Code != http.StatusOK {
		t.Fatalf("second disable status=%d body=%s", resp.Code, resp.Body.String())
	}
	host.resetCalls()
	if resp := serveManagement(controller, managementJSONRequest(http.MethodPost, "/api/mappings/dis-clear/enable", `{}`)); resp.Code != http.StatusOK {
		t.Fatalf("second enable status=%d body=%s", resp.Code, resp.Body.String())
	}
	secondCall := host.onlyCall(t, pluginsdk.HostRuntimeL4Rule, pluginsdk.L4RuleActionUpdate)
	var secondReq pluginsdk.L4RuleRequest
	if err := json.Unmarshal([]byte(secondCall.Payload), &secondReq); err != nil {
		t.Fatal(err)
	}
	if secondReq.Tuning != nil || secondReq.IPACL != nil || secondReq.SNIHosts != nil || secondReq.SNIDefault != nil || secondReq.AccessLogEnabled != nil || secondReq.Limits != nil || secondReq.ListenMode != "" {
		t.Fatalf("basic mapping re-enable must omit optional v0.17+ fields, got %#v", secondReq)
	}
}

func TestTelemetryProjectionAndLegacyHostFallback(t *testing.T) {
	t.Parallel()
	controller, host := newManagementController(t)
	created := serveManagement(controller, managementJSONRequest(http.MethodPost, "/api/mappings", `{"id":"tel-map","entry_agent_id":"entry-agent","exit_agent_id":"exit-agent","protocol":"tcp","listen_port":8443,"backend_host":"127.0.0.1","backend_port":9443}`))
	if created.Code != http.StatusOK {
		t.Fatalf("create status=%d body=%s", created.Code, created.Body.String())
	}

	supported := true
	host.mu.Lock()
	host.telemetryBySession = map[string]*pluginsdk.ChannelReverseTelemetry{
		"channel/entry-agent/exit-agent": {
			ActiveConnections: 17,
			BytesIn:           1048576,
			BytesOut:          2097152,
			RTTMS:             24,
			LastActiveAt:      "2026-12-19T10:00:00Z",
		},
	}
	host.healthBySession = map[string]*pluginsdk.ChannelReverseBackendHealth{
		"channel/entry-agent/exit-agent": {
			Reachable:     true,
			LatencyMS:     9,
			ActiveBackend: "127.0.0.1:9443",
			Supported:     &supported,
		},
	}
	host.capsBySession = map[string]*pluginsdk.ChannelReverseCapabilities{
		"channel/entry-agent/exit-agent": {
			Telemetry:    true,
			Probe:        true,
			MultiBackend: true,
		},
	}
	host.mu.Unlock()

	listed := serveManagement(controller, managementRequest(http.MethodGet, "/api/mappings", ""))
	if listed.Code != http.StatusOK {
		t.Fatalf("list status=%d body=%s", listed.Code, listed.Body.String())
	}
	payload := decodeManagement(t, listed)
	if len(payload.Mappings) != 1 || payload.Mappings[0].Telemetry == nil || payload.Mappings[0].Telemetry.ActiveConnections != 17 || payload.Mappings[0].Telemetry.RTTMS != 24 {
		t.Fatalf("telemetry missing from view: %#v", payload.Mappings)
	}
	if payload.Mappings[0].BackendHealth == nil || !payload.Mappings[0].BackendHealth.Reachable || payload.Mappings[0].Capabilities == nil || !payload.Mappings[0].Capabilities.Probe {
		t.Fatalf("health/capabilities missing from view: %#v", payload.Mappings[0])
	}

	// Simulate legacy host rejecting include_telemetry: listing must fall back gracefully.
	host.mu.Lock()
	host.legacyHostNoTelem = true
	host.mu.Unlock()
	fallback := serveManagement(controller, managementRequest(http.MethodGet, "/api/mappings", ""))
	if fallback.Code != http.StatusOK {
		t.Fatalf("legacy fallback status=%d body=%s", fallback.Code, fallback.Body.String())
	}
	fallbackPayload := decodeManagement(t, fallback)
	if len(fallbackPayload.Mappings) != 1 || fallbackPayload.Mappings[0].ChannelState != ChannelOnline || fallbackPayload.Mappings[0].Telemetry != nil {
		t.Fatalf("legacy fallback payload = %#v", fallbackPayload.Mappings)
	}
}

func TestProbeEndpointAndLegacyDegradation(t *testing.T) {
	t.Parallel()
	controller, host := newManagementController(t)
	if resp := serveManagement(controller, managementJSONRequest(http.MethodPost, "/api/mappings", `{"id":"probe-map","entry_agent_id":"entry-agent","exit_agent_id":"exit-agent","protocol":"tcp","listen_port":8443,"backend_host":"127.0.0.1","backend_port":9443}`)); resp.Code != http.StatusOK {
		t.Fatalf("create status=%d body=%s", resp.Code, resp.Body.String())
	}

	// Normal probe succeeds.
	probed := serveManagement(controller, managementJSONRequest(http.MethodPost, "/api/mappings/probe-map/probe", `{}`))
	if probed.Code != http.StatusOK {
		t.Fatalf("probe status=%d body=%s", probed.Code, probed.Body.String())
	}
	payload := decodeManagement(t, probed)
	if payload.Probe == nil || !payload.Probe.Reachable || !payload.Probe.Supported || payload.Probe.LatencyMS != 12 {
		t.Fatalf("probe result = %#v", payload.Probe)
	}

	// Read-only actor may run diagnostic probe.
	readOnlyReq := managementJSONRequest(http.MethodPost, "/api/mappings/probe-map/probe", `{}`)
	readOnlyReq.Header.Set(pluginsdk.HeaderPluginCanWrite, "false")
	roProbe := serveManagement(controller, readOnlyReq)
	if roProbe.Code != http.StatusOK {
		t.Fatalf("read-only probe status=%d body=%s", roProbe.Code, roProbe.Body.String())
	}

	// Legacy host rejecting probe degrades cleanly to Supported=false instead of 500.
	host.mu.Lock()
	host.legacyHostNoProbe = true
	host.mu.Unlock()
	degraded := serveManagement(controller, managementJSONRequest(http.MethodPost, "/api/mappings/probe-map/probe", `{}`))
	if degraded.Code != http.StatusOK {
		t.Fatalf("legacy probe status=%d body=%s", degraded.Code, degraded.Body.String())
	}
	degradedPayload := decodeManagement(t, degraded)
	if degradedPayload.Probe == nil || degradedPayload.Probe.Supported || degradedPayload.Probe.Reachable {
		t.Fatalf("expected degraded probe result, got %#v", degradedPayload.Probe)
	}
}

func TestCanWriteHeaderProjectionAndEnforcement(t *testing.T) {
	t.Parallel()
	controller, _ := newManagementController(t)

	// Create one mapping as admin first.
	if resp := serveManagement(controller, managementJSONRequest(http.MethodPost, "/api/mappings", `{"id":"perm-map","entry_agent_id":"entry-agent","exit_agent_id":"exit-agent","protocol":"tcp","listen_port":8443,"backend_host":"127.0.0.1","backend_port":9443}`)); resp.Code != http.StatusOK {
		t.Fatalf("seed create status=%d body=%s", resp.Code, resp.Body.String())
	}

	for _, headerVal := range []string{"false", "0", "no", "unexpected-value"} {
		t.Run("can-write-"+headerVal, func(t *testing.T) {
			listReq := managementRequest(http.MethodGet, "/api/mappings", "")
			listReq.Header.Set(pluginsdk.HeaderPluginCanWrite, headerVal)
			listed := serveManagement(controller, listReq)
			if listed.Code != http.StatusOK {
				t.Fatalf("list status=%d body=%s", listed.Code, listed.Body.String())
			}
			decoded := decodeManagement(t, listed)
			if !decoded.Access.CanRead || decoded.Access.CanWrite {
				t.Fatalf("access for %q = %+v, want CanRead=true CanWrite=false", headerVal, decoded.Access)
			}

			for _, tc := range []struct {
				path string
				body string
			}{
				{"/api/mappings", `{"entry_agent_id":"entry-agent","exit_agent_id":"exit-agent","protocol":"tcp","listen_port":8444,"backend_host":"127.0.0.1","backend_port":9443}`},
				{"/api/mappings/perm-map/update", `{"entry_agent_id":"entry-agent","exit_agent_id":"exit-agent","protocol":"tcp","listen_port":8445,"backend_host":"127.0.0.1","backend_port":9443}`},
				{"/api/mappings/perm-map/disable", `{}`},
				{"/api/mappings/perm-map/enable", `{}`},
				{"/api/mappings/perm-map/delete", `{"confirm":"perm-map"}`},
			} {
				req := managementJSONRequest(http.MethodPost, tc.path, tc.body)
				req.Header.Set(pluginsdk.HeaderPluginCanWrite, headerVal)
				res := serveManagement(controller, req)
				if res.Code != http.StatusForbidden {
					t.Fatalf("%s with %q status=%d, want 403", tc.path, headerVal, res.Code)
				}
			}
		})
	}
}

func TestStrictValidationDuplicatesTrailingJSONAndPortConflicts(t *testing.T) {
	t.Parallel()
	controller, _ := newManagementController(t)

	// Duplicate relay hops rejected.
	dupRelay := serveManagement(controller, managementJSONRequest(http.MethodPost, "/api/mappings",
		`{"entry_agent_id":"entry-agent","exit_agent_id":"exit-agent","protocol":"tcp","listen_port":8443,"backend_host":"127.0.0.1","backend_port":9443,"relay_chain":[7,8,7]}`))
	if dupRelay.Code != http.StatusBadRequest {
		t.Fatalf("duplicate relay status=%d body=%s", dupRelay.Code, dupRelay.Body.String())
	}

	// Host with embedded port rejected on both backend_host and listen_host.
	for _, body := range []string{
		`{"entry_agent_id":"entry-agent","exit_agent_id":"exit-agent","protocol":"tcp","listen_port":8443,"backend_host":"127.0.0.1:80","backend_port":9443}`,
		`{"entry_agent_id":"entry-agent","exit_agent_id":"exit-agent","protocol":"tcp","listen_host":"127.0.0.1:8443","listen_port":8443,"backend_host":"127.0.0.1","backend_port":9443}`,
		`{"entry_agent_id":"entry-agent","exit_agent_id":"exit-agent","protocol":"udp","listen_port":8443,"backend_host":"127.0.0.1","backend_port":9443,"sni_hosts":["app.example.com"]}`,
		`{"entry_agent_id":"entry-agent","exit_agent_id":"exit-agent","protocol":"tcp","listen_port":8443,"backend_host":"127.0.0.1","backend_port":9443,"ip_acl":{"allow_cidrs":["not-a-cidr"]}}`,
	} {
		res := serveManagement(controller, managementJSONRequest(http.MethodPost, "/api/mappings", body))
		if res.Code != http.StatusBadRequest {
			t.Fatalf("invalid body %s status=%d, want 400", body, res.Code)
		}
	}

	// Trailing JSON rejected.
	trailing := serveManagement(controller, managementJSONRequest(http.MethodPost, "/api/mappings",
		`{"entry_agent_id":"entry-agent","exit_agent_id":"exit-agent","protocol":"tcp","listen_port":8443,"backend_host":"127.0.0.1","backend_port":9443}{"extra":true}`))
	if trailing.Code != http.StatusBadRequest {
		t.Fatalf("trailing JSON status=%d body=%s", trailing.Code, trailing.Body.String())
	}

	// Port conflict detection: seed 0.0.0.0:8443 TCP on entry-agent.
	seed := serveManagement(controller, managementJSONRequest(http.MethodPost, "/api/mappings",
		`{"id":"first-map","entry_agent_id":"entry-agent","exit_agent_id":"exit-agent","protocol":"tcp","listen_host":"0.0.0.0","listen_port":8443,"backend_host":"127.0.0.1","backend_port":9443}`))
	if seed.Code != http.StatusOK {
		t.Fatalf("seed status=%d body=%s", seed.Code, seed.Body.String())
	}

	// Same port on 0.0.0.0 or specific IPv4 127.0.0.1 must conflict (409).
	for _, hostAddr := range []string{"0.0.0.0", "127.0.0.1"} {
		conflict := serveManagement(controller, managementJSONRequest(http.MethodPost, "/api/mappings",
			fmt.Sprintf(`{"entry_agent_id":"entry-agent","exit_agent_id":"exit-agent","protocol":"tcp","listen_host":%q,"listen_port":8443,"backend_host":"127.0.0.1","backend_port":9444}`, hostAddr)))
		if conflict.Code != http.StatusConflict || !strings.Contains(conflict.Body.String(), "first-map") {
			t.Fatalf("conflict host=%q status=%d body=%s", hostAddr, conflict.Code, conflict.Body.String())
		}
	}

	// Same port on UDP does NOT conflict.
	udpSamePort := serveManagement(controller, managementJSONRequest(http.MethodPost, "/api/mappings",
		`{"id":"udp-ok","entry_agent_id":"entry-agent","exit_agent_id":"exit-agent","protocol":"udp","listen_host":"0.0.0.0","listen_port":8443,"backend_host":"127.0.0.1","backend_port":5353}`))
	if udpSamePort.Code != http.StatusOK {
		t.Fatalf("udp same port status=%d body=%s", udpSamePort.Code, udpSamePort.Body.String())
	}

	// Disjoint SNI hosts on the same TCP port (443) may coexist; overlapping SNI conflicts.
	sni1 := serveManagement(controller, managementJSONRequest(http.MethodPost, "/api/mappings",
		`{"id":"sni-a","entry_agent_id":"entry-agent","exit_agent_id":"exit-agent","protocol":"tcp","listen_port":443,"backend_host":"127.0.0.1","backend_port":8443,"sni_hosts":["a.example.com"]}`))
	if sni1.Code != http.StatusOK {
		t.Fatalf("sni-a status=%d body=%s", sni1.Code, sni1.Body.String())
	}
	sni2 := serveManagement(controller, managementJSONRequest(http.MethodPost, "/api/mappings",
		`{"id":"sni-b","entry_agent_id":"entry-agent","exit_agent_id":"exit-agent","protocol":"tcp","listen_port":443,"backend_host":"127.0.0.1","backend_port":8444,"sni_hosts":["b.example.com"]}`))
	if sni2.Code != http.StatusOK {
		t.Fatalf("sni-b disjoint SNI status=%d body=%s", sni2.Code, sni2.Body.String())
	}
	sniDup := serveManagement(controller, managementJSONRequest(http.MethodPost, "/api/mappings",
		`{"id":"sni-dup","entry_agent_id":"entry-agent","exit_agent_id":"exit-agent","protocol":"tcp","listen_port":443,"backend_host":"127.0.0.1","backend_port":8445,"sni_hosts":["A.EXAMPLE.COM"]}`))
	if sniDup.Code != http.StatusConflict {
		t.Fatalf("overlapping SNI status=%d body=%s, want 409", sniDup.Code, sniDup.Body.String())
	}
}

func TestCreatePermanentRuleFailureCleansUpOrphanChannel(t *testing.T) {
	t.Parallel()
	host := newFakeHostRuntime(t)
	host.rejectRuleCreateMessage = "port 8443 already bound"
	service := newOrchestrationService(t, host)

	_, err := service.Create(t.Context(), orchestrationMapping("orphan-test", ProtocolTCP))
	if !errors.Is(err, ErrHostRejectedRequest) {
		t.Fatalf("create error = %v, want ErrHostRejectedRequest", err)
	}
	if host.sessionCount() != 0 {
		t.Fatalf("orphan channel was not cleaned up: sessionCount=%d", host.sessionCount())
	}
	if host.executions(pluginsdk.HostRuntimeChannelReverse, pluginsdk.ChannelReverseActionTeardown) != 1 {
		t.Fatalf("expected deterministic teardown execution, got %d", host.executions(pluginsdk.HostRuntimeChannelReverse, pluginsdk.ChannelReverseActionTeardown))
	}
}

func TestStatusesEnforcesBoundedConcurrency(t *testing.T) {
	t.Parallel()
	host := newFakeHostRuntime(t)
	service := newOrchestrationService(t, host)

	const total = 24
	for i := 0; i < total; i++ {
		m := Mapping{
			ID:           fmt.Sprintf("m-%02d", i),
			EntryAgentID: fmt.Sprintf("entry-%02d", i),
			ExitAgentID:  fmt.Sprintf("exit-%02d", i),
			Protocol:     ProtocolTCP,
			ListenPort:   12000 + i,
			BackendHost:  "127.0.0.1",
			BackendPort:  9000 + i,
		}
		if _, err := service.Create(t.Context(), m); err != nil {
			t.Fatalf("create %d: %v", i, err)
		}
	}

	host.mu.Lock()
	host.statusDelay = 25 * time.Millisecond
	host.inFlightStatuses = 0
	host.maxInFlightStatuses = 0
	host.mu.Unlock()

	statuses, err := service.Statuses(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(statuses) != total {
		t.Fatalf("statuses len = %d, want %d", len(statuses), total)
	}
	for _, st := range statuses {
		if st.ChannelState != ChannelOnline {
			t.Fatalf("mapping %s state = %q, want online", st.ID, st.ChannelState)
		}
	}
	host.mu.Lock()
	peak := host.maxInFlightStatuses
	host.mu.Unlock()
	if peak == 0 || peak > maxConcurrentHostLookups {
		t.Fatalf("max concurrent status lookups = %d, want in 1..%d", peak, maxConcurrentHostLookups)
	}
}

func TestSortMappingsStableByCreatedAtAndLegacyFallback(t *testing.T) {
	t.Parallel()
	items := []Mapping{
		{ID: "zz-first", Name: "First", CreatedAt: "2026-12-19T10:00:01Z"},
		{ID: "aa-third", Name: "Third", CreatedAt: "2026-12-19T10:00:03Z"},
		{ID: "mm-second", Name: "Second", CreatedAt: "2026-12-19T10:00:02Z"},
		{ID: "legacy-b", Name: "Beta"},
		{ID: "legacy-a", Name: "Alpha"},
	}
	sortMappings(items)
	got := []string{items[0].ID, items[1].ID, items[2].ID, items[3].ID, items[4].ID}
	want := []string{"legacy-a", "legacy-b", "zz-first", "mm-second", "aa-third"}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("sorted order = %v, want %v", got, want)
		}
	}
}

func TestNotFoundResponsesUseStandardEnglish(t *testing.T) {
	t.Parallel()
	controller, _ := newManagementController(t)
	api404 := serveManagement(controller, managementRequest(http.MethodGet, "/api/unknown", ""))
	if api404.Code != http.StatusNotFound || strings.Contains(api404.Body.String(), "未找到") {
		t.Fatalf("api 404 = %d %s", api404.Code, api404.Body.String())
	}
	page404 := serveManagement(controller, managementRequest(http.MethodGet, "/does-not-exist", ""))
	if page404.Code != http.StatusNotFound || strings.Contains(page404.Body.String(), "未找到") {
		t.Fatalf("page 404 = %d %s", page404.Code, page404.Body.String())
	}
}

func TestLegacyV016HostGenericInvalidRequestDegradesStatusAndProbe(t *testing.T) {
	t.Parallel()
	controller, host := newManagementController(t)
	if resp := serveManagement(controller, managementJSONRequest(http.MethodPost, "/api/mappings", `{"id":"v16-map","entry_agent_id":"entry-agent","exit_agent_id":"exit-agent","protocol":"tcp","listen_port":8443,"backend_host":"127.0.0.1","backend_port":9443}`)); resp.Code != http.StatusOK {
		t.Fatalf("create status=%d body=%s", resp.Code, resp.Body.String())
	}

	// Real v0.16 hosts return the generic error "plugin host resource request is invalid"
	// for both status(include_telemetry=true) and action="probe".
	host.mu.Lock()
	host.legacyV016Host = true
	host.mu.Unlock()

	listed := serveManagement(controller, managementRequest(http.MethodGet, "/api/mappings", ""))
	if listed.Code != http.StatusOK {
		t.Fatalf("v0.16 list status=%d body=%s", listed.Code, listed.Body.String())
	}
	listPayload := decodeManagement(t, listed)
	if len(listPayload.Mappings) != 1 || listPayload.Mappings[0].ChannelState != ChannelOnline || listPayload.Mappings[0].LastError != "" || listPayload.Mappings[0].Telemetry != nil {
		t.Fatalf("v0.16 list should retry without include_telemetry and report online, got %#v", listPayload.Mappings)
	}

	probed := serveManagement(controller, managementJSONRequest(http.MethodPost, "/api/mappings/v16-map/probe", `{}`))
	if probed.Code != http.StatusOK {
		t.Fatalf("v0.16 probe status=%d body=%s", probed.Code, probed.Body.String())
	}
	probePayload := decodeManagement(t, probed)
	if probePayload.Probe == nil || probePayload.Probe.Supported || probePayload.Probe.Reachable || probePayload.Probe.ChannelState != ChannelOnline {
		t.Fatalf("v0.16 probe should degrade to Supported=false with observed ChannelOnline, got %#v", probePayload.Probe)
	}
}

func TestHostCapabilityRejectionReturns400WithCapabilityMessage(t *testing.T) {
	t.Parallel()
	controller, host := newManagementController(t)

	host.mu.Lock()
	host.rejectRuleCreateMessage = "plugin host resource request is invalid: target agent does not support l4.rule.acl.v1"
	host.mu.Unlock()
	aclResp := serveManagement(controller, managementJSONRequest(http.MethodPost, "/api/mappings",
		`{"id":"acl-legacy","entry_agent_id":"entry-agent","exit_agent_id":"exit-agent","protocol":"tcp","listen_port":8443,"backend_host":"127.0.0.1","backend_port":9443,"ip_acl":{"allow_cidrs":["203.0.113.0/24"]}}`))
	if aclResp.Code != http.StatusBadRequest || !strings.Contains(aclResp.Body.String(), "l4.rule.acl.v1") {
		t.Fatalf("l4.rule.acl.v1 rejection status=%d body=%s, want 400 with capability message", aclResp.Code, aclResp.Body.String())
	}

	host.mu.Lock()
	host.rejectRuleCreateMessage = ""
	host.rejectChannelEnsureMessage = "plugin host resource request is invalid: exit agent does not support channel.reverse.v2"
	host.mu.Unlock()
	mbResp := serveManagement(controller, managementJSONRequest(http.MethodPost, "/api/mappings",
		`{"id":"mb-legacy","entry_agent_id":"entry-agent","exit_agent_id":"exit-agent","protocol":"tcp","listen_port":8444,"backend_host":"127.0.0.1","backend_port":9443,"backends":[{"host":"127.0.0.1","port":9443},{"host":"127.0.0.2","port":9443}]}`))
	if mbResp.Code != http.StatusBadRequest || !strings.Contains(mbResp.Body.String(), "channel.reverse.v2") {
		t.Fatalf("channel.reverse.v2 rejection status=%d body=%s, want 400 with capability message", mbResp.Code, mbResp.Body.String())
	}
}

func TestProbeTimeoutReturns504AndV17OperationIDErrorDegradesCleanly(t *testing.T) {
	t.Parallel()
	if got := mappingHTTPStatus(context.DeadlineExceeded); got != http.StatusGatewayTimeout {
		t.Fatalf("mappingHTTPStatus(DeadlineExceeded) = %d, want 504", got)
	}
	if msg := publicMappingError(context.DeadlineExceeded); msg != "host operation timed out" {
		t.Fatalf("publicMappingError(DeadlineExceeded) = %q, want host operation timed out", msg)
	}
	v17Err := fmt.Errorf("%w: host rejected the channel.reverse operation: host resource operation id is required", ErrHostRejectedRequest)
	if !isUnsupportedProbeError(v17Err) {
		t.Fatalf("expected v1.7.10 operation-id-required error to be recognized as unsupported probe")
	}
}
