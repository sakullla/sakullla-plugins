package dockerapp

import (
	"context"
	"fmt"
	"net/http"
	"slices"
	"sort"
	"strings"
	"time"
)

const (
	DiagnosticSeverityCritical = "critical"
	DiagnosticSeverityWarning  = "warning"
	DiagnosticSeverityInfo     = "info"

	DiagnosticCodeOOMKilled        = "oom_killed"
	DiagnosticCodePortConflict     = "port_conflict"
	DiagnosticCodeDaemonStartError = "daemon_start_error"
	DiagnosticCodeUnhealthy        = "unhealthy"
	DiagnosticCodeCrashLoop        = "crash_loop"
	DiagnosticCodeCommandNotFound  = "command_not_found"
	DiagnosticCodeExitedError      = "exited_error"

	maxDiagnosticLogServices     = 2
	diagnosticLogTailLines       = 30
	maxDiagnosticLogExcerptBytes = 2048
	maxDiagnosticEvidenceItems   = 4
	maxDiagnosticEvidenceRunes   = 256
)

type DiagnosticAction struct {
	Kind    string `json:"kind"` // logs | quick_config | rollback | inspect | restart | recreate
	Service string `json:"service,omitempty"`
}

type DiagnosticFinding struct {
	Code       string             `json:"code"`
	Severity   string             `json:"severity"`
	Service    string             `json:"service,omitempty"`
	Title      string             `json:"title"`
	Reason     string             `json:"reason"`
	Params     map[string]any     `json:"params,omitempty"`
	Evidence   []string           `json:"evidence,omitempty"`
	LogExcerpt string             `json:"log_excerpt,omitempty"`
	Actions    []DiagnosticAction `json:"actions,omitempty"`
}

type AppDiagnosticsReport struct {
	AppID          string              `json:"app_id"`
	AgentID        string              `json:"agent_id"`
	Healthy        bool                `json:"healthy"`
	Degraded       bool                `json:"degraded,omitempty"`
	DegradedReason string              `json:"degraded_reason,omitempty"`
	ObservedAt     string              `json:"observed_at"`
	Findings       []DiagnosticFinding `json:"findings"`
}

// ComputeAppAnomalyBadges derives lightweight anomaly badge codes solely from
// the existing batch runtime probe without triggering any per-app inspect/logs RPC.
func ComputeAppAnomalyBadges(probe appRuntimeProbeResult) []string {
	if !probe.OK || len(probe.Observation.Services) == 0 {
		return nil
	}
	seen := map[string]struct{}{}
	for _, svc := range probe.Observation.Services {
		state := strings.ToLower(strings.TrimSpace(svc.State))
		health := strings.ToLower(strings.TrimSpace(svc.Health))
		statusLower := strings.ToLower(strings.TrimSpace(svc.Status))
		if svc.ExitCode == 137 || strings.Contains(statusLower, "oom") {
			seen["oom"] = struct{}{}
		}
		if health == RuntimeStateUnhealthy || state == RuntimeStateUnhealthy {
			seen["unhealthy"] = struct{}{}
		}
		if state == RuntimeStateRestarting {
			seen["crash_loop"] = struct{}{}
		}
		if (state == RuntimeStateExited || state == RuntimeStateDead) && svc.ExitCode != 0 && svc.ExitCode != 137 {
			seen["exited_error"] = struct{}{}
		}
		if state == RuntimeStateDead {
			seen["dead"] = struct{}{}
		}
	}
	if len(seen) == 0 {
		return nil
	}
	order := []string{"oom", "unhealthy", "crash_loop", "exited_error", "dead"}
	badges := make([]string, 0, len(seen))
	for _, key := range order {
		if _, ok := seen[key]; ok {
			badges = append(badges, key)
		}
	}
	return badges
}

