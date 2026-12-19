package doh

import (
	"bytes"
	"context"
	"crypto/ecdh"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	quic "github.com/quic-go/quic-go"
	"github.com/quic-go/quic-go/http3"
	pluginsdk "github.com/sakullla/nginx-reverse-emby/plugin-sdk/go"
)

func TestTCPAndDoTConnectionReuse(t *testing.T) {
	for _, useTLS := range []bool{false, true} {
		name := "TCP"
		if useTLS {
			name = "DoT"
		}
		t.Run(name, func(t *testing.T) {
			var accepts atomic.Int32
			var serverTLS *tls.Config
			var roots *x509.CertPool
			if useTLS {
				serverTLS = testTLSConfig(t)
				cert, err := x509.ParseCertificate(serverTLS.Certificates[0].Certificate[0])
				if err != nil {
					t.Fatal(err)
				}
				roots = x509.NewCertPool()
				roots.AddCert(cert)
			}
			ln, err := net.Listen("tcp", "127.0.0.1:0")
			if err != nil {
				t.Fatal(err)
			}
			if serverTLS != nil {
				ln = tls.NewListener(ln, serverTLS)
			}
			t.Cleanup(func() { _ = ln.Close() })
			go func() {
				for {
					conn, err := ln.Accept()
					if err != nil {
						return
					}
					accepts.Add(1)
					go func(c net.Conn) {
						defer c.Close()
						for {
							_ = c.SetDeadline(time.Now().Add(2 * time.Second))
							msg, err := readDNSMessage(c, MaxDNSResponseBytes)
							if err != nil {
								return
							}
							if err := writeDNSMessage(c, msg); err != nil {
								return
							}
						}
					}(conn)
				}
			}()

			resolver := newUpstreamResolver()
			t.Cleanup(func() { _ = resolver.Close() })
			var endpoint string
			if useTLS {
				resolver.tls = &tls.Config{RootCAs: roots}
				endpoint = encodeTestStamp(0x03, ln.Addr().String(), nil, "localhost", "")
			} else {
				endpoint = "tcp://" + ln.Addr().String()
			}
			for i := uint16(1); i <= 5; i++ {
				q := testDNSQuery(i, "reuse.example")
				got, err := resolver.Resolve(context.Background(), ResolveRequest{Endpoint: endpoint, DNSMessage: q, MaxBytes: MaxDNSResponseBytes})
				if err != nil || !bytes.Equal(got, q) {
					t.Fatalf("query %d err=%v", i, err)
				}
			}
			if got := accepts.Load(); got != 1 {
				t.Fatalf("%s accepted %d connections for 5 sequential queries, want 1", name, got)
			}
		})
	}
}

func TestDoQAndDoH3ConnectionReuse(t *testing.T) {
	t.Run("DoQ", func(t *testing.T) {
		serverTLS := testTLSConfig(t)
		cert, err := x509.ParseCertificate(serverTLS.Certificates[0].Certificate[0])
		if err != nil {
			t.Fatal(err)
		}
		roots := x509.NewCertPool()
		roots.AddCert(cert)
		listener, _ := listenBoundedQUIC(t, serverTLS, "doq")
		var quicConns atomic.Int32
		go func() {
			for {
				conn, err := listener.Accept(t.Context())
				if err != nil {
					return
				}
				quicConns.Add(1)
				go func(c *quic.Conn) {
					for {
						stream, err := c.AcceptStream(t.Context())
						if err != nil {
							return
						}
						go func(s *quic.Stream) {
							defer s.Close()
							wire, err := readDNSMessage(s, MaxDNSResponseBytes)
							if err != nil {
								return
							}
							_ = writeDNSMessage(s, wire)
						}(stream)
					}
				}(conn)
			}
		}()

		resolver := newUpstreamResolver()
		resolver.tls = &tls.Config{RootCAs: roots}
		t.Cleanup(func() { _ = resolver.Close() })
		endpoint := encodeTestStamp(0x04, listener.Addr().String(), nil, "localhost", "")
		for i := uint16(1); i <= 4; i++ {
			q := testDNSQuery(i, "doq-reuse.example")
			got, err := resolver.Resolve(context.Background(), ResolveRequest{Endpoint: endpoint, DNSMessage: q, MaxBytes: MaxDNSResponseBytes})
			if err != nil || !bytes.Equal(got, q) {
				t.Fatalf("DoQ query %d err=%v", i, err)
			}
		}
		if got := quicConns.Load(); got != 1 {
			t.Fatalf("DoQ accepted %d QUIC connections, want 1", got)
		}
	})

	t.Run("DoH3", func(t *testing.T) {
		serverTLS := testTLSConfig(t)
		cert, err := x509.ParseCertificate(serverTLS.Certificates[0].Certificate[0])
		if err != nil {
			t.Fatal(err)
		}
		roots := x509.NewCertPool()
		roots.AddCert(cert)
		listener, _ := listenBoundedQUIC(t, serverTLS, http3.NextProtoH3)
		var requests atomic.Int32
		server := &http3.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			requests.Add(1)
			wire, _ := io.ReadAll(req.Body)
			w.Header().Set("Content-Type", dnsMediaType)
			_, _ = w.Write(wire)
		})}
		t.Cleanup(func() { _ = server.Close() })
		go func() { _ = server.ServeListener(listener) }()

		resolver := newUpstreamResolver()
		resolver.tls = &tls.Config{RootCAs: roots}
		t.Cleanup(func() { _ = resolver.Close() })
		endpoint := "h3://" + listener.Addr().String() + "/dns-query"
		for i := uint16(1); i <= 4; i++ {
			q := testDNSQuery(i, "h3-reuse.example")
			got, err := resolver.Resolve(context.Background(), ResolveRequest{Endpoint: endpoint, DNSMessage: q, MaxBytes: MaxDNSResponseBytes})
			if err != nil || !bytes.Equal(got, q) {
				t.Fatalf("H3 query %d err=%v", i, err)
			}
		}
		if len(resolver.h3Pools) != 1 || requests.Load() != 4 {
			t.Fatalf("h3Pools=%d requests=%d", len(resolver.h3Pools), requests.Load())
		}
	})
}

