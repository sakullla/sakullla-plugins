# Security Plugins Performance & Memory Baseline (2026-12-17)

Date: 2026-12-17
Scope: `waf`, `ip-policy`, `rate-limit` (WASM policy modules + shared `crates/nre-policy-guest` + Go control planes)

## Measurement Host & Toolchain

- OS / Kernel: `Linux 7.3.6-x64v3-xanmod1 x86_64 GNU/Linux`
- CPU: `AMD EPYC 9645 96-Core Processor` (4 logical CPUs exposed, `GOMAXPROCS=4`)
- Memory: `7.8 GiB`
- Go: `go1.27.4 linux/amd64`
- Rust: `rustc 1.100.1 (20ddd0171 2026-11-25)`
- Cargo: `cargo 1.100.1 (3acc79c0c 2026-11-05)`

## Reproducible Benchmark Commands

```bash
PATH="/usr/local/go/bin:/root/.cargo/bin:$PATH" \
  cargo build -p sakullla-waf -p sakullla-ip-policy -p sakullla-rate-limit \
  --target wasm32-unknown-unknown --release --locked

ls -la target/wasm32-unknown-unknown/release/sakullla_{waf,ip_policy,rate_limit}.wasm

PATH="/usr/local/go/bin:/root/.cargo/bin:$PATH" \
  go test -run=^$ -bench=. -benchmem -benchtime=1s ./testing/hostfixture/...
```

All WASM benchmarks execute the real compiled `wasm32-unknown-unknown` release artifacts inside `wazero` (`testing/hostfixture/bench_test.go`), exercising full `nre_policy_alloc` -> `nre_policy_evaluate` -> `nre_policy_free` -> `nre_policy_reset` request lifecycles over canonical `nre:policy/v1` protobuf wire frames, and asserting the expected `PolicyAction` on every iteration.

---

## Pre-Optimization Baselines

Captured prior to optimizing `crates/nre-policy-guest`, plugin Rust WASM modules, and Go control planes.

### 1. Compiled Release `.wasm` Artifact Sizes

| Plugin | Package | Raw Release `.wasm` (bytes) | Normalized `.wasm` (bytes) |
| --- | --- | ---: | ---: |
| `waf` | `sakullla-waf` | 170,765 | 170,758 |
| `ip-policy` | `sakullla-ip-policy` | 166,296 | 166,289 |
| `rate-limit` | `sakullla-rate-limit` | 29,594 | 29,587 |

### 2. Wazero WASM Evaluation Benchmarks (`testing/hostfixture/bench_test.go`)

| Benchmark | ns/op | host-calls/op | wasm-bytes | B/op | allocs/op |
| --- | ---: | ---: | ---: | ---: | ---: |
| `BenchmarkWAFWasmEvalAllowClean-4` | 17,127 | 0.000 | 170,758 | 1,200 | 24 |
| `BenchmarkWAFWasmEvalAllowWithBody-4` | 36,168 | 2.000 | 170,758 | 5,905 | 76 |
| `BenchmarkWAFWasmEvalDenyPath-4` | 10,617 | 2.000 | 170,758 | 3,216 | 60 |
| `BenchmarkWAFWasmEvalOverlayDeny-4` | 14,477 | 0.000 | 170,758 | 1,200 | 24 |
| `BenchmarkWAFWasmEvalImportFallback-4` | 25,913 | 2.000 | 170,758 | 1,200 | 24 |
| `BenchmarkIPPolicyWasmEvalCIDRAllow-4` | 13,413 | 1.000 | 166,289 | 2,816 | 65 |
| `BenchmarkIPPolicyWasmEvalCIDRDenyIPv6-4` | 15,416 | 2.000 | 166,289 | 3,545 | 74 |
| `BenchmarkIPPolicyWasmEvalDatasetProvinceAllow-4` | 40,890 | 2.000 | 166,289 | 10,370 | 207 |
| `BenchmarkIPPolicyWasmEvalWithOverlay-4` | 39,892 | 3.000 | 166,289 | 9,105 | 181 |
| `BenchmarkRateLimitWasmEvalHTTPDualBucketAllow-4` | 29,571 | 8.000 | 29,587 | 12,124 | 261 |
| `BenchmarkRateLimitWasmEvalHTTPDualBucketDeny-4` | 12,865 | 3.000 | 29,587 | 4,906 | 106 |
| `BenchmarkRateLimitWasmEvalHTTPSingleBucketAllow-4` | 18,667 | 4.000 | 29,587 | 6,450 | 143 |
| `BenchmarkRateLimitWasmEvalL4SourceAllow-4` | 19,405 | 4.000 | 29,587 | 6,450 | 143 |

