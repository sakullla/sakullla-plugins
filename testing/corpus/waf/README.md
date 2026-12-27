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

## IP access control

`ip-cases.txt` is UTF-8/LF and deliberately contains documentation-only addresses
from RFC 5737 and RFC 3849. The columns are listed below.

`id|address|provenance|expected_action|expected_reason`

The cases lock authenticated socket/PROXY/Relay handling, forged forwarded
metadata rejection, IPv4/IPv6 CIDR behavior, overlay isolation, and visible
MMDB expiry. No GeoLite database or production address is stored here.
