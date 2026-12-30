# Locale Surface Review 规范

Locale Surface Review 是 TranslationUnit 之外的 locale-level 发布质量审核，由“Locale-level language quality review”和“Rendered surface acceptance”两个不可互相替代的阶段组成。前者完整比较可翻译资产的 source 与 target，后者在完整 preview 和 production 上检查组合后的页面。两阶段共同构成独立的 locale release gate。

## 与 Translation Quality Review 的边界

Translation Quality Review 继续只对 translation workflow 中的每个 TranslationUnit 执行 automatic validation、Candidate Snapshot、ChatGPT Quality Check、machine finalization 和 promotion。现有全 A、逐 TranslationUnit规则不变。

Surface Review：

- 不给 TranslationUnit 评级；
- 不生成或替代 TranslationUnit QC/finalization evidence；
- 不批准 promotion；
- 不允许用页面抽查替代完整 TranslationUnit Quality Check；
- 在 promotion 后的完整 locale 组合产物上阻止不合格 release 进入 publish 或 production。

两个 gate 必须都通过。若 Surface Review 发现 candidate 本身的误译、漏译或术语问题，必须创建 revision batch，并重新走 automatic validation、Quality Check、finalization 和 promotion；不得直接改 canonical candidate 来绕过 A-only gate。

完整 locale preview（`tour-i18n preview --locale <locale>`）是用于本阶段的 production-style Surface Review preview：它使用 HTTP Playground transport、正式 public canonical identity、robots 与 sitemap，但不注入 production analytics 或广告。带 `--id` 的 candidate preview 保持本地 SocketTransport 开发语义，不替代完整 locale preview。

完整 locale preview 在启动前会 fail closed：必须存在当前的 machine-readable A gate。它不解析人工 Markdown；缺失 gate 时先完成 A，gate 的正式输入发生变化时必须重新审核并重新记录。带 `--id` 的 candidate/development preview 不受此限制。

## 正式术语基线

`locales/<locale>/glossary.yaml` 是该 locale 全站的正式术语权威来源。审核 TranslationUnit 之外的公共 UI、首页、列表、metadata、runtime message 与 SEO 文案时，同样检查 glossary 的 `mandatory`、`preferred`、`forbidden` 和 `keep` 决策。

品牌或产品名称必须有 locale 显式决策。例如 `Go Playground` 可以由某 locale 翻译，也可以 keep；本规范不要求不同 locale 字面相同，但要求同一 locale 在正文、按钮附近说明、runtime message、首页和 metadata 中一致。未写入 glossary 的争议术语应先完成术语决策，不能由各页面临时决定。

Glossary 只回答正式术语选择，不能证明完整译文忠实、准确或自然，也不能替代 source ↔ target 比较。审核者必须同时读取 source、target 和当前 glossary。

前置 [Glossary Review](GLOSSARY_REVIEW.md) 判断 glossary 决策本身是否适合作为 authority；本阶段不能替代它。反过来，Glossary Review PASS 也不能替代最终 Surface Review：本阶段仍完整检查当前 glossary 在 UI、metadata、TranslationUnit context、Course SEO 与其他 surfaces 中的实际一致性，并判断完整 source ↔ target 质量。

### 生成与改写边界

