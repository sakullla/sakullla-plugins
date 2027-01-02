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
	"regexp"
	"strings"
	"time"

	pluginsdk "github.com/sakullla/nginx-reverse-emby/plugin-sdk/go"
)

const (
	pluginCallEngineName          = "engine.report"
	pluginCallComposeName         = "compose"
	pluginCallImageName           = "image"
	pluginCallFilesName           = "files"
	pluginCallVolumeName          = "volume"
	pluginCallBackupPackName      = "backup-pack"
	hostHTTPRuleOperation         = pluginsdk.HostRuntimeHTTPRule
	hostHTTPBackendOfferOperation = "http.backend-offer"
	hostHTTPRuleActionCreate      = pluginsdk.HTTPRuleActionCreate
	hostHTTPRuleActionList        = "list"
	hostHTTPRuleActionDelete      = "delete"
	pluginAppsStateKey            = "apps"
	pluginRuntimeStateKey         = "app-runtime"
	pluginDeploymentsStateKey     = "deployments"
	pluginBackupsStateKey         = "backups"
)

type hostRuntimeCaller interface {
	Call(context.Context, pluginsdk.HostRuntimeCall, any) error
}

type hostCapabilityRuntime struct {
	agentJobs bool
	client    hostRuntimeCaller
	backups   *persistedBackupStore
}

type hostOperationKeyContextKey struct{}

func withHostOperationKey(ctx context.Context, operationID string) context.Context {
	operationID = strings.TrimSpace(operationID)
	if ctx == nil || operationID == "" {
		return ctx
	}
	return context.WithValue(ctx, hostOperationKeyContextKey{}, operationID)
}

func hostOperationKeyFromContext(ctx context.Context) string {
	if ctx == nil {
		return ""
	}
	value, _ := ctx.Value(hostOperationKeyContextKey{}).(string)
	return strings.TrimSpace(value)
}

func newHostCapabilityRuntime(client hostRuntimeCaller) *hostCapabilityRuntime {
	if client == nil {
		return nil
	}
	runtime := &hostCapabilityRuntime{client: client}
	runtime.backups = newPersistedBackupStore(runtime)
	return runtime
}

func (runtime *hostCapabilityRuntime) Report(ctx context.Context, agentID string) (AgentEngineReport, error) {
	if !validAgentID(agentID) {
		return AgentEngineReport{}, errors.New("agent id is invalid")
	}
	if runtime == nil || runtime.client == nil {
		return AgentEngineReport{}, ErrTypedHandlesUnavailable
	}
	var raw map[string]any
	if err := runtime.pluginCall(ctx, agentID, pluginCallEngineName, map[string]any{"agent_id": agentID}, &raw); err != nil {
		return AgentEngineReport{}, err
	}
	encoded, err := json.Marshal(raw)
	if err != nil || localDockerEngineTarget(encoded) {
		return AgentEngineReport{}, ErrTypedHandlesUnavailable
	}
	report, err := DecodeAgentEngineReport(encoded)
	if err != nil {
		return AgentEngineReport{}, ErrTypedHandlesUnavailable
	}
	if report.AgentID != agentID {
		return AgentEngineReport{}, ErrTypedHandlesUnavailable
	}
	return normalizeAgentEngineReport(report), nil
}

func (runtime *hostCapabilityRuntime) LoadApps(ctx context.Context) ([]App, bool, error) {
	if runtime == nil || runtime.client == nil {
		return nil, false, ErrTypedHandlesUnavailable
	}
	var response struct {
		Found bool            `json:"found"`
		Value json.RawMessage `json:"value"`
	}
	if err := callHost(ctx, runtime.client, "state.get", map[string]any{"key": pluginAppsStateKey}, &response); err != nil {
		return nil, false, err
	}
	if !response.Found {
		return nil, false, nil
	}
	var apps []App
	if len(response.Value) == 0 || json.Unmarshal(response.Value, &apps) != nil || len(apps) > MaxApps {
		return nil, false, ErrTypedHandlesUnavailable
	}
	return cloneApps(apps), true, nil
}

func (runtime *hostCapabilityRuntime) StoreApps(ctx context.Context, apps []App) error {
	if runtime == nil || runtime.client == nil || len(apps) > MaxApps {
		return ErrTypedHandlesUnavailable
	}
	value, err := json.Marshal(cloneApps(apps))
	if err != nil || len(value) > MaxConfigBytes {
		return ErrTypedHandlesUnavailable
	}
	var response struct {
		Stored bool `json:"stored"`
	}
	if err := callHost(ctx, runtime.client, "state.put", map[string]any{"key": pluginAppsStateKey, "value": json.RawMessage(value)}, &response); err != nil {
		return err
	}
	if !response.Stored {
		return ErrTypedHandlesUnavailable
	}
	return nil
}

func (runtime *hostCapabilityRuntime) LoadRuntime(ctx context.Context) (map[string]bool, bool, error) {
	if runtime == nil || runtime.client == nil {
		return nil, false, ErrTypedHandlesUnavailable
	}
	var response struct {
		Found bool            `json:"found"`
		Value json.RawMessage `json:"value"`
	}
	if err := callHost(ctx, runtime.client, "state.get", map[string]any{"key": pluginRuntimeStateKey}, &response); err != nil {
		return nil, false, err
	}
	if !response.Found {
		return nil, false, nil
	}
	var values map[string]bool
	if len(response.Value) == 0 || json.Unmarshal(response.Value, &values) != nil || len(values) > MaxApps {
		return nil, false, ErrTypedHandlesUnavailable
	}
	return cloneAppRuntime(values), true, nil
}

func (runtime *hostCapabilityRuntime) StoreRuntime(ctx context.Context, values map[string]bool) error {
	if runtime == nil || runtime.client == nil || len(values) > MaxApps {
		return ErrTypedHandlesUnavailable
	}
	value, err := json.Marshal(cloneAppRuntime(values))
	if err != nil {
		return ErrTypedHandlesUnavailable
	}
	var response struct {
		Stored bool `json:"stored"`
	}
	if err := callHost(ctx, runtime.client, "state.put", map[string]any{"key": pluginRuntimeStateKey, "value": json.RawMessage(value)}, &response); err != nil {
		return err
	}
	if !response.Stored {
		return ErrTypedHandlesUnavailable
	}
	return nil
}

func (runtime *hostCapabilityRuntime) StartDeploy(ctx context.Context, app App) (DeployProgress, error) {
	return runtime.deployCall(ctx, app, "deploy-start")
}

func (runtime *hostCapabilityRuntime) DeployStatus(ctx context.Context, app App) (DeployProgress, error) {
	return runtime.deployCall(ctx, app, "deploy-status")
}

func (runtime *hostCapabilityRuntime) CancelDeploy(ctx context.Context, app App) error {
	progress, err := runtime.deployCall(ctx, app, "deploy-cancel")
	if err != nil {
		return err
	}
	if progress.Phase != deployPhaseCancelled {
		return ErrOperationFailed
	}
	return nil
}

func (runtime *hostCapabilityRuntime) deployCall(ctx context.Context, app App, action string) (DeployProgress, error) {
	if !validAgentID(app.AgentID) {
		return DeployProgress{}, ErrAgentOffline
	}
	payload := map[string]any{
		"action": action, "agent_id": app.AgentID, "app_id": app.ID, "workdir": app.WorkDir,
	}
	if action == "deploy-start" {
		payload["compose"] = app.Compose
		payload["env"] = app.Env
		if services := imageUpdateServices(ctx); len(services) > 0 {
			payload["services"] = services
			payload["image"] = app.Image
		}
	}
	var progress DeployProgress
	if err := runtime.compose(ctx, payload, &progress); err != nil {
		return DeployProgress{}, err
	}
	return progress, nil
}

func (runtime *hostCapabilityRuntime) ApplyApp(ctx context.Context, app App) error {
	if !validAgentID(app.AgentID) {
		return ErrAgentOffline
	}
	return runtime.compose(ctx, map[string]any{
		"action": "apply", "agent_id": app.AgentID, "app_id": app.ID,
		"compose": app.Compose, "workdir": app.WorkDir, "env": app.Env,
	}, nil)
}

func (runtime *hostCapabilityRuntime) Start(ctx context.Context, app App) error {
	return runtime.composeApp(ctx, app, map[string]any{"action": "start"}, nil)
}

func (runtime *hostCapabilityRuntime) Stop(ctx context.Context, app App) error {
	return runtime.composeApp(ctx, app, map[string]any{"action": "stop"}, nil)
}

func (runtime *hostCapabilityRuntime) Restart(ctx context.Context, app App) error {
	return runtime.composeApp(ctx, app, map[string]any{"action": "restart"}, nil)
}

func (runtime *hostCapabilityRuntime) ReadLogs(ctx context.Context, app App, service string) (string, error) {
	snapshot, err := runtime.ReadLogsSnapshot(ctx, app, service)
	if err != nil {
		return "", err
	}
	return snapshot.Logs, nil
}

func (runtime *hostCapabilityRuntime) ReadLogsSnapshot(ctx context.Context, app App, service string) (LogSnapshot, error) {
	var result LogSnapshot
	if err := runtime.composeApp(ctx, app, map[string]any{"action": "logs", "service": service}, &result); err != nil {
		return LogSnapshot{}, err
	}
	return result, nil
}

