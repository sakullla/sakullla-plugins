package dockerapp

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"go.yaml.in/yaml/v4"
)

const (
	OpsStatusPartialAnomaly = "部分异常"

	RuntimeStateRunning    = "running"
	RuntimeStateCreated    = "created"
	RuntimeStateStarting   = "starting"
	RuntimeStatePaused     = "paused"
	RuntimeStateExited     = "exited"
	RuntimeStateDead       = "dead"
	RuntimeStateRestarting = "restarting"
	RuntimeStateUnhealthy  = "unhealthy"
	RuntimeStateMissing    = "missing"

	RuntimeProbeOK          = "ok"
	RuntimeProbeUnavailable = "unavailable"

	runtimeStatusConcurrency  = 4
	runtimeObservationTTL     = 90 * time.Second
	runtimeFailureCacheTTL    = 20 * time.Second
	runtimeListProbeTimeout   = 25 * time.Second
	runtimeDetailProbeTimeout = 25 * time.Second
	maxRuntimeStatusTextBytes = 256
)

var dockerPSExitCodePattern = regexp.MustCompile(`(?i)\b(?:exited|restarting)\s*\((-?\d+)\)`)

// ServiceRuntimeStatus describes the aggregated live container state for one
// Compose service returned by the Agent compose "runtime-status" RPC action.
type ServiceRuntimeStatus struct {
	Service  string `json:"service"`
	State    string `json:"state"`
	Health   string `json:"health,omitempty"`
	Status   string `json:"status,omitempty"`
	ExitCode int    `json:"exit_code,omitempty"`
}

// AppRuntimeObservation captures a point-in-time live container snapshot for a
// managed Compose application.
type AppRuntimeObservation struct {
	Services []ServiceRuntimeStatus `json:"services"`
	Error    string                 `json:"error,omitempty"`
}

// AppRuntimeBatchObservation captures point-in-time live container snapshots
// for multiple managed Compose applications on a single Agent.
type AppRuntimeBatchObservation struct {
	Apps map[string]AppRuntimeObservation `json:"apps"`
}

type composeRuntimeBatchItem struct {
	AppID    string   `json:"app_id"`
	Services []string `json:"services,omitempty"`
}

// AppRuntimeObserver queries the live container states of a managed app on its
// target Agent.
type AppRuntimeObserver interface {
	ObserveAppRuntime(context.Context, App) (AppRuntimeObservation, error)
}

// AppRuntimeObserverFunc adapts a function to AppRuntimeObserver.
type AppRuntimeObserverFunc func(context.Context, App) (AppRuntimeObservation, error)

func (fn AppRuntimeObserverFunc) ObserveAppRuntime(ctx context.Context, app App) (AppRuntimeObservation, error) {
	return fn(ctx, app)
}

// BatchAppRuntimeObserver queries live container states for multiple managed
// apps on the same Agent in a single RPC call.
type BatchAppRuntimeObserver interface {
	ObserveAppsRuntimeBatch(context.Context, string, []App) (map[string]AppRuntimeObservation, error)
}

// BatchAppRuntimeObserverFunc adapts a function to BatchAppRuntimeObserver.
type BatchAppRuntimeObserverFunc func(context.Context, string, []App) (map[string]AppRuntimeObservation, error)

func (fn BatchAppRuntimeObserverFunc) ObserveAppsRuntimeBatch(ctx context.Context, agentID string, apps []App) (map[string]AppRuntimeObservation, error) {
	return fn(ctx, agentID, apps)
}

type cachedAppRuntime struct {
	scope       uint64
	Observation AppRuntimeObservation
	ObservedAt  time.Time
	HasSuccess  bool
	FailedAt    time.Time
	LastError   string
	LastOffline bool
}

type appRuntimeProbeResult struct {
	Enabled      bool
	OK           bool
	Checking     bool
	Stale        bool
	ObservedAt   time.Time
	AgentOffline bool
	Observation  AppRuntimeObservation
	HasLastKnown bool
	Error        string
}

// A node batch can overlap another batch on just a subset of apps.
// Each app points to its own current flight. Replacing or invalidating one
// app must not discard observations for unaffected siblings.
type runtimeBatchFlight struct {
	sharedRead
	scopes  map[string]uint64
	results map[string]appRuntimeProbeResult
}

func runtimeScope(app App) uint64 {
	scope := newInventoryScope()
	scope.add(app.AgentID)
	scope.addApp(app)
	return scope.Sum64()
}

func (controller *Controller) runtimeCachedLocked(app App) (cachedAppRuntime, bool) {
	cached, ok := controller.runtimeCache[app.ID]
	if ok && cached.scope != 0 && cached.scope != runtimeScope(app) {
		return cachedAppRuntime{}, false
	}
	return cached, ok
}

func cloneAppRuntimeObservation(obs AppRuntimeObservation) AppRuntimeObservation {
	if len(obs.Services) == 0 {
		return AppRuntimeObservation{}
	}
	copied := make([]ServiceRuntimeStatus, len(obs.Services))
	copy(copied, obs.Services)
	return AppRuntimeObservation{Services: copied}
}

func appServiceNames(app App) []string {
	seen := map[string]struct{}{}
	var names []string
	appendName := func(raw string) {
		name := strings.TrimSpace(raw)
		if name == "" {
			return
		}
		if _, ok := seen[name]; ok {
			return
		}
		seen[name] = struct{}{}
		names = append(names, name)
	}
	for _, service := range app.ServiceImages {
		appendName(service.Name)
	}
	for _, service := range composeServiceNames(app.Compose) {
		appendName(service)
	}
	return names
}

func runtimeStatusRequestServices(request composeCallRequest) ([]string, error) {
	seen := map[string]struct{}{}
	var services []string
	add := func(raw string) error {
		name := strings.TrimSpace(raw)
		if name == "" {
			return nil
		}
		if !validID(name) {
			return ErrUnknownService
		}
		if _, exists := seen[name]; exists {
			return nil
		}
		if len(services) >= MaxComposeServices {
			return ErrInvalidCompose
		}
		seen[name] = struct{}{}
		services = append(services, name)
		return nil
	}
	for _, service := range request.Services {
		if err := add(service); err != nil {
			return nil, err
		}
	}
	if len(services) == 0 && strings.TrimSpace(request.Service) != "" {
		if err := add(request.Service); err != nil {
			return nil, err
		}
	}
	if len(services) == 0 && strings.TrimSpace(request.Compose) != "" {
		for _, service := range composeServiceNames(request.Compose) {
			if err := add(service); err != nil {
				return nil, err
			}
		}
	}
	return services, nil
}

func (controller *Controller) observeComposeRuntimeStatus(ctx context.Context, root string, request composeCallRequest) ([]byte, error) {
	services, err := runtimeStatusRequestServices(request)
	if err != nil {
		return nil, err
	}
	obs, err := controller.observeComposeRuntimeStatusForServices(ctx, root, request.AppID, services, "runtime-status")
	if err != nil {
		return nil, err
	}
	return json.Marshal(obs)
}

