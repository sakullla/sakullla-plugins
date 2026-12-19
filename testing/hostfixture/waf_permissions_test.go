package hostfixture

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	pluginsdk "github.com/sakullla/nginx-reverse-emby/plugin-sdk/go"
	"gopkg.in/yaml.v3"
)

func TestWAFArtifactImportsStayWithinManifestPermissions(t *testing.T) {
	if pluginsdk.PolicyV1MaxInitFrameBytes != 1<<20 {
		t.Fatalf("PolicyV1MaxInitFrameBytes = %d, want 1 MiB", pluginsdk.PolicyV1MaxInitFrameBytes)
	}
	if pluginsdk.PolicyV1MaxMemoryBytes != 32<<20 {
		t.Fatalf("PolicyV1MaxMemoryBytes = %d, want 32 MiB", pluginsdk.PolicyV1MaxMemoryBytes)
	}

	root, err := hostfixtureRepositoryRoot()
	if err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(filepath.Join(root, "plugins", "waf", "plugin.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	var manifest pluginsdk.Manifest
	if err := yaml.Unmarshal(raw, &manifest); err != nil {
		t.Fatal(err)
	}
	grants := make([]string, 0, len(manifest.Permissions))
	for _, permission := range manifest.Permissions {
		grants = append(grants, permission.Name)
	}
	artifact := buildWAFArtifact(t)
	if err := pluginsdk.ValidatePolicyV1WASMForHost(artifact, pluginsdk.PolicyV1MaxMemoryBytes, grants, grants, policyHostImports()); err != nil {
		t.Fatalf("signed WAF permissions cannot admit its release artifact: %v", err)
	}

	// Verify real host initialization and enforcement with exact plugin.yaml
	// permissions, realistic >4 KiB browser headers, explicit HTTP method, and a custom query rule.
	largeHeaders := []byte("user-agent:Mozilla/5.0\ncookie:" + strings.Repeat("k=v;", 1500))
	if len(largeHeaders) <= 4096 {
		t.Fatalf("test headers must exceed 4 KiB output frame limit, got %d", len(largeHeaders))
	}
	config := []byte(`{"default_mode":"observe","custom_rules":[{"id":"sss3232","conditions":[{"field":"query","operator":"contains","value":"323232"}]}]}`)
	session, status := startWAFArtifact(t, artifact, wafArtifactOptions{
		config:   config,
		grants:   grants,
		method:   "POST",
		path:     "/",
		query:    "q=323232",
		headers:  largeHeaders,
		complete: true,
		overlay:  []byte(`{"mode":"deny"}`),
	})
	defer session.Close()
	if status != pluginsdk.PolicyStatusOK {
		t.Fatalf("nre_policy_init with manifest permissions = status %d, want OK", status)
	}
	if action := session.Evaluate(); action != pluginsdk.PolicyActionDeny {
		t.Fatalf("evaluate with manifest permissions + deny overlay + large headers = action %d, want Deny", action)
	}

	// Assert exact 15-key structured JSON event payload (replacing legacy pipe-delimited format).
	var rawMap map[string]any
	if err := json.Unmarshal(session.lastPayload, &rawMap); err != nil {
		t.Fatalf("event payload is not valid JSON: %v (%q)", err, string(session.lastPayload))
	}
	requiredKeys := []string{
		"site", "rule_id", "rule_ids", "digest", "disposition",
		"reason", "method", "target", "category", "score",
		"matched_sample", "request_id", "status_code", "retry_after", "block_message",
	}
	if len(rawMap) != len(requiredKeys) {
		t.Fatalf("event payload key count = %d, want %d; payload=%s", len(rawMap), len(requiredKeys), string(session.lastPayload))
	}
	for _, key := range requiredKeys {
		if _, exists := rawMap[key]; !exists {
			t.Fatalf("event payload missing required key %q; payload=%s", key, string(session.lastPayload))
		}
	}
	var payload wafEventPayload
	if err := json.Unmarshal(session.lastPayload, &payload); err != nil {
		t.Fatalf("unmarshal structured event payload: %v", err)
	}
	if payload.Site != "site-a" ||
		payload.RuleID != "sss3232" ||
		payload.RuleIDs != "sss3232" ||
		len(payload.Digest) != 16 ||
		payload.Disposition != "deny" ||
		payload.Reason != "rule_matched" ||
		payload.Method != "POST" ||
		payload.Target != "query" ||
		payload.Category != "custom" ||
		payload.Score != 5 ||
		payload.MatchedSample != "q=323232" ||
		payload.RequestID != "waf-request-1" ||
		payload.StatusCode != 403 ||
		payload.RetryAfter != 0 ||
		payload.BlockMessage != "" {
		t.Fatalf("unexpected structured deny payload: %+v (raw=%s)", payload, string(session.lastPayload))
	}
	// Verify zero cookie secret leakage in event payload.
	if strings.Contains(string(session.lastPayload), "k=v;") {
		t.Fatalf("event payload leaked cookie header value: %s", string(session.lastPayload))
	}

	// Verify 0 atomic-state and 0 monotonic-clock host calls when no rate rules / adaptive_ban are enabled.
	for _, hostFn := range []string{
		pluginsdk.PolicyHostStateGet,
		pluginsdk.PolicyHostStatePut,
		pluginsdk.PolicyHostStateCAS,
		pluginsdk.PolicyHostMonotonicNow,
	} {
		if calls := session.HostCalls(hostFn); calls != 0 {
			t.Fatalf("%s host calls = %d without rate rules / adaptive_ban, want 0", hostFn, calls)
		}
	}

	// Missing required base real host permission must still fail closed on init.
	for _, missing := range []string{"http.inspect", "event.emit", string(pluginsdk.CapabilityPolicyTrustedSource)} {
		reduced := removeGrant(grants, missing)
		s, deniedStatus := startWAFArtifact(t, artifact, wafArtifactOptions{
			config:   config,
			grants:   reduced,
			path:     "/",
			complete: true,
		})
		s.Close()
		if deniedStatus != pluginsdk.PolicyStatusPermissionDenied {
			t.Fatalf("missing %q init status = %d, want PermissionDenied", missing, deniedStatus)
		}
	}

	// Without rate rules or adaptive_ban, legacy hosts lacking rate-limit scopes still initialize cleanly.
	for _, optional := range []string{"policy.read", "policy.atomic-state", "policy.monotonic-clock"} {
		reduced := removeGrant(grants, optional)
		s, okStatus := startWAFArtifact(t, artifact, wafArtifactOptions{
			config:   config,
			grants:   reduced,
			path:     "/",
			complete: true,
		})
		s.Close()
		if okStatus != pluginsdk.PolicyStatusOK {
			t.Fatalf("without rate policy, missing %q init status = %d, want OK", optional, okStatus)
		}
	}

	// With active rate rules or adaptive_ban, missing any rate-limit scope must fail closed with PermissionDenied.
	rateConfigs := map[string][]byte{
		"rate_rules":   []byte(`{"default_mode":"deny","rate_rules":[{"id":"rl-login","path_prefix":"/login","qps":2,"burst":2}]}`),
		"adaptive_ban": []byte(`{"default_mode":"deny","adaptive_ban":{"enabled":true,"window_sec":60,"violation_threshold":3,"ban_durations_sec":[60]}}`),
	}
	for cfgName, rateCfg := range rateConfigs {
		for _, missing := range []string{"policy.read", "policy.atomic-state", "policy.monotonic-clock"} {
			reduced := removeGrant(grants, missing)
			s, deniedStatus := startWAFArtifact(t, artifact, wafArtifactOptions{
				config:   rateCfg,
				grants:   reduced,
				path:     "/login",
				complete: true,
			})
			s.Close()
			if deniedStatus != pluginsdk.PolicyStatusPermissionDenied {
				t.Fatalf("%s with missing %q init status = %d, want PermissionDenied", cfgName, missing, deniedStatus)
			}
		}
	}
}

func removeGrant(grants []string, target string) []string {
	out := make([]string, 0, len(grants))
	for _, g := range grants {
		if g != target {
			out = append(out, g)
		}
	}
	return out
}
