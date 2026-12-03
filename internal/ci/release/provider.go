package release

import (
	jsonv2 "encoding/json/v2"
	"fmt"
	"os"
	"regexp"
	"strings"

	pluginsdk "github.com/sakullla/nginx-reverse-emby/plugin-sdk/go"
	"github.com/sakullla/sakullla-plugins/internal/buildkit"
)

var environmentName = regexp.MustCompile(`^[A-Z][A-Z0-9_]*$`)

type ProviderConfig struct {
	Command string   `json:"command"`
	Args    []string `json:"args,omitempty"`
}

func LoadProvider(specification string, trust SignerTrust) (buildkit.CommandSigner, error) {
	if err := trust.validate(); err != nil {
		return buildkit.CommandSigner{}, err
	}
	name, ok := strings.CutPrefix(specification, "env:")
	if !ok || !environmentName.MatchString(name) {
		return buildkit.CommandSigner{}, fmt.Errorf("official signer must use env:UPPER_CASE_NAME")
	}
	value := os.Getenv(name)
	if strings.TrimSpace(value) == "" {
		return buildkit.CommandSigner{}, fmt.Errorf("official signer environment %s is not configured", name)
	}
	var config ProviderConfig
	if err := jsonv2.Unmarshal([]byte(value), &config, jsonv2.RejectUnknownMembers(true)); err != nil {
		return buildkit.CommandSigner{}, fmt.Errorf("decode official signer provider: %w", err)
	}
	if strings.TrimSpace(config.Command) == "" {
		return buildkit.CommandSigner{}, fmt.Errorf("official signer command is required")
	}
	return buildkit.CommandSigner{
		Command: config.Command, Args: config.Args, Identity: trust.Identity, Purpose: pluginsdk.OfficialSignaturePurposePackage,
	}, nil
}
