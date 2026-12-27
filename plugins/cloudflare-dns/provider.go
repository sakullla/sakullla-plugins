package cloudflaredns

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/netip"
	"net/url"
	"strings"
)

const (
	ProviderCloudflare   = "cloudflare"
	ProviderAliyun       = "aliyun"
	ProviderDNSPodCN     = "dnspod-cn"
	ProviderDNSPodCOM    = "dnspod-com"
	ProviderTencentDNS   = "tencent-dns"
	ProviderVolcengine   = "volcengine"
	ProviderRoute53      = "route53"
	ProviderDigitalOcean = "digitalocean"
	ProviderHetzner      = "hetzner"
	ProviderPorkbun      = "porkbun"
	ProviderWebhook      = "webhook"
)

const (
	domesticOutcomeCreated   = "created"
	domesticOutcomeUpdated   = "updated"
	domesticOutcomeUnchanged = "unchanged"
	domesticOutcomeDeleted   = "deleted"
	domesticOutcomeAbsent    = "absent"
)

type providerCredential struct {
	Provider        string `json:"provider"`
	AccessKeyID     string `json:"access_key_id,omitempty"`
	AccessKeySecret string `json:"access_key_secret,omitempty"`
	TokenID         string `json:"token_id,omitempty"`
	Token           string `json:"token,omitempty"`
	SecretID        string `json:"secret_id,omitempty"`
	SecretKey       string `json:"secret_key,omitempty"`
	SecretAccessKey string `json:"secret_access_key,omitempty"`
	HostedZoneID    string `json:"hosted_zone_id,omitempty"`
	APIKey          string `json:"api_key,omitempty"`
	SecretAPIKey    string `json:"secret_api_key,omitempty"`
	WebhookURL      string `json:"webhook_url,omitempty"`
	WebhookSecret   string `json:"webhook_secret,omitempty"`
}

func (credential *providerCredential) clear() {
	if credential == nil {
		return
	}
	credential.AccessKeyID = ""
	credential.AccessKeySecret = ""
	credential.TokenID = ""
	credential.Token = ""
	credential.SecretID = ""
	credential.SecretKey = ""
	credential.SecretAccessKey = ""
	credential.HostedZoneID = ""
	credential.APIKey = ""
	credential.SecretAPIKey = ""
	credential.WebhookURL = ""
	credential.WebhookSecret = ""
}

func (credential providerCredential) secretValues() []string {
	return []string{
		credential.AccessKeyID,
		credential.AccessKeySecret,
		credential.TokenID,
		credential.Token,
		credential.SecretID,
		credential.SecretKey,
		credential.SecretAccessKey,
		credential.APIKey,
		credential.SecretAPIKey,
		credential.WebhookSecret,
	}
}

func canonicalProvider(value string) (string, error) {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "", ProviderCloudflare:
		return ProviderCloudflare, nil
	case ProviderAliyun,
		ProviderDNSPodCN,
		ProviderDNSPodCOM,
		ProviderTencentDNS,
		ProviderVolcengine,
		ProviderRoute53,
		ProviderDigitalOcean,
		ProviderHetzner,
		ProviderPorkbun,
		ProviderWebhook:
		return strings.ToLower(strings.TrimSpace(value)), nil
	default:
		return "", ErrInvalidInput
	}
}

func displayProvider(value string) string {
	if strings.TrimSpace(value) == "" {
		return ProviderCloudflare
	}
	return value
}

func isPluginManagedProvider(value string) bool {
	switch value {
	case ProviderAliyun,
		ProviderDNSPodCN,
		ProviderDNSPodCOM,
		ProviderTencentDNS,
		ProviderVolcengine,
		ProviderRoute53,
		ProviderDigitalOcean,
		ProviderHetzner,
		ProviderPorkbun,
		ProviderWebhook:
		return true
	default:
		return false
	}
}

// isDomesticProvider is retained as an internal alias for plugin-managed DNS
// record providers routed through /.nre/providers/dns/records/{ensure,delete}.
func isDomesticProvider(value string) bool {
	return isPluginManagedProvider(value)
}

func validateCredentialForProvider(provider string, material []byte) error {
	if provider == ProviderCloudflare {
		if !validCloudflareToken(material) {
			return ErrInvalidInput
		}
		return nil
	}
	if !isPluginManagedProvider(provider) {
		return ErrInvalidInput
	}
	credential, err := decodeProviderCredential(material)
	if err != nil || credential.Provider != provider {
		return ErrInvalidInput
	}
	credential.clear()
	return nil
}

func encodeProviderCredential(credential providerCredential) ([]byte, error) {
	if !isPluginManagedProvider(credential.Provider) || !credential.complete() {
		return nil, ErrInvalidInput
	}
	encoded, err := json.Marshal(credential)
	if err != nil || len(encoded) == 0 || len(encoded) > MaxTokenBytes {
		return nil, ErrInvalidInput
	}
	return encoded, nil
}

