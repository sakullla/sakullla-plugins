package dockerapp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	pluginsdk "github.com/sakullla/nginx-reverse-emby/plugin-sdk/go"
)

const backupRunTestSHA256 = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"

const backupRunTestCompose = `services:
  app:
    image: example/app:1
    volumes:
      - appdata:/var/lib/app
      - ./data:/data
      - /host/mount:/host
      - configs/app:/etc/configs
`

func backupRunTestRepo() BackupS3Repository {
	return BackupS3Repository{
		ID:                "primary",
		Name:              "主仓库",
		Endpoint:          testBackupS3Endpoint,
		Region:            "us-east-1",
		Bucket:            testBackupS3Bucket,
		Prefix:            testBackupS3Prefix,
		CredentialsSecret: testBackupS3CredentialsReferenceJSON,
		IsDefault:         true,
	}
}

func backupRunTestSettings() BackupSettings {
	return BackupSettings{S3Repositories: []BackupS3Repository{backupRunTestRepo()}}
}

// backupRunStub stands in for the Host transport: it serves the plugin calls
// and the backups/app state keys the orchestration uses and records every
// dispatch for assertions.
type backupRunStub struct {
	t    *testing.T
	mu   sync.Mutex
	apps []App

	volumeSpecs     []string
	failVolume      string
	packPayloads    []map[string]any
	cleanCalls      int
	discardPayloads []string
	uploadPayloads  []map[string]any
	failUpload      error
	putMetaPayloads []map[string]any
	failPutMeta     error
	deletePayloads  []map[string]any
	failDelete      error
	failPut         error

	putCount int
	stored   backupStoreSnapshot
}

func (stub *backupRunStub) call(_ context.Context, call pluginsdk.HostRuntimeCall, target any) error {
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
			if stub.putCount == 0 {
				return copyHostResult(map[string]any{"found": false}, target)
			}
			return copyHostResult(map[string]any{"found": true, "value": stub.stored}, target)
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
		if request.Key != pluginBackupsStateKey {
			stub.t.Fatalf("unexpected state.put key %q", request.Key)
		}
		if stub.failPut != nil {
			return stub.failPut
		}
		if err := json.Unmarshal(request.Value, &stub.stored); err != nil {
			stub.t.Fatalf("state.put value: %v", err)
		}
		stub.putCount++
		return copyHostResult(map[string]any{"stored": true}, target)
	case pluginsdk.HostRuntimePluginCall:
		request := decodePluginCallRequest(stub.t, call)
		payload := decodePluginCallInner(stub.t, request)
		switch request.Name {
		case pluginCallVolumeName:
			spec, _ := payload["volume"].(string)
			stub.volumeSpecs = append(stub.volumeSpecs, spec)
			if spec == stub.failVolume {
				return errors.New("volume archive failed: volume was not found (appdata)")
			}
			var staged string
			if payload["action"] == volumeActionBindArchive {
				if classifyBindSource(spec) != bindHost {
					stub.t.Fatal("unexpected bind action")
				}
				staged = bindArchiveID(spec)
			} else {
				staged = stagedSpecName(stub.t, spec)
			}
			return copyHostResult(map[string]any{
				"accepted":     true,
				"archive_path": path.Join("media", pluginsdk.DockerVolumeStagingDir, staged+".tar"),
			}, target)
		case pluginCallBackupPackName:
			action, _ := payload["action"].(string)
			switch action {
			case backupPackActionPack:
				stub.packPayloads = append(stub.packPayloads, payload)
				created, _ := payload["created"].(string)
				instant, err := time.Parse(time.RFC3339, created)
				if err != nil {
					stub.t.Fatalf("pack created = %q: %v", created, err)
				}
				name := "media-" + instant.Format(backupTimestampLayout) + backupArtifactSuffix
				return copyHostResult(map[string]any{
					"accepted": true, "path": backupArtifactDir + "/" + name, "name": name,
					"size": 4096, "sha256": backupRunTestSHA256, "created": created,
				}, target)
			case backupPackActionClean:
				stub.cleanCalls++
				return copyHostResult(map[string]any{"accepted": true}, target)
			case backupPackActionDiscard:
				discard, _ := payload["path"].(string)
				stub.discardPayloads = append(stub.discardPayloads, discard)
				return copyHostResult(map[string]any{"accepted": true}, target)
			default:
				stub.t.Fatalf("backup-pack action = %q", action)
			}
		case pluginCallBackupS3Name:
			action, _ := payload["action"].(string)
			switch action {
			case backupS3ActionUpload:
				stub.uploadPayloads = append(stub.uploadPayloads, payload)
				if stub.failUpload != nil {
					return stub.failUpload
				}
				object, _ := payload["object"].(string)
				return copyHostResult(map[string]any{
					"accepted": true, "object": testBackupS3Prefix + "/" + object,
					"size": 4096, "sha256": backupRunTestSHA256,
				}, target)
			case backupS3ActionPutMeta:
				stub.putMetaPayloads = append(stub.putMetaPayloads, payload)
				if stub.failPutMeta != nil {
					return stub.failPutMeta
				}
				objectKey, _ := payload["object_key"].(string)
				return copyHostResult(map[string]any{"accepted": true, "object": objectKey}, target)
			case backupS3ActionDelete:
				stub.deletePayloads = append(stub.deletePayloads, payload)
				if stub.failDelete != nil {
					return stub.failDelete
				}
				return copyHostResult(map[string]any{"accepted": true}, target)
			default:
				stub.t.Fatalf("backup-s3 action = %q", action)
			}
		case pluginCallComposeName:
			stub.t.Fatal("backup run must not touch the app lifecycle")
		default:
			stub.t.Fatalf("unexpected plugin.call name %q", request.Name)
		}
	default:
		stub.t.Fatalf("unexpected host operation %q", call.Operation)
	}
	return nil
}

func stagedSpecName(t *testing.T, spec string) string {
	t.Helper()
	source := volumeSource(spec)
	if classifyBindSource(source) == bindNamed {
		return source
	}
	staged, ok := stagedVolumeMemberName(source)
	if !ok {
		t.Fatalf("staged name for spec %q", spec)
	}
	return staged
}

func newBackupRunRuntime(t *testing.T, apps []App) (*hostCapabilityRuntime, *backupRunStub) {
	t.Helper()
	stub := &backupRunStub{t: t, apps: apps}
	runtime := newHostCapabilityRuntime(hostCallFunc(stub.call))
	if runtime == nil {
		t.Fatal("runtime is nil")
	}
	return runtime, stub
}

func backupRunTestApp(compose string) []App {
	return []App{{ID: "media", AgentID: "agent-1", Compose: compose, Generation: "generation-1"}}
}

