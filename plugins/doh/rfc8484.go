package doh

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"mime"
	"net"
	"strconv"
	"strings"
)

const (
	ednsOptionECS      = 8
	ecsFamilyIPv4      = 1
	ecsFamilyIPv6      = 2
	defaultECSv4Prefix = 24
	defaultECSv6Prefix = 56
)

const (
	dnsMediaType     = "application/dns-message"
	dnsJSONMediaType = "application/dns-json"
)

type parsedQuery struct {
	wire, question     []byte
	key, digest, qtype string
	id                 uint16
	hasECS             bool
}

func parseHTTPRequest(request HTTPRequest) (parsedQuery, error) {
	if !acceptsDNSMessage(request.Accept) {
		return parsedQuery{}, ErrUnsupportedMediaType
	}
	var wire []byte
	switch request.Method {
	case "GET":
		if request.ContentType != "" || len(request.Body) != 0 || !strings.HasPrefix(request.Query, "dns=") || strings.Contains(request.Query, "&") || len(request.Query) == 4 {
			return parsedQuery{}, ErrInvalidRequest
		}
		encoded := strings.TrimPrefix(request.Query, "dns=")
		if strings.Contains(encoded, "=") {
			return parsedQuery{}, ErrInvalidRequest
		}
		decoded, err := base64.RawURLEncoding.Strict().DecodeString(encoded)
		if err != nil {
			return parsedQuery{}, ErrInvalidRequest
		}
		wire = decoded
	case "POST":
		mediaType, _, err := mime.ParseMediaType(request.ContentType)
		if request.Query != "" || err != nil || !strings.EqualFold(mediaType, dnsMediaType) {
			return parsedQuery{}, ErrUnsupportedMediaType
		}
		wire = append([]byte(nil), request.Body...)
	default:
		return parsedQuery{}, ErrInvalidRequest
	}
	if len(wire) > MaxDNSRequestBytes {
		return parsedQuery{}, ErrRequestTooLarge
	}
	return parseDNSQuery(wire)
}

func acceptsDNSMessage(value string) bool {
	if strings.TrimSpace(value) == "" {
		return true
	}
	ranges, ok := splitHTTPList(value)
	if !ok {
		return false
	}
	for _, current := range ranges {
		mediaType, parameters, err := mime.ParseMediaType(current)
		if err != nil {
			return false
		}
		quality := 1.0
		if raw, exists := parameters["q"]; exists {
			quality, err = strconv.ParseFloat(raw, 64)
			if err != nil || quality < 0 || quality > 1 {
				return false
			}
		}
		if quality > 0 && (strings.EqualFold(mediaType, dnsMediaType) || mediaType == "application/*" || mediaType == "*/*") {
			return true
		}
	}
	return false
}

func acceptsDNSJSON(value string) bool {
	if strings.TrimSpace(value) == "" {
		return false
	}
	ranges, ok := splitHTTPList(value)
	if !ok {
		return false
	}
	for _, current := range ranges {
		mediaType, parameters, err := mime.ParseMediaType(current)
		if err != nil {
			return false
		}
		quality := 1.0
		if raw, exists := parameters["q"]; exists {
			quality, err = strconv.ParseFloat(raw, 64)
			if err != nil || quality < 0 || quality > 1 {
				return false
			}
		}
		if quality > 0 && (strings.EqualFold(mediaType, dnsJSONMediaType) || strings.EqualFold(mediaType, "application/json")) {
			return true
		}
	}
	return false
}

func splitHTTPList(value string) ([]string, bool) {
	if len(value) > 4096 {
		return nil, false
	}
	var result []string
	start, quoted, escaped := 0, false, false
	for index, current := range value {
		switch {
		case escaped:
			escaped = false
		case quoted && current == '\\':
			escaped = true
		case current == '"':
			quoted = !quoted
		case current == ',' && !quoted:
			part := strings.TrimSpace(value[start:index])
			if part == "" {
				return nil, false
			}
			result = append(result, part)
			start = index + 1
		}
	}
	part := strings.TrimSpace(value[start:])
	if quoted || escaped || part == "" {
		return nil, false
	}
	return append(result, part), true
}

