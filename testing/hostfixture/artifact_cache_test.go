package hostfixture

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	ciwasm "github.com/sakullla/sakullla-plugins/internal/ci/wasm"
)

type policyArtifactSpec struct {
	packageName string
	target      string
	fileName    string
}

type policyArtifactCache struct {
	once     sync.Once
	artifact []byte
	err      error
}

var (
	wafArtifactCache       policyArtifactCache
	ipPolicyArtifactCache  policyArtifactCache
	rateLimitArtifactCache policyArtifactCache
)

func buildWAFArtifact(t *testing.T) []byte {
	t.Helper()
	return cachedPolicyArtifact(t, &wafArtifactCache, policyArtifactSpec{
		packageName: "sakullla-waf",
		target:      "wasm32-unknown-unknown",
		fileName:    "sakullla_waf.wasm",
	})
}

func buildIPPolicyArtifact(t *testing.T) []byte {
	t.Helper()
	return cachedPolicyArtifact(t, &ipPolicyArtifactCache, policyArtifactSpec{
		packageName: "sakullla-ip-policy",
		target:      "wasm32-unknown-unknown",
		fileName:    "sakullla_ip_policy.wasm",
	})
}

func buildRateLimitArtifact(t *testing.T) []byte {
	t.Helper()
	return cachedPolicyArtifact(t, &rateLimitArtifactCache, policyArtifactSpec{
		packageName: "sakullla-rate-limit",
		target:      "wasm32-unknown-unknown",
		fileName:    "sakullla_rate_limit.wasm",
	})
}

func cachedPolicyArtifact(t *testing.T, cache *policyArtifactCache, spec policyArtifactSpec) []byte {
	t.Helper()
	cache.once.Do(func() {
		cache.artifact, cache.err = buildPolicyArtifact(spec)
	})
	if cache.err != nil {
		t.Fatalf("build %s policy artifact: %v", spec.packageName, cache.err)
	}
	return bytes.Clone(cache.artifact)
}

func resolveCargoTargetDir(repositoryRoot string) string {
	if configured := strings.TrimSpace(os.Getenv("CARGO_TARGET_DIR")); configured != "" {
		if filepath.IsAbs(configured) {
			return filepath.Clean(configured)
		}
		return filepath.Clean(filepath.Join(repositoryRoot, configured))
	}
	return filepath.Join(repositoryRoot, "target")
}

func withCargoTargetEnv(env []string, targetDir string) []string {
	out := make([]string, 0, len(env)+1)
	for _, entry := range env {
		if strings.HasPrefix(entry, "CARGO_TARGET_DIR=") {
			continue
		}
		out = append(out, entry)
	}
	return append(out, "CARGO_TARGET_DIR="+targetDir)
}

func buildPolicyArtifact(spec policyArtifactSpec) ([]byte, error) {
	repositoryRoot, err := hostfixtureRepositoryRoot()
	if err != nil {
		return nil, err
	}
	cargo, err := findTestCargo()
	if err != nil {
		return nil, err
	}
	targetDir := resolveCargoTargetDir(repositoryRoot)
	if err := os.MkdirAll(targetDir, 0o755); err != nil {
		return nil, fmt.Errorf("create cargo target dir: %w", err)
	}
	lockFile, err := os.OpenFile(filepath.Join(targetDir, ".nre-wasm-build.lock"), os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, fmt.Errorf("open cargo build lock: %w", err)
	}
	defer lockFile.Close()
	if err := syscall.Flock(int(lockFile.Fd()), syscall.LOCK_EX); err != nil {
		return nil, fmt.Errorf("acquire cargo build lock: %w", err)
	}
	defer syscall.Flock(int(lockFile.Fd()), syscall.LOCK_UN)

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	command := exec.CommandContext(ctx, cargo, "build", "-p", spec.packageName, "--target", spec.target, "--release", "--locked")
	command.Dir = repositoryRoot
	command.Env = withCargoTargetEnv(os.Environ(), targetDir)
	if output, err := command.CombinedOutput(); err != nil {
		return nil, fmt.Errorf("cargo build: %w\n%s", err, output)
	}
	artifactPath := filepath.Join(targetDir, spec.target, "release", spec.fileName)
	artifact, err := os.ReadFile(artifactPath)
	if err != nil {
		return nil, err
	}
	artifact, err = ciwasm.NormalizeEmptyFunctionTable(artifact)
	if err != nil {
		return nil, fmt.Errorf("normalize empty rust-lld function table: %w", err)
	}
	return artifact, nil
}

func hostfixtureRepositoryRoot() (string, error) {
	_, source, _, ok := runtime.Caller(0)
	if !ok {
		return "", fmt.Errorf("cannot locate hostfixture source")
	}
	return filepath.Clean(filepath.Join(filepath.Dir(source), "..", "..")), nil
}

func findTestCargo() (string, error) {
	if cargo, err := exec.LookPath("cargo"); err == nil {
		return cargo, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("locate cargo: %w", err)
	}
	cargo := filepath.Join(home, ".cargo", "bin", "cargo")
	if runtime.GOOS == "windows" {
		cargo += ".exe"
	}
	if _, err := os.Stat(cargo); err != nil {
		return "", fmt.Errorf("cargo is required for policy artifact tests: %w", err)
	}
	return cargo, nil
}
