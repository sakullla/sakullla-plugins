package doh

import (
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net"
	"net/url"
	"strconv"
	"strings"
)

type DNSJSONQuestion struct {
	Name string `json:"name"`
	Type uint16 `json:"type"`
}

type DNSJSONRecord struct {
	Name string `json:"name"`
	Type uint16 `json:"type"`
	TTL  uint32 `json:"TTL"`
	Data string `json:"data"`
}

type DNSJSONResponse struct {
	Status    uint16            `json:"Status"`
	TC        bool              `json:"TC"`
	RD        bool              `json:"RD"`
	RA        bool              `json:"RA"`
	AD        bool              `json:"AD"`
	CD        bool              `json:"CD"`
	Question  []DNSJSONQuestion `json:"Question"`
	Answer    []DNSJSONRecord   `json:"Answer,omitempty"`
	Authority []DNSJSONRecord   `json:"Authority,omitempty"`
	Comment   string            `json:"Comment,omitempty"`
}

var rrTypeByName = map[string]uint16{
	"A":      1,
	"NS":     2,
	"CNAME":  5,
	"SOA":    6,
	"PTR":    12,
	"MX":     15,
	"TXT":    16,
	"AAAA":   28,
	"SRV":    33,
	"NAPTR":  35,
	"DS":     43,
	"SSHFP":  44,
	"RRSIG":  46,
	"NSEC":   47,
	"DNSKEY": 48,
	"TLSA":   52,
	"SVCB":   64,
	"HTTPS":  65,
	"ANY":    255,
	"CAA":    257,
}

func parseRRType(raw string) (uint16, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return 1, nil // default A
	}
	if code, ok := rrTypeByName[strings.ToUpper(trimmed)]; ok {
		return code, nil
	}
	parsed, err := strconv.Atoi(trimmed)
	if err != nil || parsed < 1 || parsed > 65535 {
		return 0, ErrInvalidRequest
	}
	return uint16(parsed), nil
}

func parseDNSJSONQuery(rawQuery string) (parsedQuery, error) {
	if len(rawQuery) > 1024 {
		return parsedQuery{}, ErrInvalidRequest
	}
	values, err := url.ParseQuery(rawQuery)
	if err != nil {
		return parsedQuery{}, ErrInvalidRequest
	}
	name := strings.TrimSpace(values.Get("name"))
	if name == "" {
		return parsedQuery{}, ErrInvalidRequest
	}
	normalized := normalizeDomain(name)
	if !isRuleDomain(normalized) {
		return parsedQuery{}, ErrInvalidRequest
	}
	qtype, err := parseRRType(values.Get("type"))
	if err != nil {
		return parsedQuery{}, err
	}
	cdFlag := parseQueryBool(values.Get("cd"))
	doFlag := parseQueryBool(values.Get("do"))

	wire := buildDNSJSONWireQuery(normalized, qtype, cdFlag, doFlag)
	return parseDNSQuery(wire)
}

func parseQueryBool(raw string) bool {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "1", "true", "yes":
		return true
	default:
		return false
	}
}

func buildDNSJSONWireQuery(name string, qtype uint16, cdFlag, doFlag bool) []byte {
	wire := make([]byte, 12, 64)
	flags := uint16(0x0100) // RD=1
	if cdFlag {
		flags |= 0x0010
	}
	binary.BigEndian.PutUint16(wire[0:2], 0)
	binary.BigEndian.PutUint16(wire[2:4], flags)
	binary.BigEndian.PutUint16(wire[4:6], 1)
	if doFlag {
		binary.BigEndian.PutUint16(wire[10:12], 1)
	}
	wire = append(wire, encodeDNSName(name)...)
	wire = binary.BigEndian.AppendUint16(wire, qtype)
	wire = binary.BigEndian.AppendUint16(wire, 1) // IN
	if doFlag {
		// OPT RR with DO bit set (0x8000).
		wire = append(wire, 0, 0, 41, 0x04, 0xd0, 0, 0, 0x80, 0, 0, 0)
	}
	return wire
}

func encodeDNSWireToJSON(wire []byte) ([]byte, error) {
	decoded, err := decodeDNSWireToJSON(wire)
	if err != nil {
		return nil, err
	}
	return json.Marshal(decoded)
}

