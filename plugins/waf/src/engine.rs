use nre_policy_guest::PolicyAction;

pub const MAX_CUSTOM_RULES: usize = 16;
pub const MAX_EXCLUSIONS: usize = 16;

#[derive(Clone, Copy, Debug, Eq, PartialEq)]
#[repr(u8)]
pub enum WafMode {
    Observe = 0,
    Deny = 1,
}

#[derive(Clone, Copy, Debug, Eq, PartialEq)]
#[repr(u8)]
pub enum Target {
    Path = 0,
    Query = 1,
    Headers = 2,
    Body = 3,
}

#[derive(Clone, Copy, Debug)]
pub struct CustomRule<'a> {
    pub id: &'a str,
    pub target: Target,
    pub needle: &'a [u8],
}

#[derive(Clone, Copy, Debug)]
pub struct Exclusion<'a> {
    pub rule_id: &'a str,
    pub path_prefix: &'a [u8],
}

#[derive(Clone, Copy, Debug)]
pub struct WafConfig<'a> {
    pub mode: WafMode,
    pub custom_rules: &'a [CustomRule<'a>],
    pub exclusions: &'a [Exclusion<'a>],
}

#[derive(Clone, Copy, Debug, Eq, PartialEq)]
pub enum ConfigError {
    TooManyRules,
    TooManyExclusions,
    InvalidRuleId,
    InvalidNeedle,
    InvalidPathPrefix,
    DuplicateRuleId,
    UnknownExcludedRule,
}

#[derive(Clone, Copy, Debug)]
struct FixedBytes<const N: usize> {
    bytes: [u8; N],
    len: u8,
}

impl<const N: usize> FixedBytes<N> {
    const EMPTY: Self = Self {
        bytes: [0; N],
        len: 0,
    };

    fn new(value: &[u8]) -> Option<Self> {
        if value.is_empty() || value.len() > N {
            return None;
        }
        let mut fixed = Self::EMPTY;
        copy_bounded(&mut fixed.bytes, value)?;
        fixed.len = value.len() as u8;
        Some(fixed)
    }

    fn new_ascii_lowercase(value: &[u8]) -> Option<Self> {
        if value.is_empty() || value.len() > N {
            return None;
        }
        let mut fixed = Self::EMPTY;
        for (dst, &src) in fixed.bytes.iter_mut().zip(value.iter()) {
            *dst = src.to_ascii_lowercase();
        }
        fixed.len = value.len() as u8;
        Some(fixed)
    }

    #[inline]
    fn as_slice(&self) -> &[u8] {
        self.bytes.get(..self.len as usize).unwrap_or(&[])
    }
}

#[derive(Clone, Copy)]
struct PreparedRule {
    id: FixedBytes<32>,
    target: Target,
    needle: FixedBytes<64>,
    mask_lo: u64,
    mask_hi: u64,
}

impl PreparedRule {
    const EMPTY: Self = Self {
        id: FixedBytes::EMPTY,
        target: Target::Path,
        needle: FixedBytes::EMPTY,
        mask_lo: 0,
        mask_hi: 0,
    };
}

#[derive(Clone, Copy)]
struct PreparedExclusion {
    rule_id: FixedBytes<32>,
    path_prefix: FixedBytes<96>,
}

impl PreparedExclusion {
    const EMPTY: Self = Self {
        rule_id: FixedBytes::EMPTY,
        path_prefix: FixedBytes::EMPTY,
    };
}

#[derive(Clone, Copy)]
pub struct PreparedConfig {
    mode: WafMode,
    custom_count: u8,
    exclusion_count: u8,
    has_non_body_custom: bool,
    has_body_custom: bool,
    custom: [PreparedRule; MAX_CUSTOM_RULES],
    exclusions: [PreparedExclusion; MAX_EXCLUSIONS],
}

impl PreparedConfig {
    pub const fn managed_only(mode: WafMode) -> Self {
        Self {
            mode,
            custom_count: 0,
            exclusion_count: 0,
            has_non_body_custom: false,
            has_body_custom: false,
            custom: [PreparedRule::EMPTY; MAX_CUSTOM_RULES],
            exclusions: [PreparedExclusion::EMPTY; MAX_EXCLUSIONS],
        }
    }