func (controller *Controller) observeComposeRuntimeStatusForServices(ctx context.Context, root, appID string, services []string, stage string) (AppRuntimeObservation, error) {
	if len(services) == 0 {
		return AppRuntimeObservation{Services: []ServiceRuntimeStatus{}}, nil
	}
	dir, err := AppWorkDir(root, appID)
	if err != nil {
		return AppRuntimeObservation{}, err
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return AppRuntimeObservation{}, err
	}
	results := make([]ServiceRuntimeStatus, len(services))
	probeCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	sem := make(chan struct{}, runtimeStatusConcurrency)
	var (
		wg       sync.WaitGroup
		errMu    sync.Mutex
		firstErr error
	)
	recordErr := func(probeErr error) {
		errMu.Lock()
		if firstErr == nil {
			firstErr = probeErr
			cancel()
		}
		errMu.Unlock()
	}

	for index, service := range services {
		select {
		case sem <- struct{}{}:
		case <-probeCtx.Done():
			recordErr(composeCallFailure(stage, nil, probeCtx.Err()))
			continue
		}
		wg.Add(1)
		go func(idx int, name string) {
			defer wg.Done()
			defer func() { <-sem }()
			output, runErr := controller.runCommand(probeCtx, dir, "docker", "compose", "ps", "--all", "--format=json", name)
			if runErr != nil {
				recordErr(composeCallFailure(stage, output, runErr))
				return
			}
			rows, decodeErr := decodeComposeContainerStatuses(output)
			if decodeErr != nil {
				recordErr(composeCallFailure(stage, output, decodeErr))
				return
			}
			results[idx] = aggregateServiceRuntimeStatus(name, rows)
		}(index, service)
	}
	wg.Wait()
	if firstErr != nil {
		return AppRuntimeObservation{}, firstErr
	}
	return AppRuntimeObservation{Services: results}, nil
}

type dockerPSContainer struct {
	ID        string `json:"ID"`
	Image     string `json:"Image"`
	Names     string `json:"Names"`
	State     string `json:"State"`
	Status    string `json:"Status"`
	Health    string `json:"Health"`
	ExitCode  int    `json:"ExitCode"`
	Labels    string `json:"Labels"`
	Ports     string `json:"Ports"`
	Networks  string `json:"Networks"`
	Mounts    string `json:"Mounts"`
	CreatedAt string `json:"CreatedAt"`
}

type dockerPSSnapshot struct {
	rows    []dockerPSContainer
	failure []byte
}

// The rows are shared by the read-only runtime, stats, resource, inspect and
// discovery paths. Raw command output is only needed for error classification.
func (controller *Controller) listAgentDockerPSContainers(ctx context.Context) ([]dockerPSContainer, []byte, error) {
	snapshot, err := cachedAgentRead(ctx, controller, &controller.agentDockerPSCache, controller.agentDockerPSCacheTTL, func(cmdCtx context.Context) (dockerPSSnapshot, error) {
		output, err := controller.runCommand(cmdCtx, "", "docker", "ps", "--all", "--format", "{{json .}}")
		if err != nil {
			return dockerPSSnapshot{failure: output}, err
		}
		rows, err := decodeDockerPSContainers(output)
		if err != nil {
			return dockerPSSnapshot{failure: output}, err
		}
		return dockerPSSnapshot{rows: rows}, nil
	})
	return snapshot.rows, snapshot.failure, err
}

type managedContainerRef struct {
	AppID   string
	Service string
}

type dockerComposeLabels struct {
	project string
	service string
	workDir string
	app     string
}

func composeLabels(raw string) dockerComposeLabels {
	var labels dockerComposeLabels
	for part := range strings.SplitSeq(raw, ",") {
		key, value, ok := strings.Cut(part, "=")
		if !ok {
			continue
		}
		switch strings.TrimSpace(key) {
		case "com.docker.compose.project":
			labels.project = strings.TrimSpace(value)
		case "com.docker.compose.service":
			labels.service = strings.TrimSpace(value)
		case "com.docker.compose.project.working_dir":
			labels.workDir = strings.TrimSpace(value)
		case AppLabel:
			labels.app = strings.TrimSpace(value)
		}
	}
	return labels
}

func (labels dockerComposeLabels) managedApp() string {
	if labels.app != "" {
		return labels.app
	}
	return labels.project
}

// Keep only row indexes and service names in the lookup tables. Each row
// may have multiple matching labels, but contributes once per app.
type dockerPSRef struct {
	index   int
	service string
}

type dockerPSIndex struct {
	byProject, byWorkDir, byApp map[string][]dockerPSRef
	unlabeled                   []string
	seen                        []int
	visit                       int
}

func indexDockerPS(rows []dockerPSContainer, includeAppLabels bool) dockerPSIndex {
	index := dockerPSIndex{
		byProject: make(map[string][]dockerPSRef),
		byWorkDir: make(map[string][]dockerPSRef),
		seen:      make([]int, len(rows)),
	}
	if includeAppLabels {
		index.byApp = make(map[string][]dockerPSRef)
	}
	for i := range rows {
		labels := composeLabels(rows[i].Labels)
		if labels.service == "" || (labels.project == "" && labels.workDir == "" && (!includeAppLabels || labels.app == "")) {
			if !includeAppLabels {
				index.unlabeled = append(index.unlabeled, strings.ToLower(strings.TrimSpace(rows[i].Names)))
			}
			continue
		}
		ref := dockerPSRef{index: i, service: labels.service}
		if project := labels.project; project != "" {
			index.byProject[project] = append(index.byProject[project], ref)
			if norm := normalizeComposeProjectName(project); norm != "" && norm != project {
				index.byProject[norm] = append(index.byProject[norm], ref)
			}
		}
		if labels.workDir != "" {
			base := filepath.Base(filepath.Clean(labels.workDir))
			if base != "" && base != "." && base != string(filepath.Separator) {
				index.byWorkDir[base] = append(index.byWorkDir[base], ref)
			}
		}
		if includeAppLabels && labels.app != "" {
			index.byApp[labels.app] = append(index.byApp[labels.app], ref)
		}
	}
	return index
}

func (index *dockerPSIndex) each(appID string, projects []string, fn func(dockerPSRef)) {
	index.visit++
	match := func(refs []dockerPSRef) {
		for _, ref := range refs {
			if index.seen[ref.index] == index.visit {
				continue
			}
			index.seen[ref.index] = index.visit
			fn(ref)
		}
	}
	match(index.byWorkDir[appID])
	match(index.byApp[appID])
	for _, project := range projects {
		match(index.byProject[project])
	}
}

// mapDockerPSContainersToManagedApps maps every container in containers that
// matches one of the requested managed apps by its container ID (full + 12-char
// prefix) and container name to its (AppID, Service).
func mapDockerPSContainersToManagedApps(root string, items []composeRuntimeBatchItem, containers []dockerPSContainer) map[string]managedContainerRef {
	result := make(map[string]managedContainerRef, min(len(containers)*3, len(items)*12))
	if len(items) == 0 || len(containers) == 0 {
		return result
	}
	index := indexDockerPS(containers, true)
	for _, item := range items {
		index.each(item.AppID, composeProjectMatchKeys(root, item.AppID), func(entry dockerPSRef) {
			ref := managedContainerRef{AppID: item.AppID, Service: entry.service}
			row := &containers[entry.index]
			if id := strings.TrimSpace(row.ID); id != "" {
				result[id] = ref
				if len(id) > 12 {
					result[id[:12]] = ref
				}
			}
			for rawName := range strings.SplitSeq(row.Names, ",") {
				if name := strings.TrimPrefix(strings.TrimSpace(rawName), "/"); name != "" {
					result[name] = ref
				}
			}
		})
	}
	return result
}

