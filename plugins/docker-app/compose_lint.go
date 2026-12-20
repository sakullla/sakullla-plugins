package dockerapp

import (
	"bytes"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"

	"go.yaml.in/yaml/v4"
)

const (
	LintSeverityHigh    = "high"
	LintSeverityWarning = "warning"
	LintSeverityInfo    = "info"

	LintCodePrivilegedMode       = "privileged_mode"
	LintCodeSensitiveHostMount   = "sensitive_host_mount"
	LintCodePlaintextSecretEnv   = "plaintext_secret_env"
	LintCodeMissingRestartPolicy = "missing_restart_policy"
	LintCodeMissingHealthcheck   = "missing_healthcheck"
	LintCodeFloatingImageTag     = "floating_image_tag"
	LintCodeMissingMemoryLimit   = "missing_memory_limit"

	LintFixAddRestartPolicy        = "add_restart_policy"
	LintFixExtractPlaintextSecrets = "extract_plaintext_secrets"
	LintFixAll                     = "all"
)

var (
	// ErrComposeComplexYAML reports YAML constructs (such as merge keys or
	// aliased service definitions) that cannot be safely rewritten by quick
	// config without risking data loss.
	ErrComposeComplexYAML = errors.New("compose uses YAML aliases or merge keys; edit YAML directly")
	// ErrInvalidQuickConfig rejects malformed quick-config patch payloads.
	ErrInvalidQuickConfig = errors.New("quick config parameters are invalid")

	quickConfigMemoryPattern = regexp.MustCompile(`(?i)^\d+(?:\.\d+)?\s*(?:b|k|kb|ki|kib|m|mb|mi|mib|g|gb|gi|gib|t|tb|ti|tib)?$`)
	quickConfigPortPattern   = regexp.MustCompile(`^[A-Za-z0-9._:${}\-\[\]]+(?:/(?:tcp|udp))?$`)
)

type ComposeLintFinding struct {
	Code      string         `json:"code"`
	Severity  string         `json:"severity"` // high | warning | info
	Service   string         `json:"service,omitempty"`
	Target    string         `json:"target,omitempty"`
	Message   string         `json:"message"`
	Params    map[string]any `json:"params,omitempty"`
	Fixable   bool           `json:"fixable,omitempty"`
	FixAction string         `json:"fix_action,omitempty"`
}

type ComposeLintFixResult struct {
	Compose        string   `json:"compose"`
	Env            string   `json:"env"`
	AppliedCount   int      `json:"applied_count"`
	AppliedActions []string `json:"applied_actions,omitempty"`
}

type QuickConfigEnvEntry struct {
	Key       string `json:"key"`
	Value     string `json:"value,omitempty"`
	HasValue  bool   `json:"has_value,omitempty"`
	Sensitive bool   `json:"sensitive,omitempty"`
	Masked    bool   `json:"masked,omitempty"`
	InEnvFile bool   `json:"in_env_file,omitempty"`
	KeepValue bool   `json:"keep_value,omitempty"`
	Delete    bool   `json:"delete,omitempty"`
}

type QuickConfigService struct {
	Name             string                `json:"name"`
	Image            string                `json:"image,omitempty"`
	Ports            []string              `json:"ports,omitempty"`
	ComplexPorts     bool                  `json:"complex_ports,omitempty"`
	Restart          string                `json:"restart,omitempty"`
	CPUs             string                `json:"cpus,omitempty"`
	MemoryLimit      string                `json:"memory_limit,omitempty"`
	Environment      []QuickConfigEnvEntry `json:"environment,omitempty"`
	ComplexStructure bool                  `json:"complex_structure,omitempty"`
}

type QuickConfigSnapshot struct {
	AppID           string               `json:"app_id,omitempty"`
	Supported       bool                 `json:"supported"`
	UnsupportedNote string               `json:"unsupported_note,omitempty"`
	Services        []QuickConfigService `json:"services"`
}

type QuickConfigApplyRequest struct {
	Compose  string                    `json:"compose,omitempty"`
	Env      string                    `json:"env,omitempty"`
	Services []QuickConfigServicePatch `json:"services"`
}

type QuickConfigServicePatch struct {
	Name        string                 `json:"name"`
	Image       *string                `json:"image,omitempty"`
	Ports       *[]string              `json:"ports,omitempty"`
	Restart     *string                `json:"restart,omitempty"`
	CPUs        *string                `json:"cpus,omitempty"`
	MemoryLimit *string                `json:"memory_limit,omitempty"`
	Environment *[]QuickConfigEnvEntry `json:"environment,omitempty"`
}

// ============================================================================
// Static Security & Best-Practice Linting
// ============================================================================

