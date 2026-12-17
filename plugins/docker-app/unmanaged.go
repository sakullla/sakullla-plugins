package dockerapp

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"go.yaml.in/yaml/v4"
)

const (
	UnmanagedGroupKindCompose    = "compose"
	UnmanagedGroupKindStandalone = "standalone"
)

type UnmanagedPublishedPort struct {
	HostIP        string `json:"host_ip,omitempty"`
	HostPort      uint16 `json:"host_port,omitempty"`
	ContainerPort string `json:"container_port,omitempty"`
	Protocol      string `json:"protocol,omitempty"`
	Raw           string `json:"raw,omitempty"`
}

type UnmanagedContainerSummary struct {
	ID             string                   `json:"id"`
	ShortID        string                   `json:"short_id"`
	Name           string                   `json:"name"`
	Image          string                   `json:"image"`
	State          string                   `json:"state"`
	Status         string                   `json:"status,omitempty"`
	Health         string                   `json:"health,omitempty"`
	ComposeProject string                   `json:"compose_project,omitempty"`
	ComposeService string                   `json:"compose_service,omitempty"`
	Ports          []UnmanagedPublishedPort `json:"ports,omitempty"`
	Networks       []string                 `json:"networks,omitempty"`
	Mounts         []string                 `json:"mounts,omitempty"`
	CreatedAt      string                   `json:"created_at,omitempty"`
}

type UnmanagedGroup struct {
	Key            string                      `json:"key"`
	Kind           string                      `json:"kind"`
	Name           string                      `json:"name"`
	SuggestedAppID string                      `json:"suggested_app_id"`
	Containers     []UnmanagedContainerSummary `json:"containers"`
	RunningCount   int                         `json:"running_count"`
	TotalCount     int                         `json:"total_count"`
	PublishedPorts []uint16                    `json:"published_ports,omitempty"`
	Images         []string                    `json:"images,omitempty"`
	Networks       []string                    `json:"networks,omitempty"`
}

type UnmanagedDiscoveryResult struct {
	AgentID           string           `json:"agent_id"`
	Supported         bool             `json:"supported"`
	UnsupportedReason string           `json:"unsupported_reason,omitempty"`
	ObservedAt        string           `json:"observed_at,omitempty"`
	Stale             bool             `json:"stale,omitempty"`
	Refreshing        bool             `json:"refreshing,omitempty"`
	Groups            []UnmanagedGroup `json:"groups"`
	OccupiedPorts     []uint16         `json:"occupied_ports,omitempty"`
}

func cloneUnmanagedDiscoveryResult(src UnmanagedDiscoveryResult) UnmanagedDiscoveryResult {
	out := src
	out.OccupiedPorts = slices.Clone(src.OccupiedPorts)
	if src.Groups != nil {
		out.Groups = make([]UnmanagedGroup, len(src.Groups))
		for i, g := range src.Groups {
			cg := g
			cg.PublishedPorts = slices.Clone(g.PublishedPorts)
			cg.Images = slices.Clone(g.Images)
			cg.Networks = slices.Clone(g.Networks)
			if len(g.Containers) > 0 {
				cg.Containers = make([]UnmanagedContainerSummary, len(g.Containers))
				for j, c := range g.Containers {
					cc := c
					cc.Ports = slices.Clone(c.Ports)
					cc.Networks = slices.Clone(c.Networks)
					cc.Mounts = slices.Clone(c.Mounts)
					cg.Containers[j] = cc
				}
			}
			out.Groups[i] = cg
		}
	}
	return out
}

type UnmanagedDraftResult struct {
	Supported         bool     `json:"supported"`
	UnsupportedReason string   `json:"unsupported_reason,omitempty"`
	SuggestedAppID    string   `json:"suggested_app_id"`
	Compose           string   `json:"compose"`
	Env               string   `json:"env"`
	EnvKeys           []string `json:"env_keys,omitempty"`
	SensitiveEnvKeys  []string `json:"sensitive_env_keys,omitempty"`
	ContainerIDs      []string `json:"container_ids"`
	PublishedPorts    []uint16 `json:"published_ports,omitempty"`
	PortConflicts     []uint16 `json:"port_conflicts,omitempty"`
	Warnings          []string `json:"warnings,omitempty"`
}

type ContainerStopResult struct {
	Accepted          bool     `json:"accepted"`
	Supported         bool     `json:"supported"`
	Stopped           []string `json:"stopped,omitempty"`
	Failed            []string `json:"failed,omitempty"`
	UnsupportedReason string   `json:"unsupported_reason,omitempty"`
}

