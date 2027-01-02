package dockerapp

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"net/url"
	"path"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"embed"

	pluginsdk "github.com/sakullla/nginx-reverse-emby/plugin-sdk/go"
	"github.com/sakullla/sakullla-plugins/internal/ui/assetcache"
	"go.yaml.in/yaml/v4"
)

//go:embed assets/ui/*
var appUIAssets embed.FS

var appUIBundle = assetcache.New(appUIAssets, "assets/ui",
	assetcache.Group{Name: "console.css", First: "ui-kit.css", Last: "style-console.css"},
	assetcache.Group{Name: "tools.js", First: "i18n-dict.js", Last: "views-activity.js"},
	assetcache.Group{Name: "applications.js", First: "app-core.js", Last: "app.js"},
)

const appUIContentSecurityPolicy = pluginsdk.PluginUIContentSecurityPolicy

const (
	appActorHeader                      = pluginsdk.HeaderPluginActor
	appOperationHeader                  = pluginsdk.HeaderPluginOperationKey
	appUnavailableMessage               = "暂时无法管理 Docker 应用。"
	diskCleanupUnavailableMessage       = "磁盘清理执行面不可用，请确认目标 Agent 在线后重试"
	diskCleanupDockerUnavailableMessage = "无法连接目标节点的 Docker，请确认 Docker 已启动后重试"
	diskCleanupReadonlyStatsMessage     = "读取节点磁盘占用失败，请稍后重试"
	diskCleanupAgentIDRequiredError     = "agent_id is required"
	diskCleanupAgentIDInvalidError      = "agent_id is invalid"
	imageObservationTTL                 = 5 * time.Minute
	imageFailureObservationTTL          = 90 * time.Second
	imageBackgroundObserveTimeout       = 25 * time.Second
	appDetailImageRefreshTimeout        = time.Second
)

func diskCleanupFailurePublicMessage(kind string) string {
	switch strings.TrimSpace(kind) {
	case diskCleanupFailureDockerUnavailable:
		return diskCleanupDockerUnavailableMessage
	case diskCleanupFailureReadonlyStats:
		return diskCleanupReadonlyStatsMessage
	default:
		return ""
	}
}

type appView struct {
	ID              string              `json:"id"`
	AgentID         string              `json:"agent_id,omitempty"`
	Name            string              `json:"name"`
	Status          string              `json:"status"`
	RuntimeProbe    string              `json:"runtime_probe,omitempty"`
	RuntimeSummary  string              `json:"runtime_summary,omitempty"`
	RuntimeError    string              `json:"runtime_error,omitempty"`
	RuntimeChecking bool                `json:"runtime_checking,omitempty"`
	AnomalyBadges   []string            `json:"anomaly_badges,omitempty"`
	Notice          string              `json:"notice,omitempty"`
	ImageChecking   bool                `json:"image_checking,omitempty"`
	Version         string              `json:"version"`
	Compose         string              `json:"compose,omitempty"`
	Env             string              `json:"env,omitempty"`
	AutoUpdate      bool                `json:"auto_update,omitempty"`
	Ports           []uint16            `json:"ports,omitempty"`
	Services        []string            `json:"services,omitempty"`
	ServiceImages   []appServiceView    `json:"service_images,omitempty"`
	Mounts          []appMountView      `json:"mounts,omitempty"`
	Actions         []OpsAction         `json:"actions,omitempty"`
	Rules           []appHTTPRuleView   `json:"rules,omitempty"`
	RulesError      string              `json:"rules_error,omitempty"`
	Backup          *backupAppPanelView `json:"backup,omitempty"`
	BackupScope     *backupScopeView    `json:"backup_scope,omitempty"`
	Backups         []backupRecordView  `json:"backups,omitempty"`
	BackupsError    string              `json:"backups_error,omitempty"`
	Meta            *AppMeta            `json:"meta,omitempty"`
	RollbackCompose string              `json:"rollback_compose,omitempty"`
	RollbackImage   string              `json:"rollback_image,omitempty"`
}

// appMountView projects one classified Compose volume mount onto appView for
// the Overview storage section and Workspace Files mount shortcut strip.
type appMountView struct {
	Service       string `json:"service"`
	Source        string `json:"source"`
	Target        string `json:"target,omitempty"`
	Kind          string `json:"kind"`
	WorkspacePath string `json:"workspace_path,omitempty"`
}

// backupRepositoryView projects one named S3 repository for the management
// UI. Credentials never travel; only a write-only configured flag.
type backupRepositoryView struct {
	TestAgentID           string `json:"test_agent_id,omitempty"`
	ID                    string `json:"id"`
	Name                  string `json:"name"`
	Endpoint              string `json:"endpoint"`
	Region                string `json:"region,omitempty"`
	Bucket                string `json:"bucket"`
	Prefix                string `json:"prefix,omitempty"`
	IsDefault             bool   `json:"is_default"`
	PlaintextHTTP         bool   `json:"plaintext_http"`
	CredentialsConfigured bool   `json:"credentials_configured"`
	RecordCount           int    `json:"record_count"`
}

// backupAppPanelView projects global S3 repository pool metadata onto an app
// detail view so the App Backup Tab and Overview Summary know available repos.
type backupAppPanelView struct {
	RepositoryCount     int                    `json:"repository_count"`
	DefaultRepositoryID string                 `json:"default_repository_id,omitempty"`
	Repositories        []backupRepositoryView `json:"repositories"`
}

// backupRecordView is one S3 snapshot entry in the Backup Center or App Backup
// Tab, enriched with live app existence and repository status.
type backupRecordView struct {
	ID                string `json:"id"`
	AppID             string `json:"app_id"`
	AppExists         bool   `json:"app_exists"`
	OriginAgentID     string `json:"origin_agent_id"`
	RepositoryID      string `json:"repository_id"`
	RepositoryName    string `json:"repository_name"`
	RepositoryMissing bool   `json:"repository_missing"`
	ObjectKey         string `json:"object_key"`
	Created           string `json:"created"`
	SizeBytes         int64  `json:"size_bytes"`
	Note              string `json:"note,omitempty"`
	ComposePreview    string `json:"compose_preview,omitempty"`
}

// backupCenterView is the top-level Backup Center snapshot + repository payload.
type backupCenterView struct {
	Repositories        []backupRepositoryView `json:"repositories"`
	DefaultRepositoryID string                 `json:"default_repository_id,omitempty"`
	Records             []backupRecordView     `json:"records"`
	RecordsError        string                 `json:"records_error,omitempty"`
}

// backupSyncView is the result of syncing one S3 repository.
type backupSyncView struct {
	RepositoryID string             `json:"repository_id"`
	Added        int                `json:"added"`
	Existing     int                `json:"existing"`
	Skipped      int                `json:"skipped"`
	Records      []backupRecordView `json:"records"`
}

type appHTTPRuleView struct {
	Ref     string `json:"ref,omitempty"`
	Domain  string `json:"domain,omitempty"`
	Backend string `json:"backend,omitempty"`
	Port    uint16 `json:"port,omitempty"`
	Enabled bool   `json:"enabled"`
}

type appWriteRequest struct {
	IfLogsTag          string             `json:"if_logs_tag,omitempty"`
	ID                 string             `json:"id"`
	AgentID            string             `json:"agent_id"`
	Action             string             `json:"action,omitempty"`
	Compose            string             `json:"compose"`
	Env                string             `json:"env"`
	AutoUpdate         bool               `json:"auto_update"`
	Confirm            string             `json:"confirm"`
	Domain             string             `json:"domain"`
	Port               uint16             `json:"port"`
	RuleRef            string             `json:"rule_ref"`
	Service            string             `json:"service"`
	Services           []appServiceUpdate `json:"services"`
	Ignore             []appIgnoredUpdate `json:"ignore"`
	Locks              map[string]string  `json:"locks"`
	Tail               int                `json:"tail,omitempty"`
	Since              string             `json:"since,omitempty"`
	Until              string             `json:"until,omitempty"`
	Timestamps         bool               `json:"timestamps,omitempty"`
	Color              bool               `json:"color,omitempty"`
	BackupBeforeUpdate bool               `json:"backup_before_update,omitempty"`
	BackupRepositoryID string             `json:"backup_repository_id,omitempty"`
}

type appFilesRequest struct {
	Action   string `json:"action"`
	Path     string `json:"path"`
	Target   string `json:"target"`
	Content  string `json:"content"`
	UploadID string `json:"upload_id"`
	Size     int64  `json:"size"`
	Offset   int64  `json:"offset"`
	Data     string `json:"data"`
	SHA256   string `json:"sha256"`
}

type appFilesDownloadRequest struct {
	Path string `json:"path"`
}

type workspaceReadChunkResult struct {
	Path    string `json:"path"`
	Size    int64  `json:"size"`
	ModTime string `json:"mod_time,omitempty"`
	Offset  int64  `json:"offset"`
	Data    []byte `json:"data"`
	EOF     bool   `json:"eof"`
}

type backupRepositoryWriteRequest struct {
	TestAgentID     *string `json:"test_agent_id"`
	ID              string  `json:"id"`
	Name            string  `json:"name"`
	Endpoint        string  `json:"endpoint"`
	Region          string  `json:"region"`
	Bucket          string  `json:"bucket"`
	Prefix          string  `json:"prefix"`
	IsDefault       *bool   `json:"is_default"`
	AccessKeyID     string  `json:"access_key_id"`
	SecretAccessKey string  `json:"secret_access_key"`
}

type backupRepositoryTestRequest struct {
	AgentID         string `json:"agent_id"`
	RepositoryID    string `json:"repository_id"`
	Endpoint        string `json:"endpoint"`
	Region          string `json:"region"`
	Bucket          string `json:"bucket"`
	Prefix          string `json:"prefix"`
	AccessKeyID     string `json:"access_key_id"`
	SecretAccessKey string `json:"secret_access_key"`
}

type backupSyncRequest struct {
	AgentID string `json:"agent_id"`
}

type backupRunRequest struct {
	HostBinds          []string `json:"host_binds,omitempty"`
	AppID              string   `json:"app_id"`
	RepositoryID       string   `json:"repository_id"`
	Note               string   `json:"note"`
	StopForConsistency bool     `json:"stop_for_consistency,omitempty"`
	KeepLast           int      `json:"keep_last,omitempty"`
	MaxAgeDays         int      `json:"max_age_days,omitempty"`
}

type serviceActionRequest struct {
	Service string `json:"service"`
	Action  string `json:"action"`
}

type appBatchRequest struct {
	Action             string   `json:"action"`
	AppIDs             []string `json:"app_ids"`
	BackupBeforeUpdate bool     `json:"backup_before_update,omitempty"`
	BackupRepositoryID string   `json:"backup_repository_id,omitempty"`
}

type nodeImageRemoveRequest struct {
	AgentID string `json:"agent_id"`
	Image   string `json:"image"`
}

type unmanagedDraftRequest struct {
	AgentID      string   `json:"agent_id"`
	ContainerIDs []string `json:"container_ids"`
	ProjectName  string   `json:"project_name,omitempty"`
}

type unmanagedStopRequest struct {
	AgentID      string   `json:"agent_id"`
	ContainerIDs []string `json:"container_ids"`
	Confirm      bool     `json:"confirm"`
}

type appMetaWriteRequest struct {
	DisplayName string   `json:"display_name,omitempty"`
	Group       string   `json:"group,omitempty"`
	Tags        []string `json:"tags,omitempty"`
	Note        string   `json:"note,omitempty"`
	Icon        string   `json:"icon,omitempty"`
	Pinned      bool     `json:"pinned,omitempty"`
}

type backupRestoreRequest struct {
	RecordID      string `json:"record_id"`
	TargetAgentID string `json:"target_agent_id"`
	Confirm       string `json:"confirm"`
}

type backupDeleteRequest struct {
	RecordID  string `json:"record_id"`
	Confirm   string `json:"confirm"`
	AgentID   string `json:"agent_id"`
	LocalOnly bool   `json:"local_only"`
}

func decodeStrictJSON[T any](request *http.Request) (T, error) {
	var body T
	decoder := json.NewDecoder(http.MaxBytesReader(nil, request.Body, MaxConfigBytes))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&body); err != nil && !errors.Is(err, io.EOF) {
		var zero T
		return zero, err
	}
	return body, nil
}

var errWorkspaceFilePath = errors.New("只能使用应用工作区内的相对路径")

type installCommandView struct {
	Script     string `json:"script"`
	DaemonJSON string `json:"daemon_json,omitempty"`
}

type engineAPIView struct {
	AgentID string              `json:"agent_id"`
	State   string              `json:"state"`
	Online  bool                `json:"online"`
	Ready   bool                `json:"ready"`
	Version string              `json:"version,omitempty"`
	Command *installCommandView `json:"command,omitempty"`
}

type convertRunRequest struct {
	Command string `json:"command"`
}

type composeYAMLErrorView struct {
	Line    int    `json:"line,omitempty"`
	Column  int    `json:"column,omitempty"`
	Message string `json:"message"`
}

type portConflictView struct {
	Port      uint16 `json:"port"`
	AppID     string `json:"app_id"`
	Status    string `json:"status,omitempty"`
	Running   bool   `json:"running"`
	Unmanaged bool   `json:"unmanaged,omitempty"`
}

type appRuntimeServiceView struct {
	Name         string `json:"name"`
	RuntimeState string `json:"runtime_state,omitempty"`
	Health       string `json:"health,omitempty"`
	RuntimeText  string `json:"runtime_text,omitempty"`
	ExitCode     int    `json:"exit_code,omitempty"`
}

type appRuntimeStatusView struct {
	ID              string                  `json:"id"`
	AgentID         string                  `json:"agent_id,omitempty"`
	Status          string                  `json:"status"`
	RuntimeProbe    string                  `json:"runtime_probe,omitempty"`
	RuntimeSummary  string                  `json:"runtime_summary,omitempty"`
	RuntimeError    string                  `json:"runtime_error,omitempty"`
	RuntimeChecking bool                    `json:"runtime_checking,omitempty"`
	AnomalyBadges   []string                `json:"anomaly_badges,omitempty"`
	Actions         []OpsAction             `json:"actions,omitempty"`
	ServiceImages   []appRuntimeServiceView `json:"service_images,omitempty"`
}

type appAPIResponse struct {
	LogsTag              string                       `json:"logs_tag,omitempty"`
	LogsUnchanged        bool                         `json:"logs_unchanged,omitempty"`
	Apps                 []appView                    `json:"apps,omitempty"`
	Runtime              []appRuntimeStatusView       `json:"runtime,omitempty"`
	App                  *appView                     `json:"app,omitempty"`
	Logs                 string                       `json:"logs,omitempty"`
	LogsTruncated        bool                         `json:"logs_truncated,omitempty"`
	LogsOptionsSupported bool                         `json:"logs_options_supported,omitempty"`
	LogsLegacyFallback   bool                         `json:"logs_legacy_fallback,omitempty"`
	LogsUntilUnsupported bool                         `json:"logs_until_unsupported,omitempty"`
	Deploy               *DeployProgress              `json:"deploy,omitempty"`
	UpdateJob            string                       `json:"update_job,omitempty"`
	Task                 *ActivityRecord              `json:"task,omitempty"`
	ActiveTasks          []ActivityRecord             `json:"active_tasks,omitempty"`
	Activities           []ActivityRecord             `json:"activities,omitempty"`
	ServiceAction        *ServiceActionResult         `json:"service_action,omitempty"`
	Inspect              *ContainerInspectResult      `json:"inspect,omitempty"`
	Diagnostics          *AppDiagnosticsReport        `json:"diagnostics,omitempty"`
	Stats                map[string]NodeStatsSnapshot `json:"stats,omitempty"`
	NodeStats            *NodeStatsSnapshot           `json:"node_stats,omitempty"`
	NodeResources        *NodeResourcesSnapshot       `json:"node_resources,omitempty"`
	ResourceInspect      *NodeResourceInspectResult   `json:"resource_inspect,omitempty"`
	ImageRemove          *NodeImageRemoveResult       `json:"image_remove,omitempty"`
	Unmanaged            *UnmanagedDiscoveryResult    `json:"unmanaged,omitempty"`
	UnmanagedDraft       *UnmanagedDraftResult        `json:"unmanaged_draft,omitempty"`
	ContainerStop        *ContainerStopResult         `json:"container_stop,omitempty"`
	AppMeta              *AppMeta                     `json:"app_meta,omitempty"`
	Templates            []CustomTemplate             `json:"templates,omitempty"`
	Template             *CustomTemplate              `json:"template,omitempty"`
	Schedules            *ScheduleState               `json:"schedules,omitempty"`
	UpdateCheck          *UpdateCheckReport           `json:"update_check,omitempty"`
	LintFindings         []ComposeLintFinding         `json:"lint_findings,omitempty"`
	ComposeEngineCheck   *ComposeEngineCheckResult    `json:"compose_engine_check,omitempty"`
	LintFix              *ComposeLintFixResult        `json:"lint_fix,omitempty"`
	QuickConfig          *QuickConfigSnapshot         `json:"quick_config,omitempty"`
	Revisions            []AppRevision                `json:"revisions,omitempty"`
	Revision             *AppRevision                 `json:"revision,omitempty"`
	ReleaseNotes         *ReleaseNotesReport          `json:"release_notes,omitempty"`
	ImportedCompose      *ComposeURLImportResult      `json:"imported_compose,omitempty"`
	Notifications        []NotificationChannelView    `json:"notifications,omitempty"`
	Notification         *NotificationChannelView     `json:"notification,omitempty"`
	NotifyTest           *NotifyTestResult            `json:"notify_test,omitempty"`
	MigrationPreview     *MigrationPreviewView        `json:"migration_preview,omitempty"`
	ImportedBundle       *BundleImportResult          `json:"imported_bundle,omitempty"`
	Error                string                       `json:"error,omitempty"`
	Engine               *engineAPIView               `json:"engine,omitempty"`
	Rules                []HostHTTPRule               `json:"rules,omitempty"`
	Path                 string                       `json:"path,omitempty"`
	Content              string                       `json:"content,omitempty"`
	Size                 *int64                       `json:"size,omitempty"`
	ModTime              string                       `json:"mod_time,omitempty"`
	Binary               bool                         `json:"binary,omitempty"`
	TooLarge             bool                         `json:"too_large,omitempty"`
	Entries              []workspaceFileEntry         `json:"entries,omitempty"`
	UploadID             string                       `json:"upload_id,omitempty"`
	ChunkSize            int                          `json:"chunk_size,omitempty"`
	Offset               *int64                       `json:"offset,omitempty"`
	Accepted             bool                         `json:"accepted,omitempty"`
	Preview              *riskPreviewView             `json:"preview,omitempty"`
	YAMLError            *composeYAMLErrorView        `json:"yaml_error,omitempty"`
	PortConflicts        []portConflictView           `json:"port_conflicts,omitempty"`
	Variables            []ComposeVariable            `json:"variables,omitempty"`
	Cleanup              *DiskCleanupReport           `json:"cleanup,omitempty"`
	BackupCenter         *backupCenterView            `json:"backup_center,omitempty"`
	BackupRepository     *backupRepositoryView        `json:"repository,omitempty"`
	BackupRecord         *backupRecordView            `json:"backup_record,omitempty"`
	BackupSync           *backupSyncView              `json:"sync,omitempty"`
	TestOK               *bool                        `json:"ok,omitempty"`
	Access               *appUIAccess                 `json:"access,omitempty"`
}

type riskPreviewView struct {
	Digest string         `json:"digest,omitempty"`
	Items  []riskItemView `json:"items,omitempty"`
}

type riskItemView struct {
	Kind   string `json:"kind"`
	Target string `json:"target,omitempty"`
}

type appUIAccess struct {
	CanRead  bool `json:"can_read"`
	CanWrite bool `json:"can_write"`
}

func projectedAppAccess(request *http.Request) *appUIAccess {
	allowed, present := pluginsdk.PluginCanWrite(request)
	// Older Hosts project only the actor. Each API handler still verifies it.
	return &appUIAccess{CanRead: true, CanWrite: !present || allowed}
}

func (controller *Controller) ServeHTTP(writer http.ResponseWriter, request *http.Request) {
	pluginsdk.SetPluginUIResponseHeadersWithPolicy(writer.Header(), appUIContentSecurityPolicy)
	if appUIBundle.Serve(writer, request) {
		return
	}
	path := request.URL.Path
	if !controller.uiReady() {
		writeAppJSON(writer, http.StatusServiceUnavailable, appAPIResponse{Error: appUnavailableMessage})
		return
	}
	// Match the panel's plugin UI policy. All POST, PUT and DELETE routes,
	// including privileged reads such as logs and files, require an administrator.
	if request.Method != http.MethodGet && request.Method != http.MethodHead && !projectedAppAccess(request).CanWrite {
		writeAppJSON(writer, http.StatusForbidden, appAPIResponse{Error: ErrUnauthorized.Error()})
		return
	}
	if path == "/api/engine" {
		controller.serveEngine(writer, request)
		return
	}
	if path == "/api/apps" {
		controller.serveAppCollection(writer, request)
		return
	}
	if path == "/api/apps/batch" {
		controller.serveAppBatch(writer, request)
		return
	}
	if path == "/api/apps/stats" {
		controller.serveAppStats(writer, request)
		return
	}
	if path == "/api/apps/runtime-status" {
		controller.serveAppRuntimeStatus(writer, request)
		return
	}
	if path == "/api/apps/preview" {
		controller.serveComposePreview(writer, request)
		return
	}
	if path == "/api/compose/convert-run" {
		controller.serveComposeConvertRun(writer, request)
		return
	}
	if path == "/api/compose/import-url" {
		controller.serveComposeImportURL(writer, request)
		return
	}
	if path == "/api/compose/bundle/import" {
		controller.serveComposeBundleImport(writer, request)
		return
	}
	if path == "/api/compose/lint-fix" {
		controller.serveComposeLintFix(writer, request)
		return
	}
	if path == "/api/images/release-notes" {
		controller.serveImageReleaseNotes(writer, request)
		return
	}
	if path == "/api/deploy-jobs" {
		controller.serveDeployJob(writer, request)
		return
	}
	if path == "/api/disk-cleanup" {
		controller.serveDiskCleanup(writer, request)
		return
	}
	if path == "/api/nodes/resources" {
		controller.serveNodeResources(writer, request)
		return
	}
	if path == "/api/nodes/resources/inspect" {
		controller.serveNodeResourceInspect(writer, request)
		return
	}
	if path == "/api/notifications" || strings.HasPrefix(path, "/api/notifications/") {
		controller.serveNotificationsAPI(writer, request, path)
		return
	}
	if path == "/api/nodes/images/remove" {
		controller.serveNodeImageRemove(writer, request)
		return
	}
	if path == "/api/nodes/unmanaged" {
		controller.serveNodeUnmanagedDiscover(writer, request)
		return
	}
	if path == "/api/nodes/unmanaged/draft" {
		controller.serveNodeUnmanagedDraft(writer, request)
		return
	}
	if path == "/api/nodes/unmanaged/stop" {
		controller.serveNodeUnmanagedStop(writer, request)
		return
	}
	if path == "/api/templates" || strings.HasPrefix(path, "/api/templates/") {
		controller.serveTemplatesAPI(writer, request, path)
		return
	}
	if path == "/api/schedules" || strings.HasPrefix(path, "/api/schedules/") {
		controller.serveSchedulesAPI(writer, request, path)
		return
	}
	if path == "/api/automation/check-updates" {
		controller.serveAutomationCheckUpdates(writer, request)
		return
	}
	if path == "/api/activities" {
		controller.serveActivities(writer, request)
		return
	}
	if strings.HasPrefix(path, "/api/tasks/") {
		controller.serveTasksAPI(writer, request, path)
		return
	}
	if path == "/api/backup" || strings.HasPrefix(path, "/api/backup/") {
		controller.serveBackupAPI(writer, request, path)
		return
	}
	appID, action, ok := parseAppAPIPath(path)
	if !ok {
		http.Error(writer, "Docker 应用页未找到", http.StatusNotFound)
		return
	}
	controller.serveAppItem(writer, request, appID, action)
}

func (controller *Controller) uiReady() bool {
	controller.mu.Lock()
	defer controller.mu.Unlock()
	return controller.epoch != nil && controller.epoch.live.Load()
}

func (controller *Controller) serveEngine(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodGet && request.Method != http.MethodHead {
		writer.Header().Set("Allow", "GET, HEAD")
		writeAppJSON(writer, http.StatusMethodNotAllowed, appAPIResponse{Error: "method not allowed"})
		return
	}
	if _, err := controller.uiIdentity(request); err != nil {
		writeAppJSON(writer, http.StatusForbidden, appAPIResponse{Error: ErrUnauthorized.Error()})
		return
	}
	agentID := strings.TrimSpace(request.URL.Query().Get("agent_id"))
	if !validAgentID(agentID) {
		writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: "agent_id is required"})
		return
	}
	forceRefresh := strings.TrimSpace(request.URL.Query().Get("refresh")) == "1"
	report, err := controller.observeAgentWithOptions(request.Context(), agentID, forceRefresh)
	if err != nil {
		// A failed probe says nothing about connectivity or Docker installation.
		controller.writeEngineView(writer, request, engineAPIView{AgentID: agentID, State: "detection-failed"})
		return
	}
	status := ProjectEngine(ObservationFromReport(report))
	state := "ready"
	if !report.Online {
		state = "report-offline"
	} else if !report.Installed {
		state = "missing"
	}
	controller.writeEngineView(writer, request, engineAPIView{
		AgentID: agentID,
		State:   state,
		Online:  report.Online,
		Ready:   report.Online && status.Ready,
		Version: status.Version,
	})
}

func (controller *Controller) writeEngineView(writer http.ResponseWriter, request *http.Request, view engineAPIView) {
	if view.State == "missing" && view.Online && !view.Ready {
		command, commandErr := UnreadyInstallCommand(false, controller.RegistryMirror())
		if commandErr != nil {
			writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: commandErr.Error()})
			return
		}
		view.Command = &installCommandView{Script: command.Script, DaemonJSON: command.DaemonJSON}
	}
	writeAppJSON(writer, http.StatusOK, appAPIResponse{Engine: &view, Access: projectedAppAccess(request)})
}

func (controller *Controller) serveAppCollection(writer http.ResponseWriter, request *http.Request) {
	switch request.Method {
	case http.MethodGet, http.MethodHead:
		if _, err := controller.uiIdentity(request); err != nil {
			writeAppJSON(writer, http.StatusForbidden, appAPIResponse{Error: ErrUnauthorized.Error()})
			return
		}
		agentID := strings.TrimSpace(request.URL.Query().Get("agent_id"))
		forceRefresh := strings.TrimSpace(request.URL.Query().Get("refresh")) == "1"
		controller.publishHTTPBackendOffers(request.Context())
		var (
			views   []appView
			listErr error
		)
		if forceRefresh {
			views, listErr = controller.projectAppViewsWithRefresh(request.Context(), agentID, false, false, true)
		} else {
			views, listErr = controller.projectAppViewsCached(request.Context(), agentID)
		}
		response := appAPIResponse{Apps: views, Access: projectedAppAccess(request)}
		if listErr != nil {
			response.Error = publicAppActionError(listErr, "http-rule-list")
		}
		writeAppJSONConditional(writer, request, http.StatusOK, response)
	case http.MethodPost:
		if _, err := controller.uiIdentity(request); err != nil {
			writeAppJSON(writer, http.StatusForbidden, appAPIResponse{Error: ErrUnauthorized.Error()})
			return
		}
		body, err := decodeAppWrite(request)
		if err != nil {
			writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: ErrInvalidCompose.Error()})
			return
		}
		agentID := strings.TrimSpace(body.AgentID)
		if !validAgentID(agentID) {
			writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: "agent_id is required"})
			return
		}
		if controller.isAppBusy(body.ID) {
			writeAppJSON(writer, http.StatusConflict, appAPIResponse{Error: "应用已有操作正在执行，请等待完成。"})
			return
		}
		releaseLock, locked := controller.tryLockAppExclusive(body.ID, "deploy:"+body.ID)
		if !locked {
			writeAppJSON(writer, http.StatusConflict, appAPIResponse{Error: "应用已有操作正在执行，请等待完成。"})
			return
		}
		defer releaseLock()
		existingApp, existing := controller.appByID(body.ID)
		environment := body.Env
		if existing && strings.TrimSpace(environment) == "" {
			environment = existingApp.Env
		}
		if !existing || strings.TrimSpace(environment) != "" {
			if err := validateRequiredComposeVariables(body.Compose, environment); err != nil {
				writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: err.Error()})
				return
			}
		}
		report, err := controller.observeAgent(request.Context(), agentID)
		if err != nil {
			writeAppJSON(writer, appStatus(err), appAPIResponse{Error: publicAppActionError(err, "engine")})
			return
		}
		if !report.Online {
			writeAppJSON(writer, appStatus(ErrAgentOffline), appAPIResponse{Error: publicAppActionError(ErrAgentOffline, "engine")})
			return
		}
		if !ProjectEngine(ObservationFromReport(report)).Ready {
			writeAppJSON(writer, appStatus(ErrEngineNotReady), appAPIResponse{Error: publicAppActionError(ErrEngineNotReady, "engine")})
			return
		}
		generation := controller.lifecycleGeneration()
		preview, previewErr := PreviewComposeDocument(body.ID, generation, body.Compose, "")
		if previewErr != nil {
			writeAppJSON(writer, appStatus(previewErr), appAPIResponse{Error: publicAppActionError(previewErr, "deploy")})
			return
		}
		if RequiresRiskConfirmation(preview) && body.Confirm != preview.Digest {
			writeRiskDenied(writer, preview, ErrInvalidPreview, "deploy")
			return
		}
		startedAt := controller.activityClock()
		controller.pinComposeSaveObservation(body.ID)
		next, err := DeployComposeAppForAgent(request.Context(), controller.Apps(), ComposeDeploySpec{
			AppID: body.ID, Generation: generation, Compose: body.Compose, WorkDirRoot: controller.uiWorkDirRoot, Env: environment, Confirm: body.Confirm,
		}, report, controller.uiApply, controller.uiAuditor)
		if err != nil {
			controller.allowImageObservation(body.ID)
			errMsg := publicAppActionError(err, "deploy")
			controller.recordSyncActivity(request.Context(), TaskKindAppDeploy, ActivitySourceManual, ActivityStatusFailed, body.ID, agentID, "部署应用 "+body.ID+" 失败", errMsg, startedAt)
			writeAppJSON(writer, appStatus(err), appAPIResponse{Error: errMsg})
			return
		}
		if err := controller.persistDeployedApp(request.Context(), body.ID, next, existingApp, body.AutoUpdate); err != nil {
			controller.allowImageObservation(body.ID)
			errMsg := publicAppActionError(err, "persist")
			var policy deployPolicyError
			if errors.As(err, &policy) {
				errMsg = policy.Error()
			}
			controller.recordSyncActivity(request.Context(), TaskKindAppDeploy, ActivitySourceManual, ActivityStatusFailed, body.ID, agentID, "部署应用 "+body.ID+" 失败", errMsg, startedAt)
			writePersistError(writer, err)
			return
		}
		controller.allowImageObservation(body.ID)
		controller.recordSyncActivity(request.Context(), TaskKindAppDeploy, ActivitySourceManual, ActivityStatusSucceeded, body.ID, agentID, "部署应用 "+body.ID+" 完成", "", startedAt)
		writeAppJSON(writer, http.StatusOK, controller.appCollectionResponse(request.Context(), agentID))
	default:
		writer.Header().Set("Allow", "GET, HEAD, POST")
		writeAppJSON(writer, http.StatusMethodNotAllowed, appAPIResponse{Error: "method not allowed"})
	}
}

type deployPolicyError struct{ error }

func findAppByID(apps []App, appID string) (App, bool) {
	for _, app := range apps {
		if app.ID == appID {
			return cloneApp(app), true
		}
	}
	return App{}, false
}

func (controller *Controller) persistDeployedApp(ctx context.Context, appID string, next []App, existing App, autoUpdate bool) error {
	source := RevisionSourceDeploy
	summary := "部署应用 " + appID
	if existing.ID != "" {
		source = RevisionSourceEdit
		summary = "更新应用配置 " + appID
	}
	return controller.persistDeployedAppWithRevision(ctx, appID, next, existing, autoUpdate, "", source, summary)
}

func (controller *Controller) persistDeployedAppWithRevision(ctx context.Context, appID string, next []App, existing App, autoUpdate bool, actor, revisionSource, revisionSummary string) error {
	deployed, ok := findAppByID(next, appID)
	if !ok {
		return ErrOperationFailed
	}
	deployed.ImageLocks = cloneStringMap(existing.ImageLocks)
	deployed.IgnoredUpdates = cloneStringSlicesMap(existing.IgnoredUpdates)
	deployed.AutoUpdate = cloneBool(&autoUpdate)
	if err := deployed.normalizeServicePolicies(); err != nil {
		return deployPolicyError{err}
	}
	if err := controller.upsertApp(ctx, deployed); err != nil {
		return err
	}
	if err := controller.setAppRunning(ctx, appID, true); err != nil {
		return err
	}
	if err := controller.clearAppDeployment(ctx, appID); err != nil {
		return err
	}
	controller.recordAppRevisionBestEffort(ctx, deployed, actor, revisionSource, revisionSummary)
	controller.publishHTTPBackendOffers(ctx)
	return nil
}

func writePersistError(writer http.ResponseWriter, err error) {
	var policy deployPolicyError
	if errors.As(err, &policy) {
		writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: policy.Error()})
		return
	}
	writeAppJSON(writer, appStatus(err), appAPIResponse{Error: publicAppActionError(err, "persist")})
}

func (controller *Controller) serveDeployJob(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodPost {
		writer.Header().Set("Allow", http.MethodPost)
		writeAppJSON(writer, http.StatusMethodNotAllowed, appAPIResponse{Error: "method not allowed"})
		return
	}
	if _, err := controller.uiIdentity(request); err != nil {
		writeAppJSON(writer, http.StatusForbidden, appAPIResponse{Error: ErrUnauthorized.Error()})
		return
	}
	body, err := decodeAppWrite(request)
	if err != nil {
		writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: ErrInvalidCompose.Error()})
		return
	}
	switch strings.TrimSpace(body.Action) {
	case "status":
		controller.serveDeployStatus(writer, request, body)
	case "cancel":
		controller.serveDeployCancel(writer, request, body)
	default:
		controller.serveDeployStart(writer, request, body)
	}
}

func (controller *Controller) activityClock() time.Time {
	if controller != nil && controller.asyncJobs != nil {
		return controller.asyncJobs.currentTime()
	}
	return time.Now().UTC()
}

func (controller *Controller) recordSyncActivity(ctx context.Context, kind, source, status, appID, agentID, summary, errMsg string, startedAt time.Time) {
	if controller == nil || controller.asyncJobs == nil {
		return
	}
	now := controller.asyncJobs.currentTime()
	if startedAt.IsZero() {
		startedAt = now
	}
	startedUTC := startedAt.UTC()
	durationMS := now.Sub(startedUTC).Milliseconds()
	if durationMS < 0 {
		durationMS = 0
	}
	stage := status
	progress := 0
	if status == ActivityStatusSucceeded {
		stage = "completed"
		progress = 100
	}
	controller.asyncJobs.RecordSync(ctx, ActivityRecord{
		Kind:       kind,
		Source:     source,
		Status:     status,
		Stage:      stage,
		Progress:   progress,
		AppID:      appID,
		AgentID:    agentID,
		Summary:    summary,
		Error:      errMsg,
		StartedAt:  startedUTC.Format(time.RFC3339),
		UpdatedAt:  now.Format(time.RFC3339),
		FinishedAt: now.Format(time.RFC3339),
		DurationMS: durationMS,
	})
}

var (
	deployTaskPollMu       sync.RWMutex
	deployTaskPollInterval = 1500 * time.Millisecond
	deployTaskWatchTimeout = defaultAsyncJobTimeout
)

