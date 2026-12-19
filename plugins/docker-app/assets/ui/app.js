// Theme resolution is owned by ui-kit.js: host mode follows localStorage.theme,
// migrates legacy host values, and writes data-theme/data-theme-family before paint.
if (window.NREUI && window.NREUI.i18n && typeof window.NREUI.i18n.registerPhrases === "function") {
  window.NREUI.i18n.registerPhrases(window.DockerAppI18n || { exact: {}, patterns: [] });
}

const statusNode = document.querySelector("#app-status");
const loadingNode = document.querySelector("#app-loading");
const unavailableNode = document.querySelector("#app-unavailable");
const deniedNode = document.querySelector("#app-denied");
const contextNode = document.querySelector("#app-context");
const workspaceNode = document.querySelector("#app-workspace");
const listNode = document.querySelector("#app-list");
const appCardTemplate = document.querySelector("#app-card-template");
const emptyNode = document.querySelector("#app-empty");
const countNode = document.querySelector("#app-count");
const inventoryChipsNode = document.querySelector("#inventory-chips");
const createPanel = document.querySelector("#app-create");
const listPanel = document.querySelector("#app-list-panel");
const workspaceHead = document.querySelector(".workspace-head");
const detailPanel = document.querySelector("#app-detail");
const detailIdle = document.querySelector("#detail-idle");
const detailTitle = document.querySelector("#detail-title");
const detailStatus = document.querySelector("#detail-status");
const detailOpen = document.querySelector("#detail-open");
const detailDomain = document.querySelector("#detail-domain");
const detailStart = document.querySelector("#detail-start");
const detailStop = document.querySelector("#detail-stop");
const detailRestart = document.querySelector("#detail-restart");
const detailNav = document.querySelector("#detail-nav");
const detailBack = document.querySelector("#detail-back");
const createTemplates = document.querySelector("#create-templates");
const overviewPanel = document.querySelector("#detail-overview");
const filesPanel = document.querySelector("#detail-files");
const httpPanel = document.querySelector("#detail-http");
const backupPanel = document.querySelector("#detail-backup");
const backupCenterView = document.querySelector("#backup-center-view");
const backupCenterTitle = document.querySelector("#backup-center-title");
const backupCenterRefresh = document.querySelector("#backup-center-refresh");
const backupRepoAdd = document.querySelector("#backup-repo-add");
const backupCenterAgentWrap = document.querySelector("#backup-center-agent-wrap");
const backupCenterAgent = document.querySelector("#backup-center-agent");
const backupCenterOfflineNotice = document.querySelector("#backup-center-offline-notice");
const backupCenterTabs = document.querySelector("#backup-center-tabs");
const backupSnapshotsPanel = document.querySelector("#backup-center-snapshots");
const backupReposPanel = document.querySelector("#backup-center-repos");
const backupRepoDialog = document.querySelector("#backup-repo-dialog");
const backupRepoForm = document.querySelector("#backup-repo-form");
const backupRepoDialogTitle = document.querySelector("#backup-repo-dialog-title");
const backupRepoClose = document.querySelector("#backup-repo-close");
const backupRepoCancel = document.querySelector("#backup-repo-cancel");
const backupRepoTest = document.querySelector("#backup-repo-test");
const backupRepoSubmit = document.querySelector("#backup-repo-submit");
const backupRepoName = document.querySelector("#backup-repo-name");
const backupRepoID = document.querySelector("#backup-repo-id");
const backupRepoEndpoint = document.querySelector("#backup-repo-endpoint");
const backupRepoHttpWarning = document.querySelector("#backup-repo-http-warning");
const backupRepoBucket = document.querySelector("#backup-repo-bucket");
const backupRepoRegion = document.querySelector("#backup-repo-region");
const backupRepoPrefix = document.querySelector("#backup-repo-prefix");
const backupRepoAK = document.querySelector("#backup-repo-ak");
const backupRepoSK = document.querySelector("#backup-repo-sk");
const backupRepoAKLabel = document.querySelector("#backup-repo-ak-label");
const backupRepoSKLabel = document.querySelector("#backup-repo-sk-label");
const backupRepoCredsHint = document.querySelector("#backup-repo-creds-hint");
const backupRepoTestAgentWrap = document.querySelector("#backup-repo-test-agent-wrap");
const backupRepoTestAgent = document.querySelector("#backup-repo-test-agent");
const backupRepoOfflineNotice = document.querySelector("#backup-repo-offline-notice");
const backupRepoDefault = document.querySelector("#backup-repo-default");
const backupRepoTestResult = document.querySelector("#backup-repo-test-result");
const restoreDialog = document.querySelector("#restore-dialog");
const restoreForm = document.querySelector("#restore-form");
const restoreCopy = document.querySelector("#restore-copy");
const restoreFeedback = document.querySelector("#restore-feedback");
const restoreSummary = document.querySelector("#restore-summary");
const restoreAgent = document.querySelector("#restore-agent");
const restoreAgentHint = document.querySelector("#restore-agent-hint");
const restoreFreshNote = document.querySelector("#restore-fresh-note");
const restoreOverwriteBox = document.querySelector("#restore-overwrite-box");
const restoreOverwriteDesc = document.querySelector("#restore-overwrite-desc");
const restoreConfirmInput = document.querySelector("#restore-confirm-input");
const restoreCancel = document.querySelector("#restore-cancel");
const restoreConfirm = document.querySelector("#restore-confirm");
const composeForm = document.querySelector("#compose-form");
const composeSubmit = document.querySelector("#compose-submit");
const composeCloneApp = document.querySelector("#compose-clone-app");
const composeExportYaml = document.querySelector("#compose-export-yaml");
const composeExportEnv = document.querySelector("#compose-export-env");
const composeImportCompose = document.querySelector("#compose-import-compose");
const composeImportComposeInput = document.querySelector("#compose-import-compose-input");
const composeImportEnv = document.querySelector("#compose-import-env");
const composeImportEnvInput = document.querySelector("#compose-import-env-input");
const composePreflight = document.querySelector("#compose-preflight");
const composeEnvVars = document.querySelector("#compose-env-vars");
const createImportCompose = document.querySelector("#create-import-compose");
const createImportComposeInput = document.querySelector("#create-import-compose-input");
const createImportEnv = document.querySelector("#create-import-env");
const createImportEnvInput = document.querySelector("#create-import-env-input");
const createPreflight = document.querySelector("#create-preflight");
const createEnvVars = document.querySelector("#create-env-vars");
const createTemplateCategories = document.querySelector("#create-template-categories");
const createTemplateList = document.querySelector("#create-template-list");
const dockerRunPanel = document.querySelector("#docker-run-panel");
const dockerRunInput = document.querySelector("#docker-run-input");
const dockerRunConvert = document.querySelector("#docker-run-convert");
const dockerRunClear = document.querySelector("#docker-run-clear");
const dockerRunError = document.querySelector("#docker-run-error");
const dockerRunWarnings = document.querySelector("#docker-run-warnings");
const logsPanel = document.querySelector("#logs-panel");
const logsService = document.querySelector("#logs-service");
const logsRefresh = document.querySelector("#logs-refresh");
const logsPause = document.querySelector("#logs-pause");
const logsFollow = document.querySelector("#logs-follow");
const logsTailSelect = document.querySelector("#logs-tail");
const logsSinceSelect = document.querySelector("#logs-since");
const logsTimestampsBtn = document.querySelector("#logs-timestamps");
const logsColorBtn = document.querySelector("#logs-color");
const logsLegacyBanner = document.querySelector("#logs-legacy-banner");
const logsCopy = document.querySelector("#logs-copy");
const logsCopyFull = document.querySelector("#logs-copy-full");
const logsDownload = document.querySelector("#logs-download");
const logsDownloadFull = document.querySelector("#logs-download-full");
const logsWrapBtn = document.querySelector("#logs-wrap");
const logsFullscreenBtn = document.querySelector("#logs-fullscreen");
const logsSearchInput = document.querySelector("#logs-search");
const logsRegexBtn = document.querySelector("#logs-regex");
const logsMatchCount = document.querySelector("#logs-match-count");
const logsMatchPrev = document.querySelector("#logs-match-prev");
const logsMatchNext = document.querySelector("#logs-match-next");
const logsMatchesOnlyBtn = document.querySelector("#logs-matches-only");
const logsRegexError = document.querySelector("#logs-regex-error");
const logsLevelFilterNode = document.querySelector("#logs-level-filter");
const logsTruncatedBanner = document.querySelector("#logs-truncated-banner");
const logsFilterBanner = document.querySelector("#logs-filter-banner");
const logsFilterSummary = document.querySelector("#logs-filter-summary");
const logsFilterClear = document.querySelector("#logs-filter-clear");
const logsShell = document.querySelector(".logs-terminal-shell");
const logsStatus = document.querySelector("#logs-status");
const logsView = document.querySelector("#logs-view");
const logsEmpty = document.querySelector("#logs-empty");
const logsContext = document.querySelector("#logs-context");
const createForm = document.querySelector("#create-form");
const createTitle = document.querySelector("#app-create-title");
const createSubmit = document.querySelector("#create-submit");
const createCancel = document.querySelector("#create-cancel");
const createBack = document.querySelector("#create-back");
const deployToggle = document.querySelector("#deploy-toggle");
const diskCleanup = document.querySelector("#disk-cleanup");
const batchUpdateToggle = document.querySelector("#batch-update-toggle");
const batchModeToggle = document.querySelector("#batch-mode-toggle");
const fleetSummaryNode = document.querySelector("#fleet-summary");
const runtimeProbeBanner = document.querySelector("#runtime-probe-banner");
const runtimeProbeCopy = document.querySelector("#runtime-probe-copy");
const runtimeProbeRetry = document.querySelector("#runtime-probe-retry");
const batchBar = document.querySelector("#batch-bar");
const batchCount = document.querySelector("#batch-count");
const batchSelectAll = document.querySelector("#batch-select-all");
const batchClear = document.querySelector("#batch-clear");
const batchStart = document.querySelector("#batch-start");
const batchRestart = document.querySelector("#batch-restart");
const batchStop = document.querySelector("#batch-stop");
const batchExit = document.querySelector("#batch-exit");
const batchResult = document.querySelector("#batch-result");
const createAgentWrap = document.querySelector("#create-agent-wrap");
const createAgentSelect = document.querySelector("#create-agent");
const batchUpdateDialog = document.querySelector("#batch-update-dialog");
const batchUpdateForm = document.querySelector("#batch-update-form");
const batchUpdateClose = document.querySelector("#batch-update-close");
const batchUpdateCancel = document.querySelector("#batch-update-cancel");
const batchUpdateConfirm = document.querySelector("#batch-update-confirm");
const batchUpdateSafeSection = document.querySelector("#batch-update-safe-section");
const batchUpdateSafeCount = document.querySelector("#batch-update-safe-count");
const batchUpdateSafeList = document.querySelector("#batch-update-safe-list");
const batchUpdateSkippedSection = document.querySelector("#batch-update-skipped-section");
const batchUpdateSkippedCount = document.querySelector("#batch-update-skipped-count");
const batchUpdateSkippedList = document.querySelector("#batch-update-skipped-list");
const batchUpdateProgress = document.querySelector("#batch-update-progress");
const diskCleanupDialog = document.querySelector("#disk-cleanup-dialog");
const diskCleanupContext = document.querySelector("#disk-cleanup-context");
const diskCleanupClose = document.querySelector("#disk-cleanup-close");
const diskCleanupAgentWrap = document.querySelector("#disk-cleanup-agent-wrap");
const diskCleanupAgent = document.querySelector("#disk-cleanup-agent");
const diskCleanupLoading = document.querySelector("#disk-cleanup-loading");
const diskCleanupError = document.querySelector("#disk-cleanup-error");
const diskCleanupMetrics = document.querySelector("#disk-cleanup-metrics");
const diskCleanupScope = document.querySelector("#disk-cleanup-scope");
const diskCleanupEmpty = document.querySelector("#disk-cleanup-empty");
const diskCleanupResult = document.querySelector("#disk-cleanup-result");
const diskCleanupRefresh = document.querySelector("#disk-cleanup-refresh");
const diskCleanupCancel = document.querySelector("#disk-cleanup-cancel");
const diskCleanupConfirm = document.querySelector("#disk-cleanup-confirm");
const agentSelect = document.querySelector("#agent-select");
const agentPickerRoot = document.querySelector('[data-agent-picker="workspace"]');
const nodeEmpty = document.querySelector("#app-node-empty");
const undeployedNode = document.querySelector("#app-undeployed");
const offlineNode = document.querySelector("#app-offline");
const executionUnavailableNode = document.querySelector("#app-execution-unavailable");
const engineGuide = document.querySelector("#engine-guide");
const engineStatus = document.querySelector("#engine-status");
const engineScript = document.querySelector("#engine-install-script");
const daemonWrap = document.querySelector("#engine-daemon-json-wrap");
const daemonNode = document.querySelector("#engine-daemon-json");
const copyScript = document.querySelector("#copy-install-script");
const copyDaemon = document.querySelector("#copy-daemon-json");
const idInput = createForm ? createForm.querySelector('input[name="id"]') : null;
const composeInput = createForm ? createForm.querySelector('textarea[name="compose"]') : null;
const envInput = createForm ? createForm.querySelector('textarea[name="env"]') : null;
const autoUpdateInput = createForm ? createForm.querySelector('input[name="auto_update"]') : null;
const detailComposeInput = composeForm ? composeForm.querySelector('textarea[name="compose"]') : null;
const detailEnvInput = composeForm ? composeForm.querySelector('textarea[name="env"]') : null;
const detailAutoUpdateInput = composeForm ? composeForm.querySelector('input[name="auto_update"]') : null;
const confirmDialog = document.querySelector("#confirm-dialog");
const confirmTitle = document.querySelector("#confirm-title");
const confirmBody = document.querySelector("#confirm-body");
const confirmOk = document.querySelector("#confirm-ok");
const confirmCancel = document.querySelector("#confirm-cancel");
const riskConfirmDialog = document.querySelector("#risk-confirm-dialog");
const riskConfirmContext = document.querySelector("#risk-confirm-context");
const riskConfirmGroups = document.querySelector("#risk-confirm-groups");
const riskConfirmCancel = document.querySelector("#risk-confirm-cancel");
const riskConfirmOk = document.querySelector("#risk-confirm-ok");
const riskConfirmClose = document.querySelector("#risk-confirm-close");
const composeDiffDialog = document.querySelector("#compose-diff-dialog");
const composeDiffContext = document.querySelector("#compose-diff-context");
const composeDiffContent = document.querySelector("#compose-diff-content");
const composeDiffCancel = document.querySelector("#compose-diff-cancel");
const composeDiffConfirm = document.querySelector("#compose-diff-confirm");
const composeDiffClose = document.querySelector("#compose-diff-close");
const updateDialog = document.querySelector("#update-dialog");
const updateForm = document.querySelector("#update-form");
const updateCopy = document.querySelector("#update-copy");
const updateServices = document.querySelector("#update-services");
const updateConfirm = document.querySelector("#update-confirm");

// All native dialogs reset their result and return focus to the caller.
const dialogClosures = new WeakMap();
const openDialog = (dialog, initialFocus) => {
  if (dialog.open) return false;
  let closed;
  dialogClosures.set(dialog, new Promise((resolve) => { closed = resolve; }));
  const trigger = document.activeElement;
  dialog.returnValue = "";
  dialog.tabIndex = -1;
  const cancel = () => { dialog.returnValue = "cancel"; };
  const keydown = (event) => {
    if (event.key !== "Tab") return;
    const nodes = Array.from(dialog.querySelectorAll('button,input,textarea,select,a[href],[tabindex]'))
      .filter((node) => !node.disabled && node.tabIndex >= 0 && node.getClientRects().length);
    const first = nodes[0], last = nodes[nodes.length - 1];
    if (!first) { event.preventDefault(); dialog.focus(); return; }
    if (event.shiftKey && (document.activeElement === first || !dialog.contains(document.activeElement))) {
      event.preventDefault(); last.focus();
    } else if (!event.shiftKey && (document.activeElement === last || !dialog.contains(document.activeElement))) {
      event.preventDefault(); first.focus();
    }
  };
  dialog.addEventListener("cancel", cancel);
  dialog.addEventListener("keydown", keydown);
  dialog.addEventListener("close", () => {
    dialog.removeEventListener("cancel", cancel);
    dialog.removeEventListener("keydown", keydown);
    if (trigger?.isConnected && !trigger.disabled) trigger.focus();
    else document.querySelector("#workspace-refresh")?.focus();
    dialogClosures.delete(dialog);
    closed();
  }, { once: true });
  dialog.showModal();
  initialFocus?.focus();
  return true;
};

const askConfirm = async ({ title, body, confirm = "确定", cancel = "取消", danger = false, hideConfirm = false } = {}) => {
  if (!confirmDialog || typeof confirmDialog.showModal !== "function") {
    const text = [title, body].filter(Boolean).join("\n");
    if (hideConfirm) {
      window.alert(text);
      return Promise.resolve(false);
    }
    return Promise.resolve(window.confirm(text));
  }
  if (confirmDialog.open) return Promise.resolve(false);
  if (dialogClosures.has(confirmDialog)) await dialogClosures.get(confirmDialog);
  if (confirmTitle) confirmTitle.textContent = title || "确认";
  if (confirmBody) {
    confirmBody.textContent = body || "";
    confirmBody.hidden = !body;
  }
  if (confirmOk) {
    confirmOk.textContent = confirm;
    confirmOk.dataset.danger = danger ? "true" : "false";
    confirmOk.hidden = !!hideConfirm;
  }
  if (confirmCancel) {
    confirmCancel.textContent = cancel;
    confirmCancel.hidden = false;
  }
  return new Promise((resolve) => {
    const previous = statusNode?.textContent || "";
    const previousState = statusNode?.dataset.state;
    showStatus("等待确认操作。", false, "confirming");
    const onClose = () => {
      showStatus(previous, previousState === "failed", previousState);
      resolve(confirmDialog.returnValue === "ok");
    };
    confirmDialog.addEventListener("close", onClose, { once: true });
    openDialog(confirmDialog, confirmCancel);
  });
};

let busy = false;
let busyFocusTarget = null;
const ALL_NODES_ID = "__all__";
let selectedAgentID = "";
let agentsCache = [];
let engineReady = false;
let agentOnline = false;
let lastEngine = null;
let fleetNodeFilter = "all";
let batchMode = false;
const batchSelected = new Set();
let pendingLogService = "";
let pendingForceRefresh = false;
let pendingDetailForceRefresh = false;
let batchUpdateRunning = false;
let diskCleanupState = { agentID: "", preview: null, loading: false, running: false, seq: 0 };
let workspaceSeq = 0;
let workspaceAbortController = null;
let runtimeStatusAbortController = null;
let runtimeStatusInFlightPath = "";
let imageRefreshAbortController = null;
const runtimeStatusInFlight = new Map();
let runtimeRetryTimer = null;
let lastRenderedAgentID = "";
const isAbortError = (error) => Boolean(error && (error.name === "AbortError" || error.code === 20));
const abortRuntimeStatusInFlight = () => {
  if (runtimeRetryTimer) {
    clearTimeout(runtimeRetryTimer);
    runtimeRetryTimer = null;
  }
  if (runtimeStatusInFlightPath) {
    runtimeStatusInFlight.delete(runtimeStatusInFlightPath);
    runtimeStatusInFlightPath = "";
  }
  runtimeStatusInFlight.clear();
  if (runtimeStatusAbortController) {
    runtimeStatusAbortController.abort();
    runtimeStatusAbortController = null;
  }
};
const resetWorkspaceControllers = () => {
  if (workspaceAbortController) workspaceAbortController.abort();
  abortRuntimeStatusInFlight();
  if (imageRefreshAbortController) imageRefreshAbortController.abort();
  imageRefreshAbortController = null;
  workspaceAbortController = new AbortController();
  return workspaceAbortController.signal;
};
let contextVersion = 0;
let readVersion = 0;
let detailRequest = 0;
let detailInFlight = "";
const contextSnapshot = () => ({ version: contextVersion, read: readVersion, agent: selectedAgentID });
const contextCurrent = (snapshot) => snapshot.version === contextVersion && snapshot.read === readVersion && snapshot.agent === selectedAgentID;
let view = "list";
let lastApps = [];
let selectedAppID = "";
let listSelectionID = "";
let restoreTarget = null;
let detailSection = "overview";
let detailApp = null;
let navigationVersion = 0;
const advanceNavigation = () => { navigationVersion += 1; };
const navigationSnapshot = () => ({
  ...contextSnapshot(), navigation: navigationVersion, view,
  app: selectedAppID, section: detailSection, create: !createPanel.hidden,
});
const navigationCurrent = (snapshot) => contextCurrent(snapshot)
  && snapshot.navigation === navigationVersion && snapshot.view === view
  && snapshot.app === selectedAppID && snapshot.section === detailSection
  && snapshot.create === !createPanel.hidden;
let logsPaused = false;
let logsFollowing = true;
let logsScrollingByReader = false;
let logsTimer = null;
let logsTail = 200;
let logsSince = "";
let logsTimestamps = false;
let logsColor = false;
let logsInFlight = false;
let logsFailures = 0;
let logsAbortController = null;
let trackAsyncTask = () => {};
let logsLoaded = false;
let logsSnapshotKey = "";
let logsSeq = 0;
const ALL_SERVICES_LOG_TARGET = "__all__";
const MAX_CONFIG_BYTES = 1048576;
let logsRawText = "";
let logsTruncated = false;
let logsSearchQuery = "";
let logsSearchRegex = false;
let logsMatchesOnly = false;
let logsLevelFilter = "all";
let logsWrap = true;
let logsFullscreen = false;
let logsMatchedRows = [];
let logsActiveMatchIndex = -1;
let activeTemplateCategory = "all";
let selectedTemplateName = "blank";
let cloneSourceID = "";
let filesDirty = false;
let filesEditorOpen = false;
let filesMountedFor = "";
let composeFilledFor = "";
let composeDraftOwner = "";
let syncSelectionActions = () => {};
const engineCache = new Map();
const ENGINE_CACHE_MS = 120000;
const ENGINE_PROBE_CONCURRENCY = 3;
const LOG_REFRESH_MS = 4000;
const OFFICIAL_INSTALL_SCRIPT = "curl -fsSL https://get.docker.com | sh";
const COMPOSE_TEMPLATES = {};
const TEMPLATE_CATEGORY_ORDER = {
  all: [],
  web: [],
  media: [],
  files: [],
  data: [],
  tools: [],
};
const initCatalogTemplates = () => {
  const catalog = window.DockerAppCatalog?.TEMPLATES || [];
  catalog.forEach((tpl) => {
    COMPOSE_TEMPLATES[tpl.id] = {
      id: tpl.id,
      category: tpl.category || "web",
      featured: Boolean(tpl.featured),
      name: tpl.name || tpl.id,
      desc: tpl.tagline || "",
      kind: tpl.icon || "container",
      defaultAppId: tpl.defaultAppId || "",
      defaultPort: tpl.defaultPort || 0,
      compose: tpl.compose || "",
      env: tpl.env ?? "",
    };
    if (tpl.featured) TEMPLATE_CATEGORY_ORDER.all.push(tpl.id);
    if (TEMPLATE_CATEGORY_ORDER[tpl.category]) TEMPLATE_CATEGORY_ORDER[tpl.category].push(tpl.id);
  });
  if (!COMPOSE_TEMPLATES.blank) {
    COMPOSE_TEMPLATES.blank = { id: "blank", category: "web", featured: true, name: "空白", desc: "手写 YAML", kind: "blank", compose: "", env: "" };
    TEMPLATE_CATEGORY_ORDER.all.push("blank");
  }
  if (!TEMPLATE_CATEGORY_ORDER.web.includes("blank")) TEMPLATE_CATEGORY_ORDER.web.push("blank");
};
initCatalogTemplates();
const statsRing = window.DockerAppUX ? window.DockerAppUX.createStatsRing(18) : null;
const conditionalApiCache = window.DockerAppUX ? window.DockerAppUX.createConditionalCache() : null;
let pendingIngressPortForApp = null;

const panelAuthHeaders = () => {
  const headers = { "Content-Type": "application/json" };
  try {
    const session = window.localStorage.getItem("panel_session");
    const token = window.localStorage.getItem("panel_token");
    if (session) headers.Authorization = `Bearer ${session}`;
    else if (token) headers["X-Panel-Token"] = token;
  } catch (_error) {
    // Cookie-only same-origin auth still applies.
  }
  return headers;
};

let statusTimer = null;
const STATUS_CLEAR_MS = 4000;

const showStatus = (message, isError, state) => {
  if (!statusNode) return;
  if (statusTimer) {
    clearTimeout(statusTimer);
    statusTimer = null;
  }
  statusNode.hidden = !message;
  statusNode.textContent = message || "";
  if (!message) {
    delete statusNode.dataset.error;
    delete statusNode.dataset.tone;
    delete statusNode.dataset.state;
    return;
  }
  const cancelled = !isError && /^已取消/.test(message);
  state ||= isError ? "failed" : cancelled ? "cancelled" : /^正在/.test(message) ? "running" : "succeeded";
  if (/已.*(但|，).*刷新失败/.test(message)) state = "partial";
  statusNode.dataset.state = state;
  statusNode.dataset.error = isError ? "true" : "false";
  statusNode.dataset.tone = state === "failed" ? "error" : state === "succeeded" ? "success" : "info";
  if (state === "cancelled") {
    statusTimer = setTimeout(() => {
      if (statusNode.textContent === message) showStatus("", false);
    }, STATUS_CLEAR_MS);
  }
};

const newOperationKey = () => {
  const bytes = new Uint8Array(16);
  crypto.getRandomValues(bytes);
  return `operation/ui/${Array.from(bytes, (value) => value.toString(16).padStart(2, "0")).join("")}`;
};

const panelJSON = async (path, options = {}) => {
  const isConditionalGet = conditionalApiCache
    && (!options.method || options.method === "GET")
    && /^api\/apps(\?|$)|^api\/apps\/runtime-status(\?|$)/.test(path)
    && !/[?&]refresh=1(?:&|$)/.test(path);
  const conditionalHeaders = isConditionalGet ? conditionalApiCache.headersFor(path) : {};
  const response = await fetch(path, {
    credentials: "same-origin",
    ...options,
    headers: { ...panelAuthHeaders(), ...conditionalHeaders, ...(options.headers || {}) },
  });
  if (response.status === 304 && isConditionalGet) {
    const cached = conditionalApiCache.cachedData(path);
    if (cached) return cached;
  }
  const payload = await response.json().catch(() => ({}));
  if (response.status === 403) {
    throw Object.assign(new Error(payload.error || payload.message || "无权访问"), { denied: true, status: 403 });
  }
  if (!response.ok) {
    throw Object.assign(new Error(payload.error || payload.message || "请求失败"), { status: response.status });
  }
  if (isConditionalGet) conditionalApiCache.record(path, response, payload);
  return payload;
};

const sendPluginJSON = async (path, body, options = {}) => {
  conditionalApiCache?.clear();
  const response = await fetch(path, {
    method: options.method || "POST",
    credentials: "same-origin",
    signal: options.signal,
    headers: {
      ...panelAuthHeaders(),
      "X-NRE-Operation-Key": newOperationKey(),
    },
    body: body === undefined ? undefined : JSON.stringify(body),
  });
  const payload = await response.json().catch(() => ({}));
  if (!response.ok) {
    throw Object.assign(new Error(payload.error || payload.message || "保存失败"), {
      status: response.status,
      preview: payload.preview,
      yamlError: payload.yaml_error,
      portConflicts: payload.port_conflicts,
      variables: payload.variables,
      hasMessage: Boolean(payload.error || payload.message),
    });
  }
  return payload;
};

const sendPluginDelete = (path) => sendPluginJSON(path, undefined, { method: "DELETE" });

const isSensitiveEnvName = (name) => {
  const parts = String(name || "").trim().toUpperCase().split(/[^A-Z0-9]+/).filter(Boolean);
  for (let i = 0; i < parts.length; i += 1) {
    const part = parts[i];
    if (part === "PASSWORD" || part === "PASSWD" || part === "SECRET" || part === "CREDENTIAL" || part === "CREDENTIALS" || part === "AUTHORIZATION") return true;
    if (part === "TOKEN" && (i === parts.length - 1 || (i + 1 < parts.length && (parts[i + 1] === "VALUE" || parts[i + 1] === "SECRET")))) return true;
    if (part === "KEY" && i === parts.length - 1 && (i === 0 || parts[i - 1] !== "PUBLIC")) return true;
  }
  return false;
};

const unquoteDotEnvValue = (raw) => {
  const value = String(raw || "").trim();
  if (value.length >= 2) {
    if (value[0] === "'" && value[value.length - 1] === "'" && !value.slice(1, -1).includes("'")) {
      return value.slice(1, -1);
    }
    if (value[0] === '"' && value[value.length - 1] === '"') {
      const inner = value.slice(1, -1);
      let escaped = false;
      let hasUnescapedQuote = false;
      for (let i = 0; i < inner.length; i += 1) {
        const ch = inner[i];
        if (escaped) { escaped = false; continue; }
        if (ch === "\\") { escaped = true; continue; }
        if (ch === '"') { hasUnescapedQuote = true; break; }
      }
      if (!hasUnescapedQuote) {
        let out = "";
        for (let i = 0; i < inner.length; i += 1) {
          if (inner[i] === "\\" && i + 1 < inner.length) {
            i += 1;
            if (inner[i] === '"' || inner[i] === "$" || inner[i] === "\\") out += inner[i];
            else if (inner[i] === "n") out += "\n";
            else if (inner[i] === "r") out += "\r";
            else out += `\\${inner[i]}`;
          } else {
            out += inner[i];
          }
        }
        return out;
      }
    }
  }
  return value;
};

const formatDotEnvValue = (value) => {
  const text = String(value ?? "");
  if (!text) return "";
  const needsQuote = text.trim() !== text || /[\n\r"'#$]/.test(text);
  if (!needsQuote) return text;
  if (!/['\n\r]/.test(text)) return `'${text}'`;
  const escaped = text
    .replace(/\\/g, "\\\\")
    .replace(/"/g, '\\"')
    .replace(/\$/g, "\\$")
    .replace(/\n/g, "\\n")
    .replace(/\r/g, "\\r");
  return `"${escaped}"`;
};

const parseDotEnvEntries = (text) => {
  const normalized = String(text || "").replace(/\r\n/g, "\n");
  const trailingNewline = normalized.endsWith("\n");
  const rawLines = normalized ? (trailingNewline ? normalized.slice(0, -1).split("\n") : normalized.split("\n")) : [];
  const entries = rawLines.map((line) => {
    const match = line.match(/^(\s*(?:export\s+)?)([A-Za-z_][A-Za-z0-9_]*)\s*=(.*)$/);
    if (!match) return { kind: "raw", text: line };
    return {
      kind: "kv",
      prefix: match[1] || "",
      key: match[2],
      value: unquoteDotEnvValue(match[3]),
      originalLine: line,
      dirty: false,
    };
  });
  return { entries, trailingNewline };
};

const serializeDotEnvEntries = (entries, trailingNewline = false) => {
  const lines = [];
  entries.forEach((entry) => {
    if (entry.kind === "raw") {
      lines.push(entry.text);
      return;
    }
    if (!entry.dirty && entry.originalLine !== null && entry.originalLine !== undefined) {
      lines.push(entry.originalLine);
      return;
    }
    const key = String(entry.key || "").trim();
    if (!key) return;
    lines.push(`${entry.prefix || ""}${key}=${formatDotEnvValue(entry.value)}`);
  });
  if (!lines.length) return "";
  return lines.join("\n") + (trailingNewline ? "\n" : "");
};

const parseDotEnvMap = (text) => {
  const values = new Map();
  const { entries } = parseDotEnvEntries(text);
  entries.forEach((entry) => {
    if (entry.kind === "kv" && entry.key) values.set(entry.key, entry.value);
  });
  return values;
};

const redactDotEnvLine = (line) => {
  const match = String(line || "").match(/^(\s*(?:export\s+)?)([A-Za-z_][A-Za-z0-9_]*)\s*=(.*)$/);
  if (!match) return String(line || "");
  const key = match[2];
  const rawVal = match[3] || "";
  if (isSensitiveEnvName(key) && rawVal.trim() !== "") {
    return `${match[1] || ""}${key}=***`;
  }
  return String(line || "");
};

const analyzeComposeVariablesLocal = (compose, envText) => {
  if (!String(compose || "").trim()) return [];
  const values = parseDotEnvMap(envText);
  const text = String(compose || "")
    .replace(/\r\n/g, "\n")
    .split("\n")
    .map((line) => (line.trim().startsWith("#") ? "" : line))
    .join("\n");
  const pattern = /\$\{([A-Za-z_][A-Za-z0-9_]*)(?:(:\-|\-|:\?|\?)([^}]*))?\}/g;
  const rank = { missing_required: 4, missing_optional: 3, defaulted: 2, defined: 1 };
  const byName = new Map();
  for (const match of text.matchAll(pattern)) {
    const idx = match.index || 0;
    let dollars = 0;
    for (let cursor = idx - 1; cursor >= 0 && text[cursor] === "$"; cursor -= 1) dollars += 1;
    if (dollars % 2 === 1) continue;
    const name = match[1];
    const op = match[2] || "";
    const arg = match[3] || "";
    const found = values.has(name);
    const val = found ? values.get(name) : "";
    const candidate = {
      name,
      status: "defined",
      default: "",
      message: "",
      sensitive: isSensitiveEnvName(name),
    };
    if (op === ":?") {
      candidate.message = arg.trim();
      candidate.status = found && val !== "" ? "defined" : "missing_required";
    } else if (op === "?") {
      candidate.message = arg.trim();
      candidate.status = found ? "defined" : "missing_required";
    } else if (op === ":-") {
      candidate.default = arg;
      candidate.status = found && val !== "" ? "defined" : "defaulted";
    } else if (op === "-") {
      candidate.default = arg;
      candidate.status = found ? "defined" : "defaulted";
    } else {
      candidate.status = found ? "defined" : "missing_optional";
    }
    const existing = byName.get(name);
    if (!existing) {
      byName.set(name, candidate);
    } else {
      if ((rank[candidate.status] || 0) > (rank[existing.status] || 0)) existing.status = candidate.status;
      if (!existing.default && candidate.default) existing.default = candidate.default;
      if (!existing.message && candidate.message) existing.message = candidate.message;
    }
  }
  return Array.from(byName.values()).sort((a, b) => a.name.localeCompare(b.name));
};

const computeLineDiff = (beforeText, afterText) => {
  const split = (value) => {
    const norm = String(value || "").replace(/\r\n/g, "\n");
    if (!norm) return [];
    const lines = norm.split("\n");
    if (lines.length && lines[lines.length - 1] === "") lines.pop();
    return lines;
  };
  const a = split(beforeText);
  const b = split(afterText);
  if (a.length === b.length && a.every((line, idx) => line === b[idx])) return [];
  const MAX_LCS_LINES = 600;
  if (a.length > MAX_LCS_LINES || b.length > MAX_LCS_LINES) {
    const out = [];
    a.forEach((text) => out.push({ kind: "del", text }));
    b.forEach((text) => out.push({ kind: "add", text }));
    return out;
  }
  const n = a.length;
  const m = b.length;
  const dp = Array.from({ length: n + 1 }, () => new Uint16Array(m + 1));
  for (let i = n - 1; i >= 0; i -= 1) {
    for (let j = m - 1; j >= 0; j -= 1) {
      dp[i][j] = a[i] === b[j] ? dp[i + 1][j + 1] + 1 : Math.max(dp[i + 1][j], dp[i][j + 1]);
    }
  }
  const full = [];
  let i = 0;
  let j = 0;
  while (i < n && j < m) {
    if (a[i] === b[j]) {
      full.push({ kind: "ctx", text: a[i] });
      i += 1;
      j += 1;
    } else if (dp[i + 1][j] >= dp[i][j + 1]) {
      full.push({ kind: "del", text: a[i] });
      i += 1;
    } else {
      full.push({ kind: "add", text: b[j] });
      j += 1;
    }
  }
  while (i < n) { full.push({ kind: "del", text: a[i] }); i += 1; }
  while (j < m) { full.push({ kind: "add", text: b[j] }); j += 1; }
  // Collapse unchanged stretches to keep context readable.
  const keep = new Uint8Array(full.length);
  const CTX = 2;
  for (let k = 0; k < full.length; k += 1) {
    if (full[k].kind !== "ctx") {
      for (let c = Math.max(0, k - CTX); c <= Math.min(full.length - 1, k + CTX); c += 1) keep[c] = 1;
    }
  }
  const compact = [];
  let skipped = false;
  for (let k = 0; k < full.length; k += 1) {
    if (keep[k]) {
      if (skipped) { compact.push({ kind: "ctx", text: "···" }); skipped = false; }
      compact.push(full[k]);
    } else {
      skipped = true;
    }
  }
  return compact;
};

const requiresRiskConfirm = (preview) => {
  const items = Array.isArray(preview && preview.items) ? preview.items : [];
  return items.some((item) => item.kind === "privileged" || item.kind === "host-mount" || item.kind === "capability");
};

const RISK_META = {
  privileged: {
    title: "特权模式（privileged）",
    severity: "danger",
    badge: "高风险",
    desc: "容器将获得近似宿主机 root 的设备与内核权限，请仅对可信镜像启用。",
  },
  "host-mount": {
    title: "宿主机路径挂载（host-mount）",
    severity: "danger",
    badge: "宿主机访问",
    desc: "容器可直接读写所挂载的宿主机路径或套接字，请确认路径范围安全可控。",
  },
  capability: {
    title: "额外内核能力（cap_add）",
    severity: "warning",
    badge: "权限扩展",
    desc: "容器将获得额外的 Linux 内核能力，扩大系统调用权限范围。",
  },
  network: {
    title: "宿主机网络配置",
    severity: "warning",
    badge: "网络范围",
    desc: "容器将使用宿主机网络或共享网络命名空间。",
  },
  volume: {
    title: "数据卷挂载",
    severity: "warning",
    badge: "存储",
    desc: "请确认相关挂载卷符合预期。",
  },
  rule: {
    title: "额外安全规则",
    severity: "warning",
    badge: "规则",
    desc: "请核对以下配置项。",
  },
};

const riskConfirmBody = (preview) => {
  const items = Array.isArray(preview && preview.items) ? preview.items : [];
  if (!items.length) return "该配置包含高风险项。";
  return items.map((item) => `${(RISK_META[item.kind] && RISK_META[item.kind].title) || item.kind}${item.target ? `：${item.target}` : ""}`).join("\n");
};

const renderRiskConfirmGroups = (preview) => {
  if (!riskConfirmGroups) return;
  riskConfirmGroups.replaceChildren();
  const items = Array.isArray(preview && preview.items) ? preview.items : [];
  const grouped = new Map();
  items.forEach((item) => {
    const kind = String(item.kind || "other");
    if (!grouped.has(kind)) grouped.set(kind, []);
    grouped.get(kind).push(item.target || kind);
  });
  const order = ["privileged", "host-mount", "capability", ...Array.from(grouped.keys()).filter((k) => !["privileged", "host-mount", "capability"].includes(k))];
  order.forEach((kind) => {
    const targets = grouped.get(kind);
    if (!targets || !targets.length) return;
    const meta = RISK_META[kind] || { title: kind, severity: "warning", badge: "需确认", desc: "请核对以下高风险配置目标。" };
    const card = document.createElement("section");
    card.className = "risk-group";
    card.dataset.kind = kind;
    card.dataset.severity = meta.severity;
    const head = document.createElement("div");
    head.className = "risk-group__head";
    const title = document.createElement("strong");
    title.textContent = meta.title;
    const badge = document.createElement("span");
    badge.className = `ui-badge ui-badge--plain ${meta.severity === "danger" ? "ui-badge--danger" : "ui-badge--warning"}`;
    badge.textContent = `${meta.badge} · ${targets.length}`;
    head.append(title, badge);
    const desc = document.createElement("p");
    desc.className = "risk-group__desc";
    desc.textContent = meta.desc;
    const list = document.createElement("ul");
    list.className = "risk-group__targets";
    targets.forEach((targetText) => {
      const li = document.createElement("li");
      li.textContent = targetText;
      list.append(li);
    });
    card.append(head, desc, list);
    riskConfirmGroups.append(card);
  });
};

const confirmComposeRisk = async (preview, target) => {
  if (!requiresRiskConfirm(preview)) return true;
  const agent = agentsCache.find((agent) => agent.id === target.agent_id);
  const contextText = `节点 ${agentDisplayName(agent) || target.agent_id} · 应用 ${target.id}`;
  if (!riskConfirmDialog || typeof riskConfirmDialog.showModal !== "function") {
    const ok = await askConfirm({
      title: "确认高风险配置",
      body: `${contextText}\n${riskConfirmBody(preview)}`,
      confirm: "继续",
      cancel: "取消",
      danger: true,
    });
    if (!ok) showStatus("已取消，应用未更改。", false);
    return ok;
  }
  if (riskConfirmDialog.open) return false;
  if (dialogClosures.has(riskConfirmDialog)) await dialogClosures.get(riskConfirmDialog);
  if (riskConfirmContext) riskConfirmContext.textContent = contextText;
  renderRiskConfirmGroups(preview);
  const ok = await new Promise((resolve) => {
    const previous = statusNode?.textContent || "";
    const previousState = statusNode?.dataset.state;
    showStatus("等待确认高风险配置。", false, "confirming");
    const onClose = () => {
      showStatus(previous, previousState === "failed", previousState);
      resolve(riskConfirmDialog.returnValue === "ok");
    };
    riskConfirmDialog.addEventListener("close", onClose, { once: true });
    openDialog(riskConfirmDialog, riskConfirmCancel);
  });
  if (!ok) showStatus("已取消，应用未更改。", false);
  return ok;
};

if (riskConfirmClose) {
  riskConfirmClose.addEventListener("click", () => {
    if (riskConfirmDialog?.open) {
      riskConfirmDialog.returnValue = "cancel";
      riskConfirmDialog.close();
    }
  });
}

const buildDiffSectionNode = (filename, lines, options = {}) => {
  const block = document.createElement("section");
  block.className = "compose-diff-block";
  const head = document.createElement("div");
  head.className = "compose-diff-block__head";
  const title = document.createElement("strong");
  title.textContent = filename;
  head.append(title);
  if (options.note) {
    const noteBadge = document.createElement("span");
    noteBadge.className = "ui-badge ui-badge--plain";
    noteBadge.textContent = options.badge || "无变更";
    head.append(noteBadge);
    block.append(head);
    const note = document.createElement("p");
    note.className = "compose-diff-note";
    note.textContent = options.note;
    block.append(note);
    return block;
  }
  const addCount = lines.filter((line) => line.kind === "add").length;
  const delCount = lines.filter((line) => line.kind === "del").length;
  const stats = document.createElement("span");
  stats.className = "compose-diff-stats";
  const addSpan = document.createElement("span");
  addSpan.className = "compose-diff-stat--add";
  addSpan.textContent = `+${addCount}`;
  const delSpan = document.createElement("span");
  delSpan.className = "compose-diff-stat--del";
  delSpan.textContent = `-${delCount}`;
  stats.append(addSpan, delSpan);
  head.append(stats);
  block.append(head);
  const pre = document.createElement("pre");
  pre.className = "compose-diff-lines";
  lines.forEach((entry) => {
    const row = document.createElement("span");
    row.className = "compose-diff-line";
    row.dataset.kind = entry.kind;
    const prefix = entry.kind === "add" ? "+ " : entry.kind === "del" ? "- " : "  ";
    const displayText = options.redactEnv ? redactDotEnvLine(entry.text) : entry.text;
    row.textContent = `${prefix}${displayText}`;
    pre.append(row);
  });
  block.append(pre);
  return block;
};

const confirmComposeDiff = async (currentApp, nextApp) => {
  if (!composeDiffDialog || typeof composeDiffDialog.showModal !== "function" || !currentApp) return true;
  if (composeDiffDialog.open) return false;
  if (dialogClosures.has(composeDiffDialog)) await dialogClosures.get(composeDiffDialog);
  const agent = agentsCache.find((item) => item.id === nextApp.agent_id);
  if (composeDiffContext) {
    composeDiffContext.textContent = `节点 ${agentDisplayName(agent) || nextApp.agent_id} · 应用 ${nextApp.id}`;
  }
  if (composeDiffContent) {
    composeDiffContent.replaceChildren();
    const yamlDiff = computeLineDiff(currentApp.compose || "", nextApp.compose || "");
    if (yamlDiff.length) {
      composeDiffContent.append(buildDiffSectionNode("compose.yaml", yamlDiff));
    } else {
      composeDiffContent.append(buildDiffSectionNode("compose.yaml", [], { note: "compose.yaml 内容无变更。", badge: "无变更" }));
    }
    const oldEnv = currentApp.env || "";
    const newEnv = nextApp.env || "";
    if (!newEnv && oldEnv) {
      composeDiffContent.append(buildDiffSectionNode(".env", [], { note: "留空 .env 将复用节点上的已有文件。", badge: "复用已有" }));
    } else {
      const envDiff = computeLineDiff(oldEnv, newEnv);
      if (envDiff.length) {
        composeDiffContent.append(buildDiffSectionNode(".env", envDiff, { redactEnv: true }));
      } else {
        composeDiffContent.append(buildDiffSectionNode(".env", [], { note: ".env 内容无变更。", badge: "无变更" }));
      }
    }
    if ((currentApp.auto_update === true) !== (nextApp.auto_update === true)) {
      composeDiffContent.append(buildDiffSectionNode("自动更新策略", [], {
        note: `自动更新：${currentApp.auto_update === true ? "已开启" : "已关闭"} → ${nextApp.auto_update === true ? "已开启" : "已关闭"}`,
        badge: "策略变更",
      }));
    }
  }
  return new Promise((resolve) => {
    const previous = statusNode?.textContent || "";
    const previousState = statusNode?.dataset.state;
    showStatus("等待确认配置变更。", false, "confirming");
    const onClose = () => {
      showStatus(previous, previousState === "failed", previousState);
      resolve(composeDiffDialog.returnValue === "ok");
    };
    composeDiffDialog.addEventListener("close", onClose, { once: true });
    openDialog(composeDiffDialog, composeDiffCancel);
  });
};

if (composeDiffClose) {
  composeDiffClose.addEventListener("click", () => {
    if (composeDiffDialog?.open) {
      composeDiffDialog.returnValue = "cancel";
      composeDiffDialog.close();
    }
  });
}

const deployComposePayload = async (payload) => {
  const previewed = await sendPluginJSON("api/apps/preview", {
    id: payload.id,
    agent_id: payload.agent_id,
    compose: payload.compose,
    env: payload.env || "",
  });
  if (!(await confirmComposeRisk(previewed.preview, payload))) return null;
  const next = { ...payload };
  if (previewed.preview && previewed.preview.digest) next.confirm = previewed.preview.digest;
  return sendPluginJSON("api/apps", next);
};

const setBusy = (next, statusMessage) => {
  if (next && !busy) {
    busyFocusTarget = document.activeElement;
    // A mutation owns the target from preview through confirmation and completion.
    // Reads started before it may not restore pages or replace draft/status state.
    readVersion += 1;
    workspaceSeq += 1;
    detailRequest += 1;
  }
  busy = next;
  if (next && statusMessage !== false) showStatus(statusMessage || "正在执行操作…", false, "running");
  const roots = [workspaceNode, contextNode, backupCenterView, createPanel, document.querySelector(".page-head")].filter(Boolean);
  roots.forEach((root) => {
    root.querySelectorAll("button, input, textarea, select").forEach((node) => {
      if (node === copyScript || node === copyDaemon) return;
      if (next) {
        if (!node.hasAttribute("data-before-busy")) node.dataset.beforeBusy = String(node.disabled);
        node.disabled = true;
      } else if (node.hasAttribute("data-before-busy")) {
        node.disabled = node.dataset.beforeBusy === "true";
        delete node.dataset.beforeBusy;
      }
    });
  });
  agentPicker.setDisabled(next);
  if (!next) syncSelectionActions();
  if (!next && !document.querySelector("dialog[open]")) {
    const target = busyFocusTarget;
    if (target?.isConnected && !target.disabled && target.getClientRects().length) target.focus();
    else document.querySelector("#workspace-refresh")?.focus();
    busyFocusTarget = null;
  }
};

const parseAgentTime = (value) => {
  if (value == null || value === "") return 0;
  if (typeof value === "number" && Number.isFinite(value)) return value < 1e12 ? value * 1000 : value;
  const parsed = Date.parse(value);
  return Number.isFinite(parsed) ? parsed : 0;
};

const timeAgo = (value) => {
  const ts = parseAgentTime(value);
  if (!ts) return "";
  const delta = Date.now() - ts;
  if (delta < 60 * 1000) return "刚刚";
  if (delta < 60 * 60 * 1000) return `${Math.floor(delta / 60000)} 分钟前`;
  if (delta < 24 * 60 * 60 * 1000) return `${Math.floor(delta / 3600000)} 小时前`;
  return `${Math.floor(delta / 86400000)} 天前`;
};

const getAgentStatus = (agent) => {
  if (!agent) return "offline";
  if (agent.status === "offline" || agent.online === false) return "offline";
  if (agent.status === "failed") return "failed";
  if (agent.status === "pending") return "pending";
  if (agent.online === true || agent.status === "online") return "online";
  return "offline";
};

const isAgentOnline = (agent) => getAgentStatus(agent) === "online";

const agentDisplayName = (agent) => {
  if (!agent) return "";
  return agent.name && agent.name !== agent.id ? agent.name : (agent.name || agent.id || "");
};

const agentSearchText = (agent) => [
  agent && agent.name,
  agent && agent.id,
  agent && agent.ddns_domain,
  agent && agent.last_seen_ip,
  agent && agent.agent_url,
].filter(Boolean).join(" ").toLowerCase();

const agentLabel = (agent) => {
  const label = agent.name && agent.name !== agent.id ? `${agent.name} · ${agent.id}` : (agent.name || agent.id);
  return isAgentOnline(agent) ? label : `${label}（离线）`;
};

const cachedEngine = (agentID) => {
  const cached = engineCache.get(agentID);
  if (!cached) return null;
  if (Date.now() - cached.at > ENGINE_CACHE_MS) return null;
  return cached;
};

const rememberEngine = (agentID, engine) => {
  if (!agentID) return null;
  const entry = {
    ready: engine?.ready === true,
    state: engine?.state || "detection-failed",
    online: engine?.online === true,
    version: engine?.version || "",
    at: Date.now(),
  };
  engineCache.set(agentID, entry);
  return entry;
};

const probeEngine = async (agentID) => {
  if (!agentID) return null;
  const cached = engineCache.get(agentID);
  if (cached && Date.now() - cached.at < ENGINE_CACHE_MS) return cached;
  try {
    const payload = await panelJSON(`api/engine?agent_id=${encodeURIComponent(agentID)}`);
    return rememberEngine(agentID, payload.engine || null);
  } catch (_error) {
    return cached || rememberEngine(agentID, {
      ready: false,
      state: "detection-failed",
      online: isAgentOnline(agentByID(agentID)),
    });
  }
};

const probeEngines = async (agentIDs, onDone) => {
  const pending = agentIDs.filter((id) => {
    if (!id) return false;
    const cached = engineCache.get(id);
    return !cached || Date.now() - cached.at >= ENGINE_CACHE_MS;
  });
  if (!pending.length) return;
  let index = 0;
  const workers = Array.from({ length: Math.min(ENGINE_PROBE_CONCURRENCY, pending.length) }, async () => {
    while (index < pending.length) {
      const id = pending[index];
      index += 1;
      await probeEngine(id);
    }
  });
  await Promise.all(workers);
  if (typeof onDone === "function") onDone();
};

const engineMark = (state) => {
  const node = document.createElement("span");
  node.className = "agent-search-select__engine";
  node.dataset.ready = state.ready ? "true" : "false";
  node.textContent = state.state === "detection-failed" ? "检测失败" : state.ready ? "引擎就绪" : "引擎未就绪";
  return node;
};

const mountAgentSearchSelect = (root, hiddenInput, placeholder) => {
  const picker = {
    root,
    hiddenInput,
    placeholder,
    open: false,
    disabled: false,
    statusFilter: "",
    sortBy: "last_seen",
    search: "",
    selected: "",
    onChange: null,
    close() {},
    setValue() {},
    setDisabled() {},
    refresh() {},
  };
  if (!root || !hiddenInput) return picker;

  const trigger = document.createElement("button");
  trigger.type = "button";
  trigger.className = "agent-search-select__trigger";
  trigger.setAttribute("aria-haspopup", "listbox");
  trigger.setAttribute("aria-expanded", "false");
  const statusDot = document.createElement("span");
  statusDot.className = "agent-search-select__status";
  statusDot.hidden = true;
  const label = document.createElement("span");
  label.className = "agent-search-select__label";
  const triggerEngine = document.createElement("span");
  triggerEngine.className = "agent-search-select__engine";
  triggerEngine.hidden = true;
  const chevron = document.createElement("span");
  chevron.className = "agent-search-select__chevron";
  chevron.innerHTML = '<svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" aria-hidden="true"><polyline points="6 9 12 15 18 9"/></svg>';
  trigger.append(statusDot, label, triggerEngine, chevron);

  const dropdown = document.createElement("div");
  dropdown.className = "agent-search-select__dropdown";
  dropdown.hidden = true;
  dropdown.setAttribute("role", "listbox");

  const searchWrap = document.createElement("div");
  searchWrap.className = "agent-search-select__search";
  const searchShell = document.createElement("div");
  searchShell.className = "agent-search-select__search-shell";
  const searchInput = document.createElement("input");
  searchInput.type = "search";
  searchInput.className = "agent-search-select__search-input";
  searchInput.placeholder = "搜索节点...";
  searchInput.setAttribute("aria-label", "搜索节点");
  searchInput.autocomplete = "off";
  searchShell.append(searchInput);
  searchWrap.append(searchShell);

  const filters = document.createElement("div");
  filters.className = "agent-search-select__filters";
  const filterButtons = [
    { value: "", text: "全部" },
    { value: "online", text: "在线" },
    { value: "offline", text: "离线" },
  ].map((opt) => {
    const button = document.createElement("button");
    button.type = "button";
    button.className = "agent-search-select__chip";
    button.textContent = opt.text;
    button.dataset.status = opt.value;
    button.addEventListener("click", () => {
      picker.statusFilter = opt.value;
      renderList();
    });
    filters.append(button);
    return button;
  });

  const list = document.createElement("div");
  list.className = "agent-search-select__list";

  const sortBar = document.createElement("div");
  sortBar.className = "agent-search-select__sort";
  sortBar.append(document.createTextNode("排序:"));
  const sortButtons = [
    { value: "last_seen", text: "最近活跃" },
    { value: "name", text: "名称" },
  ].map((opt) => {
    const button = document.createElement("button");
    button.type = "button";
    button.className = "agent-search-select__chip";
    button.textContent = opt.text;
    button.dataset.sort = opt.value;
    button.addEventListener("click", () => {
      picker.sortBy = opt.value;
      renderList();
    });
    sortBar.append(button);
    return button;
  });

  dropdown.append(searchWrap, filters, list, sortBar);
  root.replaceChildren(trigger, dropdown);

  const currentAgent = () => agentsCache.find((agent) => agent && agent.id === picker.selected) || null;

  const syncTrigger = () => {
    hiddenInput.value = picker.selected;
    if (picker.selected === ALL_NODES_ID) {
      const onlineCount = agentsCache.filter(isAgentOnline).length;
      label.textContent = "全部节点";
      label.dataset.empty = "false";
      statusDot.hidden = false;
      statusDot.className = `agent-search-select__status agent-search-select__status--${onlineCount > 0 ? "online" : "offline"}`;
      trigger.title = `全部节点（${onlineCount}/${agentsCache.length} 在线）`;
      triggerEngine.hidden = !agentsCache.length;
      triggerEngine.dataset.ready = onlineCount > 0 ? "true" : "false";
      triggerEngine.textContent = `${onlineCount}/${agentsCache.length} 在线`;
      return;
    }
    const agent = currentAgent();
    const engine = picker.selected ? cachedEngine(picker.selected) : null;
    if (agent) {
      label.textContent = agentDisplayName(agent);
      label.dataset.empty = "false";
      statusDot.hidden = false;
      statusDot.className = `agent-search-select__status agent-search-select__status--${getAgentStatus(agent)}`;
      trigger.title = agentLabel(agent);
    } else if (picker.selected) {
      label.textContent = picker.selected;
      label.dataset.empty = "false";
      statusDot.hidden = true;
      trigger.title = picker.selected;
    } else {
      label.textContent = placeholder;
      label.dataset.empty = "true";
      statusDot.hidden = true;
      trigger.title = placeholder;
    }
    if (engine) {
      triggerEngine.hidden = false;
      triggerEngine.dataset.ready = engine.ready ? "true" : "false";
      triggerEngine.textContent = engine.state === "detection-failed" ? "检测失败" : engine.ready ? "引擎就绪" : "引擎未就绪";
    } else {
      triggerEngine.hidden = true;
    }
  };

  const filteredAgents = () => {
    const query = picker.search.trim().toLowerCase();
    let result = agentsCache.slice();
    if (picker.statusFilter) {
      result = result.filter((agent) => getAgentStatus(agent) === picker.statusFilter);
    }
    if (query) {
      result = result.filter((agent) => agentSearchText(agent).includes(query));
    }
    result.sort((left, right) => {
      if (picker.sortBy === "name") {
        return String(agentDisplayName(left)).localeCompare(String(agentDisplayName(right)), "zh");
      }
      return parseAgentTime(right.last_seen_at) - parseAgentTime(left.last_seen_at);
    });
    return result;
  };

  const emitChange = (value) => {
    picker.setValue(value);
    picker.close();
    if (typeof picker.onChange === "function") picker.onChange(value);
  };

  const renderList = () => {
    filterButtons.forEach((button) => {
      button.setAttribute("aria-pressed", button.dataset.status === picker.statusFilter ? "true" : "false");
    });
    sortButtons.forEach((button) => {
      button.setAttribute("aria-pressed", button.dataset.sort === picker.sortBy ? "true" : "false");
    });
    const items = filteredAgents();
    list.replaceChildren();
    if (!picker.search.trim() && !picker.statusFilter && agentsCache.length >= 2) {
      const allOption = document.createElement("button");
      allOption.type = "button";
      allOption.className = "agent-search-select__option";
      allOption.dataset.agentId = ALL_NODES_ID;
      allOption.setAttribute("role", "option");
      allOption.setAttribute("aria-selected", picker.selected === ALL_NODES_ID ? "true" : "false");
      const onlineCount = agentsCache.filter(isAgentOnline).length;
      const dot = document.createElement("span");
      dot.className = `agent-search-select__status agent-search-select__status--${onlineCount > 0 ? "online" : "offline"}`;
      const name = document.createElement("span");
      name.className = "agent-search-select__option-name";
      name.textContent = "全部节点";
      const meta = document.createElement("span");
      meta.className = "agent-search-select__option-meta";
      meta.textContent = `${onlineCount}/${agentsCache.length} 在线`;
      allOption.append(dot, name, meta);
      allOption.addEventListener("click", () => emitChange(ALL_NODES_ID));
      list.append(allOption);
    }
    if (!picker.search.trim() && !picker.statusFilter && agentsCache.length) {
      const clear = document.createElement("button");
      clear.type = "button";
      clear.className = "agent-search-select__option";
      clear.setAttribute("role", "option");
      clear.setAttribute("aria-selected", picker.selected ? "false" : "true");
      const name = document.createElement("span");
      name.className = "agent-search-select__option-name";
      name.dataset.empty = "true";
      name.textContent = placeholder;
      clear.append(name);
      clear.addEventListener("click", () => emitChange(""));
      list.append(clear);
    }
    if (!items.length) {
      const empty = document.createElement("div");
      empty.className = "agent-search-select__empty";
      empty.textContent = agentsCache.length ? "没有匹配的节点" : "请先在插件详情页部署执行面";
      list.append(empty);
      return;
    }
    items.forEach((agent) => {
      const option = document.createElement("button");
      option.type = "button";
      option.className = "agent-search-select__option";
      option.dataset.agentId = agent.id;
      option.setAttribute("role", "option");
      option.setAttribute("aria-selected", agent.id === picker.selected ? "true" : "false");
      const dot = document.createElement("span");
      dot.className = `agent-search-select__status agent-search-select__status--${getAgentStatus(agent)}`;
      const name = document.createElement("span");
      name.className = "agent-search-select__option-name";
      name.textContent = agentDisplayName(agent);
      name.title = agentDisplayName(agent);
      const meta = document.createElement("span");
      meta.className = "agent-search-select__option-meta";
      meta.textContent = timeAgo(agent.last_seen_at) || (isAgentOnline(agent) ? "在线" : "离线");
      option.append(dot, name, meta);
      const engine = cachedEngine(agent.id);
      if (engine) option.append(engineMark(engine));
      option.addEventListener("click", () => emitChange(agent.id));
      list.append(option);
    });
  };

  picker.close = () => {
    picker.open = false;
    picker.search = "";
    picker.statusFilter = "";
    picker.sortBy = "last_seen";
    searchInput.value = "";
    dropdown.hidden = true;
    trigger.setAttribute("aria-expanded", "false");
  };

  picker.setValue = (value) => {
    picker.selected = String(value || "");
    syncTrigger();
  };

  picker.setDisabled = (next) => {
    picker.disabled = Boolean(next);
    trigger.disabled = picker.disabled;
    searchInput.disabled = picker.disabled;
  };

  picker.refresh = (selected) => {
    if (selected !== undefined) picker.selected = String(selected || "");
    syncTrigger();
    if (picker.open) refreshEngineMarks();
  };

  // Probe completion must not replace an option between pointer down and click.
  const refreshEngineMarks = () => {
    list.querySelectorAll("[data-agent-id]").forEach((option) => {
      option.setAttribute("aria-selected", option.dataset.agentId === picker.selected ? "true" : "false");
      if (option.dataset.agentId === ALL_NODES_ID) return;
      const engine = cachedEngine(option.dataset.agentId);
      if (!engine) return;
      const previous = option.querySelector(".agent-search-select__engine");
      if (previous) previous.replaceWith(engineMark(engine));
      else option.append(engineMark(engine));
    });
  };

  trigger.addEventListener("click", () => {
    if (picker.disabled) return;
    if (picker.open) {
      picker.close();
      return;
    }
    picker.open = true;
    dropdown.hidden = false;
    trigger.setAttribute("aria-expanded", "true");
    renderList();
    searchInput.focus();
    probeEngines(filteredAgents().slice(0, 12).map((agent) => agent.id), () => {
      if (picker.open) refreshEngineMarks();
      syncTrigger();
    });
  });

  searchInput.addEventListener("input", () => {
    picker.search = searchInput.value;
    renderList();
  });

  searchInput.addEventListener("keydown", (event) => {
    if (event.key === "Escape") {
      event.preventDefault();
      picker.close();
      trigger.focus();
    }
  });

  document.addEventListener("mousedown", (event) => {
    if (!picker.open) return;
    if (root.contains(event.target)) return;
    picker.close();
  });

  syncTrigger();
  return picker;
};

const agentPicker = mountAgentSearchSelect(agentPickerRoot, agentSelect, "选择节点");

const isFleetMode = () => selectedAgentID === ALL_NODES_ID;
const agentByID = (id) => agentsCache.find((agent) => agent && agent.id === id) || null;
const selectedAgent = () => (isFleetMode() ? null : agentByID(selectedAgentID));
const effectiveAgentIDFor = (app) => (app && app.agent_id) || (isFleetMode() ? "" : selectedAgentID);
const effectiveAgentFor = (app) => agentByID(effectiveAgentIDFor(app)) || selectedAgent();
const isAppNodeOnline = (app) => {
  const id = effectiveAgentIDFor(app);
  const agent = agentByID(id);
  if (agent) return isAgentOnline(agent);
  return !isFleetMode() && agentOnline;
};
const isAppNodeReady = (app) => {
  if (!isAppNodeOnline(app)) return false;
  const id = effectiveAgentIDFor(app);
  const engine = cachedEngine(id);
  if (engine) return engine.ready === true;
  return !isFleetMode() && engineReady;
};
const readyAgents = () => agentsCache.filter((agent) => {
  if (!isAgentOnline(agent)) return false;
  const engine = cachedEngine(agent.id);
  return engine ? engine.ready === true : (!isFleetMode() && agent.id === selectedAgentID && engineReady);
});
const populateReadyAgentSelect = (select, preferredID = "") => {
  if (!select) return "";
  select.replaceChildren();
  const ready = [];
  const other = [];
  agentsCache.forEach((agent) => {
    const online = isAgentOnline(agent);
    const engine = cachedEngine(agent.id);
    const readyFlag = online && (engine ? engine.ready === true : (!isFleetMode() && agent.id === selectedAgentID && engineReady));
    if (readyFlag) ready.push(agent);
    else other.push({ agent, online, engine });
  });
  ready.forEach((agent) => {
    const opt = document.createElement("option");
    opt.value = agent.id;
    opt.textContent = agentDisplayName(agent);
    select.append(opt);
  });
  other.forEach(({ agent, online, engine }) => {
    const opt = document.createElement("option");
    opt.value = agent.id;
    opt.disabled = true;
    const reason = !online ? "离线" : (engine?.state === "detection-failed" ? "检测失败" : "引擎未就绪");
    opt.textContent = `${agentDisplayName(agent)}（${reason}）`;
    select.append(opt);
  });
  if (preferredID && ready.some((agent) => agent.id === preferredID)) {
    select.value = preferredID;
  } else if (ready.length) {
    select.value = ready[0].id;
  } else {
    select.value = "";
  }
  return select.value;
};

const appRuntimeUnavailable = (app) => Boolean(app && app.runtime_probe === "unavailable");

const runtimeStateMeta = (state, health, exitCode) => {
  const s = String(state || "").trim().toLowerCase();
  const h = String(health || "").trim().toLowerCase();
  if (!s && !h) return null;
  if (s === "unhealthy" || (s === "running" && h === "unhealthy")) {
    return { label: "不健康", tone: "danger", state: "unhealthy" };
  }
  switch (s) {
    case "running":
      return { label: "运行中", tone: "success", state: "running" };
    case "starting":
      return { label: "启动中", tone: "warning", state: "starting" };
    case "restarting":
      return { label: "重启中", tone: "warning", state: "restarting" };
    case "exited":
      return { label: exitCode ? `异常退出(${exitCode})` : "已退出", tone: exitCode ? "danger" : "muted", state: "exited" };
    case "dead":
      return { label: "已故障", tone: "danger", state: "dead" };
    case "paused":
      return { label: "已暂停", tone: "warning", state: "paused" };
    case "created":
      return { label: "已创建", tone: "muted", state: "created" };
    case "missing":
      return { label: "未创建", tone: "muted", state: "missing" };
    default:
      return { label: s, tone: "muted", state: s };
  }
};

const serviceHealthMeta = (health) => {
  const h = String(health || "").trim().toLowerCase();
  switch (h) {
    case "healthy":
      return { label: "健康", tone: "success", health: "healthy" };
    case "unhealthy":
      return { label: "健康检查异常", tone: "danger", health: "unhealthy" };
    case "starting":
      return { label: "健康检查中", tone: "warning", health: "starting" };
    default:
      return null;
  }
};

const escapeHtml = (value) => String(value)
  .replace(/&/g, "&amp;")
  .replace(/</g, "&lt;")
  .replace(/>/g, "&gt;")
  .replace(/"/g, "&quot;");

const SVG_NAMESPACE = "http://www.w3.org/2000/svg";
const iconNode = (name, className = "ui-icon") => {
  const svg = document.createElementNS(SVG_NAMESPACE, "svg");
  svg.setAttribute("class", className);
  svg.setAttribute("aria-hidden", "true");
  svg.setAttribute("focusable", "false");
  const use = document.createElementNS(SVG_NAMESPACE, "use");
  use.setAttribute("href", `#i-${name}`);
  svg.append(use);
  return svg;
};

const tok = (name, text) => `<span class="tok-${name}">${escapeHtml(text)}</span>`;
const tokHtml = (name, html) => `<span class="tok-${name}">${html}</span>`;

const splitInlineComment = (text) => {
  let inSingle = false;
  let inDouble = false;
  for (let i = 0; i < text.length; i += 1) {
    const ch = text[i];
    if (ch === "'" && !inDouble) inSingle = !inSingle;
    else if (ch === '"' && !inSingle) inDouble = !inDouble;
    else if (ch === "#" && !inSingle && !inDouble && (i === 0 || /\s/.test(text[i - 1]))) {
      return [text.slice(0, i), text.slice(i)];
    }
  }
  return [text, ""];
};

const highlightInterp = (text) => {
  const parts = String(text).split(/(\$\{[^}]*\})/g);
  if (parts.length === 1) return escapeHtml(text);
  return parts.map((part, index) => (index % 2 ? tok("interp", part) : escapeHtml(part))).join("");
};

const highlightScalar = (value) => {
  const trimmed = value.trimStart();
  const lead = value.slice(0, value.length - trimmed.length);
  if (!trimmed) return escapeHtml(value);
  const prefix = escapeHtml(lead);
  if (trimmed.startsWith('"') || trimmed.startsWith("'")) {
    const quote = trimmed[0];
    let end = 1;
    while (end < trimmed.length) {
      if (quote === '"' && trimmed[end] === "\\") {
        end += 2;
        continue;
      }
      if (trimmed[end] === quote) {
        end += 1;
        break;
      }
      end += 1;
    }
    return prefix + tok("string", trimmed.slice(0, end)) + highlightInterp(trimmed.slice(end));
  }
  const keyword = trimmed.match(/^(true|false|null|yes|no|True|False|Null|YES|NO)\b/);
  if (keyword) return prefix + tok("keyword", keyword[0]) + highlightInterp(trimmed.slice(keyword[0].length));
  const number = trimmed.match(/^-?\d+(?:\.\d+)?\b/);
  if (number) return prefix + tok("number", number[0]) + highlightInterp(trimmed.slice(number[0].length));
  return prefix + tokHtml("string", highlightInterp(trimmed));
};

const highlightYamlLine = (line) => {
  if (!line) return "";
  const commentLine = line.match(/^(\s*)(#.*)$/);
  if (commentLine) return escapeHtml(commentLine[1]) + tok("comment", commentLine[2]);
  if (/^\s*(---|\.\.\.)\s*$/.test(line)) return tok("punct", line);
  const indent = line.match(/^\s*/)[0];
  let rest = line.slice(indent.length);
  let html = escapeHtml(indent);
  if (rest.startsWith("- ")) {
    html += tok("punct", "- ");
    rest = rest.slice(2);
  } else if (rest === "-") {
    return html + tok("punct", "-");
  }
  const keyed = rest.match(/^((?:"[^"]*"|'[^']*'|[A-Za-z0-9_./-]+))(:)(\s*)(.*)$/);
  if (keyed) {
    html += tok("key", keyed[1]) + tok("punct", keyed[2]) + escapeHtml(keyed[3]);
    const [value, comment] = splitInlineComment(keyed[4]);
    html += highlightScalar(value);
    if (comment) html += tok("comment", comment);
    return html;
  }
  const [value, comment] = splitInlineComment(rest);
  html += highlightScalar(value);
  if (comment) html += tok("comment", comment);
  return html;
};

const highlightYaml = (source) => String(source || "").split("\n").map(highlightYamlLine).join("\n");

const highlightEnvLine = (line) => {
  if (!line) return "";
  const commentLine = line.match(/^(\s*)(#.*)$/);
  if (commentLine) return escapeHtml(commentLine[1]) + tok("comment", commentLine[2]);
  const matched = line.match(/^(\s*)((?:export\s+)?)([A-Za-z_][A-Za-z0-9_]*)(\s*=\s*)(.*)$/);
  if (!matched) return escapeHtml(line);
  const [, indent, exported, key, assign, raw] = matched;
  const [value, comment] = splitInlineComment(raw);
  return escapeHtml(indent)
    + (exported ? tok("keyword", exported) : "")
    + tok("key", key)
    + tok("punct", assign)
    + highlightScalar(value)
    + (comment ? tok("comment", comment) : "");
};

const highlightEnv = (source) => String(source || "").split("\n").map(highlightEnvLine).join("\n");

const highlightJson = (source) => {
  const text = String(source || "");
  const pattern = /("(?:\\.|[^"\\])*")(\s*:)?|\b(?:true|false|null)\b|-?\d+(?:\.\d+)?(?:[eE][+-]?\d+)?|[{}\[\]:,]/g;
  let out = "";
  let last = 0;
  let match;
  while ((match = pattern.exec(text)) !== null) {
    if (match.index > last) out += escapeHtml(text.slice(last, match.index));
    const token = match[0];
    if (match[1] !== undefined) {
      if (match[2] !== undefined) {
        const colonIdx = match[2].indexOf(":");
        out += tok("key", match[1]) + escapeHtml(match[2].slice(0, colonIdx)) + tok("punct", ":");
      } else {
        out += tok("string", match[1]);
      }
    } else if (/^(?:true|false|null)$/.test(token)) {
      out += tok("keyword", token);
    } else if (/^-?\d/.test(token)) {
      out += tok("number", token);
    } else {
      out += tok("punct", token);
    }
    last = pattern.lastIndex;
  }
  if (last < text.length) out += escapeHtml(text.slice(last));
  return out;
};

const splitIniInlineComment = (text) => {
  let inSingle = false;
  let inDouble = false;
  for (let i = 0; i < text.length; i += 1) {
    const ch = text[i];
    if (ch === "'" && !inDouble) inSingle = !inSingle;
    else if (ch === '"' && !inSingle) inDouble = !inDouble;
    else if ((ch === "#" || ch === ";") && !inSingle && !inDouble && (i === 0 || /\s/.test(text[i - 1]))) {
      return [text.slice(0, i), text.slice(i)];
    }
  }
  return [text, ""];
};

const highlightIniLine = (line) => {
  if (!line) return "";
  const commentLine = line.match(/^(\s*)([#;].*)$/);
  if (commentLine) return escapeHtml(commentLine[1]) + tok("comment", commentLine[2]);
  const section = line.match(/^(\s*)(\[{1,2})([^\[\]\r\n]+)(\]{1,2})(\s*)([#;].*)?$/);
  if (section) {
    return escapeHtml(section[1])
      + tok("punct", section[2])
      + tok("keyword", section[3])
      + tok("punct", section[4])
      + escapeHtml(section[5])
      + (section[6] ? tok("comment", section[6]) : "");
  }
  const keyed = line.match(/^(\s*)((?:"[^"]*"|'[^']*'|[A-Za-z0-9_.-]+))(\s*[=:]\s*)(.*)$/);
  if (keyed) {
    const [, indent, key, sep, raw] = keyed;
    const [value, comment] = splitIniInlineComment(raw);
    return escapeHtml(indent)
      + tok("key", key)
      + tok("punct", sep)
      + highlightScalar(value)
      + (comment ? tok("comment", comment) : "");
  }
  const directive = line.match(/^(\s*)([A-Za-z_][A-Za-z0-9_.-]*)(\s+)(.*)$/);
  if (directive) {
    const [, indent, key, space, raw] = directive;
    const [value, comment] = splitInlineComment(raw);
    const semi = value.match(/^(.*?)(;\s*)$/);
    const renderedValue = semi
      ? highlightScalar(semi[1]) + tok("punct", semi[2])
      : highlightScalar(value);
    return escapeHtml(indent) + tok("key", key) + escapeHtml(space) + renderedValue + (comment ? tok("comment", comment) : "");
  }
  return escapeHtml(line);
};

const highlightIni = (source) => String(source || "").split("\n").map(highlightIniLine).join("\n");

const highlightShellVars = (text) => {
  const parts = String(text).split(/(\$\{[^}]*\}|\$[A-Za-z_][A-Za-z0-9_]*|\$[0-9@*#?$!-])/g);
  if (parts.length === 1) return escapeHtml(text);
  return parts.map((part, index) => (index % 2 ? tok("interp", part) : escapeHtml(part))).join("");
};

const highlightShellLine = (line) => {
  if (!line) return "";
  if (/^#!/.test(line)) return tok("comment", line);
  const commentLine = line.match(/^(\s*)(#.*)$/);
  if (commentLine) return escapeHtml(commentLine[1]) + tok("comment", commentLine[2]);
  const [code, comment] = splitInlineComment(line);
  const pattern = /("(?:\\.|[^"\\])*")|('[^']*')|(\$\{[^}]*\}|\$[A-Za-z_][A-Za-z0-9_]*|\$[0-9@*#?$!-])|\b([A-Za-z_][A-Za-z0-9_]*)(=)|\b(if|then|else|elif|fi|for|in|do|done|while|until|case|esac|function|return|local|export|readonly|unset|set|shift|exit|trap|source)\b|\b(\d+(?:\.\d+)?)\b|(&&|\|\||;;|[|&;()<>])/g;
  let out = "";
  let last = 0;
  let match;
  while ((match = pattern.exec(code)) !== null) {
    if (match.index > last) out += escapeHtml(code.slice(last, match.index));
    if (match[1] !== undefined) out += tokHtml("string", highlightShellVars(match[1]));
    else if (match[2] !== undefined) out += tok("string", match[2]);
    else if (match[3] !== undefined) out += tok("interp", match[3]);
    else if (match[4] !== undefined) out += tok("key", match[4]) + tok("punct", match[5]);
    else if (match[6] !== undefined) out += tok("keyword", match[6]);
    else if (match[7] !== undefined) out += tok("number", match[7]);
    else if (match[8] !== undefined) out += tok("punct", match[8]);
    last = pattern.lastIndex;
  }
  if (last < code.length) out += escapeHtml(code.slice(last));
  return out + (comment ? tok("comment", comment) : "");
};

const highlightShell = (source) => String(source || "").split("\n").map(highlightShellLine).join("\n");

const highlightMarkdownInline = (text) => {
  const pattern = /(`[^`]+`)|(!?\[)([^\]]*)(\]\()([^)]*)(\))|(\*\*|__)([^*_]+)(\*\*|__)/g;
  let out = "";
  let last = 0;
  let match;
  while ((match = pattern.exec(text)) !== null) {
    if (match.index > last) out += escapeHtml(text.slice(last, match.index));
    if (match[1] !== undefined) {
      out += tok("interp", match[1]);
    } else if (match[2] !== undefined) {
      out += tok("punct", match[2]) + tok("keyword", match[3]) + tok("punct", match[4]) + tok("string", match[5]) + tok("punct", match[6]);
    } else if (match[7] !== undefined) {
      out += tok("punct", match[7]) + tok("key", match[8]) + tok("punct", match[9]);
    }
    last = pattern.lastIndex;
  }
  if (last < text.length) out += escapeHtml(text.slice(last));
  return out;
};

const highlightMarkdown = (source) => {
  let inFence = false;
  return String(source || "").split("\n").map((line) => {
    const fence = line.match(/^(\s*)(```|~~~)(.*)$/);
    if (fence) {
      inFence = !inFence;
      return escapeHtml(fence[1]) + tok("punct", fence[2]) + (fence[3] ? tok("keyword", fence[3]) : "");
    }
    if (inFence) return tok("string", line);
    if (!line) return "";
    const heading = line.match(/^(\s*)(#{1,6})(\s+)(.*)$/);
    if (heading) return escapeHtml(heading[1]) + tok("punct", heading[2]) + escapeHtml(heading[3]) + tok("key", heading[4]);
    const quote = line.match(/^(\s*)(>+\s?)(.*)$/);
    if (quote) return escapeHtml(quote[1]) + tok("punct", quote[2]) + tok("comment", quote[3]);
    if (/^\s*([-*_]{3,})\s*$/.test(line)) return tok("punct", line);
    const listItem = line.match(/^(\s*)([-*+]|\d+\.)(\s+)(.*)$/);
    if (listItem) return escapeHtml(listItem[1]) + tok("punct", listItem[2]) + escapeHtml(listItem[3]) + highlightMarkdownInline(listItem[4]);
    return highlightMarkdownInline(line);
  }).join("\n");
};

const highlighterFor = (lang) => {
  if (lang === "env") return highlightEnv;
  if (lang === "yaml") return highlightYaml;
  if (lang === "json") return highlightJson;
  if (lang === "ini") return highlightIni;
  if (lang === "shell") return highlightShell;
  if (lang === "markdown") return highlightMarkdown;
  return (source) => escapeHtml(source);
};

const paintCodeEditor = (textarea) => {
  if (window.DockerAppEditor) {
    window.DockerAppEditor.paintCodeEditor(textarea);
    return;
  }
  const wrap = textarea && textarea.closest(".code-editor");
  const layer = wrap ? wrap.querySelector(".code-editor__highlight") : null;
  if (!textarea || !layer) return;
  const lang = highlighterFor(wrap.dataset.lang);
  layer.innerHTML = `${lang(textarea.value)}\n`;
  layer.scrollTop = textarea.scrollTop;
  layer.scrollLeft = textarea.scrollLeft;
};

const setEditorErrorLine = (textarea, lineNumber) => {
  if (window.DockerAppEditor) window.DockerAppEditor.setEditorErrorLine(textarea, lineNumber);
};

const openEditorFindBar = (textarea) => {
  if (window.DockerAppEditor) window.DockerAppEditor.openFindBar(textarea);
};

const CODE_INDENT = "  ";

const indentCodeEditor = (textarea, unindent) => {
  if (window.DockerAppEditor) {
    window.DockerAppEditor.indentCodeEditor(textarea, unindent);
    return;
  }
  const value = textarea.value;
  const start = textarea.selectionStart;
  const end = textarea.selectionEnd;
  if (start !== end || unindent) {
    const lineStart = value.lastIndexOf("\n", start - 1) + 1;
    const rangeEnd = end > start && value[end - 1] === "\n" ? end - 1 : end;
    const lineEnd = value.indexOf("\n", rangeEnd);
    const blockEnd = lineEnd === -1 ? value.length : lineEnd;
    const lines = value.slice(lineStart, blockEnd).split("\n");
    let deltaStart = 0;
    let deltaEnd = 0;
    const next = lines.map((line, index) => {
      if (unindent) {
        const cut = line.startsWith(CODE_INDENT) ? CODE_INDENT.length : line.startsWith(" ") ? 1 : 0;
        if (index === 0) deltaStart = -cut;
        deltaEnd -= cut;
        return line.slice(cut);
      }
      if (index === 0) deltaStart = CODE_INDENT.length;
      deltaEnd += CODE_INDENT.length;
      return CODE_INDENT + line;
    }).join("\n");
    textarea.value = value.slice(0, lineStart) + next + value.slice(blockEnd);
    textarea.setSelectionRange(Math.max(lineStart, start + deltaStart), Math.max(lineStart, end + deltaEnd));
  } else {
    textarea.value = value.slice(0, start) + CODE_INDENT + value.slice(end);
    const caret = start + CODE_INDENT.length;
    textarea.setSelectionRange(caret, caret);
  }
  textarea.dispatchEvent(new Event("input", { bubbles: true }));
};

const mountCodeEditor = (textarea) => {
  if (window.DockerAppEditor) {
    window.DockerAppEditor.mountCodeEditor(textarea);
    return;
  }
  if (!textarea) return;
  const wrap = textarea.closest(".code-editor");
  if (!wrap) return;
  if (textarea.dataset.codeEditorMounted === "true") {
    paintCodeEditor(textarea);
    return;
  }
  textarea.dataset.codeEditorMounted = "true";
  textarea.addEventListener("input", () => paintCodeEditor(textarea));
  textarea.addEventListener("scroll", () => paintCodeEditor(textarea));
  textarea.addEventListener("keydown", (event) => {
    if (event.key !== "Tab" || event.isComposing || event.ctrlKey || event.metaKey || event.altKey) return;
    event.preventDefault();
    indentCodeEditor(textarea, event.shiftKey);
  });
  if (typeof ResizeObserver === "function") {
    new ResizeObserver(() => paintCodeEditor(textarea)).observe(textarea);
  }
  paintCodeEditor(textarea);
};

mountCodeEditor(composeInput);
mountCodeEditor(envInput);
mountCodeEditor(detailComposeInput);
mountCodeEditor(detailEnvInput);
document.querySelector("#create-find-btn")?.addEventListener("click", () => openEditorFindBar(composeInput));
document.querySelector("#compose-find-btn")?.addEventListener("click", () => openEditorFindBar(detailComposeInput));
if (createForm) {
  createForm.addEventListener("reset", () => {
    requestAnimationFrame(() => {
      paintCodeEditor(composeInput);
      paintCodeEditor(envInput);
    });
  });
}

// Draft baselines live only in this document, including optional .env values.
const makeDraft = (read, restore) => ({
  baseline: read(),
  revision: 0,
  touch() { this.revision += 1; },
  get dirty() { return JSON.stringify(read()) !== JSON.stringify(this.baseline); },
  capture(value = read()) { this.baseline = value; this.touch(); },
  discard() { this.touch(); restore(this.baseline); },
});
const readComposeForm = (form) => Object.fromEntries(Array.from(form.elements)
  .filter((field) => field.name).map((field) => [field.name, field.type === "checkbox" ? field.checked : field.value]));
const restoreComposeForm = (form, values) => {
  Object.entries(values).forEach(([name, value]) => {
    const field = form.elements.namedItem(name);
    if (!field) return;
    if (field.type === "checkbox") field.checked = value;
    else { field.value = value; if (field.tagName === "TEXTAREA") paintCodeEditor(field); }
  });
  updateDraftIndicators();
  const scope = form === createForm ? "create" : "compose";
  if (typeof envEditors !== "undefined" && envEditors[scope]) {
    envEditors[scope].syncFromTextarea();
  }
  if (scope === "create" && typeof createWizardController !== "undefined" && createWizardController) {
    createWizardController.syncFromYaml();
  }
  if (typeof clearPreflight === "function") clearPreflight(scope);
};
const createDraft = makeDraft(() => readComposeForm(createForm), (value) => restoreComposeForm(createForm, value));
const composeDraft = makeDraft(() => readComposeForm(composeForm), (value) => restoreComposeForm(composeForm, value));
let fileDraft = null;
const activeDrafts = () => [
  { id: "create", label: "部署", draft: createDraft, active: !createPanel.hidden },
  { id: "compose", label: "Compose", draft: composeDraft, active: view === "detail" },
  { id: "file", label: "文件", draft: fileDraft, active: filesEditorOpen },
];
const updateDraftIndicators = () => {
  document.querySelector("#create-dirty").hidden = !createDraft.dirty;
  document.querySelector("#compose-dirty").hidden = !composeDraft.dirty;
};
const confirmDiscardDrafts = async (ids = ["create", "compose", "file"], { discard = true } = {}) => {
  const dirty = activeDrafts().filter((item) => ids.includes(item.id) && item.active && item.draft?.dirty);
  if (!dirty.length) return true;
  const ok = await askConfirm({
    title: "改动尚未保存",
    body: `${dirty.map((item) => item.label).join("、")}有未保存的输入。丢弃后继续，取消则保留输入和当前位置。`,
    confirm: "丢弃", cancel: "取消", danger: true,
  });
  if (!ok) return false;
  if (discard) dirty.forEach((item) => item.draft.discard());
  updateDraftIndicators();
  return true;
};
const confirmLeaveEditor = () => confirmDiscardDrafts();

// Dual-mode .env editor (raw text <-> lossless KV table with sensitive masking)
// and live ${VAR} reference status strip + one-click autofill.
const preflightState = {
  create: { timer: 0, seq: 0, controller: null },
  compose: { timer: 0, seq: 0, controller: null },
};

const preflightNodeFor = (scope) => (scope === "create" ? createPreflight : composePreflight);

const clearPreflight = (scope) => {
  const state = preflightState[scope];
  if (state) {
    clearTimeout(state.timer);
    state.timer = 0;
    state.seq += 1;
    if (state.controller) { state.controller.abort(); state.controller = null; }
  }
  setEditorErrorLine(scope === "create" ? composeInput : detailComposeInput, 0);
  const node = preflightNodeFor(scope);
  if (node) {
    node.replaceChildren();
    node.hidden = true;
  }
};

const renderPreflight = (scope, { yamlError = null, portConflicts = null } = {}) => {
  const targetField = scope === "create" ? composeInput : detailComposeInput;
  setEditorErrorLine(targetField, yamlError && yamlError.line > 0 ? yamlError.line : 0);
  const node = preflightNodeFor(scope);
  if (!node) return;
  node.replaceChildren();
  const conflicts = Array.isArray(portConflicts) ? portConflicts : [];
  if (!yamlError && !conflicts.length) {
    node.hidden = true;
    return;
  }
  if (yamlError && (yamlError.message || yamlError.line)) {
    const alert = document.createElement("div");
    alert.className = "preflight-alert";
    alert.dataset.tone = "danger";
    alert.dataset.kind = "yaml-error";
    alert.append(iconNode("alert"));
    const body = document.createElement("div");
    body.className = "preflight-alert__body";
    const strong = document.createElement("strong");
    strong.textContent = yamlError.line > 0
      ? `YAML 语法错误（第 ${yamlError.line} 行${yamlError.column > 0 ? `，第 ${yamlError.column} 列` : ""}）`
      : "YAML 语法预检异常";
    const msg = document.createElement("span");
    msg.textContent = yamlError.message || "请检查 Compose YAML 缩进与结构。";
    body.append(strong, msg);
    alert.append(body);
    node.append(alert);
  }
  if (conflicts.length) {
    const alert = document.createElement("div");
    alert.className = "preflight-alert";
    alert.dataset.tone = "warning";
    alert.dataset.kind = "port-conflict";
    alert.append(iconNode("alert"));
    const body = document.createElement("div");
    body.className = "preflight-alert__body";
    const strong = document.createElement("strong");
    strong.textContent = "同节点宿主机端口冲突预警（不阻断显式提交）";
    const list = document.createElement("ul");
    list.className = "preflight-alert__list";
    conflicts.forEach((conflict) => {
      const li = document.createElement("li");
      const statusLabel = conflict.status || (conflict.running ? "运行中" : "已停止");
      li.textContent = `端口 ${conflict.port} 已被同节点应用 ${conflict.app_id}（${statusLabel}）声明占用`;
      list.append(li);
    });
    body.append(strong, list);
    alert.append(body);
    node.append(alert);
  }
  node.hidden = false;
};

const preflightTargetAgent = (scope) => {
  if (scope === "compose") return detailApp ? effectiveAgentIDFor(detailApp) : "";
  if (createAgentWrap && !createAgentWrap.hidden && createAgentSelect) {
    return String(createAgentSelect.value || "").trim();
  }
  return isFleetMode() ? "" : selectedAgentID;
};

const runPreflightNow = async (scope) => {
  const state = preflightState[scope];
  if (!state) return;
  const composeField = scope === "create" ? composeInput : detailComposeInput;
  const envField = scope === "create" ? envInput : detailEnvInput;
  if (!composeField) return;
  const compose = composeField.value || "";
  const env = envField ? envField.value || "" : "";
  if (!compose.trim()) {
    clearPreflight(scope);
    return;
  }
  if (state.controller) state.controller.abort();
  const controller = new AbortController();
  state.controller = controller;
  const seq = ++state.seq;
  const id = scope === "compose"
    ? (detailApp ? detailApp.id : "")
    : (idInput ? idInput.value.trim() : "");
  const agentID = preflightTargetAgent(scope);
  try {
    const res = await sendPluginJSON("api/apps/preview", {
      id,
      agent_id: agentID,
      compose,
      env,
    }, { signal: controller.signal });
    if (seq !== state.seq) return;
    renderPreflight(scope, { yamlError: res.yaml_error || null, portConflicts: res.port_conflicts || [] });
    if (Array.isArray(res.variables) && envEditors[scope]) {
      envEditors[scope].renderVariables(res.variables);
    }
  } catch (error) {
    if (error.name === "AbortError" || seq !== state.seq) return;
    if (error.yamlError || (Array.isArray(error.portConflicts) && error.portConflicts.length)) {
      renderPreflight(scope, { yamlError: error.yamlError || null, portConflicts: error.portConflicts || [] });
    } else {
      renderPreflight(scope, {});
    }
    if (Array.isArray(error.variables) && envEditors[scope]) {
      envEditors[scope].renderVariables(error.variables);
    }
  } finally {
    if (state.controller === controller) state.controller = null;
  }
};

const schedulePreflight = (scope, immediate = false) => {
  const state = preflightState[scope];
  if (!state) return;
  clearTimeout(state.timer);
  state.timer = 0;
  const composeField = scope === "create" ? composeInput : detailComposeInput;
  if (!composeField || !composeField.value.trim()) {
    clearPreflight(scope);
    return;
  }
  if (immediate) {
    runPreflightNow(scope);
    return;
  }
  state.timer = setTimeout(() => {
    state.timer = 0;
    runPreflightNow(scope);
  }, 420);
};

const buildEnvPasswordToggleButton = () => {
  const btn = document.createElement("button");
  btn.type = "button";
  btn.className = "ui-input-group__btn";
  btn.setAttribute("data-ui-password-toggle", "");
  btn.setAttribute("aria-pressed", "false");
  btn.setAttribute("data-label-show", "显示变量值");
  btn.setAttribute("data-label-hide", "隐藏变量值");
  btn.setAttribute("aria-label", "显示变量值");
  btn.title = "显示变量值";
  const showIcon = document.createElement("span");
  showIcon.setAttribute("data-ui-password-icon", "show");
  showIcon.setAttribute("aria-hidden", "true");
  showIcon.append(iconNode("eye"));
  const hideIcon = document.createElement("span");
  hideIcon.setAttribute("data-ui-password-icon", "hide");
  hideIcon.setAttribute("aria-hidden", "true");
  hideIcon.append(iconNode("eye-off"));
  btn.append(showIcon, hideIcon);
  return btn;
};

const createEnvEditorController = (scope, form, composeField, envField, varsNode) => {
  const card = form ? form.querySelector(`[data-env-editor="${scope}"]`) : null;
  if (!card || !envField) {
    return {
      mode: "raw",
      setMode: () => {},
      syncFromTextarea: () => {},
      renderVariables: () => {},
    };
  }
  const rawPane = card.querySelector('[data-env-pane="raw"]');
  const kvPane = card.querySelector('[data-env-pane="kv"]');
  const kvList = card.querySelector("[data-env-kv-list]");
  const preservedNote = card.querySelector("[data-env-preserved]");
  const addButton = card.querySelector("[data-env-add]");
  const modeButtons = Array.from(card.querySelectorAll("[data-env-mode]"));
  let mode = "raw";
  let entries = [];
  let trailingNewline = false;

  const touchScope = () => {
    (scope === "create" ? createDraft : composeDraft).touch();
    updateDraftIndicators();
    renderVariables();
    schedulePreflight(scope);
  };

  const commitEntriesToTextarea = () => {
    envField.value = serializeDotEnvEntries(entries, trailingNewline);
    paintCodeEditor(envField);
    touchScope();
  };

  const buildValueCell = (entry) => {
    const sensitive = isSensitiveEnvName(entry.key);
    const wrap = document.createElement("div");
    wrap.className = sensitive ? "ui-input-group env-kv-value-wrap" : "env-kv-value-wrap";
    wrap.dataset.sensitive = sensitive ? "true" : "false";
    const valInput = document.createElement("input");
    valInput.className = "ui-input";
    valInput.type = sensitive ? "password" : "text";
    valInput.autocomplete = sensitive ? "new-password" : "off";
    valInput.spellcheck = false;
    valInput.value = entry.value;
    valInput.placeholder = sensitive ? "敏感值（默认掩码）" : "变量值";
    valInput.setAttribute("aria-label", entry.key ? `${entry.key} 的值` : "变量值");
    valInput.addEventListener("input", () => {
      entry.value = valInput.value;
      entry.dirty = true;
      commitEntriesToTextarea();
    });
    wrap.append(valInput);
    if (sensitive) wrap.append(buildEnvPasswordToggleButton());
    return { wrap, valInput };
  };

  const renderKVRows = ({ focusKey = "" } = {}) => {
    if (!kvList) return;
    kvList.replaceChildren();
    const preservedLines = entries.filter((entry) => entry.kind === "raw" && entry.text.trim() !== "");
    if (preservedNote) {
      if (preservedLines.length) {
        preservedNote.textContent = `已无损保留 ${preservedLines.length} 行注释或自定义语句，切换回原始文本不会丢失。`;
        preservedNote.hidden = false;
      } else {
        preservedNote.textContent = "";
        preservedNote.hidden = true;
      }
    }
    const kvEntries = entries.filter((entry) => entry.kind === "kv");
    if (!kvEntries.length) {
      const empty = document.createElement("p");
      empty.className = "env-kv-empty";
      empty.textContent = "当前没有环境变量。点击下方「新增变量」添加，或一键补齐 Compose 缺失变量。";
      kvList.append(empty);
      return;
    }
    let focusTarget = null;
    kvEntries.forEach((entry) => {
      const row = document.createElement("div");
      row.className = "env-kv-row";
      row.dataset.envKey = entry.key || "";
      const keyInput = document.createElement("input");
      keyInput.className = "ui-input";
      keyInput.type = "text";
      keyInput.spellcheck = false;
      keyInput.autocomplete = "off";
      keyInput.value = entry.key;
      keyInput.placeholder = "VARIABLE_NAME";
      keyInput.setAttribute("aria-label", "变量名");
      let valueCell = buildValueCell(entry);
      if (focusKey && entry.key === focusKey) focusTarget = valueCell.valInput;
      keyInput.addEventListener("input", () => {
        const wasSensitive = isSensitiveEnvName(entry.key);
        entry.key = keyInput.value;
        entry.dirty = true;
        row.dataset.envKey = entry.key;
        const nowSensitive = isSensitiveEnvName(entry.key);
        if (wasSensitive !== nowSensitive) {
          const nextCell = buildValueCell(entry);
          valueCell.wrap.replaceWith(nextCell.wrap);
          valueCell = nextCell;
        } else {
          valueCell.valInput.setAttribute("aria-label", entry.key ? `${entry.key} 的值` : "变量值");
        }
        commitEntriesToTextarea();
      });
      const removeBtn = document.createElement("button");
      removeBtn.type = "button";
      removeBtn.className = "ui-btn ui-btn--ghost ui-btn--icon ui-btn--sm";
      removeBtn.setAttribute("aria-label", `删除变量 ${entry.key || ""}`.trim());
      removeBtn.title = "删除变量";
      removeBtn.append(iconNode("trash"));
      removeBtn.addEventListener("click", () => {
        const idx = entries.indexOf(entry);
        if (idx >= 0) entries.splice(idx, 1);
        renderKVRows();
        commitEntriesToTextarea();
      });
      row.append(keyInput, valueCell.wrap, removeBtn);
      kvList.append(row);
    });
    if (focusTarget) focusTarget.focus();
  };

  const syncFromTextarea = ({ focusKey = "" } = {}) => {
    const parsed = parseDotEnvEntries(envField.value || "");
    entries = parsed.entries;
    trailingNewline = parsed.trailingNewline;
    if (mode === "kv") renderKVRows({ focusKey });
    renderVariables();
  };

  const setMode = (nextMode) => {
    const target = nextMode === "kv" ? "kv" : "raw";
    mode = target;
    modeButtons.forEach((button) => {
      button.setAttribute("aria-pressed", String(button.dataset.envMode === target));
    });
    if (rawPane) rawPane.hidden = target !== "raw";
    if (kvPane) kvPane.hidden = target !== "kv";
    if (target === "kv") {
      syncFromTextarea();
    } else {
      paintCodeEditor(envField);
    }
  };

  const autofillMissingVariables = (missingVars) => {
    if (!Array.isArray(missingVars) || !missingVars.length) return;
    const existing = parseDotEnvMap(envField.value || "");
    const toAdd = missingVars.filter((item) => item && item.name && !existing.has(item.name));
    if (!toAdd.length) {
      // If a required variable already exists with empty value, focus it in KV mode or textarea.
      const firstEmpty = missingVars[0]?.name || "";
      if (mode === "kv") renderKVRows({ focusKey: firstEmpty });
      else envField.focus();
      return;
    }
    const current = envField.value || "";
    const prefix = current && !current.endsWith("\n") ? "\n" : "";
    const appended = toAdd.map((item) => `${item.name}=${item.default ? formatDotEnvValue(item.default) : ""}`).join("\n");
    envField.value = `${current}${prefix}${appended}\n`;
    paintCodeEditor(envField);
    syncFromTextarea({ focusKey: toAdd[0].name });
    touchScope();
    showStatus(`已补齐 ${toAdd.length} 个缺失变量到 .env。`, false);
  };

  const renderVariables = (serverVariables) => {
    if (!varsNode) return;
    const list = Array.isArray(serverVariables) && serverVariables.length
      ? serverVariables
      : analyzeComposeVariablesLocal(composeField ? composeField.value : "", envField.value || "");
    if (!list.length) {
      varsNode.replaceChildren();
      varsNode.hidden = true;
      return;
    }
    const counts = { defined: 0, defaulted: 0, missing_required: 0, missing_optional: 0 };
    list.forEach((item) => { if (counts[item.status] !== undefined) counts[item.status] += 1; });
    const missing = list.filter((item) => item.status === "missing_required" || item.status === "missing_optional");
    varsNode.replaceChildren();
    const head = document.createElement("div");
    head.className = "env-vars-head";
    const summary = document.createElement("span");
    const title = document.createElement("strong");
    title.textContent = `Compose 变量引用（${list.length}）`;
    const parts = [];
    if (counts.defined) parts.push(`已定义 ${counts.defined}`);
    if (counts.defaulted) parts.push(`默认值 ${counts.defaulted}`);
    if (counts.missing_required) parts.push(`缺失必填 ${counts.missing_required}`);
    if (counts.missing_optional) parts.push(`未定义 ${counts.missing_optional}`);
    summary.append(title, document.createTextNode(parts.length ? ` · ${parts.join(" · ")}` : ""));
    head.append(summary);
    if (missing.length) {
      const fillBtn = document.createElement("button");
      fillBtn.type = "button";
      fillBtn.className = "ui-btn ui-btn--secondary ui-btn--sm";
      fillBtn.setAttribute("data-env-autofill", scope);
      fillBtn.textContent = "补齐缺失变量";
      fillBtn.addEventListener("click", () => { if (!busy) autofillMissingVariables(missing); });
      head.append(fillBtn);
    }
    const chipWrap = document.createElement("div");
    chipWrap.className = "env-vars-list";
    const stateLabel = {
      defined: "已定义",
      defaulted: "默认值",
      missing_required: "缺失必填",
      missing_optional: "未定义",
    };
    list.forEach((item) => {
      const chipNode = document.createElement("span");
      chipNode.className = "env-var-chip";
      chipNode.dataset.status = item.status;
      chipNode.dataset.varName = item.name;
      if (item.sensitive) chipNode.dataset.sensitive = "true";
      const label = document.createElement("span");
      label.textContent = item.name;
      const stateNode = document.createElement("span");
      stateNode.className = "env-var-chip__state";
      stateNode.textContent = stateLabel[item.status] || item.status;
      chipNode.append(label, stateNode);
      if (item.message) chipNode.title = item.message;
      else if (item.default) chipNode.title = `默认值：${item.default}`;
      chipWrap.append(chipNode);
    });
    varsNode.append(head, chipWrap);
    varsNode.hidden = false;
  };

  modeButtons.forEach((button) => {
    button.addEventListener("click", () => {
      if (busy) return;
      setMode(button.dataset.envMode);
    });
  });

  if (addButton) {
    addButton.addEventListener("click", () => {
      if (busy) return;
      const entry = { kind: "kv", prefix: "", key: "", value: "", originalLine: null, dirty: true };
      entries.push(entry);
      renderKVRows();
      const rows = kvList ? kvList.querySelectorAll(".env-kv-row input") : [];
      if (rows.length >= 2) rows[rows.length - 2].focus();
    });
  }

  return {
    get mode() { return mode; },
    setMode,
    syncFromTextarea,
    renderVariables,
  };
};

const envEditors = {
  create: createEnvEditorController("create", createForm, composeInput, envInput, createEnvVars),
  compose: createEnvEditorController("compose", composeForm, detailComposeInput, detailEnvInput, composeEnvVars),
};

[createForm, composeForm].forEach((form) => {
  const scope = form === createForm ? "create" : "compose";
  const changed = (event) => {
    const field = event?.target;
    // KV inputs commit directly to textarea and already call touch/preflight.
    if (field instanceof HTMLElement && field.closest('[data-env-pane="kv"]')) return;
    (form === createForm ? createDraft : composeDraft).touch();
    updateDraftIndicators();
    if (field === composeInput || field === envInput || field === detailComposeInput || field === detailEnvInput) {
      envEditors[scope]?.renderVariables();
      schedulePreflight(scope);
    }
  };
  form.addEventListener("input", changed);
  form.addEventListener("change", changed);
});
window.addEventListener("beforeunload", (event) => {
  if (!activeDrafts().some((item) => item.active && item.draft?.dirty)) return;
  event.preventDefault();
  event.returnValue = "";
});

const TEMPLATE_SVG = {
  site: '<svg viewBox="0 0 20 20" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linejoin="round"><rect x="3" y="4" width="14" height="12" rx="2"/><path d="M3 8h14"/></svg>',
  media: '<svg viewBox="0 0 20 20" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linejoin="round"><rect x="3" y="4" width="14" height="12" rx="2"/><path d="M8.2 7.2 13.2 10 8.2 12.8z" fill="currentColor" stroke="none"/></svg>',
  files: '<svg viewBox="0 0 20 20" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linejoin="round"><path d="M3.5 7.5V6A1.5 1.5 0 0 1 5 4.5h3l1.5 2H15A1.5 1.5 0 0 1 16.5 8v7A1.5 1.5 0 0 1 15 16.5H5A1.5 1.5 0 0 1 3.5 15z"/></svg>',
  data: '<svg viewBox="0 0 20 20" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linejoin="round"><ellipse cx="10" cy="5.5" rx="6" ry="2.2"/><path d="M4 5.5v4.5c0 1.2 2.7 2.2 6 2.2s6-1 6-2.2V5.5"/><path d="M4 10v4.5c0 1.2 2.7 2.2 6 2.2s6-1 6-2.2V10"/></svg>',
  tools: '<svg viewBox="0 0 20 20" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round"><path d="M3 10h3.5l2-5 3 10 2-5H17"/></svg>',
  blank: '<svg viewBox="0 0 20 20" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round"><path d="M10 5.5v9M5.5 10h9"/></svg>',
};

const markCreateTemplate = (name) => {
  selectedTemplateName = name || "blank";
  const root = createTemplates || createPanel;
  if (!root) return;
  root.querySelectorAll("[data-template]").forEach((button) => {
    button.setAttribute("aria-pressed", button.dataset.template === selectedTemplateName ? "true" : "false");
  });
};

const createTemplateSearch = document.querySelector("#create-template-search");
const renderCreateTemplates = (category = activeTemplateCategory) => {
  activeTemplateCategory = (category === "custom" || TEMPLATE_CATEGORY_ORDER[category]) ? category : "all";
  if (createTemplateCategories) {
    createTemplateCategories.querySelectorAll("[data-template-category]").forEach((button) => {
      button.setAttribute("aria-pressed", String(button.dataset.templateCategory === activeTemplateCategory));
    });
  }
  if (!createTemplateList) return;
  createTemplateList.replaceChildren();
  if (activeTemplateCategory === "custom") {
    if (typeof renderCustomTemplatesInto === "function") {
      renderCustomTemplatesInto(createTemplateList);
    }
    return;
  }
  const query = String(createTemplateSearch?.value || "").trim().toLowerCase();
  const baseIds = query
    ? Object.keys(COMPOSE_TEMPLATES)
    : (TEMPLATE_CATEGORY_ORDER[activeTemplateCategory] || TEMPLATE_CATEGORY_ORDER.all);
  const filteredIds = query
    ? baseIds.filter((id) => {
      const tpl = COMPOSE_TEMPLATES[id];
      if (!tpl) return false;
      const hay = `${tpl.id} ${tpl.name} ${tpl.desc} ${tpl.category}`.toLowerCase();
      return hay.includes(query);
    })
    : baseIds;
  if (!filteredIds.length) {
    const empty = document.createElement("p");
    empty.className = "hint";
    empty.textContent = "没有匹配的应用模板，试试其他关键词或直接手写 YAML。";
    createTemplateList.append(empty);
    return;
  }
  filteredIds.forEach((id) => {
    const template = COMPOSE_TEMPLATES[id];
    if (!template) return;
    const button = document.createElement("button");
    button.type = "button";
    button.className = "template-card";
    button.dataset.template = id;
    button.setAttribute("aria-pressed", String(selectedTemplateName === id));
    const iconWrap = document.createElement("span");
    iconWrap.className = "template-card-icon";
    iconWrap.dataset.kind = template.kind || "container";
    const spec = window.DockerAppCatalog?.ICONS?.[template.kind];
    if (spec?.tone) iconWrap.dataset.iconTone = spec.tone;
    iconWrap.setAttribute("aria-hidden", "true");
    iconWrap.innerHTML = window.DockerAppCatalog
      ? window.DockerAppCatalog.renderIconSVG(template.kind || "container")
      : (TEMPLATE_SVG[template.kind] || TEMPLATE_SVG.site);
    const copy = document.createElement("span");
    copy.className = "template-card-copy";
    const strong = document.createElement("strong");
    strong.textContent = template.name || id;
    const desc = document.createElement("span");
    desc.textContent = template.desc || "";
    copy.append(strong, desc);
    button.append(iconWrap, copy);
    createTemplateList.append(button);
  });
};
createTemplateSearch?.addEventListener("input", () => renderCreateTemplates(activeTemplateCategory));

const createTemplatesToggle = document.querySelector("#create-templates-toggle");
const createTemplatesBody = document.querySelector("#create-templates-body");
const syncCreateTemplatesCollapsed = (collapsed) => {
  if (!createTemplatesBody || !createTemplatesToggle) return;
  createTemplatesBody.hidden = Boolean(collapsed);
  createTemplatesToggle.setAttribute("aria-expanded", String(!collapsed));
  createTemplatesToggle.textContent = collapsed ? "展开模板" : "收起模板";
};
if (createTemplatesToggle && createTemplatesBody) {
  createTemplatesToggle.addEventListener("click", () => {
    syncCreateTemplatesCollapsed(!createTemplatesBody.hidden);
  });
}

if (createTemplateCategories) {
  createTemplateCategories.addEventListener("click", (event) => {
    const btn = event.target instanceof HTMLElement ? event.target.closest("[data-template-category]") : null;
    if (!btn || busy) return;
    renderCreateTemplates(btn.dataset.templateCategory);
  });
}

const applyCreateTemplate = async (name) => {
  const template = COMPOSE_TEMPLATES[name];
  if (!template || !composeInput || busy) return;
  if (composeInput.value !== createDraft.baseline.compose && !(await confirmDiscardDrafts(["create"], { discard: false }))) return;
  if (idInput && !idInput.value.trim() && template.defaultAppId) {
    idInput.value = template.defaultAppId;
  }
  composeInput.value = template.compose || "";
  if (envInput && template.env !== undefined) {
    envInput.value = template.env;
    paintCodeEditor(envInput);
    envEditors.create.syncFromTextarea();
  }
  createDraft.touch();
  paintCodeEditor(composeInput);
  markCreateTemplate(name);
  updateDraftIndicators();
  envEditors.create.renderVariables();
  schedulePreflight("create");
  if (typeof syncCreateIngressPorts === "function") syncCreateIngressPorts();
  createWizardController?.syncFromYaml();
  composeInput.focus();
};

// docker run -> Compose/.env converter panel inside Deploy drawer.
const resetDockerRunPanel = () => {
  if (dockerRunInput) dockerRunInput.value = "";
  if (dockerRunError) { dockerRunError.textContent = ""; dockerRunError.hidden = true; }
  if (dockerRunWarnings) { dockerRunWarnings.replaceChildren(); dockerRunWarnings.hidden = true; }
  if (dockerRunPanel) dockerRunPanel.open = false;
};

const renderDockerRunWarnings = (warnings) => {
  if (!dockerRunWarnings) return;
  dockerRunWarnings.replaceChildren();
  const items = Array.isArray(warnings) ? warnings.filter(Boolean) : [];
  if (!items.length) {
    dockerRunWarnings.hidden = true;
    return;
  }
  const heading = document.createElement("strong");
  heading.textContent = `转换完成，有 ${items.length} 项未完全转换或需人工核对的参数：`;
  const ul = document.createElement("ul");
  items.forEach((msg) => {
    const li = document.createElement("li");
    li.textContent = String(msg);
    ul.append(li);
  });
  dockerRunWarnings.append(heading, ul);
  dockerRunWarnings.hidden = false;
};

const convertDockerRunCommand = async () => {
  if (!dockerRunInput || busy) return;
  const command = dockerRunInput.value || "";
  if (dockerRunError) { dockerRunError.textContent = ""; dockerRunError.hidden = true; }
  if (dockerRunWarnings) { dockerRunWarnings.replaceChildren(); dockerRunWarnings.hidden = true; }
  if (!command.trim()) {
    if (dockerRunError) {
      dockerRunError.textContent = "请输入 docker run 命令后再转换。";
      dockerRunError.hidden = false;
    }
    dockerRunInput.focus();
    return;
  }
  if (dockerRunConvert) dockerRunConvert.disabled = true;
  try {
    const res = await sendPluginJSON("api/compose/convert-run", { command });
    if (composeInput) {
      composeInput.value = res.compose || "";
      paintCodeEditor(composeInput);
    }
    if (envInput) {
      envInput.value = res.env || "";
      paintCodeEditor(envInput);
      envEditors.create.syncFromTextarea();
    }
    if (idInput && !idInput.value.trim() && res.app_id) {
      idInput.value = res.app_id;
    }
    renderDockerRunWarnings(res.warnings);
    createDraft.touch();
    updateDraftIndicators();
    envEditors.create.renderVariables();
    schedulePreflight("create", true);
    if (typeof syncCreateIngressPorts === "function") syncCreateIngressPorts();
    showStatus("已将 docker run 转换为 Compose 配置。", false);
  } catch (error) {
    // Preserve existing editor inputs on conversion error.
    if (dockerRunError) {
      dockerRunError.textContent = error.message || "docker run 转换失败，请检查命令格式。";
      dockerRunError.hidden = false;
    }
  } finally {
    if (dockerRunConvert) dockerRunConvert.disabled = busy;
  }
};

if (dockerRunConvert) {
  dockerRunConvert.addEventListener("click", () => { convertDockerRunCommand(); });
}
if (dockerRunClear) {
  dockerRunClear.addEventListener("click", () => {
    if (dockerRunInput) dockerRunInput.value = "";
    if (dockerRunError) { dockerRunError.textContent = ""; dockerRunError.hidden = true; }
    if (dockerRunWarnings) { dockerRunWarnings.replaceChildren(); dockerRunWarnings.hidden = true; }
    dockerRunInput?.focus();
  });
}

// Local file import for compose.yaml and .env (with 1MiB size + strict UTF-8 guard).
const bindLocalFileImport = (button, input, targetField, scope, label) => {
  if (!button || !input || !targetField) return;
  const form = scope === "create" ? createForm : composeForm;
  button.addEventListener("click", () => {
    if (busy) return;
    input.value = "";
    input.click();
  });
  input.addEventListener("change", async () => {
    const file = input.files && input.files[0];
    input.value = "";
    if (!file) return;
    if (file.size > MAX_CONFIG_BYTES) {
      showFormFeedback(form, `${label}文件超过 1MiB 上限，无法导入。`);
      return;
    }
    try {
      const buffer = await file.arrayBuffer();
      const text = new TextDecoder("utf-8", { fatal: true }).decode(buffer);
      if (text.includes("\u0000")) {
        showFormFeedback(form, `${label}文件包含无效二进制控制字符，无法导入。`);
        return;
      }
      targetField.value = text;
      paintCodeEditor(targetField);
      if (targetField === envInput || targetField === detailEnvInput) {
        envEditors[scope]?.syncFromTextarea();
      } else {
        envEditors[scope]?.renderVariables();
      }
      (scope === "create" ? createDraft : composeDraft).touch();
      updateDraftIndicators();
      schedulePreflight(scope, true);
      showFormFeedback(form, `已导入 ${file.name}。`, "info");
    } catch (_error) {
      showFormFeedback(form, `${label}文件不是有效的 UTF-8 文本，无法导入。`);
    }
  });
};

bindLocalFileImport(createImportCompose, createImportComposeInput, composeInput, "create", "Compose");
bindLocalFileImport(createImportEnv, createImportEnvInput, envInput, "create", ".env");
bindLocalFileImport(composeImportCompose, composeImportComposeInput, detailComposeInput, "compose", "Compose");
bindLocalFileImport(composeImportEnv, composeImportEnvInput, detailEnvInput, "compose", ".env");

const exportAppCompose = (app, rawOverride) => {
  if (!app) return;
  const text = rawOverride !== undefined ? rawOverride : (app.compose || "");
  if (!text.trim()) {
    showStatus("当前没有可导出的 compose.yaml 内容。", true);
    return;
  }
  downloadTextFile(`${app.id}-compose.yaml`, text);
  showStatus("已导出 compose.yaml。", false);
};

const exportAppEnv = (app, rawOverride) => {
  if (!app) return;
  const text = rawOverride !== undefined ? rawOverride : (app.env || "");
  if (!text.trim()) {
    showStatus("当前应用没有可导出的 .env 内容。", true);
    return;
  }
  downloadTextFile(`${app.id}.env`, text);
  showStatus("已导出 .env。", false);
};

const openCreate = async (options = {}) => {
  const cloneSource = options && options.cloneSource ? options.cloneSource : null;
  if (cloneSource || isFleetMode()) {
    const snapshot = contextSnapshot();
    const onlineIDs = agentsCache.filter((agent) => isAgentOnline(agent)).map((agent) => agent.id);
    if (onlineIDs.length) {
      await probeEngines(onlineIDs);
      if (!contextCurrent(snapshot)) return;
    }
    if (!readyAgents().length) {
      showStatus(cloneSource
        ? "当前没有在线且 Docker 已就绪的节点，无法克隆部署。"
        : "当前没有在线且 Docker 已就绪的节点，无法部署。", true);
      return;
    }
  } else if (!engineReady || !agentOnline) {
    return;
  }
  if (view === "detail" && !(await leaveDetail())) return;
  advanceNavigation();
  cloneSourceID = cloneSource ? String(cloneSource.id || "").trim() : "";
  if (createTitle) createTitle.textContent = cloneSource ? `克隆应用 · ${cloneSource.id}` : "部署应用";
  if (createSubmit) createSubmit.textContent = cloneSource ? "克隆并部署" : "部署";
  if (idInput) {
    idInput.value = "";
    idInput.readOnly = false;
    idInput.placeholder = cloneSource ? `${cloneSource.id}-copy` : "media";
  }
  if (composeInput) {
    composeInput.value = cloneSource ? (cloneSource.compose || "") : "";
    paintCodeEditor(composeInput);
  }
  if (envInput) {
    envInput.value = cloneSource ? (cloneSource.env || "") : "";
    paintCodeEditor(envInput);
  }
  if (autoUpdateInput) autoUpdateInput.checked = cloneSource ? cloneSource.auto_update === true : false;
  let targetName = agentDisplayName(selectedAgent());
  if (createAgentWrap && createAgentSelect) {
    if (isFleetMode() || cloneSource) {
      const preferred = cloneSource
        ? cloneSource.agent_id
        : (fleetNodeFilter !== "all" ? fleetNodeFilter : "");
      const chosen = populateReadyAgentSelect(createAgentSelect, preferred);
      createAgentWrap.hidden = false;
      targetName = agentDisplayName(agentByID(chosen)) || chosen || "未选择节点";
    } else {
      createAgentSelect.replaceChildren();
      createAgentWrap.hidden = true;
    }
  }
  resetDockerRunPanel();
  syncCreateTemplatesCollapsed(false);
  renderCreateTemplates("all");
  markCreateTemplate("blank");
  envEditors.create.setMode("raw");
  envEditors.create.syncFromTextarea();
  if (typeof createWizardController !== "undefined" && createWizardController) {
    createWizardController.reset();
  }
  clearPreflight("create");
  createDraft.capture();
  updateDraftIndicators();
  if (typeof syncCreateIngressPorts === "function") syncCreateIngressPorts();
  document.querySelector("#create-context").textContent = cloneSource
    ? `克隆自 ${cloneSource.id} · 目标节点：${targetName}`
    : `目标节点：${targetName}`;
  showFormFeedback(createForm, "");
  clearFormFieldFeedback(createForm);
  createPanel.hidden = false;
  openDialog(createPanel, idInput);
  syncListPanel();
  if (cloneSource) schedulePreflight("create", true);
  if (idInput) idInput.focus();
};

const openCloneApp = async (sourceApp) => {
  if (!sourceApp || busy) return;
  const source = {
    id: sourceApp.id,
    agent_id: sourceApp.agent_id,
    compose: detailComposeInput && view === "detail" && detailSection === "compose"
      ? detailComposeInput.value
      : (sourceApp.compose || ""),
    env: detailEnvInput && view === "detail" && detailSection === "compose"
      ? detailEnvInput.value
      : (sourceApp.env || ""),
    auto_update: detailAutoUpdateInput && view === "detail" && detailSection === "compose"
      ? detailAutoUpdateInput.checked
      : sourceApp.auto_update === true,
  };
  await openCreate({ cloneSource: source });
};

if (composeCloneApp) {
  composeCloneApp.addEventListener("click", () => {
    if (detailApp && !busy) openCloneApp(detailApp);
  });
}
if (composeExportYaml) {
  composeExportYaml.addEventListener("click", () => {
    if (detailApp && !busy) exportAppCompose(detailApp, detailComposeInput ? detailComposeInput.value : detailApp.compose);
  });
}
if (composeExportEnv) {
  composeExportEnv.addEventListener("click", () => {
    if (detailApp && !busy) exportAppEnv(detailApp, detailEnvInput ? detailEnvInput.value : detailApp.env);
  });
}

if (createAgentSelect) {
  createAgentSelect.addEventListener("change", () => {
    if (!createAgentWrap || createAgentWrap.hidden) return;
    const chosen = agentByID(createAgentSelect.value);
    const ctx = document.querySelector("#create-context");
    if (ctx) {
      const nodeLabel = agentDisplayName(chosen) || createAgentSelect.value || "未选择节点";
      ctx.textContent = cloneSourceID
        ? `克隆自 ${cloneSourceID} · 目标节点：${nodeLabel}`
        : `目标节点：${nodeLabel}`;
    }
    schedulePreflight("create", true);
  });
}

const closeCreate = () => {
  if (createPanel && !createPanel.hidden) advanceNavigation();
  cloneSourceID = "";
  if (createForm) createForm.reset();
  if (createAgentWrap) createAgentWrap.hidden = true;
  resetDockerRunPanel();
  clearPreflight("create");
  envEditors.create.setMode("raw");
  envEditors.create.syncFromTextarea();
  if (typeof createWizardController !== "undefined" && createWizardController) {
    createWizardController.reset();
  }
  createDraft.capture();
  updateDraftIndicators();
  if (idInput) {
    idInput.readOnly = false;
    idInput.placeholder = "media";
  }
  if (createTitle) createTitle.textContent = "部署应用";
  if (createSubmit) createSubmit.textContent = "部署";
  if (createPanel) {
    if (createPanel.open) createPanel.close();
    createPanel.hidden = true;
  }
  renderCreateTemplates("all");
  markCreateTemplate("blank");
  requestAnimationFrame(() => {
    paintCodeEditor(composeInput);
    paintCodeEditor(envInput);
  });
  syncListPanel();
};

const canDeployNow = () => {
  if (!selectedAgentID) return false;
  if (isFleetMode()) return readyAgents().length > 0;
  return Boolean(agentOnline && engineReady);
};

const syncDeployToggleVisibility = () => {
  if (!deployToggle) return;
  deployToggle.hidden = !canDeployNow();
};

const syncDetailAppSwitcher = () => {
  const wrap = document.querySelector("#detail-switcher-wrap");
  const select = document.querySelector("#detail-app-switcher");
  if (!wrap || !select) return;
  const inDetail = view === "detail" && lastApps.length > 1;
  wrap.hidden = !inDetail;
  if (!inDetail) return;
  select.replaceChildren();
  lastApps.forEach((item) => {
    const opt = document.createElement("option");
    opt.value = item.id;
    const name = item.meta?.display_name || item.name || item.id;
    const nodeSuffix = isFleetMode() && item.agent_id ? ` · ${agentDisplayName(agentByID(item.agent_id)) || item.agent_id}` : "";
    opt.textContent = `${name}${nodeSuffix}`;
    select.append(opt);
  });
  if (selectedAppID) select.value = selectedAppID;
};
document.querySelector("#detail-app-switcher")?.addEventListener("change", (event) => {
  const nextID = event.target.value;
  if (nextID && nextID !== selectedAppID && !busy) {
    showDetail(nextID, detailSection || "overview");
  }
});

const syncListPanel = () => {
  const hasApps = listNode && listNode.children.length > 0;
  const inDetail = view === "detail";
  const inApps = primarySection === "apps";
  if (!inApps && workspaceNode) workspaceNode.hidden = true;
  if (emptyNode) emptyNode.hidden = inDetail || !selectedAgentID || (!isFleetMode() && !engineReady) || hasApps;
  // Immersive full-width detail: hide the inventory list & header while inspecting an app.
  if (listPanel) listPanel.hidden = inDetail;
  if (detailPanel) detailPanel.hidden = !inDetail;
  if (detailIdle) detailIdle.hidden = inDetail || !selectedAgentID || hasApps;
  if (workspaceNode) workspaceNode.dataset.view = inDetail ? "detail" : "list";
  if (workspaceHead) workspaceHead.hidden = inDetail;
  if (inventoryChipsNode) inventoryChipsNode.hidden = !hasApps;
  const canOperate = canDeployNow();
  syncDeployToggleVisibility();
  if (diskCleanup) diskCleanup.hidden = !canOperate;
  syncDetailAppSwitcher();
  syncBatchUI();
  if (typeof syncAppsViewMode === "function") syncAppsViewMode(hasApps && document.querySelector("#app-no-results")?.hidden !== false);
};

const parsePublishedPorts = (compose) => {
  const ports = [];
  const seen = new Set();
  const mapping = /(?:^|[\s,[])(?:['"]?)(?:\d{1,3}(?:\.\d{1,3}){3}:)?(\d{1,5}):(\d{1,5})(?:\/[A-Za-z0-9]+)?(?:['"]?)/g;
  String(compose || "").split(/\r?\n/).forEach((line) => {
    const published = line.match(/published:\s*['"]?(\d{1,5})['"]?/);
    if (published) {
      const port = Number(published[1]);
      if (port > 0 && port <= 65535 && !seen.has(port)) {
        seen.add(port);
        ports.push(port);
      }
    }
    mapping.lastIndex = 0;
    const match = mapping.exec(line);
    if (match) {
      const port = Number(match[1]);
      if (port > 0 && port <= 65535 && !seen.has(port)) {
        seen.add(port);
        ports.push(port);
      }
    }
  });
  return ports;
};

const parseImage = (compose) => {
  const match = String(compose || "").match(/^\s*image:\s*['"]?([^\s'"]+)['"]?\s*$/m);
  return match ? match[1] : "";
};

const parseComposeScalar = (compose, key) => {
  const match = String(compose || "").match(new RegExp(`^\\s*${key}:\\s*['"]?([^\\s'"]+)['"]?\\s*$`, "m"));
  return match ? match[1] : "";
};

const parseComposeVolumes = (compose) => {
  const volumes = [];
  const seen = new Set();
  String(compose || "").split(/\r?\n/).forEach((line) => {
    const match = line.match(/^\s*-\s*['"]?([^:'"\s]+):([^:'"\s]+)(?::[^'"]+)?['"]?\s*$/);
    if (!match) return;
    const source = match[1];
    const target = match[2];
    if (/^\d+$/.test(source) && /^\d+$/.test(target)) return;
    const key = `${source}:${target}`;
    if (seen.has(key)) return;
    seen.add(key);
    volumes.push({ source, target });
  });
  return volumes;
};

const chip = (text) => {
  const node = document.createElement("span");
  node.className = "chip";
  node.textContent = text;
  return node;
};

const appPorts = (app) => (Array.isArray(app.ports) && app.ports.length ? app.ports : parsePublishedPorts(app.compose));
const appVersion = (app) => app.version || parseImage(app.compose) || "未解析镜像";

const splitImage = (value) => {
  const text = String(value || "");
  const at = text.indexOf("@sha256:");
  if (at > 0) return { name: text.slice(0, at), digest: text.slice(at + 8) };
  return { name: text, digest: "" };
};

const shortVersion = (value) => {
  const parts = splitImage(value);
  if (parts.digest) {
    const short = parts.digest.slice(0, 12);
    return `${parts.name}@${short}${parts.digest.length > 12 ? "…" : ""}`;
  }
  if (parts.name.length > 36) return `${parts.name.slice(0, 34)}…`;
  return parts.name;
};

const cardImage = (value) => {
  const name = splitImage(value).name;
  if (!name || name === "未解析镜像") return "";
  if (name.length > 42) return `${name.slice(0, 40)}…`;
  return name;
};

const appendAppChips = (chips, app, options = {}) => {
  if (!options.omitStatus && app.status && app.status !== "有新版本") {
    const statusChip = chip(app.status);
    statusChip.className = "chip app-status";
    statusChip.dataset.status = app.status;
    chips.append(statusChip);
  }
  if (app.notice === "有新版本" || app.status === "有新版本") {
    const noticeChip = chip("有新版本");
    noticeChip.className = "chip app-status-update";
    chips.append(noticeChip);
  }
  const version = appVersion(app);
  const versionChip = chip(shortVersion(version));
  versionChip.className = "chip app-version";
  versionChip.title = version;
  chips.append(versionChip);
  const ports = appPorts(app);
  if (ports.length) ports.forEach((port) => chips.append(chip(`:${port}`)));
  else chips.append(chip("无发布端口"));
};

const copyText = async (text) => {
  const value = String(text || "");
  if (!value) return;
  if (navigator.clipboard && navigator.clipboard.writeText) {
    await navigator.clipboard.writeText(value);
  } else {
    throw new Error("当前环境无法复制");
  }
  showStatus("已复制。", false);
};

const copyIconButton = (value, label, className = "ui-btn ui-btn--ghost ui-btn--icon ui-btn--sm") => {
  const button = document.createElement("button");
  button.type = "button";
  button.className = className;
  button.title = `复制${label}`;
  button.setAttribute("aria-label", `复制${label}`);
  button.append(iconNode("copy"));
  button.addEventListener("click", (event) => {
    event.stopPropagation();
    copyText(value).catch((error) => showStatus(error.message, true));
  });
  return button;
};

const postAppAction = async (app, action, body = {}) => {
  const path = `api/apps/${encodeURIComponent(app.id)}/${action}`;
  const updateImages = action === "rollback" || (action === "update" && body.services?.length > 0);
  let payload = await sendPluginJSON(updateImages ? `${path}?async=1` : path, body);
  if (updateImages && payload.update_job) {
    const statusPath = `${path}?job=${encodeURIComponent(payload.update_job)}`;
    const deadline = Date.now() + 210_000;
    showStatus(action === "rollback" ? `正在回滚应用 ${app.id} 的镜像…` : `正在更新应用 ${app.id} 的镜像…`, false);
    while (payload.update_job && Date.now() < deadline) {
      await new Promise((resolve) => setTimeout(resolve, 1500));
      try {
        payload = await sendPluginJSON(statusPath, {});
      } catch (error) {
        if (!(error instanceof TypeError) && (error.hasMessage || ![502, 503, 504].includes(error.status))) throw error;
      }
    }
    if (payload.update_job) throw new Error("暂未收到镜像更新结果，请刷新应用详情查看状态。");
  }
  closeCreate();
  if (action === "delete" && selectedAppID === app.id) await leaveDetail({ force: true });
  try {
    if (await renderWorkspace() === false) throw new Error("节点或详情未能刷新");
    return { payload };
  } catch (error) {
    return { payload, refreshError: error.message };
  }
};
const reportActionResult = (result, message) => {
  if (!result) return;
  if (result.refreshError) showStatus(`${message}但页面刷新失败：${result.refreshError}`, true, "partial");
  else showStatus(message, false);
};
const postAppActionWithRisk = async (app, action, body = {}) => {
  let next = { ...body };
  for (let attempt = 0; attempt < 3; attempt += 1) {
    try {
      return await postAppAction(app, action, next);
    } catch (error) {
      if (action !== "update" || !requiresRiskConfirm(error.preview)) throw error;
      const digest = error.preview?.digest;
      if (!digest || digest === next.confirm) throw new Error("风险确认已失效，请重新打开版本操作。");
      if (attempt === 2) throw new Error("风险摘要持续变化，请刷新应用后重新确认。");
      if (!(await confirmComposeRisk(error.preview, app))) return null;
      next = { ...body, confirm: digest };
    }
  }
  throw new Error("风险摘要持续变化，请刷新应用后重新确认。");
};
const saveServicePolicy = (app, service) => runAppAction(app, { id: "service-policy", label: "管理版本策略", service });

const MAX_WORKSPACE_FILE_BYTES = 1048576;
const MAX_WORKSPACE_BINARY_BYTES = 32 * 1024 * 1024;
const WORKSPACE_TRANSFER_CHUNK_BYTES = 512 * 1024;
const workspacePathError = "只能使用应用工作区内的相对路径";

const relativeWorkspacePath = (value) => {
  const path = String(value || "").trim().replace(/\\/g, "/");
  if (!path || path.includes("..")) return "";
  if (path.startsWith("/") || path.startsWith("~")) return "";
  if (/^[a-zA-Z]:\//.test(path)) return "";
  return path;
};

const joinWorkspacePath = (dir, name) => {
  const leaf = String(name || "").trim().replace(/\\/g, "/");
  if (!leaf || leaf.includes("/") || leaf.includes("..") || leaf === ".") return "";
  const base = relativeWorkspacePath(dir);
  if (!base || base === ".") return leaf;
  return `${base}/${leaf}`;
};

const parentWorkspacePath = (path) => {
  const relative = relativeWorkspacePath(path);
  if (!relative || relative === ".") return ".";
  const index = relative.lastIndexOf("/");
  if (index <= 0) return ".";
  return relative.slice(0, index);
};

const looksLikeText = (value) => {
  if (typeof value !== "string" || value.includes("\u0000")) return false;
  let bad = 0;
  const limit = Math.min(value.length, 4096);
  for (let i = 0; i < limit; i += 1) {
    const code = value.charCodeAt(i);
    if (code < 9 || (code > 13 && code < 32) || code === 127) bad += 1;
  }
  return bad < 8;
};

const downloadTextFile = (filename, content) => {
  const blob = new Blob([content], { type: "text/plain;charset=utf-8" });
  const url = URL.createObjectURL(blob);
  const link = document.createElement("a");
  link.href = url;
  link.download = filename || "file.txt";
  link.click();
  URL.revokeObjectURL(url);
};

const downloadBlobFile = (filename, blob) => {
  const url = URL.createObjectURL(blob);
  const link = document.createElement("a");
  link.href = url;
  link.download = filename || "download";
  link.click();
  setTimeout(() => URL.revokeObjectURL(url), 1000);
};

const bytesToBase64 = (bytes) => {
  const slice = 0x8000;
  let binary = "";
  for (let i = 0; i < bytes.length; i += slice) {
    binary += String.fromCharCode(...bytes.subarray(i, Math.min(i + slice, bytes.length)));
  }
  return btoa(binary);
};

const sha256Hex = async (buffer) => {
  if (!globalThis.crypto?.subtle?.digest) return "";
  try {
    const digest = await crypto.subtle.digest("SHA-256", buffer);
    return Array.from(new Uint8Array(digest), (byte) => byte.toString(16).padStart(2, "0")).join("");
  } catch (_error) {
    return "";
  }
};

const formatFileSize = (size) => {
  const value = Number(size);
  if (!Number.isFinite(value) || value < 0) return "";
  if (value < 1024) return `${value} B`;
  if (value < 1024 ** 2) return `${(value / 1024).toFixed(1)} KiB`;
  return `${(value / 1024 ** 2).toFixed(1)} MiB`;
};

const formatFileTime = (value) => {
  const ts = parseAgentTime(value);
  if (!ts) return "";
  const date = new Date(ts);
  const pad = (num) => String(num).padStart(2, "0");
  return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())} ${pad(date.getHours())}:${pad(date.getMinutes())}`;
};

const editorLangFor = (name) => {
  const lower = String(name || "").toLowerCase();
  const base = lower.split("/").pop() || lower;
  if (base.endsWith(".yml") || base.endsWith(".yaml")) return "yaml";
  if (base === ".env" || base.endsWith(".env") || base.includes(".env.")) return "env";
  if (base.endsWith(".json")) return "json";
  if (base.endsWith(".ini") || base.endsWith(".conf") || base.endsWith(".cfg") || base.endsWith(".toml")) return "ini";
  if (base.endsWith(".sh") || base.endsWith(".bash") || base.endsWith(".zsh")) return "shell";
  if (base.endsWith(".md") || base.endsWith(".markdown")) return "markdown";
  return "text";
};

const postAppFiles = async (app, body, options = {}) => {
  const path = relativeWorkspacePath(body.path);
  if (!path) throw new Error(workspacePathError);
  const payload = { action: body.action, path };
  if (Object.prototype.hasOwnProperty.call(body, "target")) {
    const target = relativeWorkspacePath(body.target);
    if (!target || target === ".") throw new Error(workspacePathError);
    payload.target = target;
  }
  if (Object.prototype.hasOwnProperty.call(body, "content")) payload.content = body.content;
  if (Object.prototype.hasOwnProperty.call(body, "upload_id")) payload.upload_id = body.upload_id;
  if (Object.prototype.hasOwnProperty.call(body, "size")) payload.size = body.size;
  if (Object.prototype.hasOwnProperty.call(body, "offset")) payload.offset = body.offset;
  if (Object.prototype.hasOwnProperty.call(body, "data")) payload.data = body.data;
  if (Object.prototype.hasOwnProperty.call(body, "sha256") && body.sha256) payload.sha256 = body.sha256;
  return sendPluginJSON(`api/apps/${encodeURIComponent(app.id)}/files`, payload, options);
};

const makeAbortError = () => {
  const error = new Error("Aborted");
  error.name = "AbortError";
  return error;
};

const sleepWithAbort = (ms, signal) => new Promise((resolve, reject) => {
  if (signal?.aborted) { reject(makeAbortError()); return; }
  const timer = setTimeout(() => {
    if (signal) signal.removeEventListener("abort", onAbort);
    resolve();
  }, ms);
  const onAbort = () => {
    clearTimeout(timer);
    reject(makeAbortError());
  };
  if (signal) signal.addEventListener("abort", onAbort, { once: true });
});

const isTransientTransferError = (err) => {
  if (!err || err.name === "AbortError" || err.cancelled) return false;
  const status = Number(err.status || 0);
  return status === 0 || status === 408 || status === 429 || status >= 500;
};

const downloadWorkspaceFile = async (app, path, filename, onProgress, options = {}) => {
  const relative = relativeWorkspacePath(path);
  if (!relative || relative === ".") throw new Error(workspacePathError);
  const { signal } = options;
  if (signal?.aborted) throw makeAbortError();
  let response = null;
  let lastErr = null;
  for (let attempt = 0; attempt <= 2; attempt += 1) {
    try {
      response = await fetch(`api/apps/${encodeURIComponent(app.id)}/files/download`, {
        method: "POST",
        credentials: "same-origin",
        headers: {
          ...panelAuthHeaders(),
          "X-NRE-Operation-Key": newOperationKey(),
        },
        body: JSON.stringify({ path: relative }),
        ...(signal ? { signal } : {}),
      });
      if (response.ok || (response.status >= 400 && response.status < 500 && response.status !== 408 && response.status !== 429)) {
        break;
      }
      lastErr = Object.assign(new Error("下载文件失败"), { status: response.status });
      if (attempt < 2) await sleepWithAbort(600 * (attempt + 1), signal);
    } catch (err) {
      if (err?.name === "AbortError") throw err;
      lastErr = err;
      if (attempt < 2) await sleepWithAbort(600 * (attempt + 1), signal);
      else throw err;
    }
  }
  if (!response) throw lastErr || new Error("下载文件失败");
  if (!response.ok) {
    const payload = await response.json().catch(() => ({}));
    throw new Error(payload.error || payload.message || "下载文件失败");
  }
  const total = Number(response.headers.get("Content-Length") || 0);
  if (response.body && typeof response.body.getReader === "function") {
    const reader = response.body.getReader();
    const onAbort = () => { reader.cancel().catch(() => {}); };
    if (signal) signal.addEventListener("abort", onAbort, { once: true });
    const chunks = [];
    let received = 0;
    try {
      while (true) {
        if (signal?.aborted) throw makeAbortError();
        const { done, value } = await reader.read();
        if (signal?.aborted) throw makeAbortError();
        if (done) break;
        if (value) {
          chunks.push(value);
          received += value.byteLength;
          if (typeof onProgress === "function") onProgress(received, total);
        }
      }
    } finally {
      if (signal) signal.removeEventListener("abort", onAbort);
    }
    if (signal?.aborted) throw makeAbortError();
    downloadBlobFile(filename || relative.split("/").pop(), new Blob(chunks, { type: "application/octet-stream" }));
    return;
  }
  const blob = await response.blob();
  if (signal?.aborted) throw makeAbortError();
  downloadBlobFile(filename || relative.split("/").pop(), blob);
};

const mountAppFiles = () => {
  const template = document.querySelector("#app-files-template");
  if (!template || !filesPanel) {
    return {
      bind() {},
      unbind() {},
      confirmLeave: () => true,
      discard() {},
    };
  }
  if (!filesPanel.querySelector(".app-files")) {
    filesPanel.replaceChildren(template.content.cloneNode(true));
  }
  const section = filesPanel.querySelector(".app-files") || filesPanel;
  const filesStatus = section.querySelector("#files-status");
  const setFilesStatus = (message, state = "ready") => {
    if (!filesStatus) return;
    filesStatus.textContent = message; filesStatus.hidden = !message; filesStatus.dataset.state = state;
    filesStatus.setAttribute("role", state === "failed" ? "alert" : "status");
  };
  const fileError = (message) => { setFilesStatus(message, "failed"); showStatus(message, true); };
  const dialogError = (dialog, message) => {
    const feedback = dialog?.querySelector("[data-dialog-feedback]");
    if (feedback) { feedback.hidden = false; feedback.textContent = message; feedback.dataset.state = "failed"; }
  };
  const mountsEl = section.querySelector("#files-mounts");
  const browser = section.querySelector("#files-browser") || section.querySelector(".files-browser");
  const dropOverlay = section.querySelector("#files-drop-overlay");
  const breadcrumb = section.querySelector("#files-breadcrumb") || section.querySelector(".files-breadcrumb");
  const upBtn = section.querySelector("#files-up");
  const searchEl = section.querySelector("#files-search");
  const transfersEl = section.querySelector("#files-transfers");
  const listEl = section.querySelector("#files-list") || section.querySelector(".files-list");
  const emptyEl = section.querySelector(".files-empty");
  const noMatchEl = section.querySelector("#files-no-match");
  const mkdirBtn = section.querySelector("#files-mkdir");
  const mkdirDialog = section.querySelector("#files-mkdir-dialog");
  const mkdirForm = section.querySelector("#files-mkdir-form");
  const mkdirName = section.querySelector("#files-mkdir-name");
  const newName = section.querySelector("#files-new-name");
  const newTextBtn = section.querySelector("#files-new-text");
  const newDialog = section.querySelector("#files-new-dialog");
  const newForm = section.querySelector("#files-new-form");
  const renameDialog = section.querySelector("#files-rename-dialog");
  const renameForm = section.querySelector("#files-rename-form");
  const renameTargetInput = section.querySelector("#files-rename-target");
  const uploadBtn = section.querySelector("#files-upload");
  const uploadInput = section.querySelector("[data-files-input]");
  const editor = section.querySelector("#files-editor") || section.querySelector(".files-editor");
  const editorName = section.querySelector("#files-editor-name");
  const dirtyMark = section.querySelector("#files-dirty") || section.querySelector(".files-dirty");
  const expandBtn = section.querySelector("#files-editor-expand");
  const editorDownloadBtn = section.querySelector("#files-editor-download");
  const closeBtn = section.querySelector("#files-editor-close");
  const textPane = section.querySelector("#files-text-pane");
  const editorInput = editor ? editor.querySelector("textarea") : null;
  const editorMeta = section.querySelector("#files-editor-meta");
  const saveBtn = section.querySelector("#files-save");
  const binaryCard = section.querySelector("#files-binary-card");
  const binaryBadge = section.querySelector("#files-binary-badge");
  const binaryMeta = section.querySelector("#files-binary-meta");
  const binaryDownloadBtn = section.querySelector("#files-binary-download");
  const binaryReplaceBtn = section.querySelector("#files-binary-replace");
  const binaryReplaceInput = section.querySelector("[data-files-replace-input]");
  const binaryRenameBtn = section.querySelector("#files-binary-rename");
  const binaryDeleteBtn = section.querySelector("#files-binary-delete");
  if (editorInput) mountCodeEditor(editorInput);

  let app = null;
  let currentPath = ".";
  let currentEntries = [];
  let selectedPath = "";
  let selectedName = "";
  let selectedDir = false;
  // The editor owns the path it opened, so switching files never writes one
  // file's draft into another path.
  let editorPath = "";
  let editorLabel = "";
  let editorMode = "none";
  let editorExpanded = false;
  let fileReadSequence = 0;
  let fileListSequence = 0;
  let boundOwner = "";
  let bindingVersion = 0;
  let listingSnapshot = null;
  let selectedOwner = "";
  let selectedBinding = 0;
  let activeTransfers = [];
  let transferSeq = 0;
  let dragDepth = 0;
  const namedTargets = new WeakMap();
  const ownerKey = (value) => value ? `${value.agent_id}/${value.id}` : "";
  const bindingCurrent = (owner = boundOwner, version = bindingVersion) => !!owner
    && owner === boundOwner && owner === ownerKey(app) && version === bindingVersion
    && (isFleetMode() || app.agent_id === selectedAgentID)
    && Boolean(detailApp && app.id === detailApp.id && app.agent_id === detailApp.agent_id)
    && app.id === selectedAppID && view === "detail" && detailSection === "files";
  const filesWritable = (owner = boundOwner, version = bindingVersion) => bindingCurrent(owner, version)
    && (!isFleetMode() || isAppNodeReady(app));
  const selectionCurrent = () => bindingCurrent(selectedOwner, selectedBinding);
  const snapshotCurrent = (snapshot) => snapshot && snapshot === listingSnapshot && bindingCurrent(snapshot.owner, snapshot.binding);

  const setDirty = (next) => {
    filesDirty = Boolean(next);
    if (dirtyMark) dirtyMark.hidden = !filesDirty;
  };

  const setExpanded = (next) => {
    editorExpanded = Boolean(next);
    section.classList.toggle("app-files--expanded", editorExpanded);
    if (expandBtn) expandBtn.setAttribute("aria-pressed", String(editorExpanded));
  };

  const paintSelection = () => {
    if (!listEl) return;
    listEl.querySelectorAll("li").forEach((item) => {
      item.setAttribute("aria-selected", item.dataset.path === selectedPath ? "true" : "false");
    });
  };

  syncSelectionActions = () => {
    const canEdit = bindingCurrent();
    const canWrite = filesWritable();
    const offlineTip = app && isFleetMode() && !isAppNodeReady(app) ? "目标节点离线或未就绪，写操作已禁用" : "";
    if (editorDownloadBtn) editorDownloadBtn.disabled = busy || !canEdit || !editorPath;
    [mkdirBtn, newTextBtn, uploadBtn, saveBtn, binaryReplaceBtn, binaryRenameBtn, binaryDeleteBtn].forEach((btn) => {
      if (!btn) return;
      btn.disabled = busy || !canWrite;
      btn.title = offlineTip;
    });
    if (listEl) {
      listEl.querySelectorAll('[data-file-action="rename"], [data-file-action="delete"]').forEach((btn) => {
        btn.disabled = busy || !canWrite;
        if (offlineTip) btn.title = offlineTip;
      });
    }
  };

  const hideEditor = () => {
    const focusInside = Boolean(editor && editor.contains(document.activeElement));
    fileDraft?.touch();
    filesEditorOpen = false;
    editorMode = "none";
    editorPath = "";
    editorLabel = "";
    setDirty(false);
    setExpanded(false);
    if (editor) editor.hidden = true;
    if (textPane) textPane.hidden = false;
    if (binaryCard) binaryCard.hidden = true;
    if (editorInput) editorInput.value = "";
    if (browser) browser.hidden = false;
    if (editorName) editorName.textContent = "";
    syncSelectionActions();
    if (focusInside) browser?.focus?.();
  };

  fileDraft = makeDraft(() => (editorMode === "text" ? (editorInput?.value || "") : ""), (value) => {
    if (editorInput) editorInput.value = value || "";
    hideEditor();
  });

  const confirmLeaveDraft = async () => {
    if (editorMode === "text" && !(await confirmDiscardDrafts(["file"]))) return false;
    if (filesEditorOpen) hideEditor();
    return true;
  };

  const confirmLeave = async () => {
    if (activeTransfers.some((item) => item.state === "running")) {
      const ok = await askConfirm({
        title: "文件传输正在进行",
        body: "仍有文件正在上传或下载。离开会中止未完成的传输并清理临时文件。",
        confirm: "中止并离开",
        cancel: "继续等待",
        danger: true,
      });
      if (!ok) return false;
      abortAllTransfers();
    }
    return confirmLeaveDraft();
  };

  const selectEntry = (path, name, isDir, owner = boundOwner, binding = bindingVersion) => {
    if (path && (busy || !bindingCurrent(owner, binding))) return;
    selectedPath = path;
    selectedName = name;
    selectedDir = isDir;
    selectedOwner = path ? owner : "";
    selectedBinding = binding;
    paintSelection();
    syncSelectionActions();
  };

  const setEditorLang = (name) => {
    const wrap = editorInput && editorInput.closest(".code-editor");
    if (!wrap) return;
    wrap.dataset.lang = editorLangFor(name);
  };

  const showEditor = (path, name, content, meta = {}) => {
    filesEditorOpen = true;
    editorMode = "text";
    fileDraft.capture(content);
    setDirty(false);
    editorPath = path;
    editorLabel = name;
    selectEntry(path, name, false);
    if (browser) browser.hidden = false;
    if (editor) editor.hidden = false;
    if (textPane) textPane.hidden = false;
    if (binaryCard) binaryCard.hidden = true;
    if (editorName) editorName.textContent = path;
    if (editorDownloadBtn) editorDownloadBtn.hidden = false;
    if (expandBtn) expandBtn.hidden = false;
    if (editorMeta) {
      const bits = [];
      if (meta.size != null) bits.push(formatFileSize(meta.size));
      if (meta.mod_time) bits.push(`更新于 ${formatFileTime(meta.mod_time)}`);
      bits.push("Ctrl / ⌘ + S 保存");
      editorMeta.textContent = bits.filter(Boolean).join(" · ");
    }
    if (editorInput) {
      editorInput.hidden = false;
      editorInput.value = content;
      setEditorLang(name);
      paintCodeEditor(editorInput);
      editorInput.focus();
    }
    if (saveBtn) saveBtn.hidden = false;
    if (editor && window.matchMedia("(max-width: 1024px)").matches && typeof editor.scrollIntoView === "function") {
      editor.scrollIntoView({ block: "nearest" });
    }
  };

  const showBinaryCard = (path, name, payload) => {
    filesEditorOpen = true;
    editorMode = "binary";
    fileDraft.capture("");
    setDirty(false);
    setExpanded(false);
    editorPath = path;
    editorLabel = name;
    selectEntry(path, name, false);
    if (browser) browser.hidden = false;
    if (editor) editor.hidden = false;
    if (textPane) textPane.hidden = true;
    if (binaryCard) binaryCard.hidden = false;
    if (editorName) editorName.textContent = path;
    if (editorDownloadBtn) editorDownloadBtn.hidden = true;
    if (expandBtn) expandBtn.hidden = true;
    if (binaryBadge) {
      binaryBadge.textContent = payload.too_large ? "大文件（> 1MiB）" : "二进制文件";
      binaryBadge.className = payload.too_large
        ? "ui-badge ui-badge--warning ui-badge--plain"
        : "ui-badge ui-badge--info ui-badge--plain";
    }
    if (binaryMeta) {
      binaryMeta.replaceChildren();
      const addMeta = (label, value, key = "") => {
        if (!value) return;
        const dt = document.createElement("dt");
        dt.textContent = label;
        const dd = document.createElement("dd");
        if (key) dd.dataset.binaryMeta = key;
        dd.textContent = value;
        binaryMeta.append(dt, dd);
      };
      addMeta("路径", path, "path");
      addMeta("大小", payload.size != null ? formatFileSize(payload.size) : "未知", "size");
      if (payload.mod_time) addMeta("修改时间", formatFileTime(payload.mod_time), "mod_time");
    }
    if (editor && window.matchMedia("(max-width: 1024px)").matches && typeof editor.scrollIntoView === "function") {
      editor.scrollIntoView({ block: "nearest" });
    }
  };

  const renderMounts = () => {
    if (!mountsEl) return;
    const mounts = Array.isArray(app?.mounts) ? app.mounts : [];
    if (!mounts.length) {
      mountsEl.hidden = true;
      mountsEl.replaceChildren();
      return;
    }
    mountsEl.replaceChildren();
    const label = document.createElement("span");
    label.className = "files-mounts__label";
    label.append(iconNode("layers"), document.createTextNode("Compose 挂载"));
    mountsEl.append(label);
    mounts.forEach((mount) => {
      const kind = String(mount.kind || "").trim();
      const source = String(mount.source || "").trim();
      const target = String(mount.target || "").trim();
      const service = String(mount.service || "").trim();
      if (kind === "relative") {
        const wsPath = relativeWorkspacePath(mount.workspace_path || source.replace(/^\.\//, "")) || ".";
        const button = document.createElement("button");
        button.type = "button";
        button.className = "files-mount-chip files-mount-chip--relative";
        button.dataset.mountPath = wsPath;
        const active = wsPath !== "." && (currentPath === wsPath || currentPath.startsWith(`${wsPath}/`));
        if (active) button.setAttribute("aria-current", "true");
        button.title = `${service ? `服务 ${service} · ` : ""}${source}${target ? ` → ${target}` : ""}（点击直达工作区路径）`;
        const pathSpan = document.createElement("span");
        pathSpan.className = "files-mount-chip__path";
        pathSpan.textContent = target ? `${source} → ${target}` : source;
        button.append(iconNode("folder"), pathSpan);
        button.addEventListener("click", () => {
          if (!busy && bindingCurrent()) jumpToMountPath(wsPath);
        });
        mountsEl.append(button);
      } else if (kind === "named") {
        const badge = document.createElement("span");
        badge.className = "files-mount-chip files-mount-chip--named";
        badge.title = `${service ? `服务 ${service} · ` : ""}Docker 命名卷 ${source}${target ? ` → ${target}` : ""}：不支持单文件浏览，会随应用整卷备份`;
        const pathSpan = document.createElement("span");
        pathSpan.className = "files-mount-chip__path";
        pathSpan.textContent = target ? `${source} → ${target}` : source;
        const tag = document.createElement("span");
        tag.className = "files-mount-chip__tag";
        tag.textContent = "命名卷";
        badge.append(iconNode("database"), pathSpan, tag);
        mountsEl.append(badge);
      } else if (kind === "host") {
        const badge = document.createElement("span");
        badge.className = "files-mount-chip files-mount-chip--host";
        badge.title = `${service ? `服务 ${service} · ` : ""}宿主机挂载 ${source}${target ? ` → ${target}` : ""}：位于工作区边界外，不在工作区浏览与备份范围内`;
        const pathSpan = document.createElement("span");
        pathSpan.className = "files-mount-chip__path";
        pathSpan.textContent = target ? `${source} → ${target}` : source;
        const tag = document.createElement("span");
        tag.className = "files-mount-chip__tag";
        tag.textContent = "宿主机路径";
        badge.append(iconNode("lock"), pathSpan, tag);
        mountsEl.append(badge);
      }
    });
    mountsEl.hidden = mountsEl.childElementCount <= 1;
  };

  const renderBreadcrumb = () => {
    if (upBtn) upBtn.hidden = currentPath === ".";
    if (!breadcrumb) return;
    breadcrumb.replaceChildren();
    const snapshot = listingSnapshot;
    const addCrumb = (label, path, current) => {
      if (current) {
        const currentNode = document.createElement("span");
        currentNode.textContent = label;
        currentNode.setAttribute("aria-current", "page");
        breadcrumb.append(currentNode);
        return;
      }
      const button = document.createElement("button");
      button.type = "button";
      button.className = "ui-btn ui-btn--ghost ui-btn--sm";
      button.textContent = label;
      button.addEventListener("click", () => { if (snapshotCurrent(snapshot)) requestList(path); });
      breadcrumb.append(button);
    };
    const parts = currentPath === "." ? [] : currentPath.split("/").filter(Boolean);
    addCrumb("工作区", ".", parts.length === 0);
    let acc = "";
    parts.forEach((part, index) => {
      const sep = document.createElement("span");
      sep.className = "files-sep";
      sep.textContent = "/";
      sep.setAttribute("aria-hidden", "true");
      breadcrumb.append(sep);
      acc = acc ? `${acc}/${part}` : part;
      addCrumb(part, acc, index === parts.length - 1);
    });
    renderMounts();
  };

  const openFile = async (path, name) => {
    if (!bindingCurrent()) return false;
    const owner = boundOwner;
    const binding = bindingVersion;
    if (filesEditorOpen && editorPath === path) return true;
    if (editorMode === "text" && !(await confirmLeaveDraft())) return false;
    if (!bindingCurrent(owner, binding)) return false;
    const relative = relativeWorkspacePath(path);
    if (!relative || relative === ".") {
      fileError(workspacePathError);
      return false;
    }
    const target = app;
    const navigation = navigationSnapshot();
    const revision = fileDraft.revision;
    const request = ++fileReadSequence;
    const current = () => bindingCurrent(owner, binding) && navigationCurrent(navigation) && app?.id === target.id
      && revision === fileDraft.revision && request === fileReadSequence;
    setFilesStatus(`正在读取文件 ${relative}…`, "loading");
    try {
      const payload = await postAppFiles(target, { action: "read", path: relative });
      if (!current()) return false;
      const label = name || relative.split("/").pop();
      if (payload.binary || payload.too_large) {
        showBinaryCard(relative, label, payload);
        setFilesStatus(`已打开 ${relative}`);
        return true;
      }
      const content = typeof payload.content === "string" ? payload.content : "";
      if (new TextEncoder().encode(content).length > MAX_WORKSPACE_FILE_BYTES) {
        showBinaryCard(relative, label, { ...payload, too_large: true });
        setFilesStatus(`已打开 ${relative}`);
        return true;
      }
      if (!looksLikeText(content)) {
        showBinaryCard(relative, label, { ...payload, binary: true });
        setFilesStatus(`已打开 ${relative}`);
        return true;
      }
      showEditor(relative, label, content, payload);
      setFilesStatus(`已打开 ${relative}`);
      showStatus("已打开工作区文件。", false);
      return true;
    } catch (error) {
      if (!current()) return false;
      fileError(`读取文件失败：${error.message}`);
      return false;
    }
  };

  const openEntry = async (path, name, owner, binding) => {
    if (busy || !bindingCurrent(owner, binding)) return;
    if (filesEditorOpen && editorPath === path) {
      selectEntry(path, name, false, owner, binding);
      return;
    }
    const previous = { path: selectedPath, name: selectedName, dir: selectedDir, owner: selectedOwner, binding: selectedBinding };
    selectEntry(path, name, false, owner, binding);
    if (await openFile(path, name)) return;
    if (filesEditorOpen && editorPath) selectEntry(editorPath, editorLabel, false, owner, binding);
    else selectEntry(previous.path, previous.name, previous.dir, previous.owner, previous.binding);
  };

  const openNewFile = async (path, name, target) => {
    if (!target || !bindingCurrent(target.owner, target.binding)) return false;
    if (!(await confirmLeaveDraft())) return false;
    if (!bindingCurrent(target.owner, target.binding)) return false;
    showEditor(path, name, "");
    return true;
  };

  const triggerDownload = async (path, name) => {
    if (!bindingCurrent()) return;
    const target = app;
    const owner = boundOwner;
    const binding = bindingVersion;
    const filename = name || path.split("/").pop();
    const controller = new AbortController();
    const item = {
      id: ++transferSeq,
      kind: "download",
      name: filename,
      path,
      state: "running",
      percent: 0,
      label: "下载 · 0 B",
      cancelled: false,
      controller,
    };
    activeTransfers.push(item);
    renderTransfers();
    setFilesStatus(`正在下载 ${filename}…`, "loading");
    try {
      await downloadWorkspaceFile(target, path, filename, (received, total) => {
        if (!bindingCurrent(owner, binding) || item.cancelled) return;
        const pct = total > 0 ? Math.min(99, Math.round((received / total) * 100)) : 50;
        item.percent = pct;
        item.label = total > 0
          ? `下载 · ${formatFileSize(received)} / ${formatFileSize(total)} · ${pct}%`
          : `下载 · ${formatFileSize(received)}`;
        renderTransfers();
        const pctText = total > 0 ? ` (${pct}%)` : "";
        setFilesStatus(`正在下载 ${filename} · ${formatFileSize(received)}${pctText}`, "loading");
      }, { signal: controller.signal });
      if (!bindingCurrent(owner, binding) || item.cancelled) return;
      item.state = "done";
      item.percent = 100;
      item.label = "下载完成";
      renderTransfers();
      setFilesStatus(`已下载 ${filename}`, "ready");
      showStatus(`已开始下载 ${filename}。`, false);
    } catch (error) {
      if (item.cancelled || error?.name === "AbortError") {
        item.state = "cancelled";
        item.label = "已取消下载";
        renderTransfers();
        if (bindingCurrent(owner, binding)) {
          setFilesStatus(`已取消下载 ${filename}`, "ready");
          showStatus(`已取消下载 ${filename}。`, false, "cancelled");
        }
      } else {
        item.state = "failed";
        item.label = error?.message || "下载失败";
        renderTransfers();
        if (bindingCurrent(owner, binding)) fileError(`下载失败：${error.message}`);
      }
    } finally {
      item.controller = null;
      const doneID = item.id;
      setTimeout(() => {
        activeTransfers = activeTransfers.filter((entry) => entry.id !== doneID || entry.state === "running" || entry.state === "failed");
        renderTransfers();
      }, 3500);
    }
  };

  const openRenameDialog = (path) => {
    if (busy || !filesWritable() || !renameDialog || typeof renameDialog.showModal !== "function") return;
    const relative = relativeWorkspacePath(path);
    if (!relative || relative === ".") return;
    namedTargets.set(renameDialog, { app, owner: boundOwner, binding: bindingVersion, path: relative });
    if (renameTargetInput) renameTargetInput.value = relative;
    const feedback = renameDialog.querySelector("[data-dialog-feedback]");
    if (feedback) { feedback.hidden = true; feedback.textContent = ""; }
    const copy = renameDialog.querySelector(".files-dialog-copy");
    if (copy) copy.textContent = `当前路径：${relative}。输入工作区内的目标相对路径即可重命名或移动。`;
    openDialog(renameDialog, renameTargetInput);
    if (renameTargetInput) {
      const slash = relative.lastIndexOf("/");
      renameTargetInput.setSelectionRange(slash + 1, relative.length);
    }
  };

  const renderEntries = () => {
    if (!listEl) return;
    const snapshot = listingSnapshot;
    const query = (searchEl?.value || "").trim().toLocaleLowerCase();
    const sorted = [...currentEntries].sort((left, right) => {
      if (Boolean(left.dir) !== Boolean(right.dir)) return left.dir ? -1 : 1;
      return String(left.name || left.path).localeCompare(String(right.name || right.path), undefined, { sensitivity: "base" });
    });
    const visible = query
      ? sorted.filter((entry) => String(entry.name || entry.path || "").toLocaleLowerCase().includes(query))
      : sorted;
    listEl.replaceChildren();
    let listed = 0;
    visible.forEach((entry) => {
      const entryPath = relativeWorkspacePath(entry.path || entry.name);
      if (!entryPath) return;
      listed += 1;
      const item = document.createElement("li");
      item.dataset.path = entryPath;
      item.dataset.kind = entry.dir ? "dir" : "file";
      item.setAttribute("aria-selected", selectedPath === entryPath ? "true" : "false");

      const nameWrap = document.createElement("div");
      nameWrap.className = "files-list-name";
      const kind = document.createElement("span");
      kind.className = "files-kind";
      kind.dataset.kind = entry.dir ? "dir" : "file";
      kind.append(iconNode(entry.dir ? "folder" : "file"));
      const open = document.createElement("button");
      open.type = "button";
      open.className = "files-name";
      open.title = entryPath;
      open.textContent = entry.dir ? `${entry.name || entryPath}/` : (entry.name || entryPath);
      open.addEventListener("click", (event) => {
        event.stopPropagation();
        if (!snapshotCurrent(snapshot)) return;
        if (entry.dir) requestList(entryPath);
        else openEntry(entryPath, entry.name || entryPath, snapshot.owner, snapshot.binding);
      });
      nameWrap.append(kind, open);
      item.append(nameWrap);

      const meta = document.createElement("div");
      meta.className = "files-meta";
      if (!entry.dir && entry.size != null) {
        const size = document.createElement("span");
        size.className = "files-size";
        size.textContent = formatFileSize(entry.size);
        meta.append(size);
      }
      if (entry.mod_time) {
        const mtime = document.createElement("span");
        mtime.className = "files-mtime";
        mtime.textContent = formatFileTime(entry.mod_time);
        meta.append(mtime);
      }
      if (meta.childNodes.length) item.append(meta);

      const actions = document.createElement("div");
      actions.className = "files-row-actions";
      const rowWritable = filesWritable();
      const offlineTip = app && isFleetMode() && !isAppNodeReady(app) ? "目标节点离线或未就绪，写操作已禁用" : "";
      const renameBtn = document.createElement("button");
      renameBtn.type = "button";
      renameBtn.className = "ui-btn ui-btn--ghost ui-btn--icon ui-btn--sm";
      renameBtn.dataset.fileAction = "rename";
      renameBtn.title = offlineTip || "重命名 / 移动";
      renameBtn.disabled = busy || !rowWritable;
      renameBtn.setAttribute("aria-label", `重命名 ${entry.name || entryPath}`);
      renameBtn.append(iconNode("edit"));
      renameBtn.addEventListener("click", (event) => {
        event.stopPropagation();
        if (!snapshotCurrent(snapshot) || !filesWritable() || busy) return;
        openRenameDialog(entryPath);
      });
      actions.append(renameBtn);

      if (!entry.dir) {
        const dlBtn = document.createElement("button");
        dlBtn.type = "button";
        dlBtn.className = "ui-btn ui-btn--ghost ui-btn--icon ui-btn--sm";
        dlBtn.dataset.fileAction = "download";
        dlBtn.title = "下载";
        dlBtn.setAttribute("aria-label", `下载 ${entry.name || entryPath}`);
        dlBtn.append(iconNode("download"));
        dlBtn.addEventListener("click", (event) => {
          event.stopPropagation();
          if (!snapshotCurrent(snapshot) || busy) return;
          triggerDownload(entryPath, entry.name || entryPath);
        });
        actions.append(dlBtn);
      }

      const delBtn = document.createElement("button");
      delBtn.type = "button";
      delBtn.className = "ui-btn ui-btn--ghost ui-btn--icon ui-btn--sm";
      delBtn.dataset.fileAction = "delete";
      delBtn.title = offlineTip || "删除";
      delBtn.disabled = busy || !rowWritable;
      delBtn.setAttribute("aria-label", `删除 ${entry.name || entryPath}`);
      delBtn.append(iconNode("trash"));
      delBtn.addEventListener("click", (event) => {
        event.stopPropagation();
        if (!snapshotCurrent(snapshot) || busy) return;
        selectEntry(entryPath, entry.name || entryPath, Boolean(entry.dir), snapshot.owner, snapshot.binding);
        removePath(entryPath, entry.name || entryPath);
      });
      actions.append(delBtn);

      item.append(actions);
      item.addEventListener("click", (event) => {
        if (event.target.closest(".files-row-actions")) return;
        if (!snapshotCurrent(snapshot)) return;
        if (entry.dir) requestList(entryPath);
        else openEntry(entryPath, entry.name || entryPath, snapshot.owner, snapshot.binding);
      });
      listEl.append(item);
    });
    if (emptyEl) emptyEl.hidden = currentEntries.length !== 0;
    if (noMatchEl) noMatchEl.hidden = currentEntries.length === 0 || listed !== 0;
  };

  const loadList = async (path, options = {}) => {
    if (!bindingCurrent()) return false;
    const relative = relativeWorkspacePath(path);
    if (!relative) {
      fileError(workspacePathError);
      return false;
    }
    const target = app;
    const owner = boundOwner;
    const binding = bindingVersion;
    const context = contextSnapshot();
    const request = ++fileListSequence;
    setFilesStatus(`正在读取目录 ${relative}…`, "loading");
    const current = () => bindingCurrent(owner, binding) && contextCurrent(context) && selectedAppID === target.id
      && view === "detail" && request === fileListSequence;
    try {
      const payload = await postAppFiles(target, { action: "list", path: relative });
      if (!current()) return false;
      currentPath = relativeWorkspacePath(payload.path) || relative;
      listingSnapshot = { owner, binding, path: currentPath };
      currentEntries = Array.isArray(payload.entries) ? payload.entries : [];
      if (searchEl && options.clearSearch !== false && currentPath !== path) searchEl.value = "";
      if (!filesEditorOpen) {
        const visible = currentEntries.some((entry) => relativeWorkspacePath(entry.path || entry.name) === selectedPath);
        if (!visible) selectEntry("", "", false);
      }
      renderBreadcrumb();
      if (listEl) listEl.dataset.stale = "false";
      renderEntries();
      const total = currentEntries.length;
      setFilesStatus(total ? `目录已读取 · ${total} 项` : "此目录为空", total ? "ready" : "empty");
      return true;
    } catch (error) {
      if (!current()) return false;
      if (options.fallbackFileIfNotDir && /不是目录/.test(error.message || "")) {
        const parent = parentWorkspacePath(relative);
        await loadList(parent);
        if (bindingCurrent(owner, binding)) {
          await openEntry(relative, relative.split("/").pop(), owner, binding);
        }
        return true;
      }
      const retained = snapshotCurrent(listingSnapshot);
      if (listEl) {
        if (!retained) { currentEntries = []; listEl.replaceChildren(); }
        listEl.dataset.stale = String(!!retained);
      }
      if (emptyEl) emptyEl.hidden = true;
      if (noMatchEl) noMatchEl.hidden = true;
      fileError(`目录 ${relative} 读取失败。${retained ? `显示该应用上次读取的 ${currentPath}。` : "未获得该应用的目录快照。"}${error.message}`);
      return false;
    }
  };

  const jumpToMountPath = async (mountPath) => {
    const owner = boundOwner;
    const binding = bindingVersion;
    if (!bindingCurrent(owner, binding)) return;
    if (!(await confirmLeaveDraft())) return;
    if (!bindingCurrent(owner, binding)) return;
    fileReadSequence += 1;
    if (searchEl) searchEl.value = "";
    loadList(mountPath, { fallbackFileIfNotDir: true });
  };

  const requestList = async (path) => {
    const owner = boundOwner;
    const binding = bindingVersion;
    if (!bindingCurrent(owner, binding)) return;
    if (!(await confirmLeaveDraft())) return;
    if (!bindingCurrent(owner, binding)) return;
    fileReadSequence += 1;
    if (searchEl) searchEl.value = "";
    loadList(path);
  };

  const removePath = async (path, name) => {
    if (busy || !filesWritable()) return;
    const relative = relativeWorkspacePath(path);
    if (!relative || relative === ".") { fileError(relative === "." ? "不能删除应用工作区根目录" : workspacePathError); return; }
    const target = app;
    setBusy(true);
    try {
      if (!(await askConfirm({
        title: "删除工作区文件",
        body: `节点 ${agentDisplayName(effectiveAgentFor(target)) || target.agent_id || ""} · 应用 ${target.id}\n确认删除 ${name || relative}？路径：${relative}。取消不会更改工作区。`,
        confirm: "删除", cancel: "取消", danger: true,
      }))) { showStatus("已取消，工作区未更改。", false); return; }
      await postAppFiles(target, { action: "delete", path: relative });
      if (selectedPath === relative || editorPath === relative || editorPath.startsWith(`${relative}/`)) hideEditor();
      showStatus("已删除工作区文件。", false);
      if (await loadList(currentPath, { clearSearch: false }) === false) showStatus("文件已删除，但目录刷新失败。", true, "partial");
    } catch (error) { fileError(error.message); }
    finally { setBusy(false); }
  };

  const renderTransfers = () => {
    if (!transfersEl) return;
    if (!activeTransfers.length) {
      transfersEl.hidden = true;
      transfersEl.replaceChildren();
      return;
    }
    transfersEl.hidden = false;
    transfersEl.replaceChildren();
    activeTransfers.forEach((item) => {
      const row = document.createElement("div");
      row.className = "files-transfer";
      row.dataset.state = item.state;
      const top = document.createElement("div");
      top.className = "files-transfer__top";
      const nameNode = document.createElement("span");
      nameNode.className = "files-transfer__name";
      nameNode.textContent = item.name;
      nameNode.title = item.path;
      const stat = document.createElement("span");
      stat.className = "files-transfer__stat";
      stat.textContent = item.label;
      top.append(nameNode, stat);
      if (item.state === "running") {
        const cancelBtn = document.createElement("button");
        cancelBtn.type = "button";
        cancelBtn.className = "ui-btn ui-btn--ghost ui-btn--sm";
        cancelBtn.textContent = "取消";
        cancelBtn.addEventListener("click", () => {
          item.cancelled = true;
          item.controller?.abort();
        });
        top.append(cancelBtn);
      }
      const bar = document.createElement("div");
      bar.className = "files-transfer__bar";
      const fill = document.createElement("div");
      fill.className = "files-transfer__fill";
      fill.style.width = `${Math.max(0, Math.min(100, item.percent || 0))}%`;
      bar.append(fill);
      row.append(top, bar);
      transfersEl.append(row);
    });
  };

  const abortAllTransfers = () => {
    activeTransfers.forEach((item) => {
      if (item.state === "running") {
        item.cancelled = true;
        item.controller?.abort();
      }
    });
  };

  const uploadSingleFile = async (targetApp, file, targetPath, item) => {
    if (file.size > MAX_WORKSPACE_BINARY_BYTES) {
      item.state = "failed";
      item.label = "文件超过 32MiB 上限";
      item.percent = 0;
      renderTransfers();
      return false;
    }
    const controller = new AbortController();
    item.controller = controller;
    let uploadID = "";
    try {
      const initPayload = await postAppFiles(targetApp, {
        action: "upload-init",
        path: targetPath,
        size: file.size,
      }, { signal: controller.signal });
      uploadID = String(initPayload.upload_id || "").trim();
      if (!uploadID) throw new Error("服务端未返回上传会话标识");
      const chunkSize = Math.min(
        WORKSPACE_TRANSFER_CHUNK_BYTES,
        Math.max(64 * 1024, Number(initPayload.chunk_size) || WORKSPACE_TRANSFER_CHUNK_BYTES),
      );
      const buffer = await file.arrayBuffer();
      const bytes = new Uint8Array(buffer);
      const checksum = await sha256Hex(buffer);
      for (let offset = 0; offset < bytes.length; offset += chunkSize) {
        if (item.cancelled) throw Object.assign(new Error("已取消"), { cancelled: true });
        const end = Math.min(offset + chunkSize, bytes.length);
        const chunkData = bytesToBase64(bytes.subarray(offset, end));
        for (let attempt = 0; attempt <= 2; attempt += 1) {
          try {
            await postAppFiles(targetApp, {
              action: "upload-chunk",
              path: targetPath,
              upload_id: uploadID,
              offset,
              data: chunkData,
            }, { signal: controller.signal });
            break;
          } catch (chunkErr) {
            if (item.cancelled || !isTransientTransferError(chunkErr) || attempt >= 2) throw chunkErr;
            await sleepWithAbort(600 * (attempt + 1), controller.signal);
          }
        }
        const pct = bytes.length > 0 ? Math.round((end / bytes.length) * 95) : 95;
        item.percent = pct;
        item.label = `${formatFileSize(end)} / ${formatFileSize(bytes.length)} · ${pct}%`;
        renderTransfers();
      }
      if (item.cancelled) throw Object.assign(new Error("已取消"), { cancelled: true });
      item.label = "正在校验并落盘…";
      item.percent = 98;
      renderTransfers();
      await postAppFiles(targetApp, {
        action: "upload-commit",
        path: targetPath,
        upload_id: uploadID,
        size: file.size,
        ...(checksum ? { sha256: checksum } : {}),
      }, { signal: controller.signal });
      uploadID = "";
      item.state = "done";
      item.percent = 100;
      item.label = `已完成 · ${formatFileSize(file.size)}`;
      renderTransfers();
      return true;
    } catch (error) {
      if (uploadID) {
        postAppFiles(targetApp, { action: "upload-abort", path: targetPath, upload_id: uploadID }).catch(() => {});
      }
      if (item.cancelled || error?.name === "AbortError" || error?.cancelled) {
        item.state = "cancelled";
        item.label = "已取消";
      } else {
        item.state = "failed";
        item.label = error?.message || "上传失败";
      }
      renderTransfers();
      return false;
    } finally {
      item.controller = null;
    }
  };

  const uploadFilesQueue = async (files, options = {}) => {
    const list = Array.from(files || []).filter(Boolean);
    if (!list.length || !bindingCurrent()) return;
    const owner = boundOwner;
    const binding = bindingVersion;
    const targetApp = app;
    const baseDir = currentPath;
    const items = [];
    for (const file of list) {
      const targetPath = options.overridePath || joinWorkspacePath(baseDir, file.name);
      if (!targetPath) {
        fileError(`${file.name}：${workspacePathError}`);
        continue;
      }
      const item = {
        id: ++transferSeq,
        name: file.name,
        path: targetPath,
        state: "running",
        percent: 0,
        label: `0 B / ${formatFileSize(file.size)}`,
        cancelled: false,
        controller: null,
      };
      items.push({ file, item });
      activeTransfers.push(item);
    }
    if (!items.length) return;
    renderTransfers();
    let succeeded = 0;
    let failed = 0;
    for (const { file, item } of items) {
      if (!bindingCurrent(owner, binding)) {
        item.state = "cancelled";
        item.label = "已中止";
        continue;
      }
      const ok = await uploadSingleFile(targetApp, file, item.path, item);
      if (ok) succeeded += 1;
      else if (item.state === "failed") failed += 1;
    }
    if (!bindingCurrent(owner, binding)) return;
    if (succeeded > 0) {
      showStatus(failed ? `已上传 ${succeeded} 个文件，${failed} 个失败。` : `已上传 ${succeeded} 个工作区文件。`, failed > 0, failed > 0 ? "partial" : "succeeded");
      await loadList(baseDir, { clearSearch: false });
      if (options.overridePath && editorPath === options.overridePath) {
        const refreshedPath = editorPath;
        const refreshedName = editorLabel;
        editorPath = "";
        await openFile(refreshedPath, refreshedName);
      }
    } else if (failed > 0) {
      showStatus(`上传失败（${failed} 个文件）。`, true);
    } else {
      showStatus("已取消上传。", false, "cancelled");
    }
    const batchIDs = new Set(items.map(({ item }) => item.id));
    setTimeout(() => {
      activeTransfers = activeTransfers.filter((entry) => !batchIDs.has(entry.id) || entry.state === "running" || entry.state === "failed");
      renderTransfers();
    }, 3500);
  };

  const openNamedDialog = (dialog, input) => {
    if (!filesWritable() || !dialog || typeof dialog.showModal !== "function") return;
    fileReadSequence += 1;
    fileListSequence += 1;
    namedTargets.set(dialog, { app, owner: boundOwner, binding: bindingVersion, path: currentPath });
    if (input) input.value = "";
    const feedback = dialog.querySelector("[data-dialog-feedback]");
    if (feedback) { feedback.hidden = true; feedback.textContent = ""; }
    const copy = dialog.querySelector(".files-dialog-copy");
    if (copy) copy.textContent = `应用 ${app.id} · 当前目录 ${currentPath}。使用工作区内的相对名称。`;
    openDialog(dialog, input);
  };
  const closeNamedDialog = (dialog) => {
    if (dialog && dialog.open) dialog.close();
  };
  section.querySelectorAll("[data-dialog-close]").forEach((button) => {
    button.addEventListener("click", () => {
      const dialog = button.closest("dialog");
      closeNamedDialog(dialog);
    });
  });

  if (searchEl) {
    searchEl.addEventListener("input", () => renderEntries());
  }

  if (browser) {
    const setDrag = (active) => {
      browser.dataset.dragOver = active ? "true" : "false";
      if (dropOverlay) dropOverlay.hidden = !active;
    };
    browser.addEventListener("dragenter", (event) => {
      if (!event.dataTransfer?.types?.includes("Files") || !filesWritable()) return;
      event.preventDefault();
      dragDepth += 1;
      setDrag(true);
    });
    browser.addEventListener("dragover", (event) => {
      if (!event.dataTransfer?.types?.includes("Files") || !filesWritable()) return;
      event.preventDefault();
      event.dataTransfer.dropEffect = "copy";
    });
    browser.addEventListener("dragleave", (event) => {
      if (!event.dataTransfer?.types?.includes("Files")) return;
      dragDepth = Math.max(0, dragDepth - 1);
      if (dragDepth === 0) setDrag(false);
    });
    browser.addEventListener("drop", (event) => {
      event.preventDefault();
      dragDepth = 0;
      setDrag(false);
      if (busy || !filesWritable()) return;
      const dropped = event.dataTransfer?.files;
      if (dropped && dropped.length) uploadFilesQueue(dropped);
    });
  }

  if (mkdirBtn) {
    mkdirBtn.addEventListener("click", () => {
      if (busy || !app) return;
      openNamedDialog(mkdirDialog, mkdirName);
    });
  }
  if (mkdirForm) {
    mkdirForm.addEventListener("submit", async (event) => {
      event.preventDefault();
      if (busy || !app) return;
      const target = namedTargets.get(mkdirDialog);
      if (!target || !bindingCurrent(target.owner, target.binding)) return;
      const name = mkdirName ? mkdirName.value.trim() : "";
      if (!name) {
        if (mkdirName) mkdirName.focus();
        return;
      }
      const next = joinWorkspacePath(target.path, name);
      if (!next) {
        dialogError(mkdirDialog, workspacePathError);
        return;
      }
      setBusy(true);
      try {
        await postAppFiles(target.app, { action: "mkdir", path: next });
        if (mkdirName) mkdirName.value = "";
        closeNamedDialog(mkdirDialog);
        showStatus("已新建目录。", false);
        if (await loadList(target.path, { clearSearch: false }) === false) showStatus(`目录 ${next} 已创建，但目录刷新失败。无需重复创建。`, true, "partial");
      } catch (error) {
        dialogError(mkdirDialog, error.message);
      } finally {
        setBusy(false);
      }
    });
  }
  if (newTextBtn) {
    newTextBtn.addEventListener("click", async () => {
      if (busy || !app) return;
      if (!(await confirmLeaveDraft())) return;
      openNamedDialog(newDialog, newName);
    });
  }
  if (newForm) {
    newForm.addEventListener("submit", async (event) => {
      event.preventDefault();
      if (busy || !app) return;
      const target = namedTargets.get(newDialog);
      if (!target || !bindingCurrent(target.owner, target.binding)) return;
      const name = newName ? newName.value.trim() : "";
      if (!name) {
        showStatus("请填写要新建的文本文件名。", true);
        if (newName) newName.focus();
        return;
      }
      const next = joinWorkspacePath(target.path, name);
      if (!next) {
        dialogError(newDialog, workspacePathError);
        return;
      }
      if (newName) newName.value = "";
      closeNamedDialog(newDialog);
      if (!(await openNewFile(next, name, target))) return;
      fileDraft.capture(null);
      setDirty(true);
    });
  }
  if (renameForm) {
    renameForm.addEventListener("submit", async (event) => {
      event.preventDefault();
      if (busy || !app) return;
      const target = namedTargets.get(renameDialog);
      if (!target || !bindingCurrent(target.owner, target.binding)) return;
      const nextPath = relativeWorkspacePath(renameTargetInput ? renameTargetInput.value : "");
      if (!nextPath || nextPath === ".") {
        dialogError(renameDialog, workspacePathError);
        return;
      }
      if (nextPath === target.path) {
        closeNamedDialog(renameDialog);
        return;
      }
      setBusy(true);
      try {
        await postAppFiles(target.app, { action: "rename", path: target.path, target: nextPath });
        closeNamedDialog(renameDialog);
        if (editorPath === target.path) {
          editorPath = nextPath;
          editorLabel = nextPath.split("/").pop();
          if (editorName) editorName.textContent = nextPath;
          if (editorMode === "text") {
            setEditorLang(editorLabel);
            paintCodeEditor(editorInput);
          } else if (editorMode === "binary" && binaryMeta) {
            const pathField = binaryMeta.querySelector('[data-binary-meta="path"]');
            if (pathField) pathField.textContent = nextPath;
          }
          selectEntry(nextPath, editorLabel, false, target.owner, target.binding);
        } else if (editorPath && editorPath.startsWith(`${target.path}/`)) {
          hideEditor();
        }
        showStatus(`已重命名为 ${nextPath}。`, false);
        if (await loadList(currentPath, { clearSearch: false }) === false) {
          showStatus("已完成重命名，但目录刷新失败。", true, "partial");
        }
      } catch (error) {
        dialogError(renameDialog, error.message);
      } finally {
        setBusy(false);
      }
    });
  }
  if (uploadBtn && uploadInput) {
    uploadBtn.addEventListener("click", () => {
      if (busy || !filesWritable()) return;
      uploadInput.click();
    });
    uploadInput.addEventListener("change", () => {
      const files = uploadInput.files ? Array.from(uploadInput.files) : [];
      uploadInput.value = "";
      if (!files.length || busy || !filesWritable()) return;
      uploadFilesQueue(files);
    });
  }
  if (binaryDownloadBtn) {
    binaryDownloadBtn.addEventListener("click", () => {
      if (busy || !bindingCurrent() || !editorPath) return;
      triggerDownload(editorPath, editorLabel);
    });
  }
  if (binaryReplaceBtn && binaryReplaceInput) {
    binaryReplaceBtn.addEventListener("click", () => {
      if (busy || !filesWritable() || !editorPath) return;
      binaryReplaceInput.click();
    });
    binaryReplaceInput.addEventListener("change", () => {
      const file = binaryReplaceInput.files && binaryReplaceInput.files[0];
      binaryReplaceInput.value = "";
      if (!file || busy || !filesWritable() || !editorPath) return;
      uploadFilesQueue([file], { overridePath: editorPath });
    });
  }
  if (binaryRenameBtn) {
    binaryRenameBtn.addEventListener("click", () => {
      if (busy || !filesWritable() || !editorPath) return;
      openRenameDialog(editorPath);
    });
  }
  if (binaryDeleteBtn) {
    binaryDeleteBtn.addEventListener("click", () => {
      if (busy || !filesWritable() || !editorPath) return;
      removePath(editorPath, editorLabel);
    });
  }
  if (expandBtn) {
    expandBtn.addEventListener("click", () => {
      if (!filesEditorOpen || editorMode !== "text") return;
      setExpanded(!editorExpanded);
    });
  }
  if (editorDownloadBtn) {
    editorDownloadBtn.addEventListener("click", () => {
      if (busy || !bindingCurrent() || !editorPath) return;
      if (editorMode === "text" && filesDirty && editorInput) {
        downloadTextFile(editorLabel || editorPath.split("/").pop(), editorInput.value);
        showStatus("已下载当前编辑内容。", false);
        return;
      }
      triggerDownload(editorPath, editorLabel);
    });
  }
  if (saveBtn) {
    saveBtn.addEventListener("click", async () => {
      if (busy || !filesWritable() || !filesEditorOpen || editorMode !== "text" || !editorPath) return;
      const target = app;
      const path = editorPath;
      const content = editorInput ? editorInput.value : "";
      if (new TextEncoder().encode(content).length > MAX_WORKSPACE_FILE_BYTES) {
        fileError("文件超过 1MiB 上限");
        return;
      }
      setBusy(true);
      try {
        await postAppFiles(target, { action: "write", path, content });
        fileDraft.capture(content);
        setDirty(false);
        showStatus("已保存工作区文件。", false);
        if (await loadList(currentPath, { clearSearch: false }) === false) showStatus("文件已保存，但目录刷新失败。请稍后刷新，无需重复保存。", true, "partial");
      } catch (error) {
        showStatus(error.message, true);
      } finally {
        setBusy(false);
      }
    });
  }
  if (upBtn) {
    upBtn.addEventListener("click", () => {
      if (busy || currentPath === ".") return;
      requestList(parentWorkspacePath(currentPath));
    });
  }
  if (closeBtn) {
    closeBtn.addEventListener("click", async () => {
      if (!(await confirmLeaveDraft())) return;
      if (browser) browser.hidden = false;
      loadList(currentPath, { clearSearch: false });
    });
  }
  section.querySelector("#files-refresh")?.addEventListener("click", () => { if (!busy) requestList(currentPath); });
  syncSelectionActions();
  if (editorInput) {
    editorInput.addEventListener("input", () => {
      fileDraft.touch();
      setDirty(fileDraft.dirty);
      paintCodeEditor(editorInput);
    });
  }

  const unbind = () => {
    abortAllTransfers();
    activeTransfers = [];
    renderTransfers();
    bindingVersion += 1;
    fileReadSequence += 1;
    fileListSequence += 1;
    app = null;
    boundOwner = "";
    filesMountedFor = "";
    listingSnapshot = null;
    currentPath = ".";
    currentEntries = [];
    selectedPath = "";
    selectedName = "";
    selectedDir = false;
    selectedOwner = "";
    dragDepth = 0;
    if (browser) browser.dataset.dragOver = "false";
    if (dropOverlay) dropOverlay.hidden = true;
    if (searchEl) searchEl.value = "";
    hideEditor();
    fileDraft.capture("");
    if (listEl) { listEl.replaceChildren(); delete listEl.dataset.stale; }
    if (breadcrumb) breadcrumb.replaceChildren();
    if (mountsEl) { mountsEl.replaceChildren(); mountsEl.hidden = true; }
    if (emptyEl) emptyEl.hidden = true;
    if (noMatchEl) noMatchEl.hidden = true;
    setFilesStatus("");
    closeNamedDialog(mkdirDialog);
    closeNamedDialog(newDialog);
    closeNamedDialog(renameDialog);
    namedTargets.delete(mkdirDialog);
    namedTargets.delete(newDialog);
    namedTargets.delete(renameDialog);
  };
  return {
    bind(nextApp) {
      const owner = ownerKey(nextApp);
      if (!owner || owner !== boundOwner) {
        unbind();
        app = nextApp;
        boundOwner = owner;
        filesMountedFor = owner;
        syncSelectionActions();
        if (owner) { renderBreadcrumb(); loadList("."); }
      } else {
        app = nextApp;
        renderMounts();
        syncSelectionActions();
        if (!listingSnapshot && !filesEditorOpen) loadList(currentPath);
      }
    },
    unbind,
    confirmLeave,
    discard: hideEditor,
  };
};

const filesWorkspace = mountAppFiles();

const actionButton = (action, className, label) => {
  const button = document.createElement("button");
  button.type = "button";
  button.className = className;
  button.dataset.action = action.id;
  button.textContent = label;
  return button;
};

const runAppAction = async (app, action) => {
  if (busy) return;
  const trigger = document.activeElement;
  if (action.id === "configure") { await showDetail(app.id, "compose"); return; }
  if (action.id === "logs") { await showDetail(app.id, "logs"); return; }
  const policy = action.id === "service-policy";
  if (!policy && !(app.actions || []).some((item) => item.id === action.id)) return;
  if (policy && !serviceImages(app).some((service) => service.name === action.service)) return;
  if (["update", "rollback", "delete"].includes(action.id) && !(await confirmLeaveEditor())) return;
  if (!isAppNodeReady(app)) {
    showStatus("目标节点离线或未就绪，写操作已禁用。", true);
    return;
  }
  const target = `节点 ${agentDisplayName(effectiveAgentFor(app)) || app.agent_id || ""} · 应用 ${app.id}`;
  setBusy(true);
  busyFocusTarget = trigger;
  try {
    if (action.id === "delete") {
      const rules = Array.isArray(app.rules) ? app.rules : [];
      const entries = rules.length ? `\n当前显示的入口：${rules.map((rule) => rule.domain || rule.ref).join("、")}` : "";
      if (!(await askConfirm({
        title: "删除应用",
        body: `${target}\n先删除宿主上的关联 HTTP 规则，再停止容器并删除应用工作区。规则清理失败会中止应用删除；规则删除后若应用删除失败，已删除的入口不会恢复。${entries}`,
        confirm: "删除", cancel: "取消", danger: true,
      }))) { showStatus("已取消，应用未更改。", false); return; }
      reportActionResult(await postAppAction(app, "delete", { confirm: app.id }), `${target}：已删除应用。`);
      return;
    }
    if (action.id === "rollback") {
      if (!(await askConfirm({
        title: "回滚应用",
        body: `${target}\n当前镜像：${appVersion(app)}\n目标：服务端记录的上一部署版本。将重新创建应用服务，期间可能短暂不可用。取消不会更改应用。`,
        confirm: "回滚", cancel: "取消", danger: true,
      }))) { showStatus("已取消，应用未更改。", false); return; }
    }
    if (action.id === "update" || policy) {
      const payload = await askServiceUpdate(app, { service: action.service, policyOnly: policy });
      if (!payload) { showStatus("已取消，应用未更改。", false); return; }
      const result = await postAppActionWithRisk(app, "update", payload);
      reportActionResult(result, `${target}：${payload.services?.length ? "已更新所选服务。" : "已保存版本策略。"}`);
      return;
    }
    const messages = { start: "已启动应用。", stop: "已停止应用。", restart: "已重启应用。", rollback: "已回滚应用。" };
    reportActionResult(await postAppAction(app, action.id), `${target}：${messages[action.id] || "已执行操作。"}`);
  } catch (error) {
    // This is the plugin's existing public, server-authoritative deletion stage.
    const partial = error.message.startsWith("入口规则已按宿主结果删除") ||
      error.message.startsWith("Docker 操作已完成，但应用状态保存失败") ||
      error.message.startsWith("已更新部分服务");
    showStatus(`${target}：${error.message}`, true, partial ? "partial" : "failed");
  } finally {
    setBusy(false);
  }
};

const serviceImages = (app) => (Array.isArray(app.service_images) ? app.service_images.filter((item) => item && item.name) : []);

const askServiceUpdate = async (app, options = {}) => {
  const services = serviceImages(app).filter((service) => !options.service || service.name === options.service);
  if (!updateDialog || typeof updateDialog.showModal !== "function") {
    if (options.policyOnly) return Promise.resolve(null);
    const selected = services.filter((item) => item.update && item.default_tag).map((item) => ({ name: item.name, tag: item.default_tag }));
    if (!selected.length) return Promise.resolve(null);
    const lines = selected.map((item) => `${item.name} → ${item.tag}`).join("\n");
    return Promise.resolve(window.confirm(`确认更新 ${app.id}？\n${lines}\n取消不会改 compose。`) ? { services: selected } : null);
  }
  if (updateDialog.open) return Promise.resolve(null);
  if (dialogClosures.has(updateDialog)) await dialogClosures.get(updateDialog);
  const appBackupRepos = Array.isArray(app?.backup?.repositories) ? app.backup.repositories : [];
  const cachedBackupRepos = Array.isArray(backupCenterState.repositories) ? backupCenterState.repositories : [];
  if (!options.policyOnly && !appBackupRepos.length && !cachedBackupRepos.length) {
    try {
      const repoPayload = await panelJSON("api/backup/repositories");
      if (repoPayload?.backup_center) {
        backupCenterState = repoPayload.backup_center;
      } else if (Array.isArray(repoPayload?.repositories)) {
        backupCenterState = {
          ...backupCenterState,
          repositories: repoPayload.repositories,
          ...(repoPayload.default_repository_id !== undefined
            ? { default_repository_id: repoPayload.default_repository_id }
            : {}),
        };
      }
    } catch {
      // Best-effort hydration: keep update dialog usable when backup repositories fail to load.
    }
    if (updateDialog.open) return null;
  }
  updateDialog.dataset.mode = options.policyOnly ? "policy" : "update";
  document.querySelector("#update-title").textContent = options.policyOnly ? "版本策略" : "更新服务镜像";
  updateConfirm.textContent = options.policyOnly ? "保存策略" : "更新所选服务";
  const digestRefresh = services.some((item) => Array.isArray(item.candidates) && item.candidates.some((candidate) => candidate.digest));
  if (updateCopy) {
    const context = `${agentDisplayName(effectiveAgentFor(app)) || app.agent_id || ""} / ${app.id}`;
    updateCopy.textContent = options.policyOnly
      ? `${context} · 设置允许的版本范围和忽略项。保存策略不会更新运行镜像。`
      : `${context} · ${digestRefresh ? "同名 tag 有新的镜像内容。" : ""}选择要更新的服务和目标版本，确认后重新创建对应服务。`;
  }
  if (updateServices) {
    updateServices.replaceChildren();
    services.forEach((service) => {
      updateServices.append(renderUpdateServiceRow(service, options));
    });
    if (!services.length) {
      const empty = document.createElement("p");
      empty.className = "files-dialog-copy";
      empty.textContent = "没有可更新的服务镜像。";
      updateServices.append(empty);
    }
  }
  const updateBackupBox = document.querySelector("#update-backup-box");
  const updateBackupBefore = document.querySelector("#update-backup-before");
  const updateBackupRepo = document.querySelector("#update-backup-repo");
  const availRepos = appBackupRepos.length
    ? appBackupRepos
    : (Array.isArray(backupCenterState.repositories) ? backupCenterState.repositories : []);
  const defaultRepoID = app?.backup?.default_repository_id || backupCenterState.default_repository_id || "";
  if (updateBackupBox) {
    updateBackupBox.hidden = Boolean(options.policyOnly) || availRepos.length === 0;
    if (updateBackupBefore) updateBackupBefore.checked = false;
    if (updateBackupRepo) {
      updateBackupRepo.replaceChildren();
      availRepos.forEach((r) => {
        const opt = document.createElement("option");
        opt.value = r.id;
        opt.textContent = `${r.name || r.id} (${r.bucket})`;
        updateBackupRepo.append(opt);
      });
      if (defaultRepoID && availRepos.some((r) => r.id === defaultRepoID)) {
        updateBackupRepo.value = defaultRepoID;
      }
      updateBackupRepo.hidden = true;
    }
  }
  return new Promise((resolve) => {
    const onClose = () => {
      if (updateDialog.returnValue !== "ok") {
        resolve(null);
        return;
      }
      const payload = collectUpdatePayload();
      if (!payload || (!payload.services && !payload.ignore && !payload.locks)) {
        resolve(null);
        return;
      }
      resolve(payload);
    };
    updateDialog.addEventListener("close", onClose, { once: true });
    openDialog(updateDialog, updateDialog.querySelector('button[value="cancel"]'));
  });
};

const renderServiceLockSelect = (service) => {
  const options = Array.isArray(service.lock_options) ? service.lock_options : [];
  if (!options.length && !service.lock) return null;
  const lockLabel = document.createElement("label");
  lockLabel.className = "update-lock";
  lockLabel.append("锁定");
  const lock = document.createElement("select");
  lock.name = `lock-${service.name}`;
  const none = document.createElement("option");
  none.value = "";
  none.textContent = "未锁定";
  if (!service.lock) none.selected = true;
  lock.append(none);
  options.forEach((item) => {
    const option = document.createElement("option");
    option.value = item.constraint || "";
    option.textContent = item.label || item.id;
    if (service.lock && item.constraint === service.lock) option.selected = true;
    lock.append(option);
  });
  if (service.lock && !options.some((item) => item.constraint === service.lock)) {
    const custom = document.createElement("option");
    custom.value = service.lock;
    custom.textContent = service.lock;
    custom.selected = true;
    lock.append(custom);
  }
  lockLabel.append(lock);
  return lockLabel;
};

const persistedIgnoredTags = (service) => (Array.isArray(service.ignored) ? service.ignored.filter(Boolean) : []);

const serviceListingCopy = {
  pending: "正在列出仓库版本",
  failed: "暂时无法列出仓库版本",
  current: "已是该 tag 当前镜像",
};

const serviceImageStatus = (service) => {
  const candidates = Array.isArray(service.candidates) ? service.candidates : [];
  const versionState = String(service.version_state || "").trim();
  const latest = String(service.latest || "").trim();
  const version = String(service.version || "").trim();
  const digestCandidate = candidates.find((candidate) => candidate.digest);
  // The control plane resolves the release line of the repository, so a pinned
  // tag can say "up to date" and a moving tag can name the release it runs.
  if (versionState === "outdated") {
    return { state: "outdated", text: latest ? `可升级到 ${latest}` : "有可用新版本" };
  }
  // A published digest that the node does not run yet is the more actionable
  // fact, so it wins over the release the tag already points at.
  if (digestCandidate) return { state: "outdated", text: "镜像有新 digest" };
  if (versionState === "current") {
    return { state: "ready", text: version ? `已是最新 ${version}` : "已是最新版本" };
  }
  if (versionState === "floating") {
    if (version) return { state: "release", text: `当前 ${version}` };
    return { state: "release", text: "跟随浮动标签" };
  }
  if (service.update) {
    const tag = candidates.find((candidate) => candidate.tag)?.tag || "";
    return { state: "outdated", text: tag ? `可升级到 ${tag}` : "有允许候选" };
  }
  const message = String(service.message || "").trim();
  if (message) {
    const pending = service.listing === "pending" || message === serviceListingCopy.pending;
    const failed = service.listing === "failed" || message === serviceListingCopy.failed;
    return { state: pending ? "pending" : (failed || service.unknown ? "unknown" : "empty"), text: message };
  }
  if (service.listing === "pending") return { state: "pending", text: serviceListingCopy.pending };
  if (service.listing === "failed" || service.unknown) return { state: "unknown", text: serviceListingCopy.failed };
  return { state: "empty", text: "" };
};

const renderIgnoredClearControls = (service, { buttons = false } = {}) => persistedIgnoredTags(service).map((tag) => {
  if (buttons) {
    const button = document.createElement("button");
    button.type = "button";
    button.className = "ui-btn ui-btn--ghost ui-btn--sm";
    button.dataset.tag = tag;
    button.textContent = `取消忽略 ${tag}`;
    return button;
  }
  const label = document.createElement("label");
  label.className = "inline-check";
  const box = document.createElement("input");
  box.type = "checkbox";
  box.name = `clear-ignore-${service.name}`;
  box.dataset.tag = tag;
  box.dataset.clearIgnore = "true";
  label.append(box, `取消忽略 ${tag}`);
  return label;
});

const renderUpdateServiceRow = (service, options = {}) => {
  const row = document.createElement("section");
  row.className = "update-service";
  row.dataset.service = service.name;
  row.dataset.lock = service.lock || "";
  row.dataset.policy = String(!!options.policyOnly);
  const candidates = Array.isArray(service.candidates) ? service.candidates : [];
  const defaultTag = service.default_tag || (candidates[0] && candidates[0].tag) || "";
  const checked = !options.policyOnly && service.update === true && !!defaultTag;
  if (!candidates.length) row.dataset.empty = "true";
  const head = document.createElement("div");
  head.className = "update-service-head";
  const pick = document.createElement("label");
  pick.className = "update-service-pick";
  const selectBox = document.createElement("input");
  selectBox.type = "checkbox";
  selectBox.name = `update-${service.name}`;
  selectBox.checked = checked;
  selectBox.disabled = candidates.length === 0;
  selectBox.hidden = !!options.policyOnly;
  selectBox.setAttribute("aria-label", `更新 ${service.name}`);
  const identity = document.createElement("span");
  identity.className = "update-service-identity";
  const title = document.createElement("strong");
  title.textContent = service.name;
  const current = document.createElement("span");
  current.className = "update-current";
  current.textContent = `当前：${service.image || service.tag || "未知版本"}`;
  identity.append(title);
  pick.append(selectBox, identity);
  head.append(pick);
  const latest = String(service.latest || "").trim();
  if (latest && latest !== service.tag) {
    const release = document.createElement("span");
    release.className = "update-current";
    release.textContent = `仓库最新：${latest}`;
    head.append(release);
  }
  const body = document.createElement("div");
  body.className = "update-service-body";
  const flow = document.createElement("div");
  flow.className = "update-flow";
  flow.append(current);
  const arrow = document.createElement("span");
  arrow.className = "update-arrow";
  arrow.textContent = "→";
  flow.append(arrow);
  const target = document.createElement("div");
  target.className = "update-target";
  const targetLabel = document.createElement("span");
  targetLabel.className = "update-target-label";
  targetLabel.textContent = "将更新到";
  if (!candidates.length) {
    const empty = document.createElement("p");
    empty.className = "update-empty";
    empty.textContent = serviceImageStatus(service).text || "没有允许的候选";
    target.append(targetLabel, empty);
  } else {
    const select = document.createElement("select");
    select.name = `target-${service.name}`;
    candidates.forEach((candidate) => {
      const option = document.createElement("option");
      option.value = candidate.tag;
      if (candidate.digest) option.textContent = `${candidate.tag}（新 digest）`;
      else if (candidate.release) option.textContent = `${candidate.tag}（固定版本）`;
      else option.textContent = candidate.major ? `${candidate.tag}（主版本）` : candidate.tag;
      if (candidate.major) option.dataset.major = "true";
      if (candidate.digest) option.dataset.digest = "true";
      if (candidate.release) option.dataset.release = "true";
      if (candidate.tag === defaultTag) option.selected = true;
      select.append(option);
    });
    target.append(targetLabel, select);
    if (candidates.length >= 20) {
      const note = document.createElement("p");
      note.className = "hint";
      note.textContent = "只列出较新的 20 个版本。";
      target.append(note);
    }
  }
  target.hidden = !!options.policyOnly;
  arrow.hidden = !!options.policyOnly;
  flow.append(target);
  const tools = document.createElement("div");
  tools.className = "update-tools";
  const ignore = document.createElement("label");
  ignore.className = "inline-check";
  const ignoreBox = document.createElement("input");
  ignoreBox.type = "checkbox";
  ignoreBox.name = `ignore-${service.name}`;
  ignoreBox.disabled = !defaultTag;
  ignore.append(ignoreBox, "忽略此版本");
  ignoreBox.addEventListener("change", () => {
    if (ignoreBox.checked) selectBox.checked = false;
  });
  selectBox.addEventListener("change", () => { if (selectBox.checked) ignoreBox.checked = false; });
  tools.append(ignore);
  const lockSelect = renderServiceLockSelect(service);
  if (lockSelect) tools.append(lockSelect);
  renderIgnoredClearControls(service).forEach((node) => tools.append(node));
  body.append(flow);
  if (options.policyOnly) body.append(tools);
  else {
    const advanced = document.createElement("details");
    advanced.className = "update-policies";
    const summary = document.createElement("summary");
    summary.textContent = "版本范围与忽略设置";
    advanced.append(summary, tools);
    body.append(advanced);
  }
  row.append(head, body);
  return row;
};

const collectUpdatePayload = () => {
  if (!updateServices) return null;
  const services = [];
  const ignore = [];
  const locks = {};
  updateServices.querySelectorAll(".update-service").forEach((row) => {
    const name = row.dataset.service;
    const selected = row.querySelector(`input[name="update-${name}"]`);
    const target = row.querySelector(`select[name="target-${name}"]`);
    const ignored = row.querySelector(`input[name="ignore-${name}"]`);
    const lock = row.querySelector(`select[name="lock-${name}"]`);
    const tag = target ? String(target.value || "").trim() : "";
    if (row.dataset.policy !== "true" && selected && selected.checked && tag) services.push({ name, tag });
    if (ignored && ignored.checked && tag) ignore.push({ service: name, tag });
    row.querySelectorAll(`input[data-clear-ignore="true"]`).forEach((box) => {
      const clearTag = String(box.dataset.tag || "").trim();
      if (box.checked && clearTag) ignore.push({ service: name, tag: clearTag, clear: true });
    });
    if (lock && lock.value !== (row.dataset.lock || "")) locks[name] = lock.value;
  });
  const payload = {};
  if (services.length) payload.services = services;
  if (ignore.length) payload.ignore = ignore;
  if (Object.keys(locks).length) payload.locks = locks;
  const backupBefore = document.querySelector("#update-backup-before");
  const backupRepo = document.querySelector("#update-backup-repo");
  if (backupBefore && backupBefore.checked && services.length) {
    payload.backup_before_update = true;
    if (backupRepo && backupRepo.value) payload.backup_repository_id = backupRepo.value;
  }
  return payload;
};

const actionGroups = (app, options = {}) => {
  const apiActions = Array.isArray(app.actions) ? app.actions : [];
  const primary = document.createElement("div");
  primary.className = "app-actions app-actions-primary";
  const secondary = document.createElement("div");
  secondary.className = "app-actions app-actions-secondary";
  const danger = document.createElement("div");
  danger.className = "app-actions app-actions-danger";
  apiActions.forEach((action) => {
    if (action.id === "configure") return;
    if (action.id === "logs") return;
    if (options.card && action.id !== "update") return;
    if (options.overview && (action.id === "start" || action.id === "stop" || action.id === "restart")) return;
    const isPrimary = action.id === "start" || action.id === "stop" || action.id === "restart" || action.id === "update";
    const isDelete = action.id === "delete";
    const button = actionButton(
      action,
      isDelete ? "ui-btn ui-btn--danger-soft ui-btn--sm" : (isPrimary ? "ui-btn ui-btn--sm" : "ui-btn ui-btn--secondary ui-btn--sm"),
      action.label || action.id,
    );
    button.addEventListener("click", (event) => {
      event.stopPropagation();
      runAppAction(app, action);
    });
    if (isDelete) danger.append(button);
    else if (isPrimary) primary.append(button);
    else secondary.append(button);
  });
  return [primary, secondary, danger].filter((group) => group.childNodes.length);
};

const publicURLFromRule = (rule) => {
  if (!rule || rule.enabled === false) return "";
  const domain = String(rule.domain || "").trim();
  if (!domain) return "";
  try {
    const parsed = new URL(/^https?:\/\//i.test(domain) ? domain : `https://${domain}`);
    if (parsed.username || parsed.password) return "";
    parsed.search = "";
    parsed.hash = "";
    const path = parsed.pathname && parsed.pathname !== "/" ? parsed.pathname.replace(/\/$/, "") : "";
    return `${parsed.protocol}//${parsed.host}${path}`;
  } catch (_error) {
    if (/^https?:\/\//i.test(domain)) return domain.replace(/\/$/, "");
    return `https://${domain}`;
  }
};

const backendPortFromRule = (rule) => {
  const port = Number(rule && rule.port);
  if (port > 0 && port <= 65535) return port;
  const backend = String((rule && rule.backend) || "");
  const match = backend.match(/:(\d{1,5})\s*$/);
  if (!match) return 0;
  const parsed = Number(match[1]);
  return parsed > 0 && parsed <= 65535 ? parsed : 0;
};

const firstEnabledRuleURL = (app) => {
  if (app.rules_error) return "";
  const rules = Array.isArray(app.rules) ? app.rules : [];
  for (const rule of rules) {
    const openURL = publicURLFromRule(rule);
    if (openURL) return openURL;
  }
  return "";
};

const appMark = (id) => {
  const text = String(id || "?").replace(/[^a-z0-9\u4e00-\u9fff]/gi, "") || "?";
  const letters = text.slice(0, text.charCodeAt(0) > 127 ? 1 : 2).toUpperCase();
  let hash = 0;
  for (let i = 0; i < text.length; i += 1) hash = (hash * 33 + text.charCodeAt(i)) >>> 0;
  return { letters, tone: String(hash % 6) };
};

const displayHost = (url) => {
  try {
    const parsed = new URL(url);
    return parsed.host + (parsed.pathname && parsed.pathname !== "/" ? parsed.pathname.replace(/\/$/, "") : "");
  } catch (_error) {
    return String(url || "").replace(/^https?:\/\//i, "");
  }
};

const markSelectedApp = (appID) => {
  if (!listNode) return;
  listNode.querySelectorAll(".app-card").forEach((card) => {
    const selected = Boolean(appID) && card.dataset.id === appID;
    card.dataset.selected = String(selected);
    if (selected) card.setAttribute("aria-current", "true");
    else card.removeAttribute("aria-current");
  });
};

// Card shortcuts carry the same line icons as the detail header; the label
// stays the button's only text.
const cardActionIcons = { start: "play", update: "download", restart: "refresh", stop: "stop" };

const renderApp = (app) => {
  const source = appCardTemplate && appCardTemplate.content.querySelector(".app-card");
  const card = source ? source.cloneNode(true) : document.createElement("article");
  card.className = "ui-card app-card";
  card.dataset.id = app.id;
  card.dataset.agentId = app.agent_id || "";
  card.dataset.status = app.status || "已停止";
  const nodeAgent = agentByID(app.agent_id);
  const nodeName = agentDisplayName(nodeAgent) || app.agent_id || "";
  const nodeOperable = isAppNodeReady(app);
  if (isFleetMode() && !nodeOperable) card.dataset.nodeOffline = "true";
  const ruleDomains = (Array.isArray(app.rules) ? app.rules : []).flatMap((rule) => [rule && rule.domain, rule && rule.host, publicURLFromRule(rule)]).filter(Boolean);
  const metaParts = app.meta ? [app.meta.display_name, app.meta.group, app.meta.note, ...(Array.isArray(app.meta.tags) ? app.meta.tags : [])] : [];
  card.dataset.search = [app.name, app.id, nodeName, app.agent_id, ...metaParts, ...serviceImages(app).flatMap((service) => [service.name, service.image]), ...ruleDomains, app.version].filter(Boolean).join(" ").toLocaleLowerCase();
  card.dataset.group = String(app.meta?.group || "");
  card.dataset.updateAvailable = String(appHasUpdate(app));
  card.dataset.bucket = appBucket(app);
  card.dataset.fleetRank = fleetRank(app) < 3 ? "attention" : "running";
  card.dataset.batchSelected = String(batchMode && batchSelected.has(app.id));
  card.tabIndex = 0;
  const batchCheckWrap = card.querySelector("[data-batch-check]");
  const batchCheckbox = card.querySelector("[data-batch-checkbox]");
  if (batchCheckWrap && batchCheckbox) {
    batchCheckWrap.hidden = !batchMode;
    batchCheckbox.checked = batchSelected.has(app.id);
    batchCheckbox.disabled = !nodeOperable;
    batchCheckbox.setAttribute("aria-label", `选择 ${app.name || app.id}`);
    batchCheckWrap.addEventListener("click", (event) => event.stopPropagation());
    batchCheckbox.addEventListener("change", (event) => {
      event.stopPropagation();
      toggleBatchApp(app.id, batchCheckbox.checked);
    });
  }
  const metaStrip = card.querySelector("[data-app-meta]");
  if (metaStrip) {
    metaStrip.replaceChildren();
    const meta = app.meta || null;
    if (meta?.pinned) {
      const pb = document.createElement("span");
      pb.className = "app-meta-chip app-meta-chip--pin";
      pb.textContent = "已置顶";
      metaStrip.append(pb);
    }
    if (meta?.group) {
      const gb = document.createElement("span");
      gb.className = "app-meta-chip app-meta-chip--group";
      gb.textContent = `分组：${meta.group}`;
      metaStrip.append(gb);
    }
    (Array.isArray(meta?.tags) ? meta.tags : []).slice(0, 4).forEach((tag) => {
      const tb = document.createElement("span");
      tb.className = "app-meta-chip app-meta-chip--tag";
      tb.textContent = `#${tag}`;
      metaStrip.append(tb);
    });
    metaStrip.hidden = metaStrip.childElementCount === 0;
  }
  const noteNode = card.querySelector("[data-app-note]");
  if (noteNode) {
    const noteText = String(app.meta?.note || "").trim();
    noteNode.textContent = noteText;
    noteNode.hidden = !noteText;
  }
  const statsNode = card.querySelector("[data-app-stats]");
  if (statsNode && typeof renderAppMicroStats === "function") {
    renderAppMicroStats(statsNode, app);
  }
  const nameNode = card.querySelector("[data-app-name]");
  if (nameNode) nameNode.textContent = app.meta?.display_name || app.name || app.id;
  const markNode = card.querySelector("[data-app-mark]");
  if (markNode) {
    if (window.DockerAppCatalog) {
      window.DockerAppCatalog.applyAppIconNode(markNode, app);
    } else {
      const mark = appMark(app.name || app.id);
      markNode.textContent = mark.letters;
      markNode.dataset.tone = mark.tone;
    }
  }
  const hasUpdate = appHasUpdate(app);
  const statusHook = card.querySelector("[data-app-status]");
  if (statusHook) {
    const status = app.status && app.status !== "有新版本" ? app.status : "";
    delete statusHook.dataset.updateHint;
    statusHook.hidden = !status;
    statusHook.textContent = status;
    if (status) statusHook.dataset.status = status;
    else delete statusHook.dataset.status;
    if (hasUpdate && statusHook.parentNode) {
      const notice = document.createElement("p");
      notice.className = "app-card-status ui-badge";
      notice.dataset.status = "有新版本";
      notice.dataset.updateHint = "";
      notice.textContent = "可更新";
      statusHook.parentNode.append(notice);
    }
  }
  const openURL = firstEnabledRuleURL(app);
  const services = serviceImages(app);
  const serviceCount = services.length || (Array.isArray(app.services) ? app.services.filter(Boolean).length : 0);
  const showRuntimeNotice = appRuntimeUnavailable(app)
    || Boolean(app.runtime_summary && (app.status === "部分异常" || app.status === "异常"));
  const imagePreviewLimit = showRuntimeNotice ? 1 : 2;
  const imageNode = card.querySelector("[data-app-image]");
  if (imageNode) {
    const version = appVersion(app);
    const images = services.length ? services : (version && version !== "未解析镜像" ? [{ image: version }] : []);
    imageNode.replaceChildren();
    images.slice(0, imagePreviewLimit).forEach((service) => {
      const shown = service.image || service.current || version;
      if (!shown || shown === "未解析镜像") return;
      const row = document.createElement("div");
      row.className = "app-card-image-row";
      const kind = document.createElement("span");
      kind.className = "app-card-image-icon";
      kind.setAttribute("aria-hidden", "true");
      kind.append(iconNode("image"));
      row.append(kind);
      if (service.name) {
        const serviceName = document.createElement("span");
        serviceName.className = "app-card-service";
        serviceName.textContent = service.name;
        serviceName.title = service.name;
        row.append(serviceName);
      }
      const image = document.createElement("span");
      image.className = "app-card-image";
      image.textContent = shown;
      image.title = shown;
      row.append(image);
      const versionStatus = serviceImageStatus(service);
      if (versionStatus.text) {
        const badge = document.createElement("span");
        badge.className = "app-card-version";
        badge.dataset.state = versionStatus.state || "empty";
        badge.textContent = versionStatus.text;
        badge.title = versionStatus.text;
        row.append(badge);
      }
      imageNode.append(row);
    });
    if (images.length > imagePreviewLimit) {
      const remaining = document.createElement("p");
      remaining.className = "app-card-services-more";
      remaining.textContent = `另有 ${images.length - imagePreviewLimit} 个服务`;
      imageNode.append(remaining);
    }
    imageNode.hidden = imageNode.childElementCount === 0;
  }
  const runtimeNode = card.querySelector("[data-app-runtime]");
  if (runtimeNode) {
    if (appRuntimeUnavailable(app)) {
      runtimeNode.textContent = "实时状态暂不可用（显示上次已知状态）";
      runtimeNode.title = app.runtime_error || runtimeNode.textContent;
      runtimeNode.dataset.tone = app.status === "运行中" ? "muted" : "warning";
      runtimeNode.hidden = false;
    } else if (app.runtime_summary && (app.status === "部分异常" || app.status === "异常")) {
      runtimeNode.textContent = app.runtime_summary;
      runtimeNode.title = app.runtime_summary;
      runtimeNode.dataset.tone = app.status === "异常" ? "danger" : "warning";
      runtimeNode.hidden = false;
    } else {
      runtimeNode.textContent = "";
      runtimeNode.hidden = true;
    }
  }
  const portNode = card.querySelector("[data-app-ports]");
  if (portNode) {
    portNode.replaceChildren();
    if (isFleetMode() && app.agent_id) {
      const nodeBadge = document.createElement("span");
      nodeBadge.className = "app-card-node";
      nodeBadge.dataset.appNode = app.agent_id;
      if (!nodeOperable) nodeBadge.dataset.offline = "true";
      nodeBadge.textContent = nodeOperable ? nodeName : `${nodeName}（不可操作）`;
      nodeBadge.title = `所属节点：${nodeName}`;
      portNode.append(nodeBadge);
    }
    const ports = appPorts(app);
    const shownPorts = ports.slice(0, 3);
    shownPorts.forEach((port) => {
      const bit = document.createElement("span");
      bit.className = "app-port";
      bit.textContent = `:${port}`;
      bit.title = `已发布端口 ${port}`;
      portNode.append(bit);
    });
    if (ports.length > shownPorts.length) {
      const more = document.createElement("span");
      more.className = "app-port app-port-more";
      more.textContent = `+${ports.length - shownPorts.length}`;
      more.title = ports.slice(shownPorts.length).map((port) => `:${port}`).join(" ");
      portNode.append(more);
    }
    if (!ports.length) {
      const empty = document.createElement("span");
      empty.className = "app-port app-port-empty";
      empty.textContent = "无发布端口";
      portNode.append(empty);
    }
    if (app.runtime_summary && app.status === "运行中") {
      const runInfo = document.createElement("span");
      runInfo.className = "app-port app-port-count";
      runInfo.textContent = app.runtime_summary;
      portNode.append(runInfo);
    } else if (serviceCount > 1) {
      const count = document.createElement("span");
      count.className = "app-port app-port-count";
      count.textContent = `${serviceCount} 个服务`;
      portNode.append(count);
    }
    portNode.hidden = false;
  }
  const urlNode = card.querySelector("[data-app-url]");
  if (urlNode) {
    urlNode.replaceChildren();
    const hosts = [];
    if (app.rules_error) hosts.push("入口读取失败");
    else {
      (Array.isArray(app.rules) ? app.rules : []).forEach((rule) => {
        const forced = rule ? { ...rule, enabled: true } : null;
        const label = displayHost(publicURLFromRule(forced) || "");
        if (label && !hosts.includes(label)) hosts.push(label);
      });
    }
    if (!hosts.length) urlNode.hidden = true;
    else {
      const icon = document.createElement("span");
      icon.className = "app-card-url-icon";
      icon.setAttribute("aria-hidden", "true");
      icon.append(iconNode("globe"));
      const text = document.createElement("span");
      text.className = "app-card-url-text";
      const visibleHosts = hosts.slice(0, 2);
      text.textContent = visibleHosts.join(" · ") + (hosts.length > 2 ? ` +${hosts.length - 2}` : "");
      text.title = hosts.join("\n");
      urlNode.append(icon, text);
      urlNode.hidden = false;
    }
  }
  const detailButton = card.querySelector('[data-action="detail"]');
  // From the wide-screen rail, switching applications keeps the open section.
  const openDetail = () => { if (!busy && !detailButton?.disabled) showDetail(app.id, view === "detail" ? detailSection : "overview"); };
  const actionsHost = card.querySelector(".app-card-actions");
  const offered = new Map((Array.isArray(app.actions) ? app.actions : []).map((item) => [item.id, item]));
  const addShortcut = (action) => {
    if (!actionsHost || !action || !detailButton) return;
    const button = document.createElement("button");
    button.type = "button";
    button.className = "ui-btn ui-btn--secondary ui-btn--sm";
    button.dataset.action = action.id;
    button.textContent = action.label || action.id;
    const icon = cardActionIcons[action.id];
    if (icon) button.prepend(iconNode(icon));
    if (isFleetMode() && !nodeOperable) {
      button.disabled = true;
      button.title = "目标节点离线或未就绪，写操作已禁用";
    }
    button.addEventListener("click", (event) => {
      event.stopPropagation();
      runAppAction(app, action);
    });
    actionsHost.insertBefore(button, detailButton);
  };
  if (actionsHost && openURL && detailButton) {
    const link = document.createElement("a");
    link.className = "ui-btn ui-btn--secondary ui-btn--sm";
    link.dataset.action = "open";
    link.href = openURL;
    link.target = "_blank";
    link.rel = "noopener noreferrer";
    link.textContent = "打开";
    link.append(iconNode("external"));
    link.addEventListener("click", (event) => event.stopPropagation());
    actionsHost.insertBefore(link, detailButton);
  }
  addShortcut(offered.get("start"));
  if (hasUpdate) addShortcut(offered.get("update"));
  addShortcut(offered.get("restart"));
  addShortcut(offered.get("stop"));
  if (actionsHost && detailButton && typeof openAppMetaDialog === "function") {
    const metaBtn = document.createElement("button");
    metaBtn.type = "button";
    metaBtn.className = "ui-btn ui-btn--ghost ui-btn--icon ui-btn--sm";
    metaBtn.dataset.action = "edit-meta";
    metaBtn.title = "编辑元信息";
    metaBtn.setAttribute("aria-label", `编辑 ${app.meta?.display_name || app.name || app.id} 元信息`);
    metaBtn.append(iconNode("edit"));
    metaBtn.addEventListener("click", (event) => {
      event.stopPropagation();
      if (!busy) openAppMetaDialog(app);
    });
    actionsHost.insertBefore(metaBtn, detailButton);
  }
  if (detailButton) {
    detailButton.textContent = "详情";
    detailButton.addEventListener("click", (event) => {
      event.stopPropagation();
      openDetail();
    });
  }
  card.addEventListener("click", (event) => {
    if (event.target.closest("button, a, input, label")) return;
    if (batchMode && view === "list") {
      if (nodeOperable) toggleBatchApp(app.id);
      return;
    }
    openDetail();
  });
  card.addEventListener("keydown", (event) => {
    if (event.target !== card) return;
    if (event.key === "Enter" || event.key === " ") {
      event.preventDefault();
      if (batchMode && view === "list") {
        if (nodeOperable) toggleBatchApp(app.id);
        return;
      }
      openDetail();
    }
  });
  return card;
};

const fillCompose = (app, revision = composeDraft.revision) => {
  const owner = `${app.agent_id}/${app.id}`;
  // A refresh may start while clean and finish after typing. Neither a delayed
  // collection nor a same-app detail response may turn those edits into a baseline.
  if (composeDraftOwner === owner && (composeDraft.dirty || composeDraft.revision !== revision)) {
    showFormFeedback(composeForm, "已刷新应用状态，保留当前未提交的编辑。", "info");
    return;
  }
  clearFormFieldFeedback(composeForm);
  if (detailComposeInput) {
    detailComposeInput.value = app.compose || "";
    paintCodeEditor(detailComposeInput);
  }
  if (detailEnvInput) {
    detailEnvInput.value = app.env || "";
    paintCodeEditor(detailEnvInput);
  }
  if (detailAutoUpdateInput) detailAutoUpdateInput.checked = app.auto_update === true;
  composeFilledFor = app.id;
  composeDraftOwner = owner;
  envEditors.compose.syncFromTextarea();
  clearPreflight("compose");
  composeDraft.capture();
  updateDraftIndicators();
};

// R4: the overview is a fact band, the service images (the only place image
// updates and version policies live), compact entry/storage/backup blocks and a
// separate danger area. Destructive operations never sit beside the everyday ones.
const renderOverview = (app) => {
  if (!overviewPanel) return;
  overviewPanel.replaceChildren();
  const serviceViews = serviceImages(app);
  const services = serviceViews.length
    ? serviceViews.map((item) => item.name)
    : (Array.isArray(app.services) ? app.services.filter(Boolean) : []);
  const ports = appPorts(app);
  const rules = Array.isArray(app.rules) ? app.rules : [];
  const volumes = parseComposeVolumes(app.compose);
  const agent = effectiveAgentFor(app);
  const nodeOperable = isAppNodeReady(app);
  const version = appVersion(app);
  const image = splitImage(version);
  const restart = parseComposeScalar(app.compose, "restart");
  const user = parseComposeScalar(app.compose, "user");
  const hasUpdate = app.notice === "有新版本" || app.status === "有新版本";
  const statusValue = app.status && app.status !== "有新版本" ? app.status : (hasUpdate ? "有新版本" : "已停止");
  const statusTone = statusValue === "运行中" ? "success" : statusValue === "异常" ? "danger" : (statusValue === "部分异常" || statusValue === "有新版本") ? "warning" : statusValue === "发布中" ? "primary" : "muted";
  const actions = Array.isArray(app.actions) ? app.actions : [];
  const actionFor = (id) => actions.find((action) => action.id === id) || null;

  if (appRuntimeUnavailable(app)) {
    const notice = document.createElement("div");
    notice.className = "overview-runtime-notice";
    notice.dataset.tone = statusValue === "运行中" ? "muted" : "warning";
    notice.setAttribute("role", "status");
    const copy = document.createElement("div");
    copy.className = "overview-runtime-notice__copy";
    copy.append(iconNode("alert"));
    const copyBody = document.createElement("div");
    const heading = document.createElement("strong");
    heading.textContent = "实时状态暂不可用（显示上次已知状态）";
    const desc = document.createElement("p");
    desc.textContent = app.runtime_error || "暂时无法连接目标节点探测容器状态，请稍后重试。";
    copyBody.append(heading, desc);
    copy.append(copyBody);
    const retry = document.createElement("button");
    retry.type = "button";
    retry.className = "ui-btn ui-btn--secondary ui-btn--sm";
    retry.dataset.action = "retry-runtime";
    retry.append(iconNode("refresh"), document.createTextNode("重试探测"));
    retry.addEventListener("click", () => { if (!busy) refreshWorkspace({ forceRefresh: true }); });
    notice.append(copy, retry);
    overviewPanel.append(notice);
  } else if ((statusValue === "部分异常" || statusValue === "异常") && app.runtime_summary) {
    const notice = document.createElement("div");
    notice.className = "overview-runtime-notice";
    notice.dataset.tone = statusValue === "异常" ? "danger" : "warning";
    notice.setAttribute("role", "status");
    const copy = document.createElement("div");
    copy.className = "overview-runtime-notice__copy";
    copy.append(iconNode("alert"));
    const copyBody = document.createElement("div");
    const heading = document.createElement("strong");
    heading.textContent = statusValue === "部分异常" ? "部分容器异常" : "容器运行异常";
    const desc = document.createElement("p");
    desc.textContent = app.runtime_summary;
    copyBody.append(heading, desc);
    copy.append(copyBody);
    const retry = document.createElement("button");
    retry.type = "button";
    retry.className = "ui-btn ui-btn--secondary ui-btn--sm";
    retry.dataset.action = "retry-runtime";
    retry.append(iconNode("refresh"), document.createTextNode("刷新状态"));
    retry.addEventListener("click", () => { if (!busy) refreshWorkspace({ forceRefresh: true }); });
    notice.append(copy, retry);
    overviewPanel.append(notice);
  }

  if (isFleetMode() && !nodeOperable) {
    const notice = document.createElement("div");
    notice.className = "overview-runtime-notice";
    notice.dataset.tone = "danger";
    notice.setAttribute("role", "status");
    const copy = document.createElement("div");
    copy.className = "overview-runtime-notice__copy";
    copy.append(iconNode("alert"));
    const copyBody = document.createElement("div");
    const heading = document.createElement("strong");
    heading.textContent = "目标节点离线或 Docker 未就绪";
    const desc = document.createElement("p");
    desc.textContent = "当前仅可查看应用配置与状态，启停、更新与保存等写操作已禁用。";
    copyBody.append(heading, desc);
    copy.append(copyBody);
    notice.append(copy);
    overviewPanel.append(notice);
  }

  // A single fact band replaces the four statistic cards that used to push the
  // service list below the fold.
  const facts = document.createElement("dl");
  facts.className = "overview-facts";
  const addFact = (label, value, options = {}) => {
    const fact = document.createElement("div");
    fact.className = "overview-fact";
    const term = document.createElement("dt");
    term.textContent = label;
    const detail = document.createElement("dd");
    if (options.node) detail.append(options.node);
    else detail.textContent = value;
    if (options.status) {
      fact.dataset.status = options.status;
      detail.dataset.tone = options.tone || "muted";
    }
    fact.append(term, detail);
    facts.append(fact);
  };
  addFact("状态", statusValue, { status: statusValue, tone: statusTone });
  addFact("服务", String(services.length || 1));
  addFact("发布端口", ports.length ? ports.map((port) => `:${port}`).join(" ") : "无");
  addFact("HTTP 入口", app.rules_error ? "读取失败" : String(rules.length));
  overviewPanel.append(facts);

  // Workbench metadata strip (display_name, group, tags, note, pinned)
  if (typeof renderOverviewMetaCard === "function") {
    overviewPanel.append(renderOverviewMetaCard(app));
  }

  const sheet = document.createElement("div");
  sheet.className = "overview-sheet";
  const mainColumn = document.createElement("div");
  mainColumn.className = "overview-column";
  const railColumn = document.createElement("div");
  railColumn.className = "overview-column overview-column--rail";
  sheet.append(mainColumn, railColumn);

  const addBlock = (title, column, icon) => {
    const block = document.createElement("section");
    block.className = "overview-block";
    const heading = document.createElement("h3");
    const headingIcon = document.createElement("span");
    headingIcon.className = "overview-block__icon";
    headingIcon.append(iconNode(icon));
    const headingText = document.createElement("span");
    headingText.textContent = title;
    heading.append(headingIcon, headingText);
    const grid = document.createElement("dl");
    grid.className = "overview-grid";
    block.append(heading, grid);
    column.append(block);
    return block;
  };
  const rows = (block) => block.querySelector(".overview-grid");
  const addRow = (grid, label, value, options = {}) => {
    const dt = document.createElement("dt");
    dt.textContent = label;
    const dd = document.createElement("dd");
    if (options.node) dd.append(options.node);
    else dd.textContent = value;
    if (options.title) dd.title = options.title;
    if (options.mono) dd.classList.add("overview-mono");
    if (options.wide) {
      dt.classList.add("overview-grid__wide");
      dd.classList.add("overview-grid__wide");
    }
    grid.append(dt, dd);
  };

  const servicesBlock = document.createElement("section");
  servicesBlock.className = "overview-block overview-block--services";
  const servicesHeadRow = document.createElement("div");
  servicesHeadRow.className = "overview-block__head";
  const servicesHeading = document.createElement("h3");
  const servicesHeadingIcon = document.createElement("span");
  servicesHeadingIcon.className = "overview-block__icon";
  servicesHeadingIcon.append(iconNode("layers"));
  const servicesHeadingText = document.createElement("span");
  servicesHeadingText.textContent = "服务镜像";
  const servicesHeadingCount = document.createElement("span");
  servicesHeadingCount.className = "overview-block__count";
  servicesHeadingCount.textContent = String(serviceViews.length || services.length || 1);
  servicesHeading.append(servicesHeadingIcon, servicesHeadingText, servicesHeadingCount);
  // Image updates and version policies stay inside this block: the service rows
  // are the only image entry, so the detail header and the page bottom never
  // repeat them as a second primary action.
  const groups = actionGroups(app, { overview: true });
  if (isFleetMode() && !nodeOperable) {
    groups.forEach((group) => {
      group.querySelectorAll("button").forEach((btn) => {
        btn.disabled = true;
        btn.title = "目标节点离线或未就绪，写操作已禁用";
      });
    });
  }
  const groupByClass = (name) => groups.find((group) => group.classList.contains(name)) || null;
  const updateGroup = groupByClass("app-actions-primary");
  const secondaryGroup = groupByClass("app-actions-secondary");
  const dangerGroup = groupByClass("app-actions-danger");
  const servicesTools = document.createElement("div");
  servicesTools.className = "overview-services-tools";
  if (updateGroup) {
    updateGroup.classList.add("overview-services-update");
    const updateButton = updateGroup.querySelector('[data-action="update"]');
    if (updateButton) {
      updateButton.textContent = "更新镜像";
      // R1: the header carries the single filled primary of the detail view, so
      // the image update stays the emphasised secondary entry of this block.
      updateButton.classList.add("ui-btn--secondary");
    }
    servicesTools.append(updateGroup);
  }
  if (secondaryGroup) {
    secondaryGroup.classList.add("overview-services-secondary");
    servicesTools.append(secondaryGroup);
  }
  if (servicesTools.childNodes.length) servicesHeadRow.append(servicesHeading, servicesTools);
  else servicesHeadRow.append(servicesHeading);
  servicesBlock.append(servicesHeadRow);

  const imageNode = document.createElement("div");
  imageNode.className = "overview-image";
  const imageMark = document.createElement("span");
  imageMark.className = "overview-image__mark";
  imageMark.append(iconNode("container"));
  const imageCopy = document.createElement("span");
  imageCopy.className = "overview-image__copy";
  const imageName = document.createElement("span");
  imageName.className = "overview-mono";
  imageName.textContent = image.name;
  imageName.title = version;
  imageCopy.append(imageName);
  imageNode.append(imageMark, imageCopy, copyIconButton(version, "主镜像"));
  if (image.digest) {
    const digest = chip(image.digest.slice(0, 12));
    digest.className = "chip app-version";
    digest.title = version;
    imageNode.append(digest);
  }

  if (serviceViews.length) {
    const list = document.createElement("div");
    list.className = "overview-services";
    serviceViews.forEach((service) => {
      const item = document.createElement("article");
      item.className = "overview-service";
      const versionState = String(service.version_state || "").trim();
      if (versionState) item.dataset.versionState = versionState;

      // Tier 1: service identity + inline runtime/health state + image + policy notes + version flag
      const head = document.createElement("div");
      head.className = "overview-service-head";
      const serviceMark = document.createElement("span");
      serviceMark.className = "overview-service__icon";
      serviceMark.append(iconNode("image"));
      const identity = document.createElement("div");
      identity.className = "overview-service__identity";

      const titleRow = document.createElement("div");
      titleRow.className = "overview-service__title-row";
      const name = document.createElement("strong");
      name.textContent = service.name;
      titleRow.append(name);

      const runtimeRow = document.createElement("div");
      runtimeRow.className = "overview-service-runtime";
      const rtMeta = runtimeStateMeta(service.runtime_state, service.health, service.exit_code);
      if (rtMeta) {
        const rtBadge = document.createElement("span");
        rtBadge.className = "service-runtime-badge ui-badge";
        rtBadge.dataset.runtimeState = rtMeta.state;
        rtBadge.dataset.tone = rtMeta.tone;
        rtBadge.textContent = rtMeta.label;
        runtimeRow.append(rtBadge);
      } else if (appRuntimeUnavailable(app)) {
        const rtBadge = document.createElement("span");
        rtBadge.className = "service-runtime-badge ui-badge";
        rtBadge.dataset.runtimeState = "unknown";
        rtBadge.dataset.tone = "muted";
        rtBadge.textContent = "状态未知";
        runtimeRow.append(rtBadge);
      }
      const healthMeta = serviceHealthMeta(service.health);
      if (healthMeta) {
        const hBadge = document.createElement("span");
        hBadge.className = "service-health-badge ui-badge";
        hBadge.dataset.health = healthMeta.health;
        hBadge.dataset.tone = healthMeta.tone;
        hBadge.textContent = healthMeta.label;
        runtimeRow.append(hBadge);
      }
      const rtText = String(service.runtime_text || "").trim();
      const exitDetail = service.exit_code && !rtText.includes(String(service.exit_code)) ? `退出码 ${service.exit_code}` : "";
      const summaryText = [rtText, exitDetail].filter(Boolean).join(" · ");
      if (summaryText) {
        const statusText = document.createElement("span");
        statusText.className = "service-runtime-text";
        statusText.textContent = summaryText;
        statusText.title = summaryText;
        runtimeRow.append(statusText);
      }
      if (runtimeRow.childNodes.length) titleRow.append(runtimeRow);
      identity.append(titleRow);

      const imageRow = document.createElement("div");
      imageRow.className = "overview-service__image-row";
      const imageNameNode = document.createElement("span");
      imageNameNode.className = "overview-mono";
      imageNameNode.textContent = service.image || service.tag || "未解析镜像";
      imageRow.append(imageNameNode);
      const serviceImage = service.image || service.tag || "";
      if (serviceImage) imageRow.append(copyIconButton(serviceImage, `镜像 ${service.name}`, "ui-btn ui-btn--ghost ui-btn--icon ui-btn--sm overview-service-copy"));
      const releaseUrl = service.release_url || (window.DockerAppCatalog ? window.DockerAppCatalog.releaseUrlForImage(serviceImage) : "");
      if (releaseUrl) {
        const relLink = document.createElement("a");
        relLink.className = "overview-release-link";
        relLink.href = releaseUrl;
        relLink.target = "_blank";
        relLink.rel = "noopener noreferrer";
        relLink.title = "查看上游镜像版本与发布说明";
        relLink.append(document.createTextNode("上游版本"), iconNode("external"));
        imageRow.append(relLink);
      }
      identity.append(imageRow);

      const tools = document.createElement("div");
      tools.className = "overview-service-tools";
      const latest = String(service.latest || "").trim();
      if (latest && latest !== service.tag) {
        const release = document.createElement("p");
        release.className = "service-policy-summary";
        release.textContent = `仓库最新：${latest}`;
        tools.append(release);
      }
      if (service.lock) {
        const currentPolicy = document.createElement("p");
        currentPolicy.className = "service-policy-summary";
        currentPolicy.textContent = `锁定：${service.lock}`;
        tools.append(currentPolicy);
      }
      const ignored = persistedIgnoredTags(service);
      if (ignored.length) {
        const ignoreLine = document.createElement("p");
        ignoreLine.className = "service-policy-summary";
        ignoreLine.textContent = `忽略：${ignored.join("、")}`;
        tools.append(ignoreLine);
      }
      const candidateTags = (service.candidates || []).map((candidate) => candidate.tag).filter(Boolean);
      if (candidateTags.length) {
        const candidates = document.createElement("p");
        candidates.className = "service-candidates";
        const label = document.createElement("span");
        label.textContent = "候选：";
        candidates.append(label);
        candidateTags.slice(0, 3).forEach((tag) => {
          const code = document.createElement("code");
          code.textContent = tag;
          candidates.append(code);
        });
        if (candidateTags.length > 3) {
          const more = document.createElement("span");
          more.textContent = `还有 ${candidateTags.length - 3} 个，在版本策略中选择`;
          candidates.append(more);
        }
        tools.append(candidates);
      }
      if (tools.childNodes.length) identity.append(tools);

      head.append(serviceMark, identity);
      const status = serviceImageStatus(service);
      if (status.text) {
        const flag = document.createElement("p");
        flag.className = "overview-service-flag";
        flag.dataset.state = status.state;
        flag.textContent = status.text;
        head.append(flag);
      }
      item.append(head);

      // Tier 2: aligned CPU / MEM / Net / Block / PIDs metrics strip
      if (typeof renderServiceStatsRow === "function") {
        const statsBar = renderServiceStatsRow(app, service.name);
        if (statsBar) item.append(statsBar);
      }

      // Tier 3: unified action bar (state-aware lifecycle on left, logs/inspect/policy/update on right)
      const actionBar = document.createElement("div");
      actionBar.className = "overview-service-bar";
      if (typeof renderServiceLifecycleBar === "function") {
        actionBar.append(renderServiceLifecycleBar(app, service, nodeOperable));
      }
      const serviceActions = document.createElement("div");
      serviceActions.className = "overview-service-actions";
      const logsJump = actionButton({ id: "service-logs" }, "ui-btn ui-btn--ghost ui-btn--sm", "查看日志");
      logsJump.dataset.service = service.name;
      logsJump.prepend(iconNode("terminal"));
      logsJump.addEventListener("click", () => { if (!busy) openServiceLogs(service.name); });
      serviceActions.append(logsJump);
      if (typeof openInspectDrawer === "function") {
        const inspectBtn = document.createElement("button");
        inspectBtn.type = "button";
        inspectBtn.className = "ui-btn ui-btn--ghost ui-btn--sm overview-service-inspect-btn";
        inspectBtn.dataset.serviceInspect = service.name;
        inspectBtn.append(iconNode("search"), document.createTextNode("容器详情"));
        inspectBtn.addEventListener("click", () => openInspectDrawer(app, service.name));
        serviceActions.append(inspectBtn);
      }
      const manage = actionButton({ id: "service-policy" }, "ui-btn ui-btn--secondary ui-btn--sm", "管理版本策略");
      manage.dataset.service = service.name;
      if (isFleetMode() && !nodeOperable) manage.disabled = true;
      manage.addEventListener("click", () => saveServicePolicy(app, service.name));
      serviceActions.append(manage);
      if (service.update && (service.candidates || []).length && (app.actions || []).some((action) => action.id === "update")) {
        const update = actionButton({id:"service-update"}, "ui-btn ui-btn--secondary ui-btn--sm", "更新此服务");
        update.dataset.service = service.name;
        if (isFleetMode() && !nodeOperable) update.disabled = true;
        update.addEventListener("click", () => runAppAction(app, {id:"update", service:service.name}));
        serviceActions.append(update);
      }
      actionBar.append(serviceActions);
      item.append(actionBar);
      list.append(item);
    });
    servicesBlock.append(list);
  } else {
    const imageCard = document.createElement("div");
    imageCard.className = "overview-image-card";
    imageCard.append(imageNode);
    const serviceCopy = document.createElement("p");
    serviceCopy.className = "service-policy-summary";
    serviceCopy.textContent = `服务：${services.length ? services.join(" · ") : app.id}`;
    imageCard.append(serviceCopy);
    servicesBlock.append(imageCard);
  }
  if (!actionFor("rollback")) {
    const history = document.createElement("p");
    history.className = "hint rollback-unavailable";
    history.textContent = "当前没有可用的回滚操作；有上一部署记录且节点可执行时才能回滚。";
    servicesBlock.append(history);
  }
  mainColumn.append(servicesBlock);

  const run = addBlock("运行参数", mainColumn, "pulse");
  addRow(rows(run), "节点", agentDisplayName(agent) || app.agent_id || "未绑定节点");
  if (app.runtime_summary) addRow(rows(run), "容器状态", app.runtime_summary);
  if (ports.length) {
    const list = document.createElement("div");
    list.className = "overview-chips";
    ports.forEach((port) => {
      const bit = chip(String(port));
      bit.className = "app-port";
      list.append(bit);
    });
    addRow(rows(run), "端口", "", { node: list });
  } else {
    addRow(rows(run), "端口", "无发布端口");
  }
  if (restart) addRow(rows(run), "重启策略", restart);
  if (user) addRow(rows(run), "容器用户", user);
  addRow(rows(run), "自动更新", app.auto_update === true ? "已开启" : "默认关闭");
  if (hasUpdate) addRow(rows(run), "更新", "镜像有新版本");
  const configActions = document.createElement("div");
  configActions.className = "overview-config-actions";
  const cloneBtn = document.createElement("button");
  cloneBtn.type = "button";
  cloneBtn.className = "ui-btn ui-btn--secondary ui-btn--sm";
  cloneBtn.dataset.action = "clone";
  cloneBtn.append(iconNode("copy"), document.createTextNode("克隆应用"));
  cloneBtn.disabled = busy || !(agentsCache.some((item) => isAgentOnline(item)) || (!isFleetMode() && agentOnline && engineReady));
  cloneBtn.addEventListener("click", () => { if (!busy) openCloneApp(app); });
  const exportYamlBtn = document.createElement("button");
  exportYamlBtn.type = "button";
  exportYamlBtn.className = "ui-btn ui-btn--secondary ui-btn--sm";
  exportYamlBtn.dataset.action = "export-compose";
  exportYamlBtn.append(iconNode("download"), document.createTextNode("导出 compose.yaml"));
  exportYamlBtn.addEventListener("click", () => { if (!busy) exportAppCompose(app); });
  const exportEnvBtn = document.createElement("button");
  exportEnvBtn.type = "button";
  exportEnvBtn.className = "ui-btn ui-btn--secondary ui-btn--sm";
  exportEnvBtn.dataset.action = "export-env";
  exportEnvBtn.append(iconNode("download"), document.createTextNode("导出 .env"));
  exportEnvBtn.addEventListener("click", () => { if (!busy) exportAppEnv(app); });
  configActions.append(cloneBtn, exportYamlBtn, exportEnvBtn);
  run.append(configActions);

  const net = addBlock("HTTP 入口", railColumn, "globe");
  if (app.rules_error) addRow(rows(net), "读取状态", app.rules_error);
  if (rules.length) {
    const list = document.createElement("div");
    list.className = "overview-links";
    rules.forEach((rule) => {
      const domain = String(rule.domain || "").trim();
      const openURL = rule.enabled === false ? "" : firstEnabledRuleURL({ rules: [rule] });
      const entry = document.createElement("div");
      entry.className = "overview-rule";
      entry.dataset.enabled = rule.enabled === false ? "false" : "true";
      const mark = document.createElement("span");
      mark.className = "overview-rule__icon";
      mark.append(iconNode("globe"));
      entry.append(mark);
      if (openURL) {
        const link = document.createElement("a");
        link.href = openURL;
        link.target = "_blank";
        link.rel = "noopener noreferrer";
        link.className = "http-rule-open";
        link.textContent = displayHost(openURL) || domain || openURL;
        entry.append(link);
      } else {
        const span = document.createElement("span");
        span.className = "overview-rule__domain";
        span.textContent = domain ? `${domain}${rule.enabled === false ? "（已停用）" : ""}` : "未命名入口";
        entry.append(span);
      }
      list.append(entry);
    });
    addRow(rows(net), "域名", "", { node: list, wide: true });
  } else if (!app.rules_error) {
    addRow(rows(net), "域名", "未配置 HTTP 入口");
  }

  const store = addBlock("存储", railColumn, "database");
  const mounts = Array.isArray(app.mounts) && app.mounts.length
    ? app.mounts
    : volumes.map((volume) => ({ source: volume.source, target: volume.target, kind: "" }));
  const mountKindLabel = (kind) => (kind === "relative" ? "工作区" : kind === "named" ? "命名卷" : kind === "host" ? "宿主机" : "");
  if (mounts.length) {
    const list = document.createElement("ul");
    list.className = "overview-mounts";
    mounts.forEach((mount) => {
      const item = document.createElement("li");
      const src = document.createElement("span");
      src.className = "overview-mono";
      src.textContent = mount.source;
      item.append(src);
      if (mount.target) {
        const arrow = document.createElement("span");
        arrow.className = "overview-arrow";
        arrow.textContent = "→";
        const dst = document.createElement("span");
        dst.className = "overview-mono";
        dst.textContent = mount.target;
        item.append(arrow, dst);
      }
      const kindText = mountKindLabel(mount.kind);
      if (kindText) {
        const tag = document.createElement("span");
        tag.className = "overview-mount-kind";
        tag.dataset.kind = mount.kind;
        tag.textContent = kindText;
        item.append(tag);
      }
      list.append(item);
    });
    addRow(rows(store), "数据卷", "", { node: list, wide: true });
  } else {
    addRow(rows(store), "数据卷", "无数据卷");
  }

  const backup = app.backup || null;
  const records = Array.isArray(app.backups) ? app.backups : [];
  const repositories = Array.isArray(backup?.repositories) ? backup.repositories : [];
  const defaultRepo = repositories.find((repo) => repo.id === backup?.default_repository_id)
    || repositories.find((repo) => repo.is_default)
    || repositories[0]
    || null;
  const backupBlock = addBlock("备份摘要", railColumn, "database");
  const poolSummary = !backup
    ? "备份服务不可用"
    : repositories.length
      ? `${repositories.length} 个 S3 仓库${defaultRepo ? `（默认：${defaultRepo.name || defaultRepo.id}）` : ""}`
      : "未配置 S3 仓库";
  addRow(rows(backupBlock), "仓库池", poolSummary);
  addRow(rows(backupBlock), "快照", app.backups_error ? "读取失败" : `${records.length} 条`);
  const latestBackup = records[0] || null;
  addRow(rows(backupBlock), "最近", latestBackup
    ? `${formatBackupTime(latestBackup.created)} · ${formatBackupSize(latestBackup.size_bytes)}`
    : app.backups_error ? "读取失败" : "还没有备份记录");
  const backupActions = document.createElement("div");
  backupActions.className = "overview-backup-actions";
  const manageBackups = document.createElement("button");
  manageBackups.type = "button";
  manageBackups.className = "ui-btn ui-btn--secondary ui-btn--sm overview-backup-link";
  manageBackups.textContent = "管理备份";
  manageBackups.addEventListener("click", () => { if (!busy) setDetailSection("backup"); });
  backupActions.append(manageBackups);
  if (backup && repositories.length === 0) {
    const setupRepo = document.createElement("button");
    setupRepo.type = "button";
    setupRepo.className = "ui-btn ui-btn--ghost ui-btn--sm";
    setupRepo.textContent = "配置 S3 仓库";
    setupRepo.addEventListener("click", () => { if (!busy) openBackupCenter("repos"); });
    backupActions.append(setupRepo);
  }
  backupBlock.append(backupActions);

  overviewPanel.append(sheet);

  if (dangerGroup) {
    const danger = document.createElement("section");
    danger.className = "overview-danger";
    danger.setAttribute("aria-label", "危险区");
    const dangerCopy = document.createElement("div");
    dangerCopy.className = "overview-danger__copy";
    const dangerTitle = document.createElement("h3");
    dangerTitle.textContent = "危险区";
    const dangerText = document.createElement("p");
    dangerText.className = "overview-danger-copy";
    dangerText.textContent = "删除会先清理关联 HTTP 入口，再停止容器并删除应用工作区，且无法撤销。";
    dangerCopy.append(dangerTitle, dangerText);
    danger.append(dangerCopy, dangerGroup);
    overviewPanel.append(danger);
  }
};
const runHTTPAction = async (app, action, body, form) => {
  if (busy || (!isFleetMode() && selectedAgentID !== app.agent_id) || !isAppNodeReady(app)) return;
  const deleting = action === "http-rule-delete";
  const trigger = document.activeElement;
  setBusy(true);
  busyFocusTarget = trigger;
  try {
    const target = deleting ? body.domain : `${body.domain} → 发布端口 ${body.port}`;
    if (!(await askConfirm({
      title: deleting ? "删除入口" : "添加入口",
      body: `节点 ${agentDisplayName(effectiveAgentFor(app)) || app.agent_id || ""} · 应用 ${app.id}\n${target}\n${deleting ? "删除后此入口停止提供访问。" : "确认将此域名绑定到所选发布端口。"}取消不会更改规则。`,
      confirm: deleting ? "删除" : "创建", cancel: "取消", danger: deleting,
    }))) { showStatus("已取消，规则未更改。", false); return; }
    const payload = deleting ? {rule_ref:body.rule_ref} : {domain:body.domain,port:body.port};
    await sendPluginJSON(`api/apps/${encodeURIComponent(app.id)}/${action}`, payload);
    form?.reset();
    const message = deleting ? "已删除 HTTP 规则。" : "已创建 HTTP 规则。";
    showStatus(message, false);
    try {
      if (await renderWorkspace() === false) throw new Error("入口或应用信息未能刷新");
      showStatus(message, false);
    } catch (error) { showStatus(`${message}但页面刷新失败：${error.message}`, true, "partial"); }
  } catch (error) {
    const feedback = httpPanel.querySelector("#http-feedback");
    if (feedback) { feedback.hidden = false; feedback.textContent = error.message; }
    showStatus(error.message, true);
  } finally { setBusy(false); }
};

// R8: the domain and port are checked next to their own fields, so an invalid
// entry never reaches the host and a host failure keeps the typed values.
const ingressDomainProblem = (value) => {
  const raw = String(value || "").trim();
  if (!raw) return "请填写入口域名，例如 app.example.com。";
  if (/\s/.test(raw)) return "入口域名不能包含空格。";
  const lower = raw.toLocaleLowerCase();
  let host = raw;
  if (lower.startsWith("https://")) host = raw.slice(8);
  else if (lower.startsWith("http://")) host = raw.slice(7);
  else if (raw.includes("://")) return "入口域名只支持 http:// 或 https:// 前缀。";
  host = host.split(/[/?#]/, 1)[0];
  if (!host) return "请填写入口域名，例如 app.example.com。";
  if (host.includes("@")) return "入口域名不能包含账号信息。";
  if (host.length > 253) return "入口域名过长，最多 253 个字符。";
  if (/^\[[0-9a-fA-F:.]+\](?::\d+)?$/.test(host)) return "";
  const hostName = host.split(":")[0];
  const labels = hostName.split(".");
  const valid = hostName.length > 0 && hostName.length <= 253 && labels.every((label) => /^[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?$/i.test(label));
  if (!valid) return "入口域名格式不正确，例如 app.example.com。";
  return "";
};

const renderHTTP = (app) => {
  if (!httpPanel) return;
  const owner = `${app.agent_id}/${app.id}`;
  const draft = httpPanel.dataset.owner === owner ? {
    domain:httpPanel.querySelector('input[name="domain"]')?.value || "",
    port:httpPanel.querySelector('select[name="port"]')?.value || "",
  } : null;
  httpPanel.replaceChildren();
  httpPanel.dataset.owner = owner;
  const ports = appPorts(app);
  const rules = Array.isArray(app.rules) ? app.rules : [];

  const head = document.createElement("div");
  head.className = "section-head";
  const headCopy = document.createElement("div");
  const kicker = document.createElement("p");
  kicker.className = "section-kicker";
  kicker.textContent = "INGRESS";
  const title = document.createElement("h3");
  title.textContent = "HTTP 入口";
  const headCopyLine = document.createElement("p");
  headCopyLine.className = "section-copy";
  headCopyLine.textContent = "每个域名绑定一个已发布端口，规则可以单独打开、复制或删除。";
  headCopy.append(kicker, title, headCopyLine);
  const retry = actionButton({id:"refresh-http"}, "ui-btn ui-btn--secondary ui-btn--sm", "刷新入口");
  retry.prepend(iconNode("refresh"));
  retry.addEventListener("click", () => { if (!busy) showDetail(app.id, "http"); });
  head.append(headCopy, retry);
  httpPanel.append(head);

  const feedback = document.createElement("p");
  feedback.id = "http-feedback";
  feedback.className = "resource-error";
  feedback.setAttribute("role", "alert");
  feedback.textContent = app.rules_error || "";
  feedback.hidden = !app.rules_error;
  httpPanel.append(feedback);

  if (rules.length) {
    const ruleList = document.createElement("ul");
    ruleList.className = "http-rules";
    rules.forEach((rule) => {
      const item = document.createElement("li");
      item.dataset.ruleRef = rule.ref || "";
      item.dataset.enabled = rule.enabled === false ? "false" : "true";
      const mark = document.createElement("span");
      mark.className = "http-rule-mark";
      mark.append(iconNode(rule.enabled === false ? "close" : "globe"));
      const main = document.createElement("div");
      main.className = "http-rule-main";
      const identity = document.createElement("div");
      identity.className = "http-rule-identity";
      const label = document.createElement("strong");
      label.textContent = rule.domain || "未命名入口";
      identity.append(label);
      const backendPort = backendPortFromRule(rule);
      if (backendPort) identity.append(chip(`发布端口 ${backendPort}`));
      const state = chip(rule.enabled === false ? "已停用" : "已启用");
      state.dataset.state = rule.enabled === false ? "off" : "on";
      identity.append(state);
      main.append(identity);
      const openURL = publicURLFromRule(rule);
      const target = document.createElement("p");
      target.className = "http-rule-target";
      target.textContent = openURL ? `访问目标：${openURL}` : "已停用，不提供访问链接";
      main.append(target);
      const actions = document.createElement("div");
      actions.className = "http-rule-actions";
      if (openURL) {
        const link = document.createElement("a");
        link.className = "http-rule-open";
        link.href = openURL;
        link.target = "_blank";
        link.rel = "noopener noreferrer";
        link.textContent = "打开";
        actions.append(link);
      }
      if (rule.domain) actions.append(copyIconButton(rule.domain, "入口域名"));
      if (rule.ref) {
        const deleteRule = actionButton({id:"delete-http"}, "ui-btn ui-btn--danger-soft ui-btn--sm", "删除");
        if (isFleetMode() && !isAppNodeReady(app)) {
          deleteRule.disabled = true;
          deleteRule.title = "目标节点离线或未就绪，写操作已禁用";
        }
        deleteRule.addEventListener("click", () => runHTTPAction(app, "http-rule-delete", {rule_ref:rule.ref,domain:rule.domain || rule.ref}));
        actions.append(deleteRule);
      }
      item.append(mark, main, actions);
      ruleList.append(item);
    });
    httpPanel.append(ruleList);
  } else if (!app.rules_error) {
    const empty = document.createElement("p");
    empty.className = "http-empty";
    empty.append(iconNode("globe"));
    empty.append(document.createTextNode("还没有 HTTP 入口。配置域名后可从外网访问这个应用。"));
    httpPanel.append(empty);
  }

  if (ports.length) {
    const form = document.createElement("form");
    form.className = "http-form";
    form.id = "http-rule-form";
    // Field-level messages replace the browser bubble so the reason stays next
    // to the control it belongs to.
    form.noValidate = true;
    const formCopy = document.createElement("div");
    formCopy.className = "http-form-copy";
    const formTitle = document.createElement("p");
    formTitle.className = "http-form-title";
    formTitle.textContent = "添加入口";
    const formHint = document.createElement("p");
    formHint.className = "hint";
    formHint.textContent = "把域名绑定到一个已发布端口。保存后会创建宿主 HTTP 规则。";
    formCopy.append(formTitle, formHint);
    const portField = document.createElement("div");
    portField.className = "ui-field";
    const portLabel = document.createElement("label");
    portLabel.textContent = "发布端口";
    portLabel.htmlFor = "http-rule-port";
    const portSelect = document.createElement("select");
    portSelect.className = "ui-select";
    portSelect.id = "http-rule-port";
    portSelect.name = "port";
    ports.forEach((port) => {
      const option = document.createElement("option");
      option.value = String(port); option.textContent = String(port);
      portSelect.append(option);
    });
    if (draft && ports.some((port) => String(port) === draft.port)) portSelect.value = draft.port;
    portField.append(portLabel, portSelect);
    const domainField = document.createElement("div");
    domainField.className = "ui-field";
    const domainLabel = document.createElement("label");
    domainLabel.textContent = "入口域名";
    domainLabel.htmlFor = "http-rule-domain";
    const domain = document.createElement("input");
    domain.className = "ui-input";
    domain.id = "http-rule-domain";
    domain.name = "domain";
    domain.required = true;
    domain.autocomplete = "off";
    domain.spellcheck = false;
    domain.placeholder = "app.example.com";
    domain.value = draft?.domain || "";
    domainField.append(domainLabel, domain);
    const submit = document.createElement("button");
    submit.type = "submit";
    submit.className = "ui-btn ui-btn--sm";
    submit.textContent = "添加入口";
    submit.prepend(iconNode("plus"));
    const httpWritable = !isFleetMode() || isAppNodeReady(app);
    if (!httpWritable) {
      portSelect.disabled = true;
      domain.disabled = true;
      submit.disabled = true;
      submit.title = "目标节点离线或未就绪，写操作已禁用";
    }
    const fields = document.createElement("div");
    fields.className = "http-form-fields";
    fields.append(portField, domainField, submit);
    form.append(formCopy, fields);
    domain.addEventListener("input", () => clearFieldFeedback(domain));
    form.addEventListener("submit", (event) => {
      event.preventDefault();
      if (busy || !isAppNodeReady(app)) return;
      clearFormFieldFeedback(form);
      const problem = ingressDomainProblem(domain.value);
      if (problem) {
        showFieldFeedback(domain, problem);
        domain.focus();
        return;
      }
      const chosen = String(portSelect.value || "");
      if (!ports.some((port) => String(port) === chosen)) {
        showFieldFeedback(portSelect, "请选择一个已发布的端口。");
        portSelect.focus();
        return;
      }
      runHTTPAction(app, "http-rule", {domain:domain.value.trim(),port:Number(chosen)}, form);
    });
    httpPanel.append(form);
  } else {
    const hint = document.createElement("p");
    hint.className = "hint http-no-ports";
    hint.textContent = "没有发布端口，暂不能添加入口。";
    httpPanel.append(hint);
  }
};
const formatBackupSize = (size) => {
  const value = Number(size);
  if (!Number.isFinite(value) || value < 0) return "";
  if (value < 1024) return `${value} B`;
  if (value < 1024 ** 2) return `${(value / 1024).toFixed(1)} KiB`;
  if (value < 1024 ** 3) return `${(value / 1024 ** 2).toFixed(1)} MiB`;
  return `${(value / 1024 ** 3).toFixed(2)} GiB`;
};

const formatCompactTime = (input, { seconds = false, timeOnly = false } = {}) => {
  if (input === null || input === undefined || input === "") return "";
  let d = null;
  if (input instanceof Date) {
    d = input;
  } else {
    const ts = parseAgentTime(input);
    d = ts ? new Date(ts) : new Date(input);
  }
  if (!d || Number.isNaN(d.getTime())) return String(input || "");
  const pad = (n) => String(n).padStart(2, "0");
  const hh = pad(d.getHours());
  const mm = pad(d.getMinutes());
  const ss = pad(d.getSeconds());
  const timePart = seconds ? `${hh}:${mm}:${ss}` : `${hh}:${mm}`;
  if (timeOnly) return timePart;
  const yyyy = d.getFullYear();
  const mo = pad(d.getMonth() + 1);
  const dd = pad(d.getDate());
  return `${yyyy}-${mo}-${dd} ${timePart}`;
};
window.DockerAppFormatCompactTime = formatCompactTime;

const formatBackupTime = (created) => formatCompactTime(created);

const backupAgentName = (agentID) => {
  const known = agentsCache.find((agent) => agent && agent.id === agentID);
  return known ? agentDisplayName(known) : (agentID || "—");
};

const onlineBackupAgents = () => agentsCache.filter((agent) => isAgentOnline(agent));

let backupCenterState = { repositories: [], default_repository_id: "", records: [], records_error: "" };
let backupCenterTab = "snapshots";
let backupCenterFilters = { query: "", repo: "", app: "" };
let backupCenterSeq = 0;
let backupCenterAgentOverride = "";
let backupCenterReturn = null;
const backupRepoInlineStatus = new Map();
let backupRepoEditingID = "";
let backupRepoIdTouched = false;
let restoreRecord = null;
let restoreSubmitting = false;

const pickBackupExecutionAgent = (preferredAgentID = "") => {
  const online = onlineBackupAgents();
  if (!online.length) return "";
  const candidates = [backupCenterAgentOverride, preferredAgentID, selectedAgentID].filter(Boolean);
  for (const id of candidates) {
    if (online.some((agent) => agent.id === id)) return id;
  }
  return online[0].id;
};

const isBackupCenterS3Tab = (tab = backupCenterTab) => tab === "snapshots" || tab === "repos";

const syncBackupCenterAgentPicker = () => {
  const online = onlineBackupAgents();
  const s3Tab = isBackupCenterS3Tab();
  if (backupCenterOfflineNotice) backupCenterOfflineNotice.hidden = !s3Tab || online.length > 0;
  if (!backupCenterAgent || !backupCenterAgentWrap) return;
  backupCenterAgent.replaceChildren();
  online.forEach((agent) => {
    const option = document.createElement("option");
    option.value = agent.id;
    option.textContent = agentDisplayName(agent);
    backupCenterAgent.append(option);
  });
  const active = pickBackupExecutionAgent();
  if (active) backupCenterAgent.value = active;
  backupCenterAgentWrap.hidden = !s3Tab || online.length <= 1;
};

const backupRecordSummary = (record) => [
  formatBackupTime(record.created),
  formatBackupSize(record.size_bytes),
  record.repository_name || record.repository_id || "",
].filter(Boolean).join(" · ");

const syncRestoreSubmitState = () => {
  if (!restoreConfirm || !restoreRecord) return;
  const agentID = restoreAgent ? String(restoreAgent.value || "").trim() : "";
  const needsConfirm = restoreRecord.app_exists === true;
  const typed = restoreConfirmInput ? restoreConfirmInput.value.trim() : "";
  const confirmed = !needsConfirm || typed === restoreRecord.app_id;
  restoreConfirm.disabled = restoreSubmitting || !agentID || !confirmed;
};

const renderRestoreAgentOptions = (preferredAgentID = "", preserveSelection = false) => {
  if (!restoreAgent) return;
  const previous = preserveSelection ? restoreAgent.value : "";
  restoreAgent.replaceChildren();
  const online = [];
  const offline = [];
  agentsCache.forEach((agent) => {
    if (isAgentOnline(agent)) online.push(agent);
    else offline.push(agent);
  });
  const ordered = [...online, ...offline];
  ordered.forEach((agent) => {
    const option = document.createElement("option");
    option.value = agent.id;
    const isOnline = isAgentOnline(agent);
    const engine = cachedEngine(agent.id);
    const suffix = !isOnline
      ? "（离线）"
      : engine?.ready
        ? "（Docker 就绪）"
        : engine && !engine.ready
          ? "（Docker 未就绪）"
          : "（在线）";
    option.textContent = `${agentDisplayName(agent)} · ${agent.id}${suffix}`;
    option.disabled = !isOnline;
    restoreAgent.append(option);
  });
  if (!online.length) {
    const empty = document.createElement("option");
    empty.value = "";
    empty.textContent = "当前没有在线节点";
    restoreAgent.append(empty);
  }
  const desired = [previous, preferredAgentID, selectedAgentID].find((id) => id && online.some((a) => a.id === id))
    || (online[0]?.id || "");
  restoreAgent.value = desired;
  syncRestoreAgentHint();
  syncRestoreSubmitState();
};

const syncRestoreAgentHint = () => {
  if (!restoreAgentHint) return;
  const id = restoreAgent ? String(restoreAgent.value || "").trim() : "";
  if (!id) {
    restoreAgentHint.textContent = "需要至少一台在线且 Docker 就绪的节点来执行恢复。";
    return;
  }
  const engine = cachedEngine(id);
  if (engine?.ready) {
    restoreAgentHint.textContent = `目标节点 Docker${engine.version ? ` ${engine.version}` : ""} 已就绪，支持直接恢复（包括 0 应用的新节点）。`;
  } else if (engine && !engine.ready) {
    restoreAgentHint.textContent = "目标节点 Docker 未就绪，请先安装或启动 Docker，或选择其他就绪节点。";
  } else {
    restoreAgentHint.textContent = "恢复会在目标节点重建工作区、恢复命名卷并启动应用（支持 0 应用新节点）。";
  }
};

const openRestoreDialog = (record) => {
  if (!record || !restoreDialog || typeof restoreDialog.showModal !== "function") return;
  if (restoreDialog.open) return;
  if (record.repository_missing) {
    showStatus("该快照所属的 S3 仓库已被删除，无法执行恢复。", true);
    return;
  }
  restoreRecord = record;
  restoreSubmitting = false;
  if (restoreFeedback) { restoreFeedback.hidden = true; restoreFeedback.textContent = ""; }
  if (restoreCopy) {
    restoreCopy.textContent = record.app_exists
      ? `将从 S3 仓库恢复应用 ${record.app_id} 并替换当前运行实例。`
      : `应用 ${record.app_id} 当前不在集群中，将直接恢复为新托管应用。`;
  }
  if (restoreSummary) {
    restoreSummary.replaceChildren();
    const addItem = (label, value, badgeText) => {
      const dt = document.createElement("dt");
      dt.textContent = label;
      const dd = document.createElement("dd");
      dd.append(document.createTextNode(value));
      if (badgeText) {
        const badge = document.createElement("span");
        badge.className = "ui-badge ui-badge--warning ui-badge--plain";
        badge.style.marginLeft = "0.4rem";
        badge.textContent = badgeText;
        dd.append(badge);
      }
      restoreSummary.append(dt, dd);
    };
    addItem("应用 ID", record.app_id, record.app_exists ? "" : "已删除");
    addItem("S3 仓库", record.repository_name || record.repository_id || "—");
    addItem("创建时间", formatBackupTime(record.created));
    addItem("归档大小", formatBackupSize(record.size_bytes));
    if (record.note) addItem("备注", record.note);
  }
  const overwrite = record.app_exists === true;
  if (restoreFreshNote) restoreFreshNote.hidden = overwrite;
  if (restoreOverwriteBox) restoreOverwriteBox.hidden = !overwrite;
  if (restoreOverwriteDesc && overwrite) {
    restoreOverwriteDesc.textContent = `集群中已存在同名应用 ${record.app_id}。恢复将停止并覆盖其工作区与命名卷数据，无法撤销。`;
  }
  if (restoreConfirmInput) {
    restoreConfirmInput.value = "";
    restoreConfirmInput.placeholder = `输入 ${record.app_id} 以确认覆盖`;
  }
  if (restoreConfirm) {
    restoreConfirm.textContent = overwrite ? "确认覆盖并恢复" : "开始恢复";
    restoreConfirm.className = overwrite ? "ui-btn ui-btn--danger" : "ui-btn";
  }
  renderRestoreAgentOptions(record.origin_agent_id, false);
  openDialog(restoreDialog, restoreAgent);
  const onlineIDs = onlineBackupAgents().map((agent) => agent.id);
  if (onlineIDs.length) {
    probeEngines(onlineIDs, () => {
      if (restoreDialog.open && restoreRecord) renderRestoreAgentOptions(record.origin_agent_id, true);
    });
  }
};

const closeRestoreDialog = () => {
  if (restoreDialog?.open) restoreDialog.close();
  restoreRecord = null;
  restoreSubmitting = false;
};

if (restoreAgent) {
  restoreAgent.addEventListener("change", () => {
    syncRestoreAgentHint();
    syncRestoreSubmitState();
  });
}
if (restoreConfirmInput) {
  restoreConfirmInput.addEventListener("input", syncRestoreSubmitState);
}
if (restoreCancel) {
  restoreCancel.addEventListener("click", () => {
    if (!restoreSubmitting) closeRestoreDialog();
  });
}
if (restoreDialog) {
  restoreDialog.addEventListener("cancel", (event) => {
    if (restoreSubmitting) { event.preventDefault(); return; }
    restoreRecord = null;
  });
}
if (restoreForm) {
  restoreForm.addEventListener("submit", async (event) => {
    event.preventDefault();
    if (restoreSubmitting || !restoreRecord) return;
    const record = restoreRecord;
    const targetAgentID = restoreAgent ? String(restoreAgent.value || "").trim() : "";
    if (!targetAgentID) {
      if (restoreFeedback) { restoreFeedback.hidden = false; restoreFeedback.textContent = "请选择一台在线且 Docker 就绪的目标节点。"; }
      return;
    }
    const confirmToken = record.app_exists ? (restoreConfirmInput ? restoreConfirmInput.value.trim() : "") : "";
    if (record.app_exists && confirmToken !== record.app_id) {
      if (restoreFeedback) { restoreFeedback.hidden = false; restoreFeedback.textContent = `请输入应用 ID「${record.app_id}」以确认覆盖恢复。`; }
      restoreConfirmInput?.focus();
      return;
    }
    restoreSubmitting = true;
    if (restoreFeedback) { restoreFeedback.hidden = true; restoreFeedback.textContent = ""; }
    if (restoreConfirm) { restoreConfirm.disabled = true; restoreConfirm.textContent = "正在恢复…"; }
    if (restoreCancel) restoreCancel.disabled = true;
    const targetLabel = `节点 ${backupAgentName(targetAgentID)} · 应用 ${record.app_id}`;
    showStatus(`正在恢复 ${record.app_id} 到 ${backupAgentName(targetAgentID)}…`, false, "running");
    try {
      const payload = await sendPluginJSON("api/backup/restore", {
        record_id: record.id,
        target_agent_id: targetAgentID,
        confirm: confirmToken,
      });
      if (payload.task) {
        restoreSubmitting = false;
        closeRestoreDialog();
        trackAsyncTask(payload.task, {
          onComplete: async (done) => {
            if (done.status === "succeeded") {
              if (primarySection === "automation" || view === "backup-center") {
                await loadBackupCenter();
                loadAutomationSchedules();
                void renderWorkspace().catch(() => {});
              } else {
                await renderWorkspace().catch(() => {});
              }
              showStatus(`${targetLabel}：已恢复备份并启动应用。`, false);
            } else {
              showStatus(`${targetLabel}：${done.error || "恢复失败"}`, true);
            }
          },
        });
        showStatus("任务已提交至后台执行，可继续操作控制台。", false);
        return;
      }
      if (payload.backup_center) backupCenterState = payload.backup_center;
      restoreSubmitting = false;
      closeRestoreDialog();
      const message = `${targetLabel}：已恢复备份并启动应用。`;
      if (view === "backup-center") {
        renderBackupCenter();
        showStatus(message, false);
      } else {
        try {
          if (await renderWorkspace() === false) throw new Error("节点或详情未能刷新");
          showStatus(message, false);
        } catch (refreshError) {
          showStatus(`${message}但页面刷新失败：${refreshError.message}`, true, "partial");
        }
      }
    } catch (error) {
      restoreSubmitting = false;
      if (restoreFeedback) { restoreFeedback.hidden = false; restoreFeedback.textContent = error.message; }
      if (restoreConfirm) restoreConfirm.textContent = record.app_exists ? "确认覆盖并恢复" : "开始恢复";
      syncRestoreSubmitState();
      showStatus(`${targetLabel}：${error.message}`, true);
    } finally {
      if (restoreCancel) restoreCancel.disabled = false;
    }
  });
}

const runBackupDelete = async (record) => {
  if (busy || !record) return;
  const localOnly = record.repository_missing === true;
  const agentID = localOnly ? "" : pickBackupExecutionAgent(record.origin_agent_id);
  if (!localOnly && !agentID) {
    showStatus("当前没有在线节点可用于删除远端 S3 备份对象，请等待节点上线后重试。", true);
    return;
  }
  const trigger = document.activeElement;
  setBusy(true);
  busyFocusTarget = trigger;
  try {
    if (!(await askConfirm({
      title: localOnly ? "清理失效备份记录" : "删除备份快照",
      body: localOnly
        ? `应用 ${record.app_id}\n该快照所属 S3 仓库已被删除，本次仅清理本地失效记录：\n${backupRecordSummary(record)}`
        : `应用 ${record.app_id}\n将同时删除 S3 远端归档、元数据文件与本地记录：\n${backupRecordSummary(record)}\n删除后不可恢复。取消不会更改备份。`,
      confirm: localOnly ? "清理记录" : "删除",
      cancel: "取消",
      danger: true,
    }))) { showStatus("已取消，备份未更改。", false); return; }
    showStatus("正在删除备份…", false, "running");
    const payload = await sendPluginJSON("api/backup/delete", {
      record_id: record.id,
      confirm: record.app_id,
      agent_id: agentID,
      local_only: localOnly,
    });
    if (payload.backup_center) backupCenterState = payload.backup_center;
    const message = localOnly ? `已清理应用 ${record.app_id} 的失效备份记录。` : `已删除应用 ${record.app_id} 的备份快照。`;
    if (view === "backup-center") {
      renderBackupCenter();
      showStatus(message, false);
    } else {
      try {
        if (await renderWorkspace() === false) throw new Error("备份列表未能刷新");
        showStatus(message, false);
      } catch (refreshError) {
        showStatus(`${message}但页面刷新失败：${refreshError.message}`, true, "partial");
      }
    }
  } catch (error) {
    showStatus(error.message, true);
  } finally {
    setBusy(false);
  }
};

const runBackup = async (app, form) => {
  if (!app) return;
  if (!isAppNodeReady(app)) {
    showStatus("目标节点离线或未就绪，写操作已禁用。", true);
    return;
  }
  const repoSelect = form ? form.querySelector("#backup-repo-select") : null;
  const noteInput = form ? form.querySelector("#backup-note-input") : null;
  const stopToggle = form ? form.querySelector("#backup-stop-consistency") : null;
  const submitBtn = form ? form.querySelector("#backup-run") : null;
  const repositoryID = repoSelect ? String(repoSelect.value || "").trim() : "";
  const note = noteInput ? String(noteInput.value || "").trim() : "";
  const stopForConsistency = Boolean(stopToggle && stopToggle.checked);
  if (!repositoryID) {
    showStatus("请先选择一个 S3 备份仓库。", true);
    return;
  }
  const target = `节点 ${agentDisplayName(effectiveAgentFor(app)) || app.agent_id || ""} · 应用 ${app.id}`;
  if (submitBtn) submitBtn.disabled = true;
  try {
    showStatus("正在提交备份任务到后台…", false, "running");
    const payload = await sendPluginJSON("api/backup/run", {
      app_id: app.id,
      repository_id: repositoryID,
      note,
      ...(stopForConsistency ? { stop_for_consistency: true } : {}),
    });
    if (noteInput) noteInput.value = "";
    if (payload.task) {
      trackAsyncTask(payload.task, {
        onComplete: async (done) => {
          if (done.status === "succeeded") {
            if (primarySection === "automation" || view === "backup-center") {
              await loadBackupCenter();
              void renderWorkspace().catch(() => {});
            } else {
              await renderWorkspace().catch(() => {});
            }
            showStatus(`${target}：备份已完成。`, false);
          } else {
            showStatus(`${target}：${done.error || "备份失败"}`, true);
          }
        },
      });
      showStatus("任务已提交至后台执行，可继续操作控制台。", false);
      return;
    }
    if (payload.backup_center) backupCenterState = payload.backup_center;
    const record = payload.backup_record;
    const message = `${target}：已创建备份${record ? `（${formatBackupSize(record.size_bytes)}）` : ""}。`;
    try {
      if (await renderWorkspace() === false) throw new Error("备份列表未能刷新");
      showStatus(message, false);
    } catch (refreshError) {
      showStatus(`${message}但页面刷新失败：${refreshError.message}`, true, "partial");
    }
  } catch (error) {
    showStatus(`${target}：${error.message}`, true);
  } finally {
    if (submitBtn) submitBtn.disabled = false;
  }
};

const renderBackupScopeCard = (scope) => {
  const card = document.createElement("section");
  card.className = "backup-scope-card";
  card.id = "backup-scope-card";
  const head = document.createElement("div");
  head.className = "backup-card-head";
  const title = document.createElement("p");
  title.className = "backup-form-title";
  title.textContent = "本次备份范围";
  const relativeBinds = Array.isArray(scope?.relative_binds) ? scope.relative_binds : [];
  const namedVolumes = Array.isArray(scope?.named_volumes) ? scope.named_volumes : [];
  const skippedHostBinds = Array.isArray(scope?.skipped_host_binds) ? scope.skipped_host_binds : [];
  const includedCount = (scope?.compose === false ? 0 : 1) + relativeBinds.length + namedVolumes.length;
  const badge = document.createElement("span");
  badge.className = scope?.error
    ? "ui-badge ui-badge--danger ui-badge--plain"
    : "ui-badge ui-badge--success ui-badge--plain";
  badge.textContent = scope?.error ? "配置冲突" : `包含 ${includedCount} 项`;
  head.append(title, badge);
  card.append(head);

  if (scope?.error) {
    const errNode = document.createElement("p");
    errNode.className = "resource-error";
    errNode.setAttribute("role", "alert");
    errNode.textContent = scope.error;
    card.append(errNode);
  }

  const list = document.createElement("ul");
  list.className = "backup-scope-list";
  const addScopeItem = ({ icon, text, code, tag, tagClass, skipped = false }) => {
    const li = document.createElement("li");
    li.className = "backup-scope-item";
    if (skipped) li.dataset.skipped = "true";
    const mark = document.createElement("span");
    mark.className = "backup-scope-item__mark";
    mark.append(iconNode(icon));
    const copy = document.createElement("span");
    copy.className = "backup-scope-item__copy";
    if (text) copy.append(document.createTextNode(text));
    if (code) {
      const codeEl = document.createElement("code");
      codeEl.textContent = code;
      copy.append(codeEl);
    }
    const tagNode = document.createElement("span");
    tagNode.className = `ui-badge ui-badge--plain backup-scope-item__tag ${tagClass || ""}`.trim();
    tagNode.textContent = tag;
    li.append(mark, copy, tagNode);
    list.append(li);
  };

  addScopeItem({
    icon: "check",
    text: "工作区与配置",
    code: "compose.yaml",
    tag: "包含",
    tagClass: "ui-badge--success",
  });
  relativeBinds.forEach((bind) => {
    addScopeItem({
      icon: "check",
      text: bind.service ? `${bind.service}` : "",
      code: bind.target ? `${bind.source} → ${bind.target}` : bind.source,
      tag: "相对挂载",
      tagClass: "ui-badge--success",
    });
  });
  namedVolumes.forEach((vol) => {
    addScopeItem({
      icon: "check",
      text: vol.service ? `${vol.service}` : "",
      code: vol.target ? `${vol.source} → ${vol.target}` : vol.source,
      tag: "命名卷",
      tagClass: "ui-badge--info",
    });
  });
  skippedHostBinds.forEach((bind) => {
    addScopeItem({
      icon: "alert",
      text: bind.service ? `${bind.service}` : "",
      code: bind.target ? `${bind.source} → ${bind.target}` : bind.source,
      tag: "已跳过宿主机挂载",
      tagClass: "ui-badge--warning",
      skipped: true,
    });
  });
  card.append(list);

  if (!relativeBinds.length && !namedVolumes.length && !skippedHostBinds.length && !scope?.error) {
    const note = document.createElement("p");
    note.className = "hint";
    note.textContent = "当前 Compose 未声明额外挂载卷，仅打包工作区文件与 compose.yaml。";
    card.append(note);
  }
  return card;
};

const renderSnapshotTable = (records, { showAppColumn = false } = {}) => {
  const wrap = document.createElement("div");
  wrap.className = "backup-table-wrap";
  const table = document.createElement("table");
  table.className = "ui-table backup-list";
  const thead = document.createElement("thead");
  const headRow = document.createElement("tr");
  const columns = showAppColumn
    ? ["应用", "备注", "时间", "大小", "S3 仓库", "来源节点", "操作"]
    : ["时间", "备注", "大小", "S3 仓库", "来源节点", "操作"];
  columns.forEach((label) => {
    const th = document.createElement("th");
    th.scope = "col";
    th.textContent = label;
    headRow.append(th);
  });
  thead.append(headRow);
  table.append(thead);

  const tbody = document.createElement("tbody");
  records.forEach((record) => {
    const row = document.createElement("tr");
    row.dataset.record = record.id || "";
    row.dataset.appId = record.app_id || "";

    if (showAppColumn) {
      const appCell = document.createElement("td");
      appCell.dataset.label = "应用";
      const appWrap = document.createElement("div");
      appWrap.className = "backup-cell-app";
      const appName = document.createElement("strong");
      appName.textContent = record.app_id || "—";
      appWrap.append(appName);
      if (record.app_exists === false) {
        const deletedBadge = document.createElement("span");
        deletedBadge.className = "ui-badge ui-badge--warning ui-badge--plain";
        deletedBadge.textContent = "已删除";
        appWrap.append(deletedBadge);
      }
      appCell.append(appWrap);
      row.append(appCell);
    }

    const noteCell = document.createElement("td");
    noteCell.dataset.label = "备注";
    const noteDiv = document.createElement("div");
    noteDiv.className = record.note ? "backup-cell-note" : "backup-cell-note backup-cell-note--empty";
    noteDiv.textContent = record.note || "—";
    if (record.note) noteDiv.title = record.note;
    noteCell.append(noteDiv);

    const timeCell = document.createElement("td");
    timeCell.dataset.label = "时间";
    timeCell.textContent = formatBackupTime(record.created);

    const sizeCell = document.createElement("td");
    sizeCell.dataset.label = "大小";
    sizeCell.textContent = formatBackupSize(record.size_bytes);

    const repoCell = document.createElement("td");
    repoCell.dataset.label = "S3 仓库";
    const repoWrap = document.createElement("span");
    repoWrap.className = "backup-cell-repo";
    repoWrap.append(document.createTextNode(record.repository_name || record.repository_id || "—"));
    if (record.repository_missing) {
      const missBadge = document.createElement("span");
      missBadge.className = "ui-badge ui-badge--danger ui-badge--plain";
      missBadge.textContent = "仓库已删除";
      repoWrap.append(missBadge);
    }
    repoCell.append(repoWrap);

    const agentCell = document.createElement("td");
    agentCell.dataset.label = "来源节点";
    agentCell.textContent = backupAgentName(record.origin_agent_id);

    const actionsCell = document.createElement("td");
    actionsCell.className = "backup-cell-actions";
    actionsCell.dataset.label = "操作";
    const restore = actionButton({ id: "backup-restore" }, "ui-btn ui-btn--secondary ui-btn--sm", "恢复");
    restore.dataset.record = record.id || "";
    if (record.repository_missing) {
      restore.disabled = true;
      restore.title = "所属 S3 仓库已删除，无法恢复";
    }
    restore.addEventListener("click", () => { if (!busy) openRestoreDialog(record); });
    const remove = actionButton({ id: "backup-delete" }, "ui-btn ui-btn--danger-soft ui-btn--sm", record.repository_missing ? "清理记录" : "删除");
    remove.dataset.record = record.id || "";
    remove.addEventListener("click", () => { if (!busy) runBackupDelete(record); });
    actionsCell.append(restore, remove);

    if (showAppColumn) row.append(noteCell, timeCell, sizeCell, repoCell, agentCell, actionsCell);
    else row.append(timeCell, noteCell, sizeCell, repoCell, agentCell, actionsCell);
    tbody.append(row);
  });
  table.append(tbody);
  wrap.append(table);
  return wrap;
};

const renderBackup = (app) => {
  if (!backupPanel) return;
  const owner = `${app.agent_id}/${app.id}`;
  backupPanel.replaceChildren();
  backupPanel.dataset.owner = owner;
  const pool = app.backup || null;
  const repositories = Array.isArray(pool?.repositories) ? pool.repositories : [];
  const records = Array.isArray(app.backups) ? app.backups : [];

  const head = document.createElement("div");
  head.className = "section-head";
  const headCopy = document.createElement("div");
  const kicker = document.createElement("p");
  kicker.className = "section-kicker";
  kicker.textContent = "BACKUP";
  const title = document.createElement("h3");
  title.textContent = "应用备份";
  const headCopyLine = document.createElement("p");
  headCopyLine.className = "section-copy";
  headCopyLine.textContent = "使用全局 S3 备份仓库打包工作区、Compose 与命名卷；运行中的应用无需停机。";
  headCopy.append(kicker, title, headCopyLine);

  const headActions = document.createElement("div");
  headActions.className = "backup-section-actions";
  const manageRepos = document.createElement("button");
  manageRepos.type = "button";
  manageRepos.id = "app-backup-manage-repos";
  manageRepos.className = "ui-btn ui-btn--secondary ui-btn--sm";
  manageRepos.append(iconNode("cloud"), document.createTextNode("管理 S3 仓库"));
  manageRepos.addEventListener("click", () => { if (!busy) openBackupCenter("repos"); });
  const retry = actionButton({ id: "refresh-backup" }, "ui-btn ui-btn--secondary ui-btn--sm", "刷新备份");
  retry.prepend(iconNode("refresh"));
  retry.addEventListener("click", () => { if (!busy) showDetail(app.id, "backup"); });
  headActions.append(manageRepos, retry);
  head.append(headCopy, headActions);
  backupPanel.append(head);

  if (app.backups_error) {
    const error = document.createElement("p");
    error.className = "resource-error";
    error.setAttribute("role", "alert");
    error.textContent = app.backups_error;
    backupPanel.append(error);
  }
  if (!pool) {
    const empty = document.createElement("p");
    empty.className = "hint";
    empty.textContent = "备份服务不可用，请确认插件宿主连接后刷新重试。";
    backupPanel.append(empty);
    return;
  }

  const grid = document.createElement("div");
  grid.className = "backup-app-grid";
  grid.append(renderBackupScopeCard(app.backup_scope || { compose: true }));

  const runCard = document.createElement("section");
  runCard.className = "backup-run-card";
  const runHead = document.createElement("div");
  runHead.className = "backup-card-head";
  const runTitle = document.createElement("p");
  runTitle.className = "backup-form-title";
  runTitle.textContent = "立即备份";
  runHead.append(runTitle);
  runCard.append(runHead);

  if (!repositories.length) {
    const cta = document.createElement("div");
    cta.className = "backup-repo-empty-cta";
    const ctaTitle = document.createElement("strong");
    ctaTitle.textContent = "尚未配置 S3 备份仓库";
    const ctaDesc = document.createElement("p");
    ctaDesc.textContent = "支持 AWS S3、Cloudflare R2、MinIO 及内网 HTTP S3 存储。添加仓库后即可一键备份并跨节点恢复。";
    const ctaBtn = document.createElement("button");
    ctaBtn.type = "button";
    ctaBtn.id = "backup-setup-repo";
    ctaBtn.className = "ui-btn ui-btn--sm";
    ctaBtn.append(iconNode("plus"), document.createTextNode("配置 S3 仓库"));
    ctaBtn.addEventListener("click", () => { if (!busy) openBackupCenter("repos"); });
    cta.append(ctaTitle, ctaDesc, ctaBtn);
    runCard.append(cta);
  } else {
    const runForm = document.createElement("form");
    runForm.className = "backup-run-form";
    runForm.id = "backup-run-form";

    const repoField = document.createElement("label");
    repoField.className = "ui-field";
    repoField.append("目标 S3 仓库");
    const repoSelect = document.createElement("select");
    repoSelect.className = "ui-select";
    repoSelect.id = "backup-repo-select";
    repoSelect.name = "repository_id";
    repositories.forEach((repo) => {
      const option = document.createElement("option");
      option.value = repo.id;
      const tags = [];
      if (repo.is_default) tags.push("默认");
      if (repo.plaintext_http) tags.push("HTTP");
      if (!repo.credentials_configured) tags.push("缺少凭证");
      option.textContent = `${repo.name || repo.id} · ${repo.bucket}${tags.length ? `（${tags.join(" / ")}）` : ""}`;
      repoSelect.append(option);
    });
    if (pool.default_repository_id && repositories.some((repo) => repo.id === pool.default_repository_id)) {
      repoSelect.value = pool.default_repository_id;
    }
    repoField.append(repoSelect);

    const noteField = document.createElement("label");
    noteField.className = "ui-field";
    noteField.append("备份备注（可选）");
    const noteInput = document.createElement("input");
    noteInput.className = "ui-input";
    noteInput.id = "backup-note-input";
    noteInput.name = "note";
    noteInput.maxLength = 160;
    noteInput.autocomplete = "off";
    noteInput.placeholder = "例如：版本升级前快照";
    noteField.append(noteInput);

    const footer = document.createElement("div");
    footer.className = "backup-run-form__footer";
    const hint = document.createElement("span");
    hint.className = "hint";
    hint.textContent = "备份上传成功后会自动清理节点临时归档，释放磁盘空间。";
    const submit = document.createElement("button");
    submit.type = "submit";
    submit.className = "ui-btn ui-btn--sm";
    submit.id = "backup-run";
    submit.dataset.action = "backup-run";
    submit.append(iconNode("database"), document.createTextNode("立即备份"));
    const backupWritable = !isFleetMode() || isAppNodeReady(app);
    if (app.backup_scope?.error || !backupWritable) submit.disabled = true;
    if (!backupWritable) {
      repoSelect.disabled = true;
      noteInput.disabled = true;
      submit.title = "目标节点离线或未就绪，写操作已禁用";
    }
    const stopWrap = document.createElement("label");
    stopWrap.className = "ui-switch";
    const stopInput = document.createElement("input");
    stopInput.type = "checkbox";
    stopInput.className = "ui-switch__input";
    stopInput.id = "backup-stop-consistency";
    stopInput.name = "stop_for_consistency";
    stopInput.role = "switch";
    const stopTrack = document.createElement("span");
    stopTrack.className = "ui-switch__track";
    stopTrack.setAttribute("aria-hidden", "true");
    const stopLabel = document.createElement("span");
    stopLabel.className = "ui-switch__label";
    stopLabel.textContent = "备份前停服以保证数据一致性（归档完成后自动拉起）";
    stopWrap.append(stopInput, stopTrack, stopLabel);
    if (!backupWritable) stopInput.disabled = true;

    footer.append(hint, submit);

    runForm.append(repoField, noteField, stopWrap, footer);
    runForm.addEventListener("submit", (event) => {
      event.preventDefault();
      if (!busy && isAppNodeReady(app)) runBackup(app, runForm);
    });
    runCard.append(runForm);
  }
  grid.append(runCard);
  backupPanel.append(grid);

  const listHead = document.createElement("div");
  listHead.className = "backup-list-head";
  const listTitle = document.createElement("p");
  listTitle.className = "backup-form-title";
  listTitle.textContent = "本应用快照";
  const listMeta = document.createElement("button");
  listMeta.type = "button";
  listMeta.className = "ui-btn ui-btn--ghost ui-btn--sm";
  listMeta.textContent = `共 ${records.length} 条 · 前往备份中心`;
  listMeta.addEventListener("click", () => { if (!busy) openBackupCenter("snapshots"); });
  listHead.append(listTitle, listMeta);
  backupPanel.append(listHead);

  if (records.length) {
    backupPanel.append(renderSnapshotTable(records, { showAppColumn: false }));
  } else {
    const empty = document.createElement("p");
    empty.className = "hint backup-empty";
    empty.textContent = "还没有这个应用的备份快照。";
    backupPanel.append(empty);
  }
};

// ── Backup Center & S3 Repository Pool ─────────────────────────────────

const slugifyRepoID = (value) => String(value || "")
  .toLowerCase()
  .replace(/[^a-z0-9]+/g, "-")
  .replace(/^-+|-+$/g, "")
  .slice(0, 48);

const syncRepoHttpWarning = () => {
  if (!backupRepoHttpWarning || !backupRepoEndpoint) return;
  const val = backupRepoEndpoint.value.trim().toLowerCase();
  backupRepoHttpWarning.hidden = !val.startsWith("http://");
};

const showRepoTestResult = (message, tone = "info") => {
  if (!backupRepoTestResult) return;
  backupRepoTestResult.textContent = message || "";
  backupRepoTestResult.hidden = !message;
  backupRepoTestResult.dataset.tone = tone;
};

const populateRepoTestAgentSelect = () => {
  const online = onlineBackupAgents();
  const hasOnline = online.length > 0;
  if (backupRepoOfflineNotice) backupRepoOfflineNotice.hidden = hasOnline;
  if (backupRepoTest) {
    backupRepoTest.disabled = !hasOnline;
    backupRepoTest.title = hasOnline ? "" : "请选择或等待在线节点后再测试连接";
  }
  if (!backupRepoTestAgent || !backupRepoTestAgentWrap) return;
  backupRepoTestAgent.replaceChildren();
  online.forEach((agent) => {
    const option = document.createElement("option");
    option.value = agent.id;
    option.textContent = `${agentDisplayName(agent)}（${agent.id}）`;
    backupRepoTestAgent.append(option);
  });
  const active = pickBackupExecutionAgent();
  if (active) backupRepoTestAgent.value = active;
  backupRepoTestAgentWrap.hidden = online.length <= 1;
};

const openBackupRepoDialog = (repo = null) => {
  if (!backupRepoDialog || typeof backupRepoDialog.showModal !== "function") return;
  if (backupRepoDialog.open) return;
  backupRepoEditingID = repo ? String(repo.id || "") : "";
  backupRepoIdTouched = Boolean(repo);
  clearFormFieldFeedback(backupRepoForm);
  showFormFeedback(backupRepoForm, "");
  showRepoTestResult("");
  if (backupRepoDialogTitle) backupRepoDialogTitle.textContent = repo ? `编辑 S3 仓库 · ${repo.name || repo.id}` : "添加 S3 备份仓库";
  if (backupRepoName) backupRepoName.value = repo?.name || "";
  if (backupRepoID) {
    backupRepoID.value = repo?.id || "";
    backupRepoID.readOnly = Boolean(repo);
  }
  if (backupRepoEndpoint) backupRepoEndpoint.value = repo?.endpoint || "";
  if (backupRepoBucket) backupRepoBucket.value = repo?.bucket || "";
  if (backupRepoRegion) backupRepoRegion.value = repo?.region || "";
  if (backupRepoPrefix) backupRepoPrefix.value = repo?.prefix || "";
  if (backupRepoAK) backupRepoAK.value = "";
  if (backupRepoSK) backupRepoSK.value = "";
  const hasCreds = Boolean(repo?.credentials_configured);
  if (backupRepoAKLabel) backupRepoAKLabel.textContent = hasCreds ? "Access Key ID（留空保持不变）" : "Access Key ID";
  if (backupRepoSKLabel) backupRepoSKLabel.textContent = hasCreds ? "Secret Access Key（留空保持不变）" : "Secret Access Key";
  if (backupRepoAK) backupRepoAK.placeholder = hasCreds ? "已配置，留空保持不变" : "填写 Access Key";
  if (backupRepoSK) backupRepoSK.placeholder = hasCreds ? "已配置，留空保持不变" : "填写 Secret Key";
  if (backupRepoCredsHint) {
    backupRepoCredsHint.textContent = hasCreds
      ? "当前已保存凭证。留空将保持原凭证不变；同时填写新密钥可原地轮换凭证。"
      : "凭证写入宿主受管 Secret 存储，绝不明文落盘或回显。";
  }
  if (backupRepoDefault) {
    backupRepoDefault.checked = repo ? repo.is_default === true : (backupCenterState.repositories || []).length === 0;
  }
  populateRepoTestAgentSelect();
  syncRepoHttpWarning();
  backupRepoDialog.hidden = false;
  openDialog(backupRepoDialog, backupRepoName);
};

const closeBackupRepoDialog = () => {
  if (backupRepoDialog?.open) backupRepoDialog.close();
  if (backupRepoDialog) backupRepoDialog.hidden = true;
  backupRepoEditingID = "";
};

const readRepoFormPayload = () => ({
  id: String(backupRepoID?.value || "").trim(),
  name: String(backupRepoName?.value || "").trim(),
  endpoint: String(backupRepoEndpoint?.value || "").trim(),
  region: String(backupRepoRegion?.value || "").trim(),
  bucket: String(backupRepoBucket?.value || "").trim(),
  prefix: String(backupRepoPrefix?.value || "").trim(),
  is_default: Boolean(backupRepoDefault?.checked),
  access_key_id: String(backupRepoAK?.value || "").trim(),
  secret_access_key: String(backupRepoSK?.value || "").trim(),
});

const testBackupRepositoryForm = async () => {
  if (busy || !backupRepoForm) return;
  showFormFeedback(backupRepoForm, "");
  const payload = readRepoFormPayload();
  if (!payload.endpoint || !payload.bucket) {
    showRepoTestResult("请先填写 S3 端点 URL 和 Bucket。", "error");
    return;
  }
  const hasAnyCred = Boolean(payload.access_key_id || payload.secret_access_key);
  if (hasAnyCred && !(payload.access_key_id && payload.secret_access_key)) {
    showRepoTestResult("请同时填写 Access Key ID 与 Secret Access Key。", "error");
    return;
  }
  if (!backupRepoEditingID && !hasAnyCred) {
    showRepoTestResult("新建仓库测试连接前，请先填写 Access Key 与 Secret Key。", "error");
    return;
  }
  const agentID = (backupRepoTestAgent && !backupRepoTestAgentWrap?.hidden ? backupRepoTestAgent.value : "")
    || pickBackupExecutionAgent();
  if (!agentID) {
    showRepoTestResult("当前没有在线节点可用于测试 S3 连通性，请等待节点上线后重试。", "error");
    return;
  }
  if (backupRepoTest) backupRepoTest.disabled = true;
  showRepoTestResult(`正在通过节点 ${backupAgentName(agentID)} 测试连接…`, "info");
  try {
    await sendPluginJSON("api/backup/repositories/test", {
      agent_id: agentID,
      repository_id: backupRepoEditingID || "",
      endpoint: payload.endpoint,
      region: payload.region,
      bucket: payload.bucket,
      prefix: payload.prefix,
      access_key_id: payload.access_key_id,
      secret_access_key: payload.secret_access_key,
    });
    showRepoTestResult("连接测试通过，Bucket 与凭证校验成功。", "success");
  } catch (error) {
    showRepoTestResult(error.message || "连接测试失败。", "error");
  } finally {
    if (backupRepoTest) backupRepoTest.disabled = onlineBackupAgents().length === 0;
  }
};

const saveBackupRepositoryForm = async () => {
  if (busy || !backupRepoForm) return;
  clearFormFieldFeedback(backupRepoForm);
  showFormFeedback(backupRepoForm, "");
  const payload = readRepoFormPayload();
  if (!payload.name) {
    showFieldFeedback(backupRepoName, "请填写仓库名称。");
    backupRepoName?.focus();
    return;
  }
  if (!payload.id || !/^[a-z0-9](?:[a-z0-9-]{0,46}[a-z0-9])?$/.test(payload.id)) {
    showFieldFeedback(backupRepoID, "仓库标识仅支持小写字母、数字和连字符（1-48 位）。");
    backupRepoID?.focus();
    return;
  }
  if (!payload.endpoint || !/^https?:\/\/\S+$/i.test(payload.endpoint)) {
    showFieldFeedback(backupRepoEndpoint, "请填写有效的 http:// 或 https:// S3 端点 URL。");
    backupRepoEndpoint?.focus();
    return;
  }
  if (!payload.bucket) {
    showFieldFeedback(backupRepoBucket, "请填写 Bucket 名称。");
    backupRepoBucket?.focus();
    return;
  }
  const hasAnyCred = Boolean(payload.access_key_id || payload.secret_access_key);
  if (hasAnyCred && !(payload.access_key_id && payload.secret_access_key)) {
    showFormFeedback(backupRepoForm, "请同时填写 Access Key ID 与 Secret Access Key。");
    return;
  }
  if (!backupRepoEditingID && !hasAnyCred) {
    showFormFeedback(backupRepoForm, "新建 S3 仓库必须填写 Access Key ID 与 Secret Access Key。");
    backupRepoAK?.focus();
    return;
  }
  if (backupRepoSubmit) { backupRepoSubmit.disabled = true; backupRepoSubmit.textContent = "正在保存…"; }
  try {
    const response = await sendPluginJSON("api/backup/repositories", payload);
    if (response.backup_center) backupCenterState = response.backup_center;
    closeBackupRepoDialog();
    renderBackupCenter();
    showStatus(`已保存 S3 仓库「${payload.name}」。`, false);
  } catch (error) {
    showFormFeedback(backupRepoForm, error.message || "保存仓库失败。");
  } finally {
    if (backupRepoSubmit) { backupRepoSubmit.disabled = false; backupRepoSubmit.textContent = "保存仓库"; }
  }
};

const testSavedBackupRepository = async (repo) => {
  if (busy || !repo) return;
  const agentID = pickBackupExecutionAgent();
  if (!agentID) {
    showStatus("当前没有在线节点可用于测试 S3 连接。", true);
    return;
  }
  backupRepoInlineStatus.set(repo.id, { tone: "info", text: `正在通过节点 ${backupAgentName(agentID)} 测试连接…` });
  renderBackupCenterRepos();
  try {
    await sendPluginJSON("api/backup/repositories/test", {
      agent_id: agentID,
      repository_id: repo.id,
      endpoint: "",
      region: "",
      bucket: "",
      prefix: "",
      access_key_id: "",
      secret_access_key: "",
    });
    backupRepoInlineStatus.set(repo.id, { tone: "success", text: "连接测试通过，Bucket 可正常访问。" });
    showStatus(`仓库「${repo.name || repo.id}」连接正常。`, false);
  } catch (error) {
    backupRepoInlineStatus.set(repo.id, { tone: "error", text: error.message || "连接测试失败" });
    showStatus(`仓库「${repo.name || repo.id}」测试失败：${error.message}`, true);
  } finally {
    renderBackupCenterRepos();
  }
};

const syncBackupRepository = async (repo) => {
  if (busy || !repo) return;
  const agentID = pickBackupExecutionAgent();
  if (!agentID) {
    showStatus("当前没有在线节点可用于同步远端 S3 备份。", true);
    return;
  }
  const trigger = document.activeElement;
  setBusy(true);
  busyFocusTarget = trigger;
  backupRepoInlineStatus.set(repo.id, { tone: "info", text: `正在通过节点 ${backupAgentName(agentID)} 扫描远端元数据…` });
  renderBackupCenterRepos();
  try {
    showStatus(`正在同步仓库「${repo.name || repo.id}」…`, false, "running");
    const payload = await sendPluginJSON(`api/backup/repositories/${encodeURIComponent(repo.id)}/sync`, {
      agent_id: agentID,
    });
    if (payload.backup_center) backupCenterState = payload.backup_center;
    const sync = payload.sync || {};
    const summary = `同步完成：新增 ${sync.added || 0} 条，已存在 ${sync.existing || 0} 条${sync.skipped ? `，跳过 ${sync.skipped} 条` : ""}。`;
    backupRepoInlineStatus.set(repo.id, { tone: "success", text: summary });
    renderBackupCenter();
    showStatus(`仓库「${repo.name || repo.id}」${summary}`, false);
  } catch (error) {
    backupRepoInlineStatus.set(repo.id, { tone: "error", text: error.message || "同步失败" });
    renderBackupCenterRepos();
    showStatus(`同步失败：${error.message}`, true);
  } finally {
    setBusy(false);
  }
};

const syncFilteredOrAllRepositories = async () => {
  if (busy) return;
  const repos = Array.isArray(backupCenterState.repositories) ? backupCenterState.repositories : [];
  if (!repos.length) {
    showStatus("尚未配置 S3 仓库，请先添加仓库。", true);
    return;
  }
  const targets = backupCenterFilters.repo
    ? repos.filter((repo) => repo.id === backupCenterFilters.repo)
    : repos;
  if (!targets.length) return;
  const agentID = pickBackupExecutionAgent();
  if (!agentID) {
    showStatus("当前没有在线节点可用于同步远端 S3 备份。", true);
    return;
  }
  const trigger = document.activeElement;
  setBusy(true);
  busyFocusTarget = trigger;
  let totalAdded = 0;
  let totalExisting = 0;
  let totalSkipped = 0;
  const failures = [];
  try {
    showStatus(`正在同步 ${targets.length} 个 S3 仓库…`, false, "running");
    for (const repo of targets) {
      try {
        const payload = await sendPluginJSON(`api/backup/repositories/${encodeURIComponent(repo.id)}/sync`, {
          agent_id: agentID,
        });
        if (payload.backup_center) backupCenterState = payload.backup_center;
        const sync = payload.sync || {};
        totalAdded += Number(sync.added || 0);
        totalExisting += Number(sync.existing || 0);
        totalSkipped += Number(sync.skipped || 0);
        backupRepoInlineStatus.set(repo.id, {
          tone: "success",
          text: `同步完成：新增 ${sync.added || 0} 条，已存在 ${sync.existing || 0} 条${sync.skipped ? `，跳过 ${sync.skipped} 条` : ""}。`,
        });
      } catch (error) {
        failures.push(`${repo.name || repo.id}：${error.message}`);
        backupRepoInlineStatus.set(repo.id, { tone: "error", text: error.message || "同步失败" });
      }
    }
    renderBackupCenter();
    if (failures.length) {
      showStatus(`部分仓库同步失败（${failures.join("；")}）。已新增 ${totalAdded} 条快照。`, true, "partial");
    } else {
      showStatus(`同步完成：新增 ${totalAdded} 条，已存在 ${totalExisting} 条${totalSkipped ? `，跳过 ${totalSkipped} 条` : ""}。`, false);
    }
  } finally {
    setBusy(false);
  }
};

const setDefaultBackupRepository = async (repo) => {
  if (busy || !repo || repo.is_default) return;
  const trigger = document.activeElement;
  setBusy(true);
  busyFocusTarget = trigger;
  try {
    const payload = await sendPluginJSON("api/backup/repositories", {
      id: repo.id,
      name: repo.name,
      endpoint: repo.endpoint,
      region: repo.region || "",
      bucket: repo.bucket,
      prefix: repo.prefix || "",
      is_default: true,
      access_key_id: "",
      secret_access_key: "",
    });
    if (payload.backup_center) backupCenterState = payload.backup_center;
    renderBackupCenter();
    showStatus(`已将「${repo.name || repo.id}」设为默认备份仓库。`, false);
  } catch (error) {
    showStatus(error.message, true);
  } finally {
    setBusy(false);
  }
};

const deleteBackupRepository = async (repo) => {
  if (busy || !repo) return;
  const trigger = document.activeElement;
  const recordCount = Number(repo.record_count || 0);
  const recordWarning = recordCount > 0
    ? `\n警告：当前有 ${recordCount} 条本地备份记录仍引用该仓库。删除此仓库后，将无法通过该仓库恢复这些快照或删除其远端 S3 备份文件。`
    : "";
  setBusy(true);
  busyFocusTarget = trigger;
  try {
    if (!(await askConfirm({
      title: "删除 S3 备份仓库",
      body: `确认移除仓库「${repo.name || repo.id}」（${repo.endpoint} / ${repo.bucket}）？\n此操作会吊销该仓库凭证并从配置中移除，不会删除远端 S3 Bucket 中已有的备份文件。${recordWarning}`,
      confirm: "删除仓库",
      cancel: "取消",
      danger: true,
    }))) { showStatus("已取消，仓库未更改。", false); return; }
    const payload = await sendPluginDelete(`api/backup/repositories/${encodeURIComponent(repo.id)}`);
    if (payload.backup_center) backupCenterState = payload.backup_center;
    backupRepoInlineStatus.delete(repo.id);
    renderBackupCenter();
    showStatus(`已删除 S3 仓库「${repo.name || repo.id}」。`, false);
  } catch (error) {
    showStatus(error.message, true);
  } finally {
    setBusy(false);
  }
};

const renderBackupCenterSnapshots = () => {
  if (!backupSnapshotsPanel) return;
  backupSnapshotsPanel.replaceChildren();
  const repos = Array.isArray(backupCenterState.repositories) ? backupCenterState.repositories : [];
  const records = Array.isArray(backupCenterState.records) ? backupCenterState.records : [];

  if (backupCenterState.records_error) {
    const err = document.createElement("p");
    err.className = "resource-error";
    err.setAttribute("role", "alert");
    err.textContent = backupCenterState.records_error;
    backupSnapshotsPanel.append(err);
  }

  const toolbar = document.createElement("div");
  toolbar.className = "backup-snapshots-toolbar";

  const searchWrap = document.createElement("div");
  searchWrap.className = "backup-snapshots-search";
  const searchIcon = document.createElement("span");
  searchIcon.className = "backup-snapshots-search__icon";
  searchIcon.append(iconNode("search"));
  const searchInputEl = document.createElement("input");
  searchInputEl.id = "backup-snapshot-search";
  searchInputEl.className = "ui-input";
  searchInputEl.type = "search";
  searchInputEl.placeholder = "搜索应用 ID、备注、仓库或节点…";
  searchInputEl.setAttribute("aria-label", "搜索备份快照");
  searchInputEl.value = backupCenterFilters.query;
  searchWrap.append(searchIcon, searchInputEl);

  const filters = document.createElement("div");
  filters.className = "backup-snapshots-filters";

  const repoSelect = document.createElement("select");
  repoSelect.id = "backup-snapshot-repo-filter";
  repoSelect.className = "ui-select";
  repoSelect.setAttribute("aria-label", "按仓库筛选");
  const allRepoOpt = document.createElement("option");
  allRepoOpt.value = "";
  allRepoOpt.textContent = "全部 S3 仓库";
  repoSelect.append(allRepoOpt);
  repos.forEach((repo) => {
    const opt = document.createElement("option");
    opt.value = repo.id;
    opt.textContent = repo.name || repo.id;
    repoSelect.append(opt);
  });
  if (repos.some((r) => r.id === backupCenterFilters.repo)) repoSelect.value = backupCenterFilters.repo;
  else backupCenterFilters.repo = "";

  const appIDs = [...new Set(records.map((rec) => rec.app_id).filter(Boolean))].sort();
  const appSelect = document.createElement("select");
  appSelect.id = "backup-snapshot-app-filter";
  appSelect.className = "ui-select";
  appSelect.setAttribute("aria-label", "按应用筛选");
  const allAppOpt = document.createElement("option");
  allAppOpt.value = "";
  allAppOpt.textContent = "全部应用";
  appSelect.append(allAppOpt);
  appIDs.forEach((id) => {
    const sample = records.find((rec) => rec.app_id === id);
    const opt = document.createElement("option");
    opt.value = id;
    opt.textContent = sample && sample.app_exists === false ? `${id}（已删除）` : id;
    appSelect.append(opt);
  });
  if (appIDs.includes(backupCenterFilters.app)) appSelect.value = backupCenterFilters.app;
  else backupCenterFilters.app = "";

  const hasOnlineAgent = onlineBackupAgents().length > 0;
  const syncBtn = document.createElement("button");
  syncBtn.type = "button";
  syncBtn.id = "backup-center-sync-btn";
  syncBtn.className = "ui-btn ui-btn--secondary ui-btn--sm";
  syncBtn.disabled = !repos.length || !hasOnlineAgent;
  if (!hasOnlineAgent) syncBtn.title = "请选择或等待在线节点后再同步远端备份";
  syncBtn.append(iconNode("refresh"), document.createTextNode("同步远端备份"));
  syncBtn.addEventListener("click", () => syncFilteredOrAllRepositories());

  filters.append(repoSelect, appSelect, syncBtn);
  toolbar.append(searchWrap, filters);
  backupSnapshotsPanel.append(toolbar);

  const tableHost = document.createElement("div");
  backupSnapshotsPanel.append(tableHost);

  const paintFilteredSnapshots = () => {
    tableHost.replaceChildren();
    const q = backupCenterFilters.query.trim().toLocaleLowerCase();
    const filtered = records.filter((rec) => {
      if (backupCenterFilters.repo && rec.repository_id !== backupCenterFilters.repo) return false;
      if (backupCenterFilters.app && rec.app_id !== backupCenterFilters.app) return false;
      if (q) {
        const hay = [
          rec.app_id,
          rec.note,
          rec.repository_name,
          rec.repository_id,
          rec.origin_agent_id,
          backupAgentName(rec.origin_agent_id),
          rec.object_key,
        ].filter(Boolean).join(" ").toLocaleLowerCase();
        if (!hay.includes(q)) return false;
      }
      return true;
    });

    if (filtered.length) {
      tableHost.append(renderSnapshotTable(filtered, { showAppColumn: true }));
      return;
    }

    if (!repos.length && !records.length) {
      const empty = document.createElement("section");
      empty.className = "ui-empty";
      const icon = document.createElement("span");
      icon.className = "ui-empty__icon";
      icon.append(iconNode("cloud", "ui-icon ui-icon--lg"));
      const title = document.createElement("h3");
      title.className = "ui-empty__title";
      title.textContent = "先添加一个 S3 备份仓库";
      const desc = document.createElement("p");
      desc.className = "ui-empty__desc";
      desc.textContent = "配置 S3 仓库后即可备份任意应用，或从现有 Bucket 同步历史快照实现灾备恢复。";
      const actions = document.createElement("div");
      actions.className = "ui-empty__actions";
      const addBtn = document.createElement("button");
      addBtn.type = "button";
      addBtn.className = "ui-btn";
      addBtn.append(iconNode("plus"), document.createTextNode("添加 S3 仓库"));
      addBtn.addEventListener("click", () => openBackupRepoDialog(null));
      actions.append(addBtn);
      empty.append(icon, title, desc, actions);
      tableHost.append(empty);
      return;
    }

    const empty = document.createElement("p");
    empty.className = "hint backup-empty";
    empty.textContent = records.length
      ? "没有匹配当前筛选条件的备份快照。"
      : "当前还没有备份快照，可在应用详情的「备份」页发起备份，或点击上方「同步远端备份」导入 S3 已有快照。";
    tableHost.append(empty);
  };

  searchInputEl.addEventListener("input", () => {
    backupCenterFilters.query = searchInputEl.value;
    paintFilteredSnapshots();
  });
  repoSelect.addEventListener("change", () => {
    backupCenterFilters.repo = repoSelect.value;
    paintFilteredSnapshots();
  });
  appSelect.addEventListener("change", () => {
    backupCenterFilters.app = appSelect.value;
    paintFilteredSnapshots();
  });
  paintFilteredSnapshots();
};

const renderBackupCenterRepos = () => {
  if (!backupReposPanel) return;
  backupReposPanel.replaceChildren();
  const repos = Array.isArray(backupCenterState.repositories) ? backupCenterState.repositories : [];

  if (!repos.length) {
    const empty = document.createElement("section");
    empty.className = "ui-empty";
    const icon = document.createElement("span");
    icon.className = "ui-empty__icon";
    icon.append(iconNode("cloud", "ui-icon ui-icon--lg"));
    const title = document.createElement("h3");
    title.className = "ui-empty__title";
    title.textContent = "还没有 S3 备份仓库";
    const desc = document.createElement("p");
    desc.className = "ui-empty__desc";
    desc.textContent = "支持最多 16 个命名 S3 仓库（AWS S3、Cloudflare R2、MinIO、内网 HTTP S3 等），凭证按仓库独立隔离。";
    const actions = document.createElement("div");
    actions.className = "ui-empty__actions";
    const addBtn = document.createElement("button");
    addBtn.type = "button";
    addBtn.className = "ui-btn";
    addBtn.append(iconNode("plus"), document.createTextNode("添加第一个 S3 仓库"));
    addBtn.addEventListener("click", () => openBackupRepoDialog(null));
    actions.append(addBtn);
    empty.append(icon, title, desc, actions);
    backupReposPanel.append(empty);
    return;
  }

  const grid = document.createElement("div");
  grid.className = "backup-repo-grid";
  repos.forEach((repo) => {
    const card = document.createElement("article");
    card.className = "ui-card backup-repo-card";
    card.dataset.repoId = repo.id;
    card.dataset.default = repo.is_default ? "true" : "false";

    const head = document.createElement("div");
    head.className = "backup-repo-card__head";
    const identity = document.createElement("div");
    identity.className = "backup-repo-card__identity";
    const name = document.createElement("strong");
    name.textContent = repo.name || repo.id;
    const idCode = document.createElement("code");
    idCode.textContent = repo.id;
    identity.append(name, idCode);

    const badges = document.createElement("div");
    badges.className = "backup-repo-card__badges";
    if (repo.is_default) {
      const defBadge = document.createElement("span");
      defBadge.className = "ui-badge ui-badge--info ui-badge--plain";
      defBadge.textContent = "默认仓库";
      badges.append(defBadge);
    }
    if (repo.plaintext_http) {
      const httpBadge = document.createElement("span");
      httpBadge.className = "ui-badge ui-badge--warning ui-badge--plain";
      httpBadge.textContent = "内网 HTTP 明文";
      badges.append(httpBadge);
    }
    const credBadge = document.createElement("span");
    credBadge.className = repo.credentials_configured
      ? "ui-badge ui-badge--success ui-badge--plain"
      : "ui-badge ui-badge--danger ui-badge--plain";
    credBadge.textContent = repo.credentials_configured ? "凭证已配置" : "缺少凭证";
    badges.append(credBadge);
    head.append(identity, badges);

    const meta = document.createElement("dl");
    meta.className = "backup-repo-meta";
    const addMeta = (label, value, mono = false) => {
      const dt = document.createElement("dt");
      dt.textContent = label;
      const dd = document.createElement("dd");
      if (mono) dd.className = "is-mono";
      dd.textContent = value;
      meta.append(dt, dd);
    };
    addMeta("端点", repo.endpoint || "—", true);
    addMeta("存储路径", `${repo.bucket || ""}${repo.prefix ? `/${repo.prefix}` : ""}`, true);
    addMeta("Region", repo.region || "自动 / 留空");
    addMeta("快照数", `${repo.record_count || 0} 条`);

    card.append(head, meta);

    const inlineState = backupRepoInlineStatus.get(repo.id);
    if (inlineState?.text) {
      const note = document.createElement("p");
      note.className = "backup-repo-inline-status";
      note.dataset.tone = inlineState.tone || "info";
      note.textContent = inlineState.text;
      card.append(note);
    }

    const hasOnlineAgent = onlineBackupAgents().length > 0;
    const actions = document.createElement("div");
    actions.className = "backup-repo-actions";
    const syncBtn = document.createElement("button");
    syncBtn.type = "button";
    syncBtn.className = "ui-btn ui-btn--secondary ui-btn--sm";
    syncBtn.dataset.repoAction = "sync";
    syncBtn.disabled = !hasOnlineAgent;
    if (!hasOnlineAgent) syncBtn.title = "请选择或等待在线节点";
    syncBtn.append(iconNode("refresh"), document.createTextNode("同步远端备份"));
    syncBtn.addEventListener("click", () => syncBackupRepository(repo));

    const testBtn = document.createElement("button");
    testBtn.type = "button";
    testBtn.className = "ui-btn ui-btn--secondary ui-btn--sm";
    testBtn.dataset.repoAction = "test";
    testBtn.disabled = !hasOnlineAgent;
    if (!hasOnlineAgent) testBtn.title = "请选择或等待在线节点";
    testBtn.append(iconNode("pulse"), document.createTextNode("测试连接"));
    testBtn.addEventListener("click", () => testSavedBackupRepository(repo));

    actions.append(syncBtn, testBtn);
    if (!repo.is_default) {
      const defBtn = document.createElement("button");
      defBtn.type = "button";
      defBtn.className = "ui-btn ui-btn--ghost ui-btn--sm";
      defBtn.dataset.repoAction = "set-default";
      defBtn.textContent = "设为默认";
      defBtn.addEventListener("click", () => setDefaultBackupRepository(repo));
      actions.append(defBtn);
    }

    const editBtn = document.createElement("button");
    editBtn.type = "button";
    editBtn.className = "ui-btn ui-btn--ghost ui-btn--sm";
    editBtn.dataset.repoAction = "edit";
    editBtn.textContent = "编辑";
    editBtn.addEventListener("click", () => openBackupRepoDialog(repo));

    const delBtn = document.createElement("button");
    delBtn.type = "button";
    delBtn.className = "ui-btn ui-btn--danger-soft ui-btn--sm";
    delBtn.dataset.repoAction = "delete";
    delBtn.textContent = "删除";
    delBtn.addEventListener("click", () => deleteBackupRepository(repo));

    actions.append(editBtn, delBtn);
    card.append(actions);
    grid.append(card);
  });
  backupReposPanel.append(grid);
};

const setBackupCenterTab = (tab) => {
  const valid = new Set(["snapshots", "repos", "schedules", "autoupdate"]);
  backupCenterTab = valid.has(tab) ? tab : "snapshots";
  const s3Tab = isBackupCenterS3Tab(backupCenterTab);
  if (backupCenterTabs) {
    backupCenterTabs.querySelectorAll("[data-backup-tab]").forEach((button) => {
      const selected = button.dataset.backupTab === backupCenterTab;
      button.setAttribute("aria-selected", String(selected));
      button.tabIndex = selected ? 0 : -1;
    });
    const activeTabBtn = backupCenterTabs.querySelector(`[data-backup-tab="${backupCenterTab}"]`);
    if (activeTabBtn && backupCenterTabs.scrollWidth > backupCenterTabs.clientWidth + 1
      && typeof activeTabBtn.scrollIntoView === "function") {
      activeTabBtn.scrollIntoView({ block: "nearest", inline: "nearest" });
    }
    if (typeof syncTabScrollCues === "function") syncTabScrollCues(backupCenterTabs);
  }
  const schedulesPanel = document.querySelector("#backup-center-schedules");
  const autoupdatePanel = document.querySelector("#backup-center-autoupdate");
  if (backupSnapshotsPanel) backupSnapshotsPanel.hidden = backupCenterTab !== "snapshots";
  if (backupReposPanel) backupReposPanel.hidden = backupCenterTab !== "repos";
  if (schedulesPanel) schedulesPanel.hidden = backupCenterTab !== "schedules";
  if (autoupdatePanel) autoupdatePanel.hidden = backupCenterTab !== "autoupdate";
  if (backupRepoAdd) {
    backupRepoAdd.hidden = !s3Tab;
    const primary = backupCenterTab === "repos" || (backupCenterState.repositories || []).length === 0;
    backupRepoAdd.className = primary ? "ui-btn ui-btn--sm" : "ui-btn ui-btn--secondary ui-btn--sm";
  }
  syncBackupCenterAgentPicker();
  if ((backupCenterTab === "schedules" || backupCenterTab === "autoupdate") && typeof loadAutomationSchedules === "function") {
    loadAutomationSchedules();
  }
  if (view === "backup-center") syncLocation();
};

const renderBackupCenter = () => {
  syncBackupCenterAgentPicker();
  const repos = Array.isArray(backupCenterState.repositories) ? backupCenterState.repositories : [];
  const records = Array.isArray(backupCenterState.records) ? backupCenterState.records : [];
  if (backupCenterTabs) {
    const snapLabel = backupCenterTabs.querySelector('#backup-tab-snapshots > span');
    const repoLabel = backupCenterTabs.querySelector('#backup-tab-repos > span');
    if (snapLabel) {
      if (records.length > 0) snapLabel.dataset.count = String(records.length);
      else delete snapLabel.dataset.count;
    }
    if (repoLabel) {
      if (repos.length > 0) repoLabel.dataset.count = String(repos.length);
      else delete repoLabel.dataset.count;
    }
  }
  setBackupCenterTab(backupCenterTab);
  renderBackupCenterSnapshots();
  renderBackupCenterRepos();
};

const loadBackupCenter = async () => {
  const seq = ++backupCenterSeq;
  try {
    const payload = await panelJSON("api/backup/center");
    if (seq !== backupCenterSeq) return false;
    backupCenterState = payload.backup_center || { repositories: [], default_repository_id: "", records: [] };
    renderBackupCenter();
    if (typeof updateWorkspaceFreshness === "function") updateWorkspaceFreshness(new Date(), { section: "automation" });
    return true;
  } catch (error) {
    if (seq !== backupCenterSeq) return false;
    showStatus(error.message || "读取备份中心失败。", true);
    renderBackupCenter();
    return false;
  }
};

const openBackupCenter = async (tab = "snapshots") => {
  if (busy) return;
  if (view !== "backup-center" && !(await confirmLeaveEditor())) return;
  if (primarySection === "resources" && typeof resourcesView?.deactivate === "function") resourcesView.deactivate();
  if (primarySection === "activity" && typeof activityView?.deactivate === "function") activityView.deactivate();
  const fromDetail = view === "detail" && selectedAppID
    ? { appID: selectedAppID, section: detailSection || "overview" }
    : null;
  if (view !== "backup-center") backupCenterReturn = fromDetail;
  advanceNavigation();
  stopLogPolling();
  closeCreate();
  filesWorkspace.unbind();
  view = "backup-center";
  primarySection = "automation";
  syncPrimaryNavUI();
  const validBackupTabs = new Set(["snapshots", "repos", "schedules", "autoupdate"]);
  backupCenterTab = validBackupTabs.has(tab) ? tab : "snapshots";
  if (sectionResourcesEl) sectionResourcesEl.hidden = true;
  if (sectionActivityEl) sectionActivityEl.hidden = true;
  syncDeployToggleVisibility();
  if (workspaceNode) workspaceNode.hidden = true;
  if (contextNode) contextNode.hidden = true;
  if (engineGuide) engineGuide.hidden = true;
  if (workspaceStaleNode) workspaceStaleNode.hidden = true;
  if (backupCenterView) backupCenterView.hidden = false;
  if (typeof renderWorkspaceFreshness === "function") renderWorkspaceFreshness();
  syncLocation();
  renderBackupCenter();
  backupCenterTitle?.focus();
  await loadBackupCenter();
};

const leaveBackupCenter = async () => {
  if (busy || view !== "backup-center") return;
  advanceNavigation();
  const returnTo = backupCenterReturn;
  backupCenterReturn = null;
  view = "list";
  primarySection = "apps";
  syncPrimaryNavUI();
  if (backupCenterView) backupCenterView.hidden = true;
  if (returnTo && selectedAgentID) {
    restoreTarget = { app: returnTo.appID, section: returnTo.section };
  }
  syncLocation();
  try {
    await renderWorkspace();
  } catch (error) {
    showStatus(error.message, true);
  }
};

const openAutomationDefault = () => setPrimarySection("automation", { tab: "snapshots" });
if (backupCenterRefresh) {
  backupCenterRefresh.addEventListener("click", () => {
    if (busy) return;
    if (backupCenterTab === "schedules" || backupCenterTab === "autoupdate") {
      loadAutomationSchedules();
    } else {
      loadBackupCenter();
    }
  });
}
if (backupRepoAdd) {
  backupRepoAdd.addEventListener("click", () => { if (!busy) openBackupRepoDialog(null); });
}
if (backupCenterAgent) {
  backupCenterAgent.addEventListener("change", () => {
    backupCenterAgentOverride = backupCenterAgent.value || "";
  });
}
if (backupCenterTabs) {
  backupCenterTabs.querySelectorAll("[data-backup-tab]").forEach((button) => {
    button.addEventListener("click", () => setBackupCenterTab(button.dataset.backupTab));
  });
}
if (backupRepoClose) backupRepoClose.addEventListener("click", closeBackupRepoDialog);
if (backupRepoCancel) backupRepoCancel.addEventListener("click", closeBackupRepoDialog);
if (backupRepoDialog) {
  backupRepoDialog.addEventListener("cancel", (event) => {
    event.preventDefault();
    closeBackupRepoDialog();
  });
}
if (backupRepoName) {
  backupRepoName.addEventListener("input", () => {
    clearFieldFeedback(backupRepoName);
    if (!backupRepoEditingID && !backupRepoIdTouched && backupRepoID) {
      backupRepoID.value = slugifyRepoID(backupRepoName.value);
    }
  });
}
if (backupRepoID) {
  backupRepoID.addEventListener("input", () => {
    backupRepoIdTouched = true;
    clearFieldFeedback(backupRepoID);
  });
}
if (backupRepoEndpoint) {
  backupRepoEndpoint.addEventListener("input", () => {
    clearFieldFeedback(backupRepoEndpoint);
    syncRepoHttpWarning();
  });
}
if (backupRepoBucket) {
  backupRepoBucket.addEventListener("input", () => clearFieldFeedback(backupRepoBucket));
}
if (backupRepoTest) {
  backupRepoTest.addEventListener("click", () => testBackupRepositoryForm());
}
if (backupRepoForm) {
  backupRepoForm.addEventListener("submit", (event) => {
    event.preventDefault();
    saveBackupRepositoryForm();
  });
}
const fillLogServices = (app) => {
  const services = Array.isArray(app.services) ? app.services : [];
  const previous = logsService ? logsService.value : "";
  if (!logsService) return;
  logsService.replaceChildren();
  if (services.length > 1) {
    const allOption = document.createElement("option");
    allOption.value = ALL_SERVICES_LOG_TARGET;
    allOption.textContent = "全部服务";
    logsService.append(allOption);
  }
  services.forEach((name) => {
    const option = document.createElement("option");
    option.value = name;
    option.textContent = name;
    logsService.append(option);
  });
  const allowed = (val) => val && (services.includes(val) || (services.length > 1 && val === ALL_SERVICES_LOG_TARGET));
  if (pendingLogService && allowed(pendingLogService)) {
    logsService.value = pendingLogService;
    pendingLogService = "";
  } else if (allowed(previous)) {
    logsService.value = previous;
  } else if (services.length) {
    logsService.value = services[0];
  }
};

const openServiceLogs = async (serviceName) => {
  const name = String(serviceName || "").trim();
  if (!name) return;
  pendingLogService = name;
  if (logsService && Array.from(logsService.options).some((opt) => opt.value === name)) {
    logsService.value = name;
    pendingLogService = "";
  }
  await setDetailSection("logs");
};

const stopLogPolling = () => {
  logsSeq += 1;
  if (logsTimer) {
    clearTimeout(logsTimer);
    logsTimer = null;
  }
  if (logsAbortController) {
    logsAbortController.abort();
    logsAbortController = null;
  }
  logsInFlight = false;
};

const setLogsState = (text, isError) => {
  if (!logsStatus) return;
  logsStatus.textContent = text;
  logsStatus.dataset.error = isError ? "true" : "false";
};

// R7: following the newest line is explicit. The toggle and the scroll
// position agree, so reading back through the buffer never jumps.
const syncLogsFollow = () => {
  if (!logsFollow) return;
  logsFollow.setAttribute("aria-pressed", String(logsFollowing));
  logsFollow.textContent = logsFollowing ? "跟随最新" : "已暂停跟随";
};

const syncLogsWrap = () => {
  if (logsWrapBtn) {
    logsWrapBtn.setAttribute("aria-pressed", String(logsWrap));
    logsWrapBtn.textContent = logsWrap ? "自动换行" : "单行滚动";
  }
  if (logsView) logsView.classList.toggle("logs-terminal--nowrap", !logsWrap);
};

const setLogsFullscreen = (next) => {
  const target = Boolean(next);
  if (logsFullscreen === target) return;
  logsFullscreen = target;
  if (logsPanel) logsPanel.classList.toggle("is-fullscreen", logsFullscreen);
  document.body.classList.toggle("logs-fullscreen-open", logsFullscreen);
  if (logsFullscreenBtn) {
    logsFullscreenBtn.setAttribute("aria-pressed", String(logsFullscreen));
    logsFullscreenBtn.setAttribute("aria-label", logsFullscreen ? "退出全屏日志" : "全屏查看日志");
    logsFullscreenBtn.title = logsFullscreen ? "退出全屏日志（Esc）" : "全屏查看日志";
    const iconUse = logsFullscreenBtn.querySelector("use");
    if (iconUse) iconUse.setAttribute("href", logsFullscreen ? "#i-minimize" : "#i-maximize");
    const span = logsFullscreenBtn.querySelector("span");
    if (span) span.textContent = logsFullscreen ? "退出全屏" : "全屏";
  }
};

const scrollLogsToEnd = ({ smooth = false } = {}) => {
  if (!logsShell) return;
  const behavior = smooth && !window.matchMedia("(prefers-reduced-motion: reduce)").matches ? "smooth" : "auto";
  if (typeof logsShell.scrollTo === "function") logsShell.scrollTo({ top: logsShell.scrollHeight, behavior });
  else logsShell.scrollTop = logsShell.scrollHeight;
};

const LOG_CONTROLS_RE = /\x1b(?:\[([0-?]*)([ -/]*)([@-~])|\][^\x07\x1b]*(?:\x07|\x1b\\|$)|[@-_])|[\x00-\x08\x0b-\x1f\x7f]/g;
const stripLogControls = (text) => String(text || "").replace(LOG_CONTROLS_RE, "");

// R7: the terminal paints one block-level row per line, so the painted DOM has
// no line breaks of its own. Copy and download rebuild the snapshot row by row,
// which keeps the line breaks and timestamps the reader sees and never carries
// terminal styling into the clipboard or the downloaded log file.
const logsSnapshotText = () => {
  if (!logsView) return "";
  const rows = Array.from(logsView.querySelectorAll(".log-line"));
  if (!rows.length) return "";
  return rows.map((row) => (row.textContent === " " ? "" : row.textContent)).join("\n");
};

const logsFullPlainText = () => {
  if (!logsRawText) return "";
  return stripLogControls(logsRawText.replace(/\n$/, ""));
};

const logsFilterActive = () => Boolean(
  logsLevelFilter !== "all" || (logsSearchQuery && logsMatchesOnly && !compileLogsMatcher().invalid)
);

const logsFileName = (filtered = false) => {
  const app = detailApp ? detailApp.id : "app";
  const rawService = logsService && logsService.value ? logsService.value : "logs";
  const service = rawService === ALL_SERVICES_LOG_TARGET ? "all-services" : rawService;
  return `${app}-${service}${filtered ? "-filtered" : ""}.log`;
};

const escapeLogRegExp = (value) => String(value || "").replace(/[.*+?^${}()|[\]\\]/g, "\\$&");

const compileLogsMatcher = () => {
  const query = logsSearchQuery;
  if (!query) return { regex: null, invalid: false };
  try {
    const source = logsSearchRegex ? query : escapeLogRegExp(query);
    return { regex: new RegExp(source, "gi"), invalid: false };
  } catch (_error) {
    return { regex: null, invalid: true };
  }
};

const serviceBadgeTone = (serviceName) => {
  const name = String(serviceName || "");
  let hash = 0;
  for (let i = 0; i < name.length; i += 1) hash = ((hash * 31) + name.charCodeAt(i)) >>> 0;
  return String(hash % 6);
};

const appendHighlightedText = (parent, text, regex, styleFn) => {
  if (!text) return false;
  if (!regex) {
    if (styleFn) {
      const span = document.createElement("span");
      span.textContent = text;
      styleFn(span);
      parent.append(span);
    } else {
      parent.append(document.createTextNode(text));
    }
    return false;
  }
  regex.lastIndex = 0;
  let matched = false;
  let lastIndex = 0;
  let m;
  while ((m = regex.exec(text)) !== null) {
    const piece = m[0];
    if (piece.length === 0) {
      regex.lastIndex = m.index + 1;
      if (regex.lastIndex > text.length) break;
      continue;
    }
    matched = true;
    if (m.index > lastIndex) {
      const before = text.slice(lastIndex, m.index);
      if (styleFn) {
        const span = document.createElement("span");
        span.textContent = before;
        styleFn(span);
        parent.append(span);
      } else {
        parent.append(document.createTextNode(before));
      }
    }
    const mark = document.createElement("mark");
    mark.className = "log-hit";
    mark.textContent = piece;
    if (styleFn) styleFn(mark);
    parent.append(mark);
    lastIndex = m.index + piece.length;
  }
  if (lastIndex < text.length) {
    const tail = text.slice(lastIndex);
    if (styleFn) {
      const span = document.createElement("span");
      span.textContent = tail;
      styleFn(span);
      parent.append(span);
    } else {
      parent.append(document.createTextNode(tail));
    }
  }
  return matched;
};

const logPalette = ["#1e293b", "#f87171", "#4ade80", "#facc15", "#60a5fa", "#e879f9", "#22d3ee", "#e2e8f0", "#94a3b8", "#fca5a5", "#86efac", "#fde68a", "#93c5fd", "#f0abfc", "#67e8f9", "#ffffff"];
const logIndexedColor = (index) => {
  if (index < 16) return logPalette[index];
  if (index >= 232) return `rgb(${Array(3).fill(8 + (index - 232) * 10).join(",")})`;
  const value = index - 16;
  const channel = (n) => n ? 55 + n * 40 : 0;
  return `rgb(${channel(Math.floor(value / 36))},${channel(Math.floor(value / 6) % 6)},${channel(value % 6)})`;
};
const appendLogANSI = (node, line, state, highlightRegex = null) => {
  const applyStyle = (el) => {
    if (state.fg) el.style.color = state.fg;
    if (state.bg) el.style.backgroundColor = state.bg;
    if (state.bold) el.style.fontWeight = "700";
    if (state.dim) el.style.opacity = "0.7";
    if (state.italic) el.style.fontStyle = "italic";
    if (state.underline) el.style.textDecoration = "underline";
  };
  const append = (text) => {
    if (!text) return;
    appendHighlightedText(node, text, highlightRegex, applyStyle);
  };
  // Only SGR changes presentation. OSC links, cursor movement and other
  // terminal commands are discarded; log content always stays a text node.
  const controls = /\x1b(?:\[([0-?]*)([ -/]*)([@-~])|\][^\x07\x1b]*(?:\x07|\x1b\\|$)|[@-_])|[\x00-\x08\x0b-\x1f\x7f]/g;
  let start = 0;
  for (const match of line.matchAll(controls)) {
    append(line.slice(start, match.index));
    start = match.index + match[0].length;
    if (match[3] !== "m" || match[2] || !/^[\d;]*$/.test(match[1])) continue;
    const codes = match[1].split(";").map((value) => Number(value || 0));
    for (let i = 0; i < codes.length; i++) {
      const code = codes[i];
      if (code === 0) { for (const key of Object.keys(state)) delete state[key]; }
      else if (code === 1) state.bold = true;
      else if (code === 2) state.dim = true;
      else if (code === 3) state.italic = true;
      else if (code === 4) state.underline = true;
      else if (code === 22) { delete state.bold; delete state.dim; }
      else if (code === 23) delete state.italic;
      else if (code === 24) delete state.underline;
      else if (code === 39) delete state.fg;
      else if (code === 49) delete state.bg;
      else if (code >= 30 && code <= 37) state.fg = logPalette[code - 30];
      else if (code >= 90 && code <= 97) state.fg = logPalette[code - 90 + 8];
      else if (code >= 40 && code <= 47) state.bg = logPalette[code - 40];
      else if (code >= 100 && code <= 107) state.bg = logPalette[code - 100 + 8];
      else if (code === 38 || code === 48) {
        const key = code === 38 ? "fg" : "bg";
        const mode = codes[++i];
        const size = mode === 5 ? 1 : mode === 2 ? 3 : 0;
        const values = codes.slice(i + 1, i + 1 + size);
        if (size && values.length === size && values.every((n) => Number.isInteger(n) && n >= 0 && n <= 255)) {
          state[key] = mode === 5 ? logIndexedColor(values[0]) : `rgb(${values.join(",")})`;
        }
        i += size;
      }
    }
  }
  append(line.slice(start));
};

const syncLogsMatchNav = () => {
  const hasQuery = Boolean(logsSearchQuery);
  const total = logsMatchedRows.length;
  if (logsMatchCount) {
    if (!hasQuery || (logsRegexError && !logsRegexError.hidden)) {
      logsMatchCount.hidden = true;
      logsMatchCount.textContent = "";
    } else {
      logsMatchCount.hidden = false;
      logsMatchCount.textContent = total > 0
        ? `命中 ${logsActiveMatchIndex + 1} / ${total}`
        : "0 条匹配";
    }
  }
  if (logsMatchPrev) {
    logsMatchPrev.hidden = !hasQuery;
    logsMatchPrev.disabled = total === 0;
  }
  if (logsMatchNext) {
    logsMatchNext.hidden = !hasQuery;
    logsMatchNext.disabled = total === 0;
  }
};

const jumpLogsMatch = (delta) => {
  if (!logsMatchedRows.length) return;
  if (logsActiveMatchIndex >= 0 && logsMatchedRows[logsActiveMatchIndex]) {
    logsMatchedRows[logsActiveMatchIndex].classList.remove("is-current-match");
  }
  logsActiveMatchIndex = (logsActiveMatchIndex + delta + logsMatchedRows.length) % logsMatchedRows.length;
  const target = logsMatchedRows[logsActiveMatchIndex];
  if (target) {
    target.classList.add("is-current-match");
    logsScrollingByReader = false;
    logsFollowing = false;
    syncLogsFollow();
    if (typeof target.scrollIntoView === "function") target.scrollIntoView({ block: "center" });
  }
  syncLogsMatchNav();
};

const syncLogsFilterControls = (totalLines, shownLines) => {
  const filtered = logsFilterActive();
  if (logsTruncatedBanner) logsTruncatedBanner.hidden = !logsTruncated;
  if (logsFilterBanner && logsFilterSummary) {
    if (filtered && totalLines > 0) {
      logsFilterSummary.textContent = `当前已启用筛选（展示 ${shownLines} / ${totalLines} 行），可按需复制或下载筛选视图或完整快照。`;
      logsFilterBanner.hidden = false;
    } else {
      logsFilterSummary.textContent = "";
      logsFilterBanner.hidden = true;
    }
  }
  if (logsCopy) logsCopy.textContent = filtered ? "复制筛选" : "复制";
  if (logsCopyFull) logsCopyFull.hidden = !filtered;
  if (logsDownload) logsDownload.textContent = filtered ? "下载筛选" : "下载";
  if (logsDownloadFull) logsDownloadFull.hidden = !filtered;
  if (logsLevelFilterNode) {
    logsLevelFilterNode.querySelectorAll("[data-logs-level]").forEach((btn) => {
      btn.setAttribute("aria-pressed", String(btn.dataset.logsLevel === logsLevelFilter));
    });
  }
  if (logsRegexBtn) logsRegexBtn.setAttribute("aria-pressed", String(logsSearchRegex));
  if (logsMatchesOnlyBtn) logsMatchesOnlyBtn.setAttribute("aria-pressed", String(logsMatchesOnly));
};

const updateLogsLevelCounts = (counts) => {
  if (!logsLevelFilterNode) return;
  ["all", "error", "warn"].forEach((key) => {
    const node = logsLevelFilterNode.querySelector(`[data-logs-level-count="${key}"]`);
    if (node) node.textContent = String(counts[key] || 0);
  });
};

const paintLogsView = () => {
  if (!logsView) return;
  const raw = logsRawText;
  const { regex, invalid } = compileLogsMatcher();
  if (logsRegexError) logsRegexError.hidden = !invalid;
  if (logsSearchInput) {
    if (invalid) logsSearchInput.setAttribute("aria-invalid", "true");
    else logsSearchInput.removeAttribute("aria-invalid");
  }
  const previousMatchIndex = logsActiveMatchIndex;
  logsMatchedRows = [];
  logsActiveMatchIndex = -1;
  syncLogsWrap();
  if (!raw) {
    logsView.replaceChildren();
    updateLogsLevelCounts({ all: 0, error: 0, warn: 0 });
    syncLogsFilterControls(0, 0);
    syncLogsMatchNav();
    if (logsEmpty) {
      logsEmpty.textContent = "当前服务的快照没有日志。";
      logsEmpty.hidden = !logsLoaded;
    }
    return;
  }
  const allServicesMode = logsService && logsService.value === ALL_SERVICES_LOG_TARGET;
  const frag = document.createDocumentFragment();
  const ansi = {};
  const lines = raw.replace(/\n$/, "").split("\n");
  const counts = { all: lines.length, error: 0, warn: 0 };
  let shownLines = 0;
  let lastErrorRow = null;
  lines.forEach((line, idx) => {
    const plain = stripLogControls(line);
    const lower = plain.toLowerCase();
    let level = "";
    if (/\b(error|fatal|panic|fail|failed|exception|err)\b/.test(lower)) { level = "error"; counts.error += 1; }
    else if (/\b(warn|warning)\b/.test(lower)) { level = "warn"; counts.warn += 1; }
    else if (/\b(ready|started|listening)\b/.test(lower)) { level = "ok"; }
    else if (/\b(debug|trace)\b/.test(lower)) { level = "debug"; }
    else if (/\binfo\b/.test(lower)) { level = "info"; }

    // Advance ANSI state even for filtered-out lines so cross-line colors stay faithful.
    const lineHasANSI = line.includes("\x1b") || Object.keys(ansi).length > 0;
    const row = document.createElement("span");
    row.className = "log-line";
    row.dataset.line = String(idx + 1);
    if (level) row.dataset.level = level;

    let searchHit = false;
    if (regex) {
      regex.lastIndex = 0;
      const probe = regex.exec(plain);
      searchHit = Boolean(probe && probe[0].length > 0);
      regex.lastIndex = 0;
    }

    const levelVisible = logsLevelFilter === "all" || level === logsLevelFilter;
    const searchVisible = !regex || !logsMatchesOnly || searchHit;
    const visible = levelVisible && searchVisible;

    const svcMatch = allServicesMode ? line.match(/^([A-Za-z0-9_.-]+)\s*\|\s?(.*)$/) : null;
    if (svcMatch) {
      const badge = document.createElement("span");
      badge.className = "log-service-badge";
      badge.dataset.tone = serviceBadgeTone(svcMatch[1]);
      appendHighlightedText(badge, svcMatch[1], regex);
      const sep = document.createElement("span");
      sep.className = "log-service-sep";
      sep.textContent = " | ";
      const body = document.createElement("span");
      const rest = svcMatch[2];
      if (rest.includes("\x1b") || Object.keys(ansi).length > 0) {
        appendLogANSI(body, rest || " ", ansi, regex);
      } else {
        const time = rest.match(/^(\d{4}-\d{2}-\d{2}[T ][\d:.Z+-]+)\s*(.*)$/);
        if (time) {
          const stamp = document.createElement("span");
          stamp.className = "log-time";
          appendHighlightedText(stamp, `${time[1]} `, regex);
          const msg = document.createElement("span");
          appendHighlightedText(msg, time[2], regex);
          body.append(stamp, msg);
        } else {
          appendHighlightedText(body, rest, regex);
        }
      }
      row.append(badge, sep, body);
    } else if (lineHasANSI) {
      appendLogANSI(row, line || " ", ansi, regex);
    } else {
      const time = line.match(/^(\d{4}-\d{2}-\d{2}[T ][\d:.Z+-]+)\s*(.*)$/);
      if (time) {
        const stamp = document.createElement("span");
        stamp.className = "log-time";
        appendHighlightedText(stamp, `${time[1]} `, regex);
        const rest = document.createElement("span");
        appendHighlightedText(rest, time[2], regex);
        row.append(stamp, rest);
      } else if (regex) {
        appendHighlightedText(row, line || " ", regex);
      } else {
        row.textContent = line || " ";
      }
    }

    if (!visible) return;
    shownLines += 1;
    if (level === "error") lastErrorRow = row;
    if (searchHit) logsMatchedRows.push(row);
    frag.append(row);
  });
  logsView.replaceChildren(frag);
  const jumpErrorBtn = document.querySelector("#logs-jump-error");
  if (jumpErrorBtn) {
    jumpErrorBtn.hidden = !lastErrorRow;
    jumpErrorBtn.onclick = () => {
      if (!lastErrorRow || !lastErrorRow.isConnected) return;
      logsFollowing = false;
      syncLogsFollow();
      lastErrorRow.scrollIntoView({ block: "center" });
      lastErrorRow.classList.add("is-current-match");
      setTimeout(() => lastErrorRow?.classList.remove("is-current-match"), 1600);
    };
  }
  if (logsMatchedRows.length) {
    logsActiveMatchIndex = previousMatchIndex >= 0
      ? Math.min(previousMatchIndex, logsMatchedRows.length - 1)
      : 0;
    logsMatchedRows[logsActiveMatchIndex].classList.add("is-current-match");
  }
  updateLogsLevelCounts(counts);
  syncLogsFilterControls(lines.length, shownLines);
  syncLogsMatchNav();
  if (logsEmpty) {
    if (shownLines === 0) {
      logsEmpty.textContent = lines.length > 0 ? "当前筛选条件下没有匹配的日志行。" : "当前服务的快照没有日志。";
      logsEmpty.hidden = false;
    } else {
      logsEmpty.hidden = true;
    }
  }
};

const resetLogsFilters = () => {
  logsSearchQuery = "";
  logsSearchRegex = false;
  logsMatchesOnly = false;
  logsLevelFilter = "all";
  logsMatchedRows = [];
  logsActiveMatchIndex = -1;
  if (logsSearchInput) {
    logsSearchInput.value = "";
    logsSearchInput.removeAttribute("aria-invalid");
  }
  if (logsRegexError) logsRegexError.hidden = true;
  syncLogsFilterControls(0, 0);
  syncLogsMatchNav();
};

const resetLogsTerminal = () => {
  logsSeq += 1;
  logsLoaded = false;
  logsSnapshotKey = "";
  logsRawText = "";
  logsTruncated = false;
  logsMatchedRows = [];
  logsActiveMatchIndex = -1;
  logsFollowing = true;
  syncLogsFollow();
  if (logsView) { logsView.textContent = ""; logsView.dataset.error = "false"; }
  if (logsEmpty) logsEmpty.hidden = true;
  if (logsTruncatedBanner) logsTruncatedBanner.hidden = true;
  if (logsFilterBanner) logsFilterBanner.hidden = true;
  if (logsShell) logsShell.scrollTop = 0;
  updateLogsLevelCounts({ all: 0, error: 0, warn: 0 });
  syncLogsMatchNav();
  setLogsState("", false);
};
const logsContextCurrent = () => detailApp && view === "detail" && detailSection === "logs";
const scheduleNextLogPoll = () => {
  if (logsTimer) { clearTimeout(logsTimer); logsTimer = null; }
  if (!logsContextCurrent() || logsPaused || document.visibilityState === "hidden") return;
  if (!(logsService && logsService.value)) return;
  const delay = logsFailures > 0
    ? Math.min(30000, LOG_REFRESH_MS * Math.pow(2, Math.min(logsFailures, 3)))
    : LOG_REFRESH_MS;
  logsTimer = setTimeout(() => {
    logsTimer = null;
    fetchLogs();
  }, delay);
};
const fetchLogs = async () => {
  if (!logsContextCurrent() || document.visibilityState === "hidden" || logsInFlight) return;
  const service = logsService ? logsService.value : "";
  if (!service) {
    resetLogsTerminal();
    setLogsState("没有可查看的服务", false);
    stopLogPolling();
    return;
  }
  const appID = detailApp.id;
  const key = `${selectedAgentID}/${appID}/${service}/${logsTail}/${logsSince}/${logsTimestamps}/${logsColor}`;
  if (logsSnapshotKey !== key) { resetLogsTerminal(); logsSnapshotKey = key; }
  const serviceLabel = service === ALL_SERVICES_LOG_TARGET ? "全部服务" : service;
  logsContext.textContent = `节点 ${agentDisplayName(effectiveAgentFor(detailApp)) || detailApp.agent_id || ""} · 应用 ${appID} · 服务 ${serviceLabel} · 最近 ${logsTail} 行 · 每 4 秒读取快照`;
  const seq = ++logsSeq;
  const context = contextSnapshot();
  const current = () => seq === logsSeq && contextCurrent(context) && logsContextCurrent() && detailApp.id === appID && logsService.value === service;
  logsInFlight = true;
  if (logsAbortController) logsAbortController.abort();
  logsAbortController = new AbortController();
  setLogsState(logsLoaded ? "正在刷新，显示上次快照" : "正在读取日志快照…", false);
  try {
    const reqBody = {
      service,
      tail: logsTail,
      ...(logsSince ? { since: logsSince } : {}),
      ...(logsTimestamps ? { timestamps: true } : {}),
      ...(logsColor ? { color: true } : {}),
    };
    const payload = await sendPluginJSON(`api/apps/${encodeURIComponent(appID)}/logs`, reqBody, { signal: logsAbortController.signal });
    if (!current()) return;
    logsFailures = 0;
    logsRawText = payload.logs || "";
    logsTruncated = Boolean(payload.logs_truncated);
    if (logsLegacyBanner) logsLegacyBanner.hidden = !payload.logs_legacy_fallback;
    logsView.textContent = payload.logs || "";
    logsView.dataset.error = "false";
    logsLoaded = true;
    paintLogsView();
    // A fresh snapshot keeps following the reader who was at the end.
    if (logsFollowing) scrollLogsToEnd();
    setLogsState(`${logsPaused ? "已暂停自动刷新" : "自动刷新"} · 最近读取 ${formatCompactTime(new Date(), { timeOnly: true, seconds: true })}`, false);
  } catch (error) {
    if (isAbortError(error) || !current()) return;
    logsFailures += 1;
    logsView.dataset.error = "true";
    setLogsState(logsLoaded ? "自动刷新失败，已保留上次快照" : "日志读取失败，请重试", true);
    if (!logsLoaded) showStatus(error.message, true);
  } finally {
    if (seq === logsSeq) {
      logsInFlight = false;
      logsAbortController = null;
      scheduleNextLogPoll();
    }
  }
};
const startLogPolling = () => {
  stopLogPolling();
  if (view !== "detail" || detailSection !== "logs" || logsPaused || document.visibilityState === "hidden") return;
  logsFailures = 0;
  fetchLogs();
};
logsTailSelect?.addEventListener("change", () => {
  logsTail = Math.max(10, Number(logsTailSelect.value) || 200);
  if (logsContextCurrent()) startLogPolling();
});
logsSinceSelect?.addEventListener("change", () => {
  logsSince = String(logsSinceSelect.value || "");
  if (logsContextCurrent()) startLogPolling();
});
logsTimestampsBtn?.addEventListener("click", () => {
  logsTimestamps = !logsTimestamps;
  logsTimestampsBtn.setAttribute("aria-pressed", String(logsTimestamps));
  if (logsContextCurrent()) startLogPolling();
});
logsColorBtn?.addEventListener("click", () => {
  logsColor = !logsColor;
  logsColorBtn.setAttribute("aria-pressed", String(logsColor));
  if (logsContextCurrent()) startLogPolling();
});

// R4: one visual primary in the detail header; stopping stays a soft danger
// action and the remaining lifecycle actions read as secondaries. The kit's
// control shape lives on `.ui-btn`, so every header control keeps that base
// class and only gains or drops a variant.
const setDetailPrimary = (primary) => {
  [
    ["open", detailOpen],
    ["start", detailStart],
    ["restart", detailRestart],
    ["stop", detailStop],
  ].forEach(([id, node]) => {
    if (!node) return;
    const filled = id === primary;
    node.classList.add("ui-btn");
    if (id === "stop") node.classList.toggle("ui-btn--danger-soft", !filled);
    else node.classList.toggle("ui-btn--secondary", !filled);
    node.dataset.primary = String(filled);
  });
};

// Tabs carry how many entries and records sit behind them. The count lives on
// the label as data so the tab's accessible name and text stay unchanged.
const paintSectionCounts = (app) => {
  if (!detailNav) return;
  const rules = Array.isArray(app.rules) ? app.rules : [];
  const records = Array.isArray(app.backups) ? app.backups : [];
  const counts = {
    http: app.rules_error ? 0 : rules.length,
    backup: app.backups_error ? 0 : records.length,
  };
  detailNav.querySelectorAll("[data-section]").forEach((tab) => {
    const label = tab.querySelector("span");
    if (!label) return;
    const count = counts[tab.dataset.section] || 0;
    if (count > 0) label.dataset.count = String(count);
    else delete label.dataset.count;
  });
};

const paintDetail = (app, composeRevision) => {
  const appChanged = !detailApp || detailApp.id !== app.id;
  if (appChanged || detailApp?.agent_id !== app.agent_id) filesWorkspace.unbind();
  detailApp = app;
  selectedAppID = app.id;
  markSelectedApp(app.id);
  const displayTitle = app.meta?.display_name || app.name || app.id;
  if (detailTitle) {
    if (app.meta?.display_name) detailTitle.textContent = app.meta.display_name;
    else detailTitle.textContent = app.name || app.id;
  }
  const detailMark = document.querySelector("#detail-mark");
  if (detailMark) {
    if (window.DockerAppCatalog) {
      window.DockerAppCatalog.applyAppIconNode(detailMark, app);
    } else {
      const mark = appMark(displayTitle);
      detailMark.textContent = mark.letters;
      detailMark.dataset.tone = mark.tone;
    }
  }
  document.querySelector("#detail-context").textContent = `节点：${agentDisplayName(effectiveAgentFor(app)) || app.agent_id || ""} · 应用：${app.id}`;
  const detailOperable = isAppNodeReady(app);
  if (composeSubmit) {
    composeSubmit.disabled = busy || (isFleetMode() && !detailOperable);
    composeSubmit.title = isFleetMode() && !detailOperable ? "目标节点离线或未就绪，写操作已禁用" : "";
  }
  if (detailStatus) {
    const hasUpdate = app.notice === "有新版本" || app.status === "有新版本";
    const status = app.status && app.status !== "有新版本" ? app.status : (hasUpdate ? "有新版本" : "");
    detailStatus.textContent = status;
    detailStatus.hidden = !status;
    if (status) detailStatus.dataset.status = status;
    else delete detailStatus.dataset.status;
  }
  const openURL = firstEnabledRuleURL(app);
  if (detailOpen) {
    detailOpen.hidden = !openURL;
    const openLabel = detailOpen.querySelector("span");
    if (openLabel) openLabel.textContent = "打开";
    else detailOpen.textContent = "打开";
    if (openURL) detailOpen.setAttribute("href", openURL);
    else detailOpen.removeAttribute("href");
  }
  if (detailDomain) {
    const rule = (Array.isArray(app.rules) ? app.rules : []).find((item) => item.enabled !== false && String(item.domain || "").trim());
    const domain = rule ? String(rule.domain || "").trim() : "";
    detailDomain.hidden = !domain;
    detailDomain.textContent = domain ? displayHost(openURL || domain) : "";
    if (openURL) detailDomain.setAttribute("href", openURL);
    else if (domain) detailDomain.setAttribute("href", /^https?:\/\//i.test(domain) ? domain : `https://${domain}`);
    else detailDomain.removeAttribute("href");
  }
  const actionsByID = new Map((Array.isArray(app.actions) ? app.actions : []).map((action) => [action.id, action]));
  [
    ["start", detailStart],
    ["stop", detailStop],
    ["restart", detailRestart],
  ].forEach(([id, button]) => {
    if (!button) return;
    const action = actionsByID.get(id);
    button.hidden = !action;
    if (!action) return;
    const label = action.label || id;
    const span = button.querySelector("span");
    if (span) span.textContent = label;
    else button.textContent = label;
    if (isFleetMode() && !detailOperable) {
      button.disabled = true;
      button.title = "目标节点离线或未就绪，写操作已禁用";
    } else if (!busy) {
      button.disabled = false;
      button.title = "";
    }
  });
  // R4: the header keeps a single filled primary — open when the app has an
  // entry, otherwise the lifecycle action the API actually allows.
  setDetailPrimary(openURL ? "open" : actionsByID.has("restart") ? "restart" : actionsByID.has("start") ? "start" : "");
  paintSectionCounts(app);
  renderOverview(app);
  if (composeFilledFor !== app.id) fillCompose(app, composeRevision);
  renderHTTP(app);
  renderBackup(app);
  fillLogServices(app);
  if (appChanged) {
    setLogsFullscreen(false);
    resetLogsFilters();
    resetLogsTerminal();
  }
  scheduleImageRefresh([app]);
};

const setDetailSection = async (section) => {
  const navigation = navigationSnapshot();
  const next = section || "overview";
  const previousSection = detailSection;
  if (next !== "files" && !(await filesWorkspace.confirmLeave())) return false;
  if (!navigationCurrent(navigation)) return false;
  if (next !== detailSection) advanceNavigation();
  if (detailSection === "logs" && next !== "logs") {
    setLogsFullscreen(false);
    stopLogPolling();
  }
  detailSection = next;
  if (view === "detail") syncLocation();
  document.querySelectorAll("[data-section-panel]").forEach((panel) => {
    panel.hidden = panel.getAttribute("data-section-panel") !== next;
  });
  if (detailNav) {
    detailNav.querySelectorAll("[data-section]").forEach((button) => {
      const selected = button.dataset.section === next;
      button.setAttribute("aria-current", selected ? "page" : "false");
      button.setAttribute("aria-selected", String(selected));
      button.tabIndex = selected ? 0 : -1;
    });
    // R11: a scrolling tab strip keeps the active entry in view, including
    // when a section is restored from the URL or moved to with the keyboard.
    const activeTab = detailNav.querySelector(`[data-section="${next}"]`);
    if (activeTab && detailNav.scrollWidth > detailNav.clientWidth + 1
      && typeof activeTab.scrollIntoView === "function") {
      activeTab.scrollIntoView({ block: "nearest", inline: "nearest" });
    }
    if (typeof syncTabScrollCues === "function") syncTabScrollCues(detailNav);
  }
  if (next === "files" && detailApp) filesWorkspace.bind(detailApp);
  if (next === "compose") {
    paintCodeEditor(detailComposeInput);
    paintCodeEditor(detailEnvInput);
  }
  if (next === "logs") {
    if (pendingLogService && logsService && Array.from(logsService.options).some((opt) => opt.value === pendingLogService)) {
      logsService.value = pendingLogService;
      pendingLogService = "";
    }
    if (previousSection !== "logs") logsPaused = false;
    if (logsPause) {
      logsPause.textContent = logsPaused ? "继续" : "暂停";
      logsPause.setAttribute("aria-pressed", String(logsPaused));
    }
    if (logsRefresh) logsRefresh.dataset.action = "logs";
    startLogPolling();
  }
  return true;
};

// R2: the current application and section stay addressable so a reload returns to them.
const syncLocation = () => {
  const url = new URL(window.location.href);
  if (selectedAgentID) url.searchParams.set("agent_id", selectedAgentID);
  else url.searchParams.delete("agent_id");
  if (primarySection === "automation" || view === "backup-center") {
    url.searchParams.delete("view");
    url.searchParams.delete("app");
    url.searchParams.set("section", "automation");
    url.searchParams.set("tab", backupCenterTab || "snapshots");
  } else if (primarySection === "resources") {
    url.searchParams.delete("view");
    url.searchParams.delete("app");
    url.searchParams.set("section", "resources");
    const resTab = typeof resourcesView?.getActiveTab === "function" ? resourcesView.getActiveTab() : "";
    if (resTab) url.searchParams.set("tab", resTab);
    else url.searchParams.delete("tab");
  } else if (primarySection === "activity") {
    url.searchParams.delete("view");
    url.searchParams.delete("app");
    url.searchParams.delete("tab");
    url.searchParams.set("section", "activity");
  } else if (view === "detail" && selectedAppID) {
    url.searchParams.delete("view");
    url.searchParams.delete("tab");
    url.searchParams.set("app", selectedAppID);
    url.searchParams.set("section", detailSection || "overview");
  } else {
    url.searchParams.delete("view");
    url.searchParams.delete("tab");
    url.searchParams.delete("app");
    url.searchParams.delete("section");
  }
  if (url.href !== window.location.href) window.history.replaceState({}, "", url);
};

const leaveDetail = async ({ force } = {}) => {
  if (view === "backup-center" || primarySection === "automation") return false;
  const navigation = navigationSnapshot();
  const leavingAppID = selectedAppID;
  if (!force && !(await confirmLeaveEditor())) return false;
  if (!navigationCurrent(navigation)) return false;
  advanceNavigation();
  setLogsFullscreen(false);
  stopLogPolling();
  resetLogsFilters();
  resetLogsTerminal();
  clearPreflight("compose");
  filesWorkspace.unbind();
  view = "list";
  selectedAppID = "";
  detailApp = null;
  detailSection = "overview";
  logsPaused = false;
  logsLoaded = false;
  composeFilledFor = "";
  filesMountedFor = "";
  markSelectedApp(listSelectionID);
  syncLocation();
  showStatus("", false);
  renderIdleOverview(lastApps);
  syncListPanel();
  if (!force) {
    const target = listNode.querySelector(`[data-id="${leavingAppID}"] [data-action="detail"]`) || deployToggle;
    if (target?.getClientRects().length) target.focus();
  }
  return true;
};

const showDetail = async (appID, section, composeRevision = composeDraft.revision) => {
  const forceRefresh = pendingDetailForceRefresh;
  pendingDetailForceRefresh = false;
  const snapshot = contextSnapshot();
  const previousNavigation = navigationSnapshot();
  if (appID !== selectedAppID && !(await confirmLeaveEditor())) return;
  if (!navigationCurrent(previousNavigation)) return;
  const quiet = view === "detail" && selectedAppID === appID;
  if (!quiet && detailInFlight === appID) return;
  advanceNavigation();
  const navigation = navigationSnapshot();
  const request = ++detailRequest;
  const trigger = listNode.querySelector(`[data-id="${appID}"] [data-action="detail"]`);
  const loadingMessage = `正在读取 ${appID} 的详情…`;
  detailInFlight = appID;
  if (!quiet) {
    if (trigger) {
      trigger.disabled = true;
      trigger.textContent = "加载中…";
      trigger.setAttribute("aria-busy", "true");
    }
    showStatus(loadingMessage, false);
  }
  try {
    const payload = forceRefresh
      ? await panelJSON(`api/apps/${encodeURIComponent(appID)}?refresh=1`)
      : await panelJSON(`api/apps/${encodeURIComponent(appID)}`);
    if (!navigationCurrent(navigation) || request !== detailRequest) return;
    const app = payload.app;
    if (!app) throw Object.assign(new Error("应用已不存在。"), { status: 404 });
    if (app.id !== appID || (snapshot.agent !== ALL_NODES_ID && app.agent_id !== snapshot.agent)) throw new Error("应用与当前节点不匹配，请刷新列表。");
    view = "detail";
    listSelectionID = appID;
    syncLocation();
    closeCreate();
    paintDetail(app, composeRevision);
    if (!(await setDetailSection(section || detailSection || "overview"))) return;
    syncListPanel();
    if (previousNavigation.view !== "detail" || previousNavigation.app !== appID) {
      detailTitle?.focus();
    }
    return !app.rules_error;
  } catch (error) {
    if (!navigationCurrent(navigation) || request !== detailRequest) return;
    const missing = error.status === 404 || error.message === "app is unknown";
    if (view === "detail" && selectedAppID === appID
      && (composeDraft.revision !== composeRevision || activeDrafts().some((item) => item.active && item.draft?.dirty))) {
      showFormFeedback(composeForm, "详情刷新失败，已保留当前编辑。", "failed");
      showStatus(missing ? "应用已不存在，当前编辑已保留。" : "详情刷新失败，当前编辑已保留。", true);
      return false;
    }
    await leaveDetail({ force: true });
    showStatus(missing ? "应用已不存在。" : error.message, true);
    return false;
  } finally {
    if (detailInFlight === appID && request === detailRequest) detailInFlight = "";
    if (!quiet && trigger) {
      trigger.textContent = "详情";
      trigger.removeAttribute("aria-busy");
      trigger.disabled = busy;
      if (busy) trigger.dataset.beforeBusy = "false";
    }
    if (!quiet && request === detailRequest && statusNode.textContent === loadingMessage) showStatus("", false);
  }
};

const loadEngine = async () => {
  if (!selectedAgentID) return null;
  const snapshot = contextSnapshot();
  const signal = workspaceAbortController?.signal;
  const payload = await panelJSON(
    `api/engine?agent_id=${encodeURIComponent(snapshot.agent)}`,
    signal ? { signal } : {},
  );
  const engine = payload.engine || null;
  if (contextCurrent(snapshot)) {
    rememberEngine(snapshot.agent, engine);
    agentPicker.refresh();
  }
  return engine;
};

const renderGuide = (engine) => {
  const command = engine?.command || {};
  if (engineScript) engineScript.textContent = command.script || OFFICIAL_INSTALL_SCRIPT;
  const daemonJSON = command.daemon_json || "";
  if (daemonNode) daemonNode.textContent = daemonJSON;
  if (daemonWrap) daemonWrap.hidden = !daemonJSON;
};

const showUnreadyGuide = (engine) => {
  if (engine?.state !== "missing") {
    showContext("detection-failed");
    return;
  }
  const viewState = engine && engine.ready !== true
    ? engine
    : { ready: false, command: engine?.command || { script: OFFICIAL_INSTALL_SCRIPT } };
  lastEngine = viewState;
  engineReady = false;
  if (deployToggle) deployToggle.hidden = true;
  if (diskCleanup) diskCleanup.hidden = true;
  if (workspaceNode) workspaceNode.hidden = true;
  if (view === "detail") leaveDetail({ force: true });
  renderGuide(viewState);
  renderEngineBadge(viewState);
  showContext(executionFaceUnavailable(viewState) ? "execution-unavailable" : "unready");
};

const executionFaceUnavailable = (engine) => agentOnline && engine?.state === "report-offline";

const showContext = (which) => {
  if (primarySection !== "apps") {
    if (contextNode) contextNode.hidden = true;
    if (engineGuide) engineGuide.hidden = true;
    return;
  }
  document.querySelector("#app-detection-failed").hidden = which !== "detection-failed";
  document.querySelector("#app-node-denied").hidden = which !== "denied";
  if (nodeEmpty) nodeEmpty.hidden = which !== "empty";
  if (undeployedNode) undeployedNode.hidden = which !== "undeployed";
  if (offlineNode) offlineNode.hidden = which !== "offline";
  if (executionUnavailableNode) executionUnavailableNode.hidden = which !== "execution-unavailable";
  if (engineGuide) engineGuide.hidden = which !== "unready";
  if (contextNode) contextNode.hidden = !["empty", "undeployed", "offline", "execution-unavailable", "detection-failed", "denied"].includes(which);
};

let imageRefreshTimer = null;
let imageRefreshAgent = "";
let imageRefreshAttempts = 0;
const appHasPendingImageListing = (app) => Boolean(
  app && (app.image_checking || serviceImages(app).some((service) => service.listing === "pending")),
);
const scheduleImageRefresh = (apps) => {
  clearTimeout(imageRefreshTimer);
  imageRefreshTimer = null;
  if (imageRefreshAgent !== selectedAgentID) {
    imageRefreshAgent = selectedAgentID;
    imageRefreshAttempts = 0;
  }
  if (!apps.some(appHasPendingImageListing)) {
    imageRefreshAttempts = 0;
    return;
  }
  if (imageRefreshAttempts >= 24) return;
  const delay = imageRefreshAttempts < 8 ? 1500 : imageRefreshAttempts < 16 ? 2500 : 4000;
  const snapshot = contextSnapshot();
  imageRefreshTimer = setTimeout(async () => {
    imageRefreshTimer = null;
    if (!contextCurrent(snapshot) || document.visibilityState === "hidden") return;
    if (busy || !createPanel.hidden || primarySection !== "apps" || view === "backup-center" || (view === "detail" && detailSection !== "overview")) { scheduleImageRefresh(apps); return; }
    imageRefreshAttempts += 1;
    const navigation = navigationSnapshot();
    if (imageRefreshAbortController) imageRefreshAbortController.abort();
    const controller = new AbortController();
    imageRefreshAbortController = controller;
    try {
      if (view === "detail") {
        await showDetail(selectedAppID, detailSection);
      } else {
        const payload = snapshot.agent === ALL_NODES_ID
          ? await panelJSON("api/apps", { signal: controller.signal })
          : await panelJSON(`api/apps?agent_id=${encodeURIComponent(snapshot.agent)}`, { signal: controller.signal });
        if (!navigationCurrent(navigation)) return;
        renderApps(payload.apps);
        syncListPanel();
      }
    } catch (error) {
      if (isAbortError(error)) return;
      if (navigationCurrent(navigation)) scheduleImageRefresh(apps);
    } finally {
      if (imageRefreshAbortController === controller) imageRefreshAbortController = null;
    }
  }, delay);
};

const applyInventoryFilter = () => {
  const query = (document.querySelector("#app-search")?.value || "").trim().toLocaleLowerCase();
  const filter = document.querySelector("#app-filter")?.value || "all";
  const groupFilter = document.querySelector("#app-group-filter")?.value || "all";
  const nodeFilter = isFleetMode() ? fleetNodeFilter : "all";
  const rows = Array.from(listNode.querySelectorAll(".app-card"));
  const visibleIDs = new Set();
  let visible = 0;
  let visibleAttention = 0;
  let visibleRunning = 0;
  rows.forEach((row) => {
    const bucket = row.dataset.bucket || "stopped";
    const matches = filter === "all"
      || filter === "running" && bucket === "running"
      || filter === "updates" && row.dataset.updateAvailable === "true"
      || filter === "stopped" && bucket === "stopped";
    const nodeMatches = nodeFilter === "all" || row.dataset.agentId === nodeFilter;
    const groupMatches = groupFilter === "all" || (row.dataset.group || "") === groupFilter;
    row.hidden = !matches || !nodeMatches || !groupMatches || !(row.dataset.search || "").includes(query);
    if (!row.hidden) {
      visible += 1;
      visibleIDs.add(row.dataset.id);
      if (row.dataset.fleetRank === "running") visibleRunning += 1;
      else visibleAttention += 1;
    }
  });
  const tableBody = document.querySelector("#app-table-body");
  if (tableBody) {
    tableBody.querySelectorAll("tr[data-app-row]").forEach((tr) => {
      tr.hidden = !visibleIDs.has(tr.dataset.appRow);
    });
  }
  const grouped = !query && filter === "all" && nodeFilter === "all" && groupFilter === "all";
  listNode.querySelectorAll(".fleet-group").forEach((group) => {
    const count = group.dataset.group === "attention" ? visibleAttention : visibleRunning;
    group.hidden = !grouped || count === 0;
    const num = group.querySelector("b");
    if (num) num.textContent = String(count);
  });
  document.querySelector("#app-no-results").hidden = !rows.length || visible > 0;
  if (typeof syncAppsViewMode === "function") syncAppsViewMode(rows.length > 0 && visible > 0);
  if (inventoryChipsNode) {
    inventoryChipsNode.querySelectorAll("[data-filter]").forEach((chip) => {
      chip.setAttribute("aria-pressed", String(chip.dataset.filter === filter));
    });
  }
  if (fleetSummaryNode) {
    fleetSummaryNode.querySelectorAll("[data-node-filter]").forEach((chip) => {
      chip.setAttribute("aria-pressed", String(chip.dataset.nodeFilter === nodeFilter));
    });
  }
  const summary = document.querySelector("#inventory-summary");
  if (query || filter !== "all" || nodeFilter !== "all" || groupFilter !== "all") summary.textContent = `${visible} / ${rows.length}`;
  else if (visibleAttention) summary.textContent = `${visibleAttention} 个需要关注`;
  else summary.textContent = `${rows.length} 个应用`;
  if (typeof syncBatchUI === "function") syncBatchUI();
};
const searchInput = document.querySelector("#app-search");
const searchClear = document.querySelector("#app-search-clear");
const syncSearchClear = () => {
  if (searchClear) searchClear.hidden = !(searchInput && searchInput.value);
};
searchInput?.addEventListener("input", () => { syncSearchClear(); applyInventoryFilter(); });
searchClear?.addEventListener("click", () => {
  if (!searchInput) return;
  searchInput.value = "";
  syncSearchClear();
  applyInventoryFilter();
  searchInput.focus();
});
document.querySelector("#app-filter")?.addEventListener("change", applyInventoryFilter);
document.querySelector("#empty-deploy")?.addEventListener("click", () => { if (!busy) deployToggle?.click(); });
document.addEventListener("keydown", (event) => {
  if (event.key !== "ArrowDown" && event.key !== "ArrowUp") return;
  if (event.ctrlKey || event.metaKey || event.altKey || event.isComposing) return;
  const target = event.target;
  if (!(target instanceof HTMLElement) || target.matches("input, textarea, select") || target.isContentEditable) return;
  // The detail view only moves between cards while focus is in the rail.
  if (view !== "list" && !target.closest("#app-list")) return;
  const cards = [...listNode.querySelectorAll(".app-card")].filter((row) => !row.hidden);
  if (!cards.length) return;
  const owner = target.closest(".app-card");
  const current = owner ? cards.indexOf(owner) : -1;
  if (current < 0 && !target.closest("#app-list")) return;
  event.preventDefault();
  const next = current < 0
    ? cards[event.key === "ArrowDown" ? 0 : cards.length - 1]
    : cards[Math.min(cards.length - 1, Math.max(0, current + (event.key === "ArrowDown" ? 1 : -1)))];
  next.focus();
  next.scrollIntoView({ block: "nearest" });
});
document.addEventListener("keydown", (event) => {
  if (event.key !== "/" || event.ctrlKey || event.metaKey || event.altKey || event.isComposing) return;
  const target = event.target;
  const editable = target instanceof HTMLElement
    && (target.matches("input, textarea, select") || target.isContentEditable);
  // The search box is only visible on the list and in the wide-screen rail.
  if (editable || !searchInput?.getClientRects().length) return;
  event.preventDefault();
  searchInput.focus();
  searchInput.select();
});
document.addEventListener("keydown", (event) => {
  if (event.key !== "Escape" || event.ctrlKey || event.metaKey || event.altKey || event.isComposing) return;
  if (document.querySelector("dialog[open]")) return;
  if (logsFullscreen) {
    event.preventDefault();
    setLogsFullscreen(false);
    return;
  }
  if (busy) return;
  const target = event.target;
  if (target instanceof HTMLElement && (target.matches("input, textarea, select") || target.isContentEditable)) return;
  if (view === "backup-center") {
    event.preventDefault();
    setPrimarySection("apps");
    return;
  }
  if (view !== "detail") return;
  event.preventDefault();
  leaveDetail();
});

// T1: actionable idle overview for the list view.
const appBucket = (app) => {
  const status = String(app && app.status ? app.status : "").trim();
  if (status === "运行中") return "running";
  if (status === "发布中") return "publishing";
  return "stopped";
};
const appHasUpdate = (app) => Boolean(app) && (
  app.notice === "有新版本"
  || app.status === "有新版本"
  || serviceImages(app).some((service) => service.update)
);
// 0 updates, 1 stopped or failed, 2 publishing, 3 healthy. The list and the
// idle stage both use this so the things a person must touch stay together.
const fleetRank = (app) => {
  if (appHasUpdate(app)) return 0;
  const bucket = appBucket(app);
  if (bucket === "stopped") return 1;
  if (bucket === "publishing") return 2;
  return 3;
};
const sortFleet = (apps) => [...apps].sort((left, right) => {
  const byRank = fleetRank(left) - fleetRank(right);
  if (byRank) return byRank;
  return String(left.name || left.id).localeCompare(String(right.name || right.id), "zh");
});
const attentionApps = (apps) => sortFleet(Array.isArray(apps) ? apps : []).filter((app) => fleetRank(app) < 3);

const renderIdleOverview = (apps) => {
  if (!detailIdle) return;
  const list = Array.isArray(apps) ? apps : [];
  const attention = attentionApps(list);
  const agent = selectedAgent();
  detailIdle.replaceChildren();

  const head = document.createElement("header");
  head.className = "idle-head";
  head.dataset.tone = attention.length ? "attention" : (list.length ? "calm" : "empty");
  const title = document.createElement("h2");
  if (!list.length) {
    title.textContent = "从第一份 Compose 开始";
  } else {
    const figure = document.createElement("span");
    figure.className = "idle-figure";
    figure.textContent = String(attention.length || list.length);
    const label = document.createElement("span");
    label.className = "idle-figure-label";
    label.textContent = attention.length ? "个需要处理" : "个运行中";
    title.append(figure, label);
  }
  const desc = document.createElement("p");
  desc.className = "idle-desc";
  desc.textContent = attention.length
    ? "更新、停止、异常和发布中的应用排在左侧最上面。点一条就开始处理。"
    : (list.length ? "没有需要处理的应用。从左侧点开任意一个，或部署新的 Compose。" : "部署一个应用后，停止、更新和异常会集中出现在这里。");
  head.append(title, desc);

  const attentionSection = document.createElement("section");
  attentionSection.className = "idle-panel idle-panel--attention";
  const attentionHead = document.createElement("div");
  attentionHead.className = "idle-panel-head";
  const attentionTitle = document.createElement("h3");
  attentionTitle.textContent = "需要关注";
  const attentionCount = document.createElement("span");
  attentionCount.className = "idle-count";
  attentionCount.textContent = String(attention.length);
  attentionHead.append(attentionTitle, attentionCount);
  attentionSection.append(attentionHead);

  if (attention.length) {
    const rows = document.createElement("div");
    rows.className = "idle-list";
    const shown = attention.slice(0, 8);
    shown.forEach((app) => {
      const button = document.createElement("button");
      button.type = "button";
      button.className = "idle-app";
      const update = appHasUpdate(app);
      const dot = document.createElement("span");
      dot.className = "app-signal";
      const rank = fleetRank(app);
      dot.dataset.tone = rank === 0 ? "update" : rank === 2 ? "publishing" : "stopped";
      const copy = document.createElement("span");
      copy.className = "idle-app__copy";
      const name = document.createElement("strong");
      name.textContent = app.name || app.id;
      const meta = document.createElement("span");
      meta.className = "idle-app__meta";
      const domain = firstEnabledRuleURL(app);
      meta.textContent = domain ? displayHost(domain) : (update ? "有新版本" : (app.status || "已停止"));
      copy.append(name, meta);
      const flag = document.createElement("span");
      flag.className = "idle-app__flag";
      flag.dataset.tone = update ? "warning" : (app.status === "异常" ? "danger" : app.status === "部分异常" ? "warning" : "muted");
      flag.textContent = update ? "可更新" : (app.status || "需处理");
      button.append(dot, copy, flag);
      button.addEventListener("click", () => { if (!busy) showDetail(app.id, "overview"); });
      rows.append(button);
    });
    attentionSection.append(rows);
    if (attention.length > shown.length) {
      const more = document.createElement("p");
      more.className = "idle-more";
      more.textContent = `还有 ${attention.length - shown.length} 个，在左侧「需要关注」里。`;
      attentionSection.append(more);
    }
  } else {
    const empty = document.createElement("p");
    empty.className = "idle-empty";
    empty.textContent = list.length ? "没有需要处理的应用。" : "还没有应用，先部署一个。";
    attentionSection.append(empty);
  }

  const grid = document.createElement("div");
  grid.className = "idle-grid";

  const nodePanel = document.createElement("section");
  nodePanel.className = "idle-panel";
  const nodeTitle = document.createElement("h3");
  nodeTitle.textContent = "节点";
  const facts = document.createElement("dl");
  facts.className = "idle-facts";
  const addFact = (label, value) => {
    const dt = document.createElement("dt");
    dt.textContent = label;
    const dd = document.createElement("dd");
    dd.textContent = value;
    facts.append(dt, dd);
  };
  addFact("节点", isFleetMode() ? `全部节点（${agentsCache.length} 台）` : (agentDisplayName(agent) || "未选择"));
  addFact("引擎", isFleetMode() ? `${readyAgents().length}/${agentsCache.length} 已就绪` : (lastEngine?.version ? `Docker ${lastEngine.version}` : (engineReady ? "Docker 已就绪" : "状态未知")));
  addFact("应用", `${list.length} 个`);
  nodePanel.append(nodeTitle, facts);

  const quickPanel = document.createElement("section");
  quickPanel.className = "idle-panel";
  const quickTitle = document.createElement("h3");
  quickTitle.textContent = "快速开始";
  const quickCopy = document.createElement("p");
  quickCopy.className = "idle-desc";
  quickCopy.textContent = "部署新的 Compose 应用，或清理节点上不再使用的镜像。";
  const canOperate = isFleetMode() ? readyAgents().length > 0 : Boolean(selectedAgentID && engineReady && agentOnline);
  const quickActions = document.createElement("div");
  quickActions.className = "idle-actions";
  if (canOperate) {
    const deploy = document.createElement("button");
    deploy.type = "button";
    deploy.className = "ui-btn ui-btn--secondary";
    deploy.textContent = "部署应用";
    deploy.addEventListener("click", () => { if (!busy) deployToggle?.click(); });
    const cleanup = document.createElement("button");
    cleanup.type = "button";
    cleanup.className = "ui-btn ui-btn--secondary";
    cleanup.textContent = "清理磁盘";
    cleanup.addEventListener("click", () => { if (!busy) diskCleanup?.click(); });
    quickActions.append(deploy, cleanup);
  } else {
    const note = document.createElement("p");
    note.className = "idle-desc";
    note.textContent = "当前节点尚不可操作：请选择节点，并确认 Docker 引擎已就绪、节点在线后再部署应用或清理磁盘。";
    quickActions.append(note);
  }
  quickPanel.append(quickTitle, quickCopy, quickActions);

  grid.append(nodePanel, quickPanel);
  detailIdle.append(head, attentionSection, grid);
};

const fleetGroup = (id, label, count) => {
  const group = document.createElement("div");
  group.className = "fleet-group";
  group.dataset.group = id;
  const name = document.createElement("span");
  name.textContent = label;
  const num = document.createElement("b");
  num.textContent = String(count);
  group.append(name, num);
  return group;
};

const renderRuntimeProbeBanner = (apps) => {
  if (!runtimeProbeBanner || !runtimeProbeCopy) return;
  const list = Array.isArray(apps) ? apps : [];
  const unavailable = list.filter(appRuntimeUnavailable);
  if (!unavailable.length) {
    runtimeProbeBanner.hidden = true;
    return;
  }
  runtimeProbeCopy.textContent = unavailable.length === 1
    ? `${unavailable[0].name || unavailable[0].id} 实时状态暂不可用（显示上次已知状态）。${unavailable[0].runtime_error || ""}`.trim()
    : `${unavailable.length} 个应用的实时状态暂不可用（显示上次已知状态），可重试探测。`;
  runtimeProbeBanner.hidden = false;
};

const renderFleetSummary = (apps) => {
  if (!fleetSummaryNode) return;
  if (!isFleetMode()) {
    fleetSummaryNode.hidden = true;
    fleetSummaryNode.replaceChildren();
    return;
  }
  const list = Array.isArray(apps) ? apps : [];
  const totalNodes = agentsCache.length;
  const onlineList = agentsCache.filter(isAgentOnline);
  const readyList = readyAgents();
  const issueNodes = agentsCache.filter((agent) => {
    if (!isAgentOnline(agent)) return true;
    const engine = cachedEngine(agent.id);
    return !engine || engine.ready !== true;
  });
  const runningCount = list.filter((app) => appBucket(app) === "running").length;
  const updateCount = list.filter((app) => appHasUpdate(app)).length;
  const attentionCount = attentionApps(list).length;
  const anomalyCount = list.filter((app) => app.status === "部分异常" || app.status === "异常" || app.status === "已停止").length;

  fleetSummaryNode.replaceChildren();
  const grid = document.createElement("div");
  grid.className = "ui-metric-grid fleet-metrics";
  const addMetric = (label, value, hint, tone) => {
    const card = document.createElement("div");
    card.className = "ui-metric";
    if (tone) card.dataset.tone = tone;
    const lbl = document.createElement("span");
    lbl.className = "ui-metric__label";
    lbl.textContent = label;
    const val = document.createElement("span");
    val.className = "ui-metric__value";
    val.textContent = value;
    const sub = document.createElement("span");
    sub.className = "ui-metric__hint";
    sub.textContent = hint;
    sub.title = hint;
    card.append(lbl, val, sub);
    grid.append(card);
  };
  addMetric(
    "在线节点",
    `${onlineList.length} / ${totalNodes}`,
    `${readyList.length} 台 Docker 已就绪`,
    onlineList.length === totalNodes && totalNodes > 0 ? "success" : onlineList.length > 0 ? "warning" : "danger",
  );
  addMetric("托管应用", String(list.length), `${runningCount} 运行中`, "primary");
  addMetric(
    "需关注应用",
    String(attentionCount),
    `${updateCount} 可更新 · ${anomalyCount} 异常/已停`,
    attentionCount > 0 ? "warning" : "success",
  );
  addMetric(
    "离线 / 异常节点",
    String(issueNodes.length),
    issueNodes.length ? issueNodes.map((a) => agentDisplayName(a)).join("、") : "全部节点状态正常",
    issueNodes.length > 0 ? "danger" : "success",
  );
  fleetSummaryNode.append(grid);

  if (issueNodes.length) {
    const alert = document.createElement("div");
    alert.className = "fleet-node-alert";
    alert.setAttribute("role", "status");
    alert.append(iconNode("alert"));
    const copy = document.createElement("p");
    const details = issueNodes.map((agent) => {
      if (!isAgentOnline(agent)) return `${agentDisplayName(agent)}（离线）`;
      const engine = cachedEngine(agent.id);
      return `${agentDisplayName(agent)}（${!engine || engine.state === "detection-failed" ? "检测失败" : "Docker 未就绪"}）`;
    }).join("、");
    copy.textContent = `以下节点不可写操作：${details}。在线就绪节点上的应用仍可正常管理。`;
    alert.append(copy);
    fleetSummaryNode.append(alert);
  }

  const chips = document.createElement("div");
  chips.className = "fleet-node-chips";
  chips.setAttribute("role", "group");
  chips.setAttribute("aria-label", "按节点筛选");
  const countsByNode = new Map();
  list.forEach((app) => {
    const id = app.agent_id || "";
    countsByNode.set(id, (countsByNode.get(id) || 0) + 1);
  });
  const appendChip = (id, text, count, { online = true, ready = true, showDot = false } = {}) => {
    const btn = document.createElement("button");
    btn.type = "button";
    btn.className = "fleet-node-chip";
    btn.dataset.nodeFilter = id;
    btn.dataset.online = String(online);
    btn.dataset.ready = String(ready);
    btn.setAttribute("aria-pressed", String(fleetNodeFilter === id));
    if (showDot) {
      const dot = document.createElement("span");
      dot.className = "fleet-node-chip__dot";
      dot.setAttribute("aria-hidden", "true");
      btn.append(dot);
    }
    const label = document.createElement("span");
    label.textContent = text;
    const num = document.createElement("span");
    num.className = "fleet-node-chip__count";
    num.textContent = String(count);
    btn.append(label, num);
    btn.addEventListener("click", () => {
      fleetNodeFilter = id;
      applyInventoryFilter();
    });
    chips.append(btn);
  };
  appendChip("all", "全部节点", list.length);
  agentsCache.forEach((agent) => {
    const online = isAgentOnline(agent);
    const engine = cachedEngine(agent.id);
    const ready = online && Boolean(engine && engine.ready === true);
    appendChip(agent.id, agentDisplayName(agent), countsByNode.get(agent.id) || 0, { online, ready, showDot: true });
  });
  fleetSummaryNode.append(chips);
  fleetSummaryNode.hidden = false;
};

const syncBatchUI = () => {
  const inList = view === "list" && Boolean(selectedAgentID);
  const hasApps = lastApps.length > 0;
  const hasOperable = isFleetMode() ? readyAgents().length > 0 : Boolean(selectedAgentID && engineReady && agentOnline);
  const updatableApps = lastApps.filter((app) => appHasUpdate(app));
  if (batchModeToggle) {
    batchModeToggle.hidden = !inList || !hasApps || !hasOperable;
    batchModeToggle.setAttribute("aria-pressed", String(batchMode));
  }
  if (batchUpdateToggle) {
    batchUpdateToggle.hidden = !inList || !updatableApps.length || !hasOperable;
  }
  if (batchMode && (!inList || !hasApps)) {
    batchMode = false;
    batchSelected.clear();
  }
  // Prune selections for apps no longer in lastApps.
  const validIDs = new Set(lastApps.map((app) => app.id));
  Array.from(batchSelected).forEach((id) => {
    if (!validIDs.has(id)) batchSelected.delete(id);
  });
  if (listPanel) listPanel.dataset.batchMode = String(batchMode);
  if (batchBar) batchBar.hidden = !batchMode || !inList;
  if (batchCount) batchCount.textContent = `已选 ${batchSelected.size} 项`;
  const disabled = busy || batchSelected.size === 0;
  [batchStart, batchRestart, batchStop].forEach((btn) => {
    if (btn) btn.disabled = disabled;
  });
  if (batchClear) batchClear.disabled = busy || batchSelected.size === 0;
  if (listNode) {
    listNode.querySelectorAll(".app-card").forEach((card) => {
      const id = card.dataset.id || "";
      const checked = batchMode && batchSelected.has(id);
      card.dataset.batchSelected = String(checked);
      const wrap = card.querySelector("[data-batch-check]");
      const box = card.querySelector("[data-batch-checkbox]");
      if (wrap) wrap.hidden = !batchMode;
      if (box) box.checked = checked;
    });
  }
  const tableBody = document.querySelector("#app-table-body");
  const selectAllBox = document.querySelector("#app-table-select-all");
  if (tableBody) {
    let visibleOperable = 0;
    let visibleChecked = 0;
    tableBody.querySelectorAll("tr[data-app-row]").forEach((tr) => {
      const id = tr.dataset.appRow || "";
      const cb = tr.querySelector('input[type="checkbox"][data-table-batch-checkbox]');
      const checked = batchSelected.has(id);
      if (cb) {
        cb.checked = checked;
        if (!tr.hidden && !cb.disabled) {
          visibleOperable += 1;
          if (checked) visibleChecked += 1;
        }
      }
      tr.dataset.batchSelected = String(batchMode && checked);
    });
    if (selectAllBox) {
      selectAllBox.disabled = busy || visibleOperable === 0;
      selectAllBox.checked = visibleOperable > 0 && visibleChecked === visibleOperable;
      selectAllBox.indeterminate = visibleChecked > 0 && visibleChecked < visibleOperable;
    }
  }
};

const toggleBatchApp = (appID, forceValue) => {
  if (!appID) return;
  const next = typeof forceValue === "boolean" ? forceValue : !batchSelected.has(appID);
  if (next) batchSelected.add(appID);
  else batchSelected.delete(appID);
  syncBatchUI();
};

const exitBatchMode = () => {
  batchMode = false;
  batchSelected.clear();
  syncBatchUI();
};

const renderBatchResult = ({ title, items = [], tone = "info", running = false } = {}) => {
  if (!batchResult) return;
  if (!title && !items.length) {
    batchResult.hidden = true;
    batchResult.replaceChildren();
    return;
  }
  batchResult.dataset.tone = tone;
  batchResult.replaceChildren();
  const head = document.createElement("div");
  head.className = "batch-result__head";
  const heading = document.createElement("p");
  heading.className = "batch-result__title";
  heading.textContent = title || "";
  head.append(heading);
  if (!running) {
    const closeBtn = document.createElement("button");
    closeBtn.type = "button";
    closeBtn.className = "ui-btn ui-btn--ghost ui-btn--sm";
    closeBtn.textContent = "关闭结果";
    closeBtn.addEventListener("click", () => renderBatchResult());
    head.append(closeBtn);
  }
  batchResult.append(head);
  if (items.length) {
    const list = document.createElement("ul");
    list.className = "batch-result__list";
    items.forEach((entry) => {
      const li = document.createElement("li");
      li.className = "batch-result__item";
      const name = document.createElement("strong");
      name.textContent = entry.name || entry.id;
      const badge = document.createElement("span");
      badge.className = "service-runtime-badge ui-badge";
      badge.dataset.tone = entry.status === "succeeded" ? "success" : entry.status === "skipped" ? "warning" : entry.status === "running" ? "muted" : "danger";
      badge.textContent = entry.status === "succeeded" ? "成功" : entry.status === "skipped" ? "跳过" : entry.status === "running" ? "执行中…" : "失败";
      li.append(name, badge);
      if (isFleetMode() && entry.nodeName) {
        const nodeTag = document.createElement("span");
        nodeTag.className = "app-card-node";
        nodeTag.textContent = entry.nodeName;
        li.append(nodeTag);
      }
      if (entry.reason) {
        const reason = document.createElement("span");
        reason.className = "batch-result__reason";
        reason.textContent = entry.reason;
        li.append(reason);
      }
      list.append(li);
    });
    batchResult.append(list);
  }
  batchResult.hidden = false;
};

const runBatchLifecycle = async (action) => {
  if (busy || !batchSelected.size) return;
  const labels = { start: "启动", stop: "停止", restart: "重启" };
  const label = labels[action] || action;
  const picked = lastApps.filter((app) => batchSelected.has(app.id));
  if (!picked.length) return;
  const operable = picked.filter((app) => isAppNodeReady(app));
  const skipped = picked.filter((app) => !isAppNodeReady(app));
  if (!operable.length) {
    showStatus("所选应用所属节点均离线或未就绪，无法执行批量操作。", true);
    return;
  }
  const names = operable.slice(0, 8).map((app) => app.name || app.id).join("、") + (operable.length > 8 ? ` 等 ${operable.length} 个` : "");
  const danger = action === "stop";
  const detailHint = action === "stop"
    ? "停止后所选应用将暂停提供服务。"
    : action === "restart"
      ? "重启期间应用可能短暂不可用。"
      : "将启动所选应用的所有服务。";
  const skipLine = skipped.length ? `\n另外 ${skipped.length} 个应用所属节点不可用，将自动跳过。` : "";
  const ok = await askConfirm({
    title: `确认批量${label}`,
    body: `将对 ${operable.length} 个应用执行${label}：${names}\n${detailHint}${skipLine}\n单个应用失败不会中断其余应用，取消不会更改应用。`,
    confirm: `批量${label}`,
    cancel: "取消",
    danger,
  });
  if (!ok) {
    showStatus("已取消批量操作。", false, "cancelled");
    return;
  }
  try {
    const batchPayload = await sendPluginJSON("api/apps/batch", {
      action,
      app_ids: operable.map((app) => app.id),
    });
    if (batchPayload.task) {
      exitBatchMode();
      trackAsyncTask(batchPayload.task, {
        onComplete: async (done) => {
          pendingForceRefresh = true;
          await renderWorkspace().catch(() => {});
          if (done.status === "succeeded") {
            showStatus(done.summary || `批量${label}完成。`, false);
          } else {
            showStatus(done.error || done.summary || `批量${label}未全部成功。`, true, "partial");
          }
        },
      });
      showStatus("任务已提交至后台执行，可继续操作控制台。", false);
      return;
    }
  } catch (batchErr) {
    if (batchErr?.status && batchErr.status !== 404 && batchErr.status !== 405) {
      showStatus(batchErr.message || `批量${label}提交失败`, true);
      return;
    }
  }
  setBusy(true, `正在批量${label} ${operable.length} 个应用…`);
  const results = skipped.map((app) => ({
    id: app.id,
    name: app.name || app.id,
    nodeName: agentDisplayName(agentByID(app.agent_id)) || app.agent_id || "",
    status: "skipped",
    reason: "所属节点离线或未就绪",
  }));
  try {
    for (let index = 0; index < operable.length; index += 1) {
      const app = operable[index];
      const nodeName = agentDisplayName(agentByID(app.agent_id)) || app.agent_id || "";
      renderBatchResult({
        title: `正在批量${label}（${index + 1}/${operable.length}）：${app.name || app.id}…`,
        items: [...results, { id: app.id, name: app.name || app.id, nodeName, status: "running", reason: "" }],
        tone: "info",
        running: true,
      });
      try {
        await sendPluginJSON(`api/apps/${encodeURIComponent(app.id)}/${action}`, {});
        results.push({ id: app.id, name: app.name || app.id, nodeName, status: "succeeded", reason: "" });
      } catch (error) {
        results.push({ id: app.id, name: app.name || app.id, nodeName, status: "failed", reason: error.message || "执行失败" });
      }
    }
    const succeededCount = results.filter((r) => r.status === "succeeded").length;
    const failedCount = results.filter((r) => r.status === "failed").length;
    const skippedCount = results.filter((r) => r.status === "skipped").length;
    const summaryText = `批量${label}完成：成功 ${succeededCount}，失败 ${failedCount}${skippedCount ? `，跳过 ${skippedCount}` : ""}`;
    const tone = failedCount > 0 ? (succeededCount > 0 ? "warning" : "danger") : "success";
    exitBatchMode();
    try {
      pendingForceRefresh = true;
      await renderWorkspace();
    } catch (_refreshError) {
      // Keep per-app batch results visible even if workspace refresh fails.
    }
    renderBatchResult({ title: summaryText, items: results, tone });
    showStatus(summaryText, failedCount > 0, failedCount > 0 ? (succeededCount > 0 ? "partial" : "failed") : "succeeded");
  } finally {
    setBusy(false);
  }
};

const appHasStaticRisk = (app) => {
  if (!app) return false;
  if (requiresRiskConfirm(app.preview) || requiresRiskConfirm(app.risk_preview)) return true;
  if (Array.isArray(app.mounts) && app.mounts.some((m) => m && m.kind === "host")) return true;
  if (app.compose && /^\s*(privileged:\s*true|cap_add:)/m.test(String(app.compose))) return true;
  return false;
};

const classifyBatchUpdateApp = (app) => {
  const nodeName = agentDisplayName(agentByID(app.agent_id)) || app.agent_id || "";
  if (!isAppNodeOnline(app)) return { kind: "skipped", app, nodeName, reason: "所属节点离线" };
  if (!isAppNodeReady(app)) return { kind: "skipped", app, nodeName, reason: "所属节点 Docker 未就绪" };
  if (app.status === "发布中") return { kind: "skipped", app, nodeName, reason: "正在发布中" };
  if (!(Array.isArray(app.actions) && app.actions.some((a) => a.id === "update"))) {
    return { kind: "skipped", app, nodeName, reason: "当前状态不支持更新" };
  }
  if (appHasStaticRisk(app)) {
    return { kind: "skipped", app, nodeName, reason: "包含高风险配置（如宿主机挂载或特权），需人工确认" };
  }
  const services = serviceImages(app).filter((svc) => svc.update);
  if (!services.length) {
    return { kind: "skipped", app, nodeName, reason: "候选版本未就绪，请进入详情核对" };
  }
  const targets = [];
  const majorServices = [];
  for (const svc of services) {
    const candidates = Array.isArray(svc.candidates) ? svc.candidates : [];
    const defaultTag = String(svc.default_tag || (candidates[0] && candidates[0].tag) || "").trim();
    const chosen = candidates.find((c) => c.tag === defaultTag) || candidates[0] || null;
    if (!chosen || !chosen.tag) {
      return { kind: "skipped", app, nodeName, reason: `服务 ${svc.name} 缺少明确目标版本` };
    }
    if (chosen.major === true) {
      majorServices.push(`${svc.name} → ${chosen.tag}`);
      continue;
    }
    targets.push({ name: svc.name, tag: chosen.tag, from: svc.tag || svc.image || "" });
  }
  if (majorServices.length) {
    return { kind: "skipped", app, nodeName, reason: `跨主版本升级（${majorServices.join("、")}），需人工单独处理` };
  }
  if (!targets.length) {
    return { kind: "skipped", app, nodeName, reason: "没有可自动更新的安全候选" };
  }
  return { kind: "safe", app, nodeName, services: targets };
};

const pollAsyncAppUpdate = async (app, services, extra = {}) => {
  const path = `api/apps/${encodeURIComponent(app.id)}/update`;
  let payload = await sendPluginJSON(`${path}?async=1`, { services, ...extra });
  if (payload.update_job) {
    const statusPath = `${path}?job=${encodeURIComponent(payload.update_job)}`;
    const deadline = Date.now() + 210_000;
    while (payload.update_job && Date.now() < deadline) {
      await new Promise((resolve) => setTimeout(resolve, 1500));
      try {
        payload = await sendPluginJSON(statusPath, {});
      } catch (error) {
        if (!(error instanceof TypeError) && (error.hasMessage || ![502, 503, 504].includes(error.status))) throw error;
      }
    }
    if (payload.update_job) throw new Error("暂未收到镜像更新结果，请刷新详情核对");
  }
  return payload;
};

let batchUpdatePlan = { safe: [], skipped: [] };
let batchUpdateOpening = false;

const formatPreviewRiskReason = (preview) => {
  const labels = { privileged: "特权模式", "host-mount": "宿主机挂载", capability: "额外内核能力" };
  const kinds = Array.from(new Set(
    (Array.isArray(preview?.items) ? preview.items : [])
      .map((item) => labels[item?.kind] || item?.kind)
      .filter(Boolean),
  ));
  return kinds.length
    ? `包含高风险配置（${kinds.join("、")}），需人工确认`
    : "包含高风险配置，需人工确认";
};

const probeBatchUpdateRisks = async (candidates) => {
  const safe = [];
  const risky = [];
  if (!candidates.length) return { safe, risky };
  const outcomes = new Array(candidates.length);
  let cursor = 0;
  const workerCount = Math.min(4, candidates.length);
  const workers = Array.from({ length: workerCount }, async () => {
    while (cursor < candidates.length) {
      const idx = cursor;
      cursor += 1;
      const item = candidates[idx];
      try {
        const resp = await sendPluginJSON("api/apps/preview", { id: item.app.id });
        if (requiresRiskConfirm(resp.preview)) {
          outcomes[idx] = {
            kind: "skipped",
            app: item.app,
            nodeName: item.nodeName,
            reason: formatPreviewRiskReason(resp.preview),
          };
          continue;
        }
      } catch (_error) {
        // Fallback: server-side HTTP 409 risk check still protects execution in runBatchUpdate.
      }
      outcomes[idx] = item;
    }
  });
  await Promise.all(workers);
  outcomes.forEach((entry) => {
    if (!entry) return;
    if (entry.kind === "safe") safe.push(entry);
    else risky.push(entry);
  });
  return { safe, risky };
};

const syncBatchUpdateConfirm = () => {
  if (!batchUpdateConfirm) return;
  const checkedCount = batchUpdateSafeList
    ? batchUpdateSafeList.querySelectorAll('input[data-batch-update-app]:checked').length
    : 0;
  batchUpdateConfirm.disabled = batchUpdateRunning || checkedCount === 0;
  batchUpdateConfirm.textContent = `开始批量更新 (${checkedCount})`;
};

const openBatchUpdateDialog = async () => {
  if (busy || batchUpdateOpening || !batchUpdateDialog || batchUpdateDialog.open) return;
  batchUpdateOpening = true;
  let safe = [];
  let skipped = [];
  try {
    const updatable = lastApps.filter((app) => appHasUpdate(app));
    const localSafe = [];
    updatable.forEach((app) => {
      const item = classifyBatchUpdateApp(app);
      if (item.kind === "safe") localSafe.push(item);
      else skipped.push(item);
    });
    const needRepos = !Array.isArray(backupCenterState.repositories) || backupCenterState.repositories.length === 0;
    const reposHydratePromise = needRepos
      ? panelJSON("api/backup/repositories").then((repoPayload) => {
        if (repoPayload?.backup_center) {
          backupCenterState = repoPayload.backup_center;
        } else if (Array.isArray(repoPayload?.repositories)) {
          backupCenterState = { ...backupCenterState, repositories: repoPayload.repositories };
        }
      }).catch(() => {})
      : Promise.resolve();
    if (localSafe.length) {
      showStatus("正在预检批量更新候选风险…", false, "running");
      const [probed] = await Promise.all([probeBatchUpdateRisks(localSafe), reposHydratePromise]);
      safe = probed.safe;
      skipped = [...probed.risky, ...skipped];
      showStatus("", false);
    } else {
      await reposHydratePromise;
    }
  } finally {
    batchUpdateOpening = false;
  }
  if (busy || batchUpdateDialog.open) return;
  batchUpdatePlan = { safe, skipped };
  batchUpdateRunning = false;

  if (batchUpdateSafeCount) batchUpdateSafeCount.textContent = String(safe.length);
  if (batchUpdateSafeList) {
    batchUpdateSafeList.replaceChildren();
    if (!safe.length) {
      const empty = document.createElement("p");
      empty.className = "files-dialog-copy";
      empty.textContent = "当前没有可自动执行的安全候选；请查看下方需人工处理的跳过项。";
      batchUpdateSafeList.append(empty);
    } else {
      safe.forEach((item) => {
        const row = document.createElement("div");
        row.className = "batch-update-row";
        row.dataset.appId = item.app.id;
        const pick = document.createElement("label");
        pick.className = "batch-update-row__pick";
        const box = document.createElement("input");
        box.type = "checkbox";
        box.checked = true;
        box.name = `batch-update-${item.app.id}`;
        box.dataset.batchUpdateApp = item.app.id;
        box.addEventListener("change", syncBatchUpdateConfirm);
        const copy = document.createElement("div");
        copy.className = "batch-update-row__copy";
        const title = document.createElement("div");
        title.className = "batch-update-row__title";
        const strong = document.createElement("strong");
        strong.textContent = item.app.name || item.app.id;
        title.append(strong);
        if (isFleetMode() && item.nodeName) {
          const badge = document.createElement("span");
          badge.className = "app-card-node";
          badge.textContent = item.nodeName;
          title.append(badge);
        }
        const meta = document.createElement("span");
        meta.className = "batch-update-row__meta";
        meta.textContent = item.services.map((s) => `${s.name}: ${s.from ? `${s.from} → ` : ""}${s.tag}`).join(" · ");
        copy.append(title, meta);
        pick.append(box, copy);
        const status = document.createElement("span");
        status.className = "batch-update-row__status service-runtime-badge ui-badge";
        status.dataset.tone = "muted";
        status.textContent = "待更新";
        row.append(pick, status);
        batchUpdateSafeList.append(row);
      });
    }
  }
  if (batchUpdateSkippedSection && batchUpdateSkippedCount && batchUpdateSkippedList) {
    batchUpdateSkippedCount.textContent = String(skipped.length);
    batchUpdateSkippedSection.hidden = skipped.length === 0;
    batchUpdateSkippedList.replaceChildren();
    skipped.forEach((item) => {
      const row = document.createElement("div");
      row.className = "batch-update-row";
      row.dataset.skipped = "true";
      const copy = document.createElement("div");
      copy.className = "batch-update-row__copy";
      const title = document.createElement("div");
      title.className = "batch-update-row__title";
      const strong = document.createElement("strong");
      strong.textContent = item.app.name || item.app.id;
      title.append(strong);
      if (isFleetMode() && item.nodeName) {
        const badge = document.createElement("span");
        badge.className = "app-card-node";
        badge.textContent = item.nodeName;
        title.append(badge);
      }
      const meta = document.createElement("span");
      meta.className = "batch-update-row__meta";
      meta.textContent = item.reason;
      copy.append(title, meta);
      const status = document.createElement("span");
      status.className = "batch-update-row__status service-runtime-badge ui-badge";
      status.dataset.tone = "warning";
      status.textContent = "跳过";
      row.append(copy, status);
      batchUpdateSkippedList.append(row);
    });
  }
  if (batchUpdateProgress) {
    batchUpdateProgress.hidden = true;
    batchUpdateProgress.textContent = "";
  }
  if (batchUpdateCancel) {
    batchUpdateCancel.textContent = safe.length ? "取消" : "关闭";
    batchUpdateCancel.disabled = false;
  }
  if (batchUpdateConfirm) {
    batchUpdateConfirm.hidden = safe.length === 0;
  }
  const buBackupBox = document.querySelector("#batch-update-backup-box");
  const buBackupBefore = document.querySelector("#batch-update-backup-before");
  const buBackupRepo = document.querySelector("#batch-update-backup-repo");
  const repos = Array.isArray(backupCenterState.repositories) ? backupCenterState.repositories : [];
  if (buBackupBox) {
    buBackupBox.hidden = safe.length === 0 || repos.length === 0;
    if (buBackupBefore) buBackupBefore.checked = false;
    if (buBackupRepo) {
      buBackupRepo.replaceChildren();
      repos.forEach((r) => {
        const opt = document.createElement("option");
        opt.value = r.id;
        opt.textContent = `${r.name || r.id} (${r.bucket})`;
        buBackupRepo.append(opt);
      });
      if (backupCenterState.default_repository_id && repos.some((r) => r.id === backupCenterState.default_repository_id)) {
        buBackupRepo.value = backupCenterState.default_repository_id;
      }
      buBackupRepo.hidden = true;
    }
  }
  syncBatchUpdateConfirm();
  openDialog(batchUpdateDialog, safe.length ? batchUpdateCancel : batchUpdateClose);
};

const runBatchUpdate = async () => {
  if (batchUpdateRunning || !batchUpdateDialog?.open) return;
  const checkedIDs = new Set(
    Array.from(batchUpdateSafeList?.querySelectorAll('input[data-batch-update-app]:checked') || [])
      .map((input) => input.dataset.batchUpdateApp),
  );
  const selected = batchUpdatePlan.safe.filter((item) => checkedIDs.has(item.app.id));
  if (!selected.length) {
    if (batchUpdateProgress) {
      batchUpdateProgress.hidden = false;
      batchUpdateProgress.textContent = "请至少勾选一个安全候选应用。";
    }
    return;
  }
  batchUpdateRunning = true;
  setBusy(true, `正在批量更新 ${selected.length} 个应用…`);
  batchUpdateSafeList?.querySelectorAll("input").forEach((input) => { input.disabled = true; });
  if (batchUpdateConfirm) batchUpdateConfirm.disabled = true;
  if (batchUpdateCancel) batchUpdateCancel.disabled = true;
  if (batchUpdateClose) batchUpdateClose.disabled = true;

  const summaryItems = batchUpdatePlan.skipped.map((item) => ({
    id: item.app.id,
    name: item.app.name || item.app.id,
    nodeName: item.nodeName,
    status: "skipped",
    reason: item.reason,
  }));

  try {
    for (let index = 0; index < selected.length; index += 1) {
      const item = selected[index];
      const row = batchUpdateSafeList?.querySelector(`.batch-update-row[data-app-id="${CSS.escape(item.app.id)}"]`);
      const badge = row?.querySelector(".batch-update-row__status");
      if (badge) {
        badge.dataset.tone = "muted";
        badge.textContent = "更新中…";
      }
      if (batchUpdateProgress) {
        batchUpdateProgress.hidden = false;
        batchUpdateProgress.textContent = `进度 ${index + 1}/${selected.length}：正在更新 ${item.app.name || item.app.id}…`;
      }
      try {
        const buBackupBefore = document.querySelector("#batch-update-backup-before");
        const buBackupRepo = document.querySelector("#batch-update-backup-repo");
        const extra = (buBackupBefore && buBackupBefore.checked)
          ? { backup_before_update: true, ...(buBackupRepo?.value ? { backup_repository_id: buBackupRepo.value } : {}) }
          : {};
        await pollAsyncAppUpdate(item.app, item.services.map((s) => ({ name: s.name, tag: s.tag })), extra);
        if (badge) {
          badge.dataset.tone = "success";
          badge.textContent = "已更新";
        }
        summaryItems.push({ id: item.app.id, name: item.app.name || item.app.id, nodeName: item.nodeName, status: "succeeded", reason: "" });
      } catch (error) {
        if (requiresRiskConfirm(error.preview)) {
          const reason = "需要高风险配置确认，已跳过（请到应用详情手动更新）";
          if (badge) {
            badge.dataset.tone = "warning";
            badge.textContent = "跳过（高风险）";
          }
          summaryItems.push({ id: item.app.id, name: item.app.name || item.app.id, nodeName: item.nodeName, status: "skipped", reason });
        } else {
          const reason = error.message || "更新失败";
          if (badge) {
            badge.dataset.tone = "danger";
            badge.textContent = "失败";
            badge.title = reason;
          }
          summaryItems.push({ id: item.app.id, name: item.app.name || item.app.id, nodeName: item.nodeName, status: "failed", reason });
        }
      }
    }
    const succeededCount = summaryItems.filter((r) => r.status === "succeeded").length;
    const skippedCount = summaryItems.filter((r) => r.status === "skipped").length;
    const failedCount = summaryItems.filter((r) => r.status === "failed").length;
    const summaryText = `批量更新完成：成功 ${succeededCount}，跳过 ${skippedCount}，失败 ${failedCount}`;
    if (batchUpdateProgress) {
      batchUpdateProgress.hidden = false;
      batchUpdateProgress.textContent = summaryText;
    }
    try {
      pendingForceRefresh = true;
      await renderWorkspace();
    } catch (_refreshError) {
      // Keep result summary visible even if refresh fails.
    }
    renderBatchResult({
      title: summaryText,
      items: summaryItems,
      tone: failedCount > 0 ? "danger" : skippedCount > 0 ? "warning" : "success",
    });
    showStatus(summaryText, failedCount > 0, failedCount > 0 ? (succeededCount > 0 ? "partial" : "failed") : "succeeded");
  } finally {
    batchUpdateRunning = false;
    setBusy(false);
    if (batchUpdateConfirm) batchUpdateConfirm.hidden = true;
    if (batchUpdateCancel) {
      batchUpdateCancel.textContent = "关闭";
      batchUpdateCancel.disabled = false;
    }
    if (batchUpdateClose) batchUpdateClose.disabled = false;
  }
};

if (batchModeToggle) {
  batchModeToggle.addEventListener("click", () => {
    if (busy) return;
    batchMode = !batchMode;
    if (!batchMode) batchSelected.clear();
    syncBatchUI();
  });
}
if (batchExit) batchExit.addEventListener("click", exitBatchMode);
if (batchClear) {
  batchClear.addEventListener("click", () => {
    batchSelected.clear();
    syncBatchUI();
  });
}
if (batchSelectAll) {
  batchSelectAll.addEventListener("click", () => {
    if (!listNode) return;
    listNode.querySelectorAll(".app-card").forEach((card) => {
      if (card.hidden || card.dataset.nodeOffline === "true") return;
      if (card.dataset.id) batchSelected.add(card.dataset.id);
    });
    syncBatchUI();
  });
}
if (batchStart) batchStart.addEventListener("click", () => runBatchLifecycle("start"));
if (batchRestart) batchRestart.addEventListener("click", () => runBatchLifecycle("restart"));
if (batchStop) batchStop.addEventListener("click", () => runBatchLifecycle("stop"));
if (batchUpdateToggle) batchUpdateToggle.addEventListener("click", () => openBatchUpdateDialog());
if (batchUpdateClose) {
  batchUpdateClose.addEventListener("click", () => {
    if (!batchUpdateRunning && batchUpdateDialog?.open) batchUpdateDialog.close("cancel");
  });
}
if (batchUpdateCancel) {
  batchUpdateCancel.addEventListener("click", () => {
    if (!batchUpdateRunning && batchUpdateDialog?.open) batchUpdateDialog.close("cancel");
  });
}
if (batchUpdateDialog) {
  batchUpdateDialog.addEventListener("cancel", (event) => {
    if (batchUpdateRunning) event.preventDefault();
  });
}
if (batchUpdateForm) {
  batchUpdateForm.addEventListener("submit", (event) => {
    event.preventDefault();
    runBatchUpdate();
  });
}
if (runtimeProbeRetry) {
  runtimeProbeRetry.addEventListener("click", () => {
    if (!busy) refreshWorkspace({ forceRefresh: true });
  });
}

const renderApps = (apps) => {
  const sorted = typeof sortAppsByPreference === "function"
    ? sortAppsByPreference(Array.isArray(apps) ? apps : [])
    : sortFleet(Array.isArray(apps) ? apps : []);
  const list = sorted;
  lastApps = list;
  const attention = list.filter((app) => fleetRank(app) < 3);
  const running = list.filter((app) => fleetRank(app) === 3);
  const nodes = [];
  if (attention.length && running.length) nodes.push(fleetGroup("attention", "需要关注", attention.length));
  nodes.push(...attention.map(renderApp));
  if (attention.length && running.length) nodes.push(fleetGroup("running", "运行中", running.length));
  nodes.push(...running.map(renderApp));
  listNode.replaceChildren(...nodes);
  if (typeof syncAppGroupFilterOptions === "function") syncAppGroupFilterOptions(list);
  if (typeof renderAppsTable === "function") renderAppsTable(list);
  scheduleImageRefresh(list);
  countNode.hidden = list.length === 0;
  countNode.textContent = `${list.length} 个`;
  markSelectedApp(view === "detail" ? selectedAppID : listSelectionID);
  renderFleetSummary(list);
  if (typeof renderNodeHealthStrip === "function") renderNodeHealthStrip(list);
  renderRuntimeProbeBanner(list);
  renderInventoryChips(list);
  renderFleetFocus(list);
  renderIdleOverview(list);
  applyInventoryFilter();
  syncListPanel();
  if (typeof hydrateAppStats === "function" && list.length > 0) void hydrateAppStats();
  if (typeof updateWorkspaceFreshness === "function" && list.length > 0) updateWorkspaceFreshness();
};

const renderFleetFocus = () => {
  const node = document.querySelector("#fleet-focus");
  if (!node) return;
  node.hidden = true;
  node.textContent = "";
};

// A one-line read on the node: how many apps run, how many can be updated.
const renderInventoryChips = (apps) => {
  if (!inventoryChipsNode) return;
  const list = Array.isArray(apps) ? apps : [];
  if (!list.length) {
    inventoryChipsNode.hidden = true;
    inventoryChipsNode.replaceChildren();
    return;
  }
  const running = list.filter((app) => appBucket(app) === "running").length;
  const updates = list.filter((app) => appHasUpdate(app)).length;
  const stopped = list.filter((app) => appBucket(app) === "stopped").length;
  const groups = [
    ["total", "all", "全部", list.length],
    ["running", "running", "运行中", running],
    ["updates", "updates", "可更新", updates],
    ["stopped", "stopped", "已停止", stopped],
  ];
  const activeFilter = document.querySelector("#app-filter")?.value || "all";
  inventoryChipsNode.replaceChildren(...groups.map(([tone, filter, label, value]) => {
    const chip = document.createElement("button");
    chip.type = "button";
    chip.className = "inventory-chip";
    chip.dataset.tone = tone;
    chip.dataset.filter = filter;
    chip.dataset.hot = (filter === "updates" || filter === "stopped") && value > 0 ? "true" : "false";
    chip.setAttribute("aria-pressed", String(filter === activeFilter));
    chip.setAttribute("aria-label", `${label}：${value} 个应用`);
    const count = document.createElement("b");
    count.textContent = String(value);
    const copy = document.createElement("span");
    copy.className = "inventory-chip__label";
    copy.textContent = label;
    chip.append(count, copy);
    chip.addEventListener("click", () => {
      const select = document.querySelector("#app-filter");
      if (!select) return;
      select.value = filter;
      applyInventoryFilter();
    });
    return chip;
  }));
  inventoryChipsNode.hidden = false;
};

const renderEngineBadge = (engine) => {
  if (!engineStatus) return;
  if (!selectedAgentID) {
    engineStatus.hidden = true;
    return;
  }
  if (isFleetMode()) {
    const readyCount = readyAgents().length;
    const total = agentsCache.length;
    engineReady = readyCount > 0;
    agentOnline = agentsCache.some(isAgentOnline);
    engineStatus.dataset.fleet = "true";
    engineStatus.hidden = total === 0 || readyCount === total;
    engineStatus.dataset.ready = readyCount > 0 ? "true" : "false";
    engineStatus.textContent = readyCount > 0 ? `${readyCount}/${total} 台节点就绪` : "暂无可用节点";
    return;
  }
  delete engineStatus.dataset.fleet;
  engineStatus.hidden = false;
  if (!agentOnline) {
    engineReady = false;
    engineStatus.dataset.ready = "false";
    engineStatus.textContent = "节点离线";
    return;
  }
  if (!engine) {
    engineReady = false;
    engineStatus.dataset.ready = "false";
    engineStatus.textContent = "无法检测 Docker 状态";
    return;
  }
  engineReady = engine.ready === true;
  if (engine.state === "detection-failed") {
    engineStatus.dataset.ready = "false";
    engineStatus.textContent = "无法检测 Docker 状态";
    return;
  }
  engineStatus.dataset.ready = engineReady ? "true" : "false";
  if (executionFaceUnavailable(engine)) {
    engineStatus.textContent = "暂时无法执行";
    return;
  }
  if (engineReady) {
    engineStatus.textContent = engine.version ? `Docker 引擎 ${engine.version} 已就绪` : "Docker 引擎已就绪";
    engineStatus.hidden = true;
    return;
  }
  engineStatus.textContent = "尚未安装 Docker";
};

// R10: a failed read keeps the rows that were already on screen and says so.
// A different node never reuses them, so the old node cannot look new.
const workspaceStaleNode = document.querySelector("#app-stale");
const workspaceStaleCopy = document.querySelector("#app-stale-copy");
const workspaceStaleRetry = document.querySelector("#app-stale-retry");

const clearWorkspaceStale = () => {
  if (workspaceStaleNode) workspaceStaleNode.hidden = true;
  delete listNode.dataset.stale;
};

const showWorkspaceStale = (message) => {
  if (!workspaceStaleNode || !workspaceStaleCopy) return;
  workspaceStaleCopy.textContent = message;
  workspaceStaleNode.hidden = false;
  listNode.dataset.stale = "true";
};

const retainWorkspaceAfterFailure = (error, previous) => {
  const retained = Array.isArray(previous) ? previous : [];
  if (!selectedAgentID || (!isFleetMode() && (!agentOnline || !engineReady)) || !retained.length) return false;
  if (primarySection === "apps") workspaceNode.hidden = false;
  renderApps(retained);
  if (primarySection === "apps") showWorkspaceStale(`刷新失败，显示上次读取的 ${retained.length} 个应用。${error?.message || ""}`);
  return true;
};

const mergeRuntimePatchIntoApp = (app, patch) => {
  if (!app || !patch) return app;
  const byService = new Map(
    (Array.isArray(patch.service_images) ? patch.service_images : [])
      .filter((item) => item && item.name)
      .map((item) => [item.name, item]),
  );
  const nextServices = Array.isArray(app.service_images)
    ? app.service_images.map((svc) => {
      const update = svc && svc.name ? byService.get(svc.name) : null;
      if (!update) return svc;
      return {
        ...svc,
        runtime_state: update.runtime_state || "",
        health: update.health || "",
        runtime_text: update.runtime_text || "",
        exit_code: update.exit_code || 0,
      };
    })
    : app.service_images;
  return {
    ...app,
    status: patch.status || app.status,
    runtime_probe: patch.runtime_probe || "",
    runtime_summary: patch.runtime_summary || "",
    runtime_error: patch.runtime_error || "",
    runtime_checking: Boolean(patch.runtime_checking),
    actions: Array.isArray(patch.actions) && patch.actions.length ? patch.actions : app.actions,
    service_images: nextServices,
  };
};

const hydrateAppsRuntime = async ({ seq, snapshot, apps, forceRefresh = false, retryAttempt = 0 }) => {
  const list = Array.isArray(apps) ? apps : [];
  if (!forceRefresh && !list.some((app) => app && app.runtime_checking)) return;
  const agentKey = snapshot.agent || ALL_NODES_ID;
  const basePath = agentKey === ALL_NODES_ID
    ? "api/apps/runtime-status"
    : `api/apps/runtime-status?agent_id=${encodeURIComponent(agentKey)}`;
  const path = forceRefresh
    ? `${basePath}${basePath.includes("?") ? "&" : "?"}refresh=1`
    : basePath;
  let entry = runtimeStatusInFlight.get(path);
  if (entry && entry.controller.signal.aborted) {
    runtimeStatusInFlight.delete(path);
    entry = null;
  }
  if (!entry) {
    if (runtimeStatusAbortController) {
      if (runtimeStatusInFlightPath) {
        runtimeStatusInFlight.delete(runtimeStatusInFlightPath);
      }
      runtimeStatusAbortController.abort();
      runtimeStatusAbortController = null;
      runtimeStatusInFlightPath = "";
    }
    const controller = new AbortController();
    const nextEntry = { controller, promise: null };
    nextEntry.promise = panelJSON(path, { signal: controller.signal })
      .finally(() => {
        if (runtimeStatusInFlight.get(path) === nextEntry) runtimeStatusInFlight.delete(path);
        if (runtimeStatusAbortController === controller) {
          runtimeStatusAbortController = null;
          runtimeStatusInFlightPath = "";
        }
      });
    runtimeStatusAbortController = controller;
    runtimeStatusInFlightPath = path;
    runtimeStatusInFlight.set(path, nextEntry);
    entry = nextEntry;
  }
  try {
    const payload = await entry.promise;
    if (seq !== workspaceSeq || !contextCurrent(snapshot)) return;
    const updates = Array.isArray(payload && payload.runtime) ? payload.runtime : [];
    if (!updates.length) return;
    const byID = new Map(updates.map((item) => [item.id, item]));
    const merged = lastApps.map((app) => (byID.has(app.id) ? mergeRuntimePatchIntoApp(app, byID.get(app.id)) : app));
    renderApps(merged);
    // Calm background self-heal when ultra-high latency / packet loss caused a
    // transient unavailable probe on an online node.
    const hasTransientUnavailable = updates.some((item) => item && item.runtime_probe === "unavailable" && !String(item.runtime_error || "").includes("离线"));
    if (hasTransientUnavailable && retryAttempt < 2 && document.visibilityState !== "hidden") {
      if (runtimeRetryTimer) clearTimeout(runtimeRetryTimer);
      const delay = retryAttempt === 0 ? 4000 : 8000;
      runtimeRetryTimer = setTimeout(() => {
        runtimeRetryTimer = null;
        if (seq !== workspaceSeq || !contextCurrent(snapshot) || busy) return;
        void hydrateAppsRuntime({ seq, snapshot, apps: lastApps, forceRefresh: true, retryAttempt: retryAttempt + 1 });
      }, delay);
    }
  } catch (error) {
    if (isAbortError(error) || seq !== workspaceSeq || !contextCurrent(snapshot)) return;
  }
};

const renderFleetWorkspace = async ({ seq, snapshot, navigation, keepDetailID, keepDetailApp, keepSection, composeRevision, forceRefresh, signal }) => {
  if (primarySection === "apps") {
    showContext("");
    workspaceNode.hidden = false;
  } else {
    workspaceNode.hidden = true;
  }
  const onlineIDs = agentsCache.filter(isAgentOnline).map((agent) => agent.id);
  if (forceRefresh) {
    onlineIDs.forEach((id) => engineCache.delete(id));
  }
  let payload;
  try {
    const [appsPayload] = await Promise.all([
      panelJSON(forceRefresh ? "api/apps?refresh=1" : "api/apps", signal ? { signal } : {}),
      probeEngines(onlineIDs),
    ]);
    payload = appsPayload;
  } catch (error) {
    if (isAbortError(error) || seq !== workspaceSeq || !navigationCurrent(navigation)) return;
    throw error;
  }
  if (seq !== workspaceSeq || !contextCurrent(snapshot)) return;
  agentOnline = agentsCache.some(isAgentOnline);
  engineReady = readyAgents().length > 0;
  agentPicker.refresh();
  renderEngineBadge(null);
  const deployedSet = new Set(agentsCache.map((agent) => agent.id));
  const fleetApps = (Array.isArray(payload.apps) ? payload.apps : []).filter((app) => !deployedSet.size || !app.agent_id || deployedSet.has(app.agent_id));
  renderApps(fleetApps);
  if (typeof syncAutomationViewApps === "function") syncAutomationViewApps();
  if (!forceRefresh) {
    void hydrateAppsRuntime({ seq, snapshot, apps: fleetApps });
  }
  if (primarySection !== "apps") {
    workspaceNode.hidden = true;
    return !payload.error;
  }
  if (!navigationCurrent(navigation) || detailApp !== keepDetailApp) return;
  if (payload.error) showStatus(payload.error, true);
  if (keepDetailID) {
    const stillThere = fleetApps.some((app) => app.id === keepDetailID);
    if (!stillThere) {
      if (activeDrafts().some((item) => item.active && item.draft?.dirty)) {
        showStatus("应用已不存在，当前编辑已保留。", true);
        return false;
      }
      showStatus("应用已不存在。", true);
      leaveDetail({ force: true });
      return;
    }
    pendingDetailForceRefresh = forceRefresh;
    const restored = await showDetail(keepDetailID, keepSection, composeRevision);
    return payload.error ? false : restored;
  }
  syncListPanel();
  return !payload.error;
};

const renderWorkspace = async () => {
  const forceRefresh = pendingForceRefresh;
  pendingForceRefresh = false;
  const inAppsStart = primarySection === "apps";
  if (inAppsStart) clearWorkspaceStale();
  const seq = ++workspaceSeq;
  const signal = resetWorkspaceControllers();
  const snapshot = contextSnapshot();
  const pendingRestore = restoreTarget;
  restoreTarget = null;
  const keepDetailID = inAppsStart ? (view === "detail" ? selectedAppID : (pendingRestore ? pendingRestore.app : "")) : "";
  const keepDetailApp = detailApp;
  const composeRevision = composeDraft.revision;
  const keepSection = view === "detail" ? detailSection : (pendingRestore ? pendingRestore.section : "overview");
  const agent = selectedAgent();
  agentOnline = isFleetMode() ? agentsCache.some(isAgentOnline) : isAgentOnline(agent);
  const preserveSameNode = Boolean(selectedAgentID && selectedAgentID === lastRenderedAgentID && lastApps.length > 0 && agentOnline);
  const cachedReady = !isFleetMode() && selectedAgentID ? cachedEngine(selectedAgentID) : null;
  if (!preserveSameNode || !cachedReady?.ready) {
    engineReady = false;
    lastEngine = null;
  }
  if (inAppsStart) {
    deniedNode.hidden = true;
    unavailableNode.hidden = true;
    if (backupCenterView) backupCenterView.hidden = true;
    if (view === "backup-center") view = "list";
    closeCreate();
    showStatus("", false);
  }
  const navigation = navigationSnapshot();
  if (!preserveSameNode || !inAppsStart) {
    workspaceNode.hidden = true;
    if (!preserveSameNode) {
      emptyNode.hidden = true;
      renderApps([]);
    }
  }
  if (!selectedAgentID) {
    lastRenderedAgentID = "";
    if (view === "detail") leaveDetail({ force: true });
    renderEngineBadge(null);
    if (typeof syncAutomationViewApps === "function") syncAutomationViewApps();
    if (primarySection === "apps") showContext(agentsCache.length ? "empty" : "undeployed");
    return;
  }
  if (isFleetMode()) {
    lastRenderedAgentID = selectedAgentID;
    return await renderFleetWorkspace({ seq, snapshot, navigation, keepDetailID, keepDetailApp, keepSection, composeRevision, forceRefresh, signal });
  }
  if (!agentOnline) {
    lastRenderedAgentID = "";
    workspaceNode.hidden = true;
    renderApps([]);
    if (typeof syncAutomationViewApps === "function") syncAutomationViewApps();
    if (view === "detail") leaveDetail({ force: true });
    renderEngineBadge(null);
    if (primarySection === "apps") showContext("offline");
    return;
  }
  if (primarySection === "apps") showContext("");
  const appsPath = forceRefresh
    ? `api/apps?agent_id=${encodeURIComponent(snapshot.agent)}&refresh=1`
    : `api/apps?agent_id=${encodeURIComponent(snapshot.agent)}`;
  // When this node's engine is already known ready, fire app list in parallel
  // with loadEngine() to eliminate a sequential WAN waterfall without probing
  // /api/apps for unverified, denied, or missing-Docker nodes.
  const knownReadyEngine = cachedEngine(snapshot.agent)?.ready === true;
  const appsPromise = knownReadyEngine
    ? panelJSON(appsPath, { signal }).then(
      (value) => ({ ok: true, value }),
      (error) => ({ ok: false, error }),
    )
    : null;
  let engine = null;
  try {
    engine = await loadEngine();
  } catch (error) {
    if (isAbortError(error) || seq !== workspaceSeq) return;
    lastRenderedAgentID = "";
    workspaceNode.hidden = true;
    renderApps([]);
    if (typeof syncAutomationViewApps === "function") syncAutomationViewApps();
    if (view === "detail") leaveDetail({ force: true });
    renderEngineBadge(null);
    if (primarySection === "apps") {
      showContext(error.denied ? "denied" : "detection-failed");
      if (error.denied) engineStatus.textContent = "无权管理该节点";
    }
    return false;
  }
  if (seq !== workspaceSeq) return;
  lastEngine = engine;
  engineReady = engine?.ready === true;
  renderEngineBadge(engine);
  if (!engineReady) {
    lastRenderedAgentID = "";
    workspaceNode.hidden = true;
    renderApps([]);
    if (typeof syncAutomationViewApps === "function") syncAutomationViewApps();
    if (view === "detail") leaveDetail({ force: true });
    if (primarySection === "apps") {
      renderGuide(engine);
      showContext(executionFaceUnavailable(engine) ? "execution-unavailable" : engine?.state === "missing" ? "unready" : "detection-failed");
    }
    return false;
  }
  if (primarySection === "apps") {
    showContext("");
    workspaceNode.hidden = false;
  } else {
    workspaceNode.hidden = true;
  }
  let payload;
  if (appsPromise) {
    const appsOutcome = await appsPromise;
    if (!appsOutcome.ok) {
      const error = appsOutcome.error;
      if (isAbortError(error) || seq !== workspaceSeq || !navigationCurrent(navigation)) return;
      throw error;
    }
    payload = appsOutcome.value;
  } else {
    try {
      payload = await panelJSON(appsPath, { signal });
    } catch (error) {
      if (isAbortError(error) || seq !== workspaceSeq || !navigationCurrent(navigation)) return;
      throw error;
    }
  }
  if (seq !== workspaceSeq || !contextCurrent(snapshot)) return;
  lastRenderedAgentID = snapshot.agent;
  // Collection data belongs to the node; restoring a detail page also belongs to
  // the exact navigation and detail object that initiated this refresh.
  renderApps(payload.apps);
  if (typeof syncAutomationViewApps === "function") syncAutomationViewApps();
  if (!forceRefresh) {
    void hydrateAppsRuntime({ seq, snapshot, apps: payload.apps });
  }
  if (primarySection !== "apps") {
    workspaceNode.hidden = true;
    return !payload.error;
  }
  if (!navigationCurrent(navigation) || detailApp !== keepDetailApp) return;
  if (payload.error) showStatus(payload.error, true);
  if (keepDetailID) {
    const stillThere = (payload.apps || []).some((app) => app.id === keepDetailID);
    if (!stillThere) {
      if (activeDrafts().some((item) => item.active && item.draft?.dirty)) {
        showStatus("应用已不存在，当前编辑已保留。", true);
        return false;
      }
      showStatus("应用已不存在。", true);
      leaveDetail({ force: true });
      return;
    }
    pendingDetailForceRefresh = forceRefresh;
    const restored = await showDetail(keepDetailID, keepSection, composeRevision);
    return payload.error ? false : restored;
  } else {
    syncListPanel();
    return !payload.error;
  }
};

const loadAgents = async () => {
  const [payload, plugin] = await Promise.all([
    panelJSON("/panel-api/agents"),
    panelJSON("/panel-api/plugins/docker-app"),
  ]);
  const remotes = Array.isArray(payload.agents)
    ? payload.agents.filter((agent) => agent && agent.is_local !== true && agent.mode !== "local")
    : [];
  const deployed = new Set();
  const instances = Array.isArray(plugin.instances) ? plugin.instances : [];
  instances.forEach((instance) => {
    const targets = Array.isArray(instance && instance.targets) ? instance.targets : [];
    targets.forEach((target) => {
      const id = String(target || "").trim();
      if (id) deployed.add(id);
    });
  });
  agentsCache = remotes.filter((agent) => deployed.has(agent.id));
  const params = new URLSearchParams(window.location.search);
  const requested = params.get("agent_id") || "";
  selectedAgentID = (requested === ALL_NODES_ID && agentsCache.length >= 2)
    ? ALL_NODES_ID
    : agentsCache.some((agent) => agent.id === requested)
      ? requested
      : (agentsCache.length === 1 ? agentsCache[0].id : "");
  agentPicker.refresh(selectedAgentID);
  const requestedApp = params.get("app") || "";
  const requestedSection = params.get("section") || "";
  const requestedView = params.get("view") || "";
  const requestedTab = params.get("tab") || "";
  const validAutoTabs = new Set(["snapshots", "repos", "schedules", "autoupdate"]);
  const validResTabs = new Set(["images", "volumes", "networks", "unmanaged"]);
  if (requestedView === "backup-center" || (!requestedApp && requestedSection === "automation")) {
    restoreTarget = {
      primarySection: "automation",
      backupCenter: true,
      tab: validAutoTabs.has(requestedTab) ? requestedTab : "snapshots",
    };
  } else if (!requestedApp && requestedSection === "resources") {
    restoreTarget = {
      primarySection: "resources",
      tab: validResTabs.has(requestedTab) ? requestedTab : "images",
    };
  } else if (!requestedApp && requestedSection === "activity") {
    restoreTarget = { primarySection: "activity" };
  } else {
    restoreTarget = requestedApp && selectedAgentID
      ? { app: requestedApp, section: requestedSection || "overview" }
      : null;
  }
};

agentPicker.onChange = async (value) => {
  if (busy) { agentPicker.setValue(selectedAgentID); return; }
  if (primarySection === "apps" && !(await confirmLeaveEditor())) {
    agentPicker.setValue(selectedAgentID);
    return;
  }
  exitBatchMode();
  renderBatchResult();
  fleetNodeFilter = "all";
  if (view === "detail") leaveDetail({ force: true });
  contextVersion += 1;
  selectedAgentID = String(value || "");
  listSelectionID = "";
  document.querySelector("#app-search").value = "";
  document.querySelector("#app-filter").value = "all";
  syncLocation();
  closeCreate();
  try {
    if (primarySection === "resources") {
      resourcesView.activate();
      void renderWorkspace().catch(() => {});
    } else if (primarySection === "automation" || view === "backup-center") {
      await loadBackupCenter();
      await loadAutomationSchedules();
      void renderWorkspace().then(() => syncDeployToggleVisibility()).catch(() => {});
    } else if (primarySection === "activity") {
      await activityView.refresh();
      void renderWorkspace().catch(() => {});
    } else {
      await renderWorkspace();
    }
  } catch (error) {
    showStatus(error.message, true);
  }
};

const refreshWorkspace = async ({ forceRefresh = true } = {}) => {
  if (busy) return;
  if (primarySection === "resources") {
    await resourcesView.refresh(forceRefresh);
    return;
  }
  if (primarySection === "automation" || view === "backup-center") {
    await loadBackupCenter();
    await loadAutomationSchedules();
    return;
  }
  if (primarySection === "activity") {
    await activityView.refresh();
    return;
  }
  if (!(await confirmLeaveEditor())) return;
  composeFilledFor = "";
  // The refresh clears the list before it reads, so the rows to fall back to
  // have to be captured first.
  const previous = lastApps.slice();
  try {
    pendingForceRefresh = forceRefresh;
    await renderWorkspace();
  } catch (error) {
    if (isAbortError(error)) return;
    // The retained list already carries its own stale banner, so the toast is
    // reserved for the case where there is nothing left to show.
    if (!retainWorkspaceAfterFailure(error, previous)) showStatus(error.message, true);
  }
};

document.querySelector("#workspace-refresh")?.addEventListener("click", () => refreshWorkspace({ forceRefresh: true }));
if (workspaceStaleRetry) workspaceStaleRetry.addEventListener("click", () => refreshWorkspace({ forceRefresh: true }));

if (deployToggle) {
  deployToggle.addEventListener("click", () => {
    if (!selectedAgentID) {
      showStatus("请先选择一台节点。", true);
      return;
    }
    if (isFleetMode()) {
      if (!readyAgents().length) {
        showStatus("当前没有在线且 Docker 已就绪的节点，不能部署。", true);
        return;
      }
      openCreate();
      return;
    }
    if (!agentOnline) {
      showStatus("该节点离线，不能部署。", true);
      return;
    }
    if (!engineReady) {
      showUnreadyGuide(lastEngine);
      showStatus("引擎未就绪，请先在该节点本机安装 Docker。", true);
      return;
    }
    openCreate();
  });
}

const diskCleanupStatusLabel = (status) => {
  switch (String(status || "").trim()) {
    case "success":
      return "完成";
    case "partial":
      return "部分成功";
    case "failed":
      return "失败";
    case "skipped":
      return "未执行";
    default:
      return String(status || "").trim();
  }
};

const diskCleanupFailureKindLabel = (kind) => {
  switch (String(kind || "").trim()) {
    case "docker-unavailable":
      return "无法连接目标节点的 Docker，请确认 Docker 已启动后重试";
    case "readonly-stats":
      return "读取节点磁盘占用失败，请稍后重试";
    default:
      return "";
  }
};

const diskCleanupPreviewFailed = (cleanup) => {
  if (!cleanup) return false;
  const kind = String(cleanup.failure_kind || "").trim();
  return cleanup.status === "failed" || kind === "docker-unavailable" || kind === "readonly-stats";
};

const formatDiskCleanupPreviewFailure = (cleanup) => {
  const kind = diskCleanupFailureKindLabel(cleanup && cleanup.failure_kind);
  const detail = String((cleanup && (cleanup.images || cleanup.builder_cache)) || "").trim();
  if (kind && detail && detail !== kind) return `${kind}\n${detail}`;
  return kind || "读取节点磁盘占用失败，请稍后重试";
};

const summarizeCleanupDetail = (text) => {
  const raw = String(text || "").trim();
  if (!raw) return "";
  if (!/sha256:|untagged:|deleted:|deprecated|deleted images|flag --/i.test(raw)) return raw;
  const untagged = (raw.match(/^\s*untagged:/gim) || []).length;
  const reclaimed = raw.match(/total reclaimed space:\s*(\S+)/i)?.[1] || raw.match(/total:\s*(\S+)/i)?.[1] || "";
  const zero = !reclaimed || /^0(b|ib)?$/i.test(reclaimed);
  const parts = [];
  if (untagged) parts.push(`已清理 ${untagged} 个闲置镜像`);
  if (reclaimed && !zero) parts.push(`回收 ${reclaimed}`);
  else if (reclaimed && untagged) parts.push(`回收 ${reclaimed}`);
  else if (!untagged) parts.push("没有可回收空间");
  return parts.join("，");
};

const formatDiskCleanupBody = (cleanup) => {
  if (diskCleanupPreviewFailed(cleanup)) {
    return formatDiskCleanupPreviewFailure(cleanup);
  }
  const policy = "以下为估算值。只会删除无标签且未被容器使用的闲置镜像；构建缓存会留下至少 2GB；数据卷不受影响。";
  if (!cleanup || cleanup.empty) {
    return `${policy}\n\n没有可清理的闲置镜像或构建缓存。关闭不会更改节点。`;
  }
  const chunks = [];
  const images = summarizeCleanupDetail(cleanup.images);
  const cache = summarizeCleanupDetail(cleanup.builder_cache);
  if (images) chunks.push(`镜像（估算值）\n${images}`);
  if (cache) chunks.push(`构建缓存（估算值）\n${cache}`);
  const lead = `${policy} 取消不会更改节点。`;
  return chunks.length ? `${lead}\n\n${chunks.join("\n\n")}` : lead;
};

const formatDiskCleanupResult = (cleanup) => {
  if (!cleanup) return "未返回磁盘清理结果，请刷新检查节点状态。";
  if (cleanup.unchanged) return "已取消，未清理节点磁盘。";
  const overall = diskCleanupStatusLabel(cleanup.status) || "未知";
  const imageState = diskCleanupStatusLabel(cleanup.images_status) || "未知";
  const builderState = diskCleanupStatusLabel(cleanup.builder_cache_status) || "未知";
  const imageDetail = summarizeCleanupDetail(cleanup.images);
  const builderDetail = summarizeCleanupDetail(cleanup.builder_cache);
  const lines = [];
  if (cleanup.empty) lines.push("没有可清理项。");
  else if (overall === "完成") lines.push("清理完成。");
  else lines.push(`清理${overall}。`);
  lines.push(imageDetail ? `镜像：${imageState}。${imageDetail}` : `镜像：${imageState}`);
  lines.push(builderDetail ? `构建缓存：${builderState}。${builderDetail}` : `构建缓存：${builderState}`);
  if (cleanup.status === "partial") {
    const failed = [];
    const completed = [];
    if (cleanup.images_status === "failed") failed.push("镜像");
    else if (cleanup.images_status === "success") completed.push("镜像");
    if (cleanup.builder_cache_status === "failed") failed.push("构建缓存");
    else if (cleanup.builder_cache_status === "success") completed.push("构建缓存");
    if (failed.length) {
      const other = completed.length ? `${completed.join("、")}已完成。` : "另一步未完成。";
      lines.push(`失败阶段：${failed.join("、")}。${other}`);
    }
  }
  return lines.join("\n");
};

const renderDiskCleanupMetrics = (cleanup) => {
  if (!diskCleanupMetrics) return;
  diskCleanupMetrics.replaceChildren();
  const usage = cleanup && cleanup.usage ? cleanup.usage : null;
  const imagesInfo = usage && usage.images ? usage.images : null;
  const cacheInfo = usage && usage.build_cache ? usage.build_cache : null;
  const containersInfo = usage && usage.containers ? usage.containers : null;
  const volumesInfo = usage && usage.local_volumes ? usage.local_volumes : null;

  const cards = [
    {
      category: "images",
      label: "镜像",
      tone: "primary",
      value: imagesInfo ? (imagesInfo.size || "0B") : (summarizeCleanupDetail(cleanup?.images) || (cleanup?.empty ? "0B" : "估算中")),
      hint: imagesInfo
        ? `共 ${imagesInfo.total || 0} 个（活跃 ${imagesInfo.active || 0}）· 可回收 ${imagesInfo.reclaimable || "0B"}`
        : "仅清理无标签且未使用的闲置镜像",
    },
    {
      category: "build_cache",
      label: "构建缓存",
      tone: "warning",
      value: cacheInfo ? (cacheInfo.size || "0B") : (summarizeCleanupDetail(cleanup?.builder_cache) || (cleanup?.empty ? "0B" : "估算中")),
      hint: cacheInfo
        ? `共 ${cacheInfo.total || 0} 项（活跃 ${cacheInfo.active || 0}）· 可回收 ${cacheInfo.reclaimable || "0B"}`
        : "保留至少 2GB 缓存后清理其余部分",
    },
    {
      category: "containers",
      label: "容器",
      tone: "",
      value: containersInfo ? (containersInfo.size || "0B") : "仅展示",
      hint: containersInfo
        ? `共 ${containersInfo.total || 0} 个（运行 ${containersInfo.active || 0}）· 仅展示不删除`
        : "仅展示占用，不自动删除容器",
    },
    {
      category: "local_volumes",
      label: "本地卷",
      tone: "",
      value: volumesInfo ? (volumesInfo.size || "0B") : "仅展示",
      hint: volumesInfo
        ? `共 ${volumesInfo.total || 0} 个（使用中 ${volumesInfo.active || 0}）· 仅展示不删除`
        : "数据卷不受影响，不自动删除",
    },
  ];
  cards.forEach((item) => {
    const card = document.createElement("div");
    card.className = "ui-metric";
    card.dataset.category = item.category;
    if (item.tone) card.dataset.tone = item.tone;
    const lbl = document.createElement("span");
    lbl.className = "ui-metric__label";
    lbl.textContent = item.label;
    const val = document.createElement("span");
    val.className = "ui-metric__value";
    val.textContent = item.value;
    const hint = document.createElement("span");
    hint.className = "ui-metric__hint";
    hint.textContent = item.hint;
    card.append(lbl, val, hint);
    diskCleanupMetrics.append(card);
  });
  diskCleanupMetrics.hidden = false;
};

const renderDiskCleanupResult = (cleanup, state) => {
  if (!diskCleanupResult) return;
  diskCleanupResult.replaceChildren();
  diskCleanupResult.dataset.state = state || "succeeded";
  const head = document.createElement("div");
  head.className = "disk-cleanup-result__head";
  const title = document.createElement("h4");
  title.className = "disk-cleanup-result__title";
  const overall = diskCleanupStatusLabel(cleanup.status) || "未知";
  title.textContent = cleanup.unchanged
    ? "已取消，未清理节点磁盘"
    : cleanup.empty
      ? "没有可清理项"
      : overall === "完成"
        ? "磁盘清理完成"
        : `磁盘清理${overall}`;
  const overallBadge = document.createElement("span");
  overallBadge.className = "service-runtime-badge ui-badge";
  overallBadge.dataset.tone = state === "succeeded" ? "success" : state === "partial" ? "warning" : state === "cancelled" ? "muted" : "danger";
  overallBadge.textContent = overall;
  head.append(title, overallBadge);
  diskCleanupResult.append(head);

  const rows = document.createElement("div");
  rows.className = "disk-cleanup-result__rows";
  const appendRow = (name, rawStatus, rawDetail) => {
    const row = document.createElement("div");
    row.className = "disk-cleanup-result__row";
    const left = document.createElement("div");
    const strong = document.createElement("strong");
    strong.textContent = name;
    left.append(strong);
    const detailText = summarizeCleanupDetail(rawDetail);
    if (detailText) {
      const p = document.createElement("p");
      p.className = "disk-cleanup-result__detail";
      p.textContent = detailText;
      left.append(p);
    }
    const badge = document.createElement("span");
    badge.className = "service-runtime-badge ui-badge";
    badge.dataset.tone = rawStatus === "success" ? "success" : rawStatus === "failed" ? "danger" : "muted";
    badge.textContent = diskCleanupStatusLabel(rawStatus) || "未知";
    row.append(left, badge);
    rows.append(row);
  };
  appendRow("镜像", cleanup.images_status, cleanup.images);
  appendRow("构建缓存", cleanup.builder_cache_status, cleanup.builder_cache);
  diskCleanupResult.append(rows);

  if (cleanup.status === "partial") {
    const failed = [];
    const completed = [];
    if (cleanup.images_status === "failed") failed.push("镜像");
    else if (cleanup.images_status === "success") completed.push("镜像");
    if (cleanup.builder_cache_status === "failed") failed.push("构建缓存");
    else if (cleanup.builder_cache_status === "success") completed.push("构建缓存");
    if (failed.length) {
      const note = document.createElement("p");
      note.className = "disk-cleanup-result__note";
      const other = completed.length ? `${completed.join("、")}已完成。` : "另一步未完成。";
      note.textContent = `失败阶段：${failed.join("、")}。${other}`;
      diskCleanupResult.append(note);
    }
  }
  diskCleanupResult.hidden = false;
};

const closeDiskCleanupDialog = () => {
  if (diskCleanupState.running) return;
  diskCleanupState.seq += 1;
  diskCleanupState.preview = null;
  diskCleanupState.loading = false;
  if (diskCleanupDialog) {
    if (diskCleanupDialog.open) diskCleanupDialog.close("cancel");
    diskCleanupDialog.hidden = true;
  }
};

const loadDiskCleanupPreview = async (agentID) => {
  const targetID = String(agentID || "").trim();
  const seq = ++diskCleanupState.seq;
  diskCleanupState.agentID = targetID;
  diskCleanupState.preview = null;
  diskCleanupState.loading = true;
  const targetName = agentDisplayName(agentByID(targetID)) || targetID || "未选择节点";
  if (diskCleanupContext) diskCleanupContext.textContent = `目标节点：${targetName}`;
  if (diskCleanupLoading) diskCleanupLoading.hidden = false;
  if (diskCleanupError) { diskCleanupError.hidden = true; diskCleanupError.textContent = ""; }
  if (diskCleanupMetrics) diskCleanupMetrics.hidden = true;
  if (diskCleanupScope) diskCleanupScope.hidden = true;
  if (diskCleanupEmpty) diskCleanupEmpty.hidden = true;
  if (diskCleanupResult) diskCleanupResult.hidden = true;
  if (diskCleanupConfirm) { diskCleanupConfirm.hidden = true; diskCleanupConfirm.disabled = true; }
  if (diskCleanupCancel) diskCleanupCancel.textContent = "取消";
  if (diskCleanupRefresh) diskCleanupRefresh.disabled = true;

  if (!targetID) {
    diskCleanupState.loading = false;
    if (diskCleanupLoading) diskCleanupLoading.hidden = true;
    if (diskCleanupError) {
      diskCleanupError.textContent = "当前没有在线且 Docker 已就绪的目标节点。";
      diskCleanupError.hidden = false;
    }
    return;
  }
  try {
    const payload = await panelJSON(`api/disk-cleanup?agent_id=${encodeURIComponent(targetID)}`);
    if (seq !== diskCleanupState.seq) return;
    const previewed = payload.cleanup;
    if (!previewed) throw new Error("未获得磁盘清理预览，请重试。");
    if (diskCleanupPreviewFailed(previewed)) throw new Error(formatDiskCleanupPreviewFailure(previewed));
    diskCleanupState.preview = previewed;
    renderDiskCleanupMetrics(previewed);
    if (diskCleanupScope) diskCleanupScope.hidden = false;
    const empty = previewed.empty === true;
    if (diskCleanupEmpty) diskCleanupEmpty.hidden = !empty;
    if (diskCleanupConfirm) {
      diskCleanupConfirm.hidden = empty;
      diskCleanupConfirm.disabled = empty;
    }
    if (diskCleanupCancel) diskCleanupCancel.textContent = empty ? "知道了" : "取消";
  } catch (error) {
    if (seq !== diskCleanupState.seq) return;
    if (diskCleanupError) {
      diskCleanupError.textContent = error.message || "读取节点磁盘占用失败，请稍后重试";
      diskCleanupError.hidden = false;
    }
    if (diskCleanupConfirm) {
      diskCleanupConfirm.hidden = true;
      diskCleanupConfirm.disabled = true;
    }
    if (diskCleanupCancel) diskCleanupCancel.textContent = "关闭";
  } finally {
    if (seq === diskCleanupState.seq) {
      diskCleanupState.loading = false;
      if (diskCleanupLoading) diskCleanupLoading.hidden = true;
      if (diskCleanupRefresh) diskCleanupRefresh.disabled = false;
    }
  }
};

const applyDiskCleanup = async () => {
  if (diskCleanupState.running || diskCleanupState.loading) return;
  const previewed = diskCleanupState.preview;
  const agentID = diskCleanupState.agentID;
  const empty = !previewed || previewed.empty === true;
  if (!agentID || empty || diskCleanupPreviewFailed(previewed)) return;
  const target = agentDisplayName(agentByID(agentID)) || agentID;
  diskCleanupState.running = true;
  setBusy(true, `正在清理节点 ${target}…`);
  if (diskCleanupConfirm) diskCleanupConfirm.disabled = true;
  if (diskCleanupCancel) diskCleanupCancel.disabled = true;
  if (diskCleanupClose) diskCleanupClose.disabled = true;
  if (diskCleanupRefresh) diskCleanupRefresh.disabled = true;
  if (diskCleanupAgent) diskCleanupAgent.disabled = true;
  if (diskCleanupError) { diskCleanupError.hidden = true; diskCleanupError.textContent = ""; }
  try {
    const result = await sendPluginJSON("api/disk-cleanup", { agent_id: agentID, confirm: true });
    const cleanup = result.cleanup;
    if (!cleanup || !["success", "partial", "failed"].includes(cleanup.status)) {
      throw new Error("未获得可确认的清理结果，请刷新检查节点状态。");
    }
    const steps = [cleanup.images_status, cleanup.builder_cache_status];
    const allDone = steps.every((step) => step === "success" || step === "skipped");
    const state = cleanup.unchanged ? "cancelled" : cleanup.status === "partial" ? "partial" : cleanup.status === "success" && allDone ? "succeeded" : "failed";
    renderDiskCleanupResult(cleanup, state);
    if (diskCleanupConfirm) diskCleanupConfirm.hidden = true;
    if (diskCleanupCancel) diskCleanupCancel.textContent = "关闭";
    showStatus(`节点 ${target}\n${formatDiskCleanupResult(cleanup)}`, state === "partial" || state === "failed", state);
  } catch (error) {
    if (diskCleanupError) {
      diskCleanupError.textContent = error.message || "磁盘清理失败，请重试。";
      diskCleanupError.hidden = false;
    }
    if (diskCleanupConfirm && diskCleanupState.preview && !diskCleanupState.preview.empty && !diskCleanupPreviewFailed(diskCleanupState.preview)) {
      diskCleanupConfirm.hidden = false;
      diskCleanupConfirm.disabled = false;
    }
    showStatus(error.message, true);
  } finally {
    diskCleanupState.running = false;
    setBusy(false);
    if (diskCleanupCancel) diskCleanupCancel.disabled = false;
    if (diskCleanupClose) diskCleanupClose.disabled = false;
    if (diskCleanupRefresh) diskCleanupRefresh.disabled = false;
    if (diskCleanupAgent) diskCleanupAgent.disabled = false;
  }
};

const runDiskCleanup = async (preferredAgentID = "") => {
  if (busy || !selectedAgentID || !diskCleanupDialog || diskCleanupDialog.open) return;
  let targetAgentID = selectedAgentID;
  if (isFleetMode()) {
    const ready = readyAgents();
    if (!ready.length) {
      showStatus("当前没有在线且 Docker 已就绪的节点，无法清理磁盘。", true);
      return;
    }
    const preferred = (preferredAgentID && ready.some((a) => a.id === preferredAgentID))
      ? preferredAgentID
      : (fleetNodeFilter !== "all" ? fleetNodeFilter : "");
    targetAgentID = populateReadyAgentSelect(diskCleanupAgent, preferred);
    if (diskCleanupAgentWrap) diskCleanupAgentWrap.hidden = false;
  } else {
    if (preferredAgentID && preferredAgentID !== selectedAgentID) {
      const prefAgent = agentByID(preferredAgentID);
      if (prefAgent && isAgentOnline(prefAgent)) {
        targetAgentID = preferredAgentID;
      }
    }
    if (targetAgentID === selectedAgentID && (!agentOnline || !engineReady)) {
      showStatus("当前节点无法清理磁盘，请检查节点状态。", true);
      return;
    }
    if (diskCleanupAgentWrap) diskCleanupAgentWrap.hidden = true;
  }
  diskCleanupDialog.hidden = false;
  openDialog(diskCleanupDialog, diskCleanupCancel || diskCleanupClose);
  await loadDiskCleanupPreview(targetAgentID);
};

if (diskCleanupAgent) {
  diskCleanupAgent.addEventListener("change", () => {
    if (!diskCleanupState.running && diskCleanupDialog?.open) {
      loadDiskCleanupPreview(diskCleanupAgent.value);
    }
  });
}
if (diskCleanupRefresh) {
  diskCleanupRefresh.addEventListener("click", () => {
    if (!diskCleanupState.running && diskCleanupState.agentID) {
      loadDiskCleanupPreview(diskCleanupState.agentID);
    }
  });
}
if (diskCleanupConfirm) diskCleanupConfirm.addEventListener("click", () => applyDiskCleanup());
if (diskCleanupCancel) {
  diskCleanupCancel.addEventListener("click", () => {
    if (diskCleanupState.running) return;
    const hadResult = diskCleanupResult && !diskCleanupResult.hidden;
    closeDiskCleanupDialog();
    if (!hadResult) showStatus("已取消，未清理节点磁盘。", false, "cancelled");
  });
}
if (diskCleanupClose) {
  diskCleanupClose.addEventListener("click", () => {
    if (diskCleanupState.running) return;
    const hadResult = diskCleanupResult && !diskCleanupResult.hidden;
    closeDiskCleanupDialog();
    if (!hadResult) showStatus("已取消，未清理节点磁盘。", false, "cancelled");
  });
}
if (diskCleanupDialog) {
  diskCleanupDialog.addEventListener("cancel", (event) => {
    event.preventDefault();
    if (diskCleanupState.running) return;
    const hadResult = diskCleanupResult && !diskCleanupResult.hidden;
    closeDiskCleanupDialog();
    if (!hadResult) showStatus("已取消，未清理节点磁盘。", false, "cancelled");
  });
}

if (diskCleanup) {
  diskCleanup.addEventListener("click", () => {
    runDiskCleanup();
  });
}

const requestCloseCreate = async () => {
  if (busy || !(await confirmDiscardDrafts(["create"]))) return;
  closeCreate();
  deployToggle?.focus();
};
if (createCancel) createCancel.addEventListener("click", requestCloseCreate);
if (createBack) createBack.addEventListener("click", requestCloseCreate);
if (createPanel) {
  createPanel.addEventListener("cancel", (event) => {
    event.preventDefault();
    requestCloseCreate();
  });
}

const templateRoot = createTemplates || createPanel;
if (templateRoot) {
  templateRoot.addEventListener("click", (event) => {
    const button = event.target instanceof HTMLElement ? event.target.closest("[data-template]") : null;
    if (!button) return;
    applyCreateTemplate(button.dataset.template);
  });
}

if (detailBack) {
  detailBack.addEventListener("click", () => {
    leaveDetail();
  });
}

[
  ["start", detailStart],
  ["stop", detailStop],
  ["restart", detailRestart],
].forEach(([id, button]) => {
  if (!button) return;
  button.addEventListener("click", (event) => {
    event.preventDefault();
    event.stopPropagation();
    if (!detailApp || busy) return;
    const action = (Array.isArray(detailApp.actions) ? detailApp.actions : []).find((item) => item.id === id);
    if (action) runAppAction(detailApp, action);
  });
});

if (detailNav) {
  detailNav.querySelectorAll("[data-section]").forEach((button) => {
    button.addEventListener("click", () => {
      if (view !== "detail") return;
      setDetailSection(button.dataset.section);
    });
  });
}

if (logsRefresh) {
  logsRefresh.dataset.action = "logs";
  logsRefresh.addEventListener("click", () => {
    if (view === "detail" && detailSection === "logs") fetchLogs();
  });
}

if (logsPause) {
  logsPause.addEventListener("click", () => {
    if (view !== "detail" || detailSection !== "logs") return;
    logsPaused = !logsPaused;
    logsPause.textContent = logsPaused ? "继续" : "暂停";
    logsPause.setAttribute("aria-pressed", logsPaused ? "true" : "false");
    if (logsPaused) {
      stopLogPolling();
      setLogsState(logsLoaded ? "已暂停，显示上次快照" : "已暂停，尚未获得快照", logsView?.dataset.error === "true");
    } else {
      startLogPolling();
    }
  });
}

if (logsFollow) {
  syncLogsFollow();
  logsFollow.addEventListener("click", () => {
    if (view !== "detail" || detailSection !== "logs") return;
    // The resulting scroll is ours, not the reader's.
    logsScrollingByReader = false;
    logsFollowing = !logsFollowing;
    syncLogsFollow();
    if (logsFollowing) scrollLogsToEnd({ smooth: true });
    setLogsState(logsFollowing ? "正在跟随最新日志" : "已暂停跟随，滚动到底部可恢复", false);
  });
}

let logsUserScrollTimer = null;
const markLogsUserScroll = () => {
  logsScrollingByReader = true;
  clearTimeout(logsUserScrollTimer);
  logsUserScrollTimer = setTimeout(() => { logsScrollingByReader = false; }, 600);
};
if (logsShell) {
  logsShell.addEventListener("wheel", markLogsUserScroll, { passive: true });
  logsShell.addEventListener("touchmove", markLogsUserScroll, { passive: true });
  logsShell.addEventListener("pointerdown", markLogsUserScroll);
  logsShell.addEventListener("keydown", (event) => {
    if (["PageUp", "PageDown", "Home", "End", "ArrowUp", "ArrowDown"].includes(event.key)) markLogsUserScroll();
  });
  logsShell.addEventListener("scroll", () => {
    if (view !== "detail" || detailSection !== "logs") return;
    // A new snapshot also moves the scroll position; only a reader gesture is
    // allowed to pause or resume following.
    if (!logsScrollingByReader) return;
    const nearEnd = logsShell.scrollHeight - logsShell.scrollTop - logsShell.clientHeight <= 48;
    if (nearEnd === logsFollowing) return;
    logsFollowing = nearEnd;
    syncLogsFollow();
  });
}

if (logsCopy) {
  logsCopy.addEventListener("click", async () => {
    const text = logsSnapshotText();
    if (!text) {
      showStatus("当前没有可复制的日志。", true);
      return;
    }
    try {
      await copyText(text);
    } catch (error) {
      showStatus(error.message, true);
    }
  });
}

if (logsCopyFull) {
  logsCopyFull.addEventListener("click", async () => {
    const text = logsFullPlainText();
    if (!text) {
      showStatus("当前没有可复制的完整日志。", true);
      return;
    }
    try {
      await copyText(text);
    } catch (error) {
      showStatus(error.message, true);
    }
  });
}

if (logsDownload) {
  logsDownload.addEventListener("click", () => {
    const text = logsSnapshotText();
    if (!text) {
      showStatus("当前没有可下载的日志。", true);
      return;
    }
    const filtered = logsFilterActive();
    downloadTextFile(logsFileName(filtered), text);
    showStatus(filtered ? "已下载当前筛选后的日志快照。" : "已下载当前日志快照。", false);
  });
}

if (logsDownloadFull) {
  logsDownloadFull.addEventListener("click", () => {
    const text = logsFullPlainText();
    if (!text) {
      showStatus("当前没有可下载的完整日志。", true);
      return;
    }
    downloadTextFile(logsFileName(false), text);
    showStatus("已下载完整日志快照。", false);
  });
}

if (logsWrapBtn) {
  syncLogsWrap();
  logsWrapBtn.addEventListener("click", () => {
    logsWrap = !logsWrap;
    syncLogsWrap();
  });
}

if (logsFullscreenBtn) {
  logsFullscreenBtn.addEventListener("click", () => {
    if (view !== "detail" || detailSection !== "logs") return;
    setLogsFullscreen(!logsFullscreen);
  });
}

if (logsSearchInput) {
  logsSearchInput.addEventListener("input", () => {
    logsSearchQuery = logsSearchInput.value || "";
    logsActiveMatchIndex = -1;
    paintLogsView();
  });
  logsSearchInput.addEventListener("keydown", (event) => {
    if (event.key === "Enter" && !event.isComposing) {
      event.preventDefault();
      jumpLogsMatch(event.shiftKey ? -1 : 1);
    }
  });
}

if (logsRegexBtn) {
  logsRegexBtn.addEventListener("click", () => {
    logsSearchRegex = !logsSearchRegex;
    logsActiveMatchIndex = -1;
    paintLogsView();
  });
}

if (logsMatchPrev) {
  logsMatchPrev.addEventListener("click", () => { jumpLogsMatch(-1); });
}

if (logsMatchNext) {
  logsMatchNext.addEventListener("click", () => { jumpLogsMatch(1); });
}

if (logsMatchesOnlyBtn) {
  logsMatchesOnlyBtn.addEventListener("click", () => {
    logsMatchesOnly = !logsMatchesOnly;
    logsActiveMatchIndex = -1;
    paintLogsView();
  });
}

if (logsLevelFilterNode) {
  logsLevelFilterNode.addEventListener("click", (event) => {
    const btn = event.target instanceof HTMLElement ? event.target.closest("[data-logs-level]") : null;
    if (!btn) return;
    logsLevelFilter = btn.dataset.logsLevel || "all";
    logsActiveMatchIndex = -1;
    paintLogsView();
  });
}

if (logsFilterClear) {
  logsFilterClear.addEventListener("click", () => {
    resetLogsFilters();
    paintLogsView();
  });
}

if (logsService) {
  logsService.addEventListener("change", () => {
    if (view === "detail" && detailSection === "logs") startLogPolling();
  });
}

document.addEventListener("visibilitychange", () => {
  if (document.visibilityState === "hidden") {
    stopLogPolling();
    return;
  }
  if (view === "detail" && detailSection === "logs" && !logsPaused) startLogPolling();
});

if (copyScript) {
  copyScript.addEventListener("click", async () => {
    try {
      await copyText(engineScript ? engineScript.textContent : "");
    } catch (error) {
      showStatus(error.message, true);
    }
  });
}

if (copyDaemon) {
  copyDaemon.addEventListener("click", async () => {
    try {
      await copyText(daemonNode ? daemonNode.textContent : "");
    } catch (error) {
      showStatus(error.message, true);
    }
  });
}

const showFormFeedback = (form, message, state = "failed") => {
  const node = form.querySelector("[data-form-feedback]");
  node.textContent = message;
  node.hidden = !message;
  node.dataset.state = state;
  node.setAttribute("role", state === "failed" ? "alert" : "status");
};
// Field-level validation feedback: the kit error text renders next to the
// control that failed, and the control points at it through aria-describedby.
// Unknown submission failures keep the form-level alert.
const fieldErrorMessage = (field) => field.name === "id"
  ? "填写有效的应用 ID：小写字母、数字及连字符。"
  : "请填写 Compose YAML。";
const fieldErrorID = (form, field) => `field-error-${form.id || "form"}-${field.name}`;
const clearFieldFeedback = (field) => {
  const form = field.form;
  if (!form) return;
  const id = fieldErrorID(form, field);
  document.getElementById(id)?.remove();
  field.removeAttribute("aria-invalid");
  if (field.getAttribute("aria-describedby") === id) field.removeAttribute("aria-describedby");
};
const clearFormFieldFeedback = (form) => {
  if (!form) return;
  form.querySelectorAll(".ui-error-text").forEach((node) => node.remove());
  form.querySelectorAll('[aria-invalid="true"]').forEach((field) => field.removeAttribute("aria-invalid"));
  form.querySelectorAll("[aria-describedby]").forEach((field) => {
    if ((field.getAttribute("aria-describedby") || "").startsWith("field-error-")) field.removeAttribute("aria-describedby");
  });
};
const showFieldFeedback = (field, message) => {
  const form = field.form;
  if (!form) return;
  const id = fieldErrorID(form, field);
  let error = document.getElementById(id);
  if (!error) {
    error = document.createElement("p");
    error.id = id;
    error.className = "ui-error-text";
    error.setAttribute("role", "alert");
    const container = field.closest(".ui-field, .code-field");
    if (container) container.insertAdjacentElement("afterend", error);
    else field.insertAdjacentElement("afterend", error);
  }
  error.textContent = message;
  field.setAttribute("aria-invalid", "true");
  field.setAttribute("aria-describedby", id);
};
const deployProgress = document.querySelector("#deploy-progress");
const deployProgressTitle = document.querySelector("#deploy-progress-title");
const deployProgressPhase = document.querySelector("#deploy-progress-phase");
const deployProgressMeta = document.querySelector("#deploy-progress-meta");
const deployProgressLog = document.querySelector("#deploy-progress-log");
const deployProgressHide = document.querySelector("#deploy-progress-hide");
const deployProgressCancel = document.querySelector("#deploy-progress-cancel");
const deployProgressClose = document.querySelector("#deploy-progress-close");
let deployWatch = null;
let deployStartedAt = 0;
let deployPollTimer = 0;
let deployTickTimer = 0;
let deployFailures = 0;
let deployPollInFlight = false;
let deployMinimized = false;
let deployDockObserver = null;
let deployDockToggleBound = false;
const deployTerminalPhase = (phase) => phase === "succeeded" || phase === "failed" || phase === "cancelled";
const releaseDeployBusy = (watch) => {
  if (watch && watch.ownsBusy) {
    watch.ownsBusy = false;
    setBusy(false);
  }
};
const deployElapsed = () => {
  const seconds = Math.max(0, Math.floor((Date.now() - deployStartedAt) / 1000));
  const minutes = Math.floor(seconds / 60);
  const rest = seconds % 60;
  return minutes ? `已进行 ${minutes} 分 ${String(rest).padStart(2, "0")} 秒` : `已进行 ${rest} 秒`;
};
const deployPollDelayMs = (failures) => {
  if (!failures || failures <= 0) return deployMinimized ? 1500 : 1000;
  return Math.min(10000, 1500 * Math.pow(2, Math.min(failures, 3)));
};
const deployDockProgressPercent = (phase) => {
  if (phase === "succeeded") return 100;
  if (phase === "starting") return 80;
  if (phase === "pulling") return 45;
  return 15;
};
const stopDeployTick = () => {
  if (deployTickTimer) {
    clearInterval(deployTickTimer);
    deployTickTimer = 0;
  }
};
const startDeployTick = () => {
  stopDeployTick();
  if (!deployWatch || deployTerminalPhase(deployWatch.phase)) return;
  if (deployProgressMeta) deployProgressMeta.textContent = deployElapsed();
  deployTickTimer = setInterval(() => {
    if (!deployWatch || deployTerminalPhase(deployWatch.phase)) {
      stopDeployTick();
      return;
    }
    if (deployProgressMeta) deployProgressMeta.textContent = deployElapsed();
  }, 1000);
};
const clearStaleActivityDock = (dockRoot) => {
  const dockList = dockRoot?.querySelector("#task-dock-list");
  const dockClear = dockRoot?.querySelector("#task-dock-clear");
  if (dockList && dockList.childElementCount > 0) dockList.replaceChildren();
  if (dockClear) dockClear.hidden = true;
};
const syncDeployDockExpanded = (dockRoot, expanded) => {
  const dockBody = dockRoot?.querySelector("#task-dock-body");
  const dockToggle = dockRoot?.querySelector("#task-dock-toggle");
  if (dockRoot) dockRoot.dataset.collapsed = String(!expanded);
  if (dockBody) dockBody.hidden = !expanded;
  if (dockToggle) {
    dockToggle.setAttribute("aria-expanded", String(Boolean(expanded)));
    dockToggle.setAttribute("aria-label", expanded ? "收起任务浮层" : "展开任务浮层");
  }
};
const ensureDeployDockObserver = (dockRoot) => {
  if (!dockRoot) return;
  if (!deployDockToggleBound) {
    const dockToggle = dockRoot.querySelector("#task-dock-toggle");
    if (dockToggle) {
      deployDockToggleBound = true;
      dockToggle.addEventListener("click", () => {
        if (primarySection === "activity") return;
        if (!deployMinimized || !deployWatch || deployTerminalPhase(deployWatch.phase)) return;
        const dockBody = dockRoot.querySelector("#task-dock-body");
        const dockList = dockRoot.querySelector("#task-dock-list");
        if (!dockBody) return;
        // When views-activity.js has live tasks in #task-dock-list, its click handler already updated dockBody.
        if (!dockRoot.hidden && dockList && dockList.childElementCount > 0) return;
        if (dockRoot.hidden) clearStaleActivityDock(dockRoot);
        dockRoot.hidden = false;
        syncDeployDockExpanded(dockRoot, dockBody.hidden);
        const dockTitle = dockRoot.querySelector("#task-dock-title");
        if (dockTitle) dockTitle.textContent = "后台任务 · 进行中 1";
      });
    }
  }
  if (deployDockObserver || typeof MutationObserver !== "function") return;
  deployDockObserver = new MutationObserver(() => {
    if (primarySection === "activity") return;
    if (deployMinimized && deployWatch && !deployTerminalPhase(deployWatch.phase) && dockRoot.hidden) {
      // views-activity.js only hides #task-dock when its dockTasks map is empty (returning before clearing DOM).
      clearStaleActivityDock(dockRoot);
      dockRoot.hidden = false;
      const dockTitle = dockRoot.querySelector("#task-dock-title");
      if (dockTitle) {
        dockTitle.textContent = "后台任务 · 进行中 1";
      }
    }
  });
  deployDockObserver.observe(dockRoot, { attributes: true, attributeFilter: ["hidden"] });
};
const syncDeployDockItem = ({ expand = false } = {}) => {
  const dockRoot = document.querySelector("#task-dock");
  if (!dockRoot) return;
  const dockBody = dockRoot.querySelector("#task-dock-body");
  if (!dockBody) return;
  const active = Boolean(deployMinimized && deployWatch && !deployTerminalPhase(deployWatch.phase));
  let slot = dockBody.querySelector("#task-dock-deploy");
  const wasActive = Boolean(slot && slot.childElementCount > 0);
  if (!active) {
    if (slot) slot.replaceChildren();
    const dockList = dockRoot.querySelector("#task-dock-list");
    if (!dockList || dockList.childElementCount === 0) {
      dockRoot.hidden = true;
    }
    return;
  }
  ensureDeployDockObserver(dockRoot);
  if (dockRoot.hidden) {
    clearStaleActivityDock(dockRoot);
  }
  if (!slot) {
    slot = document.createElement("div");
    slot.id = "task-dock-deploy";
    const dockList = dockBody.querySelector("#task-dock-list");
    if (dockList) dockBody.insertBefore(slot, dockList);
    else dockBody.append(slot);
  }
  slot.replaceChildren();
  const item = document.createElement("article");
  item.className = "task-dock-item";
  item.dataset.deployDock = deployWatch.id || "active";
  item.dataset.status = "running";

  const top = document.createElement("div");
  top.className = "task-dock-item__head";
  const title = document.createElement("strong");
  title.className = "task-dock-item__title";
  title.textContent = "正在部署";
  const badge = document.createElement("span");
  badge.className = "ui-badge ui-badge--primary";
  badge.textContent = "进行中";
  top.append(title, badge);

  const barWrap = document.createElement("div");
  barWrap.className = "task-dock-progress";
  const barFill = document.createElement("div");
  barFill.className = "task-dock-progress__fill";
  barFill.dataset.status = "running";
  barFill.style.width = `${deployDockProgressPercent(deployWatch.phase)}%`;
  barWrap.append(barFill);

  const foot = document.createElement("div");
  foot.className = "task-dock-item__foot";
  const stage = document.createElement("span");
  stage.className = "task-dock-item__stage";
  stage.textContent = deployWatch.id ? `应用 ${deployWatch.id}` : "部署";
  const openBtn = document.createElement("button");
  openBtn.type = "button";
  openBtn.className = "ui-btn ui-btn--ghost ui-btn--sm";
  openBtn.dataset.deployDockOpen = "true";
  openBtn.textContent = "任务详情";
  openBtn.addEventListener("click", (event) => {
    event.stopPropagation();
    showDeployDialog();
  });
  foot.append(stage, openBtn);

  item.append(top, barWrap, foot);
  item.addEventListener("click", () => showDeployDialog());
  slot.append(item);

  if (primarySection === "activity") {
    dockRoot.hidden = true;
    return;
  }
  dockRoot.hidden = false;
  if (expand || !wasActive) {
    const compact = Boolean(window.matchMedia && window.matchMedia("(max-width: 420px)").matches);
    if (compact) syncDeployDockExpanded(dockRoot, false);
    else syncDeployDockExpanded(dockRoot, true);
  }
  const dockList = dockRoot.querySelector("#task-dock-list");
  const dockTitle = dockRoot.querySelector("#task-dock-title");
  if (dockTitle && (!dockList || dockList.childElementCount === 0)) {
    dockTitle.textContent = "后台任务 · 进行中 1";
  }
};
const scheduleDeployPoll = (delayMs) => {
  clearTimeout(deployPollTimer);
  deployPollTimer = 0;
  if (!deployWatch || !deployWatch.accepted || deployTerminalPhase(deployWatch.phase)) return;
  if (document.hidden) return;
  const waitMs = typeof delayMs === "number" ? delayMs : deployPollDelayMs(deployFailures);
  deployPollTimer = setTimeout(pollDeploy, waitMs);
};
const renderDeployProgress = (deploy) => {
  if (!deployProgress || !deploy) return;
  const terminal = deployTerminalPhase(deploy.phase);
  deployProgressTitle.textContent = deploy.phase === "succeeded" ? "部署完成" : deploy.phase === "failed" ? "部署失败" : deploy.phase === "cancelled" ? "部署已停止" : `正在部署 ${deployWatch?.id || ""}`.trim();
  deployProgressPhase.textContent = deploy.error || deploy.message || "";
  deployProgressMeta.textContent = deployElapsed();
  const shell = deployProgressLog.parentElement;
  const nearEnd = !shell || shell.scrollHeight - shell.scrollTop - shell.clientHeight <= 48;
  const incomingLogs = typeof deploy.logs === "string" && deploy.logs.trim() ? deploy.logs : "";
  if (incomingLogs && deployWatch && deployWatch.accepted && deploy.phase !== "preparing") {
    deployWatch.lastLogs = incomingLogs;
  }
  const fallbackLog = deploy.phase === "preparing" ? "等待部署日志…" : "还没有日志。镜像开始拉取后，进度会出现在这里。";
  const displayLogs = incomingLogs || (deployWatch?.accepted ? deployWatch.lastLogs : "") || fallbackLog;
  deployProgressLog.textContent = displayLogs;
  if (nearEnd && shell) shell.scrollTop = shell.scrollHeight;
  deployProgressHide.hidden = terminal || !deployWatch?.accepted;
  deployProgressCancel.hidden = terminal || !deployWatch?.accepted;
  deployProgressClose.hidden = !terminal;
  if (terminal) stopDeployTick();
  if (deployMinimized) syncDeployDockItem();
};
const stopDeployWatch = () => {
  clearTimeout(deployPollTimer);
  deployPollTimer = 0;
  stopDeployTick();
  deployMinimized = false;
  syncDeployDockItem();
  if (statusNode) delete statusNode.dataset.deploy;
};
const showDeployDialog = () => {
  if (!deployProgress) return;
  deployMinimized = false;
  syncDeployDockItem();
  if (!deployProgress.open) deployProgress.showModal();
  if (statusNode) delete statusNode.dataset.deploy;
  startDeployTick();
  if (deployWatch?.accepted && !deployTerminalPhase(deployWatch.phase) && !deployPollTimer && !deployPollInFlight) {
    deployFailures = 0;
    scheduleDeployPoll(300);
  }
};
const hideDeployDialog = () => {
  if (deployWatch && !deployWatch.accepted && !deployTerminalPhase(deployWatch.phase)) return;
  if (deployProgress?.open) deployProgress.close();
  if (!deployWatch || deployTerminalPhase(deployWatch.phase)) return;
  deployMinimized = true;
  if (statusNode) statusNode.dataset.deploy = "active";
  showStatus(`正在部署 ${deployWatch.id}，点击查看进度`, false, "running");
  syncDeployDockItem({ expand: true });
  releaseDeployBusy(deployWatch);
};
const finishDeployWatch = async (deploy, updating, watch = deployWatch) => {
  if (watch && deployWatch !== watch) return;
  const activeWatch = watch || deployWatch;
  if (activeWatch?.finished) return;
  if (activeWatch) {
    activeWatch.finished = true;
    activeWatch.phase = deploy.phase;
  }
  stopDeployWatch();
  renderDeployProgress(deploy);
  const form = activeWatch?.form;
  const draft = updating ? composeDraft : createDraft;
  releaseDeployBusy(activeWatch);
  const deployedID = activeWatch?.id || "";
  const sameFormContext = updating
    ? Boolean(
        view === "detail" &&
        deployedID &&
        detailApp?.id === deployedID &&
        (composeFilledFor === deployedID || composeDraftOwner === `${detailApp.agent_id}/${deployedID}`)
      )
    : Boolean(deployedID && createPanel && !createPanel.hidden && createForm?.elements?.id?.value?.trim() === deployedID);
  if (deploy.phase === "succeeded") {
    const pendingIngress = !updating ? activeWatch?.pendingIngress : null;
    // The persisted configuration becomes the draft baseline before any fallible refresh.
    if (sameFormContext) {
      draft.capture();
      updateDraftIndicators();
      if (updating) composeFilledFor = "";
      else closeCreate();
      showFormFeedback(form, "已保存。", "succeeded");
    }
    showStatus(updating ? "已更新应用。" : "已部署应用。", false);
    let ingressOutcome = null;
    if (pendingIngress && deployedID && typeof applyOneStopIngressAfterDeploy === "function") {
      ingressOutcome = await applyOneStopIngressAfterDeploy(deployedID, pendingIngress);
    }
    try {
      const refreshed = await renderWorkspace();
      if (refreshed === false) throw new Error("节点或详情未能刷新");
      if (ingressOutcome) {
        showStatus(ingressOutcome.message, ingressOutcome.error, ingressOutcome.state);
      } else {
        showStatus(updating ? "已更新应用。" : "已部署应用。", false);
      }
    } catch (refreshError) {
      showStatus(`${updating ? "应用已更新" : "应用已部署"}，但列表刷新失败：${refreshError.message}`, true, "partial");
      if (sameFormContext) {
        showFormFeedback(form, "操作已完成，但页面刷新失败。请稍后刷新，无需重复提交。", "partial");
      }
    }
    return;
  }
  if (deploy.phase === "cancelled") {
    if (sameFormContext) showFormFeedback(form, "已停止部署，输入已保留。", "cancelled");
    showStatus("已停止部署。", false, "cancelled");
    return;
  }
  const message = deploy.error || deploy.message || "部署失败";
  if (sameFormContext) showFormFeedback(form, message);
  showStatus(message, true);
};
const pollDeploy = async () => {
  const watch = deployWatch;
  if (!watch || !watch.accepted || deployTerminalPhase(watch.phase)) return;
  if (deployPollInFlight) return;
  deployPollTimer = 0;
  if (document.hidden) return;
  deployPollInFlight = true;
  try {
    const payload = await sendPluginJSON("api/deploy-jobs", { action: "status", id: watch.id, agent_id: watch.agent_id });
    if (deployWatch !== watch || deployTerminalPhase(watch.phase)) return;
    deployFailures = 0;
    const deploy = payload.deploy || {};
    watch.phase = deploy.phase;
    renderDeployProgress(deploy);
    if (deployTerminalPhase(deploy.phase)) {
      await finishDeployWatch(deploy, watch.updating, watch);
      return;
    }
  } catch (error) {
    if (deployWatch !== watch || deployTerminalPhase(watch.phase)) return;
    deployFailures += 1;
    if (deployProgressPhase) {
      deployProgressPhase.textContent = deployFailures >= 3
        ? "暂时读不到进度。部署可能仍在节点上继续。"
        : `正在重试读取进度… ${error.message || ""}`.trim();
    }
    if (deployFailures >= 3) {
      if (deployProgressClose) deployProgressClose.hidden = false;
      releaseDeployBusy(watch);
    }
  } finally {
    deployPollInFlight = false;
  }
  if (deployWatch === watch && !deployTerminalPhase(watch.phase)) {
    scheduleDeployPoll();
  }
};
if (deployProgress) {
  deployProgress.addEventListener("cancel", (event) => {
    event.preventDefault();
    if (deployWatch && !deployWatch.accepted && !deployTerminalPhase(deployWatch.phase)) return;
    hideDeployDialog();
  });
  deployProgressHide?.addEventListener("click", hideDeployDialog);
  deployProgressClose?.addEventListener("click", () => {
    if (deployWatch && !deployTerminalPhase(deployWatch.phase)) {
      hideDeployDialog();
      return;
    }
    deployProgress.close();
  });
  deployProgressCancel?.addEventListener("click", async () => {
    const watch = deployWatch;
    if (!watch || deployTerminalPhase(watch.phase)) return;
    deployProgressCancel.disabled = true;
    try {
      const payload = await sendPluginJSON("api/deploy-jobs", { action: "cancel", id: watch.id, agent_id: watch.agent_id });
      if (deployWatch !== watch || deployTerminalPhase(watch.phase)) return;
      await finishDeployWatch(payload.deploy || { phase: "cancelled", message: "已停止这次部署。" }, watch.updating, watch);
    } catch (error) {
      if (deployWatch === watch && deployProgressPhase) deployProgressPhase.textContent = error.message;
    } finally {
      deployProgressCancel.disabled = false;
    }
  });
  statusNode?.addEventListener("click", () => {
    if (statusNode.dataset.deploy === "active") showDeployDialog();
  });
  document.addEventListener("visibilitychange", () => {
    if (!deployWatch || deployTerminalPhase(deployWatch.phase)) return;
    if (document.hidden) {
      clearTimeout(deployPollTimer);
      deployPollTimer = 0;
      return;
    }
    if (deployProgressMeta) deployProgressMeta.textContent = deployElapsed();
    if (deployWatch.accepted && !deployPollTimer && !deployPollInFlight) {
      scheduleDeployPoll(300);
    }
  });
}
const submitCompose = async (form, updating) => {
  if (busy || (updating && !detailApp)) return;
  clearFormFieldFeedback(form);
  const invalidFields = Array.from(form.elements).filter((field) => field.willValidate && (!field.checkValidity() || (field.required && !field.value.trim())));
  if (invalidFields.length) {
    invalidFields.forEach((field) => showFieldFeedback(field, fieldErrorMessage(field)));
    showFormFeedback(form, invalidFields.length === 1 ? fieldErrorMessage(invalidFields[0]) : "请补全标出的必填字段后再提交。");
    invalidFields[0].focus();
    return;
  }
  const data = new FormData(form);
  const usingCreateSelect = !updating && createAgentWrap && !createAgentWrap.hidden && createAgentSelect;
  const targetAgentID = updating
    ? effectiveAgentIDFor(detailApp)
    : (usingCreateSelect ? String(createAgentSelect.value || "").trim() : selectedAgentID);
  const nextApp = {
    id: updating ? detailApp.id : String(data.get("id") || "").trim(),
    agent_id: targetAgentID,
    compose: String(data.get("compose") || ""),
    env: String(data.get("env") || ""),
    auto_update: data.get("auto_update") === "on",
  };
  if (deployWatch && !deployTerminalPhase(deployWatch.phase)) {
    if (nextApp.id === deployWatch.id && nextApp.agent_id === deployWatch.agent_id) {
      showDeployDialog();
      return;
    }
    const activeMsg = `应用 ${deployWatch.id} 正在部署中，请等待当前部署完成或先停止后再部署其他应用。`;
    showFormFeedback(form, activeMsg);
    showStatus(activeMsg, true);
    showDeployDialog();
    return;
  }
  if (!updating && cloneSourceID) {
    if (nextApp.id === cloneSourceID) {
      const msg = "克隆应用必须输入与原应用不同的新应用 ID。";
      if (idInput) showFieldFeedback(idInput, msg);
      showFormFeedback(form, msg);
      idInput?.focus();
      return;
    }
    if (lastApps.some((item) => item && item.id === nextApp.id)) {
      const msg = `应用 ID「${nextApp.id}」已存在，请填写新的应用 ID。`;
      if (idInput) showFieldFeedback(idInput, msg);
      showFormFeedback(form, msg);
      idInput?.focus();
      return;
    }
  }
  const scope = updating ? "compose" : "create";
  setBusy(true, false);
  let submitOwnsBusy = true;
  showFormFeedback(form, updating ? "正在保存 Compose…" : "正在部署应用…", "running");
  let currentWatch = null;
  try {
    let targetReady = false;
    if (updating) {
      targetReady = isAppNodeReady(detailApp);
    } else if (usingCreateSelect) {
      const agent = agentByID(targetAgentID);
      if (targetAgentID && isAgentOnline(agent)) {
        let engine = cachedEngine(targetAgentID);
        if (!engine) {
          engine = (!isFleetMode() && targetAgentID === selectedAgentID && engineReady)
            ? { ready: true }
            : await probeEngine(targetAgentID);
        }
        targetReady = engine?.ready === true;
      }
    } else {
      targetReady = Boolean(selectedAgentID && agentOnline && engineReady);
    }
    if (!targetAgentID || !targetReady) {
      showFormFeedback(form, "当前节点无法部署，请检查节点状态。");
      submitOwnsBusy = false;
      setBusy(false);
      return;
    }
    const previewed = await sendPluginJSON("api/apps/preview", {
      id: nextApp.id,
      agent_id: nextApp.agent_id,
      compose: nextApp.compose,
      env: nextApp.env,
    });
    renderPreflight(scope, { yamlError: previewed.yaml_error || null, portConflicts: previewed.port_conflicts || [] });
    if (Array.isArray(previewed.variables) && envEditors[scope]) {
      envEditors[scope].renderVariables(previewed.variables);
    }
    if (updating && !(await confirmComposeDiff(detailApp, nextApp))) {
      showFormFeedback(form, "已取消，输入已保留。", "cancelled");
      submitOwnsBusy = false;
      setBusy(false);
      return;
    }
    if (!(await confirmComposeRisk(previewed.preview, nextApp))) {
      showFormFeedback(form, "已取消，输入已保留。", "cancelled");
      submitOwnsBusy = false;
      setBusy(false);
      return;
    }
    const payload = { ...nextApp };
    if (previewed.preview?.digest) payload.confirm = previewed.preview.digest;
    const pendingIngress = !updating && typeof readOneStopIngressIntent === "function" ? readOneStopIngressIntent() : null;
    stopDeployWatch();
    currentWatch = { ...payload, updating, form, phase: "preparing", pendingIngress, ownsBusy: true };
    submitOwnsBusy = false;
    deployWatch = currentWatch;
    deployStartedAt = Date.now();
    deployFailures = 0;
    deployMinimized = false;
    renderDeployProgress({ phase: "preparing", message: "正在连接节点…", logs: "" });
    showDeployDialog();
    const started = await sendPluginJSON("api/deploy-jobs", payload);
    if (deployWatch !== currentWatch) return;
    currentWatch.accepted = true;
    const deploy = started.deploy || { phase: "succeeded", message: "部署完成。", logs: started.error || "" };
    currentWatch.phase = deploy.phase;
    renderDeployProgress(deploy);
    if (deployTerminalPhase(deploy.phase)) {
      await finishDeployWatch(deploy, updating, currentWatch);
      return;
    }
    scheduleDeployPoll(1000);
  } catch (error) {
    if (currentWatch && deployWatch !== currentWatch) {
      releaseDeployBusy(currentWatch);
      return;
    }
    if (error.yamlError || (Array.isArray(error.portConflicts) && error.portConflicts.length)) {
      renderPreflight(scope, { yamlError: error.yamlError || null, portConflicts: error.portConflicts || [] });
    }
    showFormFeedback(form, error.message);
    showStatus(error.message, true);
    if (currentWatch && deployWatch === currentWatch) {
      if (!deployTerminalPhase(currentWatch.phase)) currentWatch.phase = "failed";
      stopDeployWatch();
      if (deployProgressPhase) deployProgressPhase.textContent = error.message;
      if (deployProgressHide) deployProgressHide.hidden = true;
      if (deployProgressCancel) deployProgressCancel.hidden = true;
      if (deployProgressClose) deployProgressClose.hidden = false;
      releaseDeployBusy(currentWatch);
    } else if (submitOwnsBusy) {
      submitOwnsBusy = false;
      setBusy(false);
    }
  }
};
[ [composeForm, true], [createForm, false] ].forEach(([form, updating]) => {
  form.noValidate = true;
  form.addEventListener("submit", (event) => { event.preventDefault(); submitCompose(form, updating); });
  form.addEventListener("input", (event) => {
    const field = event.target;
    if (field.form === form && field.getAttribute("aria-invalid") === "true") clearFieldFeedback(field);
  });
});
document.addEventListener("keydown", (event) => {
  if (!(event.ctrlKey || event.metaKey) || event.altKey || event.isComposing) return;
  if (event.key !== "s" && event.key !== "S") return;
  const filesEditor = document.querySelector("#files-editor");
  const filesTextPane = document.querySelector("#files-text-pane");
  if (filesEditor && !filesEditor.hidden && (!filesTextPane || !filesTextPane.hidden)) {
    event.preventDefault();
    if (!busy) document.querySelector("#files-save")?.click();
    return;
  }
  if (createPanel && !createPanel.hidden) {
    event.preventDefault();
    if (!busy) createForm?.requestSubmit();
    return;
  }
  if (view === "detail" && detailSection === "compose" && composeForm) {
    event.preventDefault();
    if (!busy) composeForm.requestSubmit();
  }
});

// ============================================================================
// v0.5.0 Console Workbench Orchestration (R2–R12)
// ============================================================================
const primaryNavBar = document.querySelector("#primary-nav-bar");
const primaryNav = document.querySelector("#primary-nav");
const primaryNavActivityBadge = document.querySelector("#primary-nav-activity-badge");
const workspaceFreshnessEl = document.querySelector("#workspace-freshness");
const sectionResourcesEl = document.querySelector("#section-resources");
const sectionActivityEl = document.querySelector("#section-activity");
const taskDockEl = document.querySelector("#task-dock");
const appGroupFilter = document.querySelector("#app-group-filter");
const appSortSelect = document.querySelector("#app-sort");
const viewModeSwitch = document.querySelector("#view-mode-switch");
const appTableWrap = document.querySelector("#app-table-wrap");
const appTableBody = document.querySelector("#app-table-body");

const inspectDialog = document.querySelector("#inspect-dialog");
const inspectContext = document.querySelector("#inspect-context");
const inspectBody = document.querySelector("#inspect-body");
const inspectClose = document.querySelector("#inspect-close");
const inspectDone = document.querySelector("#inspect-done");

const appMetaDialog = document.querySelector("#app-meta-dialog");
const appMetaForm = document.querySelector("#app-meta-form");
const appMetaFeedback = document.querySelector("#app-meta-feedback");
const appMetaClose = document.querySelector("#app-meta-close");
const appMetaCancel = document.querySelector("#app-meta-cancel");
let editingMetaApp = null;

const saveTemplateDialog = document.querySelector("#save-template-dialog");
const saveTemplateForm = document.querySelector("#save-template-form");
const saveTemplateFeedback = document.querySelector("#save-template-feedback");
const saveTemplateClose = document.querySelector("#save-template-close");
const saveTemplateCancel = document.querySelector("#save-template-cancel");
let saveTemplateSource = { compose: "", env: "" };
let customTemplatesCache = [];
let customTemplatesLoaded = false;

const ingressRetryBanner = document.querySelector("#ingress-retry-banner");
const ingressRetryCopy = document.querySelector("#ingress-retry-copy");
const ingressRetryBtn = document.querySelector("#ingress-retry-btn");
const ingressOpenTabBtn = document.querySelector("#ingress-open-tab");
const ingressRetryDismiss = document.querySelector("#ingress-retry-dismiss");
let failedIngressContext = null;

const createUnmanagedBanner = document.querySelector("#create-unmanaged-banner");
const createUnmanagedWarnings = document.querySelector("#create-unmanaged-warnings");
const createUnmanagedStopBtn = document.querySelector("#create-unmanaged-stop");
const createUnmanagedStopStatus = document.querySelector("#create-unmanaged-stop-status");
let activeUnmanagedImport = null;

const VIEW_MODE_KEY = "nre.docker-app.view_mode";
let appViewMode = (() => {
  try {
    return localStorage.getItem(VIEW_MODE_KEY) === "table" ? "table" : "cards";
  } catch (_err) {
    return "cards";
  }
})();
let appSortMode = "attention";
let appSortDir = "asc";
let primarySection = "apps";
const sectionFreshness = {
  apps: null,
  resources: null,
  automation: null,
  activity: null,
};
let appStatsMap = new Map(); // key: `${agentID}/${appID}` -> AppStatsSnapshot
let nodeStatsStatus = new Map(); // key: agentID -> { available: boolean, supported: boolean, unsupportedReason: string, error: string }
let statsInFlight = false;
let statsAbortController = null;
let statsRequestSeq = 0;
let statsActiveTarget = "";

function renderWorkspaceFreshness() {
  if (!workspaceFreshnessEl) return;
  const entry = sectionFreshness[primarySection] || null;
  if (!entry || !entry.observedAt) {
    workspaceFreshnessEl.hidden = true;
    workspaceFreshnessEl.textContent = "";
    delete workspaceFreshnessEl.dataset.stale;
    return;
  }
  const timeText = formatCompactTime(entry.observedAt, { timeOnly: true, seconds: true });
  const tags = [];
  if (entry.stale) tags.push("缓存快照");
  if (entry.refreshing) tags.push("后台刷新中…");
  workspaceFreshnessEl.textContent = tags.length ? `上次同步 ${timeText} · ${tags.join(" · ")}` : `上次同步 ${timeText}`;
  workspaceFreshnessEl.dataset.stale = String(Boolean(entry.stale));
  workspaceFreshnessEl.hidden = false;
}

function updateWorkspaceFreshness(observedAt = null, staleOrOptions = false) {
  const opts = (staleOrOptions && typeof staleOrOptions === "object")
    ? staleOrOptions
    : { stale: Boolean(staleOrOptions) };
  const targetSection = opts.section || "apps";
  if (opts.clear) {
    sectionFreshness[targetSection] = null;
  } else {
    sectionFreshness[targetSection] = {
      observedAt: observedAt || new Date(),
      stale: Boolean(opts.stale),
      refreshing: Boolean(opts.refreshing),
    };
  }
  renderWorkspaceFreshness();
}

function syncTabScrollCues(navEl) {
  if (!navEl) return;
  const maxScroll = navEl.scrollWidth - navEl.clientWidth;
  if (maxScroll <= 2) {
    navEl.dataset.scrollLeft = "false";
    navEl.dataset.scrollRight = "false";
    return;
  }
  navEl.dataset.scrollLeft = String(navEl.scrollLeft > 4);
  navEl.dataset.scrollRight = String(navEl.scrollLeft < maxScroll - 4);
}

const bindScrollableTabNavs = () => {
  const navs = [
    primaryNav,
    backupCenterTabs,
    document.querySelector("#resources-tabs"),
    detailNav,
  ].filter(Boolean);
  navs.forEach((nav) => {
    nav.addEventListener("scroll", () => syncTabScrollCues(nav), { passive: true });
    syncTabScrollCues(nav);
  });
  window.addEventListener("resize", () => {
    navs.forEach((nav) => syncTabScrollCues(nav));
  }, { passive: true });
};
bindScrollableTabNavs();

function appStatsFor(app) {
  if (!app) return null;
  const key = `${app.agent_id || selectedAgentID || ""}/${app.id}`;
  return appStatsMap.get(key) || appStatsMap.get(`/${app.id}`) || null;
}

function appAggregateStats(app) {
  const snap = appStatsFor(app);
  if (!snap || !Array.isArray(snap.services) || !snap.services.length) return null;
  const avail = snap.services.filter((s) => s && s.available);
  if (!avail.length) return null;
  let cpu = 0;
  let memBytes = 0;
  let memLimit = 0;
  avail.forEach((s) => {
    cpu += Number(s.cpu_percent || 0);
    memBytes += Number(s.mem_usage_bytes || 0);
    memLimit += Number(s.mem_limit_bytes || 0);
  });
  const memPct = memLimit > 0 ? Math.min(100, (memBytes / memLimit) * 100) : Math.max(...avail.map((s) => Number(s.mem_percent || 0)), 0);
  return { cpu, memBytes, memLimit, memPct };
}

function buildMicroBar(label, pct, text) {
  const wrap = document.createElement("span");
  wrap.className = "micro-stat";
  const lbl = document.createElement("span");
  lbl.className = "micro-stat__label";
  lbl.textContent = label;
  const bar = document.createElement("span");
  bar.className = "micro-stat__bar";
  const fill = document.createElement("span");
  fill.className = "micro-stat__fill";
  const clamped = Math.max(0, Math.min(100, Number(pct || 0)));
  // Keep a minimal hairline indicator when active (> 0) so small values stay legible.
  fill.style.width = `${clamped > 0 && clamped < 4 ? 4 : clamped}%`;
  if (clamped >= 85) fill.dataset.level = "danger";
  else if (clamped >= 65) fill.dataset.level = "warn";
  bar.append(fill);
  const val = document.createElement("span");
  val.className = "micro-stat__value";
  val.textContent = text;
  wrap.append(lbl, bar, val);
  return wrap;
}

function renderAppMicroStats(host, app) {
  if (!host) return;
  host.replaceChildren();
  const agg = appAggregateStats(app);
  if (!agg) {
    const agentKey = app.agent_id || selectedAgentID || "";
    const nodeStatus = nodeStatsStatus.get(agentKey);
    if (app.status === "运行中" && (!isAppNodeReady(app) || nodeStatus?.available === false)) {
      if (nodeStatus && nodeStatus.supported === false) {
        const na = document.createElement("span");
        na.className = "micro-stat--na micro-stat-pill";
        na.textContent = "节点暂不支持实时指标";
        na.title = nodeStatus.error || "当前节点 Agent 版本较旧，升级 Agent 后可查看容器 CPU/内存指标。";
        host.append(na);
        host.hidden = false;
        return;
      }
      const btn = document.createElement("button");
      btn.type = "button";
      btn.className = "micro-stat--na micro-stat-pill micro-stat-pill--retry";
      btn.append(iconNode("refresh"), document.createTextNode("指标暂不可用 · 重试"));
      btn.title = nodeStatus?.error || "获取容器资源指标失败，点击重试";
      btn.addEventListener("click", (event) => {
        event.stopPropagation();
        void hydrateAppStats(true);
      });
      host.append(btn);
      host.hidden = false;
      return;
    }
    host.hidden = true;
    return;
  }
  const keyPrefix = `${app.agent_id || selectedAgentID || ""}/${app.id}`;
  const cpuBar = buildMicroBar("CPU", agg.cpu, `${agg.cpu.toFixed(1)}%`);
  const memBar = buildMicroBar("MEM", agg.memPct, agg.memBytes > 0 ? formatFileSize(agg.memBytes) : `${agg.memPct.toFixed(1)}%`);
  if (statsRing && window.DockerAppUX) {
    const cpuSamples = statsRing.get(`${keyPrefix}:cpu`);
    if (cpuSamples.length) {
      const sp = document.createElement("span");
      sp.className = "micro-stat__spark";
      sp.innerHTML = window.DockerAppUX.renderSparklineSVG(cpuSamples, { width: 44, height: 14, tone: agg.cpu >= 80 ? "danger" : (agg.cpu >= 50 ? "warning" : "primary"), minPeak: 15 });
      cpuBar.append(sp);
    }
    const memSamples = statsRing.get(`${keyPrefix}:mem`);
    if (memSamples.length) {
      const sp = document.createElement("span");
      sp.className = "micro-stat__spark";
      sp.innerHTML = window.DockerAppUX.renderSparklineSVG(memSamples, { width: 44, height: 14, tone: agg.memPct >= 80 ? "danger" : (agg.memPct >= 50 ? "warning" : "accent"), minPeak: 64 });
      memBar.append(sp);
    }
  }
  host.append(cpuBar, memBar);
  host.hidden = false;
}

function renderServiceStatsRow(app, serviceName) {
  const snap = appStatsFor(app);
  const stat = snap?.services?.find((s) => s && s.service === serviceName) || null;
  const row = document.createElement("div");
  row.className = "overview-service-stats";
  if (!stat || !stat.available) {
    const agentKey = app?.agent_id || selectedAgentID || "";
    const nodeStatus = nodeStatsStatus.get(agentKey);
    const na = document.createElement("span");
    na.className = "micro-stat--na";
    na.textContent = nodeStatus?.supported === false ? "节点 Agent 暂不支持实时指标" : "暂无实时指标";
    if (nodeStatus?.error) na.title = nodeStatus.error;
    row.append(na);
    if (nodeStatus && nodeStatus.supported !== false && isAppNodeReady(app)) {
      const retry = document.createElement("button");
      retry.type = "button";
      retry.className = "ui-btn ui-btn--ghost ui-btn--sm overview-stats-retry";
      retry.append(iconNode("refresh"), document.createTextNode("重试获取"));
      retry.addEventListener("click", () => void hydrateAppStats(true));
      row.append(retry);
    }
    return row;
  }
  const memText = stat.mem_usage || (stat.mem_usage_bytes ? formatFileSize(stat.mem_usage_bytes) : `${(stat.mem_percent || 0).toFixed(1)}%`);
  row.append(
    buildMicroBar("CPU", stat.cpu_percent, `${Number(stat.cpu_percent || 0).toFixed(1)}%`),
    buildMicroBar("MEM", stat.mem_percent, memText),
  );
  const ioChips = [
    stat.net_io ? ["Net", stat.net_io] : null,
    stat.block_io ? ["Block", stat.block_io] : null,
    stat.pids > 0 ? ["PIDs", String(stat.pids)] : null,
  ].filter(Boolean);
  ioChips.forEach(([k, v]) => {
    const chip = document.createElement("span");
    chip.className = "overview-stat-chip";
    const keyEl = document.createElement("span");
    keyEl.className = "overview-stat-chip__k";
    keyEl.textContent = k;
    const valEl = document.createElement("span");
    valEl.className = "overview-stat-chip__v";
    valEl.textContent = v;
    chip.append(keyEl, valEl);
    row.append(chip);
  });
  return row;
}

function clearStatsForAgent(agentID) {
  const prefix = `${agentID}/`;
  for (const key of Array.from(appStatsMap.keys())) {
    if (key.startsWith(prefix)) {
      appStatsMap.delete(key);
      const appID = key.slice(prefix.length);
      if (appID) {
        const owner = lastApps.find((a) => a && a.id === appID);
        if (!owner || !owner.agent_id || owner.agent_id === agentID) {
          appStatsMap.delete(`/${appID}`);
        }
      }
    }
  }
}

function patchVisibleStatsUI() {
  listNode?.querySelectorAll(".app-card").forEach((card) => {
    const app = lastApps.find((a) => a && a.id === card.dataset.id);
    const slot = card.querySelector("[data-app-stats]");
    if (app && slot) renderAppMicroStats(slot, app);
  });
  if (appViewMode === "table") renderAppsTable(lastApps);
  if (view === "detail" && detailSection === "overview" && detailApp) {
    renderOverview(detailApp);
  }
}

async function hydrateAppStats(forceRefresh = false) {
  if (document.visibilityState === "hidden") return;
  if (primarySection !== "apps") return;
  const targetKey = !isFleetMode() && selectedAgentID ? `agent:${selectedAgentID}` : "fleet";
  if (statsInFlight && !forceRefresh && statsActiveTarget === targetKey) return;
  if (statsAbortController) statsAbortController.abort();
  const controller = new AbortController();
  statsAbortController = controller;
  statsInFlight = true;
  statsActiveTarget = targetKey;
  const reqSeq = ++statsRequestSeq;
  const queriedAgents = !isFleetMode() && selectedAgentID
    ? [selectedAgentID]
    : Array.from(new Set(lastApps.map((a) => a?.agent_id).filter(Boolean)));
  try {
    const qs = new URLSearchParams();
    if (!isFleetMode() && selectedAgentID) qs.set("agent_id", selectedAgentID);
    if (forceRefresh) qs.set("refresh", "1");
    const path = `api/apps/stats${qs.toString() ? `?${qs.toString()}` : ""}`;
    const payload = await panelJSON(path, { signal: controller.signal });
    if (reqSeq !== statsRequestSeq) return;
    const statsObj = payload.stats || {};
    const refreshedAgents = new Set([...queriedAgents, ...Object.keys(statsObj)]);
    refreshedAgents.forEach((agentID) => clearStatsForAgent(agentID));
    Object.entries(statsObj).forEach(([agentID, nodeSnap]) => {
      const supported = nodeSnap ? nodeSnap.supported !== false : true;
      const available = Boolean(nodeSnap && nodeSnap.available !== false && supported && !nodeSnap.error);
      nodeStatsStatus.set(agentID, {
        available,
        supported,
        unsupportedReason: nodeSnap?.unsupported_reason || "",
        error: nodeSnap?.error || "",
      });
      if (!nodeSnap || !nodeSnap.apps) return;
      Object.entries(nodeSnap.apps).forEach(([appID, appSnap]) => {
        appStatsMap.set(`${agentID}/${appID}`, appSnap);
        appStatsMap.set(`/${appID}`, appSnap);
        if (statsRing && appSnap && Array.isArray(appSnap.services)) {
          let cpuSum = 0;
          let memMB = 0;
          appSnap.services.forEach((svc) => {
            if (!svc || !svc.available) return;
            cpuSum += Number(svc.cpu_percent || 0);
            memMB += Number(svc.mem_usage_bytes || 0) / (1024 * 1024);
          });
          statsRing.push(`${agentID}/${appID}:cpu`, cpuSum);
          statsRing.push(`${agentID}/${appID}:mem`, memMB);
        }
      });
    });
    if (statsRing && lastApps.length) {
      let totalCpu = 0;
      let totalMemMB = 0;
      lastApps.forEach((a) => {
        const agg = appAggregateStats(a);
        if (!agg) return;
        totalCpu += Number(agg.cpu || 0);
        totalMemMB += Number(agg.memBytes || 0) / (1024 * 1024);
      });
      statsRing.push(`node:${targetKey}:cpu`, totalCpu);
      statsRing.push(`node:${targetKey}:mem`, totalMemMB);
    }
    patchVisibleStatsUI();
    if (typeof renderNodeHealthStrip === "function") renderNodeHealthStrip(lastApps);
  } catch (err) {
    if (reqSeq !== statsRequestSeq) return;
    if (!isAbortError(err)) {
      queriedAgents.forEach((agentID) => {
        clearStatsForAgent(agentID);
        nodeStatsStatus.set(agentID, {
          available: false,
          supported: true,
          unsupportedReason: "",
          error: err?.message || "获取容器资源指标失败",
        });
      });
      patchVisibleStatsUI();
    }
  } finally {
    if (reqSeq === statsRequestSeq) {
      statsInFlight = false;
      statsAbortController = null;
      statsActiveTarget = "";
    }
  }
}

async function runSingleServiceAction(app, serviceName, action) {
  if (!app || !serviceName) return;
  const labels = { start: "启动", stop: "停止", restart: "重启", recreate: "重建" };
  const label = labels[action] || action;
  if (action === "recreate") {
    const confirmed = await askConfirm({
      title: "重建服务容器",
      body: `确定要重建服务「${serviceName}」的容器吗？重建期间该服务将短暂中断，已挂载卷数据会保留。`,
      confirm: "确认重建",
      cancel: "取消",
      danger: true,
    });
    if (!confirmed) return;
  }
  try {
    showStatus(`正在${label}服务 ${serviceName}…`, false, "running");
    const payload = await sendPluginJSON(`api/apps/${encodeURIComponent(app.id)}/service-action`, {
      service: serviceName,
      action,
    });
    if (payload.service_action && payload.service_action.supported === false) {
      showStatus("目标节点 Agent 版本较旧，暂不支持此能力，请升级 Agent。", true);
      return;
    }
    showStatus(`服务 ${serviceName} 已执行${label}。`, false);
    pendingForceRefresh = true;
    await renderWorkspace().catch(() => {});
  } catch (err) {
    showStatus(err.message || `服务 ${serviceName} ${label}失败`, true);
  }
}

function renderServiceLifecycleBar(app, service, nodeOperable) {
  const bar = document.createElement("div");
  bar.className = "overview-service-lifecycle";
  const disabled = isFleetMode() && !nodeOperable;
  const rawState = String(service?.runtime_state || "").trim().toLowerCase();
  const probeUnavailable = appRuntimeUnavailable(app);

  let controls;
  if (!probeUnavailable && (rawState === "running" || rawState === "starting" || rawState === "restarting" || rawState === "unhealthy")) {
    controls = [
      { action: "restart", label: "重启", icon: "refresh", cls: "ui-btn ui-btn--secondary ui-btn--sm" },
      { action: "stop", label: "停止", icon: "stop", cls: "ui-btn ui-btn--danger-soft ui-btn--sm" },
      { action: "recreate", label: "重建", icon: "layers", cls: "ui-btn ui-btn--ghost ui-btn--sm" },
    ];
  } else if (!probeUnavailable && (rawState === "exited" || rawState === "dead" || rawState === "created" || rawState === "missing" || rawState === "paused")) {
    controls = [
      { action: "start", label: "启动", icon: "play", cls: "ui-btn ui-btn--secondary ui-btn--sm overview-service-btn--start" },
      { action: "recreate", label: "重建", icon: "layers", cls: "ui-btn ui-btn--ghost ui-btn--sm" },
    ];
  } else {
    controls = [
      { action: "start", label: "启动", icon: "play", cls: "ui-btn ui-btn--secondary ui-btn--sm" },
      { action: "restart", label: "重启", icon: "refresh", cls: "ui-btn ui-btn--secondary ui-btn--sm" },
      { action: "stop", label: "停止", icon: "stop", cls: "ui-btn ui-btn--danger-soft ui-btn--sm" },
      { action: "recreate", label: "重建", icon: "layers", cls: "ui-btn ui-btn--ghost ui-btn--sm" },
    ];
  }

  controls.forEach(({ action, label, icon, cls }) => {
    const btn = document.createElement("button");
    btn.type = "button";
    btn.className = cls;
    btn.dataset.serviceAction = action;
    btn.dataset.serviceName = service.name;
    btn.append(iconNode(icon), document.createTextNode(label));
    btn.disabled = disabled;
    btn.addEventListener("click", () => runSingleServiceAction(app, service.name, action));
    bar.append(btn);
  });

  return bar;
}

async function openInspectDrawer(app, serviceName) {
  if (!inspectDialog || !inspectBody || !app) return;
  if (inspectContext) inspectContext.textContent = `${app.meta?.display_name || app.id} / ${serviceName}`;
  inspectBody.replaceChildren();
  const loading = document.createElement("p");
  loading.className = "hint";
  loading.textContent = "加载中…";
  inspectBody.append(loading);
  inspectDialog.hidden = false;
  openDialog(inspectDialog, inspectClose || inspectDone);

  const makeCopyBtn = (label, value) => {
    const copyBtn = document.createElement("button");
    copyBtn.type = "button";
    copyBtn.className = "ui-btn ui-btn--ghost ui-btn--icon ui-btn--sm inspect-copy-btn";
    copyBtn.setAttribute("aria-label", `复制${label}`);
    copyBtn.title = `复制${label}`;
    copyBtn.append(iconNode("copy"));
    copyBtn.addEventListener("click", async () => {
      if (await copyText(value)) showStatus(`已复制${label}`, false);
    });
    return copyBtn;
  };

  try {
    const payload = await panelJSON(`api/apps/${encodeURIComponent(app.id)}/inspect?service=${encodeURIComponent(serviceName)}`);
    const res = payload.inspect || { supported: false, containers: [] };
    inspectBody.replaceChildren();

    const secBanner = document.createElement("div");
    secBanner.className = "inspect-security-banner";
    secBanner.append(iconNode("shield"), document.createTextNode("环境变量键名仅展示，明文值已由 Agent 代理层剥离，绝不回传控制面或浏览器。"));
    inspectBody.append(secBanner);

    if (res.supported === false) {
      const hint = document.createElement("p");
      hint.className = "overview-runtime-notice";
      hint.dataset.tone = "warning";
      hint.textContent = "目标节点暂不支持容器详情（Inspect），请升级 Agent。";
      inspectBody.append(hint);
      return;
    }

    const containers = Array.isArray(res.containers) ? res.containers : [];
    if (!containers.length) {
      const empty = document.createElement("p");
      empty.className = "hint";
      empty.textContent = "没有找到该服务的运行容器。";
      inspectBody.append(empty);
      return;
    }

    containers.forEach((c) => {
      const card = document.createElement("section");
      card.className = "inspect-container-card";

      const head = document.createElement("div");
      head.className = "inspect-container-head";
      const title = document.createElement("strong");
      title.textContent = c.name || c.id;
      const badges = document.createElement("div");
      const stBadge = document.createElement("span");
      stBadge.className = c.state === "running" ? "ui-badge ui-badge--success" : "ui-badge ui-badge--warning";
      stBadge.textContent = c.status || c.state || "unknown";
      badges.append(stBadge);
      if (c.oom_killed) {
        const oom = document.createElement("span");
        oom.className = "ui-badge ui-badge--danger";
        oom.textContent = "OOMKilled";
        badges.append(" ", oom);
      }
      if (c.health) {
        const hb = document.createElement("span");
        hb.className = c.health === "healthy" ? "ui-badge ui-badge--success" : "ui-badge ui-badge--warning";
        hb.textContent = c.health;
        badges.append(" ", hb);
      }
      head.append(title, badges);
      card.append(head);

      const kv = document.createElement("dl");
      kv.className = "inspect-kv-grid";
      const addKV = (k, v, { mono = false, copyValue = "", wide = false } = {}) => {
        if (v === undefined || v === null || v === "") return;
        const item = document.createElement("div");
        item.className = wide ? "inspect-kv-item inspect-kv-item--wide" : "inspect-kv-item";
        const dt = document.createElement("dt");
        dt.textContent = k;
        const dd = document.createElement("dd");
        if (mono) dd.className = "inspect-kv-mono";
        const valSpan = document.createElement("span");
        valSpan.textContent = String(v);
        dd.append(valSpan);
        if (copyValue) dd.append(makeCopyBtn(k, copyValue));
        item.append(dt, dd);
        kv.append(item);
      };
      addKV("容器 ID", String(c.id || "").slice(0, 12), { mono: true, copyValue: String(c.id || "") });
      addKV("镜像", c.image, { mono: true, copyValue: String(c.image || "") });
      addKV("镜像摘要", String(c.image_id || "").slice(0, 24), { mono: true, copyValue: String(c.image_id || "") });
      addKV("启动时间", c.started_at ? formatCompactTime(c.started_at, { seconds: true }) : "");
      addKV("重启策略", c.restart_policy);
      addKV("重启次数", String(c.restart_count ?? 0));
      addKV("退出码", String(c.exit_code ?? 0));
      addKV("工作目录", c.working_dir, { mono: true, copyValue: String(c.working_dir || "") });
      addKV("运行用户", c.user, { mono: true });
      const cmdText = [...(c.entrypoint || []), ...(c.cmd || [])].join(" ").trim();
      addKV("启动命令", cmdText, { mono: true, wide: true, copyValue: cmdText });
      if (c.memory_limit > 0) addKV("内存上限", formatFileSize(c.memory_limit));
      if (c.nano_cpus > 0) addKV("CPU 配额", `${(c.nano_cpus / 1e9).toFixed(2)} CPU`);
      card.append(kv);

      // Port Mappings (structured rows + copy)
      if (Array.isArray(c.ports) && c.ports.length) {
        const h = document.createElement("h4");
        h.className = "inspect-subhead";
        h.textContent = "端口映射";
        card.append(h);
        const ul = document.createElement("ul");
        ul.className = "inspect-struct-list";
        c.ports.forEach((p) => {
          const li = document.createElement("li");
          li.className = "inspect-struct-row";
          const main = document.createElement("div");
          main.className = "inspect-struct-main";
          const protoTag = document.createElement("span");
          protoTag.className = "inspect-struct-tag";
          protoTag.textContent = String(p.protocol || "tcp").toLowerCase();
          const containerVal = document.createElement("span");
          containerVal.className = "inspect-struct-val";
          containerVal.textContent = String(p.container_port || "—");
          const arrow = document.createElement("span");
          arrow.className = "inspect-struct-arrow";
          arrow.textContent = "→";
          const hostStr = p.host_port ? `${p.host_ip ? `${p.host_ip}:` : ""}${p.host_port}` : "未发布";
          const hostVal = document.createElement("span");
          hostVal.className = "inspect-struct-val";
          hostVal.textContent = hostStr;
          main.append(protoTag, containerVal, arrow, hostVal);
          li.append(main);
          if (p.host_port) {
            li.append(makeCopyBtn("端口映射", `${hostStr}:${p.container_port || ""}`));
          }
          ul.append(li);
        });
        card.append(ul);
      }

      // Healthcheck Log
      if (Array.isArray(c.health_log) && c.health_log.length) {
        const h = document.createElement("h4");
        h.className = "inspect-subhead";
        h.textContent = "健康检查记录";
        card.append(h);
        const ul = document.createElement("ul");
        ul.className = "unmanaged-container-list inspect-health-log";
        c.health_log.forEach((entry) => {
          const li = document.createElement("li");
          const headLine = document.createElement("div");
          headLine.className = "inspect-health-log__head";
          const timeSpan = document.createElement("span");
          const startStr = entry.start ? formatCompactTime(entry.start, { seconds: true }) : "";
          const endStr = entry.end ? formatCompactTime(entry.end, { timeOnly: true, seconds: true }) : "";
          timeSpan.textContent = startStr && endStr ? `${startStr} – ${endStr}` : (startStr || endStr || "—");
          const codeBadge = document.createElement("span");
          const code = Number(entry.exit_code ?? 0);
          codeBadge.className = code === 0 ? "ui-badge ui-badge--success" : "ui-badge ui-badge--danger";
          codeBadge.textContent = `Exit ${code}`;
          headLine.append(timeSpan, " ", codeBadge);
          li.append(headLine);
          if (entry.output) {
            const out = document.createElement("pre");
            out.className = "inspect-health-log__output";
            out.textContent = String(entry.output).trim();
            li.append(out);
          }
          ul.append(li);
        });
        card.append(ul);
      }

      // Networks (structured rows + copy IP)
      if (Array.isArray(c.networks) && c.networks.length) {
        const h = document.createElement("h4");
        h.className = "inspect-subhead";
        h.textContent = "网络配置";
        card.append(h);
        const ul = document.createElement("ul");
        ul.className = "inspect-struct-list";
        c.networks.forEach((n) => {
          const li = document.createElement("li");
          li.className = "inspect-struct-row";
          const main = document.createElement("div");
          main.className = "inspect-struct-main";
          const nameTag = document.createElement("span");
          nameTag.className = "inspect-struct-tag";
          nameTag.textContent = n.name || "network";
          const ipVal = document.createElement("span");
          ipVal.className = "inspect-struct-val";
          ipVal.textContent = n.ip_address || "—";
          main.append(nameTag, ipVal);
          if (n.gateway) {
            const gwTag = document.createElement("span");
            gwTag.className = "inspect-struct-tag";
            gwTag.textContent = `网关 ${n.gateway}`;
            main.append(gwTag);
          }
          li.append(main);
          if (n.ip_address) {
            li.append(makeCopyBtn(`网络 ${n.name || ""} IP`, n.ip_address));
          }
          ul.append(li);
        });
        card.append(ul);
      }

      // Mounts (structured rows with type & rw/ro badges + copy path)
      if (Array.isArray(c.mounts) && c.mounts.length) {
        const h = document.createElement("h4");
        h.className = "inspect-subhead";
        h.textContent = "挂载点";
        card.append(h);
        const ul = document.createElement("ul");
        ul.className = "inspect-struct-list";
        c.mounts.forEach((m) => {
          const li = document.createElement("li");
          li.className = "inspect-struct-row";
          const main = document.createElement("div");
          main.className = "inspect-struct-main";
          const typeTag = document.createElement("span");
          typeTag.className = "inspect-struct-tag";
          typeTag.textContent = m.type || "bind";
          const rwTag = document.createElement("span");
          rwTag.className = "inspect-struct-tag inspect-struct-rw";
          rwTag.dataset.rw = String(Boolean(m.rw));
          rwTag.textContent = m.rw ? "rw" : "ro";
          const srcVal = document.createElement("span");
          srcVal.className = "inspect-struct-val";
          srcVal.textContent = m.source || m.name || "—";
          const arrow = document.createElement("span");
          arrow.className = "inspect-struct-arrow";
          arrow.textContent = "→";
          const dstVal = document.createElement("span");
          dstVal.className = "inspect-struct-val";
          dstVal.textContent = m.destination || "—";
          main.append(typeTag, rwTag, srcVal, arrow, dstVal);
          li.append(main);
          const mountCopy = m.destination || m.source || m.name || "";
          if (mountCopy) li.append(makeCopyBtn("挂载路径", `${m.source || m.name || ""}:${m.destination || ""}`));
          ul.append(li);
        });
        card.append(ul);
      }

      // Environment keys only (single section-level redaction notice + search filter, no per-key badge)
      const keys = Array.isArray(c.env_keys) ? c.env_keys : [];
      const envHeadRow = document.createElement("div");
      envHeadRow.className = "inspect-env-head";
      const envHead = document.createElement("h4");
      envHead.className = "inspect-subhead";
      envHead.textContent = "环境变量";
      const envMeta = document.createElement("span");
      envMeta.className = "inspect-env-meta";
      envMeta.textContent = `共 ${keys.length} 项 · 仅键名，已脱敏`;
      envHeadRow.append(envHead, envMeta);
      card.append(envHeadRow);

      let envSearchInput = null;
      if (keys.length > 0) {
        envSearchInput = document.createElement("input");
        envSearchInput.type = "search";
        envSearchInput.className = "ui-input inspect-env-search";
        envSearchInput.placeholder = "筛选环境变量键名…";
        envSearchInput.setAttribute("aria-label", "筛选环境变量键名");
        envSearchInput.autocomplete = "off";
        card.append(envSearchInput);
      }

      const envWrap = document.createElement("div");
      envWrap.className = "inspect-env-keys";
      const renderEnvKeys = (filterText = "") => {
        envWrap.replaceChildren();
        const q = String(filterText || "").trim().toLowerCase();
        const matched = q ? keys.filter((k) => String(k).toLowerCase().includes(q)) : keys;
        if (!keys.length) {
          const none = document.createElement("span");
          none.className = "hint";
          none.textContent = "—";
          envWrap.append(none);
          return;
        }
        if (!matched.length) {
          const none = document.createElement("span");
          none.className = "hint";
          none.textContent = "没有匹配的环境变量键名";
          envWrap.append(none);
          return;
        }
        matched.forEach((key) => {
          const pill = document.createElement("span");
          pill.className = "inspect-env-key";
          pill.textContent = key;
          envWrap.append(pill);
        });
      };
      renderEnvKeys("");
      if (envSearchInput) {
        envSearchInput.addEventListener("input", () => renderEnvKeys(envSearchInput.value));
      }
      card.append(envWrap);
      inspectBody.append(card);
    });
  } catch (err) {
    inspectBody.replaceChildren();
    const errP = document.createElement("p");
    errP.className = "form-feedback";
    errP.textContent = err.message || "读取容器详情失败";
    inspectBody.append(errP);
  }
}

inspectDialog?.addEventListener("close", () => { inspectDialog.hidden = true; });
inspectClose?.addEventListener("click", () => { if (inspectDialog?.open) inspectDialog.close(); });
inspectDone?.addEventListener("click", () => { if (inspectDialog?.open) inspectDialog.close(); });

function renderOverviewMetaCard(app) {
  const card = document.createElement("div");
  card.className = "overview-meta-card";
  const body = document.createElement("div");
  body.className = "overview-meta-card__body";
  const meta = app.meta || {};
  const strip = document.createElement("div");
  strip.className = "app-card-meta-strip";
  if (meta.pinned) {
    const p = document.createElement("span");
    p.className = "app-meta-chip app-meta-chip--pin";
    p.textContent = "已置顶";
    strip.append(p);
  }
  if (meta.group) {
    const g = document.createElement("span");
    g.className = "app-meta-chip app-meta-chip--group";
    g.textContent = `分组：${meta.group}`;
    strip.append(g);
  }
  (Array.isArray(meta.tags) ? meta.tags : []).forEach((t) => {
    const tb = document.createElement("span");
    tb.className = "app-meta-chip app-meta-chip--tag";
    tb.textContent = `#${t}`;
    strip.append(tb);
  });
  if (!strip.childElementCount && !meta.note) {
    const empty = document.createElement("span");
    empty.className = "hint";
    empty.textContent = "可设置展示别名、分组、标签与备注，便于在工作台中快速筛选。";
    strip.append(empty);
  }
  if (strip.childElementCount) body.append(strip);
  if (meta.note) {
    const note = document.createElement("p");
    note.className = "overview-meta-card__note";
    note.textContent = meta.note;
    body.append(note);
  }
  const editBtn = document.createElement("button");
  editBtn.type = "button";
  editBtn.id = "overview-edit-meta";
  editBtn.className = "ui-btn ui-btn--secondary ui-btn--sm";
  editBtn.append(iconNode("edit"), document.createTextNode("编辑元信息"));
  editBtn.addEventListener("click", () => openAppMetaDialog(app));
  card.append(body, editBtn);
  return card;
}

function openAppMetaDialog(app) {
  if (!appMetaDialog || !appMetaForm || !app) return;
  editingMetaApp = app;
  const meta = app.meta || {};
  document.querySelector("#app-meta-display-name").value = meta.display_name || "";
  document.querySelector("#app-meta-group").value = meta.group || "";
  const iconSelect = document.querySelector("#app-meta-icon");
  if (iconSelect) {
    if (iconSelect.options.length <= 1 && window.DockerAppCatalog?.ICON_CHOICES) {
      window.DockerAppCatalog.ICON_CHOICES.forEach((choice) => {
        const opt = document.createElement("option");
        opt.value = choice.id;
        opt.textContent = choice.label;
        iconSelect.append(opt);
      });
    }
    iconSelect.value = meta.icon || "";
  }
  document.querySelector("#app-meta-tags").value = Array.isArray(meta.tags) ? meta.tags.join(", ") : "";
  document.querySelector("#app-meta-note").value = meta.note || "";
  document.querySelector("#app-meta-pinned").checked = Boolean(meta.pinned);
  if (appMetaFeedback) { appMetaFeedback.hidden = true; appMetaFeedback.textContent = ""; }
  openDialog(appMetaDialog, document.querySelector("#app-meta-display-name"));
}

appMetaClose?.addEventListener("click", () => { if (appMetaDialog?.open) appMetaDialog.close(); });
appMetaCancel?.addEventListener("click", () => { if (appMetaDialog?.open) appMetaDialog.close(); });
appMetaForm?.addEventListener("submit", async (event) => {
  event.preventDefault();
  if (!editingMetaApp) return;
  const rawTags = String(document.querySelector("#app-meta-tags")?.value || "")
    .split(/[,，]/)
    .map((t) => t.trim())
    .filter(Boolean)
    .slice(0, 8);
  const body = {
    display_name: String(document.querySelector("#app-meta-display-name")?.value || "").trim(),
    group: String(document.querySelector("#app-meta-group")?.value || "").trim(),
    icon: String(document.querySelector("#app-meta-icon")?.value || "").trim(),
    tags: rawTags,
    note: String(document.querySelector("#app-meta-note")?.value || "").trim(),
    pinned: Boolean(document.querySelector("#app-meta-pinned")?.checked),
  };
  try {
    const payload = await sendPluginJSON(`api/apps/${encodeURIComponent(editingMetaApp.id)}/meta`, body, { method: "PUT" });
    if (payload.app_meta) {
      editingMetaApp.meta = payload.app_meta;
      const inList = lastApps.find((a) => a && a.id === editingMetaApp.id);
      if (inList) inList.meta = payload.app_meta;
      if (detailApp && detailApp.id === editingMetaApp.id) {
        detailApp.meta = payload.app_meta;
        if (detailTitle) detailTitle.textContent = detailApp.meta?.display_name || detailApp.name || detailApp.id;
        renderOverview(detailApp);
      }
      renderApps(lastApps);
    }
    if (appMetaDialog?.open) appMetaDialog.close();
    showStatus("应用元信息已保存。", false);
  } catch (err) {
    if (appMetaFeedback) {
      appMetaFeedback.textContent = err.message || "保存元信息失败";
      appMetaFeedback.hidden = false;
    }
  }
});

// ── Dual View (Card / Table), Group Filter & Multi-Sort ───────────────────
const defaultSortDirFor = (mode) => (mode === "cpu" || mode === "mem" ? "desc" : "asc");

function syncTableSortHeaders() {
  const table = document.querySelector("#app-table");
  if (!table) return;
  table.querySelectorAll("thead th[aria-sort]").forEach((th) => {
    th.setAttribute("aria-sort", "none");
  });
  table.querySelectorAll("[data-sort-col]").forEach((btn) => {
    const col = btn.dataset.sortCol;
    const active = appSortMode === col;
    btn.dataset.active = String(active);
    const ind = btn.querySelector(".app-table__sort-ind");
    if (ind) ind.textContent = active ? (appSortDir === "asc" ? "↑" : "↓") : "";
    if (active) {
      const th = btn.closest("th");
      if (th) th.setAttribute("aria-sort", appSortDir === "asc" ? "ascending" : "descending");
    }
  });
}

function sortAppsByPreference(apps) {
  const list = [...apps];
  const pinnedWeight = (a) => (a?.meta?.pinned ? 0 : 1);
  const dir = appSortDir === "desc" ? -1 : 1;
  if (appSortMode === "name") {
    return list.sort((a, b) => pinnedWeight(a) - pinnedWeight(b)
      || dir * String(a.meta?.display_name || a.name || a.id).localeCompare(String(b.meta?.display_name || b.name || b.id), "zh"));
  }
  if (appSortMode === "status") {
    return list.sort((a, b) => pinnedWeight(a) - pinnedWeight(b)
      || dir * (fleetRank(a) - fleetRank(b) || String(a.status || "").localeCompare(String(b.status || ""), "zh"))
      || String(a.id).localeCompare(String(b.id)));
  }
  if (appSortMode === "cpu") {
    return list.sort((a, b) => pinnedWeight(a) - pinnedWeight(b)
      || dir * ((appAggregateStats(a)?.cpu ?? -1) - (appAggregateStats(b)?.cpu ?? -1)));
  }
  if (appSortMode === "mem") {
    return list.sort((a, b) => pinnedWeight(a) - pinnedWeight(b)
      || dir * ((appAggregateStats(a)?.memBytes ?? -1) - (appAggregateStats(b)?.memBytes ?? -1)));
  }
  return sortFleet(list).sort((a, b) => pinnedWeight(a) - pinnedWeight(b));
}

function syncAppGroupFilterOptions(apps) {
  if (!appGroupFilter) return;
  const prev = appGroupFilter.value || "all";
  const groups = Array.from(new Set((apps || []).map((a) => String(a?.meta?.group || "").trim()).filter(Boolean))).sort();
  appGroupFilter.replaceChildren();
  const allOpt = document.createElement("option");
  allOpt.value = "all";
  allOpt.textContent = "全部分组";
  appGroupFilter.append(allOpt);
  groups.forEach((g) => {
    const opt = document.createElement("option");
    opt.value = g;
    opt.textContent = g;
    appGroupFilter.append(opt);
  });
  appGroupFilter.value = groups.includes(prev) ? prev : "all";
}

function renderAppsTable(apps) {
  if (!appTableBody) return;
  appTableBody.replaceChildren();
  syncTableSortHeaders();
  (apps || []).forEach((app) => {
    const tr = document.createElement("tr");
    const nodeOperable = isAppNodeReady(app);
    tr.dataset.appRow = app.id;
    tr.dataset.selected = String(selectedAppID === app.id);
    if (isFleetMode() && !nodeOperable) tr.dataset.nodeOffline = "true";

    const checkTd = document.createElement("td");
    checkTd.className = "resources-col-check";
    const cb = document.createElement("input");
    cb.type = "checkbox";
    cb.dataset.tableBatchCheckbox = "true";
    cb.checked = batchSelected.has(app.id);
    cb.disabled = !nodeOperable;
    cb.setAttribute("aria-label", `选择 ${app.meta?.display_name || app.name || app.id}`);
    cb.addEventListener("click", (e) => e.stopPropagation());
    cb.addEventListener("change", (e) => {
      e.stopPropagation();
      if (!batchMode) { batchMode = true; }
      toggleBatchApp(app.id, cb.checked);
    });
    checkTd.append(cb);

    const idTd = document.createElement("td");
    const ident = document.createElement("div");
    ident.className = "app-table__identity";
    const title = document.createElement("div");
    title.className = "app-table__title";
    const nameSpan = document.createElement("span");
    nameSpan.textContent = app.meta?.display_name || app.name || app.id;
    title.append(nameSpan);
    if (app.meta?.pinned) {
      const pb = document.createElement("span");
      pb.className = "app-meta-chip app-meta-chip--pin";
      pb.textContent = "已置顶";
      title.append(pb);
    }
    if (app.meta?.group) {
      const gb = document.createElement("span");
      gb.className = "app-meta-chip app-meta-chip--group";
      gb.textContent = app.meta.group;
      title.append(gb);
    }
    (Array.isArray(app.meta?.tags) ? app.meta.tags : []).slice(0, 2).forEach((tag) => {
      const tb = document.createElement("span");
      tb.className = "app-meta-chip app-meta-chip--tag";
      tb.textContent = `#${tag}`;
      title.append(tb);
    });
    const sub = document.createElement("span");
    sub.className = "app-table__sub";
    const nodeName = agentDisplayName(agentByID(app.agent_id)) || app.agent_id || "";
    const svcCount = serviceImages(app).length || (Array.isArray(app.services) ? app.services.filter(Boolean).length : 0);
    const nodeLabel = isFleetMode() ? (nodeOperable ? nodeName : `${nodeName}（离线）`) : "";
    const svcLabel = app.runtime_summary && app.status === "运行中"
      ? app.runtime_summary
      : (svcCount > 0 ? `${svcCount} 个服务` : "");
    sub.textContent = [app.id, nodeLabel, svcLabel, app.meta?.note || ""].filter(Boolean).join(" · ");
    ident.append(title, sub);
    idTd.append(ident);

    const stTd = document.createElement("td");
    const stBadge = document.createElement("span");
    const st = app.status || "已停止";
    stBadge.className = st === "运行中" ? "ui-badge ui-badge--success"
      : st === "异常" ? "ui-badge ui-badge--danger"
        : (st === "部分异常" || st === "有新版本") ? "ui-badge ui-badge--warning" : "ui-badge";
    stBadge.textContent = st;
    stTd.append(stBadge);
    if (appHasUpdate(app)) {
      const ub = document.createElement("span");
      ub.className = "ui-badge ui-badge--warning";
      ub.textContent = "可更新";
      stTd.append(" ", ub);
    }

    const resTd = document.createElement("td");
    const statsSlot = document.createElement("div");
    statsSlot.className = "micro-stats";
    renderAppMicroStats(statsSlot, app);
    if (statsSlot.hidden) {
      statsSlot.hidden = false;
      const na = document.createElement("span");
      na.className = "micro-stat--na";
      na.textContent = "—";
      statsSlot.append(na);
    }
    resTd.append(statsSlot);

    const portTd = document.createElement("td");
    const portWrap = document.createElement("div");
    portWrap.className = "app-table__endpoints";
    const ports = appPorts(app).slice(0, 3);
    if (ports.length) {
      const pSpan = document.createElement("span");
      pSpan.className = "resources-mono";
      pSpan.textContent = ports.map((p) => `:${p}`).join(" ");
      portWrap.append(pSpan);
    }
    const primaryURL = firstEnabledRuleURL(app);
    if (primaryURL) {
      const link = document.createElement("a");
      link.className = "app-table__domain";
      link.href = primaryURL;
      link.target = "_blank";
      link.rel = "noopener noreferrer";
      link.textContent = primaryURL.replace(/^https?:\/\//, "");
      link.addEventListener("click", (e) => e.stopPropagation());
      portWrap.append(link);
    }
    if (!portWrap.childElementCount) {
      const none = document.createElement("span");
      none.className = "micro-stat--na";
      none.textContent = "无发布端口";
      portWrap.append(none);
    }
    portTd.append(portWrap);

    const actTd = document.createElement("td");
    const acts = document.createElement("div");
    acts.className = "app-table__actions";
    const offered = new Map((Array.isArray(app.actions) ? app.actions : []).map((item) => [item.id, item]));
    const offlineTitle = "目标节点离线或未就绪，写操作已禁用";
    if (primaryURL) {
      const linkBtn = document.createElement("a");
      linkBtn.className = "ui-btn ui-btn--ghost ui-btn--icon ui-btn--sm";
      linkBtn.dataset.action = "open";
      linkBtn.href = primaryURL;
      linkBtn.target = "_blank";
      linkBtn.rel = "noopener noreferrer";
      linkBtn.title = "打开";
      linkBtn.setAttribute("aria-label", `打开 ${app.meta?.display_name || app.id}`);
      linkBtn.append(iconNode("external"));
      linkBtn.addEventListener("click", (e) => e.stopPropagation());
      acts.append(linkBtn);
    }
    const updateAction = offered.get("update");
    if (appHasUpdate(app) && updateAction) {
      const upBtn = document.createElement("button");
      upBtn.type = "button";
      upBtn.className = "ui-btn ui-btn--secondary ui-btn--sm app-table__update-btn";
      upBtn.dataset.action = "update";
      upBtn.textContent = "更新";
      if (!nodeOperable) { upBtn.disabled = true; upBtn.title = offlineTitle; }
      upBtn.addEventListener("click", (e) => {
        e.stopPropagation();
        if (!busy) runAppAction(app, updateAction);
      });
      acts.append(upBtn);
    }
    const startAction = offered.get("start");
    if (startAction) {
      const startBtn = document.createElement("button");
      startBtn.type = "button";
      startBtn.className = "ui-btn ui-btn--secondary ui-btn--sm";
      startBtn.dataset.action = "start";
      startBtn.append(iconNode("play"), document.createTextNode(startAction.label || "启动"));
      if (!nodeOperable) { startBtn.disabled = true; startBtn.title = offlineTitle; }
      startBtn.addEventListener("click", (e) => {
        e.stopPropagation();
        if (!busy) runAppAction(app, startAction);
      });
      acts.append(startBtn);
    }
    const restartAction = offered.get("restart");
    if (restartAction) {
      const restartBtn = document.createElement("button");
      restartBtn.type = "button";
      restartBtn.className = "ui-btn ui-btn--ghost ui-btn--icon ui-btn--sm";
      restartBtn.dataset.action = "restart";
      restartBtn.title = nodeOperable ? (restartAction.label || "重启") : offlineTitle;
      restartBtn.setAttribute("aria-label", `${restartAction.label || "重启"} ${app.meta?.display_name || app.id}`);
      restartBtn.append(iconNode("refresh"));
      if (!nodeOperable) restartBtn.disabled = true;
      restartBtn.addEventListener("click", (e) => {
        e.stopPropagation();
        if (!busy) runAppAction(app, restartAction);
      });
      acts.append(restartBtn);
    }
    const stopAction = offered.get("stop");
    if (stopAction) {
      const stopBtn = document.createElement("button");
      stopBtn.type = "button";
      stopBtn.className = "ui-btn ui-btn--ghost ui-btn--icon ui-btn--sm app-table__stop-btn";
      stopBtn.dataset.action = "stop";
      stopBtn.title = nodeOperable ? (stopAction.label || "停止") : offlineTitle;
      stopBtn.setAttribute("aria-label", `${stopAction.label || "停止"} ${app.meta?.display_name || app.id}`);
      stopBtn.append(iconNode("stop"));
      if (!nodeOperable) stopBtn.disabled = true;
      stopBtn.addEventListener("click", (e) => {
        e.stopPropagation();
        if (!busy) runAppAction(app, stopAction);
      });
      acts.append(stopBtn);
    }
    const metaBtn = document.createElement("button");
    metaBtn.type = "button";
    metaBtn.className = "ui-btn ui-btn--ghost ui-btn--icon ui-btn--sm";
    metaBtn.dataset.action = "edit-meta";
    metaBtn.title = "编辑元信息";
    metaBtn.setAttribute("aria-label", `编辑 ${app.meta?.display_name || app.id} 元信息`);
    metaBtn.append(iconNode("edit"));
    metaBtn.addEventListener("click", (e) => {
      e.stopPropagation();
      if (!busy) openAppMetaDialog(app);
    });
    acts.append(metaBtn);
    const openBtn = document.createElement("button");
    openBtn.type = "button";
    openBtn.className = "ui-btn ui-btn--ghost ui-btn--sm";
    openBtn.dataset.action = "detail";
    openBtn.textContent = "详情";
    openBtn.addEventListener("click", (e) => {
      e.stopPropagation();
      if (!busy) showDetail(app.id, "overview");
    });
    acts.append(openBtn);
    actTd.append(acts);

    tr.addEventListener("click", () => {
      if (!busy) showDetail(app.id, view === "detail" ? detailSection : "overview");
    });
    tr.append(checkTd, idTd, stTd, resTd, portTd, actTd);
    appTableBody.append(tr);
  });
  syncBatchUI();
}

const appTopologyWrap = document.querySelector("#app-topology-wrap");
const nodeHealthStrip = document.querySelector("#node-health-strip");

function renderNodeHealthStrip(apps) {
  if (!nodeHealthStrip) return;
  const list = Array.isArray(apps) ? apps : [];
  if (!list.length || isFleetMode() || view === "detail") {
    nodeHealthStrip.hidden = true;
    nodeHealthStrip.replaceChildren();
    return;
  }
  const running = list.filter((a) => appBucket(a) === "running").length;
  const updates = list.filter((a) => appHasUpdate(a)).length;
  const attention = list.filter((a) => fleetRank(a) < 3).length;
  let totalCpu = 0;
  let totalMemBytes = 0;
  let hasStats = false;
  list.forEach((a) => {
    const agg = appAggregateStats(a);
    if (!agg) return;
    hasStats = true;
    totalCpu += Number(agg.cpu || 0);
    totalMemBytes += Number(agg.memBytes || 0);
  });
  const targetKey = `agent:${selectedAgentID || ""}`;
  const cpuSeries = statsRing ? statsRing.get(`node:${targetKey}:cpu`) : [];
  const memSeries = statsRing ? statsRing.get(`node:${targetKey}:mem`) : [];
  const cpuSpark = hasStats && window.DockerAppUX
    ? window.DockerAppUX.renderSparklineSVG(cpuSeries.length ? cpuSeries : [totalCpu], { width: 64, height: 20, tone: totalCpu >= 80 ? "danger" : "primary", minPeak: 20 })
    : "";
  const memSpark = hasStats && window.DockerAppUX
    ? window.DockerAppUX.renderSparklineSVG(memSeries.length ? memSeries : [totalMemBytes / (1024 * 1024)], { width: 64, height: 20, tone: "accent", minPeak: 128 })
    : "";

  nodeHealthStrip.innerHTML = `
    <div class="health-tile" data-health-filter="running">
      <div class="health-tile__copy">
        <span class="health-tile__label">运行中应用</span>
        <strong class="health-tile__value health-tile__value--success">${running}<small> / ${list.length}</small></strong>
      </div>
      <span class="health-tile__meta">${running === list.length ? "全部在线" : `${list.length - running} 个未运行`}</span>
    </div>
    <div class="health-tile" data-health-filter="${updates ? "updates" : "all"}">
      <div class="health-tile__copy">
        <span class="health-tile__label">待关注 / 可更新</span>
        <strong class="health-tile__value ${attention ? "health-tile__value--warning" : ""}">${attention}</strong>
      </div>
      <span class="health-tile__meta">${updates ? `${updates} 个有新版本` : "版本与健康正常"}</span>
    </div>
    <div class="health-tile health-tile--metric">
      <div class="health-tile__copy">
        <span class="health-tile__label">容器聚合 CPU</span>
        <strong class="health-tile__value">${hasStats ? `${totalCpu.toFixed(1)}%` : "—"}</strong>
      </div>
      <div class="health-tile__spark">${cpuSpark}</div>
    </div>
    <div class="health-tile health-tile--metric">
      <div class="health-tile__copy">
        <span class="health-tile__label">容器聚合内存</span>
        <strong class="health-tile__value">${hasStats ? formatFileSize(totalMemBytes) : "—"}</strong>
      </div>
      <div class="health-tile__spark">${memSpark}</div>
    </div>
  `;
  nodeHealthStrip.querySelectorAll("[data-health-filter]").forEach((tile) => {
    tile.addEventListener("click", () => {
      const f = tile.dataset.healthFilter || "all";
      const filterSelect = document.querySelector("#app-filter");
      if (filterSelect) {
        filterSelect.value = f;
        applyInventoryFilter();
      }
    });
  });
  nodeHealthStrip.hidden = false;
}

function renderAppsTopology(apps) {
  if (!appTopologyWrap || !window.DockerAppUX) return;
  const visibleApps = (apps || []).filter((app) => {
    const card = listNode?.querySelector(`.app-card[data-id="${CSS.escape(app.id)}"]`);
    return !card || !card.hidden;
  });
  window.DockerAppUX.renderTopologyView(appTopologyWrap, {
    apps: visibleApps,
    agentName: (id) => agentDisplayName(agentByID(id)) || id,
    fleetMode: isFleetMode(),
    formatRuleUrl: (domain) => publicURLFromRule({ domain, enabled: true }),
    onOpenApp: (app, section) => {
      if (!busy && app) showDetail(app.id, section || "overview");
    },
    onConfigureIngress: async (app, port) => {
      if (busy || !app) return;
      pendingIngressPortForApp = { appID: app.id, port };
      await showDetail(app.id, "http");
      const portSelect = document.querySelector('#detail-http select[name="port"]');
      if (portSelect && port) {
        portSelect.value = String(port);
      }
      const domainInput = document.querySelector('#detail-http input[name="domain"]');
      domainInput?.focus();
    },
  });
}

function syncAppsViewMode(hasVisible = true) {
  if (viewModeSwitch) {
    viewModeSwitch.querySelectorAll("[data-view-mode]").forEach((btn) => {
      btn.setAttribute("aria-pressed", String(btn.dataset.viewMode === appViewMode));
    });
  }
  const showTable = appViewMode === "table" && hasVisible && view !== "detail";
  const showTopology = appViewMode === "topology" && hasVisible && view !== "detail";
  if (appTableWrap) appTableWrap.hidden = !showTable;
  if (appTopologyWrap) {
    appTopologyWrap.hidden = !showTopology;
    if (showTopology) renderAppsTopology(lastApps);
  }
  if (listNode) listNode.hidden = showTable || showTopology;
}

viewModeSwitch?.addEventListener("click", (event) => {
  const btn = event.target.closest("[data-view-mode]");
  if (!btn) return;
  const next = btn.dataset.viewMode;
  appViewMode = next === "table" ? "table" : (next === "topology" ? "topology" : "cards");
  try { localStorage.setItem(VIEW_MODE_KEY, appViewMode); } catch (_err) { /* ignore */ }
  if (appViewMode === "table") renderAppsTable(lastApps);
  if (appViewMode === "topology") renderAppsTopology(lastApps);
  applyInventoryFilter();
});
appGroupFilter?.addEventListener("change", applyInventoryFilter);
appSortSelect?.addEventListener("change", () => {
  appSortMode = appSortSelect.value || "attention";
  appSortDir = defaultSortDirFor(appSortMode);
  renderApps(lastApps);
});
document.querySelector("#app-table thead")?.addEventListener("click", (event) => {
  const sortBtn = event.target.closest("[data-sort-col]");
  if (!sortBtn) return;
  const col = sortBtn.dataset.sortCol;
  if (!col) return;
  if (appSortMode === col) {
    appSortDir = appSortDir === "asc" ? "desc" : "asc";
  } else {
    appSortMode = col;
    appSortDir = defaultSortDirFor(col);
  }
  if (appSortSelect) appSortSelect.value = appSortMode;
  renderApps(lastApps);
});
document.querySelector("#app-table-select-all")?.addEventListener("change", (event) => {
  const checked = Boolean(event.target.checked);
  if (!appTableBody) return;
  const rows = Array.from(appTableBody.querySelectorAll("tr[data-app-row]"));
  if (checked && !batchMode) batchMode = true;
  rows.forEach((tr) => {
    if (tr.hidden) return;
    const cb = tr.querySelector('input[type="checkbox"][data-table-batch-checkbox]');
    if (!cb || cb.disabled) return;
    const id = tr.dataset.appRow || "";
    if (!id) return;
    if (checked) batchSelected.add(id);
    else batchSelected.delete(id);
  });
  syncBatchUI();
});

// ── Custom Template Library (R9) ──────────────────────────────────────────
async function loadCustomTemplates() {
  try {
    const payload = await panelJSON("api/templates");
    customTemplatesCache = Array.isArray(payload.templates) ? payload.templates : [];
    customTemplatesLoaded = true;
    if (activeTemplateCategory === "custom") renderCreateTemplates("custom");
  } catch (_err) {
    customTemplatesLoaded = true;
  }
}

const CUSTOM_TEMPLATE_CATEGORY_LABELS = {
  custom: "自定义",
  web: "Web",
  media: "媒体与文件",
  data: "数据库与缓存",
  tools: "实用工具",
};
let editingCustomTemplateID = "";

function renderCustomTemplatesInto(container) {
  if (!customTemplatesLoaded) {
    const loading = document.createElement("p");
    loading.className = "hint";
    loading.textContent = "加载中…";
    container.append(loading);
    loadCustomTemplates();
    return;
  }
  if (!customTemplatesCache.length) {
    const empty = document.createElement("p");
    empty.className = "hint";
    empty.textContent = "暂无自定义模板，可在 Compose 编辑器或部署抽屉中点击「保存为模板」。";
    container.append(empty);
    return;
  }
  customTemplatesCache.forEach((tpl) => {
    const card = document.createElement("div");
    card.className = "template-card custom-template-card";
    card.dataset.customTemplateId = tpl.id;
    card.setAttribute("role", "button");
    card.tabIndex = 0;

    const copy = document.createElement("span");
    copy.className = "template-card-copy";
    const strong = document.createElement("strong");
    strong.textContent = tpl.name || tpl.id;
    const desc = document.createElement("span");
    const catLabel = CUSTOM_TEMPLATE_CATEGORY_LABELS[tpl.category] || tpl.category || "自定义";
    desc.textContent = tpl.description || ((tpl.env_keys || []).length ? `含 ${tpl.env_keys.length} 个变量占位` : catLabel);
    copy.append(strong, desc);

    const actions = document.createElement("span");
    actions.className = "custom-template-actions";

    const editBtn = document.createElement("button");
    editBtn.type = "button";
    editBtn.className = "ui-btn ui-btn--ghost ui-btn--sm custom-template-edit";
    editBtn.dataset.templateAction = "edit";
    editBtn.setAttribute("aria-label", `编辑 ${tpl.name || tpl.id}`);
    editBtn.textContent = "编辑";
    editBtn.addEventListener("click", (e) => {
      e.stopPropagation();
      openSaveTemplateDialog(tpl.compose || "", "", tpl);
    });

    const delBtn = document.createElement("button");
    delBtn.type = "button";
    delBtn.className = "ui-btn ui-btn--ghost ui-btn--sm custom-template-delete";
    delBtn.dataset.templateAction = "delete";
    delBtn.setAttribute("aria-label", `删除 ${tpl.name || tpl.id}`);
    delBtn.textContent = "删除";
    delBtn.addEventListener("click", async (e) => {
      e.stopPropagation();
      const confirmed = await askConfirm({
        title: "删除自定义模板",
        body: `确定要删除自定义模板「${tpl.name || tpl.id}」吗？删除后无法恢复。`,
        confirm: "确认删除",
        cancel: "取消",
        danger: true,
      });
      if (!confirmed) return;
      try {
        const payload = await sendPluginDelete(`api/templates/${encodeURIComponent(tpl.id)}`);
        customTemplatesCache = Array.isArray(payload.templates) ? payload.templates : customTemplatesCache.filter((t) => t.id !== tpl.id);
        renderCreateTemplates("custom");
        showStatus("已删除自定义模板。", false);
      } catch (err) {
        showStatus(err.message || "删除模板失败", true);
      }
    });
    actions.append(editBtn, delBtn);

    const applyCustom = () => {
      if (!composeInput) return;
      composeInput.value = tpl.compose || "";
      if (envInput) {
        const placeholders = window.DockerAppComposeForm
          ? window.DockerAppComposeForm.formatEnvPlaceholders(tpl.env_keys || [])
          : (tpl.env_keys || []).map((k) => `${k}=`).join("\n");
        envInput.value = placeholders;
        paintCodeEditor(envInput);
        envEditors.create?.syncFromTextarea();
      }
      createDraft.touch();
      paintCodeEditor(composeInput);
      updateDraftIndicators();
      envEditors.create?.renderVariables();
      schedulePreflight("create");
      syncCreateIngressPorts();
      createWizardController?.syncFromYaml();
      composeInput.focus();
    };
    card.addEventListener("click", applyCustom);
    card.addEventListener("keydown", (e) => { if (e.key === "Enter" || e.key === " ") { e.preventDefault(); applyCustom(); } });
    card.append(copy, actions);
    container.append(card);
  });
}

function openSaveTemplateDialog(composeText, envText, editingTpl = null) {
  if (!saveTemplateDialog || !saveTemplateForm) return;
  editingCustomTemplateID = editingTpl ? String(editingTpl.id || "").trim() : "";
  saveTemplateSource = { compose: String(composeText || ""), env: String(envText || "") };
  const titleEl = document.querySelector("#save-template-title");
  const submitEl = document.querySelector("#save-template-submit");
  const nameEl = document.querySelector("#save-template-name");
  const catEl = document.querySelector("#save-template-category");
  const descEl = document.querySelector("#save-template-desc");
  const composeWrap = document.querySelector("#save-template-compose-wrap");
  const composeField = document.querySelector("#save-template-compose");
  const envWrap = document.querySelector("#save-template-env-wrap");
  const envKeysField = document.querySelector("#save-template-env-keys");
  if (titleEl) titleEl.textContent = editingCustomTemplateID ? "编辑自定义模板" : "保存自定义模板";
  if (submitEl) submitEl.textContent = editingCustomTemplateID ? "保存修改" : "保存";
  if (nameEl) nameEl.value = editingTpl?.name || "";
  if (catEl) catEl.value = editingTpl?.category || "custom";
  if (descEl) descEl.value = editingTpl?.description || "";
  if (composeWrap && composeField) {
    composeWrap.hidden = !editingCustomTemplateID;
    composeField.value = editingTpl?.compose || "";
  }
  if (envWrap && envKeysField) {
    envWrap.hidden = !editingCustomTemplateID;
    envKeysField.value = Array.isArray(editingTpl?.env_keys) ? editingTpl.env_keys.join(", ") : "";
  }
  if (saveTemplateFeedback) { saveTemplateFeedback.hidden = true; saveTemplateFeedback.textContent = ""; }
  openDialog(saveTemplateDialog, nameEl);
}

document.querySelector("#compose-save-template")?.addEventListener("click", () => {
  openSaveTemplateDialog(detailComposeInput?.value || "", detailEnvInput?.value || "");
});
document.querySelector("#create-save-template")?.addEventListener("click", () => {
  openSaveTemplateDialog(composeInput?.value || "", envInput?.value || "");
});
saveTemplateClose?.addEventListener("click", () => { if (saveTemplateDialog?.open) saveTemplateDialog.close(); });
saveTemplateCancel?.addEventListener("click", () => { if (saveTemplateDialog?.open) saveTemplateDialog.close(); });
saveTemplateForm?.addEventListener("submit", async (event) => {
  event.preventDefault();
  const name = String(document.querySelector("#save-template-name")?.value || "").trim();
  const description = String(document.querySelector("#save-template-desc")?.value || "").trim();
  const category = String(document.querySelector("#save-template-category")?.value || "custom").trim();
  const isEditing = Boolean(editingCustomTemplateID);
  const composeText = isEditing
    ? String(document.querySelector("#save-template-compose")?.value || "")
    : saveTemplateSource.compose;
  if (!name || !composeText.trim()) {
    if (saveTemplateFeedback) {
      saveTemplateFeedback.textContent = "请填写模板名称并确保 Compose 内容非空。";
      saveTemplateFeedback.hidden = false;
    }
    return;
  }
  let envKeys = [];
  if (isEditing) {
    const rawKeys = String(document.querySelector("#save-template-env-keys")?.value || "");
    const normalizedLines = rawKeys
      .split(/[\n,，]+/)
      .map((item) => item.trim())
      .filter(Boolean)
      .map((item) => (item.includes("=") ? item : `${item}=`))
      .join("\n");
    envKeys = window.DockerAppComposeForm
      ? window.DockerAppComposeForm.stripEnvValuesToKeys(normalizedLines)
      : normalizedLines.split("\n").map((line) => line.split("=")[0].trim()).filter(Boolean);
  } else {
    envKeys = window.DockerAppComposeForm
      ? window.DockerAppComposeForm.stripEnvValuesToKeys(saveTemplateSource.env)
      : [];
  }
  const id = isEditing ? editingCustomTemplateID : (slugifyRepoID(name) || `tpl-${Date.now().toString(36)}`);
  try {
    const payload = isEditing
      ? await sendPluginJSON(`api/templates/${encodeURIComponent(id)}`, {
        id,
        name,
        description,
        category,
        compose: composeText,
        env_keys: envKeys,
      }, { method: "PUT" })
      : await sendPluginJSON("api/templates", {
        id,
        name,
        description,
        category,
        compose: composeText,
        env_keys: envKeys,
      });
    if (Array.isArray(payload.templates)) customTemplatesCache = payload.templates;
    else if (payload.template) {
      const idx = customTemplatesCache.findIndex((t) => t.id === payload.template.id);
      if (idx >= 0) customTemplatesCache[idx] = payload.template;
      else customTemplatesCache.push(payload.template);
    }
    customTemplatesLoaded = true;
    editingCustomTemplateID = "";
    if (saveTemplateDialog?.open) saveTemplateDialog.close();
    showStatus(isEditing ? `已更新自定义模板「${name}」（敏感变量值已自动剥离）。` : `已保存自定义模板「${name}」（敏感变量值已自动剥离）。`, false);
    if (activeTemplateCategory === "custom") renderCreateTemplates("custom");
  } catch (err) {
    if (saveTemplateFeedback) {
      saveTemplateFeedback.textContent = err.message || "保存模板失败";
      saveTemplateFeedback.hidden = false;
    }
  }
});

// ── Visual Form Wizard & One-Stop HTTP Ingress (R9) ───────────────────────
const createIngressEnabled = document.querySelector("#create-ingress-enabled");
const createIngressPort = document.querySelector("#create-ingress-port");
const createIngressDomain = document.querySelector("#create-ingress-domain");
const createIngressPortCount = document.querySelector("#create-ingress-port-count");

function syncCreateIngressPorts() {
  if (!createIngressPort) return;
  const prev = createIngressPort.value;
  const ports = parsePublishedPorts(composeInput?.value || "");
  if (createIngressPortCount) {
    createIngressPortCount.textContent = ports.length ? `已识别 ${ports.length} 个端口` : "";
    createIngressPortCount.hidden = ports.length === 0;
  }
  createIngressPort.replaceChildren();
  if (!ports.length) {
    const opt = document.createElement("option");
    opt.value = "";
    opt.textContent = "无发布端口";
    createIngressPort.append(opt);
    return;
  }
  ports.forEach((p) => {
    const opt = document.createElement("option");
    opt.value = String(p);
    opt.textContent = `:${p}`;
    createIngressPort.append(opt);
  });
  if (prev && ports.map(String).includes(prev)) createIngressPort.value = prev;
}

composeInput?.addEventListener("input", syncCreateIngressPorts);

const createWizardController = window.DockerAppComposeForm
  ? window.DockerAppComposeForm.mountCreateFormWizard({
    modeSwitch: document.querySelector("#create-mode-switch"),
    yamlPane: document.querySelector("#create-yaml-pane"),
    formPane: document.querySelector("#create-wizard-pane"),
    warningBox: document.querySelector("#create-form-warning"),
    warningResetBtn: document.querySelector("#create-form-force-reset"),
    warningBackBtn: document.querySelector("#create-form-back-yaml"),
    serviceInput: document.querySelector("#wizard-service-name"),
    imageInput: document.querySelector("#wizard-image"),
    restartSelect: document.querySelector("#wizard-restart"),
    portsList: document.querySelector("#wizard-ports-list"),
    addPortBtn: document.querySelector("#wizard-add-port"),
    volumesList: document.querySelector("#wizard-volumes-list"),
    addVolumeBtn: document.querySelector("#wizard-add-volume"),
    envList: document.querySelector("#wizard-env-list"),
    addEnvBtn: document.querySelector("#wizard-add-env"),
    composeInput,
    envInput,
    onSyncYaml: () => {
      createDraft.touch();
      paintCodeEditor(composeInput);
      updateDraftIndicators();
      envEditors.create?.renderVariables();
      schedulePreflight("create");
      syncCreateIngressPorts();
    },
    onSyncEnv: () => {
      createDraft.touch();
      paintCodeEditor(envInput);
      envEditors.create?.syncFromTextarea();
      envEditors.create?.renderVariables();
      updateDraftIndicators();
    },
  })
  : null;

function readOneStopIngressIntent() {
  if (!createIngressEnabled || !createIngressEnabled.checked) return null;
  const domain = String(createIngressDomain?.value || "").trim();
  const port = Number(createIngressPort?.value || 0);
  if (!domain || !port) return null;
  return { domain, port };
}

async function applyOneStopIngressAfterDeploy(appID, intent) {
  if (!appID || !intent) return null;
  try {
    await sendPluginJSON(`api/apps/${encodeURIComponent(appID)}/http-rule`, {
      domain: intent.domain,
      port: intent.port,
    });
    failedIngressContext = null;
    if (ingressRetryBanner) ingressRetryBanner.hidden = true;
    const message = `应用 ${appID} 已部署并配置 HTTP 入口 ${intent.domain}。`;
    showStatus(message, false);
    return { message, error: false, state: "succeeded" };
  } catch (err) {
    failedIngressContext = { appID, domain: intent.domain, port: intent.port };
    if (ingressRetryCopy) {
      ingressRetryCopy.textContent = `应用已成功部署，但 HTTP 入口创建失败：${err.message || "请重试"}`;
    }
    if (ingressRetryBanner) ingressRetryBanner.hidden = false;
    const message = `应用 ${appID} 已部署，但 HTTP 入口创建失败（未回滚应用）。`;
    showStatus(message, true, "partial");
    return { message, error: true, state: "partial" };
  }
}

ingressRetryBtn?.addEventListener("click", async () => {
  if (!failedIngressContext) return;
  ingressRetryBtn.disabled = true;
  try {
    const outcome = await applyOneStopIngressAfterDeploy(failedIngressContext.appID, failedIngressContext);
    await renderWorkspace().catch(() => {});
    if (outcome) showStatus(outcome.message, outcome.error, outcome.state);
  } finally {
    ingressRetryBtn.disabled = false;
  }
});
ingressOpenTabBtn?.addEventListener("click", () => {
  if (!failedIngressContext) return;
  const id = failedIngressContext.appID;
  if (ingressRetryBanner) ingressRetryBanner.hidden = true;
  setPrimarySection("apps");
  showDetail(id, "http");
});
ingressRetryDismiss?.addEventListener("click", () => {
  failedIngressContext = null;
  if (ingressRetryBanner) ingressRetryBanner.hidden = true;
});

// Pre-update backup repo select toggle visibility
document.querySelector("#update-backup-before")?.addEventListener("change", (e) => {
  const sel = document.querySelector("#update-backup-repo");
  if (sel) sel.hidden = !e.target.checked;
});
document.querySelector("#batch-update-backup-before")?.addEventListener("change", (e) => {
  const sel = document.querySelector("#batch-update-backup-repo");
  if (sel) sel.hidden = !e.target.checked;
});

// ── Unmanaged Container Import Draft & Controlled Stop (R5) ───────────────
async function openUnmanagedImportDraft({ agentID, group, draft }) {
  activeUnmanagedImport = { agentID, group, draft, stopped: false };
  await setPrimarySection("apps");
  await openCreate();
  if (idInput) idInput.value = draft.suggested_app_id || group.suggested_app_id || "";
  if (createAgentSelect && agentID) createAgentSelect.value = agentID;
  if (composeInput) {
    composeInput.value = draft.compose || "";
    paintCodeEditor(composeInput);
  }
  if (envInput) {
    envInput.value = draft.env || "";
    paintCodeEditor(envInput);
    envEditors.create?.syncFromTextarea();
  }
  createDraft.touch();
  updateDraftIndicators();
  envEditors.create?.renderVariables();
  syncCreateIngressPorts();
  schedulePreflight("create", true);

  if (createUnmanagedBanner) {
    createUnmanagedBanner.hidden = false;
    if (createUnmanagedWarnings) {
      createUnmanagedWarnings.replaceChildren();
      const notes = [...(draft.warnings || [])];
      if (Array.isArray(draft.port_conflicts) && draft.port_conflicts.length) {
        notes.unshift(`检测到宿主机端口冲突：${draft.port_conflicts.map((p) => `:${p}`).join(" ")}。可先停止原容器后再部署，或修改端口映射。`);
      }
      if (notes.length) {
        const ul = document.createElement("ul");
        ul.className = "preflight-alert__list";
        notes.forEach((n) => {
          const li = document.createElement("li");
          li.textContent = n;
          ul.append(li);
        });
        createUnmanagedWarnings.append(ul);
      }
    }
    if (createUnmanagedStopBtn) {
      createUnmanagedStopBtn.hidden = !(Array.isArray(draft.container_ids) && draft.container_ids.length > 0);
      createUnmanagedStopBtn.disabled = false;
    }
    if (createUnmanagedStopStatus) {
      createUnmanagedStopStatus.hidden = true;
      createUnmanagedStopStatus.textContent = "";
    }
  }
}

createUnmanagedStopBtn?.addEventListener("click", async () => {
  if (!activeUnmanagedImport || activeUnmanagedImport.stopped) return;
  const { agentID, draft } = activeUnmanagedImport;
  const ok = await askConfirm({
    title: "停止原未纳管容器",
    body: `确定要停止目标节点上的 ${draft.container_ids.length} 个原容器以释放端口吗？此操作不会删除原容器或数据。`,
    confirm: "停止原容器并切换",
    cancel: "取消",
    danger: true,
  });
  if (!ok) return;
  createUnmanagedStopBtn.disabled = true;
  try {
    const payload = await sendPluginJSON("api/nodes/unmanaged/stop", {
      agent_id: agentID,
      container_ids: draft.container_ids,
      confirm: true,
    });
    if (payload.container_stop && payload.container_stop.supported === false) {
      showStatus("目标节点 Agent 版本较旧，暂不支持此能力，请升级 Agent。", true);
      createUnmanagedStopBtn.disabled = false;
      return;
    }
    activeUnmanagedImport.stopped = true;
    createUnmanagedStopBtn.hidden = true;
    if (createUnmanagedStopStatus) {
      createUnmanagedStopStatus.textContent = "原容器已停止";
      createUnmanagedStopStatus.hidden = false;
    }
    schedulePreflight("create", true);
    showStatus("已停止原容器，现在可以部署接管。", false);
  } catch (err) {
    createUnmanagedStopBtn.disabled = false;
    showStatus(err.message || "停止原容器失败", true);
  }
});

createPanel?.addEventListener("close", () => {
  activeUnmanagedImport = null;
  if (createUnmanagedBanner) createUnmanagedBanner.hidden = true;
  if (createIngressEnabled) createIngressEnabled.checked = false;
  if (createIngressDomain) createIngressDomain.value = "";
  createWizardController?.reset();
});

const scheduleOverrideDialog = document.querySelector("#schedule-app-override-dialog");
document.querySelector("#schedule-override-close")?.addEventListener("click", () => {
  if (scheduleOverrideDialog?.open) scheduleOverrideDialog.close();
});
document.querySelector("#schedule-override-cancel")?.addEventListener("click", () => {
  if (scheduleOverrideDialog?.open) scheduleOverrideDialog.close();
});

// ── 4-Section Primary Navigation & Modular Views Initialization ───────────
const resourcesView = window.DockerAppResourcesView
  ? window.DockerAppResourcesView.createResourcesView({
    root: sectionResourcesEl,
    panelJSON,
    sendPluginJSON,
    iconNode,
    showStatus,
    askConfirm,
    formatFileSize,
    formatTime: formatCompactTime,
    getAgents: () => agentsCache,
    getApps: () => lastApps,
    getSelectedAgentID: () => selectedAgentID,
    isFleetMode,
    isAgentOnline,
    agentDisplayName,
    openDiskCleanup: (agentID) => runDiskCleanup(agentID),
    openUnmanagedImportDraft,
    onFreshness: (info) => {
      if (!info || !info.observedAt) updateWorkspaceFreshness(null, { section: "resources", clear: true });
      else updateWorkspaceFreshness(info.observedAt, { section: "resources", stale: Boolean(info.stale), refreshing: Boolean(info.refreshing) });
    },
    onTabChange: () => {
      if (primarySection === "resources") syncLocation();
      syncTabScrollCues(document.querySelector("#resources-tabs"));
    },
  })
  : { activate() {}, deactivate() {}, refresh() {} };

const activityView = window.DockerAppActivityView
  ? window.DockerAppActivityView.createActivityView({
    sectionRoot: sectionActivityEl,
    dockRoot: taskDockEl,
    navBadge: primaryNavActivityBadge,
    panelJSON,
    sendPluginJSON,
    showStatus,
    formatTime: formatCompactTime,
    getApps: () => lastApps,
    resolveAgentName: (id) => {
      const agent = agentByID(id);
      return agent ? agentDisplayName(agent) : id;
    },
    onOpenActivitySection: () => setPrimarySection("activity"),
    onFreshness: (observedAt) => {
      if (observedAt) updateWorkspaceFreshness(observedAt, { section: "activity" });
    },
  })
  : { activate() {}, deactivate() {}, bootstrap() {}, trackTask() {}, refresh() {} };

trackAsyncTask = (task, opts) => activityView.trackTask(task, opts);

const automationView = window.DockerAppAutomationView
  ? window.DockerAppAutomationView.createAutomationView({
    backupSchedulesPanel: document.querySelector("#backup-center-schedules"),
    autoUpdatePanel: document.querySelector("#backup-center-autoupdate"),
    overrideDialog: scheduleOverrideDialog,
    openDialog,
    panelJSON: async (...args) => {
      const res = await panelJSON(...args);
      if (typeof updateWorkspaceFreshness === "function") {
        updateWorkspaceFreshness(new Date(), { section: "automation" });
      }
      return res;
    },
    sendPluginJSON,
    sendPluginDelete,
    showStatus,
    iconNode,
    getApps: () => lastApps,
    getRepositories: () => Array.isArray(backupCenterState.repositories) ? backupCenterState.repositories : [],
    formatTime: formatCompactTime,
    onTrackTask: (task, opts) => trackAsyncTask(task, opts),
    onFreshness: (observedAt) => {
      if (observedAt && typeof updateWorkspaceFreshness === "function") {
        updateWorkspaceFreshness(observedAt, { section: "automation" });
      }
    },
    onOpenReposTab: () => setPrimarySection("automation", { tab: "repos" }),
    onOpenAppCompose: async (appID) => {
      await setPrimarySection("apps");
      if (appID) showDetail(appID, "compose");
    },
  })
  : { load() {}, render() {} };

function syncAutomationViewApps() {
  if ((primarySection === "automation" || view === "backup-center")
    && (backupCenterTab === "schedules" || backupCenterTab === "autoupdate")
    && typeof automationView?.render === "function") {
    automationView.render();
  }
}

function loadAutomationSchedules() {
  return automationView.load();
}

function syncPrimaryNavUI() {
  if (primaryNavBar) primaryNavBar.hidden = false;
  if (!primaryNav) return;
  let activeBtn = null;
  primaryNav.querySelectorAll("[data-primary-nav]").forEach((btn) => {
    const active = btn.dataset.primaryNav === primarySection;
    btn.setAttribute("aria-selected", String(active));
    btn.tabIndex = active ? 0 : -1;
    if (active) activeBtn = btn;
  });
  if (activeBtn && primaryNav.scrollWidth > primaryNav.clientWidth + 1
    && typeof activeBtn.scrollIntoView === "function") {
    activeBtn.scrollIntoView({ block: "nearest", inline: "nearest" });
  }
  syncTabScrollCues(primaryNav);
}

async function setPrimarySection(nextSection, options = {}) {
  const valid = new Set(["apps", "resources", "automation", "activity"]);
  const target = valid.has(nextSection) ? nextSection : "apps";
  if (target === primarySection && target !== "automation") {
    syncPrimaryNavUI();
    renderWorkspaceFreshness();
    return;
  }
  if (primarySection === "apps" && target !== "apps" && !(await confirmLeaveEditor())) return;

  if (primarySection === "resources") resourcesView.deactivate();
  if (primarySection === "activity") activityView.deactivate();
  if (primarySection === "apps") stopLogPolling();

  primarySection = target;
  syncPrimaryNavUI();
  renderWorkspaceFreshness();

  if (sectionResourcesEl) sectionResourcesEl.hidden = target !== "resources";
  if (sectionActivityEl) sectionActivityEl.hidden = target !== "activity";

  if (target === "automation") {
    await openBackupCenter(options.tab || backupCenterTab || "snapshots");
    if (typeof syncDeployDockItem === "function") syncDeployDockItem();
    return;
  }
  if (backupCenterView) backupCenterView.hidden = true;
  if (view === "backup-center") {
    view = "list";
    syncLocation();
  }

  if (target === "apps") {
    if (lastRenderedAgentID === selectedAgentID && (isFleetMode() || (agentOnline && engineReady))) {
      showContext("");
      if (workspaceNode) workspaceNode.hidden = false;
      syncDeployToggleVisibility();
      syncListPanel();
      syncLocation();
      if (typeof hydrateAppStats === "function" && lastApps.length > 0) void hydrateAppStats();
    } else {
      await renderWorkspace().catch(() => {});
    }
    if (typeof syncDeployDockItem === "function") syncDeployDockItem();
    return;
  }

  if (workspaceNode) workspaceNode.hidden = true;
  if (contextNode) contextNode.hidden = true;
  if (engineGuide) engineGuide.hidden = true;
  syncDeployToggleVisibility();
  syncLocation();

  if (target === "resources") {
    resourcesView.activate();
    if (options.tab && typeof resourcesView.setTab === "function") {
      await resourcesView.setTab(options.tab);
    }
    syncTabScrollCues(document.querySelector("#resources-tabs"));
  } else if (target === "activity") {
    activityView.activate();
  }
  if (typeof syncDeployDockItem === "function") syncDeployDockItem();
}

primaryNav?.addEventListener("click", (event) => {
  const btn = event.target.closest("[data-primary-nav]");
  if (!btn || busy) return;
  setPrimarySection(btn.dataset.primaryNav);
});

// ── Global Cmd/Ctrl+K Command Palette ─────────────────────────────────────
const commandPalette = window.DockerAppUX
  ? window.DockerAppUX.createCommandPalette({
    dialog: document.querySelector("#command-palette-dialog"),
    input: document.querySelector("#cmdk-input"),
    list: document.querySelector("#cmdk-list"),
    emptyNode: document.querySelector("#cmdk-empty"),
    getItems: (query) => {
      const items = [];
      // 1. Loaded Apps
      (lastApps || []).forEach((app) => {
        const displayName = app.meta?.display_name || app.name || app.id;
        const nodeName = agentDisplayName(agentByID(app.agent_id)) || app.agent_id || "";
        const iconKey = window.DockerAppCatalog ? window.DockerAppCatalog.resolveAppIconKey(app) : "container";
        const iconHtml = window.DockerAppCatalog ? window.DockerAppCatalog.renderIconSVG(iconKey, "ui-icon") : "";
        const stBadge = app.status || "";
        const badgeClass = stBadge === "运行中" ? "ui-badge--success" : (stBadge === "异常" ? "ui-badge--danger" : "ui-badge--neutral");
        items.push({
          group: "应用",
          title: displayName,
          subtitle: [app.id, isFleetMode() ? nodeName : "", app.meta?.group ? `分组：${app.meta.group}` : ""].filter(Boolean).join(" · "),
          keywords: [app.id, displayName, nodeName, ...(app.services || []), ...(app.ports || []).map((p) => `:${p}`)].join(" "),
          iconHtml,
          badge: appHasUpdate(app) ? "可更新" : stBadge,
          badgeClass: appHasUpdate(app) ? "ui-badge--warning" : badgeClass,
          priority: 40,
          run: async () => {
            await setPrimarySection("apps");
            showDetail(app.id, "overview");
          },
        });
        if (query) {
          items.push({
            group: "应用",
            title: `${displayName} · 查看日志`,
            subtitle: `打开 ${app.id} 实时日志诊断台`,
            keywords: `logs 日志 ${app.id} ${displayName}`,
            icon: "i-terminal",
            priority: 25,
            run: async () => {
              await setPrimarySection("apps");
              showDetail(app.id, "logs");
            },
          });
        }
      });

      // 2. Quick Actions & Views
      if (canDeployNow()) {
        items.push({
          group: "快捷操作",
          title: "部署新应用",
          subtitle: "打开精选模板库与分屏 Compose 编排工作台",
          keywords: "deploy new create compose 部署 新建",
          icon: "i-plus",
          priority: 50,
          run: () => deployToggle?.click(),
        });
      }
      items.push(
        {
          group: "快捷操作",
          title: "入口与端口拓扑视图",
          subtitle: "查看 NRE 域名反代映射、未绑定端口与端口冲突",
          keywords: "topology ingress domain port 拓扑 域名 端口 反代",
          icon: "i-route",
          priority: 38,
          run: async () => {
            await setPrimarySection("apps");
            if (view === "detail") await leaveDetail();
            appViewMode = "topology";
            renderAppsTopology(lastApps);
            applyInventoryFilter();
          },
        },
        {
          group: "快捷操作",
          title: "刷新当前视图",
          subtitle: "重新探测节点引擎与最新应用状态",
          keywords: "refresh reload 刷新",
          icon: "i-refresh",
          priority: 30,
          run: () => document.querySelector("#workspace-refresh")?.click(),
        },
        {
          group: "工作区",
          title: "应用总览",
          subtitle: "管理节点上的 Compose 应用与状态",
          keywords: "apps 应用",
          icon: "i-container",
          priority: 20,
          run: () => setPrimarySection("apps"),
        },
        {
          group: "工作区",
          title: "节点与资源",
          subtitle: "4 类磁盘清理、镜像/卷/网络与未纳管容器发现",
          keywords: "resources disk images volumes networks unmanaged 资源 磁盘 镜像 未纳管",
          icon: "i-server",
          priority: 20,
          run: () => setPrimarySection("resources"),
        },
        {
          group: "工作区",
          title: "自动化与备份",
          subtitle: "S3 备份仓库池、快照恢复、定时备份与自动更新策略",
          keywords: "backup automation s3 schedule snapshot 备份 自动化 定时",
          icon: "i-database",
          priority: 20,
          run: () => setPrimarySection("automation"),
        },
        {
          group: "工作区",
          title: "活动与任务",
          subtitle: "查看进行中后台任务与运维审计历史",
          keywords: "activity tasks audit 活动 任务",
          icon: "i-pulse",
          priority: 20,
          run: () => setPrimarySection("activity"),
        },
      );

      // 3. Nodes
      if (Array.isArray(agentsCache) && agentsCache.length > 1) {
        items.push({
          group: "切换节点",
          title: "全部节点",
          subtitle: `跨 ${agentsCache.length} 台节点总览所有应用与入口`,
          keywords: "all nodes fleet 全部节点",
          icon: "i-server",
          badge: selectedAgentID === ALL_NODES_ID ? "当前" : "",
          badgeClass: "ui-badge--primary",
          priority: 15,
          run: () => {
            if (selectedAgentID !== ALL_NODES_ID) agentPicker.select(ALL_NODES_ID);
          },
        });
      }
      (agentsCache || []).forEach((agent) => {
        const label = agentDisplayName(agent) || agent.id;
        items.push({
          group: "切换节点",
          title: label,
          subtitle: `节点 ID：${agent.id}`,
          keywords: `node agent 节点 ${label} ${agent.id}`,
          icon: "i-server",
          badge: selectedAgentID === agent.id ? "当前" : "",
          badgeClass: "ui-badge--primary",
          priority: 14,
          run: () => {
            if (selectedAgentID !== agent.id) agentPicker.select(agent.id);
          },
        });
      });

      // 4. Curated Templates (quick install)
      if (canDeployNow() && window.DockerAppCatalog?.TEMPLATES) {
        window.DockerAppCatalog.TEMPLATES.forEach((tpl) => {
          if (tpl.id === "blank") return;
          items.push({
            group: "精选模板",
            title: `一键部署：${tpl.name}`,
            subtitle: tpl.tagline || "",
            keywords: `template install 模板 ${tpl.id} ${tpl.name} ${tpl.tagline} ${tpl.category}`,
            iconHtml: window.DockerAppCatalog.renderIconSVG(tpl.icon || "container", "ui-icon"),
            priority: query ? 28 : 5,
            run: async () => {
              await openCreate();
              await applyCreateTemplate(tpl.id);
            },
          });
        });
      }
      return items;
    },
    onSelect: (item) => {
      if (item && typeof item.run === "function") void item.run();
    },
  })
  : null;

document.querySelector("#cmdk-trigger")?.addEventListener("click", () => commandPalette?.open());
document.querySelector("#sidebar-cmdk")?.addEventListener("click", () => commandPalette?.open());
document.addEventListener("keydown", (event) => {
  if ((event.metaKey || event.ctrlKey) && !event.altKey && !event.shiftKey && event.key.toLowerCase() === "k") {
    event.preventDefault();
    if (commandPalette?.isOpen()) commandPalette.close();
    else commandPalette?.open();
  }
});

(async () => {
  try {
    await loadAgents();
    if (primaryNavBar) primaryNavBar.hidden = false;
    syncPrimaryNavUI();
    if (restoreTarget && restoreTarget.primarySection === "automation") {
      const initialTab = restoreTarget.tab || "snapshots";
      restoreTarget = null;
      primarySection = "automation";
      syncPrimaryNavUI();
      await openBackupCenter(initialTab);
      void renderWorkspace().then(() => syncDeployToggleVisibility()).catch(() => {});
    } else if (restoreTarget && restoreTarget.primarySection === "resources") {
      const initialTab = restoreTarget.tab || "images";
      restoreTarget = null;
      await setPrimarySection("resources", { tab: initialTab });
      void renderWorkspace().then(() => syncDeployToggleVisibility()).catch(() => {});
    } else if (restoreTarget && restoreTarget.primarySection === "activity") {
      restoreTarget = null;
      await setPrimarySection("activity");
      void renderWorkspace().then(() => syncDeployToggleVisibility()).catch(() => {});
    } else {
      await renderWorkspace();
    }
    activityView.bootstrap();
    loadingNode.hidden = true;
  } catch (error) {
    loadingNode.hidden = true;
    if (error.denied) deniedNode.hidden = false;
    else {
      unavailableNode.hidden = false;
      unavailableNode.textContent = error.message || unavailableNode.textContent;
    }
  }
})();
