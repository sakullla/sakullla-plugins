#[path = "index.rs"]
pub mod index;
#[path = "normalize.rs"]
pub mod normalize;
#[path = "regex.rs"]
pub mod regex;

use nre_policy_guest::PolicyAction;

use self::index::{
    CidrPool, CustomRuleIndex, ExclusionIndex, MAX_CONDITIONS, MAX_CUSTOM_RULES, MAX_EXCLUSIONS,
    MAX_RATE_RULES, METHOD_MASK_ALL, RegexPool, Span, StringPool, glob_match, method_bit,
    method_bucket,
};
use self::normalize::{NormalizeOptions, normalize_into};

pub const MAX_CONDITIONS_PER_RULE: usize = 8;
pub const MAX_MATCHED_RULE_IDS: usize = 16;
pub const DEFAULT_BODY_INSPECT_MAX_BYTES: u32 = 8192;
pub const MIN_BODY_INSPECT_MAX_BYTES: u32 = 4096;
pub const MAX_BODY_INSPECT_MAX_BYTES: u32 = 65_536;
pub const MANAGED_RULE_CAP: usize = 160;

const TARGET_MASK_PATH: u8 = 1 << 0;
const TARGET_MASK_QUERY: u8 = 1 << 1;
const TARGET_MASK_HEADERS: u8 = 1 << 2;
const TARGET_MASK_BODY: u8 = 1 << 3;
const TARGET_MASK_METHOD: u8 = 1 << 4;

#[derive(Clone, Copy, Debug, Eq, PartialEq)]
#[repr(u8)]
pub enum WafMode {
    Observe = 0,
    Deny = 1,
    Off = 2,
}

impl WafMode {
    pub const fn as_str(self) -> &'static str {
        match self {
            Self::Observe => "observe",
            Self::Deny => "deny",
            Self::Off => "off",
        }
    }
}

/// Protection profile controlling active managed rules and default anomaly threshold.
/// `Balanced = 0` so all-zero `.bss` defaults to `Balanced`.
#[derive(Clone, Copy, Debug, Eq, PartialEq)]
#[repr(u8)]
pub enum WafProfile {
    Balanced = 0,
    Relaxed = 1,
    Strict = 2,
}

impl WafProfile {
    pub const fn rank(self) -> u8 {
        match self {
            Self::Relaxed => 0,
            Self::Balanced => 1,
            Self::Strict => 2,
        }
    }

    pub const fn default_threshold(self) -> u16 {
        match self {
            Self::Relaxed => 8,
            Self::Balanced => 5,
            Self::Strict => 3,
        }
    }

    pub const fn allows_rule(self, rule_min_profile: Self) -> bool {
        rule_min_profile.rank() <= self.rank()
    }

    pub const fn as_str(self) -> &'static str {
        match self {
            Self::Relaxed => "relaxed",
            Self::Balanced => "balanced",
            Self::Strict => "strict",
        }
    }
}

/// Disposition when the inspected request body window is truncated/incomplete and prefix was clean.
/// `ObserveSkip = 0` preserves v0.2.4 default behavior in all-zero `.bss`.
#[derive(Clone, Copy, Debug, Eq, PartialEq)]
#[repr(u8)]
pub enum TruncatedBodyAction {
    ObserveSkip = 0,
    AllowSilent = 1,
    Deny = 2,
}

impl TruncatedBodyAction {
    pub const fn as_str(self) -> &'static str {
        match self {
            Self::ObserveSkip => "observe_skip",
            Self::AllowSilent => "allow_silent",
            Self::Deny => "deny",
        }
    }
}

/// Canonical managed rule categories + None/Custom.
#[derive(Clone, Copy, Debug, Eq, PartialEq)]
#[repr(u8)]
pub enum Category {
    None = 0,
    Sqli = 1,
    Xss = 2,
    Rce = 3,
    Lfi = 4,
    Ssrf = 5,
    Xxe = 6,
    Ssti = 7,
    SensitiveFile = 8,
    ScannerUa = 9,
    ProtocolAnomaly = 10,
    Custom = 11,
}

impl Category {
    pub const fn bit(self) -> u16 {
        match self {
            Self::None => 0,
            _ => 1_u16 << (self as u8),
        }
    }

    pub const fn as_str(self) -> &'static str {
        match self {
            Self::None => "",
            Self::Sqli => "sqli",
            Self::Xss => "xss",
            Self::Rce => "rce",
            Self::Lfi => "lfi",
            Self::Ssrf => "ssrf",
            Self::Xxe => "xxe",
            Self::Ssti => "ssti",
            Self::SensitiveFile => "sensitive_file",
            Self::ScannerUa => "scanner_ua",
            Self::ProtocolAnomaly => "protocol_anomaly",
            Self::Custom => "custom",
        }
    }

    pub fn parse(raw: &[u8]) -> Option<Self> {
        if raw.eq_ignore_ascii_case(b"sqli") {
            Some(Self::Sqli)
        } else if raw.eq_ignore_ascii_case(b"xss") {
            Some(Self::Xss)
        } else if raw.eq_ignore_ascii_case(b"rce") {
            Some(Self::Rce)
        } else if raw.eq_ignore_ascii_case(b"lfi")
            || raw.eq_ignore_ascii_case(b"path-traversal")
            || raw.eq_ignore_ascii_case(b"path_traversal")
        {
            Some(Self::Lfi)
        } else if raw.eq_ignore_ascii_case(b"ssrf") {
            Some(Self::Ssrf)
        } else if raw.eq_ignore_ascii_case(b"xxe") {
            Some(Self::Xxe)
        } else if raw.eq_ignore_ascii_case(b"ssti") {
            Some(Self::Ssti)
        } else if raw.eq_ignore_ascii_case(b"sensitive_file")
            || raw.eq_ignore_ascii_case(b"sensitive-file")
        {
            Some(Self::SensitiveFile)
        } else if raw.eq_ignore_ascii_case(b"scanner_ua") || raw.eq_ignore_ascii_case(b"scanner-ua")
        {
            Some(Self::ScannerUa)
        } else if raw.eq_ignore_ascii_case(b"protocol_anomaly")
            || raw.eq_ignore_ascii_case(b"protocol-anomaly")
        {
            Some(Self::ProtocolAnomaly)
        } else {
            None
        }
    }
}

#[derive(Clone, Copy, Debug, Eq, PartialEq)]
#[repr(u8)]
pub enum OverrideMode {
    Inherit = 0,
    Deny = 1,
    Observe = 2,
    Off = 3,
}

#[derive(Clone, Copy, Debug, Eq, PartialEq)]
pub struct RuleOverride {
    pub mode: OverrideMode,
    /// Optional score override (`0` = inherit managed default).
    pub score: u8,
}

impl RuleOverride {
    pub const INHERIT: Self = Self {
        mode: OverrideMode::Inherit,
        score: 0,
    };
}

#[derive(Clone, Copy, Debug, Eq, PartialEq)]
#[repr(u8)]
pub enum Target {
    Path = 0,
    Query = 1,
    Headers = 2,
    Body = 3,
}

#[derive(Clone, Copy, Debug, Eq, PartialEq)]
#[repr(u8)]
pub enum CondField {
    Path = 0,
    Query = 1,
    Uri = 2,
    Headers = 3,
    Header = 4,
    Cookie = 5,
    UserAgent = 6,
    Body = 7,
    Method = 8,
    Host = 9,
    Ip = 10,
}

impl CondField {
    pub const fn as_str(self) -> &'static str {
        match self {
            Self::Path => "path",
            Self::Query => "query",
            Self::Uri => "uri",
            Self::Headers => "headers",
            Self::Header => "header",
            Self::Cookie => "cookie",
            Self::UserAgent => "user_agent",
            Self::Body => "body",
            Self::Method => "method",
            Self::Host => "host",
            Self::Ip => "ip",
        }
    }

    pub fn parse(raw: &[u8]) -> Option<Self> {
        if raw.eq_ignore_ascii_case(b"path") {
            Some(Self::Path)
        } else if raw.eq_ignore_ascii_case(b"query") {
            Some(Self::Query)
        } else if raw.eq_ignore_ascii_case(b"uri") {
            Some(Self::Uri)
        } else if raw.eq_ignore_ascii_case(b"headers") {
            Some(Self::Headers)
        } else if raw.eq_ignore_ascii_case(b"header") {
            Some(Self::Header)
        } else if raw.eq_ignore_ascii_case(b"cookie") {
            Some(Self::Cookie)
        } else if raw.eq_ignore_ascii_case(b"user_agent")
            || raw.eq_ignore_ascii_case(b"user-agent")
            || raw.eq_ignore_ascii_case(b"ua")
        {
            Some(Self::UserAgent)
        } else if raw.eq_ignore_ascii_case(b"body") {
            Some(Self::Body)
        } else if raw.eq_ignore_ascii_case(b"method") {
            Some(Self::Method)
        } else if raw.eq_ignore_ascii_case(b"host") {
            Some(Self::Host)
        } else if raw.eq_ignore_ascii_case(b"ip") || raw.eq_ignore_ascii_case(b"source_ip") {
            Some(Self::Ip)
        } else {
            None
        }
    }
}

#[derive(Clone, Copy, Debug, Eq, PartialEq)]
#[repr(u8)]
pub enum CondOp {
    Contains = 0,
    Equals = 1,
    Prefix = 2,
    Suffix = 3,
    Glob = 4,
    Regex = 5,
    Cidr = 6,
    Gt = 7,
    Lt = 8,
}

impl CondOp {
    pub fn parse(raw: &[u8]) -> Option<Self> {
        if raw.eq_ignore_ascii_case(b"contains") {
            Some(Self::Contains)
        } else if raw.eq_ignore_ascii_case(b"equals") {
            Some(Self::Equals)
        } else if raw.eq_ignore_ascii_case(b"prefix") {
            Some(Self::Prefix)
        } else if raw.eq_ignore_ascii_case(b"suffix") {
            Some(Self::Suffix)
        } else if raw.eq_ignore_ascii_case(b"glob") {
            Some(Self::Glob)
        } else if raw.eq_ignore_ascii_case(b"regex") {
            Some(Self::Regex)
        } else if raw.eq_ignore_ascii_case(b"cidr") {
            Some(Self::Cidr)
        } else if raw.eq_ignore_ascii_case(b"gt") {
            Some(Self::Gt)
        } else if raw.eq_ignore_ascii_case(b"lt") {
            Some(Self::Lt)
        } else {
            None
        }
    }
}

#[derive(Clone, Copy, Debug, Eq, PartialEq)]
#[repr(u8)]
pub enum RuleAction {
    Deny = 0,
    Observe = 1,
    AllowSkip = 2,
    Score = 3,
}

impl RuleAction {
    pub fn parse(raw: &[u8]) -> Option<Self> {
        if raw.eq_ignore_ascii_case(b"deny") {
            Some(Self::Deny)
        } else if raw.eq_ignore_ascii_case(b"observe") {
            Some(Self::Observe)
        } else if raw.eq_ignore_ascii_case(b"allow_skip") {
            Some(Self::AllowSkip)
        } else if raw.eq_ignore_ascii_case(b"score") {
            Some(Self::Score)
        } else {
            None
        }
    }
}

/// Legacy v0.2.4 custom rule input type (preserved for `prepare_config` compatibility).
#[derive(Clone, Copy, Debug)]
pub struct CustomRule<'a> {
    pub id: &'a str,
    pub target: Target,
    pub needle: &'a [u8],
}

/// Legacy v0.2.4 exclusion input type (preserved for `prepare_config` compatibility).
#[derive(Clone, Copy, Debug)]
pub struct Exclusion<'a> {
    pub rule_id: &'a str,
    pub path_prefix: &'a [u8],
}

/// Legacy v0.2.4 config input type (preserved for `prepare_config` compatibility).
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
    TooManyConditions,
    TooManyRateRules,
    InvalidRuleId,
    InvalidNeedle,
    InvalidPathPrefix,
    DuplicateRuleId,
    UnknownExcludedRule,
    UnknownRuleGroup,
    UnknownRuleOverride,
    InvalidThreshold,
    InvalidBodyLimit,
    InvalidRegex,
    InvalidCondition,
    InvalidCidr,
    InvalidBlockResponse,
    InvalidRateRule,
    InvalidAdaptiveBan,
    PoolExhausted,
}

#[derive(Clone, Copy)]
pub struct CompiledCondition {
    pub field: CondField,
    pub op: CondOp,
    pub negate: bool,
    pub raw_view: bool,
    pub header_name: Span,
    pub value: Span,
    /// Index into `RegexPool` (for `Regex`) or `CidrPool` (for `Cidr`); `u16::MAX` otherwise.
    pub aux_idx: u16,
    pub _pad: u16,
    /// For `Gt`/`Lt`: parsed `i64` threshold; for literal `Contains`: 64-bit folded ASCII mask.
    pub num_or_mask64: u64,
}

impl CompiledCondition {
    pub const EMPTY: Self = Self {
        field: CondField::Path,
        op: CondOp::Contains,
        negate: false,
        raw_view: false,
        header_name: Span::EMPTY,
        value: Span::EMPTY,
        aux_idx: 0,
        _pad: 0,
        num_or_mask64: 0,
    };
}

#[derive(Clone, Copy)]
pub struct CompiledCustomRule {
    pub id: Span,
    pub skip_rule_id: Span,
    pub cond_start: u16,
    pub priority: i16,
    pub method_mask: u16,
    pub skip_group_mask: u16,
    pub cond_count: u8,
    /// `true` = `all` (AND), `false` = `any` (OR).
    pub logic_all: bool,
    pub action: RuleAction,
    pub score: u8,
    pub enabled: bool,
    pub uses_body: bool,
}

impl CompiledCustomRule {
    pub const EMPTY: Self = Self {
        id: Span::EMPTY,
        skip_rule_id: Span::EMPTY,
        cond_start: 0,
        priority: 0,
        method_mask: 0,
        skip_group_mask: 0,
        cond_count: 0,
        logic_all: false,
        action: RuleAction::Deny,
        score: 0,
        enabled: false,
        uses_body: false,
    };
}

pub const EXCL_FLAG_ENABLED: u8 = 1 << 0;
pub const EXCL_FLAG_EXACT_PATH: u8 = 1 << 1;
pub const EXCL_FLAG_ALL_RULES: u8 = 1 << 2;

#[derive(Clone, Copy)]
pub struct CompiledExclusion {
    pub rule_id: Span,
    pub path: Span,
    pub entry_id: Span,
    pub host: Span,
    pub group_mask: u16,
    pub method_mask: u16,
    pub flags: u8,
    pub _pad: [u8; 3],
}

impl CompiledExclusion {
    pub const EMPTY: Self = Self {
        rule_id: Span::EMPTY,
        path: Span::EMPTY,
        entry_id: Span::EMPTY,
        host: Span::EMPTY,
        group_mask: 0,
        method_mask: 0,
        flags: 0,
        _pad: [0; 3],
    };

    #[inline]
    pub const fn is_enabled(&self) -> bool {
        (self.flags & EXCL_FLAG_ENABLED) != 0
    }
}

#[derive(Clone, Copy)]
pub struct CompiledRateRule {
    pub id: Span,
    pub path_prefix: Span,
    pub entry_id: Span,
    pub method_mask: u16,
    pub enabled: bool,
    pub observe_only: bool,
    pub qps: u32,
    pub burst: u32,
    pub global_qps: u32,
    pub global_burst: u32,
    pub penalty_factor: u16,
    pub ban_tier_count: u8,
    pub _pad: u8,
    pub ban_durations_sec: [u32; 4],
}

impl CompiledRateRule {
    pub const EMPTY: Self = Self {
        id: Span::EMPTY,
        path_prefix: Span::EMPTY,
        entry_id: Span::EMPTY,
        method_mask: 0,
        enabled: false,
        observe_only: false,
        qps: 0,
        burst: 0,
        global_qps: 0,
        global_burst: 0,
        penalty_factor: 0,
        ban_tier_count: 0,
        _pad: 0,
        ban_durations_sec: [0; 4],
    };
}

#[derive(Clone, Copy)]
pub struct AdaptiveBanConfig {
    pub enabled: bool,
    pub ban_tier_count: u8,
    pub slowdown_factor: u16,
    pub window_sec: u32,
    pub score_threshold: u32,
    pub violation_threshold: u32,
    pub ban_durations_sec: [u32; 4],
}

impl AdaptiveBanConfig {
    pub const EMPTY: Self = Self {
        enabled: false,
        ban_tier_count: 0,
        slowdown_factor: 0,
        window_sec: 0,
        score_threshold: 0,
        violation_threshold: 0,
        ban_durations_sec: [0; 4],
    };
}

/// Compact 256-byte string buffer for per-entry overlay `block_response.message`.
pub const OVERLAY_POOL_BYTES: usize = 256;

#[derive(Clone, Copy)]
pub struct OverlayStringPool {
    data: [u8; OVERLAY_POOL_BYTES],
    used: u16,
}

impl OverlayStringPool {
    pub const EMPTY: Self = Self {
        data: [0; OVERLAY_POOL_BYTES],
        used: 0,
    };