    pub const fn with_mode(self, mode: WafMode) -> Self {
        Self {
            mode,
            custom_count: self.custom_count,
            exclusion_count: self.exclusion_count,
            has_non_body_custom: self.has_non_body_custom,
            has_body_custom: self.has_body_custom,
            custom: self.custom,
            exclusions: self.exclusions,
        }
    }

    #[inline]
    pub const fn mode(&self) -> WafMode {
        self.mode
    }

    #[inline]
    pub const fn has_exclusions(&self) -> bool {
        self.exclusion_count != 0
    }
}

pub fn prepare_config(config: WafConfig<'_>) -> Result<PreparedConfig, ConfigError> {
    if config.custom_rules.len() > MAX_CUSTOM_RULES {
        return Err(ConfigError::TooManyRules);
    }
    if config.exclusions.len() > MAX_EXCLUSIONS {
        return Err(ConfigError::TooManyExclusions);
    }
    let mut prepared = PreparedConfig::managed_only(config.mode);
    for (index, rule) in config.custom_rules.iter().enumerate() {
        if !valid_id(rule.id.as_bytes()) {
            return Err(ConfigError::InvalidRuleId);
        }
        if rule.needle.len() < 2 || !rule.needle.is_ascii() {
            return Err(ConfigError::InvalidNeedle);
        }
        for prior in config.custom_rules.iter().take(index) {
            if prior.id == rule.id {
                return Err(ConfigError::DuplicateRuleId);
            }
        }
        let needle =
            FixedBytes::new_ascii_lowercase(rule.needle).ok_or(ConfigError::InvalidNeedle)?;
        let (mask_lo, mask_hi) = ascii_mask(needle.as_slice());
        *prepared
            .custom
            .get_mut(index)
            .ok_or(ConfigError::TooManyRules)? = PreparedRule {
            id: FixedBytes::new(rule.id.as_bytes()).ok_or(ConfigError::InvalidRuleId)?,
            target: rule.target,
            needle,
            mask_lo,
            mask_hi,
        };
        if rule.target == Target::Body {
            prepared.has_body_custom = true;
        } else {
            prepared.has_non_body_custom = true;
        }
    }
    prepared.custom_count = config.custom_rules.len() as u8;
    for (index, exclusion) in config.exclusions.iter().enumerate() {
        if !valid_id(exclusion.rule_id.as_bytes()) {
            return Err(ConfigError::InvalidRuleId);
        }
        if exclusion.path_prefix.first() != Some(&b'/') || !exclusion.path_prefix.is_ascii() {
            return Err(ConfigError::InvalidPathPrefix);
        }
        if !known_rule(config.custom_rules, exclusion.rule_id) {
            return Err(ConfigError::UnknownExcludedRule);
        }
        *prepared
            .exclusions
            .get_mut(index)
            .ok_or(ConfigError::TooManyExclusions)? = PreparedExclusion {
            rule_id: FixedBytes::new(exclusion.rule_id.as_bytes())
                .ok_or(ConfigError::InvalidRuleId)?,
            path_prefix: FixedBytes::new(exclusion.path_prefix)
                .ok_or(ConfigError::InvalidPathPrefix)?,
        };
    }
    prepared.exclusion_count = config.exclusions.len() as u8;
    Ok(prepared)
}

fn known_rule(custom: &[CustomRule<'_>], id: &str) -> bool {
    MANAGED_NON_BODY_RULES.iter().any(|rule| rule.id == id)
        || MANAGED_BODY_RULES.iter().any(|rule| rule.id == id)
        || custom.iter().any(|rule| rule.id == id)
}

fn valid_id(value: &[u8]) -> bool {
    !value.is_empty()
        && value.len() <= 32
        && value.first().is_some_and(u8::is_ascii_lowercase)
        && value
            .iter()
            .all(|byte| byte.is_ascii_lowercase() || byte.is_ascii_digit() || *byte == b'-')
}

#[derive(Clone, Copy, Debug)]
pub struct TrustedSource<'a> {
    pub authenticated: bool,
    pub address: &'a [u8],
}

