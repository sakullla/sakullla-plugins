package release

import (
	"crypto/mldsa"
	"testing"

	pluginsdk "github.com/sakullla/nginx-reverse-emby/plugin-sdk/go"
)

func TestSignatureProviderUsesOnlyTheVerifiedPolicyIdentity(t *testing.T) {
	trust := SignerTrust{Identity: fixtureSignerIdentity, PublicKey: fixturePrivateKey(t, 1).Public().(*mldsa.PublicKey)}
	for _, value := range []string{
		`{"command":"hsm-sign","private_key":"secret"}`,
		`{"command":"hsm-sign","identity":"another-key"}`,
		`{"command":"first","command":"second"}`,
		`{"command":" "}`,
	} {
		t.Setenv("NRE_TEST_PROVIDER", value)
		if _, err := LoadProvider("env:NRE_TEST_PROVIDER", trust); err == nil {
			t.Fatalf("invalid provider descriptor accepted: %s", value)
		}
	}
	t.Setenv("NRE_TEST_PROVIDER", `{"command":"hsm-sign","args":["sign"]}`)
	signer, err := LoadProvider("env:NRE_TEST_PROVIDER", trust)
	if err != nil || signer.Identity != trust.Identity || signer.Purpose != pluginsdk.OfficialSignaturePurposePackage || signer.Command != "hsm-sign" {
		t.Fatalf("valid provider config rejected: %#v %v", signer, err)
	}
}
