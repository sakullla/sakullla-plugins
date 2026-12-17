use std::collections::BTreeMap;

use nre_policy_guest::{
    AbiStatus, FieldValue, FrameWriter, HostClient, HostImport, HostLimits, HostTransport,
    PolicyAction, WireCursor, WireLimits, pack_host_result,
};
use sakullla_waf::{
    AdaptiveBanOutcome, BodyWindow, EvalScratch, EventPayloadFields, MAX_EVENT_PAYLOAD_BYTES,
    RateLimitEngine, RateReason, RateRequest, RequestContext, TrustedSource, WafEngine, WafMode,
    compute_source_digest, decode_config, decode_entry_overlay, has_active_rate_policy,
    ratelimit::{compute_effective_bucket, format_ban_key, parse_ban_record},
    write_event_json,
};

#[derive(Clone, Debug)]
struct StateEntry {
    value: Vec<u8>,
    expires_at_ns: Option<u64>,
}

/// Deterministic mock implementation of `HostTransport` (zero `dyn Trait`) for testing
/// `RateLimitEngine` through the real `nre_policy_guest::HostClient` protobuf wire boundary.
struct MockHost {
    now_ns: u64,
    max_keys: usize,
    force_error: Option<AbiStatus>,
    state: BTreeMap<String, StateEntry>,
    keys_touched: Vec<String>,
    monotonic_calls: usize,
    state_get_calls: usize,
    state_cas_calls: usize,
}

impl MockHost {
    fn new(start_ns: u64) -> Self {
        Self {
            now_ns: start_ns,
            max_keys: 1024,
            force_error: None,
            state: BTreeMap::new(),
            keys_touched: Vec::new(),
            monotonic_calls: 0,
            state_get_calls: 0,
            state_cas_calls: 0,
        }
    }

    fn advance_ms(&mut self, ms: u64) {
        self.now_ns = self.now_ns.saturating_add(ms.saturating_mul(1_000_000));
    }

    fn advance_sec(&mut self, sec: u64) {
        self.advance_ms(sec.saturating_mul(1000));
    }

    fn total_calls(&self) -> usize {
        self.monotonic_calls + self.state_get_calls + self.state_cas_calls
    }

    fn purge_expired(&mut self) {
        let now = self.now_ns;
        self.state
            .retain(|_, entry| entry.expires_at_ns.is_none_or(|exp| now < exp));
    }

    fn delete_key(&mut self, key: &str) -> bool {
        self.state.remove(key).is_some()
    }

    fn get_live(&mut self, key: &str) -> Option<&StateEntry> {
        self.purge_expired();
        self.state.get(key)
    }

    fn ban_keys(&mut self) -> Vec<String> {
        self.purge_expired();
        self.state
            .keys()
            .filter(|k| k.starts_with("waf:ban:"))
            .cloned()
            .collect()
    }
}

impl HostTransport for MockHost {
    fn call(&mut self, import: HostImport, request: &[u8], response: &mut [u8]) -> u64 {
        if let Some(err_status) = self.force_error {
            return pack_host_result(err_status, 0);
        }
        match import {
            HostImport::MonotonicNow => {
                self.monotonic_calls += 1;
                let mut w = FrameWriter::new(response);
                w.write_varint_field(1, self.now_ns).unwrap();
                pack_host_result(AbiStatus::Ok, w.len() as u32)
            }
            HostImport::StateGet => {
                self.state_get_calls += 1;
                self.purge_expired();
                let mut cursor = WireCursor::new(request, WireLimits::POLICY_INPUT).unwrap();
                let mut key = String::new();
                while let Some(field) = cursor.next_field().unwrap() {
                    if field.number == 1
                        && let FieldValue::Bytes(b) = field.value
                    {
                        key = String::from_utf8(b.to_vec()).unwrap();
                    }
                }
                self.keys_touched.push(key.clone());
                let mut w = FrameWriter::new(response);
                if let Some(entry) = self.state.get(&key) {
                    w.write_bytes_field(1, &entry.value).unwrap();
                    w.write_varint_field(2, 1).unwrap();
                }
                pack_host_result(AbiStatus::Ok, w.len() as u32)
            }
            HostImport::StateCas => {
                self.state_cas_calls += 1;
                self.purge_expired();
                let mut cursor = WireCursor::new(request, WireLimits::POLICY_INPUT).unwrap();
                let mut key = String::new();
                let mut expected_present = false;
                let mut expected_value: Vec<u8> = Vec::new();
                let mut new_value: Vec<u8> = Vec::new();
                let mut ttl_ms: u64 = 0;

                while let Some(field) = cursor.next_field().unwrap() {
                    match (field.number, field.value) {
                        (1, FieldValue::Bytes(b)) => {
                            key = String::from_utf8(b.to_vec()).unwrap();
                        }
                        (2, FieldValue::Varint(v)) => expected_present = v != 0,
                        (3, FieldValue::Bytes(b)) => expected_value = b.to_vec(),
                        (4, FieldValue::Bytes(b)) => new_value = b.to_vec(),
                        (5, FieldValue::Varint(v)) => ttl_ms = v,
                        _ => {}
                    }
                }
                self.keys_touched.push(key.clone());

                let current = self.state.get(&key).cloned();
                let matches_expected = match (&current, expected_present) {
                    (None, false) => true,
                    (Some(entry), true) => entry.value == expected_value,
                    _ => false,
                };

                if matches_expected {
                    if current.is_none() && self.state.len() >= self.max_keys {
                        return pack_host_result(AbiStatus::ResourceExhausted, 0);
                    }
                    let expires_at_ns = if ttl_ms > 0 {
                        Some(self.now_ns.saturating_add(ttl_ms.saturating_mul(1_000_000)))
                    } else {
                        None
                    };
                    self.state.insert(
                        key,
                        StateEntry {
                            value: new_value.clone(),
                            expires_at_ns,
                        },
                    );
                    let mut w = FrameWriter::new(response);
                    w.write_varint_field(1, 1).unwrap(); // swapped = true
                    w.write_varint_field(2, 1).unwrap(); // current_present = true
                    w.write_bytes_field(3, &new_value).unwrap();
                    pack_host_result(AbiStatus::Ok, w.len() as u32)
                } else {
                    let mut w = FrameWriter::new(response);
                    if let Some(entry) = current {
                        w.write_varint_field(2, 1).unwrap();
                        w.write_bytes_field(3, &entry.value).unwrap();
                    }
                    pack_host_result(AbiStatus::Ok, w.len() as u32)
                }
            }
            _ => pack_host_result(AbiStatus::Unavailable, 0),
        }
    }
}

