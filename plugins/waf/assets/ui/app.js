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
      "统一管理防护档位、场景预设、内置与自定义规则、频控封禁、入口覆盖及在线模拟排障。": "Manage protection profiles, scenario presets, built-in and custom rules, rate limits, active bans, entry overlays, and dry-run simulation.",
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
      "频控与封禁": "Rate Limit & Bans",
      "模拟测试": "Simulator",
      "刷新数据": "Refresh",
      "正在刷新…": "Refreshing...",
      "当前节点 · 基础请求防护": "Current Node · Basic Request Protection",
      "当前节点 · 深度请求防护": "Current Node · Deep Request Protection",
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
      "实例全局默认策略": "Instance Global Default Policy",
      "作用于新建或未单独覆盖的 HTTP 入口，可按入口精细覆盖。": "Applies to new or non-overridden HTTP entries; individual entries can override these settings.",
      "实例默认模式": "Default Mode",
      "仅检测（观察中）": "Detect Only (Observe)",
      "关闭": "Off",
      "防护档位": "Protection Profile",
      "宽松（默认阈值 8）": "Relaxed (Default Threshold 8)",
      "平衡（默认阈值 5）": "Balanced (Default Threshold 5)",
      "严格（默认阈值 3）": "Strict (Default Threshold 3)",
      "异常评分阈值": "Anomaly Score Threshold",
      "0 表示跟随档位默认": "0 uses profile default",
      "0 表示跟随当前档位默认阈值": "0 uses the active profile default threshold",
      "请求体检查窗口": "Body Inspection Window",
      "8 KiB（默认）": "8 KiB (Default)",
      "大请求体超窗处置": "Truncated Body Action",
      "仅检前缀并在未命中时静默放行": "Inspect prefix and allow silently if clean",
      "仅检前缀并记录检查未完成事件": "Inspect prefix and log skipped event",
      "拒绝超出检查窗口的请求体": "Deny requests exceeding body window",
      "保存全局策略": "Save Global Policy",
      "全局策略已保存。": "Global policy saved.",
      "一键场景预设": "Scenario Presets",
      "按业务类型快速应用推荐档位、大请求体策略与动态封禁，应用前可预览变更。": "Apply recommended profile, body window, and adaptive ban settings per workload with change preview.",
      "应用预设": "Apply Preset",
      "确认应用预设": "Confirm Preset Application",
      "应用": "Apply",
      "需要关注": "Needs Attention",
      "先解决影响防护效果的问题。": "Resolve issues affecting protection coverage first.",
      "当前检测能力": "Active Detection Capabilities",
      "内置基础特征与自定义规则共同检查请求。": "Built-in baseline signatures and custom rules inspect incoming requests together.",
      "内置多层解码规则库与自定义规则协同评分判定。": "Built-in multi-layer decoding ruleset and custom rules evaluate requests with anomaly scoring.",
      "查看防护策略": "View Policies",
      "命中聚合洞察": "Top Threat Aggregations",
      "统计聚合仅基于当前宿主事件窗口内返回的记录，不代表全历史统计。点击条目可筛选安全事件。": "Aggregations reflect only events in the current host window, not all-time history. Click any item to filter events.",
      "统计聚合仅基于当前宿主事件窗口内返回的记录，不代表全历史统计。": "Aggregations reflect only events in the current host window, not all-time history.",
      "高频命中规则": "Top Matched Rules",
      "攻击分类分布": "Top Attack Categories",
      "高频受攻击路径": "Top Targeted Paths",
      "高频攻击来源": "Top Sources",
      "暂无聚合数据": "No aggregation data",
      "最近安全事件": "Recent Security Events",
      "从处理结果追溯命中规则，定位误报。": "Trace matched rules from dispositions to identify false positives.",
      "从处理结果追溯命中规则、来源地址与脱敏载荷，定位误报。": "Trace matched rules, source IP, and redacted payloads from dispositions to diagnose false positives.",
      "查看全部事件": "View All Events",
      "查看命中与跳过事件，区分已拦截、仅检测和未完成检查。": "Inspect matched and skipped events across blocked, detect-only, and incomplete outcomes.",
      "查看命中与跳过事件，支持多维筛选、服务端游标翻页、追踪号复制与三选一快捷排除。": "Inspect matched and skipped events with multi-filter search, cursor pagination, event ID copy, and 3-way quick exclusions.",
      "搜索安全事件": "Search security events",
      "搜索站点、路径或规则 ID": "Search site, path, or rule ID",
      "搜索追踪号、站点、路径、来源或规则": "Search event ID, site, path, source, or rule",
      "请求路径": "Request Path",
      "按路径筛选，如 /api/": "Filter by path, e.g. /api/",
      "规则分类": "Category",
      "全部分类": "All Categories",
      "SQL 注入": "SQL Injection",
      "跨站脚本 (XSS)": "Cross-Site Scripting (XSS)",
      "命令与代码注入": "Command & Code Injection (RCE)",
      "路径穿越与文件包含": "Path Traversal & LFI",
      "SSRF 服务端请求伪造": "SSRF",
      "XXE 外部实体注入": "XXE",
      "模板注入 (SSTI)": "Template Injection (SSTI)",
      "敏感文件探测": "Sensitive File Probing",
      "扫描器与恶意爬虫": "Scanner & Malicious Bots",
      "HTTP 协议异常": "HTTP Protocol Anomaly",
      "按规则 ID 筛选": "Filter by rule ID",
      "来源地址": "Source Address",
      "按来源 IP 筛选": "Filter by source IP",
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
      "筛选": "Filter",
      "重置": "Reset",
      "暂无可用的事件记录": "No event records available",
      "宿主当前未返回相关记录，不能据此判断未发生攻击。": "The host returned no matching records; this does not guarantee no attacks occurred.",
      "宿主当前没有返回相关记录，不能据此判断未发生攻击。": "The host returned no records; this does not guarantee no attacks occurred.",
      "时间": "Time",
      "站点 / 路径": "Site / Path",
      "命中规则 / 原因": "Matched Rule / Reason",
      "操作": "Actions",
      "先了解检测内容，再为业务添加规则或精确排除。": "Understand active signatures before adding custom rules or narrow exclusions.",
      "按需调整内置托管规则、编排千条级多条件/安全正则自定义规则与多维排除。": "Tune built-in managed rules, author multi-condition safe-regex custom rules, and manage multi-dimensional exclusions.",
      "添加自定义规则": "Add Custom Rule",
      "编辑自定义规则": "Edit Custom Rule",
      "内置检测": "Built-in Detection",
      "自定义规则": "Custom Rules",
      "排除规则": "Exclusions",
      "自定义规则额度": "Custom Rule Quota",
      "排除规则额度": "Exclusion Rule Quota",
      "内置托管规则库覆盖 10 类常见攻击面并支持多层规范化解码与异常评分。可按分类组或单条规则覆盖状态（继承 / 拦截 / 仅检测 / 关闭）。": "Managed rules cover 10 attack categories with multi-layer normalization and anomaly scoring. Override by group or individual rule (Inherit / Deny / Observe / Off).",
      "按规则分类组批量覆盖状态": "Override status by rule category group",
      "搜索内置规则": "Search managed rules",
      "搜索规则 ID、名称、说明或特征": "Search rule ID, name, description, or pattern",
      "最低档位": "Min Profile",
      "全部档位": "All Profiles",
      "宽松 (relaxed)": "Relaxed",
      "平衡 (balanced)": "Balanced",
      "严格 (strict)": "Strict",
      "全部目标": "All Targets",
      "HTTP 方法": "HTTP Method",
      "内置规则分页": "Managed rules pagination",
      "继承档位": "Inherit",
      "强制拦截": "Force Deny",
      "已覆盖": "Overridden",
      "规则组覆盖已更新。": "Rule group override updated.",
      "内置规则覆盖已更新。": "Managed rule override updated.",
      "没有符合条件的内置规则。": "No managed rules match the current filters.",
      "搜索自定义规则": "Search custom rules",
      "搜索规则 ID、名称、备注或条件值": "Search rule ID, name, note, or condition value",
      "动作筛选": "Filter by action",
      "全部动作": "All Actions",
      "拦截": "Deny",
      "白名单跳过": "Allow Skip",
      "累加异常分": "Add Anomaly Score",
      "状态筛选": "Filter by status",
      "已启用": "Enabled",
      "已停用": "Disabled",
      "批量导入": "Bulk Import",
      "导出 JSON": "Export JSON",
      "批量启用": "Enable Selected",
      "批量停用": "Disable Selected",
      "批量删除": "Delete Selected",
      "自定义规则分页": "Custom rules pagination",
      "自定义规则作用于当前插件实例的所有节点，支持多条件组合、线性时间安全正则、CIDR 与独立动作。": "Custom rules apply across all nodes in this plugin instance, supporting multi-condition logic, linear-time safe regex, CIDR, and independent actions.",
      "还没有自定义规则，内置检测仍然生效。": "No custom rules yet; built-in detection remains active.",
      "搜索排除规则": "Search exclusions",
      "搜索排除 ID、规则、路径、方法或站点": "Search exclusion ID, rule, path, method, or host",
      "规则组筛选": "Filter by rule group",
      "全部规则组": "All Rule Groups",
      "排除规则分页": "Exclusions pagination",
      "支持按单条规则、规则分类组、路径前缀/精确路径、HTTP 方法、入口或域名组合排除误报，作用于实例所有节点。": "Exclude false positives by rule ID, rule group, exact path or prefix, HTTP method, entry, or host across all nodes.",
      "还没有排除规则。可从安全事件详情中定位并处理误报。": "No exclusions yet. Open a security event to create an exclusion for a false positive.",
      "HTTP 入口": "HTTP Entries",
      "按入口快速切换观察/拦截，或打开高级覆盖独立配置档位、阈值、专属排除与频控。": "Quickly switch Observe/Deny per entry, or open Advanced Overlay for per-entry profile, threshold, exclusions, and rate limits.",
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
      "高级覆盖": "Advanced Overlay",
      "已配置高级覆盖": "Custom Overlay",
      "仅检测和检测并拦截有什么区别？": "What is the difference between Detect Only and Detect & Block?",
      "仅检测（观察中）：": "Detect Only (Observing): ",
      "命中规则后记录并放行。用于上线验证和误报排查，观察中不会阻止攻击。": "Logs matched requests while allowing them through. Ideal for rollout verification and tuning false positives.",
      "检测并拦截：": "Detect & Block: ",
      "拒绝命中规则的请求，正常请求继续通行。完成业务验证后再启用。": "Blocks requests matching rules while normal traffic passes. Enable after validating your workloads.",
      "批量切换只影响当前节点的入口，插件实例默认模式保持不变；快速切换模式时保留已配置的高级覆盖字段。": "Bulk mode changes affect only this node's entries; instance defaults stay unchanged and structured entry overlays are preserved.",
      "频控与临时封禁基于节点本地原子状态生效，不跨节点同步。": "Rate limits and temporary bans use node-local atomic state and do not sync across nodes.",
      "QPS 与动态频控规则": "QPS & Dynamic Rate-Limit Rules",
      "按路径前缀、方法或入口限制单源与全局请求速率，超限时自动降速或触发阶梯临时封禁并返回 429。": "Limit per-source and global request rates by path prefix, method, or entry with dynamic degradation, tiered bans, and HTTP 429.",
      "添加频控规则": "Add Rate Rule",
      "编辑频控规则": "Edit Rate Rule",
      "还没有 QPS 频控规则。可为登录、搜索或高频 API 路径添加精细限速。": "No QPS rate-limit rules yet. Add rules to protect login, search, or high-frequency API endpoints.",
      "频控规则列表": "Rate-limit rules list",
      "规则 ID / 范围": "Rule ID / Scope",
      "单源 / 全局配额": "Source / Global Quota",
      "降速与阶梯封禁": "Degrade & Tiered Ban",
      "状态": "Status",
      "异常分与违规动态封禁": "Adaptive Score & Violation Ban",
      "同一来源在滑动窗口内多次触发 WAF 攻击或累计异常分达标时，自动触发阶梯式临时封禁。": "Automatically apply tiered temporary bans when a source repeatedly triggers WAF rules or exceeds the anomaly score threshold within a sliding window.",
      "启用异常分与违规动态临时封禁": "Enable adaptive score & violation temporary bans",
      "统计窗口（秒）": "Window (sec)",
      "累计异常分阈值": "Score Threshold",
      "违规次数阈值": "Violation Threshold",
      "降速惩罚倍率": "Slowdown Factor",
      "阶梯封禁时长（秒，逗号分隔最多 4 级）": "Tiered Ban Durations (sec, comma-separated, max 4)",
      "例如 60, 300, 1800": "e.g. 60, 300, 1800",
      "封禁触发时自动返回 HTTP 429 与精确 Retry-After 响应头。": "Active bans automatically respond with HTTP 429 and an exact Retry-After header.",
      "保存动态封禁设置": "Save Adaptive Ban Settings",
      "动态封禁设置已保存。": "Adaptive ban settings saved.",
      "节点活跃临时封禁": "Active Node Temporary Bans",
      "实时查看当前节点内存中的活跃临时封禁（waf:ban:），支持一键在线解封。": "Inspect active in-memory temporary bans (waf:ban:) on this node and unban sources online.",
      "刷新封禁列表": "Refresh Bans",
      "当前节点没有活跃的临时封禁记录。": "No active temporary bans on this node.",
      "活跃封禁列表": "Active bans list",
      "触发规则 / 原因": "Rule / Reason",
      "阶梯 / 节点": "Tier / Node",
      "剩余时长": "Remaining TTL",
      "解封": "Unban",
      "确认解封": "Confirm Unban",
      "已解除临时封禁。": "Temporary ban removed.",
      "纯模拟测试，不会产生真实拦截事件或修改运行状态": "Dry-run only: produces no real events or state changes",
      "在线请求模拟测试器": "Online Request Dry-Run Simulator",
      "使用与 Rust WASM 引擎同源的解码、正则、评分与排除逻辑实时验证策略效果。": "Validate policies in real time using the exact decoding, safe regex, anomaly scoring, and exclusion logic of the Rust WASM engine.",
      "快捷样本：": "Quick Payloads:",
      "XSS 脚本": "XSS Script",
      "路径穿越 LFI": "Path Traversal (LFI)",
      "命令注入 RCE": "Command Injection (RCE)",
      "正常 JSON": "Benign JSON",
      "快捷测试样本": "Quick test payloads",
      "目标入口策略": "Target Entry Policy",
      "全局默认策略": "Global Default Policy",
      "请求主机 (Host)": "Host Header",
      "例如 api.example.com": "e.g. api.example.com",
      "模拟来源 IP": "Simulated Source IP",
      "例如 203.0.113.10": "e.g. 203.0.113.10",
      "例如 /api/v1/search": "e.g. /api/v1/search",
      "查询参数（不含 ?）": "Query String (without ?)",
      "例如 id=1&q=test": "e.g. id=1&q=test",
      "请求头（每行一条 Header: Value）": "Headers (one Header: Value per line)",
      "请求体": "Request Body",
      "输入 JSON、表单或待测载荷": "Enter JSON, form data, or test payload",
      "模拟请求体超出检查窗口被截断": "Simulate truncated request body exceeding window",
      "清空输入": "Clear",
      "运行模拟测试": "Run Simulation",
      "正在模拟…": "Simulating...",
      "模拟评估结果": "Simulation Result",
      "展示最终处置、累计异常分、逐条命中轨迹、排除依据与规范化解码视图。": "Shows final decision, anomaly score, matched rule trace, exclusions applied, and normalized views.",
      "填写左侧请求参数或选择快捷样本后，点击“运行模拟测试”查看实时判定结果。": "Fill in the request parameters or pick a quick payload, then click Run Simulation.",
      "放行 (ALLOW)": "ALLOW",
      "仅检测 (OBSERVE)": "OBSERVE",
      "拦截 (DENY)": "DENY",
      "生效模式": "Effective Mode",
      "生效档位": "Effective Profile",
      "响应状态码": "HTTP Status",
      "累计异常分 / 阈值": "Anomaly Score / Threshold",
      "命中规则轨迹": "Matched Rules Trace",
      "未命中任何规则": "No rules matched",
      "命中排除项": "Excluded By",
      "规范化解码视图": "Normalized Decoding Views",
      "脱敏命中载荷片段": "Redacted Matched Sample",
      "敏感凭据已在产源和宿主侧双重脱敏": "Sensitive credentials are redacted at source and host",
      "防护规则": "Protection Rule",
      "支持多条件组合、线性时间安全正则、CIDR 与独立动作配置。": "Supports multi-condition logic, linear-time safe regex, CIDR matching, and independent actions.",
      "规则 ID": "Rule ID",
      "例如 block-admin": "e.g. block-admin",
      "小写字母开头，可含小写字母、数字和连字符（最长 48 字符）。": "Start with a lowercase letter; lowercase letters, digits, and hyphens only (max 48 chars).",
      "规则名称（可选）": "Rule Name (optional)",
      "例如 拦截后台异常访问": "e.g. Block suspicious admin access",
      "命中动作": "Action",
      "拦截 (deny)": "Deny",
      "仅检测 (observe)": "Observe",
      "白名单跳过 (allow_skip)": "Allow / Skip",
      "累加异常分 (score)": "Add Score",
      "条件组合逻辑": "Condition Logic",
      "满足全部条件 (ALL / AND)": "Match ALL conditions (AND)",
      "满足任一条件 (ANY / OR)": "Match ANY condition (OR)",
      "优先级（数值越小越先执行）": "Priority (lower runs first)",
      "异常分值（1–100，可选）": "Anomaly Score (1–100, optional)",
      "跳过指定规则 ID（留空则跳过全部后续检查）": "Skip Specific Rule ID (blank skips all remaining checks)",
      "跳过指定规则 ID（留空则按规则组或跳过全部）": "Skip Specific Rule ID (blank uses skip groups or skips all)",
      "例如 managed-xss-script（可留空）": "e.g. managed-xss-script (optional)",
      "跳过指定规则组（均留空时跳过全部后续检查）": "Skip Specific Rule Groups (leave both blank to skip all remaining checks)",
      "原始视图": "Raw View",
      "前缀匹配": "Prefix",
      "精确匹配": "Exact",
      "例如 managed-xss-script（留空跳过全部）": "e.g. managed-xss-script (blank skips all)",
      "备注说明（可选）": "Description (optional)",
      "记录规则用途或关联工单": "Describe purpose or ticket reference",
      "启用此规则": "Enable this rule",
      "匹配条件（最多 8 条）": "Match Conditions (up to 8)",
      "添加条件": "Add Condition",
      "保存规则": "Save Rule",
      "取消": "Cancel",
      "添加排除规则": "Add Exclusion Rule",
      "编辑排除规则": "Edit Exclusion Rule",
      "排除 ID（可选）": "Exclusion ID (optional)",
      "留空自动生成": "Auto-generated if blank",
      "不限规则 ID": "Any Rule ID",
      "全部规则 (*)": "All Rules (*)",
      "规则分类组": "Rule Group",
      "不限规则组": "Any Rule Group",
      "全部规则组 (*)": "All Rule Groups (*)",
      "路径匹配方式": "Path Match Type",
      "路径前缀 (path_prefix)": "Path Prefix (path_prefix)",
      "精确路径 (path)": "Exact Path (path)",
      "需以 / 开头。请尽量缩小排除范围，避免放过不相关请求。": "Must start with /. Keep scope as narrow as possible to avoid bypassing unrelated traffic.",
      "HTTP 方法（可选）": "HTTP Method (optional)",
      "全部方法": "All Methods",
      "限定入口 ID（可选）": "Entry ID (optional)",
      "留空表示所有入口": "Blank applies to all entries",
      "限定站点域名（可选）": "Host (optional)",
      "例如 media.example.com": "e.g. media.example.com",
      "启用此排除规则": "Enable this exclusion",
      "保存排除": "Save Exclusion",
      "请求检查记录": "Request Inspection Record",
      "安全事件详情": "Security Event Details",
      "查看追踪号、源地址、命中规则与脱敏载荷，并可按规则、规则组或路径快捷排除误报。": "Inspect event ID, source IP, matched rules, and redacted payload, then create a quick exclusion by rule, group, or path.",
      "关闭事件详情": "Close event details",
      "查看事件详情": "View event details",
      "排除此路径": "Exclude Path",
      "排除规则组": "Exclude Group",
      "排除此规则": "Exclude Rule",
      "为此规则添加排除": "Exclude This Rule",
      "确认操作": "Confirm Action",
      "确认删除": "Confirm Delete",
      "批量管理": "Bulk Management",
      "批量导入 JSON": "Bulk Import JSON",
      "批量导入自定义规则": "Bulk Import Custom Rules",
      "批量导入排除规则": "Bulk Import Exclusions",
      "粘贴或上传导出的 JSON 数据，建议先预校验再正式导入。": "Paste or upload exported JSON. Validate with dry-run preview before committing.",
      "冲突策略": "Conflict Mode",
      "合并覆盖同 ID (merge)": "Merge & overwrite same ID (merge)",
      "仅追加，遇重复报错 (append)": "Append only, error on duplicates (append)",
      "跳过已存在 ID (skip)": "Skip existing IDs (skip)",
      "全量替换现有项 (replace)": "Replace all existing items (replace)",
      "从本地文件读取（可选）": "Load from JSON file (optional)",
      "JSON 内容": "JSON Content",
      "校验预览": "Validate Preview",
      "确认导入": "Commit Import",
      "入口级精细覆盖": "Per-Entry Fine-Grained Overlay",
      "入口高级覆盖": "Entry Advanced Overlay",
      "留空或选择“继承全局”将自动沿用插件实例默认策略。": "Leave blank or select Inherit to follow the instance global policy.",
      "入口防护模式": "Entry Protection Mode",
      "继承实例默认": "Inherit Instance Default",
      "仅检测 (observe)": "Observe",
      "检测并拦截 (deny)": "Deny",
      "继承全局档位": "Inherit Global Profile",
      "异常评分阈值（0=继承）": "Anomaly Threshold (0 = inherit)",
      "继承全局策略": "Inherit Global Policy",
      "仅检前缀并静默放行": "Inspect prefix, allow silently",
      "仅检前缀并记录跳过事件": "Inspect prefix, log skipped",
      "拒绝超窗请求体": "Deny truncated body",
      "自定义拦截状态码": "Custom Block Status Code",
      "默认 (403)": "Default (403)",
      "自定义拦截提示语（可选）": "Custom Block Message (optional)",
      "留空使用默认拦截提示": "Blank uses default deny message",
      "本入口停用的内置规则组": "Disabled Managed Rule Groups on This Entry",
      "本入口专属规则覆盖": "Entry-Scoped Managed Rule Overrides",
      "添加规则覆盖": "Add Rule Override",
      "本入口专属排除项（最多 64 条）": "Entry-Scoped Exclusions (max 64)",
      "添加专属排除": "Add Exclusion",
      "本入口专属 QPS 频控（最多 16 条）": "Entry-Scoped QPS Rate Rules (max 16)",
      "添加专属频控": "Add Rate Rule",
      "清除覆盖并继承全局": "Clear Overlay & Inherit",
      "保存入口覆盖": "Save Entry Overlay",
      "入口高级覆盖已保存。": "Entry overlay saved.",
      "已清除入口高级覆盖，恢复继承全局策略。": "Entry overlay cleared; inheriting global policy.",
      "QPS 频控": "QPS Rate Limit",
      "配置单源或全局 QPS 与突发容量，可选动态降速倍率与阶梯封禁时长。": "Configure per-source or global QPS and burst with optional slowdown factor and tiered ban durations.",
      "频控规则 ID": "Rate Rule ID",
      "例如 login-qps": "e.g. login-qps",
      "超限动作": "Limit Action",
      "拦截返回 429 (deny)": "Deny with 429 (deny)",
      "仅检测记录 (observe)": "Observe only (observe)",
      "路径前缀（可选）": "Path Prefix (optional)",
      "例如 /api/login": "e.g. /api/login",
      "单源 IP QPS": "Per-Source QPS",
      "单源 IP 突发容量 (Burst)": "Per-Source Burst",
      "全局 QPS（可选）": "Global QPS (optional)",
      "全局突发容量（可选）": "Global Burst (optional)",
      "动态降速倍率（0–1000）": "Penalty Slowdown Factor (0–1000)",
      "例如 60, 300, 1800（留空不自动封禁）": "e.g. 60, 300, 1800 (blank disables auto-ban)",
      "启用此频控规则": "Enable this rate rule",
      "保存频控规则": "Save Rate Rule",
      "频控规则已保存。": "Rate rule saved.",
      "频控规则已删除。": "Rate rule deleted.",
      "删除频控规则": "Delete Rate Rule",
      "防火墙工作区": "WAF workspace",
      "安全事件列表": "Security event list",
      "安全事件分页": "Security event pagination",
      "规则类型": "Rule type",
      "HTTP 入口防护范围": "HTTP entry protection scope",
      "HTTP 入口分页": "HTTP entry pagination",
      "网络连接失败": "Network connection failed",
      "无权管理 Web 防火墙。": "Permission denied to manage WAF.",
      "暂时无法管理 Web 防火墙。": "WAF management is temporarily unavailable.",
      "防护执行面暂时不可用。": "Protection runtime is temporarily unavailable.",
      "节点当前离线或不支持实时封禁状态查询。": "Node is currently offline or does not support live ban inspection.",
      "Web 防火墙设置无效。": "Invalid WAF settings.",
      "超出自定义规则或排除项上限。": "Custom rule or exclusion limit reached.",
      "HTTP 入口不存在。": "HTTP entry does not exist.",
      "只能切换为观察或拦截。": "Mode can only be switched to observe or deny.",
      "自定义规则无效。": "Invalid custom rule.",
      "自定义规则 ID 已存在。": "Custom rule ID already exists.",
      "排除项无效。": "Invalid exclusion.",
      "频控规则无效。": "Invalid rate-limit rule.",
      "封禁键必须以 waf:ban: 开头。": "Ban key must start with waf:ban:.",
      "场景预设不存在。": "Scenario preset not found.",
      "请先选择一台节点。": "Please select a node first.",
      "分页或筛选参数无效。": "Invalid pagination or filter parameters.",
      "分页参数无效。": "Invalid pagination parameters.",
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
      "检查目标": "Inspection Target",
      "查询参数": "Query String",
      "请求头": "Request Headers",
      "指定请求头": "Specific Header",
      "主机名": "Host",
      "完整 URI": "Full URI",
      "客户端 IP": "Client IP",
      "包含": "Contains",
      "精确等于": "Equals",
      "前缀": "Prefix",
      "后缀": "Suffix",
      "通配符": "Glob",
      "安全正则": "Safe Regex",
      "CIDR 网段": "CIDR Range",
      "大于": "Greater Than",
      "小于": "Less Than",
      "取反": "Negate",
      "移除": "Remove",
      "请求头名": "Header Name",
      "算子": "Operator",
      "拦截提示": "Block Message",
      "匹配值": "Match Value",
      "命中检测规则": "Matched detection rule",
      "请求体未完整检查": "Request body not fully inspected",
      "无法确认请求来源": "Unable to verify request source",
      "检查结果详情不可用": "Inspection details unavailable",
      "触发频控限速": "Rate limit exceeded",
      "触发临时封禁": "Active temporary ban",
      "未提供原因": "No reason provided",
      "检测原因未上报（旧版节点 Agent）": "Reason not reported (legacy node Agent)",
      "规则 ID 未上报": "Rule ID not reported",
      "规则 ID 未上报（请升级节点 Agent）": "Rule ID not reported (upgrade node Agent)",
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
      "事件追踪号": "Event ID",
      "请求追踪号": "Request ID",
      "复制": "Copy",
      "已复制": "Copied",
      "复制失败": "Copy failed",
      "发生时间": "Timestamp",
      "站点": "Site",
      "未标记": "Unlabeled",
      "未提供": "Not provided",
      "命中目标": "Matched Target",
      "异常分值": "Anomaly Score",
      "命中规则": "Matched Rule",
      "全部命中规则": "All Matched Rules",
      "未命中具体规则": "No specific rule matched",
      "检查说明": "Inspection Notes",
      "来源指纹": "Source Fingerprint",
      "该请求命中检测规则，WAF 已拒绝请求。请结合业务判断是否为误报。": "This request matched a detection rule and was blocked by WAF. Check if it is a false positive.",
      "该请求命中检测规则，但入口处于仅检测模式，请求仍然放行。": "This request matched a detection rule, but the entry is in Detect Only mode so it was allowed.",
      "WAF 已拒绝该请求，但旧版节点 Agent 未上报具体规则 ID。可按路径前缀创建排除，或升级节点 Agent 获取完整诊断信息。": "WAF blocked this request, but the legacy node Agent did not report the specific rule ID. Create a path-prefix exclusion or upgrade the node Agent for full diagnostics.",
      "WAF 检测命中了该请求（仅检测放行），但旧版节点 Agent 未上报具体规则 ID。可按路径前缀创建排除，或升级节点 Agent 获取完整诊断信息。": "WAF detected a match (allowed in Observe mode), but the legacy node Agent did not report the specific rule ID. Create a path-prefix exclusion or upgrade the node Agent for full diagnostics.",
      "本次检查未完整完成，不能据此判断请求安全。请先查看检查说明。": "Inspection did not complete; request safety cannot be assumed. Review the inspection notes.",
      "确认属于正常业务请求后，可按单条规则、所属规则组或当前路径前缀快捷创建排除。": "Once confirmed as legitimate traffic, create a quick exclusion by rule, rule group, or path prefix.",
      "旧版节点未上报规则 ID，请使用“排除此路径”或升级节点 Agent": "Rule ID not reported by legacy Agent; use Exclude Path or upgrade node Agent.",
      "当前事件未包含可排除的规则分类组": "No excludable rule category group on this event.",
      "当前事件缺少有效请求路径": "Event does not contain a valid request path.",
      "未标记站点": "Unlabeled Site",
      "检查异常": "Inspection Error",
      "详情": "Details",
      "当前记录中没有符合条件的事件，请调整筛选条件。": "No events match the current filters.",
      "展示宿主策略事件存储返回的近期记录，支持按时间、路径、规则、分类、来源与结果筛选及服务端游标翻页。": "Displays records from host policy event storage with time, path, rule, category, source, and outcome filters plus server-side cursor pagination.",
      "改动尚未保存": "Unsaved changes",
      "表单里有未保存的规则内容。丢弃后这些输入会被清空，规则不会被添加。": "This form has unsaved rule input. Discarding will clear the form without saving.",
      "丢弃修改": "Discard changes",
      "该规则 ID 已存在，请换一个唯一标识。": "This rule ID already exists. Choose a unique identifier.",
      "规则 ID 需以小写字母开头，只能包含小写字母、数字和连字符，最长 48 个字符。": "Rule ID must start with a lowercase letter and contain only lowercase letters, digits, and hyphens (max 48 chars).",
      "请至少配置一条有效的匹配条件。": "Configure at least one valid match condition.",
      "路径前缀需以 / 开头，例如 /api/health。": "Path must start with /, e.g. /api/health.",
      "请至少填写一个排除维度（规则 ID、规则组、路径、方法、入口或域名）。": "Specify at least one exclusion dimension (rule ID, rule group, path, method, entry, or host).",
      "删除自定义规则": "Delete Custom Rule",
      "删除排除规则": "Delete Exclusion Rule",
      "已删除规则及其关联排除。": "Rule and associated exclusions deleted.",
      "已删除排除，恢复路径检查。": "Exclusion deleted; path inspection restored.",
      "编辑": "Edit",
      "启用": "Enable",
      "停用": "Disable",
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
      "规则已保存。": "Rule saved.",
      "规则已添加。": "Rule added.",
      "排除规则已保存。": "Exclusion saved.",
      "批量操作已完成。": "Bulk operation completed.",
      "导出完成。": "Export completed.",
      "JSON 格式无效，请检查语法。": "Invalid JSON syntax. Please check your input.",
      "导入完成。": "Import completed.",
      "请先填写有效的 JSON 数组或导出对象。": "Provide a valid JSON array or exported object first.",
      "观察中": "Observing",
      "检查入口 →": "Review Entries →",
      "检查模式 →": "Review Mode →",
      "检查范围 →": "Review Scope →",
      "调查原因 →": "Investigate →",
      "查看事件 →": "View Events →",
      "该入口尚未挂上 Web 防火墙。": "WAF is not attached to this entry.",
      "覆盖无效，已按失败关闭处理。": "Invalid overlay; enforced fail-closed.",
      "内置": "Managed",
      "自定义": "Custom",
      "已排除": "Excluded",
      "已跳过": "Skipped",
      "直接处置": "Direct",
      "单源": "Per-source",
      "全局": "Global",
      "单源 QPS 或全局 QPS 至少需配置一项大于 0。": "Configure per-source QPS or global QPS > 0.",
      "请输入有效的 JSON 规则列表。": "Enter a valid JSON rules list.",
      "有未保存修改": "Unsaved Changes",
      "当前匹配": "Active Match",
      "高级筛选": "Filters",
      "收起筛选": "Hide Filters",
      "全部清除": "Clear All",
      "请求摘要": "Request Summary",
      "命中诊断": "Detection Diagnostics",
      "在模拟测试中重放": "Replay in Simulator",
      "筛选此 IP": "Filter IP",
      "复制载荷": "Copy Payload",
      "基本信息": "Basic Info",
      "命中动作与执行控制": "Action & Execution",
      "排除目标": "Exclusion Target",
      "限定生效范围": "Effective Scope",
      "基础策略覆盖": "Policy Overrides",
      "自定义拦截响应": "Custom Block Response",
      "规则标识与匹配范围": "Rule Identity & Scope",
      "速率配额": "Rate Quotas",
      "超限惩罚与阶梯封禁": "Penalty & Tiered Bans",
      "快捷阶梯时长": "Quick Ban Tiers",
      "1分 → 5分": "1m → 5m",
      "1分 → 5分 → 30分": "1m → 5m → 30m",
      "5分 → 30分 → 2小时": "5m → 30m → 2h",
      "选择 JSON 文件": "Choose JSON File",
      "未选择文件": "No file chosen",
      "搜索选项...": "Search options...",
      "无匹配选项": "No matching options",
      "按上方组合逻辑串联多条条件，支持安全正则与 CIDR 网段匹配。": "Combine conditions using the logic above; supports safe regex and CIDR matching.",
      "暂未添加专属规则覆盖。": "No entry-specific rule overrides yet.",
      "暂未添加专属排除项。": "No entry-specific exclusions yet.",
      "暂未添加专属频控规则。": "No entry-specific rate rules yet.",
      "异常分": "Score",
      "阈值": "Threshold",
      "分值": "Score",
      "覆盖模式": "Override Mode",
      "路径": "Path",
      "规则": "Rule",
      "分类": "Category",
      "来源": "Source",
      "时间": "Time",
      "搜索": "Query",
      "结果": "Outcome",
      "方法": "Method",
      "宽松": "Relaxed",
      "平衡": "Balanced",
      "严格": "Strict",
      "仅检测": "Detect Only",
      "未拦截": "Allowed",
      "点击按此分类筛选内置规则": "Click to filter managed rules by this category",
      "已将事件请求载入模拟测试器。": "Loaded event request into Simulator.",
    },
    patterns: [
      [/^(\d+) 项已覆盖$/, "$1 overridden"],
      [/^条件 #(\d+)$/, "Condition #$1"],
      [/^阈值 (\d+)$/, "Threshold $1"],
      [/^(\d+) 分钟前$/, "$1m ago"],
      [/^(\d+) 小时前$/, "$1h ago"],
      [/^(\d+) 天前$/, "$1d ago"],
      [/（离线）$/, " (Offline)"],
      [/^节点：(.+)$/, (whole, value) => `Node: ${translatePart(value, whole)}`],
      [/^共 (\d+) 条 · 每页 (\d+) 条$/, "$1 total · $2 per page"],
      [/^本页 (\d+) 条 · 服务端游标分页$/, "$1 on this page · server cursor"],
      [/^已选 (\d+) 项$/, "$1 selected"],
      [/^当前生效阈值：(\d+)$/, "Effective threshold: $1"],
      [/^当前生效：(.+) · 阈值 (\d+) · 请求体 (\d+) KiB$/, (w, p, t, kb) => `Active: ${translatePart(p, w)} · Threshold ${t} · Body ${kb} KiB`],
      [/^已应用预设：(.+)$/, (w, name) => `Applied preset: ${translatePart(name, w)}`],
      [/^将应用预设「(.+)」：默认模式 (.+)，档位 (.+)，阈值 (\d+)，请求体窗口 (\d+) KiB，新增 (\d+) 条预设排除。是否确认？$/, (w, n, m, p, t, kb, ex) => `Apply preset "${n}"? Default mode: ${m}, Profile: ${p}, Threshold: ${t}, Body window: ${kb} KiB, Exclusions added: ${ex}.`],
      [/^预校验通过：新增 (\d+) · 更新 (\d+) · 跳过 (\d+) · 导入后总计 (\d+)$/, "Dry-run OK: +$1 added · $2 updated · $3 skipped · $4 total after import"],
      [/^导入成功：新增 (\d+) · 更新 (\d+) · 跳过 (\d+) · 总计 (\d+)$/, "Import succeeded: +$1 added · $2 updated · $3 skipped · $4 total"],
      [/^确认批量删除选中的 (\d+) 条记录？此操作无法恢复。$/, "Permanently delete $1 selected items? This cannot be undone."],
      [/^确认解除 (.+) 的临时封禁？解封后该来源将立即恢复访问。$/, "Remove temporary ban for $1? Traffic from this source will resume immediately."],
      [/^确认删除频控规则 (.+)？$/, "Delete rate-limit rule $1?"],
      [/^阶梯 (\d+)$/, "Tier $1"],
      [/^(\d+) 分 (\d+) 秒$/, "$1m $2s"],
      [/^(\d+) 秒$/, "$1s"],
      [/^分值 (\d+)$/, "Score $1"],
      [/^优先级 (-?\d+)$/, "Priority $1"],
      [/^降速 (\d+)x$/, "Slowdown $1x"],
      [/^阶梯封禁：(.+)$/, "Tiered ban: $1"],
      [/^后端 · (.+)$/, (whole, value) => `Backend · ${translatePart(value, whole)}`],
      [/^查看 (.+) 详情$/, (whole, value) => `View details for ${translatePart(value, whole)}`],
      [/^(\d+) 项检测$/, "$1 checks"],
      [/^拦截 (\d+)$/, "Block $1"],
      [/^仅检测 (\d+)$/, "Detect-Only $1"],
      [/^未挂载 (\d+)$/, "Unprotected $1"],
      [/^已停用 (\d+)$/, "Disabled $1"],
      [/^共 (\d+) 个入口：(\d+) 个拦截、(\d+) 个仅检测、(\d+) 个未挂载、(\d+) 个已停用$/, "$1 total entries: $2 blocking, $3 detect-only, $4 unprotected, $5 disabled"],
      [/^(\d+) 个入口需要处理防护缺口$/, "$1 entr(y/ies) have protection gaps"],
      [/^(\d+) 个入口存在防护缺口$/, "$1 entr(y/ies) unprotected"],
      [/^(\d+) 个入口已停用$/, "$1 entr(y/ies) disabled"],
      [/^(\d+) 个入口只检测、不拦截$/, "$1 entr(y/ies) in Detect Only mode"],
      [/^(\d+) 个入口检测并拦截 · (\d+) 个入口仅检测 · (\d+) 个入口未挂载 · (\d+) 个入口已停用。模式以节点实际应用的配置为准。$/, "$1 blocking · $2 detect-only · $3 unprotected · $4 disabled. Modes reflect active node config."],
      [/^(\d+) 项内置检测 · (\d+) 条自定义规则 · (\d+) 项排除 · (\d+) 条频控$/, "$1 managed · $2 custom · $3 exclusions · $4 rate rules"],
      [/^(\d+) 项内置检测 · (\d+) 条自定义规则 · (\d+) 项排除$/, "$1 built-in checks · $2 custom rules · $3 exclusions"],
      [/^(.+) 已切为(检测并拦截|仅检测)。$/, (whole, name, mode) => `${translatePart(name, whole)} switched to ${mode === "检测并拦截" ? "Detect & Block" : "Detect Only"}.`],
      [/^将删除规则 (.+) 及其关联的排除项，删除后无法恢复，相关请求会重新接受该规则的检查。$/, "Delete rule $1 and its exclusions permanently? Requests will be inspected by this rule again."],
      [/^将删除排除 (.+)，删除后对应请求将恢复检查。$/, "Delete exclusion $1? Inspection will resume for matching traffic."],
      [/^将删除规则 (.+) 在路径 (.+) 下的排除，该路径会恢复检查。$/, "Delete exclusion for rule $1 on path $2? Inspection will resume for this path."],
      [/^(.+) 部分入口可能已更新，请检查当前状态。$/, (whole, detail) => `${translatePart(detail, whole)} Some entries may have been updated; please check current status.`],
      [/^(.+)请稍后重试；若持续失败，请联系管理员。$/, (whole, detail) => `${translatePart(detail, whole)} Please try again later.`],
      [/^(.+)请重新加载；若问题持续，请联系管理员。$/, (whole, detail) => `${translatePart(detail, whole)} Please reload the page.`],
    ],
  });
}