type UnmanagedContainerHandle interface {
	DiscoverUnmanagedContainers(ctx context.Context, agentID string, managedAppIDs []string) (UnmanagedDiscoveryResult, error)
	StopContainers(ctx context.Context, agentID string, containerIDs []string) (ContainerStopResult, error)
}

func validHexContainerID(value string) bool {
	if len(value) < 12 || len(value) > 64 {
		return false
	}
	for i := 0; i < len(value); i++ {
		c := value[i]
		if (c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F') {
			continue
		}
		return false
	}
	return true
}

// callComposeUnmanagedDiscover runs on the Agent execution face using the cached
// `docker ps --all --format {{json .}}` output. It never reads external host
// compose files, .env files, or container environment values.
func (controller *Controller) callComposeUnmanagedDiscover(ctx context.Context, root string, request composeCallRequest) ([]byte, error) {
	if len(request.ManagedAppIDs) > MaxApps {
		return nil, fmt.Errorf("%w: managed app ids", ErrBoundExceeded)
	}
	managedProjectKeys := make(map[string]struct{}, len(request.ManagedAppIDs)*2)
	managedAppIDs := make(map[string]struct{}, len(request.ManagedAppIDs))
	for _, raw := range request.ManagedAppIDs {
		appID := strings.TrimSpace(raw)
		if appID == "" {
			continue
		}
		if !validID(appID) {
			return nil, errors.New("managed app id is invalid")
		}
		managedAppIDs[appID] = struct{}{}
		for _, key := range composeProjectMatchKeys(root, appID) {
			managedProjectKeys[key] = struct{}{}
			managedProjectKeys[strings.ToLower(key)] = struct{}{}
		}
	}

	containers, psOut, psErr := controller.listAgentDockerPSContainers(ctx)
	if psErr != nil {
		if ctx.Err() == nil && dockerCommandDisallowed(psOut, psErr) {
			return json.Marshal(UnmanagedDiscoveryResult{
				AgentID:           strings.TrimSpace(request.AgentID),
				Supported:         false,
				UnsupportedReason: "legacy_agent_proxy",
				Groups:            []UnmanagedGroup{},
			})
		}
		return nil, composeCallFailure("unmanaged-discover", psOut, psErr)
	}

	result := buildUnmanagedDiscoveryResult(strings.TrimSpace(request.AgentID), containers, managedAppIDs, managedProjectKeys)
	result.ObservedAt = controller.runtimeClock().UTC().Format(time.RFC3339)
	return json.Marshal(result)
}

func buildUnmanagedDiscoveryResult(agentID string, containers []dockerPSContainer, managedAppIDs, managedProjectKeys map[string]struct{}) UnmanagedDiscoveryResult {
	composeGroups := map[string][]UnmanagedContainerSummary{}
	var standalone []UnmanagedContainerSummary
	occupiedPortSet := map[uint16]struct{}{}

	for _, c := range containers {
		labels := parseDockerPSLabels(c.Labels)
		if isManagedPSContainer(labels, managedAppIDs, managedProjectKeys) {
			continue
		}
		id := strings.TrimSpace(c.ID)
		shortID := id
		if len(shortID) > 12 {
			shortID = shortID[:12]
		}
		name := strings.TrimPrefix(strings.TrimSpace(c.Names), "/")
		state, health, _ := classifyContainerRuntime(c.State, firstNonEmptyString(c.Health, parseDockerPSHealth(c.Status)))
		ports := parseDockerPSPorts(c.Ports)
		if state == RuntimeStateRunning || state == RuntimeStateStarting || state == RuntimeStateUnhealthy || state == RuntimeStateRestarting {
			for _, p := range ports {
				if p.HostPort > 0 {
					occupiedPortSet[p.HostPort] = struct{}{}
				}
			}
		}
		summary := UnmanagedContainerSummary{
			ID:             id,
			ShortID:        shortID,
			Name:           name,
			Image:          strings.TrimSpace(c.Image),
			State:          state,
			Status:         sanitizeRuntimeStatusText(c.Status),
			Health:         health,
			ComposeProject: strings.TrimSpace(labels["com.docker.compose.project"]),
			ComposeService: strings.TrimSpace(labels["com.docker.compose.service"]),
			Ports:          ports,
			Networks:       splitCommaTrimmed(c.Networks),
			Mounts:         splitCommaTrimmed(c.Mounts),
			CreatedAt:      strings.TrimSpace(c.CreatedAt),
		}
		if summary.ComposeProject != "" {
			composeGroups[summary.ComposeProject] = append(composeGroups[summary.ComposeProject], summary)
		} else {
			standalone = append(standalone, summary)
		}
	}

	groups := make([]UnmanagedGroup, 0, len(composeGroups)+len(standalone))
	for project, members := range composeGroups {
		sort.Slice(members, func(i, j int) bool {
			if members[i].ComposeService != members[j].ComposeService {
				return members[i].ComposeService < members[j].ComposeService
			}
			return members[i].Name < members[j].Name
		})
		groups = append(groups, summarizeUnmanagedGroup("compose:"+project, UnmanagedGroupKindCompose, project, members))
	}
	for _, member := range standalone {
		display := member.Name
		if display == "" {
			display = member.ShortID
		}
		key := "container:" + firstNonEmptyString(member.ID, display)
		groups = append(groups, summarizeUnmanagedGroup(key, UnmanagedGroupKindStandalone, display, []UnmanagedContainerSummary{member}))
	}

	sort.Slice(groups, func(i, j int) bool {
		if groups[i].Kind != groups[j].Kind {
			return groups[i].Kind == UnmanagedGroupKindCompose
		}
		if groups[i].RunningCount != groups[j].RunningCount {
			return groups[i].RunningCount > groups[j].RunningCount
		}
		return strings.ToLower(groups[i].Name) < strings.ToLower(groups[j].Name)
	})

	occupiedPorts := make([]uint16, 0, len(occupiedPortSet))
	for port := range occupiedPortSet {
		occupiedPorts = append(occupiedPorts, port)
	}
	sort.Slice(occupiedPorts, func(i, j int) bool { return occupiedPorts[i] < occupiedPorts[j] })

	return UnmanagedDiscoveryResult{
		AgentID:       agentID,
		Supported:     true,
		Groups:        groups,
		OccupiedPorts: occupiedPorts,
	}
}