fn new_host_client(start_ns: u64) -> HostClient<MockHost, 1024, 4096> {
    let mut client = HostClient::new_zeroed(MockHost::new(start_ns));
    client.reset_limits(HostLimits::new(1024, 4096)).unwrap();
    client
}

fn rate_req<'a>(
    method: &'a [u8],
    path: &'a [u8],
    entry_id: &'a [u8],
    ip: &'a [u8],
    mode: WafMode,
) -> RateRequest<'a> {
    RateRequest {
        method,
        path,
        entry_id,
        source_ip: ip,
        effective_mode: mode,
    }
}

#[test]
fn zero_state_calls_when_no_rate_rules_or_adaptive_ban() {
    let mut host = new_host_client(10_000_000_000);
    let mut limiter = RateLimitEngine::NEW;

    // 1. Default config (empty rate_rules, adaptive_ban disabled)
    let cfg = decode_config(br#"{"mode":"deny"}"#).unwrap();
    assert!(!has_active_rate_policy(&cfg, None));
    let res = limiter.check_pre_detection(
        &cfg,
        None,
        &rate_req(
            b"GET",
            b"/api/login",
            b"entry-1",
            b"192.0.2.10",
            WafMode::Deny,
        ),
        &mut host,
    );
    assert!(res.decision.is_allowed());
    assert_eq!(res.now_ns, None);
    assert_eq!(host.transport().total_calls(), 0);

    // 2. Disabled rate rule + disabled adaptive_ban -> 0 host calls
    let cfg_disabled = decode_config(
        br#"{"mode":"deny","rate_rules":[{"id":"r1","path_prefix":"/api","qps":1,"burst":1,"enabled":false}],"adaptive_ban":{"enabled":false}}"#,
    )
    .unwrap();
    assert!(!has_active_rate_policy(&cfg_disabled, None));
    let res = limiter.check_pre_detection(
        &cfg_disabled,
        None,
        &rate_req(b"POST", b"/api/login", b"", b"192.0.2.10", WafMode::Deny),
        &mut host,
    );
    assert!(res.decision.is_allowed());
    assert_eq!(host.transport().total_calls(), 0);

    // 3. Enabled rule without ban tiers on non-matching path -> 0 host calls
    let cfg_unmatched = decode_config(
        br#"{"mode":"deny","rate_rules":[{"id":"r1","path_prefix":"/api/login","method":"POST","qps":1,"burst":1}]}"#,
    )
    .unwrap();
    let res = limiter.check_pre_detection(
        &cfg_unmatched,
        None,
        &rate_req(b"GET", b"/static/app.js", b"", b"192.0.2.10", WafMode::Deny),
        &mut host,
    );
    assert!(res.decision.is_allowed());
    assert_eq!(host.transport().total_calls(), 0);

    // 4. Off mode with active rate rules -> 0 host calls
    let res = limiter.check_pre_detection(
        &cfg_unmatched,
        None,
        &rate_req(b"POST", b"/api/login", b"", b"192.0.2.10", WafMode::Off),
        &mut host,
    );
    assert!(res.decision.is_allowed());
    assert_eq!(host.transport().total_calls(), 0);
}

#[test]
fn single_source_and_global_gcra_qps_enforcement() {
    let cfg = decode_config(
        br#"{"mode":"deny","rate_rules":[
            {"id":"login-src","path_prefix":"/api/login","method":"POST","qps":2,"burst":2},
            {"id":"api-global","path_prefix":"/api/global","global_qps":2,"global_burst":2}
        ]}"#,
    )
    .unwrap();

    let mut host = new_host_client(10_000_000_000);
    let mut limiter = RateLimitEngine::NEW;

    // Source A: burst=2 allows first 2 requests at t=10s
    for i in 0..2 {
        let r = limiter.check_pre_detection(
            &cfg,
            None,
            &rate_req(b"POST", b"/api/login", b"", b"198.51.100.1", WafMode::Deny),
            &mut host,
        );
        assert!(r.decision.is_allowed(), "req {i} should be allowed");
    }

    // Source A: 3rd request at same instant -> 429 + retry_after >= 1
    let denied = limiter.check_pre_detection(
        &cfg,
        None,
        &rate_req(b"POST", b"/api/login", b"", b"198.51.100.1", WafMode::Deny),
        &mut host,
    );
    assert_eq!(denied.decision.action, PolicyAction::Deny);
    assert_eq!(denied.decision.status_code, 429);
    assert!(denied.decision.retry_after_sec >= 1);
    assert_eq!(denied.decision.reason, RateReason::SourceRateLimited);
    assert_eq!(denied.decision.category, "ratelimit");
    assert_eq!(denied.decision.rule_id(), b"login-src");

    // Different method (GET) or different path -> unaffected
    let get_ok = limiter.check_pre_detection(
        &cfg,
        None,
        &rate_req(b"GET", b"/api/login", b"", b"198.51.100.1", WafMode::Deny),
        &mut host,
    );
    assert!(get_ok.decision.is_allowed());

    // Source B -> unaffected by Source A's bucket
    let src_b_ok = limiter.check_pre_detection(
        &cfg,
        None,
        &rate_req(b"POST", b"/api/login", b"", b"198.51.100.2", WafMode::Deny),
        &mut host,
    );
    assert!(src_b_ok.decision.is_allowed());

    // Advance 1s -> Source A recovers
    host.transport_mut().advance_sec(1);
    let recovered = limiter.check_pre_detection(
        &cfg,
        None,
        &rate_req(b"POST", b"/api/login", b"", b"198.51.100.1", WafMode::Deny),
        &mut host,
    );
    assert!(recovered.decision.is_allowed());

    // Global bucket across distinct sources: burst=2
    let g1 = limiter.check_pre_detection(
        &cfg,
        None,
        &rate_req(
            b"GET",
            b"/api/global/items",
            b"",
            b"203.0.113.1",
            WafMode::Deny,
        ),
        &mut host,
    );
    let g2 = limiter.check_pre_detection(
        &cfg,
        None,
        &rate_req(
            b"GET",
            b"/api/global/items",
            b"",
            b"203.0.113.2",
            WafMode::Deny,
        ),
        &mut host,
    );
    let g3 = limiter.check_pre_detection(
        &cfg,
        None,
        &rate_req(
            b"GET",
            b"/api/global/items",
            b"",
            b"203.0.113.3",
            WafMode::Deny,
        ),
        &mut host,
    );
    assert!(g1.decision.is_allowed());
    assert!(g2.decision.is_allowed());
    assert_eq!(g3.decision.action, PolicyAction::Deny);
    assert_eq!(g3.decision.status_code, 429);
    assert!(g3.decision.retry_after_sec >= 1);
    assert_eq!(g3.decision.reason, RateReason::GlobalRateLimited);
    assert_eq!(g3.decision.rule_id(), b"api-global");
}