// resolveAppServiceContainerIDs finds all container IDs (or names when ID is
// absent) belonging to (appID, service) from a docker ps snapshot.
func resolveAppServiceContainerIDs(root, appID, service string, containers []dockerPSContainer) []string {
	appID = strings.TrimSpace(appID)
	service = strings.TrimSpace(service)
	if appID == "" || len(containers) == 0 {
		return nil
	}
	projectKeys := composeProjectMatchKeys(root, appID)
	projectSet := make(map[string]struct{}, len(projectKeys))
	for _, k := range projectKeys {
		projectSet[k] = struct{}{}
	}
	var ids []string
	seen := map[string]struct{}{}
	for _, c := range containers {
		labels := composeLabels(c.Labels)
		cService := labels.service
		if service != "" && cService != service {
			continue
		}
		project := labels.project
		workDir := labels.workDir
		matched := false
		if workDir != "" && filepath.Base(filepath.Clean(workDir)) == appID {
			matched = true
		}
		if !matched && project != "" {
			if _, ok := projectSet[project]; ok {
				matched = true
			} else if _, ok := projectSet[normalizeComposeProjectName(project)]; ok {
				matched = true
			}
		}
		if !matched && labels.app == appID {
			matched = true
		}
		if !matched {
			continue
		}
		target := strings.TrimSpace(c.ID)
		if target == "" {
			target = strings.TrimPrefix(strings.TrimSpace(c.Names), "/")
		}
		if target == "" {
			continue
		}
		if _, dup := seen[target]; dup {
			continue
		}
		seen[target] = struct{}{}
		ids = append(ids, target)
	}
	return ids
}

func (controller *Controller) observeComposeRuntimeStatusBatch(ctx context.Context, root string, request composeCallRequest) ([]byte, error) {
	if len(request.Apps) > MaxApps {
		return nil, fmt.Errorf("%w: runtime status batch apps", ErrBoundExceeded)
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
		return json.Marshal(AppRuntimeBatchObservation{Apps: map[string]AppRuntimeObservation{}})
	}

	containers, output, err := controller.listAgentDockerPSContainers(ctx)
	if err != nil {
		if ctx.Err() == nil && dockerPSCommandDisallowed(output, err) {
			return controller.observeComposeRuntimeStatusBatchFallback(ctx, root, items)
		}
		return nil, composeCallFailure("runtime-status-batch", output, err)
	}
	index := indexDockerPS(containers, false)
	apps := make(map[string]AppRuntimeObservation, len(items))
	var fallbackItems []composeRuntimeBatchItem
	for _, item := range items {
		if len(item.Services) == 0 {
			apps[item.AppID] = AppRuntimeObservation{Services: []ServiceRuntimeStatus{}}
			continue
		}
		projectKeys := composeProjectMatchKeys(root, item.AppID)
		var matched []composeContainerStatus
		index.each(item.AppID, projectKeys, func(ref dockerPSRef) {
			matched = append(matched, dockerPSContainerToComposeStatus(containers[ref.index], ref.service))
		})
		if len(matched) == 0 && hasPotentialUnlabeledContainers(index.unlabeled, projectKeys) {
			fallbackItems = append(fallbackItems, item)
			continue
		}
		statuses := make([]ServiceRuntimeStatus, len(item.Services))
		for i, service := range item.Services {
			statuses[i] = aggregateServiceRuntimeStatus(service, matched)
		}
		apps[item.AppID] = AppRuntimeObservation{Services: statuses}
	}

	if len(fallbackItems) > 0 {
		for _, item := range fallbackItems {
			obs, fallbackErr := controller.observeComposeRuntimeStatusForServices(ctx, root, item.AppID, item.Services, "runtime-status-batch")
			if fallbackErr != nil {
				// Keep best-effort empty/missing observation if a single workspace fallback fails
				// while other apps succeeded; abort only if the context itself is done.
				if ctx.Err() != nil {
					return nil, fallbackErr
				}
				statuses := make([]ServiceRuntimeStatus, len(item.Services))
				for i, service := range item.Services {
					statuses[i] = ServiceRuntimeStatus{Service: service, State: RuntimeStateMissing}
				}
				apps[item.AppID] = AppRuntimeObservation{Services: statuses}
				continue
			}
			apps[item.AppID] = obs
		}
	}

	return json.Marshal(AppRuntimeBatchObservation{Apps: apps})
}

func (controller *Controller) observeComposeRuntimeStatusBatchFallback(ctx context.Context, root string, items []composeRuntimeBatchItem) ([]byte, error) {
	probeCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	type serviceTask struct {
		appID   string
		dir     string
		svcIdx  int
		service string
	}
	type appState struct {
		services []ServiceRuntimeStatus
		failed   bool
		missing  bool
	}

	apps := make(map[string]AppRuntimeObservation, len(items))
	states := make(map[string]*appState, len(items))
	var tasks []serviceTask

	for _, item := range items {
		if len(item.Services) == 0 {
			apps[item.AppID] = AppRuntimeObservation{Services: []ServiceRuntimeStatus{}}
			continue
		}
		dir, err := AppWorkDir(root, item.AppID)
		if err != nil {
			apps[item.AppID] = AppRuntimeObservation{Error: composeCallFailure("runtime-status-batch", nil, err).Error()}
			continue
		}
		if err := os.MkdirAll(dir, 0o700); err != nil {
			apps[item.AppID] = AppRuntimeObservation{Error: composeCallFailure("runtime-status-batch", nil, err).Error()}
			continue
		}
		st := &appState{services: make([]ServiceRuntimeStatus, len(item.Services))}
		for i, service := range item.Services {
			st.services[i] = ServiceRuntimeStatus{Service: service, State: RuntimeStateMissing}
			tasks = append(tasks, serviceTask{
				appID:   item.AppID,
				dir:     dir,
				svcIdx:  i,
				service: service,
			})
		}
		states[item.AppID] = st
	}

	var (
		mu       sync.Mutex
		wg       sync.WaitGroup
		sem      = make(chan struct{}, runtimeStatusConcurrency)
		batchErr error
	)
	recordBatchErr := func(err error) {
		mu.Lock()
		if batchErr == nil {
			batchErr = err
			cancel()
		}
		mu.Unlock()
	}

	for _, task := range tasks {
		select {
		case sem <- struct{}{}:
		case <-probeCtx.Done():
			recordBatchErr(composeCallFailure("runtime-status-batch", nil, probeCtx.Err()))
			continue
		}
		wg.Add(1)
		go func(t serviceTask) {
			defer wg.Done()
			defer func() { <-sem }()
			output, runErr := controller.runCommand(probeCtx, t.dir, "docker", "compose", "ps", "--all", "--format=json", t.service)
			if runErr != nil {
				if probeCtx.Err() != nil || dockerDaemonWideFailure(output, runErr) {
					recordBatchErr(composeCallFailure("runtime-status-batch", output, runErr))
					return
				}
				mu.Lock()
				st := states[t.appID]
				if composeWorkspaceUninitialized(output, runErr) {
					st.missing = true
					st.services[t.svcIdx] = ServiceRuntimeStatus{Service: t.service, State: RuntimeStateMissing}
				} else {
					st.failed = true
				}
				mu.Unlock()
				return
			}
			rows, decodeErr := decodeComposeContainerStatuses(output)
			if decodeErr != nil {
				mu.Lock()
				states[t.appID].failed = true
				mu.Unlock()
				return
			}
			status := aggregateServiceRuntimeStatus(t.service, rows)
			mu.Lock()
			states[t.appID].services[t.svcIdx] = status
			mu.Unlock()
		}(task)
	}
	wg.Wait()
	if batchErr != nil {
		return nil, batchErr
	}

	for _, item := range items {
		st, ok := states[item.AppID]
		if !ok {
			continue
		}
		if st.failed {
			apps[item.AppID] = AppRuntimeObservation{
				Error: composeCallFailure("runtime-status-batch", nil, nil).Error(),
			}
			continue
		}
		apps[item.AppID] = AppRuntimeObservation{Services: st.services}
	}
	return json.Marshal(AppRuntimeBatchObservation{Apps: apps})
}

