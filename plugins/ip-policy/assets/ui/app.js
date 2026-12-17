if (window.NREUI && window.NREUI.i18n && typeof window.NREUI.i18n.registerPhrases === "function") {
  window.NREUI.i18n.registerPhrases({
    exact: {
      "IP 策略": "IP Policy",
      "安全 · 入口防护": "Security · Entry Protection",
      "连接中": "Connecting",
      "统一管理全局访问策略与单入口补充规则，按需绑定地理数据并排查最近命中事件。": "Manage global IP policies and per-entry rule overrides, bind geo datasets on demand, and inspect recent diagnostic events.",
      "查看节点": "Node",
      "选择节点": "Select Node",
      "全部": "All",
      "在线": "Online",
      "离线": "Offline",
      "排序": "Sort",
      "最近活跃": "Last Seen",
      "名称": "Name",
      "刷新": "Refresh",
      "正在连接管理服务…": "Connecting to management service...",
      "没有访问策略的权限": "No permission to access IP policy",
      "当前账号只能查看部分信息，无法读取或保存 IP 策略。请联系管理员授予策略管理权限。": "Your account cannot read or save IP policy settings. Contact an administrator for policy permissions.",
      "暂时无法读取策略状态": "Unable to load policy status",
      "管理服务没有返回可用状态，请检查节点连接后重试。": "The management service did not return a valid status. Check node connectivity and retry.",
      "重新加载": "Reload",
      "全局策略态势": "Global policy posture",
      "全局模式": "Global Mode",
      "规则与白名单": "Rules & Allowlist",
      "所选入口模式": "Selected Entry Mode",
      "所选入口状态": "Selected entry status",
      "入口应用状态": "Entry Apply Status",
      "入口已应用版本": "Entry Applied Version",
      "专属规则配额": "Entry Rule Quota",
      "请先选择入口": "Select an entry first",
      "应用状态": "Apply Status",
      "配置版本": "Config Version",
      "全局期望快照": "Global desired snapshot",
      "只读 · 没有保存权限": "Read-only · No write permission",
      "有未保存修改": "Unsaved changes",
      "全局规则": "Global Rules",
      "入口专属规则": "Entry-Specific Rules",
      "地理数据": "Geo Data",
      "诊断事件": "Diagnostic Events",
      "全局行为": "Global Behavior",
      "省份白名单": "Province Allowlist",
      "应用于所有使用本策略的入口。观察模式只记录命中，拦截模式执行拒绝规则。": "Applies to all entries using this policy. Observe logs hits only; Block enforces deny rules.",
      "观察": "Observe",
      "拦截": "Block",
      "观察模式": "Observe Mode",
      "拦截模式": "Block Mode",
      "只读": "Read-only",
      "读取失败": "Load Error",
      "无访问权限": "Access Denied",
      "未命中任何规则时": "When no rule matches",
      "允许访问": "Allow",
      "拒绝访问": "Deny",
      "未命中时允许": "Default: Allow",
      "未命中时拒绝": "Default: Deny",
      "仅 IP / 网段": "IP / CIDR only",
      "当前节点在线": "Selected node online",
      "当前节点离线": "Selected node offline",
      "管理服务尚未就绪": "Management service not ready",
      "请选择节点查看入口与事件": "Select a node for entries & events",
      "尚未下发": "Not published",
      "只影响没有命中任何允许或拒绝规则的访问。": "Applies only to requests that match no allow or deny rule.",
      "判定顺序与保存": "Precedence & Staging",
      "拒绝规则优先": "Deny first",
      "允许规则": "Allow rules",
      "默认动作": "Default action",
      "修改全局规则、模式或省份白名单后，需点击底部保存条确认生效，也可随时放弃草稿。": "Changes to global rules, mode, or province allowlist are staged until you save below, and can be discarded anytime.",
      "0 条": "0 rules",
      "在所有入口生效。全局和入口专属规则中，拒绝规则优先于允许规则。": "Applies to all entries. Deny rules take precedence over allow rules across global and entry scopes.",
      "处理方式": "Action",
      "匹配来源": "Match Source",
      "单个 IP": "Single IP",
      "IP 网段": "IP CIDR",
      "国家或地区": "Country / Region",
      "地理分类": "Geo Category",
      "IP 地址": "IP Address",
      "添加规则": "Add Rule",
      "先在“地理数据”中选择数据源和分类。": "Select a data source and categories under Geo Data first.",
      "类型": "Type",
      "操作": "Actions",
      "中国大陆省份白名单": "Mainland China Province Allowlist",
      "应用于所有使用本策略的入口。启用后，只有所选省份继续匹配规则；其它省份、境外和无法确认归属的地址会被拒绝。": "Applies to all entries using this policy. When enabled, only selected provinces continue matching rules; all others and unknown IPs are denied.",
      "尚未配置": "Not Configured",
      "先准备省份数据": "Prepare province data first",
      "选择包含中国省份分类的数据源，使用版本后即可勾选省份。": "Choose a data source with Chinese province categories and bind a version before selecting provinces.",
      "配置省份数据": "Configure Province Data",
      "省份数据来源": "Province Data Source",
      "搜索省份": "Search provinces",
      "搜索省份名称": "Search province name",
      "全选可见": "Select Visible",
      "清空并停用": "Clear & Disable",
      "配置已保存": "Configuration saved",
      "保存配置": "Save Configuration",
      "放弃修改": "Discard Changes",
      "已放弃未保存的全局修改": "Unsaved global changes discarded",
      "只对选中的域名或监听端口生效，在全局规则之外补充限制。入口允许规则不能抵消全局拒绝规则。": "Applies only to the selected domain or listen port in addition to global rules. Entry allow rules cannot override global deny rules.",
      "选择入口": "Select Entry",
      "请先选择节点": "Select a node first",
      "尚未选择入口": "No entry selected",
      "选择节点上的域名或监听端口后，可查看并设置它自己的规则和模式。": "Select a domain or listen port on this node to view and configure its dedicated rules and mode.",
      "所选入口的设置": "Selected Entry Settings",
      "此入口的模式": "Entry Mode",
      "默认继承全局设置。": "Inherits global mode by default.",
      "继承全局": "Inherit Global",
      "添加并保存": "Add & Save",
      "请先在“地理数据”中添加分类。": "Add categories under Geo Data first.",
      "入口规则如何与全局规则配合？": "How do entry rules interact with global rules?",
      "入口规则只在选中的域名或监听端口上生效，不能放宽全局拒绝规则。": "Entry rules apply only to the selected domain or listen port and cannot relax global deny rules.",
      "入口模式可以继承全局、单独观察或单独拦截。恢复继承会同时删除该入口的专属规则。": "Entry mode can inherit global, observe independently, or block independently. Reverting to inherit removes entry-specific rules.",
      "数据源与版本": "Data Sources & Versions",
      "先选择数据源和版本，再选择需要的国家或省份。系统会校验版本并完成绑定。": "Select a data source and verified version, then pick required countries or provinces to bind.",
      "添加数据源": "Add Data Source",
      "1. 数据源": "1. Data Source",
      "选择数据源": "Select Data Source",
      "2. 使用版本": "2. Version",
      "先选择数据源": "Select a data source first",
      "3. 选择分类": "3. Select Categories",
      "选中大陆省份": "Select Mainland Provinces",
      "清空": "Clear",
      "搜索数据分类": "Search categories",
      "加载更多分类": "Load More Categories",
      "当前有未保存的全局修改，绑定数据时将一并提交保存。": "You have unsaved global changes; binding data will commit them together.",
      "使用所选数据": "Bind Selected Data",
      "已使用的数据": "Bound Data",
      "这里的数据供全局地理规则、入口地理规则和省份白名单引用。": "Data listed here is referenced by global geo rules, entry geo rules, and the province allowlist.",
      "数据版本、分类和删除行为": "Data versions, categories, and deletion behavior",
      "数据按版本绑定；更换版本会重新校验。已有配置中的分类会保留，删除版本前会检查使用和回退引用。": "Data is bound by version; switching versions re-verifies integrity. Existing configured categories are kept, and deletion checks active and rollback references.",
      "数据存入共享目录；卸载插件只清理本插件的配置和引用。": "Data is stored in the shared catalog; uninstalling this plugin only removes its own config and references.",
      "选择节点后查看本插件的事件。": "Select a node to inspect diagnostic events for this plugin.",
      "刷新事件": "Refresh Events",
      "结果": "Outcome",
      "全部结果": "All Outcomes",
      "已拦截": "Blocked",
      "仅观察": "Observed",
      "跳过检查": "Skipped",
      "时间范围": "Time Range",
      "全部时间": "All Time",
      "最近 1 小时": "Last 1 hour",
      "最近 24 小时": "Last 24 hours",
      "最近 7 天": "Last 7 days",
      "请求路径": "Request Path",
      "搜索": "Search",
      "时间": "Time",
      "来源 IP": "Source IP",
      "入口 / 规则": "Entry / Rule",
      "原因": "Reason",
      "详情": "Details",
      "事件详情": "Event Details",
      "所属节点": "Node",
      "命中规则": "Matched Rule",
      "事件代码": "Event Code",
      "原始原因": "Raw Reason",
      "查看事件详情": "View event details",
      "上一页": "Previous",
      "下一页": "Next",
      "为什么这里不是完整拦截历史？": "Why is this not a complete block history?",
      "页面只读取现有接口返回的最近记录，翻页只对本次结果分组，不代表完整历史，也不能据此判断没有发生拦截。": "This page shows recent records returned by the host event API; pagination slices the current batch and does not represent full history.",
      "记录保存和清理由控制面板统一管理。": "Event retention and pruning are managed centrally by the control plane.",
      "导入地理数据": "Import Geo Data",
      "选择数据文件，系统自动完成上传和校验。省份白名单使用包含省份信息的 MMDB 数据。": "Select a data file to upload and verify automatically. Province allowlists require an MMDB containing province subdivisions.",
      "数据文件": "Data File",
      "数据类型": "Data Type",
      "省份数据库（MMDB）": "Province Database (MMDB)",
      "国家数据库（GeoIP）": "Country Database (GeoIP)",
      "IP 网段列表（文本）": "IP CIDR List (Text)",
      "显示名称": "Display Name",
      "来源说明（可选）": "Source Notes (Optional)",
      "数据许可页面": "License URL",
      "单个文件最多 128 MiB。只导入一次，不自动下载或在插件中另存副本。数据存入共享目录；卸载插件会清理本插件的配置和引用，共享数据可在没有使用者后删除。": "Max file size 128 MiB. Imported once into the shared catalog without duplicating inside the plugin; unused shared data can be deleted once unreferenced.",
      "导入并校验": "Import & Verify",
      "确认修改": "Confirm Change",
      "取消": "Cancel",
      "确定": "Confirm",
      "搜索节点": "Search nodes",
      "搜索节点名称或地址": "Search node name or address",
      "节点状态筛选": "Node status filter",
      "当前插件的节点": "Plugin nodes",
      "当前策略状态": "Current policy status",
      "策略设置": "Policy settings",
      "全局配置区块": "Global config sections",
      "新增全局规则": "Add global rule",
      "例如 192.0.2.1": "e.g. 192.0.2.1",
      "例如 192.0.2.0/24": "e.g. 192.0.2.0/24",
      "入口模式": "Entry mode",
      "新增入口专属规则": "Add entry-specific rule",
      "搜索国家、省份或分类名称": "Search country, province, or category",
      "按路径筛选，如 /api/": "Filter by path, e.g. /api/",
      "来源 IP、路径、入口或规则": "Source IP, path, entry, or rule",
      "关闭": "Close",
      "默认使用文件名": "Defaults to filename",
      "没有访问权限": "Access denied",
      "请求失败，请重试": "Request failed. Please retry.",
      "没有访问策略的权限。请联系管理员授予策略管理权限。": "No permission to access IP policy. Contact an administrator.",
      "登录状态已失效，请重新登录后再试。": "Session expired. Sign in again and retry.",
      "网络连接失败：无法联系管理服务。请检查节点连接、管理服务状态和网络后重试。": "Network error: unable to reach management service. Check connectivity and retry.",
      "管理服务暂时不可用，请稍后重试；如持续失败，请检查节点状态。": "Management service temporarily unavailable. Please retry or check node status.",
      "操作未完成，请稍后重试；如持续失败，请检查节点连接或管理服务状态。": "Action did not complete. Please retry or check node connectivity.",
      "版本校验失败，原配置保留": "Version verification failed; existing configuration preserved",
      "文件格式无法识别": "Unrecognized file format",
      "未设置": "Not Set",
      "已应用": "Applied",
      "已就绪": "Ready",
      "等待下发": "Pending Sync",
      "正在准备": "Preparing",
      "正在应用": "Applying",
      "应用失败": "Apply Failed",
      "节点离线": "Node Offline",
      "尚未应用": "Not Applied",
      "状态异常": "Error",
      "等待状态": "Pending Status",
      "控制面板本机": "Control Plane Local",
      "未命名节点": "Unnamed Node",
      "HTTP 入口": "HTTP Entry",
      "TCP 监听": "TCP Listener",
      "UDP 监听": "UDP Listener",
      "插件 TCP 入口": "Plugin TCP Entry",
      "插件 UDP 入口": "Plugin UDP Entry",
      "入口": "Entry",
      "（名称暂不可用）": " (Name unavailable)",
      "分类已不可用": "Category unavailable",
      "有未保存的全局修改": "Unsaved global changes",
      "当前显示上次读取的数据，可重新加载确认。": "Showing last loaded data; reload to confirm.",
      "没有修改策略的权限": "No permission to modify policy",
      "需要数据源管理权限才能选择或添加来源。": "Data source permissions are required to select or add sources.",
      "只显示当前 IP 策略的节点。": "Showing nodes running IP Policy only.",
      "打开插件详情": "Open Plugin Details",
      "没有匹配的节点": "No matching nodes",
      "地址暂不可用": "Address unavailable",
      "插件监听": "Plugin Listener",
      "未选择节点": "No node selected",
      "请选择入口查看": "Select an entry to view",
      "请选择域名或监听端口": "Select a domain or listen port",
      "先选择当前插件的节点，再设置该节点的入口。": "Select a node running this plugin before configuring its entries.",
      "该节点没有可管理的入口。": "No manageable entries on this node.",
      "仅列出所选节点上本插件可管理的入口。": "Lists entries manageable by this plugin on the selected node.",
      "尚未选择节点": "No node selected",
      "该节点没有可管理的入口": "No manageable entries on this node",
      "请先在节点上添加 HTTP、TCP 或 UDP 入口，再回到这里设置专属规则。": "Add an HTTP, TCP, or UDP entry on this node first, then return to configure entry-specific rules.",
      "从上方选择域名或监听端口，查看并设置它自己的规则和模式。": "Select a domain or listen port above to view and configure its rules and mode.",
      "删除": "Delete",
      "没有入口专属规则，将继续使用全局规则。": "No entry-specific rules; global rules apply.",
      "尚未添加全局规则。": "No global rules added yet.",
      "删除入口规则": "Delete Entry Rule",
      "正在删除…": "Deleting...",
      "正在删除入口规则…": "Deleting entry rule...",
      "已删除入口规则": "Entry rule deleted",
      "入口规则已删除": "Entry rule deleted",
      "请选择已配置分类": "Select a bound category",
      "尚未配置地理数据": "Geo data not configured",
      "请选择地理分类": "Select a geo category",
      "每个入口最多 64 条规则": "Maximum 64 rules per entry",
      "正在保存…": "Saving...",
      "正在保存入口规则…": "Saving entry rule...",
      "入口规则已保存": "Entry rule saved",
      "最多 256 条全局规则": "Maximum 256 global rules",
      "所选数据源未提供该省份": "Not provided by selected data source",
      "按所选版本覆盖检查": "Coverage checked against selected version",
      "勾选后点击底部“保存配置”。未覆盖的 IPv4 / IPv6 地址无法确认省份，会被白名单拒绝；清空全部省份可停用白名单。": "Select provinces and click Save Configuration below. Uncovered IPv4/IPv6 addresses cannot be verified and are denied; clear all to disable the allowlist.",
      "没有匹配的省份": "No matching provinces",
      "未启用白名单 · 不限制省份": "Allowlist disabled · All provinces allowed",
      "多选结果：未选择省份": "Selection: no provinces selected",
      "启用拦截模式": "Enable Block Mode",
      "命中拒绝规则或省份白名单之外的访问将被拒绝。此设置应用于所有使用本策略的入口。": "Requests matching deny rules or outside the province allowlist will be blocked across all entries using this policy.",
      "保存中…": "Saving...",
      "正在保存全局配置…": "Saving global configuration...",
      "全局配置已保存": "Global configuration saved",
      "恢复全局设置": "Revert to Global Mode",
      "恢复继承会同时删除此入口的专属规则。是否继续？": "Reverting to inherit global mode will also delete this entry's dedicated rules. Continue?",
      "拦截此入口": "Block on This Entry",
      "此入口将执行全局与专属规则中的拒绝结果。": "This entry will enforce deny outcomes from both global and entry-specific rules.",
      "正在保存入口模式…": "Saving entry mode...",
      "入口模式已更新": "Entry mode updated",
      "正在读取策略状态…": "Loading policy status...",
      "状态已更新，未保存的全局修改已保留。": "Status refreshed; unsaved global edits preserved.",
      "状态已更新": "Status refreshed",
      "状态读取失败": "Failed to load status",
      "完整": "Complete",
      "部分": "Partial",
      "无覆盖": "No Coverage",
      "未知": "Unknown",
      "已校验版本": "Verified Versions",
      "大小未提供": "Size unavailable",
      "尚未添加数据源": "No data sources added",
      "选择已有来源，或添加数据发布方提供的新来源。": "Select an existing source or import a new data source.",
      "尚无数据源。点击“添加数据源”，选择数据文件即可导入。": "No data sources yet. Click Add Data Source to import a file.",
      "尚无可用版本，先获取数据并完成校验。": "No verified versions yet; fetch and verify data first.",
      "查看许可": "View License",
      "获取最新版本": "Fetch Latest Version",
      "刷新版本列表": "Refresh Versions",
      "删除未使用版本": "Delete Unused Version",
      "删除未使用来源": "Delete Unused Source",
      "手动获取版本，不在插件中另存副本。删除会检查使用和回退引用；仍被引用的数据不会删除。": "Versions are fetched on demand without duplicating files. Deletion verifies active and rollback references first.",
      "已请求获取最新版本。若尚未出现，请稍后刷新版本列表。": "Requested latest version fetch. Refresh the version list shortly if it has not appeared yet.",
      "删除所选旧版本": "Delete Selected Old Version",
      "删除共享数据源": "Delete Shared Data Source",
      "只删除不再使用且不用于回退的版本。系统会再次检查引用。": "Only unused versions not required for rollback will be deleted. References are rechecked automatically.",
      "此来源属于共享目录。确认不再使用后删除；若其它插件或回退快照仍在引用，系统会拒绝删除。": "This source lives in the shared catalog. Deletion is blocked if another plugin or rollback snapshot still references it.",
      "该版本或来源仍被使用或用于回退，无法删除。": "This version or source is still referenced and cannot be deleted.",
      "已删除未使用数据。": "Unused data deleted.",
      "正在读取版本…": "Loading versions...",
      "选择已校验版本": "Select a verified version",
      "版本读取失败": "Failed to load versions",
      "没有查看数据版本的权限。": "No permission to view data versions.",
      "没有匹配的分类。": "No matching categories.",
      "所选版本尚无可用分类。请先获取数据版本。": "No categories available in this version. Fetch a data version first.",
      "请先选择节点。": "Select a node first.",
      "请先选择数据源和版本": "Select a data source and version first",
      "分类加载未完成，请重试": "Category loading did not complete. Please retry.",
      "请选择节点、数据源、版本和分类": "Select a node, data source, version, and categories",
      "最多使用 4 个数据源": "Maximum 4 data sources",
      "每个数据源最多选择 64 个分类": "Maximum 64 categories per data source",
      "正在绑定…": "Binding...",
      "正在校验并绑定数据…": "Verifying and binding data...",
      "数据已绑定，分类现可用于规则和省份白名单。": "Data bound; categories are now available for rules and province allowlists.",
      "数据已绑定": "Data bound",
      "使用版本": "Bound Version",
      "尚未绑定": "Not bound",
      "选择节点查看": "Select a node to inspect",
      "节点已应用": "Applied on node",
      "等待节点应用": "Pending node apply",
      "用途": "Usage",
      "全局规则 / 入口规则": "Global Rules / Entry Rules",
      "全局规则 / 入口规则 / 省份白名单": "Global Rules / Entry Rules / Province Allowlist",
      "查看分类 / 更换版本": "View Categories / Switch Version",
      "版本校验信息": "Version Verification Details",
      "尚无版本": "No version",
      "还没有使用地理数据。单 IP 和网段规则可直接配置；国家或省份规则需要先选择上方数据。": "No geo data bound yet. Single IP and CIDR rules work immediately; bind geo data above for country or province rules.",
      "请选择非空且不超过 128 MiB 的数据文件。": "Choose a non-empty data file up to 128 MiB.",
      "正在校验所选文件…": "Verifying selected file...",
      "正在上传数据文件…": "Uploading data file...",
      "上传文件校验失败，请重新选择文件。": "Uploaded file failed verification. Select another file.",
      "正在解析数据并建立索引…": "Parsing data and building index...",
      "数据已导入。选择需要的分类后，点击“使用所选数据”。": "Data imported. Select desired categories and click Bind Selected Data.",
      "无法确认来源身份": "Unable to verify source identity",
      "地理数据暂不可用": "Geo data temporarily unavailable",
      "缺少所需分类": "Missing required category",
      "检查超过资源预算": "Inspection exceeded resource budget",
      "数据格式无效": "Invalid data format",
      "该地址族没有覆盖数据": "No coverage for this address family",
      "授权已撤销": "Grant revoked",
      "命中 IP 策略规则": "Matched IP policy rule",
      "检查未完成": "Incomplete inspection",
      "命中策略规则": "Matched policy rule",
      "时间未提供": "Timestamp unavailable",
      "已允许": "Allowed",
      "检查异常": "Inspection Error",
      "未提供": "Not provided",
      "入口信息未提供": "Entry unavailable",
      "规则信息未提供": "Rule unavailable",
      "当前返回的最近记录中没有匹配事件。这里不是完整拦截历史，不能据此判断没有发生拦截。": "No matching events in the recent records returned. This is not a complete history.",
      "先选择节点，再查看它的 IP 策略诊断记录。": "Select a node first to view its IP policy diagnostic events.",
      "正在读取最近记录…": "Loading recent events...",
      "诊断记录暂时不可用，请稍后重试。": "Diagnostic events temporarily unavailable. Please retry.",
      "仅显示现有接口返回的最近记录，下面的翻页只对本次结果分组；不代表完整历史。记录保存和清理由控制面板统一管理。": "Shows recent records returned by the host API only; pagination slices this batch and is not full history.",
      "读取未完成，不能据此判断是否发生拦截。": "Load incomplete; cannot confirm whether requests were blocked.",
      "继承全局观察模式。": "Inheriting global Observe mode.",
      "继承全局拦截模式。": "Inheriting global Block mode."
    },
    patterns: [
      [/^(\d+) 条$/, "$1 rules"],
      [/^(\d+) 条规则 · (\d+) 个省份$/, "$1 rules · $2 provinces"],
      [/^(\d+) 条规则 · 未限省份$/, "$1 rules · All provinces"],
      [/^(\d+) 个地理数据源$/, "$1 geo dataset(s)"],
      [/^实例版本 (\d+)$/, "Instance v$1"],
      [/^第 (\d+) 页$/, "Page $1"],
      [/^版本 (.+)$/, "Version $1"],
      [/^此入口单独使用(观察|拦截)模式。$/, (_, m) => `This entry uses ${m === "观察" ? "Observe" : "Block"} mode independently.`],
      [/^以下设置仅作用于 (.+?)。?$/, "Settings below apply only to $1."],
      [/^已选择 (\d+) 个省份( · 尚未保存| · 已保存)?$/, (_, n, tail) => `${n} province(s) selected${tail === " · 尚未保存" ? " · Unsaved" : tail === " · 已保存" ? " · Saved" : ""}`],
      [/^多选结果：(.+)$/, "Selected: $1"],
      [/^将删除“(.+)”这条入口专属规则。删除后立即对该入口生效，且无法撤销，实际访问结果可能改变。$/, 'Delete entry rule "$1"? Takes effect immediately and cannot be undone.'],
      [/^(\d+) 个分类 · (\d+) 个大陆省份$/, "$1 categories · $2 mainland provinces"],
      [/^已选择? (\d+) 个分类。使用数据后，可在全局或入口规则中选择这些分类；省份分类同时用于省份白名单。已有配置分类会保留。$/, "$1 categories selected. Once bound, they can be used in global or entry rules and province allowlists. Existing bound categories are preserved."],
      [/^最近记录 · 第 (\d+) \/ (\d+) 页 · (\d+) 条$/, "Recent events · Page $1 / $2 · $3 items"],
      [/^最近记录 · 第 (\d+) 页 · (.+)$/, "Recent events · Page $1 · $2"],
      [/^当前插件尚无可用节点。$/, "No available nodes for this plugin yet. "],
      [/ · 索引 /, " · Index "],
      [/ · 地理数据$/, " · Geo Data"],
      [/ · 当前版本$/, " · Current"],
      [/IPv4 (完整|部分|无覆盖|未知)/g, (_, s) => `IPv4 ${s === "完整" ? "Complete" : s === "部分" ? "Partial" : s === "无覆盖" ? "No Coverage" : "Unknown"}`],
      [/IPv6 (完整|部分|无覆盖|未知)/g, (_, s) => `IPv6 ${s === "完整" ? "Complete" : s === "部分" ? "Partial" : s === "无覆盖" ? "No Coverage" : "Unknown"}`],
      [/^上次获取未完成：(.+)。请检查下载地址和格式后重试。$/, "Last fetch failed: $1. Check URL/format and retry."],
      [/^(.+?) 请稍后点击“刷新事件”重试。$/, (_, prefix) => `${window.NREUI?.i18n?.translatePhrase?.(prefix) || prefix} Click Refresh Events to retry.`]
    ]
  });
}

