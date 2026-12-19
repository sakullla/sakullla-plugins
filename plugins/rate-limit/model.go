package ratelimit

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"

	pluginsdk "github.com/sakullla/nginx-reverse-emby/plugin-sdk/go"
)

const (
	PluginID      = "rate-limit"
	PluginVersion = "0.3.2"

	MinMaxKeys     uint32 = 1
	MaxMaxKeys     uint32 = 65_536
	DefaultMaxKeys uint32 = 4_096

	MinEmissionIntervalNS uint64 = 1
	MaxEmissionIntervalNS uint64 = 3_600_000_000_000
	MinBurst              uint32 = 1
	MaxBurst              uint32 = 1_000_000

	DefaultHTTPSourceIntervalNS uint64 = 100_000_000
	DefaultHTTPSourceBurst      uint32 = 20
	DefaultHTTPGlobalIntervalNS uint64 = 10_000_000
	DefaultHTTPGlobalBurst      uint32 = 200
	DefaultL4SourceIntervalNS   uint64 = 200_000_000
	DefaultL4SourceBurst        uint32 = 10
)

var (
	ErrInvalidConfig = errors.New("invalid rate-limit configuration")
	ErrUnauthorized  = errors.New("unauthorized rate-limit request")
	ErrUnavailable   = errors.New("rate-limit control plane unavailable")
	ErrAgentRequired = errors.New("valid agent_id is required")
)

type BucketSpec struct {
	EmissionIntervalNS uint64 `json:"emission_interval_ns"`
	Burst              uint32 `json:"burst"`
}

func (spec BucketSpec) Validate() error {
	if spec.EmissionIntervalNS < MinEmissionIntervalNS || spec.EmissionIntervalNS > MaxEmissionIntervalNS {
		return fmt.Errorf("%w: emission_interval_ns %d out of range [%d, %d]", ErrInvalidConfig, spec.EmissionIntervalNS, MinEmissionIntervalNS, MaxEmissionIntervalNS)
	}
	if spec.Burst < MinBurst || spec.Burst > MaxBurst {
		return fmt.Errorf("%w: burst %d out of range [%d, %d]", ErrInvalidConfig, spec.Burst, MinBurst, MaxBurst)
	}
	if spec.Burst > 1 && spec.EmissionIntervalNS > math.MaxUint64/uint64(spec.Burst-1) {
		return fmt.Errorf("%w: bucket tolerance overflows uint64", ErrInvalidConfig)
	}
	return nil
}

type GlobalBucketConfig struct {
	Enabled            bool   `json:"enabled"`
	EmissionIntervalNS uint64 `json:"emission_interval_ns"`
	Burst              uint32 `json:"burst"`
}

func (cfg GlobalBucketConfig) Spec() BucketSpec {
	return BucketSpec{
		EmissionIntervalNS: cfg.EmissionIntervalNS,
		Burst:              cfg.Burst,
	}
}

func (cfg GlobalBucketConfig) Validate() error {
	return cfg.Spec().Validate()
}

type HTTPRateConfig struct {
	Source BucketSpec         `json:"source"`
	Global GlobalBucketConfig `json:"global"`
}

type L4RateConfig struct {
	Source BucketSpec `json:"source"`
}

type Configuration struct {
	Enabled bool           `json:"enabled"`
	MaxKeys uint32         `json:"max_keys"`
	HTTP    HTTPRateConfig `json:"http"`
	L4      L4RateConfig   `json:"l4"`
}

func DefaultConfiguration() Configuration {
	return Configuration{
		Enabled: true,
		MaxKeys: DefaultMaxKeys,
		HTTP: HTTPRateConfig{
			Source: BucketSpec{
				EmissionIntervalNS: DefaultHTTPSourceIntervalNS,
				Burst:              DefaultHTTPSourceBurst,
			},
			Global: GlobalBucketConfig{
				Enabled:            false,
				EmissionIntervalNS: DefaultHTTPGlobalIntervalNS,
				Burst:              DefaultHTTPGlobalBurst,
			},
		},
		L4: L4RateConfig{
			Source: BucketSpec{
				EmissionIntervalNS: DefaultL4SourceIntervalNS,
				Burst:              DefaultL4SourceBurst,
			},
		},
	}
}

