package doh

import (
	"encoding/binary"
	"net"
	"sort"
	"strings"
)

const (
	defaultStaticRuleTTL uint32 = 60
	maxRewriteChainDepth        = 8
)

type staticHostEntry struct {
	ipv4 [][4]byte
	ipv6 [][16]byte
}

type wildcardHostRule struct {
	suffix string
	entry  staticHostEntry
}

type wildcardRewriteRule struct {
	suffix string
	target string
}

type staticRuleEngine struct {
	blockMode        string
	blockExact       map[string]struct{}
	blockWildcards   []string
	hostsExact       map[string]staticHostEntry
	hostsWildcards   []wildcardHostRule
	rewriteExact     map[string]string
	rewriteWildcards []wildcardRewriteRule
}

func compileStaticRules(hosts map[string][]string, rewrites map[string]string, blockDomains []string, blockMode string) (*staticRuleEngine, error) {
	if len(hosts) == 0 && len(rewrites) == 0 && len(blockDomains) == 0 {
		return nil, nil
	}
	if len(hosts) > MaxRuleEntries || len(rewrites) > MaxRuleEntries || len(blockDomains) > MaxRuleEntries {
		return nil, ErrInvalidRequest
	}
	if blockMode == "" {
		blockMode = BlockModeNXDomain
	}
	if blockMode != BlockModeNXDomain && blockMode != BlockModeZeroIP {
		return nil, ErrInvalidRequest
	}
	engine := &staticRuleEngine{
		blockMode:    blockMode,
		blockExact:   make(map[string]struct{}),
		hostsExact:   make(map[string]staticHostEntry),
		rewriteExact: make(map[string]string),
	}

	seenBlockWild := make(map[string]struct{})
	for _, rawPattern := range blockDomains {
		domain, wildcard, ok := parseRulePattern(rawPattern)
		if !ok {
			return nil, ErrInvalidRequest
		}
		if wildcard {
			if _, exists := seenBlockWild[domain]; !exists {
				seenBlockWild[domain] = struct{}{}
				engine.blockWildcards = append(engine.blockWildcards, domain)
			}
		} else {
			engine.blockExact[domain] = struct{}{}
		}
	}
	sort.Slice(engine.blockWildcards, func(i, j int) bool {
		if len(engine.blockWildcards[i]) != len(engine.blockWildcards[j]) {
			return len(engine.blockWildcards[i]) > len(engine.blockWildcards[j])
		}
		return engine.blockWildcards[i] < engine.blockWildcards[j]
	})

	hostWildMap := make(map[string]staticHostEntry)
	for rawPattern, rawIPs := range hosts {
		domain, wildcard, ok := parseRulePattern(rawPattern)
		if !ok || len(rawIPs) == 0 || len(rawIPs) > MaxHostIPs {
			return nil, ErrInvalidRequest
		}
		var entry staticHostEntry
		for _, rawIP := range rawIPs {
			if len(rawIP) == 0 || len(rawIP) > 64 {
				return nil, ErrInvalidRequest
			}
			ip := net.ParseIP(strings.TrimSpace(rawIP))
			if ip == nil {
				return nil, ErrInvalidRequest
			}
			if v4 := ip.To4(); v4 != nil {
				var addr [4]byte
				copy(addr[:], v4)
				entry.ipv4 = append(entry.ipv4, addr)
			} else if v6 := ip.To16(); v6 != nil {
				var addr [16]byte
				copy(addr[:], v6)
				entry.ipv6 = append(entry.ipv6, addr)
			} else {
				return nil, ErrInvalidRequest
			}
		}
		if wildcard {
			hostWildMap[domain] = entry
		} else {
			engine.hostsExact[domain] = entry
		}
	}
	for suffix, entry := range hostWildMap {
		engine.hostsWildcards = append(engine.hostsWildcards, wildcardHostRule{suffix: suffix, entry: entry})
	}
	sort.Slice(engine.hostsWildcards, func(i, j int) bool {
		if len(engine.hostsWildcards[i].suffix) != len(engine.hostsWildcards[j].suffix) {
			return len(engine.hostsWildcards[i].suffix) > len(engine.hostsWildcards[j].suffix)
		}
		return engine.hostsWildcards[i].suffix < engine.hostsWildcards[j].suffix
	})

	rewriteWildMap := make(map[string]string)
	for rawPattern, rawTarget := range rewrites {
		domain, wildcard, ok := parseRulePattern(rawPattern)
		if !ok {
			return nil, ErrInvalidRequest
		}
		target := normalizeDomain(rawTarget)
		if !isRuleDomain(target) {
			return nil, ErrInvalidRequest
		}
		if wildcard {
			rewriteWildMap[domain] = target
		} else {
			engine.rewriteExact[domain] = target
		}
	}
	for suffix, target := range rewriteWildMap {
		engine.rewriteWildcards = append(engine.rewriteWildcards, wildcardRewriteRule{suffix: suffix, target: target})
	}
	sort.Slice(engine.rewriteWildcards, func(i, j int) bool {
		if len(engine.rewriteWildcards[i].suffix) != len(engine.rewriteWildcards[j].suffix) {
			return len(engine.rewriteWildcards[i].suffix) > len(engine.rewriteWildcards[j].suffix)
		}
		return engine.rewriteWildcards[i].suffix < engine.rewriteWildcards[j].suffix
	})

	if err := engine.validateRewriteCycles(); err != nil {
		return nil, err
	}
	return engine, nil
}

