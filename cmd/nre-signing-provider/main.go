package main

import (
	"bytes"
	"crypto/mldsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	jsonv2 "encoding/json/v2"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	pluginsdk "github.com/sakullla/nginx-reverse-emby/plugin-sdk/go"
	"github.com/sakullla/sakullla-plugins/internal/buildkit"
)

const defaultKeyEnvironment = "NRE_OFFICIAL_MLDSA65_PRIVATE_KEY"

func main() {
	if err := run(os.Args[1:], os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "nre-signing-provider:", err)
		os.Exit(1)
	}
}

func run(args []string, stdin io.Reader, stdout io.Writer) error {
	if len(args) == 0 {
		return errors.New("expected keygen, sign, or verify")
	}
	switch args[0] {
	case "keygen":
		flags := flag.NewFlagSet("keygen", flag.ContinueOnError)
		output := flags.String("output", "", "directory for the private secret and public identity")
		if err := flags.Parse(args[1:]); err != nil {
			return err
		}
		if flags.NArg() != 0 || *output == "" {
			return errors.New("keygen requires --output DIR")
		}
		return generateKey(*output, stdout)
	case "sign":
		flags := flag.NewFlagSet("sign", flag.ContinueOnError)
		keyEnvironment := flags.String("key-env", defaultKeyEnvironment, "environment variable containing a base64 PKCS#8 ML-DSA-65 private key")
		if err := flags.Parse(args[1:]); err != nil {
			return err
		}
		if flags.NArg() != 0 {
			return errors.New("sign accepts no positional arguments")
		}
		return signRequest(stdin, stdout, *keyEnvironment)
	case "verify":
		flags := flag.NewFlagSet("verify", flag.ContinueOnError)
		publicKeyFile := flags.String("public-key-file", "", "file containing the trusted lowercase-hex raw ML-DSA-65 public key")
		identity := flags.String("identity", "", "required signer identity")
		if err := flags.Parse(args[1:]); err != nil {
			return err
		}
		if flags.NArg() != 1 || *identity == "" || *publicKeyFile == "" {
			return errors.New("verify requires --public-key-file FILE --identity ID PACKAGE_DIR")
		}
		return verifyPackageSignature(flags.Arg(0), *identity, *publicKeyFile)
	default:
		return fmt.Errorf("unknown subcommand %q", args[0])
	}
}

func generateKey(output string, stdout io.Writer) error {
	if err := os.MkdirAll(output, 0o700); err != nil {
		return err
	}
	privatePath := filepath.Join(output, "private-key.pkcs8.base64")
	publicPath := filepath.Join(output, "public-key.hex")
	for _, path := range []string{privatePath, publicPath} {
		if _, err := os.Lstat(path); err == nil {
			return fmt.Errorf("refusing to overwrite %s", path)
		} else if !os.IsNotExist(err) {
			return err
		}
	}
	privateKey, err := mldsa.GenerateKey(mldsa.MLDSA65())
	if err != nil {
		return err
	}
	der, err := x509.MarshalPKCS8PrivateKey(privateKey)
	if err != nil {
		return err
	}
	defer clear(der)
	encoded := append(base64.StdEncoding.AppendEncode(nil, der), '\n')
	defer clear(encoded)
	if err := writeNewKeyFile(privatePath, encoded, 0o600); err != nil {
		return err
	}
	publicKeyHex := hex.EncodeToString(privateKey.PublicKey().Bytes())
	if err := writeNewKeyFile(publicPath, []byte(publicKeyHex+"\n"), 0o644); err != nil {
		return errors.Join(err, os.Remove(privatePath))
	}
	_, err = fmt.Fprintf(stdout, "private_secret_file=%s\npublic_key_file=%s\npublic_key_hex=%s\n", privatePath, publicPath, publicKeyHex)
	return err
}