const $ = (selector) => document.querySelector(selector);
const currentLocale = () => window.NREUI?.i18n?.getLocale?.() || "zh-CN";
const isEn = () => currentLocale() === "en-US";

const displayNameCache = new Map();
const getCountryNames = () => {
  const locale = currentLocale();
  if (!displayNameCache.has(locale)) {
    displayNameCache.set(locale, new Intl.DisplayNames([locale], { type: "region" }));
  }
  return displayNameCache.get(locale);
};

const dateTimeFormatCache = new Map();
const getDateTimeFormatter = () => {
  const locale = currentLocale();
  if (!dateTimeFormatCache.has(locale)) {
    dateTimeFormatCache.set(
      locale,
      new Intl.DateTimeFormat(locale, {
        year: "numeric",
        month: "2-digit",
        day: "2-digit",
        hour: "2-digit",
        minute: "2-digit",
        second: "2-digit",
        hour12: false,
      }),
    );
  }
  return dateTimeFormatCache.get(locale);
};

const dateOnlyFormatCache = new Map();
const getDateOnlyFormatter = () => {
  const locale = currentLocale();
  if (!dateOnlyFormatCache.has(locale)) {
    dateOnlyFormatCache.set(
      locale,
      new Intl.DateTimeFormat(locale, {
        year: "numeric",
        month: "2-digit",
        day: "2-digit",
      }),
    );
  }
  return dateOnlyFormatCache.get(locale);
};