func isManagedPSContainer(labels map[string]string, managedAppIDs, managedProjectKeys map[string]struct{}) bool {
	if appID := strings.TrimSpace(labels[AppLabel]); appID != "" {
		if _, ok := managedAppIDs[appID]; ok {
			return true
		}
	}
	if project := strings.TrimSpace(labels["com.docker.compose.project"]); project != "" {
		if _, ok := managedProjectKeys[project]; ok {
			return true
		}
		if _, ok := managedProjectKeys[strings.ToLower(project)]; ok {
			return true
		}
		norm := normalizeComposeProjectName(project)
		if _, ok := managedProjectKeys[norm]; ok {
			return true
		}
	}
	if workDir := strings.TrimSpace(labels["com.docker.compose.project.working_dir"]); workDir != "" {
		base := filepath.Base(filepath.Clean(workDir))
		if _, ok := managedAppIDs[base]; ok {
			return true
		}
		if _, ok := managedProjectKeys[base]; ok {
			return true
		}
	}
	return false
}

func summarizeUnmanagedGroup(key, kind, name string, members []UnmanagedContainerSummary) UnmanagedGroup {
	running := 0
	portSet := map[uint16]struct{}{}
	imgSet := map[string]struct{}{}
	netSet := map[string]struct{}{}
	var images, networks []string

	for _, m := range members {
		if m.State == RuntimeStateRunning || m.State == RuntimeStateStarting || m.State == RuntimeStateUnhealthy {
			running++
		}
		for _, p := range m.Ports {
			if p.HostPort > 0 {
				portSet[p.HostPort] = struct{}{}
			}
		}
		if m.Image != "" {
			if _, seen := imgSet[m.Image]; !seen {
				imgSet[m.Image] = struct{}{}
				images = append(images, m.Image)
			}
		}
		for _, n := range m.Networks {
			if _, seen := netSet[n]; !seen {
				netSet[n] = struct{}{}
				networks = append(networks, n)
			}
		}
	}
	ports := make([]uint16, 0, len(portSet))
	for p := range portSet {
		ports = append(ports, p)
	}
	sort.Slice(ports, func(i, j int) bool { return ports[i] < ports[j] })
	sort.Strings(images)
	sort.Strings(networks)

	return UnmanagedGroup{
		Key:            key,
		Kind:           kind,
		Name:           name,
		SuggestedAppID: sanitizeSuggestedAppID(name),
		Containers:     members,
		RunningCount:   running,
		TotalCount:     len(members),
		PublishedPorts: ports,
		Images:         images,
		Networks:       networks,
	}
}

