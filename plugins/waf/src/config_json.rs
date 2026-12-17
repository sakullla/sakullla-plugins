use crate::engine::{
    AdaptiveBanConfig, Category, CompiledCondition, CompiledCustomRule, CompiledExclusion,
    CompiledRateRule, CondField, CondOp, ConfigError, EXCL_FLAG_ALL_RULES, EXCL_FLAG_ENABLED,
    EXCL_FLAG_EXACT_PATH, EntryOverlay, MAX_BODY_INSPECT_MAX_BYTES, MAX_CONDITIONS_PER_RULE,
    MAX_OVERLAY_EXCLUSIONS, MAX_OVERLAY_RATE_RULES, MIN_BODY_INSPECT_MAX_BYTES, OverrideMode,
    PreparedConfig, RuleAction, RuleOverride, TruncatedBodyAction, WafMode, WafProfile, ascii_mask,
    index::{
        MAX_CONDITIONS, MAX_CUSTOM_RULES, MAX_EXCLUSIONS, MAX_RATE_RULES, METHOD_MASK_ALL,
        RegexPoolError, Span, method_bit,
    },
    normalize::{NormalizeOptions, normalize_into},
    parse_i64_ascii, valid_id,
};

pub const MAX_OVERLAY_JSON_BYTES: usize = 32 * 1024;

#[inline]
fn sub(buf: &[u8], len: usize) -> &[u8] {
    buf.get(..len).unwrap_or(&[])
}

#[derive(Clone, Copy, Debug, Eq, PartialEq)]
pub enum ConfigDecodeError {
    InvalidJson,
    UnknownField,
    DuplicateField,
    MissingField,
    InvalidValue,
    Prepare(ConfigError),
}

pub fn decode_config(input: &[u8]) -> Result<PreparedConfig, ConfigDecodeError> {
    let mut staging = PreparedConfig::managed_only(WafMode::Observe);
    decode_config_into_staging(input, &mut staging)?;
    staging.commit_arena_slot();
    Ok(staging)
}

/// Decode JSON WAF configuration atomically into `out` without large stack copies.
/// On error, `out` (and its backing `.bss` arena slot on `wasm32`) remains untouched.
#[allow(dead_code)]
pub fn decode_config_into(input: &[u8], out: &mut PreparedConfig) -> Result<(), ConfigDecodeError> {
    let mut staging = PreparedConfig::managed_only(WafMode::Observe);
    decode_config_into_staging(input, &mut staging)?;
    staging.commit_arena_slot();
    *out = staging;
    Ok(())
}

fn decode_config_into_staging(
    input: &[u8],
    out: &mut PreparedConfig,
) -> Result<(), ConfigDecodeError> {
    out.reset();
    let trimmed = trim_ascii(input);
    if trimmed.is_empty() {
        out.rebuild_indexes();
        return Ok(());
    }
    let mut parser = Parser {
        input: trimmed,
        offset: 0,
    };

    let mut seen_mode = false;
    let mut seen_default_mode = false;
    let mut seen_profile = false;
    let mut seen_threshold = false;
    let mut seen_body_max = false;
    let mut seen_trunc_action = false;
    let mut seen_group_overrides = false;
    let mut seen_rule_overrides = false;
    let mut seen_custom_rules = false;
    let mut seen_exclusions = false;
    let mut seen_rate_rules = false;
    let mut seen_adaptive_ban = false;
    let mut seen_block_response = false;

    let mut mode_val: Option<WafMode> = None;
    let mut default_mode_val: Option<WafMode> = None;

    parser.expect(b'{')?;
    if !parser.consume(b'}') {
        loop {
            let mut key = [0_u8; 32];
            let key_len = parser.string_ascii_into(&mut key)?;
            parser.expect(b':')?;
            match sub(&key, key_len) {
                b"mode" => {
                    if seen_mode {
                        return Err(ConfigDecodeError::DuplicateField);
                    }
                    seen_mode = true;
                    mode_val = Some(parser.parse_mode()?);
                }
                b"default_mode" => {
                    if seen_default_mode {
                        return Err(ConfigDecodeError::DuplicateField);
                    }
                    seen_default_mode = true;
                    default_mode_val = Some(parser.parse_mode()?);
                }
                b"profile" => {
                    if seen_profile {
                        return Err(ConfigDecodeError::DuplicateField);
                    }
                    seen_profile = true;
                    out.profile = parser.parse_profile()?;
                }
                b"anomaly_threshold" => {
                    if seen_threshold {
                        return Err(ConfigDecodeError::DuplicateField);
                    }
                    seen_threshold = true;
                    let val = parser.parse_u32()?;
                    if val == 0 || val > 100 {
                        return Err(ConfigDecodeError::Prepare(ConfigError::InvalidThreshold));
                    }
                    out.anomaly_threshold = val as u16;
                }
                b"body_inspect_max_bytes" => {
                    if seen_body_max {
                        return Err(ConfigDecodeError::DuplicateField);
                    }
                    seen_body_max = true;
                    let val = parser.parse_u32()?;
                    if !(MIN_BODY_INSPECT_MAX_BYTES..=MAX_BODY_INSPECT_MAX_BYTES).contains(&val) {
                        return Err(ConfigDecodeError::Prepare(ConfigError::InvalidBodyLimit));
                    }
                    out.body_inspect_max_bytes = val;
                }
                b"body_truncated_action" | b"truncated_body_action" => {
                    if seen_trunc_action {
                        return Err(ConfigDecodeError::DuplicateField);
                    }
                    seen_trunc_action = true;
                    out.body_truncated_action = parser.parse_truncated_action()?;
                }
                b"rule_group_overrides" => {
                    if seen_group_overrides {
                        return Err(ConfigDecodeError::DuplicateField);
                    }
                    seen_group_overrides = true;
                    parser.parse_group_overrides(&mut out.arena_mut().group_overrides)?;
                }
                b"rule_overrides" => {
                    if seen_rule_overrides {
                        return Err(ConfigDecodeError::DuplicateField);
                    }
                    seen_rule_overrides = true;
                    parser.parse_rule_overrides(&mut out.arena_mut().rule_overrides)?;
                }
                b"custom_rules" => {
                    if seen_custom_rules {
                        return Err(ConfigDecodeError::DuplicateField);
                    }
                    seen_custom_rules = true;
                    parser.parse_custom_rules(out)?;
                }
                b"exclusions" => {
                    if seen_exclusions {
                        return Err(ConfigDecodeError::DuplicateField);
                    }
                    seen_exclusions = true;
                    parser.parse_config_exclusions(out)?;
                }
                b"rate_rules" => {
                    if seen_rate_rules {
                        return Err(ConfigDecodeError::DuplicateField);
                    }
                    seen_rate_rules = true;
                    parser.parse_config_rate_rules(out)?;
                }
                b"adaptive_ban" => {
                    if seen_adaptive_ban {
                        return Err(ConfigDecodeError::DuplicateField);
                    }
                    seen_adaptive_ban = true;
                    out.arena_mut().adaptive_ban = parser.parse_adaptive_ban()?;
                }
                b"block_response" => {
                    if seen_block_response {
                        return Err(ConfigDecodeError::DuplicateField);
                    }
                    seen_block_response = true;
                    let (code, msg_buf, msg_len) = parser.parse_block_response()?;
                    out.block_status_code = code.unwrap_or(0);
                    if msg_len > 0 {
                        out.block_message = out
                            .arena_mut()
                            .strings
                            .push(sub(&msg_buf, msg_len))
                            .ok_or(ConfigDecodeError::Prepare(ConfigError::PoolExhausted))?;
                    }
                }
                _ => return Err(ConfigDecodeError::UnknownField),
            }
            if parser.consume(b'}') {
                break;
            }
            parser.expect(b',')?;
        }
    }
    parser.space();
    if parser.offset != trimmed.len() {
        return Err(ConfigDecodeError::InvalidJson);
    }

    out.mode = default_mode_val.or(mode_val).unwrap_or(WafMode::Observe);

    // Post-parse validation: verify all exclusion rule_id and custom rule skip_rule_id references
    // exist in managed or custom rules.
    let custom_count = out.arena().custom_count as usize;
    for i in 0..custom_count {
        let Some(&rule) = out.arena().custom_rules.get(i) else {
            break;
        };
        if !rule.skip_rule_id.is_empty() {
            let rid_bytes = out.arena().strings.get(rule.skip_rule_id);
            let rid_str =
                core::str::from_utf8(rid_bytes).map_err(|_| ConfigDecodeError::InvalidValue)?;
            if PreparedConfig::managed_rule_index(rid_str).is_none()
                && !out.has_custom_rule_id(rid_bytes)
            {
                return Err(ConfigDecodeError::Prepare(ConfigError::UnknownExcludedRule));
            }
        }
    }

    let excl_count = out.arena().exclusion_count as usize;
    for i in 0..excl_count {
        let Some(&excl) = out.arena().exclusions.get(i) else {
            break;
        };
        if (excl.flags & EXCL_FLAG_ALL_RULES) == 0 && !excl.rule_id.is_empty() {
            let rid_bytes = out.arena().strings.get(excl.rule_id);
            let rid_str =
                core::str::from_utf8(rid_bytes).map_err(|_| ConfigDecodeError::InvalidValue)?;
            if PreparedConfig::managed_rule_index(rid_str).is_none()
                && !out.has_custom_rule_id(rid_bytes)
            {
                return Err(ConfigDecodeError::Prepare(ConfigError::UnknownExcludedRule));
            }
        }
    }

    if out.arena().custom_count > 0 || out.arena().exclusion_count > 0 {
        out.rebuild_indexes();
    }
    Ok(())
}