// DiagnoseApp aggregates runtime status, scrubbed container inspect, host port
// conflicts, and bounded redacted log tails for at most 2 anomalous services.
func (controller *Controller) DiagnoseApp(ctx context.Context, app App) AppDiagnosticsReport {
	report := AppDiagnosticsReport{
		AppID:      app.ID,
		AgentID:    app.AgentID,
		Healthy:    true,
		ObservedAt: controller.runtimeClock().UTC().Format(time.RFC3339),
		Findings:   []DiagnosticFinding{},
	}

	probe := controller.observeSingleAppRuntime(ctx, app, false)

	// 1. Fetch scrubbed container inspect on demand (degrades cleanly on legacy Agents).
	var containers []ScrubbedContainerInspect
	if controller.uiContainerInspect != nil {
		inspectCtx, cancel := context.WithTimeout(ctx, 8*time.Second)
		res, err := controller.uiContainerInspect.InspectServiceContainers(inspectCtx, app, "")
		cancel()
		if err != nil {
			report.Degraded = true
			report.DegradedReason = "inspect_unavailable"
		} else if !res.Supported {
			report.Degraded = true
			report.DegradedReason = res.UnsupportedReason
			if report.DegradedReason == "" {
				report.DegradedReason = "legacy_agent"
			}
		} else {
			containers = sanitizeScrubbedContainers(res.Containers)
		}
	} else {
		report.Degraded = true
		report.DegradedReason = "inspect_unavailable"
	}

	// 2. Check same-node host port conflicts.
	conflicts := controller.detectPortConflicts(ctx, app.AgentID, app.ID, app.Compose, app.Env)

	// 3. Build deterministic findings from verified signals only.
	findings := buildDiagnosticFindings(app, probe, containers, conflicts)
	if len(findings) == 0 {
		return report
	}

	sortDiagnosticFindings(findings)
	report.Healthy = false

	// 4. Attach bounded redacted log excerpts for at most 2 highest-severity anomalous services.
	logServices := make([]string, 0, maxDiagnosticLogServices)
	for _, f := range findings {
		svc := strings.TrimSpace(f.Service)
		if svc == "" || slices.Contains(logServices, svc) {
			continue
		}
		logServices = append(logServices, svc)
		if len(logServices) >= maxDiagnosticLogServices {
			break
		}
	}
	if len(logServices) > 0 {
		excerpts := make(map[string]string, len(logServices))
		for _, svc := range logServices {
			excerpt := controller.fetchDiagnosticLogExcerpt(ctx, app, svc)
			if excerpt != "" {
				excerpts[svc] = excerpt
			}
		}
		attached := map[string]bool{}
		for i := range findings {
			svc := strings.TrimSpace(findings[i].Service)
			if svc == "" || attached[svc] {
				continue
			}
			if excerpt, ok := excerpts[svc]; ok && excerpt != "" {
				findings[i].LogExcerpt = excerpt
				attached[svc] = true
			}
		}
	}

	report.Findings = findings
	return report
}

func (controller *Controller) fetchDiagnosticLogExcerpt(ctx context.Context, app App, service string) string {
	logCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if controller.uiLogOptions != nil {
		res, err := controller.uiLogOptions.ReadLogsWithOptions(logCtx, app, LogReadOptions{
			Service: service,
			Tail:    diagnosticLogTailLines,
		})
		if err == nil && strings.TrimSpace(res.Logs) != "" {
			return sanitizeBoundedLogTail(res.Logs, maxDiagnosticLogExcerptBytes)
		}
	}
	if controller.uiLogs != nil {
		snap, err := readServiceLogSnapshot(logCtx, app, service, controller.uiLogs, controller.uiAuditor)
		if err == nil && strings.TrimSpace(snap.Logs) != "" {
			return sanitizeBoundedLogTail(snap.Logs, maxDiagnosticLogExcerptBytes)
		}
	}
	return ""
}

func resolveContainerServiceName(app App, container ScrubbedContainerInspect) string {
	if svc := strings.TrimSpace(container.Labels["com.docker.compose.service"]); svc != "" {
		return svc
	}
	name := strings.TrimPrefix(strings.TrimSpace(container.Name), "/")
	declared := appServiceNames(app)
	for _, svc := range declared {
		if name == svc || strings.HasPrefix(name, app.ID+"-"+svc+"-") || strings.HasPrefix(name, app.ID+"_"+svc+"_") || strings.HasSuffix(name, "-"+svc+"-1") {
			return svc
		}
	}
	if len(declared) == 1 {
		return declared[0]
	}
	return name
}

func isPortConflictErrorText(text string) bool {
	lower := strings.ToLower(text)
	return strings.Contains(lower, "address already in use") ||
		strings.Contains(lower, "port is already allocated") ||
		strings.Contains(lower, "failed to bind host port")
}