func parseDockerPSPorts(raw string) []UnmanagedPublishedPort {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil
	}
	var out []UnmanagedPublishedPort
	seen := map[string]struct{}{}
	for _, segment := range strings.Split(raw, ",") {
		entry := strings.TrimSpace(segment)
		if entry == "" {
			continue
		}
		if _, dup := seen[entry]; dup {
			continue
		}
		seen[entry] = struct{}{}
		parsed := UnmanagedPublishedPort{Raw: entry}
		hostPart, containerPart, hasArrow := strings.Cut(entry, "->")
		if !hasArrow {
			cPort, proto, hasProto := strings.Cut(entry, "/")
			parsed.ContainerPort = strings.TrimSpace(cPort)
			if hasProto {
				parsed.Protocol = strings.TrimSpace(proto)
			} else {
				parsed.Protocol = "tcp"
			}
			out = append(out, parsed)
			continue
		}
		cPort, proto, hasProto := strings.Cut(strings.TrimSpace(containerPart), "/")
		parsed.ContainerPort = strings.TrimSpace(cPort)
		if hasProto && strings.TrimSpace(proto) != "" {
			parsed.Protocol = strings.TrimSpace(proto)
		} else {
			parsed.Protocol = "tcp"
		}
		hostPart = strings.TrimSpace(hostPart)
		if lastColon := strings.LastIndex(hostPart, ":"); lastColon >= 0 {
			parsed.HostIP = strings.Trim(hostPart[:lastColon], "[]")
			portText := strings.TrimSpace(hostPart[lastColon+1:])
			// Handle port range like 8000-8005 by taking the start port.
			if dash := strings.IndexByte(portText, '-'); dash >= 0 {
				portText = portText[:dash]
			}
			if n, err := strconv.Atoi(portText); err == nil && n > 0 && n <= 65535 {
				parsed.HostPort = uint16(n)
			}
		}
		out = append(out, parsed)
	}
	return out
}

func splitCommaTrimmed(raw string) []string {
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	var items []string
	seen := map[string]struct{}{}
	for _, part := range strings.Split(raw, ",") {
		val := strings.TrimSpace(part)
		if val == "" {
			continue
		}
		if _, dup := seen[val]; dup {
			continue
		}
		seen[val] = struct{}{}
		items = append(items, val)
	}
	return items
}

func firstNonEmptyString(values ...string) string {
	for _, v := range values {
		if trimmed := strings.TrimSpace(v); trimmed != "" {
			return trimmed
		}
	}
	return ""
}

func sanitizeSuggestedAppID(raw string) string {
	raw = strings.ToLower(strings.TrimSpace(raw))
	var b strings.Builder
	prevDash := false
	for _, r := range raw {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
			prevDash = false
		} else if (r == '-' || r == '_' || r == '.' || r == ' ' || r == '/') && b.Len() > 0 && !prevDash {
			b.WriteByte('-')
			prevDash = true
		}
		if b.Len() >= 48 {
			break
		}
	}
	candidate := strings.Trim(b.String(), "-")
	if candidate == "" || !validID(candidate) {
		return "imported-app"
	}
	return candidate
}

func sanitizeComposeServiceName(raw string, fallbackIndex int) string {
	raw = strings.ToLower(strings.TrimSpace(raw))
	var b strings.Builder
	prevDash := false
	for _, r := range raw {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
			prevDash = false
		} else if (r == '-' || r == '_' || r == '.' || r == ' ' || r == '/') && b.Len() > 0 && !prevDash {
			b.WriteByte('-')
			prevDash = true
		}
		if b.Len() >= 48 {
			break
		}
	}
	candidate := strings.Trim(b.String(), "-")
	if candidate == "" || !validID(candidate) {
		return fmt.Sprintf("service-%d", fallbackIndex)
	}
	return candidate
}

// callComposeContainerStop stops explicitly confirmed unmanaged containers
// (12..64 hex container IDs only) prior to port cutover. It never runs rm/kill/exec.
func (controller *Controller) callComposeContainerStop(ctx context.Context, request composeCallRequest) ([]byte, error) {
	if len(request.ContainerIDs) == 0 {
		return nil, errors.New("container ids are required")
	}
	if len(request.ContainerIDs) > maxInspectTargets {
		return nil, fmt.Errorf("%w: container stop targets", ErrBoundExceeded)
	}
	targets := make([]string, 0, len(request.ContainerIDs))
	seen := map[string]struct{}{}
	for _, raw := range request.ContainerIDs {
		id := strings.TrimSpace(raw)
		if !validHexContainerID(id) {
			return nil, errors.New("container id is invalid")
		}
		if _, dup := seen[id]; dup {
			continue
		}
		seen[id] = struct{}{}
		targets = append(targets, id)
	}

	controller.invalidateAgentDockerPSCache()
	controller.invalidateAgentStatsCache()

	var stopped, failed []string
	for _, id := range targets {
		output, err := controller.runCommand(ctx, "", "docker", "container", "stop", id)
		if err != nil {
			if ctx.Err() == nil && dockerCommandDisallowed(output, err) {
				return json.Marshal(ContainerStopResult{
					Accepted:          false,
					Supported:         false,
					UnsupportedReason: "legacy_agent_proxy",
				})
			}
			failed = append(failed, id)
			continue
		}
		stopped = append(stopped, id)
	}
	return json.Marshal(ContainerStopResult{
		Accepted:  len(failed) == 0 && len(stopped) > 0,
		Supported: true,
		Stopped:   stopped,
		Failed:    failed,
	})
}

