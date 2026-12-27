package dockerapp

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

var (
	// ErrAgentUnsupported indicates the target Agent or its dockerproxy does not
	// yet support a newly added v0.5.0 capability and should degrade cleanly.
	ErrAgentUnsupported = errors.New("target Agent does not support this capability")
	// ErrInvalidLogOptions indicates invalid log tail/since/service parameters.
	ErrInvalidLogOptions = errors.New("compose log options are invalid")
	// ErrInvalidServiceAction indicates an unsupported single-service action.
	ErrInvalidServiceAction = errors.New("compose service action is invalid")
)

const (
	ServiceActionStart    = "start"
	ServiceActionStop     = "stop"
	ServiceActionRestart  = "restart"
	ServiceActionRecreate = "recreate"

	minComposeLogTail        = 1
	maxComposeLogTail        = 5000
	maxComposeLogSinceLen    = 64
	maxInspectTargets        = 64
	maxHealthLogEntries      = 5
	maxHealthLogOutput       = 256
	maxStateErrorBytes       = 256
	maxInspectVolumeMapItems = 64
)

func dockerCommandDisallowed(output []byte, err error) bool {
	combined := strings.ToLower(strings.TrimSpace(string(output)))
	if err != nil {
		combined += "\n" + strings.ToLower(err.Error())
	}
	return strings.Contains(combined, "not allowed") ||
		strings.Contains(combined, "unknown flag") ||
		strings.Contains(combined, "unknown shorthand flag") ||
		strings.Contains(combined, "is not a docker command") ||
		strings.Contains(combined, "docker command arguments are invalid")
}

func isLegacyAgentError(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, ErrAgentUnsupported) {
		return true
	}
	if errors.Is(err, ErrAgentOffline) || errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
		return false
	}
	lower := strings.ToLower(err.Error())
	return strings.Contains(lower, "is unknown") ||
		strings.Contains(lower, "unknown action") ||
		strings.Contains(lower, "not allowed") ||
		strings.Contains(lower, "unknown flag") ||
		strings.Contains(lower, "not supported") ||
		strings.Contains(lower, "unsupported")
}

// ============================================================================
// Single-service lifecycle control (R2)
// ============================================================================

type ServiceActionResult struct {
	Accepted          bool   `json:"accepted"`
	Supported         bool   `json:"supported"`
	Action            string `json:"action"`
	Service           string `json:"service"`
	UnsupportedReason string `json:"unsupported_reason,omitempty"`
}

type ServiceActionExecutor interface {
	ServiceAction(ctx context.Context, app App, service, action string) (ServiceActionResult, error)
}

type ServiceActionExecutorFunc func(ctx context.Context, app App, service, action string) (ServiceActionResult, error)

func (fn ServiceActionExecutorFunc) ServiceAction(ctx context.Context, app App, service, action string) (ServiceActionResult, error) {
	return fn(ctx, app, service, action)
}

func normalizeServiceAction(action string) (string, bool) {
	switch strings.ToLower(strings.TrimSpace(action)) {
	case ServiceActionStart, "service-start":
		return ServiceActionStart, true
	case ServiceActionStop, "service-stop":
		return ServiceActionStop, true
	case ServiceActionRestart, "service-restart":
		return ServiceActionRestart, true
	case ServiceActionRecreate, "service-recreate":
		return ServiceActionRecreate, true
	default:
		return "", false
	}
}

func serviceActionWireName(action string) (string, bool) {
	norm, ok := normalizeServiceAction(action)
	if !ok {
		return "", false
	}
	return "service-" + norm, true
}

func validateAppServiceTarget(app App, service string) error {
	service = strings.TrimSpace(service)
	if !validID(service) {
		return ErrUnknownService
	}
	declared := appServiceNames(app)
	if len(declared) > 0 && !slices.Contains(declared, service) {
		return ErrUnknownService
	}
	return nil
}

func composeSingleServiceArgs(action, service string, wait bool) ([]string, error) {
	norm, ok := normalizeServiceAction(action)
	if !ok {
		return nil, ErrInvalidServiceAction
	}
	service = strings.TrimSpace(service)
	if !validID(service) {
		return nil, ErrUnknownService
	}
	switch norm {
	case ServiceActionStart:
		return []string{"compose", "start", service}, nil
	case ServiceActionStop:
		return []string{"compose", "stop", service}, nil
	case ServiceActionRestart:
		return []string{"compose", "restart", service}, nil
	case ServiceActionRecreate:
		if wait {
			return []string{"compose", "up", "-d", "--no-deps", "--force-recreate", "--wait", service}, nil
		}
		return []string{"compose", "up", "-d", "--no-deps", "--force-recreate", service}, nil
	default:
		return nil, ErrInvalidServiceAction
	}
}

func (controller *Controller) callComposeServiceAction(ctx context.Context, root string, request composeCallRequest) ([]byte, error) {
	norm, ok := normalizeServiceAction(request.Action)
	if !ok {
		return nil, ErrInvalidServiceAction
	}
	service := strings.TrimSpace(request.Service)
	if !validID(service) {
		return nil, ErrUnknownService
	}
	args, err := composeSingleServiceArgs(norm, service, request.Wait)
	if err != nil {
		return nil, err
	}
	dir, err := controller.composeActionWorkspace(root, request)
	if err != nil {
		return nil, err
	}
	controller.invalidateAgentDockerPSCache()
	controller.invalidateAgentStatsCache()

	output, runErr := controller.runCommand(ctx, dir, "docker", args...)
	if runErr != nil {
		if ctx.Err() == nil && dockerCommandDisallowed(output, runErr) {
			return json.Marshal(ServiceActionResult{
				Accepted:          false,
				Supported:         false,
				Action:            norm,
				Service:           service,
				UnsupportedReason: "legacy_agent_proxy",
			})
		}
		return nil, composeCallFailure("service-"+norm, output, runErr)
	}
	return json.Marshal(ServiceActionResult{
		Accepted:  true,
		Supported: true,
		Action:    norm,
		Service:   service,
	})
}

// ExecuteServiceAction validates the target service against the app's Compose
// declaration, runs the single-service action, and invalidates affected caches.
func (controller *Controller) ExecuteServiceAction(ctx context.Context, executor ServiceActionExecutor, app App, service, action string) (ServiceActionResult, error) {
	norm, ok := normalizeServiceAction(action)
	if !ok {
		return ServiceActionResult{}, ErrInvalidServiceAction
	}
	if err := validateAppServiceTarget(app, service); err != nil {
		return ServiceActionResult{}, err
	}
	if executor == nil {
		return ServiceActionResult{}, ErrTypedHandlesUnavailable
	}
	res, err := executor.ServiceAction(ctx, app, strings.TrimSpace(service), norm)
	if err != nil {
		return ServiceActionResult{}, err
	}
	if res.Accepted && controller != nil {
		controller.invalidateRuntimeCache(app.ID)
		controller.InvalidateNodeStatsCache(app.AgentID)
	}
	return res, nil
}

// ============================================================================
// Upgraded compose logs options (R4)
// ============================================================================

type LogReadOptions struct {
	IfLogsTag  string `json:"if_logs_tag,omitempty"`
	Service    string `json:"service,omitempty"`
	Tail       int    `json:"tail,omitempty"`
	Since      string `json:"since,omitempty"`
	Until      string `json:"until,omitempty"`
	Timestamps bool   `json:"timestamps,omitempty"`
	Color      bool   `json:"color,omitempty"`
}

func (opts LogReadOptions) hasUpgradedFlags() bool {
	return opts.Tail > 0 || strings.TrimSpace(opts.Since) != "" || strings.TrimSpace(opts.Until) != "" || opts.Timestamps || opts.Color
}

type LogReadResult struct {
	LogsTag          string `json:"logs_tag,omitempty"`
	Unchanged        bool   `json:"logs_unchanged,omitempty"`
	Logs             string `json:"logs"`
	Truncated        bool   `json:"truncated,omitempty"`
	OptionsSupported bool   `json:"options_supported"`
	LegacyFallback   bool   `json:"legacy_fallback,omitempty"`
	UntilUnsupported bool   `json:"until_unsupported,omitempty"`
	Tail             int    `json:"tail,omitempty"`
	Since            string `json:"since,omitempty"`
	Until            string `json:"until,omitempty"`
	Timestamps       bool   `json:"timestamps,omitempty"`
	Color            bool   `json:"color,omitempty"`
}

type AppLogOptionsReader interface {
	ReadLogsWithOptions(ctx context.Context, app App, opts LogReadOptions) (LogReadResult, error)
}

type AppLogOptionsReaderFunc func(ctx context.Context, app App, opts LogReadOptions) (LogReadResult, error)

func (fn AppLogOptionsReaderFunc) ReadLogsWithOptions(ctx context.Context, app App, opts LogReadOptions) (LogReadResult, error) {
	return fn(ctx, app, opts)
}

func validComposeLogTail(value int) bool {
	return value >= minComposeLogTail && value <= maxComposeLogTail
}

func validComposeLogSince(value string) bool {
	if value == "" || len(value) > maxComposeLogSinceLen || value != strings.TrimSpace(value) {
		return false
	}
	if validComposeLogDuration(value) {
		return true
	}
	if strings.ContainsAny(value, "\x00\r\n\t ") {
		return false
	}
	_, err := time.Parse(time.RFC3339Nano, value)
	return err == nil
}

func validComposeLogDuration(value string) bool {
	if len(value) < 2 || len(value) > 5 {
		return false
	}
	unit := value[len(value)-1]
	if unit != 's' && unit != 'm' && unit != 'h' && unit != 'd' {
		return false
	}
	for i := 0; i < len(value)-1; i++ {
		if value[i] < '0' || value[i] > '9' {
			return false
		}
	}
	return true
}

