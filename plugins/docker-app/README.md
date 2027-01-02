# Docker App plugin

## Working with a fleet

The cards, table and topology share the same search and selection.
Only the active view is rendered. Use the application menu for infrequent
actions. Select a node to narrow the list before making a batch change.

All nodes appear as soon as the authorized inventory arrives. Refreshing
different nodes proceeds independently. A temporary failure keeps previous
rows available for inspection. Write controls require current access and a
verified node. Losing access clears the rows. Read deadlines include response
body transfer. A lost write response never triggers an automatic resubmission.

Search the node menu by name or address. Use the arrow keys to move through
the results, Enter to select and Escape to return to the trigger. Closing
the menu cancels its pending engine checks. Workspace reads continue.

## Editing Compose

Version 0.8.0 adds per-run and per-app scheduled host mount selection.
Absolute bind sources are excluded by default and cannot be enabled globally.
The Linux Agent must support bind-archive and openat2. It verifies each source
against the app's Docker mounts, including stopped containers. It also handles
permission-denied workspace mounts without changing the source owner or mode.
For database files, enable stop for consistency. Use a database-native backup
when other writers share the data. Restored Agent archives use private
workspace paths and retain permission bits under the plugin identity. Check
the service UID/GID before use. Original absolute paths are never overwritten.
Special files, root mounts, nested filesystems and escaping links are rejected.

Version 0.7.1 keeps the application and tabs visible above the editor. Open
**More** to clone the application, save a template or export files. High-risk
settings appear first. Expand the summary to review other suggestions.

Saved `.env` files with recognized sensitive names open in the key-value
view with those values masked. Review files before sharing your screen.
Raw text, inline YAML and exported files can still show secrets.

## Runtime and storage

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
`docker-compose:managed` (plus optional `event.emit` for redacted operational
audit notifications, which degrades gracefully to a no-op if not granted).
That scoped generation grant activates the Agent's private, allowlisted Compose
command proxy; no node-local Docker host, socket, API key, or per-Agent plugin
configuration is required.

In v0.5.0–v0.6.0, control-plane state stays backward-compatible with existing
`apps`, `app-runtime`, `deployments`, `backups`, and `config.schema.json`, while
adding bounded (`<= 1 MiB`), mutex-guarded, secret-free KV stores: `schedules`
(global & per-app backup schedules, retention, and background auto-update
policies), `templates` (up to 64 user-defined Compose templates with `.env`
values stripped to `env_keys`), `app-meta` (aliases, groups, tags, notes,
pinned state), `activities` (FIFO ledger up to 200 entries), `app-revisions`
(up to 20 Compose config snapshots per app storing `.env` keys/hash only, never
plaintext secrets), and `notifications` (up to 16 named alert channels whose
credentials are isolated in host `secret-scope:docker-app-backup` under
`notify-*` keys with zero plaintext echo).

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

The Apps view separates runtime health from available updates. With attention
sorting, faults appear before optional upgrades. CPU and memory sorting also
applies when metrics arrive after the list. Use **More** on a card for lifecycle
actions. When deploying from **All Nodes**, choose a ready target explicitly.

The deployment drawer opens with the Compose editor available. Expand one
source to use a template, convert a command or import configuration. Review
the affected fields before replacing edits. In Logs, **Options** contains
the time range, tail size, formatting and exclusion filters. Active options
remain visible when collapsed. Deployment tasks report their current phase
without an estimated completion percentage.

For an interactive local preview, run:

```sh
node plugins/docker-app/testing/ui/preview.mjs --port 4173
```

Open `http://127.0.0.1:4173/?agent_id=node-a`. The preview reads the current UI
assets on each request and uses in-memory fixtures for application operations,
files, logs, and HTTP entries. It never connects to Docker or a production host.
The preview-only controls switch light/night themes and reset sample data.
Stop the server with Ctrl+C.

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

