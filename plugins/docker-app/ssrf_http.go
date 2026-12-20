package dockerapp

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strings"
	"time"
)

// SSRFPolicy governs which outbound URLs and resolved IP addresses are
// permitted by NewSSRFHTTPClient.
type SSRFPolicy int

const (
	// SSRFPolicyStrictPublic permits only public HTTPS endpoints and blocks
	// loopback, private LAN, CGNAT, link-local, multicast, unspecified, and
	// cloud metadata addresses.
	SSRFPolicyStrictPublic SSRFPolicy = iota
	// SSRFPolicyAllowPrivateLAN permits HTTP(S) endpoints on RFC1918/ULA
	// private LAN networks in addition to public networks, while still
	// unconditionally blocking loopback, link-local, multicast, unspecified,
	// and cloud metadata addresses.
	SSRFPolicyAllowPrivateLAN
)

const (
	defaultSSRFHTTPTimeout = 10 * time.Second
	maxSSRFRedirects       = 3
)

var (
	// ErrSSRFBlocked reports that an outbound HTTP request target or resolved
	// destination IP was rejected by the SSRF guard.
	ErrSSRFBlocked = errors.New("outbound target is blocked by SSRF policy")
	// ErrSSRFTooManyRedirects reports that a request exceeded maxSSRFRedirects.
	ErrSSRFTooManyRedirects = errors.New("outbound request exceeded maximum redirects")

	cgnatPrefix             = netip.MustParsePrefix("100.64.0.0/10")
	benchmarkPrefix         = netip.MustParsePrefix("198.18.0.0/15")
	docV4Prefix1            = netip.MustParsePrefix("192.0.2.0/24")
	docV4Prefix2            = netip.MustParsePrefix("198.51.100.0/24")
	docV4Prefix3            = netip.MustParsePrefix("203.0.113.0/24")
	docV6Prefix             = netip.MustParsePrefix("2001:db8::/32")
	thisNetV4Prefix         = netip.MustParsePrefix("0.0.0.0/8")
	ipv4BroadcastAddr       = netip.MustParseAddr("255.255.255.255")
	alibabaMetadataAddr     = netip.MustParseAddr("100.100.100.200")
	awsIMDSv6Addr           = netip.MustParseAddr("fd00:ec2::254")
	awsECSLinkLocalAddr     = netip.MustParseAddr("169.254.170.2")
	cloudMetadataV4Addr     = netip.MustParseAddr("169.254.169.254")
	ipv4ReservedClassE      = netip.MustParsePrefix("240.0.0.0/4")
	ipv4SharedMulticastLink = netip.MustParsePrefix("169.254.0.0/16")
)

// SSRFClientOptions configures NewSSRFHTTPClient.
type SSRFClientOptions struct {
	Policy   SSRFPolicy
	Timeout  time.Duration
	LookupIP func(ctx context.Context, host string) ([]netip.Addr, error)
	// BaseDial dials an already-validated IP literal host:port. When nil, a
	// standard net.Dialer is used.
	BaseDial func(ctx context.Context, network, addr string) (net.Conn, error)
}

// ValidateSSRFURL validates the syntactic URL, scheme, and hostname against
// policy before any network I/O is attempted.
func ValidateSSRFURL(rawURL string, policy SSRFPolicy) (*url.URL, error) {
	trimmed := strings.TrimSpace(rawURL)
	if trimmed == "" || len(trimmed) > 2048 || strings.ContainsAny(trimmed, "\r\n\x00") {
		return nil, fmt.Errorf("%w: invalid URL", ErrSSRFBlocked)
	}
	parsed, err := url.Parse(trimmed)
	if err != nil || parsed == nil {
		return nil, fmt.Errorf("%w: malformed URL", ErrSSRFBlocked)
	}
	scheme := strings.ToLower(strings.TrimSpace(parsed.Scheme))
	switch policy {
	case SSRFPolicyStrictPublic:
		if scheme != "https" {
			return nil, fmt.Errorf("%w: only https:// URLs are permitted", ErrSSRFBlocked)
		}
	case SSRFPolicyAllowPrivateLAN:
		if scheme != "https" && scheme != "http" {
			return nil, fmt.Errorf("%w: only http:// or https:// URLs are permitted", ErrSSRFBlocked)
		}
	default:
		return nil, fmt.Errorf("%w: unknown SSRF policy", ErrSSRFBlocked)
	}
	if parsed.User != nil {
		return nil, fmt.Errorf("%w: URL userinfo is not permitted", ErrSSRFBlocked)
	}
	host := strings.ToLower(strings.TrimSuffix(strings.TrimSpace(parsed.Hostname()), "."))
	if host == "" {
		return nil, fmt.Errorf("%w: URL host is required", ErrSSRFBlocked)
	}
	if isAlwaysBlockedSSRFHostname(host) {
		return nil, fmt.Errorf("%w: host %q is blocked", ErrSSRFBlocked, host)
	}
	if policy == SSRFPolicyStrictPublic && isStrictPublicBlockedHostname(host) {
		return nil, fmt.Errorf("%w: internal host %q is blocked", ErrSSRFBlocked, host)
	}
	if addr, parseErr := netip.ParseAddr(host); parseErr == nil {
		if err := ValidateSSRFIP(addr, policy); err != nil {
			return nil, err
		}
	}
	return parsed, nil
}

