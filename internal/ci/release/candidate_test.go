package release

import (
	"bytes"
	"context"
	"crypto/mldsa"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	pluginsdk "github.com/sakullla/nginx-reverse-emby/plugin-sdk/go"
	"github.com/sakullla/sakullla-plugins/internal/buildkit"
)

func TestPackageMarketProvenanceIsDeterministicAndTamperEvident(t *testing.T) {
	root := t.TempDir()
	legal := writeLegal(t, root)
	firstPackage := writePackage(t, root, "zeta")
	secondPackage := writePackage(t, root, "alpha")
	first := filepath.Join(root, "candidate-one")
	second := filepath.Join(root, "candidate-two")
	input := fixtureInput(t, first, legal, []Package{firstPackage, secondPackage})
	result, err := Assemble(input)
	if err != nil {
		t.Fatal(err)
	}
	input.OutputDir = second
	if _, err := Assemble(input); err != nil {
		t.Fatal(err)
	}
	one, _ := buildkit.DigestTree(first)
	two, _ := buildkit.DigestTree(second)
	if one != two || result.MarketSHA256 == "" {
		t.Fatalf("candidate digests differ: %s != %s", one, two)
	}
	market, err := os.ReadFile(filepath.Join(first, "market.yaml"))
	if err != nil || strings.Index(string(market), `id: "alpha"`) > strings.Index(string(market), `id: "zeta"`) {
		t.Fatalf("market projection is not sorted: %v\n%s", err, market)
	}
	if err := os.WriteFile(filepath.Join(first, "packages", "alpha", "0.1.0", "artifacts", "linux-amd64", "alpha"), []byte("tampered"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := Verify(first, input.Trust); err == nil || !strings.Contains(err.Error(), "digest mismatch") {
		t.Fatalf("tampered package was accepted: %v", err)
	}
}

func TestPublishedIndexGitBlobsPreserveExactSignedBytes(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is unavailable")
	}
	root := t.TempDir()
	candidate := filepath.Join(root, "candidate")
	if _, err := Assemble(fixtureInput(t, candidate, writeLegal(t, root), []Package{writePackage(t, root, "exact-bytes")})); err != nil {
		t.Fatal(err)
	}
	attributes, err := os.ReadFile(filepath.Join(candidate, ".gitattributes"))
	if err != nil || string(attributes) != "* -text\n" {
		t.Fatalf("published byte-preservation attributes = %q, %v", attributes, err)
	}
	for _, args := range [][]string{{"init", "--quiet"}, {"config", "core.autocrlf", "true"}, {"config", "core.safecrlf", "true"}, {"config", "user.name", "test"}, {"config", "user.email", "test@example.invalid"}, {"add", "--all"}, {"commit", "--quiet", "-m", "test"}} {
		command := exec.Command("git", append([]string{"-C", candidate}, args...)...)
		if output, err := command.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v: %s", args, err, output)
		}
	}
	for _, name := range []string{"market.yaml", "provenance.json", "provenance.signature.json", ".gitattributes"} {
		work := gitOutput(t, candidate, "hash-object", "--no-filters", "--", name)
		committed := gitOutput(t, candidate, "rev-parse", "HEAD:"+name)
		if work != committed {
			t.Fatalf("Git transformed signed file %s: work=%s commit=%s", name, work, committed)
		}
	}
}

func gitOutput(t *testing.T, root string, args ...string) string {
	t.Helper()
	command := exec.Command("git", append([]string{"-C", root}, args...)...)
	output, err := command.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v: %s", args, err, output)
	}
	return strings.TrimSpace(string(output))
}

func TestOfficialLockEvidenceBindsSDKCommitABIAndMarket(t *testing.T) {
	root := t.TempDir()
	legal := writeLegal(t, root)
	candidate := filepath.Join(root, "candidate")
	result, err := Assemble(fixtureInput(t, candidate, legal, []Package{writePackage(t, root, "plugin")}))
	if err != nil {
		t.Fatal(err)
	}
	if result.Provenance.RepositoryCommit != strings.Repeat("a", 40) ||
		result.Provenance.SDKRepositoryCommit != strings.Repeat("b", 40) ||
		result.Provenance.SDKDescriptorSHA256 != strings.Repeat("c", 64) ||
		result.Provenance.MarketSHA256 != result.MarketSHA256 || len(result.Provenance.SDKABIs) != 2 {
		t.Fatalf("incomplete official-lock evidence: %#v", result.Provenance)
	}
}