func validLogTag(tag string) bool {
	if len(tag) != 32 {
		return false
	}
	for i := range tag {
		if b := tag[i]; (b < '0' || b > '9') && (b < 'a' || b > 'f') {
			return false
		}
	}
	return true
}

func validateLogReadOptions(opts LogReadOptions) (LogReadOptions, error) {
	if opts.IfLogsTag != "" && !validLogTag(opts.IfLogsTag) {
		return LogReadOptions{}, ErrInvalidLogOptions
	}
	opts.Service = strings.TrimSpace(opts.Service)
	if opts.Service == AllServicesLogTarget {
		opts.Service = ""
	}
	if opts.Service != "" && !validID(opts.Service) {
		return LogReadOptions{}, ErrUnknownService
	}
	if opts.Tail < 0 || (opts.Tail > 0 && !validComposeLogTail(opts.Tail)) {
		return LogReadOptions{}, ErrInvalidLogOptions
	}
	opts.Since = strings.TrimSpace(opts.Since)
	if opts.Since != "" && !validComposeLogSince(opts.Since) {
		return LogReadOptions{}, ErrInvalidLogOptions
	}
	opts.Until = strings.TrimSpace(opts.Until)
	if opts.Until != "" && !validComposeLogSince(opts.Until) {
		return LogReadOptions{}, ErrInvalidLogOptions
	}
	return opts, nil
}

func buildComposeLogsArgs(opts LogReadOptions) ([]string, error) {
	clean, err := validateLogReadOptions(opts)
	if err != nil {
		return nil, err
	}
	args := []string{"compose", "logs"}
	if !clean.Color {
		args = append(args, "--no-color")
	}
	if clean.Timestamps {
		args = append(args, "--timestamps")
	}
	if clean.Tail > 0 {
		args = append(args, "--tail", strconv.Itoa(clean.Tail))
	}
	if clean.Since != "" {
		args = append(args, "--since", clean.Since)
	}
	if clean.Until != "" {
		args = append(args, "--until", clean.Until)
	}
	if clean.Service != "" {
		args = append(args, clean.Service)
	}
	return args, nil
}

// Compare only the bounded tail after the authorized read. Keep option and
// truncation flags live even if the log body can be omitted. Nothing is stored
// on the node or shared between readers.
func (r *LogReadResult) setSnapshot(output []byte, previous string) {
	tail, truncated := truncateComposeLogsTail(output, maxComposeLogBytes)
	sum := sha256.Sum256(tail)
	r.LogsTag = hex.EncodeToString(sum[:16])
	r.Truncated = truncated
	r.Unchanged = previous == r.LogsTag
	r.Logs = ""
	if !r.Unchanged {
		r.Logs = string(tail)
	}
}

func (controller *Controller) callComposeLogs(ctx context.Context, root string, request composeCallRequest) ([]byte, error) {
	dir, err := controller.composeActionWorkspace(root, request)
	if err != nil {
		return nil, err
	}
	opts, err := validateLogReadOptions(LogReadOptions{
		Service:    request.Service,
		IfLogsTag:  request.IfLogsTag,
		Tail:       request.Tail,
		Since:      request.Since,
		Until:      request.Until,
		Timestamps: request.Timestamps,
		Color:      request.Color,
	})
	if err != nil {
		return nil, err
	}
	args, err := buildComposeLogsArgs(opts)
	if err != nil {
		return nil, err
	}
	output, runErr := controller.runCommand(ctx, dir, "docker", args...)
	legacyFallback := false
	optionsSupported := true
	untilUnsupported := false
	if runErr != nil && opts.Until != "" && ctx.Err() == nil && dockerCommandDisallowed(output, runErr) {
		withoutUntil := opts
		withoutUntil.Until = ""
		retryArgs, buildErr := buildComposeLogsArgs(withoutUntil)
		if buildErr == nil {
			output, runErr = controller.runCommand(ctx, dir, "docker", retryArgs...)
			untilUnsupported = true
		}
		if runErr != nil && withoutUntil.hasUpgradedFlags() && ctx.Err() == nil && dockerCommandDisallowed(output, runErr) {
			legacyArgs := []string{"compose", "logs", "--no-color"}
			if opts.Service != "" {
				legacyArgs = append(legacyArgs, opts.Service)
			}
			output, runErr = controller.runCommand(ctx, dir, "docker", legacyArgs...)
			legacyFallback = true
			optionsSupported = false
		}
	} else if runErr != nil && opts.hasUpgradedFlags() && ctx.Err() == nil && dockerCommandDisallowed(output, runErr) {
		legacyArgs := []string{"compose", "logs", "--no-color"}
		if opts.Service != "" {
			legacyArgs = append(legacyArgs, opts.Service)
		}
		output, runErr = controller.runCommand(ctx, dir, "docker", legacyArgs...)
		legacyFallback = true
		optionsSupported = false
		if opts.Until != "" {
			untilUnsupported = true
		}
	}
	if runErr != nil {
		return nil, composeCallFailure("logs", output, runErr)
	}
	result := LogReadResult{
		OptionsSupported: optionsSupported,
		LegacyFallback:   legacyFallback,
		UntilUnsupported: untilUnsupported,
	}
	result.setSnapshot(output, opts.IfLogsTag)
	if optionsSupported {
		result.Tail = opts.Tail
		result.Since = opts.Since
		if !untilUnsupported {
			result.Until = opts.Until
		}
		result.Timestamps = opts.Timestamps
		result.Color = opts.Color
	}
	return json.Marshal(result)
}

// ============================================================================
// Container real-time resource stats (single-RPC stats-batch, R3 + R12)
// ============================================================================

type ContainerResourceStat struct {
	Service         string  `json:"service"`
	ContainerID     string  `json:"container_id,omitempty"`
	ContainerName   string  `json:"container_name,omitempty"`
	CPUPercent      float64 `json:"cpu_percent"`
	MemUsageBytes   int64   `json:"mem_usage_bytes"`
	MemLimitBytes   int64   `json:"mem_limit_bytes"`
	MemPercent      float64 `json:"mem_percent"`
	MemUsageText    string  `json:"mem_usage,omitempty"`
	NetRxBytes      int64   `json:"net_rx_bytes"`
	NetTxBytes      int64   `json:"net_tx_bytes"`
	NetIOText       string  `json:"net_io,omitempty"`
	BlockReadBytes  int64   `json:"block_read_bytes"`
	BlockWriteBytes int64   `json:"block_write_bytes"`
	BlockIOText     string  `json:"block_io,omitempty"`
	PIDs            int     `json:"pids"`
	Available       bool    `json:"available"`
}

type AppStatsSnapshot struct {
	AppID    string                  `json:"app_id"`
	Services []ContainerResourceStat `json:"services"`
}

type NodeStatsSnapshot struct {
	AgentID           string                      `json:"agent_id"`
	Supported         bool                        `json:"supported"`
	Available         bool                        `json:"available"`
	UnsupportedReason string                      `json:"unsupported_reason,omitempty"`
	Error             string                      `json:"error,omitempty"`
	ObservedAt        string                      `json:"observed_at,omitempty"`
	Stale             bool                        `json:"stale,omitempty"`
	Refreshing        bool                        `json:"refreshing,omitempty"`
	Apps              map[string]AppStatsSnapshot `json:"apps"`
}

func cloneNodeStatsSnapshot(src NodeStatsSnapshot) NodeStatsSnapshot {
	out := src
	if src.Apps != nil {
		out.Apps = make(map[string]AppStatsSnapshot, len(src.Apps))
		for k, v := range src.Apps {
			services := make([]ContainerResourceStat, len(v.Services))
			copy(services, v.Services)
			out.Apps[k] = AppStatsSnapshot{AppID: v.AppID, Services: services}
		}
	}
	return out
}

type NodeStatsObserver interface {
	ObserveNodeStatsBatch(ctx context.Context, agentID string, apps []App) (NodeStatsSnapshot, error)
}

type NodeStatsObserverFunc func(ctx context.Context, agentID string, apps []App) (NodeStatsSnapshot, error)

func (fn NodeStatsObserverFunc) ObserveNodeStatsBatch(ctx context.Context, agentID string, apps []App) (NodeStatsSnapshot, error) {
	return fn(ctx, agentID, apps)
}

type rawDockerStatsRow struct {
	ID        string `json:"ID"`
	Container string `json:"Container"`
	Name      string `json:"Name"`
	CPUPerc   string `json:"CPUPerc"`
	MemUsage  string `json:"MemUsage"`
	MemPerc   string `json:"MemPerc"`
	NetIO     string `json:"NetIO"`
	BlockIO   string `json:"BlockIO"`
	PIDs      string `json:"PIDs"`
}

func (controller *Controller) runAgentDockerStats(ctx context.Context) ([]byte, error) {
	aux := controller.auxCaches()
	var cache *agentCommandCacheEntry
	var ttl time.Duration
	if aux != nil {
		cache = &aux.agentStatsCache
		ttl = controller.agentStatsCacheTTL()
	}
	return controller.runCachedAgentCommand(ctx, cache, ttl, func(cmdCtx context.Context) ([]byte, error) {
		return controller.runCommand(cmdCtx, "", "docker", "stats", "--no-stream", "--no-trunc", "--format", "{{json .}}")
	})
}

