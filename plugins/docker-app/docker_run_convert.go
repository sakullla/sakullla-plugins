package dockerapp

import (
	"errors"
	"fmt"
	"strings"

	"go.yaml.in/yaml/v4"
)

// DockerRunConversion is the normalized Compose + .env output produced from a
// single or multi-line docker run command.
type DockerRunConversion struct {
	AppID    string   `json:"app_id"`
	Compose  string   `json:"compose"`
	Env      string   `json:"env"`
	Warnings []string `json:"warnings"`
}

type convertedComposeDoc struct {
	Services map[string]convertedComposeService `yaml:"services"`
	Volumes  map[string]map[string]any          `yaml:"volumes,omitempty"`
	Networks map[string]convertedComposeNetwork `yaml:"networks,omitempty"`
}

type convertedComposeNetwork struct {
	External bool `yaml:"external,omitempty"`
}

type convertedComposeService struct {
	Image       string      `yaml:"image"`
	Restart     string      `yaml:"restart,omitempty"`
	Privileged  bool        `yaml:"privileged,omitempty"`
	User        string      `yaml:"user,omitempty"`
	Hostname    string      `yaml:"hostname,omitempty"`
	WorkingDir  string      `yaml:"working_dir,omitempty"`
	NetworkMode string      `yaml:"network_mode,omitempty"`
	Entrypoint  string      `yaml:"entrypoint,omitempty"`
	Command     []string    `yaml:"command,omitempty"`
	StdinOpen   bool        `yaml:"stdin_open,omitempty"`
	TTY         bool        `yaml:"tty,omitempty"`
	ReadOnly    bool        `yaml:"read_only,omitempty"`
	Init        bool        `yaml:"init,omitempty"`
	PID         string      `yaml:"pid,omitempty"`
	IPC         string      `yaml:"ipc,omitempty"`
	ShmSize     string      `yaml:"shm_size,omitempty"`
	Platform    string      `yaml:"platform,omitempty"`
	Ports       []yaml.Node `yaml:"ports,omitempty"`
	Expose      []string    `yaml:"expose,omitempty"`
	Environment []string    `yaml:"environment,omitempty"`
	EnvFile     []string    `yaml:"env_file,omitempty"`
	Volumes     []string    `yaml:"volumes,omitempty"`
	Tmpfs       []string    `yaml:"tmpfs,omitempty"`
	Devices     []string    `yaml:"devices,omitempty"`
	CapAdd      []string    `yaml:"cap_add,omitempty"`
	CapDrop     []string    `yaml:"cap_drop,omitempty"`
	SecurityOpt []string    `yaml:"security_opt,omitempty"`
	ExtraHosts  []string    `yaml:"extra_hosts,omitempty"`
	DNS         []string    `yaml:"dns,omitempty"`
	Labels      []string    `yaml:"labels,omitempty"`
	Networks    []string    `yaml:"networks,omitempty"`
}

type envEntry struct {
	key        string
	value      string
	hasValue   bool
	sensitive  bool
	selfRefVar bool
}

