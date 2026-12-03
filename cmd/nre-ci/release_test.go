package main

import (
	"context"
	"crypto/mldsa"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	cirelease "github.com/sakullla/sakullla-plugins/internal/ci/release"
)

func TestReleaseSelectsOneComparedCandidateFromTheCommittedSource(t *testing.T) {
	root := t.TempDir()
	runGit := func(args ...string) {
		t.Helper()
		command := exec.Command("git", append([]string{"-C", root}, args...)...)
		if output, err := command.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v: %s", args, err, output)
		}
	}
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is unavailable")
	}
	runGit("init", "--quiet")
	runGit("config", "core.autocrlf", "false")
	runGit("config", "user.name", "release test")
	runGit("config", "user.email", "release-test@example.invalid")
	writeReleaseTestFile(t, filepath.Join(root, ".gitignore"), "target/\n")
	writeReleaseTestFile(t, filepath.Join(root, "plugin.yaml"), "committed source\n")
	runGit("add", ".")
	runGit("commit", "--quiet", "-m", "fixed source")
	commit, err := cirelease.SourceCommit(t.Context(), root)
	if err != nil {
		t.Fatal(err)
	}
	writeReleaseTestFile(t, filepath.Join(root, "plugin.yaml"), "dirty development source\n")
	writeReleaseTestFile(t, filepath.Join(root, "untracked.go"), "untracked development source\n")
	writeReleaseTestFile(t, filepath.Join(root, "target", "ignored.go"), "ignored development source\n")

	staging := t.TempDir()
	var checkouts, caches []string
	builder := func(ctx context.Context, checkout, cacheRoot string) error {
		checkouts = append(checkouts, checkout)
		caches = append(caches, cacheRoot)
		got, err := cirelease.VerifySourceCheckout(ctx, checkout)
		if err != nil || got != commit {
			return fmt.Errorf("checkout = %q, want %q: %w", got, commit, err)
		}
		source, err := os.ReadFile(filepath.Join(checkout, "plugin.yaml"))
		if err != nil {
			return err
		}
		if string(source) != "committed source\n" {
			return fmt.Errorf("wrong source input: %q", source)
		}
		for _, path := range []string{"untracked.go", filepath.Join("target", "ignored.go")} {
			if _, err := os.Lstat(filepath.Join(checkout, path)); !os.IsNotExist(err) {
				return fmt.Errorf("unexpected development file %s", path)
			}
		}
		writeReleaseTestFile(t, filepath.Join(checkout, releaseCandidatePath, "candidate.json"), got+"\n"+string(source))
		return nil
	}
	selected, err := buildReleaseCandidates(t.Context(), root, commit, staging, 2, builder)
	if err != nil {
		t.Fatal(err)
	}
	if len(checkouts) != 2 || checkouts[0] == checkouts[1] || caches[0] == caches[1] ||
		selected != filepath.Join(checkouts[0], releaseCandidatePath) {
		t.Fatalf("selected %s after checkouts %v and caches %v", selected, checkouts, caches)
	}
	encoded, err := os.ReadFile(filepath.Join(selected, "candidate.json"))
	if err != nil || string(encoded) != commit+"\ncommitted source\n" {
		t.Fatalf("candidate contents = %q: %v", encoded, err)
	}
	caller, err := os.ReadFile(filepath.Join(root, "plugin.yaml"))
	if err != nil || string(caller) != "dirty development source\n" {
		t.Fatalf("caller worktree changed: %q: %v", caller, err)
	}

	build := 0
	_, err = buildReleaseCandidates(t.Context(), root, commit, t.TempDir(), 2, func(_ context.Context, checkout, _ string) error {
		build++
		writeReleaseTestFile(t, filepath.Join(checkout, releaseCandidatePath, "candidate.json"), fmt.Sprint(build))
		return nil
	})
	if err == nil || !strings.Contains(err.Error(), "not reproducible") || build != 2 {
		t.Fatalf("different candidate trees were accepted: %v, builds=%d", err, build)
	}
}

func TestReleaseRejectsRepositoryCommitOverride(t *testing.T) {
	for _, entry := range []string{"release", releaseCheckoutCommand} {
		err := run(t.Context(), []string{entry, "--commit", strings.Repeat("1", 40)})
		if err == nil || !strings.Contains(err.Error(), "flag provided but not defined: -commit") {
			t.Fatalf("%s accepted a caller-specified source commit: %v", entry, err)
		}
	}
}

func writeReleaseTestFile(t *testing.T, path, value string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(value), 0o644); err != nil {
		t.Fatal(err)
	}
}

func testReleaseTrust(t *testing.T) cirelease.SignerTrust {
	t.Helper()
	key, err := mldsa.GenerateKey(mldsa.MLDSA65())
	if err != nil {
		t.Fatal(err)
	}
	return cirelease.SignerTrust{Identity: "test-release-key", PublicKey: key.PublicKey()}
}
