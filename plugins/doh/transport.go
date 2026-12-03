package doh

import (
	"context"
	"crypto/ecdh"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/tls"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net"
	"net/http"
	"net/url"
	"strings"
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
	dnsCryptMinPad        = 256
	dnsCryptPadAlign      = 64
	dnsCryptCertMagic     = 0x444e5343
	dnsCryptResolverMagic = "r6fnvWj8"
)

type transportSpec struct {
	kind     transportKind
	network  string
	address  string
	sni      string
	path     string
	httpsURL string
	stamp    dnsStamp
}

type dnsStamp struct {
	protocol  byte
	address   string
	hostname  string
	path      string
	publicKey []byte
}

type upstreamResolver struct {
	https *httpUpstreamResolver
	tls   *tls.Config
}

func newUpstreamResolver() *upstreamResolver {
	return &upstreamResolver{https: newHTTPClientResolver()}
}

func newHTTPUpstreamResolver() Resolver {
	return newUpstreamResolver()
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
		return resolver.https.Resolve(ctx, ResolveRequest{Endpoint: spec.httpsURL, DNSMessage: request.DNSMessage, MaxBytes: limit})
	case transportUDP:
		return exchangePacket(ctx, "udp", spec.address, request.DNSMessage, limit)
	case transportTCP:
		return exchangeStream(ctx, func(ctx context.Context) (net.Conn, error) {
			return (&net.Dialer{}).DialContext(ctx, "tcp", spec.address)
		}, request.DNSMessage, limit)
	case transportTLS:
		return exchangeStream(ctx, func(ctx context.Context) (net.Conn, error) {
			return (&tls.Dialer{Config: resolver.clientTLS(spec.sni, nil)}).DialContext(ctx, "tcp", spec.address)
		}, request.DNSMessage, limit)
	case transportH3:
		return exchangeHTTP3(ctx, spec, request.DNSMessage, limit, resolver.clientTLS(spec.sni, []string{http3.NextProtoH3}))
	case transportQUIC:
		return exchangeDoQ(ctx, spec, request.DNSMessage, limit, resolver.clientTLS(spec.sni, []string{"doq"}))
	case transportDNSCrypt:
		return exchangeDNSCrypt(ctx, spec, request.DNSMessage, limit)
	default:
		return nil, ErrInvalidRequest
	}
}

func (resolver *upstreamResolver) clientTLS(sni string, alpns []string) *tls.Config {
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
	return config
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
			return transportSpec{kind: transportHTTPS, httpsURL: normalized}, nil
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
	if host == "" && stamp.hostname == "" {
		return transportSpec{}, ErrInvalidRequest
	}
	if host == "" {
		host = stamp.hostname
	}
	switch stamp.protocol {
	case 0x00:
		return udpSpec(host, defaultPort(port, "53")), nil
	case 0x01:
		if len(stamp.publicKey) != 32 {
			return transportSpec{}, ErrInvalidRequest
		}
		return transportSpec{kind: transportDNSCrypt, address: net.JoinHostPort(host, defaultPort(port, "443")), stamp: stamp}, nil
	case 0x02:
		path := stamp.path
		if path == "" {
			path = DNSQueryPath
		}
		hostname := stamp.hostname
		if hostname == "" {
			hostname = host
		}
		if port != "" && port != "443" {
			return transportSpec{kind: transportHTTPS, httpsURL: "https://" + net.JoinHostPort(hostname, port) + path}, nil
		}
		return transportSpec{kind: transportHTTPS, httpsURL: "https://" + hostname + path}, nil
	case 0x03:
		sni := stamp.hostname
		if sni == "" {
			sni = host
		}
		return tlsSpec(host, defaultPort(port, "853"), sni), nil
	case 0x04:
		sni := stamp.hostname
		if sni == "" {
			sni = host
		}
		return quicSpec(host, defaultPort(port, "853"), sni), nil
	default:
		return transportSpec{}, ErrInvalidRequest
	}
}

func stampHostPort(stamp dnsStamp) (string, string) {
	address := strings.TrimSpace(stamp.address)
	if address == "" {
		return "", ""
	}
	if ip := net.ParseIP(address); ip != nil {
		return ip.String(), ""
	}
	host, port, err := net.SplitHostPort(address)
	if err != nil {
		return address, ""
	}
	return host, port
}

