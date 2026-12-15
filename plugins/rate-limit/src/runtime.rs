use nre_policy_guest::{
    AbiStatus, EvaluateRequest, GuestError, HostClient, HostLimits, HostTransport, InitRequest,
    NormalizedHttpResponse, PolicyAction, RuntimeErrorCode, StateCompareAndSwapRequest, WireLimits,
};

use crate::{BucketSpec, DecisionReason, GcraState, RateLimitConfig};

const HOST_CALL_LIMIT: u16 = 24;
const CAS_MAX_ATTEMPTS: usize = 4;
const MAX_KEY_BYTES: usize = 96;
const MIN_BUCKET_TTL_MS: u64 = 1_000;
const MAX_BUCKET_TTL_MS: u64 = 86_400_000;

#[cfg(target_arch = "wasm32")]
pub(crate) const fn init_lifecycle_status(initialized: bool) -> AbiStatus {
    if initialized {
        AbiStatus::InvalidArgument
    } else {
        AbiStatus::Ok
    }
}

#[cfg(target_arch = "wasm32")]
pub(crate) const fn reset_lifecycle_status(input_active: bool, output_active: bool) -> AbiStatus {
    if input_active || output_active {
        AbiStatus::InvalidArgument
    } else {
        AbiStatus::Ok
    }
}

#[cfg(target_arch = "wasm32")]
pub(crate) const fn valid_input_allocation(size: u32, maximum: usize) -> bool {
    size != 0 && size as usize <= maximum
}

#[derive(Clone, Copy, Debug, Eq, PartialEq)]
pub struct RuntimeEvaluation {
    pub action: PolicyAction,
    pub reason: DecisionReason,
    pub retry_after_ns: u64,
}

#[derive(Clone, Copy, Debug, Eq, PartialEq)]
pub struct RuntimeEvalError {
    pub code: RuntimeErrorCode,
    pub message: &'static str,
}

#[derive(Clone, Copy, Debug, Eq, PartialEq)]
pub struct RateLimitRuntime {
    pub config: RateLimitConfig,
    has_trusted_source_grant: bool,
    has_state_read_grant: bool,
    last_now: Option<u64>,
}

impl RateLimitRuntime {
    pub fn initialize(request: InitRequest<'_>) -> Result<Self, AbiStatus> {
        let has_clock = request
            .granted_scopes
            .contains("policy.monotonic-clock")
            .map_err(|_| AbiStatus::InvalidArgument)?;
        let has_cas = request
            .granted_scopes
            .contains("policy.atomic-state")
            .map_err(|_| AbiStatus::InvalidArgument)?;
        if !has_clock || !has_cas {
            return Err(AbiStatus::PermissionDenied);
        }
        let has_trusted_source_grant = request
            .granted_scopes
            .contains("policy.trusted-source")
            .map_err(|_| AbiStatus::InvalidArgument)?;
        let has_state_read_grant = request
            .granted_scopes
            .contains("policy.read")
            .map_err(|_| AbiStatus::InvalidArgument)?;
        let config =
            RateLimitConfig::parse(request.config).map_err(|_| AbiStatus::InvalidArgument)?;
        Ok(Self {
            config,
            has_trusted_source_grant,
            has_state_read_grant,
            last_now: None,
        })
    }