func (controller *Controller) callComposeStatsBatch(ctx context.Context, root string, request composeCallRequest) ([]byte, error) {
	if len(request.Apps) > MaxApps {
		return nil, fmt.Errorf("%w: stats batch apps", ErrBoundExceeded)
	}
	items := make([]composeRuntimeBatchItem, 0, len(request.Apps))
	seenApps := map[string]struct{}{}
	for _, raw := range request.Apps {
		appID := strings.TrimSpace(raw.AppID)
		if !validID(appID) {
			return nil, errors.New("compose app id is invalid")
		}
		if _, dup := seenApps[appID]; dup {
			continue
		}
		services, err := runtimeStatusRequestServices(composeCallRequest{Services: raw.Services})
		if err != nil {
			return nil, err
		}
		seenApps[appID] = struct{}{}
		items = append(items, composeRuntimeBatchItem{AppID: appID, Services: services})
	}
	if len(items) == 0 {
		return json.Marshal(NodeStatsSnapshot{
			AgentID:   strings.TrimSpace(request.AgentID),
			Supported: true,
			Available: true,
			Apps:      map[string]AppStatsSnapshot{},
		})
	}

	var (
		statsOut   []byte
		statsErr   error
		containers []dockerPSContainer
		psOut      []byte
		psErr      error
		wg         sync.WaitGroup
	)
	wg.Add(2)
	go func() {
		defer wg.Done()
		statsOut, statsErr = controller.runAgentDockerStats(ctx)
	}()
	go func() {
		defer wg.Done()
		containers, psOut, psErr = controller.listAgentDockerPSContainers(ctx)
	}()
	wg.Wait()

	if statsErr != nil {
		if ctx.Err() == nil && dockerCommandDisallowed(statsOut, statsErr) {
			return json.Marshal(NodeStatsSnapshot{
				AgentID:           strings.TrimSpace(request.AgentID),
				Supported:         false,
				Available:         false,
				UnsupportedReason: "legacy_agent_proxy",
				Apps:              map[string]AppStatsSnapshot{},
			})
		}
		return nil, composeCallFailure("stats-batch", statsOut, statsErr)
	}
	statRows, decodeErr := decodeDockerStatsRows(statsOut)
	if decodeErr != nil {
		return nil, composeCallFailure("stats-batch", statsOut, decodeErr)
	}
	if psErr != nil {
		if ctx.Err() == nil && dockerCommandDisallowed(psOut, psErr) {
			return json.Marshal(NodeStatsSnapshot{
				AgentID:           strings.TrimSpace(request.AgentID),
				Supported:         false,
				Available:         false,
				UnsupportedReason: "legacy_agent_proxy",
				Apps:              map[string]AppStatsSnapshot{},
			})
		}
		return nil, composeCallFailure("stats-batch", psOut, psErr)
	}

	byContainer := mapDockerPSContainersToManagedApps(root, items, containers)
	type appServiceKey struct {
		appID   string
		service string
	}
	aggregated := make(map[appServiceKey]*ContainerResourceStat)
	for _, row := range statRows {
		ref, matched := lookupManagedContainerRef(byContainer, row)
		if !matched {
			continue
		}
		parsed := parseDockerStatsRow(ref.Service, row)
		key := appServiceKey{appID: ref.AppID, service: ref.Service}
		existing := aggregated[key]
		if existing == nil {
			copied := parsed
			aggregated[key] = &copied
			continue
		}
		mergeContainerResourceStat(existing, parsed)
	}

	appsMap := make(map[string]AppStatsSnapshot, len(items))
	for _, item := range items {
		services := make([]ContainerResourceStat, len(item.Services))
		for i, svc := range item.Services {
			if stat, ok := aggregated[appServiceKey{appID: item.AppID, service: svc}]; ok {
				services[i] = *stat
			} else {
				// Never fabricate 0% normal usage for stopped/missing containers.
				services[i] = ContainerResourceStat{
					Service:   svc,
					Available: false,
				}
			}
		}
		appsMap[item.AppID] = AppStatsSnapshot{
			AppID:    item.AppID,
			Services: services,
		}
	}

	return json.Marshal(NodeStatsSnapshot{
		AgentID:    strings.TrimSpace(request.AgentID),
		Supported:  true,
		Available:  true,
		ObservedAt: controller.runtimeClock().UTC().Format(time.RFC3339),
		Apps:       appsMap,
	})
}

func lookupManagedContainerRef(index map[string]managedContainerRef, row rawDockerStatsRow) (managedContainerRef, bool) {
	for _, rawKey := range []string{row.ID, row.Container, strings.TrimPrefix(strings.TrimSpace(row.Name), "/")} {
		key := strings.TrimSpace(rawKey)
		if key == "" {
			continue
		}
		if ref, ok := index[key]; ok {
			return ref, true
		}
		if len(key) > 12 {
			if ref, ok := index[key[:12]]; ok {
				return ref, true
			}
		}
	}
	return managedContainerRef{}, false
}

func decodeDockerStatsRows(output []byte) ([]rawDockerStatsRow, error) {
	cleaned := composeJSONOutput(output)
	if len(cleaned) == 0 {
		return nil, nil
	}
	if cleaned[0] == '[' {
		var rows []rawDockerStatsRow
		if err := json.Unmarshal(cleaned, &rows); err != nil {
			return nil, err
		}
		return rows, nil
	}
	var filtered []byte
	for line := range bytes.SplitSeq(cleaned, []byte{'\n'}) {
		trimmed := bytes.TrimSpace(line)
		if len(trimmed) == 0 {
			continue
		}
		// Docker CLI may emit non-JSON warning/banner lines alongside NDJSON output.
		if trimmed[0] != '{' && trimmed[0] != '[' {
			continue
		}
		filtered = append(append(filtered, trimmed...), '\n')
	}
	if len(filtered) == 0 {
		return nil, errors.New("docker stats output contained no JSON records")
	}
	var rows []rawDockerStatsRow
	decoder := json.NewDecoder(bytes.NewReader(filtered))
	for {
		var row rawDockerStatsRow
		if err := decoder.Decode(&row); errors.Is(err, io.EOF) {
			break
		} else if err != nil {
			return nil, err
		}
		rows = append(rows, row)
	}
	return rows, nil
}

func parseDockerStatsRow(service string, row rawDockerStatsRow) ContainerResourceStat {
	cpuPct, cpuOK := parseDockerPercent(row.CPUPerc)
	memPct, memPctOK := parseDockerPercent(row.MemPerc)
	memUsed, memLimit, memOK := parseDockerBytePair(row.MemUsage)
	netRx, netTx, _ := parseDockerBytePair(row.NetIO)
	blkRead, blkWrite, _ := parseDockerBytePair(row.BlockIO)
	pids, pidsOK := parseDockerInt(row.PIDs)

	id := strings.TrimSpace(row.ID)
	if id == "" {
		id = strings.TrimSpace(row.Container)
	}
	available := cpuOK || memPctOK || memOK || pidsOK
	return ContainerResourceStat{
		Service:         service,
		ContainerID:     id,
		ContainerName:   strings.TrimPrefix(strings.TrimSpace(row.Name), "/"),
		CPUPercent:      cpuPct,
		MemUsageBytes:   memUsed,
		MemLimitBytes:   memLimit,
		MemPercent:      memPct,
		MemUsageText:    sanitizeRuntimeStatusText(row.MemUsage),
		NetRxBytes:      netRx,
		NetTxBytes:      netTx,
		NetIOText:       sanitizeRuntimeStatusText(row.NetIO),
		BlockReadBytes:  blkRead,
		BlockWriteBytes: blkWrite,
		BlockIOText:     sanitizeRuntimeStatusText(row.BlockIO),
		PIDs:            pids,
		Available:       available,
	}
}

func mergeContainerResourceStat(dst *ContainerResourceStat, add ContainerResourceStat) {
	if !add.Available {
		return
	}
	dst.Available = true
	dst.CPUPercent += add.CPUPercent
	dst.MemUsageBytes += add.MemUsageBytes
	if add.MemLimitBytes > dst.MemLimitBytes {
		dst.MemLimitBytes = add.MemLimitBytes
	}
	dst.MemPercent += add.MemPercent
	dst.NetRxBytes += add.NetRxBytes
	dst.NetTxBytes += add.NetTxBytes
	dst.BlockReadBytes += add.BlockReadBytes
	dst.BlockWriteBytes += add.BlockWriteBytes
	dst.PIDs += add.PIDs
}

func parseDockerPercent(raw string) (float64, bool) {
	s := strings.TrimSpace(raw)
	if s == "" || s == "--" || strings.EqualFold(s, "n/a") {
		return 0, false
	}
	s = strings.TrimSuffix(s, "%")
	val, err := strconv.ParseFloat(strings.TrimSpace(s), 64)
	if err != nil {
		return 0, false
	}
	return val, true
}

func parseDockerInt(raw string) (int, bool) {
	s := strings.TrimSpace(raw)
	if s == "" || s == "--" || strings.EqualFold(s, "n/a") {
		return 0, false
	}
	val, err := strconv.Atoi(s)
	if err != nil {
		return 0, false
	}
	return val, true
}

func parseDockerBytePair(raw string) (int64, int64, bool) {
	left, right, ok := strings.Cut(raw, "/")
	if !ok {
		return 0, 0, false
	}
	a, okA := parseDockerByteSize(left)
	b, okB := parseDockerByteSize(right)
	return a, b, okA || okB
}

func parseDockerByteSize(raw string) (int64, bool) {
	s := strings.TrimSpace(raw)
	if s == "" || s == "--" || strings.EqualFold(s, "n/a") {
		return 0, false
	}
	split := 0
	for split < len(s) && ((s[split] >= '0' && s[split] <= '9') || s[split] == '.') {
		split++
	}
	if split == 0 {
		return 0, false
	}
	amount, err := strconv.ParseFloat(s[:split], 64)
	if err != nil || amount < 0 {
		return 0, false
	}
	unit := strings.ToLower(strings.TrimSpace(s[split:]))
	var mult float64 = 1
	switch unit {
	case "", "b":
		mult = 1
	case "k", "kb":
		mult = 1e3
	case "ki", "kib":
		mult = 1024
	case "m", "mb":
		mult = 1e6
	case "mi", "mib":
		mult = 1024 * 1024
	case "g", "gb":
		mult = 1e9
	case "gi", "gib":
		mult = 1024 * 1024 * 1024
	case "t", "tb":
		mult = 1e12
	case "ti", "tib":
		mult = 1024 * 1024 * 1024 * 1024
	default:
		return 0, false
	}
	return int64(amount * mult), true
}

