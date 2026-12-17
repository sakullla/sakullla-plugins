# WAF corpus

Deterministic fixtures for WAF v0.3.0 managed rules, normalization, profiles,
custom rules, exclusions, entry overlays, redaction, and cross-language parity.

- `parity-cases.json`: 130+ deterministic request cases evaluated against both
  the Go dry-run simulator (`waf.SimulateEvaluation`) and the compiled
  `sakullla_waf.wasm` module in `testing/hostfixture/waf_parity_test.go`.
- `benign.txt`, `managed-attacks.txt`, `truncated-upload.txt`: minimal baseline
  request samples retained for backward compatibility.

`truncated-upload.txt` represents only the shared host body window; bytes after
the marker remain in the upstream request stream and are never consumed by the
guest.