    pub fn push(&mut self, bytes: &[u8]) -> Option<Span> {
        if bytes.is_empty() {
            return Some(Span::EMPTY);
        }
        let start = self.used as usize;
        let end = start.checked_add(bytes.len())?;
        if end > OVERLAY_POOL_BYTES {
            return None;
        }
        let span = Span::new(start, bytes.len())?;
        let dst = self.data.get_mut(start..end)?;
        copy_slice(dst, bytes);
        self.used = end as u16;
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

/// Streamlined per-entry policy overlay (up to 32 KiB JSON input).
#[derive(Clone, Copy)]
pub struct EntryOverlay {
    pub mode: Option<WafMode>,
    pub profile: Option<WafProfile>,
    pub anomaly_threshold: Option<u16>,
    pub body_inspect_max_bytes: Option<u32>,
    pub body_truncated_action: Option<TruncatedBodyAction>,
    pub disabled_groups_mask: u16,
    pub block_status_code: Option<u16>,
    pub block_message: Span,
    pub strings: OverlayStringPool,
}

impl EntryOverlay {
    pub const EMPTY: Self = Self {
        mode: None,
        profile: None,
        anomaly_threshold: None,
        body_inspect_max_bytes: None,
        body_truncated_action: None,
        disabled_groups_mask: 0,
        block_status_code: None,
        block_message: Span::EMPTY,
        strings: OverlayStringPool::EMPTY,
    };
}

/// Fixed-capacity arena holding custom rules, exclusions, rate rules, regex/CIDR pools,
/// string pool, and precompiled indexes. All-zero `const EMPTY` for `.bss` placement.
#[derive(Clone, Copy)]
pub(crate) struct PreparedArena {
    pub(crate) group_overrides: [OverrideMode; 16],
    pub(crate) rule_overrides: [RuleOverride; MANAGED_RULE_CAP],
    pub(crate) custom_count: u16,
    pub(crate) condition_count: u16,
    pub(crate) exclusion_count: u16,
    pub(crate) rate_rule_count: u16,
    pub(crate) custom_rules: [CompiledCustomRule; MAX_CUSTOM_RULES],
    pub(crate) conditions: [CompiledCondition; MAX_CONDITIONS],
    pub(crate) exclusions: [CompiledExclusion; MAX_EXCLUSIONS],
    pub(crate) rate_rules: [CompiledRateRule; MAX_RATE_RULES],
    pub(crate) adaptive_ban: AdaptiveBanConfig,
    pub(crate) strings: StringPool,
    pub(crate) regexes: RegexPool,
    pub(crate) cidrs: CidrPool,
    pub(crate) custom_index: CustomRuleIndex,
    pub(crate) exclusion_index: ExclusionIndex,
}

impl PreparedArena {
    pub const EMPTY: Self = Self {
        group_overrides: [OverrideMode::Inherit; 16],
        rule_overrides: [RuleOverride::INHERIT; MANAGED_RULE_CAP],
        custom_count: 0,
        condition_count: 0,
        exclusion_count: 0,
        rate_rule_count: 0,
        custom_rules: [CompiledCustomRule::EMPTY; MAX_CUSTOM_RULES],
        conditions: [CompiledCondition::EMPTY; MAX_CONDITIONS],
        exclusions: [CompiledExclusion::EMPTY; MAX_EXCLUSIONS],
        rate_rules: [CompiledRateRule::EMPTY; MAX_RATE_RULES],
        adaptive_ban: AdaptiveBanConfig::EMPTY,
        strings: StringPool::EMPTY,
        regexes: RegexPool::EMPTY,
        cidrs: CidrPool::EMPTY,
        custom_index: CustomRuleIndex::EMPTY,
        exclusion_index: ExclusionIndex::EMPTY,
    };

    pub fn reset(&mut self) {
        self.group_overrides = [OverrideMode::Inherit; 16];
        self.rule_overrides = [RuleOverride::INHERIT; MANAGED_RULE_CAP];
        self.custom_count = 0;
        self.condition_count = 0;
        self.exclusion_count = 0;
        self.rate_rule_count = 0;
        self.adaptive_ban = AdaptiveBanConfig::EMPTY;
        self.strings.reset();
        self.regexes.reset();
        self.cidrs.reset();
        self.custom_index.reset();
        self.exclusion_index.reset();
    }
}

#[cfg(not(target_arch = "wasm32"))]
static EMPTY_ARENA: PreparedArena = PreparedArena::EMPTY;

#[cfg(target_arch = "wasm32")]
mod wasm_arena {
    use core::cell::UnsafeCell;

    use super::PreparedArena;

    struct Shared<T>(UnsafeCell<T>);

    // SAFETY: A WASM policy instance is single-threaded and entered serially by its host.
    unsafe impl<T> Sync for Shared<T> {}

    // Slot zero is the read-only sentinel. Slots 1 and 2 preserve the atomic
    // active/staging contract. Only the slot used by this Web generation is
    // actually reserved. IP instances never allocate a Web arena.
    static SLOTS: Shared<[usize; 3]> = Shared(UnsafeCell::new([0; 3]));
    static ACTIVE_SLOT: Shared<u8> = Shared(UnsafeCell::new(0));

    fn next_slot() -> u8 {
        // SAFETY: The host serializes access to this module instance.
        if unsafe { *ACTIVE_SLOT.0.get() } == 1 {
            2
        } else {
            1
        }
    }

    fn reserve(slot: u8) -> Option<*mut PreparedArena> {
        const _: () = assert!(core::mem::align_of::<PreparedArena>() <= 65536);
        // SAFETY: Each slot is initialized once, on this serially entered
        // guest. Addresses are disjoint, page aligned and live until teardown.
        let slots = unsafe { &mut *SLOTS.0.get() };
        let base = slots.get_mut(usize::from(slot))?;
        if *base == 0 {
            *base = crate::reserve_pages(core::mem::size_of::<PreparedArena>())?;
            // SAFETY: The region is fresh, aligned, and large enough for the
            // arena. Initialize in place without constructing a stack copy.
            unsafe { (*base as *mut PreparedArena).write(PreparedArena::EMPTY) };
        }
        Some(*base as *mut PreparedArena)
    }

    pub(super) fn reserve_staging() -> bool {
        reserve(next_slot()).is_some()
    }

    #[inline]
    pub(crate) fn get(slot: u8) -> &'static PreparedArena {
        let ptr = reserve(slot).unwrap_or_else(|| core::arch::wasm32::unreachable());
        // SAFETY: PreparedArena::EMPTY is all zero, the same invariant used by
        // alloc_empty_arena on native targets. Slot zero is never mutated.
        unsafe { &*ptr }
    }

    #[inline]
    pub(crate) fn get_or_alloc_mut(slot: &mut u8) -> &'static mut PreparedArena {
        let fresh = *slot == 0;
        if fresh {
            *slot = next_slot();
        }
        let ptr = reserve(*slot).unwrap_or_else(|| core::arch::wasm32::unreachable());
        // SAFETY: Only the staging config is mutable during decoding. The
        // active config and the empty sentinel have separate slots.
        let arena = unsafe { &mut *ptr };
        if fresh {
            arena.reset();
        }
        arena
    }

    #[inline]
    pub(crate) fn commit(slot: u8) {
        // SAFETY: host serializes calls into a single policy instance.
        unsafe {
            *ACTIVE_SLOT.0.get() = if slot == 1 || slot == 2 { slot } else { 0 };
        }
    }
}

#[cfg(target_arch = "wasm32")]
pub(crate) fn reserve_web_arena() -> bool {
    wasm_arena::reserve_staging()
}

#[cfg(not(target_arch = "wasm32"))]
fn alloc_empty_arena() -> Box<PreparedArena> {
    let mut boxed = Box::<PreparedArena>::new_uninit();
    // SAFETY: `PreparedArena::EMPTY` is strictly all-zero bytes (enforced by `.bss` design).
    unsafe {
        core::ptr::write_bytes(boxed.as_mut_ptr(), 0, 1);
        boxed.assume_init()
    }
}

/// Fixed-capacity compiled WAF configuration.
///
/// On `wasm32` (`no_std`), `arena_slot` is a tiny 1-byte handle into a lazily allocated
/// arena pool (`0` = all-zero empty sentinel, `1`/`2` = active/staging slots),
/// keeping `size_of::<PreparedConfig>()` <= 64 bytes so `nre_policy_init` never blows
/// the 1 MiB WASM stack. On native targets, `arena` is heap-boxed on demand.
#[cfg_attr(target_arch = "wasm32", derive(Clone, Copy))]
pub struct PreparedConfig {
    pub(crate) mode: WafMode,
    pub(crate) profile: WafProfile,
    pub(crate) body_truncated_action: TruncatedBodyAction,
    #[cfg(target_arch = "wasm32")]
    pub(crate) arena_slot: u8,
    /// Explicit anomaly threshold (`0` = inherit profile default).
    pub(crate) anomaly_threshold: u16,
    /// Explicit block response HTTP status code (`0` = default 403).
    pub(crate) block_status_code: u16,
    /// Explicit body inspection window byte cap (`0` = default 8192).
    pub(crate) body_inspect_max_bytes: u32,
    pub(crate) block_message: Span,
    #[cfg(not(target_arch = "wasm32"))]
    pub(crate) arena: Option<Box<PreparedArena>>,
}

const _: () = assert!(core::mem::size_of::<PreparedConfig>() <= 64);

#[cfg(not(target_arch = "wasm32"))]
impl Clone for PreparedConfig {
    fn clone(&self) -> Self {
        let arena = self.arena.as_deref().map(|src| {
            let mut dst = alloc_empty_arena();
            // SAFETY: `src` and `dst` are valid, distinct `PreparedArena` allocations.
            unsafe {
                core::ptr::copy_nonoverlapping(src as *const PreparedArena, dst.as_mut(), 1);
            }
            dst
        });
        Self {
            mode: self.mode,
            profile: self.profile,
            body_truncated_action: self.body_truncated_action,
            anomaly_threshold: self.anomaly_threshold,
            block_status_code: self.block_status_code,
            body_inspect_max_bytes: self.body_inspect_max_bytes,
            block_message: self.block_message,
            arena,
        }
    }
}

impl PreparedConfig {
    /// Create a managed-only default config. For `WafMode::Observe`, every byte is zero (`.bss`).
    pub const fn managed_only(mode: WafMode) -> Self {
        Self {
            mode,
            profile: WafProfile::Balanced,
            body_truncated_action: TruncatedBodyAction::ObserveSkip,
            #[cfg(target_arch = "wasm32")]
            arena_slot: 0,
            anomaly_threshold: 0,
            block_status_code: 0,
            body_inspect_max_bytes: 0,
            block_message: Span::EMPTY,
            #[cfg(not(target_arch = "wasm32"))]
            arena: None,
        }
    }

    #[inline]
    pub(crate) fn arena(&self) -> &PreparedArena {
        #[cfg(target_arch = "wasm32")]
        {
            wasm_arena::get(self.arena_slot)
        }
        #[cfg(not(target_arch = "wasm32"))]
        {
            self.arena.as_deref().unwrap_or(&EMPTY_ARENA)
        }
    }

    #[inline]
    pub(crate) fn arena_mut(&mut self) -> &mut PreparedArena {
        #[cfg(target_arch = "wasm32")]
        {
            wasm_arena::get_or_alloc_mut(&mut self.arena_slot)
        }
        #[cfg(not(target_arch = "wasm32"))]
        {
            self.arena.get_or_insert_with(alloc_empty_arena)
        }
    }

    #[inline]
    pub(crate) fn commit_arena_slot(&self) {
        #[cfg(target_arch = "wasm32")]
        {
            wasm_arena::commit(self.arena_slot);
        }
    }

    pub fn reset(&mut self) {
        self.mode = WafMode::Observe;
        self.profile = WafProfile::Balanced;
        self.body_truncated_action = TruncatedBodyAction::ObserveSkip;
        self.anomaly_threshold = 0;
        self.block_status_code = 0;
        self.body_inspect_max_bytes = 0;
        self.block_message = Span::EMPTY;
        #[cfg(target_arch = "wasm32")]
        {
            self.arena_slot = 0;
        }
        #[cfg(not(target_arch = "wasm32"))]
        {
            if let Some(arena) = self.arena.as_deref_mut() {
                arena.reset();
            }
        }
    }

    pub fn with_mode(&self, mode: WafMode) -> Self {
        let mut cloned = self.clone();
        cloned.mode = mode;
        cloned
    }

    #[inline]
    pub const fn mode(&self) -> WafMode {
        self.mode
    }

    #[inline]
    pub const fn profile(&self) -> WafProfile {
        self.profile
    }

    #[inline]
    pub const fn effective_anomaly_threshold(&self) -> u16 {
        if self.anomaly_threshold == 0 {
            self.profile.default_threshold()
        } else {
            self.anomaly_threshold
        }
    }

    #[inline]
    pub const fn effective_body_inspect_max_bytes(&self) -> u32 {
        if self.body_inspect_max_bytes == 0 {
            DEFAULT_BODY_INSPECT_MAX_BYTES
        } else {
            self.body_inspect_max_bytes
        }
    }

    #[inline]
    pub const fn truncated_body_action(&self) -> TruncatedBodyAction {
        self.body_truncated_action
    }

    #[inline]
    pub fn has_exclusions(&self) -> bool {
        self.arena().exclusion_count != 0
    }

    #[inline]
    pub fn custom_rule_count(&self) -> usize {
        self.arena().custom_count as usize
    }

    #[inline]
    pub fn exclusion_count(&self) -> usize {
        self.arena().exclusion_count as usize
    }

    #[inline]
    pub fn rate_rule_count(&self) -> usize {
        self.arena().rate_rule_count as usize
    }

    #[inline]
    pub const fn managed_rule_count() -> usize {
        MANAGED_RULE_COUNT
    }

    pub fn rate_rules(&self) -> &[CompiledRateRule] {
        let arena = self.arena();
        arena
            .rate_rules
            .get(..arena.rate_rule_count as usize)
            .unwrap_or(&[])
    }

    pub fn adaptive_ban(&self) -> &AdaptiveBanConfig {
        &self.arena().adaptive_ban
    }

    pub fn pool_bytes(&self, span: Span) -> &[u8] {
        self.arena().strings.get(span)
    }

    pub fn managed_rule_index(id: &str) -> Option<usize> {
        let mut lo = 0_usize;
        let mut hi = MANAGED_RULES.len();
        while lo < hi {
            let mid = lo + (hi - lo) / 2;
            let Some(rule) = MANAGED_RULES.get(mid) else {
                break;
            };
            match rule.id.as_bytes().cmp(id.as_bytes()) {
                core::cmp::Ordering::Equal => return Some(mid),
                core::cmp::Ordering::Less => lo = mid + 1,
                core::cmp::Ordering::Greater => hi = mid,
            }
        }
        None
    }

    pub fn has_custom_rule_id(&self, id: &[u8]) -> bool {
        let arena = self.arena();
        let count = arena.custom_count as usize;
        for rule in arena.custom_rules.iter().take(count) {
            if arena.strings.get(rule.id) == id {
                return true;
            }
        }
        false
    }

    /// Validate a regex pattern under the linear-time Thompson NFA rules.
    pub fn validate_regex(pattern: &[u8]) -> Result<(), ConfigError> {
        regex::Regex::compile(pattern)
            .map(|_| ())
            .map_err(|_| ConfigError::InvalidRegex)
    }

    /// Compile and test a pattern against `haystack` (helper for integration tests).
    pub fn regex_is_match(pattern: &[u8], haystack: &[u8]) -> Result<bool, ConfigError> {
        let compiled = regex::Regex::compile(pattern).map_err(|_| ConfigError::InvalidRegex)?;
        Ok(compiled.is_match(haystack))
    }

    /// Compile and locate leftmost match `(start, end)` in `haystack`.
    pub fn regex_find_first(
        pattern: &[u8],
        haystack: &[u8],
    ) -> Result<Option<(usize, usize)>, ConfigError> {
        let compiled = regex::Regex::compile(pattern).map_err(|_| ConfigError::InvalidRegex)?;
        Ok(compiled.find_first(haystack))
    }

    /// Normalize a query/body string into `out` and return bytes written.
    pub fn normalize_query_preview(input: &[u8], out: &mut [u8]) -> usize {
        normalize_into(input, out, NormalizeOptions::QUERY).len
    }

    /// Normalize a path string into canonical form in `out` and return bytes written.
    pub fn normalize_path_preview(input: &[u8], out: &mut [u8]) -> usize {
        normalize_into(input, out, NormalizeOptions::PATH_CANONICAL).len
    }