#[derive(Clone, Copy, Debug)]
pub enum BodyWindow<'a> {
    Complete(&'a [u8]),
    Truncated(&'a [u8]),
    Unavailable,
}

#[derive(Clone, Copy, Debug)]
pub struct NormalizedRequest<'a> {
    pub path: &'a [u8],
    pub query: &'a [u8],
    pub headers: &'a [u8],
    pub trusted_source: TrustedSource<'a>,
    pub body: BodyWindow<'a>,
}

#[derive(Clone, Copy, Debug, Eq, PartialEq)]
pub enum DecisionReason {
    Clean,
    RuleMatched,
    BodyWindowSkipped,
    TrustedSourceUnavailable,
}

impl DecisionReason {
    pub const fn as_str(self) -> &'static str {
        match self {
            Self::Clean => "clean",
            Self::RuleMatched => "rule_matched",
            Self::BodyWindowSkipped => "body_window_skipped",
            Self::TrustedSourceUnavailable => "trusted_source_unavailable",
        }
    }
}

#[derive(Clone, Copy, Debug)]
pub struct Evaluation {
    pub action: PolicyAction,
    pub status_code: u16,
    pub reason: DecisionReason,
    rule_id: FixedBytes<32>,
    pub source_digest: u64,
}

impl Evaluation {
    pub fn rule_id(&self) -> &[u8] {
        self.rule_id.as_slice()
    }

    pub fn write_event(&self, site: &str, output: &mut [u8]) -> Option<usize> {
        self.write_event_with_digest(site, self.source_digest, output)
    }

    pub fn write_event_with_source(
        &self,
        site: &str,
        source: &[u8],
        output: &mut [u8],
    ) -> Option<usize> {
        self.write_event_with_digest(site, source_digest(source), output)
    }

    fn write_event_with_digest(
        &self,
        site: &str,
        digest_value: u64,
        output: &mut [u8],
    ) -> Option<usize> {
        let disposition = match self.action {
            PolicyAction::Deny => b"deny".as_slice(),
            PolicyAction::Observe => b"observe".as_slice(),
            _ => b"allow".as_slice(),
        };
        let digest = hex_u64(digest_value);
        join_event(
            output,
            &[
                site.as_bytes(),
                self.rule_id(),
                &digest,
                disposition,
                self.reason.as_str().as_bytes(),
            ],
        )
    }

    #[inline]
    pub(crate) const fn clean_lazy() -> Self {
        Self {
            action: PolicyAction::Allow,
            status_code: 0,
            reason: DecisionReason::Clean,
            rule_id: FixedBytes::EMPTY,
            source_digest: 0,
        }
    }

    #[inline]
    fn matched_lazy(mode: WafMode, id: &[u8]) -> Self {
        let deny = mode == WafMode::Deny;
        Self {
            action: if deny {
                PolicyAction::Deny
            } else {
                PolicyAction::Observe
            },
            status_code: if deny { 403 } else { 0 },
            reason: DecisionReason::RuleMatched,
            rule_id: FixedBytes::new(id).unwrap_or(FixedBytes::EMPTY),
            source_digest: 0,
        }
    }

    #[inline]
    const fn visible_skip_lazy(reason: DecisionReason) -> Self {
        Self {
            action: PolicyAction::Observe,
            status_code: 0,
            reason,
            rule_id: FixedBytes::EMPTY,
            source_digest: 0,
        }
    }
}

struct LoweredSlice<'a> {
    bytes: &'a [u8],
    lowered: bool,
    mask_lo: u64,
    mask_hi: u64,
}

impl<'a> LoweredSlice<'a> {
    const EMPTY: Self = Self {
        bytes: &[],
        lowered: true,
        mask_lo: 0,
        mask_hi: 0,
    };

    #[inline]
    fn prepare(src: &'a [u8], scratch: &'a mut [u8]) -> Self {
        if src.is_empty() {
            return Self::EMPTY;
        }
        let mut lo = 0_u64;
        let mut hi = 0_u64;
        if let Some(dst) = scratch.get_mut(..src.len()) {
            for (d, &s) in dst.iter_mut().zip(src.iter()) {
                let b = s.to_ascii_lowercase();
                *d = b;
                if b < 64 {
                    lo |= 1_u64 << b;
                } else if b < 128 {
                    hi |= 1_u64 << (b - 64);
                }
            }
            Self {
                bytes: dst,
                lowered: true,
                mask_lo: lo,
                mask_hi: hi,
            }
        } else {
            Self::unbuffered(src)
        }
    }

