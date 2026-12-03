// Theme resolution is owned by ui-kit.js: host mode follows localStorage.theme,
// migrates legacy host values, and writes data-theme/data-theme-family before paint.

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
const restoreDialog = document.querySelector("#restore-dialog");
const restoreAgent = document.querySelector("#restore-agent");
const composeForm = document.querySelector("#compose-form");
const composeSubmit = document.querySelector("#compose-submit");
const logsService = document.querySelector("#logs-service");
const logsRefresh = document.querySelector("#logs-refresh");
const logsPause = document.querySelector("#logs-pause");
const logsFollow = document.querySelector("#logs-follow");
const logsCopy = document.querySelector("#logs-copy");
const logsDownload = document.querySelector("#logs-download");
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
let selectedAgentID = "";
let agentsCache = [];
let engineReady = false;
let agentOnline = false;
let lastEngine = null;
let workspaceSeq = 0;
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
let logsLoaded = false;
let logsSnapshotKey = "";
let logsSeq = 0;
let filesDirty = false;
let filesEditorOpen = false;
let filesMountedFor = "";
let composeFilledFor = "";
let composeDraftOwner = "";
let syncSelectionActions = () => {};
const engineCache = new Map();
const ENGINE_CACHE_MS = 15000;
const ENGINE_PROBE_CONCURRENCY = 3;
const LOG_REFRESH_MS = 4000;
const OFFICIAL_INSTALL_SCRIPT = "curl -fsSL https://get.docker.com | sh";
const COMPOSE_TEMPLATES = {
  blank: { compose: "" },
  site: {
    id: "site",
    compose: "services:\n  web:\n    image: nginx:1.27\n    ports:\n      - \"8080:80\"\n    volumes:\n      - ./html:/usr/share/nginx/html\n",
  },
  media: {
    id: "media",
    compose: "services:\n  media:\n    image: jellyfin/jellyfin:latest\n    ports:\n      - \"8096:8096\"\n    volumes:\n      - ./config:/config\n      - ./media:/media\n",
  },
  files: {
    id: "files",
    compose: "services:\n  files:\n    image: filebrowser/filebrowser:latest\n    ports:\n      - \"8080:80\"\n    volumes:\n      - ./data:/srv\n",
  },
};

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
  const response = await fetch(path, {
    credentials: "same-origin",
    ...options,
    headers: { ...panelAuthHeaders(), ...(options.headers || {}) },
  });
  const payload = await response.json().catch(() => ({}));
  if (response.status === 403) {
    throw Object.assign(new Error(payload.error || payload.message || "无权访问"), { denied: true, status: 403 });
  }
  if (!response.ok) {
    throw Object.assign(new Error(payload.error || payload.message || "请求失败"), { status: response.status });
  }
  return payload;
};

const sendPluginJSON = async (path, body) => {
  const response = await fetch(path, {
    method: "POST",
    credentials: "same-origin",
    headers: {
      ...panelAuthHeaders(),
      "X-NRE-Operation-Key": newOperationKey(),
    },
    body: JSON.stringify(body),
  });
  const payload = await response.json().catch(() => ({}));
  if (!response.ok) {
    throw Object.assign(new Error(payload.error || payload.message || "保存失败"), {
      status: response.status,
      preview: payload.preview,
    });
  }
  return payload;
};

const requiresRiskConfirm = (preview) => {
  const items = Array.isArray(preview && preview.items) ? preview.items : [];
  return items.some((item) => item.kind === "privileged" || item.kind === "host-mount" || item.kind === "capability");
};

const riskConfirmBody = (preview) => {
  const labels = {
    privileged: "特权模式",
    "host-mount": "宿主机挂载",
    capability: "额外权限",
    network: "网络",
    volume: "数据卷",
    rule: "规则",
  };
  const items = Array.isArray(preview && preview.items) ? preview.items : [];
  if (!items.length) return "该配置包含高风险项。";
  return items.map((item) => `${labels[item.kind] || item.kind}${item.target ? `：${item.target}` : ""}`).join("\n");
};

const confirmComposeRisk = async (preview, target) => {
  if (!requiresRiskConfirm(preview)) return true;
  const agent = agentsCache.find((agent) => agent.id === target.agent_id);
  const ok = await askConfirm({
    title: "确认高风险配置",
    body: `节点 ${agentDisplayName(agent) || target.agent_id} · 应用 ${target.id}\n${riskConfirmBody(preview)}`,
    confirm: "继续",
    cancel: "取消",
    danger: true,
  });
  if (!ok) showStatus("已取消，应用未更改。", false);
  return ok;
};

