package release

import (
	"crypto/mldsa"
	"encoding/base64"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSignerTrustRequiresCanonicalHostPolicyAndSeparateTestMode(t *testing.T) {
	const header = `schema_version: 1
repository: https://github.com/sakullla/sakullla-plugins.git
ref_kind: branch
ref_name: official-market
sdk_abis: [nre:policy/v1, nre:rpc/v1]
signature_key_id: sakullla-official-root-2026
`
	key := fixturePrivateKey(t, 1).Public().(*mldsa.PublicKey)
	publicKey := base64.StdEncoding.EncodeToString(key.Bytes())
	provisioned := header + fmt.Sprintf("post_quantum_signer:\n  key_id: %s\n  public_key: %q\n", fixtureSignerIdentity, publicKey)
	for _, test := range []struct {
		name, policy, wantError string
		isolated                bool
	}{
		{name: "isolated", policy: provisioned, isolated: true},
		{name: "production", policy: strings.Replace(provisioned, fixtureSignerIdentity, "pqc-release-key", 1)},
		{name: "test identity in production", policy: provisioned, wantError: "isolated release candidate"},
		{name: "missing signer", policy: header, wantError: "raw ML-DSA-65"},
		{name: "legacy identity", policy: strings.Replace(provisioned, fixtureSignerIdentity, "sakullla-official-root-2026", 1), wantError: "distinct"},
		{name: "wrong branch", policy: strings.Replace(provisioned, "ref_name: official-market", "ref_name: main", 1), wantError: "repository, ref"},
		{name: "noncanonical public key", policy: strings.Replace(provisioned, publicKey, "\\n"+publicKey, 1), isolated: true, wantError: "canonical base64"},
		{name: "unrecognized field", policy: provisioned + "extra: abc\n", wantError: "decode official trust lock"},
		{name: "additional document", policy: provisioned + "---\n{}\n", wantError: "exactly one YAML document"},
	} {
		t.Run(test.name, func(t *testing.T) {
			name := filepath.Join(t.TempDir(), "official-market.lock")
			if err := os.WriteFile(name, []byte(test.policy), 0o600); err != nil {
				t.Fatal(err)
			}
			trust, err := LoadSignerTrust(name, test.isolated)
			if test.wantError != "" {
				if err == nil || !strings.Contains(err.Error(), test.wantError) {
					t.Fatalf("policy validation = %v, want %q", err, test.wantError)
				}
				return
			}
			if err != nil || !key.Equal(trust.PublicKey) {
				t.Fatalf("verified trust differs: %v", err)
			}
		})
	}
}
