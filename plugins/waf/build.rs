#[path = "src/regex.rs"]
#[allow(dead_code)]
mod regex;

use std::{env, fs, path::PathBuf};

const TARGET_PATH: u8 = 1 << 0;
const TARGET_QUERY: u8 = 1 << 1;
const TARGET_HEADERS: u8 = 1 << 2;
const TARGET_BODY: u8 = 1 << 3;
const TARGET_METHOD: u8 = 1 << 4;

struct ParsedRule {
    id: String,
    category_enum: &'static str,
    score: u8,
    profile_enum: &'static str,
    target_mask: u8,
    view_enum: &'static str,
    matcher: ParsedMatcher,
    mask_lo: u64,
    mask_hi: u64,
}

enum ParsedMatcher {
    Literal(String),
    Tokens(Vec<String>),
    Regex {
        inst_start: usize,
        inst_len: usize,
        class_start: usize,
        class_len: usize,
        start_anchored: bool,
    },
}

fn main() {
    println!("cargo:rerun-if-changed=rules/managed.rules");
    println!("cargo:rerun-if-changed=src/regex.rs");
    if env::var("CARGO_CFG_TARGET_ARCH").as_deref() == Ok("wasm32") {
        println!("cargo:rustc-link-arg=--export-memory");
        println!("cargo:rustc-link-arg=--max-memory=16777216");
    }

    let source = fs::read_to_string("rules/managed.rules").expect("read managed WAF rules");
    let mut raw_rows: Vec<(String, Vec<String>, usize)> = Vec::new();
    for (line_number, line) in source.lines().enumerate() {
        let trimmed = line.trim();
        if trimmed.is_empty() || trimmed.starts_with('#') {
            continue;
        }
        let fields: Vec<String> = line.split('\t').map(|s| s.trim().to_owned()).collect();
        assert_eq!(
            fields.len(),
            12,
            "managed.rules line {} must have 12 tab-separated fields, got {}",
            line_number + 1,
            fields.len()
        );
        raw_rows.push((fields[0].clone(), fields, line_number + 1));
    }

    // Sort deterministically by rule ID before emitting regex pools and rule table.
    raw_rows.sort_by(|a, b| a.0.cmp(&b.0));
    for window in raw_rows.windows(2) {
        assert_ne!(
            window[0].0, window[1].0,
            "duplicate managed rule id: {}",
            window[0].0
        );
    }

    let mut all_insts: Vec<regex::Inst> = Vec::new();
    let mut all_classes: Vec<regex::CharClass> = Vec::new();
    let mut rules: Vec<ParsedRule> = Vec::with_capacity(raw_rows.len());
    let mut seen_categories = [false; 10];

    for (id, fields, line_no) in raw_rows {
        assert!(
            valid_id(id.as_bytes()),
            "invalid managed rule id `{id}` at line {line_no}"
        );
        let (category_enum, cat_idx) = match fields[1].as_str() {
            "sqli" => ("Category::Sqli", 0),
            "xss" => ("Category::Xss", 1),
            "rce" => ("Category::Rce", 2),
            "lfi" => ("Category::Lfi", 3),
            "ssrf" => ("Category::Ssrf", 4),
            "xxe" => ("Category::Xxe", 5),
            "ssti" => ("Category::Ssti", 6),
            "sensitive_file" => ("Category::SensitiveFile", 7),
            "scanner_ua" => ("Category::ScannerUa", 8),
            "protocol_anomaly" => ("Category::ProtocolAnomaly", 9),
            other => panic!("unknown category `{other}` at line {line_no}"),
        };
        seen_categories[cat_idx] = true;

        let score: u8 = fields[2]
            .parse()
            .unwrap_or_else(|_| panic!("invalid score `{}` at line {line_no}", fields[2]));
        assert!(
            (1..=10).contains(&score),
            "score out of range 1..=10 at line {line_no}"
        );

        let profile_enum = match fields[3].as_str() {
            "relaxed" => "WafProfile::Relaxed",
            "balanced" => "WafProfile::Balanced",
            "strict" => "WafProfile::Strict",
            other => panic!("unknown min_profile `{other}` at line {line_no}"),
        };

        let mut target_mask = 0_u8;
        for target in fields[4].split(',') {
            match target.trim() {
                "path" => target_mask |= TARGET_PATH,
                "query" => target_mask |= TARGET_QUERY,
                "headers" => target_mask |= TARGET_HEADERS,
                "body" => target_mask |= TARGET_BODY,
                "method" => target_mask |= TARGET_METHOD,
                other => panic!("unknown target `{other}` at line {line_no}"),
            }
        }
        assert!(
            target_mask != 0,
            "empty targets for rule `{id}` at line {line_no}"
        );

        let view_enum = match fields[5].as_str() {
            "norm" => "InspectView::Normalized",
            "raw" => "InspectView::Raw",
            "canon" => "InspectView::Canonical",
            "both" => "InspectView::Both",
            other => panic!("unknown view `{other}` at line {line_no}"),
        };

        let pattern = &fields[7];
        assert!(
            pattern.is_ascii() && pattern.len() >= 2,
            "pattern must be ASCII >= 2 bytes for rule `{id}` at line {line_no}"
        );

        // Validate bilingual metadata fields are present.
        for col in 8..12 {
            assert!(
                !fields[col].is_empty(),
                "missing metadata column {col} for rule `{id}` at line {line_no}"
            );
        }

        let (matcher, mask_lo, mask_hi) = match fields[6].as_str() {
            "lit" => {
                let lower = pattern.to_ascii_lowercase();
                let (lo, hi) = ascii_mask(lower.as_bytes());
                (ParsedMatcher::Literal(lower), lo, hi)
            }
            "tokens" => {
                let parts: Vec<String> = pattern
                    .split("&&")
                    .map(|p| p.to_ascii_lowercase())
                    .collect();
                assert!(
                    (2..=4).contains(&parts.len()),
                    "tokens rule `{id}` must have 2..=4 tokens at line {line_no}"
                );
                let mut lo = 0_u64;
                let mut hi = 0_u64;
                for part in &parts {
                    assert!(
                        part.len() >= 2,
                        "token too short in rule `{id}` at line {line_no}"
                    );
                    let (plo, phi) = ascii_mask(part.as_bytes());
                    lo |= plo;
                    hi |= phi;
                }
                (ParsedMatcher::Tokens(parts), lo, hi)
            }
            "regex" => {
                let compiled = regex::Regex::compile(pattern.as_bytes()).unwrap_or_else(|err| {
                    panic!("invalid managed regex `{pattern}` for rule `{id}` at line {line_no}: {err:?}")
                });
                let inst_start = all_insts.len();
                let inst_len = compiled.insts().len();
                all_insts.extend_from_slice(compiled.insts());
                let class_start = all_classes.len();
                let class_len = compiled.classes().len();
                all_classes.extend_from_slice(compiled.classes());
                (
                    ParsedMatcher::Regex {
                        inst_start,
                        inst_len,
                        class_start,
                        class_len,
                        start_anchored: compiled.is_start_anchored(),
                    },
                    0,
                    0,
                )
            }
            other => panic!("unknown match_kind `{other}` at line {line_no}"),
        };

        rules.push(ParsedRule {
            id,
            category_enum,
            score,
            profile_enum,
            target_mask,
            view_enum,
            matcher,
            mask_lo,
            mask_hi,
        });
    }

    assert!(
        rules.len() >= 100 && rules.len() <= 256,
        "managed rules count {} out of expected bounds 100..=256",
        rules.len()
    );
    assert!(
        seen_categories.iter().all(|&seen| seen),
        "all 10 managed rule categories must be populated"
    );

    let mut out = String::from(
        "// @generated by plugins/waf/build.rs; deterministic managed rule tables.\n\n",
    );
    out.push_str(&format!(
        "pub(crate) const MANAGED_RULE_COUNT: usize = {};\n\n",
        rules.len()
    ));

    // Emit flat compiled regex instructions table.
    out.push_str("pub(crate) static MANAGED_REGEX_INSTS: &[crate::engine::regex::Inst] = &[\n");
    for inst in &all_insts {
        let op_name = match inst.op {
            regex::Op::Match => "Match",
            regex::Op::Byte => "Byte",
            regex::Op::Any => "Any",
            regex::Op::Class => "Class",
            regex::Op::Jump => "Jump",
            regex::Op::Split => "Split",
            regex::Op::AnchorStart => "AnchorStart",
            regex::Op::AnchorEnd => "AnchorEnd",
            regex::Op::WordBoundary => "WordBoundary",
            regex::Op::NotWordBoundary => "NotWordBoundary",
        };
        out.push_str(&format!(
            "    crate::engine::regex::Inst {{ op: crate::engine::regex::Op::{op_name}, a: {}, b: {} }},\n",
            inst.a, inst.b
        ));
    }
    out.push_str("];\n\n");

    // Emit flat compiled regex character classes table.
    out.push_str(
        "pub(crate) static MANAGED_REGEX_CLASSES: &[crate::engine::regex::CharClass] = &[\n",
    );
    for class in &all_classes {
        out.push_str(&format!(
            "    crate::engine::regex::CharClass {{ bits: [{:#018x}, {:#018x}, {:#018x}, {:#018x}] }},\n",
            class.bits[0], class.bits[1], class.bits[2], class.bits[3]
        ));
    }
    out.push_str("];\n\n");

    // Emit main managed rules table.
    out.push_str("pub(crate) static MANAGED_RULES: &[ManagedRule] = &[\n");
    for rule in &rules {
        let matcher_expr = match &rule.matcher {
            ParsedMatcher::Literal(lit) => {
                format!("ManagedMatcher::Literal({:?}.as_bytes())", lit)
            }
            ParsedMatcher::Tokens(parts) => {
                let items: Vec<String> = parts
                    .iter()
                    .map(|p| format!("{:?}.as_bytes()", p))
                    .collect();
                format!("ManagedMatcher::Tokens(&[{}])", items.join(", "))
            }
            ParsedMatcher::Regex {
                inst_start,
                inst_len,
                class_start,
                class_len,
                start_anchored,
            } => format!(
                "ManagedMatcher::Regex {{ inst_start: {inst_start}, inst_len: {inst_len}, class_start: {class_start}, class_len: {class_len}, start_anchored: {start_anchored} }}"
            ),
        };
        out.push_str(&format!(
            "    ManagedRule {{ id: {:?}, category: {}, score: {}, min_profile: {}, target_mask: {:#04x}, view: {}, matcher: {}, mask_lo: {:#018x}, mask_hi: {:#018x} }},\n",
            rule.id,
            rule.category_enum,
            rule.score,
            rule.profile_enum,
            rule.target_mask,
            rule.view_enum,
            matcher_expr,
            rule.mask_lo,
            rule.mask_hi,
        ));
    }
    out.push_str("];\n\n");

    // Emit non-body and body rule index slices.
    let non_body: Vec<String> = rules
        .iter()
        .enumerate()
        .filter(|(_, r)| (r.target_mask & !TARGET_BODY) != 0)
        .map(|(idx, _)| idx.to_string())
        .collect();
    out.push_str(&format!(
        "pub(crate) static MANAGED_NON_BODY_INDICES: &[u16] = &[{}];\n\n",
        non_body.join(", ")
    ));

    let body: Vec<String> = rules
        .iter()
        .enumerate()
        .filter(|(_, r)| (r.target_mask & TARGET_BODY) != 0)
        .map(|(idx, _)| idx.to_string())
        .collect();
    out.push_str(&format!(
        "pub(crate) static MANAGED_BODY_INDICES: &[u16] = &[{}];\n",
        body.join(", ")
    ));

    let output = PathBuf::from(env::var_os("OUT_DIR").expect("OUT_DIR")).join("managed_rules.rs");
    fs::write(output, out).expect("write managed WAF tables");
}

fn valid_id(value: &[u8]) -> bool {
    !value.is_empty()
        && value.len() <= 48
        && value.first().is_some_and(u8::is_ascii_lowercase)
        && value
            .iter()
            .all(|byte| byte.is_ascii_lowercase() || byte.is_ascii_digit() || *byte == b'-')
}

fn ascii_mask(bytes: &[u8]) -> (u64, u64) {
    let mut lo = 0_u64;
    let mut hi = 0_u64;
    for &byte in bytes {
        if byte < 64 {
            lo |= 1_u64 << byte;
        } else if byte < 128 {
            hi |= 1_u64 << (byte - 64);
        }
    }
    (lo, hi)
}
