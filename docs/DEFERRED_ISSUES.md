# Deferred Issues

本文件用于记录在开发、测试、部署或 production 验收过程中已经真实发现，但经明确决定暂缓处理的问题，确保问题不会因为超出当前任务 scope 而只留在聊天记录中。

## 记录边界

只有同时满足以下条件的问题才应登记：

- 问题已经在实际工作中被发现，有可描述的现象、失败结果或其他可靠 evidence；
- 用户已明确要求当前任务暂不处理，或明确确认延后处理。

普通 TODO、尚未验证的怀疑、未来优化建议和架构设想不属于 deferred issue。不要主动把所有顺手发现的改进机会写入本文件，也不要凭猜测补录历史问题；历史问题只有存在可靠 evidence 时才可登记。

本机制只负责避免已知问题遗忘，不改变 TranslationUnit、Quality Check、machine finalization、Locale Surface Review、production 或广告流程，也不替代这些流程原有的状态、gate 和 evidence。

## 维护规则

- ID 使用 `DI-YYYYMMDD-NNN`，日期取首次发现日期，序号为当日从 `001` 开始的未占用编号。ID 创建后保持不变。
- 新发现且明确暂缓的问题，先检查是否已有同一问题：没有则新增，有则补充本次发现阶段、上下文和 evidence，避免重复登记。
- `当前状态` 只能是 `open`、`resolved`、`accepted` 或 `obsolete`：
  - `open`：问题仍存在，等待后续处理或决定；
  - `resolved`：问题已经修复，并有验证或核销 evidence；
  - `accepted`：问题仍存在，但已明确接受其影响，不再计划修复；
  - `obsolete`：由于相关功能、环境或前提已消失，问题不再适用。
- 将条目从 `open` 改为其他状态时，不删除原始问题和暂缓原因；必须在“后续处理/核销证据”中记录决定或处理结果、日期，以及可复核的 commit、命令结果、日志、URL、文件路径或其他 evidence。
- evidence 尚不足以证明已修复、已接受或已失效时，状态保持 `open`。

## 条目模板

复制以下模板到“问题登记”末尾；同一条目有新上下文时直接更新原条目。

```markdown
### DI-YYYYMMDD-NNN：简短标题

- ID：`DI-YYYYMMDD-NNN`
- 发现日期：`YYYY-MM-DD`
- 发现阶段/场景：
- 问题描述：
- 暂缓原因：
- 当前状态：`open`
- 后续处理/核销证据：暂无；保持 open。
```

## 问题登记

2026-12-20 收口的定向工程证据目录为 `$HOME/.cache/go-tour-i18n/tmp/zh-cn-pre-release.TTljbjSN/`。其中 `product/` 存放隔离 renderer/Chrome 与只读公网 consent 观察；正式历史 receipt 仍按仓库原 SHA 消费。工程验证与后续正式发布核销使用各条目的证据边界。

2026-12-24 zh-CN 正式发布 `go-tour-release-20261224-zh-CN-e1492d14` 包含 158 条 canonical routes。Release `SHA256SUMS` identity 为 `15f8503a5b2fd07ddd0a0d60b83e96323add15c535bfe905f253571ef1fc04ca`。相邻的正式结果文件 `$HOME/.cache/go-tour-i18n/tmp/go-tour-release-20261224-zh-CN-e1492d14.maintenance-production-result-15f8503a5b2fd07ddd0a0d60b83e96323add15c535bfe905f253571ef1fc04ca.json`（SHA256 `b3fb456f36c51d8a72b8612bd04b080090acff136751f675eb1570d9d16fd858`）记录同一 identity 的 Deploy、Purge、Machine、Browser 均 PASS，mutation KNOWN，北京时间 02:02 完成。以下核销按各条目的实际证据边界执行。

### DI-20260901-001：术语政策对 glossary keep 实现状态的描述已过期

- ID：`DI-20260901-001`
- 发现日期：`2026-09-01`
- 发现阶段/场景：制定 ko-KR 正式 glossary 并核对 `docs/TRANSLATION_TERMINOLOGY.md`、`internal/i18n/glossary.go` 与 glossary tests。
- 问题描述：`docs/TRANSLATION_TERMINOLOGY.md` 第 9.1 节仍称 loader 不解析 YAML `keep`、实际 keep 仅来自硬编码保护；当前 `LoadGlossary` 已解析并校验 `keep`，`PromptRules` 也会把它作为“保持原样”规则注入模型 prompt，现有测试对此有覆盖。政策文档与真实实现不一致。
- 暂缓原因：本轮明确只制定 ko-KR glossary，不调整跨 locale 术语政策或实现状态文档。
- 当前状态：`resolved`
- 后续处理/核销证据：2026-09-02 已更新 `docs/TRANSLATION_TERMINOLOGY.md` 第 2.3、9.1、9.2 节，使 policy、loader、prompt、protector 与 Example validator 的当前边界一致；由 `go test ./...` 与 `git diff --check` 验证。

### DI-20260909-001：共享 header 的两处小型垂直对齐观感问题

- ID：`DI-20260909-001`
- 发现日期：`2026-09-09`
- 发现阶段/场景：tr-TR 首次 production 前的 preview visual HUMAN gate；问题在较长的 Turkish header 文案下更明显。
- 问题描述：维护者实际观察到共享 header 中有两处小型垂直对齐观感问题；未造成遮挡、溢出或交互失效，preview automated acceptance 与 visual HUMAN gate 均已通过。
- 暂缓原因：维护者明确决定不阻塞 tr-TR 上线，不在本轮对 Turkish 做局部 CSS 特例；后续作为共享样式问题统一修复。
- 当前状态：`resolved`
- 后续处理/核销证据：原始 evidence 见 `data/locale-surface-reviews/tr-TR/20260909-first-production.md` 的 Visual HUMAN gate 记录。2026-09-10 commit `d018ee6babb56fc28b985802da104dac898b764b`（`fix: 修复多语言页面视觉对齐与输出换行`）将共享 top-bar/left/right 改为 flex + `align-items: center`，并在 `internal/tour/header_browser_test.go` 增加了与原问题精确对应的 `TestTourHeaderTitlesAreCenteredOnDesktopAndFitCommonMobileViewports`（包含 Go Turu）和 `TestHomepageTitlesAreGeometricallyCenteredOnDesktop`（包含 Go Turu Çok Dilli Çeviri Projesi）几何居中回归。2026-09-17，维护者在当前工作区重新执行 `GO_TOUR_RUN_BROWSER_TESTS=1 go test ./internal/tour -run '^(TestTourHeaderTitlesAreCenteredOnDesktopAndFitCommonMobileViewports|TestHomepageTitlesAreGeometricallyCenteredOnDesktop)$' -count=1`，结果 PASS；据此核销为 resolved。

### DI-20260916-001：Go upstream 的四个社区 Tour 链接未使用 canonical `/tour/`

- ID：`DI-20260916-001`
- 发现日期：`2026-09-16`
- 发现阶段/场景：共享课程 Header 语言导航与 publication policy 收尾；完整 `go test ./...` 的 `TestProjectedTourLinksFollowPublicationPolicy` 暴露正式 English `welcome.article` 中现有 Go local 链接仍使用无尾斜杠 `/tour`。
- 问题描述：当前 upstream `welcome.article` 中指向本项目的 French、German、Korean、Simplified Chinese 四个社区 Tour URL 分别使用 `https://fr-go-dev.shuijingwanwq.com/tour`、`https://de-go-dev.shuijingwanwq.com/tour`、`https://ko-go-dev.shuijingwanwq.com/tour`、`https://go-dev.shuijingwanwq.com/tour`；本站 canonical Tour 根入口实际为 `/tour/`，无尾斜杠形式会产生一次 `/tour` → `/tour/` 重定向。commit `58638ea` 已在 candidate validation 之后的 publication correction 层通过 audited source→canonical mapping 将正式 projection 规范化为 `/tour/`，未修改 TranslationUnit protected link target、upstream source 或 candidate identity。
- 暂缓原因：不为消除一次 upstream URL canonicalization 差异而直接修改冻结的 English source identity。维护者明确决定等后续再次向 Go 官方申请新增语言链接时，一并请求将现有四个社区链接更新为 canonical `/tour/`；在此之前继续使用本地 publication correction。
- 当前状态：`open`
- 后续处理/核销证据：当前本地修正见 commit `58638ea` 的 `internal/tourpolicy` publication correction 与 `internal/i18n` projection regression tests；待 upstream 链接改为 `/tour/` 并完成下一次 upstream sync 后，重新验证并评估删除本地 correction。当前保持 open。
- 2026-12-20 本轮产品收口：当前已采用冻结源码的 welcome.article 仍有四个无尾斜杠 URL（第 53/54/57/60 行），原 publication correction 仍在。2026-12-20 公网 GET /tour 实际返回 404；本轮复用 RedirectContracts + Site Resolver，补齐仅 /tour → /tour/ 的 301，隔离实际路由与 canonical/sitemap regression PASS。待新 Production 核对入口；upstream 更新仍待下一次正式申请。

### DI-20260916-002：未知或非 canonical Tour 路径在 Production 回退为 200 Tour shell

- ID：`DI-20260916-002`
- 发现日期：`2026-09-16`
- 发现阶段/场景：共享 Header HUMAN visual check 后进一步核对 Tour URL trailing-slash 与 canonical 行为，并分别对本地 server 和 `https://go-dev.shuijingwanwq.com` Production 进行 curl 验证。
- 问题描述：Production 对未精确命中正式 Tour route 的部分 `/tour/...` 路径仍会进入 SPA fallback 并返回 HTTP 200。例如 `/tour/list/` 返回 200 且 canonical 为 `/tour/`，`/tour/welcome/1/` 返回 200 且 canonical 为 `/tour/`，不存在的 `/tour/does-not-exist-20260916` 也返回 200 且 canonical 为 `/tour/`；相比之下正式 `/tour/list` 与 `/tour/welcome/1` 均返回 200 并具有各自正确 canonical。该现象与 Go upstream 已报告的 `golang/go#81482`（`x/website/tour: unknown paths return 200 instead of 404`）属于同类 Tour fallback 问题。
- 暂缓原因：维护者明确决定先等待 upstream Issue `golang/go#81482` 的调查和修复，随后按正式 upstream-sync 流程同步并重新验证本站行为，避免在 upstream 即将可能修改相同路由语义时提前维护一套 fork-specific routing implementation。若 upstream sync 后本站仍存在该问题，再实施最小本地修复。
- 当前状态：`resolved`
- 后续处理/核销证据：2026-09-16 公网验证结果为 `/tour` → 307 `/tour/`、`/tour/` → 200、`/tour/list` → 200 + canonical `/tour/list`、`/tour/list/` → 200 + canonical `/tour/`、`/tour/welcome/1` → 200 + canonical `/tour/welcome/1`、`/tour/welcome/1/` → 200 + canonical `/tour/`、`/tour/does-not-exist-20260916` → 200 + canonical `/tour/`。上游跟踪：https://github.com/golang/go/issues/81482 。当前保持 open，等待 upstream resolution 后同步复验。
- 2026-12-20 本轮产品收口：2026-12-20 公网实际 GET /tour/list/、/tour/welcome/1/、/tour/does-not-exist-20260916 均为 404 且无 canonical；/tour/welcome/1 返回 200 和 exact canonical。本轮 current Resolver 与上一 sealed Tour handler 隔离组合验证同样成立，/tour/list 与 /tour/ 也为 200 + exact canonical。与原错误直接对应，核销。证据：隔离目录 product/routing.json、public-host-results.jsonl。

### DI-20260916-003：mobile support copy toast 未按 visual viewport 水平居中

- ID：`DI-20260916-003`
- 发现日期：`2026-09-16`
- 发现阶段/场景：全量 browser regression；唯一失败为 `TestHomepageSupportCopyAndResponsiveLayoutInBrowser/ja-JP-mobile`。当时 working tree 与 clean HEAD 均以相同 evidence 失败，确认问题不是当日 Header 新改动引入。
- 问题描述：在 mobile `visualViewport` fixture 下，support copy toast 仍按 layout viewport 的 50% 定位，水平中心约为 242.5px；但 `visualViewport.offsetLeft=0`、`width=375`，其水平中心应为 187.5px，导致测试失败。
- 暂缓原因：维护者于 2026-09-16 明确决定本轮暂不处理，留到 2026-09-17 实施共享修复，不增加 ja-JP 特例。
- 当前状态：`resolved`
- 后续处理/核销证据：2026-09-17 已完成共享修复：`_content/tour/static/js/support.js` 将 `visualViewport` 的 offset/size 同步至 CSS variables，并监听 `resize` 和 `scroll`；`_content/tour/static/css/app.css` 的 mobile toast 改用这些变量；`internal/tour/support_test.go` 将旧的“禁止 visualViewport compensation”静态断言更新为正向约束。验证结果：精确的 `ja-JP-mobile` subtest PASS；`GO_TOUR_RUN_BROWSER_TESTS=1 go test ./internal/tour -count=1` PASS（56.538s）；`go test ./...` PASS；`node --check _content/tour/static/js/support.js` PASS；`git diff --check` PASS。据此核销为 resolved。

### DI-20260919-001：A Tour of Go 的 PageUp/PageDown 导航依赖焦点位于课程容器

- ID：`DI-20260919-001`
- 发现日期：`2026-09-19`
- 发现阶段/场景：ar 首次 Production 前的 Preview HUMAN 验收结束后，为确认共享 RTL 修改是否影响既有 LTR locale，使用 fr-FR 做真实 LTR 回归时进一步比较 PageUp/PageDown 导航体验；随后在当前官方 `https://go.dev/tour/welcome/1` 上独立复现。
- 问题描述：A Tour of Go 的 PageUp/PageDown 导航事件当前绑定在 `#editor-container` 上。当焦点位于 CodeMirror editor 或课程区域内时，PageDown 可正常从 `/tour/welcome/1` 导航至 `/tour/welcome/2`；当焦点移动到 `#editor-container` 外的可聚焦 Header 控件时，例如官方站点的 `Toggle theme` 按钮或 `A Tour of Go` Logo，PageDown 不再发生导航，PageUp 存在同类行为。fr-FR 与 ar 在相同课程焦点状态下的连续 PageDown 压力测试均稳定通过，因此该现象不是 RTL 或 Arabic 特有回归，而是当前 upstream Tour 的通用焦点依赖。
- 暂缓原因：维护者明确决定本轮不为该 upstream 通用 UX 问题维护 fork-specific `directives.js` 修复，先等待 Go upstream 调查和处理；已提交 `golang/go#81596`。Arabic first-production 不因此阻塞。待 upstream 修复后按正式 upstream-sync 流程同步并重新验证；若长期未处理且实际用户影响需要本地解决，再评估最小 shared fix。
- 当前状态：`open`
- 后续处理/核销证据：上游跟踪：https://github.com/golang/go/issues/81596 。2026-09-19 对当前官方 `go.dev/tour/welcome/1` 的实测结果为：CodeMirror textarea 获得焦点时 PageDown 可从 `/tour/welcome/1` 导航到 `/tour/welcome/2`；`Toggle theme` 按钮或 `A Tour of Go` Logo 获得焦点时，PageDown 后 route 保持 `/tour/welcome/1`。当前保持 open，等待 upstream resolution 后同步复验。
- 2026-12-20 本轮产品收口：本轮真实 Chrome：header summary focus 后 PageDown 留在 /tour/welcome/1；editor-container focus 后 PageDown 到 /tour/welcome/2，PageUp 返回 /tour/welcome/1。现行焦点约束仍适用，核心课程按钮/键盘路径可用。维持现有 upstream 行为，等待上游或实际高影响需求，无 fork 特例。证据：product/browser.json。

### DI-20260919-002：hi-IN IndexNow closeout 受维护者本机 Mihomo DNS 状态影响

- ID：`DI-20260919-002`
- 发现日期：`2026-09-19`
- 发现阶段/场景：hi-IN 首次 Production 已完成 machine/browser acceptance、first-production finalize 并进入 `production_state=live` 后执行 Search-engine closeout；Google Search Console 与 Bing Webmaster Tools sitemap submission 已完成，随后运行 `scripts/indexnow-closeout.sh --locale hi-IN`。
- 问题描述：hi-IN IndexNow 首次执行已完成本地 key 生成与 Aliyun `PROVISIONING PASS`，但正式 Go bootstrap 在从维护者本机验证公网 root key 时以 `EOF` 失败；随后本机对 `https://hi-go-dev.shuijingwanwq.com/`、`/sitemap.xml` 和 `/<key>.txt` 的只读 curl 均返回 `curl (35) Send failure: Broken pipe` / HTTP `000`。同机对照中，`th-go-dev.shuijingwanwq.com` 在相同 Clash Verge Rev / Mihomo TUN 环境下可通过 fake-IP 正常完成 TLS 1.3 与 HTTP 200，而 `hi-go-dev.shuijingwanwq.com` 的 Mihomo service log 持续记录 `dns resolve failed: couldn't find ip`。与此同时，zgocloud 对 hi-IN 正式 hostname 可解析到 Cloudflare 公网地址并返回 HTTP 200，且该站此前正式 Production machine acceptance（含 sitemap 105/105）与 browser acceptance 均已 PASS，因此当前 evidence 不支持将问题归因于 hi-IN Production deployment 本身。
- 暂缓原因：维护者明确决定本轮不调整 Clash、本机 DNS/代理环境，也不修改现有 IndexNow/Production 部署方案；IndexNow 属于 first-production finalize 后的非阻塞 Search-engine closeout，Google 与 Bing 已完成，hi-IN 已正式 live，因此不为该问题阻塞上线或扩大实现 scope。
- 当前状态：`resolved`
- 后续处理/核销证据：2026-09-19 稍后重新运行 `scripts/indexnow-closeout.sh --locale hi-IN`。现有 locale-specific key 被正确复用，Aliyun provisioning 幂等通过；第一次重试仅返回正式允许的 IndexNow probe `HTTP 202` pending，未执行 bulk submission。随后再次运行同一正式入口，继续复用同一 key，输出 `IndexNow bootstrap: PASS (locale=hi-IN sitemap_urls=105 submitted_urls=105)` 与 `IndexNow closeout: PASS (locale=hi-IN)`。期间未修改 Clash/Mihomo、本机 DNS/代理环境、IndexNow network-runner 或 Production 部署方案，也未重新生成 key；因此此前问题按正式重试路径自行恢复，hi-IN Search-engine closeout 已完整完成，据此核销为 resolved。

### DI-20260921-001：桌面语言下拉中较长语言名称会换行

- ID：`DI-20260921-001`
- 发现日期：`2026-09-21`
- 发现阶段/场景：cs-CZ 首次 production 前的 preview visual HUMAN gate；维护者在真实桌面浏览器打开语言下拉列表时观察到 `Brazilian Portuguese — Português (Brasil)` 在当前菜单宽度下换为两行，同次 360 px mobile 检查中该条目保持一行。
- 问题描述：桌面语言选择器对较长语言名称允许换行，导致单个条目高度增加、列表视觉节奏不一致。当前 evidence 未显示文字截断、元素重叠、横向溢出或交互失效；正式 `scripts/verify-preview-browser.py http://127.0.0.1:41867/ cs-CZ` 同次输出 `PREVIEW SURFACE ACCEPTANCE: PASS`。该现象更适合作为共享 dropdown 宽度/换行策略的后续 UI polish 处理，具体实现方案待后续确认。
- 暂缓原因：维护者于 2026-09-21 明确决定当前可以暂缓修复，不阻塞 cs-CZ 上线；后续统一评估共享语言下拉的单行展示、可用宽度与响应式行为，不增加 cs-CZ 局部特例。
- 当前状态：`open`
- 后续处理/核销证据：原始 preview/HUMAN gate 记录见 `data/locale-surface-reviews/cs-CZ/20260921-stage-a-002.md`。2026-09-22 已决定通过现有共享 `app.css` 修复：已上线非中文站点的既有 production HTML 使用固定 shared-assets URL，待 shared-assets 正式更新后无需重新 publish 或 deploy locale；`zh-CN` 使用同源静态资源，本轮作为已确认例外暂不升级，待下次正常上游同步和部署时获得修复。本地 `TestTourHeaderTitlesAreCenteredOnDesktopAndFitCommonMobileViewports` targeted browser regression PASS，`git diff --check` PASS；shared-assets 正式部署及实际验收尚未完成，当前保持 open。
- 2026-12-20 本轮产品收口：本轮核实现行 shared_chrome.css 的单行 label、内容宽度、viewport 限制和内部滚动。实际 Chrome Home/Tour 的 1280px/375px 共四组 Brazilian Portuguese — Português (Brasil) 均一行、页面横向 overflow=0，菜单打开正常；窄屏长项可在菜单内横向滚动。zh-CN 继续 same-origin，随新 sealed Release 获得共享样式；待正式 Preview/HUMAN 及发布确认后核销。
- 2026-12-24 发布进展：zh-CN 正式 Release 已封存上述共享样式，并包含 `e1492d14` 的 Tour 深色语言菜单配色修复。该版本的定向 Preview 覆盖桌面及移动端，正式 Production Browser PASS。原发现范围 cs-CZ 的当前线上长名称显示仍缺对应复验，保持 `open`。

### DI-20260926-001：es-419 IndexNow 本地 locale 校验与后续公网密钥验证失败

- ID：`DI-20260926-001`
- 发现日期：`2026-09-26`
- 发现阶段/场景：es-419 完成 Stage A、Preview、首次 Production 验收及正式 `first-production finalize`，`production_state=live`；Google、Bing Sitemap 已由维护者提交。首次运行 `scripts/indexnow-closeout.sh --locale es-419` 因本地 locale 校验失败。2026-09-27 使用正式支持的 `--key-file` 显式密钥路径再次执行，进入后续公网验证阶段。
- 问题描述：首次命令返回 `indexnow closeout: FAILED: invalid locale for IndexNow local key store`。`scripts/indexnow-closeout.py` 的 `LOCALE_PATTERN` 只允许纯语言或两位大写字母地区代码，本地默认 key-store 因而不接受数字地区代码 `419`。2026-09-27 维护者在仓库外的 `go-tour-indexnow/es-419/` 建立有效密钥，使用 `scripts/indexnow-closeout.sh --locale es-419 --key-file <现有受保护密钥路径>` 绕过默认 key-store 命名限制，输出 `PROVISIONING PASS`，但正式 Go bootstrap 请求公网 `https://es-419-go-dev.shuijingwanwq.com/<key>.txt` 时返回 `EOF`，最终为 `indexnow closeout: FAILED: formal IndexNow bootstrap failed after provisioning`。因此已确认存在两个不同失败阶段：默认本地校验不兼容，以及显式密钥路径下的公网密钥读取失败；`EOF` 的根因尚未确定，不能仅据此认定 DNS、代理、服务器或 IndexNow API 故障。尚未取得 IndexNow submission PASS。
- 暂缓原因：维护者于 2026-09-27 明确决定暂时放弃重试，不调整本地代理/DNS、不修改脚本、不重复部署；现有密钥和已成功的服务端 provisioning 保留。es-419 正式 `live`，Google、Bing Sitemap 已提交；IndexNow 属于非阻塞 Search-engine closeout，不影响现有 Production gate。
- 当前状态：`resolved`
- 后续处理/核销证据：2026-09-27 实际命令输出为 `PROVISIONING PASS` → `verify public IndexNow key: Get "https://es-419-go-dev.shuijingwanwq.com/<key>.txt": EOF` → `FAILED`；未发生成功提交。2026-09-28 维护者使用正式支持的显式 `--key-file /home/wangqiang/.local/share/go-tour-indexnow/es-419/d626992dae0956fb9caae5fcc2aa197654f727cc2c47eed9369932098fdc193f.txt` 再次执行，输出 `PROVISIONING PASS`；homepage probe 第一次返回 HTTP `202`，按正式 1 秒 backoff 重试后恢复，随后得到 `IndexNow bootstrap: PASS (locale=es-419 sitemap_urls=105 submitted_urls=105)` 与 `IndexNow closeout: PASS (locale=es-419)`。因此 es-419 的 IndexNow Search-engine closeout 已完成，公网密钥读取与 submission failure 已恢复；但普通入口 `scripts/indexnow-closeout.sh --locale es-419` 仍会因 `LOCALE_PATTERN = ^[a-z]{2,3}(?:-[A-Z]{2})?$` 拒绝数字地区码 `419`，默认 local key-store 兼容性缺陷仍真实存在。2026-09-29 已将本地 locale 校验扩展为同时接受两位大写字母地区码与三位数字地区码（`^[a-z]{2,3}(?:-(?:[A-Z]{2}|[0-9]{3}))?$`），并新增针对 `es-419` 的生成/复用回归测试及 malformed locale 拒绝测试；`python3 scripts/indexnow-closeout-test.py` 14/14 PASS，`git diff --check` PASS。随后对维护者现有默认受保护 key-store 做只读等价验证路径：`default_key_file("es-419")` 返回 `reused`，目录唯一 entry，目录 mode `0700`、key file mode `0600`，未生成新 key、未执行远端 provisioning 或 IndexNow submission。因此默认 key-store 数字地区码兼容性缺陷已修复，本条目核销。

