#![cfg_attr(target_arch = "wasm32", no_std)]
#![forbid(unsafe_op_in_unsafe_fn)]

mod config_json;
mod engine;

pub use config_json::{ConfigDecodeError, decode_config, decode_overlay};
pub use engine::{
    BodyWindow, ConfigError, CustomRule, DecisionReason, Evaluation, Exclusion, NormalizedRequest,
    PreparedConfig, Target, TrustedSource, WafConfig, WafEngine, WafMode, prepare_config,
};

#[cfg(target_arch = "wasm32")]
#[panic_handler]
fn panic(_info: &core::panic::PanicInfo<'_>) -> ! {
    core::arch::wasm32::unreachable()
}

#[cfg(target_arch = "wasm32")]
mod wasm {
    use core::cell::UnsafeCell;
    use core::slice;

    use nre_policy_guest::{
        ABI_MAJOR_VERSION, AbiStatus, EvaluateRequest, HostClient, HostLimits, InitRequest,
        NormalizedHttpResponse, PolicyAction, RuntimeErrorCode, WasmHost, WireLimits,
        encode_evaluate_error, encode_evaluate_success, pack_policy_buffer,
    };

    use crate::{
        BodyWindow, DecisionReason, Evaluation, PreparedConfig, WafEngine, WafMode, decode_config,
        decode_overlay,
    };

    const ARENA_BYTES: usize = 132 * 1024;
    const OUTPUT_BYTES: usize = 4096;
    const FIELD_BYTES: usize = 4096;
    const BODY_WINDOW_BYTES: usize = 4088;
    const MAX_PATH_BYTES: usize = 4096;
    const MAX_QUERY_BYTES: usize = 4096;
    const MAX_HEADERS_BYTES: usize = 32 * 1024;
    const SCRATCH_HEADERS_BYTES: usize = 8192;
    const MAX_SOURCE_BYTES: usize = 64;
    const MAX_SITE_BYTES: usize = 96;

    type WafHost = HostClient<WasmHost, 512, FIELD_BYTES>;

    struct Shared<T>(UnsafeCell<T>);

    // A policy instance is entered serially by its host. Keeping the unsafe
    // boundary here makes that ABI invariant explicit and auditable.
    unsafe impl<T> Sync for Shared<T> {}

    // All statics below are all-zero initialized so the linker places them in
    // `.bss` (0 bytes in the compiled `.wasm` binary).
    static ARENA: Shared<[u8; ARENA_BYTES + OUTPUT_BYTES]> =
        Shared(UnsafeCell::new([0; ARENA_BYTES + OUTPUT_BYTES]));

    static HOST: Shared<WafHost> = Shared(UnsafeCell::new(HostClient::new_zeroed(WasmHost)));

    struct RuntimeState {
        cursor: usize,
        config: PreparedConfig,
        initialized: bool,
    }

    static STATE: Shared<RuntimeState> = Shared(UnsafeCell::new(RuntimeState {
        cursor: 0,
        config: PreparedConfig::managed_only(WafMode::Observe),
        initialized: false,
    }));

    struct Scratch {
        path_lower: [u8; MAX_PATH_BYTES],
        query_lower: [u8; MAX_QUERY_BYTES],
        headers_lower: [u8; SCRATCH_HEADERS_BYTES],
        body_lower: [u8; BODY_WINDOW_BYTES],
        fallback_path: [u8; MAX_PATH_BYTES],
        fallback_source: [u8; MAX_SOURCE_BYTES],
    }

    static SCRATCH: Shared<Scratch> = Shared(UnsafeCell::new(Scratch {
        path_lower: [0; MAX_PATH_BYTES],
        query_lower: [0; MAX_QUERY_BYTES],
        headers_lower: [0; SCRATCH_HEADERS_BYTES],
        body_lower: [0; BODY_WINDOW_BYTES],
        fallback_path: [0; MAX_PATH_BYTES],
        fallback_source: [0; MAX_SOURCE_BYTES],
    }));

    #[unsafe(no_mangle)]
    pub extern "C" fn nre_policy_version() -> u32 {
        ABI_MAJOR_VERSION
    }

    #[unsafe(no_mangle)]
    pub extern "C" fn nre_policy_alloc(length: u32) -> u32 {
        let length = length as usize;
        if length == 0 || length > ARENA_BYTES {
            return 0;
        }
        // SAFETY: the host serializes calls into one policy instance and writes
        // exact `length` bytes before invoking init or evaluate.
        let state = unsafe { &mut *STATE.0.get() };
        state.cursor = length;
        // SAFETY: ARENA is instance-owned and serially accessed.
        let arena = unsafe { &mut *ARENA.0.get() };
        arena.as_mut_ptr() as u32
    }