const state = {
  config: null,
  savedSnapshot: null,
  draftMode: "observe",
  payload: null,
  node: "",
  token: "",
  agents: [],
  plugin: null,
  entries: [],
  labels: new Map(),
  dirty: false,
  busy: false,
  seq: 0,
  tab: "global",
  sources: [],
  sourcesLoaded: false,
  versions: [],
  classes: [],
  classKeys: new Set(),
  catalogSeq: 0,
  cursor: "",
  page: 1,
  eventSeq: 0,
  recentEvents: [],
  indexedEvents: [],
  visiblePageEvents: [],
  activeEvent: null,
  loadedEventPath: "",
  eventPathTimer: 0,
  eventSearchTimer: 0,
  cache: {
    entriesByNode: new Map(),
    entryLabelsByNode: new Map(),
    datasetsByNode: new Map(),
  },
  abort: {
    main: null,
    entry: null,
    entryDetail: null,
    data: null,
    events: null,
    catalog: null,
  },
};

const nextSignal = (lane) => {
  if (state.abort[lane]) state.abort[lane].abort();
  const controller = new AbortController();
  state.abort[lane] = controller;
  return controller.signal;
};

const isAbortError = (error) =>
  error?.name === "AbortError" || Boolean(error?.aborted);

const invalidateCaches = () => {
  state.cache.entriesByNode.clear();
  state.cache.entryLabelsByNode.clear();
  state.cache.datasetsByNode.clear();
  state.sourcesLoaded = false;
};

const authHeaders = () => {
  const headers = { "Content-Type": "application/json" };
  try {
    const session = localStorage.getItem("panel_session"),
      token = localStorage.getItem("panel_token");
    if (session) headers.Authorization = "Bearer " + session;
    else if (token) headers["X-Panel-Token"] = token;
  } catch {}
  return headers;
};

const userError = (message, status) =>
  Object.assign(new Error(message), { status, isUserMessage: true });

const api = async (path, options = {}) => {
  const response = await fetch(path, {
    credentials: "same-origin",
    ...options,
    headers: { ...authHeaders(), ...(options.headers || {}) },
  });
  const payload = await response.json().catch(() => ({}));
  if (!response.ok) {
    const serverMessage = payload.error || payload.message || "";
    throw Object.assign(
      new Error(
        response.status === 403
          ? "没有访问权限"
          : serverMessage || "请求失败，请重试",
      ),
      {
        status: response.status,
        isUserMessage: Boolean(serverMessage) && response.status < 500,
      },
    );
  }
  return payload;
};

const post = (path, body, options = {}) =>
  api(path, { method: "POST", body: JSON.stringify(body), ...options });

const esc = (value) =>
  String(value ?? "").replace(
    /[&<>"']/g,
    (c) =>
      ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" })[
        c
      ],
  );

const option = (value, label) =>
  '<option value="' + esc(value) + '">' + esc(label) + "</option>";

const status = (message, failed = false) => {
  $("#status").textContent = message;
  $("#status").dataset.failed = String(failed);
};

const networkError = (error) =>
  !isAbortError(error) &&
  (error instanceof TypeError ||
    /failed to fetch|networkerror|network request failed|load failed|fetch failed|timed out|timeout/i.test(
      String(error?.message || ""),
    ));

const errorText = (error) => {
  if (error?.status === 403)
    return "没有访问策略的权限。请联系管理员授予策略管理权限。";
  if (error?.status === 401)
    return "登录状态已失效，请重新登录后再试。";
  if (networkError(error))
    return "网络连接失败：无法联系管理服务。请检查节点连接、管理服务状态和网络后重试。";
  const raw = String(error?.message || "").trim();
  if (error?.isUserMessage && raw) return raw;
  if (error?.status >= 500)
    return "管理服务暂时不可用，请稍后重试；如持续失败，请检查节点状态。";
  return "操作未完成，请稍后重试；如持续失败，请检查节点连接或管理服务状态。";
};

const setBusyButton = (button, label) => {
  if (!button) return () => {};
  const previousText = button.textContent,
    previousBusy = button.getAttribute("aria-busy");
  button.textContent = label;
  button.setAttribute("aria-busy", "true");
  return () => {
    button.textContent = previousText;
    if (previousBusy === null) button.removeAttribute("aria-busy");
    else button.setAttribute("aria-busy", previousBusy);
  };
};

const modeLabel = (mode) =>
  ({ observe: "观察", enforce: "拦截", deny: "拦截" })[mode] || "未设置";

const phaseLabel = (phase) =>
  ({
    active: "已应用",
    applied: "已应用",
    ready: "已就绪",
    pending: "等待下发",
    preparing: "正在准备",
    applying: "正在应用",
    failed: "应用失败",
    offline: "节点离线",
    unavailable: "尚未应用",
    degraded: "状态异常",
  })[phase] || "等待状态";

const newID = (prefix) =>
  prefix + "-" + crypto.randomUUID().replaceAll("-", "").slice(0, 12);

const savedMode = () =>
  state.savedSnapshot?.mode ||
  state.payload?.policy?.desired?.settings?.default_mode ||
  "observe";

const currentMode = () =>
  state.dirty ? state.draftMode : savedMode();

const agent = (id) => state.agents.find((a) => a.id === id);
const online = (a) => a?.status === "online" || a?.online === true;

const agentName = (a) =>
  a?.name && a.name !== a.id
    ? a.name
    : a?.is_local || a?.id === "local"
      ? "控制面板本机"
      : a?.ddns_domain || a?.last_seen_ip || "未命名节点";

const entryKey = (entry) => [entry.node_id, entry.kind, entry.id].join("/");

const entryName = (entry) =>
  state.labels.get(entryKey(entry)) ||
  ({
    "http-rule": "HTTP 入口",
    "tcp-rule": "TCP 监听",
    "udp-rule": "UDP 监听",
    "plugin-tcp": "插件 TCP 入口",
    "plugin-udp": "插件 UDP 入口",
  }[entry.kind] || "入口") + "（名称暂不可用）";

const selectedEntry = () =>
  state.entries.find((item) => item.entry.token === state.token)?.entry;

const sourceName = (id) =>
  state.sources.find((s) => s.source.id === id)?.source.name ||
  id ||
  "地理数据";

const provinceName = (name) =>
  state.payload?.provinces?.find((p) => p.classification === name)?.name;

const classificationName = (c) => {
  const province = provinceName(c.name);
  if (province) return province;
  if (c.kind === "country" && /^[a-z]{2}$/i.test(c.name)) {
    try {
      const formatted = getCountryNames().of(c.name.toUpperCase());
      if (formatted) return formatted;
    } catch {
      /* Fallback to display_name or raw code. */
    }
  }
  return c.display_name || c.name;
};

const classificationLabel = (ref) => {
  const dataset = state.config?.datasets.find((d) => d.id === ref.dataset_id);
  const item = dataset?.classifications.find(
    (c) => c.id === ref.classification_id,
  );
  return item
    ? classificationName(item) + " · " + sourceName(dataset.source_id)
    : "分类已不可用";
};

const ruleLabel = (rule) =>
  rule.selector.type === "classification"
    ? classificationLabel(rule.selector)
    : rule.selector.value;

const syncDraftBar = () => {
  $("#save-bar").dataset.dirty = String(state.dirty);
  $("#draft-status").textContent = state.dirty
    ? "有未保存的全局修改"
    : "配置已保存";
  $("#dirty-badge").hidden = !state.dirty;
  $("#discard").hidden = !state.dirty;
  $("#binding-draft-note").hidden = !state.dirty;
  updateWriteAccess();
};

const markDirty = () => {
  state.dirty = true;
  syncDraftBar();
  renderSummary();
};

const clearDirty = () => {
  state.dirty = false;
  syncDraftBar();
  renderSummary();
};

const clearLoadStates = () => {
  $("#denied-state").hidden = true;
  $("#load-error").hidden = true;
  $("#load-error-detail").hidden = true;
};

const showDenied = () => {
  $("#denied-state").hidden = false;
  $("#load-error").hidden = true;
  $("#load-error-detail").hidden = true;
};

const showLoadError = (detail, stale = false) => {
  $("#load-error").hidden = false;
  $("#denied-state").hidden = true;
  const text = [detail, stale ? "当前显示上次读取的数据，可重新加载确认。" : ""]
    .filter(Boolean)
    .join(" ");
  $("#load-error-detail").textContent = text;
  $("#load-error-detail").hidden = !text;
};

const setHeaderPosture = (text, toneClass = "ui-badge--plain") => {
  const badge = $("#header-posture");
  if (!badge) return;
  badge.className = "ui-badge " + toneClass;
  badge.textContent = text;
};

const reportLoadError = (error, stale = false) => {
  if (error?.status === 403) {
    showDenied();
    setHeaderPosture("无访问权限", "ui-badge--danger");
    status("没有访问策略的权限。请联系管理员授予策略管理权限。", true);
    return;
  }
  const text = errorText(error);
  showLoadError(text, stale);
  setHeaderPosture("读取失败", "ui-badge--danger");
  status(text, true);
};

const openModal = (target) => {
  if (window.NREUI?.openDialog) return window.NREUI.openDialog(target);
  const dialog = typeof target === "string" ? $(target) : target;
  if (dialog && !dialog.open) dialog.showModal();
  return dialog;
};

const closeModal = (target) => {
  if (window.NREUI?.closeDialog) return window.NREUI.closeDialog(target);
  const dialog = typeof target === "string" ? $(target) : target;
  if (dialog && dialog.open) dialog.close();
};

const confirmAction = (title, message) =>
  new Promise((resolve) => {
    $("#confirm-title").textContent = title;
    $("#confirm-message").textContent = message;
    const dialog = $("#confirm-dialog");
    dialog.returnValue = "";
    openModal(dialog);
    const done = () => resolve(dialog.returnValue === "ok");
    dialog.addEventListener("close", done, { once: true });
  });

$("#confirm-ok").onclick = () => $("#confirm-dialog").close("ok");
$("#confirm-cancel").onclick = () => $("#confirm-dialog").close("cancel");

const mutate = async (action) => {
  if (state.busy) return;
  if (state.payload?.access?.can_write === false) {
    status("没有修改策略的权限", true);
    return;
  }
  state.busy = true;
  const controls = [
    ...document.querySelectorAll(
      "#workspace input,#workspace select,#workspace button,#node-picker button,#load,#source-form input,#source-form select,#source-form button",
    ),
  ].map((node) => [node, node.disabled]);
  controls.forEach(([node]) => (node.disabled = true));
  try {
    await action();
  } catch (error) {
    if (!isAbortError(error)) status(errorText(error), true);
  } finally {
    controls.forEach(([node, disabled]) => (node.disabled = disabled));
    state.busy = false;
    updateWriteAccess();
  }
};

const updateWriteAccess = () => {
  const blocked =
    state.busy ||
    !state.payload?.ready ||
    state.payload?.access?.can_write === false;
  for (const id of ["save", "bind", "add-source"]) {
    $("#" + id).disabled =
      blocked ||
      (id === "bind" &&
        (!state.node || !state.classKeys.size || !$("#version-select").value));
  }
  $("#discard").disabled = blocked || !state.dirty;
  document
    .querySelectorAll("[data-mode]")
    .forEach((b) => (b.disabled = blocked));
  for (const id of ["province-all", "province-clear"])
    $("#" + id).disabled = blocked;
  $("#entry-controls").disabled =
    blocked || !selectedEntry() || !online(agent(state.node));
  if (!state.busy) {
    for (const form of [$("#rule-form"), $("#entry-rule-form")]) {
      if (form) updateRuleForm(form);
    }
  }
};

const switchTab = (tab) => {
  state.tab = tab;
  document.querySelectorAll("[data-tab]").forEach((b) => {
    const active = b.dataset.tab === tab;
    b.setAttribute("aria-selected", String(active));
    b.tabIndex = active ? 0 : -1;
  });
  for (const name of ["global", "entry", "data", "events"])
    $("#tab-" + name).hidden = name !== tab;
  if (tab === "entry") {
    loadEntryTab().catch((e) => {
      if (!isAbortError(e)) status(errorText(e), true);
    });
  } else if (tab === "data") {
    loadDataTab().catch((e) => {
      if (!isAbortError(e)) {
        $("#catalog-status").textContent =
          e.status === 403 ? "需要数据源管理权限才能选择或添加来源。" : errorText(e);
      }
    });
  } else if (tab === "events") {
    loadEvents();
  }
};

document
  .querySelectorAll("[data-tab]")
  .forEach((b) => (b.onclick = () => switchTab(b.dataset.tab)));
$("#setup-provinces").onclick = () => switchTab("data");

let nodeFilter = "";
const closePicker = () => {
  $("#node-menu").hidden = true;
  $("#node-trigger").setAttribute("aria-expanded", "false");
  $("#node-search").value = "";
  nodeFilter = "";
  document
    .querySelectorAll("[data-online]")
    .forEach((b) =>
      b.setAttribute("aria-pressed", String(b.dataset.online === "")),
    );
};