#[test]
fn dynamic_degradation_and_tiered_ban_escalation_and_unban_recovery() {
    // Verify compute_effective_bucket math directly
    let (iv0, b0) = compute_effective_bucket(4, 4, 200, 0);
    assert_eq!((iv0, b0), (250_000_000, 4));
    let (iv1, b1) = compute_effective_bucket(4, 4, 200, 1);
    assert_eq!((iv1, b1), (500_000_000, 2));
    let (iv2, b2) = compute_effective_bucket(4, 4, 50, 1);
    assert_eq!((iv2, b2), (500_000_000, 2));
    let (iv3, b3) = compute_effective_bucket(4, 4, 2, 1);
    assert_eq!((iv3, b3), (500_000_000, 2));

    let cfg = decode_config(
        br#"{"mode":"deny","rate_rules":[{
            "id":"login-shield",
            "path_prefix":"/api/login",
            "qps":4,
            "burst":4,
            "penalty_factor":200,
            "ban_durations_sec":[60,300,1800]
        }]}"#,
    )
    .unwrap();

    let mut host = new_host_client(100_000_000_000); // t=100s
    let mut limiter = RateLimitEngine::NEW;
    let ip = b"198.51.100.77";

    // First 4 requests allowed (normal burst=4)
    for _ in 0..4 {
        let r = limiter.check_pre_detection(
            &cfg,
            None,
            &rate_req(b"POST", b"/api/login", b"", ip, WafMode::Deny),
            &mut host,
        );
        assert!(r.decision.is_allowed());
    }

    // 5th request breaches -> enters dynamic degradation tier 1 (NOT banned yet!)
    let breach1 = limiter.check_pre_detection(
        &cfg,
        None,
        &rate_req(b"POST", b"/api/login", b"", ip, WafMode::Deny),
        &mut host,
    );
    assert_eq!(breach1.decision.action, PolicyAction::Deny);
    assert_eq!(breach1.decision.status_code, 429);
    assert_eq!(breach1.decision.reason, RateReason::SourceRateLimited);
    assert_eq!(breach1.decision.ban_tier, 1);
    assert!(
        host.transport_mut().ban_keys().is_empty(),
        "first breach with penalty_factor should degrade QPS before banning"
    );

    // Advance 2s so GCRA bucket refills; now tier-1 degradation applies (QPS=2, burst=2)
    host.transport_mut().advance_sec(2);
    assert!(
        limiter
            .check_pre_detection(
                &cfg,
                None,
                &rate_req(b"POST", b"/api/login", b"", ip, WafMode::Deny),
                &mut host,
            )
            .decision
            .is_allowed()
    );
    assert!(
        limiter
            .check_pre_detection(
                &cfg,
                None,
                &rate_req(b"POST", b"/api/login", b"", ip, WafMode::Deny),
                &mut host,
            )
            .decision
            .is_allowed()
    );
    // 3rd request under degraded burst=2 breaches -> triggers tier-1 ban (60s)!
    let breach2 = limiter.check_pre_detection(
        &cfg,
        None,
        &rate_req(b"POST", b"/api/login", b"", ip, WafMode::Deny),
        &mut host,
    );
    assert_eq!(breach2.decision.action, PolicyAction::Deny);
    assert_eq!(breach2.decision.status_code, 429);
    assert_eq!(breach2.decision.retry_after_sec, 60);
    assert_eq!(breach2.decision.ban_tier, 1);

    // Verify `waf:ban:global:198.51.100.77` JSON payload
    let mut key_buf = [0_u8; 128];
    let klen = format_ban_key(b"global", ip, &mut key_buf);
    let ban_key = core::str::from_utf8(&key_buf[..klen]).unwrap();
    assert_eq!(ban_key, "waf:ban:global:198.51.100.77");
    let entry = host
        .transport_mut()
        .get_live(ban_key)
        .expect("ban key must exist");
    let parsed = parse_ban_record(&entry.value).expect("valid ban JSON");
    assert_eq!(parsed.rule_id(), b"login-shield");
    assert_eq!(parsed.reason(), b"rate_limited");
    assert_eq!(parsed.source(), ip);
    assert_eq!(parsed.tier, 1);
    assert_eq!(parsed.expires_at_ms, 102_000 + 60_000);

    // 10s later, even an unrelated path is immediately short-circuited by Step 1 with Retry-After=50
    host.transport_mut().advance_sec(10);
    let blocked = limiter.check_pre_detection(
        &cfg,
        None,
        &rate_req(b"GET", b"/static/home", b"", ip, WafMode::Deny),
        &mut host,
    );
    assert_eq!(blocked.decision.action, PolicyAction::Deny);
    assert_eq!(blocked.decision.status_code, 429);
    assert_eq!(blocked.decision.reason, RateReason::ActiveBan);
    assert_eq!(blocked.decision.category, "ratelimit");
    assert_eq!(blocked.decision.retry_after_sec, 50);
    assert_eq!(blocked.decision.ban_tier, 1);

    // Manual unban (deleting exact `waf:ban:` key) immediately restores access
    assert!(host.transport_mut().delete_key(ban_key));
    let after_unban = limiter.check_pre_detection(
        &cfg,
        None,
        &rate_req(b"GET", b"/static/home", b"", ip, WafMode::Deny),
        &mut host,
    );
    assert!(after_unban.decision.is_allowed());

    // Advance 60s and trigger another breach -> escalates to tier-2 ban (300s)
    host.transport_mut().advance_sec(55);
    // Exhaust bucket (burst=4 -> 5th breaches into degrade; or burst=1 if still degraded -> triggers tier 2)
    let mut tier2_ban = None;
    for _ in 0..8 {
        let r = limiter.check_pre_detection(
            &cfg,
            None,
            &rate_req(b"POST", b"/api/login", b"", ip, WafMode::Deny),
            &mut host,
        );
        if r.decision.retry_after_sec == 300 {
            tier2_ban = Some(r.decision);
            break;
        }
    }
    let tier2 = tier2_ban.expect("repeat offender must escalate to tier 2 (300s)");
    assert_eq!(tier2.ban_tier, 2);
    assert_eq!(tier2.status_code, 429);

    // Advance past 300s ban expiry -> auto-recovers
    host.transport_mut().advance_sec(301);
    assert!(host.transport_mut().ban_keys().is_empty());
    let post_expiry = limiter.check_pre_detection(
        &cfg,
        None,
        &rate_req(b"GET", b"/static/home", b"", ip, WafMode::Deny),
        &mut host,
    );
    assert!(post_expiry.decision.is_allowed());
}

