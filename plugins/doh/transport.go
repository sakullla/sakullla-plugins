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
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	quic "github.com/quic-go/quic-go"
	"github.com/quic-go/quic-go/http3"
)

type transportKind int

const (
	transportUDP transportKind = iota
	transportTCP
	transportTLS
	transportHTTPS
	transportH3
	transportQUIC
	transportDNSCrypt
)

const (
	dnsCryptMinPad           = 256
	dnsCryptPadAlign         = 64
	dnsCryptCertMagic        = 0x444e5343
	dnsCryptResolverMagic    = "r6fnvWj8"
	maxIdleStreamConns       = 8
	streamIdleTTL            = 30 * time.Second
	defaultHTTPClientTimeout = 15 * time.Second
)

type transportSpec struct {
	kind           transportKind
	network        string
	address        string
	sni            string
	path           string
	httpsURL       string
	bootstrapAddrs []string
	certHashes     [][]byte
	stamp          dnsStamp
}

type dnsStamp struct {
	protocol     byte
	props        uint64
	address      string
	hostname     string
	path         string
	publicKey    []byte
	hashes       [][]byte
	bootstrapIPs []string
}

type pooledConn struct {
	conn      net.Conn
	idleSince time.Time
}

type streamConnPool struct {
	mu     sync.Mutex
	conns  []pooledConn
	closed bool
}

func (pool *streamConnPool) get(now time.Time) net.Conn {
	pool.mu.Lock()
	defer pool.mu.Unlock()
	for len(pool.conns) > 0 {
		last := pool.conns[len(pool.conns)-1]
		pool.conns[len(pool.conns)-1] = pooledConn{}
		pool.conns = pool.conns[:len(pool.conns)-1]
		if now.Sub(last.idleSince) <= streamIdleTTL {
			return last.conn
		}
		_ = last.conn.Close()
	}
	return nil
}

func (pool *streamConnPool) put(conn net.Conn, now time.Time) {
	pool.mu.Lock()
	// Evict expired idle connections first.
	kept := pool.conns[:0]
	for _, item := range pool.conns {
		if now.Sub(item.idleSince) <= streamIdleTTL {
			kept = append(kept, item)
		} else {
			_ = item.conn.Close()
		}
	}
	clear(pool.conns[len(kept):])
	pool.conns = kept
	if pool.closed || len(pool.conns) >= maxIdleStreamConns {
		pool.mu.Unlock()
		_ = conn.Close()
		return
	}
	pool.conns = append(pool.conns, pooledConn{conn: conn, idleSince: now})
	pool.mu.Unlock()
}

func (pool *streamConnPool) closeAll() {
	pool.mu.Lock()
	pool.closed = true
	conns := pool.conns
	pool.conns = nil
	pool.mu.Unlock()
	for _, item := range conns {
		_ = item.conn.Close()
	}
}

type h3PooledClient struct {
	transport *http3.Transport
	resolver  *httpUpstreamResolver
}

type doqPooledConn struct {
	conn          *quic.Conn
	activeStreams int
	retired       bool
}

type doqPooledSlot struct {
	mu      sync.Mutex
	current *doqPooledConn
	retired map[*doqPooledConn]struct{}
	dialing chan struct{}
}

type certFlightCall struct {
	done chan struct{}
	cert dnsCryptCert
	err  error
}

type upstreamResolver struct {
	https *httpUpstreamResolver
	tls   *tls.Config

	mu           sync.Mutex
	closed       bool
	streamPools  map[string]*streamConnPool
	httpsPools   map[string]*httpUpstreamResolver
	h3Pools      map[string]*h3PooledClient
	doqSlots     map[string]*doqPooledSlot
	certCache    map[string]dnsCryptCert
	certInFlight map[string]*certFlightCall
}

func newUpstreamResolver() *upstreamResolver {
	return &upstreamResolver{
		https:        newHTTPClientResolver(),
		streamPools:  make(map[string]*streamConnPool),
		httpsPools:   make(map[string]*httpUpstreamResolver),
		h3Pools:      make(map[string]*h3PooledClient),
		doqSlots:     make(map[string]*doqPooledSlot),
		certCache:    make(map[string]dnsCryptCert),
		certInFlight: make(map[string]*certFlightCall),
	}
}

func newHTTPUpstreamResolver() Resolver {
	return newUpstreamResolver()
}

func (resolver *upstreamResolver) Close() error {
	resolver.mu.Lock()
	if resolver.closed {
		resolver.mu.Unlock()
		return nil
	}
	resolver.closed = true
	streamPools := resolver.streamPools
	resolver.streamPools = make(map[string]*streamConnPool)
	httpsPools := resolver.httpsPools
	resolver.httpsPools = make(map[string]*httpUpstreamResolver)
	h3Pools := resolver.h3Pools
	resolver.h3Pools = make(map[string]*h3PooledClient)
	doqSlots := resolver.doqSlots
	resolver.doqSlots = make(map[string]*doqPooledSlot)
	resolver.certCache = make(map[string]dnsCryptCert)
	resolver.mu.Unlock()

	if resolver.https != nil && resolver.https.client != nil {
		resolver.https.client.CloseIdleConnections()
	}
	for _, pool := range streamPools {
		pool.closeAll()
	}
	for _, client := range httpsPools {
		if client != nil && client.client != nil {
			client.client.CloseIdleConnections()
		}
	}
	for _, h3Client := range h3Pools {
		if h3Client != nil && h3Client.transport != nil {
			_ = h3Client.transport.Close()
		}
	}
	for _, slot := range doqSlots {
		var toClose []*quic.Conn
		slot.mu.Lock()
		if slot.current != nil {
			slot.current.retired = true
			toClose = append(toClose, slot.current.conn)
			slot.current = nil
		}
		for entry := range slot.retired {
			toClose = append(toClose, entry.conn)
			delete(slot.retired, entry)
		}
		slot.mu.Unlock()
		for _, conn := range toClose {
			if conn != nil {
				_ = conn.CloseWithError(0, "")
			}
		}
	}
	return nil
}

func (resolver *upstreamResolver) Resolve(ctx context.Context, request ResolveRequest) ([]byte, error) {
	spec, err := parseTransportSpec(request.Endpoint)
	if err != nil {
		return nil, err
	}
	limit := request.MaxBytes
	if limit <= 0 || limit > MaxDNSResponseBytes {
		limit = MaxDNSResponseBytes
	}
	switch spec.kind {
	case transportHTTPS:
		return resolver.resolveHTTPS(ctx, spec, request.DNSMessage, limit)
	case transportUDP:
		resp, err := exchangePacket(ctx, "udp", spec.address, request.DNSMessage, limit)
		if err != nil {
			return nil, err
		}
		if len(resp) >= 12 && binary.BigEndian.Uint16(resp[2:4])&0x0200 != 0 {
			// RFC 1035 / RFC 7766: truncated UDP response retries over TCP.
			return resolver.exchangePooledStream(ctx, "tcp|"+spec.address, func(ctx context.Context) (net.Conn, error) {
				return (&net.Dialer{}).DialContext(ctx, "tcp", spec.address)
			}, request.DNSMessage, limit)
		}
		return resp, nil
	case transportTCP:
		return resolver.exchangePooledStream(ctx, "tcp|"+spec.address, func(ctx context.Context) (net.Conn, error) {
			return (&net.Dialer{}).DialContext(ctx, "tcp", spec.address)
		}, request.DNSMessage, limit)
	case transportTLS:
		key := "tls|" + spec.address + "|" + spec.sni + "|" + certHashesKey(spec.certHashes)
		return resolver.exchangePooledStream(ctx, key, func(ctx context.Context) (net.Conn, error) {
			return (&tls.Dialer{Config: resolver.clientTLSWithHashes(spec.sni, nil, spec.certHashes)}).DialContext(ctx, "tcp", spec.address)
		}, request.DNSMessage, limit)
	case transportH3:
		return resolver.resolveHTTP3(ctx, spec, request.DNSMessage, limit)
	case transportQUIC:
		return resolver.resolveDoQ(ctx, spec, request.DNSMessage, limit)
	case transportDNSCrypt:
		return resolver.exchangeDNSCrypt(ctx, spec, request.DNSMessage, limit)
	default:
		return nil, ErrInvalidRequest
	}
}

