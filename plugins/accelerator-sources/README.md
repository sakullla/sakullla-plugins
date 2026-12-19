# Accelerator Sources

Accelerator Sources is an Agent-scoped, zero-configuration HTTP backend
provider. The `default` provider serves Docker Registry-compatible endpoints
(Docker Hub, GHCR, GCR, Quay, `registry.k8s.io`, MCR, NVCR, LSCR, Public ECR,
and GitLab Container Registry), Docker Hub catalog and offline image export
APIs, GitHub (including Git LFS), Hugging Face (`HF_ENDPOINT`, `git-upload-pack`,
and Git LFS), npm (with `dist.tarball` rewriting and scoped `%2F` preservation),
PyPI (`/simple/` link rewriting), Go Module Proxy, Rust Cargo sparse registry,
read-only `/api/sources` and whitelisted `/api/probe` endpoints, script
rewriting, and the embedded web interface.

The plugin runs entirely in its own process. The Host owns the private provider
socket, generation credential, readiness checks, and request authority. The
plugin owns generation-local DNS, token, manifest, and metadata caches, upstream
connection pools, and closes them after the Host drains the generation.

All upstream access uses the shared in-process upstream manager. Client
`Authorization` passthrough (`allow_auth_passthrough`) is disabled by default;
when explicitly enabled by an administrator, authenticated traffic bypasses all
shared caches and strips credentials on cross-authority redirects. No Docker
daemon, container runtime, virtual machine, database, sidecar, or external
helper application is required.

## Visitor interface

`web/static/` is embedded into the binary and served on `/`. It is fully
self-contained (no external requests, production CSP `default-src 'self'`).

- The header states the accelerator endpoint as a copyable monospace host,
  dynamically loads active ecosystems and registries from `/api/sources`, and
  provides an on-demand connectivity & latency probe via `/api/probe`.
- **用法** — a smart single/batch converter (`/` focuses it, a clipboard button
  fills it) turns GitHub, Hugging Face, npm, PyPI, Go, Cargo URLs/commands and
  container image references into accelerated addresses or commands. Below it,
  always-visible Docker, GitHub (including `git config --global url.*.insteadOf`),
  Hugging Face (`HF_ENDPOINT=<origin>/huggingface.co`), npm, PyPI, Go Proxy, and
  Cargo cards provide copy-ready setup and reset commands.
- **镜像** — search Docker Hub, filter tags by name and architecture (including
  `arm/v7`), and build an offline pack of up to 16 images with custom platform
  support, estimated total size, duplicate highlighting, and structured error
  diagnostics via `HEAD` preflight + `X-Accelerator-Error-Code`. A `curl`
  command for headless servers is generated live.
- Light/dark follows the system unless the visitor toggles it; copy works on
  plain-HTTP deployments through a selection fallback.

## UI capture tool

`testing/ui/capture.mjs` renders this plugin's scenes in headless Chrome, Edge,
or Chromium against a deterministic mock of the catalog, sources, probe, and
offline APIs (served with the same CSP as `web/handler.go`). It needs Node 22+
and a local browser. Set `NRE_UI_BROWSER` to choose the browser binary.

```sh
node testing/ui/capture.mjs --plugin accelerator-sources
node testing/ui/capture.mjs --list
node testing/ui/capture.mjs --plugin accelerator-sources --only usage --theme dark --size 390
```

The run writes `index.html`, `README.md`, `capture-ui-manifest.json`, and png
files to `dist/ui-capture/` (override with `--out`). Successful images include
content already displayed below the first screen; a nested scroll area stays
as it is shown. It exits non-zero when a scene does not finish, visible
content overflows horizontally, the page raises an error, or that
below-the-fold content is missing from the image. In the mock, search terms
starting with `hold` stay loading, and terms or image references starting
with `fail` return upstream errors.
