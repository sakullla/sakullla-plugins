package dockerapp

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestDefaultExecutionWorkDirRootIsDurableOutsideTempDir(t *testing.T) {
	t.Setenv("NRE_PLUGIN_APP_WORKDIR", "")
	root := defaultExecutionWorkDirRoot()
	if root == "" {
		t.Fatal("durable workdir root is empty")
	}
	temp := filepath.Clean(os.TempDir())
	cleaned := filepath.Clean(root)
	if cleaned == filepath.Join(temp, "nre-docker-app") || strings.HasPrefix(cleaned, temp+string(os.PathSeparator)) {
		t.Fatalf("workdir %q still uses TempDir %q", root, temp)
	}
}

func TestDefaultExecutionWorkDirRootUsesPluginAppWorkdir(t *testing.T) {
	want := filepath.Join(t.TempDir(), "plugin-apps")
	t.Setenv("NRE_PLUGIN_APP_WORKDIR", want)
	got := defaultExecutionWorkDirRoot()
	if got != want {
		t.Fatalf("workdir root = %q want NRE_PLUGIN_APP_WORKDIR %q", got, want)
	}
}

func TestDefaultExecutionWorkDirRootUsesTempForSandboxHome(t *testing.T) {
	temporary := t.TempDir()
	want := filepath.Join(temporary, "nre-docker-app")
	got, ok := sandboxExecutionWorkDirRoot("linux", "/nonexistent", temporary)
	if !ok || got != want {
		t.Fatalf("sandbox workdir root = %q, want writable temp staging root %q", got, want)
	}
	if _, ok := sandboxExecutionWorkDirRoot("windows", "/nonexistent", temporary); ok {
		t.Fatal("Windows unexpectedly treated the Linux sandbox HOME sentinel as active")
	}
}

func TestControllerCallComposeApplySanitizesDockerError(t *testing.T) {
	t.Parallel()
	runner := CommandRunnerFunc(func(context.Context, string, string, ...string) ([]byte, error) {
		return []byte("failed with APP_MODE=production OPAQUE_VALUE=from-dotenv password=fixture-value\nunix:///var/run/docker.sock"), errors.New("compose failed with APP_MODE=production")
	})
	controller := newCallController(t, t.TempDir(), runner, nil)
	compose := "services:\n  web:\n    image: nginx:1.27\n    environment:\n      APP_MODE: production\n"
	payload, err := json.Marshal(map[string]any{
		"action": "apply", "app_id": "media", "compose": compose, "env": "OPAQUE_VALUE=from-dotenv\n",
	})
	if err != nil {
		t.Fatal(err)
	}
	_, err = controller.Call(context.Background(), "generation-1", pluginCallComposeName, payload)
	if err == nil {
		t.Fatal("expected compose apply failure")
	}
	message := err.Error()
	if !strings.Contains(message, "compose apply failed") {
		t.Fatalf("missing compose stage: %q", message)
	}
	for _, value := range []string{"production", "from-dotenv", "fixture-value", "docker.sock"} {
		if strings.Contains(message, value) {
			t.Fatalf("compose failure leaked submitted or local value %q: %q", value, message)
		}
	}
}

func TestControllerCallComposeApplyWritesWorkspace(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	var dirs []string
	var argv [][]string
	runner := CommandRunnerFunc(func(_ context.Context, dir, name string, args ...string) ([]byte, error) {
		dirs = append(dirs, dir)
		argv = append(argv, append([]string{name}, args...))
		return []byte("ok"), nil
	})
	controller := newCallController(t, root, runner, nil)
	compose := "services:\n  web:\n    image: nginx:1.27\n    environment:\n      APP_MODE: production\n    volumes:\n      - ./data:/data\n"
	environment := "DATABASE_PASSWORD=fixture-value\n"
	payload, err := json.Marshal(map[string]any{
		"action": "apply", "app_id": "media", "compose": compose, "env": environment,
	})
	if err != nil {
		t.Fatal(err)
	}
	result, err := controller.Call(context.Background(), "generation-1", pluginCallComposeName, payload)
	if err != nil {
		t.Fatal(err)
	}
	workdir := filepath.Join(root, "media")
	composePath := filepath.Join(workdir, ComposeFileName)
	if value, err := os.ReadFile(composePath); err != nil || string(value) != compose {
		t.Fatalf("compose file=%q err=%v", value, err)
	}
	envPath := filepath.Join(workdir, ".env")
	if value, err := os.ReadFile(envPath); err != nil || string(value) != environment {
		t.Fatalf("compose env=%q err=%v", value, err)
	}
	if info, err := os.Stat(envPath); err != nil || runtime.GOOS != "windows" && info.Mode().Perm() != 0o600 {
		t.Fatalf("compose env mode=%v err=%v", info, err)
	}
	if info, err := os.Stat(filepath.Join(workdir, "data")); err != nil || !info.IsDir() {
		t.Fatalf("relative bind data dir: %#v err=%v", info, err)
	}
	if len(argv) != 1 || argv[0][0] != "docker" || strings.Join(argv[0][1:], " ") != "compose up -d" {
		t.Fatalf("compose argv=%#v", argv)
	}
	if len(dirs) != 1 || dirs[0] != workdir {
		t.Fatalf("compose dir=%#v want %q", dirs, workdir)
	}
	var decoded map[string]any
	if err := json.Unmarshal(result, &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded["accepted"] != true || decoded["workdir"] != workdir {
		t.Fatalf("apply result=%#v", decoded)
	}
	if strings.Contains(string(result), "fixture-value") {
		t.Fatal("compose environment leaked into call response")
	}
}

func TestControllerCallComposeApplyBlankEnvironmentReusesExistingFile(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	workdir := filepath.Join(root, "media")
	if err := os.MkdirAll(workdir, 0o755); err != nil {
		t.Fatal(err)
	}
	environment := "DATABASE_PASSWORD=fixture-existing-value\n"
	if err := writeAppEnvironment(workdir, environment); err != nil {
		t.Fatal(err)
	}
	controller := newCallController(t, root, CommandRunnerFunc(func(_ context.Context, dir, name string, args ...string) ([]byte, error) {
		if dir != workdir || name != "docker" || strings.Join(args, " ") != "compose up -d" {
			t.Fatalf("command dir=%q name=%q args=%q", dir, name, args)
		}
		value, err := os.ReadFile(filepath.Join(dir, ".env"))
		if err != nil || string(value) != environment {
			t.Fatalf("reused env=%q err=%v", value, err)
		}
		return []byte("ok"), nil
	}), nil)
	compose := "services:\n  web:\n    image: nginx:1.28\n"
	payload, err := json.Marshal(map[string]any{"action": "apply", "app_id": "media", "compose": compose, "env": ""})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := controller.Call(context.Background(), "generation-2", pluginCallComposeName, payload); err != nil {
		t.Fatal(err)
	}
	value, err := os.ReadFile(filepath.Join(workdir, ".env"))
	if err != nil || string(value) != environment {
		t.Fatalf("blank update changed env=%q err=%v", value, err)
	}
}

func TestControllerCallComposeActionRehydratesGenerationWorkspace(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	compose := "services:\n  web:\n    image: nginx:1.27\n    volumes:\n      - ./data:/data\n"
	runner := CommandRunnerFunc(func(_ context.Context, dir, name string, args ...string) ([]byte, error) {
		if name != "docker" || strings.Join(args, " ") != "compose up -d" {
			t.Fatalf("command=%s %q", name, args)
		}
		payload, err := os.ReadFile(filepath.Join(dir, ComposeFileName))
		if err != nil {
			t.Fatalf("rehydrated compose err=%v", err)
		}
		if string(payload) != compose {
			t.Fatalf("rehydrated compose rewritten relative ./ binds: %s", payload)
		}
		dataDir := filepath.Join(root, "media", "data")
		if !appliedComposeResolvesBind(t, dir, string(payload), "/data", dataDir) {
			t.Fatalf("rehydrated compose did not resolve ./data to %q: %s", dataDir, payload)
		}
		if _, err := os.Stat(filepath.Join(dir, ".env")); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("blank update must not materialize an environment file: %v", err)
		}
		return []byte("ok"), nil
	})
	controller := newCallController(t, root, runner, nil)
	payload, err := json.Marshal(map[string]any{"action": "apply", "app_id": "media", "compose": compose})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := controller.Call(context.Background(), "generation-2", pluginCallComposeName, payload); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, "media", "data")); err != nil {
		t.Fatalf("relative data directory was not restored: %v", err)
	}
}