func decodeProviderCredential(material []byte) (providerCredential, error) {
	decoder := json.NewDecoder(bytes.NewReader(material))
	decoder.DisallowUnknownFields()
	var credential providerCredential
	if err := decoder.Decode(&credential); err != nil {
		return providerCredential{}, ErrInvalidInput
	}
	var extra any
	if err := decoder.Decode(&extra); err != nil && !errors.Is(err, io.EOF) {
		return providerCredential{}, ErrInvalidInput
	}
	canonical, err := canonicalProvider(credential.Provider)
	if err != nil || !isPluginManagedProvider(canonical) || !credential.complete() {
		return providerCredential{}, ErrInvalidInput
	}
	credential.Provider = canonical
	return credential, nil
}

func (credential providerCredential) complete() bool {
	switch credential.Provider {
	case ProviderAliyun:
		return validSecretText(credential.AccessKeyID, 128) && validSecretText(credential.AccessKeySecret, 256)
	case ProviderDNSPodCN, ProviderDNSPodCOM:
		return validSecretText(credential.TokenID, 64) && validSecretText(credential.Token, 256) && !strings.Contains(credential.TokenID, ",") && !strings.Contains(credential.Token, ",")
	case ProviderTencentDNS:
		return validSecretText(credential.SecretID, 128) && validSecretText(credential.SecretKey, 256)
	case ProviderVolcengine:
		return validSecretText(credential.AccessKeyID, 128) && validSecretText(credential.SecretAccessKey, 256)
	case ProviderRoute53:
		if !validSecretText(credential.AccessKeyID, 128) || !validSecretText(credential.SecretAccessKey, 256) {
			return false
		}
		if credential.HostedZoneID != "" && !validRoute53ZoneID(credential.HostedZoneID) {
			return false
		}
		return true
	case ProviderDigitalOcean, ProviderHetzner:
		return validSecretText(credential.Token, 256)
	case ProviderPorkbun:
		return validSecretText(credential.APIKey, 256) && validSecretText(credential.SecretAPIKey, 256)
	case ProviderWebhook:
		if _, err := validateWebhookURL(credential.WebhookURL, false); err != nil {
			return false
		}
		if credential.WebhookSecret != "" && !validSecretText(credential.WebhookSecret, 256) {
			return false
		}
		return true
	default:
		return false
	}
}

func validRoute53ZoneID(value string) bool {
	trimmed := strings.TrimPrefix(strings.TrimSpace(value), "/hostedzone/")
	if trimmed == "" || len(trimmed) > 64 || strings.TrimSpace(value) != value {
		return false
	}
	for index := 0; index < len(trimmed); index++ {
		c := trimmed[index]
		if (c < 'A' || c > 'Z') && (c < 'a' || c > 'z') && (c < '0' || c > '9') {
			return false
		}
	}
	return true
}

func validateWebhookURL(raw string, allowTestHTTP bool) (*url.URL, error) {
	if raw == "" || len(raw) > 512 || strings.TrimSpace(raw) != raw || strings.ContainsAny(raw, "\r\n\x00") {
		return nil, ErrInvalidInput
	}
	parsed, err := url.Parse(raw)
	if err != nil || parsed == nil || parsed.User != nil || parsed.Fragment != "" {
		return nil, ErrInvalidInput
	}
	scheme := strings.ToLower(parsed.Scheme)
	if scheme != "https" && !(allowTestHTTP && scheme == "http") {
		return nil, ErrInvalidInput
	}
	host := strings.ToLower(strings.TrimSuffix(strings.TrimSpace(parsed.Hostname()), "."))
	if host == "" {
		return nil, ErrInvalidInput
	}
	if !allowTestHTTP {
		if isDisallowedWebhookHost(host) {
			return nil, ErrInvalidInput
		}
		if ip := net.ParseIP(host); ip != nil && isDisallowedWebhookIP(ip) {
			return nil, ErrInvalidInput
		}
	}
	return parsed, nil
}

func isDisallowedWebhookHost(host string) bool {
	if host == "" || host == "localhost" || host == "metadata.google.internal" || host == "metadata" {
		return true
	}
	for _, suffix := range []string{".localhost", ".local", ".internal", ".home.arpa"} {
		if strings.HasSuffix(host, suffix) {
			return true
		}
	}
	return false
}

