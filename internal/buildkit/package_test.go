package buildkit

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/mldsa"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	pluginsdk "github.com/sakullla/nginx-reverse-emby/plugin-sdk/go"
)

type deterministicSigner struct{}

func (deterministicSigner) Sign(_ context.Context, digest []byte) (Signature, error) {
	return Signature{Algorithm: "test-only-sha256", Identity: "test://fixture", Value: append([]byte("fixture:"), digest...)}, nil
}

type ed25519Signer struct {
	identity string
	key      ed25519.PrivateKey
}

func (signer ed25519Signer) Sign(_ context.Context, digest []byte) (Signature, error) {
	return Signature{Algorithm: "ed25519", Identity: signer.identity, Value: ed25519.Sign(signer.key, digest)}, nil
}

type mldsaFixtureSigner struct {
	identity string
	purpose  string
	key      *mldsa.PrivateKey
}

func (signer mldsaFixtureSigner) Sign(_ context.Context, digest []byte) (Signature, error) {
	message, opts, err := pluginsdk.OfficialSignatureV2Input(signer.identity, signer.purpose, [sha256.Size]byte(digest))
	if err != nil {
		return Signature{}, err
	}
	value, err := signer.key.SignDeterministic(message, opts)
	return Signature{Algorithm: pluginsdk.OfficialSignatureAlgorithmV2, Identity: signer.identity, Purpose: signer.purpose, Value: value}, err
}

type inspectingValidator struct {
	t *testing.T
}

type validatorFunc func(context.Context, string) error

func (function validatorFunc) Validate(ctx context.Context, packageDir string) error {
	return function(ctx, packageDir)
}

func (validator inspectingValidator) Validate(_ context.Context, packageDir string) error {
	validator.t.Helper()
	for _, name := range []string{"plugin.yaml", "NOTICE", "sbom.spdx.json", "package.files.json", "signature.json", "artifact/plugin.wasm"} {
		if _, err := os.Stat(filepath.Join(packageDir, filepath.FromSlash(name))); err != nil {
			validator.t.Errorf("validator did not receive %s: %v", name, err)
		}
	}
	sbom, err := os.ReadFile(filepath.Join(packageDir, "sbom.spdx.json"))
	if err != nil {
		return err
	}
	if err := ValidateSPDX23JSON(sbom); err != nil {
		validator.t.Errorf("generated SBOM failed the SPDX 2.3 validator: %v", err)
	}
	return nil
}

func TestPackageReproducible(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	manifest := writeFixture(t, root, "source/plugin.yaml", "schema_version: 1\nid: fixture\n")
	artifact := writeFixture(t, root, "source/plugin.wasm", "deterministic wasm bytes")
	license := writeFixture(t, root, "source/LICENSE", "fixture license\r\n")
	request := PackageRequest{
		ManifestPath: manifest, ArtifactPath: artifact, NoticePaths: []string{license},
		Signer: deterministicSigner{}, Validator: inspectingValidator{t: t},
	}
	request.OutputDir = filepath.Join(root, "package-one")
	first, err := BuildPackage(context.Background(), request)
	if err != nil {
		t.Fatal(err)
	}
	request.OutputDir = filepath.Join(root, "package-two")
	second, err := BuildPackage(context.Background(), request)
	if err != nil {
		t.Fatal(err)
	}
	if first.PayloadDigest != second.PayloadDigest || first.PackageDigest != second.PackageDigest {
		t.Fatalf("package digests differ: %#v != %#v", first, second)
	}
	firstSignature, err := os.ReadFile(filepath.Join(first.OutputDir, "signature.json"))
	if err != nil {
		t.Fatal(err)
	}
	secondSignature, err := os.ReadFile(filepath.Join(second.OutputDir, "signature.json"))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(firstSignature, secondSignature) {
		t.Fatal("signature documents are not deterministic")
	}
}