func TestRunBackupRejectsUnconfiguredDestination(t *testing.T) {
	tests := []struct {
		name string
		repo BackupS3Repository
		want error
	}{
		{name: "empty", repo: BackupS3Repository{}, want: ErrBackupDestinationUnconfigured},
		{name: "endpoint only", repo: BackupS3Repository{ID: "r1", Endpoint: testBackupS3Endpoint}, want: ErrBackupDestinationUnconfigured},
		{name: "bucket only", repo: BackupS3Repository{ID: "r1", Bucket: testBackupS3Bucket}, want: ErrBackupDestinationUnconfigured},
		{name: "missing credentials", repo: BackupS3Repository{ID: "r1", Name: "R1", Endpoint: testBackupS3Endpoint, Bucket: testBackupS3Bucket}, want: ErrBackupS3CredentialsMissing},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			runtime := newHostCapabilityRuntime(hostCallFunc(func(context.Context, pluginsdk.HostRuntimeCall, any) error {
				t.Fatal("unconfigured destination still dispatched to the host")
				return nil
			}))
			record, err := runtime.RunBackup(context.Background(), "media", test.repo, "")
			if !errors.Is(err, test.want) {
				t.Fatalf("err = %v want %v", err, test.want)
			}
			if record != (BackupRecord{}) {
				t.Fatalf("record = %#v", record)
			}
		})
	}
}

func TestRunBackupGatesUnknownAppAndInvalidInput(t *testing.T) {
	runtime, stub := newBackupRunRuntime(t, backupRunTestApp(backupRunTestCompose))
	if _, err := runtime.RunBackup(context.Background(), "other", backupRunTestRepo(), ""); !errors.Is(err, ErrBackupRunAppUnknown) {
		t.Fatalf("unknown app err = %v", err)
	}
	if _, err := runtime.RunBackup(context.Background(), "Bad_ID", backupRunTestRepo(), ""); err == nil || !strings.Contains(err.Error(), backupRunStageAppInvalid) {
		t.Fatalf("invalid app id err = %v", err)
	}
	if _, err := runtime.RunBackup(context.Background(), "media", backupRunTestRepo(), strings.Repeat("a", MaxBackupNoteLength+1)); err == nil || !strings.Contains(err.Error(), backupRunStageNoteInvalid) {
		t.Fatalf("long note err = %v", err)
	}
	if len(stub.volumeSpecs) != 0 || len(stub.packPayloads) != 0 || stub.putCount != 0 {
		t.Fatalf("gates dispatched work: volumes=%v packs=%d puts=%d", stub.volumeSpecs, len(stub.packPayloads), stub.putCount)
	}
}

func TestRunBackupSuccessUploadsArtifactAndSidecarThenCleansLocal(t *testing.T) {
	runtime, stub := newBackupRunRuntime(t, backupRunTestApp(backupRunTestCompose))
	record, err := runtime.RunBackup(context.Background(), "media", backupRunTestRepo(), "升级前快照")
	if err != nil {
		t.Fatal(err)
	}
	// Host binds never reach the operation face; the remaining volumes archive
	// in deterministic member order.
	wantSpecs := []string{"configs/app", "./data", "appdata"}
	if strings.Join(stub.volumeSpecs, ",") != strings.Join(wantSpecs, ",") {
		t.Fatalf("volume specs = %v want %v", stub.volumeSpecs, wantSpecs)
	}
	if len(stub.packPayloads) != 1 {
		t.Fatalf("pack payloads = %d", len(stub.packPayloads))
	}
	pack := stub.packPayloads[0]
	if pack["action"] != backupPackActionPack || pack["agent_id"] != "agent-1" || pack["app_id"] != "media" {
		t.Fatalf("pack payload = %#v", pack)
	}
	if pack["compose"] != backupRunTestCompose {
		t.Fatalf("pack compose = %#v", pack["compose"])
	}
	if _, err := time.Parse(time.RFC3339, pack["created"].(string)); err != nil {
		t.Fatalf("pack created = %#v", pack["created"])
	}
	volumes, _ := pack["volumes"].([]any)
	wantMembers := []string{"bind-configs_app", "bind-data", "vol-appdata"}
	if len(volumes) != len(wantMembers) {
		t.Fatalf("pack volumes = %#v", pack["volumes"])
	}
	for index, entry := range volumes {
		volume, _ := entry.(map[string]any)
		if volume["member"] != wantMembers[index] {
			t.Fatalf("pack volume[%d] = %#v want member %q", index, volume, wantMembers[index])
		}
	}
	if volume, _ := volumes[0].(map[string]any); volume["staged"] != "configs_app" || volume["spec"] != "configs/app" {
		t.Fatalf("pack bind volume = %#v", volumes[0])
	}
	// Upload carries the repository parameters and the packed artifact.
	if len(stub.uploadPayloads) != 1 {
		t.Fatalf("upload payloads = %d", len(stub.uploadPayloads))
	}
	upload := stub.uploadPayloads[0]
	if upload["endpoint"] != testBackupS3Endpoint || upload["region"] != "us-east-1" || upload["bucket"] != testBackupS3Bucket ||
		upload["prefix"] != testBackupS3Prefix || upload["credentials_secret"] != testBackupS3CredentialsReferenceJSON {
		t.Fatalf("upload destination = %#v", upload)
	}
	wantName := record.ID
	wantObjectKey := testBackupS3Prefix + "/" + wantName
	if upload["object"] != wantName || upload["path"] != backupArtifactDir+"/"+wantName {
		t.Fatalf("upload artifact = %#v", upload)
	}
	// Sidecar metadata .meta.json was uploaded alongside the artifact.
	if len(stub.putMetaPayloads) != 1 {
		t.Fatalf("put-meta payloads = %d", len(stub.putMetaPayloads))
	}
	if stub.putMetaPayloads[0]["object_key"] != backupSidecarObjectKey(wantObjectKey) {
		t.Fatalf("put-meta object_key = %#v", stub.putMetaPayloads[0]["object_key"])
	}
	// The stored record matches the packed artifact, repo, object key, note, and sanitized compose preview.
	want := BackupRecord{
		ID: wantName, AppID: "media", OriginAgentID: "agent-1",
		RepositoryID: "primary", ObjectKey: wantObjectKey,
		Created: record.Created, SizeBytes: 4096, SHA256: backupRunTestSHA256,
		Note:           "升级前快照",
		ComposePreview: sanitizeBoundedComposePreview(backupRunTestCompose, MaxBackupComposePreviewBytes),
	}
	if record != want {
		t.Fatalf("record = %#v want %#v", record, want)
	}
	if _, err := time.Parse(time.RFC3339, record.Created); err != nil {
		t.Fatalf("record created = %q: %v", record.Created, err)
	}
	if stub.putCount != 1 || len(stub.stored.Records) != 1 || stub.stored.Records[wantName] != want {
		t.Fatalf("stored snapshot = %#v puts=%d", stub.stored, stub.putCount)
	}
	// Temporary local workspace .tar.zst was discarded after S3 upload succeeded.
	if len(stub.discardPayloads) != 1 || stub.discardPayloads[0] != backupArtifactDir+"/"+wantName {
		t.Fatalf("expected local artifact cleanup after upload, discard=%v", stub.discardPayloads)
	}
	if stub.cleanCalls != 0 || len(stub.deletePayloads) != 0 {
		t.Fatalf("unexpected failure cleanup: clean=%d delete=%v", stub.cleanCalls, stub.deletePayloads)
	}
}