    /// Build priority-sorted custom rule buckets and O(1) exclusion hash indexes.
    pub fn rebuild_indexes(&mut self) {
        let arena = self.arena_mut();
        arena.custom_index.reset();
        arena.exclusion_index.reset();

        let count = core::cmp::min(arena.custom_count as usize, MAX_CUSTOM_RULES);
        // 1. Stable insertion sort of custom rule indices by `(priority, original_index)`.
        for i in 0..count {
            if let Some(slot) = arena.custom_index.rank_to_rule.get_mut(i) {
                *slot = i as u16;
            }
        }
        for i in 1..count {
            let Some(&key_idx) = arena.custom_index.rank_to_rule.get(i) else {
                break;
            };
            let key_prio = arena
                .custom_rules
                .get(key_idx as usize)
                .map_or(0, |r| r.priority);
            let mut j = i;
            while j > 0 {
                let prev_idx = arena
                    .custom_index
                    .rank_to_rule
                    .get(j - 1)
                    .copied()
                    .unwrap_or(0);
                let prev_prio = arena
                    .custom_rules
                    .get(prev_idx as usize)
                    .map_or(0, |r| r.priority);
                if prev_prio > key_prio {
                    if let Some(slot) = arena.custom_index.rank_to_rule.get_mut(j) {
                        *slot = prev_idx;
                    }
                    j -= 1;
                } else {
                    break;
                }
            }
            if let Some(slot) = arena.custom_index.rank_to_rule.get_mut(j) {
                *slot = key_idx;
            }
        }

        // 2. Populate per-method, exact-path, general, body, and allow_skip bitsets by rank.
        let mut enabled_count = 0_u16;
        for rank in 0..count {
            let Some(&rule_idx_u16) = arena.custom_index.rank_to_rule.get(rank) else {
                break;
            };
            let Some(&rule) = arena.custom_rules.get(rule_idx_u16 as usize) else {
                continue;
            };
            if !rule.enabled || rule.cond_count == 0 {
                continue;
            }
            enabled_count += 1;

            let mm = if rule.method_mask == 0 {
                METHOD_MASK_ALL
            } else {
                rule.method_mask
            };
            for mb in 0..8 {
                if (mm & (1_u16 << mb)) != 0 {
                    if let Some(bucket) = arena.custom_index.method_buckets.get_mut(mb) {
                        bucket.set(rank);
                    }
                }
            }
            if rule.uses_body {
                arena.custom_index.body_rules.set(rank);
            }
            if rule.action == RuleAction::AllowSkip {
                arena.custom_index.allow_skip_rules.set(rank);
            }

            let mut exact_path_span = Span::EMPTY;
            if rule.logic_all {
                let cstart = rule.cond_start as usize;
                let cend = cstart + rule.cond_count as usize;
                for ci in cstart..cend {
                    if let Some(&cond) = arena.conditions.get(ci) {
                        if cond.field == CondField::Path
                            && cond.op == CondOp::Equals
                            && !cond.negate
                            && !cond.value.is_empty()
                        {
                            exact_path_span = cond.value;
                            break;
                        }
                    }
                }
            }
            if !exact_path_span.is_empty() {
                let path_bytes = arena.strings.get(exact_path_span);
                arena.custom_index.insert_exact_path(rank, path_bytes);
            } else {
                arena.custom_index.general_rules.set(rank);
            }
        }
        arena.custom_index.enabled_count = enabled_count;

        // 3. Build O(1) exclusion index.
        let excl_count = core::cmp::min(arena.exclusion_count as usize, MAX_EXCLUSIONS);
        for idx in 0..excl_count {
            let Some(&excl) = arena.exclusions.get(idx) else {
                break;
            };
            if !excl.is_enabled() {
                continue;
            }
            if (excl.flags & EXCL_FLAG_ALL_RULES) != 0 || excl.rule_id.is_empty() {
                arena.exclusion_index.insert_group_or_all(idx);
            } else {
                let rid = arena.strings.get(excl.rule_id);
                arena.exclusion_index.insert_rule_id(idx, rid);
            }
        }
    }
}

/// Prepare a legacy v0.2.4 `WafConfig` into a `PreparedConfig`.
pub fn prepare_config(config: WafConfig<'_>) -> Result<PreparedConfig, ConfigError> {
    if config.custom_rules.len() > MAX_CUSTOM_RULES {
        return Err(ConfigError::TooManyRules);
    }
    if config.exclusions.len() > MAX_EXCLUSIONS {
        return Err(ConfigError::TooManyExclusions);
    }
    let mut prepared = PreparedConfig::managed_only(config.mode);
    if config.custom_rules.is_empty() && config.exclusions.is_empty() {
        return Ok(prepared);
    }
    {
        let arena = prepared.arena_mut();
        for (idx, rule) in config.custom_rules.iter().enumerate() {
            if !valid_id(rule.id.as_bytes()) {
                return Err(ConfigError::InvalidRuleId);
            }
            if rule.needle.len() < 2 || rule.needle.len() > 256 || !rule.needle.is_ascii() {
                return Err(ConfigError::InvalidNeedle);
            }
            for prior in config.custom_rules.iter().take(idx) {
                if prior.id == rule.id {
                    return Err(ConfigError::DuplicateRuleId);
                }
            }
            let id_span = arena
                .strings
                .push(rule.id.as_bytes())
                .ok_or(ConfigError::PoolExhausted)?;
            let val_span = arena
                .strings
                .push_ascii_lowercase(rule.needle)
                .ok_or(ConfigError::PoolExhausted)?;
            let (mask_lo, mask_hi) = ascii_mask(arena.strings.get(val_span));
            let mask64 = mask_lo | mask_hi;
            let field = match rule.target {
                Target::Path => CondField::Path,
                Target::Query => CondField::Query,
                Target::Headers => CondField::Headers,
                Target::Body => CondField::Body,
            };
            let cond_idx = arena.condition_count as usize;
            if cond_idx >= MAX_CONDITIONS {
                return Err(ConfigError::TooManyConditions);
            }
            let cond_slot = arena
                .conditions
                .get_mut(cond_idx)
                .ok_or(ConfigError::TooManyConditions)?;
            *cond_slot = CompiledCondition {
                field,
                op: CondOp::Contains,
                negate: false,
                raw_view: false,
                header_name: Span::EMPTY,
                value: val_span,
                aux_idx: u16::MAX,
                _pad: 0,
                num_or_mask64: mask64,
            };
            arena.condition_count += 1;
            let rule_slot = arena
                .custom_rules
                .get_mut(idx)
                .ok_or(ConfigError::TooManyRules)?;
            *rule_slot = CompiledCustomRule {
                id: id_span,
                skip_rule_id: Span::EMPTY,
                cond_start: cond_idx as u16,
                priority: 0,
                method_mask: METHOD_MASK_ALL,
                skip_group_mask: 0,
                cond_count: 1,
                logic_all: true,
                action: RuleAction::Deny,
                score: 5,
                enabled: true,
                uses_body: rule.target == Target::Body,
            };
        }
        arena.custom_count = config.custom_rules.len() as u16;

        for (idx, exclusion) in config.exclusions.iter().enumerate() {
            if !valid_id(exclusion.rule_id.as_bytes()) {
                return Err(ConfigError::InvalidRuleId);
            }
            if exclusion.path_prefix.first() != Some(&b'/')
                || exclusion.path_prefix.len() > 256
                || !exclusion.path_prefix.is_ascii()
            {
                return Err(ConfigError::InvalidPathPrefix);
            }
            let known = PreparedConfig::managed_rule_index(exclusion.rule_id).is_some()
                || config
                    .custom_rules
                    .iter()
                    .any(|r| r.id == exclusion.rule_id);
            if !known {
                return Err(ConfigError::UnknownExcludedRule);
            }
            let rid_span = arena
                .strings
                .push(exclusion.rule_id.as_bytes())
                .ok_or(ConfigError::PoolExhausted)?;
            let mut norm_path = [0_u8; 256];
            let norm_len = normalize_into(
                exclusion.path_prefix,
                &mut norm_path,
                NormalizeOptions::PATH_CANONICAL,
            )
            .len;
            let path_span = arena
                .strings
                .push(norm_path.get(..norm_len).unwrap_or(&[]))
                .ok_or(ConfigError::PoolExhausted)?;
            let excl_slot = arena
                .exclusions
                .get_mut(idx)
                .ok_or(ConfigError::TooManyExclusions)?;
            *excl_slot = CompiledExclusion {
                rule_id: rid_span,
                path: path_span,
                entry_id: Span::EMPTY,
                host: Span::EMPTY,
                group_mask: 0,
                method_mask: METHOD_MASK_ALL,
                flags: EXCL_FLAG_ENABLED,
                _pad: [0; 3],
            };
        }
        arena.exclusion_count = config.exclusions.len() as u16;
    }
    prepared.rebuild_indexes();
    prepared.commit_arena_slot();
    Ok(prepared)
}

pub(crate) fn valid_id(value: &[u8]) -> bool {
    !value.is_empty()
        && value.len() <= 48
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

/// Legacy v0.2.4 request struct (preserved unchanged for compatibility).
#[derive(Clone, Copy, Debug)]
pub struct NormalizedRequest<'a> {
    pub path: &'a [u8],
    pub query: &'a [u8],
    pub headers: &'a [u8],
    pub trusted_source: TrustedSource<'a>,
    pub body: BodyWindow<'a>,
}

/// Full request inspection context including HTTP method, Host, and entry ID.
#[derive(Clone, Copy, Debug)]
pub struct RequestContext<'a> {
    pub method: &'a [u8],
    pub path: &'a [u8],
    pub query: &'a [u8],
    pub headers: &'a [u8],
    pub host: &'a [u8],
    pub entry_id: &'a [u8],
    pub trusted_source: TrustedSource<'a>,
    pub body: BodyWindow<'a>,
}

/// Reusable `.bss`-friendly normalization scratch workspace for full request evaluation.
pub const PATH_SCRATCH_BYTES: usize = 4096;
pub const QUERY_SCRATCH_BYTES: usize = 4096;
pub const HEADERS_SCRATCH_BYTES: usize = 16_384;
pub const BODY_SCRATCH_BYTES: usize = 65_536;

pub struct EvalScratch {
    pub path_norm: [u8; PATH_SCRATCH_BYTES],
    pub path_canon: [u8; PATH_SCRATCH_BYTES],
    pub query_norm: [u8; QUERY_SCRATCH_BYTES],
    pub headers_norm: [u8; HEADERS_SCRATCH_BYTES],
    pub body_norm: [u8; BODY_SCRATCH_BYTES],
}

impl EvalScratch {
    pub const fn new_zeroed() -> Self {
        Self {
            path_norm: [0; PATH_SCRATCH_BYTES],
            path_canon: [0; PATH_SCRATCH_BYTES],
            query_norm: [0; QUERY_SCRATCH_BYTES],
            headers_norm: [0; HEADERS_SCRATCH_BYTES],
            body_norm: [0; BODY_SCRATCH_BYTES],
        }
    }
}

#[derive(Clone, Copy, Debug, Eq, PartialEq)]
pub enum DecisionReason {
    Clean,
    RuleMatched,
    BodyWindowSkipped,
    TrustedSourceUnavailable,
    BodyTruncatedDenied,
    OffBypass,
}

impl DecisionReason {
    pub const fn as_str(self) -> &'static str {
        match self {
            Self::Clean => "clean",
            Self::RuleMatched => "rule_matched",
            Self::BodyWindowSkipped => "body_window_skipped",
            Self::TrustedSourceUnavailable => "trusted_source_unavailable",
            Self::BodyTruncatedDenied => "body_truncated_denied",
            Self::OffBypass => "off_bypass",
        }
    }
}

#[derive(Clone, Copy, Debug)]
struct FixedBytes<const N: usize> {
    bytes: [u8; N],
    len: u16,
}

impl<const N: usize> FixedBytes<N> {
    const EMPTY: Self = Self {
        bytes: [0; N],
        len: 0,
    };

    fn from_truncated(value: &[u8]) -> Self {
        let mut out = Self::EMPTY;
        let take = core::cmp::min(value.len(), N);
        if let (Some(dst), Some(src)) = (out.bytes.get_mut(..take), value.get(..take)) {
            copy_slice(dst, src);
            out.len = take as u16;
        }
        out
    }

    fn push_csv(&mut self, item: &[u8]) {
        if item.is_empty() {
            return;
        }
        let cur = self.len as usize;
        let sep = if cur > 0 { 1 } else { 0 };
        if cur + sep + item.len() > N {
            return;
        }
        if sep == 1 {
            if let Some(slot) = self.bytes.get_mut(cur) {
                *slot = b',';
            }
        }
        let start = cur + sep;
        if let Some(dst) = self.bytes.get_mut(start..start + item.len()) {
            copy_slice(dst, item);
            self.len = (start + item.len()) as u16;
        }
    }

    #[inline]
    fn as_slice(&self) -> &[u8] {
        self.bytes.get(..self.len as usize).unwrap_or(&[])
    }
}

/// Rich deterministic WAF evaluation outcome.
#[derive(Clone, Copy, Debug)]
pub struct Evaluation {
    pub action: PolicyAction,
    pub status_code: u16,
    pub reason: DecisionReason,
    pub source_digest: u64,
    effective_mode: WafMode,
    category: Category,
    target_name: &'static str,
    score: u16,
    deny_score: u16,
    rule_id: FixedBytes<48>,
    rule_ids: FixedBytes<256>,
    matched_sample: FixedBytes<160>,
    block_message: FixedBytes<256>,
}

impl Evaluation {
    pub fn rule_id(&self) -> &[u8] {
        self.rule_id.as_slice()
    }

    pub fn rule_ids(&self) -> &[u8] {
        self.rule_ids.as_slice()
    }

    pub const fn effective_mode(&self) -> WafMode {
        self.effective_mode
    }

    pub const fn category(&self) -> Category {
        self.category
    }

    pub const fn category_str(&self) -> &'static str {
        self.category.as_str()
    }

    pub const fn target_str(&self) -> &'static str {
        self.target_name
    }

    pub const fn score(&self) -> u16 {
        self.score
    }

    pub const fn deny_score(&self) -> u16 {
        self.deny_score
    }

    pub fn matched_sample(&self) -> &[u8] {
        self.matched_sample.as_slice()
    }

    pub fn block_message(&self) -> &[u8] {
        self.block_message.as_slice()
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
    #[allow(dead_code)]
    pub(crate) const fn clean_lazy() -> Self {
        Self::clean_with_mode(WafMode::Observe, 0, 0)
    }

    #[inline]
    const fn clean_with_mode(mode: WafMode, score: u16, deny_score: u16) -> Self {
        Self {
            action: PolicyAction::Allow,
            status_code: 0,
            reason: DecisionReason::Clean,
            source_digest: 0,
            effective_mode: mode,
            category: Category::None,
            target_name: "",
            score,
            deny_score,
            rule_id: FixedBytes::EMPTY,
            rule_ids: FixedBytes::EMPTY,
            matched_sample: FixedBytes::EMPTY,
            block_message: FixedBytes::EMPTY,
        }
    }

    #[inline]
    const fn off_bypass() -> Self {
        Self {
            action: PolicyAction::Allow,
            status_code: 0,
            reason: DecisionReason::OffBypass,
            source_digest: 0,
            effective_mode: WafMode::Off,
            category: Category::None,
            target_name: "",
            score: 0,
            deny_score: 0,
            rule_id: FixedBytes::EMPTY,
            rule_ids: FixedBytes::EMPTY,
            matched_sample: FixedBytes::EMPTY,
            block_message: FixedBytes::EMPTY,
        }
    }

    #[inline]
    const fn visible_skip_lazy(mode: WafMode, reason: DecisionReason) -> Self {
        Self {
            action: PolicyAction::Observe,
            status_code: 0,
            reason,
            source_digest: 0,
            effective_mode: mode,
            category: Category::None,
            target_name: "",
            score: 0,
            deny_score: 0,
            rule_id: FixedBytes::EMPTY,
            rule_ids: FixedBytes::EMPTY,
            matched_sample: FixedBytes::EMPTY,
            block_message: FixedBytes::EMPTY,
        }
    }
}

/// Precomputed byte view with 128-bit ASCII character presence bitmask.
#[derive(Clone, Copy)]
struct ViewSlice<'a> {
    bytes: &'a [u8],
    lowered: bool,
    mask_lo: u64,
    mask_hi: u64,
}

impl<'a> ViewSlice<'a> {
    const EMPTY: Self = Self {
        bytes: &[],
        lowered: true,
        mask_lo: 0,
        mask_hi: 0,
    };

    #[inline]
    fn from_normalized(bytes: &'a [u8]) -> Self {
        if bytes.is_empty() {
            return Self::EMPTY;
        }
        let (lo, hi) = ascii_mask(bytes);
        Self {
            bytes,
            lowered: true,
            mask_lo: lo,
            mask_hi: hi,
        }
    }

    #[inline]
    fn from_raw(bytes: &'a [u8]) -> Self {
        if bytes.is_empty() {
            return Self::EMPTY;
        }
        let (lo, hi) = ascii_mask(bytes);
        Self {
            bytes,
            lowered: false,
            mask_lo: lo,
            mask_hi: hi,
        }
    }

    // The presence mask already visits each input byte. Use it to prove
    // when BODY normalization would leave every byte unchanged. Reuse that
    // input directly, including on binary data. Any possible decoding, case
    // change, null/whitespace removal or truncation takes the full path.
    fn body_views(bytes: &'a [u8], scratch: &'a mut [u8]) -> (Self, Self) {
        if bytes.is_empty() {
            return (Self::EMPTY, Self::EMPTY);
        }
        let (lo, hi) = ascii_presence(bytes);
        let raw = Self {
            bytes,
            lowered: false,
            mask_lo: lo,
            mask_hi: fold_ascii_mask(hi),
        };
        const BODY_TRIGGERS: u64 = (1_u64 << (b' ' + 1)) - 1
            | (1_u64 << b'%')
            | (1_u64 << b'+')
            | (1_u64 << b'&')
            | (1_u64 << b'*');
        if lo & BODY_TRIGGERS == 0 && hi & UPPERCASE == 0 && bytes.len() <= scratch.len() {
            return (
                raw,
                Self {
                    lowered: true,
                    ..raw
                },
            );
        }
        let result = normalize_into(bytes, scratch, NormalizeOptions::BODY);
        (
            raw,
            Self::from_normalized(scratch.get(..result.len).unwrap_or(&[])),
        )
    }