func buildDiagnosticFindings(app App, probe appRuntimeProbeResult, containers []ScrubbedContainerInspect, conflicts []portConflictView) []DiagnosticFinding {
	var findings []DiagnosticFinding
	inspectedByService := map[string]ScrubbedContainerInspect{}
	for _, c := range containers {
		svc := resolveContainerServiceName(app, c)
		if svc == "" {
			continue
		}
		if prev, exists := inspectedByService[svc]; !exists || containerAnomalyWeight(c) > containerAnomalyWeight(prev) {
			inspectedByService[svc] = c
		}
	}

	// Host port conflicts detected against peer apps / unmanaged containers.
	for _, conflict := range conflicts {
		if !conflict.Running {
			continue
		}
		evidence := fmt.Sprintf("宿主机端口 %d 已被 %s 占用", conflict.Port, conflict.AppID)
		findings = append(findings, DiagnosticFinding{
			Code:     DiagnosticCodePortConflict,
			Severity: DiagnosticSeverityCritical,
			Title:    fmt.Sprintf("宿主机端口 %d 冲突", conflict.Port),
			Reason:   fmt.Sprintf("宿主机端口 %d 正被 %s 使用，导致容器无法绑定端口。", conflict.Port, conflict.AppID),
			Params: map[string]any{
				"port":         conflict.Port,
				"conflict_app": conflict.AppID,
				"unmanaged":    conflict.Unmanaged,
			},
			Evidence: []string{evidence},
			Actions: []DiagnosticAction{
				{Kind: "quick_config"},
				{Kind: "rollback"},
			},
		})
	}

	// Build unified set of services observed from inspect + runtime probe.
	runtimeByService := map[string]ServiceRuntimeStatus{}
	if probe.OK {
		for _, svc := range probe.Observation.Services {
			name := strings.TrimSpace(svc.Service)
			if name != "" {
				runtimeByService[name] = svc
			}
		}
	}

	serviceSet := map[string]struct{}{}
	for svc := range inspectedByService {
		serviceSet[svc] = struct{}{}
	}
	for svc := range runtimeByService {
		serviceSet[svc] = struct{}{}
	}
	services := make([]string, 0, len(serviceSet))
	for svc := range serviceSet {
		services = append(services, svc)
	}
	sort.Strings(services)

	for _, svc := range services {
		c, hasInspect := inspectedByService[svc]
		rt, hasRuntime := runtimeByService[svc]

		state := strings.ToLower(strings.TrimSpace(c.State))
		if state == "" && hasRuntime {
			state = strings.ToLower(strings.TrimSpace(rt.State))
		}
		health := strings.ToLower(strings.TrimSpace(c.Health))
		if health == "" && hasRuntime {
			health = strings.ToLower(strings.TrimSpace(rt.Health))
		}
		exitCode := c.ExitCode
		if !hasInspect && hasRuntime {
			exitCode = rt.ExitCode
		}
		stateError := sanitizeBoundedText(c.StateError, maxDiagnosticEvidenceRunes)
		statusLower := strings.ToLower(strings.TrimSpace(rt.Status))

		// Rule 1: OOMKilled / Exit 137
		isOOM := (hasInspect && c.OOMKilled) || exitCode == 137 || strings.Contains(statusLower, "oom")
		if isOOM {
			ev := []string{fmt.Sprintf("OOMKilled=%v, ExitCode=%d", c.OOMKilled || exitCode == 137, exitCode)}
			if c.MemoryLimit > 0 {
				ev = append(ev, fmt.Sprintf("当前内存限额：%s", formatByteSizeHuman(c.MemoryLimit)))
			}
			findings = append(findings, DiagnosticFinding{
				Code:     DiagnosticCodeOOMKilled,
				Severity: DiagnosticSeverityCritical,
				Service:  svc,
				Title:    fmt.Sprintf("服务 %s 发生内存溢出（OOMKilled）", svc),
				Reason:   fmt.Sprintf("服务 %s 因内存超限被系统内核终止（Exit %d），建议提高内存限额或排查内存泄漏。", svc, exitCode),
				Params: map[string]any{
					"service":      svc,
					"exit_code":    exitCode,
					"memory_limit": c.MemoryLimit,
				},
				Evidence: ev,
				Actions: []DiagnosticAction{
					{Kind: "quick_config", Service: svc},
					{Kind: "logs", Service: svc},
					{Kind: "inspect", Service: svc},
				},
			})
		}

		// Rule 2: Daemon StateError (port bind error vs general start/mount error)
		if stateError != "" {
			if isPortConflictErrorText(stateError) {
				findings = append(findings, DiagnosticFinding{
					Code:     DiagnosticCodePortConflict,
					Severity: DiagnosticSeverityCritical,
					Service:  svc,
					Title:    fmt.Sprintf("服务 %s 启动端口被占用", svc),
					Reason:   fmt.Sprintf("Docker 引擎启动服务 %s 时端口绑定失败：%s", svc, stateError),
					Params: map[string]any{
						"service":     svc,
						"state_error": stateError,
					},
					Evidence: []string{stateError},
					Actions: []DiagnosticAction{
						{Kind: "quick_config", Service: svc},
						{Kind: "inspect", Service: svc},
					},
				})
			} else {
				findings = append(findings, DiagnosticFinding{
					Code:     DiagnosticCodeDaemonStartError,
					Severity: DiagnosticSeverityCritical,
					Service:  svc,
					Title:    fmt.Sprintf("服务 %s 启动失败", svc),
					Reason:   fmt.Sprintf("容器运行时返回启动错误：%s", stateError),
					Params: map[string]any{
						"service":     svc,
						"state_error": stateError,
					},
					Evidence: []string{stateError},
					Actions: []DiagnosticAction{
						{Kind: "inspect", Service: svc},
						{Kind: "logs", Service: svc},
						{Kind: "rollback", Service: svc},
					},
				})
			}
		}

		// Rule 3: Healthcheck unhealthy
		if health == RuntimeStateUnhealthy || state == RuntimeStateUnhealthy {
			sev := DiagnosticSeverityWarning
			if c.HealthFailingStreak >= 3 {
				sev = DiagnosticSeverityCritical
			}
			var ev []string
			lastOutput := ""
			if len(c.HealthLog) > 0 {
				latest := c.HealthLog[len(c.HealthLog)-1]
				lastOutput = sanitizeBoundedText(latest.Output, maxDiagnosticEvidenceRunes)
				if lastOutput != "" {
					ev = append(ev, fmt.Sprintf("最近健康检查 (exit %d): %s", latest.ExitCode, lastOutput))
				}
			}
			if c.HealthFailingStreak > 0 {
				ev = append(ev, fmt.Sprintf("连续失败次数：%d", c.HealthFailingStreak))
			}
			reason := fmt.Sprintf("服务 %s 健康检查未通过", svc)
			if c.HealthFailingStreak > 0 {
				reason = fmt.Sprintf("服务 %s 健康检查已连续失败 %d 次", svc, c.HealthFailingStreak)
			}
			if lastOutput != "" {
				reason += "：" + lastOutput
			}
			findings = append(findings, DiagnosticFinding{
				Code:     DiagnosticCodeUnhealthy,
				Severity: sev,
				Service:  svc,
				Title:    fmt.Sprintf("服务 %s 健康检查异常", svc),
				Reason:   reason,
				Params: map[string]any{
					"service":        svc,
					"failing_streak": c.HealthFailingStreak,
					"last_output":    lastOutput,
				},
				Evidence: ev,
				Actions: []DiagnosticAction{
					{Kind: "logs", Service: svc},
					{Kind: "inspect", Service: svc},
					{Kind: "restart", Service: svc},
				},
			})
		}

		// Rule 4: Crash loop / high restart count
		if state == RuntimeStateRestarting || (hasInspect && c.RestartCount >= 3 && state != RuntimeStateRunning) || (hasInspect && c.RestartCount >= 5) {
			sev := DiagnosticSeverityWarning
			if state == RuntimeStateRestarting || c.RestartCount >= 5 {
				sev = DiagnosticSeverityCritical
			}
			ev := []string{fmt.Sprintf("当前状态：%s，累计重启 %d 次", state, c.RestartCount)}
			findings = append(findings, DiagnosticFinding{
				Code:     DiagnosticCodeCrashLoop,
				Severity: sev,
				Service:  svc,
				Title:    fmt.Sprintf("服务 %s 处于频繁重启循环", svc),
				Reason:   fmt.Sprintf("服务 %s 频繁异常退出并重启（已重启 %d 次），请检查应用日志或配置参数。", svc, c.RestartCount),
				Params: map[string]any{
					"service":       svc,
					"restart_count": c.RestartCount,
					"state":         state,
				},
				Evidence: ev,
				Actions: []DiagnosticAction{
					{Kind: "logs", Service: svc},
					{Kind: "rollback", Service: svc},
					{Kind: "quick_config", Service: svc},
				},
			})
		}

		// Rule 5: Command not found / permission denied (126 / 127)
		if (state == RuntimeStateExited || state == RuntimeStateDead || state == RuntimeStateRestarting) && (exitCode == 126 || exitCode == 127) {
			reason := fmt.Sprintf("服务 %s 启动命令未找到（Exit 127），请核对 entrypoint/command 或镜像完整性。", svc)
			if exitCode == 126 {
				reason = fmt.Sprintf("服务 %s 启动命令无执行权限或不可执行（Exit 126）。", svc)
			}
			findings = append(findings, DiagnosticFinding{
				Code:     DiagnosticCodeCommandNotFound,
				Severity: DiagnosticSeverityCritical,
				Service:  svc,
				Title:    fmt.Sprintf("服务 %s 启动命令异常（Exit %d）", svc, exitCode),
				Reason:   reason,
				Params: map[string]any{
					"service":   svc,
					"exit_code": exitCode,
				},
				Evidence: []string{fmt.Sprintf("ExitCode=%d", exitCode)},
				Actions: []DiagnosticAction{
					{Kind: "logs", Service: svc},
					{Kind: "inspect", Service: svc},
					{Kind: "rollback", Service: svc},
				},
			})
			continue
		}

		// Rule 6: Other non-zero exit codes when not already explained by OOM
		if !isOOM && (state == RuntimeStateExited || state == RuntimeStateDead) && exitCode != 0 {
			reason := describeExitCodeReason(svc, exitCode)
			sev := DiagnosticSeverityWarning
			if exitCode == 139 || state == RuntimeStateDead {
				sev = DiagnosticSeverityCritical
			}
			ev := []string{fmt.Sprintf("状态：%s，退出码：%d", state, exitCode)}
			if rt.Status != "" {
				ev = append(ev, sanitizeBoundedText(rt.Status, maxDiagnosticEvidenceRunes))
			}
			if len(ev) > maxDiagnosticEvidenceItems {
				ev = ev[:maxDiagnosticEvidenceItems]
			}
			findings = append(findings, DiagnosticFinding{
				Code:     DiagnosticCodeExitedError,
				Severity: sev,
				Service:  svc,
				Title:    fmt.Sprintf("服务 %s 异常退出（Exit %d）", svc, exitCode),
				Reason:   reason,
				Params: map[string]any{
					"service":   svc,
					"exit_code": exitCode,
					"state":     state,
				},
				Evidence: ev,
				Actions: []DiagnosticAction{
					{Kind: "logs", Service: svc},
					{Kind: "restart", Service: svc},
					{Kind: "recreate", Service: svc},
				},
			})
		}
	}

	return findings
}