// LintComposeDocument inspects a Compose YAML document for security hazards
// and operational best-practice gaps without mutating it or echoing secret values.
func LintComposeDocument(compose, environment string) []ComposeLintFinding {
	_ = environment
	if strings.TrimSpace(compose) == "" {
		return nil
	}
	root, servicesNode, err := parseComposeServicesMapping(compose)
	if err != nil || root == nil || servicesNode == nil {
		return nil
	}

	var findings []ComposeLintFinding
	for i := 0; i+1 < len(servicesNode.Content); i += 2 {
		svcName := strings.TrimSpace(servicesNode.Content[i].Value)
		svcNode := resolveYAMLAlias(servicesNode.Content[i+1])
		if svcName == "" || svcNode == nil || svcNode.Kind != yaml.MappingNode {
			continue
		}

		// 1. Privileged mode
		if privNode := findMappingValue(svcNode, "privileged"); privNode != nil {
			resolved := resolveYAMLAlias(privNode)
			if resolved != nil && resolved.Kind == yaml.ScalarNode && strings.EqualFold(strings.TrimSpace(resolved.Value), "true") {
				findings = append(findings, ComposeLintFinding{
					Code:     LintCodePrivilegedMode,
					Severity: LintSeverityHigh,
					Service:  svcName,
					Message:  fmt.Sprintf("服务 %s 开启了 privileged 特权模式，容器将获得接近宿主机的完全权限。", svcName),
					Params:   map[string]any{"service": svcName},
				})
			}
		}

		// 2. Sensitive host bind mounts (/, /etc, /proc, /sys, /root, docker.sock)
		if volNode := findMappingValue(svcNode, "volumes"); volNode != nil {
			resolved := resolveYAMLAlias(volNode)
			if resolved != nil && resolved.Kind == yaml.SequenceNode {
				for _, entry := range resolved.Content {
					src := extractVolumeMountSource(entry)
					if src != "" && isSensitiveHostMountSource(src) {
						findings = append(findings, ComposeLintFinding{
							Code:     LintCodeSensitiveHostMount,
							Severity: LintSeverityHigh,
							Service:  svcName,
							Target:   src,
							Message:  fmt.Sprintf("服务 %s 挂载了敏感宿主机路径 %s，存在提权或逃逸风险。", svcName, src),
							Params:   map[string]any{"service": svcName, "source": src},
						})
					}
				}
			}
		}

		// 3. Plaintext secret values hardcoded in compose environment
		if envNode := findMappingValue(svcNode, "environment"); envNode != nil {
			for _, key := range findPlaintextSecretEnvKeys(envNode) {
				findings = append(findings, ComposeLintFinding{
					Code:      LintCodePlaintextSecretEnv,
					Severity:  LintSeverityHigh,
					Service:   svcName,
					Target:    key,
					Message:   fmt.Sprintf("服务 %s 在 compose.yaml 中硬编码了疑似敏感环境变量 %s，建议抽离至 .env 并改用 ${%s}。", svcName, key, key),
					Params:    map[string]any{"service": svcName, "key": key},
					Fixable:   true,
					FixAction: LintFixExtractPlaintextSecrets,
				})
			}
		}

		// 4. Missing restart policy
		restartNode := findMappingValue(svcNode, "restart")
		hasRestart := false
		if restartNode != nil {
			resolved := resolveYAMLAlias(restartNode)
			if resolved != nil && resolved.Kind == yaml.ScalarNode && strings.TrimSpace(resolved.Value) != "" {
				hasRestart = true
			}
		}
		if !hasRestart {
			findings = append(findings, ComposeLintFinding{
				Code:      LintCodeMissingRestartPolicy,
				Severity:  LintSeverityWarning,
				Service:   svcName,
				Message:   fmt.Sprintf("服务 %s 未设置 restart 重启策略，宿主机重启或容器异常退出后不会自动拉起。", svcName),
				Params:    map[string]any{"service": svcName},
				Fixable:   true,
				FixAction: LintFixAddRestartPolicy,
			})
		}

		// 5. Floating image tag (:latest or omitted tag)
		if imgNode := findMappingValue(svcNode, "image"); imgNode != nil {
			resolved := resolveYAMLAlias(imgNode)
			if resolved != nil && resolved.Kind == yaml.ScalarNode {
				img := strings.TrimSpace(resolved.Value)
				if img != "" && isFloatingImageTag(img) {
					findings = append(findings, ComposeLintFinding{
						Code:     LintCodeFloatingImageTag,
						Severity: LintSeverityWarning,
						Service:  svcName,
						Target:   img,
						Message:  fmt.Sprintf("服务 %s 使用了浮动镜像标签 %s，建议固定明确版本号以降低意外破坏性变更风险。", svcName, img),
						Params:   map[string]any{"service": svcName, "image": img},
					})
				}
			}
		}

		// 6. Missing healthcheck
		if hcNode := findMappingValue(svcNode, "healthcheck"); hcNode == nil {
			findings = append(findings, ComposeLintFinding{
				Code:     LintCodeMissingHealthcheck,
				Severity: LintSeverityInfo,
				Service:  svcName,
				Message:  fmt.Sprintf("服务 %s 未配置 healthcheck 健康检查，无法及时感知进程假死或服务不可用。", svcName),
				Params:   map[string]any{"service": svcName},
			})
		}

		// 7. Missing memory limit
		if extractServiceMemoryLimit(svcNode) == "" {
			findings = append(findings, ComposeLintFinding{
				Code:     LintCodeMissingMemoryLimit,
				Severity: LintSeverityInfo,
				Service:  svcName,
				Message:  fmt.Sprintf("服务 %s 未设置内存上限（mem_limit / deploy.resources.limits.memory），异常内存增长可能影响同节点其他服务。", svcName),
				Params:   map[string]any{"service": svcName},
			})
		}
	}

	sortComposeLintFindings(findings)
	return findings
}

func isSensitiveHostMountSource(source string) bool {
	s := strings.TrimSpace(source)
	if s == "" || strings.HasPrefix(s, ".") || !strings.HasPrefix(s, "/") {
		return false
	}
	clean := strings.TrimRight(s, "/")
	if clean == "" {
		return true // root "/"
	}
	lower := strings.ToLower(clean)
	if strings.Contains(lower, "docker.sock") {
		return true
	}
	switch lower {
	case "/etc", "/proc", "/sys", "/dev", "/root", "/boot", "/var/run", "/run":
		return true
	}
	return false
}

func extractVolumeMountSource(entry *yaml.Node) string {
	resolved := resolveYAMLAlias(entry)
	if resolved == nil {
		return ""
	}
	switch resolved.Kind {
	case yaml.ScalarNode:
		raw := strings.TrimSpace(resolved.Value)
		if raw == "" {
			return ""
		}
		src, _, found := strings.Cut(raw, ":")
		if !found {
			return ""
		}
		return strings.TrimSpace(src)
	case yaml.MappingNode:
		if srcNode := findMappingValue(resolved, "source"); srcNode != nil {
			s := resolveYAMLAlias(srcNode)
			if s != nil && s.Kind == yaml.ScalarNode {
				return strings.TrimSpace(s.Value)
			}
		}
	}
	return ""
}

func isFloatingImageTag(image string) bool {
	trimmed := strings.TrimSpace(image)
	if trimmed == "" || strings.Contains(trimmed, "@sha256:") || strings.Contains(trimmed, "${") {
		return false
	}
	lastSlash := strings.LastIndexByte(trimmed, '/')
	lastColon := strings.LastIndexByte(trimmed, ':')
	if lastColon <= lastSlash {
		return true // omitted tag defaults to :latest
	}
	tag := strings.ToLower(strings.TrimSpace(trimmed[lastColon+1:]))
	return tag == "" || tag == "latest"
}

func isComposeInterpolationRef(value string) bool {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return false
	}
	return strings.Contains(trimmed, "${") || strings.HasPrefix(trimmed, "$")
}

func findPlaintextSecretEnvKeys(envNode *yaml.Node) []string {
	resolved := resolveYAMLAlias(envNode)
	if resolved == nil {
		return nil
	}
	seen := map[string]struct{}{}
	var keys []string
	record := func(key, value string) {
		key = strings.TrimSpace(key)
		value = strings.TrimSpace(value)
		if key == "" || value == "" || !validComposeVariableName(key) {
			return
		}
		if !sensitiveEnvironmentName(key) || isComposeInterpolationRef(value) {
			return
		}
		if _, dup := seen[key]; dup {
			return
		}
		seen[key] = struct{}{}
		keys = append(keys, key)
	}
	switch resolved.Kind {
	case yaml.MappingNode:
		for i := 0; i+1 < len(resolved.Content); i += 2 {
			kNode := resolveYAMLAlias(resolved.Content[i])
			vNode := resolveYAMLAlias(resolved.Content[i+1])
			if kNode == nil || vNode == nil || kNode.Kind != yaml.ScalarNode || vNode.Kind != yaml.ScalarNode {
				continue
			}
			if vNode.Tag == "!!null" {
				continue
			}
			record(kNode.Value, vNode.Value)
		}
	case yaml.SequenceNode:
		for _, item := range resolved.Content {
			s := resolveYAMLAlias(item)
			if s == nil || s.Kind != yaml.ScalarNode {
				continue
			}
			k, v, found := strings.Cut(s.Value, "=")
			if !found {
				continue
			}
			record(k, v)
		}
	}
	sort.Strings(keys)
	return keys
}

