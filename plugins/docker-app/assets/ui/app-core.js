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
const detailUpdateBadge = document.querySelector("#detail-update-badge");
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
const logsUntilSelect = document.querySelector("#logs-until");
const logsTimestampsBtn = document.querySelector("#logs-timestamps");
const logsColorBtn = document.querySelector("#logs-color");
const logsJsonBtn = document.querySelector("#logs-json");
const logsRefreshIntervalSelect = document.querySelector("#logs-refresh-interval");
const logsLegacyBanner = document.querySelector("#logs-legacy-banner");
const logsUntilBanner = document.querySelector("#logs-until-banner");
const logsCopy = document.querySelector("#logs-copy");
const logsCopyFull = document.querySelector("#logs-copy-full");
const logsDownload = document.querySelector("#logs-download");
const logsDownloadFull = document.querySelector("#logs-download-full");
const logsWrapBtn = document.querySelector("#logs-wrap");
const logsFullscreenBtn = document.querySelector("#logs-fullscreen");
const logsSearchInput = document.querySelector("#logs-search");
const logsExcludeInput = document.querySelector("#logs-exclude");
const logsRegexBtn = document.querySelector("#logs-regex");
const logsMatchCount = document.querySelector("#logs-match-count");
const logsMatchPrev = document.querySelector("#logs-match-prev");
const logsMatchNext = document.querySelector("#logs-match-next");
const logsMatchesOnlyBtn = document.querySelector("#logs-matches-only");
const logsContextLinesSelect = document.querySelector("#logs-context-lines");
const logsRegexError = document.querySelector("#logs-regex-error");
const logsLevelFilterNode = document.querySelector("#logs-level-filter");
const logsTruncatedBanner = document.querySelector("#logs-truncated-banner");
const logsFilterBanner = document.querySelector("#logs-filter-banner");
const logsFilterSummary = document.querySelector("#logs-filter-summary");
const logsFilterClear = document.querySelector("#logs-filter-clear");
const logsShell = document.querySelector(".logs-terminal-shell");
const logsJumpLatestBtn = document.querySelector("#logs-jump-latest");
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
const confirmImpact = document.querySelector("#confirm-impact");
const confirmDiff = document.querySelector("#confirm-diff");
const confirmTokenBox = document.querySelector("#confirm-token-box");
const confirmTokenLabel = document.querySelector("#confirm-token-label");
const confirmTokenInput = document.querySelector("#confirm-token-input");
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
// Escape in an open select closes its picker. Browsers with stylable selects
// pass the same key press on to the dialog, which would drop the user's edits.
let pickerEscape = false;
document.addEventListener("keydown", (event) => {
  if (event.key !== "Escape") return;
  const field = event.target instanceof Element ? event.target.closest("select") : null;
  pickerEscape = Boolean(field && CSS.supports("selector(:open)") && field.matches(":open"));
}, true);
document.addEventListener("keyup", () => { pickerEscape = false; }, true);
document.addEventListener("cancel", (event) => {
  if (!pickerEscape || !(event.target instanceof HTMLDialogElement)) return;
  pickerEscape = false;
  event.preventDefault();
  event.stopImmediatePropagation();
}, true);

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

