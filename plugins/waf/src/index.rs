//! Compact, `.bss`-friendly arenas, IPv4/IPv6 CIDR matcher, glob matcher,
//! and precompiled bucketed rule/exclusion indexes for 1,000+ WAF rules.
//!
//! All data structures use all-zero `const` defaults so static instances reside
//! in `.bss` (0 bytes in compiled `.wasm`) and require zero heap allocation.

use super::regex::{self, CharClass, Inst, RegexError};

pub const MAX_CUSTOM_RULES: usize = 1024;
pub const MAX_CONDITIONS: usize = 2048;
pub const MAX_EXCLUSIONS: usize = 1024;
pub const MAX_RATE_RULES: usize = 128;

pub const STRING_POOL_BYTES: usize = 524_288; // 512 KiB
pub const MAX_POOLED_REGEXES: usize = 512;
pub const REGEX_INST_POOL_CAP: usize = 32_768; // 128 KiB
pub const REGEX_CLASS_POOL_CAP: usize = 512; // 16 KiB
pub const MAX_CIDRS: usize = 128;

const HASH_BUCKETS: usize = 1024;
const HASH_MASK: usize = HASH_BUCKETS - 1;
const BITSET_WORDS: usize = MAX_CUSTOM_RULES / 64; // 16

/// Packed 4-byte slice handle into `StringPool` (20-bit offset up to 1 MiB, 12-bit length up to 4095B).
#[derive(Clone, Copy, Debug, Eq, PartialEq)]
pub struct Span(u32);

impl Span {
    pub const EMPTY: Self = Self(0);

    #[inline]
    pub const fn new(offset: usize, len: usize) -> Option<Self> {
        if len == 0 {
            return Some(Self::EMPTY);
        }
        if offset > 0xF_FFFF || len > 0xFFF {
            return None;
        }
        Some(Self(((offset as u32) << 12) | (len as u32)))
    }

    #[inline]
    pub const fn is_empty(self) -> bool {
        (self.0 & 0xFFF) == 0
    }

    #[inline]
    pub const fn offset(self) -> usize {
        (self.0 >> 12) as usize
    }

    #[inline]
    pub const fn len(self) -> usize {
        (self.0 & 0xFFF) as usize
    }
}

/// Fixed-capacity byte arena for rule IDs, patterns, paths, and metadata.
#[derive(Clone, Copy)]
pub struct StringPool {
    data: [u8; STRING_POOL_BYTES],
    used: u32,
}

impl StringPool {
    pub const EMPTY: Self = Self {
        data: [0; STRING_POOL_BYTES],
        used: 0,
    };

    pub fn reset(&mut self) {
        self.used = 0;
    }

    pub fn push(&mut self, bytes: &[u8]) -> Option<Span> {
        if bytes.is_empty() {
            return Some(Span::EMPTY);
        }
        let start = self.used as usize;
        let end = start.checked_add(bytes.len())?;
        if end > STRING_POOL_BYTES {
            return None;
        }
        let span = Span::new(start, bytes.len())?;
        let dst = self.data.get_mut(start..end)?;
        for (d, &s) in dst.iter_mut().zip(bytes.iter()) {
            *d = s;
        }
        self.used = end as u32;
        Some(span)
    }

    pub fn push_ascii_lowercase(&mut self, bytes: &[u8]) -> Option<Span> {
        if bytes.is_empty() {
            return Some(Span::EMPTY);
        }
        let start = self.used as usize;
        let end = start.checked_add(bytes.len())?;
        if end > STRING_POOL_BYTES {
            return None;
        }
        let span = Span::new(start, bytes.len())?;
        let dst = self.data.get_mut(start..end)?;
        for (d, &s) in dst.iter_mut().zip(bytes.iter()) {
            *d = s.to_ascii_lowercase();
        }
        self.used = end as u32;
        Some(span)
    }

    #[inline]
    pub fn get(&self, span: Span) -> &[u8] {
        if span.is_empty() {
            return &[];
        }
        let start = span.offset();
        let end = start + span.len();
        self.data.get(start..end).unwrap_or(&[])
    }
}