func decodeDNSWireToJSON(wire []byte) (DNSJSONResponse, error) {
	if len(wire) < 12 {
		return DNSJSONResponse{}, ErrInvalidDNSMessage
	}
	flags := binary.BigEndian.Uint16(wire[2:4])
	qdCount := int(binary.BigEndian.Uint16(wire[4:6]))
	anCount := int(binary.BigEndian.Uint16(wire[6:8]))
	nsCount := int(binary.BigEndian.Uint16(wire[8:10]))

	resp := DNSJSONResponse{
		Status:   flags & 0x000f,
		TC:       flags&0x0200 != 0,
		RD:       flags&0x0100 != 0,
		RA:       flags&0x0080 != 0,
		AD:       flags&0x0020 != 0,
		CD:       flags&0x0010 != 0,
		Question: make([]DNSJSONQuestion, 0, qdCount),
	}

	offset := 12
	for i := 0; i < qdCount; i++ {
		name, next, err := decodeDNSName(wire, offset)
		if err != nil || next+4 > len(wire) {
			return DNSJSONResponse{}, ErrInvalidDNSMessage
		}
		qtype := binary.BigEndian.Uint16(wire[next : next+2])
		resp.Question = append(resp.Question, DNSJSONQuestion{
			Name: ensureTrailingDot(name),
			Type: qtype,
		})
		offset = next + 4
	}

	if anCount > 0 {
		resp.Answer = make([]DNSJSONRecord, 0, anCount)
	}
	for i := 0; i < anCount; i++ {
		rec, next, err := decodeJSONRR(wire, offset)
		if err != nil {
			return DNSJSONResponse{}, err
		}
		resp.Answer = append(resp.Answer, rec)
		offset = next
	}

	if nsCount > 0 {
		resp.Authority = make([]DNSJSONRecord, 0, nsCount)
	}
	for i := 0; i < nsCount; i++ {
		rec, next, err := decodeJSONRR(wire, offset)
		if err != nil {
			return DNSJSONResponse{}, err
		}
		resp.Authority = append(resp.Authority, rec)
		offset = next
	}

	return resp, nil
}

func decodeJSONRR(wire []byte, offset int) (DNSJSONRecord, int, error) {
	name, next, err := decodeDNSName(wire, offset)
	if err != nil || next+10 > len(wire) {
		return DNSJSONRecord{}, 0, ErrInvalidDNSMessage
	}
	rrType := binary.BigEndian.Uint16(wire[next : next+2])
	ttl := binary.BigEndian.Uint32(wire[next+4 : next+8])
	rdlen := int(binary.BigEndian.Uint16(wire[next+8 : next+10]))
	rdataStart := next + 10
	rdataEnd := rdataStart + rdlen
	if rdataEnd > len(wire) {
		return DNSJSONRecord{}, 0, ErrInvalidDNSMessage
	}
	data := formatRData(wire, rrType, rdataStart, rdataEnd)
	return DNSJSONRecord{
		Name: ensureTrailingDot(name),
		Type: rrType,
		TTL:  ttl,
		Data: data,
	}, rdataEnd, nil
}

func decodeDNSName(wire []byte, offset int) (string, int, error) {
	var labels []string
	consumedEnd := -1
	expandedLength := 0
	visited := make(map[int]struct{}, 4)
	for count := 0; count <= 127; count++ {
		if offset < 12 || offset >= len(wire) {
			return "", 0, ErrInvalidDNSMessage
		}
		if _, exists := visited[offset]; exists {
			return "", 0, ErrInvalidDNSMessage
		}
		visited[offset] = struct{}{}
		length := int(wire[offset])
		if length&0xc0 == 0xc0 {
			if offset+1 >= len(wire) {
				return "", 0, ErrInvalidDNSMessage
			}
			pointer := int(binary.BigEndian.Uint16(wire[offset:offset+2]) & 0x3fff)
			if pointer < 12 || pointer >= offset {
				return "", 0, ErrInvalidDNSMessage
			}
			if consumedEnd < 0 {
				consumedEnd = offset + 2
			}
			offset = pointer
			continue
		}
		if length&0xc0 != 0 || length > 63 || offset+1+length > len(wire) {
			return "", 0, ErrInvalidDNSMessage
		}
		expandedLength += length + 1
		if expandedLength > 255 {
			return "", 0, ErrInvalidDNSMessage
		}
		offset++
		if length == 0 {
			if consumedEnd < 0 {
				consumedEnd = offset
			}
			return strings.Join(labels, "."), consumedEnd, nil
		}
		labels = append(labels, string(wire[offset:offset+length]))
		offset += length
	}
	return "", 0, ErrInvalidDNSMessage
}

func ensureTrailingDot(name string) string {
	if name == "" {
		return "."
	}
	if strings.HasSuffix(name, ".") {
		return name
	}
	return name + "."
}