// ConvertDockerRun parses a single or multi-line docker run command into a
// normalized compose.yaml, a .env file containing extracted sensitive
// variables, an optional valid suggested app_id from --name, and warnings for
// any unrecognized or unsupported flags (never including secret values).
func ConvertDockerRun(command string) (DockerRunConversion, error) {
	if len(command) > MaxConfigBytes {
		return DockerRunConversion{}, errors.New("docker run 命令超过 1MiB 上限")
	}
	if strings.ContainsRune(command, '\x00') {
		return DockerRunConversion{}, errors.New("docker run 命令包含无效控制字符")
	}
	normalized := normalizeDockerRunSource(command)
	if strings.TrimSpace(normalized) == "" {
		return DockerRunConversion{}, errors.New("请输入 docker run 命令")
	}
	tokens, err := splitCommand(normalized)
	if err != nil {
		if errors.Is(err, ErrBoundExceeded) {
			return DockerRunConversion{}, errors.New("docker run 命令参数数量超出上限")
		}
		if hasOnlyCommentsOrWhitespace(normalized) {
			return DockerRunConversion{}, errors.New("请输入 docker run 命令")
		}
		return DockerRunConversion{}, errors.New("docker run 命令存在未闭合的引号或转义符")
	}

	index := 0
	if index < len(tokens) && tokens[index] == "sudo" {
		index++
	}
	if index >= len(tokens) || tokens[index] != "docker" {
		return DockerRunConversion{}, errors.New("仅支持转换 docker run 或 docker container run 命令")
	}
	index++
	if index < len(tokens) && tokens[index] == "container" {
		index++
	}
	if index >= len(tokens) || tokens[index] != "run" {
		return DockerRunConversion{}, errors.New("仅支持转换 docker run 或 docker container run 命令")
	}
	index++

	var (
		service      convertedComposeService
		rawName      string
		image        string
		commandArgs  []string
		warnings     = make([]string, 0)
		warningSet   = map[string]struct{}{}
		envOrder     []string
		envByKey     = map[string]envEntry{}
		namedVolumes = map[string]struct{}{}
		customNets   = map[string]struct{}{}
	)

	addWarning := func(msg string) {
		if msg == "" {
			return
		}
		if _, exists := warningSet[msg]; exists {
			return
		}
		warningSet[msg] = struct{}{}
		warnings = append(warnings, msg)
	}

	recordEnv := func(raw string) {
		key, value, hasVal := strings.Cut(raw, "=")
		key = strings.TrimSpace(key)
		if !validComposeVariableName(key) || !boundedText(key, 128) {
			addWarning("存在格式无效的环境变量参数，已跳过")
			return
		}
		if _, exists := envByKey[key]; !exists {
			envOrder = append(envOrder, key)
		}
		sensitive := sensitiveEnvironmentName(key)
		selfRef := hasVal && strings.TrimSpace(value) == "${"+key+"}"
		envByKey[key] = envEntry{
			key:        key,
			value:      value,
			hasValue:   hasVal,
			sensitive:  sensitive,
			selfRefVar: selfRef,
		}
	}

	recordVolume := func(spec string) {
		spec = strings.TrimSpace(spec)
		if spec == "" {
			return
		}
		service.Volumes = append(service.Volumes, spec)
		_, named, _ := classifyVolume(spec)
		if named != "" {
			namedVolumes[named] = struct{}{}
		}
	}

	recordMount := func(spec string) {
		mountKind := ""
		source := ""
		target := ""
		readOnly := false
		for _, rawField := range strings.Split(spec, ",") {
			field := strings.TrimSpace(rawField)
			if field == "" {
				continue
			}
			key, value, ok := strings.Cut(field, "=")
			key = strings.TrimSpace(strings.ToLower(key))
			value = strings.TrimSpace(value)
			if !ok {
				if key == "readonly" || key == "ro" {
					readOnly = true
				}
				continue
			}
			switch key {
			case "type":
				mountKind = strings.ToLower(value)
			case "source", "src":
				source = value
			case "target", "dst", "destination":
				target = value
			case "readonly", "ro":
				if parsed, valid := parseDockerRunBoolValue(value); valid {
					readOnly = parsed
				}
			}
		}
		if target == "" {
			addWarning("参数 --mount 缺少 target，已跳过该挂载项")
			return
		}
		if mountKind == "tmpfs" {
			service.Tmpfs = append(service.Tmpfs, target)
			return
		}
		volSpec := target
		if source != "" {
			volSpec = source + ":" + target
			if readOnly {
				volSpec += ":ro"
			}
		} else if readOnly {
			addWarning("匿名 --mount 卷暂不支持保留 readonly 属性，已省略只读标记")
		}
		service.Volumes = append(service.Volumes, volSpec)
		if source != "" {
			isNamed := mountKind == "volume" || (mountKind == "" && classifyBindSource(source) == bindNamed)
			if isNamed {
				namedVolumes[source] = struct{}{}
			}
		}
	}

	recordNetwork := func(value string) {
		value = strings.TrimSpace(value)
		if value == "" {
			return
		}
		if value == "host" || value == "none" || value == "bridge" ||
			strings.HasPrefix(value, "container:") || strings.HasPrefix(value, "service:") {
			service.NetworkMode = value
			return
		}
		if _, exists := customNets[value]; !exists {
			customNets[value] = struct{}{}
			service.Networks = append(service.Networks, value)
		}
	}

	for index < len(tokens) {
		token := tokens[index]
		if token == "--" {
			index++
			if index < len(tokens) {
				image = tokens[index]
				index++
				if index < len(tokens) {
					commandArgs = append(commandArgs, tokens[index:]...)
				}
			}
			break
		}
		if !strings.HasPrefix(token, "-") || token == "-" {
			image = token
			index++
			if index < len(tokens) {
				commandArgs = append(commandArgs, tokens[index:]...)
			}
			break
		}

		// Handle combined short boolean flags such as -dit, -it, -ti.
		if !strings.HasPrefix(token, "--") && !strings.Contains(token, "=") && len(token) > 2 {
			body := token[1:]
			if isCombinedShortBooleans(body) {
				for _, ch := range body {
					switch ch {
					case 'd':
						// Detached mode is implicit in Compose.
					case 'i':
						service.StdinOpen = true
					case 't':
						service.TTY = true
					case 'P':
						addWarning("暂不支持的参数 -P，已忽略")
					case 'q':
						addWarning("暂不支持的参数 -q，已忽略")
					}
				}
				index++
				continue
			}
		}

		name, value, hasValue := splitRunFlag(token)
		flagDisplay := formatDockerRunFlagDisplay(token, name)

		if isConvertValueFlag(name) {
			if !hasValue {
				index++
				if index >= len(tokens) || strings.HasPrefix(tokens[index], "-") {
					return DockerRunConversion{}, fmt.Errorf("参数 %s 缺少取值", flagDisplay)
				}
				value = tokens[index]
			}
			switch name {
			case "name":
				rawName = strings.TrimSpace(value)
			case "p", "publish":
				if trimmed := strings.TrimSpace(value); trimmed != "" {
					service.Ports = append(service.Ports, yaml.Node{
						Kind:  yaml.ScalarNode,
						Tag:   "!!str",
						Style: yaml.DoubleQuotedStyle,
						Value: trimmed,
					})
				}
			case "v", "volume":
				recordVolume(value)
			case "mount":
				recordMount(value)
			case "e", "env":
				recordEnv(value)
			case "env-file":
				if trimmed := strings.TrimSpace(value); trimmed != "" {
					service.EnvFile = append(service.EnvFile, trimmed)
				}
			case "restart":
				service.Restart = strings.TrimSpace(value)
			case "network", "net":
				recordNetwork(value)
			case "cap-add":
				if trimmed := strings.TrimSpace(value); trimmed != "" {
					service.CapAdd = append(service.CapAdd, trimmed)
				}
			case "cap-drop":
				if trimmed := strings.TrimSpace(value); trimmed != "" {
					service.CapDrop = append(service.CapDrop, trimmed)
				}
			case "h", "hostname":
				service.Hostname = strings.TrimSpace(value)
			case "u", "user":
				service.User = strings.TrimSpace(value)
			case "w", "workdir":
				service.WorkingDir = strings.TrimSpace(value)
			case "l", "label":
				if trimmed := strings.TrimSpace(value); trimmed != "" {
					service.Labels = append(service.Labels, trimmed)
				}
			case "entrypoint":
				service.Entrypoint = value
			case "add-host":
				if trimmed := strings.TrimSpace(value); trimmed != "" {
					service.ExtraHosts = append(service.ExtraHosts, trimmed)
				}
			case "device":
				if trimmed := strings.TrimSpace(value); trimmed != "" {
					service.Devices = append(service.Devices, trimmed)
				}
			case "dns":
				if trimmed := strings.TrimSpace(value); trimmed != "" {
					service.DNS = append(service.DNS, trimmed)
				}
			case "security-opt":
				if trimmed := strings.TrimSpace(value); trimmed != "" {
					service.SecurityOpt = append(service.SecurityOpt, trimmed)
				}
			case "pid":
				service.PID = strings.TrimSpace(value)
			case "ipc":
				service.IPC = strings.TrimSpace(value)
			case "shm-size":
				service.ShmSize = strings.TrimSpace(value)
			case "tmpfs":
				if trimmed := strings.TrimSpace(value); trimmed != "" {
					service.Tmpfs = append(service.Tmpfs, trimmed)
				}
			case "expose":
				if trimmed := strings.TrimSpace(value); trimmed != "" {
					service.Expose = append(service.Expose, trimmed)
				}
			case "platform":
				service.Platform = strings.TrimSpace(value)
			}
			index++
			continue
		}

		if isConvertBoolFlag(name) {
			enabled := true
			if hasValue {
				parsed, ok := parseDockerRunBoolValue(value)
				if !ok {
					addWarning(fmt.Sprintf("参数 %s 取值无效，已忽略", flagDisplay))
					index++
					continue
				}
				enabled = parsed
			}
			switch name {
			case "d", "detach":
				// Detached mode is implicit in Compose.
			case "privileged":
				service.Privileged = enabled
			case "i", "interactive":
				service.StdinOpen = enabled
			case "t", "tty":
				service.TTY = enabled
			case "read-only":
				service.ReadOnly = enabled
			case "init":
				service.Init = enabled
			}
			index++
			continue
		}

		// Unsupported or unrecognized flags: warn by flag name only, never
		// echoing values so secrets cannot leak into warnings.
		if isKnownUnsupportedValueFlag(name) {
			if !hasValue && index+1 < len(tokens) && !strings.HasPrefix(tokens[index+1], "-") {
				index++
			}
			addWarning(fmt.Sprintf("暂不支持的参数 %s，已忽略", flagDisplay))
			index++
			continue
		}
		if isKnownUnsupportedBoolFlag(name) {
			addWarning(fmt.Sprintf("暂不支持的参数 %s，已忽略", flagDisplay))
			index++
			continue
		}

		// Truly unrecognized flag. If it has no "=value", only consume a
		// following non-flag token when another token remains after it so we
		// don't accidentally swallow the container image.
		if !hasValue && index+1 < len(tokens) && !strings.HasPrefix(tokens[index+1], "-") && index+2 < len(tokens) {
			index++
		}
		addWarning(fmt.Sprintf("未识别的参数 %s，已忽略", flagDisplay))
		index++
	}

	image = strings.TrimSpace(image)
	if image == "" {
		return DockerRunConversion{}, errors.New("docker run 命令缺少镜像名称")
	}
	if !boundedText(image, 512) {
		return DockerRunConversion{}, errors.New("docker run 镜像名称无效")
	}

	service.Image = image
	if len(commandArgs) > 0 {
		service.Command = commandArgs
	}

	var envLines []string
	for _, key := range envOrder {
		entry := envByKey[key]
		if !entry.hasValue || entry.selfRefVar {
			service.Environment = append(service.Environment, fmt.Sprintf("%s=${%s}", entry.key, entry.key))
			continue
		}
		if entry.sensitive {
			service.Environment = append(service.Environment, fmt.Sprintf("%s=${%s}", entry.key, entry.key))
			envLines = append(envLines, fmt.Sprintf("%s=%s", entry.key, formatDotEnvValue(entry.value)))
			continue
		}
		service.Environment = append(service.Environment, fmt.Sprintf("%s=%s", entry.key, entry.value))
	}

	appID := ""
	serviceName := ""
	if rawName != "" {
		if validID(rawName) {
			appID = rawName
			serviceName = rawName
		} else {
			serviceName = sanitizeServiceID(rawName)
			addWarning("--name 名称不符合应用 ID 规范（仅支持小写字母、数字和连字符），未自动填入应用 ID")
		}
	}
	if serviceName == "" {
		serviceName = deriveServiceIDFromImage(image)
	}

	doc := convertedComposeDoc{
		Services: map[string]convertedComposeService{
			serviceName: service,
		},
	}
	if len(namedVolumes) > 0 {
		doc.Volumes = make(map[string]map[string]any, len(namedVolumes))
		for vol := range namedVolumes {
			doc.Volumes[vol] = map[string]any{}
		}
	}
	if len(customNets) > 0 {
		doc.Networks = make(map[string]convertedComposeNetwork, len(customNets))
		for netName := range customNets {
			doc.Networks[netName] = convertedComposeNetwork{External: true}
		}
	}

	encoded, err := yaml.Dump(doc, yaml.WithIndent(2))
	if err != nil {
		return DockerRunConversion{}, errors.New("生成 Compose YAML 失败")
	}

	envText := ""
	if len(envLines) > 0 {
		envText = strings.Join(envLines, "\n") + "\n"
	}

	return DockerRunConversion{
		AppID:    appID,
		Compose:  string(encoded),
		Env:      envText,
		Warnings: warnings,
	}, nil
}

