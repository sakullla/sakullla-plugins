package buildkit

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/mldsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	jsonv2 "encoding/json/v2"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	pluginsdk "github.com/sakullla/nginx-reverse-emby/plugin-sdk/go"
	"github.com/sakullla/sakullla-plugins/internal/pluginmanifest"
)

type Signature struct {
	Algorithm string `json:"algorithm"`
	Identity  string `json:"identity"`
	Purpose   string `json:"purpose,omitempty"`
	Value     []byte `json:"-"`
}

type Signer interface {
	Sign(context.Context, []byte) (Signature, error)
}

type CommandSigner struct {
	Command  string
	Args     []string
	Identity string
	Purpose  string
}

func (signer CommandSigner) Sign(ctx context.Context, digest []byte) (Signature, error) {
	if signer.Command == "" || signer.Identity == "" {
		return Signature{}, fmt.Errorf("official signer command and identity are required")
	}
	if len(digest) != sha256.Size {
		return Signature{}, fmt.Errorf("official signer requires 32 raw SHA-256 bytes")
	}
	if _, _, err := pluginsdk.OfficialSignatureV2Input(signer.Identity, signer.Purpose, [sha256.Size]byte(digest)); err != nil {
		return Signature{}, err
	}
	request, err := json.Marshal(struct {
		Digest   string `json:"digest_sha256"`
		Identity string `json:"identity"`
		Purpose  string `json:"purpose"`
	}{base64.StdEncoding.EncodeToString(digest), signer.Identity, signer.Purpose})
	if err != nil {
		return Signature{}, err
	}
	command := exec.CommandContext(ctx, signer.Command, signer.Args...)
	command.Stdin = bytes.NewReader(append(request, '\n'))
	var stdout, stderr bytes.Buffer
	command.Stdout = &stdout
	command.Stderr = &stderr
	if err := command.Run(); err != nil {
		return Signature{}, fmt.Errorf("signer provider failed: %w: %s", err, strings.TrimSpace(stderr.String()))
	}
	var response struct {
		Algorithm string `json:"algorithm"`
		Identity  string `json:"identity"`
		Purpose   string `json:"purpose"`
		Signature string `json:"signature"`
	}
	if err := jsonv2.Unmarshal(stdout.Bytes(), &response, jsonv2.RejectUnknownMembers(true)); err != nil {
		return Signature{}, fmt.Errorf("decode signer response: %w", err)
	}
	if response.Identity != signer.Identity || response.Purpose != signer.Purpose || response.Algorithm != pluginsdk.OfficialSignatureAlgorithmV2 {
		return Signature{}, fmt.Errorf("signer response identity, purpose, or algorithm mismatch")
	}
	value, err := base64.StdEncoding.Strict().DecodeString(response.Signature)
	if err != nil || len(value) != mldsa.MLDSA65().SignatureSize() || base64.StdEncoding.EncodeToString(value) != response.Signature {
		return Signature{}, fmt.Errorf("signer response is not a canonical ML-DSA-65 signature")
	}
	return Signature{Algorithm: response.Algorithm, Identity: response.Identity, Purpose: response.Purpose, Value: value}, nil
}

type Validator interface {
	Validate(context.Context, string) error
}

type CommandValidator struct {
	Command string
	Args    []string
}

func (validator CommandValidator) Validate(ctx context.Context, packageDir string) error {
	if validator.Command == "" {
		return fmt.Errorf("validator command is required")
	}
	args := append(append([]string{}, validator.Args...), packageDir)
	command := exec.CommandContext(ctx, validator.Command, args...)
	output, err := command.CombinedOutput()
	if err != nil {
		return fmt.Errorf("validator rejected package: %w: %s", err, strings.TrimSpace(string(output)))
	}
	return nil
}

// ParseOfficialPublicKeyHex parses a pinned ML-DSA-65 raw public key written as
// lowercase hex, optionally followed by the newline used in public key files.
func ParseOfficialPublicKeyHex(wire []byte) (*mldsa.PublicKey, error) {
	text := strings.TrimSuffix(string(wire), "\n")
	raw, err := hex.DecodeString(text)
	if err != nil || len(raw) != mldsa.MLDSA65().PublicKeySize() || hex.EncodeToString(raw) != text {
		return nil, fmt.Errorf("trusted public key is not canonical lowercase ML-DSA-65 hex")
	}
	key, err := mldsa.NewPublicKey(mldsa.MLDSA65(), raw)
	if err != nil || !bytes.Equal(key.Bytes(), raw) {
		return nil, fmt.Errorf("trusted public key is not a canonical ML-DSA-65 public key")
	}
	return key, nil
}

