if (window.NREUI && window.NREUI.i18n && typeof window.NREUI.i18n.registerPhrases === "function") {
  const translatePart = (part, whole) => {
    const trimmed = String(part || "").trim();
    if (!trimmed || trimmed === whole) return trimmed;
    return window.NREUI.i18n.translatePhrase(trimmed);
  };
  window.NREUI.i18n.registerPhrases({
    exact: {
      "Web 防火墙": "Web Application Firewall",
      "安全 / 请求防护": "Security / Request Protection",
      "先看当前节点的防护缺口和三个关键指标，再处理需要关注的问题、检查检测能力与最近事件。": "Review protection gaps and key metrics for this node first, then address findings, inspect detection rules, and check recent events.",
      "节点": "Node",
      "正在加载防护状态…": "Loading protection status...",
      "暂时无法加载 Web 防火墙": "Unable to load Web Application Firewall",
      "页面没有拿到防护状态。请检查网络与宿主连接后重试。": "Could not load protection status. Check network and host connectivity, then retry.",
      "重新加载": "Reload",
      "无权管理 Web 防火墙": "Access denied to Web Application Firewall",
      "当前账号没有该节点的防火墙管理权限。请确认节点归属，或联系管理员开通权限后重试。": "Your account does not have permission to manage WAF on this node. Verify node ownership or contact an administrator.",
      "重新检查权限": "Recheck Permissions",
      "未选择节点": "No node selected",
      "请先选择一台已安装 Web 防火墙的节点，再查看该节点上已挂载的 HTTP 入口。": "Select a node with WAF installed to view its attached HTTP entry points.",
      "防护执行面暂时不可用": "Protection runtime temporarily unavailable",
      "管理页已打开，但还不能列出或改动 HTTP 入口防护。刷新本页，或确认该节点上的策略面已投影。": "The management page opened, but HTTP entry protection cannot be listed or modified yet. Refresh or verify the node's policy runtime.",
      "防护概览": "Overview",
      "安全事件": "Security Events",
      "防护策略": "Policies",
      "防护范围": "Scope",
      "刷新数据": "Refresh",
      "正在刷新…": "Refreshing...",
      "当前节点 · 基础请求防护": "Current Node · Basic Request Protection",
      "正在确认防护配置": "Checking protection configuration",
      "检查防护范围": "Review Scope",
      "查看近期事件": "View Recent Events",
      "有防护缺口": "Protection Gaps",
      "观察模式为主": "Detect-Only Active",
      "拦截已启用": "Blocking Active",
      "无可用入口": "No Active Entries",
      "入口防护覆盖分布": "Entry protection coverage distribution",
      "命中并拦截": "Matched & Blocked",
      "请求已被 WAF 拒绝 · 查看事件": "Requests blocked by WAF · View events",
      "仅检测命中": "Detect-Only Hits",
      "记录命中，仍然放行 · 查看事件": "Logged and allowed · View events",
      "检查未完成": "Incomplete Inspection",
      "请求体或来源未完整检查 · 排查原因": "Body or source not fully inspected · Investigate",
      "需要关注": "Needs Attention",
      "先解决影响防护效果的问题。": "Resolve issues affecting protection coverage first.",
      "当前检测能力": "Active Detection Capabilities",
      "内置基础特征与自定义规则共同检查请求。": "Built-in baseline signatures and custom rules inspect incoming requests together.",
      "查看防护策略": "View Policies",
      "最近安全事件": "Recent Security Events",
      "从处理结果追溯命中规则，定位误报。": "Trace matched rules from dispositions to identify false positives.",
      "查看全部事件": "View All Events",
      "查看命中与跳过事件，区分已拦截、仅检测和未完成检查。": "Inspect matched and skipped events across blocked, detect-only, and incomplete outcomes.",
      "搜索安全事件": "Search security events",
      "搜索站点、路径或规则 ID": "Search site, path, or rule ID",
      "请求路径": "Request Path",
      "按路径筛选，如 /api/": "Filter by path, e.g. /api/",
      "时间范围": "Time Range",
      "全部时间": "All Time",
      "最近 1 小时": "Last 1 hour",
      "最近 24 小时": "Last 24 hours",
      "最近 7 天": "Last 7 days",
      "处理结果": "Disposition",
      "全部结果": "All Outcomes",
      "已拦截": "Blocked",
      "仅检测": "Detect Only",
      "查询": "Search",
      "暂无可用的事件记录": "No event records available",
      "宿主当前未返回相关记录，不能据此判断未发生攻击。": "The host returned no matching records; this does not guarantee no attacks occurred.",
      "宿主当前没有返回相关记录，不能据此判断未发生攻击。": "The host returned no records; this does not guarantee no attacks occurred.",
      "时间": "Time",
      "站点 / 路径": "Site / Path",
      "命中规则 / 原因": "Matched Rule / Reason",
      "操作": "Actions",
      "先了解检测内容，再为业务添加规则或精确排除。": "Understand active signatures before adding custom rules or narrow exclusions.",
      "添加自定义规则": "Add Custom Rule",
      "内置检测": "Built-in Detection",
      "自定义规则": "Custom Rules",
      "排除规则": "Exclusions",
      "自定义规则额度": "Custom Rule Quota",
      "排除规则额度": "Exclusion Rule Quota",
      "基础特征检测：按字面量匹配，不支持完整 CRS、PCRE 或异常评分。命中后的处理方式由入口模式决定。": "Baseline signature matching uses literal checks (not full CRS, PCRE, or anomaly scoring). Entry mode controls whether hits block or observe.",
      "自定义规则作用于当前插件实例的所有节点。添加具体的请求特征，避免过宽匹配。": "Custom rules apply across all nodes in this plugin instance. Use specific literals to avoid overly broad matches.",
      "还没有自定义规则，内置检测仍然生效。": "No custom rules yet; built-in detection remains active.",
      "排除指定规则对某个路径前缀的检查，作用于当前插件实例的所有节点。请从已确认的误报创建排除。": "Exclude a specific rule on a path prefix across all nodes in this plugin instance. Create exclusions from confirmed false positives.",
      "还没有排除规则。可从安全事件详情中定位并处理误报。": "No exclusions yet. Open a security event to create an exclusion for a false positive.",
      "HTTP 入口": "HTTP Entries",
      "按入口设置防护模式，仅影响当前节点。": "Configure protection mode per HTTP entry for this node only.",
      "全部仅检测": "Set All Detect-Only",
      "全部检测并拦截": "Set All Block",
      "搜索 HTTP 入口": "Search HTTP entries",
      "搜索域名、后端或入口 ID": "Search domain, backend, or entry ID",
      "入口防护状态": "Entry Protection Status",
      "全部状态": "All Statuses",
      "检测并拦截": "Detect & Block",
      "需处理": "Needs Action",
      "还没有 HTTP 入口": "No HTTP entries yet",
      "先在节点上添加 HTTP 入口，再回到本页设置防护模式。": "Add an HTTP entry on this node first, then return here to configure protection.",
      "防护状态": "Protection Status",
      "处理方式": "Mode",
      "仅检测和检测并拦截有什么区别？": "What is the difference between Detect Only and Detect & Block?",
      "仅检测（观察中）：": "Detect Only (Observing): ",
      "命中规则后记录并放行。用于上线验证和误报排查，观察中不会阻止攻击。": "Logs matched requests while allowing them through. Ideal for rollout verification and tuning false positives.",
      "检测并拦截：": "Detect & Block: ",
      "拒绝命中规则的请求，正常请求继续通行。完成业务验证后再启用。": "Blocks requests matching rules while normal traffic passes. Enable after validating your workloads.",
      "批量切换只影响当前节点的入口，插件实例默认模式保持不变。": "Bulk mode changes affect only this node's entries; the plugin instance default stays unchanged.",
      "防护规则": "Protection Rule",
      "只支持字面量匹配，不支持正则、CRS 或 PCRE 规则。": "Literal matching only; regex, CRS, and PCRE expressions are not supported.",
      "规则 ID": "Rule ID",
      "使用唯一标识，便于在事件中定位规则。": "Use a unique identifier so the rule is easy to locate in events.",
      "检查目标": "Inspection Target",
      "查询参数": "Query String",
      "请求头": "Request Headers",
      "请求体": "Request Body",
      "匹配内容": "Match Literal",
      "输入 2–64 个字符的字面量。": "Enter a literal string of 2–64 characters.",
      "取消": "Cancel",
      "添加规则": "Add Rule",
      "仅排除指定规则在匹配路径下的检查。": "Excludes only the specified rule on matching request paths.",
      "请选择要排除的内置或自定义规则": "Select a built-in or custom rule to exclude",
      "路径前缀": "Path Prefix",
      "请尽量缩小排除范围，避免放过不相关请求。": "Keep the path prefix as narrow as possible to avoid bypassing unrelated traffic.",
      "添加排除": "Add Exclusion",
      "添加排除规则": "Add Exclusion Rule",
      "请求检查记录": "Request Inspection Record",
      "安全事件详情": "Security Event Details",
      "查看事件发生时间、请求路径与命中规则，确认误报后可直接创建路径排除。": "Inspect timestamp, request path, and matched rule, and create a path exclusion for confirmed false positives.",
      "关闭": "Close",
      "关闭事件详情": "Close event details",
      "查看事件详情": "View event details",
      "为此规则添加排除": "Exclude This Rule",
      "确认操作": "Confirm Action",
      "确认删除": "Confirm Delete",
      "防火墙工作区": "WAF workspace",
      "安全事件列表": "Security event list",
      "安全事件分页": "Security event pagination",
      "规则类型": "Rule type",
      "HTTP 入口防护范围": "HTTP entry protection scope",
      "HTTP 入口分页": "HTTP entry pagination",
      "例如 block-admin": "e.g. block-admin",
      "例如 /private/admin": "e.g. /private/admin",
      "输入内置或自定义规则 ID": "Enter a built-in or custom rule ID",
      "网络连接失败": "Network connection failed",
      "无权管理 Web 防火墙。": "Permission denied to manage WAF.",
      "暂时无法管理 Web 防火墙。": "WAF management is temporarily unavailable.",
      "防护执行面暂时不可用。": "Protection runtime is temporarily unavailable.",
      "Web 防火墙设置无效。": "Invalid WAF settings.",
      "超出自定义规则或排除项上限。": "Custom rule or exclusion limit reached.",
      "HTTP 入口不存在。": "HTTP entry does not exist.",
      "只能切换为观察或拦截。": "Mode can only be switched to observe or deny.",
      "自定义规则无效。": "Invalid custom rule.",
      "自定义规则 ID 已存在。": "Custom rule ID already exists.",
      "排除项无效。": "Invalid exclusion.",
      "请先选择一台节点。": "Please select a node first.",
      "分页或筛选参数无效。": "Invalid pagination or filter parameters.",
      "还没有 HTTP 入口。": "No HTTP entries yet.",
      "节点：选择节点": "Node: Select node",
      "后端 · 未配置": "Backend · Unconfigured",
      "请求失败": "Request failed",
      "刚刚": "just now",
      "搜索节点...": "Search nodes...",
      "搜索节点": "Search nodes",
      "全部": "All",
      "在线": "Online",
      "离线": "Offline",
      "排序:": "Sort:",
      "最近活跃": "Last Seen",
      "名称": "Name",
      "没有匹配的节点": "No matching nodes",
      "暂无已安装 Web 防火墙的节点": "No nodes with WAF installed",
      "选择节点": "Select node",
      "登录状态已失效": "Session expired",
      "当前登录状态已失效或尚未登录。请重新登录宿主，或刷新页面后重试。": "Your session has expired or you are not signed in. Please sign in to the host panel and retry.",
      "无法连接宿主或节点。请检查网络、宿主地址或代理后重试。": "Unable to reach the host or node. Check network, host URL, or proxy and retry.",
      "服务暂时不可用": "Service temporarily unavailable",
      "宿主或防护服务暂时不可用。请稍后重试；若持续失败，请联系管理员。": "Host or WAF service is temporarily unavailable. Please try again later.",
      "页面没有拿到防护状态。请重新加载；若问题持续，请联系管理员。": "Could not fetch protection status. Please reload or contact an administrator.",
      "路径穿越": "Path Traversal",
      "检查目录跳转、敏感文件与编码路径特征。": "Detects directory traversal, sensitive files, and encoded path patterns.",
      "SQL 注入特征": "SQL Injection Signatures",
      "检查查询参数和请求体中的常见注入特征。": "Detects common SQL injection patterns in query parameters and request bodies.",
      "脚本注入特征": "XSS Signatures",
      "检查脚本标签、事件属性等常见 XSS 特征。": "Detects script tags, event handler attributes, and common XSS patterns.",
      "危险请求特征": "Dangerous Request Patterns",
      "检查命令、敏感协议与危险请求头特征。": "Detects command injection, sensitive schemes, and dangerous request headers.",
      "命中检测规则": "Matched detection rule",
      "请求体未完整检查": "Request body not fully inspected",
      "无法确认请求来源": "Unable to verify request source",
      "检查结果详情不可用": "Inspection details unavailable",
      "未提供原因": "No reason provided",
      "入口已停用": "Entry Disabled",
      "防护配置异常": "Config Error",
      "未挂载防护": "Unprotected",
      "上一页": "Previous",
      "下一页": "Next",
      "没有符合条件的入口，请调整查询条件。": "No matching entries. Adjust your search filters.",
      "未命名入口": "Unnamed Entry",
      "未配置": "Unconfigured",
      "入口防护模式": "Entry protection mode",
      "仅拒绝命中 WAF 规则的请求": "Block only requests matching WAF rules",
      "记录命中，不阻断请求": "Log matches without blocking traffic",
      "查看事件": "View Events",
      "未记录": "Not recorded",
      "发生时间": "Timestamp",
      "站点": "Site",
      "未标记": "Unlabeled",
      "未提供": "Not provided",
      "命中规则": "Matched Rule",
      "未命中具体规则": "No specific rule matched",
      "检查说明": "Inspection Notes",
      "来源指纹": "Source Fingerprint",
      "该请求命中检测规则，WAF 已拒绝请求。请结合业务判断是否为误报。": "This request matched a detection rule and was blocked by WAF. Check if it is a false positive.",
      "该请求命中检测规则，但入口处于仅检测模式，请求仍然放行。": "This request matched a detection rule, but the entry is in Detect Only mode so it was allowed.",
      "本次检查未完整完成，不能据此判断请求安全。请先查看检查说明。": "Inspection did not complete; request safety cannot be assumed. Review the inspection notes.",
      "确认属于正常业务请求后，再填写范围尽可能小的路径排除。": "Once confirmed as legitimate traffic, add the narrowest possible path exclusion.",
      "只有命中具体规则的记录才能创建排除": "Exclusions can only be created for events that matched a specific rule.",
      "未标记站点": "Unlabeled Site",
      "检查异常": "Inspection Error",
      "详情": "Details",
      "当前记录中没有符合条件的事件，请调整筛选条件。": "No events match the current filters.",
      "展示宿主策略事件存储返回的近期记录（含发生时间与请求路径），支持按时间、路径与结果筛选。": "Displays recent records from host policy event storage (including timestamp and request path), filterable by time, path, and outcome.",
      "改动尚未保存": "Unsaved changes",
      "表单里有未保存的规则内容。丢弃后这些输入会被清空，规则不会被添加。": "This form has unsaved rule input. Discarding will clear the form without adding the rule.",
      "丢弃修改": "Discard changes",
      "该规则 ID 已存在，请换一个唯一标识。": "This rule ID already exists. Choose a unique identifier.",
      "规则 ID 需以小写字母开头，只能包含小写字母、数字和连字符，最长 32 个字符。": "Rule ID must start with a lowercase letter and contain only lowercase letters, digits, and hyphens (max 32 chars).",
      "请选择有效的检查目标。": "Select a valid inspection target.",
      "匹配内容需为 2–64 个可打印 ASCII 字符。": "Match literal must be 2–64 printable ASCII characters.",
      "路径前缀需为 1–96 个可打印 ASCII 字符。": "Path prefix must be 1–96 printable ASCII characters.",
      "路径前缀需以 / 开头，例如 /api/health。": "Path prefix must start with /, e.g. /api/health.",
      "找不到该规则 ID，请从内置检测或自定义规则中选择。": "Rule ID not found. Pick an existing built-in or custom rule.",
      "删除自定义规则": "Delete Custom Rule",
      "删除排除规则": "Delete Exclusion Rule",
      "已删除规则及其关联排除。": "Rule and associated exclusions deleted.",
      "已删除排除，恢复路径检查。": "Exclusion deleted; path inspection restored.",
      "排除路径前缀": "Excluded Path Prefix",
      "删除": "Delete",
      "删除规则及其关联排除": "Delete rule and its exclusions",
      "删除后恢复对此路径的检查": "Deleting restores inspection on this path",
      "防护已启用，仍有入口处于仅检测": "Protection active, with entries still in Detect Only mode",
      "当前节点已配置请求拦截": "Request blocking is configured on this node",
      "当前节点还没有可用的防护入口": "No protectable HTTP entries on this node yet",
      "统计仅基于宿主返回的近期记录，可能不完整；现有接口不提供采集健康状态。": "Counts reflect recent records returned by the host and may be incomplete.",
      "这些入口的请求没有经过 Web 防火墙检查。先到防护范围确认挂载。": "Traffic on these entries is not inspected by WAF. Check Scope to attach protection.",
      "检查入口": "Review Entries",
      "停用的入口不再接受检查；确认后重新启用或删除入口。": "Disabled entries are not inspected; re-enable or remove them if no longer needed.",
      "检查范围": "Check Scope",
      "先检查误报；确认业务正常后启用拦截。": "Review false positives first, then switch to Detect & Block once verified.",
      "检查模式": "Review Mode",
      "检测结果尚不能完整确认": "Inspection results incomplete",
      "存在未完成的请求检查": "Incomplete request inspections detected",
      "请求体截断或来源无法验证，都需要进一步排查。": "Truncated request bodies or unverified client sources require investigation.",
      "调查原因": "Investigate",
      "当前没有待处理的配置问题": "No pending configuration issues",
      "请持续查看安全事件，留意误报和检查失败。": "Keep monitoring security events for false positives or inspection errors.",
      "宿主事件记录暂时不可用。": "Host event records are temporarily unavailable.",
      "切换节点会关闭规则表单。丢弃后已填写的内容会被清空，规则不会被添加。": "Switching nodes will close the rule form and discard unsaved inputs.",
      "丢弃并切换": "Discard & Switch",
      "切换为检测并拦截": "Switch to Detect & Block",
      "将把当前节点的已挂载入口切为检测并拦截：命中规则的请求会立即被拒绝，可随时切回仅检测。": "All attached entries on this node will switch to Detect & Block: matching requests will be blocked immediately, and you can switch back to Detect Only anytime.",
      "确认切换": "Confirm Switch",
      "已更新当前节点的入口模式。": "Updated entry protection modes for this node.",
      "规则已添加。": "Rule added.",
      "观察中": "Observing",
      "检查入口 →": "Review Entries →",
      "检查模式 →": "Review Mode →",
      "检查范围 →": "Review Scope →",
      "调查原因 →": "Investigate →",
      "查看事件 →": "View Events →",
      "该入口尚未挂上 Web 防火墙。": "WAF is not attached to this entry.",
      "覆盖无效，已按失败关闭处理。": "Invalid overlay; enforced fail-closed.",
    },
    patterns: [
      [/^(\d+) 分钟前$/, "$1m ago"],
      [/^(\d+) 小时前$/, "$1h ago"],
      [/^(\d+) 天前$/, "$1d ago"],
      [/（离线）$/, " (Offline)"],
      [/^节点：(.+)$/, (whole, value) => `Node: ${translatePart(value, whole)}`],
      [/^共 (\d+) 条 · 每页 (\d+) 条$/, "$1 total · $2 per page"],
      [
        /^后端 · (.+)$/,
        (whole, value) => `Backend · ${translatePart(value, whole)}`,
      ],
      [
        /^查看 (.+) 详情$/,
        (whole, value) => `View details for ${translatePart(value, whole)}`,
      ],
      [/^(\d+) 项检测$/, "$1 checks"],
      [/^拦截 (\d+)$/, "Block $1"],
      [/^仅检测 (\d+)$/, "Detect-Only $1"],
      [/^未挂载 (\d+)$/, "Unprotected $1"],
      [/^已停用 (\d+)$/, "Disabled $1"],
      [
        /^共 (\d+) 个入口：(\d+) 个拦截、(\d+) 个仅检测、(\d+) 个未挂载、(\d+) 个已停用$/,
        "$1 total entries: $2 blocking, $3 detect-only, $4 unprotected, $5 disabled",
      ],
      [/^(\d+) 个入口需要处理防护缺口$/, "$1 entr(y/ies) have protection gaps"],
      [/^(\d+) 个入口存在防护缺口$/, "$1 entr(y/ies) unprotected"],
      [/^(\d+) 个入口已停用$/, "$1 entr(y/ies) disabled"],
      [/^(\d+) 个入口只检测、不拦截$/, "$1 entr(y/ies) in Detect Only mode"],
      [
        /^(\d+) 个入口检测并拦截 · (\d+) 个入口仅检测 · (\d+) 个入口未挂载 · (\d+) 个入口已停用。模式以节点实际应用的配置为准。$/,
        "$1 blocking · $2 detect-only · $3 unprotected · $4 disabled. Modes reflect active node config.",
      ],
      [
        /^(\d+) 项内置检测 · (\d+) 条自定义规则 · (\d+) 项排除$/,
        "$1 built-in checks · $2 custom rules · $3 exclusions",
      ],
      [
        /^(.+) 已切为(检测并拦截|仅检测)。$/,
        (whole, name, mode) =>
          `${translatePart(name, whole)} switched to ${mode === "检测并拦截" ? "Detect & Block" : "Detect Only"}.`,
      ],
      [
        /^将删除规则 (.+) 及其关联的排除项，删除后无法恢复，相关请求会重新接受该规则的检查。$/,
        "Delete rule $1 and its exclusions permanently? Requests will be inspected by this rule again.",
      ],
      [
        /^将删除规则 (.+) 在路径 (.+) 下的排除，该路径会恢复检查。$/,
        "Delete exclusion for rule $1 on path $2? Inspection will resume for this path.",
      ],
      [
        /^(.+) 部分入口可能已更新，请检查当前状态。$/,
        (whole, detail) =>
          `${translatePart(detail, whole)} Some entries may have been updated; please check current status.`,
      ],
      [
        /^(.+)请稍后重试；若持续失败，请联系管理员。$/,
        (whole, detail) =>
          `${translatePart(detail, whole)} Please try again later.`,
      ],
      [
        /^(.+)请重新加载；若问题持续，请联系管理员。$/,
        (whole, detail) =>
          `${translatePart(detail, whole)} Please reload the page.`,
      ],
    ],
  });
}