### DI-20260927-001：gu-IN IndexNow 公网密钥验证连续 EOF

- ID：`DI-20260927-001`
- 发现日期：`2026-09-27`
- 发现阶段/场景：gu-IN 已完成首次 Production 验收与 finalization，`production_state=live`；当前登记不重新核实各平台 Sitemap 提交状态。首次 IndexNow closeout 的公网密钥请求曾遇到 `EOF`；2026-09-27 明确重跑 `scripts/indexnow-closeout.sh --locale gu-IN` 再次复现。
- 问题描述：本次正式脚本输出 `IndexNow local key: reused` 和 `PROVISIONING PASS`，随后 Go bootstrap 对 `https://gu-go-dev.shuijingwanwq.com/<key>.txt` 的公网密钥 GET 返回 `EOF`，最终为 `indexnow closeout: FAILED: formal IndexNow bootstrap failed after provisioning`。密钥已复用，服务端 provisioning 已成功，但未取得公网密钥验证或 IndexNow submission PASS。重复 `EOF` 是真实结果，其根因尚未确定；不能仅据此判定为 DNS/代理、Nginx、CDN 或 IndexNow API 故障。
- 暂缓原因：维护者于 2026-09-27 明确决定暂时放弃，不继续重试或排查，不重新生成密钥、不重复修改服务器配置。gu-IN 仍为正式 `live`；IndexNow closeout 不属于 Production gate，原有 Sitemap 提交状态不因本次失败改变。
- 当前状态：`resolved`
- 后续处理/核销证据：2026-09-27 实际重试的终态为 `IndexNow local key: reused` → `PROVISIONING PASS` → `verify public IndexNow key: Get "https://gu-go-dev.shuijingwanwq.com/<key>.txt": EOF` → `FAILED`。仅在维护者明确恢复时，先只读核对现有密钥对应的公网 URL、实际 HTTP/TLS/DNS 路径及 Production 公网验收结果，再依据实证决定是否使用现有正式 retry/恢复路径；mutation 状态不明确时不得盲目重复 provisioning 或生成新 key。后续维护者使用现有正式入口恢复，输出 `IndexNow local key: reused` 与 `PROVISIONING PASS`；probe 第一次返回 HTTP `202`，按正式 1 秒 backoff 使用同一 key 与 payload 重试后恢复，随后输出 `IndexNow bootstrap: PASS (locale=gu-IN sitemap_urls=105 submitted_urls=105)` 与 `IndexNow closeout: PASS (locale=gu-IN)`。因此按 gu-IN 自身成功 evidence 核销为 resolved。

### DI-20260927-002：da-DK IndexNow 公网密钥验证 EOF，closeout 暂缓

- ID：`DI-20260927-002`
- 发现日期：`2026-09-27`
- 发现阶段/场景：da-DK 已完成 `qc-002` 122/122 A、首次 Surface Review `20260927-da-DK-stage-a-001` A gate、Preview 自动与人工验收、Production machine/browser acceptance 及 `first-production finalize`，正式 `production_state=live`。维护者确认站点地图已提交，随后执行 `scripts/indexnow-closeout.sh --locale da-DK`。
- 问题描述：本次 IndexNow 首次执行输出 `IndexNow local key: generated` 和 `PROVISIONING PASS`，表明 locale-specific 密钥已生成、服务端 provisioning 已通过。随后 Go bootstrap 对 `https://da-go-dev.shuijingwanwq.com/<key>.txt` 的公网 HTTPS GET 返回 `EOF`，以 `indexnow closeout: FAILED: formal IndexNow bootstrap failed after provisioning` 结束（exit status 1）。公网密钥验证未通过，没有取得 IndexNow submission PASS；单凭本次 `EOF` 不足以认定是维护者本机 DNS/代理、Cloudflare、源站或 IndexNow API 故障。此前正式 Production 公网与浏览器验收均已 PASS，本次 closeout 失败不改写这些历史验收。
- 暂缓原因：维护者于 2026-09-27 明确要求先记录 IndexNow 提交失败，暂不继续重试或排查；保留已生成的现有密钥与成功的 provisioning，不重新生成密钥、不重复部署或修改 production 配置。da-DK 保持 `live`，站点地图已由维护者提交；IndexNow 是非阻塞的上线后 Search-engine closeout。
- 当前状态：`resolved`
- 后续处理/核销证据：2026-09-27 命令 `scripts/indexnow-closeout.sh --locale da-DK` 的实际终态为 `IndexNow local key: generated` → `PROVISIONING PASS` → `verify public IndexNow key: Get "https://da-go-dev.shuijingwanwq.com/<key>.txt": EOF` → `indexnow closeout: FAILED: formal IndexNow bootstrap failed after provisioning`。2026-09-28 维护者按正式入口再次执行同一命令，现有 key 被正确复用，输出 `IndexNow local key: reused` 与 `PROVISIONING PASS`；homepage probe 首次返回 HTTP `202`，按正式 1 秒 backoff 重试后恢复，随后输出 `IndexNow bootstrap: PASS (locale=da-DK sitemap_urls=105 submitted_urls=105)` 与 `IndexNow closeout: PASS (locale=da-DK)`。期间未重新生成 key、未修改 Production 配置，也未绕过正式 bounded retry，因此按 da-DK 自身成功 evidence 核销为 resolved。

### DI-20260928-001：sk-SK IndexNow probe 连续 HTTP 202，closeout 暂缓

- ID：`DI-20260928-001`
- 发现日期：`2026-09-28`
- 发现阶段/场景：sk-SK 已完成 `qc-002` 122/122 A、Locale Surface Review `20260928-sk-SK-stage-a-002` PASS、Preview 自动与人工验收、首次 Production machine/browser acceptance 及正式 `first-production finalize`，`production_state=live`；维护者确认 Google Search Console 与 Bing Webmaster Tools 的站点地图已提交。随后执行 `scripts/indexnow-closeout.sh --locale sk-SK`，并在首次失败后再次运行同一正式入口。
- 问题描述：首次执行输出 `IndexNow local key: generated` 和 `PROVISIONING PASS`，随后 homepage probe 连续三次返回 HTTP `202`（attempt 1/3、2/3 后按正式 1s/2s backoff 重试，第三次仍为 202），最终为 `IndexNow probe remained pending (HTTP 202) after 3 attempts`，以 `indexnow closeout: FAILED: formal IndexNow bootstrap failed after provisioning` 结束。第二次执行正确输出 `IndexNow local key: reused` 与 `PROVISIONING PASS`，仍以完全相同的三次 HTTP `202` pending 结果结束。两次运行都没有取得 probe HTTP 200，因此按正式 contract 均未进入 bulk submission；现有 key 已保留并被正确复用，服务端 provisioning 已成功。当前 evidence 只证明 IndexNow API probe 持续处于 pending，不能据此认定为密钥、Nginx/CDN、DNS、维护者网络或 Production deployment 故障。
- 暂缓原因：维护者于 2026-09-28 明确要求记录并暂缓处理，不继续立即重复 probe 或扩大调查；保留现有 locale-specific key 与已成功的 provisioning，不重新生成密钥、不重复修改 production 配置。sk-SK 保持正式 `live`，Google/Bing Sitemap 已提交；IndexNow 是 first-production finalize 之后的非阻塞 Search-engine closeout，不影响既有 Production、Surface Review 或 sitemap submission 结论。
- 当前状态：`resolved`
- 后续处理/核销证据：2026-09-28 前两次正式命令 `scripts/indexnow-closeout.sh --locale sk-SK` 的实际终态分别为 `IndexNow local key: generated` / `reused` → `PROVISIONING PASS` → probe HTTP `202` 按 1s/2s bounded retry 共 3 attempts → `IndexNow probe remained pending (HTTP 202) after 3 attempts` → `indexnow closeout: FAILED: formal IndexNow bootstrap failed after provisioning`，两次均未执行 bulk submission。稍后维护者再次运行同一正式入口，继续输出 `IndexNow local key: reused` 与 `PROVISIONING PASS`；probe 第一次仍返回 HTTP `202`，按正式 1 秒 backoff 重试后恢复，随后输出 `IndexNow bootstrap: PASS (locale=sk-SK sitemap_urls=105 submitted_urls=105)` 与 `IndexNow closeout: PASS (locale=sk-SK)`。期间未重新生成 key、未修改 Production 配置，也未绕过正式 bounded retry，因此按 sk-SK 自身成功 evidence 核销为 resolved。
### DI-20260928-002：ChatGPT TranslationUnit 重试未优先恢复可验证的部分生成成果

- ID：`DI-20260928-002`
- 发现日期：`2026-09-28`
- 发现阶段/场景：sl-SI 首次 TranslationUnit Generation 的 `chatgpt-sl-SI-001` 60 Page batch。首次 ChatGPT invocation 运行约二十多分钟后发生产品/消息流错误，维护者触发重试；重试输出显示重新按正式 Bundle 的全部 60 个 protected inputs 生成，而不是先恢复上一轮已经落地的部分成果。
- 问题描述：故障后正式 batch 仍为 60 Page、`status.tsv` 仍显示 122 pending，标准 hidden staging `/tmp/.go-tour-i18n-generation/sl-SI/chatgpt-sl-SI-001/` 为空；但 `/tmp/sl-SI-chatgpt-sl-SI-001-staging.tar.gz` 与对应 `.b64` 保留了上一轮中断的 transport artifact。容器整体因截断而失败（gzip `unexpected end of file`、base64 `invalid input`），但从 tar 中仍可确定性恢复 53/60 个完整成员，缺失仅 `moretypes-18.article` 至 `moretypes-24.article`。对这 53 个恢复文件的实际检查结果为：exact member subset 无 extra、非空、UTF-8 PASS、single-LF PASS，且与正式 `chatgpt-sl-SI-001` manifest inputs 对比的 protected-token multiset 53/53 PASS。现有 ChatGPT Generation retry/recovery 路径没有在重新生成前自动扫描并复用这类“容器整体损坏但完整成员仍可验证”的 partial transport/staging 成果，因此已完成且可证明可信的 TranslationUnit 会被重复生成。该问题不改变 formal import/process/automatic validation/QC gate；恢复结果在补齐完整 batch 后仍必须走现有 exact-set、import、process 与 validation。
- 暂缓原因：维护者明确决定先完成并提交本轮 5 门语言（塞尔维亚语、斯洛伐克语、克罗地亚语、斯洛文尼亚语、立陶宛语），之后再统一优化 Generation recovery；当前不在进行中的 locale lifecycle 中插入 tooling/schema 变更。后续优化应优先解决 retry 前的 recovery preflight，而不是通过固定小批 checkpoint 增加 RDC calls。
- 当前状态：`resolved`
- 后续处理/核销证据：2026-09-29 在 5 门语言完成提交后新增 provider-neutral `generation-bundle recover`。命令先重验 CURRENT Generation Bundle、pending/provenance 与 formal batch state，再从可重复 `--source` 指定的 partial staging、单文件或 interrupted tar/tar.gz 中逐 Unit 读取候选；只有 filename 绑定正确且通过 UTF-8/no-BOM/single-LF、protected restore、glossary 与 machine candidate 检查的完整字节才写入一个新的非正式 recovery staging。损坏 archive 的 tail/integrity error 保留为 issue，但错误前完整且可独立验证的成员继续复用；同一 output 出现不同有效字节时 fail closed。命令明确返回 recovered/missing scope，Generation 只补生成 `missing` Unit，补齐 exact set 后仍走既有 import → process/retry → automatic validation，不新增 provenance/schema。新增 `TestGenerationRecoveryRecovers53Of60FromInterruptedTarGzip` 精确覆盖 60 Unit 中恢复 53、只补 7 后正常完成 60/60 import；另有多 source + invalid candidate、stale bundle fail-closed 回归测试。历史 sl-SI batch 已完成正式 import/QC/Production，因此没有为“验证恢复”倒退或重放该 live batch；原 `/tmp/sl-SI-chatgpt-sl-SI-001-staging.tar.gz` 的 53/60 历史实证继续作为本修复来源。targeted tests 与 `git diff --check` 均 PASS 后核销。

### DI-20260929-001：sl-SI IndexNow 公网密钥验证 EOF，closeout 暂缓

- ID：`DI-20260929-001`
- 发现日期：`2026-09-29`
- 发现阶段/场景：sl-SI 已完成 `qc-004` 122/122 A、Locale Surface Review `20260929-sl-SI-stage-a-002` PASS、Preview 自动与人工验收、首次 Production machine/browser acceptance 及正式 `first-production finalize`，`production_state=live`；维护者确认站点地图已经提交。随后执行 `scripts/indexnow-closeout.sh --locale sl-SI`。
- 问题描述：本次 IndexNow 首次执行输出 `IndexNow local key: generated` 和 `PROVISIONING PASS`，表明 locale-specific key 已生成且服务端 provisioning 已成功。随后正式 Go bootstrap 对 `https://sl-go-dev.shuijingwanwq.com/<key>.txt` 的公网 HTTPS GET 返回 `EOF`，命令以 `indexnow closeout: FAILED: formal IndexNow bootstrap failed after provisioning` 结束（exit status 1）。因此尚未取得公网密钥验证或 IndexNow submission PASS。当前 evidence 只证明 public key verification 阶段发生 EOF，不能据此进一步判定维护者本机网络、DNS/代理、Cloudflare、Nginx/源站或 IndexNow API 为根因；此前 sl-SI 正式 Production machine/browser acceptance 均已 PASS，本次失败不改写这些验收结果。
- 暂缓原因：维护者于 2026-09-29 明确要求先记录失败，暂不继续重试或排查；保留现有 locale-specific key 与已成功的 provisioning，不重新生成 key、不重复修改 Production 配置。sl-SI 保持正式 `live`，站点地图已提交；IndexNow 属于 first-production finalize 之后的非阻塞 Search-engine closeout，不影响既有 Production、Surface Review 或 sitemap submission 结论。
- 当前状态：`resolved`
- 后续处理/核销证据：2026-09-29 实际命令 `scripts/indexnow-closeout.sh --locale sl-SI` 的终态为 `IndexNow local key: generated` → `PROVISIONING PASS` → `verify public IndexNow key: Get "https://sl-go-dev.shuijingwanwq.com/<key>.txt": EOF` → `indexnow closeout: FAILED: formal IndexNow bootstrap failed after provisioning`。后续维护者使用现有正式入口恢复，输出 `IndexNow local key: reused` 与 `PROVISIONING PASS`；probe 第一次返回 HTTP `202`，按正式 1 秒 backoff 使用同一 key 与 payload 重试后恢复，随后输出 `IndexNow bootstrap: PASS (locale=sl-SI sitemap_urls=105 submitted_urls=105)` 与 `IndexNow closeout: PASS (locale=sl-SI)`。因此按 sl-SI 自身成功 evidence 核销为 resolved。

### DI-20260929-002：et-EE IndexNow 公网密钥验证连续 EOF，closeout 暂缓

- ID：`DI-20260929-002`
- 发现日期：`2026-09-29`
- 发现阶段/场景：et-EE 已完成 Locale Surface Review `20260929-et-EE-stage-a-002` PASS、Preview 自动与人工验收、首次 Production machine/browser acceptance 及正式 `first-production finalize`，`production_state=live`。随后执行 `scripts/indexnow-closeout.sh --locale et-EE`，首次失败后又按同一正式入口重试一次。
- 问题描述：第一次执行输出 `IndexNow local key: generated` 与 `PROVISIONING PASS`，随后正式 Go bootstrap 对 `https://et-go-dev.shuijingwanwq.com/<key>.txt` 的公网 HTTPS GET 返回 `EOF`，以 `indexnow closeout: FAILED: formal IndexNow bootstrap failed after provisioning` 结束（exit status 1）。第二次执行正确复用同一 locale-specific key，输出 `IndexNow local key: reused` 与 `PROVISIONING PASS`，但对同一公网 key URL 的验证再次返回 `EOF`，终态相同。两次均未取得 public key verification 或 IndexNow submission PASS。当前 evidence 只证明公网密钥验证阶段连续发生 EOF，不能据此进一步判定维护者本机网络、DNS/代理、Cloudflare、Nginx/源站或 IndexNow API 为根因；此前 et-EE 正式 Production machine/browser acceptance 均已 PASS，本次 closeout 失败不改写这些验收结果。
- 暂缓原因：维护者于 2026-09-29 明确要求暂时停止 IndexNow 提交并先记录问题，不继续立即重试或扩大排查；保留现有 locale-specific key 与已成功的 provisioning，不重新生成 key、不重复修改 Production 配置。et-EE 保持正式 `live`；IndexNow 属于 first-production finalize 之后的非阻塞 Search-engine closeout，不影响既有 Production、Surface Review 或其他已经完成的上线 gate。
- 当前状态：`resolved`
- 后续处理/核销证据：2026-09-29 两次正式命令 `scripts/indexnow-closeout.sh --locale et-EE` 的终态分别为 `IndexNow local key: generated` / `reused` → `PROVISIONING PASS` → public key verification `EOF` → `FAILED`；后续两次恢复尝试均正确复用同一 key，但 probe 连续三次 HTTP `202` pending 后仍失败。2026-10-06 维护者再次使用同一正式入口与现有 key 恢复，输出 `IndexNow local key: reused` → `PROVISIONING PASS` → probe 首次 HTTP `202` 后按正式 bounded policy 复用同一 key/payload 重试 → `IndexNow bootstrap: PASS (locale=et-EE sitemap_urls=105 submitted_urls=105)` → `IndexNow closeout: PASS (locale=et-EE)`。期间未重新生成 key、未修改 Production 配置，据此核销为 resolved。

### DI-20260929-003：lv-LV IndexNow 公网密钥验证连续 EOF，closeout 暂缓

- ID：`DI-20260929-003`
- 发现日期：`2026-09-29`
- 发现阶段/场景：lv-LV 已完成 Locale Surface Review `20260929-initial-surface` PASS、首次 Production machine/browser acceptance 及正式 `first-production finalize`，`production_state=live`；维护者确认站点地图已经提交。随后连续两次执行 `scripts/indexnow-closeout.sh --locale lv-LV`。
- 问题描述：第一次执行输出 `IndexNow local key: generated` 与 `PROVISIONING PASS`，随后正式 Go bootstrap 对 `https://lv-go-dev.shuijingwanwq.com/892bc17d3ace7aa6da7671836a951635b40cb8a7f97e4250d4cc1b4e1d26ea3b.txt` 的公网 HTTPS GET 返回 `EOF`，以 `indexnow closeout: FAILED: formal IndexNow bootstrap failed after provisioning` 结束（exit status 1）。第二次执行正确复用同一 locale-specific key，输出 `IndexNow local key: reused` 与 `PROVISIONING PASS`，但同一公网 key URL 再次返回 `EOF`，终态相同。两次均未取得 public key verification 或 IndexNow submission PASS。当前 evidence 只证明公网密钥验证阶段连续发生 EOF，不能据此进一步判定维护者本机网络、DNS/代理、Cloudflare、Nginx/源站或 IndexNow API 为根因；此前 lv-LV 正式 Production machine/browser acceptance 均已 PASS，本次 closeout 失败不改写这些验收结果。
- 暂缓原因：维护者于 2026-09-29 明确要求先记录 IndexNow 失败，暂不继续重试或扩大排查；保留现有 locale-specific key 与已成功的 provisioning，不重新生成 key、不重复修改 Production 配置。lv-LV 保持正式 `live`，站点地图已提交；IndexNow 属于 first-production finalize 之后的非阻塞 Search-engine closeout，不影响既有 Production、Surface Review 或 sitemap submission 结论。
- 当前状态：`resolved`
- 后续处理/核销证据：2026-09-29 两次正式命令 `scripts/indexnow-closeout.sh --locale lv-LV` 的终态分别为 `IndexNow local key: generated` / `reused` → `PROVISIONING PASS` → `verify public IndexNow key: Get "https://lv-go-dev.shuijingwanwq.com/892bc17d3ace7aa6da7671836a951635b40cb8a7f97e4250d4cc1b4e1d26ea3b.txt": EOF` → `indexnow closeout: FAILED: formal IndexNow bootstrap failed after provisioning`。后续维护者使用现有正式入口恢复，输出 `IndexNow local key: reused` 与 `PROVISIONING PASS`，随后输出 `IndexNow bootstrap: PASS (locale=lv-LV sitemap_urls=105 submitted_urls=105)` 与 `IndexNow closeout: PASS (locale=lv-LV)`。因此按 lv-LV 自身成功 evidence 核销为 resolved。

### DI-20261003-001：de-CH IndexNow 公网密钥验证 EOF，closeout 暂缓

- ID：`DI-20261003-001`
- 发现日期：`2026-10-03`
- 发现阶段/场景：de-CH 已完成 Locale Surface Review `20261003-de-CH-stage-a-002` PASS、Preview 自动与人工验收、首次 Production machine/browser acceptance 及正式 `first-production finalize`，当前 `production_state=live`。随后执行 `scripts/indexnow-closeout.sh --locale de-CH`；本条不重新核实 Google Search Console / Bing Webmaster Tools 的 sitemap submission 状态。
- 问题描述：本次正式命令输出 `IndexNow local key: reused` 与 `PROVISIONING PASS`，说明现有 locale-specific key 被正确复用，服务端 provisioning 已成功。随后正式 Go bootstrap 对 `https://de-ch-go-dev.shuijingwanwq.com/<key>.txt` 的公网 HTTPS GET 返回 `EOF`，命令以 `indexnow closeout: FAILED: formal IndexNow bootstrap failed after provisioning` 结束（exit status 1）。因此尚未取得 public key verification 或 IndexNow submission PASS。当前 evidence 只证明公网密钥验证阶段发生 EOF，不能据此进一步判定维护者本机网络、DNS/代理、Cloudflare、Nginx/源站或 IndexNow API 为根因；此前 de-CH 正式 Production machine/browser acceptance 均已 PASS，本次 closeout 失败不改写这些验收结果。
- 暂缓原因：维护者于 2026-10-03 明确要求先记录问题，暂不继续重试或排查；保留现有 locale-specific key 与已成功的 provisioning，不重新生成 key、不重复修改 Production 配置。de-CH 保持正式 `live`；IndexNow 属于 first-production finalize 之后的非阻塞 Search-engine closeout，不影响既有 Production、Surface Review 或其他已完成上线 gate。
- 当前状态：`resolved`
- 后续处理/核销证据：2026-10-03 正式命令 `scripts/indexnow-closeout.sh --locale de-CH` 的终态为 `IndexNow local key: reused` → `PROVISIONING PASS` → public key verification `EOF` → `FAILED`。2026-10-06 维护者再次使用同一正式入口与现有 key 恢复，输出 `IndexNow local key: reused` → `PROVISIONING PASS` → probe 首次 HTTP `202` 后按正式 bounded policy 复用同一 key/payload 重试 → `IndexNow bootstrap: PASS (locale=de-CH sitemap_urls=105 submitted_urls=105)` → `IndexNow closeout: PASS (locale=de-CH)`。期间未重新生成 key、未修改 Production 配置，据此核销为 resolved。
### DI-20261004-001：en-GB IndexNow 公网密钥验证 EOF，closeout 暂缓

