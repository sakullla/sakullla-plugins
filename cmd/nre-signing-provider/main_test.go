package main

import (
	"bytes"
	"crypto/ed25519"
	"crypto/mldsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	pluginsdk "github.com/sakullla/nginx-reverse-emby/plugin-sdk/go"
)

func TestKeygenProducesMatchingPKCS8AndPublicIdentity(t *testing.T) {
	root := filepath.Join(t.TempDir(), "keys")
	var output bytes.Buffer
	if err := run([]string{"keygen", "--output", root}, bytes.NewReader(nil), &output); err != nil {
		t.Fatal(err)
	}
	encoded, err := os.ReadFile(filepath.Join(root, "private-key.pkcs8.base64"))
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("NRE_TEST_SIGNING_KEY", string(bytes.TrimSpace(encoded)))
	privateKey, err := privateKeyFromEnvironment("NRE_TEST_SIGNING_KEY")
	if err != nil {
		t.Fatal(err)
	}
	publicKey, err := publicKeyFromFile(filepath.Join(root, "public-key.hex"))
	if err != nil || !privateKey.PublicKey().Equal(publicKey) {
		t.Fatalf("keygen did not produce a matching pair: %v", err)
	}
	if bytes.Contains(output.Bytes(), bytes.TrimSpace(encoded)) {
		t.Fatal("keygen emitted private key material")
	}
	if err := run([]string{"keygen", "--output", root}, bytes.NewReader(nil), &output); err == nil {
		t.Fatal("keygen overwrote an existing private key")
	}
}