const renderPicker = () => {
  const selectedAgent = agent(state.node);
  $("#node-label").textContent = state.node
    ? agentName(selectedAgent)
    : "选择节点";
  const dot = $("#node-trigger-dot");
  if (dot) {
    dot.className = "dot" + (selectedAgent && online(selectedAgent) ? " online" : "");
    dot.hidden = !state.node;
  }
  $("#node-hint").innerHTML = state.agents.length
    ? "只显示当前 IP 策略的节点。"
    : '当前插件尚无可用节点。<a href="/plugins/ip-policy" target="_top">打开插件详情</a>';
  const query = $("#node-search").value.trim().toLowerCase();
  const rows = state.agents.filter(
    (a) =>
      (!nodeFilter || (online(a) ? "online" : "offline") === nodeFilter) &&
      [a.name, a.last_seen_ip, a.ddns_domain].some((v) =>
        String(v || "")
          .toLowerCase()
          .includes(query),
      ),
  );
  const locale = currentLocale();
  rows.sort(
    $("#node-sort").value === "name"
      ? (a, b) => agentName(a).localeCompare(agentName(b), locale)
      : (a, b) =>
          (Date.parse(b.last_seen_at) || 0) - (Date.parse(a.last_seen_at) || 0),
  );
  $("#node-options").innerHTML = rows.length
    ? rows
        .map(
          (a) =>
            '<button type="button" role="option" aria-selected="' +
            (a.id === state.node) +
            '" data-node="' +
            esc(a.id) +
            '"><span class="dot ' +
            (online(a) ? "online" : "") +
            '"></span><span>' +
            esc(agentName(a)) +
            "</span><small>" +
            (online(a) ? "在线" : "离线") +
            "</small></button>",
        )
        .join("")
    : '<p class="ui-help-text">没有匹配的节点</p>';
  $("#node-options")
    .querySelectorAll("[data-node]")
    .forEach(
      (b) =>
        (b.onclick = () => {
          if (state.busy) return;
          state.node = b.dataset.node;
          state.token = "";
          state.page = 1;
          if (state.payload) {
            state.payload.entry = undefined;
            state.payload.entry_overlay = undefined;
          }
          closePicker();
          renderPicker();
          const url = new URL(location.href);
          url.searchParams.set("agent_id", state.node);
          url.searchParams.delete("node_id");
          history.replaceState(null, "", url);
          loadActiveState();
        }),
    );
};

$("#node-trigger").onclick = () => {
  const open = $("#node-menu").hidden;
  $("#node-menu").hidden = !open;
  $("#node-trigger").setAttribute("aria-expanded", String(open));
  if (open) {
    renderPicker();
    $("#node-search").focus();
  }
};
$("#node-search").oninput = renderPicker;
$("#node-sort").onchange = renderPicker;
document.querySelectorAll("[data-online]").forEach(
  (b) =>
    (b.onclick = () => {
      nodeFilter = b.dataset.online;
      document
        .querySelectorAll("[data-online]")
        .forEach((x) => x.setAttribute("aria-pressed", String(x === b)));
      renderPicker();
    }),
);
document.addEventListener("mousedown", (e) => {
  if (!$("#node-picker").contains(e.target)) closePicker();
});
$("#node-picker").onkeydown = (e) => {
  if (e.key === "Escape") {
    closePicker();
    $("#node-trigger").focus();
  }
  if (e.key === "ArrowDown" || e.key === "ArrowUp") {
    e.preventDefault();
    const rows = [...$("#node-options").querySelectorAll("button")];
    if (!rows.length) return;
    const i = rows.indexOf(document.activeElement);
    rows[
      (i + (e.key === "ArrowDown" ? 1 : -1) + rows.length) % rows.length
    ]?.focus();
  }
};

const loadEntryNames = async (node, entries = [], signal, force = false) => {
  if (!node) return;
  if (!force && state.cache.entryLabelsByNode.has(node)) {
    const cached = state.cache.entryLabelsByNode.get(node);
    for (const [key, label] of cached.entries()) state.labels.set(key, label);
    return;
  }
  const nodeLabels = new Map();
  const paths = [
    ["http-rule", "rules"],
    ["l4", "l4-rules"],
  ];
  const results = await Promise.allSettled(
    paths.map(async ([kind, path]) => {
      const d = await api(
        "/panel-api/agents/" + encodeURIComponent(node) + "/" + path,
        { signal },
      );
      return (d.rules || []).map((r) => {
        const type =
          kind === "l4"
            ? String(r.protocol).toLowerCase() === "udp"
              ? "udp-rule"
              : "tcp-rule"
            : kind;
        const address =
          kind === "l4"
            ? (r.listen_host || r.listen_address || "0.0.0.0") +
              ":" +
              (r.listen_port || r.port || "—")
            : r.frontend_url;
        return [
          node + "/" + type + "/" + r.id,
          (kind === "l4"
            ? type.startsWith("tcp")
              ? "TCP · "
              : "UDP · "
            : "HTTP · ") +
            (r.name ? r.name + " · " : "") +
            (address || "地址暂不可用"),
        ];
      });
    }),
  );
  if (signal?.aborted) return;
  for (const result of results) {
    if (result.status === "fulfilled") {
      for (const [key, label] of result.value) {
        nodeLabels.set(key, label);
        state.labels.set(key, label);
      }
    }
  }
  const managed = entries.filter(
    (x) => x.entry.node_id === node && x.entry.kind.startsWith("plugin-"),
  );
  if (managed.length) {
    try {
      const list = await api("/panel-api/plugins", { signal });
      const details = await Promise.allSettled(
        (list.plugins || [])
          .filter((p) => p.runtime_kind !== "wasm-policy")
          .map((p) =>
            api("/panel-api/plugins/" + encodeURIComponent(p.plugin_id), { signal }),
          ),
      );
      if (signal?.aborted) return;
      for (const result of details) {
        if (result.status !== "fulfilled") continue;
        const d = result.value;
        for (const snapshot of managed) {
          const entry = snapshot.entry,
            instance = d.instances?.find((i) => i.id === entry.id);
          if (!instance) continue;
          const title = d.package?.manifest?.name || "插件监听";
          const label =
            title +
            " · " +
            (entry.kind === "plugin-udp" ? "UDP" : "TCP") +
            " · " +
            agentName(agent(node));
          nodeLabels.set(entryKey(entry), label);
          state.labels.set(entryKey(entry), label);
        }
      }
    } catch {
      /* Keep an explicit unavailable label when metadata is not authorized. */
    }
  }
  state.cache.entryLabelsByNode.set(node, nodeLabels);
};

const renderSummary = () => {
  const mode = currentMode();
  const cfg = state.config;
  const selectedAgent = agent(state.node);
  const revision = state.payload?.policy?.desired?.version?.revision;
  const instanceVersion = state.payload?.policy?.desired?.version?.instance_version;
  const ruleCount = cfg?.rules?.length || 0;
  const provinceCount = cfg?.province_whitelist?.length || 0;
  const datasetCount = cfg?.datasets?.length || 0;

  $("#desired-mode").textContent = modeLabel(mode);
  $("#metric-global-mode").dataset.tone = mode === "enforce" ? "danger" : "warning";
  $("#default-action-summary").textContent =
    cfg?.default_action === "deny" ? "未命中时拒绝" : "未命中时允许";

  $("#global-coverage-summary").textContent = provinceCount
    ? ruleCount + " 条规则 · " + provinceCount + " 个省份"
    : ruleCount + " 条规则 · 未限省份";
  $("#dataset-summary").textContent = datasetCount
    ? datasetCount + " 个地理数据源"
    : "仅 IP / 网段";

  const hasIssues = Boolean(state.payload?.issues?.length);
  if (!state.payload?.ready) {
    $("#phase").textContent = "等待状态";
    $("#metric-apply-phase").dataset.tone = "";
    $("#node-status-summary").textContent = "管理服务尚未就绪";
  } else if (hasIssues) {
    $("#phase").textContent = "状态异常";
    $("#metric-apply-phase").dataset.tone = "warning";
    $("#node-status-summary").textContent = state.payload.issues[0];
  } else if (!state.node) {
    $("#phase").textContent = "已就绪";
    $("#metric-apply-phase").dataset.tone = "primary";
    $("#node-status-summary").textContent = "请选择节点查看入口与事件";
  } else if (!online(selectedAgent)) {
    $("#phase").textContent = "节点离线";
    $("#metric-apply-phase").dataset.tone = "warning";
    $("#node-status-summary").textContent = "当前节点离线";
  } else {
    $("#phase").textContent = "已就绪";
    $("#metric-apply-phase").dataset.tone = "success";
    $("#node-status-summary").textContent = "当前节点在线";
  }

  $("#generation").textContent = revision ? "版本 " + revision : "尚未下发";
  $("#version-meta-summary").textContent = instanceVersion
    ? "实例版本 " + instanceVersion
    : "全局期望快照";

  if (state.payload?.access?.can_write === false) {
    setHeaderPosture("只读", "ui-badge--warning");
  } else if (mode === "enforce") {
    setHeaderPosture("拦截模式", "ui-badge--danger");
  } else {
    setHeaderPosture("观察模式", "ui-badge--warning");
  }

  $("#tab-global-count").textContent = String(ruleCount);
  $("#tab-data-count").textContent = String(datasetCount);

  document
    .querySelectorAll("[data-mode]")
    .forEach((b) =>
      b.setAttribute("aria-pressed", String(b.dataset.mode === mode)),
    );

  $("#dirty-badge").hidden = !state.dirty;
  $("#readonly-badge").hidden = state.payload?.access?.can_write !== false;

  renderEntryPosture();
};

const renderEntryPosture = () => {
  const node = state.payload?.entry?.node;
  const settings = state.payload?.entry?.desired?.settings;
  const entryMode = settings?.entry_mode;
  const appliedMode =
    node?.applied?.settings?.entry_mode ||
    node?.applied?.settings?.default_mode ||
    entryMode ||
    savedMode();
  const entryRules = state.payload?.entry_overlay?.rules || [];

  $("#applied-mode").textContent = state.token ? modeLabel(appliedMode) : "请先选择入口";
  $("#entry-phase").textContent = !state.node
    ? "未选择节点"
    : !online(agent(state.node))
      ? "节点离线"
      : !state.token
        ? "请选择入口查看"
        : phaseLabel(node?.phase);
  $("#entry-generation").textContent =
    state.token && node?.applied?.version?.revision
      ? "版本 " + node.applied.version.revision
      : "尚未应用";
  $("#entry-rule-count").textContent = entryRules.length + " / 64";

  $("#entry-mode-hint").textContent = entryMode
    ? "此入口单独使用" + modeLabel(entryMode) + "模式。"
    : "继承全局" + modeLabel(savedMode()) + "模式。";
  for (const [id, value] of [
    ["entry-reset", undefined],
    ["entry-observe", "observe"],
    ["entry-enforce", "enforce"],
  ]) {
    $("#" + id).setAttribute("aria-pressed", String(entryMode === value));
  }
};

const renderEntries = () => {
  const entries = state.node
    ? state.entries.filter((x) => x.entry.node_id === state.node)
    : [];
  if (!entries.some((x) => x.entry.token === state.token)) {
    state.token = "";
    if (state.payload) {
      state.payload.entry = undefined;
      state.payload.entry_overlay = undefined;
    }
  }
  $("#entry-select").innerHTML =
    option("", state.node ? "请选择域名或监听端口" : "请先选择节点") +
    entries.map((x) => option(x.entry.token, entryName(x.entry))).join("");
  $("#entry-select").value = state.token;
  const selected = selectedEntry();
  $("#entry-hint").textContent = !state.node
    ? "先选择当前插件的节点，再设置该节点的入口。"
    : !entries.length
      ? "该节点没有可管理的入口。"
      : selected
        ? "以下设置仅作用于 " + entryName(selected) + "。"
        : "仅列出所选节点上本插件可管理的入口。";
  $("#entry-empty").hidden = !!selected;
  $("#entry-empty-title").textContent = !state.node
    ? "尚未选择节点"
    : !entries.length
      ? "该节点没有可管理的入口"
      : "尚未选择入口";
  $("#entry-empty-desc").textContent = !state.node
    ? "先选择当前插件的节点，再设置该节点的入口。"
    : !entries.length
      ? "请先在节点上添加 HTTP、TCP 或 UDP 入口，再回到这里设置专属规则。"
      : "从上方选择域名或监听端口，查看并设置它自己的规则和模式。";
  $("#entry-controls").hidden = !selected;
  if (!selected) {
    delete $("#entry-controls").dataset.entryReady;
    delete $("#entry-controls").dataset.entryToken;
  }
  const rules = state.payload?.entry_overlay?.rules || [];
  renderRuleList($("#entry-rules"), rules, true);
  renderEntryPosture();
  updateWriteAccess();
};

const ruleTypeLabel = (type) =>
  type === "ip" ? "单个 IP" : type === "cidr" ? "IP 网段" : "地理分类";

const ruleActionBadge = (action) =>
  action === "deny"
    ? '<span class="ui-badge ui-badge--danger">拒绝访问</span>'
    : '<span class="ui-badge ui-badge--success">允许访问</span>';

const renderRuleList = (root, rules, entry = false) => {
  root.innerHTML = rules.length
    ? rules
        .map(
          (r, i) =>
            '<tr><td><strong class="' +
            (r.selector.type === "classification" ? "" : "ip-rule-source--mono") +
            '">' +
            esc(ruleLabel(r)) +
            '</strong><small class="ip-rule-type-inline">' +
            ruleTypeLabel(r.selector.type) +
            '</small></td><td class="ip-type-col">' +
            ruleTypeLabel(r.selector.type) +
            "</td><td>" +
            ruleActionBadge(r.action) +
            '</td><td class="ip-actions-col"><button type="button" class="ui-btn ui-btn--danger-soft ui-btn--sm" data-remove="' +
            i +
            '">删除</button></td></tr>',
        )
        .join("")
    : '<tr><td colspan="4" class="ip-rule-empty">' +
      (entry
        ? "没有入口专属规则，将继续使用全局规则。"
        : "尚未添加全局规则。") +
      "</td></tr>";
  root.querySelectorAll("[data-remove]").forEach(
    (b) =>
      (b.onclick = async () => {
        if (state.busy) return;
        if (!entry) {
          state.config.rules.splice(Number(b.dataset.remove), 1);
          markDirty();
          renderRules();
          return;
        }
        const rule = rules[Number(b.dataset.remove)];
        if (!rule) return;
        if (
          !(await confirmAction(
            "删除入口规则",
            "将删除“" +
              ruleLabel(rule) +
              "”这条入口专属规则。删除后立即对该入口生效，且无法撤销，实际访问结果可能改变。",
          ))
        )
          return;
        mutate(async () => {
          const next = structuredClone(rules);
          next.splice(Number(b.dataset.remove), 1);
          const restore = setBusyButton(b, "正在删除…");
          status("正在删除入口规则…");
          try {
            await post("api/entry-rules", {
              entry: selectedEntry(),
              rules: next,
            });
          } finally {
            restore();
          }
          await loadSelectedEntry();
          status("已删除入口规则");
          NREUI.toast?.("入口规则已删除", "success");
        });
      }),
  );
};