func certHashesKey(hashes [][]byte) string {
	if len(hashes) == 0 {
		return ""
	}
	parts := make([]string, 0, len(hashes))
	for _, h := range hashes {
		parts = append(parts, hex.EncodeToString(h))
	}
	return strings.Join(parts, ",")
}

func (resolver *upstreamResolver) clientTLS(sni string, alpns []string) *tls.Config {
	return resolver.clientTLSWithHashes(sni, alpns, nil)
}

func (resolver *upstreamResolver) clientTLSWithHashes(sni string, alpns []string, certHashes [][]byte) *tls.Config {
	config := &tls.Config{MinVersion: tls.VersionTLS12, ServerName: sni, NextProtos: append([]string(nil), alpns...)}
	if resolver.tls != nil {
		config = resolver.tls.Clone()
		if sni != "" {
			config.ServerName = sni
		}
		if len(alpns) > 0 {
			config.NextProtos = append([]string(nil), alpns...)
		}
	}
	if len(alpns) > 0 && config.MinVersion < tls.VersionTLS13 {
		config.MinVersion = tls.VersionTLS13
	}
	if len(certHashes) > 0 {
		pinned := make([][]byte, len(certHashes))
		for i, h := range certHashes {
			pinned[i] = append([]byte(nil), h...)
		}
		prevVerify := config.VerifyPeerCertificate
		config.VerifyPeerCertificate = func(rawCerts [][]byte, verifiedChains [][]*x509.Certificate) error {
			if prevVerify != nil {
				if err := prevVerify(rawCerts, verifiedChains); err != nil {
					return err
				}
			}
			for _, raw := range rawCerts {
				cert, err := x509.ParseCertificate(raw)
				if err != nil {
					continue
				}
				sum := sha256.Sum256(cert.RawTBSCertificate)
				for _, want := range pinned {
					if bytes.Equal(sum[:], want) {
						return nil
					}
				}
			}
			return errors.New("upstream TLS certificate does not match DNS stamp hash")
		}
	}
	return config
}

func (resolver *upstreamResolver) resolveHTTPS(ctx context.Context, spec transportSpec, query []byte, limit int) ([]byte, error) {
	if len(spec.bootstrapAddrs) == 0 && len(spec.certHashes) == 0 {
		return resolver.https.Resolve(ctx, ResolveRequest{Endpoint: spec.httpsURL, DNSMessage: query, MaxBytes: limit})
	}
	key := spec.httpsURL + "|" + strings.Join(spec.bootstrapAddrs, ",") + "|" + certHashesKey(spec.certHashes)
	client := resolver.getOrCreateHTTPSClient(key, spec)
	return client.Resolve(ctx, ResolveRequest{Endpoint: spec.httpsURL, DNSMessage: query, MaxBytes: limit})
}

func (resolver *upstreamResolver) getOrCreateHTTPSClient(key string, spec transportSpec) *httpUpstreamResolver {
	resolver.mu.Lock()
	if existing, ok := resolver.httpsPools[key]; ok {
		resolver.mu.Unlock()
		return existing
	}
	resolver.mu.Unlock()

	tr := http.DefaultTransport.(*http.Transport).Clone()
	tr.TLSClientConfig = resolver.clientTLSWithHashes(spec.sni, nil, spec.certHashes)
	if len(spec.bootstrapAddrs) > 0 {
		targets := append([]string(nil), spec.bootstrapAddrs...)
		dialer := &net.Dialer{Timeout: defaultHTTPClientTimeout, KeepAlive: 30 * time.Second}
		tr.DialContext = func(ctx context.Context, network, addr string) (net.Conn, error) {
			_, port, err := net.SplitHostPort(addr)
			if err != nil || port == "" {
				port = "443"
			}
			var lastErr error
			for _, target := range targets {
				dialAddr := target
				if _, _, splitErr := net.SplitHostPort(target); splitErr != nil {
					dialAddr = net.JoinHostPort(target, port)
				}
				conn, dialErr := dialer.DialContext(ctx, network, dialAddr)
				if dialErr == nil {
					return conn, nil
				}
				lastErr = dialErr
			}
			if lastErr != nil {
				return nil, lastErr
			}
			return dialer.DialContext(ctx, network, addr)
		}
	}
	created := &httpUpstreamResolver{client: &http.Client{
		Transport: tr,
		Timeout:   defaultHTTPClientTimeout,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}}

	resolver.mu.Lock()
	if resolver.closed {
		resolver.mu.Unlock()
		tr.CloseIdleConnections()
		return created
	}
	if existing, ok := resolver.httpsPools[key]; ok {
		resolver.mu.Unlock()
		tr.CloseIdleConnections()
		return existing
	}
	resolver.httpsPools[key] = created
	resolver.mu.Unlock()
	return created
}

func (resolver *upstreamResolver) getStreamPool(key string) *streamConnPool {
	resolver.mu.Lock()
	defer resolver.mu.Unlock()
	pool, ok := resolver.streamPools[key]
	if !ok {
		pool = &streamConnPool{}
		if !resolver.closed {
			resolver.streamPools[key] = pool
		}
	}
	return pool
}

func (resolver *upstreamResolver) exchangePooledStream(ctx context.Context, key string, dial func(context.Context) (net.Conn, error), query []byte, limit int) ([]byte, error) {
	pool := resolver.getStreamPool(key)
	now := time.Now()
	if reused := pool.get(now); reused != nil {
		resp, err := exchangeOnConn(ctx, reused, query, limit)
		if err == nil {
			_ = reused.SetDeadline(time.Time{})
			resolver.returnStreamConn(pool, reused)
			return resp, nil
		}
		_ = reused.Close()
		if errors.Is(err, ErrResponseTooLarge) || errors.Is(err, ErrRequestTooLarge) || ctx.Err() != nil {
			return nil, err
		}
		// Stale pooled connection failed; fall through to redial once.
	}
	conn, err := dial(ctx)
	if err != nil {
		return nil, ErrUpstreamFailed
	}
	resp, err := exchangeOnConn(ctx, conn, query, limit)
	if err != nil {
		_ = conn.Close()
		return nil, err
	}
	_ = conn.SetDeadline(time.Time{})
	resolver.returnStreamConn(pool, conn)
	return resp, nil
}

func (resolver *upstreamResolver) returnStreamConn(pool *streamConnPool, conn net.Conn) {
	resolver.mu.Lock()
	closed := resolver.closed
	resolver.mu.Unlock()
	if closed {
		_ = conn.Close()
		return
	}
	pool.put(conn, time.Now())
}

// DialContext stops governing a socket after it connects. Interrupt blocked
// reads and writes when a caller leaves or another upstream wins. If the
// callback started, its owner must discard this socket instead of pooling it.
func interruptDNSConn(ctx context.Context, conn net.Conn) func() bool {
	deadline, ok := ctx.Deadline()
	if !ok {
		deadline = time.Now().Add(defaultHTTPClientTimeout)
	}
	_ = conn.SetDeadline(deadline)
	return context.AfterFunc(ctx, func() { _ = conn.SetDeadline(time.Now()) })
}

func exchangeOnConn(ctx context.Context, conn net.Conn, query []byte, limit int) (answer []byte, err error) {
	stop := interruptDNSConn(ctx, conn)
	defer func() {
		if !stop() || ctx.Err() != nil {
			answer, err = nil, ctx.Err()
		}
	}()
	if err := writeDNSMessage(conn, query); err != nil {
		return nil, err
	}
	return readDNSMessage(conn, limit)
}

func (resolver *upstreamResolver) resolveHTTP3(ctx context.Context, spec transportSpec, query []byte, limit int) ([]byte, error) {
	_, port, err := net.SplitHostPort(spec.address)
	if err != nil {
		return nil, ErrInvalidRequest
	}
	endpoint := url.URL{Scheme: "https", Host: net.JoinHostPort(spec.sni, port), Path: dohPath(spec.path)}
	key := "h3|" + spec.address + "|" + spec.sni + "|" + certHashesKey(spec.certHashes)
	pooled := resolver.getOrCreateH3Client(key, spec)
	body, err := pooled.resolver.Resolve(ctx, ResolveRequest{Endpoint: endpoint.String(), DNSMessage: query, MaxBytes: limit})
	if err != nil {
		if errors.Is(err, ErrResponseTooLarge) || errors.Is(err, ErrUpstreamFailed) {
			return nil, err
		}
		return nil, fmt.Errorf("%w: %w", ErrUpstreamFailed, err)
	}
	if len(body) == 0 {
		return nil, ErrResponseTooLarge
	}
	return body, nil
}

