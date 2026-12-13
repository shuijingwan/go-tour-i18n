# 多语言翻译流程入口

全项目执行共同遵守[共享翻译单元生命周期与五角色协作](SHARED_TRANSLATION_UNIT_LIFECYCLE.md)：所有内容表面复用同一生命周期；页面差异限于适配器；传输安全与逐单元机器校验分层；先恢复、先复用，中文说明，交接只给一个执行者、动作和停止条件。本文中 Tour 的 present / Example 细节属于 Tour 适配边界，不另建 Learn/Docs 状态机。Learn/Docs 两批生成和机器校验全部完成后才初审，两批初审全部完成后集中修订。角色与工具分工不替代任何正式 machine authority 或语言质量 gate。

本文档是本项目多语言翻译流程的唯一导航入口。它不重复各规范的具体规则；执行每个阶段时，请以对应链接文档为准。

## 总流程

```text
术语准备
→ 独立 Glossary Review
→ 翻译执行
→ automatic validation
→ Candidate Snapshot
→ ChatGPT Quality Check → machine finalization
→ promotion
→ 发布部署
→ 项目状态确认
```

## 单 locale 协作职责

一个 locale 默认由一个长期 Generation session、一个与之独立的长期 Reviewer session，加上维护者 Local terminal 协作。下图只说明职责流，不改变任何 stage-specific authority 规定的 CLI 顺序：

在该 locale 开始正式 generation 前，根据当时真实的 ChatGPT 可用额度、Codex 5 小时额度与周额度、Remote Desktop Commander 月额度、历史实测成本和并发计划，选择 `chatgpt` 或 `codex` 作为 Generation provider。ChatGPT 与 Codex 新启动的正式 Generation 默认均使用 **GPT-6.2 Sol + High**（Codex provenance：`gpt-6.2-sol-high`）。已开始的 Generation 沿用已选模型；`mr-IN` 已批准的批次边界切换到 Luna 是保留的历史授权，正在执行的 Luna batch 继续按真实 provenance 完成。两者遵守相同 TranslationUnit contract、validation、QC、revision、A-only、promotion、Course SEO semantic scope 与 Production gate。正式 generation 开始后，原则上 glossary、UI / metadata、TranslationUnit initial / revision / retry、Course SEO localization / refresh / revise replacement 和 Surface Review finding replacement 全程使用同一 provider 与已选模型；只有维护者明确批准、位于安全批次边界且有真实额度或 provider/tool 依据时才可切换，并保留逐批真实 provenance。当前 `mr-IN` 的额度依据与批次边界切换授权见 [Codex 正式语言生成执行规范](CODEX_TRANSLATION.md)。该选择不新增 schema、receipt、machine gate 或 locale state 字段。

本次模型切换从新的正式 invocation 生效，已开始的 Generation / Reviewer invocation 保留实际旧模型。已有 Bundle 仍须通过对应 currentness gate；在途结果保留原 Bundle、输出和真实 provenance。绑定旧模型且尚未调用的 Reviewer Bundle 改用当前 Bundle。省略 `generation-bundle result-pack --model` 会使用当前默认值。为旧结果打包时须通过 `--model` 显式传入真实原模型。

```text
Generation session
  glossary generation
        ↓
Reviewer session
  Glossary Review
        ↓ PASS
Generation session
  UI / metadata / TranslationUnit generation
        ↓
Local terminal
  initial bulk export + Generation ZIP handoff
        ↓
Local terminal
  result landing / process / validation / Candidate Snapshot
        ↓
Reviewer session
  TranslationUnit Quality Check
        ↓ B/C/D finding
Generation session
  revision generation
        ↓
Local terminal
  small revision lifecycle / new Candidate Snapshot
        ↓
Reviewer session
  re-QC
        ↓
Local terminal
  record / finalize
        ↓
Local terminal
  promotion
        ↓
Generation session
  schema v2 Course SEO localization
        ↓
Local terminal
  result landing / assemble
        ↓
Local terminal
  build
        ↓
Local terminal
  surface-review reviewer-bundle / record-a
        ↓
Reviewer session
  Locale Surface Review
        ↓
language defect → Generation session
PASS → Local terminal grouped preview / publish / Production / Git operations
```