func parseDNSStamp(token string) (dnsStamp, error) {
	raw := strings.TrimPrefix(token, "sdns://")
	payload, err := base64.RawURLEncoding.DecodeString(strings.TrimRight(raw, "="))
	if err != nil {
		payload, err = base64.URLEncoding.DecodeString(raw)
	}
	if err != nil || len(payload) < 10 {
		return dnsStamp{}, ErrInvalidRequest
	}
	stamp := dnsStamp{protocol: payload[0]}
	offset := 9
	address, offset, err := readStampString(payload, offset)
	if err != nil {
		return dnsStamp{}, err
	}
	stamp.address = address
	switch stamp.protocol {
	case 0x00:
		return stamp, nil
	case 0x01:
		if offset+32 > len(payload) {
			return dnsStamp{}, ErrInvalidRequest
		}
		stamp.publicKey = append([]byte(nil), payload[offset:offset+32]...)
		offset += 32
		stamp.hostname, _, err = readStampString(payload, offset)
		return stamp, err
	case 0x02, 0x03, 0x04:
		_, offset, err = readStampString(payload, offset)
		if err != nil {
			return dnsStamp{}, err
		}
		stamp.hostname, offset, err = readStampString(payload, offset)
		if err != nil {
			return dnsStamp{}, err
		}
		if stamp.protocol == 0x02 {
			stamp.path, _, err = readStampString(payload, offset)
		}
		return stamp, err
	default:
		return dnsStamp{}, ErrInvalidRequest
	}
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

func exchangePacket(ctx context.Context, network, address string, query []byte, limit int) ([]byte, error) {
	dialer := net.Dialer{}
	conn, err := dialer.DialContext(ctx, network, address)
	if err != nil {
		return nil, ErrUpstreamFailed
	}
	defer conn.Close()
	if deadline, ok := ctx.Deadline(); ok {
		_ = conn.SetDeadline(deadline)
	}
	if _, err := conn.Write(query); err != nil {
		return nil, ErrUpstreamFailed
	}
	buffer := make([]byte, limit)
	read, err := conn.Read(buffer)
	if err != nil || read == 0 {
		return nil, ErrUpstreamFailed
	}
	return append([]byte(nil), buffer[:read]...), nil
}

func exchangeStream(ctx context.Context, dial func(context.Context) (net.Conn, error), query []byte, limit int) ([]byte, error) {
	conn, err := dial(ctx)
	if err != nil {
		return nil, ErrUpstreamFailed
	}
	defer conn.Close()
	if deadline, ok := ctx.Deadline(); ok {
		_ = conn.SetDeadline(deadline)
	}
	if err := writeDNSMessage(conn, query); err != nil {
		return nil, err
	}
	return readDNSMessage(conn, limit)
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
	portNumber, err := net.DefaultResolver.LookupPort(ctx, "udp", port)
	if err != nil {
		return nil, err
	}
	remote := net.UDPAddr{IP: addresses[0].IP, Zone: addresses[0].Zone, Port: portNumber}
	return quic.DialAddr(ctx, remote.String(), tlsConfig, config)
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
		return nil, err
	}
	var trailing [1]byte
	if n, err := stream.Read(trailing[:]); n != 0 || err != io.EOF {
		return nil, ErrUpstreamFailed
	}
	if len(response) >= 2 && len(query) >= 2 {
		response[0], response[1] = query[0], query[1]
	}
	return response, nil
}

func exchangeDNSCrypt(ctx context.Context, spec transportSpec, query []byte, limit int) ([]byte, error) {
	cert, err := fetchDNSCryptCert(ctx, spec)
	if err != nil {
		return nil, err
	}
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
	boxKey := hsalsa20(shared, make([]byte, 16))
	nonce := make([]byte, 24)
	if _, err := rand.Read(nonce[:12]); err != nil {
		return nil, ErrUpstreamFailed
	}
	boxed := secretboxSeal(boxKey, nonce, padDNSCryptQuery(query))
	packet := append(append(append(append([]byte(nil), cert.clientMagic...), clientPriv.PublicKey().Bytes()...), nonce[:12]...), boxed...)
	conn, err := (&net.Dialer{}).DialContext(ctx, "udp", spec.address)
	if err != nil {
		return nil, ErrUpstreamFailed
	}
	defer conn.Close()
	if deadline, ok := ctx.Deadline(); ok {
		_ = conn.SetDeadline(deadline)
	}
	if _, err := conn.Write(packet); err != nil {
		return nil, ErrUpstreamFailed
	}
	buffer := make([]byte, max(limit+64, 4096))
	read, err := conn.Read(buffer)
	if err != nil || read < 8+12+16 {
		return nil, ErrUpstreamFailed
	}
	if string(buffer[:8]) != dnsCryptResolverMagic {
		return nil, ErrUpstreamFailed
	}
	copy(nonce[12:], buffer[8:20])
	plain, ok := secretboxOpen(boxKey, nonce, buffer[20:read])
	if !ok {
		return nil, ErrUpstreamFailed
	}
	plain = trimDNSCryptPadding(plain)
	if len(plain) < 12 || len(plain) > limit {
		return nil, ErrResponseTooLarge
	}
	return plain, nil
}

type dnsCryptCert struct {
	resolverPK  []byte
	clientMagic []byte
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
	for _, record := range records {
		cert, ok := parseDNSCryptCert(record, spec.stamp.publicKey, now)
		if ok {
			return cert, nil
		}
	}
	return dnsCryptCert{}, ErrUpstreamFailed
}

func parseDNSCryptCert(record, providerPK []byte, now uint32) (dnsCryptCert, bool) {
	if len(record) < 124 || binary.BigEndian.Uint32(record[:4]) != dnsCryptCertMagic {
		return dnsCryptCert{}, false
	}
	if binary.BigEndian.Uint16(record[4:6]) != 1 {
		return dnsCryptCert{}, false
	}
	signed := record[72:124]
	if !ed25519.Verify(providerPK, signed, record[8:72]) {
		return dnsCryptCert{}, false
	}
	start := binary.BigEndian.Uint32(record[116:120])
	end := binary.BigEndian.Uint32(record[120:124])
	if now < start || now > end {
		return dnsCryptCert{}, false
	}
	return dnsCryptCert{resolverPK: append([]byte(nil), record[72:104]...), clientMagic: append([]byte(nil), record[104:112]...)}, true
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