    #[inline]
    fn find_literal(&self, lower_needle: &[u8], mask_lo: u64, mask_hi: u64) -> Option<usize> {
        if lower_needle.is_empty() || lower_needle.len() > self.bytes.len() {
            return None;
        }
        if (self.mask_lo & mask_lo) != mask_lo || (self.mask_hi & mask_hi) != mask_hi {
            return None;
        }
        if self.lowered {
            find_bytes(self.bytes, lower_needle)
        } else {
            find_bytes_ascii_fold(self.bytes, lower_needle)
        }
    }

    #[inline]
    fn find_literal_mask64(&self, lower_needle: &[u8], mask64: u64) -> Option<usize> {
        if lower_needle.is_empty() || lower_needle.len() > self.bytes.len() {
            return None;
        }
        if ((self.mask_lo | self.mask_hi) & mask64) != mask64 {
            return None;
        }
        if self.lowered {
            find_bytes(self.bytes, lower_needle)
        } else {
            find_bytes_ascii_fold(self.bytes, lower_needle)
        }
    }

    #[inline]
    fn find_tokens(&self, tokens: &[&[u8]], mask_lo: u64, mask_hi: u64) -> Option<(usize, usize)> {
        if (self.mask_lo & mask_lo) != mask_lo || (self.mask_hi & mask_hi) != mask_hi {
            return None;
        }
        let mut search_from = 0_usize;
        let mut first_start = 0_usize;
        for (i, &tok) in tokens.iter().enumerate() {
            let rem = self.bytes.get(search_from..)?;
            let rel = if self.lowered {
                find_bytes(rem, tok)?
            } else {
                find_bytes_ascii_fold(rem, tok)?
            };
            let abs = search_from + rel;
            if i == 0 {
                first_start = abs;
            }
            search_from = abs + tok.len();
        }
        Some((first_start, search_from))
    }
}

struct EffectivePolicy<'a> {
    mode: WafMode,
    profile: WafProfile,
    threshold: u16,
    truncated_action: TruncatedBodyAction,
    block_status_code: u16,
    block_message: &'a [u8],
    overlay: Option<&'a EntryOverlay>,
}

struct PreparedViews<'a> {
    method: &'a [u8],
    host: &'a [u8],
    entry_id: &'a [u8],
    client_ip: &'a [u8],
    path_raw: ViewSlice<'a>,
    path_norm: ViewSlice<'a>,
    path_canon: ViewSlice<'a>,
    path_canon_truncated: bool,
    query_raw: ViewSlice<'a>,
    query_norm: ViewSlice<'a>,
    headers_raw: ViewSlice<'a>,
    headers_norm: ViewSlice<'a>,
    body_raw: ViewSlice<'a>,
    body_norm: ViewSlice<'a>,
}

struct MatchAccumulator {
    total_score: u16,
    deny_score: u16,
    hit_count: usize,
    any_deny_eligible: bool,
    primary_score: u16,
    primary_rule_id: FixedBytes<48>,
    primary_category: Category,
    primary_target: &'static str,
    primary_sample: FixedBytes<160>,
    rule_ids: FixedBytes<256>,
    custom_observe_hit: bool,
    custom_observe_id: FixedBytes<48>,
    custom_observe_target: &'static str,
    custom_observe_sample: FixedBytes<160>,
}

impl MatchAccumulator {
    const fn new() -> Self {
        Self {
            total_score: 0,
            deny_score: 0,
            hit_count: 0,
            any_deny_eligible: false,
            primary_score: 0,
            primary_rule_id: FixedBytes::EMPTY,
            primary_category: Category::None,
            primary_target: "",
            primary_sample: FixedBytes::EMPTY,
            rule_ids: FixedBytes::EMPTY,
            custom_observe_hit: false,
            custom_observe_id: FixedBytes::EMPTY,
            custom_observe_target: "",
            custom_observe_sample: FixedBytes::EMPTY,
        }
    }

    fn record_hit(
        &mut self,
        rule_id: &[u8],
        category: Category,
        target: &'static str,
        score: u16,
        deny_eligible: bool,
        sample: FixedBytes<160>,
    ) {
        self.total_score = self.total_score.saturating_add(score);
        if deny_eligible {
            self.any_deny_eligible = true;
            self.deny_score = self.deny_score.saturating_add(score);
        }
        if self.hit_count < MAX_MATCHED_RULE_IDS {
            self.rule_ids.push_csv(rule_id);
        }
        self.hit_count += 1;
        // Prefer highest score; tie-break by first matched (deterministic alphabetical/priority order).
        if self.primary_rule_id.as_slice().is_empty() || score > self.primary_score {
            self.primary_score = score;
            self.primary_rule_id = FixedBytes::from_truncated(rule_id);
            self.primary_category = category;
            self.primary_target = target;
            self.primary_sample = sample;
        }
    }
}

struct SkipFilter {
    group_mask: u16,
    rule_ids: [FixedBytes<48>; 8],
    rule_id_count: usize,
}

impl SkipFilter {
    const fn new() -> Self {
        Self {
            group_mask: 0,
            rule_ids: [FixedBytes::EMPTY; 8],
            rule_id_count: 0,
        }
    }

    fn add(&mut self, group_mask: u16, rule_id: &[u8]) {
        self.group_mask |= group_mask;
        if !rule_id.is_empty() {
            if let Some(slot) = self.rule_ids.get_mut(self.rule_id_count) {
                *slot = FixedBytes::from_truncated(rule_id);
                self.rule_id_count += 1;
            }
        }
    }

    fn is_skipped(&self, rule_id: &[u8], category: Category) -> bool {
        if (self.group_mask & category.bit()) != 0 {
            return true;
        }
        for item in self.rule_ids.iter().take(self.rule_id_count) {
            if item.as_slice() == rule_id {
                return true;
            }
        }
        false
    }
}

pub struct WafEngine<'a> {
    config: &'a PreparedConfig,
}

impl<'a> WafEngine<'a> {
    pub const fn new(config: &'a PreparedConfig) -> Self {
        Self { config }
    }

