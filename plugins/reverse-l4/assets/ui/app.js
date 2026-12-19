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
    refresh_now: ["立即刷新", "Refresh"],
    auto_poll_on: ["自动刷新：开", "Auto Refresh: On"],
    auto_poll_off: ["自动刷新：关", "Auto Refresh: Off"],
    readonly_badge: ["只读模式", "Read-only"],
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
    retry_load: ["重试加载", "Retry"],
    denied_title: ["无权管理反向穿透映射", "Access denied"],
    denied_desc: ["当前操作人没有读取或改动反向穿透映射的权限。请联系管理员授予对应权限。", "Your account does not have permission to view or modify reverse tunnel mappings."],
    kpi_region_aria: ["映射运行摘要", "Mapping runtime summary"],
    kpi_total_label: ["总映射", "Total Mappings"],
    kpi_online_label: ["在线通道", "Online Channels"],
    kpi_conns_label: ["活跃连接", "Active Connections"],
    kpi_traffic_label: ["累计流量", "Total Traffic"],
    mappings_heading: ["映射", "Mappings"],
    mappings_desc: ["每条映射把入口端口经反向通道接到出口侧的内网服务。", "Each mapping routes a public entry port over a reverse channel to a private service on the exit side."],
    view_switch_aria: ["视图切换", "View switcher"],
    view_card: ["卡片视图", "Cards"],
    view_table: ["表格视图", "Table"],
    engine_status: ["通道状态由宿主反向通道实时投影。", "Channel states are projected live from the host reverse channel."],
    search_ph: ["搜索名称、入口、出口、节点或标签…", "Search name, address, port, node, or tag..."],
    search_aria: ["搜索映射", "Search mappings"],
    filter_protocol_aria: ["按协议筛选", "Filter by protocol"],
    filter_all_proto: ["全部协议", "All Protocols"],
    filter_enabled_aria: ["按启停筛选", "Filter by enabled state"],
    filter_all_enabled: ["全部状态", "All States"],
    filter_enabled: ["仅已启用", "Enabled Only"],
    filter_disabled: ["仅已停用", "Disabled Only"],
    filter_channel_aria: ["按通道状态筛选", "Filter by channel status"],
    filter_all_channel: ["全部通道", "All Channels"],
    filter_online: ["在线", "Online"],
    filter_offline: ["离线", "Offline"],
    filter_unknown: ["未知", "Unknown"],
    filter_sort_aria: ["排序方式", "Sort order"],
    sort_default: ["默认排序", "Default Order"],
    sort_name: ["按名称", "By Name"],
    sort_port: ["按监听端口", "By Listen Port"],
    sort_conns: ["按活跃连接", "By Active Conns"],
    sort_traffic: ["按累计流量", "By Total Traffic"],
    col_name: ["名称 / 特性", "Name / Features"],
    col_entry: ["公网入口", "Public Entry"],
    col_route: ["路由路径", "Route Path"],
    col_backend: ["出口内网服务", "Exit Backend"],
    col_metrics: ["连接 / 流量 / RTT", "Conns / Traffic / RTT"],
    col_status: ["状态", "Status"],
    col_actions: ["操作", "Actions"],
    filter_empty_title: ["没有符合条件的映射", "No matching mappings"],
    filter_empty_desc: ["尝试调整搜索关键词或清除当前筛选条件。", "Adjust your search query or clear the active filters."],
    clear_filters: ["清除筛选", "Clear Filters"],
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
    relay_none_available: ["当前没有可用的中继监听器，出口节点将直连入口节点。", "No relay listeners available; exit node will connect directly to entry."],
    relay_help: ["从上到下就是实际转发顺序：入口 → 第 1 跳 → 第 2 跳 → … → 出口。不添加则出口直连入口。", "Top-to-bottom matches actual forwarding order: Entry → Hop 1 → Hop 2 → ... → Exit. Leave empty for direct connection."],
    step_3_heading: ["出口侧内网服务", "Private Service on Exit Side"],
    step_3_hint: ["由出口节点访问这个地址；127.0.0.1 表示出口节点本机", "Dialed by the exit node; 127.0.0.1 refers to the exit node itself"],
    backend_host: ["内网服务地址", "Backend Host"],
    backend_port: ["内网服务端口", "Backend Port"],
    extra_backends: ["多后端容灾（可选）", "Multi-Backend Failover (Optional)"],
    add_backend: ["添加备用后端", "Add Backup Backend"],
    lb_strategy: ["多后端调度策略", "Load Balancing Strategy"],
    lb_failover: ["故障切换（主备优先）", "Failover (Primary First)"],
    lb_round_robin: ["轮询均衡", "Round Robin"],
    backend_help: ["出口与入口节点不能相同。回程沿同一条链路原路返回。", "Entry and exit nodes must be different. Return traffic follows the same path."],
    advanced_summary: ["高级配置（可选）：PROXY Protocol / IP ACL / SNI / 连接限额 / 备注标签", "Advanced (Optional): PROXY Protocol / IP ACL / SNI / Limits / Tags & Note"],
    adv_pp_title: ["PROXY Protocol", "PROXY Protocol"],
    adv_pp_decode: ["入口解码 PROXY Protocol（识别上游反代真实源 IP）", "Decode PROXY Protocol on entry (extract real client IP)"],
    adv_pp_send: ["向内网桥接发送 PROXY Protocol 头", "Send PROXY Protocol header to bridge/backend"],
    adv_pp_peers: ["可信代理来源 CIDR", "Trusted Proxy CIDRs"],
    adv_pp_peers_ph: ["10.0.0.0/8 192.168.1.1", "10.0.0.0/8 192.168.1.1"],
    adv_acl_title: ["入口来源 IP 访问控制（IP ACL）", "Entry Source IP Access Control (IP ACL)"],
    adv_acl_allow: ["允许 CIDR 白名单", "Allow CIDRs"],
    adv_acl_allow_ph: ["203.0.113.0/24", "203.0.113.0/24"],
    adv_acl_deny: ["拒绝 CIDR 黑名单", "Deny CIDRs"],
    adv_acl_deny_ph: ["198.51.100.5/32", "198.51.100.5/32"],
    adv_acl_hint: ["拒绝规则优先；若配置了允许白名单，仅放行命中白名单的来源 IP。多个条目请用空格或换行分开。", "Deny takes precedence; when Allow is set, only matching client IPs are admitted. Separate entries with spaces or newlines."],
    adv_sni_title: ["TLS SNI 透传与访问日志", "TLS SNI Routing & Access Log"],
    adv_sni_hosts: ["SNI 域名（仅 TCP）", "SNI Hostnames (TCP only)"],
    adv_sni_hosts_ph: ["app.example.com *.svc.example.com", "app.example.com *.svc.example.com"],
    adv_sni_default: ["作为未匹配 SNI 的默认兜底规则（仅 TCP）", "Act as default fallback rule for unmatched SNI (TCP only)"],
    adv_access_log: ["启用入口 L4 访问日志", "Enable entry L4 access log"],
    adv_limits_title: ["连接限额与元数据", "Connection Limits & Metadata"],
    adv_max_conns: ["最大并发连接数", "Max Concurrent Connections"],
    adv_idle_timeout: ["空闲超时（秒）", "Idle Timeout (seconds)"],
    adv_zero_unlimited: ["0 表示不限制", "0 for unlimited"],
    adv_zero_default: ["0 表示默认", "0 for default"],
    adv_tags: ["标签", "Tags"],
    adv_tags_ph: ["prod web", "prod web"],
    adv_note: ["备注", "Note"],
    adv_note_ph: ["用途说明", "Description or purpose"],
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
const retryLoadBtn = document.querySelector("#retry-load");
const deniedNode = document.querySelector("#map-denied");
const workspaceNode = document.querySelector("#map-workspace");
const listNode = document.querySelector("#map-list");
const tableWrapNode = document.querySelector("#map-table-wrap");
const tableBodyNode = document.querySelector("#map-table-body");
const filterEmptyNode = document.querySelector("#map-filter-empty");
const filterResetBtn = document.querySelector("#filter-reset");
const emptyNode = document.querySelector("#map-empty");
const countNode = document.querySelector("#map-count");
const controlsNode = document.querySelector("#map-controls");
const freshnessNode = document.querySelector("#map-freshness");
const createToggle = document.querySelector("#create-toggle");
const createEmpty = document.querySelector("#create-empty");
const refreshBtn = document.querySelector("#refresh-btn");
const pollToggleBtn = document.querySelector("#poll-toggle");
const readonlyBadge = document.querySelector("#readonly-badge");
const viewCardBtn = document.querySelector("#view-card");
const viewTableBtn = document.querySelector("#view-table");

const searchInput = document.querySelector("#map-search");
const filterProtocol = document.querySelector("#filter-protocol");
const filterEnabled = document.querySelector("#filter-enabled");
const filterChannel = document.querySelector("#filter-channel");
const filterSort = document.querySelector("#filter-sort");

const kpiTotal = document.querySelector("#kpi-total");
const kpiTotalSub = document.querySelector("#kpi-total-sub");
const kpiOnline = document.querySelector("#kpi-online");
const kpiOnlineSub = document.querySelector("#kpi-online-sub");
const kpiConns = document.querySelector("#kpi-conns");
const kpiConnsSub = document.querySelector("#kpi-conns-sub");
const kpiTraffic = document.querySelector("#kpi-traffic");
const kpiTrafficSub = document.querySelector("#kpi-traffic-sub");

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
const relayEmptyHint = document.querySelector("#relay-empty-hint");
const relayDupWarning = document.querySelector("#relay-dup-warning");
const extraBackendsNode = document.querySelector("#extra-backends");
const backendAddBtn = document.querySelector("#backend-add");
const lbStrategyField = document.querySelector("#lb-strategy-field");
const advancedConfigDetails = document.querySelector("#advanced-config");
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
  lbStrategy: formNode ? formNode.querySelector('select[name="load_balancing"]') : null,
  ppDecode: formNode ? formNode.querySelector('input[name="pp_decode"]') : null,
  ppSend: formNode ? formNode.querySelector('input[name="pp_send"]') : null,
  ppPeers: formNode ? formNode.querySelector('input[name="pp_trusted_peers"]') : null,
  aclAllow: formNode ? formNode.querySelector('textarea[name="acl_allow"]') : null,
  aclDeny: formNode ? formNode.querySelector('textarea[name="acl_deny"]') : null,
  sniHosts: formNode ? formNode.querySelector('input[name="sni_hosts"]') : null,
  sniDefault: formNode ? formNode.querySelector('input[name="sni_default"]') : null,
  accessLog: formNode ? formNode.querySelector('input[name="access_log_enabled"]') : null,
  maxConns: formNode ? formNode.querySelector('input[name="max_connections"]') : null,
  idleTimeout: formNode ? formNode.querySelector('input[name="idle_timeout_seconds"]') : null,
  tags: formNode ? formNode.querySelector('input[name="tags"]') : null,
  note: formNode ? formNode.querySelector('input[name="note"]') : null,
};

// Preserve any static aria-describedby attributes (e.g. #map-listen-host -> listen-host-hint)
// so clearFieldErrors never strips static form hints.
Object.values(fieldNodes).forEach((node) => {
  if (!node) return;
  const base = node.getAttribute("aria-describedby");
  if (base) node.dataset.baseDescribedby = base;
});

const totalSteps = 3;
const maxRelayHops = 32;
const maxExtraBackends = 15;
const pollIntervalMS = 10_000;

let formBusy = false;
let manualRefreshing = false;
let autoPollEnabled = true;
let pollTimer = null;
let pollInFlight = false;
let lastRefreshedAt = 0;
let viewMode = "card";
let editingID = "";
let cloningSource = false;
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
const busyMappings = new Map();
const probeResults = new Map();

