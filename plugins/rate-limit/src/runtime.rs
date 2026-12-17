use nre_policy_guest::{
    AbiStatus, EvaluateRequest, GuestError, HostClient, HostLimits, HostTransport, InitRequest,
    NormalizedHttpResponse, PolicyAction, RuntimeErrorCode, StateCompareAndSwapRequest, WireLimits,
};

use crate::{BucketSpec, DecisionReason, GcraState, RateLimitConfig};

pub(crate) const HOST_REQUEST_BYTES: usize = 256;
pub(crate) const HOST_RESPONSE_BYTES: usize = 512;

const HOST_CALL_LIMIT: u16 = 24;
const CAS_MAX_ATTEMPTS: usize = 4;
const MAX_KEY_BYTES: usize = 96;
const MIN_BUCKET_TTL_MS: u64 = 1_000;
const MAX_BUCKET_TTL_MS: u64 = 86_400_000;
const HINT_SLOTS: usize = 16;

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
struct PreparedBucket {
    emission_interval_ns: u64,
    tolerance_ns: u64,
    ttl_ms: u64,
}

impl PreparedBucket {
    const fn from_spec(spec: BucketSpec) -> Self {
        Self {
            emission_interval_ns: spec.emission_interval_ns,
            tolerance_ns: spec.validated_tolerance_ns(),
            ttl_ms: bucket_ttl_ms(spec),
        }
    }
}

#[derive(Clone, Copy, Debug, Eq, PartialEq)]
struct ObservedBucket {
    present: bool,
    raw: [u8; 8],
    state: GcraState,
}

impl ObservedBucket {
    const EMPTY: Self = Self {
        present: false,
        raw: [0; 8],
        state: GcraState::new(),
    };
}

#[derive(Clone, Copy, Debug, Eq, PartialEq)]
struct BucketHint {
    tag: u8,
    entry_hash: u64,
    source_hash: u64,
    raw: [u8; 8],
    state: GcraState,
}

impl BucketHint {
    const EMPTY: Self = Self {
        tag: 0,
        entry_hash: 0,
        source_hash: 0,
        raw: [0; 8],
        state: GcraState::new(),
    };
}