func lintSeverityRank(sev string) int {
	switch sev {
	case LintSeverityHigh:
		return 3
	case LintSeverityWarning:
		return 2
	case LintSeverityInfo:
		return 1
	default:
		return 0
	}
}

func sortComposeLintFindings(findings []ComposeLintFinding) {
	sort.SliceStable(findings, func(i, j int) bool {
		ri, rj := lintSeverityRank(findings[i].Severity), lintSeverityRank(findings[j].Severity)
		if ri != rj {
			return ri > rj
		}
		if findings[i].Service != findings[j].Service {
			return findings[i].Service < findings[j].Service
		}
		if findings[i].Code != findings[j].Code {
			return findings[i].Code < findings[j].Code
		}
		return findings[i].Target < findings[j].Target
	})
}

// ============================================================================
// One-Click AST-Preserving Lint Fixes
// ============================================================================

// ApplyComposeLintFix applies safe automatic fixes directly to the YAML AST
// without dropping unrelated fields (networks, labels, volumes, depends_on, etc.).
func ApplyComposeLintFix(compose, environment, action, targetService string) (ComposeLintFixResult, error) {
	if strings.TrimSpace(compose) == "" {
		return ComposeLintFixResult{}, ErrInvalidCompose
	}
	action = strings.ToLower(strings.TrimSpace(action))
	if action == "" {
		action = LintFixAll
	}
	switch action {
	case LintFixAddRestartPolicy, LintFixExtractPlaintextSecrets, LintFixAll:
	default:
		return ComposeLintFixResult{}, ErrInvalidQuickConfig
	}

	root, servicesNode, err := parseComposeServicesMapping(compose)
	if err != nil || root == nil || servicesNode == nil {
		return ComposeLintFixResult{}, ErrInvalidCompose
	}

	targetService = strings.TrimSpace(targetService)
	envUpdates := map[string]string{}
	appliedCount := 0
	appliedActionSet := map[string]struct{}{}

	for i := 0; i+1 < len(servicesNode.Content); i += 2 {
		svcName := strings.TrimSpace(servicesNode.Content[i].Value)
		if targetService != "" && svcName != targetService {
			continue
		}
		rawSvc := servicesNode.Content[i+1]
		if rawSvc == nil || rawSvc.Kind == yaml.AliasNode || serviceHasMergeKey(rawSvc) {
			if targetService != "" {
				return ComposeLintFixResult{}, ErrComposeComplexYAML
			}
			continue
		}
		if rawSvc.Kind != yaml.MappingNode {
			continue
		}

		if action == LintFixAddRestartPolicy || action == LintFixAll {
			restartNode := findMappingValue(rawSvc, "restart")
			if restartNode == nil || (restartNode.Kind == yaml.ScalarNode && strings.TrimSpace(restartNode.Value) == "") {
				setMappingScalar(rawSvc, "restart", "unless-stopped")
				appliedCount++
				appliedActionSet[LintFixAddRestartPolicy] = struct{}{}
			}
		}

		if action == LintFixExtractPlaintextSecrets || action == LintFixAll {
			if envNode := findMappingValue(rawSvc, "environment"); envNode != nil && envNode.Kind != yaml.AliasNode {
				extracted := extractPlaintextSecretsFromEnvNode(envNode, envUpdates)
				if extracted > 0 {
					appliedCount += extracted
					appliedActionSet[LintFixExtractPlaintextSecrets] = struct{}{}
				}
			}
		}
	}

	nextCompose := compose
	if appliedCount > 0 {
		encoded, encErr := encodeYAMLNodePreservingStructure(root)
		if encErr != nil {
			return ComposeLintFixResult{}, encErr
		}
		nextCompose = encoded
	}
	nextEnv := environment
	if len(envUpdates) > 0 {
		nextEnv = upsertDotEnvEntries(environment, envUpdates, nil)
	}
	var actions []string
	for a := range appliedActionSet {
		actions = append(actions, a)
	}
	sort.Strings(actions)
	return ComposeLintFixResult{
		Compose:        nextCompose,
		Env:            nextEnv,
		AppliedCount:   appliedCount,
		AppliedActions: actions,
	}, nil
}

func extractPlaintextSecretsFromEnvNode(envNode *yaml.Node, envUpdates map[string]string) int {
	count := 0
	switch envNode.Kind {
	case yaml.MappingNode:
		for i := 0; i+1 < len(envNode.Content); i += 2 {
			kNode := envNode.Content[i]
			vNode := envNode.Content[i+1]
			if kNode == nil || vNode == nil || kNode.Kind != yaml.ScalarNode || vNode.Kind != yaml.ScalarNode {
				continue
			}
			if vNode.Tag == "!!null" {
				continue
			}
			key := strings.TrimSpace(kNode.Value)
			val := strings.TrimSpace(vNode.Value)
			if key == "" || val == "" || !validComposeVariableName(key) || !sensitiveEnvironmentName(key) || isComposeInterpolationRef(val) {
				continue
			}
			envUpdates[key] = vNode.Value
			vNode.Tag = "!!str"
			vNode.Value = "${" + key + "}"
			count++
		}
	case yaml.SequenceNode:
		for _, item := range envNode.Content {
			if item == nil || item.Kind != yaml.ScalarNode {
				continue
			}
			key, val, found := strings.Cut(item.Value, "=")
			if !found {
				continue
			}
			key = strings.TrimSpace(key)
			trimmedVal := strings.TrimSpace(val)
			if key == "" || trimmedVal == "" || !validComposeVariableName(key) || !sensitiveEnvironmentName(key) || isComposeInterpolationRef(trimmedVal) {
				continue
			}
			envUpdates[key] = val
			item.Tag = "!!str"
			item.Value = key + "=${" + key + "}"
			count++
		}
	}
	return count
}

// ============================================================================
// AST-Preserving Quick Config Extract & Draft Apply
// ============================================================================

// ExtractQuickConfig extracts structured per-service quick-config fields from
// compose and environment. Sensitive environment values are masked and never
// returned in plaintext.
func ExtractQuickConfig(appID, compose, environment string) (QuickConfigSnapshot, error) {
	if strings.TrimSpace(compose) == "" {
		return QuickConfigSnapshot{}, ErrInvalidCompose
	}
	_, servicesNode, err := parseComposeServicesMapping(compose)
	if err != nil || servicesNode == nil {
		return QuickConfigSnapshot{}, ErrInvalidCompose
	}
	envMap := parseComposeEnvironment(environment)
	services := make([]QuickConfigService, 0, len(servicesNode.Content)/2)
	allComplex := true
	for i := 0; i+1 < len(servicesNode.Content); i += 2 {
		svcName := strings.TrimSpace(servicesNode.Content[i].Value)
		rawSvc := servicesNode.Content[i+1]
		if svcName == "" || rawSvc == nil {
			continue
		}
		complexStruct := rawSvc.Kind == yaml.AliasNode || serviceHasMergeKey(rawSvc)
		resolved := resolveYAMLAlias(rawSvc)
		if resolved == nil || resolved.Kind != yaml.MappingNode {
			continue
		}
		if !complexStruct {
			allComplex = false
		}
		ports, complexPorts := extractServiceShortPorts(resolved)
		svc := QuickConfigService{
			Name:             svcName,
			Image:            extractMappingScalar(resolved, "image"),
			Ports:            ports,
			ComplexPorts:     complexPorts,
			Restart:          extractMappingScalar(resolved, "restart"),
			CPUs:             extractServiceCPUs(resolved),
			MemoryLimit:      extractServiceMemoryLimit(resolved),
			Environment:      extractServiceQuickEnv(resolved, envMap),
			ComplexStructure: complexStruct,
		}
		services = append(services, svc)
	}
	snap := QuickConfigSnapshot{
		AppID:     appID,
		Supported: len(services) > 0 && !allComplex,
		Services:  services,
	}
	if !snap.Supported && len(services) > 0 {
		snap.UnsupportedNote = "Compose 服务使用了 YAML 锚点或合并键，请在 YAML 编辑器中修改"
	}
	return snap, nil
}