// ============================================================================
// Secret-free Compose + .env Draft Generation (R5)
// ============================================================================

type unmanagedDraftComposeDoc struct {
	Services map[string]unmanagedDraftService `yaml:"services"`
	Volumes  map[string]unmanagedExternalSpec `yaml:"volumes,omitempty"`
	Networks map[string]unmanagedExternalSpec `yaml:"networks,omitempty"`
}

type unmanagedExternalSpec struct {
	External bool `yaml:"external,omitempty"`
}

type unmanagedDraftService struct {
	Image       string      `yaml:"image"`
	Restart     string      `yaml:"restart,omitempty"`
	Privileged  bool        `yaml:"privileged,omitempty"`
	User        string      `yaml:"user,omitempty"`
	WorkingDir  string      `yaml:"working_dir,omitempty"`
	NetworkMode string      `yaml:"network_mode,omitempty"`
	Entrypoint  []string    `yaml:"entrypoint,omitempty"`
	Command     []string    `yaml:"command,omitempty"`
	Ports       []yaml.Node `yaml:"ports,omitempty"`
	Environment []string    `yaml:"environment,omitempty"`
	Volumes     []string    `yaml:"volumes,omitempty"`
	CapAdd      []string    `yaml:"cap_add,omitempty"`
	Networks    []string    `yaml:"networks,omitempty"`
}

