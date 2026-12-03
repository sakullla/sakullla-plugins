package release

import (
	"fmt"
	"path/filepath"

	"github.com/sakullla/sakullla-plugins/internal/buildkit"
	"github.com/sakullla/sakullla-plugins/internal/pluginmanifest"
)

// RenderPackageManifest binds a source template to its built artifacts and the
// signer from the host-compatible trust lock.
func RenderPackageManifest(manifest pluginmanifest.Manifest, sourceRoot, expectedID, artifactPath string, additionalArtifacts map[string]string, trust SignerTrust) (pluginmanifest.Manifest, []byte, error) {
	if err := trust.validate(); err != nil {
		return pluginmanifest.Manifest{}, nil, err
	}
	if err := pluginmanifest.ValidateSourceContract(manifest, sourceRoot, expectedID); err != nil {
		return pluginmanifest.Manifest{}, nil, fmt.Errorf("validate source manifest: %w", err)
	}
	manifest.Signature = trust.ManifestSignature()
	return pluginmanifest.RenderBuiltArtifactManifest(manifest, sourceRoot, expectedID, artifactPath, additionalArtifacts)
}

// ValidateSignedPackage checks the canonical package layout and verifies its
// detached ML-DSA-65 package signature against the same trust lock.
func ValidateSignedPackage(packageDir string, trust SignerTrust) error {
	if err := trust.validate(); err != nil {
		return err
	}
	manifest, err := pluginmanifest.Load(filepath.Join(packageDir, "plugin.yaml"))
	if err != nil {
		return err
	}
	if err := pluginmanifest.ValidatePackageTree(packageDir, manifest); err != nil {
		return err
	}
	if manifest.Signature != trust.ManifestSignature() {
		return fmt.Errorf("package manifest signer differs from the official trust lock")
	}
	return buildkit.VerifyPackageEnvelopeV2(packageDir, trust.Identity, trust.PublicKey)
}
