package doh

import (
	"bytes"
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	quic "github.com/quic-go/quic-go"
	"github.com/quic-go/quic-go/http3"
)

type boundedQUICPacketConn struct {
	net.PacketConn
	initialPackets atomic.Int32
	largestInitial atomic.Int32
}

const quicTestUDPPayloadLimit = 1232

func (c *boundedQUICPacketConn) ReadFrom(p []byte) (int, net.Addr, error) {
	var packet [65535]byte
	for {
		n, addr, err := c.PacketConn.ReadFrom(packet[:])
		if err != nil {
			return 0, addr, err
		}
		// The fixture advertises QUIC v1 only. Track Initial datagrams
		// independently of subsequent path MTU discovery probes.
		if n > 0 && packet[0]&0xf0 == 0xc0 {
			c.initialPackets.Add(1)
			if int32(n) > c.largestInitial.Load() {
				c.largestInitial.Store(int32(n))
			}
		}
		if n <= quicTestUDPPayloadLimit {
			return copy(p, packet[:n]), addr, nil
		}
	}
}

func TestDNSUpstreamTLSCompatibility(t *testing.T) {
	const path = "/custom-dns-query"
	for _, protocol := range []string{"DoT", "DoH", "DoQ", "H3"} {
		for _, curve := range []tls.CurveID{tls.X25519MLKEM768, tls.X25519} {
			t.Run(protocol+"/"+curve.String(), func(t *testing.T) {
				ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
				defer cancel()
				serverTLS := testTLSConfig(t)
				serverTLS.CurvePreferences = []tls.CurveID{curve}
				cert, err := x509.ParseCertificate(serverTLS.Certificates[0].Certificate[0])
				if err != nil {
					t.Fatal(err)
				}
				roots := x509.NewCertPool()
				roots.AddCert(cert)
				query := testDNSQuery(3, "interop.example")
				handler := http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
					if req.Method != http.MethodPost || req.URL.Path != path ||
						req.Header.Get("Content-Type") != dnsMediaType || req.Header.Get("Accept") != dnsMediaType {
						t.Errorf("unexpected DNS HTTP request: %s %s %v", req.Method, req.URL.Path, req.Header)
						w.WriteHeader(http.StatusBadRequest)
						return
					}
					wire, err := io.ReadAll(req.Body)
					if err != nil {
						t.Error(err)
						return
					}
					w.Header().Set("Content-Type", dnsMediaType)
					_, _ = w.Write(wire)
				})
				var address string
				var bounded *boundedQUICPacketConn
				switch protocol {
				case "DoT":
					address = startDNSStreamServer(t, serverTLS)
				case "DoH":
					server := httptest.NewUnstartedServer(handler)
					server.TLS = serverTLS
					server.StartTLS()
					t.Cleanup(server.Close)
					address = server.Listener.Addr().String()
				case "DoQ":
					listener, packetConn := listenBoundedQUIC(t, serverTLS, "doq")
					address, bounded = listener.Addr().String(), packetConn
					go serveDoQ(t, listener, func(_ context.Context, stream *quic.Stream) {
						wire, err := readDNSMessage(stream, MaxDNSResponseBytes)
						if err != nil {
							return
						}
						var trailing [1]byte
						if n, err := stream.Read(trailing[:]); n != 0 || err != io.EOF {
							t.Errorf("DoQ request did not end with FIN: n=%d, err=%v", n, err)
							return
						}
						if len(wire) < 2 || binary.BigEndian.Uint16(wire[:2]) != 0 {
							t.Errorf("DoQ query ID must be zero on the wire: %x", wire)
							return
						}
						_ = writeDNSMessage(stream, wire)
					})
				case "H3":
					listener, packetConn := listenBoundedQUIC(t, serverTLS, http3.NextProtoH3)
					address, bounded = listener.Addr().String(), packetConn
					server := &http3.Server{Handler: handler}
					t.Cleanup(func() { _ = server.Close() })
					go func() { _ = server.ServeListener(listener) }()
				}

				resolve := func(roots *x509.CertPool, hostname string, maxBytes int, verify func(tls.ConnectionState) error) ([]byte, error) {
					resolver := newUpstreamResolver()
					resolver.tls = &tls.Config{RootCAs: roots, VerifyConnection: verify}
					request := ResolveRequest{DNSMessage: query, MaxBytes: maxBytes}
					switch protocol {
					case "DoT":
						request.Endpoint = encodeTestStamp(0x03, address, nil, hostname, "")
					case "DoH":
						httpTransport := http.DefaultTransport.(*http.Transport).Clone()
						defer httpTransport.CloseIdleConnections()
						httpTransport.TLSClientConfig = resolver.clientTLS(hostname, nil)
						resolver.https.client.Transport = httpTransport
						request.Endpoint = "https://" + address + path
					case "DoQ":
						request.Endpoint = encodeTestStamp(0x04, address, nil, hostname, "")
					case "H3":
						spec := transportSpec{address: address, sni: hostname, path: path}
						return exchangeHTTP3(ctx, spec, query, maxBytes, resolver.clientTLS(hostname, []string{http3.NextProtoH3}))
					}
					return resolver.Resolve(ctx, request)
				}

				wire, err := resolve(roots, "localhost", MaxDNSResponseBytes, func(state tls.ConnectionState) error {
					if state.Version != tls.VersionTLS13 || state.CurveID != curve || state.ServerName != "localhost" ||
						state.PeerCertificates[0].SignatureAlgorithm != x509.ECDSAWithSHA256 {
						return fmt.Errorf("negotiated version=%#x curve=%s SNI=%q certificate=%s",
							state.Version, state.CurveID, state.ServerName, state.PeerCertificates[0].SignatureAlgorithm)
					}
					t.Logf("TLS 1.3, %s, %s, SNI %s", state.CurveID, state.PeerCertificates[0].SignatureAlgorithm, state.ServerName)
					return nil
				})
				if err != nil || !bytes.Equal(wire, query) {
					t.Fatalf("DNS exchange got=%x want=%x err=%v", wire, query, err)
				}
				if bounded != nil {
					largest := bounded.largestInitial.Load()
					packets := bounded.initialPackets.Load()
					t.Logf("received %d Initial UDP datagrams, largest %d bytes", packets, largest)
					if largest < 1200 || largest > quicTestUDPPayloadLimit {
						t.Fatalf("invalid Initial datagram size %d", largest)
					}
					if curve == tls.X25519MLKEM768 && packets < 2 {
						t.Fatal("hybrid ClientHello did not span multiple Initial datagrams")
					}
				}
				if _, err := resolve(roots, "localhost", len(query)-1, nil); !errors.Is(err, ErrResponseTooLarge) {
					t.Fatalf("oversized response error = %v", err)
				}
				if _, err := resolve(roots, "wrong.example", MaxDNSResponseBytes, nil); err == nil {
					t.Fatal("accepted the wrong certificate hostname")
				}
				if _, err := resolve(x509.NewCertPool(), "localhost", MaxDNSResponseBytes, nil); err == nil {
					t.Fatal("accepted an untrusted certificate")
				}
				if ctx.Err() != nil {
					t.Fatalf("certificate rejection ran out of time: %v", ctx.Err())
				}
			})
		}
	}
}