const askConfirm = async ({
  title,
  body,
  impact = null,
  diff = null,
  requireToken = "",
  tokenLabel = "",
  confirm = "确定",
  cancel = "取消",
  danger = false,
  hideConfirm = false,
} = {}) => {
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
  if (confirmImpact) {
    confirmImpact.replaceChildren();
    const items = Array.isArray(impact) ? impact.filter((entry) => entry && (entry.label || entry.detail)) : [];
    items.forEach((entry) => {
      const li = document.createElement("li");
      li.className = "confirm-impact-item";
      li.dataset.tone = entry.tone || "info";
      if (entry.label) {
        const lbl = document.createElement("span");
        lbl.className = "confirm-impact-item__label";
        lbl.textContent = entry.label;
        li.append(lbl);
      }
      if (entry.detail) {
        const det = document.createElement("span");
        det.className = "confirm-impact-item__detail";
        det.textContent = entry.detail;
        li.append(det);
      }
      confirmImpact.append(li);
    });
    confirmImpact.hidden = confirmImpact.childElementCount === 0;
  }
  if (confirmDiff) {
    confirmDiff.replaceChildren();
    if (diff) {
      if (Array.isArray(diff)) diff.forEach((n) => { if (n) confirmDiff.append(n); });
      else confirmDiff.append(diff);
      confirmDiff.hidden = confirmDiff.childElementCount === 0;
    } else {
      confirmDiff.hidden = true;
    }
  }
  const expectedToken = String(requireToken || "").trim();
  let onTokenInput = null;
  if (confirmTokenBox && confirmTokenInput) {
    if (expectedToken && !hideConfirm) {
      confirmTokenBox.hidden = false;
      if (confirmTokenLabel) confirmTokenLabel.textContent = tokenLabel || `输入 ${expectedToken} 以确认操作`;
      confirmTokenInput.value = "";
      confirmTokenInput.placeholder = expectedToken;
      onTokenInput = () => {
        if (confirmOk) confirmOk.disabled = confirmTokenInput.value.trim() !== expectedToken;
      };
      confirmTokenInput.addEventListener("input", onTokenInput);
    } else {
      confirmTokenBox.hidden = true;
      confirmTokenInput.value = "";
    }
  }
  if (confirmOk) {
    confirmOk.textContent = confirm;
    confirmOk.dataset.danger = danger ? "true" : "false";
    confirmOk.hidden = !!hideConfirm;
    confirmOk.disabled = Boolean(expectedToken && !hideConfirm);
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
      if (onTokenInput && confirmTokenInput) confirmTokenInput.removeEventListener("input", onTokenInput);
      if (confirmImpact) { confirmImpact.replaceChildren(); confirmImpact.hidden = true; }
      if (confirmDiff) { confirmDiff.replaceChildren(); confirmDiff.hidden = true; }
      if (confirmTokenBox) confirmTokenBox.hidden = true;
      if (confirmTokenInput) confirmTokenInput.value = "";
      if (confirmOk) confirmOk.disabled = false;
      showStatus(previous, previousState === "failed", previousState);
      resolve(confirmDialog.returnValue === "ok");
    };
    confirmDialog.addEventListener("close", onClose, { once: true });
    openDialog(confirmDialog, confirmCancel);
  });
};

