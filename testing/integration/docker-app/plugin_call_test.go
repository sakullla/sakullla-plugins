package dockerapp_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	pluginsdk "github.com/sakullla/nginx-reverse-emby/plugin-sdk/go"
	dockerapp "github.com/sakullla/sakullla-plugins/plugins/docker-app"
)

func TestExecutionFaceCallComposeApplyWritesWorkspace(t *testing.T) {
	root := t.TempDir()
	compose := "services:\n  web:\n    image: nginx:1.27\n    environment:\n      APP_MODE: production\n    volumes:\n      - ./data:/data\n"
	environment := "DATABASE_PASSWORD=fixture-value\n"
	controller, err := dockerapp.NewController(dockerapp.ControllerConfig{
		PackageDigest: "package", ArtifactDigest: "artifact",
		UIWorkDirRoot: root,
		CommandRunner: dockerapp.CommandRunnerFunc(func(_ context.Context, dir, name string, args ...string) ([]byte, error) {
			if name != "docker" || len(args) != 3 || args[0] != "compose" || args[1] != "up" || args[2] != "-d" {
				t.Fatalf("command=%s %v", name, args)
			}
			if value, readErr := os.ReadFile(filepath.Join(dir, dockerapp.ComposeFileName)); readErr != nil || string(value) != compose {
				t.Fatalf("executed compose=%q err=%v", value, readErr)
			}
			if value, readErr := os.ReadFile(filepath.Join(dir, ".env")); readErr != nil || string(value) != environment {
				t.Fatalf("executed env=%q err=%v", value, readErr)
			}
			return []byte("ok"), nil
		}),
	})
	if err != nil {
		t.Fatal(err)
	}
	payload, err := json.Marshal(map[string]any{
		"action": "apply", "app_id": "media",
		"compose": compose, "env": environment,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := controller.Call(context.Background(), "generation-1", "compose", payload); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, "media", dockerapp.ComposeFileName)); err != nil {
		t.Fatalf("execution-face compose file: %v", err)
	}
	if info, err := os.Stat(filepath.Join(root, "media", ".env")); err != nil || runtime.GOOS != "windows" && info.Mode().Perm() != 0o600 {
		t.Fatalf("execution-face env mode=%v err=%v", info, err)
	}
	if info, err := os.Stat(filepath.Join(root, "media", "data")); err != nil || !info.IsDir() {
		t.Fatalf("execution-face relative bind: %#v err=%v", info, err)
	}
}

func TestMissingExecutionFaceOrOfflineAgentDeployFails(t *testing.T) {
	auditor := dockerapp.AuditorFunc(func(dockerapp.AuditRecord) {})
	spec := dockerapp.ComposeDeploySpec{AppID: "media", Generation: "generation-1", Compose: "services:\n  web:\n    image: nginx:1.27\n"}
	if _, err := dockerapp.DeployComposeAppForAgent(context.Background(), nil, spec, dockerapp.AgentEngineReport{AgentID: "agent-1", Online: true, Installed: true, Version: "27.1.1"}, nil, auditor); !errors.Is(err, dockerapp.ErrTypedHandlesUnavailable) {
		t.Fatalf("missing execution face err=%v", err)
	}
	if _, err := dockerapp.DeployComposeAppForAgent(context.Background(), nil, spec, dockerapp.AgentEngineReport{AgentID: "agent-1", Online: false, Installed: true, Version: "27.1.1"}, dockerapp.AppApplyExecutorFunc(func(context.Context, dockerapp.App) error {
		t.Fatal("offline agent still applied")
		return nil
	}), auditor); !errors.Is(err, dockerapp.ErrAgentOffline) {
		t.Fatalf("offline deploy err=%v", err)
	}
}

func TestExecutionFaceEngineReportMissingDockerIsNotInstalled(t *testing.T) {
	controller, err := dockerapp.NewController(dockerapp.ControllerConfig{
		PackageDigest: "package", ArtifactDigest: "artifact",
		CommandRunner: dockerapp.CommandRunnerFunc(func(context.Context, string, string, ...string) ([]byte, error) {
			return nil, exec.ErrNotFound
		}),
	})
	if err != nil {
		t.Fatal(err)
	}
	payload, err := json.Marshal(map[string]any{"agent_id": "agent-1"})
	if err != nil {
		t.Fatal(err)
	}
	raw, err := controller.Call(context.Background(), "generation-1", "engine.report", payload)
	if err != nil {
		t.Fatal(err)
	}
	report, err := dockerapp.DecodeAgentEngineReport(raw)
	if err != nil || !report.Online || report.Installed || report.Version != "" {
		t.Fatalf("missing docker report=%#v err=%v", report, err)
	}
}