#[derive(Clone, Copy, Debug, Eq, PartialEq)]
pub struct RateLimitRuntime {
    pub config: RateLimitConfig,
    has_trusted_source_grant: bool,
    has_state_read_grant: bool,
    last_now: Option<u64>,
    http_source: PreparedBucket,
    http_global: PreparedBucket,
    l4_source: PreparedBucket,
    hints: [BucketHint; HINT_SLOTS],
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
            http_source: PreparedBucket::from_spec(config.http.source),
            http_global: PreparedBucket::from_spec(config.http.global.spec),
            l4_source: PreparedBucket::from_spec(config.l4.source),
            config,
            has_trusted_source_grant,
            has_state_read_grant,
            last_now: None,
            hints: [BucketHint::EMPTY; HINT_SLOTS],
        })
    }

    pub fn evaluate<H: HostTransport>(
        &mut self,
        request: EvaluateRequest<'_>,
        transport: H,
    ) -> Result<RuntimeEvaluation, RuntimeEvalError> {
        let mut host =
            HostClient::<_, HOST_REQUEST_BYTES, HOST_RESPONSE_BYTES>::new_zeroed(transport);
        self.evaluate_with_client(request, &mut host)
    }

    pub fn evaluate_with_client<H: HostTransport>(
        &mut self,
        request: EvaluateRequest<'_>,
        host: &mut HostClient<H, HOST_REQUEST_BYTES, HOST_RESPONSE_BYTES>,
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

        host.reset_limits(HostLimits::new(HOST_CALL_LIMIT, HOST_REQUEST_BYTES))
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

        let (entry_hash, source_hash) = self.resolve_identity(is_http, request, host)?;

        let mut source_key = KeyBuffer::new();
        source_key.push_ascii_str(if is_http { "rl:h:s:" } else { "rl:l:s:" });
        source_key.push_u64_hex(entry_hash);
        source_key.push_ascii_byte(b':');
        source_key.push_u64_hex(source_hash);

        if is_http && self.config.http.global.enabled {
            let mut global_key = KeyBuffer::new();
            global_key.push_ascii_str("rl:h:g:");
            global_key.push_u64_hex(entry_hash);

            let mut source_initial = ObservedBucket::EMPTY;
            let mut global_initial = ObservedBucket::EMPTY;

            // When policy.read is granted, preview both buckets before committing
            // either so an already-exhausted global or source bucket does not
            // waste capacity in the sibling bucket, and preserve the exact observed
            // bytes as CAS expected_value to avoid wasted Attempt-0 CAS failures.
            if self.has_state_read_grant {
                if let Ok(observed) = read_bucket_state(host, source_key.as_str()) {
                    let preview = observed
                        .state
                        .preview_validated(
                            now_ns,
                            self.http_source.emission_interval_ns,
                            self.http_source.tolerance_ns,
                        )
                        .map_err(|_| invalid_config_error())?;
                    if !preview.allowed {
                        return Ok(RuntimeEvaluation {
                            action: PolicyAction::Deny,
                            reason: DecisionReason::SourceLimited,
                            retry_after_ns: preview.retry_after_ns,
                        });
                    }
                    source_initial = observed;
                }
                if let Ok(observed) = read_bucket_state(host, global_key.as_str()) {
                    let preview = observed
                        .state
                        .preview_validated(
                            now_ns,
                            self.http_global.emission_interval_ns,
                            self.http_global.tolerance_ns,
                        )
                        .map_err(|_| invalid_config_error())?;
                    if !preview.allowed {
                        return Ok(RuntimeEvaluation {
                            action: PolicyAction::Deny,
                            reason: DecisionReason::RuleGlobalLimited,
                            retry_after_ns: preview.retry_after_ns,
                        });
                    }
                    global_initial = observed;
                }
            }

            let (global_result, _) = commit_bucket_cas(
                host,
                global_key.as_str(),
                now_ns,
                self.http_global,
                global_initial,
                DecisionReason::RuleGlobalLimited,
            )?;
            if global_result.action == PolicyAction::Deny {
                return Ok(global_result);
            }
            let (source_result, _) = commit_bucket_cas(
                host,
                source_key.as_str(),
                now_ns,
                self.http_source,
                source_initial,
                DecisionReason::SourceLimited,
            )?;
            return Ok(source_result);
        }

        let bucket = if is_http {
            self.http_source
        } else {
            self.l4_source
        };
        let hint_tag = if is_http { 1_u8 } else { 2_u8 };

        // Optimistic CAS hint: only used to seed expected_value when the hint
        // predicts Allow (the Host CAS still validates atomically against the
        // authoritative value). Denials never rely on an unverified hint.
        let initial = if let Some(hint) = self.lookup_hint(hint_tag, entry_hash, source_hash)
            && let Ok(preview) = hint.state.preview_validated(
                now_ns,
                bucket.emission_interval_ns,
                bucket.tolerance_ns,
            )
            && preview.allowed
        {
            hint
        } else if self.has_state_read_grant
            && let Ok(observed) = read_bucket_state(host, source_key.as_str())
        {
            self.store_hint(hint_tag, entry_hash, source_hash, observed);
            let preview = observed
                .state
                .preview_validated(now_ns, bucket.emission_interval_ns, bucket.tolerance_ns)
                .map_err(|_| invalid_config_error())?;
            if !preview.allowed {
                return Ok(RuntimeEvaluation {
                    action: PolicyAction::Deny,
                    reason: DecisionReason::SourceLimited,
                    retry_after_ns: preview.retry_after_ns,
                });
            }
            observed
        } else {
            ObservedBucket::EMPTY
        };

        let (result, observed) = commit_bucket_cas(
            host,
            source_key.as_str(),
            now_ns,
            bucket,
            initial,
            DecisionReason::SourceLimited,
        )?;
        self.store_hint(hint_tag, entry_hash, source_hash, observed);
        Ok(result)
    }

    #[inline]
    fn hint_index(tag: u8, entry_hash: u64, source_hash: u64) -> usize {
        ((entry_hash ^ source_hash ^ tag as u64) as usize) & (HINT_SLOTS - 1)
    }

    #[inline]
    fn lookup_hint(&self, tag: u8, entry_hash: u64, source_hash: u64) -> Option<ObservedBucket> {
        let slot = *self
            .hints
            .get(Self::hint_index(tag, entry_hash, source_hash))?;
        if slot.tag == tag && slot.entry_hash == entry_hash && slot.source_hash == source_hash {
            Some(ObservedBucket {
                present: true,
                raw: slot.raw,
                state: slot.state,
            })
        } else {
            None
        }
    }

    #[inline]
    fn store_hint(&mut self, tag: u8, entry_hash: u64, source_hash: u64, observed: ObservedBucket) {
        let Some(slot) = self
            .hints
            .get_mut(Self::hint_index(tag, entry_hash, source_hash))
        else {
            return;
        };
        if observed.present {
            *slot = BucketHint {
                tag,
                entry_hash,
                source_hash,
                raw: observed.raw,
                state: observed.state,
            };
        } else if slot.tag == tag
            && slot.entry_hash == entry_hash
            && slot.source_hash == source_hash
        {
            *slot = BucketHint::EMPTY;
        }
    }

    fn resolve_identity<H: HostTransport>(
        &self,
        is_http: bool,
        request: EvaluateRequest<'_>,
        host: &mut HostClient<H, HOST_REQUEST_BYTES, HOST_RESPONSE_BYTES>,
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

#[inline(never)]
fn read_bucket_state<H: HostTransport>(
    host: &mut HostClient<H, HOST_REQUEST_BYTES, HOST_RESPONSE_BYTES>,
    key: &str,
) -> Result<ObservedBucket, GuestError> {
    let existing = host.state_get(key)?;
    if !existing.found {
        return Ok(ObservedBucket::EMPTY);
    }
    if let Some((raw, state)) = decode_gcra_state_with_bytes(existing.value) {
        return Ok(ObservedBucket {
            present: true,
            raw,
            state,
        });
    }
    Ok(ObservedBucket::EMPTY)
}

#[inline(never)]
fn commit_bucket_cas<H: HostTransport>(
    host: &mut HostClient<H, HOST_REQUEST_BYTES, HOST_RESPONSE_BYTES>,
    key: &str,
    now_ns: u64,
    bucket: PreparedBucket,
    initial: ObservedBucket,
    limited_reason: DecisionReason,
) -> Result<(RuntimeEvaluation, ObservedBucket), RuntimeEvalError> {
    let mut expected_present = initial.present;
    let mut expected_value = initial.raw;
    let mut current_state = initial.state;

    for _attempt in 0..CAS_MAX_ATTEMPTS {
        let preview = current_state
            .preview_validated(now_ns, bucket.emission_interval_ns, bucket.tolerance_ns)
            .map_err(|_| invalid_config_error())?;
        if !preview.allowed {
            return Ok((
                RuntimeEvaluation {
                    action: PolicyAction::Deny,
                    reason: limited_reason,
                    retry_after_ns: preview.retry_after_ns,
                },
                ObservedBucket {
                    present: expected_present,
                    raw: expected_value,
                    state: current_state,
                },
            ));
        }
        let next_bytes = preview.next_theoretical_arrival_ns.to_be_bytes();
        let expected_slice: &[u8] = if expected_present {
            &expected_value
        } else {
            &[]
        };
        let response = match host.state_cas(StateCompareAndSwapRequest {
            key,
            expected_present,
            expected_value: expected_slice,
            new_value: &next_bytes,
            ttl_ms: bucket.ttl_ms,
        }) {
            Ok(response) => response,
            Err(err) if err.status == AbiStatus::ResourceExhausted => {
                return Ok((
                    RuntimeEvaluation {
                        action: PolicyAction::Deny,
                        reason: DecisionReason::StateCapacityExhausted,
                        retry_after_ns: 0,
                    },
                    ObservedBucket::EMPTY,
                ));
            }
            Err(err) => return Err(map_guest_error(err)),
        };

        if response.swapped {
            return Ok((
                RuntimeEvaluation {
                    action: PolicyAction::Allow,
                    reason: DecisionReason::Allowed,
                    retry_after_ns: 0,
                },
                ObservedBucket {
                    present: true,
                    raw: next_bytes,
                    state: GcraState::from_theoretical_arrival_ns(
                        preview.next_theoretical_arrival_ns,
                    ),
                },
            ));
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
            current_state = observed;
        } else {
            expected_present = false;
            expected_value = [0; 8];
            current_state = GcraState::new();
        }
    }

    Ok((
        RuntimeEvaluation {
            action: PolicyAction::Deny,
            reason: limited_reason,
            retry_after_ns: bucket.emission_interval_ns,
        },
        ObservedBucket {
            present: expected_present,
            raw: expected_value,
            state: current_state,
        },
    ))
}

fn decode_gcra_state_with_bytes(raw: &[u8]) -> Option<([u8; 8], GcraState)> {
    let bytes: [u8; 8] = raw.try_into().ok()?;
    Some((
        bytes,
        GcraState::from_theoretical_arrival_ns(u64::from_be_bytes(bytes)),
    ))
}

const fn bucket_ttl_ms(spec: BucketSpec) -> u64 {
    let burst = if spec.burst == 0 { 1 } else { spec.burst };
    let window_ns = spec.emission_interval_ns.saturating_mul(burst as u64);
    let ms = (window_ns / 1_000_000).saturating_mul(2);
    if ms < MIN_BUCKET_TTL_MS {
        MIN_BUCKET_TTL_MS
    } else if ms > MAX_BUCKET_TTL_MS {
        MAX_BUCKET_TTL_MS
    } else {
        ms
    }
}

#[inline]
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

    #[inline]
    fn push_ascii_byte(&mut self, byte: u8) {
        if byte.is_ascii()
            && let Some(slot) = self.bytes.get_mut(self.len)
        {
            *slot = byte;
            self.len += 1;
        }
    }

    #[inline]
    fn push_ascii_str(&mut self, text: &str) {
        if !text.is_ascii() {
            return;
        }
        for &byte in text.as_bytes() {
            self.push_ascii_byte(byte);
        }
    }

    #[inline]
    fn push_u64_hex(&mut self, value: u64) {
        const HEX: &[u8; 16] = b"0123456789abcdef";
        for shift in (0..16).rev() {
            let nibble = ((value >> (shift * 4)) & 0x0f) as usize;
            if let Some(&digit) = HEX.get(nibble) {
                self.push_ascii_byte(digit);
            }
        }
    }

    #[inline]
    fn as_str(&self) -> &str {
        let slice = self.bytes.get(..self.len).unwrap_or(&[]);
        // SAFETY: push_ascii_byte, push_ascii_str, and push_u64_hex only write
        // valid ASCII bytes and enforce self.len <= MAX_KEY_BYTES.
        unsafe { core::str::from_utf8_unchecked(slice) }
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
