package release

import (
	"bytes"
	"crypto/mldsa"
	"encoding/base64"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"

	pluginsdk "github.com/sakullla/nginx-reverse-emby/plugin-sdk/go"
	"github.com/sakullla/sakullla-plugins/internal/pluginmanifest"
	"go.yaml.in/yaml/v4"
)

type SignerTrust struct {
	Identity  string
	PublicKey *mldsa.PublicKey
}

func (trust SignerTrust) ManifestSignature() pluginmanifest.Signature {
	return pluginmanifest.Signature{Algorithm: pluginsdk.OfficialSignatureAlgorithmV2, KeyID: trust.Identity, File: "signature.json"}
}

type officialMarketLock struct {
	SchemaVersion     int      `yaml:"schema_version"`
	Repository        string   `yaml:"repository"`
	RefKind           string   `yaml:"ref_kind"`
	RefName           string   `yaml:"ref_name"`
	SDKABIs           []string `yaml:"sdk_abis"`
	SignatureKeyID    string   `yaml:"signature_key_id"`
	PostQuantumSigner struct {
		KeyID     string `yaml:"key_id"`
		PublicKey string `yaml:"public_key"`
	} `yaml:"post_quantum_signer"`
}

// LoadSignerTrust reads the same public policy file provisioned on the host.
// The official publisher is restricted to the public official-market branch.
func LoadSignerTrust(name string, isolated bool) (SignerTrust, error) {
	info, err := os.Lstat(name)
	if err != nil {
		return SignerTrust{}, fmt.Errorf("read official trust lock: %w", err)
	}
	if !info.Mode().IsRegular() {
		return SignerTrust{}, fmt.Errorf("official trust lock must be a regular file")
	}
	data, err := os.ReadFile(name)
	if err != nil {
		return SignerTrust{}, fmt.Errorf("read official trust lock: %w", err)
	}
	decoder := yaml.NewDecoder(bytes.NewReader(data))
	decoder.KnownFields(true)
	var lock officialMarketLock
	if err := decoder.Decode(&lock); err != nil {
		return SignerTrust{}, fmt.Errorf("decode official trust lock: %w", err)
	}
	var trailing any
	if err := decoder.Decode(&trailing); err != io.EOF {
		return SignerTrust{}, fmt.Errorf("official trust lock must contain exactly one YAML document")
	}
	slices.Sort(lock.SDKABIs)
	if lock.SchemaVersion != 1 || lock.Repository != "https://github.com/sakullla/sakullla-plugins.git" ||
		lock.RefKind != "branch" || lock.RefName != "official-market" ||
		!slices.Equal(lock.SDKABIs, []string{pluginsdk.PolicyABIV1, pluginsdk.RPCABIV1}) ||
		lock.SignatureKeyID != pluginmanifest.OfficialKeyID {
		return SignerTrust{}, fmt.Errorf("official trust lock repository, ref, ABI, or legacy identity differs")
	}
	identity := lock.PostQuantumSigner.KeyID
	if !isolated && (strings.Contains(identity, "test") || strings.Contains(identity, "fixture") ||
		strings.Contains(identity, "development")) {
		return SignerTrust{}, fmt.Errorf("test signer identity requires an isolated release candidate")
	}
	encoded := lock.PostQuantumSigner.PublicKey
	raw, err := base64.StdEncoding.Strict().DecodeString(encoded)
	if err != nil || len(raw) != mldsa.MLDSA65().PublicKeySize() ||
		base64.StdEncoding.EncodeToString(raw) != encoded {
		return SignerTrust{}, fmt.Errorf("official trust lock requires a canonical base64 raw ML-DSA-65 public key")
	}
	key, err := mldsa.NewPublicKey(mldsa.MLDSA65(), raw)
	if err != nil {
		return SignerTrust{}, fmt.Errorf("parse official ML-DSA-65 public key: %w", err)
	}
	trust := SignerTrust{Identity: identity, PublicKey: key}
	if err := trust.validate(); err != nil {
		return SignerTrust{}, err
	}
	return trust, nil
}

func (trust SignerTrust) validate() error {
	if trust.Identity == pluginmanifest.OfficialKeyID || trust.PublicKey == nil || trust.PublicKey.Parameters() != mldsa.MLDSA65() {
		return fmt.Errorf("official trust requires a distinct ML-DSA-65 signer identity and public key")
	}
	if _, _, err := pluginsdk.OfficialSignatureV2Input(trust.Identity, pluginsdk.OfficialSignaturePurposeProvenance, [32]byte{}); err != nil {
		return fmt.Errorf("official trust signer: %w", err)
	}
	return nil
}