Generation session 与 Reviewer session 不得是同一 conversation/session；正式 Reviewer 路径继续使用独立 ChatGPT GPT-6.2 Sol + High session。同一个从未参与该 locale 语言 generation 的 Reviewer session 可以连续承担 Glossary Review、TranslationUnit Quality Check、revision 后 re-QC 与 Locale Surface Review，但不得生成 replacement 后批准自己的输出。provider 为 `chatgpt` 时的执行边界见 [ChatGPT 正式语言生成执行规范](CHATGPT_LANGUAGE_GENERATION.md)，provider 为 `codex` 时见 [Codex 正式语言生成执行规范](CODEX_TRANSLATION.md)。canonical English source-description extraction / review 是跨 locale 共享 authority，不属于这个单 locale 固定配对，仍以 [课程页正式 SEO Metadata 规范](COURSE_SEO_METADATA.md) 为准。

首次大批量 TranslationUnit Generation 仍由维护者 Local terminal 导出 deterministic `generation-bundle export` ZIP 并 handoff 给 Generation session；initial Page 与 Example 输入不得用逐文件 transport 或重复仓库扫描代替。生成者在按 locale + batch 隔离的隐藏 staging 成组保存完整 TranslationUnit；本机具备相同文件访问能力时，默认 `generation-bundle import --input-dir` 直接导入，不制作或下载 outputs ZIP。跨环境传输或目录不可用时保留 outputs ZIP → `result-pack` → Result ZIP import；import 前中断的本地 Generation/transport 则先使用 `generation-bundle recover` 对 CURRENT bundle 做逐 Unit recovery preflight，只补生成 `missing` Unit，不因 partial archive 整体损坏而丢弃此前独立验证通过的完整成员。Reviewer ZIP 仍由维护者上传给独立 Reviewer。generation、locale-assets 与 Course SEO 的其他 Generation ZIP，以及 Glossary、Quality Check、Locale Surface Review 各自的 Reviewer ZIP 合同不变。所有 bundle 绑定 exact inventory 与 SHA-256，只运输上下文，不是 authority 或语言质量 gate。导入器持久保存既有 `GenerationResultBundleManifest` 作为 provenance 记录，不新增 schema，并保留 TranslationUnit generation 身份；recovery staging 不是正式 evidence，补齐后仍必须进入既有 import / process / validation / QC / finalization / promotion。

