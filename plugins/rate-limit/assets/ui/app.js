(() => {
  "use strict";

  const NS_PER_US = 1_000;
  const NS_PER_MS = 1_000_000;
  const NS_PER_SEC = 1_000_000_000;
  const NS_PER_MIN = 60 * NS_PER_SEC;
  const NS_PER_HOUR = 3600 * NS_PER_SEC;

  const MIN_MAX_KEYS = 1;
  const MAX_MAX_KEYS = 65_536;
  const MIN_INTERVAL_NS = 1;
  const MAX_INTERVAL_NS = NS_PER_HOUR;
  const MIN_BURST = 1;
  const MAX_BURST = 1_000_000;
  const ESTIMATED_BYTES_PER_KEY = 64;

  const DEFAULT_CONFIG = {
    enabled: true,
    max_keys: 4_096,
    http: {
      source: { emission_interval_ns: 100_000_000, burst: 20 },
      global: { enabled: false, emission_interval_ns: 10_000_000, burst: 200 },
    },
    l4: {
      source: { emission_interval_ns: 200_000_000, burst: 10 },
    },
  };

  const FALLBACK_PRESETS = [
    { id: "standard-web", config: cloneConfig(DEFAULT_CONFIG) },
    {
      id: "strict-api",
      config: {
        enabled: true,
        max_keys: 8_192,
        http: {
          source: { emission_interval_ns: 200_000_000, burst: 10 },
          global: { enabled: true, emission_interval_ns: 20_000_000, burst: 100 },
        },
        l4: { source: { emission_interval_ns: 500_000_000, burst: 5 } },
      },
    },
    {
      id: "high-throughput-media",
      config: {
        enabled: true,
        max_keys: 16_384,
        http: {
          source: { emission_interval_ns: 20_000_000, burst: 100 },
          global: { enabled: false, emission_interval_ns: 2_000_000, burst: 1_000 },
        },
        l4: { source: { emission_interval_ns: 50_000_000, burst: 40 } },
      },
    },
    {
      id: "l4-guard",
      config: {
        enabled: true,
        max_keys: 8_192,
        http: {
          source: { emission_interval_ns: 100_000_000, burst: 20 },
          global: { enabled: false, emission_interval_ns: 10_000_000, burst: 200 },
        },
        l4: { source: { emission_interval_ns: 1_000_000_000, burst: 4 } },
      },
    },
  ];

  const MESSAGES = {
    "zh-CN": {
      "page.title": "速率限制",
      "header.eyebrow": "安全 / 流量准入",
      "header.title": "速率限制",
      "header.scopeBadge": "本节点局部计数",
      "header.lede":
        "基于固定容量 GCRA 算法为 HTTP 请求与 L4 新建连接提供本节点有界准入控制，拒绝时不消耗对侧令牌桶。",
      "action.refresh": "刷新",
      "action.resetDefault": "恢复默认",
      "action.retry": "重新加载",
      "action.recheckAuth": "重新检查权限",
      "action.save": "保存配置",
      "action.saving": "保存中…",
      "action.discard": "放弃修改",
      "action.cancel": "取消",
      "action.close": "关闭",
      "action.closeDialog": "关闭对话框",
      "action.copyJson": "复制 JSON",
      "action.copied": "已复制",
      "action.applyPreset": "应用预设",
      "action.appliedPreset": "当前匹配",
      "action.details": "详情",
      "loading.message": "正在加载速率限制配置与状态…",
      "status.loading": "连接中",
      "status.enabled": "已启用",
      "status.disabled": "已停用",
      "status.off": "未开启",
      "status.on": "已开启",
      "status.degraded": "部分降级",
      "status.readonly": "只读 · 无法保存",
      "status.dirty": "有未保存修改",
      "status.unavailable": "不可用",
      "status.denied": "无权限",
      "error.unavailableTitle": "暂时无法加载速率限制管理页",
      "error.unavailableDesc": "管理服务尚未返回可用状态。请检查宿主连接或稍后重试。",
      "error.deniedTitle": "无权管理速率限制",
      "error.deniedDesc": "当前账号没有速率限制管理权限。请联系管理员授予权限后重试。",
      "error.network": "网络连接失败，无法访问速率限制管理接口。",
      "error.saveFailed": "保存配置失败：{message}",
      "error.resetFailed": "恢复默认配置失败：{message}",
      "error.diagnosticsFailed": "加载诊断数据失败：{message}",
      "scope.title": "本节点局部限流作用域",
      "scope.desc":
        "计数器独立维护在每个节点的本地固定容量原子状态中，不提供跨节点集群全局配额。停用或代际切换时自动确定性清理；键容量耗尽或单调时钟异常时严格 fail-closed。",
      "issues.title": "部分辅助数据暂不可用",
      "tabs.ariaLabel": "速率限制工作区",
      "tabs.overview": "概览与预设",
      "tabs.limits": "限流参数",
      "tabs.diagnostics": "入口与诊断",
      "overview.masterTitle": "全局限流开关",
      "overview.masterDesc":
        "关闭后所有挂载入口立即放行并确定性清空各节点本地桶计数；开启后按下方 HTTP 与 L4 参数执行准入。",
      "overview.enableToggle": "启用速率限制",
      "overview.configureBtn": "调整限流参数",
      "overview.kpiAria": "当前限流态势",
      "kpi.httpSource": "HTTP 单源限速",
      "kpi.httpGlobal": "HTTP 规则总限速",
      "kpi.l4Source": "L4 新建连接限速",
      "kpi.maxKeys": "单节点最大键数",
      "kpi.pausedHint": "全局限流已停用 · 当前直接放行",
      "kpi.burstHint": "突发 {burst} · 间隔 {interval}",
      "kpi.globalOffHint": "未启用 · 预留配置 {rate}（突发 {burst}）",
      "kpi.l4Hint": "突发 {burst} · 仅计新建连接/UDP流",
      "kpi.maxKeysHint": "约 {memory} 节点状态上限 · 超容 fail-closed",
      "presets.title": "快速场景预设",
      "presets.desc": "一键填充经过调优的推荐参数到草稿中，确认无误后点击底部「保存配置」下发。",
      "preset.standard-web.title": "标准 Web 站点",
      "preset.standard-web.desc": "面向常规反向代理与网页访问的均衡限流默认值，兼顾页面突发加载。",
      "preset.strict-api.title": "严格 API 防护",
      "preset.strict-api.desc": "开启规则级总限速并收紧单源与 L4 速率，适合开放接口与敏感端点。",
      "preset.high-throughput-media.title": "高吞吐媒体流",
      "preset.high-throughput-media.desc": "放宽单源突发并扩大键容量，减少分片播放与并发拉流误伤。",
      "preset.l4-guard.title": "L4 连接护盾",
      "preset.l4-guard.desc": "重点限制高频新建 TCP/UDP 连接风暴，同时保持标准 HTTP 访问速率。",
      "preset.custom.title": "预设 {id}",
      "preset.custom.desc": "由控制面提供的推荐速率限制参数组合。",
      "preset.spec.httpSource": "HTTP 单源",
      "preset.spec.httpGlobal": "HTTP 总限速",
      "preset.spec.l4Source": "L4 新建连接",
      "preset.spec.maxKeys": "最大键数",
      "summary.title": "生效限流器汇总",
      "summary.desc": "直观核对各维度的人类可读速率与底层 GCRA 规范发射间隔（emission_interval_ns）。",
      "summary.colLimiter": "限流维度",
      "summary.colStatus": "状态",
      "summary.colRate": "等效速率",
      "summary.colBurst": "突发容量",
      "summary.colInterval": "规范间隔 (ns)",
      "summary.colScope": "适用行为",
      "summary.scopeHttpSource": "按可信来源地址计量 HTTP 请求，超限返回 429",
      "summary.scopeHttpGlobal": "与单源桶原子联合准入，拒绝时不消耗对侧配额",
      "summary.scopeL4Source": "仅计新建 TCP 连接与新建 UDP 流，既有会话放行",
      "limits.capacityTitle": "总开关与单节点键容量",
      "limits.capacityDesc": "控制全局启用状态及单个节点内存中可同时追踪的最大来源桶数量（1 – 65,536）。",
      "limits.maxKeysLabel": "单节点最大键数（max_keys）",
      "limits.maxKeysSliderAria": "单节点最大键数滑块",
      "limits.quickCapacityAria": "常用键容量",
      "limits.maxKeysHelp": "范围 1 – 65,536。每个活跃来源 IP + 规则桶占用 1 个键位；耗尽时新来源按 fail-closed 拒绝。",
      "guidance.title": "节点有界内存与容量评估",
      "guidance.tierTight": "容量偏紧",
      "guidance.tierBalanced": "均衡推荐",
      "guidance.tierHigh": "高并发容量",
      "guidance.estMemory": "估算键表内存",
      "guidance.wasmBudget": "WASM 内存上限",
      "guidance.tightTip":
        "当前键数低于 512，高并发扫描或多源访问时可能较快触发键表耗尽并 fail-closed 拒绝新来源。",
      "guidance.balancedTip":
        "适合大多数单节点生产流量，在可预测的低内存占用与抗来源抖动之间保持平衡。",
      "guidance.highTip":
        "支持大规模并发来源，仍严格受限于固定容量上限与 16 MiB WASM 沙箱预算，不会动态扩张失控。",
      "limiter.httpSource.title": "HTTP 单源限速",
      "limiter.httpSource.desc": "按客户端可信来源地址分别计量 HTTP 请求，超限时返回 429 Too Many Requests。",
      "limiter.httpSource.unitAria": "HTTP 单源速率单位",
      "limiter.httpGlobal.title": "HTTP 规则总限速",
      "limiter.httpGlobal.desc": "可选的规则级总配额，与单源桶原子联合准入；任一桶触发拒绝均不消耗另一桶配额。",
      "limiter.httpGlobal.toggle": "开启总限速",
      "limiter.httpGlobal.unitAria": "HTTP 规则总限速单位",
      "limiter.httpGlobal.burstHelp": "未开启时仍会校验并保留参数，便于随时一键启用。",
      "limiter.l4Source.title": "L4 单源新建连接限速",
      "limiter.l4Source.desc": "仅对新建 TCP 连接与新建 UDP 流计数，已建立的长连接与活跃会话直接放行。",
      "limiter.l4Source.unitAria": "L4 单源速率单位",
      "limiter.l4Source.burstHelp": "允许同一来源瞬间发起的最大新建连接或流数量（1 – 1,000,000）。",
      "field.rate": "速率",
      "field.connRate": "连接速率",
      "field.burst": "突发容量 (burst)",
      "field.burstHelp": "允许瞬间连续通过的请求数（1 – 1,000,000）。",
      "unit.reqSec": "次 / 秒",
      "unit.reqMin": "次 / 分",
      "unit.reqHour": "次 / 时",
      "unit.connSec": "连接 / 秒",
      "unit.connMin": "连接 / 分",
      "unit.connHour": "连接 / 时",
      "unit.ns": "纳秒间隔 (ns)",
      "rate.reqSec": "{n} 次/秒",
      "rate.reqMin": "{n} 次/分",
      "rate.reqHour": "{n} 次/时",
      "rate.connSec": "{n} 连接/秒",
      "rate.connMin": "{n} 连接/分",
      "rate.connHour": "{n} 连接/时",
      "rate.perInterval": "每 {interval} 1 次",
      "preview.canonicalLabel": "规范值",
      "preview.meta": "单次发射间隔 {interval} · 突发容忍窗口 {window}",
      "preview.invalid": "请修正上方无效参数以生成合法的 emission_interval_ns。",
      "validation.maxKeys": "最大键数必须是 {min} 到 {max} 之间的整数。",
      "validation.rate": "请输入大于 0 的有效数值，且换算后的 emission_interval_ns 需在 1 至 3,600,000,000,000 ns 之间。",
      "validation.nsInteger": "纳秒间隔必须是 1 至 3,600,000,000,000 之间的整数。",
      "validation.burst": "突发容量必须是 {min} 到 {max} 之间的整数。",
      "json.summary": "查看规范 JSON 配置负载（提交至 /api/config）",
      "json.desc": "与 config.schema.json 严格一致的规范结构，emission_interval_ns 以整数纳秒保存。",
      "entries.title": "已绑定入口",
      "entries.desc": "展示当前速率限制阶段已挂载的 HTTP 与 L4 入口及其策略同步状态。",
      "entries.kindFilterAria": "入口类型筛选",
      "entries.searchPlaceholder": "按节点、入口 ID 或阶段搜索…",
      "entries.searchAria": "搜索已绑定入口",
      "entries.colNode": "节点",
      "entries.colKind": "协议类型",
      "entries.colId": "入口 ID",
      "entries.colMode": "策略模式",
      "entries.colPhase": "应用阶段",
      "entries.colRevision": "版本",
      "entries.emptyTitle": "暂无已绑定入口",
      "entries.emptyDesc": "当前未发现绑定到速率限制阶段的 HTTP 或 L4 入口。可在宿主转发规则中挂载本策略后刷新查看。",
      "entries.emptyFilteredTitle": "没有匹配的入口",
      "entries.emptyFilteredDesc": "尝试调整协议类型或清空搜索关键词。",
      "entries.unavailableTitle": "入口列表暂不可用",
      "entries.unavailableDesc": "当前宿主未授予 policy.control 能力或暂无法读取绑定入口，配置编辑与保存不受影响。",
      "events.title": "近期限流诊断事件",
      "events.desc": "查看所选节点上报的速率限制命中与拒绝记录，点击条目可查看完整诊断上下文。",
      "events.nodeSelectAria": "选择诊断节点",
      "events.noNodeOption": "未指定节点",
      "events.dispositionAria": "按处置结果筛选",
      "events.dispositionAll": "全部处置",
      "events.dispositionDeny": "已拒绝 (429 / Deny)",
      "events.dispositionObserve": "仅观察 (Observe)",
      "events.searchPlaceholder": "按路径、站点、规则 ID 或原因筛选…",
      "events.searchAria": "筛选诊断事件",
      "events.colTime": "时间",
      "events.colNode": "节点",
      "events.colTarget": "站点与路径",
      "events.colRule": "规则 / 原因",
      "events.colDisposition": "处置",
      "events.colAction": "详情",
      "events.emptyTitle": "暂无限流诊断事件",
      "events.emptyDesc": "当前节点在筛选条件下没有触发速率限制记录，或宿主尚未上报事件。",
      "events.noNodeTitle": "请选择节点以查看诊断事件",
      "events.noNodeDesc": "诊断事件按节点局部采集。选择上方节点（或通过 URL 传入 agent_id）后即可查询。",
      "events.unavailableTitle": "诊断事件暂不可用",
      "events.unavailableDesc": "宿主事件列表暂未返回数据，请稍后重试刷新。",
      "filter.all": "全部",
      "mode.enforce": "拦截",
      "mode.observe": "观察",
      "mode.inherit": "跟随默认",
      "phase.applied": "已生效",
      "phase.pending": "同步中",
      "phase.failed": "同步失败",
      "disposition.deny": "已拒绝",
      "disposition.observe": "仅观察",
      "disposition.allow": "放行",
      "saveBar.synced": "配置已与服务端同步",
      "saveBar.dirty": "草稿有未保存修改，点击「保存配置」后立即持久化生效",
      "saveBar.invalid": "存在无效参数，请先修正标红字段再保存",
      "saveBar.readonly": "当前为只读视图，无法提交配置更改",
      "toast.saved": "速率限制配置已保存。",
      "toast.discarded": "已放弃未保存的修改。",
      "toast.resetDone": "已恢复默认速率限制配置。",
      "toast.presetApplied": "已将「{name}」预设填入草稿，点击保存生效。",
      "toast.copied": "已复制规范 JSON 到剪贴板。",
      "toast.copyFailed": "复制失败，请手动选中复制。",
      "reset.title": "恢复默认速率限制配置？",
      "reset.desc": "此操作会立即向控制面提交默认参数并覆盖当前持久化配置，未保存草稿也会被重置。",
      "reset.willRestore": "将恢复为以下默认参数（标准 Web 预设）：",
      "reset.confirm": "确认恢复默认",
      "reset.rowStatus": "全局开关",
      "reset.rowMaxKeys": "单节点最大键数",
      "reset.rowHttpSource": "HTTP 单源限速",
      "reset.rowHttpGlobal": "HTTP 规则总限速",
      "reset.rowL4Source": "L4 单源限速",
      "reset.bucketValue": "{rate} · 突发 {burst}（{ns} ns）",
      "reset.globalValue": "{status}（{rate} · 突发 {burst}）",
      "eventDetail.title": "限流诊断事件详情",
      "eventDetail.closeAria": "关闭事件详情",
      "eventDetail.time": "发生时间",
      "eventDetail.node": "节点 ID",
      "eventDetail.site": "站点",
      "eventDetail.path": "请求路径",
      "eventDetail.rule": "规则 / 入口",
      "eventDetail.disposition": "处置动作",
      "eventDetail.reason": "触发原因",
      "eventDetail.code": "事件代码",
      "eventDetail.source": "来源地址",
      "eventDetail.generation": "配置代际",
      "eventDetail.digest": "事件摘要",
      "issue.notActive": "管理进程尚未激活",
      "issue.policyUnavailable": "策略状态暂不可用",
      "issue.entriesUnavailable": "入口列表暂不可用",
      "issue.eventsUnavailable": "诊断事件暂不可用",
      "issue.invalidEventFilter": "事件筛选参数无效",
      "issue.payloadTooLarge": "请求超过大小限制。",
      "issue.unavailable": "暂时无法管理速率限制。",
      "issue.denied": "无权管理速率限制。",
    },
    "en-US": {
      "page.title": "Rate Limit",
      "header.eyebrow": "Security / Traffic Admission",
      "header.title": "Rate Limit",
      "header.scopeBadge": "Per-Node Local Counters",
      "header.lede":
        "Bounded per-node GCRA admission control for HTTP requests and L4 new connections without cross-bucket quota burn on denial.",
      "action.refresh": "Refresh",
      "action.resetDefault": "Reset Defaults",
      "action.retry": "Reload",
      "action.recheckAuth": "Recheck Access",
      "action.save": "Save Configuration",
      "action.saving": "Saving...",
      "action.discard": "Discard Changes",
      "action.cancel": "Cancel",
      "action.close": "Close",
      "action.closeDialog": "Close dialog",
      "action.copyJson": "Copy JSON",
      "action.copied": "Copied",
      "action.applyPreset": "Apply Preset",
      "action.appliedPreset": "Active Match",
      "action.details": "Details",
      "loading.message": "Loading rate-limit configuration and posture...",
      "status.loading": "Connecting",
      "status.enabled": "Enabled",
      "status.disabled": "Disabled",
      "status.off": "Off",
      "status.on": "Active",
      "status.degraded": "Degraded",
      "status.readonly": "Read-only · Cannot save",
      "status.dirty": "Unsaved changes",
      "status.unavailable": "Unavailable",
      "status.denied": "Access Denied",
      "error.unavailableTitle": "Rate Limit Console Unavailable",
      "error.unavailableDesc":
        "The management service did not return a ready state. Check host connectivity and try again.",
      "error.deniedTitle": "Permission Denied",
      "error.deniedDesc":
        "Your account does not have permission to manage rate limits. Contact an administrator to grant access.",
      "error.network": "Network error while contacting the rate-limit management API.",
      "error.saveFailed": "Failed to save configuration: {message}",
      "error.resetFailed": "Failed to reset configuration: {message}",
      "error.diagnosticsFailed": "Failed to load diagnostics: {message}",
      "scope.title": "Per-Node Local Scope",
      "scope.desc":
        "Counters live strictly in each node's local fixed-capacity atomic state (no cluster-global quota claims). Disable or generation switches clear buckets deterministically; capacity exhaustion or monotonic clock regression fails closed.",
      "issues.title": "Some auxiliary telemetry is unavailable",
      "tabs.ariaLabel": "Rate limit workspace",
      "tabs.overview": "Overview & Presets",
      "tabs.limits": "Limits Config",
      "tabs.diagnostics": "Entries & Diagnostics",
      "overview.masterTitle": "Global Protection Switch",
      "overview.masterDesc":
        "Disabling immediately bypasses admission on bound entries and clears local node counters deterministically.",
      "overview.enableToggle": "Enable Rate Limiting",
      "overview.configureBtn": "Configure Limits",
      "overview.kpiAria": "Current rate-limit posture",
      "kpi.httpSource": "HTTP Per-Source",
      "kpi.httpGlobal": "HTTP Rule-Global",
      "kpi.l4Source": "L4 New Connections",
      "kpi.maxKeys": "Max Keys Per Node",
      "kpi.pausedHint": "Rate limiting disabled · Bypassing traffic",
      "kpi.burstHint": "Burst {burst} · Interval {interval}",
      "kpi.globalOffHint": "Off · Staged {rate} (burst {burst})",
      "kpi.l4Hint": "Burst {burst} · New TCP/UDP flows only",
      "kpi.maxKeysHint": "~{memory} state ceiling · Fail-closed",
      "presets.title": "Scenario Presets",
      "presets.desc":
        "Populate tuned defaults into the working draft with one click, then click Save Configuration to apply.",
      "preset.standard-web.title": "Standard Web",
      "preset.standard-web.desc":
        "Balanced default thresholds for general reverse-proxy sites with smooth burst headroom.",
      "preset.strict-api.title": "Strict API",
      "preset.strict-api.desc":
        "Enables atomic rule-global cap with tighter per-source and L4 budgets for public APIs.",
      "preset.high-throughput-media.title": "High-Throughput Media",
      "preset.high-throughput-media.desc":
        "Higher burst headroom and wider key table for segmented media streams and parallel fetches.",
      "preset.l4-guard.title": "L4 Guard",
      "preset.l4-guard.desc":
        "Tightens new TCP/UDP connection rates against flood bursts while keeping standard HTTP limits.",
      "preset.custom.title": "Preset {id}",
      "preset.custom.desc": "Recommended parameter bundle supplied by the control plane.",
      "preset.spec.httpSource": "HTTP Source",
      "preset.spec.httpGlobal": "HTTP Global",
      "preset.spec.l4Source": "L4 New Conn",
      "preset.spec.maxKeys": "Max Keys",
      "summary.title": "Active Limiters Summary",
      "summary.desc":
        "Compare human-readable throughput limits with canonical GCRA emission intervals (emission_interval_ns).",
      "summary.colLimiter": "Limiter",
      "summary.colStatus": "Status",
      "summary.colRate": "Effective Rate",
      "summary.colBurst": "Burst",
      "summary.colInterval": "Canonical Interval (ns)",
      "summary.colScope": "Admission Scope",
      "summary.scopeHttpSource": "Per trusted source address; returns HTTP 429 on exhaustion",
      "summary.scopeHttpGlobal": "Atomic dual-bucket check; denial consumes zero sibling quota",
      "summary.scopeL4Source": "Accounts only new TCP connections & UDP flows; active sessions bypass",
      "limits.capacityTitle": "Master Switch & Per-Node Key Capacity",
      "limits.capacityDesc":
        "Control master enablement and the fixed maximum bucket keys tracked per node (1 – 65,536).",
      "limits.maxKeysLabel": "Max Keys Per Node (max_keys)",
      "limits.maxKeysSliderAria": "Max keys per node slider",
      "limits.quickCapacityAria": "Quick key capacity presets",
      "limits.maxKeysHelp":
        "Range 1 – 65,536. Each active source + bucket occupies one slot; exhaustion fails closed for new keys.",
      "guidance.title": "Bounded Memory & Capacity Guidance",
      "guidance.tierTight": "Tight",
      "guidance.tierBalanced": "Balanced",
      "guidance.tierHigh": "High Capacity",
      "guidance.estMemory": "Est. Key Table",
      "guidance.wasmBudget": "WASM Memory Cap",
      "guidance.tightTip":
        "Below 512 keys may exhaust quickly under distributed bursts or scans and fail closed for new sources.",
      "guidance.balancedTip":
        "Recommended for most production nodes, balancing predictable low memory against source churn.",
      "guidance.highTip":
        "Supports large concurrent source sets while remaining strictly bounded within the 16 MiB WASM sandbox.",
      "limiter.httpSource.title": "HTTP Per-Source Limiter",
      "limiter.httpSource.desc":
        "Accounts HTTP requests per trusted client source address and rejects excess traffic with HTTP 429.",
      "limiter.httpSource.unitAria": "HTTP per-source rate unit",
      "limiter.httpGlobal.title": "HTTP Rule-Global Limiter",
      "limiter.httpGlobal.desc":
        "Optional shared cap per rule evaluated atomically with source buckets; denying either burns zero quota on the other.",
      "limiter.httpGlobal.toggle": "Enable Rule-Global",
      "limiter.httpGlobal.unitAria": "HTTP rule-global rate unit",
      "limiter.httpGlobal.burstHelp":
        "Parameters remain validated and saved while disabled so re-enabling is instant.",
      "limiter.l4Source.title": "L4 New-Connection Limiter",
      "limiter.l4Source.desc":
        "Accounts only new TCP connections and new UDP flows per source; established sessions bypass admission.",
      "limiter.l4Source.unitAria": "L4 source rate unit",
      "limiter.l4Source.burstHelp":
        "Maximum instantaneous new connections or flows allowed per source (1 – 1,000,000).",
      "field.rate": "Rate",
      "field.connRate": "Connection Rate",
      "field.burst": "Burst",
      "field.burstHelp": "Maximum requests permitted in an immediate burst (1 – 1,000,000).",
      "unit.reqSec": "req / sec",
      "unit.reqMin": "req / min",
      "unit.reqHour": "req / hour",
      "unit.connSec": "conn / sec",
      "unit.connMin": "conn / min",
      "unit.connHour": "conn / hour",
      "unit.ns": "Interval (ns)",
      "rate.reqSec": "{n} req/s",
      "rate.reqMin": "{n} req/min",
      "rate.reqHour": "{n} req/h",
      "rate.connSec": "{n} conn/s",
      "rate.connMin": "{n} conn/min",
      "rate.connHour": "{n} conn/h",
      "rate.perInterval": "1 per {interval}",
      "preview.canonicalLabel": "Canonical",
      "preview.meta": "Emission interval {interval} · Burst tolerance {window}",
      "preview.invalid": "Fix invalid fields above to compute a valid emission_interval_ns.",
      "validation.maxKeys": "max_keys must be an integer between {min} and {max}.",
      "validation.rate":
        "Enter a positive number whose emission_interval_ns falls within 1 to 3,600,000,000,000 ns.",
      "validation.nsInteger":
        "Nanosecond interval must be an integer between 1 and 3,600,000,000,000.",
      "validation.burst": "Burst must be an integer between {min} and {max}.",
      "json.summary": "Inspect Canonical JSON Payload (POST /api/config)",
      "json.desc":
        "Strict config.schema.json object with integer nanosecond emission_interval_ns values.",
      "entries.title": "Bound Entries",
      "entries.desc":
        "HTTP and L4 entries attached to the rate-limit policy stage and their synchronization state.",
      "entries.kindFilterAria": "Filter entries by protocol kind",
      "entries.searchPlaceholder": "Search by node, entry ID, or phase...",
      "entries.searchAria": "Search bound entries",
      "entries.colNode": "Node",
      "entries.colKind": "Kind",
      "entries.colId": "Entry ID",
      "entries.colMode": "Policy Mode",
      "entries.colPhase": "Apply Phase",
      "entries.colRevision": "Revision",
      "entries.emptyTitle": "No Bound Entries",
      "entries.emptyDesc":
        "No HTTP or L4 entries are attached to the rate-limit stage yet. Attach entries in host routing rules and refresh.",
      "entries.emptyFilteredTitle": "No Matching Entries",
      "entries.emptyFilteredDesc": "Try clearing your search query or switching the protocol filter.",
      "entries.unavailableTitle": "Bound Entries Unavailable",
      "entries.unavailableDesc":
        "The host did not expose policy.control entry listings. Editing and saving rate-limit config still works normally.",
      "events.title": "Recent Rate-Limit Diagnostics",
      "events.desc":
        "Inspect rate-limit denials and observations emitted by the selected node. Click any row for full diagnostic context.",
      "events.nodeSelectAria": "Select diagnostics node",
      "events.noNodeOption": "No node selected",
      "events.dispositionAria": "Filter events by disposition",
      "events.dispositionAll": "All dispositions",
      "events.dispositionDeny": "Denied (429 / Deny)",
      "events.dispositionObserve": "Observed only",
      "events.searchPlaceholder": "Filter by path, site, rule ID, or reason...",
      "events.searchAria": "Filter diagnostic events",
      "events.colTime": "Time",
      "events.colNode": "Node",
      "events.colTarget": "Site & Path",
      "events.colRule": "Rule / Reason",
      "events.colDisposition": "Disposition",
      "events.colAction": "Details",
      "events.emptyTitle": "No Rate-Limit Events",
      "events.emptyDesc":
        "No rate-limit diagnostic events matched the current node and filters.",
      "events.noNodeTitle": "Select a Node for Diagnostics",
      "events.noNodeDesc":
        "Diagnostic events are collected per node. Choose a node above (or open with ?agent_id=...) to query events.",
      "events.unavailableTitle": "Diagnostics Unavailable",
      "events.unavailableDesc": "Host event telemetry is temporarily unavailable. Try refreshing later.",
      "filter.all": "All",
      "mode.enforce": "Enforce",
      "mode.observe": "Observe",
      "mode.inherit": "Default",
      "phase.applied": "Applied",
      "phase.pending": "Pending",
      "phase.failed": "Failed",
      "disposition.deny": "Denied",
      "disposition.observe": "Observed",
      "disposition.allow": "Allowed",
      "saveBar.synced": "Configuration synced with control plane",
      "saveBar.dirty": "Unsaved draft changes. Click Save Configuration to persist.",
      "saveBar.invalid": "Fix highlighted validation errors before saving.",
      "saveBar.readonly": "Read-only session; configuration changes cannot be persisted.",
      "toast.saved": "Rate-limit configuration saved.",
      "toast.discarded": "Draft changes discarded.",
      "toast.resetDone": "Default rate-limit configuration restored.",
      "toast.presetApplied": 'Preset "{name}" loaded into draft. Click Save to apply.',
      "toast.copied": "Canonical JSON copied to clipboard.",
      "toast.copyFailed": "Copy failed; select the JSON block manually.",
      "reset.title": "Reset Rate-Limit Defaults?",
      "reset.desc":
        "This immediately submits default settings to the control plane, overwriting persisted configuration and unsaved draft changes.",
      "reset.willRestore": "The following defaults (Standard Web preset) will be restored:",
      "reset.confirm": "Confirm Reset",
      "reset.rowStatus": "Master Switch",
      "reset.rowMaxKeys": "Max Keys Per Node",
      "reset.rowHttpSource": "HTTP Per-Source",
      "reset.rowHttpGlobal": "HTTP Rule-Global",
      "reset.rowL4Source": "L4 New Connections",
      "reset.bucketValue": "{rate} · Burst {burst} ({ns} ns)",
      "reset.globalValue": "{status} ({rate} · Burst {burst})",
      "eventDetail.title": "Diagnostic Event Details",
      "eventDetail.closeAria": "Close event details",
      "eventDetail.time": "Timestamp",
      "eventDetail.node": "Node ID",
      "eventDetail.site": "Site",
      "eventDetail.path": "Path",
      "eventDetail.rule": "Rule / Entry",
      "eventDetail.disposition": "Disposition",
      "eventDetail.reason": "Reason",
      "eventDetail.code": "Event Code",
      "eventDetail.source": "Source Address",
      "eventDetail.generation": "Generation",
      "eventDetail.digest": "Digest",
      "issue.notActive": "Management controller is not active yet",
      "issue.policyUnavailable": "Policy status is temporarily unavailable",
      "issue.entriesUnavailable": "Bound entries list is temporarily unavailable",
      "issue.eventsUnavailable": "Diagnostic events are temporarily unavailable",
      "issue.invalidEventFilter": "Invalid event filter parameters",
      "issue.payloadTooLarge": "Request payload exceeds size limit.",
      "issue.unavailable": "Rate-limit management is temporarily unavailable.",
      "issue.denied": "Permission denied for rate-limit management.",
    },
  };

  const SERVER_MESSAGE_MAP = {
    "管理进程尚未激活": "issue.notActive",
    "策略状态暂不可用": "issue.policyUnavailable",
    "入口列表暂不可用": "issue.entriesUnavailable",
    "诊断事件暂不可用": "issue.eventsUnavailable",
    "事件筛选参数无效": "issue.invalidEventFilter",
    "请求超过大小限制。": "issue.payloadTooLarge",
    "暂时无法管理速率限制。": "issue.unavailable",
    "无权管理速率限制。": "issue.denied",
  };

  if (window.NREUI && window.NREUI.i18n) {
    window.NREUI.i18n.register(MESSAGES);
    window.NREUI.i18n.registerPhrases({
      exact: {
        "管理进程尚未激活": MESSAGES["en-US"]["issue.notActive"],
        "策略状态暂不可用": MESSAGES["en-US"]["issue.policyUnavailable"],
        "入口列表暂不可用": MESSAGES["en-US"]["issue.entriesUnavailable"],
        "诊断事件暂不可用": MESSAGES["en-US"]["issue.eventsUnavailable"],
        "事件筛选参数无效": MESSAGES["en-US"]["issue.invalidEventFilter"],
        "请求超过大小限制。": MESSAGES["en-US"]["issue.payloadTooLarge"],
        "暂时无法管理速率限制。": MESSAGES["en-US"]["issue.unavailable"],
        "无权管理速率限制。": MESSAGES["en-US"]["issue.denied"],
      },
    });
  }

  function t(key, params) {
    if (window.NREUI && window.NREUI.i18n) {
      return window.NREUI.i18n.t(key, params);
    }
    const fallback = MESSAGES["zh-CN"][key] || key;
    if (!params) return fallback;
    return fallback.replace(/\{([a-zA-Z0-9_.-]+)\}/g, (match, name) =>
      Object.prototype.hasOwnProperty.call(params, name) ? String(params[name]) : match
    );
  }

  function currentLocale() {
    return window.NREUI && window.NREUI.i18n ? window.NREUI.i18n.getLocale() : "zh-CN";
  }

  function translateServerText(raw) {
    const text = String(raw || "").trim();
    if (!text) return "";
    const mappedKey = SERVER_MESSAGE_MAP[text];
    if (mappedKey) return t(mappedKey);
    if (window.NREUI && window.NREUI.i18n && window.NREUI.i18n.isEn()) {
      return window.NREUI.i18n.translatePhrase(text);
    }
    return text;
  }

  function cloneConfig(cfg) {
    const src = cfg || DEFAULT_CONFIG;
    return {
      enabled: Boolean(src.enabled),
      max_keys: Number(src.max_keys) || DEFAULT_CONFIG.max_keys,
      http: {
        source: {
          emission_interval_ns:
            Number(src.http && src.http.source && src.http.source.emission_interval_ns) ||
            DEFAULT_CONFIG.http.source.emission_interval_ns,
          burst:
            Number(src.http && src.http.source && src.http.source.burst) ||
            DEFAULT_CONFIG.http.source.burst,
        },
        global: {
          enabled: Boolean(src.http && src.http.global && src.http.global.enabled),
          emission_interval_ns:
            Number(src.http && src.http.global && src.http.global.emission_interval_ns) ||
            DEFAULT_CONFIG.http.global.emission_interval_ns,
          burst:
            Number(src.http && src.http.global && src.http.global.burst) ||
            DEFAULT_CONFIG.http.global.burst,
        },
      },
      l4: {
        source: {
          emission_interval_ns:
            Number(src.l4 && src.l4.source && src.l4.source.emission_interval_ns) ||
            DEFAULT_CONFIG.l4.source.emission_interval_ns,
          burst:
            Number(src.l4 && src.l4.source && src.l4.source.burst) ||
            DEFAULT_CONFIG.l4.source.burst,
        },
      },
    };
  }

  function configsEqual(a, b) {
    if (!a || !b) return false;
    return (
      a.enabled === b.enabled &&
      a.max_keys === b.max_keys &&
      a.http.source.emission_interval_ns === b.http.source.emission_interval_ns &&
      a.http.source.burst === b.http.source.burst &&
      a.http.global.enabled === b.http.global.enabled &&
      a.http.global.emission_interval_ns === b.http.global.emission_interval_ns &&
      a.http.global.burst === b.http.global.burst &&
      a.l4.source.emission_interval_ns === b.l4.source.emission_interval_ns &&
      a.l4.source.burst === b.l4.source.burst
    );
  }

  function nsToHuman(ns) {
    const n = Number(ns);
    if (!Number.isFinite(n) || n < MIN_INTERVAL_NS) return { value: 1, unit: "ns" };
    if (n <= NS_PER_SEC && NS_PER_SEC % n === 0) {
      return { value: NS_PER_SEC / n, unit: "sec" };
    }
    if (n <= NS_PER_MIN && NS_PER_MIN % n === 0) {
      return { value: NS_PER_MIN / n, unit: "min" };
    }
    if (n <= NS_PER_HOUR && NS_PER_HOUR % n === 0) {
      return { value: NS_PER_HOUR / n, unit: "hour" };
    }
    return { value: Math.round(n), unit: "ns" };
  }

  function nsToUnitDisplay(ns, unit) {
    const n = Number(ns);
    if (!Number.isFinite(n) || n < MIN_INTERVAL_NS) return "";
    if (unit === "ns") return String(Math.round(n));
    const base = unit === "sec" ? NS_PER_SEC : unit === "min" ? NS_PER_MIN : NS_PER_HOUR;
    const raw = base / n;
    if (Math.abs(raw - Math.round(raw)) < 1e-9) return String(Math.round(raw));
    return String(Number(raw.toFixed(4)));
  }

  function humanToNs(rawValue, unit) {
    const text = String(rawValue == null ? "" : rawValue).trim();
    if (!text) return null;
    const num = Number(text);
    if (!Number.isFinite(num) || num <= 0) return null;
    let ns;
    if (unit === "ns") {
      if (!Number.isInteger(num)) return null;
      ns = num;
    } else if (unit === "sec") {
      ns = Math.round(NS_PER_SEC / num);
    } else if (unit === "min") {
      ns = Math.round(NS_PER_MIN / num);
    } else if (unit === "hour") {
      ns = Math.round(NS_PER_HOUR / num);
    } else {
      return null;
    }
    if (!Number.isFinite(ns) || ns < MIN_INTERVAL_NS || ns > MAX_INTERVAL_NS) return null;
    return ns;
  }

  function formatNumber(value, maxFrac = 0) {
    try {
      return new Intl.NumberFormat(currentLocale(), {
        maximumFractionDigits: maxFrac,
      }).format(value);
    } catch (_err) {
      return String(value);
    }
  }

  function formatDurationNs(ns) {
    const n = Number(ns);
    if (!Number.isFinite(n) || n <= 0) return "0 ns";
    if (n < NS_PER_US) return `${formatNumber(n)} ns`;
    if (n < NS_PER_MS) return `${formatNumber(n / NS_PER_US, 2)} µs`;
    if (n < NS_PER_SEC) return `${formatNumber(n / NS_PER_MS, 2)} ms`;
    if (n < NS_PER_MIN) return `${formatNumber(n / NS_PER_SEC, 2)} s`;
    if (n < NS_PER_HOUR) return `${formatNumber(n / NS_PER_MIN, 2)} min`;
    return `${formatNumber(n / NS_PER_HOUR, 2)} h`;
  }

  function formatRate(ns, isL4) {
    const human = nsToHuman(ns);
    if (human.unit === "sec") {
      return t(isL4 ? "rate.connSec" : "rate.reqSec", { n: formatNumber(human.value) });
    }
    if (human.unit === "min") {
      return t(isL4 ? "rate.connMin" : "rate.reqMin", { n: formatNumber(human.value) });
    }
    if (human.unit === "hour") {
      return t(isL4 ? "rate.connHour" : "rate.reqHour", { n: formatNumber(human.value) });
    }
    return t("rate.perInterval", { interval: formatDurationNs(ns) });
  }

  function formatMemoryBytes(bytes) {
    if (bytes < 1024) return `${formatNumber(bytes)} B`;
    if (bytes < 1024 * 1024) return `${formatNumber(bytes / 1024, 1)} KiB`;
    return `${formatNumber(bytes / (1024 * 1024), 2)} MiB`;
  }

  function formatTimestamp(iso) {
    if (!iso) return "—";
    const parsed = new Date(iso);
    if (Number.isNaN(parsed.getTime())) return String(iso);
    try {
      return new Intl.DateTimeFormat(currentLocale(), {
        dateStyle: "short",
        timeStyle: "medium",
      }).format(parsed);
    } catch (_err) {
      return parsed.toISOString();
    }
  }

  function presetTitle(id) {
    const key = `preset.${id}.title`;
    const translated = t(key);
    return translated === key ? t("preset.custom.title", { id }) : translated;
  }

  function presetDesc(id) {
    const key = `preset.${id}.desc`;
    const translated = t(key);
    return translated === key ? t("preset.custom.desc") : translated;
  }

  const initialQuery = new URLSearchParams(window.location.search);
  const initialAgent = (
    initialQuery.get("agent_id") ||
    initialQuery.get("node_id") ||
    ""
  ).trim();

  const state = {
    activeTab: "overview",
    saved: cloneConfig(DEFAULT_CONFIG),
    draft: cloneConfig(DEFAULT_CONFIG),
    presets: FALLBACK_PRESETS.map((item) => ({ id: item.id, config: cloneConfig(item.config) })),
    policy: null,
    entries: [],
    entriesAvailable: false,
    entriesLoaded: false,
    events: [],
    eventsAvailable: false,
    eventsLoaded: false,
    policyIssues: [],
    diagnosticsIssues: [],
    access: { can_read: true, can_write: true },
    agents: [],
    selectedNode: initialAgent,
    entryKindFilter: "",
    entryQuery: "",
    eventDisposition: "",
    eventQuery: "",
    units: {
      httpSource: "sec",
      httpGlobal: "sec",
      l4Source: "sec",
    },
    validation: {
      maxKeys: true,
      httpSourceRate: true,
      httpSourceBurst: true,
      httpGlobalRate: true,
      httpGlobalBurst: true,
      l4SourceRate: true,
      l4SourceBurst: true,
    },
    saving: false,
    resetting: false,
    loadController: null,
    diagController: null,
  };

  const el = {
    app: document.getElementById("rl-app"),
    headerPosture: document.getElementById("header-posture"),
    refreshBtn: document.getElementById("refresh-btn"),
    resetBtn: document.getElementById("reset-btn"),
    loading: document.getElementById("app-loading"),
    unavailable: document.getElementById("app-unavailable"),
    unavailableDetail: document.getElementById("app-unavailable-detail"),
    retryLoad: document.getElementById("retry-load"),
    denied: document.getElementById("app-denied"),
    retryAuth: document.getElementById("retry-auth"),
    workspace: document.getElementById("workspace"),
    issuesBanner: document.getElementById("issues-banner"),
    issuesList: document.getElementById("issues-list"),
    readonlyBadge: document.getElementById("readonly-badge"),
    dirtyBadge: document.getElementById("dirty-badge"),
    tabs: Array.from(document.querySelectorAll('[role="tab"][data-tab]')),
    tabDiagCount: document.getElementById("tab-diag-count"),
    views: {
      overview: document.getElementById("view-overview"),
      limits: document.getElementById("view-limits"),
      diagnostics: document.getElementById("view-diagnostics"),
    },
    cfgEnabledOverview: document.getElementById("cfg-enabled-overview"),
    masterStatusBadge: document.getElementById("master-status-badge"),
    gotoLimitsBtn: document.getElementById("goto-limits-btn"),
    kpiHttpSource: document.getElementById("kpi-http-source"),
    kpiHttpSourceVal: document.getElementById("kpi-http-source-value"),
    kpiHttpSourceHint: document.getElementById("kpi-http-source-hint"),
    kpiHttpGlobal: document.getElementById("kpi-http-global"),
    kpiHttpGlobalVal: document.getElementById("kpi-http-global-value"),
    kpiHttpGlobalHint: document.getElementById("kpi-http-global-hint"),
    kpiL4Source: document.getElementById("kpi-l4-source"),
    kpiL4SourceVal: document.getElementById("kpi-l4-source-value"),
    kpiL4SourceHint: document.getElementById("kpi-l4-source-hint"),
    kpiMaxKeys: document.getElementById("kpi-max-keys"),
    kpiMaxKeysVal: document.getElementById("kpi-max-keys-value"),
    kpiMaxKeysHint: document.getElementById("kpi-max-keys-hint"),
    presetGrid: document.getElementById("preset-grid"),
    summaryBody: document.getElementById("overview-summary-body"),
    cfgEnabled: document.getElementById("cfg-enabled"),
    cfgMaxKeys: document.getElementById("cfg-max-keys"),
    cfgMaxKeysRange: document.getElementById("cfg-max-keys-range"),
    quickCapacityBtns: Array.from(document.querySelectorAll("[data-max-keys]")),
    capacityGuidance: document.getElementById("capacity-guidance"),
    cardHttpGlobal: document.getElementById("card-http-global"),
    httpSourceRate: document.getElementById("http-source-rate"),
    httpSourceUnit: document.getElementById("http-source-unit"),
    httpSourceBurst: document.getElementById("http-source-burst"),
    httpSourcePreview: document.getElementById("http-source-preview"),
    httpSourceNs: document.getElementById("http-source-ns"),
    httpSourceMeta: document.getElementById("http-source-meta"),
    httpGlobalEnabled: document.getElementById("http-global-enabled"),
    httpGlobalStatusBadge: document.getElementById("http-global-status-badge"),
    httpGlobalRate: document.getElementById("http-global-rate"),
    httpGlobalUnit: document.getElementById("http-global-unit"),
    httpGlobalBurst: document.getElementById("http-global-burst"),
    httpGlobalPreview: document.getElementById("http-global-preview"),
    httpGlobalNs: document.getElementById("http-global-ns"),
    httpGlobalMeta: document.getElementById("http-global-meta"),
    l4SourceRate: document.getElementById("l4-source-rate"),
    l4SourceUnit: document.getElementById("l4-source-unit"),
    l4SourceBurst: document.getElementById("l4-source-burst"),
    l4SourcePreview: document.getElementById("l4-source-preview"),
    l4SourceNs: document.getElementById("l4-source-ns"),
    l4SourceMeta: document.getElementById("l4-source-meta"),
    canonicalJsonPreview: document.getElementById("canonical-json-preview"),
    copyJsonBtn: document.getElementById("copy-json-btn"),
    entriesCountBadge: document.getElementById("entries-count-badge"),
    entryKindBtns: Array.from(document.querySelectorAll("[data-entry-kind]")),
    entrySearch: document.getElementById("entry-search"),
    entriesTableWrap: document.getElementById("entries-table-wrap"),
    entriesBody: document.getElementById("entries-body"),
    entriesEmpty: document.getElementById("entries-empty"),
    entriesEmptyTitle: document.getElementById("entries-empty-title"),
    entriesEmptyDesc: document.getElementById("entries-empty-desc"),
    eventsCountBadge: document.getElementById("events-count-badge"),
    diagNodeSelect: document.getElementById("diag-node-select"),
    eventDisposition: document.getElementById("event-disposition"),
    eventSearch: document.getElementById("event-search"),
    eventsTableWrap: document.getElementById("events-table-wrap"),
    eventsBody: document.getElementById("events-body"),
    eventsEmpty: document.getElementById("events-empty"),
    eventsEmptyTitle: document.getElementById("events-empty-title"),
    eventsEmptyDesc: document.getElementById("events-empty-desc"),
    saveBar: document.getElementById("save-bar"),
    saveBarStatus: document.getElementById("save-bar-status"),
    discardBtn: document.getElementById("discard-btn"),
    saveBtn: document.getElementById("save-btn"),
    resetDialog: document.getElementById("reset-dialog"),
    resetDialogX: document.getElementById("reset-dialog-x"),
    resetSummaryList: document.getElementById("reset-summary-list"),
    resetCancel: document.getElementById("reset-cancel"),
    resetConfirm: document.getElementById("reset-confirm"),
    eventDialog: document.getElementById("event-dialog"),
    eventDialogSubtitle: document.getElementById("event-dialog-subtitle"),
    eventDetailBody: document.getElementById("event-detail-body"),
    eventDialogClose: document.getElementById("event-dialog-close"),
    eventDialogDone: document.getElementById("event-dialog-done"),
  };

  function isDirty() {
    return !configsEqual(state.draft, state.saved);
  }

  function isFormValid() {
    return Object.values(state.validation).every(Boolean);
  }

  function allIssues() {
    const merged = [];
    const seen = new Set();
    for (const item of [...state.policyIssues, ...state.diagnosticsIssues]) {
      const text = String(item || "").trim();
      if (!text || seen.has(text)) continue;
      seen.add(text);
      merged.push(text);
    }
    return merged;
  }

  function syncWritableControls() {
    const readonly = !state.access.can_write;
    const controls = [
      el.cfgEnabledOverview,
      el.cfgEnabled,
      el.cfgMaxKeys,
      el.cfgMaxKeysRange,
      el.httpSourceRate,
      el.httpSourceUnit,
      el.httpSourceBurst,
      el.httpGlobalEnabled,
      el.httpGlobalRate,
      el.httpGlobalUnit,
      el.httpGlobalBurst,
      el.l4SourceRate,
      el.l4SourceUnit,
      el.l4SourceBurst,
      ...el.quickCapacityBtns,
    ];
    for (const ctrl of controls) {
      if (ctrl) ctrl.disabled = readonly;
    }
  }

  function setPageViewState(mode, detailMessage) {
    el.loading.hidden = mode !== "loading";
    el.unavailable.hidden = mode !== "unavailable";
    el.denied.hidden = mode !== "denied";
    el.workspace.hidden = mode !== "ready";
    el.app.dataset.state = mode;
    el.app.dataset.ready = mode === "loading" ? "false" : "true";

    if (mode === "unavailable") {
      if (detailMessage) {
        el.unavailableDetail.textContent = detailMessage;
        el.unavailableDetail.hidden = false;
      } else {
        el.unavailableDetail.textContent = "";
        el.unavailableDetail.hidden = true;
      }
      setHeaderBadge("status.unavailable", "ui-badge--danger");
    } else if (mode === "denied") {
      setHeaderBadge("status.denied", "ui-badge--danger");
    } else if (mode === "loading") {
      setHeaderBadge("status.loading", "ui-badge--info");
    }
    el.resetBtn.disabled = mode !== "ready" || !state.access.can_write || state.resetting;
  }

  function setHeaderBadge(textKey, variantClass) {
    el.headerPosture.className = `ui-badge ${variantClass}`;
    el.headerPosture.textContent = t(textKey);
  }

  function switchTab(tabName) {
    if (!el.views[tabName]) return;
    state.activeTab = tabName;
    el.app.dataset.activeTab = tabName;
    for (const tabBtn of el.tabs) {
      const selected = tabBtn.dataset.tab === tabName;
      tabBtn.setAttribute("aria-selected", selected ? "true" : "false");
      tabBtn.setAttribute("tabindex", selected ? "0" : "-1");
    }
    for (const [name, panel] of Object.entries(el.views)) {
      panel.hidden = name !== tabName;
    }
    renderSaveBar();
    if (tabName === "diagnostics" && (!state.entriesLoaded || !state.eventsLoaded)) {
      loadDiagnostics();
    }
  }

  function syncEditorInputsFromDraft() {
    const cfg = state.draft;
    el.cfgEnabledOverview.checked = cfg.enabled;
    el.cfgEnabled.checked = cfg.enabled;
    el.cfgMaxKeys.value = String(cfg.max_keys);
    el.cfgMaxKeysRange.value = String(cfg.max_keys);

    const hs = nsToHuman(cfg.http.source.emission_interval_ns);
    state.units.httpSource = hs.unit;
    el.httpSourceUnit.value = hs.unit;
    el.httpSourceRate.value = String(hs.value);
    el.httpSourceBurst.value = String(cfg.http.source.burst);

    const hg = nsToHuman(cfg.http.global.emission_interval_ns);
    state.units.httpGlobal = hg.unit;
    el.httpGlobalEnabled.checked = cfg.http.global.enabled;
    el.httpGlobalUnit.value = hg.unit;
    el.httpGlobalRate.value = String(hg.value);
    el.httpGlobalBurst.value = String(cfg.http.global.burst);

    const l4 = nsToHuman(cfg.l4.source.emission_interval_ns);
    state.units.l4Source = l4.unit;
    el.l4SourceUnit.value = l4.unit;
    el.l4SourceRate.value = String(l4.value);
    el.l4SourceBurst.value = String(cfg.l4.source.burst);

    clearAllFieldErrors();
  }

  function clearAllFieldErrors() {
    const fields = [
      el.cfgMaxKeys,
      el.httpSourceRate,
      el.httpSourceBurst,
      el.httpGlobalRate,
      el.httpGlobalBurst,
      el.l4SourceRate,
      el.l4SourceBurst,
    ];
    for (const input of fields) {
      if (window.NREUI && window.NREUI.clearFieldError) {
        window.NREUI.clearFieldError(input);
      } else {
        input.removeAttribute("aria-invalid");
      }
    }
    for (const key of Object.keys(state.validation)) {
      state.validation[key] = true;
    }
  }

  function setFieldValidity(input, valid, message) {
    if (!window.NREUI) return;
    if (valid) {
      window.NREUI.clearFieldError(input);
    } else {
      window.NREUI.fieldError(input, message);
    }
  }

  function validateMaxKeysInput() {
    if (!state.access.can_write) {
      syncEditorInputsFromDraft();
      return;
    }
    const raw = String(el.cfgMaxKeys.value || "").trim();
    const num = Number(raw);
    const valid = raw !== "" && Number.isInteger(num) && num >= MIN_MAX_KEYS && num <= MAX_MAX_KEYS;
    state.validation.maxKeys = valid;
    setFieldValidity(
      el.cfgMaxKeys,
      valid,
      t("validation.maxKeys", {
        min: formatNumber(MIN_MAX_KEYS),
        max: formatNumber(MAX_MAX_KEYS),
      })
    );
    if (valid) {
      state.draft.max_keys = num;
      el.cfgMaxKeysRange.value = String(num);
    }
    renderDerived();
  }

  function validateBucketInputs(bucketKey) {
    if (!state.access.can_write) {
      syncEditorInputsFromDraft();
      return;
    }
    const map = {
      httpSource: {
        rateInput: el.httpSourceRate,
        unitSelect: el.httpSourceUnit,
        burstInput: el.httpSourceBurst,
        rateFlag: "httpSourceRate",
        burstFlag: "httpSourceBurst",
        target: state.draft.http.source,
      },
      httpGlobal: {
        rateInput: el.httpGlobalRate,
        unitSelect: el.httpGlobalUnit,
        burstInput: el.httpGlobalBurst,
        rateFlag: "httpGlobalRate",
        burstFlag: "httpGlobalBurst",
        target: state.draft.http.global,
      },
      l4Source: {
        rateInput: el.l4SourceRate,
        unitSelect: el.l4SourceUnit,
        burstInput: el.l4SourceBurst,
        rateFlag: "l4SourceRate",
        burstFlag: "l4SourceBurst",
        target: state.draft.l4.source,
      },
    }[bucketKey];

    const unit = map.unitSelect.value;
    state.units[bucketKey] = unit;
    const ns = humanToNs(map.rateInput.value, unit);
    const rateValid = ns !== null;
    state.validation[map.rateFlag] = rateValid;
    setFieldValidity(
      map.rateInput,
      rateValid,
      unit === "ns" ? t("validation.nsInteger") : t("validation.rate")
    );
    if (rateValid) {
      map.target.emission_interval_ns = ns;
    }

    const rawBurst = String(map.burstInput.value || "").trim();
    const burstNum = Number(rawBurst);
    const burstValid =
      rawBurst !== "" && Number.isInteger(burstNum) && burstNum >= MIN_BURST && burstNum <= MAX_BURST;
    state.validation[map.burstFlag] = burstValid;
    setFieldValidity(
      map.burstInput,
      burstValid,
      t("validation.burst", {
        min: formatNumber(MIN_BURST),
        max: formatNumber(MAX_BURST),
      })
    );
    if (burstValid) {
      map.target.burst = burstNum;
    }

    renderDerived();
  }

  function renderHeaderAndBadges() {
    const enabled = state.draft.enabled;
    const issues = allIssues();
    const hasIssues = issues.length > 0;
    if (el.app.dataset.state === "ready") {
      if (!enabled) {
        setHeaderBadge("status.disabled", "ui-badge--warning");
      } else if (hasIssues) {
        setHeaderBadge("status.degraded", "ui-badge--warning");
      } else {
        setHeaderBadge("status.enabled", "ui-badge--success");
      }
    }

    el.masterStatusBadge.className = enabled
      ? "ui-badge ui-badge--success"
      : "ui-badge ui-badge--warning";
    el.masterStatusBadge.textContent = t(enabled ? "status.enabled" : "status.disabled");

    const globalOn = state.draft.http.global.enabled;
    el.httpGlobalStatusBadge.className = globalOn
      ? "ui-badge ui-badge--success"
      : "ui-badge";
    el.httpGlobalStatusBadge.textContent = t(globalOn ? "status.on" : "status.off");
    el.cardHttpGlobal.classList.toggle("is-muted", !globalOn);

    el.dirtyBadge.hidden = !isDirty();
    el.readonlyBadge.hidden = state.access.can_write;

    if (hasIssues) {
      el.issuesList.innerHTML = "";
      for (const issue of issues) {
        const li = document.createElement("li");
        li.textContent = translateServerText(issue);
        el.issuesList.appendChild(li);
      }
      el.issuesBanner.hidden = false;
    } else {
      el.issuesBanner.hidden = true;
    }
  }

  function renderKPIs() {
    const cfg = state.draft;
    const enabled = cfg.enabled;

    el.kpiHttpSource.dataset.tone = enabled ? "primary" : "";
    el.kpiHttpSourceVal.textContent = formatRate(cfg.http.source.emission_interval_ns, false);
    el.kpiHttpSourceHint.textContent = enabled
      ? t("kpi.burstHint", {
          burst: formatNumber(cfg.http.source.burst),
          interval: formatDurationNs(cfg.http.source.emission_interval_ns),
        })
      : t("kpi.pausedHint");

    const globalActive = enabled && cfg.http.global.enabled;
    el.kpiHttpGlobal.dataset.tone = globalActive ? "success" : "";
    el.kpiHttpGlobalVal.textContent = cfg.http.global.enabled
      ? formatRate(cfg.http.global.emission_interval_ns, false)
      : t("status.off");
    el.kpiHttpGlobalHint.textContent = cfg.http.global.enabled
      ? enabled
        ? t("kpi.burstHint", {
            burst: formatNumber(cfg.http.global.burst),
            interval: formatDurationNs(cfg.http.global.emission_interval_ns),
          })
        : t("kpi.pausedHint")
      : t("kpi.globalOffHint", {
          rate: formatRate(cfg.http.global.emission_interval_ns, false),
          burst: formatNumber(cfg.http.global.burst),
        });

    el.kpiL4Source.dataset.tone = enabled ? "primary" : "";
    el.kpiL4SourceVal.textContent = formatRate(cfg.l4.source.emission_interval_ns, true);
    el.kpiL4SourceHint.textContent = enabled
      ? t("kpi.l4Hint", { burst: formatNumber(cfg.l4.source.burst) })
      : t("kpi.pausedHint");

    el.kpiMaxKeys.dataset.tone = cfg.max_keys < 512 ? "warning" : "success";
    el.kpiMaxKeysVal.textContent = formatNumber(cfg.max_keys);
    el.kpiMaxKeysHint.textContent = t("kpi.maxKeysHint", {
      memory: formatMemoryBytes(cfg.max_keys * ESTIMATED_BYTES_PER_KEY),
    });
  }

  function renderPresets() {
    el.presetGrid.innerHTML = "";
    for (const preset of state.presets) {
      const matched = configsEqual(state.draft, preset.config);
      const card = document.createElement("article");
      card.className = `rl-preset-card${matched ? " is-active" : ""}`;
      card.dataset.presetCard = preset.id;

      const top = document.createElement("div");
      top.className = "rl-preset-card__top";
      const copy = document.createElement("div");
      const title = document.createElement("h3");
      title.className = "rl-preset-card__title";
      title.textContent = presetTitle(preset.id);
      const desc = document.createElement("p");
      desc.className = "rl-preset-card__desc";
      desc.textContent = presetDesc(preset.id);
      copy.append(title, desc);
      top.appendChild(copy);

      if (matched) {
        const badge = document.createElement("span");
        badge.className = "ui-badge ui-badge--success";
        badge.textContent = t("action.appliedPreset");
        top.appendChild(badge);
      }

      const specs = document.createElement("div");
      specs.className = "rl-preset-card__specs";
      const rows = [
        [
          t("preset.spec.httpSource"),
          `${formatRate(preset.config.http.source.emission_interval_ns, false)} · ${formatNumber(preset.config.http.source.burst)}`,
        ],
        [
          t("preset.spec.httpGlobal"),
          preset.config.http.global.enabled
            ? `${formatRate(preset.config.http.global.emission_interval_ns, false)} · ${formatNumber(preset.config.http.global.burst)}`
            : t("status.off"),
        ],
        [
          t("preset.spec.l4Source"),
          `${formatRate(preset.config.l4.source.emission_interval_ns, true)} · ${formatNumber(preset.config.l4.source.burst)}`,
        ],
        [t("preset.spec.maxKeys"), formatNumber(preset.config.max_keys)],
      ];
      for (const [label, value] of rows) {
        const item = document.createElement("div");
        item.className = "rl-preset-spec";
        const l = document.createElement("span");
        l.className = "rl-preset-spec__label";
        l.textContent = label;
        const v = document.createElement("span");
        v.className = "rl-preset-spec__value";
        v.textContent = value;
        item.append(l, v);
        specs.appendChild(item);
      }

      const foot = document.createElement("div");
      foot.className = "rl-preset-card__foot";
      const btn = document.createElement("button");
      btn.type = "button";
      btn.className = "ui-btn ui-btn--secondary ui-btn--sm";
      btn.dataset.presetId = preset.id;
      btn.disabled = !state.access.can_write;
      btn.textContent = t("action.applyPreset");
      btn.addEventListener("click", () => applyPreset(preset));
      foot.appendChild(btn);

      card.append(top, specs, foot);
      el.presetGrid.appendChild(card);
    }
  }

  function renderOverviewSummaryTable() {
    const cfg = state.draft;
    const rows = [
      {
        name: t("limiter.httpSource.title"),
        active: cfg.enabled,
        statusKey: cfg.enabled ? "status.enabled" : "status.disabled",
        statusClass: cfg.enabled ? "ui-badge--success" : "ui-badge--warning",
        rate: formatRate(cfg.http.source.emission_interval_ns, false),
        burst: formatNumber(cfg.http.source.burst),
        ns: formatNumber(cfg.http.source.emission_interval_ns),
        scope: t("summary.scopeHttpSource"),
      },
      {
        name: t("limiter.httpGlobal.title"),
        active: cfg.enabled && cfg.http.global.enabled,
        statusKey: !cfg.http.global.enabled
          ? "status.off"
          : cfg.enabled
            ? "status.enabled"
            : "status.disabled",
        statusClass: !cfg.http.global.enabled
          ? ""
          : cfg.enabled
            ? "ui-badge--success"
            : "ui-badge--warning",
        rate: formatRate(cfg.http.global.emission_interval_ns, false),
        burst: formatNumber(cfg.http.global.burst),
        ns: formatNumber(cfg.http.global.emission_interval_ns),
        scope: t("summary.scopeHttpGlobal"),
      },
      {
        name: t("limiter.l4Source.title"),
        active: cfg.enabled,
        statusKey: cfg.enabled ? "status.enabled" : "status.disabled",
        statusClass: cfg.enabled ? "ui-badge--success" : "ui-badge--warning",
        rate: formatRate(cfg.l4.source.emission_interval_ns, true),
        burst: formatNumber(cfg.l4.source.burst),
        ns: formatNumber(cfg.l4.source.emission_interval_ns),
        scope: t("summary.scopeL4Source"),
      },
    ];

    el.summaryBody.innerHTML = "";
    for (const row of rows) {
      const tr = document.createElement("tr");

      const tdName = document.createElement("td");
      tdName.textContent = row.name;

      const tdStatus = document.createElement("td");
      const badge = document.createElement("span");
      badge.className = `ui-badge ${row.statusClass}`.trim();
      badge.textContent = t(row.statusKey);
      tdStatus.appendChild(badge);

      const tdRate = document.createElement("td");
      tdRate.textContent = row.rate;

      const tdBurst = document.createElement("td");
      tdBurst.className = "ui-table__num";
      tdBurst.textContent = row.burst;

      const tdNs = document.createElement("td");
      tdNs.className = "ui-table__mono ui-table__num";
      tdNs.textContent = row.ns;

      const tdScope = document.createElement("td");
      tdScope.textContent = row.scope;

      tr.append(tdName, tdStatus, tdRate, tdBurst, tdNs, tdScope);
      el.summaryBody.appendChild(tr);
    }
  }

  function renderCapacityGuidance() {
    const keys = state.draft.max_keys;
    let tierKey = "guidance.tierBalanced";
    let tierClass = "ui-badge--success";
    let tipKey = "guidance.balancedTip";
    if (keys < 512) {
      tierKey = "guidance.tierTight";
      tierClass = "ui-badge--warning";
      tipKey = "guidance.tightTip";
    } else if (keys >= 16_384) {
      tierKey = "guidance.tierHigh";
      tierClass = "ui-badge--info";
      tipKey = "guidance.highTip";
    }

    el.capacityGuidance.innerHTML = "";
    const head = document.createElement("div");
    head.className = "rl-guidance-box__head";
    const title = document.createElement("span");
    title.className = "rl-guidance-box__title";
    title.textContent = t("guidance.title");
    const badge = document.createElement("span");
    badge.className = `ui-badge ${tierClass}`;
    badge.textContent = t(tierKey);
    head.append(title, badge);

    const stats = document.createElement("div");
    stats.className = "rl-guidance-box__stats";
    const pairs = [
      [t("guidance.estMemory"), formatMemoryBytes(keys * ESTIMATED_BYTES_PER_KEY)],
      [t("guidance.wasmBudget"), "16 MiB"],
    ];
    for (const [label, value] of pairs) {
      const box = document.createElement("div");
      box.className = "rl-guidance-stat";
      const l = document.createElement("span");
      l.className = "rl-guidance-stat__label";
      l.textContent = label;
      const v = document.createElement("span");
      v.className = "rl-guidance-stat__value";
      v.textContent = value;
      box.append(l, v);
      stats.appendChild(box);
    }

    const tip = document.createElement("p");
    tip.style.margin = "0";
    tip.textContent = t(tipKey);

    el.capacityGuidance.append(head, stats, tip);
  }

  function renderCanonicalPreviews() {
    const pairs = [
      {
        valid: state.validation.httpSourceRate && state.validation.httpSourceBurst,
        box: el.httpSourcePreview,
        nsNode: el.httpSourceNs,
        metaNode: el.httpSourceMeta,
        spec: state.draft.http.source,
      },
      {
        valid: state.validation.httpGlobalRate && state.validation.httpGlobalBurst,
        box: el.httpGlobalPreview,
        nsNode: el.httpGlobalNs,
        metaNode: el.httpGlobalMeta,
        spec: state.draft.http.global,
      },
      {
        valid: state.validation.l4SourceRate && state.validation.l4SourceBurst,
        box: el.l4SourcePreview,
        nsNode: el.l4SourceNs,
        metaNode: el.l4SourceMeta,
        spec: state.draft.l4.source,
      },
    ];

    for (const item of pairs) {
      item.box.classList.toggle("is-invalid", !item.valid);
      if (!item.valid) {
        item.nsNode.textContent = "—";
        item.metaNode.textContent = t("preview.invalid");
        continue;
      }
      const ns = item.spec.emission_interval_ns;
      const burst = item.spec.burst;
      const toleranceNs = burst > 1 ? (burst - 1) * ns : ns;
      item.nsNode.textContent = `${ns} ns`;
      item.metaNode.textContent = t("preview.meta", {
        interval: formatDurationNs(ns),
        window: formatDurationNs(toleranceNs),
      });
    }

    el.canonicalJsonPreview.textContent = JSON.stringify(state.draft, null, 2);
  }

  function renderSaveBar() {
    syncWritableControls();

    const dirty = isDirty();
    const valid = isFormValid();
    const canWrite = state.access.can_write;

    el.saveBar.hidden = state.activeTab === "diagnostics" && !dirty && valid;
    el.saveBar.classList.toggle("is-dirty", dirty && valid);
    el.saveBar.classList.toggle("is-invalid", !valid);

    if (!canWrite) {
      el.saveBarStatus.textContent = t("saveBar.readonly");
    } else if (!valid) {
      el.saveBarStatus.textContent = t("saveBar.invalid");
    } else if (dirty) {
      el.saveBarStatus.textContent = t("saveBar.dirty");
    } else {
      el.saveBarStatus.textContent = t("saveBar.synced");
    }

    el.discardBtn.disabled = !dirty || state.saving || !canWrite;
    el.saveBtn.disabled = !dirty || !valid || state.saving || !canWrite;
    el.saveBtn.textContent = state.saving ? t("action.saving") : t("action.save");
    el.resetBtn.disabled =
      el.app.dataset.state !== "ready" || !canWrite || state.resetting || state.saving;
  }

  function renderResetDialogSummary() {
    el.resetSummaryList.innerHTML = "";
    const rows = [
      [t("reset.rowStatus"), t("status.enabled")],
      [t("reset.rowMaxKeys"), formatNumber(DEFAULT_CONFIG.max_keys)],
      [
        t("reset.rowHttpSource"),
        t("reset.bucketValue", {
          rate: formatRate(DEFAULT_CONFIG.http.source.emission_interval_ns, false),
          burst: formatNumber(DEFAULT_CONFIG.http.source.burst),
          ns: DEFAULT_CONFIG.http.source.emission_interval_ns,
        }),
      ],
      [
        t("reset.rowHttpGlobal"),
        t("reset.globalValue", {
          status: t("status.off"),
          rate: formatRate(DEFAULT_CONFIG.http.global.emission_interval_ns, false),
          burst: formatNumber(DEFAULT_CONFIG.http.global.burst),
        }),
      ],
      [
        t("reset.rowL4Source"),
        t("reset.bucketValue", {
          rate: formatRate(DEFAULT_CONFIG.l4.source.emission_interval_ns, true),
          burst: formatNumber(DEFAULT_CONFIG.l4.source.burst),
          ns: DEFAULT_CONFIG.l4.source.emission_interval_ns,
        }),
      ],
    ];
    for (const [label, value] of rows) {
      const dt = document.createElement("dt");
      dt.textContent = label;
      const dd = document.createElement("dd");
      dd.textContent = value;
      el.resetSummaryList.append(dt, dd);
    }
  }

  function renderNodeSelectOptions() {
    const known = new Map();
    for (const agent of state.agents) {
      if (agent && agent.id) {
        known.set(agent.id, agent.name ? `${agent.name} (${agent.id})` : agent.id);
      }
    }
    for (const snap of state.entries) {
      const nodeId = snap && snap.entry && snap.entry.node_id;
      if (nodeId && !known.has(nodeId)) {
        known.set(nodeId, nodeId);
      }
    }
    if (state.selectedNode && !known.has(state.selectedNode)) {
      known.set(state.selectedNode, state.selectedNode);
    }

    el.diagNodeSelect.innerHTML = "";
    const emptyOpt = document.createElement("option");
    emptyOpt.value = "";
    emptyOpt.textContent = t("events.noNodeOption");
    el.diagNodeSelect.appendChild(emptyOpt);

    for (const [id, label] of known.entries()) {
      const opt = document.createElement("option");
      opt.value = id;
      opt.textContent = label;
      el.diagNodeSelect.appendChild(opt);
    }
    el.diagNodeSelect.value = state.selectedNode || "";
  }

  function formatModeLabel(settings) {
    const mode =
      (settings && (settings.entry_mode || settings.default_mode)) || "";
    if (mode === "enforce") return { text: t("mode.enforce"), cls: "ui-badge--success" };
    if (mode === "observe") return { text: t("mode.observe"), cls: "ui-badge--info" };
    return { text: t("mode.inherit"), cls: "" };
  }

  function formatPhaseLabel(node) {
    const phase = (node && node.phase) || "";
    if (phase === "applied") return { text: t("phase.applied"), cls: "ui-badge--success" };
    if (phase === "failed") return { text: t("phase.failed"), cls: "ui-badge--danger" };
    if (phase) return { text: t("phase.pending"), cls: "ui-badge--warning" };
    return { text: "—", cls: "" };
  }

  function renderEntries() {
    const query = state.entryQuery.trim().toLowerCase();
    const kindFilter = state.entryKindFilter;
    const filtered = state.entries.filter((snap) => {
      const entry = (snap && snap.entry) || {};
      const kind = String(entry.kind || "").toLowerCase();
      if (kindFilter && kind !== kindFilter) return false;
      if (!query) return true;
      const hay = [
        entry.node_id,
        entry.kind,
        entry.id,
        snap && snap.node && snap.node.phase,
      ]
        .filter(Boolean)
        .join(" ")
        .toLowerCase();
      return hay.includes(query);
    });

    el.entriesCountBadge.textContent = formatNumber(filtered.length);

    if (!state.entriesAvailable && state.entriesLoaded && state.entries.length === 0) {
      el.entriesTableWrap.hidden = true;
      el.entriesEmpty.hidden = false;
      el.entriesEmptyTitle.textContent = t("entries.unavailableTitle");
      el.entriesEmptyDesc.textContent = t("entries.unavailableDesc");
      return;
    }

    if (filtered.length === 0) {
      el.entriesTableWrap.hidden = true;
      el.entriesEmpty.hidden = false;
      const hasFilter = Boolean(query || kindFilter);
      el.entriesEmptyTitle.textContent = t(
        hasFilter ? "entries.emptyFilteredTitle" : "entries.emptyTitle"
      );
      el.entriesEmptyDesc.textContent = t(
        hasFilter ? "entries.emptyFilteredDesc" : "entries.emptyDesc"
      );
      return;
    }

    el.entriesEmpty.hidden = true;
    el.entriesTableWrap.hidden = false;
    el.entriesBody.innerHTML = "";

    for (const snap of filtered) {
      const entry = snap.entry || {};
      const tr = document.createElement("tr");

      const tdNode = document.createElement("td");
      tdNode.className = "ui-table__mono";
      tdNode.textContent = entry.node_id || "—";

      const tdKind = document.createElement("td");
      const kindBadge = document.createElement("span");
      const kindUpper = String(entry.kind || "http").toUpperCase();
      kindBadge.className = `ui-badge ui-badge--plain ${
        kindUpper === "HTTP" ? "ui-badge--info" : "ui-badge--warning"
      }`;
      kindBadge.textContent = kindUpper;
      tdKind.appendChild(kindBadge);

      const tdId = document.createElement("td");
      tdId.className = "ui-table__mono";
      tdId.textContent = entry.id || "—";

      const tdMode = document.createElement("td");
      const modeInfo = formatModeLabel(snap.desired && snap.desired.settings);
      const modeBadge = document.createElement("span");
      modeBadge.className = `ui-badge ${modeInfo.cls}`.trim();
      modeBadge.textContent = modeInfo.text;
      tdMode.appendChild(modeBadge);

      const tdPhase = document.createElement("td");
      const phaseInfo = formatPhaseLabel(snap.node);
      if (phaseInfo.cls) {
        const phaseBadge = document.createElement("span");
        phaseBadge.className = `ui-badge ${phaseInfo.cls}`;
        phaseBadge.textContent = phaseInfo.text;
        tdPhase.appendChild(phaseBadge);
      } else {
        tdPhase.textContent = phaseInfo.text;
      }

      const tdRev = document.createElement("td");
      tdRev.className = "ui-table__mono ui-table__num";
      const rev = snap.desired && snap.desired.version ? snap.desired.version.revision : null;
      tdRev.textContent = rev != null ? `r${rev}` : "—";

      tr.append(tdNode, tdKind, tdId, tdMode, tdPhase, tdRev);
      el.entriesBody.appendChild(tr);
    }
  }

  function formatDispositionBadge(ev) {
    const raw = String(ev.disposition || ev.action || "").toLowerCase();
    if (raw === "deny" || raw === "reject" || raw === "block") {
      return { text: t("disposition.deny"), cls: "ui-badge--danger" };
    }
    if (raw === "observe") {
      return { text: t("disposition.observe"), cls: "ui-badge--warning" };
    }
    return { text: raw || t("disposition.allow"), cls: "ui-badge--info" };
  }

  function renderEvents() {
    const query = state.eventQuery.trim().toLowerCase();
    const disp = state.eventDisposition.trim().toLowerCase();

    const filtered = state.events.filter((ev) => {
      const evDisp = String(ev.disposition || ev.action || "").toLowerCase();
      if (disp && evDisp !== disp) return false;
      if (!query) return true;
      const hay = [
        ev.site,
        ev.path,
        ev.rule_id,
        ev.reason,
        ev.code,
        ev.agent_id,
        ev.context && ev.context.source_address,
        ev.context && ev.context.entry_id,
      ]
        .filter(Boolean)
        .join(" ")
        .toLowerCase();
      return hay.includes(query);
    });

    el.eventsCountBadge.textContent = formatNumber(filtered.length);

    const totalDiagCount = state.entries.length + state.events.length;
    el.tabDiagCount.textContent = formatNumber(totalDiagCount);
    el.tabDiagCount.hidden = totalDiagCount === 0;

    if (!state.selectedNode && filtered.length === 0) {
      el.eventsTableWrap.hidden = true;
      el.eventsEmpty.hidden = false;
      el.eventsEmptyTitle.textContent = t("events.noNodeTitle");
      el.eventsEmptyDesc.textContent = t("events.noNodeDesc");
      return;
    }

    if (!state.eventsAvailable && state.eventsLoaded && filtered.length === 0) {
      el.eventsTableWrap.hidden = true;
      el.eventsEmpty.hidden = false;
      el.eventsEmptyTitle.textContent = t("events.unavailableTitle");
      el.eventsEmptyDesc.textContent = t("events.unavailableDesc");
      return;
    }

    if (filtered.length === 0) {
      el.eventsTableWrap.hidden = true;
      el.eventsEmpty.hidden = false;
      el.eventsEmptyTitle.textContent = t("events.emptyTitle");
      el.eventsEmptyDesc.textContent = t("events.emptyDesc");
      return;
    }

    el.eventsEmpty.hidden = true;
    el.eventsTableWrap.hidden = false;
    el.eventsBody.innerHTML = "";

    for (const ev of filtered) {
      const tr = document.createElement("tr");

      const tdTime = document.createElement("td");
      tdTime.className = "ui-table__mono";
      tdTime.textContent = formatTimestamp(ev.created_at);

      const tdNode = document.createElement("td");
      tdNode.className = "ui-table__mono";
      tdNode.textContent = ev.agent_id || (ev.context && ev.context.node_id) || "—";

      const tdTarget = document.createElement("td");
      const targetStack = document.createElement("div");
      targetStack.className = "rl-cell-stack";
      const siteNode = document.createElement("span");
      siteNode.className = "rl-cell-primary";
      siteNode.textContent = ev.site || "—";
      const pathNode = document.createElement("span");
      pathNode.className = "rl-cell-secondary ui-mono";
      pathNode.textContent = ev.path || "—";
      targetStack.append(siteNode, pathNode);
      tdTarget.appendChild(targetStack);

      const tdRule = document.createElement("td");
      const ruleStack = document.createElement("div");
      ruleStack.className = "rl-cell-stack";
      const ruleNode = document.createElement("span");
      ruleNode.className = "rl-cell-primary ui-mono";
      ruleNode.textContent = ev.rule_id || (ev.context && ev.context.entry_id) || ev.code || "—";
      const reasonNode = document.createElement("span");
      reasonNode.className = "rl-cell-secondary";
      reasonNode.textContent = ev.reason || (ev.context && ev.context.reason) || "—";
      ruleStack.append(ruleNode, reasonNode);
      tdRule.appendChild(ruleStack);

      const tdDisp = document.createElement("td");
      const dInfo = formatDispositionBadge(ev);
      const badge = document.createElement("span");
      badge.className = `ui-badge ${dInfo.cls}`;
      badge.textContent = dInfo.text;
      tdDisp.appendChild(badge);

      const tdAction = document.createElement("td");
      tdAction.className = "ui-table__num";
      const btn = document.createElement("button");
      btn.type = "button";
      btn.className = "ui-btn ui-btn--secondary ui-btn--sm";
      btn.textContent = t("action.details");
      btn.addEventListener("click", () => openEventDetail(ev));
      tdAction.appendChild(btn);

      tr.append(tdTime, tdNode, tdTarget, tdRule, tdDisp, tdAction);
      el.eventsBody.appendChild(tr);
    }
  }

  function openEventDetail(ev) {
    el.eventDialogSubtitle.textContent = [
      ev.code || ev.rule_id || "",
      formatTimestamp(ev.created_at),
    ]
      .filter(Boolean)
      .join(" · ");

    const ctx = ev.context || {};
    const rows = [
      [t("eventDetail.time"), formatTimestamp(ev.created_at)],
      [t("eventDetail.node"), ev.agent_id || ctx.node_id || "—"],
      [t("eventDetail.site"), ev.site || "—"],
      [t("eventDetail.path"), ev.path || "—"],
      [t("eventDetail.rule"), ev.rule_id || ctx.entry_id || "—"],
      [t("eventDetail.disposition"), formatDispositionBadge(ev).text],
      [t("eventDetail.reason"), ev.reason || ctx.reason || "—"],
      [t("eventDetail.code"), ev.code || "—"],
      [t("eventDetail.source"), ctx.source_address || "—"],
      [t("eventDetail.generation"), ctx.generation || "—"],
      [t("eventDetail.digest"), ev.digest || "—"],
    ];

    el.eventDetailBody.innerHTML = "";
    for (const [label, value] of rows) {
      const dt = document.createElement("dt");
      dt.textContent = label;
      const dd = document.createElement("dd");
      dd.textContent = String(value);
      el.eventDetailBody.append(dt, dd);
    }

    if (window.NREUI && window.NREUI.openDialog) {
      window.NREUI.openDialog(el.eventDialog);
    } else if (el.eventDialog.showModal) {
      el.eventDialog.showModal();
    }
  }

  function renderDerived() {
    renderHeaderAndBadges();
    renderKPIs();
    renderPresets();
    renderOverviewSummaryTable();
    renderCapacityGuidance();
    renderCanonicalPreviews();
    renderSaveBar();
  }

  function renderAll() {
    if (window.NREUI && window.NREUI.i18n) {
      window.NREUI.i18n.apply(document);
    }
    renderDerived();
    renderResetDialogSummary();
    renderNodeSelectOptions();
    renderEntries();
    renderEvents();
  }

  function applyPreset(preset) {
    if (!state.access.can_write) return;
    state.draft = cloneConfig(preset.config);
    syncEditorInputsFromDraft();
    renderDerived();
    if (window.NREUI && window.NREUI.toast) {
      window.NREUI.toast(t("toast.presetApplied", { name: presetTitle(preset.id) }), "success");
    }
  }

  const DIAGNOSTICS_ISSUE_SET = new Set([
    "入口列表暂不可用",
    "诊断事件暂不可用",
    "事件筛选参数无效",
  ]);

  function applyStatePayload(
    data,
    { updateDraft = true, mergeDiagnostics = false, includesPolicy = true } = {}
  ) {
    if (data.access && typeof data.access === "object") {
      state.access = {
        can_read: data.access.can_read !== false,
        can_write: data.access.can_write !== false,
      };
    }
    if (Array.isArray(data.presets) && data.presets.length > 0) {
      state.presets = data.presets.map((item) => ({
        id: String(item.id || ""),
        config: cloneConfig(item.config),
      }));
    }
    if (data.policy !== undefined) {
      state.policy = data.policy || null;
    }
    if (Array.isArray(data.issues)) {
      if (includesPolicy && !mergeDiagnostics) {
        state.policyIssues = data.issues.slice();
      } else if (!includesPolicy && mergeDiagnostics) {
        state.diagnosticsIssues = data.issues.slice();
      } else if (includesPolicy && mergeDiagnostics) {
        state.policyIssues = data.issues.filter((item) => !DIAGNOSTICS_ISSUE_SET.has(item));
        state.diagnosticsIssues = data.issues.filter((item) => DIAGNOSTICS_ISSUE_SET.has(item));
      }
    }
    if (data.config && updateDraft) {
      const next = cloneConfig(data.config);
      state.saved = cloneConfig(next);
      state.draft = cloneConfig(next);
      syncEditorInputsFromDraft();
    }
    if (mergeDiagnostics || data.entries_available || (Array.isArray(data.entries) && data.entries.length > 0)) {
      state.entries = Array.isArray(data.entries) ? data.entries.slice() : [];
      state.entriesAvailable = Boolean(data.entries_available);
      state.entriesLoaded = true;
      if (!state.selectedNode && state.entries.length > 0) {
        const firstNode = state.entries.find((item) => item && item.entry && item.entry.node_id);
        if (firstNode) {
          state.selectedNode = firstNode.entry.node_id;
        }
      }
    }
    if (mergeDiagnostics || data.events_available || (Array.isArray(data.events) && data.events.length > 0)) {
      state.events = Array.isArray(data.events) ? data.events.slice() : [];
      state.eventsAvailable = Boolean(data.events_available);
      state.eventsLoaded = true;
    }
  }

  async function tryDiscoverAgents() {
    try {
      const resp = await fetch("/panel-api/agents", { credentials: "same-origin" });
      if (!resp.ok) return;
      const body = await resp.json();
      if (body && Array.isArray(body.agents)) {
        const prevNode = state.selectedNode;
        state.agents = body.agents;
        if (!state.selectedNode && state.agents.length > 0 && state.agents[0].id) {
          state.selectedNode = state.agents[0].id;
        }
        renderNodeSelectOptions();
        if (!prevNode && state.selectedNode && state.activeTab === "diagnostics") {
          loadDiagnostics();
        }
      }
    } catch (_err) {
      /* Optional host panel endpoint; ignore when absent. */
    }
  }

  async function loadInitialState({ preserveDraft = false } = {}) {
    if (state.loadController) {
      state.loadController.abort();
    }
    const controller = new AbortController();
    state.loadController = controller;

    if (el.app.dataset.state !== "ready") {
      setPageViewState("loading");
    }
    if (window.NREUI && window.NREUI.setBusy) {
      window.NREUI.setBusy(el.refreshBtn, true);
    }

    try {
      const params = new URLSearchParams();
      if (state.activeTab !== "diagnostics") {
        params.set("include_entries", "false");
        params.set("include_events", "false");
      } else {
        params.set("include_entries", "true");
        params.set("include_events", "true");
        if (state.eventDisposition) params.set("disposition", state.eventDisposition);
        const queryPath = state.eventQuery.trim();
        if (queryPath.startsWith("/")) params.set("path", queryPath);
        params.set("limit", "100");
      }
      if (state.selectedNode) {
        params.set("agent_id", state.selectedNode);
      }

      const response = await fetch(`api/state?${params.toString()}`, {
        credentials: "same-origin",
        signal: controller.signal,
      });

      let data = null;
      try {
        data = await response.json();
      } catch (_err) {
        data = null;
      }

      if (response.status === 403) {
        setPageViewState("denied");
        return;
      }
      if (!response.ok || !data || !data.ready) {
        const msg = data && data.error ? translateServerText(data.error) : "";
        setPageViewState("unavailable", msg);
        return;
      }

      applyStatePayload(data, {
        updateDraft: !preserveDraft || !isDirty(),
        mergeDiagnostics: state.activeTab === "diagnostics",
        includesPolicy: true,
      });
      setPageViewState("ready");
      renderAll();
    } catch (error) {
      if (error && error.name === "AbortError") return;
      setPageViewState("unavailable", t("error.network"));
    } finally {
      if (state.loadController === controller) {
        state.loadController = null;
        if (!state.diagController && window.NREUI && window.NREUI.setBusy) {
          window.NREUI.setBusy(el.refreshBtn, false);
        }
      }
    }
  }

  async function loadDiagnostics() {
    if (state.diagController) {
      state.diagController.abort();
    }
    const controller = new AbortController();
    state.diagController = controller;
    if (window.NREUI && window.NREUI.setBusy) {
      window.NREUI.setBusy(el.refreshBtn, true);
    }

    const markDiagnosticsUnavailable = (msg) => {
      state.entries = [];
      state.entriesAvailable = false;
      state.entriesLoaded = true;
      state.events = [];
      state.eventsAvailable = false;
      state.eventsLoaded = true;
      state.diagnosticsIssues = [msg];
      renderEntries();
      renderEvents();
      renderHeaderAndBadges();
      if (window.NREUI && window.NREUI.toast) {
        window.NREUI.toast(t("error.diagnosticsFailed", { message: msg }), "danger");
      }
    };

    try {
      const params = new URLSearchParams({
        include_policy: "false",
        include_entries: "true",
        include_events: "true",
        limit: "100",
      });
      if (state.selectedNode) {
        params.set("agent_id", state.selectedNode);
      }
      if (state.eventDisposition) {
        params.set("disposition", state.eventDisposition);
      }
      const queryPath = state.eventQuery.trim();
      if (queryPath.startsWith("/")) {
        params.set("path", queryPath);
      }

      const response = await fetch(`api/state?${params.toString()}`, {
        credentials: "same-origin",
        signal: controller.signal,
      });
      let data = null;
      try {
        data = await response.json();
      } catch (_err) {
        data = null;
      }

      if (response.status === 403) {
        setPageViewState("denied");
        return;
      }
      if (!response.ok || !data || !data.ready) {
        const msg = translateServerText((data && data.error) || `HTTP ${response.status}`);
        markDiagnosticsUnavailable(msg);
        return;
      }

      const prevNode = state.selectedNode;
      applyStatePayload(data, {
        updateDraft: false,
        mergeDiagnostics: true,
        includesPolicy: false,
      });
      renderNodeSelectOptions();
      renderEntries();
      renderEvents();
      renderHeaderAndBadges();
      renderSaveBar();

      // If entries discovered a node when none was selected, immediately fetch events for it.
      if (!prevNode && state.selectedNode && !state.eventsAvailable) {
        loadDiagnostics();
      }
    } catch (error) {
      if (error && error.name === "AbortError") return;
      markDiagnosticsUnavailable(t("error.network"));
    } finally {
      if (state.diagController === controller) {
        state.diagController = null;
        if (!state.loadController && window.NREUI && window.NREUI.setBusy) {
          window.NREUI.setBusy(el.refreshBtn, false);
        }
      }
    }
  }

  async function saveConfiguration() {
    if (state.saving || !state.access.can_write || !isDirty() || !isFormValid()) return;
    state.saving = true;
    renderSaveBar();
    try {
      const response = await fetch("api/config", {
        method: "POST",
        credentials: "same-origin",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(state.draft),
      });
      let data = null;
      try {
        data = await response.json();
      } catch (_err) {
        data = null;
      }
      if (!response.ok || !data || !data.ready) {
        const msg = translateServerText((data && data.error) || `HTTP ${response.status}`);
        if (window.NREUI && window.NREUI.toast) {
          window.NREUI.toast(t("error.saveFailed", { message: msg }), "danger");
        }
        return;
      }
      state.saved = cloneConfig(data.config || state.draft);
      state.draft = cloneConfig(state.saved);
      syncEditorInputsFromDraft();
      renderDerived();
      if (window.NREUI && window.NREUI.toast) {
        window.NREUI.toast(t("toast.saved"), "success");
      }
    } catch (_err) {
      if (window.NREUI && window.NREUI.toast) {
        window.NREUI.toast(t("error.saveFailed", { message: t("error.network") }), "danger");
      }
    } finally {
      state.saving = false;
      renderSaveBar();
    }
  }

  async function confirmResetDefaults() {
    if (state.resetting || !state.access.can_write) return;
    state.resetting = true;
    if (window.NREUI && window.NREUI.setBusy) {
      window.NREUI.setBusy(el.resetConfirm, true);
    }
    try {
      const response = await fetch("api/reset", {
        method: "POST",
        credentials: "same-origin",
        headers: { "Content-Type": "application/json" },
        body: "{}",
      });
      let data = null;
      try {
        data = await response.json();
      } catch (_err) {
        data = null;
      }
      if (!response.ok || !data || !data.ready) {
        const msg = translateServerText((data && data.error) || `HTTP ${response.status}`);
        if (window.NREUI && window.NREUI.toast) {
          window.NREUI.toast(t("error.resetFailed", { message: msg }), "danger");
        }
        return;
      }
      state.saved = cloneConfig(data.config || DEFAULT_CONFIG);
      state.draft = cloneConfig(state.saved);
      syncEditorInputsFromDraft();
      renderDerived();
      if (window.NREUI && window.NREUI.closeDialog) {
        window.NREUI.closeDialog(el.resetDialog);
      } else if (el.resetDialog.open) {
        el.resetDialog.close();
      }
      if (window.NREUI && window.NREUI.toast) {
        window.NREUI.toast(t("toast.resetDone"), "success");
      }
    } catch (_err) {
      if (window.NREUI && window.NREUI.toast) {
        window.NREUI.toast(t("error.resetFailed", { message: t("error.network") }), "danger");
      }
    } finally {
      state.resetting = false;
      if (window.NREUI && window.NREUI.setBusy) {
        window.NREUI.setBusy(el.resetConfirm, false);
      }
      renderSaveBar();
    }
  }

  function discardDraft() {
    if (!isDirty()) return;
    state.draft = cloneConfig(state.saved);
    syncEditorInputsFromDraft();
    renderDerived();
    if (window.NREUI && window.NREUI.toast) {
      window.NREUI.toast(t("toast.discarded"));
    }
  }

  function debounce(fn, waitMs) {
    let timer = null;
    return (...args) => {
      if (timer) clearTimeout(timer);
      timer = setTimeout(() => {
        timer = null;
        fn(...args);
      }, waitMs);
    };
  }

  function bindEvents() {
    for (const tabBtn of el.tabs) {
      tabBtn.addEventListener("click", () => switchTab(tabBtn.dataset.tab));
    }

    el.gotoLimitsBtn.addEventListener("click", () => {
      switchTab("limits");
      el.cfgMaxKeys.focus();
    });

    el.refreshBtn.addEventListener("click", () => {
      if (state.activeTab === "diagnostics") {
        loadDiagnostics();
      } else {
        loadInitialState({ preserveDraft: true });
      }
    });

    el.retryLoad.addEventListener("click", () => loadInitialState());
    el.retryAuth.addEventListener("click", () => loadInitialState());

    el.resetBtn.addEventListener("click", () => {
      renderResetDialogSummary();
      if (window.NREUI && window.NREUI.openDialog) {
        window.NREUI.openDialog(el.resetDialog);
      } else if (el.resetDialog.showModal) {
        el.resetDialog.showModal();
      }
    });

    const closeReset = () => {
      if (window.NREUI && window.NREUI.closeDialog) {
        window.NREUI.closeDialog(el.resetDialog);
      } else if (el.resetDialog.open) {
        el.resetDialog.close();
      }
    };
    el.resetCancel.addEventListener("click", closeReset);
    el.resetDialogX.addEventListener("click", closeReset);
    el.resetConfirm.addEventListener("click", confirmResetDefaults);

    const closeEventDialog = () => {
      if (window.NREUI && window.NREUI.closeDialog) {
        window.NREUI.closeDialog(el.eventDialog);
      } else if (el.eventDialog.open) {
        el.eventDialog.close();
      }
    };
    el.eventDialogClose.addEventListener("click", closeEventDialog);
    el.eventDialogDone.addEventListener("click", closeEventDialog);

    const syncEnabled = (checked) => {
      if (!state.access.can_write) {
        syncEditorInputsFromDraft();
        return;
      }
      state.draft.enabled = Boolean(checked);
      el.cfgEnabledOverview.checked = state.draft.enabled;
      el.cfgEnabled.checked = state.draft.enabled;
      renderDerived();
    };
    el.cfgEnabledOverview.addEventListener("change", () => syncEnabled(el.cfgEnabledOverview.checked));
    el.cfgEnabled.addEventListener("change", () => syncEnabled(el.cfgEnabled.checked));

    el.cfgMaxKeys.addEventListener("input", validateMaxKeysInput);
    el.cfgMaxKeysRange.addEventListener("input", () => {
      if (!state.access.can_write) {
        syncEditorInputsFromDraft();
        return;
      }
      el.cfgMaxKeys.value = el.cfgMaxKeysRange.value;
      validateMaxKeysInput();
    });
    for (const chip of el.quickCapacityBtns) {
      chip.addEventListener("click", () => {
        if (!state.access.can_write) return;
        el.cfgMaxKeys.value = chip.dataset.maxKeys;
        validateMaxKeysInput();
      });
    }

    const bindBucket = (bucketKey, rateInput, unitSelect, burstInput, specGetter) => {
      rateInput.addEventListener("input", () => validateBucketInputs(bucketKey));
      burstInput.addEventListener("input", () => validateBucketInputs(bucketKey));
      unitSelect.addEventListener("change", () => {
        if (!state.access.can_write) {
          syncEditorInputsFromDraft();
          return;
        }
        const nextUnit = unitSelect.value;
        const spec = specGetter();
        rateInput.value = nsToUnitDisplay(spec.emission_interval_ns, nextUnit);
        validateBucketInputs(bucketKey);
      });
    };

    bindBucket(
      "httpSource",
      el.httpSourceRate,
      el.httpSourceUnit,
      el.httpSourceBurst,
      () => state.draft.http.source
    );
    bindBucket(
      "httpGlobal",
      el.httpGlobalRate,
      el.httpGlobalUnit,
      el.httpGlobalBurst,
      () => state.draft.http.global
    );
    bindBucket(
      "l4Source",
      el.l4SourceRate,
      el.l4SourceUnit,
      el.l4SourceBurst,
      () => state.draft.l4.source
    );

    el.httpGlobalEnabled.addEventListener("change", () => {
      if (!state.access.can_write) {
        syncEditorInputsFromDraft();
        return;
      }
      state.draft.http.global.enabled = el.httpGlobalEnabled.checked;
      renderDerived();
    });

    el.copyJsonBtn.addEventListener("click", async () => {
      const ok =
        window.NREUI && window.NREUI.copyText
          ? await window.NREUI.copyText(el.canonicalJsonPreview.textContent)
          : false;
      if (window.NREUI && window.NREUI.toast) {
        window.NREUI.toast(t(ok ? "toast.copied" : "toast.copyFailed"), ok ? "success" : "warning");
      }
    });

    el.saveBtn.addEventListener("click", saveConfiguration);
    el.discardBtn.addEventListener("click", discardDraft);

    for (const btn of el.entryKindBtns) {
      btn.addEventListener("click", () => {
        state.entryKindFilter = btn.dataset.entryKind || "";
        for (const other of el.entryKindBtns) {
          const active = other === btn;
          other.classList.toggle("is-active", active);
          other.setAttribute("aria-pressed", active ? "true" : "false");
        }
        renderEntries();
      });
    }

    const onEntrySearch = debounce(() => {
      state.entryQuery = el.entrySearch.value || "";
      renderEntries();
    }, 150);
    el.entrySearch.addEventListener("input", onEntrySearch);

    el.diagNodeSelect.addEventListener("change", () => {
      state.selectedNode = el.diagNodeSelect.value || "";
      loadDiagnostics();
    });

    el.eventDisposition.addEventListener("change", () => {
      state.eventDisposition = el.eventDisposition.value || "";
      loadDiagnostics();
    });

    const onEventSearch = debounce(() => {
      state.eventQuery = el.eventSearch.value || "";
      renderEvents();
    }, 150);
    el.eventSearch.addEventListener("input", onEventSearch);

    document.addEventListener("keydown", (event) => {
      if ((event.ctrlKey || event.metaKey) && event.key.toLowerCase() === "s") {
        if (el.app.dataset.state === "ready" && isDirty() && isFormValid() && state.access.can_write) {
          event.preventDefault();
          saveConfiguration();
        }
      }
    });

    window.addEventListener("beforeunload", (event) => {
      if (state.access.can_write && isDirty()) {
        event.preventDefault();
        event.returnValue = "";
      }
    });

    if (window.NREUI && window.NREUI.i18n && window.NREUI.i18n.onChange) {
      window.NREUI.i18n.onChange(() => {
        if (el.app.dataset.state === "unavailable") {
          setHeaderBadge("status.unavailable", "ui-badge--danger");
        } else if (el.app.dataset.state === "denied") {
          setHeaderBadge("status.denied", "ui-badge--danger");
        } else if (el.app.dataset.state === "loading") {
          setHeaderBadge("status.loading", "ui-badge--info");
        }
        renderAll();
      });
    }
  }

  function init() {
    if (window.NREUI) {
      if (window.NREUI.initDialogs) window.NREUI.initDialogs();
      if (window.NREUI.initTabs) window.NREUI.initTabs(document);
      if (window.NREUI.i18n && window.NREUI.i18n.apply) {
        window.NREUI.i18n.apply(document);
      }
    }
    setHeaderBadge("status.loading", "ui-badge--info");
    bindEvents();
    tryDiscoverAgents();
    loadInitialState();
  }

  init();
})();