    fn resolve_policy<'b>(
        &'b self,
        mode_override: Option<WafMode>,
        overlay: Option<&'b EntryOverlay>,
    ) -> EffectivePolicy<'b> {
        let mode = mode_override
            .or_else(|| overlay.and_then(|o| o.mode))
            .unwrap_or(self.config.mode);
        let profile = overlay
            .and_then(|o| o.profile)
            .unwrap_or(self.config.profile);
        let threshold = overlay
            .and_then(|o| o.anomaly_threshold)
            .or(if self.config.anomaly_threshold > 0 {
                Some(self.config.anomaly_threshold)
            } else {
                None
            })
            .unwrap_or_else(|| profile.default_threshold());
        let truncated_action = overlay
            .and_then(|o| o.body_truncated_action)
            .unwrap_or(self.config.body_truncated_action);
        let block_status_code = overlay
            .and_then(|o| o.block_status_code)
            .or(if self.config.block_status_code > 0 {
                Some(self.config.block_status_code)
            } else {
                None
            })
            .unwrap_or(403);
        let block_message = if let Some(ov) = overlay {
            if !ov.block_message.is_empty() {
                ov.strings.get(ov.block_message)
            } else {
                self.config.arena().strings.get(self.config.block_message)
            }
        } else {
            self.config.arena().strings.get(self.config.block_message)
        };
        EffectivePolicy {
            mode,
            profile,
            threshold,
            truncated_action,
            block_status_code,
            block_message,
            overlay,
        }
    }

    /// Full evaluation pipeline with structured `RequestContext`, optional `EntryOverlay`,
    /// and caller-provided `EvalScratch` reused over the lifetime of a WASM instance.
    pub fn evaluate_request(
        &self,
        req: &RequestContext<'_>,
        overlay: Option<&EntryOverlay>,
        scratch: &mut EvalScratch,
    ) -> Evaluation {
        let policy = self.resolve_policy(None, overlay);
        if policy.mode == WafMode::Off {
            return Evaluation::off_bypass();
        }
        if !req.trusted_source.authenticated {
            let mut ev = Evaluation::visible_skip_lazy(
                policy.mode,
                DecisionReason::TrustedSourceUnavailable,
            );
            ev.source_digest = source_digest(req.trusted_source.address);
            return ev;
        }

        let body_bytes = match req.body {
            BodyWindow::Complete(v) | BodyWindow::Truncated(v) => v,
            BodyWindow::Unavailable => &[],
        };
        let body_cap = overlay
            .and_then(|o| o.body_inspect_max_bytes)
            .unwrap_or_else(|| self.config.effective_body_inspect_max_bytes())
            as usize;
        let inspected_body = body_bytes
            .get(..core::cmp::min(body_bytes.len(), body_cap))
            .unwrap_or(body_bytes);

        let path_norm_res = normalize_into(
            req.path,
            &mut scratch.path_norm,
            NormalizeOptions::PATH_DECODED,
        );
        let path_canon_res = normalize_into(
            req.path,
            &mut scratch.path_canon,
            NormalizeOptions::PATH_CANONICAL,
        );
        let query_norm_res =
            normalize_into(req.query, &mut scratch.query_norm, NormalizeOptions::QUERY);
        let headers_norm_res = normalize_into(
            req.headers,
            &mut scratch.headers_norm,
            NormalizeOptions::HEADERS,
        );
        let (body_raw, body_norm) = ViewSlice::body_views(inspected_body, &mut scratch.body_norm);

        let effective_host = if !req.host.is_empty() {
            req.host
        } else {
            extract_header_value(req.headers, b"host").unwrap_or(&[])
        };
        let method = if req.method.is_empty() {
            b"GET".as_slice()
        } else {
            req.method
        };

        let views = PreparedViews {
            method,
            host: effective_host,
            entry_id: req.entry_id,
            client_ip: req.trusted_source.address,
            path_raw: ViewSlice::from_raw(req.path),
            path_norm: ViewSlice::from_normalized(
                scratch.path_norm.get(..path_norm_res.len).unwrap_or(&[]),
            ),
            path_canon: ViewSlice::from_normalized(
                scratch.path_canon.get(..path_canon_res.len).unwrap_or(&[]),
            ),
            path_canon_truncated: path_canon_res.truncated,
            query_raw: ViewSlice::from_raw(req.query),
            query_norm: ViewSlice::from_normalized(
                scratch.query_norm.get(..query_norm_res.len).unwrap_or(&[]),
            ),
            headers_raw: ViewSlice::from_raw(req.headers),
            headers_norm: ViewSlice::from_normalized(
                scratch
                    .headers_norm
                    .get(..headers_norm_res.len)
                    .unwrap_or(&[]),
            ),
            body_raw,
            body_norm,
        };

        let mut acc = MatchAccumulator::new();
        let mut skips = SkipFilter::new();

        // Phase 1: Custom rules in priority order via bucketed index.
        if let Some(short_circuit) =
            self.eval_custom_rules(&views, &policy, true, &mut acc, &mut skips)
        {
            let mut ev = short_circuit;
            ev.source_digest = source_digest(req.trusted_source.address);
            return ev;
        }

        // Phase 2: Managed rules with profile, overrides, exclusions, and anomaly scoring.
        self.eval_managed_rules(&views, &policy, None, &mut acc, &skips);

        // Phase 3: Final disposition & truncated body policy.
        let mut ev = self.finalize_evaluation(&views, &policy, req.body, &acc);
        ev.source_digest = source_digest(req.trusted_source.address);
        ev
    }

    /// Convenience helper accepting raw HTTP parts + optional JSON overlay (usable from integration tests).
    #[allow(clippy::too_many_arguments)]
    pub fn evaluate_http(
        &self,
        method: &[u8],
        path: &[u8],
        query: &[u8],
        headers: &[u8],
        host: &[u8],
        entry_id: &[u8],
        trusted_source: TrustedSource<'_>,
        body: BodyWindow<'_>,
        overlay_json: &[u8],
    ) -> Result<Evaluation, crate::ConfigDecodeError> {
        let overlay = crate::config_json::decode_entry_overlay(overlay_json)?;
        let req = RequestContext {
            method,
            path,
            query,
            headers,
            host,
            entry_id,
            trusted_source,
            body,
        };
        let mut scratch = EvalScratch::new_zeroed();
        Ok(self.evaluate_request(&req, overlay.as_ref(), &mut scratch))
    }

    /// Legacy v0.2.4 evaluation entrypoint (preserves exact API & behavior).
    pub fn evaluate(&self, request: NormalizedRequest<'_>) -> Evaluation {
        self.evaluate_with_mode(request, self.config.mode)
    }

    /// Legacy v0.2.4 evaluation entrypoint with explicit mode override.
    pub fn evaluate_with_mode(&self, request: NormalizedRequest<'_>, mode: WafMode) -> Evaluation {
        let policy = self.resolve_policy(Some(mode), None);
        if policy.mode == WafMode::Off {
            return Evaluation::off_bypass();
        }
        if !request.trusted_source.authenticated {
            let mut ev = Evaluation::visible_skip_lazy(
                policy.mode,
                DecisionReason::TrustedSourceUnavailable,
            );
            ev.source_digest = source_digest(request.trusted_source.address);
            return ev;
        }
        let mut scratch = EvalScratch::new_zeroed();
        let req = RequestContext {
            method: b"GET",
            path: request.path,
            query: request.query,
            headers: request.headers,
            host: &[],
            entry_id: &[],
            trusted_source: request.trusted_source,
            body: request.body,
        };
        let mut ev = self.evaluate_request_with_policy(&req, &policy, &mut scratch);
        ev.source_digest = source_digest(request.trusted_source.address);
        ev
    }

    fn evaluate_request_with_policy(
        &self,
        req: &RequestContext<'_>,
        policy: &EffectivePolicy<'_>,
        scratch: &mut EvalScratch,
    ) -> Evaluation {
        let body_bytes = match req.body {
            BodyWindow::Complete(v) | BodyWindow::Truncated(v) => v,
            BodyWindow::Unavailable => &[],
        };
        let body_cap = policy
            .overlay
            .and_then(|o| o.body_inspect_max_bytes)
            .unwrap_or_else(|| self.config.effective_body_inspect_max_bytes())
            as usize;
        let inspected_body = body_bytes
            .get(..core::cmp::min(body_bytes.len(), body_cap))
            .unwrap_or(body_bytes);

        let path_norm_res = normalize_into(
            req.path,
            &mut scratch.path_norm,
            NormalizeOptions::PATH_DECODED,
        );
        let path_canon_res = normalize_into(
            req.path,
            &mut scratch.path_canon,
            NormalizeOptions::PATH_CANONICAL,
        );
        let query_norm_res =
            normalize_into(req.query, &mut scratch.query_norm, NormalizeOptions::QUERY);
        let headers_norm_res = normalize_into(
            req.headers,
            &mut scratch.headers_norm,
            NormalizeOptions::HEADERS,
        );
        let (body_raw, body_norm) = ViewSlice::body_views(inspected_body, &mut scratch.body_norm);

        let effective_host = if !req.host.is_empty() {
            req.host
        } else {
            extract_header_value(req.headers, b"host").unwrap_or(&[])
        };
        let method = if req.method.is_empty() {
            b"GET".as_slice()
        } else {
            req.method
        };

        let views = PreparedViews {
            method,
            host: effective_host,
            entry_id: req.entry_id,
            client_ip: req.trusted_source.address,
            path_raw: ViewSlice::from_raw(req.path),
            path_norm: ViewSlice::from_normalized(
                scratch.path_norm.get(..path_norm_res.len).unwrap_or(&[]),
            ),
            path_canon: ViewSlice::from_normalized(
                scratch.path_canon.get(..path_canon_res.len).unwrap_or(&[]),
            ),
            path_canon_truncated: path_canon_res.truncated,
            query_raw: ViewSlice::from_raw(req.query),
            query_norm: ViewSlice::from_normalized(
                scratch.query_norm.get(..query_norm_res.len).unwrap_or(&[]),
            ),
            headers_raw: ViewSlice::from_raw(req.headers),
            headers_norm: ViewSlice::from_normalized(
                scratch
                    .headers_norm
                    .get(..headers_norm_res.len)
                    .unwrap_or(&[]),
            ),
            body_raw,
            body_norm,
        };

        let mut acc = MatchAccumulator::new();
        let mut skips = SkipFilter::new();
        if let Some(short_circuit) =
            self.eval_custom_rules(&views, policy, true, &mut acc, &mut skips)
        {
            return short_circuit;
        }
        self.eval_managed_rules(&views, policy, None, &mut acc, &skips);
        self.finalize_evaluation(&views, policy, req.body, &acc)
    }

    /// Legacy v0.2.4 two-pass non-body evaluation (used by existing `lib.rs`).
    #[allow(clippy::too_many_arguments)]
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
        let policy = self.resolve_policy(Some(mode), None);
        if policy.mode == WafMode::Off {
            return Evaluation::off_bypass();
        }
        if !trusted_source_authenticated {
            return Evaluation::visible_skip_lazy(
                policy.mode,
                DecisionReason::TrustedSourceUnavailable,
            );
        }
        let path_norm_res = normalize_into(path, path_scratch, NormalizeOptions::PATH_DECODED);
        let mut canon_buf = [0_u8; PATH_SCRATCH_BYTES];
        let canon_res = normalize_into(path, &mut canon_buf, NormalizeOptions::PATH_CANONICAL);
        let path_canon_slice = canon_buf.get(..canon_res.len).unwrap_or(&[]);
        let query_norm_res = normalize_into(query, query_scratch, NormalizeOptions::QUERY);
        let headers_norm_res = normalize_into(headers, headers_scratch, NormalizeOptions::HEADERS);

        let effective_host = extract_header_value(headers, b"host").unwrap_or(&[]);

        let views = PreparedViews {
            method: b"GET",
            host: effective_host,
            entry_id: &[],
            client_ip: &[],
            path_raw: ViewSlice::from_raw(path),
            path_norm: ViewSlice::from_normalized(
                path_scratch.get(..path_norm_res.len).unwrap_or(&[]),
            ),
            path_canon: ViewSlice::from_normalized(path_canon_slice),
            path_canon_truncated: canon_res.truncated,
            query_raw: ViewSlice::from_raw(query),
            query_norm: ViewSlice::from_normalized(
                query_scratch.get(..query_norm_res.len).unwrap_or(&[]),
            ),
            headers_raw: ViewSlice::from_raw(headers),
            headers_norm: ViewSlice::from_normalized(
                headers_scratch.get(..headers_norm_res.len).unwrap_or(&[]),
            ),
            body_raw: ViewSlice::EMPTY,
            body_norm: ViewSlice::EMPTY,
        };

        let mut acc = MatchAccumulator::new();
        let mut skips = SkipFilter::new();
        if let Some(short_circuit) =
            self.eval_custom_rules(&views, &policy, false, &mut acc, &mut skips)
        {
            return short_circuit;
        }
        self.eval_managed_rules(&views, &policy, Some(false), &mut acc, &skips);

        if acc.total_score >= policy.threshold {
            return build_matched_evaluation(&policy, &acc);
        }
        if acc.custom_observe_hit {
            return build_custom_observe_evaluation(&policy, &acc);
        }
        if self.requires_body_internal(
            path,
            path_canon_slice,
            canon_res.truncated,
            b"GET",
            effective_host,
            &[],
            &policy,
        ) {
            return Evaluation::visible_skip_lazy(policy.mode, DecisionReason::BodyWindowSkipped);
        }
        Evaluation::clean_with_mode(policy.mode, acc.total_score, acc.deny_score)
    }

    /// Legacy v0.2.4 two-pass body evaluation (used by existing `lib.rs`).
    pub fn evaluate_body_with_mode(
        &self,
        path: &[u8],
        body: BodyWindow<'_>,
        mode: WafMode,
        body_scratch: &mut [u8],
    ) -> Evaluation {
        let policy = self.resolve_policy(Some(mode), None);
        if policy.mode == WafMode::Off {
            return Evaluation::off_bypass();
        }
        let body_bytes = match body {
            BodyWindow::Complete(value) | BodyWindow::Truncated(value) => value,
            BodyWindow::Unavailable => &[],
        };
        let mut acc = MatchAccumulator::new();
        let mut skips = SkipFilter::new();
        let mut canon_buf = [0_u8; PATH_SCRATCH_BYTES];
        let canon_res = normalize_into(path, &mut canon_buf, NormalizeOptions::PATH_CANONICAL);
        let path_canon_slice = canon_buf.get(..canon_res.len).unwrap_or(&[]);

        if !body_bytes.is_empty() {
            let (body_raw, body_norm) = ViewSlice::body_views(body_bytes, body_scratch);
            let views = PreparedViews {
                method: b"POST",
                host: &[],
                entry_id: &[],
                client_ip: &[],
                path_raw: ViewSlice::from_raw(path),
                path_norm: ViewSlice::from_raw(path),
                path_canon: ViewSlice::from_normalized(path_canon_slice),
                path_canon_truncated: canon_res.truncated,
                query_raw: ViewSlice::EMPTY,
                query_norm: ViewSlice::EMPTY,
                headers_raw: ViewSlice::EMPTY,
                headers_norm: ViewSlice::EMPTY,
                body_raw,
                body_norm,
            };
            if let Some(short_circuit) =
                self.eval_custom_rules(&views, &policy, true, &mut acc, &mut skips)
            {
                return short_circuit;
            }
            self.eval_managed_rules(&views, &policy, Some(true), &mut acc, &skips);
            if acc.total_score >= policy.threshold {
                return build_matched_evaluation(&policy, &acc);
            }
            if acc.custom_observe_hit {
                return build_custom_observe_evaluation(&policy, &acc);
            }
        }
        if !matches!(body, BodyWindow::Complete(_)) {
            return handle_truncated_body(&policy, acc.total_score, acc.deny_score);
        }
        Evaluation::clean_with_mode(policy.mode, acc.total_score, acc.deny_score)
    }

    pub fn requires_body_for_request(
        &self,
        path: &[u8],
        method: &[u8],
        host: &[u8],
        entry_id: &[u8],
        overlay: Option<&EntryOverlay>,
    ) -> bool {
        let policy = self.resolve_policy(None, overlay);
        if policy.mode == WafMode::Off {
            return false;
        }
        let mut canon_buf = [0_u8; PATH_SCRATCH_BYTES];
        let canon_res = normalize_into(path, &mut canon_buf, NormalizeOptions::PATH_CANONICAL);
        let canon = canon_buf.get(..canon_res.len).unwrap_or(&[]);
        self.requires_body_internal(
            path,
            canon,
            canon_res.truncated,
            method,
            host,
            entry_id,
            &policy,
        )
    }

    #[allow(clippy::too_many_arguments)]
    fn requires_body_internal(
        &self,
        raw_path: &[u8],
        canon_path: &[u8],
        path_canon_truncated: bool,
        method: &[u8],
        host: &[u8],
        entry_id: &[u8],
        policy: &EffectivePolicy<'_>,
    ) -> bool {
        for &idx in MANAGED_BODY_INDICES {
            let Some(rule) = MANAGED_RULES.get(idx as usize) else {
                continue;
            };
            if self.managed_rule_effective_mode(idx as usize, rule, policy) == OverrideMode::Off {
                continue;
            }
            if !self.is_excluded(
                rule.id.as_bytes(),
                rule.category,
                raw_path,
                canon_path,
                path_canon_truncated,
                method,
                host,
                entry_id,
            ) {
                return true;
            }
        }
        let arena = self.config.arena();
        if !arena.custom_index.body_rules.is_empty() {
            let mb = method_bucket(method);
            let Some(method_set) = arena.custom_index.method_buckets.get(mb) else {
                return false;
            };
            let candidates = arena.custom_index.body_rules.and_with(method_set);
            for (word_idx, &word) in candidates.words.iter().enumerate() {
                let mut w = word;
                while w != 0 {
                    let bit = w.trailing_zeros() as usize;
                    w &= w - 1;
                    let rank = (word_idx << 6) | bit;
                    let Some(&rule_idx) = arena.custom_index.rank_to_rule.get(rank) else {
                        continue;
                    };
                    let Some(rule) = arena.custom_rules.get(rule_idx as usize) else {
                        continue;
                    };
                    let rid = arena.strings.get(rule.id);
                    if !self.is_excluded(
                        rid,
                        Category::Custom,
                        raw_path,
                        canon_path,
                        path_canon_truncated,
                        method,
                        host,
                        entry_id,
                    ) {
                        return true;
                    }
                }
            }
        }
        false
    }

    /// Evaluate indexed custom rules in strict priority order.
    /// Returns `Some(Evaluation)` when a rule short-circuits (`AllowSkip` all or `Deny`).
    fn eval_custom_rules(
        &self,
        views: &PreparedViews<'_>,
        policy: &EffectivePolicy<'_>,
        include_body: bool,
        acc: &mut MatchAccumulator,
        skips: &mut SkipFilter,
    ) -> Option<Evaluation> {
        let arena = self.config.arena();
        if arena.custom_index.enabled_count == 0 {
            return None;
        }
        let candidates = arena.custom_index.candidates_for_request(
            views.method,
            views.path_raw.bytes,
            views.path_canon.bytes,
        );
        if candidates.is_empty() {
            return None;
        }

        for (word_idx, &word) in candidates.words.iter().enumerate() {
            let mut w = word;
            while w != 0 {
                let bit = w.trailing_zeros() as usize;
                w &= w - 1;
                let rank = (word_idx << 6) | bit;
                let Some(&rule_idx) = arena.custom_index.rank_to_rule.get(rank) else {
                    continue;
                };
                let Some(rule) = arena.custom_rules.get(rule_idx as usize) else {
                    continue;
                };
                if !include_body && rule.uses_body {
                    continue;
                }
                let rid = arena.strings.get(rule.id);
                if skips.is_skipped(rid, Category::Custom) {
                    continue;
                }
                let Some((matched_field, sample)) = self.eval_custom_rule_conditions(rule, views)
                else {
                    continue;
                };
                if self.is_excluded(
                    rid,
                    Category::Custom,
                    views.path_raw.bytes,
                    views.path_canon.bytes,
                    views.path_canon_truncated,
                    views.method,
                    views.host,
                    views.entry_id,
                ) {
                    continue;
                }

                match rule.action {
                    RuleAction::AllowSkip => {
                        let skip_rid = arena.strings.get(rule.skip_rule_id);
                        if rule.skip_group_mask == 0 && skip_rid.is_empty() {
                            return Some(Evaluation::clean_with_mode(
                                policy.mode,
                                acc.total_score,
                                0,
                            ));
                        }
                        skips.add(rule.skip_group_mask, skip_rid);
                    }
                    RuleAction::Deny => {
                        let score = if rule.score > 0 {
                            u16::from(rule.score)
                        } else {
                            policy.threshold
                        };
                        acc.record_hit(
                            rid,
                            Category::Custom,
                            matched_field.as_str(),
                            score,
                            true,
                            sample,
                        );
                        let mut ev = build_matched_evaluation(policy, acc);
                        // Ensure primary ID is this direct-deny custom rule.
                        ev.rule_id = FixedBytes::from_truncated(rid);
                        ev.category = Category::Custom;
                        ev.target_name = matched_field.as_str();
                        ev.matched_sample = sample;
                        return Some(ev);
                    }
                    RuleAction::Observe => {
                        if !acc.custom_observe_hit {
                            acc.custom_observe_hit = true;
                            acc.custom_observe_id = FixedBytes::from_truncated(rid);
                            acc.custom_observe_target = matched_field.as_str();
                            acc.custom_observe_sample = sample;
                        }
                        if acc.hit_count < MAX_MATCHED_RULE_IDS {
                            acc.rule_ids.push_csv(rid);
                            acc.hit_count += 1;
                        }
                    }
                    RuleAction::Score => {
                        let score = if rule.score > 0 {
                            u16::from(rule.score)
                        } else {
                            5
                        };
                        acc.record_hit(
                            rid,
                            Category::Custom,
                            matched_field.as_str(),
                            score,
                            true,
                            sample,
                        );
                    }
                }
            }
        }
        None
    }

    fn eval_custom_rule_conditions(
        &self,
        rule: &CompiledCustomRule,
        views: &PreparedViews<'_>,
    ) -> Option<(CondField, FixedBytes<160>)> {
        let start = rule.cond_start as usize;
        let count = rule.cond_count as usize;
        let mut first_hit: Option<(CondField, FixedBytes<160>)> = None;

        let arena = self.config.arena();
        for ci in start..start + count {
            let Some(cond) = arena.conditions.get(ci) else {
                break;
            };
            let res = self.eval_single_condition(cond, views);
            let matched = if cond.negate {
                res.is_none()
            } else {
                res.is_some()
            };
            if matched && first_hit.is_none() {
                let sample = res.unwrap_or(FixedBytes::EMPTY);
                first_hit = Some((cond.field, sample));
            }
            if rule.logic_all && !matched {
                return None;
            }
            if !rule.logic_all && matched {
                return first_hit;
            }
        }

        if rule.logic_all { first_hit } else { None }
    }

    fn eval_single_condition(
        &self,
        cond: &CompiledCondition,
        views: &PreparedViews<'_>,
    ) -> Option<FixedBytes<160>> {
        let arena = self.config.arena();
        // Fast CIDR evaluation for IP field.
        if cond.op == CondOp::Cidr {
            if cond.field != CondField::Ip || views.client_ip.is_empty() {
                return None;
            }
            return if arena.cidrs.matches(cond.aux_idx, views.client_ip) {
                Some(sanitize_sample(
                    views.client_ip,
                    0,
                    views.client_ip.len(),
                    false,
                ))
            } else {
                None
            };
        }

        // Handle Header / Cookie / UserAgent across ALL matching RAW header lines FIRST
        // (preventing `%0a`/`&#10;` newline injection from spoofing headers), then normalize
        // each matched value individually with `preserve_newlines: false` unless `raw_view`.
        if matches!(
            cond.field,
            CondField::Header | CondField::Cookie | CondField::UserAgent
        ) {
            let target_hname = match cond.field {
                CondField::Header => arena.strings.get(cond.header_name),
                CondField::Cookie => b"cookie".as_slice(),
                CondField::UserAgent => b"user-agent".as_slice(),
                _ => &[],
            };
            let sensitive =
                cond.field == CondField::Cookie || is_sensitive_header_name(target_hname);
            let raw_headers = views.headers_raw.bytes;
            let mut val_norm_buf = [0_u8; 4096];
            let mut found_any = false;
            let mut start = 0_usize;
            while start < raw_headers.len() {
                let mut end = start;
                while end < raw_headers.len() && raw_headers.get(end) != Some(&b'\n') {
                    end += 1;
                }
                let mut line = raw_headers.get(start..end).unwrap_or(&[]);
                if line.ends_with(b"\r") {
                    line = line.get(..line.len() - 1).unwrap_or(&[]);
                }
                if let Some(colon) = line.iter().position(|&b| b == b':') {
                    let hname = trim_hws(line.get(..colon).unwrap_or(&[]));
                    if hname.eq_ignore_ascii_case(target_hname) {
                        found_any = true;
                        let raw_val = trim_hws(line.get(colon + 1..).unwrap_or(&[]));
                        let (view, val_slice) = if cond.raw_view {
                            (ViewSlice::from_raw(raw_val), raw_val)
                        } else {
                            let res = normalize_into(
                                raw_val,
                                &mut val_norm_buf,
                                NormalizeOptions::HEADER_VALUE,
                            );
                            let s = val_norm_buf.get(..res.len).unwrap_or(&[]);
                            (ViewSlice::from_normalized(s), s)
                        };
                        if let Some((ms, me)) = eval_condition_op(arena, cond, view) {
                            let sample = if sensitive {
                                FixedBytes::from_truncated(b"[REDACTED]")
                            } else {
                                sanitize_sample(val_slice, ms, me, false)
                            };
                            return Some(sample);
                        }
                    }
                }
                start = if end < raw_headers.len() {
                    end + 1
                } else {
                    end
                };
            }
            if !found_any {
                if let Some((ms, me)) = eval_condition_op(arena, cond, ViewSlice::EMPTY) {
                    let sample = if sensitive {
                        FixedBytes::from_truncated(b"[REDACTED]")
                    } else {
                        sanitize_sample(&[], ms, me, false)
                    };
                    return Some(sample);
                }
            }
            return None;
        }

        // Handle URI (path + '?' + query) using a small stack buffer when needed.
        let mut uri_buf = [0_u8; 4096];
        let view = match cond.field {
            CondField::Path => {
                if cond.raw_view {
                    views.path_raw
                } else if cond.op == CondOp::Equals || cond.op == CondOp::Prefix {
                    views.path_canon
                } else {
                    views.path_norm
                }
            }
            CondField::Query => {
                if cond.raw_view {
                    views.query_raw
                } else {
                    views.query_norm
                }
            }
            CondField::Uri => {
                let p = if cond.raw_view {
                    views.path_raw.bytes
                } else {
                    views.path_norm.bytes
                };
                let q = if cond.raw_view {
                    views.query_raw.bytes
                } else {
                    views.query_norm.bytes
                };
                let len = build_uri(p, q, &mut uri_buf);
                let uri_slice = uri_buf.get(..len).unwrap_or(&[]);
                if cond.raw_view {
                    ViewSlice::from_raw(uri_slice)
                } else {
                    ViewSlice::from_normalized(uri_slice)
                }
            }
            CondField::Headers => {
                if cond.raw_view {
                    views.headers_raw
                } else {
                    views.headers_norm
                }
            }
            CondField::Body => {
                if cond.raw_view {
                    views.body_raw
                } else {
                    views.body_norm
                }
            }
            CondField::Method => ViewSlice::from_raw(views.method),
            CondField::Host => ViewSlice::from_raw(views.host),
            CondField::Ip => ViewSlice::from_raw(views.client_ip),
            CondField::Header | CondField::Cookie | CondField::UserAgent => return None,
        };

        let range = eval_condition_op(arena, cond, view)?;
        let sample = sanitize_sample(
            view.bytes,
            range.0,
            range.1,
            cond.field == CondField::Headers,
        );
        Some(sample)
    }

    /// Evaluate managed rules (`body_filter`: `None` = all, `Some(false)` = non-body, `Some(true)` = body).
    fn eval_managed_rules(
        &self,
        views: &PreparedViews<'_>,
        policy: &EffectivePolicy<'_>,
        body_filter: Option<bool>,
        acc: &mut MatchAccumulator,
        skips: &SkipFilter,
    ) {
        let count = match body_filter {
            None => MANAGED_RULES.len(),
            Some(false) => MANAGED_NON_BODY_INDICES.len(),
            Some(true) => MANAGED_BODY_INDICES.len(),
        };

        for pos in 0..count {
            let rule_idx = match body_filter {
                None => pos,
                Some(false) => match MANAGED_NON_BODY_INDICES.get(pos) {
                    Some(&i) => i as usize,
                    None => break,
                },
                Some(true) => match MANAGED_BODY_INDICES.get(pos) {
                    Some(&i) => i as usize,
                    None => break,
                },
            };
            let Some(rule) = MANAGED_RULES.get(rule_idx) else {
                continue;
            };
            let eff_mode = self.managed_rule_effective_mode(rule_idx, rule, policy);
            if eff_mode == OverrideMode::Off {
                continue;
            }
            if skips.is_skipped(rule.id.as_bytes(), rule.category) {
                continue;
            }
            let effective_mask = match body_filter {
                None => rule.target_mask,
                Some(false) => rule.target_mask & !TARGET_MASK_BODY,
                Some(true) => rule.target_mask & TARGET_MASK_BODY,
            };
            if effective_mask == 0 {
                continue;
            }

            let Some((target_name, sample)) = match_managed_rule(rule, effective_mask, views)
            else {
                continue;
            };
            if self.is_excluded(
                rule.id.as_bytes(),
                rule.category,
                views.path_raw.bytes,
                views.path_canon.bytes,
                views.path_canon_truncated,
                views.method,
                views.host,
                views.entry_id,
            ) {
                continue;
            }

            let score = self.managed_rule_effective_score(rule_idx, rule);
            let deny_eligible = eff_mode != OverrideMode::Observe;
            acc.record_hit(
                rule.id.as_bytes(),
                rule.category,
                target_name,
                score,
                deny_eligible,
                sample,
            );
            // Stop scanning once threshold is met and we have collected rich telemetry (up to 8 IDs).
            if acc.total_score >= policy.threshold && acc.hit_count >= 8 {
                break;
            }
        }
    }

    #[inline]
    fn managed_rule_effective_mode(
        &self,
        rule_idx: usize,
        rule: &ManagedRule,
        policy: &EffectivePolicy<'_>,
    ) -> OverrideMode {
        // 1. Entry overlay disabled category.
        if let Some(ov) = policy.overlay {
            if (ov.disabled_groups_mask & rule.category.bit()) != 0 {
                return OverrideMode::Off;
            }
        }
        let arena = self.config.arena();
        // 2. Global per-rule override.
        if let Some(ro) = arena.rule_overrides.get(rule_idx) {
            if ro.mode != OverrideMode::Inherit {
                return ro.mode;
            }
        }
        // 3. Global group override.
        let group_ov = arena
            .group_overrides
            .get(rule.category as usize)
            .copied()
            .unwrap_or(OverrideMode::Inherit);
        if group_ov == OverrideMode::Off {
            return OverrideMode::Off;
        }
        // 4. Profile gate (unless group explicitly forced active with Deny/Observe).
        if group_ov == OverrideMode::Inherit && !policy.profile.allows_rule(rule.min_profile) {
            return OverrideMode::Off;
        }
        group_ov
    }

    #[inline]
    fn managed_rule_effective_score(&self, rule_idx: usize, rule: &ManagedRule) -> u16 {
        if let Some(ro) = self.config.arena().rule_overrides.get(rule_idx) {
            if ro.score > 0 {
                return u16::from(ro.score);
            }
        }
        u16::from(rule.score)
    }

    #[allow(clippy::too_many_arguments)]
    fn is_excluded(
        &self,
        rule_id: &[u8],
        category: Category,
        raw_path: &[u8],
        canon_path: &[u8],
        path_canon_truncated: bool,
        method: &[u8],
        host: &[u8],
        entry_id: &[u8],
    ) -> bool {
        let mb_bit = method_bit(method);

        // Check global exclusions via O(1) hash bucket for exact `rule_id`.
        let arena = self.config.arena();
        if arena.exclusion_count > 0 {
            let mut head = arena.exclusion_index.head_for_rule(rule_id);
            while head != 0 {
                let idx = (head - 1) as usize;
                let Some(excl) = arena.exclusions.get(idx) else {
                    break;
                };
                if exclusion_matches(
                    excl,
                    &arena.strings,
                    rule_id,
                    category,
                    raw_path,
                    canon_path,
                    path_canon_truncated,
                    mb_bit,
                    host,
                    entry_id,
                ) {
                    return true;
                }
                head = arena.exclusion_index.next_for_rule(idx);
            }
            for &idx in arena.exclusion_index.group_or_all_slice() {
                let Some(excl) = arena.exclusions.get(idx as usize) else {
                    continue;
                };
                if exclusion_matches(
                    excl,
                    &arena.strings,
                    rule_id,
                    category,
                    raw_path,
                    canon_path,
                    path_canon_truncated,
                    mb_bit,
                    host,
                    entry_id,
                ) {
                    return true;
                }
            }
        }

        false
    }

    fn finalize_evaluation(
        &self,
        views: &PreparedViews<'_>,
        policy: &EffectivePolicy<'_>,
        body: BodyWindow<'_>,
        acc: &MatchAccumulator,
    ) -> Evaluation {
        if acc.total_score >= policy.threshold {
            return build_matched_evaluation(policy, acc);
        }
        if acc.custom_observe_hit {
            return build_custom_observe_evaluation(policy, acc);
        }
        if !matches!(body, BodyWindow::Complete(_))
            && self.requires_body_internal(
                views.path_raw.bytes,
                views.path_canon.bytes,
                views.path_canon_truncated,
                views.method,
                views.host,
                views.entry_id,
                policy,
            )
        {
            return handle_truncated_body(policy, acc.total_score, acc.deny_score);
        }
        Evaluation::clean_with_mode(policy.mode, acc.total_score, acc.deny_score)
    }
}