    pub fn evaluate<H: HostTransport>(
        &mut self,
        request: EvaluateRequest<'_>,
        transport: H,
    ) -> Result<RuntimeEvaluation, RuntimeEvalError> {
        let is_http = match request.extension_point {
            "http.request" => true,
            "l4.accept" => false,
            _ => {
                return Err(RuntimeEvalError {
                    code: RuntimeErrorCode::InvalidArgument,
                    message: "unsupported-extension-point",
                });
            }
        };
        if !self.config.enabled {
            return Ok(RuntimeEvaluation {
                action: PolicyAction::Allow,
                reason: DecisionReason::Allowed,
                retry_after_ns: 0,
            });
        }

        let mut host =
            HostClient::<_, 256, 512>::new(transport, HostLimits::new(HOST_CALL_LIMIT, 256))
                .map_err(map_guest_error)?;

        let now_ns = host.monotonic_now().map_err(map_guest_error)?;
        if self.last_now.is_some_and(|last| now_ns < last) {
            return Ok(RuntimeEvaluation {
                action: PolicyAction::Deny,
                reason: DecisionReason::ClockRegressed,
                retry_after_ns: 0,
            });
        }
        self.last_now = Some(now_ns);

        let (entry_hash, source_hash) = self.resolve_identity(is_http, request, &mut host)?;

        let mut source_key = KeyBuffer::new();
        source_key.push_str(if is_http { "rl:h:s:" } else { "rl:l:s:" });
        source_key.push_u64_hex(entry_hash);
        source_key.push_byte(b':');
        source_key.push_u64_hex(source_hash);

        let source_spec = if is_http {
            self.config.http.source
        } else {
            self.config.l4.source
        };

        if is_http && self.config.http.global.enabled {
            let mut global_key = KeyBuffer::new();
            global_key.push_str("rl:h:g:");
            global_key.push_u64_hex(entry_hash);
            let global_spec = self.config.http.global.spec;

            // When policy.read is granted, preview both buckets before committing
            // either so an already-exhausted global or source bucket does not
            // waste capacity in the sibling bucket.
            if self.has_state_read_grant {
                if let Ok(source_state) = read_bucket_state(&mut host, source_key.as_str()) {
                    let preview = source_state
                        .preview(now_ns, source_spec)
                        .map_err(|_| invalid_config_error())?;
                    if !preview.allowed {
                        return Ok(RuntimeEvaluation {
                            action: PolicyAction::Deny,
                            reason: DecisionReason::SourceLimited,
                            retry_after_ns: preview.retry_after_ns,
                        });
                    }
                }
                if let Ok(global_state) = read_bucket_state(&mut host, global_key.as_str()) {
                    let preview = global_state
                        .preview(now_ns, global_spec)
                        .map_err(|_| invalid_config_error())?;
                    if !preview.allowed {
                        return Ok(RuntimeEvaluation {
                            action: PolicyAction::Deny,
                            reason: DecisionReason::RuleGlobalLimited,
                            retry_after_ns: preview.retry_after_ns,
                        });
                    }
                }
            }

            let global_result = commit_bucket_cas(
                &mut host,
                global_key.as_str(),
                now_ns,
                global_spec,
                DecisionReason::RuleGlobalLimited,
            )?;
            if global_result.action == PolicyAction::Deny {
                return Ok(global_result);
            }
            return commit_bucket_cas(
                &mut host,
                source_key.as_str(),
                now_ns,
                source_spec,
                DecisionReason::SourceLimited,
            );
        }

        commit_bucket_cas(
            &mut host,
            source_key.as_str(),
            now_ns,
            source_spec,
            DecisionReason::SourceLimited,
        )
    }

    fn resolve_identity<H: HostTransport>(
        &self,
        is_http: bool,
        request: EvaluateRequest<'_>,
        host: &mut HostClient<H, 256, 512>,
    ) -> Result<(u64, u64), RuntimeEvalError> {
        if self.has_trusted_source_grant {
            let response = host.read_trusted_source().map_err(map_guest_error)?;
            if let Some(source) = response.source {
                return Ok((
                    fnv1a_64(source.entry_id.as_bytes()),
                    fnv1a_64(source.source_address),
                ));
            }
            if let Some(err) = response.error {
                return Err(RuntimeEvalError {
                    code: err.code,
                    message: "source-unauthenticated",
                });
            }
        }
        if is_http && !request.normalized_http.is_empty() {
            let normalized =
                NormalizedHttpResponse::decode(request.normalized_http, WireLimits::POLICY_INPUT)
                    .map_err(map_guest_error)?;
            if normalized.trusted_source_authenticated && !normalized.trusted_source.is_empty() {
                return Ok((fnv1a_64(b"default"), fnv1a_64(normalized.trusted_source)));
            }
        }
        Err(RuntimeEvalError {
            code: RuntimeErrorCode::PermissionDenied,
            message: "source-unauthenticated",
        })
    }
}

fn read_bucket_state<H: HostTransport>(
    host: &mut HostClient<H, 256, 512>,
    key: &str,
) -> Result<GcraState, GuestError> {
    let existing = host.state_get(key)?;
    if !existing.found || existing.value.is_empty() {
        return Ok(GcraState::new());
    }
    Ok(decode_gcra_state(existing.value).unwrap_or_else(GcraState::new))
}