// ObserveNodeStatsCached fetches container resource stats for one Agent using
// control-plane SWR caching (30s TTL / 15s failure cache), singleflight
// deduplication, and bounded transient retry.
func (controller *Controller) ObserveNodeStatsCached(ctx context.Context, observer NodeStatsObserver, agentID string, apps []App, forceRefresh bool) (NodeStatsSnapshot, error) {
	if !validAgentID(agentID) {
		return NodeStatsSnapshot{}, ErrAgentOffline
	}
	if observer == nil {
		return NodeStatsSnapshot{AgentID: agentID, Supported: false, Available: false, Apps: map[string]AppStatsSnapshot{}}, ErrTypedHandlesUnavailable
	}
	aux := controller.auxCaches()
	scope := newInventoryScope()
	nodeApps := make([]App, 0, len(apps))
	for _, app := range apps {
		if app.AgentID == agentID {
			nodeApps = append(nodeApps, app)
			scope.addApp(app)
		}
	}
	fetch := func(fetchCtx context.Context) (NodeStatsSnapshot, error) {
		return observer.ObserveNodeStatsBatch(fetchCtx, agentID, nodeApps)
	}
	res, err := aux.statsCache.getScoped(ctx, agentID, scope.Sum64(), forceRefresh, fetch)
	if err == nil && res.FromCache && !res.Refreshing && res.Value.Supported && res.Value.Available {
		for _, app := range nodeApps {
			if _, ok := res.Value.Apps[app.ID]; !ok && len(appServiceNames(app)) > 0 {
				res, err = aux.statsCache.getScoped(ctx, agentID, scope.Sum64(), true, fetch)
				break
			}
		}
	}
	if err != nil {
		return NodeStatsSnapshot{
			AgentID:   agentID,
			Supported: !errors.Is(err, ErrAgentUnsupported),
			Available: false,
			Error:     publicStatsProbeError(err),
			Apps:      map[string]AppStatsSnapshot{},
		}, err
	}
	snap := res.Value
	snap.AgentID = agentID
	if !res.ObservedAt.IsZero() {
		snap.ObservedAt = res.ObservedAt.UTC().Format(time.RFC3339)
	}
	snap.Stale = res.Stale
	snap.Refreshing = res.Refreshing
	if snap.Apps == nil {
		snap.Apps = map[string]AppStatsSnapshot{}
	}
	return snap, nil
}

// ObserveFleetStatsCached aggregates stats across all Agents owning apps with
// per-node timeout isolation so a slow/offline node never blocks healthy nodes.
func (controller *Controller) ObserveFleetStatsCached(ctx context.Context, observer NodeStatsObserver, apps []App, forceRefresh bool) map[string]NodeStatsSnapshot {
	agentOrder, byAgent := groupAppsByAgent(apps)
	if len(agentOrder) == 0 {
		return map[string]NodeStatsSnapshot{}
	}
	timeout := defaultFleetPerNodeTimeout
	if aux := controller.auxCaches(); aux != nil && aux.fleetPerNodeTimeout > 0 {
		timeout = aux.fleetPerNodeTimeout
	}
	fanOut := fanOutByAgent(ctx, agentOrder, defaultFleetMaxConcurrency, timeout, func(nodeCtx context.Context, agentID string) (NodeStatsSnapshot, error) {
		return controller.ObserveNodeStatsCached(nodeCtx, observer, agentID, byAgent[agentID], forceRefresh)
	})
	out := make(map[string]NodeStatsSnapshot, len(agentOrder))
	for _, agentID := range agentOrder {
		nodeRes := fanOut[agentID]
		if nodeRes.Err != nil {
			out[agentID] = NodeStatsSnapshot{
				AgentID:   agentID,
				Supported: !errors.Is(nodeRes.Err, ErrAgentUnsupported),
				Available: false,
				Error:     publicStatsProbeError(nodeRes.Err),
				Apps:      map[string]AppStatsSnapshot{},
			}
			continue
		}
		out[agentID] = nodeRes.Value
	}
	return out
}

func publicStatsProbeError(err error) string {
	switch {
	case errors.Is(err, ErrAgentOffline):
		return "节点离线，暂无容器指标"
	case errors.Is(err, ErrAgentUnsupported):
		return "当前节点 Agent 版本不支持实时资源指标，请升级 Agent"
	case errors.Is(err, context.DeadlineExceeded):
		return "获取容器资源指标超时，请重试"
	default:
		return "容器资源指标暂不可用"
	}
}

// ============================================================================
// Host-mediated scrubbed container inspect (R3)
// ============================================================================

type ScrubbedHealthLogEntry struct {
	Start    string `json:"start,omitempty"`
	End      string `json:"end,omitempty"`
	ExitCode int    `json:"exit_code,omitempty"`
	Output   string `json:"output,omitempty"`
}

type ScrubbedContainerPort struct {
	ContainerPort string `json:"container_port"`
	Protocol      string `json:"protocol,omitempty"`
	HostIP        string `json:"host_ip,omitempty"`
	HostPort      string `json:"host_port,omitempty"`
}

type ScrubbedContainerMount struct {
	Type        string `json:"type,omitempty"`
	Name        string `json:"name,omitempty"`
	Source      string `json:"source,omitempty"`
	Destination string `json:"destination,omitempty"`
	Mode        string `json:"mode,omitempty"`
	RW          bool   `json:"rw"`
}

type ScrubbedContainerNetwork struct {
	Name       string   `json:"name"`
	IPAddress  string   `json:"ip_address,omitempty"`
	Gateway    string   `json:"gateway,omitempty"`
	Aliases    []string `json:"aliases,omitempty"`
	MacAddress string   `json:"mac_address,omitempty"`
}

// ScrubbedContainerInspect mirrors dockerproxy.ScrubbedContainer with zero
// plaintext environment variable values. Only variable keys are carried in EnvKeys.
type ScrubbedContainerInspect struct {
	ID                  string                     `json:"id"`
	Name                string                     `json:"name"`
	Image               string                     `json:"image,omitempty"`
	ImageID             string                     `json:"image_id,omitempty"`
	Created             string                     `json:"created,omitempty"`
	StartedAt           string                     `json:"started_at,omitempty"`
	FinishedAt          string                     `json:"finished_at,omitempty"`
	State               string                     `json:"state,omitempty"`
	Status              string                     `json:"status,omitempty"`
	StateError          string                     `json:"state_error,omitempty"`
	Health              string                     `json:"health,omitempty"`
	HealthFailingStreak int                        `json:"health_failing_streak,omitempty"`
	HealthLog           []ScrubbedHealthLogEntry   `json:"health_log,omitempty"`
	RestartCount        int                        `json:"restart_count,omitempty"`
	OOMKilled           bool                       `json:"oom_killed,omitempty"`
	ExitCode            int                        `json:"exit_code,omitempty"`
	Platform            string                     `json:"platform,omitempty"`
	RestartPolicy       string                     `json:"restart_policy,omitempty"`
	Entrypoint          []string                   `json:"entrypoint,omitempty"`
	Cmd                 []string                   `json:"cmd,omitempty"`
	WorkingDir          string                     `json:"working_dir,omitempty"`
	User                string                     `json:"user,omitempty"`
	EnvKeys             []string                   `json:"env_keys,omitempty"`
	Ports               []ScrubbedContainerPort    `json:"ports,omitempty"`
	Mounts              []ScrubbedContainerMount   `json:"mounts,omitempty"`
	Networks            []ScrubbedContainerNetwork `json:"networks,omitempty"`
	Labels              map[string]string          `json:"labels,omitempty"`
	MemoryLimit         int64                      `json:"memory_limit,omitempty"`
	NanoCPUs            int64                      `json:"nano_cpus,omitempty"`
	Privileged          bool                       `json:"privileged,omitempty"`
	CapAdd              []string                   `json:"cap_add,omitempty"`
	NetworkMode         string                     `json:"network_mode,omitempty"`
}

type ContainerInspectResult struct {
	Supported         bool                       `json:"supported"`
	UnsupportedReason string                     `json:"unsupported_reason,omitempty"`
	Containers        []ScrubbedContainerInspect `json:"containers"`
}

type ContainerInspector interface {
	InspectServiceContainers(ctx context.Context, app App, service string) (ContainerInspectResult, error)
	InspectContainersByID(ctx context.Context, agentID string, containerIDs []string) (ContainerInspectResult, error)
}

func validInspectContainerTarget(value string) bool {
	if value == "" || len(value) > 128 || value != strings.TrimSpace(value) || value[0] == '-' {
		return false
	}
	first := value[0]
	if !((first >= 'a' && first <= 'z') || (first >= 'A' && first <= 'Z') || (first >= '0' && first <= '9')) {
		return false
	}
	for _, r := range value {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || strings.ContainsRune("._-", r) {
			continue
		}
		return false
	}
	return true
}