func normalizeDockerRunSource(source string) string {
	source = strings.TrimPrefix(source, "\ufeff")
	source = strings.ReplaceAll(source, "\r\n", "\n")
	source = strings.ReplaceAll(source, "\r", "\n")
	// Normalize trailing horizontal spaces after a line-continuation backslash
	// outside quotes and comments (common in copy-pasted docs), matching
	// splitCommand's quote, escape, and # comment state transitions.
	var out strings.Builder
	out.Grow(len(source))
	var quote rune
	escaped := false
	inToken := false
	skipComment := false
	for i := 0; i < len(source); i++ {
		ch := source[i]
		if skipComment {
			out.WriteByte(ch)
			if ch == '\n' {
				skipComment = false
			}
			continue
		}
		if escaped {
			out.WriteByte(ch)
			escaped = false
			if quote == 0 && ch != '\n' {
				inToken = true
			}
			continue
		}
		if quote != 0 {
			if ch == '\\' && quote == '"' {
				escaped = true
			} else if rune(ch) == quote {
				quote = 0
			}
			out.WriteByte(ch)
			continue
		}
		if ch == '#' && !inToken {
			skipComment = true
			out.WriteByte(ch)
			continue
		}
		if ch == '\\' {
			j := i + 1
			for j < len(source) && (source[j] == ' ' || source[j] == '\t') {
				j++
			}
			if j > i+1 && j < len(source) && source[j] == '\n' {
				out.WriteByte('\\')
				out.WriteByte('\n')
				i = j
				continue
			}
			if i+1 < len(source) && source[i+1] == '\n' {
				out.WriteByte('\\')
				out.WriteByte('\n')
				i++
				continue
			}
			escaped = true
			out.WriteByte(ch)
			continue
		}
		if ch == '\'' || ch == '"' {
			quote = rune(ch)
			inToken = true
			out.WriteByte(ch)
			continue
		}
		if ch == ' ' || ch == '\t' || ch == '\n' {
			inToken = false
			out.WriteByte(ch)
			continue
		}
		inToken = true
		out.WriteByte(ch)
	}
	return out.String()
}