func dockerDaemonWideFailure(output []byte, err error) bool {
	if errors.Is(err, exec.ErrNotFound) || errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
		return true
	}
	lower := strings.ToLower(strings.TrimSpace(string(output)))
	if err != nil {
		lower += "\n" + strings.ToLower(err.Error())
	}
	return diskCleanupDockerUnavailable(lower)
}

func composeWorkspaceUninitialized(output []byte, err error) bool {
	if errors.Is(err, os.ErrNotExist) {
		return true
	}
	lower := strings.ToLower(strings.TrimSpace(string(output)))
	if err != nil {
		lower += "\n" + strings.ToLower(err.Error())
	}
	return strings.Contains(lower, "workspace is not initialized") ||
		strings.Contains(lower, "no configuration file provided") ||
		strings.Contains(lower, "no such file or directory") ||
		strings.Contains(lower, "does not exist")
}

func dockerPSCommandDisallowed(output []byte, err error) bool {
	combined := strings.ToLower(strings.TrimSpace(string(output)))
	if err != nil {
		combined += "\n" + strings.ToLower(err.Error())
	}
	return strings.Contains(combined, "not allowed") ||
		strings.Contains(combined, "unknown flag")
}

func decodeDockerPSContainers(output []byte) ([]dockerPSContainer, error) {
	cleaned := composeJSONOutput(output)
	if len(cleaned) == 0 {
		return nil, nil
	}
	if cleaned[0] == '[' {
		var rows []dockerPSContainer
		if err := json.Unmarshal(cleaned, &rows); err != nil {
			return nil, err
		}
		return rows, nil
	}
	rows := make([]dockerPSContainer, 0, min(4096, bytes.Count(cleaned, []byte{'\n'})+1))
	decoder := json.NewDecoder(bytes.NewReader(cleaned))
	for {
		var row dockerPSContainer
		if err := decoder.Decode(&row); errors.Is(err, io.EOF) {
			break
		} else if err != nil {
			return nil, err
		}
		rows = append(rows, row)
	}
	return rows, nil
}

func parseDockerPSLabels(raw string) map[string]string {
	labels := map[string]string{}
	if strings.TrimSpace(raw) == "" {
		return labels
	}
	for part := range strings.SplitSeq(raw, ",") {
		key, value, ok := strings.Cut(part, "=")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		if key == "" {
			continue
		}
		labels[key] = strings.TrimSpace(value)
	}
	return labels
}

func dockerPSContainerToComposeStatus(container dockerPSContainer, service string) composeContainerStatus {
	health := strings.TrimSpace(container.Health)
	if health == "" {
		health = parseDockerPSHealth(container.Status)
	}
	exitCode := container.ExitCode
	if exitCode == 0 {
		exitCode = parseDockerPSExitCode(container.Status)
	}
	return composeContainerStatus{
		Service:  service,
		State:    strings.TrimSpace(container.State),
		Health:   health,
		Status:   strings.TrimSpace(container.Status),
		ExitCode: exitCode,
		Image:    strings.TrimSpace(container.Image),
	}
}

func parseDockerPSHealth(status string) string {
	lower := strings.ToLower(strings.TrimSpace(status))
	switch {
	case strings.Contains(lower, "(unhealthy)"):
		return "unhealthy"
	case strings.Contains(lower, "(health: starting)"), strings.Contains(lower, "(starting)"):
		return RuntimeStateStarting
	case strings.Contains(lower, "(healthy)"):
		return "healthy"
	default:
		return ""
	}
}

func parseDockerPSExitCode(status string) int {
	match := dockerPSExitCodePattern.FindStringSubmatch(status)
	if len(match) < 2 {
		return 0
	}
	code, err := strconv.Atoi(match[1])
	if err != nil {
		return 0
	}
	return code
}

func normalizeComposeProjectName(name string) string {
	var builder strings.Builder
	for _, r := range strings.ToLower(strings.TrimSpace(name)) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-' || r == '_' {
			builder.WriteRune(r)
		}
	}
	return strings.TrimLeft(builder.String(), "-_")
}

func composeProjectMatchKeys(root, appID string) []string {
	seen := map[string]struct{}{}
	var keys []string
	add := func(raw string) {
		val := strings.TrimSpace(raw)
		if val == "" {
			return
		}
		if _, ok := seen[val]; ok {
			return
		}
		seen[val] = struct{}{}
		keys = append(keys, val)
	}
	add(appID)
	add(normalizeComposeProjectName(appID))
	if strings.TrimSpace(root) != "" {
		if dir, err := AppWorkDir(root, appID); err == nil {
			if payload, err := os.ReadFile(filepath.Join(dir, ComposeFileName)); err == nil {
				var header struct {
					Name string `yaml:"name"`
				}
				if yaml.Unmarshal(payload, &header) == nil && strings.TrimSpace(header.Name) != "" {
					add(header.Name)
					add(normalizeComposeProjectName(header.Name))
				}
			}
		}
	}
	return keys
}

func hasPotentialUnlabeledContainers(unlabeled []string, projectKeys []string) bool {
	if len(unlabeled) == 0 || len(projectKeys) == 0 {
		return false
	}
	for _, name := range unlabeled {
		if name == "" {
			continue
		}
		for _, key := range projectKeys {
			lowerKey := strings.ToLower(key)
			if lowerKey == "" {
				continue
			}
			if name == lowerKey ||
				strings.HasPrefix(name, lowerKey+"-") ||
				strings.HasPrefix(name, lowerKey+"_") {
				return true
			}
		}
	}
	return false
}