func (engine *staticRuleEngine) validateRewriteCycles() error {
	checkStart := func(start string) error {
		visited := map[string]struct{}{start: {}}
		current := start
		for depth := 0; depth < maxRewriteChainDepth; depth++ {
			next, ok := engine.matchRewrite(current)
			if !ok {
				return nil
			}
			if _, seen := visited[next]; seen {
				return ErrInvalidRequest
			}
			visited[next] = struct{}{}
			current = next
		}
		if _, ok := engine.matchRewrite(current); ok {
			return ErrInvalidRequest
		}
		return nil
	}
	for domain := range engine.rewriteExact {
		if err := checkStart(domain); err != nil {
			return err
		}
	}
	for _, rule := range engine.rewriteWildcards {
		if err := checkStart("_sample." + rule.suffix); err != nil {
			return err
		}
	}
	return nil
}

func parseRulePattern(raw string) (domain string, wildcard bool, ok bool) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", false, false
	}
	if strings.HasPrefix(trimmed, "*.") {
		wildcard = true
		trimmed = strings.TrimPrefix(trimmed, "*.")
	}
	domain = normalizeDomain(trimmed)
	if !isRuleDomain(domain) {
		return "", false, false
	}
	return domain, wildcard, true
}

func isRuleDomain(host string) bool {
	if host == "" || len(host) > MaxUpstreamDomainBytes || strings.Contains(host, " ") {
		return false
	}
	for _, label := range strings.Split(host, ".") {
		if label == "" || len(label) > 63 {
			return false
		}
		for i := 0; i < len(label); i++ {
			c := label[i]
			if c >= 'A' && c <= 'Z' {
				c += 'a' - 'A'
			}
			if c != '-' && c != '_' && (c < '0' || c > '9') && (c < 'a' || c > 'z') {
				return false
			}
		}
	}
	return true
}

func (engine *staticRuleEngine) isBlocked(qname string) bool {
	if _, ok := engine.blockExact[qname]; ok {
		return true
	}
	for _, suffix := range engine.blockWildcards {
		if strings.HasSuffix(qname, "."+suffix) {
			return true
		}
	}
	return false
}