// BuildUnmanagedComposeDraft constructs an editable compose.yaml and a strictly
// secret-free .env placeholder template from scrubbed container inspect records.
// Plaintext environment values are never present in the input or output.
func BuildUnmanagedComposeDraft(containers []ScrubbedContainerInspect, projectName string, managedApps []App, discoveredGroups []UnmanagedGroup) (UnmanagedDraftResult, error) {
	scrubbed := sanitizeScrubbedContainers(containers)
	if len(scrubbed) == 0 {
		return UnmanagedDraftResult{}, errors.New("at least one container is required to build a compose draft")
	}

	doc := unmanagedDraftComposeDoc{
		Services: make(map[string]unmanagedDraftService, len(scrubbed)),
	}
	externalVolumes := map[string]unmanagedExternalSpec{}
	externalNetworks := map[string]unmanagedExternalSpec{}

	usedServiceNames := map[string]struct{}{}
	allEnvKeySet := map[string]struct{}{}
	publishedPortSet := map[uint16]struct{}{}
	targetContainerIDs := make([]string, 0, len(scrubbed))
	warningSet := map[string]struct{}{}
	var warnings []string
	addWarning := func(msg string) {
		if msg == "" {
			return
		}
		if _, dup := warningSet[msg]; dup {
			return
		}
		warningSet[msg] = struct{}{}
		warnings = append(warnings, msg)
	}

	suggestedSource := strings.TrimSpace(projectName)
	for idx, c := range scrubbed {
		if c.ID != "" {
			targetContainerIDs = append(targetContainerIDs, c.ID)
		}
		if suggestedSource == "" {
			if proj := strings.TrimSpace(c.Labels["com.docker.compose.project"]); proj != "" {
				suggestedSource = proj
			} else if c.Name != "" {
				suggestedSource = c.Name
			}
		}

		rawSvc := strings.TrimSpace(c.Labels["com.docker.compose.service"])
		if rawSvc == "" {
			rawSvc = c.Name
		}
		svcName := sanitizeComposeServiceName(rawSvc, idx+1)
		baseName := svcName
		for suffix := 2; ; suffix++ {
			if _, exists := usedServiceNames[svcName]; !exists {
				break
			}
			svcName = fmt.Sprintf("%s-%d", baseName, suffix)
		}
		usedServiceNames[svcName] = struct{}{}

		image := strings.TrimSpace(c.Image)
		if image == "" {
			image = "replace-me:latest"
			addWarning("部分容器未提供可读镜像名称，请在 compose.yaml 中补全 image 字段")
		}
		svc := unmanagedDraftService{
			Image:      image,
			User:       strings.TrimSpace(c.User),
			WorkingDir: strings.TrimSpace(c.WorkingDir),
			Entrypoint: slices.Clone(c.Entrypoint),
			Command:    slices.Clone(c.Cmd),
		}
		if rp := strings.TrimSpace(c.RestartPolicy); rp != "" && rp != "no" {
			svc.Restart = rp
		}
		if c.Privileged {
			svc.Privileged = true
			addWarning("草案包含特权模式（privileged: true），提交部署前需通过高风险确认")
		}
		if len(c.CapAdd) > 0 {
			svc.CapAdd = slices.Clone(c.CapAdd)
			addWarning("草案包含 Linux Capabilities（cap_add），提交部署前需通过高风险确认")
		}

		// Network mode & custom external networks.
		netMode := strings.TrimSpace(c.NetworkMode)
		if netMode == "host" || netMode == "none" {
			svc.NetworkMode = netMode
			if netMode == "host" {
				addWarning("草案使用 host 网络模式，提交部署前需通过高风险确认")
			}
		} else {
			for _, n := range c.Networks {
				netName := strings.TrimSpace(n.Name)
				if netName == "" || isBuiltinDockerNetwork(netName) {
					continue
				}
				svc.Networks = append(svc.Networks, netName)
				externalNetworks[netName] = unmanagedExternalSpec{External: true}
			}
			slices.Sort(svc.Networks)
		}

		// Ports.
		seenPorts := map[string]struct{}{}
		for _, p := range c.Ports {
			hostPortStr := strings.TrimSpace(p.HostPort)
			cPortStr := strings.TrimSpace(p.ContainerPort)
			if hostPortStr == "" || cPortStr == "" {
				continue
			}
			if portNum, err := strconv.Atoi(hostPortStr); err == nil && portNum > 0 && portNum <= 65535 {
				publishedPortSet[uint16(portNum)] = struct{}{}
			}
			spec := formatDraftPortSpec(p.HostIP, hostPortStr, cPortStr, p.Protocol)
			if _, dup := seenPorts[spec]; dup {
				continue
			}
			seenPorts[spec] = struct{}{}
			svc.Ports = append(svc.Ports, quotedYAMLStringNode(spec))
		}

		// Mounts (named volumes vs host bind mounts).
		for _, m := range c.Mounts {
			dest := strings.TrimSpace(m.Destination)
			if dest == "" {
				continue
			}
			suffix := ""
			if !m.RW {
				suffix = ":ro"
			}
			switch strings.ToLower(strings.TrimSpace(m.Type)) {
			case "volume":
				volName := strings.TrimSpace(m.Name)
				if volName == "" {
					continue
				}
				svc.Volumes = append(svc.Volumes, volName+":"+dest+suffix)
				externalVolumes[volName] = unmanagedExternalSpec{External: true}
			case "bind":
				src := strings.TrimSpace(m.Source)
				if src == "" {
					continue
				}
				svc.Volumes = append(svc.Volumes, src+":"+dest+suffix)
				addWarning("草案包含宿主机路径绑定挂载（bind mount），提交部署前需通过高风险确认")
			}
		}

		// Secret-free environment variable placeholders ONLY.
		for _, key := range c.EnvKeys {
			if shouldSkipBoilerplateEnvKey(key) || !validComposeVariableName(key) {
				continue
			}
			svc.Environment = append(svc.Environment, key+"=${"+key+"}")
			allEnvKeySet[key] = struct{}{}
		}
		slices.Sort(svc.Environment)

		doc.Services[svcName] = svc
	}

	if len(externalVolumes) > 0 {
		doc.Volumes = externalVolumes
	}
	if len(externalNetworks) > 0 {
		doc.Networks = externalNetworks
	}

	var yamlBuf bytes.Buffer
	encoder := yaml.NewEncoder(&yamlBuf)
	encoder.SetIndent(2)
	if err := encoder.Encode(doc); err != nil {
		return UnmanagedDraftResult{}, err
	}
	if err := encoder.Close(); err != nil {
		return UnmanagedDraftResult{}, err
	}

	envKeys := make([]string, 0, len(allEnvKeySet))
	for k := range allEnvKeySet {
		envKeys = append(envKeys, k)
	}
	slices.Sort(envKeys)
	sensitiveKeys := sensitiveEnvironmentNames(envKeys)

	var envBuilder strings.Builder
	if len(envKeys) > 0 {
		envBuilder.WriteString("# Imported placeholder variables (no plaintext secrets were read from host)\n")
		for _, k := range envKeys {
			envBuilder.WriteString(k)
			envBuilder.WriteString("=\n")
		}
		addWarning("环境变量值已留空（未读取容器明文密钥），部署前请在 .env 中补齐所需配置")
	}

	publishedPorts := make([]uint16, 0, len(publishedPortSet))
	for p := range publishedPortSet {
		publishedPorts = append(publishedPorts, p)
	}
	sort.Slice(publishedPorts, func(i, j int) bool { return publishedPorts[i] < publishedPorts[j] })

	portConflicts := detectDraftPortConflicts(publishedPorts, scrubbed, managedApps, discoveredGroups)
	if len(portConflicts) > 0 {
		addWarning("检测到宿主机端口冲突：部署前请先停止原外部容器或修改端口映射")
	}

	return UnmanagedDraftResult{
		Supported:        true,
		SuggestedAppID:   sanitizeSuggestedAppID(suggestedSource),
		Compose:          yamlBuf.String(),
		Env:              envBuilder.String(),
		EnvKeys:          envKeys,
		SensitiveEnvKeys: sensitiveKeys,
		ContainerIDs:     targetContainerIDs,
		PublishedPorts:   publishedPorts,
		PortConflicts:    portConflicts,
		Warnings:         warnings,
	}, nil
}