func hasOnlyCommentsOrWhitespace(source string) bool {
	for _, line := range strings.Split(source, "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed != "" && !strings.HasPrefix(trimmed, "#") {
			return false
		}
	}
	return true
}

func isCombinedShortBooleans(body string) bool {
	for _, r := range body {
		switch r {
		case 'd', 'i', 't', 'P', 'q':
		default:
			return false
		}
	}
	return true
}

func isConvertValueFlag(name string) bool {
	switch name {
	case "name", "p", "publish", "v", "volume", "mount", "e", "env", "env-file",
		"restart", "network", "net", "cap-add", "cap-drop", "h", "hostname",
		"u", "user", "w", "workdir", "l", "label", "entrypoint",
		"add-host", "device", "dns", "security-opt", "pid", "ipc",
		"shm-size", "tmpfs", "expose", "platform":
		return true
	default:
		return false
	}
}

func isConvertBoolFlag(name string) bool {
	switch name {
	case "d", "detach", "privileged", "i", "interactive", "t", "tty", "read-only", "init":
		return true
	default:
		return false
	}
}

func isKnownUnsupportedValueFlag(name string) bool {
	switch name {
	case "m", "memory", "cpus", "cpu-shares", "cpu-period", "cpu-quota", "cpuset-cpus",
		"memory-swap", "memory-reservation", "kernel-memory", "oom-score-adj",
		"gpus", "log-driver", "log-opt", "runtime", "ulimit", "sysctl",
		"group-add", "health-cmd", "health-interval", "health-retries",
		"health-start-period", "health-timeout", "ip", "ip6", "mac-address",
		"network-alias", "link", "volumes-from", "cidfile", "stop-signal",
		"stop-timeout", "label-file", "blkio-weight", "pids-limit",
		"storage-opt", "userns", "uts", "cgroupns", "domainname",
		"isolation", "pull", "annotation":
		return true
	default:
		return false
	}
}