let busy = false;
let busyFocusTarget = null;
const busyApps = new Set();
const busyScopes = new Map();
const isAppBusyLocal = (appID) => Boolean(appID && busyApps.has(appID));
const isScopeBusy = (scope) => Boolean(scope && busyScopes.has(scope));
const hasAnyLocalBusy = () => busyApps.size > 0 || busyScopes.size > 0;
const ALL_NODES_ID = "__all__";
let selectedAgentID = "";
let agentsCache = [];
let engineReady = false;
let appReadOnly = false;
// A late response from an earlier session must not re-enable privileged actions.
// Reloading the page obtains a fresh permission projection.
function applyAppAccess(access) {
  if (appReadOnly || access?.can_read !== true || access.can_write !== false) return;
  appReadOnly = true;
  document.documentElement.setAttribute("data-app-readonly", "");
  document.querySelector("#app-readonly").hidden = false;
  envEditors.compose?.syncFromTextarea({ initial: true });
  document.querySelectorAll("#compose-form textarea").forEach((field) => { field.readOnly = true; });
  document.querySelectorAll("#backup-center-view .auto-form input, #backup-center-view .auto-form select")
    .forEach((field) => { field.disabled = true; });
  document.querySelectorAll("#tab-logs, #tab-files").forEach((tab) => { tab.disabled = true; });
  batchMode = false;
  batchSelected.clear();
  conditionalApiCache?.clear();
  if (view === "detail" && (detailSection === "logs" || detailSection === "files")) {
    void setDetailSection("overview");
  }
}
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
const LOG_PREFS_KEY = "nre.docker-app.log_prefs";
const VALID_LOG_TAILS = [100, 200, 500, 1000, 2000];
const VALID_LOG_REFRESH_MS = [0, 2000, 4000, 10000];
const loadLogPrefs = () => {
  const defaults = { tail: 200, timestamps: false, color: false, wrap: true, json: false, refreshMs: 4000 };
  try {
    const raw = localStorage.getItem(LOG_PREFS_KEY);
    if (!raw) return defaults;
    const parsed = JSON.parse(raw);
    if (!parsed || typeof parsed !== "object") return defaults;
    const tail = Number(parsed.tail);
    const refreshMs = Number(parsed.refreshMs);
    return {
      tail: VALID_LOG_TAILS.includes(tail) ? tail : defaults.tail,
      timestamps: typeof parsed.timestamps === "boolean" ? parsed.timestamps : defaults.timestamps,
      color: typeof parsed.color === "boolean" ? parsed.color : defaults.color,
      wrap: typeof parsed.wrap === "boolean" ? parsed.wrap : defaults.wrap,
      json: typeof parsed.json === "boolean" ? parsed.json : defaults.json,
      refreshMs: VALID_LOG_REFRESH_MS.includes(refreshMs) ? refreshMs : defaults.refreshMs,
    };
  } catch (_err) {
    return defaults;
  }
};
const initialLogPrefs = loadLogPrefs();
let logsPaused = false;
let logsFollowing = true;
let logsScrollingByReader = false;
let logsTimer = null;
let logsTail = initialLogPrefs.tail;
let logsSince = "";
let logsUntil = "";
let logsTimestamps = initialLogPrefs.timestamps;
let logsColor = initialLogPrefs.color;
let logsJsonMode = initialLogPrefs.json;
let logsRefreshMs = initialLogPrefs.refreshMs;
let logsUntilUnsupportedAgents = new Set();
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
let logsExcludeQuery = "";
let logsSearchRegex = false;
let logsMatchesOnly = false;
let logsContextLines = 0;
let logsLevelFilter = "all";
let logsWrap = initialLogPrefs.wrap;
let logsFullscreen = false;
let logsActiveMatchIndex = -1;
const saveLogPrefs = () => {
  try {
    localStorage.setItem(LOG_PREFS_KEY, JSON.stringify({
      tail: logsTail,
      timestamps: logsTimestamps,
      color: logsColor,
      wrap: logsWrap,
      json: logsJsonMode,
      refreshMs: logsRefreshMs,
    }));
  } catch (_err) { /* ignore storage errors */ }
};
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

// The plugin has a 30 s RPC budget. Allow extra time on the browser leg,
// including reading the response body. Never replay mutations on a timeout.
const readPanelResponse = async (path, options, readOnly) => {
  const parent = options.signal;
  const controller = new AbortController();
  const signal = controller.signal;
  const abort = () => controller.abort();
  if (parent?.aborted) abort();
  else parent?.addEventListener("abort", abort, { once: true });
  const timer = setTimeout(abort, readOnly ? 45000 : 90000);
  try {
    const response = await fetch(path, { credentials: "same-origin", ...options, signal });
    let payload = {};
    if (response.status !== 304 && response.status !== 204) {
      try {
        payload = await response.json();
        if (!payload || typeof payload !== "object") throw new Error();
      } catch (error) {
        if (signal?.aborted) throw error;
        if (response.ok) {
          throw Object.assign(new Error(readOnly ? "响应不完整，请重试" : "响应不完整，请刷新核对操作结果"), { status: 502 });
        }
        payload = {};
      }
    }
    if (signal.aborted) throw new DOMException("Aborted", "AbortError");
    if (response.ok && String(path).startsWith("api/")) applyAppAccess(payload.access);
    return { response, payload };
  } catch (error) {
    if (parent?.aborted) throw new DOMException("Aborted", "AbortError");
    if (signal.aborted) {
      const message = readOnly ? "读取超时，请重试" : "操作响应超时，请刷新核对结果";
      throw Object.assign(new Error(message), { status: 504 });
    }
    throw error;
  } finally {
    clearTimeout(timer);
    parent?.removeEventListener("abort", abort);
  }
};

