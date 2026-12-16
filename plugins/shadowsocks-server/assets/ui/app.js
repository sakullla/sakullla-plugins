// 主题由 ui-kit.js 的 host 模式根据 localStorage.theme 解析，并写入 data-theme / data-theme-family。
if (window.NREUI && window.NREUI.i18n && typeof window.NREUI.i18n.registerPhrases === "function") {
  window.NREUI.i18n.registerPhrases({
    exact: {
      "Shadowsocks 服务": "Shadowsocks Service",
      "网络 / Shadowsocks": "Network / Shadowsocks",
      "在节点上开放 Shadowsocks 与 AnyTLS 端口并管理用户，一键复制链接或二维码；全局出站流量按数据集规则分流。": "Open Shadowsocks and AnyTLS listeners on nodes, manage users with one-click URI/QR sharing, and route outbound traffic globally with dataset rules.",
      "新增监听": "New Listener",
      "监听服务": "Listeners",
      "运行中 0 · 待生效 0": "0 running · 0 pending",
      "可用账号": "Active Accounts",
      "共 0 个账号": "0 accounts total",
      "协议分布": "Protocols",
      "全部监听已就绪": "All listeners ready",
      "全局出站策略": "Global Outbound Policy",
      "默认直连": "Default Direct",
      "0 条启用规则 · 所有节点共用": "0 enabled rules · Shared across nodes",
      "正在加载 Shadowsocks 服务…": "Loading Shadowsocks service...",
      "暂时无法管理 Shadowsocks 服务": "Shadowsocks service temporarily unavailable",
      "页面已打开，但还不能读取节点或监听。刷新页面，或确认宿主与 shadowsocks-server 插件状态。": "The page opened, but nodes or listeners could not be loaded. Refresh or verify host and shadowsocks-server status.",
      "无权管理 Shadowsocks 服务": "Access denied to Shadowsocks service",
      "当前操作人没有读取或改动 Shadowsocks 监听与路由的权限。请联系管理员授予对应权限。": "Your account does not have permission to view or modify Shadowsocks listeners or routing.",
      "还没有可操作的节点": "No manageable nodes yet",
      "请先到插件详情页部署执行面，再回到本页新增或改动监听。": "Deploy the execution plane on the plugin detail page first, then return here to manage listeners.",
      "监听与账号": "Listeners & Users",
      "数据集分流": "Dataset Routing",
      "单节点生效": "Per-Node Scope",
      "全局生效 · 所有节点共用": "Global · Shared Across Nodes",
      "监听是客户端入口，按当前节点独立管理。": "Listeners are client entry points managed independently per node.",
      "规则、上游与远程规则集对所有已部署节点同步生效。": "Rules, upstreams, and remote rulesets sync across all deployed nodes.",
      "当前节点": "Current Node",
      "筛选监听": "Filter listeners",
      "按名称、端口、协议或用户搜索…": "Search by name, port, protocol, or user...",
      "刷新": "Refresh",
      "刷新当前节点监听列表": "Refresh listeners for this node",
      "快捷筛选": "Quick filters",
      "全部": "All",
      "运行中": "Running",
      "未生效": "Pending",
      "对外地址": "Public Host",
      "未设置": "Not Set",
      "修改": "Edit",
      "连接地址": "Connection Host",
      "填写客户端连接的域名或公网 IP": "Enter public domain or IP for clients",
      "只改分享链接里的主机名，不改节点绑定端口。": "Changes only the hostname in share URIs, not the node's bound port.",
      "保存": "Save",
      "恢复自动": "Auto",
      "收起": "Collapse",
      "未选择节点": "No node selected",
      "请在上方节点选择器中选择一台在线节点，再管理或新增监听。": "Select an online node above to manage or add listeners.",
      "节点离线": "Node Offline",
      "该节点离线，不能新增或改动监听。可在上方切换其它在线节点，或前往「数据集分流」管理全局出站规则。": "This node is offline and listeners cannot be modified. Switch to another online node or manage global outbound rules under Dataset Routing.",
      "该节点暂时无法执行监听": "Node cannot run listeners right now",
      "该节点在线，但还不能执行 Shadowsocks。刷新本页，或检查该节点上的 shadowsocks-server 插件状态。": "This node is online but cannot execute Shadowsocks yet. Refresh or check shadowsocks-server status on the node.",
      "正在加载监听…": "Loading listeners...",
      "监听加载失败": "Failed to load listeners",
      "暂时无法读取监听列表。刷新页面，或稍后重试。": "Unable to fetch listeners. Refresh or retry later.",
      "重试": "Retry",
      "这台节点还没有监听": "No listeners on this node yet",
      "新增一个 Shadowsocks 或 AnyTLS 监听，保存后即可复制链接或展示二维码发给客户端。": "Create a Shadowsocks or AnyTLS listener to generate shareable URIs and QR codes for clients.",
      "没有匹配的监听，换个关键词或筛选条件试试。": "No matching listeners. Try another keyword or filter.",
      "清空筛选": "Clear Filters",
      "全局默认出口": "Global Default Outbound",
      "规则从上到下依次匹配域名或 IP，命中即执行对应动作；未命中的流量走默认出口。上游异常时不会回退直连。": "Rules match top-to-bottom by domain or IP; unmatched traffic uses the default outbound. Unhealthy upstreams fail closed without falling back to direct.",
      "刷新数据集": "Refresh Datasets",
      "重新拉取规则引用的数据集并应用到各节点": "Re-fetch referenced datasets and apply to all nodes",
      "导出": "Export",
      "下载分流配置 JSON，不含任何密钥": "Download routing config JSON (no secrets included)",
      "导入": "Import",
      "选择导出的 JSON 文件整体替换当前分流配置": "Import exported JSON to replace current routing config",
      "默认动作": "Default Action",
      "直连 (Direct)": "Direct",
      "拒绝 (Reject)": "Reject",
      "转发至指定上游": "Forward to Upstream",
      "转发至指定上游（先添加上游）": "Forward to Upstream (add upstream first)",
      "默认上游": "Default Upstream",
      "保存默认路由": "Save Default Route",
      "协议与域名嗅探说明": "Protocol & domain sniffing notes",
      "仅 IP 目标的 TCP 可在拨号前用最多 16 KiB / 250 ms 识别 HTTP Host 或明文 TLS SNI；UDP、ECH、HTTP/2 和无法识别的流量按 IP/默认规则处理，原目标与字节不变。": "IP-targeted TCP connections sniff up to 16 KiB / 250 ms for HTTP Host or plaintext TLS SNI before dialing; UDP, ECH, HTTP/2, and unidentified traffic follow IP/default rules unchanged.",
      "数据集分流加载失败": "Failed to load dataset routing",
      "暂时无法读取规则与上游。刷新页面，或稍后重试。": "Unable to load rules and upstreams. Refresh or retry later.",
      "分流工作区分类": "Routing workspace tabs",
      "分流规则": "Routing Rules",
      "上游节点": "Upstreams",
      "远程规则集": "Remote Rulesets",
      "拖动行或点击上下箭头可调整优先级，开关可临时停用单条规则。": "Drag rows or click arrows to reorder priority; toggle switches to pause individual rules.",
      "添加规则": "Add Rule",
      "快捷模板": "Quick Presets",
      "快捷规则模板": "Quick rule presets",
      "AI 服务走上游": "AI via Upstream",
      "国内域名直连": "CN Domains Direct",
      "国内 IP 直连": "CN IPs Direct",
      "广告域名拒绝": "Block Ad Domains",
      "私有网段拒绝": "Block Private CIDRs",
      "暂未配置分流规则": "No routing rules yet",
      "所有流量均按默认出口处理。点击上方快捷模板或「添加规则」，即可按 GeoSite / GeoIP 数据集分流。": "All traffic uses the default outbound. Pick a quick preset or click Add Rule to route by GeoSite/GeoIP datasets.",
      "规则顺序已调整（未保存）": "Rule order changed (unsaved)",
      "还原": "Revert",
      "保存顺序": "Save Order",
      "顺序": "Order",
      "启用": "Enable",
      "规则": "Rule",
      "匹配": "Match",
      "动作": "Action",
      "状态": "Status",
      "操作": "Actions",
      "供分流规则或默认路由调用的远端 Shadowsocks / AnyTLS 出口。": "Remote Shadowsocks / AnyTLS outbounds used by routing rules or default route.",
      "探测节点": "Probe Node",
      "选择用于探测上游的节点": "Select node for probing upstreams",
      "添加上游": "Add Upstream",
      "暂未添加上游节点": "No upstreams yet",
      "只需「直连」或「拒绝」分流时无需配置上游；需要链式转发时先添加上游。": "No upstreams needed for Direct/Reject routing; add an upstream for chained forwarding.",
      "标识": "ID",
      "地址": "Address",
      "加密与协议": "Cipher & Protocol",
      "状态与探测": "Status & Probe",
      "注册公开 HTTPS 数据集源后，可在分流规则中直接引用；下载与校验由 Host 完成。": "Register public HTTPS dataset sources to reference in routing rules; download and verification are handled by the host.",
      "注册规则集": "Register Ruleset",
      "暂无远程规则集": "No remote rulesets",
      "点击「注册规则集」填写公开 HTTPS 地址与检索方式后，即可在分流规则中引用。": "Click Register Ruleset with a public HTTPS URL and verification mode to use it in routing rules.",
      "规则集": "Ruleset",
      "检索": "Fetch Mode",
      "当前版本": "Current Version",
      "最近刷新": "Last Refreshed",
      "监听详情": "Listener Details",
      "关闭": "Close",
      "关闭监听详情": "Close listener details",
      "监听管理分类": "Listener tabs",
      "用户与分享": "Users & Sharing",
      "监听配置": "Listener Config",
      "全选": "Select All",
      "全选用户": "Select all users",
      "停用": "Disable",
      "删除": "Delete",
      "监听端口": "Listen Port",
      "修改端口后所有用户的分享链接都会变更，已有客户端需重新导入。": "Changing the port updates all user share links; existing clients must re-import.",
      "服务端证书": "Server Certificate",
      "留空则保存默认 Padding Scheme，同一监听的用户共用该填充策略。": "Leave blank to save the default Padding Scheme shared by all users on this listener.",
      "重置": "Reset",
      "保存监听配置": "Save Listener Config",
      "创建一个新的加密端口与首个客户端账号。": "Create a new encrypted listener port and its initial client account.",
      "显示名称": "Display Name",
      "例如 手机 / 笔记本 / alice（留空自动生成）": "e.g. phone / laptop / alice (auto-generated if blank)",
      "协议": "Protocol",
      "加密方式": "Cipher",
      "SS2022 · AES-128（推荐 · 支持多用户）": "SS2022 · AES-128 (Recommended · Multi-user)",
      "SS2022 · AES-256（支持多用户）": "SS2022 · AES-256 (Multi-user)",
      "AES-128-GCM（传统单用户）": "AES-128-GCM (Legacy Single-user)",
      "AES-256-GCM（传统单用户）": "AES-256-GCM (Legacy Single-user)",
      "监听端口（TCP + UDP）": "Listen Port (TCP + UDP)",
      "监听端口（仅 TCP）": "Listen Port (TCP only)",
      "自动分配空闲端口": "Auto-assign free port",
      "用户密码": "User Password",
      "留空自动生成": "Auto-generated if blank",
      "显示密码": "Show password",
      "隐藏密码": "Hide password",
      "AnyTLS 高级配置": "AnyTLS Advanced Settings",
      "同一监听的用户共用这段填充。留空或保持默认即保存 Default Padding Scheme。": "All users on this listener share this padding scheme. Leave blank or keep default to save Default Padding Scheme.",
      "自行填写密钥（可选）": "Custom Keys (Optional)",
      "留空则保存时自动生成高强度随机密钥。": "Leave blank to generate strong random keys automatically.",
      "用户密钥": "User Key",
      "自动生成": "Auto-generated",
      "服务端密钥 (Server PSK)": "Server Key (Server PSK)",
      "新端口自动生成": "Auto-generated for new port",
      "同一节点上端口不能重复。推荐使用 SS2022，支持在同端口下追加多个独立用户。": "Ports must be unique per node. SS2022 is recommended for multi-user support on one port.",
      "每个用户使用自己的密码连接。选择自签证书时，客户端需信任该证书。": "Each user connects with their own password. Self-signed certificates must be trusted by clients.",
      "取消": "Cancel",
      "保存并开启": "Save & Start",
      "追加用户": "Add User",
      "例如 手机 / 平板": "e.g. phone / tablet",
      "每个用户拥有独立密钥，名称会写入 ss:// 链接备注。留空则自动生成。": "Each user gets an independent key and display name in the ss:// URI remark. Leave blank to auto-generate.",
      "同一监听的用户需使用不同密码。名称会写入 anytls:// 链接备注，密码留空则自动生成。": "Users on the same listener need distinct passwords. Display name is written to the anytls:// URI remark.",
      "追加": "Add",
      "添加上游节点": "Add Upstream",
      "编辑上游节点": "Edit Upstream",
      "配置远端 Shadowsocks 或 AnyTLS 节点，供分流规则或默认路由转发使用。": "Configure a remote Shadowsocks or AnyTLS server for routing rules or default forwarding.",
      "修改上游节点地址、端口、加密方式或协议；连接密钥留空则沿用现有值。": "Edit upstream host, port, cipher, or protocol; leave password blank to keep the existing secret.",
      "粘贴 ss:// 或 anytls:// 链接导入（可选）": "Paste ss:// or anytls:// URI to import (Optional)",
      "ss://… 或 anytls://… 解析后自动切换协议并填充字段": "Paste ss://... or anytls://... to auto-fill protocol and fields",
      "上游标识 (ID)": "Upstream ID",
      "例如 hk-node 或 ai-upstream": "e.g. hk-node or ai-upstream",
      "服务器地址": "Server Address",
      "域名或 IP，例如 203.0.113.20": "Domain or IP, e.g. 203.0.113.20",
      "端口": "Port",
      "连接密钥 / 客户端密码": "Connection Key / Client Password",
      "填写远端节点的连接密码或 SS2022 完整密钥": "Enter remote password or full SS2022 key",
      "显示密钥": "Show key",
      "隐藏密钥": "Hide key",
      "不修改密钥则留空；填写新值会轮换连接密钥。": "Leave blank to keep existing key; entering a value rotates it.",
      "初始 Padding Scheme": "Initial Padding Scheme",
      "支持转发协议": "Supported Protocols",
      "TCP 流量": "TCP Traffic",
      "UDP 流量": "UDP Traffic",
      "测试连通性": "Test Connectivity",
      "保存上游": "Save Upstream",
      "添加分流规则": "Add Routing Rule",
      "编辑分流规则": "Edit Routing Rule",
      "选择数据集分类与命中后的处理动作，支持一键套用常见场景。": "Choose a dataset category and action, or apply a common preset.",
      "修改匹配条件或命中动作，保存后按原顺序生效。": "Update match criteria or action; rule keeps its priority order.",
      "场景快速填充": "Quick Presets",
      "AI 服务（非中国）": "AI Services (Non-CN)",
      "中国大陆域名": "Mainland CN Domains",
      "中国大陆 IP": "Mainland CN IPs",
      "广告域名拦截": "Block Ad Domains",
      "私有网段拦截": "Block Private CIDRs",
      "匹配类型": "Match Type",
      "域名集合 (GeoSite)": "Domain Set (GeoSite)",
      "国家代码 (GeoIP)": "Country Code (GeoIP)",
      "CIDR 网段 (GeoIP)": "CIDR List (GeoIP)",
      "地区分类": "Region Category",
      "数据源 ID": "Source ID",
      "例如 geosite 或 geoip": "e.g. geosite or geoip",
      "分类名称": "Category Name",
      "例如 category-ai、cn、private": "e.g. category-ai, cn, private",
      "附加属性（可选）": "Attribute (Optional)",
      "例如 !cn（排除中国大陆）": "e.g. !cn (exclude CN)",
      "命中动作": "Action",
      "拒绝连接 (Reject)": "Reject",
      "目标上游": "Target Upstream",
      "还没有上游节点。请先在「上游节点」中添加，或把命中动作改为直连 / 拒绝。": "No upstreams yet. Add one under Upstreams first, or switch the action to Direct / Reject.",
      "规则标识 (ID)": "Rule ID",
      "例如 ai-not-cn": "e.g. ai-not-cn",
      "按分类与动作自动生成，可改成更好记的名字。": "Auto-generated from category and action; customize if desired.",
      "保存规则": "Save Rule",
      "注册远程规则集": "Register Remote Ruleset",
      "登记公开 HTTPS 数据集源后，可在分流规则中引用；下载与校验由 Host 完成。": "Register a public HTTPS dataset source for routing rules; download and verification run on the host.",
      "规则集 ID": "Ruleset ID",
      "例如 community-rules": "e.g. community-rules",
      "名称（可选）": "Name (Optional)",
      "展示名称": "Display name",
      "格式": "Format",
      "检索方式": "Verification Mode",
      "滚动校验 (rolling-sha256)": "Rolling Checksum (rolling-sha256)",
      "固定版本 (pinned)": "Pinned Version (pinned)",
      "校验和 URL": "Checksum URL",
      "固定版本号": "Pinned Revision",
      "期望摘要": "Expected Digest",
      "刷新间隔（秒，0 为默认）": "Refresh Interval (seconds, 0 = default)",
      "仅支持公开 HTTPS 规则集；暂不支持需要登录凭据的地址，也不会存储任何凭据。": "Public HTTPS sources only; authenticated URLs are not supported and no credentials are stored.",
      "导入分流配置": "Import Routing Config",
      "选择导出的 JSON 文件，校验后整体替换当前规则、默认出口与上游；连接密钥不随文件携带。": "Select an exported JSON file to replace current rules, default outbound, and upstreams; secrets are not included in exports.",
      "配置文件": "Config File",
      "仅接受本页面导出的 JSON 文件；密钥需逐个上游补填或沿用同 ID 现有凭据。": "Accepts JSON exported from this page; enter keys for new upstreams or reuse existing secrets for matching IDs.",
      "导入并替换": "Import & Replace",
      "确认": "Confirm",
      "确定": "Confirm",
      "二维码": "QR Code",
      "分享链接": "Share URI",
      "客户端分享链接": "Client Share URI",
      "下载 PNG": "Download PNG",
      "复制 ss://": "Copy ss://",
      "复制 anytls://": "Copy anytls://",
      "服务概览": "Service overview",
      "前往数据集分流管理全局出站策略": "Go to Dataset Routing to manage global outbound policy",
      "功能分区": "Workspace sections",
      "节点与筛选工具栏": "Node & filter toolbar",
      "存在异常规则": "Has rule errors",
      "存在已停用上游": "Has disabled upstreams",
      "存在异常规则集": "Has ruleset errors",
      "域名": "Domain",
      "网段": "CIDR",
      "国家": "Country",
      "地区": "Region",
      "直连": "Direct",
      "拒绝": "Reject",
      "转发上游": "Upstream",
      "数据源不可用": "Dataset Unavailable",
      "上游不存在": "Upstream Missing",
      "上游已停用": "Upstream Disabled",
      "上游不可用": "Upstream Unavailable",
      "上游未开启 TCP": "TCP Disabled on Upstream",
      "上游未开启 UDP": "UDP Disabled on Upstream",
      "协议不支持": "Protocol Unsupported",
      "在线": "Online",
      "离线": "Offline",
      "异常": "Error",
      "等待中": "Pending",
      "可创建": "Ready",
      "不可用": "Unavailable",
      "搜索节点...": "Search nodes...",
      "搜索节点": "Search nodes",
      "排序:": "Sort:",
      "最近活跃": "Last Seen",
      "名称": "Name",
      "没有匹配的节点": "No matching nodes",
      "选择节点": "Select Node",
      "点击右上角新增监听": "Click New Listener above",
      "暂无客户端账号": "No client accounts",
      "待生效提醒": "Pending Listeners",
      "等待节点绑定端口或确认证书": "Waiting for node to bind port or confirm cert",
      "所有监听均已生效": "All listeners active",
      "支持 SS2022 与 AnyTLS": "Supports SS2022 & AnyTLS",
      "暂无用户": "No users",
      "仅 TCP": "TCP Only",
      "等待证书": "Awaiting Cert",
      "管理": "Manage",
      "编辑": "Edit",
      "测试": "Test",
      "重命名": "Rename",
      "轮换密钥": "Rotate Key",
      "删除用户": "Delete User",
      "已停用": "Disabled",
      "删除监听": "Delete Listener",
      "轮换 Server PSK": "Rotate Server PSK",
      "复制地址": "Copy Host",
      "协议类型": "Protocol",
      "证书域名": "Cert Domain",
      "传输协议": "Transport",
      "删除此监听": "Delete Listener",
      "规则就绪": "Ready",
      "上移": "Move Up",
      "下移": "Move Down",
      "在用": "In Use",
      "未被引用": "Unused",
      "默认出口": "Default Outbound",
      "固定版本": "Pinned",
      "滚动校验": "Rolling SHA-256",
      "被规则引用": "Referenced",
      "移除": "Remove",
      "已更新": "Updated",
      "已是最新": "Up to Date",
      "未刷新": "Not Refreshed",
      "版本未知": "Unknown Version",
      "无": "None",
      "未知": "Unknown",
      "探测可达": "Reachable",
      "不可达": "Unreachable",
      "测试失败": "Probe Failed",
      "已复制": "Copied",
      "已复制。": "Copied.",
      "手动指定": "Manual",
      "来自节点域名": "Node Domain",
      "来自节点 IPv4": "Node IPv4",
      "来自节点 IPv6": "Node IPv6",
      "放弃未保存的修改？": "Discard unsaved changes?",
      "关闭后本次填写的内容会丢失，且不能恢复。": "Closing will discard your unsaved inputs permanently.",
      "放弃修改": "Discard",
      "继续编辑": "Keep Editing",
      "刚刚": "just now",
      "来自节点域名，随节点自动更新": "From node domain, updates automatically with the node",
      "已手动指定，保存后不随节点变更": "Manually specified; stays unchanged when the node updates",
      "来自节点 IPv4，随节点自动更新": "From node IPv4, updates automatically with the node",
      "来自节点 IPv6，随节点自动更新": "From node IPv6, updates automatically with the node",
      "未生效：端口尚未绑定，等节点应用后再分享。": "Pending: port not bound yet; sharing unlocks once applied on the node.",
      "等待节点确认证书，确认后即可分享。": "Waiting for node to confirm certificate before sharing.",
      "请选择上游": "Select upstream",
      "暂无上游，请先添加": "No upstreams yet; add one first",
      "当前生效：直连。": "Active: Direct.",
      "当前生效：拒绝。": "Active: Reject.",
      "停用后无法导入。再启用即可复制链接。": "Cannot import while disabled. Re-enable to copy the share link.",
      "每个用户有独立密钥与链接，停用、重命名或轮换只影响该用户。": "Each user has an independent key and link; disabling, renaming, or rotating affects only that user.",
      "同一端口的用户共用证书与填充方案，停用、重命名或轮换只影响该用户。": "Users on the same port share the certificate and padding scheme; disabling, renaming, or rotating affects only that user.",
      "协议与加密方式创建后不可修改；如需切换协议或加密算法，请新增监听。": "Protocol and cipher cannot be changed after creation; add a new listener to switch.",
      "生成新的服务端密钥，该端口所有用户的旧链接会立即失效。": "Generates a new server PSK; existing links for all users on this port will immediately stop working.",
      "已有相同匹配的规则，可在表格中调整": "A rule with the same match already exists; adjust it in the table",
      "用该模板新建规则": "Create a new rule from this preset",
      "拖动调整顺序": "Drag to reorder",
      "仍被分流规则或默认出口引用，先改掉引用再删除": "Still referenced by routing rules or default outbound; remove references before deleting",
      "域名地址默认使用该域名": "Uses this domain by default",
      "例如 example.com/geosite.dat": "e.g. example.com/geosite.dat",
      "例如 example.com/geosite.sha256": "e.g. example.com/geosite.sha256",
      "例如 v2026.11": "e.g. v2026.11",
      "默认出口 在用": "Default Outbound · In Use"
    },
    patterns: [
      [/^(\d+) 分钟前$/, "$1m ago"],
      [/^(\d+) 小时前$/, "$1h ago"],
      [/^(\d+) 天前$/, "$1d ago"],
      [/（离线）$/, " (Offline)"],
      [/（已停用）$/, " (Disabled)"],
      [/^运行中 (\d+) · 待生效 (\d+)$/, "$1 running · $2 pending"],
      [/^全部 (\d+) 个运行中$/, "All $1 running"],
      [/^共 (\d+) 个账号，全部启用$/, "$1 accounts, all enabled"],
      [/^共 (\d+) 个账号（(\d+) 个停用）$/, "$1 accounts ($2 disabled)"],
      [/^(\d+) 条规则 在用$/, "$1 rule(s) in use"],
      [/^(\d+) 条规则$/, "$1 rules"],
      [/^(.+?) · (\d+)\/(\d+) 个用户启用$/, "$1 · $2/$3 users enabled"],
      [/^(.+?) · (\d+) 个用户$/, "$1 · $2 user(s)"],
      [/^(.+?) · (运行中|等待证书|未生效|已停用)$/, (_, prefix, status) => `${prefix} · ${status === "运行中" ? "Running" : status === "等待证书" ? "Awaiting Cert" : status === "未生效" ? "Pending" : "Disabled"}`],
      [/^(\d+) 个用户$/, "$1 users"],
      [/^(\d+)\/(\d+) 个用户启用$/, "$1/$2 users enabled"],
      [/^管理 (\d+) 个用户$/, "Manage $1 users"],
      [/^管理 (.+)$/, "Manage $1"],
      [/^复制用户 (.+) 的 (ss:\/\/|anytls:\/\/) 链接$/, "Copy $2 link for user $1"],
      [/^复制 (.+)$/, "Copy $1"],
      [/^恢复为 (.+)$/, "Reset to $1"],
      [/^端口 (\d+) · (.+)$/, "Port $1 · $2"],
      [/^已选 (\d+) 个$/, "$1 selected"],
      [/^来自节点(域名|IPv4|IPv6)，随节点自动更新；自动地址为 (.+)$/, (_, kind, host) => `From node ${kind === "域名" ? "domain" : kind}, updates automatically; auto address: ${host}`],
      [/^已手动指定，保存后不随节点变更；自动地址为 (.+)$/, "Manually specified; stays unchanged on node updates; auto address: $1"],
      [/^当前生效：转发至上游 (.+?)。$/, "Active: Forward to upstream $1."],
      [/^当前生效：(.+?)。$/, "Active: $1."],
      [/^有未保存的修改：当前生效的是「(.+)」。$/, "Unsaved changes: currently active is \"$1\"."],
      [/^(域名|网段|国家|地区) · 属性 (.+)$/, (_, kind, attr) => `${kind === "域名" ? "Domain" : kind === "网段" ? "CIDR" : kind === "国家" ? "Country" : "Region"} · Attribute ${attr}`],
      [/^默认(直连|拒绝|转发上游)(.*)$/, (_, a, rest) => `Default ${a === "直连" ? "Direct" : a === "拒绝" ? "Reject" : "Upstream"}${rest.replace("· 全局生效", "· Global").replace(/· (\d+) 条停用/, "· $1 disabled")}`],
      [/^数据源 ([^·]+) · (域名|网段|国家|地区):(.+)$/, (_, src, kind, cls) => `Source ${src} · ${kind === "域名" ? "Domain" : kind === "网段" ? "CIDR" : kind === "国家" ? "Country" : "Region"}:${cls}`],
      [/^(停用|启用|上移|下移|编辑|删除)规则 (.+)$/, (_, act, id) => `${act === "停用" ? "Disable" : act === "启用" ? "Enable" : act === "上移" ? "Move up" : act === "下移" ? "Move down" : act === "编辑" ? "Edit" : "Delete"} rule ${id}`],
      [/^从所选探测节点测试上游 (.+)$/, "Probe upstream $1 from selected node"],
      [/^测试上游 (.+) 连通性$/, "Test connectivity for upstream $1"],
      [/^(编辑|删除)上游 (.+)$/, (_, act, id) => `${act === "编辑" ? "Edit" : "Delete"} upstream ${id}`],
      [/^(选择|停用|启用)用户 (.+)$/, (_, act, u) => `${act === "选择" ? "Select" : act === "停用" ? "Disable" : "Enable"} user ${u}`],
      [/^(选择|停用|启用) (.+)$/, (_, act, u) => `${act === "选择" ? "Select" : act === "停用" ? "Disable" : "Enable"} ${u}`],
      [/^版本 (.+)$/, "Version $1"],
      [/^密钥引用 (.+)$/, "Secret ref $1"],
      [/^服务端证书域名：(.+)$/, "Server cert domain: $1"],
      [/^转发至上游 (.+)$/, "Forward to upstream $1"],
      [/^移除端口 (\d+) 及其全部 (\d+) 个用户，删除后无法恢复。$/, "Remove port $1 and all $2 user(s) permanently."]
    ]
  });
}