// sanitizeScrubbedContainers enforces defense-in-depth scrubbing so plaintext
// env values can never pass through Agent or control plane even if an upstream
// mock or unexpected output included `KEY=VALUE`.
func sanitizeScrubbedContainers(items []ScrubbedContainerInspect) []ScrubbedContainerInspect {
	if len(items) == 0 {
		return []ScrubbedContainerInspect{}
	}
	out := make([]ScrubbedContainerInspect, 0, len(items))
	for _, item := range items {
		cleaned := item
		cleaned.Name = strings.TrimPrefix(strings.TrimSpace(item.Name), "/")
		cleaned.StateError = truncateUTF8String(sanitizeBoundedText(item.StateError, maxStateErrorBytes), maxStateErrorBytes)
		if cleaned.HealthFailingStreak < 0 {
			cleaned.HealthFailingStreak = 0
		}
		cleaned.EnvKeys = scrubEnvKeyList(item.EnvKeys)
		cleaned.Entrypoint = slices.Clone(item.Entrypoint)
		cleaned.Cmd = slices.Clone(item.Cmd)
		cleaned.CapAdd = slices.Clone(item.CapAdd)
		cleaned.Ports = slices.Clone(item.Ports)
		cleaned.Mounts = slices.Clone(item.Mounts)
		if len(item.Networks) > 0 {
			cleaned.Networks = make([]ScrubbedContainerNetwork, len(item.Networks))
			for i, n := range item.Networks {
				n.Aliases = slices.Clone(n.Aliases)
				cleaned.Networks[i] = n
			}
		}
		if len(item.Labels) > 0 {
			cleaned.Labels = maps.Clone(item.Labels)
		}
		if len(item.HealthLog) > 0 {
			start := 0
			if len(item.HealthLog) > maxHealthLogEntries {
				start = len(item.HealthLog) - maxHealthLogEntries
			}
			trimmed := item.HealthLog[start:]
			cleaned.HealthLog = make([]ScrubbedHealthLogEntry, 0, len(trimmed))
			for _, h := range trimmed {
				h.Output = truncateUTF8String(secretAssignmentPattern.ReplaceAllString(strings.TrimSpace(h.Output), "${1}***"), maxHealthLogOutput)
				cleaned.HealthLog = append(cleaned.HealthLog, h)
			}
		}
		out = append(out, cleaned)
	}
	return out
}

func scrubEnvKeyList(entries []string) []string {
	if len(entries) == 0 {
		return nil
	}
	seen := make(map[string]struct{}, len(entries))
	keys := make([]string, 0, len(entries))
	for _, entry := range entries {
		key, _, _ := strings.Cut(entry, "=")
		key = strings.TrimSpace(key)
		if key == "" {
			continue
		}
		if _, dup := seen[key]; dup {
			continue
		}
		seen[key] = struct{}{}
		keys = append(keys, key)
	}
	if len(keys) == 0 {
		return nil
	}
	slices.Sort(keys)
	return keys
}

func truncateUTF8String(value string, limit int) string {
	if len(value) <= limit {
		return value
	}
	if limit <= 0 {
		return ""
	}
	cut := limit
	for cut > 0 && !utf8.RuneStart(value[cut]) {
		cut--
	}
	return value[:cut]
}

func (controller *Controller) callComposeContainerInspect(ctx context.Context, root string, request composeCallRequest) ([]byte, error) {
	var targets []string
	if len(request.ContainerIDs) > 0 {
		if len(request.ContainerIDs) > maxInspectTargets {
			return nil, fmt.Errorf("%w: inspect container targets", ErrBoundExceeded)
		}
		seen := map[string]struct{}{}
		for _, raw := range request.ContainerIDs {
			id := strings.TrimSpace(raw)
			if !validInspectContainerTarget(id) {
				return nil, errors.New("container inspect target is invalid")
			}
			if _, dup := seen[id]; dup {
				continue
			}
			seen[id] = struct{}{}
			targets = append(targets, id)
		}
	} else {
		if !validID(request.AppID) {
			return nil, errors.New("compose app id is invalid")
		}
		service := strings.TrimSpace(request.Service)
		if service != "" && !validID(service) {
			return nil, ErrUnknownService
		}
		containers, psOut, psErr := controller.listAgentDockerPSContainers(ctx)
		if psErr != nil {
			if ctx.Err() == nil && dockerCommandDisallowed(psOut, psErr) {
				return json.Marshal(ContainerInspectResult{
					Supported:         false,
					UnsupportedReason: "legacy_agent_proxy",
					Containers:        []ScrubbedContainerInspect{},
				})
			}
			return nil, composeCallFailure("container-inspect", psOut, psErr)
		}
		for _, id := range resolveAppServiceContainerIDs(root, request.AppID, service, containers) {
			if validInspectContainerTarget(id) && len(targets) < maxInspectTargets {
				targets = append(targets, id)
			}
		}
		if len(targets) == 0 {
			return json.Marshal(ContainerInspectResult{
				Supported:  true,
				Containers: []ScrubbedContainerInspect{},
			})
		}
	}

	args := append([]string{"container", "inspect-safe"}, targets...)
	output, runErr := controller.runCommand(ctx, "", "docker", args...)
	if runErr != nil {
		if ctx.Err() == nil && dockerCommandDisallowed(output, runErr) {
			return json.Marshal(ContainerInspectResult{
				Supported:         false,
				UnsupportedReason: "legacy_agent_proxy",
				Containers:        []ScrubbedContainerInspect{},
			})
		}
		return nil, composeCallFailure("container-inspect", output, runErr)
	}
	var rawContainers []ScrubbedContainerInspect
	if err := json.Unmarshal(bytes.TrimSpace(output), &rawContainers); err != nil {
		return nil, composeCallFailure("container-inspect", output, err)
	}
	return json.Marshal(ContainerInspectResult{
		Supported:  true,
		Containers: sanitizeScrubbedContainers(rawContainers),
	})
}

// ============================================================================
// Single-RPC Node Resources Snapshot + Safe Unused Image Removal (R10 + R12)
// ============================================================================

type NodeImageItem struct {
	ID           string   `json:"id"`
	Repository   string   `json:"repository"`
	Tag          string   `json:"tag"`
	Ref          string   `json:"ref"`
	Size         string   `json:"size,omitempty"`
	SizeBytes    int64    `json:"size_bytes,omitempty"`
	CreatedSince string   `json:"created_since,omitempty"`
	CreatedAt    string   `json:"created_at,omitempty"`
	InUse        bool     `json:"in_use"`
	Containers   int      `json:"containers,omitempty"`
	Dangling     bool     `json:"dangling,omitempty"`
	ManagedApps  []string `json:"managed_apps,omitempty"`
}

type NodeVolumeItem struct {
	Name       string            `json:"name"`
	Driver     string            `json:"driver,omitempty"`
	Scope      string            `json:"scope,omitempty"`
	Mountpoint string            `json:"mountpoint,omitempty"`
	Labels     map[string]string `json:"labels,omitempty"`
	ManagedApp string            `json:"managed_app,omitempty"`
	InUse      bool              `json:"in_use"`
}

type NodeNetworkItem struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	Driver     string `json:"driver,omitempty"`
	Scope      string `json:"scope,omitempty"`
	Internal   bool   `json:"internal,omitempty"`
	IPv6       bool   `json:"ipv6,omitempty"`
	ManagedApp string `json:"managed_app,omitempty"`
}

type NodeResourcesSnapshot struct {
	AgentID           string             `json:"agent_id"`
	Supported         bool               `json:"supported"`
	DetailsSupported  bool               `json:"details_supported"`
	UnsupportedReason string             `json:"unsupported_reason,omitempty"`
	ObservedAt        string             `json:"observed_at,omitempty"`
	Stale             bool               `json:"stale,omitempty"`
	Refreshing        bool               `json:"refreshing,omitempty"`
	DiskUsage         *DiskCleanupUsage  `json:"disk_usage,omitempty"`
	DiskReport        *DiskCleanupReport `json:"disk_report,omitempty"`
	Images            []NodeImageItem    `json:"images"`
	Volumes           []NodeVolumeItem   `json:"volumes"`
	Networks          []NodeNetworkItem  `json:"networks"`
}

func cloneNodeResourcesSnapshot(src NodeResourcesSnapshot) NodeResourcesSnapshot {
	out := src
	if src.DiskUsage != nil {
		u := *src.DiskUsage
		if u.Images != nil {
			c := *u.Images
			u.Images = &c
		}
		if u.Containers != nil {
			c := *u.Containers
			u.Containers = &c
		}
		if u.LocalVolumes != nil {
			c := *u.LocalVolumes
			u.LocalVolumes = &c
		}
		if u.BuildCache != nil {
			c := *u.BuildCache
			u.BuildCache = &c
		}
		out.DiskUsage = &u
	}
	if src.DiskReport != nil {
		r := *src.DiskReport
		if out.DiskUsage != nil {
			r.Usage = out.DiskUsage
		}
		out.DiskReport = &r
	}
	if len(src.Images) > 0 {
		out.Images = make([]NodeImageItem, len(src.Images))
		for i, img := range src.Images {
			img.ManagedApps = slices.Clone(img.ManagedApps)
			out.Images[i] = img
		}
	} else {
		out.Images = slices.Clone(src.Images)
	}
	if len(src.Volumes) > 0 {
		out.Volumes = make([]NodeVolumeItem, len(src.Volumes))
		for i, v := range src.Volumes {
			if len(v.Labels) > 0 {
				v.Labels = maps.Clone(v.Labels)
			}
			out.Volumes[i] = v
		}
	}
	out.Networks = slices.Clone(src.Networks)
	return out
}

type NodeImageRemoveResult struct {
	Accepted          bool   `json:"accepted"`
	Supported         bool   `json:"supported"`
	Image             string `json:"image"`
	InUse             bool   `json:"in_use,omitempty"`
	Message           string `json:"message,omitempty"`
	UnsupportedReason string `json:"unsupported_reason,omitempty"`
}

type NodeResourcesHandle interface {
	ObserveNodeResources(ctx context.Context, agentID string) (NodeResourcesSnapshot, error)
	RemoveUnusedImage(ctx context.Context, agentID, imageRef string) (NodeImageRemoveResult, error)
}