func isAlwaysBlockedSSRFHostname(host string) bool {
	switch host {
	case "localhost", "localhost.localdomain", "ip6-localhost", "ip6-loopback",
		"metadata.google.internal", "metadata.goog", "metadata", "instance-data":
		return true
	}
	return strings.HasSuffix(host, ".localhost") || strings.HasSuffix(host, ".localhost.localdomain")
}

func isStrictPublicBlockedHostname(host string) bool {
	return strings.HasSuffix(host, ".local") ||
		strings.HasSuffix(host, ".internal") ||
		strings.HasSuffix(host, ".home.arpa") ||
		strings.HasSuffix(host, ".lan") ||
		strings.HasSuffix(host, ".localdomain")
}

// ValidateSSRFIP checks one resolved IP address against policy. IPv4-mapped IPv6
// addresses are unwrapped before classification so ::ffff:127.0.0.1 and
// ::ffff:169.254.169.254 cannot bypass IPv4 rules.
func ValidateSSRFIP(raw netip.Addr, policy SSRFPolicy) error {
	if !raw.IsValid() {
		return fmt.Errorf("%w: invalid IP address", ErrSSRFBlocked)
	}
	if raw.Zone() != "" {
		return fmt.Errorf("%w: zoned IP address is blocked", ErrSSRFBlocked)
	}
	addr := raw.Unmap()

	// Unconditionally blocked across all policies: unspecified, loopback,
	// link-local, multicast, broadcast, and cloud metadata endpoints.
	if addr.IsUnspecified() ||
		addr.IsLoopback() ||
		addr.IsLinkLocalUnicast() ||
		addr.IsLinkLocalMulticast() ||
		addr.IsInterfaceLocalMulticast() ||
		addr.IsMulticast() {
		return fmt.Errorf("%w: restricted IP address", ErrSSRFBlocked)
	}
	if addr == cloudMetadataV4Addr ||
		addr == awsECSLinkLocalAddr ||
		addr == alibabaMetadataAddr ||
		addr == awsIMDSv6Addr ||
		addr == ipv4BroadcastAddr {
		return fmt.Errorf("%w: cloud metadata IP is blocked", ErrSSRFBlocked)
	}
	if addr.Is4() {
		if thisNetV4Prefix.Contains(addr) ||
			ipv4SharedMulticastLink.Contains(addr) ||
			ipv4ReservedClassE.Contains(addr) {
			return fmt.Errorf("%w: reserved IPv4 range is blocked", ErrSSRFBlocked)
		}
	}

	if policy == SSRFPolicyAllowPrivateLAN {
		// Permit RFC1918 and IPv6 ULA private networks (except cloud metadata
		// already rejected above), plus public global unicast addresses.
		if addr.IsPrivate() {
			return nil
		}
		if addr.IsGlobalUnicast() && !cgnatPrefix.Contains(addr) {
			return nil
		}
		// Also permit CGNAT only if strictly needed? No: CGNAT includes cloud
		// internal ranges (e.g. 100.100.100.200) so keep it blocked unless RFC1918/ULA.
		return fmt.Errorf("%w: non-routable IP address", ErrSSRFBlocked)
	}

	// SSRFPolicyStrictPublic: block private LAN, CGNAT, documentation, benchmark,
	// and any non-global unicast addresses.
	if addr.IsPrivate() || !addr.IsGlobalUnicast() {
		return fmt.Errorf("%w: private or non-global IP is blocked", ErrSSRFBlocked)
	}
	if addr.Is4() {
		if cgnatPrefix.Contains(addr) ||
			benchmarkPrefix.Contains(addr) ||
			docV4Prefix1.Contains(addr) ||
			docV4Prefix2.Contains(addr) ||
			docV4Prefix3.Contains(addr) {
			return fmt.Errorf("%w: special-purpose IPv4 range is blocked", ErrSSRFBlocked)
		}
	} else if docV6Prefix.Contains(addr) {
		return fmt.Errorf("%w: documentation IPv6 range is blocked", ErrSSRFBlocked)
	}
	return nil
}

