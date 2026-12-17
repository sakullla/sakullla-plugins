//! Pure `no_std`, trait-object-free request-side QPS rate limiter, dynamic adaptive
//! degradation, and tiered temporary ban engine backed by `nre:policy/v1` monotonic
//! clock and atomic CAS state under the isolated `waf:` key prefix.

use nre_policy_guest::{
    AbiStatus, GuestError, HostClient, HostTransport, PolicyAction, StateCompareAndSwapRequest,
};

use crate::engine::{
    AdaptiveBanConfig, CompiledRateRule, DecisionReason, EntryOverlay, Evaluation, PreparedConfig,
    WafMode, index::method_bit,
};

const CAS_MAX_ATTEMPTS: usize = 4;
const MAX_KEY_BYTES: usize = 192;
const MAX_BAN_JSON_BYTES: usize = 384;
const MAX_SOURCE_KEY_BYTES: usize = 64;
const MAX_SCOPE_KEY_BYTES: usize = 48;
const MAX_RULE_ID_BYTES: usize = 48;

const NS_PER_MS: u64 = 1_000_000;
const NS_PER_SEC: u64 = 1_000_000_000;

const MIN_TTL_MS: u64 = 1_000;
const MAX_BUCKET_TTL_MS: u64 = 86_400_000;
const MAX_BAN_TTL_MS: u64 = 7 * 86_400_000;
const MAX_EMISSION_INTERVAL_NS: u64 = 3_600 * NS_PER_SEC;

const DYN_DECAY_WINDOW_SEC: u64 = 60;
const MAX_DEGRADE_TIER: u32 = 4;

const DEFAULT_ADAPTIVE_WINDOW_SEC: u64 = 60;
const DEFAULT_ADAPTIVE_VIOLATIONS: u32 = 3;
const DEFAULT_ADAPTIVE_BANS_SEC: [u32; 3] = [60, 300, 1800];

const DYN_RECORD_LEN: usize = 24;
const VIO_RECORD_LEN: usize = 24;

#[derive(Clone, Copy, Debug, Eq, PartialEq)]
pub enum RateReason {
    Allowed,
    ActiveBan,
    SourceRateLimited,
    GlobalRateLimited,
    AdaptiveBanTriggered,
    ClockRegressed,
    StateCapacityExhausted,
    StateError,
}

impl RateReason {
    pub const fn as_str(self) -> &'static str {
        match self {
            Self::Allowed => "clean",
            Self::ActiveBan => "active_ban",
            Self::SourceRateLimited => "rate_limited",
            Self::GlobalRateLimited => "global_rate_limited",
            Self::AdaptiveBanTriggered => "adaptive_ban",
            Self::ClockRegressed => "clock_regressed",
            Self::StateCapacityExhausted => "state_capacity_exhausted",
            Self::StateError => "rate_state_error",
        }
    }
}

#[derive(Clone, Copy, Debug, Eq, PartialEq)]
pub struct RateDecision {
    pub action: PolicyAction,
    pub status_code: u16,
    pub retry_after_sec: u32,
    pub reason: RateReason,
    pub category: &'static str,
    pub rule_id: [u8; MAX_RULE_ID_BYTES],
    pub rule_id_len: u8,
    pub ban_tier: u8,
    pub score: u32,
}

impl RateDecision {
    pub const fn allowed() -> Self {
        Self {
            action: PolicyAction::Allow,
            status_code: 0,
            retry_after_sec: 0,
            reason: RateReason::Allowed,
            category: "",
            rule_id: [0; MAX_RULE_ID_BYTES],
            rule_id_len: 0,
            ban_tier: 0,
            score: 0,
        }
    }

    #[inline]
    pub const fn is_allowed(&self) -> bool {
        matches!(self.action, PolicyAction::Allow)
    }

    #[inline]
    pub fn rule_id(&self) -> &[u8] {
        self.rule_id.get(..self.rule_id_len as usize).unwrap_or(&[])
    }

    #[allow(clippy::too_many_arguments)]
    fn blocked(
        effective_mode: WafMode,
        observe_only: bool,
        reason: RateReason,
        category: &'static str,
        rule_id: &[u8],
        retry_after_sec: u32,
        ban_tier: u8,
        score: u32,
    ) -> Self {
        let deny = effective_mode == WafMode::Deny && !observe_only;
        let mut rid = [0_u8; MAX_RULE_ID_BYTES];
        let take = core::cmp::min(rule_id.len(), MAX_RULE_ID_BYTES);
        if let (Some(dst), Some(src)) = (rid.get_mut(..take), rule_id.get(..take)) {
            dst.copy_from_slice(src);
        }
        Self {
            action: if deny {
                PolicyAction::Deny
            } else {
                PolicyAction::Observe
            },
            status_code: if deny { 429 } else { 0 },
            retry_after_sec: if deny { retry_after_sec.max(1) } else { 0 },
            reason,
            category,
            rule_id: rid,
            rule_id_len: take as u8,
            ban_tier,
            score,
        }
    }
}

#[derive(Clone, Copy, Debug)]
pub struct RateRequest<'a> {
    pub method: &'a [u8],
    pub path: &'a [u8],
    pub entry_id: &'a [u8],
    pub source_ip: &'a [u8],
    pub effective_mode: WafMode,
}

#[derive(Clone, Copy, Debug, Eq, PartialEq)]
pub struct PreDetectionResult {
    pub decision: RateDecision,
    pub now_ns: Option<u64>,
}

#[derive(Clone, Copy, Debug, Eq, PartialEq)]
pub enum AdaptiveBanOutcome {
    Skipped,
    Recorded,
    Observed {
        total_score: u32,
        violations: u32,
    },
    Banned {
        tier: u8,
        ban_sec: u32,
        total_score: u32,
    },
    FailClosed(RateDecision),
}

/// Decoded JSON payload stored under `waf:ban:<scope>:<source>`.
#[derive(Clone, Copy, Debug, Eq, PartialEq)]
pub struct BanRecord {
    pub rule_id: [u8; MAX_RULE_ID_BYTES],
    pub rule_id_len: u8,
    pub reason: [u8; 32],
    pub reason_len: u8,
    pub source: [u8; MAX_SOURCE_KEY_BYTES],
    pub source_len: u8,
    pub tier: u8,
    pub score: u32,
    pub expires_at_ms: u64,
}

impl BanRecord {
    pub const EMPTY: Self = Self {
        rule_id: [0; MAX_RULE_ID_BYTES],
        rule_id_len: 0,
        reason: [0; 32],
        reason_len: 0,
        source: [0; MAX_SOURCE_KEY_BYTES],
        source_len: 0,
        tier: 0,
        score: 0,
        expires_at_ms: 0,
    };

    #[inline]
    pub fn rule_id(&self) -> &[u8] {
        self.rule_id.get(..self.rule_id_len as usize).unwrap_or(&[])
    }

    #[inline]
    pub fn reason(&self) -> &[u8] {
        self.reason.get(..self.reason_len as usize).unwrap_or(&[])
    }

    #[inline]
    pub fn source(&self) -> &[u8] {
        self.source.get(..self.source_len as usize).unwrap_or(&[])
    }
}

/// Returns `true` if any enabled rate-limit rule (global or overlay) or adaptive ban is active.
pub fn has_active_rate_policy(config: &PreparedConfig, overlay: Option<&EntryOverlay>) -> bool {
    if config.adaptive_ban().enabled {
        return true;
    }
    for rule in config.rate_rules() {
        if rule.enabled {
            return true;
        }
    }
    if let Some(ov) = overlay {
        for rule in ov.rate_rules.iter().take(ov.rate_rule_count as usize) {
            if rule.enabled {
                return true;
            }
        }
    }
    false
}