const MAX_CUSTOM_RULES = 1024;
const MAX_EXCLUSIONS = 1024;
const MAX_RATE_RULES = 128;
const SEARCH_DEBOUNCE_MS = 180;

const CANONICAL_CATEGORIES = [
  { key: "sqli", zh: "SQL 注入", en: "SQL Injection" },
  { key: "xss", zh: "跨站脚本 (XSS)", en: "Cross-Site Scripting (XSS)" },
  { key: "rce", zh: "命令与代码注入", en: "Command & Code Injection (RCE)" },
  { key: "lfi", zh: "路径穿越与文件包含", en: "Path Traversal & LFI" },
  { key: "ssrf", zh: "SSRF 服务端请求伪造", en: "SSRF" },
  { key: "xxe", zh: "XXE 外部实体注入", en: "XXE" },
  { key: "ssti", zh: "模板注入 (SSTI)", en: "Template Injection (SSTI)" },
  { key: "sensitive_file", zh: "敏感文件探测", en: "Sensitive File Probing" },
  { key: "scanner_ua", zh: "扫描器与恶意爬虫", en: "Scanner & Malicious Bots" },
  { key: "protocol_anomaly", zh: "HTTP 协议异常", en: "HTTP Protocol Anomaly" },
];

const SIM_PRESETS = {
  sqli: {
    method: "GET",
    host: "api.example.com",
    path: "/api/v1/users",
    query: "id=1%20UNION/**/SELECT%20username,password%20FROM%20users--",
    headers: "User-Agent: Mozilla/5.0\nAccept: application/json",
    body: "",
    source_ip: "203.0.113.10",
    body_truncated: false,
  },
  xss: {
    method: "POST",
    host: "blog.example.com",
    path: "/api/comments",
    query: "",
    headers: "Content-Type: application/json\nUser-Agent: Mozilla/5.0",
    body: '{"content":"<script>alert(document.cookie)</script>"}',
    source_ip: "203.0.113.11",
    body_truncated: false,
  },
  lfi: {
    method: "GET",
    host: "files.example.com",
    path: "/downloads/..%2f..%2fetc/passwd",
    query: "",
    headers: "User-Agent: curl/8.5.0",
    body: "",
    source_ip: "203.0.113.12",
    body_truncated: false,
  },
  rce: {
    method: "POST",
    host: "admin.example.com",
    path: "/api/diagnostics/ping",
    query: "",
    headers: "Content-Type: application/x-www-form-urlencoded",
    body: "host=127.0.0.1;cat /etc/passwd",
    source_ip: "203.0.113.13",
    body_truncated: false,
  },
  benign: {
    method: "POST",
    host: "api.example.com",
    path: "/api/v1/items",
    query: "page=1&limit=20",
    headers: "Content-Type: application/json\nUser-Agent: Mozilla/5.0",
    body: '{"title":"Hello World","count":3,"tags":["media","general"]}',
    source_ip: "198.51.100.24",
    body_truncated: false,
  },
};

const mainApp = document.querySelector("#waf-app");
const headerPosture = document.querySelector("#header-posture");
const loadingNode = document.querySelector("#app-loading");
const unavailableNode = document.querySelector("#app-unavailable");
const deniedNode = document.querySelector("#app-denied");
const statusNode = document.querySelector("#app-status");
const contextNode = document.querySelector("#app-context");
const nodeEmpty = document.querySelector("#app-node-empty");
const executionUnavailable = document.querySelector("#app-execution-unavailable");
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

const $ = (selector) => document.querySelector(selector);

const activeLocale = () =>
  (window.NREUI &&
    window.NREUI.i18n &&
    typeof window.NREUI.i18n.getLocale === "function" &&
    window.NREUI.i18n.getLocale()) ||
  (document.documentElement &&
    (document.documentElement.getAttribute("data-locale") ||
      document.documentElement.getAttribute("lang"))) ||
  "zh-CN";

const isEnLocale = () => activeLocale().toLowerCase().startsWith("en");
const pickL = (zh, en) => (isEnLocale() ? en : zh);

const openKitDialog = (dialog) => {
  if (!dialog) return null;
  if (typeof closeOpenCustomSelect === "function") closeOpenCustomSelect({ restoreFocus: false });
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
  if (typeof closeOpenCustomSelect === "function") closeOpenCustomSelect({ restoreFocus: false });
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

let statusToastTimer = null;
const showStatus = (message, isError) => {
  if (!statusNode) return;
  if (statusToastTimer) {
    clearTimeout(statusToastTimer);
    statusToastTimer = null;
  }
  statusNode.hidden = !message;
  statusNode.textContent = message || "";
  if (!message) {
    delete statusNode.dataset.error;
    return;
  }
  statusNode.dataset.error = isError ? "true" : "false";
  if (typeof setTimeout === "function") {
    statusToastTimer = setTimeout(() => {
      statusToastTimer = null;
      if (statusNode) statusNode.hidden = true;
    }, isError ? 9000 : 4800);
  }
};

// ============================================================================
// Bespoke Custom Select & Segmented Control Engine (Zero Native Dropdowns)
// ============================================================================

const OVERRIDE_TONE_MAP = {
  inherit: "neutral",
  deny: "danger",
  observe: "info",
  off: "muted",
  allow_skip: "success",
  score: "warning",
};

const ACTION_TONE_MAP = {
  deny: "danger",
  observe: "info",
  allow_skip: "success",
  score: "warning",
};

const translateUI = (text) => {
  const raw = String(text ?? "");
  if (!raw) return "";
  if (
    isEnLocale() &&
    window.NREUI &&
    window.NREUI.i18n &&
    typeof window.NREUI.i18n.translatePhrase === "function"
  ) {
    return window.NREUI.i18n.translatePhrase(raw);
  }
  return raw;
};

const enhancedSelectMap = typeof WeakMap === "function" ? new WeakMap() : null;
const enhancedSelectSet = typeof Set === "function" ? new Set() : null;
let openSelectController = null;

const closeOpenCustomSelect = ({ restoreFocus = false } = {}) => {
  if (!openSelectController) return;
  const ctrl = openSelectController;
  openSelectController = null;
  ctrl.close(restoreFocus);
};

const syncCustomSelect = (selectEl) => {
  if (!selectEl || !enhancedSelectMap) return;
  const ctrl = enhancedSelectMap.get(selectEl);
  if (ctrl) ctrl.sync();
};

const syncAllCustomSelects = (scope = null) => {
  if (!enhancedSelectSet) return;
  for (const selectEl of [...enhancedSelectSet]) {
    if (!selectEl.isConnected) {
      const ctrl = enhancedSelectMap?.get(selectEl);
      if (ctrl && ctrl.destroy) ctrl.destroy();
      enhancedSelectSet.delete(selectEl);
      continue;
    }
    if (scope && typeof scope.contains === "function" && !scope.contains(selectEl)) continue;
    enhancedSelectMap?.get(selectEl)?.sync();
  }
};

const mountSegmentedSelect = (selectEl) => {
  if (!selectEl || !selectEl.parentNode || typeof document.createElement !== "function") return null;
  selectEl.classList.add("waf-select__native");
  selectEl.tabIndex = -1;
  selectEl.setAttribute("aria-hidden", "true");

  const group = document.createElement("div");
  group.className = "ui-segmented waf-segmented-select";
  group.setAttribute("role", "group");
  const labelFor = selectEl.id ? document.querySelector(`label[for="${selectEl.id}"]`) : null;
  if (labelFor && labelFor.textContent) {
    group.setAttribute("aria-label", labelFor.textContent.trim());
  }

  const sync = () => {
    const options = Array.from(selectEl.options || []);
    const val = selectEl.value;
    group.replaceChildren();
    options.forEach((opt) => {
      const btn = document.createElement("button");
      btn.type = "button";
      btn.className = "ui-segmented__btn waf-segmented-select__btn";
      btn.dataset.value = opt.value;
      const active = opt.value === val;
      btn.setAttribute("aria-pressed", String(active));
      btn.disabled = Boolean(selectEl.disabled || opt.disabled);
      const tone = OVERRIDE_TONE_MAP[opt.value];
      if (tone && tone !== "neutral") btn.dataset.tone = tone;
      btn.textContent = translateUI(opt.textContent || opt.label || opt.value);
      btn.addEventListener("click", () => {
        if (selectEl.disabled || opt.disabled) return;
        if (selectEl.value !== opt.value) {
          selectEl.value = opt.value;
          selectEl.dispatchEvent(new Event("input", { bubbles: true }));
          selectEl.dispatchEvent(new Event("change", { bubbles: true }));
        }
        sync();
      });
      group.append(btn);
    });
  };

  selectEl.parentNode.insertBefore(group, selectEl.nextSibling);
  selectEl.addEventListener("change", sync);
  sync();

  const ctrl = {
    sync,
    close() {},
    destroy() {
      group.remove();
    },
  };
  enhancedSelectMap?.set(selectEl, ctrl);
  enhancedSelectSet?.add(selectEl);
  return ctrl;
};

const enhanceSelect = (selectEl, opts = {}) => {
  if (!selectEl || selectEl.tagName !== "SELECT" || typeof document.createElement !== "function") {
    return null;
  }
  if (enhancedSelectMap?.has(selectEl)) {
    const existing = enhancedSelectMap.get(selectEl);
    existing.sync();
    return existing;
  }
  if (selectEl.dataset.wafControl === "segmented") {
    return mountSegmentedSelect(selectEl);
  }

  const parent = selectEl.parentNode;
  if (!parent) return null;

  const wrapper = document.createElement("div");
  wrapper.className = "waf-select";
  if (opts.compact || selectEl.dataset.wafCompact === "true") wrapper.classList.add("waf-select--sm");
  if (opts.pill) wrapper.classList.add("waf-select--pill");

  parent.insertBefore(wrapper, selectEl);
  wrapper.append(selectEl);

  selectEl.classList.add("waf-select__native");
  selectEl.tabIndex = -1;
  selectEl.setAttribute("aria-hidden", "true");

  const trigger = document.createElement("button");
  trigger.type = "button";
  trigger.className = "waf-select__trigger";
  trigger.setAttribute("role", "combobox");
  trigger.setAttribute("aria-haspopup", "listbox");
  trigger.setAttribute("aria-expanded", "false");

  const labelEl = selectEl.id ? document.querySelector(`label[for="${selectEl.id}"]`) : null;
  if (labelEl) {
    if (!labelEl.id) labelEl.id = `${selectEl.id}-label`;
    trigger.setAttribute("aria-labelledby", labelEl.id);
    labelEl.addEventListener("click", (e) => {
      e.preventDefault();
      if (!trigger.disabled) trigger.focus();
    });
  } else if (selectEl.getAttribute("aria-label")) {
    trigger.setAttribute("aria-label", selectEl.getAttribute("aria-label"));
  }

  const dot = document.createElement("span");
  dot.className = "waf-select__dot";
  dot.setAttribute("aria-hidden", "true");
  dot.hidden = true;

  const labelSpan = document.createElement("span");
  labelSpan.className = "waf-select__value";

  const chevron = document.createElement("span");
  chevron.className = "waf-select__chevron";
  chevron.setAttribute("aria-hidden", "true");
  chevron.innerHTML =
    '<svg viewBox="0 0 16 16" width="13" height="13" fill="none" stroke="currentColor" stroke-width="1.7"><path d="M4.2 6.2 8 10l3.8-3.8" stroke-linecap="round" stroke-linejoin="round"/></svg>';

  trigger.append(dot, labelSpan, chevron);
  wrapper.append(trigger);

  const menu = document.createElement("div");
  menu.className = "waf-select__menu";
  menu.hidden = true;

  const searchWrap = document.createElement("div");
  searchWrap.className = "waf-select__search";
  searchWrap.hidden = true;
  const searchInput = document.createElement("input");
  searchInput.type = "search";
  searchInput.className = "waf-select__search-input";
  searchInput.autocomplete = "off";
  searchWrap.append(searchInput);

  const list = document.createElement("div");
  list.className = "waf-select__list";
  list.setAttribute("role", "listbox");

  menu.append(searchWrap, list);

  const toneMap = opts.toneMap || null;
  let isOpen = false;
  let activeIndex = -1;
  let visibleButtons = [];
  let searchQuery = "";

  const getOptionEntries = () => {
    const entries = [];
    const children = Array.from(selectEl.children || []);
    children.forEach((child) => {
      if (child.tagName === "OPTGROUP") {
        const groupLabel = translateUI(child.label || "");
        const groupOpts = Array.from(child.children || []).filter((c) => c.tagName === "OPTION");
        if (groupOpts.length) {
          entries.push({ kind: "group", label: groupLabel });
          groupOpts.forEach((opt) =>
            entries.push({
              kind: "option",
              value: opt.value,
              label: translateUI(opt.textContent || opt.label || opt.value),
              disabled: Boolean(opt.disabled),
              group: groupLabel,
            }),
          );
        }
      } else if (child.tagName === "OPTION") {
        entries.push({
          kind: "option",
          value: child.value,
          label: translateUI(child.textContent || child.label || child.value),
          disabled: Boolean(child.disabled),
          group: "",
        });
      }
    });
    return entries;
  };

  const syncTrigger = () => {
    const selectedOpt =
      selectEl.selectedOptions && selectEl.selectedOptions[0]
        ? selectEl.selectedOptions[0]
        : Array.from(selectEl.options || []).find((o) => o.value === selectEl.value) ||
          selectEl.options?.[0];
    const text = selectedOpt ? translateUI(selectedOpt.textContent || selectedOpt.label || selectedOpt.value) : "";
    labelSpan.textContent = text;
    labelSpan.dataset.empty = String(!selectEl.value);
    trigger.disabled = Boolean(selectEl.disabled);
    trigger.title = text;
    if (toneMap) {
      const tone = toneMap[selectEl.value] || "";
      dot.hidden = !tone;
      if (tone) {
        dot.dataset.tone = tone;
        wrapper.dataset.tone = tone;
      } else {
        delete dot.dataset.tone;
        delete wrapper.dataset.tone;
      }
    }
  };

  const renderOptions = () => {
    const entries = getOptionEntries();
    const totalOptions = entries.filter((e) => e.kind === "option").length;
    const searchable = Boolean(opts.searchable || selectEl.dataset.wafSearchable === "true" || totalOptions > 10);
    searchWrap.hidden = !searchable;
    if (searchable) {
      searchInput.placeholder = translateUI("搜索选项...");
      searchInput.setAttribute("aria-label", translateUI("搜索选项..."));
    }

    const q = searchQuery.trim().toLowerCase();
    const filtered = [];
    let pendingGroup = null;
    entries.forEach((entry) => {
      if (entry.kind === "group") {
        pendingGroup = entry;
        return;
      }
      if (q && !entry.label.toLowerCase().includes(q) && !entry.value.toLowerCase().includes(q) && !entry.group.toLowerCase().includes(q)) {
        return;
      }
      if (pendingGroup) {
        filtered.push(pendingGroup);
        pendingGroup = null;
      }
      filtered.push(entry);
    });

    list.replaceChildren();
    visibleButtons = [];
    let selectedIdx = -1;

    if (!filtered.some((e) => e.kind === "option")) {
      const emptyEl = document.createElement("div");
      emptyEl.className = "waf-select__empty";
      emptyEl.textContent = translateUI("无匹配选项");
      list.append(emptyEl);
      activeIndex = -1;
      return;
    }

    filtered.forEach((entry) => {
      if (entry.kind === "group") {
        const gh = document.createElement("div");
        gh.className = "waf-select__group";
        gh.textContent = entry.label;
        list.append(gh);
        return;
      }
      const btn = document.createElement("button");
      btn.type = "button";
      btn.className = "waf-select__option";
      btn.setAttribute("role", "option");
      const selected = entry.value === selectEl.value;
      btn.setAttribute("aria-selected", String(selected));
      btn.disabled = entry.disabled;
      btn.dataset.value = entry.value;

      if (toneMap && toneMap[entry.value]) {
        const optDot = document.createElement("span");
        optDot.className = "waf-select__dot";
        optDot.dataset.tone = toneMap[entry.value];
        optDot.setAttribute("aria-hidden", "true");
        btn.append(optDot);
      }

      const txt = document.createElement("span");
      txt.className = "waf-select__option-text";
      txt.textContent = entry.label;
      btn.append(txt);

      const check = document.createElement("span");
      check.className = "waf-select__check";
      check.setAttribute("aria-hidden", "true");
      check.innerHTML =
        '<svg viewBox="0 0 16 16" width="13" height="13" fill="none" stroke="currentColor" stroke-width="2"><path d="m3.5 8.5 3 3 6-6.5" stroke-linecap="round" stroke-linejoin="round"/></svg>';
      btn.append(check);

      const idx = visibleButtons.length;
      if (selected) selectedIdx = idx;
      btn.addEventListener("mouseenter", () => {
        activeIndex = idx;
        highlightActive();
      });
      btn.addEventListener("click", () => {
        if (entry.disabled) return;
        const changed = selectEl.value !== entry.value;
        selectEl.value = entry.value;
        syncTrigger();
        close(true);
        if (changed) {
          selectEl.dispatchEvent(new Event("input", { bubbles: true }));
          selectEl.dispatchEvent(new Event("change", { bubbles: true }));
        }
      });
      visibleButtons.push(btn);
      list.append(btn);
    });
    activeIndex = selectedIdx >= 0 ? selectedIdx : 0;
    highlightActive();
  };

  const highlightActive = () => {
    visibleButtons.forEach((btn, idx) => {
      if (idx === activeIndex) btn.dataset.active = "true";
      else delete btn.dataset.active;
    });
  };

  const positionMenu = () => {
    if (!isOpen) return;
    const rect = trigger.getBoundingClientRect();
    const vw = window.innerWidth || 1200;
    const vh = window.innerHeight || 800;
    const minW = Math.max(rect.width, opts.compact ? 156 : 188);
    const maxW = Math.min(vw - 16, Math.max(minW, 340));
    menu.style.minWidth = `${Math.round(minW)}px`;
    menu.style.maxWidth = `${Math.round(maxW)}px`;

    const menuH = Math.min(menu.scrollHeight || 260, 300);
    const spaceBelow = vh - rect.bottom - 10;
    const spaceAbove = rect.top - 10;
    const openUp = spaceBelow < menuH && spaceAbove > spaceBelow;
    const left = Math.max(8, Math.min(rect.left, vw - minW - 8));

    menu.style.left = `${Math.round(left)}px`;
    if (openUp) {
      menu.style.top = "auto";
      menu.style.bottom = `${Math.round(vh - rect.top + 4)}px`;
      menu.dataset.placement = "top";
    } else {
      menu.style.bottom = "auto";
      menu.style.top = `${Math.round(rect.bottom + 4)}px`;
      menu.dataset.placement = "bottom";
    }
  };

  const open = () => {
    if (isOpen || trigger.disabled) return;
    closeOpenCustomSelect({ restoreFocus: false });
    isOpen = true;
    searchQuery = "";
    searchInput.value = "";
    const host = selectEl.closest("dialog") || document.body;
    if (host && menu.parentNode !== host) host.append(menu);
    renderOptions();
    menu.hidden = false;
    trigger.setAttribute("aria-expanded", "true");
    wrapper.dataset.open = "true";
    positionMenu();
    openSelectController = ctrl;
    if (!searchWrap.hidden) {
      searchInput.focus();
    } else if (visibleButtons[activeIndex]) {
      visibleButtons[activeIndex].scrollIntoView?.({ block: "nearest" });
    }
  };

  const close = (restoreFocus = false) => {
    if (!isOpen) return;
    isOpen = false;
    menu.hidden = true;
    trigger.setAttribute("aria-expanded", "false");
    delete wrapper.dataset.open;
    if (openSelectController === ctrl) openSelectController = null;
    if (restoreFocus && trigger.isConnected) trigger.focus();
  };

  const moveActive = (delta) => {
    if (!visibleButtons.length) return;
    let next = activeIndex;
    for (let i = 0; i < visibleButtons.length; i += 1) {
      next = (next + delta + visibleButtons.length) % visibleButtons.length;
      if (!visibleButtons[next].disabled) {
        activeIndex = next;
        highlightActive();
        visibleButtons[next].scrollIntoView?.({ block: "nearest" });
        return;
      }
    }
  };

  trigger.addEventListener("click", (e) => {
    e.preventDefault();
    if (isOpen) close(false);
    else open();
  });

  trigger.addEventListener("keydown", (e) => {
    if (e.key === "ArrowDown" || e.key === "ArrowUp" || e.key === "Enter" || e.key === " ") {
      e.preventDefault();
      if (!isOpen) open();
      else if (e.key === "ArrowDown") moveActive(1);
      else if (e.key === "ArrowUp") moveActive(-1);
      else if (e.key === "Enter" && visibleButtons[activeIndex]) visibleButtons[activeIndex].click();
    } else if (e.key === "Escape" && isOpen) {
      e.preventDefault();
      e.stopPropagation();
      close(true);
    }
  });

  searchInput.addEventListener("input", () => {
    searchQuery = searchInput.value;
    renderOptions();
    positionMenu();
  });

  menu.addEventListener("keydown", (e) => {
    if (e.key === "ArrowDown") {
      e.preventDefault();
      moveActive(1);
    } else if (e.key === "ArrowUp") {
      e.preventDefault();
      moveActive(-1);
    } else if (e.key === "Enter") {
      if (visibleButtons[activeIndex]) {
        e.preventDefault();
        visibleButtons[activeIndex].click();
      }
    } else if (e.key === "Escape") {
      e.preventDefault();
      e.stopPropagation();
      close(true);
    } else if (e.key === "Tab") {
      close(false);
    }
  });

  selectEl.addEventListener("change", syncTrigger);
  syncTrigger();

  const ctrl = {
    sync: () => {
      syncTrigger();
      if (isOpen) {
        renderOptions();
        positionMenu();
      }
    },
    close,
    contains: (node) => wrapper.contains(node) || menu.contains(node),
    reposition: positionMenu,
    destroy: () => {
      close(false);
      menu.remove();
    },
  };
  enhancedSelectMap?.set(selectEl, ctrl);
  enhancedSelectSet?.add(selectEl);
  return ctrl;
};

const enhanceAllStaticSelects = () => {
  if (typeof document.querySelectorAll !== "function") return;
  document.querySelectorAll("select.ui-select").forEach((sel) => {
    const toneMap =
      sel.id === "custom-action" || sel.id === "custom-action-filter"
        ? ACTION_TONE_MAP
        : sel.id === "ov-mode" || sel.id === "rr-action" || sel.id === "entry-mode"
          ? OVERRIDE_TONE_MAP
          : null;
    enhanceSelect(sel, {
      toneMap,
      searchable: sel.dataset.wafSearchable === "true",
    });
  });
};

if (typeof document.addEventListener === "function") {
  document.addEventListener(
    "pointerdown",
    (e) => {
      if (openSelectController && !openSelectController.contains(e.target)) {
        closeOpenCustomSelect({ restoreFocus: false });
      }
    },
    true,
  );
  document.addEventListener(
    "scroll",
    (e) => {
      if (openSelectController && (!e.target || !openSelectController.contains(e.target))) {
        openSelectController.reposition?.();
      }
    },
    true,
  );
}
if (typeof window.addEventListener === "function") {
  window.addEventListener("resize", () => {
    if (openSelectController) openSelectController.reposition?.();
  });
}

const panelJSON = async (path, options = {}) => {
  let response;
  try {
    response = await fetch(path, {
      credentials: "same-origin",
      ...options,
      headers: { ...panelAuthHeaders(), ...(options.headers || {}) },
    });
  } catch (cause) {
    if (cause && cause.name === "AbortError") throw cause;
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
        payload,
      },
    );
  }
  if (!response.ok) {
    throw Object.assign(
      new Error(payload.error || payload.message || "请求失败"),
      { status: response.status, unavailable: response.status >= 500, payload },
    );
  }
  return payload;
};