    #[inline]
    fn unbuffered(src: &'a [u8]) -> Self {
        if src.is_empty() {
            return Self::EMPTY;
        }
        let mut lo = 0_u64;
        let mut hi = 0_u64;
        for &s in src {
            let b = s.to_ascii_lowercase();
            if b < 64 {
                lo |= 1_u64 << b;
            } else if b < 128 {
                hi |= 1_u64 << (b - 64);
            }
        }
        Self {
            bytes: src,
            lowered: false,
            mask_lo: lo,
            mask_hi: hi,
        }
    }

    #[inline]
    fn matches_lowered(&self, needle: &[u8], mask_lo: u64, mask_hi: u64) -> bool {
        if needle.len() > self.bytes.len() {
            return false;
        }
        if (self.mask_lo & mask_lo) != mask_lo || (self.mask_hi & mask_hi) != mask_hi {
            return false;
        }
        if self.lowered {
            contains_bytes(self.bytes, needle)
        } else {
            contains_ascii_fold_lowered(self.bytes, needle)
        }
    }
}

pub struct WafEngine<'a> {
    config: &'a PreparedConfig,
}

impl<'a> WafEngine<'a> {
    pub const fn new(config: &'a PreparedConfig) -> Self {
        Self { config }
    }

    pub fn evaluate(&self, request: NormalizedRequest<'_>) -> Evaluation {
        self.evaluate_with_mode(request, self.config.mode)
    }

    pub fn evaluate_with_mode(&self, request: NormalizedRequest<'_>, mode: WafMode) -> Evaluation {
        if !request.trusted_source.authenticated {
            return self.visible_skip(
                request.trusted_source.address,
                DecisionReason::TrustedSourceUnavailable,
            );
        }
        let path_l = LoweredSlice::unbuffered(request.path);
        let query_l = LoweredSlice::unbuffered(request.query);
        let headers_l = LoweredSlice::unbuffered(request.headers);
        let body_bytes = match request.body {
            BodyWindow::Complete(value) | BodyWindow::Truncated(value) => value,
            BodyWindow::Unavailable => &[],
        };
        let body_l = LoweredSlice::unbuffered(body_bytes);

        for rule in MANAGED_RULES {
            let haystack = match rule.target {
                Target::Path => &path_l,
                Target::Query => &query_l,
                Target::Headers => &headers_l,
                Target::Body => &body_l,
            };
            if haystack.matches_lowered(rule.needle, rule.mask_lo, rule.mask_hi)
                && !self.excluded(rule.id.as_bytes(), request.path)
            {
                return self.matched(mode, rule.id.as_bytes(), request.trusted_source.address);
            }
        }
        let custom_count = self.config.custom_count as usize;
        if let Some(custom) = self.config.custom.get(..custom_count) {
            for rule in custom {
                let haystack = match rule.target {
                    Target::Path => &path_l,
                    Target::Query => &query_l,
                    Target::Headers => &headers_l,
                    Target::Body => &body_l,
                };
                if haystack.matches_lowered(rule.needle.as_slice(), rule.mask_lo, rule.mask_hi)
                    && !self.excluded(rule.id.as_slice(), request.path)
                {
                    return self.matched(mode, rule.id.as_slice(), request.trusted_source.address);
                }
            }
        }
        if self.requires_body(request.path) && !matches!(request.body, BodyWindow::Complete(_)) {
            return self.visible_skip(
                request.trusted_source.address,
                DecisionReason::BodyWindowSkipped,
            );
        }
        Evaluation::clean_lazy()
    }