var (
	_ ServiceActionExecutor    = (*hostCapabilityRuntime)(nil)
	_ AppLogOptionsReader      = (*hostCapabilityRuntime)(nil)
	_ NodeStatsObserver        = (*hostCapabilityRuntime)(nil)
	_ ContainerInspector       = (*hostCapabilityRuntime)(nil)
	_ NodeResourcesHandle      = (*hostCapabilityRuntime)(nil)
	_ UnmanagedContainerHandle = (*hostCapabilityRuntime)(nil)
)

func (runtime *hostCapabilityRuntime) ServiceAction(ctx context.Context, app App, service, action string) (ServiceActionResult, error) {
	if !validAgentID(app.AgentID) {
		return ServiceActionResult{}, ErrAgentOffline
	}
	norm, ok := normalizeServiceAction(action)
	if !ok {
		return ServiceActionResult{}, ErrInvalidServiceAction
	}
	wireAction, _ := serviceActionWireName(norm)
	if err := validateAppServiceTarget(app, service); err != nil {
		return ServiceActionResult{}, err
	}
	var result ServiceActionResult
	err := runtime.pluginCallDetectLegacy(ctx, app.AgentID, pluginCallComposeName, map[string]any{
		"action":   wireAction,
		"agent_id": app.AgentID,
		"app_id":   app.ID,
		"service":  strings.TrimSpace(service),
	}, &result)
	if err != nil {
		if errors.Is(err, ErrAgentUnsupported) {
			return ServiceActionResult{
				Accepted:          false,
				Supported:         false,
				Action:            norm,
				Service:           strings.TrimSpace(service),
				UnsupportedReason: "legacy_agent",
			}, nil
		}
		return ServiceActionResult{}, err
	}
	if result.Action == "" {
		result.Action = norm
	}
	if result.Service == "" {
		result.Service = strings.TrimSpace(service)
	}
	return result, nil
}

func (runtime *hostCapabilityRuntime) ReadLogsWithOptions(ctx context.Context, app App, opts LogReadOptions) (LogReadResult, error) {
	if !validAgentID(app.AgentID) {
		return LogReadResult{}, ErrAgentOffline
	}
	clean, err := validateLogReadOptions(opts)
	if err != nil {
		return LogReadResult{}, err
	}
	if clean.Service != "" {
		if err := validateAppServiceTarget(app, clean.Service); err != nil {
			return LogReadResult{}, err
		}
	}
	payload := map[string]any{
		"action":   "logs",
		"agent_id": app.AgentID,
		"app_id":   app.ID,
		"service":  clean.Service,
	}
	if clean.IfLogsTag != "" {
		payload["if_logs_tag"] = clean.IfLogsTag
	}
	if clean.Tail > 0 {
		payload["tail"] = clean.Tail
	}
	if clean.Since != "" {
		payload["since"] = clean.Since
	}
	if clean.Until != "" {
		payload["until"] = clean.Until
	}
	if clean.Timestamps {
		payload["timestamps"] = true
	}
	if clean.Color {
		payload["color"] = true
	}
	var result LogReadResult
	if err := runtime.pluginCallDetectLegacy(ctx, app.AgentID, pluginCallComposeName, payload, &result); err != nil {
		if errors.Is(err, ErrAgentUnsupported) && clean.Until != "" {
			withoutUntil := clean
			withoutUntil.Until = ""
			retryPayload := map[string]any{
				"action":   "logs",
				"agent_id": app.AgentID,
				"app_id":   app.ID,
				"service":  withoutUntil.Service,
			}
			if withoutUntil.Tail > 0 {
				retryPayload["tail"] = withoutUntil.Tail
			}
			if withoutUntil.Since != "" {
				retryPayload["since"] = withoutUntil.Since
			}
			if withoutUntil.Timestamps {
				retryPayload["timestamps"] = true
			}
			if withoutUntil.Color {
				retryPayload["color"] = true
			}
			if retryErr := runtime.pluginCallDetectLegacy(ctx, app.AgentID, pluginCallComposeName, retryPayload, &result); retryErr == nil {
				result.UntilUnsupported = true
				if withoutUntil.hasUpgradedFlags() && !result.OptionsSupported {
					result.LegacyFallback = true
				}
				return result, nil
			}
		}
		if errors.Is(err, ErrAgentUnsupported) && clean.hasUpgradedFlags() {
			fallback, fbErr := runtime.ReadLogsSnapshot(ctx, app, clean.Service)
			if fbErr != nil {
				return LogReadResult{}, fbErr
			}
			return LogReadResult{
				Logs:             fallback.Logs,
				Truncated:        fallback.Truncated,
				OptionsSupported: false,
				LegacyFallback:   true,
				UntilUnsupported: clean.Until != "",
			}, nil
		}
		return LogReadResult{}, err
	}
	// Legacy v0.4.0 Agent ignores extra JSON fields and omits options_supported.
	if clean.hasUpgradedFlags() && !result.OptionsSupported {
		result.LegacyFallback = true
	}
	// Legacy v0.5.x Agent supports options_supported but ignores unknown "until".
	if clean.Until != "" && result.Until == "" && !result.UntilUnsupported {
		result.UntilUnsupported = true
	}
	return result, nil
}

func (runtime *hostCapabilityRuntime) CheckComposeConfig(ctx context.Context, agentID, compose, env string) (ComposeEngineCheckResult, error) {
	if !validAgentID(agentID) {
		return ComposeEngineCheckResult{}, ErrAgentOffline
	}
	if strings.TrimSpace(compose) == "" || len(compose) > MaxConfigBytes {
		return ComposeEngineCheckResult{}, ErrInvalidCompose
	}
	payload := map[string]any{
		"action":   "config-check",
		"agent_id": agentID,
		"compose":  compose,
	}
	if strings.TrimSpace(env) != "" {
		payload["env"] = env
	}
	var result ComposeEngineCheckResult
	if err := runtime.pluginCallDetectLegacy(ctx, agentID, pluginCallComposeName, payload, &result); err != nil {
		// Only an explicit unsupported action identifies an older Agent.
		if !errors.Is(err, ErrAgentUnsupported) {
			return ComposeEngineCheckResult{}, err
		}
		return ComposeEngineCheckResult{
			Supported:         false,
			Valid:             true,
			UnsupportedReason: "legacy_agent",
		}, nil
	}
	return result, nil
}

func (runtime *hostCapabilityRuntime) ObserveNodeStatsBatch(ctx context.Context, agentID string, apps []App) (NodeStatsSnapshot, error) {
	if !validAgentID(agentID) {
		return NodeStatsSnapshot{}, ErrAgentOffline
	}
	items := make([]composeRuntimeBatchItem, 0, len(apps))
	for _, app := range apps {
		services := appServiceNames(app)
		if len(services) == 0 {
			continue
		}
		items = append(items, composeRuntimeBatchItem{
			AppID:    app.ID,
			Services: services,
		})
	}
	if len(items) == 0 {
		return NodeStatsSnapshot{
			AgentID:   agentID,
			Supported: true,
			Available: true,
			Apps:      map[string]AppStatsSnapshot{},
		}, nil
	}
	payload := map[string]any{
		"action":   "stats-batch",
		"agent_id": agentID,
		"apps":     items,
	}
	snap, err := callReadWithBoundedRetry(ctx, defaultReadRetryDelay, defaultReadRetryMinBudget, func(callCtx context.Context) (NodeStatsSnapshot, error) {
		var result NodeStatsSnapshot
		callErr := runtime.pluginCallDetectLegacy(callCtx, agentID, pluginCallComposeName, payload, &result)
		return result, callErr
	})
	if err != nil {
		if errors.Is(err, ErrAgentUnsupported) {
			return NodeStatsSnapshot{
				AgentID:           agentID,
				Supported:         false,
				Available:         false,
				UnsupportedReason: "legacy_agent",
				Apps:              map[string]AppStatsSnapshot{},
			}, nil
		}
		return NodeStatsSnapshot{}, err
	}
	snap.AgentID = agentID
	if snap.Apps == nil {
		snap.Apps = map[string]AppStatsSnapshot{}
	}
	return snap, nil
}

func (runtime *hostCapabilityRuntime) InspectServiceContainers(ctx context.Context, app App, service string) (ContainerInspectResult, error) {
	if !validAgentID(app.AgentID) {
		return ContainerInspectResult{}, ErrAgentOffline
	}
	service = strings.TrimSpace(service)
	if service != "" {
		if err := validateAppServiceTarget(app, service); err != nil {
			return ContainerInspectResult{}, err
		}
	}
	payload := map[string]any{
		"action":   "container-inspect",
		"agent_id": app.AgentID,
		"app_id":   app.ID,
		"service":  service,
	}
	return runtime.inspectContainersCall(ctx, app.AgentID, payload)
}

func (runtime *hostCapabilityRuntime) InspectContainersByID(ctx context.Context, agentID string, containerIDs []string) (ContainerInspectResult, error) {
	if !validAgentID(agentID) {
		return ContainerInspectResult{}, ErrAgentOffline
	}
	if len(containerIDs) == 0 {
		return ContainerInspectResult{Supported: true, Containers: []ScrubbedContainerInspect{}}, nil
	}
	if len(containerIDs) > maxInspectTargets {
		return ContainerInspectResult{}, fmt.Errorf("%w: inspect container targets", ErrBoundExceeded)
	}
	clean := make([]string, 0, len(containerIDs))
	for _, raw := range containerIDs {
		id := strings.TrimSpace(raw)
		if !validInspectContainerTarget(id) {
			return ContainerInspectResult{}, errors.New("container inspect target is invalid")
		}
		clean = append(clean, id)
	}
	payload := map[string]any{
		"action":        "container-inspect",
		"agent_id":      agentID,
		"container_ids": clean,
	}
	return runtime.inspectContainersCall(ctx, agentID, payload)
}