func parseDNSQuery(wire []byte) (parsedQuery, error) {
	if len(wire) < 17 {
		return parsedQuery{}, ErrInvalidDNSMessage
	}
	flags := binary.BigEndian.Uint16(wire[2:4])
	additionalCount := binary.BigEndian.Uint16(wire[10:12])
	if flags&0x8000 != 0 || flags&0x7800 != 0 || binary.BigEndian.Uint16(wire[4:6]) != 1 || binary.BigEndian.Uint16(wire[6:8]) != 0 || binary.BigEndian.Uint16(wire[8:10]) != 0 || additionalCount > 1 {
		return parsedQuery{}, ErrInvalidDNSMessage
	}
	questionEnd, canonicalName, err := parseQuestionName(wire, 12)
	if err != nil || questionEnd+4 > len(wire) {
		return parsedQuery{}, ErrInvalidDNSMessage
	}
	qtype := binary.BigEndian.Uint16(wire[questionEnd : questionEnd+2])
	qclass := binary.BigEndian.Uint16(wire[questionEnd+2 : questionEnd+4])
	if qtype == 0 || qclass != 1 {
		return parsedQuery{}, ErrInvalidDNSMessage
	}
	if additionalCount == 0 && questionEnd+4 != len(wire) {
		return parsedQuery{}, ErrInvalidDNSMessage
	}
	hasECS := false
	if additionalCount == 1 {
		if err := validateEDNSQuery(wire, questionEnd+4); err != nil {
			return parsedQuery{}, err
		}
		hasECS = ednsHasOption(wire, questionEnd+4, ednsOptionECS)
	}
	normalized := append([]byte(nil), wire...)
	normalized[0], normalized[1] = 0, 0
	copy(normalized[12:questionEnd], canonicalName)
	digest := sha256.Sum256(normalized)
	question := normalized[12 : questionEnd+4 : questionEnd+4]
	return parsedQuery{wire: append([]byte(nil), wire...), question: question, key: hex.EncodeToString(digest[:]), digest: hex.EncodeToString(digest[:8]), qtype: strconv.Itoa(int(qtype)), id: binary.BigEndian.Uint16(wire[:2]), hasECS: hasECS}, nil
}

func validateEDNSQuery(wire []byte, offset int) error {
	if offset+11 > len(wire) || wire[offset] != 0 {
		return ErrInvalidDNSMessage
	}
	next := offset + 1
	if binary.BigEndian.Uint16(wire[next:next+2]) != 41 {
		return ErrInvalidDNSMessage
	}
	flags := binary.BigEndian.Uint32(wire[next+4 : next+8])
	if flags&0xffff7fff != 0 {
		return ErrInvalidDNSMessage
	}
	rdataLength := int(binary.BigEndian.Uint16(wire[next+8 : next+10]))
	rdataStart, rdataEnd := next+10, next+10+rdataLength
	if rdataEnd != len(wire) {
		return ErrInvalidDNSMessage
	}
	for rdataStart < rdataEnd {
		if rdataStart+4 > rdataEnd {
			return ErrInvalidDNSMessage
		}
		optionLength := int(binary.BigEndian.Uint16(wire[rdataStart+2 : rdataStart+4]))
		rdataStart += 4
		if rdataStart+optionLength > rdataEnd {
			return ErrInvalidDNSMessage
		}
		rdataStart += optionLength
	}
	return nil
}

func ednsHasOption(wire []byte, offset int, code uint16) bool {
	if offset+11 > len(wire) || wire[offset] != 0 {
		return false
	}
	next := offset + 1
	rdataLength := int(binary.BigEndian.Uint16(wire[next+8 : next+10]))
	rdataStart, rdataEnd := next+10, next+10+rdataLength
	if rdataEnd > len(wire) {
		return false
	}
	for rdataStart < rdataEnd {
		if rdataStart+4 > rdataEnd {
			return false
		}
		optionCode := binary.BigEndian.Uint16(wire[rdataStart : rdataStart+2])
		optionLength := int(binary.BigEndian.Uint16(wire[rdataStart+2 : rdataStart+4]))
		if optionCode == code {
			return true
		}
		rdataStart += 4 + optionLength
	}
	return false
}