func (resolver *upstreamResolver) getOrCreateH3Client(key string, spec transportSpec) *h3PooledClient {
	resolver.mu.Lock()
	if existing, ok := resolver.h3Pools[key]; ok {
		resolver.mu.Unlock()
		return existing
	}
	resolver.mu.Unlock()

	tlsConfig := resolver.clientTLSWithHashes(spec.sni, []string{http3.NextProtoH3}, spec.certHashes)
	address := spec.address
	transport := &http3.Transport{
		TLSClientConfig: tlsConfig,
		QUICConfig:      &quic.Config{InitialPacketSize: quicInitialPacketSize, MaxIdleTimeout: streamIdleTTL},
		Dial: func(ctx context.Context, _ string, tlsConfig *tls.Config, config *quic.Config) (*quic.Conn, error) {
			return dialDNSQUIC(ctx, address, tlsConfig, config)
		},
	}
	created := &h3PooledClient{
		transport: transport,
		resolver: &httpUpstreamResolver{client: &http.Client{
			Transport: transport,
			CheckRedirect: func(*http.Request, []*http.Request) error {
				return http.ErrUseLastResponse
			},
		}},
	}

	resolver.mu.Lock()
	if resolver.closed {
		resolver.mu.Unlock()
		_ = transport.Close()
		return created
	}
	if existing, ok := resolver.h3Pools[key]; ok {
		resolver.mu.Unlock()
		_ = transport.Close()
		return existing
	}
	resolver.h3Pools[key] = created
	resolver.mu.Unlock()
	return created
}

func (resolver *upstreamResolver) getDoQSlot(key string) *doqPooledSlot {
	resolver.mu.Lock()
	defer resolver.mu.Unlock()
	slot, ok := resolver.doqSlots[key]
	if !ok {
		slot = &doqPooledSlot{}
		if !resolver.closed {
			resolver.doqSlots[key] = slot
		}
	}
	return slot
}

func (resolver *upstreamResolver) acquireDoQConn(ctx context.Context, slot *doqPooledSlot, spec transportSpec) (*doqPooledConn, bool, error) {
	for {
		var staleToClose *quic.Conn
		slot.mu.Lock()
		if slot.current != nil && !slot.current.retired && slot.current.conn.Context().Err() == nil {
			entry := slot.current
			entry.activeStreams++
			slot.mu.Unlock()
			return entry, true, nil
		}
		if slot.current != nil {
			stale := slot.current
			slot.current = nil
			stale.retired = true
			if stale.activeStreams == 0 {
				staleToClose = stale.conn
			} else {
				if slot.retired == nil {
					slot.retired = make(map[*doqPooledConn]struct{})
				}
				slot.retired[stale] = struct{}{}
			}
		}
		if slot.dialing != nil {
			wait := slot.dialing
			slot.mu.Unlock()
			if staleToClose != nil {
				_ = staleToClose.CloseWithError(0, "")
			}
			select {
			case <-wait:
				continue
			case <-ctx.Done():
				return nil, false, ctx.Err()
			}
		}
		wait := make(chan struct{})
		slot.dialing = wait
		slot.mu.Unlock()
		if staleToClose != nil {
			_ = staleToClose.CloseWithError(0, "")
		}

		tlsConfig := resolver.clientTLSWithHashes(spec.sni, []string{"doq"}, spec.certHashes)
		conn, err := dialDNSQUIC(ctx, spec.address, tlsConfig, &quic.Config{InitialPacketSize: quicInitialPacketSize, MaxIdleTimeout: streamIdleTTL})

		slot.mu.Lock()
		slot.dialing = nil
		close(wait)
		if err != nil {
			slot.mu.Unlock()
			return nil, false, err
		}
		resolver.mu.Lock()
		closed := resolver.closed
		resolver.mu.Unlock()
		if closed {
			slot.mu.Unlock()
			_ = conn.CloseWithError(0, "")
			return nil, false, ErrRevoked
		}
		entry := &doqPooledConn{conn: conn, activeStreams: 1}
		slot.current = entry
		slot.mu.Unlock()
		return entry, false, nil
	}
}

func (resolver *upstreamResolver) releaseDoQConn(slot *doqPooledSlot, entry *doqPooledConn, evict bool) {
	if entry == nil {
		return
	}
	var toClose *quic.Conn
	slot.mu.Lock()
	if entry.activeStreams > 0 {
		entry.activeStreams--
	}
	if evict {
		entry.retired = true
		if slot.current == entry {
			slot.current = nil
			if entry.activeStreams > 0 {
				if slot.retired == nil {
					slot.retired = make(map[*doqPooledConn]struct{})
				}
				slot.retired[entry] = struct{}{}
			}
		}
	}
	if entry.retired && entry.activeStreams == 0 {
		if slot.current == entry {
			slot.current = nil
		}
		delete(slot.retired, entry)
		toClose = entry.conn
	}
	slot.mu.Unlock()
	if toClose != nil {
		_ = toClose.CloseWithError(0, "")
	}
}

func (resolver *upstreamResolver) resolveDoQ(ctx context.Context, spec transportSpec, query []byte, limit int) ([]byte, error) {
	if len(query) == 0 || len(query) > MaxDNSResponseBytes {
		return nil, ErrRequestTooLarge
	}
	key := "doq|" + spec.address + "|" + spec.sni + "|" + certHashesKey(spec.certHashes)
	slot := resolver.getDoQSlot(key)
	for attempt := 0; attempt < 2; attempt++ {
		entry, reused, err := resolver.acquireDoQConn(ctx, slot, spec)
		if err != nil {
			return nil, fmt.Errorf("%w: %w", ErrUpstreamFailed, err)
		}
		resp, err := exchangeDoQOnConn(ctx, entry.conn, query, limit)
		if err == nil {
			resolver.releaseDoQConn(slot, entry, false)
			return resp, nil
		}
		// Only evict on connection-level failure; caller-side context cancellation
		// cancels only the individual RFC 9250 stream and leaves healthy pooled
		// connections usable for concurrent and future queries.
		shouldEvict := entry.conn.Context().Err() != nil ||
			(ctx.Err() == nil && !errors.Is(err, ErrResponseTooLarge) && !errors.Is(err, ErrRequestTooLarge))
		resolver.releaseDoQConn(slot, entry, shouldEvict)
		if !reused || attempt == 1 || ctx.Err() != nil || errors.Is(err, ErrResponseTooLarge) || errors.Is(err, ErrRequestTooLarge) {
			return nil, err
		}
	}
	return nil, ErrUpstreamFailed
}

func parseTransportSpec(endpoint string) (transportSpec, error) {
	endpoint = strings.TrimSpace(endpoint)
	if endpoint == "" {
		return transportSpec{}, ErrInvalidRequest
	}
	if strings.HasPrefix(endpoint, "sdns://") {
		stamp, err := parseDNSStamp(endpoint)
		if err != nil {
			return transportSpec{}, err
		}
		return specFromStamp(stamp)
	}
	if strings.Contains(endpoint, "://") {
		parsed, err := url.Parse(endpoint)
		if err != nil || parsed.Host == "" {
			return transportSpec{}, ErrInvalidRequest
		}
		host := parsed.Hostname()
		port := parsed.Port()
		sni := host
		switch parsed.Scheme {
		case "udp":
			return udpSpec(host, defaultPort(port, "53")), nil
		case "tcp":
			return tcpSpec(host, defaultPort(port, "53")), nil
		case "tls":
			return tlsSpec(host, defaultPort(port, "853"), sni), nil
		case "quic":
			return quicSpec(host, defaultPort(port, "853"), sni), nil
		case "h3":
			return h3Spec(host, defaultPort(port, "443"), sni, dohPath(parsed.Path)), nil
		case "https", "http":
			normalized, err := normalizeHTTPSEndpoint(parsed)
			if err != nil {
				return transportSpec{}, err
			}
			return transportSpec{kind: transportHTTPS, httpsURL: normalized, sni: host}, nil
		default:
			return transportSpec{}, ErrInvalidRequest
		}
	}
	if ip := net.ParseIP(endpoint); ip != nil {
		return udpSpec(ip.String(), "53"), nil
	}
	host, port, err := net.SplitHostPort(endpoint)
	if err != nil || host == "" {
		return transportSpec{}, ErrInvalidRequest
	}
	return udpSpec(host, port), nil
}

