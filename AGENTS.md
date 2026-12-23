# 项目根目标与决策顺序

**Product Delivery First：**高质量翻译、正确稳定上线与可持续产品维护是根目标。复用 2026-12-17 zh-CN Site v2 Production PASS，以前三门语言的 Site v2 升级及维护作为共享架构集中收敛窗口，让后续 locale 复用稳定 normal path。第四门语言起原则上稳定维护共享基础设施，主要投入语言生成、独立审核、产品发布、流量和收入，并在必要质量/correctness 不变时最小化长期工程时间、人工步骤、Codex 消耗与维护成本。真实上线、流量和收入优先于 infrastructure completeness；维护者总体授权的必要系统性减法重构可暂缓本轮交付，以消除已证实的正常路径共享架构缺陷。具体按 [Stable Maintenance Mode](docs/WORKFLOW_HANDOFF.md#stable-maintenance-mode-与-infrastructure-admission) 执行。

**Single Maintainer / Single Machine First：**默认一名维护者、一台 Linux 电脑、串行执行与明确命令顺序。能用 deterministic sequence + precondition + stop rule 解决的问题，不为多用户并发、分布式、无人值守或 automatic recovery 增加复杂度。

**决策顺序：trusted/current checkpoint → existing normal lifecycle → exact affected scope fresh current work（必要时重新 Generation + validation + independent re-QC）→ smallest legal repair → bounded root fix → new infrastructure/recovery last。**重做 1～少量 Unit 通常比扩建 historical recovery 更便宜，必须正式比较；避免重复 Generation/QC 不是绝对目标。该顺序用于选择当前合法路径，前三门语言收敛窗口内已证实的正常路径共享架构缺陷仍须在总体授权内完成根因修复及验收，禁止反复 fresh work 代替根因消除。所有选择均须满足既有授权、scope 与质量合同，详见 [Recovery Decision Order](docs/WORKFLOW_HANDOFF.md#recovery-decision-order)。

# Call-Zero-First（强制 gate）

RDC / repository remote calls 默认 **0** 是成本/风险默认值，不是 zero-call KPI，不机械追求 0。先复用 current conversation / Bundle / terminal evidence；正常 workflow 的 targeted readonly RDC 若能明显减少维护者手工 discovery、重复粘贴或多轮只读命令，应优先采用。安全推进所缺 exact machine fact、真实 FAILED / unexpected / mutation=unknown diagnosis、当前 conversation 未包含的 canonical docs / exact command contract、避免手工纯读取 discovery 或维护者明确要求，均可按[Call-Zero-First 交接合同](docs/WORKFLOW_HANDOFF.md#call-zero-first-交接合同)执行一次合并 readonly RDC，优先读所需 docs + implementation/tests；第二 call 仅限第一 call 新暴露的具体 blocker。复杂工程的调查、实现与验收默认由获授权的本地 Codex 主导，Coordinator 不默认经 RDC 逐项调查再交局部修复；维护者明确授权的有界工程仍可由 Coordinator + RDC 实施。工程读取、写入和定向验证按任务授权边界执行，不将普通 readonly discovery 的 call 上限机械套用于实施。deterministic workflow / 正式 lifecycle mutation 与最终 Git 默认归 Maintainer Local terminal，readonly 不授权 remote mutation。完整 current Bundle 的 Generation / Reviewer semantic RDC calls = 0；合法 FINAL PASS 直接消费，除矛盾、缺项或相关 mutation 外禁止 remote 重验，禁止重扫完整 Bundle 或重复确认已知事实。所有 correctness、currentness、exact-set、provenance、machine validation、Independent QC、A-only、Surface、Production 与 HUMAN gate 保持不变。

# Codex 项目导航

全项目共享翻译单元生命周期、五角色协作、中文优先、唯一下一步、可信成果复用与 current normal path 优先、工具成本边界，以 [共享翻译单元生命周期与五角色协作](docs/SHARED_TRANSLATION_UNIT_LIFECYCLE.md) 为准。不要因 surface 或 package 目录不同复制状态机；正常首轮完整同 kind 调度及历史分组见该合同。

正式阶段完成、失败、跨会话 ZIP 或维护者 Local terminal 交接时，统一遵守 [正式阶段交接合同](docs/WORKFLOW_HANDOFF.md)；AGENTS.md 只保留此导航，不复制详细合同。

**Codex 主导工程：**Coordinator / Architecture 负责产品目标、架构原则、总体授权、重大决策、交付优先级及最终验收。复杂共享架构、CLI、schema、保护/还原、性能及跨模块生命周期工程，默认按[总体工程授权](docs/WORKFLOW_HANDOFF.md#codex-主导工程与总体授权)交 Codex 自主调查根因、选择技术方案、收敛职责、解决授权范围内的相关阻断并完成必要 docs/code/tests 与完整验收。简单独立问题仍可按单 blocker 授权。总体授权内的相关工程工作无需逐项重获授权；正式语言、生命周期、发布及 Git 权限保持原合同。

**Historical PASS First / Fail Closed != Automatic Recovery：**合法、完整且 identity / SHA / counts / stage / stop / provenance 一致的 historical `FINAL=PASS` 默认可信；当前 eligibility 独立判断，implementation drift ≠ semantic invalidation。Recovery 是 cold path，不是 deliverable；没有 semantic invalidation、data corruption、unsafe/unknown mutation 或不可替代 Production correctness dependency 时，允许停止 recovery。已证明 `mutation=none` 的失败可停止、诊断、修复后合法重跑，不要求每类失败自动恢复或永久重放所有旧格式/implementation state。exact identity/hash、immutable evidence、Generation/Reviewer isolation、current scope/authorization、validator、A-only QC、Surface、activation、preview/Production security/correctness 与 HUMAN gate 不变；`mutation=unknown` 仍 preserve/diagnose，禁止盲重放。详见 [Historical PASS First](docs/WORKFLOW_HANDOFF.md#historical-pass-first-与-recovery-decision-order)。

**Infrastructure Admission：**任何新工程先回答 [Product Delivery admission questions](docs/WORKFLOW_HANDOFF.md#translation-throughput--production-priority)，无法证明必要性默认 DEFER。既有 A/B/C admission 保留；C 仅限当前 NORMAL lifecycle / activation / Production 的真实 hard blocker，且无更小合法 current-path restart/re-generation/re-QC 或 bounded repair。historical/recovery consumer 被阻塞、或 historical gate 位于当前命令依赖链上，本身均不满足 C，不把历史完整恢复升级为 Production correctness 要求。单个 locale historical edge 默认不建设 generalized recovery；新能力仍须最小路径、现实收益、bounded scope 与明确授权，见 [Infrastructure Admission](docs/WORKFLOW_HANDOFF.md#infrastructure-admission-gate-与-one-off-capability-rule)。

**Stable Maintenance：**已上线 locale 的日常维护默认 fix-in-place / bounded change / targeted regression。前三门语言期间，已证实影响正常产品路径的共享架构缺陷按维护者总体授权完成最小充分的根因修复及完整验收，无需等待多个 locale 重复受阻，不因预计耗时、额度成本或跨模块复杂度而延期或缩减验收。第四门语言起原则上稳定维护共享基础设施，真实 correctness、安全及产品阻断问题仍按既有授权和 admission 修复。各 locale 以高质量 Production 为 success metric，无关重写、历史清债及 speculative infrastructure 继续 DEFER；详见 [Stable Maintenance Mode](docs/WORKFLOW_HANDOFF.md#stable-maintenance-mode-与-infrastructure-admission)。

**Complexity / Gate / Route：**耗时约一工作日、连续 gate failure、历史依赖扩大或正常路径难以确定，触发 [Complexity Reassessment](docs/WORKFLOW_HANDOFF.md#mandatory-complexity-reassessment-与-sunk-cost-rule)，耗时信号不构成工程硬时限。Codex 自主按 [Route Convergence](docs/WORKFLOW_HANDOFF.md#route-convergence) 复评根因、必要性、已有能力、更小合法路径、范围与长期成本，继续总体授权内必要的相关工程阻断；有效工程隔离 fixture 可以验证产品前置条件时，继续其它合法验收。最终以独立可信基线、连续合法更新、下游真实消费、正常增量回归及非法输入拒绝验收，局部 PASS 不代替整体 PASS。只有存在超出授权、未经授权的重大架构/authority/schema、必要证据缺失或损坏、unsafe/unknown mutation、不可替代的真实语言/HUMAN/外部授权、实际资源不足或无法安全收敛的决策缺口时，停止相应实施并交回决策。实际平台额度或本机资源不足时保留已完成成果和剩余验收，恢复后继续获批工程。当前 gate 未通过仍禁止正式推进；不得新增补偿机制追逐历史错误。

**New/modified formal CLI first-real-use gate：**新增 command/subcommand/mutation mode，或修改 input/path/flag、stdout、currentness、idempotence、CAS/recovery contract 后，旧 verification 失效。第一次真实使用/交接前必须在实现完成后按顺序读取 current canonical command docs、implementation、direct CLI parsing/contract tests；三者一致并填完 [Formal Command Contract v3](docs/WORKFLOW_HANDOFF.md#formal-command-contract-v3) 交接字段，才能输出真实 mutation command。命令名和其他 CLI 已完成的 hardening 不能替代此 gate；contract drift/未知信息先 readonly discovery，fail closed。普通不影响 command contract 的 bugfix 不机械重触发。

Locale 采用版本无关的持续演进模型：v1/v2/v3 是 implementation/content-package milestone，不是语言治理 namespace；统一 corpus、glossary、shared assets 与增量 Surface authority 见 [Site v2 Workflow](docs/SITE_V2_WORKFLOW.md)。

Site v2 architecture、Content Scope、增量 content package、coverage-aware routing、glossary compatibility 与 upstream 扩展以 [Site v2 Architecture authority](docs/SITE_V2_ARCHITECTURE.md) 为入口；V2-D executable contract 见 [Site v2 Workflow](docs/SITE_V2_WORKFLOW.md)。Production machine identity 与内容完成状态分离。V2-C1 upstream sync 已于 2026-12-13 由维护者明确重开本轮一次，不再等待四个 tracked issue 全部完成；BASE 上 zh-CN 已正式验收。下次先在独立 upstream workspace 获取官方最新提交并固定新 TARGET，重做 exact diff 和影响评估；旧 TARGET 仅作历史 evidence，获批后才执行 source successor。采用前仍按现行 frozen baseline 执行，不增加联网 drift gate；详见 Architecture 第 10 节。Site v2 coding 模型选择不改变下述正式 Translation / Reviewer 政策。

已有真实 structured Generation 因 execution authority 或 validator 演进遇到 stale Bundle 时，先按 [Structured carry-forward](docs/SITE_V2_WORKFLOW.md#structured-generation-stale-bundle-carry-forward)进行只读 preflight。保留原 Bundle/output bytes 与 provider/model/session/generated_at；语义输入 exact 且当前 validation PASS 才由维护者 Local terminal 执行 `site-content structured-recover --apply`，复用既有 StructuredGeneration/closure/Surface readers。不手改 output identity、不伪造新 invocation、不把任意 docs drift 当兼容。structured language-semantic authority 见[正式语义 contract](docs/STRUCTURED_GENERATION_SEMANTICS.md)。

当用户要求评估 locale 商业优先级或选择下一门语言时，Codex 必须先读取 `docs/LOCALE_ROADMAP.md`。用户未明确指定 locale 的新增任务也先按该路线图选择；单门 locale 的正式执行仍以 `docs/NEW_LOCALE_RUNBOOK.md` 为准。

locale 商业选择使用路线图当前冻结的 66-locale cross-project commercial execution order；canonical source 已覆盖的目标跳过，其余相对顺序不变。当前 Go generic `en` 仅在 commercial scheduling 层跳过 `en-US`，从 `zh-CN` 开始，不改变正式 Go source authority 或 65-locale Production scope。project-specific strategic override 只有维护者明确授权时才使用，不修改 base commercial order。

当用户要求新增一门语言、建立新 locale、准备新语言首次上线或评估新 locale 完成度时，Codex 必须先读取：

1. `docs/NEW_LOCALE_RUNBOOK.md`
2. `docs/GLOSSARY_REVIEW.md`
3. `docs/LOCALE_SURFACE_REVIEW.md`

新增 locale 的 TranslationUnit 翻译仍须继续遵守下列不可拆分输入规则；上述入口不能代替具体翻译规范。

当用户要求执行 retranslation 正式翻译、retranslation retry 的译文生成、revision batch 翻译或任何 TranslationUnit 翻译时，执行者在写文件前必须读取：

1. `docs/TRANSLATION_WORKFLOW.md`
2. `docs/TRANSLATION_TASK_SPEC.md`
3. `docs/RETRANSLATION_RUNBOOK.md`
4. 当前执行环境规范：Codex 读取 `docs/CODEX_TRANSLATION.md`；普通 ChatGPT + Remote Desktop Commander 读取 `docs/CHATGPT_LANGUAGE_GENERATION.md`
5. 当前 batch 的 `manifest.json`
6. manifest 列出的全部 `inputs/*`
7. `locales/<locale>/glossary.yaml`

manifest、全部 inputs 与 locale glossary 是不可拆分的正式翻译输入。不得因用户 Prompt 未再次提醒 glossary 而跳过它，也不得以聊天上下文代替仓库中的当前正式规则。

模型与 reasoning 由维护者在对应 UI 中实际选择，统一遵守[共享五角色模型配置](docs/SHARED_TRANSLATION_UNIT_LIFECYCLE.md#五角色与执行成本)。Coordinator / Architecture（网页 Chat）和 Codex Repository Engineering（本地 Codex）长期默认 **GPT-6.2 Extra High（极高）**，前三门语言收敛结束后继续适用；普通 Language Generation 和 Independent Reviewer 继续默认 **GPT-6.2 Sol High（高）**；获批的完整独立语言复评按共享五角色配置默认 **GPT-6.2 Extra High（极高）**，覆盖范围见 [完整独立语言复评合同](docs/SITE_V2_WORKFLOW.md#完整独立语言复评覆盖矩阵与验收)。实际 Sol High 语言 invocation 的正式 provenance 为 `gpt-6.2-sol-high`，协调与工程模型配置不写入该字段。已开始的 invocation 沿用实际 provider / model；历史证据按原 provenance 读取，当前资格继续按各阶段的 currentness 检查独立判断。

## 执行职责与正式自动化

每个 locale 固定保持五个不得混用的职责角色：会话协调 / 基础设施架构、**Generation role/session**、独立 **Reviewer role/session**、Codex 仓库工程，以及维护者 **Local terminal**，各自按上述共享模型配置执行。在该 locale 开始正式 generation 前，优先采用本地 Codex；按 Settings → Usage 的实际共享周余额、模型与任务能力、历史实测成本选择 provider。ChatGPT Generation 与新启动的 Codex Generation 当前默认均使用 **GPT-6.2 Sol + High**，Codex 正式 provenance 为 `gpt-6.2-sol-high`。已开始的 Generation 沿用已选模型；获批的 `mr-IN` Luna 批次边界切换保留为历史授权，不要求正在执行的 Luna batch 改用 Sol。generation 一旦开始，原则上 glossary、UI catalog、article metadata、其他 locale-level 文案、TranslationUnit initial / revision / retry generation、schema v2 Course SEO localization / refresh / revise replacement，以及 Locale Surface Review finding replacement 全程沿用同一 provider 与已选模型。只有获得维护者明确批准、到达安全批次边界且有额度或 provider/tool 的真实依据时才可切换模型；必须保留真实 provenance，不新增虚假 generation 记录，不弱化任何 gate。当前 `mr-IN` 的批次边界切换授权见 [Codex 正式语言生成执行规范](docs/CODEX_TRANSLATION.md)。provider/model selection 不新增 schema、receipt、machine gate 或 locale state 字段。

Reviewer role 优先使用独立 ChatGPT 网页端 Work session，并按上述共享五角色模型配置选择实际模型与 reasoning。实际模型、附件完整读取和结果文件交付能力须核实，必要时沿用合法独立 ChatGPT 路径。Reviewer 负责 Glossary Review、逐 Unit Quality Check、revision 后 re-QC 与 Locale Surface Review。同一个从未参与该 locale 语言 generation 的 Reviewer session 可以连续承担这些正式审核；各 gate 范围和 evidence 独立，reviewer finding 必须回到 Generation session 产生 replacement，Reviewer session 不得自行生成 replacement 后批准。Glossary Review 以 [Glossary Review 规范](docs/GLOSSARY_REVIEW.md) 为准；provider 为 `chatgpt` 时以 [ChatGPT 正式语言生成执行规范](docs/CHATGPT_LANGUAGE_GENERATION.md) 为准，provider 为 `codex` 时以 [Codex 正式语言生成执行规范](docs/CODEX_TRANSLATION.md) 为准。canonical English source-description review 是跨 locale 共享 authority，不默认归入单个 locale 的 Reviewer session，仍以 [课程页正式 SEO Metadata 规范](docs/COURSE_SEO_METADATA.md) 为准。

正常首轮 Generation 与独立 QC 按完整 current package 的同 kind eligible set 各执行一次。Tour Page、Tour Example、Learn/Docs Page 分开。已有分组、revision、re-QC 与恢复按各自正式边界；legacy Final Review 的独立 30-Unit 限制继续适用。详见[共享调度](docs/SHARED_TRANSLATION_UNIT_LIFECYCLE.md#首轮调度与独立审核)。

首次大批量 TranslationUnit Generation 仍由维护者 Local terminal 导出 current provider-neutral Generation Bundle ZIP 并交给 Generation session；本地 Codex 直接接收正式 Bundle 路径，模型在按 locale + batch 隔离的隐藏 staging 保存完整 TranslationUnit。具备相同本地文件访问能力时，默认用 `generation-bundle import --input-dir` 直接导入，不制作或下载 outputs ZIP。只有确需跨环境传输、目录不可访问或恢复时，才使用 outputs ZIP → `result-pack` → `import` 兼容路径。Generation ZIP 仍只是首次完整输入的 transport container；独立 Reviewer ZIP 继续由维护者上传。任何路径都不替代 validation、独立 QC、finalization 或其他 gate，也不代表已有双向自动附件传输。

新增 locale 的唯一默认调度顺序以 [新增 Locale 执行手册](docs/NEW_LOCALE_RUNBOOK.md#新增-locale-默认调度路径效率优先) 为准；各阶段文档中仍合法的中途 revision、retry 与 stale recovery 是兼容恢复路径，不反向改写历史 evidence，也不取代该默认路径。维护者 Local terminal 可访问输出目录时，默认从隐藏 staging 目录导入；若确需下载 Reviewer ZIP 或兼容 Result ZIP，仍按产品需要由维护者完成跨 ChatGPT / Ubuntu 或跨 session 的附件传递，不得声称已有无人工双向传输通道。

Generation / Reviewer 闭环内外的 deterministic repository / shell workflow，以及正常 workflow 的 readonly inspection、currentness reassessment、contract verification、formal command execution，默认均由维护者 Local terminal 执行，**Codex=0**，与预计耗时无关。这包括 export / bundle / result landing / import / process / validation / Snapshot / scope、Reviewer evidence save/check、current-check / record / finalize / authorization、locale-level replacement 落盘、Surface Reviewer bundle / record-a、package closure / activation，以及 Course SEO 结果落盘与正式 `assemble` / `refresh` / `revise`。AI 基于已确认的 authority、current Bundle 与 terminal evidence，按真实交接停点优先提供[正式确定性阶段命令](docs/DETERMINISTIC_STAGE_COMMANDS.md)并消费一次结构化结果，缺少正式入口或异常时才采用有界成组命令；日常 workflow 缺 CLI/schema/machine fact 或 canonical command contract 时，若一次合并 readonly RDC 能明显降低手工 discovery 总成本，则按文件顶部 gate 优先采用；不可用或无明显收益时再提供合并 Local terminal discovery command。正常 workflow 不因“短”而 remote 代跑，readonly discovery 也不授权 mutation。已授权 repo engineering 所必需的读取、修改、targeted tests 及必要隔离工程验收按对应任务边界执行，fixture 不能作为正式语言或发布证据。Generation / Reviewer 会话隔离与所有现有 gate 保持不变。

locale init、首次 bulk export / ZIP handoff、promotion、build、preview / browser verifier、publish、shared assets、Production / deploy / verifier、checksum / curl、search closeout 与最终 Git commit / push 同样默认由维护者 Local terminal 执行。当前 docs/code/production identity 已确认的 machine fact 应直接复用；用户返回 identity / SHA / counts / stop point 合法的 FINAL PASS 后直接继续，不 remote 重验。只有矛盾、缺项、相关 mutation 或真实 failure evidence 才调查具体未知事实，不重新设计已确认的 Production、广告、IndexNow、shared assets 或 verifier。

### 测试额度与执行边界（fail-closed）

Codex 优先用于 correctness bug、可复用 workflow blocker、activation / Production blocker 和有明确跨 locale 长期复用价值的工程；禁止顺手重构、unrelated fixture 清债、broad test cleanup 或无上线价值的 architecture perfection。按实际共享周额度、平台限制、模型能力、产品必要性和任务实际成本安排工程与正式语言工作，不设人为工程时限、额度预算、每日工程比例或固定储备。复杂工程在授权范围内连续推进，减少跨角色重复调查、测试与机械交接。复杂度信号按工程任务性质复评，按 [Codex Budget Rule 与 Production 优先级](docs/WORKFLOW_HANDOFF.md#codex-budget-rule)交接。

Codex 默认只能运行与本次实际修改直接相关、足以证明改动正确的最小 targeted tests。未经用户明确授权，Codex 不得将 targeted tests 自行升级为 package-wide、repository-wide 或 lifecycle-wide regression，包括但不限于 `go test ./...`、多 package 的广泛 `go test`、repository-wide regression、全量 browser regression、publish、deploy、verifier、`--all-live`、完整 Production lifecycle、完整 TranslationUnit lifecycle，以及已有正式 CLI/script 可由本地终端确定性完成的其他长时间机械流程。

targeted tests 已足以证明当前改动正确时，不得为了“更保险”“顺便确认”或“完整覆盖”追加全面测试。Codex 如认为确有必要扩大范围，不得直接执行；应先在最终总结中说明现有 targeted tests 为何不足、建议补跑什么，并明确该测试由用户本地终端执行。只有用户随后明确授权，Codex 才可执行更大范围测试。

测试边界按以下规则确定：

- docs / README / config 任务默认只运行 `git diff --check`，以及与修改内容直接相关的 parser、validator 或 focused unit test；不得因为涉及共享 package 就自动运行整个 package 或 repository 测试。
- 代码任务优先测试直接修改的函数或模块、与改动行为直接相关的既有 targeted test；必要时新增 focused regression test。不得机械运行整个 package test suite，除非该 package 本身很小、这是唯一合理的 targeted boundary，且执行成本明显低。
- targeted test 暴露总体授权内的相关工程阻断时，按 Complexity Reassessment 收敛并继续必要定向验证；真实 scope 外问题只保存最小 failure evidence，不扩大调查或追加测试。仅当用户明确决定暂缓该问题时，才按 Deferred Issue 规则记录。
- `go test ./...`、全量 publish、10-locale `--all-live`、browser regression、checksum / curl / verifier、build / deploy / assets verification 等确定性但耗时的测试与验证，优先交给用户本地终端执行。

额度优化不得降低正式质量门槛：ChatGPT Generation 与 Codex 新启动的正式 Generation 默认均使用 GPT-6.2 Sol + High（Codex 正式 provenance：`gpt-6.2-sol-high`）；QC 仍为 A-only，revision、validation、Production machine gate 与 HUMAN gate 均不得削弱。应节省的是不必要的 reasoning、重复检查、全面测试和机械执行。ChatGPT 与 Codex Generation 使用同一 provider-neutral deterministic Generation Bundle contract；独立 ChatGPT Reviewer 按上述共享五角色模型配置执行，并优先使用 Glossary、Quality Check 与 Locale Surface Review 的 deterministic Reviewer Bundle。bundle 只是绑定 current authority/input identity 的传输容器，不是 semantic authority、receipt 或语言质量 gate；当前性检查、result import、existing process/validation/record/finalize 等具体顺序以对应 stage 文档为准。附件完整且 current 时不再通过 Remote Desktop Commander 重复扫描同一批仓库输入。

Remote Desktop Commander 按 Call-Zero-First 成本/风险规则使用，不机械追求 0，也不因可用就调用。普通 workflow step 最多一个合并 readonly call 采集必要 docs + implementation/tests 与 exact facts；第二 call 只有第一 call 新暴露具体、阻塞安全推进的未知 fact 时才允许。不得用 `start_process` + `read_process_output` 轮询可交 Local terminal 的任务。实际使用 remote call 的 handoff 必须报告 `REMOTE_CALLS_USED=<n>` 与 `REMOTE_CALL_REASON=<missing-machine-fact|failure-diagnosis|canonical-doc-read|maintainer-request>`；0 call 时不增加这些字段。readonly diagnosis 不授权 write / Git mutation / activation / import / record / finalization / Production 或其他 lifecycle mutation，此边界不省略任何脚本内部 gate、receipt、bounded retry 或 HUMAN gate。

新增正式 CLI、validator、manifest/lifecycle logic 或可复用 machine workflow 时，优先使用 Go，并优先集成现有 `cmd/tour-i18n`。Shell/Python 主要用于薄的 OS、SSH、browser 或已有成熟 orchestration；已有稳定 sh/python 不因“统一语言”重写。不得用临时 Python/sed 代替需要 repository context 的正式实现。

### 性能优化的性价比原则

性能优化以工程性价比为准，不追求最低可能执行时间。对于低频 deterministic workflow：

- 优先修复明显、高收益的重复计算和算法瓶颈，优先采用简单的 invocation-local reuse；谨慎引入 persistent cache、复杂 memoization、LRU、cache isolation 或大规模 architecture refactor。
- 不得为了性能降低 correctness、freshness、stale detection、identity、hash validation、dependency mutation detection 或 fail-closed 保证。
- 执行时间达到实际可接受范围后，进一步优化属于可选项。原本约 5～10 分钟的低频 workflow，若已降低到约 1～2 分钟或其它实际可接受范围，通常可以停止继续优化。
- 如果继续节省少量时间需要明显增加实现复杂度、验证成本、维护负担或 correctness 风险，应停止；不得仅为了给低频命令再节省几十秒，就引入明显复杂的缓存架构。

性能任务的默认完成标准是 `REMAINING_HIGH_VALUE_OPTIMIZATION=none`，而不是 `REMAINING_DUPLICATE_WORK=none`。允许保留低收益重复计算，只要 correctness 不受影响，并且继续修复不具有合理工程性价比。

## 维护协作输出

除非用户明确要求英文，仓库 Markdown/docs 面向维护者的内容、Git Conventional Commit subject，以及 Codex 面向维护者的最终总结、failure 分析和下一步说明默认使用中文。代码标识符、CLI 名称、协议字段、原始第三方错误和必须保持的 source 文本不强制翻译。

Codex 已读取仓库当前 AGENTS/docs/code 后，不要求用户再次复制仓库已有正式规则。完成一次代码/docs 任务后，final response 默认简洁地只返回：实际修改文件、关键行为/决定、执行的测试及结果、未解决的真实 failure evidence（如有）、`git diff --stat`、`git status --short`。除非用户明确要求，不粘贴完整 git diff 或完整文件，不重述整个 Runbook，也不返回长篇“接下来让 ChatGPT 做什么”的 Prompt。

向维护者提供可直接粘贴到当前交互 shell 的命令时，不得在顶层修改可能持续污染或终止该 shell 的 shell options，包括 `set -e`、`set -u`、`set -o pipefail` 及 `set -euo pipefail` 等组合，也不得包含 `exit`、`logout`、`kill $$`。如确需 fail-fast 或临时 shell options，必须放入独立 subshell（例如 `( set -euo pipefail; ... )`）或独立脚本进程，使失败只结束子进程，不关闭或改变维护者当前交互 shell。

## Git 提交说明

仓库提交说明默认使用中文，并沿用现有 Conventional Commit 风格，例如：

- `fix: 修复……`
- `feat: 增加……`
- `chore: 完成……`
- `docs: 完善……`
- `refactor: 重构……`
- `test: 补充……`

除非用户明确要求英文，否则不得自行改用英文提交说明。提交前应参考近期 `git log`，保持与仓库现有风格一致。

## Deferred issue 记录

当 Codex 在开发、测试、部署或验收过程中遇到真实问题，且用户明确要求本轮暂不处理时，必须检查 `docs/DEFERRED_ISSUES.md`：尚未记录则新增条目，已有条目则更新本次上下文，不得因当前任务 scope 不处理而让问题只存在于聊天记录中。

只有已经真实发现并明确暂缓的问题适用本规则；普通 TODO、未来优化建议和架构设想不得写入。不得凭猜测补录历史问题，历史条目必须有可靠 evidence。
