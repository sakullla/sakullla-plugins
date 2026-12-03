package release

import (
	"bytes"
	"context"
	"crypto/sha1"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

// SourceCommit resolves the repository root's HEAD to a fixed commit.
func SourceCommit(ctx context.Context, root string) (string, error) {
	prefix, err := runSourceGit(ctx, root, "rev-parse", "--show-prefix")
	if err != nil {
		return "", err
	}
	if len(bytes.TrimSpace(prefix)) != 0 {
		return "", fmt.Errorf("release SDK lock must be at the Git repository root")
	}
	output, err := runSourceGit(ctx, root, "rev-parse", "--verify", "HEAD^{commit}")
	if err != nil {
		return "", err
	}
	commit := strings.TrimSpace(string(output))
	if !fullOID.MatchString(commit) {
		return "", fmt.Errorf("release requires a full Git source commit")
	}
	return commit, nil
}

// CheckoutSource materializes the selected Git commit in a fresh repository.
// Cloning copies Git objects without using the source repository's worktree.
func CheckoutSource(ctx context.Context, root, checkout, commit string) error {
	if !fullOID.MatchString(commit) {
		return fmt.Errorf("release requires a full Git source commit")
	}
	if _, err := runSourceGit(ctx, root, "clone", "--quiet", "--local", "--no-hardlinks", "--no-checkout", "--", root, checkout); err != nil {
		return err
	}
	_, err := runSourceGit(ctx, checkout,
		"-c", "core.autocrlf=false",
		"-c", "core.hooksPath="+filepath.Join(checkout, ".git", "empty-hooks"),
		"checkout", "--quiet", "--detach", commit)
	return err
}

// VerifySourceCheckout rejects extra files, index differences and any tracked
// file whose on-disk bytes or executable mode differ from its Git object.
func VerifySourceCheckout(ctx context.Context, root string) (string, error) {
	commit, err := SourceCommit(ctx, root)
	if err != nil {
		return "", err
	}
	status, err := runSourceGit(ctx, root, "status", "--porcelain=v1", "-z", "--untracked-files=all", "--ignored=matching")
	if err != nil {
		return "", err
	}
	if len(status) != 0 {
		return "", fmt.Errorf("release build requires a checkout containing only the committed source")
	}
	tree, err := runSourceGit(ctx, root, "ls-tree", "-rz", "--full-tree", commit)
	if err != nil {
		return "", err
	}
	for _, entry := range bytes.Split(bytes.TrimSuffix(tree, []byte{0}), []byte{0}) {
		metadata, name, ok := strings.Cut(string(entry), "\t")
		fields := strings.Fields(metadata)
		if !ok || len(fields) != 3 || fields[1] != "blob" ||
			(fields[0] != "100644" && fields[0] != "100755") || !fullOID.MatchString(fields[2]) {
			return "", fmt.Errorf("release source contains an unsupported Git tree entry %q", name)
		}
		path := filepath.FromSlash(name)
		if !filepath.IsLocal(path) || filepath.ToSlash(filepath.Clean(path)) != name {
			return "", fmt.Errorf("release source contains an invalid Git tree path %q", name)
		}
		if err := verifySourceBlob(filepath.Join(root, path), fields[0], fields[2]); err != nil {
			return "", fmt.Errorf("verify release source %q: %w", name, err)
		}
	}
	return commit, nil
}

func verifySourceBlob(path, mode, objectID string) error {
	info, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() || (runtime.GOOS != "windows" && (mode == "100755") != (info.Mode()&0o111 != 0)) {
		return fmt.Errorf("file mode differs from Git")
	}
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	hash := sha1.New()
	fmt.Fprintf(hash, "blob %d\x00", info.Size())
	size, readErr := io.Copy(hash, file)
	if err := errors.Join(readErr, file.Close()); err != nil {
		return err
	}
	if size != info.Size() || hex.EncodeToString(hash.Sum(nil)) != objectID {
		return fmt.Errorf("file bytes differ from Git")
	}
	return nil
}

func runSourceGit(ctx context.Context, root string, args ...string) ([]byte, error) {
	command := exec.CommandContext(ctx, "git", args...)
	command.Dir = root
	for _, value := range os.Environ() {
		key, _, _ := strings.Cut(value, "=")
		switch strings.ToUpper(key) {
		case "GIT_DIR", "GIT_WORK_TREE", "GIT_COMMON_DIR", "GIT_INDEX_FILE", "GIT_OBJECT_DIRECTORY",
			"GIT_ALTERNATE_OBJECT_DIRECTORIES", "GIT_NAMESPACE", "GIT_NO_REPLACE_OBJECTS":
			continue
		}
		command.Env = append(command.Env, value)
	}
	command.Env = append(command.Env, "GIT_NO_REPLACE_OBJECTS=1")
	output, err := command.Output()
	if err != nil {
		var exit *exec.ExitError
		if errors.As(err, &exit) {
			return nil, fmt.Errorf("git %s: %w: %s", args[0], err, strings.TrimSpace(string(exit.Stderr)))
		}
		return nil, fmt.Errorf("git %s: %w", args[0], err)
	}
	return output, nil
}
