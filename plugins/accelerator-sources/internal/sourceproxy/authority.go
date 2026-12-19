package sourceproxy

import (
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

var ErrUntrustedAuthority = errors.New("trusted external authority is unavailable")

// ExternalAuthority accepts trusted forwarding headers supplied by the host or
// reverse proxy (Forwarded and/or X-Forwarded-Proto + X-Forwarded-Host). When
// both forms are present they must agree to prevent header-smuggling conflicts.
// Ordinary Host and request URL values are deliberately ignored.
func ExternalAuthority(request *http.Request) (*url.URL, error) {
	if request == nil {
		return nil, ErrUntrustedAuthority
	}
	xfProtoVals := request.Header.Values("X-Forwarded-Proto")
	xfHostVals := request.Header.Values("X-Forwarded-Host")
	fwdVals := request.Header.Values("Forwarded")

	var proto, host string
	hasXF := len(xfProtoVals) > 0 || len(xfHostVals) > 0
	hasFwd := len(fwdVals) > 0
	if !hasXF && !hasFwd {
		return nil, ErrUntrustedAuthority
	}
	if hasXF {
		proto = singleHeader(xfProtoVals)
		host = singleHeader(xfHostVals)
		if proto == "" || host == "" {
			return nil, ErrUntrustedAuthority
		}
	}
	if hasFwd {
		forwardedProto, forwardedHost, err := parseForwarded(fwdVals)
		if err != nil {
			return nil, ErrUntrustedAuthority
		}
		if hasXF {
			if !strings.EqualFold(proto, forwardedProto) || !strings.EqualFold(host, forwardedHost) {
				return nil, ErrUntrustedAuthority
			}
		} else {
			proto = forwardedProto
			host = forwardedHost
		}
	}
	proto = strings.ToLower(proto)
	if proto != "http" && proto != "https" {
		return nil, ErrUntrustedAuthority
	}
	if strings.ContainsAny(host, "\\/@?#\r\n\t ") {
		return nil, ErrUntrustedAuthority
	}
	parsed, err := url.Parse(proto + "://" + host)
	if err != nil || parsed.User != nil || parsed.Hostname() == "" || parsed.Path != "" || parsed.RawQuery != "" || parsed.Fragment != "" {
		return nil, ErrUntrustedAuthority
	}
	hostname := parsed.Hostname()
	if net.ParseIP(hostname) == nil && !validHostname(hostname) {
		return nil, ErrUntrustedAuthority
	}
	port := parsed.Port()
	if port != "" {
		portNum, convErr := strconv.Atoi(port)
		if convErr != nil || portNum < 1 || portNum > 65535 {
			return nil, ErrUntrustedAuthority
		}
		if (proto == "https" && port == "443") || (proto == "http" && port == "80") {
			if strings.Contains(hostname, ":") {
				parsed.Host = "[" + strings.ToLower(hostname) + "]"
			} else {
				parsed.Host = strings.ToLower(hostname)
			}
		} else {
			parsed.Host = strings.ToLower(parsed.Host)
		}
	} else {
		parsed.Host = strings.ToLower(parsed.Host)
	}
	return parsed, nil
}

func singleHeader(values []string) string {
	if len(values) != 1 || strings.Contains(values[0], ",") {
		return ""
	}
	return strings.TrimSpace(values[0])
}

func parseForwarded(values []string) (string, string, error) {
	value := singleHeader(values)
	if value == "" {
		return "", "", ErrUntrustedAuthority
	}
	var proto, host string
	for _, item := range strings.Split(value, ";") {
		key, raw, found := strings.Cut(strings.TrimSpace(item), "=")
		if !found {
			return "", "", ErrUntrustedAuthority
		}
		raw = strings.Trim(raw, `"`)
		switch strings.ToLower(key) {
		case "proto":
			if proto != "" {
				return "", "", ErrUntrustedAuthority
			}
			proto = raw
		case "host":
			if host != "" {
				return "", "", ErrUntrustedAuthority
			}
			host = raw
		}
	}
	if proto == "" || host == "" {
		return "", "", fmt.Errorf("%w: Forwarded lacks proto or host", ErrUntrustedAuthority)
	}
	return proto, host, nil
}

func validHostname(value string) bool {
	value = strings.TrimSuffix(strings.ToLower(value), ".")
	if value == "" || len(value) > 253 {
		return false
	}
	for _, label := range strings.Split(value, ".") {
		if label == "" || len(label) > 63 || label[0] == '-' || label[len(label)-1] == '-' {
			return false
		}
		for _, character := range label {
			if (character < 'a' || character > 'z') && (character < '0' || character > '9') && character != '-' {
				return false
			}
		}
	}
	return true
}