fn build_matched_evaluation(policy: &EffectivePolicy<'_>, acc: &MatchAccumulator) -> Evaluation {
    let deny = policy.mode == WafMode::Deny && acc.any_deny_eligible;
    Evaluation {
        action: if deny {
            PolicyAction::Deny
        } else {
            PolicyAction::Observe
        },
        status_code: if deny { policy.block_status_code } else { 0 },
        reason: DecisionReason::RuleMatched,
        source_digest: 0,
        effective_mode: policy.mode,
        category: acc.primary_category,
        target_name: acc.primary_target,
        score: acc.total_score,
        deny_score: acc.deny_score,
        rule_id: acc.primary_rule_id,
        rule_ids: acc.rule_ids,
        matched_sample: acc.primary_sample,
        block_message: if deny {
            FixedBytes::from_truncated(policy.block_message)
        } else {
            FixedBytes::EMPTY
        },
    }
}

fn build_custom_observe_evaluation(
    policy: &EffectivePolicy<'_>,
    acc: &MatchAccumulator,
) -> Evaluation {
    Evaluation {
        action: PolicyAction::Observe,
        status_code: 0,
        reason: DecisionReason::RuleMatched,
        source_digest: 0,
        effective_mode: policy.mode,
        category: Category::Custom,
        target_name: acc.custom_observe_target,
        score: acc.total_score,
        deny_score: acc.deny_score,
        rule_id: acc.custom_observe_id,
        rule_ids: acc.rule_ids,
        matched_sample: acc.custom_observe_sample,
        block_message: FixedBytes::EMPTY,
    }
}

fn handle_truncated_body(policy: &EffectivePolicy<'_>, score: u16, deny_score: u16) -> Evaluation {
    match policy.truncated_action {
        TruncatedBodyAction::AllowSilent => {
            Evaluation::clean_with_mode(policy.mode, score, deny_score)
        }
        TruncatedBodyAction::ObserveSkip => {
            let mut ev =
                Evaluation::visible_skip_lazy(policy.mode, DecisionReason::BodyWindowSkipped);
            ev.target_name = "body";
            ev.score = score;
            ev.deny_score = deny_score;
            ev
        }
        TruncatedBodyAction::Deny => {
            let deny = policy.mode == WafMode::Deny;
            let mut ids = FixedBytes::EMPTY;
            ids.push_csv(b"waf-body-truncated");
            Evaluation {
                action: if deny {
                    PolicyAction::Deny
                } else {
                    PolicyAction::Observe
                },
                status_code: if deny { policy.block_status_code } else { 0 },
                reason: DecisionReason::BodyTruncatedDenied,
                source_digest: 0,
                effective_mode: policy.mode,
                category: Category::ProtocolAnomaly,
                target_name: "body",
                score,
                deny_score,
                rule_id: FixedBytes::from_truncated(b"waf-body-truncated"),
                rule_ids: ids,
                matched_sample: FixedBytes::EMPTY,
                block_message: if deny {
                    FixedBytes::from_truncated(policy.block_message)
                } else {
                    FixedBytes::EMPTY
                },
            }
        }
    }
}

fn eval_condition_op(
    arena: &PreparedArena,
    cond: &CompiledCondition,
    view: ViewSlice<'_>,
) -> Option<(usize, usize)> {
    let expected = arena.strings.get(cond.value);
    match cond.op {
        CondOp::Contains => {
            let pos = view.find_literal_mask64(expected, cond.num_or_mask64)?;
            Some((pos, pos + expected.len()))
        }
        CondOp::Equals => {
            if view.bytes.len() == expected.len() && eq_ignore_ascii_lower(view.bytes, expected) {
                Some((0, view.bytes.len()))
            } else {
                None
            }
        }
        CondOp::Prefix => {
            if view
                .bytes
                .get(..expected.len())
                .is_some_and(|head| eq_ignore_ascii_lower(head, expected))
            {
                Some((0, expected.len()))
            } else {
                None
            }
        }
        CondOp::Suffix => {
            if view.bytes.len() >= expected.len() {
                let start = view.bytes.len() - expected.len();
                if view
                    .bytes
                    .get(start..)
                    .is_some_and(|tail| eq_ignore_ascii_lower(tail, expected))
                {
                    Some((start, view.bytes.len()))
                } else {
                    None
                }
            } else {
                None
            }
        }
        CondOp::Glob => {
            if glob_match(expected, view.bytes) {
                Some((0, core::cmp::min(view.bytes.len(), 160)))
            } else {
                None
            }
        }
        CondOp::Regex => arena.regexes.find_first(cond.aux_idx, view.bytes),
        CondOp::Gt => {
            let lhs = parse_numeric_or_len(view.bytes)?;
            let rhs = cond.num_or_mask64 as i64;
            if lhs > rhs {
                Some((0, view.bytes.len()))
            } else {
                None
            }
        }
        CondOp::Lt => {
            let lhs = parse_numeric_or_len(view.bytes)?;
            let rhs = cond.num_or_mask64 as i64;
            if lhs < rhs {
                Some((0, view.bytes.len()))
            } else {
                None
            }
        }
        CondOp::Cidr => None,
    }
}

#[allow(clippy::too_many_arguments)]
fn exclusion_matches(
    excl: &CompiledExclusion,
    pool: &StringPool,
    rule_id: &[u8],
    category: Category,
    _raw_path: &[u8],
    canon_path: &[u8],
    path_canon_truncated: bool,
    method_bit_val: u16,
    host: &[u8],
    entry_id: &[u8],
) -> bool {
    if !excl.is_enabled() {
        return false;
    }
    if (excl.flags & EXCL_FLAG_ALL_RULES) == 0 {
        let mut rule_matched = false;
        if !excl.rule_id.is_empty() && pool.get(excl.rule_id) == rule_id {
            rule_matched = true;
        }
        if excl.group_mask != 0 && (excl.group_mask & category.bit()) != 0 {
            rule_matched = true;
        }
        if !rule_matched {
            return false;
        }
    }
    if excl.method_mask != 0 && (excl.method_mask & method_bit_val) == 0 {
        return false;
    }
    if !excl.path.is_empty() {
        if path_canon_truncated {
            return false;
        }
        let p = pool.get(excl.path);
        let exact = (excl.flags & EXCL_FLAG_EXACT_PATH) != 0;
        let path_ok = if exact {
            canon_path == p
        } else {
            canon_path.starts_with(p)
        };
        if !path_ok {
            return false;
        }
    }
    if !excl.entry_id.is_empty() && pool.get(excl.entry_id) != entry_id {
        return false;
    }
    if !excl.host.is_empty() && !eq_ignore_ascii_lower(host, pool.get(excl.host)) {
        return false;
    }
    true
}

fn match_managed_rule(
    rule: &ManagedRule,
    target_mask: u8,
    views: &PreparedViews<'_>,
) -> Option<(&'static str, FixedBytes<160>)> {
    if (target_mask & TARGET_MASK_PATH) != 0 {
        if let Some((view, s, e)) = match_managed_on_target(
            rule,
            views.path_raw,
            views.path_norm,
            Some(views.path_canon),
        ) {
            return Some(("path", sanitize_sample(view.bytes, s, e, false)));
        }
    }
    if (target_mask & TARGET_MASK_QUERY) != 0 {
        if let Some((view, s, e)) =
            match_managed_on_target(rule, views.query_raw, views.query_norm, None)
        {
            return Some(("query", sanitize_sample(view.bytes, s, e, false)));
        }
    }
    if (target_mask & TARGET_MASK_HEADERS) != 0 {
        if let Some((view, s, e)) =
            match_managed_on_target(rule, views.headers_raw, views.headers_norm, None)
        {
            return Some(("headers", sanitize_sample(view.bytes, s, e, true)));
        }
    }
    if (target_mask & TARGET_MASK_BODY) != 0 {
        if let Some((view, s, e)) =
            match_managed_on_target(rule, views.body_raw, views.body_norm, None)
        {
            return Some(("body", sanitize_sample(view.bytes, s, e, false)));
        }
    }
    if (target_mask & TARGET_MASK_METHOD) != 0 {
        let mv = ViewSlice::from_raw(views.method);
        if let Some((s, e)) = run_managed_matcher(rule, mv) {
            return Some(("method", sanitize_sample(mv.bytes, s, e, false)));
        }
    }
    None
}

fn match_managed_on_target<'a>(
    rule: &ManagedRule,
    raw: ViewSlice<'a>,
    norm: ViewSlice<'a>,
    canon: Option<ViewSlice<'a>>,
) -> Option<(ViewSlice<'a>, usize, usize)> {
    match rule.view {
        InspectView::Raw => run_managed_matcher(rule, raw).map(|(s, e)| (raw, s, e)),
        InspectView::Normalized => run_managed_matcher(rule, norm).map(|(s, e)| (norm, s, e)),
        InspectView::Canonical => {
            let v = canon.unwrap_or(norm);
            run_managed_matcher(rule, v).map(|(s, e)| (v, s, e))
        }
        InspectView::Both => {
            if let Some((s, e)) = run_managed_matcher(rule, raw) {
                return Some((raw, s, e));
            }
            if let Some((s, e)) = run_managed_matcher(rule, norm) {
                return Some((norm, s, e));
            }
            if let Some(c) = canon {
                if let Some((s, e)) = run_managed_matcher(rule, c) {
                    return Some((c, s, e));
                }
            }
            None
        }
    }
}

fn find_stem(view: ViewSlice<'_>, stem: &[u8], next: Option<&regex::CharClass>) -> Option<usize> {
    // Stems are lowercase ASCII by construction, as is the view's presence mask.
    let first = *stem.first()?;
    let mask = if first < 64 {
        view.mask_lo
    } else {
        view.mask_hi
    };
    if mask & (1_u64 << (first & 63)) == 0 {
        return None;
    }
    // On long inputs, checking the rest of this short stem against the
    // existing mask costs less than scanning the view for each alternative.
    if view.bytes.len() >= 128 && stem.len() > 1 {
        let (lo, hi) = ascii_mask(stem);
        if view.mask_lo & lo != lo || view.mask_hi & hi != hi {
            return None;
        }
    }
    let mut offset = 0;
    loop {
        let remaining = view.bytes.get(offset..)?;
        let pos = offset
            + if view.lowered {
                find_bytes(remaining, stem)?
            } else {
                find_bytes_ascii_fold(remaining, stem)?
            };
        let Some(required) = next else {
            return Some(pos);
        };
        if required.contains(*view.bytes.get(pos + stem.len())?) {
            return Some(pos);
        }
        // Later candidates can overlap the rejected one.
        offset = pos + 1;
    }
}