func writeNewKeyFile(path string, data []byte, mode os.FileMode) error {
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, mode)
	if err != nil {
		return err
	}
	_, writeErr := file.Write(data)
	if err := errors.Join(writeErr, file.Close()); err != nil {
		return errors.Join(err, os.Remove(path))
	}
	return nil
}

func signRequest(stdin io.Reader, stdout io.Writer, keyEnvironment string) error {
	const maxRequestBytes = 8192
	data, err := io.ReadAll(io.LimitReader(stdin, maxRequestBytes+1))
	if err != nil {
		return err
	}
	if len(data) > maxRequestBytes {
		return errors.New("signing request exceeds size limit")
	}
	var request struct {
		Digest   string `json:"digest_sha256"`
		Identity string `json:"identity"`
		Purpose  string `json:"purpose"`
	}
	if err := jsonv2.Unmarshal(data, &request, jsonv2.RejectUnknownMembers(true)); err != nil {
		return fmt.Errorf("decode signing request: %w", err)
	}
	digest, err := base64.StdEncoding.Strict().DecodeString(request.Digest)
	if err != nil || len(digest) != sha256.Size || base64.StdEncoding.EncodeToString(digest) != request.Digest {
		return errors.New("signing digest must be canonical base64 for 32 raw SHA-256 bytes")
	}
	message, options, err := pluginsdk.OfficialSignatureV2Input(request.Identity, request.Purpose, [sha256.Size]byte(digest))
	if err != nil {
		return err
	}
	privateKey, err := privateKeyFromEnvironment(keyEnvironment)
	if err != nil {
		return err
	}
	signature, err := privateKey.SignDeterministic(message, options)
	if err != nil {
		return err
	}
	response := struct {
		Algorithm string `json:"algorithm"`
		Identity  string `json:"identity"`
		Purpose   string `json:"purpose"`
		Signature string `json:"signature"`
	}{Algorithm: pluginsdk.OfficialSignatureAlgorithmV2, Identity: request.Identity, Purpose: request.Purpose, Signature: base64.StdEncoding.EncodeToString(signature)}
	return json.NewEncoder(stdout).Encode(response)
}

func verifyPackageSignature(root, identity, publicKeyFile string) error {
	publicKey, err := publicKeyFromFile(publicKeyFile)
	if err != nil {
		return err
	}
	return buildkit.VerifyPackageEnvelopeV2(root, identity, publicKey)
}

func publicKeyFromFile(path string) (*mldsa.PublicKey, error) {
	value, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return buildkit.ParseOfficialPublicKeyHex(value)
}

func privateKeyFromEnvironment(name string) (*mldsa.PrivateKey, error) {
	if name == "" || name != strings.TrimSpace(name) {
		return nil, errors.New("private key environment name is invalid")
	}
	value := os.Getenv(name)
	if value == "" || value != strings.TrimSpace(value) {
		return nil, fmt.Errorf("private key environment %s is missing or non-canonical", name)
	}
	der, err := base64.StdEncoding.Strict().DecodeString(value)
	defer clear(der)
	canonical := base64.StdEncoding.AppendEncode(nil, der)
	defer clear(canonical)
	if err != nil || !bytes.Equal(canonical, []byte(value)) {
		return nil, errors.New("private key is not canonical base64 PKCS#8")
	}
	parsed, err := x509.ParsePKCS8PrivateKey(der)
	if err != nil {
		return nil, errors.New("private key is not PKCS#8")
	}
	privateKey, ok := parsed.(*mldsa.PrivateKey)
	if !ok || privateKey.PublicKey().Parameters() != mldsa.MLDSA65() {
		return nil, errors.New("private key is not ML-DSA-65")
	}
	canonicalDER, err := x509.MarshalPKCS8PrivateKey(privateKey)
	defer clear(canonicalDER)
	if err != nil || !bytes.Equal(canonicalDER, der) {
		return nil, errors.New("private key is not canonical ML-DSA-65 PKCS#8")
	}
	return privateKey, nil
}