func udpSpec(host, port string) transportSpec {
	return transportSpec{kind: transportUDP, network: "udp", address: net.JoinHostPort(host, port)}
}

func tcpSpec(host, port string) transportSpec {
	return transportSpec{kind: transportTCP, network: "tcp", address: net.JoinHostPort(host, port)}
}

func tlsSpec(host, port, sni string) transportSpec {
	return transportSpec{kind: transportTLS, address: net.JoinHostPort(host, port), sni: sni}
}

func quicSpec(host, port, sni string) transportSpec {
	return transportSpec{kind: transportQUIC, address: net.JoinHostPort(host, port), sni: sni}
}

func h3Spec(host, port, sni, path string) transportSpec {
	return transportSpec{kind: transportH3, address: net.JoinHostPort(host, port), sni: sni, path: path}
}

func defaultPort(port, fallback string) string {
	if port == "" {
		return fallback
	}
	return port
}

func dohPath(path string) string {
	if path == "" || path == "/" {
		return DNSQueryPath
	}
	return path
}

func normalizeHTTPSEndpoint(parsed *url.URL) (string, error) {
	if parsed.Scheme != "https" && parsed.Scheme != "http" {
		return "", ErrInvalidRequest
	}
	if parsed.Path == "" || parsed.Path == "/" {
		parsed.Path = DNSQueryPath
	}
	return parsed.String(), nil
}

func specFromStamp(stamp dnsStamp) (transportSpec, error) {
	host, port := stampHostPort(stamp)
	hostnameHost, hostnamePort := splitOptionalHostPort(stamp.hostname)
	if port == "" && hostnamePort != "" {
		port = hostnamePort
	}
	if host == "" && hostnameHost == "" {
		return transportSpec{}, ErrInvalidRequest
	}
	if host == "" {
		host = hostnameHost
	}
	switch stamp.protocol {
	case 0x00:
		if host == "" {
			return transportSpec{}, ErrInvalidRequest
		}
		return udpSpec(host, defaultPort(port, "53")), nil
	case 0x01:
		if len(stamp.publicKey) != 32 || stamp.hostname == "" {
			return transportSpec{}, ErrInvalidRequest
		}
		return transportSpec{kind: transportDNSCrypt, address: net.JoinHostPort(host, defaultPort(port, "443")), stamp: stamp}, nil
	case 0x02:
		path := stamp.path
		if path == "" {
			path = DNSQueryPath
		}
		if !strings.HasPrefix(path, "/") {
			return transportSpec{}, ErrInvalidRequest
		}
		sni := hostnameHost
		if sni == "" {
			sni = host
		}
		var httpsURL string
		if port != "" && port != "443" {
			httpsURL = "https://" + net.JoinHostPort(sni, port) + path
		} else {
			hostPart := sni
			if strings.Contains(hostPart, ":") {
				hostPart = "[" + hostPart + "]"
			}
			httpsURL = "https://" + hostPart + path
		}
		var bootstraps []string
		if stamp.address != "" {
			addrHost, addrPort := stampHostPort(stamp)
			if addrHost != "" && net.ParseIP(addrHost) != nil {
				bootstraps = append(bootstraps, net.JoinHostPort(addrHost, defaultPort(addrPort, defaultPort(port, "443"))))
			}
		}
		for _, ip := range stamp.bootstrapIPs {
			bootstraps = append(bootstraps, net.JoinHostPort(ip, defaultPort(port, "443")))
		}
		return transportSpec{
			kind:           transportHTTPS,
			httpsURL:       httpsURL,
			sni:            sni,
			bootstrapAddrs: bootstraps,
			certHashes:     stamp.hashes,
			stamp:          stamp,
		}, nil
	case 0x03:
		sni := hostnameHost
		if sni == "" {
			sni = host
		}
		spec := tlsSpec(host, defaultPort(port, "853"), sni)
		spec.certHashes = stamp.hashes
		spec.bootstrapAddrs = stamp.bootstrapIPs
		spec.stamp = stamp
		return spec, nil
	case 0x04:
		sni := hostnameHost
		if sni == "" {
			sni = host
		}
		spec := quicSpec(host, defaultPort(port, "853"), sni)
		spec.certHashes = stamp.hashes
		spec.bootstrapAddrs = stamp.bootstrapIPs
		spec.stamp = stamp
		return spec, nil
	default:
		return transportSpec{}, ErrInvalidRequest
	}
}

func splitOptionalHostPort(value string) (string, string) {
	value = strings.TrimSpace(value)
	if value == "" {
		return "", ""
	}
	if strings.HasPrefix(value, "[") && strings.HasSuffix(value, "]") {
		unwrapped := value[1 : len(value)-1]
		if ip := net.ParseIP(unwrapped); ip != nil {
			return ip.String(), ""
		}
	}
	if ip := net.ParseIP(value); ip != nil {
		return ip.String(), ""
	}
	host, port, err := net.SplitHostPort(value)
	if err != nil {
		return value, ""
	}
	return host, port
}

func stampHostPort(stamp dnsStamp) (string, string) {
	return splitOptionalHostPort(stamp.address)
}

func parseDNSStamp(token string) (dnsStamp, error) {
	raw := strings.TrimPrefix(token, "sdns://")
	if raw == "" {
		return dnsStamp{}, ErrInvalidRequest
	}
	payload, err := base64.RawURLEncoding.DecodeString(strings.TrimRight(raw, "="))
	if err != nil {
		payload, err = base64.URLEncoding.DecodeString(raw)
	}
	if err != nil || len(payload) < 10 {
		return dnsStamp{}, ErrInvalidRequest
	}
	stamp := dnsStamp{
		protocol: payload[0],
		props:    binary.LittleEndian.Uint64(payload[1:9]),
	}
	offset := 9
	address, offset, err := readStampString(payload, offset)
	if err != nil {
		return dnsStamp{}, err
	}
	if address != "" {
		host, port := splitOptionalHostPort(address)
		if host == "" || (net.ParseIP(host) == nil && !isHostname(host)) {
			return dnsStamp{}, ErrInvalidRequest
		}
		if port != "" && !validPort(port) {
			return dnsStamp{}, ErrInvalidRequest
		}
	}
	stamp.address = address
	switch stamp.protocol {
	case 0x00:
		if offset != len(payload) || stamp.address == "" {
			return dnsStamp{}, ErrInvalidRequest
		}
		return stamp, nil
	case 0x01:
		// Standard DNS stamp spec encodes pk as LP (length byte 32 + 32 bytes).
		// Also support legacy raw 32-byte pk encoding when exact payload length matches.
		parsedStandard := false
		if offset < len(payload) && payload[offset] == 32 && offset+33 < len(payload) {
			pk := append([]byte(nil), payload[offset+1:offset+33]...)
			name, nextOff, nameErr := readStampString(payload, offset+33)
			if nameErr == nil && nextOff == len(payload) && name != "" {
				stamp.publicKey = pk
				stamp.hostname = name
				parsedStandard = true
			}
		}
		if !parsedStandard {
			if offset+32 >= len(payload) {
				return dnsStamp{}, ErrInvalidRequest
			}
			stamp.publicKey = append([]byte(nil), payload[offset:offset+32]...)
			name, nextOff, nameErr := readStampString(payload, offset+32)
			if nameErr != nil || nextOff != len(payload) || name == "" {
				return dnsStamp{}, ErrInvalidRequest
			}
			stamp.hostname = name
		}
		return stamp, nil
	case 0x02, 0x03, 0x04:
		hashes, nextOff, err := readStampVLPBytes(payload, offset)
		if err != nil {
			return dnsStamp{}, err
		}
		for _, h := range hashes {
			if len(h) != 0 && len(h) != 32 {
				return dnsStamp{}, ErrInvalidRequest
			}
			if len(h) == 32 {
				stamp.hashes = append(stamp.hashes, h)
			}
		}
		offset = nextOff
		stamp.hostname, offset, err = readStampString(payload, offset)
		if err != nil {
			return dnsStamp{}, err
		}
		if stamp.hostname != "" {
			h, p := splitOptionalHostPort(stamp.hostname)
			if h == "" || (net.ParseIP(h) == nil && !isHostname(h)) {
				return dnsStamp{}, ErrInvalidRequest
			}
			if p != "" && !validPort(p) {
				return dnsStamp{}, ErrInvalidRequest
			}
		}
		if stamp.protocol == 0x02 {
			stamp.path, offset, err = readStampString(payload, offset)
			if err != nil {
				return dnsStamp{}, err
			}
			if stamp.path != "" && !strings.HasPrefix(stamp.path, "/") {
				return dnsStamp{}, ErrInvalidRequest
			}
		}
		if offset < len(payload) {
			rawIPs, endOff, err := readStampVLPBytes(payload, offset)
			if err != nil || endOff != len(payload) {
				return dnsStamp{}, ErrInvalidRequest
			}
			for _, rawIP := range rawIPs {
				if len(rawIP) == 0 {
					continue
				}
				ipStr := string(rawIP)
				if net.ParseIP(ipStr) == nil {
					return dnsStamp{}, ErrInvalidRequest
				}
				stamp.bootstrapIPs = append(stamp.bootstrapIPs, ipStr)
			}
		}
		return stamp, nil
	default:
		return dnsStamp{}, ErrInvalidRequest
	}
}