func TestQUICDNSCancelsInFlightRequest(t *testing.T) {
	for _, protocol := range []string{"quic", "h3"} {
		t.Run(protocol, func(t *testing.T) {
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			serverTLS := testTLSConfig(t)
			cert, err := x509.ParseCertificate(serverTLS.Certificates[0].Certificate[0])
			if err != nil {
				t.Fatal(err)
			}
			roots := x509.NewCertPool()
			roots.AddCert(cert)
			var endpoint string
			cancelled := make(chan struct{})
			if protocol == "quic" {
				listener, _ := listenBoundedQUIC(t, serverTLS, "doq")
				endpoint = "quic://" + listener.Addr().String()
				go serveDoQ(t, listener, func(_ context.Context, stream *quic.Stream) {
					if _, err := readDNSMessage(stream, MaxDNSResponseBytes); err != nil {
						return
					}
					cancel()
					<-stream.Context().Done()
					close(cancelled)
				})
			} else {
				listener, _ := listenBoundedQUIC(t, serverTLS, http3.NextProtoH3)
				endpoint = "h3://" + listener.Addr().String()
				server := &http3.Server{Handler: http.HandlerFunc(func(_ http.ResponseWriter, req *http.Request) {
					cancel()
					<-req.Context().Done()
					close(cancelled)
				})}
				t.Cleanup(func() { _ = server.Close() })
				go func() { _ = server.ServeListener(listener) }()
			}
			resolver := newUpstreamResolver()
			resolver.tls = &tls.Config{RootCAs: roots}
			result := make(chan error, 1)
			go func() {
				_, err := resolver.Resolve(ctx, ResolveRequest{Endpoint: endpoint, DNSMessage: testDNSQuery(5, "cancel.example")})
				result <- err
			}()
			select {
			case err := <-result:
				if err == nil || ctx.Err() != context.Canceled {
					t.Fatalf("Resolve returned %v with context error %v", err, ctx.Err())
				}
			case <-time.After(3 * time.Second):
				t.Fatal("Resolve did not return after cancellation")
			}
			select {
			case <-cancelled:
			case <-time.After(time.Second):
				t.Fatal("server did not observe cancellation")
			}
		})
	}
}

func listenBoundedQUIC(t *testing.T, tlsConfig *tls.Config, alpn string) (*quic.Listener, *boundedQUICPacketConn) {
	t.Helper()
	udp, err := net.ListenPacket("udp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = udp.Close() })
	bounded := &boundedQUICPacketConn{PacketConn: udp}
	tlsConfig.NextProtos = []string{alpn}
	listener, err := quic.Listen(bounded, tlsConfig, &quic.Config{
		Versions: []quic.Version{quic.Version1}, InitialPacketSize: 1200,
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = listener.Close() })
	return listener, bounded
}

func serveDoQ(t *testing.T, listener *quic.Listener, handle func(context.Context, *quic.Stream)) {
	for {
		conn, err := listener.Accept(t.Context())
		if err != nil {
			return
		}
		go func() {
			stream, err := conn.AcceptStream(t.Context())
			if err != nil {
				return
			}
			defer stream.Close()
			handle(conn.Context(), stream)
		}()
	}
}
