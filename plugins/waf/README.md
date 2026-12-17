# Sakullla WAF

Official dual-face package: a control-plane `rpc-service` dedicated management console (`ui.route`) plus a nested Agent `nre:policy/v1` WebAssembly policy (`http.request`). Operators install one plugin; the host attaches the policy instance to HTTP entries and exposes the management page as the operator path.

## Detection engine & policy capabilities

- **Multi-layer bounded normalization**: Deterministic, non-expanding request decoding (up to 2-pass URL percent-decoding, query/form `+` to space, HTML named/decimal/hex entities, SQL inline and MySQL conditional comment folding, null-byte removal, and canonical path segment resolution) alongside raw views for literal/protocol checks.
- **Managed ruleset (119 rules across 10 categories)**: Covers `sqli`, `xss`, `rce`, `lfi`, `ssrf`, `xxe`, `ssti`, `sensitive_file`, `scanner_ua`, and `protocol_anomaly`, with `Body` coverage for payload-applicable rules, risk scores, minimum protection profiles, and bilingual Chinese/English metadata.
- **Protection profiles & anomaly scoring**: Three profiles (`relaxed` threshold 8, `balanced` threshold 5, `strict` threshold 3), customizable anomaly thresholds, per-group and per-rule overrides (`deny`, `observe`, `off`, custom score), and configurable truncated-body handling (`allow_silent`, `observe_skip`, `deny`) with bounded body inspection (`4096..65536` bytes).
- **Thousand-rule custom policies & linear-time safe regex**: Up to 1,024 custom rules (up to 8 conditions per rule, `all`/`any` logic, `contains`/`equals`/`prefix`/`suffix`/`glob`/`regex`/`cidr`/`gt`/`lt`, `negate`, `raw`, actions `deny`/`observe`/`allow_skip`/`score`, priorities) and up to 1,024 multi-dimensional exclusions (`rule_id`, `rule_group`, `path`/`path_prefix`, `method`, `entry_id`, `host`). Regex rules use a zero-backtracking Thompson NFA that rejects backreferences, lookarounds, and excessive complexity at config validation time.
- **Request-side QPS rate limiting & adaptive tiered bans**: Up to 128 QPS rules (per-source and global GCRA buckets, dynamic slowdown penalties, and tiered temporary bans) plus anomaly-score/violation adaptive bans backed by node-local `waf:` atomic state (`429 Too Many Requests` + `Retry-After`). Rate counters and active bans operate per node locally without cross-node synchronization.
- **Structured per-entry overlays & v0.2.4 backward compatibility**: Supports both legacy v0.2.4 configs (`{"mode","custom_rules","exclusions"}`) and legacy `{"mode":"observe|deny"}` overlays, as well as structured entry overlays up to 32 KiB (`mode`, `profile`, `anomaly_threshold`, `truncated_body_action`, `disabled_groups`, `rule_overrides`, `exclusions`, `rate_rules`, `block_response`).

## Control-plane API & workflow

- **Overview, settings & presets**: `GET /api/overview`, `GET/PUT /api/settings`, `GET /api/presets`, `POST /api/presets/apply` (with dry-run preview for `standard_web`, `emby_media`, `api_service`, `strict_admin`, and `observe_audit`).
- **Managed & custom rules**: `GET /api/managed-rules`, `PUT /api/managed-rules/groups/{group}`, `PUT /api/managed-rules/{id}`; `GET/POST /api/rules`, `PUT/DELETE /api/rules/{id}`, `POST /api/rules/bulk`, atomic `POST /api/rules/import` (with per-item validation errors), and `GET /api/rules/export`.
- **Exclusions & entries**: `GET/POST /api/exclusions`, `PUT/DELETE /api/exclusions/{id}`, `POST /api/exclusions/bulk`, `POST /api/exclusions/import`, `GET /api/exclusions/export`; `GET /api/entries`, `PUT /api/entries/{id}/overlay`, plus legacy `/api/state`, `/api/mode`, `/api/entries/mode`, `/api/entries/mode-all`, and `/api/custom-rules`.
- **Rate limits & active bans**: `GET/POST /api/rate-rules`, `PUT/DELETE /api/rate-rules/{id}`, `GET/PUT /api/adaptive-ban`, `GET /api/bans`, and `DELETE /api/bans` / `POST /api/bans/unban` via `HostRuntimePolicyStateManage` (strictly scoped to `waf:ban:` keys; degrades gracefully when a node is offline).
- **Diagnostics & dry-run simulator**: `GET /api/events` forwards server-side filters and cursor pagination, projects enriched `PolicyEvent` fields (including redacted `matched_sample`), and computes window-scoped Top aggregations (`top_rules`, `top_paths`, `top_sources`, `top_categories`). `POST /api/simulate` evaluates requests purely in memory with zero side effects using the same normalization, regex, scoring, exclusion, and redaction contract as the WebAssembly guest.

## Ownership and uninstall

The manifest declares `instances`, `config`, `owned_data`, and `grants` as `delete`. Configuration uses host-managed instance storage. Stopping a generation revokes its UI handle and releases in-memory configuration; the generic host uninstall path deletes plugin-owned state and grants without touching shared platform resources or audit history.

## Verification

- Go control plane & simulator: `go test -race -count=1 ./plugins/waf/...` and `go vet ./plugins/waf/...`
- Official plugin build & ABI checks: `go run ./cmd/nre-ci plugin --id waf`
- UI browser verification: `node --test plugins/waf/testing/ui/agents.test.mjs` and `node plugins/waf/testing/ui/run.mjs`
