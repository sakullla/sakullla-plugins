# Docker App plugin

This package owns bounded compose-application configuration, discovery
projections, risk previews, rollout state, redacted audit records, and cleanup
decisions. Overlay apps persist compose YAML; image and published ports are
derived from that document. Configuration and controller snapshots contain
bounded opaque `secret_refs` only, never secret material. Future material
access must be transient through a generation-owned typed secret handle.
Rollout recovery likewise depends on a durable versioned CAS store with
monotonic fencing and persisted transition intents; the included map store is
a test model only. Admission is a prepared transaction: controller-owned
Commit runs only after registration, and its non-blocking Abort compensates
generation revoke or deadline failure.

The plugin declares `ui.route` and `resource.group` in `plugin.yaml`, with
`host_scope: control-plane` for the management face and `host_scopes`
including `agent` for the execution face. The management face runs on the control plane; Agent execution uses the SDK
explicit target allowlist. Empty instance targets do not select all remote Agents.
Signed metadata `rpc.execution-scope.v1: agent` makes the Agent face explicit to
the Host, so the runtime does not infer it from endpoint presence.
The UI offers only remote Agents present in deployed instance targets; it does
not configure itself onto a selected node. The host mounts the page at
`/panel-api/plugins/<ui_route_id>/` and lists the resource group from
`resource_group_id` plus `resource.group.*` metadata. Instance
`resource_group_ref` is host-injected and must match `resource.group.ref`.
This plugin does not declare `http.backend-provider`,
`http_backend_providers`, or `ui.schema.json`. Compose YAML is edited on
the resource-group page, not on the generic config form.

The canonical `nre:rpc/v1` manifest and executable support a CI handshake
self-check. The plugin requires `http.rule`, `ui.dynamic`, `storage.read`,
`storage.write`, and a `service.revocable-resource-handle` scoped to
`docker-compose:managed`. That scoped generation grant activates the Agent's
private, allowlisted Compose command proxy; no node-local Docker host, socket,
API key, or per-Agent plugin configuration is required.

The control-plane management face reaches the Agent execution face through
the generic host runtime `plugin.call` (`engine.report`, `compose`, `image`)
and keeps HTTP ingress on `http.rule`. It does not emit `agent.engine.report`,
`agent.compose`, or `agent.image`. The Agent execution face runs local
`docker compose` CLI, engine probes, and image inspect; it does not expose
Docker as a network service. Missing or unsupported handles fail closed; they
never fall back to the control-plane `docker.socket` or `/var/run/docker.sock`.
Offline or missing reports are not treated as ready. The resource-group page
lists Agents, shows a copy-only official install command when the engine is
missing, and deploys compose only after that Agent is online and ready. This
plugin is not configured onto the selected Agent as an HTTP backend. No
private Host wire contract substitutes for the remaining public grants.

## UI validation

For an interactive local preview, run:

```sh
node plugins/docker-app/testing/ui/preview.mjs --port 4173
```

Open `http://127.0.0.1:4173/?agent_id=node-a`. The preview reads the current UI
assets on each request and uses in-memory fixtures for application operations,
files, logs, and HTTP entries. It never connects to Docker or a production host.
The preview-only controls switch light/night themes and reset sample data.
Stop the server with Ctrl+C.

The plugin package includes its original AI-generated companion artwork,
`companion.js`, and neutral/blink/wink WebP frames. Each frame is below the
1 MiB response budget. The page loads these package-local assets directly
and only after the assistant is expanded, so the first screen never requests a
frame image; there is no dependency on `dist/`, a preview server, a model CDN,
or an image API. The image CSP permits same-origin assets and validated
in-memory blob images, so loaded expressions continue working through a
connection outage.
The companion uses aligned raster expression frames; it is not a completed
Cubism mesh model. Full Live2D mesh/deformer binding and `.moc3` export remain
outstanding. Artwork provenance is recorded in `assets/companion-art.json`.