func currentDeployTaskPollInterval() time.Duration {
	deployTaskPollMu.RLock()
	interval := deployTaskPollInterval
	deployTaskPollMu.RUnlock()
	if interval <= 0 {
		return 1500 * time.Millisecond
	}
	return interval
}

func currentDeployTaskWatchTimeout() time.Duration {
	deployTaskPollMu.RLock()
	timeout := deployTaskWatchTimeout
	deployTaskPollMu.RUnlock()
	if timeout <= 0 {
		return defaultAsyncJobTimeout
	}
	return timeout
}

func deployProgressPercent(phase string) int {
	switch phase {
	case deployPhaseSucceeded:
		return 100
	case deployPhaseStarting:
		return 75
	case deployPhasePulling:
		return 45
	default:
		return 20
	}
}

func (controller *Controller) clearPendingDeploy(appID string) (pendingDeploy, string, bool) {
	controller.mu.Lock()
	pending, hasPending := controller.pendingDeploys[appID]
	taskID := controller.pendingDeployTasks[appID]
	delete(controller.pendingDeploys, appID)
	delete(controller.pendingDeployTasks, appID)
	controller.mu.Unlock()
	return pending, taskID, hasPending
}

func (controller *Controller) clearPendingDeployForTask(appID, taskID string) (pendingDeploy, bool) {
	controller.mu.Lock()
	defer controller.mu.Unlock()
	pending, hasPending := controller.pendingDeploys[appID]
	if !hasPending {
		return pendingDeploy{}, false
	}
	if taskID != "" && controller.pendingDeployTasks[appID] != taskID {
		return pendingDeploy{}, false
	}
	delete(controller.pendingDeploys, appID)
	delete(controller.pendingDeployTasks, appID)
	return pending, true
}

func (controller *Controller) finalizePendingDeploy(ctx context.Context, appID string, progress DeployProgress) (string, DeployProgress, bool) {
	pending, taskID, ok := controller.clearPendingDeploy(appID)
	if !ok {
		return "", progress, false
	}
	defer controller.allowImageObservation(appID)
	next, err := DeployComposeAppForAgent(ctx, controller.Apps(), pending.spec, pending.report, AppApplyExecutorFunc(func(context.Context, App) error {
		return nil
	}), controller.uiAuditor)
	if err != nil {
		progress.Error = publicAppActionError(err, "persist")
		if controller.asyncJobs != nil && taskID != "" {
			controller.asyncJobs.FinishExternalWithLog(taskID, ActivityStatusFailed, "部署应用 "+appID+" 失败", progress.Error, progress.Logs)
		}
		return pending.report.AgentID, progress, true
	}
	if err := controller.persistDeployedApp(ctx, appID, next, pending.existing, pending.autoUpdate); err != nil {
		progress.Error = publicAppActionError(err, "persist")
		if controller.asyncJobs != nil && taskID != "" {
			controller.asyncJobs.FinishExternalWithLog(taskID, ActivityStatusFailed, "部署应用 "+appID+" 失败", progress.Error, progress.Logs)
		}
		return pending.report.AgentID, progress, true
	}
	if controller.asyncJobs != nil && taskID != "" {
		controller.asyncJobs.FinishExternalWithLog(taskID, ActivityStatusSucceeded, "部署应用 "+appID+" 完成", "", progress.Logs)
	}
	return pending.report.AgentID, progress, true
}

func (controller *Controller) watchPendingDeployAsync(app App, taskID string) {
	if controller == nil || controller.uiDeploy == nil || controller.asyncJobs == nil || strings.TrimSpace(taskID) == "" {
		return
	}
	controller.asyncJobs.mu.Lock()
	baseCtx := controller.asyncJobs.baseCtx
	controller.asyncJobs.mu.Unlock()
	if baseCtx == nil {
		baseCtx = context.Background()
	}
	go func() {
		watchCtx, cancel := context.WithTimeout(baseCtx, currentDeployTaskWatchTimeout())
		defer cancel()
		finishOnTimeout := func() {
			if baseCtx.Err() != nil {
				return
			}
			if _, cleared := controller.clearPendingDeployForTask(app.ID, taskID); cleared {
				controller.allowImageObservation(app.ID)
				controller.asyncJobs.FinishExternal(taskID, ActivityStatusFailed, "部署应用 "+app.ID+" 失败", "部署等待超时")
			}
		}
		for {
			interval := currentDeployTaskPollInterval()
			timer := time.NewTimer(interval)
			select {
			case <-watchCtx.Done():
				timer.Stop()
				finishOnTimeout()
				return
			case <-timer.C:
			}
			controller.mu.Lock()
			activeTask := controller.pendingDeployTasks[app.ID]
			controller.mu.Unlock()
			if activeTask != taskID {
				return
			}
			pollCtx, pollCancel := context.WithTimeout(watchCtx, 10*time.Second)
			progress, err := controller.uiDeploy.DeployStatus(pollCtx, app)
			pollCancel()
			if err != nil {
				if watchCtx.Err() != nil {
					finishOnTimeout()
					return
				}
				continue
			}
			progress.AppID = app.ID
			if progress.Phase == deployPhaseSucceeded {
				finalizeCtx, finalizeCancel := context.WithTimeout(watchCtx, 30*time.Second)
				controller.finalizePendingDeploy(finalizeCtx, app.ID, progress)
				finalizeCancel()
				return
			}
			if deployTerminal(progress.Phase) {
				if _, cleared := controller.clearPendingDeployForTask(app.ID, taskID); cleared {
					controller.allowImageObservation(app.ID)
					status := ActivityStatusFailed
					summary := "部署应用 " + app.ID + " 失败"
					errMsg := strings.TrimSpace(progress.Error)
					if progress.Phase == deployPhaseCancelled {
						status = ActivityStatusCanceled
						summary = "部署应用 " + app.ID + " 已取消"
						if errMsg == "" {
							errMsg = "任务已取消"
						}
					} else if errMsg == "" {
						errMsg = "部署失败"
					}
					controller.asyncJobs.FinishExternalWithLog(taskID, status, summary, errMsg, progress.Logs)
				}
				return
			}
			controller.asyncJobs.UpdateExternalWithLog(taskID, progress.Phase, deployProgressPercent(progress.Phase), progress.Message, progress.Logs)
		}
	}()
}

func (controller *Controller) serveDeployStart(writer http.ResponseWriter, request *http.Request, body appWriteRequest) {
	accepted, ok := controller.acceptDeployBody(writer, request, body)
	if !ok {
		return
	}
	app := App{ID: body.ID, AgentID: accepted.report.AgentID, Compose: body.Compose, Env: accepted.environment, Generation: accepted.generation}
	if controller.uiDeploy == nil {
		controller.finishSyncDeploy(writer, request, accepted, body)
		return
	}
	releaseLock, locked := controller.tryLockAppExclusive(body.ID, "deploy-start:"+body.ID)
	if !locked {
		controller.allowImageObservation(body.ID)
		writeAppJSON(writer, http.StatusConflict, appAPIResponse{Error: "应用已有操作正在执行，请等待完成。"})
		return
	}
	defer releaseLock()
	startedAt := controller.activityClock()
	progress, err := controller.uiDeploy.StartDeploy(request.Context(), app)
	if err != nil {
		controller.allowImageObservation(body.ID)
		errMsg := publicAppActionError(err, "deploy")
		controller.recordSyncActivity(request.Context(), TaskKindAppDeploy, ActivitySourceManual, ActivityStatusFailed, body.ID, accepted.report.AgentID, "部署应用 "+body.ID+" 失败", errMsg, startedAt)
		writeAppJSON(writer, appStatus(err), appAPIResponse{Error: errMsg})
		return
	}
	progress.AppID = body.ID
	controller.mu.Lock()
	if controller.pendingDeploys == nil {
		controller.pendingDeploys = map[string]pendingDeploy{}
	}
	if controller.pendingDeployTasks == nil {
		controller.pendingDeployTasks = map[string]string{}
	}
	controller.pendingDeploys[body.ID] = pendingDeploy{
		spec: ComposeDeploySpec{
			AppID: body.ID, Generation: accepted.generation, Compose: body.Compose,
			WorkDirRoot: controller.uiWorkDirRoot, Env: accepted.environment, Confirm: body.Confirm, AgentID: accepted.report.AgentID,
		},
		report: accepted.report, autoUpdate: body.AutoUpdate, existing: accepted.existing,
	}
	var deployTask *ActivityRecord
	var taskID string
	if controller.asyncJobs != nil {
		cancelApp := app
		deployTaskID := newAsyncTaskID("task")
		cancelFn := func() {
			go func() {
				controller.mu.Lock()
				stillActive := controller.pendingDeployTasks[cancelApp.ID] == deployTaskID
				controller.mu.Unlock()
				if stillActive {
					cancelCtx, cancelTimeout := context.WithTimeout(context.Background(), 15*time.Second)
					_ = controller.uiDeploy.CancelDeploy(cancelCtx, cancelApp)
					cancelTimeout()
				}
				if _, hadPending := controller.clearPendingDeployForTask(cancelApp.ID, deployTaskID); hadPending {
					controller.allowImageObservation(cancelApp.ID)
				}
				if controller.asyncJobs != nil {
					controller.asyncJobs.FinishExternal(deployTaskID, ActivityStatusCanceled, "部署应用 "+cancelApp.ID+" 已取消", "任务已取消")
				}
			}()
		}
		rec := controller.asyncJobs.RegisterExternal(asyncTaskSpec{
			ID:         deployTaskID,
			Kind:       TaskKindAppDeploy,
			Source:     ActivitySourceManual,
			AppID:      body.ID,
			AgentID:    accepted.report.AgentID,
			Summary:    "部署应用 " + body.ID,
			Cancelable: true,
		}, cancelFn)
		if rec.ID != "" {
			taskID = rec.ID
			controller.pendingDeployTasks[body.ID] = rec.ID
			if !deployTerminal(progress.Phase) {
				controller.asyncJobs.UpdateExternalWithLog(rec.ID, progress.Phase, deployProgressPercent(progress.Phase), progress.Message, progress.Logs)
				if res, found, _ := controller.asyncJobs.GetTask(request.Context(), rec.ID); found {
					rec = res.Record
				}
			}
			deployTask = &rec
		}
	}
	controller.mu.Unlock()
	if progress.Phase == deployPhaseSucceeded {
		controller.completePendingDeploy(writer, request, body.ID, progress)
		return
	}
	if deployTerminal(progress.Phase) {
		_, clearedTaskID, _ := controller.clearPendingDeploy(body.ID)
		controller.allowImageObservation(body.ID)
		if controller.asyncJobs != nil && clearedTaskID != "" {
			status := ActivityStatusFailed
			summary := "部署应用 " + body.ID + " 失败"
			errMsg := strings.TrimSpace(progress.Error)
			if progress.Phase == deployPhaseCancelled {
				status = ActivityStatusCanceled
				summary = "部署应用 " + body.ID + " 已取消"
				if errMsg == "" {
					errMsg = "任务已取消"
				}
			} else if errMsg == "" {
				errMsg = "部署失败"
			}
			controller.asyncJobs.FinishExternalWithLog(clearedTaskID, status, summary, errMsg, progress.Logs)
			if res, found, _ := controller.asyncJobs.GetTask(request.Context(), clearedTaskID); found {
				rec := res.Record
				deployTask = &rec
			}
		}
	} else if taskID != "" {
		controller.watchPendingDeployAsync(app, taskID)
	}
	writeAppJSON(writer, http.StatusOK, appAPIResponse{Deploy: &progress, Task: deployTask})
}

func (controller *Controller) finishSyncDeploy(writer http.ResponseWriter, request *http.Request, accepted deployAcceptance, body appWriteRequest) {
	releaseLock, locked := controller.tryLockAppExclusive(body.ID, "deploy:"+body.ID)
	if !locked {
		controller.allowImageObservation(body.ID)
		writeAppJSON(writer, http.StatusConflict, appAPIResponse{Error: "应用已有操作正在执行，请等待完成。"})
		return
	}
	defer releaseLock()
	startedAt := controller.activityClock()
	next, err := DeployComposeAppForAgent(request.Context(), controller.Apps(), ComposeDeploySpec{
		AppID: body.ID, Generation: accepted.generation, Compose: body.Compose, WorkDirRoot: controller.uiWorkDirRoot, Env: accepted.environment, Confirm: body.Confirm,
	}, accepted.report, controller.uiApply, controller.uiAuditor)
	if err != nil {
		controller.allowImageObservation(body.ID)
		errMsg := publicAppActionError(err, "deploy")
		controller.recordSyncActivity(request.Context(), TaskKindAppDeploy, ActivitySourceManual, ActivityStatusFailed, body.ID, accepted.report.AgentID, "部署应用 "+body.ID+" 失败", errMsg, startedAt)
		writeAppJSON(writer, appStatus(err), appAPIResponse{Error: errMsg})
		return
	}
	if err := controller.persistDeployedApp(request.Context(), body.ID, next, accepted.existing, body.AutoUpdate); err != nil {
		controller.allowImageObservation(body.ID)
		errMsg := publicAppActionError(err, "persist")
		var policy deployPolicyError
		if errors.As(err, &policy) {
			errMsg = policy.Error()
		}
		controller.recordSyncActivity(request.Context(), TaskKindAppDeploy, ActivitySourceManual, ActivityStatusFailed, body.ID, accepted.report.AgentID, "部署应用 "+body.ID+" 失败", errMsg, startedAt)
		writePersistError(writer, err)
		return
	}
	controller.allowImageObservation(body.ID)
	controller.recordSyncActivity(request.Context(), TaskKindAppDeploy, ActivitySourceManual, ActivityStatusSucceeded, body.ID, accepted.report.AgentID, "部署应用 "+body.ID+" 完成", "", startedAt)
	progress := DeployProgress{AppID: body.ID, Phase: deployPhaseSucceeded, Message: deployPhaseMessage(deployPhaseSucceeded), Logs: "Compose 已应用。\n"}
	response := controller.appCollectionResponse(request.Context(), accepted.report.AgentID)
	response.Deploy = &progress
	writeAppJSON(writer, http.StatusOK, response)
}

func (controller *Controller) serveDeployStatus(writer http.ResponseWriter, request *http.Request, body appWriteRequest) {
	app, progress, err := controller.readRemoteDeploy(request.Context(), body)
	if err != nil {
		writeAppJSON(writer, appStatus(err), appAPIResponse{Error: publicAppActionError(err, "deploy")})
		return
	}
	if progress.Phase == deployPhaseSucceeded {
		controller.completePendingDeploy(writer, request, app.ID, progress)
		return
	}
	if deployTerminal(progress.Phase) {
		_, taskID, hadPending := controller.clearPendingDeploy(app.ID)
		if hadPending || taskID != "" {
			controller.allowImageObservation(app.ID)
			if controller.asyncJobs != nil && taskID != "" {
				status := ActivityStatusFailed
				summary := "部署应用 " + app.ID + " 失败"
				errMsg := strings.TrimSpace(progress.Error)
				if progress.Phase == deployPhaseCancelled {
					status = ActivityStatusCanceled
					summary = "部署应用 " + app.ID + " 已取消"
					if errMsg == "" {
						errMsg = "任务已取消"
					}
				} else if errMsg == "" {
					errMsg = "部署失败"
				}
				controller.asyncJobs.FinishExternalWithLog(taskID, status, summary, errMsg, progress.Logs)
			}
		}
	} else if controller.asyncJobs != nil {
		controller.mu.Lock()
		taskID := controller.pendingDeployTasks[app.ID]
		controller.mu.Unlock()
		if taskID != "" {
			controller.asyncJobs.UpdateExternalWithLog(taskID, progress.Phase, deployProgressPercent(progress.Phase), progress.Message, progress.Logs)
		}
	}
	writeAppJSON(writer, http.StatusOK, appAPIResponse{Deploy: &progress})
}

func (controller *Controller) serveDeployCancel(writer http.ResponseWriter, request *http.Request, body appWriteRequest) {
	app, _, err := controller.deploySubject(body)
	if err != nil {
		writeAppJSON(writer, appStatus(err), appAPIResponse{Error: publicAppActionError(err, "deploy")})
		return
	}
	if controller.uiDeploy == nil {
		writeAppJSON(writer, http.StatusServiceUnavailable, appAPIResponse{Error: publicAppActionError(ErrTypedHandlesUnavailable, "deploy")})
		return
	}
	if err := controller.uiDeploy.CancelDeploy(request.Context(), app); err != nil {
		writeAppJSON(writer, appStatus(err), appAPIResponse{Error: "节点未确认停止部署，请查看部署进度。"})
		return
	}
	_, taskID, _ := controller.clearPendingDeploy(app.ID)
	if controller.asyncJobs != nil && taskID != "" {
		controller.asyncJobs.FinishExternal(taskID, ActivityStatusCanceled, "部署应用 "+app.ID+" 已取消", "任务已取消")
	}
	controller.allowImageObservation(app.ID)
	progress := DeployProgress{AppID: app.ID, Phase: deployPhaseCancelled, Message: deployPhaseMessage(deployPhaseCancelled)}
	writeAppJSON(writer, http.StatusOK, appAPIResponse{Deploy: &progress})
}

func (controller *Controller) completePendingDeploy(writer http.ResponseWriter, request *http.Request, appID string, progress DeployProgress) {
	agentID, finalized, hadPending := controller.finalizePendingDeploy(request.Context(), appID, progress)
	if !hadPending {
		response := controller.appCollectionResponse(request.Context(), "")
		response.Deploy = &finalized
		writeAppJSON(writer, http.StatusOK, response)
		return
	}
	if finalized.Error != "" {
		writeAppJSON(writer, http.StatusOK, appAPIResponse{Deploy: &finalized})
		return
	}
	response := controller.appCollectionResponse(request.Context(), agentID)
	response.Deploy = &finalized
	writeAppJSON(writer, http.StatusOK, response)
}

type deployAcceptance struct {
	report      AgentEngineReport
	existing    App
	environment string
	generation  string
}

func (controller *Controller) acceptDeployBody(writer http.ResponseWriter, request *http.Request, body appWriteRequest) (deployAcceptance, bool) {
	if controller.isAppBusy(body.ID) {
		writeAppJSON(writer, http.StatusConflict, appAPIResponse{Error: "应用已有操作正在执行，请等待完成。"})
		return deployAcceptance{}, false
	}
	agentID := strings.TrimSpace(body.AgentID)
	if !validAgentID(agentID) {
		writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: "agent_id is required"})
		return deployAcceptance{}, false
	}
	existingApp, existing := controller.appByID(body.ID)
	environment := body.Env
	if existing && strings.TrimSpace(environment) == "" {
		environment = existingApp.Env
	}
	if !existing || strings.TrimSpace(environment) != "" {
		if err := validateRequiredComposeVariables(body.Compose, environment); err != nil {
			writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: err.Error()})
			return deployAcceptance{}, false
		}
	}
	// A cached engine report can outlive the node task stream. Probe before
	// the single deployment write, so only the read can be retried.
	report, err := controller.observeAgentWithOptions(request.Context(), agentID, true)
	if err != nil {
		writeAppJSON(writer, appStatus(err), appAPIResponse{Error: publicAppActionError(err, "engine")})
		return deployAcceptance{}, false
	}
	if !report.Online {
		writeAppJSON(writer, appStatus(ErrAgentOffline), appAPIResponse{Error: publicAppActionError(ErrAgentOffline, "engine")})
		return deployAcceptance{}, false
	}
	if !ProjectEngine(ObservationFromReport(report)).Ready {
		writeAppJSON(writer, appStatus(ErrEngineNotReady), appAPIResponse{Error: publicAppActionError(ErrEngineNotReady, "engine")})
		return deployAcceptance{}, false
	}
	generation := controller.lifecycleGeneration()
	preview, previewErr := PreviewComposeDocument(body.ID, generation, body.Compose, "")
	if previewErr != nil {
		writeAppJSON(writer, appStatus(previewErr), appAPIResponse{Error: publicAppActionError(previewErr, "deploy")})
		return deployAcceptance{}, false
	}
	if RequiresRiskConfirmation(preview) && body.Confirm != preview.Digest {
		writeRiskDenied(writer, preview, ErrInvalidPreview, "deploy")
		return deployAcceptance{}, false
	}
	controller.pinComposeSaveObservation(body.ID)
	return deployAcceptance{report: report, existing: existingApp, environment: environment, generation: generation}, true
}

func (controller *Controller) deploySubject(body appWriteRequest) (App, pendingDeploy, error) {
	if !validID(body.ID) || !validAgentID(strings.TrimSpace(body.AgentID)) {
		return App{}, pendingDeploy{}, ErrInvalidCompose
	}
	controller.mu.Lock()
	pending, ok := controller.pendingDeploys[body.ID]
	controller.mu.Unlock()
	if ok {
		return App{ID: pending.spec.AppID, AgentID: pending.spec.AgentID, Compose: pending.spec.Compose, Env: pending.spec.Env, Generation: pending.spec.Generation}, pending, nil
	}
	if app, found := controller.appByID(body.ID); found {
		return app, pendingDeploy{}, nil
	}
	return App{ID: body.ID, AgentID: strings.TrimSpace(body.AgentID)}, pendingDeploy{}, nil
}

func (controller *Controller) readRemoteDeploy(ctx context.Context, body appWriteRequest) (App, DeployProgress, error) {
	app, _, err := controller.deploySubject(body)
	if err != nil {
		return App{}, DeployProgress{}, err
	}
	if controller.uiDeploy == nil {
		return app, DeployProgress{}, ErrTypedHandlesUnavailable
	}
	progress, err := controller.uiDeploy.DeployStatus(ctx, app)
	if err != nil {
		return app, DeployProgress{}, err
	}
	progress.AppID = app.ID
	return app, progress, nil
}

func (controller *Controller) serveAppItem(writer http.ResponseWriter, request *http.Request, appID, action string) {
	if action != "get" && action != "inspect" && action != "meta" && action != "diagnostics" && action != "quick-config" && action != "revisions" && request.Method != http.MethodPost {
		writer.Header().Set("Allow", http.MethodPost)
		writeAppJSON(writer, http.StatusMethodNotAllowed, appAPIResponse{Error: "method not allowed"})
		return
	}
	if _, err := controller.uiIdentity(request); err != nil {
		writeAppJSON(writer, http.StatusForbidden, appAPIResponse{Error: ErrUnauthorized.Error()})
		return
	}
	app, ok := controller.appByID(appID)
	if !ok {
		writeAppJSON(writer, http.StatusNotFound, appAPIResponse{Error: "app is unknown"})
		return
	}
	if (action == "update" || action == "rollback") && request.URL.Query().Get("job") != "" {
		controller.serveImageUpdateStatus(writer, appID, request.URL.Query().Get("job"))
		return
	}
	readOnlyAction := action == "get" || action == "logs" || action == "files" || action == "files/download" ||
		action == "inspect" || action == "meta" || action == "diagnostics" ||
		action == "quick-config" || action == "quick-config/apply-draft" || action == "revisions" ||
		action == "migrate/preview" || action == "bundle/export"
	if !readOnlyAction && controller.isAppBusy(appID) {
		writeAppJSON(writer, http.StatusConflict, appAPIResponse{Error: "应用已有操作正在执行，请等待完成。"})
		return
	}
	if action != "get" && action != "http-rule" && action != "http-rule-delete" && action != "meta" &&
		action != "diagnostics" && action != "quick-config" && action != "quick-config/apply-draft" && action != "revisions" &&
		action != "migrate/preview" && action != "bundle/export" {
		if err := controller.requireMutableAgent(request.Context(), app); err != nil {
			writeAppJSON(writer, appStatus(err), appAPIResponse{Error: publicAppActionError(err, action)})
			return
		}
	}
	switch action {
	case "get":
		if request.Method != http.MethodGet && request.Method != http.MethodHead {
			writer.Header().Set("Allow", "GET, HEAD")
			writeAppJSON(writer, http.StatusMethodNotAllowed, appAPIResponse{Error: "method not allowed"})
			return
		}
		listed, listErr := controller.listHostHTTPRules(request.Context(), app.AgentID)
		forceRefresh := strings.TrimSpace(request.URL.Query().Get("refresh")) == "1"
		probe := controller.observeSingleAppRuntime(request.Context(), app, forceRefresh)
		controller.emitRuntimeAnomalies(request.Context(), app, probe)
		view := controller.appViewForWithRuntime(request.Context(), app, listed, true, true, probe)
		view.Compose = app.Compose
		view.Env = app.Env
		if listErr != nil {
			view.RulesError = publicAppActionError(listErr, "http-rule-list")
		}
		controller.decorateBackupPanel(request.Context(), app, &view)
		controller.decorateSingleAppMeta(request.Context(), &view)
		writeAppJSON(writer, http.StatusOK, appAPIResponse{App: &view})
	case "delete":
		releaseLock, locked := controller.tryLockAppExclusive(appID, "delete:"+appID)
		if !locked {
			writeAppJSON(writer, http.StatusConflict, appAPIResponse{Error: "应用已有操作正在执行，请等待完成。"})
			return
		}
		defer releaseLock()
		body, _ := decodeAppWrite(request)
		if body.Confirm != appID {
			writeAppJSON(writer, appStatus(ErrDeleteUnconfirmed), appAPIResponse{Error: publicAppActionError(ErrDeleteUnconfirmed, "delete")})
			return
		}
		startedAt := controller.activityClock()
		operationCtx := withHostOperationKey(request.Context(), request.Header.Get(appOperationHeader))
		droppedRules, err := controller.deleteListedAppHTTPRules(operationCtx, app)
		if err != nil {
			errMsg := publicAppActionError(err, "http-rule-delete")
			controller.recordSyncActivity(request.Context(), TaskKindAppDelete, ActivitySourceManual, ActivityStatusFailed, app.ID, app.AgentID, "删除应用 "+app.ID+" 失败", errMsg, startedAt)
			response := controller.appCollectionResponse(request.Context(), app.AgentID)
			response.Error = errMsg
			writeAppJSON(writer, appStatus(err), response)
			return
		}
		controller.invalidateObservation(appID)
		if _, err := DeleteManagedApp(request.Context(), controller.Apps(), appID, true, controller.uiRemove, controller.uiAuditor); err != nil {
			controller.allowImageObservation(appID)
			stage := "delete"
			if droppedRules {
				stage = "delete-after-rules"
			}
			errMsg := publicAppActionError(err, stage)
			controller.recordSyncActivity(request.Context(), TaskKindAppDelete, ActivitySourceManual, ActivityStatusFailed, app.ID, app.AgentID, "删除应用 "+app.ID+" 失败", errMsg, startedAt)
			response := controller.appCollectionResponse(request.Context(), app.AgentID)
			response.Error = errMsg
			writeAppJSON(writer, appStatus(err), response)
			return
		}
		if err := controller.deleteAppFromState(request.Context(), appID); err != nil {
			errMsg := publicAppActionError(err, "persist")
			controller.recordSyncActivity(request.Context(), TaskKindAppDelete, ActivitySourceManual, ActivityStatusFailed, app.ID, app.AgentID, "删除应用 "+app.ID+" 失败", errMsg, startedAt)
			writeAppJSON(writer, appStatus(err), appAPIResponse{Error: errMsg})
			return
		}
		if err := controller.clearAppRuntime(request.Context(), appID); err != nil {
			errMsg := publicAppActionError(err, "persist")
			controller.recordSyncActivity(request.Context(), TaskKindAppDelete, ActivitySourceManual, ActivityStatusFailed, app.ID, app.AgentID, "删除应用 "+app.ID+" 失败", errMsg, startedAt)
			writeAppJSON(writer, appStatus(err), appAPIResponse{Error: errMsg})
			return
		}
		if err := controller.clearAppDeployment(request.Context(), appID); err != nil {
			errMsg := publicAppActionError(err, "persist")
			controller.recordSyncActivity(request.Context(), TaskKindAppDelete, ActivitySourceManual, ActivityStatusFailed, app.ID, app.AgentID, "删除应用 "+app.ID+" 失败", errMsg, startedAt)
			writeAppJSON(writer, appStatus(err), appAPIResponse{Error: errMsg})
			return
		}
		if controller.appMetaStore != nil {
			_ = controller.appMetaStore.Delete(request.Context(), appID)
		}
		if controller.revisionStore != nil {
			_ = controller.revisionStore.DeleteApp(request.Context(), appID)
		}
		controller.publishHTTPBackendOffers(request.Context())
		controller.recordSyncActivity(request.Context(), TaskKindAppDelete, ActivitySourceManual, ActivityStatusSucceeded, app.ID, app.AgentID, "删除应用 "+app.ID+" 完成", "", startedAt)
		writeAppJSON(writer, http.StatusOK, controller.appCollectionResponse(request.Context(), app.AgentID))
	case "start":
		releaseLock, locked := controller.tryLockAppExclusive(appID, "start:"+appID)
		if !locked {
			writeAppJSON(writer, http.StatusConflict, appAPIResponse{Error: "应用已有操作正在执行，请等待完成。"})
			return
		}
		defer releaseLock()
		startedAt := controller.activityClock()
		if err := StartManaged(request.Context(), app, controller.uiStart, controller.uiAuditor); err != nil {
			errMsg := publicAppActionError(err, "start")
			controller.recordSyncActivity(request.Context(), TaskKindAppStart, ActivitySourceManual, ActivityStatusFailed, app.ID, app.AgentID, "启动应用 "+app.ID+" 失败", errMsg, startedAt)
			writeAppJSON(writer, appStatus(err), appAPIResponse{Error: errMsg})
			return
		}
		if err := controller.setAppRunning(request.Context(), appID, true); err != nil {
			errMsg := publicAppActionError(err, "persist")
			controller.recordSyncActivity(request.Context(), TaskKindAppStart, ActivitySourceManual, ActivityStatusFailed, app.ID, app.AgentID, "启动应用 "+app.ID+" 失败", errMsg, startedAt)
			writeAppJSON(writer, appStatus(err), appAPIResponse{Error: errMsg})
			return
		}
		controller.publishHTTPBackendOffers(request.Context())
		controller.recordSyncActivity(request.Context(), TaskKindAppStart, ActivitySourceManual, ActivityStatusSucceeded, app.ID, app.AgentID, "启动应用 "+app.ID+" 完成", "", startedAt)
		writeAppJSON(writer, http.StatusOK, controller.appCollectionResponse(request.Context(), app.AgentID))
	case "stop":
		releaseLock, locked := controller.tryLockAppExclusive(appID, "stop:"+appID)
		if !locked {
			writeAppJSON(writer, http.StatusConflict, appAPIResponse{Error: "应用已有操作正在执行，请等待完成。"})
			return
		}
		defer releaseLock()
		startedAt := controller.activityClock()
		if err := StopManaged(request.Context(), app, controller.uiStop, controller.uiAuditor); err != nil {
			errMsg := publicAppActionError(err, "stop")
			controller.recordSyncActivity(request.Context(), TaskKindAppStop, ActivitySourceManual, ActivityStatusFailed, app.ID, app.AgentID, "停止应用 "+app.ID+" 失败", errMsg, startedAt)
			writeAppJSON(writer, appStatus(err), appAPIResponse{Error: errMsg})
			return
		}
		if err := controller.setAppRunning(request.Context(), appID, false); err != nil {
			errMsg := publicAppActionError(err, "persist")
			controller.recordSyncActivity(request.Context(), TaskKindAppStop, ActivitySourceManual, ActivityStatusFailed, app.ID, app.AgentID, "停止应用 "+app.ID+" 失败", errMsg, startedAt)
			writeAppJSON(writer, appStatus(err), appAPIResponse{Error: errMsg})
			return
		}
		controller.publishHTTPBackendOffers(request.Context())
		controller.recordSyncActivity(request.Context(), TaskKindAppStop, ActivitySourceManual, ActivityStatusSucceeded, app.ID, app.AgentID, "停止应用 "+app.ID+" 完成", "", startedAt)
		writeAppJSON(writer, http.StatusOK, controller.appCollectionResponse(request.Context(), app.AgentID))
	case "restart":
		releaseLock, locked := controller.tryLockAppExclusive(appID, "restart:"+appID)
		if !locked {
			writeAppJSON(writer, http.StatusConflict, appAPIResponse{Error: "应用已有操作正在执行，请等待完成。"})
			return
		}
		defer releaseLock()
		startedAt := controller.activityClock()
		if err := RestartManaged(request.Context(), app, controller.uiRestart, controller.uiAuditor); err != nil {
			errMsg := publicAppActionError(err, "restart")
			controller.recordSyncActivity(request.Context(), TaskKindAppRestart, ActivitySourceManual, ActivityStatusFailed, app.ID, app.AgentID, "重启应用 "+app.ID+" 失败", errMsg, startedAt)
			writeAppJSON(writer, appStatus(err), appAPIResponse{Error: errMsg})
			return
		}
		if err := controller.setAppRunning(request.Context(), appID, true); err != nil {
			errMsg := publicAppActionError(err, "persist")
			controller.recordSyncActivity(request.Context(), TaskKindAppRestart, ActivitySourceManual, ActivityStatusFailed, app.ID, app.AgentID, "重启应用 "+app.ID+" 失败", errMsg, startedAt)
			writeAppJSON(writer, appStatus(err), appAPIResponse{Error: errMsg})
			return
		}
		controller.publishHTTPBackendOffers(request.Context())
		controller.recordSyncActivity(request.Context(), TaskKindAppRestart, ActivitySourceManual, ActivityStatusSucceeded, app.ID, app.AgentID, "重启应用 "+app.ID+" 完成", "", startedAt)
		writeAppJSON(writer, http.StatusOK, controller.appCollectionResponse(request.Context(), app.AgentID))
	case "service-action":
		controller.serveAppServiceAction(writer, request, app)
	case "inspect":
		controller.serveAppInspect(writer, request, app)
	case "diagnostics":
		controller.serveAppDiagnostics(writer, request, app)
	case "quick-config":
		controller.serveAppQuickConfig(writer, request, app)
	case "quick-config/apply-draft":
		controller.serveAppQuickConfigApplyDraft(writer, request, app)
	case "revisions":
		controller.serveAppRevisions(writer, request, app)
	case "revisions/rollback":
		controller.serveAppRevisionRollback(writer, request, app)
	case "meta":
		controller.serveAppMeta(writer, request, app)
	case "update":
		body, err := decodeAppWrite(request)
		if err != nil {
			writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: ErrInvalidCompose.Error()})
			return
		}
		if len(body.Services) > 0 && request.URL.Query().Get("async") == "1" {
			controller.startImageUpdate(writer, request, app, body)
			return
		}
		releaseLock, locked := controller.tryLockAppExclusive(appID, "update:"+appID)
		if !locked {
			writeAppJSON(writer, http.StatusConflict, appAPIResponse{Error: "应用已有操作正在执行，请等待完成。"})
			return
		}
		defer releaseLock()
		startedAt := controller.activityClock()
		if body.BackupBeforeUpdate && len(body.Services) > 0 {
			if _, backupErr := controller.runPreUpdateBackup(request.Context(), app, body.BackupRepositoryID, nil); backupErr != nil {
				controller.recordSyncActivity(request.Context(), TaskKindAppUpdate, ActivitySourceManual, ActivityStatusFailed, app.ID, app.AgentID, "更新应用 "+app.ID+" 失败", backupErr.Error(), startedAt)
				writeAppJSON(writer, http.StatusConflict, appAPIResponse{Error: backupErr.Error()})
				return
			}
		}
		if err := controller.applyManualServiceUpdate(request.Context(), writer, app, body); err != nil {
			controller.recordSyncActivity(request.Context(), TaskKindAppUpdate, ActivitySourceManual, ActivityStatusFailed, app.ID, app.AgentID, "更新应用 "+app.ID+" 失败", publicAppActionError(err, "update"), startedAt)
			return
		}
		controller.recordSyncActivity(request.Context(), TaskKindAppUpdate, ActivitySourceManual, ActivityStatusSucceeded, app.ID, app.AgentID, "更新应用 "+app.ID+" 完成", "", startedAt)
	case "rollback":
		if request.URL.Query().Get("async") == "1" {
			controller.startImageOperation(writer, request, app, func(ctx context.Context, response *imageUpdateResponse) {
				_ = controller.applyAppRollback(ctx, response, app)
			})
		} else {
			releaseLock, locked := controller.tryLockAppExclusive(appID, "rollback:"+appID)
			if !locked {
				writeAppJSON(writer, http.StatusConflict, appAPIResponse{Error: "应用已有操作正在执行，请等待完成。"})
				return
			}
			defer releaseLock()
			startedAt := controller.activityClock()
			if err := controller.applyAppRollback(request.Context(), writer, app); err != nil {
				controller.recordSyncActivity(request.Context(), TaskKindAppRollback, ActivitySourceManual, ActivityStatusFailed, app.ID, app.AgentID, "回滚应用 "+app.ID+" 失败", publicAppActionError(err, "rollback"), startedAt)
				return
			}
			controller.recordSyncActivity(request.Context(), TaskKindAppRollback, ActivitySourceManual, ActivityStatusSucceeded, app.ID, app.AgentID, "回滚应用 "+app.ID+" 完成", "", startedAt)
		}
	case "http-rule":
		body, err := decodeAppWrite(request)
		if err != nil {
			writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: ErrEmptyIngressDomain.Error()})
			return
		}
		operationCtx := withHostOperationKey(request.Context(), request.Header.Get(appOperationHeader))
		rules, err := CreateHTTPRuleFromPublishedPort(operationCtx, controller.uiHTTPRule, controller.uiHTTPRuleList, app, nil, body.Domain, body.Port, controller.uiAuditor)
		if err != nil {
			response := controller.appCollectionResponse(request.Context(), app.AgentID)
			response.Error = publicAppActionError(err, "http-rule")
			writeAppJSON(writer, appStatus(err), response)
			return
		}
		controller.publishHTTPBackendOffers(request.Context())
		response := controller.appCollectionResponse(request.Context(), app.AgentID)
		response.Rules = rules
		writeAppJSON(writer, http.StatusOK, response)
	case "http-rule-delete":
		body, err := decodeAppWrite(request)
		if err != nil {
			writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: ErrEmptyHTTPRuleRef.Error()})
			return
		}
		operationCtx := withHostOperationKey(request.Context(), request.Header.Get(appOperationHeader))
		rules, err := DeleteHTTPRule(operationCtx, controller.uiHTTPRuleDelete, controller.uiHTTPRuleList, app, nil, body.RuleRef, controller.uiAuditor)
		if err != nil {
			response := controller.appCollectionResponse(request.Context(), app.AgentID)
			response.Error = publicAppActionError(err, "http-rule-delete")
			writeAppJSON(writer, appStatus(err), response)
			return
		}
		controller.publishHTTPBackendOffers(request.Context())
		response := controller.appCollectionResponse(request.Context(), app.AgentID)
		response.Rules = rules
		writeAppJSON(writer, http.StatusOK, response)
	case "logs":
		controller.serveAppLogs(writer, request, app)
	case "files":
		controller.serveAppFiles(writer, request, app)
	case "files/download":
		controller.serveAppFilesDownload(writer, request, app)
	case "migrate/preview":
		controller.serveAppMigratePreview(writer, request, app)
	case "migrate":
		controller.serveAppMigrate(writer, request, app)
	case "bundle/export":
		controller.serveAppBundleExport(writer, request, app)
	default:
		http.Error(writer, "Docker 应用页未找到", http.StatusNotFound)
	}
}