func TestRunBackupSidecarFailureCompensatesS3AndLocal(t *testing.T) {
	runtime, stub := newBackupRunRuntime(t, backupRunTestApp(backupRunTestCompose))
	stub.failPutMeta = errors.New("backup-s3 put-meta failed: access was denied")
	_, err := runtime.RunBackup(context.Background(), "media", backupRunTestRepo(), "")
	if err == nil || !strings.Contains(err.Error(), "backup run failed at metadata upload") {
		t.Fatalf("err = %v", err)
	}
	if stub.putCount != 0 {
		t.Fatalf("failed sidecar upload still stored record: puts=%d", stub.putCount)
	}
	if len(stub.deletePayloads) != 1 || stub.deletePayloads[0]["delete_meta"] != true {
		t.Fatalf("expected S3 artifact compensation, delete=%#v", stub.deletePayloads)
	}
	if len(stub.discardPayloads) != 1 || stub.cleanCalls != 1 {
		t.Fatalf("expected local cleanup, discard=%v clean=%d", stub.discardPayloads, stub.cleanCalls)
	}
}

func TestRunBackupVolumePlanFailuresDispatchNothing(t *testing.T) {
	tests := []struct {
		name    string
		compose string
		want    string
	}{
		{
			name:    "named volume and relative bind collide",
			compose: "services: {app: {volumes: ['data:/a', './data:/b']}}",
			want:    backupRunStageConflict,
		},
		{
			name:    "relative bind flatten collides with named volume",
			compose: "services: {app: {volumes: ['configs/app:/a', 'configs_app:/b']}}",
			want:    backupRunStageConflict,
		},
		{
			name:    "bind source inside the staging tree",
			compose: "services: {app: {volumes: ['./backup-staging/volumes/appdata.tar:/a']}}",
			want:    backupRunStageStagingSource,
		},
		{
			name:    "bind source is inside the staging tree without ./ prefix",
			compose: "services: {app: {volumes: ['backup-staging/volumes/appdata.tar:/a']}}",
			want:    backupRunStageStagingSource,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			runtime, stub := newBackupRunRuntime(t, backupRunTestApp(test.compose))
			_, err := runtime.RunBackup(context.Background(), "media", backupRunTestRepo(), "")
			if err == nil || !strings.Contains(err.Error(), "backup run failed") || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("err = %v want stage %q", err, test.want)
			}
			if len(stub.volumeSpecs) != 0 || len(stub.packPayloads) != 0 || stub.putCount != 0 || len(stub.uploadPayloads) != 0 {
				t.Fatalf("planning failure dispatched work: volumes=%v packs=%d puts=%d", stub.volumeSpecs, len(stub.packPayloads), stub.putCount)
			}
		})
	}
}

func TestRunBackupVolumeArchiveFailureCleansStagingWithoutRecord(t *testing.T) {
	runtime, stub := newBackupRunRuntime(t, backupRunTestApp(backupRunTestCompose))
	stub.failVolume = "appdata"
	_, err := runtime.RunBackup(context.Background(), "media", backupRunTestRepo(), "")
	if err == nil || !strings.Contains(err.Error(), "backup run failed at volume archive (appdata)") || !errors.Is(err, ErrTypedHandlesUnavailable) {
		t.Fatalf("err = %v", err)
	}
	if stub.cleanCalls != 1 {
		t.Fatalf("clean calls = %d", stub.cleanCalls)
	}
	if stub.putCount != 0 || len(stub.uploadPayloads) != 0 || len(stub.packPayloads) != 0 {
		t.Fatalf("failed run stored state: puts=%d uploads=%d packs=%d", stub.putCount, len(stub.uploadPayloads), len(stub.packPayloads))
	}
}

func TestRunBackupUploadFailureDiscardsArtifactWithoutRecord(t *testing.T) {
	runtime, stub := newBackupRunRuntime(t, backupRunTestApp(backupRunTestCompose))
	stub.failUpload = errors.New("backup-s3 upload failed: access was denied")
	_, err := runtime.RunBackup(context.Background(), "media", backupRunTestRepo(), "")
	if err == nil || !strings.Contains(err.Error(), "backup run failed at upload") || !errors.Is(err, ErrTypedHandlesUnavailable) {
		t.Fatalf("err = %v", err)
	}
	if stub.putCount != 0 {
		t.Fatalf("failed upload still stored a record: puts=%d", stub.putCount)
	}
	if len(stub.discardPayloads) != 1 {
		t.Fatalf("discard payloads = %v", stub.discardPayloads)
	}
	if !strings.HasPrefix(stub.discardPayloads[0], backupArtifactDir+"/") || !strings.HasSuffix(stub.discardPayloads[0], backupArtifactSuffix) {
		t.Fatalf("discard payload = %q", stub.discardPayloads[0])
	}
	if stub.cleanCalls != 1 {
		t.Fatalf("clean calls = %d", stub.cleanCalls)
	}
}

func TestRunBackupRecordStoreFailureCompensatesBothS3Objects(t *testing.T) {
	storeFailure := errors.New("state backend refused")
	t.Run("objects removed", func(t *testing.T) {
		runtime, stub := newBackupRunRuntime(t, backupRunTestApp(backupRunTestCompose))
		stub.failPut = storeFailure
		_, err := runtime.RunBackup(context.Background(), "media", backupRunTestRepo(), "")
		if err == nil || !strings.Contains(err.Error(), backupRunStageRecordStore) {
			t.Fatalf("err = %v", err)
		}
		if strings.Contains(err.Error(), "could not be removed") {
			t.Fatalf("compensated run still reports cleanup failure: %v", err)
		}
		if len(stub.deletePayloads) != 1 {
			t.Fatalf("delete payloads = %v", stub.deletePayloads)
		}
		if objectKey, _ := stub.deletePayloads[0]["object_key"].(string); !strings.HasPrefix(objectKey, testBackupS3Prefix+"/media-") || !strings.HasSuffix(objectKey, backupArtifactSuffix) {
			t.Fatalf("delete object_key = %#v", stub.deletePayloads[0]["object_key"])
		}
		if stub.deletePayloads[0]["delete_meta"] != true {
			t.Fatalf("compensation must delete sidecar meta too: %#v", stub.deletePayloads[0])
		}
		if len(stub.discardPayloads) != 1 {
			t.Fatalf("expected local artifact discard: %v", stub.discardPayloads)
		}
		if stub.putCount != 0 {
			t.Fatalf("failed store counted as put: %d", stub.putCount)
		}
	})
	t.Run("object removal fails", func(t *testing.T) {
		runtime, stub := newBackupRunRuntime(t, backupRunTestApp(backupRunTestCompose))
		stub.failPut = storeFailure
		stub.failDelete = errors.New("backup-s3 delete failed: access was denied")
		_, err := runtime.RunBackup(context.Background(), "media", backupRunTestRepo(), "")
		if err == nil || !strings.Contains(err.Error(), backupRunStageRecordStore) || !strings.Contains(err.Error(), "destination object could not be removed") {
			t.Fatalf("err = %v", err)
		}
	})
}

func TestRunBackupUnavailableWithoutHostClient(t *testing.T) {
	var runtime *hostCapabilityRuntime
	if _, err := runtime.RunBackup(context.Background(), "media", backupRunTestRepo(), ""); !errors.Is(err, ErrTypedHandlesUnavailable) {
		t.Fatalf("nil runtime err = %v", err)
	}
	if _, err := newHostCapabilityRuntime(nil).RunBackup(context.Background(), "media", backupRunTestRepo(), ""); !errors.Is(err, ErrTypedHandlesUnavailable) {
		t.Fatalf("nil client err = %v", err)
	}
}