// NewSSRFHTTPClient creates an *http.Client that enforces DNS-aware IP pinning
// in DialContext (preventing DNS rebinding) and validates every redirect hop
// while stripping sensitive headers on redirect.
func NewSSRFHTTPClient(opts SSRFClientOptions) *http.Client {
	timeout := opts.Timeout
	if timeout <= 0 {
		timeout = defaultSSRFHTTPTimeout
	}
	policy := opts.Policy
	lookup := opts.LookupIP
	if lookup == nil {
		lookup = defaultSSRFLookupIP
	}
	baseDial := opts.BaseDial
	if baseDial == nil {
		dialer := &net.Dialer{
			Timeout:   min(timeout, 5*time.Second),
			KeepAlive: 15 * time.Second,
		}
		baseDial = dialer.DialContext
	}

	transport := &http.Transport{
		Proxy:                 nil, // Never let ambient HTTP_PROXY bypass SSRF validation.
		ForceAttemptHTTP2:     true,
		MaxIdleConns:          16,
		MaxIdleConnsPerHost:   4,
		IdleConnTimeout:       30 * time.Second,
		TLSHandshakeTimeout:   min(timeout, 5*time.Second),
		ResponseHeaderTimeout: timeout,
		ExpectContinueTimeout: time.Second,
		DialContext: func(ctx context.Context, network, address string) (net.Conn, error) {
			host, port, err := net.SplitHostPort(address)
			if err != nil {
				return nil, fmt.Errorf("%w: invalid dial address", ErrSSRFBlocked)
			}
			cleanHost := strings.ToLower(strings.TrimSuffix(strings.TrimSpace(host), "."))
			if cleanHost == "" {
				return nil, fmt.Errorf("%w: empty dial host", ErrSSRFBlocked)
			}
			if isAlwaysBlockedSSRFHostname(cleanHost) {
				return nil, fmt.Errorf("%w: host %q is blocked", ErrSSRFBlocked, cleanHost)
			}
			if policy == SSRFPolicyStrictPublic && isStrictPublicBlockedHostname(cleanHost) {
				return nil, fmt.Errorf("%w: internal host %q is blocked", ErrSSRFBlocked, cleanHost)
			}

			var candidates []netip.Addr
			if literal, parseErr := netip.ParseAddr(cleanHost); parseErr == nil {
				candidates = []netip.Addr{literal}
			} else {
				resolved, resolveErr := lookup(ctx, cleanHost)
				if resolveErr != nil {
					return nil, resolveErr
				}
				if len(resolved) == 0 {
					return nil, fmt.Errorf("%w: host resolved to no addresses", ErrSSRFBlocked)
				}
				candidates = resolved
			}

			// Fail closed if ANY resolved IP violates policy (prevents split-horizon
			// dual-record bypass where one A/AAAA record is public and another is internal).
			validated := make([]netip.Addr, 0, len(candidates))
			for _, ip := range candidates {
				if err := ValidateSSRFIP(ip, policy); err != nil {
					return nil, err
				}
				validated = append(validated, ip.Unmap())
			}

			var lastErr error
			for _, ip := range validated {
				target := net.JoinHostPort(ip.String(), port)
				conn, dialErr := baseDial(ctx, network, target)
				if dialErr == nil {
					return conn, nil
				}
				lastErr = dialErr
				if ctx.Err() != nil {
					break
				}
			}
			if lastErr != nil {
				return nil, lastErr
			}
			return nil, fmt.Errorf("%w: unable to dial validated address", ErrSSRFBlocked)
		},
	}

	return &http.Client{
		Timeout:   timeout,
		Transport: transport,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) > maxSSRFRedirects {
				return ErrSSRFTooManyRedirects
			}
			if req == nil || req.URL == nil {
				return fmt.Errorf("%w: empty redirect URL", ErrSSRFBlocked)
			}
			if _, err := ValidateSSRFURL(req.URL.String(), policy); err != nil {
				return err
			}
			// Always strip credentials across redirects so sensitive headers are
			// never leaked to a redirected destination.
			req.Header.Del("Authorization")
			req.Header.Del("Proxy-Authorization")
			req.Header.Del("Cookie")
			return nil
		},
	}
}

func defaultSSRFLookupIP(ctx context.Context, host string) ([]netip.Addr, error) {
	addrs, err := net.DefaultResolver.LookupIPAddr(ctx, host)
	if err != nil {
		return nil, err
	}
	result := make([]netip.Addr, 0, len(addrs))
	for _, entry := range addrs {
		if ip, ok := netip.AddrFromSlice(entry.IP); ok {
			if entry.Zone != "" {
				ip = ip.WithZone(entry.Zone)
			}
			result = append(result, ip.Unmap())
		}
	}
	return result, nil
}

// ReadBoundedResponseBody reads at most limit bytes from body and reports
// whether the response exceeded limit.
func ReadBoundedResponseBody(body io.Reader, limit int64) ([]byte, bool, error) {
	if body == nil || limit <= 0 {
		return nil, false, nil
	}
	raw, err := io.ReadAll(io.LimitReader(body, limit+1))
	if err != nil {
		return nil, false, err
	}
	if int64(len(raw)) > limit {
		return raw[:limit], true, nil
	}
	return raw, false, nil
}