const showContext = (kind) => {
  if (contextNode) contextNode.hidden = !kind;
  if (nodeEmpty) nodeEmpty.hidden = kind !== "node-empty";
  if (executionUnavailable) executionUnavailable.hidden = kind !== "unavailable";
  if (workspaceNode) workspaceNode.hidden = !!kind;
  if (kind && headerPosture) {
    headerPosture.hidden = true;
    headerPosture.textContent = "";
  }
};

const escapeText = (value) =>
  String(value == null ? "" : value).replace(
    /[&<>"']/g,
    (ch) =>
      ({
        "&": "&amp;",
        "<": "&lt;",
        ">": "&gt;",
        '"': "&quot;",
        "'": "&#39;",
      })[ch],
  );

const copyToClipboard = async (text) => {
  const str = String(text || "");
  if (!str) return false;
  try {
    if (navigator.clipboard && typeof navigator.clipboard.writeText === "function") {
      await navigator.clipboard.writeText(str);
      return true;
    }
  } catch (_err) {
    // Fall back to execCommand below.
  }
  try {
    const area = document.createElement("textarea");
    area.value = str;
    area.style.position = "fixed";
    area.style.opacity = "0";
    document.body.appendChild(area);
    area.select();
    const ok = document.execCommand("copy");
    area.remove();
    return Boolean(ok);
  } catch (_err) {
    return false;
  }
};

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
      result = result.filter((agent) => getAgentStatus(agent) === picker.statusFilter);
    }
    if (query) {
      result = result.filter((agent) => agentSearchText(agent).includes(query));
    }
    const locale = activeLocale();
    result.sort((left, right) => {
      if (picker.sortBy === "name") {
        return String(agentDisplayName(left)).localeCompare(String(agentDisplayName(right)), locale);
      }
      return parseAgentTime(right.last_seen_at) - parseAgentTime(left.last_seen_at);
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
      empty.textContent = agentsCache.length ? "没有匹配的节点" : "暂无已安装 Web 防火墙的节点";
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
      const name = document.createElement("span");
      name.className = "agent-search-select__option-name";
      name.textContent = agentDisplayName(agent);
      const meta = document.createElement("span");
      meta.className = "agent-search-select__option-meta";
      meta.textContent = timeAgo(agent.last_seen_at) || (isAgentOnline(agent) ? "在线" : "离线");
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
    } else if (picker.open && (event.key === "ArrowDown" || event.key === "ArrowUp")) {
      const options = Array.from(list.querySelectorAll('[role="option"]'));
      if (!options.length) return;
      event.preventDefault();
      const index = options.indexOf(document.activeElement);
      const next =
        index < 0
          ? event.key === "ArrowDown"
            ? 0
            : options.length - 1
          : (index + (event.key === "ArrowDown" ? 1 : -1) + options.length) % options.length;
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

const agentPicker = mountAgentSearchSelect(agentPickerRoot, agentSelect, "选择节点");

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
    const targets = Array.isArray(instance && instance.targets) ? instance.targets : [];
    targets.forEach((target) => {
      const id = String(target || "").trim();
      if (id) deployed.add(id);
    });
  });
  const agentStatuses = Array.isArray(plugin.agent_statuses) ? plugin.agent_statuses : [];
  agentStatuses.forEach((status) => {
    if (status && status.target_scope === "active") {
      const id = String(status.agent_id || "").trim();
      if (id) deployed.add(id);
    }
  });
  const publishedEntries = Array.isArray(plugin.published_entries) ? plugin.published_entries : [];
  publishedEntries.forEach((entry) => {
    const id = String((entry && entry.agent_id) || "").trim();
    if (id) deployed.add(id);
  });
  const automaticPolicyFace = Boolean(
    plugin && plugin.package && plugin.package.runtime && plugin.package.runtime.policy,
  );
  if (automaticPolicyFace && instances.length > 0) {
    agents.forEach((agent) => deployed.add(agent.id));
  }
  agentsCache = agents.filter((agent) => deployed.has(agent.id));
  const requested = new URLSearchParams(window.location.search).get("agent_id") || "";
  selectedAgentID = agentsCache.some((agent) => agent.id === requested)
    ? requested
    : agentsCache.length === 1
      ? agentsCache[0].id
      : "";
  agentPicker.refresh(selectedAgentID);
};

const ruleDialog = $("#rule-dialog");
const eventDialog = $("#event-dialog");
const confirmDialog = $("#confirm-dialog");
const importDialog = $("#import-dialog");
const overlayDialog = $("#overlay-dialog");
const rateRuleDialog = $("#rate-rule-dialog");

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
  [workspaceNode, contextNode, entryTableWrap, eventTableWrap, $("#recent-events")].filter(Boolean);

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
  if (/^(Failed to fetch|NetworkError|Load failed|network error)$/i.test(trimmed)) return false;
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
  ({
    path: "请求路径",
    query: "查询参数",
    headers: "请求头",
    header: "指定请求头",
    body: "请求体",
    method: "HTTP 方法",
    host: "主机名",
    uri: "完整 URI",
    ip: "客户端 IP",
    cookie: "Cookie",
    user_agent: "User-Agent",
  })[target] || target;

const categoryLabel = (cat) => {
  const found = CANONICAL_CATEGORIES.find((c) => c.key === cat);
  if (found) return pickL(found.zh, found.en);
  if (cat === "custom") return pickL("自定义规则", "Custom Rules");
  return cat || "";
};

const profileLabel = (p) =>
  ({
    relaxed: pickL("宽松", "Relaxed"),
    balanced: pickL("平衡", "Balanced"),
    strict: pickL("严格", "Strict"),
  })[p] || p;

const actionLabel = (action) =>
  ({
    deny: pickL("拦截", "Deny"),
    observe: pickL("仅检测", "Observe"),
    allow_skip: pickL("白名单跳过", "Allow Skip"),
    score: pickL("累加异常分", "Add Score"),
  })[action] || action;

const operatorLabel = (op) =>
  ({
    contains: "包含",
    equals: "精确等于",
    exact: "精确等于",
    prefix: "前缀",
    suffix: "后缀",
    glob: "通配符",
    regex: "安全正则",
    cidr: "CIDR 网段",
    gt: "大于",
    lt: "小于",
  })[op] || op;

const isSkipReason = (reason) => {
  const r = String(reason || "").trim();
  if (!r || r === "rule_matched" || r === "rule_match" || r === "rate_limit_exceeded" || r === "active_ban") {
    return false;
  }
  return true;
};

const eventMode = (event) => {
  if (!event) return "observe";
  if (event.disposition === "deny") return "deny";
  if (isSkipReason(event.reason)) return "skip";
  return "observe";
};

const isLegacyMissingRuleEvent = (event) =>
  Boolean(event && !String(event.rule_id || "").trim() && eventMode(event) !== "skip");

const reasonLabel = (reason, event = null) => {
  const r = String(reason || "").trim();
  const known = {
    rule_matched: pickL("命中检测规则", "Matched detection rule"),
    rule_match: pickL("命中检测规则", "Matched detection rule"),
    body_window_skipped: pickL("请求体未完整检查", "Request body not fully inspected"),
    trusted_source_unavailable: pickL("无法确认请求来源", "Unable to verify request source"),
    source_unauthenticated: pickL("无法确认请求来源", "Unable to verify request source"),
    event_details_unavailable: pickL("检查结果详情不可用", "Inspection details unavailable"),
    rate_limit_exceeded: pickL("触发频控限速", "Rate limit exceeded"),
    active_ban: pickL("触发临时封禁", "Active temporary ban"),
  };
  if (known[r]) return known[r];
  if (r) return r;
  if (isLegacyMissingRuleEvent(event)) {
    return pickL("检测原因未上报（旧版节点 Agent）", "Reason not reported (legacy node Agent)");
  }
  return pickL("未提供原因", "No reason provided");
};

const eventLabel = (event) =>
  ({ deny: "已拦截", observe: "仅检测", skip: "检查未完成" })[eventMode(event)];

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
  if (!entry.enabled) return { mode: "disabled", label: "入口已停用", tone: "", glyph: "—" };
  if (entry.overlay_invalid) return { mode: "invalid", label: "防护配置异常", tone: "danger", glyph: "!" };
  if (!entry.attached) return { mode: "skip", label: "未挂载防护", tone: "warning", glyph: "⊘" };
  if (entry.mode === "deny") return { mode: "deny", label: "检测并拦截", tone: "success", glyph: "✓" };
  return { mode: "observe", label: "仅检测", tone: "info", glyph: "◉" };
};

const entryHasStructuredOverlay = (entry) => {
  const ov = entry && entry.overlay;
  if (!ov || typeof ov !== "object") return false;
  return Boolean(
    ov.profile ||
      ov.anomaly_threshold ||
      ov.truncated_body_action ||
      ov.body_truncated_action ||
      (Array.isArray(ov.disabled_groups) && ov.disabled_groups.length) ||
      (Array.isArray(ov.disabled_rules) && ov.disabled_rules.length) ||
      (ov.rule_overrides && Object.keys(ov.rule_overrides).length) ||
      (Array.isArray(ov.exclusions) && ov.exclusions.length) ||
      (Array.isArray(ov.extra_exclusions) && ov.extra_exclusions.length) ||
      (Array.isArray(ov.rate_rules) && ov.rate_rules.length) ||
      ov.block_response,
  );
};

// Pure helper: constructs canonical host entry overlay payload, NEVER sending body_inspect_max_bytes.
const buildOverlayPayload = (raw) => {
  const out = {};
  if (raw.mode === "observe" || raw.mode === "deny") out.mode = raw.mode;
  if (raw.profile === "relaxed" || raw.profile === "balanced" || raw.profile === "strict") {
    out.profile = raw.profile;
  }
  const threshold = Number(raw.anomaly_threshold) || 0;
  if (threshold > 0) out.anomaly_threshold = threshold;
  const trunc = String(raw.truncated_body_action || "").trim();
  if (trunc) out.truncated_body_action = trunc;
  if (Array.isArray(raw.disabled_groups) && raw.disabled_groups.length > 0) {
    out.disabled_groups = raw.disabled_groups;
  }
  if (raw.rule_overrides && Object.keys(raw.rule_overrides).length > 0) {
    out.rule_overrides = raw.rule_overrides;
  }
  if (Array.isArray(raw.exclusions) && raw.exclusions.length > 0) {
    out.exclusions = raw.exclusions;
  }
  if (Array.isArray(raw.rate_rules) && raw.rate_rules.length > 0) {
    out.rate_rules = raw.rate_rules;
  }
  if (raw.block_response && (Number(raw.block_response.status_code) > 0 || String(raw.block_response.message || "").trim())) {
    const br = {};
    if (Number(raw.block_response.status_code) > 0) br.status_code = Number(raw.block_response.status_code);
    if (String(raw.block_response.message || "").trim()) br.message = String(raw.block_response.message).trim();
    out.block_response = br;
  }
  return out;
};

const eventDetailExclusionState = (event) => {
  const hasRuleID = Boolean(event && String(event.rule_id || "").trim());
  const cat = String((event && event.category) || "").trim();
  const hasGroup = Boolean(cat && cat !== "custom");
  const prefillPath = exclusionPathPrefill(event && event.path);
  const hasPath = Boolean(prefillPath);
  return {
    canExcludeRule: hasRuleID,
    canExcludeGroup: hasGroup,
    canExcludePath: hasPath,
    prefillPath,
    legacyMissingRule: isLegacyMissingRuleEvent(event),
  };
};

const listState = {
  entry: { page: 1, query: "", mode: "" },
  event: {
    page: 1,
    query: "",
    path: "",
    category: "",
    rule_id: "",
    source: "",
    since: "",
    mode: "",
    cursorStack: [""],
    cursorIndex: 0,
    nextCursor: "",
    useServerEvents: false,
  },
  managed: { page: 1, pageSize: 25, q: "", category: "", profile: "", target: "", enabled: "" },
  custom: { page: 1, pageSize: 20, q: "", action: "", enabled: "" },
  exclusion: { page: 1, pageSize: 20, q: "", rule_group: "" },
};

let activeTab = "overview";
let activeRuleTab = "managed";
let requestSequence = 0;
let activeStateController = null;
let managedRulesCache = null;
let managedPageData = null;
let customPageData = null;
let exclusionPageData = null;
let rateRulesData = [];
let bansData = null;
const expandedManagedGroups = new Set();
const selectedCustomIDs = new Set();
const selectedExclusionIDs = new Set();
const searchTimers = { entry: null, event: null, managed: null, custom: null, exclusion: null };
let latestState = null;
let latestEvents = null;
let eventFailure = null;
let detailEvent = null;
let latestSimResult = null;
let serverEventsUnsupported = false;
let editingCustomRuleID = "";
let editingExclusionID = "";
let editingRateRuleID = "";
let editingOverlayEntry = null;
let importKind = "rules";

const hasActiveEventFilters = () => {
  const st = listState.event;
  return Boolean(
    st.query ||
      st.path ||
      st.category ||
      st.rule_id ||
      st.source ||
      st.since ||
      st.mode ||
      st.cursorIndex > 0,
  );
};

const ALL_TABS = ["overview", "events", "rules", "scope", "ratelimit", "simulator"];

const switchTab = (tab, { skipFetch = false } = {}) => {
  if (!ALL_TABS.includes(tab)) return;
  closeOpenCustomSelect({ restoreFocus: false });
  activeTab = tab;
  ALL_TABS.forEach((name) => {
    const trigger = $("#tab-" + name);
    const view = $("#view-" + name);
    if (!trigger || !view) return;
    trigger.setAttribute("aria-selected", String(name === tab));
    trigger.tabIndex = name === tab ? 0 : -1;
    view.hidden = name !== tab;
  });
  if (tab === "events" && selectedAgentID && !skipFetch) {
    if (!serverEventsUnsupported) void fetchServerEvents();
    else void refreshWorkspace("events", { skipServerEvents: true });
  } else if (tab === "rules" && selectedAgentID) {
    void loadActiveRuleSubtab();
  } else if (tab === "ratelimit" && selectedAgentID) {
    void loadRateLimitTab();
  } else if (tab === "simulator") {
    syncSimulatorEntryOptions();
  }
};

const bindTabs = (selector, values, current, change) => {
  const kitHandlesKeys = Boolean(window.NREUI && typeof window.NREUI.initTabs === "function");
  document.querySelectorAll(selector).forEach((button, index) => {
    button.addEventListener("click", () => change(values[index]));
    if (!kitHandlesKeys) {
      button.addEventListener("keydown", (event) => {
        if (!["ArrowLeft", "ArrowRight", "Home", "End"].includes(event.key)) return;
        event.preventDefault();
        const next =
          event.key === "Home"
            ? 0
            : event.key === "End"
              ? values.length - 1
              : (values.indexOf(current()) + (event.key === "ArrowRight" ? 1 : -1) + values.length) %
                values.length;
        change(values[next]);
        document.querySelectorAll(selector)[next]?.focus();
      });
    }
  });
};

bindTabs(".waf-tabbar [data-tab]", ALL_TABS, () => activeTab, switchTab);
document.querySelectorAll("[data-open-tab]").forEach((button) =>
  button.addEventListener("click", () => switchTab(button.dataset.openTab)),
);

const renderPagination = (kind, info, onNavigate = null) => {
  const root = $("#" + kind + "-pagination");
  if (!root) return;
  root.replaceChildren();
  root.hidden = !info || !info.total;
  if (!info) return;
  if (listState[kind]) listState[kind].page = info.page;
  const pages = Math.max(1, Math.ceil(info.total / info.page_size));
  const summary = document.createElement("span");
  summary.textContent = `共 ${info.total} 条 · 每页 ${info.page_size} 条`;
  const actions = document.createElement("div");
  actions.className = "actions";
  const label = document.createElement("span");
  label.textContent = `${info.page} / ${pages}`;
  const button = (text, delta, disabled) => {
    const node = document.createElement("button");
    node.type = "button";
    node.className = "ui-btn ui-btn--secondary ui-btn--sm";
    node.textContent = text;
    node.disabled = disabled;
    node.addEventListener("click", () => {
      if (onNavigate) {
        onNavigate(info.page + delta);
      } else {
        listState[kind].page += delta;
        refreshWorkspace(kind === "event" ? "events" : "entries");
      }
    });
    return node;
  };
  actions.append(button("上一页", -1, info.page <= 1), label, button("下一页", 1, info.page >= pages));
  root.append(summary, actions);
  const count = $("#" + kind + "-count");
  if (count && (kind === "entry" || kind === "event")) count.textContent = info.total;
};

const renderEventCursorPagination = () => {
  const root = $("#event-pagination");
  if (!root) return;
  if (!listState.event.useServerEvents) {
    renderPagination("event", eventFailure ? null : latestEvents);
    return;
  }
  root.replaceChildren();
  const count = latestEvents?.events?.length || 0;
  const hasPrev = listState.event.cursorIndex > 0;
  const hasNext = Boolean(listState.event.nextCursor);
  root.hidden = Boolean(eventFailure) || (!count && !hasPrev);
  if (root.hidden) return;

  const summary = document.createElement("span");
  summary.textContent = `本页 ${count} 条 · 服务端游标分页`;
  const actions = document.createElement("div");
  actions.className = "actions";
  const pageNum = document.createElement("span");
  pageNum.textContent = `#${listState.event.cursorIndex + 1}`;

  const prevBtn = document.createElement("button");
  prevBtn.type = "button";
  prevBtn.className = "ui-btn ui-btn--secondary ui-btn--sm";
  prevBtn.textContent = "上一页";
  prevBtn.disabled = !hasPrev;
  prevBtn.addEventListener("click", () => {
    if (listState.event.cursorIndex <= 0) return;
    listState.event.cursorIndex -= 1;
    void fetchServerEvents();
  });

  const nextBtn = document.createElement("button");
  nextBtn.type = "button";
  nextBtn.className = "ui-btn ui-btn--secondary ui-btn--sm";
  nextBtn.textContent = "下一页";
  nextBtn.disabled = !hasNext;
  nextBtn.addEventListener("click", () => {
    if (!listState.event.nextCursor) return;
    listState.event.cursorIndex += 1;
    listState.event.cursorStack[listState.event.cursorIndex] = listState.event.nextCursor;
    void fetchServerEvents();
  });

  actions.append(prevBtn, pageNum, nextBtn);
  root.append(summary, actions);
};

const fetchServerEvents = async () => {
  if (!selectedAgentID) return;
  if (serverEventsUnsupported) {
    await refreshWorkspace("events", { skipServerEvents: true });
    return;
  }
  const st = listState.event;
  const params = new URLSearchParams({
    agent_id: selectedAgentID,
    limit: "20",
  });
  if (st.query) params.set("q", st.query);
  if (st.path) params.set("path", st.path);
  if (st.category) params.set("category", st.category);
  if (st.rule_id) params.set("rule_id", st.rule_id);
  if (st.source) params.set("source", st.source);
  if (st.mode) params.set("mode", st.mode);
  const sinceISO = eventSinceTimestamp(st.since);
  if (sinceISO) params.set("since", sinceISO);
  const cursor = st.cursorStack[st.cursorIndex] || "";
  if (cursor) params.set("cursor", cursor);

  try {
    const res = await panelJSON(`api/events?${params}`);
    st.useServerEvents = true;
    st.nextCursor = res.next_cursor || "";
    eventFailure = res.events_available === false ? res.error || "宿主事件记录暂时不可用。" : null;
    latestEvents = {
      events: res.events || [],
      recent: latestEvents?.recent || (res.events || []).slice(0, 5),
      summary: res.summary || latestEvents?.summary || {},
      total: res.total ?? (res.events || []).length,
      page: st.cursorIndex + 1,
      page_size: 20,
    };
    renderEvents();
  } catch (error) {
    // Graceful fallback if mock/older backend doesn't implement /api/events
    if (error && error.status === 404) {
      serverEventsUnsupported = true;
      st.useServerEvents = false;
      await refreshWorkspace("events", { skipServerEvents: true });
      return;
    }
    eventFailure = error.message || "宿主事件记录暂时不可用。";
    renderEvents();
  }
};

