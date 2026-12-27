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
- **转换** accepts a URL, command or image name. Press `/` to focus the input.
  In batch mode, correct the highlighted rows and copy the valid results.
  Choose an ecosystem under quick reference for its setup and reset commands.
- **镜像** searches Docker Hub and filters tags by name and architecture.
  Select up to 16 images. Changing the architecture or image list invalidates
  the previous download. Prepare again to check the new selection.
- Version 0.3.0 supports `POST /api/offline/prepare` with `validate:true`.
  Validation pins manifest digests and returns the selected platforms and
  total compressed bytes of distinct layers. The exported archive can differ
  in size. A prepared URL expires in five minutes and supports a single
  download from the browser or with `curl`. Treat the URL as private.
  The page falls back to `HEAD` for older servers and reports per-image errors.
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