    #[unsafe(no_mangle)]
    pub extern "C" fn nre_policy_free(_pointer: u32, _length: u32) {
        // The fixed arena is instance-owned. The next allocation reclaims it.
    }

    #[unsafe(no_mangle)]
    pub extern "C" fn nre_policy_init(pointer: u32, length: u32) -> u32 {
        let input = match guest_input(pointer, length) {
            Some(input) => input,
            None => return AbiStatus::InvalidArgument as u32,
        };
        let request = match InitRequest::decode(input, WireLimits::POLICY_INPUT) {
            Ok(request) => request,
            Err(error) => return error.status as u32,
        };
        for required in ["http.inspect", "event.emit", "policy.trusted-source"] {
            match request.granted_scopes.contains(required) {
                Ok(true) => {}
                Ok(false) => return AbiStatus::PermissionDenied as u32,
                Err(error) => return error.status as u32,
            }
        }
        let config = match decode_config(request.config) {
            Ok(config) => config,
            Err(_) => return AbiStatus::InvalidArgument as u32,
        };
        // SAFETY: the host serializes calls into one policy instance.
        let state = unsafe { &mut *STATE.0.get() };
        state.config = config;
        state.initialized = true;
        AbiStatus::Ok as u32
    }

    #[unsafe(no_mangle)]
    pub extern "C" fn nre_policy_evaluate(pointer: u32, length: u32) -> u64 {
        let input = match guest_input(pointer, length) {
            Some(input) => input,
            None => return error_response(RuntimeErrorCode::InvalidArgument, "invalid input"),
        };
        let request = match EvaluateRequest::decode(input, WireLimits::POLICY_INPUT) {
            Ok(request) => request,
            Err(_) => return error_response(RuntimeErrorCode::InvalidArgument, "invalid request"),
        };
        // SAFETY: the host serializes calls into one policy instance; STATE is
        // only read during evaluation and never mutably aliased here.
        let state = unsafe { &*STATE.0.get() };
        if !state.initialized {
            return error_response(RuntimeErrorCode::Unavailable, "policy not initialized");
        }
        let mode = match decode_overlay(request.payload) {
            Ok(Some(mode)) => mode,
            Ok(None) => state.config.mode(),
            Err(_) => return error_response(RuntimeErrorCode::InvalidArgument, "invalid overlay"),
        };

        let mut host_ready = false;
        if request.normalized_http.is_empty() {
            evaluate_fallback(&state.config, mode, &mut host_ready)
        } else {
            let response = match NormalizedHttpResponse::decode(
                request.normalized_http,
                WireLimits::POLICY_INPUT,
            ) {
                Ok(response) => response,
                Err(error) => {
                    return error_response(runtime_error(error.status), "invalid snapshot");
                }
            };
            if let Err(status) = validate_snapshot_bounds(&response) {
                return error_response(runtime_error(status), "invalid snapshot");
            }
            evaluate_inline(&state.config, mode, &response, &mut host_ready)
        }
    }

    #[unsafe(no_mangle)]
    pub extern "C" fn nre_policy_reset() -> u32 {
        // SAFETY: the host serializes calls into one policy instance.
        let state = unsafe { &mut *STATE.0.get() };
        state.cursor = 0;
        // Clear only per-request allocation/output state. The parsed config and
        // initialized generation remain reusable across requests.
        AbiStatus::Ok as u32
    }

