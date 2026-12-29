# Integrated Surface Independent Reviewer transport

本合同属于 `go-learning/integrated-locale-surface/v1`，复用 [Site v2 Workflow](SITE_V2_WORKFLOW.md#locale-plan--integrated-delta-aware-surface--activation) 的语言判断与 existing `IntegratedSurfaceReceipt`。Bundle 是确定性 transport，不是新 receipt、语言 authority、质量结论或 activation 授权。Generation / Reviewer 角色隔离、[共享模型配置](SHARED_TRANSLATION_UNIT_LIFECYCLE.md#五角色与执行成本)、A-only、currentness、provenance、machine validation、Surface、Production 与 HUMAN gate 均不改变。

## 唯一输入及分工

Maintainer Local terminal 基于 locale + prospective closure(s) 或 canonical current scope 导出及 current-check。标准命令矩阵见 [workflow](SITE_V2_WORKFLOW.md#integrated-surface-reviewer-bundle)。完整 current 附件满足 semantic 输入要求，Independent Reviewer 的 semantic RDC calls = 0。不得以旧 `surface-review reviewer-bundle` 代替本 transport。

Reviewer 首先检查 manifest schema/kind/lifecycle、scope identity/SHA、全部 inventory SHA/size、fresh exact-set、carried counts、glossary/Unified Review、source/target 及 composition context。缺项、损坏、identity 不符时返回 `INPUT_GATE=FAILED`、`LANGUAGE_JUDGMENT=NOT_PERFORMED`、`FORMAL_SURFACE_FINDINGS=NONE`；这不是语言失败，不生成 language-failed receipt、reopen、revision authorization 或 replacement。修复输入后使用新的 invocation/review_id。

## Bundle 内容与阅读顺序

1. `manifest.json` 与 `integrated-surface-scope.json`：scope 是 current canonical bytes；manifest 绑定 lifecycle、locale、scope SHA/identity、closures、glossary/Review、runtime refs、fresh/carried counts 和完整文件 inventory。
2. `fresh_review_required`：每个 entry 精确对应 scope 的一个 `review_required` asset，包含 exact asset ID/package/state、完整 canonical source 与 restored target、各自文件 SHA、source representation 及适用的 Snapshot/candidate/validation/finalization 或 structured Generation provenance。不得只读 path/SHA 代替正文。
3. `context_only_carried`：prospective package 中已 carry 的完整 source/target，供跨页面、导航、Homepage 与 Learn/Docs 比较。scope 仍保留全部 carried inventory；该 subset 的长度不代替 scope 的 carried count，不把 carried rows 重新升级为 fresh review。
4. `integration/` 与 `evidence/`：当前完整 glossary、独立 Unified Review及其 immutable archive、existing coverage、canonical route exact set、runtime/public identity 与 public first-party composition source。存在 Tour completed coverage 时，`integration/context-only-tour.json` 复用既有完整 Tour source/target、UI、article/Course SEO 与 first-party runtime/template context，仅供 integration comparison。该 context 的 legacy kind 不改变本 Bundle 的 Integrated lifecycle，也不要求重新完成 legacy Stage A/B/C 或重新给 carried TU rating。
5. `authority/`：本合同与既有术语规范。正常 execution/handoff docs 不新增为语言 semantic dependency。原始模型 Bundle refs 保留为 provenance metadata；供语言判断的完整 source、restored target、representation 与 generation record 已在本 ZIP 内，不要求 Reviewer 经 RDC 读取模型 archive。
6. `independent-surface-result.template.json`：使用原 receipt schema 与精确 scope；空 decision、review_id、reviewer_session、Markdown path/SHA 必须由真实独立审核与落地过程填写。模板不预填 PASS，不虚构 invocation 或 generation。

注意 scope asset 的 `source_sha256` 可以是 package/source projection identity；payload `source.sha256` 则绑定完整 concrete source bytes。二者用途不同，不可手改 scope 使二者看似相同。source representation 与已验证 closure 证明它们的正式关系。

`integration/effective-content-scope.json` 是 current checker 应用 source adoption 后的完整 registry；存在 shell adoption 时，Bundle 同时包含 selector、immutable adoption 与 source foundation。它解释历史 `data/site-content-scope.json` 与当前 Homepage/shared-shell inventory 的关系。existing coverage 与 prospective closures/route set 分别呈现，不能把待 activation 的 coverage 冒充已 activation。

### Tour 正文链接的交付目标

审核 Tour 与站点的链接组合时，先用 Tour context 中的 Page ID 和 route 定位正文。受保护的候选保留原始链接。正式交付的 `buildReleaseContent` 调用 `BuildLocaleProjection`，在完整候选校验后由 `projectPublicationTourLinks` 对派生课程应用已审核的目标映射。对照 ZIP 内的 `integration/internal/i18n/projection.go` 和 `evidence/internal/tourpolicy/policy.go`，按实际投影结果核对 Present、客户端 lesson 与预渲染页面的可见标签和点击目标。

例如课程正文的 `[[/][golang.org]]` 按当前映射指向 `https://go.dev/`。项目 Logo、首页导航和普通站内路由按各自的模板与 coverage 判断。不得从候选中的 `/` 直接推断最终目标，也不得将课程映射套用于全站。组合证据缺失或互相矛盾时，按输入闸门停止并报告具体缺口。

## 语言判断

本阶段在包内直接执行以下[责任规则](WORKFLOW_HANDOFF.md#上游原文与本地质量责任)，无需另取交接文档。对照精确来源、当前候选、组合上下文、glossary 和 locale policy 先判归属。不能仅凭字节异同定责。官方原有的技术、教学、示例、歧义、链接或语法、拼写、标点问题，候选忠实保留且未新增、扩大或改变问题，又无独立本地化义务时，只单列反馈，不写入 Surface finding。英语变体落实地区要求，不作通用英文校对。其他语言仍须自然正确，不照搬英文语病。项目自有 UI、SEO 等文案须核实技术准确性。并存的本地误译、地区规范违反或组合缺陷按实际 owner 分开报告，修订范围不得夹带官方勘误。归属不清或存在严重技术、安全等发布风险时报告影响并交回裁决，不擅改、不自动放行。

Learn/Docs Page SEO 使用 `page-seo:<正式 Page ID>` 的独立 asset 行。用该行的 canonical English description 和本地化 description，按 route 对照同 Bundle 的完整 English 正文、已验收本地正文和 glossary。只评审 fresh description，正文与未变化 description 按其既有 carry 证据提供语境。精确文案 finding 使用 `page-seo-language`，填写该行 ID，省略 TU artifacts，回到原 Generation session 的 Page SEO revise。HTML 或 Open Graph 接线问题仍属于 `surface-integration`。

逐一完整审核 fresh exact assets 的 source ↔ target 忠实性、中文或当前 locale 自然度、glossary、链接/markup/代码边界及实际组合一致性。`context-review-required` Homepage 必须同时读取完整 Homepage source/target、shared template、menus/resources/testimonials 等 shared structured context，以及 canonical/coverage/runtime/public/ads integration source。已有 Homepage Page A 仍是独立的 TU 判断；Integrated Surface 判断组合上下文，不伪造一次新的 A。

使用 carried context 检查跨 surface terminology、navigation、Homepage/shell 与当前/新增 Learn/Docs 的一致性，以及 coverage-aware routing、canonical/sitemap/public identity 和广告 integration 的实际 source composition。这里只审核输入所支持的语言与 integration contract，不声称已执行 browser、preview、Production 或 HUMAN acceptance。

carried 不重新逐项 rating。若组合检查确实发现 carried TU 缺陷，必须使用 scope 中原始 exact `candidate_artifacts`，按既有 `translation-unit-language` finding → shared reopen/revision/re-QC 路径处理；不得把输入失败伪装成语言 finding，也不得由 Reviewer 自行生成 replacement 后批准。

有真实未解决问题时，原 `decision=failed` / `findings` / `exact_findings` 合同照常执行；通过时 `decision=passed` 且 findings/exact_findings 为空。正式 Markdown evidence 必须来自真实 Independent Reviewer。Maintainer 落地后，`site-content surface-record --input ...` 继续重建 current scope，原样验证 session、scope、exact findings 与 Markdown SHA。Bundle-check PASS 从不代表语言 PASS。

## Reviewer result JSON wire contract

完整独立复评 scope 使用 `full_rereview: true` 和适用时的 `tour_review_id` 绑定本轮授权。Reviewer 按完整 `review_required` payload 执行独立判断，包括未变更、已通过机器资格的 registered structured 和 Page SEO 资产；`context-review-required` Page 保持正式 TU 的独立 QC、组合语义与 exact finding owner。Native Tour 的完整独立 Stage A 按该 review ID 已完成，其材料作为集成 context，继续检查实际组合语义而无需重复本轮已通过的独立 Tour 判断。完整资产覆盖及验收见 [完整独立语言复评合同](SITE_V2_WORKFLOW.md#完整独立语言复评覆盖矩阵与验收)。禁止把以往的 carried language 判断当作本轮新判断。Record 与 revision reader 继续消费同一 scope 和 existing owner；具体入口见 [Surface scope command contract](SITE_V2_WORKFLOW.md#surface-scope-canonical-command-contract)。

`independent-surface-result.template.json` 是既有 `IntegratedSurfaceReceipt` 的待填写输入，空数组不能代替下面的非空 finding element 合同。顶层只使用以下 exact JSON field names，不发明 unknown fields；`scope` 原样保留 Bundle 中的完整 `integrated-surface-scope.json` 对象，不自行重建或修改 inventory/identity。

| Field | JSON type / 含义 |
| --- | --- |
| `schema` | string，固定为 `go-learning/integrated-locale-surface/v1` |
| `scope` | object，Bundle 的完整 exact scope |
| `review_id` | string，真实本次 review ID，满足现有 identifier gate |
| `reviewer_session` | string，真实 Independent Reviewer session，不能复用 Generation 身份 |
| `decision` | string，正式判断只允许 `passed` 或 `failed`；模板中的空值不是判断 |
| `findings` | `[]string`，真实问题的摘要字符串数组 |
| `exact_findings` | object array，元素按下述 exact owner/finding 合同填写 |
| `reviewer_markdown` | object，exact shape 为 `{ "path": "...", "sha256": "..." }`，仅含 `path` 和 `sha256`；由真实 Reviewer Markdown 落地后的 repository-relative 路径和完整文件 bytes SHA-256 填写。使用 `data/locale-language/<locale>/surface-evidence/<review-id>.md` 等 receipt 目录之外的合法路径；`data/locale-language/<locale>/surface/` 为 JSON receipt 专用目录，不能保存 Markdown evidence。 |
| `identity_sha256` | string，Reviewer 不计算或填写 receipt identity |

Reviewer input/result 阶段 `identity_sha256` 必须为 `""`；只有 `surface-record` 成功记录时才生成该值。Markdown 的路径/SHA 由实际落地 bytes 确定，不得伪造 evidence。所有 placeholder 都必须在正式提交前由真实审核/落地结果替换。

每个 `exact_findings[]` 元素只有以下 wire fields：

| Field | JSON type / 含义 |
| --- | --- |
| `id` | string，现有 owner resolver 接受的 exact scope owner 标识/source path，不猜 route、target path 或任意 Bundle 文件 |
| `finding` | string，必须非空，描述该 owner 的真实问题 |
| `class` | string，可省略。新 judgment 使用本节列出的四种 class |
| `artifacts` | object array，可省略；仅 TU class 可携带非空内容 |

每个 `artifacts[]` 元素仅有 `snapshot_id`（string）和 `unit`（完整 object）。对 `translation-unit-language`，Reviewer 必须从 scope 中 exact owner 的 `candidate_artifacts` 原样复制完整 artifact，包括所有 nested fields；不要重建嵌套 `unit`，不要按路径或 Unit ID 拼接另一个对象，也不要编辑其 hash/attempt/source/candidate/validation/reconciliation 字段。该 class 必须有 non-empty exact artifacts；`id` 必须与所复制 artifact 的 Unit source path 一致。fresh reviewed TU 或合法 carried TU 都必须已在该 exact scope 中，随后仍由现有 artifact/current candidate mapping validator 验证。

`structured-surface-language` 的 `artifacts` 必须为空数组或省略，owner 继续遵守下文 mandatory shared composition rules；不能把 Homepage TU 或普通 context 文件伪装成 structured owner。`surface-integration` 的 `artifacts` 也必须为空数组或省略，owner 必须符合现有 fresh reviewed integration owner semantics，不借 carried context 任意扩大 scope，也不获得 structured revision authority。legacy empty/省略 class 只兼容原 structured finding wire contract，不适用于 TU；新 judgment 不推荐主动使用该兼容形式。

`page-seo-language` 的 `id` 必须是 fresh `page-seo:<正式 Page ID>`，`artifacts` 必须为空数组或省略。将该 ID 对应的 Page 交给 Page SEO revise，随后用新 closure 进行 affected Surface Review。 [Page SEO 命令合同](PAGE_SEO.md)

`decision=failed` 要求 `findings` 非空；提交的每个 exact finding 都须满足上述 class/owner/artifact 合同，同一 `id` 不得重复。`decision=passed` 要求 `findings=[]` 且 `exact_findings=[]`。`findings` 是摘要，`exact_findings` 是精确定位对象：不要求两个数组长度相同，也不要求 `findings[i] == exact_findings[i].finding`，不得额外施加 pairwise equality 约束。真实判断、Independent Reviewer、Markdown SHA、scope/currentness 和后续 finding routing 仍由既有 recorder/readers 严格验证；本文不创建新的 receipt/schema 或判断权限。

## Mandatory shared composition finding owner

fresh `context-review-required` Page 的组合判断包含同一 prospective package closure 下的正式 shared structured assets。当前 shell representation 注册的 shared template、menus、resources、testimonials 是这一关系的成员；身份沿用原文件路径和 package，不把 finding 改挂到 Homepage TU，也不新增第二份 structured asset。

recorder 与后续 finding reader 使用同一 owner resolver：fresh Page 必须带 exact `candidate_artifacts` 并绑定该 prospective closure；被指向的 shared asset 必须已在该 scope 的 carried inventory 中，绑定相同 closure 和 exact target SHA，且不带 TU candidate artifacts/UnitID。closure 的既有 historical structured reader 必须证明 accepted target、继承或直接的 Generation owner、冻结 Document 和完整输出。只有 registered `ShellExtractionContract` 的 `data`/非 Page 表示才提供 shared structured owner；普通 structured prose、ordinary carried context、runtime source 或任意 Bundle 文件不因此获得 finding authority。此关系不新增 scope 字段、不改 fresh/carried counts、不重写旧 scope/receipt，也不把 carried 资产重新逐项 rating。

`structured-surface-language`（兼容 legacy empty class）finding 继续要求 artifacts 为空，owner 的 TU `candidate_artifacts` 为空。finding ID 保持实际 shared 文件路径；`structured-export --task revision` 在 current Plan 中按 owner package + Document path 选择唯一 asset，仅该 asset 的 `TargetPath` 进入 Expected，其余 context-only。歧义、duplicate/unknown finding、owner/target/closure 漂移、伪装成 structured 的 Homepage TU 一律拒绝。`translation-unit-language` 的 exact artifact/reopen/re-QC 与 `surface-integration` 的 bounded engineering 路径保持不变。

### Shared representation successor 的 exact revision authority

正式 shared structured representation successor 采用后，普通 current scope/closure gate 仍要求该 asset 的 fresh Generation；不能在 Generation 前要求先取得新的 Surface judgment。已记录的 FAILED judgment 保持 frozen，仅可通过以下 predecessor 证明继续授权 exact revision，不把旧 scope 宣称为 current。

此路径只向显式 `structured-surface-language`、空 artifacts、无 TU identity/candidate artifacts 的 exact mandatory shared structured owner 提供 representation 例外；每个 finding 必须唯一解析 owner。原 receipt identity/path、独立 reviewer session、Markdown SHA 和 finding 均按原 reader 验证；owner 继续来自同一 frozen closure/Generation 与 Homepage composition anchor，不产生第二套 asset identity。

同一合法 FAILED receipt 可以混合 TU、structured 与 integration findings。`representationRevisionScope` 只为需要 shared representation successor 的合法 structured owners 提供 exact predecessor proof，不因共存的 `translation-unit-language` / `surface-integration` finding 拒绝整个 judgment，也不将它们转换成 structured authority；它们的原 finding、artifacts 与各自 lifecycle 完整保留。普通 structured finding 不获 representation 例外，仍须通过完整 scope 重建中的原 current/compatible 校验；最终 structured selector 只选择 structured findings 对应的 exact outputs。malformed structured finding、unknown class/owner、错误 package/lineage/target 仍 fail closed；必须至少存在一个合法 shared representation owner，不能凭 TU-only、integration-only 或普通 structured finding 获得该例外。全 receipt/native TU validation、registered shared composition 与整个 frozen scope equality 均不省略。

reader 必须以当前注册的 package + asset ID + Document path，沿 exact current shared representation head 验证 frozen Old → New Document、raw source SHA、released slot/binding lineage 和当前 dependency re-attestation（若需要）。允许 Unit ID 随 protected topology 改变，不用文本匹配或旧 Unit ID 相等代替 lineage。历史 accepted target 必须仍等于同一 frozen Generation/closure 的 target bytes 和当前 predecessor localized target；successor 不授权 target mutation。

revision 专用 predecessor projection 复用完整当前 Page A-only、package/source/membership、registry、structured owner、glossary/Unified Review、retained coverage/Tour、runtime/routes 检查。仅 exact finding owner 可暂缓由上述 shared representation lineage 引起的 Generation eligibility；同 closure 的其它 structured assets 必须相对于该 closure 的历史 owner 仍 compatible。重建的整个 predecessor closure 和 scope 必须与 frozen judgment **完全相等**。任何其它漂移一律拒绝。该 projection 不作为 current closure/scope PASS 返回、不进入 current-eligibility cache，也不能用于 record、activation 或 carry 旧 A。

此扩展复用 `go-learning/integrated-locale-surface/v1` finding 与 existing shared representation successor / dependency re-attestation authority，不新增 receipt/schema/状态机。Homepage Page/TU successor、ordinary stale structured prose、无 shared successor 的 stale scope 均不能使用此路径。

完整 Page A-only proof 中的 sealed checkpoint 按 [历史 representation context contract](CURRENT_TRANSLATION_AUTHORIZATION.md#checkpoint-中的历史-representation-context) 验证当时的 pointer/immutable receipt 绑定。合法 re-attestation 替换 current pointer 不等于原历史 evidence 丢失；只有 immutable exact lineage 能证明原 pointer SHA 时才能只读消费，不能用当前 successor 冒充原 evidence，也不能省略当前 eligibility 检查。

exporter 通过上述完整 finding validation 后，`previous/` payload 从同一 exact reviewed closure 的 frozen Generation 解码。`TargetPath` 是 structured output 地址，accepted bytes 由 Generation/closure hash 绑定，不要求同名文件落地；若存在不同的物理覆盖 bytes 也必须拒绝。这里不能再要求 predecessor closure 按新 representation 具有 fresh Generation eligibility，否则会在合法 finding selection 后重新形成循环。historical decoder 只提供 predecessor bytes，不授予 current closure PASS。工程修复改变已声明 Go implementation bytes 时，按现行 shared dependency re-attestation 合同重新执行完整 source/registry/topology 与 current eligibility 验证；仅 Go SHA drift 且语义重建一致时无需新认证。非 Go 合同或其他必要 authority 漂移仍按既有 gate 处理，不能改写旧 receipt/head、跳过语义校验或自动授予语言 acceptance。

revision 先验证完整 finding 与其 scope，再由当前 contributor registry 和 Document 构建资产清单。每个合法 finding 对应的唯一 TargetPath 进入 Expected，其余资产为 context-only。已安装 completion 的旧 closure 不作为第二套 revision baseline。上一节的完整 scope、Page 历史上下文及 predecessor bytes 校验仍适用。initial/delta plan 继续独立评估其既有义务。后续沿用 Generation、validation、独立语言审核、finalization、package closure 和 successor Integrated Surface。

这是 `structured-export --task revision` 的 accepted finding currentness 扩展，属于 modified formal CLI contract；第一次真实 export 必须重新执行 docs → implementation → direct contract tests gate，使用新 output path。普通 `surface-record` / scope / closure gate 不变。

### Shared Open Graph title successor

`go-learning/source-open-graph-title-mirror/v1` 扩展现有 Shared Representation Successor 的 request rule。使用 [同一命令合同和发布 CAS](SHARED_STRUCTURED_REPRESENTATION_SUCCESSOR.md#formal-command-contract-v3)。本规则只接收已注册的 `site-v2-shell / source:_content/site.tmpl`，`slot_ids` 须只含 Old 中唯一 `metadata/title` slot 的 ID。 `consumed_generation` 须是已持久化且消费了当前 head 精确 Document 的实际 Generation Reference。Revision ZIP 或尚未 import 的输出不能代用。

源 HTML tokenizer 在保留物理坐标的 template mask 上定位紧邻 `<title>` 之前的双引号 `<meta name="og:title" content="…">`。该 content 必须逐字节镜像 title。只将最后一个 `if` / `end` 内、` - ` 分隔符后的文字新增为 `metadata/og:title` slot。所有旧 slots、前缀、分隔符、模板动作、HTML 属性和 raw source 保持原字节。新 slot 按双引号属性规则校验，历史 reader 复核 exact delta 与冻结坐标，英语源值须 byte-exact round trip。 `released_atoms=[]`。其他 metadata 或非镜像模板不由此版本授权。

首次真实使用前按 Formal Command Contract v3 重读本节、共享命令实现和直接 CLI 测试。prospective 仅返回 plan。采用后使用原 FAILED finding 再导出新 revision Bundle，旧 Bundle 和输出保留原身份。保持既有 Generation、validation、closure 和独立 successor Surface 流程。

## Finding command contract / first-real-use

这是 `surface-record` accepted finding scope 及 structured revision owner/currentness 的 modified formal command contract。首次真实 record/export 前，必须按 [Formal Command Contract v3](WORKFLOW_HANDOFF.md#formal-command-contract-v3)重新顺序核对 current docs、implementation、direct CLI/contract tests；工程完成本身不授权真实执行。原 Reviewer Markdown/result 保持原 bytes，不创建 normalized substitute input。

| 字段 | surface-record | structured-export revision |
| --- | --- | --- |
| COMMAND / OPERATION | `site-content surface-record` / record independent judgment | `site-content structured-export --task revision` / exact finding-bound transport export |
| INPUT_KIND | 原 Independent Reviewer result JSON，空 receipt identity，原 scope、decision、findings、Markdown path/SHA | 已正式 recorded 的 FAILED Integrated Surface receipt；不是未记录的 Reviewer result |
| REQUIRED_FLAGS / FORBIDDEN_FLAGS | 仅 `--input <result.json>`；不接受 locale、finding、output、apply/record flags | `--locale <locale> --task revision --finding <receipt.json> --output <new.zip>`；不接受 apply/record |
| INPUT_PATH_CONTRACT | input、Markdown 与 scope refs 均为 repository-relative safe paths | finding/output 均为 repository-relative safe paths |
| STDOUT_KIND | 成功为新 receipt repository-relative path 的 JSON string；失败非零 | 成功写指定 ZIP，无新 JSON result；失败非零 |
| MUTATION_EXPECTATION | known：仅 immutable Surface receipt；不改原输入/evidence/closure/语言 artifacts | known：仅指定 transport ZIP；不 record、不 Generation/import |
| IDEMPOTENCE | 同 path+exact bytes 允许，不同 bytes 拒绝覆盖；每次完整检查 | 同 path+exact bytes 允许，不同 bytes 拒绝覆盖 |
| CURRENTNESS_CHECK | 重建 exact current scope；统一 owner/class/duplicate/artifact 验证；独立 session 与 Markdown SHA | 重验 receipt/Markdown/session 与 exact current scope，或上文 shared representation successor 的完整 exact predecessor proof；current Plan 中唯一 exact owner；其余 transport currentness 见 [structured contract](STRUCTURED_GENERATION_TRANSPORT.md) |
| PRIOR_OR_CAS | 无 prior/CAS flag；destination absent 或 byte-identical | 无 formal state CAS；destination absent 或 byte-identical |
| SUCCESS_STOP | 仅 recorded 独立判断，不自动 revision/export/activation | 仅 exact revision transport；未 Generation/import/closure |
| FAILURE_STOP / RECOVERY | 保留原 result/Markdown 与全部旧 artifacts；先修 exact blocker，不改 finding ID/class 或输入 | 保留原 receipt/transport；不改 owner、不扩大 Expected、不 fallback 到 TU |

## 已记录 finding 的恢复路径

`structured-surface-language` finding（兼容 legacy empty class）只有在 finding artifacts 和 owner `candidate_artifacts` 均为空时，才可进入既有 structured revision；`translation-unit-language` finding 使用 exact TU artifacts 进入共享 reopen/revision/re-QC。`surface-integration` 的 runtime、routing 或 public composition 缺陷由 repository engineering 在 recorded finding 的 exact predicate 和 bounded scope 内修复；即使 fresh anchor 是 Homepage Page/TU，也不因此授权 structured replacement 或 TU 译文修改。不得改写 finding class、receipt、Markdown evidence 或旧语言 judgment 来适配 exporter。

工程修复通过 targeted tests 后，由 Maintainer Local terminal 使用既有入口重建 successor Integrated Surface scope，继续 `surface-reviewer-bundle` → `surface-reviewer-bundle-check` → 新 invocation/review_id 的独立 successor review。scope/Bundle 必须按当前 runtime/public composition 与仍 current 的 package closures 重建，不手改冻结的 scope；复审完整 fresh exact-set 及该 finding 的组合关系，carried 仍仅作 context。原 FAILED receipt/evidence 保持 immutable，只有真实独立复审后的新 receipt 才能提供后续 gate 所需的 Surface 判断；工程测试本身不关闭正式 finding、不创建语言 Generation/QC/reopen，也不替代 Surface、activation 或其他 gate。此恢复路径复用现有 lifecycle/CLI，不增加平行语言状态机。

## 已消费 Surface finding 的精确撤回

`quality-check surface-withdrawal` 处理已经 export、尚未建立 Surface transport capability、尚无任何输出的普通 Integrated Surface Page revision。它只接受原独立 Reviewer 明确撤回其中一个独占一个 Unit 的 finding，且原 Reopen 至少还有一项可修订 finding。撤回不修改原 Surface receipt、Reopen、export 或候选。保持原 A 和同一前序 candidate、validation、attempt，不产生新判断。

Reviewer 必须提供原始 JSON 响应。必填字段为 `locale`、`review_id`、`reviewer_session`、`unit_id`、`candidate_sha256`、`original_finding_sha256`、`finding_disposition="withdrawn-reviewer-error"` 和显式 `replacement_finding=""`。finding SHA-256 计算自原完整 finding 的 UTF-8 字节。维护者从原独立 Reviewer 会话交接原件，CLI 核对原 Surface receipt 的 Reviewer session、既有独立角色、exact Unit/candidate/finding 和原件 SHA。Coordinator 的说明不构成此输入。

| 字段 | 命令合同 |
| --- | --- |
| COMMAND / OPERATION | `quality-check surface-withdrawal` 默认只读预检。加 `--record` 签发原分支终止及一次性 successor Reopen |
| INPUT_KIND / INPUT_PATH_CONTRACT | 原独立 Reviewer 响应 JSON regular file。绝对路径或相对当前目录的路径均可，最终路径项不得为 symlink |
| REQUIRED_FLAGS / FORBIDDEN_FLAGS | `--locale`、`--content-package`、`--batch-id`、`--manifest-sha256`、`--successor-batch-id`、`--evidence`、`--evidence-sha256`。两个 batch 处于同 locale/provider，successor ordinal 须空缺。禁止位置参数和自行指定 Unit、finding 或 predecessor |
| STDOUT_KIND / SCHEMA | JSON 对象包含 `termination`、`successor_reopen_id`、`recorded`。只读及 exact replay 均为 `recorded=false` |
| MUTATION_EXPECTATION | 预检无写入。record 先写既有 namespace 的 successor Reopen，再用既有 termination 文件发布唯一启用事实。发布成功前，孤立 successor Reopen 拒绝消费 |
| CURRENTNESS_BEHAVIOR / IDEMPOTENCE | 首次签发由共享 Reopen reader 验证 current Surface、原 A 和 exact artifacts，并核对原 manifest SHA、export-only inventory、所有 input SHA 和 Reviewer 响应。已有记录只允许相同 manifest SHA、evidence SHA、package 和 successor ID 的 exact replay，并检查已绑定文件 |
| PRIOR / CAS / CONCURRENT_MUTATION_BEHAVIOR | 使用既有 batch namespace lock。终止目标须缺席，首次发布前再次核对原 Reopen SHA 与整批 inventory。successor Reopen 已存在时只接受字节完全相同的预发布文件 |
| SUCCESS_NEXT_STEP / FAILURE_STOP | 成功后只允许用输出中的 `successor_reopen_id` 与指定 successor batch ID 按既有 exact Revision Export 合同导出剩余项。失败停止，先核对两个目标文件，发现漂移或未知状态时保留原证据 |
| RECOVERY / REPLAY | 预发布 Reopen 可按相同输入继续 exact replay。成功 Export 后相同 batch ID 或任何替代 ID 均不得再次导出。同一 withdrawn 分支的 successor 不可再次用此入口撤回 |

终止及完整 Reviewer 原件一同绑定在既有 `data/retranslation-terminations/<locale>/<batch-id>.json`；该记录还绑定原 manifest、原 Reopen 及 successor Reopen 的 path/SHA 与唯一 successor batch ID。后者沿用既有 Reopen 格式，ID 为保留前缀 `surface-withdrawal-` 加原 batch ID，普通 Reopen record 不可使用该前缀。successor 的 finding 和 Snapshot Unit 保持原样，只移去获准撤回的一项，后续导出、Bundle、Import、Process、Retry 与 QC 沿用原 exact-set 合同。涉及其它分支的冲突规则继续执行。

## Language quality attention transport

当前 Integrated Surface Reviewer Bundle 在既有 file inventory 中包含 `machine/language-review-candidates.json`，合同以 [统一 language audit](LANGUAGE_DEFECT_EXHAUSTION.md#正式接入合同首次真实使用前仍须-command-contract-gate) 为准。fresh 与 carried 都须通过 current deterministic gate；原 scope/receipt/finding schema 和 fresh/carried 角色不变。候选按 exact owner/可用 TU identity 定位，只作 `review-candidate` attention，不能自动 FAILED 或生成 finding。完整 source/target、Tour context、glossary 与真实 composition 仍必须审核。新 validator 暴露历史确定 defect 时停止 carry，走既有 recovery；不修改旧 judgment。