    pub fn evaluate_non_body_with_mode(
        &self,
        path: &[u8],
        query: &[u8],
        headers: &[u8],
        trusted_source_authenticated: bool,
        mode: WafMode,
        path_scratch: &mut [u8],
        query_scratch: &mut [u8],
        headers_scratch: &mut [u8],
    ) -> Evaluation {
        if !trusted_source_authenticated {
            return Evaluation::visible_skip_lazy(DecisionReason::TrustedSourceUnavailable);
        }
        let path_l = LoweredSlice::prepare(path, path_scratch);
        let query_l = LoweredSlice::prepare(query, query_scratch);
        let headers_l = LoweredSlice::prepare(headers, headers_scratch);

        for rule in MANAGED_NON_BODY_RULES {
            let haystack = match rule.target {
                Target::Path => &path_l,
                Target::Query => &query_l,
                Target::Headers => &headers_l,
                Target::Body => continue,
            };
            if haystack.matches_lowered(rule.needle, rule.mask_lo, rule.mask_hi)
                && !self.excluded(rule.id.as_bytes(), path)
            {
                return Evaluation::matched_lazy(mode, rule.id.as_bytes());
            }
        }
        if self.config.has_non_body_custom {
            let custom_count = self.config.custom_count as usize;
            if let Some(custom) = self.config.custom.get(..custom_count) {
                for rule in custom {
                    let haystack = match rule.target {
                        Target::Path => &path_l,
                        Target::Query => &query_l,
                        Target::Headers => &headers_l,
                        Target::Body => continue,
                    };
                    if haystack.matches_lowered(rule.needle.as_slice(), rule.mask_lo, rule.mask_hi)
                        && !self.excluded(rule.id.as_slice(), path)
                    {
                        return Evaluation::matched_lazy(mode, rule.id.as_slice());
                    }
                }
            }
        }
        if self.requires_body(path) {
            return Evaluation::visible_skip_lazy(DecisionReason::BodyWindowSkipped);
        }
        Evaluation::clean_lazy()
    }

    pub fn evaluate_body_with_mode(
        &self,
        path: &[u8],
        body: BodyWindow<'_>,
        mode: WafMode,
        body_scratch: &mut [u8],
    ) -> Evaluation {
        let body_bytes = match body {
            BodyWindow::Complete(value) | BodyWindow::Truncated(value) => value,
            BodyWindow::Unavailable => &[],
        };
        if !body_bytes.is_empty() {
            let body_l = LoweredSlice::prepare(body_bytes, body_scratch);
            for rule in MANAGED_BODY_RULES {
                if body_l.matches_lowered(rule.needle, rule.mask_lo, rule.mask_hi)
                    && !self.excluded(rule.id.as_bytes(), path)
                {
                    return Evaluation::matched_lazy(mode, rule.id.as_bytes());
                }
            }
            if self.config.has_body_custom {
                let custom_count = self.config.custom_count as usize;
                if let Some(custom) = self.config.custom.get(..custom_count) {
                    for rule in custom {
                        if rule.target == Target::Body
                            && body_l.matches_lowered(
                                rule.needle.as_slice(),
                                rule.mask_lo,
                                rule.mask_hi,
                            )
                            && !self.excluded(rule.id.as_slice(), path)
                        {
                            return Evaluation::matched_lazy(mode, rule.id.as_slice());
                        }
                    }
                }
            }
        }
        if !matches!(body, BodyWindow::Complete(_)) {
            return Evaluation::visible_skip_lazy(DecisionReason::BodyWindowSkipped);
        }
        Evaluation::clean_lazy()
    }

    #[inline]
    fn requires_body(&self, path: &[u8]) -> bool {
        if self.config.exclusion_count == 0 {
            return !MANAGED_BODY_RULES.is_empty() || self.config.has_body_custom;
        }
        for rule in MANAGED_BODY_RULES {
            if !self.excluded(rule.id.as_bytes(), path) {
                return true;
            }
        }
        if self.config.has_body_custom {
            let custom_count = self.config.custom_count as usize;
            if let Some(custom) = self.config.custom.get(..custom_count) {
                for rule in custom {
                    if rule.target == Target::Body && !self.excluded(rule.id.as_slice(), path) {
                        return true;
                    }
                }
            }
        }
        false
    }

    fn matched(&self, mode: WafMode, id: &[u8], source: &[u8]) -> Evaluation {
        let mut evaluation = Evaluation::matched_lazy(mode, id);
        evaluation.source_digest = source_digest(source);
        evaluation
    }

    fn visible_skip(&self, source: &[u8], reason: DecisionReason) -> Evaluation {
        let mut evaluation = Evaluation::visible_skip_lazy(reason);
        evaluation.source_digest = source_digest(source);
        evaluation
    }