#[test]
fn entry_scoped_overlay_rate_rule_isolates_ban_by_entry() {
    let cfg = decode_config(br#"{"mode":"deny"}"#).unwrap();
    let overlay = decode_entry_overlay(
        br#"{"mode":"deny","rate_rules":[{"id":"entry-qps","path_prefix":"/api","qps":1,"burst":1,"ban_durations_sec":[45]}]}"#,
    )
    .unwrap()
    .unwrap();

    let mut host = new_host_client(50_000_000_000);
    let mut limiter = RateLimitEngine::NEW;
    let ip = b"203.0.113.55";

    // Entry A: 1st allowed, 2nd triggers entry-scoped ban (45s)
    let r1 = limiter.check_pre_detection(
        &cfg,
        Some(&overlay),
        &rate_req(b"GET", b"/api/data", b"entry-a", ip, WafMode::Deny),
        &mut host,
    );
    assert!(r1.decision.is_allowed());

    let r2 = limiter.check_pre_detection(
        &cfg,
        Some(&overlay),
        &rate_req(b"GET", b"/api/data", b"entry-a", ip, WafMode::Deny),
        &mut host,
    );
    assert_eq!(r2.decision.action, PolicyAction::Deny);
    assert_eq!(r2.decision.status_code, 429);
    assert_eq!(r2.decision.retry_after_sec, 45);

    // Ban key is entry-scoped: `waf:ban:entry-a:203.0.113.55`
    let bans = host.transport_mut().ban_keys();
    assert_eq!(bans, vec!["waf:ban:entry-a:203.0.113.55".to_string()]);

    // Entry A is banned on any path
    let a_blocked = limiter.check_pre_detection(
        &cfg,
        Some(&overlay),
        &rate_req(b"GET", b"/other", b"entry-a", ip, WafMode::Deny),
        &mut host,
    );
    assert_eq!(a_blocked.decision.action, PolicyAction::Deny);
    assert_eq!(a_blocked.decision.reason, RateReason::ActiveBan);

    // Entry B is NOT banned!
    let b_ok = limiter.check_pre_detection(
        &cfg,
        Some(&overlay),
        &rate_req(b"GET", b"/other", b"entry-b", ip, WafMode::Deny),
        &mut host,
    );
    assert!(b_ok.decision.is_allowed());
}

#[test]
fn post_waf_violation_adaptive_ban_auto_bans_repeat_attackers() {
    let cfg = decode_config(
        br#"{"mode":"deny","adaptive_ban":{
            "enabled":true,
            "window_sec":60,
            "violation_threshold":3,
            "ban_durations_sec":[120,600]
        }}"#,
    )
    .unwrap();
    let waf = WafEngine::new(&cfg);
    let mut scratch = EvalScratch::new_zeroed();
    let mut host = new_host_client(200_000_000_000);
    let mut limiter = RateLimitEngine::NEW;
    let attacker = b"198.51.100.99";

    for attempt in 1..=3 {
        let req_rate = rate_req(b"GET", b"/search", b"site-1", attacker, WafMode::Deny);
        let pre = limiter.check_pre_detection(&cfg, None, &req_rate, &mut host);
        assert!(
            pre.decision.is_allowed(),
            "attempt {attempt} not yet banned"
        );

        let req_ctx = RequestContext {
            method: b"GET",
            path: b"/search",
            query: b"q=1 UNION SELECT password FROM users",
            headers: b"host: example.com",
            host: b"example.com",
            entry_id: b"site-1",
            trusted_source: TrustedSource {
                authenticated: true,
                address: attacker,
            },
            body: BodyWindow::Complete(b""),
        };
        let eval = waf.evaluate_request(&req_ctx, None, &mut scratch);
        assert_eq!(eval.action, PolicyAction::Deny);

        let outcome =
            limiter.record_post_detection_violation(&cfg, &req_rate, &eval, pre.now_ns, &mut host);
        if attempt < 3 {
            assert_eq!(outcome, AdaptiveBanOutcome::Recorded);
            assert!(host.transport_mut().ban_keys().is_empty());
        } else {
            match outcome {
                AdaptiveBanOutcome::Banned {
                    tier,
                    ban_sec,
                    total_score,
                } => {
                    assert_eq!(tier, 1);
                    assert_eq!(ban_sec, 120);
                    assert!(total_score > 0);
                }
                other => panic!("expected Banned on 3rd attack, got {other:?}"),
            }
        }
    }

    // Subsequent benign request is immediately blocked by Step 1 with 429 + Retry-After=120
    let benign_blocked = limiter.check_pre_detection(
        &cfg,
        None,
        &rate_req(b"GET", b"/index.html", b"site-1", attacker, WafMode::Deny),
        &mut host,
    );
    assert_eq!(benign_blocked.decision.action, PolicyAction::Deny);
    assert_eq!(benign_blocked.decision.status_code, 429);
    assert_eq!(benign_blocked.decision.reason, RateReason::ActiveBan);
    assert_eq!(benign_blocked.decision.category, "adaptive_ban");
    assert_eq!(benign_blocked.decision.retry_after_sec, 120);

    // Other clients remain unaffected
    let innocent = limiter.check_pre_detection(
        &cfg,
        None,
        &rate_req(
            b"GET",
            b"/index.html",
            b"site-1",
            b"198.51.100.100",
            WafMode::Deny,
        ),
        &mut host,
    );
    assert!(innocent.decision.is_allowed());

    // After TTL expiry (121s), attacker recovers
    host.transport_mut().advance_sec(121);
    let recovered = limiter.check_pre_detection(
        &cfg,
        None,
        &rate_req(b"GET", b"/index.html", b"site-1", attacker, WafMode::Deny),
        &mut host,
    );
    assert!(recovered.decision.is_allowed());
}