// decorateBackupPanel attaches the global S3 repository pool metadata, the
// Compose backup scope preview, and this app's newest-first backup records to
// one app detail view.
func (controller *Controller) decorateBackupPanel(ctx context.Context, app App, view *appView) {
	center := controller.projectBackupCenter(ctx)
	view.Backup = &backupAppPanelView{
		RepositoryCount:     len(center.Repositories),
		DefaultRepositoryID: center.DefaultRepositoryID,
		Repositories:        center.Repositories,
	}
	view.BackupScope = projectBackupScope(app.Compose)
	view.Backups = []backupRecordView{}
	if center.RecordsError != "" {
		view.BackupsError = center.RecordsError
		return
	}
	for _, record := range center.Records {
		if record.AppID != view.ID {
			continue
		}
		view.Backups = append(view.Backups, record)
	}
}

func (controller *Controller) projectBackupCenter(ctx context.Context) backupCenterView {
	settings := controller.BackupSettingsSnapshot()
	defaultRepoID := ""
	if def, ok := settings.DefaultRepository(); ok {
		defaultRepoID = def.ID
	}
	center := backupCenterView{
		Repositories:        []backupRepositoryView{},
		DefaultRepositoryID: defaultRepoID,
		Records:             []backupRecordView{},
	}
	var rawRecords []BackupRecord
	if controller.uiBackup == nil {
		center.RecordsError = "备份服务不可用，请确认插件宿主连接后重试"
	} else {
		records, err := controller.uiBackup.ListBackups(ctx)
		if err != nil {
			center.RecordsError = "备份记录读取失败，请刷新后重试"
		} else {
			rawRecords = records
		}
	}
	repoCounts := make(map[string]int, len(settings.S3Repositories))
	for _, rec := range rawRecords {
		repoCounts[rec.RepositoryID]++
	}
	for _, repo := range settings.S3Repositories {
		center.Repositories = append(center.Repositories, projectBackupRepositoryView(repo, repoCounts[repo.ID]))
	}
	center.Records = controller.projectBackupRecordViews(settings, rawRecords)
	return center
}

func projectBackupRepositoryView(repo BackupS3Repository, recordCount int) backupRepositoryView {
	normalized := repo.Normalized()
	return backupRepositoryView{
		TestAgentID:           normalized.TestAgentID,
		ID:                    normalized.ID,
		Name:                  normalized.Name,
		Endpoint:              normalized.Endpoint,
		Region:                normalized.Region,
		Bucket:                normalized.Bucket,
		Prefix:                normalized.Prefix,
		IsDefault:             normalized.IsDefault,
		PlaintextHTTP:         normalized.IsPlaintextHTTP(),
		CredentialsConfigured: normalized.CredentialsConfigured(),
		RecordCount:           recordCount,
	}
}

func (controller *Controller) projectBackupRecordViews(settings BackupSettings, records []BackupRecord) []backupRecordView {
	apps := controller.Apps()
	appExists := make(map[string]bool, len(apps))
	for _, app := range apps {
		appExists[app.ID] = true
	}
	repoNames := make(map[string]string, len(settings.S3Repositories))
	for _, repo := range settings.S3Repositories {
		repoNames[repo.ID] = repo.Name
	}
	views := make([]backupRecordView, 0, len(records))
	for _, rec := range records {
		views = append(views, projectBackupRecordView(rec, appExists[rec.AppID], repoNames))
	}
	return views
}

func projectBackupRecordView(record BackupRecord, appExists bool, repoNames map[string]string) backupRecordView {
	repoName, ok := repoNames[record.RepositoryID]
	missing := !ok
	if missing {
		repoName = record.RepositoryID
	}
	return backupRecordView{
		ID:                record.ID,
		AppID:             record.AppID,
		AppExists:         appExists,
		OriginAgentID:     record.OriginAgentID,
		RepositoryID:      record.RepositoryID,
		RepositoryName:    repoName,
		RepositoryMissing: missing,
		ObjectKey:         record.ObjectKey,
		Created:           record.Created,
		SizeBytes:         record.SizeBytes,
		Note:              record.Note,
		ComposePreview:    record.ComposePreview,
	}
}

func (controller *Controller) applyManualServiceUpdate(ctx context.Context, writer http.ResponseWriter, app App, body appWriteRequest) error {
	updated := cloneApp(app)
	locks, err := mergeImageLocks(updated.ImageLocks, body.Locks)
	if err != nil {
		writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: err.Error()})
		return err
	}
	ignores, err := mergeIgnoredUpdates(updated.IgnoredUpdates, body.Ignore)
	if err != nil {
		writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: err.Error()})
		return err
	}
	updated.ImageLocks = locks
	updated.IgnoredUpdates = ignores
	for _, item := range body.Ignore {
		if !knownComposeService(updated, item.Service) {
			writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: ErrUnknownService.Error()})
			return ErrUnknownService
		}
	}
	for service := range body.Locks {
		if !knownComposeService(updated, service) {
			writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: ErrUnknownService.Error()})
			return ErrUnknownService
		}
	}
	serviceTags := make(map[string]string, len(body.Services))
	for _, item := range body.Services {
		name := strings.TrimSpace(item.Name)
		tag := strings.TrimSpace(item.Tag)
		if name == "" && tag == "" {
			continue
		}
		if !knownComposeService(updated, name) {
			writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: ErrUnknownService.Error()})
			return ErrUnknownService
		}
		if !boundedText(tag, 128) {
			writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: "image tag is invalid"})
			return ErrInvalidCompose
		}
		serviceTags[name] = tag
	}
	if isBackgroundImageUpdate(ctx) {
		ctx = withImageUpdateServices(ctx, selectedImageUpdateServices(serviceTags))
	}
	nextCompose := rewriteComposeServiceTags(updated.Compose, serviceTags)
	composeChanged := nextCompose != updated.Compose
	policyChanged := !mapsEqualString(updated.ImageLocks, app.ImageLocks) || !ignoredUpdatesEqual(updated.IgnoredUpdates, app.IgnoredUpdates)
	digestRequested := floatingDigestUpdateRequested(updated, serviceTags)
	if digestRequested {
		unlock := controller.lockImageUpdate(app.ID)
		defer unlock()
		if isBackgroundImageUpdate(ctx) {
			if err := controller.reconcileAppUpdate(ctx, app.ID); err != nil {
				writeAppJSON(writer, appStatus(err), appAPIResponse{Error: publicAppActionError(err, "update")})
				return err
			}
		}
		// Keep the selected digest cached while invalidating observations that
		// started before this update. They must not overwrite the confirmation.
		controller.mu.Lock()
		controller.imageObserveToken[app.ID]++
		controller.imageRefresh[app.ID] = true
		cached := controller.imageCache[app.ID]
		cached.Image = app.Image
		controller.imageCache[app.ID] = cached
		controller.mu.Unlock()
		defer controller.allowImageObservation(app.ID)
		app, err = controller.rememberFloatingDigest(ctx, app, serviceTags)
		if err != nil {
			writeAppJSON(writer, appStatus(err), appAPIResponse{Error: publicAppActionError(err, "update")})
			return err
		}
		current, latest, known := controller.cachedServiceDigest(app.ID, observedAppImage(app))
		if known && current == latest {
			digestRequested = false
		}
	}
	if !composeChanged && !policyChanged && !digestRequested {
		controller.writeImageUpdateSuccess(ctx, writer, app.AgentID)
		return nil
	}
	if composeChanged {
		preview, previewErr := PreviewComposeDocument(app.ID, app.Generation, nextCompose, app.RuleRef)
		if previewErr != nil {
			writeAppJSON(writer, appStatus(previewErr), appAPIResponse{Error: publicAppActionError(previewErr, "update")})
			return previewErr
		}
		if RequiresRiskConfirmation(preview) && body.Confirm != preview.Digest {
			writeRiskDenied(writer, preview, ErrInvalidPreview, "update")
			return ErrInvalidPreview
		}
		if err := controller.reconcileAppUpdate(ctx, app.ID); err != nil {
			writeAppJSON(writer, appStatus(err), appAPIResponse{Error: publicAppActionError(err, "update")})
			return err
		}
		report, err := controller.observeAgent(ctx, app.AgentID)
		if err != nil {
			writeAppJSON(writer, appStatus(err), appAPIResponse{Error: publicAppActionError(err, "update")})
			return err
		}
		controller.pinComposeSaveObservation(app.ID)
		executor := controller.uiApply
		if isBackgroundImageUpdate(ctx) && controller.uiDeploy != nil {
			executor = AppApplyExecutorFunc(controller.applyImageUpdateCompose)
		}
		next, err := DeployComposeAppForAgent(ctx, controller.Apps(), ComposeDeploySpec{
			AppID: app.ID, AgentID: app.AgentID, Generation: app.Generation, Compose: nextCompose,
			WorkDirRoot: controller.uiWorkDirRoot, Env: app.Env, Confirm: body.Confirm,
		}, report, executor, controller.uiAuditor)
		if err != nil {
			controller.allowImageObservation(app.ID)
			writeAppJSON(writer, appStatus(err), appAPIResponse{Error: publicAppActionError(err, "update")})
			return err
		}
		deployed, ok := findAppByID(next, app.ID)
		if !ok {
			controller.allowImageObservation(app.ID)
			writeAppJSON(writer, appStatus(ErrOperationFailed), appAPIResponse{Error: publicAppActionError(ErrOperationFailed, "persist")})
			return ErrOperationFailed
		}
		deployed.ImageLocks = cloneStringMap(updated.ImageLocks)
		deployed.IgnoredUpdates = cloneStringSlicesMap(updated.IgnoredUpdates)
		deployed.AutoUpdate = cloneBool(app.AutoUpdate)
		if err := deployed.normalizeServicePolicies(); err != nil {
			controller.allowImageObservation(app.ID)
			writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: err.Error()})
			return err
		}
		if err := controller.upsertApp(ctx, deployed); err != nil {
			controller.allowImageObservation(app.ID)
			writeAppJSON(writer, appStatus(err), appAPIResponse{Error: publicAppActionError(err, "persist")})
			return err
		}
		controller.allowImageObservation(app.ID)
		if err := controller.setAppRunning(ctx, app.ID, true); err != nil {
			writeAppJSON(writer, appStatus(err), appAPIResponse{Error: publicAppActionError(err, "persist")})
			return err
		}
		if err := controller.clearAppDeployment(ctx, app.ID); err != nil {
			writeAppJSON(writer, appStatus(err), appAPIResponse{Error: publicAppActionError(err, "persist")})
			return err
		}
		controller.recordAppRevisionBestEffort(ctx, deployed, "", RevisionSourceUpdate, "更新服务镜像标签")
		controller.publishHTTPBackendOffers(ctx)
		controller.writeImageUpdateSuccess(ctx, writer, app.AgentID)
		return nil
	}
	if policyChanged {
		current, found, err := controller.updateAppInState(ctx, app.ID, func(target *App) error {
			target.ImageLocks = cloneStringMap(updated.ImageLocks)
			target.IgnoredUpdates = cloneStringSlicesMap(updated.IgnoredUpdates)
			if err := target.normalizeServicePolicies(); err != nil {
				return deployPolicyError{err}
			}
			return nil
		})
		if err != nil {
			var policy deployPolicyError
			if errors.As(err, &policy) {
				writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: policy.Error()})
				return policy.error
			}
			writeAppJSON(writer, appStatus(err), appAPIResponse{Error: publicAppActionError(err, "persist")})
			return err
		}
		if found {
			app = current
		}
		if !digestRequested {
			controller.writeImageUpdateSuccess(ctx, writer, app.AgentID)
			return nil
		}
	}
	rollout := controller.uiRollout
	if isBackgroundImageUpdate(ctx) {
		rollout.LeaseDuration = max(rollout.leaseDuration(), imageUpdateTimeout+time.Minute)
	}
	if err := rollout.ConfirmUpdate(ctx, app); err != nil {
		writeAppJSON(writer, appStatus(err), appAPIResponse{Error: publicAppActionError(err, "update")})
		return err
	}
	if digestRequested {
		controller.markFloatingDigestPublished(app, serviceTags)
	}
	if err := controller.setAppRunning(ctx, app.ID, true); err != nil {
		writeAppJSON(writer, appStatus(err), appAPIResponse{Error: publicAppActionError(err, "persist")})
		return err
	}
	controller.publishHTTPBackendOffers(ctx)
	controller.writeImageUpdateSuccess(ctx, writer, app.AgentID)
	return nil
}

func (controller *Controller) applyAppRollback(ctx context.Context, writer http.ResponseWriter, app App) error {
	rollout := controller.uiRollout
	if isBackgroundImageUpdate(ctx) {
		unlock := controller.lockImageUpdate(app.ID)
		defer unlock()
		controller.pinComposeSaveObservation(app.ID)
		defer controller.allowImageObservation(app.ID)
		rollout.LeaseDuration = max(rollout.leaseDuration(), imageUpdateTimeout+time.Minute)
	}
	if err := rollout.Rollback(ctx, app); err != nil {
		writeAppJSON(writer, appStatus(err), appAPIResponse{Error: publicAppActionError(err, "rollback")})
		return err
	}
	if err := controller.setAppRunning(ctx, app.ID, true); err != nil {
		writeAppJSON(writer, appStatus(err), appAPIResponse{Error: publicAppActionError(err, "persist")})
		return err
	}
	controller.publishHTTPBackendOffers(ctx)
	controller.writeImageUpdateSuccess(ctx, writer, app.AgentID)
	return nil
}

func (controller *Controller) writeImageUpdateSuccess(ctx context.Context, writer http.ResponseWriter, agentID string) {
	if isBackgroundImageUpdate(ctx) {
		writeAppJSON(writer, http.StatusOK, appAPIResponse{Accepted: true})
		return
	}
	writeAppJSON(writer, http.StatusOK, controller.appCollectionResponse(ctx, agentID))
}

func mapsEqualString(left, right map[string]string) bool {
	if len(left) != len(right) {
		return false
	}
	for key, value := range left {
		if right[key] != value {
			return false
		}
	}
	return true
}

func ignoredUpdatesEqual(left, right map[string][]string) bool {
	if len(left) != len(right) {
		return false
	}
	for key, values := range left {
		other := right[key]
		if len(values) != len(other) {
			return false
		}
		for index, value := range values {
			if other[index] != value {
				return false
			}
		}
	}
	return true
}

func (controller *Controller) reconcileAppUpdate(ctx context.Context, appID string) error {
	if controller.uiRollout.Store == nil {
		return nil
	}
	record, found, err := controller.uiRollout.Store.Load(ctx, appID)
	if err != nil || !found || record.Value.Phase == "" || record.Value.Phase == PhaseActive {
		return err
	}
	if record.Value.Lease != "" && record.Value.LeaseUntil.After(controller.uiRollout.now()) {
		return ErrReconcilePending
	}
	if app, ok := controller.appByID(appID); ok {
		if service := controller.uiRollout.composeRecoveryService(app, record.Value); service != "" {
			return controller.uiRollout.recoverComposeDeployment(ctx, app, record, service)
		}
	}
	return controller.uiRollout.Reconcile(ctx, appID)
}

func (controller *Controller) serveAppFiles(writer http.ResponseWriter, request *http.Request, app App) {
	body, err := decodeAppFiles(request)
	if err != nil {
		var maxBytes *http.MaxBytesError
		if errors.As(err, &maxBytes) {
			writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: "文件超过 1MiB 上限"})
			return
		}
		writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: "files payload is invalid"})
		return
	}
	action := strings.TrimSpace(body.Action)
	switch action {
	case "list", "mkdir", "read", "write", "delete", "rename", "upload-init", "upload-chunk", "upload-commit", "upload-abort":
	default:
		writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: "未知的文件操作"})
		return
	}
	filePath := strings.TrimSpace(body.Path)
	if filePath == "" && (action == "list" || action == "mkdir") {
		filePath = "."
	}
	switch action {
	case "rename", "upload-init", "upload-chunk", "upload-commit", "upload-abort":
		if rejectedWorkspaceTargetPath(filePath) {
			writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: errWorkspaceFilePath.Error()})
			return
		}
	default:
		if rejectedWorkspaceAPIPath(filePath) {
			writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: errWorkspaceFilePath.Error()})
			return
		}
	}
	if controller.uiFiles == nil {
		writeAppJSON(writer, appStatus(ErrTypedHandlesUnavailable), appAPIResponse{Error: publicAppActionError(ErrTypedHandlesUnavailable, "files")})
		return
	}
	payload := map[string]any{"action": action, "path": filePath}
	switch action {
	case "write":
		if len(body.Content) > MaxWorkspaceTextBytes {
			writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: "文件超过 1MiB 上限"})
			return
		}
		if len(body.Content) > WorkspaceTransferChunkBytes {
			result, err := controller.writeAppFileTextChunked(request.Context(), app, filePath, []byte(body.Content))
			if err != nil {
				writeAppJSON(writer, filesStatus(err), appAPIResponse{Error: publicAppActionError(filesCallError(err), "files")})
				return
			}
			writeAppJSON(writer, http.StatusOK, projectAppFilesResponse(result))
			return
		}
		payload["content"] = body.Content
	case "rename":
		targetPath := strings.TrimSpace(body.Target)
		if rejectedWorkspaceTargetPath(targetPath) {
			writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: errWorkspaceFilePath.Error()})
			return
		}
		payload["target"] = targetPath
	case "upload-init":
		if body.Size < 0 {
			writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: "上传文件大小无效"})
			return
		}
		if body.Size > MaxWorkspaceBinaryBytes {
			writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: "文件超过 32MiB 上限"})
			return
		}
		payload["size"] = body.Size
	case "upload-chunk":
		uploadID := strings.TrimSpace(body.UploadID)
		if !validWorkspaceUploadID(uploadID) {
			writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: "上传会话标识无效"})
			return
		}
		if body.Offset < 0 || body.Offset > MaxWorkspaceBinaryBytes {
			writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: "上传分片偏移量不匹配"})
			return
		}
		decoded, decodeErr := base64.StdEncoding.DecodeString(body.Data)
		if decodeErr != nil {
			writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: "文件内容无效"})
			return
		}
		if len(decoded) > WorkspaceTransferChunkBytes {
			writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: "上传分片超过 512KiB 上限"})
			return
		}
		if int64(len(decoded)) > MaxWorkspaceBinaryBytes-body.Offset {
			writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: "文件超过 32MiB 上限"})
			return
		}
		payload["upload_id"] = uploadID
		payload["offset"] = body.Offset
		payload["data"] = base64.StdEncoding.EncodeToString(decoded)
	case "upload-commit":
		uploadID := strings.TrimSpace(body.UploadID)
		if !validWorkspaceUploadID(uploadID) {
			writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: "上传会话标识无效"})
			return
		}
		if body.Size < 0 {
			writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: "上传文件大小无效"})
			return
		}
		if body.Size > MaxWorkspaceBinaryBytes {
			writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: "文件超过 32MiB 上限"})
			return
		}
		checksum := strings.ToLower(strings.TrimSpace(body.SHA256))
		if checksum != "" && !validWorkspaceSHA256(checksum) {
			writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: "上传文件校验和不匹配"})
			return
		}
		payload["upload_id"] = uploadID
		payload["size"] = body.Size
		if checksum != "" {
			payload["sha256"] = checksum
		}
	case "upload-abort":
		uploadID := strings.TrimSpace(body.UploadID)
		if !validWorkspaceUploadID(uploadID) {
			writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: "上传会话标识无效"})
			return
		}
		payload["upload_id"] = uploadID
	}
	var result map[string]any
	if err := controller.uiFiles.Files(request.Context(), app, payload, &result); err != nil {
		writeAppJSON(writer, filesStatus(err), appAPIResponse{Error: publicAppActionError(filesCallError(err), "files")})
		return
	}
	if action == "read" {
		if err := controller.reassembleAppFileTextChunked(request.Context(), app, filePath, result); err != nil {
			writeAppJSON(writer, filesStatus(err), appAPIResponse{Error: publicAppActionError(filesCallError(err), "files")})
			return
		}
	}
	writeAppJSON(writer, http.StatusOK, projectAppFilesResponse(result))
}

func (controller *Controller) writeAppFileTextChunked(ctx context.Context, app App, filePath string, content []byte) (map[string]any, error) {
	var initResp struct {
		Accepted  bool   `json:"accepted"`
		UploadID  string `json:"upload_id"`
		ChunkSize int    `json:"chunk_size"`
	}
	if err := controller.uiFiles.Files(ctx, app, map[string]any{
		"action": "upload-init",
		"path":   filePath,
		"size":   int64(len(content)),
	}, &initResp); err != nil {
		return nil, err
	}
	uploadID := strings.TrimSpace(initResp.UploadID)
	if !initResp.Accepted || !validWorkspaceUploadID(uploadID) {
		return nil, ErrTypedHandlesUnavailable
	}
	chunkSize := initResp.ChunkSize
	if chunkSize <= 0 || chunkSize > WorkspaceTransferChunkBytes {
		chunkSize = WorkspaceTransferChunkBytes
	}
	committed := false
	defer func() {
		if committed {
			return
		}
		abortCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()
		_ = controller.uiFiles.Files(abortCtx, app, map[string]any{
			"action":    "upload-abort",
			"path":      filePath,
			"upload_id": uploadID,
		}, nil)
	}()
	for offset := 0; offset < len(content); offset += chunkSize {
		end := min(offset+chunkSize, len(content))
		if err := controller.uiFiles.Files(ctx, app, map[string]any{
			"action":    "upload-chunk",
			"path":      filePath,
			"upload_id": uploadID,
			"offset":    int64(offset),
			"data":      base64.StdEncoding.EncodeToString(content[offset:end]),
		}, nil); err != nil {
			return nil, err
		}
	}
	sum := sha256.Sum256(content)
	var commitResult map[string]any
	if err := controller.uiFiles.Files(ctx, app, map[string]any{
		"action":    "upload-commit",
		"path":      filePath,
		"upload_id": uploadID,
		"size":      int64(len(content)),
		"sha256":    hex.EncodeToString(sum[:]),
	}, &commitResult); err != nil {
		return nil, err
	}
	committed = true
	return commitResult, nil
}

func (controller *Controller) reassembleAppFileTextChunked(ctx context.Context, app App, filePath string, result map[string]any) error {
	if result == nil {
		return nil
	}
	chunked, _ := result["chunked"].(bool)
	if !chunked {
		return nil
	}
	delete(result, "chunked")
	if binary, _ := result["binary"].(bool); binary {
		return nil
	}
	if tooLarge, _ := result["too_large"].(bool); tooLarge {
		return nil
	}
	data, totalSize, modTime, tooLarge, err := readWorkspaceTextViaChunks(func(offset int64, limit int) (workspaceReadChunkResult, error) {
		var chunk workspaceReadChunkResult
		callErr := controller.uiFiles.Files(ctx, app, map[string]any{
			"action": "read-chunk",
			"path":   filePath,
			"offset": offset,
			"limit":  limit,
		}, &chunk)
		return chunk, callErr
	})
	if err != nil {
		return err
	}
	result["size"] = totalSize
	if modTime != "" {
		result["mod_time"] = modTime
	}
	if tooLarge {
		result["too_large"] = true
		delete(result, "content")
		return nil
	}
	if isBinaryWorkspaceContent(data) {
		result["binary"] = true
		delete(result, "content")
		return nil
	}
	result["content"] = string(data)
	return nil
}

func (controller *Controller) serveAppFilesDownload(writer http.ResponseWriter, request *http.Request, app App) {
	body, err := decodeStrictJSON[appFilesDownloadRequest](request)
	if err != nil {
		writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: "files payload is invalid"})
		return
	}
	filePath := strings.TrimSpace(body.Path)
	if rejectedWorkspaceTargetPath(filePath) {
		writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: errWorkspaceFilePath.Error()})
		return
	}
	if controller.uiFiles == nil {
		writeAppJSON(writer, appStatus(ErrTypedHandlesUnavailable), appAPIResponse{Error: publicAppActionError(ErrTypedHandlesUnavailable, "files")})
		return
	}
	var first workspaceReadChunkResult
	if err := controller.uiFiles.Files(request.Context(), app, map[string]any{
		"action": "read-chunk",
		"path":   filePath,
		"offset": int64(0),
		"limit":  WorkspaceTransferChunkBytes,
	}, &first); err != nil {
		writeAppJSON(writer, filesStatus(err), appAPIResponse{Error: publicAppActionError(filesCallError(err), "files")})
		return
	}
	if first.Size < 0 || first.Size > MaxWorkspaceBinaryBytes {
		writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: "文件超过 32MiB 上限"})
		return
	}
	if first.Offset != 0 || int64(len(first.Data)) > first.Size {
		writeAppJSON(writer, http.StatusBadGateway, appAPIResponse{Error: publicAppActionError(ErrOperationFailed, "files")})
		return
	}
	totalSize := first.Size
	filename := workspaceDownloadFilename(filePath)
	writer.Header().Set("Content-Type", "application/octet-stream")
	writer.Header().Set("Content-Length", strconv.FormatInt(totalSize, 10))
	writer.Header().Set("Content-Disposition", workspaceContentDisposition(filename))
	writer.Header().Set("X-Content-Type-Options", "nosniff")
	writer.WriteHeader(http.StatusOK)

	flusher, _ := writer.(http.Flusher)
	if len(first.Data) > 0 {
		if _, err := writer.Write(first.Data); err != nil {
			return
		}
		if flusher != nil {
			flusher.Flush()
		}
	}
	offset := int64(len(first.Data))
	eof := first.EOF
	for offset < totalSize && !eof {
		limit := min(int64(WorkspaceTransferChunkBytes), totalSize-offset)
		var next workspaceReadChunkResult
		if err := controller.uiFiles.Files(request.Context(), app, map[string]any{
			"action": "read-chunk",
			"path":   filePath,
			"offset": offset,
			"limit":  int(limit),
		}, &next); err != nil {
			return
		}
		if next.Size != totalSize || next.Offset != offset || len(next.Data) == 0 || offset+int64(len(next.Data)) > totalSize {
			return
		}
		if _, err := writer.Write(next.Data); err != nil {
			return
		}
		if flusher != nil {
			flusher.Flush()
		}
		offset += int64(len(next.Data))
		eof = next.EOF
	}
}

func workspaceDownloadFilename(filePath string) string {
	normalized := strings.ReplaceAll(strings.TrimSpace(filePath), "\\", "/")
	base := path.Base(normalized)
	base = strings.Map(func(r rune) rune {
		if r < 0x20 || r == 0x7f || r == '"' || r == '/' || r == '\\' {
			return -1
		}
		return r
	}, base)
	base = strings.TrimSpace(base)
	if base == "" || base == "." || base == ".." {
		return "download"
	}
	return base
}

func workspaceContentDisposition(filename string) string {
	formatted := mime.FormatMediaType("attachment", map[string]string{"filename": filename})
	if formatted != "" {
		return formatted
	}
	return `attachment; filename="download"`
}

func rejectedWorkspaceAPIPath(filePath string) bool {
	trimmed := strings.TrimSpace(filePath)
	if trimmed == "" {
		return true
	}
	_, err := normalizeWorkspaceRelativePath(trimmed)
	return err != nil
}

func rejectedWorkspaceTargetPath(filePath string) bool {
	if rejectedWorkspaceAPIPath(filePath) {
		return true
	}
	cleaned := path.Clean(strings.ReplaceAll(strings.TrimSpace(filePath), "\\", "/"))
	return cleaned == "" || cleaned == "." || cleaned == "/" || cleaned == ".." || strings.HasPrefix(cleaned, "../")
}

func projectAppFilesResponse(result map[string]any) appAPIResponse {
	if len(result) == 0 {
		return appAPIResponse{}
	}
	raw, err := json.Marshal(result)
	if err != nil {
		return appAPIResponse{}
	}
	var decoded struct {
		Path      string               `json:"path"`
		Content   string               `json:"content"`
		Size      *int64               `json:"size"`
		ModTime   string               `json:"mod_time"`
		Binary    bool                 `json:"binary"`
		TooLarge  bool                 `json:"too_large"`
		Entries   []workspaceFileEntry `json:"entries"`
		UploadID  string               `json:"upload_id"`
		ChunkSize int                  `json:"chunk_size"`
		Offset    *int64               `json:"offset"`
		Accepted  bool                 `json:"accepted"`
	}
	if err := json.Unmarshal(raw, &decoded); err != nil {
		return appAPIResponse{}
	}
	filePath := strings.TrimSpace(decoded.Path)
	if filePath != "" && rejectedWorkspaceAPIPath(filePath) {
		filePath = ""
	}
	entries := make([]workspaceFileEntry, 0, len(decoded.Entries))
	for _, entry := range decoded.Entries {
		entryPath := strings.TrimSpace(entry.Path)
		if entryPath == "" {
			entryPath = strings.TrimSpace(entry.Name)
		}
		if rejectedWorkspaceAPIPath(entryPath) || rejectedWorkspaceAPIPath(entry.Name) {
			continue
		}
		entry.Path = entryPath
		entries = append(entries, entry)
	}
	if len(entries) == 0 {
		entries = nil
	}
	content := decoded.Content
	if decoded.Binary || decoded.TooLarge {
		content = ""
	}
	return appAPIResponse{
		Path:      filePath,
		Content:   content,
		Size:      decoded.Size,
		ModTime:   strings.TrimSpace(decoded.ModTime),
		Binary:    decoded.Binary,
		TooLarge:  decoded.TooLarge,
		Entries:   entries,
		UploadID:  strings.TrimSpace(decoded.UploadID),
		ChunkSize: decoded.ChunkSize,
		Offset:    decoded.Offset,
		Accepted:  decoded.Accepted,
	}
}

func filesStatus(err error) int {
	if err != nil {
		text := err.Error()
		if strings.Contains(text, "target path already exists") {
			return http.StatusConflict
		}
		if strings.Contains(text, "file does not exist") ||
			strings.Contains(text, "source path does not exist") ||
			strings.Contains(text, "upload session not found") {
			return http.StatusNotFound
		}
	}
	if filesPublicMessage(err) != "" {
		return http.StatusBadRequest
	}
	return appStatus(err)
}

func (controller *Controller) requireMutableAgent(ctx context.Context, app App) error {
	if !validAgentID(app.AgentID) {
		return ErrAgentOffline
	}
	report, err := controller.observeAgent(ctx, app.AgentID)
	if err != nil {
		return err
	}
	if !report.Online {
		return ErrAgentOffline
	}
	if !ProjectEngine(ObservationFromReport(report)).Ready {
		return ErrEngineNotReady
	}
	return nil
}

func (controller *Controller) uiIdentity(request *http.Request) (string, error) {
	actor, ok := pluginsdk.PluginUIActor(request)
	if !ok {
		return "", ErrUnauthorized
	}
	return actor, nil
}

func (controller *Controller) lifecycleGeneration() string {
	controller.mu.Lock()
	defer controller.mu.Unlock()
	if controller.epoch == nil {
		return ""
	}
	return controller.epoch.generation
}

func (controller *Controller) replaceApps(ctx context.Context, apps []App) error {
	controller.appStateMu.Lock()
	defer controller.appStateMu.Unlock()
	next := cloneApps(apps)
	if controller.uiAppState != nil {
		if err := controller.uiAppState.StoreApps(ctx, next); err != nil {
			return err
		}
	}
	controller.mu.Lock()
	controller.apps = next
	controller.mu.Unlock()
	return nil
}

func (controller *Controller) upsertApp(ctx context.Context, updated App) error {
	controller.appStateMu.Lock()
	defer controller.appStateMu.Unlock()
	next, err := UpsertManaged(controller.Apps(), updated)
	if err != nil {
		return err
	}
	if controller.uiAppState != nil {
		if err := controller.uiAppState.StoreApps(ctx, next); err != nil {
			return err
		}
	}
	controller.mu.Lock()
	controller.apps = next
	controller.mu.Unlock()
	return nil
}

func (controller *Controller) updateAppInState(ctx context.Context, appID string, mutate func(*App) error) (App, bool, error) {
	controller.appStateMu.Lock()
	defer controller.appStateMu.Unlock()
	next := controller.Apps()
	foundIdx := -1
	for index := range next {
		if next[index].ID == appID {
			foundIdx = index
			break
		}
	}
	if foundIdx < 0 {
		return App{}, false, nil
	}
	if mutate != nil {
		if err := mutate(&next[foundIdx]); err != nil {
			return App{}, true, err
		}
	}
	if controller.uiAppState != nil {
		if err := controller.uiAppState.StoreApps(ctx, next); err != nil {
			return App{}, true, err
		}
	}
	updated := cloneApp(next[foundIdx])
	controller.mu.Lock()
	controller.apps = next
	controller.mu.Unlock()
	return updated, true, nil
}

