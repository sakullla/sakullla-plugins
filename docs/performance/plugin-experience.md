# 插件界面、慢连接与资源开销

2026-12-28 · Docker 应用、DoH、WAF 和资源加速

## 用户最常做的事

| 页面 | 同类产品的做法 | 这次调整 |
| --- | --- | --- |
| Docker 应用 | [Portainer 容器日志](https://docs.portainer.io/user/docker/containers/logs)提供搜索和匹配项跳转 | 列表直接进入日志。搜索、跳转、复制覆盖已读取的完整内容，页面分段显示，每段最多 500 行。节点分开刷新，单个慢节点不会挡住其他节点。 |
| DoH | [AdGuard Home 配置](https://github.com/AdguardTeam/AdGuardHome/wiki/Configuration)把上游选择和缓存容量分开设置 | 首页突出复制地址、测试和设备接入。A 与 AAAA 并行查询，先显示先到的结果，可单独重试失败的一项。后端对等价的并发请求共用上游查询。 |
| WAF | [Cloudflare 自定义规则](https://developers.cloudflare.com/waf/custom-rules/)按顺序处理规则，阻断动作可以终止后续检查 | 总览分别开关 Web 防护和 IP 访问控制。HTTP 先检查 IP，若单独绑定限流则随后执行，最后检查 Web。TCP、UDP 只使用本插件的 IP 检查。 |
| 资源加速 | Docker 分别介绍[镜像加速](https://docs.docker.com/docker-hub/image-library/mirror/)与[按平台导出镜像](https://docs.docker.com/reference/cli/docker/image/save/) | 转换地址和离线打包各有入口。支持批量添加镜像、选择平台、固定摘要、复用重复层和复制导入命令。 |

关闭某项后，已同步的节点跳过对应检查、观察和新事件记录。开启后沿用已保存的配置。两项均关闭时，独立限流仍遵循自己的开关。旧系统升级先更新控制面和 Agent，再启用新版 WAF。请保留原 IP 实例直至迁移成功，详见 [WAF 升级说明](../../plugins/waf/README.md#upgrade-from-a-separate-ip-policy)。

## 慢连接验证

在本机 Chromium 中使用固定数据和延迟响应。时间包括浏览器调度，不代表公网服务等级。静态资源对照使用同一份 Docker 页面和同一套 gzip、内容版本缓存，通过本地 HTTP/1.1 服务对每个 HTML、JS、CSS 响应延迟 1.5 秒。两组各运行三次，记录导航开始到 `loadEventEnd` 的中位数，不含业务接口的后续工作。

| 加载方式 | 首次静态请求数，含页面 | JS 与 CSS 压缩后字节数 | 首次加载 | 再次打开 |
| --- | ---: | ---: | ---: | ---: |
| 单文件分别加载 | 25 | 425,811 | 7.654 秒 | 1.583 秒 |
| 样式和脚本分组，入口脚本优先下载 | 5 | 412,574 | 3.175 秒 | 1.572 秒 |

两组重访都仅请求 HTML。分组保留主题脚本的执行顺序，每个响应解压后小于主应用 1 MiB 上限。遇到不相邻标签、额外属性、缺失或超限文件时回退为单文件。API 数据不进入这套静态缓存。

| 操作 | 注入的延迟 | 观察到的结果 |
| --- | --- | --- |
| Docker 日志连续点击 15 次 | 两轮响应体各停顿 12 秒 | 首轮发出 1 个请求，9,000 行中展示 500 行，相同快照未重建列表。 |
| WAF 连续触发 85 次读取 | 旧响应 15.5 秒，新响应 7.5 秒 | 实际读取 2 次，显示新条件的结果。 |
| 资源加速连续提交 14 次搜索 | 旧响应 18.2 秒，新响应 9.2 秒 | 搜索 2 次，迟到的结果未覆盖当前列表。 |
| DoH 双栈查询连续提交 8 次 | A 3.7 秒，AAAA 16.5 秒 | 每种记录各请求 1 次，先看到 IPv4，随后补齐 IPv6。 |

保存操作未收到确认时，界面重新读取目标供核对，避免自动重复提交。IP 规则写入携带开始编辑时的实例版本和策略版本。旧版本提交返回冲突，避免覆盖其他管理员的修改。

## 资源开销

本地对照使用 Windows amd64、Intel i7-9700F、Go 1.27.4 和 Rust 1.100.1。插件基线为 `b20f1ec`，主应用基线为 `da349751`，同一场景对照使用相同负载。下表取三次基准的中位数。分配量按每次操作统计，Wasm 线性内存按单个已初始化实例统计。两者都不能直接推算进程常驻内存。

| 负载 | 优化前 | 优化后 |
| --- | ---: | ---: |
| Docker 读取 128 条缓存统计的分配量 | 1,677,500 B | 94,384 B |
| DoH 满载 4,096 条缓存时插入并淘汰 | 113.63 μs | 0.21 μs |
| DoH 同一冷查询并发 16 次，模拟上游 10 ms | 15.85 次上游调用 | 1 次上游调用 |
| 8 层镜像拉取会话，模拟每个响应 12 ms | 16 次请求 | 9 次请求 |
| 每 MiB 流式传输主动刷新 | 32 次 | 5 次 |
| Web 模块线性内存 | 4,849,664 B | 2,424,832 B |
| IP 模块线性内存 | 1,310,720 B | 1,376,256 B |
| Web 处理 64 KiB 未命中请求体 | 1.200 ms | 0.531 ms |
| Agent 仅启用 IP 检查时处理上传的分配量 | 215,437 B | 2,794 B |
| 控制面合成 256 站点策略的查询数 | 256 条 | 1 条 |
| 同一批站点合成的分配量 | 26,301,425 B | 1,020,093 B |

两项各启用一个实例时，线性内存合计从 6,160,384 B 降至 3,801,088 B。只用 IP 时多用一个 64 KiB 内存页。短无请求体的 Web 放行样本中位数从 20.2 μs 变为 21.1 μs。流式传输减少了主动刷新和内存分配，内存接收器基准中每 MiB 耗时从 29.7 μs 变为 39.1 μs。实际链路上的收益与延迟、带宽和浏览器调度有关。

## WAF 0.5.1 的请求体检查

上一节的 Wasm 基准用于对照早期版本。下面的测试另行启用 Agent 使用的 wazero 取消检查，覆盖解码、规则匹配和实例重置。通过本地测试加载 0.5.0 发布包和 0.5.1 候选包中的 Wasm，沿用相同请求和宿主函数。每个场景串行执行 135 次，共三轮。表中取三轮单次平均耗时的中位数。

| 请求体 | 0.5.0 | 0.5.1 |
| --- | ---: | ---: |
| 8 KiB 逐行 JSON | 1.04 ms | 0.37 ms |
| 8 KiB 表单 | 4.48 ms | 1.19 ms |
| 8 KiB 链接列表 | 3.33 ms | 1.23 ms |
| 64 KiB 逐行 JSON | 10.30 ms | 2.61 ms |
| 64 KiB 表单 | 97.99 ms | 10.63 ms |
| 64 KiB 链接列表 | 50.97 ms | 13.63 ms |

基准允许慢样本运行至结束。真实 Web 检查仍有 20 ms 执行预算。64 KiB 表单在 0.5.1 的三轮平均耗时分别为 10.63、9.99、26.96 ms。机器负载和调度会影响结果，尤其是大请求体。默认窗口为 8 KiB，调大前应在目标节点验证。两版样本的 Web 实例线性内存均为 2,424,832 B，Wasm 文件由 204,010 B 增至 209,494 B。

## WAF 0.5.2 的长文本匹配

表单和链接经常重复出现相同的分隔符。0.5.2 同时比较匹配串的首尾字节，每批筛选 32 个起点，再按顺序完整核对每个可能的匹配。这样可减少单个字符反复触发的逐次查找。测试还逐项比较了匹配位置，包括重叠命中、分块边界、末尾命中和原始大小写。

下表记录单次耗时的中位数和第 95 百分位，单位为毫秒。测试在 Windows amd64、Core i7-9700F 上使用 0.5.1 正式包和 0.5.2 本地候选包。沿用上节的三种输入和取消检查，每个实例先预热 3 次，再交替执行 225 次，用高精度计时器记录每次执行和重置的耗时。两节的统计口径不同。

| 请求体 | 0.5.1 中位数 | 0.5.2 中位数 | 0.5.1 P95 | 0.5.2 P95 |
| --- | ---: | ---: | ---: | ---: |
| 8 KiB 逐行 JSON | 0.371 | 0.291 | 0.495 | 0.391 |
| 8 KiB 表单 | 1.189 | 0.628 | 2.082 | 1.097 |
| 8 KiB 链接列表 | 1.164 | 0.543 | 1.258 | 0.602 |
| 64 KiB 逐行 JSON | 2.513 | 1.923 | 3.673 | 2.802 |
| 64 KiB 表单 | 8.602 | 4.327 | 10.218 | 5.147 |
| 64 KiB 链接列表 | 9.225 | 4.145 | 14.791 | 6.598 |

这次 64 KiB 链接测试中，达到 20 毫秒的样本从 9 次降至 0 次。短 JSON 请求的中位数均约 0.045 毫秒。Web 实例线性内存保持 2,424,832 B，Wasm 文件增加 2,021 B。实测不包含公网传输、排队或生产节点的并发负载。实际检查仍受 20 毫秒预算约束，建议保留默认 8 KiB 窗口。

## 复查方法

下面的命令从插件仓库运行。浏览器用例覆盖重复操作、取消、响应乱序和错误恢复。截图用于检查布局。

```sh
go test ./internal/ui/assetcache ./testing/ui
node --test plugins/docker-app/testing/ui/latency.test.mjs plugins/doh/testing/ui/diagnostics.test.mjs plugins/waf/testing/ui/latency.test.mjs plugins/accelerator-sources/testing/ui/workflow.test.mjs
node --test --test-concurrency=1 testing/ui/capture.test.mjs testing/ui/i18n.test.mjs
node testing/ui/capture.mjs --plugin docker-app,doh,waf,accelerator-sources --size 1440,768,390,280
go test -run '^$' -bench BenchmarkSlowNodeRead -benchmem -count=3 -cpu=4 ./plugins/docker-app
go test -run '^$' -bench 'Benchmark(MemoryCacheFull|DoHSlowBurst)' -benchmem -count=3 ./plugins/doh
go test -run '^$' -bench 'Benchmark(LayerPullSession|Stream)$' -benchmem -count=3 ./plugins/accelerator-sources/internal/imagetar ./plugins/accelerator-sources/internal/streaming
cargo build -p sakullla-waf --target wasm32-unknown-unknown --release --locked
go test -run TestWAFLinearMemory -bench 'Benchmark(WAFWasmEval(AllowClean|64KiBBodyClean)|IPPolicyWasmEvalCIDRAllow)$' -cpu=2 -benchmem -count=3 ./testing/hostfixture
go test -run '^$' -bench '^BenchmarkWAFWasmBodyWithCancellationChecks$' -cpu=2 -benchtime=135x -benchmem -count=3 ./testing/hostfixture
```

主应用基准从 `nginx-reverse-emby` 根目录运行。

```sh
go -C go-agent test -run '^$' -bench BenchmarkPolicyUpload -benchmem -count=3 ./internal/modules/http
go -C panel/backend-go test -run '^$' -bench BenchmarkComposeSitePolicies -benchmem -count=3 ./internal/controlplane/storage
```