func (controller *Controller) runAgentSystemDF(ctx context.Context) ([]byte, error) {
	aux := controller.auxCaches()
	var cache *agentCommandCacheEntry
	var ttl time.Duration
	if aux != nil {
		cache = &aux.agentSystemDFCache
		ttl = controller.agentSystemDFCacheTTL()
	}
	return controller.runCachedAgentCommand(ctx, cache, ttl, func(cmdCtx context.Context) ([]byte, error) {
		return controller.runCommand(cmdCtx, "", "docker", systemDfArgs()...)
	})
}

type rawDockerImageLSRow struct {
	ID           string `json:"ID"`
	Repository   string `json:"Repository"`
	Tag          string `json:"Tag"`
	Size         string `json:"Size"`
	CreatedSince string `json:"CreatedSince"`
	CreatedAt    string `json:"CreatedAt"`
	Containers   string `json:"Containers"`
}

type rawDockerVolumeLSRow struct {
	Name       string `json:"Name"`
	Driver     string `json:"Driver"`
	Scope      string `json:"Scope"`
	Mountpoint string `json:"Mountpoint"`
	Labels     string `json:"Labels"`
}

type rawDockerNetworkLSRow struct {
	ID       string `json:"ID"`
	Name     string `json:"Name"`
	Driver   string `json:"Driver"`
	Scope    string `json:"Scope"`
	Internal string `json:"Internal"`
	IPv6     string `json:"IPv6"`
	Labels   string `json:"Labels"`
}

func (controller *Controller) callImageResourcesSnapshot(ctx context.Context, request imageCallRequest) ([]byte, error) {
	var (
		wg         sync.WaitGroup
		dfOut      []byte
		dfErr      error
		imgOut     []byte
		imgErr     error
		volOut     []byte
		volErr     error
		netOut     []byte
		netErr     error
		containers []dockerPSContainer
		psOut      []byte
		psErr      error
	)

	wg.Add(5)
	go func() {
		defer wg.Done()
		dfOut, dfErr = controller.runAgentSystemDF(ctx)
	}()
	go func() {
		defer wg.Done()
		imgOut, imgErr = controller.runCommand(ctx, "", "docker", "image", "ls", "--format", "{{json .}}")
	}()
	go func() {
		defer wg.Done()
		volOut, volErr = controller.runCommand(ctx, "", "docker", "volume", "ls", "--format", "{{json .}}")
	}()
	go func() {
		defer wg.Done()
		netOut, netErr = controller.runCommand(ctx, "", "docker", "network", "ls", "--format", "{{json .}}")
	}()
	go func() {
		defer wg.Done()
		containers, psOut, psErr = controller.listAgentDockerPSContainers(ctx)
	}()
	wg.Wait()

	if err := ctx.Err(); err != nil {
		controller.invalidateAgentSystemDFCache()
		return nil, fmt.Errorf("resources snapshot failed: %w", err)
	}

	snap := NodeResourcesSnapshot{
		AgentID:          strings.TrimSpace(request.AgentID),
		Supported:        true,
		DetailsSupported: true,
		ObservedAt:       controller.runtimeClock().UTC().Format(time.RFC3339),
		Images:           []NodeImageItem{},
		Volumes:          []NodeVolumeItem{},
		Networks:         []NodeNetworkItem{},
	}

	if dfErr == nil {
		df := parseSystemDf(normalizeCommandOutput(dfOut))
		usage := df.diskCleanupUsage()
		imageText := sanitizePruneReport(formatDfEstimate(df.images))
		builderText := sanitizePruneReport(formatDfEstimate(df.buildCache))
		snap.DiskUsage = usage
		snap.DiskReport = &DiskCleanupReport{
			Accepted:           true,
			Preview:            true,
			Empty:              dfReclaimableZero(df.images.reclaimable) && dfReclaimableZero(df.buildCache.reclaimable),
			Status:             diskCleanupStatusSuccess,
			Images:             imageText,
			ImagesStatus:       diskCleanupStatusSuccess,
			BuilderCache:       builderText,
			BuilderCacheStatus: diskCleanupStatusSuccess,
			Usage:              usage,
		}
	} else {
		text, _ := diskCleanupStepReport(dfOut, dfErr)
		snap.DiskReport = &DiskCleanupReport{
			Accepted:           true,
			Preview:            true,
			Status:             diskCleanupStatusFailed,
			FailureKind:        classifyDiskCleanupPreviewFailure(dfOut, dfErr),
			Images:             text,
			ImagesStatus:       diskCleanupStatusFailed,
			BuilderCache:       text,
			BuilderCacheStatus: diskCleanupStatusFailed,
		}
	}

	// Detect legacy dockerproxy that allows system df but denies image/volume/network ls.
	disallowedCount := 0
	if imgErr != nil && dockerCommandDisallowed(imgOut, imgErr) {
		disallowedCount++
	}
	if volErr != nil && dockerCommandDisallowed(volOut, volErr) {
		disallowedCount++
	}
	if netErr != nil && dockerCommandDisallowed(netOut, netErr) {
		disallowedCount++
	}
	if disallowedCount > 0 {
		snap.DetailsSupported = false
		snap.UnsupportedReason = "legacy_agent_proxy"
	} else if imgErr != nil || volErr != nil || netErr != nil || (psErr != nil && (imgErr == nil || volErr == nil)) {
		controller.invalidateAgentSystemDFCache()
		for _, err := range []error{imgErr, volErr, netErr, psErr} {
			if errors.Is(err, context.DeadlineExceeded) {
				return nil, fmt.Errorf("resources snapshot failed: %w", context.DeadlineExceeded)
			}
			if errors.Is(err, context.Canceled) {
				return nil, fmt.Errorf("resources snapshot failed: %w", context.Canceled)
			}
		}
		_ = psOut
		return nil, fmt.Errorf("resources snapshot failed")
	}

	usedImages, usedMounts, imageApps := indexContainerResourceUsage(containers)

	if imgErr == nil && psErr == nil {
		if rows, err := decodeNDJSON[rawDockerImageLSRow](imgOut); err == nil {
			snap.Images = buildNodeImageItems(rows, usedImages, imageApps)
		}
	}
	if volErr == nil && psErr == nil {
		if rows, err := decodeNDJSON[rawDockerVolumeLSRow](volOut); err == nil {
			snap.Volumes = buildNodeVolumeItems(rows, usedMounts)
		}
	}
	if netErr == nil {
		if rows, err := decodeNDJSON[rawDockerNetworkLSRow](netOut); err == nil {
			snap.Networks = buildNodeNetworkItems(rows)
		}
	}

	return json.Marshal(snap)
}

func decodeNDJSON[T any](output []byte) ([]T, error) {
	cleaned := composeJSONOutput(output)
	if len(cleaned) == 0 {
		return nil, nil
	}
	if cleaned[0] == '[' {
		var rows []T
		if err := json.Unmarshal(cleaned, &rows); err != nil {
			return nil, err
		}
		return rows, nil
	}
	var rows []T
	decoder := json.NewDecoder(bytes.NewReader(cleaned))
	for {
		var row T
		if err := decoder.Decode(&row); errors.Is(err, io.EOF) {
			break
		} else if err != nil {
			return nil, err
		}
		rows = append(rows, row)
	}
	return rows, nil
}

func indexContainerResourceUsage(containers []dockerPSContainer) (images map[string]int, mounts map[string]struct{}, imageApps map[string][]string) {
	images = make(map[string]int)
	mounts = make(map[string]struct{})
	appSets := make(map[string]map[string]struct{})
	addImageApp := func(key, appID string) {
		if key == "" || appID == "" {
			return
		}
		set := appSets[key]
		if set == nil {
			set = map[string]struct{}{}
			appSets[key] = set
		}
		set[appID] = struct{}{}
	}
	for _, c := range containers {
		managedApp := composeLabels(c.Labels).managedApp()
		img := strings.TrimSpace(c.Image)
		if img != "" {
			norm := normalizeDockerImageMatchKey(img)
			images[img]++
			images[norm]++
			addImageApp(img, managedApp)
			addImageApp(norm, managedApp)
			if strings.HasPrefix(strings.ToLower(img), "sha256:") && len(img) >= 19 {
				short := strings.TrimPrefix(strings.ToLower(img), "sha256:")[:12]
				images[short]++
				addImageApp(short, managedApp)
			}
		}
		for _, m := range strings.Split(c.Mounts, ",") {
			m = strings.TrimSpace(m)
			if m != "" {
				mounts[m] = struct{}{}
			}
		}
	}
	imageApps = make(map[string][]string, len(appSets))
	for key, set := range appSets {
		list := make([]string, 0, len(set))
		for appID := range set {
			list = append(list, appID)
		}
		slices.Sort(list)
		imageApps[key] = list
	}
	return images, mounts, imageApps
}

func normalizeDockerImageMatchKey(ref string) string {
	ref = strings.TrimSpace(ref)
	if ref == "" {
		return ""
	}
	// Strip digest suffix if present so repo:tag matches docker image ls.
	if base, _, ok := strings.Cut(ref, "@"); ok && base != "" {
		ref = base
	}
	ref = strings.TrimPrefix(ref, "docker.io/library/")
	ref = strings.TrimPrefix(ref, "docker.io/")
	if !strings.Contains(ref, ":") {
		return ref + ":latest"
	}
	return ref
}

