// Package reversel4 contains the control-plane mapping model for reverse L4
// tunneling: one mapping publishes an internal TCP/UDP backend through a host
// L4 rule on the entry agent and a host-managed reverse channel dialed by the
// exit agent. The plugin owns only mapping records and orchestration; the
// entry listener, channel transport, identity, and encryption stay host-owned.
package reversel4

import (
	"errors"
	"fmt"
	"net/netip"
	"slices"
	"sort"
	"strings"
	"time"

	pluginsdk "github.com/sakullla/nginx-reverse-emby/plugin-sdk/go"
)

const (
	PluginID                 = "reverse-l4"
	PluginVersion            = "0.4.0"
	DeclaredResourceGroupRef = "resource-group/reverse-l4"

	// MaxMappings bounds the durable mapping catalog.
	MaxMappings = 256
	// MaxRelayHops bounds the optional relay listener chain a mapping may
	// reference for channel path optimization.
	MaxRelayHops = 32
	// MaxBackends bounds exit-side backend targets per mapping.
	MaxBackends = pluginsdk.ChannelReverseMaxBackends
	// MaxTags bounds user metadata tags per mapping.
	MaxTags = 16
	// MaxTagLength bounds each metadata tag.
	MaxTagLength = 64
	// MaxNoteLength bounds optional user notes per mapping.
	MaxNoteLength = 512

	// mappingIDRandomBytes is the entropy used when Create mints a mapping id.
	mappingIDRandomBytes = 8
	// mappingIDAllocTries bounds unique-id retries against the in-memory catalog.
	mappingIDAllocTries = 8

	ProtocolTCP = pluginsdk.L4RuleProtocolTCP
	ProtocolUDP = pluginsdk.L4RuleProtocolUDP

	LoadBalancingFailover   = pluginsdk.ChannelReverseLBStrategyFailover
	LoadBalancingRoundRobin = pluginsdk.ChannelReverseLBStrategyRoundRobin

	// Channel connectivity states projected onto mappings.
	ChannelOnline  = "online"
	ChannelOffline = "offline"
	ChannelUnknown = "unknown"
)

var (
	ErrInvalidMapping         = errors.New("mapping is invalid")
	ErrMappingExists          = errors.New("mapping id already exists")
	ErrMappingNotFound        = errors.New("mapping is unknown")
	ErrListenConflict         = errors.New("listen endpoint conflicts with an existing mapping")
	ErrBoundExceeded          = errors.New("bounded collection limit exceeded")
	ErrHostRuntimeUnavailable = errors.New("host runtime capabilities are unavailable")
	ErrHostOperationFailed    = errors.New("host runtime operation failed")
	ErrHostRejectedRequest    = errors.New("host runtime rejected the request")
	ErrStateUnavailable       = errors.New("mapping state store is unavailable")

	// Management-page surface errors.
	ErrUnauthorized      = errors.New("mapping page authorization denied")
	ErrDeleteUnconfirmed = errors.New("delete requires the mapping id as confirmation")
	ErrOperationFailed   = errors.New("mapping operation failed")
)

// BackendTarget is one exit-side delivery endpoint.
type BackendTarget struct {
	Host string `json:"host"`
	Port int    `json:"port"`
}

// ProxyProtocolConfig configures PROXY Protocol decode on entry and/or send on bridge.
type ProxyProtocolConfig struct {
	Decode       bool     `json:"decode,omitempty"`
	Send         bool     `json:"send,omitempty"`
	TrustedPeers []string `json:"trusted_peers,omitempty"`
}

func (cfg *ProxyProtocolConfig) clone() *ProxyProtocolConfig {
	if cfg == nil {
		return nil
	}
	return &ProxyProtocolConfig{
		Decode:       cfg.Decode,
		Send:         cfg.Send,
		TrustedPeers: append([]string(nil), cfg.TrustedPeers...),
	}
}

func (cfg *ProxyProtocolConfig) isEmpty() bool {
	return cfg == nil || (!cfg.Decode && !cfg.Send && len(cfg.TrustedPeers) == 0)
}