#[derive(Clone, Copy)]
pub struct RegexHeader {
    pub inst_start: u16,
    pub inst_len: u16,
    pub class_start: u16,
    pub class_len: u8,
    pub start_anchored: bool,
    pub empty_match_possible: bool,
    pub start_bytes: CharClass,
}

impl RegexHeader {
    pub const EMPTY: Self = Self {
        inst_start: 0,
        inst_len: 0,
        class_start: 0,
        class_len: 0,
        start_anchored: false,
        empty_match_possible: false,
        start_bytes: CharClass::EMPTY,
    };
}

#[derive(Clone, Copy, Debug, Eq, PartialEq)]
pub enum RegexPoolError {
    Compile(RegexError),
    PoolExhausted,
}

/// Compact contiguous storage for up to 512 compiled Thompson NFA custom regexes.
#[derive(Clone, Copy)]
pub struct RegexPool {
    headers: [RegexHeader; MAX_POOLED_REGEXES],
    header_count: u16,
    insts: [Inst; REGEX_INST_POOL_CAP],
    inst_used: u16,
    classes: [CharClass; REGEX_CLASS_POOL_CAP],
    class_used: u16,
}

impl RegexPool {
    pub const EMPTY: Self = Self {
        headers: [RegexHeader::EMPTY; MAX_POOLED_REGEXES],
        header_count: 0,
        insts: [Inst::ZERO; REGEX_INST_POOL_CAP],
        inst_used: 0,
        classes: [CharClass::EMPTY; REGEX_CLASS_POOL_CAP],
        class_used: 0,
    };

    pub fn reset(&mut self) {
        self.header_count = 0;
        self.inst_used = 0;
        self.class_used = 0;
    }

    pub fn compile_and_store(&mut self, pattern: &[u8]) -> Result<u16, RegexPoolError> {
        // Compile into bounded scratch buffers first so syntax/complexity errors are
        // distinguished accurately from pool capacity exhaustion.
        let mut tmp_insts = [Inst::ZERO; regex::MAX_REGEX_STATES];
        let mut tmp_classes = [CharClass::EMPTY; regex::MAX_REGEX_CLASSES];
        let (inst_len, class_len, start_anchored) =
            regex::compile_into(pattern, &mut tmp_insts, &mut tmp_classes)
                .map_err(RegexPoolError::Compile)?;

        let idx = self.header_count as usize;
        let inst_start = self.inst_used as usize;
        let inst_end = inst_start.saturating_add(inst_len as usize);
        let class_start = self.class_used as usize;
        let class_end = class_start.saturating_add(usize::from(class_len));

        if idx >= MAX_POOLED_REGEXES
            || inst_end > REGEX_INST_POOL_CAP
            || class_end > REGEX_CLASS_POOL_CAP
        {
            return Err(RegexPoolError::PoolExhausted);
        }

        if let (Some(dst), Some(src)) = (
            self.insts.get_mut(inst_start..inst_end),
            tmp_insts.get(..inst_len as usize),
        ) {
            for (d, &s) in dst.iter_mut().zip(src.iter()) {
                *d = s;
            }
        }
        if let (Some(dst), Some(src)) = (
            self.classes.get_mut(class_start..class_end),
            tmp_classes.get(..usize::from(class_len)),
        ) {
            for (d, &s) in dst.iter_mut().zip(src.iter()) {
                *d = s;
            }
        }
        let (start_bytes, empty_match_possible) = regex::compute_start_bytes(
            tmp_insts.get(..inst_len as usize).unwrap_or(&[]),
            tmp_classes.get(..usize::from(class_len)).unwrap_or(&[]),
        );
        if let Some(h) = self.headers.get_mut(idx) {
            *h = RegexHeader {
                inst_start: inst_start as u16,
                inst_len,
                class_start: class_start as u16,
                class_len,
                start_anchored,
                empty_match_possible,
                start_bytes,
            };
        }
        self.header_count += 1;
        self.inst_used = inst_end as u16;
        self.class_used = class_end as u16;
        Ok(idx as u16)
    }