const syncEventFilterUI = ({ autoExpand = false } = {}) => {
  const st = listState.event;
  const advPanel = $("#event-adv-panel");
  const advToggle = $("#event-adv-toggle");
  const advCountEl = $("#event-adv-count");
  const chipsRoot = $("#event-active-chips");

  const advEntries = [
    { key: "path", label: "路径", val: st.path },
    { key: "category", label: "分类", val: st.category, display: st.category ? categoryLabel(st.category) : "" },
    { key: "rule_id", label: "规则", val: st.rule_id },
    { key: "source", label: "来源", val: st.source },
  ].filter((x) => Boolean(x.val));

  if (advCountEl) {
    advCountEl.hidden = advEntries.length === 0;
    advCountEl.textContent = String(advEntries.length);
  }
  if (autoExpand && advEntries.length > 0 && advPanel && advToggle) {
    advPanel.hidden = false;
    advToggle.setAttribute("aria-expanded", "true");
  }

  if (chipsRoot) {
    const allChips = [
      ...(st.query ? [{ key: "query", label: "搜索", display: st.query }] : []),
      ...(st.mode
        ? [
            {
              key: "mode",
              label: "结果",
              display: st.mode === "deny" ? "已拦截" : st.mode === "observe" ? "仅检测" : "检查未完成",
            },
          ]
        : []),
      ...(st.since
        ? [
            {
              key: "since",
              label: "时间",
              display:
                st.since === "1h" ? "最近 1 小时" : st.since === "24h" ? "最近 24 小时" : "最近 7 天",
            },
          ]
        : []),
      ...advEntries.map((item) => ({ key: item.key, label: item.label, display: item.display || item.val })),
    ];
    chipsRoot.replaceChildren();
    chipsRoot.hidden = allChips.length === 0;
    if (allChips.length > 0) {
      allChips.forEach((chip) => {
        const btn = document.createElement("button");
        btn.type = "button";
        btn.className = "waf-filter-chip";
        const lbl = document.createElement("span");
        lbl.className = "waf-filter-chip__key";
        lbl.textContent = `${translateUI(chip.label)}:`;
        const val = document.createElement("span");
        val.className = "waf-filter-chip__val";
        val.textContent = translateUI(chip.display);
        const x = document.createElement("span");
        x.className = "waf-filter-chip__x";
        x.setAttribute("aria-hidden", "true");
        x.textContent = "×";
        btn.append(lbl, val, x);
        btn.addEventListener("click", () => {
          const next = {
            query: st.query,
            path: st.path,
            category: st.category,
            rule_id: st.rule_id,
            source: st.source,
            since: st.since,
            mode: st.mode,
          };
          next[chip.key] = "";
          showEvents(next);
        });
        chipsRoot.append(btn);
      });
      if (allChips.length > 1) {
        const clearBtn = document.createElement("button");
        clearBtn.type = "button";
        clearBtn.className = "waf-filter-chip waf-filter-chip--clear";
        clearBtn.textContent = translateUI("全部清除");
        clearBtn.addEventListener("click", () => showEvents({}));
        chipsRoot.append(clearBtn);
      }
    }
  }
};

$("#event-adv-toggle")?.addEventListener("click", () => {
  const panel = $("#event-adv-panel");
  const toggle = $("#event-adv-toggle");
  if (!panel || !toggle) return;
  const willOpen = panel.hidden;
  panel.hidden = !willOpen;
  toggle.setAttribute("aria-expanded", String(willOpen));
});

const showEvents = (filters = {}) => {
  if (typeof filters === "string") {
    filters = { mode: filters };
  }
  if (searchTimers.event) {
    clearTimeout(searchTimers.event);
    searchTimers.event = null;
  }
  listState.event = {
    page: 1,
    query: filters.query || "",
    path: filters.path || "",
    category: filters.category || "",
    rule_id: filters.rule_id || "",
    source: filters.source || "",
    since: filters.since || "",
    mode: filters.mode || "",
    cursorStack: [""],
    cursorIndex: 0,
    nextCursor: "",
    useServerEvents: !serverEventsUnsupported,
  };
  if ($("#event-query")) $("#event-query").value = listState.event.query;
  if ($("#event-path")) $("#event-path").value = listState.event.path;
  if ($("#event-category")) $("#event-category").value = listState.event.category;
  if ($("#event-rule-id")) $("#event-rule-id").value = listState.event.rule_id;
  if ($("#event-source")) $("#event-source").value = listState.event.source;
  if ($("#event-since")) $("#event-since").value = listState.event.since;
  if ($("#event-mode")) $("#event-mode").value = listState.event.mode;
  syncAllCustomSelects($("#event-search-form"));
  syncEventFilterUI({ autoExpand: true });
  switchTab("events", { skipFetch: true });
  if (!serverEventsUnsupported) void fetchServerEvents();
  else void refreshWorkspace("events", { skipServerEvents: true });
};

document.querySelectorAll("[data-event-mode]").forEach((button) =>
  button.addEventListener("click", () => showEvents({ mode: button.dataset.eventMode })),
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
    showStatus(`${entry.frontend_url || entry.rule_ref} 已切为${label}。`, false);
  } catch (error) {
    showStatus(error.message, true);
  } finally {
    controls.forEach((control) => {
      control.disabled = !entry.enabled || !entry.attached || entry.overlay_invalid;
    });
  }
};

const syncEntrySuggestions = () => {
  const entryListEl = $("#waf-entry-suggestions");
  const hostListEl = $("#waf-host-suggestions");
  const entries = Array.isArray(latestState?.entries) ? latestState.entries : [];
  if (entryListEl) {
    entryListEl.replaceChildren();
    entries.forEach((e) => {
      if (!e.rule_ref) return;
      const opt = document.createElement("option");
      opt.value = e.rule_ref;
      opt.label = e.frontend_url || e.rule_ref;
      entryListEl.append(opt);
    });
  }
  if (hostListEl) {
    hostListEl.replaceChildren();
    const seen = new Set();
    entries.forEach((e) => {
      let host = "";
      try {
        host = new URL(e.frontend_url || "").host;
      } catch {
        host = String(e.frontend_url || "").replace(/^https?:\/\//i, "").split("/")[0];
      }
      if (!host || seen.has(host)) return;
      seen.add(host);
      const opt = document.createElement("option");
      opt.value = host;
      hostListEl.append(opt);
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
    meta.className = "waf-entry-meta ui-mono";
    meta.textContent = `后端 · ${entry.backend || "未配置"}`;
    targetCell.append(title, meta);
    if (entryHasStructuredOverlay(entry)) {
      const ovRow = document.createElement("div");
      ovRow.className = "waf-entry-overlay-tags";
      const ovBadge = document.createElement("span");
      ovBadge.className = "ui-badge ui-badge--info ui-badge--plain";
      ovBadge.textContent = "已配置高级覆盖";
      ovRow.append(ovBadge);
      const ov = entry.overlay || {};
      const hints = [];
      if (ov.profile) hints.push(profileLabel(ov.profile));
      if (ov.anomaly_threshold > 0) hints.push(`${pickL("阈值", "Threshold")} ${ov.anomaly_threshold}`);
      if (Array.isArray(ov.exclusions) && ov.exclusions.length) hints.push(`${ov.exclusions.length} ${pickL("排除", "excl")}`);
      if (Array.isArray(ov.rate_rules) && ov.rate_rules.length) hints.push(`${ov.rate_rules.length} QPS`);
      if (hints.length) {
        const hintSpan = document.createElement("span");
        hintSpan.className = "waf-entry-overlay-hint";
        hintSpan.textContent = hints.join(" · ");
        ovRow.append(hintSpan);
      }
      targetCell.append(ovRow);
    }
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
      button.disabled = !entry.enabled || !entry.attached || entry.overlay_invalid;
      button.title = mode === "deny" ? "仅拒绝命中 WAF 规则的请求" : "记录命中，不阻断请求";
      button.addEventListener("click", () => changeEntryMode(entry, mode, controls, label));
      controls.push(button);
      switchGroup.append(button);
    });
    modeCell.append(switchGroup);

    const actionCell = document.createElement("td");
    actionCell.className = "waf-table-actions";
    const actionWrap = document.createElement("div");
    actionWrap.className = "waf-entry-actions";

    const overlayButton = document.createElement("button");
    overlayButton.type = "button";
    overlayButton.className = "ui-btn ui-btn--secondary ui-btn--sm";
    overlayButton.dataset.overlayEdit = entry.rule_ref || "";
    overlayButton.textContent = "高级覆盖";
    overlayButton.disabled = !entry.attached;
    overlayButton.addEventListener("click", () => openOverlayDialog(entry));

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
      showEvents({ query: site });
    });

    actionWrap.append(overlayButton, eventsButton);
    actionCell.append(actionWrap);
    row.append(targetCell, statusCell, modeCell, actionCell);
    if (entryList) entryList.append(row);
  });
  syncSimulatorEntryOptions();
  syncEntrySuggestions();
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

const formatRemainingTTL = (ttlMs) => {
  const sec = Math.max(0, Math.ceil((Number(ttlMs) || 0) / 1000));
  if (sec < 60) return pickL(`${sec} 秒`, `${sec}s`);
  const min = Math.floor(sec / 60);
  const rem = sec % 60;
  return pickL(`${min} 分 ${rem} 秒`, `${min}m ${rem}s`);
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
  return clean.slice(0, 256);
};

const replayEventInSimulator = (event) => {
  if (!event) return;
  closeKitDialog(eventDialog);
  const rawPath = String(event.path || "/");
  const qIdx = rawPath.indexOf("?");
  const cleanPath = qIdx >= 0 ? rawPath.slice(0, qIdx) || "/" : rawPath;
  const cleanQuery = qIdx >= 0 ? rawPath.slice(qIdx + 1) : "";
  if ($("#sim-method")) $("#sim-method").value = (event.method || "GET").toUpperCase();
  if ($("#sim-host")) $("#sim-host").value = event.site || "";
  if ($("#sim-path")) $("#sim-path").value = cleanPath;
  if ($("#sim-query")) $("#sim-query").value = cleanQuery;
  if ($("#sim-source-ip")) $("#sim-source-ip").value = event.source_address || "";
  if ($("#sim-body")) $("#sim-body").value = event.target === "body" && event.matched_sample ? event.matched_sample : "";
  syncAllCustomSelects($("#simulator-form"));
  switchTab("simulator");
  showStatus("已将事件请求载入模拟测试器。", false);
};

const renderEventDetailContent = (event) => {
  const legacyMissing = isLegacyMissingRuleEvent(event);
  const exclState = eventDetailExclusionState(event);
  const mode = eventMode(event);

  const ruleText = event.rule_id
    ? event.rule_id
    : legacyMissing
      ? "规则 ID 未上报（请升级节点 Agent）"
      : "未命中具体规则";

  const requestRows = [];
  if (event.event_id) {
    requestRows.push({
      key: "事件追踪号",
      html: `<span class="waf-event-id-row"><code class="ui-mono">${escapeText(event.event_id)}</code><button id="copy-event-id" class="ui-btn ui-btn--secondary ui-btn--sm" type="button">复制</button></span>`,
    });
  }
  if (event.request_id) {
    requestRows.push({ key: "请求追踪号", value: event.request_id, mono: true });
  }
  requestRows.push({ key: "发生时间", value: formatEventTime(event.created_at) });
  if (event.source_address) {
    requestRows.push({
      key: "来源地址",
      html: `<span class="waf-event-id-row"><code class="ui-mono">${escapeText(event.source_address)}</code><button id="filter-event-source" class="ui-btn ui-btn--ghost ui-btn--sm" type="button">筛选此 IP</button></span>`,
    });
  }
  if (event.method) {
    requestRows.push({
      key: "HTTP 方法",
      html: `<span class="waf-method-pill" data-method="${escapeText(event.method.toUpperCase())}">${escapeText(event.method.toUpperCase())}</span>`,
    });
  }
  requestRows.push({ key: "站点", value: event.site || "未标记" });
  requestRows.push({ key: "请求路径", value: event.path || "未提供", mono: Boolean(event.path) });

  const diagRows = [];
  diagRows.push({ key: "处理结果", value: eventLabel(event) });
  diagRows.push({ key: "命中规则", value: ruleText, mono: Boolean(event.rule_id) });
  if (event.rule_ids && event.rule_ids !== event.rule_id) {
    diagRows.push({ key: "全部命中规则", value: event.rule_ids, mono: true });
  }
  if (event.category) {
    diagRows.push({ key: "规则分类", value: categoryLabel(event.category) });
  }
  if (event.target) {
    diagRows.push({ key: "命中目标", value: targetLabel(event.target) });
  }
  if (Number(event.score) > 0) {
    diagRows.push({ key: "异常分值", value: String(event.score), mono: true });
  }
  diagRows.push({ key: "检查说明", value: reasonLabel(event.reason, event) });
  if (event.digest || !event.source_address) {
    diagRows.push({ key: "来源指纹", value: event.digest || "未提供", mono: Boolean(event.digest) });
  }

  let explanation = "";
  if (legacyMissing) {
    explanation =
      mode === "deny"
        ? "WAF 已拒绝该请求，但旧版节点 Agent 未上报具体规则 ID。可按路径前缀创建排除，或升级节点 Agent 获取完整诊断信息。"
        : "WAF 检测命中了该请求（仅检测放行），但旧版节点 Agent 未上报具体规则 ID。可按路径前缀创建排除，或升级节点 Agent 获取完整诊断信息。";
  } else if (mode === "deny") {
    explanation = "该请求命中检测规则，WAF 已拒绝请求。请结合业务判断是否为误报。";
  } else if (mode === "observe") {
    explanation = "该请求命中检测规则，但入口处于仅检测模式，请求仍然放行。";
  } else {
    explanation = "本次检查未完整完成，不能据此判断请求安全。请先查看检查说明。";
  }

  const renderRows = (list) =>
    `<dl class="waf-event-fields">${list
      .map((item) => {
        const dd = item.html
          ? item.html
          : item.mono
            ? `<code class="ui-mono">${escapeText(item.value)}</code>`
            : escapeText(item.value);
        return `<div><dt>${item.key}</dt><dd>${dd}</dd></div>`;
      })
      .join("")}</dl>`;

  const sampleHTML = event.matched_sample
    ? `<div class="waf-sample-block">
        <div class="waf-sample-block__head">
          <div>
            <strong>脱敏命中载荷片段</strong>
            <span class="ui-tertiary" aria-hidden="true"> · </span>
            <span class="ui-tertiary">敏感凭据已在产源和宿主侧双重脱敏</span>
          </div>
          <button id="copy-event-sample" class="ui-btn ui-btn--ghost ui-btn--sm" type="button">复制载荷</button>
        </div>
        <pre class="waf-sample-code"><code>${escapeText(event.matched_sample)}</code></pre>
      </div>`
    : "";

  const scorePill =
    Number(event.score) > 0
      ? `<span class="ui-badge ui-badge--plain">${pickL("异常分", "Score")} ${escapeText(String(event.score))}</span>`
      : "";

  const container = $("#event-detail");
  if (!container) return;
  container.innerHTML =
    `<div class="waf-event-hero">
      <div class="waf-event-hero__badges">${eventBadge(event)}${scorePill}</div>
      <button id="event-replay-sim" class="ui-btn ui-btn--secondary ui-btn--sm" type="button">在模拟测试中重放</button>
    </div>` +
    `<section class="waf-detail-card"><h3 class="waf-detail-card__title">请求摘要</h3>${renderRows(requestRows)}</section>` +
    `<section class="waf-detail-card"><h3 class="waf-detail-card__title">命中诊断</h3>${renderRows(diagRows)}</section>` +
    sampleHTML +
    `<p class="waf-event-explanation" data-tone="${mode === "deny" ? "danger" : mode === "skip" ? "warning" : "info"}">${explanation}</p>` +
    `<p class="ui-help-text">确认属于正常业务请求后，可按单条规则、所属规则组或当前路径前缀快捷创建排除。</p>`;

  const copyBtn = $("#copy-event-id");
  if (copyBtn && event.event_id) {
    copyBtn.addEventListener("click", async () => {
      const ok = await copyToClipboard(event.event_id);
      copyBtn.textContent = ok ? "已复制" : "复制失败";
      showStatus(ok ? "已复制" : "复制失败", !ok);
      setTimeout(() => {
        if (copyBtn.isConnected) copyBtn.textContent = "复制";
      }, 1800);
    });
  }

  const copySampleBtn = $("#copy-event-sample");
  if (copySampleBtn && event.matched_sample) {
    copySampleBtn.addEventListener("click", async () => {
      const ok = await copyToClipboard(event.matched_sample);
      copySampleBtn.textContent = ok ? "已复制" : "复制失败";
      setTimeout(() => {
        if (copySampleBtn.isConnected) copySampleBtn.textContent = "复制载荷";
      }, 1800);
    });
  }

  const filterSrcBtn = $("#filter-event-source");
  if (filterSrcBtn && event.source_address) {
    filterSrcBtn.addEventListener("click", () => {
      closeKitDialog(eventDialog);
      showEvents({ source: event.source_address });
    });
  }

  const replayBtn = $("#event-replay-sim");
  if (replayBtn) {
    replayBtn.addEventListener("click", () => replayEventInSimulator(event));
  }

  const ruleBtn = $("#event-create-exclusion");
  const groupBtn = $("#event-exclude-group");
  const pathBtn = $("#event-exclude-path");

  if (ruleBtn) {
    ruleBtn.disabled = !exclState.canExcludeRule;
    ruleBtn.className = exclState.canExcludeRule ? "ui-btn" : "ui-btn ui-btn--secondary";
    ruleBtn.title = exclState.canExcludeRule
      ? ""
      : "旧版节点未上报规则 ID，请使用“排除此路径”或升级节点 Agent";
  }
  if (groupBtn) {
    groupBtn.disabled = !exclState.canExcludeGroup;
    groupBtn.title = exclState.canExcludeGroup ? "" : "当前事件未包含可排除的规则分类组";
  }
  if (pathBtn) {
    pathBtn.disabled = !exclState.canExcludePath;
    pathBtn.className = !exclState.canExcludeRule && exclState.canExcludePath ? "ui-btn" : "ui-btn ui-btn--secondary";
    pathBtn.title = exclState.canExcludePath ? "" : "当前事件缺少有效请求路径";
  }
};

const eventDetail = (event) => {
  detailEvent = event;
  renderEventDetailContent(event);
  openKitDialog(eventDialog);
};

const eventRow = (event) => {
  const row = document.createElement("tr");
  row.className = "waf-event-row";
  const timeCell = document.createElement("td");
  timeCell.className = "ui-mono waf-event-time";
  timeCell.textContent = formatEventTime(event.created_at);

  const siteCell = document.createElement("td");
  const headLine = document.createElement("div");
  headLine.className = "waf-event-site-head";
  if (event.method) {
    const m = document.createElement("span");
    m.className = "waf-method-pill";
    m.dataset.method = event.method.toUpperCase();
    m.textContent = event.method.toUpperCase();
    headLine.append(m);
  }
  const site = document.createElement("strong");
  site.textContent = event.site || pickL("未标记站点", "Unlabeled Site");
  headLine.append(site);
  siteCell.append(headLine);
  if (event.path) {
    const pathLine = document.createElement("small");
    pathLine.className = "ui-mono waf-event-path";
    pathLine.textContent = event.path;
    siteCell.append(pathLine);
  }
  if (event.source_address) {
    const srcLine = document.createElement("small");
    srcLine.className = "ui-mono waf-event-source";
    srcLine.textContent = event.source_address;
    siteCell.append(srcLine);
  }

  const ruleCell = document.createElement("td");
  const rule = document.createElement("span");
  rule.className = event.rule_id ? "ui-mono waf-event-rule" : "waf-event-rule";
  rule.textContent =
    event.rule_id ||
    (eventMode(event) === "skip"
      ? "检查未完成"
      : isLegacyMissingRuleEvent(event)
        ? "规则 ID 未上报"
        : "检查异常");
  const reason = document.createElement("small");
  const extraParts = [];
  if (event.category) extraParts.push(categoryLabel(event.category));
  if (Number(event.score) > 0) extraParts.push(`${pickL("分值", "Score")} ${event.score}`);
  extraParts.push(reasonLabel(event.reason, event));
  reason.textContent = extraParts.join(" · ");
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
  detailButton.addEventListener("click", (e) => {
    e.stopPropagation();
    eventDetail(event);
  });
  actionCell.append(detailButton);

  row.addEventListener("click", (e) => {
    if (e.target && e.target.closest && e.target.closest("button, a, input, select")) return;
    eventDetail(event);
  });

  row.append(timeCell, siteCell, ruleCell, statusCell, actionCell);
  return row;
};

const renderEvents = () => {
  if (eventList) eventList.replaceChildren();
  const events = latestEvents?.events || [];
  const st = listState.event;
  const filtered = Boolean(
    st.query || st.path || st.category || st.rule_id || st.source || st.since || st.mode,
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
    $("#event-count").textContent = eventFailure ? "—" : latestEvents?.total ?? events.length;
  renderEventCursorPagination();
  syncEventFilterUI();
  if ($("#event-retention"))
    $("#event-retention").textContent =
      "展示宿主策略事件存储返回的近期记录，支持按时间、路径、规则、分类、来源与结果筛选及服务端游标翻页。";
};

// ============================================================================
// Rules Workspace: Managed Catalog, Custom Rules, Exclusions, Import/Export
// ============================================================================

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
  if (addRule) {
    addRule.textContent = tab === "exclusion" ? "添加排除规则" : "添加自定义规则";
  }
  if (selectedAgentID) {
    void loadActiveRuleSubtab();
  }
};

bindTabs(".waf-rule-tabs [role=tab]", ["managed", "custom", "exclusion"], () => activeRuleTab, switchRuleTab);

const loadActiveRuleSubtab = async () => {
  if (activeRuleTab === "managed") await fetchManagedRules();
  else if (activeRuleTab === "custom") await fetchCustomRules();
  else if (activeRuleTab === "exclusion") await fetchExclusions();
};

const fetchManagedRules = async () => {
  const st = listState.managed;
  const params = new URLSearchParams({
    page: String(st.page),
    page_size: String(st.pageSize),
  });
  if (st.q) params.set("q", st.q);
  if (st.category) params.set("category", st.category);
  if (st.profile) params.set("profile", st.profile);
  if (st.target) params.set("target", st.target);
  if (st.enabled) params.set("enabled", st.enabled);
  try {
    managedPageData = await panelJSON(`api/managed-rules?${params}`);
    renderManagedCatalog();
  } catch (error) {
    if (error && error.status === 404) {
      managedPageData = null;
      renderManagedCatalog();
      return;
    }
    showStatus(error.message, true);
  }
};

const renderManagedGroupOverrides = (groupOverrides = {}) => {
  const container = $("#managed-group-overrides");
  const countBadge = $("#managed-group-override-count");
  if (!container) return;
  container.replaceChildren();
  const activeCount = Object.values(groupOverrides || {}).filter((v) => v && v.mode && v.mode !== "inherit").length;
  if (countBadge) {
    countBadge.hidden = activeCount === 0;
    countBadge.textContent = `${activeCount} 项已覆盖`;
  }
  CANONICAL_CATEGORIES.forEach((cat) => {
    const row = document.createElement("div");
    row.className = "waf-group-override-item";
    const id = `grp-ov-${cat.key}`;
    const label = document.createElement("label");
    label.htmlFor = id;
    label.textContent = pickL(cat.zh, cat.en);
    const select = document.createElement("select");
    select.className = "ui-select";
    select.id = id;
    const current = (groupOverrides[cat.key] && groupOverrides[cat.key].mode) || "inherit";
    [
      ["inherit", "继承档位"],
      ["deny", "强制拦截"],
      ["observe", "仅检测"],
      ["off", "关闭"],
    ].forEach(([val, txt]) => {
      const opt = document.createElement("option");
      opt.value = val;
      opt.textContent = txt;
      select.append(opt);
    });
    select.value = current;
    select.addEventListener("change", async () => {
      select.disabled = true;
      syncCustomSelect(select);
      try {
        await panelJSON(`api/managed-rules/groups/${encodeURIComponent(cat.key)}`, {
          method: "PUT",
          body: JSON.stringify({ mode: select.value }),
        });
        showStatus("规则组覆盖已更新。", false);
        await fetchManagedRules();
      } catch (err) {
        showStatus(err.message, true);
      } finally {
        select.disabled = false;
        syncCustomSelect(select);
      }
    });
    row.append(label, select);
    container.append(row);
    enhanceSelect(select, { compact: true, pill: true, toneMap: OVERRIDE_TONE_MAP });
  });
};

const renderManagedCatalog = () => {
  const root = $("#managed-list");
  if (!root) return;
  const fallbackAll = latestState?.managed_rules || managedRulesCache || [];
  const items = managedPageData ? managedPageData.items || [] : fallbackAll;
  const total = managedPageData ? managedPageData.total : fallbackAll.length;
  const page = managedPageData ? managedPageData.page : 1;
  const pageSize = managedPageData ? managedPageData.page_size : Math.max(1, fallbackAll.length);
  const groupOverrides =
    (managedPageData && managedPageData.group_overrides) || latestState?.rule_group_overrides || {};

  renderManagedGroupOverrides(groupOverrides);
  if ($("#managed-count")) {
    $("#managed-count").textContent = String(fallbackAll.length || total || 0);
  }

  root.replaceChildren();
  if (!items.length) {
    const empty = document.createElement("p");
    empty.className = "ui-empty waf-inline-empty";
    empty.textContent = "没有符合条件的内置规则。";
    root.append(empty);
    renderPagination("managed", null);
    return;
  }

  const byCat = new Map();
  items.forEach((rule) => {
    const cat = rule.category || rule.group || "protocol_anomaly";
    if (!byCat.has(cat)) byCat.set(cat, []);
    byCat.get(cat).push(rule);
  });

  const filteredMode = Boolean(
    listState.managed.q ||
      listState.managed.category ||
      listState.managed.profile ||
      listState.managed.target ||
      listState.managed.enabled,
  );

  byCat.forEach((rules, catKey) => {
    const details = document.createElement("details");
    details.className = "managed-group";
    details.dataset.groupKey = catKey;
    if (filteredMode || expandedManagedGroups.has(catKey) || byCat.size <= 2) {
      details.open = true;
    }
    const summary = document.createElement("summary");
    const titleWrap = document.createElement("span");
    titleWrap.className = "managed-group__title";
    const strong = document.createElement("strong");
    strong.textContent = categoryLabel(catKey);
    titleWrap.append(strong);
    const grpOv = groupOverrides[catKey]?.mode;
    if (grpOv && grpOv !== "inherit") {
      const ovTag = document.createElement("span");
      ovTag.className = "ui-badge ui-badge--info ui-badge--plain";
      ovTag.textContent = `${pickL("已覆盖", "Overridden")}: ${actionLabel(grpOv)}`;
      titleWrap.append(ovTag);
    }
    const badge = document.createElement("span");
    badge.className = "ui-badge ui-badge--plain";
    badge.textContent = `${rules.length} 项检测`;
    summary.append(titleWrap, badge);

    const rowsWrap = document.createElement("div");
    rowsWrap.className = "managed-rows";
    rules.forEach((rule) => {
      const row = document.createElement("div");
      row.className = "waf-managed-row";

      const main = document.createElement("div");
      main.className = "waf-managed-row__main";

      const head = document.createElement("div");
      head.className = "waf-managed-row__head";
      const displayName = isEnLocale() ? rule.name_en || rule.name_zh || "" : rule.name_zh || rule.name_en || "";
      if (displayName) {
        const nameEl = document.createElement("strong");
        nameEl.className = "waf-managed-row__name";
        nameEl.textContent = displayName;
        head.append(nameEl);
      }
      const idEl = document.createElement("code");
      idEl.className = "waf-managed-row__id ui-mono";
      idEl.textContent = rule.id;
      head.append(idEl);

      const meta = document.createElement("div");
      meta.className = "waf-managed-row__meta";
      const targets = Array.isArray(rule.targets) && rule.targets.length ? rule.targets : rule.target ? [rule.target] : [];
      const metaParts = [
        `${pickL("分值", "Score")} ${rule.effective_score || rule.score || 5}`,
        translateUI(profileLabel(rule.min_profile || "balanced")),
      ];
      if (targets.length) {
        metaParts.push(targets.map((t) => translateUI(targetLabel(t))).join(" / "));
      }
      meta.textContent = metaParts.join(" · ");

      const desc = document.createElement("p");
      desc.className = "waf-managed-row__desc";
      desc.textContent = isEnLocale() ? rule.desc_en || rule.desc_zh || "" : rule.desc_zh || rule.desc_en || "";

      main.append(head, meta);
      if (desc.textContent) main.append(desc);

      const controls = document.createElement("div");
      controls.className = "waf-managed-row__controls";
      const effEnabled = rule.effective_enabled !== false;
      const effBadge = document.createElement("span");
      effBadge.className = `ui-badge ui-badge--plain ${effEnabled ? "ui-badge--success" : ""}`;
      effBadge.textContent = effEnabled ? "已启用" : "已停用";

      const ovSelect = document.createElement("select");
      ovSelect.className = "ui-select";
      ovSelect.setAttribute("aria-label", rule.id);
      [
        ["inherit", "继承档位"],
        ["deny", "强制拦截"],
        ["observe", "仅检测"],
        ["off", "关闭"],
      ].forEach(([val, txt]) => {
        const opt = document.createElement("option");
        opt.value = val;
        opt.textContent = txt;
        ovSelect.append(opt);
      });
      ovSelect.value = rule.override_mode || "inherit";
      ovSelect.addEventListener("change", async () => {
        ovSelect.disabled = true;
        syncCustomSelect(ovSelect);
        try {
          await panelJSON(`api/managed-rules/${encodeURIComponent(rule.id)}`, {
            method: "PUT",
            body: JSON.stringify({ mode: ovSelect.value }),
          });
          showStatus("内置规则覆盖已更新。", false);
          await fetchManagedRules();
        } catch (err) {
          showStatus(err.message, true);
        } finally {
          ovSelect.disabled = false;
          syncCustomSelect(ovSelect);
        }
      });

      controls.append(effBadge, ovSelect);
      row.append(main, controls);
      rowsWrap.append(row);
      enhanceSelect(ovSelect, { compact: true, pill: true, toneMap: OVERRIDE_TONE_MAP });
    });

    details.append(summary, rowsWrap);
    root.append(details);
  });

  if (managedPageData) {
    renderPagination("managed", { page, page_size: pageSize, total }, (nextPage) => {
      listState.managed.page = nextPage;
      void fetchManagedRules();
    });
  } else {
    renderPagination("managed", null);
  }
};