已上线 Tour 首次升级时，已安装的原生 UI、Article 分别用 [换版与提交检查点](DETERMINISTIC_STAGE_COMMANDS.md#已上线-tour-换版与提交检查点) 的 `stage native-prepare` 和 `stage native-land`。源差集入口不依赖新 Stage A。独立 Surface finding 模式须固定实际送审 ZIP 的 SHA、Markdown 和批准字段。新一轮输入变化后重新核对相应 finding 资格。直接修订不签发 StructuredGeneration，不跳过 Structured planner、Stage A 或 Integrated Surface。新增 locale 的首次生产和已由 Structured 管理的 replacement 仍走原合同。

生成或修改 UI、首页、list、article metadata、runtime message 与其他 SEO 文案前，必须完整读取该资产的正式 source/context 和目标 locale 的完整 glossary，并执行 `mandatory`、`preferred`、`forbidden`、`keep` 的全部决定；不得抽样或只凭相邻 Page/module 推断当前 source 没有的上下文。目标必须是自然的目标语言，同时精确保留 Go、Go Playground、TranslationUnit、Page、Example 等项目/技术 identity，以及 `official`、`unofficial`、`affiliated`、`authorized`、`endorsed` 等身份边界。

普通 ChatGPT 可以生成这些 locale-level 语言资产，但正式 Locale Surface Review 必须由与该 locale Generation session 独立的 Reviewer session 执行；生成 session 不得审核并批准自己的本轮输出。Locale Surface Review 不必与 Glossary Review 或 TranslationUnit Quality Check 使用不同 reviewer session：同一个从未参与该 locale glossary、UI / metadata、TranslationUnit 或 Course SEO language generation 的 Reviewer session，可以先做 Glossary Review、TranslationUnit Quality Check 与 revision re-QC，再继续做 Locale Surface Review。若 reviewer 发现缺陷，必须把 finding 回流到 Generation session；reviewer 不得自行生成 replacement language content 后再正式批准。Generation session 修订后，维护者 Local terminal 默认完成既有 deterministic 落盘、validation、build 与审核材料重新导出；AI 按[Call-Zero-First](WORKFLOW_HANDOFF.md#call-zero-first-交接合同)提供完整命令并消费合法终态。材料 current 后，只要原 Reviewer session 没参与 replacement generation，它可以继续 re-review。具体职责与执行边界见 [ChatGPT 正式语言生成执行规范](CHATGPT_LANGUAGE_GENERATION.md)。

不得添加 source 未提供的背景、教程、解释、结论、保证或处方；必须保留原有逻辑、条件和顺序：possibility 不等于 requirement，hint 不等于 prescription。尤其 `Congrats` 等页面不得仅按模块主题自行补写内容。课程页 schema v2 description 的生成边界单独以 [课程页正式 SEO Metadata 规范](COURSE_SEO_METADATA.md) 为准：canonical English 阶段完整读取 Page source 做一次 semantic extraction；locale 阶段以该 canonical description 作为唯一 semantic-scope authority，并可利用当前 Page 完整 source/ready target、完整 locale glossary、locale identity 与 v2 contract 核对技术语义、正文术语与自然度，但不得重新选择摘要重点或增删 canonical description 的语义。最终 Surface Review 仍使用完整 source + canonical description + target + glossary + localized description 上下文，并由独立 session 完成。

## A. Locale-level language quality review

这是对 TranslationUnit 之外全部可翻译资产的完整语言质量审核。首次新增 locale 时必须逐项覆盖正式资产集合，不允许只浏览几个页面、只搜索英文残留或只依靠浏览器抽查。

### Deterministic 审核包导出

在 A 审核前默认由维护者 Local terminal 从 current working tree 生成完整、自包含审核包：

```sh
go run -mod=readonly ./cmd/tour-i18n surface-review export \
  --locale <locale> --output /tmp/<locale>-surface-review.json
```

该命令只机械读取并严格验证当前 glossary、**文件系统中**的 UI catalog、article metadata、ready canonical TranslationUnit target、course metadata、catalog 与 production public identity；它不调用模型、不作语言判断、不写 Markdown evidence 或 `.a-gate.json`，也不表示 Surface Review passed。包包含 glossary 原文、UI source/target 配对、article source/target 配对，以及按 Catalog 顺序的课程页完整材料。schema v1 Page 包含完整 source、完整 canonical target 和 localized description；schema v2 Page 额外包含 canonical English description、`source_description_sha256` 与 glossary identity，因此审核者同时看到完整 source、canonical description、完整 target、完整 glossary 和 localized description。包还包含 language registry/profile、Tour shell/runtime transport、project、SEO 的实际 source/context 文件（含 path、SHA-256 与全文）。其中 source context 还完整包含 `_content/js/playground.js`、按文件名稳定排序的 first-party `_content/tour/static/js/*.js`、正式 `_content/tour/template/*.tmpl` 与 `_content/tour/static/partials/*.html`；`_content/tour/static/lib` 的 vendored/minified third-party library 明确不进入审核包。目录扫描是 first-party source coverage authority，不另行复制 `initScript` 的 dependency list，因此新增同目录 runtime/template source 会自动进入 package。这里的“自包含”表示审核者能直接看到真正参与 runtime 和 shell/list/footer composition 的 first-party source，而不只是加载这些文件的 Go 调用。coverage reference 只能引用 package 内已经包含的实际 source/context，不能代替材料本身。若审核期间修改正式资产，必须重新导出；`record-a` 始终重新计算正式 current inputs，不读取 package 作为 receipt 或 authority。

导出 JSON 和 Reviewer ZIP 时，`--output` 必须指定新文件，已有父目录不得经过符号链接。目标已存在时停止并保留原字节。重新导出请另选文件名。

### Reviewer 上传 ZIP（推荐传输方式）

普通 ChatGPT Reviewer 不需要把 Remote Desktop Commander 当作大体量只读传输通道。维护者 Local terminal 默认从同一 current working tree 直接生成 deterministic Reviewer ZIP：

```sh
go run -mod=readonly ./cmd/tour-i18n surface-review reviewer-bundle \
  --locale <locale> --output /tmp/<locale>-surface-review-reviewer.zip
```

该 ZIP 是**传输容器，不是新的 review authority 或 gate**。它内部固定包含：

- `surface-review.json`：与 `surface-review export` 同一函数生成的完整自包含正式 package；
- `manifest.json`：bundle schema、locale、package SHA-256、正式 coverage，以及每份 authority 文档的 repository path / bundle path / SHA-256；
- `authority/AGENTS.md`；
- `authority/docs/CHATGPT_LANGUAGE_GENERATION.md`；
- `authority/docs/COURSE_SEO_METADATA.md`；
- `authority/docs/GLOSSARY_REVIEW.md`；
- `authority/docs/LOCALE_SURFACE_REVIEW.md`；
- `authority/docs/TRANSLATION_QUALITY_REVIEW.md`。

同一 working-tree 输入必须产生 byte-stable ZIP；ZIP entry 使用固定顺序、固定 metadata 与未压缩 payload，便于直接比较 SHA-256。bundle 不包含 secret、EnvironmentFile、IndexNow key、Cloudflare credential 或其他 Production secret。

维护者完成上述 Local terminal 导出与 current-check 后，把 ZIP handoff 给独立 Reviewer session。Reviewer 必须先读取 `manifest.json`，再完整读取 bundle 内 authority 与 `surface-review.json`；当 bundle 完整且 current-check 确认正式输入未变化时，不再通过 Remote Desktop Commander 重复搜索、读取或重建已经封装的仓库材料。附件不可读、hash 不一致、authority 缺失或正式输入已变化时 fail closed，默认由维护者 Local terminal 重新生成新 bundle，不以聊天记忆或旧附件补齐。

Surface、Glossary、Quality Check 与 Generation ZIP 共用同一个 deterministic ZIP/path/inventory primitive；现有 Surface bundle schema 与 CLI 保持兼容，历史 evidence 不迁移。所有 bundle 都只是 transport container，不是 semantic authority、receipt 或质量 gate。

`coverage.translation_units` 表示 exporter 在生成 package 前已机械加载并验证的完整 ready TranslationUnit set；Stage A 不重新给这些 Unit 做 A/B/C/D Quality Check。当前 package 为 Course SEO full-context 目的序列化完整 Page source/ready target；Example 不为重复 TU language re-QC 而额外复制为独立 Surface Review 对象。Reviewer 仍必须使用 package 实际提供的完整 Page context 检查 glossary、UI/metadata/Course SEO 与 ready target 的组合一致性，并按 package 的正式 coverage 给出最终 Stage A coverage。

### 正式审核输入

按[上游原文与本地质量责任](WORKFLOW_HANDOFF.md#上游原文与本地质量责任)逐项核对来源。上游问题单列交接，项目自有文案、本地化或组合呈现引入的缺陷仍按原 finding 类型交对应 owner。

公共 UI 至少使用以下三项不可缺少的输入：

- `internal/tour/ui/en.json`：公共 UI 的英文 source 与 message identity；
- `internal/tour/ui/<locale>.json`：待审核的完整 target catalog；
- `locales/<locale>/glossary.yaml`：该 locale 的正式术语权威来源。

必须按 message key 完整比较 source 与 target，同时核对 `plain` / `rich` kind、占位符和 markup identity。Catalog loader 的结构校验不能替代语言质量判断。

其他 locale-level 资产也必须结合其对应英文或 source identity 审核：

- `locales/<locale>/article-metadata.json` 对照当前正式 article 集合及各 article 的英文根级 `title`、`subtitle`；
- `locales/<locale>/course-metadata.json` 按 [课程页正式 SEO Metadata 规范](COURSE_SEO_METADATA.md) 逐页审核：schema v1 继续比较完整 Page source、完整最终 canonical target、当前 glossary 与 description；schema v2 同时比较完整 Page source、canonical English description、完整最终 canonical target、当前 glossary 与 localized description；
- 首页、导航、语言选择器、`/tour/list` 和 runtime message 对照其英文 catalog key、模板或稳定项目配置中的 source identity；
- Tour 的退出通知使用完整 plain message `execution.exited`、`execution.exited_with_status`（保留唯一 `{status}`）与 `execution.timed_out`。HTTPTransport 识别的超时属于产品文案，数字状态、SocketTransport 的原始诊断和用户程序输出保持原始内容；退出通知的分隔、词序及句末标点由 locale message 决定。共享 Playground 的 Site 消费者使用同一 bootstrap。
- 两个独立图片首页链接使用 `footer.home`，编辑器的符号翻页链接使用 `navigation.previous_page` / `navigation.next_page` 作为可访问名称。课页 `concurrency/7` 的 `/tour/static/img/tree.png` 由 `image.equivalent_binary_trees` 提供教学图像替代信息，原 Present Page 与图片 bytes 保持原有 source authority。反馈入口 `feedback.open` 的当前配置打开项目 GitHub Issues 列表，文案应准确表达该通用反馈渠道。
- SEO 可见文案对照生成它的英文/source 字段，并核对 locale、hostname 与页面身份。

如果无法确定某段 target 的 source identity，该项不能判定通过；必须先定位权威 source，不能凭目标页面猜测原意。

### 语言质量标准

对完整资产集合逐项检查：

- 忠实表达 source 的全部含义，无误译、漏译或语义弱化；
- Go 和项目相关技术含义准确；
- 遵守 glossary，且同一 locale 的术语和动作名称全站一致；
- 表达自然，符合目标语言的 UI、教学和 metadata 语境；
- 除 glossary `keep`、技术标识和其他明确保留项外，无未处理的英文残留；
- 不加入 source 没有支持的承诺、解释、品牌关系或其他无依据扩写；
- 富文本、变量、链接 label 和相邻文案组合后语义完整。

schema v2 课程页还必须逐页判断：localized description 是否忠实保持 canonical English description 的 semantic scope；canonical description 是否确实与当前完整 source identity 对齐；localized description 是否与完整 target 的实际内容一致；术语是否遵守 glossary；表达是否自然；是否存在 unsupported expansion、generic/duplicate 或 route identity 错配。generation optimization 不能用来省略任何 Page 或降低这一 full-context gate。

Glossary 一致但忠实度、准确性或自然度不合格时，语言质量审核仍然失败。

### A gate 记录与 freshness

维护者明确要求完整独立语言复评时，即使所有 current machine inputs 未改变，也使用新 Reviewer Bundle 和新的独立 review ID，完整重新判断本节全部非 TU 语言资产与 composition context，包括完整 UI catalog（含 List）、Article metadata、Course SEO、所有实际存在的 Other surfaces，以及完整 current Page 和 Example 的组合上下文；Tour-only locale 同样执行。模型与完整资产覆盖以[共享五角色模型配置](SHARED_TRANSLATION_UNIT_LIFECYCLE.md#五角色与执行成本)和[完整独立语言复评合同](SITE_V2_WORKFLOW.md#完整独立语言复评覆盖矩阵与验收)为准。已有的 A gate 和 Markdown 继续保持 immutable。普通 current eligibility 可以消费任一 exact-current v4 A；多个合法相同输入的 A 本身不构成冲突。完整 Integrated Surface 复评须通过 `--tour-review-id` 显式选择本轮新取得的 exact-current Stage A；首次 Production 的唯一 current gate 规则不变。

人工 A 通过后，保留正式 Markdown evidence `data/locale-surface-reviews/<locale>/<review-id>.md`，然后由命令记录同一 review identity 的 machine-readable receipt：

可先从刚刚上传且仍 current 的 Reviewer ZIP 生成仅含机械事实的 Markdown scaffold：

```sh
go run -mod=readonly ./cmd/tour-i18n surface-review evidence-scaffold \
  --locale <locale> --review-id <review-id> \
  --reviewer <reviewer> --date <YYYY-MM-DD> \
  --bundle /tmp/<locale>-surface-review-reviewer.zip
```

命令要求 ZIP 与当前 working tree 的 canonical export 逐字节一致，只填写 locale/review/reviewer/date、bundle/package hash、coverage、production state/public identity，并在 `first-production` 状态写入唯一标准 finalization placeholder。Reviewer 结论、findings、preview acceptance 仍保留显式待填写项；命令不会推导 `passed`、不会写 `.a-gate.json`、不会替代 `record-a`。生命周期结论只位于 machine-finalizable block，block 外不得出现 finalize 后会失真的 production `PENDING` 或“稍后验收”叙述。

```sh
go run -mod=readonly ./cmd/tour-i18n surface-review record-a \
  --locale <locale> \
  --review-id <review-id> \
  --reviewer <reviewer>
```

`record-a` 与 `stage tour-surface-record-a` 均要求同一 review ID 的正式 Markdown 是非空 UTF-8 普通文件，无未填的 `REVIEWER_TO_COMPLETE` 模板标记。维护者后续填写的 `OPERATOR_TO_COMPLETE` 可保留，首次上线的唯一 finalization placeholder 仍为必需。采用新 draft 时，先检查这些条件，再保存证据。工具只核实这些机械条件，A 判断仍由独立 Reviewer 作出。Reviewer 与已知 Generation session 必须分离，后续 Generation 也不得使用已登记的 Tour Reviewer 身份。

命令写入 `data/locale-surface-reviews/<locale>/<review-id>.a-gate.json`。其 schema 固定包含 `schema_version`、`locale`、`review_id`、`stage = locale-level-language-quality-review`、`decision = passed`、`reviewer` 和程序自动计算的 `inputs`；审核者不填写 SHA。inputs 始终覆盖英文与 locale UI catalog、locale glossary、article metadata、course metadata、完整当前 catalog/source identity，以及 `internal/tour/languages.go`、`project.go`、`seo.go` 的稳定 build-time 输入。

course metadata 为 schema v2 时，inputs 还绑定完整 canonical English source-description asset SHA 与当前 passed source-description review authority identity。因此 canonical asset 或其 current review authority 变化会使 locale A gate stale。course metadata 为 schema v1 时，这两个输入保持不存在；仅仅新增或修改全局 source-description asset/gate 不会使历史或新记录的 v1 locale A gate stale。

新记录使用 **schema v4**，继承 schema v3 registry/target projection，并嵌入 [Tour config projection](GLOSSARY_COMPATIBILITY.md)。v3/v4 从解析后的 `production/identity.json` 绑定目标 locale 稳定 public identity：`locale`、`production_hostname`、`production_public_url`。projection 使用固定 JSON encoding/hash；目标 profile 恰好一个且字段非空，缺失、重复、malformed 均 fail closed。仍不绑定 state、port、service、data-root、TLS、CDN、其他 locale 或 infrastructure-only 变化。

读取 A gate 时，目录与文件不能经符号链接，文件名必须与记录内 `review_id` 一致，JSON 字段必须精确且唯一。当前选择与显式指定 review ID 使用相同的证据检查。旧凭证仍按各自 schema 验证。

历史 **schema v1/v2** receipt 保持各自原语义：v1 继续比较整份 `production/identity.json`，v2 继续比较目标 locale public identity projection；默认都 exact-match 整份 `languages.go`。v1 永远不采用 v3 语义；v2 也不会自动升级，只有在原 gate 仍 exact-current 时显式生成独立 registry baseline，才允许后续按下文兼容性规则继续验证。旧 A receipt 本身不被改写或伪造。未知 schema 同样 fail closed。

`preview --locale <locale>` 只接受 locale 正确、passed、schema/stage 完整且该 schema 的全部 inputs 与当前仓库一致的 gate。缺失、malformed、wrong-locale、non-passed 或任何 input 不一致均 fail closed；后者明确视为 stale language review evidence/gate。目标 locale 的 hostname/public URL 或其他语言输入变化始终 stale。v2 未记录 baseline 时，`languages.go` 任意变化仍 stale；v2 有合法 baseline 或 v3 时，只允许下文定义的兼容 registry 变化。仅 `first-production → live` 或其他 lifecycle/infra-only identity 变化不会 stale。不要手写 JSON 或复用永久 `.passed` marker。

## B. Rendered surface acceptance

只有完整语言质量审核通过、已记录 current A gate，并且 TranslationUnit promotion、locale 配置、UI catalog 与 article metadata 已组成完整 projection 后，才在 preview 上执行本阶段；部署后再在 production 复核公网相关项目。浏览器检查用于发现组合、布局、交互、runtime 和部署问题，不能替代 A 阶段对全部可翻译资产的 source ↔ target 审核。

广告不属于 Locale-level language quality review，也不扩展为 TranslationUnit 或语言质量 gate。preview rendered surface acceptance 不要求真实 AdSense；首次 production 的最终 rendered surface acceptance 由 production browser automation 检查 loader、course-ad mount、请求机会、layout 与 SPA，filled/unfilled 均允许。Production visual blocking gate 已删除；非阻塞 post-deploy spot check 的边界见[生产运维手册](PRODUCTION_RUNBOOK.md)。本规范不重复广告实现、共享回归或广告失败隔离测试细节。

### Automated preview acceptance 与 visual HUMAN gate

完整 locale preview 必须监听带显式端口的本机 loopback HTTP origin。命令打印实际 URL 后运行正式机器入口：

```sh
go run -mod=readonly ./cmd/tour-i18n preview \
  --locale <locale> \
  --http 127.0.0.1:0

scripts/verify-preview-browser.py http://127.0.0.1:<port>/ <locale>
```

脚本从 `production/identity.json`、`data/tour-pages.tsv` 与 `internal/tour/languages.go` 读取权威 identity，fail closed 验证 preview loopback identity、正式 production canonical、关键 HTTP/SEO route、robots、完整 sitemap 及其全部本地映射、language selector、desktop/mobile rendered geometry、Run / Format / Reset、same-origin `/_/fmt` 与 `/_/compile`、SPA canonical/DOM 更新和 `/socket` 404。preview 不注入 production advertising 或 analytics；该入口不执行 AdSense、course-ad、production Playground Origin、CDN、TLS 或其他 production-only gate。

Canonical 分为不可混淆的三层：preview 原始 HTTP `GET /tour/` 返回的 shell 必须 self-canonical 为正式 production origin 下的 `/tour/`，`GET /tour/list` 同理使用 `/tour/list`，并且后者必须使用 locale UI catalog 中正式的 list title 与 description；preview 不加载 production prerender，因此原始 course route 返回 canonical 为 `/tour/` 的通用 Angular shell，不冒充 course-specific HTML。Angular 渲染后，`/tour/` 按唯一正式 route contract 跳转到 `/tour/welcome/1`，最终 pathname、`data-tour-rendered-route`、canonical、title 与正式 course description 必须精确对应该课程 route；`/tour/list` 必须保留一个、完整的 module/lesson directory，使用同一份 list title/description，且不重复正文。其他受检 course route 不允许意外跳转。Production raw course HTML 仍由独立 prerender gate 要求 course self-canonical 与正式 description；production raw `/tour/list` 同样必须由该 Chrome prerender 机制提供完整的 locale directory 正文、其自身 canonical、title 和 description，本 preview 规则不降低该 gate。

只有输出 `PREVIEW SURFACE ACCEPTANCE: PASS` 后才进入极小 **visual HUMAN gate**。人工只确认桌面与移动端整体排版观感正常，以及不存在自动 geometry 难以识别的视觉异常；不得再次人工检查 canonical、sitemap 数量、Run / Format / Reset、SPA、`/socket`、language selector URL 或脚本已覆盖的 desktop/mobile overflow。自动化不能替代 A 阶段语言质量审核，visual HUMAN gate 也不能替代自动验收。

### 1. 公共 UI 与页面 shell

- UI catalog 渲染时无英文 fallback、缺失文案、错误 rich markup 或占位符泄漏；
- header、footer、版权、项目链接、状态/提示、错误页及所有公共文案显示正确；
- 同一动作和概念在不同页面使用同一 glossary 决策；
- 文案没有被截断、遮挡、溢出，标点、空格、大小写与目标语言习惯一致。

### 2. 首页与课程入口

- `/` 的标题、项目介绍、状态、语言版本、链接说明、发布时间/开发态 metadata 和 footer 正确；
- `/tour/` 的首屏、课程标题、说明、开始/继续入口及特殊 welcome 页面正确；
- 首页与课程入口对项目身份、官方/社区属性和目标语言的表述一致。

### 3. `/tour/list`、导航与语言选择器

- `/tour/list` 的 locale-level heading、独立页面标题与 description、module/lesson 标题及说明、列表层级和链接目标正确；其 title/description 的正式 source 是英文 UI catalog `tour.list_title` / `tour.list_description`，不是 `course-metadata.json`；
- 上一页、下一页、目录/列表入口、页面计数和 footer 在首/中/末页面都正确；
- 语言选择器显示名称、顺序、当前语言状态与 URL 正确，不把其他语言的译文混入当前 locale；
- 键盘、鼠标和触摸操作的基本跳转可用。
- 独立图片链接及符号翻页链接具有相符的本地化可访问名称，链接目的地与实际导航动作一致；教学图像的替代信息与图示及正文一致，反馈入口的本地化名称与真实打开的目的地一致。

language registry 是 build-time 输入，因此新增 locale 的首次 production Surface Review 只验收**新 locale → 已有 locale**：新站自身必须渲染当前正式 registry、正确标示 current language、链接已有 production locale，并保持 English 指向官方 Tour。**已有 locale → 新 locale** 采用 eventual consistency：旧 production release 无需在新 locale 上线当天立即显示反向链接，也不得因此单独重跑旧 locale 的 Quality Check、Final Review、Surface Review、publish、deploy、CDN purge 或 production final；旧 locale 会在下一次正常 release 时自然获得当前 registry。

### 4. 编辑器、动作与 runtime message

- 编辑器周边标签、帮助文案和按钮显示完整；
- Run、Format、Reset 的用词与 A 阶段审核通过的 target 一致；
- Run 返回的运行中、成功、程序退出、编译错误、网络错误等可见 runtime message 正确显示；
- Format 与 Reset 实际生效，状态反馈明确，不因文案长度破坏编辑器布局；
- preview 浏览器 Network 中 Run / Format 使用 same-origin `/_/compile` 与 `/_/fmt`，由 preview handler 代理到真实 Playground；production 浏览器继续使用正式 Playground endpoint，CORS Origin 为当前 locale 的精确 production origin；两者的 `/socket` 均不被启用。

### 5. SEO 与 production 可见身份

- HTML `<title>`、description、可见 heading、Open Graph/其他已实现的 SEO 字段与审核通过的 target 及当前页面一致；
- canonical/public host、`html lang`、首页和课程 URL 正确；`/`、`/tour/`、`/tour/list` 与每个 `/tour/<article>/<n>` 课程页均使用当前 locale production origin 下的自身正式 URL，不合并页面身份；
- `robots.txt` 指向当前 locale 的 sitemap；sitemap 包含当前正式集合，所有 URL 使用正确 host、无重复并返回预期状态；
- 页面不泄露 development、其他 locale hostname 或旧域名。

### 6. 桌面与移动端基本检查

- 至少在一个桌面 viewport 和一个移动 viewport 检查 `/`、`/tour/`、`/tour/list`、一个普通课程页和一个带编辑器的课程页；
- header、导航、语言选择器、正文、代码编辑器、按钮和 footer 可见且无重叠；
- 长译文可换行，横向滚动只出现在预期代码区域；
- 移动端长代码 / 长 `pre` 布局的固定回归页面为 `/tour/moretypes/1`，各 locale 只需替换 production hostname；已验证示例为 <https://ja-go-dev.shuijingwanwq.com/tour/moretypes/1>，用于确认长代码课程页不会横向撑破整个页面；
- 移动端能完成基本导航，并真实执行一次 Run、Format 和 Reset；
- 主题切换及已有的明暗模式图标/可见文本不因 locale 失效。

## 审核时点

每次新增 locale、公共 UI/首页/list/metadata/SEO 文案变更、glossary 决策影响表层、runtime message 变更，或上游同步改变可见页面组合时，都必须重审受影响范围。首次上线必须执行完整清单；日常维护可以按变更影响重审，但不得省略所有共享 shell 和导航的一致性检查。

## Evidence 与最终结论

每次正式 Surface Review 的最终 evidence 固定写入：

```text
data/locale-surface-reviews/<locale>/<review-id>.md
```

`review-id` 必须在该 locale 内唯一且可稳定引用，建议使用 `YYYYMMDD-<purpose-or-release>`。Evidence 是人工审核记录，不新增 JSON schema，也不冒充自动 validator 或 TranslationUnit review evidence。Markdown 至少记录：

- `locale`；
- `reviewed commit/release`：被审核 commit，以及 preview 或 production release identity；
- `glossary identity`：glossary path 与 SHA-256；
- `UI / metadata identity`：英文和目标 UI catalog、article metadata 及其他被审核 locale-level source/target 的 path 与 commit 或 SHA-256；
- `language quality review result`：完整范围、结果与问题；
- `preview acceptance result`：preview identity、环境、覆盖范围、结果与问题；
- `production verification result`：production release/URL、环境、覆盖范围、结果与问题；首次 production 同时记录按生产运维手册完成的轻量广告确认；
- `reviewer`；
- `date`；
- `decision = passed | failed`；
- `issues`。

首次上线时，A 阶段与 preview acceptance 都通过后才可进入 publish 和首次部署；此时可以先维护同一路径的工作记录。machine-finalizable block 外的人工文本不得维护会在 finalize 后过期的 production `PENDING`、production verification 或最终 decision 状态。production machine/browser/final decision 的唯一可变正式区域是下述 placeholder，且仅由 finalizer replacement 管理；最终 evidence 不得把尚未执行的 production 复核写成通过。

未来 `production_state=first-production` locale 的 pre-production evidence 必须在 `surface-review record-a` 前保留下面完整且唯一的 machine-finalizable placeholder；首次生产的无 mutation preflight 与正式 finalize CLI 都会 fail closed 检查它。不得提前填写、复制第二份或改写 marker。正式 first-production finalize CLI 只会替换这一精确区域，不会解释或修改 Stage A 的人工语言审核内容：

```text
<!-- first-production-finalization:start -->
- production receipt identity: `PENDING`
- production machine acceptance: `PENDING`
- production browser acceptance: `PENDING`
- unresolved production blocker: `PENDING`
- overall final decision: `PENDING`
- decision: `pending`
<!-- first-production-finalization:end -->
```

Surface Review 只使用 `passed` 或 `failed`，不采用 TranslationUnit 的 A/B/C/D。任一必需阶段存在未解决阻塞项时，最终 decision 必须为 `failed`。

## 缺陷回流

先区分上游、项目英文与 locale 责任。发现共享英文疑点时保留原包和失败原件，暂停受阻 Stage A。由 Coordinator 按[共享英文文案质量维护与共同登记](REPO_LOCAL_FROZEN_SOURCE.md#共享英文文案质量维护与共同登记)确定范围。不得用 locale replacement 单独纠正共享技术含义，或将 Surface failed 当作共享英文审核失败。登记并恢复当前资格后，重新导出完整 current package，由独立 Reviewer 使用新 ID 重审。原判断不得改写或转绑。以下本地修订只处理 locale 自身的缺陷。

- TranslationUnit candidate 缺陷：回到 revision batch，完成全套 A-only 链后重新 projection 和 Surface Review。
- glossary 决策缺失或冲突：先归档原 bytes，Generation session 更新完整 glossary，独立 Reviewer 重新完整 Review PASS。按 [Glossary Compatibility](GLOSSARY_COMPATIBILITY.md) 判定 exact scope；旧 TU A 只经 verified lineage 继承，受影响表层必须修订并取得必要独立审核。
- Course SEO localized description 语言质量缺陷：它不属于 TranslationUnit 缺陷；identity stale 时按 Course SEO workflow 由 Generation session 产生 refresh 所需的新 description，identity current 时由 Generation session 产生明确 revise subset；维护者 Local terminal 默认把 strict result 落盘并运行 `course-metadata refresh` / `revise`，机械更新所选 description 与真实 provenance，最后回到未参与 replacement generation 的 Reviewer session 重审。
- UI、首页、list、metadata 或其他 SEO 缺陷：由 Generation session 产生修订语言内容，维护者 Local terminal 默认完成资产落盘、validator / current-check 与重新导出，再由未参与 replacement generation 的 Reviewer session 重审受影响范围。
- 共享英文 UI source 新增 key 或修订源文案时，先按[项目 Tour source 维护](REPO_LOCAL_FROZEN_SOURCE.md#已采用-source-projection-的项目-tour-文案和呈现维护)完成 source/corpus 登记，并取得完整 current Unified Glossary Review。若既有 target 尚缺新 key，严格的 full Surface exporter 此时应拒绝生成 current package。沿既有 locale-level 资产直接修订合同，由同一 Generation session 完整读取当前 English catalog、原完整 target catalog、相关实际消费 source/context、当前完整 glossary 及已有 finding evidence，产出仅修改获批 exact keys 的完整目标 catalog，维护者完成正式落盘及现有 validator。之后才能重新导出完整 current Surface package 交独立 Reviewer。现有已上线 locale 按维护计划分别补齐此 source delta；严格 catalog 覆盖及审核 gate 保持有效。

Surface finding 回流可用 provider-neutral transport，避免 Generation session 重新扫描仓库：

```sh
go run -mod=readonly ./cmd/tour-i18n generation-bundle locale-export \
  --locale <locale> --task surface-replacement --review-id <review-id> \
  --output /tmp/<locale>-surface-replacement-<review-id>.zip
go run -mod=readonly ./cmd/tour-i18n generation-bundle locale-check \
  --bundle /tmp/<locale>-surface-replacement-<review-id>.zip
```

它绑定指定 evidence 与 current full Surface package，只用于生成 replacement；不允许 Generation session 批准 finding，bundle 本身也不自动修改任何正式 asset。Generation 产生 replacement 后，维护者 Local terminal 默认按正式 validator/lifecycle 落盘、完成所需 build 并重新导出 Reviewer bundle；AI 提供完整命令并消费合法 terminal evidence，再由原独立 Reviewer re-review。promotion、build、preview / publish / Production 与最终 Git commit / push 均保持为维护者 Local terminal 的成组操作。
- production-only 的 CDN、TLS、Origin、缓存或响应问题：按 [生产运维手册](PRODUCTION_RUNBOOK.md) 修复并在公网复核，不改写 TranslationUnit 审核结果。

只有 A 阶段与 preview acceptance 均通过时，首次 release 才能进入 publish / production；只有 production 复核也通过、最终 evidence 为 `decision = passed` 时，才能宣告 locale 正式上线。

## Schema v3 registry 精准 freshness

Site v2-B 后新 `record-a` 写 schema v4，完整继承本节 v3 registry 规则，并新增 [glossary compatibility / Tour config projection](GLOSSARY_COMPATIBILITY.md)。本节对历史 v1/v2/v3 registry 的权限边界保持；glossary/config freshness 则组合新的独立 evidence，不能凭 registry baseline 豁免。

v3/v4 receipt 保存整份 `internal/tour/languages.go` SHA-256、目标 locale/official English/profile review projection，以及记录当时全部 registry entries、既有 runtime profiles（含引用声明）、非 registry/profile variables 和 shared declarations 的结构化 baseline。whole hash 变化时，目标 projection、每个旧 entry/profile/variable 与 shared runtime 必须原样存在；新增 variables 由新增 profile 实际引用，且 current registry 严格 compatibility check 通过，才保留原语言结论。

compatibility check fail closed 验证 registry/Production locale 和 URL唯一、HTTPS root、community public identity exact join、全部 runtime profiles、无 orphan、唯一 official English 和 English-name 顺序。live 必须在 registry；尚未进入 registry 的 first-production identity 不阻塞其他 locale，但目标 locale 自身仍须完整 registry/profile。后续只允许全部旧 entry/profile/runtime 不变的完整 additive entry/profile/referenced variables。任何旧 locale 名称、URL、profile、引用声明或 selector 语义改变均 stale。UI/article/Course/catalog/source identity 仍 exact；glossary 和 project/SEO 仅可通过 V2-B 独立 evidence 组合兼容，不能借 registry 规则豁免。

历史 schema v1 receipt 始终按原 exact hash 语义解释。历史 schema v2 receipt 默认同样 exact-match；只有在 registry 修改前，对仍 exact-current 的指定 v2 gate 显式记录独立 baseline，后续才可使用同一套 projection + compatibility 规则。这不会改写旧 gate，也不会产生新的 A 结论。baseline 绑定旧 gate path/SHA、旧 `languages.go` SHA、当时目标 projection、全部既有 registry entry/profile/variable/shared-runtime 结构以及 Production identity SHA，且不可覆盖：

```sh
go run -mod=readonly ./cmd/tour-i18n surface-review check-a --locale <existing-locale>
go run -mod=readonly ./cmd/tour-i18n surface-review registry-baseline \
  --locale <existing-locale> --review-id <current-schema-v2-review-id>
```

该命令只接受仍按旧语义 exact-current 且 registry/Production identity 严格兼容的 schema v2 gate；schema v1/v3、已 stale gate、目标 projection 或全量结构 baseline 不完整、registry/profile 集合不闭合或第二次写入均 fail closed。未来检查还会重新验证 baseline 与 gate bytes、当前 projection 及 registry compatibility。Reviewer Bundle 继续包含完整 `languages.go` 和全部正式 Stage A 上下文；新 locale 自身仍须完整 Stage A、Preview 与 Production gate。

## Tour language attention v2

Tour Surface review-package / Reviewer Bundle 的当前 `schema_version=2` 增加完整 eligible Example source/target 与 language attention；UI、article headers、course descriptions、Page/Example 都使用同一 [formal locale policy](LANGUAGE_DEFECT_EXHAUSTION.md#正式接入合同首次真实使用前仍须-command-contract-gate)。Bundle 的 `language_attention` file Reference 指向 `machine/language-review-candidates.json`，独立于 authority 文件列表。候选不改变 Stage A 或 QC；必须完整审阅 source/target，不能只看 snippet。历史 v1 transport 保持历史事实，不能用作当前 v2 input。