func (controller *Controller) deleteAppFromState(ctx context.Context, appID string) error {
	controller.appStateMu.Lock()
	defer controller.appStateMu.Unlock()
	next := RemoveManaged(controller.Apps(), appID)
	if controller.uiAppState != nil {
		if err := controller.uiAppState.StoreApps(ctx, next); err != nil {
			return err
		}
	}
	controller.mu.Lock()
	controller.apps = next
	controller.mu.Unlock()
	return nil
}

func (controller *Controller) invalidateObservation(appID string) {
	controller.mu.Lock()
	defer controller.mu.Unlock()
	delete(controller.imageCache, appID)
	delete(controller.imagePending, appID)
	controller.imageRefresh[appID] = true
	controller.imageObserveToken[appID]++
	controller.imageDeleteEpoch[appID]++
}

func (controller *Controller) allowImageObservation(appID string) {
	controller.mu.Lock()
	defer controller.mu.Unlock()
	controller.imageRefresh[appID] = false
}

func (controller *Controller) pinComposeSaveObservation(appID string) {
	controller.mu.Lock()
	defer controller.mu.Unlock()
	delete(controller.imageCache, appID)
	delete(controller.imagePending, appID)
	controller.imageDeleteEpoch[appID]++
	controller.imageRefresh[appID] = true
}

func (controller *Controller) setAppRunning(ctx context.Context, appID string, running bool) error {
	controller.appStateMu.Lock()
	defer controller.appStateMu.Unlock()
	controller.mu.Lock()
	if controller.appRuntime == nil {
		controller.appRuntime = map[string]bool{}
	}
	next := cloneAppRuntime(controller.appRuntime)
	next[appID] = running
	controller.mu.Unlock()
	if controller.uiAppState != nil {
		if err := controller.uiAppState.StoreRuntime(ctx, next); err != nil {
			return err
		}
	}
	controller.mu.Lock()
	controller.appRuntime = next
	controller.invalidateRuntimeLocked(appID)
	controller.mu.Unlock()
	return nil
}

func (controller *Controller) clearAppRuntime(ctx context.Context, appID string) error {
	controller.appStateMu.Lock()
	defer controller.appStateMu.Unlock()
	controller.mu.Lock()
	next := cloneAppRuntime(controller.appRuntime)
	delete(next, appID)
	controller.mu.Unlock()
	if controller.uiAppState != nil {
		if err := controller.uiAppState.StoreRuntime(ctx, next); err != nil {
			return err
		}
	}
	controller.mu.Lock()
	controller.appRuntime = next
	controller.invalidateRuntimeLocked(appID)
	delete(controller.imageCache, appID)
	delete(controller.imageRefresh, appID)
	delete(controller.imagePending, appID)
	delete(controller.imageUpdateJobs, appID)
	controller.imageObserveToken[appID]++
	controller.mu.Unlock()
	return nil
}

func (controller *Controller) clearAppDeployment(ctx context.Context, appID string) error {
	if controller.uiRollout.Store == nil {
		return nil
	}
	record, ok, err := controller.uiRollout.Store.Load(ctx, appID)
	if err != nil {
		return err
	}
	if !ok {
		return nil
	}
	return controller.uiRollout.Store.DeleteCAS(ctx, appID, record.Version, record.Value.FencingToken)
}

func (controller *Controller) appIsRunning(appID string) bool {
	controller.mu.Lock()
	defer controller.mu.Unlock()
	running, ok := controller.appRuntime[appID]
	if !ok {
		return true
	}
	return running
}

func (controller *Controller) appByID(appID string) (App, bool) {
	for _, app := range controller.Apps() {
		if app.ID == appID {
			return app, true
		}
	}
	return App{}, false
}

func (controller *Controller) appCollectionResponse(ctx context.Context, agentID string) appAPIResponse {
	views, listErr := controller.projectAppViews(ctx, agentID, true, false)
	response := appAPIResponse{Apps: views}
	if listErr != nil {
		response.Error = publicAppActionError(listErr, "http-rule-list")
	}
	return response
}

func (controller *Controller) serveAppRuntimeStatus(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodGet && request.Method != http.MethodHead {
		writer.Header().Set("Allow", "GET, HEAD")
		writeAppJSON(writer, http.StatusMethodNotAllowed, appAPIResponse{Error: "method not allowed"})
		return
	}
	if _, err := controller.uiIdentity(request); err != nil {
		writeAppJSON(writer, http.StatusForbidden, appAPIResponse{Error: ErrUnauthorized.Error()})
		return
	}
	agentID := strings.TrimSpace(request.URL.Query().Get("agent_id"))
	forceRefresh := strings.TrimSpace(request.URL.Query().Get("refresh")) == "1"
	filtered := controller.filteredApps(agentID)
	runtimeProbes := controller.observeAppsRuntime(request.Context(), filtered, forceRefresh)
	items := make([]appRuntimeStatusView, 0, len(filtered))
	for _, app := range filtered {
		controller.emitRuntimeAnomalies(request.Context(), app, runtimeProbes[app.ID])
		running := controller.appIsRunning(app.ID)
		var deployment Deployment
		if controller.uiRollout.Store != nil {
			if record, ok, err := controller.uiRollout.Store.Load(request.Context(), app.ID); err == nil && ok {
				deployment = record.Value
			}
		}
		latest := controller.cachedLatestDigest(app)
		view := projectAppView(app, running, deployment, latest, nil, nil)
		applyRuntimeObservation(&view, running, deployment, runtimeProbes[app.ID])
		services := make([]appRuntimeServiceView, 0, len(view.ServiceImages))
		for _, svc := range view.ServiceImages {
			services = append(services, appRuntimeServiceView{
				Name:         svc.Name,
				RuntimeState: svc.RuntimeState,
				Health:       svc.Health,
				RuntimeText:  svc.RuntimeText,
				ExitCode:     svc.ExitCode,
			})
		}
		items = append(items, appRuntimeStatusView{
			ID:              view.ID,
			AgentID:         view.AgentID,
			Status:          view.Status,
			RuntimeProbe:    view.RuntimeProbe,
			RuntimeSummary:  view.RuntimeSummary,
			RuntimeError:    view.RuntimeError,
			RuntimeChecking: view.RuntimeChecking,
			AnomalyBadges:   view.AnomalyBadges,
			Actions:         view.Actions,
			ServiceImages:   services,
		})
	}
	writeAppJSONConditional(writer, request, http.StatusOK, appAPIResponse{Runtime: items})
}

func (controller *Controller) filteredApps(agentID string) []App {
	apps := controller.Apps()
	filtered := make([]App, 0, len(apps))
	for _, app := range apps {
		if agentID != "" && app.AgentID != agentID {
			continue
		}
		filtered = append(filtered, app)
	}
	return filtered
}

func (controller *Controller) projectAppViews(ctx context.Context, agentID string, refreshTags, refreshDigests bool) ([]appView, error) {
	return controller.projectAppViewsWithRefresh(ctx, agentID, refreshTags, refreshDigests, false)
}

func (controller *Controller) projectAppViewsCached(ctx context.Context, agentID string) ([]appView, error) {
	filtered := controller.filteredApps(agentID)
	runtimeProbes := controller.observeAppsRuntimeCachedOrSchedule(filtered)
	return controller.buildAppViews(ctx, filtered, false, false, runtimeProbes)
}

func (controller *Controller) projectAppViewsWithRefresh(ctx context.Context, agentID string, refreshTags, refreshDigests, forceRuntimeRefresh bool) ([]appView, error) {
	filtered := controller.filteredApps(agentID)
	runtimeProbes := controller.observeAppsRuntime(ctx, filtered, forceRuntimeRefresh)
	return controller.buildAppViews(ctx, filtered, refreshTags, refreshDigests, runtimeProbes)
}

func (controller *Controller) buildAppViews(ctx context.Context, filtered []App, refreshTags, refreshDigests bool, runtimeProbes map[string]appRuntimeProbeResult) ([]appView, error) {
	views := make([]appView, 0, len(filtered))
	rulesByAgent := map[string][]HostHTTPRule{}
	ruleErrorsByAgent := map[string]error{}
	var listErr error
	var metaByApp map[string]AppMeta
	if controller.appMetaStore != nil {
		if loaded, err := controller.appMetaStore.List(ctx); err == nil {
			metaByApp = loaded
		}
	}
	uniqueAgents := make([]string, 0, 4)
	seenAgents := make(map[string]struct{}, 4)
	for _, app := range filtered {
		if app.AgentID == "" {
			continue
		}
		if _, exists := seenAgents[app.AgentID]; exists {
			continue
		}
		seenAgents[app.AgentID] = struct{}{}
		uniqueAgents = append(uniqueAgents, app.AgentID)
	}
	if len(uniqueAgents) == 1 {
		agentID := uniqueAgents[0]
		listed, err := controller.listHostHTTPRules(ctx, agentID)
		rulesByAgent[agentID] = listed
		ruleErrorsByAgent[agentID] = err
		if err != nil {
			listErr = err
		}
	} else if len(uniqueAgents) > 1 {
		fanned := fanOutByAgent(ctx, uniqueAgents, defaultFleetMaxConcurrency, defaultFleetPerNodeTimeout, func(nodeCtx context.Context, agentID string) ([]HostHTTPRule, error) {
			return controller.listHostHTTPRules(nodeCtx, agentID)
		})
		for _, agentID := range uniqueAgents {
			res := fanned[agentID]
			rulesByAgent[agentID] = res.Value
			ruleErrorsByAgent[agentID] = res.Err
			if res.Err != nil && listErr == nil {
				listErr = res.Err
			}
		}
	}
	for _, app := range filtered {
		controller.emitRuntimeAnomalies(ctx, app, runtimeProbes[app.ID])
		listed := rulesByAgent[app.AgentID]
		view := controller.appViewForWithRuntime(ctx, app, listed, refreshTags, refreshDigests, runtimeProbes[app.ID])
		if err := ruleErrorsByAgent[app.AgentID]; err != nil {
			view.RulesError = publicAppActionError(err, "http-rule-list")
		}
		view.Rules = projectOpenHTTPRuleViews(view.Rules)
		if meta, ok := metaByApp[app.ID]; ok {
			copied := cloneAppMeta(meta)
			view.Meta = &copied
		}
		views = append(views, view)
	}
	return views, listErr
}

func (controller *Controller) listHostHTTPRules(ctx context.Context, agentID string) ([]HostHTTPRule, error) {
	if controller.uiHTTPRuleList == nil || !validAgentID(agentID) {
		return nil, nil
	}
	listed, err := controller.uiHTTPRuleList.List(ctx, agentID)
	if err != nil {
		return nil, safeFailure(ErrHTTPRuleListFailed, err)
	}
	return listed, nil
}

func (controller *Controller) publishHTTPBackendOffers(ctx context.Context) {
	if controller.uiHTTPBackendOffer == nil {
		return
	}
	controller.mu.Lock()
	running := cloneAppRuntime(controller.appRuntime)
	controller.mu.Unlock()
	offers, err := ProjectHTTPBackendCatalog(controller.Apps(), nil, running, true)
	if err != nil {
		return
	}
	digest, ok := digestHTTPBackendOffers(offers)
	if ok {
		controller.mu.Lock()
		unchanged := controller.lastOffersPublished && controller.lastOffersDigest == digest
		controller.mu.Unlock()
		if unchanged {
			return
		}
	}
	if err := controller.uiHTTPBackendOffer.ReplaceHTTPBackendOffers(ctx, offers); err == nil && ok {
		controller.mu.Lock()
		controller.lastOffersPublished = true
		controller.lastOffersDigest = digest
		controller.mu.Unlock()
	}
}

func (controller *Controller) appViewFor(ctx context.Context, app App, listed []HostHTTPRule, refreshTags, refreshDigests bool) appView {
	return controller.appViewForWithRuntime(ctx, app, listed, refreshTags, refreshDigests, appRuntimeProbeResult{})
}

func (controller *Controller) appViewForWithRuntime(ctx context.Context, app App, listed []HostHTTPRule, refreshTags, refreshDigests bool, probe appRuntimeProbeResult) appView {
	running := controller.appIsRunning(app.ID)
	latest := controller.cachedLatestDigest(app)
	var deployment Deployment
	if controller.uiRollout.Store != nil {
		if record, ok, err := controller.uiRollout.Store.Load(ctx, app.ID); err == nil && ok {
			deployment = record.Value
		}
	}
	recovering := controller.scheduleComposeRecovery(app, deployment)
	if !recovering {
		controller.scheduleImageObservation(app)
	}
	observationCtx := ctx
	if refreshDigests {
		// Detail must remain usable when a registry is slow. Share one budget
		// across all service tag/digest checks; background observation continues.
		var cancel context.CancelFunc
		observationCtx, cancel = context.WithTimeout(ctx, appDetailImageRefreshTimeout)
		defer cancel()
	}
	view := projectAppView(app, running, deployment, latest, controller.tagsForApp(observationCtx, app, refreshTags), controller.serviceDigestAvailability(observationCtx, app, deployment, refreshDigests))
	applyRuntimeObservation(&view, running, deployment, probe)
	view.AnomalyBadges = ComputeAppAnomalyBadges(probe)
	controller.mu.Lock()
	view.ImageChecking = recovering || controller.imageRefresh[app.ID] || controller.imagePending[app.ID]
	controller.mu.Unlock()
	ports := view.Ports
	if len(ports) == 0 {
		ports, _ = ListPublishedPorts(app, nil)
	}
	view.Rules = projectAppHTTPRuleViews(FilterHTTPRulesForApp(listed, app, ports))
	return view
}

func projectAppHTTPRuleViews(rules []HostHTTPRule) []appHTTPRuleView {
	if len(rules) == 0 {
		return nil
	}
	views := make([]appHTTPRuleView, 0, len(rules))
	for _, rule := range rules {
		views = append(views, appHTTPRuleView{
			Ref:     rule.Ref,
			Domain:  rule.Domain,
			Backend: rule.Backend,
			Port:    rule.Port,
			Enabled: rule.Enabled,
		})
	}
	return views
}

func projectOpenHTTPRuleViews(rules []appHTTPRuleView) []appHTTPRuleView {
	if len(rules) == 0 {
		return nil
	}
	views := make([]appHTTPRuleView, 0, len(rules))
	for _, rule := range rules {
		views = append(views, appHTTPRuleView{
			Domain:  rule.Domain,
			Port:    rule.Port,
			Enabled: rule.Enabled,
		})
	}
	return views
}

func (controller *Controller) cachedLatestDigest(app App) string {
	controller.mu.Lock()
	defer controller.mu.Unlock()
	cached, ok := controller.imageCache[app.ID]
	if !ok || cached.Image != app.Image {
		return ""
	}
	return cached.LatestDigest
}

func (controller *Controller) tagsForApp(ctx context.Context, app App, refresh bool) map[string]serviceTagListing {
	images := appServiceImages(app)
	if len(images) == 0 {
		return nil
	}
	entryLister := asImageTagEntryLister(controller.uiImageObserver)
	lister := asImageTagLister(controller.uiImageObserver)
	result := make(map[string]serviceTagListing, len(images))
	for _, service := range images {
		if tags, entries, ok := controller.cachedImageTags(app.ID, service.Image); ok {
			result[service.Name] = serviceTagListing{Tags: tags, Entries: entries, Known: true}
			continue
		}
		failed := controller.cachedImageTagFailed(app.ID, service.Image)
		if !refresh || (lister == nil && entryLister == nil) {
			if failed {
				result[service.Name] = serviceTagListing{Failed: true}
			}
			continue
		}
		var (
			listed  []string
			entries []ImageTagEntry
			err     error
		)
		if entryLister != nil {
			entries, err = entryLister.ListImageTagEntries(ctx, App{ID: app.ID, AgentID: app.AgentID, Image: service.Image})
			listed = imageTagNames(entries)
		} else {
			listed, err = lister.ListImageTags(ctx, App{ID: app.ID, AgentID: app.AgentID, Image: service.Image})
			entries = imageTagEntriesFromNames(listed)
		}
		if err != nil {
			if ctx.Err() == nil {
				controller.storeImageTagFailure(app.ID, service.Image)
				failed = true
			}
			if failed {
				result[service.Name] = serviceTagListing{Failed: true}
			}
			continue
		}
		if listed == nil {
			listed = []string{}
		}
		controller.storeImageTags(app.ID, service.Image, listed, entries)
		result[service.Name] = serviceTagListing{Tags: listed, Entries: entries, Known: true}
	}
	return result
}

func (controller *Controller) serviceDigestAvailability(ctx context.Context, app App, deployment Deployment, refresh bool) map[string]serviceDigestState {
	images := appServiceImages(app)
	if len(images) == 0 {
		return nil
	}
	result := make(map[string]serviceDigestState, len(images))
	primary := observedAppImage(app)
	for _, service := range images {
		if _, _, ok := ParseSemverTag(service.Image); ok {
			continue
		}
		current, latest, ok := controller.cachedServiceDigest(app.ID, service)
		failed := false
		if !ok && refresh && controller.uiImageObserver != nil {
			observed, err := controller.uiImageObserver.ObserveImage(ctx, appForImageObservation(app, service))
			if err != nil {
				failed = ctx.Err() == nil
			} else {
				current, latest = observed.CurrentDigest, observed.LatestDigest
				controller.storeServiceDigest(app.ID, service, current, latest)
				ok = current != "" && latest != ""
			}
		}
		if service == primary && (deployment.Image == "" || deployment.Image == service.Image) &&
			(deployment.Service == "" || deployment.Service == service.Name) {
			// A fresh node observation takes precedence over deployment history,
			// which can describe a digest no longer used by this application.
			if ok {
				result[service.Name] = serviceDigestState{Available: current != latest, Current: current == latest, Latest: latest, Running: current}
				continue
			}
			appLatest := controller.cachedLatestDigest(app)
			if appLatest == "" {
				appLatest = latest
			}
			if deployment.Phase == PhaseActive && appImageUpdateAvailable(deployment, appLatest) {
				if deployment.AvailableDigest != "" {
					appLatest = deployment.AvailableDigest
				}
				result[service.Name] = serviceDigestState{Available: true, Latest: appLatest, Running: deployment.ImageDigest}
				continue
			}
			if appLatest != "" && deployment.ImageDigest == appLatest {
				result[service.Name] = serviceDigestState{Current: true, Latest: appLatest, Running: deployment.ImageDigest}
			} else if failed {
				result[service.Name] = serviceDigestState{Failed: true}
			}
			continue
		}
		if !ok {
			if failed {
				result[service.Name] = serviceDigestState{Failed: true}
			}
			continue
		}
		if current != "" && latest != "" && current != latest {
			result[service.Name] = serviceDigestState{Available: true, Latest: latest, Running: current}
			continue
		}
		if current != "" && latest != "" {
			result[service.Name] = serviceDigestState{Current: true, Latest: latest, Running: current}
		}
	}
	return result
}

func (controller *Controller) rememberFloatingDigest(ctx context.Context, app App, serviceTags map[string]string) (App, error) {
	if controller.uiRollout.Store == nil {
		return app, nil
	}
	for _, service := range appServiceImages(app) {
		want, ok := serviceTags[service.Name]
		if !ok || extractDockerTag(service.Image) != extractDockerTag(want) {
			continue
		}
		if _, _, semver := ParseSemverTag(service.Image); semver {
			continue
		}
		app.Image, app.observationService = service.Image, service.Name
		current, latest, cached := controller.cachedServiceDigest(app.ID, service)
		if !cached && controller.uiImageObserver != nil {
			if observed, err := controller.uiImageObserver.ObserveImage(ctx, appForImageObservation(app, service)); err == nil {
				current, latest = observed.CurrentDigest, observed.LatestDigest
				controller.storeServiceDigest(app.ID, service, current, latest)
			}
		}
		if current == latest && current != "" {
			return app, nil
		}
		if (current == "" || latest == "") && !isBackgroundImageUpdate(ctx) {
			return app, nil
		}
		// Manual confirmation must retain the observed candidate even when an
		// earlier deployment already recorded that digest as published.
		rollout := controller.uiRollout
		if err := rollout.readyStore(&app); err != nil {
			return app, err
		}
		record, existed, err := rollout.Store.Load(ctx, app.ID)
		if err != nil {
			return app, err
		}
		if rolloutBusy(record.Value, existed, rollout.now()) {
			return app, ErrReconcilePending
		}
		if current == "" || latest == "" {
			if !existed || record.Value.Image != service.Image || record.Value.ImageDigest == "" || record.Value.AvailableDigest == "" ||
				(record.Value.Service != service.Name && (record.Value.Service != "" || hasSharedImageReference(app, service))) {
				return app, errImageCandidateUnavailable
			}
			current, latest = record.Value.ImageDigest, record.Value.AvailableDigest
			controller.storeServiceDigest(app.ID, service, current, latest)
		}
		if !isBackgroundImageUpdate(ctx) && existed && record.Value.Image != app.Image && record.Value.ImageDigest != "" {
			// The prior revision may belong to another Compose service. Keep its
			// image/digest pair intact for rollback while publishing this candidate.
			current = record.Value.ImageDigest
		}
		return app, rollout.rememberDigest(ctx, record, app, current, latest, existed)
	}
	return app, nil
}

func (controller *Controller) markFloatingDigestPublished(app App, serviceTags map[string]string) {
	for _, service := range appServiceImages(app) {
		want, ok := serviceTags[service.Name]
		if !ok || extractDockerTag(service.Image) != extractDockerTag(want) {
			continue
		}
		if _, _, semver := ParseSemverTag(service.Image); semver {
			continue
		}
		_, latest, cached := controller.cachedServiceDigest(app.ID, service)
		if !cached || latest == "" {
			continue
		}
		controller.storeServiceDigest(app.ID, service, latest, latest)
	}
}

func appServiceImages(app App) []ServiceImage {
	if len(app.ServiceImages) > 0 {
		return app.ServiceImages
	}
	return composeServiceImages(app.Compose)
}

func appForImageObservation(app App, service ServiceImage) App {
	return App{ID: app.ID, AgentID: app.AgentID, Image: service.Image, observationService: service.Name}
}

func observedAppImage(app App) ServiceImage {
	if app.observationService != "" {
		return ServiceImage{Name: app.observationService, Image: app.Image}
	}
	for _, service := range appServiceImages(app) {
		if service.Image == app.Image {
			return service
		}
	}
	return ServiceImage{Image: app.Image}
}

func hasSharedImageReference(app App, selected ServiceImage) bool {
	for _, service := range appServiceImages(app) {
		if service.Name != selected.Name && service.Image == selected.Image {
			return true
		}
	}
	return false
}

func tagsByServiceName(app App, listed map[string][]string) map[string][]string {
	if len(listed) == 0 {
		return nil
	}
	result := make(map[string][]string)
	for _, service := range appServiceImages(app) {
		tags, ok := listed[service.Image]
		if !ok {
			continue
		}
		result[service.Name] = append([]string(nil), tags...)
	}
	if len(result) == 0 {
		return nil
	}
	return result
}

func (controller *Controller) persistCatalogCompose(ctx context.Context, appID, compose string) error {
	if strings.TrimSpace(appID) == "" || strings.TrimSpace(compose) == "" {
		return nil
	}
	_, _, err := controller.updateAppInState(ctx, appID, func(target *App) error {
		target.Compose = compose
		return target.bindCompose()
	})
	return err
}

type imageTagFlight struct {
	done    chan struct{}
	tags    []string
	entries []ImageTagEntry
	err     error
}

func (controller *Controller) fetchImageTagsSingleflight(ctx context.Context, app App, image string) ([]string, []ImageTagEntry, error) {
	entryLister := asImageTagEntryLister(controller.uiImageObserver)
	lister := asImageTagLister(controller.uiImageObserver)
	if lister == nil && entryLister == nil {
		return nil, nil, nil
	}
	key := app.AgentID + "\x00" + image
	controller.mu.Lock()
	if controller.imageTagInFlight == nil {
		controller.imageTagInFlight = map[string]*imageTagFlight{}
	}
	if flight := controller.imageTagInFlight[key]; flight != nil {
		controller.mu.Unlock()
		select {
		case <-flight.done:
			return append([]string(nil), flight.tags...), append([]ImageTagEntry(nil), flight.entries...), flight.err
		case <-ctx.Done():
			return nil, nil, ctx.Err()
		}
	}
	flight := &imageTagFlight{done: make(chan struct{})}
	controller.imageTagInFlight[key] = flight
	controller.mu.Unlock()

	subject := App{ID: app.ID, AgentID: app.AgentID, Image: image}
	var (
		listed  []string
		entries []ImageTagEntry
		err     error
	)
	if entryLister != nil {
		entries, err = entryLister.ListImageTagEntries(ctx, subject)
		listed = imageTagNames(entries)
	} else {
		listed, err = lister.ListImageTags(ctx, subject)
		entries = imageTagEntriesFromNames(listed)
	}
	if err == nil && listed == nil {
		listed = []string{}
	}
	flight.tags = append([]string(nil), listed...)
	flight.entries = append([]ImageTagEntry(nil), entries...)
	flight.err = err

	controller.mu.Lock()
	if controller.imageTagInFlight[key] == flight {
		delete(controller.imageTagInFlight, key)
	}
	controller.mu.Unlock()
	close(flight.done)
	return listed, entries, err
}

func (controller *Controller) listAppImageTags(ctx context.Context, app App) (listed map[string][]string, entries map[string][]ImageTagEntry, failed []string) {
	entryLister := asImageTagEntryLister(controller.uiImageObserver)
	lister := asImageTagLister(controller.uiImageObserver)
	if lister == nil && entryLister == nil {
		return nil, nil, nil
	}
	images := appServiceImages(app)
	if len(images) == 0 && strings.TrimSpace(app.Image) != "" {
		images = []ServiceImage{{Image: app.Image}}
	}
	listed = map[string][]string{}
	entries = map[string][]ImageTagEntry{}
	seen := map[string]struct{}{}
	type tagResult struct {
		image   string
		tags    []string
		details []ImageTagEntry
		err     error
	}
	results := make([]tagResult, 0, len(images))
	for _, service := range images {
		image := strings.TrimSpace(service.Image)
		if image == "" {
			continue
		}
		if _, dup := seen[image]; dup {
			continue
		}
		seen[image] = struct{}{}
		results = append(results, tagResult{image: image})
	}
	var checks sync.WaitGroup
	workers := min(len(results), 3)
	for worker := range workers {
		checks.Go(func() {
			for index := worker; index < len(results) && ctx.Err() == nil; index += workers {
				result := &results[index]
				result.tags, result.details, result.err = controller.fetchImageTagsSingleflight(ctx, app, result.image)
			}
		})
	}
	checks.Wait()
	for _, result := range results {
		if result.err != nil || result.tags == nil {
			// Also mark images skipped due to timeout/cancellation as failed so
			// badges settle to a clear terminal state instead of sticking on pending.
			failed = append(failed, result.image)
			continue
		}
		listed[result.image] = result.tags
		entries[result.image] = result.details
	}
	return listed, entries, failed
}

func (controller *Controller) cachedImageTags(appID, image string) ([]string, []ImageTagEntry, bool) {
	controller.mu.Lock()
	defer controller.mu.Unlock()
	cached, ok := controller.imageCache[appID]
	if !ok || cached.TagsByImage == nil || imageObservationExpired(cached.ObservedAt) {
		return nil, nil, false
	}
	tags, ok := cached.TagsByImage[image]
	if !ok {
		return nil, nil, false
	}
	entries := cached.TagEntriesByImage[image]
	return append([]string(nil), tags...), append([]ImageTagEntry(nil), entries...), true
}

func (controller *Controller) cachedImageTagFailed(appID, image string) bool {
	controller.mu.Lock()
	defer controller.mu.Unlock()
	cached, ok := controller.imageCache[appID]
	if !ok || !cached.FailedByImage[image] {
		return false
	}
	if failedAt, hasAt := cached.FailedAtByImage[image]; hasAt {
		return time.Since(failedAt) < imageFailureObservationTTL
	}
	return !imageObservationExpired(cached.ObservedAt)
}

func (controller *Controller) storeImageTags(appID, image string, tags []string, entries []ImageTagEntry) {
	controller.mu.Lock()
	defer controller.mu.Unlock()
	cached := controller.imageCache[appID]
	if cached.TagsByImage == nil {
		cached.TagsByImage = map[string][]string{}
	}
	cached.TagsByImage[image] = append([]string(nil), tags...)
	if cached.TagEntriesByImage == nil {
		cached.TagEntriesByImage = map[string][]ImageTagEntry{}
	}
	cached.TagEntriesByImage[image] = append([]ImageTagEntry(nil), entries...)
	if cached.FailedByImage != nil {
		delete(cached.FailedByImage, image)
	}
	if cached.FailedAtByImage != nil {
		delete(cached.FailedAtByImage, image)
	}
	if cached.ObservedAt.IsZero() {
		cached.ObservedAt = time.Now()
	}
	controller.imageCache[appID] = cached
}

// imageTagNames keeps the tag order of a tag entry list.
func imageTagNames(entries []ImageTagEntry) []string {
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		name := strings.TrimSpace(entry.Tag)
		if name == "" {
			continue
		}
		names = append(names, name)
	}
	return names
}

func (controller *Controller) storeImageTagFailure(appID, image string) {
	controller.mu.Lock()
	defer controller.mu.Unlock()
	cached := controller.imageCache[appID]
	if cached.TagsByImage != nil {
		delete(cached.TagsByImage, image)
	}
	if cached.TagEntriesByImage != nil {
		delete(cached.TagEntriesByImage, image)
	}
	if cached.FailedByImage == nil {
		cached.FailedByImage = map[string]bool{}
	}
	if cached.FailedAtByImage == nil {
		cached.FailedAtByImage = map[string]time.Time{}
	}
	now := time.Now()
	cached.FailedByImage[image] = true
	cached.FailedAtByImage[image] = now
	if cached.ObservedAt.IsZero() {
		cached.ObservedAt = now
	}
	controller.imageCache[appID] = cached
}

func (controller *Controller) cachedServiceDigest(appID string, service ServiceImage) (current, latest string, ok bool) {
	controller.mu.Lock()
	defer controller.mu.Unlock()
	cached, cachedOK := controller.imageCache[appID]
	if !cachedOK || imageObservationExpired(cached.ObservedAt) {
		return "", "", false
	}
	digest, ok := cached.DigestsByService[service]
	if !ok || digest.Current == "" || digest.Latest == "" {
		return "", "", false
	}
	return digest.Current, digest.Latest, true
}

func (controller *Controller) storeServiceDigest(appID string, service ServiceImage, current, latest string) {
	controller.mu.Lock()
	defer controller.mu.Unlock()
	cached := controller.imageCache[appID]
	if cached.DigestsByService == nil {
		cached.DigestsByService = map[ServiceImage]cachedImageDigest{}
	}
	cached.DigestsByService[service] = cachedImageDigest{Current: current, Latest: latest}
	if cached.ObservedAt.IsZero() {
		cached.ObservedAt = time.Now()
	}
	controller.imageCache[appID] = cached
}

func imageObservationExpired(observed time.Time) bool {
	return observed.IsZero() || time.Since(observed) >= imageObservationTTL
}

func imageObservationNeedsRetry(cached cachedImageObservation) bool {
	if imageObservationExpired(cached.ObservedAt) {
		return true
	}
	if len(cached.FailedByImage) > 0 && len(cached.FailedAtByImage) > 0 {
		for image, failed := range cached.FailedByImage {
			if !failed {
				continue
			}
			if failedAt, ok := cached.FailedAtByImage[image]; ok && time.Since(failedAt) >= imageFailureObservationTTL {
				return true
			}
		}
	}
	return false
}

func (controller *Controller) enqueuePendingImageObservationLocked(appID string) {
	if strings.TrimSpace(appID) == "" {
		return
	}
	if controller.imagePending == nil {
		controller.imagePending = map[string]bool{}
	}
	if controller.imagePending[appID] || len(controller.imagePendingOrder) >= MaxApps {
		return
	}
	controller.imagePending[appID] = true
	controller.imagePendingOrder = append(controller.imagePendingOrder, appID)
}

func (controller *Controller) drainNextPendingImageObservation() {
	for {
		controller.mu.Lock()
		var nextID string
		for len(controller.imagePendingOrder) > 0 {
			candidate := controller.imagePendingOrder[0]
			controller.imagePendingOrder = controller.imagePendingOrder[1:]
			if controller.imagePending[candidate] {
				delete(controller.imagePending, candidate)
				nextID = candidate
				break
			}
		}
		controller.mu.Unlock()
		if nextID == "" {
			return
		}
		app, found := controller.appByID(nextID)
		if !found {
			continue
		}
		if controller.scheduleImageObservation(app) {
			return
		}
	}
}

func (controller *Controller) scheduleImageObservation(app App) bool {
	if controller.uiImageObserver == nil || app.ID == "" || app.Image == "" {
		return false
	}
	controller.mu.Lock()
	cached, cachedOK := controller.imageCache[app.ID]
	if controller.imageRefresh[app.ID] || cachedOK && cached.Image == app.Image && !imageObservationNeedsRetry(cached) {
		controller.mu.Unlock()
		return false
	}
	delete(controller.imagePending, app.ID)
	controller.imageRefresh[app.ID] = true
	controller.imageObserveToken[app.ID]++
	token := controller.imageObserveToken[app.ID]
	epoch := controller.imageDeleteEpoch[app.ID]
	controller.mu.Unlock()
	select {
	case controller.imageSlots <- struct{}{}:
		go controller.observeImageInBackground(app, token, epoch)
		return true
	default:
		controller.mu.Lock()
		controller.clearImageRefreshIfCurrentLocked(app.ID, token, epoch)
		controller.enqueuePendingImageObservationLocked(app.ID)
		controller.mu.Unlock()
		return true
	}
}

func (controller *Controller) observeImageInBackground(app App, token, epoch uint64) {
	defer func() {
		<-controller.imageSlots
		controller.drainNextPendingImageObservation()
	}()
	ctx, cancel := context.WithTimeout(context.Background(), imageBackgroundObserveTimeout)
	defer cancel()
	controller.mu.Lock()
	live, ok := controller.snapshotObservationLocked(app, token, epoch)
	if !ok {
		controller.clearImageRefreshIfCurrentLocked(app.ID, token, epoch)
		controller.mu.Unlock()
		return
	}
	controller.mu.Unlock()
	ctx = withObservationPersistGuard(ctx, func() (App, bool) {
		controller.mu.Lock()
		defer controller.mu.Unlock()
		return controller.snapshotObservationLocked(app, token, epoch)
	})
	controller.mu.Lock()
	live, ok = controller.snapshotObservationLocked(app, token, epoch)
	controller.mu.Unlock()
	if !ok {
		controller.mu.Lock()
		controller.clearImageRefreshIfCurrentLocked(app.ID, token, epoch)
		controller.mu.Unlock()
		return
	}
	var (
		observed      UpdateObservation
		observeOK     bool
		listed        map[string][]string
		listedEntries map[string][]ImageTagEntry
		failed        []string
		extraDigests  map[ServiceImage]cachedImageDigest
		checks        sync.WaitGroup
	)
	checks.Go(func() {
		result, err := controller.uiImageObserver.ObserveImage(ctx, live)
		if err == nil {
			observed, observeOK = result, true
		}
	})
	checks.Go(func() {
		listed, listedEntries, failed = controller.listAppImageTags(ctx, live)
		listedEntries = controller.resolveFloatingReleaseDigests(ctx, live, listedEntries)
	})
	checks.Go(func() {
		extraDigests = controller.observeFloatingServiceDigests(ctx, live)
	})
	checks.Wait()
	if tags := tagsByServiceName(live, listed); len(tags) > 0 {
		observed.TagsByService = tags
	}
	unlock := controller.lockImageUpdate(app.ID)
	defer unlock()
	var view UpdateView
	var autoErr error
	if observeOK {
		view, autoErr = controller.uiRollout.AutoUpdate(ctx, live, live.AutoUpdate, observed)
	}
	if autoErr == nil && view.Published && view.Digest != "" {
		observed.CurrentDigest = view.Digest
	}
	controller.mu.Lock()
	controller.clearImageRefreshIfCurrentLocked(app.ID, token, epoch)
	_, still := controller.snapshotObservationLocked(app, token, epoch)
	keepRecord := still || controller.catalogHasAppIDLocked(app.ID)
	if still {
		cached := controller.imageCache[app.ID]
		cached.Image = live.Image
		cached.LatestDigest = observed.LatestDigest
		cached.ObservedAt = time.Now()
		if observeOK && (observed.CurrentDigest != "" || observed.LatestDigest != "") {
			extraDigests[observedAppImage(live)] = cachedImageDigest{Current: observed.CurrentDigest, Latest: observed.LatestDigest}
		}
		cached.DigestsByService = extraDigests
		if listed != nil || len(failed) > 0 {
			if cached.TagsByImage == nil {
				cached.TagsByImage = map[string][]string{}
			}
			if cached.TagEntriesByImage == nil {
				cached.TagEntriesByImage = map[string][]ImageTagEntry{}
			}
			if cached.FailedByImage == nil {
				cached.FailedByImage = map[string]bool{}
			}
			if cached.FailedAtByImage == nil {
				cached.FailedAtByImage = map[string]time.Time{}
			}
			for image, tags := range listed {
				cached.TagsByImage[image] = append([]string(nil), tags...)
				cached.TagEntriesByImage[image] = append([]ImageTagEntry(nil), listedEntries[image]...)
				delete(cached.FailedByImage, image)
				delete(cached.FailedAtByImage, image)
			}
			failedAt := time.Now()
			for _, image := range failed {
				delete(cached.TagsByImage, image)
				delete(cached.TagEntriesByImage, image)
				cached.FailedByImage[image] = true
				cached.FailedAtByImage[image] = failedAt
			}
		}
		controller.imageCache[app.ID] = cached
	}
	controller.mu.Unlock()
	if still && autoErr == nil && view.Published && view.Compose != "" && view.Compose != live.Compose {
		_ = controller.persistCatalogCompose(ctx, live.ID, view.Compose)
	}
	if !keepRecord {
		_ = controller.clearAppDeployment(ctx, app.ID)
	} else if autoErr == nil && view.Published {
		_ = controller.setAppRunning(ctx, live.ID, true)
		controller.publishHTTPBackendOffers(ctx)
	}
}