func validPort(port string) bool {
	if len(port) == 0 || len(port) > 5 {
		return false
	}
	n := 0
	for i := 0; i < len(port); i++ {
		if port[i] < '0' || port[i] > '9' {
			return false
		}
		n = n*10 + int(port[i]-'0')
	}
	return n >= 1 && n <= 65535
}

func readStampString(payload []byte, offset int) (string, int, error) {
	if offset >= len(payload) {
		return "", 0, ErrInvalidRequest
	}
	length := int(payload[offset])
	offset++
	if offset+length > len(payload) {
		return "", 0, ErrInvalidRequest
	}
	return string(payload[offset : offset+length]), offset + length, nil
}

func readStampVLPBytes(payload []byte, offset int) ([][]byte, int, error) {
	var items [][]byte
	for {
		if offset >= len(payload) {
			return nil, 0, ErrInvalidRequest
		}
		rawLen := payload[offset]
		offset++
		more := rawLen&0x80 != 0
		length := int(rawLen & 0x7f)
		if offset+length > len(payload) {
			return nil, 0, ErrInvalidRequest
		}
		items = append(items, append([]byte(nil), payload[offset:offset+length]...))
		offset += length
		if !more {
			return items, offset, nil
		}
		if len(items) > 32 {
			return nil, 0, ErrInvalidRequest
		}
	}
}

// UDP answers are typically small. Keep the full datagram capacity in a
// reusable buffer and publish only an owned copy of the bytes read.
var dnsPacketBuffers = sync.Pool{New: func() any { return new([MaxDNSResponseBytes + 1]byte) }}

func exchangePacket(ctx context.Context, network, address string, query []byte, limit int) (answer []byte, err error) {
	if limit <= 0 || limit > MaxDNSResponseBytes {
		return nil, ErrResponseTooLarge
	}
	dialer := net.Dialer{}
	conn, err := dialer.DialContext(ctx, network, address)
	if err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return nil, ErrUpstreamFailed
	}
	defer conn.Close()
	stop := interruptDNSConn(ctx, conn)
	defer func() {
		if !stop() || ctx.Err() != nil {
			answer, err = nil, ctx.Err()
		}
	}()
	if _, err := conn.Write(query); err != nil {
		return nil, ErrUpstreamFailed
	}
	buffer := dnsPacketBuffers.Get().(*[MaxDNSResponseBytes + 1]byte)
	defer dnsPacketBuffers.Put(buffer)
	read, err := conn.Read(buffer[:])
	if err != nil || read == 0 {
		return nil, ErrUpstreamFailed
	}
	if read > limit {
		return nil, ErrResponseTooLarge
	}
	return append([]byte(nil), buffer[:read]...), nil
}

func exchangeStream(ctx context.Context, dial func(context.Context) (net.Conn, error), query []byte, limit int) ([]byte, error) {
	conn, err := dial(ctx)
	if err != nil {
		return nil, ErrUpstreamFailed
	}
	defer conn.Close()
	return exchangeOnConn(ctx, conn, query, limit)
}

func writeDNSMessage(writer io.Writer, message []byte) error {
	if len(message) == 0 || len(message) > 65535 {
		return ErrRequestTooLarge
	}
	framed := make([]byte, 2+len(message))
	binary.BigEndian.PutUint16(framed[:2], uint16(len(message)))
	copy(framed[2:], message)
	if _, err := writer.Write(framed); err != nil {
		return ErrUpstreamFailed
	}
	return nil
}

func readDNSMessage(reader io.Reader, limit int) ([]byte, error) {
	var header [2]byte
	if _, err := io.ReadFull(reader, header[:]); err != nil {
		return nil, ErrUpstreamFailed
	}
	length := int(binary.BigEndian.Uint16(header[:]))
	if length == 0 || length > limit {
		return nil, ErrResponseTooLarge
	}
	body := make([]byte, length)
	if _, err := io.ReadFull(reader, body); err != nil {
		return nil, ErrUpstreamFailed
	}
	return body, nil
}

// Start with QUIC's minimum UDP payload to accommodate IPv6's minimum
// path MTU. quic-go fragments CRYPTO data and discovers larger path MTUs.
const quicInitialPacketSize = 1200

func dialDNSQUIC(ctx context.Context, address string, tlsConfig *tls.Config, config *quic.Config) (*quic.Conn, error) {
	host, port, err := net.SplitHostPort(address)
	if err != nil {
		return nil, err
	}
	addresses, err := net.DefaultResolver.LookupIPAddr(ctx, host)
	if err != nil {
		return nil, err
	}
	if len(addresses) == 0 {
		return nil, ErrUpstreamFailed
	}
	portNumber, err := net.DefaultResolver.LookupPort(ctx, "udp", port)
	if err != nil {
		return nil, err
	}
	var lastErr error
	for _, candidate := range addresses {
		remote := net.UDPAddr{IP: candidate.IP, Zone: candidate.Zone, Port: portNumber}
		conn, dialErr := quic.DialAddr(ctx, remote.String(), tlsConfig, config)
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
	return nil, ErrUpstreamFailed
}

func exchangeHTTP3(ctx context.Context, spec transportSpec, query []byte, limit int, tlsConfig *tls.Config) ([]byte, error) {
	_, port, err := net.SplitHostPort(spec.address)
	if err != nil {
		return nil, ErrInvalidRequest
	}
	endpoint := url.URL{Scheme: "https", Host: net.JoinHostPort(spec.sni, port), Path: dohPath(spec.path)}
	transport := &http3.Transport{
		TLSClientConfig: tlsConfig,
		QUICConfig:      &quic.Config{InitialPacketSize: quicInitialPacketSize},
		Dial: func(ctx context.Context, _ string, tlsConfig *tls.Config, config *quic.Config) (*quic.Conn, error) {
			return dialDNSQUIC(ctx, spec.address, tlsConfig, config)
		},
	}
	defer transport.Close()
	resolver := httpUpstreamResolver{client: &http.Client{
		Transport: transport,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}}
	body, err := resolver.Resolve(ctx, ResolveRequest{Endpoint: endpoint.String(), DNSMessage: query, MaxBytes: limit})
	if err != nil {
		if errors.Is(err, ErrResponseTooLarge) || errors.Is(err, ErrUpstreamFailed) {
			return nil, err
		}
		return nil, fmt.Errorf("%w: %w", ErrUpstreamFailed, err)
	}
	if len(body) == 0 {
		return nil, ErrResponseTooLarge
	}
	return body, nil
}

func exchangeDoQ(ctx context.Context, spec transportSpec, query []byte, limit int, tlsConfig *tls.Config) ([]byte, error) {
	if len(query) == 0 || len(query) > MaxDNSResponseBytes {
		return nil, ErrRequestTooLarge
	}
	conn, err := dialDNSQUIC(ctx, spec.address, tlsConfig, &quic.Config{InitialPacketSize: quicInitialPacketSize})
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrUpstreamFailed, err)
	}
	defer conn.CloseWithError(0, "")
	return exchangeDoQOnConn(ctx, conn, query, limit)
}