For local art experiments, add `&companion=portrait` to use
`dist/docker-app-live2d-preview/reference/character.webp` and its optional
expression metadata. To prepare a reference, run
`python plugins/docker-app/testing/ui/prepare-portrait.py /path/to/reference.jpg`
with Pillow, NumPy, and ONNX Runtime installed. The reference stays local;
the script downloads the Apache-2.0 anime segmentation model from SkyTNT.
For the separate Live2D runtime evaluation, run
`node plugins/docker-app/testing/ui/prepare-live2d.mjs` and open the preview
with `&companion=live2d`. This downloads the official Hiyori Momose sample and
pinned renderer dependencies into ignored `dist/` storage. These third-party
sample assets and runtimes are not included in official plugin packages.
This evaluation uses sample data owned and copyrighted by Live2D Inc.; the
sample is subject to the [sample terms](https://www.live2d.com/en/learn/sample/model-terms/)
and [Free Material License](https://www.live2d.com/eula/live2d-free-material-license-agreement_en.html).
`node plugins/docker-app/testing/ui/run.mjs --suite companion` checks the
running local preview, actual sample-model idle-frame changes, motion pause,
mobile placement, and the packaged companion's expression animation.

Docker Hub metadata checks use the Agent Docker daemon's effective
`RegistryConfig.Mirrors`, including standard Registry tag endpoints and the
`accelerator-sources` `/api/tags` catalog. Pagination stays on the configured
mirror. If mirrors are configured, a failed lookup does not silently bypass
them; only a daemon without mirrors queries Docker Hub directly. Private
registry images retain their own registry. Manifest reads preserve the original
image reference and do not pull or recreate containers. Failed digest checks
remain unavailable rather than being reported as an up-to-date image.

Version detection reads the release line of a repository, not only the digest of
one tag. A pinned tag such as `fatedier/frpc:v0.71.1` is compared with the
repository's newest release, so the page can state "已是最新版本 v0.71.1" or
offer `v0.71.1` as the next candidate. A moving tag such as
`xream/sub-store:latest` is matched against the release it currently points at
using the digest the registry publishes for each tag, so the page can report
"当前 2.42.6" and offer the concrete release as a pin. When a registry only
publishes tag names, the node is asked for the digest of the newest release in
the background so the same answer is still available. Suffix variants such as
`2.42.6-http-meta` stay a separate release line, and a `v`-prefixed tag family
such as `v0.71.1` is handled like any other semantic version. The release line
is read from the same configured mirror as the tag list. Version checks read
up to twenty tags per repository.

Detail pages share a one-second foreground image-check budget while background
checks continue. Repository lookups run independently with bounded concurrency
so a slow registry does not consume the budget of the other services. The page
refreshes pending image results without discarding an open editor.

Image updates and rollbacks run in the background. The Agent pulls only the
selected services and waits for their Compose start or health check. Published
digests for the other services are retained. If a release response is lost, the
plugin checks the actual running service before completing the release record
or restoring its previous digest. Upgrade the Agent alongside this plugin for
the scoped Compose pull, start, and inspection commands.

The management page is a working console rather than a list beside an empty
column. A sticky command bar carries the brand, the target-node picker (with a
cross-node **All Nodes** / `全部节点` option when two or more deployed nodes
exist, live engine badge, and force refresh), the top-level **Backup Center**
(`备份中心`) toggle, and the only primary deployment entry. The page
sits on a calm solid canvas with hairline surfaces; status is carried by small
dots and soft badges rather than colored panels. One toolbar row pairs a
segmented status filter (all, running, updatable, stopped/anomalous, each with
its count; a non-zero update or stopped count is the only colored count) with
search (the `/` shortcut focuses it). On phones the filter becomes a four-up
counter above the search. The home page is the card list: a full-width card grid
ordered so updates, stopped or anomalous apps (`部分异常` / `异常`), and
in-progress publishes come before healthy ones, with those two groups labeled
when both exist. A card shows the name, live container status (with concise
runtime summary when anomalous), node badge in fleet mode, published ports, up
to two service images with their version state, and the configured HTTP hosts.
Further services stay collapsed as a count.
The card footer offers the everyday actions the API allows — open, start,
update, restart, stop — then `详情`. Those controls stay secondary or ghost;
the only filled primary on the list is `部署应用`. Arrow keys move between
visible cards. The card body opens the detail view and is keyboard focusable.
Service images stay searchable and are edited from the
detail overview. Selecting nothing leaves an actionable work area instead of
blank space: its figure is the count that needs attention, or the running count
when nothing does, then the applications that need attention, the node facts
(node, engine version, application count) and quick starts for deploying or
cleaning up.
Empty inventories, unmatched searches and offline nodes replace the previous
content instead of leaving stale rows behind.

The work area keeps a sticky identity header with the monogram, title, status,
node/application context and domain link; its bottom edge is a six-tab
underline strip (overview, Compose, files, logs, HTTP ingress, backups), and
the ingress and backup tabs show how many entries or records they hold. On
screens 1280px and wider an opened application keeps the catalog beside it as
a compact rail with its own search: picking another application there keeps
the open section, arrow keys move between rail entries, and the selected entry
is highlighted. The header holds at
most one filled primary action (opening the application); stop uses a secondary
danger style and delete exists only in the closing danger zone. The overview
pairs a compact fact strip (state, services, published ports, HTTP ingress) with
service-image rows, the HTTP ingress entry, storage, the backup summary and run
parameters. Each service row displays live container runtime state, health
badge, status/exit summary, version policy/update controls, and a direct
`查看日志` button that opens the logs tab for that service. The block header
offers the image update and rollback for the application, and high-risk updates
pass the structured risk confirmation dialog (`#risk-confirm-dialog`). Compose
and workspace files use titled editor windows with shared `ui-kit` switches,
segmented controls, and input groups; logs use a dark terminal with a themed
diagnostics toolbar and keep their four-second snapshot polling, pause, and
copy/download controls. Image names and ingress domains can be copied from
the overview and ingress sections. Below 1280px the inventory and work area
become a single pane: opening an application hides the inventory, the back
control restores it together with the selected row and focus, and controls keep
a 44px target without horizontal overflow. Operation feedback floats above the
page rather than pushing it: a status toast appears and disappears without
reflowing the content and without intercepting a click.

### Live Container Runtime & Service Health Observation

The Agent execution face exposes a `runtime-status` compose action that runs the
allowlisted `docker compose ps --all --format=json <service>` per service with
bounded concurrency (up to 4 services in parallel), parsing container `State`,
`Health`, `Status`, and `ExitCode` without exposing environment variables. The
control plane caches snapshots per application for 15 seconds (invalidated on
write operations and bypassed via `?refresh=1` or the refresh/retry controls)
and projects `runtime_state`, `health`, `runtime_text`, and `exit_code` onto
each service row along with application-level `runtime_probe`,
`runtime_summary`, `runtime_error`, and accurate status (`运行中`, `部分异常`,
`异常`, `已停止`, `发布中`). When a node is offline or probing fails, the UI
never fabricates a healthy running status; it displays an explicit
probe-unavailable banner (`实时状态暂不可用（显示上次已知状态）`) with a retry
button.

### Compose & `.env` Authoring

- **`docker run` Converter (`POST /api/compose/convert-run`)**: Inside the
  Deploy drawer, operators can paste single- or multi-line `docker run`
  commands (including `\` continuations, `sudo`, and `docker container run`) to
  generate normalized `compose.yaml` and `.env`. Sensitive keys (`PASSWORD`,
  `SECRET`, `TOKEN`, `KEY`, etc.) are extracted into `.env` and referenced as
  `${VAR}` in `compose.yaml`; valid `--name` values auto-fill an empty
  application ID; unrecognized flags are listed as warnings without leaking
  secret values; conversion errors preserve existing editor content.
- **Dual-Mode `.env` Editor & `${VAR}` Analysis**: Both the Deploy drawer and
  the detail Compose tab switch losslessly between **Raw Text (`原始文本`)** and
  **Key-Value Table (`键值表格`)** via `.ui-segmented`, preserving comments and
  non-standard lines. Sensitive keys default to masked password inputs with
  per-row visibility toggles (`.ui-input-group__btn`). Compose `${VAR}`,
  `${VAR:-default}`, and `${VAR:?msg}` references are analyzed in real time and
  missing variables can be appended with one click (`补齐缺失变量`).
- **Pre-Flight Diagnostics, Diff & Risk Review**: `POST /api/apps/preview`
  reports YAML syntax errors (with line/column locator) and same-node host port
  conflicts (advisory warning, non-blocking) before submit. Saving edits to an
  existing application opens `#compose-diff-dialog` with line diffs for
  `compose.yaml` and redacted `.env` diffs. Privileged containers, host bind
  mounts, and added capabilities are reviewed in grouped cards inside
  `#risk-confirm-dialog`.
- **Offline Templates, Clone & Import/Export**: Built-in offline starter
  templates are organized by category (`常用`, `Web`, `媒体与文件`,
  `数据库与缓存`, `实用工具`) and insert freely editable YAML. Applications can
  be cloned to the current or another online ready node (enforcing a distinct
  application ID), exported as `compose.yaml` / `.env`, or populated by
  importing local UTF-8 files within `MaxConfigBytes`.

### Logs Diagnostics Console

- **All-Services Merged View**: Multi-service applications include **All
  Services (`全部服务`)** (`service: "__all__"`) at the top of the service
  selector, displaying merged stack logs with colored service-prefix badges;
  single-service applications remain concise.
- **Search, Regex & Level Filters**: The diagnostics bar pairs a `.ui-input-group`
  keyword/regex search input (with match count, previous/next jump, matches-only
  filter, and graceful invalid-regex feedback) with a `.ui-segmented` level
  filter (`全部`, `错误`, `警告` with live counts).
- **Reading Controls & 512 KiB Budget**: Supports line-wrap toggle, fullscreen
  expansion (`Escape` exits fullscreen only), and preserves active search,
  level filter, wrap preference, and scroll position across 4-second snapshot
  refreshes. When Agent log output exceeds the 512 KiB line-aligned tail
  budget, `logs_truncated` displays a clear tail-fragment notice. When filters
  are active, copy and download explicitly distinguish filtered output from the
  full plain-text snapshot without leaking ANSI escape codes.

### Fleet View, Batch Operations & Visual Disk Cleanup

- **Cross-Node `全部节点` Fleet View**: Selecting `全部节点` (`__all__`) fetches
  `GET api/apps` across deployed nodes, renders a `.ui-metric-grid` node and
  application summary with offline/unready node alerts and node filter chips,
  tags each card with its node badge, preserves fleet return after visiting
  detail views, and exposes target online-ready node selectors in Deploy and
  Disk Cleanup drawers.
- **Multi-Select Batch Lifecycle & Safe Batch Update**: Explicit batch mode
  (`批量操作`) adds card checkboxes, select-all/clear controls, and confirmed
  batch start, restart, and stop with non-blocking per-app result summaries
  (`#batch-result`). When updatable applications exist, **Safe Batch Update**
  (`#batch-update-dialog`) separates non-major, non-risk online candidates from
  skipped major-version, high-risk, or offline applications and executes
  selected candidates via asynchronous update polling.
- **4-Category Visual Disk Cleanup Drawer**: `parseSystemDf` parses all four
  `docker system df` categories (`Images`, `Containers`, `Local Volumes`,
  `Build Cache`) into `DiskCleanupReport.Usage` while keeping the allowlisted
  `docker system df`, `docker image prune -f`, and
  `docker builder prune -f --keep-storage 2GB` commands unchanged. The
  `#disk-cleanup-dialog` drawer displays four `.ui-metric` cards, clarifies the
  safe cleanup scope versus read-only containers and volumes, and presents
  structured per-step cleanup results.

Every capability from the earlier layout stays reachable: node selection and
engine state in the command bar, the top-level Backup Center for global S3
repositories and cross-app snapshots, deployment from the command bar or the
empty inventory, start/stop/restart in the identity header, image update and
rollback from the overview's service-image block, version policy from each
service row, Compose and workspace files from their sections, logs from the log
section, HTTP ingress from its section, per-app backup scope/runs/restore/delete
from the backup section, and disk cleanup from the inventory header. Drafts keep
their navigation and unload protection, and the companion assistant stays on its
own floating control.

### Backup Center & S3 Repository Pool

Backups use a global named **S3 Repository Pool** (`backup.s3_repositories`, up
to 16 repositories); legacy node-local backup destinations have been removed.
Each repository supports `https://` or intranet plaintext `http://` endpoints
(with an explicit plaintext warning badge and form notice), optional `region`,
`bucket`, optional `prefix`, `is_default`, and isolated per-repository
credentials stored in the host scoped-secret store (create/rotate/revoke; only
the opaque reference is persisted in instance config). Repository drawers offer
zero-plaintext **Test Connection** (via a transient scoped-secret probe on an
online Agent), **Set Default**, **Sync Remote Backups**, and direct save without
an extra confirmation layer.

The top-level **Backup Center** (`#backup-center-view`) provides two tabs:
- **Snapshots (`快照列表`)**: filterable by keyword, S3 repository, and
  application, newest-first, flagging snapshots of deleted applications with an
  `已删除` badge, supporting one-click remote `.meta.json` sidecar sync from S3,
  cross-node restore, and confirmed deletion (artifact + sidecar + local record).
- **S3 Repositories (`S3 仓库`)**: repository cards with status badges, inline
  connection testing, remote sync, default switching, edit, and confirmed
  removal.

The **App Detail Backup Tab** projects the application's **Compose Backup Scope**
(included `compose.yaml`, relative workspace binds, and named volumes vs.
skipped host bind mounts), lets the operator choose a target S3 repository with
an optional note (or follow the empty-repository onboarding CTA to the Backup
Center), cleans up temporary local `.tar.zst` archives after S3 upload, and
lists this application's newest-first snapshots. Restoring any snapshot —
including deleted applications onto any online ready node, even a zero-app node
— uses the unified single-layer `#restore-dialog`: restoring over an existing
application requires typing its application ID inline before the submit button
enables, while restoring a deleted application proceeds directly.

### Workspace Files

The **App Detail Files Tab** pairs a **Compose Mount Shortcut Strip** (clickable
relative bind jumps plus non-browsable named-volume and host-bind boundary
badges) with a directory-first file browser that displays sizes and RFC3339
`mod_time`, supports current-directory search filtering, and hides internal
control/staging entries (`backups`, `backup-staging`, `.nre-used-images`,
`.nre-published-images`, `.nre-files-*`, `.nre-upload-*`).

- Single-clicking a directory enters it; single-clicking a UTF-8 text file (up
  to 1 MiB) directly opens the side-by-side multi-language highlighted editor
  (YAML, `.env`, JSON, INI/TOML/conf, Shell, Markdown) with Tab/Shift+Tab
  indentation, `Ctrl/Cmd+S` save, expand/collapse toggle, and unsaved-draft
  protection.
- Single-clicking a binary or >1 MiB file opens a dedicated detail card with
  metadata and actions for byte-exact download, upload-replace, rename, and
  delete.
- Rows expose inline **Rename/Move**, **Download**, and **Delete** controls
  with strict relative-path and symlink guards.
- Uploads (file picker or multi-file drag-and-drop) stream in 512 KiB chunks
  (`upload-init` / `upload-chunk` / `upload-commit` / `upload-abort`) up to
  32 MiB with SHA-256 verification and automatic temporary-file cleanup on
  failure or cancellation. Downloads stream exact binary bytes up to 32 MiB via
  `POST /api/apps/{id}/files/download` with live progress and mid-transfer
  cancellation.

An optional read-only field diagnostic accepts image names at runtime through
`NRE_DOCKER_APP_LIVE_IMAGES` (space-separated). Run `TestLiveDockerImageMetadata`
from a compiled Go test binary on the Agent to verify real tag enumeration,
local/remote digests, and update projection. This test is skipped when the
variable is unset; ordinary test suites remain offline.

The UI remains native HTML/CSS/JavaScript. Node 22 or newer and a runnable
Chromium, Chrome, or Edge installation are required for the browser suites.
`NRE_UI_BROWSER` can name an explicit browser executable. The runner uses Node
built-ins and Chrome DevTools Protocol; no npm install or product build step is
needed.

```sh
go test ./plugins/docker-app ./testing/integration/docker-app
node plugins/docker-app/testing/ui/run.mjs --suite all
```

`all` runs `workspace`, `compose`, `operations`, `resources`, and `experience`.
Each suite must actually execute and produce passing evidence for the current
asset fingerprint. Missing browsers, skipped suites, stale evidence, and failed
assertions result in a nonzero exit. These suites use controlled fixture APIs;
their screenshots are labelled separately from actual host acceptance.

Screenshots come from the shared capture runner:

```sh
node testing/ui/capture.mjs --plugin docker-app --theme light,dark --size 1440,768,390 --out dist/ui-capture
node testing/ui/capture.mjs --plugin docker-app --theme host --size 1440,768,390 --out dist/ui-capture-host
```

Its twelve scenes cover the inventory, the cross-node fleet overview, the visual
disk cleanup drawer, the deployment drawer, the Backup Center snapshots view,
the Backup Center S3 repositories view, the detail overview, Compose, workspace
files, logs, HTTP ingress and app backups. Each scene waits for an anchor of
the current interface (the segmented status filter with its active segment,
fleet metrics, disk usage metrics, the overview fact strip, the section panels)
before the capture, so a page that fails to render records a failing gallery
entry instead of a stale image, and the requested theme must match the page
root or the run fails.

Theme resolution is owned by the shared kit. The page declares host theme mode,
so it reads the host's `theme` preference (`localStorage.theme`) before the
first paint and supports the five host themes — fresh-green, sakura-day,
sakura-night, neko-dark and business — plus the host's light and dark aliases
and its legacy theme ids. The kit writes `data-theme` and
`data-theme-family` on the page root, follows cross-tab `storage` changes, and
falls back to the system light or dark family for unknown or unreadable
values. The page is served as a top-level route whose CSP keeps
`frame-ancestors 'none'`, so theme resolution never reads a parent frame.
Credentials and Compose `.env` contents are not part of theme storage. Drafts
remain only in the current document; navigation asks before discarding them,
and browser unload confirmation is used where supported.

## Actual host acceptance

Run this only with a dedicated, disposable Agent. The suite deploys an
application, edits its Compose and files, starts/stops/restarts it, updates and
rolls back its running image, creates and visits HTTP ingress, deletes the
application, and performs node image/cache cleanup. It also creates a small
dangling image as explicit test preparation so cleanup remains testable on a
subsequent run. The host and Agent must already run the candidate package with
the required grants and explicit instance target allowlist.

Provide a public JSON configuration outside tracked source, for example:

```json
{
  "hostURL": "http://127.0.0.1:18080",
  "agentID": "explicit-test-agent-id",
  "agentContainer": "explicit-disposable-agent-container",
  "packageDigest": "installed-candidate-package-sha256",
  "tokenContainer": { "name": "explicit-host-container", "env": "API_TOKEN" },
  "disposableAgent": true,
  "appPrefix": "ui-acceptance",
  "baseImage": "nginx:1.27-alpine",
  "updateTag": "1.30.4-alpine",
  "publishedPort": 18081,
  "httpDomain": "http://127.0.0.1:15080",
  "hostSourceCommit": "full-host-source-commit",
  "compatibilityPatch": "describe any actual isolated-host adaptation"
}
```

Use `tokenEnv` with an environment-variable name instead of `tokenContainer`
when the token comes from a secret provider. Never put the token value in this
JSON. Container references are explicit; the runner does not scan unrelated
containers. Authentication uses the host's normal bootstrap credentials in a
fresh incognito browser context that is disposed at the end. Tokens are kept
out of console output, reports, and persistent browser profiles.

```sh
NRE_UI_HOST_CONFIG=/absolute/path/public-host.json \
  node plugins/docker-app/testing/ui/run.mjs --suite host
```

In PowerShell, set `$env:NRE_UI_HOST_CONFIG` to the absolute JSON path before
running the same Node command. Configuration can live outside an isolated
verification checkout. Optional metadata references such as
`productionFingerprint` or `packageMetadata` are informational; acceptance
compares the configured active package digest, the Agent's package digest,
and the actual served bytes of all three UI assets against the checkout from
which the runner is executing.

The selected update tag must be offered by the real registry metadata and
should be pre-pulled on the test Agent to avoid a registry delay consuming the
Agent operation deadline. `publishedPort` is the container's published backend
port; it must differ from the NRE ingress listener port in `httpDomain`. The
host's current UI route is a standalone page with `frame-ancestors 'none'`;
the suite opens it through the real host plugin-management link and changes
themes through the real host ThemeSelector in another tab.

Reports and screenshots are written under `dist/docker-app-ui-validation/`.
Host evidence includes host/Agent identity, package digest, asset fingerprint,
viewport, actual theme, executed scenes, cancellation/failure observations,
and runtime image identities. Required scenes and light/dark/narrow screenshots
must all exist before `host` can pass. On failure the named test application is
retained for investigation; resolve that explicitly before rerunning. The
runner refuses to start with pre-existing managed applications on the dedicated
Agent. Fixture results cannot substitute for missing host scenes.

The acceptance environment for this redesign uses an isolated export of host
commit `398ea1d9a3f51e6435ad812ed59447369d8b0ffc`. Its
`controlPlaneRuntimePlan` reuses the existing package-bound validator to load
the private custom-signed test candidate, with signature verification enabled.
The upstream repository is unchanged. The report records this environment
condition; the result applies to that adapted test host and explicit Agent.