func (runtime *hostCapabilityRuntime) inspectContainersCall(ctx context.Context, agentID string, payload map[string]any) (ContainerInspectResult, error) {
	res, err := callReadWithBoundedRetry(ctx, defaultReadRetryDelay, defaultReadRetryMinBudget, func(callCtx context.Context) (ContainerInspectResult, error) {
		var result ContainerInspectResult
		callErr := runtime.pluginCallDetectLegacy(callCtx, agentID, pluginCallComposeName, payload, &result)
		return result, callErr
	})
	if err != nil {
		if errors.Is(err, ErrAgentUnsupported) {
			return ContainerInspectResult{
				Supported:         false,
				UnsupportedReason: "legacy_agent",
				Containers:        []ScrubbedContainerInspect{},
			}, nil
		}
		return ContainerInspectResult{}, err
	}
	// Defense-in-depth scrubbing on the control plane in addition to dockerproxy & Agent.
	res.Containers = sanitizeScrubbedContainers(res.Containers)
	return res, nil
}

func (runtime *hostCapabilityRuntime) ObserveNodeResources(ctx context.Context, agentID string) (NodeResourcesSnapshot, error) {
	if !validAgentID(agentID) {
		return NodeResourcesSnapshot{}, ErrAgentOffline
	}
	payload := map[string]any{
		"action":   "resources-snapshot",
		"agent_id": agentID,
	}
	snap, err := callReadWithBoundedRetry(ctx, defaultReadRetryDelay, defaultReadRetryMinBudget, func(callCtx context.Context) (NodeResourcesSnapshot, error) {
		var result NodeResourcesSnapshot
		callErr := runtime.pluginCallDetectLegacy(callCtx, agentID, pluginCallImageName, payload, &result)
		return result, callErr
	})
	if err != nil {
		if errors.Is(err, ErrAgentOffline) || errors.Is(err, context.DeadlineExceeded) || (ctx != nil && ctx.Err() != nil) {
			return NodeResourcesSnapshot{}, err
		}
		// A working system df preserves the overview, but cannot establish why
		// the details RPC failed. Only explicit capability errors indicate legacy.
		report, dfErr := runtime.PreviewDiskCleanup(ctx, agentID)
		if dfErr == nil && report.Status == diskCleanupStatusSuccess {
			reason := resourceDetailsUnavailable
			if errors.Is(err, ErrAgentUnsupported) {
				reason = "legacy_agent"
			}
			return NodeResourcesSnapshot{
				AgentID:           agentID,
				Supported:         true,
				DetailsSupported:  false,
				UnsupportedReason: reason,
				DiskUsage:         report.Usage,
				DiskReport:        &report,
				Images:            []NodeImageItem{},
				Volumes:           []NodeVolumeItem{},
				Networks:          []NodeNetworkItem{},
			}, nil
		}
		if errors.Is(dfErr, context.DeadlineExceeded) {
			return NodeResourcesSnapshot{}, dfErr
		}
		if ctx != nil && ctx.Err() != nil {
			if dfErr != nil {
				return NodeResourcesSnapshot{}, dfErr
			}
			return NodeResourcesSnapshot{}, ctx.Err()
		}
		if errors.Is(err, ErrAgentUnsupported) {
			return NodeResourcesSnapshot{
				AgentID:           agentID,
				Supported:         false,
				DetailsSupported:  false,
				UnsupportedReason: "legacy_agent",
				Images:            []NodeImageItem{},
				Volumes:           []NodeVolumeItem{},
				Networks:          []NodeNetworkItem{},
			}, nil
		}
		return NodeResourcesSnapshot{}, err
	}
	snap.AgentID = agentID
	if snap.Images == nil {
		snap.Images = []NodeImageItem{}
	}
	if snap.Volumes == nil {
		snap.Volumes = []NodeVolumeItem{}
	}
	if snap.Networks == nil {
		snap.Networks = []NodeNetworkItem{}
	}
	return snap, nil
}

func (runtime *hostCapabilityRuntime) RemoveUnusedImage(ctx context.Context, agentID, imageRef string) (NodeImageRemoveResult, error) {
	if !validAgentID(agentID) {
		return NodeImageRemoveResult{}, ErrAgentOffline
	}
	imageRef = strings.TrimSpace(imageRef)
	if !validImageRemoveRef(imageRef) {
		return NodeImageRemoveResult{}, errors.New("image reference is invalid")
	}
	var result NodeImageRemoveResult
	err := runtime.pluginCallDetectLegacy(ctx, agentID, pluginCallImageName, map[string]any{
		"action":   "remove-image",
		"agent_id": agentID,
		"image":    imageRef,
	}, &result)
	if err != nil {
		if errors.Is(err, ErrAgentUnsupported) {
			return NodeImageRemoveResult{
				Accepted:          false,
				Supported:         false,
				Image:             imageRef,
				UnsupportedReason: "legacy_agent",
			}, nil
		}
		return NodeImageRemoveResult{}, err
	}
	if result.Image == "" {
		result.Image = imageRef
	}
	return result, nil
}

func (runtime *hostCapabilityRuntime) InspectNodeResource(ctx context.Context, agentID, kind, name string) (NodeResourceInspectResult, error) {
	if !validAgentID(agentID) {
		return NodeResourceInspectResult{}, ErrAgentOffline
	}
	normKind, ok := normalizeNodeResourceKind(kind)
	if !ok {
		return NodeResourceInspectResult{}, errors.New("resource inspect kind is invalid")
	}
	name = strings.TrimSpace(name)
	if !validInspectContainerTarget(name) {
		return NodeResourceInspectResult{}, errors.New("resource inspect target is invalid")
	}
	payload := map[string]any{
		"action":   "resource-inspect",
		"agent_id": agentID,
		"kind":     normKind,
		"name":     name,
	}
	res, err := callReadWithBoundedRetry(ctx, defaultReadRetryDelay, defaultReadRetryMinBudget, func(callCtx context.Context) (NodeResourceInspectResult, error) {
		var result NodeResourceInspectResult
		callErr := runtime.pluginCallDetectLegacy(callCtx, agentID, pluginCallImageName, payload, &result)
		return result, callErr
	})
	if err != nil {
		if errors.Is(err, ErrAgentOffline) || errors.Is(err, context.DeadlineExceeded) || (ctx != nil && ctx.Err() != nil) {
			return NodeResourceInspectResult{}, err
		}
		// Control-plane host RPC scrubs plugin.call unknown-action errors; treat
		// non-offline/non-timeout failures as legacy Agent fallback so UI degrades cleanly.
		return NodeResourceInspectResult{
			AgentID:           agentID,
			Kind:              normKind,
			Name:              name,
			Supported:         false,
			Found:             false,
			UnsupportedReason: "legacy_agent",
		}, nil
	}
	res.AgentID = agentID
	res.Kind = normKind
	res.Name = name
	if res.Volume != nil {
		cleaned := sanitizeScrubbedVolume(*res.Volume)
		res.Volume = &cleaned
	}
	if res.Network != nil {
		cleaned := sanitizeScrubbedNetwork(*res.Network)
		res.Network = &cleaned
	}
	return res, nil
}

func (runtime *hostCapabilityRuntime) DiscoverUnmanagedContainers(ctx context.Context, agentID string, managedAppIDs []string) (UnmanagedDiscoveryResult, error) {
	if !validAgentID(agentID) {
		return UnmanagedDiscoveryResult{}, ErrAgentOffline
	}
	if len(managedAppIDs) > MaxApps {
		return UnmanagedDiscoveryResult{}, fmt.Errorf("%w: managed app ids", ErrBoundExceeded)
	}
	payload := map[string]any{
		"action":          "unmanaged-discover",
		"agent_id":        agentID,
		"managed_app_ids": managedAppIDs,
	}
	res, err := callReadWithBoundedRetry(ctx, defaultReadRetryDelay, defaultReadRetryMinBudget, func(callCtx context.Context) (UnmanagedDiscoveryResult, error) {
		var result UnmanagedDiscoveryResult
		callErr := runtime.pluginCallDetectLegacy(callCtx, agentID, pluginCallComposeName, payload, &result)
		return result, callErr
	})
	if err != nil {
		if errors.Is(err, ErrAgentUnsupported) {
			return UnmanagedDiscoveryResult{
				AgentID:           agentID,
				Supported:         false,
				UnsupportedReason: "legacy_agent",
				Groups:            []UnmanagedGroup{},
			}, nil
		}
		return UnmanagedDiscoveryResult{}, err
	}
	res.AgentID = agentID
	if res.Groups == nil {
		res.Groups = []UnmanagedGroup{}
	}
	return res, nil
}

func (runtime *hostCapabilityRuntime) StopContainers(ctx context.Context, agentID string, containerIDs []string) (ContainerStopResult, error) {
	if !validAgentID(agentID) {
		return ContainerStopResult{}, ErrAgentOffline
	}
	if len(containerIDs) == 0 {
		return ContainerStopResult{}, errors.New("container ids are required")
	}
	if len(containerIDs) > maxInspectTargets {
		return ContainerStopResult{}, fmt.Errorf("%w: container stop targets", ErrBoundExceeded)
	}
	clean := make([]string, 0, len(containerIDs))
	for _, raw := range containerIDs {
		id := strings.TrimSpace(raw)
		if !validHexContainerID(id) {
			return ContainerStopResult{}, errors.New("container id is invalid")
		}
		clean = append(clean, id)
	}
	var result ContainerStopResult
	err := runtime.pluginCallDetectLegacy(ctx, agentID, pluginCallComposeName, map[string]any{
		"action":        "container-stop",
		"agent_id":      agentID,
		"container_ids": clean,
	}, &result)
	if err != nil {
		if errors.Is(err, ErrAgentUnsupported) {
			return ContainerStopResult{
				Accepted:          false,
				Supported:         false,
				UnsupportedReason: "legacy_agent",
			}, nil
		}
		return ContainerStopResult{}, err
	}
	return result, nil
}