func TestDNSCryptCertCacheAndXChaCha20V2(t *testing.T) {
	for _, esVersion := range []uint16{1, 2} {
		t.Run("esVersion="+string(rune('0'+esVersion)), func(t *testing.T) {
			providerPub, providerPriv, err := ed25519.GenerateKey(rand.Reader)
			if err != nil {
				t.Fatal(err)
			}
			resolverKey, err := ecdh.X25519().GenerateKey(rand.Reader)
			if err != nil {
				t.Fatal(err)
			}
			magic := []byte("01234567")
			now := uint32(time.Now().Unix())
			cert := buildDNSCryptCertV(esVersion, providerPriv, resolverKey.PublicKey().Bytes(), magic, now-60, now+3600)

			var certFetches atomic.Int32
			conn, err := net.ListenPacket("udp", "127.0.0.1:0")
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = conn.Close() })
			providerName := "2.dnscrypt-cert.test"
			go func() {
				buf := make([]byte, 65535)
				for {
					n, addr, readErr := conn.ReadFrom(buf)
					if readErr != nil {
						return
					}
					pkt := buf[:n]
					if len(pkt) >= 12 && binary.BigEndian.Uint16(pkt[4:6]) == 1 && questionName(pkt[12:]) == providerName {
						certFetches.Add(1)
						_, _ = conn.WriteTo(txtAnswer(pkt, cert), addr)
						continue
					}
					if n < 8+32+12+16 {
						continue
					}
					clientPK, err := ecdh.X25519().NewPublicKey(pkt[8:40])
					if err != nil {
						continue
					}
					shared, err := resolverKey.ECDH(clientPK)
					if err != nil {
						continue
					}
					nonce := make([]byte, 24)
					copy(nonce[:12], pkt[40:52])
					var boxKey, plain, boxed []byte
					var ok bool
					if esVersion == 2 {
						boxKey = hchacha20(shared, make([]byte, 16))
						plain, ok = xchachaSecretboxOpen(boxKey, nonce, pkt[52:n])
					} else {
						boxKey = hsalsa20(shared, make([]byte, 16))
						plain, ok = secretboxOpen(boxKey, nonce, pkt[52:n])
					}
					if !ok {
						continue
					}
					plain = trimDNSCryptPadding(plain)
					_, _ = rand.Read(nonce[12:])
					if esVersion == 2 {
						boxed = xchachaSecretboxSeal(boxKey, nonce, padDNSCryptQuery(plain))
					} else {
						boxed = secretboxSeal(boxKey, nonce, padDNSCryptQuery(plain))
					}
					reply := append(append([]byte(dnsCryptResolverMagic), nonce...), boxed...)
					_, _ = conn.WriteTo(reply, addr)
				}
			}()

			// Use standard LP-encoded 32-byte pk stamp format.
			stamp := encodeStandardDNSCryptStamp(conn.LocalAddr().String(), providerPub, providerName)
			resolver := newUpstreamResolver()
			t.Cleanup(func() { _ = resolver.Close() })

			var wg sync.WaitGroup
			for i := 1; i <= 5; i++ {
				wg.Add(1)
				go func(id uint16) {
					defer wg.Done()
					q := testDNSQuery(id, "dnscrypt-cached.example")
					got, err := resolver.Resolve(context.Background(), ResolveRequest{Endpoint: stamp, DNSMessage: q, MaxBytes: MaxDNSResponseBytes})
					if err != nil || !bytes.Equal(got, q) {
						t.Errorf("dnscrypt v%d query %d err=%v", esVersion, id, err)
					}
				}(uint16(i))
			}
			wg.Wait()
			if got := certFetches.Load(); got != 1 {
				t.Fatalf("DNSCrypt v%d fetched cert %d times for 5 queries, want 1", esVersion, got)
			}
		})
	}
}

func TestUDPTruncatedFallsBackToTCP(t *testing.T) {
	// Bind both UDP and TCP on the same localhost port.
	tcpLn, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = tcpLn.Close() })
	addr := tcpLn.Addr().String()
	udpConn, err := net.ListenPacket("udp", addr)
	if err != nil {
		t.Skipf("could not bind matching UDP port %s: %v", addr, err)
	}
	t.Cleanup(func() { _ = udpConn.Close() })

	var udpHits, tcpHits atomic.Int32
	go func() {
		buf := make([]byte, MaxDNSResponseBytes)
		for {
			n, from, readErr := udpConn.ReadFrom(buf)
			if readErr != nil {
				return
			}
			udpHits.Add(1)
			resp := homepagePositiveResponse(buf[:n])
			// Set TC=1 bit (0x0200).
			flags := binary.BigEndian.Uint16(resp[2:4]) | 0x0200
			binary.BigEndian.PutUint16(resp[2:4], flags)
			_, _ = udpConn.WriteTo(resp, from)
		}
	}()
	go func() {
		for {
			c, err := tcpLn.Accept()
			if err != nil {
				return
			}
			go func(conn net.Conn) {
				defer conn.Close()
				msg, err := readDNSMessage(conn, MaxDNSResponseBytes)
				if err != nil {
					return
				}
				tcpHits.Add(1)
				_ = writeDNSMessage(conn, homepagePositiveResponse(msg))
			}(c)
		}
	}()

	resolver := newUpstreamResolver()
	t.Cleanup(func() { _ = resolver.Close() })
	q := homepageDNSQuery(77, "tc-fallback.example", 1)
	resp, err := resolver.Resolve(context.Background(), ResolveRequest{Endpoint: addr, DNSMessage: q, MaxBytes: MaxDNSResponseBytes})
	if err != nil {
		t.Fatalf("Resolve err=%v", err)
	}
	if binary.BigEndian.Uint16(resp[2:4])&0x0200 != 0 {
		t.Fatal("expected non-truncated TCP response after TC=1 fallback")
	}
	if udpHits.Load() != 1 || tcpHits.Load() != 1 {
		t.Fatalf("udpHits=%d tcpHits=%d, want 1 and 1", udpHits.Load(), tcpHits.Load())
	}
}