The management page is a modern 4-section console workbench built with
zero-build native modular assets (`index.html`, `i18n-dict.js`,
`catalog-icons.js`, `console-ux.js`, `editor.js`, `compose-form.js`,
`views-resources.js`, `views-automation.js`, `views-notifications.js`,
`views-activity.js`, `app-core.js`, `app-authoring.js`, `app-files.js`,
`app-detail.js`, `app-backup.js`, `app-logs.js`, `app-ops-extra.js`,
`app-catalog.js`, `app.js`, `style.css`, `style-workspace.css`,
`style-views.css`, `style-console.css`, `ui-kit.css`, and `ui-kit.js`). `style-console.css`
loads last and owns the shared page rhythm: heads, metric bands, toolbars, cards
and tables. A sticky command bar carries
the brand, the searchable target-node picker (with a cross-node **All Nodes** /
`全部节点` option when two or more deployed nodes exist, live engine badge, and
force refresh), the `Cmd/Ctrl+K` command palette trigger, and the single primary
deployment button (`#deploy-toggle`). Directly beneath sits the 4-section
`#primary-nav` workspace tablist (with roving `ArrowLeft`/`ArrowRight` keyboard
focus) and a freshness indicator (`#workspace-freshness`):

1. **Apps (`应用`)**: Supports persistent **Card View / Compact Table View /
   Ingress Topology View** switching (`localStorage`, including `topology` and
   `nre.docker-app.list_prefs` sort/group persistence), group/tag filtering,
   multi-sort (attention first, name, status, CPU, Memory), inline detail-header
   metadata (alias, group, tags, note, pin via `#app-meta-dialog`), inline CPU &
   Memory micro-bars, lightweight list anomaly badges (zero list-time N+1
   inspect fan-out), in-place **Quick Logs** drawer (`#quick-logs-dialog`),
   scoped per-app non-blocking busy states, and async batch operations. Opening
   an application enters the 6-tab detail workbench (overview, Compose, files,
   logs, HTTP ingress, backups) while keeping a compact searchable catalog rail
   on screens 1280px and wider. Overview surfaces an on-demand **Smart Anomaly
   Diagnostics** card (`GET /api/apps/{id}/diagnostics`) for unhealthy/failing
   apps, **Quick Config** AST-preserving parameter editor (`#quick-config-dialog`),
   **Revision History** diff & rollback (`#revisions-dialog`), **Cross-Node
   Migration 3-Step Wizard** (`#migrate-dialog`), and **Local Config Bundle**
   export (`#bundle-export-dialog`, redacted `.env` skeleton by default with
   explicit plaintext double-confirmation). The Logs tab offers Dozzle-style
   safe DOM JSON parsing with field-click filtering, exclude filters, match-only
   context lines (`0`/`±2`/`±5`), `--until` time windows, configurable refresh
   intervals (`2s`/`4s`/`10s`/`manual`), and `nre.docker-app.log_prefs`
   persistence. The Deploy drawer adds **Remote HTTPS Compose URL Import**
   (DNS-aware SSRF-safe), **Local Config Bundle (.zip) Import** (Zip Slip /
   symlink / UTF-8 / 2 MiB guarded), static **Compose Security & Best-Practice
   Lint** with one-click fixes plus real `docker compose config --quiet` engine
   checks, and an expanded 34-template offline catalog with search, counts,
   deployed badges, and previews. Image update dialogs show inline **Release
   Notes** summaries with bounded caching and graceful offline fallback.
2. **Nodes & Resources (`节点与资源`)**: Displays 4-category node disk usage
   metrics, one-click safe disk cleanup with before/after space delta breakdown,
   sortable read-only tables for **Images** (with linked app navigation and
   non-force removal restricted strictly to unused images), **Named Volumes**,
   and **Networks** (with clickable linked app jumps and scrubbed read-only
   `volume/network inspect-safe` detail drawer `#resource-inspect-dialog`), plus
   **Unmanaged Container Discovery** (`发现未纳管容器`) with secret-free Compose
   draft generation and confirmed controlled stop of legacy containers during
   port cutover.
3. **Automation & Backups (`自动化与备份`)**: Organizes five sub-tabs —
   **Snapshots**, **S3 Repositories**, **Scheduled Backups** (global default +
   per-app cron overrides, retention rules, and stop-for-consistency),
   **Background Auto-Update** (maintenance window, `delay_hours` guard,
   pre-update snapshot toggle, per-app overrides, and on-demand Check Updates
   Now), and **Notifications (`通知告警`)** managing up to 16 named alert
   channels (Generic Webhook, Telegram, Discord, Ntfy, Bark, Feishu, WeCom,
   DingTalk) with scoped-secret storage, zero plaintext echo, DNS-aware SSRF
   guardrails (explicit per-channel Private LAN warning toggle while always
   blocking loopback/link-local/cloud metadata), event & app/group filters,
   cooldown debounce, and pre-save/saved test delivery. Snapshot restore dialogs
   display a redacted Compose Diff preview against the current configuration.