func describeExitCodeReason(service string, exitCode int) string {
	switch exitCode {
	case 1:
		return fmt.Sprintf("服务 %s 进程报错退出（Exit 1），常见原因为配置参数或环境变量错误，建议优先查看末尾日志。", service)
	case 2:
		return fmt.Sprintf("服务 %s 命令行参数或配置语法错误（Exit 2），请检查 Compose 启动参数。", service)
	case 139:
		return fmt.Sprintf("服务 %s 发生段错误（SIGSEGV / Exit 139），可能与镜像架构不兼容或底层崩溃有关。", service)
	case 143:
		return fmt.Sprintf("服务 %s 收到 SIGTERM（Exit 143）并退出，请确认是否为依赖服务中断或主动优雅停机。", service)
	default:
		return fmt.Sprintf("服务 %s 以非零退出码 %d 终止，建议查看末尾错误日志定位根因。", service, exitCode)
	}
}

func containerAnomalyWeight(c ScrubbedContainerInspect) int {
	score := 0
	if c.OOMKilled || c.ExitCode == 137 {
		score += 100
	}
	if strings.TrimSpace(c.StateError) != "" {
		score += 90
	}
	if strings.EqualFold(c.Health, RuntimeStateUnhealthy) {
		score += 80
	}
	if strings.EqualFold(c.State, RuntimeStateRestarting) {
		score += 70
	}
	if c.ExitCode != 0 {
		score += 50
	}
	if c.RestartCount > 0 {
		score += min(c.RestartCount, 20)
	}
	return score
}