#[test]
fn waf_key_prefix_isolation() {
    let cfg = decode_config(
        br#"{"mode":"deny","rate_rules":[
            {"id":"r-mix","path_prefix":"/api","qps":1,"burst":1,"global_qps":5,"global_burst":5,"penalty_factor":200,"ban_durations_sec":[30]}
        ],"adaptive_ban":{"enabled":true,"window_sec":60,"violation_threshold":2,"ban_durations_sec":[60]}}"#,
    )
    .unwrap();
    let waf = WafEngine::new(&cfg);
    let mut scratch = EvalScratch::new_zeroed();
    let mut host = new_host_client(10_000_000_000);
    let mut limiter = RateLimitEngine::NEW;
    let ip = b"2001:db8::1";

    // Exercise pre-detection (ban check, dyn check, source GCRA, global GCRA, escalation)
    for _ in 0..3 {
        let _ = limiter.check_pre_detection(
            &cfg,
            None,
            &rate_req(b"POST", b"/api/test", b"entry-1", ip, WafMode::Deny),
            &mut host,
        );
    }

    // Exercise post-detection violation counter
    let req_ctx = RequestContext {
        method: b"GET",
        path: b"/../../etc/passwd",
        query: b"",
        headers: b"",
        host: b"",
        entry_id: b"entry-1",
        trusted_source: TrustedSource {
            authenticated: true,
            address: ip,
        },
        body: BodyWindow::Complete(b""),
    };
    let eval = waf.evaluate_request(&req_ctx, None, &mut scratch);
    let _ = limiter.record_post_detection_violation(
        &cfg,
        &rate_req(b"GET", b"/../../etc/passwd", b"entry-1", ip, WafMode::Deny),
        &eval,
        None,
        &mut host,
    );

    assert!(!host.transport().keys_touched.is_empty());
    for key in &host.transport().keys_touched {
        assert!(
            key.starts_with("waf:ban:")
                || key.starts_with("waf:rl:")
                || key.starts_with("waf:dyn:")
                || key.starts_with("waf:vio:"),
            "key {key:?} violates strict waf: namespace"
        );
        assert!(
            !key.starts_with("rl:"),
            "key {key:?} must never collide with rate-limit plugin rl: prefix"
        );
        assert!(key.len() <= 256);
        assert!(key.is_ascii());
        assert!(!key.contains(' ') && !key.contains('\n') && !key.contains('\t'));
    }
}

#[test]
fn monotonic_clock_regression_and_capacity_exhaustion_fail_closed() {
    let cfg = decode_config(
        br#"{"mode":"deny","rate_rules":[{"id":"r1","path_prefix":"/api","qps":10,"burst":10}]}"#,
    )
    .unwrap();
    let mut host = new_host_client(50_000_000_000);
    let mut limiter = RateLimitEngine::NEW;

    // Seed last_now_ns = 50s
    let ok = limiter.check_pre_detection(
        &cfg,
        None,
        &rate_req(b"GET", b"/api/a", b"", b"192.0.2.1", WafMode::Deny),
        &mut host,
    );
    assert!(ok.decision.is_allowed());

    // Regress clock to 49s -> fail closed (Deny 429 in Deny mode, Observe in Observe mode)
    host.transport_mut().now_ns = 49_000_000_000;
    let regressed_deny = limiter.check_pre_detection(
        &cfg,
        None,
        &rate_req(b"GET", b"/api/a", b"", b"192.0.2.1", WafMode::Deny),
        &mut host,
    );
    assert_eq!(regressed_deny.decision.action, PolicyAction::Deny);
    assert_eq!(regressed_deny.decision.status_code, 429);
    assert_eq!(regressed_deny.decision.reason, RateReason::ClockRegressed);

    let regressed_obs = limiter.check_pre_detection(
        &cfg,
        None,
        &rate_req(b"GET", b"/api/a", b"", b"192.0.2.1", WafMode::Observe),
        &mut host,
    );
    assert_eq!(regressed_obs.decision.action, PolicyAction::Observe);
    assert_eq!(regressed_obs.decision.status_code, 0);
    assert_eq!(regressed_obs.decision.reason, RateReason::ClockRegressed);

    // Restore monotonic clock, exhaust state capacity (max_keys = 1, already 1 key in map)
    host.transport_mut().now_ns = 51_000_000_000;
    host.transport_mut().max_keys = 1;
    let exhausted_deny = limiter.check_pre_detection(
        &cfg,
        None,
        &rate_req(b"GET", b"/api/a", b"", b"192.0.2.2", WafMode::Deny),
        &mut host,
    );
    assert_eq!(exhausted_deny.decision.action, PolicyAction::Deny);
    assert_eq!(exhausted_deny.decision.status_code, 429);
    assert_eq!(
        exhausted_deny.decision.reason,
        RateReason::StateCapacityExhausted
    );

    let exhausted_obs = limiter.check_pre_detection(
        &cfg,
        None,
        &rate_req(b"GET", b"/api/a", b"", b"192.0.2.2", WafMode::Observe),
        &mut host,
    );
    assert_eq!(exhausted_obs.decision.action, PolicyAction::Observe);
    assert_eq!(exhausted_obs.decision.status_code, 0);
    assert_eq!(
        exhausted_obs.decision.reason,
        RateReason::StateCapacityExhausted
    );

    // Generic host unavailable error -> fails closed
    host.transport_mut().max_keys = 1024;
    host.transport_mut().force_error = Some(AbiStatus::Unavailable);
    let err_deny = limiter.check_pre_detection(
        &cfg,
        None,
        &rate_req(b"GET", b"/api/a", b"", b"192.0.2.3", WafMode::Deny),
        &mut host,
    );
    assert_eq!(err_deny.decision.action, PolicyAction::Deny);
    assert_eq!(err_deny.decision.status_code, 429);
    assert_eq!(err_deny.decision.reason, RateReason::StateError);
}