const filterState = {
  query: "",
  protocol: "",
  enabled: "",
  channel: "",
  sort: "default",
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

const restoreBaseDescribedBy = (node) => {
  if (!node) return;
  const base = node.dataset.baseDescribedby || "";
  if (base) node.setAttribute("aria-describedby", base);
  else node.removeAttribute("aria-describedby");
};

const clearSingleFieldError = (node) => {
  if (!node) return;
  if (window.NREUI && window.NREUI.clearFieldError) window.NREUI.clearFieldError(node);
  node.removeAttribute("aria-invalid");
  restoreBaseDescribedBy(node);
};

const clearFieldErrors = () => {
  Object.values(fieldNodes).forEach(clearSingleFieldError);
  [entryInput, exitInput].forEach(clearSingleFieldError);
  if (entryPicker && entryPicker.trigger) clearSingleFieldError(entryPicker.trigger);
  if (exitPicker && exitPicker.trigger) clearSingleFieldError(exitPicker.trigger);
  if (extraBackendsNode) {
    extraBackendsNode.querySelectorAll("input").forEach(clearSingleFieldError);
  }
  if (formNode) {
    formNode.querySelectorAll('[aria-invalid="true"]').forEach((node) => {
      node.removeAttribute("aria-invalid");
      restoreBaseDescribedBy(node);
    });
  }
};

const markFieldError = (node, message) => {
  if (!node) return;
  const base = node.dataset.baseDescribedby || "";
  if (window.NREUI && window.NREUI.fieldError) {
    window.NREUI.fieldError(node, message);
    const errId = node.getAttribute("aria-describedby") || "";
    if (base && errId && !errId.includes(base)) {
      node.setAttribute("aria-describedby", `${base} ${errId}`.trim());
    }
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
  if (/l4\.rule\.acl\.v1/i.test(raw)) {
    return pick(
      "当前入口节点版本暂不支持入口 IP 访问控制或连接限额（需支持 l4.rule.acl.v1）。请升级节点版本或清空相关配置后重试。",
      "The entry node version does not support IP ACL or connection limits (requires l4.rule.acl.v1). Upgrade the node or clear those settings and retry.",
    );
  }
  if (/channel\.reverse\.v2/i.test(raw)) {
    return pick(
      "当前出口节点版本暂不支持多后端容灾或高级通道特性（需支持 channel.reverse.v2）。请升级节点版本或改用单后端后重试。",
      "The exit node version does not support multi-backend failover or v2 channel features (requires channel.reverse.v2). Upgrade the node or use a single backend and retry.",
    );
  }
  if (/does not support|not supported|unsupported/i.test(raw)) {
    return pick(
      "当前节点版本暂不支持该特性。请升级对应节点版本，或调整高级配置后重试。",
      "The target node version does not support this feature. Upgrade the node or adjust the settings and retry.",
    );
  }
  if (/entry and exit agents must differ/i.test(raw)) return pick("入口与出口节点不能相同。请重新选择出口节点。", "Entry and exit nodes must be different. Please select another exit node.");
  if (/listen port/i.test(raw)) return pick("监听端口无效。请填写 1–65535 之间的整数。", "Invalid listen port. Enter an integer between 1 and 65535.");
  if (/backend port/i.test(raw)) return pick("内网服务端口无效。请填写 1–65535 之间的整数。", "Invalid backend port. Enter an integer between 1 and 65535.");
  if (/backend host/i.test(raw)) return pick("内网服务地址格式不正确。请填写合法的 IP 或域名（不要包含端口、协议或空格）。", "Invalid backend host. Enter a valid IP or hostname without port, scheme, or spaces.");
  if (/listen host/i.test(raw)) return pick("监听地址格式不正确。请填写合法的本机 IP 或域名，或保留 0.0.0.0。", "Invalid listen host. Enter a valid IP/hostname or keep 0.0.0.0.");
  if (/protocol/i.test(raw)) return pick("协议只支持 TCP 或 UDP。请重新选择协议。", "Only TCP or UDP protocols are supported.");
  if (/duplicated/i.test(raw) && /relay/i.test(raw)) return pick("中继链路不能包含重复监听器。请移除重复跳。", "Relay chain cannot contain duplicate listeners.");
  if (/relay chain hop/i.test(raw)) return pick("中继链路中有无效监听器。请重新选择每一跳。", "Relay chain contains an invalid listener. Please reselect each hop.");
  if (/relay chain exceeds/i.test(raw)) return pick("中继跳数超过上限。请减少中继后再试。", "Relay chain exceeds the maximum hop limit.");
  if (/sni requires tcp/i.test(raw)) return pick("TLS SNI 路由仅支持 TCP 协议。", "TLS SNI routing requires TCP protocol.");
  if (/sni host/i.test(raw)) return pick("SNI 域名格式不正确。请填写有效域名或通配符（如 *.example.com）。", "Invalid SNI hostname. Enter a valid domain or wildcard like *.example.com.");
  if (/cidr|ip_acl|trusted_peers/i.test(raw)) return pick("IP/CIDR 格式不正确。请填写合法的 IPv4/IPv6 地址或 CIDR 网段。", "Invalid IP or CIDR entry.");
  if (/max_connections|idle_timeout/i.test(raw)) return pick("连接数或空闲超时超出允许范围。", "Connection limit or idle timeout is out of range.");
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
  if (
    (error && (error.network === true || error.name === "TypeError")) ||
    /Failed to fetch|NetworkError|Load failed|network error/i.test(raw)
  ) {
    return pick("网络连接失败。请检查网络或宿主连接，然后重试。", "Network connection failed. Check connectivity to the host and try again.");
  }
  if (status >= 500) {
    if (status === 504 || /timed out|deadline exceeded/i.test(raw)) {
      return pick("宿主或节点响应超时。请确认入口与出口节点在线后重试。", "Host or node timed out. Verify entry and exit nodes are online and retry.");
    }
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
  if (status === 400 || status === 422) {
    return invalidMappingCopy(raw) || (isEn()
      ? (raw && !chineseText(raw) ? raw : "Incomplete or invalid mapping configuration. Check entry, exit, ports, and backend host.")
      : (chineseText(raw) ? raw : "映射配置不完整或格式不正确。请检查入口、出口、端口和内网服务地址后重试。"));
  }
  if (status === 404) return pick("该映射不存在或已被删除。请刷新列表后重试。", "Mapping not found or already deleted. Refresh and retry.");
  if (status === 409) {
    if (/listen endpoint conflicts/i.test(raw)) {
      return pick(`入口监听端口冲突：${raw}`, `Listen port conflict: ${raw}`);
    }
    return pick("已存在相同 ID 或冲突端口的映射。请调整后重试。", "A mapping with this ID or listen endpoint already exists. Adjust and retry.");
  }
  if (!status && chineseText(raw)) {
    return pick(`${raw}请刷新页面后重试；若持续失败，请联系管理员。`, "Data format error. Refresh the page and try again.");
  }
  return isEn()
    ? (raw && !chineseText(raw) ? raw : "Request did not complete. Refresh and try again.")
    : (chineseText(raw) ? raw : "请求未完成。请刷新页面后重试；若持续失败，请联系管理员。");
};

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

const formatBytes = (value) => {
  const bytes = Number(value);
  if (!Number.isFinite(bytes) || bytes < 0) return "—";
  if (bytes < 1024) return `${Math.round(bytes)} B`;
  const units = ["KB", "MB", "GB", "TB"];
  let num = bytes / 1024;
  let idx = 0;
  while (num >= 1024 && idx < units.length - 1) {
    num /= 1024;
    idx += 1;
  }
  return `${num >= 100 ? num.toFixed(0) : num >= 10 ? num.toFixed(1) : num.toFixed(2)} ${units[idx]}`;
};

const formatListenAddr = (host, port) => {
  const h = String(host || "0.0.0.0").trim() || "0.0.0.0";
  return h.includes(":") ? `[${h}]:${port}` : `${h}:${port}`;
};

const formatClock = (ts) => {
  if (!ts) return "";
  const d = new Date(ts);
  const pad = (n) => String(n).padStart(2, "0");
  return `${pad(d.getHours())}:${pad(d.getMinutes())}:${pad(d.getSeconds())}`;
};

const splitTokens = (raw) => String(raw || "")
  .split(/[\s,，;；\n]+/)
  .map((item) => item.trim())
  .filter(Boolean);

const isValidIPv4 = (value) => {
  const parts = value.split(".");
  if (parts.length !== 4) return false;
  return parts.every((p) => /^(0|[1-9]\d{0,2})$/.test(p) && Number(p) <= 255);
};

const isValidIPv6 = (value) => {
  if (!value.includes(":")) return false;
  if (/[^0-9a-fA-F:.]/.test(value)) return false;
  const halves = value.split("::");
  if (halves.length > 2) return false;
  const parseGroup = (part) => (part === "" ? [] : part.split(":"));
  const left = parseGroup(halves[0]);
  const right = halves.length === 2 ? parseGroup(halves[1]) : [];
  if (halves.length === 1 && left.length !== 8) return false;
  if (halves.length === 2 && left.length + right.length >= 8) return false;
  const all = [...left, ...right];
  return all.every((seg) => /^[0-9a-fA-F]{1,4}$/.test(seg));
};

const isValidHostOrIP = (raw) => {
  const value = String(raw || "").trim();
  if (!value || value.length > 253) return false;
  if (/\s/.test(value) || value.includes("://") || /[\/\\\[\]@]/.test(value)) return false;
  if (isValidIPv4(value) || isValidIPv6(value)) return true;
  if (value.includes(":")) return false;
  const host = value.endsWith(".") ? value.slice(0, -1) : value;
  if (!host || host.startsWith(".") || host.includes("..")) return false;
  const labels = host.split(".");
  let allNumeric = true;
  for (const label of labels) {
    if (!label || label.length > 63 || label.startsWith("-") || label.endsWith("-")) return false;
    if (!/^[a-zA-Z0-9_-]+$/.test(label)) return false;
    if (!/^\d+$/.test(label)) allNumeric = false;
  }
  return !allNumeric;
};

const isValidCIDR = (raw) => {
  const value = String(raw || "").trim();
  if (!value || /\s/.test(value)) return false;
  const slash = value.indexOf("/");
  if (slash < 0) return isValidIPv4(value) || isValidIPv6(value);
  const ip = value.slice(0, slash);
  const prefixText = value.slice(slash + 1);
  if (!/^\d{1,3}$/.test(prefixText)) return false;
  const prefix = Number(prefixText);
  if (isValidIPv4(ip)) return prefix >= 0 && prefix <= 32;
  if (isValidIPv6(ip)) return prefix >= 0 && prefix <= 128;
  return false;
};

const isValidSNIHost = (raw) => {
  const value = String(raw || "").trim().toLowerCase().replace(/\.$/, "");
  if (!value || value.length > 253 || /[\s:/]/.test(value)) return false;
  let check = value;
  if (value.startsWith("*.")) {
    check = value.slice(2);
    if (!check || check.includes("*")) return false;
  } else if (value.includes("*")) {
    return false;
  }
  if (isValidIPv4(check) || isValidIPv6(check)) return false;
  return check.split(".").every((label) =>
    label.length > 0 && label.length <= 63 && !label.startsWith("-") && !label.endsWith("-") && /^[a-z0-9-]+$/.test(label),
  );
};

const listenHostsOverlap = (left, right) => {
  const a = String(left || "0.0.0.0").trim().toLowerCase() || "0.0.0.0";
  const b = String(right || "0.0.0.0").trim().toLowerCase() || "0.0.0.0";
  if (a === b) return true;
  if (a === "0.0.0.0") return !isValidIPv6(b);
  if (b === "0.0.0.0") return !isValidIPv6(a);
  if (a === "::") return !isValidIPv4(b);
  if (b === "::") return !isValidIPv4(a);
  return false;
};

const findLocalPortConflict = (candidate, excludeID, options = {}) => {
  const entry = String(candidate.entry_agent_id || "").trim();
  const proto = String(candidate.protocol || "tcp").trim().toLowerCase();
  const host = String(candidate.listen_host || "0.0.0.0").trim() || "0.0.0.0";
  const port = Number(candidate.listen_port || 0);
  const candSni = Array.isArray(candidate.sni_hosts) ? candidate.sni_hosts.map((s) => s.toLowerCase()) : [];
  const candHasSni = candSni.length > 0 || Boolean(candidate.sni_default);
  if (!entry || !port) return null;
  for (const other of mappingsCache) {
    if (excludeID && other.id === excludeID) continue;
    if (other.entry_agent_id !== entry || other.protocol !== proto || Number(other.listen_port) !== port) continue;
    if (!listenHostsOverlap(host, other.listen_host || "0.0.0.0")) continue;
    const otherSni = Array.isArray(other.sni_hosts) ? other.sni_hosts.map((s) => s.toLowerCase()) : [];
    const otherHasSni = otherSni.length > 0 || Boolean(other.sni_default);
    if (proto === "tcp" && otherHasSni) {
      if (options.deferSNI) continue;
      if (candHasSni) {
        if (candidate.sni_default && other.sni_default) return other;
        if (candSni.some((h) => otherSni.includes(h))) return other;
        continue;
      }
    }
    return other;
  }
  return null;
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

// Position picker dropdown using viewport-relative fixed coordinates so
// dialog body overflow:auto never clips open dropdowns near the bottom.
const positionDropdown = (trigger, dropdown) => {
  if (!trigger || !dropdown || dropdown.hidden) return;
  const rect = trigger.getBoundingClientRect();
  const vw = window.innerWidth || document.documentElement.clientWidth || 1024;
  const vh = window.innerHeight || document.documentElement.clientHeight || 768;
  const width = Math.min(Math.max(rect.width, 260), vw - 24);
  const left = Math.max(12, Math.min(rect.left, vw - width - 12));
  const spaceBelow = vh - rect.bottom - 12;
  const spaceAbove = rect.top - 12;
  const maxHeight = Math.min(352, Math.max(160, Math.max(spaceBelow, spaceAbove)));
  dropdown.style.width = `${width}px`;
  dropdown.style.left = `${left}px`;
  dropdown.style.maxHeight = `${maxHeight}px`;
  if (spaceBelow >= 220 || spaceBelow >= spaceAbove) {
    dropdown.style.top = `${Math.min(vh - 120, rect.bottom + 4)}px`;
    dropdown.style.bottom = "auto";
  } else {
    dropdown.style.top = "auto";
    dropdown.style.bottom = `${Math.max(12, vh - rect.top + 4)}px`;
  }
};

const bindPickerKeyboard = (picker, trigger, searchInput, list, onSelectActive) => {
  const getOptions = () => Array.from(list.querySelectorAll(".agent-search-select__option"));
  const setActiveIndex = (nextIndex) => {
    const options = getOptions();
    if (!options.length) {
      picker.activeIndex = -1;
      return;
    }
    const clamped = Math.max(0, Math.min(options.length - 1, nextIndex));
    picker.activeIndex = clamped;
    options.forEach((opt, idx) => {
      if (idx === clamped) {
        opt.dataset.active = "true";
        opt.scrollIntoView({ block: "nearest" });
      } else {
        delete opt.dataset.active;
      }
    });
  };
  picker.resetActive = () => {
    const options = getOptions();
    const selectedIdx = options.findIndex((opt) => opt.getAttribute("aria-selected") === "true");
    setActiveIndex(selectedIdx >= 0 ? selectedIdx : (options.length ? 0 : -1));
  };

  const handleKey = (event) => {
    if (!picker.open) {
      if (event.key === "ArrowDown" || event.key === "ArrowUp") {
        event.preventDefault();
        trigger.click();
      }
      return;
    }
    const options = getOptions();
    if (event.key === "Escape") {
      event.preventDefault();
      event.stopPropagation();
      picker.close();
      trigger.focus();
      return;
    }
    if (event.key === "ArrowDown") {
      event.preventDefault();
      setActiveIndex(picker.activeIndex < 0 ? 0 : picker.activeIndex + 1);
      return;
    }
    if (event.key === "ArrowUp") {
      event.preventDefault();
      setActiveIndex(picker.activeIndex <= 0 ? options.length - 1 : picker.activeIndex - 1);
      return;
    }
    if (event.key === "Home") {
      event.preventDefault();
      setActiveIndex(0);
      return;
    }
    if (event.key === "End") {
      event.preventDefault();
      setActiveIndex(options.length - 1);
      return;
    }
    if (event.key === "Enter") {
      event.preventDefault();
      event.stopPropagation();
      const idx = picker.activeIndex >= 0 ? picker.activeIndex : 0;
      if (options[idx]) onSelectActive(options[idx]);
    }
  };

  trigger.addEventListener("keydown", handleKey);
  searchInput.addEventListener("keydown", handleKey);
};

const mountAgentSearchSelect = (root, hiddenInput, placeholderFn) => {
  const getPlaceholder = () => (typeof placeholderFn === "function" ? placeholderFn() : placeholderFn);
  const picker = {
    root,
    hiddenInput,
    trigger: null,
    placeholder: getPlaceholder(),
    open: false,
    disabled: false,
    statusFilter: "",
    sortBy: "last_seen",
    search: "",
    selected: "",
    activeIndex: -1,
    close() {},
    setValue() {},
    setDisabled() {},
    refresh() {},
    reposition() {},
  };
  if (!root || !hiddenInput) return picker;

  const trigger = document.createElement("button");
  trigger.type = "button";
  trigger.className = "agent-search-select__trigger";
  trigger.setAttribute("aria-haspopup", "listbox");
  trigger.setAttribute("aria-expanded", "false");
  picker.trigger = trigger;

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
      picker.activeIndex = -1;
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
        clearSingleFieldError(trigger);
        picker.close();
        trigger.focus();
      });
      list.append(option);
    });
    if (picker.resetActive) picker.resetActive();
  };

  bindPickerKeyboard(picker, trigger, searchInput, list, (opt) => {
    const id = opt.dataset.agentId || "";
    if (!id) return;
    picker.setValue(id);
    clearSingleFieldError(trigger);
    picker.close();
    trigger.focus();
  });

  picker.reposition = () => positionDropdown(trigger, dropdown);

  picker.close = () => {
    picker.open = false;
    picker.search = "";
    picker.statusFilter = "";
    picker.sortBy = "last_seen";
    picker.activeIndex = -1;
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
    if (picker.open) {
      renderList();
      picker.reposition();
    }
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
    picker.reposition();
    searchInput.focus();
  });

  searchInput.addEventListener("input", () => {
    picker.search = searchInput.value;
    renderList();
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

const mountListenerSearchSelect = (root, hiddenInput, placeholderFn, onChange) => {
  const getPlaceholder = () => (typeof placeholderFn === "function" ? placeholderFn() : placeholderFn);
  const picker = {
    root,
    hiddenInput,
    trigger: null,
    placeholder: getPlaceholder(),
    open: false,
    disabled: false,
    enabledFilter: "",
    sortBy: "name",
    search: "",
    selected: 0,
    activeIndex: -1,
    close() {},
    setValue() {},
    setDisabled() {},
    refresh() {},
    reposition() {},
  };
  if (!root || !hiddenInput) return picker;

  const trigger = document.createElement("button");
  trigger.type = "button";
  trigger.className = "agent-search-select__trigger";
  trigger.setAttribute("aria-haspopup", "listbox");
  trigger.setAttribute("aria-expanded", "false");
  picker.trigger = trigger;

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
      picker.activeIndex = -1;
      return;
    }
    items.forEach((listener) => {
      const id = listenerID(listener);
      const option = document.createElement("button");
      option.type = "button";
      option.className = "agent-search-select__option";
      option.dataset.listenerId = String(id);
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
        trigger.focus();
        if (onChange) onChange();
      });
      list.append(option);
    });
    if (picker.resetActive) picker.resetActive();
  };

  bindPickerKeyboard(picker, trigger, searchInput, list, (opt) => {
    const id = Number(opt.dataset.listenerId || 0);
    if (!id) return;
    picker.setValue(id);
    picker.close();
    trigger.focus();
    if (onChange) onChange();
  });

  picker.reposition = () => positionDropdown(trigger, dropdown);

  picker.close = () => {
    picker.open = false;
    picker.search = "";
    picker.enabledFilter = "";
    picker.sortBy = "name";
    picker.activeIndex = -1;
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
    if (picker.open) {
      renderList();
      picker.reposition();
    }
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
    picker.reposition();
    searchInput.focus();
  });

  searchInput.addEventListener("input", () => {
    picker.search = searchInput.value;
    renderList();
  });

  document.addEventListener("mousedown", (event) => {
    if (!picker.open) return;
    if (root.contains(event.target)) return;
    picker.close();
  });

  syncTrigger();
  return picker;
};