var _ BatchAppRuntimeObserver = (*hostCapabilityRuntime)(nil)

func (runtime *hostCapabilityRuntime) ObserveAppRuntime(ctx context.Context, app App) (AppRuntimeObservation, error) {
	services := appServiceNames(app)
	if len(services) == 0 {
		return AppRuntimeObservation{Services: []ServiceRuntimeStatus{}}, nil
	}
	var result AppRuntimeObservation
	if err := runtime.composeApp(ctx, app, map[string]any{
		"action":   "runtime-status",
		"services": services,
	}, &result); err != nil {
		return AppRuntimeObservation{}, err
	}
	return result, nil
}

func (runtime *hostCapabilityRuntime) ObserveAppsRuntimeBatch(ctx context.Context, agentID string, apps []App) (map[string]AppRuntimeObservation, error) {
	if !validAgentID(agentID) {
		return nil, ErrAgentOffline
	}
	if len(apps) == 0 {
		return map[string]AppRuntimeObservation{}, nil
	}
	observations := make(map[string]AppRuntimeObservation, len(apps))
	items := make([]composeRuntimeBatchItem, 0, len(apps))
	itemApps := make([]App, 0, len(apps))
	for _, app := range apps {
		services := appServiceNames(app)
		if len(services) == 0 {
			observations[app.ID] = AppRuntimeObservation{Services: []ServiceRuntimeStatus{}}
			continue
		}
		items = append(items, composeRuntimeBatchItem{
			AppID:    app.ID,
			Services: services,
		})
		itemApps = append(itemApps, app)
	}
	if len(items) == 0 {
		return observations, nil
	}
	var result AppRuntimeBatchObservation
	batchPayload := map[string]any{
		"action":   "runtime-status-batch",
		"agent_id": agentID,
		"apps":     items,
	}
	err := runtime.compose(ctx, batchPayload, &result)
	if err != nil {
		classified := classifyRuntimeProbeError(ctx, err)
		// Under high-latency packet loss or a brief task-stream reconnect, retry
		// the lightweight single-RPC batch probe once before falling back or failing.
		if !errors.Is(classified, ErrAgentOffline) &&
			!strings.Contains(strings.ToLower(err.Error()), "is unknown") &&
			hasRemainingRetryBudget(ctx, 6*time.Second) {
			retryTimer := time.NewTimer(600 * time.Millisecond)
			select {
			case <-ctx.Done():
				retryTimer.Stop()
			case <-retryTimer.C:
				result = AppRuntimeBatchObservation{}
				err = runtime.compose(ctx, batchPayload, &result)
				classified = classifyRuntimeProbeError(ctx, err)
			}
		}
		if err != nil {
			if errors.Is(classified, ErrAgentOffline) || errors.Is(classified, context.DeadlineExceeded) || ctx.Err() != nil {
				return nil, classified
			}
			if strings.Contains(strings.ToLower(err.Error()), "is unknown") {
				return runtime.observeAppsRuntimePerAppFallback(ctx, itemApps, observations)
			}
			// Control-plane host RPC scrubs plugin.call errors; probe one canary app
			// to detect an older agent lacking runtime-status-batch without spamming
			// N RPCs if the daemon or node is genuinely unavailable.
			canaryObs, canaryErr := runtime.ObserveAppRuntime(ctx, itemApps[0])
			if canaryErr != nil {
				if errors.Is(canaryErr, context.DeadlineExceeded) || ctx.Err() != nil {
					return nil, classifyRuntimeProbeError(ctx, canaryErr)
				}
				return nil, classified
			}
			observations[itemApps[0].ID] = canaryObs
			if len(itemApps) == 1 {
				return observations, nil
			}
			return runtime.observeAppsRuntimePerAppFallback(ctx, itemApps[1:], observations)
		}
	}
	for _, app := range itemApps {
		if obs, ok := result.Apps[app.ID]; ok {
			observations[app.ID] = obs
		} else {
			observations[app.ID] = AppRuntimeObservation{Services: []ServiceRuntimeStatus{}}
		}
	}
	return observations, nil
}

func (runtime *hostCapabilityRuntime) observeAppsRuntimePerAppFallback(ctx context.Context, apps []App, base map[string]AppRuntimeObservation) (map[string]AppRuntimeObservation, error) {
	succeeded := len(base)
	var firstErr error
	for _, app := range apps {
		obs, err := runtime.ObserveAppRuntime(ctx, app)
		if err != nil {
			classified := classifyRuntimeProbeError(ctx, err)
			if errors.Is(classified, ErrAgentOffline) || errors.Is(classified, context.DeadlineExceeded) || ctx.Err() != nil {
				return nil, classified
			}
			if firstErr == nil {
				firstErr = classified
			}
			base[app.ID] = AppRuntimeObservation{Error: publicRuntimeProbeError(classified)}
			continue
		}
		succeeded++
		base[app.ID] = obs
	}
	if succeeded == 0 && firstErr != nil {
		return nil, firstErr
	}
	return base, nil
}

func (runtime *hostCapabilityRuntime) RemoveApp(ctx context.Context, app App) error {
	payload := map[string]any{"action": "remove"}
	if images := appImageRefs(app); len(images) > 0 {
		payload["images"] = images
	}
	return runtime.composeApp(ctx, app, payload, nil)
}

const (
	diskCleanupFailureDockerUnavailable = "docker-unavailable"
	diskCleanupFailureReadonlyStats     = "readonly-stats"
)

type DiskUsageCategory struct {
	Total       int    `json:"total"`
	Active      int    `json:"active"`
	Size        string `json:"size,omitempty"`
	Reclaimable string `json:"reclaimable,omitempty"`
}

type DiskCleanupUsage struct {
	Images       *DiskUsageCategory `json:"images,omitempty"`
	Containers   *DiskUsageCategory `json:"containers,omitempty"`
	LocalVolumes *DiskUsageCategory `json:"local_volumes,omitempty"`
	BuildCache   *DiskUsageCategory `json:"build_cache,omitempty"`
}

type DiskCleanupUsageDelta struct {
	ImagesBytes         int64  `json:"images_bytes,omitempty"`
	ContainersBytes     int64  `json:"containers_bytes,omitempty"`
	LocalVolumesBytes   int64  `json:"local_volumes_bytes,omitempty"`
	BuildCacheBytes     int64  `json:"build_cache_bytes,omitempty"`
	TotalReclaimedBytes int64  `json:"total_reclaimed_bytes,omitempty"`
	TotalReclaimedText  string `json:"total_reclaimed_text,omitempty"`
}

type DiskCleanupReport struct {
	Accepted           bool                   `json:"accepted"`
	Preview            bool                   `json:"preview"`
	Empty              bool                   `json:"empty"`
	Unchanged          bool                   `json:"unchanged,omitempty"`
	Status             string                 `json:"status,omitempty"`
	FailureKind        string                 `json:"failure_kind,omitempty"`
	Images             string                 `json:"images,omitempty"`
	ImagesStatus       string                 `json:"images_status,omitempty"`
	BuilderCache       string                 `json:"builder_cache,omitempty"`
	BuilderCacheStatus string                 `json:"builder_cache_status,omitempty"`
	Usage              *DiskCleanupUsage      `json:"usage,omitempty"`
	BeforeUsage        *DiskCleanupUsage      `json:"before_usage,omitempty"`
	AfterUsage         *DiskCleanupUsage      `json:"after_usage,omitempty"`
	UsageDelta         *DiskCleanupUsageDelta `json:"usage_delta,omitempty"`
}

type DiskCleanupHandle interface {
	PreviewDiskCleanup(context.Context, string) (DiskCleanupReport, error)
	ApplyDiskCleanup(context.Context, string, bool) (DiskCleanupReport, error)
}

func (runtime *hostCapabilityRuntime) PreviewDiskCleanup(ctx context.Context, agentID string) (DiskCleanupReport, error) {
	return runtime.diskCleanup(ctx, agentID, "preview", false)
}

func (runtime *hostCapabilityRuntime) ApplyDiskCleanup(ctx context.Context, agentID string, confirm bool) (DiskCleanupReport, error) {
	return runtime.diskCleanup(ctx, agentID, "prune", confirm)
}

func (runtime *hostCapabilityRuntime) diskCleanup(ctx context.Context, agentID, action string, confirm bool) (DiskCleanupReport, error) {
	if runtime == nil || runtime.client == nil {
		return DiskCleanupReport{}, ErrTypedHandlesUnavailable
	}
	if !validAgentID(agentID) {
		return DiskCleanupReport{}, ErrAgentOffline
	}
	var result DiskCleanupReport
	if err := runtime.pluginCall(ctx, agentID, pluginCallImageName, map[string]any{
		"action": action, "agent_id": agentID, "confirm": confirm,
	}, &result); err != nil {
		return DiskCleanupReport{}, err
	}
	return result, nil
}