// ApplyQuickConfigDraft mutates only the specified quick-config fields on the
// Compose YAML AST and updates linked .env values while preserving all other
// YAML fields (networks, labels, volumes, depends_on, logging, etc.).
func ApplyQuickConfigDraft(compose, environment string, patches []QuickConfigServicePatch) (string, string, error) {
	if strings.TrimSpace(compose) == "" {
		return "", "", ErrInvalidCompose
	}
	if len(patches) == 0 {
		return compose, environment, nil
	}
	root, servicesNode, err := parseComposeServicesMapping(compose)
	if err != nil || root == nil || servicesNode == nil {
		return "", "", ErrInvalidCompose
	}

	svcMap := make(map[string]*yaml.Node, len(servicesNode.Content)/2)
	for i := 0; i+1 < len(servicesNode.Content); i += 2 {
		name := strings.TrimSpace(servicesNode.Content[i].Value)
		if name != "" {
			svcMap[name] = servicesNode.Content[i+1]
		}
	}

	envUpdates := map[string]string{}
	envDeletes := map[string]struct{}{}
	existingEnv := parseComposeEnvironment(environment)

	for _, patch := range patches {
		svcName := strings.TrimSpace(patch.Name)
		rawSvc, exists := svcMap[svcName]
		if !exists || rawSvc == nil {
			return "", "", fmt.Errorf("%w: unknown service %q", ErrInvalidQuickConfig, svcName)
		}
		if rawSvc.Kind == yaml.AliasNode || rawSvc.Kind != yaml.MappingNode || serviceHasMergeKey(rawSvc) {
			return "", "", ErrComposeComplexYAML
		}

		if patch.Image != nil {
			if imageNode := findMappingValue(rawSvc, "image"); imageNode != nil && imageNode.Kind == yaml.AliasNode {
				return "", "", ErrComposeComplexYAML
			}
			img := strings.TrimSpace(*patch.Image)
			if img == "" || len(img) > 512 || strings.ContainsAny(img, "\r\n\x00 \t") {
				return "", "", fmt.Errorf("%w: invalid image for %s", ErrInvalidQuickConfig, svcName)
			}
			setMappingScalar(rawSvc, "image", img)
		}

		if patch.Restart != nil {
			if restartNode := findMappingValue(rawSvc, "restart"); restartNode != nil && restartNode.Kind == yaml.AliasNode {
				return "", "", ErrComposeComplexYAML
			}
			restart := strings.TrimSpace(*patch.Restart)
			if !validQuickConfigRestartPolicy(restart) {
				return "", "", fmt.Errorf("%w: invalid restart policy %q", ErrInvalidQuickConfig, restart)
			}
			if restart == "" {
				deleteMappingKey(rawSvc, "restart")
			} else {
				setMappingScalar(rawSvc, "restart", restart)
			}
		}

		if patch.Ports != nil {
			if portsNode := findMappingValue(rawSvc, "ports"); portsNode != nil {
				if portsNode.Kind == yaml.AliasNode || portsNode.Kind != yaml.SequenceNode {
					return "", "", ErrComposeComplexYAML
				}
				for _, item := range portsNode.Content {
					if item != nil && item.Kind == yaml.AliasNode {
						return "", "", ErrComposeComplexYAML
					}
				}
			}
			_, complexPorts := extractServiceShortPorts(rawSvc)
			if complexPorts {
				return "", "", fmt.Errorf("%w: service %s uses long-syntax ports; edit YAML directly", ErrComposeComplexYAML, svcName)
			}
			cleanPorts := make([]string, 0, len(*patch.Ports))
			for _, p := range *patch.Ports {
				trimmed := strings.TrimSpace(p)
				if trimmed == "" {
					continue
				}
				if len(trimmed) > 128 || !quickConfigPortPattern.MatchString(trimmed) {
					return "", "", fmt.Errorf("%w: invalid port mapping %q", ErrInvalidQuickConfig, trimmed)
				}
				cleanPorts = append(cleanPorts, trimmed)
			}
			if len(cleanPorts) == 0 {
				deleteMappingKey(rawSvc, "ports")
			} else {
				setMappingStringSequence(rawSvc, "ports", cleanPorts)
			}
		}

		if patch.CPUs != nil {
			cpus := strings.TrimSpace(*patch.CPUs)
			if cpus != "" {
				parsed, parseErr := strconv.ParseFloat(cpus, 64)
				if parseErr != nil || parsed <= 0 || parsed > 1024 {
					return "", "", fmt.Errorf("%w: invalid cpus %q", ErrInvalidQuickConfig, cpus)
				}
			}
			if err := setServiceCPUs(rawSvc, cpus); err != nil {
				return "", "", err
			}
		}

		if patch.MemoryLimit != nil {
			mem := strings.TrimSpace(*patch.MemoryLimit)
			if mem != "" && !quickConfigMemoryPattern.MatchString(mem) {
				return "", "", fmt.Errorf("%w: invalid memory limit %q", ErrInvalidQuickConfig, mem)
			}
			if err := setServiceMemoryLimit(rawSvc, mem); err != nil {
				return "", "", err
			}
		}

		if patch.Environment != nil {
			if err := applyServiceQuickEnv(rawSvc, *patch.Environment, existingEnv, envUpdates, envDeletes); err != nil {
				return "", "", err
			}
		}
	}

	nextCompose, err := encodeYAMLNodePreservingStructure(root)
	if err != nil {
		return "", "", err
	}
	if len(nextCompose) > MaxConfigBytes {
		return "", "", ErrBoundExceeded
	}
	if len(envDeletes) > 0 {
		referenced := map[string]struct{}{}
		for _, v := range AnalyzeComposeVariables(nextCompose, "") {
			referenced[v.Name] = struct{}{}
		}
		for _, k := range collectBareServiceEnvKeys(servicesNode) {
			referenced[k] = struct{}{}
		}
		for k := range envUpdates {
			referenced[k] = struct{}{}
		}
		for k := range envDeletes {
			if _, stillUsed := referenced[k]; stillUsed {
				delete(envDeletes, k)
			}
		}
	}
	nextEnv := upsertDotEnvEntries(environment, envUpdates, envDeletes)
	if len(nextEnv) > MaxConfigBytes {
		return "", "", ErrBoundExceeded
	}
	if diagErr := diagnoseComposeYAML(nextCompose); diagErr != nil {
		return "", "", ErrInvalidCompose
	}
	return nextCompose, nextEnv, nil
}