const renderRules = () => {
  if (!state.config) return;
  const count = state.config.rules.length;
  $("#rule-count").textContent = count + " 条";
  $("#rule-quota").textContent = count + " / 256";
  renderRuleList($("#rules"), state.config.rules);
  const values = state.config.datasets
    .flatMap((d) =>
      d.classifications.map((c) =>
        option(
          d.id + "/" + c.id,
          classificationName(c) + " · " + sourceName(d.source_id),
        ),
      ),
    )
    .join("");
  for (const id of ["rule-classification", "entry-classification"]) {
    const old = $("#" + id).value;
    $("#" + id).innerHTML =
      option("", values ? "请选择已配置分类" : "尚未配置地理数据") + values;
    $("#" + id).value = old;
  }
  for (const form of [$("#rule-form"), $("#entry-rule-form")])
    updateRuleForm(form);
};

const updateRuleForm = (form) => {
  const type = form.elements.type.value,
    geo = type === "classification";
  form.querySelector("[data-value-field]").hidden = geo;
  form.querySelector("[data-class-field]").hidden = !geo;
  form.elements.value.required = !geo;
  form.elements.value.disabled = geo;
  form.elements.classification.required = geo;
  form.elements.classification.disabled = !geo;
  form.elements.value.placeholder =
    type === "cidr" ? "例如 192.0.2.0/24" : "例如 192.0.2.1";
  form.nextElementSibling.hidden =
    !geo || state.config?.datasets.some((d) => d.classifications.length);
};

const readRule = (form) => {
  const type = form.elements.type.value;
  let selector;
  if (type === "classification") {
    const [dataset_id, classification_id] =
      form.elements.classification.value.split("/");
    if (!dataset_id || !classification_id)
      throw userError("请选择地理分类", 400);
    selector = { type, dataset_id, classification_id };
  } else selector = { type, value: form.elements.value.value.trim() };
  return { id: newID("rule"), action: form.elements.action.value, selector };
};

for (const [id, isEntry] of [
  ["rule-form", false],
  ["entry-rule-form", true],
]) {
  const form = $("#" + id);
  form.elements.type.onchange = () => updateRuleForm(form);
  form.onsubmit = (e) => {
    e.preventDefault();
    if (!state.config || state.busy) return;
    mutate(async () => {
      const rule = readRule(form);
      if (isEntry) {
        if (!selectedEntry()) throw userError("请先选择入口", 400);
        const rules = [...(state.payload.entry_overlay?.rules || []), rule];
        if (rules.length > 64) throw userError("每个入口最多 64 条规则", 400);
        const restore = setBusyButton(
          form.querySelector('button[type="submit"]'),
          "正在保存…",
        );
        status("正在保存入口规则…");
        try {
          await post("api/entry-rules", { entry: selectedEntry(), rules });
        } finally {
          restore();
        }
        await loadSelectedEntry();
        status("入口规则已保存");
        NREUI.toast?.("入口规则已保存", "success");
      } else {
        if (state.config.rules.length >= 256)
          throw userError("最多 256 条全局规则", 400);
        state.config.rules.push(rule);
        markDirty();
        renderRules();
      }
      form.reset();
      updateRuleForm(form);
    });
  };
}

const regionDatasets = () =>
  (state.config?.datasets || []).filter((d) =>
    d.classifications.some((c) => c.kind === "region" && provinceName(c.name)),
  );

const renderProvinces = () => {
  if (!state.config) return;
  const datasets = regionDatasets();
  const old =
    $("#province-dataset").value ||
    state.config.province_whitelist[0]?.dataset_id;
  $("#province-empty").hidden = !!datasets.length;
  $("#province-settings").hidden = !datasets.length;
  $("#province-dataset").innerHTML = datasets
    .map((d) => option(d.id, sourceName(d.source_id)))
    .join("");
  if (datasets.some((d) => d.id === old)) $("#province-dataset").value = old;
  const dataset = datasets.find((d) => d.id === $("#province-dataset").value);
  const refs = new Set(
    state.config.province_whitelist.map(
      (r) => r.dataset_id + "/" + r.classification_id,
    ),
  );
  $("#provinces").innerHTML = (state.payload?.provinces || [])
    .map((p) => {
      const c = dataset?.classifications.find(
          (c) => c.kind === "region" && c.name === p.classification,
        ),
        key = c ? dataset.id + "/" + c.id : "";
      return (
        '<label class="ip-province-option" title="' +
        (key ? "" : "所选数据源未提供该省份") +
        '"><input type="checkbox" data-province="' +
        esc(key) +
        '" ' +
        (refs.has(key) ? "checked " : "") +
        (key ? "" : "disabled") +
        "><span>" +
        esc(p.name) +
        "</span></label>"
      );
    })
    .join("");
  $("#provinces")
    .querySelectorAll("input")
    .forEach(
      (input) =>
        (input.onchange = () => {
          const visible = new Set(
            [...$("#provinces").querySelectorAll("[data-province]")].map(
              (i) => i.dataset.province,
            ),
          );
          state.config.province_whitelist =
            state.config.province_whitelist.filter(
              (r) => !visible.has(r.dataset_id + "/" + r.classification_id),
            );
          for (const i of $("#provinces").querySelectorAll(":checked")) {
            const [dataset_id, classification_id] =
              i.dataset.province.split("/");
            state.config.province_whitelist.push({
              dataset_id,
              classification_id,
            });
          }
          markDirty();
          renderProvinceCount();
        }),
    );
  $("#province-coverage").textContent = dataset
    ? "按所选版本覆盖检查"
    : "尚未配置";
  $("#province-hint").textContent =
    "勾选后点击底部“保存配置”。未覆盖的 IPv4 / IPv6 地址无法确认省份，会被白名单拒绝；清空全部省份可停用白名单。";
  renderProvinceCount();
  filterProvinces();
};

const filterProvinces = () => {
  const query = ($("#province-search").value || "").trim().toLowerCase();
  let shown = 0;
  $("#provinces")
    .querySelectorAll("label")
    .forEach((label) => {
      const match = !query || label.textContent.toLowerCase().includes(query);
      label.hidden = !match;
      if (match) shown += 1;
    });
  if (query && !shown)
    $("#province-selected").textContent = "没有匹配的省份";
  else renderProvinceCount();
};

const renderProvinceCount = () => {
  if (!state.config) return;
  const names = new Set(
    state.config.province_whitelist
      .map(
        (r) =>
          state.config.datasets
            .find((d) => d.id === r.dataset_id)
            ?.classifications.find((c) => c.id === r.classification_id)?.name,
      )
      .filter(Boolean),
  );
  const n = names.size;
  $("#province-count").textContent = n
    ? "已选择 " + n + " 个省份" + (state.dirty ? " · 尚未保存" : " · 已保存")
    : "未启用白名单 · 不限制省份";
  const labels = [...names].map((name) => provinceName(name) || name);
  $("#province-selected").textContent = n
    ? "多选结果：" + labels.join("、")
    : "多选结果：未选择省份";
};

$("#province-dataset").onchange = renderProvinces;
$("#province-search").oninput = filterProvinces;
$("#province-all").onclick = () => {
  $("#provinces")
    .querySelectorAll("label:not([hidden]) input:not(:disabled)")
    .forEach((i) => {
      i.checked = true;
    });
  $("#provinces input:not(:disabled)")?.dispatchEvent(new Event("change"));
};
$("#province-clear").onclick = () => {
  state.config.province_whitelist = [];
  markDirty();
  renderProvinces();
};
$("#default-action").onchange = () => {
  if (state.config) {
    state.config.default_action = $("#default-action").value;
    markDirty();
  }
};

document.querySelectorAll("[data-mode]").forEach(
  (b) =>
    (b.onclick = () => {
      if (state.busy || !state.config) return;
      if (b.dataset.mode === currentMode()) return;
      state.draftMode = b.dataset.mode;
      markDirty();
    }),
);

const discardDraft = () => {
  if (state.busy || !state.dirty || !state.savedSnapshot) return;
  state.config = structuredClone(state.savedSnapshot.config);
  state.draftMode = state.savedSnapshot.mode;
  $("#default-action").value = state.config.default_action;
  clearDirty();
  renderRules();
  renderProvinces();
  status("已放弃未保存的全局修改");
  NREUI.toast?.("已放弃未保存的全局修改", "info");
};

$("#discard").onclick = discardDraft;

const save = async (trigger) => {
  if (!state.config) return;
  const nextMode = currentMode();
  if (
    nextMode === "enforce" &&
    savedMode() !== "enforce" &&
    !(await confirmAction(
      "启用拦截模式",
      "命中拒绝规则或省份白名单之外的访问将被拒绝。此设置应用于所有使用本策略的入口。",
    ))
  )
    return;
  const restore = setBusyButton(
    trigger || $("#save"),
    trigger?.classList.contains("ui-btn--sm") ? "保存中…" : "正在保存…",
  );
  status("正在保存全局配置…");
  try {
    await post("api/config", { mode: nextMode, config: state.config });
  } finally {
    restore();
  }
  clearDirty();
  await loadCoreState();
  status("全局配置已保存");
  NREUI.toast?.("全局配置已保存", "success");
};

$("#save").onclick = () => mutate(() => save($("#save")));

$("#entry-select").onchange = () => {
  if (state.busy) {
    $("#entry-select").value = state.token;
    return;
  }
  state.token = $("#entry-select").value;
  if (!state.token) {
    if (state.payload) {
      state.payload.entry = undefined;
      state.payload.entry_overlay = undefined;
    }
    renderEntries();
    return;
  }
  loadSelectedEntry().catch((error) => {
    if (!isAbortError(error)) status(errorText(error), true);
  });
};

for (const [id, mode, reset] of [
  ["entry-reset", "", true],
  ["entry-observe", "observe", false],
  ["entry-enforce", "enforce", false],
]) {
  $("#" + id).onclick = () =>
    mutate(async () => {
      const entry = selectedEntry();
      if (!entry) throw userError("请先选择入口", 400);
      if (
        reset &&
        (state.payload?.entry_overlay?.rules?.length || 0) > 0 &&
        !(await confirmAction(
          "恢复全局设置",
          "恢复继承会同时删除此入口的专属规则。是否继续？",
        ))
      )
        return;
      if (
        mode === "enforce" &&
        !(await confirmAction(
          "拦截此入口",
          "此入口将执行全局与专属规则中的拒绝结果。",
        ))
      )
        return;
      const restore = setBusyButton($("#" + id), "保存中…");
      status("正在保存入口模式…");
      try {
        await post("api/entry-mode", { entry, mode, reset });
      } finally {
        restore();
      }
      await loadSelectedEntry();
      status("入口模式已更新");
      NREUI.toast?.("入口模式已更新", "success");
    });
}

const applyCorePayload = (payload) => {
  const prevDatasets = state.payload?.datasets;
  const prevBindings = state.payload?.bindings;
  const prevEntry = state.payload?.entry;
  const prevOverlay = state.payload?.entry_overlay;

  state.payload = {
    ...payload,
    datasets:
      payload.datasets?.length || !prevDatasets
        ? payload.datasets || []
        : prevDatasets,
    bindings:
      payload.bindings?.length || !prevBindings
        ? payload.bindings || []
        : prevBindings,
    entry: payload.entry !== undefined ? payload.entry : prevEntry,
    entry_overlay:
      payload.entry_overlay !== undefined ? payload.entry_overlay : prevOverlay,
  };

  const serverMode = payload.policy?.desired?.settings?.default_mode || "observe";
  state.savedSnapshot = {
    config: structuredClone(payload.config),
    mode: serverMode,
  };

  if (!state.dirty) {
    state.config = structuredClone(payload.config);
    state.draftMode = serverMode;
  }

  $("#workspace").hidden = false;
  $("#workspace").dataset.ready = "true";
  clearLoadStates();
  $("#default-action").value = state.config.default_action;
  syncDraftBar();
  renderSummary();
  renderRules();
  renderProvinces();
  renderDatasets();
  $("#tab-global").dataset.ready = "true";
  if (state.config?.datasets?.length && !state.sourcesLoaded) {
    loadSources(undefined, false).catch(() => {
      /* Source names fall back cleanly to source_id when datasets API is unavailable. */
    });
  }
};

const loadCoreState = async ({ initialPayload = null, includeDatasets = false } = {}) => {
  const seq = ++state.seq;
  const signal = nextSignal("main");
  const node = state.node;
  status("正在读取策略状态…");
  try {
    let payload = initialPayload;
    if (!payload) {
      const params = new URLSearchParams({
        include_entries: "false",
        include_datasets: includeDatasets ? "true" : "false",
        include_events: "false",
      });
      if (node) params.set("node_id", node);
      payload = await api("api/state?" + params, { signal });
    }
    if (seq !== state.seq || signal.aborted) return;
    if (includeDatasets) {
      state.cache.datasetsByNode.set(node || "__none__", {
        datasets: payload.datasets || [],
        bindings: payload.bindings || [],
      });
    }
    applyCorePayload(payload);
    status(
      payload.issues?.length
        ? payload.issues.join("；")
        : state.dirty
          ? "状态已更新，未保存的全局修改已保留。"
          : "状态已更新",
      !!payload.issues?.length,
    );
  } catch (error) {
    if (seq !== state.seq || isAbortError(error)) return;
    if (!state.payload) $("#workspace").hidden = true;
    reportLoadError(error, !!state.payload);
    $("#phase").textContent = "状态读取失败";
  }
};