func TestECSSubnetMaskCacheKeyPrivateFilterAndDisable(t *testing.T) {
	t.Run("same-slash24-hits-cache", func(t *testing.T) {
		var calls atomic.Int32
		service, err := NewService(ConfigurationFromPlugin(PluginConfig{}), RuntimeAdapters{
			Resolver: ResolverFunc(func(_ context.Context, req ResolveRequest) ([]byte, error) {
				calls.Add(1)
				return homepagePositiveResponse(req.DNSMessage), nil
			}),
		})
		if err != nil {
			t.Fatal(err)
		}
		q := homepageDNSQuery(1, "ecs-mask.example", 1)
		if _, err := service.Serve(context.Background(), HTTPRequest{Method: "POST", ContentType: dnsMediaType, Accept: dnsMediaType, Forwarded: "for=203.0.113.10", Body: q}); err != nil {
			t.Fatal(err)
		}
		resp2, err := service.Serve(context.Background(), HTTPRequest{Method: "POST", ContentType: dnsMediaType, Accept: dnsMediaType, Forwarded: "for=203.0.113.200", Body: q})
		if err != nil || !resp2.CacheHit || calls.Load() != 1 {
			t.Fatalf("same /24 cache hit=%v calls=%d err=%v", resp2.CacheHit, calls.Load(), err)
		}
		// Different /24 must miss cache.
		resp3, err := service.Serve(context.Background(), HTTPRequest{Method: "POST", ContentType: dnsMediaType, Accept: dnsMediaType, Forwarded: "for=203.0.114.10", Body: q})
		if err != nil || resp3.CacheHit || calls.Load() != 2 {
			t.Fatalf("different /24 cache hit=%v calls=%d err=%v", resp3.CacheHit, calls.Load(), err)
		}
	})

	t.Run("private-ips-never-inject-ecs", func(t *testing.T) {
		for _, ip := range []string{"127.0.0.1", "10.0.0.5", "192.168.1.20", "172.16.0.1", "169.254.1.1", "100.64.1.1", "[::1]", "[fc00::1]", "[fe80::1]"} {
			var outbound []byte
			service, err := NewService(ConfigurationFromPlugin(PluginConfig{}), RuntimeAdapters{
				Resolver: ResolverFunc(func(_ context.Context, req ResolveRequest) ([]byte, error) {
					outbound = append([]byte(nil), req.DNSMessage...)
					return homepagePositiveResponse(req.DNSMessage), nil
				}),
			})
			if err != nil {
				t.Fatal(err)
			}
			q := homepageDNSQuery(2, "private.example", 1)
			if _, err := service.Serve(context.Background(), HTTPRequest{Method: "POST", ContentType: dnsMediaType, Accept: dnsMediaType, Forwarded: "for=" + ip, Body: q}); err != nil {
				t.Fatalf("ip=%s err=%v", ip, err)
			}
			if binary.BigEndian.Uint16(outbound[10:12]) != 0 {
				t.Fatalf("private IP %s leaked ECS into outbound query", ip)
			}
		}
	})

	t.Run("ecs-disabled-opt-out", func(t *testing.T) {
		disabled := false
		var outbound []byte
		service, err := NewService(ConfigurationFromPlugin(PluginConfig{ECSEnabled: &disabled}), RuntimeAdapters{
			Resolver: ResolverFunc(func(_ context.Context, req ResolveRequest) ([]byte, error) {
				outbound = append([]byte(nil), req.DNSMessage...)
				return homepagePositiveResponse(req.DNSMessage), nil
			}),
		})
		if err != nil {
			t.Fatal(err)
		}
		q := homepageDNSQuery(3, "no-ecs-cfg.example", 1)
		if _, err := service.Serve(context.Background(), HTTPRequest{Method: "POST", ContentType: dnsMediaType, Accept: dnsMediaType, Forwarded: "for=203.0.113.40", Body: q}); err != nil {
			t.Fatal(err)
		}
		if binary.BigEndian.Uint16(outbound[10:12]) != 0 {
			t.Fatal("ecs_enabled=false still injected ECS")
		}
	})
}