func exchangeDoQOnConn(ctx context.Context, conn *quic.Conn, query []byte, limit int) ([]byte, error) {
	stream, err := conn.OpenStreamSync(ctx)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrUpstreamFailed, err)
	}
	const requestCancelled = 0x3 // RFC 9250 DOQ_REQUEST_CANCELLED
	stop := context.AfterFunc(ctx, func() {
		stream.CancelRead(requestCancelled)
		stream.CancelWrite(requestCancelled)
	})
	defer stop()

	outbound := append([]byte(nil), query...)
	if len(outbound) >= 2 {
		outbound[0], outbound[1] = 0, 0
	}
	if err := writeDNSMessage(stream, outbound); err != nil {
		return nil, err
	}
	if err := stream.Close(); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrUpstreamFailed, err)
	}
	response, err := readDNSMessage(stream, limit)
	if err != nil {
		stream.CancelRead(requestCancelled)
		return nil, err
	}
	var trailing [1]byte
	if n, err := stream.Read(trailing[:]); n != 0 || err != io.EOF {
		stream.CancelRead(requestCancelled)
		return nil, ErrUpstreamFailed
	}
	if len(response) >= 2 && len(query) >= 2 {
		response[0], response[1] = query[0], query[1]
	}
	return response, nil
}

type dnsCryptCert struct {
	esVersion   uint16
	serial      uint32
	tsStart     uint32
	tsEnd       uint32
	resolverPK  []byte
	clientMagic []byte
}

func (cert dnsCryptCert) isValidAt(now uint32) bool {
	if now < cert.tsStart || now >= cert.tsEnd {
		return false
	}
	lifetime := cert.tsEnd - cert.tsStart
	margin := uint32(60)
	if lifetime/4 < margin {
		margin = lifetime / 4
	}
	return now+margin < cert.tsEnd
}

func (resolver *upstreamResolver) getDNSCryptCert(ctx context.Context, spec transportSpec) (dnsCryptCert, error) {
	key := spec.address + "|" + spec.stamp.hostname + "|" + hex.EncodeToString(spec.stamp.publicKey)
	now := uint32(time.Now().Unix())

	resolver.mu.Lock()
	if cached, ok := resolver.certCache[key]; ok && cached.isValidAt(now) {
		resolver.mu.Unlock()
		return cached, nil
	}
	if inflight, ok := resolver.certInFlight[key]; ok {
		resolver.mu.Unlock()
		select {
		case <-inflight.done:
			return inflight.cert, inflight.err
		case <-ctx.Done():
			return dnsCryptCert{}, ctx.Err()
		}
	}
	call := &certFlightCall{done: make(chan struct{})}
	resolver.certInFlight[key] = call
	resolver.mu.Unlock()

	cert, err := fetchDNSCryptCert(ctx, spec)

	resolver.mu.Lock()
	if err == nil && !resolver.closed {
		resolver.certCache[key] = cert
	}
	delete(resolver.certInFlight, key)
	call.cert = cert
	call.err = err
	close(call.done)
	resolver.mu.Unlock()
	return cert, err
}

func (resolver *upstreamResolver) exchangeDNSCrypt(ctx context.Context, spec transportSpec, query []byte, limit int) ([]byte, error) {
	cert, err := resolver.getDNSCryptCert(ctx, spec)
	if err != nil {
		return nil, err
	}
	return exchangeDNSCryptWithCert(ctx, spec, cert, query, limit)
}

func exchangeDNSCrypt(ctx context.Context, spec transportSpec, query []byte, limit int) ([]byte, error) {
	cert, err := fetchDNSCryptCert(ctx, spec)
	if err != nil {
		return nil, err
	}
	return exchangeDNSCryptWithCert(ctx, spec, cert, query, limit)
}

func exchangeDNSCryptWithCert(ctx context.Context, spec transportSpec, cert dnsCryptCert, query []byte, limit int) ([]byte, error) {
	clientPriv, err := ecdh.X25519().GenerateKey(rand.Reader)
	if err != nil {
		return nil, ErrUpstreamFailed
	}
	resolverPub, err := ecdh.X25519().NewPublicKey(cert.resolverPK)
	if err != nil {
		return nil, ErrUpstreamFailed
	}
	shared, err := clientPriv.ECDH(resolverPub)
	if err != nil {
		return nil, ErrUpstreamFailed
	}
	nonce := make([]byte, 24)
	if _, err := rand.Read(nonce[:12]); err != nil {
		return nil, ErrUpstreamFailed
	}
	var boxKey, boxed []byte
	if cert.esVersion == 2 {
		boxKey = hchacha20(shared, make([]byte, 16))
		boxed = xchachaSecretboxSeal(boxKey, nonce, padDNSCryptQuery(query))
	} else {
		boxKey = hsalsa20(shared, make([]byte, 16))
		boxed = secretboxSeal(boxKey, nonce, padDNSCryptQuery(query))
	}
	packet := append(append(append(append([]byte(nil), cert.clientMagic...), clientPriv.PublicKey().Bytes()...), nonce[:12]...), boxed...)
	conn, err := (&net.Dialer{}).DialContext(ctx, "udp", spec.address)
	if err != nil {
		return nil, ErrUpstreamFailed
	}
	defer conn.Close()
	stop := interruptDNSConn(ctx, conn)
	defer stop()
	if _, err := conn.Write(packet); err != nil {
		return nil, ErrUpstreamFailed
	}
	buffer := make([]byte, max(limit+64, 4096))
	read, err := conn.Read(buffer)
	if err != nil || read < 8+24+16 {
		return nil, ErrUpstreamFailed
	}
	if string(buffer[:8]) != dnsCryptResolverMagic {
		return nil, ErrUpstreamFailed
	}
	if !bytes.Equal(buffer[8:20], nonce[:12]) {
		return nil, ErrUpstreamFailed
	}
	copy(nonce[12:], buffer[20:32])
	var plain []byte
	var ok bool
	if cert.esVersion == 2 {
		plain, ok = xchachaSecretboxOpen(boxKey, nonce, buffer[32:read])
	} else {
		plain, ok = secretboxOpen(boxKey, nonce, buffer[32:read])
	}
	if !ok {
		return nil, ErrUpstreamFailed
	}
	plain = trimDNSCryptPadding(plain)
	if len(plain) < 12 || len(plain) > limit {
		return nil, ErrResponseTooLarge
	}
	return plain, nil
}

func fetchDNSCryptCert(ctx context.Context, spec transportSpec) (dnsCryptCert, error) {
	name := spec.stamp.hostname
	if name == "" {
		return dnsCryptCert{}, ErrInvalidRequest
	}
	query := dnsQuestionMessage(name, 16)
	response, err := exchangePacket(ctx, "udp", spec.address, query, MaxDNSResponseBytes)
	if err != nil {
		return dnsCryptCert{}, err
	}
	records := txtRecords(response)
	now := uint32(time.Now().Unix())
	var best dnsCryptCert
	found := false
	for _, record := range records {
		cert, ok := parseDNSCryptCert(record, spec.stamp.publicKey, now)
		if !ok {
			continue
		}
		if !found || cert.esVersion > best.esVersion || (cert.esVersion == best.esVersion && cert.serial > best.serial) {
			best = cert
			found = true
		}
	}
	if found {
		return best, nil
	}
	return dnsCryptCert{}, ErrUpstreamFailed
}

