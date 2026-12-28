# WAF and IP access control

Since 0.5.0, the Web firewall and the former `ip-policy` plugin share
one console and one Agent artifact, `artifacts/waf.wasm`. The control plane
projects two independently configured stages. The Agent loads only the stages
enabled for that entry.

Version 0.5.2 checks both ends of candidate literals in batches, then verifies
each possible match in order. This reduces repeated scans on forms and URLs.
The Web check retains its 20 ms budget. The default inspection window is
8 KiB. Larger windows require more work, especially on form submissions.
See the [benchmarks](../../docs/performance/plugin-experience.md) before
raising the limit on a busy node.

## Choose the protection you need

Open the WAF overview. **Global Web protection** and **Global IP access control**
each have an independent switch. Both apply across nodes. The node selector
changes the displayed activity. To disable Web checks on just one HTTP site,
choose **Sites** and set that site to **Off**.

If the reply to a switch change is lost, the console reads back the current
settings once without repeating the write. Version 0.5.3 shows the progress
and the verified state. If the result is unknown, both switches stay disabled
until a successful refresh. Check the node's applied revision after saving.
An offline node keeps its last applied configuration until it syncs.

| Web | IP | HTTP requests | TCP, UDP and managed listeners |
| --- | --- | --- | --- |
| On | On | IP checks first, then Web | IP only |
| On | Off | Web only | Neither |
| Off | On | IP only, no WAF body read | IP only |
| Off | Off | Neither | Neither |

The table describes this package. A separately bound `rate-limit` policy still
runs in its usual position between IP and Web on HTTP. **Off** removes the
stage, including observation, evaluation and new events. It keeps saved rules,
bindings and past events. **Observe** runs the checks and records matches.
An enforced IP denial stops the chain before Web inspection.

- New sites inherit the Web default. A site can follow the default, observe,
  block or skip Web checks. Its IP rules remain independent.
- Under **IP access control**, choose a node and an entry to set its mode or
  exception rules. The current host pages through authorized targets in groups
  of 64 and reads details for the selected entry. Older list APIs have a single
  global 64-entry limit. The console reports a possible truncation.
- Use the data tab to bind a geographic dataset. Keep a known-good version
  available when changing sources. The IP config and overlay retain the
  `sakullla.ip-policy/v1` and `sakullla.ip-policy-overlay/v1` formats.

## Upgrade from a separate IP policy

Upgrade the control plane and Agents to versions that support both stages
before activating this package. Keep the old IP instance installed. The host
verifies the official packages and expects a single source and destination in
the same resource group, valid typed mode settings, no pending source change
and an unused destination IP configuration. Resolve any conflict before
retrying. Do not prepopulate `ip_policy` in the default configuration.

The old instance remains active while the candidate is pending. A successful
promotion moves global settings, entry modes, overlays and dataset bindings
together. A disabled source stays disabled. Existing chain references and audit
history survive the transition. Old console bookmarks open the IP tab, and old
API writes return HTTP 410. A failed activation leaves the source in place.
After adoption a Web-only rollback cannot preserve the IP rules and is refused.

## Detection engine & policy capabilities

- **Multi-layer bounded normalization**: Deterministic, non-expanding request decoding (up to 2-pass URL percent-decoding, query/form `+` to space, HTML named/decimal/hex entities, SQL inline and MySQL conditional comment folding, null-byte removal, and canonical path segment resolution) alongside raw views for literal/protocol checks.
- **Managed ruleset (119 rules across 10 categories)**: Covers `sqli`, `xss`, `rce`, `lfi`, `ssrf`, `xxe`, `ssti`, `sensitive_file`, `scanner_ua`, and `protocol_anomaly`, with `Body` coverage for payload-applicable rules, risk scores, minimum protection profiles, and bilingual Chinese/English metadata.
- **Protection profiles & anomaly scoring**: Three profiles (`relaxed` threshold 8, `balanced` threshold 5, `strict` threshold 3), customizable anomaly thresholds, per-group and per-rule overrides (`deny`, `observe`, `off`, custom score), and configurable truncated-body handling (`allow_silent`, `observe_skip`, `deny`) with bounded body inspection (`4096..65536` bytes).
- **Thousand-rule custom policies & linear-time safe regex**: Up to 1,024 custom rules (up to 8 conditions per rule, `all`/`any` logic, `contains`/`equals`/`prefix`/`suffix`/`glob`/`regex`/`cidr`/`gt`/`lt`, `negate`, `raw`, actions `deny`/`observe`/`allow_skip`/`score`, priorities) and up to 1,024 multi-dimensional exclusions (`rule_id`, `rule_group`, `path`/`path_prefix`, `method`, `entry_id`, `host`). Regex rules use a zero-backtracking Thompson NFA that rejects backreferences, lookarounds, and excessive complexity at config validation time.
- **Request-side QPS rate limiting & adaptive tiered bans**: Up to 128 QPS rules (per-source and global GCRA buckets, dynamic slowdown penalties, and tiered temporary bans) plus anomaly-score/violation adaptive bans backed by node-local `waf:` atomic state (`429 Too Many Requests` + `Retry-After`). Rate counters and active bans operate per node locally without cross-node synchronization.
- **Streamlined per-entry overlays**: Structured per-entry overrides up to 32 KiB (`mode` `"observe"|"deny"|"off"`, `profile`, `anomaly_threshold`, `body_inspect_max_bytes`, `body_truncated_action`, `disabled_groups`, `block_response`), with `{}` or `{"reset":true}` clearing back to global inheritance.