/// Returns `true` if any enabled rate-limit rule can create a temporary ban or adaptive ban is active.
fn can_produce_bans(config: &PreparedConfig, overlay: Option<&EntryOverlay>) -> bool {
    if config.adaptive_ban().enabled {
        return true;
    }
    for rule in config.rate_rules() {
        if rule.enabled && rule.ban_tier_count > 0 {
            return true;
        }
    }
    if let Some(ov) = overlay {
        for rule in ov.rate_rules.iter().take(ov.rate_rule_count as usize) {
            if rule.enabled && rule.ban_tier_count > 0 {
                return true;
            }
        }
    }
    false
}

/// Stateful per-instance monotonic clock guard for WAF rate limiting & adaptive bans.
/// All-zero `const NEW` keeps it in `.bss`.
#[derive(Clone, Copy, Debug)]
pub struct RateLimitEngine {
    last_now_ns: u64,
    has_last_now: bool,
}

impl RateLimitEngine {
    pub const NEW: Self = Self {
        last_now_ns: 0,
        has_last_now: false,
    };

    pub fn reset_clock(&mut self) {
        self.last_now_ns = 0;
        self.has_last_now = false;
    }

    fn read_now_ns<H: HostTransport, const REQ: usize, const RESP: usize>(
        &mut self,
        host: &mut HostClient<H, REQ, RESP>,
        effective_mode: WafMode,
    ) -> Result<u64, RateDecision> {
        let now_ns = match host.monotonic_now() {
            Ok(ns) => ns,
            Err(err) => {
                return Err(fail_closed_guest_error(
                    err,
                    effective_mode,
                    b"waf-ratelimit",
                ));
            }
        };
        if self.has_last_now && now_ns < self.last_now_ns {
            return Err(RateDecision::blocked(
                effective_mode,
                false,
                RateReason::ClockRegressed,
                "ratelimit",
                b"waf-ratelimit",
                1,
                0,
                0,
            ));
        }
        self.last_now_ns = now_ns;
        self.has_last_now = true;
        Ok(now_ns)
    }

    /// Step 1 + Step 2: Check active `waf:ban:` records and evaluate matching `rate_rules`.
    /// Performs ZERO host calls when no rate rules are enabled and `adaptive_ban` is disabled.
    pub fn check_pre_detection<H: HostTransport, const REQ: usize, const RESP: usize>(
        &mut self,
        config: &PreparedConfig,
        overlay: Option<&EntryOverlay>,
        req: &RateRequest<'_>,
        host: &mut HostClient<H, REQ, RESP>,
    ) -> PreDetectionResult {
        if req.effective_mode == WafMode::Off || !has_active_rate_policy(config, overlay) {
            return PreDetectionResult {
                decision: RateDecision::allowed(),
                now_ns: None,
            };
        }

        let check_bans = can_produce_bans(config, overlay);
        let req_method_bit = method_bit(req.method);
        let any_matching_rule = has_matching_rate_rule(config, overlay, req, req_method_bit);

        if !check_bans && !any_matching_rule {
            return PreDetectionResult {
                decision: RateDecision::allowed(),
                now_ns: None,
            };
        }

        let now_ns = match self.read_now_ns(host, req.effective_mode) {
            Ok(ns) => ns,
            Err(decision) => {
                return PreDetectionResult {
                    decision,
                    now_ns: None,
                };
            }
        };

        // Step 1: Check active temporary bans (`waf:ban:global:<src>` and `waf:ban:<entry>:<src>`).
        if check_bans && let Some(ban_decision) = check_active_bans(req, now_ns, host) {
            return PreDetectionResult {
                decision: ban_decision,
                now_ns: Some(now_ns),
            };
        }

        if !any_matching_rule {
            return PreDetectionResult {
                decision: RateDecision::allowed(),
                now_ns: Some(now_ns),
            };
        }

        // Step 2: Evaluate matching global and entry-overlay rate rules.
        let mut first_observe: Option<RateDecision> = None;
        let ab_slowdown = if config.adaptive_ban().enabled {
            config.adaptive_ban().slowdown_factor
        } else {
            0
        };

        for rule in config.rate_rules() {
            if !rule.enabled {
                continue;
            }
            let rule_id = config.pool_bytes(rule.id);
            let rule_path = config.pool_bytes(rule.path_prefix);
            let rule_entry = config.pool_bytes(rule.entry_id);
            if !rule_matches(rule, rule_path, rule_entry, req, req_method_bit) {
                continue;
            }
            let scope_entry = rule_entry;
            let decision =
                evaluate_single_rule(rule, rule_id, scope_entry, ab_slowdown, req, now_ns, host);
            if decision.action == PolicyAction::Deny {
                return PreDetectionResult {
                    decision,
                    now_ns: Some(now_ns),
                };
            }
            if decision.action == PolicyAction::Observe && first_observe.is_none() {
                first_observe = Some(decision);
            }
        }

        if let Some(ov) = overlay {
            for rule in ov.rate_rules.iter().take(ov.rate_rule_count as usize) {
                if !rule.enabled {
                    continue;
                }
                let rule_id = ov.strings.get(rule.id);
                let rule_path = ov.strings.get(rule.path_prefix);
                let rule_entry = ov.strings.get(rule.entry_id);
                if !rule_matches(rule, rule_path, rule_entry, req, req_method_bit) {
                    continue;
                }
                let scope_entry = if !rule_entry.is_empty() {
                    rule_entry
                } else {
                    req.entry_id
                };
                let decision = evaluate_single_rule(
                    rule,
                    rule_id,
                    scope_entry,
                    ab_slowdown,
                    req,
                    now_ns,
                    host,
                );
                if decision.action == PolicyAction::Deny {
                    return PreDetectionResult {
                        decision,
                        now_ns: Some(now_ns),
                    };
                }
                if decision.action == PolicyAction::Observe && first_observe.is_none() {
                    first_observe = Some(decision);
                }
            }
        }

        PreDetectionResult {
            decision: first_observe.unwrap_or_else(RateDecision::allowed),
            now_ns: Some(now_ns),
        }
    }