func (cfg Configuration) Validate() error {
	if cfg.MaxKeys < MinMaxKeys || cfg.MaxKeys > MaxMaxKeys {
		return fmt.Errorf("%w: max_keys %d out of range [%d, %d]", ErrInvalidConfig, cfg.MaxKeys, MinMaxKeys, MaxMaxKeys)
	}
	if err := cfg.HTTP.Source.Validate(); err != nil {
		return err
	}
	if err := cfg.HTTP.Global.Validate(); err != nil {
		return err
	}
	if err := cfg.L4.Source.Validate(); err != nil {
		return err
	}
	return nil
}

// cloneConfiguration returns an independent copy of Configuration.
// Configuration contains only scalar value fields, so value copy is O(1) with zero allocations.
func cloneConfiguration(cfg Configuration) Configuration {
	return cfg
}

type rawBucketSpec struct {
	EmissionIntervalNS *uint64 `json:"emission_interval_ns"`
	Burst              *uint32 `json:"burst"`
}

type rawGlobalBucketConfig struct {
	Enabled            *bool   `json:"enabled"`
	EmissionIntervalNS *uint64 `json:"emission_interval_ns"`
	Burst              *uint32 `json:"burst"`
}

type rawHTTPRateConfig struct {
	Source *rawBucketSpec         `json:"source"`
	Global *rawGlobalBucketConfig `json:"global"`
}

type rawL4RateConfig struct {
	Source *rawBucketSpec `json:"source"`
}

type rawConfiguration struct {
	Enabled *bool              `json:"enabled"`
	MaxKeys *uint32            `json:"max_keys"`
	HTTP    *rawHTTPRateConfig `json:"http"`
	L4      *rawL4RateConfig   `json:"l4"`
}

// ParseConfiguration parses a rate-limit configuration JSON payload.
// Empty input returns DefaultConfiguration(); omitted top-level fields default
// to DefaultConfiguration() (matching the Rust WASM guest parser), while any
// provided nested section must include all required fields and unknown fields
// are rejected.
func ParseConfiguration(raw []byte) (Configuration, error) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 {
		return DefaultConfiguration(), nil
	}
	return parseConfiguration(trimmed, false)
}

// ParseStrictConfiguration parses a full rate-limit configuration JSON object
// enforcing all required fields from config.schema.json.
func ParseStrictConfiguration(raw []byte) (Configuration, error) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 {
		return Configuration{}, fmt.Errorf("%w: empty payload", ErrInvalidConfig)
	}
	return parseConfiguration(trimmed, true)
}

func parseConfiguration(trimmed []byte, requireAllTopLevel bool) (Configuration, error) {
	if trimmed[0] != '{' {
		return Configuration{}, fmt.Errorf("%w: configuration must be a JSON object", ErrInvalidConfig)
	}
	var decoded rawConfiguration
	if err := decodeStrictJSON(trimmed, &decoded); err != nil {
		return Configuration{}, err
	}
	cfg := DefaultConfiguration()
	if decoded.Enabled != nil {
		cfg.Enabled = *decoded.Enabled
	} else if requireAllTopLevel {
		return Configuration{}, fmt.Errorf("%w: missing enabled", ErrInvalidConfig)
	}
	if decoded.MaxKeys != nil {
		cfg.MaxKeys = *decoded.MaxKeys
	} else if requireAllTopLevel {
		return Configuration{}, fmt.Errorf("%w: missing max_keys", ErrInvalidConfig)
	}
	if decoded.HTTP != nil {
		httpCfg, err := decodeRawHTTP(decoded.HTTP)
		if err != nil {
			return Configuration{}, err
		}
		cfg.HTTP = httpCfg
	} else if requireAllTopLevel {
		return Configuration{}, fmt.Errorf("%w: missing http", ErrInvalidConfig)
	}
	if decoded.L4 != nil {
		l4Cfg, err := decodeRawL4(decoded.L4)
		if err != nil {
			return Configuration{}, err
		}
		cfg.L4 = l4Cfg
	} else if requireAllTopLevel {
		return Configuration{}, fmt.Errorf("%w: missing l4", ErrInvalidConfig)
	}
	if err := cfg.Validate(); err != nil {
		return Configuration{}, err
	}
	return cfg, nil
}

