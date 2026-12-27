#![cfg_attr(target_arch = "wasm32", no_std)]
#![forbid(unsafe_op_in_unsafe_fn)]

mod config_json;
mod engine;
pub mod ip;
pub mod ratelimit;

pub use config_json::{
    ConfigDecodeError, MAX_OVERLAY_JSON_BYTES, decode_config, decode_config_into,
    decode_entry_overlay,
};
pub use engine::{
    AdaptiveBanConfig, BodyWindow, Category, CompiledRateRule, ConfigError, CustomRule,
    DecisionReason, EntryOverlay, EvalScratch, Evaluation, Exclusion, MAX_BODY_INSPECT_MAX_BYTES,
    NormalizedRequest, PreparedConfig, RequestContext, Target, TruncatedBodyAction, TrustedSource,
    WafConfig, WafEngine, WafMode, WafProfile, prepare_config,
};
pub use ratelimit::{
    AdaptiveBanOutcome, BanRecord, PreDetectionResult, RateDecision, RateLimitEngine, RateReason,
    RateRequest, has_active_rate_policy,
};

use nre_policy_guest::PolicyAction;

pub const MAX_EVENT_PAYLOAD_BYTES: usize = 2048;

/// Structured fields serialized into the JSON `EvaluateSuccess.payload` consumed by
/// `go-agent/internal/plugins/policy/event_outbox.go` and `evaluator.go`.
#[derive(Clone, Copy, Debug)]
pub struct EventPayloadFields<'a> {
    pub site: &'a [u8],
    pub rule_id: &'a [u8],
    pub rule_ids: &'a [u8],
    pub source_digest: u64,
    pub action: PolicyAction,
    pub reason: &'a [u8],
    pub method: &'a [u8],
    pub target: &'a [u8],
    pub category: &'a [u8],
    pub score: u32,
    pub matched_sample: &'a [u8],
    pub request_id: &'a [u8],
    pub status_code: u16,
    pub retry_after: u32,
    pub block_message: &'a [u8],
}

/// Write a bounded, deterministically escaped JSON event payload into `output`.
/// Returns `Some(bytes_written)` on success or `None` if `output` is too small.
pub fn write_event_json(fields: &EventPayloadFields<'_>, output: &mut [u8]) -> Option<usize> {
    let disposition = match fields.action {
        PolicyAction::Deny => b"deny".as_slice(),
        PolicyAction::Observe => b"observe".as_slice(),
        _ => b"allow".as_slice(),
    };
    let digest_hex = format_hex_u64(fields.source_digest);
    let effective_rule_ids = if !fields.rule_ids.is_empty() {
        fields.rule_ids
    } else {
        fields.rule_id
    };

    let mut w = JsonEventWriter::new(output);
    w.push_raw(b"{\"site\":\"")?;
    w.push_escaped(fields.site, 96)?;
    w.push_raw(b"\",\"rule_id\":\"")?;
    w.push_escaped(fields.rule_id, 48)?;
    w.push_raw(b"\",\"rule_ids\":\"")?;
    w.push_escaped(effective_rule_ids, 256)?;
    w.push_raw(b"\",\"digest\":\"")?;
    w.push_raw(&digest_hex)?;
    w.push_raw(b"\",\"disposition\":\"")?;
    w.push_raw(disposition)?;
    w.push_raw(b"\",\"reason\":\"")?;
    w.push_escaped(fields.reason, 64)?;
    w.push_raw(b"\",\"method\":\"")?;
    w.push_upper_ascii(fields.method, 16)?;
    w.push_raw(b"\",\"target\":\"")?;
    w.push_escaped(fields.target, 32)?;
    w.push_raw(b"\",\"category\":\"")?;
    w.push_escaped(fields.category, 32)?;
    w.push_raw(b"\",\"score\":")?;
    w.push_u64(u64::from(fields.score))?;
    w.push_raw(b",\"matched_sample\":\"")?;
    w.push_escaped(fields.matched_sample, 160)?;
    w.push_raw(b"\",\"request_id\":\"")?;
    w.push_escaped(fields.request_id, 64)?;
    w.push_raw(b"\",\"status_code\":")?;
    w.push_u64(u64::from(fields.status_code))?;
    w.push_raw(b",\"retry_after\":")?;
    w.push_u64(u64::from(fields.retry_after))?;
    w.push_raw(b",\"block_message\":\"")?;
    if fields.action == PolicyAction::Deny {
        w.push_escaped(fields.block_message, 256)?;
    }
    w.push_raw(b"\"}")?;
    Some(w.len())
}

/// FNV-1a 64-bit source digest matching `engine::source_digest`.
#[inline]
pub fn compute_source_digest(source: &[u8]) -> u64 {
    let mut digest = 0xcbf2_9ce4_8422_2325_u64;
    for &byte in source {
        digest ^= u64::from(byte);
        digest = digest.wrapping_mul(0x0100_0000_01b3);
    }
    digest
}

fn format_hex_u64(value: u64) -> [u8; 16] {
    let mut out = [0_u8; 16];
    for (i, slot) in out.iter_mut().enumerate() {
        let shift = (15 - i) * 4;
        let digit = ((value >> shift) & 0xf) as u8;
        *slot = if digit < 10 {
            b'0' + digit
        } else {
            b'a' + digit - 10
        };
    }
    out
}

struct JsonEventWriter<'a> {
    buf: &'a mut [u8],
    len: usize,
}

impl<'a> JsonEventWriter<'a> {
    fn new(buf: &'a mut [u8]) -> Self {
        Self { buf, len: 0 }
    }

    #[inline]
    fn len(&self) -> usize {
        self.len
    }

    #[inline]
    fn push_byte(&mut self, b: u8) -> Option<()> {
        let slot = self.buf.get_mut(self.len)?;
        *slot = b;
        self.len += 1;
        Some(())
    }

    fn push_raw(&mut self, bytes: &[u8]) -> Option<()> {
        let end = self.len.checked_add(bytes.len())?;
        let dst = self.buf.get_mut(self.len..end)?;
        dst.copy_from_slice(bytes);
        self.len = end;
        Some(())
    }