首次 Generation ZIP handoff 之后，initial / revision / retry 的完整结果仍按隐藏 staging 与目录 import contract 传输，仅跨环境或目录导入不适用时走 Result ZIP 回退。所有 deterministic repository / shell workflow 默认由维护者 Local terminal 执行：import / process / validation、Snapshot / scope、review result current-check / record / finalize、Surface Reviewer bundle / record-a、Course SEO description 落盘与 assemble / refresh / revise，以及 promotion、build、preview / publish / Production 和最终 Git。AI 提供完整可复制命令并消费合法 FINAL PASS，不 remote 重验；缺事实、真实 failure diagnosis 或明确 remote 请求才按[Call-Zero-First](WORKFLOW_HANDOFF.md#call-zero-first-交接合同)白名单处理，与操作 duration 无关。Generation / Reviewer 仍独立，语言结论由对应角色产生，全部 current、schema、A-only 与 provenance gate 保持不变。

## 1. 术语准备

开始某个 locale 的翻译或调整术语前，阅读：

- [术语治理政策](TRANSLATION_TERMINOLOGY.md)：技术身份保护、glossary、protector 与 validator 的职责边界。
- [术语制定指南](TERMINOLOGY_GUIDE.md)：locale 独立的术语评估与 glossary 维护流程。
- [ja-JP 术语草案](ja-JP-TERMINOLOGY-DRAFT.md)：仅在准备 ja-JP glossary 时阅读。

产物为目标 locale 的 `locales/<locale>/glossary.yaml`；不要将一个 locale 的 glossary 机器翻译为另一个 locale 的 glossary。

完整 glossary 必须继续按 [Glossary Review 规范](GLOSSARY_REVIEW.md) 由 generation-independent Reviewer session 全量审核并取得 current passed machine gate，之后才正式生成 UI / article metadata 或进入 TranslationUnit generation。

## 2. 翻译执行

`AGENTS.md` 是自动执行者进入仓库流程的导航入口，不替代各 stage-specific authority。执行 Page 或 Example 翻译、导出重译批次、处理模型返回和重试时，阅读：

- [翻译任务规范](TRANSLATION_TASK_SPEC.md)：TranslationUnit、模型输入/输出契约及结构约束。
- [ChatGPT 正式语言生成执行规范](CHATGPT_LANGUAGE_GENERATION.md)：普通 ChatGPT + Remote Desktop Commander 的支持范围、原子 staging 写入和生成/审核隔离。
- [Codex 正式语言生成执行规范](CODEX_TRANSLATION.md)：provider 为 `codex` 时的职责、额度边界、provider-neutral bundle、首次 Page batch 与输出规则。
- [Retranslation 执行手册](RETRANSLATION_RUNBOOK.md)：export/retry/revision、质量检查与提升的执行顺序。

新 locale 在第一次 `retranslation export` 前，必须从当前正式 TranslationUnit catalog 初始化统一状态表并通过完整性检查：

```bash
go run -mod=readonly ./cmd/tour-i18n status init --locale <locale>
go run -mod=readonly ./cmd/tour-i18n status check --locale <locale>
```

初始化只允许在 `locales/<locale>/status.tsv` 尚不存在时执行；它不会覆盖、修复或同步已有状态。已有 locale 的 source 更新与状态迁移继续使用对应正式流程，不得通过重新初始化清除 candidate、ready 或 published 状态。

每次正式 `retranslation export` 还会 fail closed 要求 current Glossary Review coverage。既有 live locale 只使用 [Glossary Review 规范](GLOSSARY_REVIEW.md) 定义的固定一次性 migration；未来 locale 不能以任意 matching Surface Review 绕过该 gate。

翻译任务输出为 raw response；新 retranslation batch 的 input、raw response、retry raw response 与 candidate 统一使用恰好一个结尾 LF，详细生成与拒绝边界见对应执行规范。后续 restore、validation、review 与 promotion 由下一阶段规范约束。

## 3. 质量审核

candidate 完成 automatic validation 后，先生成覆盖完整 locale workflow 的 Candidate Snapshot，再进入 ChatGPT Quality Check；全 A 后执行 machine finalization，再 promotion。阅读：

- [Translation Quality Review 规范](TRANSLATION_QUALITY_REVIEW.md)：A/B/C/D rubric、逐 TranslationUnit review evidence、`approved` 决策与 promotion gate。

Candidate Snapshot 只冻结本轮审核使用的唯一完整 candidate 集合。Quality Check 使用 `quality-check scope` 与 `quality-check-results.json`，revision 后只 carry-forward identity 完全未变的 A。全 Snapshot A 后，`quality-check finalize` 机械验证完整 lineage 与 identity 并生成独立 `finalization.json`；新 promotion 只接受匹配当前 Snapshot 的 finalization，且仍重验底层 source/input/glossary/candidate/validation/retry evidence。历史 Final Review evidence 原样保留，仅用于历史解释与验证。

若已生成 candidate 后 glossary 变化，先归档原 exact bytes，重新完成完整 Glossary Review，再按 [Glossary Compatibility](GLOSSARY_COMPATIBILITY.md) 生成逐 scope 证据。只有 current protector 输出与 latest saved input 真实不同的 Unit 使用 glossary-stale recovery；恢复后的 Snapshot 仍完整。旧 QC A 可经 exact identity + verified compatibility lineage 精确继承，affected/missing/stale scope 仍须正式 QC。

## 4. 发布部署

promotion 后构建 production bundle、部署和验收时，阅读：

- [生产运维手册](PRODUCTION_RUNBOOK.md)：production bundle、自动部署、健康检查、回滚与线上验收边界。

## 5. 项目状态

在开始工作、判断当前完成度，或核对历史 batch / upstream retranslation / production 结果时，阅读：

- [项目状态](PROJECT_STATE.md)：当前基线、已实现能力、实际状态和历史决策记录。
- [翻译质量实验](TRANSLATION_QUALITY_EXPERIMENTS.md)：历史实验、候选比较与当时的工程决策；它不是当前正式 review 或 promotion 规范。

## 文档优先级

发生冲突时，以阶段对应的正式规范为准：术语政策以 `TRANSLATION_TERMINOLOGY.md` 为准，术语独立审核与 machine gate 以 `GLOSSARY_REVIEW.md` 为准；模型无关输入/输出契约以 `TRANSLATION_TASK_SPEC.md` 为准；provider 为 `chatgpt` 时的执行与安全 staging 以 `CHATGPT_LANGUAGE_GENERATION.md` 为准；provider 为 `codex` 时的执行、额度边界与新增 locale 首次 Page batch 以 `CODEX_TRANSLATION.md` 为准；export、retry 与 revision 顺序以 `RETRANSLATION_RUNBOOK.md` 为准；质量审核和 promotion gate 以 `TRANSLATION_QUALITY_REVIEW.md` 为准；发布部署以 `PRODUCTION_RUNBOOK.md` 为准。`AGENTS.md` 只提供自动导航，`PROJECT_STATE.md` 与 `TRANSLATION_QUALITY_EXPERIMENTS.md` 只记录状态和历史。