### 3. Go Control-Plane Benchmarks (`testing/hostfixture/bench_test.go`)

| Benchmark | ns/op | B/op | allocs/op |
| --- | ---: | ---: | ---: |
| `BenchmarkWAFControlPlaneState-4` | 79,147 | 50,646 | 145 |
| `BenchmarkWAFControlPlaneStateNoEvents-4` | 43,490 | 32,003 | 140 |
| `BenchmarkWAFControlPlaneParseConfig-4` | 6,266 | 2,780 | 21 |
| `BenchmarkIPPolicyControlPlaneState-4` | 146,130 | 58,428 | 165 |
| `BenchmarkIPPolicyControlPlaneParseConfig-4` | 52,099 | 20,844 | 109 |
| `BenchmarkIPPolicyControlPlaneProvinces-4` | 753.7 | 1,024 | 1 |
| `BenchmarkIPPolicyControlPlaneConfigMutation-4` | 248,694 | 85,545 | 1,000 |

### Key Pre-Optimization Observations

1. **Bloated `.wasm` data sections**: `sakullla_waf.wasm` (170,765 B) and `sakullla_ip_policy.wasm` (166,296 B) are ~5.7× larger than `sakullla_rate_limit.wasm` (29,594 B) due to large zeroed arenas/buffers embedded alongside non-zero static data.
2. **Per-request `HostClient` stack zeroing**: `nre_policy_guest::HostClient::new` allocates and zeroes `[0; REQUEST_BYTES]` + `[0; RESPONSE_BYTES]` on the guest stack every evaluation (20 KiB in `ip-policy`, 4.5 KiB in `waf`, 768 B in `rate-limit`).
3. **WAF double host calls & repeated full scans**: `HostLimits::new(16, 256)` causes 2 host calls on both `BenchmarkWAFWasmEvalAllowWithBody` (`2.000 host-calls/op`, `36,168 ns/op`) and `BenchmarkWAFWasmEvalImportFallback` (`2.000 host-calls/op`, `25,913 ns/op`). Clean requests with 0 host calls still take `17,127 ns/op` due to `input.fill(0)`, per-request config/snapshot copies, and repeated ASCII folding.
4. **Rate-limit wasted CAS roundtrips**: Steady-state dual-bucket HTTP allow executes `8.000 host-calls/op` (`1 monotonic_now + 1 read_trusted_source + 2 state_get + 4 state_cas`) because `commit_bucket_cas` ignores the raw bytes already fetched by `state_get` and always fails Attempt 0 with `expected_present = false`. Single-bucket HTTP and L4 allow similarly execute `4.000 host-calls/op` due to the failed Attempt 0 CAS.
5. **Control-plane allocations**: `ip-policy` `POST /api/config` (`BenchmarkIPPolicyControlPlaneConfigMutation`) takes `248,694 ns/op` and `1,000 allocs/op` (dominated by JSON round-trip `cloneConfiguration()` and regex `validID`); `GET /api/state` takes `146,130 ns/op` (`ip-policy`) and `79,147 ns/op` (`waf`) with sequential RPC reads and uncached static catalogs.

---

## Post-Optimization Results

Captured after integrating `crates/nre-policy-guest`, plugin Rust WASM, Go control-plane, and UI optimizations (Tasks T1–T8) on the same host and toolchain using the exact reproducible commands above.

