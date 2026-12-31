# 生产运维手册

本文档记录当前已验证的 production 基线，并严格区分“新 locale 首次生产部署”和“已有 locale 日常维护部署”。项目进度和部署历史见 [PROJECT_STATE.md](PROJECT_STATE.md)；新增语言的完整阶段导航见 [新增 Locale 执行手册](NEW_LOCALE_RUNBOOK.md)。

**Site v2 release/deployment 审计结果：FAILED（2026-10-14）。** 下文现有入口仍是 ACTIVE 的 Tour production 路径；不能据其历史 PASS 或共享 helper 推定 current activated Site v2 Homepage / translation / Learn / Docs、assets-go-dev、batch/repeat、verifier 和 search closeout 已通过。[完整 executable inventory](RELEASE_EXECUTABLE_INVENTORY.json) 与[跨入口审计](SITE_V2_RELEASE_PATH_AUDIT.md)记录当前缺口、逐模式检查和修复合同。Site v2 发布前必须闭合其中阻塞项；本次审计不授权任何 Production mutation，也未改写历史 evidence。

本文档中的标准 Production 终端步骤由维护者 Local terminal 执行，并使用相同命令、前置条件、验收标准和停止规则。AI execution environment 准备完整命令并直接消费维护者回传的合法终态，remote 默认 0；真实 failure diagnosis 与明确 remote 请求按[Call-Zero-First](WORKFLOW_HANDOFF.md#call-zero-first-交接合同)处理。语言闭环与 Production 的 deterministic repository / shell workflow 均默认 Local terminal，不按耗时授权 AI remote mutation。只有明确标为 **HUMAN GATE** 的 UI 操作仍必须由维护者人工完成；其他步骤虽是 deterministic，也不因此改由 AI 自动运行。

`preview` browser verifier、shared-assets Production、`publish` / prerender、`first-production`、maintenance Production 与 IndexNow closeout 等 deterministic workflow 与所有短步骤同样默认由维护者本地终端执行，与预计耗时无关。ChatGPT / Remote Desktop Commander 提供一条完整可粘贴命令并读取终态，不自行运行，也不得仅为等待任务完成持续轮询。该协作边界不省略任何脚本内部 gate、receipt、bounded retry 或 HUMAN gate；按正式发布顺序需要的最终 Git commit / push 同样由维护者执行。

正式脚本执行失败必须返回非零 exit status，不得关闭、替换或持续污染维护者的交互 shell；本文提供给维护者直接复制的命令不得在当前交互 shell 顶层执行 `set -e`、`set -u`、`set -o pipefail`、`set -euo pipefail` 等会影响后续交互行为的 shell options，也不得包含 `exit`、`logout`、`kill $$`。如需 fail-fast 或临时 shell options，必须放入独立 subshell（例如 `( set -euo pipefail; ... )`）或独立脚本进程，使失败只结束子进程。此规则不禁止脚本自身正常结束，也不禁止 shell wrapper 在自身进程中以正常 `exec` 调用正式子程序。正式脚本应作为独立程序执行，不要求维护者 `source` 一个可能调用 `exit` 的脚本。

## Current Site release contract

构建、Bundle、ZIP、日志和普通临时文件继续使用维护者配置的 SSD `TMPDIR`，Go 编译临时文件使用 `GOTMPDIR`。共享资源公网验证、站点部署、共享资源部署、首次生产和 CDN 通道的 SSH ControlMaster 使用各次调用独有的 `/tmp` 私有短目录。该目录只承载 SSH 控制文件，并为 OpenSSH 绑定临时 socket 时附加的随机后缀保留路径字节空间。退出时由调用方关闭已建立的 master 并清理目录。

SSH ControlMaster 建链及指定只读 SSH 检查最多尝试三次。每次 `ConnectTimeout=10`，重试间隔为 2 秒和 5 秒。指定只读检查可重试无错误输出的本地子进程超时。ControlMaster 超时须有明确的 OpenSSH 早期建连失败证据，且本次控制路径及其临时后缀均无残留，才可重试。认证、主机密钥、配置或其他不明确的失败按原合同停止。Cloudflare 反向端口冲突继续使用既有的端口候选规则。重试在建链或只读检查内部完成。部署、资产发布及 CDN purge 的远端 mutation 不重放，未知状态仍保留现场。

当前 build、publish、single/repeat/first/batch/all-live/selected deployment 共用 `internal/sitecontent.LocalCoverage`、completed payload 和同一 sealed release contract。只发布 activated complete local routes；Homepage、translation、Tour、Learn、Docs 按实际 completion 进入，未覆盖请求是真 404，正文导航可以指向 go.dev。历史 `home.html` 不进入任何 current release。canonical、sitemap、browser plan 和 search submission 来自同一 coverage；固定历史 page count 仅可作为历史记录。

维护发布验证原激活 coverage 与语言证据的完整性，旧 Surface receipt 中仅用于描述当时 runtime 的 Go 实现 SHA 继续保存在原 receipt。当前工程文件由本次 build 的 compiler inputs、release currentness 与 Preview/Production 验收验证。新内容或 replacement 进入 coverage 前仍须取得 current Surface 并完成 activation。历史 coverage 的精确验证边界见 [Site v2 activation 合同](SITE_V2_WORKFLOW.md#locale-plan--integrated-delta-aware-surface--activation)。

`build` 在现有 `_content` projection 中导出 `site/release-content.json`、rendered Site pages、structured bytes、Homepage toys 和 carried browser plan。`build.json`、exact-set `SHA256SUMS` 绑定输入；`release-contract check --current` 验 coverage、source/compiler inputs、public target 与共享 assets 的 exact inventory/bytes。消费已经验收的 build 时，publish 必须使用其完整 `SHA256SUMS` identity，直接复制 sealed payload：

```sh
go run -mod=readonly ./cmd/tour-i18n release-contract check --input <build-dir> --current --json
go run -mod=readonly ./cmd/tour-i18n publish --locale <locale> --output <release-dir> \
  --published-at <RFC3339-UTC> --input-build <build-dir> --build-identity <input_identity>
```

`release.json` schema 3 记录 Site/build content identity、完整 input build SHA 与 shared-assets dependency。bundle 的 `SHA256SUMS` 是 deployment input identity；远端 staging/startup 由同一 `bin/tour -verify-bundle` 检查 exact set、路径、checksum、compiled locale 和完整 contract。`/site-release.json`、current pointer、MainPID executable、origin/public HTTP 与 browser 都绑定这个 exact input。输入 stale、未知 mutation、CAS predecessor 不一致均停止，不 fallback 到旧 bundle。不同生命周期只增加基础设施 gate，不改变 content authority。工程回归不等于实际部署或正式 Preview/browser/HUMAN acceptance。

## 已验证服务器基线

除非已验证基线实际发生变化，新 locale 首次部署直接复用以下事实，不重新探测或重新设计整台服务器：

| 项目 | 已验证基线 |
| --- | --- |
| 主机与登录 | 阿里云源站 `121.40.248.29`；部署脚本使用 SSH alias `aliyun`，远端生产运维账号为 root |
| Web stack | OneinStack，唯一正式维护目录 `/root/oneinstack` |
| Nginx | aliyun 与 zgocloud 的 OneinStack executable 均为 `/usr/local/nginx/sbin/nginx`；vhost 位于 `/usr/local/nginx/conf/vhost/`，证书/私钥位于 `/usr/local/nginx/conf/ssl/`；配置检查与重载使用 `/usr/local/nginx/sbin/nginx -t && service nginx reload` |
| Python | aliyun 的 system/default `/usr/bin/python3` 为 Python 3.6.8；Alibaba Cloud Linux 3 的 dnf/yum 使用 `/usr/libexec/platform-python`（Python 3.6）。当前不升级或替换 system/platform Python，所有 aliyun production remote helper 必须兼容此实际基线。未来可单独评估升级日常 `/usr/bin/python3`，但不得直接替换 `platform-python`。zgocloud 当前为 Python 3.10.12。 |
| TLS | Let's Encrypt，由 OneinStack 内部 acme.sh 与 Cloudflare DNS API（`cf` / `dns_cf`）管理，当前使用 `ec-256` |
| 应用数据 | 每个 locale 使用独立 `/data/go-tour[-<locale>]/`，包含 `releases/`、原子 `current` symlink 和 `.deploy.lock` |
| 进程管理 | systemd；service user 为 `go-tour`；每个 locale 使用独立 service 与 `127.0.0.1:<port>` |
| 入口链路 | CDN/DNS → HTTPS Nginx vhost → locale loopback service；非中文社区语言使用 Cloudflare Free |
| 执行链路 | 浏览器 Run / Format → `https://play.go-dev.shuijingwanwq.com:8443` → `play.golang.org`；生产源站不开放本地 `/socket` |
| 非中文静态资源 | `https://assets-go-dev.shuijingwanwq.com/` 的固定 allowlist；bundle 仍保留完整本地副本 |

基线复用不等于省略目标校验：首次部署仍须确认新 hostname、端口、路径和 service 没有冲突。只有只读检查显示基线已变化或新 locale 有明确不同需求时，才单独调查并更新本手册；不要把例行部署变成全服务器环境探测。

## 当前 production profile

`production/identity.json` 是当前 production locale、hostname、CDN、service、port、路径与 lifecycle 的唯一 machine-readable authority；本手册不维护第二份完整列表。维护者可使用以下只读命令查看全部或仅 live profile（依次输出 locale、state、public URL、CDN、service）：

```sh
python3 scripts/production-identity.py list
python3 scripts/production-identity.py list --state live
```

本手册保留架构差异：zh-CN 经 EdgeOne，community profile 使用 Cloudflare Free；每个 profile 都经 Nginx 转发到独立 loopback service。

`zh-CN` 请求链路为 Cloudflare 权威 DNS → 腾讯云 EdgeOne → 源站 `121.40.248.29:443` → Nginx → `127.0.0.1:3999`。EdgeOne 到源站使用 HTTPS，回源 Host 为 `go-dev.shuijingwanwq.com`。

### Production CDN 缓存策略

当前 production hostname 统一采用约 1 个月的 CDN Edge Cache TTL，不主动把 Browser Cache TTL 强制设为 1 个月。Cloudflare 正式共享 Cache Rule 为 `ends_with(http.host, "-go-dev.shuijingwanwq.com")`，将匹配 hostname 标记为 Eligible for cache，Edge Cache TTL 为 1 month；`assets-go-dev`、现有非中文语言站及未来非中文 `xx-go-dev` locale 自动复用，不逐 hostname 修改 Cache Rule：

- `go-dev.shuijingwanwq.com`：EdgeOne 节点缓存 TTL 为 30 天，匹配整个 hostname，强制缓存关闭；已用首页 `/` 与课程页 `/tour/welcome/1` 验证公网 `MISS → HIT`。
- 非中文 `*-go-dev.shuijingwanwq.com`：复用上述共享 Cloudflare Cache Rule；首页 `/` 与课程页 `/tour/welcome/1` 均按正式 machine gate 验收。
- `assets-go-dev.shuijingwanwq.com`：复用上述共享 Cloudflare Cache Rule；shared-assets 按正式 receipt 的实际 changed paths 自动做精确 URL purge。

截至 2026-09-13，Cloudflare community locale 已启用 Smart Tiered Cache，Zone 的 Tiered Cache Topology 为 `Active`；这是当前已验证的 Production baseline。其目的在于减少不同 edge 的 cold MISS 各自直接建立到中国内地阿里云源站的回源连接，改善 Cloudflare → 阿里云内地源站路径的稳定性。当前使用 Smart Tiered Cache，不配置 Alibaba Cloud 的 cloud region hint，也不使用 Enterprise-only custom topology；这不改变既有共享 Cache Rule、language hostname purge、shared-assets changed-URL 精确 purge 或 verifier gate。

Smart Tiered Cache 不是 cache warm-up 保证，也不能替代正式 machine/browser acceptance。language hostname purge 后仍须通过当前正式 verifier gate；等待一段时间本身不证明缓存已经 `HIT`。2026-09-13 启用后，针对此前失败的 Angular partial fresh MISS 只读复测为 10/10 HTTP 200、单次约 0.3–0.4 秒，后续正式 production maintenance 的全部 locale 最终通过 machine/browser acceptance；这些是当次 Production evidence，不构成永久的延迟、命中率或可用性保证。

language production 使用固定 URL，因此 release 更新后不能等待约 1 个月自然过期。zh-CN profile 激活后应对 EdgeOne 执行其 hostname 缓存刷新；Cloudflare community profile 激活后应按其 formal production hostname 执行 Cloudflare Custom Purge。不得为刷新单一 language hostname 使用会影响同 zone 其他 hostname 的 Purge Everything。shared-assets 继续使用 automatic changed-URL 精确 purge 流程，不改为整 hostname purge。

hostname purge 后观察到 `MISS → HIT` 是理想结果，但真实 CDN 可能在连续多次请求中仍返回 `MISS`，因此 language production 的 machine gate 不以固定次数内出现 `HIT` 或任何固定 cache status 时序作为通过条件。真实公网 `CF-Cache-Status` 是唯一正式 cache eligibility machine gate：`MISS`、`HIT`、`EXPIRED`、`REVALIDATED`、`UPDATING`、`STALE` 通过；`DYNAMIC`、`BYPASS`、header 缺失及未知值 fail closed。

公网域名迁移不改变 `go-tour.service`、`/data/go-tour/`、仓库名或 Go module path。

## 生产统计配置

Go Tour 统一通过 `TOUR_ANALYTICS` 注入生产统计代码。生产启动路径最终将该环境变量作为 `analyticsHTML` 传给模板的 `{{.AnalyticsHTML}}`；首页 `/` 与 `/tour/...` 页面共用同一个入口。生产环境可在同一个变量中同时放置 Google Analytics 4 和百度统计两套完整 HTML / JavaScript 代码：

```text
TOUR_ANALYTICS='<Google Analytics HTML><Baidu Analytics HTML>'
```

本地开发默认不设置该变量，因此不会加载生产统计代码。实际统计代码以及具体统计 ID 不写入 Git 仓库；公开前端标识也不在本手册中固定记录。

Google AdSense 使用独立的 `TOUR_AD_HTML`。该变量包含 production AdSense HTML / loader。Tour 按共享广告策略注入，`GoLocal` 与 `AdsUnsupported` 的 Tour 不注入。Site 按路由和 locale 共同判断，`GoLocal` 的合格 Learn 和 Docs 页面仍可注入，`AdsUnsupported` 全站不注入。实际 AdSense HTML、publisher ID 和完整变量值不写入 Git 仓库。

**版本与上线边界**　[既有发布记录](DEFERRED_ISSUES.md#di-20261224-002已有站点统计同意配置的一次性标准化迁移)确认 zh-CN、en-GB 已加载 V5。V5 在未知时启动百度，重开设置会恢复默认。下述 V6 是工程候选，仓库更新不改变已加载输入。上线前须完成独立工程复审、逐站适用性决策、披露与独立语言审核、当前发布资格及单站变更授权。不得凭语言或域名推断访客地区。Google、百度与广告各有独立前提，工程测试不裁定法律适用性。

1. 复用 2026-12-20 维护者已保存的广告与分析 Consent Mode 及自有用途 1、8。AdSense「隐私权和消息 → 欧洲法规」还须逐站核实目标 hostname 的已发布消息、地区、隐私 URL、撤回入口和百度用途覆盖。该设置影响账户内所有配置了欧洲法规消息的站点和应用，调整前先核对其他站点。仅替换模板不改变后台开关。见 [AdSense 设置](https://support.google.com/adsense/answer/16053245)。
2. 在 `TOUR_ANALYTICS` 使用 [scripts/analytics-consent.html](../scripts/analytics-consent.html)，以该站已核实的 GA4 与百度标识替换占位符。在 `<!-- tour-standalone-cmp -->` 和 `<!-- /tour-standalone-cmp -->` 之间替换整段占位注释，保留[官方独立 Funding Choices 标记](https://support.google.com/adsense/answer/14325056?hl=zh-Hans)。实际注入 `TOUR_AD_HTML` 的页面沿用原生 CMP，其他普通页注入独立标记。重复、不配对或空标记会拒绝。Site、Tour runtime 和预渲染页共用此选择。广告资格、广告位和 SPA 生命周期继续由既有产品逻辑负责。
3. 每页先调用 Google tag 的 `consent default`，再配置 GA4。模板以欧洲经济区、英国、瑞士的 ISO 国家代码为 Google `region` 参数，对四项同意类型设 denied；核实与实际消息覆盖一致后使用。Google 自行匹配区域，其他访问沿用官方正常行为。若消息覆盖不同或另有适用规则，先确认对应默认值再发布。CMP 负责更新选择，GA4 不等待 TCF、百度或项目轮询。拒绝存储时仍可能发送无 Cookie 测量。保留 `allow_google_signals: false` 和 `allow_ad_personalization_signals: false`。见 [默认值与顺序](https://developers.google.com/tag-platform/security/guides/consent)、[欧洲法规消息](https://support.google.com/adsense/answer/10961068?hl=en)、[Google CMP API](https://developers.google.com/funding-choices/fc-api-docs) 和 [Advanced 模式](https://developers.google.com/tag-platform/security/concepts/consent-mode)。
4. V6 默认关闭百度。仅在维护者已核实[百度隐私政策](https://tongji.baidu.com/web/help/article?id=330&type=0)、目标站消息明确包含百度处理、[自有用途](https://support.google.com/adsense/answer/10960671) 1 和 8 确实覆盖该处理、历史选择有效或已完成必要重新提示后，才可另批下文的 publisher 版本。版本开关只说明适用范围。未证实范围时即使两个用途为 true 也不得开启。消息未配置、不适用、失败、选择未知和 Google 同意均不授予百度权限。非适用地区缺乏本站独立授权信号，百度覆盖会减少。若需扩大覆盖，先由维护者另行确认可用的有效授权渠道和披露。
   - [CONSENT_API_READY](https://developers.google.com/funding-choices/fc-api-docs) 表示对应 API 可调用。最终选择来自 [TCF 事件](https://github.com/InteractiveAdvertisingBureau/GDPR-Transparency-and-Consent-Framework/blob/master/TCFv2/IAB%20Tech%20Lab%20-%20CMP%20API%20v2.md)。只注册一次。若此时函数仍不存在，在 0、100、500、2000 ms 及 pageshow 或再次收到 ready 时有限补查。注册抛错可能已部分成功，禁止盲目重订。必须回调成功、CMP loaded、消息适用，且唯一完整 PublisherTC 与发布商用途 1（设备存储或访问）及 8（内容效果衡量）布尔值一致。两项均同意才可能启动，任一拒绝即停。只拒绝广告不否定有效统计选择。
   - PublisherTC 的 6 位自定义用途数 N 决定有效载荷长度 `57 + 2N` 位。只接受补齐整字节后编码为无等号的 base64url，或按 IAB 编码补齐至 24 位的整数倍。两种形式均要求有效载荷之后全为零且长度精确，不接受任意追加零。N 为 0 时对应 11 或 12 字符，为 63 时对应 31 或 32 字符。[IAB TC String Format 公开示例](https://github.com/InteractiveAdvertisingBureau/GDPR-Transparency-and-Consent-Framework/blob/master/TCFv2/IAB%20Tech%20Lab%20-%20Consent%20string%20and%20vendor%20list%20formats%20v2.md)用于离线对照，实际 CMP 消息与回调仍按目标站点核实。
   - 同源 localStorage 的 `tour.baiduAnalyticsRefused` 中，`1` 保留拒绝，`pending` 表示清除后待选择，`0` 仅解除本地否决。旧版的 `0`、删键、清空、读写失败均不授权。有效回访 `tcloaded` 还要求可读且无冲突标记，不能覆盖更新的决定。可信按钮调用 `showRevocationMessage()` 前先停采并保留拒绝或标记待选，调用失败也不恢复。跨页重查，跨标签 storage 与 BroadcastChannel 只能停采。bfcache 恢复重查标记，不重配 GA4。清除或拒绝后，需新的有效 `useractioncomplete`。没有再次展示选择界面时，不用上一份相同授权串撤销后来的否决。新选择写 `0` 失败时可删除过时否决，下页仍须独立验证 CMP。无法删除或确认新旧关系时宁可少计。浏览器限制存储和标签通信时不能保证及时传播。
   - 已请求的脚本可能仍在途，无法撤回已经发出的数据。用[百度网站采集开关](https://tongji.baidu.com/web/help/article?id=363&type=0)停采，沿用历史实测数组第二项布尔值。恢复前在停采状态下结束暂停时段，不补发 PV。真实当前脚本和 SPA 插件须单独验证，原有 Cookie 可能保留。
5. 在 GA4 Web 数据流确认增强型衡量的[网页浏览及浏览器历史事件](https://support.google.com/analytics/answer/9216061)，在百度站点核实 SPA 跟踪插件。保留官方自动首屏及翻页，勿叠加手工 PV。逐站核对实际脚本和后台。两家各自在加载期间确实离线、脚本元素收到原生资源错误且网络恢复后最多原址重试一次，百度先复核采集状态。普通在线错误、部分执行、脚本内部异常及事件结果未知不补偿，不绕过拦截，不重复 config。测量关联的 DoubleClick 辅助请求与广告 loader、广告位、广告请求单独验收。

隐私披露使用现有 `/translation/#privacy`（`site-v2-shell` 的 `data/site-shell/translation.html` 当前 source head）增加独立章节。共享 chrome 读取实际 covered 项目页中 `section#privacy` 的已审核本地 `h2` 作为 footer 链接标签，Site 与 Tour 共用同一入口；未覆盖项目页或尚无隐私章节时不输出该链接。按 [Google 隐私政策 URL 规范](https://support.google.com/adsense/answer/10961370?hl=en)，存在上述正式隐私章节的整个 `/translation/`（包括 `#privacy` fragment、query 及 canonical alias 导航）在实际 release handler 中排除全部 `TOUR_ANALYTICS` 和 `TOUR_AD_HTML`，因此不注入 AdSense、Funding Choices、GA4、百度统计或这些入口中的其他采集脚本；原冻结 GTM 仍由 Site delivery adapter 移除；所有 Site 页都在静态资源投影及 sealed response 移除上游 HaTS（`/js/hats.js`）及对应预加载引用，避免抽样 Cookie 与动态反馈服务。冻结输入和共享资产清单保留，已有 Cookie 不做清除。完整第三方注入排除仍限实际 covered disclosure。正式 source/target 提供 `button[data-project-privacy-revoke]` 文字；生产 delivery 将原按钮移到已覆盖的无广告 Homepage `/#privacy-settings`（该页继续独立 CMP 接线），隐私章节原位置用相同已审核标签链接至该 footer。仅在适用消息且存在可用 `googlefc.showRevocationMessage()` 时显示 Homepage 按钮，重开设置后百度保持停采。Google 由 CMP 更新，重新显示消息期间可能仍保留上次 Google 状态，须核实真实事件和后续存储行为。普通页及四门全站无广告语言策略不变。Preview 不加载第三方 runtime head，原 source button 维持隐藏。V6 与已消费的隐私正文第 65、68 槽冲突，须先修订默认、选择前、历史拒绝、重开和恢复行为。若保持百度关闭，另核第 64、71 槽的实际使用与保留说明。正式正文、标题及按钮标签由维护者确认 source 和对应语言角色完成，不直接修改已消费的 source 或已接受 target。当前已消费的 source head 采用 [structured source replacement 合同](SOURCE_CONTENT_ADOPTION.md#已消费-structured-source-的-replacement-successor)，完整保留可精确 carry 的旧槽位，随后走 current corpus、Unified Review、affected structured Generation/Review、Closure 与 Surface。维护者已确认个人运营者为永夜（Yongye），隐私联系邮箱为 `admin@shuijingwanwq.com`，GitHub Issues 用于公开技术反馈。正式披露应明确服务商、用途与数据类别、授权和 Cookie 控制、保留及跨境处理、用户权利联系方式。维护者已核实 GA4 事件数据保留2个月、用户数据保留14个月、新活动重置用户标识符保留期限，Google Ads 关联保留且该关联的个性化广告已关闭；[Google 保留设置说明](https://support.google.com/analytics/answer/7667196)明确其 detailed data 与标准汇总报告的区别。百度统计账户未发现独立保留期设置，网站统计报告默认数据存储1年，个人信息保存及处理以[百度统计隐私政策](https://tongji.baidu.com/web/help/article?id=330&type=0)为准。现有仓库配置未确认实际访问日志保留及轮转规则，第三方广告供应商的具体启用范围尚待确认；广告页另按 [AdSense 必要披露](https://support.google.com/adsense/answer/1348695?hl=zh-Hans)。

当前课程页共享广告架构保持不变：课程 editor partial 提供手动 `course-ad` mount 容器，Angular route view 在 link / `$destroy` 时调用其 mount / unmount，模板加载课程广告 CSS/JS；该 helper 创建 responsive AdSense `ins` 并请求广告。当前课程广告正在运行 ABCD 自然流量实验：A/B/C/D 各 25%，同一浏览器 tab session 通过 `sessionStorage` 保持稳定，存储不可用时回退为当前 window 内存；A/B/C 分别限制容器最大宽度为 336/468/728px，D 保持不限制宽度的 Responsive 对照组。四组均保持 `data-ad-format="auto"` 和 `data-full-width-responsive="true"`，不使用固定尺寸广告。局部 layout protection 只移除 AdSense/Funding Choices 曾写入编辑器祖先的两种高度覆盖，以保持课程高度和 footer 布局。课程页广告资源与 Auto Ads 一起构成最终广告形态，并非“只注入 Auto Ads、不插入手工广告位”。本手册不重新设计这套共享广告架构。

正式服务通过 systemd `EnvironmentFile` 读取统计和广告配置：

```text
/etc/go-tour/go-tour.env
```

该文件权限应为 `600`，所有者为 `root:root`。以下是 `go-tour.service` 的既有历史 drop-in 配置示例，不是所有 locale 的统一强制架构：

```text
/etc/systemd/system/go-tour.service.d/analytics.conf
```

内容为：

```ini
[Service]
EnvironmentFile=/etc/go-tour/go-tour.env
```

目标 production service 必须引用正确的 `EnvironmentFile`；该引用可以直接写在 unit 本体中，也可以由既有 drop-in 引入，新 locale 不要求为了形式统一额外创建 drop-in。`Advertising=standard` 且 Tour 广告启用的 locale 必须在该文件中提供有效、非空 `TOUR_AD_HTML`；`GoLocal` / `AdsUnsupported` 不要求非空广告变量，并且 runtime 必须忽略可能残留的值。新增或修改已批准的 unit/drop-in、EnvironmentFile 或 `TOUR_AD_HTML` 后，必须生成新的 immutable publish bundle并执行普通 maintenance；既有 deploy helper 在 exact current/predecessor/assets gates后负责 daemon-reload、current switch和目标service restart，再执行 hostname purge与machine/browser。可复用 unchanged reviewed build，不重复语言审核。不得把裸 `systemctl daemon-reload`/restart作为独立 Site release入口，也不得重用旧完整PASS来跳过环境更新；新publish timestamp/input identity区分这次runtime更新。不要在 shell 历史、发布包或其他仓库文件中复制完整统计或广告 HTML。

修改 `TOUR_ANALYTICS`、`TOUR_AD_HTML` 或其他影响 HTML shell 的内容后，必须在相关 service restart 后按“Production CDN 缓存策略”刷新对应 language hostname；不要仅根据源站验证或 `deploy-production.sh` 的 public HTTP 200 就判断新 release 已在全部 CDN 边缘节点生效。公开的 `/socket` 既有安全原则保持不变：production 不注册或开放本地 Socket transport，普通请求和 WebSocket Upgrade 均应保持 404。

### 站点级统计引用

维护者在单站连续维护窗口按[正式命令合同](DETERMINISTIC_STAGE_COMMANDS.md#生产统计引用命令合同)执行。此处只处理已有批准覆盖文件的引用。基础文件仍由 `production/identity.json` 的 `environment_file` 指定。现有 `/etc/go-tour/analytics-site-v2.env` 仅覆盖 TOUR_ANALYTICS，基础文件继续提供广告。维护者先确认目标域的后台消息、地区与用途、统计账户、原生及独立 CMP、旧拒绝处置、广告资格、披露和撤回路径。仅凭两个站点的标识相同无法证明后台授权或实际收数。

| 场景 | 维护步骤 |
| --- | --- |
| 首次上线 | 继续走 first-production。先批准首发基础输入，预检只读解析环境文件，不执行其中的 HTML。unit 首次直接引入基础文件。不得用 live 安装命令 bootstrap。若基础输入不适合首次公开展示，先停下解决首发配置，不能上线后再补授权。完成首次验收且身份正式转 live 后的独立变更走下列维护路径 |
| 既有站点升级 | 当前 Build、Preview 及 HUMAN 成立，且批准了目标域和共享输入后，带 Build 检查。schema 2 前驱只参与身份核验。READY 表示具备技术前提，需另获该次 binding 的写入批准 |
| PENDING | 引用存在，管理器仍持有原环境文件顺序（仅基础或基础加旧覆盖），原 PID 和启动身份未变。核对原安装成功结果与本次检查一致，冻结其他操作。下一步只允许获批的新 Publish 与本站 maintenance，或单独获批的未加载撤销。未知写入不能仅凭现为 PENDING 就向下执行 |
| ACTIVE | 管理器次序为基础、覆盖，进程和覆盖值完全相同，广告与基础文件保持一致。无须重装。普通增量发布仍走既有入口和全部验收。CARRIED、ALREADY_CURRENT 不会让待加载变更生效 |
| FAILED 或意外漂移 | 停止写入，保留输出、锁、暂存及正式前驱。即使引用字节相同，缺少本次归属、已重载但进程未变、运行值不符、进程或前驱已经更换，都禁止简单撤销 |

在仓库根目录、当前已验收的干净代码上执行。先单独用已知现用 basename 检查 ACTIVE。下例 `overlay` 始终是本次目标 basename。新接入时 `source_args=()`，从已有 ACTIVE 切换时 `source_args=(--from-overlay "$old_overlay")`，该参数数组使用 Bash，只在批准切换的 check 与 install 使用。后续 PENDING 检查、withdraw、verify 只指定目标。每行都是独立停点。变量由本次正式输入和人工审批确定。不要把查询结果直接管道送给写操作，也不要在 shell 中保存环境文件内容。

```sh
python3 -B scripts/production_analytics.py check --locale "$locale" --overlay "$overlay" "${source_args[@]}"
python3 -B scripts/production_analytics.py check --locale "$locale" --overlay "$overlay" "${source_args[@]}" --build "$build" --build-identity "$build_sha"
```

核实 hostname、service、prior、unit、base、overlay、template 和消费者范围。切换时还需核对 previous、previous_overlay、previous_template、reference 与原站 verify 的身份。runtime=other 表示经身份比对的其他运行版本，不能把磁盘值当作已生效。仅在明确批准该旧版本向新版本切换、输入精确一致且 READY 时执行安装。保留唯一成功输出中的 token，它只用于本次撤销。

```sh
python3 -B scripts/production_analytics.py install --locale "$locale" --overlay "$overlay" "${source_args[@]}" --build "$build" --build-identity "$build_sha" --expect "$approved_binding" --apply
```

首次接入仅新增 `/etc/systemd/system/<service>.d/site-v2-analytics.conf`（root:root 0644，单 LF 结束），必要时创建 0755 目录。引用内容由固定 Service 节和唯一必需 EnvironmentFile 指令组成。原 unit 或单个更早的基础 drop-in 保留，拒绝空重置、可选、重复、反序和额外来源。基础与覆盖均要求 root:root 0600 单链接普通文件。环境读取只接受已核实键、独立带引号的赋值或空值、空行和注释，拒绝执行、歧义和额外键。已有 ACTIVE 只允许下文的精确交换。只在源站比对标识集合、模板替换结果、成对独立 CMP、适用广告及其 publisher 和进程实际值，不转存真实片段。无广告资格不要求非空广告，已有变量仍逐字节保留。各页是否注入继续由共享广告及披露策略决定。

**生效与验证**。安装成功后清空 `source_args=()`，再次用目标 overlay 和原 Build 只读检查，确认 PENDING 和同一 Build。等待发布时钟严格晚于引用变更，再按[现有发布合同](#current-site-release-contract)用该 Build 新建 immutable Publish。以前的 Release 保留作证据。核对新封包身份与共享资源，再通过 [maintenance](#maintenance-production-orchestration-与-machine-acceptance) 发布。不得用原 Release、裸重载、单独重启或批次中的其他站点代替。切换前检查新封包时间、input_build_sha256、原现场和重载影响。健康检查后比较引用、加载顺序及真实进程。继续完成本站 hostname purge、Machine、Browser。发布后还须单独确认 ACTIVE、期望的 prior 和运行进程，再做[真实页面与 HUMAN 验收](#最小生产验收)。

```sh
python3 -B scripts/production_analytics.py verify --locale "$locale" --overlay "$overlay"
```

**撤销是独立分支**。仅在本次安装已确认成功、尚未加载且另获批准时执行。原身份由新引用上的 `user.go-tour.analytics` 扩展属性绑定，包含新增范围、Build 和原现场摘要。只有原文件及目录 inode、进程与管理器代次、前驱、文件元数据和 token 全部一致，才把本次新增文件或整个新建且仅含该引用的目录原子移到 systemd 目录下的隐藏归档。切换撤销还要核对原引用归档和旧覆盖，原子交换回原 inode。成功后另按旧路径确认原 ACTIVE。保留既有目录、基础引用、共享配置及归档。新增时确认目标已不存在，切换时确认原引用已恢复，随后停止。不得自行清锁或重建 token。

```sh
python3 -B scripts/production_analytics.py withdraw --locale "$locale" --overlay "$overlay" --token "$withdrawal_token" --apply
```

**全局重载窗口**。安装、撤销、first-production 写 unit 与 deploy 切换共用现有 systemd 目录上的非阻塞 flock。只读检查不取得锁。系统须提供 Linux /proc、flock、renameat2(RENAME_NOREPLACE)、用户扩展属性和目录 fsync。按 identity 合并读取登记 live 服务的管理器属性，独立比较磁盘 drop-in，即使相同路径且 NeedDaemonReload=no，也检查其他登记服务的统计引用与管理器所载配置路径，拒绝其他待重载服务和不明来源。

- 既有 live 目标未配置覆盖时，deploy 在切换 current 前和健康检查后均核对 `BASE_ONLY`。要求 `NeedDaemonReload=no`，管理器的 `FragmentPath` 指向 `/etc/systemd/system/<service>`，磁盘 drop-in 路径及次序与管理器完全一致。主 unit 直接引用或唯一基础 drop-in 引用的必需 EnvironmentFile 必须与管理器加载的唯一基础文件一致。unit 和 drop-in 沿用 root:root 0644 单链接普通文件检查。没有覆盖时不限制基础 drop-in 相对于未来引用的文件名排序。即使管理器仍只报告基础文件，也拒绝未加载的新增文件、缺失的已加载文件和原路径内追加的环境来源。
- 已有 ACTIVE 不允许待重载。仅本站已批准且原身份完整的 PENDING 可在切换前带有 `NeedDaemonReload=yes`，仍须通过新 Publish 与 Build 检查。first-production 目标尚未列入 live，继续按首发 unit 基线和无冲突 drop-in 预检，在建 unit 前和全局重载前检查其他 live 服务，enable 使用 `--no-reload`。
- 切换前检查失败时保留 current 与前驱，不重载或重启。清理本次暂存、核对并释放本次共享资源租约，再释放部署锁。只有清理成功才返回 `RESULT=FAILED_BEFORE_CURRENT_SWITCH`。清理不完整或结果不明时保留现场诊断。

维护窗口还须人工冻结主机上无关服务的配置、系统更新、自动重载、重启和其他发布。该锁仅约束仓库内合作入口，不能阻止主机重启、外部 root 修改或后台自动拉起。未配置覆盖的旧服务下次启动仍会读到磁盘基础版本，必须在重启前评估该变化。勿以旧进程推断下一次启动的行为。

应用回滚只按既有 sealed predecessor 与同资源条件恢复整树，无法恢复 /etc。PENDING 后经历重载或回滚，即使旧程序健康，也须按未知配置状态检查。schema 2 无自动整树回滚资格。若已加载或已生效，另行评估本站配置恢复，保留共享文件，按新 Publish 和 maintenance 再验收。断线、锁残留或任何未知写入时只做诊断，不重发。对已确认无变更且已解决原因的失败重新执行 check。

#### 共享版本与旧统计退役

- 版本由模板与整份覆盖文件摘要、明确路径及实际引用共同识别。按 identity 登记范围核对每站 check 的 base、overlay、reference、runtime 和 consumers。consumers 表示管理器已加载该路径的服务，另计磁盘已声明但未加载的引用。待加载窗口先收口，不能当成无人使用。若存在登记外服务、非标准路径或未确认的 systemd 来源，先盘点，停止变更。
- 固定现用模板、原文件和消费者清单。旧默认 `analytics-site-v2.env` 及非 V6 命名只按[冻结的 V5](../scripts/analytics-consent-v5.html)逐字节验证，不能新装。V6 使用独立批准、不可变的新文件 `analytics-site-v2-v6.env`，可用 `-v6-<版本>` 区分不同输入。禁止改写共享文件、修改原 env 或切换共享软链。生产输入的准备仍属维护者，工具不创建 env。
- 默认使用原样 V6 模板。保留名称 `analytics-site-v2-v6-publisher.env` 或 `-v6-publisher-<版本>` 仅供已另批的适用范围，唯一额外替换是 `const publisherCoversBaidu = false;` 中的 false 改为 true。按模板精确还原两项站点标识和原独立 CMP（含边界与尾部字节），保留基础广告、publisher 和实际广告输入。先核对新旧整件 SHA、模板 SHA、目标域与用途批准，再核对 check 的 binding。任一不匹配均停止，不从名称推断实际内容。
- 既有 ACTIVE 先核实原进程、管理器、磁盘一致，检查同一引用上的旧版和目标版。仅 `--from-overlay` 与实际前驱完全一致才允许准备切换。锁内 CAS 后用 `RENAME_EXCHANGE` 原子交换单站引用，原 inode 移至 systemd 目录下的隐藏归档。其他服务不得有待重载。PENDING 必须绑定旧运行值、旧归档、目标、原代次和新 Build。未确认切换成功、已重载、进程漂移或失败均保留现场。已生效须另批新的安全版本，重新检查、Publish、maintenance 与验收，不能通过撤销或应用回滚恢复配置。先单站闭环再扩大。旧页面、旧标签和缓存可能仍执行 V5，需核实清缓存与跨版本过渡。
- 退役前分别核对各进程仍持有的版本、管理器已加载的文件顺序、磁盘声明、重载后下次启动的最终输入、广告依赖及回滚依赖。没有进程恰好等于某个磁盘版本，不代表它没有启动消费者。全部目标迁移并通过实际生效、缓存、浏览器、HUMAN 和恢复条件核对后，才可评估无消费者的旧统计内容。仍提供 TOUR_AD_HTML 的基础文件必须保留。拆除其中旧键还需独立批准、兼容新的读取合同、确认受影响服务和备份、分站新发布及复验。此入口不删旧键、覆盖文件或历史证据。

### 广告职责、首次接入与最终验收边界

publication 与 advertising 是独立 policy 维度，共享唯一 authority `internal/tourpolicy`。`Publication` 中 `GoLocal` 仍且仅为 `zh-CN`、`fr-FR`、`de-DE`、`ko-KR`，继续控制既有 owner-content/navigation agreement；不得为了禁用广告把其他 locale 改成 GoLocal。`Advertising` 的维护者冻结优先级为 **AdsUnsupported > GoLocal > Standard**：

- `AdsUnsupported`：`sw-TZ`、`kk-KZ`、`fa-IR`、`am-ET`。四门 publication 仍为 `Standard`，但整个站点所有 current/future surfaces 均不得显示广告；
- `GoLocal`：homepage、`/translation/`、Tour 无广告；Learn/Docs 可按正式 Site policy 显示广告；
- `Standard`：homepage、`/translation/` 无广告；Tour 与正式 Learn/Docs 可显示广告。

该 exact set 不从 locale tag、语言名称、Google/其他广告平台列表或联网查询动态推断；也不写入 `production/identity.json`。Auto Ads、课程页手动广告、Angular SPA mount/unmount 生命周期、局部 AdSense layout protection，以及覆盖这些行为的 browser tests，都是项目共享实现。新增 locale 不重新设计共享架构，也不把广告纳入 TranslationUnit 或 Locale-level language quality review。

Tour 广告启用的 `Standard` locale 必须在**首次 production release 激活前**完成以下 production 广告接入准备：

- 确认目标 locale 的 production service 引用正确 `EnvironmentFile`，并包含有效、非空 `TOUR_AD_HTML`；该文件可由 unit 本体或既有 drop-in 引入，无需为新 locale 额外创建 drop-in；
- 完成 Auto Ads 所需的 production 配置；
- 准备并验收课程广告 CSS/JS 的 production asset 来源（所有 locale 使用 sealed shared-assets policy；zh-CN 的 Tour 广告仍由 GoLocal policy 禁用）；
- 非中文广告启用 locale 使用 shared-assets 时，在首次上线前确认共享的 `course-ad.css` 与 `course-ad.js` 已部署，且已完成缓存验收；这项广告专项检查不能替代完整 shared-assets current-state freshness gate。

`GoLocal` 与 `AdsUnsupported` locale 不接入 Tour 广告 runtime；first-production preflight 仍要求正式 `EnvironmentFile` 本身存在、权限正确，但不得因 `TOUR_AD_HTML` 缺失/为空而失败。即使环境文件残留非空 `TOUR_AD_HTML`，runtime 也必须证明不注入 loader/HTML，不加载课程广告 CSS/JS，不初始化 mount/slot，也不产生本项目广告 request opportunity。`AdsUnsupported` 还要求 Site v2 Learn/Docs/future surfaces 同样保持无广告。

首次 production 激活后，只在同一次最终 production acceptance 中按 shared advertising policy 完成轻量广告确认，并记录在现有 `data/locale-surface-reviews/<locale>/<review-id>.md` 的 `production verification result`：

- `Standard` 且 Tour 广告启用：实际 production HTML 已加载或生成预期的 AdSense loader / Auto Ads head 配置，课程页存在手动广告 mount，浏览器存在真实广告请求机会；广告可为 filled 或 unfilled，不以填充为通过条件；
- `GoLocal`：Tour 不存在 AdSense loader、已初始化的手动广告 mount/slot、`course-ad.js/css` request 或本项目广告 request opportunity；Learn/Docs 按正式 Site policy 单独判定；
- `AdsUnsupported`：整个站点所有已覆盖 surface 均不存在广告 loader、已初始化 mount/slot、广告 helper request 或本项目广告 request opportunity；
- 课程高度与 footer 没有明显布局异常；
- SPA 跳到下一页正常。

此处不要求每个 locale 为广告专项重跑 observer 累积、完整 browser regression、广告失败隔离，或 Run / Format / Reset 等共享广告架构测试；这些属于共享实现的变更验证。新 locale 原有的基础浏览器与 Playground 验收仍按首次部署清单执行，但不以它们替代或扩大上述五项广告确认。也不把“无广告完整验收 → 开广告 → 再完整验收”作为首次上线流程。

## 域名与 EdgeOne

- `go-dev.shuijingwanwq.com` 使用 Cloudflare CNAME → `go-dev.shuijingwanwq.com.eo.dnse2.com` → EdgeOne。
- 旧域名 `go-tour.shuijingwanwq.com` 仅作为兼容入口保留；仍保留 Cloudflare CNAME、EdgeOne 域名和 HTTPS 证书，正常请求由 EdgeOne 直接永久 301 到新域名同路径并保留查询参数。
- 旧域名不再拥有独立的源站 Nginx 虚拟主机；若发生回源，回源 Host 使用 `go-dev.shuijingwanwq.com`。

## Nginx

正式配置与证书：

```text
/usr/local/nginx/conf/vhost/go-dev.shuijingwanwq.com.conf
/usr/local/nginx/conf/ssl/go-dev.shuijingwanwq.com.crt
/usr/local/nginx/conf/ssl/go-dev.shuijingwanwq.com.key
```

反向代理目标为 `http://127.0.0.1:3999`。旧 go-tour 虚拟主机、旧 SSL 文件和 Nginx 备份配置已从源站清理。

检查并重载配置：

```sh
# current Site release 不以裸 nginx reload 作为独立入口。
# 配置检查/reload由绑定sealed input的first-production或IndexNow helper执行。
```

历史裸 Nginx reload 命令退役为独立 release path；表中的 test/reload executable值仍供正式helper读取。需要调整已有locale vhost时先停止供维护者制定明确的配置migration/recovery，不用裸reload冒充完整Site release。当前环境中 `service nginx configtest` 不可用；`service nginx reload` 会正常转发到 `systemctl reload nginx.service`。

使用 OneinStack 新建 Tour 反向代理虚拟主机后，应检查自动生成的额外 `location`。不能让 Nginx 本地静态文件规则截获 `/tour/static/` 请求，否则会造成 404。修改后必须验证真实静态资源返回 200。不要根据本手册伪造或恢复具体 `location` 内容。

## OneinStack 与 HTTPS 证书

当前唯一正式维护目录为 `/root/oneinstack`。凡 OneinStack 已提供脚本或内置流程的操作，优先使用 OneinStack；只有脚本无法满足需求时，才直接调用底层工具或手工处理。

新增反向代理 HTTPS 虚拟主机时，已验证的入口为：

```sh
cd /root/oneinstack
./vhost.sh --proxy --dnsapi
```

本次 go-dev 使用 Let's Encrypt、HTTP → HTTPS、`ec-256` 和 Cloudflare DNS provider（`cf` / `dns_cf`），反向代理为 `http://127.0.0.1:3999`。OneinStack 内部使用 acme.sh；正常情况下优先通过 `vhost.sh` 流程创建或管理证书。

acme.sh 记录必须与当前实际 HTTPS origin 一致，不再采用“本项目只应保留 go-dev 一条记录”的旧说明。当前项目至少包含 `go-dev.shuijingwanwq.com`、`ja-go-dev.shuijingwanwq.com` 和 `assets-go-dev.shuijingwanwq.com` 的有效证书用途；新增 locale 还应增加自己的 hostname 记录。旧 `go-tour.shuijingwanwq.com` 已不拥有源站 vhost，其旧管理记录和残留目录已清理。不要仅凭本文枚举删除证书；删除前必须核对当前 vhost 引用与 acme.sh 实际记录。

Cloudflare API Token 及其他密钥属于敏感凭据，不写入文档、不提交仓库，也不记录真实值。

## 正式 production identity 与 secret 边界

所有 language production 的非 secret 身份统一保存在 [`production/identity.json`](../production/identity.json)。`scripts/production-identity.py validate` 对 schema、路径边界、URL/port 对应关系以及 hostname、port、service、data root、vhost、证书等跨 locale 冲突做严格校验；`deploy-production.sh`、`verify-production.sh` 与首次生产编排器均消费这一个来源，不再各自维护 profile case。JSON 是 Go 可直接解码的稳定格式；shell 通过 `scripts/production-identity.sh` 的有序无 `eval` 接口读取。

新 locale 在这里取得正式、唯一 identity 前，所有生产命令都 fail closed。不得从 locale 字符串推导 hostname、port、service 或路径，也不得静默 fallback 到其他 locale。`production_state` 是首次生产的显式生命周期门：编排器只接受 `first-production`；已经上线的 locale 必须为 `live`，即使 `current` 或历史 receipt 缺失也不得再次 bootstrap。首次生产及 evidence 完成后必须把该字段改为 `live`；日常 deploy/verify 接受已建立的正式 identity，不借此字段猜测远端状态。该文件只保存 identity，不保存 credential、广告 HTML、analytics HTML 或私钥。

Cloudflare API Token 的正式来源为 aliyun 上的 `/etc/go-tour/cloudflare.env`，必须是 `root:root`、mode `0600` 的普通文件，并定义非空 `CF_Token`。管理员只需一次性 provision；不要在命令行参数、shell history、日志、receipt 或 Git 中写入 token。可先安全建立空文件，再用 root editor 填写：

```sh
ssh aliyun 'install -o root -g root -m 0600 /dev/null /etc/go-tour/cloudflare.env'
ssh -t aliyun 'editor /etc/go-tour/cloudflare.env'
```

编排器只检查文件 identity 和变量是否存在，不输出变量值。Cloudflare zone ID 不落库：每次用正式 zone name 查询，且结果必须唯一。

EdgeOne 的正式非 secret authority 同样只来自 `production/identity.json`：`shared.edgeone_zone_name` 与 `shared.edgeone_secret_file`。当前 secret 文件为 aliyun 上的 `/etc/go-tour/edgeone.env`，必须是 `root:root`、mode `0600` 的普通文件，并且恰好定义非空 `TENCENTCLOUD_SECRET_ID` 与 `TENCENTCLOUD_SECRET_KEY`。代码和日志不得读取回、打印或持久化这两个值；ZoneId 不写死，每次由 zone name 精确解析。真实 mutation 前可执行只读检查：

```sh
scripts/verify-edgeone-authority.sh zh-CN
```

该命令只检查 secret 文件安全性，并调用 `DescribeZones`、`DescribeAccelerationDomains` 证明 exact enabled zone 与 exact online hostname ownership；不会调用 `CreatePurgeTask`、刷新缓存或修改 DNS。成功输出 `EDGEONE AUTHORITY PREFLIGHT: PASS`。

EdgeOne client 使用 Python stdlib 实现腾讯云 API 3.0 `TC3-HMAC-SHA256`，固定 endpoint `https://teo.tencentcloudapi.com`、service `teo`、Version `2022-09-01`，不依赖 tccli 或腾讯云 SDK。`DescribeZones` 必须只返回一个 `ZoneName` exact、非空 `ZoneId`、`ActiveStatus=active`、`Paused=false` 且 `LockStatus=enable` 的 Zone。`Type=partial`（CNAME 接入）要求 `CnameStatus=finished`，并接受表示 NS 尚未切换的 `Status=pending`；`Type=full` 要求 `Status=active`，不以 `CnameStatus` 为 gate；其它 Type fail closed。随后以动态 ZoneId 调用 `DescribeAccelerationDomains`，必须只返回一个 exact hostname、exact ZoneId 且 `DomainStatus=online` 的域名。0 个、多个、mismatch 或未知状态均 fail closed。`CreatePurgeTask` 必须返回非空 JobId 和空 FailedList；按 exact JobId 调用 `DescribePurgeTasks` 时，创建后暂时返回 0 个 task 按既有次数和间隔 bounded polling，耗尽仍不可见则失败，多个 task 或不一致响应仍立即 fail closed。唯一 task 只接受 `processing → success`，`failed`、`timeout`、`canceled`、未知状态、identity mismatch 或 polling exhausted 均失败。mutation response 未知时，以 start timestamp 前后受限窗口、exact ZoneId、`purge_host` 与 exact target 查询；唯一任务继续 polling，多个匹配立即失败，始终无法归因则失败且不盲目重发。

## 新 Locale 首次生产部署

首次部署是建立新 locale 的 production 基础设施，不得直接套用日常 release 切换。开始前必须已完成 TranslationUnit promotion、完整 projection、Surface Review 的语言质量与 preview acceptance、production publish，以及 shared-assets current-state freshness gate。

正式入口只有 release 目录：

```sh
scripts/first-production.sh \
  /tmp/go-tour-release-YYYYMMDD-<locale>-<shortsha>
```

脚本从 `release.json.locale` 选择正式 identity，并要求其显式为 `production_state=first-production`；当前 lifecycle 必须以 `production/identity.json` 为准，`live` profile 不能用于 bootstrap。脚本不接受调用者重复传 hostname、port、service、data root、origin IP 或 zone。一个 run 为 aliyun 和 zgocloud 分别建立 invocation-scoped ControlMaster；这些 master 不设置定时 idle `ControlPersist` 截止时间，只由当前编排器在正常、失败和 INT/TERM/HUP 退出时显式关闭并清理 control socket。当前 mutable execution state 写在 `<release>.first-production-state.json`，完整成功另存 exclusive `<release>.first-production-result-<input_identity>.json`。历史 receipt 保持 immutable；新 state 绑定 input/content/shared-assets identity、prior state 和 mutation status。ATTEMPTED/UNKNOWN 不允许 replay。若已完成 deploy 后本地连接中断，重跑同一命令会识别未完成 receipt，重新验证 `current`、service/source health 和全部关键 identity，再从后续幂等阶段继续；已完成 receipt 拒绝重复 bootstrap。

正式顺序固定为：

```text
全量无 mutation preflight
→ aliyun data root / systemd / DNS-01 TLS / Nginx bootstrap
→ ZgoCloud Playground Origin 精确幂等更新与接口/boundary 验收
→ scripts/deploy-production.sh <release-dir>
→ zgocloud --resolve direct-origin acceptance
→ Cloudflare proxied A record
→ zgocloud minimal public readiness
→ scripts/verify-production.sh <release-dir>
→ Chrome automated browser acceptance
→ passed receipt + READY FOR FINALIZATION
→ 维护者显式执行 first-production finalize
```

### FIRST_DEPLOYMENT health failure recovery

首次部署在 `current` 首次指向新 release 后若 service 无法连续达到 active + HTTP 200，不存在旧 release 可以回滚。`deploy-production.sh` 会保留失败 release、`current` 和 `.deploy.lock` 作为 evidence，且不会继续 DNS stage。不得直接重跑 deploy 或手工删除 lock。若 service 仍不健康，修复代码后必须重新 `publish` 生成新的不可变 release；不得覆盖、删除或重用失败 release。若 health timeout 后同一 service 自行恢复，则也不得把当时失败直接解释为部署通过，必须由下述正式 recovery 入口验证 current、完整 release checksum、service MainPID 对应的精确 binary 与连续 active + HTTP 200，再机械记录 deploy PASS。

唯一正式恢复入口是（参数必须是保留现场对应的**旧**失败 release 本地目录）：

```sh
scripts/recover-first-production-health-failure.sh \
  /tmp/go-tour-release-YYYYMMDD-<locale>-<failed-shortsha>
```

该命令只消费 failed current execution state 与 exact sealed input，并要求 failure stage 是 deploy、前置三个阶段完整 PASS、无任何 post-deploy stage。它证明 whole bundle、current、MainPID、连续 health、shared manifest 和属于该 deployment 的 consumer lease；只有同一 release 已恢复健康才释放已证明的两把锁并记录 known deploy PASS，随后对同一 input resume。仍不健康、历史 Tour-only predecessor、checksum/dependency 不一致或 mutation unknown 均保留 current、锁和 evidence，停止供维护者制定明确 recovery；不删除 current，不恢复部分目录或 binary。

preflight 在任何 production mutation 前同时检查：正式 bundle 与 identity、**唯一** current Surface Review A gate 所指向的 Markdown evidence identity，以及完整唯一且未改写的 first-production finalization placeholder；多个 current A gate 不猜测“最新”而是 fail closed。TODO/unknown locale 间接由 publish/identity gate 拒绝、两台 SSH 和 root account、port/service/data-root/vhost/certificate 冲突、EnvironmentFile、shared advertising policy（仅 Tour 广告启用的 `Standard` locale 要求非空 `TOUR_AD_HTML`，不输出值）、Cloudflare secret 权限与变量、zone 唯一性、目标 DNS 无冲突、Playground 两个 location 的结构一致性，以及 shared-assets origin/public SHA-256 freshness。placeholder 语义由 `tour-i18n first-production evidence-preflight` 统一实现，编排器不自行解析 Markdown；finalize 还会验证其传入的 review-id 对应 gate 本身仍为 current。它重新 export/validate 当前仓库、对照 aliyun origin，并复用正式 shared-assets public verification core（zgocloud runner、HTTP 522/525 和 curl exit 28 的 bounded retry、完整 current inventory SHA-256 与 boundary 404），不信任历史 receipt。任一项失败时，不建立目录、unit、证书、vhost、DNS 或 Origin。

Cloudflare control-plane 专用网络通道也在 preflight 建立：调用机先以 invocation-scoped SSH `-D 127.0.0.1:<local-port>` 连接 zgocloud，再以 SSH `-R 127.0.0.1:<aliyun-port>:127.0.0.1:<local-port>` 连接 aliyun；两个 listener 都只绑定 loopback，且 `ExitOnForwardFailure=yes`/`GatewayPorts=no`。因此 aliyun 的 curl 经 `--socks5-hostname 127.0.0.1:<aliyun-port>` 从 zgocloud 出口完成 DNS 和 TCP，但 HTTPS/TLS 与 `Authorization: Bearer $CF_Token` 仍只在 aliyun 的 curl 进程和 Cloudflare 之间建立，调用机与 zgocloud 都看不到 token 明文。建链失败立即停止，绝不回退 aliyun 直连；正常、失败、INT、TERM、HUP 都关闭两个 ControlMaster 和转发 socket。该 endpoint、端口、token 和 tunnel 细节不写入 receipt 或日志。

基础设施阶段复用已验证的 production service hardening 与 OneinStack Nginx/TLS 结构；所有 server name、proxy port、service、current、证书和私钥路径均从目标 locale 的正式 identity 渲染，不从 fr-FR 或 locale 名称复制值。service 从精确 `current` 启动，TLS 使用 Let's Encrypt/acme.sh `dns_cf`、`ec-256`，Nginx 只有精确 loopback proxy，不生成会截获 `/tour/static/` 的静态 location。证书通过 DNS-01 签发，不要求先建立 production A record；aliyun 的非交互 SSH 调用使用 `/usr/local/nginx/sbin/nginx -t`，通过后才 reload。已存在未知或不兼容配置时停止，不覆盖。失败边界保留为可审计、可 resume 的首次创建物：已经精确写入的 data root、unit 或 ACME/TLS 现场不做不确定删除，后续 preflight 必须重新逐项验证；本次新建 vhost 若 Nginx config test 或 reload 失败则移除并恢复原 Nginx 状态。任一失败均不会记录 infrastructure PASS，service enable/start/restart 失败也不能进入后续 stage。

不假设 acme.sh 支持任何代理环境变量。若需要签证书，preflight 读取实际已安装的 acme.sh 源码，要求其存在 PATH-resolved `curl` 调用且不以绝对 `/usr/bin/curl` 或 `/bin/curl` 绕过；否则在 mutation 前 fail closed。签发时仅为该 acme.sh 子进程创建 mode `0700` 的临时 `curl` wrapper，wrapper 向实际 curl 加入同一 `--socks5-hostname` 参数，随后删除。这样 `dns_cf` 的 Cloudflare 请求和 ACME HTTPS 均走 zgocloud 出口，CF token 仍只从 aliyun 的 root-only secret file 读取。仓库测试无法替代已安装 acme.sh 的真实执行路径；维护者可在不签发、不联网的前提下运行以下最小只读检查（仅显示匹配行，不显示 secret）：

```sh
ssh aliyun 'set -eu; a=/root/.acme.sh/acme.sh; test -x "$a" || a=/root/oneinstack/acme.sh/acme.sh; test -x "$a"; grep -nE "(^|[^[:alnum:]_])curl([^[:alnum:]_]|$)|/(usr/)?bin/curl([^[:alnum:]_]|$)" "$a"'
```

Playground mutation 只接受当前已验证的“两处相同精确 Origin 正则 + 唯一 compile/fmt location”结构，保留全部既有 origin、避免重复，并在 `nginx -t`/reload 失败时恢复备份。随后验证新 origin 的 OPTIONS 204、POST 200、wrong Origin 403、GET 405。

FIRST_DEPLOYMENT 仍严格复用 `deploy-production.sh` 的 upload/current/health 状态机；编排器不实现第二套部署逻辑。源站连续健康后先从 zgocloud 用真实 hostname/SNI 和 `--resolve` 验收 HTTPS、HTTP redirect、关键 route、canonical、`html lang`、shared-assets 与 `/socket`。只有这一步通过才调用 Cloudflare API；已存在完全相同的 proxied A record 幂等通过，未知类型、IP、proxy 状态或重复记录一律拒绝。Cloudflare 的只读 zone/DNS GET 对明确瞬态 curl transport exit `6`、`7`、`16`、`28`、`35` 最多重试 3 次，并使用 1s/2s backoff；每次最终仍要求 curl exit `0`、HTTP 200、Cloudflare `success=true` 以及原有唯一 identity 语义，其他 transport 或 HTTP/API semantic failure 均 fail closed。DNS POST 从不因 transport timeout/失败盲重发：每次 mutation 前先重查 identity，只有 `absent` 才 POST；POST 结果未知后必须重查，`exact` 即成功、`conflict` 立即停止、仍为 `absent` 才可在最多 3 次 mutation 内再次 POST。POST 成功后同样重查，并最终要求唯一 exact proxied A record；尝试耗尽或网络持续失败均 fail closed。API failure 不回滚已健康的 origin。

first-production 不查询或解析 Cloudflare Cache Rule expression，也不修改 account-wide rule；Cache Rule 的实际 eligibility 只由随后从 zgocloud 发起的真实公网 `CF-Cache-Status` machine gate 验证。

Cloudflare DNS 创建后，first-production 只从 zgocloud 对新 hostname 做 bounded public readiness poll：每轮请求sealed bundle 中的representative covered routes，两者均须为 HTTP 200 且具有目标 locale 的 `html lang`；连续三轮成功才进入 verifier。readiness 仅等待 DNS/CDN 稳定生效，不承担第二套 production acceptance；它通过后立即且仅一次调用 `scripts/verify-production.sh <release-dir>`。该脚本是 current routes、canonical 与 `html lang`、activated sitemap exact URL set、普通/Upgrade `/socket` boundary、CDN cache header/eligibility 等通用 machine gate 的唯一正式实现；本机只执行 release identity 与 aliyun remote/source gate，脚本本体以共享 HTTP model 直接在正式 shared `zgocloud` runner 执行全部 current canonical routes 与 sitemap/404 checks，不通过维护者本机↔zgocloud 的 SOCKS 转发整个清单。runner 不可用立即 fail closed；curl exit `6`、`7`、`16`、`28`、`35`、`97` 与 HTTP `522`/`525` 只在单一逻辑请求内最多尝试 5 次，单次 15 秒，耗尽后立即停止（尤其不再继续未验证的 sitemap URL），不能将未检查 URL 记为 PASS。Playground Origin 已在其专属阶段完成接口/boundary 验收，shared-assets 已在 preflight 完成 current-state freshness/public verification；二者不在 readiness 重复请求。`verify-production-browser.py` 随后使用仓库既有 `google-chrome`/DevTools 基线，自动覆盖 desktop/mobile、普通与 editor course、`/tour/moretypes/1`、语言列表、Run/Format/Reset、runtime output、Playground endpoint、canonical/lang/SEO、socket、shared assets、course-ad mount/loader/request opportunity 和 SPA 下一页。first-production 会自动将本次 preflight 已建立的 invocation-scoped zgocloud SOCKS endpoint 显式传给 Chrome；该 tunnel 不依赖 `public-machine` 或其独立 verifier 持续产生 multiplex traffic 来续命，browser stage 要求 listener 仍可达，绝不读取或回退到维护者本机默认代理/网络，也不要求维护者修改本机代理设置。该 tunnel 仍随 invocation cleanup。广告 filled/unfilled 均可通过。

first-production 的前置 public readiness 每个逻辑请求保持最多 3 次，但单次上限为 25 秒，以覆盖已观察到约 21.8 秒才成功的 cold MISS；外层 readiness 次数和 stage timeout 继续限制总预算。它仍只是 DNS/CDN readiness，不替代随后复用的正式 machine/browser correctness gate。

首次 production finalize 后的 Search-engine closeout 不属于 first-production lifecycle 或第三种 deployment。维护者完成 Google、Bing 和适用 locale-specific Dashboard sitemap submission 后，使用 `scripts/indexnow-closeout.sh --locale <locale> --release-dir <current-release-dir>` 作为唯一正式 IndexNow 入口。首次运行会在仓库外的 `${XDG_DATA_HOME:-$HOME/.local/share}/go-tour-indexnow/<locale>/` 生成并保存 locale-specific key，后续重跑只复用同一个有效 key；store/locale directory 为 `0700`，key file 为 `0600`。多个 candidate、symlink、非 regular file、非法 key 或任何造成 identity 不明确的额外条目均 fail closed。已有受保护 key 时可显式传入 `--key-file /secure/path/<key>.txt`，且不会创建默认 key。它从 production identity 取得 Aliyun origin、data root、Nginx vhost 和正式 Nginx command，provision root key/exact location 并 test/reload；config-test 或 reload 明确失败时恢复本轮 vhost/key 修改。该简单单维护者流程不声称 vhost mutation 是 atomic 或 crash-safe transaction。公网验证与 IndexNow submission 由本机直接运行的 Go primitive 执行；没有 failure evidence 不引入代理。probe 只有明确 HTTP 202 才以相同已 provisioned key 和 byte-identical 单 URL payload 最多执行 3 次，backoff 为 1 秒、2 秒；不重新 provisioning，不重试 transport failure 或其他 HTTP semantic failure，耗尽仍 non-zero。bulk HTTP 202 不自动重试。若未来需要境外公网 runner，复用 first-production/verify-production 已验证的 zgocloud direct-runner，不创建本机→SOCKS 的专用架构。IndexNow submission 是第三方 closeout，不修改 production lifecycle，submission failure 不回滚已通过 provisioning 的 key/vhost；明确失败后重跑继续使用同一 key。成功后不周期性重复全站 bootstrap。

编排器对 preflight、infrastructure、Playground Origin、deploy、direct-origin、Cloudflare DNS、public-machine 与 browser 输出 PASS/FAILED 的 wall-clock duration；receipt 仍只保存既有 identity/stage 结果。resume 仅复用 receipt 中已完成的 immutable bootstrap decision（例如同 release 的 unit/vhost baseline），但每次仍重新执行完整 preflight，并重新验证 current、service/source health、DNS identity、shared-assets public freshness 与 CDN/public state；这些 mutable state 不得由历史 PASS 代替。

运营注意：首次 Production 公网验收若没有紧急需求，尽量避开北京时间晚间的跨境网络高峰。发生上述典型 transient failure 时，保留失败现场并在网络条件改善后 resume；不要在没有新的 deployment evidence 时重新 deploy，也不要将网络失败解释为已检查 URL 的 PASS。

`first-production.sh` 在全部 machine/browser 验收 PASS 后写入 passed receipt，并正常停止于 `READY FOR FINALIZATION`；它不会自动改变 lifecycle。脚本打印下面唯一下一条正式命令，其中 release 与 review-id 来自本次已验证 identity。维护者显式执行它；finalizer 不读取 stdin，也不要求新的 Production visual confirmation：

```sh
go run -mod=readonly ./cmd/tour-i18n first-production finalize \
  --release-dir /tmp/go-tour-release-YYYYMMDD-<locale>-<shortsha> \
  --review-id YYYYMMDD-first-production
```

finalizer 从 release/receipt 和正式 identity 获取 locale、hostname、release，拒绝调用者重复输入 production identity。它要求 receipt schema 正确、`result=passed`、`public-machine` 和 `browser` 均为 PASS，且当前 Locale Surface Review A gate 仍有效；然后替换 evidence 中唯一且完整的 finalization placeholder，记录 receipt identity、machine/browser passed、无 blocker 和最终 decision；再以 candidate identity 中目标 locale 已为 `live` 的状态，从首页 language registry 同步生成 `README.md` 与 `README.en.md` 的 community live locale block。旧的未完成 placeholder 若仍包含 Production visual `PENDING` 字段可安全收口，但新 evidence 不再创建该字段。两份 README 都是 derived projection，`production/identity.json` 仍是唯一 Production machine authority；registry URL 与 identity public URL 漂移、缺失或不唯一 join 都会 fail closed。evidence、两份 README 与 identity 原子提交并在最终 identity validation 失败时一并恢复。已 `live` locale 必须拒绝重复 finalize。

成功摘要保持简洁，例如：

```text
[首次生产] 基础设施：PASS
[首次生产] Playground Origin：PASS
[首次生产] 源站验收：PASS
[首次生产] Cloudflare DNS：PASS
[首次生产] 公网验收：PASS
[首次生产] 浏览器验收：PASS
[首次生产] READY FOR FINALIZATION
receipt: /tmp/go-tour-release-....first-production-state.json
next: go run -mod=readonly ./cmd/tour-i18n first-production finalize --release-dir ... --review-id ...
```

失败固定给出 stage、expected、actual 与下一步，不输出 secret，例如：

```text
[首次生产] FAILED
stage: playground-origin
expected: command exit 0
actual: expected HTTP 204, got 403
下一步：按 stage/evidence 检查后重试
```

### Existing locale language-list consistency

首页 language registry 在 build 时写入每个 locale release。新增 locale 的首次 production gate 只验证**新 locale → 已有 locale**：新站必须显示当前正式 registry，current language 不为链接，已有 locale 与官方 English Tour 链接正确。**已有 locale → 新 locale** 采用 eventual consistency：已运行的旧 locale release 不需要在新语言上线当天立即获得新条目；它们在下一次正常 upstream sync、UI 更新或日常 release 的 publish/deploy 中自然获得当前 registry。不得只为反向链接即时同步而重新设计 runtime registry，或批量要求旧 locale 重新 Quality Check、Final Review、Locale Surface Review、publish、deploy、CDN purge 或 production final。

首次上线记录至少包含：上述冻结值、vhost/证书路径、CDN 类型、当前 release、localhost 与 public 结果、sitemap 汇总、Playground Origin、轻量广告确认和浏览器结果。全部通过后，该 locale 才进入日常维护状态。

## 已有 Locale 日常维护部署

本节只适用于已经完成首次生产基线、且正式 identity 明确为 `production_state=live` 的 locale。日常部署不重新分析 OneinStack、Nginx、acme.sh、data root、systemd 或端口；除非预检显示配置漂移，否则使用已验证 profile 发布新 release。`first-production` locale 必须使用首次生产流程，maintenance 入口会 fail closed，绝不能以日常部署 bootstrap。

### Production release 自动部署

使用上述 existing build/publish contract。Tour 的 prerender routes 从 parsed lesson/catalog authority 派生，Site pages 在同一个 sealed payload 中；两个 Chrome worker、逐 route bounded retry、rendered metadata/editor/content checks 保持。不得用旧 Tour count 或一套 batch-only renderer。

普通多 locale maintenance 的顶层入口：

```sh
scripts/production-release-batch.sh --all-live
scripts/production-release-batch.sh --locale de-DE --locale fr-FR
```

`--all-live` 动态读取唯一 production identity；selected 保持参数顺序。先导出/validate current shared assets，再由共同 `publishBundle` 串行构建所有 locale；全部本地 publish PASS 才允许共享 assets mutation，随后全部 locale preflight PASS，再逐 locale `deploy → purge → machine → browser → immutable result`。第一项失败立即停止后续 locale；已有成功 result 保留，失败/blocked/unknown 不计 PASS。

顶层 post-publish state 绑定 HEAD、production identity、ordered locale set、exact releases 与 shared export hashes。恢复入口不扫描临时目录，也不重新 publish：

```sh
scripts/production-release-batch.sh --resume <post-publish-state.json>
scripts/production-release-batch.sh --resume-maintenance <post-publish-state.json>
```

恢复仍检查所有 current sealed input/coverage/asset dependencies。已经成功的 deploy/purge 不重放；已完成 locale 只验证当前 runtime/public/browser，再显示 CARRIED。未知 mutation 停止，不把更换 HEAD/目录、旧 receipt 或旧首次上线 bundle 当作恢复依据。

底层 `deploy-production.sh <release-dir>` 复用 Go current validator 与 current shared export/origin/public proof，再验证 exact prior pointer/payload/PID。仅向 profile staging 上传，远端 exact binary validator PASS 后，CAS whole-tree rename + current symlink switch + service restart；health 使用本 bundle 的 covered route。activation 持有 shared-assets consumer lease，防止中途替换 dependency。自动 rollback 仅接受 exact predecessor 的完整 sealed Site bundle且 shared dependency 完全相同；whole-tree pointer、routes、sitemap/canonical、assets dependency 和 verifier plan 一起恢复。旧 Tour-only predecessor 或不同 assets identity 不具备自动 rollback eligibility。失败/未知保留锁和现场，停止恢复；不只恢复 binary。

### Maintenance production orchestration 与 machine acceptance

现有 single 与 batch wrappers 转发共同 maintenance implementation：

```sh
scripts/maintenance-production.sh <release-dir>
scripts/maintenance-production-batch.sh <release-dir>...
scripts/verify-production.sh <release-dir>
scripts/verify-production-browser.py <production-public-url> <locale> --release-dir <release-dir>
```

每次重新检查 current activated coverage、exact input build/bundle、target、shared export/origin/public currentness 和 predecessor；历史完整 PASS 仍不能替代本次 current proof。每个 locale state `<release>.maintenance-production-state.json` 独立保存 PREFLIGHT、INPUT_IDENTITY、PRIOR_STATE、ACTION、RESULT、VERIFIER、MUTATION_STATUS，全部阶段成功后 exclusive 写 `<release>.maintenance-production-result-<input_identity>.json`。历史 `.maintenance-production-receipt.json` 不改写或升级为 current proof。

输入目录 basename 必须是 `go-tour-release-*`，并满足部署名称字符约束。尚未生成该目录的部署或 maintenance 状态时，可以在同一文件系统重命名封存目录，保留 exact bundle bytes 和 SHA256SUMS identity。已有状态的恢复使用原目录名。

单 locale 续接使用同一入口和原封存目录。状态只接受绑定同一发布目标及输入的连续 PASS 前缀。未完成时，deploy 和 purge 已成功就跳过这两步，machine 也已成功则只续接 browser。每次仍执行当前预检和对应只读核验。完整 PASS 再调用会重验 machine 和 browser，返回 CARRIED，保留原结果。无需续接的完成批次不要重跑。

阶段记录绑定 input identity，VERIFIER 记录通过的阶段，不单独绑定 Python 校验脚本的摘要。只改未绑定的校验实现不会自动作废或重评已有 PASS，新实现只在实际执行的检查中生效。封存输入、绑定文件、目标或运行态不匹配时停止。临时外层命令只负责选定原目录、记录日志并保留退出状态，不自行跳阶段、整批重试、改回执或替代正式入口。

Maintenance 选择输入时验证 sealed bundle 和现有执行状态。单 locale 调用在完整 currentness 前，只对本次所需的源站和共享公网验证节点执行有界、已认证的 SSH `true` 探测。任一探测失败则停止。通过后仍执行完整 currentness、同一 input identity 比较及正式远端检查。Standalone deploy 由一次本地 `release_contract.py preflight --input <release-dir>` 同时返回部署所需的 sealed release 字段、current shared-assets proof 和 prior pointer/identity。它自行验证全部输入，远端 CAS、staging 校验和 assets lease 仍由部署脚本执行。Purge 保留独立的 currentness、远端运行态与 mutation guard。

单 locale maintenance 在 machine 的 origin/public HTTP 检查完成后，执行完整 Release currentness 和 shared-assets freshness，复核 exact live runtime 后才记录 machine PASS。紧接的 browser 在同一只读阶段复用这一轮结果。仅续跑 browser 时使用本次 maintenance preflight 取得的完整校验结果。进入 browser 前重验 sealed bundle、生产 profile、远端 current/payload/MainPID、共享源站 exact manifest 和字节，并检查绑定输入及其目录有无变化。共享证明只在当前编排进程内使用。新调用重新执行完整校验。Standalone machine、standalone browser 和 batch 仍按各自入口执行原有校验。

完整 Release Contract currentness 的子进程上限为 2700 秒。Maintenance 的 deploy、purge、machine、browser 整阶段上限分别为 7200、3900、9600、7200 秒，内部 HTTP、SSH 和重试仍按各自合同限制。长步骤输出 START 与每 30 秒的 RUNNING 进度。mutation 子进程超时仍记录 UNKNOWN 并停止，先做只读诊断。

batch 先全体 preflight，然后逐 locale 完成 mutation 与 acceptance；某 locale FAILED/UNKNOWN 后，剩余是 BLOCKED，总结果非 PASS。retry 只处理未完成阶段，成功的 deploy/purge 不重复 apply/POST；CARRIED 仍做只读 current machine/browser verification。CDN POST 前 durable ATTEMPTED，已尝试而无 durable terminal result 时禁止 replay。failed-before-process/mutation 可安全重试，CAS predecessor 保持。

origin machine verifier 证明 exact pointer、bundle、compiled locale 与 MainPID；origin HTTP/public HTTP/direct-origin 使用同一 sealed exact route set，校验 localized Site main content、lang、canonical、sitemap、robots、asset hostname/CSP、public HTTPS/hostname/cache eligibility、family missing routes/socket true 404。没有 current local coverage 的 canonical 永不进入 sitemap。共享 release_http.py 对单个只读 GET 最多尝试五次，逐次隔离响应头和正文。在原预算内，curl 92 仅在尚无 HTTP 状态或收到 200 且明确为 HTTP/2 流中断 INTERNAL_ERROR 或 REFUSED_STREAM 时重试。传输失败即使已收到 200 也不能消费部分内容。耗尽仍失败。完整响应继续执行状态、哈希、MIME、缓存等原校验，语义或安全失败不通过此规则重试。不改变协议、写操作和独立 shared-assets 验证合同。

共享 HTTP runner 同时运行在 aliyun 的 Python 3.6 和 zgocloud 上。发送到远端的代码使用 Python 3.6 支持的 subprocess 参数。本地编排进程的 Python 参数独立于远端兼容范围。

项目页运行时按封存的发布元数据投影状态面板。所有已迁移到 Site v2 的 locale，项目页 /translation/ 统一省略旧版 Tour 首页的 site.course_pages 状态项，翻译规模由独立 coverage directory 展示；旧版首页、底层发布 metadata 与语言 catalog 保持原合同。Preview 与 Production 复用同一面板适配器。HTTP verifier 复用现有 Go 面板渲染器，依据同一封存 Release 的 upstream commit 分别渲染 development 与 published 面板，精确匹配该项目页的生产面板，然后还原封存页面的对应面板进行原正文摘要校验。源站与公网使用同一模型。

已正式采用 source successor 后，Preview 项目状态页、Release manifest 与生成的 `tour/site-metadata.json` 以 current source scope 的 upstream commit 为准。提交时间来自对应官方 Git 对象的 committer timestamp；原 BASE 元数据继续可被已有 sealed Release 消费。采用后必须核实新提交及其时间，未知提交或错误配对拒绝发布。发布时状态面板的 upstream link 必须与封存渲染页面保持一致。

已有官方社区链接使用的 `/tour` 作为明确 alias，在 `/tour/` local coverage 存在时返回 301；canonical 与 sitemap 只纳入 `/tour/`，未知课程及非 canonical 的 `/tour/list/`、`/tour/welcome/1/` 继续返回 404。Site shell 的项目 favicon 复用 Tour 的现有 `images/site-logo-32.png`、`images/site-logo.png`，按现有 locale asset delivery policy 交付。新发布后核对 Homepage、Learn、Docs、Translation、Tour 的 icon 引用和真实浏览器显示；zh-CN 同源资源继续走既有 EdgeOne hostname purge 与验收。

Production browser 直接消费 bundle 中 carried Preview plan 与 shared checks，保留 Tour Run/Format/Reset、语言列表、SPA、socket、广告 policy；同时验证 Homepage interaction、Learn/Docs/translation、canonical、shared asset hostname、console/network。它不维护独立 Site route arrays。本工程 remediation 不重新审计 Preview verifier，也不执行正式 browser acceptance。

Site 页面导航以封存 Go plan 的 `required_links` 为准。先按原规则解析并匹配链接。仅在 Production Browser 中，若必需的外部 `http://` 锚链接缺失，可接受公网 DOM 中仅将该协议升级为 `https://` 的绝对 `<a href>`。直接比较解析出的 href 原文，主机、显式端口、路径、转义、查询串、片段及空分隔符均须原样保留。仅适用于普通外部 DNS 域名，不接受带凭据、异常端口、歧义地址、项目域名或协议相对地址。已单独要求的 HTTPS 目标不能兼作缺失的 HTTP 目标。禁止降级，不为此发起外链请求。

Preview 仍按原规则精确匹配。站内导航、面包屑、同页锚点、canonical、SEO、脚本、图片、样式、广告、CMP、隐私及网络安全检查各自保持原合同。该比较只消费封存 plan 和实际 DOM，不修改封存内容或验收状态。

Production browser 将 Chrome 拒绝已识别第三方脚本注册旧版 `unload` 监听器的特定日志归类为诊断事件。来源、级别和文本须精确匹配，全部调用帧须来自同一个受识别的脚本 URL，附带异步父栈的事件继续阻断。百度统计沿用 `https://hm.baidu.com/hm.js` 和原站点 ID 形态。AdSense 仅识别有广告资格的 Site v2 页面上的 `https://pagead2.googlesyndication.com/pagead/js/lidar.js?fcd=true`，并要求同一 CDP 会话先观察到该 URL 的成功 Script 响应。导航交接中的日志使用实际所属文档的广告资格，主 session 还须匹配浏览器报告的 script ID 与封装来源 URL。浏览器权限策略继续拒绝 `unload`，其他违规、JavaScript 异常、广告集成和网络检查继续按原合同处理。Preview 保持原合同。

独立 Funding Choices CMP 的广告拦截检测可在无广告正文页临时加载探测脚本。本轮实测选择了 lidar、adsbygoogle、show_companion_ad 和 google_top_exp 四种脚本。仅在当前主文档的 CDP session、frame、loader 中证明 parser 注入的独立 CMP 入口、成功加载的 kernel、`ad_blocking_detection_executable` 模块及最终成功 Script 响应的实际 initiator 链时，将该模块直接请求的 `https://pagead2.googlesyndication.com/pagead/` 或 `/pagead/js/` 下 JavaScript 文件识别为探测，且 query 必须精确为 `fcd=true`。该证明使用浏览器报告的脚本 embedder URL 与 script ID。已证明的探测从广告请求机会判定中排除。独立 CMP 引起的 lidar unload 日志仍须符合上述精确日志合同、当前脚本 ID 和无其他广告请求及课程广告资源的条件。原始网络证据、广告资格、广告 loader/mount/slot 检查、必要网络与安全检查继续有效。

上述网络探测和 unload 日志规则不适用于 Runtime.consoleAPICalled。遇到 rum.js?fcd=true 栈的 console.error（含 Error: carr），Production 保留原始阻断事件，在失败收尾补充同一会话的执行上下文、脚本来源、实际文档及广告资格、请求响应和独立 CMP 链证据。只有证据齐全时才能归属，缺项或 cmp_probe=False 表示未证明。当前路由不能代替所属文档，即使已证明探测来源也不能据此判断错误无害。Preview、异常、断言、权限、安全及广告集成检查保持严格。

Preview 与 Production 的 Chrome 检查同时观察主目标和跨进程 iframe 子目标。跨会话的导航请求以同一 CDP request ID 关联实际结束事件。主文档响应证据只从主会话读取，iframe 内的网络、JavaScript 和安全错误继续进入验收。

iframe setup 命令绑定所属 CDP session。浏览器报告 `Target.detachedFromTarget` 后，取消该 session 及其子 session 的未完成 setup 命令，已收集的事件仍进入原验收。仍处于活动状态的 session 的任何 setup 失败继续阻断。

Production 在主文档导航交接时保留直接前序文档的 CDP 证据。子 frame 依据实际父 frame 的 attachment 与主文档 commit 继承文档归属，跨进程 swap 后保留该归属。新主文档已按实际 frame/loader commit 后，精确归属前序文档的迟到请求不参与当前文档的广告及网络收尾判定。前序无广告页的迟到广告域请求仍须满足既有 CMP initiator 链，未完成的探测不能证明脚本执行或 unload 诊断资格。已验证的前序脚本及迟到日志继续按原精确诊断合同校验。所有原始网络、安全及 JavaScript 错误仍进入验收。

Production Browser 按正向范围检查网络响应和收尾。范围包括当前 locale 的主文档、站内产品请求、正式路由与运行时、正式资产 origin 上的封存资产、正式 Playground origin 的 `/compile` 与 `/fmt`、封存 Site 页面和绑定 Tour 模板直接声明的资源，以及这些样式表发起的字体等资源。复用现有资产来源和 Playground 身份检查。启用广告的页面继续验证正式 AdSense loader、广告接入和请求机会，禁止广告的页面继续验证无广告。实际统计、隐私同意和反滥用机制保持原样。辅助服务及动态广告供应链的逐请求 HTTP 成功、传输状态和收尾不参与产品就绪。Preview 使用原严格网络合同。

Production 就绪要求主文档成功、DOMContentLoaded、必要请求结束及必要网络静默。Site v2 同时要求正文可见且可命中，继续检查必要图片解码、导航、交互和 Playground 实际功能。Tour 保留原有 DOM、交互和广告策略检查，并核对必要请求收尾。仅能归为范围外普通网络失败的浏览器资源日志会随网络结果排除。TLS、证书、CORS、策略屏蔽及其他安全和权限错误、JavaScript 异常和对话框仍严格处理，原已确认的卸载监听器诊断合同继续生效。Chrome 自然加载第三方资源，真实统计上报、广告填充和隐私同意须以各自结果确认。

Site v2 移动视口先验收页首导航，再检查会滚动离开页首的 Learn 页内锚点。共享 chrome 在原样式基础上通过同父后续兄弟选择器关联已打开的 Site drawer 和 scrim，使第三方 marker 插入两者之间时仍正确显示遮罩。Production 通过浏览器指针事件操作已命中的菜单按钮和抽屉外遮罩，并分别确认打开和关闭。无法命中站点控件时继续阻断验收。

## Current shared assets / assets-go-dev

全部 Production locale 使用同一 `internal/assets.Paths(root)` 静态资源清单。zh-CN 的 Homepage、Learn、Docs、Translation、Tour 和共享导航页脚使用 `same-origin`，由 `https://go-dev.shuijingwanwq.com` 按原逻辑路径提供封包中的原始 CSS、JavaScript、字体及图片。其他 locale 使用 `shared-cloudflare`，公开资源域名为 `https://assets-go-dev.shuijingwanwq.com`。现有 Tour partial、聚合 `/tour/script.js`、lesson、Homepage toy、`/_/site-runtime/` 派生脚本和 Playground endpoint 沿用各自的既有合同。

当前交付策略由 sealed `release-content.json.asset_policy` 和 `asset_origin` 声明，后者表示浏览器使用的 origin。全球共享资源的生产目标继续由 `production/identity.json` 的 shared 配置确定。所有 locale 均继续绑定相同的 `shared_assets_identity`、清单及原始字节，并通过共享 origin 和公网 freshness 检查。`production/identity.json.shared_assets_policy` 保留历史语言证据读取所用的原值。

Production 编辑器的共享资源加载资格直接使用上述封存 inventory、asset_origin 及当前主文档 CDP 成功响应、请求结束证据（含合法 HTTP 304）。浏览器同时按现有必要资源合同检查实际请求及其网络结果。

zh-CN 的同源静态 handler 逐项校验封包 SHA-256，提供资源 MIME、SHA-256 ETag 和一小时的公开缓存 TTL。现有 EdgeOne 整站 purge 覆盖这些逻辑 URL。Production HTTP verifier 在源站和公网检查完整同源清单的状态码、MIME、SHA-256 和缓存可用性。Browser verifier 继续检查实际网络请求，并拒绝 zh-CN 页面请求共享静态资源域名。

### Shared-assets production 发布状态机

维护者在已授权发布阶段执行：

```sh
go run -mod=readonly ./cmd/tour-i18n assets export --output <new-export-dir>
go run -mod=readonly ./cmd/tour-i18n assets validate --input <new-export-dir>
scripts/shared-assets-production.sh <new-export-dir>
```

single 与 production-release batch使用同一global workflow。validate要求完整 current exact inventory/bytes、安全 paths、无symlink/unsupportedentry；数量从currentinventory派生。origin先锁、完整staging、校验和CAS原始backup，再以Linux `renameat2(RENAME_EXCHANGE)`原子交换整个目录，禁止in-place rsync fallback。失败恢复整个同identity backup；unknown保留origin/staging/backup/锁，停止。静态HTTP请求可继续读取完整old或newtree，localeactivation持有consumerlease绑定准确dependency。

origin mutation前exclusive持久化 `.shared-assets-attempt.json`，无durable result时拒绝retry。成功的`.verification-receipt.json`保持immutable；purge/verification的mutable state为`.shared-assets-execution.json`。NO_CHANGES不purge，DEPLOYED只purge receipt的exact changedURLs。changed URLs 按 API 上限分块；每块独立绑定manifest/URL identity与durable attempt/result，retry carry已成功块，任何partial/unknown不能整体PASS。ATTEMPTED/unknown POST不重试；purge PASS后只重试verification。PUBLIC验证完整currentexport SHA、font CORS、非HTML MIME、boundary true404与changedURL cache semantics。CSS/JS/image/font logical paths均保持一致；CSP必须允许共同assetorigin。

每次locale first/repeat/batch部署都重新验证currentexport、exact origin manifest与完整publicbytes。历史assetsPASS只作evidence，不是未来currentnessoracle；stale/shareddependency不匹配时localeProduction failclosed。此工程轮不调用上述productionworkflow，不修改CDN/DNS/origin/service。

部署和 purge 已正式完成、最终验证仍为 `PENDING` 时，从同一 export 目录恢复。验证器只有在同一执行状态的全部 changed URLs 通过原 `MISS → HIT` 检查后，才会原子创建 `<export>.shared-assets-execution.json.cache-pass`。检查点绑定完整 execution JSON 的 SHA-256，包含 manifest、changed URLs 和 purge 状态。恢复时只跳过这段已完成的缓存时序检查，每次仍验证完整 current public bytes、字体 CORS、MIME 和 boundary 404。检查点不匹配时停止，无检查点则执行原缓存检查。没有绑定 execution identity 的旧 stdout 日志只供诊断。

公网内容读取先检查 manifest 路径唯一性，再由最多四个 worker 通过同一 zgocloud SOCKS 按互斥分片验证所有条目。所有 worker 成功后才验证固定 boundary 404。changed URLs 的 `MISS → HIT` 验证继续串行执行。

## Shared-assets 历史 evidence（只读保留）

下列历史观测与原执行记录原样保留，不属于 current command/policy；其中旧数量、非中文限制与旧操作建议不得用于本轮 Site release。当前 contract 以本页 Current shared assets 一节为准。

此前首次课程广告资源部署的 changed paths 包括：

```text
tour/static/go-dev/course-ad.css
tour/static/go-dev/course-ad.js
```

如果脚本输出其他 changed path，wrapper 会把对应 URL 一并放入同一个正式 API request；删除路径的旧 URL 也必须刷新。`production-cdn.py purge-shared-assets --receipt <receipt>` 是 wrapper 使用的底层接口，只接受 v2 `PENDING` receipt，不接受 URL 或 hostname 参数。Cloudflare Dashboard 不再是本状态机的一部分。


#### 已知网络现象（2026-09-02）

ko-KR 首次 production 前的 shared-assets current-state freshness verification 发现公网波动。维护者本机曾随机收到 HTTP `525`，因此正式 verifier 已固定使用 zgocloud network runner；但 zgocloud 路径仍观察到随机 HTTP `522`、`525`，以及无 HTTP response 的 curl exit `28`（15 秒、0 bytes received）timeout。

对照只读测试中，zgocloud → Cloudflare public、zgocloud → Aliyun direct origin、Aliyun localhost → Nginx 各为 `20/20` HTTP 200；Nginx active、assets vhost TLS 与 direct-origin certificate verification 正常，未见持续性 Nginx/TLS 服务故障 evidence。50 次强制 Cloudflare MISS probe 有 `47` 次 HTTP 200 + `CF-Cache-Status: MISS`，均精确对应 Aliyun Nginx access log 的 `47` 个 HTTP 200；其余 `3` 次 curl HTTP `000` 未进入该 access log。30 次保留 stderr 的 transport probe 有 `18` 次 HTTP 200/MISS、`12` 次上述 timeout。

这表明 zgocloud → Cloudflare / Cloudflare 回源链路存在间歇性网络波动，但不足以推定 Nginx/TLS 持续故障、真实海外用户固定失败率或共享资产架构需要重设计。shared-assets 的长 Edge Cache TTL 会减少正常用户接触回源链路的机会，但不消除此现象。

当前将其作为已知 production 网络风险：保留 zgocloud runner 与 HTTP `522` / `525`、curl exit `28` 的三次 bounded retry，不修改 Cloudflare、Nginx/TLS 或服务器网络参数，也不放宽 receipt、14/14 SHA-256、cache 或 boundary gate；不因主站 verifier 有该分类而机械加入 curl exit `97`。若真实用户错误、production acceptance failure 或监控 evidence 显示持续/扩大，再作为独立基础设施问题调查。已知网络现象不能替代正式 shared-assets freshness verification `PASS`。


Google 官方 `adsbygoogle.js` 继续直接从 Google 域名加载，不下载、代理、镜像或 self-host 到 assets origin。

旧 `assets.go-dev.shuijingwanwq.com` 已废弃并清理，不提供兼容或迁移。不要在 zh-CN 的现有 EdgeOne 发布流程中加入 assets 域名依赖。


## ja-JP production 验收状态（历史 Site v1 evidence）

ja-JP 当前 release `/data/go-tour-ja-JP/releases/20260824-ja-JP-164fecdd` 已完成源站和 Cloudflare Free 公网验收。sitemap 的 105 个 URL 已全部验证，结果为 105/105、host mismatch=0、HTTP failure=0；`robots.txt` 已确认指向 <https://ja-go-dev.shuijingwanwq.com/sitemap.xml>。

Playground 代理当前允许以下两个正式 Origin：

```text
https://go-dev.shuijingwanwq.com
https://ja-go-dev.shuijingwanwq.com
```

ja-JP 的 Playground compile、fmt 和浏览器实际运行均已通过。非中文共享静态资源由 <https://assets-go-dev.shuijingwanwq.com/> 提供。

## 最小生产验收

**工程复现**　在隔离检出执行 `node --test scripts/analytics-consent-test.js`、`python3 -B scripts/production-analytics-test.py -v`、`go test -mod=readonly ./internal/site ./internal/tour -run '^Test(Analytics(Site|Tour)Coverage|AnalyticsHTMLForPage|PrerenderedPageHandlerInjectsRuntimeHeadWithoutChangingBody|PrivacyDisclosure(ReleaseRoutePolicy|StaticSurveyPolicy|ControlRejectsInvalidDestinations)|SurveyResourceBoundaries|ReleaseAnalyticsCMPRoutePolicy)$'` 和 `GO_TOUR_RUN_BROWSER_TESTS=1 python3 -B scripts/privacy-disclosure-browser-test.py`。后者要求 google-chrome，使用测试标识、本机 CMP、阻断外部请求。路由测试读取已激活清单，使用隔离正文和实际注入逻辑。离线 systemd 验证仅核对 Service 片段和顺序。工程测试不能证明地区投放或后台入账。

统计配置变更建议按“源站 → 公网 → 浏览器真实上报”三层验收：

1. 在源站本机检查 `http://127.0.0.1:3999/` 和 `http://127.0.0.1:3999/tour/welcome/1`，核对 GA4 数据流、百度站点和两家模板 ID 的对应关系及注入次数。不要把真实 ID 或完整代码写入命令示例、日志或 Git。
2. 检查公网 `/` 和 `/tour/welcome/1` 的 HTML 及响应头。若 EdgeOne 返回 `EO-Cache-Status: HIT` 和较旧的 `Age`，先刷新 Hostname 缓存；刷新后应重新回源并看到 `EO-Cache-Status: MISS`，再确认 HTML 已包含两套统计代码。
3. 使用少量正常访问核对首屏、三次有效翻页、前进后退和刷新。按 GA4 `tid`、`page_view`、`dl` 与百度 `hm.gif` 的 `et=0`、`u` 逐事件核对。GA 可能批量发送，辅助请求不重复计入 PV。核对 GA 采集端点实际响应（通常 204）和百度响应（通常 200），另在对应站点实时报告核实入账。分开记录未适用、选择前、拒绝、同意、撤回、再次同意与回访的请求及 Cookie，勿把已有 Cookie 仍存在视为新写入。隔离拦截只能证明发送尝试。
4. 另核实有资格页面的官方 loader、CMP 与广告请求，核对无广告页面及完整披露页的排除行为。按相同站点、时区和完整日期比较浏览量、活跃用户、广告请求、展示、覆盖率及收入。CDN 请求数不能替代 PV。

```sh
curl -I https://go-dev.shuijingwanwq.com/tour/welcome/1
curl -I https://go-dev.shuijingwanwq.com/tour/static/css/app.css
curl -I https://go-tour.shuijingwanwq.com/tour/welcome/1
```

预期结果分别为新页面 200、静态资源 200，以及旧域名 301 并指向新域名同路径。必要时可在服务器本机绕过 EdgeOne 验证 Nginx 新虚拟主机：

```sh
curl -I \
  --resolve go-dev.shuijingwanwq.com:443:127.0.0.1 \
  https://go-dev.shuijingwanwq.com/tour/welcome/1
```

源站直连验证优先在服务器本机执行。本地开发电脑可能配置网络代理；若 `--resolve` 响应仍出现 `eo-log-uuid` 或 `eo-cache-status`，不能据此认定已经绕过 EdgeOne。

## 代码运行

Production 的 Tour 与 Site v2 浏览器 Run / Format 共用 ZgoCloud 固定入口 `https://play.go-dev.shuijingwanwq.com:8443` 上的 `/compile` 和 `/fmt`。Site delivery 在共享 Playground bootstrap 中使用与 Tour 相同的固定 endpoint。Preview 保持同源 `/_/compile` 和 `/_/fmt`，生产兼容 endpoint 仍由原 Go handler 提供。共享代理的表单请求上限为 256 KiB，超过上限时页面显示执行通信失败。Origin 白名单、TLS 校验，以及 `/socket`、`/_/share` 和未知 endpoint 的 404 边界继续生效。
