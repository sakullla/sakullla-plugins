package dockerapp

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
	pluginsdk "github.com/sakullla/nginx-reverse-emby/plugin-sdk/go"
)

// Agent execution-face S3 backup repository I/O. The control plane persists
// only a ScopedSecretReference string (backup.s3_repositories[].credentials_secret);
// the execution face resolves it through the scoped-secret Host transport and
// materializes credentials only inside ManagedSecretMaterial.WithBytes. The
// transient copy is wiped when the callback returns, and no path forwards
// endpoint free text, so credentials never reach config, state, logs, or call
// responses - not even failure messages.

const pluginCallBackupS3Name = "backup-s3"

// backupSecretScope mirrors plugin.yaml's secret-scope:docker-app-backup grant.
const backupSecretScope = "docker-app-backup"

const (
	// backupS3SecretIDPrefix namespaces per-repository scoped secrets.
	backupS3SecretIDPrefix = "backup-s3-"
	// backupS3ProbeSecretID holds transient credentials during unsaved
	// connection tests so plaintext credentials never cross plugin.call.
	backupS3ProbeSecretID = "backup-s3-probe"
)

const (
	backupSidecarSuffix   = ".meta.json"
	backupSidecarVersion  = 1
	backupSidecarMaxBytes = 16 << 10
)

const (
	backupS3ActionUpload   = "upload"
	backupS3ActionDownload = "download"
	backupS3ActionDelete   = "delete"
	backupS3ActionList     = "list"
	backupS3ActionTest     = "test"
	backupS3ActionPutMeta  = "put-meta"
	backupS3ActionSync     = "sync"
)

// Failure stages. They are plugin-owned closed strings: server message bodies
// are never forwarded because a faulty endpoint could echo submitted
// credentials in them.
const (
	s3StageUnconfigured        = "destination is not configured"
	s3StageMissingCredential   = "credentials secret is missing"
	s3StageInvalidCredential   = "credentials secret is invalid"
	s3StageCredentialUnread    = "credentials secret could not be read"
	s3StageCredentialRejected  = "credentials were rejected"
	s3StageInvalidEndpoint     = "destination endpoint is invalid"
	s3StageInvalidConfig       = "destination configuration is invalid"
	s3StageAccessDenied        = "access was denied"
	s3StageEndpointUnreachable = "endpoint is unreachable"
	s3StagePartFailed          = "multipart upload failed partway"
	s3StageObjectMissing       = "object was not found"
	s3StageBucketMissing       = "destination bucket was not found"
	s3StageChecksum            = "object checksum mismatch"
	s3StageLocalFile           = "workspace file is unavailable"
	s3StageUnavailable         = "scoped secret transport is unavailable"
	s3StageTimeout             = "operation timed out"
	s3StageFailed              = "operation failed"
)

var (
	// ErrBackupS3Unconfigured lets callers gate dispatch on a missing S3
	// destination (empty endpoint or bucket).
	ErrBackupS3Unconfigured = errors.New(s3StageUnconfigured)
	// ErrBackupS3CredentialsMissing lets callers gate dispatch on a missing
	// credentials reference.
	ErrBackupS3CredentialsMissing = errors.New(s3StageMissingCredential)
)

const (
	backupS3TransferTimeout = 15 * time.Minute
	backupS3ControlTimeout  = 30 * time.Second
	backupS3SyncTimeout     = 25 * time.Second
	backupS3AbortTimeout    = 10 * time.Second
	backupS3MaxListEntries  = 1024
)

var (
	// backupS3PartSize bounds one multipart chunk. Tests shrink it to force
	// the multipart path with small fixtures.
	backupS3PartSize int64 = 64 << 20
	// backupS3HTTPTransport is injectable for tests, following the
	// imageTagHTTPClient precedent; nil keeps the minio default transport.
	backupS3HTTPTransport http.RoundTripper
)