#[inline]
fn run_managed_matcher(rule: &ManagedRule, view: ViewSlice<'_>) -> Option<(usize, usize)> {
    if view.bytes.is_empty() {
        return None;
    }
    match rule.matcher {
        ManagedMatcher::Literal(needle) => {
            let start = view.find_literal(needle, rule.mask_lo, rule.mask_hi)?;
            Some((start, start + needle.len()))
        }
        ManagedMatcher::Tokens(tokens) => view.find_tokens(tokens, rule.mask_lo, rule.mask_hi),
        ManagedMatcher::Regex {
            inst_start,
            inst_len,
            class_start,
            class_len,
            start_anchored,
            start_bytes,
            empty_match_possible,
            start_mask_lo,
            start_mask_hi,
            prefilter_any,
            prefilter_is_prefix,
            prefilter_next,
        } => {
            // 1. O(1) required ASCII character mask check (provably required by every match).
            if (view.mask_lo & rule.mask_lo) != rule.mask_lo
                || (view.mask_hi & rule.mask_hi) != rule.mask_hi
            {
                return None;
            }
            // 2. O(1) start-byte presence check when every start byte is ASCII.
            if (start_mask_lo | start_mask_hi) != 0
                && (view.mask_lo & start_mask_lo) == 0
                && (view.mask_hi & start_mask_hi) == 0
            {
                return None;
            }
            // 3. Fast SWAR literal prefilter (100% sound: every match must contain one stem).
            let mut initial_pos = 0_usize;
            if !prefilter_any.is_empty() {
                let hit_pos = prefilter_any
                    .iter()
                    .find_map(|stem| find_stem(view, stem, prefilter_next))?;
                if prefilter_is_prefix && prefilter_any.len() == 1 {
                    initial_pos = hit_pos;
                }
            }
            let insts = MANAGED_REGEX_INSTS.get(inst_start..inst_start + inst_len)?;
            let classes = MANAGED_REGEX_CLASSES.get(class_start..class_start + class_len)?;
            regex::eval_find_first_with_start(
                insts,
                classes,
                start_anchored,
                &start_bytes,
                empty_match_possible,
                view.bytes,
                initial_pos,
            )
        }
    }
}

fn build_uri(path: &[u8], query: &[u8], out: &mut [u8]) -> usize {
    let p_len = core::cmp::min(path.len(), out.len());
    if let (Some(dst), Some(src)) = (out.get_mut(..p_len), path.get(..p_len)) {
        copy_slice(dst, src);
    }
    let mut len = p_len;
    if !query.is_empty() && len + 1 < out.len() {
        if let Some(slot) = out.get_mut(len) {
            *slot = b'?';
            len += 1;
        }
        let q_len = core::cmp::min(query.len(), out.len().saturating_sub(len));
        if let (Some(dst), Some(src)) = (out.get_mut(len..len + q_len), query.get(..q_len)) {
            copy_slice(dst, src);
            len += q_len;
        }
    }
    len
}

fn extract_header_value<'a>(headers: &'a [u8], name: &[u8]) -> Option<&'a [u8]> {
    if headers.is_empty() || name.is_empty() {
        return None;
    }
    let mut start = 0_usize;
    while start < headers.len() {
        let mut end = start;
        while end < headers.len() && headers.get(end) != Some(&b'\n') {
            end += 1;
        }
        let mut line = headers.get(start..end).unwrap_or(&[]);
        if line.ends_with(b"\r") {
            line = line.get(..line.len() - 1).unwrap_or(&[]);
        }
        if let Some(colon) = line.iter().position(|&b| b == b':') {
            let hname = trim_hws(line.get(..colon).unwrap_or(&[]));
            if hname.eq_ignore_ascii_case(name) {
                return Some(trim_hws(line.get(colon + 1..).unwrap_or(&[])));
            }
        }
        start = if end < headers.len() { end + 1 } else { end };
    }
    None
}

fn is_sensitive_header_name(name: &[u8]) -> bool {
    name.eq_ignore_ascii_case(b"authorization")
        || name.eq_ignore_ascii_case(b"proxy-authorization")
        || name.eq_ignore_ascii_case(b"cookie")
        || name.eq_ignore_ascii_case(b"set-cookie")
        || name.eq_ignore_ascii_case(b"x-api-key")
        || name.eq_ignore_ascii_case(b"x-auth-token")
        || name.eq_ignore_ascii_case(b"x-access-token")
        || name.eq_ignore_ascii_case(b"x-csrf-token")
}

/// Extract a bounded (<= 160B) sanitized snippet around `(match_start..match_end)`.
///
/// Expands the pre-redaction scan window to safe token delimiters and strictly redacts
/// sensitive headers (`Authorization`, `Cookie`, etc.), query/form/JSON secret keys,
/// `Bearer`/`Basic` tokens, and JWTs BEFORE slicing to the final 160B snippet.
fn sanitize_sample(
    haystack: &[u8],
    match_start: usize,
    match_end: usize,
    is_headers_block: bool,
) -> FixedBytes<160> {
    if haystack.is_empty() {
        return FixedBytes::EMPTY;
    }
    let mut redacted_buf = [0_u8; 512];
    let (redacted_len, target_offset) = if is_headers_block {
        extract_sanitized_header_window(haystack, match_start, &mut redacted_buf)
    } else {
        // Expand backward up to 160 bytes (starting at least 96 bytes before match_start)
        // to land on a safe delimiter so secret keys before `match_start` are never split.
        let base_start = match_start.saturating_sub(96);
        let floor_start = match_start.saturating_sub(160);
        let mut scan_start = base_start;
        while scan_start > floor_start {
            if let Some(&prev) = haystack.get(scan_start - 1) {
                if is_window_delimiter(prev) {
                    break;
                }
            }
            scan_start -= 1;
        }
        // If we stopped mid-token (e.g. inside a >160B JWT or long secret), skip forward
        // past the truncated leading fragment to the next delimiter before `match_start`
        // so oversized secret tails never leak into `matched_sample`.
        if scan_start > 0
            && !haystack
                .get(scan_start - 1)
                .copied()
                .is_some_and(is_window_delimiter)
        {
            let mut fwd = scan_start;
            while fwd < match_start {
                if let Some(&b) = haystack.get(fwd) {
                    if is_window_delimiter(b) {
                        scan_start = fwd + 1;
                        break;
                    }
                }
                fwd += 1;
            }
            if fwd >= match_start {
                // Entire span before `match_start` was an un-delimited oversized token:
                // start cleanly at `match_start`.
                scan_start = match_start;
            }
        }
        // Expand forward up to 384 bytes (or 96 bytes past match_end), aligned to a delimiter.
        let base_end = core::cmp::min(
            haystack.len(),
            core::cmp::max(match_end.saturating_add(96), scan_start.saturating_add(256)),
        );
        let ceil_end = core::cmp::min(haystack.len(), scan_start.saturating_add(448));
        let mut scan_end = base_end;
        while scan_end < ceil_end {
            if let Some(&b) = haystack.get(scan_end) {
                if is_window_delimiter(b) {
                    break;
                }
            }
            scan_end += 1;
        }
        let raw_window = haystack.get(scan_start..scan_end).unwrap_or(&[]);
        let rel_match = match_start.saturating_sub(scan_start);
        redact_secrets(raw_window, rel_match, &mut redacted_buf)
    };

    let redacted = redacted_buf.get(..redacted_len).unwrap_or(&[]);
    let final_slice = if redacted.len() <= 160 {
        redacted
    } else {
        let mut start = target_offset.saturating_sub(48);
        if start + 160 > redacted.len() {
            start = redacted.len().saturating_sub(160);
        }
        // Avoid starting in the middle of a UTF-8 continuation sequence.
        while start < redacted.len() && redacted.get(start).is_some_and(|&b| (b & 0xC0) == 0x80) {
            start += 1;
        }
        let end = core::cmp::min(redacted.len(), start.saturating_add(160));
        redacted.get(start..end).unwrap_or(&[])
    };

    let mut out = FixedBytes::<160>::EMPTY;
    let mut w = 0_usize;
    for &b in final_slice {
        let Some(slot) = out.bytes.get_mut(w) else {
            break;
        };
        *slot = if b < 0x20 || b == 0x7f { b' ' } else { b };
        w += 1;
    }
    while w > 0 && core::str::from_utf8(out.bytes.get(..w).unwrap_or(&[])).is_err() {
        w -= 1;
    }
    out.len = w as u16;
    out
}

#[inline]
fn is_window_delimiter(b: u8) -> bool {
    matches!(b, b'&' | b';' | b',' | b'{' | b'}' | b'\n' | b'\r')
}

fn extract_sanitized_header_window(
    headers: &[u8],
    match_offset: usize,
    out: &mut [u8],
) -> (usize, usize) {
    let clamped = core::cmp::min(match_offset, headers.len());
    let mut line_start = clamped;
    while line_start > 0 && headers.get(line_start - 1) != Some(&b'\n') {
        line_start -= 1;
    }
    let mut line_end = clamped;
    while line_end < headers.len() && headers.get(line_end) != Some(&b'\n') {
        line_end += 1;
    }
    let mut line = headers.get(line_start..line_end).unwrap_or(&[]);
    if line.ends_with(b"\r") {
        line = line.get(..line.len() - 1).unwrap_or(&[]);
    }
    if let Some(colon) = line.iter().position(|&b| b == b':') {
        let hname = trim_hws(line.get(..colon).unwrap_or(&[]));
        if is_sensitive_header_name(hname) {
            let mut w = 0_usize;
            for &b in hname {
                if let Some(slot) = out.get_mut(w) {
                    *slot = b;
                    w += 1;
                }
            }
            for &b in b": [REDACTED]" {
                if let Some(slot) = out.get_mut(w) {
                    *slot = b;
                    w += 1;
                }
            }
            return (w, 0);
        }
    }
    // Non-sensitive header line (e.g. Referer with ?token=SECRET): still run full secret redaction!
    let rel_match = clamped.saturating_sub(line_start);
    redact_secrets(line, rel_match, out)
}

fn redact_secrets(input: &[u8], track_offset: usize, out: &mut [u8]) -> (usize, usize) {
    let mut r = 0_usize;
    let mut w = 0_usize;
    let mut tracked = 0_usize;
    let mut tracked_set = false;

    while r < input.len() && w < out.len() {
        if !tracked_set && r >= track_offset {
            tracked = w;
            tracked_set = true;
        }
        let rem = input.get(r..).unwrap_or(&[]);

        // 1. Auth scheme tokens: `Bearer <tok>` / `Basic <tok>` (space, `+`, `:`, `=`, `%20`).
        if at_token_boundary(input, r) {
            if let Some(prefix_len) = match_auth_scheme_prefix(rem) {
                w = push_bytes_bounded(out, w, rem.get(..prefix_len).unwrap_or(&[]));
                r += prefix_len;
                w = push_bytes_bounded(out, w, b"[REDACTED]");
                while r < input.len() && !is_unquoted_value_end(input.get(r).copied().unwrap_or(0))
                {
                    r += 1;
                }
                continue;
            }
        }

        // 2. Full or truncated JWT (`eyJ... . ...` or `eyj... . ...` in normalized view).
        if at_token_boundary(input, r) {
            if let Some(jwt_len) = match_jwt_span(rem) {
                w = push_bytes_bounded(out, w, b"[REDACTED]");
                r += jwt_len;
                continue;
            }
        }

        // 3. Key-value / JSON secret fields (`key=val`, `"key": "val"`, `api.key=val`, `connect.sid=val`).
        if at_key_boundary(input, r) {
            if let Some(sep_end) = match_secret_key_prefix(rem) {
                w = push_bytes_bounded(out, w, rem.get(..sep_end).unwrap_or(&[]));
                r += sep_end;
                // Skip optional whitespace after `:` or `=`.
                while r < input.len() && matches!(input.get(r), Some(&b' ' | &b'\t')) {
                    w = push_bytes_bounded(out, w, input.get(r..r + 1).unwrap_or(&[]));
                    r += 1;
                }
                match input.get(r).copied() {
                    Some(quote @ (b'"' | b'\'')) => {
                        w = push_bytes_bounded(out, w, &[quote]);
                        r += 1;
                        w = push_bytes_bounded(out, w, b"[REDACTED]");
                        // Skip quoted value honoring backslash escapes; handles truncated quotes safely.
                        while r < input.len() {
                            let c = input.get(r).copied().unwrap_or(0);
                            if c == b'\\' {
                                r = core::cmp::min(input.len(), r + 2);
                                continue;
                            }
                            if c == quote {
                                w = push_bytes_bounded(out, w, &[quote]);
                                r += 1;
                                break;
                            }
                            r += 1;
                        }
                    }
                    _ => {
                        w = push_bytes_bounded(out, w, b"[REDACTED]");
                        while r < input.len()
                            && !is_unquoted_value_end(input.get(r).copied().unwrap_or(0))
                        {
                            r += 1;
                        }
                    }
                }
                continue;
            }
        }

        if let (Some(dst), Some(&src)) = (out.get_mut(w), input.get(r)) {
            *dst = src;
            w += 1;
        }
        r += 1;
    }

    if !tracked_set {
        tracked = w;
    }
    (w, tracked)
}

#[inline]
fn push_bytes_bounded(out: &mut [u8], mut w: usize, src: &[u8]) -> usize {
    for &b in src {
        let Some(slot) = out.get_mut(w) else {
            break;
        };
        *slot = b;
        w += 1;
    }
    w
}

#[inline]
fn at_token_boundary(input: &[u8], pos: usize) -> bool {
    if pos == 0 {
        return true;
    }
    match input.get(pos - 1).copied() {
        Some(b) => !(b.is_ascii_alphanumeric() || b == b'_'),
        None => true,
    }
}

#[inline]
fn at_key_boundary(input: &[u8], pos: usize) -> bool {
    if pos == 0 {
        return true;
    }
    match input.get(pos - 1).copied() {
        Some(b) => matches!(
            b,
            b'&' | b';'
                | b','
                | b'{'
                | b'['
                | b'('
                | b'?'
                | b' '
                | b'\t'
                | b'\n'
                | b'\r'
                | b'"'
                | b'\''
        ),
        None => true,
    }
}

#[inline]
fn is_unquoted_value_end(b: u8) -> bool {
    matches!(
        b,
        b'&' | b';' | b',' | b'}' | b']' | b')' | b'"' | b'\'' | b' ' | b'\t' | b'\n' | b'\r'
    )
}

fn match_auth_scheme_prefix(rem: &[u8]) -> Option<usize> {
    let scheme_len = if rem
        .get(..6)
        .is_some_and(|h| h.eq_ignore_ascii_case(b"bearer"))
    {
        6
    } else if rem
        .get(..5)
        .is_some_and(|h| h.eq_ignore_ascii_case(b"basic"))
    {
        5
    } else {
        return None;
    };
    let after = rem.get(scheme_len..)?;
    if after
        .get(..3)
        .is_some_and(|h| h.eq_ignore_ascii_case(b"%20") || h.eq_ignore_ascii_case(b"%09"))
    {
        let mut end = scheme_len + 3;
        while rem
            .get(end..end + 3)
            .is_some_and(|h| h.eq_ignore_ascii_case(b"%20"))
        {
            end += 3;
        }
        if rem.get(end).is_some_and(|&b| !is_unquoted_value_end(b)) {
            return Some(end);
        }
        return None;
    }
    match after.first().copied() {
        Some(b' ' | b'+' | b':' | b'=' | b'\t') => {
            let mut end = scheme_len + 1;
            while matches!(rem.get(end), Some(&b' ' | &b'\t')) {
                end += 1;
            }
            if rem.get(end).is_some_and(|&b| !is_unquoted_value_end(b)) {
                Some(end)
            } else {
                None
            }
        }
        _ => None,
    }
}

fn match_jwt_span(rem: &[u8]) -> Option<usize> {
    if !rem.get(..3).is_some_and(|h| h.eq_ignore_ascii_case(b"eyj")) {
        return None;
    }
    let mut i = 3_usize;
    let mut dots = 0_usize;
    while let Some(&b) = rem.get(i) {
        if b == b'.' {
            dots += 1;
            i += 1;
        } else if b.is_ascii_alphanumeric() || b == b'_' || b == b'-' {
            i += 1;
        } else {
            break;
        }
    }
    if dots >= 1 && i >= 12 { Some(i) } else { None }
}

fn match_secret_key_prefix(rem: &[u8]) -> Option<usize> {
    // Allow optional leading quote (`"password":...` when boundary was before quote).
    let mut pos = 0_usize;
    let open_quote = match rem.first().copied() {
        Some(q @ (b'"' | b'\'')) => {
            pos = 1;
            Some(q)
        }
        _ => None,
    };
    let key_start = pos;
    let mut key_end = pos;
    while key_end < rem.len() && (key_end - key_start) < 48 {
        let b = rem.get(key_end).copied().unwrap_or(0);
        if b.is_ascii_alphanumeric() || b == b'_' || b == b'-' || b == b'.' {
            key_end += 1;
        } else {
            break;
        }
    }
    if key_end == key_start {
        return None;
    }
    let key_bytes = rem.get(key_start..key_end)?;
    if !is_secret_key_name(key_bytes) {
        return None;
    }
    pos = key_end;
    if let Some(q) = open_quote {
        if rem.get(pos) != Some(&q) {
            return None;
        }
        pos += 1;
    } else if matches!(rem.get(pos), Some(&b'"' | &b'\'')) {
        // Opening quote was already emitted right before `rem` (`"password":...`).
        pos += 1;
    }
    while matches!(rem.get(pos), Some(&b' ' | &b'\t')) {
        pos += 1;
    }
    match rem.get(pos) {
        Some(&b'=' | &b':') => Some(pos + 1),
        _ => None,
    }
}