func classifyContainerRuntime(rawState, rawHealth string) (state, health string, rank int) {
	s := strings.ToLower(strings.TrimSpace(rawState))
	h := strings.ToLower(strings.TrimSpace(rawHealth))
	switch s {
	case RuntimeStateRunning:
		switch h {
		case "unhealthy":
			return RuntimeStateUnhealthy, h, 7
		case RuntimeStateStarting:
			return RuntimeStateStarting, h, 3
		default:
			return RuntimeStateRunning, h, 1
		}
	case RuntimeStateRestarting:
		return RuntimeStateRestarting, h, 6
	case RuntimeStateDead:
		return RuntimeStateDead, h, 5
	case RuntimeStateExited:
		return RuntimeStateExited, h, 5
	case RuntimeStatePaused:
		return RuntimeStatePaused, h, 4
	case RuntimeStateCreated:
		return RuntimeStateCreated, h, 2
	case "":
		switch h {
		case "unhealthy":
			return RuntimeStateUnhealthy, h, 7
		case RuntimeStateStarting:
			return RuntimeStateStarting, h, 3
		default:
			return RuntimeStateMissing, h, 5
		}
	default:
		return s, h, 5
	}
}

func sanitizeRuntimeStatusText(text string) string {
	cleaned := redactLocalDockerMarkers(strings.TrimSpace(text))
	if len(cleaned) > maxRuntimeStatusTextBytes {
		cleaned = cleaned[:maxRuntimeStatusTextBytes]
	}
	return cleaned
}

func aggregateServiceRuntimeStatus(service string, rows []composeContainerStatus) ServiceRuntimeStatus {
	matched := false
	bestRank := -1
	best := ServiceRuntimeStatus{
		Service: service,
		State:   RuntimeStateMissing,
	}
	for _, row := range rows {
		if row.Service != "" && row.Service != service {
			continue
		}
		state, health, rank := classifyContainerRuntime(row.State, row.Health)
		statusText := sanitizeRuntimeStatusText(row.Status)
		candidate := ServiceRuntimeStatus{
			Service:  service,
			State:    state,
			Health:   health,
			Status:   statusText,
			ExitCode: row.ExitCode,
		}
		if !matched || rank > bestRank {
			matched = true
			bestRank = rank
			best = candidate
			continue
		}
		if rank == bestRank {
			if candidate.ExitCode != 0 && best.ExitCode == 0 {
				best = candidate
				continue
			}
			if best.Health == "" && candidate.Health != "" {
				best.Health = candidate.Health
			}
			if best.Status == "" && candidate.Status != "" {
				best.Status = candidate.Status
			}
		}
	}
	return best
}

func (controller *Controller) runtimeClock() time.Time {
	if controller != nil && controller.runtimeNow != nil {
		return controller.runtimeNow()
	}
	return time.Now()
}

func (controller *Controller) invalidateRuntimeCache(appID string) {
	if controller == nil || strings.TrimSpace(appID) == "" {
		return
	}
	controller.mu.Lock()
	controller.invalidateRuntimeLocked(appID)
	controller.mu.Unlock()
}

func (controller *Controller) invalidateRuntimeLocked(appID string) {
	delete(controller.runtimeCache, appID)
	if flight := controller.runtimeInFlight[appID]; flight != nil {
		delete(controller.runtimeInFlight, appID)
		for id := range flight.scopes {
			if controller.runtimeInFlight[id] == flight {
				return
			}
		}
		flight.cancel()
	}
}

const maxFleetProbeAgents = 16

// observeAppsRuntimeCachedOrSchedule implements stale-while-revalidate caching
// for GET /api/apps: it returns immediately from cached or stored state and
// schedules deduplicated background batch probes for stale/uncached apps.
func (controller *Controller) observeAppsRuntimeCachedOrSchedule(apps []App) map[string]appRuntimeProbeResult {
	if controller == nil || controller.uiRuntimeObserver == nil || len(apps) == 0 {
		return nil
	}
	results := make(map[string]appRuntimeProbeResult, len(apps))
	var needsRefresh []App
	now := controller.runtimeClock()

	controller.mu.Lock()
	for _, app := range apps {
		cached, ok := controller.runtimeCachedLocked(app)
		flight := controller.runtimeInFlight[app.ID]
		inFlight := flight != nil && flight.scopes[app.ID] == runtimeScope(app)
		if ok && cached.HasSuccess && now.Sub(cached.ObservedAt) < runtimeObservationTTL {
			results[app.ID] = appRuntimeProbeResult{
				Enabled:     true,
				OK:          true,
				ObservedAt:  cached.ObservedAt,
				Observation: cloneAppRuntimeObservation(cached.Observation),
			}
			continue
		}
		if ok && !cached.FailedAt.IsZero() && now.Sub(cached.FailedAt) < runtimeFailureCacheTTL && !inFlight {
			res := appRuntimeProbeResult{
				Enabled:      true,
				OK:           false,
				ObservedAt:   cached.ObservedAt,
				Stale:        cached.HasSuccess,
				AgentOffline: cached.LastOffline,
				Error:        cached.LastError,
			}
			if cached.HasSuccess {
				res.HasLastKnown = true
				res.Observation = cloneAppRuntimeObservation(cached.Observation)
			}
			results[app.ID] = res
			continue
		}
		if ok && cached.HasSuccess {
			results[app.ID] = appRuntimeProbeResult{
				Enabled:     true,
				OK:          true,
				Checking:    true,
				Stale:       true,
				ObservedAt:  cached.ObservedAt,
				Observation: cloneAppRuntimeObservation(cached.Observation),
			}
		} else {
			results[app.ID] = appRuntimeProbeResult{
				Enabled:  false,
				Checking: true,
			}
		}
		if !inFlight {
			needsRefresh = append(needsRefresh, app)
		}
	}
	if len(needsRefresh) > 0 {
		order, byAgent := groupAppsByAgent(needsRefresh)
		for _, agentID := range order {
			controller.startRuntimeBatchLocked(agentID, byAgent[agentID], false, false).background = true
		}
	}
	controller.mu.Unlock()
	return results
}

func groupAppsByAgent(apps []App) ([]string, map[string][]App) {
	var agentOrder []string
	byAgent := make(map[string][]App)
	for _, app := range apps {
		key := app.AgentID
		if _, exists := byAgent[key]; !exists {
			agentOrder = append(agentOrder, key)
		}
		byAgent[key] = append(byAgent[key], app)
	}
	return agentOrder, byAgent
}

func (controller *Controller) startRuntimeBatchLocked(agentID string, apps []App, forceRefresh, single bool) *runtimeBatchFlight {
	if controller.runtimeInFlight == nil {
		controller.runtimeInFlight = make(map[string]*runtimeBatchFlight)
	}
	read, ctx := newSharedRead(runtimeListProbeTimeout, forceRefresh)
	flight := &runtimeBatchFlight{sharedRead: read, scopes: make(map[string]uint64, len(apps))}
	for _, app := range apps {
		flight.scopes[app.ID] = runtimeScope(app)
		controller.runtimeInFlight[app.ID] = flight
	}
	targets := cloneApps(apps)
	go func() {
		defer flight.cancel()
		flight.results = controller.executeAgentAppsRuntimeBatch(ctx, agentID, targets, flight, single)
		controller.mu.Lock()
		controller.removeRuntimeFlightLocked(flight)
		close(flight.done)
		controller.mu.Unlock()
	}()
	return flight
}