// resolveFloatingReleaseDigests asks the node which digest the registry
// publishes for the newest release of a repository. It lets a moving tag be
// placed on a release even when the registry only publishes tag names, and it
// runs in the background so the page never waits for it.
func (controller *Controller) resolveFloatingReleaseDigests(ctx context.Context, app App, entries map[string][]ImageTagEntry) map[string][]ImageTagEntry {
	resolver := asImageDigestResolver(controller.uiImageObserver)
	if resolver == nil || len(entries) == 0 {
		return entries
	}
	for image, details := range entries {
		if len(details) == 0 || hasReleaseDigest(details) {
			continue
		}
		if _, _, semver := ParseSemverTag(image); semver {
			continue
		}
		releases := imageReleases(details)
		if len(releases) == 0 {
			continue
		}
		latest, ok := newestRelease(primaryReleaseLine(releases))
		if !ok {
			continue
		}
		repository := imageRepository(image)
		if repository == "" {
			continue
		}
		digest, err := resolver.ResolveImageDigest(ctx, app, repository+":"+latest.Tag)
		if err != nil || strings.TrimSpace(digest) == "" {
			continue
		}
		entries[image] = appendTagDigest(details, latest.Tag, digest)
	}
	return entries
}

func (controller *Controller) observeFloatingServiceDigests(ctx context.Context, app App) map[ServiceImage]cachedImageDigest {
	result := map[ServiceImage]cachedImageDigest{}
	primary := observedAppImage(app)
	for _, service := range appServiceImages(app) {
		if service.Image == "" || service == primary {
			continue
		}
		if _, _, ok := ParseSemverTag(service.Image); ok {
			continue
		}
		observed, err := controller.uiImageObserver.ObserveImage(ctx, appForImageObservation(app, service))
		if err != nil || (observed.CurrentDigest == "" && observed.LatestDigest == "") {
			continue
		}
		result[service] = cachedImageDigest{Current: observed.CurrentDigest, Latest: observed.LatestDigest}
	}
	return result
}

func (controller *Controller) snapshotObservationLocked(app App, token, epoch uint64) (App, bool) {
	if controller.imageObserveToken[app.ID] != token || controller.imageDeleteEpoch[app.ID] != epoch {
		return App{}, false
	}
	return controller.currentCatalogAppLocked(app)
}

func (controller *Controller) clearImageRefreshIfCurrentLocked(appID string, token, epoch uint64) {
	if controller.imageObserveToken[appID] == token && controller.imageDeleteEpoch[appID] == epoch {
		controller.imageRefresh[appID] = false
	}
}

func (controller *Controller) currentCatalogAppLocked(app App) (App, bool) {
	for _, current := range controller.apps {
		if current.ID == app.ID && current.Image == app.Image && current.Generation == app.Generation {
			return current, true
		}
	}
	return App{}, false
}

func (controller *Controller) catalogHasAppIDLocked(appID string) bool {
	for _, current := range controller.apps {
		if current.ID == appID {
			return true
		}
	}
	return false
}

func projectAppView(app App, running bool, deployment Deployment, latestDigest string, tagsByService map[string]serviceTagListing, digestByService map[string]serviceDigestState) appView {
	name := app.ID
	if name == "" {
		name = "未命名应用"
	}
	status := ProjectPopularStatus(appLifecycleStatus(running, false, deployment))
	digestAvailable := appImageUpdateAvailable(deployment, latestDigest)
	services, hasUpdate := projectServiceViews(app, tagsByService, digestByService)
	if !hasUpdate && len(services) == 0 && appHasFloatingImage(app) && digestAvailable {
		hasUpdate = true
	}
	notice := ""
	if hasUpdate && status != OpsStatusPublishing {
		notice = OpsStatusUpdateAvailable
	}
	ports, _ := ListPublishedPorts(app, nil)
	var rollbackCompose, rollbackImage string
	if status != OpsStatusPublishing && len(deployment.History) > 0 {
		rev := deployment.History[len(deployment.History)-1]
		target := rollbackRepublishApp(app, deployment, rev)
		rollbackImage = target.Image
		rollbackCompose = sanitizeBoundedComposePreview(target.Compose, MaxBackupComposePreviewBytes)
	}
	return appView{
		ID: app.ID, AgentID: app.AgentID, Name: name, Status: status, Notice: notice,
		Version:         displayAppVersion(app, deployment.ImageDigest, hasUpdate),
		AutoUpdate:      AutoUpdateEnabled(app.AutoUpdate),
		Ports:           ports,
		Services:        composeServiceNames(app.Compose),
		ServiceImages:   services,
		Mounts:          projectAppMounts(app.Compose),
		Actions:         appViewActions(status, notice, deployment),
		RollbackCompose: rollbackCompose,
		RollbackImage:   rollbackImage,
	}
}

func projectAppMounts(compose string) []appMountView {
	mounts, err := ClassifyComposeMounts(compose)
	if err != nil || len(mounts) == 0 {
		return nil
	}
	views := make([]appMountView, 0, len(mounts))
	for _, mount := range mounts {
		views = append(views, appMountView{
			Service:       mount.Service,
			Source:        mount.Source,
			Target:        mount.Target,
			Kind:          mount.Kind,
			WorkspacePath: mount.WorkspacePath,
		})
	}
	return views
}

func appLifecycleStatus(running, unhealthy bool, deployment Deployment) AppStatus {
	if status := deployment.publicationStatus(); status != "" {
		return status
	}
	if unhealthy {
		return AppStatusUnhealthy
	}
	if running {
		return AppStatusRunning
	}
	return AppStatusStopped
}

func appImageUpdateAvailable(deployment Deployment, latestDigest string) bool {
	digest := deployment.AvailableDigest
	if digest == "" {
		digest = latestDigest
	}
	return digest != "" && deployment.ImageDigest != "" && digest != deployment.ImageDigest
}

func appViewActions(status, notice string, deployment Deployment) []OpsAction {
	configure := OpsAction{ID: OpsActionConfigure, Label: OpsConfigEntry}
	if deployment.Phase != "" && deployment.Phase != PhaseActive {
		return []OpsAction{configure}
	}
	var actions []OpsAction
	switch status {
	case OpsStatusRunning:
		actions = []OpsAction{{ID: OpsActionStop, Label: "停止"}, {ID: OpsActionRestart, Label: "重启"}, configure}
	case OpsStatusPartialAnomaly:
		actions = []OpsAction{{ID: OpsActionRestart, Label: "重启"}, {ID: OpsActionStop, Label: "停止"}, configure}
	case OpsStatusStopped:
		actions = []OpsAction{{ID: OpsActionStart, Label: "启动"}, configure}
	case OpsStatusPublishing:
		actions = []OpsAction{configure}
	case OpsStatusUnhealthy:
		if deployment.publicationStatus() == AppStatusUnhealthy {
			actions = []OpsAction{{ID: OpsActionUpdate, Label: "恢复"}, {ID: OpsActionStop, Label: "停止"}, configure}
		} else {
			actions = []OpsAction{{ID: OpsActionStart, Label: "启动"}, {ID: OpsActionRestart, Label: "重启"}, {ID: OpsActionStop, Label: "停止"}, configure}
		}
	default:
		actions = []OpsAction{configure}
	}
	if notice == OpsStatusUpdateAvailable && !hasOpsAction(actions, OpsActionUpdate) {
		actions = append([]OpsAction{{ID: OpsActionUpdate, Label: "更新"}}, actions...)
	}
	if status != OpsStatusPublishing && len(deployment.History) > 0 && !hasOpsAction(actions, OpsActionRollback) {
		actions = append(actions, OpsAction{ID: OpsActionRollback, Label: "回滚"})
	}
	if status != OpsStatusPublishing {
		actions = appendDeleteAction(actions)
	}
	return actions
}

func hasOpsAction(actions []OpsAction, id string) bool {
	for _, action := range actions {
		if action.ID == id {
			return true
		}
	}
	return false
}

func appendDeleteAction(actions []OpsAction) []OpsAction {
	if hasOpsAction(actions, OpsActionDelete) {
		return actions
	}
	return append(actions, OpsAction{ID: OpsActionDelete, Label: "删除"})
}

func (controller *Controller) deleteListedAppHTTPRules(ctx context.Context, app App) (bool, error) {
	listed, err := controller.listHostHTTPRules(ctx, app.AgentID)
	if err != nil {
		return false, err
	}
	view := controller.appViewFor(ctx, app, listed, false, false)
	refs := make([]string, 0, len(view.Rules))
	for _, rule := range view.Rules {
		if strings.TrimSpace(rule.Ref) != "" {
			refs = append(refs, rule.Ref)
		}
	}
	if len(refs) == 0 {
		return false, nil
	}
	if err := DeleteListedHTTPRules(ctx, controller.uiHTTPRuleDelete, controller.uiHTTPRuleList, app, nil, refs, controller.uiAuditor); err != nil {
		return false, err
	}
	return true, nil
}

func parseAppAPIPath(path string) (appID, action string, ok bool) {
	rest, found := strings.CutPrefix(path, "/api/apps/")
	if !found || rest == "" {
		return "", "", false
	}
	appID, action, cut := strings.Cut(rest, "/")
	decoded, err := url.PathUnescape(appID)
	if err != nil || decoded == "" {
		return "", "", false
	}
	if !cut {
		return decoded, "get", true
	}
	switch action {
	case "delete", "start", "stop", "restart", "service-action", "inspect", "diagnostics",
		"quick-config", "quick-config/apply-draft", "revisions", "revisions/rollback",
		"migrate/preview", "migrate", "bundle/export",
		"meta", "update", "rollback", "http-rule", "http-rule-delete", "logs", "files", "files/download":
		return decoded, action, true
	default:
		return "", "", false
	}
}

func decodeAppFiles(request *http.Request) (appFilesRequest, error) {
	// Allow up to 6x JSON escaping headroom for valid <=1MiB UTF-8 text payloads
	// (e.g. heavy newlines/quotes/control chars); serveAppFiles enforces the
	// exact decoded byte limit immediately after JSON decoding.
	decoder := json.NewDecoder(http.MaxBytesReader(nil, request.Body, (6*MaxWorkspaceTextBytes)+(64<<10)))
	decoder.DisallowUnknownFields()
	var body appFilesRequest
	if err := decoder.Decode(&body); err != nil && !errors.Is(err, io.EOF) {
		return appFilesRequest{}, err
	}
	return body, nil
}

func decodeAppWrite(request *http.Request) (appWriteRequest, error) {
	decoder := json.NewDecoder(http.MaxBytesReader(nil, request.Body, MaxConfigBytes))
	decoder.DisallowUnknownFields()
	var body appWriteRequest
	if err := decoder.Decode(&body); err != nil && !errors.Is(err, io.EOF) {
		return appWriteRequest{}, err
	}
	return body, nil
}

type diskCleanupWriteRequest struct {
	AgentID string `json:"agent_id"`
	Confirm bool   `json:"confirm"`
}

func decodeDiskCleanup(request *http.Request) (diskCleanupWriteRequest, error) {
	decoder := json.NewDecoder(http.MaxBytesReader(nil, request.Body, MaxConfigBytes))
	decoder.DisallowUnknownFields()
	var body diskCleanupWriteRequest
	if err := decoder.Decode(&body); err != nil && !errors.Is(err, io.EOF) {
		return diskCleanupWriteRequest{}, err
	}
	return body, nil
}

func (controller *Controller) serveDiskCleanup(writer http.ResponseWriter, request *http.Request) {
	switch request.Method {
	case http.MethodGet, http.MethodHead, http.MethodPost:
	default:
		writer.Header().Set("Allow", "GET, HEAD, POST")
		writeAppJSON(writer, http.StatusMethodNotAllowed, appAPIResponse{Error: "method not allowed"})
		return
	}
	if _, err := controller.uiIdentity(request); err != nil {
		writeAppJSON(writer, http.StatusForbidden, appAPIResponse{Error: ErrUnauthorized.Error()})
		return
	}
	agentID := strings.TrimSpace(request.URL.Query().Get("agent_id"))
	confirm := false
	if request.Method == http.MethodPost {
		body, err := decodeDiskCleanup(request)
		if err != nil {
			writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: diskCleanupAgentIDRequiredError})
			return
		}
		if agentID == "" {
			agentID = strings.TrimSpace(body.AgentID)
		}
		confirm = body.Confirm
	}
	if agentID == "" {
		writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: diskCleanupAgentIDRequiredError})
		return
	}
	if !validAgentID(agentID) {
		writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: diskCleanupAgentIDInvalidError})
		return
	}
	if err := controller.requireReadyAgent(request.Context(), agentID); err != nil {
		writeAppJSON(writer, appStatus(err), appAPIResponse{Error: publicAppActionError(err, "disk-cleanup")})
		return
	}
	if controller.uiDiskCleanup == nil {
		writeAppJSON(writer, appStatus(ErrTypedHandlesUnavailable), appAPIResponse{Error: publicAppActionError(ErrTypedHandlesUnavailable, "disk-cleanup")})
		return
	}
	var (
		report    DiskCleanupReport
		err       error
		startedAt time.Time
	)
	if request.Method == http.MethodPost {
		startedAt = controller.activityClock()
		report, err = controller.uiDiskCleanup.ApplyDiskCleanup(request.Context(), agentID, confirm)
	} else {
		report, err = controller.uiDiskCleanup.PreviewDiskCleanup(request.Context(), agentID)
	}
	if err != nil {
		errMsg := publicAppActionError(err, "disk-cleanup")
		if request.Method == http.MethodPost {
			controller.recordSyncActivity(request.Context(), TaskKindDiskCleanup, ActivitySourceManual, ActivityStatusFailed, "", agentID, "清理节点 "+agentID+" 磁盘失败", errMsg, startedAt)
		}
		writeAppJSON(writer, appStatus(err), appAPIResponse{Error: errMsg})
		return
	}
	if request.Method == http.MethodPost {
		controller.InvalidateNodeResourcesCache(agentID)
		status := ActivityStatusSucceeded
		summary := "清理节点 " + agentID + " 磁盘完成"
		errMsg := ""
		if !report.Accepted && !confirm {
			status = ActivityStatusSkipped
			summary = "节点 " + agentID + " 磁盘清理未确认，已跳过"
		} else if strings.EqualFold(report.Status, "failed") || strings.TrimSpace(report.FailureKind) != "" {
			status = ActivityStatusFailed
			summary = "清理节点 " + agentID + " 磁盘失败"
			errMsg = strings.TrimSpace(report.FailureKind)
			if errMsg == "" {
				errMsg = "磁盘清理未完全成功"
			}
		}
		controller.recordSyncActivity(request.Context(), TaskKindDiskCleanup, ActivitySourceManual, status, "", agentID, summary, errMsg, startedAt)
	}
	view := report
	writeAppJSON(writer, http.StatusOK, appAPIResponse{Cleanup: &view, Accepted: view.Accepted, Access: projectedAppAccess(request)})
}

func (controller *Controller) requireReadyAgent(ctx context.Context, agentID string) error {
	return controller.requireMutableAgent(ctx, App{AgentID: agentID})
}

func (controller *Controller) requireOnlineAgent(ctx context.Context, agentID string) error {
	agentID = strings.TrimSpace(agentID)
	if !validAgentID(agentID) {
		return ErrAgentOffline
	}
	report, err := controller.observeAgent(ctx, agentID)
	if err != nil {
		return err
	}
	if !report.Online {
		return ErrAgentOffline
	}
	return nil
}

// serveBackupAPI dispatches all top-level Backup Center routes:
//   - GET  /api/backup/center
//   - GET  /api/backup/repositories
//   - POST /api/backup/repositories
//   - POST /api/backup/repositories/test
//   - DELETE /api/backup/repositories/{id}
//   - POST /api/backup/repositories/{id}/sync
//   - POST /api/backup/run
//   - POST /api/backup/restore
//   - POST /api/backup/delete
func (controller *Controller) serveBackupAPI(writer http.ResponseWriter, request *http.Request, reqPath string) {
	switch reqPath {
	case "/api/backup/center":
		controller.serveBackupCenter(writer, request)
		return
	case "/api/backup/repositories":
		controller.serveBackupRepositories(writer, request)
		return
	case "/api/backup/repositories/test":
		if request.Method != http.MethodDelete {
			controller.serveBackupRepositoryTest(writer, request)
			return
		}
	case "/api/backup/run":
		controller.serveBackupRun(writer, request)
		return
	case "/api/backup/restore":
		controller.serveBackupRestore(writer, request)
		return
	case "/api/backup/delete":
		controller.serveBackupDelete(writer, request)
		return
	}
	if rest, ok := strings.CutPrefix(reqPath, "/api/backup/repositories/"); ok && rest != "" {
		rawID, sub, hasSub := strings.Cut(rest, "/")
		repoID, err := url.PathUnescape(rawID)
		if err != nil || repoID == "" {
			http.Error(writer, "Docker 应用页未找到", http.StatusNotFound)
			return
		}
		if !hasSub {
			controller.serveBackupRepositoryDelete(writer, request, repoID)
			return
		}
		if sub == "sync" {
			controller.serveBackupRepositorySync(writer, request, repoID)
			return
		}
	}
	http.Error(writer, "Docker 应用页未找到", http.StatusNotFound)
}

func (controller *Controller) serveBackupCenter(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodGet && request.Method != http.MethodHead {
		writer.Header().Set("Allow", "GET, HEAD")
		writeAppJSON(writer, http.StatusMethodNotAllowed, appAPIResponse{Error: "method not allowed"})
		return
	}
	if _, err := controller.uiIdentity(request); err != nil {
		writeAppJSON(writer, http.StatusForbidden, appAPIResponse{Error: ErrUnauthorized.Error()})
		return
	}
	center := controller.projectBackupCenter(request.Context())
	writeAppJSON(writer, http.StatusOK, appAPIResponse{
		BackupCenter: &center,
		Access:       projectedAppAccess(request),
	})
}

func (controller *Controller) serveBackupRepositories(writer http.ResponseWriter, request *http.Request) {
	switch request.Method {
	case http.MethodGet, http.MethodHead:
		controller.serveBackupCenter(writer, request)
		return
	case http.MethodPost:
	default:
		writer.Header().Set("Allow", "GET, HEAD, POST")
		writeAppJSON(writer, http.StatusMethodNotAllowed, appAPIResponse{Error: "method not allowed"})
		return
	}
	if _, err := controller.uiIdentity(request); err != nil {
		writeAppJSON(writer, http.StatusForbidden, appAPIResponse{Error: ErrUnauthorized.Error()})
		return
	}
	if controller.uiBackup == nil {
		writeAppJSON(writer, http.StatusServiceUnavailable, appAPIResponse{Error: publicAppActionError(ErrTypedHandlesUnavailable, "backup-settings")})
		return
	}
	body, err := decodeStrictJSON[backupRepositoryWriteRequest](request)
	if err != nil {
		writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: "S3 备份仓库配置无效"})
		return
	}
	settings := controller.BackupSettingsSnapshot()
	repo := BackupS3Repository{
		ID:       body.ID,
		Name:     body.Name,
		Endpoint: body.Endpoint,
		Region:   body.Region,
		Bucket:   body.Bucket,
		Prefix:   body.Prefix,
	}.Normalized()
	existingIndex := -1
	var existing BackupS3Repository
	for i, item := range settings.S3Repositories {
		if item.ID == repo.ID {
			existingIndex = i
			existing = item
			break
		}
	}
	if existingIndex < 0 && len(settings.S3Repositories) >= MaxBackupRepositories {
		writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: "S3 备份仓库数量已达上限（最多 16 个）"})
		return
	}
	repo.TestAgentID = existing.TestAgentID
	if body.TestAgentID != nil {
		repo.TestAgentID = strings.TrimSpace(*body.TestAgentID)
	}
	repo.CredentialsSecret = existing.CredentialsSecret
	if err := validateBackupS3Repository(repo); err != nil {
		writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: backupValidationErrorMessage(err)})
		return
	}
	accessKey := strings.TrimSpace(body.AccessKeyID)
	secretKey := strings.TrimSpace(body.SecretAccessKey)
	createdNewSecret := false
	createdSecretRef := ""
	switch {
	case accessKey != "" || secretKey != "":
		if !boundedText(accessKey, 128) || !boundedText(secretKey, 256) {
			writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: "请同时填写有效的 Access Key 和 Secret Key"})
			return
		}
		reference, isNew, secretErr := controller.storeBackupS3RepoCredentials(request.Context(), repo.ID, accessKey, secretKey, existing.CredentialsSecret)
		if secretErr != nil {
			writeAppJSON(writer, appStatus(secretErr), appAPIResponse{Error: publicAppActionError(secretErr, "backup-settings")})
			return
		}
		repo.CredentialsSecret = reference
		createdNewSecret = isNew
		createdSecretRef = reference
	case existingIndex < 0 || !repo.CredentialsConfigured():
		writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: "新建 S3 仓库必须填写 Access Key 和 Secret Key"})
		return
	}
	nextRepos := append([]BackupS3Repository(nil), settings.S3Repositories...)
	if body.IsDefault != nil {
		repo.IsDefault = *body.IsDefault
	} else if existingIndex >= 0 {
		repo.IsDefault = existing.IsDefault
	} else if len(nextRepos) == 0 {
		repo.IsDefault = true
	}
	if existingIndex >= 0 {
		nextRepos[existingIndex] = repo
	} else {
		nextRepos = append(nextRepos, repo)
	}
	next := applyDefaultBackupRepository(nextRepos, repo.ID, repo.IsDefault)
	if err := validateBackupSettings(next); err != nil {
		if createdNewSecret {
			controller.revokeBackupS3Credentials(request.Context(), createdSecretRef)
		}
		writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: backupValidationErrorMessage(err)})
		return
	}
	document, mergeErr := mergeBackupSettingsConfig(controller.retainedConfigDocument(), next)
	if mergeErr != nil {
		if createdNewSecret {
			controller.revokeBackupS3Credentials(request.Context(), createdSecretRef)
		}
		writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: publicAppActionError(mergeErr, "backup-settings")})
		return
	}
	if err := controller.uiBackup.StoreInstanceConfig(withHostOperationKey(request.Context(), request.Header.Get(appOperationHeader)), document); err != nil {
		if createdNewSecret {
			controller.revokeBackupS3Credentials(request.Context(), createdSecretRef)
		}
		writeAppJSON(writer, appStatus(err), appAPIResponse{Error: publicAppActionError(err, "backup-settings")})
		return
	}
	controller.setBackupSettings(next)
	center := controller.projectBackupCenter(request.Context())
	var savedView *backupRepositoryView
	for i := range center.Repositories {
		if center.Repositories[i].ID == repo.ID {
			copied := center.Repositories[i]
			savedView = &copied
			break
		}
	}
	writeAppJSON(writer, http.StatusOK, appAPIResponse{
		Accepted:         true,
		BackupRepository: savedView,
		BackupCenter:     &center,
	})
}

func applyDefaultBackupRepository(repos []BackupS3Repository, targetID string, wantDefault bool) BackupSettings {
	if len(repos) == 0 {
		return BackupSettings{}
	}
	updated := make([]BackupS3Repository, len(repos))
	copy(updated, repos)
	if wantDefault {
		for i := range updated {
			updated[i].IsDefault = updated[i].ID == targetID
		}
		return normalizeBackupSettings(BackupSettings{S3Repositories: updated})
	}
	defaultIndex := -1
	for i := range updated {
		if updated[i].ID == targetID {
			updated[i].IsDefault = false
		}
		if updated[i].IsDefault && defaultIndex < 0 {
			defaultIndex = i
		}
	}
	if defaultIndex < 0 {
		for i := range updated {
			if updated[i].ID != targetID {
				updated[i].IsDefault = true
				defaultIndex = i
				break
			}
		}
		if defaultIndex < 0 {
			updated[0].IsDefault = true
		}
	}
	return normalizeBackupSettings(BackupSettings{S3Repositories: updated})
}

func (controller *Controller) serveBackupRepositoryDelete(writer http.ResponseWriter, request *http.Request, repoID string) {
	if request.Method != http.MethodDelete {
		writer.Header().Set("Allow", http.MethodDelete)
		writeAppJSON(writer, http.StatusMethodNotAllowed, appAPIResponse{Error: "method not allowed"})
		return
	}
	if _, err := controller.uiIdentity(request); err != nil {
		writeAppJSON(writer, http.StatusForbidden, appAPIResponse{Error: ErrUnauthorized.Error()})
		return
	}
	if controller.uiBackup == nil {
		writeAppJSON(writer, http.StatusServiceUnavailable, appAPIResponse{Error: publicAppActionError(ErrTypedHandlesUnavailable, "backup-settings")})
		return
	}
	settings := controller.BackupSettingsSnapshot()
	remaining := make([]BackupS3Repository, 0, len(settings.S3Repositories))
	var deletedRepo BackupS3Repository
	found := false
	for _, repo := range settings.S3Repositories {
		if repo.ID == repoID {
			deletedRepo = repo
			found = true
			continue
		}
		remaining = append(remaining, repo)
	}
	if !found {
		writeAppJSON(writer, http.StatusNotFound, appAPIResponse{Error: publicAppActionError(ErrBackupRepositoryNotFound, "backup-settings")})
		return
	}
	next := normalizeBackupSettings(BackupSettings{S3Repositories: remaining})
	document, mergeErr := mergeBackupSettingsConfig(controller.retainedConfigDocument(), next)
	if mergeErr != nil {
		writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: publicAppActionError(mergeErr, "backup-settings")})
		return
	}
	if err := controller.uiBackup.StoreInstanceConfig(withHostOperationKey(request.Context(), request.Header.Get(appOperationHeader)), document); err != nil {
		writeAppJSON(writer, appStatus(err), appAPIResponse{Error: publicAppActionError(err, "backup-settings")})
		return
	}
	controller.setBackupSettings(next)
	controller.revokeBackupS3Credentials(request.Context(), deletedRepo.CredentialsSecret)
	center := controller.projectBackupCenter(request.Context())
	writeAppJSON(writer, http.StatusOK, appAPIResponse{Accepted: true, BackupCenter: &center})
}

func (controller *Controller) serveBackupRepositoryTest(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodPost {
		writer.Header().Set("Allow", http.MethodPost)
		writeAppJSON(writer, http.StatusMethodNotAllowed, appAPIResponse{Error: "method not allowed"})
		return
	}
	if _, err := controller.uiIdentity(request); err != nil {
		writeAppJSON(writer, http.StatusForbidden, appAPIResponse{Error: ErrUnauthorized.Error()})
		return
	}
	if controller.uiBackup == nil {
		writeAppJSON(writer, http.StatusServiceUnavailable, appAPIResponse{Error: publicAppActionError(ErrTypedHandlesUnavailable, "backup-test")})
		return
	}
	body, err := decodeStrictJSON[backupRepositoryTestRequest](request)
	if err != nil {
		writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: "测试连接请求无效"})
		return
	}
	agentID := strings.TrimSpace(body.AgentID)
	if err := controller.requireOnlineAgent(request.Context(), agentID); err != nil {
		writeAppJSON(writer, appStatus(err), appAPIResponse{Error: publicAppActionError(err, "backup-test")})
		return
	}
	settings := controller.BackupSettingsSnapshot()
	var repo BackupS3Repository
	if repoID := strings.TrimSpace(body.RepositoryID); repoID != "" {
		saved, ok := settings.RepositoryByID(repoID)
		if !ok {
			if strings.TrimSpace(body.Endpoint) == "" && strings.TrimSpace(body.Bucket) == "" {
				writeAppJSON(writer, http.StatusNotFound, appAPIResponse{Error: publicAppActionError(ErrBackupRepositoryNotFound, "backup-test")})
				return
			}
		} else {
			repo = saved
		}
	}
	if strings.TrimSpace(body.Endpoint) != "" {
		repo.Endpoint = body.Endpoint
	}
	if strings.TrimSpace(body.Bucket) != "" {
		repo.Bucket = body.Bucket
	}
	if strings.TrimSpace(body.Region) != "" || strings.TrimSpace(body.Endpoint) != "" {
		repo.Region = body.Region
	}
	if strings.TrimSpace(body.Prefix) != "" || strings.TrimSpace(body.Endpoint) != "" {
		repo.Prefix = body.Prefix
	}
	repo = repo.Normalized()
	if err := validateBackupS3Endpoint(repo.Endpoint); err != nil {
		writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: backupValidationErrorMessage(err)})
		return
	}
	if repo.Region != "" && !backupS3RegionPattern.MatchString(repo.Region) {
		writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: "S3 Region 格式无效"})
		return
	}
	if !backupS3BucketPattern.MatchString(repo.Bucket) {
		writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: "S3 Bucket 名称无效"})
		return
	}
	if err := validateBackupS3Prefix(repo.Prefix); err != nil {
		writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: "S3 对象键前缀无效"})
		return
	}
	accessKey := strings.TrimSpace(body.AccessKeyID)
	secretKey := strings.TrimSpace(body.SecretAccessKey)
	if accessKey != "" || secretKey != "" {
		if !boundedText(accessKey, 128) || !boundedText(secretKey, 256) {
			writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: "请同时填写有效的 Access Key 和 Secret Key"})
			return
		}
		probeID, idErr := backupS3NewProbeSecretID()
		if idErr != nil {
			writeAppJSON(writer, http.StatusInternalServerError, appAPIResponse{Error: publicAppActionError(ErrOperationFailed, "backup-test")})
			return
		}
		probeRef, secretErr := controller.storeBackupS3Credentials(request.Context(), probeID, accessKey, secretKey, "")
		if secretErr != nil {
			writeAppJSON(writer, appStatus(secretErr), appAPIResponse{Error: publicAppActionError(secretErr, "backup-test")})
			return
		}
		defer controller.revokeBackupS3Credentials(request.Context(), probeRef)
		repo.CredentialsSecret = probeRef
	} else if !repo.CredentialsConfigured() {
		writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: publicAppActionError(ErrBackupS3CredentialsMissing, "backup-test")})
		return
	}
	if err := controller.uiBackup.TestS3Repository(request.Context(), agentID, repo); err != nil {
		writeAppJSON(writer, backupErrorStatus(err), appAPIResponse{Error: publicAppActionError(err, "backup-test")})
		return
	}
	okVal := true
	writeAppJSON(writer, http.StatusOK, appAPIResponse{Accepted: true, TestOK: &okVal})
}

func (controller *Controller) serveBackupRepositorySync(writer http.ResponseWriter, request *http.Request, repoID string) {
	if request.Method != http.MethodPost {
		writer.Header().Set("Allow", http.MethodPost)
		writeAppJSON(writer, http.StatusMethodNotAllowed, appAPIResponse{Error: "method not allowed"})
		return
	}
	if _, err := controller.uiIdentity(request); err != nil {
		writeAppJSON(writer, http.StatusForbidden, appAPIResponse{Error: ErrUnauthorized.Error()})
		return
	}
	if controller.uiBackup == nil {
		writeAppJSON(writer, http.StatusServiceUnavailable, appAPIResponse{Error: publicAppActionError(ErrTypedHandlesUnavailable, "backup-sync")})
		return
	}
	body, err := decodeStrictJSON[backupSyncRequest](request)
	if err != nil {
		writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: "远端同步请求无效"})
		return
	}
	settings := controller.BackupSettingsSnapshot()
	repo, ok := settings.RepositoryByID(repoID)
	if !ok {
		writeAppJSON(writer, http.StatusNotFound, appAPIResponse{Error: publicAppActionError(ErrBackupRepositoryNotFound, "backup-sync")})
		return
	}
	if !repo.CredentialsConfigured() {
		writeAppJSON(writer, http.StatusConflict, appAPIResponse{Error: publicAppActionError(ErrBackupS3CredentialsMissing, "backup-sync")})
		return
	}
	agentID := strings.TrimSpace(body.AgentID)
	if err := controller.requireOnlineAgent(request.Context(), agentID); err != nil {
		writeAppJSON(writer, appStatus(err), appAPIResponse{Error: publicAppActionError(err, "backup-sync")})
		return
	}
	result, err := controller.uiBackup.SyncS3Repository(withHostOperationKey(request.Context(), request.Header.Get(appOperationHeader)), agentID, repo)
	if err != nil {
		writeAppJSON(writer, backupErrorStatus(err), appAPIResponse{Error: publicAppActionError(err, "backup-sync")})
		return
	}
	projectedRecords := controller.projectBackupRecordViews(settings, result.Records)
	center := controller.projectBackupCenter(request.Context())
	writeAppJSON(writer, http.StatusOK, appAPIResponse{
		Accepted: true,
		BackupSync: &backupSyncView{
			RepositoryID: repo.ID,
			Added:        result.Added,
			Existing:     result.Existing,
			Skipped:      result.Skipped,
			Records:      projectedRecords,
		},
		BackupCenter: &center,
	})
}