func (engine *staticRuleEngine) matchHost(qname string) (staticHostEntry, bool) {
	if entry, ok := engine.hostsExact[qname]; ok {
		return entry, true
	}
	for _, rule := range engine.hostsWildcards {
		if strings.HasSuffix(qname, "."+rule.suffix) {
			return rule.entry, true
		}
	}
	return staticHostEntry{}, false
}

func (engine *staticRuleEngine) matchRewrite(qname string) (string, bool) {
	if target, ok := engine.rewriteExact[qname]; ok {
		return target, true
	}
	for _, rule := range engine.rewriteWildcards {
		if strings.HasSuffix(qname, "."+rule.suffix) {
			return rule.target, true
		}
	}
	return "", false
}

func clampStaticTTL(minTTL, maxTTL uint32) uint32 {
	ttl := defaultStaticRuleTTL
	if minTTL > 0 && ttl < minTTL {
		ttl = minTTL
	}
	if maxTTL > 0 && ttl > maxTTL {
		ttl = maxTTL
	}
	if maxTTL == 0 {
		return 0
	}
	return ttl
}

func (engine *staticRuleEngine) Evaluate(query parsedQuery, minTTL, maxTTL uint32) ([]byte, uint32, bool) {
	if engine == nil {
		return nil, 0, false
	}
	qname := normalizeDomain(questionName(query.question))
	if qname == "" {
		return nil, 0, false
	}
	qtype := binary.BigEndian.Uint16(query.question[len(query.question)-4 : len(query.question)-2])
	ttl := clampStaticTTL(minTTL, maxTTL)

	if engine.isBlocked(qname) {
		if engine.blockMode == BlockModeZeroIP {
			switch qtype {
			case 1: // A
				return buildStaticIPResponse(query, ttl, [][4]byte{{0, 0, 0, 0}}, nil), ttl, true
			case 28: // AAAA
				return buildStaticIPResponse(query, ttl, nil, [][16]byte{{}}), ttl, true
			default:
				return buildStaticNegativeResponse(query, 0, ttl), ttl, true
			}
		}
		return buildStaticNegativeResponse(query, 3, ttl), ttl, true
	}

	if host, ok := engine.matchHost(qname); ok {
		switch qtype {
		case 1: // A
			if len(host.ipv4) > 0 {
				return buildStaticIPResponse(query, ttl, host.ipv4, nil), ttl, true
			}
			return buildStaticNegativeResponse(query, 0, ttl), ttl, true
		case 28: // AAAA
			if len(host.ipv6) > 0 {
				return buildStaticIPResponse(query, ttl, nil, host.ipv6), ttl, true
			}
			return buildStaticNegativeResponse(query, 0, ttl), ttl, true
		default:
			return buildStaticNegativeResponse(query, 0, ttl), ttl, true
		}
	}

	if target, ok := engine.matchRewrite(qname); ok {
		var cnameChain [][2]string
		current := qname
		next := target
		visited := map[string]struct{}{current: {}}
		for depth := 0; depth < maxRewriteChainDepth; depth++ {
			cnameChain = append(cnameChain, [2]string{current, next})
			if _, seen := visited[next]; seen {
				break
			}
			visited[next] = struct{}{}
			current = next
			further, hasMore := engine.matchRewrite(current)
			if !hasMore {
				break
			}
			next = further
		}
		var finalV4 [][4]byte
		var finalV6 [][16]byte
		if qtype == 1 || qtype == 28 {
			if host, ok := engine.matchHost(current); ok {
				if qtype == 1 {
					finalV4 = host.ipv4
				} else {
					finalV6 = host.ipv6
				}
			}
		}
		return buildStaticRewriteResponse(query, ttl, cnameChain, current, finalV4, finalV6), ttl, true
	}

	return nil, 0, false
}