fn commit_bucket_cas<H: HostTransport>(
    host: &mut HostClient<H, 256, 512>,
    key: &str,
    now_ns: u64,
    spec: BucketSpec,
    limited_reason: DecisionReason,
) -> Result<RuntimeEvaluation, RuntimeEvalError> {
    let ttl_ms = bucket_ttl_ms(spec);
    let mut expected_present = false;
    let mut expected_value = [0_u8; 8];
    let mut expected_len = 0_usize;
    let mut current_state = GcraState::new();

    for _attempt in 0..CAS_MAX_ATTEMPTS {
        let preview = current_state
            .preview(now_ns, spec)
            .map_err(|_| invalid_config_error())?;
        if !preview.allowed {
            return Ok(RuntimeEvaluation {
                action: PolicyAction::Deny,
                reason: limited_reason,
                retry_after_ns: preview.retry_after_ns,
            });
        }
        let next_bytes = preview.next_theoretical_arrival_ns.to_be_bytes();
        let expected_slice = expected_value.get(..expected_len).unwrap_or(&[]);
        let response = match host.state_cas(StateCompareAndSwapRequest {
            key,
            expected_present,
            expected_value: expected_slice,
            new_value: &next_bytes,
            ttl_ms,
        }) {
            Ok(response) => response,
            Err(err) if err.status == AbiStatus::ResourceExhausted => {
                return Ok(RuntimeEvaluation {
                    action: PolicyAction::Deny,
                    reason: DecisionReason::StateCapacityExhausted,
                    retry_after_ns: 0,
                });
            }
            Err(err) => return Err(map_guest_error(err)),
        };

        if response.swapped {
            return Ok(RuntimeEvaluation {
                action: PolicyAction::Allow,
                reason: DecisionReason::Allowed,
                retry_after_ns: 0,
            });
        }

        if response.current_present {
            let Some((raw_bytes, observed)) = decode_gcra_state_with_bytes(response.current_value)
            else {
                return Err(RuntimeEvalError {
                    code: RuntimeErrorCode::Internal,
                    message: "corrupt-rate-state",
                });
            };
            expected_present = true;
            expected_value = raw_bytes;
            expected_len = 8;
            current_state = observed;
        } else {
            expected_present = false;
            expected_len = 0;
            current_state = GcraState::new();
        }
    }

    Ok(RuntimeEvaluation {
        action: PolicyAction::Deny,
        reason: limited_reason,
        retry_after_ns: spec.emission_interval_ns,
    })
}

fn decode_gcra_state(raw: &[u8]) -> Option<GcraState> {
    decode_gcra_state_with_bytes(raw).map(|(_, state)| state)
}

fn decode_gcra_state_with_bytes(raw: &[u8]) -> Option<([u8; 8], GcraState)> {
    let bytes: [u8; 8] = raw.try_into().ok()?;
    Some((
        bytes,
        GcraState::from_theoretical_arrival_ns(u64::from_be_bytes(bytes)),
    ))
}

fn bucket_ttl_ms(spec: BucketSpec) -> u64 {
    let window_ns = spec
        .emission_interval_ns
        .saturating_mul(spec.burst.max(1) as u64);
    let ms = (window_ns / 1_000_000).saturating_mul(2);
    ms.max(MIN_BUCKET_TTL_MS).min(MAX_BUCKET_TTL_MS)
}

fn fnv1a_64(bytes: &[u8]) -> u64 {
    let mut hash: u64 = 0xcbf2_9ce4_8422_2325;
    for &byte in bytes {
        hash ^= byte as u64;
        hash = hash.wrapping_mul(0x0100_0000_01b3);
    }
    hash
}

struct KeyBuffer {
    bytes: [u8; MAX_KEY_BYTES],
    len: usize,
}

impl KeyBuffer {
    const fn new() -> Self {
        Self {
            bytes: [0; MAX_KEY_BYTES],
            len: 0,
        }
    }

    fn push_byte(&mut self, byte: u8) {
        if let Some(slot) = self.bytes.get_mut(self.len) {
            *slot = byte;
            self.len += 1;
        }
    }

    fn push_str(&mut self, text: &str) {
        for &byte in text.as_bytes() {
            self.push_byte(byte);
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

    fn as_str(&self) -> &str {
        core::str::from_utf8(self.bytes.get(..self.len).unwrap_or(&[])).unwrap_or("")
    }
}

const fn invalid_config_error() -> RuntimeEvalError {
    RuntimeEvalError {
        code: RuntimeErrorCode::InvalidArgument,
        message: "invalid-rate-limit-config",
    }
}

const fn map_guest_error(error: GuestError) -> RuntimeEvalError {
    let code = match error.status {
        AbiStatus::InvalidArgument => RuntimeErrorCode::InvalidArgument,
        AbiStatus::PermissionDenied => RuntimeErrorCode::PermissionDenied,
        AbiStatus::ResourceExhausted => RuntimeErrorCode::ResourceExhausted,
        AbiStatus::DeadlineExceeded => RuntimeErrorCode::DeadlineExceeded,
        AbiStatus::Unavailable => RuntimeErrorCode::Unavailable,
        AbiStatus::IncompatibleAbi => RuntimeErrorCode::IncompatibleAbi,
        AbiStatus::Internal | AbiStatus::Ok => RuntimeErrorCode::Internal,
    };
    RuntimeEvalError {
        code,
        message: "rate-limit-host-error",
    }
}