- ID：`DI-20261004-001`
- 发现日期：`2026-10-04`
- 发现阶段/场景：en-GB 已完成 Locale Surface Review `20261004-en-GB-stage-a-001` PASS、Preview 自动与人工验收、首次 Production machine/browser acceptance 及正式 `first-production finalize`，当前 `production_state=live`；维护者确认 Google Search Console 与 Bing Webmaster Tools sitemap 已提交。随后执行 `scripts/indexnow-closeout.sh --locale en-GB`。
- 问题描述：本次正式命令输出 `IndexNow local key: reused` 与 `PROVISIONING PASS`，说明现有 locale-specific key 被正确复用，服务端 provisioning 已成功。随后正式 Go bootstrap 对 `https://en-gb-go-dev.shuijingwanwq.com/<key>.txt` 的公网 HTTPS GET 返回 `EOF`，命令以 `indexnow closeout: FAILED: formal IndexNow bootstrap failed after provisioning` 结束（exit status 1）。因此尚未取得 public key verification 或 IndexNow submission PASS。当前 evidence 只证明公网密钥验证阶段发生 EOF，不能据此进一步判定维护者本机网络、DNS/代理、Cloudflare、Nginx/源站或 IndexNow API 为根因；此前 en-GB 正式 Production machine/browser acceptance 均已 PASS，本次 closeout 失败不改写这些验收结果。
- 暂缓原因：维护者于 2026-10-04 明确要求先记录问题，暂时无法提交，不继续重试或排查；保留现有 locale-specific key 与已成功的 provisioning，不重新生成 key、不重复修改 Production 配置。en-GB 保持正式 `live`，Google/Bing sitemap 已提交；IndexNow 属于 first-production finalize 之后的非阻塞 Search-engine closeout，不影响既有 Production、Surface Review 或 sitemap submission 结论。
- 当前状态：`resolved`
- 后续处理/核销证据：2026-10-04 正式命令 `scripts/indexnow-closeout.sh --locale en-GB` 的终态为 `IndexNow local key: reused` → `PROVISIONING PASS` → public key verification `EOF` → `FAILED`。2026-10-06 维护者再次使用同一正式入口与现有 key 恢复，输出 `IndexNow local key: reused` → `PROVISIONING PASS` → probe 首次 HTTP `202` 后按正式 bounded policy 复用同一 key/payload 重试 → `IndexNow bootstrap: PASS (locale=en-GB sitemap_urls=105 submitted_urls=105)` → `IndexNow closeout: PASS (locale=en-GB)`。期间未重新生成 key、未修改 Production 配置，据此核销为 resolved。
### DI-20261005-001：en-AU IndexNow 公网密钥验证连续 EOF，closeout 暂缓

- ID：`DI-20261005-001`
- 发现日期：`2026-10-05`
- 发现阶段/场景：en-AU 已完成 Locale Surface Review `20261005-en-AU-stage-a-001` PASS、Preview 自动与人工验收、首次 Production machine/browser acceptance 及正式 `first-production finalize`，当前 `production_state=live`；维护者已在 Google Search Console 与 Bing Webmaster Tools 提交 `https://en-au-go-dev.shuijingwanwq.com/sitemap.xml`。随后连续三次执行 `scripts/indexnow-closeout.sh --locale en-AU`。
- 问题描述：第一次执行输出 `IndexNow local key: generated` 与 `PROVISIONING PASS`，随后正式 Go bootstrap 对 `https://en-au-go-dev.shuijingwanwq.com/<key>.txt` 的公网 HTTPS GET 返回 `EOF`，以 `indexnow closeout: FAILED: formal IndexNow bootstrap failed after provisioning` 结束（exit status 1）。第二、第三次执行均正确复用同一 locale-specific key，输出 `IndexNow local key: reused` 与 `PROVISIONING PASS`，但同一 public key verification 仍返回 `EOF`，终态相同。三次均未取得 public key verification、`IndexNow bootstrap: PASS` 或 `IndexNow closeout: PASS`。当前 evidence 只证明公网密钥验证阶段连续发生 EOF，不能据此进一步判定维护者本机网络、DNS/代理、Cloudflare、Nginx/源站或 IndexNow API 为根因；此前 en-AU 正式 Production machine/browser acceptance 均已 PASS，本次 closeout 失败不改写这些验收结果。
- 暂缓原因：维护者于 2026-10-05 明确要求将当前状态记录在仓库文档中，后续有空时再继续提交 IndexNow，不继续立即重试或扩大排查；保留现有 locale-specific key 与已成功的 provisioning，不重新生成 key、不重复修改 Production 配置。en-AU 保持正式 `live`，Google/Bing sitemap 已提交；IndexNow 属于 first-production finalize 之后的非阻塞 Search-engine closeout，不影响既有 Production、Surface Review 或 sitemap submission 结论。
- 当前状态：`resolved`
- 后续处理/核销证据：2026-10-05 三次正式命令 `scripts/indexnow-closeout.sh --locale en-AU` 的实际终态分别为 `IndexNow local key: generated` / `reused` / `reused` → `PROVISIONING PASS` → public key verification `EOF` → `FAILED`。2026-10-06 维护者再次使用同一正式入口与现有 key 恢复，输出 `IndexNow local key: reused` → `PROVISIONING PASS` → probe 首次 HTTP `202` 后按正式 bounded policy 复用同一 key/payload 重试 → `IndexNow bootstrap: PASS (locale=en-AU sitemap_urls=105 submitted_urls=105)` → `IndexNow closeout: PASS (locale=en-AU)`。期间未重新生成 key、未修改 Production 配置，据此核销为 resolved。

### DI-20261005-002：he IndexNow 公网密钥验证 EOF / connection reset，closeout 暂缓

- ID：`DI-20261005-002`
- 发现日期：`2026-10-05`
- 发现阶段/场景：Hebrew（`he`）已完成 Locale Surface Review `20261005-he-stage-a-002` PASS、Preview 自动与人工验收、首次 Production machine/browser acceptance 及正式 `first-production finalize`，当前 `production_state=live`；维护者已在 Google Search Console 与 Bing Webmaster Tools 提交 `https://he-go-dev.shuijingwanwq.com/sitemap.xml`。随后连续两次执行 `scripts/indexnow-closeout.sh --locale he`。
- 问题描述：第一次执行输出 `IndexNow local key: generated` 与 `PROVISIONING PASS`，随后正式 Go bootstrap 在 public key verification 阶段对 Hebrew production hostname 的 key URL 返回 `EOF`，以 `indexnow closeout: FAILED: formal IndexNow bootstrap failed after provisioning` 结束（exit status 1）。第二次执行正确复用同一 locale-specific key，输出 `IndexNow local key: reused` 与 `PROVISIONING PASS`，随后同一 public key verification 返回 `read: connection reset by peer`，终态相同。两次均未取得 public key verification、`IndexNow bootstrap: PASS` 或 `IndexNow closeout: PASS`。当前 evidence 只证明公网密钥验证阶段发生两种 transport failure，不能据此进一步判定维护者本机网络、DNS/代理、Cloudflare、Nginx/源站或 IndexNow API 为根因；此前 Hebrew 正式 Production machine/browser acceptance 均已 PASS，本次 closeout 失败不改写这些验收结果。
- 暂缓原因：维护者于 2026-10-05 明确决定当前先记录状态，后续再提交 IndexNow，不继续立即重试或扩大排查；保留现有 locale-specific key 与已成功的 provisioning，不重新生成 key、不重复修改 Production 配置。Hebrew 保持正式 `live`，Google/Bing sitemap 已提交；IndexNow 属于 first-production finalize 之后的非阻塞 Search-engine closeout，不影响既有 Production、Surface Review 或 sitemap submission 结论。
- 当前状态：`resolved`
- 后续处理/核销证据：2026-10-05 两次正式命令 `scripts/indexnow-closeout.sh --locale he` 的实际终态分别为 `IndexNow local key: generated` / `reused` → `PROVISIONING PASS` → public key verification `EOF` / `read: connection reset by peer` → `indexnow closeout: FAILED: formal IndexNow bootstrap failed after provisioning`。2026-10-06 第一次恢复仍复用同一 key，并在 public key verification 再次返回 `EOF`。随后维护者再次使用同一正式入口与现有 key 执行，输出 `IndexNow local key: reused` → `PROVISIONING PASS` → probe 首次 HTTP `202` 后按正式 bounded policy 复用同一 key/payload 重试 → `IndexNow bootstrap: PASS (locale=he sitemap_urls=105 submitted_urls=105)` → `IndexNow closeout: PASS (locale=he)`。期间未重新生成 key、未修改 Production 配置，据此核销为 resolved。


### DI-20261019-001：zh-CN Site Homepage Preview 图片断言失败

- ID：`DI-20261019-001`
- 发现日期：`2026-10-19`
- 发现阶段/场景：`site-v2-playground-ui-bootstrap-correctness` 完成 19 个 targeted tests 后，对新完整 zh-CN Preview 执行 `scripts/verify-preview-browser.py http://127.0.0.1:42097/ zh-CN`。
- 问题描述：首次完整验收在 `stage=browser check=rendered/interaction`、Homepage `/`、desktop viewport `1280` 处返回 `Site content/assets/overflow`；实际 `width=1265`、`overflow=0`、`anchors=True`、`images=False`，终态 FAILED。相同页面已输出“程序已退出.”，原缺失 UI bootstrap 的 TypeError 不再出现。首次 evidence 只证明 main 图片断言为 false，尚未定位具体图片或原因；当时未据此判定翻译、资源、加载时序或 verifier 有错。
- 暂缓原因：用户明确要求本轮仅修复共享 Playground UI bootstrap，若完整验收出现另一独立 blocker，则停止并保留 Preview/logs；不扩展到图片问题，不改语言 artifacts、Surface、activation 或 Production。
- 当前状态：`resolved`
- 原始证据：Preview `http://127.0.0.1:42097/`，监听 PID `592566`；完整失败日志 `/tmp/go-tour-playground-bootstrap-acceptance.log`，bootstrap HTTP proof `/tmp/go-tour-playground-bootstrap-http.json`。
- 2026-10-19 图片诊断与修复：逐项采集全部 33 张 `main img` 的 URL、loading、完成状态、自然尺寸、视口位置与 Network 事件；唯一未加载者为 `/images/gophers/biplane.svg`，`loading=lazy`，top=2598、viewport height=800，`complete=false`、自然尺寸 0×0、`currentSrc` 为空且没有请求。滚入视口后请求 HTTP 200，`complete=true`、自然尺寸 190×150，33 张图片全部加载成功，无 `Network.loadingFailed`。根因为 verifier 在触发屏外 lazy 加载前就要求所有图片已加载，非资源交付或翻译缺陷。完整逐图与网络证据：`/tmp/go-tour-homepage-image-diagnosis.json`。
- 修复与 targeted tests：仅调整 `scripts/verify-preview-browser.py`，将未完成图片滚入视口并有界等待，检查 currentSrc 与非零自然宽高，恢复原滚动位置，继续检查所有网络事件；保留 source-bound assets、links 和布局断言。`PreviewImageAcceptanceTest` 的 4 个测试及 7 个直接相关既有测试共 11 PASS；真实 Chrome 用桌面 1280×800、手机 375×812 验证 eager/lazy 成功，以及观察后 404、HTTP 200 无效图片字节、连接失败仍 FAIL。既有 targeted tests 同时覆盖缺图、显式链接丢失、runtime/network 异常、pending resource、双视口与 mobile overflow。
- 后续处理/核销证据：本轮未改变 Go handler、运行时、HTML 或资源字节，因此复用原 Preview `http://127.0.0.1:42097/`。完整命令 `python3 scripts/verify-preview-browser.py http://127.0.0.1:42097/ zh-CN` 已通过 Homepage 桌面和手机分支，随后在 `/learn/` 的 `setDownloadLinks` 遇到独立 TypeError（见 `DI-20261019-002`），完整日志 `/tmp/go-tour-homepage-image-acceptance.log`。按本轮要求，完整 Preview 未 PASS 前不得核销，故仍为 open；保留 Preview，不继续处理独立 blocker。
- 2026-10-19 后续验收：下载 DOM adapter 修复后，新完整 Preview `http://127.0.0.1:45417/` 再次通过 Homepage 分支，随后在 `/learn/` 的 verifier 导航点击表达式遇到独立异常（`DI-20261019-003`），完整日志 `/tmp/go-tour-download-dom-acceptance.log`。整体 Preview 仍未 PASS，继续保持 open。
- 2026-10-19 Learn anchor verifier 修复后再次执行完整验收，在 `/learn/` 遇到 `jumplinks.js` 的独立 runtime 异常（`DI-20261019-004`），完整日志 `/tmp/go-tour-learn-anchor-acceptance.log`。整体 Preview 未 PASS，继续保持 open。
- 2026-10-19 fragment preservation 修复后，新 Preview `http://127.0.0.1:43499/` 已完成全部 Site browser samples（含 Homepage/Learn 的桌面与手机检查），随后在 language selector count 返回 expected=66、actual=0（`DI-20261019-005`）。日志 `/tmp/go-tour-fragment-acceptance.log`；整体 gate 仍 FAILED，保持 open。
- 2026-10-19 正式核销：Homepage 图片 desktop/mobile、lazy observation 与全部 Site browser samples 已通过，满足整体 gate 核销规则。新 full Preview `http://127.0.0.1:43811/`（监听 PID `610395`，go-run 父进程 `610330`，ready=122、pending=0、blocked=0）完整命令 `python3 scripts/verify-preview-browser.py http://127.0.0.1:43811/ zh-CN` exit=0，终态 `PREVIEW SURFACE ACCEPTANCE: PASS`。启动日志 `/tmp/go-tour-escape-focus-preview-20261019.log`，完整验收日志 `/tmp/go-tour-escape-focus-acceptance-20261019.log`。未执行 Surface、activation 或 Production。


### DI-20261019-002：Site Learn Preview 下载链接初始化抛出 TypeError

- ID：`DI-20261019-002`
- 发现日期：`2026-10-19`
- 发现阶段/场景：`site-v2-homepage-image-acceptance-correctness` 的 11 个 targeted tests PASS 后，对现有完整 zh-CN Preview 执行完整 browser verifier。
- 问题描述：Homepage 桌面/手机分支通过后，在 `/learn/` 返回 `stage=browser errors`、`Runtime.exceptionThrown`、`Uncaught (in promise)`：`TypeError: Cannot set properties of null (setting 'href')`，调用帧 `setDownloadLinks`，URL `http://127.0.0.1:42097/_/site-runtime/js/site.js:239:29`。首次仅记录真实异常，未推断具体缺失元素或修改下载 runtime 修复。
- 暂缓原因：用户明确要求若完整验收出现另一独立 blocker，则停止并保留证据；本轮仅修复图片验收语义，不扩展调查该 runtime 路径。
- 当前状态：`resolved`
- 后续处理/核销证据：Preview `http://127.0.0.1:42097/`、PID `592566` 保留；完整失败日志 `/tmp/go-tour-homepage-image-acceptance.log`。完整 Preview gate 仍 FAILED，尚无核销证据；未修改翻译、Surface、activation、Production 或运行时字节。
- 2026-10-19 精确根因与修复：frozen Learn HTML 合法包含 `.js-latestGoVersion`、generic `.js-downloadBtn` 和 `.GoVersionSpan`，但没有 Win/Mac/Linux 三个平台 anchor；frozen `setDownloadLinks` 错把版本容器存在当作三个 anchor 存在的证明。旧 harness 对 `.js-download*` 自动制造 stub，掩盖了该形状。现从真实 frozen Homepage/Learn HTML 分别提取独立节点，缺失节点返回 null；`projectRuntimeScript` 对唯一且精确匹配的完整 frozen 函数插入 guard：零个平台节点时保留 generic 按钮并跳过平台赋值，三者齐全时保留原逻辑，部分节点缺失则抛出明确错误。独立 `setVersionSpans()`、下载 authority/query 和本地 `/dl/` 404 不变；不改 frozen source 或语言 artifacts。
- Targeted tests：`TestDownloadRuntimeProjection`、`TestDownloadRuntimeDOMShapes`、`TestDownloadRuntimeStructureDriftFailsClosed`、`TestDownloadRuntimeDeliveryAnd404`、`TestDownloadRuntimeResourcePolicy` 共 5 PASS，覆盖两个真实 DOM 形状、全部 6 种部分平台集合、无版本节点、精确 URL/版本 suffix、generic href/版本显示、源结构 drift 拒绝、Preview/sealed-handler 同策略与 true 404；`PreviewSiteV2Test.test_browser_errors_and_network_failures_are_not_silent`、`test_navigation_retry_cannot_erase_browser_errors` 共 2 PASS。`_content/js/site.js` 与 `_content/learn/index.md` 修复前后 SHA 相同。
- 新 Preview 验收证据：启动命令 `go run -mod=readonly ./cmd/tour-i18n preview --locale zh-CN --http 127.0.0.1:0`，URL `http://127.0.0.1:45417/`，ready=122、pending=0、blocked=0，启动日志 `/tmp/go-tour-download-dom-preview.log`。完整 verifier 已通过 Homepage 并进入 Learn 渲染/图片检查，原 `setDownloadLinks` 异常未再出现；随后在 Learn navigation anchor click 的 verifier 表达式遇到独立异常（`DI-20261019-003`）。完整日志 `/tmp/go-tour-download-dom-acceptance.log`，按用户要求立即停止并保留新 Preview。尚未完整越过 `/learn/`，不提前核销，状态仍为 open。
- 2026-10-19 后续验收：Learn anchor verifier 修复后复用 `http://127.0.0.1:45417/` 执行完整命令，终态为 `DI-20261019-004` 的 `jumplinks.js` runtime 异常，日志 `/tmp/go-tour-learn-anchor-acceptance.log`。用户本轮明确要求本项与 DI-001 均等待整体 Preview PASS，故仍为 open。
- 2026-10-19 后续验收：新 Preview `http://127.0.0.1:43499/` 的 Site browser samples（含真实 Homepage/Learn 下载 runtime 路径）已完成；完整 verifier 随后因 `DI-20261019-005` 失败。整体 Preview 未 PASS，仍为 open，日志 `/tmp/go-tour-fragment-acceptance.log`。
- 2026-10-19 正式核销：Homepage/Learn 下载 runtime 与版本显示路径均通过，无原 setDownloadLinks 异常，满足整体 gate 核销规则。新 full Preview `http://127.0.0.1:43811/`（监听 PID `610395`，go-run 父进程 `610330`，ready=122、pending=0、blocked=0）完整命令 `python3 scripts/verify-preview-browser.py http://127.0.0.1:43811/ zh-CN` exit=0，终态 `PREVIEW SURFACE ACCEPTANCE: PASS`。启动日志 `/tmp/go-tour-escape-focus-preview-20261019.log`，完整验收日志 `/tmp/go-tour-escape-focus-acceptance-20261019.log`。未执行 Surface、activation 或 Production。


### DI-20261019-003：Learn Preview 导航点击验收表达式查询到 null

- ID：`DI-20261019-003`
- 发现日期：`2026-10-19`
- 发现阶段/场景：`site-v2-download-dom-shape-correctness` 的 7 个 targeted tests PASS 后，对新完整 zh-CN Preview 执行完整 browser verifier。
- 问题描述：`stage=browser check=rendered/interaction`，route=`/learn/`，具体 check=`Learn navigation anchor click`；verifier 的 JavaScript 表达式 `const a=document.querySelector('.LearnNav a[href^="#"]'); a.click(); ...` 抛出 `TypeError: Cannot read properties of null (reading 'click')`，source 为空，表达式 line=2、column=21。首次仅证明该点击表达式查询不到 anchor，当时未推断 renderer、selector、链接重写或语言数据的具体原因。
- 暂缓原因：用户明确要求若完整验收出现另一独立 blocker，则停止、保留新 Preview/log/evidence，不扩展范围。
- 当前状态：`resolved`
- 后续处理/核销证据：Preview `http://127.0.0.1:45417/` 保留，启动日志 `/tmp/go-tour-download-dom-preview.log`，完整失败日志 `/tmp/go-tour-download-dom-acceptance.log`。未继续诊断或修改导航、verifier、翻译、Surface、activation 或 Production；整体 Preview gate 仍 FAILED。
- 2026-10-19 精确修复：verifier 误把 raw href 以 `#` 开头当作 same-document fragment 的完整定义。现按浏览器 URL parser 解析 LearnNav 链接，仅选择 same origin、same pathname、decoded fragment 有实际内容的 anchor，执行实际 click 并检查 hash 确实变化为预期值、origin/path 保持一致、target 存在且具有非零宽高、可见样式与非空渲染文本。无合格链接、缺 target、阻止/错误点击、无实质渲染目标和 evaluation exception 均 fail closed；不改 rendered links、Site runtime、frozen source 或语言数据。
- Targeted tests：`PreviewLearnNavigationTest` 的 5 个测试覆盖 fragment-only、path-qualified、absolute same-page、URL/fragment 解析、跨 route/origin 排除、缺失/空/不可见目标、点击失败、JavaScript exception 与双视口强制执行；另运行直接相关的 4 个既有 browser error/navigation retry、双视口 image/layout/mobile/Playground orchestration tests，共 9 PASS。
- 本轮完整验收证据：verifier/tests/docs-only 修改未改变 Go Preview handler、HTML、runtime 或 resource bytes，因此复用 `http://127.0.0.1:45417/`。完整命令 `python3 scripts/verify-preview-browser.py http://127.0.0.1:45417/ zh-CN` 的终态为 `/learn/` 的 `jumplinks.js:45:34` runtime exception（`DI-20261019-004`），完整日志 `/tmp/go-tour-learn-anchor-acceptance.log`。原 `null.click()` 不再是本次终态，但该日志没有独立的 Learn click PASS 标记，且仍在同一路由失败；不据此提前核销，继续保持 open。按用户要求立即停止，保留 Preview，不调查新 runtime blocker。
- 2026-10-19 后续证据：新 Preview `http://127.0.0.1:43499/` 的完整 verifier 已正常返回整个 `site_acceptance(chrome)` callback（包括 Learn 双视口语义点击和最终 browser error 检查），随后才在 `preview_acceptance` 的 language selector count 断言失败（`DI-20261019-005`）。这次已证明真实 Learn 点击检查通过；按本轮用户要求，本项继续等待整体 Preview PASS，保持 open。日志 `/tmp/go-tour-fragment-acceptance.log`。
- 2026-10-19 正式核销：Learn 双视口语义 anchor click 及后续 browser error 检查通过，满足整体 gate 核销规则。新 full Preview `http://127.0.0.1:43811/`（监听 PID `610395`，go-run 父进程 `610330`，ready=122、pending=0、blocked=0）完整命令 `python3 scripts/verify-preview-browser.py http://127.0.0.1:43811/ zh-CN` exit=0，终态 `PREVIEW SURFACE ACCEPTANCE: PASS`。启动日志 `/tmp/go-tour-escape-focus-preview-20261019.log`，完整验收日志 `/tmp/go-tour-escape-focus-acceptance-20261019.log`。未执行 Surface、activation 或 Production。


### DI-20261019-004：Learn Preview jumplinks observer 对 null 读取 classList