### 1. Compiled Release `.wasm` Artifact Sizes (Before vs After)

| Plugin | Package | Pre Raw (B) | Post Raw (B) | Pre Normalized (B) | Post Normalized (B) | Normalized Delta |
| --- | --- | ---: | ---: | ---: | ---: | ---: |
| `waf` | `sakullla-waf` | 170,765 | 32,904 | 170,758 | 32,897 | **-80.7%** (-137,861 B) |
| `ip-policy` | `sakullla-ip-policy` | 166,296 | 55,358 | 166,289 | 55,351 | **-66.7%** (-110,938 B) |
| `rate-limit` | `sakullla-rate-limit` | 29,594 | 30,650 | 29,587 | 30,643 | +3.6% (+1,056 B) |

### 2. Wazero WASM Evaluation Benchmarks (Before vs After)

| Benchmark | Pre ns/op | Post ns/op | Latency Delta | Pre host-calls/op | Post host-calls/op | Pre B/op (allocs) | Post B/op (allocs) |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| `BenchmarkWAFWasmEvalAllowClean-4` | 17,127 | 3,419 | **-80.0%** (5.01×) | 0.000 | 0.000 | 1,200 (24) | 1,200 (24) |
| `BenchmarkWAFWasmEvalAllowWithBody-4` | 36,168 | 9,182 | **-74.6%** (3.94×) | 2.000 | 1.000 | 5,905 (76) | 3,552 (50) |
| `BenchmarkWAFWasmEvalDenyPath-4` | 10,617 | 7,828 | **-26.3%** (1.36×) | 2.000 | 2.000 | 3,216 (60) | 3,216 (60) |
| `BenchmarkWAFWasmEvalOverlayDeny-4` | 14,477 | 3,184 | **-78.0%** (4.55×) | 0.000 | 0.000 | 1,200 (24) | 1,200 (24) |
| `BenchmarkWAFWasmEvalImportFallback-4` | 25,913 | 4,061 | **-84.3%** (6.38×) | 2.000 | 1.000 | 1,200 (24) | 1,200 (24) |
| `BenchmarkIPPolicyWasmEvalCIDRAllow-4` | 13,413 | 8,877 | **-33.8%** (1.51×) | 1.000 | 1.000 | 2,816 (65) | 2,817 (65) |
| `BenchmarkIPPolicyWasmEvalCIDRDenyIPv6-4` | 15,416 | 12,587 | **-18.4%** (1.22×) | 2.000 | 2.000 | 3,545 (74) | 3,545 (74) |
| `BenchmarkIPPolicyWasmEvalDatasetProvinceAllow-4` | 40,890 | 40,854 | -0.1% | 2.000 | 2.000 | 10,370 (207) | 10,372 (207) |
| `BenchmarkIPPolicyWasmEvalWithOverlay-4` | 39,892 | 43,122 | +8.1% | 3.000 | 3.000 | 9,105 (181) | 9,105 (181) |
| `BenchmarkRateLimitWasmEvalHTTPDualBucketAllow-4` | 29,571 | 25,297 | **-14.5%** | 8.000 | 6.000 | 12,124 (261) | 9,220 (199) |
| `BenchmarkRateLimitWasmEvalHTTPDualBucketDeny-4` | 12,865 | 13,064 | +1.5% | 3.000 | 3.000 | 4,906 (106) | 4,906 (106) |
| `BenchmarkRateLimitWasmEvalHTTPSingleBucketAllow-4` | 18,667 | 14,330 | **-23.2%** | 4.000 | 3.000 | 6,450 (143) | 4,986 (112) |
| `BenchmarkRateLimitWasmEvalL4SourceAllow-4` | 19,405 | 14,760 | **-23.9%** | 4.000 | 3.000 | 6,450 (143) | 4,986 (112) |

### 3. Go Control-Plane Benchmarks (Before vs After)

