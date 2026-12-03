package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/sakullla/sakullla-plugins/internal/buildkit"
	"github.com/sakullla/sakullla-plugins/internal/ci/release"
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
	manifest := flags.String("manifest", "", "path to the source plugin.yaml")
	artifact := flags.String("artifact", "", "path to the built artifact")
	var additionalArtifacts artifactFlags
	flags.Var(&additionalArtifacts, "additional-artifact", "secondary artifact as PACKAGE_PATH=BUILT_FILE (repeatable)")
	notices := flags.String("notices", "LICENSE", "comma-separated NOTICE/license files")
	output := flags.String("output", "", "new output package directory")
	signerSpec := flags.String("signer", "", "signer provider descriptor as env:NAME")
	trustPath := flags.String("official-trust-lock", "", "host-compatible official market lock with a pinned ML-DSA-65 public key")
	isolatedSigner := flags.Bool("isolated-signer", false, "allow a test identity for a locally verified package")
	validatorCommand := flags.String("validator-command", "", "optional validator executable run after official trust validation")
	var validatorArgs stringFlags
	flags.Var(&validatorArgs, "validator-arg", "pinned validator argument (repeatable)")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if flags.NArg() != 0 {
		return fmt.Errorf("unexpected positional arguments: %v", flags.Args())
	}
	if *manifest == "" || *artifact == "" || *output == "" || *signerSpec == "" || *trustPath == "" {
		return fmt.Errorf("--manifest, --artifact, --output, --signer env:NAME, and --official-trust-lock are required")
	}
	if *validatorCommand == "" && len(validatorArgs) != 0 {
		return fmt.Errorf("--validator-arg requires --validator-command")
	}
	trust, err := release.LoadSignerTrust(*trustPath, *isolatedSigner)
	if err != nil {
		return err
	}
	signer, err := release.LoadProvider(*signerSpec, trust)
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
	sourceRoot := filepath.Dir(*manifest)
	bound, wire, err := release.RenderPackageManifest(declared, sourceRoot, declared.ID, *artifact, additionalArtifacts, trust)
	if err != nil {
		return err
	}
	destination, mode, err := pluginmanifest.ArtifactDestination(bound)
	if err != nil {
		return err
	}
	extraFiles := pluginmanifest.ExtraFiles(bound, sourceRoot)
	for _, entry := range bound.Artifacts {
		if entry.Path == destination {
			continue
		}
		source := additionalArtifacts[entry.Path]
		if source == "" {
			return fmt.Errorf("secondary artifact %q requires --additional-artifact", entry.Path)
		}
		extraFiles[entry.Path] = source
	}
	rendered, err := os.CreateTemp("", "nre-package-manifest-*.yaml")
	if err != nil {
		return err
	}
	defer os.Remove(rendered.Name())
	_, writeErr := rendered.Write(wire)
	if err := errors.Join(writeErr, rendered.Close()); err != nil {
		return err
	}
	result, err := buildkit.BuildPackage(ctx, buildkit.PackageRequest{
		ManifestPath:        rendered.Name(),
		ArtifactPath:        *artifact,
		ArtifactDestination: destination,
		ArtifactMode:        mode,
		ExtraFiles:          extraFiles,
		NoticePaths:         splitList(*notices),
		OutputDir:           *output,
		Signer:              signer,
		Validator: packageValidator{
			trust:    trust,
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
	trust    release.SignerTrust
	external buildkit.CommandValidator
}

func (validator packageValidator) Validate(ctx context.Context, packageDir string) error {
	if err := release.ValidateSignedPackage(packageDir, validator.trust); err != nil {
		return err
	}
	if validator.external.Command == "" {
		return nil
	}
	return validator.external.Validate(ctx, packageDir)
}

type artifactFlags map[string]string

func (values artifactFlags) String() string {
	return fmt.Sprint(map[string]string(values))
}

func (values *artifactFlags) Set(value string) error {
	destination, source, ok := strings.Cut(value, "=")
	if !ok || destination == "" || source == "" {
		return fmt.Errorf("expected PACKAGE_PATH=BUILT_FILE")
	}
	if _, exists := (*values)[destination]; exists {
		return fmt.Errorf("secondary artifact %q is already specified", destination)
	}
	if *values == nil {
		*values = make(artifactFlags)
	}
	(*values)[destination] = source
	return nil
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
