package doh

import (
	"context"
	"errors"
	"regexp"
	"sync"
	"sync/atomic"
	"time"
)

const (
	PluginID                 = "doh"
	PluginVersion            = "0.4.0"
	ProviderID               = "default"
	DNSQueryPath             = "/dns-query"
	ResolvePath              = "/resolve"
	DefaultUpstreamID        = "default"
	DefaultUpstreamEndpoint  = "https://dns.google/dns-query"
	UpstreamModeFailover     = "failover"
	UpstreamModeFastest      = "fastest"
	UpstreamModeParallel     = "parallel"
	BlockModeNXDomain        = "nxdomain"
	BlockModeZeroIP          = "zero_ip"
	MaxConfigBytes           = 1 << 20
	MaxPluginConfigBytes     = 256 * 1024
	MaxUpstreamsConfigBytes  = 16384
	MaxUpstreams             = 32
	MaxUpstreamLines         = 64
	MaxUpstreamLineBytes     = 512
	MaxUpstreamDomainBytes   = 253
	MaxDNSRequestBytes       = 4096
	MaxDNSResponseBytes      = 65535
	MaxRuleEntries           = 2048
	MaxHostIPs               = 32
	defaultRequestTimeoutMS  = 2000
	defaultUpstreamTimeoutMS = 1000
	defaultMaxConcurrency    = 8
	defaultCacheEntries      = 256
	defaultCacheBytes        = 1 << 20
	defaultMinTTLSeconds     = 1
	defaultMaxTTLSeconds     = 3600
)

var (
	ErrInvalidRequest          = errors.New("invalid DoH request")
	ErrUnsupportedMediaType    = errors.New("unsupported DNS media type")
	ErrRequestTooLarge         = errors.New("DNS request exceeds bound")
	ErrResponseTooLarge        = errors.New("DNS response exceeds bound")
	ErrInvalidDNSMessage       = errors.New("invalid DNS message")
	ErrResponseMismatch        = errors.New("DNS response does not match request")
	ErrConcurrencyExhausted    = errors.New("request concurrency exhausted")
	ErrNoHealthyUpstream       = errors.New("no healthy upstream")
	ErrUpstreamFailed          = errors.New("upstream failed")
	ErrClockUnavailable        = errors.New("monotonic clock unavailable")
	ErrCacheUnavailable        = errors.New("cache unavailable")
	ErrTypedHandlesUnavailable = errors.New("canonical typed DoH handles unavailable")
	ErrRevoked                 = errors.New("DoH generation revoked")
)

var opaqueRefPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9._:/-]{0,127}$`)

type Upstream struct {
	ID       string   `json:"id"`
	Endpoint string   `json:"endpoint"`
	Domain   string   `json:"domain,omitempty"`
	Domains  []string `json:"domains,omitempty"`
	Priority int      `json:"priority"`
	Enabled  bool     `json:"enabled"`
}

func (upstream Upstream) matchingDomains() []string {
	if len(upstream.Domains) > 0 {
		return upstream.Domains
	}
	if upstream.Domain != "" {
		return []string{upstream.Domain}
	}
	return nil
}

type PluginConfig struct {
	Upstreams         string              `json:"upstreams,omitempty"`
	UpstreamMode      string              `json:"upstream_mode,omitempty"`
	RequestTimeoutMS  *int64              `json:"request_timeout_ms,omitempty"`
	UpstreamTimeoutMS *int64              `json:"upstream_timeout_ms,omitempty"`
	MaxConcurrency    *int                `json:"max_concurrency,omitempty"`
	CacheEntries      *int                `json:"cache_entries,omitempty"`
	CacheBytes        *int                `json:"cache_bytes,omitempty"`
	MinTTLSeconds     *uint32             `json:"min_ttl_seconds,omitempty"`
	MaxTTLSeconds     *uint32             `json:"max_ttl_seconds,omitempty"`
	ECSEnabled        *bool               `json:"ecs_enabled,omitempty"`
	ECSIPv4Prefix     *uint8              `json:"ecs_ipv4_prefix,omitempty"`
	ECSIPv6Prefix     *uint8              `json:"ecs_ipv6_prefix,omitempty"`
	Hosts             map[string][]string `json:"hosts,omitempty"`
	Rewrites          map[string]string   `json:"rewrites,omitempty"`
	BlockDomains      []string            `json:"block_domains,omitempty"`
	BlockMode         string              `json:"block_mode,omitempty"`
}

type Configuration struct {
	RequestTimeoutMS  int64               `json:"request_timeout_ms"`
	UpstreamTimeoutMS int64               `json:"upstream_timeout_ms"`
	MaxConcurrency    int                 `json:"max_concurrency"`
	CacheEntries      int                 `json:"cache_entries"`
	CacheBytes        int                 `json:"cache_bytes"`
	MinTTLSeconds     uint32              `json:"min_ttl_seconds"`
	MaxTTLSeconds     uint32              `json:"max_ttl_seconds"`
	UpstreamMode      string              `json:"upstream_mode,omitempty"`
	ECSEnabled        *bool               `json:"ecs_enabled,omitempty"`
	ECSIPv4Prefix     *uint8              `json:"ecs_ipv4_prefix,omitempty"`
	ECSIPv6Prefix     *uint8              `json:"ecs_ipv6_prefix,omitempty"`
	Hosts             map[string][]string `json:"hosts,omitempty"`
	Rewrites          map[string]string   `json:"rewrites,omitempty"`
	BlockDomains      []string            `json:"block_domains,omitempty"`
	BlockMode         string              `json:"block_mode,omitempty"`
	Upstreams         []Upstream          `json:"upstreams"`

	ttlConfigured bool
}

func ConfigurationFromPlugin(config PluginConfig) Configuration {
	configuration, err := configurationFromPluginErr(config)
	if err != nil {
		return Configuration{}
	}
	return configuration
}

func configurationFromPluginErr(config PluginConfig) (Configuration, error) {
	if len(config.Upstreams) > MaxUpstreamsConfigBytes {
		return Configuration{}, ErrInvalidRequest
	}
	if config.RequestTimeoutMS != nil && (*config.RequestTimeoutMS < 100 || *config.RequestTimeoutMS > 10000) {
		return Configuration{}, ErrInvalidRequest
	}
	if config.UpstreamTimeoutMS != nil && (*config.UpstreamTimeoutMS < 50 || *config.UpstreamTimeoutMS > 10000) {
		return Configuration{}, ErrInvalidRequest
	}
	if config.MaxConcurrency != nil && (*config.MaxConcurrency < 1 || *config.MaxConcurrency > 256) {
		return Configuration{}, ErrInvalidRequest
	}
	if config.CacheEntries != nil && (*config.CacheEntries < 1 || *config.CacheEntries > 4096) {
		return Configuration{}, ErrInvalidRequest
	}
	if config.CacheBytes != nil && (*config.CacheBytes < MaxDNSResponseBytes || *config.CacheBytes > 64<<20) {
		return Configuration{}, ErrInvalidRequest
	}
	upstreams, err := parseUpstreamText(config.Upstreams)
	if err != nil {
		return Configuration{}, err
	}
	configuration := Configuration{
		UpstreamMode: config.UpstreamMode,
		Upstreams:    upstreams,
		BlockMode:    config.BlockMode,
	}
	if config.RequestTimeoutMS != nil {
		configuration.RequestTimeoutMS = *config.RequestTimeoutMS
	}
	if config.UpstreamTimeoutMS != nil {
		configuration.UpstreamTimeoutMS = *config.UpstreamTimeoutMS
	}
	if config.MaxConcurrency != nil {
		configuration.MaxConcurrency = *config.MaxConcurrency
	}
	if config.CacheEntries != nil {
		configuration.CacheEntries = *config.CacheEntries
	}
	if config.CacheBytes != nil {
		configuration.CacheBytes = *config.CacheBytes
	}
	if config.MinTTLSeconds != nil || config.MaxTTLSeconds != nil {
		configuration.ttlConfigured = true
		if config.MinTTLSeconds != nil {
			configuration.MinTTLSeconds = *config.MinTTLSeconds
		} else {
			configuration.MinTTLSeconds = defaultMinTTLSeconds
		}
		if config.MaxTTLSeconds != nil {
			configuration.MaxTTLSeconds = *config.MaxTTLSeconds
		} else {
			configuration.MaxTTLSeconds = defaultMaxTTLSeconds
		}
	}
	if config.ECSEnabled != nil {
		value := *config.ECSEnabled
		configuration.ECSEnabled = &value
	}
	if config.ECSIPv4Prefix != nil {
		value := *config.ECSIPv4Prefix
		configuration.ECSIPv4Prefix = &value
	}
	if config.ECSIPv6Prefix != nil {
		value := *config.ECSIPv6Prefix
		configuration.ECSIPv6Prefix = &value
	}
	if len(config.Hosts) > 0 {
		configuration.Hosts = make(map[string][]string, len(config.Hosts))
		for k, v := range config.Hosts {
			configuration.Hosts[k] = append([]string(nil), v...)
		}
	}
	if len(config.Rewrites) > 0 {
		configuration.Rewrites = make(map[string]string, len(config.Rewrites))
		for k, v := range config.Rewrites {
			configuration.Rewrites[k] = v
		}
	}
	if len(config.BlockDomains) > 0 {
		configuration.BlockDomains = append([]string(nil), config.BlockDomains...)
	}
	configuration = applyConfigurationDefaults(configuration)
	if err := configuration.Validate(); err != nil {
		return Configuration{}, err
	}
	return configuration, nil
}

func applyConfigurationDefaults(configuration Configuration) Configuration {
	if configuration.RequestTimeoutMS == 0 {
		configuration.RequestTimeoutMS = defaultRequestTimeoutMS
	}
	if configuration.UpstreamTimeoutMS == 0 {
		configuration.UpstreamTimeoutMS = defaultUpstreamTimeoutMS
		if configuration.UpstreamTimeoutMS > configuration.RequestTimeoutMS {
			configuration.UpstreamTimeoutMS = configuration.RequestTimeoutMS
		}
	}
	if configuration.MaxConcurrency == 0 {
		configuration.MaxConcurrency = defaultMaxConcurrency
	}
	if configuration.CacheEntries == 0 {
		configuration.CacheEntries = defaultCacheEntries
	}
	if configuration.CacheBytes == 0 {
		configuration.CacheBytes = defaultCacheBytes
	}
	if !configuration.ttlConfigured && configuration.MinTTLSeconds == 0 && configuration.MaxTTLSeconds == 0 {
		configuration.MinTTLSeconds = defaultMinTTLSeconds
		configuration.MaxTTLSeconds = defaultMaxTTLSeconds
	}
	if configuration.UpstreamMode == "" {
		configuration.UpstreamMode = UpstreamModeFailover
	}
	if configuration.BlockMode == "" {
		configuration.BlockMode = BlockModeNXDomain
	}
	if len(configuration.Upstreams) == 0 {
		configuration.Upstreams = []Upstream{{
			ID:       DefaultUpstreamID,
			Endpoint: DefaultUpstreamEndpoint,
			Enabled:  true,
		}}
	}
	return configuration
}

func (configuration Configuration) ecsEnabled() bool {
	if configuration.ECSEnabled == nil {
		return true
	}
	return *configuration.ECSEnabled
}

func (configuration Configuration) ecsIPv4Prefix() uint8 {
	if configuration.ECSIPv4Prefix == nil {
		return defaultECSv4Prefix
	}
	return *configuration.ECSIPv4Prefix
}

func (configuration Configuration) ecsIPv6Prefix() uint8 {
	if configuration.ECSIPv6Prefix == nil {
		return defaultECSv6Prefix
	}
	return *configuration.ECSIPv6Prefix
}

func (configuration Configuration) upstreamMode() string {
	if configuration.UpstreamMode == "" {
		return UpstreamModeFailover
	}
	return configuration.UpstreamMode
}

func (configuration Configuration) blockMode() string {
	if configuration.BlockMode == "" {
		return BlockModeNXDomain
	}
	return configuration.BlockMode
}

func (configuration Configuration) Validate() error {
	if configuration.RequestTimeoutMS < 1 || configuration.RequestTimeoutMS > 10000 || configuration.UpstreamTimeoutMS < 1 || configuration.UpstreamTimeoutMS > configuration.RequestTimeoutMS ||
		configuration.MaxConcurrency < 1 || configuration.MaxConcurrency > 256 || configuration.CacheEntries < 1 || configuration.CacheEntries > 4096 ||
		configuration.CacheBytes < MaxDNSResponseBytes || configuration.CacheBytes > 64<<20 || configuration.MinTTLSeconds > configuration.MaxTTLSeconds || configuration.MaxTTLSeconds > 86400 ||
		len(configuration.Upstreams) > MaxUpstreams {
		return ErrInvalidRequest
	}
	switch configuration.UpstreamMode {
	case "", UpstreamModeFailover, UpstreamModeFastest, UpstreamModeParallel:
	default:
		return ErrInvalidRequest
	}
	switch configuration.BlockMode {
	case "", BlockModeNXDomain, BlockModeZeroIP:
	default:
		return ErrInvalidRequest
	}
	if configuration.ECSIPv4Prefix != nil && *configuration.ECSIPv4Prefix > 32 {
		return ErrInvalidRequest
	}
	if configuration.ECSIPv6Prefix != nil && *configuration.ECSIPv6Prefix > 128 {
		return ErrInvalidRequest
	}
	seen := make(map[string]struct{}, len(configuration.Upstreams))
	for _, upstream := range configuration.Upstreams {
		if !opaqueRefPattern.MatchString(upstream.ID) || len(upstream.Endpoint) == 0 || len(upstream.Endpoint) > MaxUpstreamLineBytes || len(upstream.Domain) > MaxUpstreamDomainBytes || upstream.Priority < -1000 || upstream.Priority > 1000 {
			return ErrInvalidRequest
		}
		for _, d := range upstream.Domains {
			if len(d) == 0 || len(d) > MaxUpstreamDomainBytes {
				return ErrInvalidRequest
			}
		}
		if _, exists := seen[upstream.ID]; exists {
			return ErrInvalidRequest
		}
		seen[upstream.ID] = struct{}{}
	}
	if _, err := compileStaticRules(configuration.Hosts, configuration.Rewrites, configuration.BlockDomains, configuration.blockMode()); err != nil {
		return err
	}
	return nil
}

func (configuration Configuration) orderedUpstreams() []Upstream {
	return append([]Upstream(nil), configuration.Upstreams...)
}

func (configuration Configuration) upstreamsForName(qname string) []Upstream {
	qname = normalizeDomain(qname)
	bestLen := 0
	var matched []Upstream
	for _, upstream := range configuration.Upstreams {
		if !upstream.Enabled {
			continue
		}
		domains := upstream.matchingDomains()
		if len(domains) == 0 {
			continue
		}
		longestForUpstream := 0
		for _, d := range domains {
			if domainMatches(qname, d) && len(d) > longestForUpstream {
				longestForUpstream = len(d)
			}
		}
		if longestForUpstream == 0 {
			continue
		}
		if longestForUpstream > bestLen {
			bestLen = longestForUpstream
			matched = matched[:0]
		}
		if longestForUpstream == bestLen {
			matched = append(matched, upstream)
		}
	}
	if len(matched) > 0 {
		return matched
	}
	var defaults []Upstream
	for _, upstream := range configuration.Upstreams {
		if upstream.Enabled && len(upstream.matchingDomains()) == 0 {
			defaults = append(defaults, upstream)
		}
	}
	return defaults
}

type HTTPRequest struct {
	Method, Query, ContentType, Accept, Forwarded string
	Body                                          []byte
}

type HTTPResponse struct {
	Status, ContentType string
	Body                []byte
	CacheHit            bool
	TTL                 uint32
	CacheControl        string
}

type ResolveRequest struct {
	Endpoint   string
	DNSMessage []byte
	MaxBytes   int
}

type Resolver interface {
	Resolve(context.Context, ResolveRequest) ([]byte, error)
}

type ResolverFunc func(context.Context, ResolveRequest) ([]byte, error)

func (function ResolverFunc) Resolve(ctx context.Context, request ResolveRequest) ([]byte, error) {
	return function(ctx, request)
}

type MonotonicClock interface {
	Now(context.Context) (uint64, error)
}

type MonotonicClockFunc func(context.Context) (uint64, error)

func (function MonotonicClockFunc) Now(ctx context.Context) (uint64, error) { return function(ctx) }

type processClock struct {
	origin time.Time
}

func newProcessClock() processClock {
	return processClock{origin: time.Now()}
}

func (clock processClock) Now(context.Context) (uint64, error) {
	elapsed := time.Since(clock.origin)
	if elapsed < 0 {
		return 0, ErrClockUnavailable
	}
	return uint64(elapsed), nil
}

type CacheEntry struct {
	Response  []byte
	StoredAt  uint64
	ExpiresAt uint64
}

type Cache interface {
	Get(context.Context, string, uint64) (CacheEntry, bool, error)
	Put(context.Context, string, CacheEntry) error
	Reset(context.Context, string) error
}

type RuntimeAdapters struct {
	Resolver Resolver
	Clock    MonotonicClock
	Cache    Cache
}

func (runtime RuntimeAdapters) withDefaults(configuration Configuration) RuntimeAdapters {
	if runtime.Cache == nil {
		runtime.Cache = NewMemoryCache(configuration.CacheEntries, configuration.CacheBytes)
	}
	if runtime.Clock == nil {
		runtime.Clock = newProcessClock()
	}
	if runtime.Resolver == nil {
		runtime.Resolver = newHTTPUpstreamResolver()
	}
	return runtime
}

type UpstreamStatus struct {
	ID, Result string
	Failures   uint64
}

type upstreamHealth struct {
	consecutiveFailures uint64
	backoffUntilNS      uint64
	ewmaNS              uint64
	measured            bool
}

type Service struct {
	configuration  Configuration
	runtime        RuntimeAdapters
	rules          *staticRuleEngine
	semaphore      chan struct{}
	live           atomic.Bool
	requestCtx     context.Context
	requestCancel  context.CancelFunc
	requestMu      sync.Mutex
	requestCount   uint64
	requestZero    chan struct{}
	leaseMu        sync.RWMutex
	requestLease   func(context.Context, HTTPRequest) (HTTPResponse, error)
	closeOnce      sync.Once
	closeDone      chan struct{}
	closeMu        sync.Mutex
	closeErr       error
	statusMu       sync.Mutex
	statuses       []UpstreamStatus
	health         map[string]*upstreamHealth
	fastestCounter atomic.Uint64
	clockMu        sync.Mutex
	flightMu       sync.Mutex
	flights        map[string]*lookupFlight
	lastNow        uint64
}

func requestTimeout(configuration Configuration) time.Duration {
	return time.Duration(configuration.RequestTimeoutMS) * time.Millisecond
}

func upstreamTimeout(configuration Configuration) time.Duration {
	return time.Duration(configuration.UpstreamTimeoutMS) * time.Millisecond
}