    /// Step 3: Post-WAF-detection `adaptive_ban` hook.
    /// Increments `waf:vio:` via CAS on WAF rule violations or anomaly scores and installs
    /// a tiered `waf:ban:` key with TTL when `violation_threshold` or `score_threshold` is reached.
    pub fn record_post_detection_violation<
        H: HostTransport,
        const REQ: usize,
        const RESP: usize,
    >(
        &mut self,
        config: &PreparedConfig,
        req: &RateRequest<'_>,
        evaluation: &Evaluation,
        cached_now_ns: Option<u64>,
        host: &mut HostClient<H, REQ, RESP>,
    ) -> AdaptiveBanOutcome {
        let ab = config.adaptive_ban();
        if !ab.enabled || req.effective_mode == WafMode::Off {
            return AdaptiveBanOutcome::Skipped;
        }
        // Shadow / observe-only rules (custom `action: "observe"`, observe-overridden managed
        // rules, or `body_window_skipped`) must never trigger hard bans on Deny instances.
        if req.effective_mode == WafMode::Deny && evaluation.action == PolicyAction::Observe {
            return AdaptiveBanOutcome::Skipped;
        }
        let is_violation = matches!(
            evaluation.reason,
            DecisionReason::RuleMatched | DecisionReason::BodyTruncatedDenied
        );
        let add_score = if req.effective_mode == WafMode::Deny {
            u32::from(evaluation.deny_score())
        } else {
            u32::from(evaluation.score())
        };
        if !is_violation && add_score == 0 {
            return AdaptiveBanOutcome::Skipped;
        }
        if req.source_ip.is_empty() {
            return AdaptiveBanOutcome::Skipped;
        }

        let now_ns = match cached_now_ns {
            Some(ns) => ns,
            None => match self.read_now_ns(host, req.effective_mode) {
                Ok(ns) => ns,
                Err(decision) => return AdaptiveBanOutcome::FailClosed(decision),
            },
        };

        let window_sec = if ab.window_sec == 0 {
            DEFAULT_ADAPTIVE_WINDOW_SEC
        } else {
            u64::from(ab.window_sec)
        };
        let window_ns = window_sec.saturating_mul(NS_PER_SEC);
        let window_ms = window_sec
            .saturating_mul(1000)
            .clamp(MIN_TTL_MS, MAX_BUCKET_TTL_MS);

        let vio_key = build_vio_key(b"global", req.source_ip);
        let initial = match read_vio_state(host, vio_key.as_str()) {
            Ok(obs) => obs,
            Err(err) => {
                return AdaptiveBanOutcome::FailClosed(fail_closed_guest_error(
                    err,
                    req.effective_mode,
                    b"waf-adaptive-ban",
                ));
            }
        };

        let mut expected_present = initial.present;
        let mut expected_raw = initial.raw;
        let mut current = initial.record;

        for _ in 0..CAS_MAX_ATTEMPTS {
            let mut next = current;
            if next.window_start_ns == 0 || now_ns >= next.window_start_ns.saturating_add(window_ns)
            {
                next.window_start_ns = now_ns;
                next.violations = 0;
                next.accumulated_score = 0;
            }
            if is_violation {
                next.violations = next.violations.saturating_add(1);
            }
            next.accumulated_score = next.accumulated_score.saturating_add(add_score);

            let triggered = adaptive_ban_triggered(ab, next.violations, next.accumulated_score);
            let total_score = next.accumulated_score;
            let total_violations = next.violations;

            if triggered && req.effective_mode == WafMode::Deny {
                let (next_tier, ban_sec) = next_adaptive_ban_tier(ab, next.ban_tier);
                next.ban_tier = u32::from(next_tier);
                next.violations = 0;
                next.accumulated_score = 0;
                next.window_start_ns = now_ns;

                let vio_ttl_ms = core::cmp::max(window_ms, u64::from(ban_sec).saturating_mul(2000))
                    .clamp(MIN_TTL_MS, MAX_BAN_TTL_MS);

                let encoded = encode_vio_record(next);
                let expected_slice: &[u8] = if expected_present { &expected_raw } else { &[] };
                match host.state_cas(StateCompareAndSwapRequest {
                    key: vio_key.as_str(),
                    expected_present,
                    expected_value: expected_slice,
                    new_value: &encoded,
                    ttl_ms: vio_ttl_ms,
                }) {
                    Ok(resp) if resp.swapped => {
                        let rule_id = if !evaluation.rule_id().is_empty() {
                            evaluation.rule_id()
                        } else {
                            b"waf-adaptive-ban"
                        };
                        if let Err(decision) = install_ban(
                            host,
                            b"global",
                            req.source_ip,
                            rule_id,
                            b"adaptive_ban",
                            next_tier,
                            total_score,
                            ban_sec,
                            now_ns,
                            req.effective_mode,
                        ) {
                            return AdaptiveBanOutcome::FailClosed(decision);
                        }
                        return AdaptiveBanOutcome::Banned {
                            tier: next_tier,
                            ban_sec,
                            total_score,
                        };
                    }
                    Ok(resp) => {
                        if resp.current_present {
                            if let Some((raw, rec)) =
                                decode_vio_record_with_bytes(resp.current_value)
                            {
                                expected_present = true;
                                expected_raw = raw;
                                current = rec;
                            } else {
                                expected_present = true;
                                expected_raw = [0; VIO_RECORD_LEN];
                                current = VioRecord::EMPTY;
                            }
                        } else {
                            expected_present = false;
                            expected_raw = [0; VIO_RECORD_LEN];
                            current = VioRecord::EMPTY;
                        }
                    }
                    Err(err) => {
                        return AdaptiveBanOutcome::FailClosed(fail_closed_guest_error(
                            err,
                            req.effective_mode,
                            b"waf-adaptive-ban",
                        ));
                    }
                }
            } else {
                let encoded = encode_vio_record(next);
                let expected_slice: &[u8] = if expected_present { &expected_raw } else { &[] };
                match host.state_cas(StateCompareAndSwapRequest {
                    key: vio_key.as_str(),
                    expected_present,
                    expected_value: expected_slice,
                    new_value: &encoded,
                    ttl_ms: window_ms,
                }) {
                    Ok(resp) if resp.swapped => {
                        return if triggered {
                            AdaptiveBanOutcome::Observed {
                                total_score,
                                violations: total_violations,
                            }
                        } else {
                            AdaptiveBanOutcome::Recorded
                        };
                    }
                    Ok(resp) => {
                        if resp.current_present {
                            if let Some((raw, rec)) =
                                decode_vio_record_with_bytes(resp.current_value)
                            {
                                expected_present = true;
                                expected_raw = raw;
                                current = rec;
                            } else {
                                expected_present = true;
                                expected_raw = [0; VIO_RECORD_LEN];
                                current = VioRecord::EMPTY;
                            }
                        } else {
                            expected_present = false;
                            expected_raw = [0; VIO_RECORD_LEN];
                            current = VioRecord::EMPTY;
                        }
                    }
                    Err(err) => {
                        return AdaptiveBanOutcome::FailClosed(fail_closed_guest_error(
                            err,
                            req.effective_mode,
                            b"waf-adaptive-ban",
                        ));
                    }
                }
            }
        }

        AdaptiveBanOutcome::Recorded
    }
}

fn has_matching_rate_rule(
    config: &PreparedConfig,
    overlay: Option<&EntryOverlay>,
    req: &RateRequest<'_>,
    req_method_bit: u16,
) -> bool {
    for rule in config.rate_rules() {
        if rule.enabled
            && rule_matches(
                rule,
                config.pool_bytes(rule.path_prefix),
                config.pool_bytes(rule.entry_id),
                req,
                req_method_bit,
            )
        {
            return true;
        }
    }
    if let Some(ov) = overlay {
        for rule in ov.rate_rules.iter().take(ov.rate_rule_count as usize) {
            if rule.enabled
                && rule_matches(
                    rule,
                    ov.strings.get(rule.path_prefix),
                    ov.strings.get(rule.entry_id),
                    req,
                    req_method_bit,
                )
            {
                return true;
            }
        }
    }
    false
}

#[inline]
fn rule_matches(
    rule: &CompiledRateRule,
    path_prefix: &[u8],
    entry_id: &[u8],
    req: &RateRequest<'_>,
    req_method_bit: u16,
) -> bool {
    if !entry_id.is_empty() && entry_id != req.entry_id {
        return false;
    }
    if rule.method_mask != 0 && (rule.method_mask & req_method_bit) == 0 {
        return false;
    }
    if !path_prefix.is_empty() && !req.path.starts_with(path_prefix) {
        return false;
    }
    true
}

fn check_active_bans<H: HostTransport, const REQ: usize, const RESP: usize>(
    req: &RateRequest<'_>,
    now_ns: u64,
    host: &mut HostClient<H, REQ, RESP>,
) -> Option<RateDecision> {
    if req.source_ip.is_empty() {
        return None;
    }
    let now_ms = now_ns / NS_PER_MS;

    // 1. Global active ban: `waf:ban:global:<source>`
    let global_key = build_ban_key(b"global", req.source_ip);
    if let Some(decision) =
        check_single_ban_key(host, global_key.as_str(), now_ms, req.effective_mode)
    {
        return Some(decision);
    }

    // 2. Entry-scoped active ban: `waf:ban:<entry>:<source>` (when entry_id is non-empty and != "global")
    if !req.entry_id.is_empty() && req.entry_id != b"global" {
        let entry_key = build_ban_key(req.entry_id, req.source_ip);
        if let Some(decision) =
            check_single_ban_key(host, entry_key.as_str(), now_ms, req.effective_mode)
        {
            return Some(decision);
        }
    }

    None
}

