use crate::abi_generated::{self, field};
use crate::{
    AbiStatus, BytesResponse, DatasetQueryRequest, DatasetQueryResponse, DatasetResolveRequest,
    DatasetResolveResponse, FrameWriter, GuestError, MonotonicNowResponse, NormalizedHttpResponse,
    PolicySecurityEvent, PolicyTrustedSourceResponse, ReasonCode, SecurityEventAction,
    SecurityEventCode, StateCompareAndSwapRequest, StateCompareAndSwapResponse, WireLimits,
    unpack_host_result,
};

#[derive(Clone, Copy, Debug, Eq, PartialEq)]
pub enum HostImport {
    ReadField,
    ReadNormalizedHttp,
    ReadTrustedSource,
    DatasetQuery,
    DatasetResolve,
    ReadBodyWindow,
    StateGet,
    StatePut,
    EmitEvent,
    AddMetric,
    MonotonicNow,
    StateCas,
}

impl HostImport {
    pub const fn module(self) -> &'static str {
        abi_generated::HOST_MODULE
    }

    pub const fn name(self) -> &'static str {
        match self {
            Self::ReadField => abi_generated::HOST_READ_FIELD,
            Self::ReadNormalizedHttp => abi_generated::HOST_READ_NORMALIZED_HTTP,
            Self::ReadTrustedSource => abi_generated::HOST_READ_TRUSTED_SOURCE,
            Self::DatasetQuery => abi_generated::HOST_DATASET_QUERY,
            Self::DatasetResolve => abi_generated::HOST_DATASET_RESOLVE,
            Self::ReadBodyWindow => abi_generated::HOST_READ_BODY_WINDOW,
            Self::StateGet => abi_generated::HOST_STATE_GET,
            Self::StatePut => abi_generated::HOST_STATE_PUT,
            Self::EmitEvent => abi_generated::HOST_EMIT_EVENT,
            Self::AddMetric => abi_generated::HOST_ADD_METRIC,
            Self::MonotonicNow => abi_generated::HOST_MONOTONIC_NOW,
            Self::StateCas => abi_generated::HOST_STATE_CAS,
        }
    }

    const fn permits_response_growth_retry(self) -> bool {
        matches!(
            self,
            Self::ReadField
                | Self::ReadNormalizedHttp
                | Self::ReadTrustedSource
                | Self::DatasetQuery
                | Self::DatasetResolve
                | Self::ReadBodyWindow
                | Self::StateGet
                | Self::MonotonicNow
        )
    }
}

/// Injectable transport for the canonical four-pointer Host-call convention.
pub trait HostTransport {
    fn call(&mut self, import: HostImport, request: &[u8], response: &mut [u8]) -> u64;
}

#[cfg(target_arch = "wasm32")]
#[derive(Clone, Copy, Debug, Default, Eq, PartialEq)]
pub struct WasmHost;

#[cfg(target_arch = "wasm32")]
impl HostTransport for WasmHost {
    #[inline(always)]
    fn call(&mut self, import: HostImport, request: &[u8], response: &mut [u8]) -> u64 {
        let args = (
            request.as_ptr() as u32,
            request.len() as u32,
            response.as_mut_ptr() as u32,
            response.len() as u32,
        );
        // Optional capabilities must disappear when no typed caller uses them.
        // The six original ABI imports remain mandatory even when unused.
        unsafe {
            match import {
                HostImport::ReadNormalizedHttp => {
                    abi_generated::nre_host_read_normalized_http(args.0, args.1, args.2, args.3)
                }
                HostImport::ReadTrustedSource => {
                    abi_generated::nre_host_read_trusted_source(args.0, args.1, args.2, args.3)
                }
                HostImport::DatasetQuery => {
                    abi_generated::nre_host_dataset_query(args.0, args.1, args.2, args.3)
                }
                HostImport::DatasetResolve => {
                    abi_generated::nre_host_dataset_resolve(args.0, args.1, args.2, args.3)
                }
                HostImport::MonotonicNow => {
                    abi_generated::nre_host_monotonic_now(args.0, args.1, args.2, args.3)
                }
                HostImport::StateCas => {
                    abi_generated::nre_host_state_cas(args.0, args.1, args.2, args.3)
                }
                _ => call_required_host(import, request, response),
            }
        }
    }
}