func decodeRawHTTP(raw *rawHTTPRateConfig) (HTTPRateConfig, error) {
	if raw == nil || raw.Source == nil || raw.Global == nil {
		return HTTPRateConfig{}, fmt.Errorf("%w: http requires source and global", ErrInvalidConfig)
	}
	source, err := decodeRawBucket(raw.Source)
	if err != nil {
		return HTTPRateConfig{}, err
	}
	if raw.Global.Enabled == nil || raw.Global.EmissionIntervalNS == nil || raw.Global.Burst == nil {
		return HTTPRateConfig{}, fmt.Errorf("%w: http.global requires enabled, emission_interval_ns, and burst", ErrInvalidConfig)
	}
	return HTTPRateConfig{
		Source: source,
		Global: GlobalBucketConfig{
			Enabled:            *raw.Global.Enabled,
			EmissionIntervalNS: *raw.Global.EmissionIntervalNS,
			Burst:              *raw.Global.Burst,
		},
	}, nil
}

func decodeRawL4(raw *rawL4RateConfig) (L4RateConfig, error) {
	if raw == nil || raw.Source == nil {
		return L4RateConfig{}, fmt.Errorf("%w: l4 requires source", ErrInvalidConfig)
	}
	source, err := decodeRawBucket(raw.Source)
	if err != nil {
		return L4RateConfig{}, err
	}
	return L4RateConfig{Source: source}, nil
}

func decodeRawBucket(raw *rawBucketSpec) (BucketSpec, error) {
	if raw == nil || raw.EmissionIntervalNS == nil || raw.Burst == nil {
		return BucketSpec{}, fmt.Errorf("%w: bucket requires emission_interval_ns and burst", ErrInvalidConfig)
	}
	return BucketSpec{
		EmissionIntervalNS: *raw.EmissionIntervalNS,
		Burst:              *raw.Burst,
	}, nil
}

func decodeStrictJSON(raw []byte, target any) error {
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		return fmt.Errorf("%w: %v", ErrInvalidConfig, err)
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return fmt.Errorf("%w: trailing JSON content", ErrInvalidConfig)
	}
	return nil
}

func validAgentID(value string) bool {
	return pluginsdk.ValidatePolicyIdentity(value) == nil
}

type Preset struct {
	ID     string        `json:"id"`
	Config Configuration `json:"config"`
}

var cachedPresets = [...]Preset{
	{
		ID:     "standard-web",
		Config: DefaultConfiguration(),
	},
	{
		ID: "strict-api",
		Config: Configuration{
			Enabled: true,
			MaxKeys: 8_192,
			HTTP: HTTPRateConfig{
				Source: BucketSpec{EmissionIntervalNS: 200_000_000, Burst: 10},
				Global: GlobalBucketConfig{Enabled: true, EmissionIntervalNS: 20_000_000, Burst: 100},
			},
			L4: L4RateConfig{
				Source: BucketSpec{EmissionIntervalNS: 500_000_000, Burst: 5},
			},
		},
	},
	{
		ID: "high-throughput-media",
		Config: Configuration{
			Enabled: true,
			MaxKeys: 16_384,
			HTTP: HTTPRateConfig{
				Source: BucketSpec{EmissionIntervalNS: 20_000_000, Burst: 100},
				Global: GlobalBucketConfig{Enabled: false, EmissionIntervalNS: 2_000_000, Burst: 1_000},
			},
			L4: L4RateConfig{
				Source: BucketSpec{EmissionIntervalNS: 50_000_000, Burst: 40},
			},
		},
	},
	{
		ID: "l4-guard",
		Config: Configuration{
			Enabled: true,
			MaxKeys: 8_192,
			HTTP: HTTPRateConfig{
				Source: BucketSpec{EmissionIntervalNS: DefaultHTTPSourceIntervalNS, Burst: DefaultHTTPSourceBurst},
				Global: GlobalBucketConfig{Enabled: false, EmissionIntervalNS: DefaultHTTPGlobalIntervalNS, Burst: DefaultHTTPGlobalBurst},
			},
			L4: L4RateConfig{
				Source: BucketSpec{EmissionIntervalNS: 1_000_000_000, Burst: 4},
			},
		},
	},
}

func Presets() []Preset {
	out := make([]Preset, len(cachedPresets))
	copy(out, cachedPresets[:])
	return out
}