fn check_single_ban_key<H: HostTransport, const REQ: usize, const RESP: usize>(
    host: &mut HostClient<H, REQ, RESP>,
    key: &str,
    now_ms: u64,
    effective_mode: WafMode,
) -> Option<RateDecision> {
    let response = match host.state_get(key) {
        Ok(resp) => resp,
        Err(err) => {
            return Some(fail_closed_guest_error(err, effective_mode, b"waf-ban"));
        }
    };
    if !response.found {
        return None;
    }
    match parse_ban_record(response.value) {
        Some(record) => {
            if record.expires_at_ms > 0 && now_ms >= record.expires_at_ms {
                return None;
            }
            let remaining_ms = record.expires_at_ms.saturating_sub(now_ms);
            let retry_after_sec = if record.expires_at_ms == 0 {
                1
            } else {
                let sec = remaining_ms.saturating_add(999) / 1000;
                core::cmp::min(sec.max(1), u64::from(u32::MAX)) as u32
            };
            let category = if record.reason() == b"adaptive_ban" {
                "adaptive_ban"
            } else {
                "ratelimit"
            };
            let rule_id = if !record.rule_id().is_empty() {
                record.rule_id()
            } else {
                b"waf-ban"
            };
            Some(RateDecision::blocked(
                effective_mode,
                false,
                RateReason::ActiveBan,
                category,
                rule_id,
                retry_after_sec,
                record.tier,
                record.score,
            ))
        }
        None => {
            // Corrupt/unrecognized ban entry still fails closed while present in state.
            Some(RateDecision::blocked(
                effective_mode,
                false,
                RateReason::ActiveBan,
                "ratelimit",
                b"waf-ban",
                1,
                1,
                0,
            ))
        }
    }
}

fn evaluate_single_rule<H: HostTransport, const REQ: usize, const RESP: usize>(
    rule: &CompiledRateRule,
    rule_id: &[u8],
    scope_entry: &[u8],
    adaptive_slowdown: u16,
    req: &RateRequest<'_>,
    now_ns: u64,
    host: &mut HostClient<H, REQ, RESP>,
) -> RateDecision {
    let penalty_factor = if rule.penalty_factor > 0 {
        rule.penalty_factor
    } else {
        adaptive_slowdown
    };
    let is_observe = req.effective_mode != WafMode::Deny || rule.observe_only;

    // 1. Per-source GCRA bucket (`rule.qps > 0`)
    if rule.qps > 0 && !req.source_ip.is_empty() {
        let mut degrade_tier = 0_u32;
        if penalty_factor > 0 {
            let dyn_key = build_dyn_key(rule_id, scope_entry, req.source_ip);
            match read_dyn_state(host, dyn_key.as_str()) {
                Ok(obs) if obs.present => {
                    let window_ns = DYN_DECAY_WINDOW_SEC.saturating_mul(NS_PER_SEC);
                    if now_ns < obs.record.window_start_ns.saturating_add(window_ns) {
                        degrade_tier = obs.record.degrade_tier.min(MAX_DEGRADE_TIER);
                    }
                }
                Ok(_) => {}
                Err(err) => {
                    return fail_closed_guest_error(err, req.effective_mode, rule_id);
                }
            }
        }

        let (interval_ns, burst) =
            compute_effective_bucket(rule.qps, rule.burst, penalty_factor, degrade_tier);
        let source_key = build_rl_source_key(rule_id, scope_entry, req.source_ip);

        match commit_gcra_cas(host, source_key.as_str(), now_ns, interval_ns, burst) {
            Ok(GcraOutcome::Allowed) => {}
            Ok(GcraOutcome::Limited { retry_after_ns }) => {
                let mut retry_after_sec = ceil_ns_to_sec(retry_after_ns);
                let mut installed_tier = degrade_tier.min(255) as u8;

                if !is_observe && (penalty_factor > 0 || rule.ban_tier_count > 0) {
                    match escalate_rate_breach(
                        host,
                        rule,
                        rule_id,
                        scope_entry,
                        penalty_factor,
                        req.source_ip,
                        now_ns,
                        req.effective_mode,
                    ) {
                        Ok(EscalationOutcome::Degraded { tier }) => {
                            installed_tier = tier;
                        }
                        Ok(EscalationOutcome::Banned { tier, ban_sec }) => {
                            installed_tier = tier;
                            retry_after_sec = core::cmp::max(retry_after_sec, ban_sec);
                        }
                        Err(decision) => return decision,
                    }
                }

                return RateDecision::blocked(
                    req.effective_mode,
                    rule.observe_only,
                    RateReason::SourceRateLimited,
                    "ratelimit",
                    rule_id,
                    retry_after_sec,
                    installed_tier,
                    0,
                );
            }
            Err(err) => {
                return fail_closed_guest_error(err, req.effective_mode, rule_id);
            }
        }
    }

    // 2. Global GCRA bucket (`rule.global_qps > 0`)
    if rule.global_qps > 0 {
        let (interval_ns, burst) =
            compute_effective_bucket(rule.global_qps, rule.global_burst, 0, 0);
        let global_key = build_rl_global_key(rule_id, scope_entry);
        match commit_gcra_cas(host, global_key.as_str(), now_ns, interval_ns, burst) {
            Ok(GcraOutcome::Allowed) => {}
            Ok(GcraOutcome::Limited { retry_after_ns }) => {
                let retry_after_sec = ceil_ns_to_sec(retry_after_ns);
                return RateDecision::blocked(
                    req.effective_mode,
                    rule.observe_only,
                    RateReason::GlobalRateLimited,
                    "ratelimit",
                    rule_id,
                    retry_after_sec,
                    0,
                    0,
                );
            }
            Err(err) => {
                return fail_closed_guest_error(err, req.effective_mode, rule_id);
            }
        }
    }

    RateDecision::allowed()
}

enum EscalationOutcome {
    Degraded { tier: u8 },
    Banned { tier: u8, ban_sec: u32 },
}

#[allow(clippy::too_many_arguments)]
fn escalate_rate_breach<H: HostTransport, const REQ: usize, const RESP: usize>(
    host: &mut HostClient<H, REQ, RESP>,
    rule: &CompiledRateRule,
    rule_id: &[u8],
    scope_entry: &[u8],
    penalty_factor: u16,
    source_ip: &[u8],
    now_ns: u64,
    effective_mode: WafMode,
) -> Result<EscalationOutcome, RateDecision> {
    let dyn_key = build_dyn_key(rule_id, scope_entry, source_ip);
    let initial = read_dyn_state(host, dyn_key.as_str())
        .map_err(|err| fail_closed_guest_error(err, effective_mode, rule_id))?;

    let window_ns = DYN_DECAY_WINDOW_SEC.saturating_mul(NS_PER_SEC);
    let window_ms = DYN_DECAY_WINDOW_SEC.saturating_mul(1000);

    let mut expected_present = initial.present;
    let mut expected_raw = initial.raw;
    let mut current = initial.record;

    for _ in 0..CAS_MAX_ATTEMPTS {
        let mut next = current;
        if next.window_start_ns == 0 || now_ns >= next.window_start_ns.saturating_add(window_ns) {
            next.window_start_ns = now_ns;
            next.strikes = 0;
            next.degrade_tier = 0;
        }
        next.strikes = next.strikes.saturating_add(1);

        let should_ban = rule.ban_tier_count > 0
            && (penalty_factor == 0 || next.strikes >= 2 || next.degrade_tier >= 1);

        let (ban_tier_opt, ban_sec_opt, ttl_ms) = if should_ban {
            let max_tier = u32::from(rule.ban_tier_count.min(4));
            let next_ban_tier = next.ban_tier.saturating_add(1).min(max_tier);
            let idx = next_ban_tier.saturating_sub(1) as usize;
            let ban_sec = rule
                .ban_durations_sec
                .get(idx)
                .copied()
                .unwrap_or(60)
                .max(1);
            next.ban_tier = next_ban_tier;
            if penalty_factor > 0 {
                next.degrade_tier = next.degrade_tier.saturating_add(1).min(MAX_DEGRADE_TIER);
            }
            next.strikes = 0;
            next.window_start_ns = now_ns;
            let ttl = core::cmp::max(window_ms, u64::from(ban_sec).saturating_mul(2000))
                .clamp(MIN_TTL_MS, MAX_BAN_TTL_MS);
            (Some(next_ban_tier as u8), Some(ban_sec), ttl)
        } else {
            next.degrade_tier = next.degrade_tier.saturating_add(1).min(MAX_DEGRADE_TIER);
            (None, None, window_ms.clamp(MIN_TTL_MS, MAX_BUCKET_TTL_MS))
        };

        let encoded = encode_dyn_record(next);
        let expected_slice: &[u8] = if expected_present { &expected_raw } else { &[] };
        match host.state_cas(StateCompareAndSwapRequest {
            key: dyn_key.as_str(),
            expected_present,
            expected_value: expected_slice,
            new_value: &encoded,
            ttl_ms,
        }) {
            Ok(resp) if resp.swapped => {
                if let (Some(ban_tier), Some(ban_sec)) = (ban_tier_opt, ban_sec_opt) {
                    let ban_scope = if scope_entry.is_empty() {
                        b"global".as_slice()
                    } else {
                        scope_entry
                    };
                    install_ban(
                        host,
                        ban_scope,
                        source_ip,
                        rule_id,
                        b"rate_limited",
                        ban_tier,
                        0,
                        ban_sec,
                        now_ns,
                        effective_mode,
                    )?;
                    return Ok(EscalationOutcome::Banned {
                        tier: ban_tier,
                        ban_sec,
                    });
                }
                return Ok(EscalationOutcome::Degraded {
                    tier: next.degrade_tier.min(255) as u8,
                });
            }
            Ok(resp) => {
                if resp.current_present {
                    if let Some((raw, rec)) = decode_dyn_record_with_bytes(resp.current_value) {
                        expected_present = true;
                        expected_raw = raw;
                        current = rec;
                    } else {
                        expected_present = true;
                        expected_raw = [0; DYN_RECORD_LEN];
                        current = DynRecord::EMPTY;
                    }
                } else {
                    expected_present = false;
                    expected_raw = [0; DYN_RECORD_LEN];
                    current = DynRecord::EMPTY;
                }
            }
            Err(err) => {
                return Err(fail_closed_guest_error(err, effective_mode, rule_id));
            }
        }
    }

    Ok(EscalationOutcome::Degraded {
        tier: current.degrade_tier.min(255) as u8,
    })
}