func (runtime *hostCapabilityRuntime) Create(ctx context.Context, spec HTTPRuleSpec) (HostHTTPRule, error) {
	if runtime == nil || runtime.client == nil {
		return HostHTTPRule{}, ErrTypedHandlesUnavailable
	}
	if !validAgentID(spec.AgentID) {
		return HostHTTPRule{}, ErrAgentOffline
	}
	var created hostHTTPRuleWire
	if err := callHostWithOperation(ctx, runtime.client, hostHTTPRuleOperation, hostOperationKeyFromContext(ctx), map[string]any{
		"action": hostHTTPRuleActionCreate, "agent_id": spec.AgentID,
		"domain": spec.Domain, "port": int(spec.Port),
	}, &created); err != nil {
		return HostHTTPRule{}, err
	}
	return created.asHostHTTPRule(spec.AgentID), nil
}

func (runtime *hostCapabilityRuntime) List(ctx context.Context, agentID string) ([]HostHTTPRule, error) {
	if runtime == nil || runtime.client == nil {
		return nil, ErrTypedHandlesUnavailable
	}
	if !validAgentID(agentID) {
		return nil, ErrAgentOffline
	}
	var response struct {
		Rules []hostHTTPRuleWire `json:"rules"`
	}
	if err := callHost(ctx, runtime.client, hostHTTPRuleOperation, map[string]any{
		"action": hostHTTPRuleActionList, "agent_id": agentID,
	}, &response); err != nil {
		return nil, err
	}
	rules := make([]HostHTTPRule, 0, len(response.Rules))
	for _, item := range response.Rules {
		rules = append(rules, item.asHostHTTPRule(agentID))
	}
	return rules, nil
}

func (runtime *hostCapabilityRuntime) Delete(ctx context.Context, agentID, ruleRef string) error {
	if runtime == nil || runtime.client == nil {
		return ErrTypedHandlesUnavailable
	}
	if !validAgentID(agentID) {
		return ErrAgentOffline
	}
	ruleRef = strings.TrimSpace(ruleRef)
	if ruleRef == "" {
		return ErrEmptyHTTPRuleRef
	}
	return callHostWithOperation(ctx, runtime.client, hostHTTPRuleOperation, hostOperationKeyFromContext(ctx), map[string]any{
		"action": hostHTTPRuleActionDelete, "agent_id": agentID, "rule_ref": ruleRef,
	}, nil)
}

func (runtime *hostCapabilityRuntime) ReplaceHTTPBackendOffers(ctx context.Context, offers []HTTPBackendCatalogOffer) error {
	if runtime == nil || runtime.client == nil {
		return ErrTypedHandlesUnavailable
	}
	if offers == nil {
		offers = []HTTPBackendCatalogOffer{}
	}
	var response struct {
		Stored bool `json:"stored"`
	}
	if err := callHost(ctx, runtime.client, hostHTTPBackendOfferOperation, map[string]any{"offers": offers}, &response); err != nil {
		return err
	}
	if !response.Stored {
		return ErrTypedHandlesUnavailable
	}
	return nil
}

type hostHTTPRuleWire struct {
	RuleRef     string `json:"rule_ref,omitempty"`
	Ref         string `json:"ref,omitempty"`
	FrontendURL string `json:"frontend_url,omitempty"`
	Domain      string `json:"domain,omitempty"`
	Backend     string `json:"backend,omitempty"`
	BackendURL  string `json:"backend_url,omitempty"`
	AppID       string `json:"app_id,omitempty"`
	AgentID     string `json:"agent_id,omitempty"`
	Port        int    `json:"port,omitempty"`
	Enabled     *bool  `json:"enabled,omitempty"`
}

func (wire hostHTTPRuleWire) asHostHTTPRule(agentID string) HostHTTPRule {
	ref := strings.TrimSpace(wire.RuleRef)
	if ref == "" {
		ref = strings.TrimSpace(wire.Ref)
	}
	domain := strings.TrimSpace(wire.FrontendURL)
	if domain == "" {
		domain = strings.TrimSpace(wire.Domain)
	}
	backend := strings.TrimSpace(wire.Backend)
	if backend == "" {
		backend = strings.TrimSpace(wire.BackendURL)
	}
	rule := HostHTTPRule{
		Ref:     ref,
		Domain:  domain,
		Backend: backend,
		AppID:   strings.TrimSpace(wire.AppID),
		AgentID: strings.TrimSpace(wire.AgentID),
		Enabled: true,
	}
	if rule.AgentID == "" {
		rule.AgentID = agentID
	}
	if wire.Enabled != nil {
		rule.Enabled = *wire.Enabled
	}
	if wire.Port > 0 && wire.Port <= 65535 {
		rule.Port = uint16(wire.Port)
	} else if port, ok := parseBackendPort(backend); ok {
		rule.Port = port
	}
	return rule
}

var _ ImageTagLister = (*hostCapabilityRuntime)(nil)

func (runtime *hostCapabilityRuntime) ObserveImage(ctx context.Context, app App) (UpdateObservation, error) {
	if runtime == nil || runtime.client == nil {
		return UpdateObservation{}, ErrTypedHandlesUnavailable
	}
	if !validAgentID(app.AgentID) {
		return UpdateObservation{}, ErrAgentOffline
	}
	var result struct {
		CurrentDigest string `json:"current_digest"`
		LatestDigest  string `json:"latest_digest"`
	}
	if err := runtime.pluginCall(ctx, app.AgentID, pluginCallImageName, map[string]any{
		"action": "observe", "agent_id": app.AgentID, "app_id": app.ID, "image": app.Image,
		"service": observedAppImage(app).Name,
	}, &result); err != nil {
		return UpdateObservation{}, err
	}
	return UpdateObservation{CurrentDigest: result.CurrentDigest, LatestDigest: result.LatestDigest}, nil
}

func (runtime *hostCapabilityRuntime) ListImageTags(ctx context.Context, app App) ([]string, error) {
	if runtime == nil || runtime.client == nil {
		return nil, ErrTypedHandlesUnavailable
	}
	if !validAgentID(app.AgentID) {
		return nil, ErrAgentOffline
	}
	var result struct {
		Tags []string `json:"tags"`
	}
	if err := runtime.pluginCall(ctx, app.AgentID, pluginCallImageName, map[string]any{
		"action": "list-tags", "agent_id": app.AgentID, "app_id": app.ID, "image": app.Image,
	}, &result); err != nil {
		return nil, err
	}
	return append([]string(nil), result.Tags...), nil
}

var _ ImageTagEntryLister = (*hostCapabilityRuntime)(nil)

// ListImageTagEntries reads the repository tags with the digest the registry
// publishes for each of them. Older agents answer with tag names only, so the
// plain list is used as the fallback.
func (runtime *hostCapabilityRuntime) ListImageTagEntries(ctx context.Context, app App) ([]ImageTagEntry, error) {
	if runtime == nil || runtime.client == nil {
		return nil, ErrTypedHandlesUnavailable
	}
	if !validAgentID(app.AgentID) {
		return nil, ErrAgentOffline
	}
	var result struct {
		Tags    []string        `json:"tags"`
		Entries []ImageTagEntry `json:"entries"`
	}
	if err := runtime.pluginCall(ctx, app.AgentID, pluginCallImageName, map[string]any{
		"action": "list-tags", "agent_id": app.AgentID, "app_id": app.ID, "image": app.Image,
	}, &result); err != nil {
		return nil, err
	}
	if len(result.Entries) > 0 {
		return append([]ImageTagEntry(nil), result.Entries...), nil
	}
	entries := make([]ImageTagEntry, 0, len(result.Tags))
	for _, tag := range result.Tags {
		name := strings.TrimSpace(tag)
		if name == "" {
			continue
		}
		entries = append(entries, ImageTagEntry{Tag: name})
	}
	return entries, nil
}

var _ ImageDigestResolver = (*hostCapabilityRuntime)(nil)

// ResolveImageDigest asks the node which digest the registry publishes for a
// reference. It lets a moving tag be matched to a release even when the tag
// list carries no digest of its own.
func (runtime *hostCapabilityRuntime) ResolveImageDigest(ctx context.Context, app App, image string) (string, error) {
	if runtime == nil || runtime.client == nil {
		return "", ErrTypedHandlesUnavailable
	}
	if !validAgentID(app.AgentID) {
		return "", ErrAgentOffline
	}
	reference := strings.TrimSpace(image)
	if reference == "" {
		return "", errors.New("image reference is required")
	}
	var result struct {
		Digest string `json:"digest"`
	}
	if err := runtime.pluginCall(ctx, app.AgentID, pluginCallImageName, map[string]any{
		"action": "digest", "agent_id": app.AgentID, "app_id": app.ID, "image": reference,
	}, &result); err != nil {
		return "", err
	}
	return strings.TrimSpace(result.Digest), nil
}

// VolumeArchive schedules one volume archive on the Agent execution face and
// returns the staged archive path relative to the workspace root.
func (runtime *hostCapabilityRuntime) VolumeArchive(ctx context.Context, app App, volume string) (string, error) {
	return runtime.volumeOp(ctx, volumeActionArchive, app, volume)
}

// VolumeRestore schedules one volume restore on the Agent execution face.
func (runtime *hostCapabilityRuntime) VolumeRestore(ctx context.Context, app App, volume string) error {
	_, err := runtime.volumeOp(ctx, volumeActionRestore, app, volume)
	return err
}