func TestNegativeWithoutSOAAndErrorCodesPassThroughNot502(t *testing.T) {
	cases := []struct {
		name  string
		rcode uint16
	}{
		{"nxdomain-no-soa", 3},
		{"nodata-no-soa", 0},
		{"servfail", 2},
		{"refused", 5},
		{"formerr", 1},
		{"notimp", 4},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var calls atomic.Int32
			service, err := NewService(ConfigurationFromPlugin(PluginConfig{}), RuntimeAdapters{
				Resolver: ResolverFunc(func(_ context.Context, req ResolveRequest) ([]byte, error) {
					calls.Add(1)
					return buildEmptyRcodeResponse(req.DNSMessage, tc.rcode), nil
				}),
			})
			if err != nil {
				t.Fatal(err)
			}
			q := homepageDNSQuery(10, tc.name+".example", 1)
			rec := httptest.NewRecorder()
			service.ServeHTTP(rec, homepageDNSRequest(http.MethodPost, q))
			if rec.Code != http.StatusOK {
				t.Fatalf("%s status=%d want 200", tc.name, rec.Code)
			}
			if rec.Header().Get("Cache-Control") != "max-age=0" {
				t.Fatalf("%s Cache-Control=%q want max-age=0", tc.name, rec.Header().Get("Cache-Control"))
			}
			gotRcode := binary.BigEndian.Uint16(rec.Body.Bytes()[2:4]) & 0x000f
			if gotRcode != tc.rcode {
				t.Fatalf("%s rcode=%d want %d", tc.name, gotRcode, tc.rcode)
			}
			// Second request must NOT be served from cache.
			rec2 := httptest.NewRecorder()
			service.ServeHTTP(rec2, homepageDNSRequest(http.MethodPost, q))
			if calls.Load() != 2 {
				t.Fatalf("%s unexpectedly cached calls=%d", tc.name, calls.Load())
			}
		})
	}
}