#[allow(clippy::too_many_arguments)]
fn install_ban<H: HostTransport, const REQ: usize, const RESP: usize>(
    host: &mut HostClient<H, REQ, RESP>,
    scope: &[u8],
    source_ip: &[u8],
    rule_id: &[u8],
    reason: &[u8],
    tier: u8,
    score: u32,
    ban_sec: u32,
    now_ns: u64,
    effective_mode: WafMode,
) -> Result<(), RateDecision> {
    let ban_key = build_ban_key(scope, source_ip);
    let now_ms = now_ns / NS_PER_MS;
    let ttl_ms = u64::from(ban_sec)
        .saturating_mul(1000)
        .clamp(MIN_TTL_MS, MAX_BAN_TTL_MS);
    let expires_at_ms = now_ms.saturating_add(ttl_ms);

    let mut json_buf = [0_u8; MAX_BAN_JSON_BYTES];
    let json_len = format_ban_json(
        rule_id,
        reason,
        source_ip,
        tier,
        score,
        expires_at_ms,
        &mut json_buf,
    );
    let new_value = json_buf.get(..json_len).unwrap_or(&[]);

    // Read existing ban first so we don't accidentally shorten a longer active ban.
    let existing = host
        .state_get(ban_key.as_str())
        .map_err(|err| fail_closed_guest_error(err, effective_mode, rule_id))?;

    let mut expected_present = existing.found;
    let mut expected_buf = [0_u8; MAX_BAN_JSON_BYTES];
    let mut expected_len = 0_usize;
    if existing.found {
        if let Some(prev) = parse_ban_record(existing.value)
            && prev.expires_at_ms >= expires_at_ms
        {
            return Ok(());
        }
        let take = core::cmp::min(existing.value.len(), MAX_BAN_JSON_BYTES);
        if let (Some(dst), Some(src)) = (expected_buf.get_mut(..take), existing.value.get(..take)) {
            dst.copy_from_slice(src);
            expected_len = take;
        }
    }

    for _ in 0..CAS_MAX_ATTEMPTS {
        let expected_slice: &[u8] = if expected_present {
            expected_buf.get(..expected_len).unwrap_or(&[])
        } else {
            &[]
        };
        let resp = host
            .state_cas(StateCompareAndSwapRequest {
                key: ban_key.as_str(),
                expected_present,
                expected_value: expected_slice,
                new_value,
                ttl_ms,
            })
            .map_err(|err| fail_closed_guest_error(err, effective_mode, rule_id))?;
        if resp.swapped {
            return Ok(());
        }
        expected_present = resp.current_present;
        expected_len = 0;
        if resp.current_present {
            if let Some(prev) = parse_ban_record(resp.current_value)
                && prev.expires_at_ms >= expires_at_ms
            {
                return Ok(());
            }
            let take = core::cmp::min(resp.current_value.len(), MAX_BAN_JSON_BYTES);
            if let (Some(dst), Some(src)) =
                (expected_buf.get_mut(..take), resp.current_value.get(..take))
            {
                dst.copy_from_slice(src);
                expected_len = take;
            }
        }
    }
    Ok(())
}

/// Compute effective GCRA `(emission_interval_ns, burst)` applying dynamic degradation.
///
/// `penalty_factor` semantics:
/// - `0`, `1`, `100`: disabled (1.0x)
/// - `2..=10`: direct integer interval multiplier per tier (e.g. `2` => 2x interval / 50% QPS per tier)
/// - `11..=99`: retained QPS percentage per tier (e.g. `50` => 50% QPS => 2x interval per tier)
/// - `101..=1000`: interval percentage per tier (e.g. `200` => 200% interval => 50% QPS per tier)
pub fn compute_effective_bucket(
    qps: u32,
    burst: u32,
    penalty_factor: u16,
    degrade_tier: u32,
) -> (u64, u32) {
    let safe_qps = u64::from(qps.max(1));
    let base_interval = (NS_PER_SEC / safe_qps).max(1);
    let base_burst = if burst == 0 { qps.max(1) } else { burst };

    let tier = degrade_tier.min(MAX_DEGRADE_TIER);
    if tier == 0 || penalty_factor == 0 || penalty_factor == 1 || penalty_factor == 100 {
        return (base_interval, base_burst);
    }

    let step_pct: u64 = if penalty_factor <= 10 {
        u64::from(penalty_factor) * 100
    } else if penalty_factor < 100 {
        (10_000_u64 / u64::from(penalty_factor)).max(101)
    } else {
        u64::from(penalty_factor)
    };

    let mut interval = base_interval;
    let mut cumulative_pct: u64 = 100;
    for _ in 0..tier {
        interval = interval
            .saturating_mul(step_pct)
            .checked_div(100)
            .unwrap_or(MAX_EMISSION_INTERVAL_NS)
            .clamp(1, MAX_EMISSION_INTERVAL_NS);
        cumulative_pct = cumulative_pct
            .saturating_mul(step_pct)
            .checked_div(100)
            .unwrap_or(10_000)
            .min(10_000);
    }

    let degraded_burst =
        ((u64::from(base_burst).saturating_mul(100)) / cumulative_pct.max(100)).max(1) as u32;
    (interval, degraded_burst)
}

#[derive(Clone, Copy, Debug, Eq, PartialEq)]
enum GcraOutcome {
    Allowed,
    Limited { retry_after_ns: u64 },
}

#[derive(Clone, Copy)]
struct ObservedGcra {
    present: bool,
    raw: [u8; 8],
    tat_ns: u64,
}

impl ObservedGcra {
    const EMPTY: Self = Self {
        present: false,
        raw: [0; 8],
        tat_ns: 0,
    };
}

