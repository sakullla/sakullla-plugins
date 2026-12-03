package release

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestVerifySourceCheckoutRejectsChangesAndUncommittedFiles(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is unavailable")
	}
	root := t.TempDir()
	gitOutput(t, root, "init", "--quiet")
	gitOutput(t, root, "config", "core.autocrlf", "false")
	gitOutput(t, root, "config", "user.name", "release test")
	gitOutput(t, root, "config", "user.email", "release-test@example.invalid")
	for name, value := range map[string]string{
		".gitignore":  "ignored.txt\n",
		"tracked.txt": "committed\n",
	} {
		if err := os.WriteFile(filepath.Join(root, name), []byte(value), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	gitOutput(t, root, "add", ".")
	gitOutput(t, root, "commit", "--quiet", "-m", "clean release fixture")
	commit := gitOutput(t, root, "rev-parse", "HEAD")
	for _, test := range []struct {
		name, file, want string
		hidden           bool
	}{
		{name: "clean"},
		{name: "tracked", file: "tracked.txt", want: "only the committed source"},
		{name: "untracked", file: "untracked.txt", want: "only the committed source"},
		{name: "ignored", file: "ignored.txt", want: "only the committed source"},
		{name: "raw bytes with index hint", file: "tracked.txt", hidden: true, want: "file bytes differ from Git"},
	} {
		t.Run(test.name, func(t *testing.T) {
			checkout := filepath.Join(t.TempDir(), "checkout")
			if err := CheckoutSource(t.Context(), root, checkout, commit); err != nil {
				t.Fatal(err)
			}
			if test.hidden {
				gitOutput(t, checkout, "update-index", "--assume-unchanged", test.file)
			}
			if test.file != "" {
				if err := os.WriteFile(filepath.Join(checkout, test.file), []byte("local change\n"), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			got, err := VerifySourceCheckout(t.Context(), checkout)
			if test.want != "" {
				if err == nil || !strings.Contains(err.Error(), test.want) {
					t.Fatalf("source check = %q, %v, want %q", got, err, test.want)
				}
				return
			}
			if err != nil || got != commit {
				t.Fatalf("source check = %q, %v, want %q", got, err, commit)
			}
		})
	}
}