func TestPackageEnvelopeVerifiesEd25519AndRejectsTamper(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	manifest := writeFixture(t, root, "source/plugin.yaml", "schema_version: 1\nid: fixture\n")
	artifact := writeFixture(t, root, "source/plugin.wasm", "deterministic wasm bytes")
	license := writeFixture(t, root, "source/LICENSE", "fixture license\n")
	seed := bytes.Repeat([]byte{0x2a}, ed25519.SeedSize)
	privateKey := ed25519.NewKeyFromSeed(seed)
	publicKey := privateKey.Public().(ed25519.PublicKey)
	identity := "sakullla-official-root-2026"
	output := filepath.Join(root, "package")
	result, err := BuildPackage(context.Background(), PackageRequest{
		ManifestPath: manifest, ArtifactPath: artifact, NoticePaths: []string{license}, OutputDir: output,
		Signer: ed25519Signer{identity: identity, key: privateKey},
		Validator: validatorFunc(func(_ context.Context, packageDir string) error {
			return VerifyPackageEnvelope(packageDir, identity, publicKey)
		}),
	})
	if err != nil {
		t.Fatal(err)
	}
	digest, err := DigestTree(output)
	if err != nil {
		t.Fatal(err)
	}
	if digest != result.PackageDigest {
		t.Fatalf("DigestTree = %s, BuildPackage = %s", digest, result.PackageDigest)
	}
	if err := VerifyPackageEnvelope(output, identity, publicKey); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(output, "artifact", "plugin.wasm"), []byte("tampered"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := VerifyPackageEnvelope(output, identity, publicKey); err == nil {
		t.Fatal("tampered package passed envelope verification")
	}
}

func TestPackageMLDSASignatureIsReproduciblePurposeBoundAndPinned(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	const identity = "sakullla-interop-key"
	const purpose = pluginsdk.OfficialSignaturePurposePackage
	manifestWire := "schema_version: 1\nid: fixture\nsignature:\n  algorithm: ml-dsa-65\n  key_id: " + identity + "\n  file: signature.json\n"
	manifest := writeFixture(t, root, "source/plugin.yaml", manifestWire)
	artifact := writeFixture(t, root, "source/plugin.wasm", "deterministic wasm bytes")
	license := writeFixture(t, root, "source/LICENSE", "fixture license\n")
	key, err := mldsa.NewPrivateKey(mldsa.MLDSA65(), bytes.Repeat([]byte{0x4f}, mldsa.PrivateKeySize))
	if err != nil {
		t.Fatal(err)
	}
	validator := validatorFunc(func(_ context.Context, packageDir string) error {
		return VerifyPackageEnvelopeV2(packageDir, identity, key.PublicKey())
	})
	request := PackageRequest{
		ManifestPath: manifest, ArtifactPath: artifact, NoticePaths: []string{license},
		Signer: mldsaFixtureSigner{identity, purpose, key}, Validator: validator,
	}
	build := func(name string) PackageResult {
		t.Helper()
		request.OutputDir = filepath.Join(root, name)
		result, err := BuildPackage(t.Context(), request)
		if err != nil {
			t.Fatal(err)
		}
		return result
	}
	first, second := build("first"), build("second")
	if first.PackageDigest != second.PackageDigest || first.PayloadDigest != second.PayloadDigest {
		t.Fatal("rebuilding with the same key produced a different package")
	}
	wrongKey, err := mldsa.GenerateKey(mldsa.MLDSA65())
	if err != nil {
		t.Fatal(err)
	}
	if err := VerifyPackageEnvelopeV2(first.OutputDir, identity, wrongKey.PublicKey()); err == nil {
		t.Fatal("package verified against the wrong pinned key")
	}
	if err := VerifyPackageEnvelopeV2(first.OutputDir, "different-key", key.PublicKey()); err == nil {
		t.Fatal("package verified against the wrong pinned identity")
	}
	signaturePath := filepath.Join(first.OutputDir, "signature.json")
	original, err := os.ReadFile(signaturePath)
	if err != nil {
		t.Fatal(err)
	}
	digestBytes, err := hex.DecodeString(first.PayloadDigest)
	if err != nil {
		t.Fatal(err)
	}
	digest := [sha256.Size]byte(digestBytes)
	provenance := mldsaFixtureSigner{identity, pluginsdk.OfficialSignaturePurposeProvenance, key}
	signature, err := provenance.Sign(t.Context(), digest[:])
	if err != nil {
		t.Fatal(err)
	}
	relabelled, err := pluginsdk.NewOfficialSignatureV2(identity, purpose, digest, signature.Value)
	if err != nil {
		t.Fatal(err)
	}
	if err := writeCanonicalJSON(signaturePath, relabelled); err != nil {
		t.Fatal(err)
	}
	if err := VerifyPackageEnvelopeV2(first.OutputDir, identity, key.PublicKey()); err == nil {
		t.Fatal("accepted a provenance signature relabelled as a package signature")
	}
	duplicate := strings.Replace(string(original), "{", `{"purpose":"provenance",`, 1)
	if err := os.WriteFile(signaturePath, []byte(duplicate), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := VerifyPackageEnvelopeV2(first.OutputDir, identity, key.PublicKey()); err == nil {
		t.Fatal("accepted an envelope with duplicate purpose")
	}

	for _, test := range []struct {
		name     string
		manifest string
		signer   Signer
	}{
		{"mismatched-algorithm", strings.Replace(manifestWire, "ml-dsa-65", "ed25519", 1), request.Signer},
		{"mismatched-identity", strings.Replace(manifestWire, identity, "different-key", 1), request.Signer},
		{"mismatched-file", strings.Replace(manifestWire, "signature.json", "other.json", 1), request.Signer},
		{"wrong-purpose", manifestWire, provenance},
		{"legacy-signer", manifestWire, ed25519Signer{identity, ed25519.NewKeyFromSeed(make([]byte, ed25519.SeedSize))}},
	} {
		t.Run(test.name, func(t *testing.T) {
			invalid := request
			invalid.ManifestPath = writeFixture(t, root, test.name+"/plugin.yaml", test.manifest)
			invalid.Signer = test.signer
			invalid.OutputDir = filepath.Join(root, test.name+"-output")
			if _, err := BuildPackage(t.Context(), invalid); err == nil {
				t.Fatal("made a package with incompatible signer metadata")
			}
			if _, err := os.Stat(invalid.OutputDir); !os.IsNotExist(err) {
				t.Fatal("failed packaging published an output directory")
			}
		})
	}
}

func TestSignerAndValidatorRequired(t *testing.T) {
	t.Parallel()
	_, err := BuildPackage(context.Background(), PackageRequest{})
	if err == nil {
		t.Fatal("BuildPackage accepted a request without signer and validator")
	}
}

func TestPackageRefusesExistingOutput(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	manifest := writeFixture(t, root, "plugin.yaml", "schema_version: 1\n")
	artifact := writeFixture(t, root, "plugin.wasm", "wasm")
	license := writeFixture(t, root, "LICENSE", "license")
	output := filepath.Join(root, "existing")
	if err := os.Mkdir(output, 0o755); err != nil {
		t.Fatal(err)
	}
	_, err := BuildPackage(context.Background(), PackageRequest{
		ManifestPath: manifest, ArtifactPath: artifact, NoticePaths: []string{license}, OutputDir: output,
		Signer: deterministicSigner{}, Validator: inspectingValidator{t: t},
	})
	if err == nil {
		t.Fatal("BuildPackage overwrote an existing output")
	}
}

func TestPackageUsesManifestArtifactPathAndIncludesSchemas(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	manifest := writeFixture(t, root, "plugin.yaml", "schema_version: 1\n")
	artifact := writeFixture(t, root, "plugin.exe", "binary")
	schema := writeFixture(t, root, "config.schema.json", `{}`)
	license := writeFixture(t, root, "LICENSE", "license")
	output := filepath.Join(root, "package")
	validator := validatorFunc(func(_ context.Context, packageDir string) error {
		for _, name := range []string{"artifacts/plugin", "config.schema.json"} {
			if _, err := os.Stat(filepath.Join(packageDir, filepath.FromSlash(name))); err != nil {
				t.Fatalf("package lacks %s: %v", name, err)
			}
		}
		return nil
	})
	_, err := BuildPackage(context.Background(), PackageRequest{
		ManifestPath: manifest, ArtifactPath: artifact, ArtifactDestination: "artifacts/plugin",
		ExtraFiles: map[string]string{"config.schema.json": schema}, NoticePaths: []string{license},
		OutputDir: output, Signer: deterministicSigner{}, Validator: validator,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := BuildPackage(context.Background(), PackageRequest{
		ManifestPath: manifest, ArtifactPath: artifact, ArtifactDestination: "../escape",
		NoticePaths: []string{license}, OutputDir: filepath.Join(root, "escape"),
		Signer: deterministicSigner{}, Validator: validator,
	}); err == nil {
		t.Fatal("package accepted an artifact path escape")
	}
}

func TestPackageAppliesDeclaredArtifactMode(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	manifest := writeFixture(t, root, "plugin.yaml", "schema_version: 1\n")
	artifact := writeFixture(t, root, "plugin", "binary")
	license := writeFixture(t, root, "LICENSE", "license")
	output := filepath.Join(root, "package")
	result, err := BuildPackage(context.Background(), PackageRequest{
		ManifestPath: manifest, ArtifactPath: artifact, ArtifactDestination: "artifacts/linux-amd64/plugin", ArtifactMode: "executable",
		NoticePaths: []string{license}, OutputDir: output, Signer: deterministicSigner{}, Validator: validatorFunc(func(context.Context, string) error { return nil }),
	})
	if err != nil {
		t.Fatal(err)
	}
	digest, err := DigestTree(output)
	if err != nil {
		t.Fatal(err)
	}
	if digest != result.PackageDigest {
		t.Fatalf("executable DigestTree = %s, BuildPackage = %s", digest, result.PackageDigest)
	}
	data, err := os.ReadFile(filepath.Join(output, "package.files.json"))
	if err != nil {
		t.Fatal(err)
	}
	var fileManifest packageFileManifest
	if err := json.Unmarshal(data, &fileManifest); err != nil {
		t.Fatal(err)
	}
	found := false
	for _, record := range fileManifest.Files {
		if record.Path == "artifacts/linux-amd64/plugin" {
			found = true
			if record.Mode != "0755" {
				t.Fatalf("artifact mode = %s, want 0755", record.Mode)
			}
		}
	}
	if !found {
		t.Fatal("package.files.json lacks executable artifact")
	}
}

func TestPackageSPDXValidatorRejectsNonSchemaShape(t *testing.T) {
	t.Parallel()
	invalid := []byte(`{
  "spdxVersion": "SPDX-2.3",
  "dataLicense": "CC0-1.0",
  "name": "missing-required-fields",
  "creationInfo": {"created": "1970-01-01T00:00:00Z", "creators": ["Tool: fixture"]},
  "documentNamespace": "https://spdx.org/spdxdocs/fixture",
  "documentDescribes": ["SPDXRef-File-001"],
  "files": [{"SPDXID": "SPDXRef-File-001", "fileName": "./artifact", "sha256": "deadbeef"}]
}`)
	if err := ValidateSPDX23JSON(invalid); err == nil {
		t.Fatal("non-schema SPDX document was accepted")
	}
}

func writeFixture(t *testing.T, root, name, contents string) string {
	t.Helper()
	path := filepath.Join(root, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(contents), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}