fn gcra_preview(tat_ns: u64, now_ns: u64, interval_ns: u64, tolerance_ns: u64) -> (bool, u64, u64) {
    let earliest = tat_ns.saturating_sub(tolerance_ns);
    if now_ns < earliest {
        return (false, earliest - now_ns, tat_ns);
    }
    let next = tat_ns.max(now_ns).saturating_add(interval_ns);
    (true, 0, next)
}

fn commit_gcra_cas<H: HostTransport, const REQ: usize, const RESP: usize>(
    host: &mut HostClient<H, REQ, RESP>,
    key: &str,
    now_ns: u64,
    interval_ns: u64,
    burst: u32,
) -> Result<GcraOutcome, GuestError> {
    let tolerance_ns = interval_ns.saturating_mul(u64::from(burst.saturating_sub(1)));
    let ttl_ms = gcra_bucket_ttl_ms(interval_ns, burst);

    let existing = host.state_get(key)?;
    let initial = if existing.found {
        if let Some((raw, tat)) = decode_u64_be(existing.value) {
            ObservedGcra {
                present: true,
                raw,
                tat_ns: tat,
            }
        } else {
            ObservedGcra::EMPTY
        }
    } else {
        ObservedGcra::EMPTY
    };

    let mut expected_present = initial.present;
    let mut expected_raw = initial.raw;
    let mut current_tat = initial.tat_ns;

    for _ in 0..CAS_MAX_ATTEMPTS {
        let (allowed, retry_after_ns, next_tat) =
            gcra_preview(current_tat, now_ns, interval_ns, tolerance_ns);
        if !allowed {
            return Ok(GcraOutcome::Limited { retry_after_ns });
        }
        let next_bytes = next_tat.to_be_bytes();
        let expected_slice: &[u8] = if expected_present { &expected_raw } else { &[] };
        let resp = host.state_cas(StateCompareAndSwapRequest {
            key,
            expected_present,
            expected_value: expected_slice,
            new_value: &next_bytes,
            ttl_ms,
        })?;
        if resp.swapped {
            return Ok(GcraOutcome::Allowed);
        }
        if resp.current_present {
            if let Some((raw, tat)) = decode_u64_be(resp.current_value) {
                expected_present = true;
                expected_raw = raw;
                current_tat = tat;
            } else {
                return Err(GuestError::new(
                    AbiStatus::Internal,
                    nre_policy_guest::ReasonCode::HostInternal,
                ));
            }
        } else {
            expected_present = false;
            expected_raw = [0; 8];
            current_tat = 0;
        }
    }

    Ok(GcraOutcome::Limited {
        retry_after_ns: interval_ns,
    })
}

fn gcra_bucket_ttl_ms(interval_ns: u64, burst: u32) -> u64 {
    let window_ns = interval_ns.saturating_mul(u64::from(burst.max(1)));
    let ms = (window_ns / NS_PER_MS).saturating_mul(2);
    ms.clamp(MIN_TTL_MS, MAX_BUCKET_TTL_MS)
}

#[inline]
fn ceil_ns_to_sec(ns: u64) -> u32 {
    let sec = ns.saturating_add(NS_PER_SEC - 1) / NS_PER_SEC;
    core::cmp::min(sec.max(1), u64::from(u32::MAX)) as u32
}

fn adaptive_ban_triggered(ab: &AdaptiveBanConfig, violations: u32, accumulated_score: u32) -> bool {
    if ab.score_threshold == 0 && ab.violation_threshold == 0 {
        return violations >= DEFAULT_ADAPTIVE_VIOLATIONS;
    }
    let score_hit = ab.score_threshold > 0 && accumulated_score >= ab.score_threshold;
    let vio_hit = ab.violation_threshold > 0 && violations >= ab.violation_threshold;
    score_hit || vio_hit
}

fn next_adaptive_ban_tier(ab: &AdaptiveBanConfig, current_tier: u32) -> (u8, u32) {
    if ab.ban_tier_count > 0 {
        let max_tier = u32::from(ab.ban_tier_count.min(4));
        let next_tier = current_tier.saturating_add(1).min(max_tier);
        let sec = ab
            .ban_durations_sec
            .get(next_tier.saturating_sub(1) as usize)
            .copied()
            .unwrap_or(60)
            .max(1);
        (next_tier as u8, sec)
    } else {
        let max_tier = DEFAULT_ADAPTIVE_BANS_SEC.len() as u32;
        let next_tier = current_tier.saturating_add(1).min(max_tier);
        let sec = DEFAULT_ADAPTIVE_BANS_SEC
            .get(next_tier.saturating_sub(1) as usize)
            .copied()
            .unwrap_or(60);
        (next_tier as u8, sec)
    }
}

fn fail_closed_guest_error(
    err: GuestError,
    effective_mode: WafMode,
    rule_id: &[u8],
) -> RateDecision {
    let reason = if err.status == AbiStatus::ResourceExhausted {
        RateReason::StateCapacityExhausted
    } else {
        RateReason::StateError
    };
    RateDecision::blocked(effective_mode, false, reason, "ratelimit", rule_id, 1, 0, 0)
}

#[derive(Clone, Copy)]
struct DynRecord {
    window_start_ns: u64,
    strikes: u32,
    degrade_tier: u32,
    ban_tier: u32,
}

impl DynRecord {
    const EMPTY: Self = Self {
        window_start_ns: 0,
        strikes: 0,
        degrade_tier: 0,
        ban_tier: 0,
    };
}

struct ObservedDyn {
    present: bool,
    raw: [u8; DYN_RECORD_LEN],
    record: DynRecord,
}

impl ObservedDyn {
    const EMPTY: Self = Self {
        present: false,
        raw: [0; DYN_RECORD_LEN],
        record: DynRecord::EMPTY,
    };
}

fn read_dyn_state<H: HostTransport, const REQ: usize, const RESP: usize>(
    host: &mut HostClient<H, REQ, RESP>,
    key: &str,
) -> Result<ObservedDyn, GuestError> {
    let resp = host.state_get(key)?;
    if !resp.found {
        return Ok(ObservedDyn::EMPTY);
    }
    if let Some((raw, record)) = decode_dyn_record_with_bytes(resp.value) {
        return Ok(ObservedDyn {
            present: true,
            raw,
            record,
        });
    }
    Ok(ObservedDyn::EMPTY)
}

fn encode_dyn_record(rec: DynRecord) -> [u8; DYN_RECORD_LEN] {
    let mut out = [0_u8; DYN_RECORD_LEN];
    out[0..8].copy_from_slice(&rec.window_start_ns.to_be_bytes());
    out[8..12].copy_from_slice(&rec.strikes.to_be_bytes());
    out[12..16].copy_from_slice(&rec.degrade_tier.to_be_bytes());
    out[16..20].copy_from_slice(&rec.ban_tier.to_be_bytes());
    out
}

fn decode_dyn_record_with_bytes(raw: &[u8]) -> Option<([u8; DYN_RECORD_LEN], DynRecord)> {
    let bytes: [u8; DYN_RECORD_LEN] = raw.try_into().ok()?;
    let window_start_ns = u64::from_be_bytes(bytes[0..8].try_into().ok()?);
    let strikes = u32::from_be_bytes(bytes[8..12].try_into().ok()?);
    let degrade_tier = u32::from_be_bytes(bytes[12..16].try_into().ok()?);
    let ban_tier = u32::from_be_bytes(bytes[16..20].try_into().ok()?);
    Some((
        bytes,
        DynRecord {
            window_start_ns,
            strikes,
            degrade_tier,
            ban_tier,
        },
    ))
}

#[derive(Clone, Copy)]
struct VioRecord {
    window_start_ns: u64,
    violations: u32,
    accumulated_score: u32,
    ban_tier: u32,
}

impl VioRecord {
    const EMPTY: Self = Self {
        window_start_ns: 0,
        violations: 0,
        accumulated_score: 0,
        ban_tier: 0,
    };
}

struct ObservedVio {
    present: bool,
    raw: [u8; VIO_RECORD_LEN],
    record: VioRecord,
}