fn is_secret_key_name(key: &[u8]) -> bool {
    let mut lower = [0_u8; 48];
    let lower_len = core::cmp::min(key.len(), lower.len());
    for (dst, &src) in lower.iter_mut().take(lower_len).zip(key.iter()) {
        *dst = src.to_ascii_lowercase();
    }
    let lower_slice = lower.get(..lower_len).unwrap_or(&[]);
    const SUBSTRING_SECRETS: &[&[u8]] = &[
        b"password",
        b"passwd",
        b"passphrase",
        b"secret",
        b"token",
        b"apikey",
        b"privatekey",
        b"sessionid",
        b"sessid",
        b"authorization",
        b"cookie",
        b"credential",
    ];
    for &kw in SUBSTRING_SECRETS {
        if find_bytes(lower_slice, kw).is_some() {
            return true;
        }
    }

    let mut saw_key_word = false;
    let mut saw_key_qualifier = false;
    let mut start = 0_usize;
    while start < key.len() {
        let mut end = start;
        while end < key.len() && !matches!(key.get(end), Some(&b'_' | &b'-' | &b'.')) {
            end += 1;
        }
        let seg = key.get(start..end).unwrap_or(&[]);
        if !seg.is_empty() {
            if seg.eq_ignore_ascii_case(b"pwd")
                || seg.eq_ignore_ascii_case(b"sid")
                || seg.eq_ignore_ascii_case(b"session")
                || seg.eq_ignore_ascii_case(b"jwt")
                || seg.eq_ignore_ascii_case(b"bearer")
                || seg.eq_ignore_ascii_case(b"csrf")
                || seg.eq_ignore_ascii_case(b"xsrf")
            {
                return true;
            }
            if seg.eq_ignore_ascii_case(b"key") {
                saw_key_word = true;
            }
            if seg.eq_ignore_ascii_case(b"api")
                || seg.eq_ignore_ascii_case(b"auth")
                || seg.eq_ignore_ascii_case(b"access")
                || seg.eq_ignore_ascii_case(b"private")
                || seg.eq_ignore_ascii_case(b"signing")
                || seg.eq_ignore_ascii_case(b"client")
            {
                saw_key_qualifier = true;
            }
        }
        start = if end < key.len() { end + 1 } else { end };
    }
    saw_key_word && saw_key_qualifier
}

fn parse_numeric_or_len(bytes: &[u8]) -> Option<i64> {
    let trimmed = trim_hws(bytes);
    if trimmed.is_empty() {
        return None;
    }
    if let Some(n) = parse_i64_ascii(trimmed) {
        Some(n)
    } else {
        Some(trimmed.len() as i64)
    }
}

pub(crate) fn parse_i64_ascii(bytes: &[u8]) -> Option<i64> {
    if bytes.is_empty() {
        return None;
    }
    let (neg, digits) = if bytes.first() == Some(&b'-') {
        (true, bytes.get(1..)?)
    } else {
        (false, bytes)
    };
    if digits.is_empty() {
        return None;
    }
    let mut acc: i64 = 0;
    for &b in digits {
        if !b.is_ascii_digit() {
            return None;
        }
        acc = acc.checked_mul(10)?.checked_add(i64::from(b - b'0'))?;
    }
    if neg { acc.checked_neg() } else { Some(acc) }
}

#[inline]
fn trim_hws(bytes: &[u8]) -> &[u8] {
    let mut s = 0;
    let mut e = bytes.len();
    while s < e && matches!(bytes.get(s), Some(&b' ' | &b'\t' | &b'\r' | &b'\n')) {
        s += 1;
    }
    while e > s && matches!(bytes.get(e - 1), Some(&b' ' | &b'\t' | &b'\r' | &b'\n')) {
        e -= 1;
    }
    bytes.get(s..e).unwrap_or(&[])
}

#[inline]
fn eq_ignore_ascii_lower(a: &[u8], lower_b: &[u8]) -> bool {
    a.len() == lower_b.len()
        && a.iter()
            .zip(lower_b.iter())
            .all(|(x, y)| x.to_ascii_lowercase() == y.to_ascii_lowercase())
}

// Bits 1..=26 of the high word represent ASCII A..=Z. Fold them into
// a..=z once per view instead of converting every byte in a large body.
const UPPERCASE: u64 = ((1_u64 << 26) - 1) << (b'A' - 64);

#[inline]
fn fold_ascii_mask(hi: u64) -> u64 {
    (hi & !UPPERCASE) | ((hi & UPPERCASE) << 32)
}

fn ascii_presence(bytes: &[u8]) -> (u64, u64) {
    let mut lo = 0_u64;
    let mut hi = 0_u64;
    let mut add = |b: u8| {
        if b < 64 {
            lo |= 1_u64 << b;
        } else if b < 128 {
            hi |= 1_u64 << (b - 64);
        }
    };
    // Batch the hot loop without introducing a second pass or scratch space.
    let (chunks, tail) = bytes.as_chunks::<8>();
    for &[a, b, c, d, e, f, g, h] in chunks {
        add(a);
        add(b);
        add(c);
        add(d);
        add(e);
        add(f);
        add(g);
        add(h);
    }
    for &b in tail {
        add(b);
    }
    (lo, hi)
}

pub(crate) fn ascii_mask(bytes: &[u8]) -> (u64, u64) {
    let (lo, hi) = ascii_presence(bytes);
    (lo, fold_ascii_mask(hi))
}

#[inline]
fn find_bytes(haystack: &[u8], needle: &[u8]) -> Option<usize> {
    find_literal::<false>(haystack, needle)
}

#[inline]
fn find_bytes_ascii_fold(haystack: &[u8], lower_needle: &[u8]) -> Option<usize> {
    find_literal::<true>(haystack, lower_needle)
}

// Check the first and last bytes of 32 possible starts together. Both slices
// have exactly one byte per valid start, including matches ending at EOF.
// Filtering can admit false positives (ASCII case bits and cross-byte
// borrows). Always check the whole candidate, in original byte order.
fn find_literal<const FOLD: bool>(haystack: &[u8], needle: &[u8]) -> Option<usize> {
    let first = *needle.first()?;
    let starts = haystack.len().checked_sub(needle.len())? + 1;
    if needle.len() == 1 {
        return if FOLD && first.is_ascii_lowercase() {
            regex::find_byte2_swar(haystack, first, first.to_ascii_uppercase())
        } else if FOLD && first.is_ascii_uppercase() {
            None
        } else {
            regex::find_byte_swar(haystack, first)
        };
    }
    let last = *needle.last()?;
    let first_word = u64::from_le_bytes([first; 8]);
    let last_word = u64::from_le_bytes([last; 8]);
    let matches = |word: &[u8; 8], repeated: u64| {
        let mut x = u64::from_le_bytes(*word) ^ repeated;
        if FOLD {
            x &= !0x2020_2020_2020_2020;
        }
        regex::zero_byte_candidates(x)
    };
    let verify = |i: usize| {
        haystack.get(i..i + needle.len()).is_some_and(|candidate| {
            if FOLD {
                candidate
                    .iter()
                    .zip(needle)
                    .all(|(byte, expected)| byte.to_ascii_lowercase() == *expected)
            } else {
                candidate == needle
            }
        })
    };
    let (left, tail) = haystack.get(..starts)?.as_chunks::<8>();
    let (right, _) = haystack.get(needle.len() - 1..)?.as_chunks::<8>();
    let (blocks, rest) = left.as_chunks::<4>();
    let (shifted, right_rest) = right.as_chunks::<4>();
    let first_match = |mut lane: u64, offset: usize| {
        while lane != 0 {
            let i = offset + (lane.trailing_zeros() >> 3) as usize;
            if verify(i) {
                return Some(i);
            }
            lane &= lane - 1;
        }
        None
    };
    let mut offset = 0;
    for ([l0, l1, l2, l3], [r0, r1, r2, r3]) in blocks.iter().zip(shifted) {
        let lanes = [
            matches(l0, first_word) & matches(r0, last_word),
            matches(l1, first_word) & matches(r1, last_word),
            matches(l2, first_word) & matches(r2, last_word),
            matches(l3, first_word) & matches(r3, last_word),
        ];
        if let [0, 0, 0, 0] = lanes {
            offset += 32;
            continue;
        }
        for lane in lanes {
            if let Some(i) = first_match(lane, offset) {
                return Some(i);
            }
            offset += 8;
        }
    }
    for (l, r) in rest.iter().zip(right_rest) {
        if let Some(i) = first_match(matches(l, first_word) & matches(r, last_word), offset) {
            return Some(i);
        }
        offset += 8;
    }
    tail.iter().enumerate().find_map(|(j, &byte)| {
        let leading = if FOLD {
            byte.to_ascii_lowercase()
        } else {
            byte
        };
        (leading == first && verify(offset + j)).then_some(offset + j)
    })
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
        copy_slice(output.get_mut(cursor..cursor + field.len())?, field);
        cursor += field.len();
    }
    Some(cursor)
}

#[inline]
fn copy_slice(dst: &mut [u8], src: &[u8]) {
    let n = core::cmp::min(dst.len(), src.len());
    // SAFETY: `n <= dst.len()` and `n <= src.len()`, and `&mut [u8]` / `&[u8]` cannot alias.
    unsafe {
        core::ptr::copy_nonoverlapping(src.as_ptr(), dst.as_mut_ptr(), n);
    }
}

#[derive(Clone, Copy)]
pub(crate) enum InspectView {
    Normalized,
    Raw,
    Canonical,
    Both,
}

#[derive(Clone, Copy)]
pub(crate) enum ManagedMatcher {
    Literal(&'static [u8]),
    Tokens(&'static [&'static [u8]]),
    Regex {
        inst_start: usize,
        inst_len: usize,
        class_start: usize,
        class_len: usize,
        start_anchored: bool,
        start_bytes: regex::CharClass,
        empty_match_possible: bool,
        start_mask_lo: u64,
        start_mask_hi: u64,
        prefilter_any: &'static [&'static [u8]],
        prefilter_is_prefix: bool,
        prefilter_next: Option<&'static regex::CharClass>,
    },
}

pub(crate) struct ManagedRule {
    pub id: &'static str,
    pub category: Category,
    pub score: u8,
    pub min_profile: WafProfile,
    pub target_mask: u8,
    pub view: InspectView,
    pub matcher: ManagedMatcher,
    pub mask_lo: u64,
    pub mask_hi: u64,
}

include!(concat!(env!("OUT_DIR"), "/managed_rules.rs"));

#[cfg(test)]
mod body_view_tests {
    use super::*;

    fn check_literal_offsets(haystack: &[u8], needle: &[u8]) {
        let reference = |fold: bool| {
            if needle.is_empty() {
                return None;
            }
            haystack.windows(needle.len()).position(|window| {
                window.iter().zip(needle).all(|(&byte, &wanted)| {
                    (if fold {
                        byte.to_ascii_lowercase()
                    } else {
                        byte
                    }) == wanted
                })
            })
        };
        assert_eq!(find_bytes(haystack, needle), reference(false));
        assert_eq!(find_bytes_ascii_fold(haystack, needle), reference(true));
    }

    #[test]
    fn literal_search_preserves_leftmost_offset_across_blocks_and_tails() {
        for needle in [
            &b""[..],
            b"x",
            b"xy",
            b"aaab",
            b"abcda",
            b"file.txt",
            b"/images/thumbnail",
            b"\x00\xff\x01",
            &[b'a'; 256],
        ] {
            let mut input = vec![b'_'; 129 + needle.len()];
            check_literal_offsets(&input[..needle.len().saturating_sub(1)], needle);
            for start in 0..=128 {
                let end = start + needle.len();
                input.fill(b'_');
                input[start..end].copy_from_slice(needle);
                check_literal_offsets(&input, needle);
                check_literal_offsets(&input[..end], needle);
                input[start..end].make_ascii_uppercase();
                check_literal_offsets(&input, needle);
            }
        }
        let mut input = vec![b'a'; 65_536];
        input[65_535] = b'b';
        check_literal_offsets(&input, b"aaab");
        check_literal_offsets(&input, b"aaba");
        input[31..35].copy_from_slice(b"AaaB");
        check_literal_offsets(&input, b"aaab");
    }

    #[test]
    fn literal_search_verifies_folded_bytes_and_borrow_candidates() {
        let mut input = [0_u8; 73];
        for a in 0..=u8::MAX {
            for b in 0..=u8::MAX {
                input.fill(a ^ 1);
                input[7..10].copy_from_slice(&[a ^ 0x20, 2, b ^ 0x20]);
                input[29..32].copy_from_slice(&[a, 3, b]);
                input[63..66].copy_from_slice(&[a, 2, b]);
                check_literal_offsets(&input, &[a.to_ascii_lowercase(), 2, b.to_ascii_lowercase()]);
            }
        }
    }

    fn reference_mask(bytes: &[u8]) -> (u64, u64) {
        let mut bits = 0_u128;
        for byte in bytes.iter().copied().filter(u8::is_ascii) {
            bits |= 1_u128 << byte.to_ascii_lowercase();
        }
        (bits as u64, (bits >> 64) as u64)
    }

    fn check(bytes: &[u8], capacity: usize) {
        let mut actual = [0xa5; 256];
        let mut expected = [0x5a; 256];
        let (raw, normalized) = ViewSlice::body_views(bytes, &mut actual[..capacity]);
        let result = normalize_into(bytes, &mut expected[..capacity], NormalizeOptions::BODY);
        assert_eq!(raw.bytes, bytes);
        assert_eq!(
            normalized.bytes,
            &expected[..result.len],
            "input: {bytes:?}"
        );
        for view in [raw, normalized] {
            assert_eq!((view.mask_lo, view.mask_hi), reference_mask(view.bytes));
        }
    }

    #[test]
    fn body_views_match_full_normalization_and_mask_for_all_byte_pairs() {
        for a in 0..=u8::MAX {
            for b in 0..=u8::MAX {
                check(&[a, b], 2);
            }
        }
        for bytes in [
            &b""[..],
            b"plain-123",
            b"\\x",
            b"<a>Example</a>",
            b"hello    WORLD",
            b"%2520+q=a&amp;b",
            b"&#x41;/*!99 demo*/",
            b" \x00a\x0bb\tc ",
            b"\xff\xc3\xa9",
        ] {
            for n in 0..=bytes.len() + 1 {
                check(bytes, n);
            }
        }
    }

    #[test]
    fn body_masks_cover_every_block_lane_and_partial_tail() {
        let mut bytes = [b'a'; 41];
        for index in 0..bytes.len() {
            for value in 0..=u8::MAX {
                bytes[index] = value;
                check(&bytes, bytes.len());
                check(&bytes[..=index], index);
            }
            bytes[index] = b'a';
        }
    }

    #[test]
    fn stem_lookahead_keeps_overlapping_matches_and_handles_eof() {
        let mut next = regex::CharClass::EMPTY;
        next.set(b'b');
        for view in [
            ViewSlice::from_raw(b"aAAb"),
            ViewSlice::from_normalized(b"aaab"),
        ] {
            assert_eq!(find_stem(view, b"aa", Some(&next)), Some(1));
        }
        let end = ViewSlice::from_raw(b"abAa");
        assert_eq!(find_stem(end, b"aa", Some(&next)), None);
        assert_eq!(find_stem(end, b"aa", None), Some(2));
    }

    #[test]
    fn managed_prefilters_preserve_unfiltered_match_ranges() {
        // The cross-language suite checks full requests. Here we compare byte
        // offsets directly, including repeated and terminal stem occurrences.
        let corpus = include_bytes!("../../../testing/corpus/waf/parity-cases.json");
        for rule in MANAGED_RULES {
            let ManagedMatcher::Regex {
                inst_start,
                inst_len,
                class_start,
                class_len,
                start_anchored,
                prefilter_any,
                ..
            } = rule.matcher
            else {
                continue;
            };
            let insts = &MANAGED_REGEX_INSTS[inst_start..inst_start + inst_len];
            let classes = &MANAGED_REGEX_CLASSES[class_start..class_start + class_len];
            let compare = |sample: &[u8]| {
                let lower = sample.to_ascii_lowercase();
                for view in [
                    ViewSlice::from_raw(sample),
                    ViewSlice::from_normalized(&lower),
                ] {
                    let expected =
                        regex::eval_find_first(insts, classes, start_anchored, view.bytes);
                    assert_eq!(
                        run_managed_matcher(rule, view),
                        expected,
                        "rule {} on {:?}",
                        rule.id,
                        sample
                    );
                }
            };
            for line in corpus
                .split(|b| *b == b'\n')
                .filter(|line| !line.is_empty())
            {
                compare(line);
            }
            for &stem in prefilter_any {
                compare(stem);
                for byte in 0..=u8::MAX {
                    let mut sample = stem.repeat(2);
                    sample.push(byte);
                    sample.extend_from_slice(stem);
                    compare(&sample);
                }
            }
        }
    }

    #[test]
    fn unchanged_body_borrows_the_original_buffer() {
        let input = br##"{"color":"#ffaa00","item":"episode","ok":true}"##;
        let mut scratch = [0xa5; 256];
        let (_, view) = ViewSlice::body_views(input, &mut scratch);
        assert!(core::ptr::eq(view.bytes, input.as_slice()));
        assert_eq!(scratch, [0xa5; 256]);
    }
}