    #[inline]
    #[allow(dead_code)]
    pub fn is_match(&self, idx: u16, haystack: &[u8]) -> bool {
        let Some(h) = self.headers.get(idx as usize) else {
            return false;
        };
        if idx >= self.header_count {
            return false;
        }
        let insts = self
            .insts
            .get(h.inst_start as usize..(h.inst_start + h.inst_len) as usize)
            .unwrap_or(&[]);
        let classes = self
            .classes
            .get(h.class_start as usize..(h.class_start + u16::from(h.class_len)) as usize)
            .unwrap_or(&[]);
        regex::eval_is_match_with_start(
            insts,
            classes,
            h.start_anchored,
            &h.start_bytes,
            h.empty_match_possible,
            haystack,
        )
    }

    #[inline]
    pub fn find_first(&self, idx: u16, haystack: &[u8]) -> Option<(usize, usize)> {
        if idx >= self.header_count {
            return None;
        }
        let h = self.headers.get(idx as usize)?;
        let insts = self
            .insts
            .get(h.inst_start as usize..(h.inst_start + h.inst_len) as usize)?;
        let classes = self
            .classes
            .get(h.class_start as usize..(h.class_start + u16::from(h.class_len)) as usize)?;
        regex::eval_find_first_with_start(
            insts,
            classes,
            h.start_anchored,
            &h.start_bytes,
            h.empty_match_possible,
            haystack,
            0,
        )
    }
}

/// Preparsed IPv4/IPv6 CIDR entry.
#[derive(Clone, Copy, Debug, Eq, PartialEq)]
pub struct CidrEntry {
    pub addr: [u8; 16],
    pub prefix_len: u8,
    pub is_v6: bool,
}

impl CidrEntry {
    pub const EMPTY: Self = Self {
        addr: [0; 16],
        prefix_len: 0,
        is_v6: false,
    };

    pub fn parse(raw: &[u8]) -> Option<Self> {
        let raw = trim_ascii(raw);
        if raw.is_empty() {
            return None;
        }
        let (addr_part, prefix_opt) = match raw.iter().position(|&b| b == b'/') {
            Some(pos) => (raw.get(..pos)?, raw.get(pos + 1..)),
            None => (raw, None),
        };
        if let Some(v4) = parse_ipv4(addr_part) {
            let prefix = match prefix_opt {
                Some(p) => {
                    let v = parse_u8_decimal(p)?;
                    if v > 32 {
                        return None;
                    }
                    v
                }
                None => 32,
            };
            let mut addr = [0_u8; 16];
            addr[0] = v4[0];
            addr[1] = v4[1];
            addr[2] = v4[2];
            addr[3] = v4[3];
            return Some(Self {
                addr,
                prefix_len: prefix,
                is_v6: false,
            });
        }
        if let Some(v6) = parse_ipv6(addr_part) {
            let prefix = match prefix_opt {
                Some(p) => {
                    let v = parse_u8_decimal(p)?;
                    if v > 128 {
                        return None;
                    }
                    v
                }
                None => 128,
            };
            return Some(Self {
                addr: v6,
                prefix_len: prefix,
                is_v6: true,
            });
        }
        None
    }

    pub fn matches_ip_bytes(&self, raw_ip: &[u8]) -> bool {
        let stripped = strip_ip_port(trim_ascii(raw_ip));
        if !self.is_v6 {
            let Some(ip4) = parse_ipv4(stripped) else {
                // Also support IPv4-mapped IPv6 `::ffff:a.b.c.d`.
                if let Some(ip6) = parse_ipv6(stripped) {
                    if ip6.get(..10) == Some(&[0; 10]) && ip6[10] == 0xff && ip6[11] == 0xff {
                        let mapped = [ip6[12], ip6[13], ip6[14], ip6[15]];
                        return match_v4(
                            u32::from_be_bytes([
                                self.addr[0],
                                self.addr[1],
                                self.addr[2],
                                self.addr[3],
                            ]),
                            u32::from_be_bytes(mapped),
                            self.prefix_len,
                        );
                    }
                }
                return false;
            };
            let net = u32::from_be_bytes([self.addr[0], self.addr[1], self.addr[2], self.addr[3]]);
            let candidate = u32::from_be_bytes(ip4);
            match_v4(net, candidate, self.prefix_len)
        } else {
            let Some(ip6) = parse_ipv6(stripped) else {
                return false;
            };
            let net = u128::from_be_bytes(self.addr);
            let candidate = u128::from_be_bytes(ip6);
            match_v6(net, candidate, self.prefix_len)
        }
    }
}

