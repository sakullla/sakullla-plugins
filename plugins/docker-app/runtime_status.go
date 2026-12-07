package dockerapp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"sync"
	"time"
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
	runtimeObservationTTL     = 15 * time.Second
	runtimeListProbeTimeout   = 1500 * time.Millisecond
	runtimeDetailProbeTimeout = 2 * time.Second
	maxRuntimeStatusTextBytes = 256
)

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

type cachedAppRuntime struct {
	Observation AppRuntimeObservation
	ObservedAt  time.Time
	HasSuccess  bool
}

type appRuntimeProbeResult struct {
	Enabled      bool
	OK           bool
	Observation  AppRuntimeObservation
	HasLastKnown bool
	Error        string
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
	if len(services) == 0 {
		return json.Marshal(AppRuntimeObservation{Services: []ServiceRuntimeStatus{}})
	}
	dir, err := AppWorkDir(root, request.AppID)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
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
			recordErr(composeCallFailure("runtime-status", nil, probeCtx.Err()))
			continue
		}
		wg.Add(1)
		go func(idx int, name string) {
			defer wg.Done()
			defer func() { <-sem }()
			output, runErr := controller.runCommand(probeCtx, dir, "docker", "compose", "ps", "--all", "--format=json", name)
			if runErr != nil {
				recordErr(composeCallFailure("runtime-status", output, runErr))
				return
			}
			rows, decodeErr := decodeComposeContainerStatuses(output)
			if decodeErr != nil {
				recordErr(composeCallFailure("runtime-status", output, decodeErr))
				return
			}
			results[idx] = aggregateServiceRuntimeStatus(name, rows)
		}(index, service)
	}
	wg.Wait()
	if firstErr != nil {
		return nil, firstErr
	}
	return json.Marshal(AppRuntimeObservation{Services: results})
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
	delete(controller.runtimeCache, appID)
	if controller.runtimeCacheEpoch == nil {
		controller.runtimeCacheEpoch = map[string]uint64{}
	}
	controller.runtimeCacheEpoch[appID]++
	controller.mu.Unlock()
}

const maxFleetProbeAgents = 16