func diagnosticSeverityRank(severity string) int {
	switch severity {
	case DiagnosticSeverityCritical:
		return 3
	case DiagnosticSeverityWarning:
		return 2
	case DiagnosticSeverityInfo:
		return 1
	default:
		return 0
	}
}

func sortDiagnosticFindings(findings []DiagnosticFinding) {
	sort.SliceStable(findings, func(i, j int) bool {
		ri := diagnosticSeverityRank(findings[i].Severity)
		rj := diagnosticSeverityRank(findings[j].Severity)
		if ri != rj {
			return ri > rj
		}
		if findings[i].Service != findings[j].Service {
			return findings[i].Service < findings[j].Service
		}
		return findings[i].Code < findings[j].Code
	})
}

func (controller *Controller) serveAppDiagnostics(writer http.ResponseWriter, request *http.Request, app App) {
	if request.Method != http.MethodGet && request.Method != http.MethodHead {
		writer.Header().Set("Allow", "GET, HEAD")
		writeAppJSON(writer, http.StatusMethodNotAllowed, appAPIResponse{Error: "method not allowed"})
		return
	}
	report := controller.DiagnoseApp(request.Context(), app)
	writeAppJSON(writer, http.StatusOK, appAPIResponse{
		Diagnostics: &report,
	})
}