func buildNodeImageItems(rows []rawDockerImageLSRow, usedImages map[string]int, imageApps map[string][]string) []NodeImageItem {
	items := make([]NodeImageItem, 0, len(rows))
	for _, row := range rows {
		repo := strings.TrimSpace(row.Repository)
		tag := strings.TrimSpace(row.Tag)
		id := strings.TrimSpace(row.ID)
		dangling := repo == "" || repo == "<none>" || tag == "" || tag == "<none>"
		ref := id
		if !dangling {
			ref = repo + ":" + tag
		}
		normRef := normalizeDockerImageMatchKey(ref)
		count := 0
		if c, ok := parseDockerInt(row.Containers); ok && c > 0 {
			count = c
		}
		if refCount := usedImages[ref]; refCount > count {
			count = refCount
		}
		if normCount := usedImages[normRef]; normCount > count {
			count = normCount
		}
		if idCount := usedImages[id]; idCount > count {
			count = idCount
		}
		shortID := strings.TrimPrefix(strings.ToLower(id), "sha256:")
		if len(shortID) > 12 {
			shortID = shortID[:12]
		}
		if shortCount := usedImages[shortID]; shortCount > count {
			count = shortCount
		}
		appSet := map[string]struct{}{}
		for _, candidateKey := range []string{ref, normRef, id, shortID} {
			for _, appID := range imageApps[candidateKey] {
				appSet[appID] = struct{}{}
			}
		}
		var managedApps []string
		if len(appSet) > 0 {
			managedApps = make([]string, 0, len(appSet))
			for appID := range appSet {
				managedApps = append(managedApps, appID)
			}
			slices.Sort(managedApps)
		}
		sizeBytes, _ := parseDockerByteSize(row.Size)
		items = append(items, NodeImageItem{
			ID:           id,
			Repository:   repo,
			Tag:          tag,
			Ref:          ref,
			Size:         strings.TrimSpace(row.Size),
			SizeBytes:    sizeBytes,
			CreatedSince: strings.TrimSpace(row.CreatedSince),
			CreatedAt:    strings.TrimSpace(row.CreatedAt),
			InUse:        count > 0,
			Containers:   count,
			Dangling:     dangling,
			ManagedApps:  managedApps,
		})
	}
	sort.Slice(items, func(i, j int) bool {
		if items[i].InUse != items[j].InUse {
			return !items[i].InUse // unused first for easier cleanup
		}
		if items[i].SizeBytes != items[j].SizeBytes {
			return items[i].SizeBytes > items[j].SizeBytes
		}
		return items[i].Ref < items[j].Ref
	})
	return items
}

func buildNodeVolumeItems(rows []rawDockerVolumeLSRow, usedMounts map[string]struct{}) []NodeVolumeItem {
	items := make([]NodeVolumeItem, 0, len(rows))
	for _, row := range rows {
		name := strings.TrimSpace(row.Name)
		if name == "" {
			continue
		}
		labels := parseDockerPSLabels(row.Labels)
		managedApp := strings.TrimSpace(labels[AppLabel])
		if managedApp == "" {
			managedApp = strings.TrimSpace(labels["com.docker.compose.project"])
		}
		_, inUse := usedMounts[name]
		item := NodeVolumeItem{
			Name:       name,
			Driver:     strings.TrimSpace(row.Driver),
			Scope:      strings.TrimSpace(row.Scope),
			Mountpoint: strings.TrimSpace(row.Mountpoint),
			ManagedApp: managedApp,
			InUse:      inUse,
		}
		if len(labels) > 0 {
			item.Labels = labels
		}
		items = append(items, item)
	}
	sort.Slice(items, func(i, j int) bool { return items[i].Name < items[j].Name })
	return items
}

func buildNodeNetworkItems(rows []rawDockerNetworkLSRow) []NodeNetworkItem {
	items := make([]NodeNetworkItem, 0, len(rows))
	for _, row := range rows {
		name := strings.TrimSpace(row.Name)
		if name == "" {
			continue
		}
		managedApp := composeLabels(row.Labels).managedApp()
		items = append(items, NodeNetworkItem{
			ID:         strings.TrimSpace(row.ID),
			Name:       name,
			Driver:     strings.TrimSpace(row.Driver),
			Scope:      strings.TrimSpace(row.Scope),
			Internal:   strings.EqualFold(strings.TrimSpace(row.Internal), "true"),
			IPv6:       strings.EqualFold(strings.TrimSpace(row.IPv6), "true"),
			ManagedApp: managedApp,
		})
	}
	sort.Slice(items, func(i, j int) bool { return items[i].Name < items[j].Name })
	return items
}

func validImageRemoveRef(value string) bool {
	if value == "" || len(value) > 512 || value != strings.TrimSpace(value) || value[0] == '-' || strings.ContainsAny(value, "\x00\r\n\t ") {
		return false
	}
	return true
}

func (controller *Controller) callImageRemove(ctx context.Context, request imageCallRequest) ([]byte, error) {
	ref := strings.TrimSpace(request.Image)
	if !validImageRemoveRef(ref) {
		return nil, errors.New("image reference is invalid")
	}
	// Pre-check against container snapshot to block removing in-use images cleanly.
	if containers, _, err := controller.listAgentDockerPSContainers(ctx); err == nil {
		usedImages, _, _ := indexContainerResourceUsage(containers)
		shortRef := strings.TrimPrefix(strings.ToLower(ref), "sha256:")
		if len(shortRef) > 12 {
			shortRef = shortRef[:12]
		}
		if usedImages[ref] > 0 || usedImages[normalizeDockerImageMatchKey(ref)] > 0 || usedImages[shortRef] > 0 {
			return json.Marshal(NodeImageRemoveResult{
				Accepted:  false,
				Supported: true,
				Image:     ref,
				InUse:     true,
				Message:   "镜像正在被容器使用，无法移除",
			})
		}
	}
	// Strictly non-force image removal; -f/--force is never passed.
	output, err := controller.runCommand(ctx, "", "docker", "image", "rm", ref)
	if err != nil {
		if ctx.Err() == nil && dockerCommandDisallowed(output, err) {
			return json.Marshal(NodeImageRemoveResult{
				Accepted:          false,
				Supported:         false,
				Image:             ref,
				UnsupportedReason: "legacy_agent_proxy",
			})
		}
		lower := strings.ToLower(string(output) + "\n" + err.Error())
		if strings.Contains(lower, "image is being used") || strings.Contains(lower, "conflict") || strings.Contains(lower, "referenced in multiple") {
			return json.Marshal(NodeImageRemoveResult{
				Accepted:  false,
				Supported: true,
				Image:     ref,
				InUse:     true,
				Message:   "镜像正在被容器使用，无法移除",
			})
		}
		return json.Marshal(NodeImageRemoveResult{
			Accepted:  false,
			Supported: true,
			Image:     ref,
			Message:   sanitizePruneReport(normalizeCommandOutput(output)),
		})
	}
	controller.invalidateAgentSystemDFCache()
	return json.Marshal(NodeImageRemoveResult{
		Accepted:  true,
		Supported: true,
		Image:     ref,
		Message:   summarizePruneReport(sanitizePruneReport(normalizeCommandOutput(output))),
	})
}

const resourceDetailsUnavailable = "details_unavailable"

// Keep a disk-only result on the retry/failure path of the shared cache.
// It must not replace a good snapshot or suppress the bounded read retry.
type resourceDetailsError struct {
	snapshot NodeResourcesSnapshot
}

func (*resourceDetailsError) Error() string { return "node resource details unavailable" }