#[inline]
fn match_v4(net: u32, candidate: u32, prefix: u8) -> bool {
    if prefix == 0 {
        return true;
    }
    let mask = !0_u32 << (32 - prefix);
    (net & mask) == (candidate & mask)
}

#[inline]
fn match_v6(net: u128, candidate: u128, prefix: u8) -> bool {
    if prefix == 0 {
        return true;
    }
    let mask = !0_u128 << (128 - prefix);
    (net & mask) == (candidate & mask)
}

#[derive(Clone, Copy)]
pub struct CidrPool {
    entries: [CidrEntry; MAX_CIDRS],
    count: u16,
}

impl CidrPool {
    pub const EMPTY: Self = Self {
        entries: [CidrEntry::EMPTY; MAX_CIDRS],
        count: 0,
    };

    pub fn reset(&mut self) {
        self.count = 0;
    }

    pub fn parse_and_store(&mut self, raw: &[u8]) -> Option<u16> {
        let entry = CidrEntry::parse(raw)?;
        let idx = self.count as usize;
        *self.entries.get_mut(idx)? = entry;
        self.count += 1;
        Some(idx as u16)
    }

    #[inline]
    pub fn matches(&self, idx: u16, ip_raw: &[u8]) -> bool {
        if idx >= self.count {
            return false;
        }
        self.entries
            .get(idx as usize)
            .is_some_and(|entry| entry.matches_ip_bytes(ip_raw))
    }
}

/// 1024-bit fixed bitset for fast rule candidate filtering.
#[derive(Clone, Copy, Debug, Eq, PartialEq)]
pub struct CustomBitset {
    pub words: [u64; BITSET_WORDS],
}

impl CustomBitset {
    pub const EMPTY: Self = Self {
        words: [0; BITSET_WORDS],
    };

    #[inline]
    pub fn set(&mut self, bit: usize) {
        if let Some(w) = self.words.get_mut(bit >> 6) {
            *w |= 1_u64 << (bit & 63);
        }
    }

    #[inline]
    #[allow(dead_code)]
    pub fn clear(&mut self, bit: usize) {
        if let Some(w) = self.words.get_mut(bit >> 6) {
            *w &= !(1_u64 << (bit & 63));
        }
    }

    #[inline]
    pub const fn contains(&self, bit: usize) -> bool {
        if bit >= MAX_CUSTOM_RULES {
            return false;
        }
        ((self.words[bit >> 6] >> (bit & 63)) & 1) != 0
    }

    #[inline]
    pub fn and_with(&self, other: &Self) -> Self {
        let mut out = Self::EMPTY;
        let mut i = 0;
        while i < BITSET_WORDS {
            out.words[i] = self.words[i] & other.words[i];
            i += 1;
        }
        out
    }

    #[inline]
    pub fn is_empty(&self) -> bool {
        let mut acc = 0_u64;
        let mut i = 0;
        while i < BITSET_WORDS {
            acc |= self.words[i];
            i += 1;
        }
        acc == 0
    }
}

/// HTTP method bucket indices (0..8) for fast rule pre-filtering.
pub const METHOD_GET: usize = 0;
pub const METHOD_POST: usize = 1;
pub const METHOD_PUT: usize = 2;
pub const METHOD_PATCH: usize = 3;
pub const METHOD_DELETE: usize = 4;
pub const METHOD_HEAD: usize = 5;
pub const METHOD_OPTIONS: usize = 6;
pub const METHOD_OTHER: usize = 7;

pub const METHOD_MASK_ALL: u16 = 0x00FF;