- ID：`DI-20261019-004`
- 发现日期：`2026-10-19`
- 发现阶段/场景：`preview-learn-navigation-anchor-semantics-correctness` 的 9 个 targeted verifier tests PASS 后，复用现有完整 zh-CN Preview 执行完整 browser verifier。
- 问题描述：`stage=browser errors`，check=`/learn/`，事件 `Runtime.exceptionThrown`，`Uncaught (in promise)`：`TypeError: Cannot read properties of null (reading 'classList')`，调用帧 `IntersectionObserver.callback`，runtime URL `http://127.0.0.1:45417/js/jumplinks.js:45:34`。首次只记录真实调用帧及异常，当时未推断具体缺失节点或 source/runtime 原因。
- 暂缓原因：用户明确要求若 Learn verifier 修复后的完整验收遇到另一独立 blocker，则保留 exact evidence 并停止，不扩展到 Site runtime。
- 当前状态：`resolved`
- 后续处理/核销证据：Preview `http://127.0.0.1:45417/` 保留，完整失败日志 `/tmp/go-tour-learn-anchor-acceptance.log`。未继续诊断或修改 runtime、frozen source、翻译、Surface、activation 或 Production；整体 Preview gate 仍 FAILED。
- 2026-10-19 精确根因：current shell renderer 的 href walk 调用 `Resolver.ResolveLink`，该函数将 `#section` 经 `base.ResolveReference` 补成当前路径，再由 `Destination` 应用 coverage。这样虽保持浏览器 URL 含义，却破坏了 frozen jumplinks 的 `[href='#${id}']` raw attribute contract。frozen Learn source 与 jumplinks 原本一致，非 upstream 或翻译缺陷。
- 最小修复：仅在共享 `ResolveLink` 的原 URL parsing/route-context validation 后，保留纯非空 fragment 的 fragment-only 形式，沿用 `url.URL.String()` 的现有转义；空 `#` 继续原解析。path/query、alias、external、相对跨文档与 uncovered externalization 不变；未修改 frozen renderer、Learn source 或 jumplinks。browser plan 的 required fragment target 同步保留该形式，source-bound link gate 仍生效。
- Targeted tests：5 个 Go tests（`TestResolveLinkFragmentPreservation`、`TestFrozenLearnFragmentDeliveryAndJumplinks`、`TestSiteRendererFormatsAndLinks`、`TestPreviewBrowserPlanSourceBoundLinks`、`TestSiteFoundationAliasesAndSitemap`）及 7 个直接相关 verifier tests PASS。真实 frozen Learn source 经 current shell 与 Preview/Production delivery 后，全部 LearnNav href 与 source 一致；直接执行未修改的 jumplinks，observer 可找到并激活每个对应 anchor，删除所需 anchor 的负例仍拒绝。编码/非 ASCII fragment、query、alias、覆盖/未覆盖路径与相对跨页链接有 focused regression；冻结 Learn/jumplinks 文件 SHA 保持不变。
- 新完整验收：启动 `go run -mod=readonly ./cmd/tour-i18n preview --locale zh-CN --http 127.0.0.1:0`，新 URL `http://127.0.0.1:43499/`，ready=122、pending=0、blocked=0；启动日志 `/tmp/go-tour-fragment-preview.log`。完整命令 `python3 scripts/verify-preview-browser.py http://127.0.0.1:43499/ zh-CN` 已完成全部 Site browser samples（含 Homepage/Learn、两种 viewport、Learn click 与 browser/runtime/network 检查），之后在 language selector count 遇到 `DI-20261019-005`。调用顺序由 `scripts/browser_acceptance.py` 的 `preview_acceptance` 确认：先正常返回 Site callback，再执行该断言。完整日志 `/tmp/go-tour-fragment-acceptance.log`。停止并保留新 Preview；整体 gate 未 PASS，暂保持 open。
- 2026-10-19 正式核销：Learn 保留 fragment-only href，未修改的 jumplinks 在真实双视口交互中无异常，满足整体 gate 核销规则。新 full Preview `http://127.0.0.1:43811/`（监听 PID `610395`，go-run 父进程 `610330`，ready=122、pending=0、blocked=0）完整命令 `python3 scripts/verify-preview-browser.py http://127.0.0.1:43811/ zh-CN` exit=0，终态 `PREVIEW SURFACE ACCEPTANCE: PASS`。启动日志 `/tmp/go-tour-escape-focus-preview-20261019.log`，完整验收日志 `/tmp/go-tour-escape-focus-acceptance-20261019.log`。未执行 Surface、activation 或 Production。


### DI-20261019-005：完整 Preview language selector count 断言失败

- ID：`DI-20261019-005`
- 发现日期：`2026-10-19`
- 发现阶段/场景：`site-v2-same-document-fragment-preservation-correctness` 的 12 个 targeted tests PASS 后，对新的完整 zh-CN Preview 执行完整 browser verifier。
- 问题描述：Site browser callback 正常返回后，完整验收返回 `stage=browser check=rendered/interaction expected=PASS actual=language selector count: expected=66 actual=0`。当前只记录 count 断言的真实结果，不推断语言列表数据、renderer、selector 或覆盖策略的具体原因。
- 暂缓原因：用户明确要求若 `/learn/` 通过后出现另一独立 blocker，则停止并保留 exact evidence，不自动扩大范围。
- 当前状态：`resolved`
- 后续处理/核销证据：保留 Preview `http://127.0.0.1:43499/`；启动日志 `/tmp/go-tour-fragment-preview.log`，完整失败日志 `/tmp/go-tour-fragment-acceptance.log`。未继续调查或修改语言选择器、翻译、Surface、activation 或 Production；整体 gate 仍 FAILED。
- 2026-10-19 shared chrome 修复：按维护者产品 authority，新增唯一 `tour.SharedChromeModel` + shared template/CSS/runtime，Site/Tour canonical delivery 共同使用。About 与 language selector 接入全页 header；Site 手机端复用 existing drawer，Tour 原无 drawer 时由同一 adapter 提供唯一宿主；同一个 navigation node 随 viewport 移动，不渲染 hidden compatibility list。ProjectFooter 每页 exactly once，Site 放在 upstream primary/footer legal 两段之间，Tour 替换原项目 footer；保留两行语义、exact canonical Home/GitHub/copyright，zh-CN legal policy 使用现有 Project ICP metadata，非 zh-CN 不继承。registry、UI catalog、frozen templates 与正式语言 evidence 不变。
- Targeted evidence：共享 model、真实 Tour renderer、Site Homepage/Learn/Docs/Security/future-package fixture，以及既有 registry/header 和直接相关 fragment tests 共 7 个 Go tests PASS；shared verifier 正反例、keyboard-check orchestration、既有 browser error/Learn navigation/entrypoint contract 共 13 个 Python tests PASS。静态响应中完整 registry order/labels/URLs/current marker、footer exactly-once/位置/metadata 与 non-zh legal policy 均有覆盖；真实 desktop/mobile browser interaction 尚未执行，不能据此宣告视觉验收 PASS。
- 新 Preview gate：执行 `go run -mod=readonly ./cmd/tour-i18n preview --locale zh-CN --http 127.0.0.1:0` 后，在监听前复制临时 `_content/doc/go1.md` 时失败：`disk quota exceeded`（`DI-20261019-006`）。启动日志 `/tmp/go-tour-shared-chrome-preview.log`。新实例未 ready、没有 URL/PID，完整 verifier 未运行；未把旧 `43499` 当作新实现验收。按用户独立 blocker 停止规则不清理磁盘、不重试、不扩大诊断；本项及 DI-001..004 均仍 open，等待完整 Preview PASS。
- 2026-10-19 正式核销：代表性 Homepage/Learn/Docs/Security/Tour 页面的共享 About、registry exact set/order/labels/URLs/current、footer metadata 与两种视口键盘交互通过，满足整体 gate 核销规则。新 full Preview `http://127.0.0.1:43811/`（监听 PID `610395`，go-run 父进程 `610330`，ready=122、pending=0、blocked=0）完整命令 `python3 scripts/verify-preview-browser.py http://127.0.0.1:43811/ zh-CN` exit=0，终态 `PREVIEW SURFACE ACCEPTANCE: PASS`。启动日志 `/tmp/go-tour-escape-focus-preview-20261019.log`，完整验收日志 `/tmp/go-tour-escape-focus-acceptance-20261019.log`。未执行 Surface、activation 或 Production。


### DI-20261019-006：新完整 Preview 因 disk quota exceeded 无法启动

- ID：`DI-20261019-006`
- 发现日期：`2026-10-19`
- 发现阶段/场景：`site-v2-global-shared-chrome-correctness`，focused code/tests 完成后启动新的完整 zh-CN Preview。
- 问题描述：真实命令返回 `tour-i18n: copy Tour content: Copy /tmp/go-tour-i18n-preview-zh-CN-2686773240/_content/doc/go1.md: write /tmp/go-tour-i18n-preview-zh-CN-2686773240/_content/doc/go1.md: disk quota exceeded`，exit status 1。失败发生在监听前，非 120 秒 timeout；没有新 ready URL/PID，不推断磁盘容量、inode、quota 或其他根因细节。
- 暂缓原因：用户明确要求遇到新的 independent blocker 立即停止，保留日志/evidence，不自动扩大范围；未获本轮磁盘清理授权。
- 当前状态：`resolved`
- 后续处理/核销证据：启动日志 `/tmp/go-tour-shared-chrome-preview.log`；旧 Preview `http://127.0.0.1:43499/` 保留但不是新 shared-chrome 的最终验收实例。未运行完整 verifier、Surface、activation 或 Production；需先处理环境 blocker，再启动新的完整 Preview 并执行 complete acceptance。
- 2026-10-19 环境恢复（维护者 terminal evidence）：停止 stale zh-CN Preview，删除 13 个 stale Preview roots，回收约 2.4 GB，`/tmp` 可用空间增至约 4 GB；fresh Preview `http://127.0.0.1:43869/` 已 ready，parent PID `607520`，日志 `/tmp/go-tour-shared-chrome-preview-retry-20261019.log`。本项状态更新为 `resolved`；仅核销环境阻塞，不代表整体 Preview PASS。新验收在语言菜单 Escape/focus 失败，另记 DI-20261019-007；本轮未重复清理。

### DI-20261019-007：真实 Preview shared language menu Escape/focus 失败

- ID：`DI-20261019-007`
- 发现日期：`2026-10-19`
- 发现阶段/场景：`shared-language-menu-escape-focus-correctness`，完整 Preview verifier 对 `http://127.0.0.1:43869/` 执行 shared keyboard interaction。
- 当前状态：`resolved`
- 精确根因：首个失败面是 Site Homepage `/`，375×812（mobile media=true），Learn 同样受影响。语言菜单打开且焦点位于真实语言 anchor；Escape keyDown 后 `details.open=false`、summary focused、drawer active/aria-expanded=true；同一次 Escape keyUp 后，frozen `_content/js/site.js` 的 drawer 冒泡 keyup listener 再次执行，关闭 drawer（aria-expanded=false）并把焦点移到 `.js-headerMenuButton`。共享 capture keydown 确实执行；桌面及 Tour 的同项交互正常。无 CSP response header/meta/console violation，非 inline runtime delivery 问题。
- 修复：共享 runtime 只消费自己处理的 Escape 完整 keyDown/keyUp 周期，防止同一个物理按键同时关闭内外两层；未处理的 Escape 正常传播，保留 native details/summary、frozen Site runtime、普通 Tab。verifier 保留 exact summary focus 断言，并补充第一 Escape 保持 drawer 打开、第二 Escape 聚焦 toggle 的断言。
- Targeted evidence：实际 shared renderer + frozen Site drawer 的 real Chrome fixture 覆盖 Site/Tour、1280/375、首/中/末语言链接、两级 Escape、长按、菜单外焦点、无菜单 Escape 与普通 Tab。3 个真实 Chrome tests PASS；2 个直接相关 Go tests 与 5 个 shared verifier tests PASS，菜单不关闭/焦点未恢复仍 FAIL。诊断记录 `/tmp/go-tour-escape-diagnosis.json`，事件阶段记录 `/tmp/go-tour-escape-event-conflict.json`；修复前完整失败日志 `/tmp/go-tour-shared-chrome-acceptance-retry-20261019.log`。
- 核销规则：新 full Preview 的 complete verifier 必须真实通过该交互；不能仅凭 focused tests 核销。DI-001..005 仍等待整体完整 Preview PASS。
- 2026-10-19 正式核销：真实 Site/Tour 两视口语言菜单 Tab、Escape 关闭且 summary 精确聚焦通过；手机第一 Escape 保持 drawer 打开，第二 Escape 关闭且 toggle 精确聚焦。原失败未再出现。新 full Preview `http://127.0.0.1:43811/`（监听 PID `610395`，go-run 父进程 `610330`，ready=122、pending=0、blocked=0）完整命令 `python3 scripts/verify-preview-browser.py http://127.0.0.1:43811/ zh-CN` exit=0，终态 `PREVIEW SURFACE ACCEPTANCE: PASS`。启动日志 `/tmp/go-tour-escape-focus-preview-20261019.log`，完整验收日志 `/tmp/go-tour-escape-focus-acceptance-20261019.log`。未执行 Surface、activation 或 Production。

### DI-20261019-008：Site v2 visual HUMAN gate shared-chrome / Docs presentation defects

- ID：`DI-20261019-008`
- 发现日期：`2026-10-19`
- 发现阶段/场景：维护者对 automated PASS Preview `http://127.0.0.1:43811/` 人工验收，明确 `HUMAN GATE=FAILED`。
- 当前状态：`open`
- 已确认实际 findings：HG-001 Site header 字号/层级不协调；HG-002 长语言名换行；HG-003 About 错指 Homepage；HG-004 project footer 强制 underline；HG-005 footer 不应跨 host 强制 alignment；HG-006 getting-started 丢失 Docs shell presentation；HG-007 handle-errors code block 缺正常背景；HG-008 Tour 语言列表水平居中；HG-009 Security 样式不正确；HG-012 新 Site-style drawer 干扰 Tour-native course navigation。这些是本轮 engineering defects，不是翻译缺陷或放宽 verifier 的依据。
- 2026-10-20 consolidation：维护者再次明确 `HUMAN_GATE=FAILED`。本轮恢复 `/translation/` legacy presentation model、validated coverage directory 与未来 rich-section 承载；Tour 手机语言 trigger 保留 globe、隐藏 locale text/额外 arrow，桌面和 Site host 保持原控件。跨包/跨 locale code-comment audit 与 affected-only 计划见 [注释完整性合同](CODE_COMMENT_INTEGRITY.md)及本轮 `/tmp/code-comment-*-20261020` evidence。`vuln/database` 已纳入 machine suspect scope；没有翻译、rating、reopen 或修改任何正式语言产物。只有全部 formal successors 完成后的 fresh automated Preview 与 Maintainer HUMAN gate 明确 PASS 才能核销，当前仍 open；本轮不启动 Preview。
- 2026-10-20 source coverage closure：235 个原 unsupported block 中，4 个 Tour fragment 由关联 Example Go AST 证明无注释，29 个 go.mod 示例通过严格 grammar；新增 6 个 protected slots，未新增 teaching slots。仍有 202 个 ambiguous（Tour 2、Learn/Docs 200），完整 exact residual 见 `/tmp/code-comment-block-disposition-20261020.json`；source coverage 为 `PARTIAL_UNSUPPORTED`，gate 不 ready、不 active，不运行完整跨 locale audit。单独 zh-CN current-target 已知 slots 比较仍有 39 个 exact carry，均在既有 8 个 Learn/Docs suspect Page；这不证明未知块无漏译。future source-only `/doc/`、`/doc/install` 预检分别还有 1、7 个未知块，记录在 `/tmp/code-comment-frontier-source-preflight-20261020.json`，属于 future adoption blocker，不计入当前 49 Page。保留已通过 targeted tests 的分类，不放宽 parser、不修改正式语言产物；本 issue 仍 open。
- 2026-10-20 residual successor：原 230 个 proven block 的 disposition/language/proof 与原 299 个 slots 保留，202 个 residual 通过 source-owned transcript、严格 Go/template/module/workspace、JSON、受限 SQL 与 literal/notation grammar 闭合。current 为 432 blocks / 301 slots（teaching 259、protected 42、unclassified 0），current ambiguity 与两个 frontier ambiguity 均为 0；frontier 8 blocks 仍不属于 current package。新 zh-CN current audit 为 41 个 exact carry、9 个 Learn/Docs suspect Page，新增 `/doc/security/vuln/editor`；known database sample 保留。唯一一次跨 locale current audit 为 Tour 55 / Learn/Docs 1、6187 comparisons、53 non-English exact carry，missing/protected/structure mismatch 均 0；既有 10 个 current-target-unavailable locale 不作 lifecycle 诊断。最终 machine scope 见 `/tmp/code-comment-review-scope-20261020.json`，只提议 affected Units，不启动 Reviewer、不生成译文。source gate ready、active 仍 no；HUMAN gate 仍 FAILED，本 issue 仍 open。
- 原因与修复：共享 CSS/adapter 没有区分 host-native presentation；现共享 model/metadata/registry/键盘语义，Site 保持原 go.dev 导航与 footer container，Tour 保持 compact header、左对齐 dropdown 和居中项目 footer，不再建立额外 drawer。About 统一 `/translation/`，语言 label 单行且菜单有 viewport 边界，移除 shared underline override。Docs base shell 未使用 inherited doclayout，新增 generic delivery adapter 执行 frozen site.tmpl 自带 doclayout，恢复 `.Doc.Article` 与 metadata/code presentation，不改精确绑定的 shell_render.go 或 frozen source。
- Formal follow-up：HG-010 项目页覆盖目录可发现性、HG-011 `/doc/` 与 `/doc/install` 两个 source 强候选、HG-013 项目范围/地区策略/申请链接/PayPal/baseline 展示扩展，均仅做只读 audit/proposal，见 [content frontier audit](SITE_V2_CONTENT_FRONTIER_AUDIT.md)。未扩大 package authority，未生成 localized prose/UI strings 或修改 source/target artifacts；所述 8 个申请链接 authority 尚未在当前项目页找到，PayPal public URL missing，不猜测。
- 核销规则：focused tests 和 automated full Preview PASS 均不能核销本项；只有维护者下一次 HUMAN GATE 明确 PASS 才能 resolved。在此之前禁止 sealed build、publish、Production、activation、新 Surface 或 formal content generation。
- 本轮验证：7 个 focused Go tests（Site generic Docs / Homepage / shared families，Tour shared host/model/delivery/keyboard fixture）、7 个 Python shared-verifier/error tests、4 个 real Chrome keyboard/presentation tests，共 18 PASS。完整新 Preview `http://127.0.0.1:39333/`（监听服务 PID `627256`，go-run 父进程 `627206`；ready=122、pending=0、blocked=0）执行 `python3 scripts/verify-preview-browser.py http://127.0.0.1:39333/ zh-CN`，exit=0、`PREVIEW SURFACE ACCEPTANCE: PASS`。启动日志 `/tmp/go-tour-human-gate-correction-preview-20261019.log`，完整验收日志 `/tmp/go-tour-human-gate-correction-acceptance-20261019.log`。
- Focused 实页证据：7 个 Homepage/普通 Tutorial/含 code Tutorial/Security/Tour desktop/mobile presentation probes PASS，computed styles / menu geometry 为 `/tmp/go-tour-human-gate-visual-proof.json`，截图 `/tmp/go-tour-human-gate-*.png`。手机 Site drawer 的几何测量在 frozen `transform 100ms` transition 的 finished 后进行，不以刚切换 class 时仍在 viewport 外的过渡坐标判断最终 layout；产品与 verifier 未因此增加 sleep 或豁免。Docs 的 Article 宽度、pre 背景与 header 字号/行高、两类 footer alignment 均有实页 computed-style evidence。
- 人工复验注意：当前 shell `page` context 对没有 title context 的父节点仍提供空标题，恢复 frozen Docs breadcrumbs 后可见空的祖先 crumb（如 handle-errors 截图）；自动 gate 不等于该视觉细节已获人工认可。与缺失 Docs root 等内容前沿一起保留在本项后续人工复验范围，不新增未经审核的父页标题。当前终态仅为 `HUMAN_GATE=PENDING_RECHECK`，本项继续 `open`；未执行 sealed build、publish、Production、activation、Surface 或正式语言生成。
- 2026-10-19 breadcrumb correctness recovery：维护者确认 `39333` 的 getting-started / handle-errors 存在多个 ancestor empty visible labels，这是实际 rendered UI defect，不能仅作为 audit note。精确原因是 `shellFuncs.page(route)` 返回 `title=""` 的占位 context；`applyDocsPresentation` 恢复 frozen breadcrumb 模板后沿用了该 helper，既有 verifier 没有空标签 gate。
- 本轮工程修复：Docs adapter 将 `page` 绑定到 current completed ancestor metadata；目录拼写匹配 exact local canonical route。未覆盖祖先只读取 frozen manifest 中存在且 SHA/size/mode 验证通过的 source metadata，并由原 Resolver externalize；不注册新 route、不新增本地父页或 fallback title。Root 提供真实 frozen source context，由未修改模板执行既有 root-title exclusion，localized Homepage title 不改变此语义。Learn 直接调用同一 frozen breadcrumb 模板的既有路径复用该 context，不改正文或 header/navigation architecture。
- Fail-closed 与 verifier：空或缺失 metadata、covered-but-missing Page、source tamper 均拒绝；未来 `/doc/` complete 后自动以 completed metadata/canonical href 接管。所有实际 `.SiteBreadcrumb` items/anchors 必须有非空规范化文本和 href，ordered targets 必须符合 current Go plan/Resolver；真实 browser 还检查可见文本/geometry。浏览器采样包括 source-declared breadcrumbs，覆盖 getting-started / handle-errors；无 breadcrumb 声明的 Security 不被强制添加。8 个 Go tests + 6 个 verifier tests PASS，涵盖 Docs/code/Security presentation 与 source-bound link 保留。
- 状态仍为 `open`；只有本轮 fresh automated Preview PASS 且维护者 HUMAN GATE 明确 PASS 才能 resolved。本轮没有执行正式内容扩展、翻译生成、Surface、activation、sealed build、publish 或 Production。
- 本轮 fresh Preview：`http://127.0.0.1:43243/`，实际监听服务 PID `631643`，ready=122、pending=0、blocked=0；启动日志 `/tmp/go-tour-breadcrumb-preview-20261019.log`。完整命令 `python3 scripts/verify-preview-browser.py http://127.0.0.1:43243/ zh-CN` exit=1，日志 `/tmp/go-tour-breadcrumb-acceptance-20261019.log`。
- 本轮 exact terminal blocker：`stage=browser check=rendered/interaction`，`/doc/security/fuzz/technical`、desktop width=1280，`Site content/assets/overflow` state 为 width=1265、overflow=0、anchors=False、images=True。这只证明 main anchor/fragment predicate 为 false，日志未指出具体 anchor，不推测其原因。按本轮明确停止条件保留 Preview/log，不继续诊断或修改该路径，不通过减少采样或放宽 anchor gate 绕过。
- 验证范围：完整 verifier 在进入 browser callback 前已正常返回全部 Site raw machine checks，因此 getting-started/handle-errors 的真实 HTTP breadcrumb 非空文本、href 与 exact coverage-target 检查已通过；其两个 Chrome viewport checks 排在该失败面之后，尚未执行完，不能宣称完整 browser 或 HUMAN PASS。14 个 targeted tests PASS；DI-008 继续 `open`，HUMAN_GATE 仍等待后续工程阻塞解除后的复验。
- 2026-10-19 localized Markdown heading correctness：对 `43243` 的真实 Chrome 只读诊断确认，Technical 的两条 `#input-minimization` 链接保留，但“输入最小化”的 ID 为 `heading-5`；Vulnerability hub 的两条 `#feedback` 链接也保留，但“反馈”的 ID 为 `heading-3`。显式 ID 的 managing-dependencies 对照页正常。根因是当前 Goldmark 根据本地化 heading text 重新生成 ID；非 ASCII 字符被其既有算法忽略，造成 source-bound fragment 与 DOM target 脱离，不是译文链接丢失。诊断证据：`/tmp/go-tour-heading-diagnosis.json`。
- 本次 renderer 修复：从 frozen manifest 校验通过的 Markdown source 与模板 data，使用同一 Goldmark parser/options 取得 canonical heading IDs；核对 source/completed heading count、level、AST 顺序/位置后，仅在派生 HTML 上恢复 source IDs。显式 ID、重复 heading suffix、Unicode/punctuation/inline markup 均由现有 parser 决定；结构不符、缺 source/heading 或与 static ID 冲突时 fail closed。HTML page、raw HTML / shell IDs、正式 localized bytes、frozen shell/template 不作改写，breadcrumb 修复保留。
- 本次 machine gate：完整 verifier 在浏览器采样之前，对所有 activated Site Pages 验证 source-bound 与 rendered main 的同文档 fragment target；Markdown 统计按实际 main anchor occurrences 计数（重复链接分别计数），external/cross-document fragment 不计入。浏览器原 `anchors` predicate 未修改。13 个 Go targeted tests、16 个 verifier targeted tests PASS，覆盖 auto/explicit/duplicate heading、模板 source data、Unicode、结构 mismatch/source tamper、HTML/static IDs、Docs presentation、breadcrumb、source-bound links/assets 与 browser errors。
- 启动回归修正：首次新 Preview 在 Compose 阶段拒绝 version-numbers，日志 `/tmp/go-tour-heading-preview-20261019.log`，未进入 ready。新增 collision guard 原要求 ID 唯一，但 frozen source 本来同时具有 `<a id="in-development">` 和同名 auto heading。现用同一 Goldmark 渲染 source 得到 exact ID multiplicity，保留这种 canonical representation，同时拒绝新增冲突；加入真实 frozen version-numbers 与显式前置 anchor fixture，13 个 Go targeted tests 重跑 PASS。没有修改 source anchor、译文或既有 HTML ID。
- 结构检查校正：第二次启动在 manage-connections 的 heading AST sibling index 拒绝合法 completed bytes，日志 `/tmp/go-tour-heading-preview-retry-20261019.log`，同样未 ready。既有 `validatePageStructure/pageBlockShape` 明确允许授权 soft-wrap 造成 prose Paragraph/TextBlock 数量变化；heading 对应路径现与该规则一致，忽略 prose/inline 节点，保留 heading count、level、结构顺序及非 prose 容器位置。增加实际 completed manage-connections 与全套 finalized non-templated Markdown fixture：37 页 PASS；这不是放宽正式 Page validation，未修改任何 lifecycle/parser authority 或 candidate。
- 最终 targeted tests：15 个 Go tests、16 个 Python verifier tests PASS，日志 `/tmp/go-tour-heading-targeted-go-20261019.log`、`/tmp/go-tour-heading-targeted-python-20261019.log`。37 页是 immutable non-templated Markdown fixture 数量，不能冒充本轮完整 activated HTTP fragment scan 的终态统计。
- 最终 fresh Preview：`http://127.0.0.1:41961/`，实际服务 PID `637224`（go-run parent `637174`），ready=122、pending=0、blocked=0；日志 `/tmp/go-tour-heading-preview-final-20261019.log`。Technical 的真实 Chrome desktop（1280×800）与 mobile（emulated 375×812）均 `anchors=True`，可见“输入最小化”对应 `<h2 id="input-minimization">`，原有两条正文链接及动态 TOC/permalink 均能找到 target；证据 `/tmp/go-tour-heading-runtime-proof.json`。
- 完整验收仍 FAILED：完整执行 `python3 scripts/verify-preview-browser.py http://127.0.0.1:41961/ zh-CN`，exit=1，日志 `/tmp/go-tour-heading-acceptance-20261019.log`。机器阶段报告 `stage=Site fragment integrity check=/doc/tutorial/fuzz expected=DOM target for #top actual=missing id=top`。这是新增全页 gate 实际发现的下一项 fragment target blocker；按本轮停止条件不继续诊断其 source/runtime authority，不新增例外、不放宽 browser anchor predicate。当前全页 HTTP fragment scan 未完成，不能报告所有 current Markdown Pages PASS 或 broken targets=0。保留 fresh Preview/log，DI-008 继续 `open`，`HUMAN_GATE=PENDING_RECHECK`；未执行任何 formal content expansion 或 lifecycle mutation。
- 2026-10-19 special-top verifier correction：Coordinator readonly 全量 evidence 为 Pages checked=49、same-document fragment links=134、special top without ID=1、broken non-top=0；唯一特殊链接是 frozen fuzz tutorial 的 `[Back to top](#top)`。该项经确认为 verifier false positive：HTML 原生 top-of-document fragment 不要求 `id="top"`，并按 ASCII case-insensitive 识别。仅同步修正 Python machine gate 与浏览器 anchors predicate；普通 fragment 仍必须 exact-match DOM ID。未改 renderer、runtime、source、candidate，未启动新 Preview。
- 本次验证：12 个直接相关 verifier tests PASS，涵盖 `#top`/`#TOP`/mixed case/percent-encoded top、ordinary exact/missing/wrong-case target、top-like 非特例以及真实 fuzz link fixture；Node 执行 actual browser predicate，既有 broken-fragment negative fixture 继续拒绝。复用 `41961` 完整执行 verifier，raw HTTP machine gate 通过（其仅 `.md`、raw main anchors 的计数为 40 页/85 links、broken targets=0；不与 Coordinator 的 49/134 审计口径混用），日志 `/tmp/go-tour-special-top-acceptance-20261019.log`。
- 新的 exact terminal blocker：完整命令 exit=1，`stage=browser check=rendered/interaction`，`/doc/security/fuzz/technical` mobile width=375，`overflow=7`（现有上限 2），`anchors=True`、`images=True`。按维护者要求停止，不进一步诊断或修复布局、不弱化 overflow gate；Preview `http://127.0.0.1:41961/` 与失败日志保留。本次 `#top` false positive 已修复，但完整 Preview 尚未 PASS，DI-008 保持 `open`，`HUMAN_GATE=PENDING_RECHECK`。
- 2026-10-19 mobile Docs presentation correction：直接采用 Coordinator 已完成的 375px readonly audit（51 routes、5 overflow、0 errors），不重复根因诊断：Technical 7px 为 breadcrumb；major-version 55px、managing-source 54px、vuln/database 4px、workspaces 16px 涉及长 inline technical tokens / heading，managing-source 同时需要 responsive DocTable。
- 本轮工程改动：在既有 generic Docs adapter 中加载单份 project-owned `docs_mobile.css`，仅窄屏 media 生效。Breadcrumb flex wrap/min-width 允许所有项正常换行；article prose/list/heading 继承 `overflow-wrap:anywhere`，inline code 可换行；pre/code 显式保持 `white-space:pre` 与 normal word-break，沿用 frozen horizontal scroll。Docs table 在元素自身范围内滚动，保留 cells/structure，不隐藏或截断内容、不使用 body/html overflow masking。Preview 与 publication 共用这一 renderer adapter；未改 frozen CSS/template、source、正式候选或 sparse authority。
- Targeted 验证：8 个 Go renderer / breadcrumb / heading tests PASS；3 个真实 Chrome layout tests PASS，覆盖 breadcrumb labels/hrefs/current indication、inline module path、nested list、long heading、normal inline styling、pre exact text/局部滚动、wide table 36 cells/局部滚动及 1280px desktop 样式与几何尺寸不变。Go 日志 `/tmp/go-tour-mobile-docs-targeted-go-20261019.log`。DI-008 仍为 `open`，只能由完整 automated Preview PASS 加维护者 HUMAN GATE PASS 核销。
- 本轮唯一 fresh Preview：`http://127.0.0.1:41711/`，服务 PID `642795`（go-run parent `642744`），ready=122、pending=0、blocked=0；启动日志 `/tmp/go-tour-mobile-docs-preview-20261019.log`。对 current Go browser plan 的全部 51 个 Site routes 运行真实 Chrome 375×812 deterministic audit：`ROUTES_CHECKED=51 OVERFLOW_ROUTE_COUNT=0 ERROR_COUNT=0`，原 5 个 overflow route 均为 0；逐页证据 `/tmp/go-tour-mobile-docs-overflow-audit-20261019.json`，过程日志 `/tmp/go-tour-mobile-docs-overflow-audit-20261019.log`。
- 完整新 Preview 验收 PASS：执行 `python3 scripts/verify-preview-browser.py http://127.0.0.1:41711/ zh-CN`，exit=0、`PREVIEW SURFACE ACCEPTANCE: PASS`，日志 `/tmp/go-tour-mobile-docs-acceptance-20261019.log`。未修改 verifier threshold、未裁切 body/html、未丢弃 breadcrumb/table 内容，frozen CSS/template 与 sparse authority 保存哈希仍相同。此结果仅为 automated gate PASS；`HUMAN_GATE=PENDING_RECHECK`，DI-008 继续 `open`，保留新 Preview 供维护者人工复验，正式内容扩展与 Production 仍未执行。
- 2026-12-20 本轮产品收口：本轮采用现有正式 51 Page Learn/Docs closure 及 Shell closure；/doc/、/doc/install 等已进入当前 package，原 UI/Docs 共享 adapter 保留。真实 Homepage/Docs/Translation 与 Tour targeted browser 检查、Docs 两视口截图及语言菜单检查完成。本轮修复已采用 source successor 后项目状态页与旧 BASE 元数据冲突，仍需最终 fresh Preview/HUMAN 与 Production 按原 gate 核销整组历史视觉 findings。
- 2026-12-24 发布进展：Integrated Surface 006 已独立通过，最终 Release 的正式 Production Machine/Browser 已 PASS。整组历史视觉 findings 尚缺对应的完整维护者 HUMAN 核销记录，保持 `open`。