func buildStaticHeader(query parsedQuery, rcode uint16, anCount, nsCount uint16) []byte {
	queryFlags := binary.BigEndian.Uint16(query.wire[2:4])
	rd := queryFlags & 0x0100
	flags := uint16(0x8080) | rd | (rcode & 0x000f)
	out := make([]byte, 12, 12+len(query.question)+128)
	binary.BigEndian.PutUint16(out[0:2], query.id)
	binary.BigEndian.PutUint16(out[2:4], flags)
	binary.BigEndian.PutUint16(out[4:6], 1)
	binary.BigEndian.PutUint16(out[6:8], anCount)
	binary.BigEndian.PutUint16(out[8:10], nsCount)
	binary.BigEndian.PutUint16(out[10:12], 0)
	out = append(out, query.question...)
	return out
}

func encodeDNSName(domain string) []byte {
	domain = normalizeDomain(domain)
	if domain == "" {
		return []byte{0}
	}
	out := make([]byte, 0, len(domain)+2)
	for _, label := range strings.Split(domain, ".") {
		out = append(out, byte(len(label)))
		out = append(out, label...)
	}
	return append(out, 0)
}

func appendRR(dst []byte, owner []byte, rrType uint16, ttl uint32, rdata []byte) []byte {
	dst = append(dst, owner...)
	dst = binary.BigEndian.AppendUint16(dst, rrType)
	dst = binary.BigEndian.AppendUint16(dst, 1) // IN
	dst = binary.BigEndian.AppendUint32(dst, ttl)
	dst = binary.BigEndian.AppendUint16(dst, uint16(len(rdata)))
	return append(dst, rdata...)
}

func buildStaticIPResponse(query parsedQuery, ttl uint32, v4 [][4]byte, v6 [][16]byte) []byte {
	count := uint16(len(v4) + len(v6))
	out := buildStaticHeader(query, 0, count, 0)
	owner := []byte{0xc0, 0x0c}
	for _, ip := range v4 {
		out = appendRR(out, owner, 1, ttl, ip[:])
	}
	for _, ip := range v6 {
		out = appendRR(out, owner, 28, ttl, ip[:])
	}
	return out
}

func buildStaticNegativeResponse(query parsedQuery, rcode uint16, ttl uint32) []byte {
	out := buildStaticHeader(query, rcode, 0, 1)
	// Synthetic SOA in Authority so negative caching stays RFC 2308 compliant.
	soaRdata := make([]byte, 0, 32)
	soaRdata = append(soaRdata, encodeDNSName("ns.local")...)
	soaRdata = append(soaRdata, encodeDNSName("hostmaster.local")...)
	soaRdata = binary.BigEndian.AppendUint32(soaRdata, 1)    // serial
	soaRdata = binary.BigEndian.AppendUint32(soaRdata, 3600) // refresh
	soaRdata = binary.BigEndian.AppendUint32(soaRdata, 600)  // retry
	soaRdata = binary.BigEndian.AppendUint32(soaRdata, 86400)
	soaRdata = binary.BigEndian.AppendUint32(soaRdata, ttl) // minimum
	out = appendRR(out, []byte{0xc0, 0x0c}, 6, ttl, soaRdata)
	return out
}

func buildStaticRewriteResponse(query parsedQuery, ttl uint32, cnames [][2]string, finalOwner string, v4 [][4]byte, v6 [][16]byte) []byte {
	count := uint16(len(cnames) + len(v4) + len(v6))
	out := buildStaticHeader(query, 0, count, 0)
	for i, pair := range cnames {
		var owner []byte
		if i == 0 {
			owner = []byte{0xc0, 0x0c}
		} else {
			owner = encodeDNSName(pair[0])
		}
		targetWire := encodeDNSName(pair[1])
		out = appendRR(out, owner, 5, ttl, targetWire)
	}
	finalWire := encodeDNSName(finalOwner)
	for _, ip := range v4 {
		out = appendRR(out, finalWire, 1, ttl, ip[:])
	}
	for _, ip := range v6 {
		out = appendRR(out, finalWire, 28, ttl, ip[:])
	}
	return out
}