#[inline]
pub fn method_bucket(method: &[u8]) -> usize {
    if method.is_empty() {
        return METHOD_GET;
    }
    if method.eq_ignore_ascii_case(b"GET") {
        METHOD_GET
    } else if method.eq_ignore_ascii_case(b"POST") {
        METHOD_POST
    } else if method.eq_ignore_ascii_case(b"PUT") {
        METHOD_PUT
    } else if method.eq_ignore_ascii_case(b"PATCH") {
        METHOD_PATCH
    } else if method.eq_ignore_ascii_case(b"DELETE") {
        METHOD_DELETE
    } else if method.eq_ignore_ascii_case(b"HEAD") {
        METHOD_HEAD
    } else if method.eq_ignore_ascii_case(b"OPTIONS") {
        METHOD_OPTIONS
    } else {
        METHOD_OTHER
    }
}

#[inline]
pub fn method_bit(method: &[u8]) -> u16 {
    if method.is_empty() || method == b"*" {
        METHOD_MASK_ALL
    } else {
        1_u16 << method_bucket(method)
    }
}

/// Precompiled bucketed index for up to 1,024 custom rules.
///
/// Every bitset is indexed by **priority rank** (`0..rule_count`), so iterating set bits
/// automatically yields candidate custom rules in exact priority order.
#[derive(Clone, Copy)]
pub struct CustomRuleIndex {
    /// Maps priority rank (`0..rule_count`) -> original custom rule slot index.
    pub rank_to_rule: [u16; MAX_CUSTOM_RULES],
    /// Enabled rules that are NOT exclusively indexed in `exact_path_heads`.
    pub general_rules: CustomBitset,
    /// Per-HTTP-method candidate bitsets (indexed by priority rank).
    pub method_buckets: [CustomBitset; 8],
    /// Enabled rules that inspect `Body`.
    pub body_rules: CustomBitset,
    /// Enabled `AllowSkip` rules.
    pub allow_skip_rules: CustomBitset,
    /// Intrusive hash table for exact-path rules: stores `rank + 1` (0 = empty).
    exact_path_heads: [u16; HASH_BUCKETS],
    exact_path_next: [u16; MAX_CUSTOM_RULES],
    pub enabled_count: u16,
}

impl CustomRuleIndex {
    pub const EMPTY: Self = Self {
        rank_to_rule: [0; MAX_CUSTOM_RULES],
        general_rules: CustomBitset::EMPTY,
        method_buckets: [CustomBitset::EMPTY; 8],
        body_rules: CustomBitset::EMPTY,
        allow_skip_rules: CustomBitset::EMPTY,
        exact_path_heads: [0; HASH_BUCKETS],
        exact_path_next: [0; MAX_CUSTOM_RULES],
        enabled_count: 0,
    };

    pub fn reset(&mut self) {
        self.general_rules = CustomBitset::EMPTY;
        self.method_buckets = [CustomBitset::EMPTY; 8];
        self.body_rules = CustomBitset::EMPTY;
        self.allow_skip_rules = CustomBitset::EMPTY;
        self.exact_path_heads = [0; HASH_BUCKETS];
        self.exact_path_next = [0; MAX_CUSTOM_RULES];
        self.enabled_count = 0;
    }

    pub fn insert_exact_path(&mut self, rank: usize, exact_path: &[u8]) {
        let bucket = (fnv1a_lower(exact_path) as usize) & HASH_MASK;
        if let (Some(next_slot), Some(head_slot)) = (
            self.exact_path_next.get_mut(rank),
            self.exact_path_heads.get_mut(bucket),
        ) {
            *next_slot = *head_slot;
            *head_slot = (rank + 1) as u16;
        }
    }

    /// Build the candidate bitset for a request with given HTTP method and raw/canonical paths.
    pub fn candidates_for_request(
        &self,
        method: &[u8],
        raw_path: &[u8],
        canon_path: &[u8],
    ) -> CustomBitset {
        let mb = method_bucket(method);
        let Some(method_set) = self.method_buckets.get(mb) else {
            return CustomBitset::EMPTY;
        };
        let mut candidates = self.general_rules.and_with(method_set);

        self.add_exact_path_candidates(raw_path, method_set, &mut candidates);
        if canon_path != raw_path {
            self.add_exact_path_candidates(canon_path, method_set, &mut candidates);
        }
        candidates
    }