### 2026-10-24：structured-plan 剩余阻塞（维护者明确暂缓诊断）

manifest 同 entry exact-path 去重及 invocation-local verifiedBytes 64→512 MiB 调整已完成，直接 focused tests 与前三轮 correctness regression PASS。唯一一次真实只读 `structured-plan --locale zh-CN` 运行 480.164928 秒后按上限中断，stdout=0 bytes，stderr 仅 `signal: interrupt`，没有 lifecycle mutation。

此前采样观察到 12 次 historical Global 构造；维护者明确要求本轮不处理 independent context multiplicity，后续单独诊断。尚未证明它是唯一剩余热点，不据此增加共享 cache 或放宽任何验证。保留当前已通过 tests 的修改，不重跑或自动进入下一轮性能工作。

Evidence：`/tmp/manifest-exact-path-dedupe-20261024/`；停止点：`before-structured-generation-export`。

2026-12-20 本轮产品收口：已取得真实 current Structured Generation 与 Shell prospective Closure，并完成 High Integrated Surface 复评、精确修订及再建 Closure，2026-10-24 的停止点已不再是本轮产品路径的阻断。原耗时和 independent context multiplicity 未重新测量，性能议题继续暂缓。

### DI-20261027-001：future-content conformance fixture 缺 Surface transport authority

- ID：`DI-20261027-001`
- 发现日期：`2026-10-27`
- 发现阶段/场景：bounded shared-QC performance optimization 的指定 targeted regression。
- 问题描述：`TestFutureContentSharedLifecycleConformance` 在 `future_content_conformance_test.go:286` 的 synthetic Surface revision export 被 current capability gate 拒绝：`Surface revision transport capability authority required`；TempDir 缺少 `data/surface-revision-transports/zh-CN/future-surface-reopen.json`。撤销本轮唯一 performance optimization、确认两个 production 文件恢复原始 bytes 后，单独运行同名 test 仍于相同位置失败。该 evidence 仅证明隔离 fixture 尚未满足当前 transport authority 合同，不表示真实 batch 060 或现有 Reviewer Bundle 无效。
- 暂缓原因：维护者明确要求本轮只做 bounded performance optimization；targeted regression 失败即撤销优化并停止，不扩展新的 correctness/compatibility engineering。
- 当前状态：`open`
- 后续处理/核销证据：尚未修复。优化前真实 Bundle readonly current-check 为 CURRENT、identity 保持 `d1eba49f0f74c6f1ae40e235c63db82537aa78911ccb7a66c83b7fd7a27c2e53`。失败及回退后独立复验分别见 `/tmp/shared-quality-check-performance-20261027/shared-qc-regressions.log`、`/tmp/shared-quality-check-performance-20261027/unoptimized-future-conformance.log`；不弱化 gate、不建立 synthetic authority 来掩盖此失败。
- 2026-10-29 同类 fixture 补充：`TestSurfaceReplacementMixedAggregateRevisionAndRecovery` 在 `page_replacement_test.go:173` 缺 `data/surface-revision-transports/zh-CN/replacement-successor.json`，于同一 transport capability gate 失败。用 Go overlay 将本轮 Global/Historical Page 两个新 cache 入口改为原 canonical 计算后，仍在同一位置、同一缺失路径失败；未更改当前 worktree，未伪造 transport authority。证据：`/tmp/formal-command-shared-environment-convergence-20261029/environment-workflow-final.log`、`canonical-control-fixture.log`、`canonical-control-overlay.json`。该补充不表示本轮重新执行了原 `TestFutureContentSharedLifecycleConformance`，也不表示真实 batch 062 无效；fixture 合同修复继续独立处理。

- 2026-11-03 test-fixture migration 补充：指定 i18n recovery pattern 在完成 explicit locale policy 的临时 fixture 迁移后，`TestSurfaceReviewFindingCanExplicitlyReopenFinalizedAWithoutChangingHistory` 仍在 `quality_check_results_test.go` 的 Surface revision Bundle 构造被同一 capability gate 拒绝；缺少 `data/surface-revision-transports/zh-CN/surface-fix-001.json`。未生成 capability、未绕过 gate，未改历史 QC/finalization 或真实 locale authority；该独立 transport fixture 问题仍 `open`。证据：`/tmp/language-audit-systematic-migration-i8fm8vbd/recovery-pass5.log`。
- 2026-12-20 本轮产品收口：本轮真实 High Integrated Surface 115 fresh/475 carried 完整审核、当前 Closure 和精确 Structured revision 已有正式证据。旧 future-content 独立 conformance fixture 缺 transport 仍属 fixture 问题；保持原测试及历史 evidence，当前产品不依赖复现该 fixture。

### DI-20261030-001：qc-023 current authorization 的三个 current validation scope blocker

- ID：`DI-20261030-001`
- 发现日期：`2026-10-30`
- 发现阶段/场景：修复 composed sibling Reviewer evidence reader 后，唯一一次 readonly `quality-check authorization --content-package learn-docs-v1 --locale zh-CN --snapshot-id learn-docs-v1-qc-023` 真实验收。
- 问题描述：historical integrity 已能完整解析 51 个原 A，命令进入 current assessment 后仍以 `current authorization blocked: affected=3 stale=0 unknown=0` 退出；48 compatible。index 27 `_content/doc/database/querying.md` 与 index 47 `_content/doc/security/vuln/database.md` 报 `current_validation_failed: 两批页面生成及机器校验全部完成前禁止独立质量审核`；index 48 `_content/doc/security/vuln/editor.md` 报 `current_validation_failed: explicit/finalized package scope mismatch`。三者另有 `changed_source_term_absent`，不能把此次失败解释为已证明的 glossary 语义影响或要求重新语言审核。具体底层 scope 路由 root cause 尚未诊断。
- 暂缓原因：用户明确要求真实 authorization 若仍失败即停在新 blocker，不连续猜修。本轮只保留已通过 targeted correctness 的 sibling historical reader 修复，不追加 current validation 修复或重跑命令；不得继续 package closure。
- 当前状态：`obsolete`
- 后续处理/核销证据：尚未修复。完整 JSON、stderr、184.379627281 秒的终态与三个 Unit 的 exact IDs/reasons 保存在 `/tmp/qc023-composed-historical-reviewer-evidence-20261030/real-authorization.stdout.log`、`real-authorization.stderr.log`、`real-authorization-result.json`、`new-blocker.json`。qc-023 finalization 保持原 artifact，不重写为后续 Snapshot 或新审核 authority。
- 2026-10-30 scope diagnosis 补充：bounded exact-path instrumentation 证明三个 active candidate validator 都 PASS；27/47 在 `verifyAcceptedFrozenInputWithMachines → inheritedBridgeOutput → walkBridgeResponseLineage → readQualityCheckSnapshotWithCompatibility` 把 qc-019 的 49 页与 current 51 页比较；48 在 `prepareRetranslationOutput → revisionGenerationInputsCore → SelectFinalizedTranslationPackage → selectTranslationPackageScope` 比较 current `95afb981…/51` 与 historical `bcd457bf…/49`。共同 root cause 是 frozen response reconstruction 的 world mismatch，非语言质量或 glossary impact。候选修复通过相关 targeted suite 和五 Unit exact-path controls，但唯一一次真实 authorization 在完整历史 proof 阶段以 `reconciliation machine proof mismatch: accepted response lacks exact historical Unit/source` 失败（112.224976806 秒、stdout 空）；新 eager same-ID 前提不能覆盖所有合法历史分支。按用户 stop-on-next-blocker 要求，没有追加猜修/重跑；仅撤销本轮候选自己的 Go hunks，逐字节恢复本轮开始时的生产文件，所有先前已 PASS 的修复保留。问题继续 open，不能进入 package closure。候选 diff、前后 bounded path、全部日志和下一精确步骤保存在 `/tmp/qc023-current-validation-scope-diagnosis-20261030/`。
- 2026-10-30 response branch 补充：overlay 已定位真实触发为 `chatgpt-zh-CN-041` 的 `_content/doc/modules/major-version.md`：Surface replacement 将旧 `81e2cb69…` 变为 `f9605236…`，随后 machine reconciliation 映射至 `7eb8c6d1…`；`learn-docs-v1-qc-009` 不包含后两个 ID。此前 eager caller 在 lineage selector 前要求所有 record 都有 same-ID ancestor，错误覆盖了应使用自身 frozen input/raw codec 的 replacement record。新候选仅在已选中 exact same-ID ancestor 且存在 inherited response lineage 时解析历史 scope；显式 current-validation transport 独立解析其 frozen scope，current validator 继续使用 current package。隔离 regression fixture 用旧 caller overlay 稳定复现原错误，用新 caller 通过；真实 recorded replacement→machine proof 与 qc-023 完整 51-Unit historical graph 只读测试 PASS，六 Unit（1/3/27/32/47/48）精确路径及相关负例 PASS。没有运行真实 authorization，也不据此宣称全体 current eligibility 已通过；保留候选，问题继续 `open`，等待下一轮单独授权 native verification。证据与精确续接点：`/tmp/qc023-reconciliation-response-branch-diagnosis-20261030/`。
- 2026-12-20 本轮产品收口：原 qc-023 不再是当前 Learn/Docs A-only authorization 的目标：现行 qc-043 已由维护者正式安装 51/51 compatible，prospective Closure 28f4c6a5dffacfc0b57f6170081e77f49518cfe060dab0134b91fa8425977ff4.json 已建立（SHA256 b162aa34c1ac338b31858a13525d1c289b0544083351ebde5c2ce6876a26e4ce）。故旧 current authorization 阻断的适用前提已消失；原 qc-023 历史 reader 是否能独立重放保持未核实。

### DI-20261103-001：Go Example 旧成功路径 fixture 与 current comment completeness gate 不一致

- ID：`DI-20261103-001`
- 发现日期：`2026-11-03`
- 发现阶段/场景：`multilingual-language-audit-systematic-test-fixture-migration` 指定的 i18n recovery targeted pattern；相关失败在上一轮 test isolation recovery 中亦已出现。
- 问题描述：为隔离 fixture 安装合法 explicit `language_audit` policy，并保持原 source/candidate/assertions 后，`TestValidateGoExampleCandidateAllowsNumericConstantsShiftVerbTranslation`、`TestValidateGoExampleCandidateCorpusBaseline`、`TestValidateTranslationUnitCandidateDispatchesExample` 仍返回 `code-comment gate: non-English teaching-comment exact source carry`。前两者定位 `example:basics/numeric-constants.go` 的 teaching comments（分别 comment 2/3 与 2/3/4）；最后一项定位 `example:demo/main.go` 的 comment 1。这不是 missing-policy cascading failure；尚未据此判定 production implementation bug 或真实语言修改范围。
- 暂缓原因：维护者明确要求本轮只迁移共享 fixture authority；policy migration 后仍存在的 exact-source-carry semantic failure 另行独立 diagnosis，不修改 production contract、不 mock validator、不修改真实翻译。
- 当前状态：`open`
- 后续处理/核销证据：原断言与候选保持，真实 source/glossary 只复制至 `t.TempDir()` 后调用同一 production validator。逐 test 的完整原始错误及 locator 见 `/tmp/language-audit-systematic-migration-i8fm8vbd/code-comment-blockers.log`，完整指定 pattern 结果见同目录 `recovery-pass5.log`；后续须独立判断测试意图与 current completeness contract，不能通过 bypass 将其改为 PASS。
- 2026-12-20 本轮产品收口：当前 zh-CN Tour qc-016 已正式 122/122 A-only compatible（包含 Example），既有 code-comment validator 继续使用。上述三个 old fixture 的候选意图尚未独立诊断，保留原断言、失败证据与原暂缓范围。

### DI-20261118-001：Historical Surface package 重建保留当前 glossary attention identity

- ID：`DI-20261118-001`
- 发现日期：`2026-11-18`
- 发现阶段/场景：current-validator compatibility fixture 修复后的 `TestGlossaryCompatibilityHistoricalSurfaceCannotApproveModifiedOtherText`；仅在 TempDir 中诊断。
- 问题描述：fixture candidate 已通过 validation，`AssessGlossaryCompatibility` 已成功，之后 `RequireCurrentLocaleSurfaceReviewAByReviewID` 拒绝原 historical closure。补齐 synthetic Surface transport machine authority 后，test-only overlay 证明 `HistoricalTourSurfacePackage` 重建 bytes 与原 package 只有 `/language_attention/glossary/sha256` 不同：该字段仍绑定当前 glossary SHA，原 closure 绑定旧 SHA。未据此修改 production reader 或原断言。
- 暂缓原因：Maintainer Complexity Reassessment 确认这是独立 derived Surface consumer 问题；`AssessGlossaryCompatibility` 不调用上述 Surface readers，不属于当前 assess/reassessment gate。只有后续成为 activation / Production 的真实 blocker 时，才单独重评估；本次撤销额外 Surface fixture authority-copy hunk，不 skip、xfail 或删除测试。
- 当前状态：`open`
- 后续处理/核销证据：诊断日志 `/tmp/glossary-fixture-surface-diagnostic-u0eh1y9w/result.log`，其中 current export 与 historical reconstruction 均无直接 error，field diff 仅上述 SHA；原 targeted suite 日志 `/tmp/glossary-fixture-repair-5jnktd40/internal-final.log`。这些临时日志仅为 diagnosis evidence，不是新的 persistent authority。当前保持 open，不执行真实 Surface/lifecycle 命令。
- 2026-12-20 本轮产品收口：本轮 current Unified Review 和 174 项 current authorization 已正式建立；当前 High Integrated Review 已形成真实 receipt。旧 synthetic historical glossary attention identity 仅影响所记录 derived fixture，未发现本次正常发布依赖该重放。保持 open。

### DI-20261122-001：Surface008 隔离测试镜像扩展到全量历史 source inventory

