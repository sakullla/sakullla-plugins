package hostfixture

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	pluginsdk "github.com/sakullla/nginx-reverse-emby/plugin-sdk/go"
	"gopkg.in/yaml.v3"
)

func TestWAFArtifactImportsStayWithinManifestPermissions(t *testing.T) {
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
	// permissions, realistic >4 KiB browser headers, and a custom query rule.
	largeHeaders := []byte("user-agent:Mozilla/5.0\ncookie:" + strings.Repeat("k=v;", 1500))
	if len(largeHeaders) <= 4096 {
		t.Fatalf("test headers must exceed 4 KiB output frame limit, got %d", len(largeHeaders))
	}
	config := []byte(`{"mode":"observe","custom_rules":[{"id":"sss3232","target":"query","needle":"323232"}]}`)
	session, status := startWAFArtifact(t, artifact, wafArtifactOptions{
		config:   config,
		grants:   grants,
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
	if !bytes.Contains(session.lastPayload, []byte("|sss3232|")) || !bytes.Contains(session.lastPayload, []byte("|deny|rule_matched")) {
		t.Fatalf("unexpected deny event payload: %q", string(session.lastPayload))
	}

	// Missing required real host permission must still fail closed on init.
	for _, missing := range []string{"http.inspect", "event.emit", string(pluginsdk.CapabilityPolicyTrustedSource)} {
		reduced := make([]string, 0, len(grants)-1)
		for _, g := range grants {
			if g != missing {
				reduced = append(reduced, g)
			}
		}
		_, deniedStatus := startWAFArtifact(t, artifact, wafArtifactOptions{
			config:   config,
			grants:   reduced,
			path:     "/",
			complete: true,
		})
		if deniedStatus != pluginsdk.PolicyStatusPermissionDenied {
			t.Fatalf("missing %q init status = %d, want PermissionDenied", missing, deniedStatus)
		}
	}
}