func (runtime *hostCapabilityRuntime) volumeOp(ctx context.Context, action string, app App, volume string) (string, error) {
	if runtime == nil || runtime.client == nil {
		return "", ErrTypedHandlesUnavailable
	}
	if !validAgentID(app.AgentID) {
		return "", ErrAgentOffline
	}
	volume = strings.TrimSpace(volume)
	if volume == "" {
		return "", errors.New("volume reference is required")
	}
	var result struct {
		Accepted    bool   `json:"accepted"`
		ArchivePath string `json:"archive_path"`
	}
	if err := runtime.pluginCall(ctx, app.AgentID, pluginCallVolumeName, map[string]any{
		"action": action, "agent_id": app.AgentID, "app_id": app.ID,
		"workdir": app.WorkDir, "volume": volume,
	}, &result); err != nil {
		return "", err
	}
	if !result.Accepted {
		return "", ErrTypedHandlesUnavailable
	}
	archivePath := strings.TrimSpace(result.ArchivePath)
	if action == volumeActionArchive && archivePath == "" {
		return "", ErrTypedHandlesUnavailable
	}
	return archivePath, nil
}

type hostRolloutRuntime struct {
	runtime *hostCapabilityRuntime
}

func (rollout hostRolloutRuntime) Pull(ctx context.Context, fence uint64, app App) error {
	if isBackgroundImageUpdate(ctx) {
		var progress composePullProgress
		if err := rollout.runtime.composeApp(ctx, app, map[string]any{"action": "pull-start", "fence": fence, "image": app.Image, "services": imageUpdateServices(ctx)}, &progress); err != nil {
			return err
		}
		ticker := time.NewTicker(time.Second)
		defer ticker.Stop()
		for !progress.Finished {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-ticker.C:
			}
			if err := rollout.runtime.composeApp(ctx, app, map[string]any{"action": "pull-status", "fence": fence}, &progress); err != nil {
				continue
			}
		}
		if progress.Failed {
			return ErrOperationFailed
		}
		return nil
	}
	return rollout.runtime.composeApp(ctx, app, map[string]any{"action": "pull", "fence": fence, "image": app.Image}, nil)
}

func (rollout hostRolloutRuntime) Start(ctx context.Context, fence uint64, app App) (string, error) {
	if len(imageUpdateServices(ctx)) > 0 {
		if err := waitForImageComposeDeploy(ctx, rollout.runtime, app); err != nil {
			return "", err
		}
		return app.ID, nil
	}
	var result struct {
		InstanceID string `json:"instance_id"`
	}
	if err := rollout.runtime.composeApp(ctx, app, map[string]any{"action": "start-instance", "fence": fence, "image": app.Image}, &result); err != nil {
		return "", err
	}
	if strings.TrimSpace(result.InstanceID) == "" {
		return "", ErrTypedHandlesUnavailable
	}
	return result.InstanceID, nil
}

func (rollout hostRolloutRuntime) Ready(ctx context.Context, fence uint64, app App, instanceID string) error {
	if len(imageUpdateServices(ctx)) > 0 {
		// The supervised Compose command already waited for these services.
		return nil
	}
	return rollout.runtime.composeApp(ctx, app, map[string]any{"action": "ready", "fence": fence, "instance_id": instanceID}, nil)
}

func (rollout hostRolloutRuntime) Cutover(ctx context.Context, fence uint64, ruleRef, target string) error {
	if strings.TrimSpace(ruleRef) == "" {
		return nil
	}
	if rollout.runtime == nil || rollout.runtime.client == nil {
		return ErrTypedHandlesUnavailable
	}
	return callHost(ctx, rollout.runtime.client, hostHTTPRuleOperation, map[string]any{
		"action": "cutover", "fence": fence, "rule_ref": ruleRef, "target": target,
	}, nil)
}

func (rollout hostRolloutRuntime) Drain(ctx context.Context, fence uint64, app App, instanceID string) error {
	payload := map[string]any{"action": "drain", "fence": fence, "instance_id": instanceID}
	if keep := appImageRefs(app); len(keep) > 0 {
		payload["keep_images"] = keep
	}
	return rollout.runtime.composeApp(ctx, app, payload, nil)
}

func (rollout hostRolloutRuntime) Remove(ctx context.Context, fence uint64, app App, instanceID string) error {
	payload := map[string]any{"action": "remove-instance", "fence": fence, "instance_id": instanceID}
	if keep := appImageRefs(app); len(keep) > 0 {
		payload["keep_images"] = keep
	}
	return rollout.runtime.composeApp(ctx, app, payload, nil)
}

func (rollout hostRolloutRuntime) Inspect(ctx context.Context, fence uint64, app App, ruleRef string) (RuntimeState, error) {
	var state RuntimeState
	if err := rollout.runtime.composeApp(ctx, app, map[string]any{
		"action": "inspect", "fence": fence, "rule_ref": ruleRef,
	}, &state); err != nil {
		return RuntimeState{}, err
	}
	return state, nil
}

func (runtime *hostCapabilityRuntime) composeApp(ctx context.Context, app App, payload map[string]any, result any) error {
	if !validAgentID(app.AgentID) {
		return ErrAgentOffline
	}
	if payload == nil {
		payload = map[string]any{}
	}
	payload["agent_id"] = app.AgentID
	payload["app_id"] = app.ID
	action, _ := payload["action"].(string)
	if composeRestageAction(action) {
		payload["compose"] = app.Compose
		payload["env"] = app.Env
	}
	return runtime.compose(ctx, payload, result)
}

func (runtime *hostCapabilityRuntime) compose(ctx context.Context, payload map[string]any, result any) error {
	if runtime == nil || runtime.client == nil {
		return ErrTypedHandlesUnavailable
	}
	agentID, _ := payload["agent_id"].(string)
	return runtime.pluginCall(ctx, agentID, pluginCallComposeName, payload, result)
}

func (runtime *hostCapabilityRuntime) Files(ctx context.Context, app App, payload map[string]any, result any) error {
	if !validAgentID(app.AgentID) {
		return ErrAgentOffline
	}
	if payload == nil {
		payload = map[string]any{}
	}
	payload["agent_id"] = app.AgentID
	payload["app_id"] = app.ID
	payload["workdir"] = app.WorkDir
	return runtime.files(ctx, payload, result)
}

func (runtime *hostCapabilityRuntime) files(ctx context.Context, payload map[string]any, result any) error {
	if runtime == nil || runtime.client == nil {
		return ErrTypedHandlesUnavailable
	}
	agentID, _ := payload["agent_id"].(string)
	action := strings.TrimSpace(stringField(payload, "action"))
	if action == "write" {
		if contentBytes, ok := filesContentBytes(payload["content"]); ok && len(contentBytes) > WorkspaceTransferChunkBytes {
			if len(contentBytes) > MaxWorkspaceTextBytes {
				return fmt.Errorf("%w: file exceeds %d bytes", ErrBoundExceeded, MaxWorkspaceTextBytes)
			}
			return runtime.writeWorkspaceFileChunked(ctx, payload, contentBytes, result)
		}
	}
	if err := runtime.pluginCall(ctx, agentID, pluginCallFilesName, filesPluginCallPayload(payload), result); err != nil {
		return err
	}
	decodeFilesCallResult(result)
	if action == "read" {
		if err := runtime.reassembleChunkedReadResult(ctx, payload, result); err != nil {
			return err
		}
	}
	return nil
}

func filesContentBytes(raw any) ([]byte, bool) {
	switch value := raw.(type) {
	case string:
		return []byte(value), true
	case []byte:
		return value, true
	default:
		return nil, false
	}
}

func (runtime *hostCapabilityRuntime) writeWorkspaceFileChunked(ctx context.Context, payload map[string]any, content []byte, result any) error {
	agentID, _ := payload["agent_id"].(string)
	appID, _ := payload["app_id"].(string)
	workdir, _ := payload["workdir"].(string)
	filePath, _ := payload["path"].(string)

	var initResp struct {
		Accepted  bool   `json:"accepted"`
		UploadID  string `json:"upload_id"`
		ChunkSize int    `json:"chunk_size"`
	}
	if err := runtime.pluginCall(ctx, agentID, pluginCallFilesName, map[string]any{
		"action":   "upload-init",
		"agent_id": agentID,
		"app_id":   appID,
		"workdir":  workdir,
		"path":     filePath,
		"size":     int64(len(content)),
	}, &initResp); err != nil {
		return err
	}
	if !initResp.Accepted || !validWorkspaceUploadID(strings.TrimSpace(initResp.UploadID)) {
		return ErrTypedHandlesUnavailable
	}
	uploadID := strings.TrimSpace(initResp.UploadID)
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
		_ = runtime.pluginCall(abortCtx, agentID, pluginCallFilesName, map[string]any{
			"action":    "upload-abort",
			"agent_id":  agentID,
			"app_id":    appID,
			"workdir":   workdir,
			"path":      filePath,
			"upload_id": uploadID,
		}, nil)
	}()
	for offset := 0; offset < len(content); offset += chunkSize {
		end := min(offset+chunkSize, len(content))
		if err := runtime.pluginCall(ctx, agentID, pluginCallFilesName, map[string]any{
			"action":    "upload-chunk",
			"agent_id":  agentID,
			"app_id":    appID,
			"workdir":   workdir,
			"path":      filePath,
			"upload_id": uploadID,
			"offset":    int64(offset),
			"data":      base64.StdEncoding.EncodeToString(content[offset:end]),
		}, nil); err != nil {
			return err
		}
	}
	sum := sha256.Sum256(content)
	if err := runtime.pluginCall(ctx, agentID, pluginCallFilesName, map[string]any{
		"action":    "upload-commit",
		"agent_id":  agentID,
		"app_id":    appID,
		"workdir":   workdir,
		"path":      filePath,
		"upload_id": uploadID,
		"size":      int64(len(content)),
		"sha256":    hex.EncodeToString(sum[:]),
	}, result); err != nil {
		return err
	}
	committed = true
	return nil
}

