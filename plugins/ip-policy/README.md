# IP 策略

`ip-policy` 是一个正式双执行面插件包：control-plane RPC 进程提供专用中文管理页，Agent 上的 `nre:policy/v1` WASM guest 在 HTTP、TCP、UDP 和受管插件入口执行同一不可变策略。它不修改系统防火墙，不读取本地 MMDB，也不兼容或迁移 ForwardX 配置。IP 插件此前没有正式部署，因此安装只创建全新实例；初始模式是 typed `observe`，原始决策默认 `allow`。

管理面只调用公开 SDK 0.11 的 `dataset.control`、`dataset.binding`、`dataset.resolve/query` 与 `policy.control`。入口仅从 Host `list-entries` 列表选择，用 Host 签发的 token 调用 `inspect`/`replace-entry`/`reset-entry`；模式与完整 IP overlay 通过同一次双 CAS 原子更新。数据绑定、guest Config 和默认模式需要一起变化时，管理面使用 `DatasetBindingInstanceUpdate` 一次提交，避免发布任何中间快照。失败的下载、摘要、分类、预算或节点候选不会替换 `applied`/`last_good`。

入口 token 只用于管理授权，不写入插件 Config、可信来源或 WASM 输入。入口删除、重建或 TCP/UDP 协议替换后，页面必须重新读取 Host 列表；旧 token 不能继续检查或修改新入口。

## 管理页

- 顶部状态条展示全局模式、规则与省份白名单覆盖、应用状态与全局配置版本，并与入口专属页内的所选入口状态区分离。节点按当前插件的部署目标或自动策略的授权入口筛选，支持名称搜索、在线状态筛选与语言感知排序。入口显示域名、监听端口或插件名称，内部 ID 和授权 token 不作为表单输入。
- 全局规则、全局模式与省份白名单作用于所有使用本策略的入口；修改先进入底部固定保存条草稿，支持显式“保存配置”或“放弃修改”，切换节点、查看入口或刷新状态均保留未保存的全局草稿。入口专属规则只补充到所选入口，拒绝结果优先。
- 页面按当前标签按需请求 `api/state` 对应分区（`include_entries` / `include_datasets` / `include_events`）并在节点维度缓存，切换标签、节点或筛选条件时通过 `AbortController` 取消过期请求。页面完整接入 `NREUI` 宿主主题、`data-ui-tabs`、`data-ui-dialog` 与中英文双语翻译（含本地化日期与国家/地区名称格式）。
- 地理数据从现有通用数据目录选择。导入文件时自动计算并验证 SHA-256，单文件最多 128 MiB，不启用定时下载、不另建插件文件缓存。分类和版本均从真实目录选择，校验或绑定失败保留原配置。共享来源仍受宿主的使用与回退引用保护，可显式删除不再使用的版本或来源。
- 卸载使用现有 `cleanup` 合同删除本插件实例、配置、授权和自有数据，并解除数据消费引用；共享数据不属于插件私有缓存，不误删其它消费者仍使用的数据。
- 诊断页只读取现有 `api/state` 返回的最近记录，支持防抖搜索、路径/结果/时间范围筛选、分页以及事件详情抽屉，不新建主项目审计接口、采集器或持久事件库。当前宿主先取最近 100 条全局审计再筛选插件与节点，因此列表不代表完整历史；保留期限由宿主统一管理。

界面回归：`node plugins/ip-policy/testing/ui/run.mjs`。可通过 `NRE_UI_BROWSER` 指定 Chromium 浏览器；报告和三个宽度的截图输出到 `dist/ip-policy-ui/`。

## Configuration contract

唯一 guest Config 是一个不超过 64 KiB 的严格 JSON object：

```json
{"schema":"sakullla.ip-policy/v1","default_action":"allow","datasets":[{"id":"province-data","source_id":"dbip-cn-province","classifications":[{"id":"guangdong","name":"cn-44","kind":"region"}]}],"province_whitelist":[{"dataset_id":"province-data","classification_id":"guangdong"}],"rules":[{"id":"deny-admin","action":"deny","selector":{"type":"cidr","value":"192.0.2.0/24"}}]}
```

`datasets` 的数组位置是一基事件 `dataset_index`；每个 `classifications` 的位置是该数据集内的一基 `classification_index`。分类只包含 `id`、SDK `name` 和 `kind` (`cidr|country|region`)。policy query wire 不携带属性，所以 Config 不接受 `attributes`；GeoSite 的 `!cn` 属性可以在通用数据源目录显示，但不会混入 IP 查询目标。

规则 ID 和字典 ID 使用 `[a-z][a-z0-9-]{0,31}`。单 IP 必须是 canonical IPv4/IPv6，CIDR 必须已经 masked。classification selector 只能引用同一 Config 内存在的字典项。全局规则最多 256 条，数据集最多 4 个，每个数据集最多 64 个分类。

入口 stage payload 使用严格结构 `{"schema":"sakullla.ip-policy-overlay/v1","rules":[]}`，最多 64 条规则，并只引用基础 Config 的数据集字典。有效规则字典先放全局规则，再放入口规则；因此入口事件 `rule_index` 从 `len(global rules)+1` 开始。所有 deny 在全局和入口两层之间优先于 allow，最后才使用 `default_action`。Host 的 typed `raw-decision-v1` 设置独立控制默认和入口 `observe|enforce`，guest Config 与 overlay 都不含模式。成功响应 payload 始终为空。

`province_whitelist` 是 allow 规则之前的硬门槛：配置任一省份后，只有查询结果 `covered && matched` 的所选省份通过。其它省份、境外、未知地址族和未覆盖族都产生原始 deny；普通 `country:cn` allow 不能扩大省份白名单。省级 IPv6 当前按真实数据标为 `partial` 或 `none`，未知结果不会借用全国 IPv6 覆盖。

大陆 31 个省级分类固定为：北京 `cn-11`、天津 `cn-12`、河北 `cn-13`、山西 `cn-14`、内蒙古 `cn-15`、辽宁 `cn-21`、吉林 `cn-22`、黑龙江 `cn-23`、上海 `cn-31`、江苏 `cn-32`、浙江 `cn-33`、安徽 `cn-34`、福建 `cn-35`、江西 `cn-36`、山东 `cn-37`、河南 `cn-41`、湖北 `cn-42`、湖南 `cn-43`、广东 `cn-44`、广西 `cn-45`、海南 `cn-46`、重庆 `cn-50`、四川 `cn-51`、贵州 `cn-52`、云南 `cn-53`、西藏 `cn-54`、陕西 `cn-61`、甘肃 `cn-62`、青海 `cn-63`、宁夏 `cn-64`、新疆 `cn-65`。固定回归样例覆盖北京、江苏、广东和广西。

诊断只使用固定 `PolicySecurityEvent`：`IPRuleMatch` 或 `IPCheckFailure`、原始 `Allow|Deny`、一基字典索引，以及 `SourceUnauthenticated`、`DatasetUnavailable`、`ClassificationMissing`、`BudgetExceeded`、`DataInvalid`、`CoverageUnknown` 等枚举原因。事件不携带请求路径、header、body、凭据或其它业务载荷；最终 observe/enforce 结论由 Host 的 typed policy 事件表达。

数据源由 Host 管理并展示真实来源、许可、固定修订、版本和每分类 IPv4/IPv6 覆盖。支持现有 V2Fly GeoIP、Loyalsoldier GeoIP 与 DB-IP City Lite 省份投影；页面不会把 package metadata 当作底层数据授权证明。