func TestMultiDomainSplitRouting(t *testing.T) {
	upstreams, err := parseUpstreamText("[/a.com/b.com/]https://ab.example/dns-query\nhttps://default.example/dns-query")
	if err != nil {
		t.Fatal(err)
	}
	var seen []string
	service, err := NewService(Configuration{Upstreams: upstreams}, RuntimeAdapters{
		Resolver: ResolverFunc(func(_ context.Context, req ResolveRequest) ([]byte, error) {
			seen = append(seen, req.Endpoint)
			return homepagePositiveResponse(req.DNSMessage), nil
		}),
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, domain := range []string{"www.a.com", "api.b.com", "other.org"} {
		if _, err := service.Serve(context.Background(), HTTPRequest{
			Method: "POST", ContentType: dnsMediaType, Accept: dnsMediaType,
			Body: homepageDNSQuery(1, domain, 1),
		}); err != nil {
			t.Fatal(err)
		}
	}
	want := []string{"https://ab.example/dns-query", "https://ab.example/dns-query", "https://default.example/dns-query"}
	if strings.Join(seen, ",") != strings.Join(want, ",") {
		t.Fatalf("seen=%v want=%v", seen, want)
	}
}

func TestCacheErrorsDegradeGracefullyToUpstream(t *testing.T) {
	var calls atomic.Int32
	service, err := NewService(ConfigurationFromPlugin(PluginConfig{}), RuntimeAdapters{
		Cache: failingCache{},
		Resolver: ResolverFunc(func(_ context.Context, req ResolveRequest) ([]byte, error) {
			calls.Add(1)
			return homepagePositiveResponse(req.DNSMessage), nil
		}),
	})
	if err != nil {
		t.Fatal(err)
	}
	rec := httptest.NewRecorder()
	service.ServeHTTP(rec, homepageDNSRequest(http.MethodPost, homepageDNSQuery(42, "cache-degrade.example", 1)))
	if rec.Code != http.StatusOK || calls.Load() != 1 {
		t.Fatalf("status=%d calls=%d", rec.Code, calls.Load())
	}
}

func TestParallelAndFastestUpstreamModes(t *testing.T) {
	for _, mode := range []string{UpstreamModeParallel, UpstreamModeFastest} {
		t.Run(mode, func(t *testing.T) {
			service, err := NewService(Configuration{
				UpstreamMode: mode,
				Upstreams: []Upstream{
					{ID: "slow", Endpoint: "https://slow.example/dns-query", Enabled: true},
					{ID: "fast", Endpoint: "https://fast.example/dns-query", Enabled: true},
				},
			}, RuntimeAdapters{
				Resolver: ResolverFunc(func(ctx context.Context, req ResolveRequest) ([]byte, error) {
					if req.Endpoint == "https://slow.example/dns-query" {
						select {
						case <-time.After(120 * time.Millisecond):
						case <-ctx.Done():
							return nil, ctx.Err()
						}
					}
					return homepagePositiveResponse(req.DNSMessage), nil
				}),
			})
			if err != nil {
				t.Fatal(err)
			}
			start := time.Now()
			resp, err := service.Serve(context.Background(), HTTPRequest{
				Method: "POST", ContentType: dnsMediaType, Accept: dnsMediaType,
				Body: homepageDNSQuery(7, "race.example", 1),
			})
			if err != nil || resp.Status != "200" {
				t.Fatalf("mode=%s resp=%#v err=%v", mode, resp, err)
			}
			if time.Since(start) > 90*time.Millisecond {
				t.Fatalf("mode=%s took %v, did not pick fast upstream", mode, time.Since(start))
			}
		})
	}
}

func TestStaticHostsRewritesAndBlockRules(t *testing.T) {
	var upstreamCalls atomic.Int32
	cfg := ConfigurationFromPlugin(PluginConfig{
		Hosts: map[string][]string{
			"app.internal":   {"10.10.0.5", "fd00::5"},
			"*.svc.internal": {"10.10.1.8"},
		},
		Rewrites: map[string]string{
			"alias.internal": "app.internal",
		},
		BlockDomains: []string{"ads.example", "*.tracker.example"},
		BlockMode:    BlockModeNXDomain,
	})
	service, err := NewService(cfg, RuntimeAdapters{
		Resolver: ResolverFunc(func(_ context.Context, req ResolveRequest) ([]byte, error) {
			upstreamCalls.Add(1)
			return homepagePositiveResponse(req.DNSMessage), nil
		}),
	})
	if err != nil {
		t.Fatal(err)
	}

	// Static A & AAAA host via /resolve
	for _, tc := range []struct {
		query string
		want  string
	}{
		{"name=app.internal&type=A", "10.10.0.5"},
		{"name=app.internal&type=AAAA", "fd00::5"},
		{"name=db.svc.internal&type=A", "10.10.1.8"},
	} {
		rec := httptest.NewRecorder()
		service.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/resolve?"+tc.query, nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("%s status=%d", tc.query, rec.Code)
		}
		var out DNSJSONResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
			t.Fatal(err)
		}
		if out.Status != 0 || len(out.Answer) != 1 || out.Answer[0].Data != tc.want {
			t.Fatalf("%s got=%#v want=%s", tc.query, out, tc.want)
		}
	}

	// Static rewrite (CNAME + chained static host)
	rec := httptest.NewRecorder()
	service.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/resolve?name=alias.internal&type=A", nil))
	var rewriteOut DNSJSONResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &rewriteOut); err != nil {
		t.Fatal(err)
	}
	if len(rewriteOut.Answer) != 2 || rewriteOut.Answer[0].Type != 5 || rewriteOut.Answer[0].Data != "app.internal." || rewriteOut.Answer[1].Data != "10.10.0.5" {
		t.Fatalf("rewrite got=%#v", rewriteOut)
	}

	// Blocked domain -> NXDOMAIN on both /resolve and /dns-query
	for _, domain := range []string{"ads.example", "pixel.tracker.example"} {
		r := httptest.NewRecorder()
		service.ServeHTTP(r, httptest.NewRequest(http.MethodGet, "/resolve?name="+domain+"&type=A", nil))
		var blocked DNSJSONResponse
		_ = json.Unmarshal(r.Body.Bytes(), &blocked)
		if blocked.Status != 3 {
			t.Fatalf("%s status=%d want 3 (NXDOMAIN)", domain, blocked.Status)
		}
		wireRec := httptest.NewRecorder()
		service.ServeHTTP(wireRec, homepageDNSRequest(http.MethodPost, homepageDNSQuery(9, domain, 1)))
		if wireRec.Code != http.StatusOK || (binary.BigEndian.Uint16(wireRec.Body.Bytes()[2:4])&0x000f) != 3 {
			t.Fatalf("%s wire rcode != 3", domain)
		}
	}

	if upstreamCalls.Load() != 0 {
		t.Fatalf("static rules leaked %d calls to upstream", upstreamCalls.Load())
	}

	// BlockModeZeroIP returns 0.0.0.0 / ::
	zeroSvc, err := NewService(ConfigurationFromPlugin(PluginConfig{
		BlockDomains: []string{"ads.example"},
		BlockMode:    BlockModeZeroIP,
	}), RuntimeAdapters{
		Resolver: ResolverFunc(func(_ context.Context, _ ResolveRequest) ([]byte, error) {
			t.Fatal("zero_ip blocked domain hit upstream")
			return nil, nil
		}),
	})
	if err != nil {
		t.Fatal(err)
	}
	zA := httptest.NewRecorder()
	zeroSvc.ServeHTTP(zA, httptest.NewRequest(http.MethodGet, "/resolve?name=ads.example&type=A", nil))
	var zOut DNSJSONResponse
	_ = json.Unmarshal(zA.Body.Bytes(), &zOut)
	if zOut.Status != 0 || len(zOut.Answer) != 1 || zOut.Answer[0].Data != "0.0.0.0" {
		t.Fatalf("zero_ip A got=%#v", zOut)
	}
	zAAAA := httptest.NewRecorder()
	zeroSvc.ServeHTTP(zAAAA, httptest.NewRequest(http.MethodGet, "/resolve?name=ads.example&type=AAAA", nil))
	var zOut6 DNSJSONResponse
	_ = json.Unmarshal(zAAAA.Body.Bytes(), &zOut6)
	if zOut6.Status != 0 || len(zOut6.Answer) != 1 || zOut6.Answer[0].Data != "::" {
		t.Fatalf("zero_ip AAAA got=%#v", zOut6)
	}
}