func validQuickConfigRestartPolicy(value string) bool {
	switch value {
	case "", "no", "always", "unless-stopped", "on-failure":
		return true
	}
	if strings.HasPrefix(value, "on-failure:") {
		n, err := strconv.Atoi(strings.TrimPrefix(value, "on-failure:"))
		return err == nil && n > 0 && n <= 100
	}
	return false
}

func applyServiceQuickEnv(svcNode *yaml.Node, entries []QuickConfigEnvEntry, existingEnv, envUpdates map[string]string, envDeletes map[string]struct{}) error {
	if envNode := findMappingValue(svcNode, "environment"); envNode != nil {
		if envNode.Kind == yaml.AliasNode || (envNode.Kind == yaml.MappingNode && serviceHasMergeKey(envNode)) || (envNode.Kind != yaml.MappingNode && envNode.Kind != yaml.SequenceNode) {
			return ErrComposeComplexYAML
		}
	}
	for _, entry := range entries {
		key := strings.TrimSpace(entry.Key)
		if !validComposeVariableName(key) {
			return fmt.Errorf("%w: invalid environment variable name %q", ErrInvalidQuickConfig, key)
		}
		if strings.ContainsAny(entry.Value, "\r\n\x00") {
			return fmt.Errorf("%w: invalid environment variable value for %s", ErrInvalidQuickConfig, key)
		}
		if entry.Delete {
			existingRaw, found, complex := lookupServiceEnvKey(svcNode, key)
			if complex {
				return ErrComposeComplexYAML
			}
			if err := deleteServiceEnvKey(svcNode, key); err != nil {
				return err
			}
			deleteKey := key
			if found {
				if refKey, ok := pureEnvVarRefName(existingRaw); ok {
					deleteKey = refKey
				}
			}
			if _, inEnv := existingEnv[deleteKey]; inEnv {
				envDeletes[deleteKey] = struct{}{}
			}
			continue
		}

		sensitive := sensitiveEnvironmentName(key) || entry.Sensitive
		useEnvFile := entry.InEnvFile || sensitive
		if entry.KeepValue && entry.Value == "" {
			_, found, _ := lookupServiceEnvKey(svcNode, key)
			if found {
				// Preserve existing YAML binding (including aliased ${OTHER_VAR}
				// references) and existing .env value untouched.
				continue
			}
			if useEnvFile {
				if _, inEnv := existingEnv[key]; inEnv {
					if err := setServiceEnvKey(svcNode, key, "${"+key+"}"); err != nil {
						return err
					}
				}
			}
			continue
		}
		if useEnvFile {
			// Always bind compose.yaml to ${KEY} so secrets never land in YAML plaintext.
			if err := setServiceEnvKey(svcNode, key, "${"+key+"}"); err != nil {
				return err
			}
			envUpdates[key] = entry.Value
			delete(envDeletes, key)
		} else {
			if err := setServiceEnvKey(svcNode, key, entry.Value); err != nil {
				return err
			}
		}
	}
	return nil
}

// ============================================================================
// YAML AST & .env Helpers
// ============================================================================

func parseComposeServicesMapping(compose string) (*yaml.Node, *yaml.Node, error) {
	var doc yaml.Node
	decoder := yaml.NewDecoder(bytes.NewReader([]byte(compose)))
	if err := decoder.Decode(&doc); err != nil {
		return nil, nil, err
	}
	if doc.Kind != yaml.DocumentNode || len(doc.Content) == 0 {
		return nil, nil, ErrInvalidCompose
	}
	top := doc.Content[0]
	if top == nil || top.Kind != yaml.MappingNode {
		return nil, nil, ErrInvalidCompose
	}
	servicesNode := findMappingValue(top, "services")
	if servicesNode == nil || servicesNode.Kind != yaml.MappingNode {
		return nil, nil, ErrInvalidCompose
	}
	return &doc, servicesNode, nil
}

func findMappingValue(mapping *yaml.Node, key string) *yaml.Node {
	if mapping == nil || mapping.Kind != yaml.MappingNode {
		return nil
	}
	for i := 0; i+1 < len(mapping.Content); i += 2 {
		if mapping.Content[i].Value == key {
			return mapping.Content[i+1]
		}
	}
	return nil
}

func extractMappingScalar(mapping *yaml.Node, key string) string {
	val := resolveYAMLAlias(findMappingValue(mapping, key))
	if val == nil || val.Kind != yaml.ScalarNode || val.Tag == "!!null" {
		return ""
	}
	return strings.TrimSpace(val.Value)
}

func serviceHasMergeKey(mapping *yaml.Node) bool {
	if mapping == nil || mapping.Kind != yaml.MappingNode {
		return false
	}
	for i := 0; i+1 < len(mapping.Content); i += 2 {
		if isYAMLMergeKey(mapping.Content[i]) {
			return true
		}
	}
	return false
}

func setMappingScalar(mapping *yaml.Node, key, value string) {
	for i := 0; i+1 < len(mapping.Content); i += 2 {
		if mapping.Content[i].Value == key {
			mapping.Content[i+1].Kind = yaml.ScalarNode
			mapping.Content[i+1].Tag = "!!str"
			mapping.Content[i+1].Value = value
			mapping.Content[i+1].Content = nil
			mapping.Content[i+1].Alias = nil
			return
		}
	}
	mapping.Content = append(mapping.Content,
		&yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: key},
		&yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: value},
	)
}

func deleteMappingKey(mapping *yaml.Node, key string) {
	if mapping == nil || mapping.Kind != yaml.MappingNode {
		return
	}
	for i := 0; i+1 < len(mapping.Content); i += 2 {
		if mapping.Content[i].Value == key {
			mapping.Content = slices.Delete(mapping.Content, i, i+2)
			return
		}
	}
}

func setMappingStringSequence(mapping *yaml.Node, key string, items []string) {
	seq := &yaml.Node{Kind: yaml.SequenceNode, Tag: "!!seq"}
	for _, item := range items {
		seq.Content = append(seq.Content, &yaml.Node{
			Kind:  yaml.ScalarNode,
			Tag:   "!!str",
			Value: item,
			Style: yaml.DoubleQuotedStyle,
		})
	}
	for i := 0; i+1 < len(mapping.Content); i += 2 {
		if mapping.Content[i].Value == key {
			mapping.Content[i+1] = seq
			return
		}
	}
	mapping.Content = append(mapping.Content,
		&yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: key},
		seq,
	)
}