func (cfg *ProxyProtocolConfig) equal(other *ProxyProtocolConfig) bool {
	if cfg.isEmpty() && other.isEmpty() {
		return true
	}
	if cfg.isEmpty() != other.isEmpty() {
		return false
	}
	return cfg.Decode == other.Decode &&
		cfg.Send == other.Send &&
		slices.Equal(cfg.TrustedPeers, other.TrustedPeers)
}

// IPACLConfig configures inline source IP allow/deny CIDR rules on entry.
type IPACLConfig struct {
	AllowCIDRs []string `json:"allow_cidrs,omitempty"`
	DenyCIDRs  []string `json:"deny_cidrs,omitempty"`
}

func (cfg *IPACLConfig) clone() *IPACLConfig {
	if cfg == nil {
		return nil
	}
	return &IPACLConfig{
		AllowCIDRs: append([]string(nil), cfg.AllowCIDRs...),
		DenyCIDRs:  append([]string(nil), cfg.DenyCIDRs...),
	}
}

func (cfg *IPACLConfig) isEmpty() bool {
	return cfg == nil || (len(cfg.AllowCIDRs) == 0 && len(cfg.DenyCIDRs) == 0)
}

func (cfg *IPACLConfig) equal(other *IPACLConfig) bool {
	if cfg.isEmpty() && other.isEmpty() {
		return true
	}
	if cfg.isEmpty() != other.isEmpty() {
		return false
	}
	return slices.Equal(cfg.AllowCIDRs, other.AllowCIDRs) &&
		slices.Equal(cfg.DenyCIDRs, other.DenyCIDRs)
}

// LimitsConfig configures per-rule concurrency and idle timeout bounds.
type LimitsConfig struct {
	MaxConnections     int `json:"max_connections,omitempty"`
	IdleTimeoutSeconds int `json:"idle_timeout_seconds,omitempty"`
}

func (cfg *LimitsConfig) clone() *LimitsConfig {
	if cfg == nil {
		return nil
	}
	cloned := *cfg
	return &cloned
}

func (cfg *LimitsConfig) isEmpty() bool {
	return cfg == nil || (cfg.MaxConnections == 0 && cfg.IdleTimeoutSeconds == 0)
}

func (cfg *LimitsConfig) equal(other *LimitsConfig) bool {
	if cfg.isEmpty() && other.isEmpty() {
		return true
	}
	if cfg.isEmpty() != other.isEmpty() {
		return false
	}
	return cfg.MaxConnections == other.MaxConnections &&
		cfg.IdleTimeoutSeconds == other.IdleTimeoutSeconds
}

// ruleClearFlags tracks optional host L4 rule fields cleared while a mapping
// was disabled so the next re-enable explicitly zeroes them on the existing
// host rule without sending spurious optional pointers for basic mappings.
type ruleClearFlags struct {
	ProxyProtocol bool `json:"proxy_protocol,omitempty"`
	IPACL         bool `json:"ip_acl,omitempty"`
	SNI           bool `json:"sni,omitempty"`
	AccessLog     bool `json:"access_log,omitempty"`
	Limits        bool `json:"limits,omitempty"`
}

func (flags *ruleClearFlags) clone() *ruleClearFlags {
	if flags == nil {
		return nil
	}
	cloned := *flags
	return &cloned
}

func (flags *ruleClearFlags) isEmpty() bool {
	return flags == nil || (!flags.ProxyProtocol && !flags.IPACL && !flags.SNI && !flags.AccessLog && !flags.Limits)
}