func TestProjectBackupScopeClassifiesShortAndLongSyntax(t *testing.T) {
	compose := `services:
  app:
    image: example/app:1
    volumes:
      - appdata:/var/lib/app
      - ./data:/data
      - /var/run/docker.sock:/var/run/docker.sock
      - type: bind
        source: ./config
        target: /etc/app
      - type: volume
        source: cache_vol
        target: /cache
      - type: bind
        source: /mnt/media
        target: /media
`
	scope := projectBackupScope(compose)
	if !scope.Compose || scope.Error != "" {
		t.Fatalf("scope = %#v", scope)
	}
	if len(scope.RelativeBinds) != 2 || len(scope.NamedVolumes) != 2 || len(scope.SkippedHostBinds) != 2 {
		t.Fatalf("scope counts = rel:%d named:%d host:%d (%#v)", len(scope.RelativeBinds), len(scope.NamedVolumes), len(scope.SkippedHostBinds), scope)
	}
	conflict := projectBackupScope("services: {app: {volumes: ['data:/a', './data:/b']}}")
	if conflict.Error == "" {
		t.Fatalf("expected conflict error in scope preview: %#v", conflict)
	}
}

func TestPlanBackupVolumes(t *testing.T) {
	plans, err := planBackupVolumes(backupRunTestCompose)
	if err != nil {
		t.Fatal(err)
	}
	var members []string
	for _, plan := range plans {
		members = append(members, plan.Member)
	}
	want := []string{"bind-configs_app", "bind-data", "vol-appdata"}
	if strings.Join(members, ",") != strings.Join(want, ",") {
		t.Fatalf("members = %v want %v", members, want)
	}
	if plans, err = planBackupVolumes(""); err != nil || len(plans) != 0 {
		t.Fatalf("empty compose plans = %v err = %v", plans, err)
	}
	if _, err = planBackupVolumes("services: {app: {volumes: ['/host:/a']}}"); err != nil {
		t.Fatalf("host-only compose err = %v", err)
	}
	duplicate := "services: {app: {volumes: ['appdata:/a']}, sidecar: {volumes: ['appdata:/b']}}"
	if plans, err = planBackupVolumes(duplicate); err != nil || len(plans) != 1 {
		t.Fatalf("duplicate spec plans = %v err = %v", plans, err)
	}
}

func callBackupPackAction(t *testing.T, controller *Controller, payload map[string]any) ([]byte, error) {
	t.Helper()
	raw, err := json.Marshal(payload)
	if err != nil {
		t.Fatal(err)
	}
	return controller.Call(context.Background(), "generation-1", pluginCallBackupPackName, raw)
}