const loadEntryTab = async (force = false) => {
  const node = state.node;
  const cacheKey = node || "__all__";
  const signal = nextSignal("entry");
  $("#tab-entry").dataset.ready = "false";
  if (!force && state.cache.entriesByNode.has(cacheKey)) {
    state.entries = state.cache.entriesByNode.get(cacheKey);
    await loadEntryNames(node, state.entries, signal, false);
    if (signal.aborted) return;
    renderEntries();
    $("#tab-entry").dataset.ready = "true";
    if (state.token && selectedEntry()) {
      await loadSelectedEntry();
    }
    return;
  }
  const params = new URLSearchParams({
    include_entries: "true",
    include_datasets: "false",
    include_events: "false",
  });
  if (node) params.set("node_id", node);
  if (state.token) params.set("entry_token", state.token);
  const payload = await api("api/state?" + params, { signal });
  if (signal.aborted) return;
  const entries = Array.isArray(payload.entries) ? payload.entries : [];
  state.entries = entries;
  state.cache.entriesByNode.set(cacheKey, entries);
  await loadEntryNames(node, entries, signal, force);
  if (signal.aborted) return;
  if (state.payload) {
    state.payload.entry = payload.entry;
    state.payload.entry_overlay = payload.entry_overlay;
  }
  renderEntries();
  $("#tab-entry").dataset.ready = "true";
  if (state.token && selectedEntry()) {
    $("#entry-controls").dataset.entryReady = "true";
    $("#entry-controls").dataset.entryToken = state.token;
  }
};

const loadSelectedEntry = async () => {
  const token = state.token;
  const node = state.node;
  if (!token) {
    renderEntries();
    return;
  }
  const signal = nextSignal("entryDetail");
  delete $("#entry-controls").dataset.entryReady;
  const params = new URLSearchParams({
    entry_token: token,
    include_entries: "false",
    include_datasets: "false",
    include_events: "false",
  });
  if (node) params.set("node_id", node);
  const payload = await api("api/state?" + params, { signal });
  if (signal.aborted || token !== state.token) return;
  if (state.payload) {
    state.payload.entry = payload.entry;
    state.payload.entry_overlay = payload.entry_overlay;
  }
  renderEntries();
  if (selectedEntry()) {
    $("#entry-controls").dataset.entryReady = "true";
    $("#entry-controls").dataset.entryToken = token;
  }
};

const loadDatasetStatuses = async (force = false) => {
  const node = state.node;
  const cacheKey = node || "__none__";
  if (!state.config?.datasets?.length) {
    if (state.payload) {
      state.payload.datasets = [];
      state.payload.bindings = [];
    }
    renderDatasets();
    return;
  }
  if (!force && state.cache.datasetsByNode.has(cacheKey)) {
    const cached = state.cache.datasetsByNode.get(cacheKey);
    if (state.payload) {
      state.payload.datasets = cached.datasets;
      state.payload.bindings = cached.bindings;
    }
    renderDatasets();
    return;
  }
  const signal = nextSignal("data");
  const params = new URLSearchParams({
    include_entries: "false",
    include_datasets: "true",
    include_events: "false",
  });
  if (node) params.set("node_id", node);
  const payload = await api("api/state?" + params, { signal });
  if (signal.aborted) return;
  const datasets = Array.isArray(payload.datasets) ? payload.datasets : [];
  const bindings = Array.isArray(payload.bindings) ? payload.bindings : [];
  state.cache.datasetsByNode.set(cacheKey, { datasets, bindings });
  if (state.payload) {
    state.payload.datasets = datasets;
    state.payload.bindings = bindings;
  }
  renderDatasets();
};

const loadDataTab = async (force = false) => {
  $("#tab-data").dataset.ready = "false";
  const tasks = [];
  if (force || !state.sourcesLoaded) {
    tasks.push(
      loadSources(undefined, force).catch((e) => {
        if (!isAbortError(e)) {
          $("#catalog-status").textContent =
            e.status === 403 ? "需要数据源管理权限才能选择或添加来源。" : errorText(e);
        }
      }),
    );
  }
  tasks.push(
    loadDatasetStatuses(force).catch((e) => {
      if (!isAbortError(e)) status(errorText(e), true);
    }),
  );
  await Promise.all(tasks);
  $("#tab-data").dataset.ready = "true";
};

const loadActiveState = async ({ force = false, initialPayload = null } = {}) => {
  await loadCoreState({ initialPayload });
  if (!state.payload?.ready) return;
  if (state.tab === "entry") {
    await loadEntryTab(force).catch((e) => {
      if (!isAbortError(e)) status(errorText(e), true);
    });
  } else if (state.tab === "data") {
    await loadDataTab(force);
  } else if (state.tab === "events") {
    await loadEvents();
  }
};

const loadAgents = async ({ force = false } = {}) => {
  if (force) invalidateCaches();
  const signal = nextSignal("main");
  const [all, plugin, payload] = await Promise.all([
    api("/panel-api/agents", { signal }),
    api("/panel-api/plugins/ip-policy", { signal }),
    api(
      "api/state?include_entries=false&include_datasets=false&include_events=false",
      { signal },
    ),
  ]);
  if (signal.aborted) return;
  state.plugin = plugin;
  const instances = Array.isArray(plugin.instances) ? plugin.instances : [];
  const ids = new Set(
    instances.flatMap((i) => (Array.isArray(i?.targets) ? i.targets : [])),
  );
  for (const a of plugin.agent_statuses || [])
    if (a?.target_scope === "active" && a.agent_id) ids.add(a.agent_id);
  for (const entry of plugin.published_entries || [])
    if (entry?.agent_id) ids.add(entry.agent_id);
  // Automatic policy faces (declared via package.runtime.policy) apply across
  // Host-authorized nodes rather than per-node instance.targets selections.
  if (plugin.package?.runtime?.policy) {
    if (instances.length > 0) {
      for (const a of all.agents || []) {
        if (a?.id) ids.add(a.id);
      }
    }
    const entryPayload = await api(
      "api/state?include_entries=true&include_datasets=false&include_events=false",
      { signal },
    ).catch(() => null);
    if (signal.aborted) return;
    if (entryPayload) {
      const entries = Array.isArray(entryPayload.entries)
        ? entryPayload.entries
        : [];
      state.entries = entries;
      for (const item of entries) {
        if (item?.entry?.node_id) ids.add(item.entry.node_id);
      }
    }
  }
  state.agents = (all.agents || []).filter((a) => ids.has(a.id));
  const requested =
    state.node ||
    new URLSearchParams(location.search).get("agent_id") ||
    new URLSearchParams(location.search).get("node_id");
  state.node = state.agents.some((a) => a.id === requested)
    ? requested
    : state.agents.length === 1
      ? state.agents[0].id
      : "";
  renderPicker();
  await loadActiveState({ force, initialPayload: payload });
};

$("#load").onclick = () => {
  if (!state.busy) {
    loadAgents({ force: true }).catch((e) => {
      if (!isAbortError(e)) reportLoadError(e, !!state.payload);
    });
  }
};

const coverageLabel = (c) =>
  ({
    full: "完整",
    complete: "完整",
    partial: "部分",
    none: "无覆盖",
    unknown: "未知",
  })[c] || "未知";

const versionLabel = (v) =>
  v.revision ||
  (v.created_at
    ? getDateOnlyFormatter().format(new Date(v.created_at))
    : "已校验版本");

const selectedSource = () =>
  state.sources.find((s) => s.source.id === $("#source-select").value);

const byteLabel = (bytes) =>
  Number.isFinite(bytes) && bytes >= 0
    ? (bytes / 1048576).toFixed(1) + " MiB"
    : "大小未提供";

const safeURL = (value) => {
  try {
    const u = new URL(value);
    return ["https:", "http:"].includes(u.protocol) ? u.href : "";
  } catch {
    return "";
  }
};

const loadSources = async (selected, force = false) => {
  if (force || !state.sourcesLoaded || selected) {
    const data = await api("/panel-api/datasets");
    state.sources = (data.sources || []).filter((s) =>
      ["geoip", "geo-mmdb", "cidr"].includes(s.source?.format),
    );
    state.sourcesLoaded = true;
  }
  const old = selected || $("#source-select").value;
  $("#source-select").innerHTML =
    option("", state.sources.length ? "选择数据源" : "尚未添加数据源") +
    state.sources.map((s) => option(s.source.id, s.source.name)).join("");
  if (state.sources.some((s) => s.source.id === old))
    $("#source-select").value = old;
  $("#catalog-status").textContent = state.sources.length
    ? "选择已有来源，或添加数据发布方提供的新来源。"
    : "尚无数据源。点击“添加数据源”，选择数据文件即可导入。";
  renderDatasets();
  renderRules();
  renderProvinces();
  if (selected || (!state.versions.length && $("#source-select").value))
    await loadVersions();
};

const renderVersionInfo = () => {
  const source = selectedSource(),
    version = state.versions.find(
      (v) => v.digest === $("#version-select").value,
    );
  if (!source) {
    $("#version-info").replaceChildren();
    return;
  }
  const license = safeURL(version?.license_url || source.source.license_url);
  $("#version-info").innerHTML =
    "<p>" +
    esc(source.source.name) +
    " · " +
    (version
      ? esc(versionLabel(version)) +
        " · 索引 " +
        byteLabel(version.index_bytes) +
        " · IPv4 " +
        coverageLabel(version.coverage?.ipv4) +
        " / IPv6 " +
        coverageLabel(version.coverage?.ipv6)
      : "尚无可用版本，先获取数据并完成校验。") +
    (license
      ? ' · <a href="' +
        esc(license) +
        '" target="_blank" rel="noopener noreferrer">查看许可</a>'
      : "") +
    '</p><div class="ui-row"><button type="button" id="refresh-source" class="ui-btn ui-btn--secondary ui-btn--sm">获取最新版本</button><button type="button" id="reload-versions" class="ui-btn ui-btn--ghost ui-btn--sm">刷新版本列表</button><button type="button" id="delete-version" class="ui-btn ui-btn--ghost ui-btn--sm">删除未使用版本</button><button type="button" id="delete-source" class="ui-btn ui-btn--ghost ui-btn--sm">删除未使用来源</button></div><p class="ui-help-text">手动获取版本，不在插件中另存副本。删除会检查使用和回退引用；仍被引用的数据不会删除。</p>' +
    (source.failure
      ? '<p class="ui-error-text">上次获取未完成：' +
        esc(source.failure) +
        "。请检查下载地址和格式后重试。</p>"
      : "");
  $("#refresh-source").onclick = () =>
    mutate(async () => {
      await post("api/dataset", {
        dataset: { action: "refresh", source_id: source.source.id },
      });
      await loadSources(source.source.id, true);
      status("已请求获取最新版本。若尚未出现，请稍后刷新版本列表。");
    });
  $("#refresh-source").hidden = !source.source.url;
  $("#reload-versions").onclick = () =>
    loadVersions().catch((e) => {
      if (!isAbortError(e)) status(errorText(e), true);
    });
  $("#delete-version").disabled = !version;
  for (const [id, action] of [
    ["delete-version", "delete-version"],
    ["delete-source", "delete-source"],
  ]) {
    $("#" + id).onclick = () =>
      mutate(async () => {
        if (
          !(await confirmAction(
            action === "delete-version" ? "删除所选旧版本" : "删除共享数据源",
            action === "delete-version"
              ? "只删除不再使用且不用于回退的版本。系统会再次检查引用。"
              : "此来源属于共享目录。确认不再使用后删除；若其它插件或回退快照仍在引用，系统会拒绝删除。",
          ))
        )
          return;
        try {
          await post("/panel-api/datasets/control", {
            action,
            source_id: source.source.id,
            ...(action === "delete-version"
              ? { version_digest: version.digest }
              : {}),
          });
        } catch (e) {
          if (e.status === 409)
            throw userError("该版本或来源仍被使用或用于回退，无法删除。", 409);
          throw e;
        }
        $("#source-select").value =
          action === "delete-source" ? "" : source.source.id;
        state.versions = [];
        state.classes = [];
        state.classKeys.clear();
        await loadSources(
          action === "delete-source" ? undefined : source.source.id,
          true,
        );
        if (action === "delete-source") await loadVersions();
        status("已删除未使用数据。");
      });
  }
};

const loadVersions = async () => {
  const seq = ++state.catalogSeq,
    source = $("#source-select").value;
  const signal = nextSignal("catalog");
  state.versions = [];
  state.classes = [];
  state.classKeys.clear();
  state.cursor = "";
  delete $("#catalog-classes").dataset.catalogReady;
  $("#version-select").innerHTML = option("", "正在读取版本…");
  $("#catalog-classes").replaceChildren();
  updateWriteAccess();
  if (!source) {
    $("#version-select").innerHTML = option("", "先选择数据源");
    renderVersionInfo();
    return;
  }
  try {
    const d = await api(
      "/panel-api/datasets/" +
        encodeURIComponent(source) +
        "/catalog?limit=100",
      { signal },
    );
    if (seq !== state.catalogSeq || signal.aborted) return;
    state.versions = d.versions || [];
    $("#version-select").innerHTML =
      option("", "选择已校验版本") +
      state.versions
        .map((v) =>
          option(
            v.digest,
            versionLabel(v) +
              (v.digest === selectedSource()?.current_digest
                ? " · 当前版本"
                : ""),
          ),
        )
        .join("");
    if (state.versions.length) {
      $("#version-select").value = state.versions.some(
        (v) => v.digest === selectedSource()?.current_digest,
      )
        ? selectedSource().current_digest
        : state.versions[0].digest;
    }
    renderVersionInfo();
    await loadClasses();
  } catch (e) {
    if (seq !== state.catalogSeq || isAbortError(e)) return;
    $("#version-select").innerHTML = option("", "版本读取失败");
    $("#catalog-status").textContent =
      e.status === 403 ? "没有查看数据版本的权限。" : errorText(e);
    renderVersionInfo();
  }
};