func (controller *Controller) observeAppsRuntime(ctx context.Context, apps []App, forceRefresh bool) map[string]appRuntimeProbeResult {
	if controller == nil || controller.uiRuntimeObserver == nil || len(apps) == 0 {
		return nil
	}
	results := make(map[string]appRuntimeProbeResult, len(apps))
	var uncached []App

	// Step 1: satisfy unexpired cache hits before touching any semaphore or
	// network probe so slow/hanging agents cannot starve freshly cached apps.
	if !forceRefresh {
		now := controller.runtimeClock()
		controller.mu.Lock()
		for _, app := range apps {
			if cached, ok := controller.runtimeCache[app.ID]; ok && cached.HasSuccess && now.Sub(cached.ObservedAt) < runtimeObservationTTL {
				results[app.ID] = appRuntimeProbeResult{
					Enabled:     true,
					OK:          true,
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
	// monopolize all concurrency slots and starve healthy online agents.
	var agentOrder []string
	byAgent := make(map[string][]App)
	for _, app := range uncached {
		key := app.AgentID
		if _, exists := byAgent[key]; !exists {
			agentOrder = append(agentOrder, key)
		}
		byAgent[key] = append(byAgent[key], app)
	}

	perAgentLimit := runtimeStatusConcurrency
	if len(agentOrder) > 1 {
		perAgentLimit = max(1, runtimeStatusConcurrency/len(agentOrder))
	}

	probeCtx, cancel := context.WithTimeout(ctx, runtimeListProbeTimeout)
	defer cancel()

	var (
		mu       sync.Mutex
		agentWG  sync.WaitGroup
		agentSem = make(chan struct{}, min(len(agentOrder), maxFleetProbeAgents))
	)
	for _, agentKey := range agentOrder {
		agentApps := byAgent[agentKey]
		select {
		case agentSem <- struct{}{}:
		case <-probeCtx.Done():
			mu.Lock()
			for _, target := range agentApps {
				results[target.ID] = controller.unavailableRuntimeResult(target.ID, probeCtx.Err())
			}
			mu.Unlock()
			continue
		}
		agentWG.Add(1)
		go func(group []App) {
			defer agentWG.Done()
			defer func() { <-agentSem }()
			var (
				wg  sync.WaitGroup
				sem = make(chan struct{}, perAgentLimit)
			)
			for _, app := range group {
				select {
				case sem <- struct{}{}:
				case <-probeCtx.Done():
					mu.Lock()
					results[app.ID] = controller.unavailableRuntimeResult(app.ID, probeCtx.Err())
					mu.Unlock()
					continue
				}
				wg.Add(1)
				go func(target App) {
					defer wg.Done()
					defer func() { <-sem }()
					res := controller.observeAppRuntime(probeCtx, target, forceRefresh)
					mu.Lock()
					results[target.ID] = res
					mu.Unlock()
				}(app)
			}
			wg.Wait()
		}(agentApps)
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
	return controller.observeAppRuntime(probeCtx, app, forceRefresh)
}

func (controller *Controller) unavailableRuntimeResult(appID string, err error) appRuntimeProbeResult {
	controller.mu.Lock()
	cached, ok := controller.runtimeCache[appID]
	controller.mu.Unlock()
	res := appRuntimeProbeResult{
		Enabled: true,
		OK:      false,
		Error:   publicRuntimeProbeError(err),
	}
	if ok && cached.HasSuccess {
		res.HasLastKnown = true
		res.Observation = cloneAppRuntimeObservation(cached.Observation)
	}
	return res
}

func (controller *Controller) observeAppRuntime(ctx context.Context, app App, forceRefresh bool) appRuntimeProbeResult {
	if controller == nil || controller.uiRuntimeObserver == nil {
		return appRuntimeProbeResult{}
	}
	now := controller.runtimeClock()
	controller.mu.Lock()
	cached, hasCached := controller.runtimeCache[app.ID]
	epoch := controller.runtimeCacheEpoch[app.ID]
	controller.mu.Unlock()

	if !forceRefresh && hasCached && cached.HasSuccess && now.Sub(cached.ObservedAt) < runtimeObservationTTL {
		return appRuntimeProbeResult{
			Enabled:     true,
			OK:          true,
			Observation: cloneAppRuntimeObservation(cached.Observation),
		}
	}

	obs, err := controller.uiRuntimeObserver.ObserveAppRuntime(ctx, app)
	if err != nil {
		return controller.unavailableRuntimeResult(app.ID, err)
	}

	observedAt := controller.runtimeClock()
	cloned := cloneAppRuntimeObservation(obs)
	controller.mu.Lock()
	if controller.runtimeCache == nil {
		controller.runtimeCache = map[string]cachedAppRuntime{}
	}
	if controller.runtimeCacheEpoch[app.ID] == epoch {
		controller.runtimeCache[app.ID] = cachedAppRuntime{
			Observation: cloned,
			ObservedAt:  observedAt,
			HasSuccess:  true,
		}
	}
	controller.mu.Unlock()

	return appRuntimeProbeResult{
		Enabled:     true,
		OK:          true,
		Observation: cloneAppRuntimeObservation(cloned),
	}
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
	if view == nil || !probe.Enabled {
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
		if view.Status == OpsStatusPublishing {
			view.Notice = ""
		}
		view.Actions = appViewActions(view.Status, view.Notice, deployment)
		return
	}

	// Probe failed or node offline: mark unavailable, retain safe last-known
	// status when available, and NEVER fake "运行中".
	view.RuntimeProbe = RuntimeProbeUnavailable
	view.RuntimeError = probe.Error
	if view.RuntimeError == "" {
		view.RuntimeError = publicRuntimeProbeError(nil)
	}

	if pub := deployment.publicationStatus(); pub == AppStatusPublishing {
		view.Status = OpsStatusPublishing
		view.Notice = ""
		view.RuntimeSummary = "状态探测不可用"
		view.Actions = appViewActions(view.Status, view.Notice, deployment)
		return
	} else if pub == AppStatusUnhealthy {
		view.Status = OpsStatusUnhealthy
		view.RuntimeSummary = "状态探测不可用"
		view.Actions = appViewActions(view.Status, view.Notice, deployment)
		return
	}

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
		// Last known status was "运行中", but the probe is now unavailable:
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
