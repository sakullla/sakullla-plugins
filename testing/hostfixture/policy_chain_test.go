package hostfixture

import (
	"errors"
	"testing"

	pluginsdk "github.com/sakullla/nginx-reverse-emby/plugin-sdk/go"
)

func TestPolicyChainCanonicalArtifactsFailClosedWithoutCapabilities(t *testing.T) {
	ipArtifact := buildIPPolicyArtifact(t)
	rateArtifact := buildRateLimitArtifact(t)
	wafArtifact := buildWAFArtifact(t)
	for name, artifact := range map[string][]byte{
		"ip-policy":  ipArtifact,
		"rate-limit": rateArtifact,
		"waf":        wafArtifact,
	} {
		if err := pluginsdk.ValidatePolicyV1WASM(artifact, pluginsdk.PolicyV1MaxMemoryBytes); err != nil {
			t.Fatalf("%s canonical ABI validation: %v", name, err)
		}
	}

	var sessions []*policyArtifactSession
	defer func() {
		for _, session := range sessions {
			session.Close()
		}
	}()
	ipSession, ipStatus := startWAFArtifact(t, ipArtifact, ipPolicyOptions())
	sessions = append(sessions, ipSession)
	results := []PolicyArtifactInit{{Stage: "ip-policy", Status: ipStatus}}
	for _, stage := range []struct {
		name     string
		artifact []byte
		config   []byte
	}{
		{name: "rate-limit", artifact: rateArtifact, config: []byte(`{"enabled":true}`)},
		{name: "waf", artifact: wafArtifact, config: []byte(`{"default_mode":"deny"}`)},
	} {
		session, status := initPolicyArtifact(t, stage.artifact, stage.config, "/", nil, true)
		sessions = append(sessions, session)
		results = append(results, PolicyArtifactInit{Stage: stage.name, Status: status})
	}
	ipStatus, rateStatus, wafStatus := results[0].Status, results[1].Status, results[2].Status
	if ipStatus != pluginsdk.PolicyStatusOK {
		t.Fatalf("IP artifact with current trusted-source/dataset capabilities status = %d", ipStatus)
	}
	if rateStatus != pluginsdk.PolicyStatusPermissionDenied {
		t.Fatalf("rate artifact without monotonic/atomic capabilities status = %d, want PermissionDenied", rateStatus)
	}
	if wafStatus != pluginsdk.PolicyStatusOK {
		t.Fatalf("WAF artifact canonical init status = %d", wafStatus)
	}
	err := GateCanonicalPolicyChain(results)
	if !errors.Is(err, ErrCanonicalPolicyChainUnavailable) {
		t.Fatalf("release chain did not fail closed: %v", err)
	}
	for index, session := range sessions {
		if session.evaluateCount != 0 || session.eventCount != 0 || session.statePutCount != 0 {
			t.Fatalf("stage %s ran before init gate: evaluates=%d events=%d state_puts=%d", results[index].Stage, session.evaluateCount, session.eventCount, session.statePutCount)
		}
	}

	now := uint64(1_000_000_000)
	rateSession, rateOKStatus := startWAFArtifact(t, rateArtifact, rateLimitOptions([]byte(`{"enabled":true}`), &now, make(map[string][]byte)))
	sessions = append(sessions, rateSession)
	if rateOKStatus != pluginsdk.PolicyStatusOK {
		t.Fatalf("rate artifact with monotonic/atomic capabilities status = %d, want OK", rateOKStatus)
	}
	if err := GateCanonicalPolicyChain([]PolicyArtifactInit{
		{Stage: "ip-policy", Status: ipStatus},
		{Stage: "rate-limit", Status: rateOKStatus},
		{Stage: "waf", Status: wafStatus},
	}); err != nil {
		t.Fatalf("canonical policy chain with all capabilities failed gate: %v", err)
	}
}

func TestPolicyChainCanonicalArtifactOrderIsMandatory(t *testing.T) {
	err := GateCanonicalPolicyChain([]PolicyArtifactInit{
		{Stage: "rate-limit", Status: pluginsdk.PolicyStatusOK},
		{Stage: "ip-policy", Status: pluginsdk.PolicyStatusOK},
		{Stage: "waf", Status: pluginsdk.PolicyStatusOK},
	})
	if !errors.Is(err, ErrCanonicalPolicyChainUnavailable) {
		t.Fatalf("out-of-order artifact chain was accepted: %v", err)
	}
}