// Mapping is one user-created tunnel mapping. EntryAgentID is the publicly
// reachable agent whose host L4 rule listens; ExitAgentID is the
// outbound-only agent that dials the reverse channel and forwards to
// BackendHost:BackendPort (or Backends when multi-backend failover/LB is set).
type Mapping struct {
	ID               string               `json:"id"`
	Name             string               `json:"name,omitempty"`
	EntryAgentID     string               `json:"entry_agent_id"`
	ExitAgentID      string               `json:"exit_agent_id"`
	Protocol         string               `json:"protocol"`
	ListenHost       string               `json:"listen_host,omitempty"`
	ListenPort       int                  `json:"listen_port"`
	BackendHost      string               `json:"backend_host"`
	BackendPort      int                  `json:"backend_port"`
	Backends         []BackendTarget      `json:"backends,omitempty"`
	LoadBalancing    string               `json:"load_balancing,omitempty"`
	RelayChain       []int                `json:"relay_chain,omitempty"`
	ProxyProtocol    *ProxyProtocolConfig `json:"proxy_protocol,omitempty"`
	IPACL            *IPACLConfig         `json:"ip_acl,omitempty"`
	SNIHosts         []string             `json:"sni_hosts,omitempty"`
	SNIDefault       bool                 `json:"sni_default,omitempty"`
	AccessLogEnabled bool                 `json:"access_log_enabled,omitempty"`
	Limits           *LimitsConfig        `json:"limits,omitempty"`
	Note             string               `json:"note,omitempty"`
	Tags             []string             `json:"tags,omitempty"`
	CreatedAt        string               `json:"created_at,omitempty"`
	UpdatedAt        string               `json:"updated_at,omitempty"`
	Enabled          bool                 `json:"enabled"`
	RuleRef          string               `json:"rule_ref,omitempty"`
	SessionRef       string               `json:"session_ref,omitempty"`
	BridgeHost       string               `json:"bridge_host,omitempty"`
	BridgePort       int                  `json:"bridge_port,omitempty"`
	Revision         uint64               `json:"revision"`
	// RecoveryGeneration is a monotonic attempt counter used only to mint
	// recovery host operation ids. Zero is compatible with older snapshots
	// and is not part of the user-facing mapping specification.
	RecoveryGeneration uint64 `json:"recovery_generation,omitempty"`
	// PendingRuleClears records optional host L4 rule fields cleared during
	// disabled Update(s) so SetEnabled(true) flushes explicit zero clears.
	PendingRuleClears *ruleClearFlags `json:"pending_rule_clears,omitempty"`
}

// MappingStatus is the management-page projection of one mapping: the record
// plus the current reverse-channel connectivity and optional live telemetry.
type MappingStatus struct {
	Mapping
	ChannelState  string                                 `json:"channel_state"`
	LastError     string                                 `json:"last_error,omitempty"`
	Telemetry     *pluginsdk.ChannelReverseTelemetry     `json:"telemetry,omitempty"`
	BackendHealth *pluginsdk.ChannelReverseBackendHealth `json:"backend_health,omitempty"`
	Capabilities  *pluginsdk.ChannelReverseCapabilities  `json:"capabilities,omitempty"`
}

// ProbeResult is returned by POST /api/mappings/{id}/probe.
type ProbeResult struct {
	MappingID     string                                `json:"mapping_id"`
	ChannelState  string                                `json:"channel_state"`
	Reachable     bool                                  `json:"reachable"`
	LatencyMS     int64                                 `json:"latency_ms,omitempty"`
	Error         string                                `json:"error,omitempty"`
	CheckedAt     string                                `json:"checked_at,omitempty"`
	ActiveBackend string                                `json:"active_backend,omitempty"`
	Supported     bool                                  `json:"supported"`
	Telemetry     *pluginsdk.ChannelReverseTelemetry    `json:"telemetry,omitempty"`
	Capabilities  *pluginsdk.ChannelReverseCapabilities `json:"capabilities,omitempty"`
}