func isPrivateOrNonGlobalIP(ip net.IP) bool {
	if ip == nil {
		return true
	}
	if ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() || ip.IsMulticast() || ip.IsUnspecified() || ip.IsInterfaceLocalMulticast() {
		return true
	}
	if v4 := ip.To4(); v4 != nil {
		// 0.0.0.0/8 ("this network"), 100.64.0.0/10 (RFC 6598 CGNAT), 255.255.255.255 (broadcast).
		if v4[0] == 0 {
			return true
		}
		if v4[0] == 100 && v4[1] >= 64 && v4[1] <= 127 {
			return true
		}
		if v4[0] == 255 && v4[1] == 255 && v4[2] == 255 && v4[3] == 255 {
			return true
		}
	}
	return false
}

func applyOutboundECS(query parsedQuery, forwarded net.IP) (wire []byte, ecsSource string) {
	return applyOutboundECSWithConfig(query, forwarded, true, defaultECSv4Prefix, defaultECSv6Prefix)
}

func applyOutboundECSWithConfig(query parsedQuery, forwarded net.IP, enabled bool, v4Prefix, v6Prefix uint8) (wire []byte, ecsSource string) {
	if query.hasECS {
		return query.wire, "query"
	}
	if !enabled || forwarded == nil || isPrivateOrNonGlobalIP(forwarded) {
		return query.wire, "none"
	}
	injected, subnetKey, err := injectECSWithPrefix(query.wire, forwarded, v4Prefix, v6Prefix)
	if err != nil {
		return query.wire, "none"
	}
	return injected, "forwarded:" + subnetKey
}

func injectECS(wire []byte, ip net.IP) ([]byte, error) {
	result, _, err := injectECSWithPrefix(wire, ip, defaultECSv4Prefix, defaultECSv6Prefix)
	return result, err
}

func injectECSWithPrefix(wire []byte, ip net.IP, v4Prefix, v6Prefix uint8) ([]byte, string, error) {
	if len(wire) < 12 {
		return nil, "", ErrInvalidDNSMessage
	}
	option, subnetKey, err := encodeECSOptionWithPrefix(ip, v4Prefix, v6Prefix)
	if err != nil {
		return nil, "", err
	}
	additionalCount := binary.BigEndian.Uint16(wire[10:12])
	if additionalCount == 0 {
		result := append(append([]byte(nil), wire...), encodeOPT(option)...)
		if len(result) > MaxDNSRequestBytes {
			return nil, "", ErrRequestTooLarge
		}
		binary.BigEndian.PutUint16(result[10:12], 1)
		return result, subnetKey, nil
	}
	questionEnd, _, err := parseQuestionName(wire, 12)
	if err != nil || questionEnd+4+11 > len(wire) || wire[questionEnd+4] != 0 {
		return nil, "", ErrInvalidDNSMessage
	}
	optStart := questionEnd + 4
	rdlengthOff := optStart + 9
	rdlength := int(binary.BigEndian.Uint16(wire[rdlengthOff : rdlengthOff+2]))
	if rdlengthOff+2+rdlength != len(wire) {
		return nil, "", ErrInvalidDNSMessage
	}
	result := append(append([]byte(nil), wire...), option...)
	if len(result) > MaxDNSRequestBytes {
		return nil, "", ErrRequestTooLarge
	}
	binary.BigEndian.PutUint16(result[rdlengthOff:rdlengthOff+2], uint16(rdlength+len(option)))
	return result, subnetKey, nil
}

func encodeOPT(option []byte) []byte {
	out := []byte{0, 0, 41, 0x04, 0xd0, 0, 0, 0, 0, byte(len(option) >> 8), byte(len(option))}
	return append(out, option...)
}

func encodeECSOption(ip net.IP) ([]byte, error) {
	opt, _, err := encodeECSOptionWithPrefix(ip, defaultECSv4Prefix, defaultECSv6Prefix)
	return opt, err
}

func encodeECSOptionWithPrefix(ip net.IP, v4Prefix, v6Prefix uint8) ([]byte, string, error) {
	family, prefix, addr, subnetKey := ecsAddressWithPrefix(ip, v4Prefix, v6Prefix)
	if family == 0 {
		return nil, "", ErrInvalidRequest
	}
	optionLen := 4 + len(addr)
	out := make([]byte, 4+optionLen)
	binary.BigEndian.PutUint16(out[0:2], ednsOptionECS)
	binary.BigEndian.PutUint16(out[2:4], uint16(optionLen))
	binary.BigEndian.PutUint16(out[4:6], family)
	out[6] = prefix
	out[7] = 0
	copy(out[8:], addr)
	return out, subnetKey, nil
}