func parseDNSCryptCert(record, providerPK []byte, now uint32) (dnsCryptCert, bool) {
	if len(record) < 124 || binary.BigEndian.Uint32(record[:4]) != dnsCryptCertMagic {
		return dnsCryptCert{}, false
	}
	esVersion := binary.BigEndian.Uint16(record[4:6])
	if esVersion != 1 && esVersion != 2 {
		return dnsCryptCert{}, false
	}
	signed := record[72:124]
	if !ed25519.Verify(providerPK, signed, record[8:72]) {
		return dnsCryptCert{}, false
	}
	serial := binary.BigEndian.Uint32(record[112:116])
	start := binary.BigEndian.Uint32(record[116:120])
	end := binary.BigEndian.Uint32(record[120:124])
	if now < start || now > end {
		return dnsCryptCert{}, false
	}
	return dnsCryptCert{
		esVersion:   esVersion,
		serial:      serial,
		tsStart:     start,
		tsEnd:       end,
		resolverPK:  append([]byte(nil), record[72:104]...),
		clientMagic: append([]byte(nil), record[104:112]...),
	}, true
}

func dnsQuestionMessage(name string, qtype uint16) []byte {
	wire := make([]byte, 12)
	binary.BigEndian.PutUint16(wire[0:2], 1)
	binary.BigEndian.PutUint16(wire[2:4], 0x0100)
	binary.BigEndian.PutUint16(wire[4:6], 1)
	for _, label := range strings.Split(strings.TrimSuffix(name, "."), ".") {
		wire = append(wire, byte(len(label)))
		wire = append(wire, label...)
	}
	wire = append(wire, 0, byte(qtype>>8), byte(qtype), 0, 1)
	return wire
}

func txtRecords(message []byte) [][]byte {
	if len(message) < 12 {
		return nil
	}
	questions := int(binary.BigEndian.Uint16(message[4:6]))
	answers := int(binary.BigEndian.Uint16(message[6:8]))
	offset := 12
	for i := 0; i < questions; i++ {
		next, err := skipDNSName(message, offset)
		if err != nil || next+4 > len(message) {
			return nil
		}
		offset = next + 4
	}
	var records [][]byte
	for i := 0; i < answers; i++ {
		next, err := skipDNSName(message, offset)
		if err != nil || next+10 > len(message) {
			return nil
		}
		typ := binary.BigEndian.Uint16(message[next : next+2])
		rdlen := int(binary.BigEndian.Uint16(message[next+8 : next+10]))
		rdata := next + 10
		if rdata+rdlen > len(message) {
			return nil
		}
		if typ == 16 {
			records = append(records, concatTXT(message[rdata:rdata+rdlen]))
		}
		offset = rdata + rdlen
	}
	return records
}

func concatTXT(rdata []byte) []byte {
	var out []byte
	for offset := 0; offset < len(rdata); {
		n := int(rdata[offset])
		offset++
		if offset+n > len(rdata) {
			return out
		}
		out = append(out, rdata[offset:offset+n]...)
		offset += n
	}
	return out
}

func padDNSCryptQuery(query []byte) []byte {
	padded := append(append([]byte(nil), query...), 0x80)
	if len(padded) < dnsCryptMinPad {
		padded = append(padded, make([]byte, dnsCryptMinPad-len(padded))...)
	}
	for len(padded)%dnsCryptPadAlign != 0 {
		padded = append(padded, 0)
	}
	return padded
}

func trimDNSCryptPadding(plain []byte) []byte {
	for index := len(plain) - 1; index >= 0; index-- {
		if plain[index] == 0 {
			continue
		}
		if plain[index] == 0x80 {
			return plain[:index]
		}
		break
	}
	return plain
}

func secretboxSeal(key, nonce, message []byte) []byte {
	subkey := hsalsa20(key, nonce[:16])
	stream := salsa20XOR(subkey, nonce[16:], make([]byte, 32+len(message)))
	out := make([]byte, 16+len(message))
	for i := range message {
		out[16+i] = message[i] ^ stream[32+i]
	}
	copy(out[:16], poly1305Sum(stream[:32], out[16:]))
	return out
}

func secretboxOpen(key, nonce, boxed []byte) ([]byte, bool) {
	if len(boxed) < 16 {
		return nil, false
	}
	subkey := hsalsa20(key, nonce[:16])
	stream := salsa20XOR(subkey, nonce[16:], make([]byte, 32+len(boxed)-16))
	if !poly1305Verify(stream[:32], boxed[16:], boxed[:16]) {
		return nil, false
	}
	plain := make([]byte, len(boxed)-16)
	for i := range plain {
		plain[i] = boxed[16+i] ^ stream[32+i]
	}
	return plain, true
}

func xchachaSecretboxSeal(key, nonce, message []byte) []byte {
	subkey := hchacha20(key, nonce[:16])
	stream := chacha20XOR(subkey, nonce[16:], make([]byte, 32+len(message)))
	out := make([]byte, 16+len(message))
	for i := range message {
		out[16+i] = message[i] ^ stream[32+i]
	}
	copy(out[:16], poly1305Sum(stream[:32], out[16:]))
	return out
}

func xchachaSecretboxOpen(key, nonce, boxed []byte) ([]byte, bool) {
	if len(boxed) < 16 {
		return nil, false
	}
	subkey := hchacha20(key, nonce[:16])
	stream := chacha20XOR(subkey, nonce[16:], make([]byte, 32+len(boxed)-16))
	if !poly1305Verify(stream[:32], boxed[16:], boxed[:16]) {
		return nil, false
	}
	plain := make([]byte, len(boxed)-16)
	for i := range plain {
		plain[i] = boxed[16+i] ^ stream[32+i]
	}
	return plain, true
}

func hchacha20(key, nonce []byte) []byte {
	var state [16]uint32
	state[0], state[1], state[2], state[3] = 0x61707865, 0x3320646e, 0x79622d32, 0x6b206574
	for i := 0; i < 8; i++ {
		state[4+i] = binary.LittleEndian.Uint32(key[i*4 : i*4+4])
	}
	for i := 0; i < 4; i++ {
		state[12+i] = binary.LittleEndian.Uint32(nonce[i*4 : i*4+4])
	}
	out := chacha20Rounds(state)
	subkey := make([]byte, 32)
	for i := 0; i < 4; i++ {
		binary.LittleEndian.PutUint32(subkey[i*4:i*4+4], out[i])
	}
	for i := 0; i < 4; i++ {
		binary.LittleEndian.PutUint32(subkey[16+i*4:16+i*4+4], out[12+i])
	}
	return subkey
}

func chacha20XOR(key, nonce, message []byte) []byte {
	out := make([]byte, len(message))
	var counter uint64
	for offset := 0; offset < len(message); offset += 64 {
		block := chacha20Block(key, nonce, counter)
		counter++
		n := len(message) - offset
		if n > 64 {
			n = 64
		}
		for i := 0; i < n; i++ {
			out[offset+i] = message[offset+i] ^ block[i]
		}
	}
	return out
}

func chacha20Block(key, nonce []byte, counter uint64) []byte {
	var in [16]uint32
	in[0], in[1], in[2], in[3] = 0x61707865, 0x3320646e, 0x79622d32, 0x6b206574
	for i := 0; i < 8; i++ {
		in[4+i] = binary.LittleEndian.Uint32(key[i*4 : i*4+4])
	}
	in[12] = uint32(counter)
	in[13] = uint32(counter >> 32)
	in[14] = binary.LittleEndian.Uint32(nonce[0:4])
	in[15] = binary.LittleEndian.Uint32(nonce[4:8])
	out := chacha20Rounds(in)
	block := make([]byte, 64)
	for i := 0; i < 16; i++ {
		binary.LittleEndian.PutUint32(block[i*4:], out[i]+in[i])
	}
	return block
}

func chacha20QuarterRound(x *[16]uint32, a, b, c, d int) {
	x[a] += x[b]
	x[d] = rotl32(x[d]^x[a], 16)
	x[c] += x[d]
	x[b] = rotl32(x[b]^x[c], 12)
	x[a] += x[b]
	x[d] = rotl32(x[d]^x[a], 8)
	x[c] += x[d]
	x[b] = rotl32(x[b]^x[c], 7)
}

