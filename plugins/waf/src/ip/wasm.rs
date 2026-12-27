//! Per-instance IP stage of the WAF artifact. The Web stage owns the ABI
//! and the shared I/O arena. IP queries have a larger, separate host buffer.
use core::mem::MaybeUninit;

use super::config::OverlayScratch;
pub(crate) use super::config::is_ip_stage;
use super::runtime::{HOST_REQUEST_BYTES, HOST_RESPONSE_BYTES, emit_failure_with_host};
use super::{EvaluationError, RuntimeState};
use nre_policy_guest::{
    AbiStatus, HostClient, InitRequest, PolicyAction, RuntimeErrorCode, WasmHost,
};

pub(crate) struct Stage {
    state: MaybeUninit<RuntimeState>,
    host: HostClient<WasmHost, HOST_REQUEST_BYTES, HOST_RESPONSE_BYTES>,
    scratch: OverlayScratch,
}

impl Stage {
    pub(crate) const EMPTY: Self = Self {
        state: MaybeUninit::uninit(),
        host: HostClient::new_zeroed(WasmHost),
        scratch: OverlayScratch::EMPTY,
    };

    pub(crate) fn initialize(&mut self, request: InitRequest<'_>) -> AbiStatus {
        match RuntimeState::initialize_with_host(request, &mut self.host) {
            Ok(state) => {
                self.state.write(state);
                AbiStatus::Ok
            }
            Err(error) => error_status(error),
        }
    }

    /// # Safety
    /// Call only after a successful initialize on this instance.
    pub(crate) unsafe fn evaluate(
        &mut self,
        overlay: &[u8],
    ) -> Result<PolicyAction, (RuntimeErrorCode, &'static str)> {
        // SAFETY: the ABI dispatches here only after initialize published the state.
        let state = unsafe { self.state.assume_init_ref() };
        match state.evaluate_with_scratch(overlay, &mut self.host, &mut self.scratch) {
            Ok(result) => Ok(result.action),
            Err(error) => {
                emit_failure_with_host(error, &mut self.host);
                Err((error.code, error_message(error)))
            }
        }
    }
}

fn error_status(error: RuntimeErrorCode) -> AbiStatus {
    match error {
        RuntimeErrorCode::InvalidArgument => AbiStatus::InvalidArgument,
        RuntimeErrorCode::PermissionDenied => AbiStatus::PermissionDenied,
        RuntimeErrorCode::ResourceExhausted => AbiStatus::ResourceExhausted,
        RuntimeErrorCode::DeadlineExceeded => AbiStatus::DeadlineExceeded,
        RuntimeErrorCode::Unavailable => AbiStatus::Unavailable,
        RuntimeErrorCode::IncompatibleAbi => AbiStatus::IncompatibleAbi,
        RuntimeErrorCode::Internal | RuntimeErrorCode::Unspecified => AbiStatus::Internal,
    }
}

fn error_message(error: EvaluationError) -> &'static str {
    use nre_policy_guest::SecurityEventReason as Reason;
    match error.event.reason {
        Reason::SourceUnauthenticated => "source-unauthenticated",
        Reason::DatasetUnavailable => "dataset-unavailable",
        Reason::ClassificationMissing => "classification-missing",
        Reason::BudgetExceeded => "budget-exceeded",
        Reason::DataInvalid => "data-invalid",
        Reason::CoverageUnknown => "coverage-unknown",
        _ => "policy-check-failed",
    }
}