func extractServiceShortPorts(svcNode *yaml.Node) ([]string, bool) {
	portsNode := resolveYAMLAlias(findMappingValue(svcNode, "ports"))
	if portsNode == nil || portsNode.Kind != yaml.SequenceNode {
		return nil, false
	}
	var ports []string
	for _, item := range portsNode.Content {
		resolved := resolveYAMLAlias(item)
		if resolved == nil {
			continue
		}
		if resolved.Kind != yaml.ScalarNode {
			return nil, true
		}
		if s := strings.TrimSpace(resolved.Value); s != "" {
			ports = append(ports, s)
		}
	}
	return ports, false
}

func extractServiceCPUs(svcNode *yaml.Node) string {
	if v := extractMappingScalar(svcNode, "cpus"); v != "" {
		return v
	}
	if limits := findDeployLimitsMapping(svcNode); limits != nil {
		return extractMappingScalar(limits, "cpus")
	}
	return ""
}

func extractServiceMemoryLimit(svcNode *yaml.Node) string {
	if v := extractMappingScalar(svcNode, "mem_limit"); v != "" {
		return v
	}
	if limits := findDeployLimitsMapping(svcNode); limits != nil {
		return extractMappingScalar(limits, "memory")
	}
	return ""
}

func findDeployLimitsMapping(svcNode *yaml.Node) *yaml.Node {
	deploy := resolveYAMLAlias(findMappingValue(svcNode, "deploy"))
	if deploy == nil || deploy.Kind != yaml.MappingNode {
		return nil
	}
	resources := resolveYAMLAlias(findMappingValue(deploy, "resources"))
	if resources == nil || resources.Kind != yaml.MappingNode {
		return nil
	}
	limits := resolveYAMLAlias(findMappingValue(resources, "limits"))
	if limits == nil || limits.Kind != yaml.MappingNode {
		return nil
	}
	return limits
}

func checkDeployLimitsEditable(svcNode *yaml.Node) (*yaml.Node, error) {
	deploy := findMappingValue(svcNode, "deploy")
	if deploy == nil {
		return nil, nil
	}
	if deploy.Kind == yaml.AliasNode || serviceHasMergeKey(deploy) {
		return nil, ErrComposeComplexYAML
	}
	if deploy.Kind != yaml.MappingNode {
		return nil, nil
	}
	resources := findMappingValue(deploy, "resources")
	if resources == nil {
		return nil, nil
	}
	if resources.Kind == yaml.AliasNode || serviceHasMergeKey(resources) {
		return nil, ErrComposeComplexYAML
	}
	if resources.Kind != yaml.MappingNode {
		return nil, nil
	}
	limits := findMappingValue(resources, "limits")
	if limits == nil {
		return nil, nil
	}
	if limits.Kind == yaml.AliasNode || serviceHasMergeKey(limits) {
		return nil, ErrComposeComplexYAML
	}
	if limits.Kind != yaml.MappingNode {
		return nil, nil
	}
	return limits, nil
}

func setServiceCPUs(svcNode *yaml.Node, cpus string) error {
	if cpuNode := findMappingValue(svcNode, "cpus"); cpuNode != nil && cpuNode.Kind == yaml.AliasNode {
		return ErrComposeComplexYAML
	}
	limits, err := checkDeployLimitsEditable(svcNode)
	if err != nil {
		return err
	}
	if limits != nil {
		if limCPU := findMappingValue(limits, "cpus"); limCPU != nil && limCPU.Kind == yaml.AliasNode {
			return ErrComposeComplexYAML
		}
	}
	if limits != nil && findMappingValue(svcNode, "cpus") == nil {
		if cpus == "" {
			deleteMappingKey(limits, "cpus")
		} else {
			setMappingScalar(limits, "cpus", cpus)
		}
		return nil
	}
	if cpus == "" {
		deleteMappingKey(svcNode, "cpus")
		if limits != nil {
			deleteMappingKey(limits, "cpus")
		}
		return nil
	}
	setMappingScalar(svcNode, "cpus", cpus)
	return nil
}

func setServiceMemoryLimit(svcNode *yaml.Node, mem string) error {
	if memNode := findMappingValue(svcNode, "mem_limit"); memNode != nil && memNode.Kind == yaml.AliasNode {
		return ErrComposeComplexYAML
	}
	limits, err := checkDeployLimitsEditable(svcNode)
	if err != nil {
		return err
	}
	if limits != nil {
		if limMem := findMappingValue(limits, "memory"); limMem != nil && limMem.Kind == yaml.AliasNode {
			return ErrComposeComplexYAML
		}
	}
	if limits != nil && findMappingValue(svcNode, "mem_limit") == nil {
		if mem == "" {
			deleteMappingKey(limits, "memory")
		} else {
			setMappingScalar(limits, "memory", mem)
		}
		return nil
	}
	if mem == "" {
		deleteMappingKey(svcNode, "mem_limit")
		if limits != nil {
			deleteMappingKey(limits, "memory")
		}
		return nil
	}
	setMappingScalar(svcNode, "mem_limit", mem)
	return nil
}

func extractServiceQuickEnv(svcNode *yaml.Node, envMap map[string]string) []QuickConfigEnvEntry {
	envNode := resolveYAMLAlias(findMappingValue(svcNode, "environment"))
	if envNode == nil {
		return nil
	}
	var entries []QuickConfigEnvEntry
	seen := map[string]struct{}{}
	add := func(key, rawVal string) {
		key = strings.TrimSpace(key)
		if key == "" || !validComposeVariableName(key) {
			return
		}
		if _, dup := seen[key]; dup {
			return
		}
		seen[key] = struct{}{}
		sensitive := sensitiveEnvironmentName(key)
		inEnvFile := false
		effectiveVal := rawVal
		if refKey, ok := pureEnvVarRefName(rawVal); ok {
			inEnvFile = true
			if v, exists := envMap[refKey]; exists {
				effectiveVal = v
			} else {
				effectiveVal = ""
			}
		} else if rawVal == "" {
			if v, exists := envMap[key]; exists {
				inEnvFile = true
				effectiveVal = v
			}
		}
		entry := QuickConfigEnvEntry{
			Key:       key,
			HasValue:  effectiveVal != "",
			Sensitive: sensitive,
			InEnvFile: inEnvFile,
		}
		if sensitive {
			entry.Masked = true
			// Never echo plaintext sensitive values in quick-config read responses.
		} else {
			entry.Value = effectiveVal
		}
		entries = append(entries, entry)
	}
	switch envNode.Kind {
	case yaml.MappingNode:
		for i := 0; i+1 < len(envNode.Content); i += 2 {
			k := resolveYAMLAlias(envNode.Content[i])
			v := resolveYAMLAlias(envNode.Content[i+1])
			if k == nil || k.Kind != yaml.ScalarNode {
				continue
			}
			val := ""
			if v != nil && v.Kind == yaml.ScalarNode && v.Tag != "!!null" {
				val = v.Value
			}
			add(k.Value, val)
		}
	case yaml.SequenceNode:
		for _, item := range envNode.Content {
			s := resolveYAMLAlias(item)
			if s == nil || s.Kind != yaml.ScalarNode {
				continue
			}
			if k, v, found := strings.Cut(s.Value, "="); found {
				add(k, v)
			} else {
				add(s.Value, "")
			}
		}
	}
	return entries
}

