package ratelimit

import (
	"encoding/json"
	"errors"
	"testing"
)

func TestDefaultConfigurationAndPresetsAreValid(t *testing.T) {
	defaults := DefaultConfiguration()
	if err := defaults.Validate(); err != nil {
		t.Fatalf("DefaultConfiguration() invalid: %v", err)
	}
	if !defaults.Enabled || defaults.MaxKeys != DefaultMaxKeys {
		t.Fatalf("unexpected defaults: %+v", defaults)
	}
	if defaults.HTTP.Global.Enabled {
		t.Fatal("default http.global.enabled must be false")
	}

	presets := Presets()
	if len(presets) != 4 {
		t.Fatalf("len(Presets()) = %d, want 4", len(presets))
	}
	seen := make(map[string]bool, len(presets))
	for _, preset := range presets {
		if preset.ID == "" || seen[preset.ID] {
			t.Fatalf("duplicate or empty preset id: %q", preset.ID)
		}
		seen[preset.ID] = true
		if err := preset.Config.Validate(); err != nil {
			t.Fatalf("preset %q invalid: %v", preset.ID, err)
		}
	}
	// Mutating returned slice must not affect cached presets.
	presets[0].ID = "mutated"
	if Presets()[0].ID != "standard-web" {
		t.Fatal("Presets() leaked backing array")
	}
}

func TestParseConfigurationAcceptsEmptyPartialAndFull(t *testing.T) {
	empty, err := ParseConfiguration(nil)
	if err != nil || empty != DefaultConfiguration() {
		t.Fatalf("ParseConfiguration(nil) = %+v, %v", empty, err)
	}
	partial, err := ParseConfiguration([]byte(`{"enabled":false,"max_keys":512}`))
	if err != nil {
		t.Fatalf("ParseConfiguration(partial) error = %v", err)
	}
	if partial.Enabled || partial.MaxKeys != 512 || partial.HTTP != DefaultConfiguration().HTTP {
		t.Fatalf("unexpected partial config: %+v", partial)
	}

	fullRaw := []byte(`{
		"enabled": true,
		"max_keys": 1024,
		"http": {
			"source": {"emission_interval_ns": 50000000, "burst": 4},
			"global": {"enabled": true, "emission_interval_ns": 10000000, "burst": 20}
		},
		"l4": {
			"source": {"emission_interval_ns": 200000000, "burst": 2}
		}
	}`)
	parsed, err := ParseStrictConfiguration(fullRaw)
	if err != nil {
		t.Fatalf("ParseStrictConfiguration(full) error = %v", err)
	}
	if !parsed.Enabled || parsed.MaxKeys != 1024 || parsed.HTTP.Source.Burst != 4 || !parsed.HTTP.Global.Enabled || parsed.L4.Source.Burst != 2 {
		t.Fatalf("unexpected parsed full config: %+v", parsed)
	}
	roundTrip, err := json.Marshal(parsed)
	if err != nil {
		t.Fatal(err)
	}
	reparsed, err := ParseStrictConfiguration(roundTrip)
	if err != nil || reparsed != parsed {
		t.Fatalf("round-trip mismatch: %+v err=%v", reparsed, err)
	}
}

func TestParseConfigurationRejectsInvalidInputs(t *testing.T) {
	cases := []struct {
		name   string
		strict bool
		raw    string
	}{
		{name: "unknown top-level field", raw: `{"enabled":true,"extra":1}`},
		{name: "zero max_keys", raw: `{"max_keys":0}`},
		{name: "excessive max_keys", raw: `{"max_keys":65537}`},
		{name: "zero interval", raw: `{"http":{"source":{"emission_interval_ns":0,"burst":1},"global":{"enabled":false,"emission_interval_ns":10,"burst":1}}}`},
		{name: "excessive interval", raw: `{"http":{"source":{"emission_interval_ns":3600000000001,"burst":1},"global":{"enabled":false,"emission_interval_ns":10,"burst":1}}}`},
		{name: "zero burst", raw: `{"l4":{"source":{"emission_interval_ns":10,"burst":0}}}`},
		{name: "excessive burst", raw: `{"l4":{"source":{"emission_interval_ns":10,"burst":1000001}}}`},
		{name: "missing http global", raw: `{"http":{"source":{"emission_interval_ns":10,"burst":1}}}`},
		{name: "missing http global enabled", raw: `{"http":{"source":{"emission_interval_ns":10,"burst":1},"global":{"emission_interval_ns":10,"burst":1}}}`},
		{name: "trailing JSON", raw: `{"enabled":true}{}`},
		{name: "non-object JSON", raw: `[]`},
		{name: "strict rejects empty", strict: true, raw: ``},
		{name: "strict rejects partial", strict: true, raw: `{"enabled":true}`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var err error
			if tc.strict {
				_, err = ParseStrictConfiguration([]byte(tc.raw))
			} else {
				_, err = ParseConfiguration([]byte(tc.raw))
			}
			if !errors.Is(err, ErrInvalidConfig) {
				t.Fatalf("error = %v, want ErrInvalidConfig", err)
			}
		})
	}
}