#[test]
fn observe_mode_rate_limit_reports_without_blocking() {
    let cfg = decode_config(
        br#"{"mode":"observe","rate_rules":[
            {"id":"obs-qps","path_prefix":"/api","qps":1,"burst":1,"ban_durations_sec":[60]}
        ],"adaptive_ban":{"enabled":true,"window_sec":60,"violation_threshold":1,"ban_durations_sec":[60]}}"#,
    )
    .unwrap();
    let mut host = new_host_client(10_000_000_000);
    let mut limiter = RateLimitEngine::NEW;
    let ip = b"192.0.2.42";

    // 1st allowed
    let r1 = limiter.check_pre_detection(
        &cfg,
        None,
        &rate_req(b"POST", b"/api/submit", b"", ip, WafMode::Observe),
        &mut host,
    );
    assert!(r1.decision.is_allowed());

    // 2nd breaches -> Observe (NOT Deny!), status_code = 0, NO ban installed
    let r2 = limiter.check_pre_detection(
        &cfg,
        None,
        &rate_req(b"POST", b"/api/submit", b"", ip, WafMode::Observe),
        &mut host,
    );
    assert_eq!(r2.decision.action, PolicyAction::Observe);
    assert_eq!(r2.decision.status_code, 0);
    assert_eq!(r2.decision.reason, RateReason::SourceRateLimited);
    assert_eq!(r2.decision.category, "ratelimit");
    assert!(host.transport_mut().ban_keys().is_empty());

    // Per-rule `action: "observe"` on a Deny instance also reports without blocking
    let cfg_rule_obs = decode_config(
        br#"{"mode":"deny","rate_rules":[{"id":"shadow-rl","path_prefix":"/shadow","qps":1,"burst":1,"action":"observe","ban_durations_sec":[60]}]}"#,
    )
    .unwrap();
    assert!(
        limiter
            .check_pre_detection(
                &cfg_rule_obs,
                None,
                &rate_req(b"GET", b"/shadow/x", b"", ip, WafMode::Deny),
                &mut host,
            )
            .decision
            .is_allowed()
    );
    let shadow = limiter.check_pre_detection(
        &cfg_rule_obs,
        None,
        &rate_req(b"GET", b"/shadow/x", b"", ip, WafMode::Deny),
        &mut host,
    );
    assert_eq!(shadow.decision.action, PolicyAction::Observe);
    assert_eq!(shadow.decision.status_code, 0);
    assert!(host.transport_mut().ban_keys().is_empty());

    // Adaptive ban in Observe mode records `Observed` without installing a blocking ban
    let waf = WafEngine::new(&cfg);
    let mut scratch = EvalScratch::new_zeroed();
    let eval = waf.evaluate_request(
        &RequestContext {
            method: b"GET",
            path: b"/etc/passwd",
            query: b"",
            headers: b"",
            host: b"",
            entry_id: b"",
            trusted_source: TrustedSource {
                authenticated: true,
                address: ip,
            },
            body: BodyWindow::Complete(b""),
        },
        None,
        &mut scratch,
    );
    let ab_out = limiter.record_post_detection_violation(
        &cfg,
        &rate_req(b"GET", b"/etc/passwd", b"", ip, WafMode::Observe),
        &eval,
        None,
        &mut host,
    );
    assert!(matches!(ab_out, AdaptiveBanOutcome::Observed { .. }));
    assert!(host.transport_mut().ban_keys().is_empty());
}

#[test]
fn structured_event_json_contains_all_expected_keys_and_escapes_safely() {
    let fields = EventPayloadFields {
        site: b"app.example.com",
        rule_id: b"managed-sqli-union",
        rule_ids: b"managed-sqli-union,managed-sqli-or-1equal",
        source_digest: compute_source_digest(b"198.51.100.10"),
        action: PolicyAction::Deny,
        reason: b"rule_matched",
        method: b"post",
        target: b"query",
        category: b"sqli",
        score: 10,
        matched_sample: b"q=\"union\\select\"\n\x01ok",
        request_id: b"req-12345",
        status_code: 403,
        retry_after: 0,
        block_message: b"Blocked by \"WAF\"",
    };
    let mut buf = [0_u8; MAX_EVENT_PAYLOAD_BYTES];
    let len = write_event_json(&fields, &mut buf).expect("event fits");
    assert!(len <= MAX_EVENT_PAYLOAD_BYTES);
    let text = core::str::from_utf8(&buf[..len]).expect("valid utf-8");

    for expected_key in [
        "\"site\":\"app.example.com\"",
        "\"rule_id\":\"managed-sqli-union\"",
        "\"rule_ids\":\"managed-sqli-union,managed-sqli-or-1equal\"",
        "\"digest\":\"",
        "\"disposition\":\"deny\"",
        "\"reason\":\"rule_matched\"",
        "\"method\":\"POST\"",
        "\"target\":\"query\"",
        "\"category\":\"sqli\"",
        "\"score\":10",
        "\"matched_sample\":\"q=\\\"union\\\\select\\\" ok\"",
        "\"request_id\":\"req-12345\"",
        "\"status_code\":403",
        "\"retry_after\":0",
        "\"block_message\":\"Blocked by \\\"WAF\\\"\"",
    ] {
        assert!(
            text.contains(expected_key),
            "missing {expected_key} in {text}"
        );
    }

    // Observe event must not emit block_message
    let obs_fields = EventPayloadFields {
        action: PolicyAction::Observe,
        status_code: 0,
        retry_after: 0,
        ..fields
    };
    let obs_len = write_event_json(&obs_fields, &mut buf).expect("observe event fits");
    let obs_text = core::str::from_utf8(&buf[..obs_len]).unwrap();
    assert!(obs_text.contains("\"disposition\":\"observe\""));
    assert!(obs_text.contains("\"block_message\":\"\""));
}