func (runtime *hostCapabilityRuntime) reassembleChunkedReadResult(ctx context.Context, payload map[string]any, result any) error {
	target, ok := result.(*map[string]any)
	if !ok || target == nil || *target == nil {
		return nil
	}
	chunked, _ := (*target)["chunked"].(bool)
	if !chunked {
		return nil
	}
	delete(*target, "chunked")
	if binary, _ := (*target)["binary"].(bool); binary {
		return nil
	}
	if tooLarge, _ := (*target)["too_large"].(bool); tooLarge {
		return nil
	}
	agentID, _ := payload["agent_id"].(string)
	appID, _ := payload["app_id"].(string)
	workdir, _ := payload["workdir"].(string)
	filePath, _ := payload["path"].(string)

	data, totalSize, modTime, tooLarge, err := readWorkspaceTextViaChunks(func(offset int64, limit int) (workspaceReadChunkResult, error) {
		var chunk workspaceReadChunkResult
		callErr := runtime.pluginCall(ctx, agentID, pluginCallFilesName, map[string]any{
			"action":   "read-chunk",
			"agent_id": agentID,
			"app_id":   appID,
			"workdir":  workdir,
			"path":     filePath,
			"offset":   offset,
			"limit":    limit,
		}, &chunk)
		return chunk, callErr
	})
	if err != nil {
		return err
	}
	(*target)["size"] = totalSize
	if modTime != "" {
		(*target)["mod_time"] = modTime
	}
	if tooLarge {
		(*target)["too_large"] = true
		delete(*target, "content")
		return nil
	}
	if isBinaryWorkspaceContent(data) {
		(*target)["binary"] = true
		delete(*target, "content")
		return nil
	}
	(*target)["content"] = string(data)
	return nil
}

func readWorkspaceTextViaChunks(fetch func(offset int64, limit int) (workspaceReadChunkResult, error)) (data []byte, totalSize int64, modTime string, tooLarge bool, err error) {
	first, err := fetch(0, WorkspaceTransferChunkBytes)
	if err != nil {
		return nil, 0, "", false, err
	}
	if first.Size < 0 {
		return nil, 0, "", false, ErrTypedHandlesUnavailable
	}
	if first.Size > MaxWorkspaceTextBytes {
		return nil, first.Size, first.ModTime, true, nil
	}
	if first.Offset != 0 || int64(len(first.Data)) > first.Size {
		return nil, 0, "", false, ErrTypedHandlesUnavailable
	}
	totalSize = first.Size
	modTime = first.ModTime
	var buf bytes.Buffer
	buf.Grow(int(totalSize))
	buf.Write(first.Data)
	offset := int64(len(first.Data))
	eof := first.EOF
	for offset < totalSize && !eof {
		limit := min(int64(WorkspaceTransferChunkBytes), totalSize-offset)
		next, fetchErr := fetch(offset, int(limit))
		if fetchErr != nil {
			return nil, 0, "", false, fetchErr
		}
		if next.Size != totalSize || next.Offset != offset || len(next.Data) == 0 || offset+int64(len(next.Data)) > totalSize {
			return nil, 0, "", false, ErrTypedHandlesUnavailable
		}
		buf.Write(next.Data)
		offset += int64(len(next.Data))
		eof = next.EOF
	}
	if int64(buf.Len()) != totalSize {
		return nil, 0, "", false, ErrTypedHandlesUnavailable
	}
	return buf.Bytes(), totalSize, modTime, false, nil
}

func filesPluginCallPayload(payload map[string]any) map[string]any {
	if payload == nil {
		return nil
	}
	out := make(map[string]any, len(payload))
	for key, value := range payload {
		out[key] = value
	}
	switch content := out["content"].(type) {
	case string:
		out["content"] = []byte(content)
	case []byte:
		copied := make([]byte, len(content))
		copy(copied, content)
		out["content"] = copied
	}
	if data, ok := out["data"].([]byte); ok {
		copied := make([]byte, len(data))
		copy(copied, data)
		out["data"] = copied
	}
	return out
}

func decodeFilesCallResult(result any) {
	target, ok := result.(*map[string]any)
	if !ok || target == nil || *target == nil {
		return
	}
	raw, ok := (*target)["content"].(string)
	if !ok {
		return
	}
	decoded, err := base64.StdEncoding.DecodeString(raw)
	if err != nil {
		return
	}
	(*target)["content"] = string(decoded)
}

func (runtime *hostCapabilityRuntime) pluginCall(ctx context.Context, agentID, name string, inner any, result any) error {
	if body, ok := inner.(map[string]any); ok && runtime != nil && runtime.agentJobs {
		action, _ := body["action"].(string)
		if agentJobAction(name, action) {
			return runtime.runAgentJob(ctx, agentID, name, body, result)
		}
	}
	return runtime.directPluginCall(ctx, agentID, name, inner, result)
}

func (runtime *hostCapabilityRuntime) directPluginCall(ctx context.Context, agentID, name string, inner any, result any) error {
	if runtime == nil || runtime.client == nil {
		return ErrTypedHandlesUnavailable
	}
	if !validAgentID(agentID) {
		return ErrAgentOffline
	}
	request, err := pluginsdk.NewPluginCallRequest(agentID, name, inner)
	if err != nil {
		return ErrTypedHandlesUnavailable
	}
	if isBackupPluginCallName(name) {
		return callHostBackupPlugin(ctx, runtime.client, name, request, result)
	}
	return callHost(ctx, runtime.client, pluginsdk.HostRuntimePluginCall, request, result)
}

func (runtime *hostCapabilityRuntime) pluginCallDetectLegacy(ctx context.Context, agentID, name string, inner any, result any) error {
	if runtime == nil || runtime.client == nil {
		return ErrTypedHandlesUnavailable
	}
	if !validAgentID(agentID) {
		return ErrAgentOffline
	}
	request, err := pluginsdk.NewPluginCallRequest(agentID, name, inner)
	if err != nil {
		return ErrTypedHandlesUnavailable
	}
	return callHostDetectLegacy(ctx, runtime.client, pluginsdk.HostRuntimePluginCall, request, result)
}

func isBackupPluginCallName(name string) bool {
	switch name {
	case pluginCallBackupS3Name, pluginCallBackupPackName, pluginCallBackupRestoreName:
		return true
	default:
		return false
	}
}

var (
	closedBackupS3Stages = []string{
		s3StageUnconfigured,
		s3StageMissingCredential,
		s3StageInvalidCredential,
		s3StageCredentialUnread,
		s3StageCredentialRejected,
		s3StageInvalidEndpoint,
		s3StageInvalidConfig,
		s3StageAccessDenied,
		s3StageEndpointUnreachable,
		s3StagePartFailed,
		s3StageObjectMissing,
		s3StageBucketMissing,
		s3StageChecksum,
		s3StageLocalFile,
		s3StageUnavailable,
		s3StageTimeout,
		s3StageFailed,
	}
	closedBackupRestoreFaceStages = []string{
		backupRestoreFaceStageCorrupt,
		backupRestoreFaceStageChecksum,
		backupRestoreFaceStageWorkspace,
		backupRestoreFaceStageVolume,
		backupRestoreFaceStageInvalid,
		backupRestoreFaceStageRetrieve,
	}
	closedBackupPackStages = []string{
		backupPackStageArchiveMissing,
		backupPackStageArtifactFailed,
		backupPackStageUnavailable,
		backupPackStageInvalid,
	}
)

// closedBackupPluginCallError extracts a plugin-owned closed failure stage
// from a backup-s3, backup-pack, or backup-restore RPC error. Only fixed
// plugin-owned stage constants are emitted: arbitrary host/endpoint text is
// never copied and secret-bearing error strings cannot leak or unwrap.
func closedBackupPluginCallError(name string, err error) error {
	if err == nil {
		return nil
	}
	text := err.Error()
	if (name == pluginCallBackupS3Name || name == pluginCallBackupRestoreName) && strings.Contains(text, "backup-s3 ") {
		for _, stage := range closedBackupS3Stages {
			if strings.Contains(text, stage) {
				return &SafeError{Class: ErrTypedHandlesUnavailable, Message: "backup-s3 failed: " + stage}
			}
		}
	}
	if name == pluginCallBackupRestoreName && strings.Contains(text, "backup-restore ") {
		for _, stage := range closedBackupRestoreFaceStages {
			if strings.Contains(text, stage) {
				return &SafeError{Class: ErrTypedHandlesUnavailable, Message: "backup-restore failed: " + stage}
			}
		}
	}
	if name == pluginCallBackupPackName && strings.Contains(text, "backup pack ") {
		for _, stage := range closedBackupPackStages {
			if strings.Contains(text, stage) {
				return &SafeError{Class: ErrTypedHandlesUnavailable, Message: "backup pack failed: " + stage}
			}
		}
	}
	return nil
}