const statusNode = document.querySelector("#app-status");
const loadingNode = document.querySelector("#app-loading");
const unavailableNode = document.querySelector("#app-unavailable");
const unavailableDescNode = document.querySelector("#app-unavailable-desc");
const deniedNode = document.querySelector("#app-denied");
const contextNode = document.querySelector("#app-context");
const nodeContextNode = document.querySelector("#node-context");
const workspaceNode = document.querySelector("#app-workspace");
const workspaceMetrics = document.querySelector("#workspace-metrics");
const metricListens = document.querySelector("#metric-listens");
const metricListensHint = document.querySelector("#metric-listens-hint");
const metricUsers = document.querySelector("#metric-users");
const metricUsersHint = document.querySelector("#metric-users-hint");
const metricPending = document.querySelector("#metric-pending");
const metricPendingLabel = document.querySelector("#metric-pending-label");
const metricPendingCount = document.querySelector("#metric-pending-count");
const metricPendingHint = document.querySelector("#metric-pending-hint");
const metricRouting = document.querySelector("#metric-routing");
const metricRoutingValue = document.querySelector("#metric-routing-value");
const metricRoutingBtn = document.querySelector("#metric-routing-btn");
const workspaceScopeBadge = document.querySelector("#workspace-scope-badge");
const workspaceScopeHint = document.querySelector("#workspace-scope-hint");
const listPanel = document.querySelector("#app-list-panel");
const routingPanel = document.querySelector("#routing-panel");
const tabBtnListens = document.querySelector("#tab-btn-listens");
const tabBtnRouting = document.querySelector("#tab-btn-routing");
const routingCountNode = document.querySelector("#routing-count");
const listNode = document.querySelector("#listen-list");
const emptyNode = document.querySelector("#app-empty");
const countNode = document.querySelector("#listen-count");
const createDialog = document.querySelector("#create-dialog");
const createForm = document.querySelector("#create-form");
const createSubmit = document.querySelector("#create-submit");
const createCancel = document.querySelector("#create-cancel");
const createToggle = document.querySelector("#create-toggle");
const emptyCreate = document.querySelector("#empty-create");
const listenRefreshBtn = document.querySelector("#listen-refresh");
const listenFilterChips = document.querySelector("#listen-filter-chips");
const listenFilterReset = document.querySelector("#listen-filter-reset");
const shareHostInput = document.querySelector("#share-host");
const shareHostSave = document.querySelector("#share-host-save");
const shareHostAuto = document.querySelector("#share-host-auto");
const shareHostCancel = document.querySelector("#share-host-cancel");
const shareHostSource = document.querySelector("#share-host-source");
const shareHostBar = document.querySelector(".share-host-bar");
const shareHostSummary = document.querySelector("#share-host-summary");
const shareHostDisplay = document.querySelector("#share-host-display");
const shareHostSourceChip = document.querySelector("#share-host-source-chip");
const shareHostEditToggle = document.querySelector("#share-host-edit-toggle");
const shareHostEditor = document.querySelector("#share-host-editor");
const detailPanel = document.querySelector("#listen-detail");
const detailTitle = document.querySelector("#detail-title");
const detailBadges = document.querySelector("#detail-badges");
const detailMeta = document.querySelector("#detail-meta");
const detailUsers = document.querySelector("#detail-users");
const detailActions = document.querySelector("#detail-actions");
const detailClose = document.querySelector("#detail-close");
const detailTabUsers = document.querySelector("#detail-tab-users");
const detailTabConfig = document.querySelector("#detail-tab-config");
const detailPaneUsers = document.querySelector("#detail-pane-users");
const detailPaneConfig = document.querySelector("#detail-pane-config");
const listenConfigReadonly = document.querySelector("#listen-config-readonly");
const listenEditForm = document.querySelector("#listen-edit-form");
const listenEditError = document.querySelector("#listen-edit-error");
const listenEditPortLabel = document.querySelector("#listen-edit-port-label");
const listenEditPort = document.querySelector("#listen-edit-port");
const listenEditAnyTLSFields = document.querySelector("#listen-edit-anytls-fields");
const listenEditCertificate = document.querySelector("#listen-edit-certificate");
const listenEditPadding = document.querySelector("#listen-edit-padding");
const listenEditReset = document.querySelector("#listen-edit-reset");
const listenEditSubmit = document.querySelector("#listen-edit-submit");
const listenDangerZone = document.querySelector("#listen-danger-zone");
const agentSelect = document.querySelector("#agent-select");
const agentPickerRoot = document.querySelector('[data-agent-picker="workspace"]');
const nodeEmpty = document.querySelector("#app-node-empty");
const undeployedNode = document.querySelector("#app-undeployed");
const offlineNode = document.querySelector("#app-offline");
const executionUnavailableNode = document.querySelector("#app-execution-unavailable");
const executionStatus = document.querySelector("#execution-status");
const serverPskField = document.querySelector("#server-psk-field");
const confirmDialog = document.querySelector("#confirm-dialog");
const confirmTitle = document.querySelector("#confirm-title");
const confirmBody = document.querySelector("#confirm-body");
const confirmOk = document.querySelector("#confirm-ok");
const confirmCancel = document.querySelector("#confirm-cancel");
const qrDialog = document.querySelector("#qr-dialog");
const qrTitle = document.querySelector("#qr-title");
const qrCaption = document.querySelector("#qr-caption");
const qrImage = document.querySelector("#qr-image");
const qrURIPreview = document.querySelector("#qr-uri-preview");
const qrDownload = document.querySelector("#qr-download");
const qrCopy = document.querySelector("#qr-copy");
const advancedKeys = document.querySelector("#advanced-keys");
const createProtocol = document.querySelector("#create-protocol");
const createMethodField = document.querySelector("#create-method-field");
const createCertificateField = document.querySelector("#create-certificate-field");
const createAnyTLSPasswordField = document.querySelector("#create-anytls-password-field");
const createListenNote = document.querySelector("#create-listen-note");
const createCertificate = document.querySelector("#create-certificate");
const createPortLabel = document.querySelector("#create-port-label");
const anytlsPadding = document.querySelector("#anytls-padding");
const createPadding = document.querySelector("#create-padding");
const appendNote = document.querySelector("#append-note");
const upstreamProtocol = document.querySelector("#upstream-protocol");
const upstreamMethodField = document.querySelector("#upstream-method-field");
const upstreamImportField = document.querySelector("#upstream-import-field");
const upstreamAnyTLS = document.querySelector("#upstream-anytls");
const upstreamSNI = document.querySelector("#upstream-sni");
const upstreamPadding = document.querySelector("#upstream-padding");
const upstreamTestDraftBtn = document.querySelector("#upstream-test-draft");
const upstreamDraftTestResult = document.querySelector("#upstream-draft-test-result");
const upstreamProbeAgentSelect = document.querySelector("#upstream-probe-agent");
const DEFAULT_ANYTLS_PADDING = "stop=8\n0=30-30\n1=100-400\n2=400-500,c,500-1000,c,500-1000,c,500-1000,c,500-1000\n3=9-9,500-1000\n4=500-1000\n5=500-1000\n6=500-1000\n7=500-1000";
let publicCertificates = [];
let upstreamSNITouched = false;
const upstreamDialog = document.querySelector("#upstream-dialog");
const upstreamForm = document.querySelector("#upstream-form");
const upstreamCancel = document.querySelector("#upstream-cancel");
const openUpstreamDialogBtn = document.querySelector("#open-upstream-dialog");
const upstreamList = document.querySelector("#route-upstreams");
const upstreamEmpty = document.querySelector("#route-upstreams-empty");
const upstreamBadge = document.querySelector("#route-upstreams-badge");
const routeDialog = document.querySelector("#route-dialog");
const routeForm = document.querySelector("#route-form");
const routeCancel = document.querySelector("#route-cancel");
const openRouteDialogBtn = document.querySelector("#open-route-dialog");
const routeList = document.querySelector("#route-rules");
const routeEmpty = document.querySelector("#route-rules-empty");
const routeBadge = document.querySelector("#route-rules-badge");
const routeRulesDot = document.querySelector("#route-rules-dot");
const routeUpstreamsDot = document.querySelector("#route-upstreams-dot");
const remoteSourcesDot = document.querySelector("#remote-sources-dot");
const routingSubtabRules = document.querySelector("#routing-subtab-rules");
const routingSubtabUpstreams = document.querySelector("#routing-subtab-upstreams");
const routingSubtabSources = document.querySelector("#routing-subtab-sources");
const routingPaneRules = document.querySelector("#routing-pane-rules");
const routingPaneUpstreams = document.querySelector("#routing-pane-upstreams");
const routingPaneSources = document.querySelector("#routing-pane-sources");
const routeReorderBar = document.querySelector("#route-reorder-bar");
const routeReorderReset = document.querySelector("#route-reorder-reset");
const routeReorderSave = document.querySelector("#route-reorder-save");
const routeKindSelect = document.querySelector("#route-kind-select");
const routeSourceInput = document.querySelector("#route-source-input");
const routeClassInput = document.querySelector("#route-class-input");
const routeAttrInput = document.querySelector("#route-attr-input");
const routeActionSelect = document.querySelector("#route-action-select");
const routeUpstreamField = document.querySelector("#route-upstream-field");
const routeUpstreamSelect = document.querySelector("#route-upstream-select");
const routeIdInput = document.querySelector("#route-id-input");
const routeDefaultAction = document.querySelector("#route-default-action");
const routeDefaultUpstreamField = document.querySelector("#route-default-upstream-field");
const routeDefaultUpstream = document.querySelector("#route-default-upstream");
const routeSaveDefault = document.querySelector("#route-save-default");
const routeRefreshBtn = document.querySelector("#route-refresh");
const routeRefreshStatus = document.querySelector("#route-refresh-status");
const appendDialog = document.querySelector("#append-dialog");
const appendForm = document.querySelector("#append-form");
const appendName = document.querySelector("#append-name");
const appendAnyTLSPasswordField = document.querySelector("#append-anytls-password-field");
const appendMeta = document.querySelector("#append-meta");
const appendCancel = document.querySelector("#append-cancel");
const listenLoading = document.querySelector("#listen-loading");
const listenError = document.querySelector("#listen-error");
const listenErrorDesc = document.querySelector("#listen-error-desc");
const listenRetry = document.querySelector("#listen-retry");
const routingError = document.querySelector("#routing-error");
const routingErrorDesc = document.querySelector("#routing-error-desc");
const routingRetry = document.querySelector("#routing-retry");
const rulesTable = document.querySelector("#route-rules-table");
const upstreamsTable = document.querySelector("#route-upstreams-table");
const appendSubmit = document.querySelector("#append-submit");
const upstreamSubmit = document.querySelector("#upstream-submit");
const routeSubmit = document.querySelector("#route-submit");
const createError = document.querySelector("#create-error");
const appendError = document.querySelector("#append-error");
const upstreamError = document.querySelector("#upstream-error");
const routeError = document.querySelector("#route-error");
const detailStatus = document.querySelector("#detail-status");
const detailSummary = document.querySelector("#detail-summary");
const detailUsersCount = document.querySelector("#detail-users-count");
const detailUsersHint = document.querySelector("#detail-users-hint");
const detailBatch = document.querySelector("#detail-batch");
const detailSelectAll = document.querySelector("#detail-select-all");
const detailBatchCount = document.querySelector("#detail-batch-count");
const detailBatchEnable = document.querySelector("#detail-batch-enable");
const detailBatchDisable = document.querySelector("#detail-batch-disable");
const detailBatchDelete = document.querySelector("#detail-batch-delete");
const listenFilterField = document.querySelector("#listen-filter-field");
const listenFilterInput = document.querySelector("#listen-filter");
const listenFilterEmpty = document.querySelector("#listen-filter-empty");
const routeDefaultHint = document.querySelector("#route-default-hint");
const routeUpstreamHint = document.querySelector("#route-upstream-hint");
const routeDialogTitle = document.querySelector("#route-dialog-title");
const routeDialogDesc = document.querySelector("#route-dialog-desc");
const upstreamDialogTitle = document.querySelector("#upstream-dialog-title");
const upstreamDialogDesc = document.querySelector("#upstream-dialog-desc");
const upstreamPasswordHint = document.querySelector("#upstream-password-hint");
const upstreamImportInput = document.querySelector("#upstream-import");
const upstreamImportHint = document.querySelector("#upstream-import-hint");
const routeExportBtn = document.querySelector("#route-export");
const openRouteImportBtn = document.querySelector("#open-route-import");
const routeImportDialog = document.querySelector("#route-import-dialog");
const routeImportForm = document.querySelector("#route-import-form");
const routeImportFile = document.querySelector("#route-import-file");
const routeImportError = document.querySelector("#route-import-error");
const routeImportSummary = document.querySelector("#route-import-summary");
const routeImportList = document.querySelector("#route-import-upstreams");
const routeImportCancel = document.querySelector("#route-import-cancel");
const routeImportSubmit = document.querySelector("#route-import-submit");
const openRemoteSourceDialogBtn = document.querySelector("#open-remote-source-dialog");
const remoteSourceDialog = document.querySelector("#remote-source-dialog");
const remoteSourceCancel = document.querySelector("#remote-source-cancel");
const remoteSourceForm = document.querySelector("#remote-source-form");
const remoteSourceID = document.querySelector("#remote-source-id");
const remoteSourceName = document.querySelector("#remote-source-name");
const remoteSourceURL = document.querySelector("#remote-source-url");
const remoteSourceFormat = document.querySelector("#remote-source-format");
const remoteSourceMode = document.querySelector("#remote-source-mode");
const remoteSourceChecksumField = document.querySelector("#remote-source-checksum-field");
const remoteSourceChecksum = document.querySelector("#remote-source-checksum");
const remoteSourceRevisionField = document.querySelector("#remote-source-revision-field");
const remoteSourceRevision = document.querySelector("#remote-source-revision");
const remoteSourceDigestField = document.querySelector("#remote-source-digest-field");
const remoteSourceDigest = document.querySelector("#remote-source-digest");
const remoteSourceInterval = document.querySelector("#remote-source-interval");
const remoteSourceError = document.querySelector("#remote-source-error");
const remoteSourceMessage = document.querySelector("#remote-source-message");
const remoteSourceSubmit = document.querySelector("#remote-source-submit");
const remoteSourceList = document.querySelector("#remote-sources");
const remoteSourceEmpty = document.querySelector("#remote-sources-empty");
const remoteSourceBadge = document.querySelector("#remote-sources-badge");
const remoteSourcesTable = document.querySelector("#remote-sources-table");
const routeSourceOptions = document.querySelector("#route-source-options");

const METHOD_LABELS = {
  "2022-blake3-aes-128-gcm": "SS2022 · AES-128",
  "2022-blake3-aes-256-gcm": "SS2022 · AES-256",
  "aes-128-gcm": "AES-128-GCM",
  "aes-256-gcm": "AES-256-GCM",
};

const KIND_LABELS = {
  domain: "域名",
  cidr: "网段",
  country: "国家",
  region: "地区",
};

const ACTION_LABELS = {
  direct: "直连",
  reject: "拒绝",
  upstream: "转发上游",
};

const FAILURE_LABELS = {
  "dataset-unavailable": "数据源不可用",
  "upstream-missing": "上游不存在",
  "upstream-disabled": "上游已停用",
  "upstream-disabled-or-missing": "上游不可用",
  "tcp-unsupported": "上游未开启 TCP",
  "udp-unsupported": "上游未开启 UDP",
  "protocol-unsupported": "协议不支持",
};

// 只缺一种协议时规则仍可处理另一种流量，用警告色区分完全失效。
const PARTIAL_FAILURES = new Set(["tcp-unsupported", "udp-unsupported"]);

const FAILURE_HINTS = {
  "dataset-unavailable": "宿主暂时读不到该数据源，确认数据集已同步。",
  "upstream-missing": "目标上游已被删除，请改用其它上游。",
  "upstream-disabled": "启用目标上游后恢复。",
  "upstream-disabled-or-missing": "确认目标上游存在并已启用。",
  "tcp-unsupported": "命中的 TCP 流量无法经该上游转发。",
  "udp-unsupported": "命中的 UDP 流量无法经该上游转发。",
  "protocol-unsupported": "该上游未开启 TCP 或 UDP。",
};

const ROUTE_PRESETS = {
  "ai-upstream": {
    id: "ai-not-cn",
    source_id: "geosite",
    kind: "domain",
    classification: "category-ai",
    attribute: "!cn",
    action: "upstream",
  },
  "cn-direct": {
    id: "cn-domain-direct",
    source_id: "geosite",
    kind: "domain",
    classification: "cn",
    attribute: "",
    action: "direct",
  },
  "cn-ip-direct": {
    id: "cn-ip-direct",
    source_id: "geoip",
    kind: "country",
    classification: "cn",
    attribute: "",
    action: "direct",
  },
  "ads-reject": {
    id: "ads-reject",
    source_id: "geosite",
    kind: "domain",
    classification: "category-ads-all",
    attribute: "",
    action: "reject",
  },
  "private-reject": {
    id: "private-reject",
    source_id: "geoip",
    kind: "cidr",
    classification: "private",
    attribute: "",
    action: "reject",
  },
};

const askConfirm = ({ title, body, confirm = "确定", cancel = "取消", danger = false } = {}) => {
  if (!confirmDialog || typeof confirmDialog.showModal !== "function") {
    return Promise.resolve(window.confirm([title, body].filter(Boolean).join("\n")));
  }
  if (confirmDialog.open) confirmDialog.close("cancel");
  if (confirmTitle) confirmTitle.textContent = title || "确认";
  if (confirmBody) {
    confirmBody.textContent = body || "";
    confirmBody.hidden = !body;
  }
  if (confirmOk) {
    confirmOk.textContent = confirm;
    confirmOk.dataset.danger = danger ? "true" : "false";
  }
  if (confirmCancel) confirmCancel.textContent = cancel;
  return new Promise((resolve) => {
    const onClose = () => resolve(confirmDialog.returnValue === "ok");
    confirmDialog.addEventListener("close", onClose, { once: true });
    confirmDialog.showModal();
    if (confirmCancel) confirmCancel.focus();
  });
};

const agentStatusLabel = (status) => ({ online: "在线", offline: "离线", failed: "异常", pending: "等待中" }[status] || "离线");

const NETWORK_ERROR_TEXT = "网络连接失败，请检查网络或宿主连接后重试。";

const errorText = (error, fallback = "操作失败，请稍后重试。") => {
  const raw = String((error && error.message) || "").trim();
  if (error && (error.denied || error.status === 403)) return "无权执行该操作，请联系管理员授予权限后重试。";
  if (error && (error.network || error.name === "TypeError" || /failed to fetch|networkerror|load failed/i.test(raw))) return NETWORK_ERROR_TEXT;
  if (error && error.status === 404) return "目标不存在，可能已被删除。请刷新页面后重试。";
  if (error && error.status === 503) return "宿主服务暂时不可用，请稍后重试或刷新页面。";
  if (error && error.status >= 500) return "服务暂时出错，请稍后重试。";
  const hasChinese = /[\u4e00-\u9fff]/.test(raw);
  const englishOnly = !hasChinese && /[A-Za-z]{3,}/.test(raw);
  if (!raw || englishOnly) return fallback;
  const message = raw.replace(/[。.!！]+$/u, "");
  if (error && error.status === 409) return `${message}。请调整后重试。`;
  if (error && error.status === 400) return `${message}。请检查填写内容后重试。`;
  return `${message}。`;
};

const draftSnapshot = (form) => {
  if (!form) return "";
  return Array.from(new FormData(form).entries())
    .map(([name, value]) => `${name}=${String(value)}`)
    .join("&");
};

const draftDialogs = new Map();

const trackDraft = (dialog, form, close) => {
  if (!dialog || !form) return;
  draftDialogs.set(dialog, { form, close, baseline: draftSnapshot(form) });
};

const releaseDraft = (dialog) => {
  draftDialogs.delete(dialog);
};

const isDialogDirty = (dialog) => {
  const draft = draftDialogs.get(dialog);
  return Boolean(draft && draft.form && draftSnapshot(draft.form) !== draft.baseline);
};

const openDirtyDialog = () => {
  for (const dialog of draftDialogs.keys()) {
    if (dialog.open && isDialogDirty(dialog)) return dialog;
  }
  return null;
};

const confirmDiscardDraft = async (dialog, title = "放弃未保存的修改？") => {
  if (!isDialogDirty(dialog)) return true;
  return askConfirm({
    title,
    body: "关闭后本次填写的内容会丢失，且不能恢复。",
    confirm: "放弃修改",
    cancel: "继续编辑",
    danger: true,
  });
};

const requestCloseDraft = async (dialog, close, title) => {
  if (busy) return false;
  if (!(await confirmDiscardDraft(dialog, title))) return false;
  releaseDraft(dialog);
  close();
  return true;
};

const bindDraftDialog = (dialog, form, close) => {
  if (!dialog || !form) return;
  trackDraft(dialog, form, close);
  dialog.addEventListener("cancel", (event) => {
    event.preventDefault();
    window.setTimeout(() => requestCloseDraft(dialog, close), 0);
  });
  dialog.addEventListener("close", () => releaseDraft(dialog));
};

const topmostOpenDraftDialog = () => {
  const openDialogs = Array.from(document.querySelectorAll("dialog[open]"));
  const topmost = openDialogs[openDialogs.length - 1];
  return topmost && draftDialogs.has(topmost) ? topmost : null;
};

document.addEventListener(
  "keydown",
  (event) => {
    if (event.key !== "Escape" || event.defaultPrevented) return;
    const dialog = topmostOpenDraftDialog();
    if (!dialog) return;
    event.preventDefault();
    event.stopPropagation();
    const draft = draftDialogs.get(dialog);
    if (draft) requestCloseDraft(dialog, draft.close);
  },
  true
);

window.addEventListener("beforeunload", (event) => {
  if (!openDirtyDialog() && !hasPendingRuleOrder()) return;
  event.preventDefault();
  event.returnValue = "";
});

document.addEventListener(
  "click",
  (event) => {
    const dialog = event.target;
    if (!dialog || dialog.tagName !== "DIALOG" || !dialog.open) return;
    if (busy) {
      event.preventDefault();
      event.stopPropagation();
      return;
    }
    if (!isDialogDirty(dialog)) return;
    event.preventDefault();
    event.stopPropagation();
    const draft = draftDialogs.get(dialog);
    requestCloseDraft(dialog, draft && draft.close ? draft.close : () => dialog.close());
  },
  true
);

let busy = false;
let busyControl = null;
let busyControlLabel = "";
let busyScope = null;
let activeTab = "listens";
let activeRoutingTab = "rules";
let activeDetailTab = "users";
let listenFilterKind = "all";
let shareHostExpanded = false;
let selectedAgentID = "";
let selectedProbeAgentID = "";
let agentsCache = [];
let listensCache = [];
let routingCache = { upstreams: [], rules: [], default_action: "direct" };
let routeStatusCache = [];
let remoteSourceCache = [];
let savedRulesSnapshot = [];
let draggingRuleIndex = -1;
let openListenID = "";
let renamingUserID = "";
let listenEditBaseline = "";
const selectedUserIDs = new Set();
const upstreamTestResults = new Map();
let pendingAppendListen = null;
let executionReady = false;
let agentOnline = false;
let lastExecution = null;
let workspaceSeq = 0;
const executionCache = new Map();
const EXECUTION_CACHE_MS = 15000;
const EXECUTION_PROBE_CONCURRENCY = 3;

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

const showStatus = (message, isError) => {
  if (!statusNode) return;
  if (statusTimer) {
    clearTimeout(statusTimer);
    statusTimer = null;
  }
  // 成功提示走浮层，不推挤页面；错误同时留在页首状态行，滚动后也能看到浮层。
  const toast = window.NREUI && typeof window.NREUI.toast === "function" ? window.NREUI.toast : null;
  if (message && toast) {
    toast(message, isError ? "danger" : "success");
    if (!isError) {
      statusNode.hidden = true;
      statusNode.textContent = "";
      delete statusNode.dataset.error;
      return;
    }
  }
  statusNode.hidden = !message;
  statusNode.textContent = message || "";
  if (!message) {
    delete statusNode.dataset.error;
    return;
  }
  statusNode.dataset.error = isError ? "true" : "false";
  if (!isError) {
    statusTimer = setTimeout(() => {
      if (statusNode.textContent === message) showStatus("", false);
    }, STATUS_CLEAR_MS);
  }
};

const showModalError = (node, message) => {
  if (!node) return;
  node.hidden = !message;
  node.textContent = message || "";
};

const clearFormErrors = (form) => {
  if (!form) return;
  form.querySelectorAll('[aria-invalid="true"]').forEach((input) => {
    if (window.NREUI && typeof window.NREUI.clearFieldError === "function") window.NREUI.clearFieldError(input);
    else {
      input.removeAttribute("aria-invalid");
      input.removeAttribute("aria-describedby");
    }
  });
};

const markFieldError = (input, message) => {
  if (!input) return;
  if (window.NREUI && typeof window.NREUI.fieldError === "function") window.NREUI.fieldError(input, message);
  else input.setAttribute("aria-invalid", "true");
};

const clearFieldError = (input) => {
  if (!input) return;
  if (window.NREUI && typeof window.NREUI.clearFieldError === "function") window.NREUI.clearFieldError(input);
  else {
    input.removeAttribute("aria-invalid");
    input.removeAttribute("aria-describedby");
  }
};

const formField = (form, name) => (form ? form.querySelector(`[name="${name}"]`) : null);

const showDetailStatus = (message, isError) => {
  if (!detailStatus) return;
  detailStatus.hidden = !message;
  detailStatus.textContent = message || "";
  detailStatus.dataset.error = isError ? "true" : "false";
};

const showFeedback = (message, isError) => {
  if (detailPanel && detailPanel.open && detailStatus) {
    showDetailStatus(message, isError);
    if (!isError && message && window.NREUI && typeof window.NREUI.toast === "function") {
      window.NREUI.toast(message, "success");
    }
    return;
  }
  showStatus(message, isError);
};

const newOperationKey = () => {
  const bytes = new Uint8Array(16);
  crypto.getRandomValues(bytes);
  return `operation/ui/${Array.from(bytes, (value) => value.toString(16).padStart(2, "0")).join("")}`;
};

const fetchPanel = async (path, options) => {
  try {
    return await fetch(path, options);
  } catch (cause) {
    throw Object.assign(new Error(NETWORK_ERROR_TEXT), { network: true, cause });
  }
};

const panelJSON = async (path, options = {}) => {
  const request = {
    credentials: "same-origin",
    ...options,
    headers: { ...panelAuthHeaders(), ...(options.headers || {}) },
  };
  let response = await fetchPanel(path, request);
  // Password revocation can briefly replace the plugin generation.
  if (path.startsWith("api/") && (!options.method || options.method === "GET")) {
    for (const delay of [250, 500, 1000, 2000, 4000, 5000, 5000, 5000, 5000]) {
      if (response.status !== 503) break;
      await response.body?.cancel();
      await new Promise((resolve) => setTimeout(resolve, delay));
      response = await fetchPanel(path, request);
    }
  }
  const payload = await response.json().catch(() => ({}));
  if (response.status === 403) {
    throw Object.assign(new Error(payload.error || payload.message || "无权访问"), { denied: true, status: 403 });
  }
  if (!response.ok) {
    throw Object.assign(new Error(payload.error || payload.message || "请求失败"), { status: response.status });
  }
  return payload;
};

const selectedAgentRecord = () => agentsCache.find((agent) => agent && agent.id === selectedAgentID) || null;

const agentIdentityFields = () => {
  const agent = selectedAgentRecord();
  if (!agent) return {};
  const lastSeen = String(agent.last_seen_ip || "").trim();
  const ipv4 = String(agent.last_seen_ipv4 || agent.ipv4 || "").trim();
  const ipv6 = String(agent.last_seen_ipv6 || agent.ipv6 || "").trim();
  return {
    ddns_domain: String(agent.ddns_domain || "").trim(),
    ipv4: ipv4 || (/^\d{1,3}(\.\d{1,3}){3}$/.test(lastSeen) ? lastSeen : ""),
    ipv6: ipv6,
  };
};

const mutateBody = (extra = {}) => ({ agent_id: selectedAgentID, ...agentIdentityFields(), ...extra });

const sendPluginJSON = async (path, body) => {
  const response = await fetchPanel(path, {
    method: "POST",
    credentials: "same-origin",
    headers: {
      ...panelAuthHeaders(),
      "X-NRE-Operation-Key": newOperationKey(),
    },
    body: JSON.stringify(body),
  });
  const payload = await response.json().catch(() => ({}));
  if (response.status === 403) {
    throw Object.assign(new Error(payload.error || payload.message || "无权访问"), { denied: true, status: 403 });
  }
  if (!response.ok) {
    throw Object.assign(new Error(payload.error || payload.message || "保存失败"), { status: response.status });
  }
  return payload;
};

