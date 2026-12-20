package dockerapp

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"testing"
	"time"
)

func TestValidateSSRFURLAndIPPolicies(t *testing.T) {
	t.Parallel()

	strictBlockedURLs := []string{
		"",
		"http://example.com/compose.yaml",
		"file:///etc/passwd",
		"ftp://example.com/compose.yaml",
		"https://user:pass@example.com/compose.yaml",
		"https://localhost/compose.yaml",
		"https://sub.localhost/compose.yaml",
		"https://127.0.0.1/compose.yaml",
		"https://[::1]/compose.yaml",
		"https://[::ffff:127.0.0.1]/compose.yaml",
		"https://169.254.169.254/latest/meta-data/",
		"https://[fd00:ec2::254]/latest/meta-data/",
		"https://[fd00:ec2::254%25eth0]/latest/meta-data/",
		"https://10.0.0.5/compose.yaml",
		"https://172.16.0.5/compose.yaml",
		"https://192.168.1.10/compose.yaml",
		"https://metadata.google.internal/computeMetadata/v1/",
		"https://printer.local/compose.yaml",
		"https://service.internal/compose.yaml",
	}
	for _, raw := range strictBlockedURLs {
		if _, err := ValidateSSRFURL(raw, SSRFPolicyStrictPublic); !errors.Is(err, ErrSSRFBlocked) {
			t.Errorf("StrictPublic expected ErrSSRFBlocked for %q, got %v", raw, err)
		}
	}

	if _, err := ValidateSSRFURL("https://raw.githubusercontent.com/org/repo/main/compose.yaml", SSRFPolicyStrictPublic); err != nil {
		t.Fatalf("StrictPublic rejected valid public HTTPS URL: %v", err)
	}

	// AllowPrivateLAN allows RFC1918/ULA HTTP(S) but still blocks loopback, link-local, metadata, and non-HTTP schemes.
	lanAllowedURLs := []string{
		"http://192.168.1.50:8080/webhook",
		"https://10.0.1.20/notify",
		"http://172.16.4.8:2586/topic",
		"http://[fd12:3456:789a::1]:8080/hook",
		"https://hooks.slack.com/services/test",
	}
	for _, raw := range lanAllowedURLs {
		if _, err := ValidateSSRFURL(raw, SSRFPolicyAllowPrivateLAN); err != nil {
			t.Errorf("AllowPrivateLAN rejected allowed URL %q: %v", raw, err)
		}
	}

	lanBlockedURLs := []string{
		"http://127.0.0.1:8080/hook",
		"http://[::1]:8080/hook",
		"http://localhost:8080/hook",
		"http://169.254.169.254/latest/meta-data/",
		"http://169.254.170.2/v2/credentials",
		"http://100.100.100.200/latest/meta-data/",
		"http://[fd00:ec2::254]/latest/meta-data/",
		"http://[fd00:ec2::254%25eth0]/latest/meta-data/",
		"http://[fd12:3456:789a::1%25eth0]:8080/hook",
		"http://[fe80::1]/hook",
		"http://0.0.0.0/hook",
		"http://metadata.google.internal/hook",
		"gopher://10.0.0.1:6379/",
	}
	for _, raw := range lanBlockedURLs {
		if _, err := ValidateSSRFURL(raw, SSRFPolicyAllowPrivateLAN); !errors.Is(err, ErrSSRFBlocked) {
			t.Errorf("AllowPrivateLAN expected ErrSSRFBlocked for %q, got %v", raw, err)
		}
	}

	if err := ValidateSSRFIP(netip.MustParseAddr("fd00:ec2::254%eth0"), SSRFPolicyAllowPrivateLAN); !errors.Is(err, ErrSSRFBlocked) {
		t.Fatalf("ValidateSSRFIP failed to block zoned AWS IMDSv6 address: %v", err)
	}
	lanClient := NewSSRFHTTPClient(SSRFClientOptions{
		Policy:  SSRFPolicyAllowPrivateLAN,
		Timeout: 2 * time.Second,
		BaseDial: func(context.Context, string, string) (net.Conn, error) {
			return nil, errors.New("should not dial zoned IP")
		},
	})
	if _, err := lanClient.Get("http://[fd00:ec2::254%25eth0]/latest/meta-data/"); !errors.Is(err, ErrSSRFBlocked) {
		t.Fatalf("SSRF client failed to block zoned AWS IMDSv6 URL: %v", err)
	}
}