const repositionOpenPickers = () => {
  [...agentPickers, ...listenerPickers].forEach((picker) => {
    if (picker.open && picker.reposition) picker.reposition();
  });
};

window.addEventListener("resize", repositionOpenPickers);
window.addEventListener("scroll", repositionOpenPickers, true);

const hopSideHint = (index, total) => {
  if (total === 1) return pick("（入口之后、出口之前）", " (after entry, before exit)");
  if (index === 0) return pick("（入口之后）", " (after entry)");
  if (index === total - 1) return pick("（出口之前）", " (before exit)");
  return "";
};

const syncRelayWarnings = () => {
  if (!relayHops) return false;
  const rows = Array.from(relayHops.querySelectorAll(".relay-hop"));
  const counts = new Map();
  rows.forEach((row) => {
    const hidden = row.querySelector("input[data-relay-hop]");
    const id = Number(hidden && hidden.value);
    if (id > 0) counts.set(id, (counts.get(id) || 0) + 1);
  });
  let hasDuplicate = false;
  rows.forEach((row) => {
    const hidden = row.querySelector("input[data-relay-hop]");
    const id = Number(hidden && hidden.value);
    const dup = id > 0 && (counts.get(id) || 0) > 1;
    row.classList.toggle("relay-hop--duplicate", dup);
    if (dup) hasDuplicate = true;
  });
  if (relayDupWarning) {
    relayDupWarning.hidden = !hasDuplicate;
    relayDupWarning.textContent = hasDuplicate
      ? pick("中继链路包含重复监听器，请移除或更换重复跳。", "Relay chain contains duplicate listeners. Please remove or change duplicates.")
      : "";
  }
  return hasDuplicate;
};

const relabelRelayHops = () => {
  if (!relayHops) return;
  const rows = Array.from(relayHops.querySelectorAll(".relay-hop"));
  rows.forEach((row, index) => {
    let badgeNode = row.querySelector(".relay-hop-index");
    if (!badgeNode) {
      badgeNode = document.createElement("span");
      badgeNode.className = "relay-hop-index";
      row.insertBefore(badgeNode, row.firstChild);
    }
    const n = index + 1;
    badgeNode.textContent = pick(`第 ${n} 跳${hopSideHint(index, rows.length)}`, `Hop ${n}${hopSideHint(index, rows.length)}`);
    const trigger = row.querySelector(".agent-search-select__trigger");
    if (trigger) trigger.setAttribute("aria-label", pick(`中继第 ${n} 跳`, `Relay hop ${n}`));
    const up = row.querySelector(".map-relay-up");
    const down = row.querySelector(".map-relay-down");
    const remove = row.querySelector(".map-relay-remove");
    if (up) {
      up.disabled = formBusy || !catalogReady || index === 0;
      up.setAttribute("aria-label", pick(`上移第 ${n} 跳`, `Move hop ${n} up`));
      up.title = pick("上移", "Move up");
    }
    if (down) {
      down.disabled = formBusy || !catalogReady || index === rows.length - 1;
      down.setAttribute("aria-label", pick(`下移第 ${n} 跳`, `Move hop ${n} down`));
      down.title = pick("下移", "Move down");
    }
    if (remove) {
      remove.textContent = pick("移除", "Remove");
      remove.disabled = formBusy;
    }
  });
  syncRelayWarnings();
};

const syncLBStrategyVisibility = () => {
  const extraCount = extraBackendsNode ? extraBackendsNode.children.length : 0;
  if (lbStrategyField) lbStrategyField.hidden = extraCount === 0;
  if (backendAddBtn) backendAddBtn.disabled = formBusy || extraCount >= maxExtraBackends;
};

const relabelExtraBackends = () => {
  if (!extraBackendsNode) return;
  const rows = Array.from(extraBackendsNode.querySelectorAll(".extra-backend-row"));
  rows.forEach((row, idx) => {
    const hostInput = row.querySelector('input[data-extra-host]');
    const portInput = row.querySelector('input[data-extra-port]');
    const removeBtn = row.querySelector(".extra-backend-remove");
    const num = idx + 2;
    if (hostInput) {
      hostInput.placeholder = pick(`备用地址 #${num}`, `Backup host #${num}`);
      hostInput.setAttribute("aria-label", pick(`备用内网地址 #${num}`, `Backup backend host #${num}`));
    }
    if (portInput) {
      portInput.placeholder = pick("端口", "Port");
      portInput.setAttribute("aria-label", pick(`备用内网端口 #${num}`, `Backup backend port #${num}`));
    }
    if (removeBtn) removeBtn.textContent = pick("移除", "Remove");
  });
  syncLBStrategyVisibility();
};

const addExtraBackend = (host = "", port = "") => {
  if (!extraBackendsNode || extraBackendsNode.children.length >= maxExtraBackends) return;
  const row = document.createElement("div");
  row.className = "extra-backend-row";
  const hostInput = document.createElement("input");
  hostInput.type = "text";
  hostInput.className = "ui-input";
  hostInput.dataset.extraHost = "true";
  hostInput.autocomplete = "off";
  hostInput.spellcheck = false;
  hostInput.value = String(host || "");
  const portInput = document.createElement("input");
  portInput.type = "number";
  portInput.className = "ui-input";
  portInput.dataset.extraPort = "true";
  portInput.min = "1";
  portInput.max = "65535";
  portInput.inputMode = "numeric";
  portInput.value = port ? String(port) : "";
  const removeBtn = document.createElement("button");
  removeBtn.type = "button";
  removeBtn.className = "ui-btn ui-btn--ghost ui-btn--sm extra-backend-remove";
  removeBtn.textContent = pick("移除", "Remove");
  removeBtn.addEventListener("click", () => {
    if (formBusy) return;
    row.remove();
    relabelExtraBackends();
  });
  row.append(hostInput, portInput, removeBtn);
  extraBackendsNode.append(row);
  relabelExtraBackends();
};

const renderExtraBackends = (backends) => {
  if (!extraBackendsNode) return;
  extraBackendsNode.replaceChildren();
  if (Array.isArray(backends) && backends.length > 1) {
    backends.slice(1).forEach((b) => addExtraBackend(b.host, b.port));
  }
  syncLBStrategyVisibility();
};

const syncSNIControls = () => {
  const isUDP = fieldNodes.protocol && fieldNodes.protocol.value === "udp";
  if (fieldNodes.sniHosts) fieldNodes.sniHosts.disabled = formBusy || isUDP;
  if (fieldNodes.sniDefault) fieldNodes.sniDefault.disabled = formBusy || isUDP;
};