const loadClasses = async (append = false) => {
  const seq = ++state.catalogSeq,
    source = $("#source-select").value,
    version = $("#version-select").value;
  const signal = nextSignal("catalog");
  if (!append) {
    state.classes = [];
    state.classKeys.clear();
    state.cursor = "";
    delete $("#catalog-classes").dataset.catalogReady;
  }
  renderVersionInfo();
  if (!source || !version) {
    renderClasses();
    return;
  }
  const q = new URLSearchParams({ version_digest: version, limit: "100" });
  if (append && state.cursor) q.set("cursor", state.cursor);
  $("#bind").disabled = true;
  $("#more-classes").disabled = true;
  try {
    const d = await api(
      "/panel-api/datasets/" + encodeURIComponent(source) + "/catalog?" + q,
      { signal },
    );
    if (seq !== state.catalogSeq || signal.aborted) return;
    const valid = (d.classifications || []).filter(
      (c) =>
        ["country", "region", "cidr"].includes(c.classification?.kind) &&
        !(c.classification.attributes || []).length,
    );
    const seen = new Set(
      state.classes.map(
        (c) => c.classification.kind + "/" + c.classification.name,
      ),
    );
    state.classes.push(
      ...valid.filter(
        (c) => !seen.has(c.classification.kind + "/" + c.classification.name),
      ),
    );
    state.cursor = d.next_cursor || "";
    const existing = state.config?.datasets.find((x) => x.source_id === source);
    for (const c of state.classes) {
      if (
        existing?.classifications.some(
          (x) =>
            x.kind === c.classification.kind &&
            x.name === c.classification.name,
        )
      ) {
        state.classKeys.add(
          c.classification.kind + "/" + c.classification.name,
        );
      }
    }
    renderClasses();
    $("#catalog-classes").dataset.catalogReady = "true";
  } catch (e) {
    if (seq === state.catalogSeq && !isAbortError(e)) {
      $("#catalog-classes").textContent = errorText(e);
      status(errorText(e), true);
    }
  } finally {
    if (seq === state.catalogSeq) $("#more-classes").disabled = false;
  }
};

const renderClasses = () => {
  const q = $("#classification-search").value.trim().toLowerCase();
  const rows = state.classes.filter((c) =>
    [
      c.display_name,
      classificationName(c.classification),
      c.classification.name,
    ].some((v) =>
      String(v || "")
        .toLowerCase()
        .includes(q),
    ),
  );
  $("#catalog-classes").innerHTML = rows.length
    ? rows
        .map((c) => {
          const key = c.classification.kind + "/" + c.classification.name;
          return (
            '<label><input type="checkbox" value="' +
            esc(key) +
            '" ' +
            (state.classKeys.has(key) ? "checked" : "") +
            "><span>" +
            esc(
              classificationName({
                ...c.classification,
                display_name: c.display_name,
              }),
            ) +
            "<small>IPv4 " +
            coverageLabel(c.coverage?.ipv4) +
            " · IPv6 " +
            coverageLabel(c.coverage?.ipv6) +
            "</small></span></label>"
          );
        })
        .join("")
    : '<p class="ui-help-text">' +
      (state.classes.length
        ? "没有匹配的分类。"
        : "所选版本尚无可用分类。请先获取数据版本。") +
      "</p>";
  $("#catalog-classes")
    .querySelectorAll("input")
    .forEach(
      (i) =>
        (i.onchange = () => {
          if (i.checked) state.classKeys.add(i.value);
          else state.classKeys.delete(i.value);
          renderBindingHint();
        }),
    );
  $("#more-classes").hidden = !state.cursor;
  renderBindingHint();
};

const renderBindingHint = () => {
  $("#binding-hint").textContent =
    (!state.node ? "请先选择节点。" : "") +
    "已选择 " +
    state.classKeys.size +
    " 个分类。使用数据后，可在全局或入口规则中选择这些分类；省份分类同时用于省份白名单。已有配置分类会保留。";
  $("#binding-draft-note").hidden = !state.dirty;
  updateWriteAccess();
};

$("#source-select").onchange = () => loadVersions();
$("#version-select").onchange = () => loadClasses();
$("#more-classes").onclick = () => loadClasses(true);
$("#classification-search").oninput = renderClasses;

$("#select-province-classes").onclick = async () => {
  if (!$("#version-select").value) {
    status("请先选择数据源和版本", true);
    return;
  }
  const source = $("#source-select").value,
    version = $("#version-select").value;
  while (state.cursor) {
    const cursor = state.cursor;
    await loadClasses(true);
    if (
      source !== $("#source-select").value ||
      version !== $("#version-select").value
    )
      return;
    if (state.cursor === cursor) {
      status("分类加载未完成，请重试", true);
      return;
    }
  }
  for (const item of state.classes) {
    if (
      item.classification.kind === "region" &&
      provinceName(item.classification.name)
    ) {
      state.classKeys.add("region/" + item.classification.name);
    }
  }
  renderClasses();
};

$("#clear-classes").onclick = () => {
  state.classKeys.clear();
  renderClasses();
};

$("#binding-form").onsubmit = (e) => {
  e.preventDefault();
  mutate(async () => {
    const source = selectedSource(),
      version = $("#version-select").value,
      node = state.node;
    if (!source || !version || !state.classKeys.size || !node)
      throw userError("请选择节点、数据源、版本和分类", 400);
    const config = structuredClone(state.config);
    let definition = config.datasets.find(
      (d) => d.source_id === source.source.id,
    );
    if (!definition) {
      if (config.datasets.length >= 4) throw userError("最多使用 4 个数据源", 400);
      definition = {
        id: newID("geo"),
        source_id: source.source.id,
        classifications: [],
      };
      config.datasets.push(definition);
    }
    for (const item of state.classes) {
      const c = item.classification;
      if (
        !state.classKeys.has(c.kind + "/" + c.name) ||
        definition.classifications.some(
          (x) => x.kind === c.kind && x.name === c.name,
        )
      )
        continue;
      definition.classifications.push({
        id: newID("class"),
        name: c.name,
        kind: c.kind,
      });
    }
    if (definition.classifications.length > 64)
      throw userError("每个数据源最多选择 64 个分类", 400);
    const nextMode = currentMode();
    if (
      nextMode === "enforce" &&
      savedMode() !== "enforce" &&
      !(await confirmAction(
        "启用拦截模式",
        "命中拒绝规则或省份白名单之外的访问将被拒绝。此设置应用于所有使用本策略的入口。",
      ))
    )
      return;
    const restore = setBusyButton($("#bind"), "正在绑定…");
    status("正在校验并绑定数据…");
    try {
      await post("api/binding", {
        binding: {
          source_id: source.source.id,
          version_digest: version,
          dataset_id: definition.id,
          node_ids: [node],
          mode: nextMode,
          config,
        },
      });
    } finally {
      restore();
    }
    clearDirty();
    state.cache.datasetsByNode.clear();
    await loadCoreState({ includeDatasets: true });
    status("数据已绑定，分类现可用于规则和省份白名单。");
    NREUI.toast?.("数据已绑定", "success");
  });
};

const renderDatasets = () => {
  if (!state.config) return;
  const views = state.payload?.datasets || [],
    bindings = state.payload?.bindings || [];
  $("#datasets").innerHTML = state.config.datasets.length
    ? state.config.datasets
        .map((d) => {
          const view = views.find((v) => v.definition.id === d.id),
            binding = bindings.find((b) => b.source_id === d.source_id),
            version =
              view?.versions?.find(
                (v) => v.digest === binding?.desired?.spec?.version_digest,
              ) || view?.versions?.[0],
            current = view?.status;
          return (
            '<article class="dataset-card"><header><strong>' +
            esc(sourceName(d.source_id)) +
            '</strong><span class="ui-badge ui-badge--plain">' +
            esc(state.node ? phaseLabel(current?.phase) : "未选择节点") +
            "</span></header><p>" +
            d.classifications.length +
            " 个分类 · " +
            d.classifications.filter(
              (c) => c.kind === "region" && provinceName(c.name),
            ).length +
            " 个大陆省份</p><dl><dt>使用版本</dt><dd>" +
            esc(version ? versionLabel(version) : "尚未绑定") +
            "</dd><dt>应用状态</dt><dd>" +
            esc(
              !state.node
                ? "选择节点查看"
                : current?.applied
                  ? "节点已应用"
                  : current?.failure
                    ? "应用失败"
                    : "等待节点应用",
            ) +
            "</dd><dt>用途</dt><dd>全局规则 / 入口规则" +
            (d.classifications.some(
              (c) => c.kind === "region" && provinceName(c.name),
            )
              ? " / 省份白名单"
              : "") +
            "</dd></dl>" +
            (view?.error
              ? '<p class="ui-error-text">' + esc(view.error) + "</p>"
              : "") +
            '<button type="button" class="ui-btn ui-btn--ghost ui-btn--sm" data-source-edit="' +
            esc(d.source_id) +
            '">查看分类 / 更换版本</button><details><summary>版本校验信息</summary><code>' +
            esc(binding?.desired?.spec?.version_digest || "尚无版本") +
            "</code></details></article>"
          );
        })
        .join("")
    : '<p class="ui-empty ip-dataset-empty">还没有使用地理数据。单 IP 和网段规则可直接配置；国家或省份规则需要先选择上方数据。</p>';
  $("#datasets")
    .querySelectorAll("[data-source-edit]")
    .forEach(
      (b) =>
        (b.onclick = () => {
          switchTab("data");
          loadSources(b.dataset.sourceEdit, false).catch((e) => {
            if (!isAbortError(e)) status(errorText(e), true);
          });
          $("#source-select").focus();
        }),
    );
};

$("#add-source").onclick = () => {
  $("#source-form").reset();
  $("#source-error").textContent = "";
  openModal("#source-dialog");
};
$("#source-close").onclick = () => closeModal("#source-dialog");

$("#source-form").elements.file.onchange = () => {
  const file = $("#source-form").elements.file.files[0];
  if (!file) return;
  const form = $("#source-form");
  form.elements.name.value = file.name.replace(/\.[^.]+$/, "").slice(0, 128);
  const extension = file.name.split(".").at(-1).toLowerCase();
  if (extension === "mmdb") form.elements.format.value = "geo-mmdb";
  else if (extension === "dat") form.elements.format.value = "geoip";
  else if (extension === "txt") form.elements.format.value = "cidr";
};

$("#source-form").onsubmit = (e) => {
  e.preventDefault();
  if (state.busy) return;
  const form = e.currentTarget;
  const file = form.elements.file.files[0];
  if (!file || file.size === 0 || file.size > 128 * 1024 * 1024) {
    $("#source-error").textContent = "请选择非空且不超过 128 MiB 的数据文件。";
    return;
  }
  mutate(async () => {
    const id = newID("source");
    let created = false;
    const source = {
      id,
      name: form.elements.name.value.trim() || file.name.slice(0, 128),
      format: form.elements.format.value,
      license_url: form.elements.license_url.value.trim(),
      refresh_interval_seconds: 0,
    };
    try {
      status("正在校验所选文件…");
      let fileBuffer = await file.arrayBuffer();
      const hash = await crypto.subtle.digest("SHA-256", fileBuffer);
      fileBuffer = null;
      const expected =
        "sha256:" +
        Array.from(new Uint8Array(hash), (b) =>
          b.toString(16).padStart(2, "0"),
        ).join("");
      await api("/panel-api/datasets/" + encodeURIComponent(id), {
        method: "PUT",
        body: JSON.stringify({ source, retrieval: { allow_private: false } }),
      });
      created = true;
      status("正在上传数据文件…");
      const uploaded = await api(
        "/panel-api/datasets/" + encodeURIComponent(id) + "/uploads",
        {
          method: "POST",
          headers: { "Content-Type": "application/octet-stream" },
          body: file,
        },
      );
      if (uploaded.artifact_digest !== expected)
        throw userError("上传文件校验失败，请重新选择文件。", 400);
      status("正在解析数据并建立索引…");
      await post("/panel-api/datasets/control", {
        action: "import",
        source_id: id,
        candidate: {
          revision: "import-" + Date.now(),
          artifact_digest: uploaded.artifact_digest,
          expected_digest: expected,
        },
      });
      closeModal("#source-dialog");
      await loadSources(id, true);
      status("数据已导入。选择需要的分类后，点击“使用所选数据”。");
    } catch (error) {
      if (created) {
        try {
          await post("/panel-api/datasets/control", {
            action: "delete-source",
            source_id: id,
          });
        } catch {
          error = userError(
            error.message + " 导入来源暂未清理，请在数据目录检查。",
            error.status || 500,
          );
        }
      }
      $("#source-error").textContent = errorText(error);
      throw error;
    }
  });
};

const reasonLabel = (value) =>
  ({
    1: "无法确认来源身份",
    2: "地理数据暂不可用",
    3: "缺少所需分类",
    4: "检查超过资源预算",
    8: "数据格式无效",
    9: "该地址族没有覆盖数据",
    10: "授权已撤销",
    rule_matched: "命中 IP 策略规则",
    source_unauthenticated: "无法确认来源身份",
    dataset_unavailable: "地理数据暂不可用",
    classification_missing: "缺少所需分类",
    budget_exceeded: "检查超过资源预算",
    coverage_unknown: "该地址族没有覆盖数据",
  })[value] || (value ? "检查未完成" : "命中策略规则");

const formatEventTime = (value) => {
  if (!value) return "时间未提供";
  const parsed = new Date(value);
  return Number.isNaN(parsed.getTime())
    ? String(value)
    : getDateTimeFormatter().format(parsed);
};