    fn push_escaped(&mut self, raw: &[u8], max_in: usize) -> Option<()> {
        let mut slice = raw.get(..core::cmp::min(raw.len(), max_in)).unwrap_or(&[]);
        while !slice.is_empty() {
            match core::str::from_utf8(slice) {
                Ok(valid) => {
                    self.push_escaped_utf8(valid)?;
                    break;
                }
                Err(err) => {
                    let valid_up_to = err.valid_up_to();
                    if valid_up_to > 0
                        && let Ok(valid) =
                            core::str::from_utf8(slice.get(..valid_up_to).unwrap_or(&[]))
                    {
                        self.push_escaped_utf8(valid)?;
                    }
                    self.push_byte(b'?')?;
                    let skip = valid_up_to + err.error_len().unwrap_or(slice.len() - valid_up_to);
                    slice = slice.get(skip..).unwrap_or(&[]);
                }
            }
        }
        Some(())
    }

    fn push_escaped_utf8(&mut self, valid: &str) -> Option<()> {
        for &b in valid.as_bytes() {
            match b {
                b'"' => self.push_raw(b"\\\"")?,
                b'\\' => self.push_raw(b"\\\\")?,
                b'\n' | b'\r' | b'\t' => self.push_byte(b' ')?,
                0x00..=0x1f | 0x7f => {}
                _ => self.push_byte(b)?,
            }
        }
        Some(())
    }

    fn push_upper_ascii(&mut self, raw: &[u8], max_in: usize) -> Option<()> {
        let take = core::cmp::min(raw.len(), max_in);
        for &b in raw.get(..take).unwrap_or(&[]) {
            if b.is_ascii_alphanumeric() || b == b'-' || b == b'_' {
                self.push_byte(b.to_ascii_uppercase())?;
            }
        }
        Some(())
    }

    fn push_u64(&mut self, mut value: u64) -> Option<()> {
        if value == 0 {
            return self.push_byte(b'0');
        }
        let mut digits = [0_u8; 20];
        let mut count = 0_usize;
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
                self.push_byte(d)?;
            }
        }
        Some(())
    }
}

#[cfg(target_arch = "wasm32")]
#[panic_handler]
fn panic(_info: &core::panic::PanicInfo<'_>) -> ! {
    core::arch::wasm32::unreachable()
}

// This no_std guest has no other heap allocator. Reserve complete, zeroed
// Wasm pages once per bounded slot, never on the request processing path.
// Linear offsets stay valid across memory.grow. The runtime frees all pages
// when the generation is drained.
#[cfg(target_arch = "wasm32")]
const PAGE_BYTES: usize = 65536;

#[cfg(target_arch = "wasm32")]
fn reserve_pages(bytes: usize) -> Option<usize> {
    let previous = core::arch::wasm32::memory_grow::<0>(bytes.div_ceil(PAGE_BYTES));
    previous.checked_mul(PAGE_BYTES).filter(|base| *base != 0)
}

#[cfg(target_arch = "wasm32")]
mod wasm {
    use core::cell::UnsafeCell;
    use core::mem::MaybeUninit;
    use core::slice;

    use nre_policy_guest::{
        ABI_MAJOR_VERSION, AbiStatus, EvaluateRequest, HostClient, HostLimits, InitRequest,
        MAX_INIT_FRAME_BYTES, MAX_INPUT_FRAME_BYTES, MAX_OUTPUT_FRAME_BYTES,
        NormalizedHttpResponse, PolicyAction, RuntimeErrorCode, WasmHost, WireLimits,
        encode_evaluate_error, encode_evaluate_success, pack_policy_buffer,
    };

    use crate::{
        AdaptiveBanOutcome, BodyWindow, ConfigDecodeError, DecisionReason, EntryOverlay,
        EvalScratch, Evaluation, EventPayloadFields, MAX_BODY_INSPECT_MAX_BYTES, PreparedConfig,
        RateDecision, RateLimitEngine, RateRequest, RequestContext, TrustedSource, WafEngine,
        WafMode, compute_source_digest, decode_entry_overlay, has_active_rate_policy,
        write_event_json,
    };

    const INIT_ARENA_BYTES: usize = MAX_INIT_FRAME_BYTES; // 1 MiB
    const EVAL_INPUT_BYTES: usize = MAX_INPUT_FRAME_BYTES; // 128 KiB
    const OUTPUT_BYTES: usize = MAX_OUTPUT_FRAME_BYTES; // 4 KiB
    const HOST_REQUEST_BYTES: usize = 1024;
    const HOST_RESPONSE_BYTES: usize = 4096;
    const HOST_CALL_LIMIT: u16 = 96;
    const BODY_CHUNK_BYTES: usize = 4088;
    const MAX_BODY_BYTES: usize = MAX_BODY_INSPECT_MAX_BYTES as usize; // 64 KiB
    const MAX_PATH_BYTES: usize = 4096;
    const MAX_QUERY_BYTES: usize = 4096;
    const MAX_HEADERS_BYTES: usize = 32 * 1024;
    const MAX_SOURCE_BYTES: usize = 64;
    const MAX_METHOD_BYTES: usize = 16;
    const MAX_ENTRY_ID_BYTES: usize = 64;
    const MAX_SITE_BYTES: usize = 96;

    type WafHost = HostClient<WasmHost, HOST_REQUEST_BYTES, HOST_RESPONSE_BYTES>;

    struct Shared<T>(UnsafeCell<T>);

    // SAFETY: A WASM policy instance is single-threaded and entered serially by its host.
    unsafe impl<T> Sync for Shared<T> {}

    // All statics below are all-zero initialized so the linker places them in `.bss`
    // (0 bytes in the compiled `.wasm` binary and zero large stack allocations).
    static ARENA: Shared<[u8; EVAL_INPUT_BYTES + OUTPUT_BYTES]> =
        Shared(UnsafeCell::new([0; EVAL_INPUT_BYTES + OUTPUT_BYTES]));

    static HOST: Shared<WafHost> = Shared(UnsafeCell::new(HostClient::new_zeroed(WasmHost)));

    // Host calls are serialized for each WASM instance. Each stage has its own
    // instance and generation even when the module and plugin ID are shared.
    #[derive(Clone, Copy, PartialEq)]
    enum Stage {
        Uninitialized,
        Ip,
        Web,
    }

    static IP: Shared<crate::ip::wasm::Stage> =
        Shared(UnsafeCell::new(crate::ip::wasm::Stage::EMPTY));

    struct RuntimeState {
        cursor: usize,
        large_init: usize,
        init_capacity: usize,
        output: u64,
        web_buffers: Option<&'static mut WebBuffers>,
        config: PreparedConfig,
        rate_limiter: RateLimitEngine,
        stage: Stage,
        has_rate_grants: bool,
        overlay_inited: bool,
        overlay_dirty: bool,
    }