- ID：`DI-20261122-001`
- 发现日期：`2026-11-22`
- 发现阶段/场景：structured revision engineering gate，`TestSharedReattestationSurface008Isolation/revision-finding-narrowing` 的 parent fixture。
- 问题描述：`mirrorShared008Authority` 跟随 JSON 中所有看似 repository path 的字符串，并扫描 ZIP 内 JSON；parent 再扩展完整 authorization/QC inventories。初始 6,415 个 candidate paths 实际复制 2,002 个文件、131,976,937 bytes；扩展后读取 5,668 个不同 regular files、526,181,969 bytes，累计复制触发既有 512 MiB bound。包含 1,332 个 blog、652 个 talks 文件；3,231 个路径由 archive JSON 引入。candidate path 数不等于 exact request 必需 dependency 数，尚未证明可安全删除哪些 required edges。
- 暂缓原因：此 test-only 镜像扩张与 authorization epoch selector 重复 current assessment 不同；依用户“独立 root cause 只修一项”边界，先修后者，不同时重构 collector，不提高上限或跳过 guards。
- 当前状态：`open`
- 后续处理/核销证据：`/tmp/go-tour-i18n-currentness-rootfix-9y_tfj8b/collector.json`、`collector-summary.json`、`collector-final.log`；structured engineering gate 未通过，不能执行真实 export。
- 2026-12-20 本轮产品收口：本轮采用 SSD repo 隔离副本和 current exact selected Page/Structured bytes 核实产品；无需扩展该旧 Surface008 全量历史 source mirror fixture。原 512 MiB 边界与失败记录保留，无当前产品阻断证据。

### DI-20261122-002：Integrated Surface readonly owner 既有 metrics assertion 漂移

- ID：`DI-20261122-002`
- 发现日期：`2026-11-22`
- 发现阶段/场景：currentness focused regression `TestIntegratedSurfaceReadonlyOwner`。
- 问题描述：第 56 行仍因 `BuildSourceCatalog=2`、`aggregate-verifies=3` 失败，与本轮前已确认的相同 failure 一致。断言同时检查 bytes/identity/lifetime/metrics，不能仅凭该错误推断 semantic mismatch，也不能降低原断言。
- 暂缓原因：本轮只修 authorization selector 内同一 current world 的重复计算，不继续第二项 owner/registration 基础设施修复；原测试保留不改。
- 当前状态：`resolved`
- 后续处理/核销证据：`/tmp/go-tour-i18n-currentness-rootfix-9y_tfj8b/site-regressions.log`；同次 closure baseline/delta 与 input guard regressions 通过。
- 2026-12-13 核销：共享 closure observation 复用现有 source owner；`TestIntegratedSurfaceReadonlyOwner` 在本轮定向测试及补充 Reviewer ZIP 验证中均 PASS，后者 10.26s。当前测试仍验证 exact scope bytes/identity、owner 生命周期、一次 aggregate verify、一次 BuildGlobal、一次 current-source-projection-build，并增加 Reviewer Bundle exact scope 与独占依赖 mutation guard 检查。证据：`/home/wangqiang/.cache/go-tour-i18n/tmp/closure-performance.2yKKHxLu/targeted.log`、`/home/wangqiang/.cache/go-tour-i18n/tmp/closure-performance.2yKKHxLu/reviewer-owner.log`（SHA256 `cd081b83f3b4069ac8232b5ed1b732a2810dfe763d70e20bb40f82823e027f80`）；对应 `internal/sitecontent/runtime.go`、`closure_validation.go`、`integrated_surface_owner_test.go` 的本轮共享校验修复。此核销仅针对原 owner metrics 问题，不代表真实 Surface 端到端 currentness 或其他 fixture 已通过。

### DI-20261123-001：Historical Surface successor 测试 fixture 缺少 machine context

- ID：`DI-20261123-001`
- 发现日期：`2026-11-23`
- 发现阶段/场景：qc030 historical current-validation reader 修复时附加执行 `TestHistoricalSurfaceRevisionLoadsAppliedSuccessor`。
- 问题描述：测试在 `representation_successor_verifier_test.go:294` 构造未填 `ctx` 的 `machineSelection`，调用 `machineAuthorityReferences` 后于 `representation_reconciliation.go:781` 访问 `s.ctx.resolution`，触发 nil pointer panic。
- 暂缓原因：Maintainer Local 已在完整 worktree 的临时副本中仅撤掉本轮五文件 reader patch，独立重跑仍同样 panic，确认是 pre-existing independent test-fixture defect；维护者明确要求不纳入 qc030 gate，不扩修该实现或测试。
- 当前状态：`open`
- 后续处理/核销证据：原失败日志 `/tmp/qc030-reader-i18n-targeted.log`；维护者 patch-isolation 结果见本轮交接。直接相关 reader regressions 已由维护者独立重跑 PASS，日志 `/tmp/qc030-reader-direct-regressions.log`，SHA256 `0237bfe092e309229b265d374d7986b7b3601965445b2cf49e56ca41b55f8d31`。保持 open。
- 2026-12-20 本轮产品收口：本轮采用真实现行 machine authorizations 和 current Structured/Shell closure，未进入该缺 ctx 的独立 historical fixture。既有隔离根因及失败断言保留。

### DI-20261124-001：既有 Surface aggregate / historical predecessor fixture 失败

- ID：`DI-20261124-001`
- 发现阶段：batch079 Surface transport historical package routing 定向测试。
- 真实 failure：`TestSurfaceAggregateReopenBindingAndReadFailClosed` 报 current authorization `affected=0 stale=0 unknown=2`；`TestIntegratedSurfaceHistoricalPredecessor` 在 Generation Bundle export 报缺少 `data/surface-revision-transports/zh-CN/aggregate-fixture.json`。
- 独立性证据：Maintainer Local 已 patch-isolation，确认撤掉 historical routing patch 后两项仍失败；本轮用户明确要求保留为既有 fixture 问题，不修复、不纳入 exact-scope transport gate。失败日志：`/tmp/batch079-routing-i18n-tests.log`。
- 当前状态：`open`。后续仅在单独授权的 fixture 维护任务中处理，不阻塞本轮直接相关定向测试的选择。
- 2026-12-20 本轮产品收口：本轮真实 current authorizations 174/174 compatible，真实 High Integrated Surface scope 完成独立复评并完成唯一 structured revision 和 closure。原两项失败属于已证实独立 synthetic/aggregate predecessor fixture，继续保留。

### DI-20261124-002：batch079 historical Surface 编辑 transport 停止重建

- 真实 failure：维护者提供的最后一次 readonly `surface-transport --discover` 约 804 秒后报 `accepted response historical scope outside explicit package membership`，已无 Unit attribution；mutation=none，079 完全 unconsumed。
- 明确决定：Coordinator Complexity Reassessment 后 `MORE_HISTORICAL_ENGINEERING=DEFERRED`。不继续修 accepted-response/decoder/provenance/Surface historical reconstruction，不删除、重导或更换 batch079，不发明语言 finding 或 generic retirement。
- 当前替代路径：沿原 manifest、exact 11-Unit reopen/finding、current source/input/glossary/validator 使用显式 fresh source Generation；旧 A 不 carry，仍强制 current validation 与 independent re-QC。真实 source-only Bundle export/current-check 已 PASS，尚未执行 Generation/import。
- 当前状态：`open / deferred`。此项仅保留历史编辑路径的真实失败，不表示 historical A、source 或 Snapshot 损坏，不要求恢复该 cold path 才能继续 fresh current work。
- 2026-12-20 本轮产品收口：现行 174 个 TU 已完成 High A-only Finalization 与 current authorization，原 batch079 编辑 transport 不再是本轮产品前置条件。保留旧 batch 与真实失败，不重开 historical recovery 或推定历史 A 已损坏。

### DI-20261213-001：Integrated Surface Reviewer Bundle 测试 fixture 候选尾随空白校验失败

- ID：`DI-20261213-001`
- 发现日期：`2026-12-13`（本次有直接日志的发现日期；更早首次失败日期未核实）
- 发现阶段/场景：共享 closure validation 性能优化的附加入口回归 `TestIntegratedSurfaceReviewerBundle`。
- 问题描述：`internal/sitecontent/integrated_surface_bundle_test.go:127` 输出 en-GB fixture `chatgpt-en-GB-001` 的 30 项处理结果，24 passed、6 validation_failed；6 项均为 trailing whitespace，行号分别为 11、58、16、95、126、122。测试在候选机器校验阶段失败（10.94s），尚未完成该 fixture 的 Reviewer Bundle 断言。Codex 报告为既有 fixture 问题，但本轮没有独立运行旧版本对照，未确认首次引入版本或根因；不据此认定 production implementation 缺陷。
- 暂缓原因：维护者明确授权本轮仅完成共享性能修复及合同文档收尾，不修改 fixture、validator 或断言，不重复重型测试。
- 当前状态：`open`
- 后续处理/核销证据：`/home/wangqiang/.cache/go-tour-i18n/tmp/closure-performance.2yKKHxLu/entry-tests.log`（SHA256 `d4bff6116fc78efae1334016d97f9e9b88c0599b746bcaea497f77814afb27dc`）。同轮 `TestLearnDocsPageSEOExactRegisteredMembership` PASS；`TestIntegratedSurfaceReadonlyOwner` 的 Reviewer Bundle export/check 与 exact scope/mutation guard PASS，见 `/home/wangqiang/.cache/go-tour-i18n/tmp/closure-performance.2yKKHxLu/reviewer-owner.log`。后续独立核实 fixture 输入及现行 validator 合同，再定向修复和复验；不跳过原测试，不将独立测试 PASS 当作本项核销。
- 2026-12-20 本轮产品收口：本轮真实 zh-CN High Integrated Reviewer Bundle 与 115 fresh/475 carried 审核 evidence 已形成；en-GB 独立 fixture 的六项 trailing whitespace 自身尚未核销，不修 candidate、不降低 validator，不影响本轮 current zh-CN normal path。

### DI-20261212-001：Site v2 favicon 仍显示 go.dev 图标

- ID：`DI-20261212-001`
- 发现日期：`2026-12-12`
- 发现阶段/场景：zh-CN Site v2 浏览器视觉验收。
- 问题描述：维护者实际观察到 favicon 仍显示 go.dev 图标，尚不确定是否与浏览器缓存有关。不得仅凭此观察断定缓存、资源路径或图标实现的根因。
- 暂缓原因：2026-12-12 维护者明确接受延期至上线后下一次 upstream sync，避免在当时的发布阶段扩大范围。
- 当前状态：`open`
- 后续处理/核销证据：2026-12-12 维护者原始视觉观察及延期决定（北京时间约 11:24、11:26）；2026-12-13 readonly 核对 HEAD `1ad83476` 的 `_content/site.tmpl` 第 19–21 行仍引用 favicon-gopher.png、favicon-gopher-plain.png、favicon-gopher.svg。同日核对 2026-12-12 sealed release `20261212-zh-CN-5802b087` 的 `_content/site.tmpl`（SHA256 `bd7adb8bb0dfe5446335d9af95c97f4c230e84fa7caa2183793592feaaa1c2d6`），第 19–21 行引用相同图标。此为 source/release evidence，未证明现行所有 runtime route 的最终 favicon，也未排除缓存。下次上游同步时核实项目既有图标、正式 runtime 引用及实际浏览器显示，再按共享机制处理；不预设删除或替换方案。
- 2026-12-20 本轮产品收口：本轮 DeliveryResources 复用现有项目 site-logo-32.png / site-logo.png 与当前 asset policy（zh-CN 同源，其余共享），仅调整 frozen shell 的已知 head icon 引用，Tour 原图标保留。Chrome 在 Home/Learn/Docs/Translation/Tour welcome/list 六路由实际请求并解码 32×32 和 512×512 PNG。待正式发布后确认公网 HTML、源站/EdgeOne 缓存及普通浏览器 tab 图标；不变更冻结资源。
- 2026-12-24 发布进展：正式 Release 的首页、Learn、Docs 和项目介绍页封存 HTML 均引用项目两种 PNG。Production Machine PASS 覆盖同源共享文件的 SHA256、MIME 与缓存资格。普通浏览器 tab 图标及旧缓存情形仍缺对应的上线视觉证据，保持 `open`。

### DI-20261212-002：中文 Docs 目录型标题与简介分隔符视觉拥挤

- ID：`DI-20261212-002`
- 发现日期：`2026-12-12`
- 发现阶段/场景：zh-CN Site v2 浏览器视觉验收。
- 问题描述：维护者观察到 Docs 目录中“标题—简介”类分隔文本的破折号两侧视觉拥挤，尚未确定应采用何种中文排版规范。当前仅记录实际视觉问题，不将某个字符或空格方案提前设为正式语言 contract。
- 暂缓原因：2026-12-12 维护者明确接受与 favicon 一起留到下一次 upstream sync 时处理。
- 当前状态：`open`
- 后续处理/核销证据：2026-12-12 维护者原始视觉观察与延期决定（北京时间约 11:35、11:40）；2026-12-13 核对 sealed release `20261212-zh-CN-5802b087` 的 `_content/doc/index.html`（SHA256 `0ce9f01c7816f91ca2aeca7357fe437586be994c23a81b75fe2b1a70ef649a99`），第 364 行为“使用 JSON——使用 json 包。”（链接内文本合并表示），第 373–389 行也存在同类无间隔分隔形式。原截图与最终 DOM locator 尚未重新核实。上游同步时先定位真实受影响目录、source/target 和共享渲染边界，再按当前排版与翻译 authority 确认最小修订范围；不得无条件全站替换破折号或绕过正式语言校验。
- 2026-12-20 本轮产品收口：本轮定位 qc-043 current /doc/ 的 18 个直接 li title link + 双破折号 + description；renderer 给精确双破折号添加 presentation span 与 0.25em 逻辑 margin。真实当前 finalized target SHA256 0ce9f01c7816f91ca2aeca7357fe437586be994c23a81b75fe2b1a70ef649a99，Chrome 1280/375 两侧均 4px、overflow=0、textContent 与 links 完全相同。证据 product/docs-*-before/after.png、browser.json；待新正式 Preview/HUMAN/Production 核销。无需语言 revision。
- 2026-12-23 HUMAN 复验将处理范围扩展为全站适用的自然语言正文。原 Docs 目录规则收敛至共享 Site/Tour 正文呈现，精确双破折号仍使用两侧 0.25em 逻辑 margin，保留原字符、textContent 和链接，排除代码、命令及保护内容。基于当前 158 条 canonical routes 的真实渲染与 Chrome 定向检查，13 页共 47 处均命中；/doc/ 18 处、/doc/tutorial/create-module 8 处（含 7 项步骤列表）、/doc/modules/major-version 2 处在 1280/375 视口均为两侧 4px，移动端无横向溢出。原正式语言资产不变；待新正式 Build、Preview/HUMAN 与 Production 核销。
- 2026-12-24 发布进展：正式 Release 已绑定 `0cab56ea` 引入的共享正文排版逻辑及样式，Production Machine/Browser PASS。已有上述 47 处定向渲染证据，最终版本尚缺针对该视觉项的明确 HUMAN 核销记录，保持 `open`。

### DI-20261213-002：本站统计用途同意管理尚未完成全站接入

