package main

import (
	"context"
	"crypto/mldsa"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	pluginsdk "github.com/sakullla/nginx-reverse-emby/plugin-sdk/go"
	"github.com/sakullla/sakullla-plugins/internal/buildkit"
	"github.com/sakullla/sakullla-plugins/internal/pluginmanifest"
)

func main() {
	if err := run(context.Background(), os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "nre-package:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string) error {
	flags := flag.NewFlagSet("nre-package", flag.ContinueOnError)
	source := flags.String("source", ".", "clean source directory used by the build command")
	buildCommand := flags.String("build-command", "", "artifact builder executable")
	var buildArgs stringFlags
	flags.Var(&buildArgs, "build-arg", "artifact builder argument (repeatable)")
	goVersion := flags.String("go-version", "1.27.4", "required Go version")
	rustVersion := flags.String("rust-version", "1.100.1", "required Rust version")
	protocVersion := flags.String("protoc-version", "36.2", "required protoc version")
	manifest := flags.String("manifest", "", "path to canonical plugin.yaml")
	artifact := flags.String("artifact", "", "path to the built artifact")
	notices := flags.String("notices", "LICENSE", "comma-separated NOTICE/license files")
	output := flags.String("output", "", "new output package directory")
	signerCommand := flags.String("signer-command", "", "external signer provider executable")
	var signerArgs stringFlags
	flags.Var(&signerArgs, "signer-arg", "external signer provider argument (repeatable)")
	signerIdentity := flags.String("signer-identity", "", "expected external signer identity")
	publicKeyFile := flags.String("public-key-file", "", "file containing the pinned lowercase-hex raw ML-DSA-65 public key")
	validatorCommand := flags.String("validator-command", "", "pinned validator executable")
	var validatorArgs stringFlags
	flags.Var(&validatorArgs, "validator-arg", "pinned validator argument (repeatable)")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if flags.NArg() != 0 {
		return fmt.Errorf("unexpected positional arguments: %v", flags.Args())
	}
	if *signerCommand == "" || *signerIdentity == "" || *publicKeyFile == "" || *validatorCommand == "" {
		return fmt.Errorf("--signer-command, --signer-identity, --public-key-file, and --validator-command are required")
	}
	keyWire, err := os.ReadFile(*publicKeyFile)
	if err != nil {
		return err
	}
	publicKey, err := buildkit.ParseOfficialPublicKeyHex(keyWire)
	if err != nil {
		return err
	}
	if *buildCommand != "" {
		toolchain := buildkit.Toolchain{GoVersion: *goVersion, RustVersion: *rustVersion, ProtocVersion: *protocVersion}
		if err := toolchain.Verify(ctx); err != nil {
			return err
		}
		output, err := buildkit.RunIsolated(ctx, buildkit.CommandSpec{Name: *buildCommand, Args: buildArgs, Dir: *source})
		if err != nil {
			return fmt.Errorf("artifact build failed: %w: %s", err, strings.TrimSpace(string(output)))
		}
	}
	declared, err := pluginmanifest.Load(*manifest)
	if err != nil {
		return err
	}
	destination, mode, err := pluginmanifest.ArtifactDestination(declared)
	if err != nil {
		return err
	}
	result, err := buildkit.BuildPackage(ctx, buildkit.PackageRequest{
		ManifestPath:        *manifest,
		ArtifactPath:        *artifact,
		ArtifactDestination: destination,
		ArtifactMode:        mode,
		ExtraFiles:          pluginmanifest.ExtraFiles(declared, filepath.Dir(*manifest)),
		NoticePaths:         splitList(*notices),
		OutputDir:           *output,
		Signer: buildkit.CommandSigner{
			Command: *signerCommand, Args: signerArgs, Identity: *signerIdentity, Purpose: pluginsdk.OfficialSignaturePurposePackage,
		},
		Validator: packageValidator{
			identity: *signerIdentity,
			key:      publicKey,
			external: buildkit.CommandValidator{Command: *validatorCommand, Args: validatorArgs},
		},
	})
	if err != nil {
		return err
	}
	encoded, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return err
	}
	fmt.Println(string(encoded))
	return nil
}

type packageValidator struct {
	identity string
	key      *mldsa.PublicKey
	external buildkit.CommandValidator
}

func (validator packageValidator) Validate(ctx context.Context, packageDir string) error {
	if err := buildkit.VerifyPackageEnvelopeV2(packageDir, validator.identity, validator.key); err != nil {
		return err
	}
	return validator.external.Validate(ctx, packageDir)
}

type stringFlags []string

func (values *stringFlags) String() string { return strings.Join(*values, ",") }

func (values *stringFlags) Set(value string) error {
	*values = append(*values, value)
	return nil
}

func splitList(value string) []string {
	var values []string
	for _, item := range strings.Split(value, ",") {
		if item = strings.TrimSpace(item); item != "" {
			values = append(values, item)
		}
	}
	return values
}