/// Legacy v0.2.4 mode-only overlay decoder (preserved for `lib.rs` compatibility).
pub fn decode_overlay(input: &[u8]) -> Result<Option<WafMode>, ConfigDecodeError> {
    let input = trim_ascii(input);
    if input.is_empty() || input == b"null" {
        return Ok(None);
    }
    if input == br#"{"mode":"deny"}"# {
        return Ok(Some(WafMode::Deny));
    }
    if input == br#"{"mode":"observe"}"# {
        return Ok(Some(WafMode::Observe));
    }
    let mut parser = Parser { input, offset: 0 };
    let mut mode = None;
    parser.expect(b'{')?;
    if !parser.consume(b'}') {
        loop {
            let mut key = [0_u8; 24];
            let key_len = parser.string_ascii_into(&mut key)?;
            parser.expect(b':')?;
            match sub(&key, key_len) {
                b"mode" => {
                    if mode.is_some() {
                        return Err(ConfigDecodeError::DuplicateField);
                    }
                    let mut value = [0_u8; 16];
                    let length = parser.string_ascii_into(&mut value)?;
                    let value = trim_ascii(sub(&value, length));
                    mode = Some(match value {
                        b"deny" => WafMode::Deny,
                        b"observe" => WafMode::Observe,
                        _ => return Err(ConfigDecodeError::InvalidValue),
                    });
                }
                _ => return Err(ConfigDecodeError::UnknownField),
            }
            if parser.consume(b'}') {
                break;
            }
            parser.expect(b',')?;
        }
    }
    parser.space();
    if parser.offset != input.len() {
        return Err(ConfigDecodeError::InvalidJson);
    }
    match mode {
        Some(mode) => Ok(Some(mode)),
        None => Err(ConfigDecodeError::MissingField),
    }
}

/// Decode structured per-entry WAF overlay (up to 32 KiB JSON), backward-compatible with
/// v0.2.4 `{"mode":"observe"|"deny"}` overlays.
pub fn decode_entry_overlay(input: &[u8]) -> Result<Option<EntryOverlay>, ConfigDecodeError> {
    let trimmed = trim_ascii(input);
    if trimmed.is_empty() || trimmed == b"null" {
        return Ok(None);
    }
    if trimmed.len() > MAX_OVERLAY_JSON_BYTES {
        return Err(ConfigDecodeError::InvalidValue);
    }

    let mut overlay = EntryOverlay::EMPTY;
    let mut parser = Parser {
        input: trimmed,
        offset: 0,
    };

    let mut seen_mode = false;
    let mut seen_profile = false;
    let mut seen_threshold = false;
    let mut seen_body_max = false;
    let mut seen_trunc_action = false;
    let mut seen_disabled_groups = false;
    let mut seen_disabled_rules = false;
    let mut seen_rule_overrides = false;
    let mut seen_exclusions = false;
    let mut seen_rate_rules = false;
    let mut seen_block_response = false;

    parser.expect(b'{')?;
    if !parser.consume(b'}') {
        loop {
            let mut key = [0_u8; 32];
            let key_len = parser.string_ascii_into(&mut key)?;
            parser.expect(b':')?;
            match sub(&key, key_len) {
                b"mode" => {
                    if seen_mode {
                        return Err(ConfigDecodeError::DuplicateField);
                    }
                    seen_mode = true;
                    overlay.mode = Some(parser.parse_mode()?);
                }
                b"profile" => {
                    if seen_profile {
                        return Err(ConfigDecodeError::DuplicateField);
                    }
                    seen_profile = true;
                    overlay.profile = Some(parser.parse_profile()?);
                }
                b"anomaly_threshold" => {
                    if seen_threshold {
                        return Err(ConfigDecodeError::DuplicateField);
                    }
                    seen_threshold = true;
                    let val = parser.parse_u32()?;
                    if val == 0 || val > 100 {
                        return Err(ConfigDecodeError::Prepare(ConfigError::InvalidThreshold));
                    }
                    overlay.anomaly_threshold = Some(val as u16);
                }
                b"body_inspect_max_bytes" => {
                    if seen_body_max {
                        return Err(ConfigDecodeError::DuplicateField);
                    }
                    seen_body_max = true;
                    let val = parser.parse_u32()?;
                    if !(MIN_BODY_INSPECT_MAX_BYTES..=MAX_BODY_INSPECT_MAX_BYTES).contains(&val) {
                        return Err(ConfigDecodeError::Prepare(ConfigError::InvalidBodyLimit));
                    }
                    overlay.body_inspect_max_bytes = Some(val);
                }
                b"body_truncated_action" | b"truncated_body_action" => {
                    if seen_trunc_action {
                        return Err(ConfigDecodeError::DuplicateField);
                    }
                    seen_trunc_action = true;
                    overlay.body_truncated_action = Some(parser.parse_truncated_action()?);
                }
                b"disabled_groups" => {
                    if seen_disabled_groups {
                        return Err(ConfigDecodeError::DuplicateField);
                    }
                    seen_disabled_groups = true;
                    overlay.disabled_groups_mask = parser.parse_category_list()?;
                }
                b"disabled_rules" => {
                    if seen_disabled_rules {
                        return Err(ConfigDecodeError::DuplicateField);
                    }
                    seen_disabled_rules = true;
                    parser.parse_disabled_rules(&mut overlay.rule_overrides)?;
                    overlay.has_rule_overrides = true;
                }
                b"rule_overrides" => {
                    if seen_rule_overrides {
                        return Err(ConfigDecodeError::DuplicateField);
                    }
                    seen_rule_overrides = true;
                    parser.parse_rule_overrides(&mut overlay.rule_overrides)?;
                    overlay.has_rule_overrides = true;
                }
                b"extra_exclusions" | b"exclusions" => {
                    if seen_exclusions {
                        return Err(ConfigDecodeError::DuplicateField);
                    }
                    seen_exclusions = true;
                    parser.parse_overlay_exclusions(&mut overlay)?;
                }
                b"rate_rules" => {
                    if seen_rate_rules {
                        return Err(ConfigDecodeError::DuplicateField);
                    }
                    seen_rate_rules = true;
                    parser.parse_overlay_rate_rules(&mut overlay)?;
                }
                b"block_response" => {
                    if seen_block_response {
                        return Err(ConfigDecodeError::DuplicateField);
                    }
                    seen_block_response = true;
                    let (code, msg_buf, msg_len) = parser.parse_block_response()?;
                    overlay.block_status_code = code;
                    if msg_len > 0 {
                        overlay.block_message = overlay
                            .strings
                            .push(sub(&msg_buf, msg_len))
                            .ok_or(ConfigDecodeError::Prepare(ConfigError::PoolExhausted))?;
                    }
                }
                _ => return Err(ConfigDecodeError::UnknownField),
            }
            if parser.consume(b'}') {
                break;
            }
            parser.expect(b',')?;
        }
    }
    parser.space();
    if parser.offset != trimmed.len() {
        return Err(ConfigDecodeError::InvalidJson);
    }
    Ok(Some(overlay))
}

fn trim_ascii(input: &[u8]) -> &[u8] {
    let mut start = 0;
    let mut end = input.len();
    while start < end && matches!(input.get(start), Some(&b' ' | &b'\n' | &b'\r' | &b'\t')) {
        start += 1;
    }
    while end > start && matches!(input.get(end - 1), Some(&b' ' | &b'\n' | &b'\r' | &b'\t')) {
        end -= 1;
    }
    input.get(start..end).unwrap_or(&[])
}

struct Parser<'a> {
    input: &'a [u8],
    offset: usize,
}