#[cfg(target_arch = "wasm32")]
#[inline(never)]
fn call_required_host(import: HostImport, request: &[u8], response: &mut [u8]) -> u64 {
    let request_ptr = request.as_ptr() as u32;
    let request_len = request.len() as u32;
    let response_ptr = response.as_mut_ptr() as u32;
    let response_capacity = response.len() as u32;
    // SAFETY: the canonical Host ABI reads only the request range and writes
    // at most response_capacity bytes to the caller-owned response range.
    unsafe {
        match import {
            HostImport::ReadField => abi_generated::nre_host_read_field(
                request_ptr,
                request_len,
                response_ptr,
                response_capacity,
            ),
            HostImport::ReadBodyWindow => abi_generated::nre_host_read_body_window(
                request_ptr,
                request_len,
                response_ptr,
                response_capacity,
            ),
            HostImport::StateGet => abi_generated::nre_host_state_get(
                request_ptr,
                request_len,
                response_ptr,
                response_capacity,
            ),
            HostImport::StatePut => abi_generated::nre_host_state_put(
                request_ptr,
                request_len,
                response_ptr,
                response_capacity,
            ),
            HostImport::EmitEvent => abi_generated::nre_host_emit_event(
                request_ptr,
                request_len,
                response_ptr,
                response_capacity,
            ),
            HostImport::AddMetric => abi_generated::nre_host_add_metric(
                request_ptr,
                request_len,
                response_ptr,
                response_capacity,
            ),
            _ => crate::pack_host_result(AbiStatus::PermissionDenied, 0),
        }
    }
}

#[derive(Clone, Copy, Debug, Eq, PartialEq)]
pub struct HostLimits {
    pub max_calls: u16,
    pub initial_response_bytes: usize,
    pub response_wire: WireLimits,
}

impl HostLimits {
    /// All-zero inert limits for `.bss` static initialization of [`HostClient`].
    /// Any Host call attempted before [`HostClient::reset_limits`] fails closed
    /// with [`ReasonCode::HostCallBudgetExceeded`].
    pub const ZERO: Self = Self {
        max_calls: 0,
        initial_response_bytes: 0,
        response_wire: WireLimits::new(0, 0),
    };

    pub const fn new(max_calls: u16, initial_response_bytes: usize) -> Self {
        Self {
            max_calls,
            initial_response_bytes,
            response_wire: WireLimits::POLICY_OUTPUT,
        }
    }
}

/// Host-call facade with compile-time fixed request and response buffers.
pub struct HostClient<H, const REQUEST_BYTES: usize, const RESPONSE_BYTES: usize> {
    transport: H,
    request: [u8; REQUEST_BYTES],
    response: [u8; RESPONSE_BYTES],
    limits: HostLimits,
    calls: u16,
}

impl<H, const REQUEST_BYTES: usize, const RESPONSE_BYTES: usize>
    HostClient<H, REQUEST_BYTES, RESPONSE_BYTES>
{
    /// Construct an all-zero `HostClient` suitable for `static` `.bss` storage
    /// in WASM guests (0 bytes in the `.wasm` data section and zero per-request
    /// stack buffer clearing).
    ///
    /// The returned client starts with [`HostLimits::ZERO`] and fails closed on
    /// every Host call until [`Self::reset_limits`] configures valid per-request
    /// limits.
    pub const fn new_zeroed(transport: H) -> Self {
        Self {
            transport,
            request: [0; REQUEST_BYTES],
            response: [0; RESPONSE_BYTES],
            limits: HostLimits::ZERO,
            calls: 0,
        }
    }

    pub const fn calls_used(&self) -> u16 {
        self.calls
    }

    pub const fn limits(&self) -> HostLimits {
        self.limits
    }

    pub const fn transport(&self) -> &H {
        &self.transport
    }

    pub fn transport_mut(&mut self) -> &mut H {
        &mut self.transport
    }

    pub fn replace_transport(&mut self, transport: H) -> H {
        core::mem::replace(&mut self.transport, transport)
    }

    pub fn into_transport(self) -> H {
        self.transport
    }

    /// Reconfigure per-request Host limits and reset the call counter without
    /// clearing the underlying request/response buffers.
    ///
    /// If `limits` or buffer capacities are invalid, the client fails closed
    /// with [`HostLimits::ZERO`] and returns [`ReasonCode::InvalidResourceBudget`].
    #[inline]
    pub fn reset_limits(&mut self, limits: HostLimits) -> Result<(), GuestError> {
        self.calls = 0;
        if let Err(error) = validate_host_limits::<REQUEST_BYTES, RESPONSE_BYTES>(limits) {
            self.limits = HostLimits::ZERO;
            return Err(error);
        }
        self.limits = limits;
        Ok(())
    }
}

