package main

import (
	"bytes"
	"crypto/mldsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	pluginsdk "github.com/sakullla/nginx-reverse-emby/plugin-sdk/go"
	"github.com/sakullla/sakullla-plugins/internal/ci/release"
	"github.com/sakullla/sakullla-plugins/internal/pluginmanifest"
)

func TestStandaloneOfficialPackageBindsUntouchedSource(t *testing.T) {
	const identity = "test-standalone-package"
	const signerEnv = "NRE_TEST_STANDALONE_SIGNER"
	const keyEnv = "NRE_TEST_STANDALONE_PRIVATE_KEY"
	root := t.TempDir()
	signer := filepath.Join(root, "nre-signing-provider.exe")
	command := exec.CommandContext(t.Context(), "go", "build", "-o", signer, "../nre-signing-provider")
	if output, err := command.CombinedOutput(); err != nil {
		t.Fatalf("build signing provider: %v\n%s", err, output)
	}
	privateKey, err := mldsa.GenerateKey(mldsa.MLDSA65())
	if err != nil {
		t.Fatal(err)
	}
	pkcs8, err := x509.MarshalPKCS8PrivateKey(privateKey)
	if err != nil {
		t.Fatal(err)
	}
	defer clear(pkcs8)
	t.Setenv(keyEnv, base64.StdEncoding.EncodeToString(pkcs8))
	descriptor, err := json.Marshal(release.ProviderConfig{Command: signer, Args: []string{"sign", "--key-env", keyEnv}})
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv(signerEnv, string(descriptor))
	write := func(path string, content []byte) string {
		t.Helper()
		name := filepath.Join(root, path)
		if err := os.WriteFile(name, content, 0o600); err != nil {
			t.Fatal(err)
		}
		return name
	}
	read := func(path string) []byte {
		t.Helper()
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		return data
	}
	makeLock := func(name string, key *mldsa.PublicKey) string {
		t.Helper()
		wire := fmt.Sprintf(`schema_version: 1
repository: https://github.com/sakullla/sakullla-plugins.git
ref_kind: branch
ref_name: official-market
sdk_abis:
  - %s
  - %s
signature_key_id: %s
post_quantum_signer:
  key_id: %s
  public_key: %s
`, pluginsdk.PolicyABIV1, pluginsdk.RPCABIV1, pluginmanifest.OfficialKeyID, identity, base64.StdEncoding.EncodeToString(key.Bytes()))
		return write(name, []byte(wire))
	}
	trustFile := makeLock("official-market.lock", privateKey.PublicKey())
	trust, err := release.LoadSignerTrust(trustFile, true)
	if err != nil {
		t.Fatal(err)
	}
	binary := []byte("new release artifact")
	binaryDigest := sha256.Sum256(binary)
	artifact := write("built-plugin", binary)
	notices := write("NOTICE", []byte("test notice\n"))
	for _, plugin := range []string{"doh", "ip-policy"} {
		t.Run(plugin, func(t *testing.T) {
			sourcePath := filepath.Join("..", "..", "plugins", plugin, "plugin.yaml")
			sourceBytes := read(sourcePath)
			source, err := pluginmanifest.Load(sourcePath)
			if err != nil {
				t.Fatal(err)
			}
			args := []string{"--manifest", sourcePath, "--artifact", artifact, "--notices", notices, "--signer", "env:" + signerEnv}
			if plugin == "doh" {
				out := filepath.Join(root, "missing-lock")
				if err := run(t.Context(), append(append([]string{}, args...), "--output", out)); err == nil || !strings.Contains(err.Error(), "--official-trust-lock") {
					t.Fatalf("missing trust lock error = %v", err)
				}
				checkRejected := func(name, lock string, isolated bool) {
					t.Helper()
					out := filepath.Join(root, name)
					invalid := append(append([]string{}, args...), "--official-trust-lock", lock, "--output", out)
					if isolated {
						invalid = append(invalid, "--isolated-signer")
					}
					if err := run(t.Context(), invalid); err == nil {
						t.Fatalf("accepted %s", name)
					}
					if _, err := os.Stat(out); !os.IsNotExist(err) {
						t.Fatalf("failed packaging left output %s", out)
					}
				}
				checkRejected("fixture-without-isolation", trustFile, false)
				wrongKey, err := mldsa.GenerateKey(mldsa.MLDSA65())
				if err != nil {
					t.Fatal(err)
				}
				checkRejected("wrong-public-pin", makeLock("wrong.lock", wrongKey.PublicKey()), true)
			}
			var wasm []byte
			if plugin == "ip-policy" {
				wasm = []byte{0, 'a', 's', 'm', 1, 0, 0, 0}
				args = append(args, "--additional-artifact", "artifacts/ip-policy.wasm="+write("plugin.wasm", wasm))
			}
			output := filepath.Join(root, plugin)
			args = append(args, "--official-trust-lock", trustFile, "--isolated-signer", "--output", output)
			if err := run(t.Context(), args); err != nil {
				t.Fatal(err)
			}
			if err := release.ValidateSignedPackage(output, trust); err != nil {
				t.Fatal(err)
			}
			bound, err := pluginmanifest.Load(filepath.Join(output, "plugin.yaml"))
			if err != nil {
				t.Fatal(err)
			}
			if bound.ID != source.ID || bound.Version != source.Version || bound.Signature != trust.ManifestSignature() ||
				bound.Artifacts[0].SHA256 != hex.EncodeToString(binaryDigest[:]) || bound.Artifacts[0].Size != int64(len(binary)) {
				t.Fatal("output manifest did not bind the source version, trust lock, and built binary")
			}
			for _, asset := range source.Assets {
				if !bytes.Equal(read(filepath.Join(filepath.Dir(sourcePath), asset)), read(filepath.Join(output, asset))) {
					t.Fatalf("declared asset %q changed", asset)
				}
			}
			if wasm != nil && !bytes.Equal(wasm, read(filepath.Join(output, bound.Artifacts[1].Path))) {
				t.Fatal("output does not contain the specified secondary artifact")
			}
			if !bytes.Equal(sourceBytes, read(sourcePath)) {
				t.Fatal("packaging modified the source manifest")
			}
		})
	}
}