    fn evaluate_inline(
        config: &PreparedConfig,
        mode: WafMode,
        response: &NormalizedHttpResponse<'_>,
        host_ready: &mut bool,
    ) -> u64 {
        let engine = WafEngine::new(config);
        // SAFETY: the host serializes calls into one policy instance.
        let scratch = unsafe { &mut *SCRATCH.0.get() };
        let authenticated =
            response.trusted_source_authenticated && !response.trusted_source.is_empty();
        let mut evaluation = engine.evaluate_non_body_with_mode(
            response.path,
            response.query,
            response.headers,
            authenticated,
            mode,
            &mut scratch.path_lower,
            &mut scratch.query_lower,
            &mut scratch.headers_lower,
        );
        if evaluation.reason == DecisionReason::BodyWindowSkipped {
            let body_length = response.body_window_length as usize;
            if body_length == 0 {
                if response.body_window_complete {
                    evaluation = Evaluation::clean_lazy();
                }
            } else {
                let requested = core::cmp::min(body_length, BODY_WINDOW_BYTES);
                let host = match ensure_host(host_ready) {
                    Ok(host) => host,
                    Err(status) => {
                        return error_response(runtime_error(status), "host read failed");
                    }
                };
                let body_response = match host.read_body_window(0, requested as u32) {
                    Ok(body_response) => body_response,
                    Err(error) => {
                        return error_response(runtime_error(error.status), "host read failed");
                    }
                };
                if body_response.value.len() > BODY_WINDOW_BYTES {
                    return error_response(
                        runtime_error(AbiStatus::ResourceExhausted),
                        "host read failed",
                    );
                }
                let body_window = if !body_response.found {
                    BodyWindow::Unavailable
                } else if response.body_window_complete && body_length <= BODY_WINDOW_BYTES {
                    BodyWindow::Complete(body_response.value)
                } else {
                    BodyWindow::Truncated(body_response.value)
                };
                evaluation = engine.evaluate_body_with_mode(
                    response.path,
                    body_window,
                    mode,
                    &mut scratch.body_lower,
                );
            }
        }
        if evaluation.action == PolicyAction::Allow {
            return success_response(PolicyAction::Allow, &[]);
        }
        finalize_non_allow(evaluation, response.trusted_source, host_ready)
    }

    fn evaluate_fallback(config: &PreparedConfig, mode: WafMode, host_ready: &mut bool) -> u64 {
        let engine = WafEngine::new(config);
        // SAFETY: the host serializes calls into one policy instance.
        let scratch = unsafe { &mut *SCRATCH.0.get() };
        let (mut evaluation, need_body, body_length, body_complete, path_len, source_len) = {
            let host = match ensure_host(host_ready) {
                Ok(host) => host,
                Err(status) => {
                    return error_response(runtime_error(status), "host unavailable");
                }
            };
            let response = match host.read_normalized_http() {
                Ok(response) => response,
                Err(error) => {
                    return error_response(runtime_error(error.status), "host read failed");
                }
            };
            if let Err(status) = validate_snapshot_bounds(&response) {
                return error_response(runtime_error(status), "host read failed");
            }
            let authenticated =
                response.trusted_source_authenticated && !response.trusted_source.is_empty();
            let mut evaluation = engine.evaluate_non_body_with_mode(
                response.path,
                response.query,
                response.headers,
                authenticated,
                mode,
                &mut scratch.path_lower,
                &mut scratch.query_lower,
                &mut scratch.headers_lower,
            );
            let body_length = response.body_window_length as usize;
            let mut need_body = false;
            if evaluation.reason == DecisionReason::BodyWindowSkipped {
                if body_length == 0 {
                    if response.body_window_complete {
                        evaluation = Evaluation::clean_lazy();
                    }
                } else {
                    need_body = true;
                }
            }
            if !need_body && evaluation.action == PolicyAction::Allow {
                return success_response(PolicyAction::Allow, &[]);
            }
            let path_len = if need_body && config.has_exclusions() {
                match copy_into(&mut scratch.fallback_path, response.path) {
                    Ok(len) => len,
                    Err(status) => {
                        return error_response(runtime_error(status), "host read failed");
                    }
                }
            } else {
                0
            };
            let source_len = match copy_into(&mut scratch.fallback_source, response.trusted_source)
            {
                Ok(len) => len,
                Err(status) => return error_response(runtime_error(status), "host read failed"),
            };
            (
                evaluation,
                need_body,
                body_length,
                response.body_window_complete,
                path_len,
                source_len,
            )
        };
        if need_body {
            let requested = core::cmp::min(body_length, BODY_WINDOW_BYTES);
            let host = match ensure_host(host_ready) {
                Ok(host) => host,
                Err(status) => return error_response(runtime_error(status), "host read failed"),
            };
            let body_response = match host.read_body_window(0, requested as u32) {
                Ok(body_response) => body_response,
                Err(error) => {
                    return error_response(runtime_error(error.status), "host read failed");
                }
            };
            if body_response.value.len() > BODY_WINDOW_BYTES {
                return error_response(
                    runtime_error(AbiStatus::ResourceExhausted),
                    "host read failed",
                );
            }
            let body_window = if !body_response.found {
                BodyWindow::Unavailable
            } else if body_complete && body_length <= BODY_WINDOW_BYTES {
                BodyWindow::Complete(body_response.value)
            } else {
                BodyWindow::Truncated(body_response.value)
            };
            let saved_path = scratch.fallback_path.get(..path_len).unwrap_or(&[]);
            evaluation = engine.evaluate_body_with_mode(
                saved_path,
                body_window,
                mode,
                &mut scratch.body_lower,
            );
        }
        if evaluation.action == PolicyAction::Allow {
            return success_response(PolicyAction::Allow, &[]);
        }
        let saved_source = scratch.fallback_source.get(..source_len).unwrap_or(&[]);
        finalize_non_allow(evaluation, saved_source, host_ready)
    }