const formSnapshot = () => {
  if (!formNode) return "";
  const val = (node) => (node ? String(node.value || "") : "");
  const chk = (node) => Boolean(node && node.checked);
  return JSON.stringify({
    name: val(fieldNodes.name),
    protocol: val(fieldNodes.protocol),
    listen_host: val(fieldNodes.listenHost),
    listen_port: val(fieldNodes.listenPort),
    backend_host: val(fieldNodes.backendHost),
    backend_port: val(fieldNodes.backendPort),
    extra_backends: extraBackendsNode
      ? Array.from(extraBackendsNode.querySelectorAll(".extra-backend-row")).map((row) => ({
          host: val(row.querySelector("input[data-extra-host]")),
          port: val(row.querySelector("input[data-extra-port]")),
        }))
      : [],
    lb: val(fieldNodes.lbStrategy),
    entry: val(entryInput),
    exit: val(exitInput),
    relays: relayHops
      ? Array.from(relayHops.querySelectorAll("input[data-relay-hop]")).map((input) => input.value)
      : [],
    pp_decode: chk(fieldNodes.ppDecode),
    pp_send: chk(fieldNodes.ppSend),
    pp_peers: val(fieldNodes.ppPeers),
    acl_allow: val(fieldNodes.aclAllow),
    acl_deny: val(fieldNodes.aclDeny),
    sni_hosts: val(fieldNodes.sniHosts),
    sni_default: chk(fieldNodes.sniDefault),
    access_log: chk(fieldNodes.accessLog),
    max_conns: val(fieldNodes.maxConns),
    idle_timeout: val(fieldNodes.idleTimeout),
    tags: val(fieldNodes.tags),
    note: val(fieldNodes.note),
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
  entryPicker.setDisabled(formBusy || !ready);
  exitPicker.setDisabled(formBusy || !ready);
  listenerPickers.forEach((picker) => picker.setDisabled(formBusy || !ready));
  if (formSubmit) formSubmit.disabled = formBusy || !ready;
  if (wizardNext) wizardNext.disabled = formBusy || !ready;
  if (wizardBack) wizardBack.disabled = formBusy;
  if (formCancel) formCancel.disabled = formBusy;
  if (formClose) formClose.disabled = formBusy;
  if (relayAdd) {
    const hopCount = relayHops ? relayHops.children.length : 0;
    relayAdd.disabled = formBusy || !ready || listenersCache.length === 0 || hopCount >= maxRelayHops;
  }
  if (relayEmptyHint) {
    relayEmptyHint.hidden = !catalogReady || listenersCache.length > 0;
  }
  syncLBStrategyVisibility();
  syncSNIControls();
  relabelRelayHops();
};

// Local dialog busy state: never freezes background cards or top-level navigation.
const setFormBusy = (next, labelText) => {
  formBusy = Boolean(next);
  if (formBusy) closeAllPickers();
  if (mappingDialog) {
    if (formBusy) mappingDialog.setAttribute("aria-busy", "true");
    else mappingDialog.removeAttribute("aria-busy");
    mappingDialog.querySelectorAll("input, select, textarea, button").forEach((node) => {
      node.disabled = formBusy;
    });
  }
  if (formSubmit) {
    if (formBusy) {
      formSubmit.setAttribute("aria-busy", "true");
      if (labelText) formSubmit.textContent = labelText;
    } else {
      formSubmit.removeAttribute("aria-busy");
      formSubmit.textContent = editingID ? pick("保存", "Save") : pick("创建", "Create");
    }
  }
  if (!formBusy) {
    syncFormControls();
    if (pendingFormFocus) {
      const target = pendingFormFocus;
      pendingFormFocus = null;
      if (target && target.focus) target.focus();
    }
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

  const actions = document.createElement("div");
  actions.className = "relay-hop-actions";
  const upBtn = document.createElement("button");
  upBtn.type = "button";
  upBtn.className = "ui-btn ui-btn--ghost ui-btn--sm map-relay-up";
  upBtn.textContent = "↑";
  const downBtn = document.createElement("button");
  downBtn.type = "button";
  downBtn.className = "ui-btn ui-btn--ghost ui-btn--sm map-relay-down";
  downBtn.textContent = "↓";
  const remove = document.createElement("button");
  remove.type = "button";
  remove.className = "ui-btn ui-btn--ghost ui-btn--sm map-relay-remove";
  remove.textContent = pick("移除", "Remove");
  actions.append(upBtn, downBtn, remove);

  row.append(hidden, pickerRoot, actions);
  relayHops.append(row);
  const picker = mountListenerSearchSelect(
    pickerRoot,
    hidden,
    () => pick("选择中继监听器", "Select relay listener"),
    () => syncRelayWarnings(),
  );
  listenerPickers.push(picker);
  picker.refresh(selected || "");
  picker.setDisabled(formBusy || !catalogReady);

  upBtn.addEventListener("click", () => {
    if (formBusy) return;
    const prev = row.previousElementSibling;
    if (prev) {
      relayHops.insertBefore(row, prev);
      relabelRelayHops();
    }
  });
  downBtn.addEventListener("click", () => {
    if (formBusy) return;
    const next = row.nextElementSibling;
    if (next) {
      relayHops.insertBefore(next, row);
      relabelRelayHops();
    }
  });
  remove.addEventListener("click", () => {
    if (formBusy) return;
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
  const seen = new Set();
  for (const input of relayHops.querySelectorAll("input[data-relay-hop]")) {
    const hop = Number(input.value);
    if (!Number.isInteger(hop) || hop <= 0) {
      return { hops: [], error: pick("请为每一跳选择中继监听器，或移除空跳。", "Select a relay listener for every hop or remove empty hops.") };
    }
    if (seen.has(hop)) {
      return { hops: [], error: pick("中继链路不能包含重复监听器，请移除或更换重复跳。", "Relay chain cannot contain duplicate listeners.") };
    }
    seen.add(hop);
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
      markFieldError(entryPicker.trigger || entryInput, msg);
      return msg;
    }
    const listenHost = String((fieldNodes.listenHost && fieldNodes.listenHost.value) || "").trim();
    if (listenHost && !isValidHostOrIP(listenHost)) {
      const msg = pick("监听地址必须是合法的 IP 或域名（不含端口或空格）。", "Listen host must be a valid IP or hostname (no port or spaces).");
      markFieldError(fieldNodes.listenHost, msg);
      return msg;
    }
    const port = portNumber(fieldNodes.listenPort);
    if (!port) {
      const msg = pick("监听端口需为 1–65535 的整数。", "Listen port must be an integer between 1 and 65535.");
      markFieldError(fieldNodes.listenPort, msg);
      return msg;
    }
    const proto = String((fieldNodes.protocol && fieldNodes.protocol.value) || "tcp").trim().toLowerCase();
    const sniList = splitTokens(fieldNodes.sniHosts && fieldNodes.sniHosts.value);
    const conflict = findLocalPortConflict({
      entry_agent_id: entryInput.value,
      protocol: proto,
      listen_host: listenHost || "0.0.0.0",
      listen_port: port,
      sni_hosts: proto === "tcp" ? sniList : [],
      sni_default: proto === "tcp" && Boolean(fieldNodes.sniDefault && fieldNodes.sniDefault.checked),
    }, editingID, { deferSNI: proto === "tcp" });
    if (conflict) {
      const msg = pick(
        `该入口节点的 ${proto.toUpperCase()} ${formatListenAddr(listenHost || "0.0.0.0", port)} 已被映射“${mappingTitle(conflict)}”占用。`,
        `${proto.toUpperCase()} ${formatListenAddr(listenHost || "0.0.0.0", port)} on this entry node is already used by "${mappingTitle(conflict)}".`,
      );
      markFieldError(fieldNodes.listenPort, msg);
      return msg;
    }
    return "";
  }
  if (step === 2) {
    if (!exitInput || !exitInput.value) {
      const msg = pick("请选择出口节点。", "Please select an exit node.");
      markFieldError(exitPicker.trigger || exitInput, msg);
      return msg;
    }
    if (entryInput && entryInput.value === exitInput.value) {
      const msg = pick("入口与出口节点不能相同。", "Entry and exit nodes must be different.");
      markFieldError(exitPicker.trigger || exitInput, msg);
      return msg;
    }
    return relaySelection().error;
  }
  if (step === 3) {
    const backendHost = String((fieldNodes.backendHost && fieldNodes.backendHost.value) || "").trim();
    if (!backendHost) {
      const msg = pick("请填写内网服务地址。", "Please enter the backend host.");
      markFieldError(fieldNodes.backendHost, msg);
      return msg;
    }
    if (!isValidHostOrIP(backendHost)) {
      const msg = pick("内网服务地址必须是合法 IP 或域名，不要包含端口、协议或空格。", "Backend host must be a valid IP or hostname without port, scheme, or spaces.");
      markFieldError(fieldNodes.backendHost, msg);
      return msg;
    }
    if (!portNumber(fieldNodes.backendPort)) {
      const msg = pick("内网服务端口需为 1–65535 的整数。", "Backend port must be an integer between 1 and 65535.");
      markFieldError(fieldNodes.backendPort, msg);
      return msg;
    }
    if (extraBackendsNode) {
      for (const row of extraBackendsNode.querySelectorAll(".extra-backend-row")) {
        const hostEl = row.querySelector("input[data-extra-host]");
        const portEl = row.querySelector("input[data-extra-port]");
        const host = String((hostEl && hostEl.value) || "").trim();
        if (!host || !isValidHostOrIP(host)) {
          const msg = pick("备用后端地址格式无效，请填写合法 IP 或域名。", "Invalid backup backend host.");
          markFieldError(hostEl, msg);
          return msg;
        }
        if (!portNumber(portEl)) {
          const msg = pick("备用后端端口需为 1–65535 的整数。", "Backup backend port must be between 1 and 65535.");
          markFieldError(portEl, msg);
          return msg;
        }
      }
    }
    // Validate advanced fields
    const ppPeers = splitTokens(fieldNodes.ppPeers && fieldNodes.ppPeers.value);
    for (const cidr of ppPeers) {
      if (!isValidCIDR(cidr)) {
        const msg = pick(`PROXY Protocol 可信来源 CIDR 无效：${cidr}`, `Invalid PROXY Protocol trusted peer CIDR: ${cidr}`);
        if (advancedConfigDetails) advancedConfigDetails.open = true;
        markFieldError(fieldNodes.ppPeers, msg);
        return msg;
      }
    }
    const aclAllow = splitTokens(fieldNodes.aclAllow && fieldNodes.aclAllow.value);
    for (const cidr of aclAllow) {
      if (!isValidCIDR(cidr)) {
        const msg = pick(`允许白名单 CIDR 无效：${cidr}`, `Invalid Allow CIDR: ${cidr}`);
        if (advancedConfigDetails) advancedConfigDetails.open = true;
        markFieldError(fieldNodes.aclAllow, msg);
        return msg;
      }
    }
    const aclDeny = splitTokens(fieldNodes.aclDeny && fieldNodes.aclDeny.value);
    for (const cidr of aclDeny) {
      if (!isValidCIDR(cidr)) {
        const msg = pick(`拒绝黑名单 CIDR 无效：${cidr}`, `Invalid Deny CIDR: ${cidr}`);
        if (advancedConfigDetails) advancedConfigDetails.open = true;
        markFieldError(fieldNodes.aclDeny, msg);
        return msg;
      }
    }
    const proto = String((fieldNodes.protocol && fieldNodes.protocol.value) || "tcp").trim().toLowerCase();
    if (proto !== "udp") {
      const sniHosts = splitTokens(fieldNodes.sniHosts && fieldNodes.sniHosts.value);
      const sniDefault = Boolean(fieldNodes.sniDefault && fieldNodes.sniDefault.checked);
      for (const host of sniHosts) {
        if (!isValidSNIHost(host)) {
          const msg = pick(`SNI 域名无效：${host}`, `Invalid SNI hostname: ${host}`);
          if (advancedConfigDetails) advancedConfigDetails.open = true;
          markFieldError(fieldNodes.sniHosts, msg);
          return msg;
        }
      }
      const listenHost = String((fieldNodes.listenHost && fieldNodes.listenHost.value) || "").trim() || "0.0.0.0";
      const listenPort = portNumber(fieldNodes.listenPort);
      const conflict = findLocalPortConflict({
        entry_agent_id: entryInput ? entryInput.value : "",
        protocol: proto,
        listen_host: listenHost,
        listen_port: listenPort,
        sni_hosts: sniHosts,
        sni_default: sniDefault,
      }, editingID, { deferSNI: false });
      if (conflict) {
        const otherHasSni = (Array.isArray(conflict.sni_hosts) && conflict.sni_hosts.length > 0) || Boolean(conflict.sni_default);
        const endpoint = formatListenAddr(listenHost, listenPort);
        let msg;
        if (otherHasSni && sniHosts.length === 0 && !sniDefault) {
          msg = pick(
            `入口 TCP ${endpoint} 已被 SNI 映射“${mappingTitle(conflict)}”占用。请填写不冲突的 SNI 域名，或返回第 1 步更换监听端口。`,
            `TCP ${endpoint} is already used by SNI mapping "${mappingTitle(conflict)}". Enter distinct SNI hostnames or change the listen port in Step 1.`,
          );
          if (advancedConfigDetails) advancedConfigDetails.open = true;
          markFieldError(fieldNodes.sniHosts, msg);
        } else if (otherHasSni) {
          msg = pick(
            `入口 TCP ${endpoint} 的 SNI 域名或默认路由与映射“${mappingTitle(conflict)}”冲突。`,
            `SNI hostnames or default route on TCP ${endpoint} conflict with "${mappingTitle(conflict)}".`,
          );
          if (advancedConfigDetails) advancedConfigDetails.open = true;
          markFieldError(fieldNodes.sniHosts, msg);
        } else {
          msg = pick(
            `该入口节点的 TCP ${endpoint} 已被映射“${mappingTitle(conflict)}”占用。`,
            `TCP ${endpoint} on this entry node is already used by "${mappingTitle(conflict)}".`,
          );
          markFieldError(fieldNodes.listenPort, msg);
        }
        return msg;
      }
    }
    const maxConnsRaw = String((fieldNodes.maxConns && fieldNodes.maxConns.value) || "").trim();
    if (maxConnsRaw !== "") {
      const val = Number(maxConnsRaw);
      if (!Number.isInteger(val) || val < 0 || val > 1_000_000) {
        const msg = pick("最大并发连接数需在 0–1000000 之间。", "Max connections must be between 0 and 1,000,000.");
        if (advancedConfigDetails) advancedConfigDetails.open = true;
        markFieldError(fieldNodes.maxConns, msg);
        return msg;
      }
    }
    const idleRaw = String((fieldNodes.idleTimeout && fieldNodes.idleTimeout.value) || "").trim();
    if (idleRaw !== "") {
      const val = Number(idleRaw);
      if (!Number.isInteger(val) || val < 0 || val > 86_400) {
        const msg = pick("空闲超时需在 0–86400 秒之间。", "Idle timeout must be between 0 and 86,400 seconds.");
        if (advancedConfigDetails) advancedConfigDetails.open = true;
        markFieldError(fieldNodes.idleTimeout, msg);
        return msg;
      }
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

const syncOpenDialogCopy = () => {
  if (formTitle) {
    if (editingID) formTitle.textContent = pick("编辑映射", "Edit Mapping");
    else if (cloningSource) formTitle.textContent = pick("克隆映射", "Clone Mapping");
    else formTitle.textContent = pick("新建映射", "New Mapping");
  }
  if (formDesc) {
    if (editingID) {
      formDesc.textContent = pick("保存后按新配置重建通道。", "The tunnel will be rebuilt with the updated settings after saving.");
    } else if (cloningSource) {
      formDesc.textContent = pick("已预填原映射配置并自动避让端口，请确认后创建。", "Pre-filled from the source mapping with a free listen port. Review and create.");
    } else {
      formDesc.textContent = pick("按公网入口、反向通道、出口内网服务三步填写。", "Complete the 3 steps: Public Entry, Reverse Channel, and Private Service.");
    }
  }
  if (mappingIDDisplay) {
    mappingIDDisplay.hidden = !editingID;
    mappingIDDisplay.textContent = editingID
      ? pick(`映射 ID ${editingID}（创建后不可更改）`, `Mapping ID ${editingID} (immutable after creation)`)
      : "";
  }
  if (formSubmit && !formBusy) {
    formSubmit.textContent = editingID ? pick("保存", "Save") : pick("创建", "Create");
  }
};

const resetWizard = () => {
  openFormRequest = null;
  editingID = "";
  cloningSource = false;
  if (formNode) formNode.reset();
  closeAllAgentPickers();
  fillAgentPickers("", "");
  if (relayHops) relayHops.replaceChildren();
  listenerPickers.slice().forEach((picker) => picker.close());
  listenerPickers.splice(0, listenerPickers.length);
  renderExtraBackends([]);
  if (advancedConfigDetails) advancedConfigDetails.open = false;
  if (relayDupWarning) {
    relayDupWarning.hidden = true;
    relayDupWarning.textContent = "";
  }
  showCatalogError("");
  syncOpenDialogCopy();
  formBaseline = null;
  showCatalogLoading(false);
  applyStep(1, { clear: true });
  syncFormControls();
};

const hasAdvancedConfig = (mapping) => Boolean(
  mapping && (
    (mapping.proxy_protocol && (mapping.proxy_protocol.decode || mapping.proxy_protocol.send || (mapping.proxy_protocol.trusted_peers && mapping.proxy_protocol.trusted_peers.length))) ||
    (mapping.ip_acl && ((mapping.ip_acl.allow_cidrs && mapping.ip_acl.allow_cidrs.length) || (mapping.ip_acl.deny_cidrs && mapping.ip_acl.deny_cidrs.length))) ||
    (mapping.sni_hosts && mapping.sni_hosts.length) ||
    mapping.sni_default ||
    mapping.access_log_enabled ||
    (mapping.limits && (mapping.limits.max_connections > 0 || mapping.limits.idle_timeout_seconds > 0)) ||
    (mapping.tags && mapping.tags.length) ||
    mapping.note
  ),
);

const suggestFreePort = (mapping) => {
  const basePort = Number(mapping.listen_port) || 8443;
  for (let offset = 1; offset <= 1000; offset += 1) {
    const candidate = ((basePort - 1 + offset) % 65535) + 1;
    const conflict = findLocalPortConflict({
      entry_agent_id: mapping.entry_agent_id,
      protocol: mapping.protocol,
      listen_host: mapping.listen_host || "0.0.0.0",
      listen_port: candidate,
    }, "");
    if (!conflict) return candidate;
  }
  return basePort;
};

const openForm = async (mapping, trigger, options = {}) => {
  if (formBusy || mappingDialog.open) return;
  if (!canWrite) {
    showStatus(pick("当前账号没有写权限，无法新建或编辑映射。", "Your account has read-only access and cannot create or edit mappings."), true);
    return;
  }
  const isClone = Boolean(options.clone);
  formTrigger = trigger || document.activeElement || null;
  const request = Symbol();
  openFormRequest = request;
  cloningSource = isClone;
  editingID = !isClone && mapping ? String(mapping.id || "") : "";
  syncOpenDialogCopy();

  if (formNode) formNode.reset();
  clearFieldErrors();
  showWizardError("");
  showCatalogError("");
  catalogReady = catalogsFresh();
  fillAgentPickers(mapping?.entry_agent_id, mapping?.exit_agent_id);
  renderRelayHops(mapping?.relay_chain);
  renderExtraBackends(mapping?.backends);

  if (mapping) {
    const baseName = mapping.name || "";
    if (fieldNodes.name) fieldNodes.name.value = isClone ? (baseName ? `${baseName}${pick("（副本）", " (Copy)")}` : "") : baseName;
    if (fieldNodes.protocol) fieldNodes.protocol.value = mapping.protocol || "tcp";
    if (fieldNodes.listenHost) fieldNodes.listenHost.value = mapping.listen_host || "0.0.0.0";
    if (fieldNodes.listenPort) fieldNodes.listenPort.value = isClone ? suggestFreePort(mapping) : (mapping.listen_port || "");
    if (fieldNodes.backendHost) fieldNodes.backendHost.value = mapping.backend_host || "";
    if (fieldNodes.backendPort) fieldNodes.backendPort.value = mapping.backend_port || "";
    if (fieldNodes.lbStrategy) fieldNodes.lbStrategy.value = mapping.load_balancing || "failover";
    if (fieldNodes.ppDecode) fieldNodes.ppDecode.checked = Boolean(mapping.proxy_protocol && mapping.proxy_protocol.decode);
    if (fieldNodes.ppSend) fieldNodes.ppSend.checked = Boolean(mapping.proxy_protocol && mapping.proxy_protocol.send);
    if (fieldNodes.ppPeers) fieldNodes.ppPeers.value = ((mapping.proxy_protocol && mapping.proxy_protocol.trusted_peers) || []).join(" ");
    if (fieldNodes.aclAllow) fieldNodes.aclAllow.value = ((mapping.ip_acl && mapping.ip_acl.allow_cidrs) || []).join("\n");
    if (fieldNodes.aclDeny) fieldNodes.aclDeny.value = ((mapping.ip_acl && mapping.ip_acl.deny_cidrs) || []).join("\n");
    if (fieldNodes.sniHosts) fieldNodes.sniHosts.value = (mapping.sni_hosts || []).join(" ");
    if (fieldNodes.sniDefault) fieldNodes.sniDefault.checked = Boolean(mapping.sni_default);
    if (fieldNodes.accessLog) fieldNodes.accessLog.checked = Boolean(mapping.access_log_enabled);
    if (fieldNodes.maxConns) fieldNodes.maxConns.value = mapping.limits && mapping.limits.max_connections ? String(mapping.limits.max_connections) : "";
    if (fieldNodes.idleTimeout) fieldNodes.idleTimeout.value = mapping.limits && mapping.limits.idle_timeout_seconds ? String(mapping.limits.idle_timeout_seconds) : "";
    if (fieldNodes.tags) fieldNodes.tags.value = (mapping.tags || []).join(" ");
    if (fieldNodes.note) fieldNodes.note.value = mapping.note || "";
    if (advancedConfigDetails) advancedConfigDetails.open = hasAdvancedConfig(mapping);
  } else if (advancedConfigDetails) {
    advancedConfigDetails.open = false;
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
  if (formBusy) pendingFormFocus = target;
  else if (target) target.focus();
};

const requestFormClose = async () => {
  if (!mappingDialog || !mappingDialog.open) return;
  if (formBusy) return;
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
  if (formBusy || wizardStep >= totalSteps) return;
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
  if (formBusy || wizardStep <= 1) return;
  applyStep(wizardStep - 1, { clear: true });
};

const jumpToStep = (targetStep) => {
  if (formBusy) return;
  const target = Math.min(totalSteps, Math.max(1, Number(targetStep) || 1));
  if (target === wizardStep) return;
  // Edit mode allows direct jumping to any step; create mode allows jumping back
  // freely and jumping forward once intermediate steps validate.
  if (editingID || target < wizardStep) {
    applyStep(target, { clear: true });
    return;
  }
  clearFieldErrors();
  showWizardError("");
  for (let step = wizardStep; step < target; step += 1) {
    const error = checkStep(step);
    if (error) {
      applyStep(step, { clear: false });
      showWizardError(error);
      return;
    }
  }
  applyStep(target, { clear: true });
};

const formMapping = () => {
  const data = new FormData(formNode);
  const relay = relaySelection();
  const primaryHost = String(data.get("backend_host") || "").trim();
  const primaryPort = Number(data.get("backend_port") || 0);
  const backends = [{ host: primaryHost, port: primaryPort }];
  if (extraBackendsNode) {
    extraBackendsNode.querySelectorAll(".extra-backend-row").forEach((row) => {
      const host = String((row.querySelector("input[data-extra-host]")?.value) || "").trim();
      const port = Number(row.querySelector("input[data-extra-port]")?.value || 0);
      if (host && port > 0) backends.push({ host, port });
    });
  }
  const protocol = String(data.get("protocol") || "tcp").trim().toLowerCase();
  const ppDecode = Boolean(fieldNodes.ppDecode && fieldNodes.ppDecode.checked);
  const ppSend = Boolean(fieldNodes.ppSend && fieldNodes.ppSend.checked);
  const ppPeers = splitTokens(fieldNodes.ppPeers && fieldNodes.ppPeers.value);
  const aclAllow = splitTokens(fieldNodes.aclAllow && fieldNodes.aclAllow.value);
  const aclDeny = splitTokens(fieldNodes.aclDeny && fieldNodes.aclDeny.value);
  const sniHosts = protocol === "tcp" ? splitTokens(fieldNodes.sniHosts && fieldNodes.sniHosts.value) : [];
  const sniDefault = protocol === "tcp" && Boolean(fieldNodes.sniDefault && fieldNodes.sniDefault.checked);
  const accessLogEnabled = Boolean(fieldNodes.accessLog && fieldNodes.accessLog.checked);
  const maxConns = Number(String((fieldNodes.maxConns && fieldNodes.maxConns.value) || "").trim() || 0);
  const idleTimeout = Number(String((fieldNodes.idleTimeout && fieldNodes.idleTimeout.value) || "").trim() || 0);
  const tags = splitTokens(fieldNodes.tags && fieldNodes.tags.value);
  const note = String((fieldNodes.note && fieldNodes.note.value) || "").trim();

  const payload = {
    name: String(data.get("name") || "").trim(),
    entry_agent_id: String(data.get("entry_agent_id") || "").trim(),
    exit_agent_id: String(data.get("exit_agent_id") || "").trim(),
    protocol,
    listen_host: String(data.get("listen_host") || "").trim() || "0.0.0.0",
    listen_port: Number(data.get("listen_port") || 0),
    backend_host: primaryHost,
    backend_port: primaryPort,
    relay_chain: relay.hops,
  };
  if (backends.length > 1) {
    payload.backends = backends;
    payload.load_balancing = String(data.get("load_balancing") || "failover").trim();
  }
  if (ppDecode || ppSend || ppPeers.length > 0) {
    payload.proxy_protocol = { decode: ppDecode, send: ppSend, trusted_peers: ppPeers };
  }
  if (aclAllow.length > 0 || aclDeny.length > 0) {
    payload.ip_acl = { allow_cidrs: aclAllow, deny_cidrs: aclDeny };
  }
  if (sniHosts.length > 0) payload.sni_hosts = sniHosts;
  if (sniDefault) payload.sni_default = true;
  if (accessLogEnabled) payload.access_log_enabled = true;
  if (maxConns > 0 || idleTimeout > 0) {
    payload.limits = { max_connections: maxConns, idle_timeout_seconds: idleTimeout };
  }
  if (tags.length > 0) payload.tags = tags;
  if (note) payload.note = note;
  return payload;
};

const mappingTitle = (mapping) => mapping.name || mapping.id;

const badge = (text, tone, plain = false) => {
  const node = document.createElement("span");
  const classes = ["ui-badge"];
  if (tone) classes.push(`ui-badge--${tone}`);
  if (plain || !tone) classes.push("ui-badge--plain");
  node.className = classes.join(" ");
  node.textContent = text;
  return node;
};

const channelBadge = (mapping) => {
  if (mapping.channel_state === "online") return badge(pick("通道在线", "Channel Online"), "success");
  if (mapping.channel_state === "offline") return badge(pick("通道离线", "Channel Offline"), "danger");
  return badge(pick("通道未知", "Channel Unknown"), "warning");
};

const actionButton = (text, toneClass, handler, options = {}) => {
  const button = document.createElement("button");
  button.type = "button";
  button.className = `ui-btn ui-btn--sm ${toneClass}`;
  button.textContent = text;
  if (options.writeAction !== false) button.dataset.writeAction = "true";
  if (options.disabled) button.disabled = true;
  if (options.busy) button.setAttribute("aria-busy", "true");
  if (options.title) button.title = options.title;
  button.addEventListener("click", handler);
  return button;
};

const copyWithFeedback = async (value, labelText) => {
  const ok = window.NREUI && window.NREUI.copyText ? await window.NREUI.copyText(value) : false;
  if (ok) showStatus(pick(`已复制${labelText}：${value}`, `Copied ${labelText}: ${value}`), false);
  else showStatus(pick(`复制${labelText}失败，请手动复制。`, `Failed to copy ${labelText}.`), true);
};

const runMappingProbe = async (mapping) => {
  if (busyMappings.has(mapping.id)) return;
  busyMappings.set(mapping.id, { action: "probe", label: pick("检测中…", "Probing...") });
  renderMappings(mappingsCache);
  try {
    const payload = await pluginJSON(`api/mappings/${encodeURIComponent(mapping.id)}/probe`, {
      method: "POST",
      body: JSON.stringify({}),
    });
    if (payload.probe) {
      probeResults.set(mapping.id, payload.probe);
      if (payload.probe.supported === false) {
        showStatus(pick("当前出口节点版本暂不支持主动后端探测。", "Exit node version does not support active backend probe."), false);
      } else if (payload.probe.reachable) {
        const ms = payload.probe.latency_ms ? ` (${payload.probe.latency_ms} ms)` : "";
        showStatus(pick(`后端可达${ms}。`, `Backend reachable${ms}.`), false);
      } else {
        showStatus(pick(`后端不可达：${payload.probe.error || "连接失败"}`, `Backend unreachable: ${payload.probe.error || "connection failed"}`), true);
      }
    }
    applyAccess(payload.access);
  } catch (error) {
    showStatus(errorCopy(error), true);
  } finally {
    busyMappings.delete(mapping.id);
    renderMappings(mappingsCache);
  }
};

const runMappingToggle = async (mapping) => {
  if (!canWrite || busyMappings.has(mapping.id)) return;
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
  busyMappings.set(mapping.id, {
    action: "toggle",
    label: disabling ? pick("停用中…", "Disabling...") : pick("启用中…", "Enabling..."),
  });
  renderMappings(mappingsCache);
  try {
    await postAction(mapping, disabling ? "disable" : "enable");
    probeResults.delete(mapping.id);
    showStatus(disabling
      ? pick("已停用映射，规则停止转发并拆除通道。", "Mapping disabled; forwarding stopped and tunnel torn down.")
      : pick("已启用映射，通道重建完成。", "Mapping enabled; tunnel rebuilt."), false);
  } catch (error) {
    handleWriteError(error);
  } finally {
    busyMappings.delete(mapping.id);
    renderMappings(mappingsCache);
  }
};

const runMappingDelete = async (mapping) => {
  if (!canWrite || busyMappings.has(mapping.id)) return;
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
  busyMappings.set(mapping.id, { action: "delete", label: pick("删除中…", "Deleting...") });
  renderMappings(mappingsCache);
  try {
    await postAction(mapping, "delete", { confirm: mapping.id });
    probeResults.delete(mapping.id);
    showStatus(pick("已删除映射。", "Mapping deleted."), false);
  } catch (error) {
    handleWriteError(error);
  } finally {
    busyMappings.delete(mapping.id);
    renderMappings(mappingsCache);
  }
};

const routeConnector = () => {
  const node = document.createElement("span");
  node.className = "map-route-connector";
  node.setAttribute("aria-hidden", "true");
  node.textContent = "→";
  return node;
};

const routeStage = (eyebrow, titleText, metaText, extraTop) => {
  const stage = document.createElement("div");
  stage.className = "map-route-stage";
  const top = document.createElement("div");
  top.className = "map-route-stage__top";
  const label = document.createElement("span");
  label.className = "map-route-label";
  label.textContent = eyebrow;
  top.append(label);
  if (extraTop) top.append(extraTop);
  const title = document.createElement("strong");
  title.textContent = titleText;
  const meta = document.createElement("small");
  meta.textContent = metaText;
  stage.append(top, title, meta);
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

const effectiveHealth = (mapping) => {
  const probed = probeResults.get(mapping.id);
  if (probed) return probed;
  if (mapping.backend_health) {
    return {
      reachable: Boolean(mapping.backend_health.reachable),
      latency_ms: mapping.backend_health.latency_ms || 0,
      error: mapping.backend_health.error || "",
      active_backend: mapping.backend_health.active_backend || "",
      supported: mapping.backend_health.supported !== false,
    };
  }
  return null;
};

const featureBadges = (mapping) => {
  const out = [];
  if (mapping.proxy_protocol && (mapping.proxy_protocol.decode || mapping.proxy_protocol.send)) {
    const modes = [
      mapping.proxy_protocol.decode ? pick("解码", "Decode") : "",
      mapping.proxy_protocol.send ? pick("透传", "Send") : "",
    ].filter(Boolean).join("/");
    out.push(badge(`PROXY ${modes}`, "info", true));
  }
  if (Array.isArray(mapping.backends) && mapping.backends.length > 1) {
    const strategy = mapping.load_balancing === "round_robin" ? pick("轮询", "RR") : pick("主备", "Failover");
    out.push(badge(pick(`${mapping.backends.length} 后端 · ${strategy}`, `${mapping.backends.length} Backends · ${strategy}`), "info", true));
  }
  if (mapping.ip_acl && ((mapping.ip_acl.allow_cidrs && mapping.ip_acl.allow_cidrs.length) || (mapping.ip_acl.deny_cidrs && mapping.ip_acl.deny_cidrs.length))) {
    out.push(badge("IP ACL", "warning", true));
  }
  if ((mapping.sni_hosts && mapping.sni_hosts.length) || mapping.sni_default) {
    out.push(badge(mapping.sni_hosts && mapping.sni_hosts.length ? `SNI ×${mapping.sni_hosts.length}` : "SNI Default", "info", true));
  }
  if (mapping.limits && (mapping.limits.max_connections > 0 || mapping.limits.idle_timeout_seconds > 0)) {
    out.push(badge(pick("连接限额", "Limits"), "", true));
  }
  if (Array.isArray(mapping.tags)) {
    mapping.tags.forEach((tag) => out.push(badge(`#${tag}`, "", true)));
  }
  return out;
};

const buildTelemetryStrip = (mapping) => {
  const tel = mapping.telemetry || (probeResults.get(mapping.id)?.telemetry) || null;
  const health = effectiveHealth(mapping);
  const strip = document.createElement("div");
  strip.className = "map-telemetry";

  const addItem = (labelText, valueText, extraClass = "") => {
    const item = document.createElement("span");
    item.className = `map-telemetry__item ${extraClass}`.trim();
    const label = document.createElement("span");
    label.textContent = labelText;
    const val = document.createElement("strong");
    val.textContent = valueText;
    item.append(label, val);
    strip.append(item);
  };

  if (tel) {
    addItem(pick("活跃连接", "Conns"), String(tel.active_connections ?? 0));
    addItem(pick("流量", "Traffic"), `↓ ${formatBytes(tel.bytes_in || 0)} / ↑ ${formatBytes(tel.bytes_out || 0)}`);
    addItem("RTT", tel.rtt_ms > 0 ? `${tel.rtt_ms} ms` : "—");
  } else if (!mapping.enabled) {
    addItem(pick("实时遥测", "Telemetry"), "—", "map-telemetry__health--muted");
  } else if (mapping.channel_state === "unknown") {
    addItem(pick("实时遥测", "Telemetry"), pick("—（状态查询失败，暂不可用）", "— (Status unavailable)"), "map-telemetry__health--muted");
  } else if (mapping.channel_state === "offline") {
    addItem(pick("实时遥测", "Telemetry"), pick("—（通道离线）", "— (Channel offline)"), "map-telemetry__health--muted");
  } else if (mapping.capabilities && mapping.capabilities.telemetry === true) {
    addItem(pick("实时遥测", "Telemetry"), pick("—（等待流量采样）", "— (Awaiting telemetry)"), "map-telemetry__health--muted");
  } else {
    addItem(pick("实时遥测", "Telemetry"), pick("—（当前节点暂不支持）", "— (Unsupported by node)"), "map-telemetry__health--muted");
  }

  if (health) {
    if (health.supported === false) {
      addItem(pick("后端探测", "Backend Probe"), pick("节点暂不支持", "Unsupported"), "map-telemetry__health--muted");
    } else if (health.reachable) {
      const ms = health.latency_ms > 0 ? ` · ${health.latency_ms} ms` : "";
      addItem(pick("后端健康", "Backend"), pick(`可达${ms}`, `Reachable${ms}`), "map-telemetry__health--ok");
    } else {
      addItem(pick("后端健康", "Backend"), pick("不可达", "Unreachable"), "map-telemetry__health--bad");
    }
  }
  return strip;
};

const renderMapping = (mapping) => {
  const cardBusy = busyMappings.get(mapping.id) || null;
  const card = document.createElement("article");
  card.className = "ui-card map-card";
  card.dataset.id = mapping.id;
  if (!mapping.enabled) card.classList.add("map-card--disabled");
  if (cardBusy) card.setAttribute("aria-busy", "true");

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
  featureBadges(mapping).forEach((b) => badges.append(b));
  identity.append(title, badges);
  if (mapping.note) {
    const noteNode = document.createElement("p");
    noteNode.className = "map-card__note";
    noteNode.textContent = mapping.note;
    identity.append(noteNode);
  }
  if (mapping.last_error) {
    const error = document.createElement("p");
    error.className = "map-error";
    error.textContent = channelErrorCopy(mapping.last_error);
    error.title = mapping.last_error;
    error.dataset.technical = mapping.last_error;
    identity.append(error);
  }

  // Keep Edit first so keyboard/automation flows find Edit as the primary card action.
  const actions = document.createElement("div");
  actions.className = "map-actions";
  const editButton = actionButton(
    pick("编辑", "Edit"),
    "ui-btn--ghost",
    () => openForm(mapping, editButton),
    { disabled: !canWrite || Boolean(cardBusy), title: !canWrite ? pick("当前账号没有写权限", "Read-only access") : "" },
  );
  const probeButton = actionButton(
    cardBusy && cardBusy.action === "probe" ? cardBusy.label : pick("检测", "Probe"),
    "ui-btn--ghost",
    () => void runMappingProbe(mapping),
    {
      writeAction: false,
      disabled: !mapping.enabled || Boolean(cardBusy),
      busy: Boolean(cardBusy && cardBusy.action === "probe"),
      title: !mapping.enabled ? pick("映射已停用", "Mapping is disabled") : pick("检测出口到后端的连通性", "Probe backend reachability from exit node"),
    },
  );
  const cloneButton = actionButton(
    pick("克隆", "Clone"),
    "ui-btn--ghost",
    () => openForm(mapping, cloneButton, { clone: true }),
    { disabled: !canWrite || Boolean(cardBusy), title: !canWrite ? pick("当前账号没有写权限", "Read-only access") : "" },
  );
  const toggleButton = actionButton(
    cardBusy && cardBusy.action === "toggle" ? cardBusy.label : (mapping.enabled ? pick("停用", "Disable") : pick("启用", "Enable")),
    mapping.enabled ? "ui-btn--danger-soft" : "ui-btn--ghost",
    () => void runMappingToggle(mapping),
    {
      disabled: !canWrite || Boolean(cardBusy),
      busy: Boolean(cardBusy && cardBusy.action === "toggle"),
      title: !canWrite ? pick("当前账号没有写权限", "Read-only access") : "",
    },
  );
  const deleteButton = actionButton(
    cardBusy && cardBusy.action === "delete" ? cardBusy.label : pick("删除", "Delete"),
    "ui-btn--danger-soft",
    () => void runMappingDelete(mapping),
    {
      disabled: !canWrite || Boolean(cardBusy),
      busy: Boolean(cardBusy && cardBusy.action === "delete"),
      title: !canWrite ? pick("当前账号没有写权限", "Read-only access") : "",
    },
  );
  actions.append(editButton, probeButton, cloneButton, toggleButton, deleteButton);
  head.append(identity, actions);
  card.append(head);

  card.append(buildTelemetryStrip(mapping));

  const entry = agentIdentity(mapping.entry_agent_id);
  const exit = agentIdentity(mapping.exit_agent_id);
  const routeHeading = document.createElement("p");
  routeHeading.className = "map-route-heading";
  routeHeading.textContent = pick("流量路径", "Traffic Path");
  const route = document.createElement("div");
  route.className = "map-route";
  const listenAddress = formatListenAddr(mapping.listen_host, mapping.listen_port);
  const copyEntryBtn = document.createElement("button");
  copyEntryBtn.type = "button";
  copyEntryBtn.className = "ui-btn ui-btn--ghost ui-btn--sm map-copy-inline";
  copyEntryBtn.textContent = pick("复制入口", "Copy Entry");
  copyEntryBtn.addEventListener("click", () => void copyWithFeedback(listenAddress, pick("公网入口", "entry address")));

  const entryMeta = pick(`${String(mapping.protocol || "").toUpperCase()} ${listenAddress} · 客户端连接此处`, `${String(mapping.protocol || "").toUpperCase()} ${listenAddress} · Clients connect here`);
  const backendList = Array.isArray(mapping.backends) && mapping.backends.length > 0
    ? mapping.backends
    : [{ host: mapping.backend_host, port: mapping.backend_port }];
  const backendPrimary = `${backendList[0].host}:${backendList[0].port}`;
  const backendMeta = backendList.length > 1
    ? pick(`${backendPrimary} 等 ${backendList.length} 个目标 · 由出口节点访问`, `${backendPrimary} + ${backendList.length - 1} backup(s) · Dialed by exit node`)
    : pick(`${backendPrimary} · 由出口节点访问`, `${backendPrimary} · Dialed by exit node`);

  const exitStage = routeStage(pick("出口与内网服务", "Exit & Private Service"), exit.displayName, backendMeta);
  if (backendList.length > 1) {
    const ol = document.createElement("ol");
    ol.className = "map-route-backends";
    backendList.forEach((b, i) => {
      const li = document.createElement("li");
      li.className = "ui-mono";
      li.textContent = `${i === 0 ? pick("主", "Primary") : pick(`备${i}`, `Backup ${i}`)}: ${b.host}:${b.port}`;
      ol.append(li);
    });
    exitStage.append(ol);
  }

  route.append(
    routeStage(pick("公网入口", "Public Entry"), entry.displayName, entryMeta, copyEntryBtn),
    routeConnector(),
    relayRoute(mapping.relay_chain),
    routeConnector(),
    exitStage,
  );
  const technical = document.createElement("details");
  technical.className = "map-technical";
  const technicalSummary = document.createElement("summary");
  technicalSummary.className = "ui-help-text";
  technicalSummary.textContent = pick("技术标识", "Technical IDs");
  const technicalRow = document.createElement("div");
  technicalRow.className = "map-technical__row";
  const technicalIDs = document.createElement("p");
  technicalIDs.className = "ui-mono";
  technicalIDs.textContent = pick(
    `入口节点 ID ${entry.id} · 出口节点 ID ${exit.id} · 映射 ID ${mapping.id}`,
    `Entry ID ${entry.id} · Exit ID ${exit.id} · Mapping ID ${mapping.id}`
  );
  const copyIDBtn = document.createElement("button");
  copyIDBtn.type = "button";
  copyIDBtn.className = "ui-btn ui-btn--ghost ui-btn--sm map-copy-inline";
  copyIDBtn.textContent = pick("复制 ID", "Copy ID");
  copyIDBtn.addEventListener("click", () => void copyWithFeedback(mapping.id, pick("映射 ID", "mapping ID")));
  technicalRow.append(technicalIDs, copyIDBtn);
  technical.append(technicalSummary, technicalRow);
  card.append(routeHeading, route, technical);
  return card;
};

const renderTableRow = (mapping) => {
  const rowBusy = busyMappings.get(mapping.id) || null;
  const tr = document.createElement("tr");
  tr.dataset.id = mapping.id;
  if (rowBusy) tr.setAttribute("aria-busy", "true");

  // Col 1: Name & features
  const tdName = document.createElement("td");
  const nameBox = document.createElement("div");
  nameBox.className = "map-table__name";
  const titleEl = document.createElement("span");
  titleEl.className = "map-table__title";
  titleEl.textContent = mappingTitle(mapping);
  const subBadges = document.createElement("div");
  subBadges.className = "map-badges";
  const protoBadge = badge(String(mapping.protocol || "").toUpperCase());
  protoBadge.classList.add("map-protocol");
  subBadges.append(protoBadge);
  featureBadges(mapping).slice(0, 4).forEach((b) => subBadges.append(b));
  nameBox.append(titleEl, subBadges);
  tdName.append(nameBox);

  // Col 2: Public entry + copy
  const tdEntry = document.createElement("td");
  const entryBox = document.createElement("div");
  entryBox.className = "map-table__entry";
  const listenAddr = formatListenAddr(mapping.listen_host, mapping.listen_port);
  const entryRow = document.createElement("div");
  entryRow.className = "map-table__entry-row";
  const entryCode = document.createElement("code");
  entryCode.className = "ui-mono";
  entryCode.textContent = listenAddr;
  const copyBtn = document.createElement("button");
  copyBtn.type = "button";
  copyBtn.className = "ui-btn ui-btn--ghost ui-btn--sm map-copy-inline";
  copyBtn.textContent = pick("复制", "Copy");
  copyBtn.addEventListener("click", () => void copyWithFeedback(listenAddr, pick("公网入口", "entry address")));
  entryRow.append(entryCode, copyBtn);
  const entrySub = document.createElement("span");
  entrySub.className = "map-table__sub";
  entrySub.textContent = agentIdentity(mapping.entry_agent_id).displayName;
  entryBox.append(entryRow, entrySub);
  tdEntry.append(entryBox);

  // Col 3: Route path
  const tdRoute = document.createElement("td");
  const hops = Array.isArray(mapping.relay_chain) ? mapping.relay_chain.length : 0;
  tdRoute.textContent = hops
    ? pick(`${agentIdentity(mapping.entry_agent_id).displayName} → ${hops} 跳 → ${agentIdentity(mapping.exit_agent_id).displayName}`,
      `${agentIdentity(mapping.entry_agent_id).displayName} → ${hops} hop${hops === 1 ? "" : "s"} → ${agentIdentity(mapping.exit_agent_id).displayName}`)
    : `${agentIdentity(mapping.entry_agent_id).displayName} → ${agentIdentity(mapping.exit_agent_id).displayName}`;

  // Col 4: Backend & health
  const tdBackend = document.createElement("td");
  const backBox = document.createElement("div");
  backBox.className = "map-table__backend";
  const backends = Array.isArray(mapping.backends) && mapping.backends.length > 0
    ? mapping.backends
    : [{ host: mapping.backend_host, port: mapping.backend_port }];
  const backCode = document.createElement("code");
  backCode.className = "ui-mono";
  backCode.textContent = backends.length > 1
    ? `${backends[0].host}:${backends[0].port} (+${backends.length - 1})`
    : `${backends[0].host}:${backends[0].port}`;
  backBox.append(backCode);
  const health = effectiveHealth(mapping);
  if (health) {
    const hSub = document.createElement("span");
    hSub.className = `map-table__sub ${health.supported === false ? "" : (health.reachable ? "map-telemetry__health--ok" : "map-telemetry__health--bad")}`;
    hSub.textContent = health.supported === false
      ? pick("探测不支持", "Probe unsupported")
      : (health.reachable ? pick(`可达 ${health.latency_ms || 0}ms`, `OK ${health.latency_ms || 0}ms`) : pick("不可达", "Unreachable"));
    backBox.append(hSub);
  }
  tdBackend.append(backBox);

  // Col 5: Metrics
  const tdMetrics = document.createElement("td");
  const metricBox = document.createElement("div");
  metricBox.className = "map-table__metrics";
  const tel = mapping.telemetry || null;
  if (tel) {
    const line1 = document.createElement("span");
    line1.textContent = pick(`${tel.active_connections ?? 0} 连接 · ${tel.rtt_ms > 0 ? `${tel.rtt_ms}ms` : "—"}`, `${tel.active_connections ?? 0} conns · ${tel.rtt_ms > 0 ? `${tel.rtt_ms}ms` : "—"}`);
    const line2 = document.createElement("span");
    line2.className = "map-table__sub";
    line2.textContent = `↓ ${formatBytes(tel.bytes_in || 0)} / ↑ ${formatBytes(tel.bytes_out || 0)}`;
    metricBox.append(line1, line2);
  } else {
    const dash = document.createElement("span");
    dash.className = "map-table__sub";
    dash.textContent = "—";
    metricBox.append(dash);
  }
  tdMetrics.append(metricBox);

  // Col 6: Status
  const tdStatus = document.createElement("td");
  const stBox = document.createElement("div");
  stBox.className = "map-badges";
  stBox.append(channelBadge(mapping));
  stBox.append(badge(mapping.enabled ? pick("已启用", "Enabled") : pick("已停用", "Disabled"), mapping.enabled ? "success" : ""));
  tdStatus.append(stBox);

  // Col 7: Actions
  const tdActions = document.createElement("td");
  const actBox = document.createElement("div");
  actBox.className = "map-table__actions";
  const editBtn = actionButton(pick("编辑", "Edit"), "ui-btn--ghost", () => openForm(mapping, editBtn), { disabled: !canWrite || Boolean(rowBusy) });
  const probeBtn = actionButton(rowBusy && rowBusy.action === "probe" ? rowBusy.label : pick("检测", "Probe"), "ui-btn--ghost", () => void runMappingProbe(mapping), { writeAction: false, disabled: !mapping.enabled || Boolean(rowBusy) });
  const cloneBtn = actionButton(pick("克隆", "Clone"), "ui-btn--ghost", () => openForm(mapping, cloneBtn, { clone: true }), { disabled: !canWrite || Boolean(rowBusy) });
  const toggleBtn = actionButton(
    rowBusy && rowBusy.action === "toggle" ? rowBusy.label : (mapping.enabled ? pick("停用", "Disable") : pick("启用", "Enable")),
    mapping.enabled ? "ui-btn--danger-soft" : "ui-btn--ghost",
    () => void runMappingToggle(mapping),
    { disabled: !canWrite || Boolean(rowBusy) },
  );
  const delBtn = actionButton(rowBusy && rowBusy.action === "delete" ? rowBusy.label : pick("删除", "Delete"), "ui-btn--danger-soft", () => void runMappingDelete(mapping), { disabled: !canWrite || Boolean(rowBusy) });
  actBox.append(editBtn, probeBtn, cloneBtn, toggleBtn, delBtn);
  tdActions.append(actBox);

  tr.append(tdName, tdEntry, tdRoute, tdBackend, tdMetrics, tdStatus, tdActions);
  return tr;
};

const renderKPI = (list) => {
  const total = list.length;
  const enabledCount = list.filter((m) => m.enabled).length;
  const disabledCount = total - enabledCount;
  const onlineCount = list.filter((m) => m.channel_state === "online").length;
  const issueCount = total - onlineCount;

  if (kpiTotal) kpiTotal.textContent = String(total);
  if (kpiTotalSub) {
    kpiTotalSub.textContent = pick(`已启用 ${enabledCount} · 已停用 ${disabledCount}`, `${enabledCount} enabled · ${disabledCount} disabled`);
  }
  if (kpiOnline) kpiOnline.textContent = String(onlineCount);
  if (kpiOnlineSub) {
    kpiOnlineSub.textContent = pick(`离线/未知 ${issueCount}`, `${issueCount} offline/unknown`);
  }

  let hasTelemetry = false;
  let totalConns = 0;
  let totalIn = 0;
  let totalOut = 0;
  list.forEach((m) => {
    if (m.telemetry) {
      hasTelemetry = true;
      totalConns += Number(m.telemetry.active_connections || 0);
      totalIn += Number(m.telemetry.bytes_in || 0);
      totalOut += Number(m.telemetry.bytes_out || 0);
    }
  });

  const unknownCount = list.filter((m) => m.enabled && m.channel_state === "unknown").length;
  const anyOnlineSupportsTelemetry = list.some((m) => m.channel_state === "online" && m.capabilities && m.capabilities.telemetry === true);

  if (hasTelemetry) {
    if (kpiConns) kpiConns.textContent = String(totalConns);
    if (kpiConnsSub) kpiConnsSub.textContent = pick("来自在线反向通道实时聚合", "Aggregated from active tunnels");
    if (kpiTraffic) kpiTraffic.textContent = formatBytes(totalIn + totalOut);
    if (kpiTrafficSub) kpiTrafficSub.textContent = `↓ ${formatBytes(totalIn)} / ↑ ${formatBytes(totalOut)}`;
  } else {
    if (kpiConns) kpiConns.textContent = "—";
    if (kpiTraffic) kpiTraffic.textContent = "—";
    if (total === 0 || enabledCount === 0) {
      if (kpiConnsSub) kpiConnsSub.textContent = pick("暂无运行中映射", "No active mappings");
      if (kpiTrafficSub) kpiTrafficSub.textContent = pick("暂无流量数据", "No traffic yet");
    } else if (onlineCount === 0 && unknownCount > 0) {
      if (kpiConnsSub) kpiConnsSub.textContent = pick("通道状态查询超时或暂不可用", "Channel status unavailable");
      if (kpiTrafficSub) kpiTrafficSub.textContent = pick("通道状态暂不可用", "Channel status unavailable");
    } else if (onlineCount === 0) {
      if (kpiConnsSub) kpiConnsSub.textContent = pick("暂无在线通道", "No online channels");
      if (kpiTrafficSub) kpiTrafficSub.textContent = pick("通道离线，暂无流量", "Channel offline");
    } else if (anyOnlineSupportsTelemetry) {
      if (kpiConnsSub) kpiConnsSub.textContent = pick("等待通道流量采样", "Awaiting telemetry");
      if (kpiTrafficSub) kpiTrafficSub.textContent = pick("等待流量数据", "Awaiting traffic metrics");
    } else {
      if (kpiConnsSub) kpiConnsSub.textContent = pick("当前节点版本暂不支持指标", "Metrics unavailable on current node");
      if (kpiTrafficSub) kpiTrafficSub.textContent = pick("当前节点版本暂不支持流量统计", "Traffic metrics unavailable on current node");
    }
  }
};

const filteredAndSortedMappings = (list) => {
  const q = filterState.query.trim().toLowerCase();
  let result = list.filter((m) => {
    if (filterState.protocol && m.protocol !== filterState.protocol) return false;
    if (filterState.enabled === "enabled" && !m.enabled) return false;
    if (filterState.enabled === "disabled" && m.enabled) return false;
    if (filterState.channel && m.channel_state !== filterState.channel) return false;
    if (q) {
      const entryName = agentIdentity(m.entry_agent_id).displayName;
      const exitName = agentIdentity(m.exit_agent_id).displayName;
      const backendsText = Array.isArray(m.backends)
        ? m.backends.map((b) => `${b.host}:${b.port}`).join(" ")
        : "";
      const haystack = [
        m.id, m.name, m.entry_agent_id, m.exit_agent_id, entryName, exitName,
        m.protocol, m.listen_host, m.listen_port, m.backend_host, m.backend_port,
        backendsText, m.note, (m.tags || []).join(" "), (m.sni_hosts || []).join(" "),
      ].filter(Boolean).join(" ").toLowerCase();
      if (!haystack.includes(q)) return false;
    }
    return true;
  });

  if (filterState.sort === "name") {
    result = result.slice().sort((a, b) => mappingTitle(a).localeCompare(mappingTitle(b), isEn() ? "en" : "zh"));
  } else if (filterState.sort === "port") {
    result = result.slice().sort((a, b) => (Number(a.listen_port) || 0) - (Number(b.listen_port) || 0));
  } else if (filterState.sort === "conns") {
    result = result.slice().sort((a, b) => Number(b.telemetry?.active_connections || 0) - Number(a.telemetry?.active_connections || 0));
  } else if (filterState.sort === "traffic") {
    result = result.slice().sort((a, b) =>
      (Number(b.telemetry?.bytes_in || 0) + Number(b.telemetry?.bytes_out || 0)) -
      (Number(a.telemetry?.bytes_in || 0) + Number(a.telemetry?.bytes_out || 0)),
    );
  }
  return result;
};

const syncViewButtons = () => {
  if (viewCardBtn) viewCardBtn.setAttribute("aria-pressed", viewMode === "card" ? "true" : "false");
  if (viewTableBtn) viewTableBtn.setAttribute("aria-pressed", viewMode === "table" ? "true" : "false");
};

const renderMappings = (mappings) => {
  const list = Array.isArray(mappings) ? mappings : [];
  mappingsCache = list;
  renderKPI(list);
  syncViewButtons();

  if (controlsNode) controlsNode.hidden = list.length === 0;
  if (emptyNode) emptyNode.hidden = list.length > 0;

  const visible = filteredAndSortedMappings(list);
  const filteredEmpty = list.length > 0 && visible.length === 0;
  if (filterEmptyNode) filterEmptyNode.hidden = !filteredEmpty;

  if (viewMode === "table") {
    if (listNode) {
      listNode.hidden = true;
      listNode.replaceChildren();
    }
    if (tableWrapNode) tableWrapNode.hidden = visible.length === 0;
    if (tableBodyNode) tableBodyNode.replaceChildren(...visible.map(renderTableRow));
  } else {
    if (tableWrapNode) tableWrapNode.hidden = true;
    if (tableBodyNode) tableBodyNode.replaceChildren();
    if (listNode) {
      listNode.hidden = visible.length === 0;
      listNode.replaceChildren(...visible.map(renderMapping));
    }
  }

  if (countNode) {
    countNode.hidden = list.length === 0;
    if (visible.length !== list.length) {
      countNode.textContent = pick(`显示 ${visible.length} / ${list.length} 条映射`, `Showing ${visible.length} / ${list.length} mappings`);
    } else {
      countNode.textContent = pick(`${list.length} 条映射`, `${list.length} mapping${list.length === 1 ? "" : "s"}`);
    }
  }
};

const syncHeaderControls = () => {
  if (pollToggleBtn) {
    pollToggleBtn.setAttribute("aria-pressed", autoPollEnabled ? "true" : "false");
    pollToggleBtn.textContent = autoPollEnabled
      ? pick("自动刷新：开", "Auto Refresh: On")
      : pick("自动刷新：关", "Auto Refresh: Off");
  }
  if (refreshBtn && !manualRefreshing) {
    refreshBtn.textContent = pick("立即刷新", "Refresh");
  }
  if (readonlyBadge) {
    readonlyBadge.hidden = canWrite;
  }
  if (freshnessNode) {
    freshnessNode.textContent = lastRefreshedAt
      ? pick(`更新于 ${formatClock(lastRefreshedAt)}`, `Updated ${formatClock(lastRefreshedAt)}`)
      : "";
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
  syncHeaderControls();
  if (workspaceNode) {
    workspaceNode.querySelectorAll("[data-write-action]").forEach((node) => {
      if (!canWrite) {
        node.disabled = true;
        node.title = pick("当前账号没有写权限", "Read-only access");
      }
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
  lastRefreshedAt = Date.now();
  renderMappings(payload.mappings);
  applyAccess(payload.access);
  syncHeaderControls();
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
  lastRefreshedAt = Date.now();
  renderMappings(payload.mappings);
  applyAccess(payload.access);
  syncHeaderControls();
};

const stopPolling = () => {
  if (pollTimer !== null) {
    window.clearInterval(pollTimer);
    pollTimer = null;
  }
};

const startPolling = () => {
  stopPolling();
  if (!autoPollEnabled) return;
  pollTimer = window.setInterval(async () => {
    if (!autoPollEnabled || document.hidden || pollInFlight || (mappingDialog && mappingDialog.open)) return;
    if (workspaceNode && workspaceNode.hidden) return;
    pollInFlight = true;
    try {
      await refresh(false);
    } catch (_error) {
      // Background polling degrades silently; manual refresh surfaces full error.
    } finally {
      pollInFlight = false;
    }
  }, pollIntervalMS);
};

document.addEventListener("visibilitychange", () => {
  if (document.hidden) {
    stopPolling();
  } else if (autoPollEnabled) {
    startPolling();
  }
});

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
    if (pendingConfirm && !confirmDialog.open) settleConfirm(false);
  });
}

if (mappingDialog) {
  mappingDialog.addEventListener("cancel", (event) => {
    event.preventDefault();
    void requestFormClose();
  });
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

if (refreshBtn) {
  refreshBtn.addEventListener("click", async () => {
    if (manualRefreshing) return;
    manualRefreshing = true;
    refreshBtn.disabled = true;
    refreshBtn.setAttribute("aria-busy", "true");
    refreshBtn.textContent = pick("刷新中…", "Refreshing...");
    const recovering = Boolean(workspaceNode && workspaceNode.hidden);
    if (recovering) {
      if (unavailableNode) unavailableNode.hidden = true;
      if (deniedNode) deniedNode.hidden = true;
      if (loadingNode) loadingNode.hidden = false;
    }
    try {
      await refresh(true);
      if (loadingNode) loadingNode.hidden = true;
      if (unavailableNode) unavailableNode.hidden = true;
      if (deniedNode) deniedNode.hidden = true;
      if (workspaceNode) workspaceNode.hidden = false;
      if (recovering) startPolling();
      showStatus(pick("映射列表已刷新。", "Mappings refreshed."), false);
    } catch (error) {
      if (loadingNode) loadingNode.hidden = true;
      if (recovering) {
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
      showStatus(errorCopy(error), true);
    } finally {
      manualRefreshing = false;
      refreshBtn.disabled = false;
      refreshBtn.removeAttribute("aria-busy");
      syncHeaderControls();
    }
  });
}

if (pollToggleBtn) {
  pollToggleBtn.addEventListener("click", () => {
    autoPollEnabled = !autoPollEnabled;
    syncHeaderControls();
    if (autoPollEnabled) startPolling();
    else stopPolling();
  });
}

if (viewCardBtn) {
  viewCardBtn.addEventListener("click", () => {
    viewMode = "card";
    renderMappings(mappingsCache);
  });
}

if (viewTableBtn) {
  viewTableBtn.addEventListener("click", () => {
    viewMode = "table";
    renderMappings(mappingsCache);
  });
}

if (searchInput) {
  searchInput.addEventListener("input", () => {
    filterState.query = searchInput.value;
    renderMappings(mappingsCache);
  });
}
if (filterProtocol) {
  filterProtocol.addEventListener("change", () => {
    filterState.protocol = filterProtocol.value;
    renderMappings(mappingsCache);
  });
}
if (filterEnabled) {
  filterEnabled.addEventListener("change", () => {
    filterState.enabled = filterEnabled.value;
    renderMappings(mappingsCache);
  });
}
if (filterChannel) {
  filterChannel.addEventListener("change", () => {
    filterState.channel = filterChannel.value;
    renderMappings(mappingsCache);
  });
}
if (filterSort) {
  filterSort.addEventListener("change", () => {
    filterState.sort = filterSort.value;
    renderMappings(mappingsCache);
  });
}
if (filterResetBtn) {
  filterResetBtn.addEventListener("click", () => {
    filterState.query = "";
    filterState.protocol = "";
    filterState.enabled = "";
    filterState.channel = "";
    filterState.sort = "default";
    if (searchInput) searchInput.value = "";
    if (filterProtocol) filterProtocol.value = "";
    if (filterEnabled) filterEnabled.value = "";
    if (filterChannel) filterChannel.value = "";
    if (filterSort) filterSort.value = "default";
    renderMappings(mappingsCache);
  });
}

wizardStepNodes.forEach((node) => {
  const btn = node.querySelector("[data-step-jump]");
  if (!btn) return;
  btn.addEventListener("click", () => jumpToStep(Number(btn.dataset.stepJump)));
});

if (formCancel) formCancel.addEventListener("click", () => void requestFormClose());
if (formClose) formClose.addEventListener("click", () => void requestFormClose());
if (wizardNext) wizardNext.addEventListener("click", goNext);
if (wizardBack) wizardBack.addEventListener("click", goBack);
if (fieldNodes.protocol) fieldNodes.protocol.addEventListener("change", syncSNIControls);

if (relayAdd) {
  relayAdd.addEventListener("click", () => {
    if (formBusy || !catalogReady) return;
    addRelayHop("");
  });
}

if (backendAddBtn) {
  backendAddBtn.addEventListener("click", () => {
    if (formBusy) return;
    addExtraBackend("", "");
  });
}

if (formNode) {
  // Prevent Enter in Step 1/2 inputs from prematurely submitting the whole form.
  formNode.addEventListener("keydown", (event) => {
    if (event.key !== "Enter") return;
    const target = event.target;
    if (!target || target.tagName === "TEXTAREA" || target.tagName === "BUTTON") return;
    if (target.closest && target.closest(".agent-search-select__dropdown")) return;
    if (wizardStep < totalSteps) {
      event.preventDefault();
      goNext();
    }
  });

  formNode.addEventListener("submit", async (event) => {
    event.preventDefault();
    if (formBusy || !canWrite) return;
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
    setFormBusy(true, updating ? pick("保存中…", "Saving...") : pick("创建中…", "Creating..."));
    try {
      if (updating) {
        await postAction({ id: editingID }, "update", mapping);
      } else {
        const payload = await pluginJSON("api/mappings", { method: "POST", body: JSON.stringify(mapping) });
        lastRefreshedAt = Date.now();
        renderMappings(payload.mappings);
        applyAccess(payload.access);
        syncHeaderControls();
      }
      formBaseline = null;
      closeForm();
      showStatus(updating ? pick("已保存映射。", "Mapping saved.") : pick("已创建映射。", "Mapping created."), false);
    } catch (error) {
      if (error && error.denied) setWriteAllowed(false);
      showWizardError(errorCopy(error));
      console.error("[reverse-l4] submit failed", error);
    } finally {
      setFormBusy(false);
    }
  });
}

window.addEventListener("beforeunload", (event) => {
  if (!isFormDirty()) return;
  event.preventDefault();
  event.returnValue = "";
});

const initialLoad = async () => {
  if (unavailableNode) unavailableNode.hidden = true;
  if (deniedNode) deniedNode.hidden = true;
  if (loadingNode) loadingNode.hidden = false;
  try {
    await refresh(true);
    if (loadingNode) loadingNode.hidden = true;
    if (workspaceNode) workspaceNode.hidden = false;
    startPolling();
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
};

if (retryLoadBtn) {
  retryLoadBtn.addEventListener("click", () => void initialLoad());
}

void initialLoad();

syncAddrNote();
syncHeaderControls();
if (i18n && typeof i18n.onChange === "function") {
  i18n.onChange(() => {
    syncAddrNote();
    syncHeaderControls();
    entryPicker.refresh();
    exitPicker.refresh();
    listenerPickers.forEach((picker) => picker.refresh());
    relabelRelayHops();
    relabelExtraBackends();
    renderMappings(mappingsCache);
    syncOpenDialogCopy();
  });
}
