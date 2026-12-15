const i18n = window.NREUI && window.NREUI.i18n;
const isEn = () => Boolean(i18n && typeof i18n.isEn === "function" && i18n.isEn());
const pick = (zh, en) => (isEn() ? en : zh);
if (i18n && typeof i18n.register === "function") {
  i18n.register({
    page_title: ["四层反向穿透", "L4 Reverse Tunnel"],
    eyebrow: ["网络 / 四层反向穿透", "Network / L4 Reverse Tunnel"],
    hero_title: ["反向穿透映射", "Reverse Tunnel Mappings"],
    hero_lede: [
      "公网客户端连接入口节点的公开端口，出口节点主动建立反向通道，再访问它能到达的内网服务。回程沿同一条链路返回。",
      "Public clients connect to a listen port on the entry node; the exit node dials a reverse channel and reaches the private service. Return traffic follows the same path."
    ],
    create_mapping: ["新建映射", "New Mapping"],
    help_summary: ["入口、反向通道和出口是怎么走通的？", "How do entry, reverse channel, and exit connect?"],
    route_guide_title: ["流量关系说明", "Traffic flow guide"],
    guide_1_title: ["公网客户端连接入口", "Clients connect to entry"],
    guide_1_desc: ["连的是入口节点上的监听端口，不是出口，也不是面板", "Connects to the listen port on the entry node—not the exit or panel"],
    guide_2_title: ["反向通道送到出口", "Reverse channel to exit"],
    guide_2_desc: ["出口主动建链。无中继则直连入口；有中继则按添加顺序从入口走到出口", "Exit initiates the tunnel—direct to entry, or through relay hops in listed order"],
    guide_3_title: ["出口连接内网服务", "Exit reaches internal service"],
    guide_3_desc: ["由出口节点访问这个地址；不是入口去连", "Dialed from the exit node, not the entry node"],
    guide_flow_label: ["转发顺序：", "Forwarding order: "],
    guide_flow_desc: ["客户端 → 入口 → 第 1 跳中继 → 第 2 跳中继 → … → 出口 → 内网服务。不添加中继时，入口与出口直连。", "Client → Entry → Hop 1 → Hop 2 → ... → Exit → Private service. Without relays, entry connects directly to exit."],
    guide_relay_label: ["中继顺序：", "Relay order: "],
    guide_relay_desc: ["从上到下就是实际转发顺序：入口 → 第 1 跳 → 第 2 跳 → … → 出口。选项末尾的数字是监听器 ID，不是跳号。", "Top-to-bottom matches actual forwarding order: Entry → Hop 1 → Hop 2 → ... → Exit. Trailing numbers are listener IDs, not hop numbers."],
    guide_addr_label: ["地址归属：", "Address scope: "],
    loading: ["正在加载映射…", "Loading mappings..."],
    unavailable_title: ["暂时无法管理反向穿透映射", "Reverse tunnel management unavailable"],
    unavailable_desc: ["页面已打开，但还不能读取映射列表。刷新页面，或确认宿主反向通道已就绪。", "The page loaded, but mappings could not be fetched. Refresh or verify the host reverse channel is ready."],
    denied_title: ["无权管理反向穿透映射", "Access denied"],
    denied_desc: ["当前操作人没有读取或改动反向穿透映射的权限。请联系管理员授予对应权限。", "Your account does not have permission to view or modify reverse tunnel mappings."],
    mappings_heading: ["映射", "Mappings"],
    mappings_desc: ["每条映射把入口端口经反向通道接到出口侧的内网服务。", "Each mapping routes a public entry port over a reverse channel to a private service on the exit side."],
    engine_status: ["通道状态由宿主反向通道实时投影。", "Channel states are projected live from the host reverse channel."],
    empty_title: ["还没有映射", "No mappings yet"],
    empty_desc: ["新建第一条映射，把入口端口经反向通道接到出口侧的内网服务。", "Create your first mapping to route a public entry port to a private service via reverse tunnel."],
    form_desc_create: ["按公网入口、反向通道、出口内网服务三步填写。", "Complete the 3 steps: Public Entry, Reverse Channel, and Private Service."],
    close: ["关闭", "Close"],
    wizard_steps_aria: ["新建映射步骤", "Mapping wizard steps"],
    step_1_title: ["公网入口", "Public Entry"],
    step_1_short: ["客户端连接的入口端口", "Public listen port for clients"],
    step_2_title: ["反向通道", "Reverse Channel"],
    step_2_short: ["出口主动建链，可选中继", "Exit dials tunnel, optional relays"],
    step_3_title: ["出口内网服务", "Exit Private Service"],
    step_3_short: ["由出口访问的内网地址", "Target address reached by exit"],
    step_1_hint: ["客户端连接这里；监听端口属于入口节点", "Clients connect here; the listen port belongs to the entry node"],
    field_name: ["名称", "Name"],
    optional: ["可选", "Optional"],
    field_name_ph: ["内网 Web", "Internal Web"],
    field_protocol: ["协议", "Protocol"],
    entry_agent: ["入口节点", "Entry Node"],
    loading_agents: ["正在加载节点…", "Loading nodes..."],
    listen_host: ["监听地址", "Listen Host"],
    listen_port: ["公开监听端口", "Public Listen Port"],
    listen_host_hint: ["默认 0.0.0.0，监听所有 IPv4 网卡；可填写指定本机地址，或 :: 监听 IPv6。", "Default 0.0.0.0 listens on all IPv4 interfaces; specify a local IP or :: for IPv6."],
    step_2_hint: ["出口节点主动建链；有中继时按下方列表从入口侧依次走到出口侧", "Exit initiates the tunnel; relays are traversed top-to-bottom from entry to exit"],
    exit_agent: ["出口节点", "Exit Node"],
    relay_chain: ["中继链路（可选）", "Relay Chain (Optional)"],
    add_hop: ["添加一跳", "Add Hop"],
    relay_help: ["从上到下就是实际转发顺序：入口 → 第 1 跳 → 第 2 跳 → … → 出口。不添加则出口直连入口。", "Top-to-bottom matches actual forwarding order: Entry → Hop 1 → Hop 2 → ... → Exit. Leave empty for direct connection."],
    step_3_heading: ["出口侧内网服务", "Private Service on Exit Side"],
    step_3_hint: ["由出口节点访问这个地址；127.0.0.1 表示出口节点本机", "Dialed by the exit node; 127.0.0.1 refers to the exit node itself"],
    backend_host: ["内网服务地址", "Backend Host"],
    backend_port: ["内网服务端口", "Backend Port"],
    backend_help: ["出口与入口节点不能相同。回程沿同一条链路原路返回。", "Entry and exit nodes must be different. Return traffic follows the same path."],
    cancel: ["取消", "Cancel"],
    back: ["上一步", "Back"],
    next: ["下一步", "Next"],
    create: ["创建", "Create"],
    confirm_action: ["确认操作", "Confirm Action"],
    delete_mapping: ["删除映射", "Delete Mapping"],
    confirm_delete: ["确认删除", "Confirm Delete"]
  });
}

const syncAddrNote = () => {
  const note = document.querySelector("[data-i18n-addr-note]");
  if (!note) return;
  const strong = document.createElement("strong");
  strong.textContent = pick("地址归属：", "Address scope: ");
  const code = document.createElement("code");
  code.textContent = "127.0.0.1";
  const tail = document.createTextNode(pick(
    " 表示出口节点自身，不是入口节点，也不是管理面板所在机器。",
    " refers to the exit node itself—not the entry node or the control plane."
  ));
  note.replaceChildren(strong, code, tail);
};

const statusNode = document.querySelector("#map-status");
const toastStack = document.querySelector("#map-toasts");
const loadingNode = document.querySelector("#map-loading");
const unavailableNode = document.querySelector("#map-unavailable");
const deniedNode = document.querySelector("#map-denied");
const workspaceNode = document.querySelector("#map-workspace");
const listNode = document.querySelector("#map-list");
const emptyNode = document.querySelector("#map-empty");
const countNode = document.querySelector("#map-count");
const createToggle = document.querySelector("#create-toggle");
const createEmpty = document.querySelector("#create-empty");
const mappingDialog = document.querySelector("#mapping-dialog");
const formNode = document.querySelector("#mapping-form");
const formTitle = document.querySelector("#map-form-title");
const formDesc = document.querySelector("#map-form-desc");
const formSubmit = document.querySelector("#form-submit");
const formCancel = document.querySelector("#form-cancel");
const formClose = document.querySelector("#form-close");
const wizardNext = document.querySelector("#wizard-next");
const wizardBack = document.querySelector("#wizard-back");
const wizardErrorNode = document.querySelector("#wizard-error");
const wizardStepList = document.querySelector("#wizard-steps");
const wizardStepNodes = wizardStepList ? Array.from(wizardStepList.querySelectorAll(".wizard-step")) : [];
const wizardSections = Array.from(document.querySelectorAll("[data-wizard-step]"));
const entryInput = formNode ? formNode.querySelector('input[name="entry_agent_id"]') : null;
const exitInput = formNode ? formNode.querySelector('input[name="exit_agent_id"]') : null;
const entryPickerRoot = formNode ? formNode.querySelector('[data-agent-picker="entry"]') : null;
const exitPickerRoot = formNode ? formNode.querySelector('[data-agent-picker="exit"]') : null;
const relayHops = document.querySelector("#relay-hops");
const relayAdd = document.querySelector("#relay-add");
const catalogErrorNode = document.querySelector("#catalog-error");
const mappingIDDisplay = document.querySelector("#mapping-id-display");
const catalogLoadingNode = document.querySelector("#catalog-loading");
const confirmDialog = document.querySelector("#confirm-dialog");
const confirmTitle = document.querySelector("#confirm-title");
const confirmDesc = document.querySelector("#confirm-desc");
const confirmAccept = document.querySelector("#confirm-accept");
const confirmCancel = document.querySelector("#confirm-cancel");

