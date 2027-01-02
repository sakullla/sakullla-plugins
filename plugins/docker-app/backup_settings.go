package dockerapp

import (
	"context"
	"encoding/json"
	"strings"

	pluginsdk "github.com/sakullla/nginx-reverse-emby/plugin-sdk/go"
)

// Backup repository pool settings, hostInjected mode. The management page edits
// named S3 repositories through the plugin API; credentials material goes to
// the Host scoped-secret store (create/rotate per repository ID) and only the
// returned ScopedSecretReference is persisted inside the config overlay's
// backup.s3_repositories[].credentials_secret field. The rewritten overlay is
// committed through the host instance.config operation, which re-injects it
// into the plugin lifecycle (prepare) as the authoritative settings source.

// BackupRuntime is the control-plane handle the management UI drives backup
// operations through.
type BackupRuntime interface {
	ListBackups(context.Context) ([]BackupRecord, error)
	GetBackup(ctx context.Context, recordID string) (BackupRecord, bool, error)
	RunBackup(ctx context.Context, appID string, repo BackupS3Repository, note string) (BackupRecord, error)
	RestoreBackup(ctx context.Context, recordID, targetAgentID, confirm, generation string, settings BackupSettings) (App, error)
	DeleteBackup(ctx context.Context, recordID, confirm, agentID string, localOnly bool, settings BackupSettings) error
	TestS3Repository(ctx context.Context, agentID string, repo BackupS3Repository) error
	SyncS3Repository(ctx context.Context, agentID string, repo BackupS3Repository) (BackupSyncResult, error)
	StoreInstanceConfig(ctx context.Context, config json.RawMessage) error
}

// StoreInstanceConfig commits one instance config overlay through the host
// instance.config operation. The host validates it against the config schema
// and re-injects it into the lifecycle.
func (runtime *hostCapabilityRuntime) StoreInstanceConfig(ctx context.Context, config json.RawMessage) error {
	if runtime == nil || runtime.client == nil {
		return ErrTypedHandlesUnavailable
	}
	request := pluginsdk.InstanceConfigRequest{Config: config}
	if err := request.Validate(); err != nil {
		return ErrOperationFailed
	}
	var response pluginsdk.InstanceConfigResponse
	operationID := hostOperationKeyFromContext(ctx)
	if operationID == "" {
		// Clients without the management UI header still need a distinct write ID.
		suffix, err := backupS3RandomHex(16)
		if err != nil {
			return ErrOperationFailed
		}
		operationID = "docker-app.backup." + suffix
	}
	if err := callHostWithOperation(ctx, runtime.client, pluginsdk.HostRuntimeInstanceConfig, operationID, request, &response); err != nil {
		return safeFailure(ErrOperationFailed, err)
	}
	if !response.Stored {
		return ErrOperationFailed
	}
	return nil
}

// mergeBackupSettingsConfig rewrites the backup group of the retained host
// config overlay. Only the backup key is replaced; every other injected field
// (including host-written apps) passes through unchanged.
func mergeBackupSettingsConfig(document []byte, settings BackupSettings) (json.RawMessage, error) {
	overlay := map[string]json.RawMessage{}
	decoder := json.NewDecoder(strings.NewReader(string(document)))
	decoder.UseNumber()
	if len(strings.TrimSpace(string(document))) == 0 {
		overlay["apps"] = json.RawMessage("[]")
	} else if err := decoder.Decode(&overlay); err != nil {
		return nil, ErrInvalidCompose
	}
	if _, exists := overlay["apps"]; !exists {
		overlay["apps"] = json.RawMessage("[]")
	}
	normalized := normalizeBackupSettings(settings)
	if normalized.S3Repositories == nil {
		normalized.S3Repositories = []BackupS3Repository{}
	}
	encoded, err := json.Marshal(normalized)
	if err != nil {
		return nil, ErrOperationFailed
	}
	overlay["backup"] = json.RawMessage(encoded)
	merged, err := json.Marshal(overlay)
	if err != nil || len(merged) > MaxConfigBytes {
		return nil, ErrOperationFailed
	}
	return merged, nil
}