    #[inline]
    fn add_exact_path_candidates(
        &self,
        path: &[u8],
        method_set: &CustomBitset,
        out: &mut CustomBitset,
    ) {
        if path.is_empty() {
            return;
        }
        let bucket = (fnv1a_lower(path) as usize) & HASH_MASK;
        let mut head = self.exact_path_heads.get(bucket).copied().unwrap_or(0);
        while head != 0 {
            let rank = (head - 1) as usize;
            if method_set.contains(rank) {
                out.set(rank);
            }
            head = self.exact_path_next.get(rank).copied().unwrap_or(0);
        }
    }
}

/// Precompiled O(1) hash-bucketed index for up to 1,024 exclusions.
#[derive(Clone, Copy)]
pub struct ExclusionIndex {
    /// Intrusive hash chain by `rule_id`: stores `excl_idx + 1` (0 = empty).
    rule_heads: [u16; HASH_BUCKETS],
    rule_next: [u16; MAX_EXCLUSIONS],
    /// Compact list of enabled exclusions targeting a rule group or all rules (`*`).
    pub group_or_all: [u16; MAX_EXCLUSIONS],
    pub group_or_all_count: u16,
}

impl ExclusionIndex {
    pub const EMPTY: Self = Self {
        rule_heads: [0; HASH_BUCKETS],
        rule_next: [0; MAX_EXCLUSIONS],
        group_or_all: [0; MAX_EXCLUSIONS],
        group_or_all_count: 0,
    };

    pub fn reset(&mut self) {
        self.rule_heads = [0; HASH_BUCKETS];
        self.rule_next = [0; MAX_EXCLUSIONS];
        self.group_or_all_count = 0;
    }

    pub fn insert_rule_id(&mut self, excl_idx: usize, rule_id: &[u8]) {
        let bucket = (fnv1a_lower(rule_id) as usize) & HASH_MASK;
        if let (Some(next_slot), Some(head_slot)) = (
            self.rule_next.get_mut(excl_idx),
            self.rule_heads.get_mut(bucket),
        ) {
            *next_slot = *head_slot;
            *head_slot = (excl_idx + 1) as u16;
        }
    }

    pub fn insert_group_or_all(&mut self, excl_idx: usize) {
        let pos = self.group_or_all_count as usize;
        if let Some(slot) = self.group_or_all.get_mut(pos) {
            *slot = excl_idx as u16;
            self.group_or_all_count += 1;
        }
    }

    #[inline]
    pub fn head_for_rule(&self, rule_id: &[u8]) -> u16 {
        let bucket = (fnv1a_lower(rule_id) as usize) & HASH_MASK;
        self.rule_heads.get(bucket).copied().unwrap_or(0)
    }

    #[inline]
    pub fn next_for_rule(&self, excl_idx: usize) -> u16 {
        self.rule_next.get(excl_idx).copied().unwrap_or(0)
    }

    #[inline]
    pub fn group_or_all_slice(&self) -> &[u16] {
        self.group_or_all
            .get(..self.group_or_all_count as usize)
            .unwrap_or(&[])
    }
}

/// Linear-time, iterative, ASCII case-insensitive glob matcher supporting `*` and `?`.
pub fn glob_match(pattern: &[u8], text: &[u8]) -> bool {
    let mut p = 0_usize;
    let mut t = 0_usize;
    let mut star_p: Option<usize> = None;
    let mut star_t = 0_usize;

    while let Some(&tb) = text.get(t) {
        if pattern.get(p) == Some(&b'*') {
            star_p = Some(p);
            star_t = t;
            p += 1;
        } else if let Some(&pb) = pattern.get(p) {
            if pb == b'?' || pb.to_ascii_lowercase() == tb.to_ascii_lowercase() {
                p += 1;
                t += 1;
            } else if let Some(sp) = star_p {
                p = sp + 1;
                star_t += 1;
                t = star_t;
            } else {
                return false;
            }
        } else if let Some(sp) = star_p {
            p = sp + 1;
            star_t += 1;
            t = star_t;
        } else {
            return false;
        }
    }
    while pattern.get(p) == Some(&b'*') {
        p += 1;
    }
    p == pattern.len()
}

