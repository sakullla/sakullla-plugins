package hostfixture

import (
	"net/http"
	"net/http/httptest"
	"testing"

	pluginsdk "github.com/sakullla/nginx-reverse-emby/plugin-sdk/go"
)

func TestSDKv017L4RuleAndChannelReverseContracts(t *testing.T) {
	t.Parallel()

	sniHosts := []string{"app.example.com", "*.svc.example.com"}
	sniDefault := true
	accessLog := true
	ruleReq := pluginsdk.L4RuleRequest{
		Action:     pluginsdk.L4RuleActionCreate,
		AgentID:    "entry-1",
		Protocol:   pluginsdk.L4RuleProtocolTCP,
		ListenHost: "0.0.0.0",
		ListenPort: 443,
		ListenMode: "tls_sni",
		Backends:   []pluginsdk.L4RuleBackend{{Host: "127.0.0.1", Port: 6001}},
		Tuning: &pluginsdk.L4RuleTuning{
			ProxyProtocol: pluginsdk.L4RuleProxyProtocolTuning{
				Decode:       true,
				Send:         true,
				TrustedPeers: []string{"10.0.0.0/8", "192.168.1.1"},
			},
		},
		SNIHosts:         &sniHosts,
		SNIDefault:       &sniDefault,
		AccessLogEnabled: &accessLog,
		IPACL: &pluginsdk.L4RuleIPACL{
			AllowCIDRs: []string{"203.0.113.0/24"},
			DenyCIDRs:  []string{"203.0.113.9/32"},
		},
		Limits: &pluginsdk.L4RuleLimits{
			MaxConnections:     200,
			IdleTimeoutSeconds: 90,
		},
	}
	if err := ruleReq.Validate(); err != nil {
		t.Fatalf("valid L4RuleRequest failed: %v", err)
	}

	udpSNI := ruleReq
	udpSNI.Protocol = pluginsdk.L4RuleProtocolUDP
	if err := udpSNI.Validate(); err == nil {
		t.Fatal("expected UDP L4RuleRequest with SNI to fail closed")
	}

	badCIDR := ruleReq
	badCIDR.IPACL = &pluginsdk.L4RuleIPACL{AllowCIDRs: []string{"invalid-cidr"}}
	if err := badCIDR.Validate(); err == nil {
		t.Fatal("expected invalid CIDR in IPACL to fail closed")
	}

	channelEnsure := pluginsdk.ChannelReverseRequest{
		Action:       pluginsdk.ChannelReverseActionEnsure,
		EntryAgentID: "entry-1",
		ExitAgentID:  "exit-1",
		Protocol:     pluginsdk.L4RuleProtocolTCP,
		BackendHost:  "10.0.0.1",
		BackendPort:  8080,
		Backends: []pluginsdk.ChannelReverseBackend{
			{Host: "10.0.0.1", Port: 8080},
			{Host: "10.0.0.2", Port: 8080},
		},
		LoadBalancingStrategy: pluginsdk.ChannelReverseLBStrategyRoundRobin,
	}
	if err := channelEnsure.Validate(); err != nil {
		t.Fatalf("valid multi-backend ChannelReverseRequest failed: %v", err)
	}

	probeReq := pluginsdk.ChannelReverseRequest{
		Action:           pluginsdk.ChannelReverseActionProbe,
		SessionRef:       "channel/entry-1/exit-1",
		Protocol:         pluginsdk.L4RuleProtocolTCP,
		BackendHost:      "10.0.0.1",
		BackendPort:      8080,
		IncludeTelemetry: true,
	}
	if err := probeReq.Validate(); err != nil {
		t.Fatalf("valid probe ChannelReverseRequest failed: %v", err)
	}

	supported := true
	resp := pluginsdk.ChannelReverseResponse{
		SessionRef: "channel/entry-1/exit-1",
		State:      pluginsdk.ChannelReverseStateOnline,
		BridgeHost: "127.0.0.1",
		BridgePort: 6001,
		Telemetry: &pluginsdk.ChannelReverseTelemetry{
			ActiveConnections: 4,
			BytesIn:           1024,
			BytesOut:          2048,
			RTTMS:             15,
		},
		BackendHealth: &pluginsdk.ChannelReverseBackendHealth{
			Reachable:     true,
			LatencyMS:     5,
			ActiveBackend: "10.0.0.1:8080",
			Supported:     &supported,
		},
		Capabilities: &pluginsdk.ChannelReverseCapabilities{
			Telemetry:    true,
			Probe:        true,
			MultiBackend: true,
		},
	}
	if err := resp.Validate(); err != nil {
		t.Fatalf("valid ChannelReverseResponse failed: %v", err)
	}
}

func TestSDKv017PluginCanWriteProjection(t *testing.T) {
	t.Parallel()
	cases := []struct {
		header  string
		wantCan bool
		wantHas bool
	}{
		{"", false, false},
		{"true", true, true},
		{"1", true, true},
		{"false", false, true},
		{"0", false, true},
		{"garbage", false, true},
	}
	for _, tc := range cases {
		req := httptest.NewRequest(http.MethodGet, "/api/mappings", nil)
		if tc.header != "" {
			req.Header.Set(pluginsdk.HeaderPluginCanWrite, tc.header)
		}
		can, has := pluginsdk.PluginCanWrite(req)
		if can != tc.wantCan || has != tc.wantHas {
			t.Fatalf("header=%q got=(%t,%t) want=(%t,%t)", tc.header, can, has, tc.wantCan, tc.wantHas)
		}
	}
}