func ecsAddress(ip net.IP) (uint16, uint8, []byte) {
	family, prefix, addr, _ := ecsAddressWithPrefix(ip, defaultECSv4Prefix, defaultECSv6Prefix)
	return family, prefix, addr
}

func ecsAddressWithPrefix(ip net.IP, v4Prefix, v6Prefix uint8) (uint16, uint8, []byte, string) {
	if ip == nil {
		return 0, 0, nil, ""
	}
	if v4 := ip.To4(); v4 != nil {
		if v4Prefix > 32 {
			v4Prefix = defaultECSv4Prefix
		}
		trunc := truncateIP(v4, v4Prefix)
		full := make(net.IP, 4)
		copy(full, trunc)
		return ecsFamilyIPv4, v4Prefix, trunc, full.String() + "/" + strconv.Itoa(int(v4Prefix))
	}
	if v6 := ip.To16(); v6 != nil {
		if v6Prefix > 128 {
			v6Prefix = defaultECSv6Prefix
		}
		trunc := truncateIP(v6, v6Prefix)
		full := make(net.IP, 16)
		copy(full, trunc)
		return ecsFamilyIPv6, v6Prefix, trunc, full.String() + "/" + strconv.Itoa(int(v6Prefix))
	}
	return 0, 0, nil, ""
}

func truncateIP(ip []byte, prefix uint8) []byte {
	bits := int(prefix)
	if bits <= 0 {
		return []byte{}
	}
	nbytes := (bits + 7) / 8
	if nbytes > len(ip) {
		nbytes = len(ip)
	}
	out := make([]byte, nbytes)
	copy(out, ip[:nbytes])
	if rem := bits % 8; rem != 0 {
		out[nbytes-1] &= byte(0xff << (8 - rem))
	}
	return out
}

func parseForwardedFor(value string) net.IP {
	if value == "" || strings.Contains(value, ",") {
		return nil
	}
	var forValue string
	for _, item := range strings.Split(value, ";") {
		key, raw, found := strings.Cut(strings.TrimSpace(item), "=")
		if !found {
			continue
		}
		if !strings.EqualFold(key, "for") {
			continue
		}
		if forValue != "" {
			return nil
		}
		forValue = strings.Trim(raw, `"`)
	}
	if forValue == "" {
		return nil
	}
	return parseForwardedForIP(forValue)
}

func parseForwardedForIP(value string) net.IP {
	if strings.HasPrefix(value, "[") {
		host, _, err := net.SplitHostPort(value)
		if err != nil {
			host = strings.TrimSuffix(strings.TrimPrefix(value, "["), "]")
		}
		return net.ParseIP(host)
	}
	if ip := net.ParseIP(value); ip != nil {
		return ip
	}
	host, _, err := net.SplitHostPort(value)
	if err != nil {
		return nil
	}
	return net.ParseIP(host)
}

func parseQuestionName(wire []byte, offset int) (int, []byte, error) {
	canonical := make([]byte, 0, 255)
	for labels := 0; labels <= 127; labels++ {
		if offset >= len(wire) {
			return 0, nil, ErrInvalidDNSMessage
		}
		length := int(wire[offset])
		if length&0xc0 != 0 || length > 63 {
			return 0, nil, ErrInvalidDNSMessage
		}
		canonical = append(canonical, byte(length))
		offset++
		if length == 0 {
			if len(canonical) > 255 {
				return 0, nil, ErrInvalidDNSMessage
			}
			return offset, canonical, nil
		}
		if offset+length > len(wire) || len(canonical)+length > 255 {
			return 0, nil, ErrInvalidDNSMessage
		}
		for _, current := range wire[offset : offset+length] {
			if current >= 'A' && current <= 'Z' {
				current += 'a' - 'A'
			}
			canonical = append(canonical, current)
		}
		offset += length
	}
	return 0, nil, ErrInvalidDNSMessage
}

type responseMetadata struct {
	ttl       uint32
	cacheable bool
	negative  bool
	truncated bool
	rcode     uint16
}

func validateDNSResponse(query parsedQuery, wire []byte) (responseMetadata, []byte, error) {
	metadata, err := inspectDNSResponse(query, wire)
	if err != nil {
		return responseMetadata{}, nil, err
	}
	normalized := append([]byte(nil), wire...)
	normalized[0], normalized[1] = 0, 0
	return metadata, normalized, nil
}

