use nre_policy_guest::PolicyAction;
use sakullla_waf::{
    BodyWindow, ConfigDecodeError, ConfigError, CustomRule, DecisionReason, EntryOverlay,
    Exclusion, NormalizedRequest, Target, TrustedSource, WafConfig, WafEngine, WafMode,
    decode_config, decode_entry_overlay, prepare_config,
};

fn request<'a>(path: &'a [u8], query: &'a [u8], body: BodyWindow<'a>) -> NormalizedRequest<'a> {
    request_parts(path, query, b"content-type: application/json", body)
}

fn request_parts<'a>(
    path: &'a [u8],
    query: &'a [u8],
    headers: &'a [u8],
    body: BodyWindow<'a>,
) -> NormalizedRequest<'a> {
    NormalizedRequest {
        path,
        query,
        headers,
        trusted_source: TrustedSource {
            authenticated: true,
            address: b"192.0.2.10",
        },
        body,
    }
}

fn observe_engine() -> sakullla_waf::PreparedConfig {
    decode_config(br#"{}"#).unwrap()
}

fn deny_engine() -> sakullla_waf::PreparedConfig {
    decode_config(br#"{"default_mode":"deny"}"#).unwrap()
}

#[test]
fn artifact_config_decoder_is_exact_and_prepares_rules() {
    let config = decode_config(
        br#"{"default_mode":"deny","custom_rules":[{"id":"observe-probe","conditions":[{"field":"path","operator":"contains","value":"observe"}]}],"exclusions":[{"rule_id":"observe-probe","path_prefix":"/allowed"}]}"#,
    )
    .unwrap();
    let engine = WafEngine::new(&config);
    assert_eq!(
        engine
            .evaluate(request(b"/observe", b"", BodyWindow::Complete(b"")))
            .action,
        PolicyAction::Deny
    );
    assert_eq!(
        engine
            .evaluate(request(b"/allowed/observe", b"", BodyWindow::Complete(b"")))
            .action,
        PolicyAction::Allow
    );
    for invalid in [
        br#"{"default_mode":"deny","unknown":true}"#.as_slice(),
        br#"{"default_mode":"deny","default_mode":"observe"}"#.as_slice(),
        br#"{"default_mode":"block"}"#.as_slice(),
        br#"{"default_mode":"deny","custom_rules":[{"id":"x","conditions":[]}]}"#.as_slice(),
    ] {
        assert!(decode_config(invalid).is_err(), "accepted {invalid:?}");
    }
}

#[test]
fn default_config_observes_without_blocking() {
    let config = observe_engine();
    let result =
        WafEngine::new(&config).evaluate(request(b"/../../secret", b"", BodyWindow::Complete(b"")));
    assert_eq!(result.action, PolicyAction::Observe);
    assert_eq!(result.status_code, 0);
    assert_eq!(result.reason, DecisionReason::RuleMatched);
    assert_eq!(result.rule_id(), b"managed-path-traversal");
}

#[test]
fn managed_rule_denies_with_403() {
    let config = deny_engine();
    let result =
        WafEngine::new(&config).evaluate(request(b"/../../secret", b"", BodyWindow::Complete(b"")));
    assert_eq!(result.action, PolicyAction::Deny);
    assert_eq!(result.status_code, 403);
    assert_eq!(result.reason, DecisionReason::RuleMatched);
    assert_eq!(result.rule_id(), b"managed-path-traversal");
}

#[test]
fn observe_reports_without_blocking() {
    let config = prepare_config(WafConfig {
        mode: WafMode::Observe,
        custom_rules: &[],
        exclusions: &[],
    })
    .unwrap();
    let result = WafEngine::new(&config).evaluate(request(
        b"/",
        b"q=UNION SELECT password",
        BodyWindow::Complete(b""),
    ));
    assert_eq!(result.action, PolicyAction::Observe);
    assert_eq!(result.status_code, 0);
    assert_eq!(result.rule_id(), b"managed-sqli-union");
}

#[test]
fn overlay_mode_overrides_instance_default() {
    let observe = observe_engine();
    let denied = WafEngine::new(&observe.with_mode(WafMode::Deny)).evaluate(request(
        b"/etc/passwd",
        b"",
        BodyWindow::Complete(b""),
    ));
    assert_eq!(denied.action, PolicyAction::Deny);
    assert_eq!(denied.status_code, 403);
    assert_eq!(denied.rule_id(), b"managed-path-etc-passwd");

    let instance_deny = deny_engine();
    let observed = WafEngine::new(&instance_deny.with_mode(WafMode::Observe)).evaluate(request(
        b"/etc/passwd",
        b"",
        BodyWindow::Complete(b""),
    ));
    assert_eq!(observed.action, PolicyAction::Observe);
    assert_eq!(observed.status_code, 0);
}

#[test]
fn overlay_decoder_accepts_empty_modes_and_rejects_removed_fields() {
    assert!(decode_entry_overlay(b"").unwrap().is_none());
    assert!(decode_entry_overlay(b"null").unwrap().is_none());
    assert!(decode_entry_overlay(b"  ").unwrap().is_none());
    assert_eq!(decode_entry_overlay(b"{}").unwrap().unwrap().mode, None);
    assert_eq!(
        decode_entry_overlay(br#"{"mode":"observe"}"#)
            .unwrap()
            .unwrap()
            .mode,
        Some(WafMode::Observe)
    );
    assert_eq!(
        decode_entry_overlay(br#"{"mode":"deny"}"#)
            .unwrap()
            .unwrap()
            .mode,
        Some(WafMode::Deny)
    );
    assert_eq!(
        decode_entry_overlay(br#"{"mode":"off"}"#)
            .unwrap()
            .unwrap()
            .mode,
        Some(WafMode::Off)
    );
    for invalid in [
        br#"{"mode":"block"}"#.as_slice(),
        br#"{"mode":"deny","extra":true}"#.as_slice(),
        br#"{"truncated_body_action":"deny"}"#.as_slice(),
        br#"{"disabled_rules":["managed-path-etc-passwd"]}"#.as_slice(),
        br#"{"rule_overrides":{"managed-sqli-union":{"mode":"off"}}}"#.as_slice(),
        br#"{"exclusions":[{"rule_group":"sqli","path_prefix":"/trusted"}]}"#.as_slice(),
        br#"{"extra_exclusions":[{"rule_group":"sqli","path_prefix":"/trusted"}]}"#.as_slice(),
        br#"{"rate_rules":[{"id":"login-qps","path_prefix":"/login","qps":5,"burst":10}]}"#
            .as_slice(),
        br#"[]"#.as_slice(),
        br#"not-json"#.as_slice(),
    ] {
        assert!(
            decode_entry_overlay(invalid).is_err(),
            "accepted {invalid:?}"
        );
    }
}

#[test]
fn managed_rules_cover_traversal_injection_xss_and_dangerous_features() {
    let config = observe_engine();
    let engine = WafEngine::new(&config);
    let cases = [
        (
            request(b"/etc/passwd", b"", BodyWindow::Complete(b"")),
            &b"managed-path-etc-passwd"[..],
        ),
        (
            request(b"/%2e%2e/secret", b"", BodyWindow::Complete(b"")),
            &b"managed-path-encoded-dotdot"[..],
        ),
        (
            request(b"/", b"q=1 OR 1=1", BodyWindow::Complete(b"")),
            &b"managed-sqli-or-1equal"[..],
        ),
        (
            request(b"/", b"q=javascript:alert(1)", BodyWindow::Complete(b"")),
            &b"managed-xss-javascript"[..],
        ),
        (
            request_parts(b"/", b"", b"${jndi:ldap://evil}", BodyWindow::Complete(b"")),
            &b"managed-log4j-jndi"[..],
        ),
        (
            request(b"/", b"", BodyWindow::Complete(b"<iframe src=x>")),
            &b"managed-xss-iframe"[..],
        ),
        (
            request(b"/app/.git/config", b"", BodyWindow::Complete(b"")),
            &b"managed-git-config"[..],
        ),
    ];
    let mut ids = Vec::new();
    for (input, want) in cases {
        let result = engine.evaluate(input);
        assert_eq!(
            result.reason,
            DecisionReason::RuleMatched,
            "rule {}",
            core::str::from_utf8(want).unwrap()
        );
        assert_eq!(result.action, PolicyAction::Observe);
        assert_eq!(result.rule_id(), want);
        ids.push(result.rule_id().to_vec());
    }
    ids.sort();
    ids.dedup();
    assert!(ids.len() > 4, "managed coverage collapsed to {:?}", ids);
}

#[test]
fn corpus_managed_attacks_match_and_benign_is_clean() {
    let config = observe_engine();
    let engine = WafEngine::new(&config);
    let attacks = include_str!("../../../testing/corpus/waf/managed-attacks.txt");
    let mut matched = 0;
    for line in attacks.lines() {
        let line = line.trim();
        if line.is_empty() || line.starts_with('#') {
            continue;
        }
        let (kind, rest) = line.split_once(' ').expect("corpus target");
        let result = match kind {
            "PATH" => engine.evaluate(request(rest.as_bytes(), b"", BodyWindow::Complete(b""))),
            "QUERY" => engine.evaluate(request(b"/", rest.as_bytes(), BodyWindow::Complete(b""))),
            "HEADER" => engine.evaluate(request_parts(
                b"/",
                b"",
                rest.as_bytes(),
                BodyWindow::Complete(b""),
            )),
            "BODY" => engine.evaluate(request(b"/", b"", BodyWindow::Complete(rest.as_bytes()))),
            other => panic!("unknown corpus target {other}"),
        };
        assert_eq!(
            result.reason,
            DecisionReason::RuleMatched,
            "corpus line {line} was {}",
            result.reason.as_str()
        );
        assert_eq!(result.action, PolicyAction::Observe);
        matched += 1;
    }
    assert!(matched > 4, "corpus only exercised {matched} managed hits");

    let benign = include_str!("../../../testing/corpus/waf/benign.txt");
    assert!(benign.contains("/library?q=classic"));
    assert!(benign.contains("Union Station"));
    let clean = engine.evaluate(request(
        b"/library",
        b"q=classic",
        BodyWindow::Complete(br#"{"title":"Union Station"}"#),
    ));
    assert_eq!(clean.action, PolicyAction::Allow);
    assert_eq!(clean.reason, DecisionReason::Clean);
}

#[test]
fn custom_rule_and_exclusion_are_prepared() {
    let rules = [CustomRule {
        id: "private-probe",
        target: Target::Path,
        needle: b"/internal/probe",
    }];
    let exclusions = [Exclusion {
        rule_id: "private-probe",
        path_prefix: b"/internal/probe/allowed",
    }];
    let config = prepare_config(WafConfig {
        mode: WafMode::Deny,
        custom_rules: &rules,
        exclusions: &exclusions,
    })
    .unwrap();
    let engine = WafEngine::new(&config);
    assert_eq!(
        engine
            .evaluate(request(b"/internal/probe", b"", BodyWindow::Complete(b"")))
            .action,
        PolicyAction::Deny
    );
    assert_eq!(
        engine
            .evaluate(request(
                b"/internal/probe/allowed",
                b"",
                BodyWindow::Complete(b"")
            ))
            .action,
        PolicyAction::Allow
    );
}

#[test]
fn managed_exclusion_still_applies_to_expanded_rules() {
    let exclusions = [Exclusion {
        rule_id: "managed-path-etc-passwd",
        path_prefix: b"/etc/passwd",
    }];
    let config = prepare_config(WafConfig {
        mode: WafMode::Deny,
        custom_rules: &[],
        exclusions: &exclusions,
    })
    .unwrap();
    let engine = WafEngine::new(&config);
    assert_eq!(
        engine
            .evaluate(request(b"/etc/passwd", b"", BodyWindow::Complete(b"")))
            .action,
        PolicyAction::Allow
    );
    assert_eq!(
        engine
            .evaluate(request(
                b"/../../etc/passwd",
                b"",
                BodyWindow::Complete(b"")
            ))
            .action,
        PolicyAction::Deny
    );
}

#[test]
fn truncated_body_has_stable_visible_skip() {
    let config = prepare_config(WafConfig {
        mode: WafMode::Deny,
        custom_rules: &[],
        exclusions: &[],
    })
    .unwrap();
    let result = WafEngine::new(&config).evaluate(request(
        b"/upload",
        b"",
        BodyWindow::Truncated(b"prefix"),
    ));
    assert_eq!(result.action, PolicyAction::Observe);
    assert_eq!(result.reason, DecisionReason::BodyWindowSkipped);
}

#[test]
fn unauthenticated_source_fails_closed_to_visible_observe() {
    let config = deny_engine().with_mode(WafMode::Deny);
    let mut input = request(b"/", b"", BodyWindow::Complete(b""));
    input.trusted_source.authenticated = false;
    let result = WafEngine::new(&config).evaluate(input);
    assert_eq!(result.action, PolicyAction::Observe);
    assert_eq!(result.reason, DecisionReason::TrustedSourceUnavailable);
}

#[test]
fn event_contains_digest_not_sensitive_request_material() {
    let config = deny_engine();
    let result = WafEngine::new(&config).evaluate(request(
        b"/../../secret",
        b"token=secret",
        BodyWindow::Complete(b"password"),
    ));
    let mut event = [0; 256];
    let length = result.write_event("site-a", &mut event).unwrap();
    let event = &event[..length];
    assert!(event.starts_with(b"site-a|managed-path-traversal|"));
    assert!(
        event
            .windows(b"|deny|".len())
            .any(|value| value == b"|deny|")
    );
    assert!(
        !event
            .windows(b"secret".len())
            .any(|value| value == b"secret")
    );
    assert!(
        !event
            .windows(b"password".len())
            .any(|value| value == b"password")
    );
    assert!(
        !event
            .windows(b"192.0.2.10".len())
            .any(|value| value == b"192.0.2.10")
    );
    assert!(
        !event
            .windows(b"/../../".len())
            .any(|value| value == b"/../../")
    );
}

#[test]
fn invalid_and_unknown_config_is_rejected_at_prepare() {
    let duplicate = [
        CustomRule {
            id: "same",
            target: Target::Path,
            needle: b"aa",
        },
        CustomRule {
            id: "same",
            target: Target::Query,
            needle: b"bb",
        },
    ];
    assert!(matches!(
        prepare_config(WafConfig {
            mode: WafMode::Deny,
            custom_rules: &duplicate,
            exclusions: &[]
        }),
        Err(ConfigError::DuplicateRuleId)
    ));
    let exclusion = [Exclusion {
        rule_id: "not-present",
        path_prefix: b"/",
    }];
    assert!(matches!(
        prepare_config(WafConfig {
            mode: WafMode::Deny,
            custom_rules: &[],
            exclusions: &exclusion
        }),
        Err(ConfigError::UnknownExcludedRule)
    ));
}

#[test]
fn custom_rule_needles_are_pre_lowercased_and_match_case_insensitively() {
    let rules = [
        CustomRule {
            id: "mixed-path",
            target: Target::Path,
            needle: b"/Admin/Secret-Panel",
        },
        CustomRule {
            id: "mixed-body",
            target: Target::Body,
            needle: b"DangerToken",
        },
    ];
    let config = prepare_config(WafConfig {
        mode: WafMode::Deny,
        custom_rules: &rules,
        exclusions: &[],
    })
    .unwrap();
    let engine = WafEngine::new(&config);

    let path_hit = engine.evaluate(request(
        b"/admin/SECRET-panel/index",
        b"",
        BodyWindow::Complete(b""),
    ));
    assert_eq!(path_hit.action, PolicyAction::Deny);
    assert_eq!(path_hit.rule_id(), b"mixed-path");

    let body_hit = engine.evaluate(request(
        b"/ok",
        b"",
        BodyWindow::Complete(br#"{"note":"has DANGertoken inside"}"#),
    ));
    assert_eq!(body_hit.action, PolicyAction::Deny);
    assert_eq!(body_hit.rule_id(), b"mixed-body");
}

#[test]
fn split_non_body_and_body_evaluation_matches_full_engine_and_lazy_digest() {
    let rules = [CustomRule {
        id: "custom-body-rule",
        target: Target::Body,
        needle: b"ForbiddenPayload",
    }];
    let config = prepare_config(WafConfig {
        mode: WafMode::Observe,
        custom_rules: &rules,
        exclusions: &[],
    })
    .unwrap();
    let engine = WafEngine::new(&config);
    let mut path_scratch = [0_u8; 1024];
    let mut query_scratch = [0_u8; 1024];
    let mut headers_scratch = [0_u8; 2048];
    let mut body_scratch = [0_u8; 4088];

    // Pass 1 clean -> requests body inspection.
    let pass1 = engine.evaluate_non_body_with_mode(
        b"/api/upload",
        b"v=1",
        b"content-type: application/json",
        true,
        WafMode::Deny,
        &mut path_scratch,
        &mut query_scratch,
        &mut headers_scratch,
    );
    assert_eq!(pass1.reason, DecisionReason::BodyWindowSkipped);
    assert_eq!(pass1.source_digest, 0);

    // Pass 2 clean body -> Allow with lazy zero digest.
    let pass2_clean = engine.evaluate_body_with_mode(
        b"/api/upload",
        BodyWindow::Complete(br#"{"ok":true}"#),
        WafMode::Deny,
        &mut body_scratch,
    );
    assert_eq!(pass2_clean.action, PolicyAction::Allow);
    assert_eq!(pass2_clean.reason, DecisionReason::Clean);
    assert_eq!(pass2_clean.source_digest, 0);

    // Pass 2 custom body hit with Deny overlay override (without cloning config).
    let pass2_hit = engine.evaluate_body_with_mode(
        b"/api/upload",
        BodyWindow::Complete(b"prefix forbiddenpayload suffix"),
        WafMode::Deny,
        &mut body_scratch,
    );
    assert_eq!(pass2_hit.action, PolicyAction::Deny);
    assert_eq!(pass2_hit.status_code, 403);
    assert_eq!(pass2_hit.rule_id(), b"custom-body-rule");

    // Lazy write_event_with_source matches eager evaluate().write_event() byte-for-byte.
    let eager = WafEngine::new(&config.with_mode(WafMode::Deny)).evaluate(request(
        b"/api/upload",
        b"v=1",
        BodyWindow::Complete(b"prefix forbiddenpayload suffix"),
    ));
    let mut lazy_buf = [0_u8; 256];
    let mut eager_buf = [0_u8; 256];
    let lazy_len = pass2_hit
        .write_event_with_source("site-a", b"192.0.2.10", &mut lazy_buf)
        .unwrap();
    let eager_len = eager.write_event("site-a", &mut eager_buf).unwrap();
    assert_eq!(&lazy_buf[..lazy_len], &eager_buf[..eager_len]);

    // Truncated clean body -> visible skip.
    let pass2_trunc = engine.evaluate_body_with_mode(
        b"/api/upload",
        BodyWindow::Truncated(b"clean prefix"),
        WafMode::Deny,
        &mut body_scratch,
    );
    assert_eq!(pass2_trunc.action, PolicyAction::Observe);
    assert_eq!(pass2_trunc.reason, DecisionReason::BodyWindowSkipped);

    // Excluded body rules skip pass 2 completely.
    let excluded_cfg = decode_config(
        br#"{"default_mode":"deny","custom_rules":[{"id":"custom-body-rule","conditions":[{"field":"body","operator":"contains","value":"ForbiddenPayload"}]}],"exclusions":[{"rule_id":"*","path_prefix":"/skip-body"}]}"#,
    )
    .unwrap();
    let excluded_pass1 = WafEngine::new(&excluded_cfg).evaluate_non_body_with_mode(
        b"/skip-body/item",
        b"",
        b"",
        true,
        WafMode::Deny,
        &mut path_scratch,
        &mut query_scratch,
        &mut headers_scratch,
    );
    assert_eq!(excluded_pass1.action, PolicyAction::Allow);
    assert_eq!(excluded_pass1.reason, DecisionReason::Clean);
}

fn eval_http_ok(
    engine: &WafEngine<'_>,
    method: &[u8],
    path: &[u8],
    query: &[u8],
    headers: &[u8],
    host: &[u8],
    entry_id: &[u8],
    body: BodyWindow<'_>,
    overlay: &[u8],
) -> sakullla_waf::Evaluation {
    engine
        .evaluate_http(
            method,
            path,
            query,
            headers,
            host,
            entry_id,
            TrustedSource {
                authenticated: true,
                address: b"198.51.100.42",
            },
            body,
            overlay,
        )
        .unwrap()
}

#[test]
fn normalization_catches_evasions_and_bounds_bombs() {
    let config = decode_config(br#"{"default_mode":"deny"}"#).unwrap();
    let engine = WafEngine::new(&config);

    // Double URL-encoded SQLi + '+' as space.
    let res = eval_http_ok(
        &engine,
        b"GET",
        b"/search",
        b"q=1+UNION+%2553%2545%254c%2545%2543%2554+password",
        b"",
        b"example.test",
        b"entry-1",
        BodyWindow::Complete(b""),
        b"",
    );
    assert_eq!(res.action, PolicyAction::Deny);
    assert_eq!(res.category_str(), "sqli");

    // SQL inline comments `/**/` and MySQL conditional comments `/*!50000...*/`.
    let res_comment = eval_http_ok(
        &engine,
        b"GET",
        b"/search",
        b"q=1+/*!50000UNION*/+/**/+/*!50000SELECT*/+1",
        b"",
        b"example.test",
        b"entry-1",
        BodyWindow::Complete(b""),
        b"",
    );
    assert_eq!(res_comment.action, PolicyAction::Deny);
    assert_eq!(res_comment.rule_id(), b"managed-sqli-union");

    // HTML entity-encoded XSS in body.
    let res_html = eval_http_ok(
        &engine,
        b"POST",
        b"/comments",
        b"",
        b"content-type: text/html",
        b"example.test",
        b"entry-1",
        BodyWindow::Complete(b"&lt;script&gt;alert(1)&lt;/script&gt;"),
        b"",
    );
    assert_eq!(res_html.action, PolicyAction::Deny);
    assert_eq!(res_html.category_str(), "xss");

    // Hex/decimal HTML entity XSS.
    let res_hex = eval_http_ok(
        &engine,
        b"POST",
        b"/comments",
        b"",
        b"",
        b"example.test",
        b"entry-1",
        BodyWindow::Complete(b"&#x3c;script&#62;alert(1)"),
        b"",
    );
    assert_eq!(res_hex.action, PolicyAction::Deny);
    assert_eq!(res_hex.category_str(), "xss");

    // Path normalization: /a/./b/..//.env -> /a/.env caught by sensitive_file.
    let res_path = eval_http_ok(
        &engine,
        b"GET",
        b"/a/./b//../.env",
        b"",
        b"",
        b"example.test",
        b"entry-1",
        BodyWindow::Complete(b""),
        b"",
    );
    assert_eq!(res_path.action, PolicyAction::Deny);

    // Canonical path preview and query preview helpers.
    let mut out = [0_u8; 128];
    let n = sakullla_waf::PreparedConfig::normalize_path_preview(b"/foo//./bar\\../.env", &mut out);
    assert_eq!(&out[..n], b"/foo/.env");
    let qn = sakullla_waf::PreparedConfig::normalize_query_preview(
        b"/*!50000UNION*/+/**/SELECT+%253cscript%253e\0",
        &mut out,
    );
    assert_eq!(&out[..qn], b" union select <script>");

    // Malformed percent encoding & deep encoding bomb stay bounded without panic.
    let bomb = "%25".repeat(2048);
    let res_bomb = eval_http_ok(
        &engine,
        b"GET",
        b"/ok",
        bomb.as_bytes(),
        b"",
        b"example.test",
        b"entry-1",
        BodyWindow::Complete(b""),
        b"",
    );
    assert_eq!(res_bomb.action, PolicyAction::Allow);
}

#[test]
fn all_ten_managed_categories_and_body_detection_with_benign_sanity() {
    assert!(sakullla_waf::PreparedConfig::managed_rule_count() >= 100);
    let config = decode_config(br#"{"default_mode":"deny","profile":"balanced"}"#).unwrap();
    let engine = WafEngine::new(&config);

    // All 10 categories (including POST/PUT/PATCH body payloads for all 7 body-applicable categories).
    let attack_cases: &[(&[u8], &[u8], &[u8], &[u8], &[u8], &str)] = &[
        // (method, path, query, headers, body, expected_category)
        (b"POST", b"/api/query", b"", b"content-type: application/json", br#"{"q":"1 UNION SELECT username FROM users"}"#, "sqli"),
        (b"POST", b"/api/post", b"", b"content-type: application/json", br#"{"bio":"<script>alert(1)</script>"}"#, "xss"),
        (b"PUT", b"/api/hook", b"", b"content-type: application/json", br#"{"cmd":"ok; whoami"}"#, "rce"),
        (b"PATCH", b"/api/file", b"", b"content-type: application/json", br#"{"path":"../../../../etc/passwd"}"#, "lfi"),
        (b"POST", b"/api/fetch", b"", b"content-type: application/json", br#"{"url":"http://169.254.169.254/latest/meta-data/"}"#, "ssrf"),
        (b"POST", b"/api/xml", b"", b"content-type: application/xml", br#"<?xml version="1.0"?><!DOCTYPE foo [<!ENTITY xxe SYSTEM "http://evil.example/dtd">]><foo>&xxe;</foo>"#, "xxe"),
        (b"POST", b"/api/render", b"", b"content-type: application/json", br#"{"tpl":"{{7*7}} {{''.__class__.__mro__}}"}"#, "ssti"),
        (b"GET", b"/.env.production", b"", b"host: app.example.test", b"", "sensitive_file"),
        (b"GET", b"/", b"", b"user-agent: sqlmap/1.7.8#stable", b"", "scanner_ua"),
        (b"TRACE", b"/", b"", b"host: app.example.test", b"", "protocol_anomaly"),
    ];

    for (method, path, query, headers, body, want_cat) in attack_cases {
        let ev = eval_http_ok(
            &engine,
            method,
            path,
            query,
            headers,
            b"app.example.test",
            b"entry-1",
            BodyWindow::Complete(body),
            b"",
        );
        assert_eq!(
            ev.action,
            PolicyAction::Deny,
            "expected deny for category {want_cat}, got {:?}",
            ev.reason
        );
        assert_eq!(
            ev.category_str(),
            *want_cat,
            "wrong category for {want_cat}"
        );
        assert!(ev.score() >= 5);
    }

    // Benign sanity checks: normal API JSON, search queries, and Emby media playback traffic.
    let benign_cases: &[(&[u8], &[u8], &[u8], &[u8], &[u8])] = &[
        (
            b"GET",
            b"/Items/4291/PlaybackInfo",
            b"UserId=abc123&StartTimeTicks=0&IsPlayback=true",
            b"host: media.example.test:8096\nuser-agent: Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7)",
            b"",
        ),
        (
            b"POST",
            b"/api/v1/articles",
            b"lang=zh-CN",
            b"content-type: application/json\nuser-agent: Mozilla/5.0",
            br#"{"title":"Union Station Review","body":"Great coffee and clean architecture!"}"#,
        ),
        (
            b"GET",
            b"/Videos/9912/stream.mkv",
            b"Static=true&MediaSourceId=9912",
            b"host: emby.local\nrange: bytes=0-65535",
            b"",
        ),
    ];

    for (method, path, query, headers, body) in benign_cases {
        let ev = eval_http_ok(
            &engine,
            method,
            path,
            query,
            headers,
            b"media.example.test",
            b"entry-media",
            BodyWindow::Complete(body),
            b"",
        );
        assert_eq!(
            ev.action,
            PolicyAction::Allow,
            "false positive on {:?}: rule={:?} sample={:?}",
            core::str::from_utf8(path),
            core::str::from_utf8(ev.rule_id()),
            core::str::from_utf8(ev.matched_sample())
        );
        assert_eq!(ev.score(), 0);
    }
}

#[test]
fn profiles_anomaly_scoring_and_overrides_work_deterministically() {
    // 1. Single medium rule (score=3: `select name from users`) passes in balanced (threshold=5)
    //    and relaxed (threshold=8), but triggers in strict (threshold=3)!
    let relaxed = decode_config(br#"{"default_mode":"deny","profile":"relaxed"}"#).unwrap();
    let balanced = decode_config(br#"{"default_mode":"deny","profile":"balanced"}"#).unwrap();
    let strict = decode_config(br#"{"default_mode":"deny","profile":"strict"}"#).unwrap();

    let single_medium_q = b"q=select+name+from+users";
    assert_eq!(
        eval_http_ok(
            &WafEngine::new(&relaxed),
            b"GET",
            b"/s",
            single_medium_q,
            b"",
            b"",
            b"",
            BodyWindow::Complete(b""),
            b""
        )
        .action,
        PolicyAction::Allow
    );
    let bal_single = eval_http_ok(
        &WafEngine::new(&balanced),
        b"GET",
        b"/s",
        single_medium_q,
        b"",
        b"",
        b"",
        BodyWindow::Complete(b""),
        b"",
    );
    assert_eq!(bal_single.action, PolicyAction::Allow);
    assert_eq!(bal_single.score(), 3);

    let strict_single = eval_http_ok(
        &WafEngine::new(&strict),
        b"GET",
        b"/s",
        single_medium_q,
        b"",
        b"",
        b"",
        BodyWindow::Complete(b""),
        b"",
    );
    assert_eq!(strict_single.action, PolicyAction::Deny);
    assert_eq!(strict_single.score(), 3);

    // 2. Anomaly score accumulation in balanced mode: two medium rules (3 + 3 = 6 >= 5) trigger Deny!
    let combined_body = b"<!DOCTYPE html>select name from users";
    let bal_combo = eval_http_ok(
        &WafEngine::new(&balanced),
        b"POST",
        b"/s",
        b"",
        b"",
        b"",
        b"",
        BodyWindow::Complete(combined_body),
        b"",
    );
    assert_eq!(bal_combo.action, PolicyAction::Deny);
    assert_eq!(bal_combo.score(), 6);
    let ids = core::str::from_utf8(bal_combo.rule_ids()).unwrap();
    assert!(ids.contains("managed-sqli-select-from"), "rule_ids={ids}");
    assert!(ids.contains("managed-xxe-doctype-body"), "rule_ids={ids}");

    // 3. Per-group override disables XSS while SQLi continues blocking; per-rule override turns a rule to observe.
    let overridden = decode_config(
        br#"{
            "default_mode":"deny",
            "rule_group_overrides":{"xss":"off"},
            "rule_overrides":{"managed-sqli-union":{"mode":"observe","score":6}}
        }"#,
    )
    .unwrap();
    let ov_engine = WafEngine::new(&overridden);
    assert_eq!(
        eval_http_ok(
            &ov_engine,
            b"POST",
            b"/p",
            b"",
            b"",
            b"",
            b"",
            BodyWindow::Complete(b"<script>alert(1)</script>"),
            b""
        )
        .action,
        PolicyAction::Allow
    );
    let obs_sqli = eval_http_ok(
        &ov_engine,
        b"GET",
        b"/p",
        b"q=union+select+1",
        b"",
        b"",
        b"",
        BodyWindow::Complete(b""),
        b"",
    );
    assert_eq!(obs_sqli.action, PolicyAction::Observe);
    assert_eq!(obs_sqli.score(), 6);
    assert_eq!(obs_sqli.rule_id(), b"managed-sqli-union");

    // 4. Invalid threshold, unknown group, unknown rule override are strictly rejected.
    assert!(decode_config(br#"{"anomaly_threshold":0}"#).is_err());
    assert!(decode_config(br#"{"anomaly_threshold":101}"#).is_err());
    assert!(decode_config(br#"{"rule_group_overrides":{"nonexistent":"off"}}"#).is_err());
    assert!(decode_config(br#"{"rule_overrides":{"managed-does-not-exist":"off"}}"#).is_err());
}

#[test]
fn thompson_nfa_regex_correctness_rejections_and_redos_immunity() {
    use sakullla_waf::PreparedConfig as PC;

    assert!(
        PC::regex_is_match(
            br"(?i)^/api/v\d+/(?:foo|bar)/[a-z_]{2,5}$",
            b"/API/v12/BAR/ab_c"
        )
        .unwrap()
    );
    assert!(
        !PC::regex_is_match(
            br"(?i)^/api/v\d+/(?:foo|bar)/[a-z_]{2,5}$",
            b"/api/v12/baz/ab_c"
        )
        .unwrap()
    );
    assert_eq!(
        PC::regex_find_first(br"\bselect\s+\w+\b", b"xx select foo yy").unwrap(),
        Some((3, 13))
    );
    assert!(PC::regex_is_match(br"[^\d]+\x2f\t\r\n", b"abc/\t\r\n").unwrap());

    // Compile-time rejections for nonlinear/malformed/complex patterns.
    for bad in [
        br"(a)\1".as_slice(),
        br"foo(?=bar)".as_slice(),
        br"foo(?!bar)".as_slice(),
        br"(?<=foo)bar".as_slice(),
        br"(?<!foo)bar".as_slice(),
        br"(unclosed".as_slice(),
        br"unopened)".as_slice(),
        br"[unclosed".as_slice(),
        br"a{65}".as_slice(),
        br"a{10,5}".as_slice(),
        br"(a{20}){20}".as_slice(),
        &[b'a'; 513],
    ] {
        assert!(
            PC::validate_regex(bad).is_err(),
            "accepted bad regex {bad:?}"
        );
    }

    // ReDoS linear-time test: `(a+)+$` on 4,096 'a's + 'b' completes cleanly & fast.
    let mut evil = vec![b'a'; 4097];
    evil[4096] = b'b';
    let start = std::time::Instant::now();
    assert!(!PC::regex_is_match(br"(a+)+$", &evil).unwrap());
    assert!(PC::regex_is_match(br"(a+)+$", &evil[..4096]).unwrap());
    assert!(
        start.elapsed().as_millis() < 200,
        "ReDoS pattern took too long: {:?}",
        start.elapsed()
    );
}

#[test]
fn multi_condition_custom_rules_all_operators_and_actions() {
    let config = decode_config(
        br#"{
            "default_mode":"deny",
            "custom_rules":[
                {
                    "id":"allow-health-cidr",
                    "priority":-10,
                    "action":"allow_skip",
                    "logic":"all",
                    "conditions":[
                        {"field":"path","operator":"equals","value":"/healthz"},
                        {"field":"ip","operator":"cidr","value":"10.0.0.0/8"}
                    ]
                },
                {
                    "id":"observe-large-cl",
                    "priority":5,
                    "action":"observe",
                    "logic":"all",
                    "conditions":[
                        {"field":"header","header_name":"x-payload-size","operator":"gt","value":1000},
                        {"field":"header","header_name":"x-payload-size","operator":"lt","value":5000}
                    ]
                },
                {
                    "id":"score-bot-ua",
                    "priority":10,
                    "action":"score",
                    "score":3,
                    "logic":"any",
                    "conditions":[
                        {"field":"user_agent","operator":"prefix","value":"CustomBot/"},
                        {"field":"cookie","operator":"contains","value":"debug_exploit"}
                    ]
                },
                {
                    "id":"deny-post-api-regex",
                    "priority":20,
                    "action":"deny",
                    "logic":"all",
                    "conditions":[
                        {"field":"method","operator":"equals","value":"POST"},
                        {"field":"path","operator":"prefix","value":"/api/"},
                        {"field":"uri","operator":"regex","value":"(?i)secret_op=[0-9]{4}"},
                        {"field":"host","operator":"suffix","value":".internal"},
                        {"field":"header","header_name":"x-trusted","operator":"equals","value":"yes","negate":true}
                    ]
                },
                {
                    "id":"disabled-rule",
                    "enabled":false,
                    "priority":1,
                    "action":"deny",
                    "conditions":[{"field":"path","operator":"contains","value":"/disabled-hit"}]
                }
            ]
        }"#,
    )
    .unwrap();
    let engine = WafEngine::new(&config);

    // 1. allow_skip short-circuits even when path/query contains SQLi!
    let skip_res = engine
        .evaluate_http(
            b"GET",
            b"/healthz",
            b"q=union+select+1",
            b"",
            b"app.internal",
            b"e1",
            TrustedSource {
                authenticated: true,
                address: b"10.24.0.5",
            },
            BodyWindow::Complete(b""),
            b"",
        )
        .unwrap();
    assert_eq!(skip_res.action, PolicyAction::Allow);

    // Non-matching CIDR does NOT get allow_skip.
    let no_skip = eval_http_ok(
        &engine,
        b"GET",
        b"/healthz",
        b"q=union+select+1",
        b"",
        b"app.internal",
        b"e1",
        BodyWindow::Complete(b""),
        b"",
    );
    assert_eq!(no_skip.action, PolicyAction::Deny);

    // 2. Multi-condition `all` with method + prefix + regex + host suffix + negated header.
    let multi_hit = eval_http_ok(
        &engine,
        b"POST",
        b"/api/v1/run",
        b"secret_op=9981",
        b"x-trusted: no",
        b"svc.internal",
        b"e1",
        BodyWindow::Complete(b""),
        b"",
    );
    assert_eq!(multi_hit.action, PolicyAction::Deny);
    assert_eq!(multi_hit.rule_id(), b"deny-post-api-regex");

    // Adding `x-trusted: yes` fails the negated condition -> Allow.
    let multi_miss = eval_http_ok(
        &engine,
        b"POST",
        b"/api/v1/run",
        b"secret_op=9981",
        b"x-trusted: yes",
        b"svc.internal",
        b"e1",
        BodyWindow::Complete(b""),
        b"",
    );
    assert_eq!(multi_miss.action, PolicyAction::Allow);

    // 3. `gt` & `lt` numeric comparison with `action: "observe"` forces Observe even in Deny mode.
    let obs = eval_http_ok(
        &engine,
        b"GET",
        b"/ok",
        b"",
        b"x-payload-size: 2500",
        b"app.example",
        b"e1",
        BodyWindow::Complete(b""),
        b"",
    );
    assert_eq!(obs.action, PolicyAction::Observe);
    assert_eq!(obs.rule_id(), b"observe-large-cl");

    // 4. `score` custom rule (+3) combines with a medium managed rule (+3) = 6 >= 5 -> Deny!
    //    Also verifies cookie credential is NEVER exposed in `matched_sample`.
    let score_combo = eval_http_ok(
        &engine,
        b"POST",
        b"/ok",
        b"",
        b"cookie: session=topsecretvalue; flag=debug_exploit",
        b"app.example",
        b"e1",
        BodyWindow::Complete(b"select name from users"),
        b"",
    );
    assert_eq!(score_combo.action, PolicyAction::Deny);
    assert_eq!(score_combo.score(), 6);
    assert!(
        !score_combo
            .matched_sample()
            .windows(b"topsecretvalue".len())
            .any(|w| w == b"topsecretvalue"),
        "raw cookie leaked in sample: {:?}",
        core::str::from_utf8(score_combo.matched_sample())
    );

    // 5. Disabled custom rule does not trigger.
    let dis = eval_http_ok(
        &engine,
        b"GET",
        b"/disabled-hit",
        b"",
        b"",
        b"app.example",
        b"e1",
        BodyWindow::Complete(b""),
        b"",
    );
    assert_eq!(dis.action, PolicyAction::Allow);
}

#[test]
fn multi_dimensional_exclusions_scope_precisely() {
    let config = decode_config(
        br#"{
            "default_mode":"deny",
            "exclusions":[
                {
                    "id":"excl-xss-articles",
                    "rule_group":"xss",
                    "path_prefix":"/api/articles",
                    "method":"POST",
                    "entry_id":"entry-blog",
                    "host":"blog.example.test"
                },
                {
                    "id":"excl-exact-path",
                    "rule_id":"managed-sqli-union",
                    "path":"/exact/sql"
                },
                {
                    "id":"excl-disabled",
                    "rule_group":"sqli",
                    "path_prefix":"/still-blocked",
                    "enabled":false
                }
            ]
        }"#,
    )
    .unwrap();
    let engine = WafEngine::new(&config);

    // Matches all 5 dimensions -> XSS excluded on blog articles POST!
    assert_eq!(
        eval_http_ok(
            &engine,
            b"POST",
            b"/api/articles/new",
            b"",
            b"",
            b"blog.example.test",
            b"entry-blog",
            BodyWindow::Complete(b"<script>alert(1)</script>"),
            b"",
        )
        .action,
        PolicyAction::Allow
    );

    // Same path + entry + host, but SQLi is STILL blocked!
    assert_eq!(
        eval_http_ok(
            &engine,
            b"POST",
            b"/api/articles/new",
            b"",
            b"",
            b"blog.example.test",
            b"entry-blog",
            BodyWindow::Complete(b"1 UNION SELECT password"),
            b"",
        )
        .action,
        PolicyAction::Deny
    );

    // Wrong entry_id -> XSS is blocked!
    assert_eq!(
        eval_http_ok(
            &engine,
            b"POST",
            b"/api/articles/new",
            b"",
            b"",
            b"blog.example.test",
            b"entry-other",
            BodyWindow::Complete(b"<script>alert(1)</script>"),
            b"",
        )
        .action,
        PolicyAction::Deny
    );

    // Exact path exclusion matches `/exact/sql` but NOT `/exact/sql/child`.
    assert_eq!(
        eval_http_ok(
            &engine,
            b"GET",
            b"/exact/sql",
            b"q=union+select+1",
            b"",
            b"",
            b"",
            BodyWindow::Complete(b""),
            b""
        )
        .action,
        PolicyAction::Allow
    );
    assert_eq!(
        eval_http_ok(
            &engine,
            b"GET",
            b"/exact/sql/child",
            b"q=union+select+1",
            b"",
            b"",
            b"",
            BodyWindow::Complete(b""),
            b""
        )
        .action,
        PolicyAction::Deny
    );

    // Disabled exclusion does not apply.
    assert_eq!(
        eval_http_ok(
            &engine,
            b"GET",
            b"/still-blocked/a",
            b"q=union+select+1",
            b"",
            b"",
            b"",
            BodyWindow::Complete(b""),
            b""
        )
        .action,
        PolicyAction::Deny
    );
}

#[test]
fn truncated_body_three_actions_and_structured_entry_overlay() {
    let allow_silent =
        decode_config(br#"{"default_mode":"deny","body_truncated_action":"allow_silent"}"#)
            .unwrap();
    let observe_skip =
        decode_config(br#"{"default_mode":"deny","body_truncated_action":"observe_skip"}"#)
            .unwrap();
    let deny_trunc = decode_config(
        br#"{"default_mode":"deny","body_truncated_action":"deny","block_response":{"status_code":451,"message":"Body too large"}}"#,
    )
    .unwrap();

    // 1. allow_silent: clean truncated prefix -> Allow; malicious prefix -> Deny!
    let e_silent = WafEngine::new(&allow_silent);
    let r1 = eval_http_ok(
        &e_silent,
        b"POST",
        b"/upload",
        b"",
        b"",
        b"",
        b"",
        BodyWindow::Truncated(b"clean binary prefix"),
        b"",
    );
    assert_eq!(r1.action, PolicyAction::Allow);
    assert_eq!(r1.reason, DecisionReason::Clean);
    let r1_bad = eval_http_ok(
        &e_silent,
        b"POST",
        b"/upload",
        b"",
        b"",
        b"",
        b"",
        BodyWindow::Truncated(b"<script>evil()</script>"),
        b"",
    );
    assert_eq!(r1_bad.action, PolicyAction::Deny);

    // 2. observe_skip: clean truncated prefix -> Observe + BodyWindowSkipped.
    let r2 = eval_http_ok(
        &WafEngine::new(&observe_skip),
        b"POST",
        b"/upload",
        b"",
        b"",
        b"",
        b"",
        BodyWindow::Truncated(b"clean prefix"),
        b"",
    );
    assert_eq!(r2.action, PolicyAction::Observe);
    assert_eq!(r2.reason, DecisionReason::BodyWindowSkipped);

    // 3. deny: clean truncated prefix -> Deny + BodyTruncatedDenied + custom 451 status & message.
    let r3 = eval_http_ok(
        &WafEngine::new(&deny_trunc),
        b"POST",
        b"/upload",
        b"",
        b"",
        b"",
        b"",
        BodyWindow::Truncated(b"clean prefix"),
        b"",
    );
    assert_eq!(r3.action, PolicyAction::Deny);
    assert_eq!(r3.reason, DecisionReason::BodyTruncatedDenied);
    assert_eq!(r3.rule_id(), b"waf-body-truncated");
    assert_eq!(r3.status_code, 451);
    assert_eq!(r3.block_message(), b"Body too large");

    // 4. Streamlined entry overlay overrides mode, profile, threshold, body cap/action,
    //    disabled_groups, block_response, and `off` bypass.
    let overlay_off = br#"{"mode":"off"}"#;
    let r_off = eval_http_ok(
        &e_silent,
        b"GET",
        b"/../../etc/passwd",
        b"q=union+select+1",
        b"",
        b"",
        b"entry-off",
        BodyWindow::Complete(b""),
        overlay_off,
    );
    assert_eq!(r_off.action, PolicyAction::Allow);
    assert_eq!(r_off.reason, DecisionReason::OffBypass);
    assert_eq!(r_off.effective_mode(), WafMode::Off);

    let rich_overlay = br#"{
        "mode":"deny",
        "profile":"strict",
        "anomaly_threshold":6,
        "body_inspect_max_bytes":4096,
        "body_truncated_action":"deny",
        "disabled_groups":["xss"],
        "block_response":{"status_code":406,"message":"Blocked by entry overlay"}
    }"#;
    // Disabled XSS group -> Allow.
    assert_eq!(
        eval_http_ok(
            &e_silent,
            b"POST",
            b"/p",
            b"",
            b"",
            b"",
            b"e1",
            BodyWindow::Complete(b"<script>x</script>"),
            rich_overlay
        )
        .action,
        PolicyAction::Allow
    );
    // Truncated body uses overlay's `body_truncated_action: "deny"` + custom 406/message.
    let r_ov_trunc = eval_http_ok(
        &e_silent,
        b"POST",
        b"/upload",
        b"",
        b"",
        b"",
        b"e1",
        BodyWindow::Truncated(b"clean prefix"),
        rich_overlay,
    );
    assert_eq!(r_ov_trunc.action, PolicyAction::Deny);
    assert_eq!(r_ov_trunc.reason, DecisionReason::BodyTruncatedDenied);
    assert_eq!(r_ov_trunc.status_code, 406);
    assert_eq!(r_ov_trunc.block_message(), b"Blocked by entry overlay");
    // Non-excluded SQLi (threshold=6; union select=6 >= 6) -> Deny with overlay status 406 and custom message.
    let r_ov_deny = eval_http_ok(
        &e_silent,
        b"GET",
        b"/public/report",
        b"q=union+select+1",
        b"",
        b"",
        b"e1",
        BodyWindow::Complete(b""),
        rich_overlay,
    );
    assert_eq!(r_ov_deny.action, PolicyAction::Deny);
    assert_eq!(r_ov_deny.status_code, 406);
    assert_eq!(r_ov_deny.block_message(), b"Blocked by entry overlay");
}

#[test]
fn sensitive_headers_and_secrets_are_redacted_in_matched_sample() {
    let config = decode_config(br#"{"default_mode":"deny"}"#).unwrap();
    let engine = WafEngine::new(&config);

    // Header hit on Authorization carrying Log4Shell payload must NOT leak bearer token!
    let ev_auth = eval_http_ok(
        &engine,
        b"GET",
        b"/api",
        b"",
        b"authorization: Bearer TOP_SECRET_JWT_12345 ${jndi:ldap://evil}\nhost: api.test",
        b"api.test",
        b"e1",
        BodyWindow::Complete(b""),
        b"",
    );
    assert_eq!(ev_auth.action, PolicyAction::Deny);
    let sample = core::str::from_utf8(ev_auth.matched_sample()).unwrap();
    assert!(
        !sample.contains("TOP_SECRET_JWT_12345"),
        "leaked auth header: {sample}"
    );
    assert!(
        sample.contains("[REDACTED]"),
        "expected redaction marker: {sample}"
    );

    // Query hit adjacent to password= must mask the password value!
    let ev_pw = eval_http_ok(
        &engine,
        b"GET",
        b"/login",
        b"password=MySuperSecret99&q=union+select+1",
        b"",
        b"api.test",
        b"e1",
        BodyWindow::Complete(b""),
        b"",
    );
    assert_eq!(ev_pw.action, PolicyAction::Deny);
    let qsample = core::str::from_utf8(ev_pw.matched_sample()).unwrap();
    assert!(
        !qsample.contains("MySuperSecret99"),
        "leaked password: {qsample}"
    );
}

#[test]
fn thousand_rule_scale_loads_evaluates_accurately_and_stays_fast() {
    let mut json = String::with_capacity(200_000);
    json.push_str(r#"{"default_mode":"deny","custom_rules":["#);
    for i in 0..1024 {
        if i > 0 {
            json.push(',');
        }
        if i % 8 == 0 {
            // Regex rule on POST.
            json.push_str(&format!(
                r#"{{"id":"rule-{i:04}","priority":{i},"action":"deny","logic":"all","conditions":[{{"field":"method","operator":"equals","value":"POST"}},{{"field":"path","operator":"regex","value":"^/rx/{i:04}/[0-9]+$"}}]}}"#
            ));
        } else {
            // Exact path rule (indexed in O(1) hash table).
            json.push_str(&format!(
                r#"{{"id":"rule-{i:04}","priority":{i},"action":"deny","logic":"all","conditions":[{{"field":"path","operator":"equals","value":"/exact/{i:04}"}}]}}"#
            ));
        }
    }
    json.push_str(r#"],"exclusions":["#);
    for i in 0..1024 {
        if i > 0 {
            json.push(',');
        }
        json.push_str(&format!(
            r#"{{"rule_id":"rule-{i:04}","path_prefix":"/excluded/{i:04}"}}"#
        ));
    }
    json.push_str(r#"],"rate_rules":["#);
    for i in 0..128 {
        if i > 0 {
            json.push(',');
        }
        json.push_str(&format!(
            r#"{{"id":"rate-{i:03}","path_prefix":"/api/{i:03}","qps":10,"burst":20}}"#
        ));
    }
    json.push_str(r#"]}"#);

    let config = decode_config(json.as_bytes())
        .expect("decode 1024 rules + 1024 exclusions + 128 rate rules");
    assert_eq!(config.custom_rule_count(), 1024);
    assert_eq!(config.exclusion_count(), 1024);
    assert_eq!(config.rate_rule_count(), 128);

    let engine = WafEngine::new(&config);

    // Hit rule #0 (POST regex), rule #513 (exact path), rule #1023 (exact path).
    let hit0 = eval_http_ok(
        &engine,
        b"POST",
        b"/rx/0000/42",
        b"",
        b"",
        b"",
        b"",
        BodyWindow::Complete(b""),
        b"",
    );
    assert_eq!(hit0.action, PolicyAction::Deny);
    assert_eq!(hit0.rule_id(), b"rule-0000");

    let hit513 = eval_http_ok(
        &engine,
        b"GET",
        b"/exact/0513",
        b"",
        b"",
        b"",
        b"",
        BodyWindow::Complete(b""),
        b"",
    );
    assert_eq!(hit513.action, PolicyAction::Deny);
    assert_eq!(hit513.rule_id(), b"rule-0513");

    let hit1023 = eval_http_ok(
        &engine,
        b"GET",
        b"/exact/1023",
        b"",
        b"",
        b"",
        b"",
        BodyWindow::Complete(b""),
        b"",
    );
    assert_eq!(hit1023.action, PolicyAction::Deny);
    assert_eq!(hit1023.rule_id(), b"rule-1023");

    // Benchmark 100 clean GET requests under 1,024-rule load: must easily fit well under 20ms per request!
    let start = std::time::Instant::now();
    for _ in 0..100 {
        let clean = eval_http_ok(
            &engine,
            b"GET",
            b"/library/items",
            b"page=1",
            b"host: media.example.test",
            b"media.example.test",
            b"e1",
            BodyWindow::Complete(b""),
            b"",
        );
        assert_eq!(clean.action, PolicyAction::Allow);
    }
    let elapsed = start.elapsed();
    assert!(
        elapsed.as_millis() < 500,
        "100 clean evals under 1024 rules took {:?}",
        elapsed
    );

    // Exceeding 1,024 custom rules must be rejected cleanly.
    let mut too_many = String::from(r#"{"custom_rules":["#);
    for i in 0..1025 {
        if i > 0 {
            too_many.push(',');
        }
        too_many.push_str(&format!(
            r#"{{"id":"r-{i:04}","conditions":[{{"field":"path","operator":"contains","value":"/a"}}]}}"#
        ));
    }
    too_many.push_str(r#"]}"#);
    assert!(decode_config(too_many.as_bytes()).is_err());
}

#[test]
fn regex_case_insensitive_alternation_and_uppercase_double_encoded_crlf() {
    use sakullla_waf::PreparedConfig as PC;

    assert!(PC::regex_is_match(br"(?i)foo|bar", b"BAR").unwrap());
    assert!(PC::regex_is_match(br"(?i)foo|bar", b"FOO").unwrap());
    assert!(PC::regex_is_match(br"(?:(?i)foo|bar)baz", b"BARbaz").unwrap());
    assert!(!PC::regex_is_match(br"(?:(?i)foo|bar)baz", b"BARBAZ").unwrap());

    let config = decode_config(br#"{"default_mode":"deny"}"#).unwrap();
    let engine = WafEngine::new(&config);
    let ev = eval_http_ok(
        &engine,
        b"GET",
        b"/",
        b"next=x%250D%250ASet-Cookie:a=1",
        b"",
        b"app.test",
        b"e1",
        BodyWindow::Complete(b""),
        b"",
    );
    assert_eq!(ev.action, PolicyAction::Deny);
    assert_eq!(ev.rule_id(), b"managed-proto-crlf-inject");
    assert_eq!(ev.category_str(), "protocol_anomaly");
}

#[test]
fn exclusion_cannot_be_bypassed_by_path_traversal_and_normalizes_case() {
    let config = decode_config(
        br#"{
            "default_mode":"deny",
            "exclusions":[
                {"rule_id":"*","path_prefix":"/public"},
                {"rule_id":"*","path_prefix":"/Public/Safe"}
            ]
        }"#,
    )
    .unwrap();
    let engine = WafEngine::new(&config);

    // Path traversal `/public/../admin/users` canonicalizes to `/admin/users` and MUST NOT be excluded!
    let traversal = eval_http_ok(
        &engine,
        b"GET",
        b"/public/../admin/users",
        b"q=1+UNION+SELECT+password",
        b"",
        b"app.test",
        b"e1",
        BodyWindow::Complete(b""),
        b"",
    );
    assert_eq!(traversal.action, PolicyAction::Deny);

    // Uppercase exclusion `/Public/Safe` matches canonicalized `/public/safe/info`.
    let allowed = eval_http_ok(
        &engine,
        b"GET",
        b"/PUBLIC/Safe/info",
        b"q=1+UNION+SELECT+1",
        b"",
        b"app.test",
        b"e1",
        BodyWindow::Complete(b""),
        b"",
    );
    assert_eq!(allowed.action, PolicyAction::Allow);
}

#[test]
fn deep_path_and_unclosed_sql_comments_are_linear_and_accurate() {
    let config = decode_config(br#"{"default_mode":"deny"}"#).unwrap();
    let engine = WafEngine::new(&config);

    // ~64 KiB of repeated unclosed `/*` (no closing `*/`) finishes cleanly in linear time.
    let unclosed = b"/*a".repeat(21_845);
    let start = std::time::Instant::now();
    let ev = eval_http_ok(
        &engine,
        b"POST",
        b"/api/data",
        b"",
        b"",
        b"app.test",
        b"e1",
        BodyWindow::Complete(&unclosed),
        b"",
    );
    assert_eq!(ev.action, PolicyAction::Allow);
    assert!(
        start.elapsed().as_millis() < 300,
        "unclosed /* eval took {:?}",
        start.elapsed()
    );

    // >128 path segments preserves `/.git/` after resolving `..` and catches `managed-git-config`.
    let mut deep = String::new();
    for _ in 0..128 {
        deep.push_str("/a");
    }
    let mut expected = deep.clone();
    deep.push_str("/.git/x/../config");
    expected.push_str("/.git/config");
    let mut out = [0_u8; 1024];
    let n = sakullla_waf::PreparedConfig::normalize_path_preview(deep.as_bytes(), &mut out);
    assert_eq!(&out[..n], expected.as_bytes());

    let git_ev = eval_http_ok(
        &engine,
        b"GET",
        deep.as_bytes(),
        b"",
        b"",
        b"app.test",
        b"e1",
        BodyWindow::Complete(b""),
        b"",
    );
    assert_eq!(git_ev.action, PolicyAction::Deny);
    assert_eq!(git_ev.rule_id(), b"managed-git-config");
}

#[test]
fn hardened_credential_redaction_covers_mid_key_json_bearer_basic_jwt_and_referer() {
    let config = decode_config(br#"{"default_mode":"deny"}"#).unwrap();
    let engine = WafEngine::new(&config);

    // 1. Mid-key window: long secret before SQLi must NOT leak trailing digits.
    let ev_mid = eval_http_ok(
        &engine,
        b"GET",
        b"/login",
        b"password=MySuperSecret99999999&q=union+select+1",
        b"",
        b"app.test",
        b"e1",
        BodyWindow::Complete(b""),
        b"",
    );
    assert_eq!(ev_mid.action, PolicyAction::Deny);
    let s1 = core::str::from_utf8(ev_mid.matched_sample()).unwrap();
    assert!(!s1.contains("MySuperSecret"), "leaked mid-key secret: {s1}");
    assert!(!s1.contains("99999999"), "leaked mid-key tail: {s1}");
    assert!(s1.contains("[REDACTED]"), "missing redaction marker: {s1}");

    // 2. JSON body secrets (including escaped quotes, api_key, compound keys).
    let ev_json = eval_http_ok(
        &engine,
        b"POST",
        b"/api/login",
        b"",
        b"content-type: application/json",
        b"app.test",
        b"e1",
        BodyWindow::Complete(
            br#"{"password":"My\"SuperSecret99","api.key":"AKIA_REAL_SECRET","q":"1 UNION SELECT 1"}"#,
        ),
        b"",
    );
    assert_eq!(ev_json.action, PolicyAction::Deny);
    let s2 = core::str::from_utf8(ev_json.matched_sample()).unwrap();
    assert!(!s2.contains("SuperSecret99"), "leaked JSON password: {s2}");
    assert!(
        !s2.contains("AKIA_REAL_SECRET"),
        "leaked JSON api.key: {s2}"
    );
    assert!(s2.contains("[REDACTED]"), "missing redaction marker: {s2}");

    // 3. Bearer, Basic, and JWT tokens in query/body.
    let ev_tok = eval_http_ok(
        &engine,
        b"POST",
        b"/api/check",
        b"",
        b"",
        b"app.test",
        b"e1",
        BodyWindow::Complete(
            b"auth=Bearer+TokSecret12345&b=Basic+dXNlcjpwYXNz&j=eyJhbGciOiJIUzI1NiJ9.eyJzdWIiOiIxMjM0NTYifQ.SigValue&q=union+select+1",
        ),
        b"",
    );
    assert_eq!(ev_tok.action, PolicyAction::Deny);
    let s3 = core::str::from_utf8(ev_tok.matched_sample()).unwrap();
    assert!(!s3.contains("TokSecret12345"), "leaked Bearer token: {s3}");
    assert!(!s3.contains("dXNlcjpwYXNz"), "leaked Basic token: {s3}");
    assert!(
        !s3.contains("eyjhbGci") && !s3.contains("eyjhbgci") && !s3.contains("SigValue"),
        "leaked JWT: {s3}"
    );

    // 4. Non-sensitive header line (Referer) carrying `?token=SECRET` alongside `${jndi:...}`.
    let ev_ref = eval_http_ok(
        &engine,
        b"GET",
        b"/cb",
        b"",
        b"referer: https://app.test/cb?token=TOP_SECRET_TOK&connect.sid=SID_SECRET&x=${jndi:ldap://evil}",
        b"app.test",
        b"e1",
        BodyWindow::Complete(b""),
        b"",
    );
    assert_eq!(ev_ref.action, PolicyAction::Deny);
    let s4 = core::str::from_utf8(ev_ref.matched_sample()).unwrap();
    assert!(
        !s4.contains("TOP_SECRET_TOK") && !s4.contains("top_secret_tok"),
        "leaked Referer token: {s4}"
    );
    assert!(
        !s4.contains("SID_SECRET") && !s4.contains("sid_secret"),
        "leaked connect.sid: {s4}"
    );
    assert!(s4.contains("[REDACTED]"), "missing redaction marker: {s4}");
}

#[test]
fn benign_json_colors_and_flags_pass_strict_and_query_traversal_exclusion_works() {
    // Normal JSON with hex colors, hashtags, CLI flags, and parenthesized notes must pass even in strict mode.
    let strict = decode_config(br#"{"default_mode":"deny","profile":"strict"}"#).unwrap();
    let strict_engine = WafEngine::new(&strict);
    let benign_json = eval_http_ok(
        &strict_engine,
        b"POST",
        b"/api/settings",
        b"",
        b"content-type: application/json",
        b"app.test",
        b"e1",
        BodyWindow::Complete(
            br##"{"color":"#ffffff","tag":"#news","flag":"--verbose","note":"(ok); done"}"##,
        ),
        b"",
    );
    assert_eq!(
        benign_json.action,
        PolicyAction::Allow,
        "false positive on benign JSON: rule={:?} score={}",
        core::str::from_utf8(benign_json.rule_id()),
        benign_json.score()
    );
    assert_eq!(benign_json.score(), 0);

    // Excluding `managed-query-traversal` on `/downloads` allows query traversal cleanly without
    // `managed-path-traversal` shadowing it.
    let excl_cfg = decode_config(
        br#"{
            "default_mode":"deny",
            "exclusions":[{"rule_id":"managed-query-traversal","path_prefix":"/downloads"}]
        }"#,
    )
    .unwrap();
    let excl_engine = WafEngine::new(&excl_cfg);
    let allowed = eval_http_ok(
        &excl_engine,
        b"GET",
        b"/downloads/file",
        b"file=../readme.txt",
        b"",
        b"app.test",
        b"e1",
        BodyWindow::Complete(b""),
        b"",
    );
    assert_eq!(allowed.action, PolicyAction::Allow);

    // On a non-excluded path, query traversal still triggers `managed-query-traversal`.
    let denied = eval_http_ok(
        &excl_engine,
        b"GET",
        b"/other/file",
        b"file=../readme.txt",
        b"",
        b"app.test",
        b"e1",
        BodyWindow::Complete(b""),
        b"",
    );
    assert_eq!(denied.action, PolicyAction::Deny);
    assert_eq!(denied.rule_id(), b"managed-query-traversal");
}

#[test]
fn duplicate_and_encoded_header_lines_are_all_inspected() {
    let config = decode_config(
        br#"{
            "default_mode":"deny",
            "custom_rules":[
                {
                    "id":"block-dup-header",
                    "action":"deny",
                    "conditions":[{"field":"header","header_name":"x-custom","operator":"contains","value":"evil"}]
                },
                {
                    "id":"block-dup-ua",
                    "action":"deny",
                    "conditions":[{"field":"user_agent","operator":"contains","value":"badbot"}]
                }
            ]
        }"#,
    )
    .unwrap();
    let engine = WafEngine::new(&config);

    // Second duplicate `x-custom` header line must still be caught!
    let dup = eval_http_ok(
        &engine,
        b"GET",
        b"/ok",
        b"",
        b"x-custom: benign\nx-custom: payload-evil-here",
        b"app.test",
        b"e1",
        BodyWindow::Complete(b""),
        b"",
    );
    assert_eq!(dup.action, PolicyAction::Deny);
    assert_eq!(dup.rule_id(), b"block-dup-header");

    // URL-encoded header value is decoded in normalized header view!
    let enc = eval_http_ok(
        &engine,
        b"GET",
        b"/ok",
        b"",
        b"x-custom: %65%76%69%6c",
        b"app.test",
        b"e1",
        BodyWindow::Complete(b""),
        b"",
    );
    assert_eq!(enc.action, PolicyAction::Deny);
    assert_eq!(enc.rule_id(), b"block-dup-header");

    // Second duplicate `user-agent` line must also be caught!
    let dup_ua = eval_http_ok(
        &engine,
        b"GET",
        b"/ok",
        b"",
        b"user-agent: Mozilla/5.0\nuser-agent: BadBot/2.0",
        b"app.test",
        b"e1",
        BodyWindow::Complete(b""),
        b"",
    );
    assert_eq!(dup_ua.action, PolicyAction::Deny);
    assert_eq!(dup_ua.rule_id(), b"block-dup-ua");
}

#[test]
fn skip_rule_id_validation_duplicate_rule_overrides_and_regex_pool_exhaustion() {
    // 1. Unknown `skip_rule_id` must be rejected with `UnknownExcludedRule`.
    let bad_skip = decode_config(
        br#"{
            "custom_rules":[{
                "id":"skip-unknown",
                "action":"allow_skip",
                "skip_rule_id":"nonexistent-rule",
                "conditions":[{"field":"path","operator":"prefix","value":"/api"}]
            }]
        }"#,
    );
    assert!(matches!(
        bad_skip,
        Err(ConfigDecodeError::Prepare(ConfigError::UnknownExcludedRule))
    ));

    // Valid `skip_rule_id` referencing a managed rule is accepted.
    assert!(
        decode_config(
            br#"{
                "custom_rules":[{
                    "id":"skip-known",
                    "action":"allow_skip",
                    "skip_rule_id":"managed-sqli-union",
                    "conditions":[{"field":"path","operator":"prefix","value":"/api"}]
                }]
            }"#,
        )
        .is_ok()
    );

    // 2. Duplicate key in `rule_overrides` must be rejected with `DuplicateField`.
    let dup_ov = decode_config(
        br#"{"rule_overrides":{"managed-sqli-union":"off","managed-sqli-union":"observe"}}"#,
    );
    assert!(matches!(dup_ov, Err(ConfigDecodeError::DuplicateField)));

    // 3. Exhausting regex pool (> 512 regexes) must report `PoolExhausted`, NOT `InvalidRegex`.
    let mut many_rx = String::from(r#"{"custom_rules":["#);
    for i in 0..513 {
        if i > 0 {
            many_rx.push(',');
        }
        many_rx.push_str(&format!(
            r#"{{"id":"rx-{i:04}","conditions":[{{"field":"path","operator":"regex","value":"^/rx/{i:04}$"}}]}}"#
        ));
    }
    many_rx.push_str(r#"]}"#);
    assert!(matches!(
        decode_config(many_rx.as_bytes()),
        Err(ConfigDecodeError::Prepare(ConfigError::PoolExhausted))
    ));
}

#[test]
fn prepared_config_footprint_is_tiny_for_wasm_stack_safety() {
    assert!(
        core::mem::size_of::<sakullla_waf::PreparedConfig>() <= 64,
        "PreparedConfig must stay tiny (<= 64 B) so WASM nre_policy_init never overflows stack, got {} B",
        core::mem::size_of::<sakullla_waf::PreparedConfig>()
    );
}

#[test]
fn header_encoded_newline_cannot_spoof_other_headers_or_evade_deny() {
    let config = decode_config(
        br#"{
            "default_mode":"deny",
            "custom_rules":[
                {
                    "id":"allow-internal-role",
                    "priority":1,
                    "action":"allow_skip",
                    "conditions":[{"field":"header","header_name":"x-internal-role","operator":"equals","value":"admin"}]
                },
                {
                    "id":"deny-badbot-ua",
                    "priority":2,
                    "action":"deny",
                    "conditions":[{"field":"user_agent","operator":"contains","value":"badbot"}]
                },
                {
                    "id":"deny-bad-cookie",
                    "priority":3,
                    "action":"deny",
                    "conditions":[{"field":"cookie","operator":"contains","value":"badcookie"}]
                }
            ]
        }"#,
    )
    .expect("decode");
    let engine = WafEngine::new(&config);

    // 1. `%0a` inside Referer MUST NOT spoof `x-internal-role: admin` to trigger `allow_skip`.
    let spoof_pct = eval_http_ok(
        &engine,
        b"GET",
        b"/search",
        b"q=1+UNION+SELECT+password+FROM+users",
        b"referer: https://evil.test/%0ax-internal-role: admin\nhost: app.test",
        b"app.test",
        b"e1",
        BodyWindow::Complete(b""),
        b"",
    );
    assert_eq!(
        spoof_pct.action,
        PolicyAction::Deny,
        "percent-encoded newline in Referer must NOT spoof x-internal-role allow_skip"
    );

    // 2. HTML entity `&#10;` inside Referer MUST NOT spoof `x-internal-role: admin`.
    let spoof_ent = eval_http_ok(
        &engine,
        b"GET",
        b"/search",
        b"q=1+UNION+SELECT+password+FROM+users",
        b"referer: https://evil.test/&#10;x-internal-role: admin\nhost: app.test",
        b"app.test",
        b"e1",
        BodyWindow::Complete(b""),
        b"",
    );
    assert_eq!(
        spoof_ent.action,
        PolicyAction::Deny,
        "HTML entity newline in Referer must NOT spoof x-internal-role allow_skip"
    );

    // 3. `%0a` inside User-Agent MUST STILL match a deny rule checking `user_agent contains badbot`.
    let ua_evasion = eval_http_ok(
        &engine,
        b"GET",
        b"/home",
        b"",
        b"user-agent: Mozilla/5.0%0abadbot\nhost: app.test",
        b"app.test",
        b"e1",
        BodyWindow::Complete(b""),
        b"",
    );
    assert_eq!(ua_evasion.action, PolicyAction::Deny);
    assert_eq!(ua_evasion.rule_id(), b"deny-badbot-ua");

    // 4. `%0a` inside Cookie still matches `cookie contains badcookie`, while Referer cannot spoof Cookie.
    let cookie_evasion = eval_http_ok(
        &engine,
        b"GET",
        b"/home",
        b"",
        b"cookie: sid=123%0abadcookie\nhost: app.test",
        b"app.test",
        b"e1",
        BodyWindow::Complete(b""),
        b"",
    );
    assert_eq!(cookie_evasion.action, PolicyAction::Deny);
    assert_eq!(cookie_evasion.rule_id(), b"deny-bad-cookie");

    let cookie_spoof = eval_http_ok(
        &engine,
        b"GET",
        b"/home",
        b"",
        b"referer: https://evil.test/%0acookie: badcookie\nhost: app.test",
        b"app.test",
        b"e1",
        BodyWindow::Complete(b""),
        b"",
    );
    assert_eq!(cookie_spoof.action, PolicyAction::Allow);
}

#[test]
fn query_backslash_traversal_is_blocked_and_legacy_exclusion_still_works() {
    for profile in ["balanced", "strict"] {
        let cfg_json = format!(r#"{{"default_mode":"deny","profile":"{profile}"}}"#);
        let config = decode_config(cfg_json.as_bytes()).expect("decode");
        let engine = WafEngine::new(&config);

        let raw_bs = eval_http_ok(
            &engine,
            b"GET",
            b"/download",
            br"file=..\..\secret.txt",
            b"",
            b"app.test",
            b"e1",
            BodyWindow::Complete(b""),
            b"",
        );
        assert_eq!(
            raw_bs.action,
            PolicyAction::Deny,
            "raw backslash query traversal must be denied in {profile}"
        );
        assert_eq!(raw_bs.rule_id(), b"managed-query-traversal");

        let enc_bs = eval_http_ok(
            &engine,
            b"GET",
            b"/download",
            b"file=..%5c..%5csecret.txt",
            b"",
            b"app.test",
            b"e1",
            BodyWindow::Complete(b""),
            b"",
        );
        assert_eq!(
            enc_bs.action,
            PolicyAction::Deny,
            "encoded backslash query traversal must be denied in {profile}"
        );
    }

    // Legacy v0.2.4 exclusion of `managed-query-traversal` on `/downloads` continues to allow cleanly.
    let excl_cfg = decode_config(
        br#"{
            "default_mode":"deny",
            "profile":"balanced",
            "exclusions":[
                {"rule_id":"managed-query-traversal","path_prefix":"/downloads"}
            ]
        }"#,
    )
    .expect("decode");
    let excl_engine = WafEngine::new(&excl_cfg);

    let allowed_fwd = eval_http_ok(
        &excl_engine,
        b"GET",
        b"/downloads/file",
        b"file=../readme.txt",
        b"",
        b"app.test",
        b"e1",
        BodyWindow::Complete(b""),
        b"",
    );
    assert_eq!(allowed_fwd.action, PolicyAction::Allow);

    let allowed_bs = eval_http_ok(
        &excl_engine,
        b"GET",
        b"/downloads/file",
        br"file=..\..\readme.txt",
        b"",
        b"app.test",
        b"e1",
        BodyWindow::Complete(b""),
        b"",
    );
    assert_eq!(allowed_bs.action, PolicyAction::Allow);
}

#[test]
fn long_and_truncated_paths_cannot_bypass_exclusions_across_all_entrypoints() {
    let config = decode_config(
        br#"{
            "default_mode":"deny",
            "exclusions":[{"rule_id":"*","path_prefix":"/public"}]
        }"#,
    )
    .expect("decode");
    let engine = WafEngine::new(&config);

    // 528-byte path (> 512 B old canon_buf!) escaping `/public/` into `/admin`.
    let mut path_528 = String::from("/public/");
    path_528.push_str(&"a".repeat(510));
    path_528.push_str("/../../admin");
    assert_eq!(path_528.len(), 530);

    // >4096-byte truncated path escaping `/public/` into `/admin` must fail closed.
    let mut path_over_4k = String::from("/public/");
    path_over_4k.push_str(&"a".repeat(4200));
    path_over_4k.push_str("/../../admin");

    for (label, path) in [
        ("530B traversal", path_528.as_bytes()),
        ("4220B truncated", path_over_4k.as_bytes()),
    ] {
        // 1. `evaluate_http` (`evaluate_request`)
        let ev_http = eval_http_ok(
            &engine,
            b"POST",
            path,
            b"q=1+UNION+SELECT+password+FROM+users",
            b"",
            b"app.test",
            b"e1",
            BodyWindow::Complete(b""),
            b"",
        );
        assert_eq!(
            ev_http.action,
            PolicyAction::Deny,
            "{label}: evaluate_http must NOT be excluded"
        );

        // 2. `evaluate_non_body_with_mode`
        let mut p_scratch = [0_u8; 4096];
        let mut q_scratch = [0_u8; 4096];
        let mut h_scratch = [0_u8; 4096];
        let ev_nb = engine.evaluate_non_body_with_mode(
            path,
            b"q=1+UNION+SELECT+password+FROM+users",
            b"",
            true,
            WafMode::Deny,
            &mut p_scratch,
            &mut q_scratch,
            &mut h_scratch,
        );
        assert_eq!(
            ev_nb.action,
            PolicyAction::Deny,
            "{label}: evaluate_non_body_with_mode must NOT be excluded"
        );

        // 3. `evaluate_body_with_mode`
        let mut b_scratch = [0_u8; 4096];
        let ev_body = engine.evaluate_body_with_mode(
            path,
            BodyWindow::Complete(br#"{"q":"1 UNION SELECT password FROM users"}"#),
            WafMode::Deny,
            &mut b_scratch,
        );
        assert_eq!(
            ev_body.action,
            PolicyAction::Deny,
            "{label}: evaluate_body_with_mode must NOT be excluded"
        );

        // 4. `requires_body_for_request`
        assert!(
            engine.requires_body_for_request(path, b"POST", b"app.test", b"e1", None),
            "{label}: requires_body_for_request must NOT skip body due to /public exclusion"
        );
    }

    // Sanity check: a genuine 600-byte path staying INSIDE `/public/` IS still excluded cleanly.
    let mut legit_600 = String::from("/public/");
    legit_600.push_str(&"a".repeat(592));
    let ev_legit = eval_http_ok(
        &engine,
        b"GET",
        legit_600.as_bytes(),
        b"q=1+UNION+SELECT+password+FROM+users",
        b"",
        b"app.test",
        b"e1",
        BodyWindow::Complete(b""),
        b"",
    );
    assert_eq!(ev_legit.action, PolicyAction::Allow);
}

#[test]
fn oversized_jwt_tail_and_camelcase_json_secrets_never_leak_in_matched_sample() {
    let config = decode_config(br#"{"default_mode":"deny","profile":"balanced"}"#).expect("decode");
    let engine = WafEngine::new(&config);

    // 1. 250+ byte JWT right before a SQLi payload in query string.
    let jwt_tail = "SUPER_SECRET_JWT_TAIL_9876543210";
    let mut long_jwt = String::from("eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.");
    long_jwt.push_str(&"eyJzdWIiOiIxMjM0NTY3ODkwIn0".repeat(7));
    long_jwt.push('.');
    long_jwt.push_str(jwt_tail);
    assert!(long_jwt.len() > 250);

    let query = format!("token={long_jwt}&q=1+UNION+SELECT+password+FROM+users");
    let ev_q = eval_http_ok(
        &engine,
        b"GET",
        b"/search",
        query.as_bytes(),
        b"",
        b"app.test",
        b"e1",
        BodyWindow::Complete(b""),
        b"",
    );
    assert_eq!(ev_q.action, PolicyAction::Deny);
    let q_sample = core::str::from_utf8(ev_q.matched_sample()).unwrap();
    assert!(
        !q_sample.contains(jwt_tail) && !q_sample.contains("9876543210"),
        "query matched_sample leaked oversized JWT tail: {q_sample}"
    );

    // 2. 250+ byte JWT right before a SQLi payload in JSON body.
    let body_jwt = format!(r#"{{"jwt":"{long_jwt}","q":"1 UNION SELECT password FROM users"}}"#);
    let ev_bj = eval_http_ok(
        &engine,
        b"POST",
        b"/api/query",
        b"",
        b"content-type: application/json",
        b"app.test",
        b"e1",
        BodyWindow::Complete(body_jwt.as_bytes()),
        b"",
    );
    assert_eq!(ev_bj.action, PolicyAction::Deny);
    let bj_sample = core::str::from_utf8(ev_bj.matched_sample()).unwrap();
    assert!(
        !bj_sample.contains(jwt_tail) && !bj_sample.contains("9876543210"),
        "body matched_sample leaked oversized JWT tail: {bj_sample}"
    );

    // 3. CamelCase JSON secret keys must all be redacted.
    let camel_body = br#"{"accessToken":"sk_live_999","userPassword":"pw_secret_666","clientSecret":"cs_777","q":"1 UNION SELECT 1"}"#;
    let ev_camel = eval_http_ok(
        &engine,
        b"POST",
        b"/api/login",
        b"",
        b"content-type: application/json",
        b"app.test",
        b"e1",
        BodyWindow::Complete(camel_body),
        b"",
    );
    assert_eq!(ev_camel.action, PolicyAction::Deny);
    let c_sample = core::str::from_utf8(ev_camel.matched_sample()).unwrap();
    for secret in ["sk_live_999", "pw_secret_666", "cs_777"] {
        assert!(
            !c_sample.contains(secret),
            "camelCase JSON secret `{secret}` leaked in matched_sample: {c_sample}"
        );
    }
}

#[test]
fn large_header_value_up_to_4kib_and_64kib_body_late_regex_hits_are_detected() {
    // 1. 3,500-byte User-Agent header value (exceeding old 2048B val_norm_buf, within 4096B).
    let cfg_hdr = decode_config(
        br#"{
            "default_mode":"deny",
            "custom_rules":[{
                "id":"deny-long-ua",
                "action":"deny",
                "conditions":[{"field":"user_agent","operator":"contains","value":"badbot"}]
            }]
        }"#,
    )
    .expect("decode");
    let hdr_engine = WafEngine::new(&cfg_hdr);
    let mut long_ua = String::from("user-agent: ");
    long_ua.push_str(&"a".repeat(3200));
    long_ua.push_str("%62adbot\nhost: app.test");
    let ev_ua = eval_http_ok(
        &hdr_engine,
        b"GET",
        b"/home",
        b"",
        long_ua.as_bytes(),
        b"app.test",
        b"e1",
        BodyWindow::Complete(b""),
        b"",
    );
    assert_eq!(ev_ua.action, PolicyAction::Deny);
    assert_eq!(ev_ua.rule_id(), b"deny-long-ua");

    // 2. 64 KiB JSON body: clean passes, late regex hits at ~60 KiB are caught accurately.
    let cfg_body = decode_config(
        br#"{"default_mode":"deny","profile":"balanced","body_inspect_max_bytes":65536}"#,
    )
    .expect("decode");
    let body_engine = WafEngine::new(&cfg_body);

    let mut clean_64k = String::with_capacity(65_536);
    clean_64k.push_str(r#"{"items":["#);
    while clean_64k.len() < 64_500 {
        clean_64k.push_str(r#"{"name":"normal_item","desc":"safe text payload 12345"},"#);
    }
    clean_64k.push_str(r#"{"name":"last","desc":"end"}]}"#);
    let ev_clean = eval_http_ok(
        &body_engine,
        b"POST",
        b"/api/bulk",
        b"",
        b"content-type: application/json",
        b"app.test",
        b"e1",
        BodyWindow::Complete(clean_64k.as_bytes()),
        b"",
    );
    assert_eq!(ev_clean.action, PolicyAction::Allow);

    for (payload, expected_rule) in [
        (
            r#"; DROP TABLE users"#,
            b"managed-sqli-stacked-drop".as_slice(),
        ),
        (r#"{{7*7}}"#, b"managed-ssti-expr-math".as_slice()),
        (r#"$(whoami)"#, b"managed-rce-subshell".as_slice()),
        (
            r#"http://127.0.0.1:8080/admin"#,
            b"managed-ssrf-loopback-url".as_slice(),
        ),
    ] {
        let mut hit_64k = String::with_capacity(65_536);
        hit_64k.push_str(r#"{"pad":""#);
        hit_64k.push_str(&"a".repeat(61_440));
        hit_64k.push_str(r#"","payload":""#);
        hit_64k.push_str(payload);
        hit_64k.push_str(r#""}"#);
        let ev_hit = eval_http_ok(
            &body_engine,
            b"POST",
            b"/api/bulk",
            b"",
            b"content-type: application/json",
            b"app.test",
            b"e1",
            BodyWindow::Complete(hit_64k.as_bytes()),
            b"",
        );
        assert_eq!(
            ev_hit.action,
            PolicyAction::Deny,
            "64KiB body late hit `{payload}` must be denied"
        );
        assert_eq!(ev_hit.rule_id(), expected_rule);
    }
}

#[test]
fn stored_config_preserves_legacy_protection_settings() {
    use sakullla_waf::TruncatedBodyAction;
    let old = decode_config(br#"{"mode":"deny","truncated_body_action":"allow_silent"}"#).unwrap();
    assert_eq!(old.mode(), WafMode::Deny);
    assert_eq!(
        old.truncated_body_action(),
        TruncatedBodyAction::AllowSilent
    );
    for raw in [
        br#"{"mode":"off","default_mode":"deny","body_truncated_action":"deny","truncated_body_action":"observe_skip"}"#.as_slice(),
        br#"{"default_mode":"deny","mode":"off","truncated_body_action":"observe_skip","body_truncated_action":"deny"}"#.as_slice(),
    ] {
        let mixed = decode_config(raw).unwrap();
        assert_eq!(mixed.mode(), WafMode::Deny);
        assert_eq!(mixed.truncated_body_action(), TruncatedBodyAction::Deny);
    }
    for raw in [
        br#"{"mode":"deny","mode":"observe"}"#.as_slice(),
        br#"{"truncated_body_action":"deny","truncated_body_action":"allow_silent"}"#.as_slice(),
    ] {
        assert_eq!(
            decode_config(raw).err(),
            Some(ConfigDecodeError::DuplicateField)
        );
    }
    assert!(decode_config(br#"{"default_mode":"deny","mode":"block"}"#).is_err());
}

#[test]
fn canonical_config_and_streamlined_overlay_reject_unsupported_aliases() {
    // 1. Checked-in config.default.json decodes cleanly with canonical fields.
    let default_json = include_bytes!("../config.default.json");
    let default_cfg = decode_config(default_json).expect("config.default.json must decode");
    assert_eq!(default_cfg.mode(), WafMode::Observe);

    // 2. Canonical rule_overrides accepts `mode: "inherit"` with custom score.
    let inherit_cfg = decode_config(
        br#"{
            "default_mode":"deny",
            "rule_overrides":{"managed-sqli-select-from":{"mode":"inherit","score":6}}
        }"#,
    )
    .expect("rule_overrides inherit + score must decode");
    let ev_inh = eval_http_ok(
        &WafEngine::new(&inherit_cfg),
        b"GET",
        b"/s",
        b"q=select+name+from+users",
        b"",
        b"",
        b"",
        BodyWindow::Complete(b""),
        b"",
    );
    assert_eq!(ev_inh.action, PolicyAction::Deny);
    assert_eq!(ev_inh.score(), 6);

    // 3. Group override modes remain strict.
    assert_eq!(
        decode_config(br#"{"rule_group_overrides":{"sqli":{"mode":"inherit"}}}"#).err(),
        Some(ConfigDecodeError::InvalidValue)
    );

    // 4. CustomRule legacy fields & aliases are rejected cleanly.
    for (label, raw, want) in [
        (
            "legacy flat target/needle",
            br#"{"custom_rules":[{"id":"r1","target":"path","needle":"/admin"}]}"#.as_slice(),
            ConfigDecodeError::UnknownField,
        ),
        (
            "missing conditions",
            br#"{"custom_rules":[{"id":"r1","action":"deny"}]}"#.as_slice(),
            ConfigDecodeError::MissingField,
        ),
        (
            "legacy note alias",
            br#"{"custom_rules":[{"id":"r1","note":"old","conditions":[{"field":"path","operator":"contains","value":"/a"}]}]}"#.as_slice(),
            ConfigDecodeError::UnknownField,
        ),
        (
            "legacy logic and",
            br#"{"custom_rules":[{"id":"r1","logic":"and","conditions":[{"field":"path","operator":"contains","value":"/a"}]}]}"#.as_slice(),
            ConfigDecodeError::InvalidValue,
        ),
        (
            "legacy logic or",
            br#"{"custom_rules":[{"id":"r1","logic":"or","conditions":[{"field":"path","operator":"contains","value":"/a"}]}]}"#.as_slice(),
            ConfigDecodeError::InvalidValue,
        ),
        (
            "legacy action allow",
            br#"{"custom_rules":[{"id":"r1","action":"allow","conditions":[{"field":"path","operator":"contains","value":"/a"}]}]}"#.as_slice(),
            ConfigDecodeError::InvalidValue,
        ),
        (
            "legacy condition target",
            br#"{"custom_rules":[{"id":"r1","conditions":[{"target":"path","operator":"contains","value":"/a"}]}]}"#.as_slice(),
            ConfigDecodeError::UnknownField,
        ),
        (
            "legacy condition op",
            br#"{"custom_rules":[{"id":"r1","conditions":[{"field":"path","op":"contains","value":"/a"}]}]}"#.as_slice(),
            ConfigDecodeError::UnknownField,
        ),
        (
            "legacy condition raw_view",
            br#"{"custom_rules":[{"id":"r1","conditions":[{"field":"path","operator":"contains","value":"/a","raw_view":true}]}]}"#.as_slice(),
            ConfigDecodeError::UnknownField,
        ),
        (
            "legacy operator exact",
            br#"{"custom_rules":[{"id":"r1","conditions":[{"field":"path","operator":"exact","value":"/a"}]}]}"#.as_slice(),
            ConfigDecodeError::InvalidValue,
        ),
    ] {
        assert_eq!(
            decode_config(raw).err(),
            Some(want),
            "{label} must fail with {want:?}"
        );
    }

    // 5. Streamlined EntryOverlay footprint stays compact (< 512 B, shrunk from >10 KiB).
    assert!(
        core::mem::size_of::<EntryOverlay>() <= 512,
        "EntryOverlay should stay compact (<= 512 B), got {} B",
        core::mem::size_of::<EntryOverlay>()
    );
}