impl ObservedVio {
    const EMPTY: Self = Self {
        present: false,
        raw: [0; VIO_RECORD_LEN],
        record: VioRecord::EMPTY,
    };
}

fn read_vio_state<H: HostTransport, const REQ: usize, const RESP: usize>(
    host: &mut HostClient<H, REQ, RESP>,
    key: &str,
) -> Result<ObservedVio, GuestError> {
    let resp = host.state_get(key)?;
    if !resp.found {
        return Ok(ObservedVio::EMPTY);
    }
    if let Some((raw, record)) = decode_vio_record_with_bytes(resp.value) {
        return Ok(ObservedVio {
            present: true,
            raw,
            record,
        });
    }
    Ok(ObservedVio::EMPTY)
}

fn encode_vio_record(rec: VioRecord) -> [u8; VIO_RECORD_LEN] {
    let mut out = [0_u8; VIO_RECORD_LEN];
    out[0..8].copy_from_slice(&rec.window_start_ns.to_be_bytes());
    out[8..12].copy_from_slice(&rec.violations.to_be_bytes());
    out[12..16].copy_from_slice(&rec.accumulated_score.to_be_bytes());
    out[16..20].copy_from_slice(&rec.ban_tier.to_be_bytes());
    out
}

fn decode_vio_record_with_bytes(raw: &[u8]) -> Option<([u8; VIO_RECORD_LEN], VioRecord)> {
    let bytes: [u8; VIO_RECORD_LEN] = raw.try_into().ok()?;
    let window_start_ns = u64::from_be_bytes(bytes[0..8].try_into().ok()?);
    let violations = u32::from_be_bytes(bytes[8..12].try_into().ok()?);
    let accumulated_score = u32::from_be_bytes(bytes[12..16].try_into().ok()?);
    let ban_tier = u32::from_be_bytes(bytes[16..20].try_into().ok()?);
    Some((
        bytes,
        VioRecord {
            window_start_ns,
            violations,
            accumulated_score,
            ban_tier,
        },
    ))
}

fn decode_u64_be(raw: &[u8]) -> Option<([u8; 8], u64)> {
    let bytes: [u8; 8] = raw.try_into().ok()?;
    Some((bytes, u64::from_be_bytes(bytes)))
}

// ============================================================================
// Key construction (strict `waf:` prefix, visible ASCII, bounded <= 160 bytes)
// ============================================================================

struct KeyBuf {
    bytes: [u8; MAX_KEY_BYTES],
    len: usize,
}

impl KeyBuf {
    const fn new() -> Self {
        Self {
            bytes: [0; MAX_KEY_BYTES],
            len: 0,
        }
    }

    #[inline]
    fn push_byte(&mut self, b: u8) {
        if b.is_ascii()
            && b > 0x20
            && b < 0x7f
            && let Some(slot) = self.bytes.get_mut(self.len)
        {
            *slot = b;
            self.len += 1;
        }
    }

    #[inline]
    fn push_str(&mut self, s: &str) {
        for &b in s.as_bytes() {
            self.push_byte(b);
        }
    }

    fn push_sanitized(&mut self, raw: &[u8], max_len: usize, fallback: &str) {
        if raw.is_empty() {
            self.push_str(fallback);
            return;
        }
        let mut clean = true;
        for &b in raw {
            if !(b.is_ascii_alphanumeric() || matches!(b, b'.' | b'-' | b'_' | b':')) {
                clean = false;
                break;
            }
        }
        if clean && raw.len() <= max_len {
            for &b in raw {
                self.push_byte(b);
            }
        } else {
            let prefix_len = core::cmp::min(raw.len(), max_len.saturating_sub(17));
            for &b in raw.get(..prefix_len).unwrap_or(&[]) {
                if b.is_ascii_alphanumeric() || matches!(b, b'.' | b'-' | b'_') {
                    self.push_byte(b);
                } else {
                    self.push_byte(b'_');
                }
            }
            self.push_byte(b'-');
            self.push_u64_hex(fnv1a_64(raw));
        }
    }

    fn push_u64_hex(&mut self, value: u64) {
        const HEX: &[u8; 16] = b"0123456789abcdef";
        for shift in (0..16).rev() {
            let nibble = ((value >> (shift * 4)) & 0x0f) as usize;
            if let Some(&digit) = HEX.get(nibble) {
                self.push_byte(digit);
            }
        }
    }

    #[inline]
    fn as_str(&self) -> &str {
        let slice = self.bytes.get(..self.len).unwrap_or(&[]);
        // SAFETY: `push_byte` strictly writes visible ASCII bytes (`0x21..=0x7e`).
        unsafe { core::str::from_utf8_unchecked(slice) }
    }
}

/// Format an active ban key (`waf:ban:<scope_or_entry>:<source_key>`).
pub fn format_ban_key(scope: &[u8], source_ip: &[u8], out: &mut [u8]) -> usize {
    let kb = build_ban_key(scope, source_ip);
    let src = kb.as_str().as_bytes();
    let take = core::cmp::min(src.len(), out.len());
    if let (Some(dst), Some(s)) = (out.get_mut(..take), src.get(..take)) {
        dst.copy_from_slice(s);
    }
    take
}

fn build_ban_key(scope: &[u8], source_ip: &[u8]) -> KeyBuf {
    let mut kb = KeyBuf::new();
    kb.push_str("waf:ban:");
    kb.push_sanitized(scope, MAX_SCOPE_KEY_BYTES, "global");
    kb.push_byte(b':');
    kb.push_sanitized(source_ip, MAX_SOURCE_KEY_BYTES, "unknown");
    kb
}

fn build_rl_source_key(rule_id: &[u8], scope_entry: &[u8], source_ip: &[u8]) -> KeyBuf {
    let mut kb = KeyBuf::new();
    kb.push_str("waf:rl:");
    kb.push_sanitized(rule_id, MAX_RULE_ID_BYTES, "rule");
    if !scope_entry.is_empty() {
        kb.push_byte(b':');
        kb.push_sanitized(scope_entry, MAX_SCOPE_KEY_BYTES, "global");
    }
    kb.push_byte(b':');
    kb.push_sanitized(source_ip, MAX_SOURCE_KEY_BYTES, "unknown");
    kb
}

fn build_rl_global_key(rule_id: &[u8], scope_entry: &[u8]) -> KeyBuf {
    let mut kb = KeyBuf::new();
    kb.push_str("waf:rl:");
    kb.push_sanitized(rule_id, MAX_RULE_ID_BYTES, "rule");
    if !scope_entry.is_empty() {
        kb.push_byte(b':');
        kb.push_sanitized(scope_entry, MAX_SCOPE_KEY_BYTES, "global");
    }
    kb.push_str(":global");
    kb
}

fn build_dyn_key(rule_id: &[u8], scope_entry: &[u8], source_ip: &[u8]) -> KeyBuf {
    let mut kb = KeyBuf::new();
    kb.push_str("waf:dyn:");
    kb.push_sanitized(rule_id, MAX_RULE_ID_BYTES, "rule");
    if !scope_entry.is_empty() {
        kb.push_byte(b':');
        kb.push_sanitized(scope_entry, MAX_SCOPE_KEY_BYTES, "global");
    }
    kb.push_byte(b':');
    kb.push_sanitized(source_ip, MAX_SOURCE_KEY_BYTES, "unknown");
    kb
}

fn build_vio_key(scope: &[u8], source_ip: &[u8]) -> KeyBuf {
    let mut kb = KeyBuf::new();
    kb.push_str("waf:vio:");
    kb.push_sanitized(scope, MAX_SCOPE_KEY_BYTES, "global");
    kb.push_byte(b':');
    kb.push_sanitized(source_ip, MAX_SOURCE_KEY_BYTES, "unknown");
    kb
}

#[inline]
fn fnv1a_64(bytes: &[u8]) -> u64 {
    let mut hash: u64 = 0xcbf2_9ce4_8422_2325;
    for &byte in bytes {
        hash ^= u64::from(byte);
        hash = hash.wrapping_mul(0x0100_0000_01b3);
    }
    hash
}

