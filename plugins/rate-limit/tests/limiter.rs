use std::collections::HashMap;
use std::sync::{Arc, Mutex};

use nre_policy_guest::{
    AbiStatus, EvaluateRequest, FrameWriter, HostImport, HostTransport, InitRequest, PolicyAction,
    WireCursor, WireLimits, pack_host_result,
};
use sakullla_rate_limit::{
    AdmissionKind, BucketSpec, ConfigDecodeError, DecisionReason, LocalLimiter, MonotonicInstant,
    RateLimitConfig, RateLimitRuntime, StableId,
};

const GENERATION: StableId = StableId(1);
const POLICY: StableId = StableId(2);
const RULE: StableId = StableId(3);
const SOURCE: StableId = StableId(4);

const HTTP_SOURCE_CORPUS: &str =
    include_str!("../../../testing/corpus/rate-limit/http-source-limit.json");
const HTTP_GLOBAL_CORPUS: &str =
    include_str!("../../../testing/corpus/rate-limit/http-global-limit.json");
const L4_EXISTING_CORPUS: &str =
    include_str!("../../../testing/corpus/rate-limit/l4-existing-session.json");
const L4_NEW_CORPUS: &str =
    include_str!("../../../testing/corpus/rate-limit/l4-new-connection.json");
const GENERATION_CORPUS: &str =
    include_str!("../../../testing/corpus/rate-limit/generation-reset.json");

fn spec(interval: u64, burst: u32) -> BucketSpec {
    BucketSpec {
        emission_interval_ns: interval,
        burst,
    }
}

fn admit<const N: usize>(
    limiter: &mut LocalLimiter<N>,
    kind: AdmissionKind,
    now: u64,
    source: StableId,
    source_spec: BucketSpec,
    global: Option<BucketSpec>,
) -> sakullla_rate_limit::Admission {
    limiter.admit(
        kind,
        MonotonicInstant(now),
        GENERATION,
        POLICY,
        RULE,
        source,
        source_spec,
        global,
    )
}

#[test]
fn http_source_and_rule_global_buckets_are_independent_and_return_429() {
    assert!(HTTP_SOURCE_CORPUS.contains("\"source_limited\""));
    assert!(HTTP_SOURCE_CORPUS.contains("\"denial_status\": 429"));
    assert!(HTTP_GLOBAL_CORPUS.contains("\"rule_global_limited\""));
    assert!(HTTP_GLOBAL_CORPUS.contains("\"denial_status\": 429"));

    let mut source_limiter = LocalLimiter::<16>::new();
    assert_eq!(
        admit(
            &mut source_limiter,
            AdmissionKind::Http,
            0,
            StableId(41),
            spec(100, 1),
            Some(spec(1, 10))
        )
        .action,
        PolicyAction::Allow
    );
    let source_denied = admit(
        &mut source_limiter,
        AdmissionKind::Http,
        0,
        StableId(41),
        spec(100, 1),
        Some(spec(1, 10)),
    );
    assert_eq!(source_denied.action, PolicyAction::Deny);
    assert_eq!(source_denied.reason, DecisionReason::SourceLimited);
    assert_eq!(source_denied.http_status, Some(429));

    let mut limiter = LocalLimiter::<16>::new();
    assert_eq!(
        admit(
            &mut limiter,
            AdmissionKind::Http,
            0,
            StableId(10),
            spec(10, 10),
            Some(spec(10, 1))
        )
        .action,
        PolicyAction::Allow
    );
    let denied = admit(
        &mut limiter,
        AdmissionKind::Http,
        0,
        StableId(11),
        spec(10, 10),
        Some(spec(10, 1)),
    );
    assert_eq!(denied.reason, DecisionReason::RuleGlobalLimited);
    assert_eq!(denied.http_status, Some(429));
    // The failed dual-bucket admission did not consume source 11.
    assert_eq!(
        admit(
            &mut limiter,
            AdmissionKind::Http,
            10,
            StableId(11),
            spec(10, 1),
            Some(spec(10, 1))
        )
        .action,
        PolicyAction::Allow
    );
}