func TestConfigValidationRejectsCyclesAndInvalidFields(t *testing.T) {
	controller, err := NewController(ControllerConfig{PackageDigest: "pkg", ArtifactDigest: "art"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := controller.Handshake(context.Background(), pluginsdk.RPCHandshakeRequest{
		ABI: pluginsdk.RPCABIV1, PluginID: PluginID, PluginVersion: PluginVersion,
		PackageDigest: "pkg", ArtifactDigest: "art",
		GrantedScopes: []string{pluginsdk.PermissionHTTPOutbound}, Generation: "g1",
		RequiredFeatures: []string{pluginsdk.RPCFeatureHTTPBackendProviderV1},
	}); err != nil {
		t.Fatal(err)
	}

	invalidConfigs := []string{
		`{"upstream_mode":"bogus"}`,
		`{"request_timeout_ms":0}`,
		`{"request_timeout_ms":50}`,
		`{"upstream_timeout_ms":0}`,
		`{"request_timeout_ms":500,"upstream_timeout_ms":1000}`,
		`{"max_concurrency":0}`,
		`{"max_concurrency":257}`,
		`{"cache_entries":0}`,
		`{"cache_entries":4097}`,
		`{"cache_bytes":0}`,
		`{"cache_bytes":65534}`,
		`{"ecs_ipv4_prefix":33}`,
		`{"ecs_ipv6_prefix":129}`,
		`{"hosts":{"bad host":["1.2.3.4"]}}`,
		`{"hosts":{"ok.example":["not-an-ip"]}}`,
		`{"rewrites":{"a.example":"b.example","b.example":"a.example"}}`,
		`{"rewrites":{"loop.example":"loop.example"}}`,
		`{"block_mode":"drop"}`,
		`{"upstreams":"sdns://AA=="}`,
		`{"upstreams":"` + strings.Repeat("a", MaxUpstreamsConfigBytes+1) + `"}`,
	}
	for _, raw := range invalidConfigs {
		if resp := controller.Prepare(context.Background(), pluginsdk.LifecycleRequest{Generation: "g1", Config: []byte(raw)}); resp.Error == nil {
			t.Fatalf("accepted invalid config %s", raw)
		}
	}

	// Valid rich config must succeed on a fresh controller.
	fresh, err := NewController(ControllerConfig{PackageDigest: "pkg", ArtifactDigest: "art"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := fresh.Handshake(context.Background(), pluginsdk.RPCHandshakeRequest{
		ABI: pluginsdk.RPCABIV1, PluginID: PluginID, PluginVersion: PluginVersion,
		PackageDigest: "pkg", ArtifactDigest: "art",
		GrantedScopes: []string{pluginsdk.PermissionHTTPOutbound}, Generation: "g1",
		RequiredFeatures: []string{pluginsdk.RPCFeatureHTTPBackendProviderV1},
	}); err != nil {
		t.Fatal(err)
	}
	valid := `{"upstream_mode":"fastest","request_timeout_ms":3000,"upstream_timeout_ms":1200,"max_concurrency":16,"cache_entries":512,"cache_bytes":2097152,"min_ttl_seconds":5,"max_ttl_seconds":600,"ecs_enabled":true,"ecs_ipv4_prefix":24,"ecs_ipv6_prefix":56,"hosts":{"app.local":["192.0.2.10"]},"rewrites":{"www.local":"app.local"},"block_domains":["*.ads.local"],"block_mode":"nxdomain"}`
	if resp := fresh.Prepare(context.Background(), pluginsdk.LifecycleRequest{Generation: "g1", Config: []byte(valid)}); resp.Error != nil {
		t.Fatalf("valid config rejected: %v", resp.Error)
	}
}

func TestDNSStampCertHashPinningAndBootstrapIP(t *testing.T) {
	serverTLS := testTLSConfig(t)
	cert, err := x509.ParseCertificate(serverTLS.Certificates[0].Certificate[0])
	if err != nil {
		t.Fatal(err)
	}
	roots := x509.NewCertPool()
	roots.AddCert(cert)
	goodHash := sha256.Sum256(cert.RawTBSCertificate)
	badHash := sha256.Sum256([]byte("wrong-cert"))

	srv := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		w.Header().Set("Content-Type", dnsMediaType)
		_, _ = w.Write(body)
	}))
	srv.TLS = serverTLS
	srv.StartTLS()
	t.Cleanup(srv.Close)

	host, port, _ := net.SplitHostPort(srv.Listener.Addr().String())
	goodStamp := encodeDoHStampWithHash(net.JoinHostPort(host, port), goodHash[:], "localhost", "/dns-query")
	badStamp := encodeDoHStampWithHash(net.JoinHostPort(host, port), badHash[:], "localhost", "/dns-query")

	resolver := newUpstreamResolver()
	resolver.tls = &tls.Config{RootCAs: roots}
	t.Cleanup(func() { _ = resolver.Close() })

	q := testDNSQuery(11, "stamp-pin.example")
	got, err := resolver.Resolve(context.Background(), ResolveRequest{Endpoint: goodStamp, DNSMessage: q, MaxBytes: MaxDNSResponseBytes})
	if err != nil || !bytes.Equal(got, q) {
		t.Fatalf("pinned stamp failed: err=%v", err)
	}
	if _, err := resolver.Resolve(context.Background(), ResolveRequest{Endpoint: badStamp, DNSMessage: q, MaxBytes: MaxDNSResponseBytes}); err == nil {
		t.Fatal("mismatched cert hash stamp was accepted")
	}
}

func TestDoQConcurrentStreamCancelPreservesPooledConn(t *testing.T) {
	serverTLS := testTLSConfig(t)
	cert, err := x509.ParseCertificate(serverTLS.Certificates[0].Certificate[0])
	if err != nil {
		t.Fatal(err)
	}
	roots := x509.NewCertPool()
	roots.AddCert(cert)
	listener, _ := listenBoundedQUIC(t, serverTLS, "doq")

	var quicConns atomic.Int32
	slowStarted := make(chan struct{})
	cancelStarted := make(chan struct{})
	releaseSlow := make(chan struct{})
	var slowOnce, cancelOnce sync.Once

	go func() {
		for {
			conn, err := listener.Accept(t.Context())
			if err != nil {
				return
			}
			quicConns.Add(1)
			go func(c *quic.Conn) {
				for {
					stream, err := c.AcceptStream(t.Context())
					if err != nil {
						return
					}
					go func(s *quic.Stream) {
						defer s.Close()
						wire, err := readDNSMessage(s, MaxDNSResponseBytes)
						if err != nil {
							return
						}
						name := questionName(wire[12:])
						switch name {
						case "slow.doq.example":
							slowOnce.Do(func() { close(slowStarted) })
							select {
							case <-releaseSlow:
							case <-t.Context().Done():
								return
							}
						case "cancel.doq.example":
							cancelOnce.Do(func() { close(cancelStarted) })
							<-s.Context().Done()
							return
						}
						_ = writeDNSMessage(s, wire)
					}(stream)
				}
			}(conn)
		}
	}()

	resolver := newUpstreamResolver()
	resolver.tls = &tls.Config{RootCAs: roots}
	t.Cleanup(func() { _ = resolver.Close() })
	endpoint := encodeTestStamp(0x04, listener.Addr().String(), nil, "localhost", "")

	// Warm up pooled DoQ connection.
	warmQ := testDNSQuery(1, "warm.doq.example")
	if got, err := resolver.Resolve(context.Background(), ResolveRequest{Endpoint: endpoint, DNSMessage: warmQ, MaxBytes: MaxDNSResponseBytes}); err != nil || !bytes.Equal(got, warmQ) {
		t.Fatalf("warm DoQ err=%v", err)
	}

	// Start concurrent slow query (healthy sibling) and cancelled query.
	slowQ := testDNSQuery(2, "slow.doq.example")
	slowDone := make(chan error, 1)
	go func() {
		got, err := resolver.Resolve(context.Background(), ResolveRequest{Endpoint: endpoint, DNSMessage: slowQ, MaxBytes: MaxDNSResponseBytes})
		if err != nil {
			slowDone <- err
			return
		}
		if !bytes.Equal(got, slowQ) {
			slowDone <- errors.New("slow response mismatch")
			return
		}
		slowDone <- nil
	}()

	<-slowStarted

	cancelCtx, cancel := context.WithCancel(context.Background())
	cancelDone := make(chan error, 1)
	go func() {
		_, err := resolver.Resolve(cancelCtx, ResolveRequest{Endpoint: endpoint, DNSMessage: testDNSQuery(3, "cancel.doq.example"), MaxBytes: MaxDNSResponseBytes})
		cancelDone <- err
	}()

	<-cancelStarted
	cancel()

	if err := <-cancelDone; err == nil {
		t.Fatal("expected cancelled DoQ query to fail")
	}

	// Release slow sibling and verify it completes cleanly on the same QUIC conn.
	close(releaseSlow)
	if err := <-slowDone; err != nil {
		t.Fatalf("sibling DoQ query aborted by cancelled stream: %v", err)
	}

	// Subsequent query should still reuse the same pooled QUIC connection.
	afterQ := testDNSQuery(4, "after.doq.example")
	if got, err := resolver.Resolve(context.Background(), ResolveRequest{Endpoint: endpoint, DNSMessage: afterQ, MaxBytes: MaxDNSResponseBytes}); err != nil || !bytes.Equal(got, afterQ) {
		t.Fatalf("post-cancel DoQ query err=%v", err)
	}
	if got := quicConns.Load(); got != 1 {
		t.Fatalf("DoQ accepted %d QUIC connections across concurrent cancel, want 1", got)
	}
}

func TestDoQEvictDefersCloseUntilActiveStreamsDrain(t *testing.T) {
	serverTLS := testTLSConfig(t)
	cert, err := x509.ParseCertificate(serverTLS.Certificates[0].Certificate[0])
	if err != nil {
		t.Fatal(err)
	}
	roots := x509.NewCertPool()
	roots.AddCert(cert)
	listener, _ := listenBoundedQUIC(t, serverTLS, "doq")

	slowStarted := make(chan struct{})
	releaseSlow := make(chan struct{})
	var slowOnce sync.Once

	go func() {
		for {
			conn, err := listener.Accept(t.Context())
			if err != nil {
				return
			}
			go func(c *quic.Conn) {
				for {
					stream, err := c.AcceptStream(t.Context())
					if err != nil {
						return
					}
					go func(s *quic.Stream) {
						defer s.Close()
						wire, err := readDNSMessage(s, MaxDNSResponseBytes)
						if err != nil {
							return
						}
						if questionName(wire[12:]) == "sibling.doq.example" {
							slowOnce.Do(func() { close(slowStarted) })
							<-releaseSlow
						}
						_ = writeDNSMessage(s, wire)
					}(stream)
				}
			}(conn)
		}
	}()

	resolver := newUpstreamResolver()
	resolver.tls = &tls.Config{RootCAs: roots}
	t.Cleanup(func() { _ = resolver.Close() })
	spec, err := parseTransportSpec(encodeTestStamp(0x04, listener.Addr().String(), nil, "localhost", ""))
	if err != nil {
		t.Fatal(err)
	}
	slot := resolver.getDoQSlot("doq-evict-test")
	entry1, _, err := resolver.acquireDoQConn(context.Background(), slot, spec)
	if err != nil {
		t.Fatal(err)
	}
	entry2, reused, err := resolver.acquireDoQConn(context.Background(), slot, spec)
	if err != nil || !reused || entry2 != entry1 {
		t.Fatalf("expected shared entry reused=%v err=%v", reused, err)
	}

	// Simulate stream 1 evicting while stream 2 is still in flight.
	done := make(chan error, 1)
	go func() {
		q := testDNSQuery(9, "sibling.doq.example")
		got, err := exchangeDoQOnConn(context.Background(), entry2.conn, q, MaxDNSResponseBytes)
		resolver.releaseDoQConn(slot, entry2, false)
		if err != nil {
			done <- err
			return
		}
		if !bytes.Equal(got, q) {
			done <- errors.New("mismatch")
			return
		}
		done <- nil
	}()
	<-slowStarted

	resolver.releaseDoQConn(slot, entry1, true)
	if entry1.conn.Context().Err() != nil {
		t.Fatal("evicting with active sibling stream closed QUIC connection prematurely")
	}

	close(releaseSlow)
	if err := <-done; err != nil {
		t.Fatalf("in-flight sibling stream failed after evict: %v", err)
	}
	if entry1.conn.Context().Err() == nil {
		t.Fatal("retired QUIC connection was not closed after last active stream drained")
	}
}

func TestHTTPSClientTimeoutSupportsMaxSchemaUpstreamTimeout(t *testing.T) {
	resolver := newUpstreamResolver()
	t.Cleanup(func() { _ = resolver.Close() })
	if resolver.https.client.Timeout < 10*time.Second {
		t.Fatalf("default https client Timeout=%v caps 10s schema max upstream_timeout_ms", resolver.https.client.Timeout)
	}
	spec := transportSpec{kind: transportHTTPS, httpsURL: "https://dns.example/dns-query", sni: "dns.example", bootstrapAddrs: []string{"127.0.0.1:443"}}
	pooled := resolver.getOrCreateHTTPSClient("test-key", spec)
	if pooled.client.Timeout < 10*time.Second {
		t.Fatalf("pooled https client Timeout=%v caps 10s schema max upstream_timeout_ms", pooled.client.Timeout)
	}
}

func TestDNSCryptRejectsMismatchedEchoedClientNonce(t *testing.T) {
	providerPub, providerPriv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	resolverKey, err := ecdh.X25519().GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	magic := []byte("01234567")
	now := uint32(time.Now().Unix())
	cert := buildDNSCryptCertV(2, providerPriv, resolverKey.PublicKey().Bytes(), magic, now-60, now+3600)

	conn, err := net.ListenPacket("udp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	providerName := "2.dnscrypt-cert.badnonce"
	go func() {
		buf := make([]byte, 65535)
		for {
			n, addr, readErr := conn.ReadFrom(buf)
			if readErr != nil {
				return
			}
			pkt := buf[:n]
			if len(pkt) >= 12 && binary.BigEndian.Uint16(pkt[4:6]) == 1 && questionName(pkt[12:]) == providerName {
				_, _ = conn.WriteTo(txtAnswer(pkt, cert), addr)
				continue
			}
			// Send a response with corrupted echoed client nonce.
			badReply := append([]byte(dnsCryptResolverMagic), make([]byte, 24+32)...)
			_, _ = conn.WriteTo(badReply, addr)
		}
	}()

	stamp := encodeStandardDNSCryptStamp(conn.LocalAddr().String(), providerPub, providerName)
	resolver := newUpstreamResolver()
	t.Cleanup(func() { _ = resolver.Close() })
	_, err = resolver.Resolve(context.Background(), ResolveRequest{
		Endpoint:   stamp,
		DNSMessage: testDNSQuery(19, "badnonce.example"),
		MaxBytes:   MaxDNSResponseBytes,
	})
	if err == nil {
		t.Fatal("accepted DNSCrypt response with mismatched client nonce")
	}
}

type failingCache struct{}

func (failingCache) Get(context.Context, string, uint64) (CacheEntry, bool, error) {
	return CacheEntry{}, false, errors.New("cache read boom")
}
func (failingCache) Put(context.Context, string, CacheEntry) error {
	return errors.New("cache write boom")
}
func (failingCache) Reset(context.Context, string) error { return nil }

func buildEmptyRcodeResponse(query []byte, rcode uint16) []byte {
	offset := 12
	for offset < len(query) && query[offset] != 0 {
		offset += int(query[offset]) + 1
	}
	questionEnd := offset + 5
	resp := append([]byte(nil), query[:questionEnd]...)
	binary.BigEndian.PutUint16(resp[2:4], 0x8180|(rcode&0x000f))
	binary.BigEndian.PutUint16(resp[6:8], 0)
	binary.BigEndian.PutUint16(resp[8:10], 0)
	binary.BigEndian.PutUint16(resp[10:12], 0)
	return resp
}

func buildDNSCryptCertV(esVersion uint16, providerPriv ed25519.PrivateKey, resolverPK, magic []byte, start, end uint32) []byte {
	cert := make([]byte, 124)
	binary.BigEndian.PutUint32(cert[:4], dnsCryptCertMagic)
	binary.BigEndian.PutUint16(cert[4:6], esVersion)
	copy(cert[72:104], resolverPK)
	copy(cert[104:112], magic)
	binary.BigEndian.PutUint32(cert[112:116], 1)
	binary.BigEndian.PutUint32(cert[116:120], start)
	binary.BigEndian.PutUint32(cert[120:124], end)
	copy(cert[8:72], ed25519.Sign(providerPriv, cert[72:124]))
	return cert
}

func encodeStandardDNSCryptStamp(address string, pk []byte, providerName string) string {
	payload := []byte{0x01, 0, 0, 0, 0, 0, 0, 0, 0}
	payload = append(payload, byte(len(address)))
	payload = append(payload, address...)
	payload = append(payload, byte(len(pk)))
	payload = append(payload, pk...)
	payload = append(payload, byte(len(providerName)))
	payload = append(payload, providerName...)
	return "sdns://" + base64.RawURLEncoding.EncodeToString(payload)
}

func encodeDoHStampWithHash(address string, hash []byte, hostname, path string) string {
	payload := []byte{0x02, 0, 0, 0, 0, 0, 0, 0, 0}
	payload = append(payload, byte(len(address)))
	payload = append(payload, address...)
	payload = append(payload, byte(len(hash)))
	payload = append(payload, hash...)
	payload = append(payload, byte(len(hostname)))
	payload = append(payload, hostname...)
	payload = append(payload, byte(len(path)))
	payload = append(payload, path...)
	return "sdns://" + base64.RawURLEncoding.EncodeToString(payload)
}