func (controller *Controller) serveBackupRun(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodPost {
		writer.Header().Set("Allow", http.MethodPost)
		writeAppJSON(writer, http.StatusMethodNotAllowed, appAPIResponse{Error: "method not allowed"})
		return
	}
	if _, err := controller.uiIdentity(request); err != nil {
		writeAppJSON(writer, http.StatusForbidden, appAPIResponse{Error: ErrUnauthorized.Error()})
		return
	}
	if controller.uiBackup == nil {
		writeAppJSON(writer, http.StatusServiceUnavailable, appAPIResponse{Error: publicAppActionError(ErrTypedHandlesUnavailable, "backup-run")})
		return
	}
	body, err := decodeStrictJSON[backupRunRequest](request)
	if err != nil {
		writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: "备份请求无效"})
		return
	}
	appID := strings.TrimSpace(body.AppID)
	app, ok := controller.appByID(appID)
	if !ok {
		writeAppJSON(writer, http.StatusNotFound, appAPIResponse{Error: publicAppActionError(ErrBackupRunAppUnknown, "backup-run")})
		return
	}
	note := strings.TrimSpace(body.Note)
	if !validBackupNote(note) {
		writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: "备份备注最多 160 个字符，不能包含控制字符"})
		return
	}
	if body.KeepLast < 0 || body.KeepLast > MaxBackupKeepLast || body.MaxAgeDays < 0 || body.MaxAgeDays > MaxBackupAgeDays {
		writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: "备份保留策略参数无效"})
		return
	}
	if controller.isAppBusy(appID) {
		writeAppJSON(writer, http.StatusConflict, appAPIResponse{Error: "应用已有操作正在执行，请等待完成。"})
		return
	}
	settings := controller.BackupSettingsSnapshot()
	repo, repoErr := settings.ResolveRepository(body.RepositoryID)
	if repoErr != nil {
		writeAppJSON(writer, appStatus(repoErr), appAPIResponse{Error: publicAppActionError(repoErr, "backup-run")})
		return
	}
	if !repo.CredentialsConfigured() {
		writeAppJSON(writer, http.StatusConflict, appAPIResponse{Error: publicAppActionError(ErrBackupS3CredentialsMissing, "backup-run")})
		return
	}
	if err := controller.requireReadyAgent(request.Context(), app.AgentID); err != nil {
		writeAppJSON(writer, appStatus(err), appAPIResponse{Error: publicAppActionError(err, "backup-run")})
		return
	}
	if _, err := selectedBindPlans(app.Compose, body.HostBinds); err != nil {
		writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: "宿主机挂载选择无效，请刷新应用后重试"})
		return
	}
	task, err := controller.submitBackupRunTask(app, repo, note, ActivitySourceManual, body.StopForConsistency, body.HostBinds, BackupRetentionPolicy{
		KeepLast:   body.KeepLast,
		MaxAgeDays: body.MaxAgeDays,
	})
	if err != nil {
		status := backupErrorStatus(err)
		if errors.Is(err, ErrAppOperationInProgress) {
			status = http.StatusConflict
		}
		writeAppJSON(writer, status, appAPIResponse{Error: publicAppActionError(err, "backup-run")})
		return
	}
	writeAppJSON(writer, http.StatusAccepted, appAPIResponse{
		Accepted: true,
		Task:     &task,
	})
}

func (controller *Controller) serveBackupRestore(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodPost {
		writer.Header().Set("Allow", http.MethodPost)
		writeAppJSON(writer, http.StatusMethodNotAllowed, appAPIResponse{Error: "method not allowed"})
		return
	}
	if _, err := controller.uiIdentity(request); err != nil {
		writeAppJSON(writer, http.StatusForbidden, appAPIResponse{Error: ErrUnauthorized.Error()})
		return
	}
	if controller.uiBackup == nil {
		writeAppJSON(writer, http.StatusServiceUnavailable, appAPIResponse{Error: publicAppActionError(ErrTypedHandlesUnavailable, "backup-restore")})
		return
	}
	body, err := decodeStrictJSON[backupRestoreRequest](request)
	if err != nil {
		writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: "恢复请求无效"})
		return
	}
	recordID := strings.TrimSpace(body.RecordID)
	if !boundedText(recordID, 160) {
		writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: "备份记录标识无效"})
		return
	}
	targetAgentID := strings.TrimSpace(body.TargetAgentID)
	if err := controller.requireReadyAgent(request.Context(), targetAgentID); err != nil {
		writeAppJSON(writer, appStatus(err), appAPIResponse{Error: publicAppActionError(err, "backup-restore")})
		return
	}
	recordAppID := ""
	if rec, found, getErr := controller.uiBackup.GetBackup(request.Context(), recordID); getErr == nil && found {
		recordAppID = rec.AppID
		if _, exists := controller.appByID(recordAppID); exists {
			if strings.TrimSpace(body.Confirm) != recordAppID {
				writeAppJSON(writer, backupErrorStatus(ErrDeleteUnconfirmed), appAPIResponse{Error: publicAppActionError(ErrDeleteUnconfirmed, "backup-restore")})
				return
			}
			if controller.isAppBusy(recordAppID) {
				writeAppJSON(writer, http.StatusConflict, appAPIResponse{Error: "应用已有操作正在执行，请等待完成。"})
				return
			}
		}
	}
	opKey := request.Header.Get(appOperationHeader)
	task, err := controller.submitBackupRestoreTask(recordID, recordAppID, targetAgentID, body.Confirm, opKey)
	if err != nil {
		status := backupErrorStatus(err)
		if errors.Is(err, ErrAppOperationInProgress) {
			status = http.StatusConflict
		}
		writeAppJSON(writer, status, appAPIResponse{Error: publicAppActionError(err, "backup-restore")})
		return
	}
	writeAppJSON(writer, http.StatusAccepted, appAPIResponse{
		Accepted: true,
		Task:     &task,
	})
}

func (controller *Controller) submitBackupRestoreTask(recordID, appID, targetAgentID, confirm, opKey string) (ActivityRecord, error) {
	if controller == nil || controller.asyncJobs == nil || controller.uiBackup == nil {
		return ActivityRecord{}, ErrTypedHandlesUnavailable
	}
	generation := controller.lifecycleGeneration()
	settings := controller.BackupSettingsSnapshot()
	summary := "恢复备份 " + recordID
	if appID != "" {
		summary = "恢复应用 " + appID + " 至节点 " + targetAgentID
	}
	return controller.asyncJobs.Submit(asyncTaskSpec{
		Kind:       TaskKindBackupRestore,
		Source:     ActivitySourceManual,
		AppID:      appID,
		AgentID:    targetAgentID,
		Summary:    summary,
		LockAppID:  appID,
		Cancelable: true,
	}, func(taskCtx context.Context, rep *taskProgressReporter) error {
		runCtx := withHostOperationKey(taskCtx, opKey)
		var (
			restored App
			err      error
		)
		if optRuntime, ok := controller.uiBackup.(backupRestoreOptionsRuntime); ok {
			restored, err = optRuntime.RestoreBackupWithOptions(runCtx, recordID, targetAgentID, confirm, generation, settings, BackupRestoreOptions{
				OnStage: func(stage string, pct int, msg string) {
					rep.Update(stage, pct, msg)
				},
			})
		} else {
			rep.Update("restoring", 35, "正在下载并恢复应用备份")
			restored, err = controller.uiBackup.RestoreBackup(runCtx, recordID, targetAgentID, confirm, generation, settings)
		}
		if err != nil {
			return errors.New(publicAppActionError(err, "backup-restore"))
		}
		rep.Update("syncing", 90, "正在同步恢复后的应用状态")
		syncCtx := context.WithoutCancel(taskCtx)
		controller.syncRestoredAppInMemory(syncCtx, restored)
		listed, _ := controller.listHostHTTPRules(syncCtx, targetAgentID)
		probe := controller.observeSingleAppRuntime(syncCtx, restored, false)
		view := controller.appViewForWithRuntime(syncCtx, restored, listed, false, false, probe)
		controller.decorateBackupPanel(syncCtx, restored, &view)
		controller.decorateSingleAppMeta(syncCtx, &view)
		rep.SetApp(&view)
		rep.Update("completed", 100, fmt.Sprintf("应用 %s 已恢复到节点 %s", restored.ID, targetAgentID))
		return nil
	})
}

func (controller *Controller) syncRestoredAppInMemory(ctx context.Context, restored App) {
	if restored.ID == "" {
		return
	}
	if restored.Image == "" && strings.TrimSpace(restored.Compose) != "" {
		_ = restored.bindCompose()
	}
	_ = controller.upsertApp(ctx, restored)
	_ = controller.setAppRunning(ctx, restored.ID, true)
	controller.invalidateObservation(restored.ID)
	controller.allowImageObservation(restored.ID)
	controller.publishHTTPBackendOffers(ctx)
}

func (controller *Controller) serveBackupDelete(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodPost {
		writer.Header().Set("Allow", http.MethodPost)
		writeAppJSON(writer, http.StatusMethodNotAllowed, appAPIResponse{Error: "method not allowed"})
		return
	}
	if _, err := controller.uiIdentity(request); err != nil {
		writeAppJSON(writer, http.StatusForbidden, appAPIResponse{Error: ErrUnauthorized.Error()})
		return
	}
	if controller.uiBackup == nil {
		writeAppJSON(writer, http.StatusServiceUnavailable, appAPIResponse{Error: publicAppActionError(ErrTypedHandlesUnavailable, "backup-delete")})
		return
	}
	body, err := decodeStrictJSON[backupDeleteRequest](request)
	if err != nil {
		writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: "删除备份请求无效"})
		return
	}
	recordID := strings.TrimSpace(body.RecordID)
	if !boundedText(recordID, 160) {
		writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: "备份记录标识无效"})
		return
	}
	agentID := strings.TrimSpace(body.AgentID)
	if !body.LocalOnly && agentID != "" {
		if err := controller.requireOnlineAgent(request.Context(), agentID); err != nil {
			writeAppJSON(writer, appStatus(err), appAPIResponse{Error: publicAppActionError(err, "backup-delete")})
			return
		}
	}
	if err := controller.uiBackup.DeleteBackup(
		withHostOperationKey(request.Context(), request.Header.Get(appOperationHeader)),
		recordID, body.Confirm, agentID, body.LocalOnly, controller.BackupSettingsSnapshot(),
	); err != nil {
		writeAppJSON(writer, backupErrorStatus(err), appAPIResponse{Error: publicAppActionError(err, "backup-delete")})
		return
	}
	center := controller.projectBackupCenter(request.Context())
	writeAppJSON(writer, http.StatusOK, appAPIResponse{Accepted: true, BackupCenter: &center})
}

func backupValidationErrorMessage(err error) string {
	if err == nil {
		return ""
	}
	text := err.Error()
	switch {
	case strings.Contains(text, "repository id"):
		return "仓库标识仅支持小写字母、数字和连字符（1-48 位）"
	case strings.Contains(text, "repository name"):
		return "仓库名称不能为空且不超过 64 个字符"
	case strings.Contains(text, "endpoint"):
		return "S3 端点格式无效，仅支持 http:// 或 https:// 且不能包含路径、查询串或认证信息"
	case strings.Contains(text, "region"):
		return "S3 Region 格式无效"
	case strings.Contains(text, "bucket"):
		return "S3 Bucket 名称无效（仅支持小写字母、数字、点号和连字符，3-63 位）"
	case strings.Contains(text, "prefix"):
		return "S3 对象键前缀无效"
	case strings.Contains(text, "maximum"):
		return "S3 备份仓库数量已达上限（最多 16 个）"
	case strings.Contains(text, "duplicated"):
		return "已存在相同标识的 S3 备份仓库"
	default:
		return "S3 备份仓库配置无效"
	}
}

// retainedConfigDocument returns the host-injected config overlay of the live
// generation; an empty document falls back to the minimal apps overlay.
func (controller *Controller) retainedConfigDocument() []byte {
	controller.mu.Lock()
	defer controller.mu.Unlock()
	if len(controller.configDocument) == 0 {
		return []byte(`{"apps":[]}`)
	}
	return append([]byte(nil), controller.configDocument...)
}

// storeBackupS3Credentials writes S3 credentials into the Host scoped-secret
// store under secretID and returns the persistable reference JSON. Errors are
// sanitized: credential material never reaches a message.
func (controller *Controller) storeBackupS3Credentials(ctx context.Context, secretID, accessKey, secretKey, existing string) (string, error) {
	if controller.backupSecrets == nil {
		return "", ErrTypedHandlesUnavailable
	}
	instanceID, err := pluginsdk.PluginInstanceIDFromEnvironment()
	if err != nil {
		return "", ErrTypedHandlesUnavailable
	}
	encoded, err := json.Marshal(struct {
		AccessKeyID     string `json:"access_key_id"`
		SecretAccessKey string `json:"secret_access_key"`
	}{AccessKeyID: accessKey, SecretAccessKey: secretKey})
	if err != nil {
		return "", errors.New("备份凭证无效")
	}
	material, err := pluginsdk.NewManagedSecretMaterial(encoded)
	if err != nil {
		return "", errors.New("备份凭证无效")
	}
	defer material.Close()
	reference := pluginsdk.ScopedSecretReference{InstanceID: instanceID, ID: secretID, Scope: backupSecretScope}
	action := pluginsdk.ScopedSecretCreate
	if current, ok := decodeBackupS3Reference(existing); ok && current.InstanceID == instanceID && current.ID == secretID {
		reference.Version = current.Version
		action = pluginsdk.ScopedSecretRotate
	}
	request := pluginsdk.ScopedSecretRequest{
		Action: action, Reference: reference, Material: material,
		Binding: pluginsdk.ManagedBinding{InstanceID: instanceID, Generation: controller.backupS3Generation(), EntryID: instanceID},
	}
	if err := request.Validate(); err != nil {
		return "", errors.New("备份凭证无效")
	}
	response, err := controller.backupSecrets.ScopedSecret(ctx, request)
	if response.Material != nil {
		response.Material.Close()
	}
	if err != nil {
		return "", safeFailure(ErrOperationFailed, err)
	}
	if err := response.ValidateFor(request); err != nil {
		return "", ErrOperationFailed
	}
	persisted, err := json.Marshal(response.Reference)
	if err != nil {
		return "", ErrOperationFailed
	}
	return string(persisted), nil
}

// storeBackupS3RepoCredentials rotates an existing repository secret in place
// (using the existing ScopedSecretReference ID and Version) or allocates a
// fresh unique secret ID for a newly created repository.
func (controller *Controller) storeBackupS3RepoCredentials(ctx context.Context, repoID, accessKey, secretKey, existing string) (string, bool, error) {
	if controller.backupSecrets == nil {
		return "", false, ErrTypedHandlesUnavailable
	}
	instanceID, err := pluginsdk.PluginInstanceIDFromEnvironment()
	if err != nil {
		return "", false, ErrTypedHandlesUnavailable
	}
	if current, ok := decodeBackupS3Reference(existing); ok && current.InstanceID == instanceID {
		ref, err := controller.storeBackupS3Credentials(ctx, current.ID, accessKey, secretKey, existing)
		return ref, false, err
	}
	secretID, err := backupS3NewRepoSecretID(repoID)
	if err != nil {
		return "", false, ErrOperationFailed
	}
	ref, err := controller.storeBackupS3Credentials(ctx, secretID, accessKey, secretKey, "")
	return ref, err == nil, err
}

// revokeBackupS3Credentials best-effort revokes one scoped secret reference
// (used for transient pre-save test probes, deleted repositories, and failed
// repository saves). Cleanup failures never mask the primary operation result.
func (controller *Controller) revokeBackupS3Credentials(ctx context.Context, rawReference string) {
	if controller == nil || controller.backupSecrets == nil || strings.TrimSpace(rawReference) == "" {
		return
	}
	reference, ok := decodeBackupS3Reference(rawReference)
	if !ok {
		return
	}
	request := pluginsdk.ScopedSecretRequest{
		Action:    pluginsdk.ScopedSecretRevoke,
		Reference: reference,
		Binding:   pluginsdk.ManagedBinding{InstanceID: reference.InstanceID, Generation: controller.backupS3Generation(), EntryID: reference.InstanceID},
	}
	if request.Validate() != nil {
		return
	}
	revokeCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	response, _ := controller.backupSecrets.ScopedSecret(revokeCtx, request)
	if response.Material != nil {
		response.Material.Close()
	}
}

var yamlErrorLinePattern = regexp.MustCompile(`(?i)\bline\s+(\d+)\b`)

func (controller *Controller) serveComposeConvertRun(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodPost {
		writer.Header().Set("Allow", http.MethodPost)
		writeAppJSON(writer, http.StatusMethodNotAllowed, appAPIResponse{Error: "method not allowed"})
		return
	}
	if _, err := controller.uiIdentity(request); err != nil {
		writeAppJSON(writer, http.StatusForbidden, appAPIResponse{Error: ErrUnauthorized.Error()})
		return
	}
	body, err := decodeStrictJSONSingle[convertRunRequest](request)
	if err != nil {
		var maxBytesErr *http.MaxBytesError
		if errors.As(err, &maxBytesErr) {
			writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: "docker run 命令超过 1MiB 上限"})
			return
		}
		writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: "请求格式无效，请提供 JSON 格式的 docker run 命令"})
		return
	}
	result, err := ConvertDockerRun(body.Command)
	if err != nil {
		writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: err.Error()})
		return
	}
	_ = pluginsdk.WritePluginUIJSON(writer, http.StatusOK, result)
}

func decodeStrictJSONSingle[T any](request *http.Request) (T, error) {
	var body T
	decoder := json.NewDecoder(http.MaxBytesReader(nil, request.Body, MaxConfigBytes))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&body); err != nil {
		var zero T
		return zero, err
	}
	var trailing any
	if err := decoder.Decode(&trailing); !errors.Is(err, io.EOF) {
		var zero T
		return zero, errors.New("unexpected trailing JSON content")
	}
	return body, nil
}

func (controller *Controller) serveComposePreview(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodPost {
		writer.Header().Set("Allow", http.MethodPost)
		writeAppJSON(writer, http.StatusMethodNotAllowed, appAPIResponse{Error: "method not allowed"})
		return
	}
	if _, err := controller.uiIdentity(request); err != nil {
		writeAppJSON(writer, http.StatusForbidden, appAPIResponse{Error: ErrUnauthorized.Error()})
		return
	}
	body, err := decodeAppWrite(request)
	if err != nil {
		writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: ErrInvalidCompose.Error()})
		return
	}
	compose := body.Compose
	environment := body.Env
	agentID := strings.TrimSpace(body.AgentID)
	generation := controller.lifecycleGeneration()
	existing, hasExisting := App{}, false
	if body.ID != "" {
		existing, hasExisting = controller.appByID(body.ID)
	}
	if agentID == "" && hasExisting {
		agentID = existing.AgentID
	}
	if strings.TrimSpace(compose) == "" {
		if !hasExisting {
			writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: ErrInvalidCompose.Error()})
			return
		}
		compose = existing.Compose
		generation = existing.Generation
		if environment == "" {
			environment = existing.Env
		}
	}
	variables := AnalyzeComposeVariables(compose, environment)
	yamlErr := diagnoseComposeYAML(compose)
	var lintFindings []ComposeLintFinding
	var conflicts []portConflictView
	var engineCheck *ComposeEngineCheckResult
	if yamlErr == nil {
		lintFindings = LintComposeDocument(compose, environment)
		if agentID != "" {
			conflicts = controller.detectPortConflicts(request.Context(), agentID, body.ID, compose, environment)
			if controller.uiComposeConfigCheck != nil {
				checkCtx, cancel := context.WithTimeout(request.Context(), defaultEngineProbeTimeout)
				res, checkErr := callReadWithBoundedRetry(checkCtx, defaultEngineRetryDelay, defaultEngineRetryMinBudget, func(ctx context.Context) (ComposeEngineCheckResult, error) {
					attempt, cancelAttempt := context.WithTimeout(ctx, 9*time.Second)
					defer cancelAttempt()
					return controller.uiComposeConfigCheck.CheckComposeConfig(attempt, agentID, compose, environment)
				})
				cancel()
				if checkErr == nil {
					engineCheck = &res
				} else {
					engineCheck = &ComposeEngineCheckResult{
						Supported:         false,
						Valid:             true,
						UnsupportedReason: "check_unavailable",
					}
				}
			}
		}
	}
	preview, err := PreviewComposeDocument(body.ID, generation, compose, "")
	if err != nil {
		writeAppJSON(writer, appStatus(err), appAPIResponse{
			Error:              publicAppActionError(err, "preview"),
			YAMLError:          yamlErr,
			PortConflicts:      conflicts,
			Variables:          variables,
			LintFindings:       lintFindings,
			ComposeEngineCheck: engineCheck,
		})
		return
	}
	writeAppJSON(writer, http.StatusOK, appAPIResponse{
		Preview:            projectRiskPreview(preview),
		PortConflicts:      conflicts,
		Variables:          variables,
		LintFindings:       lintFindings,
		ComposeEngineCheck: engineCheck,
		Access:             projectedAppAccess(request),
	})
}

func diagnoseComposeYAML(document string) *composeYAMLErrorView {
	if strings.TrimSpace(document) == "" {
		return &composeYAMLErrorView{Message: "Compose YAML 不能为空"}
	}
	nodeDecoder := yaml.NewDecoder(bytes.NewReader([]byte(document)))
	var root yaml.Node
	if err := nodeDecoder.Decode(&root); err != nil {
		if errors.Is(err, io.EOF) {
			return &composeYAMLErrorView{Message: "Compose YAML 不能为空"}
		}
		return yamlErrorViewFromErr(err)
	}
	var extra yaml.Node
	if err := nodeDecoder.Decode(&extra); !errors.Is(err, io.EOF) {
		if err != nil {
			return yamlErrorViewFromErr(err)
		}
		return &composeYAMLErrorView{
			Line:    extra.Line,
			Column:  extra.Column,
			Message: "不支持多个 YAML 文档，请仅保留单个 Compose 定义",
		}
	}

	docDecoder := yaml.NewDecoder(bytes.NewReader([]byte(document)))
	var file composeDocument
	if err := docDecoder.Decode(&file); err != nil {
		return yamlErrorViewFromErr(err)
	}
	if len(file.Services) == 0 {
		return &composeYAMLErrorView{Message: "Compose 缺少 services 服务定义"}
	}
	if len(file.Services) > MaxComposeServices {
		return &composeYAMLErrorView{Message: fmt.Sprintf("Compose 服务数量超过上限（最多 %d 个）", MaxComposeServices)}
	}
	return nil
}

func yamlErrorViewFromErr(err error) *composeYAMLErrorView {
	if err == nil {
		return nil
	}
	line := 0
	column := 0
	message := ""
	var loadErr *yaml.LoadError
	var loadErrs *yaml.LoadErrors
	if errors.As(err, &loadErr) && loadErr != nil {
		line = loadErr.Mark.Line
		column = loadErr.Mark.Column
		message = loadErr.Message
	} else if errors.As(err, &loadErrs) && loadErrs != nil && len(loadErrs.Errors) > 0 && loadErrs.Errors[0] != nil {
		line = loadErrs.Errors[0].Mark.Line
		column = loadErrs.Errors[0].Mark.Column
		message = loadErrs.Errors[0].Message
	}
	if message == "" {
		message = err.Error()
	}
	if line == 0 {
		if match := yamlErrorLinePattern.FindStringSubmatch(err.Error()); len(match) == 2 {
			if parsed, parseErr := strconv.Atoi(match[1]); parseErr == nil && parsed > 0 {
				line = parsed
			}
		}
	}
	message = sanitizePublicText(message)
	if message == "" {
		message = "Compose YAML 语法错误"
	}
	return &composeYAMLErrorView{
		Line:    line,
		Column:  column,
		Message: message,
	}
}

func (controller *Controller) detectPortConflicts(ctx context.Context, agentID, currentAppID, compose, environment string) []portConflictView {
	agentID = strings.TrimSpace(agentID)
	if agentID == "" || strings.TrimSpace(compose) == "" {
		return nil
	}
	candidatePorts := composePublishedPortsWithEnv(compose, environment)
	if len(candidatePorts) == 0 {
		return nil
	}
	candidateSet := make(map[uint16]struct{}, len(candidatePorts))
	for _, port := range candidatePorts {
		candidateSet[port] = struct{}{}
	}
	apps := controller.Apps()
	var conflicts []portConflictView
	for _, other := range apps {
		if other.AgentID != agentID {
			continue
		}
		if currentAppID != "" && other.ID == currentAppID {
			continue
		}
		otherPorts := composePublishedPortsWithEnv(other.Compose, other.Env)
		if len(otherPorts) == 0 {
			continue
		}
		status, running := controller.cachedAppPortConflictStatus(ctx, other)
		for _, port := range otherPorts {
			if _, ok := candidateSet[port]; !ok {
				continue
			}
			conflicts = append(conflicts, portConflictView{
				Port:    port,
				AppID:   other.ID,
				Status:  status,
				Running: running,
			})
		}
	}
	if controller.uiUnmanaged != nil {
		managedIDs := make([]string, 0, len(apps))
		for _, app := range apps {
			if app.AgentID == agentID {
				managedIDs = append(managedIDs, app.ID)
			}
		}
		if discovered, err := controller.ObserveUnmanagedContainersCached(ctx, controller.uiUnmanaged, agentID, managedIDs, false); err == nil {
			type unmanagedConflictKey struct {
				port uint16
				name string
			}
			seenUnmanaged := map[unmanagedConflictKey]struct{}{}
			for _, group := range discovered.Groups {
				if len(group.Containers) > 0 {
					for _, c := range group.Containers {
						if !isActiveContainerState(c.State) {
							continue
						}
						label := strings.TrimSpace(c.Name)
						if label == "" {
							label = strings.TrimSpace(group.Name)
						}
						if label == "" {
							label = strings.TrimSpace(c.ID)
						}
						for _, p := range c.Ports {
							if p.HostPort == 0 {
								continue
							}
							if _, ok := candidateSet[p.HostPort]; !ok {
								continue
							}
							key := unmanagedConflictKey{port: p.HostPort, name: label}
							if _, dup := seenUnmanaged[key]; dup {
								continue
							}
							seenUnmanaged[key] = struct{}{}
							conflicts = append(conflicts, portConflictView{
								Port:      p.HostPort,
								AppID:     label,
								Status:    OpsStatusRunning,
								Running:   true,
								Unmanaged: true,
							})
						}
					}
					continue
				}
				if group.RunningCount > 0 {
					label := strings.TrimSpace(group.Name)
					if label == "" {
						label = strings.TrimSpace(group.SuggestedAppID)
					}
					if label == "" {
						label = strings.TrimSpace(group.Key)
					}
					for _, port := range group.PublishedPorts {
						if _, ok := candidateSet[port]; !ok {
							continue
						}
						key := unmanagedConflictKey{port: port, name: label}
						if _, dup := seenUnmanaged[key]; dup {
							continue
						}
						seenUnmanaged[key] = struct{}{}
						conflicts = append(conflicts, portConflictView{
							Port:      port,
							AppID:     label,
							Status:    OpsStatusRunning,
							Running:   true,
							Unmanaged: true,
						})
					}
				}
			}
		}
	}
	if len(conflicts) == 0 {
		return nil
	}
	sort.Slice(conflicts, func(i, j int) bool {
		if conflicts[i].Port != conflicts[j].Port {
			return conflicts[i].Port < conflicts[j].Port
		}
		if conflicts[i].Unmanaged != conflicts[j].Unmanaged {
			return !conflicts[i].Unmanaged
		}
		return conflicts[i].AppID < conflicts[j].AppID
	})
	return conflicts
}

func (controller *Controller) cachedAppPortConflictStatus(ctx context.Context, app App) (string, bool) {
	running := controller.appIsRunning(app.ID)
	var deployment Deployment
	if controller.uiRollout.Store != nil {
		if record, ok, err := controller.uiRollout.Store.Load(ctx, app.ID); err == nil && ok {
			deployment = record.Value
		}
	}
	controller.mu.Lock()
	cached, hasCached := controller.runtimeCachedLocked(app)
	controller.mu.Unlock()
	if hasCached && cached.HasSuccess {
		status, _ := deriveAppRuntimeStatus(cached.Observation.Services, running, deployment)
		if status != "" {
			return status, status == OpsStatusRunning || status == OpsStatusPartialAnomaly || status == OpsStatusPublishing
		}
	}
	status := ProjectPopularStatus(appLifecycleStatus(running, false, deployment))
	return status, status == OpsStatusRunning || status == OpsStatusPublishing
}

func composePublishedPortsWithEnv(document, environment string) []uint16 {
	if document == "" {
		return nil
	}
	var file composeDocument
	if err := yaml.Unmarshal([]byte(document), &file); err != nil || len(file.Services) == 0 {
		return nil
	}
	envValues := parseComposeEnvironment(environment)
	var ports []uint16
	for _, service := range file.Services {
		ports = mergePorts(ports, publishedPortsFromYAMLWithEnv(service.Ports, envValues))
	}
	return ports
}

func publishedPortsFromYAMLWithEnv(value any, env map[string]string) []uint16 {
	switch typed := value.(type) {
	case nil:
		return nil
	case []any:
		var ports []uint16
		for _, item := range typed {
			ports = mergePorts(ports, publishedPortsFromYAMLWithEnv(item, env))
		}
		return ports
	case []string:
		var ports []uint16
		for _, item := range typed {
			ports = mergePorts(ports, publishedPortsFromYAMLWithEnv(item, env))
		}
		return ports
	case map[string]any:
		if rawStr, ok := typed["published"].(string); ok {
			return publishedFieldPort(interpolateComposePortValue(rawStr, env))
		}
		return publishedFieldPort(typed["published"])
	case map[any]any:
		if rawStr, ok := typed["published"].(string); ok {
			return publishedFieldPort(interpolateComposePortValue(rawStr, env))
		}
		return publishedFieldPort(typed["published"])
	case string:
		resolved := interpolateComposePortValue(typed, env)
		if port, ok := parsePublishMapping(resolved); ok {
			return []uint16{port}
		}
		return nil
	default:
		return nil
	}
}

func writeRiskDenied(writer http.ResponseWriter, preview RiskPreview, err error, action string) {
	writeAppJSON(writer, appStatus(err), appAPIResponse{
		Error:   publicAppActionError(err, action),
		Preview: projectRiskPreview(preview),
	})
}

func projectRiskPreview(preview RiskPreview) *riskPreviewView {
	if preview.Digest == "" && len(preview.Items) == 0 {
		return nil
	}
	items := make([]riskItemView, 0, len(preview.Items))
	for _, item := range preview.Items {
		items = append(items, riskItemView{Kind: string(item.Kind), Target: item.Target})
	}
	if len(items) == 0 {
		items = nil
	}
	return &riskPreviewView{Digest: preview.Digest, Items: items}
}

func writeAppJSON(writer http.ResponseWriter, status int, payload appAPIResponse) {
	_ = pluginsdk.WritePluginUIJSON(writer, status, payload)
}

func writeAppJSONConditional(writer http.ResponseWriter, request *http.Request, status int, payload appAPIResponse) {
	if status != http.StatusOK || request == nil || (request.Method != http.MethodGet && request.Method != http.MethodHead) {
		writeAppJSON(writer, status, payload)
		return
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		writeAppJSON(writer, status, payload)
		return
	}
	sum := sha256.Sum256(raw)
	etag := `W/"` + hex.EncodeToString(sum[:12]) + `"`
	writer.Header().Set("ETag", etag)
	if match := strings.TrimSpace(request.Header.Get("If-None-Match")); match != "" && (match == etag || match == strings.TrimPrefix(etag, "W/")) {
		writer.Header().Set("Cache-Control", "no-cache")
		writer.WriteHeader(http.StatusNotModified)
		return
	}
	writer.Header().Set("Content-Type", "application/json; charset=utf-8")
	writer.Header().Set("Cache-Control", "no-store")
	writer.WriteHeader(status)
	if request.Method != http.MethodHead {
		_, _ = writer.Write(raw)
	}
}

func appStatus(err error) int {
	switch {
	case errors.Is(err, errImageCandidateUnavailable), errors.Is(err, ErrReconcilePending):
		return http.StatusConflict
	case errors.Is(err, ErrUnauthorized):
		return http.StatusForbidden
	case errors.Is(err, ErrDeleteUnconfirmed), errors.Is(err, ErrEmptyIngressDomain), errors.Is(err, ErrEmptyHTTPRuleRef), errors.Is(err, ErrUnknownHTTPRule), errors.Is(err, ErrInvalidCompose), errors.Is(err, ErrInvalidAdoptSource), errors.Is(err, ErrMissingComposeImage), errors.Is(err, ErrMissingComposeVariable), errors.Is(err, ErrNoPublishedPort), errors.Is(err, ErrUnknownService), errors.Is(err, ErrInvalidPreview), errors.Is(err, errWorkspaceFilePath), errors.Is(err, ErrBackupRecordInvalid), errors.Is(err, ErrBoundExceeded), errors.Is(err, ErrInvalidLogOptions), errors.Is(err, ErrInvalidServiceAction):
		return http.StatusBadRequest
	case errors.Is(err, ErrBackupRecordUnknown), errors.Is(err, ErrBackupRunAppUnknown), errors.Is(err, ErrBackupRepositoryNotFound):
		return http.StatusNotFound
	case errors.Is(err, ErrAgentOffline), errors.Is(err, ErrAppAgentConflict), errors.Is(err, ErrTargetAppAlreadyExists), errors.Is(err, ErrBackupDestinationUnconfigured), errors.Is(err, ErrBackupRunBusy), errors.Is(err, ErrBackupS3Unconfigured), errors.Is(err, ErrBackupS3CredentialsMissing):
		return http.StatusConflict
	case errors.Is(err, ErrEngineNotReady), errors.Is(err, ErrTypedHandlesUnavailable):
		return http.StatusServiceUnavailable
	case errors.Is(err, ErrHTTPRuleListFailed):
		return http.StatusBadGateway
	default:
		return http.StatusInternalServerError
	}
}

func backupErrorStatus(err error) int {
	if err == nil {
		return http.StatusOK
	}
	switch {
	case errors.Is(err, ErrUnauthorized):
		return http.StatusForbidden
	case errors.Is(err, ErrDeleteUnconfirmed), errors.Is(err, ErrBackupRecordInvalid), errors.Is(err, ErrBoundExceeded), errors.Is(err, ErrInvalidCompose):
		return http.StatusBadRequest
	case errors.Is(err, ErrBackupRecordUnknown), errors.Is(err, ErrBackupRunAppUnknown), errors.Is(err, ErrBackupRepositoryNotFound):
		return http.StatusNotFound
	case errors.Is(err, ErrAgentOffline), errors.Is(err, ErrAppAgentConflict), errors.Is(err, ErrTargetAppAlreadyExists), errors.Is(err, ErrBackupDestinationUnconfigured), errors.Is(err, ErrBackupRunBusy), errors.Is(err, ErrBackupS3Unconfigured), errors.Is(err, ErrBackupS3CredentialsMissing):
		return http.StatusConflict
	case errors.Is(err, ErrEngineNotReady):
		return http.StatusServiceUnavailable
	}
	// Check closed plugin-owned backup stage strings BEFORE falling back to
	// ErrTypedHandlesUnavailable -> 503, because hostCapabilityRuntime wraps
	// closed agent backup errors with Class=ErrTypedHandlesUnavailable.
	text := err.Error()
	switch {
	case strings.Contains(text, s3StageUnconfigured), strings.Contains(text, s3StageMissingCredential):
		return http.StatusConflict
	case strings.Contains(text, s3StageInvalidEndpoint), strings.Contains(text, s3StageInvalidConfig),
		strings.Contains(text, backupRunStageNoteInvalid), strings.Contains(text, backupRunStageAppInvalid),
		strings.Contains(text, backupRunStageConflict), strings.Contains(text, backupRunStageStagingSource),
		strings.Contains(text, backupRunStageVolumeLimit), strings.Contains(text, backupRunStageVolumeInvalid),
		strings.Contains(text, backupRunStageUnmanagedBind), strings.Contains(text, backupPackStageInvalid),
		strings.Contains(text, backupRestoreFaceStageInvalid):
		return http.StatusBadRequest
	case strings.Contains(text, s3StageUnavailable):
		return http.StatusServiceUnavailable
	case strings.Contains(text, s3StageCredentialRejected), strings.Contains(text, s3StageAccessDenied),
		strings.Contains(text, s3StageBucketMissing), strings.Contains(text, s3StageObjectMissing),
		strings.Contains(text, s3StageEndpointUnreachable), strings.Contains(text, s3StageTimeout),
		strings.Contains(text, s3StagePartFailed), strings.Contains(text, s3StageChecksum),
		strings.Contains(text, s3StageCredentialUnread), strings.Contains(text, s3StageInvalidCredential),
		strings.Contains(text, s3StageLocalFile), strings.Contains(text, s3StageFailed),
		strings.Contains(text, backupRestoreFaceStageCorrupt), strings.Contains(text, backupRestoreFaceStageChecksum),
		strings.Contains(text, backupRestoreFaceStageWorkspace), strings.Contains(text, backupRestoreFaceStageVolume),
		strings.Contains(text, backupRestoreFaceStageRetrieve), strings.Contains(text, backupRestoreStageCorrupt),
		strings.Contains(text, backupRestoreStageChecksum), strings.Contains(text, backupRestoreStageWorkspace),
		strings.Contains(text, backupRestoreStageVolume), strings.Contains(text, backupRestoreStageRetrieve),
		strings.Contains(text, backupRestoreStageApply), strings.Contains(text, backupRestoreStageStart),
		strings.Contains(text, backupRestoreStageAdopt), strings.Contains(text, backupPackStageArchiveMissing),
		strings.Contains(text, backupPackStageArtifactFailed), strings.Contains(text, backupPackStageUnavailable),
		strings.Contains(text, backupDeleteStageDestination), strings.Contains(text, backupDeleteStageRecord),
		strings.Contains(text, backupRunStageRecordStore):
		return http.StatusBadGateway
	}
	return appStatus(err)
}