#[test]
fn l4_consumes_only_new_connection_or_flow() {
    assert!(L4_EXISTING_CORPUS.contains("\"expected_key_count\": 0"));
    assert!(L4_NEW_CORPUS.contains("\"l4_new_connection\""));

    let mut limiter = LocalLimiter::<8>::new();
    for _ in 0..10 {
        assert_eq!(
            admit(
                &mut limiter,
                AdmissionKind::L4ExistingSession,
                0,
                SOURCE,
                spec(100, 1),
                None
            )
            .reason,
            DecisionReason::ExistingSession
        );
    }
    assert_eq!(
        admit(
            &mut limiter,
            AdmissionKind::L4NewConnection,
            0,
            SOURCE,
            spec(100, 1),
            None
        )
        .action,
        PolicyAction::Allow
    );
    assert_eq!(
        admit(
            &mut limiter,
            AdmissionKind::L4NewFlow,
            0,
            SOURCE,
            spec(100, 1),
            None
        )
        .reason,
        DecisionReason::SourceLimited
    );
}

#[test]
fn generation_reset_and_hot_update_do_not_reuse_old_keys() {
    assert!(GENERATION_CORPUS.contains("\"generation_ids\": [7, 8]"));

    let mut limiter = LocalLimiter::<8>::new();
    assert_eq!(
        admit(
            &mut limiter,
            AdmissionKind::L4NewConnection,
            0,
            SOURCE,
            spec(100, 1),
            None
        )
        .action,
        PolicyAction::Allow
    );
    assert_eq!(
        admit(
            &mut limiter,
            AdmissionKind::L4NewConnection,
            0,
            SOURCE,
            spec(100, 1),
            None
        )
        .action,
        PolicyAction::Deny
    );
    let new_generation = limiter.admit(
        AdmissionKind::L4NewConnection,
        MonotonicInstant(0),
        StableId(9),
        POLICY,
        RULE,
        SOURCE,
        spec(50, 1),
        None,
    );
    assert_eq!(new_generation.action, PolicyAction::Allow);
    assert_eq!(limiter.reset_generation(GENERATION), 1);
    assert_eq!(limiter.key_count(), 1);
}

#[test]
fn disable_discards_local_counters_before_reenable() {
    let mut limiter = LocalLimiter::<8>::new();
    assert_eq!(
        admit(
            &mut limiter,
            AdmissionKind::Http,
            50,
            SOURCE,
            spec(100, 1),
            Some(spec(100, 1))
        )
        .action,
        PolicyAction::Allow
    );
    assert_eq!(limiter.disable(), 2);
    assert_eq!(limiter.key_count(), 0);
    assert_eq!(
        admit(
            &mut limiter,
            AdmissionKind::Http,
            0,
            SOURCE,
            spec(100, 1),
            Some(spec(100, 1))
        )
        .action,
        PolicyAction::Allow
    );
}

#[test]
fn high_cardinality_state_is_bounded_and_fails_closed() {
    let mut limiter = LocalLimiter::<3>::new();
    assert_eq!(
        admit(
            &mut limiter,
            AdmissionKind::Http,
            0,
            StableId(10),
            spec(1, 10),
            Some(spec(1, 10))
        )
        .action,
        PolicyAction::Allow
    );
    assert_eq!(
        admit(
            &mut limiter,
            AdmissionKind::Http,
            0,
            StableId(11),
            spec(1, 10),
            Some(spec(1, 10))
        )
        .action,
        PolicyAction::Allow
    );
    let denied = admit(
        &mut limiter,
        AdmissionKind::Http,
        0,
        StableId(12),
        spec(1, 10),
        Some(spec(1, 10)),
    );
    assert_eq!(denied.reason, DecisionReason::StateCapacityExhausted);
    assert_eq!(limiter.key_count(), 3);
}

#[test]
fn monotonic_regression_fails_closed() {
    let mut limiter = LocalLimiter::<4>::new();
    assert_eq!(
        admit(
            &mut limiter,
            AdmissionKind::L4NewConnection,
            10,
            SOURCE,
            spec(1, 2),
            None
        )
        .action,
        PolicyAction::Allow
    );
    assert_eq!(
        admit(
            &mut limiter,
            AdmissionKind::L4NewConnection,
            9,
            SOURCE,
            spec(1, 2),
            None
        )
        .reason,
        DecisionReason::ClockRegressed
    );
}