impl Parser<'_> {
    fn parse_mode(&mut self) -> Result<WafMode, ConfigDecodeError> {
        let mut buf = [0_u8; 16];
        let len = self.string_ascii_into(&mut buf)?;
        match trim_ascii(sub(&buf, len)) {
            b"observe" => Ok(WafMode::Observe),
            b"deny" => Ok(WafMode::Deny),
            b"off" => Ok(WafMode::Off),
            _ => Err(ConfigDecodeError::InvalidValue),
        }
    }

    fn parse_profile(&mut self) -> Result<WafProfile, ConfigDecodeError> {
        let mut buf = [0_u8; 16];
        let len = self.string_ascii_into(&mut buf)?;
        match trim_ascii(sub(&buf, len)) {
            b"relaxed" => Ok(WafProfile::Relaxed),
            b"balanced" => Ok(WafProfile::Balanced),
            b"strict" => Ok(WafProfile::Strict),
            _ => Err(ConfigDecodeError::InvalidValue),
        }
    }

    fn parse_truncated_action(&mut self) -> Result<TruncatedBodyAction, ConfigDecodeError> {
        let mut buf = [0_u8; 24];
        let len = self.string_ascii_into(&mut buf)?;
        match trim_ascii(sub(&buf, len)) {
            b"allow_silent" => Ok(TruncatedBodyAction::AllowSilent),
            b"observe_skip" => Ok(TruncatedBodyAction::ObserveSkip),
            b"deny" => Ok(TruncatedBodyAction::Deny),
            _ => Err(ConfigDecodeError::InvalidValue),
        }
    }

    fn parse_override_mode_str(val: &[u8]) -> Result<OverrideMode, ConfigDecodeError> {
        if val.eq_ignore_ascii_case(b"deny") || val.eq_ignore_ascii_case(b"enabled") {
            Ok(OverrideMode::Deny)
        } else if val.eq_ignore_ascii_case(b"observe") {
            Ok(OverrideMode::Observe)
        } else if val.eq_ignore_ascii_case(b"off") || val.eq_ignore_ascii_case(b"disabled") {
            Ok(OverrideMode::Off)
        } else {
            Err(ConfigDecodeError::InvalidValue)
        }
    }

    fn parse_override_value(
        &mut self,
        allow_score: bool,
    ) -> Result<RuleOverride, ConfigDecodeError> {
        self.space();
        if self.peek() == Some(b'"') {
            let mut val = [0_u8; 16];
            let len = self.string_ascii_into(&mut val)?;
            let mode = Self::parse_override_mode_str(sub(&val, len))?;
            return Ok(RuleOverride { mode, score: 0 });
        }
        self.expect(b'{')?;
        let mut mode: Option<OverrideMode> = None;
        let mut enabled: Option<bool> = None;
        let mut score: u8 = 0;
        let mut seen_score = false;
        if !self.consume(b'}') {
            loop {
                let mut key = [0_u8; 16];
                let klen = self.string_ascii_into(&mut key)?;
                self.expect(b':')?;
                match sub(&key, klen) {
                    b"mode" => {
                        if mode.is_some() {
                            return Err(ConfigDecodeError::DuplicateField);
                        }
                        let mut val = [0_u8; 16];
                        let len = self.string_ascii_into(&mut val)?;
                        mode = Some(Self::parse_override_mode_str(sub(&val, len))?);
                    }
                    b"enabled" => {
                        if enabled.is_some() {
                            return Err(ConfigDecodeError::DuplicateField);
                        }
                        enabled = Some(self.parse_bool()?);
                    }
                    b"score" if allow_score => {
                        if seen_score {
                            return Err(ConfigDecodeError::DuplicateField);
                        }
                        seen_score = true;
                        let s = self.parse_u32()?;
                        if s == 0 || s > 10 {
                            return Err(ConfigDecodeError::InvalidValue);
                        }
                        score = s as u8;
                    }
                    _ => return Err(ConfigDecodeError::UnknownField),
                }
                if self.consume(b'}') {
                    break;
                }
                self.expect(b',')?;
            }
        }
        let resolved_mode = match (mode, enabled) {
            (Some(m), Some(false)) => {
                let _ = m;
                OverrideMode::Off
            }
            (Some(m), _) => m,
            (None, Some(false)) => OverrideMode::Off,
            (None, Some(true)) => OverrideMode::Deny,
            (None, None) => {
                if seen_score {
                    OverrideMode::Inherit
                } else {
                    return Err(ConfigDecodeError::MissingField);
                }
            }
        };
        Ok(RuleOverride {
            mode: resolved_mode,
            score,
        })
    }

    fn parse_group_overrides(
        &mut self,
        overrides: &mut [OverrideMode; 16],
    ) -> Result<(), ConfigDecodeError> {
        self.expect(b'{')?;
        let mut seen_mask = 0_u16;
        if self.consume(b'}') {
            return Ok(());
        }
        loop {
            let mut key = [0_u8; 32];
            let klen = self.string_ascii_into(&mut key)?;
            self.expect(b':')?;
            let cat = Category::parse(sub(&key, klen))
                .ok_or(ConfigDecodeError::Prepare(ConfigError::UnknownRuleGroup))?;
            if (seen_mask & cat.bit()) != 0 {
                return Err(ConfigDecodeError::DuplicateField);
            }
            seen_mask |= cat.bit();
            let ro = self.parse_override_value(false)?;
            if let Some(slot) = overrides.get_mut(cat as usize) {
                *slot = ro.mode;
            }
            if self.consume(b'}') {
                break;
            }
            self.expect(b',')?;
        }
        Ok(())
    }

    fn parse_rule_overrides(
        &mut self,
        overrides: &mut [RuleOverride],
    ) -> Result<(), ConfigDecodeError> {
        self.expect(b'{')?;
        if self.consume(b'}') {
            return Ok(());
        }
        let mut seen = [0_u64; 3];
        loop {
            let mut key = [0_u8; 48];
            let klen = self.string_ascii_into(&mut key)?;
            self.expect(b':')?;
            let id_str = core::str::from_utf8(sub(&key, klen))
                .map_err(|_| ConfigDecodeError::InvalidValue)?;
            let idx = PreparedConfig::managed_rule_index(id_str)
                .ok_or(ConfigDecodeError::Prepare(ConfigError::UnknownRuleOverride))?;
            if let Some(word) = seen.get_mut(idx >> 6) {
                let bit = 1_u64 << (idx & 63);
                if (*word & bit) != 0 {
                    return Err(ConfigDecodeError::DuplicateField);
                }
                *word |= bit;
            }
            let ro = self.parse_override_value(true)?;
            if let Some(slot) = overrides.get_mut(idx) {
                *slot = ro;
            }
            if self.consume(b'}') {
                break;
            }
            self.expect(b',')?;
        }
        Ok(())
    }

    fn parse_category_list(&mut self) -> Result<u16, ConfigDecodeError> {
        self.expect(b'[')?;
        let mut mask = 0_u16;
        if self.consume(b']') {
            return Ok(0);
        }
        loop {
            let mut name = [0_u8; 32];
            let len = self.string_ascii_into(&mut name)?;
            let cat = Category::parse(sub(&name, len))
                .ok_or(ConfigDecodeError::Prepare(ConfigError::UnknownRuleGroup))?;
            mask |= cat.bit();
            if self.consume(b']') {
                return Ok(mask);
            }
            self.expect(b',')?;
        }
    }

    fn parse_disabled_rules(
        &mut self,
        overrides: &mut [RuleOverride],
    ) -> Result<(), ConfigDecodeError> {
        self.expect(b'[')?;
        if self.consume(b']') {
            return Ok(());
        }
        loop {
            let mut id_buf = [0_u8; 48];
            let len = self.string_ascii_into(&mut id_buf)?;
            let id_str = core::str::from_utf8(sub(&id_buf, len))
                .map_err(|_| ConfigDecodeError::InvalidValue)?;
            let idx = PreparedConfig::managed_rule_index(id_str)
                .ok_or(ConfigDecodeError::Prepare(ConfigError::UnknownRuleOverride))?;
            if let Some(slot) = overrides.get_mut(idx) {
                slot.mode = OverrideMode::Off;
            }
            if self.consume(b']') {
                return Ok(());
            }
            self.expect(b',')?;
        }
    }

    fn parse_custom_rules(&mut self, out: &mut PreparedConfig) -> Result<(), ConfigDecodeError> {
        self.expect(b'[')?;
        if self.consume(b']') {
            return Ok(());
        }
        loop {
            if (out.arena().custom_count as usize) >= MAX_CUSTOM_RULES {
                return Err(ConfigDecodeError::Prepare(ConfigError::TooManyRules));
            }
            self.parse_single_custom_rule(out)?;
            if self.consume(b']') {
                return Ok(());
            }
            self.expect(b',')?;
        }
    }

    fn parse_single_custom_rule(
        &mut self,
        out: &mut PreparedConfig,
    ) -> Result<(), ConfigDecodeError> {
        self.expect(b'{')?;
        if self.consume(b'}') {
            return Err(ConfigDecodeError::MissingField);
        }

        let mut id_buf = [0_u8; 48];
        let mut id_len = 0_usize;
        let mut seen_id = false;

        let mut legacy_target: Option<CondField> = None;
        let mut legacy_needle = [0_u8; 256];
        let mut legacy_needle_len = 0_usize;
        let mut seen_legacy_needle = false;

        let mut logic_all = true;
        let mut seen_logic = false;
        let mut action = RuleAction::Deny;
        let mut seen_action = false;
        let mut score: u8 = 0;
        let mut seen_score = false;
        let mut enabled = true;
        let mut seen_enabled = false;
        let mut priority: i16 = 0;
        let mut seen_priority = false;
        let mut skip_group_mask = 0_u16;
        let mut seen_skip_groups = false;
        let mut skip_rule_id_buf = [0_u8; 48];
        let mut skip_rule_id_len = 0_usize;
        let mut seen_skip_rule_id = false;
        let mut seen_name = false;
        let mut seen_desc = false;

        let mut seen_conditions = false;
        let cond_start = out.arena().condition_count;
        let mut cond_count: u8 = 0;

        loop {
            let mut key = [0_u8; 24];
            let klen = self.string_ascii_into(&mut key)?;
            self.expect(b':')?;
            match sub(&key, klen) {
                b"id" => {
                    if seen_id {
                        return Err(ConfigDecodeError::DuplicateField);
                    }
                    seen_id = true;
                    id_len = self.string_ascii_into(&mut id_buf)?;
                }
                b"name" => {
                    if seen_name {
                        return Err(ConfigDecodeError::DuplicateField);
                    }
                    seen_name = true;
                    let mut tmp = [0_u8; 128];
                    let _ = self.string_utf8_into(&mut tmp)?;
                }
                b"description" | b"note" => {
                    if seen_desc {
                        return Err(ConfigDecodeError::DuplicateField);
                    }
                    seen_desc = true;
                    let mut tmp = [0_u8; 256];
                    let _ = self.string_utf8_into(&mut tmp)?;
                }
                b"target" => {
                    if legacy_target.is_some() {
                        return Err(ConfigDecodeError::DuplicateField);
                    }
                    let mut val = [0_u8; 16];
                    let len = self.string_ascii_into(&mut val)?;
                    legacy_target = Some(
                        CondField::parse(sub(&val, len)).ok_or(ConfigDecodeError::InvalidValue)?,
                    );
                }
                b"needle" => {
                    if seen_legacy_needle {
                        return Err(ConfigDecodeError::DuplicateField);
                    }
                    seen_legacy_needle = true;
                    legacy_needle_len = self.string_ascii_into(&mut legacy_needle)?;
                }
                b"logic" => {
                    if seen_logic {
                        return Err(ConfigDecodeError::DuplicateField);
                    }
                    seen_logic = true;
                    let mut val = [0_u8; 8];
                    let len = self.string_ascii_into(&mut val)?;
                    logic_all = match sub(&val, len) {
                        b"all" | b"and" => true,
                        b"any" | b"or" => false,
                        _ => return Err(ConfigDecodeError::InvalidValue),
                    };
                }
                b"action" => {
                    if seen_action {
                        return Err(ConfigDecodeError::DuplicateField);
                    }
                    seen_action = true;
                    let mut val = [0_u8; 16];
                    let len = self.string_ascii_into(&mut val)?;
                    action =
                        RuleAction::parse(sub(&val, len)).ok_or(ConfigDecodeError::InvalidValue)?;
                }
                b"score" => {
                    if seen_score {
                        return Err(ConfigDecodeError::DuplicateField);
                    }
                    seen_score = true;
                    let s = self.parse_u32()?;
                    if s == 0 || s > 100 {
                        return Err(ConfigDecodeError::InvalidValue);
                    }
                    score = s as u8;
                }
                b"enabled" => {
                    if seen_enabled {
                        return Err(ConfigDecodeError::DuplicateField);
                    }
                    seen_enabled = true;
                    enabled = self.parse_bool()?;
                }
                b"priority" => {
                    if seen_priority {
                        return Err(ConfigDecodeError::DuplicateField);
                    }
                    seen_priority = true;
                    let p = self.parse_i64()?;
                    if !(-10_000..=10_000).contains(&p) {
                        return Err(ConfigDecodeError::InvalidValue);
                    }
                    priority = p as i16;
                }
                b"skip_groups" => {
                    if seen_skip_groups {
                        return Err(ConfigDecodeError::DuplicateField);
                    }
                    seen_skip_groups = true;
                    skip_group_mask = self.parse_category_list()?;
                }
                b"skip_rule_id" => {
                    if seen_skip_rule_id {
                        return Err(ConfigDecodeError::DuplicateField);
                    }
                    seen_skip_rule_id = true;
                    skip_rule_id_len = self.string_ascii_into(&mut skip_rule_id_buf)?;
                }
                b"conditions" => {
                    if seen_conditions {
                        return Err(ConfigDecodeError::DuplicateField);
                    }
                    seen_conditions = true;
                    cond_count = self.parse_conditions(out)?;
                }
                _ => return Err(ConfigDecodeError::UnknownField),
            }
            if self.consume(b'}') {
                break;
            }
            self.expect(b',')?;
        }

        if !seen_id {
            return Err(ConfigDecodeError::MissingField);
        }
        let id_bytes = sub(&id_buf, id_len);
        if !valid_id(id_bytes) {
            return Err(ConfigDecodeError::Prepare(ConfigError::InvalidRuleId));
        }
        if out.has_custom_rule_id(id_bytes) {
            return Err(ConfigDecodeError::Prepare(ConfigError::DuplicateRuleId));
        }

        // Convert legacy `{target, needle}` form into a single `Contains` condition.
        if !seen_conditions {
            let Some(field) = legacy_target else {
                return Err(ConfigDecodeError::MissingField);
            };
            if !seen_legacy_needle {
                return Err(ConfigDecodeError::MissingField);
            }
            let needle = sub(&legacy_needle, legacy_needle_len);
            if needle.len() < 2 || !needle.is_ascii() {
                return Err(ConfigDecodeError::Prepare(ConfigError::InvalidNeedle));
            }
            let arena = out.arena_mut();
            let cidx = arena.condition_count as usize;
            if cidx >= MAX_CONDITIONS {
                return Err(ConfigDecodeError::Prepare(ConfigError::TooManyConditions));
            }
            let val_span = arena
                .strings
                .push_ascii_lowercase(needle)
                .ok_or(ConfigDecodeError::Prepare(ConfigError::PoolExhausted))?;
            let (mask_lo, mask_hi) = ascii_mask(arena.strings.get(val_span));
            let cslot = arena
                .conditions
                .get_mut(cidx)
                .ok_or(ConfigDecodeError::Prepare(ConfigError::TooManyConditions))?;
            *cslot = CompiledCondition {
                field,
                op: CondOp::Contains,
                negate: false,
                raw_view: false,
                header_name: Span::EMPTY,
                value: val_span,
                aux_idx: u16::MAX,
                _pad: 0,
                num_or_mask64: mask_lo | mask_hi,
            };
            arena.condition_count += 1;
            cond_count = 1;
        } else if legacy_target.is_some() || seen_legacy_needle {
            return Err(ConfigDecodeError::InvalidValue);
        }

        if cond_count == 0 {
            return Err(ConfigDecodeError::Prepare(ConfigError::InvalidCondition));
        }

        let arena = out.arena_mut();
        let mut uses_body = false;
        let mut method_mask = METHOD_MASK_ALL;
        for ci in cond_start as usize..(cond_start as usize + cond_count as usize) {
            let Some(&c) = arena.conditions.get(ci) else {
                break;
            };
            if c.field == CondField::Body {
                uses_body = true;
            }
            if logic_all
                && c.field == CondField::Method
                && c.op == CondOp::Equals
                && !c.negate
                && !c.value.is_empty()
            {
                let mval = arena.strings.get(c.value);
                method_mask &= method_bit(mval);
            }
        }

        let id_span = arena
            .strings
            .push(id_bytes)
            .ok_or(ConfigDecodeError::Prepare(ConfigError::PoolExhausted))?;
        let skip_rule_span = if skip_rule_id_len > 0 {
            let srid = sub(&skip_rule_id_buf, skip_rule_id_len);
            if !valid_id(srid) {
                return Err(ConfigDecodeError::Prepare(ConfigError::InvalidRuleId));
            }
            arena
                .strings
                .push(srid)
                .ok_or(ConfigDecodeError::Prepare(ConfigError::PoolExhausted))?
        } else {
            Span::EMPTY
        };

        let slot = arena.custom_count as usize;
        let rslot = arena
            .custom_rules
            .get_mut(slot)
            .ok_or(ConfigDecodeError::Prepare(ConfigError::TooManyRules))?;
        *rslot = CompiledCustomRule {
            id: id_span,
            skip_rule_id: skip_rule_span,
            cond_start,
            priority,
            method_mask,
            skip_group_mask,
            cond_count,
            logic_all,
            action,
            score,
            enabled,
            uses_body,
        };
        arena.custom_count += 1;
        Ok(())
    }

    fn parse_conditions(&mut self, out: &mut PreparedConfig) -> Result<u8, ConfigDecodeError> {
        self.expect(b'[')?;
        let mut count = 0_usize;
        if self.consume(b']') {
            return Err(ConfigDecodeError::Prepare(ConfigError::InvalidCondition));
        }
        loop {
            if count >= MAX_CONDITIONS_PER_RULE {
                return Err(ConfigDecodeError::Prepare(ConfigError::TooManyConditions));
            }
            if (out.arena().condition_count as usize) >= MAX_CONDITIONS {
                return Err(ConfigDecodeError::Prepare(ConfigError::TooManyConditions));
            }
            self.parse_single_condition(out)?;
            count += 1;
            if self.consume(b']') {
                return Ok(count as u8);
            }
            self.expect(b',')?;
        }
    }

    fn parse_single_condition(
        &mut self,
        out: &mut PreparedConfig,
    ) -> Result<(), ConfigDecodeError> {
        self.expect(b'{')?;
        if self.consume(b'}') {
            return Err(ConfigDecodeError::MissingField);
        }

        let mut field: Option<CondField> = None;
        let mut op: Option<CondOp> = None;
        let mut negate = false;
        let mut seen_negate = false;
        let mut raw_view = false;
        let mut seen_raw = false;
        let mut header_buf = [0_u8; 64];
        let mut header_len = 0_usize;
        let mut seen_header = false;
        let mut val_buf = [0_u8; 512];
        let mut val_len = 0_usize;
        let mut val_num: Option<i64> = None;
        let mut seen_val = false;

        loop {
            let mut key = [0_u8; 24];
            let klen = self.string_ascii_into(&mut key)?;
            self.expect(b':')?;
            match sub(&key, klen) {
                b"field" | b"target" => {
                    if field.is_some() {
                        return Err(ConfigDecodeError::DuplicateField);
                    }
                    let mut tmp = [0_u8; 24];
                    let len = self.string_ascii_into(&mut tmp)?;
                    field = Some(
                        CondField::parse(sub(&tmp, len)).ok_or(ConfigDecodeError::InvalidValue)?,
                    );
                }
                b"operator" | b"op" => {
                    if op.is_some() {
                        return Err(ConfigDecodeError::DuplicateField);
                    }
                    let mut tmp = [0_u8; 24];
                    let len = self.string_ascii_into(&mut tmp)?;
                    op =
                        Some(CondOp::parse(sub(&tmp, len)).ok_or(ConfigDecodeError::InvalidValue)?);
                }
                b"header_name" => {
                    if seen_header {
                        return Err(ConfigDecodeError::DuplicateField);
                    }
                    seen_header = true;
                    header_len = self.string_ascii_into(&mut header_buf)?;
                }
                b"value" => {
                    if seen_val {
                        return Err(ConfigDecodeError::DuplicateField);
                    }
                    seen_val = true;
                    self.space();
                    if self.peek() == Some(b'"') {
                        val_len = self.string_utf8_into(&mut val_buf)?;
                    } else {
                        val_num = Some(self.parse_i64()?);
                    }
                }
                b"negate" => {
                    if seen_negate {
                        return Err(ConfigDecodeError::DuplicateField);
                    }
                    seen_negate = true;
                    negate = self.parse_bool()?;
                }
                b"raw" => {
                    if seen_raw {
                        return Err(ConfigDecodeError::DuplicateField);
                    }
                    seen_raw = true;
                    raw_view = self.parse_bool()?;
                }
                _ => return Err(ConfigDecodeError::UnknownField),
            }
            if self.consume(b'}') {
                break;
            }
            self.expect(b',')?;
        }

        let field = field.ok_or(ConfigDecodeError::MissingField)?;
        let op = op.ok_or(ConfigDecodeError::MissingField)?;
        if !seen_val {
            return Err(ConfigDecodeError::MissingField);
        }
        if field == CondField::Header && header_len == 0 {
            return Err(ConfigDecodeError::Prepare(ConfigError::InvalidCondition));
        }

        let arena = out.arena_mut();
        let header_span = if header_len > 0 {
            arena
                .strings
                .push_ascii_lowercase(sub(&header_buf, header_len))
                .ok_or(ConfigDecodeError::Prepare(ConfigError::PoolExhausted))?
        } else {
            Span::EMPTY
        };

        let mut value_span = Span::EMPTY;
        let mut aux_idx = u16::MAX;
        let mut num_or_mask64 = 0_u64;
        let val_slice = sub(&val_buf, val_len);

        match op {
            CondOp::Gt | CondOp::Lt => {
                let n = if let Some(n) = val_num {
                    n
                } else {
                    parse_i64_ascii(val_slice)
                        .ok_or(ConfigDecodeError::Prepare(ConfigError::InvalidCondition))?
                };
                num_or_mask64 = n as u64;
            }
            CondOp::Cidr => {
                if field != CondField::Ip || val_num.is_some() || val_len == 0 {
                    return Err(ConfigDecodeError::Prepare(ConfigError::InvalidCidr));
                }
                aux_idx = arena
                    .cidrs
                    .parse_and_store(val_slice)
                    .ok_or(ConfigDecodeError::Prepare(ConfigError::InvalidCidr))?;
            }
            CondOp::Regex => {
                if val_num.is_some() || val_len == 0 {
                    return Err(ConfigDecodeError::Prepare(ConfigError::InvalidRegex));
                }
                aux_idx = arena
                    .regexes
                    .compile_and_store(val_slice)
                    .map_err(|err| match err {
                        RegexPoolError::Compile(_) => {
                            ConfigDecodeError::Prepare(ConfigError::InvalidRegex)
                        }
                        RegexPoolError::PoolExhausted => {
                            ConfigDecodeError::Prepare(ConfigError::PoolExhausted)
                        }
                    })?;
            }
            CondOp::Contains | CondOp::Equals | CondOp::Prefix | CondOp::Suffix | CondOp::Glob => {
                if val_num.is_some() || val_len == 0 {
                    return Err(ConfigDecodeError::Prepare(ConfigError::InvalidCondition));
                }
                value_span = arena
                    .strings
                    .push_ascii_lowercase(val_slice)
                    .ok_or(ConfigDecodeError::Prepare(ConfigError::PoolExhausted))?;
                if op == CondOp::Contains {
                    let (lo, hi) = ascii_mask(arena.strings.get(value_span));
                    num_or_mask64 = lo | hi;
                }
            }
        }

        let slot = arena.condition_count as usize;
        let cslot = arena
            .conditions
            .get_mut(slot)
            .ok_or(ConfigDecodeError::Prepare(ConfigError::TooManyConditions))?;
        *cslot = CompiledCondition {
            field,
            op,
            negate,
            raw_view,
            header_name: header_span,
            value: value_span,
            aux_idx,
            _pad: 0,
            num_or_mask64,
        };
        arena.condition_count += 1;
        Ok(())
    }

    fn parse_config_exclusions(
        &mut self,
        out: &mut PreparedConfig,
    ) -> Result<(), ConfigDecodeError> {
        self.expect(b'[')?;
        if self.consume(b']') {
            return Ok(());
        }
        loop {
            if (out.arena().exclusion_count as usize) >= MAX_EXCLUSIONS {
                return Err(ConfigDecodeError::Prepare(ConfigError::TooManyExclusions));
            }
            let raw = self.parse_exclusion_raw()?;
            let compiled = compile_exclusion_into_config(&raw, out)?;
            let arena = out.arena_mut();
            let slot = arena.exclusion_count as usize;
            let eslot = arena
                .exclusions
                .get_mut(slot)
                .ok_or(ConfigDecodeError::Prepare(ConfigError::TooManyExclusions))?;
            *eslot = compiled;
            arena.exclusion_count += 1;
            if self.consume(b']') {
                return Ok(());
            }
            self.expect(b',')?;
        }
    }

    fn parse_overlay_exclusions(
        &mut self,
        overlay: &mut EntryOverlay,
    ) -> Result<(), ConfigDecodeError> {
        self.expect(b'[')?;
        if self.consume(b']') {
            return Ok(());
        }
        loop {
            if (overlay.extra_exclusion_count as usize) >= MAX_OVERLAY_EXCLUSIONS {
                return Err(ConfigDecodeError::Prepare(ConfigError::TooManyExclusions));
            }
            let raw = self.parse_exclusion_raw()?;
            let compiled = compile_exclusion_into_overlay(&raw, overlay)?;
            let eslot = overlay
                .extra_exclusions
                .get_mut(overlay.extra_exclusion_count as usize)
                .ok_or(ConfigDecodeError::Prepare(ConfigError::TooManyExclusions))?;
            *eslot = compiled;
            overlay.extra_exclusion_count += 1;
            if self.consume(b']') {
                return Ok(());
            }
            self.expect(b',')?;
        }
    }

    fn parse_exclusion_raw(&mut self) -> Result<RawExclusion, ConfigDecodeError> {
        self.expect(b'{')?;
        if self.consume(b'}') {
            return Err(ConfigDecodeError::MissingField);
        }
        let mut raw = RawExclusion::EMPTY;
        let mut seen_id = false;
        let mut seen_rule_id = false;
        let mut seen_rule_group = false;
        let mut seen_path = false;
        let mut seen_path_prefix = false;
        let mut seen_method = false;
        let mut seen_entry_id = false;
        let mut seen_host = false;
        let mut seen_enabled = false;
        raw.enabled = true;
        raw.method_mask = METHOD_MASK_ALL;

        loop {
            let mut key = [0_u8; 24];
            let klen = self.string_ascii_into(&mut key)?;
            self.expect(b':')?;
            match sub(&key, klen) {
                b"id" => {
                    if seen_id {
                        return Err(ConfigDecodeError::DuplicateField);
                    }
                    seen_id = true;
                    raw.id_len = self.string_ascii_into(&mut raw.id)?;
                }
                b"rule_id" => {
                    if seen_rule_id {
                        return Err(ConfigDecodeError::DuplicateField);
                    }
                    seen_rule_id = true;
                    raw.rule_id_len = self.string_ascii_into(&mut raw.rule_id)?;
                }
                b"rule_group" => {
                    if seen_rule_group {
                        return Err(ConfigDecodeError::DuplicateField);
                    }
                    seen_rule_group = true;
                    let mut gbuf = [0_u8; 32];
                    let glen = self.string_ascii_into(&mut gbuf)?;
                    let gslice = sub(&gbuf, glen);
                    if gslice == b"*" {
                        raw.all_rules = true;
                    } else if glen > 0 {
                        let cat = Category::parse(gslice)
                            .ok_or(ConfigDecodeError::Prepare(ConfigError::UnknownRuleGroup))?;
                        raw.group_mask |= cat.bit();
                    }
                }
                b"path" => {
                    if seen_path || seen_path_prefix {
                        return Err(ConfigDecodeError::DuplicateField);
                    }
                    seen_path = true;
                    raw.path_len = self.string_ascii_into(&mut raw.path)?;
                    raw.is_exact_path = true;
                }
                b"path_prefix" => {
                    if seen_path || seen_path_prefix {
                        return Err(ConfigDecodeError::DuplicateField);
                    }
                    seen_path_prefix = true;
                    raw.path_len = self.string_ascii_into(&mut raw.path)?;
                    raw.is_exact_path = false;
                }
                b"method" => {
                    if seen_method {
                        return Err(ConfigDecodeError::DuplicateField);
                    }
                    seen_method = true;
                    let mut mbuf = [0_u8; 16];
                    let mlen = self.string_ascii_into(&mut mbuf)?;
                    raw.method_mask = method_bit(sub(&mbuf, mlen));
                }
                b"entry_id" => {
                    if seen_entry_id {
                        return Err(ConfigDecodeError::DuplicateField);
                    }
                    seen_entry_id = true;
                    raw.entry_id_len = self.string_ascii_into(&mut raw.entry_id)?;
                }
                b"host" => {
                    if seen_host {
                        return Err(ConfigDecodeError::DuplicateField);
                    }
                    seen_host = true;
                    raw.host_len = self.string_ascii_into(&mut raw.host)?;
                }
                b"enabled" => {
                    if seen_enabled {
                        return Err(ConfigDecodeError::DuplicateField);
                    }
                    seen_enabled = true;
                    raw.enabled = self.parse_bool()?;
                }
                _ => return Err(ConfigDecodeError::UnknownField),
            }
            if self.consume(b'}') {
                break;
            }
            self.expect(b',')?;
        }

        if sub(&raw.rule_id, raw.rule_id_len) == b"*" {
            raw.all_rules = true;
            raw.rule_id_len = 0;
        }
        if raw.rule_id_len > 0 && !valid_id(sub(&raw.rule_id, raw.rule_id_len)) {
            return Err(ConfigDecodeError::Prepare(ConfigError::InvalidRuleId));
        }
        if raw.path_len > 0 && raw.path.first() != Some(&b'/') {
            return Err(ConfigDecodeError::Prepare(ConfigError::InvalidPathPrefix));
        }
        if raw.rule_id_len == 0 && raw.group_mask == 0 && !raw.all_rules {
            // If path/method/entry_id/host was specified without rule_id/rule_group, exclude all rules.
            if raw.path_len > 0 || seen_method || raw.entry_id_len > 0 || raw.host_len > 0 {
                raw.all_rules = true;
            } else {
                return Err(ConfigDecodeError::MissingField);
            }
        }
        Ok(raw)
    }

    fn parse_config_rate_rules(
        &mut self,
        out: &mut PreparedConfig,
    ) -> Result<(), ConfigDecodeError> {
        self.expect(b'[')?;
        if self.consume(b']') {
            return Ok(());
        }
        loop {
            if (out.arena().rate_rule_count as usize) >= MAX_RATE_RULES {
                return Err(ConfigDecodeError::Prepare(ConfigError::TooManyRateRules));
            }
            let raw = self.parse_rate_rule_raw()?;
            let arena = out.arena_mut();
            let id_span = arena
                .strings
                .push(sub(&raw.id, raw.id_len))
                .ok_or(ConfigDecodeError::Prepare(ConfigError::PoolExhausted))?;
            let path_span = arena
                .strings
                .push(sub(&raw.path_prefix, raw.path_prefix_len))
                .ok_or(ConfigDecodeError::Prepare(ConfigError::PoolExhausted))?;
            let entry_span = arena
                .strings
                .push(sub(&raw.entry_id, raw.entry_id_len))
                .ok_or(ConfigDecodeError::Prepare(ConfigError::PoolExhausted))?;
            let slot = arena.rate_rule_count as usize;
            let rslot = arena
                .rate_rules
                .get_mut(slot)
                .ok_or(ConfigDecodeError::Prepare(ConfigError::TooManyRateRules))?;
            *rslot = CompiledRateRule {
                id: id_span,
                path_prefix: path_span,
                entry_id: entry_span,
                method_mask: raw.method_mask,
                enabled: raw.enabled,
                observe_only: raw.observe_only,
                qps: raw.qps,
                burst: raw.burst,
                global_qps: raw.global_qps,
                global_burst: raw.global_burst,
                penalty_factor: raw.penalty_factor,
                ban_tier_count: raw.ban_tier_count,
                _pad: 0,
                ban_durations_sec: raw.ban_durations_sec,
            };
            arena.rate_rule_count += 1;
            if self.consume(b']') {
                return Ok(());
            }
            self.expect(b',')?;
        }
    }

    fn parse_overlay_rate_rules(
        &mut self,
        overlay: &mut EntryOverlay,
    ) -> Result<(), ConfigDecodeError> {
        self.expect(b'[')?;
        if self.consume(b']') {
            return Ok(());
        }
        loop {
            if (overlay.rate_rule_count as usize) >= MAX_OVERLAY_RATE_RULES {
                return Err(ConfigDecodeError::Prepare(ConfigError::TooManyRateRules));
            }
            let raw = self.parse_rate_rule_raw()?;
            let id_span = overlay
                .strings
                .push(sub(&raw.id, raw.id_len))
                .ok_or(ConfigDecodeError::Prepare(ConfigError::PoolExhausted))?;
            let path_span = overlay
                .strings
                .push(sub(&raw.path_prefix, raw.path_prefix_len))
                .ok_or(ConfigDecodeError::Prepare(ConfigError::PoolExhausted))?;
            let entry_span = overlay
                .strings
                .push(sub(&raw.entry_id, raw.entry_id_len))
                .ok_or(ConfigDecodeError::Prepare(ConfigError::PoolExhausted))?;
            let rslot = overlay
                .rate_rules
                .get_mut(overlay.rate_rule_count as usize)
                .ok_or(ConfigDecodeError::Prepare(ConfigError::TooManyRateRules))?;
            *rslot = CompiledRateRule {
                id: id_span,
                path_prefix: path_span,
                entry_id: entry_span,
                method_mask: raw.method_mask,
                enabled: raw.enabled,
                observe_only: raw.observe_only,
                qps: raw.qps,
                burst: raw.burst,
                global_qps: raw.global_qps,
                global_burst: raw.global_burst,
                penalty_factor: raw.penalty_factor,
                ban_tier_count: raw.ban_tier_count,
                _pad: 0,
                ban_durations_sec: raw.ban_durations_sec,
            };
            overlay.rate_rule_count += 1;
            if self.consume(b']') {
                return Ok(());
            }
            self.expect(b',')?;
        }
    }

    fn parse_rate_rule_raw(&mut self) -> Result<RawRateRule, ConfigDecodeError> {
        self.expect(b'{')?;
        if self.consume(b'}') {
            return Err(ConfigDecodeError::MissingField);
        }
        let mut raw = RawRateRule {
            id: [0; 48],
            id_len: 0,
            path_prefix: [0; 256],
            path_prefix_len: 0,
            entry_id: [0; 64],
            entry_id_len: 0,
            method_mask: METHOD_MASK_ALL,
            enabled: true,
            observe_only: false,
            qps: 0,
            burst: 0,
            global_qps: 0,
            global_burst: 0,
            penalty_factor: 0,
            ban_tier_count: 0,
            ban_durations_sec: [0; 4],
        };
        let mut seen_id = false;
        let mut seen_path = false;
        let mut seen_entry = false;
        let mut seen_method = false;
        let mut seen_enabled = false;
        let mut seen_action = false;
        let mut seen_qps = false;
        let mut seen_burst = false;
        let mut seen_global_qps = false;
        let mut seen_global_burst = false;
        let mut seen_penalty = false;
        let mut seen_bans = false;

        loop {
            let mut key = [0_u8; 24];
            let klen = self.string_ascii_into(&mut key)?;
            self.expect(b':')?;
            match sub(&key, klen) {
                b"id" => {
                    if seen_id {
                        return Err(ConfigDecodeError::DuplicateField);
                    }
                    seen_id = true;
                    raw.id_len = self.string_ascii_into(&mut raw.id)?;
                }
                b"path_prefix" => {
                    if seen_path {
                        return Err(ConfigDecodeError::DuplicateField);
                    }
                    seen_path = true;
                    raw.path_prefix_len = self.string_ascii_into(&mut raw.path_prefix)?;
                }
                b"entry_id" => {
                    if seen_entry {
                        return Err(ConfigDecodeError::DuplicateField);
                    }
                    seen_entry = true;
                    raw.entry_id_len = self.string_ascii_into(&mut raw.entry_id)?;
                }
                b"method" => {
                    if seen_method {
                        return Err(ConfigDecodeError::DuplicateField);
                    }
                    seen_method = true;
                    let mut mbuf = [0_u8; 16];
                    let mlen = self.string_ascii_into(&mut mbuf)?;
                    raw.method_mask = method_bit(sub(&mbuf, mlen));
                }
                b"methods" => {
                    if seen_method {
                        return Err(ConfigDecodeError::DuplicateField);
                    }
                    seen_method = true;
                    self.expect(b'[')?;
                    let mut mask = 0_u16;
                    if !self.consume(b']') {
                        loop {
                            let mut mbuf = [0_u8; 16];
                            let mlen = self.string_ascii_into(&mut mbuf)?;
                            mask |= method_bit(sub(&mbuf, mlen));
                            if self.consume(b']') {
                                break;
                            }
                            self.expect(b',')?;
                        }
                    }
                    raw.method_mask = if mask == 0 { METHOD_MASK_ALL } else { mask };
                }
                b"enabled" => {
                    if seen_enabled {
                        return Err(ConfigDecodeError::DuplicateField);
                    }
                    seen_enabled = true;
                    raw.enabled = self.parse_bool()?;
                }
                b"action" => {
                    if seen_action {
                        return Err(ConfigDecodeError::DuplicateField);
                    }
                    seen_action = true;
                    let mut val = [0_u8; 16];
                    let len = self.string_ascii_into(&mut val)?;
                    raw.observe_only = match sub(&val, len) {
                        b"deny" => false,
                        b"observe" => true,
                        _ => return Err(ConfigDecodeError::InvalidValue),
                    };
                }
                b"qps" => {
                    if seen_qps {
                        return Err(ConfigDecodeError::DuplicateField);
                    }
                    seen_qps = true;
                    raw.qps = self.parse_u32()?;
                }
                b"burst" => {
                    if seen_burst {
                        return Err(ConfigDecodeError::DuplicateField);
                    }
                    seen_burst = true;
                    raw.burst = self.parse_u32()?;
                }
                b"global_qps" => {
                    if seen_global_qps {
                        return Err(ConfigDecodeError::DuplicateField);
                    }
                    seen_global_qps = true;
                    raw.global_qps = self.parse_u32()?;
                }
                b"global_burst" => {
                    if seen_global_burst {
                        return Err(ConfigDecodeError::DuplicateField);
                    }
                    seen_global_burst = true;
                    raw.global_burst = self.parse_u32()?;
                }
                b"penalty_factor" => {
                    if seen_penalty {
                        return Err(ConfigDecodeError::DuplicateField);
                    }
                    seen_penalty = true;
                    let v = self.parse_u32()?;
                    if v > 1000 {
                        return Err(ConfigDecodeError::Prepare(ConfigError::InvalidRateRule));
                    }
                    raw.penalty_factor = v as u16;
                }
                b"ban_durations_sec" => {
                    if seen_bans {
                        return Err(ConfigDecodeError::DuplicateField);
                    }
                    seen_bans = true;
                    let (tiers, count) = self.parse_ban_durations()?;
                    raw.ban_durations_sec = tiers;
                    raw.ban_tier_count = count;
                }
                _ => return Err(ConfigDecodeError::UnknownField),
            }
            if self.consume(b'}') {
                break;
            }
            self.expect(b',')?;
        }

        if raw.id_len == 0 || !valid_id(sub(&raw.id, raw.id_len)) {
            return Err(ConfigDecodeError::Prepare(ConfigError::InvalidRateRule));
        }
        if raw.path_prefix_len > 0 && raw.path_prefix.first() != Some(&b'/') {
            return Err(ConfigDecodeError::Prepare(ConfigError::InvalidRateRule));
        }
        if raw.qps == 0 && raw.global_qps == 0 {
            return Err(ConfigDecodeError::Prepare(ConfigError::InvalidRateRule));
        }
        Ok(raw)
    }

    fn parse_adaptive_ban(&mut self) -> Result<AdaptiveBanConfig, ConfigDecodeError> {
        self.expect(b'{')?;
        let mut cfg = AdaptiveBanConfig::EMPTY;
        let mut seen_enabled = false;
        let mut seen_window = false;
        let mut seen_score = false;
        let mut seen_viol = false;
        let mut seen_bans = false;
        let mut seen_slowdown = false;

        if !self.consume(b'}') {
            loop {
                let mut key = [0_u8; 24];
                let klen = self.string_ascii_into(&mut key)?;
                self.expect(b':')?;
                match sub(&key, klen) {
                    b"enabled" => {
                        if seen_enabled {
                            return Err(ConfigDecodeError::DuplicateField);
                        }
                        seen_enabled = true;
                        cfg.enabled = self.parse_bool()?;
                    }
                    b"window_sec" => {
                        if seen_window {
                            return Err(ConfigDecodeError::DuplicateField);
                        }
                        seen_window = true;
                        let v = self.parse_u32()?;
                        if v == 0 || v > 86_400 {
                            return Err(ConfigDecodeError::Prepare(
                                ConfigError::InvalidAdaptiveBan,
                            ));
                        }
                        cfg.window_sec = v;
                    }
                    b"score_threshold" => {
                        if seen_score {
                            return Err(ConfigDecodeError::DuplicateField);
                        }
                        seen_score = true;
                        cfg.score_threshold = self.parse_u32()?;
                    }
                    b"violation_threshold" => {
                        if seen_viol {
                            return Err(ConfigDecodeError::DuplicateField);
                        }
                        seen_viol = true;
                        cfg.violation_threshold = self.parse_u32()?;
                    }
                    b"ban_durations_sec" => {
                        if seen_bans {
                            return Err(ConfigDecodeError::DuplicateField);
                        }
                        seen_bans = true;
                        let (tiers, count) = self.parse_ban_durations()?;
                        cfg.ban_durations_sec = tiers;
                        cfg.ban_tier_count = count;
                    }
                    b"slowdown_factor" => {
                        if seen_slowdown {
                            return Err(ConfigDecodeError::DuplicateField);
                        }
                        seen_slowdown = true;
                        let v = self.parse_u32()?;
                        if v > 1000 {
                            return Err(ConfigDecodeError::Prepare(
                                ConfigError::InvalidAdaptiveBan,
                            ));
                        }
                        cfg.slowdown_factor = v as u16;
                    }
                    _ => return Err(ConfigDecodeError::UnknownField),
                }
                if self.consume(b'}') {
                    break;
                }
                self.expect(b',')?;
            }
        }
        Ok(cfg)
    }

    fn parse_ban_durations(&mut self) -> Result<([u32; 4], u8), ConfigDecodeError> {
        self.expect(b'[')?;
        let mut tiers = [0_u32; 4];
        let mut count = 0_usize;
        if self.consume(b']') {
            return Ok((tiers, 0));
        }
        loop {
            if count >= 4 {
                return Err(ConfigDecodeError::InvalidValue);
            }
            let sec = self.parse_u32()?;
            if sec == 0 || sec > 86_400 * 7 {
                return Err(ConfigDecodeError::InvalidValue);
            }
            let slot = tiers
                .get_mut(count)
                .ok_or(ConfigDecodeError::InvalidValue)?;
            *slot = sec;
            count += 1;
            if self.consume(b']') {
                return Ok((tiers, count as u8));
            }
            self.expect(b',')?;
        }
    }

    fn parse_block_response(
        &mut self,
    ) -> Result<(Option<u16>, [u8; 256], usize), ConfigDecodeError> {
        self.expect(b'{')?;
        let mut code: Option<u16> = None;
        let mut msg_buf = [0_u8; 256];
        let mut msg_len = 0_usize;
        let mut seen_msg = false;

        if !self.consume(b'}') {
            loop {
                let mut key = [0_u8; 24];
                let klen = self.string_ascii_into(&mut key)?;
                self.expect(b':')?;
                match sub(&key, klen) {
                    b"status_code" => {
                        if code.is_some() {
                            return Err(ConfigDecodeError::DuplicateField);
                        }
                        let v = self.parse_u32()?;
                        if !matches!(v, 400 | 403 | 406 | 429 | 451) {
                            return Err(ConfigDecodeError::Prepare(
                                ConfigError::InvalidBlockResponse,
                            ));
                        }
                        code = Some(v as u16);
                    }
                    b"message" => {
                        if seen_msg {
                            return Err(ConfigDecodeError::DuplicateField);
                        }
                        seen_msg = true;
                        msg_len = self.string_utf8_into(&mut msg_buf)?;
                    }
                    _ => return Err(ConfigDecodeError::UnknownField),
                }
                if self.consume(b'}') {
                    break;
                }
                self.expect(b',')?;
            }
        }
        Ok((code, msg_buf, msg_len))
    }

    fn parse_bool(&mut self) -> Result<bool, ConfigDecodeError> {
        self.space();
        if self.input.get(self.offset..self.offset + 4) == Some(b"true") {
            self.offset += 4;
            Ok(true)
        } else if self.input.get(self.offset..self.offset + 5) == Some(b"false") {
            self.offset += 5;
            Ok(false)
        } else {
            Err(ConfigDecodeError::InvalidValue)
        }
    }

    fn parse_u32(&mut self) -> Result<u32, ConfigDecodeError> {
        let v = self.parse_i64()?;
        if v < 0 || v > i64::from(u32::MAX) {
            return Err(ConfigDecodeError::InvalidValue);
        }
        Ok(v as u32)
    }

    fn parse_i64(&mut self) -> Result<i64, ConfigDecodeError> {
        self.space();
        let start = self.offset;
        if self.peek() == Some(b'-') {
            self.offset += 1;
        }
        let digit_start = self.offset;
        while let Some(b) = self.peek() {
            if b.is_ascii_digit() {
                self.offset += 1;
            } else {
                break;
            }
        }
        if self.offset == digit_start {
            return Err(ConfigDecodeError::InvalidValue);
        }
        parse_i64_ascii(
            self.input
                .get(start..self.offset)
                .ok_or(ConfigDecodeError::InvalidValue)?,
        )
        .ok_or(ConfigDecodeError::InvalidValue)
    }

    fn string_ascii_into(&mut self, output: &mut [u8]) -> Result<usize, ConfigDecodeError> {
        let len = self.string_utf8_into(output)?;
        if !sub(output, len).is_ascii() {
            return Err(ConfigDecodeError::InvalidValue);
        }
        Ok(len)
    }

    fn string_utf8_into(&mut self, output: &mut [u8]) -> Result<usize, ConfigDecodeError> {
        self.space();
        if self.take() != Some(b'"') {
            return Err(ConfigDecodeError::InvalidJson);
        }
        let mut length = 0_usize;
        loop {
            match self.take() {
                Some(b'"') => {
                    if core::str::from_utf8(sub(output, length)).is_err() {
                        return Err(ConfigDecodeError::InvalidValue);
                    }
                    return Ok(length);
                }
                Some(b'\\') => {
                    let mut tmp = [0_u8; 4];
                    let encoded = self.escape_utf8(&mut tmp)?;
                    for &b in encoded {
                        let slot = output
                            .get_mut(length)
                            .ok_or(ConfigDecodeError::InvalidValue)?;
                        *slot = b;
                        length += 1;
                    }
                }
                Some(value) if value >= 0x20 => {
                    let slot = output
                        .get_mut(length)
                        .ok_or(ConfigDecodeError::InvalidValue)?;
                    *slot = value;
                    length += 1;
                }
                _ => return Err(ConfigDecodeError::InvalidValue),
            }
        }
    }

    fn escape_utf8<'b>(&mut self, buf: &'b mut [u8; 4]) -> Result<&'b [u8], ConfigDecodeError> {
        match self.take() {
            Some(b'"') => {
                buf[0] = b'"';
                Ok(&buf[..1])
            }
            Some(b'\\') => {
                buf[0] = b'\\';
                Ok(&buf[..1])
            }
            Some(b'/') => {
                buf[0] = b'/';
                Ok(&buf[..1])
            }
            Some(b'b') => {
                buf[0] = 0x08;
                Ok(&buf[..1])
            }
            Some(b'f') => {
                buf[0] = 0x0c;
                Ok(&buf[..1])
            }
            Some(b'n') => {
                buf[0] = b'\n';
                Ok(&buf[..1])
            }
            Some(b'r') => {
                buf[0] = b'\r';
                Ok(&buf[..1])
            }
            Some(b't') => {
                buf[0] = b'\t';
                Ok(&buf[..1])
            }
            Some(b'u') => {
                let a = hex(self.take().ok_or(ConfigDecodeError::InvalidJson)?)?;
                let b = hex(self.take().ok_or(ConfigDecodeError::InvalidJson)?)?;
                let c = hex(self.take().ok_or(ConfigDecodeError::InvalidJson)?)?;
                let d = hex(self.take().ok_or(ConfigDecodeError::InvalidJson)?)?;
                let cp =
                    (u32::from(a) << 12) | (u32::from(b) << 8) | (u32::from(c) << 4) | u32::from(d);
                if (0xD800..=0xDFFF).contains(&cp) {
                    return Err(ConfigDecodeError::InvalidValue);
                }
                if cp <= 0x7F {
                    buf[0] = cp as u8;
                    Ok(&buf[..1])
                } else if cp <= 0x7FF {
                    buf[0] = 0xC0 | ((cp >> 6) as u8);
                    buf[1] = 0x80 | ((cp & 0x3F) as u8);
                    Ok(&buf[..2])
                } else {
                    buf[0] = 0xE0 | ((cp >> 12) as u8);
                    buf[1] = 0x80 | (((cp >> 6) & 0x3F) as u8);
                    buf[2] = 0x80 | ((cp & 0x3F) as u8);
                    Ok(&buf[..3])
                }
            }
            _ => Err(ConfigDecodeError::InvalidJson),
        }
    }

    fn expect(&mut self, expected: u8) -> Result<(), ConfigDecodeError> {
        self.space();
        if self.take() == Some(expected) {
            Ok(())
        } else {
            Err(ConfigDecodeError::InvalidJson)
        }
    }

    fn consume(&mut self, expected: u8) -> bool {
        self.space();
        if self.peek() == Some(expected) {
            self.offset += 1;
            true
        } else {
            false
        }
    }

    fn space(&mut self) {
        while matches!(self.peek(), Some(b' ' | b'\n' | b'\r' | b'\t')) {
            self.offset += 1;
        }
    }

    fn peek(&self) -> Option<u8> {
        self.input.get(self.offset).copied()
    }

    fn take(&mut self) -> Option<u8> {
        let value = self.peek()?;
        self.offset += 1;
        Some(value)
    }
}