// VerifyPackageEnvelopeV2 authenticates a package against an explicitly
// provisioned ML-DSA-65 key and checks that its manifest names that signer.
func VerifyPackageEnvelopeV2(packageDir, identity string, publicKey *mldsa.PublicKey) error {
	document, digest, err := readPackageEnvelope(packageDir)
	if err != nil {
		return err
	}
	if err := pluginsdk.VerifyOfficialSignatureV2(document, identity, pluginsdk.OfficialSignaturePurposePackage, digest, publicKey); err != nil {
		return err
	}
	return verifyPackageSignerManifest(packageDir, document.Algorithm, document.Identity)
}

// VerifyPackageEnvelope verifies the legacy Ed25519 envelope used by fixtures.
func VerifyPackageEnvelope(packageDir, identity string, publicKey ed25519.PublicKey) error {
	if identity == "" || len(publicKey) != ed25519.PublicKeySize {
		return fmt.Errorf("legacy signer identity and Ed25519 public key are required")
	}
	document, digest, err := readPackageEnvelope(packageDir)
	if err != nil {
		return err
	}
	if document.SchemaVersion != 1 || document.Algorithm != "ed25519" || document.Identity != identity || document.Purpose != "" {
		return fmt.Errorf("legacy package signature identity, algorithm, or purpose mismatch")
	}
	signature, err := base64.StdEncoding.Strict().DecodeString(document.Signature)
	if err != nil || len(signature) != ed25519.SignatureSize || base64.StdEncoding.EncodeToString(signature) != document.Signature {
		return fmt.Errorf("package signature is not canonical Ed25519 base64")
	}
	if !ed25519.Verify(publicKey, digest[:], signature) {
		return fmt.Errorf("package Ed25519 signature is invalid")
	}
	return nil
}

func verifyPackageSignerManifest(packageDir, algorithm, identity string) error {
	manifest, err := pluginmanifest.Load(filepath.Join(packageDir, "plugin.yaml"))
	if err != nil {
		return err
	}
	if manifest.Signature == (pluginmanifest.Signature{}) && algorithm != pluginsdk.OfficialSignatureAlgorithmV2 {
		return nil
	}
	if manifest.Signature != (pluginmanifest.Signature{Algorithm: algorithm, KeyID: identity, File: "signature.json"}) {
		return fmt.Errorf("package manifest signature declaration differs from its signer")
	}
	return nil
}

func readPackageEnvelope(packageDir string) (pluginsdk.OfficialSignatureEnvelope, [sha256.Size]byte, error) {
	var document pluginsdk.OfficialSignatureEnvelope
	var digest [sha256.Size]byte
	if err := readPackageJSON(packageDir, "signature.json", &document); err != nil {
		return document, digest, err
	}
	digestBytes, err := hex.DecodeString(document.PayloadSHA256)
	if err != nil || len(digestBytes) != len(digest) || hex.EncodeToString(digestBytes) != document.PayloadSHA256 {
		return document, digest, fmt.Errorf("package signature payload digest is not lowercase SHA-256")
	}
	if err := verifyPackageFileManifest(packageDir, document.PayloadSHA256); err != nil {
		return document, digest, err
	}
	return document, [sha256.Size]byte(digestBytes), nil
}

func readPackageJSON(packageDir, name string, value any) error {
	data, err := os.ReadFile(filepath.Join(packageDir, name))
	if err != nil {
		return err
	}
	if err := jsonv2.Unmarshal(data, value, jsonv2.RejectUnknownMembers(true)); err != nil {
		return fmt.Errorf("decode %s: %w", name, err)
	}
	return nil
}

func verifyPackageFileManifest(packageDir, payloadDigest string) error {
	var manifest packageFileManifest
	if err := readPackageJSON(packageDir, "package.files.json", &manifest); err != nil {
		return err
	}
	modeOverrides := make(map[string]string, len(manifest.Files))
	for _, record := range manifest.Files {
		if record.Mode != "0644" && record.Mode != "0755" {
			return fmt.Errorf("package file manifest contains invalid mode %q", record.Mode)
		}
		modeOverrides[record.Path] = record.Mode
	}
	records, err := recordsForTreeWithModes(packageDir, map[string]bool{"package.files.json": true, "signature.json": true}, modeOverrides)
	if err != nil {
		return err
	}
	if digestRecords(records) != payloadDigest {
		return fmt.Errorf("package payload digest mismatch")
	}
	if manifest.SchemaVersion != 1 || manifest.PayloadSHA256 != payloadDigest || len(manifest.Files) != len(records) {
		return fmt.Errorf("package file manifest does not match signed payload")
	}
	for index := range records {
		if manifest.Files[index] != records[index] {
			return fmt.Errorf("package file manifest entry %d differs from payload", index)
		}
	}
	return nil
}