#[test]
fn monotonic_observation_advances_on_denial_before_any_state_change() {
    let mut source_limited = LocalLimiter::<4>::new();
    assert_eq!(
        admit(
            &mut source_limited,
            AdmissionKind::L4NewConnection,
            100,
            SOURCE,
            spec(100, 1),
            None
        )
        .action,
        PolicyAction::Allow
    );
    assert_eq!(
        admit(
            &mut source_limited,
            AdmissionKind::L4NewConnection,
            150,
            SOURCE,
            spec(100, 1),
            None
        )
        .reason,
        DecisionReason::SourceLimited
    );
    assert_eq!(
        admit(
            &mut source_limited,
            AdmissionKind::L4NewConnection,
            140,
            SOURCE,
            spec(100, 1),
            None
        )
        .reason,
        DecisionReason::ClockRegressed
    );

    let mut global_limited = LocalLimiter::<8>::new();
    assert_eq!(
        admit(
            &mut global_limited,
            AdmissionKind::Http,
            100,
            StableId(10),
            spec(1, 10),
            Some(spec(100, 1))
        )
        .action,
        PolicyAction::Allow
    );
    assert_eq!(
        admit(
            &mut global_limited,
            AdmissionKind::Http,
            150,
            StableId(11),
            spec(1, 10),
            Some(spec(100, 1))
        )
        .reason,
        DecisionReason::RuleGlobalLimited
    );
    assert_eq!(
        admit(
            &mut global_limited,
            AdmissionKind::Http,
            140,
            StableId(11),
            spec(1, 10),
            Some(spec(100, 1))
        )
        .reason,
        DecisionReason::ClockRegressed
    );

    let mut capacity_limited = LocalLimiter::<1>::new();
    assert_eq!(
        admit(
            &mut capacity_limited,
            AdmissionKind::L4NewConnection,
            100,
            StableId(10),
            spec(1, 1),
            None
        )
        .action,
        PolicyAction::Allow
    );
    assert_eq!(
        admit(
            &mut capacity_limited,
            AdmissionKind::L4NewConnection,
            150,
            StableId(11),
            spec(1, 1),
            None
        )
        .reason,
        DecisionReason::StateCapacityExhausted
    );
    assert_eq!(capacity_limited.reset_generation(GENERATION), 1);
    assert_eq!(capacity_limited.key_count(), 0);
    assert_eq!(
        admit(
            &mut capacity_limited,
            AdmissionKind::L4NewConnection,
            140,
            StableId(11),
            spec(1, 1),
            None
        )
        .reason,
        DecisionReason::ClockRegressed
    );
    assert_eq!(capacity_limited.key_count(), 0);
}

#[test]
fn concurrent_callers_share_one_atomic_process_boundary() {
    let limiter = Arc::new(Mutex::new(LocalLimiter::<8>::new()));
    let mut threads = Vec::new();
    for _ in 0..8 {
        let limiter = Arc::clone(&limiter);
        threads.push(std::thread::spawn(move || {
            admit(
                &mut limiter.lock().unwrap(),
                AdmissionKind::L4NewConnection,
                0,
                SOURCE,
                spec(100, 4),
                None,
            )
            .action
        }));
    }
    let allowed = threads
        .into_iter()
        .map(|thread| thread.join().unwrap())
        .filter(|action| *action == PolicyAction::Allow)
        .count();
    assert_eq!(allowed, 4);
}

#[test]
fn independent_pool_instances_are_explicitly_node_local() {
    let mut first = LocalLimiter::<4>::new();
    let mut second = LocalLimiter::<4>::new();
    assert_eq!(
        admit(
            &mut first,
            AdmissionKind::L4NewConnection,
            0,
            SOURCE,
            spec(100, 1),
            None
        )
        .action,
        PolicyAction::Allow
    );
    assert_eq!(
        admit(
            &mut second,
            AdmissionKind::L4NewConnection,
            0,
            SOURCE,
            spec(100, 1),
            None
        )
        .action,
        PolicyAction::Allow
    );
}