// normalize canonicalizes user-supplied optional fields while preserving
// single-backend backward compatibility.
func (mapping *Mapping) normalize() {
	if mapping == nil {
		return
	}
	mapping.ID = strings.TrimSpace(mapping.ID)
	mapping.Name = strings.TrimSpace(mapping.Name)
	mapping.EntryAgentID = strings.TrimSpace(mapping.EntryAgentID)
	mapping.ExitAgentID = strings.TrimSpace(mapping.ExitAgentID)
	mapping.Protocol = strings.ToLower(strings.TrimSpace(mapping.Protocol))
	mapping.ListenHost = strings.TrimSpace(mapping.ListenHost)
	mapping.BackendHost = strings.TrimSpace(mapping.BackendHost)
	mapping.LoadBalancing = strings.ToLower(strings.TrimSpace(mapping.LoadBalancing))
	mapping.Note = strings.TrimSpace(mapping.Note)

	if len(mapping.Backends) > 0 {
		cleaned := make([]BackendTarget, 0, len(mapping.Backends))
		for _, target := range mapping.Backends {
			cleaned = append(cleaned, BackendTarget{
				Host: strings.TrimSpace(target.Host),
				Port: target.Port,
			})
		}
		mapping.BackendHost = cleaned[0].Host
		mapping.BackendPort = cleaned[0].Port
		if len(cleaned) > 1 {
			mapping.Backends = cleaned
		} else {
			mapping.Backends = nil
		}
	}
	if len(mapping.Backends) <= 1 && mapping.LoadBalancing == LoadBalancingFailover {
		mapping.LoadBalancing = ""
	}
	if len(mapping.RelayChain) == 0 {
		mapping.RelayChain = nil
	}
	if mapping.ProxyProtocol != nil {
		peers := compactTrimmed(mapping.ProxyProtocol.TrustedPeers, false)
		mapping.ProxyProtocol = &ProxyProtocolConfig{
			Decode:       mapping.ProxyProtocol.Decode,
			Send:         mapping.ProxyProtocol.Send,
			TrustedPeers: peers,
		}
		if mapping.ProxyProtocol.isEmpty() {
			mapping.ProxyProtocol = nil
		}
	}
	if mapping.IPACL != nil {
		allow := compactTrimmed(mapping.IPACL.AllowCIDRs, false)
		deny := compactTrimmed(mapping.IPACL.DenyCIDRs, false)
		mapping.IPACL = &IPACLConfig{AllowCIDRs: allow, DenyCIDRs: deny}
		if mapping.IPACL.isEmpty() {
			mapping.IPACL = nil
		}
	}
	if len(mapping.SNIHosts) > 0 {
		mapping.SNIHosts = compactTrimmed(mapping.SNIHosts, true)
	}
	if len(mapping.SNIHosts) == 0 {
		mapping.SNIHosts = nil
	}
	if mapping.Limits != nil && mapping.Limits.isEmpty() {
		mapping.Limits = nil
	}
	if len(mapping.Tags) > 0 {
		mapping.Tags = compactUniqueTags(mapping.Tags)
	}
	if len(mapping.Tags) == 0 {
		mapping.Tags = nil
	}
}