#[test]
fn observe_only_rules_on_deny_instance_never_trigger_adaptive_ban() {
    let cfg = decode_config(
        br#"{
            "mode":"deny",
            "rule_overrides":{"managed-sqli-union":{"mode":"observe"}},
            "custom_rules":[{
                "id":"shadow-probe",
                "action":"observe",
                "conditions":[{"field":"path","op":"contains","value":"/shadow-probe"}]
            }],
            "adaptive_ban":{
                "enabled":true,
                "window_sec":60,
                "violation_threshold":1,
                "score_threshold":1,
                "ban_durations_sec":[60]
            }
        }"#,
    )
    .unwrap();
    let waf = WafEngine::new(&cfg);
    let mut scratch = EvalScratch::new_zeroed();
    let mut host = new_host_client(300_000_000_000);
    let mut limiter = RateLimitEngine::NEW;
    let ip = b"198.51.100.88";

    // 1. Custom rule with `action: "observe"` on a Deny instance must NEVER trigger adaptive_ban
    for _ in 0..3 {
        let req_ctx = RequestContext {
            method: b"GET",
            path: b"/shadow-probe",
            query: b"",
            headers: b"",
            host: b"",
            entry_id: b"site-1",
            trusted_source: TrustedSource {
                authenticated: true,
                address: ip,
            },
            body: BodyWindow::Complete(b""),
        };
        let eval = waf.evaluate_request(&req_ctx, None, &mut scratch);
        assert_eq!(eval.action, PolicyAction::Observe);
        let outcome = limiter.record_post_detection_violation(
            &cfg,
            &rate_req(b"GET", b"/shadow-probe", b"site-1", ip, WafMode::Deny),
            &eval,
            None,
            &mut host,
        );
        assert_eq!(outcome, AdaptiveBanOutcome::Skipped);
    }

    // 2. Managed rule overridden to `mode: "observe"` on a Deny instance must NEVER trigger adaptive_ban
    for _ in 0..3 {
        let req_ctx = RequestContext {
            method: b"GET",
            path: b"/search",
            query: b"q=union select password",
            headers: b"",
            host: b"",
            entry_id: b"site-1",
            trusted_source: TrustedSource {
                authenticated: true,
                address: ip,
            },
            body: BodyWindow::Complete(b""),
        };
        let eval = waf.evaluate_request(&req_ctx, None, &mut scratch);
        assert_eq!(eval.action, PolicyAction::Observe);
        let outcome = limiter.record_post_detection_violation(
            &cfg,
            &rate_req(b"GET", b"/search", b"site-1", ip, WafMode::Deny),
            &eval,
            None,
            &mut host,
        );
        assert_eq!(outcome, AdaptiveBanOutcome::Skipped);
    }

    assert!(
        host.transport_mut().ban_keys().is_empty(),
        "observe-only rules on Deny instance must never install waf:ban:"
    );
    assert_eq!(
        host.transport().total_calls(),
        0,
        "skipped observe-only rules must not perform state mutations"
    );
}

#[test]
fn max_length_rate_and_dyn_keys_never_truncate_or_collide() {
    let max_rule_id = "r".to_string() + &"a".repeat(47); // 48B
    let max_entry_id = "e".to_string() + &"b".repeat(47); // 48B
    let src_prefix = "s".repeat(63);
    let src_a = format!("{src_prefix}1"); // 64B
    let src_b = format!("{src_prefix}2"); // 64B (differs only in 64th byte!)
    assert_eq!(max_rule_id.len(), 48);
    assert_eq!(max_entry_id.len(), 48);
    assert_eq!(src_a.len(), 64);
    assert_eq!(src_b.len(), 64);

    let cfg_json = format!(
        r#"{{"mode":"deny","rate_rules":[{{"id":"{max_rule_id}","entry_id":"{max_entry_id}","path_prefix":"/api","qps":1,"burst":1,"penalty_factor":200}}]}}"#
    );
    let cfg = decode_config(cfg_json.as_bytes()).unwrap();
    let mut host = new_host_client(10_000_000_000);
    let mut limiter = RateLimitEngine::NEW;

    // Source A: 1st allowed, 2nd breaches and writes 170B `waf:dyn:` key
    let r1 = limiter.check_pre_detection(
        &cfg,
        None,
        &rate_req(
            b"GET",
            b"/api/x",
            max_entry_id.as_bytes(),
            src_a.as_bytes(),
            WafMode::Deny,
        ),
        &mut host,
    );
    assert!(r1.decision.is_allowed());
    let r2 = limiter.check_pre_detection(
        &cfg,
        None,
        &rate_req(
            b"GET",
            b"/api/x",
            max_entry_id.as_bytes(),
            src_a.as_bytes(),
            WafMode::Deny,
        ),
        &mut host,
    );
    assert_eq!(r2.decision.action, PolicyAction::Deny);

    // Source B (differs only at byte 64!) must NOT collide with Source A's bucket!
    let r_b = limiter.check_pre_detection(
        &cfg,
        None,
        &rate_req(
            b"GET",
            b"/api/x",
            max_entry_id.as_bytes(),
            src_b.as_bytes(),
            WafMode::Deny,
        ),
        &mut host,
    );
    assert!(
        r_b.decision.is_allowed(),
        "distinct 64B source suffix must map to a distinct key"
    );

    let want_rl_a = format!("waf:rl:{max_rule_id}:{max_entry_id}:{src_a}");
    let want_rl_b = format!("waf:rl:{max_rule_id}:{max_entry_id}:{src_b}");
    let want_dyn_a = format!("waf:dyn:{max_rule_id}:{max_entry_id}:{src_a}");
    assert_eq!(want_rl_a.len(), 169);
    assert_eq!(want_dyn_a.len(), 170);
    assert!(host.transport_mut().get_live(&want_rl_a).is_some());
    assert!(host.transport_mut().get_live(&want_rl_b).is_some());
    assert!(host.transport_mut().get_live(&want_dyn_a).is_some());
}