struct RawExclusion {
    id: [u8; 48],
    id_len: usize,
    rule_id: [u8; 48],
    rule_id_len: usize,
    path: [u8; 256],
    path_len: usize,
    entry_id: [u8; 64],
    entry_id_len: usize,
    host: [u8; 128],
    host_len: usize,
    group_mask: u16,
    method_mask: u16,
    enabled: bool,
    is_exact_path: bool,
    all_rules: bool,
}

impl RawExclusion {
    const EMPTY: Self = Self {
        id: [0; 48],
        id_len: 0,
        rule_id: [0; 48],
        rule_id_len: 0,
        path: [0; 256],
        path_len: 0,
        entry_id: [0; 64],
        entry_id_len: 0,
        host: [0; 128],
        host_len: 0,
        group_mask: 0,
        method_mask: 0,
        enabled: true,
        is_exact_path: false,
        all_rules: false,
    };
}

struct RawRateRule {
    id: [u8; 48],
    id_len: usize,
    path_prefix: [u8; 256],
    path_prefix_len: usize,
    entry_id: [u8; 64],
    entry_id_len: usize,
    method_mask: u16,
    enabled: bool,
    observe_only: bool,
    qps: u32,
    burst: u32,
    global_qps: u32,
    global_burst: u32,
    penalty_factor: u16,
    ban_tier_count: u8,
    ban_durations_sec: [u32; 4],
}