func isBuiltinDockerNetwork(name string) bool {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "bridge", "host", "none", "default":
		return true
	default:
		return false
	}
}

func shouldSkipBoilerplateEnvKey(key string) bool {
	switch strings.TrimSpace(key) {
	case "PATH", "HOME", "HOSTNAME":
		return true
	default:
		return false
	}
}

func formatDraftPortSpec(hostIP, hostPort, containerPort, protocol string) string {
	hostIP = strings.TrimSpace(hostIP)
	proto := strings.ToLower(strings.TrimSpace(protocol))
	target := containerPort
	if proto != "" && proto != "tcp" {
		target += "/" + proto
	}
	if hostIP != "" && hostIP != "0.0.0.0" && hostIP != "::" {
		return hostIP + ":" + hostPort + ":" + target
	}
	return hostPort + ":" + target
}

func quotedYAMLStringNode(value string) yaml.Node {
	return yaml.Node{
		Kind:  yaml.ScalarNode,
		Tag:   "!!str",
		Style: yaml.DoubleQuotedStyle,
		Value: value,
	}
}

func isActiveContainerState(state string) bool {
	switch strings.ToLower(strings.TrimSpace(state)) {
	case RuntimeStateRunning, RuntimeStateStarting, RuntimeStateUnhealthy, RuntimeStateRestarting:
		return true
	default:
		return false
	}
}

func detectDraftPortConflicts(draftPorts []uint16, targetContainers []ScrubbedContainerInspect, managedApps []App, discoveredGroups []UnmanagedGroup) []uint16 {
	if len(draftPorts) == 0 {
		return nil
	}
	occupied := map[uint16]struct{}{}
	// Running target containers themselves occupy those ports until stopped.
	for _, c := range targetContainers {
		state := strings.ToLower(strings.TrimSpace(c.State))
		if state == "" || isActiveContainerState(state) {
			for _, p := range c.Ports {
				if n, err := strconv.Atoi(strings.TrimSpace(p.HostPort)); err == nil && n > 0 && n <= 65535 {
					occupied[uint16(n)] = struct{}{}
				}
			}
		}
	}
	for _, app := range managedApps {
		for _, port := range composePublishedPorts(app.Compose) {
			occupied[port] = struct{}{}
		}
	}
	for _, group := range discoveredGroups {
		if len(group.Containers) > 0 {
			for _, c := range group.Containers {
				if !isActiveContainerState(c.State) {
					continue
				}
				for _, p := range c.Ports {
					if p.HostPort > 0 {
						occupied[p.HostPort] = struct{}{}
					}
				}
			}
			continue
		}
		if group.RunningCount > 0 {
			for _, port := range group.PublishedPorts {
				occupied[port] = struct{}{}
			}
		}
	}
	var conflicts []uint16
	for _, port := range draftPorts {
		if _, busy := occupied[port]; busy {
			conflicts = append(conflicts, port)
		}
	}
	return conflicts
}

// ============================================================================
// Control-plane SWR cache & orchestration helpers for Unmanaged Discovery
// ============================================================================