const fieldNodes = {
  name: formNode ? formNode.querySelector('input[name="name"]') : null,
  protocol: formNode ? formNode.querySelector('select[name="protocol"]') : null,
  listenHost: formNode ? formNode.querySelector('input[name="listen_host"]') : null,
  listenPort: formNode ? formNode.querySelector('input[name="listen_port"]') : null,
  backendHost: formNode ? formNode.querySelector('input[name="backend_host"]') : null,
  backendPort: formNode ? formNode.querySelector('input[name="backend_port"]') : null,
};

const totalSteps = 3;
const maxRelayHops = 32;

let busy = false;
let busyButton = null;
let busyButtonText = "";
let busyButtonAria = null;
let editingID = "";
let wizardStep = 1;
let catalogReady = false;
const catalogMaxAge = 30_000;
let catalogsLoadedAt = -Infinity;
let catalogRequest = null;
let openFormRequest = null;
let agentsCache = [];
let listenersCache = [];
let mappingsCache = [];
let pendingConfirm = null;
let canWrite = true;
let formBaseline = null;
let formTrigger = null;
let pendingFormFocus = null;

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

const pushToast = (message, isError) => {
  if (!message) return;
  if (statusNode) {
    statusNode.hidden = false;
    statusNode.textContent = message;
    statusNode.dataset.error = isError ? "true" : "false";
  }
  if (!toastStack) return;
  const toast = document.createElement("div");
  toast.className = `ui-toast ${isError ? "ui-toast--danger" : "ui-toast--success"}`;
  toast.setAttribute("role", isError ? "alert" : "status");
  const text = document.createElement("span");
  text.className = "map-toast__text";
  text.textContent = message;
  toast.append(text);
  if (isError) {
    const close = document.createElement("button");
    close.type = "button";
    close.className = "ui-btn ui-btn--icon ui-btn--ghost ui-btn--sm";
    close.setAttribute("aria-label", pick("关闭提示", "Dismiss notification"));
    close.textContent = "×";
    close.addEventListener("click", () => toast.remove());
    toast.append(close);
  } else {
    window.setTimeout(() => toast.remove(), 4200);
  }
  toastStack.append(toast);
};

const showStatus = (message, isError) => pushToast(message, isError);

const showCatalogError = (message) => {
  if (!catalogErrorNode) return;
  catalogErrorNode.hidden = !message;
  catalogErrorNode.textContent = message || "";
};

const showWizardError = (message) => {
  if (!wizardErrorNode) return;
  wizardErrorNode.hidden = !message;
  wizardErrorNode.textContent = message || "";
};

const clearFieldErrors = () => {
  Object.values(fieldNodes).forEach((node) => {
    if (node && window.NREUI && window.NREUI.clearFieldError) window.NREUI.clearFieldError(node);
  });
  [entryInput, exitInput].forEach((node) => {
    if (node && window.NREUI && window.NREUI.clearFieldError) window.NREUI.clearFieldError(node);
  });
  if (formNode) {
    formNode.querySelectorAll('[aria-invalid="true"]').forEach((node) => node.removeAttribute("aria-invalid"));
  }
};

const markFieldError = (node, message) => {
  if (!node) return;
  if (window.NREUI && window.NREUI.fieldError) {
    window.NREUI.fieldError(node, message);
    return;
  }
  node.setAttribute("aria-invalid", "true");
};

const newOperationKey = () => {
  const bytes = new Uint8Array(16);
  crypto.getRandomValues(bytes);
  return `operation/ui/${Array.from(bytes, (value) => value.toString(16).padStart(2, "0")).join("")}`;
};

const requestJSON = async (path, options = {}) => {
  let response;
  try {
    response = await fetch(path, {
      credentials: "same-origin",
      ...options,
      headers: { ...panelAuthHeaders(), ...(options.headers || {}) },
    });
  } catch (cause) {
    console.error("[reverse-l4] request failed", path, cause);
    throw Object.assign(new Error(pick("网络连接失败", "Network connection failed")), { network: true, status: 0, cause });
  }
  const payload = await response.json().catch(() => ({}));
  if (response.status === 401 || response.status === 403) {
    throw Object.assign(
      new Error((payload && (payload.error || payload.message)) || pick("无权管理反向穿透映射。", "Permission denied for reverse tunnel mappings.")),
      { denied: true, unauthorized: response.status === 401, status: response.status },
    );
  }
  if (!response.ok) {
    console.error("[reverse-l4] request rejected", path, response.status, payload);
    throw Object.assign(
      new Error((payload && (payload.error || payload.message)) || pick("请求失败", "Request failed")),
      { status: response.status, unavailable: response.status >= 500 },
    );
  }
  if (!payload || typeof payload !== "object") {
    throw Object.assign(new Error(pick("响应不是有效的 JSON。", "Response is not valid JSON.")), { status: response.status });
  }
  return payload;
};

const panelJSON = (path, options = {}) => requestJSON(path, options);

const pluginJSON = (path, options = {}) => {
  const headers = { ...(options.headers || {}) };
  if (!options.method || options.method === "POST") {
    headers["X-NRE-Operation-Key"] = newOperationKey();
  }
  return requestJSON(path, { ...options, headers });
};

const chineseText = (value) => /[\u4e00-\u9fff]/.test(String(value || ""));

const invalidMappingCopy = (raw) => {
  if (/entry and exit agents must differ/i.test(raw)) return pick("入口与出口节点不能相同。请重新选择出口节点。", "Entry and exit nodes must be different. Please select another exit node.");
  if (/listen port/i.test(raw)) return pick("监听端口无效。请填写 1–65535 之间的整数。", "Invalid listen port. Enter an integer between 1 and 65535.");
  if (/backend port/i.test(raw)) return pick("内网服务端口无效。请填写 1–65535 之间的整数。", "Invalid backend port. Enter an integer between 1 and 65535.");
  if (/backend host/i.test(raw)) return pick("内网服务地址格式不正确。请填写主机名或 IP，不要包含协议、路径或空格。", "Invalid backend host. Enter a hostname or IP without scheme, path, or spaces.");
  if (/listen host/i.test(raw)) return pick("监听地址格式不正确。请填写本机地址，或保留默认的 0.0.0.0。", "Invalid listen host. Enter a local IP or keep the default 0.0.0.0.");
  if (/protocol/i.test(raw)) return pick("协议只支持 TCP 或 UDP。请重新选择协议。", "Only TCP or UDP protocols are supported.");
  if (/relay chain hop/i.test(raw)) return pick("中继链路中有无效监听器。请重新选择每一跳。", "Relay chain contains an invalid listener. Please reselect each hop.");
  if (/relay chain exceeds/i.test(raw)) return pick("中继跳数超过上限。请减少中继后再试。", "Relay chain exceeds the maximum hop limit.");
  if (/name/i.test(raw)) return pick("名称不符合要求。请精简到 128 个字符以内。", "Invalid name. Keep it within 128 characters.");
  if (/\bid\b/i.test(raw)) return pick("映射 ID 无效。请刷新列表后重试。", "Invalid mapping ID. Refresh the list and try again.");
  return "";
};

const errorCopy = (error) => {
  const status = Number(error && error.status) || 0;
  const raw = String((error && error.message) || "");
  if (error && error.denied) {
    return error.unauthorized || status === 401
      ? pick("登录状态已失效。请重新登录宿主，然后刷新页面重试。", "Session expired. Please sign in to the host panel again and refresh.")
      : pick("当前账号没有反向穿透映射的管理权限。请联系管理员授予权限后刷新页面。", "Your account lacks permission to manage reverse tunnel mappings.");
  }
  // Only a rejected fetch or an explicitly network-tagged failure is a network
  // problem. A plain Error without a status is a local data-shape failure and
  // must keep its own Chinese reason instead of blaming connectivity.
  if (
    (error && (error.network === true || error.name === "TypeError")) ||
    /Failed to fetch|NetworkError|Load failed|network error/i.test(raw)
  ) {
    return pick("网络连接失败。请检查网络或宿主连接，然后重试。", "Network connection failed. Check connectivity to the host and try again.");
  }
  if (status >= 500) {
    if (/state store is unavailable/i.test(raw)) {
      return pick("映射状态存储暂时不可用。请稍后重试；若持续失败，请联系管理员。", "Mapping state store is temporarily unavailable. Please try again later.");
    }
    if (/host runtime|channel session|l4 rule|reverse channel/i.test(raw)) {
      return pick("宿主反向通道暂时不可用。请稍后重试，或确认宿主反向通道已就绪。", "Host reverse channel is temporarily unavailable. Verify it is ready and retry.");
    }
    return isEn()
      ? (raw && !chineseText(raw) ? `${raw}. Please try again later.` : "Service temporarily unavailable. Please try again later.")
      : (chineseText(raw) ? `${raw}请稍后重试；若持续失败，请联系管理员。` : "服务暂时不可用。请稍后重试；若持续失败，请联系管理员。");
  }
  if (status === 400) {
    return invalidMappingCopy(raw) || (isEn()
      ? (raw && !chineseText(raw) ? raw : "Incomplete or invalid mapping configuration. Check entry, exit, ports, and backend host.")
      : (chineseText(raw) ? raw : "映射配置不完整或格式不正确。请检查入口、出口、端口和内网服务地址后重试。"));
  }
  if (status === 404) return pick("该映射不存在或已被删除。请刷新列表后重试。", "Mapping not found or already deleted. Refresh and retry.");
  if (status === 409) return pick("已存在相同 ID 的映射。请刷新列表后重试。", "A mapping with this ID already exists. Refresh and retry.");
  if (!status && chineseText(raw)) {
    return pick(`${raw}请刷新页面后重试；若持续失败，请联系管理员。`, "Data format error. Refresh the page and try again.");
  }
  return isEn()
    ? (raw && !chineseText(raw) ? raw : "Request did not complete. Refresh and try again.")
    : (chineseText(raw) ? raw : "请求未完成。请刷新页面后重试；若持续失败，请联系管理员。");
};