fn compile_exclusion_into_config(
    raw: &RawExclusion,
    out: &mut PreparedConfig,
) -> Result<CompiledExclusion, ConfigDecodeError> {
    let mut flags = 0_u8;
    if raw.enabled {
        flags |= EXCL_FLAG_ENABLED;
    }
    if raw.is_exact_path {
        flags |= EXCL_FLAG_EXACT_PATH;
    }
    if raw.all_rules {
        flags |= EXCL_FLAG_ALL_RULES;
    }
    let mut norm_path = [0_u8; 256];
    let norm_path_len = if raw.path_len > 0 {
        normalize_into(
            sub(&raw.path, raw.path_len),
            &mut norm_path,
            NormalizeOptions::PATH_CANONICAL,
        )
        .len
    } else {
        0
    };
    let arena = out.arena_mut();
    Ok(CompiledExclusion {
        rule_id: arena
            .strings
            .push(sub(&raw.rule_id, raw.rule_id_len))
            .ok_or(ConfigDecodeError::Prepare(ConfigError::PoolExhausted))?,
        path: arena
            .strings
            .push(sub(&norm_path, norm_path_len))
            .ok_or(ConfigDecodeError::Prepare(ConfigError::PoolExhausted))?,
        entry_id: arena
            .strings
            .push(sub(&raw.entry_id, raw.entry_id_len))
            .ok_or(ConfigDecodeError::Prepare(ConfigError::PoolExhausted))?,
        host: arena
            .strings
            .push_ascii_lowercase(sub(&raw.host, raw.host_len))
            .ok_or(ConfigDecodeError::Prepare(ConfigError::PoolExhausted))?,
        group_mask: raw.group_mask,
        method_mask: raw.method_mask,
        flags,
        _pad: [0; 3],
    })
}