#[test]
fn event_json_escaping_preserves_ascii_after_invalid_utf8_prefix() {
    let fields = EventPayloadFields {
        site: b"demo.example.com",
        rule_id: b"managed-sqli-union",
        rule_ids: b"managed-sqli-union",
        source_digest: compute_source_digest(b"198.51.100.10"),
        action: PolicyAction::Deny,
        reason: b"rule_matched",
        method: b"POST",
        target: b"body",
        category: b"sqli",
        score: 8,
        matched_sample: b"\xff\xfeUNION SELECT \"admin\"\\x\x80tail",
        request_id: b"req-utf8",
        status_code: 403,
        retry_after: 0,
        block_message: b"",
    };
    let mut buf = [0_u8; MAX_EVENT_PAYLOAD_BYTES];
    let len = write_event_json(&fields, &mut buf).expect("event fits");
    let text = core::str::from_utf8(&buf[..len]).expect("output must be valid utf-8");
    assert!(
        text.contains(r#""matched_sample":"??UNION SELECT \"admin\"\\x?tail""#),
        "unexpected escaped sample in {text}"
    );
}

#[test]
fn subthreshold_observe_group_override_never_contributes_to_deny_adaptive_ban() {
    let cfg = decode_config(
        br#"{
            "mode":"deny",
            "anomaly_threshold":8,
            "rule_group_overrides":{"sensitive_file":"observe"},
            "adaptive_ban":{
                "enabled":true,
                "window_sec":60,
                "score_threshold":6,
                "ban_durations_sec":[60]
            }
        }"#,
    )
    .unwrap();
    let waf = WafEngine::new(&cfg);
    let mut scratch = EvalScratch::new_zeroed();
    let mut host = new_host_client(400_000_000_000);
    let mut limiter = RateLimitEngine::NEW;
    let ip_obs_only = b"198.51.100.120";

    // 1. Repeated sub-threshold hits against observe-overridden `sensitive_file` group
    // (`managed-sensitive-actuator`, score=3 < threshold=8 -> Allow, deny_score=0)
    // must NEVER write `waf:vio:` or `waf:ban:`.
    for _ in 0..5 {
        let req_ctx = RequestContext {
            method: b"GET",
            path: b"/actuator/env",
            query: b"",
            headers: b"",
            host: b"",
            entry_id: b"site-1",
            trusted_source: TrustedSource {
                authenticated: true,
                address: ip_obs_only,
            },
            body: BodyWindow::Complete(b""),
        };
        let eval = waf.evaluate_request(&req_ctx, None, &mut scratch);
        assert_eq!(eval.action, PolicyAction::Allow);
        assert_eq!(eval.score(), 3);
        assert_eq!(eval.deny_score(), 0);

        let outcome = limiter.record_post_detection_violation(
            &cfg,
            &rate_req(
                b"GET",
                b"/actuator/env",
                b"site-1",
                ip_obs_only,
                WafMode::Deny,
            ),
            &eval,
            None,
            &mut host,
        );
        assert_eq!(outcome, AdaptiveBanOutcome::Skipped);
    }
    assert_eq!(
        host.transport().total_calls(),
        0,
        "sub-threshold observe-overridden hits must cause zero state calls"
    );
    assert!(host.transport_mut().ban_keys().is_empty());

    // 2. Mixed request hitting BOTH observe-overridden `sensitive_file` (score=3, deny_score=0)
    // AND deny-eligible `sqli` (`managed-sqli-select-from`, score=3, deny_score=3):
    // Total score is 6 (< anomaly_threshold 8 -> Allow), but ONLY deny_score=3 contributes!
    let ip_mixed = b"198.51.100.121";
    let mixed_ctx = RequestContext {
        method: b"GET",
        path: b"/actuator/env",
        query: b"q=select id from users",
        headers: b"",
        host: b"",
        entry_id: b"site-1",
        trusted_source: TrustedSource {
            authenticated: true,
            address: ip_mixed,
        },
        body: BodyWindow::Complete(b""),
    };
    let eval1 = waf.evaluate_request(&mixed_ctx, None, &mut scratch);
    assert_eq!(eval1.action, PolicyAction::Allow);
    assert_eq!(eval1.score(), 6);
    assert_eq!(eval1.deny_score(), 3);

    // 1st mixed request accumulates only deny_score=3 (< score_threshold=6 -> Recorded, NOT banned!)
    let out1 = limiter.record_post_detection_violation(
        &cfg,
        &rate_req(b"GET", b"/actuator/env", b"site-1", ip_mixed, WafMode::Deny),
        &eval1,
        None,
        &mut host,
    );
    assert_eq!(out1, AdaptiveBanOutcome::Recorded);
    assert!(host.transport_mut().ban_keys().is_empty());

    // 2nd mixed request adds another deny_score=3 -> cumulative deny_score=6 >= 6 -> Banned!
    let out2 = limiter.record_post_detection_violation(
        &cfg,
        &rate_req(b"GET", b"/actuator/env", b"site-1", ip_mixed, WafMode::Deny),
        &eval1,
        None,
        &mut host,
    );
    assert_eq!(
        out2,
        AdaptiveBanOutcome::Banned {
            tier: 1,
            ban_sec: 60,
            total_score: 6,
        }
    );
    assert_eq!(
        host.transport_mut().ban_keys(),
        vec!["waf:ban:global:198.51.100.121".to_string()]
    );
}
