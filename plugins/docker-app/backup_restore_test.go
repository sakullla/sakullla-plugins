package dockerapp

import (
	"archive/tar"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	pluginsdk "github.com/sakullla/nginx-reverse-emby/plugin-sdk/go"
)

const backupRestoreTestCompose = `services:
  app:
    image: example/app:1
    volumes:
      - appdata:/var/lib/app
      - ./data:/data
`

var backupRestoreTestTime = time.Date(2026, 10, 22, 8, 9, 10, 0, time.UTC)

type backupRestoreFixture struct {
	name      string
	content   []byte
	sha256    string
	size      int64
	volumeTar []byte
}

func buildRestoreVolumeTar(t *testing.T, files map[string]string) []byte {
	t.Helper()
	names := make([]string, 0, len(files))
	for name := range files {
		names = append(names, name)
	}
	sort.Strings(names)
	var buffer bytes.Buffer
	writer := tar.NewWriter(&buffer)
	for _, name := range names {
		if err := writer.WriteHeader(&tar.Header{Name: name, Mode: 0o644, Size: int64(len(files[name]))}); err != nil {
			t.Fatal(err)
		}
		if _, err := writer.Write([]byte(files[name])); err != nil {
			t.Fatal(err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	return buffer.Bytes()
}

func buildRestoreFixture(t *testing.T) backupRestoreFixture {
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
	volumeTar := buildRestoreVolumeTar(t, map[string]string{"db.bin": "volume-db"})
	if err := os.MkdirAll(filepath.Join(workdir, backupArtifactDir), 0o755); err != nil {
		t.Fatal(err)
	}
	info, err := CreateBackupArtifact(filepath.Join(workdir, backupArtifactDir), BackupSource{
		AppID: "media", Compose: backupRestoreTestCompose, Workdir: workdir,
		Volumes:   []BackupVolumeSource{{Name: "vol-appdata", Tar: bytes.NewReader(volumeTar)}},
		CreatedAt: backupRestoreTestTime,
	})
	if err != nil {
		t.Fatal(err)
	}
	content, err := os.ReadFile(info.Path)
	if err != nil {
		t.Fatal(err)
	}
	return backupRestoreFixture{
		name: filepath.Base(info.Path), content: content, sha256: info.SHA256,
		size: info.Size, volumeTar: volumeTar,
	}
}

func (fixture backupRestoreFixture) s3Record() BackupRecord {
	return BackupRecord{
		ID:            fixture.name,
		AppID:         "media",
		OriginAgentID: "agent-1",
		RepositoryID:  "primary",
		ObjectKey:     testBackupS3Prefix + "/" + fixture.name,
		Created:       "2026-10-22T08:09:10Z",
		SizeBytes:     fixture.size,
		SHA256:        fixture.sha256,
	}
}

// backupRestoreStub stands in for the Host transport, serving apps/backups
// state, engine.report readiness, S3 delete, compose apply/start, and driving
// the real Agent backup-restore execution face against stubS3Transport.
type backupRestoreStub struct {
	t    *testing.T
	mu   sync.Mutex
	root string
	apps []App

	records       backupStoreSnapshot
	storedApps    []App
	storedRecords backupStoreSnapshot
	appsPuts      int
	backupPuts    int
	failPutApps   error
	failPutBackup error

	agentOffline    map[string]bool
	agentNotReady   map[string]bool
	restorePayloads []map[string]any
	restoreBytes    []byte
	failRestore     error
	restoredVolTar  []byte
	deletePayloads  []map[string]any
	failDelete      error
	composePayloads []map[string]any
	failApply       error
	failStart       error
}

func (stub *backupRestoreStub) call(_ context.Context, call pluginsdk.HostRuntimeCall, target any) error {
	stub.mu.Lock()
	defer stub.mu.Unlock()
	stub.t.Helper()
	switch call.Operation {
	case "state.get":
		var request struct {
			Key string `json:"key"`
		}
		if err := json.Unmarshal(call.Payload, &request); err != nil {
			stub.t.Fatalf("state.get payload: %v", err)
		}
		switch request.Key {
		case pluginAppsStateKey:
			return copyHostResult(map[string]any{"found": true, "value": stub.apps}, target)
		case pluginBackupsStateKey:
			return copyHostResult(map[string]any{"found": len(stub.records.Records) > 0, "value": stub.records}, target)
		default:
			stub.t.Fatalf("unexpected state.get key %q", request.Key)
		}
	case "state.put":
		var request struct {
			Key   string          `json:"key"`
			Value json.RawMessage `json:"value"`
		}
		if err := json.Unmarshal(call.Payload, &request); err != nil {
			stub.t.Fatalf("state.put payload: %v", err)
		}
		switch request.Key {
		case pluginAppsStateKey:
			if stub.failPutApps != nil {
				return stub.failPutApps
			}
			if err := json.Unmarshal(request.Value, &stub.storedApps); err != nil {
				stub.t.Fatalf("state.put apps value: %v", err)
			}
			stub.apps = append([]App(nil), stub.storedApps...)
			stub.appsPuts++
			return copyHostResult(map[string]any{"stored": true}, target)
		case pluginBackupsStateKey:
			if stub.failPutBackup != nil {
				return stub.failPutBackup
			}
			if err := json.Unmarshal(request.Value, &stub.storedRecords); err != nil {
				stub.t.Fatalf("state.put backups value: %v", err)
			}
			stub.records = cloneBackupStoreSnapshot(stub.storedRecords)
			stub.backupPuts++
			return copyHostResult(map[string]any{"stored": true}, target)
		default:
			stub.t.Fatalf("unexpected state.put key %q", request.Key)
		}
	case pluginsdk.HostRuntimePluginCall:
		request := decodePluginCallRequest(stub.t, call)
		payload := decodePluginCallInner(stub.t, request)
		switch request.Name {
		case pluginCallEngineName:
			agentID, _ := payload["agent_id"].(string)
			online := !stub.agentOffline[agentID]
			installed := online && !stub.agentNotReady[agentID]
			return copyHostResult(map[string]any{
				"agent_id": agentID,
				"online":   online,
				"engine":   map[string]any{"installed": installed, "version": "27.0.0"},
			}, target)
		case pluginCallBackupS3Name:
			action, _ := payload["action"].(string)
			if action != backupS3ActionDelete {
				stub.t.Fatalf("backup-s3 action = %q", action)
			}
			stub.deletePayloads = append(stub.deletePayloads, payload)
			if stub.failDelete != nil {
				return stub.failDelete
			}
			return copyHostResult(map[string]any{"accepted": true}, target)
		case pluginCallBackupRestoreName:
			return stub.simulateAgentRestore(payload, target)
		case pluginCallComposeName:
			action, _ := payload["action"].(string)
			switch action {
			case "apply":
				stub.composePayloads = append(stub.composePayloads, payload)
				if stub.failApply != nil {
					return stub.failApply
				}
				return copyHostResult(map[string]any{"accepted": true}, target)
			case "start":
				stub.composePayloads = append(stub.composePayloads, payload)
				if stub.failStart != nil {
					return stub.failStart
				}
				return copyHostResult(map[string]any{"accepted": true}, target)
			default:
				stub.t.Fatalf("compose action = %q", action)
			}
		default:
			stub.t.Fatalf("unexpected plugin.call name %q", request.Name)
		}
	default:
		stub.t.Fatalf("unexpected host operation %q", call.Operation)
	}
	return nil
}

func (stub *backupRestoreStub) simulateAgentRestore(payload map[string]any, target any) error {
	stub.t.Helper()
	stub.restorePayloads = append(stub.restorePayloads, payload)
	if stub.failRestore != nil {
		return stub.failRestore
	}
	objectKey, _ := payload["object_key"].(string)
	s3Stub := &stubS3Transport{
		stored:      map[string][]byte{objectKey: append([]byte(nil), stub.restoreBytes...)},
		uploadParts: map[int][]byte{},
	}
	prevTransport := backupS3HTTPTransport
	backupS3HTTPTransport = s3Stub
	defer func() { backupS3HTTPTransport = prevTransport }()

	encoded, err := json.Marshal(payload)
	if err != nil {
		stub.t.Fatalf("agent payload: %v", err)
	}
	agent := newBackupS3Controller(stub.t, &fakeScopedSecretSource{material: []byte(testBackupS3Material)}, stub.root)
	stagedAppID, _ := payload["target_app_id"].(string)
	if strings.TrimSpace(stagedAppID) == "" {
		stagedAppID, _ = payload["app_id"].(string)
	}
	agent.commandRunner = CommandRunnerFunc(func(_ context.Context, _ string, _ string, args ...string) ([]byte, error) {
		if strings.Join(args, " ") == "volume restore appdata" {
			data, readErr := os.ReadFile(volumeStagedArchivePath(stub.root, stagedAppID, "appdata"))
			if readErr != nil {
				return nil, readErr
			}
			stub.restoredVolTar = data
		}
		return []byte("ok"), nil
	})
	result, agentErr := agent.callBackupRestore(context.Background(), encoded)
	if agentErr != nil {
		return agentErr
	}
	return copyHostResult(json.RawMessage(result), target)
}

func newBackupRestoreRuntime(t *testing.T, apps []App, records []BackupRecord) (string, *hostCapabilityRuntime, *backupRestoreStub) {
	t.Helper()
	root := t.TempDir()
	snapshot := emptyBackupStoreSnapshot()
	for _, record := range records {
		snapshot.Records[record.ID] = record
	}
	stub := &backupRestoreStub{t: t, root: root, apps: apps, records: snapshot}
	runtime := newHostCapabilityRuntime(hostCallFunc(stub.call))
	if runtime == nil {
		t.Fatal("runtime is nil")
	}
	return root, runtime, stub
}

func newRestoreCase(t *testing.T, apps []App) (string, backupRestoreFixture, *hostCapabilityRuntime, *backupRestoreStub) {
	t.Helper()
	fixture := buildRestoreFixture(t)
	root, runtime, stub := newBackupRestoreRuntime(t, apps, []BackupRecord{fixture.s3Record()})
	stub.restoreBytes = fixture.content
	return root, fixture, runtime, stub
}

func assertRestoredWorkspace(t *testing.T, root string, fixture backupRestoreFixture, stub *backupRestoreStub) {
	t.Helper()
	workdir := filepath.Join(root, "media")
	compose, err := os.ReadFile(filepath.Join(workdir, ComposeFileName))
	if err != nil || string(compose) != backupRestoreTestCompose {
		t.Fatalf("restored compose = %q err = %v", compose, err)
	}
	if notes, err := os.ReadFile(filepath.Join(workdir, "notes.txt")); err != nil || string(notes) != "workspace-note" {
		t.Fatalf("restored notes = %q err = %v", notes, err)
	}
	if bind, err := os.ReadFile(filepath.Join(workdir, "data", "db.txt")); err != nil || string(bind) != "bind-db" {
		t.Fatalf("restored bind member = %q err = %v", bind, err)
	}
	if !bytes.Equal(stub.restoredVolTar, fixture.volumeTar) {
		t.Fatalf("restored volume tar bytes mismatch: got %d bytes want %d", len(stub.restoredVolTar), len(fixture.volumeTar))
	}
	// Temporary downloaded .tar.zst and staging directory are cleaned up on success.
	if _, statErr := os.Stat(filepath.Join(workdir, backupArtifactDir, fixture.name)); !errors.Is(statErr, os.ErrNotExist) {
		t.Fatalf("temporary downloaded artifact still present: %v", statErr)
	}
	if _, statErr := os.Stat(filepath.Join(workdir, backupStagingDir)); !errors.Is(statErr, os.ErrNotExist) {
		t.Fatalf("staging dir still present: %v", statErr)
	}
}

func TestRestoreBackupDeletedAppOntoZeroAppNodeSucceedsWithoutConfirm(t *testing.T) {
	// Zero apps in cluster (app was deleted) and target node agent-2 has zero apps.
	root, fixture, runtime, stub := newRestoreCase(t, []App{})
	restored, err := runtime.RestoreBackup(context.Background(), fixture.name, "agent-2", "", "generation-live", backupRunTestSettings())
	if err != nil {
		t.Fatal(err)
	}
	if len(stub.restorePayloads) != 1 {
		t.Fatalf("restore payloads = %d", len(stub.restorePayloads))
	}
	restore := stub.restorePayloads[0]
	if restore["action"] != backupRestoreActionRestore || restore["agent_id"] != "agent-2" || restore["app_id"] != "media" {
		t.Fatalf("restore payload = %#v", restore)
	}
	if restore["object_key"] != testBackupS3Prefix+"/"+fixture.name || restore["region"] != "us-east-1" {
		t.Fatalf("restore S3 routing = %#v", restore)
	}
	if restore["sha256"] != fixture.sha256 || restore["size"] != float64(fixture.size) {
		t.Fatalf("restore checksum = %#v", restore)
	}
	assertRestoredWorkspace(t, root, fixture, stub)
	if len(stub.composePayloads) != 2 || stub.composePayloads[0]["action"] != "apply" || stub.composePayloads[1]["action"] != "start" {
		t.Fatalf("compose payloads = %#v", stub.composePayloads)
	}
	if restored.AgentID != "agent-2" || restored.ID != "media" || restored.Compose != backupRestoreTestCompose || restored.Generation != "generation-live" {
		t.Fatalf("restored app = %#v", restored)
	}
	if stub.appsPuts != 1 || len(stub.storedApps) != 1 || stub.storedApps[0].ID != "media" || stub.storedApps[0].AgentID != "agent-2" {
		t.Fatalf("stored apps = %#v puts = %d", stub.storedApps, stub.appsPuts)
	}
	if stub.backupPuts != 0 || len(stub.records.Records) != 1 {
		t.Fatalf("record mutated: puts = %d records = %#v", stub.backupPuts, stub.records)
	}
}

func TestRestoreBackupOverwriteWithoutConfirmRejectedZeroSideEffects(t *testing.T) {
	apps := []App{{ID: "media", AgentID: "agent-1", Compose: "services: {app: {image: example/app:0}}", Generation: "generation-1"}}
	root, fixture, runtime, stub := newRestoreCase(t, apps)
	_, err := runtime.RestoreBackup(context.Background(), fixture.name, "agent-2", "", "generation-1", backupRunTestSettings())
	if !errors.Is(err, ErrDeleteUnconfirmed) {
		t.Fatalf("err = %v want %v", err, ErrDeleteUnconfirmed)
	}
	if len(stub.restorePayloads) != 0 || len(stub.composePayloads) != 0 {
		t.Fatalf("unconfirmed restore dispatched work")
	}
	if stub.appsPuts != 0 || stub.backupPuts != 0 {
		t.Fatalf("unconfirmed restore mutated state")
	}
	if _, statErr := os.Stat(filepath.Join(root, "media")); !errors.Is(statErr, os.ErrNotExist) {
		t.Fatalf("unconfirmed restore touched the workspace: %v", statErr)
	}
}

func TestRestoreBackupOverwriteWithConfirmSucceeds(t *testing.T) {
	apps := []App{{ID: "media", AgentID: "agent-1", Compose: "services: {app: {image: example/app:0}}", Generation: "generation-1", Env: "KEY=value\n"}}
	root, fixture, runtime, stub := newRestoreCase(t, apps)
	restored, err := runtime.RestoreBackup(context.Background(), fixture.name, "agent-2", "media", "generation-2", backupRunTestSettings())
	if err != nil {
		t.Fatal(err)
	}
	if restored.AgentID != "agent-2" || restored.Compose != backupRestoreTestCompose || restored.Generation != "generation-1" || restored.Env != "KEY=value\n" {
		t.Fatalf("restored app = %#v", restored)
	}
	assertRestoredWorkspace(t, root, fixture, stub)
	if stub.appsPuts != 1 || stub.backupPuts != 0 {
		t.Fatalf("puts apps = %d backups = %d", stub.appsPuts, stub.backupPuts)
	}
}

func TestRestoreBackupCorruptArtifactFailsExplicitly(t *testing.T) {
	t.Run("retrieved bytes do not match the record", func(t *testing.T) {
		root, fixture, runtime, stub := newRestoreCase(t, nil)
		stub.restoreBytes = fixture.content[:len(fixture.content)-1]
		_, err := runtime.RestoreBackup(context.Background(), fixture.name, "agent-2", "", "generation-1", backupRunTestSettings())
		if err == nil || !strings.Contains(err.Error(), backupRestoreStageRetrieve) {
			t.Fatalf("err = %v", err)
		}
		if _, statErr := os.Stat(filepath.Join(root, "media")); !errors.Is(statErr, os.ErrNotExist) {
			t.Fatalf("mismatched download left residue: %v", statErr)
		}
		if stub.appsPuts != 0 || stub.backupPuts != 0 {
			t.Fatalf("failed restore mutated state")
		}
	})
	t.Run("manifest verification fails on tampered bytes", func(t *testing.T) {
		root, fixture, runtime, stub := newRestoreCase(t, nil)
		tampered := append([]byte(nil), fixture.content...)
		tampered[len(tampered)/2] ^= 0x01
		digest := sha256.Sum256(tampered)
		record := fixture.s3Record()
		record.SHA256 = hex.EncodeToString(digest[:])
		record.SizeBytes = int64(len(tampered))
		stub.records.Records[record.ID] = record
		stub.restoreBytes = tampered
		_, err := runtime.RestoreBackup(context.Background(), fixture.name, "agent-2", "", "generation-1", backupRunTestSettings())
		if err == nil || !strings.Contains(err.Error(), backupRestoreStageRetrieve) {
			t.Fatalf("err = %v", err)
		}
		if _, statErr := os.Stat(filepath.Join(root, "media")); !errors.Is(statErr, os.ErrNotExist) {
			t.Fatalf("corrupt restore left residue: %v", statErr)
		}
		if stub.appsPuts != 0 || len(stub.records.Records) != 1 {
			t.Fatalf("corrupt restore mutated state: puts = %d records = %#v", stub.appsPuts, stub.records)
		}
	})
}

func TestRestoreBackupAgentFaceRejectsLegacyNodeSourceAndProbe(t *testing.T) {
	controller := newBackupS3Controller(t, &fakeScopedSecretSource{material: []byte(testBackupS3Material)}, t.TempDir())
	for _, payload := range []map[string]any{
		{
			"action": "restore", "agent_id": "agent-1", "app_id": "media",
			"source": "node", "path": "backups/media.tar.zst",
			"sha256": backupRunTestSHA256, "size": 100,
		},
		{
			"action": "probe", "agent_id": "agent-1", "app_id": "media",
			"source": "s3", "path": "backups/media.tar.zst",
			"sha256": backupRunTestSHA256, "size": 100,
		},
	} {
		raw, _ := json.Marshal(payload)
		if _, err := controller.Call(context.Background(), "generation-1", pluginCallBackupRestoreName, raw); err == nil {
			t.Fatalf("legacy payload was accepted: %#v", payload)
		}
	}
}

func TestRestoreBackupApplyFailureKeepsRecordAndManagedState(t *testing.T) {
	_, fixture, runtime, stub := newRestoreCase(t, nil)
	stub.failApply = errors.New("compose apply failed")
	_, err := runtime.RestoreBackup(context.Background(), fixture.name, "agent-2", "", "generation-1", backupRunTestSettings())
	if err == nil || !strings.Contains(err.Error(), backupRestoreStageApply) || !errors.Is(err, ErrTypedHandlesUnavailable) {
		t.Fatalf("err = %v", err)
	}
	if stub.appsPuts != 0 || len(stub.records.Records) != 1 || stub.backupPuts != 0 {
		t.Fatalf("failed restore mutated state")
	}
}

func TestRestoreBackupGates(t *testing.T) {
	t.Run("nil runtime", func(t *testing.T) {
		var runtime *hostCapabilityRuntime
		if _, err := runtime.RestoreBackup(context.Background(), "record", "agent-1", "", "g1", backupRunTestSettings()); !errors.Is(err, ErrTypedHandlesUnavailable) {
			t.Fatalf("nil runtime err = %v", err)
		}
	})
	t.Run("unknown record", func(t *testing.T) {
		_, runtime, stub := newBackupRestoreRuntime(t, nil, nil)
		if _, err := runtime.RestoreBackup(context.Background(), "missing", "agent-1", "", "g1", backupRunTestSettings()); !errors.Is(err, ErrBackupRecordUnknown) {
			t.Fatalf("unknown record err = %v", err)
		}
		if len(stub.restorePayloads) != 0 {
			t.Fatalf("unknown record dispatched work")
		}
	})
	t.Run("invalid record id", func(t *testing.T) {
		_, runtime, _ := newBackupRestoreRuntime(t, nil, nil)
		_, err := runtime.RestoreBackup(context.Background(), strings.Repeat("x", 161), "agent-1", "", "g1", backupRunTestSettings())
		if err == nil || !strings.Contains(err.Error(), backupRestoreStageRecord) {
			t.Fatalf("invalid record err = %v", err)
		}
	})
	t.Run("offline target agent", func(t *testing.T) {
		_, fixture, runtime, stub := newRestoreCase(t, nil)
		stub.agentOffline = map[string]bool{"agent-2": true}
		if _, err := runtime.RestoreBackup(context.Background(), fixture.name, "agent-2", "", "g1", backupRunTestSettings()); !errors.Is(err, ErrAgentOffline) {
			t.Fatalf("offline agent err = %v", err)
		}
		if len(stub.restorePayloads) != 0 {
			t.Fatalf("offline agent dispatched work")
		}
	})
	t.Run("engine not ready on target agent", func(t *testing.T) {
		_, fixture, runtime, stub := newRestoreCase(t, nil)
		stub.agentNotReady = map[string]bool{"agent-2": true}
		if _, err := runtime.RestoreBackup(context.Background(), fixture.name, "agent-2", "", "g1", backupRunTestSettings()); !errors.Is(err, ErrEngineNotReady) {
			t.Fatalf("unready agent err = %v", err)
		}
		if len(stub.restorePayloads) != 0 {
			t.Fatalf("unready agent dispatched work")
		}
	})
	t.Run("repository missing", func(t *testing.T) {
		_, fixture, runtime, stub := newRestoreCase(t, nil)
		if _, err := runtime.RestoreBackup(context.Background(), fixture.name, "agent-2", "", "g1", BackupSettings{}); !errors.Is(err, ErrBackupRepositoryNotFound) {
			t.Fatalf("missing repo err = %v", err)
		}
		if len(stub.restorePayloads) != 0 {
			t.Fatalf("missing repo dispatched work")
		}
	})
}

func TestDeleteBackupRemovesBothS3ObjectsAndSupportsLocalOnly(t *testing.T) {
	t.Run("s3 artifact and sidecar via selected online agent", func(t *testing.T) {
		fixture := buildRestoreFixture(t)
		_, runtime, stub := newBackupRestoreRuntime(t, nil, []BackupRecord{fixture.s3Record()})
		// Use agent-2 even though record.OriginAgentID is agent-1.
		if err := runtime.DeleteBackup(context.Background(), fixture.name, "media", "agent-2", false, backupRunTestSettings()); err != nil {
			t.Fatal(err)
		}
		if len(stub.deletePayloads) != 1 {
			t.Fatalf("delete payloads = %d", len(stub.deletePayloads))
		}
		deleted := stub.deletePayloads[0]
		if deleted["action"] != backupS3ActionDelete || deleted["agent_id"] != "agent-2" ||
			deleted["object_key"] != testBackupS3Prefix+"/"+fixture.name || deleted["delete_meta"] != true {
			t.Fatalf("delete payload = %#v", deleted)
		}
		if stub.backupPuts != 1 || len(stub.records.Records) != 0 {
			t.Fatalf("record not removed: puts = %d records = %#v", stub.backupPuts, stub.records)
		}
	})
	t.Run("localOnly removes record when repository is deleted", func(t *testing.T) {
		fixture := buildRestoreFixture(t)
		_, runtime, stub := newBackupRestoreRuntime(t, nil, []BackupRecord{fixture.s3Record()})
		if err := runtime.DeleteBackup(context.Background(), fixture.name, "media", "", true, BackupSettings{}); err != nil {
			t.Fatal(err)
		}
		if len(stub.deletePayloads) != 0 {
			t.Fatalf("localOnly dispatched remote delete: %#v", stub.deletePayloads)
		}
		if stub.backupPuts != 1 || len(stub.records.Records) != 0 {
			t.Fatalf("record not removed: puts = %d records = %#v", stub.backupPuts, stub.records)
		}
	})
}

func TestDeleteBackupFailures(t *testing.T) {
	t.Run("unconfirmed", func(t *testing.T) {
		fixture := buildRestoreFixture(t)
		_, runtime, stub := newBackupRestoreRuntime(t, nil, []BackupRecord{fixture.s3Record()})
		if err := runtime.DeleteBackup(context.Background(), fixture.name, "wrong", "", false, backupRunTestSettings()); !errors.Is(err, ErrDeleteUnconfirmed) {
			t.Fatalf("unconfirmed err = %v", err)
		}
		if len(stub.deletePayloads) != 0 || stub.backupPuts != 0 {
			t.Fatalf("unconfirmed delete dispatched work")
		}
	})
	t.Run("unknown record", func(t *testing.T) {
		_, runtime, _ := newBackupRestoreRuntime(t, nil, nil)
		if err := runtime.DeleteBackup(context.Background(), "missing", "media", "", false, backupRunTestSettings()); !errors.Is(err, ErrBackupRecordUnknown) {
			t.Fatalf("unknown err = %v", err)
		}
	})
	t.Run("missing repository keeps record unless localOnly", func(t *testing.T) {
		fixture := buildRestoreFixture(t)
		_, runtime, stub := newBackupRestoreRuntime(t, nil, []BackupRecord{fixture.s3Record()})
		if err := runtime.DeleteBackup(context.Background(), fixture.name, "media", "", false, BackupSettings{}); !errors.Is(err, ErrBackupRepositoryNotFound) {
			t.Fatalf("missing repo err = %v", err)
		}
		if len(stub.deletePayloads) != 0 || stub.backupPuts != 0 || len(stub.records.Records) != 1 {
			t.Fatalf("missing repo delete changed state: %#v", stub.records)
		}
	})
	t.Run("destination unreachable keeps record", func(t *testing.T) {
		fixture := buildRestoreFixture(t)
		_, runtime, stub := newBackupRestoreRuntime(t, nil, []BackupRecord{fixture.s3Record()})
		stub.failDelete = errors.New("backup-s3 delete failed: endpoint is unreachable")
		err := runtime.DeleteBackup(context.Background(), fixture.name, "media", "", false, backupRunTestSettings())
		if err == nil || !strings.Contains(err.Error(), "backup delete failed") || !strings.Contains(err.Error(), backupDeleteStageDestination) {
			t.Fatalf("unreachable err = %v", err)
		}
		if stub.backupPuts != 0 || len(stub.records.Records) != 1 {
			t.Fatalf("failed delete removed the record: %#v", stub.records)
		}
	})
	t.Run("record removal failure reports retry-safe state", func(t *testing.T) {
		fixture := buildRestoreFixture(t)
		_, runtime, stub := newBackupRestoreRuntime(t, nil, []BackupRecord{fixture.s3Record()})
		stub.failPutBackup = errors.New("state backend refused")
		err := runtime.DeleteBackup(context.Background(), fixture.name, "media", "", false, backupRunTestSettings())
		if err == nil || !strings.Contains(err.Error(), backupDeleteStageRecord) || !strings.Contains(err.Error(), "retried") {
			t.Fatalf("record removal err = %v", err)
		}
		if len(stub.deletePayloads) != 1 || len(stub.records.Records) != 1 {
			t.Fatalf("unexpected state: deletes=%d records=%d", len(stub.deletePayloads), len(stub.records.Records))
		}
	})
	t.Run("nil runtime", func(t *testing.T) {
		var runtime *hostCapabilityRuntime
		if err := runtime.DeleteBackup(context.Background(), "record", "media", "", false, backupRunTestSettings()); !errors.Is(err, ErrTypedHandlesUnavailable) {
			t.Fatalf("nil runtime err = %v", err)
		}
	})
}

func TestRestoreBackupWithOptionsReportsStages(t *testing.T) {
	_, fixture, runtime, _ := newRestoreCase(t, nil)
	var stages []string
	restored, err := runtime.RestoreBackupWithOptions(
		context.Background(), fixture.name, "agent-2", "", "gen-1", backupRunTestSettings(),
		BackupRestoreOptions{
			OnStage: func(stage string, _ int, _ string) {
				stages = append(stages, stage)
			},
		},
	)
	if err != nil {
		t.Fatalf("RestoreBackupWithOptions err = %v", err)
	}
	if restored.ID != "media" || restored.AgentID != "agent-2" {
		t.Fatalf("restored = %#v", restored)
	}
	joined := strings.Join(stages, ",")
	for _, want := range []string{"validating", "restoring", "adopting"} {
		if !strings.Contains(joined, want) {
			t.Fatalf("restore stages = %v, missing %q", stages, want)
		}
	}
}

func TestRestoreBackupWithTargetAppID(t *testing.T) {
	t.Run("renames destination workspace, volume restore, and preserves source app", func(t *testing.T) {
		autoUpdate := true
		sourceApp := App{
			ID:         "media",
			AgentID:    "agent-1",
			Generation: "gen-1",
			Compose:    backupRestoreTestCompose,
			Env:        "API_KEY=secret-env-val\n",
			AutoUpdate: &autoUpdate,
		}
		root, fixture, runtime, stub := newRestoreCase(t, []App{sourceApp})
		restored, err := runtime.RestoreBackupWithOptions(
			context.Background(), fixture.name, "agent-2", "", "gen-1", backupRunTestSettings(),
			BackupRestoreOptions{TargetAppID: "media-v2"},
		)
		if err != nil {
			t.Fatalf("RestoreBackupWithOptions rename err = %v", err)
		}
		if restored.ID != "media-v2" || restored.AgentID != "agent-2" {
			t.Fatalf("restored = %#v", restored)
		}
		if restored.Env != sourceApp.Env {
			t.Fatalf("restored.Env = %q want %q", restored.Env, sourceApp.Env)
		}
		if restored.AutoUpdate == nil || !*restored.AutoUpdate {
			t.Fatalf("restored.AutoUpdate was not preserved")
		}
		if len(stub.restorePayloads) != 1 || stub.restorePayloads[0]["target_app_id"] != "media-v2" {
			t.Fatalf("restore payload = %#v", stub.restorePayloads)
		}
		// Workspace rebuilt under media-v2, NOT media.
		if _, err := os.Stat(filepath.Join(root, "media-v2", ComposeFileName)); err != nil {
			t.Fatalf("media-v2 compose missing: %v", err)
		}
		if data, err := os.ReadFile(filepath.Join(root, "media-v2", "data", "db.txt")); err != nil || string(data) != "bind-db" {
			t.Fatalf("media-v2 bind data = %q err = %v", data, err)
		}
		if !bytes.Equal(stub.restoredVolTar, fixture.volumeTar) {
			t.Fatalf("named volume tar was not staged under media-v2")
		}
		if _, err := os.Stat(filepath.Join(root, "media")); !os.IsNotExist(err) {
			t.Fatalf("source workspace should not be created on target node: err = %v", err)
		}
		// Both source app and renamed target app exist in stored apps.
		if len(stub.storedApps) != 2 {
			t.Fatalf("storedApps count = %d, want 2: %#v", len(stub.storedApps), stub.storedApps)
		}
	})

	t.Run("rejects existing target app id without side effects", func(t *testing.T) {
		sourceApp := App{ID: "media", AgentID: "agent-1", Generation: "gen-1", Compose: backupRestoreTestCompose}
		conflictApp := App{ID: "media-v2", AgentID: "agent-2", Generation: "gen-1", Compose: backupRestoreTestCompose}
		_, fixture, runtime, stub := newRestoreCase(t, []App{sourceApp, conflictApp})
		_, err := runtime.RestoreBackupWithOptions(
			context.Background(), fixture.name, "agent-2", "media-v2", "gen-1", backupRunTestSettings(),
			BackupRestoreOptions{TargetAppID: "media-v2"},
		)
		if !errors.Is(err, ErrTargetAppAlreadyExists) {
			t.Fatalf("conflict err = %v, want ErrTargetAppAlreadyExists", err)
		}
		if len(stub.restorePayloads) != 0 || stub.appsPuts != 0 {
			t.Fatalf("conflict restore should have zero side effects: payloads=%d puts=%d", len(stub.restorePayloads), stub.appsPuts)
		}
	})

	t.Run("rejects invalid target app id", func(t *testing.T) {
		_, fixture, runtime, stub := newRestoreCase(t, nil)
		_, err := runtime.RestoreBackupWithOptions(
			context.Background(), fixture.name, "agent-2", "", "gen-1", backupRunTestSettings(),
			BackupRestoreOptions{TargetAppID: "../bad-id"},
		)
		if err == nil {
			t.Fatalf("expected error for invalid target app id")
		}
		if len(stub.restorePayloads) != 0 {
			t.Fatalf("invalid target app id dispatched restore")
		}
	})
}