// ============================================================================
// Compact deterministic JSON serializer & parser for `waf:ban:` values
// ============================================================================

/// Format a compact deterministic ban JSON record:
/// `{"rule_id":"...","reason":"...","source":"...","tier":1,"score":0,"expires_at_ms":...}`
pub fn format_ban_json(
    rule_id: &[u8],
    reason: &[u8],
    source: &[u8],
    tier: u8,
    score: u32,
    expires_at_ms: u64,
    out: &mut [u8],
) -> usize {
    let mut w = BufWriter::new(out);
    w.push_raw(b"{\"rule_id\":\"");
    w.push_json_escaped(rule_id, MAX_RULE_ID_BYTES);
    w.push_raw(b"\",\"reason\":\"");
    w.push_json_escaped(reason, 32);
    w.push_raw(b"\",\"source\":\"");
    w.push_json_escaped(source, MAX_SOURCE_KEY_BYTES);
    w.push_raw(b"\",\"tier\":");
    w.push_u64(u64::from(tier));
    w.push_raw(b",\"score\":");
    w.push_u64(u64::from(score));
    w.push_raw(b",\"expires_at_ms\":");
    w.push_u64(expires_at_ms);
    w.push_raw(b"}");
    w.len()
}

/// Parse a compact JSON ban record stored under `waf:ban:...`.
pub fn parse_ban_record(input: &[u8]) -> Option<BanRecord> {
    let mut p = BanJsonParser { input, pos: 0 };
    p.skip_ws();
    if p.take() != Some(b'{') {
        return None;
    }
    let mut rec = BanRecord::EMPTY;
    let mut any_field = false;
    p.skip_ws();
    if p.peek() == Some(b'}') {
        return None;
    }
    loop {
        let mut key = [0_u8; 24];
        let klen = p.parse_string_into(&mut key)?;
        p.skip_ws();
        if p.take() != Some(b':') {
            return None;
        }
        p.skip_ws();
        match key.get(..klen).unwrap_or(&[]) {
            b"rule_id" => {
                rec.rule_id_len = p.parse_string_into(&mut rec.rule_id)? as u8;
                any_field = true;
            }
            b"reason" => {
                rec.reason_len = p.parse_string_into(&mut rec.reason)? as u8;
                any_field = true;
            }
            b"source" => {
                rec.source_len = p.parse_string_into(&mut rec.source)? as u8;
                any_field = true;
            }
            b"tier" => {
                let v = p.parse_u64()?;
                rec.tier = core::cmp::min(v, 255) as u8;
                any_field = true;
            }
            b"score" => {
                let v = p.parse_u64()?;
                rec.score = core::cmp::min(v, u64::from(u32::MAX)) as u32;
                any_field = true;
            }
            b"expires_at_ms" => {
                rec.expires_at_ms = p.parse_u64()?;
                any_field = true;
            }
            _ => {
                p.skip_value()?;
            }
        }
        p.skip_ws();
        match p.take() {
            Some(b',') => continue,
            Some(b'}') => break,
            _ => return None,
        }
    }
    if any_field { Some(rec) } else { None }
}

struct BanJsonParser<'a> {
    input: &'a [u8],
    pos: usize,
}

impl BanJsonParser<'_> {
    #[inline]
    fn peek(&self) -> Option<u8> {
        self.input.get(self.pos).copied()
    }

    #[inline]
    fn take(&mut self) -> Option<u8> {
        let b = self.peek()?;
        self.pos += 1;
        Some(b)
    }

    fn skip_ws(&mut self) {
        while matches!(self.peek(), Some(b' ' | b'\t' | b'\r' | b'\n')) {
            self.pos += 1;
        }
    }

    fn parse_string_into(&mut self, dst: &mut [u8]) -> Option<usize> {
        self.skip_ws();
        if self.take() != Some(b'"') {
            return None;
        }
        let mut w = 0_usize;
        loop {
            match self.take()? {
                b'"' => return Some(w),
                b'\\' => {
                    let esc = self.take()?;
                    let ch = match esc {
                        b'"' => b'"',
                        b'\\' => b'\\',
                        b'/' => b'/',
                        b'n' => b'\n',
                        b'r' => b'\r',
                        b't' => b'\t',
                        _ => esc,
                    };
                    if let Some(slot) = dst.get_mut(w) {
                        *slot = ch;
                        w += 1;
                    }
                }
                b => {
                    if let Some(slot) = dst.get_mut(w) {
                        *slot = b;
                        w += 1;
                    }
                }
            }
        }
    }

    fn parse_u64(&mut self) -> Option<u64> {
        self.skip_ws();
        let mut val = 0_u64;
        let mut digits = 0_usize;
        while let Some(b) = self.peek() {
            if b.is_ascii_digit() {
                self.pos += 1;
                val = val.checked_mul(10)?.checked_add(u64::from(b - b'0'))?;
                digits += 1;
            } else {
                break;
            }
        }
        if digits > 0 { Some(val) } else { None }
    }

    fn skip_value(&mut self) -> Option<()> {
        self.skip_ws();
        match self.peek()? {
            b'"' => {
                let mut sink = [0_u8; 1];
                let _ = self.parse_string_into(&mut sink)?;
                Some(())
            }
            b'0'..=b'9' | b'-' => {
                if self.peek() == Some(b'-') {
                    self.pos += 1;
                }
                while self.peek().is_some_and(|b| b.is_ascii_digit()) {
                    self.pos += 1;
                }
                Some(())
            }
            b't' => {
                if self.input.get(self.pos..self.pos + 4) == Some(b"true") {
                    self.pos += 4;
                    Some(())
                } else {
                    None
                }
            }
            b'f' => {
                if self.input.get(self.pos..self.pos + 5) == Some(b"false") {
                    self.pos += 5;
                    Some(())
                } else {
                    None
                }
            }
            b'n' => {
                if self.input.get(self.pos..self.pos + 4) == Some(b"null") {
                    self.pos += 4;
                    Some(())
                } else {
                    None
                }
            }
            _ => None,
        }
    }
}

struct BufWriter<'a> {
    buf: &'a mut [u8],
    len: usize,
}

impl<'a> BufWriter<'a> {
    fn new(buf: &'a mut [u8]) -> Self {
        Self { buf, len: 0 }
    }

    #[inline]
    fn len(&self) -> usize {
        self.len
    }

    fn push_byte(&mut self, b: u8) {
        if let Some(slot) = self.buf.get_mut(self.len) {
            *slot = b;
            self.len += 1;
        }
    }

    fn push_raw(&mut self, bytes: &[u8]) {
        for &b in bytes {
            self.push_byte(b);
        }
    }

    fn push_json_escaped(&mut self, bytes: &[u8], max_in: usize) {
        let mut end = core::cmp::min(bytes.len(), max_in);
        while end > 0 && core::str::from_utf8(bytes.get(..end).unwrap_or(&[])).is_err() {
            end -= 1;
        }
        for &b in bytes.get(..end).unwrap_or(&[]) {
            match b {
                b'"' => self.push_raw(b"\\\""),
                b'\\' => self.push_raw(b"\\\\"),
                b'\n' | b'\r' | b'\t' => self.push_byte(b' '),
                0x00..=0x1f | 0x7f => {}
                _ => self.push_byte(b),
            }
        }
    }

    fn push_u64(&mut self, mut value: u64) {
        let mut digits = [0_u8; 20];
        let mut count = 0_usize;
        if value == 0 {
            self.push_byte(b'0');
            return;
        }
        while value > 0 {
            if let Some(slot) = digits.get_mut(count) {
                *slot = b'0' + (value % 10) as u8;
                count += 1;
            }
            value /= 10;
        }
        while count > 0 {
            count -= 1;
            if let Some(&d) = digits.get(count) {
                self.push_byte(d);
            }
        }
    }
}