const panelJSON = async (path, options = {}) => {
  const readOnly = !options.method || options.method === "GET";
  const cacheable = readOnly && /^api\/apps(?:\/runtime-status)?(?:\?|$)/.test(path)
    && !/[?&]refresh=1(?:&|$)/.test(path);
  const cache = cacheable ? conditionalApiCache?.begin(path) : null;
  const request = (extra) => readPanelResponse(path, {
    ...options,
    headers: { ...panelAuthHeaders(), ...extra, ...(options.headers || {}) },
  }, readOnly);
  let { response, payload } = await request(cache?.headers);
  if (response.status === 304 && cache) {
    const cached = cache.resolve();
    if (cached) return cached;
    ({ response, payload } = await request());
  }
  if (response.status === 401 || response.status === 403) {
    conditionalApiCache?.clear();
    throw Object.assign(new Error(payload.error || payload.message || "无权访问"), { denied: true, status: response.status });
  }
  if (!response.ok) {
    throw Object.assign(new Error(payload.error || payload.message || "请求失败"), { status: response.status });
  }
  cache?.record(response, payload);
  return payload;
};

const sendPluginJSON = async (path, body, options = {}) => {
  if (appReadOnly) throw Object.assign(new Error("当前账号只读"), { status: 403, denied: true });
  const readOnly = options.readOnly === true;
  if (!readOnly) conditionalApiCache?.clear();
  try {
    const { response, payload } = await readPanelResponse(path, {
      method: options.method || "POST",
      signal: options.signal,
      headers: { ...panelAuthHeaders(), "X-NRE-Operation-Key": newOperationKey() },
      body: body === undefined ? undefined : JSON.stringify(body),
    }, readOnly);
    if (!response.ok) {
      throw Object.assign(new Error(payload.error || payload.message || "保存失败"), {
        status: response.status,
        preview: payload.preview,
        yamlError: payload.yaml_error,
        portConflicts: payload.port_conflicts,
        variables: payload.variables,
        lintFindings: payload.lint_findings,
        composeEngineCheck: payload.compose_engine_check,
        hasMessage: Boolean(payload.error || payload.message),
      });
    }
    return payload;
  } finally {
    if (!readOnly) conditionalApiCache?.clear();
  }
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

const composePrivateKeyPEMRe = /-----BEGIN [A-Z0-9 ]*PRIVATE KEY-----[\s\S]*?-----END [A-Z0-9 ]*PRIVATE KEY-----/g;
const composeUrlUserInfoRe = /([a-z][a-z0-9+.-]*:\/\/)([^:@/\s]*):([^@/\s]+)@/gi;
const composeAuthHeaderRe = /\b(bearer|basic)\s+[A-Za-z0-9._~+/=-]+/gi;
const composeAwsAccessKeyRe = /\bAKIA[0-9A-Z]{16}\b/g;
const composeSecretAssignRe = /((?:password|passwd|secret|token|key|credential|authorization)[=:\s]+)[^\s,;]+/gi;
const composeDeploySecretRe = /\b(password|passwd|secret|token|access_key)\s*[:=]\s*\S+/gi;

const redactComposeLine = (line) => {
  let out = String(line || "");
  if (!out) return "";
  out = out.replace(composeUrlUserInfoRe, "$1***:***@");
  out = out.replace(composeAuthHeaderRe, "$1 ***");
  out = out.replace(composeAwsAccessKeyRe, "***");
  const envAssign = out.match(/^(\s*(?:-\s*)?)(["']?)((?:export\s+)?)([A-Za-z_][A-Za-z0-9_]*)\s*=(.*)$/);
  if (envAssign && isSensitiveEnvName(envAssign[4])) {
    const quote = envAssign[2] || "";
    const rawVal = envAssign[5] || "";
    const stripped = quote && rawVal.trim().endsWith(quote) ? rawVal.trim().slice(0, -quote.length) : rawVal.trim();
    if (stripped !== "") {
      out = `${envAssign[1] || ""}${quote}${envAssign[3] || ""}${envAssign[4]}=***${quote}`;
    }
  } else {
    const yamlMap = out.match(/^(\s*(?:-\s*)?)(["']?)([A-Za-z_][A-Za-z0-9_-]*)\2\s*:\s*(.+)$/);
    if (yamlMap && isSensitiveEnvName(yamlMap[3])) {
      const val = (yamlMap[4] || "").trim();
      if (val && !val.startsWith("#") && val !== "|" && val !== ">" && val !== "|-" && val !== ">-") {
        out = `${yamlMap[1] || ""}${yamlMap[2] || ""}${yamlMap[3]}${yamlMap[2] || ""}: ***`;
      }
    }
  }
  out = out.replace(composeSecretAssignRe, "$1***");
  out = out.replace(composeDeploySecretRe, "$1=***");
  return out;
};

const redactComposeText = (text) => {
  const normalized = String(text || "").replace(/\r\n/g, "\n").replace(/\r/g, "\n");
  if (!normalized) return "";
  return normalized
    .replace(composePrivateKeyPEMRe, "***")
    .split("\n")
    .map((line) => redactComposeLine(line))
    .join("\n");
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
    const displayText = options.redactCompose
      ? redactComposeLine(entry.text)
      : (options.redactEnv ? redactDotEnvLine(entry.text) : entry.text);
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
      composeDiffContent.append(buildDiffSectionNode("compose.yaml", yamlDiff, { redactCompose: true }));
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

const toggleControlsDisabled = (root, disabled) => {
  if (!root) return;
  root.querySelectorAll("button, input, textarea, select").forEach((node) => {
    if (node === copyScript || node === copyDaemon) return;
    if (disabled) {
      if (!node.hasAttribute("data-before-busy")) node.dataset.beforeBusy = String(node.disabled);
      node.disabled = true;
    } else if (node.hasAttribute("data-before-busy")) {
      node.disabled = node.dataset.beforeBusy === "true";
      delete node.dataset.beforeBusy;
    }
  });
};

const applyAppBusyDOM = (appID, isBusy) => {
  if (!appID) return;
  const escaped = typeof CSS !== "undefined" && typeof CSS.escape === "function" ? CSS.escape(appID) : appID.replace(/"/g, '\\"');
  document.querySelectorAll(`.app-card[data-id="${escaped}"]`).forEach((card) => {
    if (isBusy) {
      card.dataset.appBusy = "true";
      card.setAttribute("aria-busy", "true");
    } else {
      delete card.dataset.appBusy;
      card.removeAttribute("aria-busy");
    }
    toggleControlsDisabled(card, isBusy);
  });
  document.querySelectorAll(`#app-table-body tr[data-app-row="${escaped}"]`).forEach((row) => {
    if (isBusy) {
      row.dataset.appBusy = "true";
      row.setAttribute("aria-busy", "true");
    } else {
      delete row.dataset.appBusy;
      row.removeAttribute("aria-busy");
    }
    toggleControlsDisabled(row, isBusy);
  });
  if (detailPanel) {
    if (isBusy && detailApp && detailApp.id === appID) {
      detailPanel.dataset.appBusy = "true";
      detailPanel.dataset.busyAppId = appID;
      detailPanel.setAttribute("aria-busy", "true");
      toggleControlsDisabled(detailPanel.querySelector(".detail-head-actions"), true);
      toggleControlsDisabled(overviewPanel, true);
      if (composeSubmit) {
        if (!composeSubmit.hasAttribute("data-before-busy")) composeSubmit.dataset.beforeBusy = String(composeSubmit.disabled);
        composeSubmit.disabled = true;
      }
    } else if (!isBusy && (detailPanel.dataset.busyAppId === appID || !detailApp || detailApp.id === appID)) {
      delete detailPanel.dataset.appBusy;
      delete detailPanel.dataset.busyAppId;
      detailPanel.removeAttribute("aria-busy");
      toggleControlsDisabled(detailPanel.querySelector(".detail-head-actions"), false);
      toggleControlsDisabled(overviewPanel, false);
      if (composeSubmit && composeSubmit.hasAttribute("data-before-busy")) {
        composeSubmit.disabled = composeSubmit.dataset.beforeBusy === "true";
        delete composeSubmit.dataset.beforeBusy;
      }
    }
  }
};

const setAppBusy = (appID, next, statusMessage) => {
  if (!appID) return;
  if (next) {
    if (!busyApps.has(appID)) {
      busyFocusTarget = document.activeElement;
      readVersion += 1;
      workspaceSeq += 1;
      detailRequest += 1;
    }
    busyApps.add(appID);
    if (statusMessage !== false) showStatus(statusMessage || "正在执行操作…", false, "running");
    applyAppBusyDOM(appID, true);
  } else {
    busyApps.delete(appID);
    applyAppBusyDOM(appID, false);
    if (!document.querySelector("dialog[open]") && busyFocusTarget) {
      const target = busyFocusTarget;
      busyFocusTarget = null;
      if (target?.isConnected && !target.disabled && target.getClientRects().length) target.focus();
    }
  }
};

const setScopeBusy = (scope, root, next, statusMessage) => {
  if (!scope) return;
  if (next) {
    if (!busyScopes.has(scope)) {
      busyFocusTarget = document.activeElement;
      readVersion += 1;
      workspaceSeq += 1;
      detailRequest += 1;
    }
    busyScopes.set(scope, root || null);
    if (statusMessage !== false) showStatus(statusMessage || "正在执行操作…", false, "running");
    if (root) {
      root.dataset.scopeBusy = "true";
      root.setAttribute("aria-busy", "true");
      toggleControlsDisabled(root, true);
    }
  } else {
    const prevRoot = root || busyScopes.get(scope) || null;
    busyScopes.delete(scope);
    if (prevRoot) {
      delete prevRoot.dataset.scopeBusy;
      prevRoot.removeAttribute("aria-busy");
      toggleControlsDisabled(prevRoot, false);
    }
    if (scope === "files" && typeof syncSelectionActions === "function") syncSelectionActions();
    if (!document.querySelector("dialog[open]") && busyFocusTarget) {
      const target = busyFocusTarget;
      busyFocusTarget = null;
      if (target?.isConnected && !target.disabled && target.getClientRects().length) target.focus();
    }
  }
};

// Scoped busy helper (replaces legacy full-workspace global lock).
const setBusy = (next, statusMessage, options = {}) => {
  if (options && options.appId) {
    setAppBusy(options.appId, next, statusMessage);
    return;
  }
  if (options && options.scope) {
    setScopeBusy(options.scope, options.root || null, next, statusMessage);
    return;
  }
  if (next && statusMessage !== false) {
    readVersion += 1;
    workspaceSeq += 1;
    detailRequest += 1;
    showStatus(statusMessage || "正在执行操作…", false, "running");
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

// An open node selector and the workspace may probe a node concurrently.
// Only the latest probe for each node can publish readiness.
const engineProbes = new Map();
const requestEngine = async (agentID, { signal, force = false } = {}) => {
  const token = { signal };
  engineProbes.set(agentID, token);
  try {
    const url = `api/engine?agent_id=${encodeURIComponent(agentID)}${force ? "&refresh=1" : ""}`;
    const { engine } = await panelJSON(url, { signal });
    if (!signal?.aborted && engineProbes.get(agentID) === token) rememberEngine(agentID, engine);
    return engine || null;
  } catch (error) {
    if (!isAbortError(error) && engineProbes.get(agentID) === token) engineCache.delete(agentID);
    throw error;
  } finally {
    if (engineProbes.get(agentID) === token) engineProbes.delete(agentID);
  }
};

const probeEngine = async (agentID, options = {}) => {
  if (!agentID || options.signal?.aborted) return null;
  const cached = cachedEngine(agentID);
  if (cached && !options.force) return cached;
  const active = engineProbes.get(agentID);
  if (options.skipInFlight && active && !active.signal?.aborted) return null;
  try {
    return await requestEngine(agentID, options);
  } catch {
    return null;
  }
};

const probeEngines = async (agentIDs, onDone, options = {}) => {
  const pending = [...new Set(agentIDs)].filter((id) => id && (options.force || !cachedEngine(id)));
  if (!pending.length) return;
  let index = 0;
  const workers = Array.from({ length: Math.min(ENGINE_PROBE_CONCURRENCY, pending.length) }, async () => {
    while (index < pending.length && !options.signal?.aborted) {
      await probeEngine(pending[index++], options);
      if (!options.signal?.aborted) options.onProgress?.();
    }
  });
  await Promise.all(workers);
  if (!options.signal?.aborted) onDone?.();
};

const engineMark = (state) => {
  const node = document.createElement("span");
  node.className = "agent-search-select__engine";
  node.dataset.state = state.state;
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
  trigger.setAttribute("aria-haspopup", "dialog");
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
  dropdown.id = "workspace-node-menu";
  dropdown.setAttribute("role", "dialog");
  dropdown.setAttribute("aria-label", placeholder);
  trigger.setAttribute("aria-controls", dropdown.id);
  let probes = null;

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
  list.setAttribute("role", "listbox");
  list.setAttribute("aria-label", placeholder);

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
    const engine = isAgentOnline(agent) ? cachedEngine(agent.id) : null;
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
    trigger.focus({ preventScroll: true });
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
    list.scrollTop = 0;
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
      name.textContent = "清除选择";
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
      meta.textContent = isAgentOnline(agent) ? timeAgo(agent.last_seen_at) || "在线" : "离线";
      option.append(dot, name, meta);
      const engine = isAgentOnline(agent) ? cachedEngine(agent.id) : null;
      if (engine) option.append(engineMark(engine));
      option.addEventListener("click", () => emitChange(agent.id));
      list.append(option);
    });
  };

  picker.close = () => {
    probes?.abort();
    probes = null;
    picker.open = false;
    picker.search = "";
    picker.statusFilter = "";
    picker.sortBy = "last_seen";
    searchInput.value = "";
    dropdown.hidden = true;
    list.replaceChildren();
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
    const online = new Set(agentsCache.filter(isAgentOnline).map((agent) => agent.id));
    list.querySelectorAll("[data-agent-id]").forEach((option) => {
      option.setAttribute("aria-selected", option.dataset.agentId === picker.selected ? "true" : "false");
      if (option.dataset.agentId === ALL_NODES_ID) return;
      const engine = online.has(option.dataset.agentId) && cachedEngine(option.dataset.agentId);
      const previous = option.querySelector(".agent-search-select__engine");
      if (!engine) {
        previous?.remove();
        return;
      }
      if (previous?.dataset.ready === String(engine.ready) && previous.dataset.state === engine.state) return;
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
    probes = new AbortController();
    const targets = filteredAgents().filter(isAgentOnline).slice(0, 12)
      .map((agent) => agent.id);
    void probeEngines(targets, null, { signal: probes.signal, skipInFlight: true, onProgress: () => picker.refresh() });
  });

  searchInput.addEventListener("input", () => {
    picker.search = searchInput.value;
    renderList();
  });

  dropdown.addEventListener("keydown", (event) => {
    if (event.isComposing) return;
    if (event.key === "Escape") {
      event.preventDefault();
      event.stopPropagation();
      picker.close();
      trigger.focus();
      return;
    }
    if (event.target !== searchInput && !list.contains(event.target)) return;
    if (event.key === "Enter" && event.target === searchInput && list.childElementCount === 1) {
      event.preventDefault();
      list.querySelector('[role="option"]')?.click();
      return;
    }
    if (event.key === "ArrowDown" || event.key === "ArrowUp") {
      event.preventDefault();
      const down = event.key === "ArrowDown";
      const target = event.target === searchInput
        ? (down ? list.firstElementChild : list.lastElementChild)
        : (down ? event.target.nextElementSibling : event.target.previousElementSibling);
      if (target?.matches('[role="option"]')) target.focus();
      else searchInput.focus();
    }
  });

  root.addEventListener("focusout", (event) => {
    if (picker.open && event.relatedTarget && !root.contains(event.relatedTarget)) picker.close();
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
  if (listNode.dataset.stale === "true" || !isAppNodeOnline(app)) return false;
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
  } else if (select === createAgentSelect) {
    const placeholder = new Option("请选择部署节点", "");
    placeholder.disabled = true;
    select.prepend(placeholder);
    select.value = "";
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

const paintCodeEditor = (textarea) => {
  if (window.DockerAppEditor) window.DockerAppEditor.paintCodeEditor(textarea);
};
const setEditorErrorLine = (textarea, lineNumber) => {
  if (window.DockerAppEditor) window.DockerAppEditor.setEditorErrorLine(textarea, lineNumber);
};
const openEditorFindBar = (textarea) => {
  if (window.DockerAppEditor) window.DockerAppEditor.openFindBar(textarea);
};
const indentCodeEditor = (textarea, unindent) => {
  if (window.DockerAppEditor) window.DockerAppEditor.indentCodeEditor(textarea, unindent);
};
const mountCodeEditor = (textarea) => {
  if (window.DockerAppEditor) window.DockerAppEditor.mountCodeEditor(textarea);
};