    #[inline]
    fn excluded(&self, rule_id: &[u8], path: &[u8]) -> bool {
        let count = self.config.exclusion_count as usize;
        if count == 0 {
            return false;
        }
        let Some(exclusions) = self.config.exclusions.get(..count) else {
            return false;
        };
        for exclusion in exclusions {
            if exclusion.rule_id.as_slice() == rule_id
                && path.starts_with(exclusion.path_prefix.as_slice())
            {
                return true;
            }
        }
        false
    }
}

fn ascii_mask(bytes: &[u8]) -> (u64, u64) {
    let mut lo = 0_u64;
    let mut hi = 0_u64;
    for &byte in bytes {
        if byte < 64 {
            lo |= 1_u64 << byte;
        } else if byte < 128 {
            hi |= 1_u64 << (byte - 64);
        }
    }
    (lo, hi)
}

#[inline]
fn contains_bytes(haystack: &[u8], needle: &[u8]) -> bool {
    let Some((&first, rest)) = needle.split_first() else {
        return false;
    };
    let nlen = needle.len();
    if nlen > haystack.len() {
        return false;
    }
    let limit = haystack.len() - nlen;
    let mut offset = 0;
    while offset <= limit {
        let Some(&byte) = haystack.get(offset) else {
            return false;
        };
        if byte == first
            && haystack
                .get(offset + 1..offset + nlen)
                .is_some_and(|tail| tail == rest)
        {
            return true;
        }
        offset += 1;
    }
    false
}

fn contains_ascii_fold_lowered(haystack: &[u8], lower_needle: &[u8]) -> bool {
    let Some((&first, rest)) = lower_needle.split_first() else {
        return false;
    };
    let nlen = lower_needle.len();
    if nlen > haystack.len() {
        return false;
    }
    let limit = haystack.len() - nlen;
    let mut offset = 0;
    while offset <= limit {
        let Some(&byte) = haystack.get(offset) else {
            return false;
        };
        if byte.to_ascii_lowercase() == first
            && haystack.get(offset + 1..offset + nlen).is_some_and(|tail| {
                tail.iter()
                    .zip(rest.iter())
                    .all(|(left, right)| left.to_ascii_lowercase() == *right)
            })
        {
            return true;
        }
        offset += 1;
    }
    false
}

fn source_digest(source: &[u8]) -> u64 {
    let mut digest = 0xcbf29ce484222325_u64;
    for byte in source {
        digest ^= u64::from(*byte);
        digest = digest.wrapping_mul(0x100000001b3);
    }
    digest
}

fn hex_u64(value: u64) -> [u8; 16] {
    let mut output = [0_u8; 16];
    for (index, slot) in output.iter_mut().enumerate() {
        let shift = (15 - index) * 4;
        let digit = ((value >> shift) & 0xf) as u8;
        *slot = if digit < 10 {
            b'0' + digit
        } else {
            b'a' + digit - 10
        };
    }
    output
}

fn join_event(output: &mut [u8], fields: &[&[u8]]) -> Option<usize> {
    let needed =
        fields.iter().map(|field| field.len()).sum::<usize>() + fields.len().saturating_sub(1);
    if needed > output.len() {
        return None;
    }
    let mut cursor = 0;
    for (index, field) in fields.iter().enumerate() {
        if index != 0 {
            *output.get_mut(cursor)? = b'|';
            cursor += 1;
        }
        copy_bounded(output.get_mut(cursor..cursor + field.len())?, field)?;
        cursor += field.len();
    }
    Some(cursor)
}

fn copy_bounded(output: &mut [u8], input: &[u8]) -> Option<()> {
    if output.len() < input.len() {
        return None;
    }
    // SAFETY: the slices are equally sized and non-overlapping at every call site.
    unsafe { core::ptr::copy_nonoverlapping(input.as_ptr(), output.as_mut_ptr(), input.len()) };
    Some(())
}

pub(crate) struct ManagedRule {
    pub id: &'static str,
    pub target: Target,
    pub needle: &'static [u8],
    pub mask_lo: u64,
    pub mask_hi: u64,
}

include!(concat!(env!("OUT_DIR"), "/managed_rules.rs"));