/// Fast ASCII-lowercased FNV-1a 32-bit hash for bucket lookup.
#[inline]
pub fn fnv1a_lower(bytes: &[u8]) -> u32 {
    let mut hash = 0x811c_9dc5_u32;
    for &b in bytes {
        hash ^= u32::from(b.to_ascii_lowercase());
        hash = hash.wrapping_mul(0x0100_0193);
    }
    hash
}

fn trim_ascii(bytes: &[u8]) -> &[u8] {
    let mut start = 0;
    let mut end = bytes.len();
    while start < end && bytes.get(start).is_some_and(u8::is_ascii_whitespace) {
        start += 1;
    }
    while end > start && bytes.get(end - 1).is_some_and(u8::is_ascii_whitespace) {
        end -= 1;
    }
    bytes.get(start..end).unwrap_or(&[])
}

fn strip_ip_port(raw: &[u8]) -> &[u8] {
    if raw.starts_with(b"[") {
        if let Some(close) = raw.iter().position(|&b| b == b']') {
            return raw.get(1..close).unwrap_or(raw);
        }
    }
    let mut colon_count = 0;
    let mut last_colon = 0;
    for (idx, &b) in raw.iter().enumerate() {
        if b == b':' {
            colon_count += 1;
            last_colon = idx;
        }
    }
    if colon_count == 1 {
        raw.get(..last_colon).unwrap_or(raw)
    } else {
        raw
    }
}

fn parse_u8_decimal(bytes: &[u8]) -> Option<u8> {
    if bytes.is_empty() || bytes.len() > 3 {
        return None;
    }
    let mut val = 0_u16;
    for &b in bytes {
        if !b.is_ascii_digit() {
            return None;
        }
        val = val * 10 + u16::from(b - b'0');
    }
    if val > 255 { None } else { Some(val as u8) }
}

pub fn parse_ipv4(bytes: &[u8]) -> Option<[u8; 4]> {
    let mut octets = [0_u8; 4];
    let mut idx = 0_usize;
    let mut start = 0_usize;
    for pos in 0..=bytes.len() {
        if pos == bytes.len() || bytes.get(pos) == Some(&b'.') {
            let slot = octets.get_mut(idx)?;
            let part = bytes.get(start..pos)?;
            if part.is_empty() || (part.len() > 1 && part.first() == Some(&b'0')) {
                return None;
            }
            *slot = parse_u8_decimal(part)?;
            idx += 1;
            start = pos + 1;
        }
    }
    if idx == 4 { Some(octets) } else { None }
}

pub fn parse_ipv6(bytes: &[u8]) -> Option<[u8; 16]> {
    if bytes.len() < 2 || !bytes.contains(&b':') {
        return None;
    }
    let mut groups = [0_u16; 8];
    let mut head_count = 0_usize;
    let mut tail_groups = [0_u16; 8];
    let mut tail_count = 0_usize;
    let mut saw_double = false;
    let mut i = 0_usize;

    if bytes.starts_with(b"::") {
        saw_double = true;
        i = 2;
        if i == bytes.len() {
            return Some([0_u8; 16]);
        }
    } else if bytes.first() == Some(&b':') {
        return None;
    }

    while i < bytes.len() {
        let seg_start = i;
        while i < bytes.len() && bytes.get(i) != Some(&b':') {
            i += 1;
        }
        let seg = bytes.get(seg_start..i)?;
        if seg.is_empty() {
            return None;
        }
        if seg.contains(&b'.') {
            if i != bytes.len() {
                return None;
            }
            let v4 = parse_ipv4(seg)?;
            let hi = u16::from_be_bytes([v4[0], v4[1]]);
            let lo = u16::from_be_bytes([v4[2], v4[3]]);
            if saw_double {
                *tail_groups.get_mut(tail_count)? = hi;
                *tail_groups.get_mut(tail_count + 1)? = lo;
                tail_count += 2;
            } else {
                *groups.get_mut(head_count)? = hi;
                *groups.get_mut(head_count + 1)? = lo;
                head_count += 2;
            }
            break;
        }
        let val = parse_hex_u16(seg)?;
        if saw_double {
            *tail_groups.get_mut(tail_count)? = val;
            tail_count += 1;
        } else {
            *groups.get_mut(head_count)? = val;
            head_count += 1;
        }

        if i == bytes.len() {
            break;
        }
        i += 1;
        if i == bytes.len() {
            return None;
        }
        if bytes.get(i) == Some(&b':') {
            if saw_double {
                return None;
            }
            saw_double = true;
            i += 1;
            if i == bytes.len() {
                break;
            }
        }
    }

    if saw_double {
        if head_count + tail_count >= 8 {
            return None;
        }
        let tail_start = 8 - tail_count;
        for k in 0..tail_count {
            if let (Some(dst), Some(&src)) = (groups.get_mut(tail_start + k), tail_groups.get(k)) {
                *dst = src;
            }
        }
    } else if head_count != 8 {
        return None;
    }

    let mut out = [0_u8; 16];
    for (idx, &g) in groups.iter().enumerate() {
        let be = g.to_be_bytes();
        if let Some(d0) = out.get_mut(idx * 2) {
            *d0 = be[0];
        }
        if let Some(d1) = out.get_mut(idx * 2 + 1) {
            *d1 = be[1];
        }
    }
    Some(out)
}