func publicAppError(err error) string {
	switch {
	case errors.Is(err, ErrUnauthorized):
		return ErrUnauthorized.Error()
	case errors.Is(err, ErrDeleteUnconfirmed):
		return ErrDeleteUnconfirmed.Error()
	case errors.Is(err, ErrEmptyIngressDomain):
		return ErrEmptyIngressDomain.Error()
	case errors.Is(err, ErrEmptyHTTPRuleRef):
		return ErrEmptyHTTPRuleRef.Error()
	case errors.Is(err, ErrUnknownHTTPRule):
		return ErrUnknownHTTPRule.Error()
	case errors.Is(err, ErrHTTPRuleListFailed):
		return appendPublicCause("HTTP 规则列表对账失败，请刷新页面后重试", err)
	case errors.Is(err, ErrInvalidCompose), errors.Is(err, ErrMissingComposeImage):
		return err.Error()
	case errors.Is(err, ErrInvalidAdoptSource):
		return ErrInvalidCompose.Error()
	case errors.Is(err, ErrMissingComposeVariable):
		return err.Error()
	case errors.Is(err, ErrNoPublishedPort):
		return ErrNoPublishedPort.Error()
	case errors.Is(err, ErrUnknownService):
		return ErrUnknownService.Error()
	case errors.Is(err, ErrInvalidPreview):
		return ErrInvalidPreview.Error()
	case errors.Is(err, ErrBackupDestinationUnconfigured):
		return "尚未配置 S3 备份仓库，请先在备份中心添加仓库"
	case errors.Is(err, ErrBackupRepositoryNotFound):
		return "指定的 S3 备份仓库不存在或已被删除"
	case errors.Is(err, errImageCandidateUnavailable):
		return errImageCandidateUnavailable.Error()
	case errors.Is(err, ErrReconcilePending):
		return "应用的发布记录正在恢复，请刷新详情查看进度"
	case errors.Is(err, ErrBackupRunBusy):
		return "该应用正在备份中，请等待当前备份完成"
	case errors.Is(err, ErrBackupRecordUnknown):
		return "备份记录不存在，请刷新列表"
	case errors.Is(err, ErrBackupRecordInvalid):
		return "备份记录格式无效"
	case errors.Is(err, ErrBackupRunAppUnknown):
		return "应用不存在，无法发起备份"
	case errors.Is(err, ErrBackupS3Unconfigured):
		return "S3 备份仓库端点或 Bucket 未配置"
	case errors.Is(err, ErrBackupS3CredentialsMissing):
		return "S3 备份仓库凭证未配置"
	case errors.Is(err, errWorkspaceFilePath):
		return errWorkspaceFilePath.Error()
	case errors.Is(err, ErrEngineNotReady):
		return ErrEngineNotReady.Error()
	case errors.Is(err, ErrAgentOffline):
		return ErrAgentOffline.Error()
	case errors.Is(err, ErrAppAgentConflict):
		return ErrAppAgentConflict.Error()
	case errors.Is(err, ErrTypedHandlesUnavailable):
		return "读取目标 Agent 的 Docker 状态失败，请确认 Agent 在线并重试"
	default:
		return ErrOperationFailed.Error()
	}
}

func backupPublicMessage(err error, action string) string {
	if err == nil {
		return ""
	}
	if errors.Is(err, ErrDeleteUnconfirmed) {
		switch action {
		case "backup-restore":
			return "覆盖现有同名应用前，请输入应用 ID 确认"
		case "backup-delete":
			return "删除备份前，请输入应用 ID 确认"
		}
	}
	if errors.Is(err, ErrAgentOffline) {
		return "请选择或等待在线节点后重试"
	}
	if errors.Is(err, ErrEngineNotReady) {
		return "目标节点 Docker 未就绪，请检查 Docker 状态后重试"
	}
	text := err.Error()
	switch {
	case strings.Contains(text, s3StageUnconfigured):
		return "S3 备份仓库端点或 Bucket 未配置"
	case strings.Contains(text, s3StageMissingCredential):
		return "S3 备份仓库凭证未配置"
	case strings.Contains(text, s3StageCredentialRejected):
		return "S3 凭证被拒绝，请检查 Access Key 与 Secret Key"
	case strings.Contains(text, s3StageAccessDenied):
		return "S3 访问被拒绝，请检查 Bucket 与前缀读写权限"
	case strings.Contains(text, s3StageBucketMissing):
		return "目标 Bucket 不存在，请检查 Bucket 名称与 Region"
	case strings.Contains(text, s3StageObjectMissing):
		return "远端 S3 备份对象不存在"
	case strings.Contains(text, s3StageEndpointUnreachable):
		return "无法连接到 S3 端点，请检查地址、端口及节点网络"
	case strings.Contains(text, s3StageInvalidEndpoint):
		return "S3 端点格式无效，仅支持 http:// 或 https:// 且不能包含路径"
	case strings.Contains(text, s3StageInvalidConfig):
		return "S3 仓库配置无效，请检查 Bucket、Prefix 或 Region"
	case strings.Contains(text, s3StageInvalidCredential), strings.Contains(text, s3StageCredentialUnread):
		return "S3 凭证读取失败，请重新填写凭证后重试"
	case strings.Contains(text, s3StagePartFailed):
		return "S3 分片上传中途失败，请检查网络稳定性后重试"
	case strings.Contains(text, s3StageChecksum):
		return "S3 备份产物校验和不匹配"
	case strings.Contains(text, s3StageTimeout):
		return "S3 操作超时，请检查节点网络与端点响应"
	case strings.Contains(text, s3StageLocalFile):
		return "目标节点应用工作区备份文件不可用"
	case strings.Contains(text, s3StageUnavailable):
		return "宿主凭证服务不可用，请确认插件宿主连接后重试"
	case strings.Contains(text, "backup-s3 ") && strings.Contains(text, s3StageFailed):
		return "S3 操作失败，请检查仓库配置与服务端状态"
	case strings.Contains(text, backupRunStageNoteInvalid):
		return "备份备注最多 160 个字符，不能包含控制字符"
	case strings.Contains(text, backupRunStageConflict):
		return "Compose 挂载卷归档名称冲突，无法打包"
	case strings.Contains(text, backupRunStageStagingSource):
		return "Compose 相对挂载路径不能指向内部暂存目录"
	case strings.Contains(text, backupRunStageVolumeLimit):
		return "Compose 备份卷数量超过上限"
	case strings.Contains(text, backupRunStageVolumeInvalid), strings.Contains(text, backupRunStageUnmanagedBind):
		return "Compose 卷定义不支持备份"
	case strings.Contains(text, "consistency probe"):
		return "无法确认应用运行状态，已中止停服备份，请检查节点连接及容器状态"
	case strings.Contains(text, "managed bind archive"):
		return "挂载归档失败，请核对应用的实际挂载、节点版本和磁盘空间"
	case strings.Contains(text, "host mount selection"):
		return "宿主机挂载已变化，请重新选择备份范围"
	case strings.Contains(text, "volume archive"):
		return "卷归档失败，请检查目标节点的 Docker 与命名卷状态"
	case strings.Contains(text, backupPackStageArchiveMissing):
		return "卷归档暂存文件缺失，备份打包失败"
	case strings.Contains(text, backupPackStageArtifactFailed):
		return "生成备份归档文件失败，请检查节点磁盘空间"
	case strings.Contains(text, backupPackStageUnavailable):
		return "目标节点应用工作区不可用，备份打包失败"
	case strings.Contains(text, backupPackStageInvalid):
		return "备份打包请求无效"
	case strings.Contains(text, "backup run failed at pack"), strings.Contains(text, "backup pack failed"):
		return "备份打包失败，请检查应用工作区与磁盘空间"
	case strings.Contains(text, "backup run failed at metadata"):
		return "写入 S3 备份元数据失败，已回滚远端产物"
	case strings.Contains(text, "backup run failed at upload"):
		return "上传备份产物到 S3 失败，请检查仓库配置与节点网络"
	case strings.Contains(text, backupRunStageRecordStore):
		return "备份记录保存失败，已尝试回滚远端产物"
	case errors.Is(err, ErrTargetAppAlreadyExists):
		return "目标应用 ID 已存在，请更换其他名称"
	case strings.Contains(text, backupRestoreStageChecksum), strings.Contains(text, backupRestoreFaceStageChecksum):
		return "备份产物校验失败，文件可能已损坏或与记录不符"
	case strings.Contains(text, backupRestoreStageCorrupt), strings.Contains(text, backupRestoreFaceStageCorrupt):
		return "备份归档文件已损坏或应用 ID 不匹配"
	case strings.Contains(text, backupRestoreStageWorkspace), strings.Contains(text, backupRestoreFaceStageWorkspace):
		return "目标节点重建应用工作区失败"
	case strings.Contains(text, backupRestoreStageVolume), strings.Contains(text, backupRestoreFaceStageVolume):
		return "目标节点恢复命名卷失败"
	case strings.Contains(text, backupRestoreFaceStageInvalid):
		return "备份恢复请求无效"
	case strings.Contains(text, backupRestoreStageRetrieve), strings.Contains(text, backupRestoreFaceStageRetrieve):
		return "从 S3 获取备份产物失败，请检查仓库配置与对象是否存在"
	case strings.Contains(text, backupRestoreStageApply):
		return "目标节点应用 Compose 配置失败"
	case strings.Contains(text, backupRestoreStageStart):
		return "目标节点启动恢复后的应用失败"
	case strings.Contains(text, backupRestoreStageAdopt):
		return "恢复已完成，但保存应用托管状态失败"
	case strings.Contains(text, backupDeleteStageDestination):
		return "删除远端 S3 备份对象失败，本地记录已保留"
	case strings.Contains(text, backupDeleteStageRecord):
		return "远端备份对象已删除，但移除本地记录失败，可重试删除"
	default:
		return ""
	}
}

func publicAppActionError(err error, action string) string {
	if errors.Is(err, ErrHTTPRuleListFailed) {
		return appendPublicCause("HTTP 规则列表对账失败，请刷新页面后重试", err)
	}
	if action == "files" || action == "files/download" {
		if msg := filesPublicMessage(err); msg != "" {
			return msg
		}
	}
	if strings.HasPrefix(action, "backup-") {
		if msg := backupPublicMessage(err, action); msg != "" {
			return msg
		}
	}
	if action == "disk-cleanup" && errors.Is(err, ErrTypedHandlesUnavailable) {
		return diskCleanupUnavailableMessage
	}
	if !errors.Is(err, ErrOperationFailed) && !errors.Is(err, ErrTypedHandlesUnavailable) {
		return publicAppError(err)
	}
	staged := ""
	switch action {
	case "engine":
		staged = "读取目标 Agent 的 Docker 状态失败，请确认 Agent 在线并重试"
	case "image-remove":
		staged = "节点未确认镜像移除结果，请检查 Agent 任务通道并刷新镜像列表"
	case "deploy":
		if errors.Is(err, ErrTypedHandlesUnavailable) && publicCause(err) == "" {
			return "Docker Compose 部署未获节点确认，请检查 Agent 任务通道与部署进度，避免重复提交"
		}
		staged = "Docker Compose 部署失败，请检查镜像、.env 必填变量和目标 Agent 的 Docker 状态"
	case "persist":
		staged = "Docker 操作已完成，但应用状态保存失败，请刷新页面后重试"
	case "start":
		staged = "启动应用失败，请检查目标 Agent 的 Docker 状态和 Compose 服务"
	case "stop":
		staged = "停止应用失败，请检查目标 Agent 的 Docker 状态和 Compose 服务"
	case "restart":
		staged = "重启应用失败，请检查目标 Agent 的 Docker 状态和 Compose 服务"
	case "delete":
		staged = "删除应用失败，请检查目标 Agent 的 Docker 状态和 Compose 工作目录"
	case "delete-after-rules":
		staged = "入口规则已按宿主结果删除，但应用仍在。请刷新后重试删除应用"
	case "update":
		staged = "更新应用失败，请检查镜像拉取结果和目标 Agent 的 Docker 状态"
	case "rollback":
		staged = "回滚应用失败，请检查上一版本是否仍可用和目标 Agent 的 Docker 状态"
	case "http-rule":
		staged = "HTTP 规则创建失败，请检查域名冲突、发布端口和目标 Agent 状态"
	case "http-rule-delete":
		staged = "HTTP 规则删除失败，请检查规则是否仍存在和目标 Agent 状态"
	case "http-rule-list":
		staged = "HTTP 规则列表对账失败，请刷新页面后重试"
	case "logs":
		staged = "读取 Docker Compose 日志失败，请检查服务名和目标 Agent 状态"
	case "files", "files/download":
		staged = "工作区文件操作失败，请检查相对路径和目标 Agent 状态"
	case "disk-cleanup":
		staged = "清理节点磁盘失败，请检查目标 Agent 的 Docker 状态"
	case "backup-run":
		staged = "发起备份失败，请检查 S3 备份仓库配置与目标节点状态"
	case "backup-delete":
		staged = "删除备份失败，请检查 S3 备份仓库可达性后重试"
	case "backup-restore":
		staged = "恢复备份失败，请检查备份产物完整性与目标节点状态"
	case "backup-settings":
		staged = "保存 S3 备份仓库配置失败，请检查表单内容与宿主连接"
	case "backup-test":
		staged = "S3 仓库连接测试失败，请检查端点、凭证与节点网络"
	case "backup-sync":
		staged = "同步远端 S3 备份失败，请检查仓库配置与节点网络"
	default:
		return ErrOperationFailed.Error()
	}
	return appendPublicCause(staged, err)
}

func filesCallError(err error) error {
	if err == nil {
		return nil
	}
	if filesPublicMessage(err) != "" || errors.Is(err, ErrAgentOffline) || errors.Is(err, ErrTypedHandlesUnavailable) || errors.Is(err, ErrEngineNotReady) || errors.Is(err, errWorkspaceFilePath) || errors.Is(err, ErrBoundExceeded) {
		return err
	}
	return safeFailure(ErrOperationFailed, err)
}

func filesPublicMessage(err error) string {
	if err == nil {
		return ""
	}
	if errors.Is(err, errWorkspaceFilePath) {
		return errWorkspaceFilePath.Error()
	}
	text := err.Error()
	switch {
	case strings.Contains(text, "file path is not relative"), strings.Contains(text, "relative bind escapes"):
		return errWorkspaceFilePath.Error()
	case strings.Contains(text, fmt.Sprintf("file exceeds %d", MaxWorkspaceBinaryBytes)):
		return "文件超过 32MiB 上限"
	case strings.Contains(text, "upload chunk exceeds"):
		return "上传分片超过 512KiB 上限"
	case strings.Contains(text, "file exceeds"), errors.Is(err, ErrBoundExceeded):
		return "文件超过 1MiB 上限"
	case strings.Contains(text, "file content is invalid"):
		return "文件内容无效"
	case strings.Contains(text, "file does not exist"):
		return "文件不存在"
	case strings.Contains(text, "source path does not exist"):
		return "源文件或目录不存在"
	case strings.Contains(text, "target path already exists"):
		return "目标路径已存在"
	case strings.Contains(text, "cannot move directory into itself"):
		return "不能将目录移动到其自身子目录中"
	case strings.Contains(text, "path is not a directory"):
		return "路径不是目录"
	case strings.Contains(text, "path is a directory"):
		return "路径是目录"
	case strings.Contains(text, "app workdir cannot be deleted"):
		return "不能删除应用工作区根目录"
	case strings.Contains(text, "app workdir cannot be renamed"):
		return "不能重命名应用工作区根目录"
	case strings.Contains(text, "upload id is invalid"):
		return "上传会话标识无效"
	case strings.Contains(text, "upload size is invalid"):
		return "上传文件大小无效"
	case strings.Contains(text, "upload offset mismatch"):
		return "上传分片偏移量不匹配"
	case strings.Contains(text, "upload size mismatch"):
		return "上传文件大小校验失败"
	case strings.Contains(text, "upload checksum mismatch"):
		return "上传文件校验和不匹配"
	case strings.Contains(text, "upload session not found"):
		return "上传会话不存在或已过期"
	case strings.Contains(text, "read offset is invalid"):
		return "读取偏移量无效"
	case strings.Contains(text, "read limit is invalid"):
		return "读取分片大小无效"
	case strings.Contains(text, "files action"):
		return "未知的文件操作"
	default:
		return ""
	}
}

func appendPublicCause(staged string, err error) string {
	cause := publicCause(err)
	if cause == "" || cause == staged || cause == ErrOperationFailed.Error() || cause == ErrTypedHandlesUnavailable.Error() || cause == ErrHTTPRuleListFailed.Error() {
		return staged
	}
	return staged + "：" + cause
}

// ============================================================================
// v0.5.0 Control-Plane REST Endpoints
// ============================================================================

func (controller *Controller) decorateSingleAppMeta(ctx context.Context, view *appView) {
	if controller == nil || controller.appMetaStore == nil || view == nil || view.ID == "" {
		return
	}
	if meta, found, err := controller.appMetaStore.Get(ctx, view.ID); err == nil && found {
		copied := cloneAppMeta(meta)
		view.Meta = &copied
	}
}

func serviceActionLabel(action string) string {
	if norm, ok := normalizeServiceAction(action); ok {
		action = norm
	}
	switch action {
	case ServiceActionStart:
		return "启动"
	case ServiceActionStop:
		return "停止"
	case ServiceActionRestart:
		return "重启"
	case ServiceActionRecreate:
		return "重建"
	default:
		return action
	}
}

func (controller *Controller) serveAppServiceAction(writer http.ResponseWriter, request *http.Request, app App) {
	if request.Method != http.MethodPost {
		writer.Header().Set("Allow", http.MethodPost)
		writeAppJSON(writer, http.StatusMethodNotAllowed, appAPIResponse{Error: "method not allowed"})
		return
	}
	body, err := decodeStrictJSON[serviceActionRequest](request)
	if err != nil {
		writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: "单服务操作请求无效"})
		return
	}
	normAction, ok := normalizeServiceAction(body.Action)
	if !ok {
		writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: ErrInvalidServiceAction.Error()})
		return
	}
	service := strings.TrimSpace(body.Service)
	if err := validateAppServiceTarget(app, service); err != nil {
		writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: ErrUnknownService.Error()})
		return
	}
	releaseLock, locked := controller.tryLockAppExclusive(app.ID, "service-action:"+app.ID)
	if !locked {
		writeAppJSON(writer, http.StatusConflict, appAPIResponse{Error: "应用已有操作正在执行，请等待完成。"})
		return
	}
	defer releaseLock()

	startedAt := controller.activityClock()
	actionLabel := serviceActionLabel(normAction)
	result, execErr := controller.ExecuteServiceAction(request.Context(), controller.uiServiceAction, app, service, normAction)
	if execErr != nil {
		if controller.asyncJobs != nil {
			now := controller.asyncJobs.currentTime()
			durationMS := max(now.Sub(startedAt).Milliseconds(), 0)
			controller.asyncJobs.RecordSync(request.Context(), ActivityRecord{
				Kind:       TaskKindServiceAction,
				Source:     ActivitySourceManual,
				Status:     ActivityStatusFailed,
				Stage:      ActivityStatusFailed,
				AppID:      app.ID,
				AgentID:    app.AgentID,
				Service:    service,
				Summary:    fmt.Sprintf("服务 %s 执行%s失败", service, actionLabel),
				Error:      publicAppActionError(execErr, "service-action"),
				StartedAt:  startedAt.UTC().Format(time.RFC3339),
				UpdatedAt:  now.Format(time.RFC3339),
				FinishedAt: now.Format(time.RFC3339),
				DurationMS: durationMS,
			})
		}
		writeAppJSON(writer, appStatus(execErr), appAPIResponse{Error: publicAppActionError(execErr, "service-action")})
		return
	}
	if controller.asyncJobs != nil {
		now := controller.asyncJobs.currentTime()
		durationMS := max(now.Sub(startedAt).Milliseconds(), 0)
		status := ActivityStatusSucceeded
		stage := "completed"
		progress := 100
		summary := fmt.Sprintf("服务 %s 已执行%s", service, actionLabel)
		errText := ""
		if !result.Supported {
			status = ActivityStatusSkipped
			stage = "skipped"
			progress = 0
			summary = fmt.Sprintf("目标节点暂不支持单服务%s，请升级 Agent", actionLabel)
			errText = result.UnsupportedReason
		}
		controller.asyncJobs.RecordSync(request.Context(), ActivityRecord{
			Kind:       TaskKindServiceAction,
			Source:     ActivitySourceManual,
			Status:     status,
			Stage:      stage,
			Progress:   progress,
			AppID:      app.ID,
			AgentID:    app.AgentID,
			Service:    service,
			Summary:    summary,
			Error:      errText,
			StartedAt:  startedAt.UTC().Format(time.RFC3339),
			UpdatedAt:  now.Format(time.RFC3339),
			FinishedAt: now.Format(time.RFC3339),
			DurationMS: durationMS,
		})
	}
	writeAppJSON(writer, http.StatusOK, appAPIResponse{
		Accepted:      result.Accepted,
		ServiceAction: &result,
	})
}

func (controller *Controller) serveAppInspect(writer http.ResponseWriter, request *http.Request, app App) {
	if request.Method != http.MethodGet && request.Method != http.MethodHead && request.Method != http.MethodPost {
		writer.Header().Set("Allow", "GET, HEAD, POST")
		writeAppJSON(writer, http.StatusMethodNotAllowed, appAPIResponse{Error: "method not allowed"})
		return
	}
	service := strings.TrimSpace(request.URL.Query().Get("service"))
	if request.Method == http.MethodPost && service == "" {
		if body, err := decodeAppWrite(request); err == nil {
			service = strings.TrimSpace(body.Service)
		}
	}
	if service != "" {
		if err := validateAppServiceTarget(app, service); err != nil {
			writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: ErrUnknownService.Error()})
			return
		}
	}
	if controller.uiContainerInspect == nil {
		result := ContainerInspectResult{
			Supported:         false,
			UnsupportedReason: "unavailable",
			Containers:        []ScrubbedContainerInspect{},
		}
		writeAppJSON(writer, http.StatusOK, appAPIResponse{Inspect: &result})
		return
	}
	result, err := controller.uiContainerInspect.InspectServiceContainers(request.Context(), app, service)
	if err != nil {
		writeAppJSON(writer, appStatus(err), appAPIResponse{Error: publicAppActionError(err, "inspect")})
		return
	}
	result.Containers = sanitizeScrubbedContainers(result.Containers)
	writeAppJSON(writer, http.StatusOK, appAPIResponse{Inspect: &result})
}

func (controller *Controller) serveAppLogs(writer http.ResponseWriter, request *http.Request, app App) {
	body, err := decodeAppWrite(request)
	if err != nil {
		writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: ErrInvalidLogOptions.Error()})
		return
	}
	q := request.URL.Query()
	service := strings.TrimSpace(body.Service)
	if service == "" {
		service = strings.TrimSpace(q.Get("service"))
	}
	tail := body.Tail
	if tail == 0 && strings.TrimSpace(q.Get("tail")) != "" {
		parsedTail, convErr := strconv.Atoi(strings.TrimSpace(q.Get("tail")))
		if convErr != nil {
			writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: ErrInvalidLogOptions.Error()})
			return
		}
		tail = parsedTail
	}
	since := strings.TrimSpace(body.Since)
	if since == "" {
		since = strings.TrimSpace(q.Get("since"))
	}
	until := strings.TrimSpace(body.Until)
	if until == "" {
		until = strings.TrimSpace(q.Get("until"))
	}
	timestamps := body.Timestamps || strings.TrimSpace(q.Get("timestamps")) == "1" || strings.EqualFold(strings.TrimSpace(q.Get("timestamps")), "true")
	color := body.Color || strings.TrimSpace(q.Get("color")) == "1" || strings.EqualFold(strings.TrimSpace(q.Get("color")), "true")

	opts, valErr := validateLogReadOptions(LogReadOptions{
		Service:    service,
		IfLogsTag:  body.IfLogsTag,
		Tail:       tail,
		Since:      since,
		Until:      until,
		Timestamps: timestamps,
		Color:      color,
	})
	if valErr != nil {
		writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: valErr.Error()})
		return
	}

	if controller.uiLogOptions != nil {
		logOpts := opts
		if service == AllServicesLogTarget {
			logOpts.Service = ""
		}
		if logOpts.Service != "" {
			if err := validateAppServiceTarget(app, logOpts.Service); err != nil {
				writeAppJSON(writer, appStatus(err), appAPIResponse{Error: publicAppActionError(err, "logs")})
				return
			}
		}
		res, readErr := controller.uiLogOptions.ReadLogsWithOptions(request.Context(), app, logOpts)
		if readErr != nil {
			writeAppJSON(writer, appStatus(readErr), appAPIResponse{Error: publicAppActionError(readErr, "logs")})
			return
		}
		if res.Unchanged && (opts.IfLogsTag == "" || res.LogsTag != opts.IfLogsTag || res.Logs != "") {
			writeAppJSON(writer, http.StatusBadGateway, appAPIResponse{Error: ErrInvalidLogOptions.Error()})
			return
		}
		writeAppJSON(writer, http.StatusOK, appAPIResponse{
			LogsTag:              res.LogsTag,
			LogsUnchanged:        res.Unchanged,
			Logs:                 res.Logs,
			LogsTruncated:        res.Truncated,
			LogsOptionsSupported: res.OptionsSupported,
			LogsLegacyFallback:   res.LegacyFallback,
			LogsUntilUnsupported: res.UntilUnsupported,
		})
		return
	}

	var (
		snapshot LogSnapshot
		readErr  error
	)
	if service == AllServicesLogTarget {
		snapshot, readErr = ReadAppLogs(request.Context(), app, "", controller.uiLogs, controller.uiAuditor)
	} else {
		snapshot, readErr = readServiceLogSnapshot(request.Context(), app, service, controller.uiLogs, controller.uiAuditor)
	}
	if readErr != nil {
		writeAppJSON(writer, appStatus(readErr), appAPIResponse{Error: publicAppActionError(readErr, "logs")})
		return
	}
	writeAppJSON(writer, http.StatusOK, appAPIResponse{
		Logs:                 snapshot.Logs,
		LogsTruncated:        snapshot.Truncated,
		LogsOptionsSupported: false,
		LogsLegacyFallback:   opts.hasUpgradedFlags(),
		LogsUntilUnsupported: opts.Until != "",
	})
}

func (controller *Controller) serveAppMeta(writer http.ResponseWriter, request *http.Request, app App) {
	if controller.appMetaStore == nil {
		writeAppJSON(writer, http.StatusServiceUnavailable, appAPIResponse{Error: publicAppActionError(ErrTypedHandlesUnavailable, "meta")})
		return
	}
	switch request.Method {
	case http.MethodGet, http.MethodHead:
		meta, found, err := controller.appMetaStore.Get(request.Context(), app.ID)
		if err != nil {
			writeAppJSON(writer, appStatus(err), appAPIResponse{Error: publicAppActionError(err, "meta")})
			return
		}
		if !found {
			meta = AppMeta{AppID: app.ID}
		}
		writeAppJSON(writer, http.StatusOK, appAPIResponse{AppMeta: &meta})
	case http.MethodPut, http.MethodPost:
		body, err := decodeStrictJSON[appMetaWriteRequest](request)
		if err != nil {
			writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: ErrAppMetaInvalid.Error()})
			return
		}
		saved, saveErr := controller.appMetaStore.Set(request.Context(), AppMeta{
			AppID:       app.ID,
			DisplayName: body.DisplayName,
			Group:       body.Group,
			Tags:        body.Tags,
			Note:        body.Note,
			Icon:        body.Icon,
			Pinned:      body.Pinned,
		})
		if saveErr != nil {
			status := http.StatusBadRequest
			if errors.Is(saveErr, ErrTypedHandlesUnavailable) {
				status = http.StatusServiceUnavailable
			}
			writeAppJSON(writer, status, appAPIResponse{Error: saveErr.Error()})
			return
		}
		writeAppJSON(writer, http.StatusOK, appAPIResponse{Accepted: true, AppMeta: &saved})
	default:
		writer.Header().Set("Allow", "GET, HEAD, PUT, POST")
		writeAppJSON(writer, http.StatusMethodNotAllowed, appAPIResponse{Error: "method not allowed"})
	}
}

func (controller *Controller) serveAppStats(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodGet && request.Method != http.MethodHead {
		writer.Header().Set("Allow", "GET, HEAD")
		writeAppJSON(writer, http.StatusMethodNotAllowed, appAPIResponse{Error: "method not allowed"})
		return
	}
	if _, err := controller.uiIdentity(request); err != nil {
		writeAppJSON(writer, http.StatusForbidden, appAPIResponse{Error: ErrUnauthorized.Error()})
		return
	}
	agentID := strings.TrimSpace(request.URL.Query().Get("agent_id"))
	forceRefresh := strings.TrimSpace(request.URL.Query().Get("refresh")) == "1"
	if agentID != "" {
		if !validAgentID(agentID) {
			writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: diskCleanupAgentIDInvalidError})
			return
		}
		if controller.uiNodeStats == nil {
			snap := NodeStatsSnapshot{AgentID: agentID, Supported: false, UnsupportedReason: "unavailable", Apps: map[string]AppStatsSnapshot{}}
			writeAppJSON(writer, http.StatusOK, appAPIResponse{
				Stats:     map[string]NodeStatsSnapshot{agentID: snap},
				NodeStats: &snap,
			})
			return
		}
		snap, err := controller.ObserveNodeStatsCached(request.Context(), controller.uiNodeStats, agentID, controller.filteredApps(agentID), forceRefresh)
		if err != nil {
			// Return a structured degraded snapshot (matching fleet stats) so the UI
			// surfaces the exact reason and retry affordance without noisy HTTP 5xx console errors.
			if snap.AgentID == "" {
				snap = NodeStatsSnapshot{
					AgentID:   agentID,
					Supported: !errors.Is(err, ErrAgentUnsupported),
					Available: false,
					Error:     publicStatsProbeError(err),
					Apps:      map[string]AppStatsSnapshot{},
				}
			}
		}
		writeAppJSON(writer, http.StatusOK, appAPIResponse{
			Stats:     map[string]NodeStatsSnapshot{agentID: snap},
			NodeStats: &snap,
		})
		return
	}
	if controller.uiNodeStats == nil {
		writeAppJSON(writer, http.StatusOK, appAPIResponse{Stats: map[string]NodeStatsSnapshot{}})
		return
	}
	fleet := controller.ObserveFleetStatsCached(request.Context(), controller.uiNodeStats, controller.Apps(), forceRefresh)
	writeAppJSON(writer, http.StatusOK, appAPIResponse{Stats: fleet})
}

func (controller *Controller) serveAppBatch(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodPost {
		writer.Header().Set("Allow", http.MethodPost)
		writeAppJSON(writer, http.StatusMethodNotAllowed, appAPIResponse{Error: "method not allowed"})
		return
	}
	if _, err := controller.uiIdentity(request); err != nil {
		writeAppJSON(writer, http.StatusForbidden, appAPIResponse{Error: ErrUnauthorized.Error()})
		return
	}
	body, err := decodeStrictJSON[appBatchRequest](request)
	if err != nil {
		writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: "批量操作请求无效"})
		return
	}
	action := strings.ToLower(strings.TrimSpace(body.Action))
	switch action {
	case "start", "stop", "restart", "update":
	default:
		writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: "不支持的批量操作类型"})
		return
	}
	if len(body.AppIDs) == 0 || len(body.AppIDs) > MaxActivityItems {
		writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: "请选择 1 至 128 个应用"})
		return
	}
	seen := make(map[string]struct{}, len(body.AppIDs))
	targets := make([]string, 0, len(body.AppIDs))
	for _, raw := range body.AppIDs {
		id := strings.TrimSpace(raw)
		if !validID(id) {
			writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: "应用标识无效"})
			return
		}
		if _, dup := seen[id]; dup {
			continue
		}
		seen[id] = struct{}{}
		targets = append(targets, id)
	}
	if len(targets) == 0 {
		writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: "请选择至少一个应用"})
		return
	}
	actionLabel := map[string]string{
		"start": "启动", "stop": "停止", "restart": "重启", "update": "安全更新",
	}[action]

	task, submitErr := controller.asyncJobs.Submit(asyncTaskSpec{
		Kind:       TaskKindAppsBatch,
		Source:     ActivitySourceManual,
		Summary:    fmt.Sprintf("批量%s %d 个应用", actionLabel, len(targets)),
		Cancelable: true,
	}, func(taskCtx context.Context, rep *taskProgressReporter) error {
		items := make([]ActivityItem, len(targets))
		for i, id := range targets {
			agentID := ""
			if app, ok := controller.appByID(id); ok {
				agentID = app.AgentID
			}
			items[i] = ActivityItem{AppID: id, AgentID: agentID, Status: ActivityStatusQueued}
		}
		rep.SetItems(items)

		var (
			mu             sync.Mutex
			wg             sync.WaitGroup
			succeededCount int
			failedCount    int
			completedCount int
			canceled       bool
		)
		const maxBatchAppConcurrency = 4
		sem := make(chan struct{}, min(len(targets), maxBatchAppConcurrency))
		snapshotItemsLocked := func() []ActivityItem {
			return append([]ActivityItem(nil), items...)
		}

		for i, id := range targets {
			select {
			case <-taskCtx.Done():
				mu.Lock()
				canceled = true
				for j := i; j < len(items); j++ {
					if items[j].Status == ActivityStatusQueued {
						items[j].Status = ActivityStatusCanceled
						items[j].Error = "任务已取消"
					}
				}
				snap := snapshotItemsLocked()
				mu.Unlock()
				rep.SetItems(snap)
				goto waitBatch
			case sem <- struct{}{}:
			}

			if taskCtx.Err() != nil {
				<-sem
				mu.Lock()
				canceled = true
				for j := i; j < len(items); j++ {
					if items[j].Status == ActivityStatusQueued {
						items[j].Status = ActivityStatusCanceled
						items[j].Error = "任务已取消"
					}
				}
				snap := snapshotItemsLocked()
				mu.Unlock()
				rep.SetItems(snap)
				break
			}

			wg.Add(1)
			go func(idx int, targetID string) {
				defer wg.Done()
				defer func() { <-sem }()

				mu.Lock()
				if taskCtx.Err() != nil {
					canceled = true
					items[idx].Status = ActivityStatusCanceled
					items[idx].Error = "任务已取消"
					snap := snapshotItemsLocked()
					mu.Unlock()
					rep.SetItems(snap)
					return
				}
				items[idx].Status = ActivityStatusRunning
				snap := snapshotItemsLocked()
				doneNow := completedCount
				mu.Unlock()
				rep.SetItems(snap)
				pct := 10 + (85 * doneNow / len(targets))
				rep.Update("batch-"+action, pct, fmt.Sprintf("正在%s应用 %s (%d/%d)", actionLabel, targetID, doneNow+1, len(targets)))

				app, exists := controller.appByID(targetID)
				if !exists {
					mu.Lock()
					items[idx].Status = ActivityStatusFailed
					items[idx].Error = "应用不存在"
					failedCount++
					completedCount++
					snap := snapshotItemsLocked()
					mu.Unlock()
					rep.SetItems(snap)
					return
				}

				itemErr := controller.executeBatchAppAction(taskCtx, app, action, body.BackupBeforeUpdate, body.BackupRepositoryID)
				mu.Lock()
				items[idx].AgentID = app.AgentID
				if itemErr != nil {
					if errors.Is(itemErr, context.Canceled) || errors.Is(taskCtx.Err(), context.Canceled) {
						canceled = true
						items[idx].Status = ActivityStatusCanceled
						items[idx].Error = "任务已取消"
					} else {
						items[idx].Status = ActivityStatusFailed
						items[idx].Error = sanitizeBoundedText(itemErr.Error(), MaxActivityTextRunes)
						failedCount++
					}
				} else {
					items[idx].Status = ActivityStatusSucceeded
					items[idx].Summary = actionLabel + "完成"
					succeededCount++
				}
				completedCount++
				doneNow = completedCount
				snap = snapshotItemsLocked()
				mu.Unlock()
				rep.SetItems(snap)
				pct = 10 + (85 * doneNow / len(targets))
				rep.Update("batch-"+action, pct, fmt.Sprintf("已处理 %d/%d 个应用", doneNow, len(targets)))
			}(i, id)
		}

	waitBatch:
		wg.Wait()
		mu.Lock()
		if canceled || taskCtx.Err() != nil {
			for j := range items {
				if items[j].Status == ActivityStatusQueued {
					items[j].Status = ActivityStatusCanceled
					items[j].Error = "任务已取消"
				}
			}
			snap := snapshotItemsLocked()
			mu.Unlock()
			rep.SetItems(snap)
			if taskCtx.Err() != nil {
				return taskCtx.Err()
			}
			return context.Canceled
		}
		finalSucceeded := succeededCount
		finalFailed := failedCount
		finalSnap := snapshotItemsLocked()
		mu.Unlock()
		rep.SetItems(finalSnap)
		if finalFailed > 0 {
			return fmt.Errorf("批量%s完成：%d/%d 成功，%d 失败", actionLabel, finalSucceeded, len(targets), finalFailed)
		}
		rep.Update("completed", 100, fmt.Sprintf("批量%s完成（%d/%d 成功）", actionLabel, finalSucceeded, len(targets)))
		return nil
	})
	if submitErr != nil {
		writeAppJSON(writer, http.StatusServiceUnavailable, appAPIResponse{Error: submitErr.Error()})
		return
	}
	writeAppJSON(writer, http.StatusAccepted, appAPIResponse{Accepted: true, Task: &task})
}

