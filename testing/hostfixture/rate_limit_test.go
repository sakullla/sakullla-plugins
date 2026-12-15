package hostfixture

import (
	"bytes"
	"net/netip"
	"testing"

	pluginsdk "github.com/sakullla/nginx-reverse-emby/plugin-sdk/go"
)

func rateLimitOptions(config []byte, now *uint64, sharedState map[string][]byte) wafArtifactOptions {
	source := &pluginsdk.PolicyTrustedSource{
		InstanceID:    "instance-rate-1",
		Generation:    "rate-gen-1",
		EntryID:       "entry-http-1",
		PeerAddress:   netip.MustParseAddr("203.0.113.10"),
		SourceAddress: netip.MustParseAddr("203.0.113.10"),
		Authority:     pluginsdk.PolicySourceSocket,
	}
	return wafArtifactOptions{
		config:     config,
		path:       "/api/items",
		complete:   true,
		generation: "rate-gen-1",
		grants: []string{
			"policy.read",
			"event.emit",
			"policy.atomic-state",
			"policy.monotonic-clock",
			"policy.trusted-source",
		},
		trustedSource: source,
		monotonicNow:  func() uint64 { return *now },
		atomicState:   sharedState,
	}
}

func TestRateLimitGCRAConcurrentMonotonicNewConnectionGenerationQuotaBoundary(t *testing.T) {
	artifact := buildRateLimitArtifact(t)
	if err := pluginsdk.ValidatePolicyV1WASM(artifact, pluginsdk.PolicyV1MaxMemoryBytes); err != nil {
		t.Fatalf("rate-limit artifact violates canonical nre:policy/v1 ABI: %v", err)
	}
	if bytes.Contains(artifact, []byte("wasi_snapshot_preview1")) {
		t.Fatal("rate-limit artifact unexpectedly imports WASI")
	}

	// Without monotonic-clock and atomic-state grants, init fails closed with PermissionDenied (never IncompatibleABI).
	status, _ := runWAFArtifact(t, artifact, []byte(`{"enabled":true}`), "/", nil, true)
	if status != pluginsdk.PolicyStatusPermissionDenied {
		t.Fatalf("missing monotonic-clock/atomic-state capability init status = %d, want PermissionDenied", status)
	}

	// Full HTTP GCRA enforcement with burst=2 and emission_interval_ns=100ms.
	config := []byte(`{"enabled":true,"max_keys":64,"http":{"source":{"emission_interval_ns":100000000,"burst":2},"global":{"enabled":true,"emission_interval_ns":50000000,"burst":3}},"l4":{"source":{"emission_interval_ns":100000000,"burst":1}}}`)
	now := uint64(1_000_000_000)
	sharedState := make(map[string][]byte)
	session, status := startWAFArtifact(t, artifact, rateLimitOptions(config, &now, sharedState))
	defer session.Close()
	if status != pluginsdk.PolicyStatusOK {
		t.Fatalf("rate-limit init with required capabilities status = %d, want OK", status)
	}

	if action := session.Evaluate(); action != pluginsdk.PolicyActionAllow {
		t.Fatalf("first HTTP request action = %d, want Allow", action)
	}
	session.Reset()
	if action := session.Evaluate(); action != pluginsdk.PolicyActionAllow {
		t.Fatalf("second HTTP request within burst=2 action = %d, want Allow", action)
	}
	session.Reset()
	if action := session.Evaluate(); action != pluginsdk.PolicyActionDeny {
		t.Fatalf("third immediate HTTP request action = %d, want Deny", action)
	}
	if session.HostCalls(pluginsdk.PolicyHostMonotonicNow) == 0 || session.HostCalls(pluginsdk.PolicyHostStateCAS) == 0 {
		t.Fatalf("expected canonical monotonic_now and state_cas host calls, got monotonic=%d cas=%d",
			session.HostCalls(pluginsdk.PolicyHostMonotonicNow), session.HostCalls(pluginsdk.PolicyHostStateCAS))
	}

	// Advance monotonic clock by one emission interval -> next request is allowed again.
	now += 100_000_000
	session.Reset()
	if action := session.Evaluate(); action != pluginsdk.PolicyActionAllow {
		t.Fatalf("HTTP request after emission interval action = %d, want Allow", action)
	}

	// Independent WASM instance sharing Host AtomicState observes the same bucket state.
	secondOpts := rateLimitOptions(config, &now, sharedState)
	secondSession, secondStatus := startWAFArtifact(t, artifact, secondOpts)
	defer secondSession.Close()
	if secondStatus != pluginsdk.PolicyStatusOK {
		t.Fatalf("second rate-limit instance init status = %d, want OK", secondStatus)
	}
	if action := secondSession.Evaluate(); action != pluginsdk.PolicyActionDeny {
		t.Fatalf("second instance sharing atomic state action = %d, want Deny", action)
	}

	// L4 accept enforcement on burst=1.
	l4Opts := rateLimitOptions(config, &now, make(map[string][]byte))
	l4Opts.extensionPoint = "l4.accept"
	l4Session, l4Status := startWAFArtifact(t, artifact, l4Opts)
	defer l4Session.Close()
	if l4Status != pluginsdk.PolicyStatusOK {
		t.Fatalf("L4 rate-limit init status = %d, want OK", l4Status)
	}
	if action := l4Session.Evaluate(); action != pluginsdk.PolicyActionAllow {
		t.Fatalf("first L4 accept action = %d, want Allow", action)
	}
	l4Session.Reset()
	if action := l4Session.Evaluate(); action != pluginsdk.PolicyActionDeny {
		t.Fatalf("second immediate L4 accept action = %d, want Deny", action)
	}
}