impl<H, const REQUEST_BYTES: usize, const RESPONSE_BYTES: usize>
    HostClient<H, REQUEST_BYTES, RESPONSE_BYTES>
where
    H: HostTransport,
{
    pub fn new(transport: H, limits: HostLimits) -> Result<Self, GuestError> {
        validate_host_limits::<REQUEST_BYTES, RESPONSE_BYTES>(limits)?;
        Ok(Self {
            transport,
            request: [0; REQUEST_BYTES],
            response: [0; RESPONSE_BYTES],
            limits,
            calls: 0,
        })
    }

    pub fn read_field(&mut self, name: &str) -> Result<BytesResponse<'_>, GuestError> {
        let length = encode_one_string(&mut self.request, field::read_field_request::NAME, name)?;
        let response_length = self.invoke(HostImport::ReadField, length)?;
        let response = self
            .response
            .get(..response_length)
            .ok_or_else(response_exhausted)?;
        BytesResponse::decode(response, self.limits.response_wire)
    }

    pub fn read_normalized_http(&mut self) -> Result<NormalizedHttpResponse<'_>, GuestError> {
        let response_length = self.invoke(HostImport::ReadNormalizedHttp, 0)?;
        let response = self
            .response
            .get(..response_length)
            .ok_or_else(response_exhausted)?;
        NormalizedHttpResponse::decode(response, self.limits.response_wire)
    }

    pub fn read_trusted_source(&mut self) -> Result<PolicyTrustedSourceResponse<'_>, GuestError> {
        let response_length = self.invoke(HostImport::ReadTrustedSource, 0)?;
        let response = self
            .response
            .get(..response_length)
            .ok_or_else(response_exhausted)?;
        PolicyTrustedSourceResponse::decode(response, self.limits.response_wire)
    }

    pub fn dataset_resolve(
        &mut self,
        request: DatasetResolveRequest<'_>,
    ) -> Result<DatasetResolveResponse<'_>, GuestError> {
        let request_length = request.encode(&mut self.request)?;
        let response_length = self.invoke(HostImport::DatasetResolve, request_length)?;
        let response = self
            .response
            .get(..response_length)
            .ok_or_else(response_exhausted)?;
        let decoded = DatasetResolveResponse::decode(response, self.limits.response_wire)?;
        if decoded
            .reference
            .is_some_and(|reference| reference.source_id != request.source_id)
        {
            return Err(GuestError::new(
                AbiStatus::InvalidArgument,
                ReasonCode::InvalidWire,
            ));
        }
        Ok(decoded)
    }

    pub fn dataset_query(
        &mut self,
        request: DatasetQueryRequest<'_>,
    ) -> Result<DatasetQueryResponse<'_>, GuestError> {
        let request_length = request.encode(&mut self.request)?;
        let response_length = self.invoke(HostImport::DatasetQuery, request_length)?;
        let response = self
            .response
            .get(..response_length)
            .ok_or_else(response_exhausted)?;
        DatasetQueryResponse::decode_for_request(response, self.limits.response_wire, request)
    }

    pub fn read_body_window(
        &mut self,
        offset: u32,
        length: u32,
    ) -> Result<BytesResponse<'_>, GuestError> {
        let mut writer = FrameWriter::new(&mut self.request);
        writer.write_varint_field(field::read_body_window_request::OFFSET, offset as u64)?;
        writer.write_varint_field(field::read_body_window_request::LENGTH, length as u64)?;
        let request_length = writer.len();
        let response_length = self.invoke(HostImport::ReadBodyWindow, request_length)?;
        let response = self
            .response
            .get(..response_length)
            .ok_or_else(response_exhausted)?;
        BytesResponse::decode(response, self.limits.response_wire)
    }

    pub fn state_get(&mut self, key: &str) -> Result<BytesResponse<'_>, GuestError> {
        let length = encode_one_string(&mut self.request, field::state_get_request::KEY, key)?;
        let response_length = self.invoke(HostImport::StateGet, length)?;
        let response = self
            .response
            .get(..response_length)
            .ok_or_else(response_exhausted)?;
        BytesResponse::decode(response, self.limits.response_wire)
    }

    pub fn state_put(&mut self, key: &str, value: &[u8]) -> Result<(), GuestError> {
        let mut writer = FrameWriter::new(&mut self.request);
        writer.write_string_field(field::state_put_request::KEY, key)?;
        writer.write_bytes_field(field::state_put_request::VALUE, value)?;
        let request_length = writer.len();
        self.invoke_empty(HostImport::StatePut, request_length)
    }

    pub fn monotonic_now(&mut self) -> Result<u64, GuestError> {
        let response_length = self.invoke(HostImport::MonotonicNow, 0)?;
        let response = self
            .response
            .get(..response_length)
            .ok_or_else(response_exhausted)?;
        Ok(MonotonicNowResponse::decode(response, self.limits.response_wire)?.nanoseconds)
    }

    pub fn state_cas(
        &mut self,
        request: StateCompareAndSwapRequest<'_>,
    ) -> Result<StateCompareAndSwapResponse<'_>, GuestError> {
        let request_length = request.encode(&mut self.request)?;
        let response_length = self.invoke(HostImport::StateCas, request_length)?;
        let response = self
            .response
            .get(..response_length)
            .ok_or_else(response_exhausted)?;
        StateCompareAndSwapResponse::decode(response, self.limits.response_wire)
    }

    pub fn emit_event(
        &mut self,
        code: SecurityEventCode,
        action: SecurityEventAction,
    ) -> Result<(), GuestError> {
        let mut writer = FrameWriter::new(&mut self.request);
        writer.write_varint_field(field::emit_event_request::CODE, code as u64)?;
        writer.write_varint_field(field::emit_event_request::ACTION, action as u64)?;
        let request_length = writer.len();
        self.invoke_empty(HostImport::EmitEvent, request_length)
    }

    pub fn emit_policy_event(&mut self, event: PolicySecurityEvent) -> Result<(), GuestError> {
        let request_length = event.encode(&mut self.request)?;
        self.invoke_empty(HostImport::EmitEvent, request_length)
    }

    pub fn add_metric(&mut self, name: &str, delta: i64) -> Result<(), GuestError> {
        let mut writer = FrameWriter::new(&mut self.request);
        writer.write_string_field(field::add_metric_request::NAME, name)?;
        writer.write_sint64_field(field::add_metric_request::DELTA, delta)?;
        let request_length = writer.len();
        self.invoke_empty(HostImport::AddMetric, request_length)
    }

    #[inline(always)]
    fn invoke_empty(
        &mut self,
        import: HostImport,
        request_length: usize,
    ) -> Result<(), GuestError> {
        let response_length = self.invoke(import, request_length)?;
        if response_length != 0 {
            return Err(GuestError::new(
                AbiStatus::InvalidArgument,
                ReasonCode::InvalidWire,
            ));
        }
        Ok(())
    }

    // Keep the import constant through the transport boundary. Outlining this
    // dispatch retains unused WASM imports and requests capabilities that the
    // guest neither uses nor declares in its signed manifest.
    #[inline(always)]
    fn invoke(&mut self, import: HostImport, request_length: usize) -> Result<usize, GuestError> {
        let first_capacity = self.limits.initial_response_bytes;
        let (mut status, mut length) = self.call_once(import, request_length, first_capacity)?;
        if import.permits_response_growth_retry()
            && status == AbiStatus::ResourceExhausted
            && length as usize > first_capacity
        {
            let required = length as usize;
            if required > RESPONSE_BYTES || required > self.limits.response_wire.max_frame_bytes {
                return Err(GuestError::new(
                    AbiStatus::ResourceExhausted,
                    ReasonCode::HostResponseBudgetExceeded,
                ));
            }
            (status, length) = self.call_once(import, request_length, required)?;
        }
        if status != AbiStatus::Ok {
            return Err(host_status_error(status));
        }
        let written = length as usize;
        if written > RESPONSE_BYTES {
            return Err(GuestError::new(
                AbiStatus::ResourceExhausted,
                ReasonCode::HostResponseBudgetExceeded,
            ));
        }
        Ok(written)
    }

    #[inline(always)]
    fn call_once(
        &mut self,
        import: HostImport,
        request_length: usize,
        response_capacity: usize,
    ) -> Result<(AbiStatus, u32), GuestError> {
        if self.calls >= self.limits.max_calls {
            return Err(GuestError::new(
                AbiStatus::ResourceExhausted,
                ReasonCode::HostCallBudgetExceeded,
            ));
        }
        self.calls += 1;
        let request = self
            .request
            .get(..request_length)
            .ok_or_else(response_exhausted)?;
        let response = self
            .response
            .get_mut(..response_capacity)
            .ok_or_else(response_exhausted)?;
        let packed = self.transport.call(import, request, response);
        let (status, length) = unpack_host_result(packed)?;
        if status == AbiStatus::Ok && length as usize > response_capacity {
            return Err(GuestError::new(
                AbiStatus::ResourceExhausted,
                ReasonCode::HostResponseBudgetExceeded,
            ));
        }
        Ok((status, length))
    }
}

