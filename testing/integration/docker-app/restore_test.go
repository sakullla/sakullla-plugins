package dockerapp_test

import (
	"archive/tar"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	pluginsdk "github.com/sakullla/nginx-reverse-emby/plugin-sdk/go"
	dockerapp "github.com/sakullla/sakullla-plugins/plugins/docker-app"
)

// The restore/delete pipelines drive the Agent execution face through the
// plugin.call wire names exercised here: backup-s3 download/test/delete,
// backup-restore (S3-only), volume restore, compose apply/start, and
// backup-pack discard (temporary local artifact cleanup). Heavy artifact bytes
// never cross the plugin.call wire.

const restoreWireCompose = `services:
  app:
    image: example/app:1
    volumes:
      - appdata:/var/lib/app
      - ./data:/data
`

func restoreWireVolumeTar(t *testing.T) []byte {
	t.Helper()
	var buffer bytes.Buffer
	writer := tar.NewWriter(&buffer)
	if err := writer.WriteHeader(&tar.Header{Name: "db.bin", Mode: 0o644, Size: int64(len("volume-db"))}); err != nil {
		t.Fatal(err)
	}
	if _, err := writer.Write([]byte("volume-db")); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	return buffer.Bytes()
}

// buildRestoreWireArtifact packs one real artifact with the T2 library and
// returns its file name and bytes.
func buildRestoreWireArtifact(t *testing.T) (string, []byte, []byte) {
	t.Helper()
	source := t.TempDir()
	workdir := filepath.Join(source, "media")
	if err := os.MkdirAll(filepath.Join(workdir, "data"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(workdir, "notes.txt"), []byte("workspace-note"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(workdir, "data", "db.txt"), []byte("bind-db"), 0o644); err != nil {
		t.Fatal(err)
	}
	volumeTar := restoreWireVolumeTar(t)
	destDir := filepath.Join(workdir, "backups")
	if err := os.MkdirAll(destDir, 0o755); err != nil {
		t.Fatal(err)
	}
	info, err := dockerapp.CreateBackupArtifact(destDir, dockerapp.BackupSource{
		AppID: "media", Compose: restoreWireCompose, Workdir: workdir,
		Volumes:   []dockerapp.BackupVolumeSource{{Name: "vol-appdata", Tar: bytes.NewReader(volumeTar)}},
		CreatedAt: time.Date(2026, 10, 22, 8, 9, 10, 0, time.UTC),
	})
	if err != nil {
		t.Fatal(err)
	}
	content, err := os.ReadFile(info.Path)
	if err != nil {
		t.Fatal(err)
	}
	return filepath.Base(info.Path), content, volumeTar
}

func restoreWirePluginCall(t *testing.T, controller *dockerapp.Controller, name string, payload map[string]any) ([]byte, error) {
	t.Helper()
	raw, err := json.Marshal(payload)
	if err != nil {
		t.Fatal(err)
	}
	return controller.Call(context.Background(), "generation-1", name, raw)
}

func TestRestorePipelineDispatchesWireFaceAndRebuildsWorkspace(t *testing.T) {
	root := t.TempDir()
	name, artifact, volumeTar := buildRestoreWireArtifact(t)
	var commands []string
	controller, err := dockerapp.NewController(dockerapp.ControllerConfig{
		PackageDigest: "package", ArtifactDigest: "artifact",
		UIWorkDirRoot: root,
		CommandRunner: dockerapp.CommandRunnerFunc(func(_ context.Context, dir, command string, args ...string) ([]byte, error) {
			if command != "docker" {
				t.Fatalf("command = %s", command)
			}
			joined := strings.Join(args, " ")
			commands = append(commands, joined)
			switch {
			case joined == "volume restore appdata":
				staged := filepath.Join(root, "media", filepath.FromSlash(pluginsdk.DockerVolumeStagingDir), "appdata.tar")
				stagedContent, readErr := os.ReadFile(staged)
				if readErr != nil || !bytes.Equal(stagedContent, volumeTar) {
					t.Fatalf("staged volume archive mismatch: err = %v", readErr)
				}
				if dir != filepath.Join(root, "media") {
					t.Fatalf("volume restore dir = %s", dir)
				}
				return []byte("ok"), nil
			case joined == "compose up -d":
				executed, readErr := os.ReadFile(filepath.Join(dir, dockerapp.ComposeFileName))
				if readErr != nil || string(executed) != restoreWireCompose {
					t.Fatalf("executed compose = %q err = %v", executed, readErr)
				}
				return []byte("ok"), nil
			default:
				// The compose apply path also probes the engine; a plain ok
				// keeps those auxiliary probes harmless.
				return []byte("ok"), nil
			}
		}),
	})
	if err != nil {
		t.Fatal(err)
	}

	// The S3 retrieval wire fails closed without a configured destination.
	_, err = restoreWirePluginCall(t, controller, "backup-s3", map[string]any{
		"action": "download", "agent_id": "agent-1", "app_id": "media",
		"object": name, "path": "backups/" + name, "sha256": "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef",
	})
	if err == nil || err.Error() != "backup-s3 download failed: destination is not configured" {
		t.Fatalf("download gate err = %v", err)
	}

	// A successful download lands the artifact in the target workspace.
	if err := os.MkdirAll(filepath.Join(root, "media", "backups"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "media", "backups", name), artifact, 0o600); err != nil {
		t.Fatal(err)
	}

	// Verification reads the manifest and the compose document back.
	reader, err := dockerapp.OpenBackupArtifact(filepath.Join(root, "media", "backups", name))
	if err != nil {
		t.Fatal(err)
	}
	if reader.Manifest().AppID != "media" {
		t.Fatalf("manifest app = %q", reader.Manifest().AppID)
	}
	compose, err := reader.ReadCompose()
	if err != nil || compose != restoreWireCompose {
		t.Fatalf("artifact compose = %q err = %v", compose, err)
	}

	// Workspace rebuild plus workspace-member extraction (relative binds are
	// workspace members).
	if _, err := dockerapp.PrepareAppWorkspace(root, "media", compose); err != nil {
		t.Fatal(err)
	}
	if err := reader.ExtractWorkspace(filepath.Join(root, "media")); err != nil {
		t.Fatal(err)
	}

	// The named volume member is staged for the proxy restore operation and
	// restored through the volume wire name.
	staged := filepath.Join(root, "media", filepath.FromSlash(pluginsdk.DockerVolumeStagingDir), "appdata.tar")
	if err := os.MkdirAll(filepath.Dir(staged), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(staged, volumeTar, 0o600); err != nil {
		t.Fatal(err)
	}
	raw, err := restoreWirePluginCall(t, controller, "volume", map[string]any{
		"action": "restore", "agent_id": "agent-1", "app_id": "media", "volume": "appdata:/var/lib/app",
	})
	if err != nil {
		t.Fatal(err)
	}
	var volumeResult struct {
		Accepted bool `json:"accepted"`
	}
	if err := json.Unmarshal(raw, &volumeResult); err != nil || !volumeResult.Accepted {
		t.Fatalf("volume restore result = %s err = %v", raw, err)
	}

	// Adoption and start run through the compose wire face.
	if _, err := restoreWirePluginCall(t, controller, "compose", map[string]any{
		"action": "apply", "agent_id": "agent-1", "app_id": "media", "compose": compose,
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := restoreWirePluginCall(t, controller, "compose", map[string]any{
		"action": "start", "agent_id": "agent-1", "app_id": "media",
	}); err != nil {
		t.Fatal(err)
	}

	// The restored app runs with the backed-up data.
	if notes, readErr := os.ReadFile(filepath.Join(root, "media", "notes.txt")); readErr != nil || string(notes) != "workspace-note" {
		t.Fatalf("restored notes = %q err = %v", notes, readErr)
	}
	if bind, readErr := os.ReadFile(filepath.Join(root, "media", "data", "db.txt")); readErr != nil || string(bind) != "bind-db" {
		t.Fatalf("restored bind data = %q err = %v", bind, readErr)
	}
	joined := strings.Join(commands, " | ")
	if !strings.Contains(joined, "volume restore appdata") {
		t.Fatalf("wire commands = %q", joined)
	}
	if occurrences := strings.Count(joined, "compose up -d"); occurrences != 2 {
		t.Fatalf("compose up dispatched %d times: %q", occurrences, joined)
	}
	// The volume restore must precede the started application.
	if strings.Index(joined, "volume restore appdata") > strings.LastIndex(joined, "compose up -d") {
		t.Fatalf("volume restore ran after start: %q", joined)
	}
}

func TestBackupDeleteDispatchesDiscardWireAndS3DeleteGate(t *testing.T) {
	root := t.TempDir()
	name, artifact, _ := buildRestoreWireArtifact(t)
	artifactDir := filepath.Join(root, "media", "backups")
	if err := os.MkdirAll(artifactDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(artifactDir, name), artifact, 0o600); err != nil {
		t.Fatal(err)
	}
	controller, err := dockerapp.NewController(dockerapp.ControllerConfig{
		PackageDigest: "package", ArtifactDigest: "artifact",
		UIWorkDirRoot: root,
		CommandRunner: dockerapp.CommandRunnerFunc(func(context.Context, string, string, ...string) ([]byte, error) {
			t.Fatal("backup deletion must not run docker commands")
			return nil, nil
		}),
	})
	if err != nil {
		t.Fatal(err)
	}

	// Temporary local workspace artifacts can be discarded via backup-pack discard.
	if _, err := restoreWirePluginCall(t, controller, "backup-pack", map[string]any{
		"action": "discard", "agent_id": "agent-1", "app_id": "media", "path": "backups/" + name,
	}); err != nil {
		t.Fatal(err)
	}
	if _, statErr := os.Stat(filepath.Join(artifactDir, name)); !errors.Is(statErr, os.ErrNotExist) {
		t.Fatalf("artifact still present: %v", statErr)
	}

	// The S3 deletion wire fails closed without a configured destination and does not require app_id.
	_, err = restoreWirePluginCall(t, controller, "backup-s3", map[string]any{
		"action": "delete", "agent_id": "agent-1", "object": name,
	})
	if err == nil || err.Error() != "backup-s3 delete failed: destination is not configured" {
		t.Fatalf("delete gate err = %v", err)
	}
}

type integrationScopedSecretSource struct {
	material []byte
}

func (source integrationScopedSecretSource) ScopedSecret(_ context.Context, request pluginsdk.ScopedSecretRequest) (pluginsdk.ScopedSecretResponse, error) {
	material, err := pluginsdk.NewManagedSecretMaterial(source.material)
	if err != nil {
		return pluginsdk.ScopedSecretResponse{}, err
	}
	return pluginsdk.ScopedSecretResponse{Reference: request.Reference, Material: material}, nil
}

// TestBackupRestoreWireRebuildsWorkspaceOverS3AndRejectsLegacyNode drives the
// full S3-only agent-face backup-restore wire against a local http:// S3 test
// server, verifying workspace rebuild, volume restore, temporary artifact
// cleanup, and explicit rejection of legacy node-backup sources and probes.
func TestBackupRestoreWireRebuildsWorkspaceOverS3AndRejectsLegacyNode(t *testing.T) {
	root := t.TempDir()
	name, artifact, volumeTar := buildRestoreWireArtifact(t)
	objectKey := "docker-app/" + name

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		trimmed := strings.TrimPrefix(r.URL.Path, "/")
		_, obj, _ := strings.Cut(trimmed, "/")
		if obj == "" {
			if r.Method == http.MethodHead {
				w.WriteHeader(http.StatusOK)
				return
			}
			w.Header().Set("Content-Type", "application/xml")
			_, _ = w.Write([]byte(`<?xml version="1.0" encoding="UTF-8"?><LocationConstraint xmlns="http://s3.amazonaws.com/doc/2006-03-01/">us-east-1</LocationConstraint>`))
			return
		}
		if r.Method == http.MethodGet && obj == objectKey {
			w.Header().Set("Content-Type", "application/octet-stream")
			w.Header().Set("ETag", `"etag"`)
			w.Header().Set("Last-Modified", "Fri, 02 Jan 2026 03:04:05 GMT")
			w.Header().Set("Content-Length", strconv.Itoa(len(artifact)))
			_, _ = w.Write(artifact)
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	defer server.Close()

	var commands []string
	secretSource := integrationScopedSecretSource{
		material: []byte(`{"access_key_id":"int-access-key","secret_access_key":"int-secret-key"}`),
	}
	controller, err := dockerapp.NewController(dockerapp.ControllerConfig{
		PackageDigest: "package", ArtifactDigest: "artifact",
		UIWorkDirRoot: root,
		BackupSecrets: secretSource,
		CommandRunner: dockerapp.CommandRunnerFunc(func(_ context.Context, _ string, command string, args ...string) ([]byte, error) {
			if command != "docker" {
				t.Fatalf("command = %s", command)
			}
			joined := strings.Join(args, " ")
			commands = append(commands, joined)
			if joined == "volume restore appdata" {
				staged := filepath.Join(root, "media", filepath.FromSlash(pluginsdk.DockerVolumeStagingDir), "appdata.tar")
				stagedContent, readErr := os.ReadFile(staged)
				if readErr != nil || !bytes.Equal(stagedContent, volumeTar) {
					t.Fatalf("staged volume archive mismatch: err = %v", readErr)
				}
			}
			return []byte("ok"), nil
		}),
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := controller.Handshake(context.Background(), handshake(requiredGrants())); err != nil {
		t.Fatal(err)
	}
	if response := controller.Prepare(context.Background(), pluginsdk.LifecycleRequest{
		Generation: "generation-1", Config: []byte(`{"apps":[]}`),
	}); response.Error != nil {
		t.Fatal(response.Error)
	}

	credRef := `{"instance_id":"instance-a","id":"backup-s3-lan","version":"version-00000000000000001","scope":"docker-app-backup"}`
	digest := sha256.Sum256(artifact)
	digestHex := hex.EncodeToString(digest[:])

	// Repository-level connection test works over http:// without app_id.
	testRaw, err := restoreWirePluginCall(t, controller, "backup-s3", map[string]any{
		"action": "test", "agent_id": "agent-1",
		"endpoint": server.URL, "region": "us-east-1", "bucket": "backups", "prefix": "docker-app",
		"credentials_secret": credRef,
	})
	if err != nil || !strings.Contains(string(testRaw), `"ok":true`) {
		t.Fatalf("http test failed: raw=%s err=%v", testRaw, err)
	}

	// Legacy node source and probe action are explicitly rejected.
	if _, err := restoreWirePluginCall(t, controller, "backup-restore", map[string]any{
		"action": "restore", "agent_id": "agent-1", "app_id": "media",
		"source": "node", "path": "backups/" + name, "sha256": digestHex, "size": len(artifact),
	}); err == nil {
		t.Fatal("legacy node source was accepted by backup-restore")
	}
	if _, err := restoreWirePluginCall(t, controller, "backup-restore", map[string]any{
		"action": "probe", "agent_id": "agent-1", "app_id": "media",
		"source": "s3", "path": "backups/" + name, "sha256": digestHex, "size": len(artifact),
	}); err == nil {
		t.Fatal("legacy probe action was accepted by backup-restore")
	}

	// S3 restore downloads over http://, verifies digest, rebuilds workspace & volume, and removes temporary .tar.zst.
	raw, err := restoreWirePluginCall(t, controller, "backup-restore", map[string]any{
		"action": "restore", "agent_id": "agent-1", "app_id": "media",
		"source": "s3", "path": "backups/" + name,
		"endpoint": server.URL, "region": "us-east-1", "bucket": "backups", "prefix": "docker-app",
		"credentials_secret": credRef, "object": name, "object_key": objectKey,
		"sha256": digestHex, "size": len(artifact),
	})
	if err != nil {
		t.Fatal(err)
	}
	var result struct {
		Accepted bool   `json:"accepted"`
		Compose  string `json:"compose"`
		SHA256   string `json:"sha256"`
		Size     int64  `json:"size"`
	}
	if err := json.Unmarshal(raw, &result); err != nil || !result.Accepted {
		t.Fatalf("restore result = %s err = %v", raw, err)
	}
	if result.Compose != restoreWireCompose || result.SHA256 != digestHex || result.Size != int64(len(artifact)) {
		t.Fatalf("restore result = %#v", result)
	}
	if notes, readErr := os.ReadFile(filepath.Join(root, "media", "notes.txt")); readErr != nil || string(notes) != "workspace-note" {
		t.Fatalf("restored notes = %q err = %v", notes, readErr)
	}
	if bind, readErr := os.ReadFile(filepath.Join(root, "media", "data", "db.txt")); readErr != nil || string(bind) != "bind-db" {
		t.Fatalf("restored bind data = %q err = %v", bind, readErr)
	}
	if !strings.Contains(strings.Join(commands, " | "), "volume restore appdata") {
		t.Fatalf("wire commands = %v", commands)
	}
	// Temporary downloaded .tar.zst was removed after restore succeeded.
	if _, statErr := os.Stat(filepath.Join(root, "media", "backups", name)); !errors.Is(statErr, os.ErrNotExist) {
		t.Fatalf("temporary downloaded artifact still present: %v", statErr)
	}

	// A checksum mismatch fails closed during S3 retrieval.
	other := sha256.Sum256([]byte("not the artifact"))
	_, err = restoreWirePluginCall(t, controller, "backup-restore", map[string]any{
		"action": "restore", "agent_id": "agent-1", "app_id": "media",
		"source": "s3", "path": "backups/" + name,
		"endpoint": server.URL, "region": "us-east-1", "bucket": "backups", "prefix": "docker-app",
		"credentials_secret": credRef, "object": name, "object_key": objectKey,
		"sha256": hex.EncodeToString(other[:]), "size": len(artifact),
	})
	if err == nil || !strings.Contains(err.Error(), "object checksum mismatch") {
		t.Fatalf("checksum gate err = %v", err)
	}
}