func TestReleaseCandidateIncludesRepositoryGuideWhenProvided(t *testing.T) {
	root := t.TempDir()
	legal := writeLegal(t, root)
	guide := filepath.Join(root, "AGENTS.md")
	if err := os.WriteFile(guide, []byte("# Repository Guidelines\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	input := fixtureInput(t, filepath.Join(root, "candidate"), legal, []Package{writePackage(t, root, "plugin")})
	input.GuidePath = guide
	if _, err := Assemble(input); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(input.OutputDir, "AGENTS.md"))
	if err != nil || string(data) != "# Repository Guidelines\n" {
		t.Fatalf("candidate guide = %q, %v", data, err)
	}
}

func TestProvenanceSignatureCoversExactPersistedBytesAsRawDigest(t *testing.T) {
	root := t.TempDir()
	legal := writeLegal(t, root)
	candidate := filepath.Join(root, "candidate")
	input := fixtureInput(t, candidate, legal, []Package{writePackage(t, root, "plugin")})
	if _, err := Assemble(input); err != nil {
		t.Fatal(err)
	}
	provenanceBytes, err := os.ReadFile(filepath.Join(candidate, "provenance.json"))
	if err != nil {
		t.Fatal(err)
	}
	signatureBytes, err := os.ReadFile(filepath.Join(candidate, "provenance.signature.json"))
	if err != nil {
		t.Fatal(err)
	}
	var document pluginsdk.OfficialSignatureEnvelope
	if err := json.Unmarshal(signatureBytes, &document); err != nil {
		t.Fatal(err)
	}
	digest := sha256.Sum256(provenanceBytes)
	if document.SchemaVersion != 2 || document.Algorithm != pluginsdk.OfficialSignatureAlgorithmV2 || document.Identity != fixtureSignerIdentity ||
		document.Purpose != pluginsdk.OfficialSignaturePurposeProvenance || document.PayloadSHA256 != hex.EncodeToString(digest[:]) {
		t.Fatalf("invalid provenance signature document: %#v", document)
	}
	if err := pluginsdk.VerifyOfficialSignatureV2(document, fixtureSignerIdentity, pluginsdk.OfficialSignaturePurposeProvenance, digest, input.Trust.PublicKey); err != nil {
		t.Fatalf("signature does not cover the exact provenance digest: %v", err)
	}
	if err := os.WriteFile(filepath.Join(candidate, "provenance.json"), append(provenanceBytes, ' '), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := Verify(candidate, input.Trust); err == nil || !strings.Contains(err.Error(), "digest differs") {
		t.Fatalf("exact-byte provenance tampering was accepted: %v", err)
	}
}

func TestNoticeAndSBOMAreRequired(t *testing.T) {
	root := t.TempDir()
	legal := writeLegal(t, root)
	if err := os.WriteFile(legal.sbom, []byte("not-json"), 0o644); err != nil {
		t.Fatal(err)
	}
	_, err := Assemble(fixtureInput(t, filepath.Join(root, "candidate"), legal, []Package{writePackage(t, root, "plugin")}))
	if err == nil || !strings.Contains(err.Error(), "SBOM") {
		t.Fatalf("invalid SBOM was accepted: %v", err)
	}
}

func TestNoticeSBOMAndThirdPartyInventoryMatchRepositoryLocks(t *testing.T) {
	root, err := filepath.Abs(filepath.Join("..", "..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	if err := ValidateLegalInventory(root); err != nil {
		t.Fatal(err)
	}
}

func TestOfficialCandidateFailurePreservesExistingOutput(t *testing.T) {
	root := t.TempDir()
	output := filepath.Join(root, "candidate")
	if err := os.Mkdir(output, 0o755); err != nil {
		t.Fatal(err)
	}
	sentinel := filepath.Join(output, "previous")
	if err := os.WriteFile(sentinel, []byte("keep"), 0o644); err != nil {
		t.Fatal(err)
	}
	legal := writeLegal(t, root)
	_, err := Assemble(fixtureInput(t, output, legal, []Package{writePackage(t, root, "plugin")}))
	if err == nil {
		t.Fatal("existing candidate was replaced")
	}
	if data, readErr := os.ReadFile(sentinel); readErr != nil || string(data) != "keep" {
		t.Fatalf("existing candidate changed: %v %q", readErr, data)
	}
}

func TestOfficialMarketPromotionRejectsTamperedCandidate(t *testing.T) {
	root := t.TempDir()
	legal := writeLegal(t, root)
	candidate := filepath.Join(root, "candidate")
	input := fixtureInput(t, candidate, legal, []Package{writePackage(t, root, "plugin")})
	if _, err := Assemble(input); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(candidate, "market.yaml"), []byte("tampered\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	market := filepath.Join(root, "market.yaml")
	if err := PromoteMarket(candidate, market, input.Trust); err == nil {
		t.Fatal("tampered candidate was promoted")
	}
	if _, err := os.Stat(market); !os.IsNotExist(err) {
		t.Fatalf("market was written after failed verification: %v", err)
	}
}

func TestCandidateRejectsAnySignatureOutsideThePinnedKeyAndPurpose(t *testing.T) {
	root := t.TempDir()
	legal := writeLegal(t, root)
	pkg := writePackage(t, root, "known")
	for _, test := range []struct {
		name   string
		pkg    Package
		signer buildkit.Signer
		want   string
	}{
		{
			name: "package signed by another key",
			pkg:  writePackageWithKey(t, root, "other", fixturePrivateKey(t, 0x32)),
			want: "verify release package",
		},
		{
			name:   "provenance signed by another key",
			pkg:    pkg,
			signer: candidateFixtureSigner{key: fixturePrivateKey(t, 0x32), purpose: pluginsdk.OfficialSignaturePurposeProvenance},
			want:   "verify release provenance signature",
		},
		{
			name:   "signature for a package reused for provenance",
			pkg:    pkg,
			signer: candidateFixtureSigner{key: fixturePrivateKey(t, 0x31), purpose: pluginsdk.OfficialSignaturePurposePackage},
			want:   "wrong algorithm, identity, or purpose",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			output := filepath.Join(t.TempDir(), "candidate")
			input := fixtureInput(t, output, legal, []Package{test.pkg})
			if test.signer != nil {
				input.Signer = test.signer
			}
			if _, err := Assemble(input); err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("release with wrong authority = %v, want %q", err, test.want)
			}
			if _, err := os.Stat(output); !os.IsNotExist(err) {
				t.Fatalf("failed candidate was promoted: %v", err)
			}
		})
	}
}

type legalPaths struct{ notice, thirdParty, sbom string }

func writeLegal(t *testing.T, root string) legalPaths {
	t.Helper()
	paths := legalPaths{filepath.Join(root, "NOTICE"), filepath.Join(root, "THIRD.json"), filepath.Join(root, "SBOM.json")}
	for path, data := range map[string]string{
		paths.notice:     "license notices\n",
		paths.thirdParty: `{"schema_version":1,"code_dependencies":[],"data_dependencies":[]}`,
		paths.sbom:       `{"spdxVersion":"SPDX-2.3","dataLicense":"CC0-1.0","packages":[{"name":"fixture","versionInfo":"v1","licenseDeclared":"MIT"}]}`,
	} {
		if err := os.WriteFile(path, []byte(data), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return paths
}

func writePackage(t *testing.T, root, id string) Package {
	t.Helper()
	return writePackageWithKey(t, root, id, fixturePrivateKey(t, 0x31))
}

func writePackageWithKey(t *testing.T, root, id string, key *mldsa.PrivateKey) Package {
	t.Helper()
	source := filepath.Join(root, "source-"+id)
	if err := os.Mkdir(source, 0o755); err != nil {
		t.Fatal(err)
	}
	artifactData := []byte(id)
	artifact := filepath.Join(source, id)
	if err := os.WriteFile(artifact, artifactData, 0o755); err != nil {
		t.Fatal(err)
	}
	digest := sha256.Sum256(artifactData)
	manifest := filepath.Join(source, "plugin.yaml")
	manifestData := fmt.Sprintf(`schema_version: 1
id: %s
version: 0.1.0
name: Fixture
description: Fixture package
compatibility: {host: "*", agent: "*"}
runtime: {kind: rpc-service, abi: "nre:rpc/v1", host_scope: agent, entry: %s}
artifacts:
  - {path: artifacts/linux-amd64/%s, sha256: %s, size: %d, mode: executable, goos: linux, goarch: amd64}
extension_points: [dns.provider]
permissions: [{name: secret.use}]
config_schema: config.schema.json
resource_budget: {timeout_ms: 1000, memory_bytes: 65536, concurrency: 1, input_bytes: 1, output_bytes: 1, cpu_millis: 1, restarts: 0}
failure_policy: {on_error: fail-closed, on_budget: fail-closed, restart: on-failure, core_fallback: preserve}
signature: {algorithm: ml-dsa-65, key_id: %s, file: signature.json}
cleanup: {instances: delete, config: delete, owned_data: delete, grants: delete, shared_refs: retain, audit_events: retain}
`, id, id, id, hex.EncodeToString(digest[:]), len(artifactData), fixtureSignerIdentity)
	if err := os.WriteFile(manifest, []byte(manifestData), 0o644); err != nil {
		t.Fatal(err)
	}
	config := filepath.Join(source, "config.schema.json")
	if err := os.WriteFile(config, []byte(`{"type":"object"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	license := filepath.Join(source, "LICENSE")
	if err := os.WriteFile(license, []byte("fixture license"), 0o644); err != nil {
		t.Fatal(err)
	}
	directory := filepath.Join(root, "package-"+id)
	signer := candidateFixtureSigner{key: key, purpose: pluginsdk.OfficialSignaturePurposePackage}
	result, err := buildkit.BuildPackage(context.Background(), buildkit.PackageRequest{
		ManifestPath: manifest, ArtifactPath: artifact, ArtifactDestination: "artifacts/linux-amd64/" + id, ArtifactMode: "executable",
		ExtraFiles: map[string]string{"config.schema.json": config}, NoticePaths: []string{license}, OutputDir: directory,
		Signer: signer, Validator: candidateFixtureValidator{publicKey: key.Public().(*mldsa.PublicKey)},
	})
	if err != nil {
		t.Fatal(err)
	}
	return Package{ID: id, Version: "0.1.0", Runtime: "rpc-service", ABI: "nre:rpc/v1", Directory: directory, PackageSHA256: result.PackageDigest, SignerIdentity: fixtureSignerIdentity}
}

const fixtureSignerIdentity = "test-release-key"

func fixturePrivateKey(t *testing.T, fill byte) *mldsa.PrivateKey {
	t.Helper()
	key, err := mldsa.NewPrivateKey(mldsa.MLDSA65(), bytes.Repeat([]byte{fill}, mldsa.PrivateKeySize))
	if err != nil {
		t.Fatal(err)
	}
	return key
}

type candidateFixtureSigner struct {
	key     *mldsa.PrivateKey
	purpose string
}

func (signer candidateFixtureSigner) Sign(_ context.Context, digest []byte) (buildkit.Signature, error) {
	message, options, err := pluginsdk.OfficialSignatureV2Input(fixtureSignerIdentity, signer.purpose, [32]byte(digest))
	if err != nil {
		return buildkit.Signature{}, err
	}
	value, err := signer.key.SignDeterministic(message, options)
	return buildkit.Signature{Algorithm: pluginsdk.OfficialSignatureAlgorithmV2, Identity: fixtureSignerIdentity, Purpose: signer.purpose, Value: value}, err
}

type candidateFixtureValidator struct{ publicKey *mldsa.PublicKey }

func (validator candidateFixtureValidator) Validate(_ context.Context, packageDir string) error {
	return buildkit.VerifyPackageEnvelopeV2(packageDir, fixtureSignerIdentity, validator.publicKey)
}

func fixtureInput(t *testing.T, output string, legal legalPaths, packages []Package) Input {
	t.Helper()
	key := fixturePrivateKey(t, 0x31)
	signer := candidateFixtureSigner{key: key, purpose: pluginsdk.OfficialSignaturePurposeProvenance}
	return Input{
		OutputDir: output, RepositoryCommit: strings.Repeat("a", 40), SDKRepositoryCommit: strings.Repeat("b", 40),
		SDKDescriptorSHA256: strings.Repeat("c", 64), SDKABIs: []string{"nre:rpc/v1", "nre:policy/v1"},
		Signer: signer, Trust: SignerTrust{Identity: fixtureSignerIdentity, PublicKey: key.Public().(*mldsa.PublicKey)},
		NoticePath: legal.notice, ThirdPartyLicensesPath: legal.thirdParty, SBOMPath: legal.sbom, Packages: packages,
	}
}