func pureEnvVarRefName(value string) (string, bool) {
	trimmed := strings.TrimSpace(value)
	if pureComposeVarRefPattern.MatchString(trimmed) {
		return trimmed[2 : len(trimmed)-1], true
	}
	return "", false
}

func lookupServiceEnvKey(svcNode *yaml.Node, key string) (string, bool, bool) {
	envNode := findMappingValue(svcNode, "environment")
	if envNode == nil {
		return "", false, false
	}
	if envNode.Kind == yaml.AliasNode {
		return "", false, true
	}
	switch envNode.Kind {
	case yaml.MappingNode:
		for i := 0; i+1 < len(envNode.Content); i += 2 {
			kNode := envNode.Content[i]
			vNode := envNode.Content[i+1]
			resolvedKey := resolveYAMLAlias(kNode)
			if resolvedKey == nil || resolvedKey.Kind != yaml.ScalarNode || strings.TrimSpace(resolvedKey.Value) != key {
				continue
			}
			if (kNode != nil && kNode.Kind == yaml.AliasNode) || (vNode != nil && vNode.Kind == yaml.AliasNode) {
				return "", true, true
			}
			if vNode != nil && vNode.Kind == yaml.ScalarNode && vNode.Tag != "!!null" {
				return vNode.Value, true, false
			}
			return "", true, false
		}
	case yaml.SequenceNode:
		prefix := key + "="
		for _, item := range envNode.Content {
			if item == nil {
				continue
			}
			resolved := resolveYAMLAlias(item)
			if resolved == nil || resolved.Kind != yaml.ScalarNode {
				continue
			}
			if resolved.Value == key || strings.HasPrefix(resolved.Value, prefix) {
				if item.Kind == yaml.AliasNode {
					return "", true, true
				}
				if _, val, found := strings.Cut(resolved.Value, "="); found {
					return val, true, false
				}
				return "", true, false
			}
		}
	}
	return "", false, false
}

func collectBareServiceEnvKeys(servicesNode *yaml.Node) []string {
	if servicesNode == nil || servicesNode.Kind != yaml.MappingNode {
		return nil
	}
	seen := map[string]struct{}{}
	for i := 0; i+1 < len(servicesNode.Content); i += 2 {
		svcNode := resolveYAMLAlias(servicesNode.Content[i+1])
		if svcNode == nil || svcNode.Kind != yaml.MappingNode {
			continue
		}
		envNode := resolveYAMLAlias(findMappingValue(svcNode, "environment"))
		if envNode == nil {
			continue
		}
		switch envNode.Kind {
		case yaml.MappingNode:
			for j := 0; j+1 < len(envNode.Content); j += 2 {
				k := resolveYAMLAlias(envNode.Content[j])
				v := resolveYAMLAlias(envNode.Content[j+1])
				if k == nil || k.Kind != yaml.ScalarNode {
					continue
				}
				key := strings.TrimSpace(k.Value)
				if !validComposeVariableName(key) {
					continue
				}
				if v == nil || v.Tag == "!!null" || (v.Kind == yaml.ScalarNode && strings.TrimSpace(v.Value) == "") {
					seen[key] = struct{}{}
				}
			}
		case yaml.SequenceNode:
			for _, item := range envNode.Content {
				s := resolveYAMLAlias(item)
				if s == nil || s.Kind != yaml.ScalarNode {
					continue
				}
				if !strings.Contains(s.Value, "=") {
					key := strings.TrimSpace(s.Value)
					if validComposeVariableName(key) {
						seen[key] = struct{}{}
					}
				}
			}
		}
	}
	keys := make([]string, 0, len(seen))
	for k := range seen {
		keys = append(keys, k)
	}
	return keys
}

func setServiceEnvKey(svcNode *yaml.Node, key, value string) error {
	envNode := findMappingValue(svcNode, "environment")
	if envNode == nil {
		envNode = &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}
		svcNode.Content = append(svcNode.Content,
			&yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: "environment"},
			envNode,
		)
	}
	if envNode.Kind == yaml.AliasNode {
		return ErrComposeComplexYAML
	}
	switch envNode.Kind {
	case yaml.MappingNode:
		if serviceHasMergeKey(envNode) {
			return ErrComposeComplexYAML
		}
		for i := 0; i+1 < len(envNode.Content); i += 2 {
			kNode := envNode.Content[i]
			vNode := envNode.Content[i+1]
			resolvedKey := resolveYAMLAlias(kNode)
			if resolvedKey != nil && resolvedKey.Kind == yaml.ScalarNode && strings.TrimSpace(resolvedKey.Value) == key {
				if (kNode != nil && kNode.Kind == yaml.AliasNode) || (vNode != nil && vNode.Kind == yaml.AliasNode) {
					return ErrComposeComplexYAML
				}
			}
		}
		setMappingScalar(envNode, key, value)
		return nil
	case yaml.SequenceNode:
		prefix := key + "="
		for _, item := range envNode.Content {
			if item == nil {
				continue
			}
			resolved := resolveYAMLAlias(item)
			if resolved == nil || resolved.Kind != yaml.ScalarNode {
				continue
			}
			if resolved.Value == key || strings.HasPrefix(resolved.Value, prefix) {
				if item.Kind == yaml.AliasNode {
					return ErrComposeComplexYAML
				}
				item.Tag = "!!str"
				item.Value = prefix + value
				return nil
			}
		}
		envNode.Content = append(envNode.Content, &yaml.Node{
			Kind:  yaml.ScalarNode,
			Tag:   "!!str",
			Value: prefix + value,
		})
		return nil
	default:
		return ErrComposeComplexYAML
	}
}

func deleteServiceEnvKey(svcNode *yaml.Node, key string) error {
	envNode := findMappingValue(svcNode, "environment")
	if envNode == nil {
		return nil
	}
	if envNode.Kind == yaml.AliasNode {
		return ErrComposeComplexYAML
	}
	switch envNode.Kind {
	case yaml.MappingNode:
		if serviceHasMergeKey(envNode) {
			return ErrComposeComplexYAML
		}
		for i := 0; i+1 < len(envNode.Content); i += 2 {
			kNode := envNode.Content[i]
			vNode := envNode.Content[i+1]
			resolvedKey := resolveYAMLAlias(kNode)
			if resolvedKey != nil && resolvedKey.Kind == yaml.ScalarNode && strings.TrimSpace(resolvedKey.Value) == key {
				if (kNode != nil && kNode.Kind == yaml.AliasNode) || (vNode != nil && vNode.Kind == yaml.AliasNode) {
					return ErrComposeComplexYAML
				}
			}
		}
		deleteMappingKey(envNode, key)
		return nil
	case yaml.SequenceNode:
		prefix := key + "="
		for i, item := range envNode.Content {
			if item == nil {
				continue
			}
			resolved := resolveYAMLAlias(item)
			if resolved != nil && resolved.Kind == yaml.ScalarNode && (resolved.Value == key || strings.HasPrefix(resolved.Value, prefix)) {
				if item.Kind == yaml.AliasNode {
					return ErrComposeComplexYAML
				}
				envNode.Content = slices.Delete(envNode.Content, i, i+1)
				return nil
			}
		}
		return nil
	default:
		return ErrComposeComplexYAML
	}
}