// ObserveNodeResourcesCached fetches node disk usage + images + volumes + networks
// via a single Agent RPC backed by a 60s SWR / 15s failure cache + singleflight.
func (controller *Controller) ObserveNodeResourcesCached(ctx context.Context, handle NodeResourcesHandle, agentID string, forceRefresh bool) (NodeResourcesSnapshot, error) {
	if !validAgentID(agentID) {
		return NodeResourcesSnapshot{}, ErrAgentOffline
	}
	if handle == nil {
		return NodeResourcesSnapshot{}, ErrTypedHandlesUnavailable
	}
	aux := controller.auxCaches()
	res, err := aux.resourcesCache.Get(ctx, agentID, forceRefresh, func(fetchCtx context.Context) (NodeResourcesSnapshot, error) {
		snap, err := handle.ObserveNodeResources(fetchCtx, agentID)
		if err == nil && snap.UnsupportedReason == resourceDetailsUnavailable {
			snap.ObservedAt = controller.runtimeClock().UTC().Format(time.RFC3339)
			return NodeResourcesSnapshot{}, &resourceDetailsError{snapshot: snap}
		}
		return snap, err
	})
	if err != nil {
		var partial *resourceDetailsError
		if errors.As(err, &partial) {
			return cloneNodeResourcesSnapshot(partial.snapshot), nil
		}
		return NodeResourcesSnapshot{}, err
	}
	snap := res.Value
	snap.AgentID = agentID
	if !res.ObservedAt.IsZero() {
		snap.ObservedAt = res.ObservedAt.UTC().Format(time.RFC3339)
	}
	snap.Stale = res.Stale
	snap.Refreshing = res.Refreshing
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

// RemoveUnusedImageAndInvalidate removes an unused image on agentID and
// invalidates the control-plane node resources SWR cache when accepted.
func (controller *Controller) RemoveUnusedImageAndInvalidate(ctx context.Context, handle NodeResourcesHandle, agentID, imageRef string) (NodeImageRemoveResult, error) {
	if !validAgentID(agentID) {
		return NodeImageRemoveResult{}, ErrAgentOffline
	}
	if !validImageRemoveRef(strings.TrimSpace(imageRef)) {
		return NodeImageRemoveResult{}, errors.New("image reference is invalid")
	}
	if handle == nil {
		return NodeImageRemoveResult{}, ErrTypedHandlesUnavailable
	}
	res, err := handle.RemoveUnusedImage(ctx, agentID, strings.TrimSpace(imageRef))
	if err != nil {
		return NodeImageRemoveResult{}, err
	}
	if res.Accepted && controller != nil {
		controller.InvalidateNodeResourcesCache(agentID)
	}
	return res, nil
}

// ============================================================================
// Quiet Compose Config Validation (R1 / R4)
// ============================================================================

// ComposeEngineCheckResult reports the result of running
// `docker compose config --quiet` on a target Agent, or degrades cleanly when
// talking to an older Agent/dockerproxy.
type ComposeEngineCheckResult struct {
	Supported         bool   `json:"supported"`
	Valid             bool   `json:"valid"`
	Message           string `json:"message,omitempty"`
	UnsupportedReason string `json:"unsupported_reason,omitempty"`
}

// ComposeConfigChecker validates a Compose + optional .env draft against the
// target node's real Docker Compose v2 engine using `--quiet`.
type ComposeConfigChecker interface {
	CheckComposeConfig(ctx context.Context, agentID, compose, env string) (ComposeEngineCheckResult, error)
}

type ComposeConfigCheckerFunc func(ctx context.Context, agentID, compose, env string) (ComposeEngineCheckResult, error)

func (fn ComposeConfigCheckerFunc) CheckComposeConfig(ctx context.Context, agentID, compose, env string) (ComposeEngineCheckResult, error) {
	return fn(ctx, agentID, compose, env)
}

// ============================================================================
// Scrubbed Volume & Network Read-Only Inspect (R1 / R7)
// ============================================================================

type ScrubbedVolumeInspect struct {
	Name       string            `json:"name"`
	Driver     string            `json:"driver,omitempty"`
	Scope      string            `json:"scope,omitempty"`
	Mountpoint string            `json:"mountpoint,omitempty"`
	CreatedAt  string            `json:"created_at,omitempty"`
	Labels     map[string]string `json:"labels,omitempty"`
	Options    map[string]string `json:"options,omitempty"`
}

type ScrubbedNetworkSubnet struct {
	Subnet  string `json:"subnet,omitempty"`
	Gateway string `json:"gateway,omitempty"`
}

type ScrubbedNetworkContainer struct {
	ID          string `json:"id"`
	Name        string `json:"name,omitempty"`
	IPv4Address string `json:"ipv4_address,omitempty"`
	IPv6Address string `json:"ipv6_address,omitempty"`
	MacAddress  string `json:"mac_address,omitempty"`
}

type ScrubbedNetworkInspect struct {
	ID         string                     `json:"id"`
	Name       string                     `json:"name"`
	Driver     string                     `json:"driver,omitempty"`
	Scope      string                     `json:"scope,omitempty"`
	Created    string                     `json:"created,omitempty"`
	Internal   bool                       `json:"internal,omitempty"`
	Attachable bool                       `json:"attachable,omitempty"`
	Ingress    bool                       `json:"ingress,omitempty"`
	EnableIPv6 bool                       `json:"enable_ipv6,omitempty"`
	Subnets    []ScrubbedNetworkSubnet    `json:"subnets,omitempty"`
	Containers []ScrubbedNetworkContainer `json:"containers,omitempty"`
}

type NodeResourceInspectResult struct {
	AgentID           string                  `json:"agent_id"`
	Kind              string                  `json:"kind"`
	Name              string                  `json:"name"`
	Supported         bool                    `json:"supported"`
	Found             bool                    `json:"found"`
	UnsupportedReason string                  `json:"unsupported_reason,omitempty"`
	Volume            *ScrubbedVolumeInspect  `json:"volume,omitempty"`
	Network           *ScrubbedNetworkInspect `json:"network,omitempty"`
}

type NodeResourceInspector interface {
	InspectNodeResource(ctx context.Context, agentID, kind, name string) (NodeResourceInspectResult, error)
}

type NodeResourceInspectorFunc func(ctx context.Context, agentID, kind, name string) (NodeResourceInspectResult, error)

func (fn NodeResourceInspectorFunc) InspectNodeResource(ctx context.Context, agentID, kind, name string) (NodeResourceInspectResult, error) {
	return fn(ctx, agentID, kind, name)
}

func normalizeNodeResourceKind(kind string) (string, bool) {
	switch strings.ToLower(strings.TrimSpace(kind)) {
	case "volume":
		return "volume", true
	case "network":
		return "network", true
	default:
		return "", false
	}
}

func sanitizeScrubbedVolumeMap(values map[string]string) map[string]string {
	if len(values) == 0 {
		return nil
	}
	keys := make([]string, 0, len(values))
	for k := range values {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	if len(keys) > maxInspectVolumeMapItems {
		keys = keys[:maxInspectVolumeMapItems]
	}
	out := make(map[string]string, len(keys))
	for _, k := range keys {
		cleanKey := sanitizeBoundedText(k, 128)
		if cleanKey == "" {
			continue
		}
		if sensitiveEnvironmentName(cleanKey) || isLocalDockerHandleKey(cleanKey) {
			out[cleanKey] = "[REDACTED]"
			continue
		}
		out[cleanKey] = sanitizeBoundedText(values[k], 256)
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func sanitizeScrubbedVolume(item ScrubbedVolumeInspect) ScrubbedVolumeInspect {
	return ScrubbedVolumeInspect{
		Name:       sanitizeBoundedText(item.Name, 128),
		Driver:     sanitizeBoundedText(item.Driver, 128),
		Scope:      sanitizeBoundedText(item.Scope, 128),
		Mountpoint: sanitizeBoundedText(item.Mountpoint, 512),
		CreatedAt:  sanitizeBoundedText(item.CreatedAt, 64),
		Labels:     sanitizeScrubbedVolumeMap(item.Labels),
		Options:    sanitizeScrubbedVolumeMap(item.Options),
	}
}

func sanitizeScrubbedNetwork(item ScrubbedNetworkInspect) ScrubbedNetworkInspect {
	out := ScrubbedNetworkInspect{
		ID:         sanitizeBoundedText(item.ID, 128),
		Name:       sanitizeBoundedText(strings.TrimPrefix(item.Name, "/"), 128),
		Driver:     sanitizeBoundedText(item.Driver, 128),
		Scope:      sanitizeBoundedText(item.Scope, 128),
		Created:    sanitizeBoundedText(item.Created, 64),
		Internal:   item.Internal,
		Attachable: item.Attachable,
		Ingress:    item.Ingress,
		EnableIPv6: item.EnableIPv6,
	}
	if len(item.Subnets) > 0 {
		out.Subnets = make([]ScrubbedNetworkSubnet, 0, len(item.Subnets))
		for _, s := range item.Subnets {
			out.Subnets = append(out.Subnets, ScrubbedNetworkSubnet{
				Subnet:  sanitizeBoundedText(s.Subnet, 128),
				Gateway: sanitizeBoundedText(s.Gateway, 128),
			})
		}
	}
	if len(item.Containers) > 0 {
		out.Containers = make([]ScrubbedNetworkContainer, 0, len(item.Containers))
		for _, c := range item.Containers {
			out.Containers = append(out.Containers, ScrubbedNetworkContainer{
				ID:          sanitizeBoundedText(c.ID, 128),
				Name:        sanitizeBoundedText(strings.TrimPrefix(c.Name, "/"), 128),
				IPv4Address: sanitizeBoundedText(c.IPv4Address, 128),
				IPv6Address: sanitizeBoundedText(c.IPv6Address, 128),
				MacAddress:  sanitizeBoundedText(c.MacAddress, 128),
			})
		}
	}
	return out
}

func (controller *Controller) callImageResourceInspect(ctx context.Context, request imageCallRequest) ([]byte, error) {
	kind, ok := normalizeNodeResourceKind(request.Kind)
	if !ok {
		return nil, errors.New("resource inspect kind is invalid")
	}
	name := strings.TrimSpace(request.Name)
	if !validInspectContainerTarget(name) {
		return nil, errors.New("resource inspect target is invalid")
	}
	args := []string{kind, "inspect-safe", name}
	output, runErr := controller.runCommand(ctx, "", "docker", args...)
	if runErr != nil {
		if ctx.Err() == nil && dockerCommandDisallowed(output, runErr) {
			return json.Marshal(NodeResourceInspectResult{
				AgentID:           strings.TrimSpace(request.AgentID),
				Kind:              kind,
				Name:              name,
				Supported:         false,
				Found:             false,
				UnsupportedReason: "legacy_agent_proxy",
			})
		}
		combined := strings.ToLower(string(output) + "\n" + runErr.Error())
		if strings.Contains(combined, "no such "+kind) || strings.Contains(combined, "not found") {
			return json.Marshal(NodeResourceInspectResult{
				AgentID:   strings.TrimSpace(request.AgentID),
				Kind:      kind,
				Name:      name,
				Supported: true,
				Found:     false,
			})
		}
		return nil, composeCallFailure(kind+"-inspect", output, runErr)
	}

	res := NodeResourceInspectResult{
		AgentID:   strings.TrimSpace(request.AgentID),
		Kind:      kind,
		Name:      name,
		Supported: true,
	}
	trimmed := bytes.TrimSpace(output)
	switch kind {
	case "volume":
		var items []ScrubbedVolumeInspect
		if err := json.Unmarshal(trimmed, &items); err != nil {
			return nil, composeCallFailure("volume-inspect", output, err)
		}
		if len(items) > 0 {
			cleaned := sanitizeScrubbedVolume(items[0])
			res.Found = true
			res.Volume = &cleaned
		}
	case "network":
		var items []ScrubbedNetworkInspect
		if err := json.Unmarshal(trimmed, &items); err != nil {
			return nil, composeCallFailure("network-inspect", output, err)
		}
		if len(items) > 0 {
			cleaned := sanitizeScrubbedNetwork(items[0])
			res.Found = true
			res.Network = &cleaned
		}
	}
	return json.Marshal(res)
}