// channelErrorCopy maps the bounded host reverse-channel diagnostics onto
// localized reasons with a next step. The raw value stays in the card's title/data attribute.
const channelErrorCopy = (raw) => {
  const text = String(raw || "").trim();
  if (!text) return "";
  if (/^timeout:/i.test(text) || /deadline exceeded/i.test(text)) {
    return pick("查询反向通道状态超时。请稍后重试；若持续失败，请确认宿主反向通道可用。", "Timed out querying reverse channel status. Please retry.");
  }
  if (/^cancel:/i.test(text) || /context canceled/i.test(text)) {
    return pick("查询反向通道状态被中断。请稍后重试。", "Reverse channel status query was interrupted. Please retry.");
  }
  if (/^host-error:/i.test(text) || /host runtime|channel status is unavailable/i.test(text)) {
    return pick("宿主暂时无法返回反向通道状态。请确认宿主反向通道已就绪后重试。", "Host cannot return reverse channel status right now. Verify it is ready and retry.");
  }
  if (/reverse channel is not established|reverse channel.*not established/i.test(text)) {
    return pick("反向通道尚未建立。请确认入口和出口节点在线，然后重新启用映射。", "Reverse channel is not established. Confirm entry and exit nodes are online, then re-enable the mapping.");
  }
  if (/reverse channel session is gone|no session|session is gone/i.test(text)) {
    return pick("反向通道会话已失效。请确认节点在线后重新启用映射。", "Reverse channel session expired. Confirm nodes are online and re-enable the mapping.");
  }
  if (/dial refused|connection refused/i.test(text)) {
    return pick("出口节点无法连接入口监听。请确认入口地址可达、监听端口未被防火墙拦截。", "Exit node cannot reach the entry listener. Check reachability and firewall rules.");
  }
  if (/offline|unreachable/i.test(text)) {
    return pick("出口节点目前不可达。请确认节点已启动并联网后重试。", "Exit node is currently unreachable. Confirm the node is running and connected.");
  }
  if (chineseText(text) && !isEn()) return text;
  return pick("反向通道状态异常。请确认出口节点在线后重试；若持续失败，请联系管理员。", "Reverse channel error. Confirm the exit node is online and retry.");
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
  if (delta < 60 * 1000) return pick("刚刚", "just now");
  if (delta < 60 * 60 * 1000) return pick(`${Math.floor(delta / 60000)} 分钟前`, `${Math.floor(delta / 60000)}m ago`);
  if (delta < 24 * 60 * 60 * 1000) return pick(`${Math.floor(delta / 3600000)} 小时前`, `${Math.floor(delta / 3600000)}h ago`);
  return pick(`${Math.floor(delta / 86400000)} 天前`, `${Math.floor(delta / 86400000)}d ago`);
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

const STATUS_LABELS = { online: "在线", offline: "离线", failed: "连接失败", pending: "等待连接" };
const STATUS_LABELS_EN = { online: "Online", offline: "Offline", failed: "Failed", pending: "Pending" };

const statusLabel = (agent) => {
  const status = getAgentStatus(agent);
  return isEn() ? (STATUS_LABELS_EN[status] || "Offline") : (STATUS_LABELS[status] || "离线");
};

const listenerID = (listener) => {
  const raw = listener && (listener.id ?? listener.listener_id);
  const id = Number(raw);
  return Number.isInteger(id) && id > 0 ? id : 0;
};

const agentDisplayName = (agent) => {
  if (!agent) return "";
  return agent.name && agent.name !== agent.id ? agent.name : (agent.name || agent.id || "");
};

const agentIdentity = (id) => {
  const normalizedID = String(id || "").trim();
  const agent = agentsCache.find((candidate) => String(candidate && candidate.id || "") === normalizedID);
  const displayName = agentDisplayName(agent) || normalizedID || pick("未知节点", "Unknown Node");
  return { displayName, id: normalizedID, resolved: Boolean(agent && displayName !== normalizedID) };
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
  return isAgentOnline(agent) ? label : pick(`${label}（离线）`, `${label} (Offline)`);
};

const agentPickers = [];
const listenerPickers = [];

const closeAllPickers = (except) => {
  [...agentPickers, ...listenerPickers].forEach((picker) => {
    if (picker !== except && picker.close) picker.close();
  });
};

const closeAllAgentPickers = (except) => closeAllPickers(except);

const mountAgentSearchSelect = (root, hiddenInput, placeholderFn) => {
  const getPlaceholder = () => (typeof placeholderFn === "function" ? placeholderFn() : placeholderFn);
  const picker = {
    root,
    hiddenInput,
    placeholder: getPlaceholder(),
    open: false,
    disabled: false,
    statusFilter: "",
    sortBy: "last_seen",
    search: "",
    selected: "",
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
  const chevron = document.createElement("span");
  chevron.className = "agent-search-select__chevron";
  chevron.innerHTML = '<svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" aria-hidden="true"><polyline points="6 9 12 15 18 9"/></svg>';
  trigger.append(statusDot, label, chevron);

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
  searchInput.placeholder = pick("搜索节点...", "Search nodes...");
  searchInput.setAttribute("aria-label", pick("搜索节点", "Search nodes"));
  searchInput.autocomplete = "off";
  searchShell.append(searchInput);
  searchWrap.append(searchShell);

  const filters = document.createElement("div");
  filters.className = "agent-search-select__filters";
  const filterSpecs = [
    { value: "", zh: "全部", en: "All" },
    { value: "online", zh: "在线", en: "Online" },
    { value: "offline", zh: "离线", en: "Offline" },
  ];
  const filterButtons = filterSpecs.map((opt) => {
    const button = document.createElement("button");
    button.type = "button";
    button.className = "agent-search-select__chip";
    button.textContent = pick(opt.zh, opt.en);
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
  const sortLabel = document.createElement("span");
  sortLabel.textContent = pick("排序:", "Sort:");
  sortBar.append(sortLabel);
  const sortSpecs = [
    { value: "last_seen", zh: "最近活跃", en: "Last Seen" },
    { value: "name", zh: "名称", en: "Name" },
  ];
  const sortButtons = sortSpecs.map((opt) => {
    const button = document.createElement("button");
    button.type = "button";
    button.className = "agent-search-select__chip";
    button.textContent = pick(opt.zh, opt.en);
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

  const selectedAgent = () => agentsCache.find((agent) => agent && agent.id === picker.selected) || null;

  const syncTrigger = () => {
    const currentPh = getPlaceholder();
    picker.placeholder = currentPh;
    searchInput.placeholder = pick("搜索节点...", "Search nodes...");
    searchInput.setAttribute("aria-label", pick("搜索节点", "Search nodes"));
    sortLabel.textContent = pick("排序:", "Sort:");
    filterButtons.forEach((button, index) => { button.textContent = pick(filterSpecs[index].zh, filterSpecs[index].en); });
    sortButtons.forEach((button, index) => { button.textContent = pick(sortSpecs[index].zh, sortSpecs[index].en); });
    hiddenInput.value = picker.selected;
    const agent = selectedAgent();
    statusDot.setAttribute("aria-hidden", "true");
    if (agent) {
      label.textContent = `${agentDisplayName(agent)} · ${statusLabel(agent)}`;
      label.dataset.empty = "false";
      statusDot.hidden = false;
      statusDot.className = `agent-search-select__status agent-search-select__status--${getAgentStatus(agent)}`;
      trigger.title = agentLabel(agent);
      trigger.setAttribute("aria-label", `${currentPh}${pick("：", ": ")}${agentLabel(agent)}`);
    } else if (picker.selected) {
      label.textContent = picker.selected;
      label.dataset.empty = "false";
      statusDot.hidden = true;
      trigger.title = picker.selected;
      trigger.setAttribute("aria-label", `${currentPh}${pick("：", ": ")}${picker.selected}`);
    } else {
      label.textContent = currentPh;
      label.dataset.empty = "true";
      statusDot.hidden = true;
      trigger.title = currentPh;
      trigger.removeAttribute("aria-label");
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
        return String(agentDisplayName(left)).localeCompare(String(agentDisplayName(right)), isEn() ? "en" : "zh");
      }
      return parseAgentTime(right.last_seen_at) - parseAgentTime(left.last_seen_at);
    });
    return result;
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
    if (!items.length) {
      const empty = document.createElement("div");
      empty.className = "agent-search-select__empty";
      empty.textContent = agentsCache.length ? pick("没有匹配的节点", "No matching nodes") : pick("暂无可用节点", "No nodes available");
      list.append(empty);
      return;
    }
    items.forEach((agent) => {
      const option = document.createElement("button");
      option.type = "button";
      option.className = "agent-search-select__option";
      option.setAttribute("role", "option");
      option.setAttribute("aria-selected", agent.id === picker.selected ? "true" : "false");
      const dot = document.createElement("span");
      dot.className = `agent-search-select__status agent-search-select__status--${getAgentStatus(agent)}`;
      dot.setAttribute("aria-hidden", "true");
      const name = document.createElement("span");
      name.className = "agent-search-select__option-name";
      name.textContent = agentDisplayName(agent);
      const meta = document.createElement("span");
      meta.className = "agent-search-select__option-meta";
      const lastSeen = timeAgo(agent.last_seen_at);
      meta.textContent = [statusLabel(agent), lastSeen].filter(Boolean).join(" · ");
      option.setAttribute(
        "aria-label",
        [agentDisplayName(agent), statusLabel(agent), lastSeen ? pick(`最近活跃 ${lastSeen}`, `Last seen ${lastSeen}`) : ""]
          .filter(Boolean)
          .join(pick("，", ", ")),
      );
      option.append(dot, name, meta);
      option.addEventListener("click", () => {
        picker.setValue(agent.id);
        picker.close();
      });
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
    if (picker.open) renderList();
  };

  trigger.addEventListener("click", () => {
    if (picker.disabled) return;
    if (picker.open) {
      picker.close();
      return;
    }
    closeAllPickers(picker);
    picker.open = true;
    dropdown.hidden = false;
    trigger.setAttribute("aria-expanded", "true");
    renderList();
    searchInput.focus();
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

const entryPicker = mountAgentSearchSelect(entryPickerRoot, entryInput, () => pick("选择入口节点", "Select entry node"));
const exitPicker = mountAgentSearchSelect(exitPickerRoot, exitInput, () => pick("选择出口节点", "Select exit node"));
if (entryPicker.root) agentPickers.push(entryPicker);
if (exitPicker.root) agentPickers.push(exitPicker);

const fillAgentPickers = (entryID, exitID) => {
  entryPicker.refresh(entryID || "");
  exitPicker.refresh(exitID || "");
};
const listenerLabel = (listener, id) => {
  const name = String((listener && listener.name) || "").trim();
  const agent = String((listener && (listener.agent_name || listener.agent_id || listener.agent)) || "").trim();
  const disabled = listener && listener.enabled === false ? pick("（停用）", " (Disabled)") : "";
  let label = pick(`监听器 ${id}`, `Listener ${id}`);
  if (name && agent && name !== String(id) && agent !== name) label = `${name} · ${agent} · ${id}`;
  else if (name && name !== String(id)) label = `${name} · ${id}`;
  else if (agent && agent !== String(id)) label = `${agent} · ${id}`;
  return label + disabled;
};

const listenerIdentity = (id) => {
  const normalizedID = Number(id);
  const listener = listenersCache.find((candidate) => listenerID(candidate) === normalizedID);
  const name = String((listener && listener.name) || "").trim();
  const agent = String((listener && (listener.agent_name || listener.agent_id || listener.agent)) || "").trim();
  const displayName = name && name !== String(normalizedID)
    ? name
    : (agent && agent !== String(normalizedID) ? agent : pick(`监听器 ${normalizedID}`, `Listener ${normalizedID}`));
  const owner = name && agent && agent !== name ? agent : "";
  return { displayName, id: normalizedID, owner };
};

const isListenerEnabled = (listener) => !listener || listener.enabled !== false;

const listenerSearchText = (listener) => [
  listener && listener.name,
  listener && listener.agent_name,
  listener && listener.agent_id,
  listener && listener.agent,
  listenerID(listener),
  listener && listener.public_addr,
  listener && listener.listen_port,
].filter(Boolean).join(" ").toLowerCase();

const uniqueListeners = () => {
  const seen = new Set();
  const result = [];
  listenersCache.forEach((listener) => {
    const id = listenerID(listener);
    if (!id || seen.has(id)) return;
    seen.add(id);
    result.push(listener);
  });
  return result;
};

const mountListenerSearchSelect = (root, hiddenInput, placeholderFn) => {
  const getPlaceholder = () => (typeof placeholderFn === "function" ? placeholderFn() : placeholderFn);
  const picker = {
    root,
    hiddenInput,
    placeholder: getPlaceholder(),
    open: false,
    disabled: false,
    enabledFilter: "",
    sortBy: "name",
    search: "",
    selected: 0,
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
  const chevron = document.createElement("span");
  chevron.className = "agent-search-select__chevron";
  chevron.innerHTML = '<svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" aria-hidden="true"><polyline points="6 9 12 15 18 9"/></svg>';
  trigger.append(statusDot, label, chevron);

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
  searchInput.placeholder = pick("搜索中继...", "Search relays...");
  searchInput.setAttribute("aria-label", pick("搜索中继", "Search relays"));
  searchInput.autocomplete = "off";
  searchShell.append(searchInput);
  searchWrap.append(searchShell);

  const filters = document.createElement("div");
  filters.className = "agent-search-select__filters";
  const filterSpecs = [
    { value: "", zh: "全部", en: "All" },
    { value: "enabled", zh: "启用", en: "Enabled" },
    { value: "disabled", zh: "停用", en: "Disabled" },
  ];
  const filterButtons = filterSpecs.map((opt) => {
    const button = document.createElement("button");
    button.type = "button";
    button.className = "agent-search-select__chip";
    button.textContent = pick(opt.zh, opt.en);
    button.dataset.enabled = opt.value;
    button.addEventListener("click", () => {
      picker.enabledFilter = opt.value;
      renderList();
    });
    filters.append(button);
    return button;
  });

  const list = document.createElement("div");
  list.className = "agent-search-select__list";

  const sortBar = document.createElement("div");
  sortBar.className = "agent-search-select__sort";
  const sortLabel = document.createElement("span");
  sortLabel.textContent = pick("排序:", "Sort:");
  sortBar.append(sortLabel);
  const sortSpecs = [
    { value: "name", zh: "名称", en: "Name" },
    { value: "agent", zh: "节点", en: "Node" },
  ];
  const sortButtons = sortSpecs.map((opt) => {
    const button = document.createElement("button");
    button.type = "button";
    button.className = "agent-search-select__chip";
    button.textContent = pick(opt.zh, opt.en);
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

  const selectedListener = () => uniqueListeners().find((listener) => listenerID(listener) === picker.selected) || null;

  const syncTrigger = () => {
    const currentPh = getPlaceholder();
    picker.placeholder = currentPh;
    searchInput.placeholder = pick("搜索中继...", "Search relays...");
    searchInput.setAttribute("aria-label", pick("搜索中继", "Search relays"));
    sortLabel.textContent = pick("排序:", "Sort:");
    filterButtons.forEach((button, index) => { button.textContent = pick(filterSpecs[index].zh, filterSpecs[index].en); });
    sortButtons.forEach((button, index) => { button.textContent = pick(sortSpecs[index].zh, sortSpecs[index].en); });
    hiddenInput.value = picker.selected > 0 ? String(picker.selected) : "";
    const listener = selectedListener();
    statusDot.setAttribute("aria-hidden", "true");
    if (listener) {
      const id = listenerID(listener);
      label.textContent = `${listenerLabel(listener, id)} · ${isListenerEnabled(listener) ? pick("启用", "Enabled") : pick("停用", "Disabled")}`;
      label.dataset.empty = "false";
      statusDot.hidden = false;
      statusDot.className = `agent-search-select__status agent-search-select__status--${isListenerEnabled(listener) ? "online" : "offline"}`;
      trigger.title = label.textContent;
    } else if (picker.selected > 0) {
      label.textContent = pick(`监听器 ${picker.selected}`, `Listener ${picker.selected}`);
      label.dataset.empty = "false";
      statusDot.hidden = true;
      trigger.title = label.textContent;
    } else {
      label.textContent = uniqueListeners().length ? currentPh : pick("暂无中继监听器", "No relay listeners available");
      label.dataset.empty = "true";
      statusDot.hidden = true;
      trigger.title = label.textContent;
    }
  };

  const filteredListeners = () => {
    const query = picker.search.trim().toLowerCase();
    let result = uniqueListeners();
    if (picker.enabledFilter === "enabled") result = result.filter((listener) => isListenerEnabled(listener));
    if (picker.enabledFilter === "disabled") result = result.filter((listener) => !isListenerEnabled(listener));
    if (query) result = result.filter((listener) => listenerSearchText(listener).includes(query));
    result.sort((left, right) => {
      if (picker.sortBy === "agent") {
        const leftAgent = String(left.agent_name || left.agent_id || left.agent || "");
        const rightAgent = String(right.agent_name || right.agent_id || right.agent || "");
        return leftAgent.localeCompare(rightAgent, isEn() ? "en" : "zh") || listenerID(left) - listenerID(right);
      }
      return listenerLabel(left, listenerID(left)).localeCompare(listenerLabel(right, listenerID(right)), isEn() ? "en" : "zh");
    });
    return result;
  };

  const renderList = () => {
    filterButtons.forEach((button) => {
      button.setAttribute("aria-pressed", button.dataset.enabled === picker.enabledFilter ? "true" : "false");
    });
    sortButtons.forEach((button) => {
      button.setAttribute("aria-pressed", button.dataset.sort === picker.sortBy ? "true" : "false");
    });
    const items = filteredListeners();
    list.replaceChildren();
    if (!items.length) {
      const empty = document.createElement("div");
      empty.className = "agent-search-select__empty";
      empty.textContent = uniqueListeners().length ? pick("没有匹配的中继", "No matching relays") : pick("暂无中继监听器", "No relay listeners available");
      list.append(empty);
      return;
    }
    items.forEach((listener) => {
      const id = listenerID(listener);
      const option = document.createElement("button");
      option.type = "button";
      option.className = "agent-search-select__option";
      option.setAttribute("role", "option");
      option.setAttribute("aria-selected", id === picker.selected ? "true" : "false");
      const dot = document.createElement("span");
      dot.className = `agent-search-select__status agent-search-select__status--${isListenerEnabled(listener) ? "online" : "offline"}`;
      dot.setAttribute("aria-hidden", "true");
      const copy = document.createElement("span");
      copy.className = "agent-search-select__option-copy";
      const name = document.createElement("span");
      name.className = "agent-search-select__option-name";
      name.textContent = String(listener.name || "").trim() && String(listener.name) !== String(id)
        ? listener.name
        : pick(`监听器 ${id}`, `Listener ${id}`);
      const meta = document.createElement("span");
      meta.className = "agent-search-select__option-meta";
      const agent = String(listener.agent_name || listener.agent_id || listener.agent || "").trim();
      meta.textContent = [
        agent ? pick(`节点 ${agent}`, `Node ${agent}`) : "",
        pick(`监听器 ID ${id}`, `Listener ID ${id}`),
        isListenerEnabled(listener) ? pick("启用", "Enabled") : pick("停用", "Disabled"),
      ].filter(Boolean).join(" · ");
      copy.append(name, meta);
      option.append(dot, copy);
      option.addEventListener("click", () => {
        picker.setValue(id);
        picker.close();
      });
      list.append(option);
    });
  };

  picker.close = () => {
    picker.open = false;
    picker.search = "";
    picker.enabledFilter = "";
    picker.sortBy = "name";
    searchInput.value = "";
    dropdown.hidden = true;
    trigger.setAttribute("aria-expanded", "false");
  };

  picker.setValue = (value) => {
    const id = Number(value);
    picker.selected = Number.isInteger(id) && id > 0 ? id : 0;
    syncTrigger();
  };

  picker.setDisabled = (next) => {
    picker.disabled = Boolean(next);
    trigger.disabled = picker.disabled;
    searchInput.disabled = picker.disabled;
  };

  picker.refresh = (selected) => {
    if (selected !== undefined) picker.setValue(selected);
    else syncTrigger();
    if (picker.open) renderList();
  };

  trigger.addEventListener("click", () => {
    if (picker.disabled) return;
    if (picker.open) {
      picker.close();
      return;
    }
    closeAllPickers(picker);
    picker.open = true;
    dropdown.hidden = false;
    trigger.setAttribute("aria-expanded", "true");
    renderList();
    searchInput.focus();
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

const hopSideHint = (index, total) => {
  if (total === 1) return pick("（入口之后、出口之前）", " (after entry, before exit)");
  if (index === 0) return pick("（入口之后）", " (after entry)");
  if (index === total - 1) return pick("（出口之前）", " (before exit)");
  return "";
};

const relabelRelayHops = () => {
  if (!relayHops) return;
  const rows = Array.from(relayHops.querySelectorAll(".relay-hop"));
  rows.forEach((row, index) => {
    let badge = row.querySelector(".relay-hop-index");
    if (!badge) {
      badge = document.createElement("span");
      badge.className = "relay-hop-index";
      row.insertBefore(badge, row.firstChild);
    }
    const n = index + 1;
    badge.textContent = pick(`第 ${n} 跳${hopSideHint(index, rows.length)}`, `Hop ${n}${hopSideHint(index, rows.length)}`);
    const trigger = row.querySelector(".agent-search-select__trigger");
    if (trigger) trigger.setAttribute("aria-label", pick(`中继第 ${n} 跳`, `Relay hop ${n}`));
    const remove = row.querySelector(".map-relay-remove");
    if (remove) remove.textContent = pick("移除", "Remove");
  });
};

const formSnapshot = () => {
  if (!formNode) return "";
  const valueOf = (node) => (node ? String(node.value || "") : "");
  return JSON.stringify({
    name: valueOf(fieldNodes.name),
    protocol: valueOf(fieldNodes.protocol),
    listen_host: valueOf(fieldNodes.listenHost),
    listen_port: valueOf(fieldNodes.listenPort),
    backend_host: valueOf(fieldNodes.backendHost),
    backend_port: valueOf(fieldNodes.backendPort),
    entry: valueOf(entryInput),
    exit: valueOf(exitInput),
    relays: relayHops
      ? Array.from(relayHops.querySelectorAll("input[data-relay-hop]")).map((input) => input.value)
      : [],
  });
};

const markFormClean = () => {
  formBaseline = formSnapshot();
};

const isFormDirty = () => Boolean(
  mappingDialog && mappingDialog.open && formBaseline !== null && formSnapshot() !== formBaseline,
);

const showCatalogLoading = (loading) => {
  if (catalogLoadingNode) catalogLoadingNode.hidden = !loading;
};

const syncFormControls = () => {
  const ready = catalogReady && canWrite;
  entryPicker.setDisabled(busy || !ready);
  exitPicker.setDisabled(busy || !ready);
  listenerPickers.forEach((picker) => picker.setDisabled(busy || !ready));
  if (formSubmit) formSubmit.disabled = busy || !ready;
  if (wizardNext) wizardNext.disabled = busy || !ready;
  if (wizardBack) wizardBack.disabled = busy;
  if (relayAdd) {
    const hopCount = relayHops ? relayHops.children.length : 0;
    relayAdd.disabled = busy || !ready || listenersCache.length === 0 || hopCount >= maxRelayHops;
  }
};

const setBusy = (next, options = {}) => {
  const active = Boolean(next);
  busy = active;
  if (active) closeAllPickers();
  [workspaceNode, mappingDialog, confirmDialog].forEach((root) => {
    if (!root) return;
    if (active) root.setAttribute("aria-busy", "true");
    else root.removeAttribute("aria-busy");
    root.querySelectorAll("button, input, select").forEach((node) => {
      node.disabled = active;
    });
  });
  if (active && options.button) {
    busyButton = options.button;
    busyButtonText = busyButton.textContent;
    busyButtonAria = busyButton.getAttribute("aria-busy");
    busyButton.setAttribute("aria-busy", "true");
    if (options.label) busyButton.textContent = options.label;
  }
  entryPicker.setDisabled(active);
  exitPicker.setDisabled(active);
  listenerPickers.forEach((picker) => picker.setDisabled(active));
  if (active) return;
  if (busyButton) {
    if (busyButtonAria === null) busyButton.removeAttribute("aria-busy");
    else busyButton.setAttribute("aria-busy", busyButtonAria);
    if (busyButtonText) busyButton.textContent = busyButtonText;
    busyButton = null;
    busyButtonText = "";
    busyButtonAria = null;
  }
  if (!canWrite) setWriteAllowed(false);
  syncFormControls();
  if (pendingFormFocus) {
    const target = pendingFormFocus;
    pendingFormFocus = null;
    if (target && target.focus) target.focus();
  }
};

const addRelayHop = (selected) => {
  if (!relayHops || relayHops.children.length >= maxRelayHops) return;
  const row = document.createElement("div");
  row.className = "relay-hop";
  const hidden = document.createElement("input");
  hidden.type = "hidden";
  hidden.dataset.relayHop = "true";
  hidden.value = "";
  const pickerRoot = document.createElement("div");
  pickerRoot.className = "agent-search-select";
  pickerRoot.dataset.listenerPicker = "true";
  const remove = document.createElement("button");
  remove.type = "button";
  remove.className = "ui-btn ui-btn--ghost ui-btn--sm map-relay-remove";
  remove.textContent = pick("移除", "Remove");
  row.append(hidden, pickerRoot, remove);
  relayHops.append(row);
  const picker = mountListenerSearchSelect(pickerRoot, hidden, () => pick("选择中继监听器", "Select relay listener"));
  listenerPickers.push(picker);
  picker.refresh(selected || "");
  picker.setDisabled(busy || !catalogReady);
  remove.addEventListener("click", () => {
    if (busy) return;
    const index = listenerPickers.indexOf(picker);
    if (index >= 0) listenerPickers.splice(index, 1);
    picker.close();
    row.remove();
    relabelRelayHops();
    syncFormControls();
  });
  relabelRelayHops();
  syncFormControls();
};

const renderRelayHops = (hops) => {
  if (!relayHops) return;
  listenerPickers.slice().forEach((picker) => picker.close());
  listenerPickers.splice(0, listenerPickers.length);
  const values = Array.isArray(hops)
    ? hops.filter((hop) => Number.isInteger(hop) && hop > 0)
    : [];
  relayHops.replaceChildren();
  values.forEach((hop) => addRelayHop(hop));
  relabelRelayHops();
  syncFormControls();
};

const relaySelection = () => {
  if (!relayHops) return { hops: [], error: "" };
  const hops = [];
  for (const input of relayHops.querySelectorAll("input[data-relay-hop]")) {
    const hop = Number(input.value);
    if (!Number.isInteger(hop) || hop <= 0) {
      return { hops: [], error: pick("请为每一跳选择中继监听器，或移除空跳。", "Select a relay listener for every hop or remove empty hops.") };
    }
    hops.push(hop);
  }
  return { hops, error: "" };
};

const fetchCatalogs = async () => {
  const [agentsPayload, listenersPayload] = await Promise.all([
    panelJSON("/panel-api/agents"),
    panelJSON("/panel-api/relay-listeners"),
  ]);
  if (!Array.isArray(agentsPayload.agents)) {
    throw new Error(pick("节点目录缺少 agents 集合。", "Node catalog is missing the agents array."));
  }
  if (!Array.isArray(listenersPayload.listeners)) {
    throw new Error(pick("中继目录缺少 listeners 集合。", "Relay catalog is missing the listeners array."));
  }
  const nextAgents = agentsPayload.agents.filter((agent) => agent && agent.is_local !== true && agent.mode !== "local");
  const nextListeners = listenersPayload.listeners.filter((listener) => listenerID(listener) > 0);
  agentsCache = nextAgents;
  listenersCache = nextListeners;
  catalogsLoadedAt = Date.now();
};

const catalogsFresh = () => Date.now() - catalogsLoadedAt < catalogMaxAge;

const loadCatalogs = () => {
  if (!catalogRequest) {
    catalogRequest = fetchCatalogs().finally(() => { catalogRequest = null; });
  }
  return catalogRequest;
};

const portNumber = (node) => {
  const raw = String((node && node.value) || "").trim();
  if (!raw) return 0;
  const value = Number(raw);
  return Number.isInteger(value) && value >= 1 && value <= 65535 ? value : 0;
};

const checkStep = (step) => {
  if (step === 1) {
    if (!entryInput || !entryInput.value) {
      const msg = pick("请选择入口节点。", "Please select an entry node.");
      markFieldError(entryInput, msg);
      return msg;
    }
    if (!portNumber(fieldNodes.listenPort)) {
      const msg = pick("监听端口需为 1–65535 的整数。", "Listen port must be an integer between 1 and 65535.");
      markFieldError(fieldNodes.listenPort, msg);
      return msg;
    }
    return "";
  }
  if (step === 2) {
    if (!exitInput || !exitInput.value) {
      const msg = pick("请选择出口节点。", "Please select an exit node.");
      markFieldError(exitInput, msg);
      return msg;
    }
    if (entryInput && entryInput.value === exitInput.value) {
      const msg = pick("入口与出口节点不能相同。", "Entry and exit nodes must be different.");
      markFieldError(exitInput, msg);
      return msg;
    }
    return relaySelection().error;
  }
  if (step === 3) {
    if (!String((fieldNodes.backendHost && fieldNodes.backendHost.value) || "").trim()) {
      const msg = pick("请填写内网服务地址。", "Please enter the backend host.");
      markFieldError(fieldNodes.backendHost, msg);
      return msg;
    }
    if (!portNumber(fieldNodes.backendPort)) {
      const msg = pick("内网服务端口需为 1–65535 的整数。", "Backend port must be an integer between 1 and 65535.");
      markFieldError(fieldNodes.backendPort, msg);
      return msg;
    }
    return "";
  }
  return "";
};

const checkAllSteps = () => {
  for (let step = 1; step <= totalSteps; step += 1) {
    const error = checkStep(step);
    if (error) {
      applyStep(step, { clear: false });
      showWizardError(error);
      return false;
    }
  }
  return true;
};

const applyStep = (step, options = {}) => {
  wizardStep = Math.min(totalSteps, Math.max(1, Number(step) || 1));
  wizardSections.forEach((section) => {
    section.hidden = Number(section.dataset.wizardStep) !== wizardStep;
  });
  wizardStepNodes.forEach((node) => {
    const index = Number(node.dataset.step);
    node.setAttribute("aria-current", index === wizardStep ? "step" : "false");
    node.dataset.state = index < wizardStep ? "done" : index === wizardStep ? "current" : "upcoming";
  });
  if (wizardBack) wizardBack.hidden = wizardStep === 1;
  if (wizardNext) wizardNext.hidden = wizardStep === totalSteps;
  if (formSubmit) {
    formSubmit.hidden = wizardStep !== totalSteps;
    formSubmit.textContent = editingID ? pick("保存", "Save") : pick("创建", "Create");
  }
  if (options.clear !== false) {
    showWizardError("");
    clearFieldErrors();
  }
  syncFormControls();
};

const resetWizard = () => {
  openFormRequest = null;
  editingID = "";
  if (formNode) formNode.reset();
  closeAllAgentPickers();
  fillAgentPickers("", "");
  if (relayHops) relayHops.replaceChildren();
  listenerPickers.slice().forEach((picker) => picker.close());
  listenerPickers.splice(0, listenerPickers.length);
  showCatalogError("");
  if (mappingIDDisplay) {
    mappingIDDisplay.hidden = true;
    mappingIDDisplay.textContent = "";
  }
  if (formTitle) formTitle.textContent = pick("新建映射", "New Mapping");
  if (formDesc) formDesc.textContent = pick("按公网入口、反向通道、出口内网服务三步填写。", "Complete the 3 steps: Public Entry, Reverse Channel, and Private Service.");
  formBaseline = null;
  showCatalogLoading(false);
  applyStep(1, { clear: true });
  syncFormControls();
};

const openForm = async (mapping, trigger) => {
  if (busy || mappingDialog.open) return;
  if (!canWrite) {
    showStatus(pick("当前账号没有写权限，无法新建或编辑映射。", "Your account has read-only access and cannot create or edit mappings."), true);
    return;
  }
  formTrigger = trigger || document.activeElement || null;
  const request = Symbol();
  openFormRequest = request;
  editingID = mapping ? String(mapping.id || "") : "";
  if (formTitle) formTitle.textContent = editingID ? pick("编辑映射", "Edit Mapping") : pick("新建映射", "New Mapping");
  if (formDesc) {
    formDesc.textContent = editingID
      ? pick("保存后按新配置重建通道。", "The tunnel will be rebuilt with the updated settings after saving.")
      : pick("按公网入口、反向通道、出口内网服务三步填写。", "Complete the 3 steps: Public Entry, Reverse Channel, and Private Service.");
  }
  if (formNode) formNode.reset();
  clearFieldErrors();
  showWizardError("");
  showCatalogError("");
  catalogReady = catalogsFresh();
  fillAgentPickers(mapping?.entry_agent_id, mapping?.exit_agent_id);
  renderRelayHops(mapping?.relay_chain);
  if (mappingIDDisplay) {
    mappingIDDisplay.hidden = !editingID;
    mappingIDDisplay.textContent = editingID ? pick(`映射 ID ${editingID}（创建后不可更改）`, `Mapping ID ${editingID} (immutable after creation)`) : "";
  }
  if (editingID) {
    if (fieldNodes.name) fieldNodes.name.value = mapping.name || "";
    if (fieldNodes.protocol) fieldNodes.protocol.value = mapping.protocol || "tcp";
    if (fieldNodes.listenHost) fieldNodes.listenHost.value = mapping.listen_host || "0.0.0.0";
    if (fieldNodes.listenPort) fieldNodes.listenPort.value = mapping.listen_port || "";
    if (fieldNodes.backendHost) fieldNodes.backendHost.value = mapping.backend_host || "";
    if (fieldNodes.backendPort) fieldNodes.backendPort.value = mapping.backend_port || "";
  }
  applyStep(1, { clear: true });
  markFormClean();
  showCatalogLoading(!catalogReady);
  if (mappingDialog && !mappingDialog.open) mappingDialog.showModal();
  fieldNodes.name?.focus();
  try {
    if (!catalogReady) {
      await loadCatalogs();
      if (openFormRequest !== request || !mappingDialog.open) return;
      catalogReady = true;
      entryPicker.refresh();
      exitPicker.refresh();
      listenerPickers.forEach((picker) => picker.refresh());
    }
    if (!editingID && agentsCache.length === 0) {
      showCatalogError(pick("暂无可用节点，无法创建映射。", "No nodes available; cannot create a mapping."));
    }
  } catch (error) {
    if (openFormRequest !== request || !mappingDialog.open) return;
    if (error && error.denied) setWriteAllowed(false);
    catalogReady = false;
    showCatalogError(`${errorCopy(error)} ${pick("关闭后重新打开可重试。", "Close and reopen the dialog to retry.")}`);
  } finally {
    if (openFormRequest === request) {
      showCatalogLoading(false);
      syncFormControls();
    }
  }
};

const formFocusTarget = () => {
  const target = formTrigger;
  formTrigger = null;
  if (target && target.isConnected && !target.hidden && target.offsetParent !== null) return target;
  if (createToggle && !createToggle.hidden) return createToggle;
  return null;
};

const closeForm = () => {
  if (mappingDialog && mappingDialog.open) mappingDialog.close();
  resetWizard();
  formBaseline = null;
  const target = formFocusTarget();
  if (busy) pendingFormFocus = target;
  else if (target) target.focus();
};

const requestFormClose = async () => {
  if (!mappingDialog || !mappingDialog.open) return;
  if (busy) return;
  if (isFormDirty()) {
    const discard = await askConfirm({
      title: pick("改动尚未保存", "Unsaved changes"),
      desc: pick("表单里还有未保存的入口、通道或出口内容。丢弃后这些输入会被清空，映射不会改变。", "You have unsaved changes in this form. Discarding will clear them without changing the mapping."),
      label: pick("丢弃修改", "Discard changes"),
    });
    if (!discard) return;
  }
  closeForm();
};

const goNext = () => {
  if (busy || wizardStep >= totalSteps) return;
  clearFieldErrors();
  showWizardError("");
  const error = checkStep(wizardStep);
  if (error) {
    showWizardError(error);
    return;
  }
  applyStep(wizardStep + 1, { clear: true });
};

const goBack = () => {
  if (busy || wizardStep <= 1) return;
  applyStep(wizardStep - 1, { clear: true });
};

const formMapping = () => {
  const data = new FormData(formNode);
  const relay = relaySelection();
  return {
    name: String(data.get("name") || "").trim(),
    entry_agent_id: String(data.get("entry_agent_id") || "").trim(),
    exit_agent_id: String(data.get("exit_agent_id") || "").trim(),
    protocol: String(data.get("protocol") || "tcp").trim(),
    listen_host: String(data.get("listen_host") || "").trim() || "0.0.0.0",
    listen_port: Number(data.get("listen_port") || 0),
    backend_host: String(data.get("backend_host") || "").trim(),
    backend_port: Number(data.get("backend_port") || 0),
    relay_chain: relay.hops,
  };
};
const mappingTitle = (mapping) => mapping.name || mapping.id;

const badge = (text, tone) => {
  const node = document.createElement("span");
  node.className = `ui-badge${tone ? ` ui-badge--${tone}` : " ui-badge--plain"}`;
  node.textContent = text;
  return node;
};

const channelBadge = (mapping) => {
  if (mapping.channel_state === "online") return badge(pick("通道在线", "Channel Online"), "success");
  if (mapping.channel_state === "offline") return badge(pick("通道离线", "Channel Offline"), "danger");
  return badge(pick("通道未知", "Channel Unknown"), "warning");
};

const actionButton = (text, toneClass, handler) => {
  const button = document.createElement("button");
  button.type = "button";
  button.className = `ui-btn ui-btn--sm ${toneClass}`;
  button.textContent = text;
  button.dataset.writeAction = "true";
  button.addEventListener("click", handler);
  return button;
};

const routeConnector = () => {
  const node = document.createElement("span");
  node.className = "map-route-connector";
  node.setAttribute("aria-hidden", "true");
  node.textContent = "→";
  return node;
};

const routeStage = (eyebrow, titleText, metaText) => {
  const stage = document.createElement("div");
  stage.className = "map-route-stage";
  const label = document.createElement("span");
  label.className = "map-route-label";
  label.textContent = eyebrow;
  const title = document.createElement("strong");
  title.textContent = titleText;
  const meta = document.createElement("small");
  meta.textContent = metaText;
  stage.append(label, title, meta);
  return stage;
};

const relayRoute = (relayChain) => {
  const stage = document.createElement("div");
  stage.className = "map-route-stage map-route-channel";
  const label = document.createElement("span");
  label.className = "map-route-label";
  label.textContent = pick("反向通道", "Reverse Channel");
  const title = document.createElement("strong");
  const hops = Array.isArray(relayChain) ? relayChain : [];
  title.textContent = hops.length
    ? pick(`经 ${hops.length} 个中继`, `Via ${hops.length} relay${hops.length === 1 ? "" : "s"}`)
    : pick("出口直连入口", "Direct exit-to-entry");
  const meta = document.createElement("small");
  meta.textContent = hops.length
    ? pick("转发：入口 → 下列各跳 → 出口；出口主动建链", "Path: Entry → listed hops → Exit; exit dials tunnel")
    : pick("出口主动连入口，中间不经中继", "Exit dials entry directly without relays");
  stage.append(label, title, meta);
  if (hops.length) {
    const list = document.createElement("ol");
    list.className = "map-route-relays";
    list.setAttribute("aria-label", pick("中继转发顺序，入口之后到出口之前", "Relay forwarding order from entry to exit"));
    hops.forEach((hop, index) => {
      const identity = listenerIdentity(hop);
      const item = document.createElement("li");
      const name = document.createElement("span");
      name.textContent = pick(`第 ${index + 1} 跳 · ${identity.displayName}`, `Hop ${index + 1} · ${identity.displayName}`);
      const detail = document.createElement("small");
      const side = hopSideHint(index, hops.length);
      detail.textContent = identity.owner
        ? pick(`${identity.owner} · 监听器 ID ${identity.id}${side}`, `${identity.owner} · Listener ID ${identity.id}${side}`)
        : pick(`监听器 ID ${identity.id}${side}`, `Listener ID ${identity.id}${side}`);
      item.append(name, detail);
      list.append(item);
    });
    stage.append(list);
  }
  return stage;
};

const renderMapping = (mapping) => {
  const card = document.createElement("article");
  card.className = "ui-card map-card";
  card.dataset.id = mapping.id;
  if (!mapping.enabled) card.classList.add("map-card--disabled");

  const head = document.createElement("div");
  head.className = "map-card-head";
  const identity = document.createElement("div");
  identity.className = "map-card__identity";
  const title = document.createElement("h3");
  title.className = "map-card__title";
  title.textContent = mappingTitle(mapping);
  const badges = document.createElement("div");
  badges.className = "map-badges";
  badges.append(channelBadge(mapping));
  badges.append(badge(mapping.enabled ? pick("已启用", "Enabled") : pick("已停用", "Disabled"), mapping.enabled ? "success" : ""));
  const protocol = badge(String(mapping.protocol || "").toUpperCase());
  protocol.classList.add("map-protocol");
  badges.append(protocol);
  identity.append(title, badges);
  if (mapping.last_error) {
    const error = document.createElement("p");
    error.className = "map-error";
    error.textContent = channelErrorCopy(mapping.last_error);
    error.title = mapping.last_error;
    error.dataset.technical = mapping.last_error;
    identity.append(error);
  }

  const actions = document.createElement("div");
  actions.className = "map-actions";
  const editButton = actionButton(pick("编辑", "Edit"), "ui-btn--ghost", () => openForm(mapping, editButton));
  const toggleButton = actionButton(
    mapping.enabled ? pick("停用", "Disable") : pick("启用", "Enable"),
    mapping.enabled ? "ui-btn--danger-soft" : "ui-btn--ghost",
    async () => {
      if (busy || !canWrite) return;
      const disabling = mapping.enabled;
      if (disabling) {
        const confirmed = await askConfirm({
          title: pick("停用映射", "Disable Mapping"),
          desc: pick(
            `将停用“${mappingTitle(mapping)}”：入口 L4 规则立即停止转发，反向通道会被拆除；可随时用“启用”恢复。`,
            `Disable "${mappingTitle(mapping)}"? Entry L4 forwarding stops immediately and the reverse tunnel will be torn down; you can re-enable it anytime.`
          ),
          label: pick("确认停用", "Confirm Disable"),
        });
        if (!confirmed) {
          showStatus(pick("已取消，映射保持启用。", "Cancelled. Mapping remains enabled."), false);
          return;
        }
      }
      setBusy(true, { button: toggleButton, label: disabling ? pick("停用中…", "Disabling...") : pick("启用中…", "Enabling...") });
      try {
        await postAction(mapping, disabling ? "disable" : "enable");
        showStatus(disabling
          ? pick("已停用映射，规则停止转发并拆除通道。", "Mapping disabled; forwarding stopped and tunnel torn down.")
          : pick("已启用映射，通道重建完成。", "Mapping enabled; tunnel rebuilt."), false);
      } catch (error) {
        handleWriteError(error);
      } finally {
        setBusy(false);
      }
    },
  );
  const deleteButton = actionButton(pick("删除", "Delete"), "ui-btn--danger-soft", async () => {
    if (busy || !canWrite) return;
    const confirmed = await askConfirm({
      title: pick("删除映射", "Delete Mapping"),
      desc: pick(
        `将删除“${mappingTitle(mapping)}”。入口 L4 规则与反向通道会一并释放，删除后无法恢复。`,
        `Delete "${mappingTitle(mapping)}"? Its entry L4 rule and reverse tunnel will be removed permanently.`
      ),
      label: pick("确认删除", "Confirm Delete"),
    });
    if (!confirmed) {
      showStatus(pick("已取消，映射未更改。", "Cancelled. Mapping unchanged."), false);
      return;
    }
    setBusy(true, { button: deleteButton, label: pick("删除中…", "Deleting...") });
    try {
      await postAction(mapping, "delete", { confirm: mapping.id });
      showStatus(pick("已删除映射。", "Mapping deleted."), false);
    } catch (error) {
      handleWriteError(error);
    } finally {
      setBusy(false);
    }
  });
  if (!canWrite) {
    [editButton, toggleButton, deleteButton].forEach((button) => {
      button.disabled = true;
      button.title = pick("当前账号没有写权限", "Read-only access");
    });
  }
  actions.append(editButton, toggleButton, deleteButton);
  head.append(identity, actions);
  card.append(head);

  const entry = agentIdentity(mapping.entry_agent_id);
  const exit = agentIdentity(mapping.exit_agent_id);
  const routeHeading = document.createElement("p");
  routeHeading.className = "map-route-heading";
  routeHeading.textContent = pick("流量路径", "Traffic Path");
  const route = document.createElement("div");
  route.className = "map-route";
  const listenHost = mapping.listen_host || "0.0.0.0";
  const listenAddress = listenHost.includes(":") ? `[${listenHost}]:${mapping.listen_port}` : `${listenHost}:${mapping.listen_port}`;
  const entryMeta = pick(`${String(mapping.protocol || "").toUpperCase()} ${listenAddress} · 客户端连接此处`, `${String(mapping.protocol || "").toUpperCase()} ${listenAddress} · Clients connect here`);
  const backendMeta = pick(`${mapping.backend_host}:${mapping.backend_port} · 由出口节点访问`, `${mapping.backend_host}:${mapping.backend_port} · Dialed by exit node`);
  route.append(
    routeStage(pick("公网入口", "Public Entry"), entry.displayName, entryMeta),
    routeConnector(),
    relayRoute(mapping.relay_chain),
    routeConnector(),
    routeStage(pick("出口与内网服务", "Exit & Private Service"), exit.displayName, backendMeta),
  );
  const technical = document.createElement("details");
  technical.className = "map-technical";
  const technicalSummary = document.createElement("summary");
  technicalSummary.className = "ui-help-text";
  technicalSummary.textContent = pick("技术标识", "Technical IDs");
  const technicalIDs = document.createElement("p");
  technicalIDs.className = "ui-mono";
  technicalIDs.textContent = pick(
    `入口节点 ID ${entry.id} · 出口节点 ID ${exit.id} · 映射 ID ${mapping.id}`,
    `Entry ID ${entry.id} · Exit ID ${exit.id} · Mapping ID ${mapping.id}`
  );
  technical.append(technicalSummary, technicalIDs);
  card.append(routeHeading, route, technical);
  return card;
};

const renderMappings = (mappings) => {
  const list = Array.isArray(mappings) ? mappings : [];
  mappingsCache = list;
  if (listNode) listNode.replaceChildren(...list.map(renderMapping));
  if (emptyNode) emptyNode.hidden = list.length > 0;
  if (countNode) {
    countNode.hidden = list.length === 0;
    countNode.textContent = pick(`${list.length} 条映射`, `${list.length} mapping${list.length === 1 ? "" : "s"}`);
  }
};

const setWriteAllowed = (allowed) => {
  canWrite = Boolean(allowed);
  [createToggle, createEmpty].forEach((node) => {
    if (!node) return;
    node.hidden = !canWrite;
    node.disabled = !canWrite;
    if (canWrite) node.removeAttribute("title");
    else node.title = pick("当前账号没有写权限", "Read-only access");
  });
  if (listNode) {
    listNode.querySelectorAll("[data-write-action]").forEach((node) => {
      node.disabled = !canWrite;
      if (canWrite) node.removeAttribute("title");
      else node.title = pick("当前账号没有写权限", "Read-only access");
    });
  }
};

const applyAccess = (access) => {
  if (!access || typeof access !== "object") return;
  setWriteAllowed(access.can_write !== false);
};

const handleWriteError = (error) => {
  if (error && error.denied) setWriteAllowed(false);
  showStatus(errorCopy(error), true);
};

const postAction = async (mapping, action, body = {}) => {
  const payload = await pluginJSON(`api/mappings/${encodeURIComponent(mapping.id)}/${action}`, {
    method: "POST",
    body: JSON.stringify(body),
  });
  renderMappings(payload.mappings);
  applyAccess(payload.access);
  return payload;
};

const refresh = async (loadNames = false) => {
  const payload = await pluginJSON("api/mappings");
  if (loadNames) {
    try {
      await loadCatalogs();
    } catch (_error) {
      // Mappings remain usable with ID fallbacks when a panel catalog is temporarily unavailable.
    }
  }
  renderMappings(payload.mappings);
  applyAccess(payload.access);
};

const settleConfirm = (value) => {
  if (!pendingConfirm || pendingConfirm.done) return;
  const pending = pendingConfirm;
  pending.done = true;
  pendingConfirm = null;
  if (confirmDialog && confirmDialog.open) confirmDialog.close();
  pending.resolve(Boolean(value));
};

const askConfirm = ({ title, desc, label }) => new Promise((resolve) => {
  if (!confirmDialog || typeof confirmDialog.showModal !== "function") {
    resolve(false);
    return;
  }
  if (pendingConfirm) settleConfirm(false);
  if (confirmTitle) confirmTitle.textContent = title || pick("确认操作", "Confirm Action");
  if (confirmDesc) confirmDesc.textContent = desc || "";
  if (confirmAccept) confirmAccept.textContent = label || pick("确认", "Confirm");
  pendingConfirm = { resolve, done: false };
  confirmDialog.showModal();
});

if (confirmCancel) confirmCancel.addEventListener("click", () => settleConfirm(false));
if (confirmAccept) confirmAccept.addEventListener("click", () => settleConfirm(true));
if (confirmDialog) {
  confirmDialog.addEventListener("cancel", (event) => {
    event.preventDefault();
    settleConfirm(false);
  });
  confirmDialog.addEventListener("close", () => {
    // 关闭事件是异步派发的：若用户已重新打开确认框，旧事件不能结算新请求。
    if (pendingConfirm && !confirmDialog.open) settleConfirm(false);
  });
}

if (mappingDialog) {
  mappingDialog.addEventListener("cancel", (event) => {
    event.preventDefault();
    void requestFormClose();
  });
  // 点击遮罩时先走脏值确认，阻止 kit 直接关闭对话框。
  mappingDialog.addEventListener(
    "click",
    (event) => {
      if (event.target !== mappingDialog) return;
      event.stopImmediatePropagation();
      event.preventDefault();
      void requestFormClose();
    },
    true,
  );
  mappingDialog.addEventListener("close", () => {
    if (!mappingDialog.open) resetWizard();
  });
}

[createToggle, createEmpty].forEach((button) => {
  if (!button) return;
  button.addEventListener("click", () => openForm(null, button));
});

if (formCancel) formCancel.addEventListener("click", () => void requestFormClose());
if (formClose) formClose.addEventListener("click", () => void requestFormClose());
if (wizardNext) wizardNext.addEventListener("click", goNext);
if (wizardBack) wizardBack.addEventListener("click", goBack);

if (relayAdd) {
  relayAdd.addEventListener("click", () => {
    if (busy || !catalogReady) return;
    addRelayHop("");
  });
}

if (formNode) {
  formNode.addEventListener("submit", async (event) => {
    event.preventDefault();
    if (busy || !canWrite) return;
    clearFieldErrors();
    showWizardError("");
    if (!catalogReady) {
      showWizardError(
        (catalogErrorNode && catalogErrorNode.textContent) || pick("节点或中继目录不可用，无法保存映射。", "Node or relay catalog is unavailable; cannot save mapping."),
      );
      return;
    }
    if (!checkAllSteps()) return;
    const mapping = formMapping();
    const updating = Boolean(editingID);
    setBusy(true, { button: formSubmit, label: updating ? pick("保存中…", "Saving...") : pick("创建中…", "Creating...") });
    try {
      if (updating) {
        await postAction({ id: editingID }, "update", mapping);
      } else {
        const payload = await pluginJSON("api/mappings", { method: "POST", body: JSON.stringify(mapping) });
        renderMappings(payload.mappings);
        applyAccess(payload.access);
      }
      formBaseline = null;
      closeForm();
      showStatus(updating ? pick("已保存映射。", "Mapping saved.") : pick("已创建映射。", "Mapping created."), false);
    } catch (error) {
      if (error && error.denied) setWriteAllowed(false);
      showWizardError(errorCopy(error));
      console.error("[reverse-l4] submit failed", error);
    } finally {
      setBusy(false);
    }
  });
}

window.addEventListener("beforeunload", (event) => {
  if (!isFormDirty()) return;
  event.preventDefault();
  event.returnValue = "";
});

(async () => {
  try {
    await refresh(true);
    if (loadingNode) loadingNode.hidden = true;
    if (workspaceNode) workspaceNode.hidden = false;
  } catch (error) {
    if (loadingNode) loadingNode.hidden = true;
    if (workspaceNode) workspaceNode.hidden = true;
    if (error && error.denied) {
      setWriteAllowed(false);
      if (deniedNode) deniedNode.hidden = false;
      const deniedDesc = deniedNode && deniedNode.querySelector(".ui-denied__desc");
      if (deniedDesc) deniedDesc.textContent = `${errorCopy(error)} ${pick("新建和编辑入口已隐藏。", "Create and edit controls are hidden.")}`;
    } else if (unavailableNode) {
      unavailableNode.hidden = false;
      const desc = document.querySelector("#map-unavailable-desc");
      if (desc) desc.textContent = errorCopy(error);
    }
  }
})();

syncAddrNote();
if (i18n && typeof i18n.onChange === "function") {
  i18n.onChange(() => {
    syncAddrNote();
    entryPicker.refresh();
    exitPicker.refresh();
    listenerPickers.forEach((picker) => picker.refresh());
    relabelRelayHops();
    renderMappings(mappingsCache);
    if (formSubmit) formSubmit.textContent = editingID ? pick("保存", "Save") : pick("创建", "Create");
  });
}