4. **Activity & Tasks (`活动与任务`)** & **Non-Blocking `#task-dock`**: Tracks
   live cancelable background tasks (deployments, backups, restores, cross-node
   migrations, batch operations, update checks) alongside filterable persistent
   activity history (status, source, kind including `app.migrate` and
   `notification.send`). Active deployments register directly in the unified
   async task center with bounded redacted log tails (`<= 4 KiB`) and real
   cancellation forwarding, allowing browser reloads to seamlessly reconnect
   and inspect progress/logs in `#task-dock` or **Activity & Tasks** without
   locking unrelated workspace controls.

### Live Container Runtime, Single-Service Ops, Stats & Scrubbed Inspect

The Agent execution face batches per-node observations into single RPCs to avoid
N+1 fan-out: `runtime-status-batch` (single `docker ps --all`), `stats-batch`
(single `docker stats --no-stream --no-trunc --format {{json .}}`),
`resources-snapshot` (parallel `system df` + `image ls` + `volume ls` +
`network ls`), and `unmanaged-discover`. Single-service `start`, `stop`,
`restart`, and `recreate` run through strict service-name allowlists with
per-app write locks. Container Inspect (`GET /api/apps/{id}/inspect`) calls the
Agent proxy's host-mediated `container inspect-safe` endpoint, which strips
`Config.Env` values down to key names (`env_keys`) before bytes ever leave the
Agent while returning ports, mounts, networks, resource limits, and recent
healthcheck logs.

### Ultra-High-Latency & Lossy-WAN Reliability Model

To stay responsive over 300ms–2000ms+ RTT links with 5%–20%+ packet loss:

- **Control-Plane SWR Caching & Singleflight**: Layered caches protect `engine`
  (5m TTL / 15s failure), `runtime` (90s / 20s), `stats` (30s / 15s),
  `resources` (60s / 15s), and `unmanaged` (45s / 15s), returning stale
  snapshots immediately with `observed_at` and `stale` markers while refreshing
  once in the background.
- **Agent Short Caching & Fleet Isolation**: The Agent caches short-lived CLI
  probes (`ps` 3s, `stats` 5s, `df` 10s, `version` 30s, `info` 10m). Fleet
  aggregation isolates each node with independent timeouts and bounded
  read-only retries (1 retry after 500ms when >= 4s budget remains).
- **Frontend Backpressure**: Sections load lazily when activated; background
  pollers enforce single-flight non-overlapping execution, pause automatically
  on `visibilitychange` hidden tabs, apply exponential backoff on consecutive
  failures (4s -> 8s -> 16s -> 30s), and retry 512 KiB workspace transfer
  chunks up to 2 times on transient errors.

### Upstream Agent Compatibility & Graceful Degradation

Full v0.6.0 capabilities (single-service actions, upgraded log options with
`--until`, live stats, scrubbed Inspect with `state_error` and
`health_failing_streak`, silent `docker compose config --quiet` preflight,
read-only scrubbed `volume/network inspect-safe`, node image/volume/network
listings, safe unused image removal, and unmanaged container discovery/stop)
require an updated `nginx-reverse-emby` Agent with the extended `dockerproxy`
allowlist. Against older Agents, newly added endpoints catch proxy denial or
unknown-action errors and degrade cleanly with explicit `supported: false` /
`legacy_fallback: true` banners (and automatic fallback to legacy `logs
--no-color` or control-plane YAML preflight) with zero regression to existing
workflows. Excluded high-risk primitives (`docker exec`, private registry login,
force image removal, manual `docker pull`/`docker load`, network/volume
create/delete/prune, GitOps sync, SSE/WebSocket streams, arbitrary host path
reads) remain strictly denied.

### Async Orchestration, Scheduled Automation & Host `event.emit`

- **Asynchronous Jobs**: `POST /api/backup/run`, `POST /api/backup/restore`,
  `POST /api/apps/batch`, and `POST /api/automation/check-updates?async=1`
  return `202 Accepted` with a tracked task record (`GET /api/activities`,
  `GET /api/tasks/{id}`, `POST /api/tasks/{id}/cancel`), enforce per-app write
  locks and bounded global background concurrency (4 slots), and survive page
  reloads.
