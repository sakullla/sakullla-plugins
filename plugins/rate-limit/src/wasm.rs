use core::cell::UnsafeCell;
use core::mem::MaybeUninit;
use core::sync::atomic::{AtomicBool, Ordering};

use nre_policy_guest::{
    ABI_MAJOR_VERSION, AbiStatus, EvaluateRequest, HostClient, HostLimits, InitRequest,
    PolicyAction, RuntimeErrorCode, SecurityEventAction, SecurityEventCode, WasmHost, WireLimits,
    encode_evaluate_error, encode_evaluate_success, pack_policy_buffer,
};

use crate::RateLimitRuntime;
use crate::runtime::{
    HOST_REQUEST_BYTES, HOST_RESPONSE_BYTES, init_lifecycle_status, reset_lifecycle_status,
    valid_input_allocation,
};

const INPUT_BYTES: usize = 128 << 10;
const OUTPUT_BYTES: usize = 4 << 10;

struct Shared<T>(UnsafeCell<T>);

// SAFETY: a policy WASM instance is entered serially by its host.
unsafe impl<T> Sync for Shared<T> {}

static INPUT: Shared<[u8; INPUT_BYTES + 1]> = Shared(UnsafeCell::new([0; INPUT_BYTES + 1]));
static OUTPUT: Shared<[u8; OUTPUT_BYTES]> = Shared(UnsafeCell::new([0; OUTPUT_BYTES]));
static HOST: Shared<HostClient<WasmHost, HOST_REQUEST_BYTES, HOST_RESPONSE_BYTES>> =
    Shared(UnsafeCell::new(HostClient::new_zeroed(WasmHost)));
static RUNTIME: Shared<MaybeUninit<RateLimitRuntime>> =
    Shared(UnsafeCell::new(MaybeUninit::uninit()));
static INPUT_ACTIVE: AtomicBool = AtomicBool::new(false);
static OUTPUT_ACTIVE: AtomicBool = AtomicBool::new(false);
static INITIALIZED: AtomicBool = AtomicBool::new(false);

#[unsafe(no_mangle)]
pub extern "C" fn nre_policy_version() -> u32 {
    ABI_MAJOR_VERSION
}

#[unsafe(no_mangle)]
pub extern "C" fn nre_policy_alloc(size: u32) -> u32 {
    if !valid_input_allocation(size, INPUT_BYTES)
        || INPUT_ACTIVE
            .compare_exchange(false, true, Ordering::AcqRel, Ordering::Acquire)
            .is_err()
    {
        return 0;
    }
    input_pointer()
}

#[unsafe(no_mangle)]
pub extern "C" fn nre_policy_free(pointer: u32, length: u32) {
    if pointer == input_pointer() && length as usize <= INPUT_BYTES {
        INPUT_ACTIVE.store(false, Ordering::Release);
    } else if pointer == OUTPUT.0.get().cast::<u8>() as u32 && length as usize <= OUTPUT_BYTES {
        OUTPUT_ACTIVE.store(false, Ordering::Release);
    }
}

#[unsafe(no_mangle)]
pub extern "C" fn nre_policy_init(pointer: u32, length: u32) -> u32 {
    let lifecycle = init_lifecycle_status(INITIALIZED.load(Ordering::Acquire));
    if lifecycle != AbiStatus::Ok {
        return lifecycle as u32;
    }
    let Ok(frame) = input_frame(pointer, length) else {
        return AbiStatus::InvalidArgument as u32;
    };
    let Ok(request) = InitRequest::decode(frame, WireLimits::POLICY_INPUT) else {
        return AbiStatus::InvalidArgument as u32;
    };
    match RateLimitRuntime::initialize(request) {
        Ok(state) => {
            // SAFETY: single-threaded WASM instance; INITIALIZED publishes state.
            unsafe { (*RUNTIME.0.get()).write(state) };
            INITIALIZED.store(true, Ordering::Release);
            AbiStatus::Ok as u32
        }
        Err(status) => status as u32,
    }
}

