package dockerapp

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
)

const (
	ComposeVarStatusDefined         = "defined"
	ComposeVarStatusDefaulted       = "defaulted"
	ComposeVarStatusMissingRequired = "missing_required"
	ComposeVarStatusMissingOptional = "missing_optional"
)

// ComposeVariable describes one ${...} variable reference discovered in a
// Compose document and how it resolves against a provided .env document.
// Values from .env are never copied onto ComposeVariable.
type ComposeVariable struct {
	Name      string `json:"name"`
	Status    string `json:"status"`
	Default   string `json:"default,omitempty"`
	Message   string `json:"message,omitempty"`
	Sensitive bool   `json:"sensitive,omitempty"`
}

var (
	requiredComposeVariablePattern = regexp.MustCompile(`\$\{([A-Za-z_][A-Za-z0-9_]*)(:\?|\?)([^}]*)\}`)
	composeVariablePattern         = regexp.MustCompile(`\$\{([A-Za-z_][A-Za-z0-9_]*)(?:(:\-|\-|:\?|\?)([^}]*))?\}`)
)

func isEscapedComposeInterpolation(text string, dollarIndex int) bool {
	count := 0
	for index := dollarIndex - 1; index >= 0 && text[index] == '$'; index-- {
		count++
	}
	return count%2 == 1
}

func validateRequiredComposeVariables(compose, environment string) error {
	values := parseComposeEnvironment(environment)
	compose = composeInterpolationText(compose)
	for _, match := range requiredComposeVariablePattern.FindAllStringSubmatchIndex(compose, -1) {
		if isEscapedComposeInterpolation(compose, match[0]) {
			continue
		}
		name := compose[match[2]:match[3]]
		operator := compose[match[4]:match[5]]
		value, found := values[name]
		if found && (operator == "?" || value != "") {
			continue
		}
		message := strings.TrimSpace(compose[match[6]:match[7]])
		if message == "" {
			message = name + " is required"
		}
		return fmt.Errorf("%w: %s: %s", ErrMissingComposeVariable, name, message)
	}
	return nil
}

// AnalyzeComposeVariables parses ${VAR}, ${VAR:-default}, ${VAR-default},
// ${VAR:?msg}, and ${VAR?msg} references in compose and classifies each unique
// variable against environment.
func AnalyzeComposeVariables(compose, environment string) []ComposeVariable {
	if strings.TrimSpace(compose) == "" {
		return nil
	}
	values := parseComposeEnvironment(environment)
	text := composeInterpolationText(compose)
	matches := composeVariablePattern.FindAllStringSubmatchIndex(text, -1)
	if len(matches) == 0 {
		return nil
	}
	byName := make(map[string]ComposeVariable)
	for _, match := range matches {
		if isEscapedComposeInterpolation(text, match[0]) {
			continue
		}
		name := text[match[2]:match[3]]
		operator := ""
		if match[4] >= 0 && match[5] >= 0 {
			operator = text[match[4]:match[5]]
		}
		arg := ""
		if match[6] >= 0 && match[7] >= 0 {
			arg = text[match[6]:match[7]]
		}
		value, found := values[name]
		candidate := ComposeVariable{
			Name:      name,
			Sensitive: sensitiveEnvironmentName(name),
		}
		switch operator {
		case ":?":
			candidate.Message = strings.TrimSpace(arg)
			if found && value != "" {
				candidate.Status = ComposeVarStatusDefined
			} else {
				candidate.Status = ComposeVarStatusMissingRequired
			}
		case "?":
			candidate.Message = strings.TrimSpace(arg)
			if found {
				candidate.Status = ComposeVarStatusDefined
			} else {
				candidate.Status = ComposeVarStatusMissingRequired
			}
		case ":-":
			candidate.Default = arg
			if found && value != "" {
				candidate.Status = ComposeVarStatusDefined
			} else {
				candidate.Status = ComposeVarStatusDefaulted
			}
		case "-":
			candidate.Default = arg
			if found {
				candidate.Status = ComposeVarStatusDefined
			} else {
				candidate.Status = ComposeVarStatusDefaulted
			}
		default:
			if found {
				candidate.Status = ComposeVarStatusDefined
			} else {
				candidate.Status = ComposeVarStatusMissingOptional
			}
		}

		existing, exists := byName[name]
		if !exists {
			if len(byName) >= MaxCollectionItems {
				continue
			}
			byName[name] = candidate
			continue
		}
		if composeVarStatusRank(candidate.Status) > composeVarStatusRank(existing.Status) {
			existing.Status = candidate.Status
		}
		if existing.Default == "" && candidate.Default != "" {
			existing.Default = candidate.Default
		}
		if existing.Message == "" && candidate.Message != "" {
			existing.Message = candidate.Message
		}
		byName[name] = existing
	}
	if len(byName) == 0 {
		return nil
	}
	result := make([]ComposeVariable, 0, len(byName))
	for _, item := range byName {
		result = append(result, item)
	}
	sort.Slice(result, func(i, j int) bool {
		return result[i].Name < result[j].Name
	})
	return result
}