const fetchCustomRules = async () => {
  const st = listState.custom;
  const params = new URLSearchParams({
    page: String(st.page),
    page_size: String(st.pageSize),
  });
  if (st.q) params.set("q", st.q);
  if (st.action) params.set("action", st.action);
  if (st.enabled) params.set("enabled", st.enabled);
  try {
    customPageData = await panelJSON(`api/rules?${params}`);
    renderCustomRulesList();
  } catch (error) {
    if (error && error.status === 404) {
      customPageData = null;
      renderCustomRulesList();
      return;
    }
    showStatus(error.message, true);
  }
};

const syncBulkBar = (kind) => {
  const set = kind === "custom" ? selectedCustomIDs : selectedExclusionIDs;
  const bar = $("#" + kind + "-bulk-bar");
  const countNode = $("#" + kind + "-selected-count");
  if (bar) bar.hidden = set.size === 0;
  if (countNode) countNode.textContent = `已选 ${set.size} 项`;
};

const updateQuotaMeter = (kind, count, maxCount) => {
  const quotaRoot = $("#" + kind + "-quota");
  const quotaText = $("#" + kind + "-quota-text");
  const quotaFill = $("#" + kind + "-quota-fill");
  const pct = Math.min(100, Math.round((count / Math.max(1, maxCount)) * 100));
  if (quotaText) quotaText.textContent = `${count} / ${maxCount}`;
  if (quotaFill) quotaFill.style.width = `${pct}%`;
  if (quotaRoot) {
    quotaRoot.dataset.level =
      count >= maxCount ? "full" : count >= Math.ceil(maxCount * 0.8) ? "warn" : "normal";
  }
};

const renderCustomRulesList = () => {
  const items = customPageData ? customPageData.items || [] : latestState?.custom_rules || [];
  const used = customPageData?.quota?.used ?? (latestState?.custom_rules?.length || items.length);
  const limit = customPageData?.quota?.limit ?? MAX_CUSTOM_RULES;

  if ($("#custom-count")) $("#custom-count").textContent = String(used);
  updateQuotaMeter("custom", used, limit);
  if ($("#custom-empty")) $("#custom-empty").hidden = items.length > 0;

  const root = $("#custom-list");
  if (!root) return;
  root.replaceChildren();
  const visibleIDs = new Set(items.map((r) => r.id));
  for (const id of [...selectedCustomIDs]) {
    if (!visibleIDs.has(id)) selectedCustomIDs.delete(id);
  }
  if ($("#custom-select-all")) {
    $("#custom-select-all").checked = items.length > 0 && items.every((r) => selectedCustomIDs.has(r.id));
  }
  syncBulkBar("custom");

  items.forEach((rule) => {
    const enabled = rule.enabled !== false;
    const item = document.createElement("li");
    item.className = "ui-record";

    const selectWrap = document.createElement("div");
    selectWrap.className = "waf-record-select";
    const checkbox = document.createElement("input");
    checkbox.type = "checkbox";
    checkbox.className = "waf-checkbox";
    checkbox.checked = selectedCustomIDs.has(rule.id);
    checkbox.setAttribute("aria-label", rule.id);
    checkbox.addEventListener("change", () => {
      if (checkbox.checked) selectedCustomIDs.add(rule.id);
      else selectedCustomIDs.delete(rule.id);
      syncBulkBar("custom");
    });

    const main = document.createElement("div");
    main.className = "ui-record__main";
    const title = document.createElement("p");
    title.className = "ui-record__title";
    title.textContent = rule.name ? `${rule.id} · ${rule.name}` : rule.id;

    const tags = document.createElement("div");
    tags.className = "waf-record-tags";
    const act = rule.action || "deny";
    const actBadge = document.createElement("span");
    actBadge.className = `ui-badge ui-badge--plain ${act === "deny" ? "ui-badge--danger" : act === "allow_skip" ? "ui-badge--success" : "ui-badge--info"}`;
    actBadge.textContent = actionLabel(act);
    const statusBadge = document.createElement("span");
    statusBadge.className = `ui-badge ui-badge--plain ${enabled ? "ui-badge--success" : ""}`;
    statusBadge.textContent = enabled ? "已启用" : "已停用";
    tags.append(actBadge, statusBadge);
    if (rule.score) {
      const sb = document.createElement("span");
      sb.className = "ui-badge ui-badge--plain";
      sb.textContent = `分值 ${rule.score}`;
      tags.append(sb);
    }
    if (rule.priority) {
      const pb = document.createElement("span");
      pb.className = "ui-badge ui-badge--plain";
      pb.textContent = `优先级 ${rule.priority}`;
      tags.append(pb);
    }

    const conds =
      Array.isArray(rule.conditions) && rule.conditions.length
        ? rule.conditions
        : rule.target && rule.needle
          ? [{ field: rule.target, operator: "contains", value: rule.needle }]
          : [];
    const condSummary = document.createElement("div");
    condSummary.className = "ui-record__meta";
    const logicTag = (rule.logic || "all").toUpperCase();
    const condText = conds
      .map(
        (c) =>
          `${c.negate ? "!" : ""}${c.field}${c.header_name ? "[" + c.header_name + "]" : ""} ${c.operator} "${c.value}"`,
      )
      .join(logicTag === "ANY" ? " OR " : " AND ");
    const code = document.createElement("code");
    code.className = "ui-mono";
    code.textContent = condText;
    condSummary.append(code);

    main.append(title, tags, condSummary);
    selectWrap.append(checkbox, main);

    const actions = document.createElement("div");
    actions.className = "ui-record__actions";

    const toggleBtn = document.createElement("button");
    toggleBtn.type = "button";
    toggleBtn.className = "ui-btn ui-btn--ghost ui-btn--sm";
    toggleBtn.textContent = enabled ? "停用" : "启用";
    toggleBtn.addEventListener("click", async () => {
      toggleBtn.disabled = true;
      try {
        await panelJSON("api/rules/bulk", {
          method: "POST",
          body: JSON.stringify({ ids: [rule.id], action: enabled ? "disable" : "enable" }),
        });
        await refreshAfterRuleMutation("custom");
      } catch (err) {
        showStatus(err.message, true);
      } finally {
        toggleBtn.disabled = false;
      }
    });

    const editBtn = document.createElement("button");
    editBtn.type = "button";
    editBtn.className = "ui-btn ui-btn--secondary ui-btn--sm";
    editBtn.textContent = "编辑";
    editBtn.addEventListener("click", () => openRuleDialog("custom", null, rule));

    const delBtn = document.createElement("button");
    delBtn.type = "button";
    delBtn.className = "ui-btn ui-btn--danger-soft ui-btn--sm";
    delBtn.textContent = "删除";
    delBtn.title = "删除规则及其关联排除";
    delBtn.addEventListener("click", () => deleteRecord("custom", rule, delBtn));

    actions.append(toggleBtn, editBtn, delBtn);
    item.append(selectWrap, actions);
    root.append(item);
  });

  if (customPageData) {
    renderPagination(
      "custom",
      { page: customPageData.page, page_size: customPageData.page_size, total: customPageData.total },
      (nextPage) => {
        listState.custom.page = nextPage;
        void fetchCustomRules();
      },
    );
  } else {
    renderPagination("custom", null);
  }
};

const fetchExclusions = async () => {
  const st = listState.exclusion;
  const params = new URLSearchParams({
    page: String(st.page),
    page_size: String(st.pageSize),
  });
  if (st.q) params.set("q", st.q);
  if (st.rule_group) params.set("rule_group", st.rule_group);
  try {
    exclusionPageData = await panelJSON(`api/exclusions?${params}`);
    renderExclusionsList();
  } catch (error) {
    if (error && error.status === 404) {
      exclusionPageData = null;
      renderExclusionsList();
      return;
    }
    showStatus(error.message, true);
  }
};

const renderExclusionsList = () => {
  const items = exclusionPageData ? exclusionPageData.items || [] : latestState?.exclusions || [];
  const used = exclusionPageData?.quota?.used ?? (latestState?.exclusions?.length || items.length);
  const limit = exclusionPageData?.quota?.limit ?? MAX_EXCLUSIONS;

  if ($("#exclusion-count")) $("#exclusion-count").textContent = String(used);
  updateQuotaMeter("exclusion", used, limit);
  if ($("#exclusion-empty")) $("#exclusion-empty").hidden = items.length > 0;

  const root = $("#exclusion-list");
  if (!root) return;
  root.replaceChildren();
  const visibleIDs = new Set(items.map((e) => e.id).filter(Boolean));
  for (const id of [...selectedExclusionIDs]) {
    if (!visibleIDs.has(id)) selectedExclusionIDs.delete(id);
  }
  if ($("#exclusion-select-all")) {
    const selectable = items.filter((e) => e.id);
    $("#exclusion-select-all").checked =
      selectable.length > 0 && selectable.every((e) => selectedExclusionIDs.has(e.id));
  }
  syncBulkBar("exclusion");

  items.forEach((excl) => {
    const enabled = excl.enabled !== false;
    const item = document.createElement("li");
    item.className = "ui-record";

    const selectWrap = document.createElement("div");
    selectWrap.className = "waf-record-select";
    if (excl.id) {
      const checkbox = document.createElement("input");
      checkbox.type = "checkbox";
      checkbox.className = "waf-checkbox";
      checkbox.checked = selectedExclusionIDs.has(excl.id);
      checkbox.setAttribute("aria-label", excl.id);
      checkbox.addEventListener("change", () => {
        if (checkbox.checked) selectedExclusionIDs.add(excl.id);
        else selectedExclusionIDs.delete(excl.id);
        syncBulkBar("exclusion");
      });
      selectWrap.append(checkbox);
    }

    const main = document.createElement("div");
    main.className = "ui-record__main";
    const title = document.createElement("p");
    title.className = "ui-record__title";
    const labelParts = [];
    if (excl.id) labelParts.push(excl.id);
    if (excl.rule_id === "*") labelParts.push(pickL("全部规则 (*)", "All Rules (*)"));
    else if (excl.rule_id) labelParts.push(excl.rule_id);
    if (excl.rule_group === "*") labelParts.push(pickL("全部规则组 (*)", "All Rule Groups (*)"));
    else if (excl.rule_group) labelParts.push(categoryLabel(excl.rule_group));
    title.textContent = labelParts.join(" · ") || excl.path_prefix || excl.path || "exclusion";

    const tags = document.createElement("div");
    tags.className = "waf-record-tags";
    const statusBadge = document.createElement("span");
    statusBadge.className = `ui-badge ui-badge--plain ${enabled ? "ui-badge--success" : ""}`;
    statusBadge.textContent = enabled ? "已启用" : "已停用";
    tags.append(statusBadge);
    if (excl.method) {
      const mb = document.createElement("span");
      mb.className = "ui-badge ui-badge--info ui-badge--plain";
      mb.textContent = excl.method;
      tags.append(mb);
    }
    if (excl.entry_id) {
      const eb = document.createElement("span");
      eb.className = "ui-badge ui-badge--plain";
      eb.textContent = `entry:${excl.entry_id}`;
      tags.append(eb);
    }
    if (excl.host) {
      const hb = document.createElement("span");
      hb.className = "ui-badge ui-badge--plain";
      hb.textContent = excl.host;
      tags.append(hb);
    }

    const meta = document.createElement("div");
    meta.className = "ui-record__meta";
    const pathVal = excl.path || excl.path_prefix || "";
    if (pathVal) {
      const code = document.createElement("code");
      code.className = "ui-mono";
      code.textContent = excl.path ? `= ${excl.path}` : `${excl.path_prefix}*`;
      meta.append(code);
    }

    main.append(title, tags, meta);
    selectWrap.append(main);

    const actions = document.createElement("div");
    actions.className = "ui-record__actions";

    if (excl.id) {
      const editBtn = document.createElement("button");
      editBtn.type = "button";
      editBtn.className = "ui-btn ui-btn--secondary ui-btn--sm";
      editBtn.textContent = "编辑";
      editBtn.addEventListener("click", () => openRuleDialog("exclusion", null, excl));
      actions.append(editBtn);
    }

    const delBtn = document.createElement("button");
    delBtn.type = "button";
    delBtn.className = "ui-btn ui-btn--danger-soft ui-btn--sm";
    delBtn.textContent = "删除";
    delBtn.title = "删除后恢复对此路径的检查";
    delBtn.addEventListener("click", () => deleteRecord("exclusion", excl, delBtn));
    actions.append(delBtn);

    item.append(selectWrap, actions);
    root.append(item);
  });

  if (exclusionPageData) {
    renderPagination(
      "exclusion",
      {
        page: exclusionPageData.page,
        page_size: exclusionPageData.page_size,
        total: exclusionPageData.total,
      },
      (nextPage) => {
        listState.exclusion.page = nextPage;
        void fetchExclusions();
      },
    );
  } else {
    renderPagination("exclusion", null);
  }
};

const refreshAfterRuleMutation = async (kind) => {
  await refreshWorkspace("rules");
  if (kind === "custom") await fetchCustomRules();
  else if (kind === "exclusion") await fetchExclusions();
};

const renderRules = () => {
  syncExclusionRuleOptions();
  renderManagedCatalog();
  renderCustomRulesList();
  renderExclusionsList();
};

// ============================================================================
// Custom Rule Multi-Condition Builder & Dialog
// ============================================================================

const createConditionRow = (cond = {}) => {
  const row = document.createElement("div");
  row.className = "waf-condition-row waf-condition-card";

  const cardHead = document.createElement("div");
  cardHead.className = "waf-condition-card__head";
  const badgeWrap = document.createElement("div");
  badgeWrap.className = "waf-condition-card__badges";
  const idxBadge = document.createElement("span");
  idxBadge.className = "waf-condition-card__index";
  idxBadge.dataset.condIndex = "true";
  idxBadge.textContent = "条件 #1";
  const logicBadge = document.createElement("span");
  logicBadge.className = "waf-condition-card__logic";
  logicBadge.dataset.condLogic = "true";
  logicBadge.textContent = ($("#custom-logic")?.value || "all") === "any" ? "OR" : "AND";
  badgeWrap.append(idxBadge, logicBadge);

  const removeBtn = document.createElement("button");
  removeBtn.type = "button";
  removeBtn.className = "ui-btn ui-btn--danger-soft ui-btn--sm";
  removeBtn.dataset.condRemove = "true";
  removeBtn.textContent = "移除";
  removeBtn.addEventListener("click", () => {
    const list = $("#custom-conditions-list");
    if (list && list.children.length > 1) {
      row.remove();
      syncConditionRemoveButtons();
    }
  });
  cardHead.append(badgeWrap, removeBtn);

  const fieldsGrid = document.createElement("div");
  fieldsGrid.className = "waf-condition-card__grid";

  const fieldWrap = document.createElement("div");
  fieldWrap.className = "ui-field";
  const fieldLabel = document.createElement("label");
  fieldLabel.className = "ui-label";
  fieldLabel.textContent = "检查目标";
  const fieldSelect = document.createElement("select");
  fieldSelect.className = "ui-select";
  fieldSelect.dataset.condField = "true";
  [
    ["path", "请求路径"],
    ["query", "查询参数"],
    ["headers", "请求头"],
    ["header", "指定请求头"],
    ["body", "请求体"],
    ["method", "HTTP 方法"],
    ["host", "主机名"],
    ["uri", "完整 URI"],
    ["ip", "客户端 IP"],
    ["cookie", "Cookie"],
    ["user_agent", "User-Agent"],
  ].forEach(([val, txt]) => {
    const opt = document.createElement("option");
    opt.value = val;
    opt.textContent = txt;
    fieldSelect.append(opt);
  });
  const initField = cond.field || "path";
  if (!Array.from(fieldSelect.options).some((o) => o.value === initField)) {
    const extraOpt = document.createElement("option");
    extraOpt.value = initField;
    extraOpt.textContent = initField;
    fieldSelect.append(extraOpt);
  }
  fieldSelect.value = initField;
  fieldWrap.append(fieldLabel, fieldSelect);

  const headerWrap = document.createElement("div");
  headerWrap.className = "ui-field";
  headerWrap.hidden = fieldSelect.value !== "header";
  const headerLabel = document.createElement("label");
  headerLabel.className = "ui-label";
  headerLabel.textContent = "请求头名";
  const headerInput = document.createElement("input");
  headerInput.className = "ui-input";
  headerInput.dataset.condHeader = "true";
  headerInput.maxLength = 64;
  headerInput.placeholder = "User-Agent";
  headerInput.value = cond.header_name || "";
  headerWrap.append(headerLabel, headerInput);

  const opWrap = document.createElement("div");
  opWrap.className = "ui-field";
  const opLabel = document.createElement("label");
  opLabel.className = "ui-label";
  opLabel.textContent = "算子";
  const opSelect = document.createElement("select");
  opSelect.className = "ui-select";
  opSelect.dataset.condOp = "true";
  [
    ["contains", "包含"],
    ["equals", "精确等于"],
    ["prefix", "前缀"],
    ["suffix", "后缀"],
    ["glob", "通配符"],
    ["regex", "安全正则"],
    ["cidr", "CIDR 网段"],
    ["gt", "大于"],
    ["lt", "小于"],
  ].forEach(([val, txt]) => {
    const opt = document.createElement("option");
    opt.value = val;
    opt.textContent = txt;
    opSelect.append(opt);
  });
  const initOp = cond.operator === "exact" ? "equals" : cond.operator || "contains";
  if (!Array.from(opSelect.options).some((o) => o.value === initOp)) {
    const extraOp = document.createElement("option");
    extraOp.value = initOp;
    extraOp.textContent = initOp;
    opSelect.append(extraOp);
  }
  opSelect.value = initOp;
  opWrap.append(opLabel, opSelect);

  const valWrap = document.createElement("div");
  valWrap.className = "ui-field waf-condition-card__val";
  const valLabel = document.createElement("label");
  valLabel.className = "ui-label";
  valLabel.textContent = "匹配值";
  const valInput = document.createElement("input");
  valInput.className = "ui-input ui-mono";
  valInput.dataset.condValue = "true";
  valInput.maxLength = 512;
  valInput.placeholder = "/private/admin";
  valInput.value = cond.value || "";
  valWrap.append(valLabel, valInput);

  fieldsGrid.append(fieldWrap, headerWrap, opWrap, valWrap);

  const flagsRow = document.createElement("div");
  flagsRow.className = "waf-condition-card__flags";

  const negWrap = document.createElement("label");
  negWrap.className = "waf-chip-check";
  const negInput = document.createElement("input");
  negInput.type = "checkbox";
  negInput.dataset.condNegate = "true";
  negInput.checked = Boolean(cond.negate);
  const negText = document.createElement("span");
  negText.textContent = "取反";
  negWrap.append(negInput, negText);

  const rawWrap = document.createElement("label");
  rawWrap.className = "waf-chip-check";
  const rawInput = document.createElement("input");
  rawInput.type = "checkbox";
  rawInput.dataset.condRaw = "true";
  rawInput.checked = Boolean(cond.raw);
  const rawText = document.createElement("span");
  rawText.textContent = "原始视图";
  rawWrap.append(rawInput, rawText);

  flagsRow.append(negWrap, rawWrap);

  fieldSelect.addEventListener("change", () => {
    headerWrap.hidden = fieldSelect.value !== "header";
  });

  row.append(cardHead, fieldsGrid, flagsRow);
  enhanceSelect(fieldSelect, { compact: true });
  enhanceSelect(opSelect, { compact: true });
  return row;
};

const syncConditionRemoveButtons = () => {
  const list = $("#custom-conditions-list");
  if (!list) return;
  const rows = Array.from(list.children);
  const logicTxt = ($("#custom-logic")?.value || "all") === "any" ? "OR" : "AND";
  rows.forEach((row, index) => {
    const btn = row.querySelector("[data-cond-remove]");
    if (btn) btn.disabled = rows.length <= 1;
    const idxEl = row.querySelector("[data-cond-index]");
    if (idxEl) idxEl.textContent = `条件 #${index + 1}`;
    const logicEl = row.querySelector("[data-cond-logic]");
    if (logicEl) {
      logicEl.textContent = logicTxt;
      logicEl.hidden = index === 0;
    }
  });
  const addBtn = $("#add-condition-btn");
  if (addBtn) addBtn.disabled = rows.length >= 8;
};
$("#custom-logic")?.addEventListener("change", syncConditionRemoveButtons);

const readConditionsFromBuilder = () => {
  const list = $("#custom-conditions-list");
  if (!list) return [];
  return Array.from(list.querySelectorAll(".waf-condition-row")).map((row) => {
    const field = row.querySelector("[data-cond-field]")?.value || "path";
    const headerName = (row.querySelector("[data-cond-header]")?.value || "").trim();
    const operator = row.querySelector("[data-cond-op]")?.value || "contains";
    const value = row.querySelector("[data-cond-value]")?.value || "";
    const negate = Boolean(row.querySelector("[data-cond-negate]")?.checked);
    const raw = Boolean(row.querySelector("[data-cond-raw]")?.checked);
    const out = { field, operator, value };
    if (field === "header" && headerName) out.header_name = headerName;
    if (negate) out.negate = true;
    if (raw) out.raw = true;
    return out;
  });
};

const readSelectedSkipGroups = () =>
  Array.from(document.querySelectorAll("#custom-skip-groups input:checked")).map((el) => el.value);

const renderCustomSkipGroups = (selected = []) => {
  const root = $("#custom-skip-groups");
  if (!root) return;
  root.replaceChildren();
  const selSet = new Set(Array.isArray(selected) ? selected : []);
  const keys = new Set(CANONICAL_CATEGORIES.map((c) => c.key));
  const items = CANONICAL_CATEGORIES.slice();
  selSet.forEach((k) => {
    if (k && !keys.has(k)) items.push({ key: k, zh: k, en: k });
  });
  items.forEach((cat) => {
    const lbl = document.createElement("label");
    lbl.className = "waf-chip-check";
    const cb = document.createElement("input");
    cb.type = "checkbox";
    cb.value = cat.key;
    cb.checked = selSet.has(cat.key);
    const sp = document.createElement("span");
    sp.textContent = pickL(cat.zh, cat.en);
    lbl.append(cb, sp);
    root.append(lbl);
  });
};

const syncCustomActionVisibility = () => {
  const action = $("#custom-action")?.value || "deny";
  const hideSkip = action !== "allow_skip";
  if ($("#custom-skip-field")) $("#custom-skip-field").hidden = hideSkip;
  if ($("#custom-skip-groups-field")) $("#custom-skip-groups-field").hidden = hideSkip;
};
$("#custom-action")?.addEventListener("change", syncCustomActionVisibility);

$("#add-condition-btn")?.addEventListener("click", () => {
  const list = $("#custom-conditions-list");
  if (!list || list.children.length >= 8) return;
  list.append(createConditionRow({ field: "path", operator: "contains", value: "" }));
  syncConditionRemoveButtons();
});

