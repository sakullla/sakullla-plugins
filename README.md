# Sakullla official plugins

This repository owns the source, tests, packaging tools, and market projection for
Sakullla's official plugins. The host ABI, validator, authorization model, and
core resource owners remain in the main product repository and are consumed only
through a pinned public SDK contract.

## Plugin guides

- [WAF and IP access control](plugins/waf/README.md) covers the independent
  switches, the upgrade from `ip-policy` and the shared policy guest.
- [Docker App](plugins/docker-app/README.md) covers fleet, logs and recovery.
- [DoH](plugins/doh/README.md) covers setup and DNS diagnostics.
- [Accelerator Sources](plugins/accelerator-sources/README.md) covers conversion
  and offline images.
- [Interface and performance checks (中文)](docs/performance/plugin-experience.md)
  records the reference products, local measurements and their limits.

## Toolchains

- Go is pinned by `go.mod` (`1.27.4`).
- Rust is pinned by `rust-toolchain.toml` (`1.100.1`) and the workspace discovers
  policy guests through `plugins/*`.
- The optional `nre-package --build-command` checks for protoc `36.2` by default.
  The `--protoc-version` flag sets the exact version for that check.

The repository tools create task-specific temporary caches; they do not read a
sibling main-product checkout. Build outputs, private keys, runtime data, and
GeoLite databases are ignored.

## Common commands

Shadowsocks listeners admit up to 4096 flows. Large deployments also require a
host with separate managed read, work and cleanup admission budgets and a matching
descriptor allowance; increasing the listener limit alone is insufficient.
The plugin reserves a 512 MiB memory budget and starts idle response buffers at
4 KiB, growing to 32 KiB for busy streams. The main repository's `TESTING.md`
documents the isolated 3000-connection capacity gate (`NRE_SS_CAPACITY=3000`).

```sh
make test
make ci
make clean-test
```

`make test` runs the Go and Rust workspaces. `make ci` additionally checks
generated drift, dependency license declarations, secret-like material, and two
independent clean builds of the declared `dist` output. On Windows, the equivalent commands can be run through
`go run ./cmd/nre-ci ...` plus `cargo test --workspace --locked`.

## Packaging boundary

The SDK version is pinned by `go.mod` and the repository SDK lock. The public
`plugin-sdk/go` packages are used for development and release builds. Keep
local filesystem replacements and workspace overrides out of both paths.

`nre-package` assembles a closed package tree, emits deterministic file metadata,
SPDX JSON and NOTICE data, asks an external signer provider to sign the payload
digest, and invokes the pinned validator. Official signing is command-provider
only: signing secrets are never accepted as command-line flags or stored in this
repository. Tests inject an in-memory fake signer through the Go interface and
cannot be selected by the production CLI.

`nre-market` consumes JSON release records and writes canonical UTF-8 YAML with a
fixed field order, LF line endings, and one final newline. Generated market and
package data should never be edited by hand.