func (controller *Controller) removeRuntimeFlightLocked(flight *runtimeBatchFlight) {
	for id := range flight.scopes {
		if controller.runtimeInFlight[id] == flight {
			delete(controller.runtimeInFlight, id)
		}
	}
}

type runtimeReadOptions struct {
	force  bool
	single bool
	warmup bool
}

// Join all compatible probes first. Only apps without a live read need a
// new node RPC, even if the previous request covered a different subset.
func (controller *Controller) readAgentRuntime(ctx context.Context, agentID string, apps []App, opts runtimeReadOptions) map[string]appRuntimeProbeResult {
	results := make(map[string]appRuntimeProbeResult, len(apps))
	pending := make(map[*runtimeBatchFlight][]App)
	var missing []App
	now := controller.runtimeClock()
	controller.mu.Lock()
	for _, app := range apps {
		if !opts.force && !opts.warmup {
			if cached, ok := controller.runtimeCachedLocked(app); ok && cached.HasSuccess && now.Sub(cached.ObservedAt) < runtimeObservationTTL {
				results[app.ID] = appRuntimeProbeResult{Enabled: true, OK: true, ObservedAt: cached.ObservedAt, Observation: cloneAppRuntimeObservation(cached.Observation)}
				continue
			}
		}
		f := controller.runtimeInFlight[app.ID]
		if f != nil && (!opts.force || f.forced) && f.scopes[app.ID] == runtimeScope(app) {
			pending[f] = append(pending[f], app)
		} else {
			missing = append(missing, app)
		}
	}
	if len(missing) > 0 && ctx.Err() == nil {
		flight := controller.startRuntimeBatchLocked(agentID, missing, opts.force, opts.single)
		pending[flight] = missing
		missing = nil
	}
	for f := range pending {
		f.waiters++
	}
	controller.mu.Unlock()
	for _, app := range missing {
		results[app.ID] = controller.unavailableRuntimeResult(app, ctx.Err())
	}
	for f, group := range pending {
		err := f.wait(ctx, &controller.mu, func() { controller.removeRuntimeFlightLocked(f) })
		for _, app := range group {
			if err == nil {
				if res, ok := f.results[app.ID]; ok {
					res.Observation = cloneAppRuntimeObservation(res.Observation)
					results[app.ID] = res
					continue
				}
			}
			results[app.ID] = controller.unavailableRuntimeResult(app, err)
		}
	}
	return results
}

func (controller *Controller) executeAgentAppsRuntimeBatch(ctx context.Context, agentKey string, apps []App, flight *runtimeBatchFlight, single bool) map[string]appRuntimeProbeResult {
	results := make(map[string]appRuntimeProbeResult, len(apps))
	if batchObserver, ok := controller.uiRuntimeObserver.(BatchAppRuntimeObserver); ok && !single {
		batchObs, err := batchObserver.ObserveAppsRuntimeBatch(ctx, agentKey, apps)
		if err != nil {
			probeErr := classifyRuntimeProbeError(ctx, err)
			for _, app := range apps {
				results[app.ID] = controller.recordRuntimeProbeFailure(app.ID, flight, probeErr)
			}
			return results
		}
		observedAt := controller.runtimeClock()
		for _, app := range apps {
			obs, found := batchObs[app.ID]
			if !found {
				obs = AppRuntimeObservation{Services: []ServiceRuntimeStatus{}}
			}
			if strings.TrimSpace(obs.Error) != "" {
				results[app.ID] = controller.recordRuntimeProbeFailure(app.ID, flight, errors.New(obs.Error))
				continue
			}
			cloned := cloneAppRuntimeObservation(obs)
			controller.storeRuntimeObservation(app.ID, flight, cloned, observedAt)
			results[app.ID] = appRuntimeProbeResult{
				Enabled:     true,
				OK:          true,
				ObservedAt:  observedAt,
				Observation: cloned,
			}
		}
		return results
	}

	// Fallback for observers that only implement single-app AppRuntimeObserver.
	var (
		mu  sync.Mutex
		wg  sync.WaitGroup
		sem = make(chan struct{}, runtimeStatusConcurrency)
	)
	for _, app := range apps {
		select {
		case sem <- struct{}{}:
		case <-ctx.Done():
			mu.Lock()
			results[app.ID] = controller.unavailableRuntimeResult(app, ctx.Err())
			mu.Unlock()
			continue
		}
		wg.Add(1)
		go func(target App) {
			defer wg.Done()
			defer func() { <-sem }()
			res := controller.probeAppRuntime(ctx, target, flight)
			mu.Lock()
			results[target.ID] = res
			mu.Unlock()
		}(app)
	}
	wg.Wait()
	return results
}

func (controller *Controller) observeAppsRuntime(ctx context.Context, apps []App, forceRefresh bool) map[string]appRuntimeProbeResult {
	return controller.observeAppsRuntimeFleet(ctx, apps, runtimeListProbeTimeout, forceRefresh)
}

// observeAppsRuntimeFleet observes apps across multiple Agents with per-node
// timeout isolation so a slow or packet-losing Agent cannot stall healthy nodes.
func (controller *Controller) observeAppsRuntimeFleet(ctx context.Context, apps []App, perNodeTimeout time.Duration, forceRefresh bool) map[string]appRuntimeProbeResult {
	if controller == nil || controller.uiRuntimeObserver == nil || len(apps) == 0 {
		return nil
	}
	if perNodeTimeout <= 0 {
		perNodeTimeout = runtimeListProbeTimeout
	}
	results := make(map[string]appRuntimeProbeResult, len(apps))
	var uncached []App

	// Step 1: satisfy unexpired cache hits before touching any semaphore or
	// network probe so slow/hanging agents cannot starve freshly cached apps.
	if !forceRefresh {
		now := controller.runtimeClock()
		controller.mu.Lock()
		for _, app := range apps {
			if cached, ok := controller.runtimeCachedLocked(app); ok && cached.HasSuccess && now.Sub(cached.ObservedAt) < runtimeObservationTTL {
				results[app.ID] = appRuntimeProbeResult{
					Enabled:     true,
					OK:          true,
					ObservedAt:  cached.ObservedAt,
					Observation: cloneAppRuntimeObservation(cached.Observation),
				}
				continue
			}
			uncached = append(uncached, app)
		}
		controller.mu.Unlock()
	} else {
		uncached = append(uncached, apps...)
	}
	if len(uncached) == 0 {
		return results
	}

	// Step 2: group uncached probes by agent so one slow/hanging agent cannot
	// monopolize all concurrency slots and starve healthy online agents, and
	// batch all apps on each node into a single singleflight-deduplicated RPC
	// with an isolated per-node deadline.
	agentOrder, byAgent := groupAppsByAgent(uncached)

	var (
		mu       sync.Mutex
		agentWG  sync.WaitGroup
		agentSem = make(chan struct{}, min(len(agentOrder), maxFleetProbeAgents))
	)
	for _, agentKey := range agentOrder {
		agentApps := byAgent[agentKey]
		select {
		case agentSem <- struct{}{}:
		case <-ctx.Done():
			mu.Lock()
			for _, target := range agentApps {
				results[target.ID] = controller.unavailableRuntimeResult(target, ctx.Err())
			}
			mu.Unlock()
			continue
		}
		agentWG.Add(1)
		go func(agentID string, group []App) {
			defer agentWG.Done()
			defer func() { <-agentSem }()
			nodeCtx, cancel := context.WithTimeout(ctx, perNodeTimeout)
			defer cancel()
			nodeResults := controller.readAgentRuntime(nodeCtx, agentID, group, runtimeReadOptions{force: forceRefresh})
			mu.Lock()
			for key, result := range nodeResults {
				results[key] = result
			}
			mu.Unlock()
		}(agentKey, agentApps)
	}
	agentWG.Wait()
	return results
}