## Control-plane API & workflow

`PUT /api/settings` accepts partial changes such as `{"web_enabled":false}`
or `{"ip_enabled":false}`. An omitted switch stays unchanged. IP state is
read through `GET /api/ip/state` with optional `section=entries`, `entry`,
`events` or `datasets`. The write paths are `/api/ip/config`,
`/api/ip/entry-mode`, `/api/ip/entry-rules`, `/api/ip/binding` and
`/api/ip/dataset`. Read-only users can inspect state without write controls.

- **Overview, settings & presets**: `GET /api/overview`, `GET/PUT /api/settings`, `GET /api/presets`, `POST /api/presets/apply` (with dry-run preview for `standard_web`, `emby_media`, `api_service`, `strict_admin`, and `observe_audit`).
- **Managed & custom rules**: `GET /api/managed-rules` (with 10-category summary matrix), `PUT /api/managed-rules/groups/{group}`, `PUT /api/managed-rules/{id}`; `GET/POST /api/rules`, `PUT/DELETE /api/rules/{id}`, `POST /api/rules/bulk`, atomic `POST /api/rules/import` (with per-item validation errors), and `GET /api/rules/export`.
- **Exclusions & entries**: `GET/POST /api/exclusions`, `PUT/DELETE /api/exclusions/{id}`, `POST /api/exclusions/bulk`, `POST /api/exclusions/import`, `GET /api/exclusions/export`; `GET /api/entries`, `PUT /api/entries/{id}/overlay`, `POST /api/entries/mode-all`, plus read-only `GET /api/state`.
- **Rate limits & active bans**: `GET/POST /api/rate-rules`, `PUT/DELETE /api/rate-rules/{id}`, `GET/PUT /api/adaptive-ban`, `GET /api/bans`, and `DELETE /api/bans` / `POST /api/bans/unban` via `HostRuntimePolicyStateManage` (strictly scoped to `waf:ban:` keys; degrades gracefully when a node is offline).
- **Diagnostics & dry-run simulator**: `GET /api/events` forwards server-side filters and cursor pagination, projects enriched `PolicyEvent` fields (including redacted `matched_sample`), and computes window-scoped Top aggregations (`top_rules`, `top_paths`, `top_sources`, `top_categories`). `POST /api/simulate` evaluates requests purely in memory with zero side effects using the same normalization, regex, scoring, exclusion, and redaction contract as the WebAssembly guest.

## Ownership and uninstall

The manifest declares `instances`, `config`, `owned_data`, and `grants` as `delete`. Configuration uses host-managed instance storage. Stopping a generation revokes its UI handle and releases in-memory configuration; the generic host uninstall path deletes plugin-owned state and grants without touching shared platform resources or audit history.

## Verification

- Go control plane & simulator: `go test -race -count=1 ./plugins/waf/...` and `go vet ./plugins/waf/...`
- Official plugin build & ABI checks: `go run ./cmd/nre-ci plugin --id waf`
- UI browser verification: `node --test plugins/waf/testing/ui/agents.test.mjs plugins/waf/testing/ui/latency.test.mjs`, `node plugins/waf/testing/ui/run.mjs` and `node plugins/waf/testing/ui/ip-run.mjs`