func (controller *Controller) executeBatchAppAction(ctx context.Context, app App, action string, backupBeforeUpdate bool, backupRepoID string) error {
	if err := controller.requireMutableAgent(ctx, app); err != nil {
		return errors.New(publicAppActionError(err, action))
	}
	if action == "update" {
		now := controller.schedulerClock()
		policy := AutoUpdateSchedulePolicy{BackupBeforeUpdate: backupBeforeUpdate}
		if controller.scheduleStore != nil {
			if state, err := controller.scheduleStore.Load(ctx); err == nil {
				policy = state.EffectiveAutoUpdatePolicy(app.ID)
				if backupBeforeUpdate {
					policy.BackupBeforeUpdate = true
				}
			}
		}
		// Manual batch safe update bypasses delay_hours guard.
		policy.DelayHours = 0
		item := controller.evaluateAndMaybeApplyAutoUpdate(ctx, app, policy, now, false, ActivitySourceManual)
		if len(item.SafeCandidates) == 0 {
			return nil
		}
		return controller.applySafeAutoUpdateCore(ctx, app, item.SafeCandidates, policy.BackupBeforeUpdate, backupRepoID, ActivitySourceManual, false)
	}

	release, locked := controller.tryLockAppExclusive(app.ID, "batch-"+action+":"+app.ID)
	if !locked {
		return errors.New("应用已有操作正在执行")
	}
	defer release()
	switch action {
	case "start":
		if err := StartManaged(ctx, app, controller.uiStart, controller.uiAuditor); err != nil {
			return errors.New(publicAppActionError(err, "start"))
		}
		if err := controller.setAppRunning(ctx, app.ID, true); err != nil {
			return errors.New(publicAppActionError(err, "persist"))
		}
	case "stop":
		if err := StopManaged(ctx, app, controller.uiStop, controller.uiAuditor); err != nil {
			return errors.New(publicAppActionError(err, "stop"))
		}
		if err := controller.setAppRunning(ctx, app.ID, false); err != nil {
			return errors.New(publicAppActionError(err, "persist"))
		}
	case "restart":
		if err := RestartManaged(ctx, app, controller.uiRestart, controller.uiAuditor); err != nil {
			return errors.New(publicAppActionError(err, "restart"))
		}
		if err := controller.setAppRunning(ctx, app.ID, true); err != nil {
			return errors.New(publicAppActionError(err, "persist"))
		}
	}
	controller.publishHTTPBackendOffers(ctx)
	return nil
}

func (controller *Controller) serveNodeResources(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodGet && request.Method != http.MethodHead {
		writer.Header().Set("Allow", "GET, HEAD")
		writeAppJSON(writer, http.StatusMethodNotAllowed, appAPIResponse{Error: "method not allowed"})
		return
	}
	if _, err := controller.uiIdentity(request); err != nil {
		writeAppJSON(writer, http.StatusForbidden, appAPIResponse{Error: ErrUnauthorized.Error()})
		return
	}
	agentID := strings.TrimSpace(request.URL.Query().Get("agent_id"))
	if agentID == "" {
		writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: diskCleanupAgentIDRequiredError})
		return
	}
	if !validAgentID(agentID) {
		writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: diskCleanupAgentIDInvalidError})
		return
	}
	forceRefresh := strings.TrimSpace(request.URL.Query().Get("refresh")) == "1"
	if controller.uiNodeResources == nil {
		snap := NodeResourcesSnapshot{
			AgentID:           agentID,
			Supported:         false,
			DetailsSupported:  false,
			UnsupportedReason: "unavailable",
			Images:            []NodeImageItem{},
			Volumes:           []NodeVolumeItem{},
			Networks:          []NodeNetworkItem{},
		}
		writeAppJSON(writer, http.StatusOK, appAPIResponse{NodeResources: &snap})
		return
	}
	snap, err := controller.ObserveNodeResourcesCached(request.Context(), controller.uiNodeResources, agentID, forceRefresh)
	if err != nil {
		writeAppJSON(writer, appStatus(err), appAPIResponse{Error: publicAppActionError(err, "resources")})
		return
	}
	writeAppJSON(writer, http.StatusOK, appAPIResponse{NodeResources: &snap})
}

func (controller *Controller) serveNodeResourceInspect(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodGet && request.Method != http.MethodHead {
		writer.Header().Set("Allow", "GET, HEAD")
		writeAppJSON(writer, http.StatusMethodNotAllowed, appAPIResponse{Error: "method not allowed"})
		return
	}
	if _, err := controller.uiIdentity(request); err != nil {
		writeAppJSON(writer, http.StatusForbidden, appAPIResponse{Error: ErrUnauthorized.Error()})
		return
	}
	q := request.URL.Query()
	agentID := strings.TrimSpace(q.Get("agent_id"))
	if agentID == "" {
		writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: diskCleanupAgentIDRequiredError})
		return
	}
	if !validAgentID(agentID) {
		writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: diskCleanupAgentIDInvalidError})
		return
	}
	kind, ok := normalizeNodeResourceKind(q.Get("kind"))
	if !ok {
		writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: "资源类型仅支持 volume 或 network"})
		return
	}
	name := strings.TrimSpace(q.Get("name"))
	if !validInspectContainerTarget(name) {
		writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: "资源名称无效"})
		return
	}
	if controller.uiNodeResourceInspect == nil {
		res := NodeResourceInspectResult{
			AgentID:           agentID,
			Kind:              kind,
			Name:              name,
			Supported:         false,
			Found:             false,
			UnsupportedReason: "unavailable",
		}
		writeAppJSON(writer, http.StatusOK, appAPIResponse{ResourceInspect: &res})
		return
	}
	res, err := controller.uiNodeResourceInspect.InspectNodeResource(request.Context(), agentID, kind, name)
	if err != nil {
		writeAppJSON(writer, appStatus(err), appAPIResponse{Error: publicAppActionError(err, "inspect")})
		return
	}
	writeAppJSON(writer, http.StatusOK, appAPIResponse{ResourceInspect: &res})
}

func (controller *Controller) serveNodeImageRemove(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodPost {
		writer.Header().Set("Allow", http.MethodPost)
		writeAppJSON(writer, http.StatusMethodNotAllowed, appAPIResponse{Error: "method not allowed"})
		return
	}
	if _, err := controller.uiIdentity(request); err != nil {
		writeAppJSON(writer, http.StatusForbidden, appAPIResponse{Error: ErrUnauthorized.Error()})
		return
	}
	body, err := decodeStrictJSON[nodeImageRemoveRequest](request)
	if err != nil {
		writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: "镜像删除请求无效"})
		return
	}
	agentID := strings.TrimSpace(body.AgentID)
	if agentID == "" {
		writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: diskCleanupAgentIDRequiredError})
		return
	}
	if !validAgentID(agentID) {
		writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: diskCleanupAgentIDInvalidError})
		return
	}
	imageRef := strings.TrimSpace(body.Image)
	if !validImageRemoveRef(imageRef) {
		writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: "镜像标识无效"})
		return
	}
	if controller.uiNodeResources == nil {
		writeAppJSON(writer, http.StatusServiceUnavailable, appAPIResponse{Error: publicAppActionError(ErrTypedHandlesUnavailable, "image-remove")})
		return
	}
	if err := controller.requireReadyAgent(request.Context(), agentID); err != nil {
		writeAppJSON(writer, appStatus(err), appAPIResponse{Error: publicAppActionError(err, "image-remove")})
		return
	}
	res, rmErr := controller.RemoveUnusedImageAndInvalidate(request.Context(), controller.uiNodeResources, agentID, imageRef)
	if rmErr != nil {
		if controller.asyncJobs != nil {
			controller.asyncJobs.RecordSync(request.Context(), ActivityRecord{
				Kind:    TaskKindNodeImageRemove,
				Source:  ActivitySourceManual,
				Status:  ActivityStatusFailed,
				AgentID: agentID,
				Summary: "移除未使用镜像 " + imageRef + " 失败",
				Error:   rmErr.Error(),
			})
		}
		writeAppJSON(writer, appStatus(rmErr), appAPIResponse{Error: publicAppActionError(rmErr, "image-remove")})
		return
	}
	if controller.asyncJobs != nil {
		status := ActivityStatusSucceeded
		summary := "已移除未使用镜像 " + imageRef
		errMsg := ""
		if !res.Supported {
			status = ActivityStatusSkipped
			summary = "节点暂不支持安全移除镜像，请升级 Agent"
			errMsg = res.UnsupportedReason
		} else if !res.Accepted {
			status = ActivityStatusFailed
			summary = "镜像移除被拒绝：" + imageRef
			errMsg = res.Message
		}
		controller.asyncJobs.RecordSync(request.Context(), ActivityRecord{
			Kind:    TaskKindNodeImageRemove,
			Source:  ActivitySourceManual,
			Status:  status,
			AgentID: agentID,
			Summary: summary,
			Error:   errMsg,
		})
	}
	if res.Supported && !res.Accepted && res.InUse {
		writeAppJSON(writer, http.StatusConflict, appAPIResponse{
			Accepted:    false,
			ImageRemove: &res,
			Error:       "镜像正被容器使用，拒绝强制删除",
		})
		return
	}
	writeAppJSON(writer, http.StatusOK, appAPIResponse{Accepted: res.Accepted, ImageRemove: &res})
}

func (controller *Controller) serveNodeUnmanagedDiscover(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodGet && request.Method != http.MethodHead {
		writer.Header().Set("Allow", "GET, HEAD")
		writeAppJSON(writer, http.StatusMethodNotAllowed, appAPIResponse{Error: "method not allowed"})
		return
	}
	if _, err := controller.uiIdentity(request); err != nil {
		writeAppJSON(writer, http.StatusForbidden, appAPIResponse{Error: ErrUnauthorized.Error()})
		return
	}
	agentID := strings.TrimSpace(request.URL.Query().Get("agent_id"))
	if agentID == "" {
		writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: diskCleanupAgentIDRequiredError})
		return
	}
	if !validAgentID(agentID) {
		writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: diskCleanupAgentIDInvalidError})
		return
	}
	forceRefresh := strings.TrimSpace(request.URL.Query().Get("refresh")) == "1"
	if controller.uiUnmanaged == nil {
		res := UnmanagedDiscoveryResult{
			AgentID:           agentID,
			Supported:         false,
			UnsupportedReason: "unavailable",
			Groups:            []UnmanagedGroup{},
		}
		writeAppJSON(writer, http.StatusOK, appAPIResponse{Unmanaged: &res})
		return
	}
	apps := controller.filteredApps(agentID)
	managedIDs := make([]string, 0, len(apps))
	for _, app := range apps {
		managedIDs = append(managedIDs, app.ID)
	}
	res, err := controller.ObserveUnmanagedContainersCached(request.Context(), controller.uiUnmanaged, agentID, managedIDs, forceRefresh)
	if err != nil {
		writeAppJSON(writer, appStatus(err), appAPIResponse{Error: publicAppActionError(err, "unmanaged")})
		return
	}
	writeAppJSON(writer, http.StatusOK, appAPIResponse{Unmanaged: &res})
}

func (controller *Controller) serveNodeUnmanagedDraft(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodPost {
		writer.Header().Set("Allow", http.MethodPost)
		writeAppJSON(writer, http.StatusMethodNotAllowed, appAPIResponse{Error: "method not allowed"})
		return
	}
	if _, err := controller.uiIdentity(request); err != nil {
		writeAppJSON(writer, http.StatusForbidden, appAPIResponse{Error: ErrUnauthorized.Error()})
		return
	}
	body, err := decodeStrictJSON[unmanagedDraftRequest](request)
	if err != nil {
		writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: "纳管草稿请求无效"})
		return
	}
	agentID := strings.TrimSpace(body.AgentID)
	if !validAgentID(agentID) {
		writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: diskCleanupAgentIDInvalidError})
		return
	}
	if len(body.ContainerIDs) == 0 || len(body.ContainerIDs) > maxInspectTargets {
		writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: "请选择 1 至 64 个容器"})
		return
	}
	if controller.uiContainerInspect == nil {
		draft := UnmanagedDraftResult{Supported: false, UnsupportedReason: "unavailable"}
		writeAppJSON(writer, http.StatusOK, appAPIResponse{UnmanagedDraft: &draft})
		return
	}
	var discoveredGroups []UnmanagedGroup
	if controller.uiUnmanaged != nil {
		apps := controller.filteredApps(agentID)
		managedIDs := make([]string, 0, len(apps))
		for _, app := range apps {
			managedIDs = append(managedIDs, app.ID)
		}
		if disc, discErr := controller.ObserveUnmanagedContainersCached(request.Context(), controller.uiUnmanaged, agentID, managedIDs, false); discErr == nil {
			discoveredGroups = disc.Groups
		}
	}
	draft, draftErr := controller.BuildUnmanagedDraftFromAgent(request.Context(), controller.uiContainerInspect, agentID, body.ContainerIDs, strings.TrimSpace(body.ProjectName), controller.Apps(), discoveredGroups)
	if draftErr != nil {
		writeAppJSON(writer, appStatus(draftErr), appAPIResponse{Error: publicAppActionError(draftErr, "unmanaged-draft")})
		return
	}
	writeAppJSON(writer, http.StatusOK, appAPIResponse{UnmanagedDraft: &draft})
}

func (controller *Controller) serveNodeUnmanagedStop(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodPost {
		writer.Header().Set("Allow", http.MethodPost)
		writeAppJSON(writer, http.StatusMethodNotAllowed, appAPIResponse{Error: "method not allowed"})
		return
	}
	if _, err := controller.uiIdentity(request); err != nil {
		writeAppJSON(writer, http.StatusForbidden, appAPIResponse{Error: ErrUnauthorized.Error()})
		return
	}
	body, err := decodeStrictJSON[unmanagedStopRequest](request)
	if err != nil {
		writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: "停止旧容器请求无效"})
		return
	}
	if !body.Confirm {
		writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: "需要显式确认后才能停止未纳管容器"})
		return
	}
	agentID := strings.TrimSpace(body.AgentID)
	if !validAgentID(agentID) {
		writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: diskCleanupAgentIDInvalidError})
		return
	}
	if len(body.ContainerIDs) == 0 || len(body.ContainerIDs) > maxInspectTargets {
		writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: "容器列表无效"})
		return
	}
	for _, cid := range body.ContainerIDs {
		if !validHexContainerID(strings.TrimSpace(cid)) {
			writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: "容器 ID 格式无效"})
			return
		}
	}
	if controller.uiUnmanaged == nil {
		writeAppJSON(writer, http.StatusServiceUnavailable, appAPIResponse{Error: publicAppActionError(ErrTypedHandlesUnavailable, "unmanaged-stop")})
		return
	}
	if err := controller.requireReadyAgent(request.Context(), agentID); err != nil {
		writeAppJSON(writer, appStatus(err), appAPIResponse{Error: publicAppActionError(err, "unmanaged-stop")})
		return
	}
	res, stopErr := controller.StopUnmanagedContainersAndInvalidate(request.Context(), controller.uiUnmanaged, agentID, body.ContainerIDs)
	if stopErr != nil {
		writeAppJSON(writer, appStatus(stopErr), appAPIResponse{Error: publicAppActionError(stopErr, "unmanaged-stop")})
		return
	}
	if controller.asyncJobs != nil {
		status := ActivityStatusSucceeded
		if !res.Supported {
			status = ActivityStatusSkipped
		} else if len(res.Failed) > 0 && len(res.Stopped) == 0 {
			status = ActivityStatusFailed
		}
		controller.asyncJobs.RecordSync(request.Context(), ActivityRecord{
			Kind:    TaskKindUnmanagedStop,
			Source:  ActivitySourceManual,
			Status:  status,
			AgentID: agentID,
			Summary: fmt.Sprintf("受控停止 %d 个未纳管容器", len(res.Stopped)),
		})
	}
	writeAppJSON(writer, http.StatusOK, appAPIResponse{Accepted: res.Accepted, ContainerStop: &res})
}

func (controller *Controller) serveTemplatesAPI(writer http.ResponseWriter, request *http.Request, reqPath string) {
	if _, err := controller.uiIdentity(request); err != nil {
		writeAppJSON(writer, http.StatusForbidden, appAPIResponse{Error: ErrUnauthorized.Error()})
		return
	}
	if controller.templateStore == nil {
		writeAppJSON(writer, http.StatusServiceUnavailable, appAPIResponse{Error: publicAppActionError(ErrTypedHandlesUnavailable, "templates")})
		return
	}
	if reqPath == "/api/templates" {
		switch request.Method {
		case http.MethodGet, http.MethodHead:
			list, err := controller.templateStore.List(request.Context())
			if err != nil {
				writeAppJSON(writer, appStatus(err), appAPIResponse{Error: err.Error()})
				return
			}
			writeAppJSON(writer, http.StatusOK, appAPIResponse{Templates: list})
		case http.MethodPost:
			body, err := decodeStrictJSON[CustomTemplateInput](request)
			if err != nil {
				writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: ErrTemplateInvalid.Error()})
				return
			}
			saved, saveErr := controller.templateStore.Save(request.Context(), body)
			if saveErr != nil {
				status := http.StatusBadRequest
				if errors.Is(saveErr, ErrBoundExceeded) {
					status = http.StatusConflict
				}
				writeAppJSON(writer, status, appAPIResponse{Error: saveErr.Error()})
				return
			}
			list, _ := controller.templateStore.List(request.Context())
			writeAppJSON(writer, http.StatusOK, appAPIResponse{Accepted: true, Template: &saved, Templates: list})
		default:
			writer.Header().Set("Allow", "GET, HEAD, POST")
			writeAppJSON(writer, http.StatusMethodNotAllowed, appAPIResponse{Error: "method not allowed"})
		}
		return
	}
	rest, found := strings.CutPrefix(reqPath, "/api/templates/")
	if !found || rest == "" {
		http.NotFound(writer, request)
		return
	}
	rawID, sub, hasSub := strings.Cut(rest, "/")
	templateID, err := url.PathUnescape(rawID)
	if err != nil || !validID(templateID) {
		writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: ErrTemplateInvalid.Error()})
		return
	}
	if hasSub {
		if sub == "delete" && request.Method == http.MethodPost {
			controller.handleTemplateDelete(writer, request, templateID)
			return
		}
		http.NotFound(writer, request)
		return
	}
	switch request.Method {
	case http.MethodGet, http.MethodHead:
		tpl, ok, getErr := controller.templateStore.Get(request.Context(), templateID)
		if getErr != nil {
			writeAppJSON(writer, appStatus(getErr), appAPIResponse{Error: getErr.Error()})
			return
		}
		if !ok {
			writeAppJSON(writer, http.StatusNotFound, appAPIResponse{Error: ErrTemplateNotFound.Error()})
			return
		}
		writeAppJSON(writer, http.StatusOK, appAPIResponse{Template: &tpl})
	case http.MethodPut, http.MethodPost:
		body, decErr := decodeStrictJSON[CustomTemplateInput](request)
		if decErr != nil {
			writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: ErrTemplateInvalid.Error()})
			return
		}
		body.ID = templateID
		saved, saveErr := controller.templateStore.Save(request.Context(), body)
		if saveErr != nil {
			status := http.StatusBadRequest
			if errors.Is(saveErr, ErrBoundExceeded) {
				status = http.StatusConflict
			}
			writeAppJSON(writer, status, appAPIResponse{Error: saveErr.Error()})
			return
		}
		list, _ := controller.templateStore.List(request.Context())
		writeAppJSON(writer, http.StatusOK, appAPIResponse{Accepted: true, Template: &saved, Templates: list})
	case http.MethodDelete:
		controller.handleTemplateDelete(writer, request, templateID)
	default:
		writer.Header().Set("Allow", "GET, HEAD, PUT, POST, DELETE")
		writeAppJSON(writer, http.StatusMethodNotAllowed, appAPIResponse{Error: "method not allowed"})
	}
}

func (controller *Controller) handleTemplateDelete(writer http.ResponseWriter, request *http.Request, templateID string) {
	if err := controller.templateStore.Delete(request.Context(), templateID); err != nil {
		status := http.StatusBadRequest
		if errors.Is(err, ErrTemplateNotFound) {
			status = http.StatusNotFound
		}
		writeAppJSON(writer, status, appAPIResponse{Error: err.Error()})
		return
	}
	list, _ := controller.templateStore.List(request.Context())
	writeAppJSON(writer, http.StatusOK, appAPIResponse{Accepted: true, Templates: list})
}

func (controller *Controller) serveSchedulesAPI(writer http.ResponseWriter, request *http.Request, reqPath string) {
	if _, err := controller.uiIdentity(request); err != nil {
		writeAppJSON(writer, http.StatusForbidden, appAPIResponse{Error: ErrUnauthorized.Error()})
		return
	}
	if controller.scheduleStore == nil {
		writeAppJSON(writer, http.StatusServiceUnavailable, appAPIResponse{Error: publicAppActionError(ErrTypedHandlesUnavailable, "schedules")})
		return
	}
	if reqPath == "/api/schedules" {
		switch request.Method {
		case http.MethodGet, http.MethodHead:
			state, err := controller.scheduleStore.Load(request.Context())
			if err != nil {
				writeAppJSON(writer, appStatus(err), appAPIResponse{Error: err.Error()})
				return
			}
			writeAppJSON(writer, http.StatusOK, appAPIResponse{Schedules: &state})
		case http.MethodPut, http.MethodPost:
			body, err := decodeStrictJSON[ScheduleState](request)
			if err != nil {
				writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: ErrScheduleInvalid.Error()})
				return
			}
			// Preserve existing runtime tracking maps if caller omitted them.
			if existing, loadErr := controller.scheduleStore.Load(request.Context()); loadErr == nil {
				if len(body.BackupLastRuns) == 0 && len(existing.BackupLastRuns) > 0 {
					body.BackupLastRuns = existing.BackupLastRuns
				}
				if len(body.FirstSeen) == 0 && len(existing.FirstSeen) > 0 {
					body.FirstSeen = existing.FirstSeen
				}
			}
			saved, saveErr := controller.scheduleStore.Save(request.Context(), body)
			if saveErr != nil {
				writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: saveErr.Error()})
				return
			}
			writeAppJSON(writer, http.StatusOK, appAPIResponse{Accepted: true, Schedules: &saved})
		default:
			writer.Header().Set("Allow", "GET, HEAD, PUT, POST")
			writeAppJSON(writer, http.StatusMethodNotAllowed, appAPIResponse{Error: "method not allowed"})
		}
		return
	}
	if reqPath == "/api/schedules/backup/default" {
		if request.Method != http.MethodPut && request.Method != http.MethodPost {
			writer.Header().Set("Allow", "PUT, POST")
			writeAppJSON(writer, http.StatusMethodNotAllowed, appAPIResponse{Error: "method not allowed"})
			return
		}
		body, err := decodeStrictJSON[BackupSchedulePolicy](request)
		if err != nil {
			writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: ErrScheduleInvalid.Error()})
			return
		}
		saved, saveErr := controller.scheduleStore.SetBackupDefault(request.Context(), body)
		if saveErr != nil {
			writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: saveErr.Error()})
			return
		}
		writeAppJSON(writer, http.StatusOK, appAPIResponse{Accepted: true, Schedules: &saved})
		return
	}
	if rawAppID, ok := strings.CutPrefix(reqPath, "/api/schedules/backup/apps/"); ok && rawAppID != "" && !strings.Contains(rawAppID, "/") {
		appID, err := url.PathUnescape(rawAppID)
		if err != nil || !validID(appID) {
			writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: ErrScheduleInvalid.Error()})
			return
		}
		switch request.Method {
		case http.MethodPut, http.MethodPost:
			body, decErr := decodeStrictJSON[BackupSchedulePolicy](request)
			if decErr != nil {
				writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: ErrScheduleInvalid.Error()})
				return
			}
			if len(body.HostBinds) > 0 {
				app, found := controller.appByID(appID)
				if _, err := selectedBindPlans(app.Compose, body.HostBinds); !found || err != nil {
					writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: "定时备份挂载与应用不匹配，请重新选择"})
					return
				}
			}
			saved, saveErr := controller.scheduleStore.SetAppBackupSchedule(request.Context(), appID, body)
			if saveErr != nil {
				writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: saveErr.Error()})
				return
			}
			writeAppJSON(writer, http.StatusOK, appAPIResponse{Accepted: true, Schedules: &saved})
		case http.MethodDelete:
			saved, delErr := controller.scheduleStore.DeleteAppBackupSchedule(request.Context(), appID)
			if delErr != nil {
				writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: delErr.Error()})
				return
			}
			writeAppJSON(writer, http.StatusOK, appAPIResponse{Accepted: true, Schedules: &saved})
		default:
			writer.Header().Set("Allow", "PUT, POST, DELETE")
			writeAppJSON(writer, http.StatusMethodNotAllowed, appAPIResponse{Error: "method not allowed"})
		}
		return
	}
	if reqPath == "/api/schedules/auto-update" {
		if request.Method != http.MethodPut && request.Method != http.MethodPost {
			writer.Header().Set("Allow", "PUT, POST")
			writeAppJSON(writer, http.StatusMethodNotAllowed, appAPIResponse{Error: "method not allowed"})
			return
		}
		body, err := decodeStrictJSON[AutoUpdateSchedulePolicy](request)
		if err != nil {
			writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: ErrScheduleInvalid.Error()})
			return
		}
		saved, saveErr := controller.scheduleStore.SetAutoUpdatePolicy(request.Context(), body)
		if saveErr != nil {
			writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: saveErr.Error()})
			return
		}
		writeAppJSON(writer, http.StatusOK, appAPIResponse{Accepted: true, Schedules: &saved})
		return
	}
	if rawAppID, ok := strings.CutPrefix(reqPath, "/api/schedules/auto-update/apps/"); ok && rawAppID != "" && !strings.Contains(rawAppID, "/") {
		appID, err := url.PathUnescape(rawAppID)
		if err != nil || !validID(appID) {
			writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: ErrScheduleInvalid.Error()})
			return
		}
		switch request.Method {
		case http.MethodPut, http.MethodPost:
			body, decErr := decodeStrictJSON[AutoUpdateAppOverride](request)
			if decErr != nil {
				writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: ErrScheduleInvalid.Error()})
				return
			}
			saved, saveErr := controller.scheduleStore.SetAppAutoUpdateOverride(request.Context(), appID, body)
			if saveErr != nil {
				writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: saveErr.Error()})
				return
			}
			writeAppJSON(writer, http.StatusOK, appAPIResponse{Accepted: true, Schedules: &saved})
		case http.MethodDelete:
			saved, delErr := controller.scheduleStore.DeleteAppAutoUpdateOverride(request.Context(), appID)
			if delErr != nil {
				writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: delErr.Error()})
				return
			}
			writeAppJSON(writer, http.StatusOK, appAPIResponse{Accepted: true, Schedules: &saved})
		default:
			writer.Header().Set("Allow", "PUT, POST, DELETE")
			writeAppJSON(writer, http.StatusMethodNotAllowed, appAPIResponse{Error: "method not allowed"})
		}
		return
	}
	http.NotFound(writer, request)
}

func (controller *Controller) serveAutomationCheckUpdates(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodPost {
		writer.Header().Set("Allow", http.MethodPost)
		writeAppJSON(writer, http.StatusMethodNotAllowed, appAPIResponse{Error: "method not allowed"})
		return
	}
	if _, err := controller.uiIdentity(request); err != nil {
		writeAppJSON(writer, http.StatusForbidden, appAPIResponse{Error: ErrUnauthorized.Error()})
		return
	}
	body, err := decodeStrictJSON[automationCheckUpdatesRequest](request)
	if err != nil {
		writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: "更新巡检请求无效"})
		return
	}
	if body.AgentID != "" && !validAgentID(strings.TrimSpace(body.AgentID)) {
		writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: diskCleanupAgentIDInvalidError})
		return
	}
	if body.AppID != "" && !validID(strings.TrimSpace(body.AppID)) {
		writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: "应用标识无效"})
		return
	}
	if request.URL.Query().Get("async") == "1" {
		task, submitErr := controller.asyncJobs.Submit(asyncTaskSpec{
			Kind:       TaskKindAutomationCheck,
			Source:     ActivitySourceManual,
			AppID:      strings.TrimSpace(body.AppID),
			AgentID:    strings.TrimSpace(body.AgentID),
			Summary:    "立即巡检镜像更新",
			Cancelable: true,
		}, func(taskCtx context.Context, rep *taskProgressReporter) error {
			rep.Update("checking", 20, "正在刷新镜像版本与摘要")
			report, checkErr := controller.checkUpdatesNow(taskCtx, body, false)
			if checkErr != nil {
				return checkErr
			}
			rep.Update("completed", 100, fmt.Sprintf("巡检完成：%d 个应用，%d 个可更新，%d 个已应用", report.CheckedApps, report.UpdatesAvailable, report.Applied))
			return nil
		})
		if submitErr != nil {
			writeAppJSON(writer, http.StatusServiceUnavailable, appAPIResponse{Error: submitErr.Error()})
			return
		}
		writeAppJSON(writer, http.StatusAccepted, appAPIResponse{Accepted: true, Task: &task})
		return
	}
	report, checkErr := controller.CheckUpdatesNow(request.Context(), body)
	if checkErr != nil {
		writeAppJSON(writer, appStatus(checkErr), appAPIResponse{Error: checkErr.Error()})
		return
	}
	writeAppJSON(writer, http.StatusOK, appAPIResponse{Accepted: true, UpdateCheck: &report})
}

func (controller *Controller) serveActivities(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodGet && request.Method != http.MethodHead {
		writer.Header().Set("Allow", "GET, HEAD")
		writeAppJSON(writer, http.StatusMethodNotAllowed, appAPIResponse{Error: "method not allowed"})
		return
	}
	if _, err := controller.uiIdentity(request); err != nil {
		writeAppJSON(writer, http.StatusForbidden, appAPIResponse{Error: ErrUnauthorized.Error()})
		return
	}
	q := request.URL.Query()
	limit := 0
	if rawLimit := strings.TrimSpace(q.Get("limit")); rawLimit != "" {
		if parsed, err := strconv.Atoi(rawLimit); err == nil && parsed > 0 {
			limit = parsed
		}
	}
	records, active, err := controller.asyncJobs.ListActivities(request.Context(), ActivityFilter{
		Kind:    strings.TrimSpace(q.Get("kind")),
		Source:  strings.TrimSpace(q.Get("source")),
		Status:  strings.TrimSpace(q.Get("status")),
		AppID:   strings.TrimSpace(q.Get("app_id")),
		AgentID: strings.TrimSpace(q.Get("agent_id")),
		Limit:   limit,
	})
	if err != nil && len(records) == 0 && len(active) == 0 {
		writeAppJSON(writer, appStatus(err), appAPIResponse{Error: err.Error()})
		return
	}
	writeAppJSON(writer, http.StatusOK, appAPIResponse{
		Activities:  records,
		ActiveTasks: active,
	})
}

func (controller *Controller) serveTasksAPI(writer http.ResponseWriter, request *http.Request, reqPath string) {
	if _, err := controller.uiIdentity(request); err != nil {
		writeAppJSON(writer, http.StatusForbidden, appAPIResponse{Error: ErrUnauthorized.Error()})
		return
	}
	rest, found := strings.CutPrefix(reqPath, "/api/tasks/")
	if !found || rest == "" {
		http.NotFound(writer, request)
		return
	}
	rawID, sub, hasSub := strings.Cut(rest, "/")
	taskID, err := url.PathUnescape(rawID)
	if err != nil || !boundedText(taskID, 128) {
		writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: "任务标识无效"})
		return
	}
	if hasSub {
		if sub != "cancel" {
			http.NotFound(writer, request)
			return
		}
		if request.Method != http.MethodPost {
			writer.Header().Set("Allow", http.MethodPost)
			writeAppJSON(writer, http.StatusMethodNotAllowed, appAPIResponse{Error: "method not allowed"})
			return
		}
		rec, cancelErr := controller.asyncJobs.CancelTask(request.Context(), taskID)
		if cancelErr != nil {
			if errors.Is(cancelErr, ErrTaskNotFound) {
				writeAppJSON(writer, http.StatusNotFound, appAPIResponse{Error: "任务不存在"})
				return
			}
			if errors.Is(cancelErr, ErrTaskAlreadyFinished) {
				writeAppJSON(writer, http.StatusConflict, appAPIResponse{Task: &rec, Error: "任务已结束，无法取消"})
				return
			}
			writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: cancelErr.Error()})
			return
		}
		writeAppJSON(writer, http.StatusOK, appAPIResponse{Accepted: true, Task: &rec})
		return
	}
	if request.Method != http.MethodGet && request.Method != http.MethodHead {
		writer.Header().Set("Allow", "GET, HEAD")
		writeAppJSON(writer, http.StatusMethodNotAllowed, appAPIResponse{Error: "method not allowed"})
		return
	}
	result, ok, getErr := controller.asyncJobs.GetTask(request.Context(), taskID)
	if getErr != nil {
		writeAppJSON(writer, appStatus(getErr), appAPIResponse{Error: getErr.Error()})
		return
	}
	if !ok {
		writeAppJSON(writer, http.StatusNotFound, appAPIResponse{Error: "任务不存在"})
		return
	}
	writeAppJSON(writer, http.StatusOK, appAPIResponse{
		Task:         &result.Record,
		BackupRecord: result.BackupRecord,
		App:          result.App,
	})
}