#[inline]
const fn validate_host_limits<const REQUEST_BYTES: usize, const RESPONSE_BYTES: usize>(
    limits: HostLimits,
) -> Result<(), GuestError> {
    if REQUEST_BYTES == 0
        || RESPONSE_BYTES == 0
        || REQUEST_BYTES > abi_generated::MAX_INPUT_FRAME_BYTES
        || RESPONSE_BYTES > abi_generated::MAX_OUTPUT_FRAME_BYTES
        || limits.max_calls == 0
        || limits.initial_response_bytes == 0
        || limits.initial_response_bytes > RESPONSE_BYTES
        || RESPONSE_BYTES > limits.response_wire.max_frame_bytes
    {
        return Err(GuestError::new(
            AbiStatus::InvalidArgument,
            ReasonCode::InvalidResourceBudget,
        ));
    }
    Ok(())
}

fn encode_one_string(buffer: &mut [u8], field: u32, value: &str) -> Result<usize, GuestError> {
    let mut writer = FrameWriter::new(buffer);
    writer.write_string_field(field, value)?;
    Ok(writer.len())
}

const fn host_status_error(status: AbiStatus) -> GuestError {
    let reason = match status {
        AbiStatus::Ok => ReasonCode::HostInternal,
        AbiStatus::InvalidArgument => ReasonCode::HostInvalidArgument,
        AbiStatus::PermissionDenied => ReasonCode::HostPermissionDenied,
        AbiStatus::ResourceExhausted => ReasonCode::HostResourceExhausted,
        AbiStatus::DeadlineExceeded => ReasonCode::HostDeadlineExceeded,
        AbiStatus::Unavailable => ReasonCode::HostUnavailable,
        AbiStatus::IncompatibleAbi => ReasonCode::HostIncompatibleAbi,
        AbiStatus::Internal => ReasonCode::HostInternal,
    };
    GuestError::new(status, reason)
}

const fn response_exhausted() -> GuestError {
    GuestError::new(
        AbiStatus::ResourceExhausted,
        ReasonCode::HostResponseBudgetExceeded,
    )
}