func formatRData(wire []byte, rrType uint16, start, end int) string {
	rdata := wire[start:end]
	switch rrType {
	case 1: // A
		if len(rdata) == 4 {
			return net.IP(rdata).String()
		}
	case 28: // AAAA
		if len(rdata) == 16 {
			return net.IP(rdata).String()
		}
	case 2, 5, 12: // NS, CNAME, PTR
		if name, next, err := decodeDNSName(wire, start); err == nil && next == end {
			return ensureTrailingDot(name)
		}
	case 15: // MX
		if len(rdata) >= 3 {
			pref := binary.BigEndian.Uint16(rdata[0:2])
			if name, next, err := decodeDNSName(wire, start+2); err == nil && next == end {
				return fmt.Sprintf("%d %s", pref, ensureTrailingDot(name))
			}
		}
	case 16: // TXT
		var parts []string
		for pos := 0; pos < len(rdata); {
			n := int(rdata[pos])
			pos++
			if pos+n > len(rdata) {
				break
			}
			parts = append(parts, strconv.Quote(string(rdata[pos:pos+n])))
			pos += n
		}
		if len(parts) > 0 {
			return strings.Join(parts, " ")
		}
	case 6: // SOA
		mname, pos, err1 := decodeDNSName(wire, start)
		if err1 == nil {
			rname, pos2, err2 := decodeDNSName(wire, pos)
			if err2 == nil && pos2+20 == end {
				serial := binary.BigEndian.Uint32(wire[pos2 : pos2+4])
				refresh := binary.BigEndian.Uint32(wire[pos2+4 : pos2+8])
				retry := binary.BigEndian.Uint32(wire[pos2+8 : pos2+12])
				expire := binary.BigEndian.Uint32(wire[pos2+12 : pos2+16])
				minimum := binary.BigEndian.Uint32(wire[pos2+16 : pos2+20])
				return fmt.Sprintf("%s %s %d %d %d %d %d", ensureTrailingDot(mname), ensureTrailingDot(rname), serial, refresh, retry, expire, minimum)
			}
		}
	case 33: // SRV
		if len(rdata) >= 7 {
			priority := binary.BigEndian.Uint16(rdata[0:2])
			weight := binary.BigEndian.Uint16(rdata[2:4])
			port := binary.BigEndian.Uint16(rdata[4:6])
			if target, next, err := decodeDNSName(wire, start+6); err == nil && next == end {
				return fmt.Sprintf("%d %d %d %s", priority, weight, port, ensureTrailingDot(target))
			}
		}
	case 257: // CAA
		if len(rdata) >= 2 {
			flags := rdata[0]
			tagLen := int(rdata[1])
			if 2+tagLen <= len(rdata) {
				tag := string(rdata[2 : 2+tagLen])
				val := string(rdata[2+tagLen:])
				return fmt.Sprintf("%d %s %q", flags, tag, val)
			}
		}
	case 64, 65: // SVCB, HTTPS
		if formatted, ok := formatSVCB(wire, start, end); ok {
			return formatted
		}
	}
	return fmt.Sprintf(`\# %d %s`, len(rdata), hex.EncodeToString(rdata))
}

func formatSVCB(wire []byte, start, end int) (string, bool) {
	if end-start < 3 {
		return "", false
	}
	priority := binary.BigEndian.Uint16(wire[start : start+2])
	target, pos, err := decodeDNSName(wire, start+2)
	if err != nil || pos > end {
		return "", false
	}
	parts := []string{strconv.Itoa(int(priority)), ensureTrailingDot(target)}
	for pos < end {
		if pos+4 > end {
			return "", false
		}
		key := binary.BigEndian.Uint16(wire[pos : pos+2])
		valLen := int(binary.BigEndian.Uint16(wire[pos+2 : pos+4]))
		pos += 4
		if pos+valLen > end {
			return "", false
		}
		val := wire[pos : pos+valLen]
		pos += valLen
		switch key {
		case 1: // alpn
			var alpns []string
			for p := 0; p < len(val); {
				n := int(val[p])
				p++
				if p+n > len(val) {
					break
				}
				alpns = append(alpns, string(val[p:p+n]))
				p += n
			}
			parts = append(parts, `alpn="`+strings.Join(alpns, ",")+`"`)
		case 3: // port
			if len(val) == 2 {
				parts = append(parts, fmt.Sprintf("port=%d", binary.BigEndian.Uint16(val)))
			}
		case 4: // ipv4hint
			if len(val)%4 == 0 && len(val) > 0 {
				var ips []string
				for p := 0; p < len(val); p += 4 {
					ips = append(ips, net.IP(val[p:p+4]).String())
				}
				parts = append(parts, "ipv4hint="+strings.Join(ips, ","))
			}
		case 5: // ech
			parts = append(parts, "ech="+base64.StdEncoding.EncodeToString(val))
		case 6: // ipv6hint
			if len(val)%16 == 0 && len(val) > 0 {
				var ips []string
				for p := 0; p < len(val); p += 16 {
					ips = append(ips, net.IP(val[p:p+16]).String())
				}
				parts = append(parts, "ipv6hint="+strings.Join(ips, ","))
			}
		default:
			parts = append(parts, fmt.Sprintf("key%d=%s", key, hex.EncodeToString(val)))
		}
	}
	return strings.Join(parts, " "), true
}