const eventWindowCutoff = (windowKey) => {
  const durations = { "1h": 3600e3, "24h": 86400e3, "7d": 7 * 86400e3 };
  const ms = durations[windowKey];
  return ms ? Date.now() - ms : 0;
};

const normalizeEvent = (row) => {
  const e = row.metadata
    ? {
        ...row.metadata,
        action: row.metadata.action || row.result,
        created_at: row.created_at,
        path: row.path || row.metadata.path,
        code: row.action,
      }
    : row;
  const c = e.context || {};
  const rawMode = e.disposition || e.action || c.mode || "";
  const category = ["deny", "denied", "enforce"].includes(rawMode)
    ? "deny"
    : rawMode === "observe"
      ? "observe"
      : "skip";
  const resultLabel =
    category === "deny"
      ? "已拦截"
      : rawMode === "observe"
        ? "仅观察"
        : rawMode === "allow" || rawMode === "allowed"
          ? "已允许"
          : "检查异常";
  const resultClass =
    category === "deny"
      ? "result-deny"
      : rawMode === "allow" || rawMode === "allowed"
        ? "result-allow"
        : "result-observe";
  const entryId = c.entry_id || e.entry_id || "";
  const ruleId = c.rule_id || e.rule_id || "";
  const sourceIP = c.source_address || e.source_address || "";
  const path = e.path || "";
  const rawReason = c.reason ?? e.reason ?? "";
  const nodeId = c.node_id || e.agent_id || state.node || "";
  const target = state.entries.find(
    (x) => x.entry.id === entryId && x.entry.node_id === state.node,
  )?.entry;
  const rule = [
    ...(state.config?.rules || []),
    ...(state.payload?.entry_overlay?.rules || []),
  ].find((r) => r.id === ruleId);
  const entryDisplay = target ? entryName(target) : e.site || "入口信息未提供";
  const ruleDisplay = rule ? ruleLabel(rule) : ruleId || "规则信息未提供";
  const reasonDisplay = reasonLabel(rawReason);
  const ts = Date.parse(e.created_at || "");
  const searchText = [
    sourceIP,
    path,
    entryDisplay,
    ruleDisplay,
    ruleId,
    resultLabel,
    reasonDisplay,
    rawReason,
    e.code,
  ]
    .filter(Boolean)
    .join(" ")
    .toLowerCase();
  return {
    raw: e,
    createdAt: e.created_at || "",
    ts,
    sourceIP: sourceIP || "未提供",
    path: path || "—",
    rawPath: path.toLowerCase(),
    nodeId,
    entryDisplay,
    ruleDisplay,
    ruleId,
    category,
    resultLabel,
    resultClass,
    reasonDisplay,
    rawReason: rawReason ? String(rawReason) : "—",
    code: e.code || "—",
    searchText,
  };
};

const rebuildEventIndex = () => {
  state.indexedEvents = (state.recentEvents || []).map(normalizeEvent);
};

const renderEventDrawer = (item) => {
  if (!item) return;
  const nodeObj = agent(item.nodeId);
  const badgeTone =
    item.category === "deny"
      ? "ui-badge--danger"
      : item.resultClass === "result-allow"
        ? "ui-badge--success"
        : "ui-badge--warning";
  $("#event-dialog-subtitle").textContent = formatEventTime(item.createdAt);
  $("#event-dialog-body").innerHTML =
    '<div><span class="ui-badge ' +
    badgeTone +
    '">' +
    esc(item.resultLabel) +
    '</span></div><dl class="ip-detail-grid">' +
    '<div class="ip-detail-item"><dt>时间</dt><dd class="ui-mono">' +
    esc(formatEventTime(item.createdAt)) +
    "</dd></div>" +
    '<div class="ip-detail-item"><dt>来源 IP</dt><dd class="ui-mono">' +
    esc(item.sourceIP) +
    "</dd></div>" +
    '<div class="ip-detail-item"><dt>请求路径</dt><dd class="ui-mono">' +
    esc(item.path) +
    "</dd></div>" +
    '<div class="ip-detail-item"><dt>所属节点</dt><dd>' +
    esc(nodeObj ? agentName(nodeObj) : item.nodeId || "未提供") +
    "</dd></div>" +
    '<div class="ip-detail-item"><dt>入口</dt><dd>' +
    esc(item.entryDisplay) +
    "</dd></div>" +
    '<div class="ip-detail-item"><dt>命中规则</dt><dd>' +
    esc(item.ruleDisplay) +
    (item.ruleId && item.ruleId !== item.ruleDisplay
      ? ' <span class="ui-mono">(' + esc(item.ruleId) + ")</span>"
      : "") +
    "</dd></div>" +
    '<div class="ip-detail-item"><dt>原因</dt><dd>' +
    esc(item.reasonDisplay) +
    "</dd></div>" +
    '<div class="ip-detail-item"><dt>事件代码</dt><dd class="ui-mono">' +
    esc(item.code) +
    "</dd></div>" +
    '<div class="ip-detail-item"><dt>原始原因</dt><dd class="ui-mono">' +
    esc(item.rawReason) +
    "</dd></div>" +
    "</dl>";
};

$("#event-dialog-close").onclick = () => closeModal("#event-dialog");
$("#event-dialog-done").onclick = () => closeModal("#event-dialog");

const renderEvents = (rows) => {
  state.visiblePageEvents = rows;
  $("#events").innerHTML = rows
    .map((item, index) => {
      const badgeTone =
        item.category === "deny"
          ? "ui-badge--danger"
          : item.resultClass === "result-allow"
            ? "ui-badge--success"
            : "ui-badge--warning";
      return (
        '<tr><td class="ip-event-time-col ui-mono">' +
        esc(formatEventTime(item.createdAt)) +
        '</td><td class="ip-event-source-col ui-mono">' +
        esc(item.sourceIP) +
        '</td><td class="ip-event-path-col ui-mono">' +
        esc(item.path) +
        '</td><td class="ip-event-target-col">' +
        esc(item.entryDisplay) +
        "<small>" +
        esc(item.ruleDisplay) +
        '</small></td><td class="ip-event-result-col"><span class="ui-badge ' +
        badgeTone +
        '">' +
        esc(item.resultLabel) +
        '</span></td><td class="ip-event-reason-col">' +
        esc(item.reasonDisplay) +
        '</td><td class="ip-actions-col"><button type="button" class="ui-btn ui-btn--ghost ui-btn--sm" data-event-detail="' +
        index +
        '" aria-label="查看事件详情">详情</button></td></tr>'
      );
    })
    .join("");
  $("#events")
    .querySelectorAll("[data-event-detail]")
    .forEach(
      (btn) =>
        (btn.onclick = () => {
          const item = state.visiblePageEvents[Number(btn.dataset.eventDetail)];
          if (!item) return;
          state.activeEvent = item;
          renderEventDrawer(item);
          openModal("#event-dialog");
        }),
    );
};

const renderEventPage = () => {
  const mode = $("#event-mode").value,
    windowKey = $("#event-window")?.value || "",
    cutoff = eventWindowCutoff(windowKey),
    pathFilter = ($("#event-path")?.value || "").trim().toLowerCase(),
    search = $("#event-search").value.trim().toLowerCase();
  const rows = (state.indexedEvents || []).filter((item) => {
    if (mode && mode !== item.category) return false;
    if (pathFilter && !item.rawPath.includes(pathFilter)) return false;
    if (cutoff && (Number.isNaN(item.ts) || item.ts < cutoff)) return false;
    return !search || item.searchText.includes(search);
  });
  const totalPages = Math.max(1, Math.ceil(rows.length / 10));
  state.page = Math.max(1, Math.min(state.page, totalPages));
  renderEvents(rows.slice((state.page - 1) * 10, state.page * 10));
  $("#events-empty").hidden = !!rows.length;
  $("#events-empty").textContent =
    "当前返回的最近记录中没有匹配事件。这里不是完整拦截历史，不能据此判断没有发生拦截。";
  $("#events-page").textContent =
    "最近记录 · 第 " +
    state.page +
    " / " +
    totalPages +
    " 页 · " +
    rows.length +
    " 条";
  $("#events-prev").disabled = state.page <= 1;
  $("#events-next").disabled = state.page * 10 >= rows.length;
};

const loadEvents = async () => {
  clearTimeout(state.eventPathTimer);
  state.eventPathTimer = 0;
  const seq = ++state.eventSeq,
    node = state.node;
  const signal = nextSignal("events");
  $("#tab-events").dataset.ready = "false";
  $("#events-prev").disabled = true;
  $("#events-next").disabled = true;
  $("#events").replaceChildren();
  $("#events-empty").hidden = false;
  if (!node) {
    state.loadedEventPath = "";
    state.recentEvents = [];
    state.indexedEvents = [];
    $("#events-empty").textContent = "先选择节点，再查看它的 IP 策略诊断记录。";
    $("#tab-events").dataset.ready = "true";
    return;
  }
  $("#events-empty").textContent = "正在读取最近记录…";
  try {
    const cacheKey = node || "__all__";
    const needEntries = !state.cache.entriesByNode.has(cacheKey);
    const params = new URLSearchParams({
      node_id: node,
      include_entries: needEntries ? "true" : "false",
      include_datasets: "false",
      include_events: "true",
    });
    const pathFilter = ($("#event-path")?.value || "").trim();
    if (pathFilter) params.set("path", pathFilter);
    const cutoff = eventWindowCutoff($("#event-window")?.value || "");
    if (cutoff) params.set("since", new Date(cutoff).toISOString());
    const payload = await api("api/state?" + params, { signal });
    if (seq !== state.eventSeq || node !== state.node || signal.aborted) return;
    if (needEntries && Array.isArray(payload.entries)) {
      state.entries = payload.entries;
      state.cache.entriesByNode.set(cacheKey, payload.entries);
      await loadEntryNames(node, payload.entries, signal, false);
      if (seq !== state.eventSeq || signal.aborted) return;
    }
    if (payload.issues?.some((issue) => issue.includes("诊断事件")))
      throw userError("诊断记录暂时不可用，请稍后重试。", 503);
    state.recentEvents = Array.isArray(payload.events) ? payload.events : [];
    state.loadedEventPath = pathFilter.toLowerCase();
    state.page = 1;
    rebuildEventIndex();
    $("#event-retention").textContent =
      "仅显示现有接口返回的最近记录，下面的翻页只对本次结果分组；不代表完整历史。记录保存和清理由控制面板统一管理。";
    renderEventPage();
    $("#tab-events").dataset.ready = "true";
  } catch (error) {
    if (seq !== state.eventSeq || isAbortError(error)) return;
    state.recentEvents = [];
    state.indexedEvents = [];
    state.loadedEventPath = "";
    $("#events-empty").textContent = errorText(error) + " 请稍后点击“刷新事件”重试。";
    $("#event-retention").textContent =
      "读取未完成，不能据此判断是否发生拦截。";
    $("#tab-events").dataset.ready = "true";
  }
};

$("#events-refresh").onclick = loadEvents;
$("#events-prev").onclick = () => {
  state.page--;
  renderEventPage();
};
$("#events-next").onclick = () => {
  state.page++;
  renderEventPage();
};
$("#event-mode").onchange = () => {
  state.page = 1;
  renderEventPage();
};

if ($("#event-window")) {
  $("#event-window").onchange = () => {
    state.page = 1;
    if (state.node) loadEvents();
    else renderEventPage();
  };
}

if ($("#event-path")) {
  const scheduleEventPathReload = (immediate = false) => {
    clearTimeout(state.eventPathTimer);
    state.eventPathTimer = 0;
    if (!state.node) return;
    const currentPath = ($("#event-path")?.value || "").trim().toLowerCase();
    const loadedPath = state.loadedEventPath || "";
    const widenedOrCleared =
      loadedPath !== "" &&
      (currentPath === "" || !currentPath.includes(loadedPath));
    if (!widenedOrCleared && !immediate) return;
    if (immediate || currentPath === "") {
      loadEvents();
      return;
    }
    state.eventPathTimer = setTimeout(() => {
      state.eventPathTimer = 0;
      loadEvents();
    }, 180);
  };
  $("#event-path").oninput = () => {
    state.page = 1;
    renderEventPage();
    scheduleEventPathReload(false);
  };
  $("#event-path").onchange = () => {
    state.page = 1;
    const currentPath = ($("#event-path")?.value || "").trim().toLowerCase();
    if (state.node && currentPath !== (state.loadedEventPath || "")) {
      scheduleEventPathReload(true);
    } else {
      renderEventPage();
    }
  };
}

$("#event-search").oninput = () => {
  clearTimeout(state.eventSearchTimer);
  state.eventSearchTimer = setTimeout(() => {
    state.eventSearchTimer = 0;
    state.page = 1;
    renderEventPage();
  }, 150);
};

$("#retry-load").onclick = () => {
  if (!state.busy) {
    loadAgents({ force: true }).catch((error) => {
      if (!isAbortError(error)) reportLoadError(error, !!state.payload);
    });
  }
};

window.addEventListener("beforeunload", (e) => {
  if (state.dirty) {
    e.preventDefault();
    e.returnValue = "";
  }
});

if (window.NREUI?.i18n?.onChange) {
  window.NREUI.i18n.onChange(() => {
    renderPicker();
    if (state.config) {
      renderSummary();
      renderRules();
      renderProvinces();
      renderDatasets();
    }
    if (state.tab === "entry") renderEntries();
    if (state.tab === "data") {
      renderVersionInfo();
      if (state.classes.length) renderClasses();
    }
    if (state.recentEvents.length) {
      rebuildEventIndex();
      renderEventPage();
      if ($("#event-dialog")?.open && state.activeEvent) {
        const refreshed =
          state.indexedEvents.find((item) => item.raw === state.activeEvent.raw) ||
          state.activeEvent;
        renderEventDrawer(refreshed);
      }
    }
  });
}

loadAgents().catch((error) => {
  if (!isAbortError(error)) reportLoadError(error);
});