func encodeYAMLNodePreservingStructure(doc *yaml.Node) (string, error) {
	var buf bytes.Buffer
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(2)
	if err := enc.Encode(doc); err != nil {
		_ = enc.Close()
		return "", err
	}
	if err := enc.Close(); err != nil {
		return "", err
	}
	return buf.String(), nil
}

func formatDotEnvLine(key, value string) string {
	if value == "" {
		return key + "="
	}
	if strings.ContainsAny(value, " \t#'\"\\") {
		escaped := strings.ReplaceAll(value, `\`, `\\`)
		escaped = strings.ReplaceAll(escaped, `"`, `\"`)
		return fmt.Sprintf(`%s="%s"`, key, escaped)
	}
	return key + "=" + value
}

func upsertDotEnvEntries(existing string, updates map[string]string, deletes map[string]struct{}) string {
	if len(updates) == 0 && len(deletes) == 0 {
		return existing
	}
	handled := map[string]bool{}
	var out []string
	if strings.TrimSpace(existing) != "" {
		lines := strings.Split(strings.ReplaceAll(existing, "\r\n", "\n"), "\n")
		for _, line := range lines {
			trimmed := strings.TrimSpace(line)
			if trimmed == "" || strings.HasPrefix(trimmed, "#") {
				out = append(out, line)
				continue
			}
			raw := strings.TrimPrefix(trimmed, "export ")
			key, _, found := strings.Cut(raw, "=")
			key = strings.TrimSpace(key)
			if !found || !validComposeVariableName(key) {
				out = append(out, line)
				continue
			}
			if _, drop := deletes[key]; drop {
				continue
			}
			if newVal, replace := updates[key]; replace {
				out = append(out, formatDotEnvLine(key, newVal))
				handled[key] = true
				continue
			}
			out = append(out, line)
		}
	}
	remaining := make([]string, 0, len(updates))
	for k := range updates {
		if !handled[k] {
			remaining = append(remaining, k)
		}
	}
	sort.Strings(remaining)
	for _, k := range remaining {
		out = append(out, formatDotEnvLine(k, updates[k]))
	}
	res := strings.TrimRight(strings.Join(out, "\n"), "\n")
	if res != "" {
		res += "\n"
	}
	return res
}

type composeLintFixRequest struct {
	Compose string `json:"compose"`
	Env     string `json:"env,omitempty"`
	Action  string `json:"action,omitempty"`
	Service string `json:"service,omitempty"`
}

func (controller *Controller) serveComposeLintFix(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodPost {
		writer.Header().Set("Allow", http.MethodPost)
		writeAppJSON(writer, http.StatusMethodNotAllowed, appAPIResponse{Error: "method not allowed"})
		return
	}
	if _, err := controller.uiIdentity(request); err != nil {
		writeAppJSON(writer, http.StatusForbidden, appAPIResponse{Error: ErrUnauthorized.Error()})
		return
	}
	body, err := decodeStrictJSON[composeLintFixRequest](request)
	if err != nil {
		writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: "体检一键修复请求格式无效"})
		return
	}
	result, err := ApplyComposeLintFix(body.Compose, body.Env, body.Action, body.Service)
	if err != nil {
		status := http.StatusBadRequest
		msg := "无法应用一键体检修复，请在 YAML 编辑器中手动调整"
		if errors.Is(err, ErrComposeComplexYAML) {
			status = http.StatusConflict
			msg = "Compose 使用了 YAML 锚点或合并键，请在 YAML 编辑器中手动修改"
		}
		writeAppJSON(writer, status, appAPIResponse{Error: msg})
		return
	}
	findings := LintComposeDocument(result.Compose, result.Env)
	vars := AnalyzeComposeVariables(result.Compose, result.Env)
	writeAppJSON(writer, http.StatusOK, appAPIResponse{
		LintFix:      &result,
		LintFindings: findings,
		Variables:    vars,
	})
}

func (controller *Controller) serveAppQuickConfig(writer http.ResponseWriter, request *http.Request, app App) {
	if request.Method != http.MethodGet && request.Method != http.MethodHead {
		writer.Header().Set("Allow", "GET, HEAD")
		writeAppJSON(writer, http.StatusMethodNotAllowed, appAPIResponse{Error: "method not allowed"})
		return
	}
	snap, err := ExtractQuickConfig(app.ID, app.Compose, app.Env)
	if err != nil {
		writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: "无法解析当前应用的 Compose 快捷配置"})
		return
	}
	writeAppJSON(writer, http.StatusOK, appAPIResponse{QuickConfig: &snap})
}

func (controller *Controller) serveAppQuickConfigApplyDraft(writer http.ResponseWriter, request *http.Request, app App) {
	if request.Method != http.MethodPost {
		writer.Header().Set("Allow", http.MethodPost)
		writeAppJSON(writer, http.StatusMethodNotAllowed, appAPIResponse{Error: "method not allowed"})
		return
	}
	body, err := decodeStrictJSON[QuickConfigApplyRequest](request)
	if err != nil {
		writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: "快捷配置请求格式无效"})
		return
	}
	baseCompose := body.Compose
	if strings.TrimSpace(baseCompose) == "" {
		baseCompose = app.Compose
	}
	baseEnv := body.Env
	if baseEnv == "" && body.Compose == "" {
		baseEnv = app.Env
	}
	nextCompose, nextEnv, err := ApplyQuickConfigDraft(baseCompose, baseEnv, body.Services)
	if err != nil {
		status := http.StatusBadRequest
		msg := sanitizeBoundedText(err.Error(), 180)
		if errors.Is(err, ErrComposeComplexYAML) {
			status = http.StatusConflict
			msg = "Compose 使用了复杂 YAML 结构（如锚点/合并键或长语法端口），请转入 YAML 编辑器修改"
		}
		writeAppJSON(writer, status, appAPIResponse{Error: msg})
		return
	}
	variables := AnalyzeComposeVariables(nextCompose, nextEnv)
	lintFindings := LintComposeDocument(nextCompose, nextEnv)
	conflicts := controller.detectPortConflicts(request.Context(), app.AgentID, app.ID, nextCompose, nextEnv)
	preview, previewErr := PreviewComposeDocument(app.ID, app.Generation, nextCompose, app.RuleRef)
	var previewView *riskPreviewView
	if previewErr == nil {
		previewView = projectRiskPreview(preview)
	}
	snap, _ := ExtractQuickConfig(app.ID, nextCompose, nextEnv)
	draftFix := ComposeLintFixResult{
		Compose: nextCompose,
		Env:     nextEnv,
	}
	writeAppJSON(writer, http.StatusOK, appAPIResponse{
		LintFix:       &draftFix,
		QuickConfig:   &snap,
		Preview:       previewView,
		PortConflicts: conflicts,
		Variables:     variables,
		LintFindings:  lintFindings,
	})
}