func TestSignUsesPKCS8SecretWithoutEmittingIt(t *testing.T) {
	privateKey, err := mldsa.NewPrivateKey(mldsa.MLDSA65(), bytes.Repeat([]byte{0x19}, mldsa.PrivateKeySize))
	if err != nil {
		t.Fatal(err)
	}
	der, err := x509.MarshalPKCS8PrivateKey(privateKey)
	if err != nil {
		t.Fatal(err)
	}
	const env = "NRE_TEST_SIGNING_KEY"
	const identity = "sakullla-interop-key"
	t.Setenv(env, base64.StdEncoding.EncodeToString(der))
	digest := sha256.Sum256([]byte("official payload"))
	sign := func(t *testing.T, purpose string) []byte {
		t.Helper()
		request, _ := json.Marshal(map[string]string{
			"digest_sha256": base64.StdEncoding.EncodeToString(digest[:]),
			"identity":      identity,
			"purpose":       purpose,
		})
		var output bytes.Buffer
		if err := run([]string{"sign", "--key-env", env}, bytes.NewReader(request), &output); err != nil {
			t.Fatal(err)
		}
		if bytes.Contains(output.Bytes(), []byte(os.Getenv(env))) {
			t.Fatal("provider emitted private key material")
		}
		return output.Bytes()
	}

	for _, purpose := range []string{pluginsdk.OfficialSignaturePurposePackage, pluginsdk.OfficialSignaturePurposeProvenance} {
		t.Run(purpose, func(t *testing.T) {
			output := sign(t, purpose)
			if !bytes.Equal(output, sign(t, purpose)) {
				t.Fatal("signature differs across identical requests")
			}
			var response struct {
				Algorithm string `json:"algorithm"`
				Identity  string `json:"identity"`
				Purpose   string `json:"purpose"`
				Signature string `json:"signature"`
			}
			if err := json.Unmarshal(output, &response); err != nil {
				t.Fatal(err)
			}
			if response.Algorithm != pluginsdk.OfficialSignatureAlgorithmV2 ||
				response.Identity != identity || response.Purpose != purpose {
				t.Fatal("provider response metadata does not match request")
			}
			envelope := pluginsdk.OfficialSignatureEnvelope{
				SchemaVersion: 2, Algorithm: response.Algorithm, Identity: response.Identity,
				Purpose: response.Purpose, PayloadSHA256: hex.EncodeToString(digest[:]), Signature: response.Signature,
			}
			if err := pluginsdk.VerifyOfficialSignatureV2(envelope, identity, purpose, digest, privateKey.PublicKey()); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestSignRejectsInvalidRequestAndKeys(t *testing.T) {
	const env = "NRE_TEST_SIGNING_KEY"
	args := []string{"sign", "--key-env", env}
	key, err := mldsa.GenerateKey(mldsa.MLDSA65())
	if err != nil {
		t.Fatal(err)
	}
	der, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		t.Fatal(err)
	}
	secret := base64.StdEncoding.EncodeToString(der)
	t.Setenv(env, secret)
	digest := base64.StdEncoding.EncodeToString(make([]byte, sha256.Size))
	valid := `{"digest_sha256":"` + digest + `","identity":"sakullla-interop-key","purpose":"package"}`
	for _, test := range []struct {
		name string
		wire string
	}{
		{"missing purpose", strings.Replace(valid, `,"purpose":"package"`, "", 1)},
		{"unsupported purpose", strings.Replace(valid, `"package"`, `"other"`, 1)},
		{"noncanonical identity", strings.Replace(valid, "sakullla-interop-key", "UPPERCASE", 1)},
		{"duplicate field", strings.Replace(valid, "{", `{"purpose":"provenance",`, 1)},
		{"noncanonical digest", strings.Replace(valid, digest, digest+`\n`, 1)},
		{"hex digest", strings.Replace(valid, digest, base64.StdEncoding.EncodeToString([]byte(strings.Repeat("0", 64))), 1)},
		{"trailing JSON", valid + "{}"},
		{"oversized input", valid + strings.Repeat(" ", 8192)},
	} {
		t.Run(test.name, func(t *testing.T) {
			var output bytes.Buffer
			if err := run(args, strings.NewReader(test.wire), &output); err == nil || output.Len() != 0 {
				t.Fatal("invalid request was signed or produced stdout")
			}
		})
	}
	legacyDER, err := x509.MarshalPKCS8PrivateKey(ed25519.NewKeyFromSeed(make([]byte, ed25519.SeedSize)))
	if err != nil {
		t.Fatal(err)
	}
	wrongSize, err := mldsa.GenerateKey(mldsa.MLDSA44())
	if err != nil {
		t.Fatal(err)
	}
	wrongSizeDER, err := x509.MarshalPKCS8PrivateKey(wrongSize)
	if err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		name string
		key  string
	}{
		{"Ed25519 key", base64.StdEncoding.EncodeToString(legacyDER)},
		{"ML-DSA-44 key", base64.StdEncoding.EncodeToString(wrongSizeDER)},
		{"trailing DER", base64.StdEncoding.EncodeToString(append(der, 0))},
		{"noncanonical base64", secret[:4] + "\n" + secret[4:]},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Setenv(env, test.key)
			var output bytes.Buffer
			if err := run(args, strings.NewReader(valid), &output); err == nil || output.Len() != 0 {
				t.Fatal("invalid key was used for signing or produced stdout")
			}
		})
	}
}

func TestPublicKeyFileIsCanonical(t *testing.T) {
	path := filepath.Join(t.TempDir(), "official.hex")
	privateKey, err := mldsa.NewPrivateKey(mldsa.MLDSA65(), make([]byte, mldsa.PrivateKeySize))
	if err != nil {
		t.Fatal(err)
	}
	want := privateKey.PublicKey()
	encoded := hex.EncodeToString(want.Bytes())
	if err := os.WriteFile(path, []byte(encoded+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := publicKeyFromFile(path)
	if err != nil || !want.Equal(got) {
		t.Fatalf("canonical key was rejected: %v", err)
	}
	for _, input := range []string{"not-a-key\n", strings.ToUpper(encoded), " " + encoded, encoded + "\n\n", encoded[:32]} {
		if err := os.WriteFile(path, []byte(input), 0o644); err != nil {
			t.Fatal(err)
		}
		if _, err := publicKeyFromFile(path); err == nil {
			t.Fatal("invalid or noncanonical public key was accepted")
		}
	}
}