func inspectDNSResponse(query parsedQuery, wire []byte) (responseMetadata, error) {
	if len(wire) > MaxDNSResponseBytes {
		return responseMetadata{}, ErrResponseTooLarge
	}
	if len(wire) < 17 || binary.BigEndian.Uint16(wire[:2]) != query.id {
		return responseMetadata{}, ErrResponseMismatch
	}
	flags := binary.BigEndian.Uint16(wire[2:4])
	if flags&0x8000 == 0 || flags&0x7800 != 0 || binary.BigEndian.Uint16(wire[4:6]) != 1 {
		return responseMetadata{}, ErrInvalidDNSMessage
	}
	questionEnd, canonicalName, err := parseQuestionName(wire, 12)
	if err != nil || questionEnd+4 > len(wire) {
		return responseMetadata{}, ErrInvalidDNSMessage
	}
	question := append(canonicalName, wire[questionEnd:questionEnd+4]...)
	if string(question) != string(query.question) {
		return responseMetadata{}, ErrResponseMismatch
	}
	offset := questionEnd + 4
	answerCount := int(binary.BigEndian.Uint16(wire[6:8]))
	authorityCount := int(binary.BigEndian.Uint16(wire[8:10]))
	additionalCount := int(binary.BigEndian.Uint16(wire[10:12]))
	var minAnswerTTL, minNegativeTTL uint32
	answerSeen, negativeSOASeen := false, false
	for index := 0; index < answerCount+authorityCount+additionalCount; index++ {
		record, recordErr := parseResourceRecord(wire, offset)
		if recordErr != nil {
			return responseMetadata{}, ErrInvalidDNSMessage
		}
		if index < answerCount+authorityCount && record.class != 1 {
			return responseMetadata{}, ErrInvalidDNSMessage
		}
		if index < answerCount && (!answerSeen || record.ttl < minAnswerTTL) {
			minAnswerTTL = record.ttl
			answerSeen = true
		}
		if index >= answerCount && index < answerCount+authorityCount && record.rrType == 6 {
			minimum, soaErr := parseSOAMinimum(wire, record.rdataStart, record.rdataEnd)
			if soaErr != nil {
				return responseMetadata{}, ErrInvalidDNSMessage
			}
			negativeTTL := record.ttl
			if minimum < negativeTTL {
				negativeTTL = minimum
			}
			if !negativeSOASeen || negativeTTL < minNegativeTTL {
				minNegativeTTL = negativeTTL
			}
			negativeSOASeen = true
		}
		offset = record.rdataEnd
	}
	if offset != len(wire) {
		return responseMetadata{}, ErrInvalidDNSMessage
	}
	rcode := flags & 0x000f
	truncated := flags&0x0200 != 0
	metadata := responseMetadata{
		truncated: truncated,
		rcode:     rcode,
	}
	switch {
	case rcode == 0 && answerCount > 0:
		if !answerSeen {
			return responseMetadata{}, ErrInvalidDNSMessage
		}
		metadata.ttl = minAnswerTTL
		metadata.cacheable = !truncated && minAnswerTTL > 0
	case (rcode == 0 && answerCount == 0) || rcode == 3:
		metadata.negative = true
		if negativeSOASeen {
			metadata.ttl = minNegativeTTL
			metadata.cacheable = !truncated && minNegativeTTL > 0
		} else {
			metadata.ttl = 0
			metadata.cacheable = false
		}
	case rcode == 1 || rcode == 2 || rcode == 4 || rcode == 5:
		// FORMERR, SERVFAIL, NOTIMP, REFUSED: pass through as valid RFC 8484 DNS responses without caching.
		metadata.ttl = 0
		metadata.cacheable = false
	default:
		return responseMetadata{}, ErrUpstreamFailed
	}
	return metadata, nil
}

type resourceRecord struct {
	rrType, class        uint16
	ttl                  uint32
	ttlOffset            int
	rdataStart, rdataEnd int
}