var (
	backupS3BucketPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9.-]{1,61}[a-z0-9]$`)
	backupS3PrefixPattern = regexp.MustCompile(`^[A-Za-z0-9._/-]{1,512}$`)
)

// ScopedSecretSource delivers scoped secret material through the
// authenticated Host transport (secret.scoped).
type ScopedSecretSource interface {
	ScopedSecret(context.Context, pluginsdk.ScopedSecretRequest) (pluginsdk.ScopedSecretResponse, error)
}

func backupS3RandomHex(numBytes int) (string, error) {
	buf := make([]byte, numBytes)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
}

// backupS3NewRepoSecretID allocates a fresh unique scoped-secret ID for a new
// S3 repository so deleted or failed-to-save repo IDs never collide with
// existing Host scoped-secret records.
func backupS3NewRepoSecretID(repoID string) (string, error) {
	suffix, err := backupS3RandomHex(6)
	if err != nil {
		return "", err
	}
	return backupS3SecretIDPrefix + strings.TrimSpace(repoID) + "-" + suffix, nil
}

// backupS3NewProbeSecretID allocates a fresh unique scoped-secret ID for one
// pre-save connection test so concurrent tests and restarts never collide.
func backupS3NewProbeSecretID() (string, error) {
	suffix, err := backupS3RandomHex(8)
	if err != nil {
		return "", err
	}
	return backupS3ProbeSecretID + "-" + suffix, nil
}

func backupSidecarObjectKey(artifactKey string) string {
	return strings.TrimSpace(artifactKey) + backupSidecarSuffix
}

// BackupSidecarMeta is the lightweight self-describing metadata JSON written
// alongside every uploaded .tar.zst artifact (<artifact_key>.meta.json) so S3
// remote sync can rediscover snapshots independently of control-plane state.
type BackupSidecarMeta struct {
	Version        int    `json:"version"`
	ID             string `json:"id"`
	AppID          string `json:"app_id"`
	OriginAgentID  string `json:"origin_agent_id"`
	Created        string `json:"created"`
	SizeBytes      int64  `json:"size_bytes"`
	SHA256         string `json:"sha256"`
	Note           string `json:"note,omitempty"`
	ObjectKey      string `json:"object_key"`
	ComposePreview string `json:"compose_preview,omitempty"`
}

func (meta BackupSidecarMeta) Validate() error {
	if meta.Version != backupSidecarVersion {
		return ErrBackupRecordInvalid
	}
	if !boundedText(meta.ID, 160) || !validID(meta.AppID) || !validAgentID(meta.OriginAgentID) {
		return ErrBackupRecordInvalid
	}
	if _, err := time.Parse(time.RFC3339, meta.Created); err != nil {
		return ErrBackupRecordInvalid
	}
	if meta.SizeBytes <= 0 || !sha256Hex(meta.SHA256) {
		return ErrBackupRecordInvalid
	}
	if !validBackupNote(meta.Note) || !safeBackupObjectKey(meta.ObjectKey) {
		return ErrBackupRecordInvalid
	}
	if len(meta.ComposePreview) > MaxBackupComposePreviewBytes {
		return ErrBackupRecordInvalid
	}
	return nil
}

type backupS3CallRequest struct {
	Action            string             `json:"action"`
	AgentID           string             `json:"agent_id"`
	AppID             string             `json:"app_id,omitempty"`
	WorkDir           string             `json:"workdir,omitempty"`
	RepositoryID      string             `json:"repository_id,omitempty"`
	Endpoint          string             `json:"endpoint"`
	Region            string             `json:"region,omitempty"`
	Bucket            string             `json:"bucket"`
	Prefix            string             `json:"prefix,omitempty"`
	CredentialsSecret string             `json:"credentials_secret"`
	Object            string             `json:"object,omitempty"`
	ObjectKey         string             `json:"object_key,omitempty"`
	DeleteMeta        bool               `json:"delete_meta,omitempty"`
	Path              string             `json:"path,omitempty"`
	SHA256            string             `json:"sha256,omitempty"`
	Meta              *BackupSidecarMeta `json:"meta,omitempty"`
}

type backupS3ObjectEntry struct {
	Key          string `json:"key"`
	Size         int64  `json:"size"`
	LastModified string `json:"last_modified,omitempty"`
}

type backupS3Destination struct {
	host      string
	secure    bool
	region    string
	bucket    string
	prefix    string
	reference pluginsdk.ScopedSecretReference
}

// callBackupS3 is the Agent execution-face entry for S3 repository I/O. The
// request carries the destination parameters (only reference strings, never
// material) and one operation; local file paths are workspace-relative.
// Repository- and object-level operations (test, list, put-meta, delete, sync)
// do not require AppID.
func (controller *Controller) callBackupS3(ctx context.Context, payload []byte) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	var request backupS3CallRequest
	if err := json.Unmarshal(payload, &request); err != nil {
		return nil, errors.New("backup-s3 payload is invalid")
	}
	action := strings.TrimSpace(request.Action)
	switch action {
	case backupS3ActionUpload, backupS3ActionDownload:
		if !validID(request.AppID) {
			return nil, errors.New("backup-s3 app id is invalid")
		}
	case backupS3ActionDelete, backupS3ActionList, backupS3ActionTest, backupS3ActionPutMeta, backupS3ActionSync:
	default:
		return nil, fmt.Errorf("backup-s3 action %q is unknown", action)
	}
	destination, stage := parseBackupS3Destination(request.Endpoint, request.Region, request.Bucket, request.Prefix, request.CredentialsSecret)
	if stage != "" {
		switch stage {
		case s3StageUnconfigured:
			return nil, fmt.Errorf("backup-s3 %s failed: %w", action, ErrBackupS3Unconfigured)
		case s3StageMissingCredential:
			return nil, fmt.Errorf("backup-s3 %s failed: %w", action, ErrBackupS3CredentialsMissing)
		default:
			return nil, backupS3Failure(action, stage)
		}
	}
	switch action {
	case backupS3ActionUpload:
		return controller.backupS3Upload(ctx, destination, request)
	case backupS3ActionDownload:
		return controller.backupS3Download(ctx, destination, request)
	case backupS3ActionDelete:
		return controller.backupS3Delete(ctx, destination, request)
	case backupS3ActionTest:
		return controller.backupS3Test(ctx, destination)
	case backupS3ActionPutMeta:
		return controller.backupS3PutMeta(ctx, destination, request)
	case backupS3ActionSync:
		return controller.backupS3Sync(ctx, destination, request)
	default:
		return controller.backupS3List(ctx, destination, request)
	}
}

// parseBackupS3Destination validates the destination wire fields. An empty
// endpoint or bucket is the explicit "not configured" gate; an empty
// credentials reference is the explicit "credentials missing" gate.
func parseBackupS3Destination(endpoint, region, bucket, prefix, credentials string) (backupS3Destination, string) {
	endpoint = strings.TrimSpace(endpoint)
	bucket = strings.TrimSpace(bucket)
	if endpoint == "" || bucket == "" {
		return backupS3Destination{}, s3StageUnconfigured
	}
	if strings.TrimSpace(credentials) == "" {
		return backupS3Destination{}, s3StageMissingCredential
	}
	host, secure, ok := backupS3EndpointHost(endpoint)
	if !ok {
		return backupS3Destination{}, s3StageInvalidEndpoint
	}
	region = strings.TrimSpace(region)
	if region != "" && !backupS3RegionPattern.MatchString(region) {
		return backupS3Destination{}, s3StageInvalidConfig
	}
	prefix = strings.Trim(strings.TrimSpace(prefix), "/")
	if !backupS3BucketPattern.MatchString(bucket) || validateBackupS3Prefix(prefix) != nil {
		return backupS3Destination{}, s3StageInvalidConfig
	}
	reference, ok := decodeBackupS3Reference(credentials)
	if !ok {
		return backupS3Destination{}, s3StageInvalidCredential
	}
	return backupS3Destination{
		host: host, secure: secure, region: region,
		bucket: bucket, prefix: prefix, reference: reference,
	}, ""
}

// backupS3EndpointHost accepts https:// and plaintext http:// endpoints without
// user, query, fragment, or base path; the returned host is the minio endpoint
// (host[:port]) and secure reflects the scheme.
func backupS3EndpointHost(endpoint string) (string, bool, bool) {
	parsed, err := url.Parse(endpoint)
	if err != nil || parsed.Host == "" {
		return "", false, false
	}
	var secure bool
	switch parsed.Scheme {
	case "https":
		secure = true
	case "http":
		secure = false
	default:
		return "", false, false
	}
	if parsed.User != nil || parsed.RawQuery != "" || parsed.Fragment != "" || parsed.Opaque != "" {
		return "", false, false
	}
	if p := strings.TrimSuffix(parsed.Path, "/"); p != "" {
		return "", false, false
	}
	return parsed.Host, secure, true
}

// decodeBackupS3Reference accepts a JSON-encoded ScopedSecretReference bound
// to this plugin's backup scope.
func decodeBackupS3Reference(credentials string) (pluginsdk.ScopedSecretReference, bool) {
	var reference pluginsdk.ScopedSecretReference
	if json.Unmarshal([]byte(credentials), &reference) != nil {
		return pluginsdk.ScopedSecretReference{}, false
	}
	if reference.Validate() != nil || reference.Scope != backupSecretScope {
		return pluginsdk.ScopedSecretReference{}, false
	}
	return reference, true
}

func (controller *Controller) backupS3Test(ctx context.Context, destination backupS3Destination) ([]byte, error) {
	listPrefix := destination.prefix
	if listPrefix != "" {
		listPrefix += "/"
	}
	stage := controller.withBackupS3Client(ctx, destination, backupS3ControlTimeout, func(opCtx context.Context, client *minio.Client) string {
		exists, err := client.BucketExists(opCtx, destination.bucket)
		if err == nil {
			if !exists {
				return s3StageBucketMissing
			}
			return ""
		}
		classified := classifyBackupS3Error(err)
		if classified != s3StageAccessDenied {
			return classified
		}
		// Some IAM policies deny HeadBucket while permitting prefix-scoped
		// ListObjectsV2. Probe a single key under prefix before rejecting.
		listCtx, cancel := context.WithCancel(opCtx)
		defer cancel()
		for object := range client.ListObjects(listCtx, destination.bucket, minio.ListObjectsOptions{Prefix: listPrefix, MaxKeys: 1}) {
			if object.Err != nil {
				return classifyBackupS3Error(object.Err)
			}
			cancel()
			break
		}
		return ""
	})
	if stage != "" {
		return nil, backupS3Failure(backupS3ActionTest, stage)
	}
	return json.Marshal(map[string]any{
		"ok":     true,
		"secure": destination.secure,
		"bucket": destination.bucket,
	})
}

func (controller *Controller) backupS3Upload(ctx context.Context, destination backupS3Destination, request backupS3CallRequest) ([]byte, error) {
	key, ok := backupS3ObjectKey(destination.prefix, request.Object)
	if !ok {
		return nil, backupS3Failure(backupS3ActionUpload, s3StageInvalidConfig)
	}
	_, resolved, err := resolveWorkspaceFilePath(controller.callWorkDirRoot(request.WorkDir), request.AppID, request.Path)
	if err != nil {
		return nil, backupS3Failure(backupS3ActionUpload, s3StageLocalFile)
	}
	info, err := os.Lstat(resolved)
	if err != nil || info.Mode()&os.ModeSymlink != 0 || !info.Mode().IsRegular() {
		return nil, backupS3Failure(backupS3ActionUpload, s3StageLocalFile)
	}
	file, err := os.Open(resolved)
	if err != nil {
		return nil, backupS3Failure(backupS3ActionUpload, s3StageLocalFile)
	}
	defer file.Close()
	stage := controller.withBackupS3Client(ctx, destination, backupS3TransferTimeout, func(opCtx context.Context, client *minio.Client) string {
		return backupS3PutObject(opCtx, minio.Core{Client: client}, file, info.Size(), destination.bucket, key)
	})
	if stage != "" {
		return nil, backupS3Failure(backupS3ActionUpload, stage)
	}
	digest, size, err := hashFileContents(resolved)
	if err != nil {
		return nil, backupS3Failure(backupS3ActionUpload, s3StageFailed)
	}
	return json.Marshal(map[string]any{"accepted": true, "object": key, "size": size, "sha256": digest})
}

func (controller *Controller) backupS3PutMeta(ctx context.Context, destination backupS3Destination, request backupS3CallRequest) ([]byte, error) {
	if request.Meta == nil || request.Meta.Validate() != nil {
		return nil, backupS3Failure(backupS3ActionPutMeta, s3StageInvalidConfig)
	}
	key, ok := resolveBackupS3Key(destination.prefix, request.ObjectKey, request.Object)
	if !ok {
		key = backupSidecarObjectKey(request.Meta.ObjectKey)
		ok = safeBackupObjectKey(key)
	}
	if !ok || !strings.HasSuffix(key, backupSidecarSuffix) {
		return nil, backupS3Failure(backupS3ActionPutMeta, s3StageInvalidConfig)
	}
	encoded, err := json.Marshal(request.Meta)
	if err != nil || len(encoded) > backupSidecarMaxBytes {
		return nil, backupS3Failure(backupS3ActionPutMeta, s3StageInvalidConfig)
	}
	stage := controller.withBackupS3Client(ctx, destination, backupS3ControlTimeout, func(opCtx context.Context, client *minio.Client) string {
		if _, err := client.PutObject(opCtx, destination.bucket, key, bytes.NewReader(encoded), int64(len(encoded)), minio.PutObjectOptions{ContentType: "application/json"}); err != nil {
			return classifyBackupS3Error(err)
		}
		return ""
	})
	if stage != "" {
		return nil, backupS3Failure(backupS3ActionPutMeta, stage)
	}
	return json.Marshal(map[string]any{"accepted": true, "object": key})
}

// backupS3PutObject stores one artifact. Files above the part size upload as
// an explicit multipart upload; any part failure aborts the whole upload so no
// completed object record remains at the destination.
func backupS3PutObject(ctx context.Context, core minio.Core, file *os.File, size int64, bucket, key string) string {
	if size < backupS3PartSize {
		if _, err := core.PutObject(ctx, bucket, key, file, size, "", "", minio.PutObjectOptions{}); err != nil {
			return classifyBackupS3Error(err)
		}
		return ""
	}
	uploadID, err := core.NewMultipartUpload(ctx, bucket, key, minio.PutObjectOptions{})
	if err != nil {
		return classifyBackupS3Error(err)
	}
	committed := false
	defer func() {
		if committed {
			return
		}
		abortCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), backupS3AbortTimeout)
		defer cancel()
		_ = core.AbortMultipartUpload(abortCtx, bucket, key, uploadID)
	}()
	parts := make([]minio.CompletePart, 0, (size+backupS3PartSize-1)/backupS3PartSize)
	for offset := int64(0); offset < size; offset += backupS3PartSize {
		chunkSize := min(backupS3PartSize, size-offset)
		part, err := core.PutObjectPart(ctx, bucket, key, uploadID, len(parts)+1, io.NewSectionReader(file, offset, chunkSize), chunkSize, minio.PutObjectPartOptions{})
		if err != nil {
			return s3StagePartFailed
		}
		parts = append(parts, minio.CompletePart{PartNumber: len(parts) + 1, ETag: part.ETag})
	}
	if _, err := core.CompleteMultipartUpload(ctx, bucket, key, uploadID, parts, minio.PutObjectOptions{}); err != nil {
		return classifyBackupS3Error(err)
	}
	committed = true
	return ""
}

func (controller *Controller) backupS3Download(ctx context.Context, destination backupS3Destination, request backupS3CallRequest) ([]byte, error) {
	key, ok := resolveBackupS3Key(destination.prefix, request.ObjectKey, request.Object)
	if !ok {
		return nil, backupS3Failure(backupS3ActionDownload, s3StageInvalidConfig)
	}
	expected := strings.TrimSpace(request.SHA256)
	if expected != "" && !sha256Hex(expected) {
		return nil, backupS3Failure(backupS3ActionDownload, s3StageChecksum)
	}
	workdir, resolved, err := resolveWorkspaceFilePath(controller.callWorkDirRoot(request.WorkDir), request.AppID, request.Path)
	if err != nil {
		return nil, backupS3Failure(backupS3ActionDownload, s3StageLocalFile)
	}
	var digest string
	var size int64
	stage := controller.withBackupS3Client(ctx, destination, backupS3TransferTimeout, func(opCtx context.Context, client *minio.Client) string {
		return backupS3FetchObject(opCtx, minio.Core{Client: client}, destination.bucket, key, resolved, expected, &digest, &size)
	})
	if stage != "" {
		return nil, backupS3Failure(backupS3ActionDownload, stage)
	}
	display, err := workspaceDisplayPath(workdir, resolved)
	if err != nil {
		return nil, backupS3Failure(backupS3ActionDownload, s3StageLocalFile)
	}
	return json.Marshal(map[string]any{"accepted": true, "path": display, "size": size, "sha256": digest})
}

// backupS3FetchObject streams one object into a staging file next to the
// destination, verifies the optional digest, and only then renames it into
// place so a failed download leaves no partial file behind.
func backupS3FetchObject(ctx context.Context, core minio.Core, bucket, key, resolved, expected string, digest *string, size *int64) string {
	reader, _, _, err := core.GetObject(ctx, bucket, key, minio.GetObjectOptions{})
	if err != nil {
		return classifyBackupS3Error(err)
	}
	defer reader.Close()
	if err := os.MkdirAll(filepath.Dir(resolved), 0o755); err != nil {
		return s3StageLocalFile
	}
	temporary, err := os.CreateTemp(filepath.Dir(resolved), ".s3-download-*")
	if err != nil {
		return s3StageLocalFile
	}
	tempName := temporary.Name()
	committed := false
	defer func() {
		if !committed {
			_ = os.Remove(tempName)
		}
	}()
	hasher := sha256.New()
	written, err := io.Copy(io.MultiWriter(temporary, hasher), reader)
	closeErr := temporary.Close()
	if err != nil {
		return classifyBackupS3Error(err)
	}
	if closeErr != nil {
		return s3StageLocalFile
	}
	*digest = hex.EncodeToString(hasher.Sum(nil))
	*size = written
	if expected != "" && *digest != expected {
		return s3StageChecksum
	}
	if err := os.Rename(tempName, resolved); err != nil {
		return s3StageLocalFile
	}
	committed = true
	return ""
}

func (controller *Controller) backupS3Delete(ctx context.Context, destination backupS3Destination, request backupS3CallRequest) ([]byte, error) {
	key, ok := resolveBackupS3Key(destination.prefix, request.ObjectKey, request.Object)
	if !ok {
		return nil, backupS3Failure(backupS3ActionDelete, s3StageInvalidConfig)
	}
	stage := controller.withBackupS3Client(ctx, destination, backupS3ControlTimeout, func(opCtx context.Context, client *minio.Client) string {
		if err := client.RemoveObject(opCtx, destination.bucket, key, minio.RemoveObjectOptions{}); err != nil {
			classified := classifyBackupS3Error(err)
			if classified != s3StageObjectMissing {
				return classified
			}
		}
		if request.DeleteMeta && !strings.HasSuffix(key, backupSidecarSuffix) {
			metaKey := backupSidecarObjectKey(key)
			if err := client.RemoveObject(opCtx, destination.bucket, metaKey, minio.RemoveObjectOptions{}); err != nil {
				classified := classifyBackupS3Error(err)
				if classified != s3StageObjectMissing {
					return classified
				}
			}
		}
		return ""
	})
	if stage != "" {
		return nil, backupS3Failure(backupS3ActionDelete, stage)
	}
	return json.Marshal(map[string]any{"accepted": true, "object": key})
}

func (controller *Controller) backupS3List(ctx context.Context, destination backupS3Destination, _ backupS3CallRequest) ([]byte, error) {
	prefix := destination.prefix
	if prefix != "" {
		prefix += "/"
	}
	entries := []backupS3ObjectEntry{}
	stage := controller.withBackupS3Client(ctx, destination, backupS3ControlTimeout, func(opCtx context.Context, client *minio.Client) string {
		for object := range client.ListObjects(opCtx, destination.bucket, minio.ListObjectsOptions{Prefix: prefix, Recursive: true}) {
			if object.Err != nil {
				return classifyBackupS3Error(object.Err)
			}
			entries = append(entries, backupS3ObjectEntry{
				Key: object.Key, Size: object.Size,
				LastModified: object.LastModified.UTC().Format(time.RFC3339),
			})
			if len(entries) >= backupS3MaxListEntries {
				break
			}
		}
		return ""
	})
	if stage != "" {
		return nil, backupS3Failure(backupS3ActionList, stage)
	}
	return json.Marshal(map[string]any{"objects": entries})
}

func (controller *Controller) backupS3Sync(ctx context.Context, destination backupS3Destination, request backupS3CallRequest) ([]byte, error) {
	repoID := strings.TrimSpace(request.RepositoryID)
	if repoID != "" && !validBackupRepoID(repoID) {
		return nil, backupS3Failure(backupS3ActionSync, s3StageInvalidConfig)
	}
	prefix := destination.prefix
	if prefix != "" {
		prefix += "/"
	}
	records := []BackupRecord{}
	skipped := 0
	stage := controller.withBackupS3Client(ctx, destination, backupS3SyncTimeout, func(opCtx context.Context, client *minio.Client) string {
		artifacts := map[string]int64{}
		sidecars := map[string]int64{}
		listed := 0
		for object := range client.ListObjects(opCtx, destination.bucket, minio.ListObjectsOptions{Prefix: prefix, Recursive: true}) {
			if object.Err != nil {
				return classifyBackupS3Error(object.Err)
			}
			listed++
			switch {
			case strings.HasSuffix(object.Key, backupSidecarSuffix):
				sidecars[object.Key] = object.Size
			case strings.HasSuffix(object.Key, backupArtifactSuffix):
				artifacts[object.Key] = object.Size
			}
			if listed >= backupS3MaxListEntries {
				break
			}
		}
		sidecarKeys := make([]string, 0, len(sidecars))
		for key := range sidecars {
			sidecarKeys = append(sidecarKeys, key)
		}
		sort.Strings(sidecarKeys)
		matchedArtifacts := make(map[string]struct{}, len(sidecarKeys))
		core := minio.Core{Client: client}
		for _, sidecarKey := range sidecarKeys {
			if opCtx.Err() != nil {
				return s3StageTimeout
			}
			artifactKey := strings.TrimSuffix(sidecarKey, backupSidecarSuffix)
			artifactSize, hasArtifact := artifacts[artifactKey]
			if !hasArtifact || !strings.HasSuffix(artifactKey, backupArtifactSuffix) {
				skipped++
				continue
			}
			matchedArtifacts[artifactKey] = struct{}{}
			if len(records) >= MaxBackupRecords {
				skipped++
				continue
			}
			if sidecars[sidecarKey] <= 0 || sidecars[sidecarKey] > backupSidecarMaxBytes {
				skipped++
				continue
			}
			meta, fetchErr := fetchBackupS3Sidecar(opCtx, core, destination.bucket, sidecarKey)
			if fetchErr != nil {
				if errors.Is(fetchErr, context.DeadlineExceeded) || errors.Is(fetchErr, context.Canceled) || opCtx.Err() != nil {
					return s3StageTimeout
				}
				skipped++
				continue
			}
			if meta.Validate() != nil || meta.SizeBytes != artifactSize || strings.TrimPrefix(meta.ObjectKey, "/") != artifactKey {
				skipped++
				continue
			}
			record := BackupRecord{
				ID:             strings.TrimSpace(meta.ID),
				AppID:          strings.TrimSpace(meta.AppID),
				OriginAgentID:  strings.TrimSpace(meta.OriginAgentID),
				RepositoryID:   repoID,
				ObjectKey:      artifactKey,
				Created:        strings.TrimSpace(meta.Created),
				SizeBytes:      meta.SizeBytes,
				SHA256:         strings.ToLower(strings.TrimSpace(meta.SHA256)),
				Note:           strings.TrimSpace(meta.Note),
				ComposePreview: sanitizeBoundedComposePreview(meta.ComposePreview, MaxBackupComposePreviewBytes),
			}
			if repoID != "" && record.Validate() != nil {
				skipped++
				continue
			}
			records = append(records, record)
		}
		for artifactKey := range artifacts {
			if _, matched := matchedArtifacts[artifactKey]; !matched {
				skipped++
			}
		}
		return ""
	})
	if stage != "" {
		return nil, backupS3Failure(backupS3ActionSync, stage)
	}
	return json.Marshal(map[string]any{"records": records, "skipped": skipped})
}

func fetchBackupS3Sidecar(ctx context.Context, core minio.Core, bucket, key string) (BackupSidecarMeta, error) {
	if err := ctx.Err(); err != nil {
		return BackupSidecarMeta{}, err
	}
	reader, _, _, err := core.GetObject(ctx, bucket, key, minio.GetObjectOptions{})
	if err != nil {
		return BackupSidecarMeta{}, err
	}
	defer reader.Close()
	raw, err := io.ReadAll(io.LimitReader(reader, backupSidecarMaxBytes+1))
	if err != nil {
		return BackupSidecarMeta{}, err
	}
	if len(raw) == 0 || len(raw) > backupSidecarMaxBytes {
		return BackupSidecarMeta{}, ErrBackupRecordInvalid
	}
	var meta BackupSidecarMeta
	if err := json.Unmarshal(raw, &meta); err != nil {
		return BackupSidecarMeta{}, ErrBackupRecordInvalid
	}
	return meta, nil
}

// withBackupS3Client resolves the destination credentials through the scoped
// secret transport and runs the operation with a transiently materialized
// client. Credentials exist only inside the WithBytes callback: the transient
// copy is wiped when it returns and nothing derived from it is retained,
// logged, or returned.
func (controller *Controller) withBackupS3Client(ctx context.Context, destination backupS3Destination, timeout time.Duration, run func(context.Context, *minio.Client) string) string {
	if controller == nil || controller.backupSecrets == nil {
		return s3StageUnavailable
	}
	request, err := backupS3SecretRequest(destination.reference, controller.backupS3Generation())
	if err != nil {
		return s3StageCredentialUnread
	}
	opCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	response, err := controller.backupSecrets.ScopedSecret(opCtx, request)
	if err != nil || response.Material == nil {
		return s3StageCredentialUnread
	}
	defer response.Material.Close()
	var stage string
	if err := response.Material.WithBytes(func(value []byte) error {
		accessKey, secretKey, credentialErr := parseBackupS3Credentials(value)
		if credentialErr != nil {
			stage = s3StageInvalidCredential
			return nil
		}
		client, clientErr := minio.New(destination.host, &minio.Options{
			Creds:     credentials.NewStaticV4(accessKey, secretKey, ""),
			Secure:    destination.secure,
			Region:    destination.region,
			Transport: backupS3HTTPTransport,
			// S3-compatible endpoints differ in virtual-host wildcard support;
			// path-style addressing works uniformly across them.
			BucketLookup: minio.BucketLookupPath,
		})
		if clientErr != nil {
			stage = s3StageInvalidEndpoint
			return nil
		}
		stage = run(opCtx, client)
		return nil
	}); err != nil {
		return s3StageInvalidCredential
	}
	return stage
}

// TestS3Repository verifies reachability, bucket existence, and credentials of
// one S3 repository via a selected online Agent. Only scoped secret references
// travel across plugin.call.
func (runtime *hostCapabilityRuntime) TestS3Repository(ctx context.Context, agentID string, repo BackupS3Repository) error {
	if runtime == nil || runtime.client == nil {
		return ErrTypedHandlesUnavailable
	}
	agentID = strings.TrimSpace(agentID)
	if !validAgentID(agentID) {
		return ErrAgentOffline
	}
	repo = repo.Normalized()
	if !repo.Configured() {
		return ErrBackupS3Unconfigured
	}
	if !repo.CredentialsConfigured() {
		return ErrBackupS3CredentialsMissing
	}
	payload := map[string]any{
		"action":             backupS3ActionTest,
		"agent_id":           agentID,
		"endpoint":           repo.Endpoint,
		"region":             repo.Region,
		"bucket":             repo.Bucket,
		"prefix":             repo.Prefix,
		"credentials_secret": repo.CredentialsSecret,
	}
	var result struct {
		OK bool `json:"ok"`
	}
	if err := runtime.pluginCall(ctx, agentID, pluginCallBackupS3Name, payload, &result); err != nil {
		return err
	}
	if !result.OK {
		return ErrTypedHandlesUnavailable
	}
	return nil
}

// SyncS3Repository scans one S3 repository via a selected online Agent,
// validates remote .meta.json sidecar records, and idempotently merges newly
// discovered snapshots into the local backups store.
func (runtime *hostCapabilityRuntime) SyncS3Repository(ctx context.Context, agentID string, repo BackupS3Repository) (BackupSyncResult, error) {
	if runtime == nil || runtime.client == nil || runtime.backups == nil {
		return BackupSyncResult{}, ErrTypedHandlesUnavailable
	}
	agentID = strings.TrimSpace(agentID)
	if !validAgentID(agentID) {
		return BackupSyncResult{}, ErrAgentOffline
	}
	repo = repo.Normalized()
	if !validBackupRepoID(repo.ID) || !repo.Configured() {
		return BackupSyncResult{}, ErrBackupS3Unconfigured
	}
	if !repo.CredentialsConfigured() {
		return BackupSyncResult{}, ErrBackupS3CredentialsMissing
	}
	payload := map[string]any{
		"action":             backupS3ActionSync,
		"agent_id":           agentID,
		"repository_id":      repo.ID,
		"endpoint":           repo.Endpoint,
		"region":             repo.Region,
		"bucket":             repo.Bucket,
		"prefix":             repo.Prefix,
		"credentials_secret": repo.CredentialsSecret,
	}
	var agentResult struct {
		Records []BackupRecord `json:"records"`
		Skipped int            `json:"skipped"`
	}
	if err := runtime.pluginCall(ctx, agentID, pluginCallBackupS3Name, payload, &agentResult); err != nil {
		return BackupSyncResult{}, err
	}
	candidates := make([]BackupRecord, 0, len(agentResult.Records))
	for _, record := range agentResult.Records {
		record.RepositoryID = repo.ID
		candidates = append(candidates, record)
	}
	merged, err := runtime.backups.UpsertMany(ctx, candidates)
	if err != nil {
		return BackupSyncResult{}, err
	}
	merged.Skipped += agentResult.Skipped
	return merged, nil
}

// backupS3SecretRequest binds the read to the live lifecycle generation; the
// Host compares this claim against the authenticated caller.
func backupS3SecretRequest(reference pluginsdk.ScopedSecretReference, generation string) (pluginsdk.ScopedSecretRequest, error) {
	binding := pluginsdk.ManagedBinding{InstanceID: reference.InstanceID, Generation: generation, EntryID: reference.InstanceID}
	if binding.Validate() != nil {
		return pluginsdk.ScopedSecretRequest{}, errors.New("scoped secret binding is invalid")
	}
	return pluginsdk.ScopedSecretRequest{Action: pluginsdk.ScopedSecretRead, Binding: binding, Reference: reference}, nil
}

func (controller *Controller) backupS3Generation() string {
	if controller == nil {
		return ""
	}
	controller.mu.Lock()
	defer controller.mu.Unlock()
	if controller.epoch == nil {
		return ""
	}
	return controller.epoch.generation
}

// parseBackupS3Credentials reads the scoped secret material as a JSON object
// with one access key and one secret key.
func parseBackupS3Credentials(value []byte) (string, string, error) {
	if len(value) == 0 || len(value) > pluginsdk.ManagedSecretMaxBytes {
		return "", "", errors.New("scoped secret material size is invalid")
	}
	var document struct {
		AccessKeyID     string `json:"access_key_id"`
		SecretAccessKey string `json:"secret_access_key"`
	}
	if json.Unmarshal(value, &document) != nil {
		return "", "", errors.New("scoped secret material is not valid JSON")
	}
	accessKey := strings.TrimSpace(document.AccessKeyID)
	secretKey := strings.TrimSpace(document.SecretAccessKey)
	if !boundedText(accessKey, 128) || !boundedText(secretKey, 256) {
		return "", "", errors.New("scoped secret material fields are invalid")
	}
	return accessKey, secretKey, nil
}

// resolveBackupS3Key prefers an explicit full ObjectKey when provided, and
// otherwise joins destination prefix with a validated relative object name.
func resolveBackupS3Key(prefix, objectKey, object string) (string, bool) {
	if trimmed := strings.TrimSpace(objectKey); trimmed != "" {
		if !safeBackupObjectKey(trimmed) {
			return "", false
		}
		return trimmed, true
	}
	return backupS3ObjectKey(prefix, object)
}

// backupS3ObjectKey joins the configured prefix with one validated object
// name from the caller.
func backupS3ObjectKey(prefix, object string) (string, bool) {
	rel, ok := safeBackupEntryName(strings.TrimSpace(object))
	if !ok || rel == "" || rel == "." {
		return "", false
	}
	if prefix == "" {
		return rel, true
	}
	return prefix + "/" + rel, true
}

// classifyBackupS3Error maps transport and endpoint failures onto the closed
// stage set. Server-controlled text never reaches the returned stage.
func classifyBackupS3Error(err error) string {
	if err == nil {
		return ""
	}
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return s3StageTimeout
	}
	var response minio.ErrorResponse
	if errors.As(err, &response) {
		switch response.Code {
		case "InvalidAccessKeyId", "InvalidClientTokenId", "InvalidToken", "ExpiredToken", "SignatureDoesNotMatch":
			return s3StageCredentialRejected
		case "AccessDenied", "AllAccessDisabled":
			return s3StageAccessDenied
		case "NoSuchKey", "NotFound":
			return s3StageObjectMissing
		case "NoSuchBucket", "NoSuchUpload":
			return s3StageBucketMissing
		}
		switch response.StatusCode {
		case http.StatusUnauthorized:
			return s3StageCredentialRejected
		case http.StatusForbidden:
			return s3StageAccessDenied
		case http.StatusNotFound:
			return s3StageObjectMissing
		}
		return s3StageFailed
	}
	var urlErr *url.Error
	var netErr net.Error
	if errors.As(err, &urlErr) || errors.As(err, &netErr) {
		return s3StageEndpointUnreachable
	}
	return s3StageFailed
}

func backupS3Failure(action, stage string) error {
	return fmt.Errorf("backup-s3 %s failed: %s", action, stage)
}