- ID：`DI-20261213-002`
- 发现日期：`2026-12-13`
- 发现阶段/场景：zh-CN Site v2 Cookie notice 与上游 GTM 清理。
- 问题描述：实际 public HTML 检查确认 Homepage 与 Getting Started 均注入本站 GA4 和百度统计，前者无 AdSense loader，后者有；静态 HTML 未发现显式 GA4 consent default。维护者用普通 Firefox 及 `?fc=alwaysshow&fctype=gdpr` 实测个人博客和 Go Getting Started 可显示现有欧洲法规 CMP，Go Homepage 未显示；AdSense 后台广告/分析 Consent Mode 原未启用，GA4 后台可按地区覆盖 default，但原广告/分析覆盖开关均关闭。旧 go.dev notice 的确认仅写入 `cookie-consent=true`，不控制上述统计服务。未验证所有地区真实 Cookie/network 行为，不据此认定全部网站或现有配置合规或违法。
- 暂缓原因：维护者明确收缩本轮范围，不因既有跨站统计 consent 问题扩大 Site v2 基础设施建设；退出未保存的 GA4 和 AdSense 设置。保留现有广告策略（包含四门全站无广告语言）、CMP、本站统计和主题偏好；本轮只移除无实际 consent 管理职责的上游提示。延期不构成合规豁免或正式 Production acceptance。
- 当前状态：`open`
- 后续处理/核销证据：2026-12-13 维护者实际浏览器及后台截图；同日只读检查 `https://go-dev.shuijingwanwq.com/` 与 `https://go-dev.shuijingwanwq.com/doc/tutorial/getting-started`；`docs/PRODUCTION_RUNBOOK.md` 的 TOUR_ANALYTICS/TOUR_AD_HTML 合同、`internal/site/release.go` 的 runtime injection、`_content/js/site.js` 的原始确认逻辑；上游 GTM 修复 `9f0b1912`。后续独立评估现有 CMP/GA4 地区化默认及更新信号、无广告页面和百度统计的真实同意与撤回机制、隐私政策覆盖，并按适用要求验证实际网络/存储行为。优先复用服务，不默认新建 CMP；未经维护者明确授权不修改账户配置或扩大广告范围。
- 2026-12-20 本轮产品收口：本轮 public Chrome 三个无历史 Cookie 的独立会话访问 /、/doc/tutorial/getting-started、/tour/welcome/1（fc=alwaysshow&fctype=gdpr），未点击同意，三者均观察到 GA4 与百度 Cookie family 和百度采集请求。仅 Getting Started 请求 ads loader；观察窗口内未见 __tcfapi、Consent Mode 命令或 Funding Choices 请求。维护者本轮重申 2026-12-13 实际后台证据：欧洲法规消息已发布、最大覆盖与合法权益控件已启用；AdSense 两项 Consent Mode 和 GA4 广告/分析地区化覆盖均未启用，曾尝试但未保存；广告页可强制显示 CMP、首页不可。上述为历史实测状态。继续保留两套统计、优先复用 Google CMP，保持无广告页面禁止广告 loader。Google 官方 API 支持 Consent Mode 状态/TCF callback 和撤回入口，现有公开文档中的欧洲法规消息通过 AdSense/GPT tag 部署；仍待确认有无适用的独立 CMP tag。百度官方提供停止采集 API，但当前普通 hm.js 实测写入 Cookie 并采集，不能以 Google 广告或 GA4 同意自动推定百度授权。需验证统计用途独立选择、适用地区/default/update/撤回、隐私披露及同意前后实际请求和 Cookie，无账户写入或合规结论。证据 product/consent-browser.json。
- 2026-12-20 隐私专项最终决定：维护者实际检查已发布的 AdSense 欧洲法规消息列表和操作菜单，菜单仅包含删除，未发现独立 CMP 部署标记入口，停止扩大后台调查。现有 CMP 无法确认覆盖无广告页面；GA4 与百度统计在未作同意选择的实测会话中已写入 Cookie，百度另有真实采集请求。现行 `TOUR_ANALYTICS` 覆盖全部页面，`TOUR_AD_HTML` 继续由独立广告资格控制。Google Consent Mode 的 `NOT_APPLICABLE`、`NOT_CONFIGURED`、未知值或缺失信号均不视为已取得统计用途同意；百度用途授权和撤回后的采集行为仍须单独验证。已评估通过现有统计入口在全球默认暂停、仅在真实有效的统计用途同意后启用的风险控制方案，但它会使无广告且无 CMP 信号的页面及未展示消息的访客损失统计数据，可能涉及全部无广告 locale；维护者明确不接受这一数据损失。保持现行生产统计、广告及账户配置，暂不接入未经充分验证的方案，不建设新 CMP 或统计基础设施。本项继续 `open`，作为最终正式发布前的独立维护者决策事项；当前语言质量复评及其他已授权产品收口可以继续。现有实施的隐私合规性和真实同意/拒绝/撤回后的统计行为均未获验收。参考：[Google CMP API](https://developers.google.com/funding-choices/fc-api-docs)、[AdSense 意见征求模式设置](https://support.google.com/adsense/answer/16053245?hl=zh-Hans)、[百度统计关闭数据采集](https://tongji.baidu.com/web/help/article?id=363&type=0)。

- 2026-12-20 独立 CMP 可行性验证：维护者根据 [Google AdSense 搜索广告发布商官方部署说明](https://support.google.com/adsense/answer/14325056?hl=zh-Hans)取得原始 Funding Choices 标记。隔离 Chrome 在真实 `https://go-dev.shuijingwanwq.com/` 的 HTTPS 文档解析前临时插入完整标记。强制显示时 `gdprApplies=true`，实际显示已发布的欧洲法规消息；TCF 2.3 `addEventListener` 成功收到 `cmpuishown`、同意后的 `useractioncomplete` 与 TC String，使用官方 `showRevocationMessage()` 再显示并拒绝后收到 `useractioncomplete`，已同意 vendor 数由 146 变为 0。另一个独立普通访问会话返回 `gdprApplies=false`，未显示消息。两组均无广告 loader、请求或广告位，原站 GA4/百度 loader 请求被提前拦截，无统计服务成功响应；仅允许本站与 CMP 域名连接，CMP 自身消息和选择请求实际完成。`getGoogleConsentModeValues()` 四项状态仍为 `NOT_CONFIGURED`，同意后的 publisher 自有用途 consents 仍为空。因此独立 CMP 在本站无广告页面的技术可行性已经证明；各 locale 注册/消息覆盖、账户 Consent Mode 配置、百度用途授权、统计拒绝和撤回行为及正式接线仍需验证。保持本项 open；本轮仅临时浏览器验证，无账户或部署变更。证据：`$HOME/.cache/go-tour-i18n/tmp/zh-cn-independent-cmp.7yYwHIPh/summary.json`（SHA256 `aef3463e22e3db095351f5db0dc0c1ac9aaaf31a55daf7a06c04b4d1613efb8a`）。

- 2026-12-20 新配置实测及接线停止点：维护者已保存 AdSense 广告与分析 Consent Mode，并为自有用途 1/8 选择同意。隔离浏览器复用真实 origin 和原始独立 CMP 标记，强制显示后 Consent Mode 四项实际 `GRANTED`，拒绝后 `DENIED`，`dataLayer` 收到对应 consent update；现行页面在选择前未观察到 consent default。普通 Consent 与 Manage options 的 Accept all 两种选择均返回 `publisher.consents[1]=false` 和 `[8]=false`，自有用途同意集合仍为空；管理选项展示 vendor 用途，未确认站点自有用途的独立授权。消息 vendor 列表存在 Baidu (Hong Kong) Limited 和 Baidu USA LLC，尚无证据将它们的广告/数据用途授权绑定到本站实际百度统计服务。当前 accepted Homepage 和 Translation footer 隐私链接均指向 Google 隐私政策，未取得本站百度统计用途及处理范围的完整披露证据；[百度统计隐私政策](https://tongji.baidu.com/web/help/article?id=330&type=0)另有开发者告知、授权和数据处理要求。普通地区访问返回 `NOT_APPLICABLE`、`gdprApplies=false`；同意和拒绝后普通导航至 `/translation/` 均未返回有效 TC String，而回到强制消息并打开撤回界面能读取已保存的 vendor 同意。不得将普通地区的未适用状态当作授权。需要确认当前已发布消息实际提供用途 1/8 的有效信号、对应统计服务披露及适用地区的独立规则，再接线并验证真实测量脚本 default/update/撤回、跨页及 SPA 行为。隔离网络持续禁止广告和统计连接，未发送两套统计数据，无广告请求/广告位；因此不以拦截结果冒充统计控制验收。符合本轮真实外部限制停止条件，暂未修改共享 runtime 或现有统计配置，保持 open。证据：`$HOME/.cache/go-tour-i18n/tmp/zh-cn-consent-configuration.IjyMWiwZ/summary.json`（SHA256 `832e6d942ad0673b4fc1cb93664d48d1d3de9e0bb301d6f6b1205b55f66c4e8b`）。

- 2026-12-20 自有用途有界复核：核对上一轮每个场景均由 `tempfile.mkdtemp` 创建新 Chrome `--user-data-dir`，独立进程结束时清理 profile；上一轮未单独记录文档开始时的 storage 数量。本次独立 CMP Homepage 和原生 CMP Getting Started 分别用全新 profile，导航前 Cookie 数均为 0，文档脚本前 Cookie、localStorage、sessionStorage 数均为 0。独立 CMP 实际 `useractioncomplete` 仍返回 `publisher.consents[1]=false`、`[8]=false`，普通 vendor 同意数 146，GA4 Consent Mode `GRANTED`。按 [IAB TCF TC String 合同](https://github.com/InteractiveAdvertisingBureau/GDPR-Transparency-and-Consent-Framework/blob/master/TCFv2/IAB%20Tech%20Lab%20-%20Consent%20string%20and%20vendor%20list%20formats%20v2.md)解码本次真实 TC String，version=2，包含 Core 和 Disclosed Vendors（type 1），缺 PublisherTC（type 3），与 API 结果一致。原生广告页仅在浏览器本地提供两份实际 HTTP 200 的 Google 静态 JS，保持广告投放/统计连接拦截；其后 `/pagead/ads` 等请求被阻断，未加载原生 CMP，也无 TC Data 可比较。两组广告投放与统计成功响应均为 0；未证明原生和独立 CMP 的自有用途存在配置差异。历史存储已由新 profile 实测排除，实际缺失环节为独立 CMP 完成用户选择后未生成 PublisherTC segment；后台到已发布消息的具体原因仍未确认。保留既有独立部署和 GA4 Consent Mode PASS，百度统计披露单独保持 open。本轮按有界要求停止，不修改账户、消息或接线。证据：`$HOME/.cache/go-tour-i18n/tmp/zh-cn-publisher-consent-compare.8ZXnaD6F/summary.json`（SHA256 `cc36bb1e70b73822935e14373b6700e39066281990e9241776c002a6b566bd6b`）。

- 2026-12-20 维护者重新保存自有用途配置并选择重新提示所有符合条件的用户，后台确认无待保存项。本次全新 Chrome profile 在真实 Homepage origin 强制显示实际独立 CMP，同意后真实 `useractioncomplete` 的 `publisher.consents[1]`、`[8]` 均为 true，TC String 包含 PublisherTC（type 3），解码结果一致；调用官方撤回 API 后拒绝，两值均为 false，PublisherTC 仍存在。GA4 Consent Mode 同意/拒绝分别为 GRANTED/DENIED，均有对应真实更新。普通 vendor 同意与 publisher 自有用途分别读取。证据 `$HOME/.cache/go-tour-i18n/tmp/zh-cn-publisher-consent-resaved.fKCv6WSY/standalone.json`（SHA256 `dbe3bc274dd72b3db30bd4a31d5ff80edb322e682e5e54680753a37104587b89`）。

- 2026-12-20 共享工程接线：在原 `TOUR_ANALYTICS` 增加可选独立 CMP 标记选择，仅无广告 loader 的页面注入独立标记；旧值照常使用。候选 controller 等待真实 Google 分析同意更新及独立的 publisher 自有用途 1/8，分别控制 GA4 与百度统计，不以未适用信号启用统计。实际 Tour 无广告页隔离浏览器替换 runtime head，使用真实 CMP 和两家统计原始静态 JS（包括百度 SPA 跟踪插件），选择前统计请求及统计 Cookie 均为 0；同意后观察到两家采集尝试。撤回后 SPA 切换仍正常，百度 hm.gif 累计 3 次保持不变，统计 Cookie 已有值保持不变，后续同站点强制显示页面可读取原拒绝的 PublisherTC，未重新加载统计。GA4 候选用 Google 官方关闭广告功能的参数后仍出现 `stats.g.doubleclick.net/g/collect` 两次请求尝试，且撤回后出现一次带原同意状态、指向撤回前 `/tour/welcome/2` 的 page_view 尝试；尚未证明严格停止 GA4 数据传输。实际广告投放 loader/广告位未出现，所有广告及采集连接均被隔离拦截，未产生正式统计或广告曝光。原生 CMP 有广告页仍需在不影响正式数据的条件下完成有效端到端测试。证据 `$HOME/.cache/go-tour-i18n/tmp/zh-cn-wiring-correction.5a7ot7d5/wiring.json`（SHA256 `d1c93e4dc932d9f3432aad4c128f21b8e2919d13f52a146565565a77234e0a30`）。

- 当时维护者决定：先保留与地区授权无关的工程成果，地区规则及披露在最终发布前决策。站点独立的 GA4/百度统计用途及处理范围隐私政策尚未建立，后续由维护者和独立语言角色补齐。候选接线未用于生产配置，当前运行中的统计环境保持原值。下一步核销仍需适用地区默认授权规则、本站完整用途披露（包含撤回入口和已写入 Cookie 的处理）、各 locale 的消息覆盖、真实广告页 CMP/跨页复用、GA4 撤回和 DoubleClick 行为的明确处置及发布后实际验收。DI-20261213-002 继续 open。

- 2026-12-20 最终隐私工程收敛：沿用既有 Google CMP / PublisherTC / 百度技术接线 PASS，候选 controller 采用官方 `CONSENT_MODE_DATA_READY` 条件加载。独立的 analytics_storage 授权保留真实 update 检查；DENIED、UNKNOWN、NOT_CONFIGURED、异常及缺失信号 fail closed。另支持经维护者批准的非适用地区 GA4 policy default（候选默认关闭）。普通访问的实际 Chrome 新 profile 返回 NOT_APPLICABLE、`gdprApplies=false`，隔离开启该候选默认策略后 GA4 以 denied → granted 的 default 命令加载，未产生伪造的用户 consent update；观察到实际 GA4 page_view 尝试和两个统计 Cookie。强制消息测试初始同样出现短暂 NOT_APPLICABLE，controller 保持阻塞，直到实际同意。

- GA4 请求及撤回定向核实：两次 `stats.g.doubleclick.net/g/collect` 分别是近同时的 Ping 和 Image，字段集合相同，包含匹配本站 GA4 measurement ID 的 tid、cid、npa=1，无独立 page_view 事件名或广告位；Ping 的实际 CDP initiator stack 为 `googletagmanager.com/gtag/js`。结合 [Google CSP 端点合同](https://developers.google.com/tag-platform/security/guides/csp)，将其归为 GA4 tag 产生的广告相关辅助测量信号，实际服务器接收/用途因隔离拦截无法确认。普通及强制轨迹广告 loader、广告位为 0，所有采集请求无成功响应。强制轨迹同意后进入 welcome/2，等待9秒以观察此前正常 page_view 发送，再打开撤回并拒绝，继续同文档进入此前未访问的 welcome/3，观察9秒，新增采集尝试为0。Google tag 的 cookie getter 观察在授权及授权导航期间记录21次读取、5次 GA Cookie 写入，撤回打开至拒绝后导航阶段均为0；两个既有统计 Cookie 值在撤回前后 exact 一致。原短观察窗口出现的延迟 welcome/2 page_view 指向撤回前访问，最新观察支持其为延迟测量，原事件生成时刻无法追溯。GA4 Basic 选择前阻塞、同意后测量及撤回后新 SPA 统计停止的定向工程验证通过。

- 证据：`$HOME/.cache/go-tour-i18n/tmp/zh-cn-ga4-basic-final.44r8dcgm/normal.json`（SHA256 `d7828c931e34e2c416a3614c0da0a865273f708d35a4559dbc2dc44744e26dd2`）；`forced.json`（SHA256 `49447de89726c8ab7f1130bc3543bd42ada2c6556ad3af54455f697ba2d9ed06`）。测试仅 relay Google 实际静态 JS，百度技术验证复用旧证据。候选模板与直接相关 Node 测试更新，未写入生产配置。

- 依据 [百度统计现行隐私政策](https://tongji.baidu.com/web/help/article?id=330&type=0)（2026-06-15 生效），相应统计处理需向访客披露，并获得完整合法持续有效授权。现有 CMP 对测试中的普通访问没有有效自有用途授权，不能用 Google 非适用状态替代。保持当前候选仅双自有用途授权启用百度；所有 locale 使用该策略会失去未得到有效授权的百度数据，只在 zh-CN 使用也须遵守同一授权边界，或待披露及有效授权后再启用。真实流量损失比例需要维护者的统计账户数据。无需为辅助统计服务新增地区识别或 CMP。

- 隐私披露拟复用 `/translation/#privacy`，当前 `data/site-shell/translation.html` 已由 consumed replacement receipt `2d5738afc414c39ad6fd46f5d9cd8dd3d8d67fc6c167621484f85111f76014eb` 指向正式 source body `data/site-shell/content/translation-about-source-232dc68b9a9115402c089469706ed9650aefc7567411274af844dfd6ee432ab5.html`（58槽）。经维护者确认产品政策、服务商/账户实际处理范围和 source 后，采用现行 consumed-source replacement 及 exact carry，完成相应语言角色与 shared chrome 入口，再进行正式验收。当前缺真实披露、合法地区默认策略批准、百度覆盖取舍及原生广告页/各域消息正式验收。DI-20261213-002 继续 open。

- 正式 source 交接预检事实：当前 corpus 文件 SHA256 为 `b6f38f569078c4dba33e63dba066059788ed9062db0eb31434b28d93694901c5`，其 identity 与当前 Unified Review 一致，source_files 仍含上述 current structured receipt。已找到的消费该 receipt 的 adopted-corpus successor `a2e866194fbd4e2830491c45ca3cf09a0f659dcdc3512f02c464dc3e8492b2b4` 记录的 result corpus SHA 为 `de9301ca47d640ec917e61afe8d88c48bc0d2e883ba55c959d76502ac68d3b14`。现行 replacement preflight 要求 consuming corpus 与实际 current bytes exact 相等，不能直接用该历史 successor 充当当前 proposal 的 consuming reference。隐私 source 正文尚未批准，尚未执行 proposal preflight；后续先按当前 source/corpus 正式合同确认合法消费证明，若仍缺 exact 证明则保留现场并诊断该实际入口，不修改既有 corpus、Unified Review 或历史 receipt 来绕过。此发现不改变现有语言资产的历史资格。

- 只读统计 65 份 locale content-scope，当前仅 zh-CN 具有 complete `site-v2-shell`，另外64门均仅有 complete `tour-v1`。本轮共享隐私披露位置适用于 zh-CN，其他 locale 必须在已有 coverage 下提供真实可达且经确认的披露入口，或随其 Site v2 升级获得同一正式页面；不能提前把尚未覆盖的本地路由作为可用政策链接。

- 2026-12-20 维护者最终产品决定：个人运营的免费 Go 多语言学习网站采用已隔离验收的 GA4 Basic Consent Mode 地区默认策略（仅真实 NOT_APPLICABLE 且适用规则允许时正常统计；DENIED、UNKNOWN、NOT_CONFIGURED、异常或缺失保持暂停），`scripts/analytics-consent.html` 已启用批准的默认策略。全部社区语言保留百度统计的独立 publisher 1/8 授权接线，接受无有效授权场景的数据损失。现有广告资格和 CMP 服务沿用已确认机制。

- 披露最小工程收口：维护者确认公开运营者为永夜（Yongye），`admin@shuijingwanwq.com` 是授权公开的隐私联系邮箱，可接收咨询及个人信息权利请求；GitHub Issues 用于公开技术反馈。共享 footer 在已 covered 项目页存在有效 `section#privacy` 及已审核 `h2` 时复用该标题链接至 `/translation/#privacy`，未覆盖或缺隐私章节时不产生链接。章节内 source-owned 撤回按钮仅在适用 CMP 且官方 API 可用时显示，调用原有 `showRevocationMessage()` 并先暂停统计。定向 synthetic Compose/sealed-handler、真实当前项目 rich source 的隔离草案渲染及 Node 测试通过，现有 CMP/GA4/百度实际浏览器 PASS 沿用。

- 待批准草案在 `$HOME/.cache/go-tour-i18n/tmp/zh-cn-privacy-source-draft.pohqHMEW/`，完整候选正文 `translation-privacy.en.draft.html` 的 SHA256 为 `ba67c5c7d40c5547d98b18d67c12588d43314188d051cbe3a9679e7cfb973b2a`，中英文对照为 `privacy-review.en-zh-CN.md`。隔离正式 parser 和 replacement slot partition 确认 carry=58、removed=0、added=14，完整解析及原表示验证 PASS。该草案尚未获 source approval；维护者确认仍不清楚 GA4 用户/事件数据保留、百度保存及清除、本站访问日志期限及 GA4 与 Google Ads/第三方广告联盟实际设置，集中列为待确认项。无需新 CMP、地区识别或隐私管理系统。当前消费证明检查沿用上一条 exact current corpus 结论；本轮只准备 source，待批准后再按现行合同处理实际 source replacement preflight。既有正式语言资产和历史证据保留，生产配置/账户/Git/发布均由维护者后续执行。本项保持 open，核销还需批准 source、正式语言与隐私入口、正式配置和实际发布验收。

- 2026-12-20 维护者完成后台核实：GA4 事件数据保留2个月、用户数据保留14个月、新活动重置已启用；Google Ads 关联保留，个性化广告功能已关闭保存。[Google 数据保留说明](https://support.google.com/analytics/answer/7667196)确认重置针对用户标识符，标准汇总报告不受该保留设置影响。百度统计账户数据管理及使用设置未发现独立保留期配置，维护者实际报告页面表明默认统计数据存储1年；其他[官方演示报告](https://tongji.baidu.com/web/demo/overview/index?fromMenu=top&siteId=5503017)的搜索索引显示一致说明，直接公开访问受账户限制。统计报告默认期限与[百度统计现行隐私政策](https://tongji.baidu.com/web/help/article?id=330&type=0)下个人信息保存、处理分别披露。仓库 `scripts/first-production.py` 的 Nginx vhost 模板未指定 access_log、error_log 或轮转保存期限，Production Runbook 仅有历史 access log 实测使用记录；实际源站/CDN 日志保留规则仍未核实，未扩大远程调查。最终修订草案 `$HOME/.cache/go-tour-i18n/tmp/zh-cn-privacy-source-final-draft.5lFziH7F/translation-privacy.en.draft.html` SHA256 `9924a8e841cdfe7b51bef8b5c4955cf95f870432de59836574e0ab0da0783d68`，中英文对照 `privacy-review.en-zh-CN.md`，隔离 parser carry=58、removed=0、added=14。仅剩实际访问日志规则及其他已启用广告供应商/相关配置待确认；保持现有隐私工程策略和 source approval 停点。

- 2026-12-21 维护者批准隐私披露页第三方脚本排除。依据 [Google 隐私政策 URL 规范](https://support.google.com/adsense/answer/10961370?hl=en)，Site release 对实际 covered `section#privacy` 所在的完整 `/translation/` 路由排除 `TOUR_ANALYTICS` 与 `TOUR_AD_HTML`，不根据 locale、fragment 或既往 consent 状态选择。既有 GTM 移除保留，并排除实际检查发现会写入抽样 Cookie、动态加载 Google 反馈服务的 HaTS (`/js/hats.js`)；正式 disclosure source/target、原有 reviewer evidence 与语言资产保持。复用已审核设置标签，将原按钮在生产 runtime 投影至无广告 Homepage `/#privacy-settings`，披露页提供同名普通导航链接；由原 controller 在适用 CMP 信号下显示按钮并处理撤回。无披露 coverage 的 locale 继续既有策略。本轮定向 HTTP 回归覆盖有披露、无披露、未覆盖三种状态及四门全站无广告语言，静态 GTM/HaTS 排除、普通路由注入及已有 controller 测试 PASS。隔离真实 Chrome 使用当前正式 Generation/Closure 所绑定的 zh-CN 项目页渲染字节，全部外部 HTTPS 请求阻断，以本地 CMP API fixture 测试此前同意、拒绝和未选择三种状态、fragment、强制消息 query、Tour Angular SPA 跳转及 Homepage 中实际撤回动作；隐私页未启动 consent 脚本或采集请求，普通广告/无广告路径按既有策略，撤回调用原 API 并暂停两家统计。此为工程隔离验收，未触及正式服务商数据或账号配置。仍待真实正式 Preview/HUMAN、CMP 后台隐私 URL、实际广告页 CMP 和 Production 公网行为核销；本项继续 open。

- 2026-12-24 发布进展：正式 Release 的 `/translation/` 包含已审定的 `section#privacy`，且已通过 Production 正文校验及 Browser gate。沿用 2026-12-21 的脚本排除与撤回隔离证据。CMP 后台隐私 URL、适用地区及真实同意、拒绝、撤回后两家统计和 Cookie 行为仍需对应生产证据，保持 `open`。已有站点一次性标准化迁移单列见 `DI-20261224-002`。

- 2026-12-26 工程复核：公开 Homepage、Tour 和有广告资格的文档页仍使用 12 月 24 日的 Basic 接线。GA4 受 CMP、TCF 与 `dataLayer` 联合条件约束，百度在未获自有用途双授权时不加载。两者均可能少计，尚无后台对照可量化影响。现行仓库模板改用 Google 官方区域默认值和 CMP 更新，保留百度独立授权及现有广告资格。隔离 Chrome 用公开脚本和真实 Tour 路由验证首屏加三次翻页各 4 个 PV 发送尝试，采集端点全部拦截。现有公开隐私正文第 65、68 槽须同步修订。发布前按 [生产统计配置](PRODUCTION_RUNBOOK.md#生产统计配置) 核实实际消息和后台配置、完成精确语言流程；发布后核对公开正文、真实请求、端点响应和后台入账。百度在缺少有效授权的访问上仍有覆盖缺口，保持 open。

- 2026-12-26 续接：候选模板保留 Google 区域默认和官方 CMP 更新，百度改为默认启动并只保存已确认的自有用途拒绝。清除同意或拒绝均恢复项目默认。此前“双用途同意后才加载”的结论适用于原接线。离线 Chrome 在无 CMP 回调的 Tour 会话中观察两家各 4 次 PV，后退、前进、刷新各增加 1 次。模拟拒绝后刷新无百度首载。采集端点由本地拦截，后台入账、实际地区与广告收入未核实。公开披露仍为旧版。按[生产统计配置](PRODUCTION_RUNBOOK.md#生产统计配置)补核百度 Web 默认处理依据、旧拒绝在新模板首访的保护及消息覆盖，完成两槽修订与正式发布验证后再核销。本项保持 open。

- 2026-12-26 最终产品决定与本地验证：百度无已知拒绝即默认启用，明确拒绝相关用途才停采。主动清除此前同意或拒绝均恢复默认，无需供应商回函。以[生产统计配置](PRODUCTION_RUNBOOK.md#生产统计配置)为当前接线说明。原候选模板将删除存储误判为恢复。已在同源双标签页区分明确写入与存储丢失，保留拒绝并丢弃停采期间的累计时长。隔离 Chrome 使用真实 Tour 与百度 Web 脚本、模拟 CMP 选择，验证删除和清空后无错误首载、停采中无新增百度请求、恢复无补发 PV。旧拒绝在首屏不可见的限制仍在。尚需核实实际消息和适用要求、两家配置与接收、匹配披露及正式上线效果。保持 open。

- 2026-12-27 隔离维护：原候选接线允许脚本触发清除，也未核对 PublisherTC 同意位与回调用途 1、8 是否一致，两者均可误清已知拒绝。副本已修复并通过 Node 及离线 Chrome 定向测试，覆盖真实浏览器输入、合成事件、冲突信号、调用失败、跨标签和刷新。沿用无已知拒绝默认启用、明确拒绝停采和有效主动清除恢复默认。此验证不代表生产配置已更新或供应商实际收数。按[生产统计配置](PRODUCTION_RUNBOOK.md#生产统计配置)另行核对运行接线与生产行为，保持 `open`。

- 2026-12-27 合入前复核：上述隔离修复最初只接受整字节编码，漏掉 IAB 公开样例中的 12 字符 PublisherTC 拒绝。已按自定义用途数严格核对整字节和 24 位两种零填充，复验拒绝停采、同步启动、刷新、跨标签和重新选择。公开样例及其合成变体仅用于离线验证，未取得新的生产回调或收数证据。保持 `open`。
- 2026-12-30 en-GB 隐私入口验收通过。在 [Learn 页](https://en-gb-go-dev.shuijingwanwq.com/learn/) 使用 `?fc=alwaysshow&fctype=gdpr` 展示已发布的欧洲法规消息。维护者在中文弹窗内经“了解详情 → 如果我想更改自己的选择，该怎么做？ → 隐私权政策”打开了[英文博客政策](https://en.shuijingwanwq.com/privacy-policy/)。以 en-GB Learn 页为来源请求[统一入口](https://www.shuijingwanwq.com/privacy/)返回 302，英文目标返回 200。Learn 页脚另有[项目隐私披露](https://en-gb-go-dev.shuijingwanwq.com/translation/#privacy)。
- 本次只确认上述入口和跳转。测试参数不能证明真实地区投放。维护者暂缓 GA4 与百度统计收数分析，选择前、拒绝、同意、撤回及回访时的请求、Cookie、跨页 PV 和后台入账仍待实测。V5 实际加载见 `DI-20261224-002`。

- 2027-01-01 工程候选（`20270101-en-GB-analytics-accuracy-001`）。V5 隔离复现异步拒绝前请求、重开即恢复、调查抽样 Cookie、异常就绪顺序漏订阅、离线初载及旧拒绝残留。V6 保留 GA4 Advanced，百度默认关闭，已核实范围时再按有效访客选择逐页判断。普通 Site 页移除 HaTS 引用。[生产统计配置](PRODUCTION_RUNBOOK.md#生产统计配置)列明边界。en-GB、zh-CN 各 158 条已激活路由在工程夹具中为 157 个控制器和 1 个完整排除。未更改正式语言和生产。两站披露第 65、68 槽须修订，另核 64、71。待独立工程复审、正式语言与审核、站点配置决策及迁移、真实地区及 HUMAN 验收。保持 `open`。
- I01 保留 Tour 单次点击可能触发 pushState 与 replaceState 的观察。无重复入账证据，不改导航或自动衡量。D01 当时待维护者核实实际 CMP 覆盖和历史选择、GA4 更新、当期百度脚本和插件、Cookie、跨页与最终入账。上轮生产验收约 77 次潜在测量机会，不能折算成真实 PV。保留生产运行检查，先以独立测试时段、测试出口及后台可用的内部流量识别对账，任何后台调整另批。

- **现行决定**　全部站点（含 zh-CN）统一 GA4，接受部分地区统计可见性下降。上文百度授权、恢复、插件、覆盖率及真实收数对照均已取消。仓库已移除相关运行逻辑，保留 Google 区域默认、CMP 更新、隐私设置及广告保护。D01 仍须维护者核实 Google 消息适用范围、历史自有用途是否另有消费者、GA4 选择前后及撤回、回访、跨页、Cookie 和实际入账。I01 观察保留。共享披露第 64、65、68、71 槽及 zh-CN、en-GB 对应正文尚待另批修订和独立审核。未操作后台或生产，真实验收前保持 `open`。

### DI-20261214-001：zh-CN Integrated Surface 的 Tour 上下文拒绝当前 Course SEO 术语绑定

- ID：`DI-20261214-001`
- 发现日期：`2026-12-14`
- 发现阶段/场景：HEAD `a0f5afed` 的 Learn/Docs SEO Reviewer Bundle 失败诊断。
- 问题描述：单独调用 exporter 组装 `integration/context-only-tour.json` 所用的 `ExportLocaleSurfaceReviewPackage`，返回 `welcome/1: glossary_sha256 is stale`。
- 暂缓原因：维护者明确暂缓 Learn/Docs SEO Reviewer Bundle 与该 Tour 阻断，本轮优先处理已激活内容的维护发布。
- 当前状态：`resolved`
- 后续处理/核销证据：只读探针 `/tmp/go-tour-seo-context-avgx1hc8/probe.log` 记录 Tour context export 失败。`locales/zh-CN/course-metadata.json` 的 `welcome/1` 绑定 glossary SHA `0f8c5619ed8288ae9df2a380b2b98d34df1e05d36e846517de36f0b75f218e96`，当时 `locales/zh-CN/glossary.yaml` SHA 为 `8274adcbf02829356d814a6bed6b77bf9e4508d850c0eed7efabd1fcbecbe54c`。
- 2026-12-20 本轮产品收口：2026-12-20 已实际核对当前 zh-CN Course SEO 103 条记录全部绑定当前 glossary SHA256 8274adcbf02829356d814a6bed6b77bf9e4508d850c0eed7efabd1fcbecbe54c（含 welcome/1）。Tour qc-016、Stage A 012 和真实全量 Integrated Review 已完成，review 唯一 failed finding 为项目页 structured 文案；原 Course SEO 绑定拒绝已消除，核销。

### DI-20261216-001：单次维护发布重复执行 Release 与共享资源完整校验

- ID：`DI-20261216-001`
- 发现日期：`2026-12-16`
- 发现阶段/场景：zh-CN Site v2 正式 maintenance retry 001，部署、EdgeOne purge 和 machine acceptance 已通过，browser acceptance 失败。整次执行耗时 67m55.882s。
- 问题描述：同一 sealed input `cfdcb0e32a57de1a1f171e0fd9cb938f8273aafa3483fdd5b59b2d82adad15fc` 的一次维护发布记录了 5 次完整 Release currentness 和 4 次 shared-assets freshness。Release 校验分别出现在 preflight、deploy、purge、machine 和 browser。共享资源校验出现在其中除 purge 外的 4 个阶段。
- 暂缓原因：发现时优先恢复 browser gate。维护者随后授权在下一次正式 browser retry 前实施单 locale maintenance 的有界优化。
- 当前状态：`open`
- 后续处理/核销证据：`$HOME/.cache/go-tour-i18n/tmp/zh-cn-publish.ZN5OsKXb/maintenance-production-retry-001.log` 第 2、64、138、218、274 行记录 Release 校验，第 22、83、237、293 行记录 shared public verification。后续须先核对各检查所绑定的可变输入和必要验证时点。
- 同目录 `maintenance-production-retry-002.log` 第 2、68 行记录两次完整 Release currentness，第 25、89 行记录两次 shared public verification。两次共享资源 SHA-256 检查均为 358/358。browser 在 `/doc/database/` 等待页面完成时失败，日志列出一个 Google 字体请求及两个 Funding Choices 请求。全程 22m22.002s。
- 有界修复以当前调用内的完整验收证明供相邻 browser 阶段消费。普通单次维护的完整校验次数在隔离 fixture 中由 5/4 降至 4/3，仅续跑 browser 由 2/2 降至 1/1。部署、purge 及远端变动 guard 继续独立执行。待正式运行核销，当前保持 open。
- 同目录 `maintenance-production-retry-003.log` 实证 browser-only resume 各执行一次完整 Release currentness 和 shared-assets public verification，共享资源 SHA-256 为 358/358。总耗时 10m36.073s，browser 在 `/doc/database/` 等待百度统计脚本时失败。全流程成功耗时及普通单次维护的正式运行对照待确认。
- 2026-12-20 本轮产品收口：已复用正式 maintenance-production-retry-010.log：browser-only resume 实际各执行一次完整 Release currentness、共享资源公网验证 358/358；Production Browser 与 maintenance 最终 PASS，browser 270.1s。普通单次 maintenance 尚待本轮正式发布核对 phase 次数/耗时及原安全 guard。继续保留 open，不重跑旧 Production。
- 2026-12-24 发布进展：正式 maintenance 已完成全部阶段。现有成功 receipt 记录阶段时点与共享资源证明，尚缺该次调用内各完整校验的执行次数及耗时明细，保持 `open`。已验收 sealed Build 如何进入统一编排另见 `DI-20261224-001`。
- 2026-12-30 en-GB 维护日志 `$HOME/.cache/go-tour-i18n/tmp/en-GB-publish.EJehTaH7/maintenance-production.log` 记录三次调用。按 `release currentness START` 和 `shared public verification START` 分别计数，首次为 3/2（第 1–99 行），续接 Machine 为 2/2（第 100–168 行），仅续接 Browser 为 1/1（第 169–210 行）。Deploy 和 purge 各执行一次，分别用时 190.9 秒和 66.3 秒。Machine 与 Browser 各自通过的那次分别用时 427.8 秒和 285.7 秒。普通单次连续成功的对照仍待后续正常发布提供。
- 首次 Machine 在 `/doc/modules/gomod-ref` 报正文不匹配。后续站点遇到同类差异，先比对源站和公网内容，再核对该主机的 Cloudflare 电子邮件混淆设置。续接后 Machine 通过，Browser 在首页拒绝已升级为 HTTPS 的外部链接。`6e14d160` 修正生产浏览器对外部锚链接单向升级的判定，复用原封包完成验收，未重放已通过的部署、刷新或 Machine。

### DI-20261217-001：zh-CN 只读 Browser 诊断遇到独立的外部 HTTP 403

- ID：`DI-20261217-001`
- 发现日期：`2026-12-17`
- 发现阶段：对正式 zh-CN 站点执行卸载监听器修复后的只读 Browser 诊断。
- 问题描述：`/doc/database/cancel-operations` 的移动视口收到 `https://ban.tangooserver.com/rtgban` 的 HTTP 403，现有 HTTP 检查按合同停止。具体请求归属和拒绝原因尚未核实。
- 暂缓原因：本轮授权针对已确认的 `unload` 诊断。发现独立阻断后保留证据并停止，现行 HTTP 验收继续生效。
- 当前状态：`resolved`
- 证据：`$HOME/.cache/go-tour-i18n/tmp/production-unload-readonly.I0gbGO/summary.json` 记录 URL 路径、状态、视口和覆盖范围。同目录 `browser.log` 保存原始结果。
- 2026-12-20 本轮产品收口：当前 Production positive-scope 网络合同与 ReleaseRegression.test_browser_required_scope_uses_declared_dependencies_and_exact_origins 定向 PASS。原 ban.tangooserver.com/rtgban 403 为旧独立外部诊断，未出现在封存产品直接声明资源；现行正式 gate 对必要请求及安全错误仍严格校验。真实 retry-010 Production Browser 与 Maintenance PASS，原阻断消除；外部服务本身是否仍返回 403 未重测。

### DI-20261217-002：zh-CN 项目介绍页的共享内容说明表达生硬

- ID：`DI-20261217-002`
- 发现日期：`2026-12-17`
- 发现阶段/场景：zh-CN Site v2 正式 Production PASS 后，维护者阅读线上项目介绍页 `https://go-dev.shuijingwanwq.com/translation/`。
- 问题描述：维护者指出现有译文“项目还会本地化导航、项目信息和其他站点共享内容。”难以理解，尤其是“项目还会”这一开头，容易被理解为尚未实现的未来计划，而非当前的多语言覆盖范围。“其他站点共享内容”也可能产生歧义。维护者已接受建议译文：“除了教程和文档，导航菜单、项目介绍及其他网站公共内容也提供相应的语言版本。”
- 暂缓原因：维护者同意并入下一次 upstream sync 后的正常产品更新与发布，不为单句译文单独 Build、Publish 或 Production。
- 当前状态：`resolved`
- 后续处理/核销证据：2026-12-17 维护者线上阅读反馈及明确接受的建议译文。当前仅登记问题及建议，尚未核对对应冻结英文原文和正式语言资产定位。下次同步时按实际 current source、target、产品状态及适用语言合同核实，优先精确修订受影响内容并完成必要独立审核、机器验证及正常发布；不得将建议译文视为已经正式接受的语言 evidence，不扩大到全页或全站重译。
- 2026-12-20 本轮产品收口：当前 High Integrated FAILED receipt SHA256 1ee2085f21cf8c99ea35b815f2d6fa8463a87084072360aea735cdcf91582721，唯一 finding 已正式 structured-land；新 receipt 96a40984cd34148a2884e8f4036f6a8dc3020f6702dc3118bbe34858d872bcc6.json（SHA256 619442eef1421b8eacf328f07d18d9b6bd45c123702e6e331e56c4fb03b985c1）由 Shell closure 492a07c2bbceb1ddb7dae22a808712ae065c851e7d4cd357273c50d2d7ff0e00.json 消费。隔离 current-generation reader 与项目页真实 renderer 通过；维持 open 至独立 successor Surface PASS 与正式发布。
- 2026-12-24 核销：独立 Integrated Surface `20261223-zh-CN-integrated-surface-full-rereview-006` 通过且无 findings（[正式 receipt](../data/locale-language/zh-CN/surface/20261223-zh-CN-integrated-surface-full-rereview-006.json)，SHA256 `5cdb60717b1b404f2f8c9f8c441f332b5af30f83c9c992277369935ff30751bb`）。正式 Release 的 `/translation/` 中 `#included` 明确写明“项目当前的本地化范围还包括导航、项目信息和本站其他公共内容。”，另句说明未来内容的加入流程。Production Machine PASS 校验了该 Release 的项目页正文摘要，满足独立审核和发布两项核销条件。

### DI-20261217-003：Site v2 维护发布后的 IndexNow 更新通知尚未确认

- ID：`DI-20261217-003`
- 发现日期：`2026-12-17`
- 发现阶段/场景：zh-CN Site v2 正式 Production PASS 后的搜索引擎运营检查。
- 问题描述：本次 sealed Release `zh-cn-20261216-083418` 的 sitemap 为 158 个 canonical URL，已通过源站和公网 machine acceptance；156 个翻译页面与另外两个 Tour 功能入口 `/tour/`、`/tour/list` 的数量关系正确。现行 maintenance 路径不自动执行 IndexNow submission；本次发布目录未发现对应成功提交证据，默认 `$HOME/.local/share/go-tour-indexnow/zh-CN/` 下未发现 key 文件，历史其他路径及实际 key 配置仍待核实。维护者查看 Bing Webmaster Tools 的 IndexNow 页面时只显示 Get Started 介绍页，无法据此确认提交历史。上述证据不等于从未提交、密钥不存在、服务失效或搜索引擎未收录。
- 暂缓原因：维护者同意先完成 V2-C1 上游差异评估，将 IndexNow 后续处理与本轮增量同步后的正常产品发布合并评估，不单独重跑 Production 或启动专项工程。
- 当前状态：`open`
- 后续处理/核销证据：2026-12-17 已核对正式 Release 的 `_content/site/release-content.json`、`$HOME/.cache/go-tour-i18n/tmp/zh-cn-publish.ZN5OsKXb/maintenance-production-retry-001.log` 的 158 routes machine PASS、retry-010 最终 Production PASS、`PRODUCTION_RUNBOOK.md` 与 `NEW_LOCALE_RUNBOOK.md` 的首次上线 IndexNow closeout 合同及现有 `indexnow bootstrap` 入口；维护者提供 Bing 页面截图。后续优先确认既有 key 和提交历史，复用现有正式提交能力；如确有必要，再单独获批评估最小增量提交方案，优先复用 BASE→TARGET 与实际已发布内容的 URL affected scope（新增、修改、删除；不把上游文件差异直接当作公开 URL 变化）。Site v1→v2 整体升级可评估一次提交实际更新后的完整 URL 集合；普通维护仅提交真实变化的 URL，纯工程变化不重复提交。IndexNow 属于非阻塞搜索引擎运营步骤，不改变 Production PASS，不以收录结果作为 gate；不默认生成新 key、重复全站 bootstrap 或新增状态机、队列、监控和持久化 authority。实际执行与核销以明确授权、现有正式合同及真实提交结果为准。
- 2026-12-20 本轮产品收口：本轮默认 zh-CN key store 仍不存在，未证明无历史 key。既有正式 bootstrap 仅提交完整 current sitemap，不提供任意增量 URL 入口；在新 Production PASS 后对比旧/新 sealed canonical route 及实际语言正文、SEO 资产差异，筛选新增/变更/删除公开 URL（纯 presentation 不计）。维护者核实既有 key/历史和授权 affected-set 提交方式后执行，保留 HTTP 结果；本轮未 provision、未提交。
- 2026-12-24 发布进展：新 Release 的 158 条 canonical routes 与 sitemap 已通过 Production Machine。仍无对应 IndexNow 提交成功证据，保持 `open`。
- 2026-12-30 en-GB 从 Site v1 升级至 Site v2。Google、Bing 的 sitemap 已在首次上线时提交，2026-10-06 的 IndexNow 首次提交覆盖当时的 105 个 URL（`DI-20261004-001` 已核销）。本次 Machine 验收通过 158 条路由及对应 sitemap，发布目录及维护日志中未见本次 IndexNow 更新通知的成功证据。保留为非阻塞运营事项，不据此推断收录状态或重做首次提交。

### DI-20261219-001：历史显式 QC teaching bridge 的 WS1 memo 性能断言未通过

- ID：`DI-20261219-001`
- 发现日期：`2026-12-19`
- 发现阶段/场景：普通精确 QC revision 的历史表示收敛及 current source-owned editor 定向回归。
- 问题描述：`TestQCTeachingBridgeWS1Lifecycle` 的旧显式 bridge 路径未观察到 memo reconstruction 命中。原 HEAD `2f54fc2e` 实测 baseline=8、memo_builds=8、memo_hits=0；本轮回归实测 baseline=6、memo_builds=6、memo_hits=0。测试仍在性能断言处失败。
- 暂缓原因：按维护者本轮验收边界，独立的旧显式 bridge 低频 memo 优化不扩大为新的任务。当前普通 registered Page QC revision 已改用 selected attempt 的 current source-owned codec，真实31项修订及第二次选中 WS1 后的 ordinary revision 均无需新显式 bridge 准入。旧性能断言保留，历史 reader 与必要安全验证继续保留。
- 当前状态：`open`
- 后续处理/核销证据：原 HEAD 日志 `$HOME/.cache/go-tour-i18n/tmp/learn-docs-revision-convergence.IP84I3M0/targeted-head-ws1-memo.log`；本轮 `$HOME/.cache/go-tour-i18n/tmp/systemic-revision.MeVbPJJH/targeted-final-legacy-source-v3.log`。同一轮 `TestPassedWhitespaceBridgeExactHistoryScope` 的独立资格及拒绝验证通过。若确有性能敏感的显式 historical bridge 正常消费者，按实际成本和现有 source-owned 路径再评估该 memo 缺口。
- 2026-12-20 本轮产品收口：原 WS1 memo assertion 和 exact historical reader 验证保留。现行 Learn/Docs qc-043 51/51 compatible、closure 已建立；本轮发布不依赖低频旧显式 bridge 性能调优。继续暂缓，避免扩展回归或降低断言。

### DI-20261222-001：Course SEO schema v1/v2 正常写入路径收敛

- ID：`DI-20261222-001`
- 发现日期：`2026-12-22`
- 发现阶段/场景：zh-CN Tour Surface 014 完整复评后的四页 Course SEO 精确 revise。真实 Bundle 准备返回 `course revise generation requires a schema-v2 base for zh-CN`。当日只读 inventory 核对 65 份 `locales/*/course-metadata.json`，其中 v1 为 11 份、v2 为 54 份。
- 问题描述：当前正式资产同时使用 v1/v2，正常维护需保留各自的语义和 exact currentness；生命周期的错误 schema 耦合已造成真实 v1 revise 阻断。本轮恢复 v1 precise revise 合同。
- 暂缓原因：维护者批准先完成当前 zh-CN v1 精确修订、完整 Extra High 复评和统一发布。接下来两门 Site v2 升级统一采用 v2，验证 canonical English description authority、Generation、独立 Review、revision、Closure、Surface 和交付。前三门语言架构收敛完成后，再计划迁移剩余当前 v1 资产。
- 当前状态：`open`
- 后续处理/核销证据：按 [Course SEO 规范](COURSE_SEO_METADATA.md#schema-v1兼容边界) 与 [Locale 路线图](LOCALE_ROADMAP.md) 确认顺序。迁移开始前重新核对实际 inventory、源/目标/术语及 semantic scope 影响、合法 carry 资格、必要语言生成与审核范围，按现有正式 gate 分批验收。所有仍为 v1 的当前资产均完成合法迁移且相应下游正常消费后，才收敛为 v2 唯一正常写入路径并删除已无当前消费者的 v1 writer。历史 v1 immutable evidence 及必要历史 reader 长期保留原字节和原审核身份。本轮仅记录规划并修复 v1 revise 阻断，schema migration、历史重放、重新评级和自动重生成均在本轮授权之外。

- 2026-12-30 在 `400158d0` 复核 65 份完整 Course metadata，每份均为 103 页，Page ID、顺序与 route 对齐。54 份 v2 含 en-GB。11 份 v1 均有对应 glossary 原件归档，当前页记录的 glossary SHA 与各自原件一致。zh-CN 已有语言策略且 Page source 对齐。ja-JP、de-DE、fr-FR、ko-KR、pt-BR、it-IT、es-ES、nl-NL、sv-SE、tr-TR 均待审定语言策略，每份有 welcome/2 的 Page source 差异，UI 还需处理英文差集。先随 ja-JP 首次升级完整迁移，前三门收敛后按路线图随升级分批处理余下九门，zh-CN 在独立维护窗口迁移。仅为当时的准备度，未授权或执行正式迁移。

### DI-20261224-001：统一发布入口复用已验收的 sealed Build 待实际验收

- ID：`DI-20261224-001`
- 发现日期：`2026-12-24`
- 发现阶段/场景：zh-CN 正式 Release 已消费 `zh-CN-release-build.ytZ8hcwl`。该 Build 的 `SHA256SUMS` identity 与 `release.json.input_build_sha256` 一致（`4f13caa18e5a3103c15fe96c624d31f1b3d580f9e3740d9a5cfbcde67dbb3f95`），封存内容清单字节一致。共享资源另有 `go-tour-shared-assets-20261224-e1492d14.shared-assets-execution.json`，结果为 `NO_CHANGES`、purge `SKIPPED`、验证 `PASS`。
- 问题描述：单站 `publish --input-build --build-identity` 已能复用 sealed Build；现有顶层 `production-release-batch.sh` 调用只接收 locale 的 `publish-batch`，尚无显式传入各站点已验收 Build 的路径。已经完成 Build 与 Preview 验收时，选现有顶层入口会再次构建内容，直接复用 Build 则仍需维护者自己串联共享资源步骤及后续发布。
- 暂缓原因：本轮正式发布已 PASS，维护者批准先登记规划，后续单独实施。
- 当前状态：`open`
- 后续处理/核销证据：优先让现有标准发布入口消费显式指定的 locale、sealed Build 路径与完整 identity，复用 [现行 Build/Publish 合同](PRODUCTION_RUNBOOK.md#current-site-release-contract) 校验已验收输入及其 currentness。直接消费原 sealed payload，保留必要二进制编译、封装与验证。由现有编排串联共享资源导出、验证和按差异发布，再进入现有站点部署、purge、Machine、Browser 及恢复流程。实际验收须证明传入合格 Build 后无需重新渲染已验收内容，`NO_CHANGES` 时无需重复发布共享资源，错误 locale、stale 或 identity 错配依原合同停止，既有 Preview/HUMAN、共享资源 freshness 及 mutation/CAS gate 继续生效。本轮未变更任何命令或执行流程。
- 2026-12-30 en-GB 单站发布复用已通过 Preview 自动及人工验收的 Build `9d20048ec1a4fe58dcd6d10c6d5bb8fe78acf84bd33af87a85b1ec333d124067`。统计引用安装后重新 Publish，`release.json.input_build_sha256` 与原 Build 一致，随后单独执行 maintenance。该单站路径已实际通过。
- 复核 `400158d0` 的 `scripts/production-release-batch.py` 与[确定性发布合同](DETERMINISTIC_STAGE_COMMANDS.md)，顶层新发布和 publish-batch 已支持每个选定 locale 显式传入 `--sealed-build <locale>=<SHA>=<directory>`。前述缺口为发现时状态，直接复用现有实现。单站分步发布未证明顶层编排实际消费，保留 open 等待下一次正常发布的验收证据。

### DI-20261224-002：已有站点统计同意配置的一次性标准化迁移

- ID：`DI-20261224-002`
- 发现日期：`2026-12-24`
- 发现阶段/场景：zh-CN 正式发布收口。项目已具备共享 `scripts/analytics-consent.html` 和 `TOUR_ANALYTICS` 注入合同，已知旧统计注入及本次 zh-CN 接线证据见 `DI-20261213-002`。
- 问题描述：已有站点的统计输入和 CMP 配置按各自服务维护，统一模板的迁移范围和各站点实际配置尚需逐一核对。逐次随语言升级手工拼装接线会重复同一工作，也增加错配站点身份的机会。
- 暂缓原因：维护者批准单独规划一次迁移，本轮仅登记，保留现有生产配置。
- 2026-12-30 工程进展。仓库已提供[单站检查、接入、生效核验和未加载撤销](PRODUCTION_RUNBOOK.md#站点级统计引用)，共用现有身份、前驱及发布入口，增加其他待加载服务保护。隔离验证覆盖 unit 直接引入与 drop-in 两种形态。沿用维护者已核实的 zh-CN V5 上线事实。当前 en-GB 及其余站点未在本次工程中迁移，生产 inventory、逐站授权、实际加载和真实验收仍待完成。无流量因果结论。
- 当前状态：`open`
- 后续处理/核销证据：先按实际生产站点 inventory 核对各自 `EnvironmentFile`、现用统计服务及标识、原生或独立 CMP 标记、消息适用范围、广告资格和披露覆盖。复用 [现行统计同意合同](PRODUCTION_RUNBOOK.md#生产统计配置) 及共享模板，保留各站经核实的 GA4、CMP 及广告输入。缺失或无法确认的配置由维护者核实，实际标识及完整环境变量值留在既有配置管理位置。按批准范围一次性迁移，以现有发布路径逐站确认必要的 restart、缓存及真实浏览器证据，覆盖适用时的选择前、拒绝、同意、撤回、跨页和披露路由脚本排除，保持既有无广告策略。后续语言沿用同一配置方法。核销需有实际 inventory、迁移结果及站点级验收，模板存在只证明接线能力。本轮未读取或改写线上环境文件、站点统计标识、服务商设置或生产配置。
- 2026-12-30 en-GB 生产迁移完成。`92b37b89` 提供的单站入口在 `go-tour-en-GB.service` 上依次返回 `READY`、`INSTALLED_PENDING`、`PENDING`。新封包 `go-tour-release-20261230T123746Z-en-GB-92b37b89` 完成 maintenance，Deploy、purge、Machine、Browser 均为 PASS，共享资源公网校验 358/358。维护者确认生产人工检测通过。
- 发布后 `python3 -B scripts/production_analytics.py verify --locale en-GB` 返回 `ACTIVE`、`runtime=overlay`、`reload=no`、`mutation=none`。`prior` 与正式结果的 `INPUT_IDENTITY` 一致，均为 `5b990308495c1df65f2326fd4a99a730f5b8f5934228a72e641f59ebf2d7e807`。正式结果见 `DI-20261216-001` 所列 en-GB 日志同目录下的 `<封包目录名>.maintenance-production-result-<INPUT_IDENTITY>.json`。zh-CN 和 en-GB 已加载 V5，其余站点迁移及 `DI-20261213-002` 的真实收数验收仍待完成，保留共享基础配置。
- 2027-01-01 V6 候选单站切换完成隔离验证。按冻结模板继续识别 V5 ACTIVE。现有入口增加显式前驱、单站引用交换、未加载撤销及其他站点待重载检查。旧版不再允许新安装。新旧输入共存不改变已加载服务。尚未检查真实源站现状或安装新版。两站迁移、其余站点 inventory、发布及生产核销均待执行，保持 `open`。
- **现行迁移范围**　取消 V6 双统计候选和所有百度迁移要求。仓库已按[共享版本合同](PRODUCTION_RUNBOOK.md#共享版本与旧统计退役)限制首发和维护目标为 GA4，保留 V5 精确前驱及旧基础共存。zh-CN、en-GB 的 V5 记录仍是历史实际加载证据。其余站点不推定现状。待独立工程复审、适用披露和语言门槛满足后，由维护者盘点各站、逐站授权、切换、用新 Publish 完成 maintenance 并核实 ACTIVE、缓存、实际页面和 HUMAN。后台配置及真实测量见 DI-20261213-002，保持 `open`。