const closeRuleDialog = () => {
  closeKitDialog(ruleDialog);
  editingCustomRuleID = "";
  editingExclusionID = "";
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
  const customRules = Array.isArray(latestState?.custom_rules) ? latestState.custom_rules : [];
  const seen = new Set(["", "*"]);
  select.replaceChildren();

  const anyOpt = document.createElement("option");
  anyOpt.value = "";
  anyOpt.textContent = "不限规则 ID";
  const allOpt = document.createElement("option");
  allOpt.value = "*";
  allOpt.textContent = "全部规则 (*)";
  select.append(anyOpt, allOpt);

  if (customRules.length > 0) {
    const groupEl = document.createElement("optgroup");
    groupEl.label = pickL("自定义规则", "Custom Rules");
    customRules.forEach((rule) => {
      const id = String((rule && rule.id) || "").trim();
      if (!id || seen.has(id)) return;
      seen.add(id);
      const opt = document.createElement("option");
      opt.value = id;
      opt.textContent = rule.name ? `${id} · ${rule.name}` : id;
      groupEl.append(opt);
    });
    if (groupEl.children.length > 0) select.append(groupEl);
  }

  const byCat = new Map();
  managed.forEach((rule) => {
    const cat = rule.category || rule.group || "protocol_anomaly";
    if (!byCat.has(cat)) byCat.set(cat, []);
    byCat.get(cat).push(rule);
  });
  byCat.forEach((rules, cat) => {
    const groupEl = document.createElement("optgroup");
    groupEl.label = categoryLabel(cat);
    rules.forEach((rule) => {
      const id = String((rule && rule.id) || "").trim();
      if (!id || seen.has(id)) return;
      seen.add(id);
      const opt = document.createElement("option");
      opt.value = id;
      const name = isEnLocale() ? rule.name_en || rule.name_zh : rule.name_zh || rule.name_en;
      opt.textContent = name ? `${id} · ${name}` : id;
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
  select.value = seen.has(previous) ? previous : "";
  syncCustomSelect(select);
};

const openRuleDialog = (kind, prefill = null, editItem = null) => {
  if (!ruleDialog) return;
  const custom = kind === "custom";
  editingCustomRuleID = custom && editItem ? editItem.id : "";
  editingExclusionID = !custom && editItem ? editItem.id || "" : "";
  if (customForm) customForm.hidden = !custom;
  if (exclusionForm) exclusionForm.hidden = custom;

  $("#rule-dialog-title").textContent = custom
    ? editingCustomRuleID
      ? "编辑自定义规则"
      : "添加自定义规则"
    : editingExclusionID
      ? "编辑排除规则"
      : "添加排除规则";
  $("#rule-dialog-desc").textContent = custom
    ? "支持多条件组合、线性时间安全正则、CIDR 与独立动作配置。"
    : "支持按单条规则、规则分类组、路径前缀/精确路径、HTTP 方法、入口或域名组合排除误报，作用于实例所有节点。";

  const alert = $("#rule-dialog-error");
  if (alert) {
    alert.hidden = true;
    alert.textContent = "";
  }
  customForm?.reset();
  exclusionForm?.reset();
  clearFormFieldErrors(customForm);
  clearFormFieldErrors(exclusionForm);

  if (custom && customForm) {
    const idInput = $("#custom-id");
    if (idInput) {
      idInput.readOnly = Boolean(editingCustomRuleID);
      idInput.value = editItem?.id || "";
    }
    if ($("#custom-name")) $("#custom-name").value = editItem?.name || "";
    if ($("#custom-description")) $("#custom-description").value = editItem?.description || "";
    if ($("#custom-action")) $("#custom-action").value = editItem?.action || "deny";
    if ($("#custom-logic")) $("#custom-logic").value = editItem?.logic || "all";
    if ($("#custom-priority")) $("#custom-priority").value = String(editItem?.priority || 0);
    if ($("#custom-score")) $("#custom-score").value = String(editItem?.score || 0);
    if ($("#custom-skip-rule-id")) $("#custom-skip-rule-id").value = editItem?.skip_rule_id || "";
    renderCustomSkipGroups(editItem?.skip_groups || []);
    if ($("#custom-enabled")) $("#custom-enabled").checked = editItem ? editItem.enabled !== false : true;
    syncCustomActionVisibility();

    const condRoot = $("#custom-conditions-list");
    if (condRoot) {
      condRoot.replaceChildren();
      const conds =
        editItem && Array.isArray(editItem.conditions) && editItem.conditions.length
          ? editItem.conditions
          : editItem && editItem.target && editItem.needle
            ? [{ field: editItem.target, operator: "contains", value: editItem.needle }]
            : [{ field: "path", operator: "contains", value: "" }];
      conds.forEach((c) => condRoot.append(createConditionRow(c)));
      syncConditionRemoveButtons();
    }
  } else if (!custom && exclusionForm) {
    const src = editItem || prefill || {};
    syncExclusionRuleOptions(src.rule_id || "");
    const idInput = $("#exclusion-id");
    if (idInput) {
      idInput.readOnly = Boolean(editingExclusionID);
      idInput.value = src.id || "";
    }
    if ($("#exclusion-rule-id")) $("#exclusion-rule-id").value = src.rule_id || "";
    if ($("#exclusion-rule-group")) $("#exclusion-rule-group").value = src.rule_group || "";
    if ($("#exclusion-path-mode")) $("#exclusion-path-mode").value = src.path ? "path" : "path_prefix";
    if ($("#exclusion-path")) $("#exclusion-path").value = src.path || src.path_prefix || "";
    if ($("#exclusion-method")) $("#exclusion-method").value = src.method || "";
    if ($("#exclusion-entry-id")) $("#exclusion-entry-id").value = src.entry_id || "";
    if ($("#exclusion-host")) $("#exclusion-host").value = src.host || "";
    if ($("#exclusion-enabled")) $("#exclusion-enabled").checked = src.enabled !== false;
  }

  markFormClean(customForm);
  markFormClean(exclusionForm);
  syncAllCustomSelects(ruleDialog);
  openKitDialog(ruleDialog);
};

$("#add-rule")?.addEventListener("click", () =>
  openRuleDialog(activeRuleTab === "exclusion" ? "exclusion" : "custom"),
);

const openQuickExclusionFromEvent = (mode) => {
  const event = detailEvent;
  if (!event) return;
  if (eventDialog) {
    eventDialog._uiTrigger = null;
    if (eventDialog.open) eventDialog.close();
  }
  switchTab("rules");
  switchRuleTab("exclusion");
  const addRule = $("#add-rule");
  if (addRule && typeof addRule.focus === "function") addRule.focus();

  const pathPrefix = exclusionPathPrefill(event.path);
  let prefill = { path_prefix: pathPrefix };
  if (mode === "rule") {
    prefill = { rule_id: event.rule_id || "", path_prefix: pathPrefix };
  } else if (mode === "group") {
    prefill = { rule_group: event.category || "", path_prefix: pathPrefix };
  } else if (mode === "path") {
    prefill = { rule_id: "*", path_prefix: pathPrefix, host: event.site || "" };
  }
  openRuleDialog("exclusion", prefill);
  if (ruleDialog && addRule) ruleDialog._uiTrigger = addRule;
};

$("#event-create-exclusion")?.addEventListener("click", () => openQuickExclusionFromEvent("rule"));
$("#event-exclude-group")?.addEventListener("click", () => openQuickExclusionFromEvent("group"));
$("#event-exclude-path")?.addEventListener("click", () => openQuickExclusionFromEvent("path"));

// ============================================================================
// Confirm Dialog & Dirty Form Protection
// ============================================================================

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
    const iconEl = $("#confirm-icon");
    if (iconEl) iconEl.dataset.tone = danger ? "danger" : "info";
    pendingConfirm = { resolve, done: false };
    openKitDialog(confirmDialog);
  });

$("#confirm-accept")?.addEventListener("click", () => settleConfirm(true));
document.querySelectorAll("[data-confirm-cancel]").forEach((button) =>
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

const formSnapshot = (form) => {
  if (!form) return "";
  const entries = Array.from(new FormData(form).entries());
  if (form === customForm) {
    entries.push(["__conds", JSON.stringify(readConditionsFromBuilder())]);
    entries.push(["__skip_groups", JSON.stringify(readSelectedSkipGroups())]);
  }
  return JSON.stringify(entries);
};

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
  form?.querySelectorAll("[aria-describedby]").forEach((input) => {
    if (!input.dataset.hintId) input.dataset.hintId = input.getAttribute("aria-describedby");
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
  if (input.dataset.hintId) input.setAttribute("aria-describedby", input.dataset.hintId);
  else input.removeAttribute("aria-describedby");
};

const clearFormFieldErrors = (form) => {
  form?.querySelectorAll("[aria-invalid='true']").forEach((input) => clearFormField(input));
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
    if (!error.id) error.id = "field-error-" + Math.random().toString(36).slice(2, 10);
    error.textContent = message;
    input.setAttribute("aria-describedby", error.id);
  }
  if (input.focus) input.focus();
  return true;
};

const bindFieldErrorClearing = (form) => {
  const clear = (event) => {
    const input = event.target;
    if (input && input.getAttribute && input.getAttribute("aria-invalid") === "true") {
      clearFormField(input);
    }
  };
  form?.addEventListener("input", clear);
  form?.addEventListener("change", clear);
};

const ruleIDPattern = /^[a-z][a-z0-9-]{0,47}$/;

const serverFieldError = (form, error) => {
  if (!form || !error || error.status !== 400) return null;
  const message = String(error.message || "");
  if (/上限|limit|exceeded/i.test(message)) return null;
  if (form === customForm) {
    if (/已存在|duplicate|exists/i.test(message)) {
      return { input: form.elements.id, message: "该规则 ID 已存在，请换一个唯一标识。" };
    }
    if (!ruleIDPattern.test(String(form.elements.id.value || "").trim())) {
      return {
        input: form.elements.id,
        message: "规则 ID 需以小写字母开头，只能包含小写字母、数字和连字符，最长 48 个字符。",
      };
    }
  }
  if (form === exclusionForm) {
    const pathVal = String($("#exclusion-path")?.value || "").trim();
    if (pathVal && !pathVal.startsWith("/")) {
      return {
        input: $("#exclusion-path"),
        message: "路径前缀需以 / 开头，例如 /api/health。",
      };
    }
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
  const name = rule.id || rule.rule_id || rule.path_prefix || rule.path || "";
  const confirmed = await askConfirm({
    title: kind === "custom" ? "删除自定义规则" : "删除排除规则",
    desc:
      kind === "custom"
        ? `将删除规则 ${name} 及其关联的排除项，删除后无法恢复，相关请求会重新接受该规则的检查。`
        : `将删除排除 ${name}，删除后对应请求将恢复检查。`,
    label: "确认删除",
  });
  if (!confirmed) return;
  button.disabled = true;
  try {
    if (kind === "custom") {
      await panelJSON(`api/rules/${encodeURIComponent(rule.id)}`, { method: "DELETE" });
    } else if (rule.id) {
      await panelJSON(`api/exclusions/${encodeURIComponent(rule.id)}`, { method: "DELETE" });
    } else {
      await panelJSON("api/exclusions", {
        method: "DELETE",
        body: JSON.stringify({ ...rule, agent_id: selectedAgentID }),
      });
    }
    await refreshAfterRuleMutation(kind);
    showStatus(kind === "custom" ? "已删除规则及其关联排除。" : "已删除排除，恢复路径检查。", false);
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
    if (!details || details.tagName !== "DETAILS" || !details.dataset?.groupKey) return;
    if (details.open) expandedManagedGroups.add(details.dataset.groupKey);
    else expandedManagedGroups.delete(details.dataset.groupKey);
  },
  true,
);

// Bulk select & bulk actions for custom rules & exclusions
$("#custom-select-all")?.addEventListener("change", (e) => {
  const items = customPageData ? customPageData.items || [] : latestState?.custom_rules || [];
  if (e.target.checked) items.forEach((r) => selectedCustomIDs.add(r.id));
  else selectedCustomIDs.clear();
  renderCustomRulesList();
});

$("#exclusion-select-all")?.addEventListener("change", (e) => {
  const items = exclusionPageData ? exclusionPageData.items || [] : latestState?.exclusions || [];
  if (e.target.checked) items.forEach((r) => r.id && selectedExclusionIDs.add(r.id));
  else selectedExclusionIDs.clear();
  renderExclusionsList();
});

document.querySelectorAll("[data-bulk-custom]").forEach((btn) => {
  btn.addEventListener("click", async () => {
    const ids = Array.from(selectedCustomIDs);
    if (!ids.length) return;
    const action = btn.dataset.bulkCustom;
    if (action === "delete") {
      const ok = await askConfirm({
        title: "批量删除",
        desc: `确认批量删除选中的 ${ids.length} 条记录？此操作无法恢复。`,
        label: "确认删除",
      });
      if (!ok) return;
    }
    try {
      await panelJSON("api/rules/bulk", {
        method: "POST",
        body: JSON.stringify({ ids, action }),
      });
      selectedCustomIDs.clear();
      await refreshAfterRuleMutation("custom");
      showStatus("批量操作已完成。", false);
    } catch (err) {
      showStatus(err.message, true);
    }
  });
});

document.querySelectorAll("[data-bulk-exclusion]").forEach((btn) => {
  btn.addEventListener("click", async () => {
    const ids = Array.from(selectedExclusionIDs);
    if (!ids.length) return;
    const action = btn.dataset.bulkExclusion;
    if (action === "delete") {
      const ok = await askConfirm({
        title: "批量删除",
        desc: `确认批量删除选中的 ${ids.length} 条记录？此操作无法恢复。`,
        label: "确认删除",
      });
      if (!ok) return;
    }
    try {
      await panelJSON("api/exclusions/bulk", {
        method: "POST",
        body: JSON.stringify({ ids, action }),
      });
      selectedExclusionIDs.clear();
      await refreshAfterRuleMutation("exclusion");
      showStatus("批量操作已完成。", false);
    } catch (err) {
      showStatus(err.message, true);
    }
  });
});

// ============================================================================
// JSON Bulk Import & Export
// ============================================================================

const downloadJSON = (filename, data) => {
  const blob = new Blob([JSON.stringify(data, null, 2)], { type: "application/json" });
  const url = URL.createObjectURL(blob);
  const a = document.createElement("a");
  a.href = url;
  a.download = filename;
  document.body.appendChild(a);
  a.click();
  a.remove();
  setTimeout(() => URL.revokeObjectURL(url), 1000);
};

$("#custom-export-btn")?.addEventListener("click", async () => {
  try {
    const data = await panelJSON("api/rules/export");
    downloadJSON("waf-custom-rules.json", data);
    showStatus("导出完成。", false);
  } catch (err) {
    showStatus(err.message, true);
  }
});

$("#exclusion-export-btn")?.addEventListener("click", async () => {
  try {
    const data = await panelJSON("api/exclusions/export");
    downloadJSON("waf-exclusions.json", data);
    showStatus("导出完成。", false);
  } catch (err) {
    showStatus(err.message, true);
  }
});

const openImportDialog = (kind) => {
  importKind = kind;
  if ($("#import-dialog-title")) {
    $("#import-dialog-title").textContent =
      kind === "rules" ? "批量导入自定义规则" : "批量导入排除规则";
  }
  if ($("#import-json-input")) {
    $("#import-json-input").value = "";
    $("#import-json-input").placeholder =
      kind === "rules" ? '{"rules": [...]}' : '{"exclusions": [...]}';
  }
  if ($("#import-file")) $("#import-file").value = "";
  if ($("#import-file-name")) $("#import-file-name").textContent = "未选择文件";
  if ($("#import-dialog-error")) {
    $("#import-dialog-error").hidden = true;
    $("#import-dialog-error").textContent = "";
  }
  if ($("#import-preview-box")) {
    $("#import-preview-box").hidden = true;
    $("#import-preview-box").innerHTML = "";
  }
  syncAllCustomSelects(importDialog);
  openKitDialog(importDialog);
};

$("#custom-import-btn")?.addEventListener("click", () => openImportDialog("rules"));
$("#exclusion-import-btn")?.addEventListener("click", () => openImportDialog("exclusions"));
document.querySelectorAll("[data-close-import]").forEach((btn) =>
  btn.addEventListener("click", () => closeKitDialog(importDialog)),
);

$("#import-file")?.addEventListener("change", async (e) => {
  const file = e.target.files && e.target.files[0];
  if ($("#import-file-name")) {
    $("#import-file-name").textContent = file ? file.name : "未选择文件";
  }
  if (!file) return;
  try {
    const text = await file.text();
    if ($("#import-json-input")) $("#import-json-input").value = text;
  } catch (_err) {
    // Ignore read error
  }
});

const parseImportItems = (rawText) => {
  let parsed;
  try {
    parsed = JSON.parse(String(rawText || "").trim());
  } catch (_err) {
    throw new Error("JSON 格式无效，请检查语法。");
  }
  if (Array.isArray(parsed)) return parsed;
  if (parsed && typeof parsed === "object") {
    if (Array.isArray(parsed.rules)) return parsed.rules;
    if (Array.isArray(parsed.exclusions)) return parsed.exclusions;
    if (Array.isArray(parsed.items)) return parsed.items;
  }
  throw new Error("请先填写有效的 JSON 数组或导出对象。");
};

const runImport = async (dryRun) => {
  const alert = $("#import-dialog-error");
  const preview = $("#import-preview-box");
  if (alert) {
    alert.hidden = true;
    alert.textContent = "";
  }
  if (preview) {
    preview.hidden = true;
    preview.innerHTML = "";
  }
  let items;
  try {
    items = parseImportItems($("#import-json-input")?.value || "");
  } catch (err) {
    if (alert) {
      alert.textContent = err.message;
      alert.hidden = false;
    }
    return;
  }
  const mode = $("#import-mode")?.value || "merge";
  const endpoint = importKind === "rules" ? "api/rules/import" : "api/exclusions/import";
  const body =
    importKind === "rules"
      ? { mode, dry_run: dryRun, rules: items }
      : { mode, dry_run: dryRun, exclusions: items };

  try {
    const res = await panelJSON(endpoint, {
      method: "POST",
      body: JSON.stringify(body),
    });
    if (dryRun) {
      if (preview) {
        preview.hidden = false;
        preview.textContent = `预校验通过：新增 ${res.added || 0} · 更新 ${res.updated || 0} · 跳过 ${res.skipped || 0} · 导入后总计 ${res.total_after || 0}`;
      }
      return;
    }
    closeKitDialog(importDialog);
    await refreshAfterRuleMutation(importKind === "rules" ? "custom" : "exclusion");
    showStatus(
      `导入成功：新增 ${res.added || 0} · 更新 ${res.updated || 0} · 跳过 ${res.skipped || 0} · 总计 ${res.total_after || 0}`,
      false,
    );
  } catch (err) {
    if (alert) {
      alert.textContent = err.message;
      alert.hidden = false;
    }
    const itemErrors = err.payload && Array.isArray(err.payload.errors) ? err.payload.errors : [];
    if (itemErrors.length && preview) {
      preview.hidden = false;
      preview.innerHTML = `<ul class="waf-import-preview__errors">${itemErrors
        .slice(0, 20)
        .map(
          (item) =>
            `<li>#${item.index}${item.id ? ` (${escapeText(item.id)})` : ""}: ${escapeText(item.error)}</li>`,
        )
        .join("")}</ul>`;
    }
  }
};

$("#import-dry-run-btn")?.addEventListener("click", () => void runImport(true));
$("#import-form")?.addEventListener("submit", (e) => {
  e.preventDefault();
  void runImport(false);
});

// ============================================================================
// Entry Advanced Overlay Drawer
// ============================================================================

const wrapMiniField = (labelText, control) => {
  const wrap = document.createElement("div");
  wrap.className = "ui-field";
  const lbl = document.createElement("label");
  lbl.className = "ui-label";
  lbl.textContent = labelText;
  wrap.append(lbl, control);
  return wrap;
};

const createOverlayRuleOverrideRow = (ruleID = "", mode = "off", score = 0) => {
  const row = document.createElement("div");
  row.className = "waf-condition-row waf-overlay-row";
  const idInput = document.createElement("input");
  idInput.className = "ui-input ui-mono";
  idInput.dataset.ovRuleId = "true";
  idInput.placeholder = "managed-xss-script";
  idInput.value = ruleID;
  const modeSel = document.createElement("select");
  modeSel.className = "ui-select";
  modeSel.dataset.ovRuleMode = "true";
  [
    ["off", "关闭"],
    ["observe", "仅检测"],
    ["deny", "强制拦截"],
  ].forEach(([v, t]) => {
    const o = document.createElement("option");
    o.value = v;
    o.textContent = t;
    modeSel.append(o);
  });
  modeSel.value = mode || "off";
  const scoreInput = document.createElement("input");
  scoreInput.className = "ui-input";
  scoreInput.type = "number";
  scoreInput.min = "0";
  scoreInput.max = "10";
  scoreInput.dataset.ovRuleScore = "true";
  scoreInput.placeholder = "0";
  scoreInput.value = String(score || 0);
  const rm = document.createElement("button");
  rm.type = "button";
  rm.className = "ui-btn ui-btn--danger-soft ui-btn--sm";
  rm.textContent = "移除";
  rm.addEventListener("click", () => row.remove());
  row.append(
    wrapMiniField("规则 ID", idInput),
    wrapMiniField("覆盖模式", modeSel),
    wrapMiniField("异常分值", scoreInput),
    rm,
  );
  enhanceSelect(modeSel, { compact: true, toneMap: OVERRIDE_TONE_MAP });
  return row;
};

const createOverlayExclusionRow = (ex = {}) => {
  const row = document.createElement("div");
  row.className = "waf-condition-row waf-overlay-row";
  row._origExcl = ex && typeof ex === "object" ? { ...ex } : null;
  const ruleInput = document.createElement("input");
  ruleInput.className = "ui-input ui-mono";
  ruleInput.dataset.ovExRule = "true";
  ruleInput.placeholder = "rule_id (*)";
  ruleInput.value = ex.rule_id || "";
  const grpSel = document.createElement("select");
  grpSel.className = "ui-select";
  grpSel.dataset.ovExGroup = "true";
  const anyOpt = document.createElement("option");
  anyOpt.value = "";
  anyOpt.textContent = "不限规则组";
  grpSel.append(anyOpt);
  CANONICAL_CATEGORIES.forEach((c) => {
    const o = document.createElement("option");
    o.value = c.key;
    o.textContent = pickL(c.zh, c.en);
    grpSel.append(o);
  });
  grpSel.value = ex.rule_group || "";
  const pathModeSel = document.createElement("select");
  pathModeSel.className = "ui-select";
  pathModeSel.dataset.ovExPathMode = "true";
  [
    ["path_prefix", "前缀匹配"],
    ["path", "精确匹配"],
  ].forEach(([v, t]) => {
    const o = document.createElement("option");
    o.value = v;
    o.textContent = t;
    pathModeSel.append(o);
  });
  pathModeSel.value = ex.path ? "path" : "path_prefix";
  const pathInput = document.createElement("input");
  pathInput.className = "ui-input ui-mono";
  pathInput.dataset.ovExPath = "true";
  pathInput.placeholder = "/api/upload";
  pathInput.value = ex.path || ex.path_prefix || "";
  const rm = document.createElement("button");
  rm.type = "button";
  rm.className = "ui-btn ui-btn--danger-soft ui-btn--sm";
  rm.textContent = "移除";
  rm.addEventListener("click", () => row.remove());
  row.append(
    wrapMiniField("规则 ID", ruleInput),
    wrapMiniField("规则分类组", grpSel),
    wrapMiniField("路径匹配方式", pathModeSel),
    wrapMiniField("请求路径", pathInput),
    rm,
  );
  enhanceSelect(grpSel, { compact: true });
  enhanceSelect(pathModeSel, { compact: true });
  return row;
};

const createOverlayRateRow = (rr = {}) => {
  const row = document.createElement("div");
  row.className = "waf-condition-row waf-overlay-row";
  row._origRate = rr && typeof rr === "object" ? { ...rr } : null;
  const idInput = document.createElement("input");
  idInput.className = "ui-input ui-mono";
  idInput.dataset.ovRrId = "true";
  idInput.placeholder = "entry-login";
  idInput.value = rr.id || "";
  const pathInput = document.createElement("input");
  pathInput.className = "ui-input ui-mono";
  pathInput.dataset.ovRrPath = "true";
  pathInput.placeholder = "/api/login";
  pathInput.value = rr.path_prefix || "";
  const qpsInput = document.createElement("input");
  qpsInput.className = "ui-input";
  qpsInput.type = "number";
  qpsInput.min = "0";
  qpsInput.dataset.ovRrQps = "true";
  qpsInput.placeholder = "QPS";
  qpsInput.value = String(rr.qps ?? 5);
  const burstInput = document.createElement("input");
  burstInput.className = "ui-input";
  burstInput.type = "number";
  burstInput.min = "0";
  burstInput.dataset.ovRrBurst = "true";
  burstInput.placeholder = "Burst";
  burstInput.value = String(rr.burst ?? 10);
  const actionSel = document.createElement("select");
  actionSel.className = "ui-select";
  actionSel.dataset.ovRrAction = "true";
  [
    ["deny", "拦截"],
    ["observe", "仅检测"],
  ].forEach(([v, t]) => {
    const o = document.createElement("option");
    o.value = v;
    o.textContent = t;
    actionSel.append(o);
  });
  actionSel.value = rr.action === "observe" ? "observe" : "deny";
  const rm = document.createElement("button");
  rm.type = "button";
  rm.className = "ui-btn ui-btn--danger-soft ui-btn--sm";
  rm.textContent = "移除";
  rm.addEventListener("click", () => row.remove());
  row.append(
    wrapMiniField("频控规则 ID", idInput),
    wrapMiniField("路径前缀（可选）", pathInput),
    wrapMiniField("单源 IP QPS", qpsInput),
    wrapMiniField("Burst", burstInput),
    wrapMiniField("超限动作", actionSel),
    rm,
  );
  enhanceSelect(actionSel, { compact: true, toneMap: OVERRIDE_TONE_MAP });
  return row;
};

const openOverlayDialog = (entry) => {
  editingOverlayEntry = entry;
  const ov = entry.overlay || {};
  if ($("#overlay-dialog-title")) {
    $("#overlay-dialog-title").textContent = `${pickL("入口高级覆盖", "Entry Advanced Overlay")} · ${entry.frontend_url || entry.rule_ref}`;
  }
  if ($("#overlay-dialog-error")) {
    $("#overlay-dialog-error").hidden = true;
    $("#overlay-dialog-error").textContent = "";
  }
  if ($("#ov-mode")) $("#ov-mode").value = ov.mode || entry.mode || "";
  if ($("#ov-profile")) $("#ov-profile").value = ov.profile || "";
  if ($("#ov-threshold")) $("#ov-threshold").value = String(ov.anomaly_threshold || 0);
  if ($("#ov-truncated-action")) {
    $("#ov-truncated-action").value = ov.truncated_body_action || ov.body_truncated_action || "";
  }
  if ($("#ov-block-status")) $("#ov-block-status").value = String(ov.block_response?.status_code || 0);
  if ($("#ov-block-message")) $("#ov-block-message").value = ov.block_response?.message || "";

  const grpRoot = $("#ov-disabled-groups");
  if (grpRoot) {
    grpRoot.replaceChildren();
    const disabledSet = new Set(Array.isArray(ov.disabled_groups) ? ov.disabled_groups : []);
    CANONICAL_CATEGORIES.forEach((cat) => {
      const lbl = document.createElement("label");
      lbl.className = "waf-chip-check";
      const cb = document.createElement("input");
      cb.type = "checkbox";
      cb.value = cat.key;
      cb.checked = disabledSet.has(cat.key);
      const sp = document.createElement("span");
      sp.textContent = pickL(cat.zh, cat.en);
      lbl.append(cb, sp);
      grpRoot.append(lbl);
    });
  }

  const roRoot = $("#ov-rule-overrides-list");
  if (roRoot) {
    roRoot.replaceChildren();
    Object.entries(ov.rule_overrides || {}).forEach(([id, cfg]) => {
      const m = typeof cfg === "string" ? cfg : cfg?.mode || "off";
      const s = typeof cfg === "object" ? cfg?.score || 0 : 0;
      roRoot.append(createOverlayRuleOverrideRow(id, m, s));
    });
  }

  const exRoot = $("#ov-exclusions-list");
  if (exRoot) {
    exRoot.replaceChildren();
    (ov.exclusions || ov.extra_exclusions || []).forEach((ex) => {
      exRoot.append(createOverlayExclusionRow(ex));
    });
  }

  const rrRoot = $("#ov-rate-rules-list");
  if (rrRoot) {
    rrRoot.replaceChildren();
    (ov.rate_rules || []).forEach((rr) => {
      rrRoot.append(createOverlayRateRow(rr));
    });
  }

  syncAllCustomSelects(overlayDialog);
  openKitDialog(overlayDialog);
};

$("#ov-add-rule-override")?.addEventListener("click", () => {
  $("#ov-rule-overrides-list")?.append(createOverlayRuleOverrideRow());
});
$("#ov-add-exclusion")?.addEventListener("click", () => {
  const root = $("#ov-exclusions-list");
  if (root && root.children.length < 64) root.append(createOverlayExclusionRow());
});
$("#ov-add-rate-rule")?.addEventListener("click", () => {
  const root = $("#ov-rate-rules-list");
  if (root && root.children.length < 16) root.append(createOverlayRateRow());
});
document.querySelectorAll("[data-close-overlay]").forEach((btn) =>
  btn.addEventListener("click", () => closeKitDialog(overlayDialog)),
);

$("#ov-reset-inherit")?.addEventListener("click", async () => {
  if (!editingOverlayEntry) return;
  try {
    await panelJSON(`api/entries/${encodeURIComponent(editingOverlayEntry.rule_ref)}/overlay`, {
      method: "PUT",
      body: JSON.stringify({ agent_id: selectedAgentID, overlay: {} }),
    });
    closeKitDialog(overlayDialog);
    await refreshWorkspace("entries");
    showStatus("已清除入口高级覆盖，恢复继承全局策略。", false);
  } catch (err) {
    const alert = $("#overlay-dialog-error");
    if (alert) {
      alert.textContent = err.message;
      alert.hidden = false;
    }
  }
});

$("#overlay-form")?.addEventListener("submit", async (e) => {
  e.preventDefault();
  if (!editingOverlayEntry) return;
  const alert = $("#overlay-dialog-error");
  if (alert) {
    alert.hidden = true;
    alert.textContent = "";
  }
  const disabledGroups = Array.from(
    document.querySelectorAll("#ov-disabled-groups input:checked"),
  ).map((el) => el.value);

  const ruleOverrides = {};
  document.querySelectorAll("#ov-rule-overrides-list .waf-condition-row").forEach((row) => {
    const id = (row.querySelector("[data-ov-rule-id]")?.value || "").trim();
    if (!id) return;
    const mode = row.querySelector("[data-ov-rule-mode]")?.value || "off";
    const score = Number(row.querySelector("[data-ov-rule-score]")?.value) || 0;
    const item = { mode };
    if (score > 0) item.score = score;
    ruleOverrides[id] = item;
  });

  const exclusions = [];
  document.querySelectorAll("#ov-exclusions-list .waf-condition-row").forEach((row) => {
    const orig = row._origExcl || {};
    const ruleId = (row.querySelector("[data-ov-ex-rule]")?.value || "").trim();
    const ruleGroup = (row.querySelector("[data-ov-ex-group]")?.value || "").trim();
    const pathMode = row.querySelector("[data-ov-ex-path-mode]")?.value || "path_prefix";
    const pathVal = (row.querySelector("[data-ov-ex-path]")?.value || "").trim();
    const ex = {};
    if (orig.id) ex.id = orig.id;
    if (ruleId) ex.rule_id = ruleId;
    if (ruleGroup) ex.rule_group = ruleGroup;
    if (pathVal) {
      if (pathMode === "path") ex.path = pathVal;
      else ex.path_prefix = pathVal;
    }
    if (orig.method) ex.method = orig.method;
    if (orig.entry_id) ex.entry_id = orig.entry_id;
    if (orig.host) ex.host = orig.host;
    if (typeof orig.enabled === "boolean") ex.enabled = orig.enabled;
    if (!ex.rule_id && !ex.rule_group && !ex.path && !ex.path_prefix && !ex.method && !ex.entry_id && !ex.host) return;
    exclusions.push(ex);
  });

  const rateRules = [];
  document.querySelectorAll("#ov-rate-rules-list .waf-condition-row").forEach((row) => {
    const id = (row.querySelector("[data-ov-rr-id]")?.value || "").trim();
    if (!id) return;
    const orig = row._origRate || {};
    const rr = { ...orig };
    rr.id = id;
    const qpsRaw = Number(row.querySelector("[data-ov-rr-qps]")?.value);
    rr.qps = Number.isFinite(qpsRaw) && qpsRaw >= 0 ? qpsRaw : (orig.qps ?? 1);
    const burstRaw = Number(row.querySelector("[data-ov-rr-burst]")?.value);
    rr.burst = Number.isFinite(burstRaw) && burstRaw >= 0 ? burstRaw : (orig.burst ?? 0);
    rr.action = row.querySelector("[data-ov-rr-action]")?.value || orig.action || "deny";
    const pathPrefix = (row.querySelector("[data-ov-rr-path]")?.value || "").trim();
    if (pathPrefix) rr.path_prefix = pathPrefix;
    else delete rr.path_prefix;
    if (!rr.qps && !rr.global_qps) rr.qps = 1;
    rateRules.push(rr);
  });

  // Explicitly NEVER sends body_inspect_max_bytes (host entry overlay contract).
  const overlay = buildOverlayPayload({
    mode: $("#ov-mode")?.value || "",
    profile: $("#ov-profile")?.value || "",
    anomaly_threshold: Number($("#ov-threshold")?.value) || 0,
    truncated_body_action: $("#ov-truncated-action")?.value || "",
    disabled_groups: disabledGroups,
    rule_overrides: ruleOverrides,
    exclusions,
    rate_rules: rateRules,
    block_response: {
      status_code: Number($("#ov-block-status")?.value) || 0,
      message: ($("#ov-block-message")?.value || "").trim(),
    },
  });

  try {
    await panelJSON(`api/entries/${encodeURIComponent(editingOverlayEntry.rule_ref)}/overlay`, {
      method: "PUT",
      body: JSON.stringify({ agent_id: selectedAgentID, overlay }),
    });
    closeKitDialog(overlayDialog);
    await refreshWorkspace("entries");
    showStatus("入口高级覆盖已保存。", false);
  } catch (err) {
    if (alert) {
      alert.textContent = err.message;
      alert.hidden = false;
    }
  }
});

// ============================================================================
// Rate-Limiting, Adaptive Ban & Active Bans Tab
// ============================================================================

const parseBanDurations = (raw) =>
  String(raw || "")
    .split(/[,\s]+/)
    .map((s) => parseInt(s.trim(), 10))
    .filter((n) => Number.isFinite(n) && n > 0);

const loadRateLimitTab = async () => {
  await Promise.all([fetchRateRules(), fetchActiveBans()]);
};

const fetchRateRules = async () => {
  try {
    const res = await panelJSON("api/rate-rules");
    rateRulesData = Array.isArray(res.items) ? res.items : [];
    renderRateRules();
    syncAdaptiveBanForm(res.adaptive_ban || latestState?.adaptive_ban);
  } catch (err) {
    if (err && err.status === 404) {
      rateRulesData = latestState?.rate_rules || [];
      renderRateRules();
      syncAdaptiveBanForm(latestState?.adaptive_ban);
      return;
    }
    showStatus(err.message, true);
  }
};

const renderRateRules = () => {
  if ($("#rate-rule-count")) $("#rate-rule-count").textContent = String(rateRulesData.length);
  if ($("#rate-rules-empty")) $("#rate-rules-empty").hidden = rateRulesData.length > 0;
  if ($("#rate-rules-table-wrap")) $("#rate-rules-table-wrap").hidden = rateRulesData.length === 0;
  const tbody = $("#rate-rules-list");
  if (!tbody) return;
  tbody.replaceChildren();
  rateRulesData.forEach((rr) => {
    const tr = document.createElement("tr");
    const enabled = rr.enabled !== false;

    const idTd = document.createElement("td");
    const strong = document.createElement("strong");
    strong.className = "ui-mono";
    strong.textContent = rr.id;
    const scopeMeta = document.createElement("small");
    const scopeParts = [];
    if (rr.method) scopeParts.push(rr.method);
    if (Array.isArray(rr.methods) && rr.methods.length) scopeParts.push(rr.methods.join("/"));
    if (rr.path_prefix) scopeParts.push(rr.path_prefix);
    if (rr.entry_id) scopeParts.push(`entry:${rr.entry_id}`);
    scopeMeta.textContent = scopeParts.join(" · ") || "*";
    idTd.append(strong, scopeMeta);

    const quotaTd = document.createElement("td");
    const qParts = [];
    if (rr.qps > 0) qParts.push(`${pickL("单源", "Per-source")} ${rr.qps} QPS / burst ${rr.burst || 0}`);
    if (rr.global_qps > 0)
      qParts.push(`${pickL("全局", "Global")} ${rr.global_qps} QPS / burst ${rr.global_burst || 0}`);
    quotaTd.textContent = qParts.join(" · ");

    const penTd = document.createElement("td");
    const pParts = [];
    if (rr.penalty_factor > 0) pParts.push(pickL(`降速 ${rr.penalty_factor}x`, `Slowdown ${rr.penalty_factor}x`));
    if (Array.isArray(rr.ban_durations_sec) && rr.ban_durations_sec.length) {
      pParts.push(
        pickL(
          `阶梯封禁：${rr.ban_durations_sec.join("s / ")}s`,
          `Tiered ban: ${rr.ban_durations_sec.join("s / ")}s`,
        ),
      );
    }
    penTd.textContent = pParts.join(" · ") || "—";

    const stTd = document.createElement("td");
    const act = rr.action === "observe" ? pickL("仅检测", "Observe") : pickL("拦截", "Deny");
    stTd.innerHTML = badgeMarkup(
      enabled ? "success" : "",
      enabled ? "✓" : "—",
      `${enabled ? pickL("已启用", "Enabled") : pickL("已停用", "Disabled")} · ${act}`,
    );

    const actTd = document.createElement("td");
    actTd.className = "waf-table-actions";
    const wrap = document.createElement("div");
    wrap.className = "waf-entry-actions";
    const editBtn = document.createElement("button");
    editBtn.type = "button";
    editBtn.className = "ui-btn ui-btn--secondary ui-btn--sm";
    editBtn.textContent = "编辑";
    editBtn.addEventListener("click", () => openRateRuleDialog(rr));
    const delBtn = document.createElement("button");
    delBtn.type = "button";
    delBtn.className = "ui-btn ui-btn--danger-soft ui-btn--sm";
    delBtn.textContent = "删除";
    delBtn.addEventListener("click", async () => {
      const ok = await askConfirm({
        title: "删除频控规则",
        desc: `确认删除频控规则 ${rr.id}？`,
        label: "确认删除",
      });
      if (!ok) return;
      try {
        await panelJSON(`api/rate-rules/${encodeURIComponent(rr.id)}`, { method: "DELETE" });
        await fetchRateRules();
        showStatus("频控规则已删除。", false);
      } catch (err) {
        showStatus(err.message, true);
      }
    });
    wrap.append(editBtn, delBtn);
    actTd.append(wrap);
    tr.append(idTd, quotaTd, penTd, stTd, actTd);
    tbody.append(tr);
  });
};

const openRateRuleDialog = (rr = null) => {
  editingRateRuleID = rr ? rr.id : "";
  if ($("#rate-rule-dialog-title")) {
    $("#rate-rule-dialog-title").textContent = editingRateRuleID ? "编辑频控规则" : "添加频控规则";
  }
  if ($("#rate-rule-dialog-error")) {
    $("#rate-rule-dialog-error").hidden = true;
    $("#rate-rule-dialog-error").textContent = "";
  }
  if ($("#rr-id")) {
    $("#rr-id").value = rr?.id || "";
    $("#rr-id").readOnly = Boolean(editingRateRuleID);
  }
  if ($("#rr-action")) $("#rr-action").value = rr?.action || "deny";
  if ($("#rr-path-prefix")) $("#rr-path-prefix").value = rr?.path_prefix || "";
  const methodSel = $("#rr-method");
  if (methodSel) {
    Array.from(methodSel.querySelectorAll("option[data-multi-methods='true']")).forEach((o) => o.remove());
    if (Array.isArray(rr?.methods) && rr.methods.length > 0) {
      const joined = rr.methods.join(",");
      const opt = document.createElement("option");
      opt.value = `__multi__:${joined}`;
      opt.dataset.multiMethods = "true";
      opt.textContent = rr.methods.join(", ");
      methodSel.append(opt);
      methodSel.value = opt.value;
    } else {
      methodSel.value = rr?.method || "";
    }
  }
  if ($("#rr-qps")) $("#rr-qps").value = String(rr?.qps ?? 5);
  if ($("#rr-burst")) $("#rr-burst").value = String(rr?.burst ?? 10);
  if ($("#rr-global-qps")) $("#rr-global-qps").value = String(rr?.global_qps ?? 0);
  if ($("#rr-global-burst")) $("#rr-global-burst").value = String(rr?.global_burst ?? 0);
  if ($("#rr-entry-id")) $("#rr-entry-id").value = rr?.entry_id || "";
  if ($("#rr-penalty-factor")) $("#rr-penalty-factor").value = String(rr?.penalty_factor ?? 0);
  if ($("#rr-ban-durations")) {
    $("#rr-ban-durations").value = Array.isArray(rr?.ban_durations_sec)
      ? rr.ban_durations_sec.join(", ")
      : "";
  }
  if ($("#rr-enabled")) $("#rr-enabled").checked = rr ? rr.enabled !== false : true;
  syncAllCustomSelects(rateRuleDialog);
  openKitDialog(rateRuleDialog);
};

document.querySelectorAll("[data-fill-target]").forEach((btn) => {
  btn.addEventListener("click", () => {
    const target = document.getElementById(btn.dataset.fillTarget);
    if (!target) return;
    target.value = btn.dataset.fillVal || "";
    target.dispatchEvent(new Event("input", { bubbles: true }));
  });
});

$("#add-rate-rule")?.addEventListener("click", () => openRateRuleDialog(null));
document.querySelectorAll("[data-close-rate-rule]").forEach((btn) =>
  btn.addEventListener("click", () => closeKitDialog(rateRuleDialog)),
);

$("#rate-rule-form")?.addEventListener("submit", async (e) => {
  e.preventDefault();
  const alert = $("#rate-rule-dialog-error");
  if (alert) {
    alert.hidden = true;
    alert.textContent = "";
  }
  const qps = Number($("#rr-qps")?.value) || 0;
  const globalQps = Number($("#rr-global-qps")?.value) || 0;
  if (qps <= 0 && globalQps <= 0) {
    if (alert) {
      alert.textContent = "单源 QPS 或全局 QPS 至少需配置一项大于 0。";
      alert.hidden = false;
    }
    return;
  }
  const payload = {
    id: ($("#rr-id")?.value || "").trim(),
    action: $("#rr-action")?.value || "deny",
    enabled: Boolean($("#rr-enabled")?.checked),
    qps,
    burst: Number($("#rr-burst")?.value) || 0,
    global_qps: globalQps,
    global_burst: Number($("#rr-global-burst")?.value) || 0,
    penalty_factor: Number($("#rr-penalty-factor")?.value) || 0,
  };
  const pathPrefix = ($("#rr-path-prefix")?.value || "").trim();
  if (pathPrefix) payload.path_prefix = pathPrefix;
  const method = ($("#rr-method")?.value || "").trim();
  if (method.startsWith("__multi__:")) {
    const methods = method
      .slice("__multi__:".length)
      .split(",")
      .map((m) => m.trim())
      .filter(Boolean);
    if (methods.length) payload.methods = methods;
  } else if (method) {
    payload.method = method;
  }
  const entryId = ($("#rr-entry-id")?.value || "").trim();
  if (entryId) payload.entry_id = entryId;
  const durations = parseBanDurations($("#rr-ban-durations")?.value || "");
  if (durations.length) payload.ban_durations_sec = durations;

  try {
    if (editingRateRuleID) {
      await panelJSON(`api/rate-rules/${encodeURIComponent(editingRateRuleID)}`, {
        method: "PUT",
        body: JSON.stringify(payload),
      });
    } else {
      await panelJSON("api/rate-rules", {
        method: "POST",
        body: JSON.stringify(payload),
      });
    }
    closeKitDialog(rateRuleDialog);
    await fetchRateRules();
    showStatus("频控规则已保存。", false);
  } catch (err) {
    if (alert) {
      alert.textContent = err.message;
      alert.hidden = false;
    }
  }
});

const syncAdaptiveBanForm = (ab) => {
  if ($("#ab-enabled")) $("#ab-enabled").checked = Boolean(ab && ab.enabled);
  if ($("#ab-window-sec")) $("#ab-window-sec").value = String(ab?.window_sec ?? 60);
  if ($("#ab-score-threshold")) $("#ab-score-threshold").value = String(ab?.score_threshold ?? 25);
  if ($("#ab-violation-threshold"))
    $("#ab-violation-threshold").value = String(ab?.violation_threshold ?? 5);
  if ($("#ab-slowdown-factor")) $("#ab-slowdown-factor").value = String(ab?.slowdown_factor ?? 0);
  if ($("#ab-ban-durations")) {
    $("#ab-ban-durations").value =
      ab && Array.isArray(ab.ban_durations_sec) ? ab.ban_durations_sec.join(", ") : "60, 300, 1800";
  }
};

$("#adaptive-ban-form")?.addEventListener("submit", async (e) => {
  e.preventDefault();
  const payload = {
    enabled: Boolean($("#ab-enabled")?.checked),
    window_sec: Number($("#ab-window-sec")?.value) || 60,
    score_threshold: Number($("#ab-score-threshold")?.value) || 0,
    violation_threshold: Number($("#ab-violation-threshold")?.value) || 0,
    slowdown_factor: Number($("#ab-slowdown-factor")?.value) || 0,
    ban_durations_sec: parseBanDurations($("#ab-ban-durations")?.value || ""),
  };
  try {
    const res = await panelJSON("api/adaptive-ban", {
      method: "PUT",
      body: JSON.stringify(payload),
    });
    if (latestState) latestState.adaptive_ban = res.adaptive_ban;
    showStatus("动态封禁设置已保存。", false);
  } catch (err) {
    showStatus(err.message, true);
  }
});

const fetchActiveBans = async () => {
  if (!selectedAgentID) return;
  try {
    bansData = await panelJSON(`api/bans?agent_id=${encodeURIComponent(selectedAgentID)}`);
    renderActiveBans();
  } catch (err) {
    if (err && err.status === 404) {
      bansData = { available: true, bans: [] };
      renderActiveBans();
      return;
    }
    bansData = { available: false, degraded: true, error: err.message, bans: [] };
    renderActiveBans();
  }
};

const renderActiveBans = () => {
  const banner = $("#bans-degraded-banner");
  const empty = $("#bans-empty");
  const wrap = $("#bans-table-wrap");
  const tbody = $("#bans-list");
  const countNode = $("#bans-count");
  const bans = (bansData && Array.isArray(bansData.bans) ? bansData.bans : []) || [];
  const degraded = Boolean(bansData && (bansData.degraded || bansData.available === false));

  if (countNode) countNode.textContent = degraded ? "—" : String(bans.length);
  const tabBansBadge = $("#tab-bans-badge");
  if (tabBansBadge) {
    tabBansBadge.hidden = degraded || bans.length === 0;
    tabBansBadge.textContent = String(bans.length);
  }
  if (banner) {
    banner.hidden = !degraded;
    banner.textContent = degraded
      ? bansData.error || "节点当前离线或不支持实时封禁状态查询。"
      : "";
  }
  if (empty) empty.hidden = degraded || bans.length > 0;
  if (wrap) wrap.hidden = degraded || bans.length === 0;
  if (!tbody) return;
  tbody.replaceChildren();

  const agent = agentsCache.find((a) => a.id === selectedAgentID);
  const nodeName = agent ? agentDisplayName(agent) : selectedAgentID;

  bans.forEach((ban) => {
    const tr = document.createElement("tr");

    const srcTd = document.createElement("td");
    const srcCode = document.createElement("code");
    srcCode.className = "ui-mono";
    srcCode.textContent = ban.source || ban.key;
    srcTd.append(srcCode);

    const ruleTd = document.createElement("td");
    ruleTd.textContent = [ban.rule_id, ban.reason ? reasonLabel(ban.reason) : ""].filter(Boolean).join(" · ") || "—";

    const tierTd = document.createElement("td");
    const tierPart = pickL(`阶梯 ${ban.tier || 1}`, `Tier ${ban.tier || 1}`);
    tierTd.textContent = `${tierPart} · ${nodeName}`;

    const ttlTd = document.createElement("td");
    ttlTd.className = "ui-mono";
    ttlTd.textContent = formatRemainingTTL(ban.ttl_ms);

    const actTd = document.createElement("td");
    actTd.className = "waf-table-actions";
    const unbanBtn = document.createElement("button");
    unbanBtn.type = "button";
    unbanBtn.className = "ui-btn ui-btn--secondary ui-btn--sm";
    unbanBtn.textContent = "解封";
    unbanBtn.addEventListener("click", async () => {
      const ok = await askConfirm({
        title: "确认解封",
        desc: `确认解除 ${ban.source || ban.key} 的临时封禁？解封后该来源将立即恢复访问。`,
        label: "解封",
        danger: false,
      });
      if (!ok) return;
      unbanBtn.disabled = true;
      try {
        await panelJSON("api/bans/unban", {
          method: "POST",
          body: JSON.stringify({ agent_id: selectedAgentID, key: ban.key }),
        });
        showStatus("已解除临时封禁。", false);
        await fetchActiveBans();
      } catch (err) {
        showStatus(err.message, true);
        unbanBtn.disabled = false;
      }
    });
    actTd.append(unbanBtn);
    tr.append(srcTd, ruleTd, tierTd, ttlTd, actTd);
    tbody.append(tr);
  });
};

$("#refresh-bans")?.addEventListener("click", () => void fetchActiveBans());

// ============================================================================
// Online Request Dry-Run Simulator Tab (POST api/simulate)
// ============================================================================

const syncSimulatorEntryOptions = () => {
  const select = $("#sim-entry-id");
  if (!select) return;
  const current = select.value;
  select.replaceChildren();
  const def = document.createElement("option");
  def.value = "";
  def.textContent = "全局默认策略";
  select.append(def);
  (latestState?.entries || []).forEach((entry) => {
    const opt = document.createElement("option");
    opt.value = entry.rule_ref;
    opt.textContent = `${entry.frontend_url || entry.rule_ref} (${entry.mode || "observe"})`;
    select.append(opt);
  });
  select.value = current;
  syncCustomSelect(select);
};

document.querySelectorAll("[data-sim-preset]").forEach((btn) => {
  btn.addEventListener("click", () => {
    const p = SIM_PRESETS[btn.dataset.simPreset];
    if (!p) return;
    document.querySelectorAll("[data-sim-preset]").forEach((el) => {
      el.setAttribute("aria-pressed", String(el === btn));
    });
    if ($("#sim-method")) $("#sim-method").value = p.method;
    if ($("#sim-host")) $("#sim-host").value = p.host;
    if ($("#sim-path")) $("#sim-path").value = p.path;
    if ($("#sim-query")) $("#sim-query").value = p.query;
    if ($("#sim-headers")) $("#sim-headers").value = p.headers;
    if ($("#sim-body")) $("#sim-body").value = p.body;
    if ($("#sim-source-ip")) $("#sim-source-ip").value = p.source_ip;
    if ($("#sim-body-truncated")) $("#sim-body-truncated").checked = Boolean(p.body_truncated);
    syncAllCustomSelects($("#simulator-form"));
  });
});

$("#sim-reset")?.addEventListener("click", () => {
  latestSimResult = null;
  document.querySelectorAll("[data-sim-preset]").forEach((el) => {
    el.setAttribute("aria-pressed", "false");
  });
  $("#simulator-form")?.reset();
  if ($("#sim-path")) $("#sim-path").value = "/";
  syncAllCustomSelects($("#simulator-form"));
  if ($("#sim-result")) $("#sim-result").hidden = true;
  if ($("#sim-result-empty")) $("#sim-result-empty").hidden = false;
});

const renderSimulationResult = (res) => {
  latestSimResult = res;
  const empty = $("#sim-result-empty");
  const root = $("#sim-result");
  if (!root) return;
  if (empty) empty.hidden = true;
  root.hidden = false;

  const disp = String(res.disposition || res.action || "allow").toLowerCase();
  const decisionBadge =
    disp === "deny"
      ? badgeMarkup("danger", "!", "拦截 (DENY)")
      : disp === "observe"
        ? badgeMarkup("info", "◉", "仅检测 (OBSERVE)")
        : badgeMarkup("success", "✓", "放行 (ALLOW)");

  const matched = Array.isArray(res.matched_rules) ? res.matched_rules : [];
  const excluded = Array.isArray(res.excluded_by) ? res.excluded_by : [];
  const norm = res.normalized || {};

  const matchedHTML = matched.length
    ? `<div class="ui-table-wrap"><table class="ui-table"><thead><tr><th>规则 ID</th><th>规则分类</th><th>命中目标</th><th>异常分值</th><th>处理结果</th></tr></thead><tbody>${matched
        .map((m) => {
          const flags = [];
          if (m.excluded) flags.push(pickL("已排除", "Excluded") + (m.excluded_by ? ` (${m.excluded_by})` : ""));
          else if (m.skipped) flags.push(pickL("已跳过", "Skipped"));
          else flags.push(actionLabel(m.action || "deny"));
          return `<tr>
            <td><code class="ui-mono">${escapeText(m.rule_id)}</code><br/><small>${m.source === "custom" ? pickL("自定义", "Custom") : pickL("内置", "Managed")}</small></td>
            <td>${escapeText(categoryLabel(m.category))}</td>
            <td>${escapeText(targetLabel(m.target))}</td>
            <td class="ui-mono">${escapeText(String(m.score ?? 0))}</td>
            <td>${escapeText(flags.join(" · "))}</td>
          </tr>`;
        })
        .join("")}</tbody></table></div>`
    : `<p class="ui-tertiary">未命中任何规则</p>`;

  const excludedHTML = excluded.length
    ? `<div><h3 class="ui-label">命中排除项</h3><ul class="waf-agg-list">${excluded
        .map(
          (ex) =>
            `<li class="waf-agg-empty"><code class="ui-mono">${escapeText(ex.exclusion_id || ex.scope)}</code> · ${escapeText(ex.matched_rule_id)} ${escapeText(ex.path || ex.path_prefix || "")}</li>`,
        )
        .join("")}</ul></div>`
    : "";

  const sampleHTML = res.matched_sample
    ? `<div class="waf-sample-block">
        <div class="waf-sample-block__head"><strong>脱敏命中载荷片段</strong></div>
        <pre class="waf-sample-code"><code>${escapeText(res.matched_sample)}</code></pre>
      </div>`
    : "";

  const scoreNum = Number(res.score ?? 0);
  const thresholdNum = Math.max(1, Number(res.anomaly_threshold ?? 5));
  const scorePct = Math.min(100, Math.round((scoreNum / thresholdNum) * 100));
  const scoreTone = disp === "deny" ? "danger" : scoreNum > 0 ? "warning" : "success";

  root.innerHTML = `
    <div class="waf-sim-decision" data-tone="${disp}">
      <div class="waf-sim-decision__top">
        <div>${decisionBadge}</div>
        <div class="waf-sim-decision__score">
          <span class="waf-http-pill" data-tone="${disp}">HTTP ${escapeText(String(res.status_code || 200))}</span>
          <span>${pickL("异常分", "Score")}: ${escapeText(String(scoreNum))} / ${escapeText(String(thresholdNum))}</span>
        </div>
      </div>
      <div class="waf-score-meter" aria-hidden="true">
        <span class="waf-score-meter__fill" data-tone="${scoreTone}" style="width: ${scorePct}%"></span>
      </div>
    </div>
    <dl class="waf-event-fields waf-detail-card">
      <div><dt>生效模式</dt><dd>${escapeText(res.effective_mode || "observe")}</dd></div>
      <div><dt>生效档位</dt><dd>${escapeText(profileLabel(res.effective_profile || "balanced"))}</dd></div>
      <div><dt>检查说明</dt><dd>${escapeText(reasonLabel(res.reason))}</dd></div>
      ${res.block_message ? `<div><dt>拦截提示</dt><dd>${escapeText(res.block_message)}</dd></div>` : ""}
    </dl>
    ${sampleHTML}
    <div class="waf-sim-block">
      <h3 class="ui-label">命中规则轨迹</h3>
      ${matchedHTML}
    </div>
    ${excludedHTML}
    <details class="waf-group-bar-wrap">
      <summary class="waf-group-bar__summary"><span class="waf-group-bar__title">规范化解码视图</span></summary>
      <dl class="waf-event-fields">
        <div><dt>Path (decoded)</dt><dd><code class="ui-mono">${escapeText(norm.path_decoded || "")}</code></dd></div>
        <div><dt>Path (canonical)</dt><dd><code class="ui-mono">${escapeText(norm.path_canonical || "")}</code></dd></div>
        <div><dt>Query</dt><dd><code class="ui-mono">${escapeText(norm.query || "")}</code></dd></div>
        <div><dt>Headers</dt><dd><code class="ui-mono">${escapeText(norm.headers || "")}</code></dd></div>
        <div><dt>Body</dt><dd><code class="ui-mono">${escapeText(norm.body || "")}</code></dd></div>
      </dl>
    </details>
  `;
};

$("#simulator-form")?.addEventListener("submit", async (e) => {
  e.preventDefault();
  const btn = $("#sim-submit");
  if (btn) {
    btn.disabled = true;
    btn.textContent = "正在模拟…";
  }
  try {
    const payload = {
      agent_id: selectedAgentID,
      entry_id: $("#sim-entry-id")?.value || "",
      method: $("#sim-method")?.value || "GET",
      host: ($("#sim-host")?.value || "").trim(),
      path: ($("#sim-path")?.value || "/").trim() || "/",
      query: ($("#sim-query")?.value || "").trim(),
      headers: $("#sim-headers")?.value || "",
      body: $("#sim-body")?.value || "",
      body_truncated: Boolean($("#sim-body-truncated")?.checked),
      source_ip: ($("#sim-source-ip")?.value || "").trim(),
    };
    const res = await panelJSON("api/simulate", {
      method: "POST",
      body: JSON.stringify(payload),
    });
    renderSimulationResult(res);
  } catch (err) {
    showStatus(err.message, true);
  } finally {
    if (btn) {
      btn.disabled = false;
      btn.textContent = "运行模拟测试";
    }
  }
});

// ============================================================================
// Overview: Global Settings, Scenario Presets, Top Aggregations, Coverage
// ============================================================================

const syncGlobalSettingsDirty = () => {
  if (!latestState) return;
  const dirty =
    ($("#cfg-default-mode")?.value || "observe") !== (latestState.default_mode || "observe") ||
    ($("#cfg-profile")?.value || "balanced") !== (latestState.profile || "balanced") ||
    (Number($("#cfg-anomaly-threshold")?.value) || 0) !== (Number(latestState.anomaly_threshold) || 0) ||
    (Number($("#cfg-body-max-bytes")?.value) || 8192) !== (Number(latestState.body_inspect_max_bytes) || 8192) ||
    ($("#cfg-body-truncated-action")?.value || "observe_skip") !==
      (latestState.body_truncated_action || "observe_skip");
  if ($("#global-settings-dirty")) $("#global-settings-dirty").hidden = !dirty;
  const saveBtn = $("#save-global-settings");
  if (saveBtn) {
    saveBtn.className = dirty ? "ui-btn ui-btn--sm" : "ui-btn ui-btn--secondary ui-btn--sm";
  }
};

$("#global-settings-form")?.addEventListener("input", syncGlobalSettingsDirty);
$("#global-settings-form")?.addEventListener("change", syncGlobalSettingsDirty);

const syncGlobalSettingsForm = () => {
  if (!latestState) return;
  if ($("#cfg-default-mode")) $("#cfg-default-mode").value = latestState.default_mode || "observe";
  if ($("#cfg-profile")) $("#cfg-profile").value = latestState.profile || "balanced";
  if ($("#cfg-anomaly-threshold")) {
    $("#cfg-anomaly-threshold").value = String(latestState.anomaly_threshold || 0);
  }
  if ($("#cfg-body-max-bytes")) {
    $("#cfg-body-max-bytes").value = String(latestState.body_inspect_max_bytes || 8192);
  }
  if ($("#cfg-body-truncated-action")) {
    $("#cfg-body-truncated-action").value = latestState.body_truncated_action || "observe_skip";
  }
  syncAllCustomSelects($("#global-settings-form"));
  syncGlobalSettingsDirty();
  const effThreshold = latestState.effective_anomaly_threshold || 5;
  if ($("#cfg-threshold-hint")) {
    $("#cfg-threshold-hint").textContent = `当前生效阈值：${effThreshold}`;
  }
  const kb = Math.round((latestState.body_inspect_max_bytes || 8192) / 1024);
  if ($("#global-settings-meta")) {
    $("#global-settings-meta").textContent =
      `当前生效：${profileLabel(latestState.profile || "balanced")} · 阈值 ${effThreshold} · 请求体 ${kb} KiB`;
  }
};

$("#global-settings-form")?.addEventListener("submit", async (e) => {
  e.preventDefault();
  const btn = $("#save-global-settings");
  if (btn) btn.disabled = true;
  try {
    const payload = {
      default_mode: $("#cfg-default-mode")?.value || "observe",
      profile: $("#cfg-profile")?.value || "balanced",
      anomaly_threshold: Number($("#cfg-anomaly-threshold")?.value) || 0,
      body_inspect_max_bytes: Number($("#cfg-body-max-bytes")?.value) || 8192,
      body_truncated_action: $("#cfg-body-truncated-action")?.value || "observe_skip",
    };
    await panelJSON("api/settings", {
      method: "PUT",
      body: JSON.stringify(payload),
    });
    await refreshWorkspace("all");
    showStatus("全局策略已保存。", false);
  } catch (err) {
    showStatus(err.message, true);
  } finally {
    if (btn) btn.disabled = false;
  }
});

const renderPresets = () => {
  const root = $("#preset-list");
  if (!root) return;
  const presets = Array.isArray(latestState?.presets) ? latestState.presets : [];
  root.replaceChildren();
  const modeCopy = (m) =>
    m === "deny" ? pickL("检测并拦截", "Block") : m === "observe" ? pickL("仅检测", "Observe") : pickL("关闭", "Off");

  presets.forEach((preset) => {
    const s = preset.settings || {};
    const isMatched =
      Boolean(latestState) &&
      (latestState.default_mode || "observe") === (s.default_mode || "deny") &&
      (latestState.profile || "balanced") === (s.profile || "balanced") &&
      Number(latestState.body_inspect_max_bytes || 8192) === Number(s.body_inspect_max_bytes || 8192) &&
      (latestState.body_truncated_action || "observe_skip") === (s.body_truncated_action || "allow_silent");

    const item = document.createElement("div");
    item.className = "waf-preset-item";
    if (isMatched) item.dataset.active = "true";

    const copy = document.createElement("div");
    copy.className = "waf-preset-item__copy";
    const titleLine = document.createElement("div");
    titleLine.className = "waf-preset-item__title-line";
    const strong = document.createElement("strong");
    strong.textContent = isEnLocale() ? preset.name_en || preset.name_zh : preset.name_zh || preset.name_en;
    titleLine.append(strong);
    if (isMatched) {
      const matchBadge = document.createElement("span");
      matchBadge.className = "ui-badge ui-badge--success ui-badge--plain";
      matchBadge.textContent = "当前匹配";
      titleLine.append(matchBadge);
    }
    const desc = document.createElement("p");
    desc.textContent = isEnLocale() ? preset.desc_en || preset.desc_zh : preset.desc_zh || preset.desc_en;

    const tags = document.createElement("div");
    tags.className = "waf-preset-item__tags";
    [
      { text: modeCopy(s.default_mode || "deny"), tone: s.default_mode === "deny" ? "info" : "" },
      { text: profileLabel(s.profile || "balanced"), tone: "" },
      { text: `${pickL("阈值", "Threshold")} ${s.anomaly_threshold || 5}`, tone: "" },
      { text: `${Math.round((s.body_inspect_max_bytes || 8192) / 1024)} KiB`, tone: "" },
    ].forEach(({ text, tone }) => {
      const b = document.createElement("span");
      b.className = tone ? `ui-badge ui-badge--${tone} ui-badge--plain` : "ui-badge ui-badge--plain";
      b.textContent = text;
      tags.append(b);
    });
    copy.append(titleLine, desc, tags);

    const btn = document.createElement("button");
    btn.type = "button";
    btn.className = "ui-btn ui-btn--secondary ui-btn--sm";
    btn.dataset.presetId = preset.id;
    btn.textContent = "应用预设";
    btn.addEventListener("click", async () => {
      btn.disabled = true;
      try {
        const previewRes = await panelJSON("api/presets/apply", {
          method: "POST",
          body: JSON.stringify({ preset_id: preset.id, dry_run: true }),
        });
        const pv = previewRes.preview || s;
        const name = isEnLocale() ? preset.name_en || preset.name_zh : preset.name_zh || preset.name_en;
        const ok = await askConfirm({
          title: "确认应用预设",
          desc: `将应用预设「${name}」：默认模式 ${pv.default_mode || "deny"}，档位 ${pv.profile || "balanced"}，阈值 ${pv.anomaly_threshold || 5}，请求体窗口 ${Math.round((pv.body_inspect_max_bytes || 8192) / 1024)} KiB，新增 ${pv.exclusions_added || 0} 条预设排除。是否确认？`,
          label: "应用",
          danger: false,
        });
        if (!ok) return;
        await panelJSON("api/presets/apply", {
          method: "POST",
          body: JSON.stringify({ preset_id: preset.id, dry_run: false }),
        });
        await refreshWorkspace("all");
        showStatus(`已应用预设：${name}`, false);
      } catch (err) {
        showStatus(err.message, true);
      } finally {
        btn.disabled = false;
      }
    });

    item.append(copy, btn);
    root.append(item);
  });
};

const renderTopAggregations = () => {
  const aggs = latestState?.event_aggregations || {};
  const specs = [
    { root: "#agg-top-rules", list: aggs.top_rules || [], onPick: (key) => showEvents({ rule_id: key }) },
    {
      root: "#agg-top-categories",
      list: aggs.top_categories || [],
      formatKey: (key) => categoryLabel(key),
      onPick: (key) => showEvents({ category: key }),
    },
    { root: "#agg-top-paths", list: aggs.top_paths || [], onPick: (key) => showEvents({ path: key }) },
    { root: "#agg-top-sources", list: aggs.top_sources || [], onPick: (key) => showEvents({ source: key }) },
  ];
  specs.forEach(({ root, list, formatKey, onPick }) => {
    const ul = $(root);
    if (!ul) return;
    ul.replaceChildren();
    if (!list.length) {
      const li = document.createElement("li");
      li.className = "waf-agg-empty";
      li.textContent = "暂无聚合数据";
      ul.append(li);
      return;
    }
    const topSlice = list.slice(0, 6);
    const maxCount = Math.max(1, ...topSlice.map((b) => Number(b.count) || 0));
    topSlice.forEach((bucket) => {
      const li = document.createElement("li");
      const btn = document.createElement("button");
      btn.type = "button";
      btn.className = "waf-agg-btn";
      const pct = Math.max(8, Math.round(((Number(bucket.count) || 0) / maxCount) * 100));
      btn.style.setProperty("--waf-bar-pct", `${pct}%`);
      const keySpan = document.createElement("span");
      keySpan.className = formatKey ? "waf-agg-btn__key" : "waf-agg-btn__key ui-mono";
      keySpan.textContent = formatKey ? formatKey(bucket.key) : bucket.key;
      keySpan.title = bucket.key;
      const cnt = document.createElement("span");
      cnt.className = "ui-badge ui-badge--plain";
      cnt.textContent = String(bucket.count);
      btn.append(keySpan, cnt);
      btn.addEventListener("click", () => onPick(bucket.key));
      li.append(btn);
      ul.append(li);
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
    banner.dataset.state = gap ? "warning" : observed ? "info" : blocking ? "ready" : "empty";
  }
  if ($("#protection-copy")) {
    $("#protection-copy").textContent =
      `${blocking} 个入口检测并拦截 · ${observed} 个入口仅检测 · ` +
      `${unprotected} 个入口未挂载 · ${disabled} 个入口已停用。模式以节点实际应用的配置为准。`;
  }
  renderCoverageBar({ total, blocking, observed, unprotected, disabled });
  updateHeaderPosture({ gap, observed, blocking });

  syncGlobalSettingsForm();
  renderPresets();
  renderTopAggregations();

  const available = !eventFailure && latestState?.events_available === true;
  const overviewSummary = latestState?.event_summary || latestEvents?.summary || {};
  ["deny", "observe", "skip"].forEach((mode) => {
    const node = $("#stat-" + mode);
    if (node) {
      node.textContent = available ? (overviewSummary[mode] ?? 0) : "—";
    }
  });
  const totalSummaryEvents =
    (Number(overviewSummary.deny) || 0) +
    (Number(overviewSummary.observe) || 0) +
    (Number(overviewSummary.skip) || 0);
  if ($("#tab-events-badge")) {
    $("#tab-events-badge").hidden = !available || totalSummaryEvents === 0;
    $("#tab-events-badge").textContent = String(totalSummaryEvents);
  }
  if ($("#tab-scope-dot")) {
    $("#tab-scope-dot").hidden = gap === 0;
  }
  const status = $("#event-source-status");
  if (status) {
    status.dataset.state = eventFailure ? "warning" : "info";
    status.textContent =
      eventFailure || "统计仅基于宿主返回的近期记录，可能不完整；现有接口不提供采集健康状态。";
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
  if (overviewSummary.skip)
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
        task.mode ? showEvents({ mode: task.mode }) : switchTab(task.tab),
      );
      item.append(mark, copy, button);
      root.append(item);
    });
  }

  const managed = latestState?.managed_rules || managedRulesCache || [];
  const capRoot = $("#capability-list");
  if (capRoot) {
    const counts = new Map();
    managed.forEach((r) => {
      const cat = r.category || r.group || "protocol_anomaly";
      counts.set(cat, (counts.get(cat) || 0) + 1);
    });
    capRoot.replaceChildren();
    CANONICAL_CATEGORIES.filter((c) => counts.get(c.key) > 0).forEach((cat) => {
      const btn = document.createElement("button");
      btn.type = "button";
      btn.className = "waf-capability waf-capability--btn";
      btn.title = translateUI("点击按此分类筛选内置规则");
      const dot = document.createElement("span");
      dot.className = "waf-status-icon";
      dot.dataset.tone = "success";
      dot.setAttribute("aria-hidden", "true");
      dot.textContent = "✓";
      const name = document.createElement("strong");
      name.className = "waf-capability__name";
      name.textContent = pickL(cat.zh, cat.en);
      const cnt = document.createElement("span");
      cnt.className = "ui-badge ui-badge--plain";
      cnt.textContent = String(counts.get(cat.key));
      btn.append(dot, name, cnt);
      btn.addEventListener("click", () => {
        listState.managed.page = 1;
        listState.managed.category = cat.key;
        if ($("#managed-category")) {
          $("#managed-category").value = cat.key;
          syncCustomSelect($("#managed-category"));
        }
        switchTab("rules");
        switchRuleTab("managed");
      });
      capRoot.append(btn);
    });
  }
  if ($("#policy-summary")) {
    $("#policy-summary").textContent =
      `${managed.length} 项内置检测 · ` +
      `${latestState?.custom_rules?.length || 0} 条自定义规则 · ` +
      `${latestState?.exclusions?.length || 0} 项排除 · ` +
      `${latestState?.rate_rules?.length || 0} 条频控`;
  }

  const recent = $("#recent-events");
  if (!recent) return;
  recent.replaceChildren();
  const events = (latestEvents?.recent || latestEvents?.events || []).slice(0, 5);
  if (eventFailure || !events.length) {
    const empty = document.createElement("p");
    empty.className = "ui-empty waf-inline-empty";
    empty.textContent = eventFailure || "宿主当前没有返回相关记录，不能据此判断未发生攻击。";
    recent.append(empty);
  } else {
    recent.append(buildRecentEventsTable(events));
  }
};

// ============================================================================
// Workspace State Fetch & Event Listeners
// ============================================================================

const renderWorkspace = async (requestedScope = "all", opts = {}) => {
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

  const query = new URLSearchParams({ agent_id: selectedAgentID });
  if (includeEntries || includeEvents) query.set("page_size", "10");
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
  if (!includeManaged) query.set("include_managed", "false");

  const controller = typeof AbortController === "function" ? new AbortController() : null;
  activeStateController = controller;

  try {
    const payload = await panelJSON(`api/state?${query}`, controller ? { signal: controller.signal } : {});
    if (sequence !== requestSequence) return;
    if (includeManaged && Array.isArray(payload.managed_rules)) {
      managedRulesCache = payload.managed_rules;
    }
    const previous = latestState || {};
    const merged = {
      ...previous,
      ready: payload.ready,
      default_mode: payload.default_mode ?? previous.default_mode ?? "observe",
      profile: payload.profile ?? previous.profile ?? "balanced",
      anomaly_threshold: payload.anomaly_threshold ?? previous.anomaly_threshold ?? 0,
      effective_anomaly_threshold:
        payload.effective_anomaly_threshold ?? previous.effective_anomaly_threshold ?? 5,
      body_inspect_max_bytes: payload.body_inspect_max_bytes ?? previous.body_inspect_max_bytes ?? 8192,
      body_truncated_action: payload.body_truncated_action ?? previous.body_truncated_action ?? "observe_skip",
      rule_group_overrides: payload.rule_group_overrides ?? previous.rule_group_overrides ?? {},
      rule_overrides: payload.rule_overrides ?? previous.rule_overrides ?? {},
      custom_rules: payload.custom_rules || [],
      exclusions: payload.exclusions || [],
      rate_rules: payload.rate_rules || [],
      adaptive_ban: payload.adaptive_ban ?? previous.adaptive_ban ?? null,
      block_response: payload.block_response ?? previous.block_response ?? null,
      presets: Array.isArray(payload.presets) ? payload.presets : previous.presets || [],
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
    const useServerEvents =
      !serverEventsUnsupported &&
      !opts.skipServerEvents &&
      (activeTab === "events" || listState.event.useServerEvents || hasActiveEventFilters());
    if (includeEvents) {
      merged.events_available = payload.events_available;
      merged.events = payload.events || [];
      merged.events_page = payload.events_page;
      merged.recent_events = payload.recent_events || [];
      merged.event_summary = payload.event_summary || {};
      merged.event_aggregations = payload.event_aggregations || previous.event_aggregations || {};
      if (useServerEvents && latestEvents) {
        latestEvents = {
          ...latestEvents,
          recent: payload.recent_events || [],
          summary: payload.event_summary || latestEvents.summary || {},
        };
      } else {
        latestEvents = {
          events: payload.events || [],
          recent: payload.recent_events || [],
          summary: payload.event_summary || {},
          ...payload.events_page,
        };
      }
      eventFailure = payload.events_available ? null : "宿主事件记录暂时不可用。";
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
      if (useServerEvents) {
        await fetchServerEvents();
      } else {
        renderEvents();
      }
    }
    if (scope === "all" || scope === "rules" || includeManaged) {
      renderRules();
    }
    renderOverview();
    if (activeTab === "ratelimit") void loadRateLimitTab();
    if (mainApp) mainApp.dataset.ready = "true";
    if (latestState.error) showStatus(latestState.error, true);
  } catch (error) {
    if (error && error.name === "AbortError") return;
    throw error;
  } finally {
    if (activeStateController === controller) activeStateController = null;
    if (sequence === requestSequence) setLoading(false);
  }
};

let refreshInFlight = 0;

const refreshWorkspace = async (scope = "all", opts = {}) => {
  const refreshButton = $("#refresh-state");
  const refreshLabel = $("#refresh-state [data-refresh-label]");
  refreshInFlight += 1;
  if (refreshButton) {
    refreshButton.disabled = true;
    refreshButton.setAttribute("aria-busy", "true");
    if (refreshLabel) refreshLabel.textContent = "正在刷新…";
    else refreshButton.textContent = "正在刷新…";
  }
  try {
    await renderWorkspace(scope, opts);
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
      if (refreshLabel) refreshLabel.textContent = "刷新数据";
      else refreshButton.textContent = "刷新数据";
    }
  }
};
$("#refresh-state")?.addEventListener("click", () => refreshWorkspace("all"));

const applySearch = (kind) => {
  if (searchTimers[kind]) {
    clearTimeout(searchTimers[kind]);
    searchTimers[kind] = null;
  }
  if (kind === "entry") {
    listState.entry.page = 1;
    listState.entry.query = ($("#entry-query")?.value || "").trim();
    listState.entry.mode = $("#entry-mode")?.value || "";
    void refreshWorkspace("entries");
    return;
  }
  if (kind === "event") {
    listState.event.page = 1;
    listState.event.cursorStack = [""];
    listState.event.cursorIndex = 0;
    listState.event.nextCursor = "";
    listState.event.query = ($("#event-query")?.value || "").trim();
    listState.event.path = ($("#event-path")?.value || "").trim();
    listState.event.category = $("#event-category")?.value || "";
    listState.event.rule_id = ($("#event-rule-id")?.value || "").trim();
    listState.event.source = ($("#event-source")?.value || "").trim();
    listState.event.since = $("#event-since")?.value || "";
    listState.event.mode = $("#event-mode")?.value || "";
    if (!serverEventsUnsupported) void fetchServerEvents();
    else void refreshWorkspace("events", { skipServerEvents: true });
    return;
  }
  if (kind === "managed") {
    listState.managed.page = 1;
    listState.managed.q = ($("#managed-query")?.value || "").trim();
    listState.managed.category = $("#managed-category")?.value || "";
    listState.managed.profile = $("#managed-profile")?.value || "";
    listState.managed.target = $("#managed-target")?.value || "";
    listState.managed.enabled = $("#managed-enabled")?.value || "";
    void fetchManagedRules();
    return;
  }
  if (kind === "custom") {
    listState.custom.page = 1;
    listState.custom.q = ($("#custom-query")?.value || "").trim();
    listState.custom.action = $("#custom-action-filter")?.value || "";
    listState.custom.enabled = $("#custom-enabled-filter")?.value || "";
    void fetchCustomRules();
    return;
  }
  if (kind === "exclusion") {
    listState.exclusion.page = 1;
    listState.exclusion.q = ($("#exclusion-query")?.value || "").trim();
    listState.exclusion.rule_group = $("#exclusion-group-filter")?.value || "";
    void fetchExclusions();
  }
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
  $("#" + kind + "-query")?.addEventListener("input", () => scheduleSearch(kind));
  if (kind === "event") {
    $("#event-since")?.addEventListener("change", search);
    $("#event-category")?.addEventListener("change", search);
    $("#event-path")?.addEventListener("input", () => scheduleSearch("event"));
    $("#event-rule-id")?.addEventListener("input", () => scheduleSearch("event"));
    $("#event-source")?.addEventListener("input", () => scheduleSearch("event"));
  }
});

$("#event-filter-reset")?.addEventListener("click", () => {
  showEvents({});
});

$("#managed-search-form")?.addEventListener("submit", (e) => {
  e.preventDefault();
  applySearch("managed");
});
$("#managed-query")?.addEventListener("input", () => scheduleSearch("managed"));
["#managed-category", "#managed-profile", "#managed-target", "#managed-enabled"].forEach((sel) =>
  $(sel)?.addEventListener("change", () => applySearch("managed")),
);

$("#custom-search-form")?.addEventListener("submit", (e) => {
  e.preventDefault();
  applySearch("custom");
});
$("#custom-query")?.addEventListener("input", () => scheduleSearch("custom"));
["#custom-action-filter", "#custom-enabled-filter"].forEach((sel) =>
  $(sel)?.addEventListener("change", () => applySearch("custom")),
);

$("#exclusion-search-form")?.addEventListener("submit", (e) => {
  e.preventDefault();
  applySearch("exclusion");
});
$("#exclusion-query")?.addEventListener("input", () => scheduleSearch("exclusion"));
$("#exclusion-group-filter")?.addEventListener("change", () => applySearch("exclusion"));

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
  Object.keys(searchTimers).forEach((k) => {
    if (searchTimers[k]) {
      clearTimeout(searchTimers[k]);
      searchTimers[k] = null;
    }
  });
  closeRuleDialog();
  selectedAgentID = next;
  if (eventDialog?.open) eventDialog.close();
  if (overlayDialog?.open) overlayDialog.close();
  settleConfirm(false);
  if (workspaceNode) workspaceNode.hidden = true;
  latestState = null;
  latestEvents = null;
  latestSimResult = null;
  serverEventsUnsupported = false;
  eventFailure = null;
  bansData = null;
  listState.entry = { page: 1, query: "", mode: "" };
  listState.event = {
    page: 1,
    query: "",
    path: "",
    category: "",
    rule_id: "",
    source: "",
    since: "",
    mode: "",
    cursorStack: [""],
    cursorIndex: 0,
    nextCursor: "",
    useServerEvents: false,
  };
  [
    "#entry-query",
    "#entry-mode",
    "#event-query",
    "#event-path",
    "#event-category",
    "#event-rule-id",
    "#event-source",
    "#event-since",
    "#event-mode",
  ].forEach((sel) => {
    if ($(sel)) $(sel).value = "";
  });
  syncAllCustomSelects();
  syncEventFilterUI();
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
  document.querySelectorAll("[data-close-event]").forEach((button) =>
    button.addEventListener("click", () => closeKitDialog(eventDialog)),
  );
};

const bindRuleDialog = () => {
  document
    .querySelectorAll("#close-rule-dialog,[data-close-dialog]")
    .forEach((button) => button.addEventListener("click", () => void requestRuleDialogClose()));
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

customForm?.addEventListener("submit", async (event) => {
  event.preventDefault();
  const submit = customForm.querySelector("[type=submit]");
  if (submit.disabled) return;
  submit.disabled = true;
  submit.setAttribute("aria-busy", "true");
  const alert = $("#rule-dialog-error");
  if (alert) {
    alert.hidden = true;
    alert.textContent = "";
  }
  clearFormFieldErrors(customForm);
  try {
    const id = ($("#custom-id")?.value || "").trim();
    const conditions = readConditionsFromBuilder().filter((c) => c.value !== "");
    if (!conditions.length) {
      throw Object.assign(new Error("请至少配置一条有效的匹配条件。"), { status: 400 });
    }
    const payload = {
      id,
      name: ($("#custom-name")?.value || "").trim(),
      description: ($("#custom-description")?.value || "").trim(),
      action: $("#custom-action")?.value || "deny",
      logic: $("#custom-logic")?.value || "all",
      priority: Number($("#custom-priority")?.value) || 0,
      enabled: Boolean($("#custom-enabled")?.checked),
      conditions,
    };
    const score = Number($("#custom-score")?.value) || 0;
    if (score > 0) payload.score = score;
    const skipRuleID = ($("#custom-skip-rule-id")?.value || "").trim();
    const skipGroups = readSelectedSkipGroups();
    if (payload.action === "allow_skip") {
      if (skipRuleID) payload.skip_rule_id = skipRuleID;
      if (skipGroups.length) payload.skip_groups = skipGroups;
    }

    if (editingCustomRuleID) {
      await panelJSON(`api/rules/${encodeURIComponent(editingCustomRuleID)}`, {
        method: "PUT",
        body: JSON.stringify(payload),
      });
    } else {
      await panelJSON("api/rules", {
        method: "POST",
        body: JSON.stringify(payload),
      });
    }
    closeRuleDialog();
    await refreshAfterRuleMutation("custom");
    showStatus("规则已保存。", false);
  } catch (error) {
    showSubmitError(customForm, alert, error);
  } finally {
    submit.disabled = false;
    submit.removeAttribute("aria-busy");
  }
});

exclusionForm?.addEventListener("submit", async (event) => {
  event.preventDefault();
  const submit = exclusionForm.querySelector("[type=submit]");
  if (submit.disabled) return;
  submit.disabled = true;
  submit.setAttribute("aria-busy", "true");
  const alert = $("#rule-dialog-error");
  if (alert) {
    alert.hidden = true;
    alert.textContent = "";
  }
  clearFormFieldErrors(exclusionForm);
  try {
    const pathMode = $("#exclusion-path-mode")?.value || "path_prefix";
    const pathVal = ($("#exclusion-path")?.value || "").trim();
    if (pathVal && !pathVal.startsWith("/")) {
      throw Object.assign(new Error("路径前缀需以 / 开头，例如 /api/health。"), { status: 400 });
    }
    const payload = {
      enabled: Boolean($("#exclusion-enabled")?.checked),
    };
    const id = ($("#exclusion-id")?.value || "").trim();
    if (id) payload.id = id;
    const ruleID = ($("#exclusion-rule-id")?.value || "").trim();
    if (ruleID) payload.rule_id = ruleID;
    const ruleGroup = ($("#exclusion-rule-group")?.value || "").trim();
    if (ruleGroup) payload.rule_group = ruleGroup;
    if (pathVal) {
      if (pathMode === "path") payload.path = pathVal;
      else payload.path_prefix = pathVal;
    }
    const method = ($("#exclusion-method")?.value || "").trim();
    if (method) payload.method = method;
    const entryID = ($("#exclusion-entry-id")?.value || "").trim();
    if (entryID) payload.entry_id = entryID;
    const host = ($("#exclusion-host")?.value || "").trim();
    if (host) payload.host = host;

    if (
      !payload.rule_id &&
      !payload.rule_group &&
      !payload.path &&
      !payload.path_prefix &&
      !payload.method &&
      !payload.entry_id &&
      !payload.host
    ) {
      throw Object.assign(
        new Error("请至少填写一个排除维度（规则 ID、规则组、路径、方法、入口或域名）。"),
        { status: 400 },
      );
    }

    if (editingExclusionID) {
      await panelJSON(`api/exclusions/${encodeURIComponent(editingExclusionID)}`, {
        method: "PUT",
        body: JSON.stringify(payload),
      });
    } else {
      await panelJSON("api/exclusions", {
        method: "POST",
        body: JSON.stringify({ ...payload, agent_id: selectedAgentID }),
      });
    }
    closeRuleDialog();
    await refreshAfterRuleMutation("exclusion");
    showStatus("排除规则已保存。", false);
  } catch (error) {
    showSubmitError(exclusionForm, alert, error);
  } finally {
    submit.disabled = false;
    submit.removeAttribute("aria-busy");
  }
});

if (
  window.NREUI &&
  window.NREUI.i18n &&
  typeof window.NREUI.i18n.onChange === "function"
) {
  window.NREUI.i18n.onChange(() => {
    agentPicker.refresh();
    syncAllCustomSelects();
    if (latestState && latestState.ready !== false) {
      renderEvents();
      renderOverview();
      renderRules();
      if (activeTab === "ratelimit") {
        renderRateRules();
        renderActiveBans();
      }
      if (eventDialog?.open && detailEvent) {
        renderEventDetailContent(detailEvent);
      }
      if (latestSimResult && !$("#sim-result")?.hidden) {
        renderSimulationResult(latestSimResult);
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
  enhanceAllStaticSelects();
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