#[unsafe(no_mangle)]
pub extern "C" fn nre_policy_evaluate(pointer: u32, length: u32) -> u64 {
    if pointer == u32::MAX {
        retain_required_imports(length);
        return 0;
    }
    if !INITIALIZED.load(Ordering::Acquire) {
        return encode_error(RuntimeErrorCode::Unavailable, "policy-not-initialized");
    }
    let frame = match input_frame(pointer, length) {
        Ok(frame) => frame,
        Err(_) => return encode_error(RuntimeErrorCode::InvalidArgument, "invalid-input-frame"),
    };
    let request = match EvaluateRequest::decode(frame, WireLimits::POLICY_INPUT) {
        Ok(request)
            if matches!(request.extension_point, "http.request" | "l4.accept")
                && !request.request_id.is_empty() =>
        {
            request
        }
        _ => {
            return encode_error(
                RuntimeErrorCode::InvalidArgument,
                "invalid-evaluate-request",
            );
        }
    };
    // SAFETY: single-threaded WASM instance and INITIALIZED was release-stored.
    let state = unsafe { (*RUNTIME.0.get()).assume_init_mut() };
    // SAFETY: single-threaded WASM instance grants exclusive access to HOST.
    let host = unsafe { &mut *HOST.0.get() };
    match state.evaluate_with_client(request, host) {
        Ok(result) => encode_success(result.action),
        Err(error) => encode_error(error.code, error.message),
    }
}

#[unsafe(no_mangle)]
pub extern "C" fn nre_policy_reset() -> u32 {
    let lifecycle = reset_lifecycle_status(
        INPUT_ACTIVE.load(Ordering::Acquire),
        OUTPUT_ACTIVE.load(Ordering::Acquire),
    );
    if lifecycle != AbiStatus::Ok {
        return lifecycle as u32;
    }
    AbiStatus::Ok as u32
}

fn encode_success(action: PolicyAction) -> u64 {
    let Some(output) = output_buffer() else {
        return 0;
    };
    match encode_evaluate_success(output, action, &[]) {
        Ok(frame) => pack_policy_buffer(OUTPUT.0.get().cast::<u8>() as u32, frame.len() as u32),
        Err(_) => release_failed_output(),
    }
}

fn encode_error(code: RuntimeErrorCode, message: &'static str) -> u64 {
    let Some(output) = output_buffer() else {
        return 0;
    };
    match encode_evaluate_error(output, code, message, false) {
        Ok(frame) => pack_policy_buffer(OUTPUT.0.get().cast::<u8>() as u32, frame.len() as u32),
        Err(_) => release_failed_output(),
    }
}

fn output_buffer() -> Option<&'static mut [u8; OUTPUT_BYTES]> {
    if OUTPUT_ACTIVE
        .compare_exchange(false, true, Ordering::AcqRel, Ordering::Acquire)
        .is_err()
    {
        return None;
    }
    // SAFETY: OUTPUT_ACTIVE grants exclusive access until Host free.
    Some(unsafe { &mut *OUTPUT.0.get() })
}

fn release_failed_output() -> u64 {
    OUTPUT_ACTIVE.store(false, Ordering::Release);
    0
}

fn input_frame(pointer: u32, length: u32) -> Result<&'static [u8], ()> {
    if !INPUT_ACTIVE.load(Ordering::Acquire)
        || pointer != input_pointer()
        || length == 0
        || length as usize > INPUT_BYTES
    {
        return Err(());
    }
    // SAFETY: alloc established this bounded range and guest only reads it.
    Ok(unsafe { core::slice::from_raw_parts(input_pointer() as *const u8, length as usize) })
}

fn input_pointer() -> u32 {
    INPUT.0.get().cast::<u8>() as u32 + 1
}

fn retain_required_imports(operation: u32) {
    // SAFETY: single-threaded WASM instance; only invoked via sentinel pointer.
    let host = unsafe { &mut *HOST.0.get() };
    if host.reset_limits(HostLimits::new(2, 64)).is_err() {
        return;
    }
    match operation % 6 {
        0 => {
            let _ = host.read_field("source.ip");
        }
        1 => {
            let _ = host.read_body_window(0, 1);
        }
        2 => {
            let _ = host.state_get("generation");
        }
        3 => {
            let _ = host.state_put("generation", b"anchor");
        }
        4 => {
            let _ = host.emit_event(SecurityEventCode::IpRuleMatch, SecurityEventAction::Deny);
        }
        _ => {
            let _ = host.add_metric("rate_limit_anchor", 0);
        }
    }
}

#[panic_handler]
fn panic(_: &core::panic::PanicInfo<'_>) -> ! {
    core::arch::wasm32::unreachable()
}