func writeStagedVolumeArchive(t *testing.T, root, name string) {
	t.Helper()
	staged := volumeStagedArchivePath(root, "media", name)
	if err := os.MkdirAll(filepath.Dir(staged), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(staged, []byte("volume-tar:"+name), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestCallBackupPackCreatesArtifact(t *testing.T) {
	root := t.TempDir()
	workdir := filepath.Join(root, "media")
	if err := os.MkdirAll(workdir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(workdir, "notes.txt"), []byte("workspace-note"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(workdir, "sub"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(workdir, "sub", "deep.txt"), []byte("deep-note"), 0o644); err != nil {
		t.Fatal(err)
	}
	writeStagedVolumeArchive(t, root, "appdata")
	writeStagedVolumeArchive(t, root, "configs_app")
	if err := os.MkdirAll(filepath.Join(workdir, backupArtifactDir), 0o755); err != nil {
		t.Fatal(err)
	}
	previous := filepath.Join(workdir, backupArtifactDir, "media-old"+backupArtifactSuffix)
	if err := os.WriteFile(previous, []byte("previous artifact"), 0o600); err != nil {
		t.Fatal(err)
	}
	controller := newCallController(t, root, unusedDockerRunner(t), nil)
	raw, err := callBackupPackAction(t, controller, map[string]any{
		"action": backupPackActionPack, "agent_id": "agent-1", "app_id": "media",
		"compose": "services: {app: {image: example/app:1}}", "created": "2026-10-22T08:09:10Z",
		"volumes": []map[string]any{
			{"spec": "appdata", "staged": "appdata", "member": "vol-appdata"},
			{"spec": "configs/app", "staged": "configs_app", "member": "bind-configs_app"},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	var result struct {
		Accepted bool   `json:"accepted"`
		Path     string `json:"path"`
		Name     string `json:"name"`
		Size     int64  `json:"size"`
		SHA256   string `json:"sha256"`
		Created  string `json:"created"`
	}
	if err := json.Unmarshal(raw, &result); err != nil {
		t.Fatal(err)
	}
	wantName := "media-20261022T080910Z" + backupArtifactSuffix
	if !result.Accepted || result.Name != wantName || result.Path != backupArtifactDir+"/"+wantName {
		t.Fatalf("result = %s", raw)
	}
	if result.Created != "2026-10-22T08:09:10Z" || result.Size <= 0 || !sha256Hex(result.SHA256) {
		t.Fatalf("result = %s", raw)
	}
	// The artifact verifies and carries the class-prefixed volume members.
	reader, err := OpenBackupArtifact(filepath.Join(workdir, backupArtifactDir, wantName))
	if err != nil {
		t.Fatal(err)
	}
	members := map[string]bool{}
	for _, member := range reader.Manifest().Members {
		members[member.Name] = true
	}
	for _, want := range []string{
		backupComposeMember, "workspace/notes.txt", "workspace/sub/deep.txt",
		"volumes/vol-appdata.tar", "volumes/bind-configs_app.tar",
	} {
		if !members[want] {
			t.Fatalf("member %q missing from %v", want, members)
		}
	}
	for _, forbidden := range []string{"workspace/" + backupArtifactDir, "workspace/" + backupStagingDir} {
		for name := range members {
			if strings.HasPrefix(name, forbidden) {
				t.Fatalf("plugin-owned tree packed as workspace member %q", name)
			}
		}
	}
	// Staging is consumed; previous artifacts survive.
	for _, staged := range []string{"appdata", "configs_app"} {
		if _, err := os.Stat(volumeStagedArchivePath(root, "media", staged)); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("staged archive %s still present: %v", staged, err)
		}
	}
	if _, err := os.Stat(previous); err != nil {
		t.Fatalf("previous artifact removed: %v", err)
	}
}

func TestCallBackupPackFailures(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "media"), 0o755); err != nil {
		t.Fatal(err)
	}
	writeStagedVolumeArchive(t, root, "appdata")
	controller := newCallController(t, root, unusedDockerRunner(t), nil)
	base := map[string]any{
		"action": backupPackActionPack, "agent_id": "agent-1", "app_id": "media",
		"compose": "services: {app: {image: example/app:1}}", "created": "2026-10-22T08:09:10Z",
	}
	tests := []struct {
		name    string
		mutate  func(payload map[string]any)
		want    string
		arrange func(t *testing.T, root string)
	}{
		{
			name: "staged archive missing",
			mutate: func(payload map[string]any) {
				payload["volumes"] = []map[string]any{{"spec": "ghost", "staged": "ghost", "member": "vol-ghost"}}
			},
			want: "backup pack failed: staged volume archive is missing",
		},
		{
			name: "invalid member name",
			mutate: func(payload map[string]any) {
				payload["volumes"] = []map[string]any{{"spec": "appdata", "staged": "appdata", "member": "bad/name"}}
			},
			want: "backup pack failed: pack request is invalid",
		},
		{
			name: "duplicate staged name",
			mutate: func(payload map[string]any) {
				payload["volumes"] = []map[string]any{
					{"spec": "appdata", "staged": "appdata", "member": "vol-appdata"},
					{"spec": "appdata", "staged": "appdata", "member": "bind-appdata"},
				}
			},
			want: "backup pack failed: pack request is invalid",
		},
		{
			name: "invalid created timestamp",
			mutate: func(payload map[string]any) {
				payload["created"] = "not-a-time"
				payload["volumes"] = []map[string]any{{"spec": "appdata", "staged": "appdata", "member": "vol-appdata"}}
			},
			want: "backup pack failed: pack request is invalid",
		},
		{
			name: "empty compose",
			mutate: func(payload map[string]any) {
				payload["compose"] = ""
			},
			want: "backup pack failed: pack request is invalid",
		},
		{
			name: "artifact already exists",
			arrange: func(t *testing.T, root string) {
				t.Helper()
				if err := os.MkdirAll(filepath.Join(root, "media", backupArtifactDir), 0o755); err != nil {
					t.Fatal(err)
				}
				name := "media-20261022T080910Z" + backupArtifactSuffix
				if err := os.WriteFile(filepath.Join(root, "media", backupArtifactDir, name), []byte("existing"), 0o600); err != nil {
					t.Fatal(err)
				}
			},
			mutate: func(payload map[string]any) {
				payload["volumes"] = []map[string]any{{"spec": "appdata", "staged": "appdata", "member": "vol-appdata"}}
			},
			want: "backup pack failed: artifact could not be created",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			// Earlier subtests consume the staged archive; every case starts
			// from a fresh one.
			writeStagedVolumeArchive(t, root, "appdata")
			if test.arrange != nil {
				test.arrange(t, root)
			}
			payload := map[string]any{}
			for key, value := range base {
				payload[key] = value
			}
			test.mutate(payload)
			_, err := callBackupPackAction(t, controller, payload)
			if err == nil || err.Error() != test.want {
				t.Fatalf("err = %v want %q", err, test.want)
			}
		})
	}
	if _, err := callBackupPackAction(t, controller, map[string]any{
		"action": backupPackActionPack, "agent_id": "agent-1", "app_id": "Bad_ID",
	}); err == nil || err.Error() != "backup pack failed: pack request is invalid" {
		t.Fatalf("app id err = %v", err)
	}
	if _, err := callBackupPackAction(t, controller, map[string]any{
		"action": "explode", "agent_id": "agent-1", "app_id": "media",
	}); err == nil || err.Error() != `backup-pack action "explode" is unknown` {
		t.Fatalf("action err = %v", err)
	}
	if _, err := controller.Call(context.Background(), "generation-1", pluginCallBackupPackName, []byte("{not-json")); err == nil || err.Error() != "backup pack failed: pack request is invalid" {
		t.Fatalf("payload err = %v", err)
	}
	// Failed packs leave no artifact behind.
	entries, readErr := os.ReadDir(filepath.Join(root, "media", backupArtifactDir))
	if readErr != nil {
		t.Fatal(readErr)
	}
	for _, entry := range entries {
		if entry.Name() == "media-20261022T080910Z"+backupArtifactSuffix {
			continue // pre-arranged by the artifact-exists case
		}
		t.Fatalf("unexpected artifact residue %q", entry.Name())
	}
}

func TestCallBackupPackCleanAndDiscard(t *testing.T) {
	root := t.TempDir()
	workdir := filepath.Join(root, "media")
	if err := os.MkdirAll(filepath.Join(workdir, filepath.FromSlash(pluginsdk.DockerVolumeStagingDir)), 0o755); err != nil {
		t.Fatal(err)
	}
	staged := volumeStagedArchivePath(root, "media", "junk")
	if err := os.WriteFile(staged, []byte("residue"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(workdir, ComposeFileName), []byte("services: {}"), 0o644); err != nil {
		t.Fatal(err)
	}
	artifactDir := filepath.Join(workdir, backupArtifactDir)
	if err := os.MkdirAll(artifactDir, 0o755); err != nil {
		t.Fatal(err)
	}
	artifact := filepath.Join(artifactDir, "media-partial"+backupArtifactSuffix)
	if err := os.WriteFile(artifact, []byte("partial"), 0o600); err != nil {
		t.Fatal(err)
	}
	controller := newCallController(t, root, unusedDockerRunner(t), nil)
	if _, err := callBackupPackAction(t, controller, map[string]any{
		"action": backupPackActionClean, "agent_id": "agent-1", "app_id": "media",
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(workdir, backupStagingDir)); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("staging tree still present: %v", err)
	}
	if _, err := os.Stat(filepath.Join(workdir, ComposeFileName)); err != nil {
		t.Fatalf("compose document removed by clean: %v", err)
	}
	if _, err := callBackupPackAction(t, controller, map[string]any{
		"action": backupPackActionDiscard, "agent_id": "agent-1", "app_id": "media",
		"path": backupArtifactDir + "/media-partial" + backupArtifactSuffix,
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(artifact); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("partial artifact still present: %v", err)
	}
	for _, forbidden := range []string{
		ComposeFileName, "../escape" + backupArtifactSuffix, backupArtifactDir + "/evil.txt", "data/media.tar.zst",
	} {
		if _, err := callBackupPackAction(t, controller, map[string]any{
			"action": backupPackActionDiscard, "agent_id": "agent-1", "app_id": "media", "path": forbidden,
		}); err == nil || err.Error() != "backup pack failed: pack request is invalid" {
			t.Fatalf("discard %q err = %v", forbidden, err)
		}
	}
	if _, err := os.Stat(filepath.Join(workdir, ComposeFileName)); err != nil {
		t.Fatalf("discard escaped the artifact tree: %v", err)
	}
}

type fakeBackupSnapshotStore struct {
	snapshot backupStoreSnapshot
	found    bool
	stored   []backupStoreSnapshot
}

func (fake *fakeBackupSnapshotStore) LoadBackups(context.Context) (backupStoreSnapshot, bool, error) {
	return fake.snapshot, fake.found, nil
}

func (fake *fakeBackupSnapshotStore) StoreBackups(_ context.Context, snapshot backupStoreSnapshot) error {
	fake.snapshot = cloneBackupStoreSnapshot(snapshot)
	fake.found = true
	fake.stored = append(fake.stored, cloneBackupStoreSnapshot(snapshot))
	return nil
}

func backupStoreTestRecord(id string) BackupRecord {
	return BackupRecord{
		ID: id, AppID: "media", OriginAgentID: "agent-1",
		RepositoryID: "primary", ObjectKey: "docker-app/" + id,
		Created: "2026-10-22T08:09:10Z", SizeBytes: 4096, SHA256: backupRunTestSHA256,
	}
}

func TestPersistedBackupStore(t *testing.T) {
	backend := &fakeBackupSnapshotStore{}
	store := newPersistedBackupStore(backend)
	older := backupStoreTestRecord("a")
	older.Created = "2026-10-22T08:00:00Z"
	newer := backupStoreTestRecord("b")
	newer.Created = "2026-10-22T09:00:00Z"
	if err := store.Append(context.Background(), older); err != nil {
		t.Fatal(err)
	}
	if err := store.Append(context.Background(), newer); err != nil {
		t.Fatal(err)
	}
	if err := store.Append(context.Background(), newer); !errors.Is(err, ErrStateConflict) {
		t.Fatalf("duplicate err = %v", err)
	}
	records, err := store.List(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	// List is sorted newest-first.
	if len(records) != 2 || records[0].ID != "b" || records[1].ID != "a" {
		t.Fatalf("records = %#v (want newest-first [b, a])", records)
	}
	record, found, err := store.Get(context.Background(), "b")
	if err != nil || !found || record.ID != "b" {
		t.Fatalf("get = %#v %v %v", record, found, err)
	}
	if _, found, _ := store.Get(context.Background(), "missing"); found {
		t.Fatal("missing record found")
	}
	if err := store.Remove(context.Background(), "a"); err != nil {
		t.Fatal(err)
	}
	if err := store.Remove(context.Background(), "a"); !errors.Is(err, ErrBackupRecordUnknown) {
		t.Fatalf("remove unknown err = %v", err)
	}
	invalid := backupStoreTestRecord("c")
	invalid.RepositoryID = "Bad Repo"
	if err := store.Append(context.Background(), invalid); !errors.Is(err, ErrBackupRecordInvalid) {
		t.Fatalf("invalid err = %v", err)
	}
	if err := store.Append(context.Background(), BackupRecord{ID: "d"}); !errors.Is(err, ErrBackupRecordInvalid) {
		t.Fatalf("empty err = %v", err)
	}
	if len(backend.stored) != 3 {
		t.Fatalf("stored snapshots = %d", len(backend.stored))
	}

	// UpsertMany is idempotent by ID and (RepositoryID, ObjectKey), preserves
	// existing records, and counts invalid/over-cap entries as skipped.
	r1 := backupStoreTestRecord("b")
	r1.Note = "attempted-overwrite"
	rDupObj := backupStoreTestRecord("b-alias")
	rDupObj.ObjectKey = newer.ObjectKey // same (RepositoryID, ObjectKey) as "b"
	rNew := backupStoreTestRecord("c")
	rNew.Created = "2026-10-22T10:00:00Z"
	rBad := BackupRecord{ID: "broken"}
	syncRes, err := store.UpsertMany(context.Background(), []BackupRecord{r1, rDupObj, rNew, rBad})
	if err != nil {
		t.Fatal(err)
	}
	if syncRes.Added != 1 || syncRes.Existing != 2 || syncRes.Skipped != 1 {
		t.Fatalf("upsert result = %#v", syncRes)
	}
	if len(syncRes.Records) != 2 || syncRes.Records[0].ID != "c" || syncRes.Records[1].ID != "b" || syncRes.Records[1].Note != "" {
		t.Fatalf("synced records = %#v", syncRes.Records)
	}

	// The record bound is enforced before any state write.
	full := emptyBackupStoreSnapshot()
	for index := 0; index < MaxBackupRecords; index++ {
		full.Records[fmt.Sprintf("r%03d", index)] = backupStoreTestRecord(fmt.Sprintf("r%03d", index))
	}
	bounded := newPersistedBackupStore(&fakeBackupSnapshotStore{snapshot: full, found: true})
	if err := bounded.Append(context.Background(), backupStoreTestRecord("overflow")); !errors.Is(err, ErrBoundExceeded) {
		t.Fatalf("bound err = %v", err)
	}
	overCapRes, err := bounded.UpsertMany(context.Background(), []BackupRecord{backupStoreTestRecord("overflow")})
	if err != nil || overCapRes.Added != 0 || overCapRes.Skipped != 1 {
		t.Fatalf("over-cap UpsertMany = %#v err=%v", overCapRes, err)
	}
	var nilStore *persistedBackupStore
	if err := nilStore.Append(context.Background(), backupStoreTestRecord("x")); !errors.Is(err, ErrTypedHandlesUnavailable) {
		t.Fatalf("nil store err = %v", err)
	}
}

func TestHostCapabilityRuntimeBackupsStateRoundTrip(t *testing.T) {
	var stored backupStoreSnapshot
	client := hostCallFunc(func(_ context.Context, call pluginsdk.HostRuntimeCall, target any) error {
		var request struct {
			Key   string          `json:"key"`
			Value json.RawMessage `json:"value"`
		}
		if err := json.Unmarshal(call.Payload, &request); err != nil {
			t.Fatalf("payload: %v", err)
		}
		switch call.Operation {
		case "state.get":
			if request.Key != pluginBackupsStateKey {
				t.Fatalf("state.get key = %q", request.Key)
			}
			if stored.Records == nil {
				return copyHostResult(map[string]any{"found": false}, target)
			}
			return copyHostResult(map[string]any{"found": true, "value": stored}, target)
		case "state.put":
			if request.Key != pluginBackupsStateKey {
				t.Fatalf("state.put key = %q", request.Key)
			}
			if err := json.Unmarshal(request.Value, &stored); err != nil {
				t.Fatalf("state.put value: %v", err)
			}
			return copyHostResult(map[string]any{"stored": true}, target)
		default:
			t.Fatalf("operation = %q", call.Operation)
		}
		return nil
	})
	runtime := newHostCapabilityRuntime(client)
	store := newPersistedBackupStore(runtime)
	record := backupStoreTestRecord("media-20261022T080910Z.tar.zst")
	if err := store.Append(context.Background(), record); err != nil {
		t.Fatal(err)
	}
	restored, found, err := runtime.LoadBackups(context.Background())
	if err != nil || !found {
		t.Fatalf("load = %v %v", found, err)
	}
	if len(restored.Records) != 1 || restored.Records[record.ID] != record {
		t.Fatalf("restored = %#v", restored)
	}
	corrupt := hostCallFunc(func(_ context.Context, call pluginsdk.HostRuntimeCall, target any) error {
		return copyHostResult(map[string]any{"found": true, "value": []string{"not-an-object"}}, target)
	})
	if _, _, err := newHostCapabilityRuntime(corrupt).LoadBackups(context.Background()); !errors.Is(err, ErrTypedHandlesUnavailable) {
		t.Fatalf("corrupt err = %v", err)
	}
	invalidRecord := hostCallFunc(func(_ context.Context, call pluginsdk.HostRuntimeCall, target any) error {
		bad := emptyBackupStoreSnapshot()
		bad.Records["x"] = BackupRecord{ID: "x"}
		return copyHostResult(map[string]any{"found": true, "value": bad}, target)
	})
	if _, _, err := newHostCapabilityRuntime(invalidRecord).LoadBackups(context.Background()); !errors.Is(err, ErrTypedHandlesUnavailable) {
		t.Fatalf("invalid record err = %v", err)
	}
}

func TestParseConfigurationBackupSettings(t *testing.T) {
	full := fmt.Sprintf(`{
		"apps": [],
		"backup": {
			"s3_repositories": [
				{
					"id": "primary", "name": "主仓库",
					"endpoint": %q, "region": "us-east-1", "bucket": %q, "prefix": %q,
					"credentials_secret": %q, "is_default": true
				},
				{
					"id": "lan", "name": "内网仓库",
					"endpoint": "http://10.0.0.5:9000", "bucket": "lan-backups"
				}
			]
		}
	}`, testBackupS3Endpoint, testBackupS3Bucket, testBackupS3Prefix, testBackupS3CredentialsReferenceJSON)
	configuration, err := ParseConfiguration([]byte(full))
	if err != nil {
		t.Fatal(err)
	}
	if !configuration.Backup.HasRepositories() || len(configuration.Backup.S3Repositories) != 2 {
		t.Fatalf("backup settings = %#v", configuration.Backup)
	}
	primary, ok := configuration.Backup.RepositoryByID("primary")
	if !ok || primary.Endpoint != testBackupS3Endpoint || primary.Region != "us-east-1" ||
		primary.Bucket != testBackupS3Bucket || primary.Prefix != testBackupS3Prefix ||
		primary.CredentialsSecret != testBackupS3CredentialsReferenceJSON || !primary.IsDefault {
		t.Fatalf("primary repo = %#v ok=%v", primary, ok)
	}
	lan, ok := configuration.Backup.RepositoryByID("lan")
	if !ok || !lan.IsPlaintextHTTP() || lan.IsDefault {
		t.Fatalf("lan repo = %#v ok=%v", lan, ok)
	}
	minimal, err := ParseConfiguration([]byte(`{"apps": []}`))
	if err != nil {
		t.Fatal(err)
	}
	if minimal.Backup.HasRepositories() {
		t.Fatalf("default settings = %#v", minimal.Backup)
	}
	for _, invalid := range []string{
		`{"apps": [], "backup": {"s3": {"endpoint": "https://s3.test", "bucket": "backups"}}}`,
		`{"apps": [], "backup": {"node": {"enabled": true}}}`,
		`{"apps": [], "backup": {"s3_repositories": [{"id": "r1", "name": "R1", "endpoint": "https://s3.test", "bucket": "Invalid"}]}}`,
		`{"apps": [], "backup": {"s3_repositories": [{"id": "r1", "name": "R1", "endpoint": "https://s3.test", "bucket": "backups", "prefix": "bad prefix"}]}}`,
		`{"apps": [], "backup": {"s3_repositories": [{"id": "r1", "name": "R1", "endpoint": "https://s3.test", "bucket": "backups", "credentials_secret": "not-json"}]}}`,
		`{"apps": [], "backup": {"s3_repositories": [{"id": "r1", "name": "R1", "endpoint": "https://s3.test", "bucket": "backups", "unknown": true}]}}`,
	} {
		if _, err := ParseConfiguration([]byte(invalid)); err == nil {
			t.Fatalf("invalid config accepted: %s", invalid)
		}
	}
}

// A volume whose staged archive file name (member plus ".tar") would exceed
// the artifact name budget is rejected during planning, before any host
// dispatch.
func TestRunBackupRejectsStagedNameOverBudget(t *testing.T) {
	long := "v" + strings.Repeat("o", 124) // 125 bytes; staged + ".tar" = 129 > 128.
	runtime, stub := newBackupRunRuntime(t, backupRunTestApp("services:\n  app:\n    image: example/app:1\n    volumes:\n      - "+long+":/data\n"))
	_, err := runtime.RunBackup(context.Background(), "media", backupRunTestRepo(), "")
	if err == nil || !strings.Contains(err.Error(), backupRunStageVolumeInvalid) {
		t.Fatalf("long staged name err = %v", err)
	}
	if len(stub.volumeSpecs) != 0 || len(stub.packPayloads) != 0 || stub.putCount != 0 {
		t.Fatalf("oversize staged name dispatched work")
	}
}

// A second concurrent run of the same app fails fast instead of interleaving
// staging trees of the same workspace.
func TestRunBackupSameAppConcurrentSecondRunFailsFast(t *testing.T) {
	started := make(chan struct{})
	release := make(chan struct{})
	apps := backupRunTestApp(backupRunTestCompose)
	first := &backupRunStub{t: t, apps: apps}
	firstGate := func(_ context.Context, call pluginsdk.HostRuntimeCall, target any) error {
		if call.Operation == pluginsdk.HostRuntimePluginCall {
			request := decodePluginCallRequest(t, call)
			if request.Name == pluginCallVolumeName {
				select {
				case started <- struct{}{}:
				default:
				}
				<-release
			}
		}
		return first.call(context.Background(), call, target)
	}
	firstRuntime := newHostCapabilityRuntime(hostCallFunc(firstGate))
	done := make(chan error, 1)
	go func() {
		_, err := firstRuntime.RunBackup(context.Background(), "media", backupRunTestRepo(), "")
		done <- err
	}()
	<-started
	secondRuntime, second := newBackupRunRuntime(t, apps)
	_, err := secondRuntime.RunBackup(context.Background(), "media", backupRunTestRepo(), "")
	if !errors.Is(err, ErrBackupRunBusy) {
		t.Fatalf("second run err = %v want %v", err, ErrBackupRunBusy)
	}
	if len(second.packPayloads) != 0 || second.putCount != 0 {
		t.Fatalf("busy second run dispatched work")
	}
	close(release)
	if err := <-done; err != nil {
		t.Fatalf("first run err = %v", err)
	}
}

func TestRunBackupWithOptionsStopForConsistencyRestartsOnSuccessAndFailure(t *testing.T) {
	for _, tc := range []struct {
		name        string
		failUpload  bool
		probeFailed bool
		running     bool
		wantStop    int
		wantStart   int
	}{
		{name: "running app stops and restarts on success", running: true, wantStop: 1, wantStart: 1},
		{name: "running app restarts via defer even when upload fails", running: true, failUpload: true, wantStop: 1, wantStart: 1},
		{name: "unknown live state cancels backup", probeFailed: true},
		{name: "already stopped app is never stopped or started", running: false, wantStop: 0, wantStart: 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			apps := backupRunTestApp(backupRunTestCompose)
			stub := &backupRunStub{t: t, apps: apps}
			if tc.failUpload {
				stub.failUpload = errors.New("s3 upload failure")
			}
			var mu sync.Mutex
			var stopCalls, startCalls int
			var stages []string
			runtime := newHostCapabilityRuntime(hostCallFunc(func(ctx context.Context, call pluginsdk.HostRuntimeCall, target any) error {
				if call.Operation == "state.get" {
					var req struct {
						Key string `json:"key"`
					}
					if json.Unmarshal(call.Payload, &req) == nil && req.Key == pluginRuntimeStateKey {
						return copyHostResult(map[string]any{
							"found": true,
							"value": map[string]bool{"media": tc.running},
						}, target)
					}
				}
				if call.Operation == pluginsdk.HostRuntimePluginCall {
					req := decodePluginCallRequest(t, call)
					if req.Name == pluginCallComposeName {
						payload := decodePluginCallInner(t, req)
						switch payload["action"] {
						case "runtime-status":
							if tc.probeFailed {
								return errors.New("disconnected")
							}
							state := RuntimeStateExited
							if tc.running {
								state = RuntimeStateRunning
							}
							return copyHostResult(AppRuntimeObservation{Services: []ServiceRuntimeStatus{{Service: "app", State: state}}}, target)
						case "stop":
							mu.Lock()
							stopCalls++
							mu.Unlock()
							return copyHostResult(map[string]any{"accepted": true}, target)
						case "start":
							mu.Lock()
							startCalls++
							mu.Unlock()
							return copyHostResult(map[string]any{"accepted": true}, target)
						}
					}
				}
				return stub.call(ctx, call, target)
			}))

			_, err := runtime.RunBackupWithOptions(context.Background(), "media", backupRunTestRepo(), "consistency-test", BackupRunOptions{
				StopForConsistency: true,
				OnStage: func(stage string, _ int, _ string) {
					stages = append(stages, stage)
				},
			})
			if tc.probeFailed {
				if err == nil || len(stub.volumeSpecs) != 0 || len(stub.uploadPayloads) != 0 {
					t.Fatal("backup continued without live state")
				}
				return
			}
			if tc.failUpload && err == nil {
				t.Fatal("expected upload failure error")
			}
			if !tc.failUpload && err != nil {
				t.Fatalf("unexpected backup err = %v", err)
			}
			mu.Lock()
			gotStop, gotStart := stopCalls, startCalls
			mu.Unlock()
			if gotStop != tc.wantStop || gotStart != tc.wantStart {
				t.Fatalf("stop=%d start=%d, want %d/%d", gotStop, gotStart, tc.wantStop, tc.wantStart)
			}
			if len(stages) == 0 {
				t.Fatal("expected stage progress callbacks")
			}
		})
	}
}

func TestSelectExpiredBackupsAlwaysPreservesNewestAndHonorsLimits(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC)
	records := []BackupRecord{
		{ID: "media-3", AppID: "media", Created: "2026-12-10T00:00:00Z"},
		{ID: "media-1", AppID: "media", Created: "2026-11-01T00:00:00Z"},
		{ID: "media-4", AppID: "media", Created: "2026-12-15T00:00:00Z"},
		{ID: "media-2", AppID: "media", Created: "2026-12-01T00:00:00Z"},
		{ID: "other-1", AppID: "other", Created: "2025-01-01T00:00:00Z"},
	}

	// KeepLast=2 keeps media-4 and media-3; expires media-2 and media-1; ignores other-1.
	expired := SelectExpiredBackups(records, "media", BackupRetentionPolicy{KeepLast: 2}, now)
	if len(expired) != 2 || expired[0].ID != "media-2" || expired[1].ID != "media-1" {
		t.Fatalf("keep_last=2 expired = %#v", expired)
	}

	// MaxAgeDays=1 would expire everything by age, but newest (media-4) MUST be preserved.
	expiredAge := SelectExpiredBackups(records, "media", BackupRetentionPolicy{MaxAgeDays: 1}, now)
	if len(expiredAge) != 3 {
		t.Fatalf("max_age_days=1 expired count = %d (%#v), want 3 (preserving newest)", len(expiredAge), expiredAge)
	}
	for _, rec := range expiredAge {
		if rec.ID == "media-4" {
			t.Fatal("newest valid snapshot media-4 must never be pruned")
		}
	}

	// Single record is never pruned even with aggressive limits.
	single := SelectExpiredBackups(records[:1], "media", BackupRetentionPolicy{KeepLast: 1, MaxAgeDays: 1}, now)
	if len(single) != 0 {
		t.Fatalf("single record should not be pruned: %#v", single)
	}
}

type pruneTestBackupRuntime struct {
	records   []BackupRecord
	listErr   error
	deleteErr map[string]error
	deleted   []string
}

func (p *pruneTestBackupRuntime) ListBackups(context.Context) ([]BackupRecord, error) {
	if p.listErr != nil {
		return nil, p.listErr
	}
	return append([]BackupRecord(nil), p.records...), nil
}

func (p *pruneTestBackupRuntime) GetBackup(context.Context, string) (BackupRecord, bool, error) {
	return BackupRecord{}, false, nil
}

func (p *pruneTestBackupRuntime) RunBackup(context.Context, string, BackupS3Repository, string) (BackupRecord, error) {
	return BackupRecord{}, nil
}

func (p *pruneTestBackupRuntime) RestoreBackup(context.Context, string, string, string, string, BackupSettings) (App, error) {
	return App{}, nil
}

func (p *pruneTestBackupRuntime) DeleteBackup(_ context.Context, recordID, _, _ string, _ bool, _ BackupSettings) error {
	if err := p.deleteErr[recordID]; err != nil {
		return err
	}
	p.deleted = append(p.deleted, recordID)
	return nil
}

func (p *pruneTestBackupRuntime) TestS3Repository(context.Context, string, BackupS3Repository) error {
	return nil
}

func (p *pruneTestBackupRuntime) SyncS3Repository(context.Context, string, BackupS3Repository) (BackupSyncResult, error) {
	return BackupSyncResult{}, nil
}

func (p *pruneTestBackupRuntime) StoreInstanceConfig(context.Context, json.RawMessage) error {
	return nil
}

func TestPruneBackupsPropagatesListAndDeleteErrors(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC)

	// 1. ListBackups error must not be swallowed.
	listFail := &pruneTestBackupRuntime{listErr: errors.New("s3 list failed password=topsecret")}
	res, err := PruneBackups(context.Background(), listFail, BackupSettings{}, "media", "agent-1", BackupRetentionPolicy{KeepLast: 1}, now)
	if err == nil || !res.HasFailures() || res.ListError == "" || strings.Contains(res.ListError, "topsecret") {
		t.Fatalf("expected redacted list error, res=%#v err=%v", res, err)
	}

	// 2. Partial DeleteBackup error must record Failed IDs, keep Deleted IDs, and preserve newest.
	partial := &pruneTestBackupRuntime{
		records: []BackupRecord{
			{ID: "media-3", AppID: "media", OriginAgentID: "agent-1", Created: "2026-12-17T00:00:00Z"},
			{ID: "media-2", AppID: "media", OriginAgentID: "agent-1", Created: "2026-12-16T00:00:00Z"},
			{ID: "media-1", AppID: "media", OriginAgentID: "agent-1", Created: "2026-12-15T00:00:00Z"},
		},
		deleteErr: map[string]error{
			"media-2": errors.New("s3 delete access denied Bearer secret-token"),
		},
	}
	res, err = PruneBackups(context.Background(), partial, BackupSettings{}, "media", "agent-1", BackupRetentionPolicy{KeepLast: 1}, now)
	if err == nil || !res.HasFailures() {
		t.Fatalf("expected prune error, res=%#v err=%v", res, err)
	}
	if len(res.Deleted) != 1 || res.Deleted[0] != "media-1" {
		t.Fatalf("Deleted = %#v, want [media-1]", res.Deleted)
	}
	if len(res.Failed) != 1 || res.Failed[0] != "media-2" {
		t.Fatalf("Failed = %#v, want [media-2]", res.Failed)
	}
	if res.Kept != 2 {
		t.Fatalf("Kept = %d, want 2 (media-3 + failed media-2)", res.Kept)
	}
	for _, msg := range res.Errors {
		if strings.Contains(msg, "secret-token") {
			t.Fatalf("secret leaked in prune error: %q", msg)
		}
	}
}
