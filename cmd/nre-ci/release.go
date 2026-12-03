package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	pluginsdk "github.com/sakullla/nginx-reverse-emby/plugin-sdk/go"
	"github.com/sakullla/sakullla-plugins/internal/buildkit"
	cirelease "github.com/sakullla/sakullla-plugins/internal/ci/release"
	"github.com/sakullla/sakullla-plugins/internal/sdklock"
)

const (
	releaseCheckoutCommand = "release-checkout"
	releaseCandidatePath   = "dist/release-candidate"
)

type releaseOptions struct {
	signerSpec, trustPath, lockPath string
	isolatedSigner                  bool
}

func (options *releaseOptions) flags(flags *flag.FlagSet) {
	flags.StringVar(&options.signerSpec, "signer", "", "external official signer provider, as env:NAME")
	flags.StringVar(&options.trustPath, "official-trust-lock", "", "host-compatible official market lock with a pinned ML-DSA-65 public key")
	flags.BoolVar(&options.isolatedSigner, "isolated-signer", false, "allow a test identity for a locally verified candidate")
	flags.StringVar(&options.lockPath, "sdk-lock", "sdk.lock.json", "canonical SDK lock")
}

func (options *releaseOptions) parse(flags *flag.FlagSet, args []string) error {
	if err := flags.Parse(args); err != nil {
		return err
	}
	if flags.NArg() != 0 || options.signerSpec == "" || options.trustPath == "" {
		return fmt.Errorf("release requires --signer env:NAME, --official-trust-lock FILE, and no positional arguments")
	}
	if runtime.GOOS != "linux" || runtime.GOARCH != "amd64" {
		return fmt.Errorf("official release requires a linux-amd64 build host")
	}
	var err error
	options.trustPath, err = filepath.Abs(options.trustPath)
	if err != nil {
		return err
	}
	options.lockPath, err = filepath.Abs(options.lockPath)
	return err
}

func checkRelease(ctx context.Context, args []string) error {
	flags := flag.NewFlagSet("release", flag.ContinueOnError)
	var options releaseOptions
	options.flags(flags)
	reproducible := flags.Bool("verify-reproducible", false, "compare two independent builds of the same Git commit")
	output := flags.String("output", releaseCandidatePath, "candidate output directory")
	if err := options.parse(flags, args); err != nil {
		return err
	}
	root := filepath.Dir(options.lockPath)
	sourceCommit, err := cirelease.SourceCommit(ctx, root)
	if err != nil {
		return err
	}
	trust, err := cirelease.LoadSignerTrust(options.trustPath, options.isolatedSigner)
	if err != nil {
		return err
	}
	if _, err := cirelease.LoadProvider(options.signerSpec, trust); err != nil {
		return err
	}
	destination := *output
	if !filepath.IsAbs(destination) {
		destination = filepath.Join(root, destination)
	}
	if _, err := os.Lstat(destination); !os.IsNotExist(err) {
		if err == nil {
			return fmt.Errorf("release candidate output %q already exists", destination)
		}
		return err
	}
	staging, err := makeReleaseStaging(destination)
	if err != nil {
		return err
	}
	defer os.RemoveAll(staging)
	builds := 1
	if *reproducible {
		builds = 2
	}
	candidate, err := buildReleaseCandidates(ctx, root, sourceCommit, staging, builds, options.runCheckout)
	if err != nil {
		return err
	}
	provenance, err := os.ReadFile(filepath.Join(candidate, "provenance.json"))
	if err != nil {
		return err
	}
	var proof cirelease.Provenance
	if err := json.Unmarshal(provenance, &proof); err != nil {
		return err
	}
	if proof.RepositoryCommit != sourceCommit {
		return fmt.Errorf("candidate source %q differs from selected commit %q", proof.RepositoryCommit, sourceCommit)
	}
	if err := cirelease.Verify(candidate, trust); err != nil {
		return err
	}
	if err := os.Rename(candidate, destination); err != nil {
		return err
	}
	if err := cirelease.PromoteMarket(destination, filepath.Join(root, "market.yaml"), trust); err != nil {
		return errors.Join(err, os.Rename(destination, candidate))
	}
	fmt.Print(string(provenance))
	return nil
}

type releaseCheckoutBuilder func(ctx context.Context, checkout, cacheRoot string) error

func buildReleaseCandidates(ctx context.Context, root, commit, staging string, builds int, build releaseCheckoutBuilder) (string, error) {
	var selectedPath, selectedDigest string
	for index := 1; index <= builds; index++ {
		checkout := filepath.Join(staging, fmt.Sprintf("checkout-%d", index))
		if err := cirelease.CheckoutSource(ctx, root, checkout, commit); err != nil {
			return "", err
		}
		if err := build(ctx, checkout, filepath.Join(staging, fmt.Sprintf("caches-%d", index))); err != nil {
			return "", fmt.Errorf("release build %d: %w", index, err)
		}
		candidate := filepath.Join(checkout, filepath.FromSlash(releaseCandidatePath))
		digest, err := buildkit.DigestTree(candidate)
		if err != nil {
			return "", fmt.Errorf("inspect release build %d: %w", index, err)
		}
		if index == 1 {
			selectedPath, selectedDigest = candidate, digest
		} else if digest != selectedDigest {
			return "", fmt.Errorf("clean release builds are not reproducible: %s != %s", selectedDigest, digest)
		}
	}
	return selectedPath, nil
}