const MAX_CUSTOM_RULES = 16;
const MAX_EXCLUSIONS = 16;
const SEARCH_DEBOUNCE_MS = 150;

const mainApp = document.querySelector("#waf-app");
const headerPosture = document.querySelector("#header-posture");
const loadingNode = document.querySelector("#app-loading");
const unavailableNode = document.querySelector("#app-unavailable");
const deniedNode = document.querySelector("#app-denied");
const statusNode = document.querySelector("#app-status");
const contextNode = document.querySelector("#app-context");
const nodeEmpty = document.querySelector("#app-node-empty");
const executionUnavailable = document.querySelector(
  "#app-execution-unavailable",
);
const workspaceNode = document.querySelector("#app-workspace");
const emptyNode = document.querySelector("#app-empty");
const entryList = document.querySelector("#entry-list");
const entryCount = document.querySelector("#entry-count");
const exclusionList = document.querySelector("#exclusion-list");
const customList = document.querySelector("#custom-list");
const eventList = document.querySelector("#event-list");
const eventEmpty = document.querySelector("#event-empty");
const agentSelect = document.querySelector("#agent-select");
const agentPickerRoot = document.querySelector("#agent-picker");
const globalObserve = document.querySelector("#global-observe");
const globalDeny = document.querySelector("#global-deny");
const exclusionForm = document.querySelector("#exclusion-form");
const customForm = document.querySelector("#custom-form");