| Benchmark | Pre ns/op | Post ns/op | Latency Delta | Pre B/op | Post B/op | Pre allocs/op | Post allocs/op | Allocs Delta |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| `BenchmarkWAFControlPlaneState-4` | 79,147 | 76,686 | -3.1% | 50,646 | 39,197 | 145 | 55 | **-62.1%** |
| `BenchmarkWAFControlPlaneStateNoEvents-4` | 43,490 | 37,866 | **-12.9%** | 32,003 | 20,351 | 140 | 46 | **-67.1%** |
| `BenchmarkWAFControlPlaneParseConfig-4` | 6,266 | 5,464 | **-12.8%** | 2,780 | 2,027 | 21 | 19 | -9.5% |
| `BenchmarkIPPolicyControlPlaneState-4` | 146,130 | 106,231 | **-27.3%** | 58,428 | 38,250 | 165 | 82 | **-50.3%** |
| `BenchmarkIPPolicyControlPlaneParseConfig-4` | 52,099 | 45,430 | **-12.8%** | 20,844 | 19,414 | 109 | 102 | -6.4% |
| `BenchmarkIPPolicyControlPlaneProvinces-4` | 753.7 | 550.3 | **-27.0%** | 1,024 | 1,024 | 1 | 1 | 0.0% |
| `BenchmarkIPPolicyControlPlaneConfigMutation-4` | 248,694 | 146,301 | **-41.2%** | 85,545 | 59,356 | 1,000 | 844 | **-15.6%** |

### Key Post-Optimization Gains

1. **Major `.wasm` binary size reductions**: Moving zeroed scratch arenas and reusable `HostClient` buffers to `.bss` shrank `sakullla_waf.wasm` by **80.7%** (`170,758 B` -> `32,897 B`) and `sakullla_ip_policy.wasm` by **66.7%** (`166,289 B` -> `55,351 B`), while `sakullla_rate_limit.wasm` stayed compact at `30,643 B`.
2. **WAF hot-path speedups (up to 6.4×) and halved host calls**: Separating non-body vs body-only passes, pre-lowercasing custom needles, skipping empty exclusions in O(1), lazy `source_digest`, and raising `HostLimits` response caps cut `AllowClean` from `17,127` to `3,419 ns/op` (`-80.0%`), `OverlayDeny` from `14,477` to `3,184 ns/op` (`-78.0%`), `AllowWithBody` from `36,168` to `9,182 ns/op` (`2 -> 1 host-calls/op`, `-39.8% B/op`), and `ImportFallback` from `25,913` to `4,061 ns/op` (`2 -> 1 host-calls/op`).
3. **IP-Policy CIDR evaluation & `.bss` layout**: Compact IPv4/IPv6 prefix masks and `.bss` buffers cut `CIDRAllow` latency by **33.8%** (`13,413` -> `8,877 ns/op`) and `CIDRDenyIPv6` by **18.4%** (`15,416` -> `12,587 ns/op`). Dataset-backed paths remain dominated by host-side `dataset_query` protobuf marshaling (`~40 µs`).
4. **Rate-Limit CAS roundtrip elimination**: Preserving `state_get` bytes as CAS `expected_value` eliminated guaranteed Attempt-0 CAS retries across all steady-state allow paths (`HTTPDualBucketAllow`: `8 -> 6 host-calls/op`, `-24.0% B/op`, `-14.5% ns/op`; `HTTPSingleBucketAllow` & `L4SourceAllow`: `4 -> 3 host-calls/op`, `-22.7% B/op`, `-23.2%` / `-23.9% ns/op`).
5. **Control-plane latency & allocation reductions**: Caching `managedRuleCatalog()` / `Provinces()`, direct struct cloning in `ip-policy`, ASCII ID validation, and concurrent host RPC fetches reduced `WAFControlPlaneState` allocations by **62.1%** (`145 -> 55`), `WAFControlPlaneStateNoEvents` by **67.1%** (`140 -> 46`), `IPPolicyControlPlaneState` latency by **27.3%** and allocations by **50.3%** (`165 -> 82`), and `IPPolicyControlPlaneConfigMutation` latency by **41.2%** (`248,694` -> `146,301 ns/op`).
