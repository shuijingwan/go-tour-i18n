# Glossary Review 规范

## Versionless locale authority（V2-D 收敛）

v1/v2/v3 是 implementation/content-package milestone，不是 locale language governance namespace。Content package 可以版本化；Locale language system 不版本化。全站只有 `locales/<locale>/glossary.yaml`，不得 Tour/Docs/v2 split。current executable migration、统一 corpus、一次完整 glossary generation/refresh、统一 structured assets、完整 Page TU 与 delta-aware integrated Surface contract 见 [Site v2 Workflow](SITE_V2_WORKFLOW.md)。本节是全站扩展入口；下文旧 Tour workflow/evidence 保持兼容，不授权重复初始化 locale 或改写历史证据。

已有 Tour-complete locale 首次扩展按[已上线 Tour 首次升级](SITE_V2_WORKFLOW.md#已上线-tour-首次升级)执行。先处理共享来源，取得当前统一术语审核后按各 owner 补齐 Compatibility 输入。已有 locale 不重复初始化。Course SEO 按自己的 canonical source 和 ready target 合同单列。Learn/Docs 缺少 canonical SEO authority 时不创建 SEO target。

新 unified receipt `go-learning/unified-glossary-review/v1` 与 old v1/Tour legacy coverage additive 共存。新 Generation 要求 current unified coverage；旧 completion仍按旧 evidence合法验证。unified current exact优先；多个 current unified receipts、glossary/corpus mismatch fail closed。旧 receipt immutable，不 retroactively upgrade corpus coverage。glossary bytes不变但 corpus变了仍需一次 full unified Review；不猜造 corpus compatibility shortcut。新 glossary byte change须 full unified PASS后才用 V2-B semantic delta/精确 lineage复用旧结果。

source/corpus 扩展后的 readonly refresh inspection 不作语言判断。current corpus/terminology gates 和 glossary schema/显式规则检查通过、没有 machine-required byte delta 时，可以保留当前完整 glossary bytes，作为新的 full Unified Reviewer Bundle 输入；不为 byte-identical 输入伪造一次 Generation。其语义充分性仍由独立 Reviewer 对完整 current glossary/corpus fresh 判断，不能把机器检查或 byte-identical 当语言 PASS。真正需要术语决定或 Reviewer finding replacement 时回到既有 Generation role 刷新完整 glossary；不另设 delta-only Review，也不复用旧 full Review。

历史/current Tour completion 的 `RequireCurrentGlossaryReview` 优先接受唯一 current PASS unified review；well-formed FAILED 或 conflicting unified campaign receipts 不遮蔽仍 exact-valid 的旧 Tour formal/legacy proof。glossary bytes 真正改变后，旧 proof 不再匹配，不能 fallback carry。新工作使用 `RequireNewLanguageGlossaryReview` / `RequireUnifiedGlossaryReview`，仍严格拒绝 FAILED、conflicting 或 stale unified authority。malformed/schema/self-identity/unsafe-path/archived bundle 损坏属于证据完整性错误，两类 gate 均 fail closed，不以 legacy fallback 掩盖。


Glossary Review 是新 locale 在正式语言生成前对完整 `locales/<locale>/glossary.yaml` 执行的独立语言审核。它验证术语决策本身是否可作为全站 authority；TranslationUnit Quality Check 只验证 candidate 是否遵守 glossary，不能替代本阶段。

新 Unified Bundle 的 `provenance_contract` 绑定执行要求。独立 Reviewer 使用 `chatgpt:gpt-6.2-sol:effort=xhigh:independent-locale-session:findings-only/v1`。Generation 使用 `chatgpt:gpt-6.2-sol:effort=xhigh|codex:gpt-6.2-sol-xhigh:unified-locale-session/v1`，按真实 provider 选其一。两个角色均为 GPT-6.2 Sol Extra High。ChatGPT 的 model 与 effort 分列，不能借用 Codex 标识。执行前核实实际选择和独立 session，无法匹配则停止。Bundle 本身不证明已执行。CURRENT 重新导出并精确比较，record 以输入 identity 和 ZIP SHA 绑定实际 Bundle，session 参数不能替换模型。已归档的两代 Sol High 继续按原合同验证，不改标、不自动取得新 corpus 资格。

已有正式术语表需要换版时，先按[兼容规范](GLOSSARY_COMPATIBILITY.md#不可变-bytes-与完整-review)保全旧字节，在 [换版与提交检查点](DETERMINISTIC_STAGE_COMMANDS.md#已上线-tour-换版与提交检查点) 使用 `stage bundle-prepare --task glossary-generation`、真实 Generation 和 `stage glossary-land`。仅交付一份完整 glossary.yaml。维护者固定原 ZIP、原 glossary 和交付文件的 SHA，按批准的范围安装。当前独立审核失败后保留该次完整审核和归档，另取当前 Bundle 精确修订，使用新审核 ID。安装不产生 Review，新文件由 `stage bundle-prepare --task glossary-review` 送独立全量审核，再按 `stage glossary-record` 登记。无需换版时省略 Generation 和 land，保留真实原生成身份，遵守上面的 corpus currentness。

## 顺序与职责

新 locale 的正式顺序是：

```text
locale init
→ Generation session 制定完整 glossary
→ generation-independent Reviewer session 完整 Glossary Review
→ Maintainer Local terminal 记录并检查 current passed receipt
→ Generation session 一次 Unified Structured Assets（只输出 pending assets）
→ 同一 locale campaign 内 Tour TranslationUnits / Learn-Docs Pages generation
→ TranslationUnit Quality Check / promotion / Course SEO
→ Locale Surface Review
```

Reviewer session 必须从未参与该 locale 的 language generation。同一个符合此条件的长期 Reviewer session 可以依次承担 Glossary Review、TranslationUnit Quality Check / re-QC 与 Locale Surface Review；三个 gate 的范围和 evidence 始终独立。Reviewer 发现问题时只返回 finding，不自行修改 glossary 或生成 replacement；Generation session 修订后，原 Reviewer session 可以重新完整审核当前 glossary。

Reviewer 给出正式结论后，维护者 Local terminal 默认执行 reviewer bundle current-check、receipt record / check，以及 failed finding 回流后 glossary replacement 的必要落盘与再次导出。AI 按[Call-Zero-First](WORKFLOW_HANDOFF.md#call-zero-first-交接合同)提供完整命令，直接消费合法 FINAL PASS，不 remote 重验；“短”不改变默认执行者。Reviewer 不得生成 replacement，Generation session 不得批准自己的 glossary，所有完整覆盖与 current gate 保持不变。locale init 与首次 bulk TranslationUnit ZIP handoff 同样由维护者执行。

UI / article metadata 目前没有文件写入级 machine block，但正式生成必须发生在 Glossary Review PASS 后。若在途 locale 已提前生成这些资产，Glossary Review 直接 PASS 时可继续使用；若 glossary revision，Generation session 必须同步检查和修订受影响的 UI / metadata 后再继续。

本 gate 引入时的 `bn-BD` 属于上述在途状态：glossary、UI 与 article metadata 已由 Generation session 生成，但尚未执行 TranslationUnit export。不得为它补造 passed receipt；它是第一门必须完成正式 Glossary Review 的 locale。若当前 glossary PASS，既有 UI / metadata 可继续使用；若 glossary revision，必须先同步检查和修订受影响资产。

## 完整审核范围

按[上游原文与本地质量责任](WORKFLOW_HANDOFF.md#上游原文与本地质量责任)区分官方措辞疑点和本地术语选择错误。前者单列反馈，后者按 Glossary Review 合同处理。不得用术语表改写官方技术结论。

“完整审核”要求 Reviewer 不抽样地审核**当前 glossary 已有全部规则及其所需 source context**，但不把 glossary 解释成 exhaustive dictionary。Reviewer 不得仅因为某个英文词出现在 Unified Corpus、或某个教学译法出现在 `TRANSLATION_TERMINOLOGY.md` 的示例/分类表中，就把“未建立 glossary entry”判为 blocking omission。

缺失 entry 只有在以下至少一种情况有当前正式 evidence 时才可以成为 blocking finding：仓库 authority 明确要求该对象形成显式 glossary 决定；当前正式 target 已出现跨 Page / surface 的实际术语冲突或明显漂移；存在多个合理译法且缺少统一决定已经形成可重复的质量风险；或该对象属于 UI、navigation、project naming、technical identity 等缺少显式决定会产生高影响歧义的内容。单纯“常见”“高频”“有一个标准中文译法”不足以要求继续扩表。glossary 仍遵守 [Terminology Guide](TERMINOLOGY_GUIDE.md) 的“尽量少，但必须有价值”原则。

Reviewer 即使已经发现足以导致 `failed` 的 blocker，也必须继续完成本次完整审核，不得在首个或前几个 finding 后提前停止。若最终 decision 为 `failed`，必须在同一次 invocation 中列出当前相同 Reviewer Bundle / corpus / authority 已能够发现的全部 blocking findings；不得把已经可发现的问题留到后续轮次逐步追加。后续 re-review 如果又提出一个依据在上一轮完全相同输入中已经存在的新 blocker，必须明确解释上一轮为何未发现；只有 revision 新引入的问题或 source/corpus/authority 后续真实变化产生的问题，才属于正常的新 finding。

不得抽样。Reviewer 必须完整读取当前 glossary 及制定术语所需的正式 English/source context，逐项审核 `mandatory`、`preferred`、`forbidden` 和 `keep`：

- 核心 Go / 编程术语在目标语言中准确、自然、稳定，并符合该语言技术社区通常表达；
- `mandatory` / `preferred` 分类合理；
- `forbidden` 只包含稳定错误表达，不误伤合理语境；
- `keep` 确实需要在可翻译自然语言中保持技术 identity；
- `A Tour of Go`、`Go Playground`、Run / Format / Reset 等全站高影响术语已有明确、一致的决定；
- 不机械翻译其他 locale glossary，不把 protector 已负责的技术 identity 复制成巨大 keep 表；
- 不新增 source 或项目语义没有依据的解释。

正式结论只有 `passed` / `failed`，不使用 TranslationUnit 的 A/B/C/D。`failed` 必须给出至少一条 finding；finding 回到 Generation session 产生 replacement。

Generation session 的完整输入默认由维护者 Local terminal 用 `generation-bundle locale-export --task glossary` 一次性导出；修订前用 `generation-bundle locale-check --bundle <zip>` 验证 current。维护者完成 Local terminal 导出与 current-check 后，按产品需要完成实际 ZIP handoff。该 generation ZIP 与 Reviewer ZIP 不得混用：前者允许生成 glossary，后者明确只允许 findings / passed/failed。

独立 Reviewer 优先读取 deterministic、自包含 ZIP：

```sh
go run -mod=readonly ./cmd/tour-i18n glossary-review reviewer-bundle \
  --locale <locale> \
  --output /tmp/<locale>-glossary-reviewer.zip

go run -mod=readonly ./cmd/tour-i18n glossary-review reviewer-bundle-check \
  --locale <locale> \
  --bundle /tmp/<locale>-glossary-reviewer.zip
```

新 ZIP 包含完整 glossary、locale identity、完整 Unified Glossary Source Corpus、术语与审核 authority，以及 exact inventory/hash。Corpus 已机械覆盖 Tour、UI、metadata、canonical SEO、shell、Learn data 和 Learn/Docs Page；不再只使用 122 Tour TU。相同 working tree 重复导出必须 byte-stable；记录结论前必须运行 current-check，任何 glossary、source 或 authority 变化都使旧 ZIP fail closed。bundle 只是 transport，不是 receipt 或 review decision，Reviewer 不得在审核 session 生成 replacement。

显式启用 frozen terminology-discovery authority 后，Corpus v2 还包含 `purpose=terminology-discovery` 的 go.dev / Go source 可见语言 projection。它不是 active package coverage、V2-C1 sync、第二份 glossary 或独立 Review identity；Reviewer 仍审核唯一 `locales/<locale>/glossary.yaml`。Corpus identity 改变时，即使 glossary bytes 完全相同，也必须重新执行一次完整 Unified Glossary Review，禁止 corpus compatibility shortcut。discovery 只用于更早发现高价值术语并降低未来 byte churn，不把 corpus 中每个词变成 required glossary entry。

Unified Reviewer Bundle 在导出及 CURRENT 检查时同时验证普通 glossary 解析与术语兼容性解析，要求显式 locale 与目标一致，并拒绝有歧义的重复定义。Generation 仍可读取需要修正的旧词表。独立审核的新输入必须先通过两种解析。

## Receipt 与 current gate

审核完成后由维护者 Local terminal 默认记录机器 receipt；reviewer 不填写 glossary SHA：

```sh
go run -mod=readonly ./cmd/tour-i18n glossary-review record \
  --locale <locale> \
  --review-id <review-id> \
  --reviewer <reviewer> \
  --generation-session <generation-session> \
  --bundle /tmp/<locale>-glossary-reviewer.zip \
  --decision passed

go run -mod=readonly ./cmd/tour-i18n glossary-review record \
  --locale <locale> \
  --review-id <review-id> \
  --reviewer <reviewer> \
  --generation-session <generation-session> \
  --bundle /tmp/<locale>-glossary-reviewer.zip \
  --decision failed \
  --finding '<specific finding>'
```

新产物为 `data/unified-glossary-reviews/<locale>/<review-id>.review.json`，绑定完整 glossary path/SHA、corpus identity、Reviewer Bundle/input identity、独立 session、decision/findings、rubric 和可重算 self identity。Receipt/Reviewer ZIP/glossary archive 均不覆盖；新一轮审核使用新的 review-id。旧 `data/glossary-reviews/**` v1 receipt 与 fixed legacy coverage 继续只作为可信历史/Tour coverage，不改写、不冒称统一 corpus coverage。

`generation_session` 记录该次真实 glossary generation 的身份。后续获授权且角色独立的 Generation session 继续消费唯一 current PASSED Review，既有 glossary/corpus/receipt/Reviewer archive 校验保持不变。独立角色检查继续使用已记录的历史角色证据，包括 Structured Generation、Integrated Surface 与 shared TU QC 的实际 session。

正式记录前校验 Reviewer 和 Generation 的真实 session，拒绝空值、首尾空白、换行、角色冲突和相同身份。`passed` 不能含 finding，`failed` 至少需要一条非空白 finding。CLI 在写入前拒绝给同一 current 输入再记 PASS。真实 FAILED 仍须保留，会使当前资格失效。多个 current receipt 继续 fail closed，不用改名或重录绕过。

检查 current gate：

```sh
go run -mod=readonly ./cmd/tour-i18n glossary-review check --locale <locale> --coverage unified
```

unified `check` 同时重新读取当前完整 glossary 和 corpus identity。missing、malformed、wrong locale、non-passed、rubric/path/hash/input mismatch、多个 current unified receipts 均 fail closed。exact current unified receipt 优先，旧 Tour-only receipt 不参与 ambiguity。Glossary byte change 或 corpus identity change 都使旧 unified receipt stale。默认 `--coverage tour` 保留旧 Tour coverage 检查；聊天记录不是 evidence。

所有首次及后续正式 `retranslation export` 都调用同一 gate；没有 current coverage 时不会创建 batch 或其他 export artifact。Glossary Review PASS 只证明当前 glossary 已完成独立审核，不证明任何 UI、metadata、TranslationUnit candidate 或 Course SEO 已通过审核。

## 已上线 locale 的一次性 migration

本 gate 引入时，仓库从 `production/identity.json` 自动确认了 18 个 `production_state=live` locale，并逐个确认当前 glossary SHA 已存在于真实 `decision=passed` 的历史 Locale Surface Review A-gate。它们不重新执行 glossary-only review，也不把历史 Surface Review 冒充新的 Glossary Review。

固定 migration authority 是 `data/glossary-review-legacy-coverage.json`。其中 18 项是 2026-09-19 migration 时冻结的原始集合，不是 production 当前或未来 live locale 总数。每项精确绑定 locale、glossary path/SHA、历史 Surface Review review-id、gate path 与 gate 文件 SHA；未来通过正式 Glossary Review 上线的 locale 不加入该集合。

运行时对固定 JSON 本身执行 strict parse，并全局校验 schema/evidence/stage、重复 locale 与各 entry 的静态 identity 格式；只有当前被检查 locale 确实位于该集合时，才读取并验证它自己绑定的历史 gate。无关 legacy locale 的历史 gate 不参与当前 locale 的 check。Glossary 任意字节变化或本 locale 引用的历史 gate identity 变化都会使对应 legacy coverage 失效；之后必须执行正式 Glossary Review。

## 与后续 gate 的关系

Glossary Review 不替代 automatic validation、Candidate Snapshot、A-only TranslationUnit Quality Check、machine finalization、promotion、Course SEO schema v2、Locale Surface Review、preview machine acceptance、visual HUMAN gate 或 Production gate。

Glossary 变化前必须按 [Glossary Compatibility](GLOSSARY_COMPATIBILITY.md) 归档当前 exact bytes。任意 byte change 后仍须完整独立 Glossary Review CURRENT PASS；该 PASS 本身不会恢复旧 A。之后只有可验证的逐 scope compatibility lineage 才允许未受影响 A carry-forward，受影响或无法证明的 scope 仍 stale。最终 Locale Surface Review 的完整语言质量范围不变。

若 glossary 变化发生在 candidate generation 之后，current PASS 后按 [Retranslation 执行手册](RETRANSLATION_RUNBOOK.md#glossary-induced-protected-input-stale-recovery) 比较 current protected input 与 latest saved input，只重新生成真实 drift Unit。恢复后的 Snapshot 仍完整；旧 A 只有 exact identity + verified compatibility lineage 才继承，其他 Unit 必须正式 QC。