const activeLocale = () =>
  (window.NREUI &&
    window.NREUI.i18n &&
    typeof window.NREUI.i18n.getLocale === "function" &&
    window.NREUI.i18n.getLocale()) ||
  (document.documentElement &&
    (document.documentElement.getAttribute("data-locale") ||
      document.documentElement.getAttribute("lang"))) ||
  "zh-CN";

const openKitDialog = (dialog) => {
  if (!dialog) return null;
  if (window.NREUI && typeof window.NREUI.openDialog === "function") {
    return window.NREUI.openDialog(dialog);
  }
  if (!dialog.open && typeof dialog.showModal === "function") {
    dialog.showModal();
  }
  return dialog;
};

const closeKitDialog = (dialog) => {
  if (!dialog) return;
  if (window.NREUI && typeof window.NREUI.closeDialog === "function") {
    window.NREUI.closeDialog(dialog);
    return;
  }
  if (dialog.open && typeof dialog.close === "function") {
    dialog.close();
  }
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

const showStatus = (message, isError) => {
  if (!statusNode) return;
  statusNode.hidden = !message;
  statusNode.textContent = message || "";
  if (!message) {
    delete statusNode.dataset.error;
    return;
  }
  statusNode.dataset.error = isError ? "true" : "false";
};

const panelJSON = async (path, options = {}) => {
  let response;
  try {
    response = await fetch(path, {
      credentials: "same-origin",
      ...options,
      headers: { ...panelAuthHeaders(), ...(options.headers || {}) },
    });
  } catch (cause) {
    if (cause && cause.name === "AbortError") {
      throw cause;
    }
    console.error("[waf] request failed", path, cause);
    throw Object.assign(new Error("网络连接失败"), {
      network: true,
      status: 0,
      cause,
    });
  }
  const payload = await response.json().catch(() => ({}));
  if (response.status === 401 || response.status === 403) {
    throw Object.assign(
      new Error(payload.error || payload.message || "无权管理 Web 防火墙。"),
      {
        denied: true,
        unauthorized: response.status === 401,
        status: response.status,
      },
    );
  }
  if (!response.ok) {
    throw Object.assign(
      new Error(payload.error || payload.message || "请求失败"),
      { status: response.status, unavailable: response.status >= 500 },
    );
  }
  return payload;
};

const showContext = (kind) => {
  if (contextNode) contextNode.hidden = !kind;
  if (nodeEmpty) nodeEmpty.hidden = kind !== "node-empty";
  if (executionUnavailable)
    executionUnavailable.hidden = kind !== "unavailable";
  if (workspaceNode) workspaceNode.hidden = !!kind;
  if (kind && headerPosture) {
    headerPosture.hidden = true;
    headerPosture.textContent = "";
  }
};

const escapeText = (value) =>
  String(value || "").replace(
    /[&<>"']/g,
    (character) =>
      ({
        "&": "&amp;",
        "<": "&lt;",
        ">": "&gt;",
        '"': "&quot;",
        "'": "&#39;",
      })[character],
  );

let selectedAgentID = "";
let agentsCache = [];

const parseAgentTime = (value) => {
  if (value == null || value === "") return 0;
  if (typeof value === "number" && Number.isFinite(value))
    return value < 1e12 ? value * 1000 : value;
  const parsed = Date.parse(value);
  return Number.isFinite(parsed) ? parsed : 0;
};

const timeAgo = (value) => {
  const ts = parseAgentTime(value);
  if (!ts) return "";
  const delta = Date.now() - ts;
  if (delta < 60 * 1000) return "刚刚";
  if (delta < 60 * 60 * 1000) return `${Math.floor(delta / 60000)} 分钟前`;
  if (delta < 24 * 60 * 60 * 1000)
    return `${Math.floor(delta / 3600000)} 小时前`;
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
  return agent.name && agent.name !== agent.id
    ? agent.name
    : agent.name || agent.id || "";
};

const agentSearchText = (agent) =>
  [
    agent && agent.name,
    agent && agent.id,
    agent && agent.ddns_domain,
    agent && agent.last_seen_ip,
    agent && agent.agent_url,
  ]
    .filter(Boolean)
    .join(" ")
    .toLowerCase();

const agentLabel = (agent) => {
  const label =
    agent.name && agent.name !== agent.id
      ? `${agent.name} · ${agent.id}`
      : agent.name || agent.id;
  return isAgentOnline(agent) ? label : `${label}（离线）`;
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
  const chevron = document.createElement("span");
  chevron.className = "agent-search-select__chevron";
  chevron.innerHTML =
    '<svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" aria-hidden="true"><polyline points="6 9 12 15 18 9"/></svg>';
  trigger.append(statusDot, label, chevron);

  const dropdown = document.createElement("div");
  dropdown.className = "agent-search-select__dropdown";
  dropdown.hidden = true;
  dropdown.id = "agent-picker-dropdown";
  trigger.setAttribute("aria-controls", dropdown.id);
  trigger.setAttribute("aria-label", placeholder);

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
  list.setAttribute("aria-label", "节点");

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

  const currentAgent = () =>
    agentsCache.find((agent) => agent && agent.id === picker.selected) || null;

  const syncTrigger = () => {
    hiddenInput.value = picker.selected;
    const agent = currentAgent();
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
    trigger.setAttribute("aria-label", `节点：${label.textContent}`);
  };

  const filteredAgents = () => {
    const query = picker.search.trim().toLowerCase();
    let result = agentsCache.slice();
    if (picker.statusFilter) {
      result = result.filter(
        (agent) => getAgentStatus(agent) === picker.statusFilter,
      );
    }
    if (query) {
      result = result.filter((agent) => agentSearchText(agent).includes(query));
    }
    const locale = activeLocale();
    result.sort((left, right) => {
      if (picker.sortBy === "name") {
        return String(agentDisplayName(left)).localeCompare(
          String(agentDisplayName(right)),
          locale,
        );
      }
      return (
        parseAgentTime(right.last_seen_at) - parseAgentTime(left.last_seen_at)
      );
    });
    return result;
  };

  const emitChange = (value) => {
    picker.setValue(value);
    picker.close();
    trigger.focus();
    if (typeof picker.onChange === "function") picker.onChange(value);
  };

  const renderList = () => {
    filterButtons.forEach((button) => {
      button.setAttribute(
        "aria-pressed",
        button.dataset.status === picker.statusFilter ? "true" : "false",
      );
    });
    sortButtons.forEach((button) => {
      button.setAttribute(
        "aria-pressed",
        button.dataset.sort === picker.sortBy ? "true" : "false",
      );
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
      empty.textContent = agentsCache.length
        ? "没有匹配的节点"
        : "暂无已安装 Web 防火墙的节点";
      list.append(empty);
      return;
    }
    items.forEach((agent) => {
      const option = document.createElement("button");
      option.type = "button";
      option.className = "agent-search-select__option";
      option.setAttribute("role", "option");
      option.setAttribute(
        "aria-selected",
        agent.id === picker.selected ? "true" : "false",
      );
      const dot = document.createElement("span");
      dot.className = `agent-search-select__status agent-search-select__status--${getAgentStatus(agent)}`;
      const name = document.createElement("span");
      name.className = "agent-search-select__option-name";
      name.textContent = agentDisplayName(agent);
      const meta = document.createElement("span");
      meta.className = "agent-search-select__option-meta";
      meta.textContent =
        timeAgo(agent.last_seen_at) || (isAgentOnline(agent) ? "在线" : "离线");
      option.append(dot, name, meta);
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
    if (picker.open) renderList();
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
  });

  searchInput.addEventListener("input", () => {
    picker.search = searchInput.value;
    renderList();
  });

  root.addEventListener("keydown", (event) => {
    if (event.key === "Escape" && picker.open) {
      event.preventDefault();
      picker.close();
      trigger.focus();
    } else if (
      picker.open &&
      event.key === "Enter" &&
      document.activeElement?.getAttribute("role") === "option"
    ) {
      event.preventDefault();
      document.activeElement.click();
    } else if (
      picker.open &&
      (event.key === "ArrowDown" || event.key === "ArrowUp")
    ) {
      const options = Array.from(list.querySelectorAll('[role="option"]'));
      if (!options.length) return;
      event.preventDefault();
      const index = options.indexOf(document.activeElement);
      const next =
        index < 0
          ? event.key === "ArrowDown"
            ? 0
            : options.length - 1
          : (index + (event.key === "ArrowDown" ? 1 : -1) + options.length) %
            options.length;
      options[next].focus();
    }
  });

  root.addEventListener("focusout", (event) => {
    if (picker.open && !root.contains(event.relatedTarget)) picker.close();
  });

  document.addEventListener("mousedown", (event) => {
    if (!picker.open) return;
    if (root.contains(event.target)) return;
    picker.close();
  });

  syncTrigger();
  return picker;
};

const agentPicker = mountAgentSearchSelect(
  agentPickerRoot,
  agentSelect,
  "选择节点",
);

const loadAgents = async () => {
  const [payload, plugin] = await Promise.all([
    panelJSON("/panel-api/agents"),
    panelJSON("/panel-api/plugins/waf"),
  ]);
  const agents = Array.isArray(payload.agents)
    ? payload.agents.filter((agent) => agent && agent.id)
    : [];
  const deployed = new Set();
  const instances = Array.isArray(plugin.instances) ? plugin.instances : [];
  instances.forEach((instance) => {
    const targets = Array.isArray(instance && instance.targets)
      ? instance.targets
      : [];
    targets.forEach((target) => {
      const id = String(target || "").trim();
      if (id) deployed.add(id);
    });
  });
  const agentStatuses = Array.isArray(plugin.agent_statuses)
    ? plugin.agent_statuses
    : [];
  agentStatuses.forEach((status) => {
    if (status && status.target_scope === "active") {
      const id = String(status.agent_id || "").trim();
      if (id) deployed.add(id);
    }
  });
  const publishedEntries = Array.isArray(plugin.published_entries)
    ? plugin.published_entries
    : [];
  publishedEntries.forEach((entry) => {
    const id = String((entry && entry.agent_id) || "").trim();
    if (id) deployed.add(id);
  });
  const automaticPolicyFace = Boolean(
    plugin &&
      plugin.package &&
      plugin.package.runtime &&
      plugin.package.runtime.policy,
  );
  if (automaticPolicyFace && instances.length > 0) {
    agents.forEach((agent) => deployed.add(agent.id));
  }
  agentsCache = agents.filter((agent) => deployed.has(agent.id));
  const requested =
    new URLSearchParams(window.location.search).get("agent_id") || "";
  selectedAgentID = agentsCache.some((agent) => agent.id === requested)
    ? requested
    : agentsCache.length === 1
      ? agentsCache[0].id
      : "";
  agentPicker.refresh(selectedAgentID);
};

const $ = (selector) => document.querySelector(selector);
const ruleDialog = $("#rule-dialog");
const eventDialog = $("#event-dialog");
const confirmDialog = $("#confirm-dialog");
const eventEmptyDesc = $("#event-empty-desc");
const appEmptyDesc = $("#app-empty-desc");
const eventTableWrap = $("#event-table-wrap");
const entryTableWrap = $("#entry-table-wrap");
const loadingText = $("#app-loading [data-loading-text]");
const unavailableTitle = $("#app-unavailable-title");
const unavailableDesc = $("#app-unavailable-desc");
const deniedTitle = $("#app-denied-title");
const deniedDesc = $("#app-denied-desc");

const loadingTargets = () =>
  [
    workspaceNode,
    contextNode,
    entryTableWrap,
    eventTableWrap,
    $("#recent-events"),
  ].filter(Boolean);

const setLoading = (busy, message) => {
  const active = Boolean(busy);
  if (loadingNode) loadingNode.hidden = !active;
  if (loadingText && message) loadingText.textContent = message;
  loadingTargets().forEach((node) => {
    if (active) node.setAttribute("aria-busy", "true");
    else node.removeAttribute("aria-busy");
  });
  [$("#app-unavailable-retry"), $("#app-denied-retry")].forEach((button) => {
    if (button) button.disabled = active;
  });
};

const isInformativeServerMessage = (message) => {
  const trimmed = String(message || "").trim();
  if (!trimmed || trimmed === "请求失败") return false;
  if (/^(Failed to fetch|NetworkError|Load failed|network error)$/i.test(trimmed))
    return false;
  return true;
};

const failureCopy = (error) => {
  const status = Number(error && error.status) || 0;
  const message = String((error && error.message) || "").trim();
  if (error && error.denied) {
    return status === 401
      ? {
          kind: "denied",
          title: "登录状态已失效",
          desc: "当前登录状态已失效或尚未登录。请重新登录宿主，或刷新页面后重试。",
          label: "重新检查权限",
        }
      : {
          kind: "denied",
          title: "无权管理 Web 防火墙",
          desc: "当前账号没有该节点的防火墙管理权限。请确认节点归属，或联系管理员开通权限后重试。",
          label: "重新检查权限",
        };
  }
  if (
    (error && (error.network || error.name === "TypeError")) ||
    status === 0 ||
    /Failed to fetch|NetworkError|Load failed|network error/i.test(message)
  ) {
    return {
      kind: "unavailable",
      title: "网络连接失败",
      desc: "无法连接宿主或节点。请检查网络、宿主地址或代理后重试。",
      label: "重新加载",
    };
  }
  if (status >= 500) {
    return {
      kind: "unavailable",
      title: "服务暂时不可用",
      desc: isInformativeServerMessage(message)
        ? `${message}请稍后重试；若持续失败，请联系管理员。`
        : "宿主或防护服务暂时不可用。请稍后重试；若持续失败，请联系管理员。",
      label: "重新加载",
    };
  }
  return {
    kind: "unavailable",
    title: "暂时无法加载 Web 防火墙",
    desc: isInformativeServerMessage(message)
      ? `${message}请重新加载；若问题持续，请联系管理员。`
      : "页面没有拿到防护状态。请重新加载；若问题持续，请联系管理员。",
    label: "重新加载",
  };
};

const hideFailure = () => {
  if (unavailableNode) unavailableNode.hidden = true;
  if (deniedNode) deniedNode.hidden = true;
};

const showFailure = (error) => {
  const copy = failureCopy(error);
  setLoading(false);
  if (contextNode) contextNode.hidden = true;
  if (workspaceNode) workspaceNode.hidden = true;
  if (headerPosture) {
    headerPosture.hidden = true;
    headerPosture.textContent = "";
  }
  if (mainApp) mainApp.dataset.ready = "true";
  if (copy.kind === "denied") {
    if (unavailableNode) unavailableNode.hidden = true;
    if (deniedNode) deniedNode.hidden = false;
    if (deniedTitle) deniedTitle.textContent = copy.title;
    if (deniedDesc) deniedDesc.textContent = copy.desc;
    const retry = $("#app-denied-retry");
    if (retry) retry.textContent = copy.label;
    return;
  }
  if (deniedNode) deniedNode.hidden = true;
  if (unavailableNode) unavailableNode.hidden = false;
  if (unavailableTitle) unavailableTitle.textContent = copy.title;
  if (unavailableDesc) unavailableDesc.textContent = copy.desc;
  const retry = $("#app-unavailable-retry");
  if (retry) retry.textContent = copy.label;
};

const targetLabel = (target) =>
  ({ path: "请求路径", query: "查询参数", headers: "请求头", body: "请求体" })[
    target
  ] || target;
const groups = [
  {
    key: "path-traversal",
    name: "路径穿越",
    copy: "检查目录跳转、敏感文件与编码路径特征。",
    match: (id) => /managed-(path|query)/.test(id),
  },
  {
    key: "sqli",
    name: "SQL 注入特征",
    copy: "检查查询参数和请求体中的常见注入特征。",
    match: (id) => id.includes("sqli"),
  },
  {
    key: "xss",
    name: "脚本注入特征",
    copy: "检查脚本标签、事件属性等常见 XSS 特征。",
    match: (id) => id.includes("xss"),
  },
  {
    key: "dangerous",
    name: "危险请求特征",
    copy: "检查命令、敏感协议与危险请求头特征。",
    match: () => true,
  },
];
const reasonLabel = (reason) =>
  ({
    rule_matched: "命中检测规则",
    body_window_skipped: "请求体未完整检查",
    trusted_source_unavailable: "无法确认请求来源",
    source_unauthenticated: "无法确认请求来源",
    event_details_unavailable: "检查结果详情不可用",
  })[reason] ||
  reason ||
  "未提供原因";
const eventMode = (event) =>
  event.disposition === "deny"
    ? "deny"
    : event.reason && event.reason !== "rule_matched"
      ? "skip"
      : "observe";
const eventLabel = (event) =>
  ({ deny: "已拦截", observe: "仅检测", skip: "检查未完成" })[eventMode(event)];

// Status is always conveyed by text and an icon mark, never by colour alone.
const statusIcon = (tone, glyph) =>
  `<span class="waf-status-icon" data-tone="${tone}" aria-hidden="true">${glyph}</span>`;
const badgeMarkup = (tone, glyph, label) =>
  `<span class="ui-badge${tone ? " ui-badge--" + tone : ""} ui-badge--plain">${statusIcon(tone || "muted", glyph)}${escapeText(label)}</span>`;
const eventBadge = (event) => {
  const mode = eventMode(event);
  if (mode === "deny") return badgeMarkup("danger", "!", "已拦截");
  if (mode === "observe") return badgeMarkup("info", "◉", "仅检测");
  return badgeMarkup("warning", "?", "检查未完成");
};
const entryStatus = (entry) => {
  if (!entry.enabled)
    return { mode: "disabled", label: "入口已停用", tone: "", glyph: "—" };
  if (entry.overlay_invalid)
    return { mode: "invalid", label: "防护配置异常", tone: "danger", glyph: "!" };
  if (!entry.attached)
    return { mode: "skip", label: "未挂载防护", tone: "warning", glyph: "⊘" };
  if (entry.mode === "deny")
    return { mode: "deny", label: "检测并拦截", tone: "success", glyph: "✓" };
  return { mode: "observe", label: "仅检测", tone: "info", glyph: "◉" };
};

const listState = {
  entry: { page: 1, query: "", mode: "" },
  event: { page: 1, query: "", path: "", since: "", mode: "" },
};
let activeTab = "overview";
let activeRuleTab = "managed";
let requestSequence = 0;
let activeStateController = null;
let managedRulesCache = null;
let renderedManagedSignature = "";
const expandedManagedGroups = new Set();
const searchTimers = { entry: null, event: null };
let latestState = null;
let latestEvents = null;
let eventFailure = null;
let detailEvent = null;

const switchTab = (tab) => {
  activeTab = tab;
  ["overview", "events", "rules", "scope"].forEach((name) => {
    const trigger = $("#tab-" + name);
    const view = $("#view-" + name);
    if (!trigger || !view) return;
    trigger.setAttribute("aria-selected", String(name === tab));
    trigger.tabIndex = name === tab ? 0 : -1;
    view.hidden = name !== tab;
  });
};

const bindTabs = (selector, values, current, change) => {
  const kitHandlesKeys = Boolean(
    window.NREUI && typeof window.NREUI.initTabs === "function",
  );
  document.querySelectorAll(selector).forEach((button, index) => {
    button.addEventListener("click", () => change(values[index]));
    if (!kitHandlesKeys) {
      button.addEventListener("keydown", (event) => {
        if (!["ArrowLeft", "ArrowRight", "Home", "End"].includes(event.key))
          return;
        event.preventDefault();
        const next =
          event.key === "Home"
            ? 0
            : event.key === "End"
              ? values.length - 1
              : (values.indexOf(current()) +
                  (event.key === "ArrowRight" ? 1 : -1) +
                  values.length) %
                values.length;
        change(values[next]);
        document.querySelectorAll(selector)[next]?.focus();
      });
    }
  });
};
bindTabs(
  ".waf-tabbar [data-tab]",
  ["overview", "events", "rules", "scope"],
  () => activeTab,
  switchTab,
);
document
  .querySelectorAll("[data-open-tab]")
  .forEach((button) =>
    button.addEventListener("click", () => switchTab(button.dataset.openTab)),
  );

const renderPagination = (kind, info) => {
  const root = $("#" + kind + "-pagination");
  if (!root) return;
  root.replaceChildren();
  root.hidden = !info || !info.total;
  if (!info) return;
  listState[kind].page = info.page;
  const pages = Math.max(1, Math.ceil(info.total / info.page_size));
  const summary = document.createElement("span");
  summary.textContent = `共 ${info.total} 条 · 每页 ${info.page_size} 条`;
  const actions = document.createElement("div");
  actions.className = "actions";
  const label = document.createElement("span");
  label.textContent = `${info.page} / ${pages}`;
  const scope = kind === "event" ? "events" : "entries";
  const button = (text, delta, disabled) => {
    const node = document.createElement("button");
    node.type = "button";
    node.className = "ui-btn ui-btn--secondary ui-btn--sm";
    node.textContent = text;
    node.disabled = disabled;
    node.addEventListener("click", () => {
      listState[kind].page += delta;
      refreshWorkspace(scope);
    });
    return node;
  };
  actions.append(
    button("上一页", -1, info.page <= 1),
    label,
    button("下一页", 1, info.page >= pages),
  );
  root.append(summary, actions);
  const count = $("#" + kind + "-count");
  if (count) count.textContent = info.total;
};

const showEvents = (mode = "", query = "", path = "", since = "") => {
  if (searchTimers.event) {
    clearTimeout(searchTimers.event);
    searchTimers.event = null;
  }
  listState.event = { page: 1, query, path, since, mode };
  if ($("#event-query")) $("#event-query").value = query;
  if ($("#event-path")) $("#event-path").value = path;
  if ($("#event-since")) $("#event-since").value = since;
  if ($("#event-mode")) $("#event-mode").value = mode;
  switchTab("events");
  refreshWorkspace("events");
};
document
  .querySelectorAll("[data-event-mode]")
  .forEach((button) =>
    button.addEventListener("click", () =>
      showEvents(button.dataset.eventMode),
    ),
  );

const changeEntryMode = async (entry, mode, controls, label) => {
  controls.forEach((control) => {
    control.disabled = true;
  });
  try {
    await panelJSON("api/entries/mode", {
      method: "POST",
      body: JSON.stringify({
        agent_id: selectedAgentID,
        rule_ref: entry.rule_ref,
        mode,
      }),
    });
    await refreshWorkspace("entries");
    showStatus(
      `${entry.frontend_url || entry.rule_ref} 已切为${label}。`,
      false,
    );
  } catch (error) {
    showStatus(error.message, true);
  } finally {
    controls.forEach((control) => {
      control.disabled =
        !entry.enabled || !entry.attached || entry.overlay_invalid;
    });
  }
};

const renderEntries = (entries = []) => {
  if (entryList) entryList.replaceChildren();
  const filtered = Boolean(listState.entry.query || listState.entry.mode);
  if (emptyNode) emptyNode.hidden = entries.length > 0;
  if (appEmptyDesc)
    appEmptyDesc.textContent = filtered
      ? "没有符合条件的入口，请调整查询条件。"
      : "先在节点上添加 HTTP 入口，再回到本页设置防护模式。";
  if (entryTableWrap) entryTableWrap.hidden = entries.length === 0;
  entries.forEach((entry) => {
    const status = entryStatus(entry);
    const row = document.createElement("tr");

    const targetCell = document.createElement("td");
    targetCell.className = "waf-entry-target";
    const title = document.createElement("strong");
    title.textContent = entry.frontend_url || entry.rule_ref || "未命名入口";
    const meta = document.createElement("span");
    meta.className = "waf-entry-meta";
    meta.textContent = `后端 · ${entry.backend || "未配置"}`;
    targetCell.append(title, meta);
    if (entry.notice) {
      const notice = document.createElement("span");
      notice.className = "waf-entry-notice";
      notice.textContent = entry.notice;
      targetCell.append(notice);
    }

    const statusCell = document.createElement("td");
    statusCell.innerHTML = badgeMarkup(status.tone, status.glyph, status.label);
    const badge = statusCell.firstElementChild;
    if (badge) badge.dataset.mode = status.mode;

    const modeCell = document.createElement("td");
    modeCell.className = "waf-entry-mode";
    const switchGroup = document.createElement("div");
    switchGroup.className = "mode-switch";
    switchGroup.setAttribute("role", "group");
    switchGroup.setAttribute("aria-label", "入口防护模式");
    const controls = [];
    [
      ["observe", "仅检测"],
      ["deny", "检测并拦截"],
    ].forEach(([mode, label]) => {
      const button = document.createElement("button");
      button.type = "button";
      button.className = "mode-switch__option";
      button.dataset.mode = mode;
      button.setAttribute("aria-pressed", String(status.mode === mode));
      button.textContent = label;
      button.disabled =
        !entry.enabled || !entry.attached || entry.overlay_invalid;
      button.title =
        mode === "deny"
          ? "仅拒绝命中 WAF 规则的请求"
          : "记录命中，不阻断请求";
      button.addEventListener("click", () =>
        changeEntryMode(entry, mode, controls, label),
      );
      controls.push(button);
      switchGroup.append(button);
    });
    modeCell.append(switchGroup);

    const actionCell = document.createElement("td");
    actionCell.className = "waf-table-actions";
    const eventsButton = document.createElement("button");
    eventsButton.type = "button";
    eventsButton.className = "ui-btn ui-btn--ghost ui-btn--sm";
    eventsButton.dataset.events = "true";
    eventsButton.textContent = "查看事件";
    eventsButton.addEventListener("click", () => {
      let site = entry.frontend_url || "";
      try {
        site = new URL(site).host;
      } catch {}
      showEvents("", site);
    });
    actionCell.append(eventsButton);

    row.append(targetCell, statusCell, modeCell, actionCell);
    if (entryList) entryList.append(row);
  });
};

const formatEventTime = (value) => {
  if (!value) return "未记录";
  const parsed = new Date(value);
  if (Number.isNaN(parsed.getTime())) return String(value);
  const locale = activeLocale();
  try {
    return new Intl.DateTimeFormat(locale, {
      year: "numeric",
      month: "2-digit",
      day: "2-digit",
      hour: "2-digit",
      minute: "2-digit",
      second: "2-digit",
      hour12: false,
    }).format(parsed);
  } catch {
    return parsed.toLocaleString(locale);
  }
};

const eventSinceTimestamp = (windowKey) => {
  const durations = { "1h": 3600e3, "24h": 86400e3, "7d": 7 * 86400e3 };
  const ms = durations[windowKey];
  return ms ? new Date(Date.now() - ms).toISOString() : "";
};

const exclusionPathPrefill = (rawPath) => {
  const trimmed = String(rawPath || "").trim();
  if (!trimmed.startsWith("/")) return "";
  const cut = trimmed.search(/[?#\r\n\x00]/);
  const clean = cut >= 0 ? trimmed.slice(0, cut) : trimmed;
  return clean.slice(0, 96);
};

const renderEventDetailContent = (event) => {
  const fields = [
    ["处理结果", eventLabel(event)],
    ["发生时间", formatEventTime(event.created_at)],
    ["站点", event.site || "未标记"],
    ["请求路径", event.path || "未提供"],
    ["命中规则", event.rule_id || "未命中具体规则"],
    ["检查说明", reasonLabel(event.reason)],
    ["来源指纹", event.digest || "未提供"],
  ];
  const container = $("#event-detail");
  if (!container) return;
  container.innerHTML =
    `<div class="waf-event-status">${eventBadge(event)}</div>` +
    `<dl class="waf-event-fields">${fields
      .map(
        ([key, value]) =>
          `<div><dt>${key}</dt><dd>${escapeText(value)}</dd></div>`,
      )
      .join("")}</dl>` +
    `<p class="waf-event-explanation">${
      eventMode(event) === "deny"
        ? "该请求命中检测规则，WAF 已拒绝请求。请结合业务判断是否为误报。"
        : eventMode(event) === "observe"
          ? "该请求命中检测规则，但入口处于仅检测模式，请求仍然放行。"
          : "本次检查未完整完成，不能据此判断请求安全。请先查看检查说明。"
    }</p>` +
    `<p class="ui-help-text">确认属于正常业务请求后，再填写范围尽可能小的路径排除。</p>`;
  const actionable = !!event.rule_id && event.reason === "rule_matched";
  const createButton = $("#event-create-exclusion");
  if (createButton) {
    createButton.disabled = !actionable;
    createButton.title = actionable
      ? ""
      : "只有命中具体规则的记录才能创建排除";
  }
};

const eventDetail = (event) => {
  detailEvent = event;
  renderEventDetailContent(event);
  openKitDialog(eventDialog);
};

const eventRow = (event) => {
  const row = document.createElement("tr");
  const timeCell = document.createElement("td");
  timeCell.className = "ui-mono";
  timeCell.textContent = formatEventTime(event.created_at);

  const siteCell = document.createElement("td");
  const site = document.createElement("strong");
  site.textContent = event.site || "未标记站点";
  siteCell.append(site);
  if (event.path) {
    const pathLine = document.createElement("small");
    pathLine.className = "ui-mono";
    pathLine.textContent = event.path;
    siteCell.append(pathLine);
  }

  const ruleCell = document.createElement("td");
  const rule = document.createElement("span");
  rule.textContent =
    event.rule_id ||
    (eventMode(event) === "skip" ? "检查未完成" : "检查异常");
  const reason = document.createElement("small");
  reason.textContent = reasonLabel(event.reason);
  ruleCell.append(rule, reason);

  const statusCell = document.createElement("td");
  statusCell.innerHTML = eventBadge(event);

  const actionCell = document.createElement("td");
  actionCell.className = "waf-table-actions";
  const detailButton = document.createElement("button");
  detailButton.type = "button";
  detailButton.className = "ui-btn ui-btn--ghost ui-btn--sm";
  detailButton.textContent = "详情";
  detailButton.setAttribute(
    "aria-label",
    event.site ? `查看 ${event.site} 详情` : "查看事件详情",
  );
  detailButton.addEventListener("click", () => eventDetail(event));
  actionCell.append(detailButton);

  row.append(timeCell, siteCell, ruleCell, statusCell, actionCell);
  return row;
};

const renderEvents = () => {
  if (eventList) eventList.replaceChildren();
  const events = latestEvents?.events || [];
  const filtered = Boolean(
    listState.event.query ||
      listState.event.path ||
      listState.event.since ||
      listState.event.mode,
  );
  events.forEach((event) => eventList?.append(eventRow(event)));
  const empty = Boolean(eventFailure) || events.length === 0;
  if (eventEmpty) eventEmpty.hidden = !empty;
  if (eventEmptyDesc)
    eventEmptyDesc.textContent =
      eventFailure ||
      (filtered
        ? "当前记录中没有符合条件的事件，请调整筛选条件。"
        : "宿主当前未返回相关记录，不能据此判断未发生攻击。");
  if (eventTableWrap) eventTableWrap.hidden = empty;
  if ($("#event-count"))
    $("#event-count").textContent = eventFailure ? "—" : latestEvents?.total || 0;
  renderPagination("event", eventFailure ? null : latestEvents);
  if ($("#event-retention"))
    $("#event-retention").textContent =
      "展示宿主策略事件存储返回的近期记录（含发生时间与请求路径），支持按时间、路径与结果筛选。";
};

const ruleGroups = (rules = []) => {
  const result = groups.map((group) => ({ ...group, rules: [] }));
  rules.forEach((rule) =>
    result.find((group) => group.match(rule.id)).rules.push(rule),
  );
  return result;
};

const switchRuleTab = (tab) => {
  activeRuleTab = tab;
  ["managed", "custom", "exclusion"].forEach((name) => {
    const trigger = $("#" + name + "-tab");
    const panel = $("#" + name + "-rule-panel");
    if (!trigger || !panel) return;
    trigger.setAttribute("aria-selected", String(name === tab));
    trigger.tabIndex = name === tab ? 0 : -1;
    panel.hidden = name !== tab;
  });
  const addRule = $("#add-rule");
  if (addRule)
    addRule.textContent =
      tab === "exclusion" ? "添加排除规则" : "添加自定义规则";
};
bindTabs(
  ".waf-rule-tabs [role=tab]",
  ["managed", "custom", "exclusion"],
  () => activeRuleTab,
  switchRuleTab,
);

const closeRuleDialog = () => {
  closeKitDialog(ruleDialog);
  [customForm, exclusionForm].forEach((form) => {
    if (!form) return;
    form.reset();
    clearFormFieldErrors(form);
    markFormClean(form);
  });
  const alert = $("#rule-dialog-error");
  if (alert) {
    alert.hidden = true;
    alert.textContent = "";
  }
};

const requestRuleDialogClose = async () => {
  if (!ruleDialog?.open) return;
  const form = activeRuleForm();
  if (form && isFormDirty(form)) {
    const discard = await askConfirm({
      title: "改动尚未保存",
      desc: "表单里有未保存的规则内容。丢弃后这些输入会被清空，规则不会被添加。",
      label: "丢弃修改",
    });
    if (!discard) return;
  }
  closeRuleDialog();
};

const syncExclusionRuleOptions = (preferredRuleID = "") => {
  const select = exclusionForm?.elements?.rule_id;
  if (!select || select.tagName !== "SELECT") return;
  const previous = String(preferredRuleID || select.value || "").trim();
  const managed = latestState?.managed_rules || managedRulesCache || [];
  const customRules = Array.isArray(latestState?.custom_rules)
    ? latestState.custom_rules
    : [];
  const seen = new Set();
  select.replaceChildren();
  const placeholder = document.createElement("option");
  placeholder.value = "";
  placeholder.disabled = true;
  placeholder.textContent = "请选择要排除的内置或自定义规则";
  select.append(placeholder);
  if (customRules.length > 0) {
    const groupEl = document.createElement("optgroup");
    groupEl.label = "自定义规则";
    customRules.forEach((rule) => {
      const id = String(rule && rule.id || "").trim();
      if (!id || seen.has(id)) return;
      seen.add(id);
      const opt = document.createElement("option");
      opt.value = id;
      const target = targetLabel(rule.target);
      opt.textContent = rule.needle ? `${id} · ${target} · ${rule.needle}` : `${id} · ${target}`;
      groupEl.append(opt);
    });
    if (groupEl.children.length > 0) select.append(groupEl);
  }
  ruleGroups(managed).forEach((group) => {
    const groupEl = document.createElement("optgroup");
    groupEl.label = group.name;
    group.rules.forEach((rule) => {
      const id = String(rule && rule.id || "").trim();
      if (!id || seen.has(id)) return;
      seen.add(id);
      const opt = document.createElement("option");
      opt.value = id;
      const target = targetLabel(rule.target);
      opt.textContent = rule.needle ? `${id} · ${target} · ${rule.needle}` : `${id} · ${target}`;
      groupEl.append(opt);
    });
    if (groupEl.children.length > 0) select.append(groupEl);
  });
  if (previous && !seen.has(previous)) {
    const fallback = document.createElement("option");
    fallback.value = previous;
    fallback.textContent = previous;
    select.append(fallback);
    seen.add(previous);
  }
  select.value = previous && seen.has(previous) ? previous : "";
};

const openRuleDialog = (kind, event = null) => {
  if (!ruleDialog) return;
  const custom = kind === "custom";
  if (customForm) customForm.hidden = !custom;
  if (exclusionForm) exclusionForm.hidden = custom;
  $("#rule-dialog-title").textContent = custom
    ? "添加自定义规则"
    : "添加排除";
  $("#rule-dialog-desc").textContent = custom
    ? "只支持字面量匹配，不支持正则、CRS 或 PCRE 规则。"
    : "仅排除指定规则在匹配路径下的检查。";
  const alert = $("#rule-dialog-error");
  if (alert) {
    alert.hidden = true;
    alert.textContent = "";
  }
  customForm?.reset();
  exclusionForm?.reset();
  clearFormFieldErrors(customForm);
  clearFormFieldErrors(exclusionForm);
  if (!custom && exclusionForm) {
    syncExclusionRuleOptions(event?.rule_id || "");
    if (event) {
      exclusionForm.elements.rule_id.value = event.rule_id || "";
      exclusionForm.elements.path_prefix.value = exclusionPathPrefill(event.path);
    }
  }
  markFormClean(customForm);
  markFormClean(exclusionForm);
  openKitDialog(ruleDialog);
};
$("#add-rule")?.addEventListener("click", () =>
  openRuleDialog(activeRuleTab === "exclusion" ? "exclusion" : "custom"),
);
$("#event-create-exclusion")?.addEventListener("click", () => {
  const event = detailEvent;
  if (eventDialog) {
    eventDialog._uiTrigger = null;
    if (eventDialog.open) eventDialog.close();
  }
  switchTab("rules");
  switchRuleTab("exclusion");
  const addRule = $("#add-rule");
  if (addRule && typeof addRule.focus === "function") addRule.focus();
  openRuleDialog("exclusion", event);
  if (ruleDialog && addRule) ruleDialog._uiTrigger = addRule;
});

let pendingConfirm = null;
const settleConfirm = (value) => {
  if (!pendingConfirm || pendingConfirm.done) return;
  const pending = pendingConfirm;
  pending.done = true;
  pendingConfirm = null;
  closeKitDialog(confirmDialog);
  pending.resolve(value);
};
const askConfirm = ({ title, desc, label, danger = true }) =>
  new Promise((resolve) => {
    if (!confirmDialog) {
      resolve(false);
      return;
    }
    if (pendingConfirm) settleConfirm(false);
    $("#confirm-title").textContent = title;
    $("#confirm-desc").textContent = desc;
    const accept = $("#confirm-accept");
    accept.textContent = label;
    accept.className = danger ? "ui-btn ui-btn--danger" : "ui-btn";
    pendingConfirm = { resolve, done: false };
    openKitDialog(confirmDialog);
  });
$("#confirm-accept")?.addEventListener("click", () => settleConfirm(true));
document
  .querySelectorAll("[data-confirm-cancel]")
  .forEach((button) =>
    button.addEventListener("click", () => settleConfirm(false)),
  );
confirmDialog?.addEventListener(
  "click",
  (event) => {
    if (event.target !== confirmDialog) return;
    event.stopImmediatePropagation();
    settleConfirm(false);
  },
  true,
);
confirmDialog?.addEventListener("cancel", (event) => {
  event.preventDefault();
  settleConfirm(false);
});
confirmDialog?.addEventListener("close", () => {
  if (confirmDialog.open) return;
  if (pendingConfirm && !pendingConfirm.done) settleConfirm(false);
});

const activeRuleForm = () =>
  ruleDialog && customForm && !customForm.hidden
    ? customForm
    : ruleDialog && exclusionForm && !exclusionForm.hidden
      ? exclusionForm
      : null;

const formSnapshot = (form) =>
  JSON.stringify(Array.from(new FormData(form).entries()));

const markFormClean = (form) => {
  if (form) form.dataset.baseline = formSnapshot(form);
};

const isFormDirty = (form) => {
  if (!form || typeof form.dataset.baseline !== "string") return false;
  return formSnapshot(form) !== form.dataset.baseline;
};

const hasDirtyRuleForm = () => {
  const form = activeRuleForm();
  return Boolean(ruleDialog?.open && form && isFormDirty(form));
};

const rememberFieldHints = (form) => {
  form
    ?.querySelectorAll("[aria-describedby]")
    .forEach((input) => {
      if (!input.dataset.hintId)
        input.dataset.hintId = input.getAttribute("aria-describedby");
    });
};

const clearFormField = (input) => {
  if (!input) return;
  if (window.NREUI && window.NREUI.clearFieldError) {
    window.NREUI.clearFieldError(input);
  } else {
    input.removeAttribute("aria-invalid");
    const field = input.closest(".ui-field");
    const error = field ? field.querySelector(".ui-error-text") : null;
    if (error) error.textContent = "";
  }
  if (input.dataset.hintId)
    input.setAttribute("aria-describedby", input.dataset.hintId);
  else input.removeAttribute("aria-describedby");
};

const clearFormFieldErrors = (form) => {
  form
    ?.querySelectorAll("[aria-invalid='true']")
    .forEach((input) => clearFormField(input));
};

const showFormFieldError = (input, message) => {
  if (!input || !message) return false;
  if (window.NREUI && window.NREUI.fieldError) {
    window.NREUI.fieldError(input, message);
  } else {
    input.setAttribute("aria-invalid", "true");
    const field = input.closest(".ui-field") || input.parentElement || input;
    let error = field.querySelector(".ui-error-text");
    if (!error) {
      error = document.createElement("p");
      error.className = "ui-error-text";
      error.setAttribute("role", "alert");
      field.appendChild(error);
    }
    if (!error.id)
      error.id = "field-error-" + Math.random().toString(36).slice(2, 10);
    error.textContent = message;
    input.setAttribute("aria-describedby", error.id);
  }
  if (input.focus) input.focus();
  return true;
};

const bindFieldErrorClearing = (form) => {
  const clear = (event) => {
    const input = event.target;
    if (
      input &&
      input.getAttribute &&
      input.getAttribute("aria-invalid") === "true"
    )
      clearFormField(input);
  };
  form?.addEventListener("input", clear);
  form?.addEventListener("change", clear);
};

const ruleIDPattern = /^[a-z][a-z0-9-]{0,31}$/;
const ruleTargets = new Set(["path", "query", "headers", "body"]);

const literalLength = (value) => [...String(value || "")].length;

const printableLiteral = (value, minimum, maximum) => {
  const text = String(value || "");
  const length = literalLength(text);
  return (
    length >= minimum &&
    length <= maximum &&
    !/[\r\n\x00]/.test(text) &&
    /^[\x20-\x7E]*$/.test(text)
  );
};

const serverFieldError = (form, error) => {
  if (!form || !error || error.status !== 400) return null;
  const message = String(error.message || "");
  if (/上限|limit|exceeded/i.test(message)) return null;
  if (form === customForm) {
    if (/已存在|duplicate|exists/i.test(message))
      return {
        input: form.elements.id,
        message: "该规则 ID 已存在，请换一个唯一标识。",
      };
    if (!ruleIDPattern.test(String(form.elements.id.value || "").trim()))
      return {
        input: form.elements.id,
        message:
          "规则 ID 需以小写字母开头，只能包含小写字母、数字和连字符，最长 32 个字符。",
      };
    if (!ruleTargets.has(String(form.elements.target.value || "")))
      return {
        input: form.elements.target,
        message: "请选择有效的检查目标。",
      };
    if (!printableLiteral(form.elements.needle.value, 2, 64))
      return {
        input: form.elements.needle,
        message: "匹配内容需为 2–64 个可打印 ASCII 字符。",
      };
  }
  if (form === exclusionForm) {
    const ruleID = String(form.elements.rule_id.value || "").trim();
    if (!ruleIDPattern.test(ruleID))
      return {
        input: form.elements.rule_id,
        message:
          "规则 ID 需以小写字母开头，只能包含小写字母、数字和连字符，最长 32 个字符。",
      };
    if (!printableLiteral(form.elements.path_prefix.value, 1, 96))
      return {
        input: form.elements.path_prefix,
        message: "路径前缀需为 1–96 个可打印 ASCII 字符。",
      };
    if (!String(form.elements.path_prefix.value || "").startsWith("/"))
      return {
        input: form.elements.path_prefix,
        message: "路径前缀需以 / 开头，例如 /api/health。",
      };
    if (/排除项无效|invalid exclusion/i.test(message))
      return {
        input: form.elements.rule_id,
        message: "找不到该规则 ID，请从内置检测或自定义规则中选择。",
      };
  }
  return null;
};

const showSubmitError = (form, alert, error) => {
  clearFormFieldErrors(form);
  const field = serverFieldError(form, error);
  if (field && showFormFieldError(field.input, field.message)) {
    if (alert) {
      alert.hidden = true;
      alert.textContent = "";
    }
    return;
  }
  const copy = failureCopy(error);
  const raw = String((error && error.message) || "").trim();
  const status = Number(error && error.status) || 0;
  const useFallback =
    copy.kind === "denied" ||
    Boolean(error && error.network) ||
    status >= 500 ||
    !isInformativeServerMessage(raw);
  const message = useFallback ? copy.desc : raw;
  if (alert) {
    alert.textContent = message;
    alert.hidden = false;
  }
};

[customForm, exclusionForm].forEach((form) => {
  if (!form) return;
  rememberFieldHints(form);
  bindFieldErrorClearing(form);
});

const deleteRecord = async (kind, rule, button) => {
  const name = rule.id || rule.rule_id || "";
  const confirmed = await askConfirm({
    title: kind === "custom" ? "删除自定义规则" : "删除排除规则",
    desc:
      kind === "custom"
        ? `将删除规则 ${name} 及其关联的排除项，删除后无法恢复，相关请求会重新接受该规则的检查。`
        : `将删除规则 ${name} 在路径 ${rule.path_prefix || ""} 下的排除，该路径会恢复检查。`,
    label: "确认删除",
  });
  if (!confirmed) return;
  button.disabled = true;
  try {
    await panelJSON(kind === "custom" ? "api/custom-rules" : "api/exclusions", {
      method: "DELETE",
      body: JSON.stringify({ ...rule, agent_id: selectedAgentID }),
    });
    await refreshWorkspace("rules");
    showStatus(
      kind === "custom"
        ? "已删除规则及其关联排除。"
        : "已删除排除，恢复路径检查。",
      false,
    );
  } catch (error) {
    showStatus(error.message, true);
    button.disabled = false;
  }
};

const managedListRoot = $("#managed-list");
managedListRoot?.addEventListener(
  "toggle",
  (event) => {
    const details = event.target;
    if (
      !details ||
      details.tagName !== "DETAILS" ||
      !details.dataset ||
      !details.dataset.groupKey
    )
      return;
    if (details.open) expandedManagedGroups.add(details.dataset.groupKey);
    else expandedManagedGroups.delete(details.dataset.groupKey);
  },
  true,
);

const updateQuotaMeter = (kind, count, maxCount) => {
  const quotaRoot = $("#" + kind + "-quota");
  const quotaText = $("#" + kind + "-quota-text");
  const quotaFill = $("#" + kind + "-quota-fill");
  const pct = Math.min(100, Math.round((count / maxCount) * 100));
  if (quotaText) quotaText.textContent = `${count} / ${maxCount}`;
  if (quotaFill) quotaFill.style.width = `${pct}%`;
  if (quotaRoot) {
    quotaRoot.dataset.level =
      count >= maxCount
        ? "full"
        : count >= Math.ceil(maxCount * 0.8)
          ? "warn"
          : "normal";
  }
};

const renderRules = () => {
  const managed = latestState?.managed_rules || managedRulesCache || [];
  if ($("#managed-count")) $("#managed-count").textContent = managed.length;
  syncExclusionRuleOptions();
  const managedSignature = managed
    .map((rule) => `${rule.id}|${rule.target}|${rule.needle}`)
    .join("\n");
  if (
    managedListRoot &&
    (managedSignature !== renderedManagedSignature ||
      !managedListRoot.childElementCount)
  ) {
    managedListRoot
      .querySelectorAll("details.managed-group[data-group-key]")
      .forEach((node) => {
        if (node.open) expandedManagedGroups.add(node.dataset.groupKey);
        else expandedManagedGroups.delete(node.dataset.groupKey);
      });
    renderedManagedSignature = managedSignature;
    managedListRoot.innerHTML = ruleGroups(managed)
      .map(
        (group) =>
          `<details class="managed-group" data-group-key="${group.key}"${
            expandedManagedGroups.has(group.key) ? " open" : ""
          }><summary><span><strong>${group.name}</strong><small>${group.copy}</small></span><span class="ui-badge ui-badge--plain">${group.rules.length} 项检测</span></summary><div class="managed-rows">${group.rules
            .map(
              (rule) =>
                `<div><span><strong>${escapeText(rule.id)}</strong><small>${targetLabel(rule.target)}</small></span><code>${escapeText(rule.needle)}</code></div>`,
            )
            .join("")}</div></details>`,
      )
      .join("");
  }
  [
    ["custom", MAX_CUSTOM_RULES],
    ["exclusion", MAX_EXCLUSIONS],
  ].forEach(([kind, maxCount]) => {
    const rules =
      (kind === "custom"
        ? latestState?.custom_rules
        : latestState?.exclusions) || [];
    if ($("#" + kind + "-count")) $("#" + kind + "-count").textContent = rules.length;
    updateQuotaMeter(kind, rules.length, maxCount);
    if ($("#" + kind + "-empty")) $("#" + kind + "-empty").hidden = rules.length > 0;
    const root = $("#" + kind + "-list");
    if (!root) return;
    root.replaceChildren();
    rules.forEach((rule) => {
      const item = document.createElement("li");
      item.className = "ui-record";
      const main = document.createElement("div");
      main.className = "ui-record__main";
      const title = document.createElement("p");
      title.className = "ui-record__title";
      title.textContent = rule.id || rule.rule_id || "";
      const meta = document.createElement("div");
      meta.className = "ui-record__meta";
      const metaText = document.createElement("span");
      metaText.className = "ui-tertiary";
      metaText.textContent =
        kind === "custom" ? targetLabel(rule.target) : "排除路径前缀";
      meta.append(metaText);
      main.append(title, meta);
      const actions = document.createElement("div");
      actions.className = "ui-record__actions";
      const code = document.createElement("code");
      code.className = "ui-mono";
      code.textContent = rule.needle || rule.path_prefix || "";
      const button = document.createElement("button");
      button.type = "button";
      button.className = "ui-btn ui-btn--danger-soft ui-btn--sm";
      button.textContent = "删除";
      button.title =
        kind === "custom" ? "删除规则及其关联排除" : "删除后恢复对此路径的检查";
      button.addEventListener("click", () => deleteRecord(kind, rule, button));
      actions.append(code, button);
      item.append(main, actions);
      root.append(item);
    });
  });
};

const renderCoverageBar = ({ total, blocking, observed, unprotected, disabled }) => {
  const wrap = $("#coverage-bar-wrap");
  const bar = $("#coverage-bar");
  const legend = $("#coverage-legend");
  if (!wrap || !bar || !legend) return;
  const sum = total || blocking + observed + unprotected + disabled;
  wrap.hidden = sum === 0;
  if (!sum) {
    bar.replaceChildren();
    legend.replaceChildren();
    return;
  }
  bar.setAttribute(
    "aria-label",
    `共 ${sum} 个入口：${blocking} 个拦截、${observed} 个仅检测、${unprotected} 个未挂载、${disabled} 个已停用`,
  );
  const segments = [
    { tone: "deny", count: blocking, label: `拦截 ${blocking}` },
    { tone: "observe", count: observed, label: `仅检测 ${observed}` },
    { tone: "unprotected", count: unprotected, label: `未挂载 ${unprotected}` },
    { tone: "disabled", count: disabled, label: `已停用 ${disabled}` },
  ].filter((item) => item.count > 0);
  bar.replaceChildren(
    ...segments.map((item) => {
      const seg = document.createElement("span");
      seg.className = "waf-coverage__seg";
      seg.dataset.tone = item.tone;
      seg.style.flexGrow = String(item.count);
      return seg;
    }),
  );
  legend.replaceChildren(
    ...segments.map((item) => {
      const el = document.createElement("span");
      el.className = "waf-coverage__item";
      const dot = document.createElement("span");
      dot.className = "waf-coverage__dot";
      dot.dataset.tone = item.tone;
      dot.setAttribute("aria-hidden", "true");
      const text = document.createElement("span");
      text.textContent = item.label;
      el.append(dot, text);
      return el;
    }),
  );
};

const updateHeaderPosture = ({ gap, observed, blocking }) => {
  if (!headerPosture) return;
  headerPosture.hidden = false;
  if (gap) {
    headerPosture.className = "ui-badge ui-badge--warning";
    headerPosture.textContent = "有防护缺口";
  } else if (observed) {
    headerPosture.className = "ui-badge ui-badge--info";
    headerPosture.textContent = "观察模式为主";
  } else if (blocking) {
    headerPosture.className = "ui-badge ui-badge--success";
    headerPosture.textContent = "拦截已启用";
  } else {
    headerPosture.className = "ui-badge ui-badge--plain";
    headerPosture.textContent = "无可用入口";
  }
};

const buildRecentEventsTable = (events) => {
  const wrap = document.createElement("div");
  wrap.className = "ui-table-wrap waf-table-wrap";
  const table = document.createElement("table");
  table.className = "ui-table waf-events-table";
  table.setAttribute("aria-label", "最近安全事件");
  const head = document.createElement("thead");
  const headerRow = document.createElement("tr");
  [
    { text: "时间" },
    { text: "站点 / 路径" },
    { text: "命中规则 / 原因" },
    { text: "处理结果" },
    { text: "操作", srOnly: true, actionCol: true },
  ].forEach((col) => {
    const th = document.createElement("th");
    th.scope = "col";
    if (col.actionCol) th.className = "waf-table-actions";
    if (col.srOnly) {
      const span = document.createElement("span");
      span.className = "ui-sr-only";
      span.textContent = col.text;
      th.append(span);
    } else {
      th.textContent = col.text;
    }
    headerRow.append(th);
  });
  head.append(headerRow);
  const body = document.createElement("tbody");
  events.forEach((event) => body.append(eventRow(event)));
  table.append(head, body);
  wrap.append(table);
  return wrap;
};

const renderOverview = () => {
  const coverage = latestState?.coverage || {};
  const total = coverage.total || 0;
  const unprotected = coverage.unprotected || 0;
  const observed = coverage.observe || 0;
  const blocking = coverage.deny || 0;
  const disabled = coverage.disabled || 0;
  const gap = unprotected + disabled;
  if ($("#protection-title")) {
    $("#protection-title").textContent = gap
      ? `${gap} 个入口需要处理防护缺口`
      : observed
        ? "防护已启用，仍有入口处于仅检测"
        : blocking
          ? "当前节点已配置请求拦截"
          : "当前节点还没有可用的防护入口";
  }
  const banner = $("#protection-banner");
  if (banner) {
    banner.dataset.state = gap
      ? "warning"
      : observed
        ? "info"
        : blocking
          ? "ready"
          : "empty";
  }
  if ($("#protection-copy")) {
    $("#protection-copy").textContent =
      `${blocking} 个入口检测并拦截 · ${observed} 个入口仅检测 · ` +
      `${unprotected} 个入口未挂载 · ${disabled} 个入口已停用。模式以节点实际应用的配置为准。`;
  }
  renderCoverageBar({ total, blocking, observed, unprotected, disabled });
  updateHeaderPosture({ gap, observed, blocking });

  const available = !eventFailure && latestState?.events_available === true;
  ["deny", "observe", "skip"].forEach((mode) => {
    const node = $("#stat-" + mode);
    if (node) {
      node.textContent = available ? (latestEvents?.summary?.[mode] ?? 0) : "—";
    }
  });
  const status = $("#event-source-status");
  if (status) {
    status.dataset.state = eventFailure ? "warning" : "info";
    status.textContent =
      eventFailure ||
      "统计仅基于宿主返回的近期记录，可能不完整；现有接口不提供采集健康状态。";
  }
  const attention = [];
  if (unprotected)
    attention.push({
      title: `${unprotected} 个入口存在防护缺口`,
      copy: "这些入口的请求没有经过 Web 防火墙检查。先到防护范围确认挂载。",
      tab: "scope",
      label: "检查入口",
    });
  if (disabled)
    attention.push({
      title: `${disabled} 个入口已停用`,
      copy: "停用的入口不再接受检查；确认后重新启用或删除入口。",
      tab: "scope",
      label: "检查范围",
    });
  if (observed)
    attention.push({
      title: `${observed} 个入口只检测、不拦截`,
      copy: "先检查误报；确认业务正常后启用拦截。",
      tab: "scope",
      label: "检查模式",
    });
  if (!available)
    attention.push({
      title: "检测结果尚不能完整确认",
      copy: status ? status.textContent : "",
      tab: "events",
      label: "查看事件",
    });
  if (latestEvents?.summary?.skip)
    attention.push({
      title: "存在未完成的请求检查",
      copy: "请求体截断或来源无法验证，都需要进一步排查。",
      mode: "skip",
      label: "调查原因",
    });
  const root = $("#attention-list");
  if (root) {
    root.replaceChildren();
    if (!attention.length) {
      const item = document.createElement("li");
      item.className = "waf-attention__empty";
      const mark = document.createElement("span");
      mark.className = "waf-status-icon";
      mark.dataset.tone = "success";
      mark.setAttribute("aria-hidden", "true");
      mark.textContent = "✓";
      const copy = document.createElement("div");
      const strong = document.createElement("strong");
      strong.textContent = "当前没有待处理的配置问题";
      const detail = document.createElement("p");
      detail.textContent = "请持续查看安全事件，留意误报和检查失败。";
      copy.append(strong, detail);
      item.append(mark, copy);
      root.append(item);
    }
    attention.forEach((task) => {
      const item = document.createElement("li");
      item.className = "waf-attention__item";
      const mark = document.createElement("span");
      mark.className = "waf-status-icon";
      mark.dataset.tone = "warning";
      mark.setAttribute("aria-hidden", "true");
      mark.textContent = "!";
      const copy = document.createElement("div");
      const strong = document.createElement("strong");
      strong.textContent = task.title;
      const detail = document.createElement("p");
      detail.textContent = task.copy;
      copy.append(strong, detail);
      const button = document.createElement("button");
      button.type = "button";
      button.className = "ui-btn ui-btn--ghost ui-btn--sm";
      button.textContent = `${task.label} →`;
      button.addEventListener("click", () =>
        task.mode ? showEvents(task.mode) : switchTab(task.tab),
      );
      item.append(mark, copy, button);
      root.append(item);
    });
  }
  const managed = latestState?.managed_rules || managedRulesCache || [];
  if ($("#capability-list")) {
    $("#capability-list").innerHTML = ruleGroups(managed)
      .map(
        (group) =>
          `<div class="waf-capability"><span class="waf-status-icon" data-tone="success" aria-hidden="true">✓</span><span class="waf-capability__copy"><strong>${group.name}</strong><small>${group.copy}</small></span><span class="ui-badge ui-badge--plain">${group.rules.length}</span></div>`,
      )
      .join("");
  }
  if ($("#policy-summary")) {
    $("#policy-summary").textContent =
      `${managed.length} 项内置检测 · ` +
      `${latestState?.custom_rules?.length || 0} 条自定义规则 · ` +
      `${latestState?.exclusions?.length || 0} 项排除`;
  }
  const recent = $("#recent-events");
  if (!recent) return;
  recent.replaceChildren();
  const events = (latestEvents?.recent || latestEvents?.events || []).slice(
    0,
    5,
  );
  if (eventFailure || !events.length) {
    const empty = document.createElement("p");
    empty.className = "ui-empty waf-inline-empty";
    empty.textContent =
      eventFailure || "宿主当前没有返回相关记录，不能据此判断未发生攻击。";
    recent.append(empty);
  } else {
    recent.append(buildRecentEventsTable(events));
  }
};

const renderWorkspace = async (requestedScope = "all") => {
  const sequence = ++requestSequence;
  if (activeStateController) {
    activeStateController.abort();
    activeStateController = null;
  }
  setLoading(true, "正在加载防护状态…");
  hideFailure();
  showStatus("", false);
  if (!selectedAgentID) {
    setLoading(false);
    showContext("node-empty");
    if (mainApp) mainApp.dataset.ready = "true";
    return;
  }

  const scope = latestState ? requestedScope : "all";
  const includeEntries = scope === "all" || scope === "entries";
  const includeEvents = scope === "all" || scope === "events";
  const includeManaged = !managedRulesCache;

  const query = new URLSearchParams({
    agent_id: selectedAgentID,
  });
  if (includeEntries || includeEvents) {
    query.set("page_size", "10");
  }
  if (includeEntries) {
    query.set("entry_page", listState.entry.page);
    query.set("entry_query", listState.entry.query);
    query.set("entry_mode", listState.entry.mode);
  } else {
    query.set("include_entries", "false");
  }
  if (includeEvents) {
    query.set("event_page", listState.event.page);
    query.set("event_query", listState.event.query);
    if (listState.event.path) query.set("event_path", listState.event.path);
    const sinceISO = eventSinceTimestamp(listState.event.since);
    if (sinceISO) query.set("event_since", sinceISO);
    query.set("event_mode", listState.event.mode);
  } else {
    query.set("include_events", "false");
  }
  if (!includeManaged) {
    query.set("include_managed", "false");
  }

  const controller =
    typeof AbortController === "function" ? new AbortController() : null;
  activeStateController = controller;

  try {
    const payload = await panelJSON(
      `api/state?${query}`,
      controller ? { signal: controller.signal } : {},
    );
    if (sequence !== requestSequence) return;
    if (includeManaged && Array.isArray(payload.managed_rules)) {
      managedRulesCache = payload.managed_rules;
    }
    const previous = latestState || {};
    const merged = {
      ...previous,
      ready: payload.ready,
      default_mode: payload.default_mode ?? previous.default_mode,
      custom_rules: payload.custom_rules || [],
      exclusions: payload.exclusions || [],
      managed_rules: managedRulesCache || payload.managed_rules || [],
      error: payload.error || "",
      notice: payload.notice ?? previous.notice,
      access: payload.access ?? previous.access,
    };
    if (includeEntries) {
      merged.entries = payload.entries || [];
      merged.entries_page = payload.entries_page;
      merged.coverage = payload.coverage || {};
    }
    if (includeEvents) {
      merged.events_available = payload.events_available;
      merged.events = payload.events || [];
      merged.events_page = payload.events_page;
      merged.recent_events = payload.recent_events || [];
      merged.event_summary = payload.event_summary || {};
      latestEvents = {
        events: payload.events || [],
        recent: payload.recent_events || [],
        summary: payload.event_summary || {},
        ...payload.events_page,
      };
      eventFailure = payload.events_available
        ? null
        : "宿主事件记录暂时不可用。";
    }
    latestState = merged;

    if (latestState.ready === false) {
      showContext("unavailable");
      if (mainApp) mainApp.dataset.ready = "true";
      return;
    }
    showContext("");
    if (includeEntries) {
      renderEntries(latestState.entries || []);
      renderPagination("entry", latestState.entries_page);
    }
    if (includeEvents) {
      renderEvents();
    }
    if (scope === "all" || scope === "rules" || includeManaged) {
      renderRules();
    }
    renderOverview();
    if (mainApp) mainApp.dataset.ready = "true";
    if (latestState.error) showStatus(latestState.error, true);
  } catch (error) {
    if (error && error.name === "AbortError") return;
    throw error;
  } finally {
    if (activeStateController === controller) {
      activeStateController = null;
    }
    if (sequence === requestSequence) setLoading(false);
  }
};

let refreshInFlight = 0;

const refreshWorkspace = async (scope = "all") => {
  const refreshButton = $("#refresh-state");
  refreshInFlight += 1;
  if (refreshButton) {
    refreshButton.disabled = true;
    refreshButton.setAttribute("aria-busy", "true");
    refreshButton.textContent = "正在刷新…";
  }
  try {
    await renderWorkspace(scope);
  } catch (error) {
    if (error && error.name === "AbortError") return;
    console.error("[waf] refresh failed", error);
    if (failureCopy(error).kind === "denied") showFailure(error);
    else {
      if (refreshInFlight <= 1) setLoading(false);
      showStatus(failureCopy(error).desc, true);
    }
  } finally {
    refreshInFlight = Math.max(0, refreshInFlight - 1);
    if (refreshInFlight === 0 && refreshButton) {
      refreshButton.disabled = false;
      refreshButton.removeAttribute("aria-busy");
      refreshButton.textContent = "刷新数据";
    }
  }
};
$("#refresh-state")?.addEventListener("click", () => refreshWorkspace("all"));

const applySearch = (kind) => {
  if (searchTimers[kind]) {
    clearTimeout(searchTimers[kind]);
    searchTimers[kind] = null;
  }
  listState[kind].page = 1;
  listState[kind].query = ($("#" + kind + "-query")?.value || "").trim();
  listState[kind].mode = $("#" + kind + "-mode")?.value || "";
  if (kind === "event") {
    listState.event.path = ($("#event-path")?.value || "").trim();
    listState.event.since = $("#event-since")?.value || "";
  }
  refreshWorkspace(kind === "event" ? "events" : "entries");
};

const scheduleSearch = (kind) => {
  if (searchTimers[kind]) clearTimeout(searchTimers[kind]);
  searchTimers[kind] = setTimeout(() => {
    searchTimers[kind] = null;
    applySearch(kind);
  }, SEARCH_DEBOUNCE_MS);
};

["entry", "event"].forEach((kind) => {
  const search = (event) => {
    event?.preventDefault();
    applySearch(kind);
  };
  $("#" + kind + "-search-form")?.addEventListener("submit", search);
  $("#" + kind + "-mode")?.addEventListener("change", search);
  $("#" + kind + "-query")?.addEventListener("input", () =>
    scheduleSearch(kind),
  );
  if (kind === "event") {
    $("#event-since")?.addEventListener("change", search);
    $("#event-path")?.addEventListener("input", () => scheduleSearch("event"));
  }
});

agentPicker.onChange = async (value) => {
  const next = String(value || "");
  if (next === selectedAgentID) return;
  if (hasDirtyRuleForm()) {
    const discard = await askConfirm({
      title: "改动尚未保存",
      desc: "切换节点会关闭规则表单。丢弃后已填写的内容会被清空，规则不会被添加。",
      label: "丢弃并切换",
    });
    if (!discard) {
      agentPicker.setValue(selectedAgentID);
      return;
    }
  }
  if (searchTimers.entry) {
    clearTimeout(searchTimers.entry);
    searchTimers.entry = null;
  }
  if (searchTimers.event) {
    clearTimeout(searchTimers.event);
    searchTimers.event = null;
  }
  closeRuleDialog();
  selectedAgentID = next;
  if (eventDialog?.open) eventDialog.close();
  settleConfirm(false);
  if (workspaceNode) workspaceNode.hidden = true;
  latestState = null;
  latestEvents = null;
  eventFailure = null;
  ["entry", "event"].forEach((kind) => {
    listState[kind] =
      kind === "event"
        ? { page: 1, query: "", path: "", since: "", mode: "" }
        : { page: 1, query: "", mode: "" };
    if ($("#" + kind + "-query")) $("#" + kind + "-query").value = "";
    if ($("#" + kind + "-mode")) $("#" + kind + "-mode").value = "";
  });
  if ($("#event-path")) $("#event-path").value = "";
  if ($("#event-since")) $("#event-since").value = "";
  const url = new URL(window.location.href);
  if (selectedAgentID) url.searchParams.set("agent_id", selectedAgentID);
  else url.searchParams.delete("agent_id");
  window.history.replaceState({}, "", url);
  await refreshWorkspace("all");
};

[
  ["#global-observe", "observe"],
  ["#global-deny", "deny"],
].forEach(([selector, mode]) => {
  $(selector)?.addEventListener("click", async () => {
    if (mode === "deny") {
      const confirmed = await askConfirm({
        title: "切换为检测并拦截",
        desc: "将把当前节点的已挂载入口切为检测并拦截：命中规则的请求会立即被拒绝，可随时切回仅检测。",
        label: "确认切换",
      });
      if (!confirmed) return;
    }
    if (globalObserve) globalObserve.disabled = true;
    if (globalDeny) globalDeny.disabled = true;
    try {
      await panelJSON("api/entries/mode-all", {
        method: "POST",
        body: JSON.stringify({ agent_id: selectedAgentID, mode }),
      });
      await refreshWorkspace("entries");
      showStatus("已更新当前节点的入口模式。", false);
    } catch (error) {
      await refreshWorkspace("entries");
      showStatus(`${error.message} 部分入口可能已更新，请检查当前状态。`, true);
    } finally {
      if (globalObserve) globalObserve.disabled = false;
      if (globalDeny) globalDeny.disabled = false;
    }
  });
});

const bindEventDialog = () => {
  document
    .querySelectorAll("[data-close-event]")
    .forEach((button) =>
      button.addEventListener("click", () => closeKitDialog(eventDialog)),
    );
};

const bindRuleDialog = () => {
  document
    .querySelectorAll("#close-rule-dialog,[data-close-dialog]")
    .forEach((button) =>
      button.addEventListener("click", () => void requestRuleDialogClose()),
    );
  ruleDialog?.addEventListener(
    "click",
    (event) => {
      if (event.target !== ruleDialog) return;
      event.stopImmediatePropagation();
      event.preventDefault();
      void requestRuleDialogClose();
    },
    true,
  );
  ruleDialog?.addEventListener("cancel", (event) => {
    event.preventDefault();
    void requestRuleDialogClose();
  });
  ruleDialog?.addEventListener("keydown", (event) => {
    if (event.key !== "Escape" || event.isComposing) return;
    if (confirmDialog?.open) return;
    event.preventDefault();
    event.stopPropagation();
    void requestRuleDialogClose();
  });
};
bindRuleDialog();
bindEventDialog();

[
  [customForm, "api/custom-rules"],
  [exclusionForm, "api/exclusions"],
].forEach(([form, path]) => {
  form?.addEventListener("submit", async (event) => {
    event.preventDefault();
    const submit = form.querySelector("[type=submit]");
    if (submit.disabled) return;
    submit.disabled = true;
    submit.setAttribute("aria-busy", "true");
    const alert = $("#rule-dialog-error");
    if (alert) {
      alert.hidden = true;
      alert.textContent = "";
    }
    clearFormFieldErrors(form);
    try {
      const body = Object.fromEntries(new FormData(form));
      body.agent_id = selectedAgentID;
      await panelJSON(path, { method: "POST", body: JSON.stringify(body) });
      closeRuleDialog();
      await refreshWorkspace("rules");
      showStatus("规则已添加。", false);
    } catch (error) {
      showSubmitError(form, alert, error);
    } finally {
      submit.disabled = false;
      submit.removeAttribute("aria-busy");
    }
  });
});

if (
  window.NREUI &&
  window.NREUI.i18n &&
  typeof window.NREUI.i18n.onChange === "function"
) {
  window.NREUI.i18n.onChange(() => {
    agentPicker.refresh();
    if (latestState && latestState.ready !== false) {
      renderEvents();
      renderOverview();
      if (eventDialog?.open && detailEvent) {
        renderEventDetailContent(detailEvent);
      }
    }
  });
}

if (typeof window.addEventListener === "function") {
  window.addEventListener("beforeunload", (event) => {
    if (!hasDirtyRuleForm()) return;
    event.preventDefault();
    event.returnValue = "";
  });
}

$("#app-unavailable-retry")?.addEventListener("click", () => void start());
$("#app-denied-retry")?.addEventListener("click", () => void start());

const start = async () => {
  setLoading(true, "正在加载防护状态…");
  hideFailure();
  try {
    await loadAgents();
    await renderWorkspace("all");
  } catch (error) {
    if (error && error.name === "AbortError") return;
    console.error("[waf] start failed", error);
    showFailure(error);
  } finally {
    setLoading(false);
  }
};
start();