    static STATE: Shared<RuntimeState> = Shared(UnsafeCell::new(RuntimeState {
        cursor: 0,
        large_init: 0,
        init_capacity: 0,
        config: PreparedConfig::managed_only(WafMode::Observe),
        rate_limiter: RateLimitEngine::NEW,
        stage: Stage::Uninitialized,
        output: 0,
        web_buffers: None,
        has_rate_grants: false,
        overlay_inited: false,
        overlay_dirty: false,
    }));

    // Only the Web stage needs HTTP normalization and body storage.
    // Keep both buffers disjoint and reuse them for the entire generation.
    struct WebBuffers {
        eval: EvalScratch,
        body: [u8; MAX_BODY_BYTES],
    }

    fn reserve_web_buffers() -> Option<&'static mut WebBuffers> {
        const _: () = assert!(core::mem::align_of::<WebBuffers>() <= super::PAGE_BYTES);
        let base = super::reserve_pages(core::mem::size_of::<WebBuffers>())?;
        // SAFETY: fresh Wasm pages are private, aligned, and zero-filled. This
        // type contains only byte arrays. There is exactly one owning reference,
        // held in STATE for the lifetime of this serially entered instance.
        Some(unsafe { &mut *(base as *mut WebBuffers) })
    }

    static OVERLAY_BUF: Shared<MaybeUninit<EntryOverlay>> =
        Shared(UnsafeCell::new(MaybeUninit::zeroed()));

    static EVENT_BUF: Shared<[u8; OUTPUT_BYTES]> = Shared(UnsafeCell::new([0; OUTPUT_BYTES]));

    struct FallbackBuf {
        path: [u8; MAX_PATH_BYTES],
        query: [u8; MAX_QUERY_BYTES],
        // Imported snapshots fit in one WafHost response. Inline snapshots
        // still support the full MAX_HEADERS_BYTES without a fallback copy.
        headers: [u8; HOST_RESPONSE_BYTES],
        source: [u8; MAX_SOURCE_BYTES],
        method: [u8; MAX_METHOD_BYTES],
    }

    static FALLBACK: Shared<FallbackBuf> = Shared(UnsafeCell::new(FallbackBuf {
        path: [0; MAX_PATH_BYTES],
        query: [0; MAX_QUERY_BYTES],
        headers: [0; HOST_RESPONSE_BYTES],
        source: [0; MAX_SOURCE_BYTES],
        method: [0; MAX_METHOD_BYTES],
    }));

    static ENTRY_ID_BUF: Shared<[u8; MAX_ENTRY_ID_BYTES]> =
        Shared(UnsafeCell::new([0; MAX_ENTRY_ID_BYTES]));

    #[unsafe(no_mangle)]
    pub extern "C" fn nre_policy_version() -> u32 {
        ABI_MAJOR_VERSION
    }

    #[unsafe(no_mangle)]
    pub extern "C" fn nre_policy_alloc(length: u32) -> u32 {
        // SAFETY: the host serializes calls into one policy instance.
        let state = unsafe { &mut *STATE.0.get() };
        if state.cursor != 0
            || state.output != 0
            || !crate::ip::valid_input_allocation(length, INIT_ARENA_BYTES)
        {
            return 0;
        }
        // Size the first large init to the frame rather than the ABI ceiling.
        // Retries normally reuse it. A larger retry may follow allocation of
        // a staging arena, so never assume adjacent memory still belongs to
        // the input. Reserve at most one replacement, before publication.
        let bytes = length as usize;
        if bytes > EVAL_INPUT_BYTES {
            if state.stage != Stage::Uninitialized {
                return 0;
            }
            if bytes > state.init_capacity {
                let capacity = if state.init_capacity == 0 {
                    bytes.next_multiple_of(super::PAGE_BYTES)
                } else {
                    INIT_ARENA_BYTES
                };
                let Some(base) = super::reserve_pages(capacity) else {
                    return 0;
                };
                state.large_init = base;
                state.init_capacity = capacity;
            }
        }
        state.cursor = length as usize;
        allocation_pointer(state)
    }

    fn allocation_pointer(state: &RuntimeState) -> u32 {
        if state.cursor > EVAL_INPUT_BYTES {
            state.large_init as u32
        } else {
            ARENA.0.get().cast::<u8>() as u32
        }
    }

    #[unsafe(no_mangle)]
    pub extern "C" fn nre_policy_free(pointer: u32, length: u32) {
        // SAFETY: the host serializes calls into one policy instance.
        let state = unsafe { &mut *STATE.0.get() };
        if pointer == allocation_pointer(state) && length as usize == state.cursor {
            state.cursor = 0;
        } else if state.output == pack_policy_buffer(pointer, length) {
            state.output = 0;
        }
    }

    #[unsafe(no_mangle)]
    pub extern "C" fn nre_policy_init(pointer: u32, length: u32) -> u32 {
        // SAFETY: the host serializes calls into one policy instance.
        let state = unsafe { &mut *STATE.0.get() };
        let lifecycle = crate::ip::init_lifecycle_status(state.stage != Stage::Uninitialized);
        if lifecycle != AbiStatus::Ok {
            return lifecycle as u32;
        }
        let input = match guest_input(pointer, length, state) {
            Some(input) => input,
            None => return AbiStatus::InvalidArgument as u32,
        };
        let request = match InitRequest::decode(input, WireLimits::POLICY_INIT) {
            Ok(request) => request,
            Err(error) => return error.status as u32,
        };
        if crate::ip::wasm::is_ip_stage(request.config) {
            // SAFETY: the host serializes calls into one policy instance.
            let status = unsafe { &mut *IP.0.get() }.initialize(request);
            if status == AbiStatus::Ok {
                state.stage = Stage::Ip;
            }
            return status as u32;
        }
        for required in ["http.inspect", "event.emit", "policy.trusted-source"] {
            match request.granted_scopes.contains(required) {
                Ok(true) => {}
                Ok(false) => return AbiStatus::PermissionDenied as u32,
                Err(error) => return error.status as u32,
            }
        }
        let has_read = match request.granted_scopes.contains("policy.read") {
            Ok(v) => v,
            Err(error) => return error.status as u32,
        };
        let has_atomic = match request.granted_scopes.contains("policy.atomic-state") {
            Ok(v) => v,
            Err(error) => return error.status as u32,
        };
        let has_clock = match request.granted_scopes.contains("policy.monotonic-clock") {
            Ok(v) => v,
            Err(error) => return error.status as u32,
        };
        let has_rate_grants = has_read && has_atomic && has_clock;

        if !crate::engine::reserve_web_arena() {
            return AbiStatus::ResourceExhausted as u32;
        }
        // Reserve once with the Web staging slot. A rejected configuration
        // may be retried in the same instance without growing a second time.
        if state.web_buffers.is_none() {
            state.web_buffers = reserve_web_buffers();
            if state.web_buffers.is_none() {
                return AbiStatus::ResourceExhausted as u32;
            }
        }
        let mut next_config = PreparedConfig::managed_only(WafMode::Observe);
        if crate::config_json::decode_config_into_staging(request.config, &mut next_config).is_err()
        {
            return AbiStatus::InvalidArgument as u32;
        }
        if has_active_rate_policy(&next_config) && !has_rate_grants {
            return AbiStatus::PermissionDenied as u32;
        }

        // A rejected grant must leave the staging arena reusable, just like
        // malformed JSON. Only a fully authorized config becomes active.
        next_config.commit_arena_slot();
        state.config = next_config;
        state.rate_limiter.reset_clock();
        state.has_rate_grants = has_rate_grants;
        state.stage = Stage::Web;
        AbiStatus::Ok as u32
    }

    #[unsafe(no_mangle)]
    pub extern "C" fn nre_policy_evaluate(pointer: u32, length: u32) -> u64 {
        // SAFETY: the host serializes calls into one policy instance; STATE is
        // borrowed once here and `cursor` is passed explicitly so no nested alias occurs.
        let state = unsafe { &mut *STATE.0.get() };
        if state.output != 0 || state.cursor > EVAL_INPUT_BYTES {
            return 0;
        }
        state.output = evaluate(state, pointer, length);
        state.output
    }

    fn evaluate(state: &mut RuntimeState, pointer: u32, length: u32) -> u64 {
        let cursor = state.cursor;
        let input = match guest_input(pointer, length, state) {
            Some(input) => input,
            None => {
                return error_response(cursor, RuntimeErrorCode::InvalidArgument, "invalid input");
            }
        };
        let request = match EvaluateRequest::decode(input, WireLimits::POLICY_INPUT) {
            Ok(request) => request,
            Err(_) => {
                return error_response(
                    cursor,
                    RuntimeErrorCode::InvalidArgument,
                    "invalid request",
                );
            }
        };
        if state.stage == Stage::Uninitialized {
            return error_response(
                cursor,
                RuntimeErrorCode::Unavailable,
                "policy not initialized",
            );
        }

        if request.request_id.is_empty()
            || !(request.extension_point == "http.request"
                || (state.stage == Stage::Ip && request.extension_point == "l4.accept"))
        {
            return error_response(
                cursor,
                RuntimeErrorCode::InvalidArgument,
                "invalid policy entry",
            );
        }
        if state.stage == Stage::Ip {
            // SAFETY: only successful IP initialization sets Stage::Ip. The
            // host serializes requests, giving this call exclusive IP access.
            return match unsafe { (&mut *IP.0.get()).evaluate(request.payload) } {
                Ok(action) => success_response(cursor, action, &[]),
                Err((code, message)) => error_response(cursor, code, message),
            };
        }

        // Decode per-entry overlay into `.bss` (fast-pathing empty and legacy mode-only overlays).
        // SAFETY: host serializes calls; OVERLAY_BUF is exclusively owned during this evaluation.
        let overlay_slot = unsafe { &mut *OVERLAY_BUF.0.get() };
        if !state.overlay_inited {
            overlay_slot.write(EntryOverlay::EMPTY);
            state.overlay_inited = true;
            state.overlay_dirty = false;
        }
        // SAFETY: `overlay_slot` was initialized above.
        let overlay_buf = unsafe { overlay_slot.assume_init_mut() };
        if state.overlay_dirty {
            reset_overlay_in_place(overlay_buf);
            state.overlay_dirty = false;
        }
        let has_overlay =
            match prepare_overlay(request.payload, overlay_buf, &mut state.overlay_dirty) {
                Ok(present) => present,
                Err(_) => {
                    return error_response(
                        cursor,
                        RuntimeErrorCode::InvalidArgument,
                        "invalid overlay",
                    );
                }
            };
        let overlay_ref = if has_overlay {
            Some(&*overlay_buf)
        } else {
            None
        };

        let effective_mode = overlay_ref
            .and_then(|o| o.mode)
            .unwrap_or_else(|| state.config.mode());
        if effective_mode == WafMode::Off {
            return success_response(cursor, PolicyAction::Allow, &[]);
        }

        let mut host_ready = false;
        if request.normalized_http.is_empty() {
            evaluate_fallback(
                state,
                cursor,
                overlay_ref,
                effective_mode,
                request.request_id,
                &mut host_ready,
            )
        } else {
            let response = match NormalizedHttpResponse::decode(
                request.normalized_http,
                WireLimits::POLICY_INPUT,
            ) {
                Ok(response) => response,
                Err(error) => {
                    return error_response(cursor, runtime_error(error.status), "invalid snapshot");
                }
            };
            if let Err(status) = validate_snapshot_bounds(&response) {
                return error_response(cursor, runtime_error(status), "invalid snapshot");
            }
            evaluate_snapshot(
                state,
                cursor,
                overlay_ref,
                effective_mode,
                request.request_id,
                response.method,
                response.path,
                response.query,
                response.headers,
                response.trusted_source,
                response.trusted_source_authenticated,
                response.body_window_length as usize,
                response.body_window_complete,
                &mut host_ready,
            )
        }
    }

    #[unsafe(no_mangle)]
    pub extern "C" fn nre_policy_reset() -> u32 {
        // SAFETY: the host serializes calls into one policy instance.
        let state = unsafe { &mut *STATE.0.get() };
        let lifecycle = crate::ip::reset_lifecycle_status(state.cursor != 0, state.output != 0);
        if lifecycle != AbiStatus::Ok {
            return lifecycle as u32;
        }
        if state.overlay_inited && state.overlay_dirty {
            // SAFETY: host serializes calls and `overlay_inited` is true.
            let overlay_buf = unsafe { (*OVERLAY_BUF.0.get()).assume_init_mut() };
            reset_overlay_in_place(overlay_buf);
            state.overlay_dirty = false;
        }
        AbiStatus::Ok as u32
    }

    fn prepare_overlay(
        payload: &[u8],
        out: &mut EntryOverlay,
        dirty: &mut bool,
    ) -> Result<bool, ConfigDecodeError> {
        let trimmed = trim_ascii(payload);
        if trimmed.is_empty() || trimmed == b"null" || trimmed == b"{}" {
            out.mode = None;
            return Ok(false);
        }
        if trimmed == br#"{"mode":"deny"}"# {
            out.mode = Some(WafMode::Deny);
            return Ok(true);
        }
        if trimmed == br#"{"mode":"observe"}"# {
            out.mode = Some(WafMode::Observe);
            return Ok(true);
        }
        if trimmed == br#"{"mode":"off"}"# {
            out.mode = Some(WafMode::Off);
            return Ok(true);
        }
        *dirty = true;
        decode_overlay_into_bss(trimmed, out)
    }

    #[inline(never)]
    fn decode_overlay_into_bss(
        trimmed: &[u8],
        out: &mut EntryOverlay,
    ) -> Result<bool, ConfigDecodeError> {
        match decode_entry_overlay(trimmed)? {
            Some(decoded) => {
                *out = decoded;
                Ok(true)
            }
            None => Ok(false),
        }
    }

    fn reset_overlay_in_place(out: &mut EntryOverlay) {
        *out = EntryOverlay::EMPTY;
    }

    fn evaluate_fallback(
        state: &mut RuntimeState,
        cursor: usize,
        overlay: Option<&EntryOverlay>,
        effective_mode: WafMode,
        request_id: &str,
        host_ready: &mut bool,
    ) -> u64 {
        // SAFETY: host serializes calls; FALLBACK is exclusively owned here and
        // never re-borrowed mutably inside `evaluate_snapshot`.
        let fb = unsafe { &mut *FALLBACK.0.get() };
        let (
            path_len,
            query_len,
            headers_len,
            source_len,
            method_len,
            auth,
            body_len,
            body_complete,
        ) = {
            let host = match ensure_host(host_ready) {
                Ok(host) => host,
                Err(status) => {
                    return error_response(cursor, runtime_error(status), "host unavailable");
                }
            };
            let response = match host.read_normalized_http() {
                Ok(response) => response,
                Err(error) => {
                    return error_response(cursor, runtime_error(error.status), "host read failed");
                }
            };
            if let Err(status) = validate_snapshot_bounds(&response) {
                return error_response(cursor, runtime_error(status), "host read failed");
            }
            let path_len = match copy_into(&mut fb.path, response.path) {
                Ok(n) => n,
                Err(status) => {
                    return error_response(cursor, runtime_error(status), "host read failed");
                }
            };
            let query_len = match copy_into(&mut fb.query, response.query) {
                Ok(n) => n,
                Err(status) => {
                    return error_response(cursor, runtime_error(status), "host read failed");
                }
            };
            let headers_len = match copy_into(&mut fb.headers, response.headers) {
                Ok(n) => n,
                Err(status) => {
                    return error_response(cursor, runtime_error(status), "host read failed");
                }
            };
            let source_len = match copy_into(&mut fb.source, response.trusted_source) {
                Ok(n) => n,
                Err(status) => {
                    return error_response(cursor, runtime_error(status), "host read failed");
                }
            };
            let method_take = core::cmp::min(response.method.len(), MAX_METHOD_BYTES);
            let method_len = match copy_into(
                &mut fb.method,
                response.method.get(..method_take).unwrap_or(&[]),
            ) {
                Ok(n) => n,
                Err(status) => {
                    return error_response(cursor, runtime_error(status), "host read failed");
                }
            };
            (
                path_len,
                query_len,
                headers_len,
                source_len,
                method_len,
                response.trusted_source_authenticated,
                response.body_window_length as usize,
                response.body_window_complete,
            )
        };

        evaluate_snapshot(
            state,
            cursor,
            overlay,
            effective_mode,
            request_id,
            fb.method.get(..method_len).unwrap_or(&[]),
            fb.path.get(..path_len).unwrap_or(&[]),
            fb.query.get(..query_len).unwrap_or(&[]),
            fb.headers.get(..headers_len).unwrap_or(&[]),
            fb.source.get(..source_len).unwrap_or(&[]),
            auth,
            body_len,
            body_complete,
            host_ready,
        )
    }

    #[allow(clippy::too_many_arguments)]
    fn evaluate_snapshot(
        state: &mut RuntimeState,
        cursor: usize,
        overlay: Option<&EntryOverlay>,
        effective_mode: WafMode,
        request_id: &str,
        raw_method: &[u8],
        path: &[u8],
        query: &[u8],
        headers: &[u8],
        trusted_source: &[u8],
        trusted_source_authenticated: bool,
        body_length: usize,
        body_complete: bool,
        host_ready: &mut bool,
    ) -> u64 {
        let method = if raw_method.is_empty() {
            b"GET".as_slice()
        } else {
            raw_method
        };
        let host_header = extract_header_value(headers, b"host").unwrap_or(&[]);
        let authenticated = trusted_source_authenticated && !trusted_source.is_empty();

        // Fail visibly (Observe + trusted_source_unavailable) when source is unauthenticated,
        // without performing body reads or rate-limit state mutations.
        if !authenticated {
            let fields = EventPayloadFields {
                site: &[],
                rule_id: &[],
                rule_ids: &[],
                source_digest: compute_source_digest(trusted_source),
                action: PolicyAction::Observe,
                reason: DecisionReason::TrustedSourceUnavailable.as_str().as_bytes(),
                method,
                target: &[],
                category: &[],
                score: 0,
                matched_sample: &[],
                request_id: request_id.as_bytes(),
                status_code: 0,
                retry_after: 0,
                block_message: &[],
            };
            return finalize_event(cursor, fields, host_header, host_ready);
        }

        // Resolve `entry_id` on demand ONLY when config contains entry-scoped rules/exclusions.
        // Stored in dedicated `ENTRY_ID_BUF` so `FALLBACK` is never aliased.
        let mut entry_id_len = 0_usize;
        if needs_entry_id(&state.config)
            && let Ok(host) = ensure_host(host_ready)
            && let Ok(resp) = host.read_trusted_source()
            && let Some(src) = resp.source
        {
            let bytes = src.entry_id.as_bytes();
            let take = core::cmp::min(bytes.len(), MAX_ENTRY_ID_BYTES);
            // SAFETY: host serializes calls; ENTRY_ID_BUF is a distinct static and
            // this mutable borrow ends before the shared slice borrow below.
            let entry_buf = unsafe { &mut *ENTRY_ID_BUF.0.get() };
            if let (Some(dst), Some(s)) = (entry_buf.get_mut(..take), bytes.get(..take)) {
                dst.copy_from_slice(s);
                entry_id_len = take;
            }
        }
        // SAFETY: host serializes calls; no mutable borrow of ENTRY_ID_BUF is live.
        let entry_id: &[u8] = unsafe { (*ENTRY_ID_BUF.0.get()).get(..entry_id_len).unwrap_or(&[]) };

        // Pre-detection: check active `waf:ban:` and matching `rate_rules`.
        // Zero host state calls when no rate rules are enabled and adaptive_ban is disabled.
        let rate_req = RateRequest {
            method,
            path,
            entry_id,
            source_ip: trusted_source,
            effective_mode,
        };
        let mut rate_observe: Option<RateDecision> = None;
        let mut pre_now_ns: Option<u64> = None;

        if has_active_rate_policy(&state.config) {
            if !state.has_rate_grants {
                return error_response(
                    cursor,
                    RuntimeErrorCode::PermissionDenied,
                    "rate-limit permission denied",
                );
            }
            let host = match ensure_host(host_ready) {
                Ok(host) => host,
                Err(status) => {
                    return error_response(cursor, runtime_error(status), "host unavailable");
                }
            };
            let pre = state
                .rate_limiter
                .check_pre_detection(&state.config, &rate_req, host);
            pre_now_ns = pre.now_ns;
            if !pre.decision.is_allowed() {
                if pre.decision.action == PolicyAction::Deny {
                    // Short-circuit immediately (skip body read and WAF engine).
                    return finalize_rate_decision(
                        cursor,
                        &state.config,
                        overlay,
                        &pre.decision,
                        trusted_source,
                        method,
                        request_id,
                        host_header,
                        host_ready,
                    );
                }
                rate_observe = Some(pre.decision);
            }
        }

        // Demand-driven chunked body window read (4088B chunks up to effective body cap <= 64 KiB).
        let Some(buffers) = state.web_buffers.as_deref_mut() else {
            return error_response(
                cursor,
                RuntimeErrorCode::Unavailable,
                "policy not initialized",
            );
        };
        let engine = WafEngine::new(&state.config);
        let body_window = if body_length == 0 {
            if body_complete {
                BodyWindow::Complete(&[])
            } else {
                BodyWindow::Unavailable
            }
        } else {
            let need_body =
                engine.requires_body_for_request(path, method, host_header, entry_id, overlay);
            if !need_body {
                if body_complete {
                    BodyWindow::Complete(&[])
                } else {
                    BodyWindow::Unavailable
                }
            } else {
                let cap = overlay
                    .and_then(|o| o.body_inspect_max_bytes)
                    .unwrap_or_else(|| state.config.effective_body_inspect_max_bytes())
                    as usize;
                let target_len = core::cmp::min(body_length, core::cmp::min(cap, MAX_BODY_BYTES));
                let host = match ensure_host(host_ready) {
                    Ok(host) => host,
                    Err(status) => {
                        return error_response(cursor, runtime_error(status), "host read failed");
                    }
                };
                let body_buf = &mut buffers.body;
                let mut offset = 0_usize;
                let mut any_found = false;
                while offset < target_len {
                    let chunk_req = core::cmp::min(target_len - offset, BODY_CHUNK_BYTES);
                    let resp = match host.read_body_window(offset as u32, chunk_req as u32) {
                        Ok(r) => r,
                        Err(error) => {
                            return error_response(
                                cursor,
                                runtime_error(error.status),
                                "host read failed",
                            );
                        }
                    };
                    if !resp.found {
                        break;
                    }
                    any_found = true;
                    let chunk_len = resp.value.len();
                    if chunk_len == 0 {
                        break;
                    }
                    if chunk_len > chunk_req || offset + chunk_len > target_len {
                        return error_response(
                            cursor,
                            RuntimeErrorCode::ResourceExhausted,
                            "host read failed",
                        );
                    }
                    let Some(dst) = body_buf.get_mut(offset..offset + chunk_len) else {
                        return error_response(
                            cursor,
                            RuntimeErrorCode::ResourceExhausted,
                            "host read failed",
                        );
                    };
                    dst.copy_from_slice(resp.value);
                    offset += chunk_len;
                    if chunk_len < chunk_req {
                        break;
                    }
                }
                let slice = body_buf.get(..offset).unwrap_or(&[]);
                if !any_found {
                    BodyWindow::Unavailable
                } else if body_complete && offset >= body_length {
                    BodyWindow::Complete(slice)
                } else {
                    BodyWindow::Truncated(slice)
                }
            }
        };

        let req_ctx = RequestContext {
            method,
            path,
            query,
            headers,
            host: host_header,
            entry_id,
            trusted_source: TrustedSource {
                authenticated: true,
                address: trusted_source,
            },
            body: body_window,
        };
        let evaluation = engine.evaluate_request(&req_ctx, overlay, &mut buffers.eval);

        // Post-detection adaptive ban hook.
        if state.config.adaptive_ban().enabled {
            let host = match ensure_host(host_ready) {
                Ok(host) => host,
                Err(status) => {
                    return error_response(cursor, runtime_error(status), "host unavailable");
                }
            };
            match state.rate_limiter.record_post_detection_violation(
                &state.config,
                &rate_req,
                &evaluation,
                pre_now_ns,
                host,
            ) {
                AdaptiveBanOutcome::FailClosed(decision) => {
                    if evaluation.action == PolicyAction::Allow {
                        return finalize_rate_decision(
                            cursor,
                            &state.config,
                            overlay,
                            &decision,
                            trusted_source,
                            method,
                            request_id,
                            host_header,
                            host_ready,
                        );
                    }
                }
                AdaptiveBanOutcome::Banned {
                    tier,
                    ban_sec,
                    total_score,
                } => {
                    if evaluation.action == PolicyAction::Allow {
                        let mut rid = [0_u8; 48];
                        let src_rid = if !evaluation.rule_id().is_empty() {
                            evaluation.rule_id()
                        } else {
                            b"waf-adaptive-ban"
                        };
                        let take = core::cmp::min(src_rid.len(), rid.len());
                        if let (Some(dst), Some(s)) = (rid.get_mut(..take), src_rid.get(..take)) {
                            dst.copy_from_slice(s);
                        }
                        let ban_dec = RateDecision {
                            action: PolicyAction::Deny,
                            status_code: 429,
                            retry_after_sec: ban_sec.max(1),
                            reason: crate::RateReason::AdaptiveBanTriggered,
                            category: "adaptive_ban",
                            rule_id: rid,
                            rule_id_len: take as u8,
                            ban_tier: tier,
                            score: total_score,
                        };
                        return finalize_rate_decision(
                            cursor,
                            &state.config,
                            overlay,
                            &ban_dec,
                            trusted_source,
                            method,
                            request_id,
                            host_header,
                            host_ready,
                        );
                    }
                }
                AdaptiveBanOutcome::Observed { total_score, .. } => {
                    if evaluation.action == PolicyAction::Allow {
                        let mut rid = [0_u8; 48];
                        let src_rid = if !evaluation.rule_id().is_empty() {
                            evaluation.rule_id()
                        } else {
                            b"waf-adaptive-ban"
                        };
                        let take = core::cmp::min(src_rid.len(), rid.len());
                        if let (Some(dst), Some(s)) = (rid.get_mut(..take), src_rid.get(..take)) {
                            dst.copy_from_slice(s);
                        }
                        let obs_dec = RateDecision {
                            action: PolicyAction::Observe,
                            status_code: 0,
                            retry_after_sec: 0,
                            reason: crate::RateReason::AdaptiveBanTriggered,
                            category: "adaptive_ban",
                            rule_id: rid,
                            rule_id_len: take as u8,
                            ban_tier: 0,
                            score: total_score,
                        };
                        return finalize_rate_decision(
                            cursor,
                            &state.config,
                            overlay,
                            &obs_dec,
                            trusted_source,
                            method,
                            request_id,
                            host_header,
                            host_ready,
                        );
                    }
                }
                AdaptiveBanOutcome::Skipped | AdaptiveBanOutcome::Recorded => {}
            }
        }

        if evaluation.action != PolicyAction::Allow {
            return finalize_waf_evaluation(
                cursor,
                &evaluation,
                trusted_source,
                method,
                request_id,
                host_header,
                host_ready,
            );
        }

        if let Some(obs) = rate_observe {
            return finalize_rate_decision(
                cursor,
                &state.config,
                overlay,
                &obs,
                trusted_source,
                method,
                request_id,
                host_header,
                host_ready,
            );
        }

        success_response(cursor, PolicyAction::Allow, &[])
    }

    fn needs_entry_id(config: &PreparedConfig) -> bool {
        let arena = config.arena();
        for excl in arena.exclusions.iter().take(arena.exclusion_count as usize) {
            if excl.is_enabled() && !excl.entry_id.is_empty() {
                return true;
            }
        }
        for rule in config.rate_rules() {
            if rule.enabled && !rule.entry_id.is_empty() {
                return true;
            }
        }
        false
    }

    fn effective_block_message<'a>(
        config: &'a PreparedConfig,
        overlay: Option<&'a EntryOverlay>,
    ) -> &'a [u8] {
        if let Some(ov) = overlay
            && !ov.block_message.is_empty()
        {
            return ov.strings.get(ov.block_message);
        }
        config.pool_bytes(config.block_message)
    }

    #[allow(clippy::too_many_arguments)]
    fn finalize_rate_decision(
        cursor: usize,
        config: &PreparedConfig,
        overlay: Option<&EntryOverlay>,
        decision: &RateDecision,
        source: &[u8],
        method: &[u8],
        request_id: &str,
        host_header: &[u8],
        host_ready: &mut bool,
    ) -> u64 {
        let block_msg = if decision.action == PolicyAction::Deny {
            effective_block_message(config, overlay)
        } else {
            &[]
        };
        let fields = EventPayloadFields {
            site: &[],
            rule_id: decision.rule_id(),
            rule_ids: decision.rule_id(),
            source_digest: compute_source_digest(source),
            action: decision.action,
            reason: decision.reason.as_str().as_bytes(),
            method,
            target: b"rate_limit",
            category: decision.category.as_bytes(),
            score: decision.score,
            matched_sample: &[],
            request_id: request_id.as_bytes(),
            status_code: decision.status_code,
            retry_after: decision.retry_after_sec,
            block_message: block_msg,
        };
        finalize_event(cursor, fields, host_header, host_ready)
    }

    #[allow(clippy::too_many_arguments)]
    fn finalize_waf_evaluation(
        cursor: usize,
        evaluation: &Evaluation,
        source: &[u8],
        method: &[u8],
        request_id: &str,
        host_header: &[u8],
        host_ready: &mut bool,
    ) -> u64 {
        let digest = if evaluation.source_digest != 0 {
            evaluation.source_digest
        } else {
            compute_source_digest(source)
        };
        let fields = EventPayloadFields {
            site: &[],
            rule_id: evaluation.rule_id(),
            rule_ids: evaluation.rule_ids(),
            source_digest: digest,
            action: evaluation.action,
            reason: evaluation.reason.as_str().as_bytes(),
            method,
            target: evaluation.target_str().as_bytes(),
            category: evaluation.category_str().as_bytes(),
            score: u32::from(evaluation.score()),
            matched_sample: evaluation.matched_sample(),
            request_id: request_id.as_bytes(),
            status_code: evaluation.status_code,
            retry_after: 0,
            block_message: evaluation.block_message(),
        };
        finalize_event(cursor, fields, host_header, host_ready)
    }

    fn finalize_event(
        cursor: usize,
        fields: EventPayloadFields<'_>,
        host_header: &[u8],
        host_ready: &mut bool,
    ) -> u64 {
        let host = match ensure_host(host_ready) {
            Ok(host) => host,
            Err(status) => {
                return error_response(cursor, runtime_error(status), "host read failed");
            }
        };

        let mut site_buf = [0_u8; MAX_SITE_BYTES];
        let mut site_len = 0_usize;
        if let Ok(site_resp) = host.read_field("site")
            && site_resp.found
            && !site_resp.value.is_empty()
        {
            let take = core::cmp::min(site_resp.value.len(), MAX_SITE_BYTES);
            if let (Some(dst), Some(src)) = (site_buf.get_mut(..take), site_resp.value.get(..take))
            {
                dst.copy_from_slice(src);
                site_len = take;
            }
        }
        if site_len == 0 && !host_header.is_empty() {
            let take = core::cmp::min(host_header.len(), MAX_SITE_BYTES);
            if let (Some(dst), Some(src)) = (site_buf.get_mut(..take), host_header.get(..take)) {
                dst.copy_from_slice(src);
                site_len = take;
            }
        }
        if site_len == 0
            && let Ok(host_resp) = host.read_field("request.host")
            && host_resp.found
            && !host_resp.value.is_empty()
        {
            let take = core::cmp::min(host_resp.value.len(), MAX_SITE_BYTES);
            if let (Some(dst), Some(src)) = (site_buf.get_mut(..take), host_resp.value.get(..take))
            {
                dst.copy_from_slice(src);
                site_len = take;
            }
        }
        let enriched = EventPayloadFields {
            site: site_buf.get(..site_len).unwrap_or(&[]),
            ..fields
        };

        // SAFETY: host serializes calls; EVENT_BUF is exclusively owned here.
        let event_buf = unsafe { &mut *EVENT_BUF.0.get() };
        let Some(event_len) = write_event_json(&enriched, event_buf) else {
            return error_response(
                cursor,
                RuntimeErrorCode::ResourceExhausted,
                "event overflow",
            );
        };

        if let Err(status) = emit_observability(host, enriched.action) {
            return error_response(cursor, runtime_error(status), "host operation failed");
        }
        let Some(payload) = event_buf.get(..event_len) else {
            return error_response(cursor, RuntimeErrorCode::Internal, "invalid event");
        };
        success_response(cursor, enriched.action, payload)
    }

    fn trim_ascii(input: &[u8]) -> &[u8] {
        let mut s = 0;
        let mut e = input.len();
        while s < e && matches!(input.get(s), Some(&b' ' | &b'\n' | &b'\r' | &b'\t')) {
            s += 1;
        }
        while e > s && matches!(input.get(e - 1), Some(&b' ' | &b'\n' | &b'\r' | &b'\t')) {
            e -= 1;
        }
        input.get(s..e).unwrap_or(&[])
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
                let hname = trim_ascii(line.get(..colon).unwrap_or(&[]));
                if hname.eq_ignore_ascii_case(name) {
                    return Some(trim_ascii(line.get(colon + 1..).unwrap_or(&[])));
                }
            }
            start = if end < headers.len() { end + 1 } else { end };
        }
        None
    }

    #[inline]
    fn validate_snapshot_bounds(snapshot: &NormalizedHttpResponse<'_>) -> Result<(), AbiStatus> {
        if snapshot.path.len() > MAX_PATH_BYTES
            || snapshot.query.len() > MAX_QUERY_BYTES
            || snapshot.headers.len() > MAX_HEADERS_BYTES
            || snapshot.trusted_source.len() > MAX_SOURCE_BYTES
        {
            return Err(AbiStatus::ResourceExhausted);
        }
        Ok(())
    }

    #[inline]
    fn copy_into(dst: &mut [u8], src: &[u8]) -> Result<usize, AbiStatus> {
        if src.len() > dst.len() {
            return Err(AbiStatus::ResourceExhausted);
        }
        // SAFETY: length was bounded above and source/destination do not overlap.
        unsafe {
            core::ptr::copy_nonoverlapping(src.as_ptr(), dst.as_mut_ptr(), src.len());
        }
        Ok(src.len())
    }

    fn emit_observability(host: &mut WafHost, action: PolicyAction) -> Result<(), AbiStatus> {
        if action != PolicyAction::Allow {
            let event_action = if action == PolicyAction::Deny {
                nre_policy_guest::SecurityEventAction::Deny
            } else {
                nre_policy_guest::SecurityEventAction::Observe
            };
            host.emit_event(
                nre_policy_guest::SecurityEventCode::WafRuleMatch,
                event_action,
            )
            .map_err(|error| error.status)?;
        }
        Ok(())
    }

    #[inline]
    fn ensure_host(ready: &mut bool) -> Result<&'static mut WafHost, AbiStatus> {
        // SAFETY: the host serializes calls into one policy instance; callers
        // ensure no overlapping references into HOST exist across calls.
        let host = unsafe { &mut *HOST.0.get() };
        if !*ready {
            host.reset_limits(HostLimits::new(HOST_CALL_LIMIT, HOST_RESPONSE_BYTES))
                .map_err(|error| error.status)?;
            *ready = true;
        }
        Ok(host)
    }

    fn success_response(cursor: usize, action: PolicyAction, payload: &[u8]) -> u64 {
        let start = cursor.min(EVAL_INPUT_BYTES);
        // SAFETY: `ARENA` has length `EVAL_INPUT_BYTES + OUTPUT_BYTES` and `start <= EVAL_INPUT_BYTES`,
        // so `[start..start + OUTPUT_BYTES]` is strictly in-bounds and disjoint from `[0..start]`.
        let output = unsafe {
            slice::from_raw_parts_mut(ARENA.0.get().cast::<u8>().add(start), OUTPUT_BYTES)
        };
        match encode_evaluate_success(output, action, payload) {
            Ok(encoded) => pack_policy_buffer(encoded.as_ptr() as u32, encoded.len() as u32),
            Err(_) => 0,
        }
    }

    fn error_response(cursor: usize, code: RuntimeErrorCode, message: &str) -> u64 {
        let start = cursor.min(EVAL_INPUT_BYTES);
        // SAFETY: `ARENA` has length `EVAL_INPUT_BYTES + OUTPUT_BYTES` and `start <= EVAL_INPUT_BYTES`,
        // so `[start..start + OUTPUT_BYTES]` is strictly in-bounds and disjoint from `[0..start]`.
        let output = unsafe {
            slice::from_raw_parts_mut(ARENA.0.get().cast::<u8>().add(start), OUTPUT_BYTES)
        };
        match encode_evaluate_error(output, code, message, false) {
            Ok(encoded) => pack_policy_buffer(encoded.as_ptr() as u32, encoded.len() as u32),
            Err(_) => 0,
        }
    }

    fn guest_input(pointer: u32, length: u32, state: &RuntimeState) -> Option<&'static [u8]> {
        let length = length as usize;
        if pointer != allocation_pointer(state) || length == 0 || length != state.cursor {
            return None;
        }
        // SAFETY: the host supplies the exact guest allocation returned by
        // nre_policy_alloc and the range was bounded above.
        Some(unsafe { slice::from_raw_parts(pointer as *const u8, length) })
    }

    fn runtime_error(status: AbiStatus) -> RuntimeErrorCode {
        match status {
            AbiStatus::InvalidArgument => RuntimeErrorCode::InvalidArgument,
            AbiStatus::PermissionDenied => RuntimeErrorCode::PermissionDenied,
            AbiStatus::ResourceExhausted => RuntimeErrorCode::ResourceExhausted,
            AbiStatus::DeadlineExceeded => RuntimeErrorCode::DeadlineExceeded,
            AbiStatus::Unavailable => RuntimeErrorCode::Unavailable,
            AbiStatus::IncompatibleAbi => RuntimeErrorCode::IncompatibleAbi,
            AbiStatus::Internal | AbiStatus::Ok => RuntimeErrorCode::Internal,
        }
    }
}