#[test]
fn rate_limit_config_parses_schema_and_rejects_invalid_inputs() {
    let full = br#"{
        "enabled": true,
        "max_keys": 512,
        "http": {
            "source": {"emission_interval_ns": 50000000, "burst": 4},
            "global": {"enabled": true, "emission_interval_ns": 10000000, "burst": 20}
        },
        "l4": {
            "source": {"emission_interval_ns": 200000000, "burst": 2}
        }
    }"#;
    let parsed = RateLimitConfig::parse(full).unwrap();
    assert!(parsed.enabled);
    assert_eq!(parsed.max_keys, 512);
    assert_eq!(parsed.http.source.burst, 4);
    assert!(parsed.http.global.enabled);
    assert_eq!(parsed.l4.source.burst, 2);

    assert_eq!(
        RateLimitConfig::parse(br#"{"enabled":true,"extra":1}"#).unwrap_err(),
        ConfigDecodeError::UnknownField
    );
    assert_eq!(
        RateLimitConfig::parse(br#"{"max_keys":0}"#).unwrap_err(),
        ConfigDecodeError::InvalidValue
    );
}

struct MockAtomicHost {
    now_ns: u64,
    state: HashMap<String, Vec<u8>>,
    fail_first_cas: bool,
    state_get_calls: usize,
    state_cas_calls: usize,
    state_cas_failed: usize,
}

impl MockAtomicHost {
    fn new(now_ns: u64) -> Self {
        Self {
            now_ns,
            state: HashMap::new(),
            fail_first_cas: false,
            state_get_calls: 0,
            state_cas_calls: 0,
            state_cas_failed: 0,
        }
    }

    fn reset_counts(&mut self) {
        self.state_get_calls = 0;
        self.state_cas_calls = 0;
        self.state_cas_failed = 0;
    }
}

impl HostTransport for &mut MockAtomicHost {
    fn call(&mut self, import: HostImport, request: &[u8], response: &mut [u8]) -> u64 {
        match import {
            HostImport::MonotonicNow => {
                let mut writer = FrameWriter::new(response);
                writer.write_varint_field(1, self.now_ns).unwrap();
                pack_host_result(AbiStatus::Ok, writer.len() as u32)
            }
            HostImport::StateGet => {
                self.state_get_calls += 1;
                let mut cursor = WireCursor::new(request, WireLimits::POLICY_INPUT).unwrap();
                let mut key = String::new();
                while let Some(field) = cursor.next_field().unwrap() {
                    if field.number == 1
                        && let nre_policy_guest::FieldValue::Bytes(raw) = field.value
                    {
                        key = std::str::from_utf8(raw).unwrap().to_string();
                    }
                }
                let mut writer = FrameWriter::new(response);
                if let Some(val) = self.state.get(&key) {
                    writer.write_bytes_field(1, val).unwrap();
                    writer.write_varint_field(2, 1).unwrap();
                }
                pack_host_result(AbiStatus::Ok, writer.len() as u32)
            }
            HostImport::StateCas => {
                self.state_cas_calls += 1;
                let mut cursor = WireCursor::new(request, WireLimits::POLICY_INPUT).unwrap();
                let mut key = String::new();
                let mut expected_present = false;
                let mut expected_value: Vec<u8> = Vec::new();
                let mut new_value: Vec<u8> = Vec::new();
                while let Some(field) = cursor.next_field().unwrap() {
                    match (field.number, field.value) {
                        (1, nre_policy_guest::FieldValue::Bytes(raw)) => {
                            key = std::str::from_utf8(raw).unwrap().to_string();
                        }
                        (2, nre_policy_guest::FieldValue::Varint(v)) => expected_present = v == 1,
                        (3, nre_policy_guest::FieldValue::Bytes(raw)) => {
                            expected_value = raw.to_vec()
                        }
                        (4, nre_policy_guest::FieldValue::Bytes(raw)) => new_value = raw.to_vec(),
                        _ => {}
                    }
                }
                if self.fail_first_cas {
                    self.fail_first_cas = false;
                    self.state_cas_failed += 1;
                    let seeded = (self.now_ns + 50_000_000).to_be_bytes().to_vec();
                    self.state.insert(key.clone(), seeded.clone());
                    let mut writer = FrameWriter::new(response);
                    writer.write_varint_field(2, 1).unwrap();
                    writer.write_bytes_field(3, &seeded).unwrap();
                    return pack_host_result(AbiStatus::Ok, writer.len() as u32);
                }
                let existing = self.state.get(&key).cloned();
                let matches = match &existing {
                    Some(curr) => expected_present && curr == &expected_value,
                    None => !expected_present,
                };
                let mut writer = FrameWriter::new(response);
                if matches {
                    self.state.insert(key, new_value.clone());
                    writer.write_varint_field(1, 1).unwrap();
                    writer.write_varint_field(2, 1).unwrap();
                    writer.write_bytes_field(3, &new_value).unwrap();
                } else {
                    self.state_cas_failed += 1;
                    if let Some(curr) = existing {
                        writer.write_varint_field(2, 1).unwrap();
                        writer.write_bytes_field(3, &curr).unwrap();
                    }
                }
                pack_host_result(AbiStatus::Ok, writer.len() as u32)
            }
            _ => pack_host_result(AbiStatus::Unavailable, 0),
        }
    }
}

#[test]
fn runtime_enforces_cas_contention_and_clock_regression() {
    let config = br#"{"enabled":true,"max_keys":16,"http":{"source":{"emission_interval_ns":50000000,"burst":2},"global":{"enabled":false,"emission_interval_ns":10000000,"burst":10}},"l4":{"source":{"emission_interval_ns":50000000,"burst":1}}}"#;
    let mut init_buf = [0_u8; 512];
    let mut writer = FrameWriter::new(&mut init_buf);
    writer.write_bytes_field(1, config).unwrap();
    writer
        .write_string_field(2, "policy.monotonic-clock")
        .unwrap();
    writer.write_string_field(2, "policy.atomic-state").unwrap();
    writer.write_string_field(3, "gen-1").unwrap();
    let init_len = writer.len();
    let init = InitRequest::decode(&init_buf[..init_len], WireLimits::POLICY_INPUT).unwrap();
    let mut runtime = RateLimitRuntime::initialize(init).unwrap();

    let mut norm_buf = [0_u8; 64];
    let mut nw = FrameWriter::new(&mut norm_buf);
    nw.write_bytes_field(1, b"/api").unwrap();
    nw.write_bytes_field(4, b"203.0.113.5").unwrap();
    nw.write_varint_field(5, 1).unwrap();
    let norm_len = nw.len();

    let req = EvaluateRequest {
        extension_point: "http.request",
        request_id: "r1",
        payload: &[],
        normalized_http: &norm_buf[..norm_len],
    };

    let mut host = MockAtomicHost::new(1_000_000_000);
    host.fail_first_cas = true;
    // First call experiences CAS contention, retries against the concurrent update, and succeeds within burst=2.
    let first = runtime.evaluate(req, &mut host).unwrap();
    assert_eq!(first.action, PolicyAction::Allow);
    // Immediate next call exceeds burst=2 because the concurrent update + first call used 2 tokens.
    let second = runtime.evaluate(req, &mut host).unwrap();
    assert_eq!(second.action, PolicyAction::Deny);
    assert_eq!(second.reason, DecisionReason::SourceLimited);
    // Clock regression fails closed.
    host.now_ns = 900_000_000;
    let regressed = runtime.evaluate(req, &mut host).unwrap();
    assert_eq!(regressed.action, PolicyAction::Deny);
    assert_eq!(regressed.reason, DecisionReason::ClockRegressed);
}

#[test]
fn runtime_dual_bucket_preserves_state_get_bytes_to_avoid_cas_retries() {
    let config = br#"{"enabled":true,"max_keys":64,"http":{"source":{"emission_interval_ns":10000000,"burst":2},"global":{"enabled":true,"emission_interval_ns":10000000,"burst":3}},"l4":{"source":{"emission_interval_ns":10000000,"burst":1}}}"#;
    let mut init_buf = [0_u8; 512];
    let mut writer = FrameWriter::new(&mut init_buf);
    writer.write_bytes_field(1, config).unwrap();
    writer
        .write_string_field(2, "policy.monotonic-clock")
        .unwrap();
    writer.write_string_field(2, "policy.atomic-state").unwrap();
    writer.write_string_field(2, "policy.read").unwrap();
    writer.write_string_field(3, "gen-2").unwrap();
    let init_len = writer.len();
    let init = InitRequest::decode(&init_buf[..init_len], WireLimits::POLICY_INPUT).unwrap();
    let mut runtime = RateLimitRuntime::initialize(init).unwrap();

    let mut norm_buf = [0_u8; 64];
    let mut nw = FrameWriter::new(&mut norm_buf);
    nw.write_bytes_field(1, b"/api").unwrap();
    nw.write_bytes_field(4, b"203.0.113.9").unwrap();
    nw.write_varint_field(5, 1).unwrap();
    let norm_len = nw.len();
    let req = EvaluateRequest {
        extension_point: "http.request",
        request_id: "r-dual",
        payload: &[],
        normalized_http: &norm_buf[..norm_len],
    };

    let mut host = MockAtomicHost::new(1_000_000_000);
    // Cold first request: 2 state_get + 2 state_cas, 0 failed CAS.
    assert_eq!(
        runtime.evaluate(req, &mut host).unwrap().action,
        PolicyAction::Allow
    );
    assert_eq!(host.state_get_calls, 2);
    assert_eq!(host.state_cas_calls, 2);
    assert_eq!(host.state_cas_failed, 0);

    // Steady-state second request: observed state_get bytes are passed as CAS expected_value -> 0 failed CAS.
    host.reset_counts();
    assert_eq!(
        runtime.evaluate(req, &mut host).unwrap().action,
        PolicyAction::Allow
    );
    assert_eq!(host.state_get_calls, 2);
    assert_eq!(host.state_cas_calls, 2);
    assert_eq!(host.state_cas_failed, 0);

    // Exhausted source bucket: preview denies with 1 state_get and 0 state_cas (no sibling consumption).
    host.reset_counts();
    let denied = runtime.evaluate(req, &mut host).unwrap();
    assert_eq!(denied.action, PolicyAction::Deny);
    assert_eq!(denied.reason, DecisionReason::SourceLimited);
    assert_eq!(host.state_get_calls, 1);
    assert_eq!(host.state_cas_calls, 0);
}

#[test]
fn runtime_single_bucket_steady_state_and_external_state_changes_stay_atomic() {
    let config = br#"{"enabled":true,"max_keys":64,"http":{"source":{"emission_interval_ns":10000000,"burst":2},"global":{"enabled":false,"emission_interval_ns":10000000,"burst":10}},"l4":{"source":{"emission_interval_ns":10000000,"burst":1}}}"#;
    let mut init_buf = [0_u8; 512];
    let mut writer = FrameWriter::new(&mut init_buf);
    writer.write_bytes_field(1, config).unwrap();
    writer
        .write_string_field(2, "policy.monotonic-clock")
        .unwrap();
    writer.write_string_field(2, "policy.atomic-state").unwrap();
    writer.write_string_field(2, "policy.read").unwrap();
    writer.write_string_field(3, "gen-3").unwrap();
    let init_len = writer.len();
    let init = InitRequest::decode(&init_buf[..init_len], WireLimits::POLICY_INPUT).unwrap();
    let mut runtime = RateLimitRuntime::initialize(init).unwrap();

    let mut norm_buf = [0_u8; 64];
    let mut nw = FrameWriter::new(&mut norm_buf);
    nw.write_bytes_field(1, b"/items").unwrap();
    nw.write_bytes_field(4, b"203.0.113.12").unwrap();
    nw.write_varint_field(5, 1).unwrap();
    let norm_len = nw.len();
    let req = EvaluateRequest {
        extension_point: "http.request",
        request_id: "r-single",
        payload: &[],
        normalized_http: &norm_buf[..norm_len],
    };

    let mut host = MockAtomicHost::new(1_000_000_000);
    // Cold request reads once and commits once.
    assert_eq!(
        runtime.evaluate(req, &mut host).unwrap().action,
        PolicyAction::Allow
    );
    assert_eq!(host.state_get_calls, 1);
    assert_eq!(host.state_cas_calls, 1);
    assert_eq!(host.state_cas_failed, 0);

    // Steady-state second request uses optimistic hint -> 0 state_get, 1 state_cas, 0 failed CAS.
    host.reset_counts();
    assert_eq!(
        runtime.evaluate(req, &mut host).unwrap().action,
        PolicyAction::Allow
    );
    assert_eq!(host.state_get_calls, 0);
    assert_eq!(host.state_cas_calls, 1);
    assert_eq!(host.state_cas_failed, 0);

    // Third immediate request verifies via state_get and denies with 0 CAS.
    host.reset_counts();
    let denied = runtime.evaluate(req, &mut host).unwrap();
    assert_eq!(denied.action, PolicyAction::Deny);
    assert_eq!(denied.reason, DecisionReason::SourceLimited);
    assert_eq!(host.state_get_calls, 1);
    assert_eq!(host.state_cas_calls, 0);

    // If host state is externally cleared while hint predicts Deny, authoritative state_get allows!
    host.state.clear();
    host.reset_counts();
    assert_eq!(
        runtime.evaluate(req, &mut host).unwrap().action,
        PolicyAction::Allow
    );
    assert_eq!(host.state_get_calls, 1);
    assert_eq!(host.state_cas_calls, 1);
    assert_eq!(host.state_cas_failed, 0);

    // If another instance externally exhausts the bucket while our hint predicts Allow, CAS rejects and denies!
    for value in host.state.values_mut() {
        *value = (host.now_ns + 50_000_000).to_be_bytes().to_vec();
    }
    host.reset_counts();
    let contended_deny = runtime.evaluate(req, &mut host).unwrap();
    assert_eq!(contended_deny.action, PolicyAction::Deny);
    assert_eq!(contended_deny.reason, DecisionReason::SourceLimited);
    assert_eq!(host.state_cas_failed, 1);
}