func compactTrimmed(items []string, lowercase bool) []string {
	if len(items) == 0 {
		return nil
	}
	out := make([]string, 0, len(items))
	for _, raw := range items {
		val := strings.TrimSpace(raw)
		if val == "" {
			continue
		}
		if lowercase {
			val = strings.ToLower(val)
		}
		out = append(out, val)
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func compactUniqueTags(items []string) []string {
	out := make([]string, 0, len(items))
	seen := make(map[string]struct{}, len(items))
	for _, raw := range items {
		val := strings.TrimSpace(raw)
		if val == "" {
			continue
		}
		if _, dup := seen[val]; dup {
			continue
		}
		seen[val] = struct{}{}
		out = append(out, val)
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func (mapping Mapping) effectiveBackends() []BackendTarget {
	if len(mapping.Backends) > 0 {
		return append([]BackendTarget(nil), mapping.Backends...)
	}
	if mapping.BackendHost != "" || mapping.BackendPort != 0 {
		return []BackendTarget{{Host: mapping.BackendHost, Port: mapping.BackendPort}}
	}
	return nil
}

func (mapping Mapping) effectiveLoadBalancing() string {
	if mapping.LoadBalancing == "" {
		return LoadBalancingFailover
	}
	return mapping.LoadBalancing
}

func (mapping Mapping) hasSNI() bool {
	return len(mapping.SNIHosts) > 0 || mapping.SNIDefault
}

func (mapping Mapping) Validate() error {
	if !validMappingID(mapping.ID) {
		return fmt.Errorf("%w: id", ErrInvalidMapping)
	}
	if mapping.Name != strings.TrimSpace(mapping.Name) || len(mapping.Name) > 128 || strings.ContainsAny(mapping.Name, "\r\n\x00") {
		return fmt.Errorf("%w: name", ErrInvalidMapping)
	}
	if err := validAgentID(mapping.EntryAgentID); err != nil {
		return fmt.Errorf("%w: entry agent: %v", ErrInvalidMapping, err)
	}
	if err := validAgentID(mapping.ExitAgentID); err != nil {
		return fmt.Errorf("%w: exit agent: %v", ErrInvalidMapping, err)
	}
	if mapping.EntryAgentID == mapping.ExitAgentID {
		return fmt.Errorf("%w: entry and exit agents must differ", ErrInvalidMapping)
	}
	if mapping.Protocol != ProtocolTCP && mapping.Protocol != ProtocolUDP {
		return fmt.Errorf("%w: protocol %q is not tcp or udp", ErrInvalidMapping, mapping.Protocol)
	}
	if mapping.ListenPort <= 0 || mapping.ListenPort > 65535 {
		return fmt.Errorf("%w: listen port", ErrInvalidMapping)
	}
	if mapping.ListenHost != "" && !validHostOrIP(mapping.ListenHost) {
		return fmt.Errorf("%w: listen host must be a valid IP address or hostname", ErrInvalidMapping)
	}
	if err := (pluginsdk.L4RuleRequest{Action: pluginsdk.L4RuleActionUpdate, RuleRef: "1", ListenHost: mapping.ListenHost}).Validate(); err != nil {
		return fmt.Errorf("%w: listen host: %v", ErrInvalidMapping, err)
	}

	backends := mapping.effectiveBackends()
	if len(backends) == 0 {
		return fmt.Errorf("%w: at least one backend is required", ErrInvalidMapping)
	}
	if len(backends) > MaxBackends {
		return fmt.Errorf("%w: backends exceed limit of %d", ErrBoundExceeded, MaxBackends)
	}
	for _, target := range backends {
		if !validBackendHost(target.Host) {
			return fmt.Errorf("%w: backend host must be a valid IP address or hostname without port, scheme, path, or whitespace", ErrInvalidMapping)
		}
		if target.Port <= 0 || target.Port > 65535 {
			return fmt.Errorf("%w: backend port", ErrInvalidMapping)
		}
	}
	if len(mapping.Backends) > 0 && (mapping.BackendHost != "" || mapping.BackendPort != 0) {
		if !validBackendHost(mapping.BackendHost) {
			return fmt.Errorf("%w: backend host must be a valid IP address or hostname without port, scheme, path, or whitespace", ErrInvalidMapping)
		}
		if mapping.BackendPort <= 0 || mapping.BackendPort > 65535 {
			return fmt.Errorf("%w: backend port", ErrInvalidMapping)
		}
	}

	switch mapping.LoadBalancing {
	case "", LoadBalancingFailover, LoadBalancingRoundRobin:
	default:
		return fmt.Errorf("%w: load balancing strategy %q is unsupported", ErrInvalidMapping, mapping.LoadBalancing)
	}

	if len(mapping.RelayChain) > MaxRelayHops {
		return fmt.Errorf("%w: relay chain exceeds %d hops", ErrBoundExceeded, MaxRelayHops)
	}
	seenHops := make(map[int]struct{}, len(mapping.RelayChain))
	for _, hop := range mapping.RelayChain {
		if hop <= 0 {
			return fmt.Errorf("%w: relay chain hop", ErrInvalidMapping)
		}
		if _, dup := seenHops[hop]; dup {
			return fmt.Errorf("%w: relay chain hop %d is duplicated", ErrInvalidMapping, hop)
		}
		seenHops[hop] = struct{}{}
	}

	// Validate L4 rule extensions via the canonical SDK validator.
	sdkRule := pluginsdk.L4RuleRequest{
		Action:     pluginsdk.L4RuleActionUpdate,
		RuleRef:    "1",
		Protocol:   mapping.Protocol,
		ListenHost: mapping.ListenHost,
		ListenPort: mapping.ListenPort,
	}
	if mapping.ProxyProtocol != nil && !mapping.ProxyProtocol.isEmpty() {
		sdkRule.Tuning = &pluginsdk.L4RuleTuning{
			ProxyProtocol: pluginsdk.L4RuleProxyProtocolTuning{
				Decode:       mapping.ProxyProtocol.Decode,
				Send:         mapping.ProxyProtocol.Send,
				TrustedPeers: append([]string(nil), mapping.ProxyProtocol.TrustedPeers...),
			},
		}
	}
	if mapping.IPACL != nil && !mapping.IPACL.isEmpty() {
		sdkRule.IPACL = &pluginsdk.L4RuleIPACL{
			AllowCIDRs: append([]string(nil), mapping.IPACL.AllowCIDRs...),
			DenyCIDRs:  append([]string(nil), mapping.IPACL.DenyCIDRs...),
		}
	}
	if mapping.hasSNI() {
		hosts := append([]string(nil), mapping.SNIHosts...)
		sniDefault := mapping.SNIDefault
		sdkRule.SNIHosts = &hosts
		sdkRule.SNIDefault = &sniDefault
		sdkRule.ListenMode = "tls_sni"
	}
	if mapping.Limits != nil && !mapping.Limits.isEmpty() {
		sdkRule.Limits = &pluginsdk.L4RuleLimits{
			MaxConnections:     mapping.Limits.MaxConnections,
			IdleTimeoutSeconds: mapping.Limits.IdleTimeoutSeconds,
		}
	}
	if err := sdkRule.Validate(); err != nil {
		return fmt.Errorf("%w: %v", ErrInvalidMapping, err)
	}

	if len(mapping.Note) > MaxNoteLength || strings.ContainsRune(mapping.Note, '\x00') {
		return fmt.Errorf("%w: note exceeds %d bytes or contains null bytes", ErrInvalidMapping, MaxNoteLength)
	}
	if len(mapping.Tags) > MaxTags {
		return fmt.Errorf("%w: tags exceed limit of %d", ErrBoundExceeded, MaxTags)
	}
	for _, tag := range mapping.Tags {
		if tag == "" || tag != strings.TrimSpace(tag) || len(tag) > MaxTagLength || strings.ContainsAny(tag, "\r\n\x00") {
			return fmt.Errorf("%w: tag %q is invalid", ErrInvalidMapping, tag)
		}
	}
	if mapping.CreatedAt != "" {
		if _, err := time.Parse(time.RFC3339Nano, mapping.CreatedAt); err != nil {
			return fmt.Errorf("%w: created_at must be RFC3339", ErrInvalidMapping)
		}
	}
	if mapping.UpdatedAt != "" {
		if _, err := time.Parse(time.RFC3339Nano, mapping.UpdatedAt); err != nil {
			return fmt.Errorf("%w: updated_at must be RFC3339", ErrInvalidMapping)
		}
	}

	if mapping.RuleRef != "" && !boundedRef(mapping.RuleRef, 128) {
		return fmt.Errorf("%w: rule reference", ErrInvalidMapping)
	}
	if mapping.SessionRef != "" && !boundedRef(mapping.SessionRef, 190) {
		return fmt.Errorf("%w: session reference", ErrInvalidMapping)
	}
	if (mapping.BridgeHost == "") != (mapping.BridgePort == 0) {
		return fmt.Errorf("%w: bridge endpoint", ErrInvalidMapping)
	}
	if mapping.BridgePort < 0 || mapping.BridgePort > 65535 {
		return fmt.Errorf("%w: bridge port", ErrInvalidMapping)
	}
	return nil
}

// Clone returns a deep copy so callers cannot alias stored slices or structs.
func (mapping Mapping) Clone() Mapping {
	mapping.RelayChain = append([]int(nil), mapping.RelayChain...)
	if len(mapping.Backends) > 0 {
		mapping.Backends = append([]BackendTarget(nil), mapping.Backends...)
	}
	mapping.ProxyProtocol = mapping.ProxyProtocol.clone()
	mapping.IPACL = mapping.IPACL.clone()
	if len(mapping.SNIHosts) > 0 {
		mapping.SNIHosts = append([]string(nil), mapping.SNIHosts...)
	}
	mapping.Limits = mapping.Limits.clone()
	mapping.PendingRuleClears = mapping.PendingRuleClears.clone()
	if len(mapping.Tags) > 0 {
		mapping.Tags = append([]string(nil), mapping.Tags...)
	}
	return mapping
}

// sameHostSpec reports whether two mappings have identical host-enforced
// specifications (excluding plugin-only metadata such as Note and Tags).
func (mapping Mapping) sameHostSpec(other Mapping) bool {
	return mapping.ID == other.ID &&
		mapping.Name == other.Name &&
		mapping.EntryAgentID == other.EntryAgentID &&
		mapping.ExitAgentID == other.ExitAgentID &&
		mapping.Protocol == other.Protocol &&
		mapping.effectiveListenHost() == other.effectiveListenHost() &&
		mapping.ListenPort == other.ListenPort &&
		slices.Equal(mapping.effectiveBackends(), other.effectiveBackends()) &&
		mapping.effectiveLoadBalancing() == other.effectiveLoadBalancing() &&
		slices.Equal(mapping.RelayChain, other.RelayChain) &&
		mapping.ProxyProtocol.equal(other.ProxyProtocol) &&
		mapping.IPACL.equal(other.IPACL) &&
		slices.Equal(mapping.SNIHosts, other.SNIHosts) &&
		mapping.SNIDefault == other.SNIDefault &&
		mapping.AccessLogEnabled == other.AccessLogEnabled &&
		mapping.Limits.equal(other.Limits)
}

// sameUserSpec reports whether an update changes any user-owned mapping
// field. Nil and empty slices are equivalent on the management API.
func (mapping Mapping) sameUserSpec(other Mapping) bool {
	return mapping.sameHostSpec(other) &&
		mapping.Note == other.Note &&
		slices.Equal(mapping.Tags, other.Tags)
}

// Older mappings omitted the listen host and inherited the host L4 default.
func (mapping Mapping) effectiveListenHost() string {
	if mapping.ListenHost == "" {
		return "0.0.0.0"
	}
	return mapping.ListenHost
}

func validMappingID(value string) bool {
	if value == "" || len(value) > 64 || value[0] == '-' || value[len(value)-1] == '-' {
		return false
	}
	for _, current := range value {
		if (current < 'a' || current > 'z') && (current < '0' || current > '9') && current != '-' {
			return false
		}
	}
	return true
}

func validAgentID(value string) error {
	if !boundedRef(value, 128) {
		return errors.New("agent id must be 1-128 bytes without control characters")
	}
	return nil
}

func boundedRef(value string, maximum int) bool {
	return value != "" && len(value) <= maximum && !strings.ContainsAny(value, "\r\n\x00\t ") && value == strings.TrimSpace(value)
}

// validHostOrIP accepts a bare IPv4/IPv6 address or an RFC-style hostname
// without port suffix, brackets, scheme, path, or whitespace.
func validHostOrIP(value string) bool {
	if !boundedRef(value, 253) {
		return false
	}
	if strings.Contains(value, "://") || strings.ContainsAny(value, "/\\[]@") {
		return false
	}
	if addr, err := netip.ParseAddr(value); err == nil {
		// Reject IPv6 zone suffixes (e.g. fe80::1%eth0) on control-plane config.
		return addr.Zone() == ""
	}
	// Any remaining colon means either a malformed IPv6 or host:port.
	if strings.ContainsRune(value, ':') {
		return false
	}
	host := strings.TrimSuffix(value, ".")
	if host == "" || strings.HasPrefix(host, ".") || strings.Contains(host, "..") {
		return false
	}
	labels := strings.Split(host, ".")
	allNumeric := true
	for _, label := range labels {
		if len(label) == 0 || len(label) > 63 {
			return false
		}
		if label[0] == '-' || label[len(label)-1] == '-' {
			return false
		}
		for i := 0; i < len(label); i++ {
			c := label[i]
			isDigit := c >= '0' && c <= '9'
			isAlpha := (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
			if !isDigit && !isAlpha && c != '-' && c != '_' {
				return false
			}
			if !isDigit {
				allNumeric = false
			}
		}
	}
	// Reject dotted all-numeric strings that failed netip.ParseAddr (e.g. 999.999.999.999).
	if allNumeric {
		return false
	}
	return true
}

func validBackendHost(value string) bool {
	return validHostOrIP(value)
}

func listenHostsOverlap(left, right string) bool {
	a := strings.ToLower(strings.TrimSpace(left))
	b := strings.ToLower(strings.TrimSpace(right))
	if a == "" {
		a = "0.0.0.0"
	}
	if b == "" {
		b = "0.0.0.0"
	}
	if a == b {
		return true
	}
	if a == "0.0.0.0" {
		addr, err := netip.ParseAddr(b)
		return err != nil || addr.Is4()
	}
	if b == "0.0.0.0" {
		addr, err := netip.ParseAddr(a)
		return err != nil || addr.Is4()
	}
	if a == "::" {
		addr, err := netip.ParseAddr(b)
		return err != nil || addr.Is6()
	}
	if b == "::" {
		addr, err := netip.ParseAddr(a)
		return err != nil || addr.Is6()
	}
	return false
}

func checkListenConflict(candidate Mapping, existing []Mapping) error {
	candHost := candidate.effectiveListenHost()
	for _, other := range existing {
		if other.ID == candidate.ID {
			continue
		}
		if other.EntryAgentID != candidate.EntryAgentID ||
			other.Protocol != candidate.Protocol ||
			other.ListenPort != candidate.ListenPort {
			continue
		}
		if !listenHostsOverlap(candHost, other.effectiveListenHost()) {
			continue
		}
		// Two TCP rules on the same listener may coexist only when both use
		// TLS SNI routing with disjoint SNI hosts and at most one SNI default.
		if candidate.Protocol == ProtocolTCP && candidate.hasSNI() && other.hasSNI() {
			if candidate.SNIDefault && other.SNIDefault {
				return fmt.Errorf("%w: entry %s %s %s:%d already has a default SNI mapping (%s)",
					ErrListenConflict, candidate.EntryAgentID, candidate.Protocol, candHost, candidate.ListenPort, other.ID)
			}
			if overlap := firstOverlappingSNI(candidate.SNIHosts, other.SNIHosts); overlap != "" {
				return fmt.Errorf("%w: entry %s %s %s:%d SNI host %q is already used by mapping %s",
					ErrListenConflict, candidate.EntryAgentID, candidate.Protocol, candHost, candidate.ListenPort, overlap, other.ID)
			}
			continue
		}
		return fmt.Errorf("%w: entry %s %s %s:%d is already used by mapping %s",
			ErrListenConflict, candidate.EntryAgentID, candidate.Protocol, candHost, candidate.ListenPort, other.ID)
	}
	return nil
}

func firstOverlappingSNI(left, right []string) string {
	if len(left) == 0 || len(right) == 0 {
		return ""
	}
	seen := make(map[string]struct{}, len(right))
	for _, host := range right {
		seen[strings.ToLower(strings.TrimSuffix(strings.TrimSpace(host), "."))] = struct{}{}
	}
	for _, host := range left {
		norm := strings.ToLower(strings.TrimSuffix(strings.TrimSpace(host), "."))
		if _, ok := seen[norm]; ok {
			return host
		}
	}
	return ""
}

func parseTimestampOrZero(raw string) (time.Time, bool) {
	if raw == "" {
		return time.Time{}, false
	}
	ts, err := time.Parse(time.RFC3339Nano, raw)
	if err != nil {
		return time.Time{}, false
	}
	return ts, true
}

func sortMappings(mappings []Mapping) {
	sort.SliceStable(mappings, func(left, right int) bool {
		a, b := mappings[left], mappings[right]
		aTime, aHas := parseTimestampOrZero(a.CreatedAt)
		bTime, bHas := parseTimestampOrZero(b.CreatedAt)
		if aHas != bHas {
			// Legacy records without created_at stay ahead of newly timestamped records.
			return !aHas
		}
		if aHas && bHas && !aTime.Equal(bTime) {
			return aTime.Before(bTime)
		}
		aName := strings.ToLower(a.Name)
		bName := strings.ToLower(b.Name)
		if aName != bName {
			return aName < bName
		}
		if a.Name != b.Name {
			return a.Name < b.Name
		}
		if a.ID != b.ID {
			return a.ID < b.ID
		}
		return a.Revision < b.Revision
	})
}