const switchWorkspaceTab = (tab) => {
  activeTab = tab === "routing" ? "routing" : "listens";
  const isRouting = activeTab === "routing";
  if (tabBtnListens) {
    tabBtnListens.setAttribute("aria-selected", isRouting ? "false" : "true");
    tabBtnListens.setAttribute("tabindex", isRouting ? "-1" : "0");
  }
  if (tabBtnRouting) {
    tabBtnRouting.setAttribute("aria-selected", isRouting ? "true" : "false");
    tabBtnRouting.setAttribute("tabindex", isRouting ? "0" : "-1");
  }
  if (listPanel) listPanel.hidden = isRouting;
  if (routingPanel) routingPanel.hidden = !isRouting;
  if (workspaceScopeBadge) {
    workspaceScopeBadge.className = isRouting ? "ui-badge ui-badge--plain" : "ui-badge ui-badge--info";
    workspaceScopeBadge.textContent = isRouting ? "全局生效 · 所有节点共用" : "单节点生效";
  }
  if (workspaceScopeHint) {
    workspaceScopeHint.textContent = isRouting
      ? "规则、上游与远程规则集对所有已部署节点同步生效。"
      : "监听是客户端入口，按当前节点独立管理。";
  }
  syncListPanel();
};

const switchRoutingTab = (tab) => {
  activeRoutingTab = ["rules", "upstreams", "sources"].includes(tab) ? tab : "rules";
  const entries = [
    ["rules", routingSubtabRules, routingPaneRules],
    ["upstreams", routingSubtabUpstreams, routingPaneUpstreams],
    ["sources", routingSubtabSources, routingPaneSources],
  ];
  entries.forEach(([key, button, pane]) => {
    const selected = key === activeRoutingTab;
    if (button) button.setAttribute("aria-selected", selected ? "true" : "false");
    if (pane) pane.hidden = !selected;
  });
};

const switchDetailTab = (tab) => {
  activeDetailTab = tab === "config" ? "config" : "users";
  const isConfig = activeDetailTab === "config";
  if (detailTabUsers) detailTabUsers.setAttribute("aria-selected", isConfig ? "false" : "true");
  if (detailTabConfig) detailTabConfig.setAttribute("aria-selected", isConfig ? "true" : "false");
  if (detailPaneUsers) detailPaneUsers.hidden = isConfig;
  if (detailPaneConfig) detailPaneConfig.hidden = !isConfig;
  if (detailActions) detailActions.hidden = isConfig;
};

if (tabBtnListens) tabBtnListens.addEventListener("click", () => switchWorkspaceTab("listens"));
if (tabBtnRouting) tabBtnRouting.addEventListener("click", () => switchWorkspaceTab("routing"));
if (metricRoutingBtn) metricRoutingBtn.addEventListener("click", () => switchWorkspaceTab("routing"));
if (routingSubtabRules) routingSubtabRules.addEventListener("click", () => switchRoutingTab("rules"));
if (routingSubtabUpstreams) routingSubtabUpstreams.addEventListener("click", () => switchRoutingTab("upstreams"));
if (routingSubtabSources) routingSubtabSources.addEventListener("click", () => switchRoutingTab("sources"));
if (detailTabUsers) detailTabUsers.addEventListener("click", () => switchDetailTab("users"));
if (detailTabConfig) detailTabConfig.addEventListener("click", () => switchDetailTab("config"));

const updateOverviewMetrics = () => {
  const visible = Boolean(selectedAgentID && agentOnline && executionReady === true);
  if (workspaceMetrics) workspaceMetrics.hidden = !visible;
  if (!visible) return;
  const totalListens = listensCache.length;
  const boundListens = listensCache.filter((listen) => listen && listen.bound).length;
  const pendingListens = totalListens - boundListens;
  if (metricListens) metricListens.textContent = String(totalListens);
  if (metricListensHint) {
    metricListensHint.textContent = totalListens === 0
      ? "点击右上角新增监听"
      : pendingListens > 0
        ? `运行中 ${boundListens} · 待生效 ${pendingListens}`
        : `全部 ${boundListens} 个运行中`;
  }
  let totalUsers = 0;
  let totalEnabled = 0;
  let ssCount = 0;
  let anytlsCount = 0;
  listensCache.forEach((listen) => {
    if (!listen) return;
    if (isAnyTLSListen(listen)) anytlsCount += 1;
    else ssCount += 1;
    ((listen.users) || []).forEach((user) => {
      if (!user) return;
      totalUsers += 1;
      if (user.enabled) totalEnabled += 1;
    });
  });
  if (metricUsers) metricUsers.textContent = String(totalEnabled);
  if (metricUsersHint) {
    metricUsersHint.textContent = totalUsers === 0
      ? "暂无客户端账号"
      : totalEnabled === totalUsers
        ? `共 ${totalUsers} 个账号，全部启用`
        : `共 ${totalUsers} 个账号（${totalUsers - totalEnabled} 个停用）`;
  }
  if (metricPending) {
    if (pendingListens > 0) {
      metricPending.dataset.tone = "warning";
      if (metricPendingLabel) metricPendingLabel.textContent = "待生效提醒";
      if (metricPendingCount) metricPendingCount.textContent = String(pendingListens);
      if (metricPendingHint) metricPendingHint.textContent = "等待节点绑定端口或确认证书";
    } else {
      delete metricPending.dataset.tone;
      if (metricPendingLabel) metricPendingLabel.textContent = "协议分布";
      const parts = [];
      if (ssCount > 0) parts.push(`SS ${ssCount}`);
      if (anytlsCount > 0) parts.push(`AnyTLS ${anytlsCount}`);
      if (metricPendingCount) metricPendingCount.textContent = parts.length ? parts.join(" / ") : "—";
      if (metricPendingHint) metricPendingHint.textContent = totalListens ? "所有监听均已生效" : "支持 SS2022 与 AnyTLS";
    }
  }
  const rules = routingCache.rules || [];
  const enabledRules = rules.filter((rule) => rule && !rule.disabled).length;
  const disabledRules = rules.length - enabledRules;
  const defAction = ACTION_LABELS[routingCache.default_action || "direct"] || "直连";
  if (metricRoutingValue) {
    metricRoutingValue.textContent = enabledRules > 0 ? `${enabledRules} 条规则` : `默认${defAction}`;
  }
  if (metricRouting) {
    const suffix = disabledRules > 0 ? ` · ${disabledRules} 条停用` : "";
    metricRouting.textContent = `默认${defAction}${suffix} · 全局生效`;
  }
};

const syncSelectionActions = () => {
  const blocked = busy || !selectedAgentID || !agentOnline || executionReady !== true;
  if (createToggle) createToggle.disabled = blocked;
  if (emptyCreate) emptyCreate.disabled = blocked;
  if (shareHostSave) shareHostSave.disabled = blocked || !shareHostDirty();
  if (shareHostAuto) shareHostAuto.disabled = blocked;
  if (shareHostInput) shareHostInput.disabled = blocked;
  if (shareHostEditToggle) shareHostEditToggle.disabled = blocked;
  if (listenRefreshBtn) listenRefreshBtn.disabled = busy || !selectedAgentID || !agentOnline;
  document.querySelectorAll("[data-mutate=true]").forEach((node) => {
    node.disabled = blocked;
  });
  syncListenEditButtons();
  syncDefaultRouteState();
  syncBatchActions();
};

// 批量账号操作只复用单项端点；选中集保存在 selectedUserIDs，列表重渲染后按现存账号裁剪。
const syncBatchActions = () => {
  if (!detailBatch) return;
  const listen = listensCache.find((item) => item && item.id === openListenID);
  const users = (listen && listen.users) || [];
  const known = new Set(users.map((user) => user && user.id));
  selectedUserIDs.forEach((id) => {
    if (!known.has(id)) selectedUserIDs.delete(id);
  });
  const count = selectedUserIDs.size;
  const blocked = busy || !selectedAgentID || !agentOnline || executionReady !== true;
  detailBatch.hidden = users.length < 2;
  if (detailBatchCount) detailBatchCount.textContent = count ? `已选 ${count} 个` : "";
  [detailBatchEnable, detailBatchDisable, detailBatchDelete].forEach((button) => {
    if (button) button.disabled = blocked || !count;
  });
  if (detailSelectAll) {
    detailSelectAll.checked = count > 0 && count === users.length;
    detailSelectAll.indeterminate = count > 0 && count < users.length;
    detailSelectAll.disabled = blocked || !users.length;
  }
};