// ObserveUnmanagedContainersCached discovers unmanaged containers on agentID
// using a 45s SWR / 15s failure cache with singleflight deduplication and
// bounded transient retry.
func (controller *Controller) ObserveUnmanagedContainersCached(ctx context.Context, handle UnmanagedContainerHandle, agentID string, managedAppIDs []string, forceRefresh bool) (UnmanagedDiscoveryResult, error) {
	if !validAgentID(agentID) {
		return UnmanagedDiscoveryResult{}, ErrAgentOffline
	}
	if handle == nil {
		return UnmanagedDiscoveryResult{}, ErrTypedHandlesUnavailable
	}
	aux := controller.auxCaches()
	idsCopy := append([]string(nil), managedAppIDs...)
	res, err := aux.unmanagedCache.Get(ctx, agentID, forceRefresh, func(fetchCtx context.Context) (UnmanagedDiscoveryResult, error) {
		return handle.DiscoverUnmanagedContainers(fetchCtx, agentID, idsCopy)
	})
	if err != nil {
		return UnmanagedDiscoveryResult{}, err
	}
	snap := res.Value
	snap.AgentID = agentID
	if !res.ObservedAt.IsZero() {
		snap.ObservedAt = res.ObservedAt.UTC().Format(time.RFC3339)
	}
	snap.Stale = res.Stale
	snap.Refreshing = res.Refreshing
	if snap.Groups == nil {
		snap.Groups = []UnmanagedGroup{}
	}
	if len(managedAppIDs) > 0 && len(snap.Groups) > 0 {
		managedSet := make(map[string]struct{}, len(managedAppIDs)*2)
		for _, raw := range managedAppIDs {
			id := strings.TrimSpace(raw)
			if id == "" {
				continue
			}
			managedSet[id] = struct{}{}
			managedSet[strings.ToLower(id)] = struct{}{}
			managedSet[normalizeComposeProjectName(id)] = struct{}{}
		}
		filtered := make([]UnmanagedGroup, 0, len(snap.Groups))
		for _, group := range snap.Groups {
			if group.Kind == UnmanagedGroupKindCompose {
				if _, adopted := managedSet[group.Name]; adopted {
					continue
				}
				if _, adopted := managedSet[strings.ToLower(group.Name)]; adopted {
					continue
				}
				if _, adopted := managedSet[normalizeComposeProjectName(group.Name)]; adopted {
					continue
				}
			}
			filtered = append(filtered, group)
		}
		snap.Groups = filtered
	}
	return snap, nil
}

// BuildUnmanagedDraftFromAgent inspects target container IDs via host-mediated
// container inspect-safe and returns a secret-free editable Compose + .env draft.
func (controller *Controller) BuildUnmanagedDraftFromAgent(ctx context.Context, inspector ContainerInspector, agentID string, containerIDs []string, projectName string, managedApps []App, discoveredGroups []UnmanagedGroup) (UnmanagedDraftResult, error) {
	if !validAgentID(agentID) {
		return UnmanagedDraftResult{}, ErrAgentOffline
	}
	if inspector == nil {
		return UnmanagedDraftResult{}, ErrTypedHandlesUnavailable
	}
	inspected, err := inspector.InspectContainersByID(ctx, agentID, containerIDs)
	if err != nil {
		return UnmanagedDraftResult{}, err
	}
	if !inspected.Supported {
		return UnmanagedDraftResult{
			Supported:         false,
			UnsupportedReason: inspected.UnsupportedReason,
		}, nil
	}
	agentManagedApps := make([]App, 0, len(managedApps))
	for _, app := range managedApps {
		appAgentID := strings.TrimSpace(app.AgentID)
		if appAgentID != "" && appAgentID != agentID {
			continue
		}
		agentManagedApps = append(agentManagedApps, app)
	}
	return BuildUnmanagedComposeDraft(inspected.Containers, projectName, agentManagedApps, discoveredGroups)
}

// StopUnmanagedContainersAndInvalidate stops confirmed unmanaged containers on
// agentID and invalidates affected control-plane caches when any container stopped.
func (controller *Controller) StopUnmanagedContainersAndInvalidate(ctx context.Context, handle UnmanagedContainerHandle, agentID string, containerIDs []string) (ContainerStopResult, error) {
	if !validAgentID(agentID) {
		return ContainerStopResult{}, ErrAgentOffline
	}
	if handle == nil {
		return ContainerStopResult{}, ErrTypedHandlesUnavailable
	}
	res, err := handle.StopContainers(ctx, agentID, containerIDs)
	if err != nil {
		return ContainerStopResult{}, err
	}
	if len(res.Stopped) > 0 && controller != nil {
		controller.InvalidateUnmanagedCache(agentID)
		controller.InvalidateNodeStatsCache(agentID)
	}
	return res, nil
}