func TestControllerCallComposeRestartUsesExistingWorkspace(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	workdir := filepath.Join(root, "media")
	if err := os.MkdirAll(workdir, 0o755); err != nil {
		t.Fatal(err)
	}
	composePath := filepath.Join(workdir, ComposeFileName)
	if err := os.WriteFile(composePath, []byte("services:\n  web:\n    image: nginx:1.27\n"), 0o400); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(composePath, 0o400); err != nil {
		t.Fatal(err)
	}
	runner := CommandRunnerFunc(func(_ context.Context, dir, name string, args ...string) ([]byte, error) {
		if dir != workdir || name != "docker" || strings.Join(args, " ") != "compose restart" {
			t.Fatalf("command dir=%q name=%s %q", dir, name, args)
		}
		return []byte("ok"), nil
	})
	controller := newCallController(t, root, runner, nil)
	payload, err := json.Marshal(map[string]any{
		"action": "restart", "app_id": "media",
		"compose": "services:\n  web:\n    image: nginx:1.27\n    volumes:\n      - ./data:/data\n",
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := controller.Call(context.Background(), "generation-2", pluginCallComposeName, payload); err != nil {
		t.Fatal(err)
	}
}

func TestControllerCallComposeStartReconcilesMissingContainer(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	workdir := filepath.Join(root, "media")
	if err := os.MkdirAll(workdir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(workdir, ComposeFileName), []byte("services:\n  web:\n    image: nginx:1.27\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	runner := CommandRunnerFunc(func(_ context.Context, dir, name string, args ...string) ([]byte, error) {
		if dir != workdir || name != "docker" || strings.Join(args, " ") != "compose up -d" {
			t.Fatalf("command dir=%q name=%s %q", dir, name, args)
		}
		return []byte("ok"), nil
	})
	controller := newCallController(t, root, runner, nil)
	payload, err := json.Marshal(map[string]any{"action": "start", "app_id": "media"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := controller.Call(context.Background(), "generation-2", pluginCallComposeName, payload); err != nil {
		t.Fatal(err)
	}
}

func TestControllerCallComposeRemoveCleansWorkspaceAfterDown(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	compose := "services:\n  web:\n    image: nginx:1.27\n"
	var commands []string
	runner := CommandRunnerFunc(func(_ context.Context, dir, name string, args ...string) ([]byte, error) {
		if name != "docker" {
			t.Fatalf("command name=%q", name)
		}
		command := strings.Join(args, " ")
		if command == "compose down" && dir != filepath.Join(root, "media") {
			t.Fatalf("compose down dir=%q", dir)
		}
		commands = append(commands, command)
		return []byte("ok"), nil
	})
	controller := newCallController(t, root, runner, nil)
	payload, err := json.Marshal(map[string]any{"action": "remove", "app_id": "media", "compose": compose})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := controller.Call(context.Background(), "generation-1", pluginCallComposeName, payload); err != nil {
		t.Fatal(err)
	}
	assertComposeDownWithoutVolumes(t, commands)
	if !containsCommand(commands, "image rm nginx:1.27") {
		t.Fatalf("exclusive image was not reclaimed: %q", commands)
	}
	if _, err := os.Stat(filepath.Join(root, "media")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("remove left workspace: %v", err)
	}
}

func TestControllerCallComposeRemoveDoesNotCleanWorkspaceAfterDownFailure(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	var commands []string
	runner := CommandRunnerFunc(func(_ context.Context, _ string, _ string, args ...string) ([]byte, error) {
		command := strings.Join(args, " ")
		commands = append(commands, command)
		if command == "compose down" {
			return nil, errors.New("down failed")
		}
		return nil, nil
	})
	controller := newCallController(t, root, runner, nil)
	payload, err := json.Marshal(map[string]any{
		"action": "remove", "app_id": "media", "compose": "services:\n  web:\n    image: nginx:1.27\n",
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := controller.Call(context.Background(), "generation-1", pluginCallComposeName, payload); err == nil {
		t.Fatal("remove succeeded after compose down failure")
	}
	if len(commands) != 1 || commands[0] != "compose down" {
		t.Fatalf("commands after down failure=%q", commands)
	}
}

func TestControllerCallComposeRemoveSucceedsWhenWorkspaceCleanupFails(t *testing.T) {
	original := removeAppWorkspace
	removeAppWorkspace = func(string) error {
		return errors.New("cleanup password=fixture-value")
	}
	t.Cleanup(func() { removeAppWorkspace = original })

	root := t.TempDir()
	var commands []string
	runner := CommandRunnerFunc(func(_ context.Context, _ string, _ string, args ...string) ([]byte, error) {
		commands = append(commands, strings.Join(args, " "))
		return []byte("ok"), nil
	})
	controller := newCallController(t, root, runner, nil)
	payload, err := json.Marshal(map[string]any{
		"action": "remove", "app_id": "media", "compose": "services:\n  web:\n    image: nginx:1.27\n",
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := controller.Call(context.Background(), "generation-1", pluginCallComposeName, payload); err != nil {
		t.Fatalf("remove failed after workspace cleanup error: %v", err)
	}
	assertComposeDownWithoutVolumes(t, commands)
}

func TestControllerCallComposeRemoveUsesExistingWorkDirWhenRestageFails(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	workdir := filepath.Join(root, "media")
	if err := os.MkdirAll(workdir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(workdir, ComposeFileName), []byte("services:\n  web:\n    image: nginx:1.27\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	var dirs []string
	runner := CommandRunnerFunc(func(_ context.Context, dir, name string, args ...string) ([]byte, error) {
		command := strings.Join(args, " ")
		if name != "docker" {
			t.Fatalf("command name=%s %q", name, args)
		}
		if commandHasVolumeDeletion(command) {
			t.Fatalf("volume deletion command %s %q", name, args)
		}
		if command == "compose down" {
			dirs = append(dirs, dir)
		}
		return []byte("ok"), nil
	})
	controller := newCallController(t, root, runner, nil)
	payload, err := json.Marshal(map[string]any{
		"action": "remove", "app_id": "media", "compose": "services: [",
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := controller.Call(context.Background(), "generation-1", pluginCallComposeName, payload); err != nil {
		t.Fatalf("remove after restage failure: %v", err)
	}
	if len(dirs) != 1 || filepath.Clean(dirs[0]) != filepath.Clean(workdir) {
		t.Fatalf("compose down dir=%q want %q", dirs, workdir)
	}
}

func TestControllerCallComposeRemoveReclaimsExclusiveImage(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	var commands []string
	removed := map[string]bool{}
	runner := CommandRunnerFunc(func(_ context.Context, _ string, name string, args ...string) ([]byte, error) {
		if name != "docker" {
			t.Fatalf("command name=%s %q", name, args)
		}
		command := strings.Join(args, " ")
		commands = append(commands, command)
		if commandHasVolumeDeletion(command) {
			t.Fatalf("volume deletion command %q", command)
		}
		if len(args) >= 3 && args[0] == "image" && args[1] == "rm" {
			removed[args[2]] = true
		}
		return []byte("ok"), nil
	})
	controller := newCallController(t, root, runner, nil)
	payload, err := json.Marshal(map[string]any{
		"action": "remove", "app_id": "media",
		"compose": "services:\n  web:\n    image: nginx:1.27\n    volumes:\n      - media-data:/data\n",
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := controller.Call(context.Background(), "generation-1", pluginCallComposeName, payload); err != nil {
		t.Fatal(err)
	}
	assertComposeDownWithoutVolumes(t, commands)
	if !removed["nginx:1.27"] {
		t.Fatalf("exclusive image not removed: commands=%q", commands)
	}
	if _, err := os.Stat(filepath.Join(root, "media")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("remove left workspace: %v", err)
	}
}

func TestControllerCallComposeRemoveKeepsSharedImage(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	other, err := AppWorkDir(root, "other")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(other, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(other, ComposeFileName), []byte("services:\n  web:\n    image: nginx:1.27\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	var commands []string
	runner := CommandRunnerFunc(func(_ context.Context, _ string, name string, args ...string) ([]byte, error) {
		command := strings.Join(args, " ")
		commands = append(commands, command)
		if commandHasVolumeDeletion(command) {
			t.Fatalf("volume deletion command %q", command)
		}
		if name == "docker" && len(args) >= 3 && args[0] == "image" && args[1] == "rm" && args[2] == "nginx:1.27" {
			t.Fatalf("shared image was deleted: %q", command)
		}
		return []byte("ok"), nil
	})
	controller := newCallController(t, root, runner, nil)
	payload, err := json.Marshal(map[string]any{
		"action": "remove", "app_id": "media", "compose": "services:\n  web:\n    image: nginx:1.27\n",
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := controller.Call(context.Background(), "generation-1", pluginCallComposeName, payload); err != nil {
		t.Fatal(err)
	}
	assertComposeDownWithoutVolumes(t, commands)
	if containsCommand(commands, "image rm nginx:1.27") {
		t.Fatalf("shared image rm issued: %q", commands)
	}
	if _, err := os.Stat(filepath.Join(other, ComposeFileName)); err != nil {
		t.Fatalf("shared app workspace changed: %v", err)
	}
}

func TestControllerCallComposeRemoveKeepsContainerReferencedImage(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	var commands []string
	runner := CommandRunnerFunc(func(_ context.Context, _ string, _ string, args ...string) ([]byte, error) {
		command := strings.Join(args, " ")
		commands = append(commands, command)
		if commandHasVolumeDeletion(command) {
			t.Fatalf("volume deletion command %q", command)
		}
		if len(args) >= 2 && args[0] == "ps" {
			return []byte("a1b2c3d4e5f6\n"), nil
		}
		if len(args) >= 3 && args[0] == "image" && args[1] == "rm" {
			t.Fatalf("referenced image was deleted: %q", command)
		}
		return []byte("ok"), nil
	})
	controller := newCallController(t, root, runner, nil)
	payload, err := json.Marshal(map[string]any{
		"action": "remove", "app_id": "media", "compose": "services:\n  web:\n    image: nginx:1.27\n",
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := controller.Call(context.Background(), "generation-1", pluginCallComposeName, payload); err != nil {
		t.Fatal(err)
	}
	assertComposeDownWithoutVolumes(t, commands)
	if containsCommand(commands, "image rm nginx:1.27") {
		t.Fatalf("container-referenced image rm issued: %q", commands)
	}
}

func TestControllerCallComposeStartInstancePinsDigestBeforeUp(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	var commands []string
	controller := newCallController(t, root, CommandRunnerFunc(func(_ context.Context, _ string, _ string, args ...string) ([]byte, error) {
		commands = append(commands, strings.Join(args, " "))
		return []byte("ok"), nil
	}), nil)
	applyPayload, err := json.Marshal(map[string]any{
		"action": "apply", "app_id": "media", "compose": "services:\n  web:\n    image: nginx:latest\n",
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := controller.Call(context.Background(), "generation-1", pluginCallComposeName, applyPayload); err != nil {
		t.Fatal(err)
	}
	digest := "sha256:0123456789abcdef0123456789abcdef"
	startPayload, err := json.Marshal(map[string]any{
		"action": "start-instance", "app_id": "media", "instance_id": "new",
		"image": "nginx:latest@" + digest,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := controller.Call(context.Background(), "generation-2", pluginCallComposeName, startPayload); err != nil {
		t.Fatal(err)
	}
	if !containsCommand(commands, "compose up -d") {
		t.Fatalf("start-instance commands=%q", commands)
	}
	payload, err := os.ReadFile(filepath.Join(root, "media", ComposeFileName))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(payload), digest) {
		t.Fatalf("workdir compose was not pinned before up: %s", payload)
	}
}

func TestControllerCallComposeDrainReclaimsOldImageAfterCommit(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	controller := newCallController(t, root, CommandRunnerFunc(func(context.Context, string, string, ...string) ([]byte, error) {
		return []byte("ok"), nil
	}), nil)
	applyPayload, err := json.Marshal(map[string]any{
		"action": "apply", "app_id": "media", "compose": "services:\n  web:\n    image: nginx:1.27\n",
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := controller.Call(context.Background(), "generation-1", pluginCallComposeName, applyPayload); err != nil {
		t.Fatal(err)
	}

	var commands []string
	removed := map[string]bool{}
	controller.commandRunner = CommandRunnerFunc(func(_ context.Context, _ string, _ string, args ...string) ([]byte, error) {
		command := strings.Join(args, " ")
		commands = append(commands, command)
		if commandHasVolumeDeletion(command) {
			t.Fatalf("volume deletion command %q", command)
		}
		if len(args) >= 3 && args[0] == "image" && args[1] == "rm" {
			removed[args[2]] = true
		}
		return []byte("ok"), nil
	})
	startPayload, err := json.Marshal(map[string]any{
		"action": "start-instance", "app_id": "media", "compose": "services:\n  web:\n    image: nginx:1.28\n",
		"instance_id": "new",
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := controller.Call(context.Background(), "generation-2", pluginCallComposeName, startPayload); err != nil {
		t.Fatal(err)
	}
	if removed["nginx:1.27"] {
		t.Fatalf("old image reclaimed before update finished: %q", commands)
	}

	commands = nil
	removed = map[string]bool{}
	drainPayload, err := json.Marshal(map[string]any{
		"action": "drain", "app_id": "media", "instance_id": "old",
		"keep_images": []string{"nginx:1.28"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := controller.Call(context.Background(), "generation-2", pluginCallComposeName, drainPayload); err != nil {
		t.Fatal(err)
	}
	if containsCommand(commands, "compose stop") {
		t.Fatalf("drain stopped the current project: %q", commands)
	}
	if !removed["nginx:1.27"] {
		t.Fatalf("old image was not reclaimed after commit: %q", commands)
	}
	if removed["nginx:1.28"] {
		t.Fatalf("current image was reclaimed: %q", commands)
	}
	if _, err := os.Stat(filepath.Join(root, "media", ComposeFileName)); err != nil {
		t.Fatalf("update removed workdir: %v", err)
	}
}

func TestControllerCallComposeRemoveInstanceKeepsPriorImage(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	controller := newCallController(t, root, CommandRunnerFunc(func(context.Context, string, string, ...string) ([]byte, error) {
		return []byte("ok"), nil
	}), nil)
	applyPayload, err := json.Marshal(map[string]any{
		"action": "apply", "app_id": "media", "compose": "services:\n  web:\n    image: nginx:1.27\n",
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := controller.Call(context.Background(), "generation-1", pluginCallComposeName, applyPayload); err != nil {
		t.Fatal(err)
	}
	startPayload, err := json.Marshal(map[string]any{
		"action": "start-instance", "app_id": "media", "compose": "services:\n  web:\n    image: nginx:1.28\n",
		"instance_id": "new",
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := controller.Call(context.Background(), "generation-2", pluginCallComposeName, startPayload); err != nil {
		t.Fatal(err)
	}

	var commands []string
	controller.commandRunner = CommandRunnerFunc(func(_ context.Context, _ string, _ string, args ...string) ([]byte, error) {
		command := strings.Join(args, " ")
		commands = append(commands, command)
		if commandHasVolumeDeletion(command) {
			t.Fatalf("volume deletion command %q", command)
		}
		if len(args) >= 3 && args[0] == "image" && args[1] == "rm" && args[2] == "nginx:1.27" {
			t.Fatalf("failed pending remove deleted prior image: %q", commands)
		}
		return []byte("ok"), nil
	})
	removePayload, err := json.Marshal(map[string]any{
		"action": "remove-instance", "app_id": "media", "instance_id": "new",
		"keep_images": []string{"nginx:1.28"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := controller.Call(context.Background(), "generation-2", pluginCallComposeName, removePayload); err != nil {
		t.Fatal(err)
	}
	if !containsCommand(commands, "compose rm -f") {
		t.Fatalf("remove-instance commands=%q", commands)
	}
	if containsCommand(commands, "image rm nginx:1.27") {
		t.Fatalf("prior image rm issued while removing pending instance: %q", commands)
	}
}

func TestControllerCallImagePreviewPruneDoesNotMutate(t *testing.T) {
	t.Parallel()
	var commands []string
	runner := CommandRunnerFunc(func(_ context.Context, _ string, name string, args ...string) ([]byte, error) {
		command := strings.Join(append([]string{name}, args...), " ")
		commands = append(commands, command)
		if commandHasVolumeDeletion(command) {
			t.Fatalf("volume deletion command %q", command)
		}
		if strings.Contains(command, "prune") || strings.Contains(command, "--dry-run") {
			t.Fatalf("preview prune mutated: %q", command)
		}
		if strings.Join(args, " ") != "system df" {
			t.Fatalf("preview command %q", command)
		}
		return []byte("TYPE            TOTAL     ACTIVE    SIZE      RECLAIMABLE\nImages          2         2         1.2GB     0B (0%)\nContainers      1         1         12B       0B (0%)\nLocal Volumes   1         1         500MB     0B (0%)\nBuild Cache     4         0         2.1GB     0B\n"), nil
	})
	controller := newCallController(t, t.TempDir(), runner, nil)
	payload, err := json.Marshal(map[string]any{"action": "preview", "agent_id": "agent-1"})
	if err != nil {
		t.Fatal(err)
	}
	raw, err := controller.Call(context.Background(), "generation-1", pluginCallImageName, payload)
	if err != nil {
		t.Fatal(err)
	}
	var decoded map[string]any
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded["preview"] != true || decoded["empty"] != true {
		t.Fatalf("preview result=%#v", decoded)
	}
	images, _ := decoded["images"].(string)
	builder, _ := decoded["builder_cache"].(string)
	if !strings.Contains(images, "占用 1.2GB") || !strings.Contains(images, "没有可回收空间") {
		t.Fatalf("preview missing image estimates: %#v", decoded)
	}
	if !strings.Contains(builder, "占用 2.1GB") || !strings.Contains(builder, "没有可回收空间") {
		t.Fatalf("preview missing builder estimates: %#v", decoded)
	}
	if !containsCommand(commands, "system df") {
		t.Fatalf("preview commands=%q", commands)
	}
}

func TestControllerCallImagePreviewPruneKeepsMultilineReport(t *testing.T) {
	t.Parallel()
	runner := CommandRunnerFunc(func(_ context.Context, _ string, _ string, args ...string) ([]byte, error) {
		command := strings.Join(args, " ")
		if commandHasVolumeDeletion(command) {
			t.Fatalf("volume deletion command %q", command)
		}
		if command != "system df" {
			t.Fatalf("preview command %q", command)
		}
		return []byte("TYPE            TOTAL     ACTIVE    SIZE      RECLAIMABLE\nImages          3         1         1.2GB     12MB (1%)\npassword=fixture-value\nunix:///var/run/docker.sock\nBuild Cache     8         0         4MB       4MB\n"), nil
	})
	controller := newCallController(t, t.TempDir(), runner, nil)
	payload, err := json.Marshal(map[string]any{"action": "preview", "agent_id": "agent-1"})
	if err != nil {
		t.Fatal(err)
	}
	raw, err := controller.Call(context.Background(), "generation-1", pluginCallImageName, payload)
	if err != nil {
		t.Fatal(err)
	}
	var decoded map[string]any
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatal(err)
	}
	images, _ := decoded["images"].(string)
	builder, _ := decoded["builder_cache"].(string)
	if decoded["empty"] == true || !strings.Contains(images, "占用 1.2GB") || !strings.Contains(images, "约可回收 12MB (1%)") {
		t.Fatalf("preview dropped reclaimable image estimates: %#v", decoded)
	}
	if !strings.Contains(builder, "占用 4MB") || !strings.Contains(builder, "约可回收 4MB") {
		t.Fatalf("preview dropped builder cache estimates: %#v", decoded)
	}
	if strings.Contains(images, "fixture-value") || strings.Contains(images, "docker.sock") || strings.Contains(builder, "docker.sock") {
		t.Fatalf("preview leaked secret or socket: %#v", decoded)
	}
}

func TestControllerCallImagePreviewPruneMixedZeroImageAndBuilderCacheNotEmpty(t *testing.T) {
	t.Parallel()
	runner := CommandRunnerFunc(func(_ context.Context, _ string, _ string, args ...string) ([]byte, error) {
		command := strings.Join(args, " ")
		if commandHasVolumeDeletion(command) {
			t.Fatalf("volume deletion command %q", command)
		}
		if command != "system df" {
			t.Fatalf("preview command %q", command)
		}
		return []byte("TYPE            TOTAL     ACTIVE    SIZE      RECLAIMABLE\nImages          2         2         1.2GB     0B (0%)\nBuild Cache     8         0         4MB       4MB\n"), nil
	})
	controller := newCallController(t, t.TempDir(), runner, nil)
	payload, err := json.Marshal(map[string]any{"action": "preview", "agent_id": "agent-1"})
	if err != nil {
		t.Fatal(err)
	}
	raw, err := controller.Call(context.Background(), "generation-1", pluginCallImageName, payload)
	if err != nil {
		t.Fatal(err)
	}
	var decoded map[string]any
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatal(err)
	}
	builder, _ := decoded["builder_cache"].(string)
	if decoded["empty"] == true {
		t.Fatalf("0B images plus reclaimable builder cache reported empty: %#v", decoded)
	}
	if !strings.Contains(builder, "约可回收 4MB") {
		t.Fatalf("builder cache report missing: %#v", decoded)
	}
}

func TestSummarizePruneReportHidesRawLayersAndDeprecation(t *testing.T) {
	t.Parallel()
	raw := "Deleted Images:\nuntagged: sha256:573fcdfd9eba68d8bee92ab7a0a53505a3fbee7bd6ff4bf787708dc05cfd1c02\ndeleted: sha256:573fcdfd9eba68d8bee92ab7a0a53505a3fbee7bd6ff4bf787708dc05cfd1c02\nuntagged: sha256:ff7ed47399382c45ecca335c9210e4cf9789fa29c87d4bdda8f7b70cb30992ca\nTotal reclaimed space: 5.787GB\n"
	got := summarizePruneReport(raw)
	if !strings.Contains(got, "已清理 2 个闲置镜像") || !strings.Contains(got, "回收 5.787GB") {
		t.Fatalf("image prune summary=%q", got)
	}
	if strings.Contains(got, "sha256:") || strings.Contains(got, "untagged:") || strings.Contains(got, "deleted:") {
		t.Fatalf("image prune summary leaked layer ids: %q", got)
	}
	builder := sanitizePruneReport("Flag --keep-storage has been deprecated, keep-storage flag has been changed to reserved-space Total: 0B")
	if strings.Contains(builder, "deprecated") || strings.Contains(builder, "keep-storage") {
		t.Fatalf("deprecation survived sanitize: %q", builder)
	}
	if summarizePruneReport(builder) != "没有可回收空间" {
		t.Fatalf("zero builder summary=%q from %q", summarizePruneReport(builder), builder)
	}
	if got := summarizePruneReport("untagged: nginx:old\ndeleted: sha256:abc\nTotal reclaimed space: 12MB\n"); !strings.Contains(got, "已清理 1 个闲置镜像") || !strings.Contains(got, "回收 12MB") {
		t.Fatalf("named image summary=%q", got)
	}
}

func TestPruneOutputEmptyClassifiesEachFullReport(t *testing.T) {
	t.Parallel()
	if !pruneOutputEmpty("Total reclaimed space: 0B") || !pruneOutputEmpty("Total:  0B") {
		t.Fatal("zero image or builder totals should be empty")
	}
	if pruneOutputEmpty("Total:  4MB") || pruneOutputEmpty("untagged: nginx:old\nTotal reclaimed space: 0B") {
		t.Fatal("reclaimable builder cache or untagged images should not be empty")
	}
	if !(pruneOutputEmpty("Total reclaimed space: 0B") && pruneOutputEmpty("Total:  0B")) {
		t.Fatal("both zero reports should AND to empty")
	}
	if pruneOutputEmpty("Total reclaimed space: 0B") && pruneOutputEmpty("Total:  4MB") {
		t.Fatal("zero images AND reclaimable builder cache should not be empty")
	}
}

func TestControllerCallImagePreviewPruneFailsOnCommandError(t *testing.T) {
	t.Parallel()

	t.Run("docker-unavailable", func(t *testing.T) {
		t.Parallel()
		controller := newCallController(t, t.TempDir(), CommandRunnerFunc(func(_ context.Context, _ string, _ string, args ...string) ([]byte, error) {
			if strings.Join(args, " ") == "system df" {
				return []byte("Cannot connect to the Docker daemon at unix:///var/run/docker.sock. Is the docker daemon running?"), errors.New("exit status 1")
			}
			t.Fatalf("preview invoked %q", strings.Join(args, " "))
			return nil, errors.New("unexpected command")
		}), nil)
		decoded := callPreviewDiskCleanup(t, controller)
		if decoded["status"] != diskCleanupStatusFailed || decoded["failure_kind"] != diskCleanupFailureDockerUnavailable {
			t.Fatalf("docker-unavailable preview=%#v", decoded)
		}
		if decoded["images_status"] != diskCleanupStatusFailed || decoded["builder_cache_status"] != diskCleanupStatusFailed {
			t.Fatalf("docker-unavailable step status=%#v", decoded)
		}
		images, _ := decoded["images"].(string)
		if !strings.Contains(images, "Cannot connect to the Docker daemon") {
			t.Fatalf("docker-unavailable dropped public reason: %#v", decoded)
		}
		if strings.Contains(images, "unix://") || strings.Contains(images, "docker.sock") || strings.Contains(images, "npipe:") {
			t.Fatalf("docker-unavailable leaked socket: %#v", decoded)
		}
		assertDiskCleanupPreviewNotTypedHandleLoss(t, decoded)
	})

	t.Run("readonly-stats", func(t *testing.T) {
		t.Parallel()
		controller := newCallController(t, t.TempDir(), CommandRunnerFunc(func(_ context.Context, _ string, _ string, args ...string) ([]byte, error) {
			if strings.Join(args, " ") == "system df" {
				return []byte("permission denied while reading disk usage"), errors.New("exit status 1")
			}
			t.Fatalf("preview invoked %q", strings.Join(args, " "))
			return nil, errors.New("unexpected command")
		}), nil)
		decoded := callPreviewDiskCleanup(t, controller)
		if decoded["status"] != diskCleanupStatusFailed || decoded["failure_kind"] != diskCleanupFailureReadonlyStats {
			t.Fatalf("readonly-stats preview=%#v", decoded)
		}
		images, _ := decoded["images"].(string)
		if !strings.Contains(images, "permission denied") {
			t.Fatalf("readonly-stats dropped public reason: %#v", decoded)
		}
		assertDiskCleanupPreviewNotTypedHandleLoss(t, decoded)
		if decoded["failure_kind"] == diskCleanupFailureDockerUnavailable {
			t.Fatal("readonly-stats reused docker-unavailable")
		}
	})

	t.Run("command-not-allowed", func(t *testing.T) {
		t.Parallel()
		controller := newCallController(t, t.TempDir(), CommandRunnerFunc(func(_ context.Context, _ string, _ string, args ...string) ([]byte, error) {
			if strings.Join(args, " ") == "system df" {
				return []byte("Docker command is not allowed"), errors.New("exit status 1")
			}
			t.Fatalf("preview invoked %q", strings.Join(args, " "))
			return nil, errors.New("unexpected command")
		}), nil)
		decoded := callPreviewDiskCleanup(t, controller)
		if decoded["status"] != diskCleanupStatusFailed || decoded["failure_kind"] != diskCleanupFailureReadonlyStats {
			t.Fatalf("command-not-allowed preview=%#v", decoded)
		}
		images, _ := decoded["images"].(string)
		if !strings.Contains(images, "Docker command is not allowed") {
			t.Fatalf("command-not-allowed dropped public reason: %#v", decoded)
		}
		assertDiskCleanupPreviewNotTypedHandleLoss(t, decoded)
	})

	t.Run("one-line-socket-error-keeps-public-reason", func(t *testing.T) {
		t.Parallel()
		got := sanitizePruneReport("Cannot connect to the Docker daemon at unix:///var/run/docker.sock. Is the docker daemon running?\nnpipe:////./pipe/docker_engine\npassword=fixture-value")
		if !strings.Contains(got, "Cannot connect to the Docker daemon") {
			t.Fatalf("sanitize dropped public docker reason: %q", got)
		}
		if strings.Contains(got, "unix://") || strings.Contains(got, "docker.sock") || strings.Contains(got, "npipe:") || strings.Contains(got, "fixture-value") {
			t.Fatalf("sanitize leaked socket or secret: %q", got)
		}
	})
}

func callPreviewDiskCleanup(t *testing.T, controller *Controller) map[string]any {
	t.Helper()
	payload, err := json.Marshal(map[string]any{"action": "preview", "agent_id": "agent-1"})
	if err != nil {
		t.Fatal(err)
	}
	raw, err := controller.Call(context.Background(), "generation-1", pluginCallImageName, payload)
	if err != nil {
		t.Fatalf("preview df failure returned Go error: %v raw=%s", err, raw)
	}
	var decoded map[string]any
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatal(err)
	}
	return decoded
}

func assertDiskCleanupPreviewNotTypedHandleLoss(t *testing.T, decoded map[string]any) {
	t.Helper()
	kind, _ := decoded["failure_kind"].(string)
	if kind == "" || kind == diskCleanupUnavailableMessage || kind == ErrTypedHandlesUnavailable.Error() {
		t.Fatalf("preview failure_kind collapsed to typed-handle loss: %#v", decoded)
	}
	encoded, err := json.Marshal(decoded)
	if err != nil {
		t.Fatal(err)
	}
	body := string(encoded)
	if strings.Contains(body, diskCleanupUnavailableMessage) || strings.Contains(body, ErrTypedHandlesUnavailable.Error()) {
		t.Fatalf("preview payload reused typed-handle unavailable: %s", body)
	}
}

func TestControllerCallImagePruneUnconfirmedLeavesImagesUnchanged(t *testing.T) {
	t.Parallel()
	var called bool
	controller := newCallController(t, t.TempDir(), CommandRunnerFunc(func(context.Context, string, string, ...string) ([]byte, error) {
		called = true
		t.Fatal("unconfirmed prune invoked docker CLI")
		return nil, nil
	}), nil)
	payload, err := json.Marshal(map[string]any{"action": "prune", "agent_id": "agent-1"})
	if err != nil {
		t.Fatal(err)
	}
	raw, err := controller.Call(context.Background(), "generation-1", pluginCallImageName, payload)
	if err != nil {
		t.Fatal(err)
	}
	if called {
		t.Fatal("unconfirmed prune invoked docker CLI")
	}
	var decoded map[string]any
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded["unchanged"] != true || decoded["accepted"] != true {
		t.Fatalf("unconfirmed prune result=%#v", decoded)
	}
}

func TestControllerCallImagePruneCleansUnusedImagesAndBuilderCache(t *testing.T) {
	t.Parallel()

	t.Run("both-steps-succeed", func(t *testing.T) {
		t.Parallel()
		var commands []string
		dfCalls := 0
		runner := CommandRunnerFunc(func(_ context.Context, _ string, name string, args ...string) ([]byte, error) {
			command := strings.Join(append([]string{name}, args...), " ")
			commands = append(commands, command)
			if commandHasVolumeDeletion(command) {
				t.Fatalf("volume deletion command %q", command)
			}
			if strings.Contains(command, "--dry-run") {
				t.Fatalf("confirmed prune used dry-run: %q", command)
			}
			switch strings.Join(args, " ") {
			case "system df":
				dfCalls++
				if dfCalls == 1 {
					return []byte("TYPE            TOTAL     ACTIVE    SIZE      RECLAIMABLE\nImages          3         1         220MB     12MB (5%)\nContainers      1         1         2MB       0B (0%)\nLocal Volumes   1         1         50MB      0B (0%)\nBuild Cache     4         0         24MB      4MB\n"), nil
				}
				return []byte("TYPE            TOTAL     ACTIVE    SIZE      RECLAIMABLE\nImages          2         1         208MB     0B (0%)\nContainers      1         1         2MB       0B (0%)\nLocal Volumes   1         1         50MB      0B (0%)\nBuild Cache     2         0         20MB      0B\n"), nil
			case "image prune -f":
				return []byte("Deleted Images:\nuntagged: nginx:old\nTotal reclaimed space: 12MB\n"), nil
			case "builder prune -f --keep-storage 2GB":
				return []byte("Total:  4MB\n"), nil
			default:
				t.Fatalf("unexpected prune command %q", command)
				return nil, errors.New("unexpected command")
			}
		})
		controller := newCallController(t, t.TempDir(), runner, nil)
		payload, err := json.Marshal(map[string]any{"action": "prune", "confirm": true, "agent_id": "agent-1"})
		if err != nil {
			t.Fatal(err)
		}
		raw, err := controller.Call(context.Background(), "generation-1", pluginCallImageName, payload)
		if err != nil {
			t.Fatal(err)
		}
		var decoded map[string]any
		if err := json.Unmarshal(raw, &decoded); err != nil {
			t.Fatal(err)
		}
		if decoded["empty"] == true || decoded["preview"] == true || decoded["accepted"] != true {
			t.Fatalf("confirmed prune result=%#v", decoded)
		}
		if decoded["status"] != "success" || decoded["images_status"] != "success" || decoded["builder_cache_status"] != "success" {
			t.Fatalf("confirmed prune status=%#v", decoded)
		}
		images, _ := decoded["images"].(string)
		builder, _ := decoded["builder_cache"].(string)
		if !strings.Contains(images, "已清理 1 个闲置镜像") || !strings.Contains(images, "回收 12MB") {
			t.Fatalf("confirmed prune images=%#v", decoded)
		}
		if !strings.Contains(builder, "回收 4MB") {
			t.Fatalf("confirmed prune builder=%#v", decoded)
		}
		if strings.Contains(images, "untagged:") || strings.Contains(images, "Deleted Images") || strings.Contains(builder, "Total:") {
			t.Fatalf("confirmed prune leaked raw docker output: %#v", decoded)
		}
		if !containsCommand(commands, "image prune -f") || !containsCommand(commands, "builder prune -f --keep-storage 2GB") {
			t.Fatalf("confirmed prune commands=%q", commands)
		}
		assertDiskCleanupArgsSafe(t, commands)
	})

	t.Run("image-step-failure-still-runs-builder", func(t *testing.T) {
		t.Parallel()
		var commands []string
		runner := CommandRunnerFunc(func(_ context.Context, _ string, name string, args ...string) ([]byte, error) {
			command := strings.Join(append([]string{name}, args...), " ")
			commands = append(commands, command)
			if commandHasVolumeDeletion(command) {
				t.Fatalf("volume deletion command %q", command)
			}
			switch strings.Join(args, " ") {
			case "system df":
				return nil, errors.New("exit status 1")
			case "image prune -f":
				return []byte("Cannot connect to the Docker daemon at unix:///var/run/docker.sock. Is the docker daemon running?\npassword=fixture-value\n"), errors.New("exit status 1")
			case "builder prune -f --keep-storage 2GB":
				return []byte("Total:  4MB\n"), nil
			default:
				t.Fatalf("unexpected prune command %q", command)
				return nil, errors.New("unexpected command")
			}
		})
		controller := newCallController(t, t.TempDir(), runner, nil)
		payload, err := json.Marshal(map[string]any{"action": "prune", "confirm": true, "agent_id": "agent-1"})
		if err != nil {
			t.Fatal(err)
		}
		raw, err := controller.Call(context.Background(), "generation-1", pluginCallImageName, payload)
		if err != nil {
			t.Fatalf("partial prune collapsed to error: %v raw=%s", err, raw)
		}
		if !containsCommand(commands, "image prune -f") || !containsCommand(commands, "builder prune -f --keep-storage 2GB") {
			t.Fatalf("partial prune commands=%q", commands)
		}
		var decoded map[string]any
		if err := json.Unmarshal(raw, &decoded); err != nil {
			t.Fatal(err)
		}
		if decoded["status"] != "partial" || decoded["images_status"] != "failed" || decoded["builder_cache_status"] != "success" {
			t.Fatalf("partial prune result=%#v", decoded)
		}
		images, _ := decoded["images"].(string)
		builder, _ := decoded["builder_cache"].(string)
		if !strings.Contains(images, "Cannot connect to the Docker daemon") {
			t.Fatalf("missing failed image step: %#v", decoded)
		}
		if !strings.Contains(builder, "回收 4MB") {
			t.Fatalf("missing builder step: %#v", decoded)
		}
		if strings.Contains(images, "docker.sock") || strings.Contains(images, "fixture-value") || strings.Contains(builder, "docker.sock") {
			t.Fatalf("partial prune leaked secret or socket: %#v", decoded)
		}
	})
}

func TestDiskPruneAndComposeRemoveArgsOmitVolumes(t *testing.T) {
	t.Parallel()
	remove, err := composeCommandArgs("remove")
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(systemDfArgs(), " "); got != "system df" {
		t.Fatalf("system df args=%q", got)
	}
	if got := strings.Join(imagePruneArgs(), " "); got != "image prune -f" {
		t.Fatalf("image prune args=%q", got)
	}
	if got := strings.Join(builderPruneArgs(), " "); got != "builder prune -f --keep-storage 2GB" {
		t.Fatalf("builder prune args=%q", got)
	}
	for _, field := range imagePruneArgs() {
		if field == "-a" || field == "--all" {
			t.Fatalf("image prune still uses all: %q", imagePruneArgs())
		}
	}
	for _, args := range [][]string{remove, systemDfArgs(), imagePruneArgs(), builderPruneArgs()} {
		joined := strings.Join(args, " ")
		if commandHasVolumeDeletion(joined) {
			t.Fatalf("volume deletion args %q", joined)
		}
		assertDiskCleanupArgsSafe(t, []string{joined})
	}
}

func TestControllerCallFiles(t *testing.T) {
	t.Parallel()

	t.Run("list-mkdir-read-write-delete", func(t *testing.T) {
		t.Parallel()
		root := t.TempDir()
		controller := newCallController(t, root, unusedDockerRunner(t), nil)
		if _, err := callFiles(t, controller, map[string]any{"action": "mkdir", "app_id": "media", "path": "data"}); err != nil {
			t.Fatal(err)
		}
		raw, err := callFiles(t, controller, map[string]any{
			"action": "write", "app_id": "media", "path": "data/note.txt", "content": []byte("from-panel"),
		})
		if err != nil {
			t.Fatal(err)
		}
		assertAccepted(t, raw)
		onDisk, err := os.ReadFile(filepath.Join(root, "media", "data", "note.txt"))
		if err != nil || string(onDisk) != "from-panel" {
			t.Fatalf("disk=%q err=%v", onDisk, err)
		}
		listed, err := callFiles(t, controller, map[string]any{"action": "list", "app_id": "media", "path": "data"})
		if err != nil {
			t.Fatal(err)
		}
		assertFileEntries(t, listed, []fileListEntry{{Name: "note.txt", Dir: false}})
		read, err := callFiles(t, controller, map[string]any{"action": "read", "app_id": "media", "path": "./data/note.txt"})
		if err != nil {
			t.Fatal(err)
		}
		assertFileContent(t, read, "from-panel")
		raw, err = callFiles(t, controller, map[string]any{"action": "delete", "app_id": "media", "path": "data/note.txt"})
		if err != nil {
			t.Fatal(err)
		}
		assertAccepted(t, raw)
		if _, err := os.Stat(filepath.Join(root, "media", "data", "note.txt")); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("deleted file still present: %v", err)
		}
		listed, err = callFiles(t, controller, map[string]any{"action": "list", "app_id": "media", "path": "."})
		if err != nil {
			t.Fatal(err)
		}
		assertFileEntries(t, listed, []fileListEntry{{Name: "data", Dir: true}})
	})

	t.Run("rejects-absolute-parent-and-other-app", func(t *testing.T) {
		t.Parallel()
		root := t.TempDir()
		controller := newCallController(t, root, unusedDockerRunner(t), nil)
		if _, err := callFiles(t, controller, map[string]any{
			"action": "write", "app_id": "media", "path": "keep.txt", "content": []byte("media"),
		}); err != nil {
			t.Fatal(err)
		}
		if _, err := callFiles(t, controller, map[string]any{
			"action": "write", "app_id": "other", "path": "secret.txt", "content": []byte("other"),
		}); err != nil {
			t.Fatal(err)
		}
		outside := filepath.Join(t.TempDir(), "outside.txt")
		if err := os.WriteFile(outside, []byte("keep-outside"), 0o644); err != nil {
			t.Fatal(err)
		}
		otherSecret := filepath.Join(root, "other", "secret.txt")
		for _, path := range []string{"/mnt/data/komga", outside, filepath.ToSlash(outside), "..", "../other/secret.txt"} {
			if _, err := callFiles(t, controller, map[string]any{
				"action": "write", "app_id": "media", "path": path, "content": []byte("escaped"),
			}); err == nil {
				t.Fatalf("write path %q succeeded", path)
			}
			if _, err := callFiles(t, controller, map[string]any{"action": "read", "app_id": "media", "path": path}); err == nil {
				t.Fatalf("read path %q succeeded", path)
			}
			if _, err := callFiles(t, controller, map[string]any{"action": "delete", "app_id": "media", "path": path}); err == nil {
				t.Fatalf("delete path %q succeeded", path)
			}
			if _, err := callFiles(t, controller, map[string]any{"action": "list", "app_id": "media", "path": path}); err == nil {
				t.Fatalf("list path %q succeeded", path)
			}
			if _, err := callFiles(t, controller, map[string]any{"action": "mkdir", "app_id": "media", "path": path}); err == nil {
				t.Fatalf("mkdir path %q succeeded", path)
			}
		}
		if _, err := callFiles(t, controller, map[string]any{"action": "write", "app_id": "media", "path": "", "content": []byte("x")}); err == nil {
			t.Fatal("empty path succeeded")
		}
		if got, err := os.ReadFile(outside); err != nil || string(got) != "keep-outside" {
			t.Fatalf("outside file changed: %q err=%v", got, err)
		}
		if got, err := os.ReadFile(otherSecret); err != nil || string(got) != "other" {
			t.Fatalf("other app file changed: %q err=%v", got, err)
		}
		if got, err := os.ReadFile(filepath.Join(root, "media", "keep.txt")); err != nil || string(got) != "media" {
			t.Fatalf("current app file=%q err=%v", got, err)
		}
	})

	t.Run("rejects-symlink-directory-escape", func(t *testing.T) {
		t.Parallel()
		root := t.TempDir()
		controller := newCallController(t, root, unusedDockerRunner(t), nil)
		workdir := filepath.Join(root, "media")
		if err := os.MkdirAll(workdir, 0o755); err != nil {
			t.Fatal(err)
		}
		outsideDir := t.TempDir()
		outsideFile := filepath.Join(outsideDir, "secret.txt")
		if err := os.WriteFile(outsideFile, []byte("keep-outside"), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(outsideDir, filepath.Join(workdir, "link")); err != nil {
			t.Skipf("symbolic links unavailable: %v", err)
		}
		escaped := "link/secret.txt"
		if _, err := callFiles(t, controller, map[string]any{"action": "read", "app_id": "media", "path": escaped}); err == nil {
			t.Fatal("read through symlink directory succeeded")
		}
		if _, err := callFiles(t, controller, map[string]any{
			"action": "write", "app_id": "media", "path": escaped, "content": []byte("escaped"),
		}); err == nil {
			t.Fatal("write through symlink directory succeeded")
		}
		if _, err := callFiles(t, controller, map[string]any{"action": "list", "app_id": "media", "path": "link"}); err == nil {
			t.Fatal("list through symlink directory succeeded")
		}
		if _, err := callFiles(t, controller, map[string]any{"action": "mkdir", "app_id": "media", "path": "link/pwned"}); err == nil {
			t.Fatal("mkdir through symlink directory succeeded")
		}
		if _, err := callFiles(t, controller, map[string]any{"action": "delete", "app_id": "media", "path": escaped}); err == nil {
			t.Fatal("delete through symlink directory succeeded")
		}
		if got, err := os.ReadFile(outsideFile); err != nil || string(got) != "keep-outside" {
			t.Fatalf("outside file changed: %q err=%v", got, err)
		}
		if _, err := os.Stat(filepath.Join(outsideDir, "pwned")); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("mkdir through symlink created outside path: %v", err)
		}
	})

	t.Run("rejects-oversize-without-truncation", func(t *testing.T) {
		t.Parallel()
		root := t.TempDir()
		controller := newCallController(t, root, unusedDockerRunner(t), nil)
		huge := strings.Repeat("x", MaxConfigBytes+1)
		target := filepath.Join(root, "media", "huge.txt")
		if _, err := callFiles(t, controller, map[string]any{
			"action": "write", "app_id": "media", "path": "huge.txt", "content": []byte(huge),
		}); err == nil {
			t.Fatal("oversize write succeeded")
		}
		if _, err := os.Stat(target); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("oversize write left a target file: %v", err)
		}
		if leftovers := leftoverTempFiles(t, filepath.Join(root, "media")); len(leftovers) != 0 {
			t.Fatalf("oversize write left temp files: %v", leftovers)
		}
		if _, err := callFiles(t, controller, map[string]any{
			"action": "write", "app_id": "media", "path": "huge.txt", "content": []byte("ok"),
		}); err != nil {
			t.Fatal(err)
		}
		if _, err := callFiles(t, controller, map[string]any{
			"action": "write", "app_id": "media", "path": "huge.txt", "content": []byte(huge),
		}); err == nil {
			t.Fatal("oversize replace succeeded")
		}
		if got, err := os.ReadFile(target); err != nil || string(got) != "ok" {
			t.Fatalf("existing file truncated: %q err=%v", got, err)
		}
		if err := os.WriteFile(target, []byte(huge), 0o644); err != nil {
			t.Fatal(err)
		}
		raw, err := callFiles(t, controller, map[string]any{"action": "read", "app_id": "media", "path": "huge.txt"})
		if err != nil {
			t.Fatalf("oversize read returned err=%v, want metadata with too_large=true", err)
		}
		var meta struct {
			Path     string `json:"path"`
			Size     int64  `json:"size"`
			ModTime  string `json:"mod_time"`
			Binary   bool   `json:"binary"`
			TooLarge bool   `json:"too_large"`
			Content  []byte `json:"content"`
		}
		if err := json.Unmarshal(raw, &meta); err != nil {
			t.Fatal(err)
		}
		if !meta.TooLarge || meta.Binary || meta.Size != MaxWorkspaceTextBytes+1 || len(meta.Content) != 0 || meta.ModTime == "" {
			t.Fatalf("oversize read meta=%+v raw=%s", meta, raw)
		}
		if strings.Contains(string(raw), "xxxxx") {
			t.Fatalf("oversize read returned truncated content: %q", raw)
		}
	})

	t.Run("absolute-volume-compose-apply-unchanged", func(t *testing.T) {
		t.Parallel()
		root := t.TempDir()
		var argv [][]string
		runner := CommandRunnerFunc(func(_ context.Context, dir, name string, args ...string) ([]byte, error) {
			if dir != filepath.Join(root, "media") {
				t.Fatalf("compose dir=%q", dir)
			}
			argv = append(argv, append([]string{name}, args...))
			return []byte("ok"), nil
		})
		controller := newCallController(t, root, runner, nil)
		compose := "services:\n  web:\n    image: nginx:1.27\n    volumes:\n      - /mnt/data/komga:/data\n"
		payload, err := json.Marshal(map[string]any{"action": "apply", "app_id": "media", "compose": compose})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := controller.Call(context.Background(), "generation-1", pluginCallComposeName, payload); err != nil {
			t.Fatal(err)
		}
		if len(argv) != 1 || strings.Join(argv[0], " ") != "docker compose up -d" {
			t.Fatalf("compose argv=%#v", argv)
		}
		onDisk, err := os.ReadFile(filepath.Join(root, "media", ComposeFileName))
		if err != nil || string(onDisk) != compose {
			t.Fatalf("compose YAML rewritten: %q err=%v", onDisk, err)
		}
		if _, err := callFiles(t, controller, map[string]any{"action": "list", "app_id": "media", "path": "/mnt/data/komga"}); err == nil {
			t.Fatal("files listed absolute host mount")
		}
		if _, err := callFiles(t, controller, map[string]any{
			"action": "write", "app_id": "media", "path": "/mnt/data/komga/config.yaml", "content": []byte("escaped"),
		}); err == nil {
			t.Fatal("files wrote absolute host mount")
		}
	})

	t.Run("relative-bind-apply-uses-files-workdir", func(t *testing.T) {
		t.Parallel()
		root := t.TempDir()
		controller := newCallController(t, root, CommandRunnerFunc(func(context.Context, string, string, ...string) ([]byte, error) {
			return []byte("ok"), nil
		}), nil)
		want := []byte("listen: 80\n")
		if _, err := callFiles(t, controller, map[string]any{
			"action": "write", "app_id": "media", "path": "config.yaml", "content": want,
		}); err != nil {
			t.Fatal(err)
		}
		compose := "services:\n  web:\n    image: nginx:1.27\n    volumes:\n      - ./config.yaml:/app/config.yaml\n      - /mnt/data/komga:/data\n"
		payload, err := json.Marshal(map[string]any{"action": "apply", "app_id": "media", "compose": compose})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := controller.Call(context.Background(), "generation-1", pluginCallComposeName, payload); err != nil {
			t.Fatal(err)
		}
		workdir := filepath.Join(root, "media")
		configPath := filepath.Join(workdir, "config.yaml")
		onDisk, err := os.ReadFile(filepath.Join(workdir, ComposeFileName))
		if err != nil {
			t.Fatal(err)
		}
		if string(onDisk) != compose {
			t.Fatalf("apply rewrote compose YAML: %q", onDisk)
		}
		if !appliedComposeResolvesBind(t, workdir, string(onDisk), "/app/config.yaml", configPath) {
			t.Fatalf("apply did not resolve ./config.yaml to %q: %s", configPath, onDisk)
		}
		got, err := os.ReadFile(configPath)
		if err != nil || !bytes.Equal(got, want) {
			t.Fatalf("AppWorkDir file=%q err=%v", got, err)
		}
		read, err := callFiles(t, controller, map[string]any{"action": "read", "app_id": "media", "path": "config.yaml"})
		if err != nil {
			t.Fatal(err)
		}
		assertFileContent(t, read, string(want))
	})

	t.Run("write-read-binary-and-read-chunk-base64", func(t *testing.T) {
		t.Parallel()
		root := t.TempDir()
		controller := newCallController(t, root, unusedDockerRunner(t), nil)
		want := []byte{'a', 0, 'b', 0xff}
		raw, err := callFiles(t, controller, map[string]any{
			"action": "write", "app_id": "media", "path": "blob.bin", "content": want,
		})
		if err != nil {
			t.Fatal(err)
		}
		assertAccepted(t, raw)
		onDisk, err := os.ReadFile(filepath.Join(root, "media", "blob.bin"))
		if err != nil || !bytes.Equal(onDisk, want) {
			t.Fatalf("disk=%q err=%v", onDisk, err)
		}
		read, err := callFiles(t, controller, map[string]any{"action": "read", "app_id": "media", "path": "blob.bin"})
		if err != nil {
			t.Fatal(err)
		}
		var meta struct {
			Path     string `json:"path"`
			Size     int64  `json:"size"`
			ModTime  string `json:"mod_time"`
			Binary   bool   `json:"binary"`
			TooLarge bool   `json:"too_large"`
			Content  []byte `json:"content"`
		}
		if err := json.Unmarshal(read, &meta); err != nil {
			t.Fatal(err)
		}
		if !meta.Binary || meta.TooLarge || meta.Size != int64(len(want)) || len(meta.Content) != 0 || meta.ModTime == "" {
			t.Fatalf("binary read meta=%+v raw=%s", meta, read)
		}
		chunkRaw, err := callFiles(t, controller, map[string]any{
			"action": "read-chunk", "app_id": "media", "path": "blob.bin", "offset": 0, "limit": 64,
		})
		if err != nil {
			t.Fatal(err)
		}
		var chunk struct {
			Size   int64  `json:"size"`
			Offset int64  `json:"offset"`
			Data   []byte `json:"data"`
			EOF    bool   `json:"eof"`
		}
		if err := json.Unmarshal(chunkRaw, &chunk); err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(chunk.Data, want) || chunk.Size != int64(len(want)) || chunk.Offset != 0 || !chunk.EOF {
			t.Fatalf("read-chunk=%+v want %q", chunk, want)
		}
		if !strings.Contains(string(chunkRaw), base64.StdEncoding.EncodeToString(want)) {
			t.Fatalf("read-chunk did not use base64 data: %s", chunkRaw)
		}
	})

	t.Run("list-directory-first-modtime-and-internal-filtering", func(t *testing.T) {
		t.Parallel()
		root := t.TempDir()
		controller := newCallController(t, root, unusedDockerRunner(t), nil)
		workdir := filepath.Join(root, "media")
		for _, dir := range []string{
			"Zeta", "alpha", "backups", "backup-staging", ".nre-used-images", ".nre-published-images",
			filepath.Join("sub", "backups"),
		} {
			if err := os.MkdirAll(filepath.Join(workdir, dir), 0o755); err != nil {
				t.Fatal(err)
			}
		}
		for name, body := range map[string]string{
			"beta.txt":                                "b",
			"Alpha.txt":                               "a",
			".nre-files-temp123":                      "tmp",
			".nre-upload-0123456789abcdef0123456789ab.part": "part",
			filepath.Join("sub", ".nre-upload-0123456789abcdef0123456789ab.part"): "part",
			filepath.Join("sub", ".nre-files-temp456"):                            "tmp",
			filepath.Join("sub", "keep.txt"):                                      "keep",
		} {
			if err := os.WriteFile(filepath.Join(workdir, name), []byte(body), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		listed, err := callFiles(t, controller, map[string]any{"action": "list", "app_id": "media", "path": "."})
		if err != nil {
			t.Fatal(err)
		}
		var rootResp struct {
			Path    string               `json:"path"`
			Entries []workspaceFileEntry `json:"entries"`
		}
		if err := json.Unmarshal(listed, &rootResp); err != nil {
			t.Fatal(err)
		}
		wantOrder := []struct {
			name string
			dir  bool
		}{
			{"alpha", true},
			{"sub", true},
			{"Zeta", true},
			{"Alpha.txt", false},
			{"beta.txt", false},
		}
		if len(rootResp.Entries) != len(wantOrder) {
			t.Fatalf("root entries = %#v, want %d entries", rootResp.Entries, len(wantOrder))
		}
		for i, want := range wantOrder {
			got := rootResp.Entries[i]
			if got.Name != want.name || got.Dir != want.dir {
				t.Fatalf("entry[%d] = %#v, want %+v", i, got, want)
			}
			if _, err := time.Parse(time.RFC3339, got.ModTime); err != nil {
				t.Fatalf("entry[%d] mod_time %q invalid RFC3339: %v", i, got.ModTime, err)
			}
		}

		subListed, err := callFiles(t, controller, map[string]any{"action": "list", "app_id": "media", "path": "sub"})
		if err != nil {
			t.Fatal(err)
		}
		assertFileEntries(t, subListed, []fileListEntry{
			{Name: "backups", Dir: true},
			{Name: "keep.txt", Dir: false},
		})
	})

	t.Run("rename-move-collisions-traversal-and-symlinks", func(t *testing.T) {
		t.Parallel()
		root := t.TempDir()
		controller := newCallController(t, root, unusedDockerRunner(t), nil)
		workdir := filepath.Join(root, "media")
		if err := os.MkdirAll(filepath.Join(workdir, "dir"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(workdir, "a.txt"), []byte("hello"), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(workdir, "exists.txt"), []byte("keep"), 0o644); err != nil {
			t.Fatal(err)
		}
		// Successful cross-directory move creating parent dir.
		raw, err := callFiles(t, controller, map[string]any{
			"action": "rename", "app_id": "media", "path": "a.txt", "target": "nested/b.txt",
		})
		if err != nil {
			t.Fatal(err)
		}
		var renamed struct {
			Accepted bool   `json:"accepted"`
			Path     string `json:"path"`
		}
		if err := json.Unmarshal(raw, &renamed); err != nil || !renamed.Accepted || renamed.Path != "nested/b.txt" {
			t.Fatalf("rename resp = %s err=%v", raw, err)
		}
		if got, err := os.ReadFile(filepath.Join(workdir, "nested", "b.txt")); err != nil || string(got) != "hello" {
			t.Fatalf("moved file = %q err=%v", got, err)
		}
		// Collision rejected without overwriting target.
		if _, err := callFiles(t, controller, map[string]any{
			"action": "rename", "app_id": "media", "path": "nested/b.txt", "target": "exists.txt",
		}); err == nil || !strings.Contains(err.Error(), "target path already exists") {
			t.Fatalf("collision err = %v", err)
		}
		if got, err := os.ReadFile(filepath.Join(workdir, "exists.txt")); err != nil || string(got) != "keep" {
			t.Fatalf("existing file mutated = %q err=%v", got, err)
		}
		// Root, self-nested directory move, missing source, traversal rejected.
		for _, tc := range []struct {
			src, dst string
		}{
			{".", "renamed-root"},
			{"nested/b.txt", "."},
			{"dir", "dir/sub"},
			{"missing.txt", "other.txt"},
			{"nested/b.txt", "../escape.txt"},
			{"nested/b.txt", "/tmp/escape.txt"},
			{"../escape.txt", "safe.txt"},
		} {
			if _, err := callFiles(t, controller, map[string]any{
				"action": "rename", "app_id": "media", "path": tc.src, "target": tc.dst,
			}); err == nil {
				t.Fatalf("rename %q -> %q unexpectedly succeeded", tc.src, tc.dst)
			}
		}
		// Symlink traversal rejected.
		outsideDir := t.TempDir()
		if err := os.Symlink(outsideDir, filepath.Join(workdir, "link")); err == nil {
			if _, err := callFiles(t, controller, map[string]any{
				"action": "rename", "app_id": "media", "path": "nested/b.txt", "target": "link/pwned.txt",
			}); err == nil {
				t.Fatal("rename into symlink directory succeeded")
			}
			if _, err := callFiles(t, controller, map[string]any{
				"action": "rename", "app_id": "media", "path": "link", "target": "moved-link",
			}); err == nil {
				t.Fatal("rename of symlink succeeded")
			}
		}
	})

	t.Run("chunked-binary-upload-and-read-chunk-roundtrip-sha256", func(t *testing.T) {
		t.Parallel()
		root := t.TempDir()
		controller := newCallController(t, root, unusedDockerRunner(t), nil)
		const total = (1 << 20) + (256 << 10) + 137 // > 1 MiB, non-aligned tail
		payload := make([]byte, total)
		for i := range payload {
			payload[i] = byte((i*31 + (i >> 8)) & 0xff)
		}
		payload[0] = 0x00
		payload[1] = 0xff
		wantSum := sha256.Sum256(payload)
		wantHex := hex.EncodeToString(wantSum[:])

		initRaw, err := callFiles(t, controller, map[string]any{
			"action": "upload-init", "app_id": "media", "path": "bin/payload.bin", "size": int64(total),
		})
		if err != nil {
			t.Fatal(err)
		}
		var initResp struct {
			Accepted  bool   `json:"accepted"`
			UploadID  string `json:"upload_id"`
			ChunkSize int    `json:"chunk_size"`
		}
		if err := json.Unmarshal(initRaw, &initResp); err != nil {
			t.Fatal(err)
		}
		if !initResp.Accepted || initResp.UploadID == "" || initResp.ChunkSize != WorkspaceTransferChunkBytes {
			t.Fatalf("upload-init = %s", initRaw)
		}

		for offset := 0; offset < total; offset += initResp.ChunkSize {
			end := min(offset+initResp.ChunkSize, total)
			chunkRaw, err := callFiles(t, controller, map[string]any{
				"action":    "upload-chunk",
				"app_id":    "media",
				"path":      "bin/payload.bin",
				"upload_id": initResp.UploadID,
				"offset":    int64(offset),
				"data":      base64.StdEncoding.EncodeToString(payload[offset:end]),
			})
			if err != nil {
				t.Fatalf("upload-chunk offset=%d err=%v", offset, err)
			}
			var chunkResp struct {
				Accepted bool  `json:"accepted"`
				Offset   int64 `json:"offset"`
			}
			if err := json.Unmarshal(chunkRaw, &chunkResp); err != nil || !chunkResp.Accepted || chunkResp.Offset != int64(end) {
				t.Fatalf("upload-chunk resp=%s err=%v", chunkRaw, err)
			}
		}

		commitRaw, err := callFiles(t, controller, map[string]any{
			"action":    "upload-commit",
			"app_id":    "media",
			"path":      "bin/payload.bin",
			"upload_id": initResp.UploadID,
			"size":      int64(total),
			"sha256":    wantHex,
		})
		if err != nil {
			t.Fatal(err)
		}
		var commitResp struct {
			Accepted bool   `json:"accepted"`
			Path     string `json:"path"`
			Size     int64  `json:"size"`
			ModTime  string `json:"mod_time"`
		}
		if err := json.Unmarshal(commitRaw, &commitResp); err != nil || !commitResp.Accepted || commitResp.Path != "bin/payload.bin" || commitResp.Size != int64(total) || commitResp.ModTime == "" {
			t.Fatalf("upload-commit resp=%s err=%v", commitRaw, err)
		}
		if leftovers := leftoverTempFiles(t, filepath.Join(root, "media", "bin")); len(leftovers) != 0 {
			t.Fatalf("commit left temp files: %v", leftovers)
		}

		// Read metadata reports binary + too_large without content.
		readRaw, err := callFiles(t, controller, map[string]any{
			"action": "read", "app_id": "media", "path": "bin/payload.bin",
		})
		if err != nil {
			t.Fatal(err)
		}
		var readMeta struct {
			Binary   bool   `json:"binary"`
			TooLarge bool   `json:"too_large"`
			Size     int64  `json:"size"`
			Content  []byte `json:"content"`
		}
		if err := json.Unmarshal(readRaw, &readMeta); err != nil || !readMeta.Binary || !readMeta.TooLarge || readMeta.Size != int64(total) || len(readMeta.Content) != 0 {
			t.Fatalf("read meta = %+v raw=%s", readMeta, readRaw)
		}

		// Multi-chunk read-chunk round-trip SHA-256 parity.
		var downloaded bytes.Buffer
		var offset int64
		for {
			raw, err := callFiles(t, controller, map[string]any{
				"action": "read-chunk", "app_id": "media", "path": "bin/payload.bin", "offset": offset, "limit": WorkspaceTransferChunkBytes,
			})
			if err != nil {
				t.Fatalf("read-chunk offset=%d err=%v", offset, err)
			}
			var part struct {
				Size   int64  `json:"size"`
				Offset int64  `json:"offset"`
				Data   []byte `json:"data"`
				EOF    bool   `json:"eof"`
			}
			if err := json.Unmarshal(raw, &part); err != nil {
				t.Fatal(err)
			}
			if part.Size != int64(total) || part.Offset != offset {
				t.Fatalf("unexpected chunk header: %+v", part)
			}
			downloaded.Write(part.Data)
			offset += int64(len(part.Data))
			if part.EOF {
				break
			}
		}
		gotSum := sha256.Sum256(downloaded.Bytes())
		if gotSum != wantSum {
			t.Fatalf("round-trip SHA-256 mismatch: got %x want %x (len=%d want=%d)", gotSum, wantSum, downloaded.Len(), total)
		}
	})

	t.Run("chunked-upload-rejects-over-32mib-and-abort-cleans-temp", func(t *testing.T) {
		t.Parallel()
		root := t.TempDir()
		controller := newCallController(t, root, unusedDockerRunner(t), nil)
		workdir := filepath.Join(root, "media")
		if err := os.MkdirAll(workdir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(workdir, "keep.bin"), []byte("original"), 0o644); err != nil {
			t.Fatal(err)
		}

		// > 32 MiB upload-init rejected.
		if _, err := callFiles(t, controller, map[string]any{
			"action": "upload-init", "app_id": "media", "path": "too-big.bin", "size": int64(MaxWorkspaceBinaryBytes + 1),
		}); err == nil || !strings.Contains(err.Error(), "file exceeds") {
			t.Fatalf("over-32mib init err = %v", err)
		}

		// Start upload, write one chunk, then abort -> temp file removed & idempotent.
		initRaw, err := callFiles(t, controller, map[string]any{
			"action": "upload-init", "app_id": "media", "path": "keep.bin", "size": int64(16),
		})
		if err != nil {
			t.Fatal(err)
		}
		var initResp struct {
			UploadID string `json:"upload_id"`
		}
		if err := json.Unmarshal(initRaw, &initResp); err != nil {
			t.Fatal(err)
		}
		if _, err := callFiles(t, controller, map[string]any{
			"action": "upload-chunk", "app_id": "media", "path": "keep.bin", "upload_id": initResp.UploadID,
			"offset": int64(0), "data": base64.StdEncoding.EncodeToString([]byte("partial-")),
		}); err != nil {
			t.Fatal(err)
		}
		// Mismatched offset rejected.
		if _, err := callFiles(t, controller, map[string]any{
			"action": "upload-chunk", "app_id": "media", "path": "keep.bin", "upload_id": initResp.UploadID,
			"offset": int64(0), "data": base64.StdEncoding.EncodeToString([]byte("dup")),
		}); err == nil || !strings.Contains(err.Error(), "upload offset mismatch") {
			t.Fatalf("bad offset err = %v", err)
		}
		if len(leftoverTempFiles(t, workdir)) != 1 {
			t.Fatalf("expected 1 temp part file before abort, got %v", leftoverTempFiles(t, workdir))
		}
		if _, err := callFiles(t, controller, map[string]any{
			"action": "upload-abort", "app_id": "media", "path": "keep.bin", "upload_id": initResp.UploadID,
		}); err != nil {
			t.Fatal(err)
		}
		if leftovers := leftoverTempFiles(t, workdir); len(leftovers) != 0 {
			t.Fatalf("abort left temp files: %v", leftovers)
		}
		// Second abort is idempotent.
		if _, err := callFiles(t, controller, map[string]any{
			"action": "upload-abort", "app_id": "media", "path": "keep.bin", "upload_id": initResp.UploadID,
		}); err != nil {
			t.Fatalf("second upload-abort failed: %v", err)
		}
		if got, err := os.ReadFile(filepath.Join(workdir, "keep.bin")); err != nil || string(got) != "original" {
			t.Fatalf("aborted upload mutated existing file: %q err=%v", got, err)
		}

		// Bad checksum on commit cleans up temp file and preserves existing target.
		init2Raw, err := callFiles(t, controller, map[string]any{
			"action": "upload-init", "app_id": "media", "path": "keep.bin", "size": int64(4),
		})
		if err != nil {
			t.Fatal(err)
		}
		var init2 struct {
			UploadID string `json:"upload_id"`
		}
		if err := json.Unmarshal(init2Raw, &init2); err != nil {
			t.Fatal(err)
		}
		if _, err := callFiles(t, controller, map[string]any{
			"action": "upload-chunk", "app_id": "media", "path": "keep.bin", "upload_id": init2.UploadID,
			"offset": int64(0), "data": base64.StdEncoding.EncodeToString([]byte("abcd")),
		}); err != nil {
			t.Fatal(err)
		}
		if _, err := callFiles(t, controller, map[string]any{
			"action": "upload-commit", "app_id": "media", "path": "keep.bin", "upload_id": init2.UploadID,
			"size": int64(4), "sha256": strings.Repeat("0", 64),
		}); err == nil || !strings.Contains(err.Error(), "upload checksum mismatch") {
			t.Fatalf("bad checksum commit err = %v", err)
		}
		if leftovers := leftoverTempFiles(t, workdir); len(leftovers) != 0 {
			t.Fatalf("failed commit left temp files: %v", leftovers)
		}
		if got, err := os.ReadFile(filepath.Join(workdir, "keep.bin")); err != nil || string(got) != "original" {
			t.Fatalf("failed commit mutated existing file: %q err=%v", got, err)
		}

		// > 32 MiB sparse file rejected by read-chunk.
		hugePath := filepath.Join(workdir, "oversize.bin")
		hugeFile, err := os.Create(hugePath)
		if err != nil {
			t.Fatal(err)
		}
		if err := hugeFile.Truncate(MaxWorkspaceBinaryBytes + 1); err != nil {
			_ = hugeFile.Close()
			t.Fatal(err)
		}
		_ = hugeFile.Close()
		if _, err := callFiles(t, controller, map[string]any{
			"action": "read-chunk", "app_id": "media", "path": "oversize.bin", "offset": int64(0), "limit": WorkspaceTransferChunkBytes,
		}); err == nil || !strings.Contains(err.Error(), "file exceeds") {
			t.Fatalf("over-32mib read-chunk err = %v", err)
		}
	})

	t.Run("read-over-512kib-text-returns-chunked-metadata-under-rpc-budget", func(t *testing.T) {
		t.Parallel()
		root := t.TempDir()
		controller := newCallController(t, root, unusedDockerRunner(t), nil)
		workdir := filepath.Join(root, "media")
		if err := os.MkdirAll(workdir, 0o755); err != nil {
			t.Fatal(err)
		}
		text := strings.Repeat("hello-utf8-line\n", (WorkspaceTransferChunkBytes/16)+100)
		if len(text) <= WorkspaceTransferChunkBytes || len(text) > MaxWorkspaceTextBytes {
			t.Fatalf("unexpected test text length %d", len(text))
		}
		if err := os.WriteFile(filepath.Join(workdir, "large.txt"), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
		raw, err := callFiles(t, controller, map[string]any{"action": "read", "app_id": "media", "path": "large.txt"})
		if err != nil {
			t.Fatal(err)
		}
		if len(raw) > 4096 {
			t.Fatalf("chunked read metadata unexpectedly large: %d bytes", len(raw))
		}
		var meta struct {
			Path     string `json:"path"`
			Size     int64  `json:"size"`
			Binary   bool   `json:"binary"`
			TooLarge bool   `json:"too_large"`
			Chunked  bool   `json:"chunked"`
			Content  []byte `json:"content"`
		}
		if err := json.Unmarshal(raw, &meta); err != nil {
			t.Fatal(err)
		}
		if !meta.Chunked || meta.Binary || meta.TooLarge || meta.Size != int64(len(text)) || len(meta.Content) != 0 {
			t.Fatalf("chunked read meta = %+v raw=%s", meta, raw)
		}
	})

	t.Run("unknown-call-name-fails-closed", func(t *testing.T) {
		t.Parallel()
		var called bool
		controller := newCallController(t, t.TempDir(), CommandRunnerFunc(func(context.Context, string, string, ...string) ([]byte, error) {
			called = true
			return nil, nil
		}), nil)
		if _, err := controller.Call(context.Background(), "generation-1", "agent.compose", []byte(`{"action":"apply"}`)); err == nil || !errors.Is(err, ErrTypedHandlesUnavailable) {
			t.Fatalf("unknown name err=%v", err)
		}
		if _, err := controller.Call(context.Background(), "generation-1", "file", []byte(`{"action":"list","app_id":"media"}`)); err == nil || !errors.Is(err, ErrTypedHandlesUnavailable) {
			t.Fatalf("unknown files alias err=%v", err)
		}
		if called {
			t.Fatal("unknown name invoked docker CLI")
		}
	})
}

func TestControllerCallFilesHonorsWorkDir(t *testing.T) {
	t.Parallel()
	defaultRoot := t.TempDir()
	overrideRoot := t.TempDir()
	var composeDir string
	controller := newCallController(t, defaultRoot, CommandRunnerFunc(func(_ context.Context, dir, _ string, _ ...string) ([]byte, error) {
		composeDir = dir
		return []byte("ok"), nil
	}), nil)
	compose := "services:\n  web:\n    image: nginx:1.27\n    volumes:\n      - ./config.yml:/app/config.yml\n      - /mnt/data/komga:/data\n"
	applyPayload, err := json.Marshal(map[string]any{
		"action": "apply", "app_id": "media", "compose": compose, "workdir": overrideRoot,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := controller.Call(context.Background(), "generation-1", pluginCallComposeName, applyPayload); err != nil {
		t.Fatal(err)
	}
	workdir, err := AppWorkDir(overrideRoot, "media")
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Clean(composeDir) != filepath.Clean(workdir) {
		t.Fatalf("compose project dir = %q want AppWorkDir %q", composeDir, workdir)
	}
	if _, err := os.Stat(filepath.Join(defaultRoot, "media", ComposeFileName)); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("compose apply used default workdir root: %v", err)
	}

	if _, err := callFiles(t, controller, map[string]any{
		"action": "write", "app_id": "media", "path": "other.txt", "content": []byte("default"),
	}); err != nil {
		t.Fatal(err)
	}
	if got, err := os.ReadFile(filepath.Join(defaultRoot, "media", "other.txt")); err != nil || string(got) != "default" {
		t.Fatalf("files without workdir should use execution root: %q err=%v", got, err)
	}
	if _, err := os.Stat(filepath.Join(workdir, "other.txt")); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("files without workdir wrote into payload workdir")
	}

	want := []byte("listen: 80\n")
	if _, err := callFiles(t, controller, map[string]any{
		"action": "write", "app_id": "media", "path": "config.yml", "content": want, "workdir": overrideRoot,
	}); err != nil {
		t.Fatal(err)
	}
	configPath := filepath.Join(workdir, "config.yml")
	got, err := os.ReadFile(configPath)
	if err != nil || !bytes.Equal(got, want) {
		t.Fatalf("payload workdir file=%q err=%v", got, err)
	}
	if _, err := os.Stat(filepath.Join(defaultRoot, "media", "config.yml")); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("files workdir override leaked into default workdir")
	}

	onDisk, err := os.ReadFile(filepath.Join(workdir, ComposeFileName))
	if err != nil {
		t.Fatal(err)
	}
	if string(onDisk) != compose {
		t.Fatalf("apply rewrote compose YAML: %q", onDisk)
	}
	if !strings.Contains(string(onDisk), "/mnt/data/komga") {
		t.Fatal("absolute host volume was stripped from compose YAML")
	}
	if !appliedComposeResolvesBind(t, workdir, string(onDisk), "/app/config.yml", configPath) {
		t.Fatalf("apply did not resolve ./config.yml to %q: %s", configPath, onDisk)
	}
	if _, err := callFiles(t, controller, map[string]any{
		"action": "list", "app_id": "media", "path": "/mnt/data/komga", "workdir": overrideRoot,
	}); err == nil {
		t.Fatal("files listed absolute host mount")
	}
	if _, err := os.Stat(filepath.Join(workdir, "mnt")); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("absolute host mount was materialized inside the app workdir")
	}

	read, err := callFiles(t, controller, map[string]any{
		"action": "read", "app_id": "media", "path": "config.yml", "workdir": overrideRoot,
	})
	if err != nil {
		t.Fatal(err)
	}
	assertFileContent(t, read, string(want))
}

func unusedDockerRunner(t *testing.T) CommandRunner {
	t.Helper()
	return CommandRunnerFunc(func(context.Context, string, string, ...string) ([]byte, error) {
		t.Fatal("files must not invoke docker CLI")
		return nil, nil
	})
}

func assertComposeDownWithoutVolumes(t *testing.T, commands []string) {
	t.Helper()
	if len(commands) == 0 || commands[0] != "compose down" {
		t.Fatalf("first command=%q want compose down", commands)
	}
	for _, command := range commands {
		if commandHasVolumeDeletion(command) {
			t.Fatalf("volume deletion command %q", command)
		}
	}
}

func containsCommand(commands []string, want string) bool {
	for _, command := range commands {
		if command == want || strings.HasSuffix(command, want) {
			return true
		}
	}
	return false
}

func assertDiskCleanupArgsSafe(t *testing.T, commands []string) {
	t.Helper()
	for _, command := range commands {
		lower := strings.ToLower(command)
		if strings.Contains(lower, "--dry-run") || strings.Contains(lower, "--volumes") {
			t.Fatalf("forbidden cleanup arg in %q", command)
		}
		if strings.Contains(lower, "volume prune") || strings.Contains(lower, "container prune") || strings.Contains(lower, "network prune") || strings.Contains(lower, "system prune") {
			t.Fatalf("forbidden prune in %q", command)
		}
		for _, field := range strings.Fields(lower) {
			if field == "-a" || field == "--all" {
				t.Fatalf("forbidden all-images prune in %q", command)
			}
		}
	}
}

func callFiles(t *testing.T, controller *Controller, payload map[string]any) ([]byte, error) {
	t.Helper()
	raw, err := json.Marshal(payload)
	if err != nil {
		t.Fatal(err)
	}
	return controller.Call(context.Background(), "generation-1", pluginCallFilesName, raw)
}

func assertAccepted(t *testing.T, raw []byte) {
	t.Helper()
	var decoded map[string]any
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded["accepted"] != true {
		t.Fatalf("result=%#v", decoded)
	}
}

func assertFileContent(t *testing.T, raw []byte, want string) {
	t.Helper()
	var decoded struct {
		Content []byte `json:"content"`
	}
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatal(err)
	}
	if string(decoded.Content) != want {
		t.Fatalf("content=%q want %q", decoded.Content, want)
	}
}

func appliedComposeResolvesBind(t *testing.T, workdir, document, containerPath, wantHost string) bool {
	t.Helper()
	binds, err := ResolveComposeBinds(workdir, document)
	if err != nil {
		t.Fatalf("resolve applied compose: %v", err)
	}
	want := filepath.Clean(wantHost)
	for _, bind := range binds {
		if bind.ContainerPath != containerPath {
			continue
		}
		if !bind.Relative || filepath.Clean(bind.Source) == want {
			return false
		}
		return filepath.Clean(bind.HostPath) == want
	}
	return false
}

func assertFileEntries(t *testing.T, raw []byte, want []fileListEntry) {
	t.Helper()
	var decoded struct {
		Entries []fileListEntry `json:"entries"`
	}
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatal(err)
	}
	if len(decoded.Entries) != len(want) {
		t.Fatalf("entries=%#v want %#v", decoded.Entries, want)
	}
	for i := range want {
		if decoded.Entries[i] != want[i] {
			t.Fatalf("entries=%#v want %#v", decoded.Entries, want)
		}
	}
}

func leftoverTempFiles(t *testing.T, dir string) []string {
	t.Helper()
	items, err := os.ReadDir(dir)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		t.Fatal(err)
	}
	var leftovers []string
	for _, item := range items {
		name := item.Name()
		if strings.HasPrefix(name, ".nre-files-") || strings.HasPrefix(name, ".nre-upload-") || strings.HasPrefix(name, ".file-") {
			leftovers = append(leftovers, name)
		}
	}
	return leftovers
}

func TestControllerCallUnknownNameFailsClosed(t *testing.T) {
	t.Parallel()
	var called bool
	runner := CommandRunnerFunc(func(context.Context, string, string, ...string) ([]byte, error) {
		called = true
		return nil, nil
	})
	controller := newCallController(t, t.TempDir(), runner, nil)
	if _, err := controller.Call(context.Background(), "generation-1", "agent.compose", []byte(`{"action":"apply"}`)); err == nil || !errors.Is(err, ErrTypedHandlesUnavailable) {
		t.Fatalf("unknown name err=%v", err)
	}
	if called {
		t.Fatal("unknown name invoked docker CLI")
	}
}

func TestControllerCallEngineReportMissingDocker(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		err  error
	}{
		{name: "err-not-found", err: exec.ErrNotFound},
		{name: "wrapped-exec-error", err: &exec.Error{Name: "docker", Err: exec.ErrNotFound}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			runner := CommandRunnerFunc(func(context.Context, string, string, ...string) ([]byte, error) {
				return nil, tc.err
			})
			controller := newCallController(t, t.TempDir(), runner, nil)
			payload, err := json.Marshal(map[string]any{"agent_id": "agent-1"})
			if err != nil {
				t.Fatal(err)
			}
			raw, err := controller.Call(context.Background(), "generation-1", pluginCallEngineName, payload)
			if err != nil {
				t.Fatal(err)
			}
			report, err := DecodeAgentEngineReport(raw)
			if err != nil || report.AgentID != "agent-1" || !report.Online || report.Installed || report.Version != "" {
				t.Fatalf("missing docker report=%#v err=%v", report, err)
			}
		})
	}
}

func TestControllerCallEngineReportProbeErrorsAreUnavailable(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name   string
		output []byte
		err    error
	}{
		{name: "deadline", err: context.DeadlineExceeded},
		{name: "busy-exit", err: errors.New("exit status 1")},
		{name: "rpc-text", err: errors.New("engine probe rpc failed")},
		{name: "daemon-stdout", output: []byte("Cannot connect to the Docker daemon at unix:///var/run/docker.sock")},
		{name: "string-not-found", err: errors.New("executable file not found")},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			runner := CommandRunnerFunc(func(context.Context, string, string, ...string) ([]byte, error) {
				return tc.output, tc.err
			})
			controller := newCallController(t, t.TempDir(), runner, nil)
			payload, err := json.Marshal(map[string]any{"agent_id": "agent-1"})
			if err != nil {
				t.Fatal(err)
			}
			raw, err := controller.Call(context.Background(), "generation-1", pluginCallEngineName, payload)
			if !errors.Is(err, ErrTypedHandlesUnavailable) {
				t.Fatalf("probe err=%v raw=%s", err, raw)
			}
			if len(raw) != 0 && strings.Contains(string(raw), `"installed"`) {
				t.Fatalf("unavailable probe still encoded installed: %s", raw)
			}
		})
	}
}

func TestControllerCallEngineReportInstalledWithoutComposePlugin(t *testing.T) {
	t.Parallel()
	var argv [][]string
	runner := CommandRunnerFunc(func(_ context.Context, _, name string, args ...string) ([]byte, error) {
		argv = append(argv, append([]string{name}, args...))
		joined := strings.Join(append([]string{name}, args...), " ")
		if strings.Contains(joined, "compose version") {
			t.Fatal("engine report must not require docker compose version")
		}
		return []byte("29.7.2\n"), nil
	})
	controller := newCallController(t, t.TempDir(), runner, nil)
	payload, err := json.Marshal(map[string]any{"agent_id": "agent-1"})
	if err != nil {
		t.Fatal(err)
	}
	raw, err := controller.Call(context.Background(), "generation-1", pluginCallEngineName, payload)
	if err != nil {
		t.Fatal(err)
	}
	report, err := DecodeAgentEngineReport(raw)
	if err != nil || !report.Online || !report.Installed || report.Version != "29.7.2" {
		t.Fatalf("ready engine report=%#v err=%v", report, err)
	}
	if len(argv) != 1 || strings.Join(argv[0], " ") != "docker version --format {{.Server.Version}}" {
		t.Fatalf("engine probe argv=%#v", argv)
	}
}

func TestParseDockerServerVersion(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name    string
		output  string
		want    string
		wantErr bool
	}{
		{name: "clean", output: "29.7.2\n", want: "29.7.2"},
		{name: "with-warning", output: "27.1.1\nWARNING: daemon is deprecated\n", want: "27.1.1"},
		{name: "v-prefix", output: "v27.1.1\n", want: "27.1.1"},
		{name: "build-meta", output: "20.10.24+azure\n", want: "20.10.24+azure"},
		{name: "daemon-error", output: "Cannot connect to the Docker daemon", wantErr: true},
		{name: "no-value", output: "<no value>", wantErr: true},
		{name: "empty", output: "  \n", wantErr: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := parseDockerServerVersion([]byte(tc.output))
			if tc.wantErr {
				if err == nil || got != "" {
					t.Fatalf("got=%q err=%v", got, err)
				}
				return
			}
			if err != nil || got != tc.want {
				t.Fatalf("got=%q err=%v want=%q", got, err, tc.want)
			}
		})
	}
}

func TestControllerCallImageListTagsUsesInjectedLister(t *testing.T) {
	t.Parallel()
	observer := imageTagObserver{
		observe: ImageUpdateObserverFunc(func(_ context.Context, app App) (UpdateObservation, error) {
			t.Fatalf("list-tags must not observe %q", app.Image)
			return UpdateObservation{}, nil
		}),
		tags: []string{"1.27.2", "1.28.0", "2.0.0"},
	}
	controller := newCallController(t, t.TempDir(), CommandRunnerFunc(func(context.Context, string, string, ...string) ([]byte, error) {
		t.Fatal("list-tags must not fall back to docker CLI")
		return nil, nil
	}), observer)
	payload, err := json.Marshal(map[string]any{"action": "list-tags", "app_id": "media", "image": "nginx:1.27.1"})
	if err != nil {
		t.Fatal(err)
	}
	raw, err := controller.Call(context.Background(), "generation-1", pluginCallImageName, payload)
	if err != nil {
		t.Fatal(err)
	}
	var decoded struct {
		Tags []string `json:"tags"`
	}
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatal(err)
	}
	if strings.Join(decoded.Tags, ",") != "1.27.2,1.28.0,2.0.0" {
		t.Fatalf("tags=%v", decoded.Tags)
	}
}

func TestControllerCallImageListTagsUsesHubAPI(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if request.URL.Path != "/v2/repositories/library/nginx/tags" {
			t.Fatalf("path=%s", request.URL.Path)
		}
		_, _ = writer.Write([]byte(`{"next":"","results":[{"name":"1.27.2"},{"name":"1.28.0"},{"name":"1.27.2"}]}`))
	}))
	t.Cleanup(server.Close)
	previous := dockerHubTagListURL
	dockerHubTagListURL = func(repository string) string {
		return server.URL + "/v2/repositories/" + repository + "/tags"
	}
	t.Cleanup(func() { dockerHubTagListURL = previous })
	controller := newCallController(t, t.TempDir(), CommandRunnerFunc(func(context.Context, string, string, ...string) ([]byte, error) {
		t.Fatal("hub list-tags must not use docker CLI")
		return nil, nil
	}), nil)
	payload, err := json.Marshal(map[string]any{"action": "list-tags", "app_id": "media", "image": "nginx:1.27.1"})
	if err != nil {
		t.Fatal(err)
	}
	raw, err := controller.Call(context.Background(), "generation-1", pluginCallImageName, payload)
	if err != nil {
		t.Fatal(err)
	}
	var decoded struct {
		Tags []string `json:"tags"`
	}
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatal(err)
	}
	if strings.Join(decoded.Tags, ",") != "1.27.2,1.28.0" {
		t.Fatalf("tags=%v", decoded.Tags)
	}
}

func TestControllerCallImageListTagsReturnsLookupError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		writer.WriteHeader(http.StatusBadGateway)
		_, _ = writer.Write([]byte("nope"))
	}))
	t.Cleanup(server.Close)
	previous := dockerHubTagListURL
	dockerHubTagListURL = func(repository string) string {
		return server.URL + "/v2/repositories/" + repository + "/tags"
	}
	t.Cleanup(func() { dockerHubTagListURL = previous })
	controller := newCallController(t, t.TempDir(), CommandRunnerFunc(func(context.Context, string, string, ...string) ([]byte, error) {
		t.Fatal("failed list-tags must not use docker CLI")
		return nil, nil
	}), nil)
	payload, err := json.Marshal(map[string]any{"action": "list-tags", "app_id": "media", "image": "nginx:1.27.1"})
	if err != nil {
		t.Fatal(err)
	}
	raw, err := controller.Call(context.Background(), "generation-1", pluginCallImageName, payload)
	if err == nil {
		t.Fatalf("hub failure returned tags=%s", raw)
	}
	if !strings.Contains(err.Error(), "image tags lookup failed") {
		t.Fatalf("err=%v", err)
	}
}

func TestControllerCallImageListTagsRequiresImage(t *testing.T) {
	t.Parallel()
	controller := newCallController(t, t.TempDir(), CommandRunnerFunc(func(context.Context, string, string, ...string) ([]byte, error) {
		t.Fatal("missing image must not invoke docker")
		return nil, nil
	}), nil)
	payload, err := json.Marshal(map[string]any{"action": "list-tags", "app_id": "media"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := controller.Call(context.Background(), "generation-1", pluginCallImageName, payload); err == nil {
		t.Fatal("missing image succeeded")
	}
}

type imageTagObserver struct {
	observe ImageUpdateObserver
	tags    []string
}

func (observer imageTagObserver) ObserveImage(ctx context.Context, app App) (UpdateObservation, error) {
	if observer.observe == nil {
		return UpdateObservation{}, errors.New("observe is not configured")
	}
	return observer.observe.ObserveImage(ctx, app)
}

func (observer imageTagObserver) ListImageTags(context.Context, App) ([]string, error) {
	return append([]string(nil), observer.tags...), nil
}

func TestControllerCallImageUsesInjectedObserver(t *testing.T) {
	t.Parallel()
	observer := ImageUpdateObserverFunc(func(_ context.Context, app App) (UpdateObservation, error) {
		if app.Image != "nginx:latest" {
			t.Fatalf("observe image=%q", app.Image)
		}
		return UpdateObservation{CurrentDigest: "sha256:current", LatestDigest: "sha256:latest"}, nil
	})
	controller := newCallController(t, t.TempDir(), CommandRunnerFunc(func(context.Context, string, string, ...string) ([]byte, error) {
		t.Fatal("image observe must not fall back to docker CLI")
		return nil, nil
	}), observer)
	payload, err := json.Marshal(map[string]any{"action": "observe", "app_id": "media", "image": "nginx:latest"})
	if err != nil {
		t.Fatal(err)
	}
	raw, err := controller.Call(context.Background(), "generation-1", pluginCallImageName, payload)
	if err != nil {
		t.Fatal(err)
	}
	var decoded map[string]any
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded["current_digest"] != "sha256:current" || decoded["latest_digest"] != "sha256:latest" {
		t.Fatalf("image result=%#v", decoded)
	}
}

func TestControllerCallImageObserveUsesPublishedComposeDigest(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	latest := "sha256:" + strings.Repeat("a", 64)
	image := "example/worker:latest"
	pinned := image + "@" + latest
	compose := "services:\n  worker:\n    image: " + pinned + "\n"
	if _, err := PrepareAppWorkspace(root, "media", compose); err != nil {
		t.Fatal(err)
	}
	startFailed := true
	runner := CommandRunnerFunc(func(_ context.Context, _, name string, args ...string) ([]byte, error) {
		if name == "docker" && strings.Join(args, " ") == "compose up -d" {
			if startFailed {
				return nil, errors.New("start failed")
			}
			return nil, nil
		}
		switch dockerObserveCommand(name, args) {
		case "image-inspect":
			if args[len(args)-1] != pinned {
				t.Fatalf("observed stale local tag instead of deployed reference: %q", args)
			}
			return []byte("amd64\nexample/worker@" + latest), nil
		case "imagetools":
			if args[len(args)-1] != image {
				t.Fatalf("registry lookup stopped following latest: %q", args)
			}
			return []byte(latest), nil
		default:
			return nil, errors.New("unavailable")
		}
	})
	controller := newCallController(t, root, runner, nil)
	request := imageCallRequest{AppID: "media", Image: image}
	if got := controller.publishedImageRef(request); got != image {
		t.Fatalf("staged image counted as published: %s", got)
	}
	payload, _ := json.Marshal(composeCallRequest{Action: "start-instance", AppID: "media", Compose: compose})
	if _, err := controller.callCompose(context.Background(), payload); err == nil {
		t.Fatal("failed start succeeded")
	}
	if got := controller.publishedImageRef(request); got != image {
		t.Fatalf("failed start counted as published: %s", got)
	}
	startFailed = false
	if _, err := controller.callCompose(context.Background(), payload); err != nil {
		t.Fatal(err)
	}
	raw, err := controller.callImageObserve(context.Background(), imageCallRequest{AppID: "media", Image: image})
	if err != nil {
		t.Fatal(err)
	}
	var observed map[string]string
	if err := json.Unmarshal(raw, &observed); err != nil {
		t.Fatal(err)
	}
	if observed["current_digest"] != observed["latest_digest"] {
		t.Fatalf("published digest still offered: %s", raw)
	}
}

func TestControllerCallImageObserveUsesContainerImageAfterTagMoves(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	const reference = "example/worker:latest"
	imageID := "sha256:" + strings.Repeat("a", 64)
	running := "sha256:" + strings.Repeat("b", 64)
	latest := "sha256:" + strings.Repeat("c", 64)
	runner := CommandRunnerFunc(func(_ context.Context, dir, name string, args ...string) ([]byte, error) {
		if strings.Join(args, " ") == "compose images --format=json worker" {
			if dir != filepath.Join(root, "media") {
				t.Fatalf("inspected a different Compose project: %q", dir)
			}
			return json.Marshal([]map[string]string{{"ID": imageID}})
		}
		switch dockerObserveCommand(name, args) {
		case "image-inspect":
			if args[len(args)-1] != imageID {
				t.Fatalf("inspected the mutable tag: %q", args)
			}
			return json.Marshal(map[string]any{"Architecture": "amd64", "RepoDigests": []string{"other/worker@" + latest, "example/worker@" + running}})
		case "imagetools":
			return []byte(latest), nil
		default:
			return nil, errors.New("unavailable")
		}
	})
	controller := newCallController(t, root, runner, nil)
	raw, err := controller.callImageObserve(context.Background(), imageCallRequest{AppID: "media", Service: "worker", Image: reference})
	if err != nil {
		t.Fatal(err)
	}
	var observed map[string]string
	if err := json.Unmarshal(raw, &observed); err != nil {
		t.Fatal(err)
	}
	if digestCore(observed["current_digest"]) != running || digestCore(observed["latest_digest"]) != latest {
		t.Fatalf("running digest lost after tag moved: %s", raw)
	}
}

func TestControllerCallImageObserveComparesRepoDigestWithRegistryManifest(t *testing.T) {
	t.Parallel()
	index := "sha256:" + strings.Repeat("a", 64)
	platform := "sha256:" + strings.Repeat("b", 64)
	moved := "sha256:" + strings.Repeat("c", 64)
	current := "nginx@" + index
	verbosePlatforms := `[{"Descriptor":{"digest":"` + platform + `","platform":{"architecture":"amd64","os":"linux"}}},{"Descriptor":{"digest":"sha256:` + strings.Repeat("d", 64) + `"}}]`

	observe := func(t *testing.T, registryDigest string) (map[string]any, [][]string) {
		t.Helper()
		var argv [][]string
		runner := CommandRunnerFunc(func(_ context.Context, _, name string, args ...string) ([]byte, error) {
			argv = append(argv, append([]string{name}, args...))
			switch dockerObserveCommand(name, args) {
			case "image-inspect":
				if !strings.Contains(strings.Join(args, " "), "RepoDigests") {
					t.Fatalf("image inspect must prefer RepoDigests, args=%q", args)
				}
				return []byte(current + "\n"), nil
			case "manifest-inspect":
				return []byte(verbosePlatforms), nil
			case "imagetools":
				return []byte(`{"Manifest":{"Digest":"` + registryDigest + `"}}`), nil
			default:
				t.Fatalf("unexpected command %s %q", name, args)
				return nil, errors.New("unexpected command")
			}
		})
		return callImageObserve(t, runner, "nginx:latest"), argv
	}

	t.Run("multi-arch index matches RepoDigest", func(t *testing.T) {
		t.Parallel()
		decoded, argv := observe(t, index)
		if decoded["current_digest"] != current {
			t.Fatalf("current_digest=%q want %q", decoded["current_digest"], current)
		}
		if decoded["latest_digest"] != current {
			t.Fatalf("latest_digest=%q want same-form current %q, not platform %q", decoded["latest_digest"], current, platform)
		}
		assertNoImageMutation(t, argv)
	})

	t.Run("moved registry digest differs from RepoDigest", func(t *testing.T) {
		t.Parallel()
		decoded, argv := observe(t, moved)
		wantLatest := sameFormDigest(current, moved)
		if decoded["current_digest"] != current {
			t.Fatalf("current_digest=%q want %q", decoded["current_digest"], current)
		}
		if decoded["latest_digest"] != wantLatest {
			t.Fatalf("latest_digest=%q want %q", decoded["latest_digest"], wantLatest)
		}
		if decoded["current_digest"] == decoded["latest_digest"] {
			t.Fatal("moved registry tag still equalized current and latest")
		}
		if decoded["latest_digest"] == sameFormDigest(current, platform) {
			t.Fatal("latest_digest used verbose platform Descriptor.digest")
		}
		assertNoImageMutation(t, argv)
	})
}

func TestBuildxTextReportUsesOnlyTagDigest(t *testing.T) {
	t.Parallel()
	const image = "mirror.example/ghcr.io/example/worker:latest"
	index := "sha256:" + strings.Repeat("a", 64)
	child := "sha256:" + strings.Repeat("b", 64)
	attestation := "sha256:" + strings.Repeat("c", 64)
	// Buildx 0.13 can print the full report even with --format {{.Manifest.Digest}}.
	header := "Name:      " + image + "\nMediaType: application/vnd.oci.image.index.v1+json\n"
	manifests := "Manifests:\n  Name:        " + image + "@" + child + "\n  Platform:    linux/amd64\n" +
		"  Name:        " + image + "@" + attestation + "\n  Platform:    unknown/unknown\n" +
		"  Annotations:\n    vnd.docker.reference.type: attestation-manifest\n"
	report := header + "Digest:    " + index + "\n\n" + manifests
	controller := newCallController(t, t.TempDir(), CommandRunnerFunc(func(_ context.Context, _, name string, args ...string) ([]byte, error) {
		if dockerObserveCommand(name, args) != "imagetools" {
			t.Fatalf("unexpected registry lookup: %s %q", name, args)
		}
		return []byte(strings.ReplaceAll(report, "\n", "\r\n")), nil
	}), nil)
	if got := controller.registryIndexDigest(t.Context(), image); got != index {
		t.Fatalf("release lookup returned %q, want %q", got, index)
	}
	for _, current := range []string{index, "sha256:" + strings.Repeat("d", 64)} {
		runner := CommandRunnerFunc(func(_ context.Context, _, name string, args ...string) ([]byte, error) {
			switch dockerObserveCommand(name, args) {
			case "image-inspect":
				return []byte("amd64\nworker@" + current), nil
			case "imagetools":
				return []byte(report), nil
			case "manifest-inspect":
				return []byte(`[{"Descriptor":{"digest":"` + child + `","platform":{"architecture":"amd64"}}}]`), nil
			default:
				return nil, errors.New("unexpected command")
			}
		})
		got := callImageObserve(t, runner, image)
		if got["latest_digest"] != "worker@"+index || got["current_digest"] != "worker@"+current {
			t.Fatalf("incorrect comparison: %v", got)
		}
	}
	for _, invalid := range []string{header + manifests, header + "Digest: invalid\n" + manifests, manifests + "  Digest: " + child, "  Name: " + image + "@" + attestation} {
		if got := parseRegistryDigest([]byte(invalid)); got != "" {
			t.Errorf("missing tag digest yielded %q", got)
		}
	}
}

func TestControllerCallImageObserveUsesNodeArchitectureDigest(t *testing.T) {
	t.Parallel()
	index := "sha256:" + strings.Repeat("a", 64)
	amd64 := "sha256:" + strings.Repeat("b", 64)
	arm64 := "sha256:" + strings.Repeat("d", 64)
	current := "miaospeed@" + amd64
	verbose := `[{"Descriptor":{"digest":"` + amd64 + `","platform":{"architecture":"amd64","os":"linux"}}},{"Descriptor":{"digest":"` + arm64 + `","platform":{"architecture":"arm64","os":"linux"}}}]`

	var argv [][]string
	runner := CommandRunnerFunc(func(_ context.Context, _, name string, args ...string) ([]byte, error) {
		argv = append(argv, append([]string{name}, args...))
		switch dockerObserveCommand(name, args) {
		case "image-inspect":
			return []byte("amd64\n" + current + "\n"), nil
		case "manifest-inspect":
			return []byte(verbose), nil
		case "imagetools":
			return []byte(`{"Manifest":{"Digest":"` + index + `"}}`), nil
		default:
			t.Fatalf("unexpected command %s %q", name, args)
			return nil, errors.New("unexpected command")
		}
	})
	decoded := callImageObserve(t, runner, "example/worker:latest")
	wantLatest := sameFormDigest(current, amd64)
	if decoded["current_digest"] != current {
		t.Fatalf("current_digest=%q want %q", decoded["current_digest"], current)
	}
	if decoded["latest_digest"] != wantLatest {
		t.Fatalf("latest_digest=%q want node-arch %q, not index %q or arm64 %q", decoded["latest_digest"], wantLatest, sameFormDigest(current, index), sameFormDigest(current, arm64))
	}
	if decoded["latest_digest"] == sameFormDigest(current, index) || decoded["latest_digest"] == sameFormDigest(current, arm64) {
		t.Fatal("latest_digest used index or another Hub architecture")
	}
	assertNoImageMutation(t, argv)
}

func TestControllerCallImageObserveProductionArchitectureAndIndexRepoDigest(t *testing.T) {
	t.Parallel()
	index := "sha256:" + strings.Repeat("a", 64)
	amd64 := "sha256:" + strings.Repeat("b", 64)
	arm64 := "sha256:" + strings.Repeat("c", 64)
	movedIndex := "sha256:" + strings.Repeat("d", 64)
	arm64Moved := "sha256:" + strings.Repeat("e", 64)
	current := "miaospeed@" + index
	verbose := `[{"Descriptor":{"digest":"` + amd64 + `","platform":{"architecture":"amd64","os":"linux"}}},{"Descriptor":{"digest":"` + arm64 + `","platform":{"architecture":"arm64","os":"linux"}}}]`
	verboseOtherArchMoved := `[{"Descriptor":{"digest":"` + amd64 + `","platform":{"architecture":"amd64","os":"linux"}}},{"Descriptor":{"digest":"` + arm64Moved + `","platform":{"architecture":"arm64","os":"linux"}}}]`

	observe := func(t *testing.T, platforms string, imagetools []byte, imagetoolsErr error) (map[string]any, [][]string) {
		t.Helper()
		var argv [][]string
		runner := CommandRunnerFunc(func(_ context.Context, _, name string, args ...string) ([]byte, error) {
			argv = append(argv, append([]string{name}, args...))
			switch dockerObserveCommand(name, args) {
			case "image-inspect":
				if !strings.Contains(strings.Join(args, " "), "Architecture") || !strings.Contains(strings.Join(args, " "), "RepoDigests") {
					t.Fatalf("production inspect must print Architecture then RepoDigests, args=%q", args)
				}
				return []byte("amd64\n" + current + "\n"), nil
			case "manifest-inspect":
				return []byte(platforms), nil
			case "imagetools":
				if imagetoolsErr != nil {
					return nil, imagetoolsErr
				}
				return imagetools, nil
			default:
				t.Fatalf("unexpected command %s %q", name, args)
				return nil, errors.New("unexpected command")
			}
		})
		if imagetoolsErr != nil {
			controller := newCallController(t, t.TempDir(), runner, nil)
			_, err := controller.Call(context.Background(), "generation-1", pluginCallImageName, []byte(`{"action":"observe","image":"example/worker:latest"}`))
			if err == nil {
				t.Fatal("missing registry index must not report the local index as current")
			}
			return nil, argv
		}
		return callImageObserve(t, runner, "example/worker:latest"), argv
	}

	t.Run("missing registry index reports an unavailable comparison", func(t *testing.T) {
		t.Parallel()
		decoded, argv := observe(t, verbose, nil, errors.New("docker: unknown command imagetools"))
		if decoded != nil {
			t.Fatal("missing registry index was projected as up to date")
		}
		assertNoImageMutation(t, argv)
	})

	t.Run("other-arch-only index change keeps index comparison", func(t *testing.T) {
		t.Parallel()
		decoded, argv := observe(t, verboseOtherArchMoved, []byte(`{"Manifest":{"Digest":"`+movedIndex+`"}}`), nil)
		wantLatest := sameFormDigest(current, movedIndex)
		if decoded["current_digest"] != current {
			t.Fatalf("current_digest=%q want %q", decoded["current_digest"], current)
		}
		if decoded["latest_digest"] == sameFormDigest(current, amd64) {
			t.Fatal("latest_digest mixed index RepoDigest with unchanged node-arch platform")
		}
		if decoded["latest_digest"] != wantLatest {
			t.Fatalf("latest_digest=%q want index-to-index %q", decoded["latest_digest"], wantLatest)
		}
		assertNoImageMutation(t, argv)
	})
}

func TestControllerCallImageObserveReportsFailedRegistryLookup(t *testing.T) {
	t.Parallel()
	current := "nginx@sha256:" + strings.Repeat("c", 64)
	var argv [][]string
	runner := CommandRunnerFunc(func(_ context.Context, _, name string, args ...string) ([]byte, error) {
		argv = append(argv, append([]string{name}, args...))
		switch dockerObserveCommand(name, args) {
		case "image-inspect":
			return []byte(current), nil
		case "manifest-inspect", "imagetools":
			return nil, errors.New("dial unix:///var/run/docker.sock: registry offline")
		default:
			t.Fatalf("unexpected command %s %q", name, args)
			return nil, errors.New("unexpected command")
		}
	})
	controller := newCallController(t, t.TempDir(), runner, nil)
	raw, err := controller.Call(context.Background(), "generation-1", pluginCallImageName, []byte(`{"action":"observe","image":"nginx:latest"}`))
	if err == nil || err.Error() != "registry image digest lookup failed" || len(raw) != 0 {
		t.Fatalf("registry failure must not look up-to-date: error=%v", err)
	}
	assertNoImageMutation(t, argv)
}

func TestControllerCallImageObserveFallsBackToImageIDWithoutRepoDigest(t *testing.T) {
	t.Parallel()
	imageID := "sha256:" + strings.Repeat("d", 64)
	latest := "sha256:" + strings.Repeat("e", 64)
	runner := CommandRunnerFunc(func(_ context.Context, _, name string, args ...string) ([]byte, error) {
		switch dockerObserveCommand(name, args) {
		case "image-inspect":
			return []byte(`{"Id":"` + imageID + `","RepoDigests":[]}`), nil
		case "manifest-inspect", "imagetools":
			return []byte(latest), nil
		default:
			t.Fatalf("unexpected command %s %q", name, args)
			return nil, errors.New("unexpected command")
		}
	})
	decoded := callImageObserve(t, runner, "nginx:latest")
	if decoded["current_digest"] != imageID {
		t.Fatalf("current_digest=%q want image id fallback %q", decoded["current_digest"], imageID)
	}
	if decoded["latest_digest"] != latest || decoded["latest_digest"] == decoded["current_digest"] {
		t.Fatalf("latest_digest=%q want %q", decoded["latest_digest"], latest)
	}
}

func TestControllerCallImageObserveFailsWhenLocalDigestMissing(t *testing.T) {
	t.Parallel()
	runner := CommandRunnerFunc(func(_ context.Context, _, name string, args ...string) ([]byte, error) {
		if dockerObserveCommand(name, args) == "image-inspect" {
			return nil, errors.New("Error: No such image: nginx:latest")
		}
		t.Fatalf("registry lookup must not run when local inspect fails: %s %q", name, args)
		return nil, errors.New("unexpected command")
	})
	controller := newCallController(t, t.TempDir(), runner, nil)
	payload, err := json.Marshal(map[string]any{"action": "observe", "app_id": "media", "image": "nginx:latest"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := controller.Call(context.Background(), "generation-1", pluginCallImageName, payload); err == nil {
		t.Fatal("missing local digest succeeded")
	}
}

func TestControllerCallVolumeNameDispatchesToVolumeFace(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	controller := newCallController(t, root, CommandRunnerFunc(func(context.Context, string, string, ...string) ([]byte, error) {
		t.Fatal("host bind reached the command surface")
		return nil, nil
	}), nil)
	payload, err := json.Marshal(map[string]any{
		"action": "archive", "agent_id": "agent-1", "app_id": "media", "volume": "/srv/appdata:/data",
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := controller.Call(context.Background(), "generation-1", pluginCallVolumeName, payload); err == nil ||
		err.Error() != "volume archive failed: host bind is not operable" {
		t.Fatalf("host bind err = %v", err)
	}
	if _, err := controller.Call(context.Background(), "generation-1", "volumes", payload); err == nil ||
		!strings.Contains(err.Error(), "plugin call name") {
		t.Fatalf("unknown call name err = %v", err)
	}
}

func TestControllerCallUnknownComposeActionDoesNotWriteWorkspace(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	controller := newCallController(t, root, CommandRunnerFunc(func(context.Context, string, string, ...string) ([]byte, error) {
		t.Fatal("unknown compose action invoked docker CLI")
		return nil, nil
	}), nil)
	payload, err := json.Marshal(map[string]any{"action": "explode", "app_id": "media", "compose": "services:\n  web:\n    image: nginx:1.27\n"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := controller.Call(context.Background(), "generation-1", pluginCallComposeName, payload); err == nil {
		t.Fatal("unknown compose action succeeded")
	}
	if _, err := os.Stat(filepath.Join(root, "media", ComposeFileName)); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("unknown action wrote workspace: %v", err)
	}
}

func TestControllerCallComposeInspectReportsLiveInstance(t *testing.T) {
	t.Parallel()
	const appID = "media"
	root := t.TempDir()
	workdir := filepath.Join(root, appID)
	t.Run("successful compose ps populates RuntimeState", func(t *testing.T) {
		var argv [][]string
		runner := CommandRunnerFunc(func(_ context.Context, dir, name string, args ...string) ([]byte, error) {
			if dir != workdir {
				t.Fatalf("compose dir=%q want %q", dir, workdir)
			}
			argv = append(argv, append([]string{name}, args...))
			return []byte("NAME IMAGE COMMAND SERVICE CREATED STATUS PORTS"), nil
		})
		controller := newCallController(t, root, runner, nil)
		payload, err := json.Marshal(map[string]any{"action": "inspect", "app_id": appID})
		if err != nil {
			t.Fatal(err)
		}
		raw, err := controller.Call(context.Background(), "generation-1", pluginCallComposeName, payload)
		if err != nil {
			t.Fatal(err)
		}
		if len(argv) != 1 || argv[0][0] != "docker" || strings.Join(argv[0][1:], " ") != "compose ps" {
			t.Fatalf("compose argv=%#v", argv)
		}
		var state RuntimeState
		if err := json.Unmarshal(raw, &state); err != nil {
			t.Fatal(err)
		}
		if state.CandidateInstance != appID {
			t.Fatalf("CandidateInstance=%q want %q", state.CandidateInstance, appID)
		}
		if !state.Instances[appID] {
			t.Fatalf("Instances=%#v want %q present", state.Instances, appID)
		}
	})
	t.Run("failed compose ps does not look like gone instances", func(t *testing.T) {
		composeErr := errors.New("compose ps failed")
		runner := CommandRunnerFunc(func(context.Context, string, string, ...string) ([]byte, error) {
			return nil, composeErr
		})
		controller := newCallController(t, root, runner, nil)
		payload, err := json.Marshal(map[string]any{"action": "inspect", "app_id": appID})
		if err != nil {
			t.Fatal(err)
		}
		raw, err := controller.Call(context.Background(), "generation-1", pluginCallComposeName, payload)
		if err == nil {
			t.Fatal("inspect succeeded when compose ps failed")
		}
		if err.Error() != "compose inspect failed" || strings.Contains(err.Error(), composeErr.Error()) {
			t.Fatalf("inspect err=%v want staged compose inspect failure", err)
		}
		if len(raw) == 0 {
			return
		}
		var state RuntimeState
		if json.Unmarshal(raw, &state) != nil {
			return
		}
		if state.CandidateInstance == "" && len(state.Instances) == 0 {
			t.Fatalf("failed inspect returned empty RuntimeState payload=%s", raw)
		}
	})
}

func callImageObserve(t *testing.T, runner CommandRunner, image string) map[string]any {
	t.Helper()
	controller := newCallController(t, t.TempDir(), runner, nil)
	payload, err := json.Marshal(map[string]any{"action": "observe", "app_id": "media", "image": image})
	if err != nil {
		t.Fatal(err)
	}
	raw, err := controller.Call(context.Background(), "generation-1", pluginCallImageName, payload)
	if err != nil {
		t.Fatal(err)
	}
	var decoded map[string]any
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatal(err)
	}
	return decoded
}

func dockerObserveCommand(name string, args []string) string {
	if name != "docker" {
		return strings.Join(append([]string{name}, args...), " ")
	}
	joined := strings.Join(args, " ")
	switch {
	case len(args) >= 2 && args[0] == "image" && args[1] == "inspect":
		return "image-inspect"
	case strings.Contains(joined, "manifest inspect") || (len(args) > 0 && args[0] == "manifest"):
		return "manifest-inspect"
	case strings.Contains(joined, "imagetools"):
		return "imagetools"
	default:
		return joined
	}
}

func assertNoImageMutation(t *testing.T, argv [][]string) {
	t.Helper()
	for _, args := range argv {
		joined := strings.Join(args, " ")
		if strings.Contains(joined, " pull") || strings.HasSuffix(joined, " pull") || strings.Contains(joined, "compose up") {
			t.Fatalf("observe mutated local image: %q", joined)
		}
	}
}

func newCallController(t *testing.T, root string, runner CommandRunner, images ImageUpdateObserver) *Controller {
	t.Helper()
	// Existing execution fixtures model a daemon without registry mirrors.
	// Mirror-specific tests install their own runner on the returned controller.
	commandRunner := CommandRunnerFunc(func(ctx context.Context, dir, name string, args ...string) ([]byte, error) {
		if name == "docker" && len(args) == 3 && args[0] == "info" && args[2] == registryMirrorInfoFormat {
			return []byte(`[]`), nil
		}
		if runner == nil {
			return execCommandRunner{}.Run(ctx, dir, name, args...)
		}
		return runner.Run(ctx, dir, name, args...)
	})
	controller, err := NewController(ControllerConfig{
		PackageDigest: "package", ArtifactDigest: "artifact",
		UIWorkDirRoot: root,
		CommandRunner: commandRunner,
		CallImages:    images,
	})
	if err != nil {
		t.Fatal(err)
	}
	return controller
}

func TestControllerCallComposeLogsTailTruncationAndAllServices(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	line := "web-1 | " + strings.Repeat("a", 95) + "\n" // 104 bytes per line
	oversized := strings.Repeat(line, 6000) + "db-1  | final-tail-marker\n"
	if len(oversized) <= maxComposeLogBytes {
		t.Fatalf("fixture too small: %d", len(oversized))
	}

	var seenArgs [][]string
	runner := CommandRunnerFunc(func(_ context.Context, _ string, name string, args ...string) ([]byte, error) {
		seenArgs = append(seenArgs, append([]string{name}, args...))
		if len(args) == 3 && args[0] == "compose" && args[1] == "logs" && args[2] == "--no-color" {
			return []byte(oversized), nil
		}
		return []byte("web-1 | short log\n"), nil
	})
	controller := newCallController(t, root, runner, nil)

	// 1. All-services oversized logs truncated at 512 KiB on a clean line boundary.
	allPayload, _ := json.Marshal(map[string]any{"action": "logs", "app_id": "stack", "service": ""})
	raw, err := controller.Call(context.Background(), "generation-1", pluginCallComposeName, allPayload)
	if err != nil {
		t.Fatalf("all-services logs err=%v", err)
	}
	var allResp struct {
		Logs      string `json:"logs"`
		Truncated bool   `json:"truncated"`
	}
	if err := json.Unmarshal(raw, &allResp); err != nil {
		t.Fatal(err)
	}
	if !allResp.Truncated || len(allResp.Logs) > maxComposeLogBytes || !strings.HasPrefix(allResp.Logs, "web-1 | ") || !strings.HasSuffix(allResp.Logs, "db-1  | final-tail-marker\n") {
		t.Fatalf("truncated=%v len=%d prefix=%q suffix=%q", allResp.Truncated, len(allResp.Logs), allResp.Logs[:min(24, len(allResp.Logs))], allResp.Logs[max(0, len(allResp.Logs)-32):])
	}

	// 2. Short single-service logs are not truncated.
	onePayload, _ := json.Marshal(map[string]any{"action": "logs", "app_id": "stack", "service": "web"})
	rawOne, err := controller.Call(context.Background(), "generation-1", pluginCallComposeName, onePayload)
	if err != nil {
		t.Fatalf("single-service logs err=%v", err)
	}
	var oneResp struct {
		Logs      string `json:"logs"`
		Truncated bool   `json:"truncated"`
	}
	if err := json.Unmarshal(rawOne, &oneResp); err != nil {
		t.Fatal(err)
	}
	if oneResp.Truncated || oneResp.Logs != "web-1 | short log\n" {
		t.Fatalf("oneResp=%+v", oneResp)
	}

	// 3. Invalid service name fails closed.
	badPayload, _ := json.Marshal(map[string]any{"action": "logs", "app_id": "stack", "service": "--follow"})
	if _, err := controller.Call(context.Background(), "generation-1", pluginCallComposeName, badPayload); !errors.Is(err, ErrUnknownService) {
		t.Fatalf("invalid service err=%v want ErrUnknownService", err)
	}

	// 4. Single huge UTF-8 line without internal newlines still preserves valid UTF-8 tail.
	hugeUTF8 := []byte(strings.Repeat("日志", maxComposeLogBytes/2) + "\n")
	trimmed, wasTrimmed := truncateComposeLogsTail(hugeUTF8, maxComposeLogBytes)
	if !wasTrimmed || len(trimmed) == 0 || len(trimmed) > maxComposeLogBytes || !strings.HasSuffix(trimmed, "日志\n") {
		t.Fatalf("hugeUTF8 trim: trimmed=%v len=%d", wasTrimmed, len(trimmed))
	}
}

func TestParseSystemDfAndPreviewDiskCleanupAllFourCategories(t *testing.T) {
	t.Parallel()
	runner := CommandRunnerFunc(func(_ context.Context, _ string, _ string, args ...string) ([]byte, error) {
		if strings.Join(args, " ") != "system df" {
			t.Fatalf("unexpected command: %v", args)
		}
		return []byte(strings.Join([]string{
			"TYPE            TOTAL     ACTIVE    SIZE      RECLAIMABLE",
			"Images          5         2         1.25GB    0B (0%)",
			"Containers      3         2         42.1MB    12.5MB (29%)",
			"Local Volumes   4         2         680MB     120MB (17%)",
			"Build Cache     12        0         3.4GB     0B",
		}, "\n") + "\n"), nil
	})
	controller := newCallController(t, t.TempDir(), runner, nil)
	payload, _ := json.Marshal(map[string]any{"action": "preview", "agent_id": "agent-1"})
	raw, err := controller.Call(context.Background(), "generation-1", pluginCallImageName, payload)
	if err != nil {
		t.Fatalf("preview err=%v", err)
	}
	var report DiskCleanupReport
	if err := json.Unmarshal(raw, &report); err != nil {
		t.Fatal(err)
	}
	// Containers/Local Volumes reclaimable must not mark safe cleanup non-empty when images and build cache have 0B reclaimable.
	if !report.Preview || !report.Empty || report.Usage == nil {
		t.Fatalf("report=%+v", report)
	}
	if report.Usage.Images == nil || report.Usage.Images.Total != 5 || report.Usage.Images.Active != 2 || report.Usage.Images.Size != "1.25GB" || report.Usage.Images.Reclaimable != "0B (0%)" {
		t.Fatalf("images usage=%+v", report.Usage.Images)
	}
	if report.Usage.Containers == nil || report.Usage.Containers.Total != 3 || report.Usage.Containers.Active != 2 || report.Usage.Containers.Size != "42.1MB" || report.Usage.Containers.Reclaimable != "12.5MB (29%)" {
		t.Fatalf("containers usage=%+v", report.Usage.Containers)
	}
	if report.Usage.LocalVolumes == nil || report.Usage.LocalVolumes.Total != 4 || report.Usage.LocalVolumes.Active != 2 || report.Usage.LocalVolumes.Size != "680MB" || report.Usage.LocalVolumes.Reclaimable != "120MB (17%)" {
		t.Fatalf("local volumes usage=%+v", report.Usage.LocalVolumes)
	}
	if report.Usage.BuildCache == nil || report.Usage.BuildCache.Total != 12 || report.Usage.BuildCache.Active != 0 || report.Usage.BuildCache.Size != "3.4GB" || report.Usage.BuildCache.Reclaimable != "0B" {
		t.Fatalf("build cache usage=%+v", report.Usage.BuildCache)
	}
}

func TestControllerCallServiceMutationInvalidatesAgentPSAndStatsCaches(t *testing.T) {
	t.Parallel()
	var psCalls, statsCalls atomic.Int32
	runner := CommandRunnerFunc(func(_ context.Context, _ string, _ string, args ...string) ([]byte, error) {
		cmd := strings.Join(args, " ")
		switch cmd {
		case "ps --all --format {{json .}}":
			psCalls.Add(1)
			return []byte(`{"ID":"0123456789abcdef","Names":"demo-web-1","State":"running","Status":"Up 2m","Labels":"com.docker.compose.project=demo,com.docker.compose.service=web"}` + "\n"), nil
		case "stats --no-stream --no-trunc --format {{json .}}":
			statsCalls.Add(1)
			return []byte(`{"ID":"0123456789abcdef","Name":"demo-web-1","CPUPerc":"1.00%","MemUsage":"32MiB / 1GiB","MemPerc":"3.12%","NetIO":"1kB / 1kB","BlockIO":"0B / 0B","PIDs":"4"}` + "\n"), nil
		case "compose restart web":
			return []byte("Container demo-web-1 Restarted\n"), nil
		default:
			t.Fatalf("unexpected command: %q", cmd)
			return nil, nil
		}
	})
	ctrl := newCallController(t, t.TempDir(), runner, nil)
	ctrl.agentDockerPSCacheTTL = 5 * time.Second
	ctrl.setAgentAuxCacheTTLs(5*time.Second, 10*time.Second, 10*time.Minute)

	statsPayload, _ := json.Marshal(map[string]any{
		"action":   "stats-batch",
		"agent_id": "agent-1",
		"apps":     []map[string]any{{"app_id": "demo", "services": []string{"web"}}},
	})
	if _, err := ctrl.Call(context.Background(), "gen-1", pluginCallComposeName, statsPayload); err != nil {
		t.Fatalf("first stats-batch: %v", err)
	}
	if _, err := ctrl.Call(context.Background(), "gen-1", pluginCallComposeName, statsPayload); err != nil {
		t.Fatalf("cached stats-batch: %v", err)
	}
	if psCalls.Load() != 1 || statsCalls.Load() != 1 {
		t.Fatalf("expected 1 ps + 1 stats before mutation, got ps=%d stats=%d", psCalls.Load(), statsCalls.Load())
	}

	restartPayload, _ := json.Marshal(map[string]any{
		"action":  "service-restart",
		"app_id":  "demo",
		"service": "web",
	})
	if _, err := ctrl.Call(context.Background(), "gen-1", pluginCallComposeName, restartPayload); err != nil {
		t.Fatalf("service-restart: %v", err)
	}
	if _, err := ctrl.Call(context.Background(), "gen-1", pluginCallComposeName, statsPayload); err != nil {
		t.Fatalf("post-restart stats-batch: %v", err)
	}
	if psCalls.Load() != 2 || statsCalls.Load() != 2 {
		t.Fatalf("expected service-restart to invalidate both ps & stats caches, got ps=%d stats=%d", psCalls.Load(), statsCalls.Load())
	}
}
