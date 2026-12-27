package doh

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net"
	"sync/atomic"
	"testing"
	"time"
)

func loopbackDNS(t testing.TB, respond bool) (string, <-chan struct{}) {
	t.Helper()
	conn, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatal(err)
	}
	received := make(chan struct{}, 1)
	done := make(chan struct{})
	go func() {
		defer close(done)
		var data [4096]byte
		for {
			n, addr, err := conn.ReadFromUDPAddrPort(data[:])
			if err != nil {
				return
			}
			select {
			case received <- struct{}{}:
			default:
			}
			if respond {
				if _, err = conn.WriteToUDPAddrPort(data[:n], addr); err != nil {
					return
				}
			}
		}
	}()
	t.Cleanup(func() { _ = conn.Close(); <-done })
	return conn.LocalAddr().String(), received
}

func TestDoHCancellationReleasesBlockingTransports(t *testing.T) {
	query := homepageDNSQuery(17, "wait.example", 1)
	for _, network := range []string{"udp", "tcp", "pooled-tcp"} {
		t.Run(network, func(t *testing.T) {
			scope, cancel := context.WithTimeout(t.Context(), 5*time.Second)
			defer cancel()
			result := make(chan error, 1)
			var started <-chan struct{}
			if network == "udp" {
				addr, received := loopbackDNS(t, false)
				started = received
				go func() { _, err := exchangePacket(scope, "udp", addr, query, MaxDNSResponseBytes); result <- err }()
			} else {
				resolver := newUpstreamResolver()
				t.Cleanup(func() { _ = resolver.Close() })
				sender, peer := net.Pipe()
				t.Cleanup(func() { _ = peer.Close(); _ = sender.Close() })
				ready := make(chan struct{})
				started = ready
				go func() {
					if _, err := readDNSMessage(peer, MaxDNSResponseBytes); err == nil {
						close(ready)
					}
				}()
				if network == "pooled-tcp" {
					resolver.getStreamPool("test").put(sender, time.Now())
				}
				go func() {
					_, err := resolver.exchangePooledStream(scope, "test", func(context.Context) (net.Conn, error) { return sender, nil }, query, MaxDNSResponseBytes)
					result <- err
				}()
			}
			select {
			case <-started:
			case err := <-result:
				t.Fatalf("transport ended before upstream read query: %v", err)
			case <-scope.Done():
				t.Fatal("missing query")
			}
			start := time.Now()
			cancel()
			select {
			case err := <-result:
				if !errors.Is(err, context.Canceled) {
					t.Fatalf("cancellation reported as %v", err)
				}
				t.Logf("pending %s read released in %s", network, time.Since(start))
			case <-time.After(500 * time.Millisecond):
				t.Fatal("transport kept its read slot after caller canceled")
			}
		})
	}
}

func TestDoHFastestUsesPeriodicProbes(t *testing.T) {
	cfg := Configuration{UpstreamMode: UpstreamModeFastest, Upstreams: []Upstream{
		{ID: "slow", Endpoint: "https://slow.example/dns-query", Enabled: true},
		{ID: "fast", Endpoint: "https://fast.example/dns-query", Enabled: true},
	}}
	var slow, fast atomic.Int32
	probes := make(chan struct{}, 2)
	svc, err := NewService(cfg, RuntimeAdapters{Resolver: ResolverFunc(func(ctx context.Context, r ResolveRequest) ([]byte, error) {
		if r.Endpoint == cfg.Upstreams[0].Endpoint {
			slow.Add(1)
			select {
			case probes <- struct{}{}:
			default:
			}
			<-ctx.Done()
			return nil, ctx.Err()
		}
		if n := fast.Add(1); n == 1 || n == 33 {
			select {
			case <-probes:
			case <-ctx.Done():
				return nil, ctx.Err()
			}
		}
		return homepagePositiveResponse(r.DNSMessage), nil
	})})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = svc.Close(context.Background()) })
	for i := 1; i <= 64; i++ {
		response, err := svc.Serve(t.Context(), HTTPRequest{Method: "POST", ContentType: dnsMediaType, Accept: dnsMediaType, Body: homepageDNSQuery(uint16(i), fmt.Sprintf("n%d.example", i), 1)})
		if err != nil || response.Status != "200" {
			t.Fatalf("%d: status=%s err=%v", i, response.Status, err)
		}
	}
	if fast.Load() != 64 || slow.Load() != 2 {
		t.Fatalf("64 uncached queries used fast=%d slow=%d, expected two probes", fast.Load(), slow.Load())
	}
	for _, status := range svc.Statuses() {
		if status.Failures != 0 {
			t.Fatalf("canceled probe marked failed: %+v", status)
		}
	}
}

func BenchmarkUDPRoundTrip(b *testing.B) {
	address, _ := loopbackDNS(b, true)
	query := homepageDNSQuery(17, "echo.example", 1)
	b.ReportAllocs()
	for b.Loop() {
		raw, err := exchangePacket(b.Context(), "udp", address, query, MaxDNSResponseBytes)
		if err != nil || !bytes.Equal(raw, query) {
			b.Fatal(err)
		}
	}
}

// The old request may be canceled immediately after a successful reply.
// Its callback must never set a deadline on the next request's socket.
func TestDoHStreamReuseDetachesCancellation(t *testing.T) {
	resolver := newUpstreamResolver()
	defer resolver.Close()
	sender, server := net.Pipe()
	defer sender.Close()
	defer server.Close()
	go func() {
		for {
			frame, err := readDNSMessage(server, MaxDNSResponseBytes)
			if err != nil || writeDNSMessage(server, frame) != nil {
				return
			}
		}
	}()
	dials := 0
	dial := func(context.Context) (net.Conn, error) {
		dials++
		if dials != 1 {
			return nil, ErrUpstreamFailed
		}
		return sender, nil
	}
	for i := 1; i <= 48; i++ {
		ctx, cancel := context.WithTimeout(t.Context(), time.Second)
		query := homepageDNSQuery(uint16(i), "reuse.example", 1)
		raw, err := resolver.exchangePooledStream(ctx, "reuse", dial, query, MaxDNSResponseBytes)
		cancel()
		if err != nil || !bytes.Equal(raw, query) || dials != 1 {
			t.Fatalf("query %d dials=%d err=%v", i, dials, err)
		}
	}
	pool := resolver.getStreamPool("reuse")
	c := pool.get(time.Now())
	if c == nil {
		t.Fatal("missing pooled socket")
	}
	if err := resolver.Close(); err != nil {
		t.Fatal(err)
	}
	// Simulate return racing with resolver shutdown, after checking closed.
	pool.put(c, time.Now())
	if pool.get(time.Now()) != nil {
		t.Fatal("closed pool retained a late return")
	}
}

func TestDoHUDPBoundAndOwnership(t *testing.T) {
	addr, _ := loopbackDNS(t, true)
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	query := homepageDNSQuery(13, "one.example", 1)
	first, err := exchangePacket(ctx, "udp", addr, query, len(query))
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 4; i++ {
		next := homepageDNSQuery(uint16(i), "two.example", 1)
		if _, err = exchangePacket(ctx, "udp", addr, next, len(next)-1); !errors.Is(err, ErrResponseTooLarge) {
			t.Fatalf("truncated packet accepted: %v", err)
		}
	}
	if !bytes.Equal(first, query) {
		t.Fatal("packet changed after buffer reuse")
	}
}