func TestExecutionFaceEngineReportTransientProbeIsUnavailable(t *testing.T) {
	controller, err := dockerapp.NewController(dockerapp.ControllerConfig{
		PackageDigest: "package", ArtifactDigest: "artifact",
		CommandRunner: dockerapp.CommandRunnerFunc(func(context.Context, string, string, ...string) ([]byte, error) {
			return nil, context.DeadlineExceeded
		}),
	})
	if err != nil {
		t.Fatal(err)
	}
	payload, err := json.Marshal(map[string]any{"agent_id": "agent-1"})
	if err != nil {
		t.Fatal(err)
	}
	raw, err := controller.Call(context.Background(), "generation-1", "engine.report", payload)
	if !errors.Is(err, dockerapp.ErrTypedHandlesUnavailable) {
		t.Fatalf("transient probe err=%v raw=%s", err, raw)
	}
}

func TestExecutionFaceCallVolumeArchiveNamedVolumeRunsProxyOperation(t *testing.T) {
	root := t.TempDir()
	var proxyArgv []string
	controller, err := dockerapp.NewController(dockerapp.ControllerConfig{
		PackageDigest: "package", ArtifactDigest: "artifact",
		UIWorkDirRoot: root,
		CommandRunner: dockerapp.CommandRunnerFunc(func(_ context.Context, dir, name string, args ...string) ([]byte, error) {
			proxyArgv = args
			if name != "docker" || dir != filepath.Join(root, "media") {
				t.Fatalf("command=%s dir=%s args=%v", name, dir, args)
			}
			if len(args) != 3 || args[0] != "volume" || args[1] != "archive" || args[2] != "appdata" {
				t.Fatalf("proxy argv=%v want volume archive appdata", args)
			}
			staged := filepath.Join(root, "media", filepath.FromSlash(pluginsdk.DockerVolumeStagingDir), "appdata.tar")
			if err := os.MkdirAll(filepath.Dir(staged), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(staged, []byte("tar-fixture"), 0o600); err != nil {
				t.Fatal(err)
			}
			return []byte("ok"), nil
		}),
	})
	if err != nil {
		t.Fatal(err)
	}
	payload, err := json.Marshal(map[string]any{
		"action": "archive", "agent_id": "agent-1", "app_id": "media", "volume": "appdata:/var/lib/app",
	})
	if err != nil {
		t.Fatal(err)
	}
	raw, err := controller.Call(context.Background(), "generation-1", "volume", payload)
	if err != nil {
		t.Fatal(err)
	}
	var result struct {
		Accepted    bool   `json:"accepted"`
		ArchivePath string `json:"archive_path"`
	}
	if err := json.Unmarshal(raw, &result); err != nil {
		t.Fatal(err)
	}
	if !result.Accepted || result.ArchivePath != path.Join("media", pluginsdk.DockerVolumeStagingDir, "appdata.tar") {
		t.Fatalf("archive result=%s", raw)
	}
	if strings.Join(proxyArgv, " ") != "volume archive appdata" {
		t.Fatalf("proxy argv=%v", proxyArgv)
	}
}

func TestExecutionFaceCallVolumeHostBindNeverReachesProxy(t *testing.T) {
	root := t.TempDir()
	controller, err := dockerapp.NewController(dockerapp.ControllerConfig{
		PackageDigest: "package", ArtifactDigest: "artifact",
		UIWorkDirRoot: root,
		CommandRunner: dockerapp.CommandRunnerFunc(func(context.Context, string, string, ...string) ([]byte, error) {
			t.Fatal("host bind reached the command surface")
			return nil, nil
		}),
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, action := range []string{"archive", "restore"} {
		payload, err := json.Marshal(map[string]any{
			"action": action, "agent_id": "agent-1", "app_id": "media", "volume": "/srv/appdata:/data",
		})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := controller.Call(context.Background(), "generation-1", "volume", payload); err == nil ||
			!strings.Contains(err.Error(), "host bind is not operable") {
			t.Fatalf("action %s host bind err=%v", action, err)
		}
	}
	if _, err := os.Stat(filepath.Join(root, "media")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("host bind call touched the app workspace: %v", err)
	}
}

func TestExecutionFaceCallVolumeRelativeBindArchiveAndRestore(t *testing.T) {
	root := t.TempDir()
	bindDir := filepath.Join(root, "media", "data")
	if err := os.MkdirAll(filepath.Join(bindDir, "sub"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(bindDir, "sub", "db.txt"), []byte("fixture-data"), 0o644); err != nil {
		t.Fatal(err)
	}
	controller, err := dockerapp.NewController(dockerapp.ControllerConfig{
		PackageDigest: "package", ArtifactDigest: "artifact",
		UIWorkDirRoot: root,
		CommandRunner: dockerapp.CommandRunnerFunc(func(context.Context, string, string, ...string) ([]byte, error) {
			t.Fatal("relative bind archive must not run docker commands")
			return nil, nil
		}),
	})
	if err != nil {
		t.Fatal(err)
	}
	archivePayload, err := json.Marshal(map[string]any{
		"action": "archive", "agent_id": "agent-1", "app_id": "media", "volume": "./data:/data",
	})
	if err != nil {
		t.Fatal(err)
	}
	raw, err := controller.Call(context.Background(), "generation-1", "volume", archivePayload)
	if err != nil {
		t.Fatal(err)
	}
	var result struct {
		Accepted    bool   `json:"accepted"`
		ArchivePath string `json:"archive_path"`
	}
	if err := json.Unmarshal(raw, &result); err != nil {
		t.Fatal(err)
	}
	if !result.Accepted || result.ArchivePath != path.Join("media", pluginsdk.DockerVolumeStagingDir, "data.tar") {
		t.Fatalf("archive result=%s", raw)
	}
	if _, err := os.Stat(filepath.Join(root, "media", filepath.FromSlash(pluginsdk.DockerVolumeStagingDir), "data.tar")); err != nil {
		t.Fatalf("staged archive: %v", err)
	}

	if err := os.RemoveAll(bindDir); err != nil {
		t.Fatal(err)
	}
	restorePayload, err := json.Marshal(map[string]any{
		"action": "restore", "agent_id": "agent-1", "app_id": "media", "volume": "./data:/data",
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := controller.Call(context.Background(), "generation-1", "volume", restorePayload); err != nil {
		t.Fatal(err)
	}
	if value, err := os.ReadFile(filepath.Join(bindDir, "sub", "db.txt")); err != nil || string(value) != "fixture-data" {
		t.Fatalf("restored file=%q err=%v", value, err)
	}
}

func TestExecutionFaceCallFilesRedesignProtocolRoundTrip(t *testing.T) {
	root := t.TempDir()
	controller, err := dockerapp.NewController(dockerapp.ControllerConfig{
		PackageDigest: "package", ArtifactDigest: "artifact",
		UIWorkDirRoot: root,
		CommandRunner: dockerapp.CommandRunnerFunc(func(context.Context, string, string, ...string) ([]byte, error) {
			t.Fatal("files execution must not invoke docker CLI")
			return nil, nil
		}),
	})
	if err != nil {
		t.Fatal(err)
	}
	call := func(body map[string]any) ([]byte, error) {
		body["app_id"] = "media"
		raw, marshalErr := json.Marshal(body)
		if marshalErr != nil {
			t.Fatal(marshalErr)
		}
		return controller.Call(context.Background(), "generation-1", "files", raw)
	}

	workdir := filepath.Join(root, "media")
	for _, dir := range []string{"backups", "backup-staging", ".nre-used-images", ".nre-published-images", "Zeta", "alpha"} {
		if err := os.MkdirAll(filepath.Join(workdir, dir), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(workdir, "readme.txt"), []byte("hello"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(workdir, ".nre-files-leftover"), []byte("tmp"), 0o644); err != nil {
		t.Fatal(err)
	}

	// Directory-first sort + internal filtering + RFC3339 mod_time.
	listedRaw, err := call(map[string]any{"action": "list", "path": "."})
	if err != nil {
		t.Fatal(err)
	}
	var listed struct {
		Entries []struct {
			Name    string `json:"name"`
			Dir     bool   `json:"dir"`
			ModTime string `json:"mod_time"`
		} `json:"entries"`
	}
	if err := json.Unmarshal(listedRaw, &listed); err != nil {
		t.Fatal(err)
	}
	if len(listed.Entries) != 3 || listed.Entries[0].Name != "alpha" || !listed.Entries[0].Dir ||
		listed.Entries[1].Name != "Zeta" || !listed.Entries[1].Dir ||
		listed.Entries[2].Name != "readme.txt" || listed.Entries[2].Dir {
		t.Fatalf("listed entries = %+v", listed.Entries)
	}
	for _, entry := range listed.Entries {
		if _, err := time.Parse(time.RFC3339, entry.ModTime); err != nil {
			t.Fatalf("invalid mod_time %q: %v", entry.ModTime, err)
		}
	}

	// Rename & collision rejection.
	if _, err := call(map[string]any{"action": "rename", "path": "readme.txt", "target": "alpha/moved.txt"}); err != nil {
		t.Fatal(err)
	}
	if _, err := call(map[string]any{"action": "rename", "path": "alpha/moved.txt", "target": "../escape.txt"}); err == nil {
		t.Fatal("rename traversal succeeded")
	}

	// >1 MiB binary chunked upload + read-chunk round-trip SHA-256 parity.
	const total = (1 << 20) + (128 << 10) + 19
	payload := make([]byte, total)
	for i := range payload {
		payload[i] = byte((i*29 + 7) & 0xff)
	}
	payload[0] = 0x00
	payload[1] = 0xff
	wantSum := sha256.Sum256(payload)
	wantHex := hex.EncodeToString(wantSum[:])

	initRaw, err := call(map[string]any{"action": "upload-init", "path": "blobs/data.bin", "size": int64(total)})
	if err != nil {
		t.Fatal(err)
	}
	var initResp struct {
		UploadID  string `json:"upload_id"`
		ChunkSize int    `json:"chunk_size"`
	}
	if err := json.Unmarshal(initRaw, &initResp); err != nil {
		t.Fatal(err)
	}
	for offset := 0; offset < total; offset += initResp.ChunkSize {
		end := min(offset+initResp.ChunkSize, total)
		if _, err := call(map[string]any{
			"action":    "upload-chunk",
			"path":      "blobs/data.bin",
			"upload_id": initResp.UploadID,
			"offset":    int64(offset),
			"data":      base64.StdEncoding.EncodeToString(payload[offset:end]),
		}); err != nil {
			t.Fatalf("upload-chunk offset=%d err=%v", offset, err)
		}
	}
	if _, err := call(map[string]any{
		"action":    "upload-commit",
		"path":      "blobs/data.bin",
		"upload_id": initResp.UploadID,
		"size":      int64(total),
		"sha256":    wantHex,
	}); err != nil {
		t.Fatal(err)
	}

	// Read returns binary + too_large metadata without content.
	readRaw, err := call(map[string]any{"action": "read", "path": "blobs/data.bin"})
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
		t.Fatalf("read meta = %+v", readMeta)
	}

	// Read-chunk round-trip SHA-256 parity.
	var downloaded bytes.Buffer
	var offset int64
	for {
		chunkRaw, err := call(map[string]any{
			"action": "read-chunk", "path": "blobs/data.bin", "offset": offset, "limit": dockerapp.WorkspaceTransferChunkBytes,
		})
		if err != nil {
			t.Fatal(err)
		}
		var chunk struct {
			Data []byte `json:"data"`
			EOF  bool   `json:"eof"`
		}
		if err := json.Unmarshal(chunkRaw, &chunk); err != nil {
			t.Fatal(err)
		}
		downloaded.Write(chunk.Data)
		offset += int64(len(chunk.Data))
		if chunk.EOF {
			break
		}
	}
	if gotSum := sha256.Sum256(downloaded.Bytes()); gotSum != wantSum {
		t.Fatalf("round-trip SHA-256 mismatch: got %x want %x", gotSum, wantSum)
	}

	// >32 MiB upload-init rejected & abort cleans temp file.
	if _, err := call(map[string]any{"action": "upload-init", "path": "blobs/huge.bin", "size": int64(dockerapp.MaxWorkspaceBinaryBytes + 1)}); err == nil {
		t.Fatal("over-32mib upload-init succeeded")
	}
	abortInitRaw, err := call(map[string]any{"action": "upload-init", "path": "blobs/abort.bin", "size": int64(32)})
	if err != nil {
		t.Fatal(err)
	}
	var abortInit struct {
		UploadID string `json:"upload_id"`
	}
	if err := json.Unmarshal(abortInitRaw, &abortInit); err != nil {
		t.Fatal(err)
	}
	if _, err := call(map[string]any{"action": "upload-abort", "path": "blobs/abort.bin", "upload_id": abortInit.UploadID}); err != nil {
		t.Fatal(err)
	}
	entries, err := os.ReadDir(filepath.Join(workdir, "blobs"))
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), ".nre-upload-") {
			t.Fatalf("upload-abort left temp file %q", entry.Name())
		}
	}
}

func TestExecutionFaceCallComposeRuntimeStatusAndTruncatedAllServicesLogs(t *testing.T) {
	root := t.TempDir()
	line := "web-1 | " + strings.Repeat("x", 100) + "\n"
	bigLogs := strings.Repeat(line, 6000) + "db-1  | tail-ok\n"

	controller, err := dockerapp.NewController(dockerapp.ControllerConfig{
		PackageDigest: "package", ArtifactDigest: "artifact",
		UIWorkDirRoot: root,
		CommandRunner: dockerapp.CommandRunnerFunc(func(_ context.Context, _ string, name string, args ...string) ([]byte, error) {
			if name != "docker" {
				t.Fatalf("unexpected executable %q", name)
			}
			joined := strings.Join(args, " ")
			switch joined {
			case "compose ps --all --format=json web":
				return []byte(`{"Service":"web","State":"running","Health":"healthy","Status":"Up 10m (healthy)","ExitCode":0}`), nil
			case "compose ps --all --format=json db":
				return []byte(`{"Service":"db","State":"exited","Status":"Exited (137) 5s ago","ExitCode":137}`), nil
			case "compose logs --no-color":
				return []byte(bigLogs), nil
			default:
				t.Fatalf("unexpected docker argv: %v", args)
				return nil, nil
			}
		}),
	})
	if err != nil {
		t.Fatal(err)
	}

	rtPayload, err := json.Marshal(map[string]any{
		"action":   "runtime-status",
		"app_id":   "stack",
		"services": []string{"web", "db"},
	})
	if err != nil {
		t.Fatal(err)
	}
	rtRaw, err := controller.Call(context.Background(), "generation-1", "compose", rtPayload)
	if err != nil {
		t.Fatalf("runtime-status err=%v", err)
	}
	var obs dockerapp.AppRuntimeObservation
	if err := json.Unmarshal(rtRaw, &obs); err != nil {
		t.Fatal(err)
	}
	if len(obs.Services) != 2 || obs.Services[0].State != dockerapp.RuntimeStateRunning || obs.Services[0].Health != "healthy" ||
		obs.Services[1].State != dockerapp.RuntimeStateExited || obs.Services[1].ExitCode != 137 {
		t.Fatalf("runtime-status obs=%+v", obs)
	}

	logPayload, err := json.Marshal(map[string]any{
		"action":  "logs",
		"app_id":  "stack",
		"service": "",
	})
	if err != nil {
		t.Fatal(err)
	}
	logRaw, err := controller.Call(context.Background(), "generation-1", "compose", logPayload)
	if err != nil {
		t.Fatalf("all-services logs err=%v", err)
	}
	var snapshot dockerapp.LogSnapshot
	if err := json.Unmarshal(logRaw, &snapshot); err != nil {
		t.Fatal(err)
	}
	if !snapshot.Truncated || len(snapshot.Logs) > 512*1024 || !strings.HasSuffix(snapshot.Logs, "db-1  | tail-ok\n") {
		t.Fatalf("logs snapshot truncated=%v len=%d", snapshot.Truncated, len(snapshot.Logs))
	}
}