var disallowedWebhookPrefixes = []netip.Prefix{
	netip.MustParsePrefix("0.0.0.0/8"),
	netip.MustParsePrefix("10.0.0.0/8"),
	netip.MustParsePrefix("100.64.0.0/10"),
	netip.MustParsePrefix("127.0.0.0/8"),
	netip.MustParsePrefix("169.254.0.0/16"),
	netip.MustParsePrefix("172.16.0.0/12"),
	netip.MustParsePrefix("192.0.0.0/24"),
	netip.MustParsePrefix("192.0.2.0/24"),
	netip.MustParsePrefix("192.168.0.0/16"),
	netip.MustParsePrefix("198.18.0.0/15"),
	netip.MustParsePrefix("198.51.100.0/24"),
	netip.MustParsePrefix("203.0.113.0/24"),
	netip.MustParsePrefix("224.0.0.0/4"),
	netip.MustParsePrefix("240.0.0.0/4"),
	netip.MustParsePrefix("::/128"),
	netip.MustParsePrefix("::1/128"),
	netip.MustParsePrefix("fc00::/7"),
	netip.MustParsePrefix("fe80::/10"),
	netip.MustParsePrefix("ff00::/8"),
}

func isDisallowedWebhookIP(ip net.IP) bool {
	if ip == nil {
		return true
	}
	addr, ok := netip.AddrFromSlice(ip)
	if !ok {
		return true
	}
	addr = addr.Unmap()
	if !addr.IsValid() || addr.IsLoopback() || addr.IsPrivate() || addr.IsLinkLocalUnicast() || addr.IsLinkLocalMulticast() || addr.IsMulticast() || addr.IsUnspecified() {
		return true
	}
	for _, prefix := range disallowedWebhookPrefixes {
		if prefix.Contains(addr) {
			return true
		}
	}
	return false
}

func validSecretText(value string, maximum int) bool {
	if value == "" || len(value) > maximum || strings.TrimSpace(value) != value {
		return false
	}
	return !strings.ContainsAny(value, "\r\n\x00")
}

func redactText(text string, secrets []string) string {
	for _, secret := range secrets {
		if len(secret) < 3 {
			continue
		}
		text = strings.ReplaceAll(text, secret, "[redacted]")
	}
	text = strings.Join(strings.Fields(text), " ")
	if len(text) > 240 {
		text = text[:240]
	}
	return text
}

func validateRecordContent(recordType, content string) error {
	if content == "" || len(content) > 4096 || strings.ContainsAny(content, "\r\n\x00") {
		return ErrInvalidInput
	}
	switch recordType {
	case "A":
		parsed := net.ParseIP(content)
		if parsed == nil || parsed.To4() == nil {
			return ErrInvalidInput
		}
	case "AAAA":
		parsed := net.ParseIP(content)
		if parsed == nil || parsed.To4() != nil {
			return ErrInvalidInput
		}
	case "TXT":
	default:
		return ErrInvalidInput
	}
	return nil
}

func sameRecordContent(recordType, left, right string) bool {
	switch recordType {
	case "TXT":
		return canonicalTXT(left) == canonicalTXT(right)
	case "A", "AAAA":
		leftIP, rightIP := net.ParseIP(left), net.ParseIP(right)
		return leftIP != nil && rightIP != nil && leftIP.Equal(rightIP)
	default:
		return left == right
	}
}

func canonicalTXT(content string) string {
	if len(content) >= 2 && content[0] == '"' && content[len(content)-1] == '"' {
		return content[1 : len(content)-1]
	}
	return content
}

func relativeRecordName(zone, name string) (string, error) {
	normalizedZone, err := NormalizeDomain(zone)
	if err != nil {
		return "", err
	}
	raw := strings.TrimSpace(name)
	raw = strings.TrimSuffix(raw, ".")
	if raw == "" || raw == "@" {
		return "@", nil
	}
	lowered := strings.ToLower(raw)
	var relative string
	switch {
	case lowered == normalizedZone:
		return "@", nil
	case strings.HasSuffix(lowered, "."+normalizedZone):
		relative = lowered[:len(lowered)-len(normalizedZone)-1]
	case !strings.Contains(lowered, "."):
		relative = lowered
	default:
		return "", ErrInvalidInput
	}
	if !validRelativeName(relative) {
		return "", ErrInvalidInput
	}
	return relative, nil
}

func fullRecordName(zone, relative string) string {
	if relative == "" || relative == "@" {
		return zone
	}
	return relative + "." + zone
}

func validRelativeName(value string) bool {
	if value == "@" {
		return true
	}
	if value == "" || len(value) > 253 {
		return false
	}
	for _, label := range strings.Split(value, ".") {
		if len(label) == 0 || len(label) > 63 {
			return false
		}
		for index := 0; index < len(label); index++ {
			character := label[index]
			if (character < 'a' || character > 'z') && (character < '0' || character > '9') && character != '-' && character != '_' {
				return false
			}
		}
	}
	return true
}