fn compile_exclusion_into_overlay(
    raw: &RawExclusion,
    overlay: &mut EntryOverlay,
) -> Result<CompiledExclusion, ConfigDecodeError> {
    let mut flags = 0_u8;
    if raw.enabled {
        flags |= EXCL_FLAG_ENABLED;
    }
    if raw.is_exact_path {
        flags |= EXCL_FLAG_EXACT_PATH;
    }
    if raw.all_rules {
        flags |= EXCL_FLAG_ALL_RULES;
    }
    let mut norm_path = [0_u8; 256];
    let norm_path_len = if raw.path_len > 0 {
        normalize_into(
            sub(&raw.path, raw.path_len),
            &mut norm_path,
            NormalizeOptions::PATH_CANONICAL,
        )
        .len
    } else {
        0
    };
    Ok(CompiledExclusion {
        rule_id: overlay
            .strings
            .push(sub(&raw.rule_id, raw.rule_id_len))
            .ok_or(ConfigDecodeError::Prepare(ConfigError::PoolExhausted))?,
        path: overlay
            .strings
            .push(sub(&norm_path, norm_path_len))
            .ok_or(ConfigDecodeError::Prepare(ConfigError::PoolExhausted))?,
        entry_id: overlay
            .strings
            .push(sub(&raw.entry_id, raw.entry_id_len))
            .ok_or(ConfigDecodeError::Prepare(ConfigError::PoolExhausted))?,
        host: overlay
            .strings
            .push_ascii_lowercase(sub(&raw.host, raw.host_len))
            .ok_or(ConfigDecodeError::Prepare(ConfigError::PoolExhausted))?,
        group_mask: raw.group_mask,
        method_mask: raw.method_mask,
        flags,
        _pad: [0; 3],
    })
}

fn hex(value: u8) -> Result<u8, ConfigDecodeError> {
    match value {
        b'0'..=b'9' => Ok(value - b'0'),
        b'a'..=b'f' => Ok(value - b'a' + 10),
        b'A'..=b'F' => Ok(value - b'A' + 10),
        _ => Err(ConfigDecodeError::InvalidJson),
    }
}