const deployComposePayload = async (payload) => {
  const previewed = await sendPluginJSON("api/apps/preview", {
    id: payload.id,
    agent_id: payload.agent_id,
    compose: payload.compose,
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
  const roots = [workspaceNode, contextNode, createPanel, document.querySelector(".page-head")].filter(Boolean);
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
    return cached || null;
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

const selectedAgent = () => agentsCache.find((agent) => agent.id === selectedAgentID) || null;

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

const highlighterFor = (lang) => {
  if (lang === "env") return highlightEnv;
  if (lang === "yaml") return highlightYaml;
  return (source) => escapeHtml(source);
};

const paintCodeEditor = (textarea) => {
  const wrap = textarea && textarea.closest(".code-editor");
  const layer = wrap ? wrap.querySelector(".code-editor__highlight") : null;
  if (!textarea || !layer) return;
  const lang = highlighterFor(wrap.dataset.lang);
  layer.innerHTML = `${lang(textarea.value)}\n`;
  layer.scrollTop = textarea.scrollTop;
  layer.scrollLeft = textarea.scrollLeft;
  const gutter = wrap.querySelector(".code-editor__gutter");
  const lineCount = textarea.value ? textarea.value.split("\n").length : 1;
  if (gutter) {
    if (Number(gutter.dataset.lines) !== lineCount) {
      gutter.textContent = Array.from({ length: lineCount }, (_, index) => index + 1).join("\n");
      gutter.dataset.lines = String(lineCount);
    }
    gutter.scrollTop = textarea.scrollTop;
  }
  const card = wrap.closest(".editor-card");
  const meta = card ? card.querySelector("[data-editor-lines]") : null;
  if (meta) {
    meta.textContent = textarea.value.trim() ? `${lineCount} 行` : "";
  }
};

const CODE_INDENT = "  ";

const indentCodeEditor = (textarea, unindent) => {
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
    if (field.type === "checkbox") field.checked = value;
    else { field.value = value; if (field.tagName === "TEXTAREA") paintCodeEditor(field); }
  });
  updateDraftIndicators();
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
  const revert = document.querySelector("#compose-revert");
  if (revert) revert.hidden = !composeDraft.dirty;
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
[createForm, composeForm].forEach((form) => {
  const changed = () => {
    (form === createForm ? createDraft : composeDraft).touch();
    updateDraftIndicators();
    if (form === createForm) {
      updateCreateSummary();
      updateCreateIDHint();
    }
  };
  form.addEventListener("input", changed);
  form.addEventListener("change", changed);
  form.querySelectorAll("[data-editor-copy]").forEach((button) => {
    button.addEventListener("click", () => {
      const target = form.querySelector(`textarea[name="${button.dataset.editorCopy}"]`);
      if (!target || !target.value) {
        showStatus("当前内容为空，无需复制。", true);
        return;
      }
      copyText(target.value).then(() => flashCopied(button)).catch((error) => showStatus(error.message, true));
    });
  });
});
document.querySelector("#compose-revert")?.addEventListener("click", async () => {
  if (busy || !composeDraft.dirty) return;
  if (await confirmDiscardDrafts(["compose"])) {
    showFormFeedback(composeForm, "已还原到上次保存的 Compose 配置。", "info");
    showStatus("已还原未保存的 Compose 更改。", false);
  }
});
window.addEventListener("beforeunload", (event) => {
  if (!activeDrafts().some((item) => item.active && item.draft?.dirty)) return;
  event.preventDefault();
  event.returnValue = "";
});

const markCreateTemplate = (name) => {
  const root = createTemplates || createPanel;
  if (!root) return;
  root.querySelectorAll("[data-template]").forEach((button) => {
    button.setAttribute("aria-pressed", button.dataset.template === name ? "true" : "false");
  });
};

const applyCreateTemplate = async (name) => {
  const template = COMPOSE_TEMPLATES[name];
  if (!template || !composeInput || busy) return;
  if (composeInput.value !== createDraft.baseline.compose && !(await confirmDiscardDrafts(["create"], { discard: false }))) return;
  composeInput.value = template.compose || "";
  createDraft.touch();
  paintCodeEditor(composeInput);
  markCreateTemplate(name);
  updateDraftIndicators();
  updateCreateSummary();
  composeInput.focus();
};

const openCreate = async () => {
  if (!engineReady || !agentOnline) return;
  if (view === "detail" && !(await leaveDetail())) return;
  advanceNavigation();
  if (createTitle) createTitle.textContent = "部署应用";
  if (createSubmit) createSubmit.textContent = "部署";
  if (idInput) {
    idInput.value = "";
    idInput.readOnly = false;
  }
  if (composeInput) {
    composeInput.value = "";
    paintCodeEditor(composeInput);
  }
  if (envInput) {
    envInput.value = "";
    paintCodeEditor(envInput);
  }
  if (autoUpdateInput) autoUpdateInput.checked = false;
  markCreateTemplate("blank");
  createDraft.capture();
  updateDraftIndicators();
  updateCreateSummary();
  updateCreateIDHint();
  document.querySelector("#create-context").textContent = `目标节点：${agentDisplayName(selectedAgent())}`;
  showFormFeedback(createForm, "");
  clearFormFieldFeedback(createForm);
  createPanel.hidden = false;
  openDialog(createPanel, idInput);
  syncListPanel();
  if (idInput) idInput.focus();
};

const closeCreate = () => {
  if (createPanel && !createPanel.hidden) advanceNavigation();
  if (createForm) createForm.reset();
  createDraft.capture();
  updateDraftIndicators();
  if (idInput) idInput.readOnly = false;
  if (createTitle) createTitle.textContent = "部署应用";
  if (createSubmit) createSubmit.textContent = "部署";
  if (createPanel) {
    if (createPanel.open) createPanel.close();
    createPanel.hidden = true;
  }
  markCreateTemplate("blank");
  requestAnimationFrame(() => {
    paintCodeEditor(composeInput);
    paintCodeEditor(envInput);
  });
  syncListPanel();
};

const syncListPanel = () => {
  const hasApps = listNode && listNode.children.length > 0;
  const inDetail = view === "detail";
  if (emptyNode) emptyNode.hidden = inDetail || !selectedAgentID || !engineReady || hasApps;
  // The home page is the card list. The idle board only covers an empty node,
  // and opening an application replaces the cards instead of sitting beside them.
  if (listPanel) listPanel.hidden = false;
  if (detailPanel) detailPanel.hidden = !inDetail;
  if (detailIdle) detailIdle.hidden = inDetail || !selectedAgentID || hasApps;
  if (workspaceNode) workspaceNode.dataset.view = inDetail ? "detail" : "list";
  const catalogSearch = document.querySelector("#app-search");
  if (catalogSearch) {
    catalogSearch.placeholder = inDetail ? "搜索应用、服务或镜像" : "搜索应用、服务、镜像或域名";
  }
  if (workspaceHead) workspaceHead.hidden = false;
  if (inventoryChipsNode) inventoryChipsNode.hidden = !hasApps;
  const canOperate = selectedAgentID && engineReady && agentOnline;
  if (deployToggle) deployToggle.hidden = !canOperate;
  if (diskCleanup) diskCleanup.hidden = !canOperate;
};

const parseComposeServices = (compose) => {
  const services = [];
  const lines = String(compose || "").split(/\r?\n/);
  let inServices = false;
  let baseIndent = -1;
  for (const raw of lines) {
    if (!raw.trim() || /^\s*#/.test(raw)) continue;
    const indent = raw.match(/^\s*/)[0].length;
    if (!inServices) {
      if (indent === 0 && /^services\s*:/.test(raw.trim())) inServices = true;
      continue;
    }
    if (indent === 0) break;
    const match = raw.match(/^(\s+)([A-Za-z0-9._-]+)\s*:/);
    if (!match) continue;
    if (baseIndent === -1) baseIndent = match[1].length;
    if (match[1].length === baseIndent) services.push(match[2]);
  }
  return services;
};

const updateCreateSummary = () => {
  const summary = document.querySelector("#create-compose-summary");
  if (!summary || !composeInput) return;
  const source = composeInput.value || "";
  if (!source.trim()) {
    summary.hidden = true;
    summary.replaceChildren();
    return;
  }
  const services = parseComposeServices(source);
  const ports = parsePublishedPorts(source);
  const volumes = parseComposeVolumes(source);
  if (!services.length && !ports.length && !volumes.length) {
    summary.hidden = true;
    summary.replaceChildren();
    return;
  }
  summary.replaceChildren();
  const label = document.createElement("span");
  label.className = "compose-summary__label";
  label.textContent = "配置识别";
  summary.append(label);
  if (services.length) {
    const item = chip(`服务 ${services.slice(0, 3).join("、")}${services.length > 3 ? ` +${services.length - 3}` : ""}`);
    item.dataset.tone = "primary";
    summary.append(item);
  }
  if (ports.length) {
    summary.append(chip(`端口 ${ports.slice(0, 4).map((port) => `:${port}`).join(" ")}${ports.length > 4 ? ` +${ports.length - 4}` : ""}`));
  }
  if (volumes.length) {
    summary.append(chip(`数据卷 ${volumes.length} 个`));
  }
  summary.hidden = false;
};

const updateCreateIDHint = () => {
  const hint = document.querySelector("#create-id-hint");
  if (!hint || !idInput) return;
  const value = idInput.value.trim();
  const existing = value && lastApps.some((item) => item && item.id === value);
  if (existing) {
    hint.textContent = `当前节点已存在应用 ${value}，提交后会更新该应用配置`;
    hint.dataset.tone = "warning";
  } else {
    hint.textContent = "小写字母、数字和连字符，例如 media-server";
    delete hint.dataset.tone;
  }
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

const flashCopied = (button) => {
  if (!button) return;
  const use = button.querySelector("svg use");
  const prevHref = use ? use.getAttribute("href") : "";
  const label = button.querySelector("span");
  const prevText = label ? label.textContent : "";
  button.dataset.copied = "true";
  if (use) use.setAttribute("href", "#i-check");
  if (label && prevText === "复制") label.textContent = "已复制";
  clearTimeout(button._copyTimer);
  button._copyTimer = setTimeout(() => {
    delete button.dataset.copied;
    if (use && prevHref) use.setAttribute("href", prevHref);
    if (label && prevText) label.textContent = prevText;
  }, 1500);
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
    copyText(value).then(() => flashCopied(button)).catch((error) => showStatus(error.message, true));
  });
  return button;
};

const postAppAction = async (app, action, body = {}) => {
  const payload = await sendPluginJSON(`api/apps/${encodeURIComponent(app.id)}/${action}`, body);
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

const formatFileSize = (size) => {
  const value = Number(size);
  if (!Number.isFinite(value) || value < 0) return "";
  if (value < 1024) return `${value} B`;
  return `${(value / 1024).toFixed(1)} KiB`;
};

const editorLangFor = (name) => {
  const lower = String(name || "").toLowerCase();
  if (lower.endsWith(".yml") || lower.endsWith(".yaml")) return "yaml";
  if (lower === ".env" || lower.endsWith(".env") || lower.includes(".env.")) return "env";
  return "text";
};

const postAppFiles = async (app, body) => {
  const path = relativeWorkspacePath(body.path);
  if (!path) throw new Error(workspacePathError);
  const payload = { action: body.action, path };
  if (Object.prototype.hasOwnProperty.call(body, "content")) payload.content = body.content;
  return sendPluginJSON(`api/apps/${encodeURIComponent(app.id)}/files`, payload);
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
  const browser = section.querySelector("#files-browser") || section.querySelector(".files-browser");
  const breadcrumb = section.querySelector("#files-breadcrumb") || section.querySelector(".files-breadcrumb");
  const upBtn = section.querySelector("#files-up");
  const listEl = section.querySelector("#files-list") || section.querySelector(".files-list");
  const emptyEl = section.querySelector(".files-empty");
  const filterInput = section.querySelector("#files-filter");
  const filterEmptyEl = section.querySelector(".files-filter-empty");
  const mkdirBtn = section.querySelector("#files-mkdir");
  const mkdirDialog = section.querySelector("#files-mkdir-dialog");
  const mkdirForm = section.querySelector("#files-mkdir-form");
  const mkdirName = section.querySelector("#files-mkdir-name");
  const newName = section.querySelector("#files-new-name");
  const newTextBtn = section.querySelector("#files-new-text");
  const newDialog = section.querySelector("#files-new-dialog");
  const newForm = section.querySelector("#files-new-form");
  const selectedLabel = section.querySelector("#files-selected");
  const editBtn = section.querySelector("#files-edit");
  const uploadBtn = section.querySelector("#files-upload");
  const uploadInput = section.querySelector("[data-files-input]");
  const downloadBtn = section.querySelector("#files-download");
  const deleteBtn = section.querySelector("#files-delete");
  const editor = section.querySelector("#files-editor") || section.querySelector(".files-editor");
  const editorName = section.querySelector("#files-editor-name");
  const dirtyMark = section.querySelector("#files-dirty") || section.querySelector(".files-dirty");
  const editorCopyBtn = section.querySelector("#files-editor-copy");
  const editorMeta = section.querySelector("#files-editor-meta");
  const closeBtn = section.querySelector("#files-editor-close");
  const editorInput = editor ? editor.querySelector("textarea") : null;
  const saveBtn = section.querySelector("#files-save");
  const binaryHint = section.querySelector("[data-files-binary]");
  if (editorInput) mountCodeEditor(editorInput);

  const applyFilesFilter = () => {
    if (!listEl) return;
    const query = (filterInput ? filterInput.value : "").trim().toLocaleLowerCase();
    const items = Array.from(listEl.querySelectorAll("li"));
    let shown = 0;
    items.forEach((item) => {
      const name = (item.dataset.name || item.dataset.path || "").toLocaleLowerCase();
      const visible = !query || name.includes(query);
      item.hidden = !visible;
      if (visible) shown += 1;
    });
    if (filterEmptyEl) filterEmptyEl.hidden = !items.length || shown > 0;
  };

  const syncEditorMeta = () => {
    if (!editorMeta || !editorInput) return;
    const text = editorInput.value || "";
    const lines = text ? text.split("\n").length : 1;
    const bytes = new TextEncoder().encode(text).length;
    editorMeta.textContent = `${lines} 行 · ${formatFileSize(bytes)} · Ctrl / ⌘ + S 保存`;
  };

  const fileKindFor = (entry) => {
    if (entry.dir) return "dir";
    const lower = String(entry.name || entry.path || "").toLowerCase();
    if (/\.(ya?ml|json|toml|ini|conf|env)$/.test(lower) || lower === ".env" || lower.includes(".env.")) return "config";
    return "file";
  };

  let app = null;
  let currentPath = ".";
  let selectedPath = "";
  let selectedName = "";
  let selectedDir = false;
  // R6: the editor owns the path it loaded. Row selection and the save target
  // both read from here, so a draft can never be written to another file.
  let editorPath = "";
  let editorLabel = "";
  let fileReadSequence = 0;
  let fileListSequence = 0;
  let boundOwner = "";
  let bindingVersion = 0;
  let listingSnapshot = null;
  let selectedOwner = "";
  let selectedBinding = 0;
  const namedTargets = new WeakMap();
  const ownerKey = (value) => value ? `${value.agent_id}/${value.id}` : "";
  const bindingCurrent = (owner = boundOwner, version = bindingVersion) => !!owner
    && owner === boundOwner && owner === ownerKey(app) && version === bindingVersion
    && app.agent_id === selectedAgentID && app.id === selectedAppID && view === "detail" && detailSection === "files";
  const selectionCurrent = () => bindingCurrent(selectedOwner, selectedBinding);
  const snapshotCurrent = (snapshot) => snapshot && snapshot === listingSnapshot && bindingCurrent(snapshot.owner, snapshot.binding);

  const setDirty = (next) => {
    filesDirty = Boolean(next);
    if (dirtyMark) dirtyMark.hidden = !filesDirty;
  };

  const paintSelection = () => {
    if (!listEl) return;
    listEl.querySelectorAll("li").forEach((item) => {
      item.setAttribute("aria-selected", item.dataset.path === selectedPath ? "true" : "false");
    });
  };

  syncSelectionActions = () => {
    const hasFile = selectionCurrent() && Boolean(selectedPath) && !selectedDir;
    const hasTarget = selectionCurrent() && Boolean(selectedPath) && selectedPath !== ".";
    if (editBtn) editBtn.disabled = busy || !hasFile;
    if (downloadBtn) downloadBtn.disabled = busy || !hasFile;
    if (deleteBtn) deleteBtn.disabled = busy || !hasTarget;
    if (selectedLabel) {
      selectedLabel.textContent = hasTarget
        ? `已选择 ${selectedName || selectedPath}`
        : "请选择文件或目录（双击文件可直接编辑）";
    }
  };

  const hideEditor = () => {
    const focusInside = Boolean(editor && editor.contains(document.activeElement));
    fileDraft?.touch();
    filesEditorOpen = false;
    editorPath = "";
    editorLabel = "";
    setDirty(false);
    if (editor) editor.hidden = true;
    if (editorInput) editorInput.value = "";
    if (binaryHint) binaryHint.hidden = true;
    if (browser) browser.hidden = false;
    if (editorName) editorName.textContent = "";
    syncSelectionActions();
    if (focusInside) (editBtn || browser)?.focus?.();
  };


  fileDraft = makeDraft(() => editorInput?.value || "", (value) => {
    if (editorInput) editorInput.value = value || "";
    hideEditor();
  });
  const confirmLeave = async () => {
    if (!(await confirmDiscardDrafts(["file"]))) return false;
    if (filesEditorOpen) hideEditor();
    return true;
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

  const showEditor = (path, name, content) => {
    filesEditorOpen = true;
    fileDraft.capture(content);
    setDirty(false);
    editorPath = path;
    editorLabel = name;
    selectEntry(path, name, false);
    // R6: the list and the editor stay two panes on wide screens; narrow
    // screens stack them, so bring the editor into view there.
    if (browser) browser.hidden = false;
    if (editor) editor.hidden = false;
    if (editorName) editorName.textContent = path;
    if (binaryHint) binaryHint.hidden = true;
    if (editorInput) {
      editorInput.hidden = false;
      editorInput.value = content;
      setEditorLang(name);
      paintCodeEditor(editorInput);
      syncEditorMeta();
      editorInput.focus();
    }
    if (saveBtn) saveBtn.hidden = false;
    if (editor && window.matchMedia("(max-width: 1024px)").matches && typeof editor.scrollIntoView === "function") {
      editor.scrollIntoView({ block: "nearest" });
    }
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
  };

  const openFile = async (path, name) => {
    if (!bindingCurrent() || !selectionCurrent()) return false;
    const owner = boundOwner;
    const binding = bindingVersion;
    if (filesEditorOpen && editorPath === path) return true;
    if (!(await confirmLeave())) return false;
    if (!bindingCurrent(owner, binding)) return false;
    const relative = relativeWorkspacePath(path);
    if (!relative) {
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
      const content = typeof payload.content === "string" ? payload.content : "";
      if (new TextEncoder().encode(content).length > MAX_WORKSPACE_FILE_BYTES) {
        fileError("文件超过 1MiB 上限");
        return false;
      }
      if (!looksLikeText(content)) {
        fileError("该文件不适合文本编辑，请下载或重新上传。");
        if (binaryHint) binaryHint.hidden = false;
        return false;
      }
      showEditor(relative, name || relative.split("/").pop(), content);
      setFilesStatus(`已打开 ${relative}`);
      showStatus("已打开工作区文件。", false);
      return true;
    } catch (error) {
      if (!current()) return false;
      fileError(`读取文件失败：${error.message}`);
      return false;
    }
  };

  // R6: the browser and the editor share one current file. Picking another
  // file while an editor session is open loads it into the editor, but only
  // after the shared draft guard has handled unsaved input; cancelling leaves
  // both the editor and the row selection on the file that is still being
  // edited, so the next save still targets that file.
  const editEntry = async (path, name, owner, binding) => {
    if (busy || !bindingCurrent(owner, binding)) return;
    const previous = {path:selectedPath,name:selectedName,dir:selectedDir,owner:selectedOwner,binding:selectedBinding};
    selectEntry(path, name, false, owner, binding);
    if (await openFile(path, name)) return;
    if (filesEditorOpen && editorPath) selectEntry(editorPath, editorLabel, false, owner, binding);
    else selectEntry(previous.path, previous.name, previous.dir, previous.owner, previous.binding);
  };

  const openEntry = async (path, name, owner, binding) => {
    if (busy || !bindingCurrent(owner, binding)) return;
    if (!filesEditorOpen || editorPath === path) {
      selectEntry(path, name, false, owner, binding);
      return;
    }
    const previous = {path:selectedPath,name:selectedName,dir:selectedDir,owner:selectedOwner,binding:selectedBinding};
    selectEntry(path, name, false, owner, binding);
    if (await openFile(path, name)) return;
    if (filesEditorOpen && editorPath) selectEntry(editorPath, editorLabel, false, owner, binding);
    else selectEntry(previous.path, previous.name, previous.dir, previous.owner, previous.binding);
  };

  const openNewFile = async (path, name, target) => {
    if (!target || !bindingCurrent(target.owner, target.binding)) return false;
    if (!(await confirmLeave())) return;
    if (!bindingCurrent(target.owner, target.binding)) return false;
    showEditor(path, name, "");
    return true;
  };

  const loadList = async (path) => {
    if (!bindingCurrent()) return;
    const relative = relativeWorkspacePath(path);
    if (!relative) {
      fileError(workspacePathError);
      return;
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
      if (!current()) return;
      currentPath = relativeWorkspacePath(payload.path) || relative;
      listingSnapshot = {owner, binding, path:currentPath};
      const snapshot = listingSnapshot;
      const entries = Array.isArray(payload.entries) ? payload.entries : [];
      if (!filesEditorOpen) {
        const visible = entries.some((entry) => relativeWorkspacePath(entry.path || entry.name) === selectedPath);
        if (!visible) selectEntry("", "", false);
        else paintSelection();
      }
      renderBreadcrumb();
      if (filterInput) filterInput.value = "";
      if (filterEmptyEl) filterEmptyEl.hidden = true;
      if (listEl) { listEl.replaceChildren(); listEl.dataset.stale = "false"; }
      let listed = 0;
      entries.forEach((entry) => {
        const entryPath = relativeWorkspacePath(entry.path || entry.name);
        if (!entryPath) return;
        listed += 1;
        const item = document.createElement("li");
        item.dataset.path = entryPath;
        item.dataset.name = entry.name || entryPath;
        item.dataset.kind = entry.dir ? "dir" : "file";
        item.setAttribute("aria-selected", selectedPath === entryPath ? "true" : "false");
        const nameWrap = document.createElement("div");
        nameWrap.className = "files-list-name";
        const kind = document.createElement("span");
        kind.className = "files-kind";
        kind.dataset.kind = fileKindFor(entry);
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
        open.addEventListener("dblclick", (event) => {
          event.stopPropagation();
          if (entry.dir || busy || !snapshotCurrent(snapshot)) return;
          editEntry(entryPath, entry.name || entryPath, snapshot.owner, snapshot.binding);
        });
        nameWrap.append(kind, open);
        item.append(nameWrap);
        if (!entry.dir && entry.size != null) {
          const meta = document.createElement("span");
          meta.className = "files-row-meta";
          if (Number(entry.size) > MAX_WORKSPACE_FILE_BYTES) {
            const badge = document.createElement("span");
            badge.className = "files-badge";
            badge.textContent = "超过 1MiB";
            meta.append(badge);
          }
          const size = document.createElement("span");
          size.className = "files-size";
          size.textContent = formatFileSize(entry.size);
          meta.append(size);
          item.append(meta);
        }
        item.addEventListener("click", () => {
          if (!snapshotCurrent(snapshot)) return;
          if (entry.dir) selectEntry(entryPath, entry.name || entryPath, true, snapshot.owner, snapshot.binding);
          else openEntry(entryPath, entry.name || entryPath, snapshot.owner, snapshot.binding);
        });
        item.addEventListener("dblclick", () => {
          if (entry.dir || busy || !snapshotCurrent(snapshot)) return;
          editEntry(entryPath, entry.name || entryPath, snapshot.owner, snapshot.binding);
        });
        if (listEl) listEl.append(item);
      });
      if (emptyEl) emptyEl.hidden = listed !== 0;
      setFilesStatus(listed ? `目录已读取 · ${listed} 项` : "此目录为空", listed ? "ready" : "empty");
      return true;
    } catch (error) {
      if (!current()) return;
      const retained = snapshotCurrent(listingSnapshot);
      if (listEl) {
        if (!retained) listEl.replaceChildren();
        listEl.dataset.stale = String(!!retained);
      }
      if (emptyEl) emptyEl.hidden = true;
      fileError(`目录 ${relative} 读取失败。${retained ? `显示该应用上次读取的 ${currentPath}。` : "未获得该应用的目录快照。"}${error.message}`);
      return false;
    }
  };

  const requestList = async (path) => {
    const owner = boundOwner;
    const binding = bindingVersion;
    if (!bindingCurrent(owner, binding)) return;
    if (!(await confirmLeave())) return;
    if (!bindingCurrent(owner, binding)) return;
    fileReadSequence += 1;
    loadList(path);
  };

  const removePath = async (path, name) => {
    if (busy || !bindingCurrent() || !selectionCurrent()) return;
    const relative = relativeWorkspacePath(path);
    if (!relative || relative === ".") { fileError(relative === "." ? "不能删除应用工作区根目录" : workspacePathError); return; }
    const target = app;
    setBusy(true);
    try {
      if (!(await askConfirm({
        title: "删除工作区文件",
        body: `节点 ${agentDisplayName(selectedAgent())} · 应用 ${target.id}\n确认删除 ${name || relative}？路径：${relative}。取消不会更改工作区。`,
        confirm: "删除", cancel: "取消", danger: true,
      }))) { showStatus("已取消，工作区未更改。", false); return; }
      await postAppFiles(target, {action:"delete",path:relative});
      if (selectedPath === relative || editorPath === relative) hideEditor();
      showStatus("已删除工作区文件。", false);
      if (await loadList(currentPath) === false) showStatus("文件已删除，但目录刷新失败。", true, "partial");
    } catch (error) { fileError(error.message); }
    finally { setBusy(false); }
  };

  const openNamedDialog = (dialog, input) => {
    if (!bindingCurrent() || !dialog || typeof dialog.showModal !== "function") return;
    fileReadSequence += 1;
    fileListSequence += 1;
    namedTargets.set(dialog, {app,owner:boundOwner,binding:bindingVersion,path:currentPath});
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
        if (await loadList(target.path) === false) showStatus(`目录 ${next} 已创建，但目录刷新失败。无需重复创建。`, true, "partial");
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
      if (!(await confirmLeave())) return;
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
  if (editBtn) {
    editBtn.addEventListener("click", () => {
      if (busy || !selectionCurrent()) return;
      if (!selectedPath || selectedDir) {
        showStatus("请先选择一个文件再编辑。", true);
        return;
      }
      openFile(selectedPath, selectedName);
    });
  }
  if (uploadBtn && uploadInput) {
    let uploadContext = null;
    const uploadWorkspaceFile = async (file, context) => {
      if (!file || busy || !context || !bindingCurrent(context.owner, context.binding) || context.path !== currentPath || !navigationCurrent(context.navigation)) return;
      const next = joinWorkspacePath(context.path, file.name);
      if (!next) { fileError(workspacePathError); return; }
      if (file.size > MAX_WORKSPACE_FILE_BYTES) { fileError("文件超过 1MiB 上限"); return; }
      setBusy(true);
      try {
        let content;
        try { content = new TextDecoder("utf-8", {fatal:true}).decode(await file.arrayBuffer()); }
        catch { throw new Error("上传仅支持 UTF-8 文本文件。"); }
        if (!looksLikeText(content)) throw new Error("上传仅支持 UTF-8 文本文件。");
        await postAppFiles(context.app, {action:"write",path:next,content});
        showStatus("已上传工作区文件。", false);
        if (await loadList(context.path) === false) showStatus("文件已上传，但目录刷新失败。", true, "partial");
      } catch (error) { fileError(error.message); }
      finally { setBusy(false); }
    };
    uploadBtn.addEventListener("click", () => {
      if (busy || !bindingCurrent()) return;
      fileReadSequence += 1;
      fileListSequence += 1;
      uploadContext = {navigation:navigationSnapshot(),app,path:currentPath,owner:boundOwner,binding:bindingVersion};
      uploadInput.click();
    });
    uploadInput.addEventListener("change", async () => {
      const file = uploadInput.files && uploadInput.files[0];
      uploadInput.value = "";
      const context = uploadContext;
      uploadContext = null;
      await uploadWorkspaceFile(file, context);
    });
    if (browser) {
      let dragDepth = 0;
      const clearDrag = () => { dragDepth = 0; delete browser.dataset.drag; };
      browser.addEventListener("dragenter", (event) => {
        if (busy || !bindingCurrent() || !event.dataTransfer?.types?.includes("Files")) return;
        event.preventDefault();
        dragDepth += 1;
        browser.dataset.drag = "true";
      });
      browser.addEventListener("dragover", (event) => {
        if (busy || !bindingCurrent() || !event.dataTransfer?.types?.includes("Files")) return;
        event.preventDefault();
        event.dataTransfer.dropEffect = "copy";
      });
      browser.addEventListener("dragleave", () => {
        if (dragDepth <= 0) return;
        dragDepth -= 1;
        if (dragDepth === 0) delete browser.dataset.drag;
      });
      browser.addEventListener("drop", async (event) => {
        event.preventDefault();
        clearDrag();
        if (busy || !bindingCurrent()) return;
        const file = event.dataTransfer?.files?.[0];
        if (!file) return;
        await uploadWorkspaceFile(file, {navigation:navigationSnapshot(),app,path:currentPath,owner:boundOwner,binding:bindingVersion});
      });
    }
  }
  if (filterInput) {
    filterInput.addEventListener("input", applyFilesFilter);
    filterInput.addEventListener("keydown", (event) => {
      if (event.key === "Escape" && filterInput.value) {
        event.stopPropagation();
        filterInput.value = "";
        applyFilesFilter();
      }
    });
  }
  if (editorCopyBtn) {
    editorCopyBtn.addEventListener("click", () => {
      if (!editorInput || !editorInput.value) {
        showStatus("当前文件内容为空。", true);
        return;
      }
      copyText(editorInput.value).then(() => flashCopied(editorCopyBtn)).catch((error) => showStatus(error.message, true));
    });
  }
  if (downloadBtn) {
    downloadBtn.addEventListener("click", async () => {
      if (busy || !selectionCurrent()) return;
      if (!selectedPath || selectedDir) {
        showStatus("请先选择一个文件再下载。", true);
        return;
      }
      const target = app;
      const filename = selectedName || selectedPath.split("/").pop();
      const context = contextSnapshot();
      const owner = boundOwner;
      const binding = bindingVersion;
      try {
        const file = await postAppFiles(target, { action: "read", path: selectedPath });
        if (!bindingCurrent(owner, binding) || !contextCurrent(context)) return;
        downloadTextFile(filename, file.content || "");
        showStatus("已开始下载。", false);
      } catch (error) {
        showStatus(error.message, true);
      }
    });
  }
  if (deleteBtn) {
    deleteBtn.addEventListener("click", () => {
      if (busy || !selectionCurrent()) return;
      if (!selectedPath || selectedPath === ".") {
        showStatus("请先选择要删除的文件或目录。", true);
        return;
      }
      removePath(selectedPath, selectedName);
    });
  }
  if (saveBtn) {
    saveBtn.addEventListener("click", async () => {
      if (busy || !selectionCurrent() || !filesEditorOpen || !editorPath) return;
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
        if (await loadList(currentPath) === false) showStatus("文件已保存，但目录刷新失败。请稍后刷新，无需重复保存。", true, "partial");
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
      if (!(await confirmLeave())) return;
      if (browser) browser.hidden = false;
      loadList(currentPath);
    });
  }
  section.querySelector("#files-refresh")?.addEventListener("click", () => { if (!busy) requestList(currentPath); });
  syncSelectionActions();
  if (editorInput) {
    editorInput.addEventListener("input", () => {
      fileDraft.touch();
      setDirty(fileDraft.dirty);
      paintCodeEditor(editorInput);
      syncEditorMeta();
    });
  }

  const unbind = () => {
    bindingVersion += 1;
    fileReadSequence += 1;
    fileListSequence += 1;
    app = null;
    boundOwner = "";
    filesMountedFor = "";
    listingSnapshot = null;
    currentPath = ".";
    selectedPath = "";
    selectedName = "";
    selectedDir = false;
    selectedOwner = "";
    hideEditor();
    fileDraft.capture("");
    if (listEl) { listEl.replaceChildren(); delete listEl.dataset.stale; }
    if (breadcrumb) breadcrumb.replaceChildren();
    if (emptyEl) emptyEl.hidden = true;
    if (filterInput) filterInput.value = "";
    if (filterEmptyEl) filterEmptyEl.hidden = true;
    if (browser) delete browser.dataset.drag;
    setFilesStatus("");
    closeNamedDialog(mkdirDialog);
    closeNamedDialog(newDialog);
    namedTargets.delete(mkdirDialog);
    namedTargets.delete(newDialog);
  };
  return {
    bind(nextApp) {
      const owner = ownerKey(nextApp);
      if (!owner || owner !== boundOwner) {
        unbind();
        app = nextApp;
        boundOwner = owner;
        filesMountedFor = owner;
        if (owner) { renderBreadcrumb(); loadList("."); }
      } else {
        app = nextApp;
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
  const target = `节点 ${agentDisplayName(selectedAgent())} · 应用 ${app.id}`;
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
    const partial = error.message.startsWith("入口规则已按宿主结果删除") || error.message.startsWith("Docker 操作已完成，但应用状态保存失败");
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
  updateDialog.dataset.mode = options.policyOnly ? "policy" : "update";
  document.querySelector("#update-title").textContent = options.policyOnly ? "版本策略" : "更新服务镜像";
  updateConfirm.textContent = options.policyOnly ? "保存策略" : "更新所选服务";
  const digestRefresh = services.some((item) => Array.isArray(item.candidates) && item.candidates.some((candidate) => candidate.digest));
  if (updateCopy) {
    const context = `${agentDisplayName(selectedAgent())} / ${app.id}`;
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
    syncUpdateSummary(!!options.policyOnly);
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

const syncUpdateSummary = (policyOnly = false) => {
  const summary = document.querySelector("#update-summary");
  if (!summary) return;
  const payload = collectUpdatePayload() || {};
  const parts = [];
  if (payload.services?.length) parts.push(`更新 ${payload.services.length} 个服务`);
  const policyCount = (payload.ignore?.length || 0) + (payload.locks ? Object.keys(payload.locks).length : 0);
  if (policyCount) parts.push(`调整 ${policyCount} 项策略`);
  if (parts.length) {
    summary.textContent = `将${parts.join("，")}`;
    summary.hidden = false;
  } else {
    summary.textContent = policyOnly ? "调整锁定范围或忽略项后保存" : "尚未选择更新或策略变更";
    summary.hidden = false;
  }
};

if (updateForm) {
  updateForm.addEventListener("change", () => {
    syncUpdateSummary(updateDialog?.dataset.mode === "policy");
  });
}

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
  card.dataset.status = app.status || "已停止";
  const ruleDomains = (Array.isArray(app.rules) ? app.rules : []).flatMap((rule) => [rule && rule.domain, rule && rule.host, publicURLFromRule(rule)]).filter(Boolean);
  card.dataset.search = [app.name, app.id, ...serviceImages(app).flatMap((service) => [service.name, service.image]), ...ruleDomains, app.version].filter(Boolean).join(" ").toLocaleLowerCase();
  card.dataset.updateAvailable = String(appHasUpdate(app));
  card.dataset.bucket = appBucket(app);
  card.dataset.fleetRank = fleetRank(app) < 3 ? "attention" : "running";
  card.tabIndex = 0;
  const nameNode = card.querySelector("[data-app-name]");
  if (nameNode) nameNode.textContent = app.name || app.id;
  const markNode = card.querySelector("[data-app-mark]");
  if (markNode) {
    const mark = appMark(app.name || app.id);
    markNode.textContent = mark.letters;
    markNode.dataset.tone = mark.tone;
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
  const imageNode = card.querySelector("[data-app-image]");
  if (imageNode) {
    const version = appVersion(app);
    const images = services.length ? services : (version && version !== "未解析镜像" ? [{ image: version }] : []);
    imageNode.replaceChildren();
    images.slice(0, 2).forEach((service) => {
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
    if (images.length > 2) {
      const remaining = document.createElement("p");
      remaining.className = "app-card-services-more";
      remaining.textContent = `另有 ${images.length - 2} 个服务`;
      imageNode.append(remaining);
    }
    imageNode.hidden = imageNode.childElementCount === 0;
  }
  const portNode = card.querySelector("[data-app-ports]");
  if (portNode) {
    portNode.replaceChildren();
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
    if (serviceCount > 1) {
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
  if (detailButton) {
    detailButton.textContent = "详情";
    detailButton.addEventListener("click", (event) => {
      event.stopPropagation();
      openDetail();
    });
  }
  card.addEventListener("click", (event) => {
    if (event.target.closest("button, a")) return;
    openDetail();
  });
  card.addEventListener("keydown", (event) => {
    if (event.target !== card) return;
    if (event.key === "Enter" || event.key === " ") {
      event.preventDefault();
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
  const agent = selectedAgent();
  const version = appVersion(app);
  const image = splitImage(version);
  const restart = parseComposeScalar(app.compose, "restart");
  const user = parseComposeScalar(app.compose, "user");
  const hasUpdate = app.notice === "有新版本" || app.status === "有新版本";
  const statusValue = app.status && app.status !== "有新版本" ? app.status : (hasUpdate ? "有新版本" : "已停止");
  const statusTone = statusValue === "运行中" ? "success" : statusValue === "异常" ? "danger" : statusValue === "有新版本" ? "warning" : statusValue === "发布中" ? "primary" : "muted";
  const actions = Array.isArray(app.actions) ? app.actions : [];
  const actionFor = (id) => actions.find((action) => action.id === id) || null;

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

  const sheet = document.createElement("div");
  sheet.className = "overview-sheet";
  const mainColumn = document.createElement("div");
  mainColumn.className = "overview-column";
  const railColumn = document.createElement("div");
  railColumn.className = "overview-column overview-column--rail";
  sheet.append(mainColumn, railColumn);

  const addBlock = (title, column, icon, headerAction = null) => {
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
    if (headerAction) {
      const headRow = document.createElement("div");
      headRow.className = "overview-block__head";
      headRow.append(heading, headerAction);
      block.append(headRow, grid);
    } else {
      block.append(heading, grid);
    }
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
      const head = document.createElement("div");
      head.className = "overview-service-head";
      const serviceMark = document.createElement("span");
      serviceMark.className = "overview-service__icon";
      serviceMark.append(iconNode("image"));
      const identity = document.createElement("div");
      identity.className = "overview-service__identity";
      const name = document.createElement("strong");
      name.textContent = service.name;
      const imageRow = document.createElement("div");
      imageRow.className = "overview-service__image-row";
      const imageNameNode = document.createElement("span");
      imageNameNode.className = "overview-mono";
      imageNameNode.textContent = service.image || service.tag || "未解析镜像";
      imageNameNode.title = service.image || service.tag || "";
      imageRow.append(imageNameNode);
      const serviceImage = service.image || service.tag || "";
      if (serviceImage) imageRow.append(copyIconButton(serviceImage, `镜像 ${service.name}`, "ui-btn ui-btn--ghost ui-btn--icon ui-btn--sm overview-service-copy"));
      identity.append(name, imageRow);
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
      const candidateTags = (service.candidates || []).filter((candidate) => candidate && candidate.tag);
      if (candidateTags.length) {
        const candidates = document.createElement("p");
        candidates.className = "service-candidates";
        const label = document.createElement("span");
        label.textContent = "候选：";
        candidates.append(label);
        candidateTags.slice(0, 3).forEach((candidate) => {
          const code = document.createElement("code");
          code.textContent = candidate.tag;
          if (candidate.major) {
            code.dataset.major = "true";
            code.title = "主版本升级，请留意兼容性";
          } else if (candidate.digest) {
            code.title = "同名 tag 有新镜像内容";
          }
          candidates.append(code);
        });
        if (candidateTags.length > 3) {
          const more = document.createElement("span");
          more.textContent = `还有 ${candidateTags.length - 3} 个，在版本策略中选择`;
          candidates.append(more);
        }
        tools.append(candidates);
      }
      const serviceActions = document.createElement("div");
      serviceActions.className = "overview-service-actions";
      if (services.includes(service.name)) {
        const viewLogs = actionButton({ id: "service-logs" }, "ui-btn ui-btn--ghost ui-btn--sm", "日志");
        viewLogs.prepend(iconNode("terminal"));
        viewLogs.dataset.service = service.name;
        viewLogs.addEventListener("click", async () => {
          if (busy) return;
          if (logsService) {
            fillLogServices(app);
            logsService.value = service.name;
          }
          await setDetailSection("logs");
        });
        serviceActions.append(viewLogs);
      }
      const manage = actionButton({ id: "service-policy" }, "ui-btn ui-btn--secondary ui-btn--sm", "管理版本策略");
      manage.dataset.service = service.name;
      manage.addEventListener("click", () => saveServicePolicy(app, service.name));
      serviceActions.append(manage);
      if (service.update && (service.candidates || []).length && (app.actions || []).some((action) => action.id === "update")) {
        const update = actionButton({id:"service-update"}, "ui-btn ui-btn--secondary ui-btn--sm", "更新此服务");
        update.dataset.service = service.name;
        update.addEventListener("click", () => runAppAction(app, {id:"update", service:service.name}));
        serviceActions.append(update);
      }
      if (tools.childNodes.length) item.append(tools);
      item.append(serviceActions);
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

  const manageHTTP = document.createElement("button");
  manageHTTP.type = "button";
  manageHTTP.className = "ui-btn ui-btn--ghost ui-btn--sm overview-block__action";
  manageHTTP.textContent = "管理入口";
  manageHTTP.addEventListener("click", () => { if (!busy) setDetailSection("http"); });
  const net = addBlock("HTTP 入口", railColumn, "globe", manageHTTP);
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
      if (openURL || domain) {
        entry.append(copyIconButton(openURL || domain, "入口地址", "ui-btn ui-btn--ghost ui-btn--icon ui-btn--sm overview-rule__copy"));
      }
      list.append(entry);
    });
    addRow(rows(net), "域名", "", { node: list, wide: true });
  } else if (!app.rules_error) {
    addRow(rows(net), "域名", "未配置 HTTP 入口");
  }

  const manageFiles = document.createElement("button");
  manageFiles.type = "button";
  manageFiles.className = "ui-btn ui-btn--ghost ui-btn--sm overview-block__action";
  manageFiles.textContent = "查看工作区";
  manageFiles.addEventListener("click", () => { if (!busy) setDetailSection("files"); });
  const store = addBlock("存储", railColumn, "database", manageFiles);
  if (volumes.length) {
    const list = document.createElement("ul");
    list.className = "overview-mounts";
    volumes.forEach((volume) => {
      const item = document.createElement("li");
      const src = document.createElement("span");
      src.className = "overview-mono";
      src.textContent = volume.source;
      const arrow = document.createElement("span");
      arrow.className = "overview-arrow";
      arrow.textContent = "→";
      const dst = document.createElement("span");
      dst.className = "overview-mono";
      dst.textContent = volume.target;
      item.append(src, arrow, dst);
      list.append(item);
    });
    addRow(rows(store), "数据卷", "", { node: list, wide: true });
  } else {
    addRow(rows(store), "数据卷", "无数据卷");
  }

  const backup = app.backup || null;
  const records = Array.isArray(app.backups) ? app.backups : [];
  // R9: a disabled node destination hides its records here as well, while the
  // server keeps the authoritative gate.
  const visibleRecords = backup && backup.node_enabled === false
    ? records.filter((record) => record.destination !== "node")
    : records;
  const backupBlock = addBlock("备份摘要", railColumn, "database");
  const destinations = backup
    ? `${backup.s3_configured ? `S3（${backup.bucket || "已配置"}）` : "S3 未配置"} · ${backup.node_enabled ? "节点已开启" : "节点已关闭"}`
    : "备份服务不可用";
  addRow(rows(backupBlock), "目的地", destinations);
  addRow(rows(backupBlock), "记录", app.backups_error ? "读取失败" : `${visibleRecords.length} 条`);
  const latestBackup = visibleRecords[0] || null;
  addRow(rows(backupBlock), "最近", latestBackup
    ? `${formatBackupTime(latestBackup.created)} · ${formatBackupSize(latestBackup.size_bytes)}`
    : app.backups_error ? "读取失败" : "还没有备份记录");
  const manageBackups = document.createElement("button");
  manageBackups.type = "button";
  manageBackups.className = "ui-btn ui-btn--secondary ui-btn--sm overview-backup-link";
  manageBackups.textContent = "管理备份";
  manageBackups.addEventListener("click", () => { if (!busy) setDetailSection("backup"); });
  backupBlock.append(manageBackups);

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
  if (busy || selectedAgentID !== app.agent_id) return;
  const deleting = action === "http-rule-delete";
  const trigger = document.activeElement;
  setBusy(true);
  busyFocusTarget = trigger;
  try {
    const target = deleting ? body.domain : `${body.domain} → 发布端口 ${body.port}`;
    if (!(await askConfirm({
      title: deleting ? "删除入口" : "添加入口",
      body: `节点 ${agentDisplayName(selectedAgent())} · 应用 ${app.id}\n${target}\n${deleting ? "删除后此入口停止提供访问。" : "确认将此域名绑定到所选发布端口。"}取消不会更改规则。`,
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
    const fields = document.createElement("div");
    fields.className = "http-form-fields";
    const preview = document.createElement("p");
    preview.className = "http-preview";
    preview.id = "http-rule-preview";
    preview.hidden = true;
    const syncHTTPPreview = () => {
      const value = domain.value.trim();
      if (!value || ingressDomainProblem(value)) {
        preview.hidden = true;
        preview.textContent = "";
        return;
      }
      const url = /^https?:\/\//i.test(value) ? value : `https://${value}`;
      preview.textContent = `将绑定：${url} → 发布端口 ${portSelect.value}`;
      preview.hidden = false;
    };
    fields.append(portField, domainField, submit, preview);
    form.append(formCopy, fields);
    domain.addEventListener("input", () => { clearFieldFeedback(domain); syncHTTPPreview(); });
    portSelect.addEventListener("change", syncHTTPPreview);
    syncHTTPPreview();
    form.addEventListener("submit", (event) => {
      event.preventDefault();
      if (busy) return;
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
    const hint = document.createElement("div");
    hint.className = "hint http-no-ports";
    const copy = document.createElement("span");
    copy.textContent = "没有发布端口，暂不能添加入口。";
    const gotoCompose = document.createElement("button");
    gotoCompose.type = "button";
    gotoCompose.className = "ui-btn ui-btn--secondary ui-btn--sm";
    gotoCompose.textContent = "前往 Compose 配置";
    gotoCompose.addEventListener("click", () => { if (!busy) setDetailSection("compose"); });
    hint.append(copy, gotoCompose);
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

const formatBackupTime = (created) => {
  const ts = parseAgentTime(created);
  if (!ts) return String(created || "");
  return new Date(ts).toLocaleString();
};

const backupRecordSummary = (record) => `${formatBackupTime(record.created)} · ${formatBackupSize(record.size_bytes)} · ${record.destination_label || record.destination || ""}`;

let restoreRequest = null;

const openRestoreDialog = (app, record) => {
  if (!restoreDialog || typeof restoreDialog.showModal !== "function") return;
  if (restoreDialog.open) return;
  restoreRequest = { app, record };
  if (restoreAgent) {
    restoreAgent.replaceChildren();
    const agents = Array.isArray(app.backup && app.backup.managed_agents) && app.backup.managed_agents.length
      ? app.backup.managed_agents
      : [app.agent_id].filter(Boolean);
    agents.forEach((id) => {
      const option = document.createElement("option");
      option.value = id;
      const known = agentsCache.find((agent) => agent.id === id);
      option.textContent = known ? `${agentDisplayName(known)}（${id}）` : id;
      restoreAgent.append(option);
    });
    if (app.agent_id && agents.includes(app.agent_id)) restoreAgent.value = app.agent_id;
  }
  const copy = document.querySelector("#restore-copy");
  if (copy) copy.textContent = `应用 ${app.id} · ${backupRecordSummary(record)}`;
  openDialog(restoreDialog, restoreAgent);
};

const runBackupRestore = async (app, record, agentID) => {
  if (busy || !app || !record) return;
  const agent = agentsCache.find((item) => item.id === agentID);
  const target = `节点 ${agentDisplayName(agent) || agentID} · 应用 ${app.id}`;
  const trigger = document.activeElement;
  setBusy(true);
  busyFocusTarget = trigger;
  try {
    // Overwrite restore reuses the server-side confirm token: the app id.
    if (!(await askConfirm({
      title: "覆盖确认",
      body: `${target}\n恢复将按备份内容重建工作区与数据卷并启动应用；同名应用的当前数据会被替换。\n${backupRecordSummary(record)}`,
      confirm: "恢复", cancel: "取消", danger: true,
    }))) { showStatus("已取消，应用未更改。", false); return; }
    showStatus("正在恢复备份…", false, "running");
    await sendPluginJSON(`api/apps/${encodeURIComponent(app.id)}/backup-restore`, {
      record: record.id, target_agent: agentID, confirm: app.id,
    });
    const message = `${target}：已恢复备份并启动应用。`;
    try {
      if (await renderWorkspace() === false) throw new Error("节点或详情未能刷新");
      showStatus(message, false);
    } catch (refreshError) {
      showStatus(`${message}但页面刷新失败：${refreshError.message}`, true, "partial");
    }
  } catch (error) {
    showStatus(`${target}：${error.message}`, true);
  } finally {
    setBusy(false);
  }
};

if (restoreDialog) {
  restoreDialog.addEventListener("close", () => {
    if (restoreDialog.returnValue !== "ok" || !restoreRequest) return;
    const { app, record } = restoreRequest;
    const agentID = restoreAgent ? restoreAgent.value : "";
    restoreRequest = null;
    runBackupRestore(app, record, agentID);
  });
}

const runBackupDelete = async (app, record) => {
  if (busy || !app || !record) return;
  const target = `节点 ${agentDisplayName(selectedAgent())} · 应用 ${app.id}`;
  const trigger = document.activeElement;
  setBusy(true);
  busyFocusTarget = trigger;
  try {
    if (!(await askConfirm({
      title: "删除备份",
      body: `${target}\n将同时删除备份记录与目的地中的产物：\n${backupRecordSummary(record)}\n删除后不可恢复。取消不会更改备份。`,
      confirm: "删除", cancel: "取消", danger: true,
    }))) { showStatus("已取消，备份未更改。", false); return; }
    await sendPluginJSON(`api/apps/${encodeURIComponent(app.id)}/backup-delete`, {
      record: record.id, confirm: app.id,
    });
    const message = `${target}：已删除备份。`;
    try {
      if (await renderWorkspace() === false) throw new Error("备份列表未能刷新");
      showStatus(message, false);
    } catch (refreshError) {
      showStatus(`${message}但页面刷新失败：${refreshError.message}`, true, "partial");
    }
  } catch (error) {
    showStatus(`${target}：${error.message}`, true);
  } finally {
    setBusy(false);
  }
};

const runBackup = async (app, form) => {
  if (busy || !app) return;
  const destinationField = form ? form.querySelector("#backup-destination") : null;
  const destination = destinationField ? destinationField.value : "";
  const targetField = form ? form.querySelector("#backup-target") : null;
  const targetAgent = destination === "node" && targetField ? targetField.value : "";
  const target = `节点 ${agentDisplayName(selectedAgent())} · 应用 ${app.id}`;
  const trigger = document.activeElement;
  setBusy(true);
  busyFocusTarget = trigger;
  try {
    showStatus("正在创建备份…", false, "running");
    const payload = await sendPluginJSON(`api/apps/${encodeURIComponent(app.id)}/backup-run`, {
      destination, target_agent: targetAgent,
    });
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
    setBusy(false);
  }
};

const saveBackupSettings = async (app, form) => {
  if (busy || !form) return;
  const data = new FormData(form);
  const body = {
    endpoint: String(data.get("endpoint") || "").trim(),
    bucket: String(data.get("bucket") || "").trim(),
    prefix: String(data.get("prefix") || "").trim(),
    node_enabled: data.get("node_enabled") === "on",
    access_key_id: String(data.get("access_key_id") || "").trim(),
    secret_access_key: String(data.get("secret_access_key") || "").trim(),
  };
  const credentials = body.access_key_id || body.secret_access_key;
  if (credentials && !(body.access_key_id && body.secret_access_key)) {
    showStatus("备份凭证需要同时填写 Access Key 与 Secret Key。", true);
    return;
  }
  const target = `节点 ${agentDisplayName(selectedAgent())} · 应用 ${app.id}`;
  const trigger = document.activeElement;
  setBusy(true);
  busyFocusTarget = trigger;
  try {
    if (!(await askConfirm({
      title: "保存备份目的地设置",
      body: `${target}\n${credentials ? "凭证会写入宿主受管 secret 存储，配置中只保留引用。" : "已保存的凭证保持不变。"}\n设置写入实例配置后由宿主注入生效。取消不会更改设置。`,
      confirm: "保存", cancel: "取消",
    }))) { showStatus("已取消，设置未更改。", false); return; }
    await sendPluginJSON("api/backup-settings", body);
    const message = "已保存备份目的地设置。";
    try {
      if (await renderWorkspace() === false) throw new Error("备份设置未能刷新");
      showStatus(message, false);
    } catch (refreshError) {
      showStatus(`${message}但页面刷新失败：${refreshError.message}`, true, "partial");
    }
  } catch (error) {
    showStatus(`${target}：${error.message}`, true);
  } finally {
    setBusy(false);
  }
};

// R9: records first, then running a backup, then the host-injected destination
// settings. A disabled node destination hides its records and entries; restore
// and delete keep the server confirm token and credentials stay write-only.
const renderBackup = (app) => {
  if (!backupPanel) return;
  const owner = `${app.agent_id}/${app.id}`;
  backupPanel.replaceChildren();
  backupPanel.dataset.owner = owner;
  const settings = app.backup || null;
  const records = Array.isArray(app.backups) ? app.backups : null;
  const visibleRecords = records && settings && settings.node_enabled === false
    ? records.filter((record) => record.destination !== "node")
    : records;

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
  headCopyLine.textContent = "备份包含工作区、Compose 与数据卷；恢复与删除都需要确认。";
  headCopy.append(kicker, title, headCopyLine);
  const retry = actionButton({ id: "refresh-backup" }, "ui-btn ui-btn--secondary ui-btn--sm", "刷新备份");
  retry.prepend(iconNode("refresh"));
  retry.addEventListener("click", () => { if (!busy) showDetail(app.id, "backup"); });
  head.append(headCopy, retry);
  backupPanel.append(head);

  if (app.backups_error) {
    const error = document.createElement("p");
    error.className = "resource-error";
    error.setAttribute("role", "alert");
    error.textContent = app.backups_error;
    backupPanel.append(error);
  }
  if (!settings) {
    const empty = document.createElement("p");
    empty.className = "hint";
    empty.textContent = "备份服务不可用，请确认插件宿主连接后刷新重试。";
    backupPanel.append(empty);
    return;
  }

  const destinations = [];
  if (settings.s3_configured) destinations.push(["s3", `S3（${settings.bucket || "已配置"}）`]);
  if (settings.node_enabled) destinations.push(["node", "节点"]);

  const listHead = document.createElement("div");
  listHead.className = "backup-list-head";
  const listTitle = document.createElement("p");
  listTitle.className = "backup-form-title";
  listTitle.textContent = "备份记录";
  const listMeta = document.createElement("p");
  listMeta.className = "hint backup-destination-summary";
  listMeta.textContent = destinations.length
    ? `可用目的地：${destinations.map((entry) => entry[1]).join(" · ")}`
    : "还没有可用的备份目的地。";
  listHead.append(listTitle, listMeta);
  backupPanel.append(listHead);

  if (visibleRecords && visibleRecords.length) {
    const table = document.createElement("table");
    table.className = "ui-table backup-list";
    const thead = document.createElement("thead");
    const headRow = document.createElement("tr");
    ["时间", "大小", "目标", "操作"].forEach((label) => {
      const th = document.createElement("th");
      th.scope = "col";
      th.textContent = label;
      headRow.append(th);
    });
    thead.append(headRow);
    table.append(thead);
    const tbody = document.createElement("tbody");
    visibleRecords.forEach((record) => {
      const row = document.createElement("tr");
      row.dataset.record = record.id || "";
      const createdCell = document.createElement("td");
      createdCell.dataset.label = "时间";
      createdCell.textContent = formatBackupTime(record.created);
      const sizeCell = document.createElement("td");
      sizeCell.dataset.label = "大小";
      sizeCell.textContent = formatBackupSize(record.size_bytes);
      const destinationCell = document.createElement("td");
      destinationCell.className = "backup-cell-destination";
      destinationCell.dataset.label = "目标";
      destinationCell.textContent = record.destination_label || record.destination || "";
      const actionsCell = document.createElement("td");
      actionsCell.className = "backup-cell-actions";
      actionsCell.dataset.label = "操作";
      const restore = actionButton({ id: "backup-restore" }, "ui-btn ui-btn--secondary ui-btn--sm", "恢复");
      restore.dataset.record = record.id || "";
      restore.addEventListener("click", () => { if (!busy) openRestoreDialog(app, record); });
      const remove = actionButton({ id: "backup-delete" }, "ui-btn ui-btn--danger-soft ui-btn--sm", "删除");
      remove.dataset.record = record.id || "";
      remove.addEventListener("click", () => { if (!busy) runBackupDelete(app, record); });
      actionsCell.append(restore, remove);
      row.append(createdCell, sizeCell, destinationCell, actionsCell);
      tbody.append(row);
    });
    table.append(tbody);
    backupPanel.append(table);
  } else if (visibleRecords) {
    const empty = document.createElement("p");
    empty.className = "hint backup-empty";
    empty.textContent = "还没有这个应用的备份记录。";
    backupPanel.append(empty);
  }

  const runForm = document.createElement("form");
  runForm.className = "backup-run-form";
  runForm.id = "backup-run-form";
  const runCopy = document.createElement("div");
  runCopy.className = "backup-run-copy";
  const runTitle = document.createElement("p");
  runTitle.className = "backup-form-title";
  runTitle.textContent = "立即备份";
  const runHint = document.createElement("p");
  runHint.className = "hint";
  runHint.textContent = "打包工作区、Compose 与数据卷；运行中的应用不会停止。";
  runCopy.append(runTitle, runHint);
  const fields = document.createElement("div");
  fields.className = "backup-run-fields";
  if (!destinations.length) {
    const missing = document.createElement("p");
    missing.className = "hint backup-no-destination";
    missing.textContent = "还没有可用的备份目的地，请先在下方配置。";
    fields.append(missing);
  } else {
    const destinationLabel = document.createElement("label");
    destinationLabel.append("备份到");
    const destination = document.createElement("select");
    destination.className = "ui-select";
    destination.id = "backup-destination";
    destination.name = "destination";
    destinations.forEach(([value, label]) => {
      const option = document.createElement("option");
      option.value = value;
      option.textContent = label;
      destination.append(option);
    });
    destinationLabel.append(destination);
    fields.append(destinationLabel);
    // Node-destination entries (target agent choice) render only while the
    // node destination is enabled; the server-side gate stays authoritative.
    if (settings.node_enabled) {
      const targetLabel = document.createElement("label");
      targetLabel.className = "backup-target-field";
      targetLabel.append("目标 Agent");
      const target = document.createElement("select");
      target.className = "ui-select";
      target.id = "backup-target";
      target.name = "target_agent";
      const agents = Array.isArray(settings.managed_agents) && settings.managed_agents.length
        ? settings.managed_agents
        : [app.agent_id].filter(Boolean);
      agents.forEach((id) => {
        const option = document.createElement("option");
        option.value = id;
        option.textContent = id === app.agent_id ? `${id}（留在这台节点）` : id;
        target.append(option);
      });
      if (app.agent_id && agents.includes(app.agent_id)) target.value = app.agent_id;
      targetLabel.append(target);
      fields.append(targetLabel);
      const syncTargetVisibility = () => {
        targetLabel.hidden = destination.value !== "node";
      };
      destination.addEventListener("change", syncTargetVisibility);
      syncTargetVisibility();
    }
    const submit = document.createElement("button");
    submit.type = "submit";
    submit.className = "ui-btn ui-btn--sm";
    submit.id = "backup-run";
    submit.dataset.action = "backup-run";
    submit.textContent = "立即备份";
    submit.prepend(iconNode("database"));
    fields.append(submit);
  }
  runForm.append(runCopy, fields);
  runForm.addEventListener("submit", (event) => {
    event.preventDefault();
    if (!busy) runBackup(app, runForm);
  });
  backupPanel.append(runForm);

  const settingsForm = document.createElement("form");
  settingsForm.className = "backup-settings-form";
  settingsForm.id = "backup-settings-form";
  const settingsHead = document.createElement("div");
  settingsHead.className = "backup-settings-head";
  const settingsHeadCopy = document.createElement("div");
  const settingsTitle = document.createElement("p");
  settingsTitle.className = "backup-form-title";
  settingsTitle.textContent = "备份目的地设置";
  const settingsHint = document.createElement("p");
  settingsHint.className = "hint";
  settingsHint.textContent = "设置写入实例配置并由宿主注入生效；凭证保存在宿主受管 secret 存储，配置中只保留引用。";
  settingsHeadCopy.append(settingsTitle, settingsHint);
  const statusPills = document.createElement("div");
  statusPills.className = "backup-status-pills";
  const s3Pill = chip(settings.s3_configured ? "S3 已配置" : "S3 未配置");
  s3Pill.dataset.state = settings.s3_configured ? "on" : "off";
  const nodePill = chip(settings.node_enabled ? "节点传输已开启" : "节点传输未开启");
  nodePill.dataset.state = settings.node_enabled ? "on" : "off";
  statusPills.append(s3Pill, nodePill);
  settingsHead.append(settingsHeadCopy, statusPills);
  settingsForm.append(settingsHead);
  const settingsFields = document.createElement("div");
  settingsFields.className = "backup-settings-fields";
  const endpointField = document.createElement("label");
  endpointField.append("S3 端点");
  const endpoint = document.createElement("input");
  endpoint.className = "ui-input";
  endpoint.type = "url";
  endpoint.name = "endpoint";
  endpoint.autocomplete = "off";
  endpoint.spellcheck = false;
  endpoint.placeholder = "https://s3.example.com";
  endpoint.value = settings.endpoint || "";
  endpointField.append(endpoint);
  const bucketField = document.createElement("label");
  bucketField.append("Bucket");
  const bucket = document.createElement("input");
  bucket.className = "ui-input";
  bucket.name = "bucket";
  bucket.autocomplete = "off";
  bucket.spellcheck = false;
  bucket.placeholder = "backups";
  bucket.value = settings.bucket || "";
  bucketField.append(bucket);
  const prefixField = document.createElement("label");
  prefixField.append("对象前缀");
  const prefix = document.createElement("input");
  prefix.className = "ui-input";
  prefix.name = "prefix";
  prefix.autocomplete = "off";
  prefix.spellcheck = false;
  prefix.placeholder = "docker-app";
  prefix.value = settings.prefix || "";
  prefixField.append(prefix);
  settingsFields.append(endpointField, bucketField, prefixField);
  const accessField = document.createElement("label");
  accessField.append(`Access Key${settings.credentials_configured ? "（已配置，留空保持不变）" : ""}`);
  const access = document.createElement("input");
  access.className = "ui-input";
  access.type = "password";
  access.name = "access_key_id";
  access.autocomplete = "new-password";
  access.spellcheck = false;
  accessField.append(access);
  const secretField = document.createElement("label");
  secretField.append(`Secret Key${settings.credentials_configured ? "（已配置，留空保持不变）" : ""}`);
  const secret = document.createElement("input");
  secret.className = "ui-input";
  secret.type = "password";
  secret.name = "secret_access_key";
  secret.autocomplete = "new-password";
  secret.spellcheck = false;
  secretField.append(secret);
  const credentialsWrap = document.createElement("div");
  credentialsWrap.className = "backup-settings-credentials";
  credentialsWrap.append(accessField, secretField);
  settingsFields.append(credentialsWrap);
  const nodeToggle = document.createElement("label");
  nodeToggle.className = "inline-check backup-node-toggle";
  const nodeCheck = document.createElement("input");
  nodeCheck.type = "checkbox";
  nodeCheck.name = "node_enabled";
  nodeCheck.checked = settings.node_enabled === true;
  nodeToggle.append(nodeCheck, " 节点备份目的地（开启后可在受管 Agent 之间传输备份）");
  settingsFields.append(nodeToggle);
  const save = document.createElement("button");
  save.type = "submit";
  save.className = "ui-btn ui-btn--sm";
  save.id = "backup-settings-save";
  save.textContent = "保存备份设置";
  settingsFields.append(save);
  settingsForm.append(settingsFields);
  settingsForm.addEventListener("submit", (event) => {
    event.preventDefault();
    if (!busy) saveBackupSettings(app, settingsForm);
  });
  backupPanel.append(settingsForm);
};
const fillLogServices = (app) => {
  const services = Array.isArray(app.services) ? app.services : [];
  const previous = logsService ? logsService.value : "";
  if (!logsService) return;
  logsService.replaceChildren();
  services.forEach((name) => {
    const option = document.createElement("option");
    option.value = name;
    option.textContent = name;
    logsService.append(option);
  });
  if (previous && services.includes(previous)) logsService.value = previous;
};

const stopLogPolling = () => {
  logsSeq += 1;
  if (logsTimer) {
    clearInterval(logsTimer);
    logsTimer = null;
  }
};

const logsLiveBadge = document.querySelector("#logs-live-badge");
const logsCountNode = document.querySelector("#logs-count");
const logsFilterInput = document.querySelector("#logs-filter");
const logsFilterEmpty = document.querySelector("#logs-filter-empty");
const logsWrapBtn = document.querySelector("#logs-wrap");
const logsJumpBottom = document.querySelector("#logs-jump-bottom");
const logsLevelBtns = Array.from(document.querySelectorAll(".logs-level-btn"));
let logsLevelFilter = "all";
let logsWrapEnabled = true;

const syncLogsLiveBadge = () => {
  if (!logsLiveBadge) return;
  const label = logsLiveBadge.querySelector("span");
  if (logsView?.dataset.error === "true") {
    logsLiveBadge.dataset.state = "error";
    if (label) label.textContent = "读取异常";
  } else if (logsPaused) {
    logsLiveBadge.dataset.state = "paused";
    if (label) label.textContent = "已暂停";
  } else {
    logsLiveBadge.dataset.state = "live";
    if (label) label.textContent = "实时";
  }
};

const applyLogsFilter = () => {
  if (!logsView) return;
  const rows = Array.from(logsView.querySelectorAll(".log-line"));
  const query = (logsFilterInput ? logsFilterInput.value : "").trim().toLocaleLowerCase();
  const level = logsLevelFilter || "all";
  let matched = 0;
  let errors = 0;
  let warns = 0;
  rows.forEach((row) => {
    const rowLevel = row.dataset.level || "";
    if (rowLevel === "error") errors += 1;
    if (rowLevel === "warn") warns += 1;
    const levelMatch = level === "all" || rowLevel === level;
    const textMatch = !query || (row.textContent || "").toLocaleLowerCase().includes(query);
    const keep = levelMatch && textMatch;
    row.dataset.filtered = keep ? "false" : "true";
    if (keep) matched += 1;
  });
  logsLevelBtns.forEach((button) => {
    const kind = button.dataset.logLevel;
    button.setAttribute("aria-pressed", String(kind === level));
    if (kind === "error") button.textContent = errors ? `错误 ${errors}` : "错误";
    else if (kind === "warn") button.textContent = warns ? `警告 ${warns}` : "警告";
  });
  if (logsCountNode) {
    if (!rows.length) {
      logsCountNode.hidden = true;
      logsCountNode.textContent = "";
    } else if (query || level !== "all") {
      logsCountNode.hidden = false;
      logsCountNode.textContent = `匹配 ${matched} / ${rows.length} 行`;
    } else {
      logsCountNode.hidden = false;
      logsCountNode.textContent = `${rows.length} 行`;
    }
  }
  if (logsFilterEmpty) {
    logsFilterEmpty.hidden = !rows.length || matched > 0;
  }
};

const setLogsState = (text, isError) => {
  if (!logsStatus) return;
  logsStatus.textContent = text;
  logsStatus.dataset.error = isError ? "true" : "false";
  syncLogsLiveBadge();
};

// R7: following the newest line is explicit. The toggle and the scroll
// position agree, so reading back through the buffer never jumps.
const syncLogsFollow = () => {
  if (!logsFollow) return;
  logsFollow.setAttribute("aria-pressed", String(logsFollowing));
  logsFollow.textContent = logsFollowing ? "跟随最新" : "已暂停跟随";
  if (logsJumpBottom) {
    const hasRows = Boolean(logsView && logsView.querySelector(".log-line"));
    logsJumpBottom.hidden = logsFollowing || !hasRows;
  }
};

const scrollLogsToEnd = ({ smooth = false } = {}) => {
  if (!logsShell) return;
  const behavior = smooth && !window.matchMedia("(prefers-reduced-motion: reduce)").matches ? "smooth" : "auto";
  if (typeof logsShell.scrollTo === "function") logsShell.scrollTo({ top: logsShell.scrollHeight, behavior });
  else logsShell.scrollTop = logsShell.scrollHeight;
};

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

const logsFileName = () => {
  const app = detailApp ? detailApp.id : "app";
  const service = logsService && logsService.value ? logsService.value : "logs";
  return `${app}-${service}.log`;
};

const logPalette = ["#1e293b", "#f87171", "#4ade80", "#facc15", "#60a5fa", "#e879f9", "#22d3ee", "#e2e8f0", "#94a3b8", "#fca5a5", "#86efac", "#fde68a", "#93c5fd", "#f0abfc", "#67e8f9", "#ffffff"];
const logIndexedColor = (index) => {
  if (index < 16) return logPalette[index];
  if (index >= 232) return `rgb(${Array(3).fill(8 + (index - 232) * 10).join(",")})`;
  const value = index - 16;
  const channel = (n) => n ? 55 + n * 40 : 0;
  return `rgb(${channel(Math.floor(value / 36))},${channel(Math.floor(value / 6) % 6)},${channel(value % 6)})`;
};
const appendLogANSI = (node, line, state) => {
  const append = (text) => {
    if (!text) return;
    const span = document.createElement("span");
    span.textContent = text;
    if (state.fg) span.style.color = state.fg;
    if (state.bg) span.style.backgroundColor = state.bg;
    if (state.bold) span.style.fontWeight = "700";
    if (state.dim) span.style.opacity = "0.7";
    if (state.italic) span.style.fontStyle = "italic";
    if (state.underline) span.style.textDecoration = "underline";
    node.append(span);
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

const paintLogsView = () => {
  if (!logsView) return;
  const raw = logsView.textContent || "";
  if (!raw) return;
  const frag = document.createDocumentFragment();
  const ansi = {};
  raw.replace(/\n$/, "").split("\n").forEach((line) => {
    const row = document.createElement("span");
    row.className = "log-line";
    const lower = line.toLowerCase();
    if (/\b(error|fatal|panic|fail|failed)\b/.test(lower)) row.dataset.level = "error";
    else if (/\b(warn|warning)\b/.test(lower)) row.dataset.level = "warn";
    else if (/\b(ready|started|listening)\b/.test(lower)) row.dataset.level = "ok";
    const time = line.match(/^(\d{4}-\d{2}-\d{2}[T ][\d:.Z+-]+)\s*(.*)$/);
    if (line.includes("\x1b") || Object.keys(ansi).length) {
      appendLogANSI(row, line || " ", ansi);
    } else if (time) {
      const stamp = document.createElement("span");
      stamp.className = "log-time";
      stamp.textContent = `${time[1]} `;
      const rest = document.createElement("span");
      rest.textContent = time[2];
      row.append(stamp, rest);
    } else {
      row.textContent = line || " ";
    }
    frag.append(row);
  });
  logsView.replaceChildren(frag);
  applyLogsFilter();
  syncLogsFollow();
};

const resetLogsTerminal = () => {
  logsSeq += 1;
  logsLoaded = false;
  logsSnapshotKey = "";
  logsFollowing = true;
  logsLevelFilter = "all";
  if (logsFilterInput) logsFilterInput.value = "";
  if (logsFilterEmpty) logsFilterEmpty.hidden = true;
  if (logsCountNode) { logsCountNode.hidden = true; logsCountNode.textContent = ""; }
  syncLogsFollow();
  if (logsView) { logsView.textContent = ""; logsView.dataset.error = "false"; }
  if (logsEmpty) logsEmpty.hidden = true;
  if (logsShell) logsShell.scrollTop = 0;
  applyLogsFilter();
  setLogsState("", false);
};
const logsContextCurrent = () => detailApp && view === "detail" && detailSection === "logs";
const fetchLogs = async () => {
  if (!logsContextCurrent() || document.visibilityState === "hidden") return;
  const service = logsService ? logsService.value : "";
  if (!service) {
    resetLogsTerminal();
    setLogsState("没有可查看的服务", false);
    stopLogPolling();
    return;
  }
  const appID = detailApp.id;
  const key = `${selectedAgentID}/${appID}/${service}`;
  if (logsSnapshotKey !== key) { resetLogsTerminal(); logsSnapshotKey = key; }
  logsContext.textContent = `节点 ${agentDisplayName(selectedAgent())} · 应用 ${appID} · 服务 ${service} · 最近 200 行 · 每 4 秒读取快照`;
  const seq = ++logsSeq;
  const context = contextSnapshot();
  const current = () => seq === logsSeq && contextCurrent(context) && logsContextCurrent() && detailApp.id === appID && logsService.value === service;
  setLogsState(logsLoaded ? "正在刷新，显示上次快照" : "正在读取日志快照…", false);
  try {
    const payload = await sendPluginJSON(`api/apps/${encodeURIComponent(appID)}/logs`, { service });
    if (!current()) return;
    logsView.textContent = payload.logs || "";
    logsView.dataset.error = "false";
    paintLogsView();
    logsLoaded = true;
    logsEmpty.hidden = !!payload.logs;
    // A fresh snapshot keeps following the reader who was at the end.
    if (logsFollowing) scrollLogsToEnd();
    setLogsState(`${logsPaused ? "已暂停自动刷新" : "自动刷新"} · 最近读取 ${new Date().toLocaleTimeString()}`, false);
  } catch (error) {
    if (!current()) return;
    logsView.dataset.error = "true";
    setLogsState(logsLoaded ? "自动刷新失败，已保留上次快照" : "日志读取失败，请重试", true);
    if (!logsLoaded) showStatus(error.message, true);
  }
};
const startLogPolling = () => {
  stopLogPolling();
  if (view !== "detail" || detailSection !== "logs" || logsPaused || document.visibilityState === "hidden") return;
  fetchLogs();
  if (!(logsService && logsService.value)) return;
  logsTimer = setInterval(fetchLogs, LOG_REFRESH_MS);
};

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
  const visibleRecords = app.backup && app.backup.node_enabled === false
    ? records.filter((record) => record.destination !== "node")
    : records;
  const counts = {
    http: app.rules_error ? 0 : rules.length,
    backup: app.backups_error ? 0 : visibleRecords.length,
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
  if (detailTitle) detailTitle.textContent = app.name || app.id;
  const detailMark = document.querySelector("#detail-mark");
  if (detailMark) {
    const mark = appMark(app.name || app.id);
    detailMark.textContent = mark.letters;
    detailMark.dataset.tone = mark.tone;
  }
  document.querySelector("#detail-context").textContent = `节点：${agentDisplayName(selectedAgent())} · 应用：${app.id}`;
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
  if (appChanged) resetLogsTerminal();
  scheduleImageRefresh([app]);
};

const setDetailSection = async (section) => {
  const navigation = navigationSnapshot();
  const next = section || "overview";
  const previousSection = detailSection;
  if (next !== "files" && !(await filesWorkspace.confirmLeave())) return false;
  if (!navigationCurrent(navigation)) return false;
  if (next !== detailSection) advanceNavigation();
  if (detailSection === "logs" && next !== "logs") stopLogPolling();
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
  }
  if (next === "files" && detailApp) filesWorkspace.bind(detailApp);
  if (next === "compose") {
    paintCodeEditor(detailComposeInput);
    paintCodeEditor(detailEnvInput);
  }
  if (next === "logs") {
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
  if (view === "detail" && selectedAppID) {
    url.searchParams.set("app", selectedAppID);
    url.searchParams.set("section", detailSection || "overview");
  } else {
    url.searchParams.delete("app");
    url.searchParams.delete("section");
  }
  if (url.href !== window.location.href) window.history.replaceState({}, "", url);
};

const leaveDetail = async ({ force } = {}) => {
  const navigation = navigationSnapshot();
  const leavingAppID = selectedAppID;
  if (!force && !(await confirmLeaveEditor())) return false;
  if (!navigationCurrent(navigation)) return false;
  advanceNavigation();
  stopLogPolling();
  resetLogsTerminal();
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
    const payload = await panelJSON(`api/apps/${encodeURIComponent(appID)}`);
    if (!navigationCurrent(navigation) || request !== detailRequest) return;
    const app = payload.app;
    if (!app) throw Object.assign(new Error("应用已不存在。"), { status: 404 });
    if (app.id !== appID || app.agent_id !== snapshot.agent) throw new Error("应用与当前节点不匹配，请刷新列表。");
    view = "detail";
    listSelectionID = appID;
    syncLocation();
    closeCreate();
    paintDetail(app, composeRevision);
    if (!(await setDetailSection(section || detailSection || "overview"))) return;
    syncListPanel();
    if (previousNavigation.view !== "detail" || previousNavigation.app !== appID) {
      detailTitle?.focus();
      // Leave application controls clear when entering a management view.
      document.querySelector("#companion-assistant").dataset.minimized = "true";
      document.querySelector("#companion-toggle").setAttribute("aria-label", "展开看板娘");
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
  const payload = await panelJSON(`api/engine?agent_id=${encodeURIComponent(snapshot.agent)}`);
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
  leaveDetail({ force: true });
  renderGuide(viewState);
  renderEngineBadge(viewState);
  showContext(executionFaceUnavailable(viewState) ? "execution-unavailable" : "unready");
};

const executionFaceUnavailable = (engine) => agentOnline && engine?.state === "report-offline";

const showContext = (which) => {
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
const scheduleImageRefresh = (apps) => {
  clearTimeout(imageRefreshTimer);
  imageRefreshTimer = null;
  if (imageRefreshAgent !== selectedAgentID) {
    imageRefreshAgent = selectedAgentID;
    imageRefreshAttempts = 0;
  }
  if (!apps.some((app) => app.image_checking)) {
    imageRefreshAttempts = 0;
    return;
  }
  if (imageRefreshAttempts >= 10) return;
  const snapshot = contextSnapshot();
  imageRefreshTimer = setTimeout(async () => {
    imageRefreshTimer = null;
    if (!contextCurrent(snapshot) || document.visibilityState === "hidden") return;
    if (busy || !createPanel.hidden || view === "detail" && detailSection !== "overview") { scheduleImageRefresh(apps); return; }
    imageRefreshAttempts += 1;
    const navigation = navigationSnapshot();
    try {
      if (view === "detail") {
        await showDetail(selectedAppID, detailSection);
      } else {
        const payload = await panelJSON(`api/apps?agent_id=${encodeURIComponent(snapshot.agent)}`);
        if (!navigationCurrent(navigation)) return;
        renderApps(payload.apps);
        syncListPanel();
      }
    } catch (_error) {
      if (navigationCurrent(navigation)) scheduleImageRefresh(apps);
    }
  }, 1500);
};

const applyInventoryFilter = () => {
  const query = (document.querySelector("#app-search")?.value || "").trim().toLocaleLowerCase();
  const filter = document.querySelector("#app-filter")?.value || "all";
  const rows = Array.from(listNode.querySelectorAll(".app-card"));
  let visible = 0;
  let visibleAttention = 0;
  let visibleRunning = 0;
  rows.forEach((row) => {
    const bucket = row.dataset.bucket || "stopped";
    const matches = filter === "all"
      || filter === "running" && bucket === "running"
      || filter === "updates" && row.dataset.updateAvailable === "true"
      || filter === "stopped" && bucket === "stopped";
    row.hidden = !matches || !(row.dataset.search || "").includes(query);
    if (!row.hidden) {
      visible += 1;
      if (row.dataset.fleetRank === "running") visibleRunning += 1;
      else visibleAttention += 1;
    }
  });
  const grouped = !query && filter === "all";
  listNode.querySelectorAll(".fleet-group").forEach((group) => {
    const count = group.dataset.group === "attention" ? visibleAttention : visibleRunning;
    group.hidden = !grouped || count === 0;
    const num = group.querySelector("b");
    if (num) num.textContent = String(count);
  });
  document.querySelector("#app-no-results").hidden = !rows.length || visible > 0;
  if (inventoryChipsNode) {
    inventoryChipsNode.querySelectorAll("[data-filter]").forEach((chip) => {
      chip.setAttribute("aria-pressed", String(chip.dataset.filter === filter));
    });
  }
  const summary = document.querySelector("#inventory-summary");
  if (query || filter !== "all") summary.textContent = `${visible} / ${rows.length}`;
  else if (visibleAttention) summary.textContent = `${visibleAttention} 个需要关注`;
  else summary.textContent = `${rows.length} 个应用`;
};
const searchInput = document.querySelector("#app-search");
const searchClear = document.querySelector("#app-search-clear");
const syncSearchClear = () => {
  if (searchClear) searchClear.hidden = !(searchInput && searchInput.value);
};
searchInput?.addEventListener("input", () => { syncSearchClear(); applyInventoryFilter(); });
searchInput?.addEventListener("keydown", (event) => {
  if (event.key !== "Escape" || event.isComposing) return;
  event.stopPropagation();
  if (searchInput.value) {
    searchInput.value = "";
    syncSearchClear();
    applyInventoryFilter();
  } else {
    searchInput.blur();
  }
});
searchClear?.addEventListener("click", () => {
  if (!searchInput) return;
  searchInput.value = "";
  syncSearchClear();
  applyInventoryFilter();
  searchInput.focus();
});
document.querySelector("#app-filter-reset")?.addEventListener("click", () => {
  if (searchInput) searchInput.value = "";
  const filterSelect = document.querySelector("#app-filter");
  if (filterSelect) filterSelect.value = "all";
  syncSearchClear();
  applyInventoryFilter();
  searchInput?.focus();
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
  if (view !== "detail" || busy || document.querySelector("dialog[open]")) return;
  const target = event.target;
  if (target instanceof HTMLElement && (target.matches("input, textarea, select") || target.isContentEditable)) return;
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
      flag.dataset.tone = update ? "warning" : (app.status === "异常" ? "danger" : "muted");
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
  addFact("节点", agentDisplayName(agent) || "未选择");
  addFact("引擎", lastEngine?.version ? `Docker ${lastEngine.version}` : (engineReady ? "Docker 已就绪" : "状态未知"));
  addFact("应用", `${list.length} 个`);
  nodePanel.append(nodeTitle, facts);

  const quickPanel = document.createElement("section");
  quickPanel.className = "idle-panel";
  const quickTitle = document.createElement("h3");
  quickTitle.textContent = "快速开始";
  const quickCopy = document.createElement("p");
  quickCopy.className = "idle-desc";
  quickCopy.textContent = "部署新的 Compose 应用，或清理节点上不再使用的镜像。";
  const canOperate = Boolean(selectedAgentID && engineReady && agentOnline);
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

const renderApps = (apps) => {
  const list = sortFleet(Array.isArray(apps) ? apps : []);
  lastApps = list;
  const attention = list.filter((app) => fleetRank(app) < 3);
  const running = list.filter((app) => fleetRank(app) === 3);
  const nodes = [];
  if (attention.length && running.length) nodes.push(fleetGroup("attention", "需要关注", attention.length));
  nodes.push(...attention.map(renderApp));
  if (attention.length && running.length) nodes.push(fleetGroup("running", "运行中", running.length));
  nodes.push(...running.map(renderApp));
  listNode.replaceChildren(...nodes);
  scheduleImageRefresh(list);
  countNode.hidden = list.length === 0;
  countNode.textContent = `${list.length} 个`;
  markSelectedApp(view === "detail" ? selectedAppID : listSelectionID);
  renderInventoryChips(list);
  renderFleetFocus(list);
  renderIdleOverview(list);
  applyInventoryFilter();
  syncListPanel();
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
  if (!selectedAgentID || !agentOnline || !engineReady || !retained.length) return false;
  workspaceNode.hidden = false;
  renderApps(retained);
  showWorkspaceStale(`刷新失败，显示上次读取的 ${retained.length} 个应用。${error?.message || ""}`);
  return true;
};

const renderWorkspace = async () => {
  clearWorkspaceStale();
  const seq = ++workspaceSeq;
  const snapshot = contextSnapshot();
  const pendingRestore = restoreTarget;
  restoreTarget = null;
  const keepDetailID = view === "detail" ? selectedAppID : (pendingRestore ? pendingRestore.app : "");
  const keepDetailApp = detailApp;
  const composeRevision = composeDraft.revision;
  const keepSection = view === "detail" ? detailSection : (pendingRestore ? pendingRestore.section : "overview");
  const agent = selectedAgent();
  agentOnline = isAgentOnline(agent);
  engineReady = false;
  lastEngine = null;
  deniedNode.hidden = true;
  unavailableNode.hidden = true;
  workspaceNode.hidden = true;
  emptyNode.hidden = true;
  closeCreate();
  const navigation = navigationSnapshot();
  showStatus("", false);
  renderApps([]);
  if (!selectedAgentID) {
    leaveDetail({ force: true });
    renderEngineBadge(null);
    showContext(agentsCache.length ? "empty" : "undeployed");
    return;
  }
  if (!agentOnline) {
    leaveDetail({ force: true });
    renderEngineBadge(null);
    showContext("offline");
    return;
  }
  showContext("");
  let engine = null;
  try {
    engine = await loadEngine();
  } catch (error) {
    if (seq !== workspaceSeq) return;
    leaveDetail({ force: true });
    renderEngineBadge(null);
    showContext(error.denied ? "denied" : "detection-failed");
    if (error.denied) engineStatus.textContent = "无权管理该节点";
    return false;
  }
  if (seq !== workspaceSeq) return;
  lastEngine = engine;
  engineReady = engine?.ready === true;
  renderEngineBadge(engine);
  if (!engineReady) {
    leaveDetail({ force: true });
    renderGuide(engine);
    showContext(executionFaceUnavailable(engine) ? "execution-unavailable" : engine?.state === "missing" ? "unready" : "detection-failed");
    return false;
  }
  showContext("");
  workspaceNode.hidden = false;
  let payload;
  try {
    payload = await panelJSON(`api/apps?agent_id=${encodeURIComponent(snapshot.agent)}`);
  } catch (error) {
    if (seq !== workspaceSeq || !navigationCurrent(navigation)) return;
    throw error;
  }
  if (seq !== workspaceSeq || !contextCurrent(snapshot)) return;
  // Collection data belongs to the node; restoring a detail page also belongs to
  // the exact navigation and detail object that initiated this refresh.
  renderApps(payload.apps);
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
    const restored = await showDetail(keepDetailID, keepSection, composeRevision);
    return payload.error ? false : restored;
  } else {
    syncListPanel();
    return !payload.error;
  }
};

const loadAgents = async () => {
  const payload = await panelJSON("/panel-api/agents");
  const remotes = Array.isArray(payload.agents)
    ? payload.agents.filter((agent) => agent && agent.is_local !== true && agent.mode !== "local")
    : [];
  const plugin = await panelJSON("/panel-api/plugins/docker-app");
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
  const requested = new URLSearchParams(window.location.search).get("agent_id") || "";
  selectedAgentID = agentsCache.some((agent) => agent.id === requested)
    ? requested
    : (agentsCache.length === 1 ? agentsCache[0].id : "");
  agentPicker.refresh(selectedAgentID);
  const requestedApp = new URLSearchParams(window.location.search).get("app") || "";
  const requestedSection = new URLSearchParams(window.location.search).get("section") || "overview";
  restoreTarget = requestedApp && selectedAgentID ? { app: requestedApp, section: requestedSection } : null;
};

agentPicker.onChange = async (value) => {
  if (busy) { agentPicker.setValue(selectedAgentID); return; }
  if (!(await confirmLeaveEditor())) {
    agentPicker.setValue(selectedAgentID);
    return;
  }
  leaveDetail({ force: true });
  contextVersion += 1;
  selectedAgentID = String(value || "");
  listSelectionID = "";
  document.querySelector("#app-search").value = "";
  document.querySelector("#app-filter").value = "all";
  syncLocation();
  closeCreate();
  try {
    await renderWorkspace();
  } catch (error) {
    showStatus(error.message, true);
  }
};

const refreshWorkspace = async () => {
  if (busy || !(await confirmLeaveEditor())) return;
  composeFilledFor = "";
  // The refresh clears the list before it reads, so the rows to fall back to
  // have to be captured first.
  const previous = lastApps.slice();
  try {
    await renderWorkspace();
  } catch (error) {
    // The retained list already carries its own stale banner, so the toast is
    // reserved for the case where there is nothing left to show.
    if (!retainWorkspaceAfterFailure(error, previous)) showStatus(error.message, true);
  }
};

document.querySelector("#workspace-refresh")?.addEventListener("click", refreshWorkspace);
if (workspaceStaleRetry) workspaceStaleRetry.addEventListener("click", refreshWorkspace);

if (deployToggle) {
  deployToggle.addEventListener("click", () => {
    if (!selectedAgentID) {
      showStatus("请先选择一台节点。", true);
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

const runDiskCleanup = async () => {
  if (busy || !selectedAgentID) return;
  if (!agentOnline || !engineReady) { showStatus("当前节点无法清理磁盘，请检查节点状态。", true); return; }
  const agentID = selectedAgentID;
  const target = agentDisplayName(selectedAgent());
  setBusy(true);
  try {
    const payload = await panelJSON(`api/disk-cleanup?agent_id=${encodeURIComponent(agentID)}`);
    const previewed = payload.cleanup;
    if (!previewed) throw new Error("未获得磁盘清理预览，请重试。");
    if (diskCleanupPreviewFailed(previewed)) throw new Error(formatDiskCleanupPreviewFailure(previewed));
    const empty = previewed.empty === true;
    const ok = await askConfirm({
      title: `清理节点磁盘 · ${target}`, body: formatDiskCleanupBody(previewed),
      confirm: "清理", cancel: empty ? "知道了" : "取消", danger: !empty, hideConfirm: empty,
    });
    if (!ok || empty) { showStatus(empty ? "没有可清理项。" : "已取消，未清理节点磁盘。", false, "cancelled"); return; }
    showStatus(`正在清理节点 ${target}…`, false, "running");
    const result = await sendPluginJSON("api/disk-cleanup", { agent_id: agentID, confirm: true });
    const cleanup = result.cleanup;
    if (!cleanup || !["success", "partial", "failed"].includes(cleanup.status)) throw new Error("未获得可确认的清理结果，请刷新检查节点状态。");
    const steps = [cleanup.images_status, cleanup.builder_cache_status];
    const allDone = steps.every((step) => step === "success" || step === "skipped");
    const state = cleanup.unchanged ? "cancelled" : cleanup.status === "partial" ? "partial" : cleanup.status === "success" && allDone ? "succeeded" : "failed";
    showStatus(`节点 ${target}\n${formatDiskCleanupResult(cleanup)}`, state === "partial" || state === "failed", state);
  } catch (error) {
    showStatus(error.message, true);
  } finally {
    setBusy(false);
  }
};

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
  templateRoot.querySelectorAll("[data-template]").forEach((button) => {
    button.addEventListener("click", () => {
      applyCreateTemplate(button.dataset.template);
    });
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
          flashCopied(logsCopy);
        } catch (error) {
          showStatus(error.message, true);
        }
      });
    }
    if (logsFilterInput) {
      logsFilterInput.addEventListener("input", applyLogsFilter);
      logsFilterInput.addEventListener("keydown", (event) => {
        if (event.key === "Escape" && logsFilterInput.value) {
          event.stopPropagation();
          logsFilterInput.value = "";
          applyLogsFilter();
        }
      });
    }
    logsLevelBtns.forEach((button) => {
      button.addEventListener("click", () => {
        logsLevelFilter = button.dataset.logLevel || "all";
        applyLogsFilter();
      });
    });
    if (logsWrapBtn) {
      logsWrapBtn.addEventListener("click", () => {
        logsWrapEnabled = !logsWrapEnabled;
        logsWrapBtn.setAttribute("aria-pressed", String(logsWrapEnabled));
        if (logsView) logsView.dataset.wrap = logsWrapEnabled ? "true" : "false";
      });
    }
    if (logsJumpBottom) {
      logsJumpBottom.addEventListener("click", () => {
        logsScrollingByReader = false;
        logsFollowing = true;
        syncLogsFollow();
        scrollLogsToEnd({ smooth: true });
      });
    }

if (logsDownload) {
  logsDownload.addEventListener("click", () => {
    const text = logsSnapshotText();
    if (!text) {
      showStatus("当前没有可下载的日志。", true);
      return;
    }
    downloadTextFile(logsFileName(), text);
    showStatus("已下载当前日志快照。", false);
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
      flashCopied(copyScript);
    } catch (error) {
      showStatus(error.message, true);
    }
  });
}

if (copyDaemon) {
  copyDaemon.addEventListener("click", async () => {
    try {
      await copyText(daemonNode ? daemonNode.textContent : "");
      flashCopied(copyDaemon);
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
const deployProgressBar = document.querySelector("#deploy-progress-bar");
const deployProgressCopy = document.querySelector("#deploy-progress-copy");
const deployProgressHide = document.querySelector("#deploy-progress-hide");
const deployProgressCancel = document.querySelector("#deploy-progress-cancel");
const deployProgressClose = document.querySelector("#deploy-progress-close");
let deployWatch = null;
let deployStartedAt = 0;
let deployPollTimer = 0;
let deployFailures = 0;
const deployTerminalPhase = (phase) => phase === "succeeded" || phase === "failed" || phase === "cancelled";
const deployElapsed = () => {
  const seconds = Math.max(0, Math.floor((Date.now() - deployStartedAt) / 1000));
  const minutes = Math.floor(seconds / 60);
  const rest = seconds % 60;
  return minutes ? `已进行 ${minutes} 分 ${String(rest).padStart(2, "0")} 秒` : `已进行 ${rest} 秒`;
};
const renderDeployProgress = (deploy) => {
  if (!deployProgress || !deploy) return;
  const terminal = deployTerminalPhase(deploy.phase);
  if (deployProgressBar) deployProgressBar.dataset.phase = deploy.phase || "running";
  deployProgressTitle.textContent = deploy.phase === "succeeded" ? "部署完成" : deploy.phase === "failed" ? "部署失败" : deploy.phase === "cancelled" ? "部署已停止" : `正在部署 ${deployWatch?.id || ""}`.trim();
  deployProgressPhase.textContent = deploy.error || deploy.message || "";
  deployProgressMeta.textContent = deployElapsed();
  const shell = deployProgressLog.parentElement;
  const nearEnd = !shell || shell.scrollHeight - shell.scrollTop - shell.clientHeight <= 48;
  deployProgressLog.textContent = deploy.logs || "还没有日志。镜像开始拉取后，进度会出现在这里。";
  if (nearEnd && shell) shell.scrollTop = shell.scrollHeight;
  deployProgressHide.hidden = terminal;
  deployProgressCancel.hidden = terminal || !deployWatch?.accepted;
  deployProgressClose.hidden = !terminal;
};
const stopDeployWatch = () => {
  clearTimeout(deployPollTimer);
  deployPollTimer = 0;
  if (statusNode) delete statusNode.dataset.deploy;
};
const showDeployDialog = () => {
  if (!deployProgress) return;
  if (!deployProgress.open) deployProgress.showModal();
  if (statusNode) delete statusNode.dataset.deploy;
  if (deployWatch?.accepted && !deployTerminalPhase(deployWatch.phase) && !deployPollTimer) {
    deployFailures = 0;
    deployPollTimer = setTimeout(pollDeploy, 300);
  }
};
const hideDeployDialog = () => {
  if (deployProgress?.open) deployProgress.close();
  if (!deployWatch || deployTerminalPhase(deployWatch.phase)) return;
  if (statusNode) statusNode.dataset.deploy = "active";
  showStatus(`正在部署 ${deployWatch.id}，点击查看进度`, false, "running");
};
const finishDeployWatch = async (deploy, updating) => {
  stopDeployWatch();
  if (deployWatch) deployWatch.phase = deploy.phase;
  renderDeployProgress(deploy);
  const form = deployWatch?.form;
  const draft = updating ? composeDraft : createDraft;
  setBusy(false);
  if (deploy.phase === "succeeded") {
    // The persisted configuration becomes the draft baseline before any fallible refresh.
    draft.capture();
    updateDraftIndicators();
    if (updating) composeFilledFor = "";
    else closeCreate();
    showFormFeedback(form, "已保存。", "succeeded");
    showStatus(updating ? "已更新应用。" : "已部署应用。", false);
    try {
      const refreshed = await renderWorkspace();
      if (refreshed === false) throw new Error("节点或详情未能刷新");
      showStatus(updating ? "已更新应用。" : "已部署应用。", false);
    } catch (refreshError) {
      showStatus(`${updating ? "应用已更新" : "应用已部署"}，但列表刷新失败：${refreshError.message}`, true, "partial");
      showFormFeedback(form, "操作已完成，但页面刷新失败。请稍后刷新，无需重复提交。", "partial");
    }
    return;
  }
  if (deploy.phase === "cancelled") {
    showFormFeedback(form, "已停止部署，输入已保留。", "cancelled");
    showStatus("已停止部署。", false, "cancelled");
    return;
  }
  const message = deploy.error || deploy.message || "部署失败";
  showFormFeedback(form, message);
  showStatus(message, true);
};
const pollDeploy = async () => {
  const watch = deployWatch;
  if (!watch) return;
  deployPollTimer = 0;
  try {
    const payload = await sendPluginJSON("api/deploy-jobs", { action: "status", id: watch.id, agent_id: watch.agent_id });
    deployFailures = 0;
    const deploy = payload.deploy || {};
    watch.phase = deploy.phase;
    renderDeployProgress(deploy);
    if (deployTerminalPhase(deploy.phase)) {
      await finishDeployWatch(deploy, watch.updating);
      return;
    }
  } catch (error) {
    deployFailures += 1;
    if (deployProgressPhase) {
      deployProgressPhase.textContent = deployFailures >= 3
        ? "暂时读不到进度。部署可能仍在节点上继续。"
        : `正在重试读取进度… ${error.message || ""}`.trim();
    }
    if (deployFailures >= 3) {
      if (deployProgressClose) deployProgressClose.hidden = false;
      setBusy(false);
      return;
    }
  }
  if (deployWatch) deployPollTimer = setTimeout(pollDeploy, 1500);
};
if (deployProgress) {
  deployProgress.addEventListener("cancel", (event) => {
    event.preventDefault();
    hideDeployDialog();
  });
  deployProgressHide?.addEventListener("click", hideDeployDialog);
  deployProgressClose?.addEventListener("click", () => deployProgress.close());
  deployProgressCopy?.addEventListener("click", () => {
    const text = deployProgressLog?.textContent || "";
    if (!text) return;
    copyText(text).then(() => flashCopied(deployProgressCopy)).catch((error) => showStatus(error.message, true));
  });
  deployProgressCancel?.addEventListener("click", async () => {
    if (!deployWatch) return;
    deployProgressCancel.disabled = true;
    try {
      const payload = await sendPluginJSON("api/deploy-jobs", { action: "cancel", id: deployWatch.id, agent_id: deployWatch.agent_id });
      await finishDeployWatch(payload.deploy || { phase: "cancelled", message: "已停止这次部署。" }, deployWatch.updating);
    } catch (error) {
      if (deployProgressBar) deployProgressBar.dataset.phase = "failed";
    if (deployProgressPhase) deployProgressPhase.textContent = error.message;
    } finally {
      deployProgressCancel.disabled = false;
    }
  });
  statusNode?.addEventListener("click", () => {
    if (statusNode.dataset.deploy === "active") showDeployDialog();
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
  if (!selectedAgentID || !agentOnline || !engineReady) {
    showFormFeedback(form, "当前节点无法部署，请检查节点状态。");
    return;
  }
  const data = new FormData(form);
  const nextApp = {
    id: updating ? detailApp.id : String(data.get("id") || "").trim(),
    agent_id: selectedAgentID,
    compose: String(data.get("compose") || ""),
    env: String(data.get("env") || ""),
    auto_update: data.get("auto_update") === "on",
  };
  setBusy(true, false);
  showFormFeedback(form, updating ? "正在保存 Compose…" : "正在部署应用…", "running");
  try {
    const previewed = await sendPluginJSON("api/apps/preview", {
      id: nextApp.id,
      agent_id: nextApp.agent_id,
      compose: nextApp.compose,
    });
    if (!(await confirmComposeRisk(previewed.preview, nextApp))) {
      showFormFeedback(form, "已取消，输入已保留。", "cancelled");
      setBusy(false);
      return;
    }
    const payload = { ...nextApp };
    if (previewed.preview?.digest) payload.confirm = previewed.preview.digest;
    deployWatch = { ...payload, updating, form, phase: "preparing" };
    deployStartedAt = Date.now();
    deployFailures = 0;
    renderDeployProgress({ phase: "preparing", message: "正在连接节点…", logs: "等待部署日志…" });
    showDeployDialog();
    const started = await sendPluginJSON("api/deploy-jobs", payload);
    deployWatch.accepted = true;
    const deploy = started.deploy || { phase: "succeeded", message: "部署完成。", logs: started.error || "" };
    deployWatch.phase = deploy.phase;
    renderDeployProgress(deploy);
    if (deployTerminalPhase(deploy.phase)) {
      await finishDeployWatch(deploy, updating);
      return;
    }
    deployPollTimer = setTimeout(pollDeploy, 1500);
  } catch (error) {
    showFormFeedback(form, error.message);
    showStatus(error.message, true);
    if (deployProgressBar) deployProgressBar.dataset.phase = "failed";
    if (deployProgressPhase) deployProgressPhase.textContent = error.message;
    if (deployProgressHide) deployProgressHide.hidden = true;
    if (deployProgressCancel) deployProgressCancel.hidden = true;
    if (deployProgressClose) deployProgressClose.hidden = false;
    setBusy(false);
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
  if (filesEditor && !filesEditor.hidden) {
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

const companion = document.querySelector("#companion-assistant");
const companionToggle = document.querySelector("#companion-toggle");
const companionTools = document.querySelector("#companion-tools");
const companionPanel = document.querySelector("#companion-panel");
const companionMessage = document.querySelector("#companion-message");
// The companion starts as a small, closable helper at every width. Its artwork
// is loaded by companion.js on the first expand, so the first screen stays light.
let companionMessageTimer;
let companionGreeting = 0;
let companionDragged = false;
const closeCompanion = (restoreFocus = false) => {
  companionPanel.hidden = true;
  companionTools.setAttribute("aria-expanded", "false");
  if (restoreFocus) (companion.dataset.minimized === "true" || !companionTools.getClientRects().length ? companionToggle : companionTools).focus();
};
const greetCompanion = () => {
  const greetings = ["在呢，今天也一起照看应用吧。", "配置记得保存哦。", "想找什么功能？点旁边的 ··· 就好。"];
  companionMessage.textContent = busy ? "操作还在进行，稍等一下哦。" : greetings[companionGreeting++ % greetings.length];
  companionMessage.hidden = false;
  clearTimeout(companionMessageTimer);
  companionMessageTimer = setTimeout(() => {companionMessage.hidden = true;}, 3500);
  document.dispatchEvent(new CustomEvent("companion-motion"));
};
companionToggle.addEventListener("click", () => {
  if (companionDragged) {companionDragged = false; return;}
  if (companion.dataset.minimized === "true") {
    companion.dataset.minimized = "false";
    companionToggle.setAttribute("aria-label", "与看板娘打招呼");
    document.dispatchEvent(new CustomEvent("companion-expand"));
    return;
  }
  if (!companion.dataset.renderer || companion.dataset.renderer === "failed") {companionTools.click(); return;}
  closeCompanion();
  greetCompanion();
});
companionTools.addEventListener("click", () => {
  if (!companionPanel.hidden) {closeCompanion(); return;}
  companionMessage.hidden = true;
  document.querySelector("#companion-copy").textContent = "点角色可以打招呼，拖动角色可以换位置。应用操作仍会经过原有确认。";
  companionPanel.querySelector('[data-companion-action="deploy"]').disabled = busy || !deployToggle?.getClientRects().length || deployToggle.disabled;
  companionPanel.querySelector('[data-companion-action="refresh"]').disabled = busy;
  const paused = companion.dataset.motion === "paused";
  document.querySelector("#companion-pause").setAttribute("aria-pressed", String(paused));
  document.querySelector("#companion-pause").textContent = paused ? "播放动作" : "暂停动作";
  companionPanel.hidden = false;
  companionTools.setAttribute("aria-expanded", "true");
  document.dispatchEvent(new CustomEvent("companion-expand"));
});
document.querySelector("#companion-close").addEventListener("click", () => closeCompanion(true));
document.querySelector("#companion-dismiss")?.addEventListener("click", () => {
  closeCompanion();
  companion.hidden = true;
});
document.querySelector("#companion-minimize").addEventListener("click", () => {
  companionMessage.hidden = true;
  companion.dataset.minimized = "true";
  companionToggle.setAttribute("aria-label", "展开看板娘");
  closeCompanion(true);
});
const companionPause = document.querySelector("#companion-pause");
companionPause.addEventListener("click", () => {
  const paused = companion.dataset.motion !== "paused";
  companion.dataset.motion = paused ? "paused" : "playing";
  companionPause.setAttribute("aria-pressed", String(paused));
  companionPause.textContent = paused ? "播放动作" : "暂停动作";
  document.dispatchEvent(new CustomEvent("companion-pause", {detail:{paused}}));
});
companionPanel.querySelectorAll("[data-companion-action]").forEach((button) => {
  button.addEventListener("click", () => {
    if (busy) return;
    closeCompanion();
    const target = button.dataset.companionAction === "deploy" ? deployToggle : document.querySelector("#workspace-refresh");
    if (target && !target.disabled && target.getClientRects().length) {target.focus(); target.click();}
  });
});
let companionDrag;
companionToggle.addEventListener("pointerdown", event => {
  if (event.button !== 0 || companion.dataset.minimized === "true") return;
  const bounds = companionToggle.getBoundingClientRect();
  companionDrag = {id:event.pointerId,x:event.clientX,y:event.clientY,right:innerWidth-bounds.right,bottom:innerHeight-bounds.bottom};
  companionDragged = false;
  companionToggle.setPointerCapture(event.pointerId);
});
companionToggle.addEventListener("pointermove", event => {
  if (!companionDrag || event.pointerId !== companionDrag.id) return;
  const dx = event.clientX-companionDrag.x, dy = event.clientY-companionDrag.y;
  if (!companionDragged && Math.hypot(dx,dy)<7) return;
  companionDragged = true;
  closeCompanion(); companionMessage.hidden = true;
  const box = companionToggle.getBoundingClientRect();
  companion.style.right = `${Math.max(8, Math.min(innerWidth-box.width-8, companionDrag.right-dx))}px`;
  companion.style.bottom = `${Math.max(8, Math.min(innerHeight-box.height-8, companionDrag.bottom-dy))}px`;
});
const releaseCompanion = () => {companionDrag = null;};
companionToggle.addEventListener("pointerup", releaseCompanion);
companionToggle.addEventListener("pointercancel", releaseCompanion);
window.addEventListener("resize", () => {
  companion.style.right=""; companion.style.bottom=""; closeCompanion();
  if (matchMedia("(max-width: 520px)").matches) {
    companion.dataset.minimized="true";
    companionToggle.setAttribute("aria-label", "展开看板娘");
  }
});
document.addEventListener("keydown", (event) => {
  if (event.key === "Escape") {companionMessage.hidden=true; if (!companionPanel.hidden) {event.preventDefault(); closeCompanion(companion.contains(document.activeElement));}}
});
document.addEventListener("pointerdown", event => {if (!companion.contains(event.target)) {closeCompanion(); companionMessage.hidden=true;}});
document.addEventListener("focusin", event => {
  companion.classList.remove("is-yielding");
  if (companion.contains(event.target)) return;
  closeCompanion(); companionMessage.hidden=true;
  const focused = event.target.getBoundingClientRect?.(), mascot = companionToggle.getBoundingClientRect();
  if (focused && focused.right>mascot.left && focused.left<mascot.right && focused.bottom>mascot.top && focused.top<mascot.bottom) companion.classList.add("is-yielding");
});

(async () => {
  try {
    await loadAgents();
    await renderWorkspace();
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