func (options releaseOptions) runCheckout(ctx context.Context, checkout, cacheRoot string) error {
	args := []string{"run", "./cmd/nre-ci", releaseCheckoutCommand,
		"--sdk-lock", filepath.Base(options.lockPath), "--official-trust-lock", options.trustPath, "--signer", options.signerSpec}
	if options.isolatedSigner {
		args = append(args, "--isolated-signer")
	}
	command := exec.CommandContext(ctx, "go", args...)
	command.Dir = checkout
	command.Env = append(cleanGoEnvironment(), "GOFLAGS=-mod=readonly", "SOURCE_DATE_EPOCH=0", "TZ=UTC",
		"GOCACHE="+filepath.Join(cacheRoot, "go-build"), "CARGO_TARGET_DIR="+filepath.Join(cacheRoot, "cargo-target"))
	if output, err := command.CombinedOutput(); err != nil {
		return fmt.Errorf("build from isolated Git checkout: %w: %s", err, strings.TrimSpace(string(output)))
	}
	return nil
}

// The checkout-local command is run from the selected source itself, so the
// release builder's Go source comes from the same commit as its inputs.
func buildReleaseCheckout(ctx context.Context, args []string) error {
	flags := flag.NewFlagSet(releaseCheckoutCommand, flag.ContinueOnError)
	var options releaseOptions
	options.flags(flags)
	if err := options.parse(flags, args); err != nil {
		return err
	}
	root := filepath.Dir(options.lockPath)
	workingDirectory, err := os.Getwd()
	if err != nil {
		return err
	}
	if filepath.Clean(workingDirectory) != root {
		return fmt.Errorf("release checkout SDK lock must belong to the current checkout")
	}
	repositoryCommit, err := cirelease.VerifySourceCheckout(ctx, root)
	if err != nil {
		return err
	}
	trust, err := cirelease.LoadSignerTrust(options.trustPath, options.isolatedSigner)
	if err != nil {
		return err
	}
	signer, err := cirelease.LoadProvider(options.signerSpec, trust)
	if err != nil {
		return err
	}
	lock, plugins, err := buildAllForRelease(ctx, []string{"--sdk-lock", options.lockPath}, sdklock.Verify, trust)
	if err != nil {
		return err
	}
	output := filepath.Join(root, filepath.FromSlash(releaseCandidatePath))
	staging, err := makeReleaseStaging(output)
	if err != nil {
		return err
	}
	defer os.RemoveAll(staging)
	packages := make([]cirelease.Package, 0, len(plugins))
	for _, plugin := range plugins {
		packageDirectory := filepath.Join(staging, plugin.id, plugin.version)
		result, err := buildkit.BuildPackage(ctx, buildkit.PackageRequest{
			ManifestPath: plugin.manifest, ArtifactPath: plugin.artifact, ArtifactDestination: plugin.entry,
			ArtifactMode: plugin.artifactMode, ExtraFiles: plugin.extraFiles,
			NoticePaths: []string{filepath.Join(root, "NOTICE"), filepath.Join(root, "THIRD_PARTY_LICENSES.json")},
			OutputDir:   packageDirectory, Signer: signer, Validator: strictPackageValidator{trust: trust},
		})
		if err != nil {
			return fmt.Errorf("package %s: %w", plugin.id, err)
		}
		packages = append(packages, cirelease.Package{
			ID: plugin.id, Version: plugin.version, Runtime: plugin.runtime, ABI: plugin.abi,
			Directory: packageDirectory, PackageSHA256: result.PackageDigest, SignerIdentity: result.SignerIdentity,
		})
	}
	provenanceSigner := signer
	provenanceSigner.Purpose = pluginsdk.OfficialSignaturePurposeProvenance
	_, err = cirelease.AssembleContext(ctx, cirelease.Input{
		OutputDir: output, RepositoryCommit: repositoryCommit,
		SDKRepositoryCommit: lock.Repository.Commit, SDKDescriptorSHA256: lock.Artifacts.DescriptorSetSHA256,
		SDKABIs: []string{pluginsdk.PolicyABIV1, pluginsdk.RPCABIV1}, Signer: provenanceSigner, Trust: trust,
		NoticePath: filepath.Join(root, "NOTICE"), ThirdPartyLicensesPath: filepath.Join(root, "THIRD_PARTY_LICENSES.json"),
		SBOMPath: filepath.Join(root, "SBOM.spdx.json"), GuidePath: filepath.Join(root, "AGENTS.md"), Packages: packages,
	})
	return err
}

func makeReleaseStaging(absoluteOutput string) (string, error) {
	parent := filepath.Dir(absoluteOutput)
	if err := os.MkdirAll(parent, 0o755); err != nil {
		return "", err
	}
	return os.MkdirTemp(parent, ".release-stage-")
}

type strictPackageValidator struct{ trust cirelease.SignerTrust }

func (validator strictPackageValidator) Validate(_ context.Context, packageDir string) error {
	return cirelease.ValidateSignedPackage(packageDir, validator.trust)
}