func chacha20Rounds(in [16]uint32) [16]uint32 {
	x := in
	for i := 0; i < 10; i++ {
		chacha20QuarterRound(&x, 0, 4, 8, 12)
		chacha20QuarterRound(&x, 1, 5, 9, 13)
		chacha20QuarterRound(&x, 2, 6, 10, 14)
		chacha20QuarterRound(&x, 3, 7, 11, 15)
		chacha20QuarterRound(&x, 0, 5, 10, 15)
		chacha20QuarterRound(&x, 1, 6, 11, 12)
		chacha20QuarterRound(&x, 2, 7, 8, 13)
		chacha20QuarterRound(&x, 3, 4, 9, 14)
	}
	return x
}

func hsalsa20(key, nonce []byte) []byte {
	var in [16]uint32
	in[0], in[5], in[10], in[15] = 0x61707865, 0x3320646e, 0x79622d32, 0x6b206574
	in[1] = binary.LittleEndian.Uint32(key[0:4])
	in[2] = binary.LittleEndian.Uint32(key[4:8])
	in[3] = binary.LittleEndian.Uint32(key[8:12])
	in[4] = binary.LittleEndian.Uint32(key[12:16])
	in[11] = binary.LittleEndian.Uint32(key[16:20])
	in[12] = binary.LittleEndian.Uint32(key[20:24])
	in[13] = binary.LittleEndian.Uint32(key[24:28])
	in[14] = binary.LittleEndian.Uint32(key[28:32])
	in[6] = binary.LittleEndian.Uint32(nonce[0:4])
	in[7] = binary.LittleEndian.Uint32(nonce[4:8])
	in[8] = binary.LittleEndian.Uint32(nonce[8:12])
	in[9] = binary.LittleEndian.Uint32(nonce[12:16])
	out := salsa20Rounds(in)
	keyOut := make([]byte, 32)
	binary.LittleEndian.PutUint32(keyOut[0:4], out[0])
	binary.LittleEndian.PutUint32(keyOut[4:8], out[5])
	binary.LittleEndian.PutUint32(keyOut[8:12], out[10])
	binary.LittleEndian.PutUint32(keyOut[12:16], out[15])
	binary.LittleEndian.PutUint32(keyOut[16:20], out[6])
	binary.LittleEndian.PutUint32(keyOut[20:24], out[7])
	binary.LittleEndian.PutUint32(keyOut[24:28], out[8])
	binary.LittleEndian.PutUint32(keyOut[28:32], out[9])
	return keyOut
}

func salsa20XOR(key, nonce, message []byte) []byte {
	out := make([]byte, len(message))
	var counter uint64
	for offset := 0; offset < len(message); offset += 64 {
		block := salsa20Block(key, nonce, counter)
		counter++
		n := copy(out[offset:], block)
		for i := 0; i < n && offset+i < len(message); i++ {
			out[offset+i] = message[offset+i] ^ block[i]
		}
	}
	return out
}

func salsa20Block(key, nonce []byte, counter uint64) []byte {
	var in [16]uint32
	in[0], in[5], in[10], in[15] = 0x61707865, 0x3320646e, 0x79622d32, 0x6b206574
	in[1] = binary.LittleEndian.Uint32(key[0:4])
	in[2] = binary.LittleEndian.Uint32(key[4:8])
	in[3] = binary.LittleEndian.Uint32(key[8:12])
	in[4] = binary.LittleEndian.Uint32(key[12:16])
	in[11] = binary.LittleEndian.Uint32(key[16:20])
	in[12] = binary.LittleEndian.Uint32(key[20:24])
	in[13] = binary.LittleEndian.Uint32(key[24:28])
	in[14] = binary.LittleEndian.Uint32(key[28:32])
	in[6] = uint32(counter)
	in[7] = uint32(counter >> 32)
	in[8] = binary.LittleEndian.Uint32(nonce[0:4])
	in[9] = binary.LittleEndian.Uint32(nonce[4:8])
	out := salsa20Rounds(in)
	block := make([]byte, 64)
	for i := 0; i < 16; i++ {
		binary.LittleEndian.PutUint32(block[i*4:], out[i]+in[i])
	}
	return block
}

func salsa20Rounds(in [16]uint32) [16]uint32 {
	x := in
	for i := 0; i < 10; i++ {
		x[4] ^= rotl32(x[0]+x[12], 7)
		x[8] ^= rotl32(x[4]+x[0], 9)
		x[12] ^= rotl32(x[8]+x[4], 13)
		x[0] ^= rotl32(x[12]+x[8], 18)
		x[9] ^= rotl32(x[5]+x[1], 7)
		x[13] ^= rotl32(x[9]+x[5], 9)
		x[1] ^= rotl32(x[13]+x[9], 13)
		x[5] ^= rotl32(x[1]+x[13], 18)
		x[14] ^= rotl32(x[10]+x[6], 7)
		x[2] ^= rotl32(x[14]+x[10], 9)
		x[6] ^= rotl32(x[2]+x[14], 13)
		x[10] ^= rotl32(x[6]+x[2], 18)
		x[3] ^= rotl32(x[15]+x[11], 7)
		x[7] ^= rotl32(x[3]+x[15], 9)
		x[11] ^= rotl32(x[7]+x[3], 13)
		x[15] ^= rotl32(x[11]+x[7], 18)
		x[1] ^= rotl32(x[0]+x[3], 7)
		x[2] ^= rotl32(x[1]+x[0], 9)
		x[3] ^= rotl32(x[2]+x[1], 13)
		x[0] ^= rotl32(x[3]+x[2], 18)
		x[6] ^= rotl32(x[5]+x[4], 7)
		x[7] ^= rotl32(x[6]+x[5], 9)
		x[4] ^= rotl32(x[7]+x[6], 13)
		x[5] ^= rotl32(x[4]+x[7], 18)
		x[11] ^= rotl32(x[10]+x[9], 7)
		x[8] ^= rotl32(x[11]+x[10], 9)
		x[9] ^= rotl32(x[8]+x[11], 13)
		x[10] ^= rotl32(x[9]+x[8], 18)
		x[12] ^= rotl32(x[15]+x[14], 7)
		x[13] ^= rotl32(x[12]+x[15], 9)
		x[14] ^= rotl32(x[13]+x[12], 13)
		x[15] ^= rotl32(x[14]+x[13], 18)
	}
	return x
}

func rotl32(value uint32, n uint) uint32 {
	return value<<n | value>>(32-n)
}

func poly1305Sum(key, message []byte) []byte {
	rBytes := append([]byte(nil), key[:16]...)
	rBytes[3] &= 15
	rBytes[7] &= 15
	rBytes[11] &= 15
	rBytes[15] &= 15
	rBytes[4] &= 252
	rBytes[8] &= 252
	rBytes[12] &= 252
	r := leInt(rBytes)
	s := leInt(key[16:32])
	p := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 130), big.NewInt(5))
	h := new(big.Int)
	for offset := 0; offset < len(message); offset += 16 {
		n := 16
		if remain := len(message) - offset; remain < 16 {
			n = remain
		}
		block := make([]byte, n+1)
		copy(block, message[offset:offset+n])
		block[n] = 1
		h.Add(h, leInt(block))
		h.Mul(h, r)
		h.Mod(h, p)
	}
	h.Add(h, s)
	out := make([]byte, 16)
	hBytes := h.Bytes()
	for i := 0; i < len(hBytes) && i < 16; i++ {
		out[i] = hBytes[len(hBytes)-1-i]
	}
	return out
}

func leInt(value []byte) *big.Int {
	reversed := make([]byte, len(value))
	for i := range value {
		reversed[len(value)-1-i] = value[i]
	}
	return new(big.Int).SetBytes(reversed)
}

func poly1305Verify(key, message, tag []byte) bool {
	got := poly1305Sum(key, message)
	if len(got) != len(tag) {
		return false
	}
	var v byte
	for i := range got {
		v |= got[i] ^ tag[i]
	}
	return v == 0
}

func normalizeUpstreamEndpoint(endpoint string) (string, error) {
	spec, err := parseTransportSpec(endpoint)
	if err != nil {
		return "", err
	}
	if spec.kind != transportHTTPS {
		return "", ErrInvalidRequest
	}
	return spec.httpsURL, nil
}