fn parse_hex_u16(seg: &[u8]) -> Option<u16> {
    if seg.is_empty() || seg.len() > 4 {
        return None;
    }
    let mut val = 0_u16;
    for &b in seg {
        let nibble = match b {
            b'0'..=b'9' => b - b'0',
            b'a'..=b'f' => b - b'a' + 10,
            b'A'..=b'F' => b - b'A' + 10,
            _ => return None,
        };
        val = (val << 4) | u16::from(nibble);
    }
    Some(val)
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn cidr_v4_and_v6_matching() {
        let v4 = CidrEntry::parse(b"192.168.0.0/16").unwrap();
        assert!(v4.matches_ip_bytes(b"192.168.1.42"));
        assert!(v4.matches_ip_bytes(b"192.168.255.1:8080"));
        assert!(v4.matches_ip_bytes(b"::ffff:192.168.1.1"));
        assert!(!v4.matches_ip_bytes(b"192.169.0.1"));

        let v6 = CidrEntry::parse(b"2001:db8::/32").unwrap();
        assert!(v6.matches_ip_bytes(b"2001:db8:1::42"));
        assert!(v6.matches_ip_bytes(b"[2001:db8::1]:443"));
        assert!(!v6.matches_ip_bytes(b"2001:db9::1"));

        assert!(CidrEntry::parse(b"10.0.0.1/33").is_none());
        assert!(CidrEntry::parse(b"not-an-ip").is_none());
    }

    #[test]
    fn glob_matching_is_case_insensitive_and_linear() {
        assert!(glob_match(b"/api/*/items/?", b"/API/v1/Items/7"));
        assert!(!glob_match(b"/api/*/items/?", b"/api/v1/items/77"));
        assert!(glob_match(b"a*b*c", b"axxxbyyyc"));
    }

    #[test]
    fn custom_and_exclusion_indexes_route_buckets() {
        let mut cidx = CustomRuleIndex::EMPTY;
        cidx.rank_to_rule[0] = 0;
        cidx.method_buckets[METHOD_POST].set(0);
        cidx.insert_exact_path(0, b"/api/login");

        let get_cand = cidx.candidates_for_request(b"GET", b"/api/login", b"/api/login");
        assert!(get_cand.is_empty());

        let post_wrong = cidx.candidates_for_request(b"POST", b"/api/other", b"/api/other");
        assert!(post_wrong.is_empty());

        let post_hit = cidx.candidates_for_request(b"POST", b"/api/login", b"/api/login");
        assert!(post_hit.contains(0));

        let mut eidx = ExclusionIndex::EMPTY;
        eidx.insert_rule_id(3, b"managed-sqli-union");
        assert_eq!(eidx.head_for_rule(b"managed-sqli-union"), 4);
        assert_eq!(eidx.head_for_rule(b"managed-xss-script"), 0);
    }
}