    fn finalize_non_allow(evaluation: Evaluation, source: &[u8], host_ready: &mut bool) -> u64 {
        let host = match ensure_host(host_ready) {
            Ok(host) => host,
            Err(status) => return error_response(runtime_error(status), "host read failed"),
        };
        let mut event = [0; 256];
        let event_len = {
            let mut site_buf = [0_u8; MAX_SITE_BYTES];
            let mut site_len = 0usize;
            if let Ok(site_response) = host.read_field("site") {
                if site_response.found && !site_response.value.is_empty() {
                    let take = core::cmp::min(site_response.value.len(), MAX_SITE_BYTES);
                    if let (Some(dst), Some(src)) =
                        (site_buf.get_mut(..take), site_response.value.get(..take))
                    {
                        dst.copy_from_slice(src);
                        site_len = take;
                    }
                }
            }
            if site_len == 0 {
                if let Ok(host_response) = host.read_field("request.host") {
                    if host_response.found && !host_response.value.is_empty() {
                        let take = core::cmp::min(host_response.value.len(), MAX_SITE_BYTES);
                        if let (Some(dst), Some(src)) =
                            (site_buf.get_mut(..take), host_response.value.get(..take))
                        {
                            dst.copy_from_slice(src);
                            site_len = take;
                        }
                    }
                }
            }
            let site_text = bound_utf8(site_buf.get(..site_len).unwrap_or(&[]));
            match evaluation.write_event_with_source(site_text, source, &mut event) {
                Some(len) => len,
                None => {
                    return error_response(
                        runtime_error(AbiStatus::ResourceExhausted),
                        "host read failed",
                    );
                }
            }
        };
        if let Err(status) = emit_observability(host, evaluation.action) {
            return error_response(runtime_error(status), "host operation failed");
        }
        let Some(payload) = event.get(..event_len) else {
            return error_response(RuntimeErrorCode::Internal, "invalid event");
        };
        success_response(evaluation.action, payload)
    }

    #[inline]
    fn bound_utf8(bytes: &[u8]) -> &str {
        if bytes.is_empty() {
            return "";
        }
        let mut end = bytes.len();
        while end > 0 {
            if let Ok(text) = core::str::from_utf8(bytes.get(..end).unwrap_or(&[])) {
                return text;
            }
            end -= 1;
        }
        "unknown"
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
            host.reset_limits(HostLimits::new(16, FIELD_BYTES))
                .map_err(|error| error.status)?;
            *ready = true;
        }
        Ok(host)
    }

    fn success_response(action: PolicyAction, payload: &[u8]) -> u64 {
        // SAFETY: the host serializes calls into one policy instance.
        let state = unsafe { &*STATE.0.get() };
        let start = state.cursor.min(ARENA_BYTES);
        // SAFETY: evaluation is complete and `input` is no longer borrowed; the
        // output slice `[start..start + OUTPUT_BYTES]` never overlaps `[0..start]`.
        let arena = unsafe { &mut *ARENA.0.get() };
        let Some(output) = arena.get_mut(start..start + OUTPUT_BYTES) else {
            return 0;
        };
        match encode_evaluate_success(output, action, payload) {
            Ok(encoded) => pack_policy_buffer(encoded.as_ptr() as u32, encoded.len() as u32),
            Err(_) => 0,
        }
    }

    fn error_response(code: RuntimeErrorCode, message: &str) -> u64 {
        // SAFETY: the host serializes calls into one policy instance.
        let state = unsafe { &*STATE.0.get() };
        let start = state.cursor.min(ARENA_BYTES);
        // SAFETY: evaluation is complete; output range does not overlap input.
        let arena = unsafe { &mut *ARENA.0.get() };
        let Some(output) = arena.get_mut(start..start + OUTPUT_BYTES) else {
            return 0;
        };
        match encode_evaluate_error(output, code, message, false) {
            Ok(encoded) => pack_policy_buffer(encoded.as_ptr() as u32, encoded.len() as u32),
            Err(_) => 0,
        }
    }

    fn guest_input(pointer: u32, length: u32) -> Option<&'static [u8]> {
        let length = length as usize;
        if pointer == 0 || length == 0 || length > ARENA_BYTES {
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