func parseResourceRecord(wire []byte, offset int) (resourceRecord, error) {
	next, err := skipDNSName(wire, offset)
	if err != nil || next+10 > len(wire) {
		return resourceRecord{}, ErrInvalidDNSMessage
	}
	rdataLength := int(binary.BigEndian.Uint16(wire[next+8 : next+10]))
	rdataStart, rdataEnd := next+10, next+10+rdataLength
	if rdataEnd > len(wire) {
		return resourceRecord{}, ErrInvalidDNSMessage
	}
	return resourceRecord{
		rrType:     binary.BigEndian.Uint16(wire[next : next+2]),
		class:      binary.BigEndian.Uint16(wire[next+2 : next+4]),
		ttl:        binary.BigEndian.Uint32(wire[next+4 : next+8]),
		ttlOffset:  next + 4,
		rdataStart: rdataStart,
		rdataEnd:   rdataEnd,
	}, nil
}

// clampDNSResponseTTLsInPlace only operates on a private copy of a validated response.
func clampDNSResponseTTLsInPlace(wire []byte, limit uint32) error {
	if len(wire) < 17 {
		return ErrInvalidDNSMessage
	}
	questionEnd, _, err := parseQuestionName(wire, 12)
	if err != nil || questionEnd+4 > len(wire) {
		return ErrInvalidDNSMessage
	}
	answerCount := int(binary.BigEndian.Uint16(wire[6:8]))
	authorityCount := int(binary.BigEndian.Uint16(wire[8:10]))
	additionalCount := int(binary.BigEndian.Uint16(wire[10:12]))
	offset := questionEnd + 4
	for index := 0; index < answerCount+authorityCount+additionalCount; index++ {
		record, recordErr := parseResourceRecord(wire, offset)
		if recordErr != nil {
			return recordErr
		}
		if record.rrType != 41 && record.ttl > limit {
			binary.BigEndian.PutUint32(wire[record.ttlOffset:record.ttlOffset+4], limit)
		}
		if index >= answerCount && index < answerCount+authorityCount && record.rrType == 6 {
			minimum, soaErr := parseSOAMinimum(wire, record.rdataStart, record.rdataEnd)
			if soaErr != nil {
				return soaErr
			}
			if minimum > limit {
				binary.BigEndian.PutUint32(wire[record.rdataEnd-4:record.rdataEnd], limit)
			}
		}
		offset = record.rdataEnd
	}
	if offset != len(wire) {
		return ErrInvalidDNSMessage
	}
	return nil
}

func parseSOAMinimum(wire []byte, start, end int) (uint32, error) {
	if start < 0 || end > len(wire) || start >= end {
		return 0, ErrInvalidDNSMessage
	}
	next, err := skipDNSName(wire, start)
	if err != nil || next > end {
		return 0, ErrInvalidDNSMessage
	}
	next, err = skipDNSName(wire, next)
	if err != nil || next+20 != end {
		return 0, ErrInvalidDNSMessage
	}
	return binary.BigEndian.Uint32(wire[end-4 : end]), nil
}

func skipDNSName(wire []byte, offset int) (int, error) {
	consumedEnd, expandedLength := -1, 0
	visited := make(map[int]struct{}, 4)
	for labels := 0; labels <= 127; labels++ {
		if offset < 12 || offset >= len(wire) {
			return 0, ErrInvalidDNSMessage
		}
		if _, exists := visited[offset]; exists {
			return 0, ErrInvalidDNSMessage
		}
		visited[offset] = struct{}{}
		length := int(wire[offset])
		if length&0xc0 == 0xc0 {
			if offset+1 >= len(wire) {
				return 0, ErrInvalidDNSMessage
			}
			pointer := int(binary.BigEndian.Uint16(wire[offset:offset+2]) & 0x3fff)
			if pointer < 12 || pointer >= offset {
				return 0, ErrInvalidDNSMessage
			}
			if consumedEnd < 0 {
				consumedEnd = offset + 2
			}
			offset = pointer
			continue
		}
		if length&0xc0 != 0 || length > 63 || offset+1+length > len(wire) {
			return 0, ErrInvalidDNSMessage
		}
		expandedLength += length + 1
		if expandedLength > 255 {
			return 0, ErrInvalidDNSMessage
		}
		offset++
		if length == 0 {
			if consumedEnd >= 0 {
				return consumedEnd, nil
			}
			return offset, nil
		}
		offset += length
	}
	return 0, ErrInvalidDNSMessage
}

func responseWithID(normalized []byte, id uint16) []byte {
	if len(normalized) < 2 {
		return nil
	}
	result := append([]byte(nil), normalized...)
	binary.BigEndian.PutUint16(result[:2], id)
	return result
}