func TestSSRFHTTPClientBlocksDNSRebindingAndSplitHorizon(t *testing.T) {
	t.Parallel()

	t.Run("strict-public-blocks-private-dns", func(t *testing.T) {
		t.Parallel()
		dialed := false
		client := NewSSRFHTTPClient(SSRFClientOptions{
			Policy:  SSRFPolicyStrictPublic,
			Timeout: 2 * time.Second,
			LookupIP: func(context.Context, string) ([]netip.Addr, error) {
				return []netip.Addr{
					netip.MustParseAddr("93.184.216.34"),
					netip.MustParseAddr("10.0.0.1"), // split-horizon internal IP must fail closed
				}, nil
			},
			BaseDial: func(context.Context, string, string) (net.Conn, error) {
				dialed = true
				return nil, errors.New("should not dial")
			},
		})
		_, err := client.Get("https://rebind.example.com/compose.yaml")
		if !errors.Is(err, ErrSSRFBlocked) {
			t.Fatalf("expected ErrSSRFBlocked for split-horizon DNS, got %v", err)
		}
		if dialed {
			t.Fatal("BaseDial should not have been called when any resolved IP is blocked")
		}
	})

	t.Run("lan-policy-blocks-metadata-dns", func(t *testing.T) {
		t.Parallel()
		client := NewSSRFHTTPClient(SSRFClientOptions{
			Policy:  SSRFPolicyAllowPrivateLAN,
			Timeout: 2 * time.Second,
			LookupIP: func(context.Context, string) ([]netip.Addr, error) {
				return []netip.Addr{netip.MustParseAddr("169.254.169.254")}, nil
			},
		})
		_, err := client.Get("http://rebind-meta.example.com/hook")
		if !errors.Is(err, ErrSSRFBlocked) {
			t.Fatalf("expected ErrSSRFBlocked for metadata DNS, got %v", err)
		}
	})

	t.Run("pins-validated-ip-and-blocks-redirect-to-loopback", func(t *testing.T) {
		t.Parallel()
		var dialedTargets []string
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			switch r.URL.Path {
			case "/redirect-loopback":
				http.Redirect(w, r, "http://127.0.0.1:9999/secret", http.StatusFound)
			case "/redirect-ok":
				http.Redirect(w, r, "http://10.20.30.40/final", http.StatusFound)
			case "/final":
				if r.Header.Get("Authorization") != "" || r.Header.Get("Cookie") != "" {
					w.WriteHeader(http.StatusBadRequest)
					return
				}
				_, _ = io.WriteString(w, "ok-final")
			default:
				_, _ = io.WriteString(w, "ok")
			}
		}))
		defer server.Close()

		client := NewSSRFHTTPClient(SSRFClientOptions{
			Policy:  SSRFPolicyAllowPrivateLAN,
			Timeout: 3 * time.Second,
			LookupIP: func(_ context.Context, host string) ([]netip.Addr, error) {
				if host == "lan-hook.example.com" {
					return []netip.Addr{netip.MustParseAddr("10.20.30.40")}, nil
				}
				return nil, errors.New("unexpected lookup " + host)
			},
			BaseDial: func(ctx context.Context, network, addr string) (net.Conn, error) {
				dialedTargets = append(dialedTargets, addr)
				return (&net.Dialer{}).DialContext(ctx, network, server.Listener.Addr().String())
			},
		})

		// Redirect to loopback must be blocked.
		if _, err := client.Get("http://lan-hook.example.com/redirect-loopback"); !errors.Is(err, ErrSSRFBlocked) {
			t.Fatalf("expected redirect to loopback to be blocked, got %v", err)
		}

		// Valid redirect strips Authorization/Cookie and dials the pinned validated IP.
		req, err := http.NewRequest(http.MethodGet, "http://lan-hook.example.com/redirect-ok", nil)
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Authorization", "Bearer top-secret")
		req.Header.Set("Cookie", "sid=secret")
		resp, err := client.Do(req)
		if err != nil {
			t.Fatalf("expected allowed LAN redirect to succeed, got %v", err)
		}
		defer resp.Body.Close()
		body, exceeded, err := ReadBoundedResponseBody(resp.Body, 1024)
		if err != nil || exceeded || string(body) != "ok-final" {
			t.Fatalf("unexpected final response: status=%d body=%q exceeded=%v err=%v", resp.StatusCode, string(body), exceeded, err)
		}
		if len(dialedTargets) == 0 || !strings.HasPrefix(dialedTargets[0], "10.20.30.40:") {
			t.Fatalf("expected BaseDial to receive pinned IP 10.20.30.40, got %v", dialedTargets)
		}
	})

	t.Run("enforces-redirect-limit", func(t *testing.T) {
		t.Parallel()
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, "http://10.20.30.40/loop", http.StatusFound)
		}))
		defer server.Close()

		client := NewSSRFHTTPClient(SSRFClientOptions{
			Policy:  SSRFPolicyAllowPrivateLAN,
			Timeout: 3 * time.Second,
			BaseDial: func(ctx context.Context, network, _ string) (net.Conn, error) {
				return (&net.Dialer{}).DialContext(ctx, network, server.Listener.Addr().String())
			},
		})
		_, err := client.Get("http://10.20.30.40/loop")
		if !errors.Is(err, ErrSSRFTooManyRedirects) {
			t.Fatalf("expected ErrSSRFTooManyRedirects, got %v", err)
		}
	})
}
