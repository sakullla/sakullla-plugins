package hostfixture

import (
	"bytes"
	"testing"

	pluginsdk "github.com/sakullla/nginx-reverse-emby/plugin-sdk/go"
)

const guestPageBytes = 64 << 10

// Exercise the optimized release artifact through the same allocator and
// exported ABI used by a production policy instance.
func TestWAFLinearMemory(t *testing.T) {
	artifact := buildWAFArtifact(t)
	config := buildThousandRuleConfig(t)
	wire := marshalPolicyInit(t, config, fullWAFGrants(), "")
	aligned := uint32((len(wire) + guestPageBytes - 1) / guestPageBytes * guestPageBytes)
	web := wafArtifactOptions{config: []byte(`{"default_mode":"deny"}`), grants: fullWAFGrants(), path: "/api/catalog", complete: true}
	large := web
	large.config = config
	var webBytes uint32
	for _, tc := range []struct {
		name     string
		opts     wafArtifactOptions
		maxBytes uint32
	}{
		{"web", web, 40 * guestPageBytes},
		{"ip_only", ipPolicyOptions(), 21 * guestPageBytes},
		{"web_1024_rules", large, 40*guestPageBytes + aligned},
	} {
		t.Run(tc.name, func(t *testing.T) {
			session, status := startWAFArtifact(t, artifact, tc.opts)
			defer session.Close()
			if status != pluginsdk.PolicyStatusOK {
				t.Fatalf("init status %d", status)
			}
			size := session.guest.Memory().Size()
			t.Logf("config=%d bytes, linear memory=%d bytes", len(tc.opts.config), size)
			if tc.name == "web" {
				webBytes = size
			}
			if size > tc.maxBytes {
				t.Errorf("linear memory %d exceeds %d", size, tc.maxBytes)
			}
			if tc.name == "web_1024_rules" && webBytes != 0 && size > webBytes+aligned {
				t.Errorf("extra initialization pages: got %d bytes for %d byte frame", size-webBytes, len(wire))
			}
			for i := range 64 {
				if got := session.Evaluate(); got != pluginsdk.PolicyActionAllow {
					t.Fatalf("evaluation %d action %d", i, got)
				}
				session.Reset()
			}
			for _, length := range []uint64{0, uint64(pluginsdk.PolicyV1MaxInputFrameBytes) + 1, uint64(pluginsdk.PolicyV1MaxInitFrameBytes) + 1} {
				got, err := session.guest.ExportedFunction(pluginsdk.PolicyExportAllocate).Call(session.ctx, length)
				if err != nil || len(got) != 1 || got[0] != 0 {
					t.Fatalf("invalid post-init allocation %d: %v, %v", length, got, err)
				}
			}
			if after := session.guest.Memory().Size(); after != size {
				t.Errorf("evaluations grew memory %d -> %d", size, after)
			}
		})
	}
}

func TestWAFRejectedInitDoesNotConsumeAnotherWebArena(t *testing.T) {
	artifact := buildWAFArtifact(t)
	config := buildThousandRuleConfig(t)
	session, status := initPolicyArtifact(t, artifact, config, "/scale/final/9876", nil, true)
	defer session.Close()
	if status != pluginsdk.PolicyStatusPermissionDenied {
		t.Fatalf("missing rate scopes: status %d", status)
	}
	size := session.guest.Memory().Size()
	retry := func(payload []byte, grants []string, want pluginsdk.PolicyStatus) {
		t.Helper()
		wire := marshalPolicyInit(t, payload, grants, "")
		ptr := wafAllocateAndWrite(t, session.ctx, session.guest, wire)
		result, err := session.guest.ExportedFunction(pluginsdk.PolicyExportInit).Call(session.ctx, uint64(ptr), uint64(len(wire)))
		wafFree(t, session.ctx, session.guest, ptr, uint32(len(wire)))
		if err != nil || len(result) != 1 || pluginsdk.PolicyStatus(result[0]) != want {
			t.Fatalf("retry returned %v %v; want %d", result, err, want)
		}
	}
	for range 4 {
		retry(config, nil, pluginsdk.PolicyStatusPermissionDenied)
		retry([]byte(`{"unknown":true}`), nil, pluginsdk.PolicyStatusInvalidArgument)
	}
	if after := session.guest.Memory().Size(); after != size {
		t.Errorf("rejected init grew memory %d -> %d", size, after)
	}
	// A larger retry is legal before publication. Repeated bad frames must
	// have a ceiling even when the first failure was in grant validation.
	invalid := append(bytes.Repeat([]byte(" "), 920<<10), []byte(`{"unknown":true}`)...)
	retry(invalid, nil, pluginsdk.PolicyStatusInvalidArgument)
	upper := session.guest.Memory().Size()
	for range 6 {
		retry(invalid, nil, pluginsdk.PolicyStatusInvalidArgument)
	}
	if after := session.guest.Memory().Size(); after != upper || after > size+uint32(pluginsdk.PolicyV1MaxInitFrameBytes) {
		t.Errorf("large retry grew memory: %d -> %d -> %d", size, upper, after)
	}
	retry(config, fullWAFGrants(), pluginsdk.PolicyStatusOK)
	if got := session.Evaluate(); got != pluginsdk.PolicyActionDeny {
		t.Fatalf("wrong rules after successful retry: %d", got)
	}
	if after := session.guest.Memory().Size(); after != upper {
		t.Errorf("successful retry grew memory %d -> %d", upper, after)
	}
}