func composeVarStatusRank(status string) int {
	switch status {
	case ComposeVarStatusMissingRequired:
		return 4
	case ComposeVarStatusMissingOptional:
		return 3
	case ComposeVarStatusDefaulted:
		return 2
	case ComposeVarStatusDefined:
		return 1
	default:
		return 0
	}
}

// interpolateComposePortValue resolves ${VAR}, ${VAR:-default}, and
// ${VAR-default} references within a single Compose port mapping string so
// pre-flight port-conflict checks can catch parameterized host ports.
func interpolateComposePortValue(raw string, env map[string]string) string {
	if !strings.Contains(raw, "${") {
		return raw
	}
	matches := composeVariablePattern.FindAllStringSubmatchIndex(raw, -1)
	if len(matches) == 0 {
		return raw
	}
	var out strings.Builder
	cursor := 0
	for _, match := range matches {
		if isEscapedComposeInterpolation(raw, match[0]) {
			continue
		}
		out.WriteString(raw[cursor:match[0]])
		name := raw[match[2]:match[3]]
		operator := ""
		if match[4] >= 0 && match[5] >= 0 {
			operator = raw[match[4]:match[5]]
		}
		arg := ""
		if match[6] >= 0 && match[7] >= 0 {
			arg = raw[match[6]:match[7]]
		}
		value, found := env[name]
		switch operator {
		case ":-":
			if found && value != "" {
				out.WriteString(value)
			} else {
				out.WriteString(arg)
			}
		case "-":
			if found {
				out.WriteString(value)
			} else {
				out.WriteString(arg)
			}
		case ":?", "?":
			if found {
				out.WriteString(value)
			}
		default:
			if found {
				out.WriteString(value)
			}
		}
		cursor = match[1]
	}
	out.WriteString(raw[cursor:])
	return out.String()
}

func composeInterpolationText(document string) string {
	lines := strings.Split(strings.ReplaceAll(document, "\r\n", "\n"), "\n")
	for index, line := range lines {
		if strings.HasPrefix(strings.TrimSpace(line), "#") {
			lines[index] = ""
		}
	}
	return strings.Join(lines, "\n")
}

func parseComposeEnvironment(document string) map[string]string {
	values := map[string]string{}
	for _, line := range strings.Split(strings.ReplaceAll(document, "\r\n", "\n"), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		line = strings.TrimSpace(strings.TrimPrefix(line, "export "))
		name, value, found := strings.Cut(line, "=")
		name = strings.TrimSpace(name)
		if !found || !validComposeVariableName(name) {
			continue
		}
		values[name] = unquoteDotEnvValue(strings.TrimSpace(value))
	}
	return values
}

func unquoteDotEnvValue(value string) string {
	if len(value) >= 2 {
		if value[0] == '\'' && value[len(value)-1] == '\'' && !strings.ContainsRune(value[1:len(value)-1], '\'') {
			return value[1 : len(value)-1]
		}
		if value[0] == '"' && value[len(value)-1] == '"' {
			inner := value[1 : len(value)-1]
			if !hasUnescapedDoubleQuote(inner) {
				return unescapeDotEnvDoubleQuoted(inner)
			}
		}
	}
	return value
}

func unescapeDotEnvDoubleQuoted(inner string) string {
	if !strings.ContainsRune(inner, '\\') {
		return inner
	}
	var out strings.Builder
	out.Grow(len(inner))
	for i := 0; i < len(inner); i++ {
		if inner[i] == '\\' && i+1 < len(inner) {
			i++
			switch inner[i] {
			case '"', '$', '\\':
				out.WriteByte(inner[i])
			case 'n':
				out.WriteByte('\n')
			case 'r':
				out.WriteByte('\r')
			default:
				out.WriteByte('\\')
				out.WriteByte(inner[i])
			}
			continue
		}
		out.WriteByte(inner[i])
	}
	return out.String()
}

func hasUnescapedDoubleQuote(value string) bool {
	escaped := false
	for _, r := range value {
		if escaped {
			escaped = false
			continue
		}
		if r == '\\' {
			escaped = true
			continue
		}
		if r == '"' {
			return true
		}
	}
	return false
}

func validComposeVariableName(value string) bool {
	if value == "" {
		return false
	}
	for index, current := range value {
		if current == '_' || current >= 'A' && current <= 'Z' || current >= 'a' && current <= 'z' || index > 0 && current >= '0' && current <= '9' {
			continue
		}
		return false
	}
	return true
}