func callHostBackupPlugin(ctx context.Context, client hostRuntimeCaller, name string, payload any, result any) error {
	if client == nil {
		return ErrTypedHandlesUnavailable
	}
	encoded, err := json.Marshal(payload)
	if err != nil || localDockerEngineTarget(encoded) {
		return ErrTypedHandlesUnavailable
	}
	var raw json.RawMessage
	if err := client.Call(ctx, pluginsdk.HostRuntimeCall{Operation: pluginsdk.HostRuntimePluginCall, Payload: encoded}, &raw); err != nil {
		if staged := closedBackupPluginCallError(name, err); staged != nil {
			return staged
		}
		if errors.Is(err, context.DeadlineExceeded) || (ctx != nil && errors.Is(ctx.Err(), context.DeadlineExceeded)) {
			return safeTimeoutError{class: ErrTypedHandlesUnavailable}
		}
		return safeFailure(ErrTypedHandlesUnavailable, err)
	}
	if localDockerEngineTarget(raw) {
		return ErrTypedHandlesUnavailable
	}
	if result == nil || len(raw) == 0 {
		return nil
	}
	if err := json.Unmarshal(raw, result); err != nil {
		return ErrTypedHandlesUnavailable
	}
	return nil
}

func bindProductionHostCapabilities(config ControllerConfig) ControllerConfig {
	return bindHostCapabilityClient(config, func() (hostRuntimeCaller, error) {
		return pluginsdk.NewHostRuntimeClientFromEnvironment()
	})
}

func bindHostCapabilityClient(config ControllerConfig, factory func() (hostRuntimeCaller, error)) ControllerConfig {
	if config.Admission == nil {
		config.Admission = TypedHandleAdmissionFunc(func(context.Context, pluginsdk.RPCHandshakeRequest, []App) (PreparedAdmission, error) {
			return PreparedAdmissionFuncs{}, nil
		})
	}
	if config.UIEngineSource == nil {
		config.UIEngineSource = NewReportedEngineCatalog()
	}
	if factory == nil {
		return config
	}
	client, err := factory()
	if err != nil || client == nil {
		return config
	}
	runtime := newHostCapabilityRuntime(client)
	runtime.agentJobs = true
	if source, ok := client.(ScopedSecretSource); ok {
		config.BackupSecrets = source
	}
	config.UIEngineSource = runtime
	// The Agent execution face exposes managed execution and scoped-secret
	// calls, but it does not expose the control-plane state.get/state.put
	// namespace. Binding the persistent UI state store here makes every Agent
	// Prepare call fail before the execution runtime can start.
	if !agentExecutionFace() {
		config.UIAppState = runtime
	}
	config.UIApply = runtime
	config.UIDeploy = runtime
	config.UIStart = runtime
	config.UIStop = runtime
	config.UIRestart = runtime
	config.UILogs = runtime
	config.UIFiles = runtime
	config.UIRemove = runtime
	config.UIDiskCleanup = runtime
	config.UIHTTPRule = runtime
	config.UIHTTPRuleList = runtime
	config.UIHTTPRuleDelete = runtime
	config.UIHTTPBackendOffer = runtime
	config.UIImageObserver = runtime
	config.UIRuntimeObserver = runtime
	config.UIRolloutExecutor = hostRolloutRuntime{runtime: runtime}
	if !agentExecutionFace() {
		config.UIDeploymentState = newPersistedDeploymentStore(runtime)
	}
	config.UIBackup = runtime
	if config.EngineCacheTTL == 0 && !agentExecutionFace() {
		config.EngineCacheTTL = defaultProductionEngineCacheTTL
	}
	if config.RuntimeWarmupInterval == 0 && !agentExecutionFace() {
		config.RuntimeWarmupInterval = defaultRuntimeWarmupInterval
	}
	if config.AgentDockerPSCacheTTL == 0 && agentExecutionFace() {
		config.AgentDockerPSCacheTTL = defaultAgentDockerPSCacheTTL
	}
	if config.AgentEngineVersionCacheTTL == 0 && agentExecutionFace() {
		config.AgentEngineVersionCacheTTL = defaultAgentEngineVersionCacheTTL
	}
	return config
}

type safeTimeoutError struct {
	class error
}

func (err safeTimeoutError) Error() string {
	return err.class.Error() + ": " + context.DeadlineExceeded.Error()
}

func (err safeTimeoutError) Unwrap() []error {
	return []error{err.class, context.DeadlineExceeded}
}

func callHost(ctx context.Context, client hostRuntimeCaller, operation string, payload any, result any) error {
	return callHostWithOperation(ctx, client, operation, "", payload, result)
}

func callHostWithOperation(ctx context.Context, client hostRuntimeCaller, operation, operationID string, payload any, result any) error {
	if client == nil {
		return ErrTypedHandlesUnavailable
	}
	encoded, err := json.Marshal(payload)
	if err != nil || localDockerEngineTarget(encoded) {
		return ErrTypedHandlesUnavailable
	}
	var raw json.RawMessage
	if err := client.Call(ctx, pluginsdk.HostRuntimeCall{Operation: operation, OperationID: strings.TrimSpace(operationID), Payload: encoded}, &raw); err != nil {
		if errors.Is(err, context.DeadlineExceeded) || (ctx != nil && errors.Is(ctx.Err(), context.DeadlineExceeded)) {
			return safeTimeoutError{class: ErrTypedHandlesUnavailable}
		}
		return safeFailure(ErrTypedHandlesUnavailable, err)
	}
	if localDockerEngineTarget(raw) {
		return ErrTypedHandlesUnavailable
	}
	if result == nil || len(raw) == 0 {
		return nil
	}
	if err := json.Unmarshal(raw, result); err != nil {
		return ErrTypedHandlesUnavailable
	}
	return nil
}

func localDockerEngineTarget(raw []byte) bool {
	if len(raw) == 0 {
		return false
	}
	var document any
	if err := json.Unmarshal(raw, &document); err != nil {
		return containsLocalDockerMarker(strings.ToLower(string(raw)))
	}
	return localDockerEngineValue(document, "")
}

func localDockerEngineValue(node any, key string) bool {
	switch typed := node.(type) {
	case map[string]any:
		for childKey, child := range typed {
			if skipLocalDockerValueKey(childKey) {
				continue
			}
			if strings.EqualFold(childKey, "payload") {
				child = decodePluginCallPayload(child)
			}
			if localDockerEngineValue(child, childKey) {
				return true
			}
		}
		return false
	case []any:
		for _, child := range typed {
			if localDockerEngineValue(child, key) {
				return true
			}
		}
		return false
	case string:
		if isLocalDockerHandleKey(key) {
			return true
		}
		return containsLocalDockerMarker(strings.ToLower(typed))
	default:
		return isLocalDockerHandleKey(key)
	}
}

func decodePluginCallPayload(node any) any {
	switch typed := node.(type) {
	case string:
		var decoded any
		if err := json.Unmarshal([]byte(typed), &decoded); err == nil {
			return decoded
		}
	case json.RawMessage:
		var decoded any
		if err := json.Unmarshal(typed, &decoded); err == nil {
			return decoded
		}
	case []byte:
		var decoded any
		if err := json.Unmarshal(typed, &decoded); err == nil {
			return decoded
		}
	}
	return node
}

func callHostDetectLegacy(ctx context.Context, client hostRuntimeCaller, operation string, payload any, result any) error {
	if client == nil {
		return ErrTypedHandlesUnavailable
	}
	encoded, err := json.Marshal(payload)
	if err != nil || localDockerEngineTarget(encoded) {
		return ErrTypedHandlesUnavailable
	}
	var raw json.RawMessage
	if err := client.Call(ctx, pluginsdk.HostRuntimeCall{Operation: operation, Payload: encoded}, &raw); err != nil {
		if errors.Is(err, ErrAgentOffline) {
			return ErrAgentOffline
		}
		if errors.Is(err, context.DeadlineExceeded) || (ctx != nil && errors.Is(ctx.Err(), context.DeadlineExceeded)) {
			return safeTimeoutError{class: ErrTypedHandlesUnavailable}
		}
		if isLegacyAgentError(err) {
			return &SafeError{Class: ErrAgentUnsupported, Message: ErrAgentUnsupported.Error()}
		}
		return safeFailure(ErrTypedHandlesUnavailable, err)
	}
	if localDockerEngineTarget(raw) {
		return ErrTypedHandlesUnavailable
	}
	if result == nil || len(raw) == 0 {
		return nil
	}
	if err := json.Unmarshal(raw, result); err != nil {
		return ErrTypedHandlesUnavailable
	}
	return nil
}

func skipLocalDockerValueKey(key string) bool {
	switch strings.ToLower(strings.TrimSpace(key)) {
	case "compose", "env", "content", "data", "path", "target", "name", "entries", "images", "keep_images", "builder_cache", "logs",
		"mounts", "entrypoint", "cmd", "labels", "health_log", "state_error", "mountpoint", "options":
		return true
	default:
		return false
	}
}

func isLocalDockerHandleKey(key string) bool {
	switch strings.ToLower(strings.ReplaceAll(key, "-", "_")) {
	case "docker_host", "unix_socket", "docker_socket", "npipe":
		return true
	default:
		return false
	}
}

func containsLocalDockerMarker(lower string) bool {
	for _, marker := range []string{"docker.socket", "docker.sock", "unix://", "npipe:"} {
		if strings.Contains(lower, marker) {
			return true
		}
	}
	return false
}

var localDockerTokenPattern = regexp.MustCompile(`(?i)(?:npipe:[^\s,;]+|unix://[^\s,;]+|//\./pipe/[^\s,;]+|[^\s,;]*docker\.socket|[^\s,;]*docker\.sock)`)

func redactLocalDockerMarkers(text string) string {
	if text == "" {
		return ""
	}
	return strings.TrimSpace(localDockerTokenPattern.ReplaceAllString(text, "***"))
}