const setBusy = (next, control = null, label = "") => {
  busy = Boolean(next);
  if (busy && control) {
    if (busyControl && busyControl !== control) {
      busyControl.textContent = busyControlLabel;
      busyControl.removeAttribute("aria-busy");
    }
    busyControl = control;
    busyControlLabel = control.textContent;
    control.textContent = label || "处理中…";
    control.setAttribute("aria-busy", "true");
    busyScope = control.closest("dialog") || workspaceNode || null;
    if (busyScope) busyScope.setAttribute("aria-busy", "true");
  } else if (!busy) {
    if (busyControl) {
      busyControl.textContent = busyControlLabel;
      busyControl.removeAttribute("aria-busy");
    }
    if (busyScope) busyScope.removeAttribute("aria-busy");
    busyControl = null;
    busyControlLabel = "";
    busyScope = null;
  }
  // 只锁住原本可用的控件，解锁时原样还原；本身禁用的（如首条规则的上移）保持禁用。
  const roots = [workspaceNode, contextNode, createDialog, appendDialog, detailPanel, upstreamDialog, routeDialog, routeImportDialog, remoteSourceDialog].filter(Boolean);
  roots.forEach((root) => {
    root.querySelectorAll("button, input, textarea, select").forEach((node) => {
      if (node === agentSelect) return;
      if (agentPickerRoot && agentPickerRoot.contains(node)) return;
      if (busy) {
        if (!node.disabled) {
          node.dataset.busyLock = "true";
          node.disabled = true;
        }
      } else if (node.dataset.busyLock === "true") {
        delete node.dataset.busyLock;
        node.disabled = false;
      }
    });
  });
  if (!busy) syncSelectionActions();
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

const cachedExecution = (agentID) => {
  const cached = executionCache.get(agentID);
  if (!cached) return null;
  if (Date.now() - cached.at > EXECUTION_CACHE_MS) return null;
  return cached;
};

const rememberExecution = (agentID, execution) => {
  if (!agentID) return null;
  const entry = {
    ready: execution?.ready === true,
    online: execution?.online === true,
    at: Date.now(),
  };
  executionCache.set(agentID, entry);
  return entry;
};

const probeExecution = async (agentID) => {
  if (!agentID) return null;
  const cached = executionCache.get(agentID);
  if (cached && Date.now() - cached.at < EXECUTION_CACHE_MS) return cached;
  try {
    const payload = await panelJSON(`api/execution?agent_id=${encodeURIComponent(agentID)}`);
    return rememberExecution(agentID, payload.execution || null);
  } catch (_error) {
    return cached || null;
  }
};

const probeExecutions = async (agentIDs, onDone) => {
  const pending = agentIDs.filter((id) => {
    if (!id) return false;
    const cached = executionCache.get(id);
    return !cached || Date.now() - cached.at >= EXECUTION_CACHE_MS;
  });
  if (!pending.length) return;
  let index = 0;
  const workers = Array.from({ length: Math.min(EXECUTION_PROBE_CONCURRENCY, pending.length) }, async () => {
    while (index < pending.length) {
      const id = pending[index];
      index += 1;
      await probeExecution(id);
    }
  });
  await Promise.all(workers);
  if (typeof onDone === "function") onDone();
};

const executionMark = (state) => {
  const node = document.createElement("span");
  node.className = "agent-search-select__engine";
  node.dataset.ready = state.ready ? "true" : "false";
  node.textContent = state.ready ? "可创建" : "不可用";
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
    highlightedIndex: -1,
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
  const statusText = document.createElement("span");
  statusText.className = "agent-search-select__state";
  statusText.hidden = true;
  const label = document.createElement("span");
  label.className = "agent-search-select__label";
  const triggerEngine = document.createElement("span");
  triggerEngine.className = "agent-search-select__engine";
  triggerEngine.hidden = true;
  const chevron = document.createElement("span");
  chevron.className = "agent-search-select__chevron";
  chevron.innerHTML = '<svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" aria-hidden="true"><polyline points="6 9 12 15 18 9"/></svg>';
  trigger.append(statusDot, label, statusText, triggerEngine, chevron);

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
      picker.highlightedIndex = -1;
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
      picker.highlightedIndex = -1;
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
    const execution = picker.selected ? cachedExecution(picker.selected) : null;
    if (agent) {
      const status = getAgentStatus(agent);
      label.textContent = agentDisplayName(agent);
      label.dataset.empty = "false";
      statusDot.hidden = false;
      statusDot.className = `agent-search-select__status agent-search-select__status--${status}`;
      statusText.hidden = false;
      statusText.dataset.state = status;
      statusText.textContent = agentStatusLabel(status);
      trigger.title = agentLabel(agent);
    } else if (picker.selected) {
      label.textContent = picker.selected;
      label.dataset.empty = "false";
      statusDot.hidden = true;
      statusText.hidden = true;
      trigger.title = picker.selected;
    } else {
      label.textContent = placeholder;
      label.dataset.empty = "true";
      statusDot.hidden = true;
      statusText.hidden = true;
      trigger.title = placeholder;
    }
    if (execution && !execution.ready && agent && isAgentOnline(agent)) {
      triggerEngine.hidden = false;
      triggerEngine.dataset.ready = "false";
      triggerEngine.textContent = "不可用";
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

  const optionNodes = () => Array.from(list.querySelectorAll(".agent-search-select__option"));

  const syncHighlight = () => {
    const options = optionNodes();
    if (!options.length) {
      picker.highlightedIndex = -1;
      return;
    }
    if (picker.highlightedIndex >= options.length) picker.highlightedIndex = options.length - 1;
    options.forEach((option, index) => {
      const active = index === picker.highlightedIndex;
      option.dataset.highlighted = active ? "true" : "false";
      if (active) option.scrollIntoView({ block: "nearest" });
    });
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
      picker.highlightedIndex = -1;
      return;
    }
    items.forEach((agent) => {
      const option = document.createElement("button");
      option.type = "button";
      option.className = "agent-search-select__option";
      option.setAttribute("role", "option");
      option.setAttribute("aria-selected", agent.id === picker.selected ? "true" : "false");
      const status = getAgentStatus(agent);
      const dot = document.createElement("span");
      dot.className = `agent-search-select__status agent-search-select__status--${status}`;
      const name = document.createElement("span");
      name.className = "agent-search-select__option-name";
      name.textContent = agentDisplayName(agent);
      const meta = document.createElement("span");
      meta.className = "agent-search-select__option-meta";
      meta.textContent = [agentStatusLabel(status), timeAgo(agent.last_seen_at)].filter(Boolean).join(" · ");
      option.append(dot, name, meta);
      const execution = cachedExecution(agent.id);
      if (execution && !execution.ready && isAgentOnline(agent)) option.append(executionMark(execution));
      option.addEventListener("click", () => emitChange(agent.id));
      list.append(option);
    });
    syncHighlight();
  };

  picker.close = () => {
    picker.open = false;
    picker.search = "";
    picker.statusFilter = "";
    picker.sortBy = "last_seen";
    picker.highlightedIndex = -1;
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

  const openDropdown = () => {
    if (picker.disabled) return;
    picker.open = true;
    picker.highlightedIndex = -1;
    dropdown.hidden = false;
    trigger.setAttribute("aria-expanded", "true");
    renderList();
    searchInput.focus();
    probeExecutions(filteredAgents().slice(0, 12).map((agent) => agent.id), () => {
      if (picker.open) renderList();
      syncTrigger();
    });
  };

  trigger.addEventListener("click", () => {
    if (picker.disabled) return;
    if (picker.open) {
      picker.close();
      return;
    }
    openDropdown();
  });

  trigger.addEventListener("keydown", (event) => {
    if (event.key === "ArrowDown" || event.key === "ArrowUp") {
      event.preventDefault();
      if (!picker.open) openDropdown();
    }
  });

  searchInput.addEventListener("input", () => {
    picker.search = searchInput.value;
    picker.highlightedIndex = 0;
    renderList();
  });

  const handleDropdownKeydown = (event) => {
    if (!picker.open) return;
    const options = optionNodes();
    if (event.key === "Escape") {
      event.preventDefault();
      picker.close();
      trigger.focus();
      return;
    }
    if (event.key === "ArrowDown") {
      event.preventDefault();
      if (!options.length) return;
      picker.highlightedIndex = picker.highlightedIndex < options.length - 1 ? picker.highlightedIndex + 1 : 0;
      syncHighlight();
      return;
    }
    if (event.key === "ArrowUp") {
      event.preventDefault();
      if (!options.length) return;
      picker.highlightedIndex = picker.highlightedIndex > 0 ? picker.highlightedIndex - 1 : options.length - 1;
      syncHighlight();
      return;
    }
    if (event.key === "Home" && document.activeElement !== searchInput) {
      event.preventDefault();
      if (!options.length) return;
      picker.highlightedIndex = 0;
      syncHighlight();
      return;
    }
    if (event.key === "End" && document.activeElement !== searchInput) {
      event.preventDefault();
      if (!options.length) return;
      picker.highlightedIndex = options.length - 1;
      syncHighlight();
      return;
    }
    if (event.key === "Enter" && !event.isComposing) {
      const target = picker.highlightedIndex >= 0 ? options[picker.highlightedIndex] : options[0];
      if (target && document.activeElement === searchInput) {
        event.preventDefault();
        target.click();
        trigger.focus();
      }
    }
  };

  searchInput.addEventListener("keydown", handleDropdownKeydown);
  dropdown.addEventListener("keydown", handleDropdownKeydown);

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

const syncProbeAgentSelect = () => {
  if (!upstreamProbeAgentSelect) return;
  const onlineAgents = agentsCache.filter(isAgentOnline);
  const pool = onlineAgents.length ? onlineAgents : agentsCache;
  if (!pool.some((agent) => agent && agent.id === selectedProbeAgentID)) {
    selectedProbeAgentID = (selectedAgentID && pool.some((agent) => agent.id === selectedAgentID))
      ? selectedAgentID
      : (pool[0] ? pool[0].id : "");
  }
  upstreamProbeAgentSelect.replaceChildren();
  if (!pool.length) {
    const opt = document.createElement("option");
    opt.value = "";
    opt.textContent = "暂无可用探测节点";
    upstreamProbeAgentSelect.append(opt);
    upstreamProbeAgentSelect.disabled = true;
    return;
  }
  upstreamProbeAgentSelect.disabled = false;
  pool.forEach((agent) => {
    const opt = document.createElement("option");
    opt.value = agent.id;
    opt.textContent = agentLabel(agent);
    upstreamProbeAgentSelect.append(opt);
  });
  upstreamProbeAgentSelect.value = selectedProbeAgentID;
};

if (upstreamProbeAgentSelect) {
  upstreamProbeAgentSelect.addEventListener("change", () => {
    selectedProbeAgentID = upstreamProbeAgentSelect.value || "";
  });
}

const probeAgentID = () => selectedProbeAgentID || selectedAgentID || "";

const isSS2022 = (method) => String(method || "").startsWith("2022-");
const isAnyTLSListen = (listen) => Boolean(listen && (listen.protocol === "anytls" || listen.family === "anytls"));
const isIPAddress = (value) => {
  const host = String(value || "").trim().replace(/^\[|\]$/g, "");
  if (!host) return false;
  if (host.includes(":")) return true;
  return /^\d{1,3}(\.\d{1,3}){3}$/.test(host);
};

const notify = (message, tone = "success") => {
  if (!message) return;
  if (window.NREUI && typeof window.NREUI.toast === "function") {
    window.NREUI.toast(message, tone);
    return;
  }
  showStatus(message, tone === "danger");
};

const copyText = async (text) => {
  const value = String(text || "");
  if (!value) throw new Error("没有可复制的内容");
  try {
    if (navigator.clipboard && navigator.clipboard.writeText) {
      await navigator.clipboard.writeText(value);
      return;
    }
  } catch (_error) {
    // Fall back to a selected textarea; iframe panels often deny clipboard.
  }
  const area = document.createElement("textarea");
  area.value = value;
  area.setAttribute("readonly", "");
  area.style.cssText = "position:fixed;left:-9999px;top:0";
  document.body.append(area);
  area.focus();
  area.select();
  const ok = document.execCommand("copy");
  area.remove();
  if (!ok) throw new Error("当前环境无法复制");
};

const markCopied = (button) => {
  if (!button) return;
  const original = button.dataset.copyLabel || button.textContent;
  button.dataset.copyLabel = original;
  button.textContent = "已复制";
  notify("已复制。", "success");
  window.setTimeout(() => {
    if (button.textContent === "已复制") button.textContent = original;
  }, 1600);
};

const showContext = (kind) => {
  const isUndeployed = kind === "undeployed";
  if (contextNode) contextNode.hidden = !isUndeployed;
  if (undeployedNode) undeployedNode.hidden = !isUndeployed;
  const isNodeContext = Boolean(kind && !isUndeployed);
  if (nodeContextNode) nodeContextNode.hidden = !isNodeContext;
  if (nodeEmpty) nodeEmpty.hidden = kind !== "empty";
  if (offlineNode) offlineNode.hidden = kind !== "offline";
  if (executionUnavailableNode) executionUnavailableNode.hidden = kind !== "execution-unavailable";
};

const setListenLoading = (loading) => {
  if (listenLoading) listenLoading.hidden = !loading;
  if (loading && listenError) listenError.hidden = true;
  syncListPanel();
};

const showListenError = (message) => {
  if (!listenError) return;
  if (listenErrorDesc) listenErrorDesc.textContent = message || "暂时无法读取监听列表。刷新页面，或稍后重试。";
  listenError.hidden = false;
  syncListPanel();
};

const hideListenError = () => {
  if (listenError) listenError.hidden = true;
};

const showRoutingError = (message) => {
  if (!routingError) return;
  if (routingErrorDesc) routingErrorDesc.textContent = message || "暂时无法读取规则与上游。刷新页面，或稍后重试。";
  if (rulesTable) rulesTable.hidden = true;
  if (upstreamsTable) upstreamsTable.hidden = true;
  if (routeEmpty) routeEmpty.hidden = true;
  if (upstreamEmpty) upstreamEmpty.hidden = true;
  routingError.hidden = false;
};

const hideRoutingError = () => {
  if (routingError) routingError.hidden = true;
};

const methodLabel = (method) => METHOD_LABELS[String(method || "")] || String(method || "");
const listenMethodLabel = (listen) => (isAnyTLSListen(listen) ? "AnyTLS" : methodLabel(listen && listen.method));
const listenProtocolBadge = (listen) => {
  if (isAnyTLSListen(listen)) return { text: "AnyTLS", tone: "info" };
  if (isSS2022(listen && listen.method)) return { text: "SS2022", tone: "info" };
  return { text: "Shadowsocks", tone: "plain" };
};

const defaultUserName = (id) => {
  const value = String(id || "");
  const prefix = "acct-";
  if (!value.startsWith(prefix)) return value;
  const trimmed = value.slice(prefix.length);
  if (!trimmed) return value;
  return `user-${trimmed}`;
};

const listenTitle = (listen) => {
  const port = listen && listen.port != null ? String(listen.port) : "";
  const users = (listen && listen.users) || [];
  const user = users[0];
  const name = String((user && user.name) || "").trim();
  if (!name || name === defaultUserName(user && user.id)) return port;
  return `${name} · ${port}`;
};

const listenHostPort = (listen) => {
  if (listen && listen.host_port) return String(listen.host_port);
  const user = ((listen && listen.users) || []).find((item) => item && item.host_port);
  return user ? String(user.host_port) : "";
};

const listenShareHost = (listen) => {
  const hostPort = listenHostPort(listen);
  if (!hostPort) return "";
  if (hostPort.startsWith("[")) {
    const end = hostPort.indexOf("]");
    return end > 0 ? hostPort.slice(1, end) : hostPort;
  }
  const index = hostPort.lastIndexOf(":");
  return index > 0 ? hostPort.slice(0, index) : hostPort;
};

const renderExecutionBadge = (execution) => {
  if (!executionStatus) return;
  if (!execution || execution.ready) {
    executionStatus.hidden = true;
    executionStatus.textContent = "";
    delete executionStatus.dataset.ready;
    return;
  }
  executionStatus.hidden = false;
  executionStatus.dataset.ready = "false";
  executionStatus.textContent = "暂时无法执行";
};

const markSelectedCards = () => {
  if (!listNode) return;
  listNode.querySelectorAll(".listen-card").forEach((card) => {
    const selected = Boolean(openListenID) && card.dataset.id === openListenID;
    card.dataset.selected = selected ? "true" : "false";
    if (selected) card.setAttribute("aria-current", "true");
    else card.removeAttribute("aria-current");
  });
};

const resetDetailPrompt = () => {
  renamingUserID = "";
  listenEditBaseline = "";
  if (detailTitle) detailTitle.textContent = "监听详情";
  if (detailBadges) detailBadges.replaceChildren();
  if (detailMeta) {
    detailMeta.textContent = "";
    detailMeta.hidden = true;
  }
  selectedUserIDs.clear();
  if (detailBatch) detailBatch.hidden = true;
  if (detailBatchCount) detailBatchCount.textContent = "";
  if (detailSelectAll) {
    detailSelectAll.checked = false;
    detailSelectAll.indeterminate = false;
  }
  if (detailUsers) detailUsers.replaceChildren();
  if (detailActions) detailActions.replaceChildren();
  if (detailSummary) {
    detailSummary.replaceChildren();
    detailSummary.hidden = true;
  }
  if (detailUsersCount) detailUsersCount.textContent = "0";
  if (detailUsersHint) detailUsersHint.hidden = true;
  if (listenConfigReadonly) listenConfigReadonly.replaceChildren();
  if (listenDangerZone) listenDangerZone.replaceChildren();
  if (listenEditForm) listenEditForm.reset();
  showModalError(listenEditError, "");
  clearFormErrors(listenEditForm);
  showDetailStatus("", false);
};

const syncListPanel = () => {
  const hasListens = listNode && listNode.children.length > 0;
  const isRouting = activeTab === "routing";
  const canOperate = Boolean(selectedAgentID && agentOnline && executionReady === true);
  const loading = Boolean(listenLoading && !listenLoading.hidden);
  const failed = Boolean(listenError && !listenError.hidden);
  const nodeBlocked = Boolean(nodeContextNode && !nodeContextNode.hidden);
  if (emptyNode) emptyNode.hidden = isRouting || !canOperate || hasListens || loading || failed || nodeBlocked;
  if (createToggle) createToggle.hidden = isRouting || !Boolean(selectedAgentID && agentOnline);
};

const closeCreate = () => {
  releaseDraft(createDialog);
  showModalError(createError, "");
  clearFormErrors(createForm);
  if (createForm) createForm.reset();
  if (advancedKeys) advancedKeys.open = false;
  if (createDialog && createDialog.open) createDialog.close();
  syncListPanel();
};

const requestCloseCreate = () => requestCloseDraft(createDialog, closeCreate);

const methodInput = () => (createForm ? createForm.querySelector('select[name="method"]') : null);

const syncServerPskField = () => {
  const method = methodInput() ? methodInput().value : "";
  if (serverPskField) serverPskField.hidden = !isSS2022(method);
};

const populateCertificateSelect = (select, selectedID = "", errorMessage = "") => {
  if (!select) return;
  select.replaceChildren();
  const usable = publicCertificates.filter((item) => item && item.enabled && item.material_available);
  const prompt = document.createElement("option");
  prompt.value = "";
  prompt.textContent = usable.length ? "请选择服务端证书" : errorMessage || "没有可选服务端证书";
  select.append(prompt);
  usable.forEach((item) => {
    const option = document.createElement("option");
    option.value = String(item.id);
    option.textContent = `${item.domain} (#${item.id})`;
    select.append(option);
  });
  if (selectedID && !usable.some((item) => String(item.id) === String(selectedID))) {
    const current = document.createElement("option");
    current.value = String(selectedID);
    current.textContent = `当前证书 (#${selectedID})`;
    select.append(current);
  }
  if (selectedID) select.value = String(selectedID);
};

const renderCertificateOptions = (errorMessage = "") => {
  populateCertificateSelect(createCertificate, "", errorMessage);
};

const loadPublicCertificates = async () => {
  publicCertificates = [];
  if (!selectedAgentID) {
    renderCertificateOptions();
    return;
  }
  try {
    const payload = await panelJSON(`api/public-certificates?agent_id=${encodeURIComponent(selectedAgentID)}&listener_binding=1`);
    publicCertificates = payload.certificates || [];
  } catch (error) {
    renderCertificateOptions(errorText(error, "暂时无法读取服务端证书，请重新打开对话框重试。"));
    return;
  }
  renderCertificateOptions();
};

const syncCreateProtocol = () => {
  const anytls = createProtocol && createProtocol.value === "anytls";
  if (createMethodField) createMethodField.hidden = anytls;
  if (createCertificateField) createCertificateField.hidden = !anytls;
  if (createAnyTLSPasswordField) createAnyTLSPasswordField.hidden = !anytls;
  if (createListenNote) createListenNote.textContent = anytls
    ? "每个用户使用自己的密码连接。选择自签证书时，客户端需信任该证书。"
    : "同一节点上端口不能重复。推荐使用 SS2022，支持在同端口下追加多个独立用户。";
  if (anytlsPadding) {
    anytlsPadding.hidden = !anytls;
    if (!anytls) anytlsPadding.open = false;
  }
  if (advancedKeys) advancedKeys.hidden = anytls;
  if (createPortLabel) createPortLabel.textContent = anytls ? "监听端口（仅 TCP）" : "监听端口（TCP + UDP）";
  if (!anytls) syncServerPskField();
};

const resetAnyTLSPadding = (node) => {
  if (node && node.value !== DEFAULT_ANYTLS_PADDING) node.value = DEFAULT_ANYTLS_PADDING;
};

const fillDefaults = (defaults) => {
  if (!createForm || !defaults) return;
  createForm.querySelector('input[name="name"]').value = "";
  createForm.querySelector('select[name="method"]').value = defaults.method || "2022-blake3-aes-128-gcm";
  createForm.querySelector('input[name="port"]').value = defaults.port || "";
  createForm.querySelector('input[name="password"]').value = "";
  createForm.querySelector('input[name="server_psk"]').value = "";
  if (advancedKeys) advancedKeys.open = false;
  if (createProtocol) createProtocol.value = "shadowsocks";
  resetAnyTLSPadding(createPadding);
  syncCreateProtocol();
  syncServerPskField();
};

const openCreate = async () => {
  if (!agentOnline) return;
  try {
    const payload = await panelJSON(`api/defaults?agent_id=${encodeURIComponent(selectedAgentID)}`);
    fillDefaults(payload.defaults);
    await loadPublicCertificates();
  } catch (error) {
    showStatus(errorText(error, "暂时无法读取默认值，请稍后重试。"), true);
    return;
  }
  if (createDialog) {
    clearFormErrors(createForm);
    showModalError(createError, "");
    trackDraft(createDialog, createForm, closeCreate);
    createDialog._returnFocus = document.activeElement;
    if (createDialog.open) createDialog.close();
    createDialog.showModal();
    const nameInput = createForm ? createForm.querySelector('input[name="name"]') : null;
    if (nameInput) nameInput.focus();
  }
};

const qrDataURL = (user) => {
  if (user && user.qr_png_base64) return `data:image/png;base64,${user.qr_png_base64}`;
  return "";
};

const qrFallbackURL = (user) => (user && user.id ? `api/users/${encodeURIComponent(user.id)}/qr.png` : "");

let pendingQRURI = "";
let pendingQRUser = null;

const bindQRImage = (img, user) => {
  if (!img) return;
  img.alt = String(user && user.uri || "").startsWith("anytls://") ? "anytls:// 二维码" : "ss:// 二维码";
  img.hidden = false;
  const data = qrDataURL(user);
  const fallback = qrFallbackURL(user);
  const fail = () => {
    if (fallback && !img.dataset.fallbackUsed) {
      img.dataset.fallbackUsed = "true";
      img.src = fallback;
      return;
    }
    img.hidden = true;
  };
  img.onerror = fail;
  if (data) img.src = data;
  else if (fallback) {
    img.dataset.fallbackUsed = "true";
    img.src = fallback;
  } else {
    img.hidden = true;
  }
};

const qrButton = (user) => {
  const button = document.createElement("button");
  button.type = "button";
  button.className = "ui-btn ui-btn--secondary ui-btn--sm";
  button.textContent = "二维码";
  button.addEventListener("click", () => openQR(user));
  return button;
};

const openQR = (user) => {
  if (!qrDialog || typeof qrDialog.showModal !== "function") return;
  pendingQRUser = user || null;
  pendingQRURI = user && user.uri ? String(user.uri) : "";
  if (qrTitle) qrTitle.textContent = (user && (user.name || user.id)) || "二维码";
  if (qrCaption) {
    qrCaption.textContent = (user && user.host_port) || "";
    qrCaption.hidden = !qrCaption.textContent;
  }
  if (qrURIPreview) {
    qrURIPreview.value = pendingQRURI;
    qrURIPreview.hidden = !pendingQRURI;
  }
  if (qrImage) {
    delete qrImage.dataset.fallbackUsed;
    bindQRImage(qrImage, user);
  }
  if (qrCopy) qrCopy.textContent = pendingQRURI.startsWith("anytls://") ? "复制 anytls://" : "复制 ss://";
  if (qrDownload) qrDownload.hidden = !qrDataURL(user) && !qrFallbackURL(user);
  if (qrDialog.open) qrDialog.close();
  qrDialog.showModal();
};

if (qrURIPreview) {
  qrURIPreview.addEventListener("click", () => qrURIPreview.select());
}
if (qrDownload) {
  qrDownload.addEventListener("click", () => {
    if (!pendingQRUser) return;
    const href = qrDataURL(pendingQRUser) || (qrImage && !qrImage.hidden ? qrImage.src : "") || qrFallbackURL(pendingQRUser);
    if (!href) return;
    const safeName = String(pendingQRUser.name || pendingQRUser.id || "qrcode").replace(/[^a-zA-Z0-9._-]+/g, "-");
    const anchor = document.createElement("a");
    anchor.href = href;
    anchor.download = `${safeName}-qr.png`;
    document.body.append(anchor);
    anchor.click();
    anchor.remove();
  });
}

const renderStatusPill = (text, on, tone = "") => {
  const status = document.createElement("span");
  const variant = tone || (on ? "success" : "warning");
  status.className = `ui-badge ui-badge--${variant}`;
  status.textContent = text;
  return status;
};

const copyURIButton = (user, customLabel = "") => {
  const copy = document.createElement("button");
  copy.type = "button";
  copy.className = "ui-btn ui-btn--sm";
  const isAnyTLS = String(user && user.uri || "").startsWith("anytls://");
  copy.textContent = customLabel || (isAnyTLS ? "复制 anytls://" : "复制 ss://");
  copy.title = `复制用户 ${user && (user.name || user.id) || ""} 的 ${isAnyTLS ? "anytls://" : "ss://"} 链接`;
  copy.addEventListener("click", async () => {
    try {
      await copyText(user.uri);
      markCopied(copy);
    } catch (error) {
      showFeedback(errorText(error), true);
    }
  });
  return copy;
};

const shareHint = (user) => {
  const hint = document.createElement("p");
  hint.className = "ui-help-text listen-share-hint";
  hint.textContent = user.enabled
    ? (user.reason || "暂时无法分享")
    : "停用后无法导入。再启用即可复制链接。";
  return hint;
};

const renderShare = (user) => {
  const wrap = document.createElement("div");
  wrap.className = "share-strip";
  if (user.share_available && user.uri) {
    wrap.append(copyURIButton(user), qrButton(user));
  } else {
    wrap.append(shareHint(user));
  }
  return wrap;
};

const renameUser = async (user, nextName, control = null) => {
  if (busy || !canMutate()) return;
  const trimmed = String(nextName || "").trim();
  if (!trimmed) {
    showFeedback("请填写显示名称。", true);
    return;
  }
  if (trimmed === String(user.name || "").trim()) {
    renamingUserID = "";
    refreshOpenDetail();
    return;
  }
  setBusy(true, control, "保存中…");
  try {
    await sendPluginJSON(`api/users/${encodeURIComponent(user.id)}/rename`, mutateBody({ name: trimmed }));
    renamingUserID = "";
    await refreshWorkspaceInPlace();
    showFeedback(`已重命名为「${trimmed}」。`, false);
  } catch (error) {
    showFeedback(errorText(error, "重命名失败，请检查名称后重试。"), true);
  } finally {
    setBusy(false);
  }
};

const userManageButtons = (user, listen = null) => {
  const actions = document.createElement("div");
  actions.className = "account-actions";
  const rename = document.createElement("button");
  rename.type = "button";
  rename.className = "ui-btn ui-btn--ghost ui-btn--sm";
  rename.dataset.mutate = "true";
  rename.textContent = "重命名";
  rename.addEventListener("click", () => {
    renamingUserID = user.id;
    refreshOpenDetail();
    const input = detailUsers ? detailUsers.querySelector(`[data-rename-input="${CSS.escape(user.id)}"]`) : null;
    if (input) {
      input.focus();
      input.select();
    }
  });
  const rotate = document.createElement("button");
  rotate.type = "button";
  rotate.className = "ui-btn ui-btn--ghost ui-btn--sm";
  rotate.dataset.mutate = "true";
  rotate.textContent = "轮换密钥";
  rotate.addEventListener("click", (event) => mutateUser(user, "rotate", true, event.currentTarget));
  const remove = document.createElement("button");
  remove.type = "button";
  remove.className = "ui-btn ui-btn--ghost ui-btn--sm btn-danger-text";
  remove.dataset.mutate = "true";
  remove.textContent = "删除用户";
  const lastUser = Boolean(listen && (listen.users || []).length <= 1);
  remove.addEventListener("click", (event) => mutateUser(user, "delete", true, event.currentTarget, { lastUser }));
  actions.append(rename, rotate, remove);
  return actions;
};

const renderUser = (user, { manage = false, compact = false, listen = null } = {}) => {
  const article = document.createElement("article");
  article.className = compact ? "account account--compact" : "account";
  article.dataset.id = user.id;
  article.dataset.enabled = user.enabled ? "true" : "false";
  const head = document.createElement("div");
  head.className = "account-head";
  const identity = document.createElement("div");
  identity.className = "account-identity";
  if (manage && listen && (listen.users || []).length >= 2) {
    const box = document.createElement("input");
    box.type = "checkbox";
    box.className = "account-select";
    box.checked = selectedUserIDs.has(user.id);
    box.setAttribute("aria-label", `选择 ${user.name || user.id}`);
    box.addEventListener("change", () => {
      if (box.checked) selectedUserIDs.add(user.id);
      else selectedUserIDs.delete(user.id);
      syncBatchActions();
    });
    identity.append(box);
  }
  if (manage && renamingUserID === user.id) {
    const form = document.createElement("form");
    form.className = "account-rename-form";
    const input = document.createElement("input");
    input.type = "text";
    input.className = "ui-input";
    input.value = user.name || "";
    input.placeholder = "显示名称";
    input.autocomplete = "off";
    input.spellcheck = false;
    input.dataset.renameInput = user.id;
    input.setAttribute("aria-label", "用户新显示名称");
    const save = document.createElement("button");
    save.type = "submit";
    save.className = "ui-btn ui-btn--sm";
    save.textContent = "保存";
    const cancel = document.createElement("button");
    cancel.type = "button";
    cancel.className = "ui-btn ui-btn--ghost ui-btn--sm";
    cancel.textContent = "取消";
    cancel.addEventListener("click", () => {
      renamingUserID = "";
      refreshOpenDetail();
    });
    input.addEventListener("keydown", (event) => {
      if (event.key === "Escape") {
        event.preventDefault();
        event.stopPropagation();
        renamingUserID = "";
        refreshOpenDetail();
      }
    });
    form.addEventListener("submit", (event) => {
      event.preventDefault();
      renameUser(user, input.value, save);
    });
    form.append(input, save, cancel);
    identity.append(form);
  } else {
    const name = document.createElement("strong");
    name.textContent = user.name || user.id;
    identity.append(name, renderStatusPill(user.enabled ? "启用" : "已停用", user.enabled, user.enabled ? "success" : "plain"));
  }
  head.append(identity);
  if (manage) {
    const right = document.createElement("div");
    right.className = "account-head__right";
    const sw = document.createElement("label");
    sw.className = "ui-switch ui-switch--sm";
    sw.title = user.enabled ? `停用 ${user.name || user.id}` : `启用 ${user.name || user.id}`;
    const input = document.createElement("input");
    input.type = "checkbox";
    input.className = "ui-switch__input";
    input.setAttribute("role", "switch");
    input.checked = Boolean(user.enabled);
    input.dataset.mutate = "true";
    input.setAttribute("aria-label", `${user.enabled ? "停用" : "启用"}用户 ${user.name || user.id}`);
    input.addEventListener("change", () => {
      const nextAction = input.checked ? "enable" : "disable";
      mutateUser(user, nextAction, false, null, { instantToggle: true, checkbox: input });
    });
    const track = document.createElement("span");
    track.className = "ui-switch__track";
    track.setAttribute("aria-hidden", "true");
    sw.append(input, track);
    right.append(sw);
    head.append(right);
  }
  article.append(head);
  if (manage) {
    const ops = document.createElement("div");
    ops.className = "account-ops";
    ops.append(renderShare(user), userManageButtons(user, listen));
    article.append(ops);
  } else {
    article.append(renderShare(user));
  }
  return article;
};

const primaryUser = (listen) => {
  const users = (listen && listen.users) || [];
  return users.find((user) => user && user.enabled && user.share_available && user.uri) || users[0] || null;
};

const listenFooterActions = (listen) => {
  const actions = document.createElement("div");
  actions.className = "dialog-actions listen-detail-actions";
  // 危险操作放左侧，与常用操作拉开距离；常用的追加用户放在最右。
  const remove = document.createElement("button");
  remove.type = "button";
  remove.className = "ui-btn ui-btn--danger-soft ui-btn--sm";
  remove.dataset.mutate = "true";
  remove.textContent = "删除监听";
  remove.addEventListener("click", (event) => deleteListen(listen, event.currentTarget));
  actions.append(remove);
  const spacer = document.createElement("span");
  spacer.className = "ui-spacer";
  spacer.setAttribute("aria-hidden", "true");
  actions.append(spacer);
  if (isSS2022(listen.method)) {
    const rotateServer = document.createElement("button");
    rotateServer.type = "button";
    rotateServer.className = "ui-btn ui-btn--ghost ui-btn--sm";
    rotateServer.dataset.mutate = "true";
    rotateServer.textContent = "轮换 Server PSK";
    rotateServer.addEventListener("click", (event) => rotateServerPSK(listen, event.currentTarget));
    actions.append(rotateServer);
  }
  if (isSS2022(listen.method) || isAnyTLSListen(listen)) {
    const append = document.createElement("button");
    append.type = "button";
    append.className = "ui-btn ui-btn--sm";
    append.dataset.mutate = "true";
    append.textContent = "追加用户";
    append.addEventListener("click", () => appendUser(listen));
    actions.append(append);
  }
  return actions;
};

const renderListen = (listen) => {
  const card = document.createElement("article");
  card.className = "ui-card listen-card";
  card.dataset.id = listen.id;
  card.dataset.bound = listen.bound ? "true" : "false";
  card.dataset.protocol = isAnyTLSListen(listen) ? "anytls" : "shadowsocks";
  const selected = Boolean(openListenID) && listen.id === openListenID;
  card.dataset.selected = selected ? "true" : "false";
  if (selected) card.setAttribute("aria-current", "true");

  const head = document.createElement("div");
  head.className = "listen-card__head";
  const titleRow = document.createElement("div");
  titleRow.className = "listen-card__title-row";
  const title = document.createElement("h3");
  title.className = "listen-card__title";
  title.textContent = listenTitle(listen);
  const badges = document.createElement("div");
  badges.className = "listen-card__badges";
  const protoBadge = listenProtocolBadge(listen);
  const protoNode = document.createElement("span");
  protoNode.className = `ui-badge ui-badge--${protoBadge.tone}`;
  protoNode.textContent = protoBadge.text;
  const statusLabel = listen.bound ? "运行中" : (listen.certificate_pending ? "等待证书" : "未生效");
  badges.append(protoNode, renderStatusPill(statusLabel, listen.bound));
  titleRow.append(title, badges);

  const meta = document.createElement("p");
  meta.className = "listen-card__meta";
  const users = listen.users || [];
  const enabledUsers = users.filter((user) => user && user.enabled).length;
  const userText = !users.length
    ? "暂无用户"
    : enabledUsers === users.length
      ? `${users.length} 个用户`
      : `${enabledUsers}/${users.length} 个用户启用`;
  meta.textContent = [listenMethodLabel(listen), userText].filter(Boolean).join(" · ");
  head.append(titleRow, meta);
  card.append(head);

  const endpoint = document.createElement("div");
  endpoint.className = "listen-endpoint";
  const address = document.createElement("span");
  address.className = "listen-endpoint__address";
  address.textContent = listenHostPort(listen) || `0.0.0.0:${listen.port}`;
  address.title = address.textContent;
  const tags = document.createElement("div");
  tags.className = "listen-endpoint__tags";
  const protocol = document.createElement("span");
  protocol.className = "ui-badge ui-badge--plain listen-endpoint__protocol";
  protocol.textContent = isAnyTLSListen(listen) ? "仅 TCP" : "TCP + UDP";
  tags.append(protocol);
  if (isAnyTLSListen(listen) && listen.certificate_domain) {
    const cert = document.createElement("span");
    cert.className = "ui-badge ui-badge--plain listen-endpoint__cert";
    cert.textContent = listen.certificate_domain;
    cert.title = `服务端证书域名：${listen.certificate_domain}`;
    tags.append(cert);
  }
  endpoint.append(address, tags);
  card.append(endpoint);

  if (users.length > 0) {
    const preview = document.createElement("div");
    preview.className = "listen-card__users";
    users.slice(0, 3).forEach((user) => {
      const chip = document.createElement("span");
      chip.className = "listen-user-chip";
      chip.dataset.enabled = user.enabled ? "true" : "false";
      chip.textContent = user.name || user.id;
      chip.title = `${user.name || user.id}${user.enabled ? "" : "（已停用）"}`;
      preview.append(chip);
    });
    if (users.length > 3) {
      const more = document.createElement("span");
      more.className = "listen-user-chip";
      more.textContent = `+${users.length - 3}`;
      preview.append(more);
    }
    card.append(preview);
  }

  if (!listen.bound) {
    const note = document.createElement("p");
    note.className = "listen-binding-note";
    note.textContent = listen.certificate_pending ? "等待节点确认证书，确认后即可分享。" : "未生效：端口尚未绑定，等节点应用后再分享。";
    card.append(note);
  }

  const actions = document.createElement("div");
  actions.className = "listen-card__actions";
  const first = primaryUser(listen);
  const multiUser = users.length > 1;
  if (first && first.share_available && first.uri) {
    const copyLabel = multiUser ? `复制 ${first.name || first.id}` : "";
    const copy = copyURIButton(first, copyLabel);
    copy.addEventListener("click", (event) => event.stopPropagation());
    const qr = qrButton(first);
    qr.addEventListener("click", (event) => event.stopPropagation());
    actions.append(copy, qr);
  } else if (first && listen.bound) {
    actions.append(shareHint(first));
  } else if (!first) {
    const hint = document.createElement("p");
    hint.className = "ui-help-text listen-share-hint";
    hint.textContent = isSS2022(listen.method) || isAnyTLSListen(listen) ? "还没有用户，打开管理追加。" : "没有可用账号，可删除后重建。";
    actions.append(hint);
  }
  const open = document.createElement("button");
  open.type = "button";
  open.className = "ui-btn ui-btn--ghost ui-btn--sm listen-card__manage";
  open.textContent = multiUser ? `管理 ${users.length} 个用户` : "管理";
  open.setAttribute("aria-label", `管理 ${listenTitle(listen)}`);
  open.addEventListener("click", (event) => {
    event.stopPropagation();
    openDetail(listen);
  });
  actions.append(open);
  card.append(actions);
  card.addEventListener("click", (event) => {
    if (event.target.closest("button")) return;
    if (window.getSelection && String(window.getSelection())) return;
    openDetail(listen);
  });
  return card;
};

const closeDetail = () => {
  openListenID = "";
  activeDetailTab = "users";
  resetDetailPrompt();
  markSelectedCards();
  if (detailPanel && detailPanel.open) detailPanel.close();
};

const renderDetailSummary = (listen) => {
  if (!detailSummary) return;
  detailSummary.replaceChildren();
  const hostPort = listenHostPort(listen) || `0.0.0.0:${listen.port}`;
  const rows = [
    ["连接地址", hostPort, true],
    ["传输协议", isAnyTLSListen(listen) ? "仅 TCP" : "TCP + UDP", false],
  ];
  if (isAnyTLSListen(listen) && listen.certificate_domain) {
    rows.push(["服务端证书", listen.certificate_domain, true]);
  }
  const list = document.createElement("dl");
  list.className = "detail-summary__list";
  rows.forEach(([term, value, mono]) => {
    const item = document.createElement("div");
    item.className = "detail-summary__item";
    const dt = document.createElement("dt");
    dt.textContent = term;
    const dd = document.createElement("dd");
    if (mono) dd.className = "ui-mono";
    dd.textContent = value;
    dd.title = value;
    item.append(dt, dd);
    list.append(item);
  });
  const copy = document.createElement("button");
  copy.type = "button";
  copy.className = "ui-btn ui-btn--secondary ui-btn--sm";
  copy.textContent = "复制地址";
  copy.addEventListener("click", async () => {
    try {
      await copyText(hostPort);
      markCopied(copy);
    } catch (error) {
      showFeedback(errorText(error), true);
    }
  });
  detailSummary.append(list, copy);
  if (!listen.bound) {
    const note = document.createElement("p");
    note.className = "listen-binding-note detail-summary__note";
    note.textContent = listen.certificate_pending ? "等待节点确认证书，确认后即可分享。" : "未生效：端口尚未在节点上绑定，客户端暂时连不上；节点应用后自动生效。";
    detailSummary.append(note);
  }
  detailSummary.hidden = false;
};

// 直接读取控件值，避免 setBusy(true) 临时禁用表单字段时 FormData 忽略值导致基准变空。
const listenEditSnapshot = () => JSON.stringify({
  port: String(listenEditPort ? listenEditPort.value : "").trim(),
  certificate_id: listenEditAnyTLSFields && !listenEditAnyTLSFields.hidden && listenEditCertificate ? String(listenEditCertificate.value || "") : "",
  padding_scheme: listenEditAnyTLSFields && !listenEditAnyTLSFields.hidden && listenEditPadding ? String(listenEditPadding.value || "") : "",
});

const syncListenEditButtons = () => {
  if (!listenEditForm || !listenEditSubmit) return;
  const dirty = Boolean(listenEditBaseline) && listenEditSnapshot() !== listenEditBaseline;
  const blocked = busy || !selectedAgentID || !agentOnline || executionReady !== true;
  listenEditSubmit.disabled = blocked || !dirty;
  if (listenEditReset) listenEditReset.disabled = busy || !dirty;
};

const populateListenConfig = (listen) => {
  if (!listen) return;
  const anytls = isAnyTLSListen(listen);
  if (listenConfigReadonly) {
    listenConfigReadonly.replaceChildren();
    const grid = document.createElement("dl");
    grid.className = "drawer-info-card__grid";
    const items = [
      ["协议类型", anytls ? "AnyTLS" : "Shadowsocks"],
      [anytls ? "证书域名" : "加密方式", anytls ? (listen.certificate_domain || `#${listen.certificate_id || "—"}`) : methodLabel(listen.method)],
    ];
    items.forEach(([term, value]) => {
      const wrap = document.createElement("div");
      wrap.className = "detail-summary__item";
      const dt = document.createElement("dt");
      dt.textContent = term;
      const dd = document.createElement("dd");
      dd.textContent = value;
      wrap.append(dt, dd);
      grid.append(wrap);
    });
    const note = document.createElement("p");
    note.className = "ui-help-text drawer-info-card__note";
    note.textContent = "协议与加密方式创建后不可修改；如需切换协议或加密算法，请新增监听。";
    listenConfigReadonly.append(grid, note);
  }
  if (listenEditPortLabel) listenEditPortLabel.textContent = anytls ? "监听端口（仅 TCP）" : "监听端口（TCP + UDP）";
  if (listenEditPort) listenEditPort.value = listen.port != null ? String(listen.port) : "";
  if (listenEditAnyTLSFields) listenEditAnyTLSFields.hidden = !anytls;
  if (anytls) {
    populateCertificateSelect(listenEditCertificate, listen.certificate_id ? String(listen.certificate_id) : "");
    if (listenEditPadding) listenEditPadding.value = listen.padding_scheme || DEFAULT_ANYTLS_PADDING;
  }
  showModalError(listenEditError, "");
  clearFormErrors(listenEditForm);
  listenEditBaseline = listenEditSnapshot();
  syncListenEditButtons();

  if (listenDangerZone) {
    listenDangerZone.replaceChildren();
    if (isSS2022(listen.method)) {
      const row = document.createElement("div");
      row.className = "drawer-danger-item";
      const copy = document.createElement("div");
      copy.className = "drawer-danger-item__copy";
      const h = document.createElement("p");
      h.className = "drawer-danger-item__title";
      h.textContent = "轮换 Server PSK";
      const p = document.createElement("p");
      p.className = "drawer-danger-item__desc";
      p.textContent = "生成新的服务端密钥，该端口所有用户的旧链接会立即失效。";
      copy.append(h, p);
      const btn = document.createElement("button");
      btn.type = "button";
      btn.className = "ui-btn ui-btn--secondary ui-btn--sm";
      btn.dataset.mutate = "true";
      btn.textContent = "轮换 Server PSK";
      btn.addEventListener("click", (event) => rotateServerPSK(listen, event.currentTarget));
      row.append(copy, btn);
      listenDangerZone.append(row);
    }
    const delRow = document.createElement("div");
    delRow.className = "drawer-danger-item";
    const delCopy = document.createElement("div");
    delCopy.className = "drawer-danger-item__copy";
    const dh = document.createElement("p");
    dh.className = "drawer-danger-item__title";
    dh.textContent = "删除此监听";
    const dp = document.createElement("p");
    dp.className = "drawer-danger-item__desc";
    dp.textContent = `移除端口 ${listen.port} 及其全部 ${(listen.users || []).length} 个用户，删除后无法恢复。`;
    delCopy.append(dh, dp);
    const delBtn = document.createElement("button");
    delBtn.type = "button";
    delBtn.className = "ui-btn ui-btn--danger-soft ui-btn--sm";
    delBtn.dataset.mutate = "true";
    delBtn.textContent = "删除监听";
    delBtn.addEventListener("click", (event) => deleteListen(listen, event.currentTarget));
    delRow.append(delCopy, delBtn);
    listenDangerZone.append(delRow);
  }
};

const renderDetail = (listen, { preserveTab = false } = {}) => {
  if (!detailPanel || !listen) return;
  const switchingListen = openListenID !== listen.id;
  openListenID = listen.id;
  if (switchingListen) {
    renamingUserID = "";
    selectedUserIDs.clear();
    showDetailStatus("", false);
    if (!preserveTab) activeDetailTab = "users";
  }
  switchDetailTab(activeDetailTab);

  if (detailTitle) detailTitle.textContent = listenTitle(listen);
  if (detailBadges) {
    detailBadges.replaceChildren();
    const protoBadge = listenProtocolBadge(listen);
    const protoNode = document.createElement("span");
    protoNode.className = `ui-badge ui-badge--${protoBadge.tone}`;
    protoNode.textContent = protoBadge.text;
    const statusLabel = listen.bound ? "运行中" : (listen.certificate_pending ? "等待证书" : "未生效");
    detailBadges.append(protoNode, renderStatusPill(statusLabel, listen.bound));
  }
  if (detailMeta) {
    const parts = [listenMethodLabel(listen), listenShareHost(listen), listen.bound ? "运行中" : "未生效"].filter(Boolean);
    detailMeta.textContent = parts.join(" · ");
    detailMeta.hidden = !detailMeta.textContent;
  }
  renderDetailSummary(listen);
  const users = listen.users || [];
  if (detailUsersCount) detailUsersCount.textContent = String(users.length);
  if (detailUsersHint) {
    detailUsersHint.textContent = users.length
      ? (isAnyTLSListen(listen) ? "同一端口的用户共用证书与填充方案，停用、重命名或轮换只影响该用户。" : isSS2022(listen.method) ? "每个用户有独立密钥与链接，停用、重命名或轮换只影响该用户。" : "传统加密方式只支持单用户；需要多人共用请新建 SS2022 监听。")
      : (isSS2022(listen.method) || isAnyTLSListen(listen) ? "还没有用户，点击下方「追加用户」后即可分享链接。" : "该监听没有可用账号，可删除后重新创建。");
    detailUsersHint.hidden = false;
  }
  if (detailUsers) {
    detailUsers.replaceChildren();
    users.forEach((user) => detailUsers.append(renderUser(user, { manage: true, listen })));
  }
  populateListenConfig(listen);
  if (detailActions) {
    const footer = listenFooterActions(listen);
    detailActions.replaceChildren(...Array.from(footer.children));
  }
  markSelectedCards();
  if (typeof detailPanel.showModal === "function") {
    if (!detailPanel.open) detailPanel.showModal();
  }
  syncSelectionActions();
};

const openDetail = async (listen) => {
  renderDetail(listen);
  if (isAnyTLSListen(listen) && !publicCertificates.length && selectedAgentID) {
    await loadPublicCertificates();
    if (openListenID === listen.id) {
      populateCertificateSelect(listenEditCertificate, listen.certificate_id ? String(listen.certificate_id) : "");
      listenEditBaseline = listenEditSnapshot();
      syncListenEditButtons();
    }
  }
};

const refreshOpenDetail = () => {
  if (!openListenID) return;
  const listen = listensCache.find((item) => item && item.id === openListenID);
  if (listen) renderDetail(listen, { preserveTab: true });
  else closeDetail();
};

if (listenEditForm) {
  listenEditForm.addEventListener("input", syncListenEditButtons);
  listenEditForm.addEventListener("change", syncListenEditButtons);
  listenEditForm.addEventListener("submit", async (event) => {
    event.preventDefault();
    if (busy || !canMutate()) return;
    const listen = listensCache.find((item) => item && item.id === openListenID);
    if (!listen) return;
    clearFormErrors(listenEditForm);
    showModalError(listenEditError, "");
    const data = new FormData(listenEditForm);
    const port = Number(String(data.get("port") || "").trim());
    if (!Number.isInteger(port) || port < 1 || port > 65535) {
      markFieldError(listenEditPort, "端口需为 1-65535 的整数。");
      if (listenEditPort) listenEditPort.focus();
      return;
    }
    const anytls = isAnyTLSListen(listen);
    const body = mutateBody({ port });
    if (anytls) {
      const certID = Number(data.get("certificate_id") || 0);
      if (!certID) {
        showModalError(listenEditError, "请选择有效的服务端证书。");
        return;
      }
      body.protocol = "anytls";
      body.certificate_id = certID;
      body.padding_scheme = String(data.get("padding_scheme") || "");
    } else {
      body.method = listen.method;
    }
    if (port !== Number(listen.port)) {
      const ok = await askConfirm({
        title: "更改监听端口",
        body: `端口将从 ${listen.port} 更改为 ${port}。节点将重新绑定端口，所有用户的分享链接会同步更新，已有客户端需重新导入。`,
        confirm: "确认更改端口",
        danger: true,
      });
      if (!ok) return;
    }
    setBusy(true, listenEditSubmit, "正在保存…");
    try {
      await sendPluginJSON(`api/listens/${encodeURIComponent(listen.id)}/update`, body);
      await refreshWorkspaceInPlace();
      showFeedback("已保存监听配置。", false);
    } catch (error) {
      showModalError(listenEditError, errorText(error, "保存监听配置失败，请检查端口或证书后重试。"));
      if (/端口/.test(String((error && error.message) || ""))) {
        markFieldError(listenEditPort, "该节点已使用此端口或端口不可用，请换一个端口后重试。");
        if (listenEditPort) listenEditPort.focus();
      }
    } finally {
      setBusy(false);
    }
  });
}

if (listenEditReset) {
  listenEditReset.addEventListener("click", () => {
    const listen = listensCache.find((item) => item && item.id === openListenID);
    if (listen) populateListenConfig(listen);
  });
}

const listenSearchText = (listen) => [
  listenTitle(listen),
  listen && listen.port,
  listenHostPort(listen),
  listenMethodLabel(listen),
  listen && listen.certificate_domain,
  isAnyTLSListen(listen) ? "anytls" : "shadowsocks ss",
  ...((listen && listen.users) || []).map((user) => user && (user.name || user.id)),
].filter(Boolean).join(" ").toLowerCase();

const matchesListenQuickFilter = (listen) => {
  if (!listen || listenFilterKind === "all") return true;
  if (listenFilterKind === "bound") return Boolean(listen.bound);
  if (listenFilterKind === "pending") return !listen.bound;
  if (listenFilterKind === "anytls") return isAnyTLSListen(listen);
  if (listenFilterKind === "shadowsocks") return !isAnyTLSListen(listen);
  return true;
};

const applyListenFilter = () => {
  if (!listNode) return;
  const query = listenFilterInput ? listenFilterInput.value.trim().toLowerCase() : "";
  const filtering = Boolean(query) || listenFilterKind !== "all";
  let visible = 0;
  listNode.querySelectorAll(".listen-card").forEach((card) => {
    const listen = listensCache.find((item) => item && item.id === card.dataset.id);
    const match = Boolean(listen) && matchesListenQuickFilter(listen) && (!query || listenSearchText(listen).includes(query));
    card.hidden = !match;
    if (match) visible += 1;
  });
  if (listenFilterEmpty) listenFilterEmpty.hidden = !filtering || !listensCache.length || visible > 0;
};

if (listenFilterChips) {
  listenFilterChips.querySelectorAll("[data-listen-filter]").forEach((chip) => {
    chip.addEventListener("click", () => {
      listenFilterKind = chip.dataset.listenFilter || "all";
      listenFilterChips.querySelectorAll("[data-listen-filter]").forEach((btn) => {
        btn.setAttribute("aria-pressed", btn.dataset.listenFilter === listenFilterKind ? "true" : "false");
      });
      applyListenFilter();
    });
  });
}

if (listenFilterReset) {
  listenFilterReset.addEventListener("click", () => {
    if (listenFilterInput) listenFilterInput.value = "";
    listenFilterKind = "all";
    if (listenFilterChips) {
      listenFilterChips.querySelectorAll("[data-listen-filter]").forEach((btn) => {
        btn.setAttribute("aria-pressed", btn.dataset.listenFilter === "all" ? "true" : "false");
      });
    }
    applyListenFilter();
  });
}

if (listenFilterInput) {
  listenFilterInput.addEventListener("input", applyListenFilter);
  listenFilterInput.addEventListener("keydown", (event) => {
    if (event.key === "Escape" && listenFilterInput.value) {
      event.preventDefault();
      listenFilterInput.value = "";
      applyListenFilter();
    }
  });
}

const renderListens = (listens, options = {}) => {
  if (!listNode) return;
  listensCache = listens || [];
  listNode.replaceChildren();
  listensCache.forEach((listen) => listNode.append(renderListen(listen)));
  applyListenFilter();
  if (countNode) {
    countNode.hidden = !listensCache.length;
    countNode.textContent = listensCache.length ? `${listensCache.length}` : "";
  }
  updateOverviewMetrics();
  syncListPanel();
  if (!options.keepDetail) refreshOpenDetail();
  syncSelectionActions();
  if (busy) setBusy(true);
};

const mutateUser = async (user, action, confirmDelete = false, control = null, { lastUser = false, instantToggle = false, checkbox = null } = {}) => {
  if (busy || !canMutate()) {
    if (checkbox) checkbox.checked = Boolean(user.enabled);
    return;
  }
  const label = user.name || user.id;
  if (action === "disable" && !instantToggle) {
    const ok = await askConfirm({
      title: "停用用户",
      body: `停用「${label}」后，该用户的分享链接立即无法连接；可随时再启用。`,
      confirm: "停用",
      danger: true,
    });
    if (!ok) {
      if (checkbox) checkbox.checked = Boolean(user.enabled);
      return;
    }
  } else if (confirmDelete || action === "rotate") {
    const rotating = action === "rotate";
    const deleteBody = lastUser
      ? `「${label}」是该监听的最后一个用户。删除后不能恢复，端口仍保留但没人能连接；不再需要时可直接删除监听。`
      : `删除「${label}」后不能恢复，其分享链接会一起失效。`;
    const ok = await askConfirm(rotating
      ? { title: "轮换用户密钥", body: `轮换后「${label}」的旧链接和二维码立即失效，需要把新链接重新发给客户端。`, confirm: "轮换", danger: true }
      : { title: "删除用户", body: deleteBody, confirm: "删除", danger: true });
    if (!ok) return;
  }
  setBusy(true, control);
  try {
    await sendPluginJSON(`api/users/${encodeURIComponent(user.id)}/${action}`, mutateBody());
    await refreshWorkspaceInPlace();
    const message = action === "enable"
      ? `已启用用户「${label}」。`
      : action === "disable"
        ? `已停用用户「${label}」，链接已失效。`
        : action === "rotate"
          ? "已轮换用户密钥，旧分享已失效。"
          : "已删除用户。";
    showFeedback(message, false);
  } catch (error) {
    if (checkbox) checkbox.checked = Boolean(user.enabled);
    showFeedback(errorText(error), true);
  } finally {
    setBusy(false);
  }
};

const batchActionLabel = (action) => (action === "enable" ? "启用" : action === "disable" ? "停用" : "删除");

// 批量操作复用单项原语逐账号执行：单个账号失败不阻断其余账号，结束后汇总报告每项结果。
const batchMutateUsers = async (action, control = null) => {
  if (busy || !canMutate()) return;
  const listen = listensCache.find((item) => item && item.id === openListenID);
  const targets = ((listen && listen.users) || []).filter((user) => user && selectedUserIDs.has(user.id));
  if (!targets.length) return;
  const label = batchActionLabel(action);
  if (action === "disable" || action === "delete") {
    const names = targets.map((user) => `「${user.name || user.id}」`).join("、");
    const allUsers = action === "delete" && targets.length === (listen.users || []).length
      ? "这是该监听的全部用户，删除后端口仍保留但没人能连接。"
      : "";
    const ok = await askConfirm({
      title: `批量${label}用户`,
      body: action === "delete"
        ? `将删除 ${targets.length} 个用户：${names}。删除后不能恢复，对应分享链接一起失效。${allUsers}`
        : `将停用 ${targets.length} 个用户：${names}。停用后这些分享链接立即无法连接，可随时再启用。`,
      confirm: `${label} ${targets.length} 个用户`,
      danger: true,
    });
    if (!ok) return;
  }
  setBusy(true, control, `正在批量${label}…`);
  const results = [];
  try {
    for (const user of targets) {
      try {
        await sendPluginJSON(`api/users/${encodeURIComponent(user.id)}/${action}`, mutateBody());
        selectedUserIDs.delete(user.id);
        results.push({ user, ok: true });
      } catch (error) {
        results.push({ user, ok: false, error });
      }
    }
    await refreshWorkspaceInPlace();
    reportBatchResult(action, results);
  } finally {
    setBusy(false);
  }
};

const reportBatchResult = (action, results) => {
  const label = batchActionLabel(action);
  const failed = results.filter((item) => !item.ok);
  const succeeded = results.length - failed.length;
  if (!failed.length) {
    showFeedback(`已${label} ${succeeded} 个用户。`, false);
    return;
  }
  const detail = failed.map((item) => `${item.user.name || item.user.id}（${errorText(item.error)}）`).join("；");
  showFeedback(`已${label} ${succeeded} 个用户，${failed.length} 个失败：${detail}`, true);
};

const closeAppend = () => {
  pendingAppendListen = null;
  releaseDraft(appendDialog);
  showModalError(appendError, "");
  clearFormErrors(appendForm);
  if (appendForm) appendForm.reset();
  if (appendDialog && appendDialog.open) appendDialog.close();
};

const requestCloseAppend = () => requestCloseDraft(appendDialog, closeAppend);

const openAppend = (listen) => {
  if (!canMutate() || !listen) return;
  pendingAppendListen = listen;
  if (appendAnyTLSPasswordField) appendAnyTLSPasswordField.hidden = !isAnyTLSListen(listen);
  if (appendMeta) {
    appendMeta.textContent = `端口 ${listen.port} · ${listenMethodLabel(listen)}`;
    appendMeta.hidden = !appendMeta.textContent;
  }
  if (appendNote) {
    appendNote.textContent = isAnyTLSListen(listen)
      ? "同一监听的用户需使用不同密码。名称会写入 anytls:// 链接备注，密码留空则自动生成。"
      : "每个用户拥有独立密钥，名称会写入 ss:// 链接备注。留空则自动生成。";
  }
  if (appendForm) appendForm.reset();
  clearFormErrors(appendForm);
  showModalError(appendError, "");
  trackDraft(appendDialog, appendForm, closeAppend);
  if (appendDialog && typeof appendDialog.showModal === "function") {
    if (appendDialog.open) appendDialog.close();
    appendDialog.showModal();
  }
  if (appendName) appendName.focus();
};

const appendUser = (listen) => {
  openAppend(listen);
};

const deleteListen = async (listen, control = null) => {
  if (busy || !canMutate()) return;
  const ok = await askConfirm({
    title: "删除监听",
    body: `删除端口 ${listen.port} 后不能恢复；这个端口上的 ${(listen.users || []).length} 个用户与分享链接会一起失效。`,
    confirm: "删除",
    danger: true,
  });
  if (!ok) return;
  const body = mutateBody();
  setBusy(true, control);
  try {
    if (openListenID === listen.id) closeDetail();
    try {
      await sendPluginJSON(`api/listens/${encodeURIComponent(listen.id)}/delete`, body);
    } catch (error) {
      if (!error.network && !(error.status >= 500)) throw error;
      const status = await panelJSON(`api/listens?agent_id=${encodeURIComponent(body.agent_id)}`);
      const listens = status.listens === undefined ? [] : status.listens;
      if (status.ready !== true || !Array.isArray(listens) || !listens.every((item) => item && item.id && item.id !== listen.id)) throw error;
      if (selectedAgentID === body.agent_id) renderListens(listens);
      showFeedback("已删除监听。凭据清理由后台继续。", false);
      return;
    }
    if (selectedAgentID === body.agent_id) renderListens(listensCache.filter((item) => item.id !== listen.id));
    showFeedback("已删除监听。", false);
  } catch (error) {
    showFeedback(errorText(error), true);
  } finally {
    setBusy(false);
  }
};

const rotateServerPSK = async (listen, control = null) => {
  if (busy || !canMutate()) return;
  const ok = await askConfirm({ title: "轮换 Server PSK", body: "轮换后该端口所有用户的旧链接和二维码立即失效，需要把新链接重新发给每个客户端。", confirm: "轮换", danger: true });
  if (!ok) return;
  setBusy(true, control);
  try {
    await sendPluginJSON(`api/listens/${encodeURIComponent(listen.id)}/rotate-server`, mutateBody());
    await refreshWorkspaceInPlace();
    showFeedback("已轮换 Server PSK，旧分享已失效。", false);
  } catch (error) {
    showFeedback(errorText(error), true);
  } finally {
    setBusy(false);
  }
};

const canMutate = () => {
  if (busy) return false;
  if (!selectedAgentID) {
    showStatus("请先选择一台节点。", true);
    return false;
  }
  if (!agentOnline) {
    showStatus("该节点离线，不能新增或改动监听。", true);
    return false;
  }
  if (executionReady !== true) {
    showStatus("该节点暂时无法执行监听。", true);
    return false;
  }
  return true;
};

const loadExecution = async () => {
  if (!selectedAgentID) return null;
  const payload = await panelJSON(`api/execution?agent_id=${encodeURIComponent(selectedAgentID)}`);
  rememberExecution(selectedAgentID, payload.execution || null);
  return payload.execution || null;
};

const agentShareHost = (agent) => {
  if (!agent) return "";
  return String(agent.ddns_domain || agent.last_seen_ipv4 || agent.ipv4 || "").trim();
};

const shareHostSourceLabel = (source) => {
  if (source === "override") return "已手动指定，保存后不随节点变更";
  if (source === "ddns") return "来自节点域名，随节点自动更新";
  if (source === "ipv4") return "来自节点 IPv4，随节点自动更新";
  if (source === "ipv6") return "来自节点 IPv6，随节点自动更新";
  return "";
};

const shareHostSourceChipLabel = (source) => {
  if (source === "override") return "手动指定";
  if (source === "ddns") return "来自节点域名";
  if (source === "ipv4") return "来自节点 IPv4";
  if (source === "ipv6") return "来自节点 IPv6";
  return "";
};

const setShareHostExpanded = (expanded) => {
  shareHostExpanded = Boolean(expanded);
  if (shareHostEditor) shareHostEditor.hidden = !shareHostExpanded;
  if (shareHostEditToggle) {
    shareHostEditToggle.setAttribute("aria-expanded", shareHostExpanded ? "true" : "false");
    shareHostEditToggle.textContent = shareHostExpanded ? "收起" : "修改";
  }
};

const fillShareHost = (execution, listens) => {
  if (!shareHostInput) return;
  const hostValue = String(
    (execution && execution.share_host) ||
      listenShareHost((listens || [])[0] || null) ||
      agentShareHost(selectedAgent()) ||
      ""
  );
  shareHostInput.value = hostValue;
  shareHostInput.dataset.saved = hostValue.trim();
  const source = String((execution && execution.share_host_source) || "");
  const autoHost = String((execution && execution.share_host_auto) || "").trim();
  let note = shareHostSourceLabel(source);
  if (source === "override" && autoHost) note = `${note}；自动地址为 ${autoHost}`;
  if (!source && !hostValue) note = "节点没有可用的域名或 IP，填写后客户端才能导入链接。";
  if (shareHostSource) {
    shareHostSource.textContent = note;
    shareHostSource.hidden = !note;
  }
  if (shareHostDisplay) {
    shareHostDisplay.textContent = hostValue || "未设置";
    shareHostDisplay.title = hostValue || "点击修改以填写对外连接地址";
  }
  if (shareHostSourceChip) {
    const chip = shareHostSourceChipLabel(source);
    shareHostSourceChip.textContent = chip;
    shareHostSourceChip.hidden = !chip;
  }
  if (shareHostAuto) {
    shareHostAuto.hidden = source !== "override";
    shareHostAuto.title = autoHost ? `恢复为 ${autoHost}` : "恢复为节点自动地址";
  }
  if (!hostValue && selectedAgentID && agentOnline && executionReady) {
    setShareHostExpanded(true);
  }
  syncSelectionActions();
};

const shareHostDirty = () => {
  if (!shareHostInput) return false;
  return shareHostInput.value.trim() !== String(shareHostInput.dataset.saved || "");
};

const syncShareHostBar = (visible) => {
  if (shareHostBar) shareHostBar.hidden = !visible;
  if (!visible) {
    setShareHostExpanded(false);
    if (shareHostAuto) shareHostAuto.hidden = true;
    if (shareHostSource) {
      shareHostSource.hidden = true;
      shareHostSource.textContent = "";
    }
  }
};

if (shareHostEditToggle) {
  shareHostEditToggle.addEventListener("click", () => {
    setShareHostExpanded(!shareHostExpanded);
    if (shareHostExpanded && shareHostInput) {
      shareHostInput.focus();
      shareHostInput.select();
    }
  });
}
if (shareHostCancel) {
  shareHostCancel.addEventListener("click", () => {
    if (shareHostInput) shareHostInput.value = String(shareHostInput.dataset.saved || "");
    setShareHostExpanded(false);
    syncSelectionActions();
  });
}

const clearWorkspace = (kind) => {
  executionReady = false;
  lastExecution = null;
  const isUndeployed = kind === "undeployed";
  if (workspaceNode) workspaceNode.hidden = isUndeployed;
  if (emptyNode) emptyNode.hidden = true;
  if (workspaceMetrics) workspaceMetrics.hidden = true;
  setListenLoading(false);
  hideListenError();
  hideRoutingError();
  renderListens([]);
  renderExecutionBadge(null);
  showContext(kind);
  fillShareHost(null, []);
  syncShareHostBar(Boolean(selectedAgentID));
  syncListPanel();
};

const escapeHTML = (value) => String(value || "").replace(/[&<>"']/g, (character) => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" }[character]));
const upstreamOptions = () => {
  const upstreams = routingCache.upstreams || [];
  const head = upstreams.length ? `<option value="">请选择上游</option>` : `<option value="">暂无上游，请先添加</option>`;
  return head + upstreams.map((upstream) => `<option value="${escapeHTML(upstream.id)}">${escapeHTML(upstream.id)} (${escapeHTML(upstream.host)}:${upstream.port})${upstream.enabled ? "" : "（已停用）"}</option>`).join("");
};

const upstreamReferences = (id) => {
  // 与服务端删除校验一致：任何规则或默认出口仍指向该上游时都不能删除。
  const rules = (routingCache.rules || []).filter((rule) => rule && rule.upstream_id === id).length;
  const asDefault = Boolean(id) && routingCache.default_upstream_id === id;
  return { rules, asDefault, total: rules + (asDefault ? 1 : 0) };
};

const ruleMatchesPreset = (rule, preset) => {
  if (!rule || !preset) return false;
  const attributes = ((rule.classification && rule.classification.attributes) || []).map((item) => item.name).join(",");
  return rule.source_id === preset.source_id &&
    rule.classification && rule.classification.kind === preset.kind &&
    rule.classification.name === preset.classification &&
    attributes === (preset.attribute || "");
};

const syncPresetButtons = () => {
  document.querySelectorAll("[data-preset]").forEach((button) => {
    const preset = ROUTE_PRESETS[button.dataset.preset];
    const exists = (routingCache.rules || []).some((rule) => ruleMatchesPreset(rule, preset));
    button.dataset.added = exists ? "true" : "false";
    button.title = exists ? "已有相同匹配的规则，可在表格中调整" : "用该模板新建规则";
  });
};

const defaultRouteLabel = (action, upstreamID) => {
  if (action === "upstream") return upstreamID ? `转发至上游 ${upstreamID}` : "转发至上游（未选择）";
  return action === "reject" ? "拒绝" : "直连";
};

const syncDefaultRouteState = () => {
  if (!routeDefaultAction || !routeSaveDefault) return;
  const action = routeDefaultAction.value;
  const upstreamID = action === "upstream" && routeDefaultUpstream ? routeDefaultUpstream.value : "";
  const savedAction = routingCache.default_action || "direct";
  const savedUpstream = savedAction === "upstream" ? String(routingCache.default_upstream_id || "") : "";
  const dirty = action !== savedAction || upstreamID !== savedUpstream;
  const incomplete = action === "upstream" && !upstreamID;
  const upstreamOption = routeDefaultAction.querySelector('option[value="upstream"]');
  const hasUpstreams = (routingCache.upstreams || []).length > 0;
  if (upstreamOption) {
    upstreamOption.disabled = !hasUpstreams && savedAction !== "upstream";
    upstreamOption.textContent = hasUpstreams ? "转发至指定上游" : "转发至指定上游（先添加上游）";
  }
  routeSaveDefault.disabled = busy || !dirty || incomplete;
  if (routeDefaultHint) {
    if (incomplete) routeDefaultHint.textContent = "请选择默认上游后再保存。";
    else if (dirty) routeDefaultHint.textContent = `有未保存的修改：当前生效的是「${defaultRouteLabel(savedAction, savedUpstream)}」。`;
    else routeDefaultHint.textContent = `当前生效：${defaultRouteLabel(savedAction, savedUpstream)}。`;
    routeDefaultHint.dataset.dirty = dirty ? "true" : "false";
  }
};

const routingIssue = (rule) => {
  if (rule.disabled) return "";
  if (rule.action !== "upstream") return "";
  const upstream = (routingCache.upstreams || []).find((item) => item.id === rule.upstream_id);
  if (!upstream) return "上游不存在";
  if (!upstream.enabled) return "上游已停用";
  if (!upstream.tcp && !upstream.udp) return "上游不支持 TCP/UDP";
  return "";
};

const syncDefaultUpstreamVisibility = () => {
  if (!routeDefaultAction || !routeDefaultUpstreamField) return;
  routeDefaultUpstreamField.hidden = routeDefaultAction.value !== "upstream";
  syncDefaultRouteState();
};

const syncRouteModalActionVisibility = () => {
  if (!routeActionSelect || !routeUpstreamField) return;
  const isUpstream = routeActionSelect.value === "upstream";
  const hasUpstreams = Boolean(routingCache.upstreams && routingCache.upstreams.length);
  routeUpstreamField.hidden = !isUpstream;
  if (routeUpstreamHint) routeUpstreamHint.hidden = !isUpstream || hasUpstreams;
  if (routeUpstreamSelect) routeUpstreamSelect.disabled = busy || !hasUpstreams;
  if (routeUpstreamSelect && isUpstream && !routeUpstreamSelect.value && hasUpstreams) {
    const enabled = routingCache.upstreams.find((item) => item && item.enabled) || routingCache.upstreams[0];
    routeUpstreamSelect.value = enabled.id;
  }
};

const uniqueRuleID = (base, ignoreIndex = -1) => {
  const clean = String(base || "rule")
    .toLowerCase()
    .replace(/!/g, "not-")
    .replace(/[^a-z0-9._:/-]+/g, "-")
    .replace(/-{2,}/g, "-")
    .replace(/^-+|-+$/g, "") || "rule";
  const existing = new Set((routingCache.rules || []).filter((_item, index) => index !== ignoreIndex).map((item) => item.id));
  if (!existing.has(clean)) return clean;
  let counter = 2;
  while (existing.has(`${clean}-${counter}`)) counter += 1;
  return `${clean}-${counter}`;
};

let editingRuleIndex = -1;
let editingUpstreamID = "";

const autoRuleID = () => {
  if (!routeIdInput || routeIdInput.dataset.auto !== "true") return;
  const classification = routeClassInput ? routeClassInput.value.trim() : "";
  const attribute = routeAttrInput ? routeAttrInput.value.trim() : "";
  const action = routeActionSelect ? routeActionSelect.value : "";
  routeIdInput.value = uniqueRuleID([classification || "rule", attribute, action].filter(Boolean).join("-"), editingRuleIndex);
};

const fillRoutePreset = (presetKey) => {
  const preset = ROUTE_PRESETS[presetKey];
  if (!preset || !routeForm) return;
  if (routeKindSelect) routeKindSelect.value = preset.kind;
  if (routeSourceInput) routeSourceInput.value = preset.source_id;
  if (routeClassInput) routeClassInput.value = preset.classification;
  if (routeAttrInput) routeAttrInput.value = preset.attribute || "";
  if (routeActionSelect) routeActionSelect.value = preset.action;
  if (routeIdInput) {
    routeIdInput.value = uniqueRuleID(preset.id, editingRuleIndex);
    routeIdInput.dataset.auto = "true";
  }
  syncRouteModalActionVisibility();
};

// parseSIP002URI mirrors ParseSIP002 in sip002.go: both SIP002 encodings
// (base64 userinfo and the fully encoded legacy form), #tag dropped, any
// query refused with plugin transports reported as unsupported.
const sip002Base64Decode = (encoded) => {
  if (!encoded || !/^[A-Za-z0-9+/\-_]+={0,2}$/.test(encoded)) return null;
  let normalized = encoded.replace(/-/g, "+").replace(/_/g, "/");
  while (normalized.length % 4 !== 0) normalized += "=";
  try {
    const binary = atob(normalized);
    const bytes = Uint8Array.from(binary, (character) => character.charCodeAt(0));
    return new TextDecoder("utf-8", { fatal: true }).decode(bytes);
  } catch (_error) {
    return null;
  }
};

const parseSIP002URI = (input) => {
  const raw = String(input || "").trim();
  if (!raw.startsWith("ss://")) return { error: "不是有效的 ss:// 链接。" };
  let rest = raw.slice("ss://".length);
  let tag = "";
  const hash = rest.indexOf("#");
  if (hash >= 0) {
    try { tag = decodeURIComponent(rest.slice(hash + 1)).trim(); } catch (_err) { tag = rest.slice(hash + 1).trim(); }
    rest = rest.slice(0, hash);
  }
  const queryIndex = rest.indexOf("?");
  if (queryIndex >= 0) {
    const params = new URLSearchParams(rest.slice(queryIndex + 1));
    rest = rest.slice(0, queryIndex);
    if (params.has("plugin")) return { error: "该链接附带插件传输参数，本面板不支持此类 ss:// 链接。" };
    if (Array.from(params.keys()).length > 0) return { error: "该链接带有不支持的查询参数。" };
  }
  if (!rest) return { error: "ss:// 链接内容为空。" };
  let method = "";
  let password = "";
  let hostport = "";
  if (rest.includes("@")) {
    const at = rest.indexOf("@");
    const decoded = sip002Base64Decode(rest.slice(0, at));
    hostport = rest.slice(at + 1);
    if (decoded === null) return { error: "链接的加密信息不是有效的 Base64。" };
    const separator = decoded.indexOf(":");
    if (separator <= 0 || separator === decoded.length - 1) return { error: "链接缺少加密方式或连接密钥。" };
    method = decoded.slice(0, separator);
    password = decoded.slice(separator + 1);
  } else {
    const decoded = sip002Base64Decode(rest);
    if (decoded === null) return { error: "链接不是有效的 Base64 编码。" };
    const separator = decoded.indexOf(":");
    const at = decoded.lastIndexOf("@");
    if (separator <= 0 || at <= separator || at === decoded.length - 1) return { error: "链接缺少加密方式、密钥或服务器地址。" };
    method = decoded.slice(0, separator);
    password = decoded.slice(separator + 1, at);
    hostport = decoded.slice(at + 1);
  }
  let host = "";
  let portText = "";
  if (hostport.startsWith("[")) {
    const close = hostport.indexOf("]");
    if (close < 0 || hostport[close + 1] !== ":") return { error: "服务器地址或端口不完整。" };
    host = hostport.slice(1, close);
    portText = hostport.slice(close + 2);
  } else {
    const colon = hostport.lastIndexOf(":");
    if (colon <= 0 || hostport.indexOf(":") !== colon) return { error: "服务器地址或端口不完整。" };
    host = hostport.slice(0, colon);
    portText = hostport.slice(colon + 1);
  }
  if (!host) return { error: "链接缺少服务器地址。" };
  const port = /^\d+$/.test(portText) ? Number(portText) : NaN;
  if (!Number.isInteger(port) || port < 1 || port > 65535) return { error: "端口需为 1-65535 的整数。" };
  if (!Object.prototype.hasOwnProperty.call(METHOD_LABELS, method)) return { error: `不支持的加密方式「${method}」。` };
  return { protocol: "shadowsocks", method, password, host, port, tag };
};

const parseAnyTLSURI = (input) => {
  const raw = String(input || "").trim();
  if (!raw.startsWith("anytls://")) return { error: "不是有效的 anytls:// 链接。" };
  let rest = raw.slice("anytls://".length);
  let tag = "";
  const hash = rest.indexOf("#");
  if (hash >= 0) {
    try { tag = decodeURIComponent(rest.slice(hash + 1)).trim(); } catch (_err) { tag = rest.slice(hash + 1).trim(); }
    rest = rest.slice(0, hash);
  }
  let sni = "";
  const queryIndex = rest.indexOf("?");
  if (queryIndex >= 0) {
    const params = new URLSearchParams(rest.slice(queryIndex + 1));
    sni = String(params.get("sni") || "").trim();
    rest = rest.slice(0, queryIndex);
  }
  const at = rest.lastIndexOf("@");
  if (at <= 0 || at === rest.length - 1) return { error: "anytls:// 链接缺少密码或服务器地址。" };
  let password = rest.slice(0, at);
  try { password = decodeURIComponent(password); } catch (_err) { /* keep raw */ }
  let hostport = rest.slice(at + 1);
  const slash = hostport.indexOf("/");
  if (slash >= 0) hostport = hostport.slice(0, slash);
  let host = "";
  let portText = "";
  if (hostport.startsWith("[")) {
    const close = hostport.indexOf("]");
    if (close < 0 || hostport[close + 1] !== ":") return { error: "服务器地址或端口不完整。" };
    host = hostport.slice(1, close);
    portText = hostport.slice(close + 2);
  } else {
    const colon = hostport.lastIndexOf(":");
    if (colon <= 0 || hostport.indexOf(":") !== colon) return { error: "服务器地址或端口不完整。" };
    host = hostport.slice(0, colon);
    portText = hostport.slice(colon + 1);
  }
  if (!host) return { error: "链接缺少服务器地址。" };
  const port = /^\d+$/.test(portText) ? Number(portText) : NaN;
  if (!Number.isInteger(port) || port < 1 || port > 65535) return { error: "端口需为 1-65535 的整数。" };
  if (!password) return { error: "链接缺少密码。" };
  return { protocol: "anytls", host, port, password, sni, tag };
};

const showUpstreamImportHint = (message) => {
  if (!upstreamImportHint) return;
  upstreamImportHint.hidden = !message;
  upstreamImportHint.textContent = message || "";
};

const suggestUpstreamID = (tag) => String(tag || "")
  .toLowerCase()
  .replace(/[^a-z0-9._-]+/g, "-")
  .replace(/^[^a-z0-9]+|-+$/g, "")
  .slice(0, 64);

const fillUpstreamFromSIP002 = (parsed) => {
  if (upstreamProtocol) upstreamProtocol.value = parsed.protocol === "anytls" ? "anytls" : "shadowsocks";
  syncUpstreamProtocol();
  const assignments = parsed.protocol === "anytls"
    ? { host: parsed.host, port: parsed.port, password: parsed.password }
    : { method: parsed.method, host: parsed.host, port: parsed.port, password: parsed.password };
  Object.entries(assignments).forEach(([name, value]) => {
    const input = formField(upstreamForm, name);
    if (input) input.value = value;
  });
  if (parsed.protocol === "anytls" && upstreamSNI) {
    upstreamSNI.value = parsed.sni || (!isIPAddress(parsed.host) ? parsed.host : "");
    upstreamSNITouched = Boolean(parsed.sni);
    if (parsed.sni && upstreamAnyTLS) upstreamAnyTLS.open = true;
  }
  const idInput = formField(upstreamForm, "id");
  if (!editingUpstreamID && idInput && !idInput.value.trim() && parsed.tag) {
    const candidate = suggestUpstreamID(parsed.tag);
    if (candidate) idInput.value = candidate;
  }
  if (upstreamImportInput) {
    // The pasted URI embeds the password; clear it so the secret only lives
    // in the password field until the admin submits the normal create flow.
    upstreamImportInput.value = "";
    clearFieldError(upstreamImportInput);
  }
  showUpstreamImportHint(parsed.protocol === "anytls"
    ? "已从 anytls:// 链接切换协议并填充地址、端口、SNI 与密码，请核对后提交。"
    : "已从 ss:// 链接填充加密方式、地址、端口与密钥，请核对后提交。");
};

const applySIP002Paste = () => {
  if (!upstreamImportInput) return true;
  const value = upstreamImportInput.value.trim();
  if (!value) {
    clearFieldError(upstreamImportInput);
    showUpstreamImportHint("");
    return true;
  }
  const parsed = value.startsWith("anytls://")
    ? parseAnyTLSURI(value)
    : value.startsWith("ss://")
      ? parseSIP002URI(value)
      : { error: "请粘贴有效的 ss:// 或 anytls:// 链接。" };
  if (parsed.error) {
    markFieldError(upstreamImportInput, parsed.error);
    showUpstreamImportHint("");
    return false;
  }
  fillUpstreamFromSIP002(parsed);
  return true;
};

const syncUpstreamProtocol = () => {
  const anytls = upstreamProtocol && upstreamProtocol.value === "anytls";
  if (upstreamMethodField) upstreamMethodField.hidden = anytls;
  if (upstreamAnyTLS) {
    upstreamAnyTLS.hidden = !anytls;
    if (!anytls) upstreamAnyTLS.open = false;
  }
};

const rememberUpstreamSNI = () => {
  if (!upstreamSNI || !upstreamForm || upstreamSNITouched) return;
  const host = String(new FormData(upstreamForm).get("host") || "").trim().replace(/^\[|\]$/g, "");
  if (upstreamProtocol && upstreamProtocol.value === "anytls" && host && !isIPAddress(host)) upstreamSNI.value = host;
};

const showUpstreamDraftTestResult = (message, isError) => {
  if (!upstreamDraftTestResult) return;
  upstreamDraftTestResult.hidden = !message;
  upstreamDraftTestResult.textContent = message || "";
  upstreamDraftTestResult.dataset.error = isError ? "true" : "false";
};

const setUpstreamModalMode = (editing) => {
  if (upstreamDialogTitle) upstreamDialogTitle.textContent = editing ? "编辑上游节点" : "添加上游节点";
  if (upstreamDialogDesc) {
    upstreamDialogDesc.textContent = editing
      ? "修改上游节点地址、端口、加密方式或协议；连接密钥留空则沿用现有值。"
      : "配置远端 Shadowsocks 或 AnyTLS 节点，供分流规则或默认路由转发使用。";
  }
  if (upstreamSubmit) upstreamSubmit.textContent = editing ? "保存上游" : "添加上游";
  const idInput = formField(upstreamForm, "id");
  if (idInput) idInput.disabled = editing;
  const passwordInput = formField(upstreamForm, "password");
  if (passwordInput) passwordInput.required = !editing;
  if (upstreamPasswordHint) upstreamPasswordHint.hidden = !editing;
};

const openUpstreamModal = (upstream = null) => {
  if (!upstreamDialog) return;
  if (upstreamForm) upstreamForm.reset();
  editingUpstreamID = upstream ? upstream.id : "";
  setUpstreamModalMode(Boolean(upstream));
  if (upstreamProtocol) upstreamProtocol.value = upstream && upstream.protocol === "anytls" ? "anytls" : "shadowsocks";
  resetAnyTLSPadding(upstreamPadding);
  upstreamSNITouched = false;
  showUpstreamDraftTestResult("", false);
  if (upstream) {
    const fields = { id: upstream.id, host: upstream.host, port: upstream.port, method: upstream.method || "2022-blake3-aes-128-gcm" };
    Object.entries(fields).forEach(([name, value]) => {
      const input = formField(upstreamForm, name);
      if (input && value !== undefined && value !== null) input.value = value;
    });
    const tcpInput = formField(upstreamForm, "tcp");
    const udpInput = formField(upstreamForm, "udp");
    if (tcpInput) tcpInput.checked = Boolean(upstream.tcp);
    if (udpInput) udpInput.checked = Boolean(upstream.udp);
    if (upstreamSNI) upstreamSNI.value = upstream.sni || "";
    if (upstreamPadding && upstream.padding_scheme) upstreamPadding.value = upstream.padding_scheme;
    const host = String(upstream.host || "").trim().replace(/^\[|\]$/g, "");
    upstreamSNITouched = Boolean(upstream.sni) && upstream.sni !== host;
  }
  syncUpstreamProtocol();
  if (!upstreamSNITouched) rememberUpstreamSNI();
  clearFormErrors(upstreamForm);
  showModalError(upstreamError, "");
  trackDraft(upstreamDialog, upstreamForm, closeUpstreamModal);
  if (upstreamDialog.open) upstreamDialog.close();
  if (typeof upstreamDialog.showModal === "function") upstreamDialog.showModal();
};

const closeUpstreamModal = () => {
  releaseDraft(upstreamDialog);
  showModalError(upstreamError, "");
  showUpstreamImportHint("");
  showUpstreamDraftTestResult("", false);
  clearFormErrors(upstreamForm);
  if (upstreamForm) upstreamForm.reset();
  editingUpstreamID = "";
  upstreamSNITouched = false;
  if (upstreamProtocol) upstreamProtocol.value = "shadowsocks";
  syncUpstreamProtocol();
  setUpstreamModalMode(false);
  if (upstreamDialog && upstreamDialog.open) upstreamDialog.close();
};

const requestCloseUpstreamModal = () => requestCloseDraft(upstreamDialog, closeUpstreamModal);

const setRouteModalMode = (editing) => {
  if (routeDialogTitle) routeDialogTitle.textContent = editing ? "编辑分流规则" : "添加分流规则";
  if (routeDialogDesc) {
    routeDialogDesc.textContent = editing
      ? "修改匹配条件或命中动作，保存后按原顺序生效。"
      : "选择数据集分类与命中后的处理动作，支持一键套用常见场景。";
  }
  if (routeSubmit) routeSubmit.textContent = editing ? "保存规则" : "添加规则";
};

const openRouteModal = (presetKey = "", editIndex = -1) => {
  if (!routeDialog) return;
  if (routeForm) routeForm.reset();
  const rule = editIndex >= 0 ? (routingCache.rules || [])[editIndex] : null;
  editingRuleIndex = rule ? editIndex : -1;
  setRouteModalMode(Boolean(rule));
  const options = upstreamOptions();
  if (routeUpstreamSelect) routeUpstreamSelect.innerHTML = options;
  if (rule) {
    const classification = rule.classification || {};
    if (routeKindSelect) routeKindSelect.value = classification.kind || "domain";
    if (routeSourceInput) routeSourceInput.value = rule.source_id || "";
    if (routeClassInput) routeClassInput.value = classification.name || "";
    if (routeAttrInput) routeAttrInput.value = ((classification.attributes || [])[0] || {}).name || "";
    if (routeActionSelect) routeActionSelect.value = rule.action || "direct";
    if (routeUpstreamSelect) routeUpstreamSelect.value = rule.upstream_id || "";
    if (routeIdInput) {
      routeIdInput.value = rule.id;
      routeIdInput.dataset.auto = "false";
    }
    syncRouteModalActionVisibility();
  } else if (presetKey && ROUTE_PRESETS[presetKey]) {
    fillRoutePreset(presetKey);
  } else {
    if (routeSourceInput) routeSourceInput.value = "geosite";
    if (routeClassInput) routeClassInput.value = "category-ai";
    if (routeIdInput) {
      routeIdInput.value = uniqueRuleID("ai-not-cn");
      routeIdInput.dataset.auto = "true";
    }
    syncRouteModalActionVisibility();
  }
  clearFormErrors(routeForm);
  showModalError(routeError, "");
  trackDraft(routeDialog, routeForm, closeRouteModal);
  if (routeDialog.open) routeDialog.close();
  if (typeof routeDialog.showModal === "function") routeDialog.showModal();
};

const closeRouteModal = () => {
  releaseDraft(routeDialog);
  showModalError(routeError, "");
  clearFormErrors(routeForm);
  if (routeForm) routeForm.reset();
  editingRuleIndex = -1;
  setRouteModalMode(false);
  if (routeDialog && routeDialog.open) routeDialog.close();
};

const requestCloseRouteModal = () => requestCloseDraft(routeDialog, closeRouteModal);

const closeRemoteSourceModal = () => {
  releaseDraft(remoteSourceDialog);
  showModalError(remoteSourceError, "");
  clearFormErrors(remoteSourceForm);
  if (remoteSourceForm) remoteSourceForm.reset();
  syncRemoteSourceModeFields();
  if (remoteSourceDialog && remoteSourceDialog.open) remoteSourceDialog.close();
};

const requestCloseRemoteSourceModal = () => requestCloseDraft(remoteSourceDialog, closeRemoteSourceModal);

const openRemoteSourceModal = () => {
  if (!remoteSourceDialog) return;
  if (remoteSourceForm) remoteSourceForm.reset();
  syncRemoteSourceModeFields();
  clearFormErrors(remoteSourceForm);
  showModalError(remoteSourceError, "");
  trackDraft(remoteSourceDialog, remoteSourceForm, closeRemoteSourceModal);
  if (remoteSourceDialog.open) remoteSourceDialog.close();
  if (typeof remoteSourceDialog.showModal === "function") remoteSourceDialog.showModal();
  if (remoteSourceID) remoteSourceID.focus();
};

let routeImportDocument = null;

const resetRouteImportDialog = () => {
  routeImportDocument = null;
  showModalError(routeImportError, "");
  clearFormErrors(routeImportForm);
  if (routeImportForm) routeImportForm.reset();
  if (routeImportList) routeImportList.replaceChildren();
  if (routeImportSummary) {
    routeImportSummary.hidden = true;
    routeImportSummary.textContent = "";
  }
  if (routeImportSubmit) routeImportSubmit.disabled = true;
};

const closeRouteImportModal = () => {
  releaseDraft(routeImportDialog);
  resetRouteImportDialog();
  if (routeImportDialog && routeImportDialog.open) routeImportDialog.close();
};

const requestCloseRouteImportModal = () => requestCloseDraft(routeImportDialog, closeRouteImportModal);

const openRouteImportModal = () => {
  if (!routeImportDialog) return;
  resetRouteImportDialog();
  trackDraft(routeImportDialog, routeImportForm, closeRouteImportModal);
  if (routeImportDialog.open) routeImportDialog.close();
  if (typeof routeImportDialog.showModal === "function") routeImportDialog.showModal();
};

bindDraftDialog(createDialog, createForm, closeCreate);
bindDraftDialog(appendDialog, appendForm, closeAppend);
bindDraftDialog(upstreamDialog, upstreamForm, closeUpstreamModal);
bindDraftDialog(routeDialog, routeForm, closeRouteModal);
bindDraftDialog(remoteSourceDialog, remoteSourceForm, closeRemoteSourceModal);
bindDraftDialog(routeImportDialog, routeImportForm, closeRouteImportModal);

const tableCell = (text, className = "", label = "") => {
  const cell = document.createElement("td");
  if (className) cell.className = className;
  if (label) cell.dataset.label = label;
  cell.textContent = text;
  return cell;
};

const hasPendingRuleOrder = () => {
  const current = (routingCache.rules || []).map((rule) => rule && rule.id);
  if (current.length !== savedRulesSnapshot.length) return false;
  return current.some((id, index) => id !== savedRulesSnapshot[index]);
};

const syncReorderBar = () => {
  if (!routeReorderBar) return;
  routeReorderBar.hidden = !hasPendingRuleOrder();
};

const syncRoutingWarningDots = () => {
  const rules = routingCache.rules || [];
  const hasRuleIssue = rules.some((rule) => {
    if (!rule || rule.disabled) return false;
    const applied = routeStatusCache.find((item) => item.rule_id === rule.id) || {};
    return Boolean(applied.failure || routingIssue(rule));
  });
  if (routeRulesDot) routeRulesDot.hidden = !hasRuleIssue;
  const hasUpstreamIssue = (routingCache.upstreams || []).some((upstream) => upstream && !upstream.enabled && upstreamReferences(upstream.id).total > 0);
  if (routeUpstreamsDot) routeUpstreamsDot.hidden = !hasUpstreamIssue;
  const hasSourceIssue = remoteSourceCache.some((view) => view && Boolean(view.error));
  if (remoteSourcesDot) remoteSourcesDot.hidden = !hasSourceIssue;
};

const applyUpstreamTestUI = (id) => {
  const record = upstreamTestResults.get(id);
  const badge = upstreamList ? upstreamList.querySelector(`[data-upstream-rtt="${CSS.escape(id)}"]`) : null;
  const hint = upstreamList ? upstreamList.querySelector(`[data-upstream-test="${CSS.escape(id)}"]`) : null;
  if (badge) {
    if (record && record.reachable && Number.isFinite(record.rtt_ms)) {
      badge.hidden = false;
      badge.textContent = `${record.rtt_ms} ms`;
    } else {
      badge.hidden = true;
      badge.textContent = "";
    }
  }
  if (hint) {
    const message = record ? record.message : "";
    hint.hidden = !message;
    hint.textContent = message;
    hint.dataset.error = record && record.isError ? "true" : "false";
  }
};

const renderRouting = (routing, routeStatus = [], { preserveOrderSnapshot = false } = {}) => {
  routingCache = routing || { upstreams: [], rules: [], default_action: "direct" };
  routingCache.upstreams ||= [];
  routingCache.rules ||= [];
  if (routeStatus && routeStatus.length) routeStatusCache = routeStatus;
  if (!preserveOrderSnapshot) {
    savedRulesSnapshot = routingCache.rules.map((rule) => rule && rule.id);
  }

  const rulesCount = routingCache.rules.length;
  const upstreamsCount = routingCache.upstreams.length;
  if (routingCountNode) {
    routingCountNode.hidden = !rulesCount;
    routingCountNode.textContent = rulesCount ? `${rulesCount}` : "";
  }
  if (routeBadge) routeBadge.textContent = String(rulesCount);
  if (upstreamBadge) upstreamBadge.textContent = String(upstreamsCount);
  if (routeEmpty) routeEmpty.hidden = rulesCount > 0;
  if (upstreamEmpty) upstreamEmpty.hidden = upstreamsCount > 0;
  if (rulesTable) rulesTable.hidden = rulesCount === 0;
  if (upstreamsTable) upstreamsTable.hidden = upstreamsCount === 0;

  if (upstreamList) {
    upstreamList.replaceChildren();
    routingCache.upstreams.forEach((upstream) => {
      const row = document.createElement("tr");
      row.className = "route-row";
      row.dataset.id = upstream.id;

      const identity = document.createElement("td");
      identity.className = "route-upstream-identity";
      identity.dataset.label = "标识";
      const idText = document.createElement("strong");
      idText.className = "route-id";
      idText.textContent = upstream.id;
      // secret_ref 是内部密钥引用，只放进悬停提示，不占表格宽度。
      idText.title = upstream.secret_ref ? `密钥引用 ${upstream.secret_ref}@${upstream.secret_version}` : upstream.id;
      const refs = upstreamReferences(upstream.id);
      const usage = document.createElement("span");
      usage.className = "ui-help-text route-usage";
      usage.textContent = refs.total
        ? [refs.rules ? `${refs.rules} 条规则` : "", refs.asDefault ? "默认出口" : ""].filter(Boolean).join(" · ") + " 在用"
        : "未被引用";
      identity.append(idText, usage);

      const address = tableCell(`${upstream.host}:${upstream.port}`, "ui-table__mono route-address", "地址");
      address.title = address.textContent;

      const capability = document.createElement("td");
      capability.className = "route-capability";
      capability.dataset.label = "加密与协议";
      const methodText = document.createElement("span");
      methodText.className = "route-method";
      methodText.textContent = upstream.protocol === "anytls" ? "AnyTLS" : methodLabel(upstream.method);
      const protocolText = document.createElement("span");
      protocolText.className = "ui-help-text";
      protocolText.textContent = [upstream.tcp ? "TCP" : "", upstream.udp ? "UDP" : ""].filter(Boolean).join(" + ") || "未开启协议";
      capability.append(methodText, protocolText);

      const status = document.createElement("td");
      status.dataset.label = "状态与探测";
      const statusWrap = document.createElement("div");
      statusWrap.className = "route-status";
      const statusRow = document.createElement("div");
      statusRow.className = "route-status__row";
      statusRow.append(renderStatusPill(upstream.enabled ? "启用" : "停用", upstream.enabled, upstream.enabled ? "success" : "warning"));
      const rttBadge = document.createElement("span");
      rttBadge.className = "ui-badge ui-badge--info route-test-rtt";
      rttBadge.dataset.upstreamRtt = upstream.id;
      rttBadge.hidden = true;
      statusRow.append(rttBadge);
      const testResult = document.createElement("span");
      testResult.className = "ui-help-text route-status__hint route-test-result";
      testResult.dataset.upstreamTest = upstream.id;
      testResult.hidden = true;
      statusWrap.append(statusRow, testResult);
      status.append(statusWrap);

      const actions = document.createElement("td");
      actions.className = "ui-table__actions";
      actions.dataset.label = "操作";
      const probe = document.createElement("button");
      probe.type = "button";
      probe.className = "ui-btn ui-btn--ghost ui-btn--sm";
      probe.textContent = "测试";
      probe.setAttribute("aria-label", `测试上游 ${upstream.id} 连通性`);
      probe.title = `从所选探测节点测试上游 ${upstream.id}`;
      probe.onclick = (event) => testUpstream(upstream.id, event.currentTarget);
      const edit = document.createElement("button");
      edit.type = "button";
      edit.className = "ui-btn ui-btn--ghost ui-btn--sm";
      edit.textContent = "编辑";
      edit.setAttribute("aria-label", `编辑上游 ${upstream.id}`);
      edit.onclick = () => openUpstreamModal(upstream);
      const toggle = document.createElement("button");
      toggle.type = "button";
      toggle.className = "ui-btn ui-btn--ghost ui-btn--sm";
      toggle.textContent = upstream.enabled ? "停用" : "启用";
      toggle.onclick = (event) => mutateUpstream(upstream.id, upstream.enabled ? "disable" : "enable", event.currentTarget);
      const remove = document.createElement("button");
      remove.type = "button";
      remove.className = "ui-btn ui-btn--ghost ui-btn--sm btn-danger-text";
      remove.textContent = "删除";
      remove.disabled = refs.total > 0;
      remove.title = refs.total ? "仍被分流规则或默认出口引用，先改掉引用再删除" : `删除上游 ${upstream.id}`;
      remove.onclick = (event) => mutateUpstream(upstream.id, "delete", event.currentTarget);
      actions.append(probe, edit, toggle, remove);

      row.append(identity, address, capability, status, actions);
      upstreamList.append(row);
      applyUpstreamTestUI(upstream.id);
    });
  }

  const options = upstreamOptions();
  if (routeUpstreamSelect) routeUpstreamSelect.innerHTML = options;
  if (routeDefaultUpstream) routeDefaultUpstream.innerHTML = options;
  if (routeDefaultAction) routeDefaultAction.value = routingCache.default_action || "direct";
  if (routeDefaultUpstream) routeDefaultUpstream.value = routingCache.default_upstream_id || "";
  syncDefaultUpstreamVisibility();
  syncRouteModalActionVisibility();

  if (routeList) {
    routeList.replaceChildren();
    routingCache.rules.forEach((rule, index) => {
      const row = document.createElement("tr");
      row.className = "route-row";
      row.dataset.id = rule.id;
      row.dataset.index = String(index);
      row.dataset.disabled = rule.disabled ? "true" : "false";
      row.draggable = true;

      row.addEventListener("dragstart", (event) => {
        if (busy) {
          event.preventDefault();
          return;
        }
        draggingRuleIndex = index;
        row.dataset.dragging = "true";
        if (event.dataTransfer) {
          event.dataTransfer.effectAllowed = "move";
          event.dataTransfer.setData("text/plain", String(index));
        }
      });
      row.addEventListener("dragend", () => {
        draggingRuleIndex = -1;
        row.dataset.dragging = "false";
        routeList.querySelectorAll("[data-drop-target]").forEach((node) => {
          delete node.dataset.dropTarget;
        });
      });
      row.addEventListener("dragover", (event) => {
        if (draggingRuleIndex < 0 || draggingRuleIndex === index) return;
        event.preventDefault();
        if (event.dataTransfer) event.dataTransfer.dropEffect = "move";
        row.dataset.dropTarget = "true";
      });
      row.addEventListener("dragleave", () => {
        delete row.dataset.dropTarget;
      });
      row.addEventListener("drop", (event) => {
        event.preventDefault();
        delete row.dataset.dropTarget;
        if (draggingRuleIndex < 0 || draggingRuleIndex === index) return;
        reorderRulesLocally(draggingRuleIndex, index);
        draggingRuleIndex = -1;
      });

      const order = document.createElement("td");
      order.className = "route-order";
      order.dataset.label = "顺序";
      const orderWrap = document.createElement("div");
      orderWrap.className = "route-order-cell";
      const grip = document.createElement("span");
      grip.className = "route-drag-handle";
      grip.setAttribute("aria-hidden", "true");
      grip.title = "拖动调整顺序";
      grip.innerHTML = '<svg viewBox="0 0 16 16" width="14" height="14" fill="currentColor"><circle cx="5" cy="4" r="1.2"/><circle cx="11" cy="4" r="1.2"/><circle cx="5" cy="8" r="1.2"/><circle cx="11" cy="8" r="1.2"/><circle cx="5" cy="12" r="1.2"/><circle cx="11" cy="12" r="1.2"/></svg>';
      const num = document.createElement("span");
      num.textContent = `#${index + 1}`;
      orderWrap.append(grip, num);
      order.append(orderWrap);

      const toggleCell = document.createElement("td");
      toggleCell.className = "route-toggle-cell";
      toggleCell.dataset.label = "启用";
      const sw = document.createElement("label");
      sw.className = "ui-switch ui-switch--sm";
      const swInput = document.createElement("input");
      swInput.type = "checkbox";
      swInput.className = "ui-switch__input";
      swInput.setAttribute("role", "switch");
      swInput.checked = !rule.disabled;
      swInput.setAttribute("aria-label", `${rule.disabled ? "启用" : "停用"}规则 ${rule.id}`);
      swInput.addEventListener("change", () => toggleRuleEnabled(index, swInput.checked, swInput));
      const swTrack = document.createElement("span");
      swTrack.className = "ui-switch__track";
      swTrack.setAttribute("aria-hidden", "true");
      sw.append(swInput, swTrack);
      toggleCell.append(sw);

      const identity = document.createElement("td");
      identity.dataset.label = "规则";
      const idText = document.createElement("strong");
      idText.className = "route-id";
      idText.textContent = rule.id;
      identity.append(idText);

      const attributes = (rule.classification.attributes || []).map((item) => item.name).join(",");
      const kindName = KIND_LABELS[rule.classification.kind] || rule.classification.kind;
      const match = document.createElement("td");
      match.className = "route-match";
      match.dataset.label = "匹配";
      const matchMain = document.createElement("span");
      matchMain.className = "route-match__main";
      matchMain.textContent = `${rule.source_id}:${rule.classification.name}`;
      matchMain.title = `数据源 ${rule.source_id} · ${kindName}:${rule.classification.name}${attributes ? ` [${attributes}]` : ""}`;
      const matchSub = document.createElement("span");
      matchSub.className = "ui-help-text";
      matchSub.textContent = [kindName, attributes ? `属性 ${attributes}` : ""].filter(Boolean).join(" · ");
      match.append(matchMain, matchSub);

      const actionCell = document.createElement("td");
      actionCell.dataset.label = "动作";
      actionCell.className = "route-action-cell";
      const actionText = ACTION_LABELS[rule.action] || rule.action;
      const actionBadge = document.createElement("span");
      const actionTone = rule.action === "reject" ? "danger" : rule.action === "upstream" ? "info" : "success";
      actionBadge.className = `ui-badge ui-badge--${actionTone} route-action`;
      actionBadge.textContent = actionText;
      actionCell.append(actionBadge);
      if (rule.upstream_id) {
        const target = document.createElement("span");
        target.className = "route-target";
        target.textContent = `→ ${rule.upstream_id}`;
        actionCell.append(target);
      }

      const applied = (routeStatus.length ? routeStatus : routeStatusCache).find((item) => item.rule_id === rule.id) || {};
      const status = document.createElement("td");
      status.dataset.label = "状态";
      const statusWrap = document.createElement("div");
      statusWrap.className = "route-status";
      if (rule.disabled || applied.disabled) {
        statusWrap.append(renderStatusPill("已停用", false, "plain"));
      } else {
        const rawIssue = applied.failure || routingIssue(rule);
        const issueLabel = FAILURE_LABELS[rawIssue] || rawIssue;
        const issueTone = PARTIAL_FAILURES.has(rawIssue) ? "warning" : "danger";
        statusWrap.append(renderStatusPill(issueLabel || "规则就绪", !issueLabel, issueLabel ? issueTone : "success"));
        if (applied.version_digest) {
          const version = document.createElement("span");
          version.className = "ui-help-text route-status__hint";
          version.textContent = `版本 ${shortDigest(applied.version_digest)}`;
          version.title = applied.version_digest;
          statusWrap.append(version);
        }
        const hintText = rawIssue ? FAILURE_HINTS[rawIssue] || "" : "";
        if (hintText) {
          const hint = document.createElement("span");
          hint.className = "ui-help-text route-status__hint";
          hint.textContent = hintText;
          statusWrap.append(hint);
        }
      }
      status.append(statusWrap);

      const actions = document.createElement("td");
      actions.className = "ui-table__actions";
      actions.dataset.label = "操作";
      const buttons = [
        { text: "↑", label: `上移规则 ${rule.id}`, title: "上移", run: () => moveRoute(index, -1), disabled: index === 0, icon: true },
        { text: "↓", label: `下移规则 ${rule.id}`, title: "下移", run: () => moveRoute(index, 1), disabled: index === routingCache.rules.length - 1, icon: true },
        { text: "编辑", label: `编辑规则 ${rule.id}`, run: () => openRouteModal("", index), disabled: false },
        { text: "删除", label: `删除规则 ${rule.id}`, run: (event) => removeRoute(index, event.currentTarget), disabled: false, danger: true },
      ];
      buttons.forEach((item) => {
        const button = document.createElement("button");
        button.type = "button";
        button.className = `ui-btn ui-btn--ghost ui-btn--sm${item.icon ? " route-move" : ""}${item.danger ? " btn-danger-text" : ""}`;
        button.textContent = item.text;
        button.setAttribute("aria-label", item.label);
        if (item.title) button.title = item.title;
        button.disabled = item.disabled;
        button.onclick = item.run;
        actions.append(button);
      });

      row.append(order, toggleCell, identity, match, actionCell, status, actions);
      routeList.append(row);
    });
  }

  syncPresetButtons();
  syncDefaultRouteState();
  syncReorderBar();
  syncRoutingWarningDots();
  updateOverviewMetrics();
  if (busy) setBusy(true);
};

const loadRouting = async () => {
  hideRoutingError();
  try {
    const payload = await panelJSON(`api/routing?agent_id=${encodeURIComponent(selectedAgentID || "")}`);
    routeStatusCache = payload.route_status || [];
    renderRouting(payload.routing, routeStatusCache);
    applyRemoteSources(payload);
  } catch (error) {
    if (error && error.denied) throw error;
    showRoutingError(errorText(error, "暂时无法读取规则与上游。刷新页面，或稍后重试。"));
  }
};

// 写入接口只回配置，不回运行状态；保存后静默拉一次，让新规则显示当前状态。
const refreshRouteStatus = async () => {
  try {
    const payload = await panelJSON(`api/routing?agent_id=${encodeURIComponent(selectedAgentID || "")}`);
    routeStatusCache = payload.route_status || [];
    renderRouting(payload.routing, routeStatusCache);
    applyRemoteSources(payload);
  } catch (_error) {
    // 配置已保存成功；状态刷新失败时保留现有显示，下次加载再更新。
  }
};

const saveRoutingRules = async () => {
  const payload = await sendPluginJSON("api/routing", {
    rules: routingCache.rules,
    default_action: routingCache.default_action || "direct",
    default_upstream_id: routingCache.default_upstream_id || "",
  });
  renderRouting(payload.routing);
  renderRemoteSources();
  await refreshRouteStatus();
};

const shortDigest = (digest) => {
  const text = String(digest || "").trim();
  if (!text) return "无";
  const hex = text.includes(":") ? text.slice(text.lastIndexOf(":") + 1) : text;
  return hex.length > 12 ? `${hex.slice(0, 12)}…` : hex;
};

const REFRESH_SOURCE_LABELS = {
  updated: "已更新",
  latest: "已是最新",
  skipped: "未刷新",
  unresolved: "版本未知",
};

const describeRefreshSource = (source) => {
  const name = source.source_id || "?";
  if (source.status === "error") return `${name} 刷新失败`;
  const before = shortDigest(source.before_digest);
  const after = shortDigest(source.after_digest);
  const label = REFRESH_SOURCE_LABELS[source.status] || source.status || "未知";
  if (source.status === "updated") return `${name} ${before} → ${after}（${label}）`;
  return `${name} ${after}（${label}）`;
};

const showRouteRefreshStatus = (message, isError) => {
  if (!routeRefreshStatus) return;
  routeRefreshStatus.hidden = !message;
  routeRefreshStatus.textContent = message || "";
  routeRefreshStatus.dataset.error = isError ? "true" : "false";
};

const refreshDatasets = async (control = null) => {
  if (busy) return;
  setBusy(true, control, "刷新中…");
  try {
    const payload = await sendPluginJSON("api/routing/refresh", {});
    applyRemoteSources(payload);
    const report = payload.refresh || {};
    const parts = (report.sources || []).map(describeRefreshSource);
    const failedNodes = (report.nodes || [])
      .filter((node) => !node.routing_applied)
      .map((node) => `${node.agent_id}：${node.routing_error || "应用失败"}`);
    if (failedNodes.length) parts.push(`节点未应用 ${failedNodes.join("；")}`);
    const detail = [report.message || "", ...parts].filter(Boolean).join(" ");
    showRouteRefreshStatus(detail || "已刷新数据集。", report.mode === "reapply-only" || failedNodes.length > 0);
    showStatus(report.mode === "reapply-only" ? "宿主未授予数据集刷新权限，已重新应用当前绑定。" : report.message || "已刷新数据集。", false);
    await refreshRouteStatus();
  } catch (error) {
    showRouteRefreshStatus("", false);
    showStatus(errorText(error), true);
  } finally {
    setBusy(false);
  }
};

if (routeRefreshBtn) routeRefreshBtn.addEventListener("click", (event) => refreshDatasets(event.currentTarget));

const REMOTE_RETRIEVAL_LABELS = {
  pinned: "固定版本",
  "rolling-sha256": "滚动校验",
};

const formatFetchedAt = (value) => {
  const text = String(value || "").trim();
  if (!text) return "—";
  const date = new Date(text);
  if (Number.isNaN(date.getTime())) return text;
  return date.toLocaleString();
};

const showRemoteSourceMessage = (message, isError) => {
  if (!remoteSourceMessage) return;
  remoteSourceMessage.hidden = !message;
  remoteSourceMessage.textContent = message || "";
  remoteSourceMessage.dataset.error = isError ? "true" : "false";
};

const referencedSourceIDs = () => new Set((routingCache.rules || []).map((rule) => rule && rule.source_id).filter(Boolean));

// The registered IDs feed the rule dialog's source_id datalist together with
// the built-in geosite/geoip sources; unknown IDs remain freely typable.
const syncRouteSourceOptions = () => {
  if (!routeSourceOptions) return;
  const ids = new Set(["geosite", "geoip"]);
  remoteSourceCache.forEach((view) => {
    if (view && view.source_id) ids.add(view.source_id);
  });
  routeSourceOptions.replaceChildren(...[...ids].map((id) => {
    const option = document.createElement("option");
    option.value = id;
    return option;
  }));
};

const renderRemoteSources = () => {
  const views = remoteSourceCache;
  const referenced = referencedSourceIDs();
  const count = views.length;
  if (remoteSourceBadge) remoteSourceBadge.textContent = String(count);
  if (remoteSourceEmpty) remoteSourceEmpty.hidden = count > 0;
  if (remoteSourcesTable) remoteSourcesTable.hidden = count === 0;
  syncRoutingWarningDots();
  if (!remoteSourceList) return;
  remoteSourceList.replaceChildren();
  views.forEach((view) => {
    const row = document.createElement("tr");
    row.dataset.id = view.source_id;

    const identity = document.createElement("td");
    identity.dataset.label = "规则集";
    const idText = document.createElement("strong");
    idText.className = "route-id";
    idText.textContent = view.source_id;
    const sub = document.createElement("span");
    sub.className = "ui-help-text route-usage";
    const inUse = referenced.has(view.source_id);
    sub.textContent = [view.name || view.url, inUse ? "被规则引用" : ""].filter(Boolean).join(" · ");
    sub.title = view.url || view.source_id;
    identity.append(idText, sub);

    const retrieval = document.createElement("td");
    retrieval.dataset.label = "检索";
    const modeText = document.createElement("span");
    modeText.textContent = REMOTE_RETRIEVAL_LABELS[view.mode] || view.mode || "未知";
    const retrievalSub = document.createElement("span");
    retrievalSub.className = "ui-help-text";
    const detail = view.mode === "pinned"
      ? [view.revision, view.expected_digest ? shortDigest(view.expected_digest) : ""].filter(Boolean).join(" · ")
      : view.checksum_url || "";
    retrievalSub.textContent = detail || view.format || "";
    if (detail) retrievalSub.title = detail;
    retrieval.append(modeText, retrievalSub);

    const version = tableCell(view.error ? "不可用" : shortDigest(view.version_digest), "ui-table__mono", "当前版本");
    version.title = view.error || view.version_digest || "";
    const fetched = tableCell(formatFetchedAt(view.fetched_at), "", "最近刷新");

    const actions = document.createElement("td");
    actions.className = "ui-table__actions";
    actions.dataset.label = "操作";
    const refresh = document.createElement("button");
    refresh.type = "button";
    refresh.className = "ui-btn ui-btn--ghost ui-btn--sm";
    refresh.textContent = "刷新";
    refresh.setAttribute("aria-label", `刷新规则集 ${view.source_id}`);
    refresh.onclick = (event) => refreshRemoteSource(view.source_id, event.currentTarget);
    const remove = document.createElement("button");
    remove.type = "button";
    remove.className = "ui-btn ui-btn--ghost ui-btn--sm btn-danger-text";
    remove.textContent = "移除";
    remove.setAttribute("aria-label", `移除规则集 ${view.source_id}`);
    remove.title = inUse ? "仍被分流规则引用；移除后规则保持 fail-closed" : `移除规则集 ${view.source_id}`;
    remove.onclick = (event) => removeRemoteSource(view, event.currentTarget);
    actions.append(refresh, remove);

    row.append(identity, retrieval, version, fetched, actions);
    remoteSourceList.append(row);
  });
};

const applyRemoteSources = (payload) => {
  if (payload && Array.isArray(payload.remote_sources)) remoteSourceCache = payload.remote_sources;
  renderRemoteSources();
  syncRouteSourceOptions();
};

// Client-side HTTPS check only gives fast feedback; the plugin and Host still
// re-validate scheme, credentials, fragments, and private-network literals.
const remoteHTTPSCheck = (value) => {
  const text = String(value || "").trim();
  if (!text) return "请填写 https 地址。";
  let url;
  try {
    url = new URL(text);
  } catch (_error) {
    return "地址格式不正确。";
  }
  if (url.protocol !== "https:") return "仅支持 https 地址。";
  if (url.username || url.password) return "暂不支持带凭据的地址。";
  if (url.hash) return "地址中不能包含 # 片段。";
  return "";
};

const syncRemoteSourceModeFields = () => {
  const pinned = Boolean(remoteSourceMode && remoteSourceMode.value === "pinned");
  if (remoteSourceChecksumField) remoteSourceChecksumField.hidden = pinned;
  if (remoteSourceRevisionField) remoteSourceRevisionField.hidden = !pinned;
  if (remoteSourceDigestField) remoteSourceDigestField.hidden = !pinned;
};

const submitRemoteSource = async (event) => {
  event.preventDefault();
  if (busy || !remoteSourceForm) return;
  clearFormErrors(remoteSourceForm);
  showModalError(remoteSourceError, "");
  const sourceID = remoteSourceID.value.trim();
  if (!sourceID) {
    markFieldError(remoteSourceID, "请填写规则集 ID。");
    return;
  }
  const urlError = remoteHTTPSCheck(remoteSourceURL.value);
  if (urlError) {
    markFieldError(remoteSourceURL, urlError);
    showModalError(remoteSourceError, urlError);
    return;
  }
  const pinned = remoteSourceMode.value === "pinned";
  const checksum = remoteSourceChecksum.value.trim();
  const revision = remoteSourceRevision.value.trim();
  const digest = remoteSourceDigest.value.trim();
  if (!pinned) {
    const checksumError = remoteHTTPSCheck(checksum);
    if (checksumError) {
      markFieldError(remoteSourceChecksum, `校验和 URL：${checksumError}`);
      showModalError(remoteSourceError, `校验和 URL：${checksumError}`);
      return;
    }
  } else {
    if (!revision) {
      markFieldError(remoteSourceRevision, "固定版本需填写版本号。");
      showModalError(remoteSourceError, "固定版本需填写版本号。");
      return;
    }
    if (!/^sha256:[0-9a-f]{64}$/.test(digest)) {
      markFieldError(remoteSourceDigest, "期望摘要需为 sha256: 加 64 位小写十六进制。");
      showModalError(remoteSourceError, "期望摘要需为 sha256: 加 64 位小写十六进制。");
      return;
    }
  }
  let interval = 0;
  const intervalText = remoteSourceInterval.value.trim();
  if (intervalText) {
    interval = Number(intervalText);
    if (!Number.isInteger(interval) || interval < 0) {
      markFieldError(remoteSourceInterval, "刷新间隔需为不小于 0 的整数秒。");
      showModalError(remoteSourceError, "刷新间隔需为不小于 0 的整数秒。");
      return;
    }
  }
  setBusy(true, remoteSourceSubmit, "注册中…");
  try {
    const payload = await sendPluginJSON("api/dataset-sources", {
      source_id: sourceID,
      name: remoteSourceName.value.trim(),
      url: remoteSourceURL.value.trim(),
      format: remoteSourceFormat.value,
      mode: remoteSourceMode.value,
      checksum_url: pinned ? "" : checksum,
      revision: pinned ? revision : "",
      expected_digest: pinned ? digest : "",
      refresh_interval_seconds: interval,
    });
    applyRemoteSources(payload);
    closeRemoteSourceModal();
    showRemoteSourceMessage(`已注册规则集 ${sourceID}，可在分流规则中引用。`, false);
    showStatus(`已注册规则集 ${sourceID}。`, false);
  } catch (error) {
    showModalError(remoteSourceError, errorText(error, "注册失败，请检查参数后重试。"));
  } finally {
    setBusy(false);
  }
};

// A single source refresh reuses the routing refresh channel with a source_id;
// the Host re-fetches and prepares the newest version just like a bulk refresh.
const refreshRemoteSource = async (sourceID, control) => {
  if (busy) return;
  setBusy(true, control, "刷新中…");
  try {
    const payload = await sendPluginJSON("api/routing/refresh", { source_id: sourceID });
    applyRemoteSources(payload);
    const entry = ((payload.refresh || {}).sources || []).find((item) => item.source_id === sourceID) || {};
    const failed = entry.status === "error";
    const message = failed
      ? `${sourceID} 刷新失败`
      : `${sourceID} ${REFRESH_SOURCE_LABELS[entry.status] || "已刷新"} ${shortDigest(entry.after_digest)}`.trim();
    showRemoteSourceMessage(message, failed);
    showStatus(message, failed);
  } catch (error) {
    const message = errorText(error, "刷新失败，请稍后重试。");
    showRemoteSourceMessage(message, true);
    showStatus(message, true);
  } finally {
    setBusy(false);
  }
};

const removeRemoteSource = async (view, control) => {
  if (busy) return;
  const inUse = referencedSourceIDs().has(view.source_id);
  const confirmed = await askConfirm({
    title: `移除规则集 ${view.source_id}？`,
    body: inUse
      ? "仍有分流规则引用该规则集。移除后这些规则会报「数据源不可用」并保持 fail-closed，不会回退直连。"
      : "Host 会删除该源的本地版本与登记信息，此操作不可撤销。",
    confirm: "移除",
    cancel: "取消",
    danger: true,
  });
  if (!confirmed) return;
  setBusy(true, control, "移除中…");
  try {
    const payload = await sendPluginJSON(`api/dataset-sources/${encodeURIComponent(view.source_id)}/delete`, {});
    applyRemoteSources(payload);
    const message = `已移除规则集 ${view.source_id}。`;
    showRemoteSourceMessage(message, false);
    showStatus(message, false);
  } catch (error) {
    showRemoteSourceMessage(errorText(error, "移除失败，请稍后重试。"), true);
  } finally {
    setBusy(false);
  }
};

if (openRemoteSourceDialogBtn) openRemoteSourceDialogBtn.addEventListener("click", openRemoteSourceModal);
if (remoteSourceCancel) remoteSourceCancel.addEventListener("click", requestCloseRemoteSourceModal);
if (remoteSourceDialog) {
  remoteSourceDialog.addEventListener("click", (event) => {
    if (event.target === remoteSourceDialog) closeRemoteSourceModal();
  });
}
if (remoteSourceForm) remoteSourceForm.addEventListener("submit", submitRemoteSource);
if (remoteSourceMode) remoteSourceMode.addEventListener("change", syncRemoteSourceModeFields);
syncRemoteSourceModeFields();
renderRemoteSources();

const ROUTING_EXPORT_VERSION = 1;
const ROUTING_EXPORT_FILENAME = "shadowsocks-routing.json";

// The export endpoint answers a plain JSON document (not the API envelope);
// the browser turns it into a download. It never contains secret fields.
const exportRouting = async (control = null) => {
  if (busy) return;
  setBusy(true, control, "导出中…");
  try {
    const document_ = await panelJSON("api/routing/export");
    const blob = new Blob([JSON.stringify(document_, null, 2)], { type: "application/json" });
    const url = URL.createObjectURL(blob);
    const anchor = document.createElement("a");
    anchor.href = url;
    anchor.download = ROUTING_EXPORT_FILENAME;
    document.body.append(anchor);
    anchor.click();
    anchor.remove();
    URL.revokeObjectURL(url);
    showStatus("已导出分流配置（文件不含任何密钥）。", false);
  } catch (error) {
    showStatus(errorText(error, "导出失败，请稍后重试。"), true);
  } finally {
    setBusy(false);
  }
};

// 同 ID 的现有上游可沿用已保存凭据；其余上游必须补填连接密钥。
const routeImportReusable = (id) => (routingCache.upstreams || []).some((item) => item && item.id === id);

const renderRouteImportUpstreams = (document_) => {
  if (!routeImportList) return;
  routeImportList.replaceChildren();
  (document_.upstreams || []).forEach((upstream) => {
    const reusable = routeImportReusable(upstream.id);
    const row = document.createElement("div");
    row.className = "ui-field route-import-upstream";
    const head = document.createElement("div");
    head.className = "route-import-upstream__head";
    const title = document.createElement("span");
    title.className = "ui-label";
    title.textContent = `上游「${upstream.id}」连接密钥`;
    const target = document.createElement("span");
    target.className = "route-import-upstream__target";
    target.textContent = `${upstream.host}:${upstream.port}`;
    head.append(title, target);
    if (reusable) {
      const badge = document.createElement("span");
      badge.className = "ui-badge ui-badge--info";
      badge.textContent = "可沿用现有凭据";
      head.append(badge);
    }
    const input = document.createElement("input");
    input.className = "ui-input";
    input.type = "password";
    input.autocomplete = "new-password";
    input.dataset.upstreamId = upstream.id;
    input.required = !reusable;
    input.placeholder = reusable ? "留空则沿用现有凭据" : "必填：该上游的连接密钥";
    const hint = document.createElement("span");
    hint.className = "ui-help-text";
    hint.textContent = reusable
      ? "同 ID 上游已存在，留空将复用已保存的凭据；填写则以新密钥替换。"
      : "导出的文件不含密钥，导入时必须补填该上游的连接密钥。";
    row.append(head, input, hint);
    routeImportList.append(row);
  });
};

const readRouteImportFile = async () => {
  routeImportDocument = null;
  if (routeImportSubmit) routeImportSubmit.disabled = true;
  if (routeImportSummary) {
    routeImportSummary.hidden = true;
    routeImportSummary.textContent = "";
  }
  if (routeImportList) routeImportList.replaceChildren();
  clearFieldError(routeImportFile);
  const file = routeImportFile && routeImportFile.files ? routeImportFile.files[0] : null;
  if (!file) return;
  let document_ = null;
  try {
    document_ = JSON.parse(await file.text());
  } catch (_error) {
    markFieldError(routeImportFile, "文件不是有效的 JSON，请选择本页面导出的配置文件。");
    return;
  }
  const valid =
    document_ &&
    document_.version === ROUTING_EXPORT_VERSION &&
    Array.isArray(document_.rules) &&
    Array.isArray(document_.upstreams) &&
    typeof document_.default_action === "string" &&
    document_.upstreams.every((item) => item && typeof item.id === "string" && typeof item.host === "string" && (typeof item.method === "string" || item.protocol === "anytls"));
  if (!valid) {
    markFieldError(routeImportFile, "文件版本不兼容或结构不完整，请重新导出后再试。");
    return;
  }
  routeImportDocument = document_;
  renderRouteImportUpstreams(document_);
  const actionLabel = ACTION_LABELS[document_.default_action] || document_.default_action;
  if (routeImportSummary) {
    routeImportSummary.hidden = false;
    routeImportSummary.textContent = `文件包含 ${document_.rules.length} 条规则、${document_.upstreams.length} 个上游，默认动作「${actionLabel}」。导入会整体替换当前分流配置。`;
  }
  if (routeImportSubmit) routeImportSubmit.disabled = false;
};

const submitRouteImport = async () => {
  if (!routeImportDocument) return;
  const inputs = routeImportList ? Array.from(routeImportList.querySelectorAll("input[data-upstream-id]")) : [];
  const passwords = new Map(inputs.map((input) => [input.dataset.upstreamId, String(input.value || "")]));
  let missingInput = null;
  const upstreams = routeImportDocument.upstreams.map((upstream) => {
    const password = passwords.get(upstream.id) || "";
    if (!password.trim() && !routeImportReusable(upstream.id)) {
      missingInput = missingInput || inputs.find((input) => input.dataset.upstreamId === upstream.id) || null;
    }
    return {
      id: upstream.id,
      host: upstream.host,
      port: upstream.port,
      method: upstream.method || "",
      protocol: upstream.protocol || "",
      sni: upstream.sni || "",
      padding_scheme: upstream.padding_scheme || "",
      enabled: Boolean(upstream.enabled),
      tcp: Boolean(upstream.tcp),
      udp: Boolean(upstream.udp),
      password,
    };
  });
  if (missingInput) {
    markFieldError(missingInput, "新上游必须填写连接密钥。");
    missingInput.focus();
    return;
  }
  setBusy(true, routeImportSubmit, "正在导入…");
  try {
    const payload = await sendPluginJSON("api/routing/import", {
      version: routeImportDocument.version,
      rules: routeImportDocument.rules,
      default_action: routeImportDocument.default_action,
      default_upstream_id: routeImportDocument.default_upstream_id || "",
      upstreams,
    });
    releaseDraft(routeImportDialog);
    closeRouteImportModal();
    renderRouting(payload.routing);
    await refreshRouteStatus();
    showStatus("已导入分流配置并应用到各节点。", false);
  } catch (error) {
    showModalError(routeImportError, errorText(error, "导入失败，请检查文件与各上游密钥后重试。"));
  } finally {
    setBusy(false);
  }
};

if (routeExportBtn) routeExportBtn.addEventListener("click", (event) => exportRouting(event.currentTarget));
if (openRouteImportBtn) openRouteImportBtn.addEventListener("click", openRouteImportModal);
if (routeImportCancel) routeImportCancel.addEventListener("click", requestCloseRouteImportModal);
if (routeImportFile) routeImportFile.addEventListener("change", readRouteImportFile);
if (routeImportDialog) {
  routeImportDialog.addEventListener("click", (event) => {
    if (event.target === routeImportDialog) requestCloseRouteImportModal();
  });
}
if (routeImportForm) {
  routeImportForm.addEventListener("submit", (event) => {
    event.preventDefault();
    if (busy) return;
    clearFormErrors(routeImportForm);
    showModalError(routeImportError, "");
    submitRouteImport();
  });
}

const reorderRulesLocally = (fromIndex, toIndex) => {
  if (busy) return;
  const rules = routingCache.rules || [];
  if (fromIndex < 0 || toIndex < 0 || fromIndex >= rules.length || toIndex >= rules.length || fromIndex === toIndex) return;
  const [moved] = rules.splice(fromIndex, 1);
  rules.splice(toIndex, 0, moved);
  renderRouting(routingCache, routeStatusCache, { preserveOrderSnapshot: true });
};

const moveRoute = (index, delta) => {
  if (busy) return;
  const next = index + delta;
  if (next < 0 || next >= (routingCache.rules || []).length) return;
  reorderRulesLocally(index, next);
};

if (routeReorderReset) {
  routeReorderReset.addEventListener("click", () => {
    if (busy || !hasPendingRuleOrder()) return;
    const byID = new Map((routingCache.rules || []).map((rule) => [rule.id, rule]));
    const restored = savedRulesSnapshot.map((id) => byID.get(id)).filter(Boolean);
    if (restored.length === (routingCache.rules || []).length) {
      routingCache.rules = restored;
      renderRouting(routingCache, routeStatusCache);
    }
  });
}

if (routeReorderSave) {
  routeReorderSave.addEventListener("click", async () => {
    if (busy || !hasPendingRuleOrder()) return;
    setBusy(true, routeReorderSave, "正在保存…");
    try {
      await saveRoutingRules();
      showStatus("已保存规则优先级顺序。", false);
    } catch (error) {
      showStatus(errorText(error, "保存顺序失败，请稍后重试。"), true);
    } finally {
      setBusy(false);
    }
  });
}

const toggleRuleEnabled = async (index, enabled, checkbox) => {
  if (busy) {
    if (checkbox) checkbox.checked = !enabled;
    return;
  }
  const rule = (routingCache.rules || [])[index];
  if (!rule) return;
  const prevDisabled = Boolean(rule.disabled);
  rule.disabled = !enabled;
  setBusy(true);
  try {
    await saveRoutingRules();
    showStatus(enabled ? `已启用规则「${rule.id}」。` : `已停用规则「${rule.id}」。`, false);
  } catch (error) {
    rule.disabled = prevDisabled;
    if (checkbox) checkbox.checked = !prevDisabled;
    renderRouting(routingCache, routeStatusCache, { preserveOrderSnapshot: true });
    showStatus(errorText(error), true);
  } finally {
    setBusy(false);
  }
};

const removeRoute = async (index, control = null) => {
  if (busy) return;
  const target = routingCache.rules[index];
  const ok = await askConfirm({
    title: "删除分流规则",
    body: target
      ? `删除规则「${target.id}」后不能恢复；命中它的流量会改走后续规则或默认出口。`
      : "删除后不能恢复；命中它的流量会改走后续规则或默认出口。",
    confirm: "删除",
    danger: true,
  });
  if (!ok) return;
  const previous = routingCache.rules.slice();
  routingCache.rules.splice(index, 1);
  setBusy(true, control);
  try {
    await saveRoutingRules();
    showStatus("已删除分流规则。", false);
  } catch (error) {
    routingCache.rules = previous;
    renderRouting(routingCache);
    showStatus(errorText(error), true);
  } finally {
    setBusy(false);
  }
};

const UPSTREAM_TEST_LABELS = {
  "tcp-unsupported": "仅 UDP 上游不支持 TCP 探测",
  "upstream-auth-failed": "认证失败：密钥或加密方式与上游不匹配",
  "upstream-protocol-error": "协议错误：上游未返回有效的 Shadowsocks 响应",
  "upstream-timeout": "连接上游超时",
  "upstream-unavailable": "上游凭据或配置不可用",
  "upstream-connection-failed": "无法连接到上游地址",
  "agent-offline": "节点离线，无法发起探测",
  "probe-failed": "探测未能完成",
};

const showUpstreamTestResult = (id, { message = "", isError = false, reachable = false, rtt_ms = NaN } = {}) => {
  upstreamTestResults.set(id, { message, isError, reachable, rtt_ms });
  applyUpstreamTestUI(id);
};

const testUpstream = async (id, control = null) => {
  if (busy) return;
  const targetAgent = probeAgentID();
  if (!targetAgent) {
    showStatus("请先选择一台在线探测节点。", true);
    return;
  }
  setBusy(true, control, "测试中…");
  showUpstreamTestResult(id, { message: "正在从节点探测上游…", isError: false });
  try {
    const payload = await sendPluginJSON(`api/upstreams/${encodeURIComponent(id)}/test`, { agent_id: targetAgent });
    const result = payload.test || {};
    if (result.reachable) {
      const latency = Number.isFinite(result.rtt_ms) ? `，往返约 ${result.rtt_ms} ms` : "";
      showUpstreamTestResult(id, { message: "探测可达", isError: false, reachable: true, rtt_ms: result.rtt_ms });
      showStatus(`上游「${id}」从探测节点可达${latency}。`, false);
      return;
    }
    const label = UPSTREAM_TEST_LABELS[result.failure] || result.failure || "不可达";
    showUpstreamTestResult(id, { message: label, isError: true, reachable: false });
    showStatus(`上游「${id}」不可达：${label}`, true);
  } catch (error) {
    showUpstreamTestResult(id, { message: errorText(error, "测试失败"), isError: true, reachable: false });
    showStatus(errorText(error), true);
  } finally {
    setBusy(false);
  }
};

const testDraftUpstream = async (control = null) => {
  if (busy || !upstreamForm) return;
  clearFormErrors(upstreamForm);
  showModalError(upstreamError, "");
  showUpstreamDraftTestResult("", false);
  if (!applySIP002Paste()) {
    if (upstreamImportInput) upstreamImportInput.focus();
    return;
  }
  const targetAgent = probeAgentID();
  if (!targetAgent) {
    showModalError(upstreamError, "没有可用的在线探测节点，请确认至少有一台节点在线。");
    return;
  }
  const form = new FormData(upstreamForm);
  const editing = editingUpstreamID !== "";
  const host = String(form.get("host") || "").trim();
  const port = Number(form.get("port") || 0);
  const protocol = String(form.get("protocol") || "shadowsocks");
  const anytls = protocol === "anytls";
  const method = anytls ? "" : String(form.get("method") || "");
  const password = String(form.get("password") || "").trim();
  const sni = String(form.get("sni") || "").trim();
  const padding = String(form.get("padding_scheme") || "");
  const tcp = form.get("tcp") === "on";
  const udp = form.get("udp") === "on";
  const hostInput = formField(upstreamForm, "host");
  const portInput = formField(upstreamForm, "port");
  const passwordInput = formField(upstreamForm, "password");
  if (!host) {
    markFieldError(hostInput, "请填写服务器地址。");
    if (hostInput) hostInput.focus();
    return;
  }
  if (!Number.isInteger(port) || port < 1 || port > 65535) {
    markFieldError(portInput, "端口需为 1-65535 的整数。");
    if (portInput) portInput.focus();
    return;
  }
  if (!editing && !password) {
    markFieldError(passwordInput, "请填写连接密钥后再测试连通性。");
    if (passwordInput) passwordInput.focus();
    return;
  }
  if (!tcp) {
    showModalError(upstreamError, "仅 UDP 上游不支持 TCP 探测。");
    return;
  }
  if (anytls && isIPAddress(host) && !sni) {
    markFieldError(upstreamSNI, "地址是 IP 时必须填写 SNI。");
    if (upstreamAnyTLS) upstreamAnyTLS.open = true;
    if (upstreamSNI) upstreamSNI.focus();
    return;
  }
  setBusy(true, control, "测试中…");
  try {
    const request = {
      agent_id: targetAgent,
      id: editing ? editingUpstreamID : String(form.get("id") || "").trim(),
      protocol,
      host,
      port,
      method,
      tcp,
      udp,
      password,
    };
    if (anytls) {
      request.sni = sni || (!isIPAddress(host) ? host.replace(/^\[|\]$/g, "") : "");
      request.padding_scheme = padding;
    }
    const payload = await sendPluginJSON("api/upstreams/test", request);
    const result = payload.test || {};
    if (result.reachable) {
      const latency = Number.isFinite(result.rtt_ms) ? ` · 往返约 ${result.rtt_ms} ms` : "";
      showUpstreamDraftTestResult(`连通性测试通过${latency}`, false);
    } else {
      const label = UPSTREAM_TEST_LABELS[result.failure] || result.failure || "不可达";
      showUpstreamDraftTestResult(`探测失败：${label}`, true);
    }
  } catch (error) {
    showUpstreamDraftTestResult(errorText(error, "连通性测试失败，请检查参数后重试。"), true);
  } finally {
    setBusy(false);
  }
};

if (upstreamTestDraftBtn) {
  upstreamTestDraftBtn.addEventListener("click", (event) => testDraftUpstream(event.currentTarget));
}

const mutateUpstream = async (id, action, control = null) => {
  if (busy) return;
  if (action === "disable") {
    const ok = await askConfirm({
      title: "停用上游节点",
      body: `停用「${id}」后，引用它的分流规则会暂时不可用；可随时再启用。`,
      confirm: "停用",
      danger: true,
    });
    if (!ok) return;
  }
  if (action === "delete") {
    const ok = await askConfirm({
      title: "删除上游节点",
      body: `删除「${id}」后不能恢复；已被规则引用的上游无法直接删除。`,
      confirm: "删除",
      danger: true,
    });
    if (!ok) return;
  }
  setBusy(true, control);
  try {
    const payload = await sendPluginJSON(`api/upstreams/${encodeURIComponent(id)}/${action}`, {});
    if (action === "delete") upstreamTestResults.delete(id);
    renderRouting(payload.routing);
    await refreshRouteStatus();
    const message = action === "delete" ? "已删除上游节点。" : action === "disable" ? "已停用上游节点。" : "已启用上游节点。";
    showStatus(message, false);
  } catch (error) {
    showStatus(errorText(error), true);
  } finally {
    setBusy(false);
  }
};

if (openUpstreamDialogBtn) openUpstreamDialogBtn.addEventListener("click", () => openUpstreamModal());
if (upstreamCancel) upstreamCancel.addEventListener("click", requestCloseUpstreamModal);
if (upstreamImportInput) {
  upstreamImportInput.addEventListener("change", applySIP002Paste);
  upstreamImportInput.addEventListener("input", () => {
    if (!upstreamImportInput.value.trim()) {
      clearFieldError(upstreamImportInput);
      showUpstreamImportHint("");
    }
  });
}
if (upstreamDialog) {
  upstreamDialog.addEventListener("click", (event) => {
    if (event.target === upstreamDialog) closeUpstreamModal();
  });
}

if (openRouteDialogBtn) openRouteDialogBtn.addEventListener("click", () => openRouteModal(""));
if (routeCancel) routeCancel.addEventListener("click", requestCloseRouteModal);
if (routeDialog) {
  routeDialog.addEventListener("click", (event) => {
    if (event.target === routeDialog) closeRouteModal();
  });
}

document.querySelectorAll("[data-preset]").forEach((btn) => {
  btn.addEventListener("click", () => openRouteModal(btn.dataset.preset));
});

document.querySelectorAll("[data-fill-preset]").forEach((btn) => {
  btn.addEventListener("click", () => fillRoutePreset(btn.dataset.fillPreset));
});

if (routeActionSelect) routeActionSelect.addEventListener("change", syncRouteModalActionVisibility);
if (routeDefaultAction) routeDefaultAction.addEventListener("change", syncDefaultUpstreamVisibility);

if (upstreamForm) upstreamForm.addEventListener("submit", async (event) => {
  event.preventDefault();
  if (busy) return;
  clearFormErrors(upstreamForm);
  showModalError(upstreamError, "");
  // A still-filled import field means the admin pasted a link and submitted
  // before the change handler ran; a parse failure must not create anything.
  if (!applySIP002Paste()) {
    if (upstreamImportInput) upstreamImportInput.focus();
    return;
  }
  const form = new FormData(upstreamForm);
  const editing = editingUpstreamID !== "";
  const id = editing ? editingUpstreamID : String(form.get("id") || "").trim();
  const host = String(form.get("host") || "").trim();
  const port = Number(form.get("port") || 0);
  const protocol = String(form.get("protocol") || "shadowsocks");
  const anytls = protocol === "anytls";
  const method = anytls ? "" : String(form.get("method") || "");
  const password = String(form.get("password") || "").trim();
  const sni = String(form.get("sni") || "").trim();
  const padding = String(form.get("padding_scheme") || "");
  const idInput = formField(upstreamForm, "id");
  const hostInput = formField(upstreamForm, "host");
  const portInput = formField(upstreamForm, "port");
  const passwordInput = formField(upstreamForm, "password");
  if (!id) {
    markFieldError(idInput, "请填写上游标识。");
    if (idInput) idInput.focus();
    return;
  }
  // The id is embedded as a single path segment in /api/upstreams/{id}/{action};
  // "/" or ":" ids would be creatable yet unmanageable, matching the backend bound.
  if (!editing && !/^[a-z0-9][a-z0-9._-]{0,127}$/.test(id)) {
    markFieldError(idInput, "上游标识需以小写字母或数字开头，仅含小写字母、数字与 . _ -。");
    if (idInput) idInput.focus();
    return;
  }
  if (!editing && (routingCache.upstreams || []).some((item) => item && item.id === id)) {
    markFieldError(idInput, "该上游标识已存在，请换一个。");
    if (idInput) idInput.focus();
    return;
  }
  if (!host) {
    markFieldError(hostInput, "请填写服务器地址。");
    if (hostInput) hostInput.focus();
    return;
  }
  if (!Number.isInteger(port) || port < 1 || port > 65535) {
    markFieldError(portInput, "端口需为 1-65535 的整数。");
    if (portInput) portInput.focus();
    return;
  }
  if (!editing && !password) {
    markFieldError(passwordInput, "请填写连接密钥。");
    if (passwordInput) passwordInput.focus();
    return;
  }
  if (anytls && isIPAddress(host) && !sni) {
    markFieldError(upstreamSNI, "地址是 IP 时必须填写 SNI。");
    if (upstreamAnyTLS) upstreamAnyTLS.open = true;
    if (upstreamSNI) upstreamSNI.focus();
    return;
  }
  setBusy(true, upstreamSubmit, editing ? "正在保存上游…" : "正在添加上游…");
  try {
    const request = { id, host, port, method, tcp: form.get("tcp") === "on", udp: form.get("udp") === "on" };
    if (anytls) {
      request.protocol = "anytls";
      request.sni = sni || (!isIPAddress(host) ? host.replace(/^\[|\]$/g, "") : "");
      request.padding_scheme = padding;
    }
    let payload;
    if (editing) {
      // 密钥留空时后端沿用现有凭据；只在填写时随更新轮换。
      if (password) request.password = password;
      payload = await sendPluginJSON(`api/upstreams/${encodeURIComponent(id)}/update`, request);
    } else {
      request.password = password;
      payload = await sendPluginJSON("api/upstreams", request);
    }
    closeUpstreamModal();
    renderRouting(payload.routing);
    await refreshRouteStatus();
    showStatus(editing ? `已保存上游节点「${id}」的修改。` : `已添加上游节点「${id}」，现在可以在分流规则或默认出口中选用。`, false);
  } catch (error) {
    showModalError(upstreamError, errorText(error, editing ? "保存上游失败，请检查地址、端口和加密方式后重试。" : "添加上游失败，请检查标识、地址和密钥后重试。"));
    if (error && error.status === 400) markFieldError(editing ? hostInput : idInput, editing ? "字段无效，请检查后重试。" : "标识无效或已存在，请检查后重试。");
    else if (/端口/.test(String((error && error.message) || ""))) markFieldError(portInput, errorText(error));
  } finally {
    setBusy(false);
  }
});

if (routeForm) routeForm.addEventListener("submit", async (event) => {
  event.preventDefault();
  if (busy) return;
  clearFormErrors(routeForm);
  showModalError(routeError, "");
  const form = new FormData(routeForm);
  const sourceID = String(form.get("source_id") || "").trim();
  const attribute = String(form.get("attribute") || "").trim();
  const classification = { name: String(form.get("classification") || "").trim(), kind: String(form.get("kind") || "") };
  if (attribute) classification.attributes = [{ name: attribute, boolean: true }];
  const action = String(form.get("action") || "");
  const editing = editingRuleIndex >= 0 && editingRuleIndex < (routingCache.rules || []).length;
  const ruleID = String(form.get("id") || "").trim() || uniqueRuleID(`${classification.name}-${action}`, editing ? editingRuleIndex : -1);
  if (!sourceID) {
    markFieldError(routeSourceInput, "请填写数据源 ID，例如 geosite 或 geoip。");
    if (routeSourceInput) routeSourceInput.focus();
    return;
  }
  if (!classification.name) {
    markFieldError(routeClassInput, "请填写分类名称，例如 category-ai 或 cn。");
    if (routeClassInput) routeClassInput.focus();
    return;
  }
  if ((routingCache.rules || []).some((rule, index) => rule && rule.id === ruleID && (!editing || index !== editingRuleIndex))) {
    markFieldError(routeIdInput, "该规则标识已存在，请换一个。");
    if (routeIdInput) routeIdInput.focus();
    return;
  }
  if (action === "upstream" && !String(form.get("upstream_id") || "")) {
    markFieldError(routeUpstreamSelect, (routingCache.upstreams || []).length ? "请选择要转发的上游节点。" : "还没有上游节点，请先添加上游或改为直连 / 拒绝。");
    if (routeUpstreamSelect && !routeUpstreamSelect.disabled) routeUpstreamSelect.focus();
    return;
  }
  const existingRule = editing ? routingCache.rules[editingRuleIndex] : null;
  const nextRule = {
    id: ruleID,
    source_id: sourceID,
    classification,
    action,
    ...(action === "upstream" ? { upstream_id: String(form.get("upstream_id") || "") } : {}),
    ...(existingRule && existingRule.disabled ? { disabled: true } : {}),
  };
  const previous = routingCache.rules.slice();
  if (editing) routingCache.rules[editingRuleIndex] = nextRule;
  else routingCache.rules.push(nextRule);
  setBusy(true, routeSubmit, editing ? "正在保存…" : "正在添加规则…");
  try {
    await saveRoutingRules();
    closeRouteModal();
    showStatus(editing ? `已保存规则「${ruleID}」。` : `已添加分流规则「${ruleID}」，位于第 ${routingCache.rules.length} 位。`, false);
  } catch (error) {
    routingCache.rules = previous;
    renderRouting(routingCache);
    showModalError(routeError, errorText(error, "保存规则失败，请检查数据源、分类和上游后重试。"));
    if (error && error.status === 400) markFieldError(routeClassInput, "请确认数据源与分类名称存在后重试。");
  } finally {
    setBusy(false);
  }
});

if (routeIdInput) routeIdInput.addEventListener("input", () => {
  routeIdInput.dataset.auto = routeIdInput.value.trim() ? "false" : "true";
});
[routeClassInput, routeAttrInput].forEach((input) => {
  if (input) input.addEventListener("input", autoRuleID);
});
if (routeActionSelect) routeActionSelect.addEventListener("change", autoRuleID);
if (routeKindSelect) routeKindSelect.addEventListener("change", () => {
  // 域名类走 geosite，IP 类走 geoip；只在数据源仍是另一套默认值时自动切换，不覆盖自定义数据源。
  if (!routeSourceInput) return;
  const source = routeSourceInput.value.trim();
  const kind = routeKindSelect.value;
  if (kind === "domain" && source === "geoip") routeSourceInput.value = "geosite";
  else if ((kind === "country" || kind === "cidr") && source === "geosite") routeSourceInput.value = "geoip";
});

if (routeSaveDefault) routeSaveDefault.addEventListener("click", async () => {
  if (busy) return;
  const previous = { action: routingCache.default_action, upstream: routingCache.default_upstream_id };
  routingCache.default_action = routeDefaultAction.value;
  routingCache.default_upstream_id = routeDefaultAction.value === "upstream" ? routeDefaultUpstream.value : "";
  setBusy(true, routeSaveDefault, "正在保存…");
  try {
    await saveRoutingRules();
    showStatus(`已保存默认路由：${defaultRouteLabel(routingCache.default_action, routingCache.default_upstream_id)}。`, false);
  } catch (error) {
    routingCache.default_action = previous.action;
    routingCache.default_upstream_id = previous.upstream;
    showStatus(errorText(error), true);
  } finally {
    setBusy(false);
  }
});
if (routeDefaultUpstream) routeDefaultUpstream.addEventListener("change", syncDefaultRouteState);

// 原地静默刷新：变更用户、编辑监听、更新对外地址时直接更新数据，不清空列表也不闪骨架屏。
const refreshWorkspaceInPlace = async () => {
  if (!selectedAgentID || !agentOnline) return;
  const seq = workspaceSeq;
  const [execution, payload] = await Promise.all([
    loadExecution().catch(() => lastExecution),
    panelJSON(`api/listens?agent_id=${encodeURIComponent(selectedAgentID)}`),
  ]);
  if (seq !== workspaceSeq) return;
  if (execution) {
    lastExecution = execution;
    executionReady = execution?.ready === true;
    renderExecutionBadge(execution);
  }
  hideListenError();
  renderListens(payload.listens);
  fillShareHost(lastExecution, payload.listens);
  syncShareHostBar(true);
  if (payload.error) showStatus(payload.error, true);
};

if (listenRefreshBtn) {
  listenRefreshBtn.addEventListener("click", async () => {
    if (busy || !selectedAgentID || !agentOnline) return;
    setBusy(true, listenRefreshBtn, "刷新中…");
    try {
      await refreshWorkspaceInPlace();
      showStatus("已刷新监听列表。", false);
    } catch (error) {
      showStatus(errorText(error, "刷新监听失败，请稍后重试。"), true);
    } finally {
      setBusy(false);
    }
  });
}

const renderWorkspace = async () => {
  const seq = workspaceSeq + 1;
  workspaceSeq = seq;
  const agent = selectedAgent();
  agentOnline = isAgentOnline(agent);
  closeCreate();
  if (!selectedAgentID) {
    clearWorkspace(agentsCache.length ? "empty" : "undeployed");
    if (agentsCache.length) await loadRouting();
    return;
  }
  if (!agentOnline) {
    let execution = null;
    try {
      execution = await loadExecution();
    } catch (_error) {
      execution = null;
    }
    if (seq !== workspaceSeq) return;
    clearWorkspace("offline");
    fillShareHost(execution, []);
    await loadRouting();
    return;
  }
  showContext("");
  let execution = null;
  try {
    execution = await loadExecution();
  } catch (error) {
    if (seq !== workspaceSeq) return;
    if (error && error.denied) throw error;
    if (error && error.message === "暂时无法管理 Shadowsocks 服务。") throw error;
    clearWorkspace("execution-unavailable");
    await loadRouting();
    return;
  }
  if (seq !== workspaceSeq) return;
  lastExecution = execution;
  executionReady = execution?.ready === true;
  renderExecutionBadge(execution);
  workspaceNode.hidden = false;
  setListenLoading(true);
  hideListenError();
  renderListens([], { keepDetail: true });
  let payload = null;
  try {
    payload = await panelJSON(`api/listens?agent_id=${encodeURIComponent(selectedAgentID)}`);
  } catch (error) {
    if (seq !== workspaceSeq) return;
    setListenLoading(false);
    if (error && error.denied) throw error;
    showListenError(errorText(error, "暂时无法读取监听列表。刷新页面，或稍后重试。"));
    if (openListenID) closeDetail();
    fillShareHost(execution, []);
    syncShareHostBar(true);
    return;
  }
  if (seq !== workspaceSeq) return;
  setListenLoading(false);
  renderListens(payload.listens);
  await loadRouting();
  fillShareHost(execution, payload.listens);
  syncShareHostBar(true);
  if (payload.error) showStatus(payload.error, true);
};

const loadAgents = async () => {
  const payload = await panelJSON("/panel-api/agents");
  const remotes = Array.isArray(payload.agents)
    ? payload.agents.filter((agent) => agent && agent.is_local !== true && agent.mode !== "local")
    : [];
  const plugin = await panelJSON("/panel-api/plugins/shadowsocks-server");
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
  syncProbeAgentSelect();
};

agentPicker.onChange = async (value) => {
  const next = String(value || "");
  if (next === selectedAgentID) return;
  if (busy) {
    agentPicker.refresh(selectedAgentID);
    return;
  }
  const dirty = openDirtyDialog();
  if (dirty) {
    const ok = await askConfirm({
      title: "切换节点？",
      body: "当前对话框里有未保存的修改，切换节点会丢弃这些内容。",
      confirm: "丢弃并切换",
      cancel: "继续编辑",
      danger: true,
    });
    if (!ok) {
      agentPicker.refresh(selectedAgentID);
      return;
    }
    releaseDraft(dirty);
  }
  selectedAgentID = next;
  publicCertificates = [];
  syncProbeAgentSelect();
  const url = new URL(window.location.href);
  if (selectedAgentID) url.searchParams.set("agent_id", selectedAgentID);
  else url.searchParams.delete("agent_id");
  window.history.replaceState({}, "", url);
  closeCreate();
  closeDetail();
  closeAppend();
  closeUpstreamModal();
  closeRouteModal();
  closeRemoteSourceModal();
  fillShareHost(null, []);
  syncShareHostBar(Boolean(selectedAgentID));
  try {
    await renderWorkspace();
  } catch (error) {
    showStatus(errorText(error), true);
  }
};

const openCreateFromButton = () => {
  if (!canMutate()) return;
  openCreate();
};
if (createToggle) createToggle.addEventListener("click", openCreateFromButton);
if (emptyCreate) emptyCreate.addEventListener("click", openCreateFromButton);

if (createCancel) createCancel.addEventListener("click", requestCloseCreate);
if (createDialog) {
  createDialog.addEventListener("click", (event) => {
    if (event.target === createDialog) closeCreate();
  });
  createDialog.addEventListener("close", () => {
    const trigger = createDialog._returnFocus;
    if (!trigger || typeof trigger.focus !== "function") return;
    let attempts = 0;
    const restore = () => {
      if (trigger.disabled && attempts < 20) {
        attempts += 1;
        window.setTimeout(restore, 50);
        return;
      }
      trigger.focus();
    };
    window.setTimeout(restore, 0);
  });
}
if (detailClose) detailClose.addEventListener("click", closeDetail);
if (detailPanel) {
  detailPanel.addEventListener("click", (event) => {
    if (event.target === detailPanel) closeDetail();
  });
  detailPanel.addEventListener("close", () => {
    if (!openListenID) return;
    openListenID = "";
    activeDetailTab = "users";
    resetDetailPrompt();
    markSelectedCards();
  });
}
if (detailSelectAll) {
  detailSelectAll.addEventListener("change", () => {
    const listen = listensCache.find((item) => item && item.id === openListenID);
    const users = (listen && listen.users) || [];
    if (detailSelectAll.checked) {
      users.forEach((user) => {
        if (user) selectedUserIDs.add(user.id);
      });
    } else {
      selectedUserIDs.clear();
    }
    if (detailUsers) {
      detailUsers.querySelectorAll(".account-select").forEach((box) => {
        const article = box.closest(".account");
        box.checked = Boolean(article) && selectedUserIDs.has(article.dataset.id);
      });
    }
    syncBatchActions();
  });
}
if (detailBatchEnable) detailBatchEnable.addEventListener("click", (event) => batchMutateUsers("enable", event.currentTarget));
if (detailBatchDisable) detailBatchDisable.addEventListener("click", (event) => batchMutateUsers("disable", event.currentTarget));
if (detailBatchDelete) detailBatchDelete.addEventListener("click", (event) => batchMutateUsers("delete", event.currentTarget));
if (methodInput()) methodInput().addEventListener("change", syncServerPskField);
if (createProtocol) createProtocol.addEventListener("change", syncCreateProtocol);
if (upstreamProtocol) upstreamProtocol.addEventListener("change", () => {
  syncUpstreamProtocol();
  rememberUpstreamSNI();
});
if (upstreamSNI) upstreamSNI.addEventListener("input", () => { upstreamSNITouched = true; });
const upstreamHost = formField(upstreamForm, "host");
if (upstreamHost) upstreamHost.addEventListener("input", rememberUpstreamSNI);
syncCreateProtocol();
syncUpstreamProtocol();
if (qrCopy) {
  qrCopy.addEventListener("click", async () => {
    try {
      await copyText(pendingQRURI);
      markCopied(qrCopy);
    } catch (error) {
      showStatus(errorText(error), true);
    }
  });
}
if (listenRetry) listenRetry.addEventListener("click", async () => {
  if (!selectedAgentID) return;
  try {
    await renderWorkspace();
  } catch (error) {
    showStatus(errorText(error), true);
  }
});
if (routingRetry) routingRetry.addEventListener("click", () => loadRouting());

const saveShareHost = async (host, message, control = null) => {
  if (busy || !canMutate()) return;
  setBusy(true, control);
  try {
    await sendPluginJSON("api/share-host", mutateBody({ host }));
    await refreshWorkspaceInPlace();
    setShareHostExpanded(false);
    showStatus(message, false);
  } catch (error) {
    showStatus(errorText(error), true);
  } finally {
    setBusy(false);
  }
};

if (shareHostSave) {
  shareHostSave.addEventListener("click", (event) => {
    const host = shareHostInput ? String(shareHostInput.value || "").trim() : "";
    saveShareHost(host, host ? "已更新连接地址，新链接已生效。" : "已恢复为节点自动地址。", event.currentTarget);
  });
}
if (shareHostInput) {
  shareHostInput.addEventListener("input", syncSelectionActions);
  shareHostInput.addEventListener("keydown", (event) => {
    if (event.key === "Enter" && !event.isComposing) {
      event.preventDefault();
      if (shareHostSave && !shareHostSave.disabled) shareHostSave.click();
    } else if (event.key === "Escape") {
      event.preventDefault();
      shareHostInput.value = String(shareHostInput.dataset.saved || "");
      setShareHostExpanded(false);
      syncSelectionActions();
    }
  });
}
if (shareHostAuto) {
  shareHostAuto.addEventListener("click", (event) => {
    saveShareHost("", "已恢复为节点自动地址。", event.currentTarget);
  });
}

if (appendCancel) appendCancel.addEventListener("click", requestCloseAppend);
if (appendDialog) {
  appendDialog.addEventListener("click", (event) => {
    if (event.target === appendDialog) closeAppend();
  });
}
if (appendForm) {
  appendForm.addEventListener("submit", async (event) => {
    event.preventDefault();
    if (busy) return;
    const listen = pendingAppendListen;
    if (!listen || !canMutate()) return;
    clearFormErrors(appendForm);
    showModalError(appendError, "");
    const data = new FormData(appendForm);
    const body = mutateBody({ name: String(data.get("name") || "").trim() });
    if (isAnyTLSListen(listen)) body.password = String(data.get("password") || "");
    setBusy(true, appendSubmit, "正在追加用户…");
    try {
      await sendPluginJSON(`api/listens/${encodeURIComponent(listen.id)}/users`, body);
      const listenID = listen.id;
      closeAppend();
      await refreshWorkspaceInPlace();
      const updated = listensCache.find((item) => item && item.id === listenID);
      if (updated) openDetail(updated);
      showFeedback(isAnyTLSListen(listen) ? "已追加用户，新的 anytls:// 链接已生成。" : "已追加用户，新的 ss:// 链接已生成。", false);
    } catch (error) {
      showModalError(appendError, errorText(error, "追加用户失败，请稍后重试。"));
    } finally {
      setBusy(false);
    }
  });
}

if (createForm) {
  createForm.addEventListener("submit", async (event) => {
    event.preventDefault();
    if (busy || !canMutate()) return;
    clearFormErrors(createForm);
    showModalError(createError, "");
    const data = new FormData(createForm);
    const portValue = String(data.get("port") || "").trim();
    const port = Number(portValue);
    if (portValue && (!Number.isInteger(port) || port < 1 || port > 65535)) {
      const portInput = formField(createForm, "port");
      markFieldError(portInput, "端口需为 1-65535 的整数。");
      if (portInput) portInput.focus();
      return;
    }
    const protocol = String(data.get("protocol") || "shadowsocks");
    const anytls = protocol === "anytls";
    const body = mutateBody({
      name: String(data.get("name") || "").trim(),
      password: anytls ? String(data.get("anytls_password") || "") : String(data.get("password") || "").trim(),
    });
    if (anytls) {
      const certificateID = Number(data.get("certificate_id") || 0);
      if (!certificateID) {
        showModalError(createError, "没有可选服务端证书或未选择证书");
        return;
      }
      body.protocol = "anytls";
      body.certificate_id = certificateID;
      body.padding_scheme = String(data.get("padding_scheme") || "");
    } else {
      body.method = String(data.get("method") || "").trim();
      body.server_psk = String(data.get("server_psk") || "").trim();
    }
    if (portValue) body.port = port;
    setBusy(true, createSubmit, "正在保存…");
    try {
      const result = await sendPluginJSON("api/listens", body);
      closeCreate();
      await refreshWorkspaceInPlace();
      showStatus(result.listen?.certificate_pending ? "已保存监听，等待节点确认证书后即可分享。" : "已保存监听，可在卡片上复制链接或查看二维码。", false);
    } catch (error) {
      showModalError(createError, errorText(error, "新增监听失败，请检查端口和密钥后重试。"));
      if (/端口/.test(String((error && error.message) || ""))) {
        const portInput = formField(createForm, "port");
        markFieldError(portInput, "该节点已使用此端口或端口不可用，请换一个端口后重试。");
        if (portInput) portInput.focus();
      } else if (/密钥|加密/.test(String((error && error.message) || ""))) {
        markFieldError(formField(createForm, "password"), "密钥格式无效，请留空自动生成或检查后重试。");
      }
    } finally {
      setBusy(false);
    }
  });
}

const boot = async () => {
  if (loadingNode) loadingNode.hidden = false;
  try {
    await loadAgents();
    await renderWorkspace();
    if (deniedNode) deniedNode.hidden = true;
    if (unavailableNode) unavailableNode.hidden = true;
  } catch (error) {
    if (error && error.denied) {
      if (deniedNode) deniedNode.hidden = false;
      return;
    }
    if (unavailableNode) unavailableNode.hidden = false;
    if (unavailableDescNode) {
      unavailableDescNode.textContent = `${errorText(error, "暂时无法管理 Shadowsocks 服务。")}请刷新页面，或确认宿主与 shadowsocks-server 插件状态。`;
    }
  } finally {
    if (loadingNode) loadingNode.hidden = true;
  }
};

boot();