- **Backup Consistency, Retention & Pre-Update Snapshots**: Manual and
  scheduled backups support optional `stop_for_consistency` (stopping running
  apps before archiving and restoring them in a `defer` block), post-backup S3
  retention pruning (`keep_last` 1..64 and `max_age_days` 0..365, always
  retaining at least the newest valid snapshot), and optional
  `backup_before_update` (aborting an image update if the pre-update snapshot
  fails).
- **Background Scheduler & `event.emit`**: Under `Controller.activate`/`stop`,
  a 60-second scheduler evaluates 5-field cron schedules, maintenance windows,
  and `delay_hours` (0..168h) update guards. Redacted `event.emit` audit events
  (`<= 4096B` metadata) are emitted on container anomaly transitions (15-minute
  per-service debounce) and automation failures, silently falling back to a
  no-op if `event.emit` is not granted.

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
- **Multi-Service Visual Form Wizard, Template Assistant, Custom Templates, One-Stop HTTP Ingress & Editor Tools**:
  The Deploy drawer supports bidirectional **Multi-Service Visual Form Wizard <->
  Split Composer <-> Compose YAML** editing (covering services, images,
  container names, restart policies, commands, ports with IP/`/tcp`/`/udp`,
  relative volumes with `:ro`/`:rw`, `environment`, `depends_on`, and `networks`,
  while protecting advanced YAML directives from accidental loss), a structured
  **Template Setup Assistant** (with `.env` descriptions, cryptographically
  secure random secret generation, and occupied host port conflict detection
  with free port suggestions), a **Custom Template Library**
  (`GET/POST/DELETE /api/templates`, stripping `.env` secret values down to
  `env_keys` placeholders), and an optional **One-Stop HTTP Ingress** section
  that creates the reverse-proxy rule after deploy without rolling back the
  deployed app on rule failure (offering a one-click retry banner). Both Compose
  and workspace text editors feature a synchronized **line-number gutter**
  (highlighting YAML preflight error lines) and an in-editor `Ctrl/Cmd+F`
  **Find & Replace** toolbar.
- **Offline Templates, Clone & Import/Export**: Built-in offline starter
  templates are organized by category (`常用`, `Web`, `媒体与文件`,
  `数据库与缓存`, `实用工具`, `自定义`) and insert freely editable YAML. Applications can
  be cloned to the current or another online ready node (enforcing a distinct
  application ID), exported as `compose.yaml` / `.env`, or populated by
  importing local UTF-8 files within `MaxConfigBytes`.

### Logs Diagnostics Console

The viewer renders up to 500 lines per page. Search and export cover the
buffered snapshot across pages. Reading earlier lines or selecting text
pauses following the tail. Closing the viewer releases the snapshot.
An unchanged response can carry `logs_unchanged` and `logs_tag` when the
caller sent `if_logs_tag`. Older clients can continue to request full logs.

- **Upgraded Options (`tail`, `since`, `timestamps`, `color`) & Legacy Fallback**:
  Operators can select tail depth (`100`–`2000` lines), time window
  (`15m`/`1h`/`6h`/`24h`), timestamps, and ANSI color rendering (escaped safely
  as DOM nodes without HTML injection). Older Agents automatically fall back to
  basic `--no-color` logs with an inline notice banner.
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
engine state in the command bar, the **Automation & Backups** section for global
S3 repositories and cross-app snapshots, deployment from the command bar or the
empty inventory, start/stop/restart in the identity header, image update and
rollback from the overview's service-image block, version policy from each
service row, Compose and workspace files from their sections, logs from the log
section, HTTP ingress from its section, per-app backup scope/runs/restore/delete
from the backup section, and disk cleanup from the inventory header. Drafts keep
their navigation and unload protection.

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
optional host bind mounts), lets the operator choose a target S3 repository with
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

Its thirteen scenes cover the Apps card inventory (`apps`), compact table view
(`apps-table`), ingress & port topology view (`topology`), cross-node fleet
overview (`fleet`), deployment drawer with multi-service wizard/templates
(`deploy`), Nodes & Resources (`resources`), Unmanaged Container discovery
(`unmanaged`), Automation & Scheduled Backups (`automation`), Activity & Tasks
with non-blocking `#task-dock` (`activity`), detail overview with single-service
controls (`detail`), scrubbed Container Inspect drawer (`inspect`), workspace
files (`files`), and upgraded service logs (`logs`). Each scene waits for an anchor of the current interface before
the capture, so a page that fails to render records a failing gallery entry
instead of a stale image, and the requested theme must match the page root or
the run fails.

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