func (controller *Controller) observeSingleAppRuntime(ctx context.Context, app App, forceRefresh bool) appRuntimeProbeResult {
	if controller == nil || controller.uiRuntimeObserver == nil {
		return appRuntimeProbeResult{}
	}
	probeCtx, cancel := context.WithTimeout(ctx, runtimeDetailProbeTimeout)
	defer cancel()
	return controller.readAgentRuntime(probeCtx, app.AgentID, []App{app}, runtimeReadOptions{force: forceRefresh, single: true})[app.ID]
}

func (controller *Controller) storeRuntimeObservation(appID string, flight *runtimeBatchFlight, obs AppRuntimeObservation, observedAt time.Time) {
	controller.mu.Lock()
	if controller.runtimeCache == nil {
		controller.runtimeCache = map[string]cachedAppRuntime{}
	}
	if controller.runtimeInFlight[appID] == flight {
		controller.runtimeCache[appID] = cachedAppRuntime{
			scope:       flight.scopes[appID],
			Observation: obs,
			ObservedAt:  observedAt,
			HasSuccess:  true,
		}
	}
	controller.mu.Unlock()
}

func (controller *Controller) recordRuntimeProbeFailure(appID string, flight *runtimeBatchFlight, err error) appRuntimeProbeResult {
	failedAt := controller.runtimeClock()
	errText := publicRuntimeProbeError(err)
	offline := errors.Is(err, ErrAgentOffline)

	controller.mu.Lock()
	if controller.runtimeCache == nil {
		controller.runtimeCache = map[string]cachedAppRuntime{}
	}
	cached, ok := controller.runtimeCache[appID]
	scope := flight.scopes[appID]
	if ok && cached.scope != 0 && cached.scope != scope {
		cached, ok = cachedAppRuntime{}, false
	}
	if controller.runtimeInFlight[appID] == flight {
		cached.scope = scope
		cached.FailedAt = failedAt
		cached.LastError = errText
		cached.LastOffline = offline
		controller.runtimeCache[appID] = cached
	}
	controller.mu.Unlock()

	res := appRuntimeProbeResult{
		Enabled:      true,
		OK:           false,
		AgentOffline: offline,
		Error:        errText,
	}
	if ok && cached.HasSuccess {
		res.HasLastKnown = true
		res.Observation = cloneAppRuntimeObservation(cached.Observation)
	}
	return res
}

func (controller *Controller) unavailableRuntimeResult(app App, err error) appRuntimeProbeResult {
	controller.mu.Lock()
	cached, ok := controller.runtimeCachedLocked(app)
	controller.mu.Unlock()
	res := appRuntimeProbeResult{
		Enabled:      true,
		OK:           false,
		AgentOffline: errors.Is(err, ErrAgentOffline),
		Error:        publicRuntimeProbeError(err),
	}
	if ok && cached.HasSuccess {
		res.HasLastKnown = true
		res.Observation = cloneAppRuntimeObservation(cached.Observation)
	}
	return res
}

func (controller *Controller) probeAppRuntime(ctx context.Context, app App, flight *runtimeBatchFlight) appRuntimeProbeResult {
	if err := ctx.Err(); err != nil {
		return controller.unavailableRuntimeResult(app, err)
	}
	obs, err := controller.uiRuntimeObserver.ObserveAppRuntime(ctx, app)
	if err != nil {
		return controller.recordRuntimeProbeFailure(app.ID, flight, classifyRuntimeProbeError(ctx, err))
	}

	observedAt := controller.runtimeClock()
	cloned := cloneAppRuntimeObservation(obs)
	controller.storeRuntimeObservation(app.ID, flight, cloned, observedAt)

	return appRuntimeProbeResult{
		Enabled:     true,
		OK:          true,
		ObservedAt:  observedAt,
		Observation: cloned,
	}
}

func classifyRuntimeProbeError(ctx context.Context, err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, ErrAgentOffline) || errors.Is(err, context.DeadlineExceeded) {
		return err
	}
	if ctx != nil && errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return context.DeadlineExceeded
	}
	return err
}

func publicRuntimeProbeError(err error) string {
	switch {
	case errors.Is(err, ErrAgentOffline):
		return "节点离线，无法获取实时容器状态"
	case errors.Is(err, context.DeadlineExceeded):
		return "获取实时容器状态超时，请重试"
	default:
		return "无法获取实时容器状态，请确认节点在线后重试"
	}
}

func applyRuntimeObservation(view *appView, running bool, deployment Deployment, probe appRuntimeProbeResult) {
	if view == nil {
		return
	}
	if probe.Checking {
		view.RuntimeChecking = true
	}
	if !probe.Enabled {
		return
	}
	if probe.OK {
		view.RuntimeProbe = RuntimeProbeOK
		view.RuntimeError = ""
		services := projectServiceRuntimeOntoView(view, probe.Observation)
		status, summary := deriveAppRuntimeStatus(services, running, deployment)
		if status != "" {
			view.Status = status
		}
		view.RuntimeSummary = summary
		view.AnomalyBadges = ComputeAppAnomalyBadges(probe)
		if view.Status == OpsStatusPublishing {
			view.Notice = ""
		}
		view.Actions = appViewActions(view.Status, view.Notice, deployment)
		return
	}

	// Probe failed or node offline: mark unavailable and distinguish confirmed
	// node offline from transient probe timeouts.
	view.RuntimeProbe = RuntimeProbeUnavailable
	view.RuntimeError = probe.Error
	if view.RuntimeError == "" {
		view.RuntimeError = publicRuntimeProbeError(nil)
	}

	if pub := deployment.publicationStatus(); pub == AppStatusPublishing {
		view.Status = OpsStatusPublishing
		view.Notice = ""
		view.RuntimeSummary = "状态待更新"
		view.Actions = appViewActions(view.Status, view.Notice, deployment)
		return
	} else if pub == AppStatusUnhealthy {
		view.Status = OpsStatusUnhealthy
		view.RuntimeSummary = "状态待更新"
		view.Actions = appViewActions(view.Status, view.Notice, deployment)
		return
	}

	if !probe.AgentOffline {
		// Transient probe timeout / RPC unavailability: preserve last-known
		// status (including "运行中") with a neutral indicator instead of
		// falsely marking healthy apps as "异常" or "已停止".
		if probe.HasLastKnown {
			lastServices := projectServiceRuntimeOntoView(view, probe.Observation)
			lastStatus, lastSummary := deriveAppRuntimeStatus(lastServices, running, deployment)
			if lastStatus != "" {
				view.Status = lastStatus
			}
			if lastStatus == OpsStatusRunning || lastSummary == "" {
				view.RuntimeSummary = "状态待更新"
			} else {
				view.RuntimeSummary = lastSummary
			}
			view.Actions = appViewActions(view.Status, view.Notice, deployment)
			return
		}
		if running {
			view.Status = OpsStatusRunning
		} else {
			view.Status = OpsStatusStopped
		}
		view.RuntimeSummary = "状态待更新"
		view.Actions = appViewActions(view.Status, view.Notice, deployment)
		return
	}

	// Confirmed offline node: retain safe last-known anomaly when available and
	// never fake "运行中".
	if probe.HasLastKnown {
		lastServices := projectServiceRuntimeOntoView(view, probe.Observation)
		lastStatus, lastSummary := deriveAppRuntimeStatus(lastServices, running, deployment)
		if lastStatus != "" && lastStatus != OpsStatusRunning {
			view.Status = lastStatus
			view.RuntimeSummary = lastSummary
			if view.RuntimeSummary == "" {
				view.RuntimeSummary = "状态探测不可用"
			}
			view.Actions = appViewActions(view.Status, view.Notice, deployment)
			return
		}
		// Last known status was "运行中", but the node is now confirmed offline:
		// clear stale "running" badges and avoid faking "运行中".
		clearViewServiceRuntime(view)
	}

	if !running {
		view.Status = OpsStatusStopped
	} else {
		view.Status = OpsStatusUnhealthy
	}
	view.RuntimeSummary = "状态探测不可用"
	view.Actions = appViewActions(view.Status, view.Notice, deployment)
}