func isKnownUnsupportedBoolFlag(name string) bool {
	switch name {
	case "rm", "P", "publish-all", "q", "quiet", "sig-proxy",
		"no-healthcheck", "oom-kill-disable", "disable-content-trust":
		return true
	default:
		return false
	}
}

func formatDockerRunFlagDisplay(token, name string) string {
	if strings.HasPrefix(token, "--") {
		return "--" + name
	}
	return "-" + name
}

func parseDockerRunBoolValue(raw string) (bool, bool) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "true", "1", "yes":
		return true, true
	case "false", "0", "no":
		return false, true
	default:
		return false, false
	}
}

func formatDotEnvValue(value string) string {
	if value == "" {
		return ""
	}
	needsQuote := strings.TrimSpace(value) != value ||
		strings.ContainsAny(value, "\n\r\"'#$")
	if !needsQuote {
		return value
	}
	if !strings.ContainsAny(value, "'\n\r") {
		return "'" + value + "'"
	}
	escaped := strings.ReplaceAll(value, `\`, `\\`)
	escaped = strings.ReplaceAll(escaped, `"`, `\"`)
	escaped = strings.ReplaceAll(escaped, `$`, `\$`)
	escaped = strings.ReplaceAll(escaped, "\n", `\n`)
	escaped = strings.ReplaceAll(escaped, "\r", `\r`)
	return `"` + escaped + `"`
}

func sanitizeServiceID(raw string) string {
	lower := strings.ToLower(strings.TrimSpace(raw))
	var out strings.Builder
	prevHyphen := false
	for _, r := range lower {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			out.WriteRune(r)
			prevHyphen = false
		} else if !prevHyphen && out.Len() > 0 {
			out.WriteByte('-')
			prevHyphen = true
		}
		if out.Len() >= 64 {
			break
		}
	}
	candidate := strings.Trim(out.String(), "-")
	if validID(candidate) {
		return candidate
	}
	return "app"
}

func deriveServiceIDFromImage(image string) string {
	ref := strings.TrimSpace(image)
	if at := strings.Index(ref, "@"); at >= 0 {
		ref = ref[:at]
	}
	// Strip tag only from the final path segment (so registry:port/repo isn't cut).
	lastSlash := strings.LastIndex(ref, "/")
	segment := ref
	if lastSlash >= 0 {
		segment = ref[lastSlash+1:]
	}
	if colon := strings.Index(segment, ":"); colon >= 0 {
		segment = segment[:colon]
	}
	return sanitizeServiceID(segment)
}