func clearViewServiceRuntime(view *appView) {
	for i := range view.ServiceImages {
		view.ServiceImages[i].RuntimeState = ""
		view.ServiceImages[i].Health = ""
		view.ServiceImages[i].RuntimeText = ""
		view.ServiceImages[i].ExitCode = 0
	}
}

func projectServiceRuntimeOntoView(view *appView, obs AppRuntimeObservation) []ServiceRuntimeStatus {
	byService := make(map[string]ServiceRuntimeStatus, len(obs.Services))
	for _, item := range obs.Services {
		byService[item.Service] = item
	}
	if len(view.ServiceImages) == 0 {
		return obs.Services
	}
	resolved := make([]ServiceRuntimeStatus, 0, len(view.ServiceImages))
	for i := range view.ServiceImages {
		name := view.ServiceImages[i].Name
		item, ok := byService[name]
		if !ok {
			item = ServiceRuntimeStatus{Service: name, State: RuntimeStateMissing}
		}
		view.ServiceImages[i].RuntimeState = item.State
		view.ServiceImages[i].Health = item.Health
		view.ServiceImages[i].RuntimeText = item.Status
		view.ServiceImages[i].ExitCode = item.ExitCode
		resolved = append(resolved, item)
	}
	return resolved
}

func deriveAppRuntimeStatus(services []ServiceRuntimeStatus, running bool, deployment Deployment) (status, summary string) {
	if pub := deployment.publicationStatus(); pub == AppStatusPublishing {
		return OpsStatusPublishing, ""
	} else if pub == AppStatusUnhealthy {
		return OpsStatusUnhealthy, ""
	}
	total := len(services)
	if total == 0 {
		if running {
			return OpsStatusRunning, ""
		}
		return OpsStatusStopped, ""
	}

	var (
		runningCount     int
		startingCount    int
		missingCount     int
		anomalyCount     int
		hardAnomalyCount int
		nonZeroExitCount int
		anomalies        []string
	)
	for _, svc := range services {
		state := strings.ToLower(strings.TrimSpace(svc.State))
		health := strings.ToLower(strings.TrimSpace(svc.Health))
		switch {
		case state == RuntimeStateExited:
			anomalyCount++
			if svc.ExitCode != 0 {
				nonZeroExitCount++
			}
			anomalies = append(anomalies, formatServiceAnomaly(svc.Service, RuntimeStateExited, svc.ExitCode))
		case state == RuntimeStateUnhealthy || (state == RuntimeStateRunning && health == "unhealthy"):
			anomalyCount++
			hardAnomalyCount++
			anomalies = append(anomalies, formatServiceAnomaly(svc.Service, RuntimeStateUnhealthy, svc.ExitCode))
		case state == RuntimeStateRunning:
			runningCount++
		case state == RuntimeStateStarting || state == RuntimeStateCreated:
			startingCount++
		case state == RuntimeStateMissing || state == "":
			anomalyCount++
			missingCount++
			anomalies = append(anomalies, formatServiceAnomaly(svc.Service, RuntimeStateMissing, 0))
		case state == RuntimeStateRestarting:
			anomalyCount++
			hardAnomalyCount++
			anomalies = append(anomalies, formatServiceAnomaly(svc.Service, RuntimeStateRestarting, svc.ExitCode))
		case state == RuntimeStateDead:
			anomalyCount++
			hardAnomalyCount++
			anomalies = append(anomalies, formatServiceAnomaly(svc.Service, RuntimeStateDead, svc.ExitCode))
		case state == RuntimeStatePaused:
			anomalyCount++
			hardAnomalyCount++
			anomalies = append(anomalies, formatServiceAnomaly(svc.Service, RuntimeStatePaused, svc.ExitCode))
		default:
			anomalyCount++
			hardAnomalyCount++
			anomalies = append(anomalies, formatServiceAnomaly(svc.Service, state, svc.ExitCode))
		}
	}

	activeCount := runningCount + startingCount
	if anomalyCount == 0 {
		if startingCount > 0 {
			return OpsStatusRunning, fmt.Sprintf("%d/%d 运行中，%d 启动中", runningCount, total, startingCount)
		}
		return OpsStatusRunning, fmt.Sprintf("%d/%d 运行中", runningCount, total)
	}
	if activeCount > 0 {
		return OpsStatusPartialAnomaly, fmt.Sprintf("%d/%d 运行中，%s", activeCount, total, summarizeAnomalies(anomalies))
	}
	// Zero active services.
	if missingCount == total {
		return OpsStatusStopped, "容器未创建"
	}
	if hardAnomalyCount > 0 || (running && nonZeroExitCount > 0) {
		return OpsStatusUnhealthy, fmt.Sprintf("0/%d 运行中，%s", total, summarizeAnomalies(anomalies))
	}
	return OpsStatusStopped, "已停止"
}

func formatServiceAnomaly(service, state string, exitCode int) string {
	switch state {
	case RuntimeStateUnhealthy:
		return service + " 不健康"
	case RuntimeStateRestarting:
		return service + " 重启中"
	case RuntimeStateDead:
		return service + " 已故障"
	case RuntimeStatePaused:
		return service + " 已暂停"
	case RuntimeStateMissing:
		return service + " 未创建"
	case RuntimeStateExited:
		if exitCode != 0 {
			return fmt.Sprintf("%s 异常退出(%d)", service, exitCode)
		}
		return service + " 已退出"
	default:
		return service + " 异常"
	}
}

func summarizeAnomalies(items []string) string {
	if len(items) == 0 {
		return ""
	}
	if len(items) <= 2 {
		return strings.Join(items, "、")
	}
	return fmt.Sprintf("%s、%s 等 %d 项", items[0], items[1], len(items))
}
