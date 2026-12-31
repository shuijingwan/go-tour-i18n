# Retranslation 执行手册

正常 Local terminal 的输入准备、结果落地、Snapshot/Reviewer、record 与 A-only 收口优先使用[确定性阶段命令](DETERMINISTIC_STAGE_COMMANDS.md)。下列单项命令继续定义其正式机器 gate 和独立调试/兼容路径。

Learn/Docs current 为 `learn-docs-v1` 51 Page，正常首轮见[共享调度](SHARED_TRANSLATION_UNIT_LIFECYCLE.md#首轮调度与独立审核)。历史 `docs-entry-v1`、49+2 和旧批次见[package composition](LEARN_DOCS_MEMBERSHIP.md)。

全项目执行共同遵守[共享翻译单元生命周期与五角色协作](SHARED_TRANSLATION_UNIT_LIFECYCLE.md)：所有内容表面复用同一生命周期；页面差异限于适配器；传输安全与逐单元机器校验分层；先恢复、先复用，中文说明，交接只给一个执行者、动作和停止条件。本文中 Tour 的 present / Example 细节属于 Tour 适配边界，不另建 Learn/Docs 状态机。完整首轮、兼容批次及集中修订按共享生命周期调度。角色与工具分工不替代任何正式 machine authority 或语言质量 gate。

## 1. 当前正式生产流程

正式 TranslationUnit 翻译支持 ChatGPT 和 Codex 两种 Generation 环境。每个 locale 在开始正式 generation 前依 [多语言翻译流程](TRANSLATION_WORKFLOW.md) 选择并原则上持续使用其中一个 Generation provider；两者共用同一 TranslationUnit workflow 与全部质量 gate：

```text
current Glossary Review coverage
→ retranslation export
→ provider-neutral Generation Bundle → 本地 staging 目录 import（跨环境回退时 Result Bundle import）
→ 完整 raw-responses/
→ retranslation process
→ automatic validation
→ quality-check snapshot
→ 独立 ChatGPT Quality Check session
→ quality-check finalize
→ promote
```

维护者按[共享五角色配置](SHARED_TRANSLATION_UNIT_LIFECYCLE.md#五角色与执行成本)在对应 UI 选择模型与 reasoning，按[正式模型身份](DETERMINISTIC_STAGE_COMMANDS.md#正式-generation-模型身份)核对可用入口。provider-independent 输入/输出见 [翻译任务规范](TRANSLATION_TASK_SPEC.md)；provider 为 `chatgpt` 时的 staging 与会话隔离见 [ChatGPT 正式语言生成执行规范](CHATGPT_LANGUAGE_GENERATION.md)；provider 为 `codex` 时见 [Codex 正式语言生成执行规范](CODEX_TRANSLATION.md)。

## 2. Export 与首次翻译

新 locale 第一次 export 前必须已经完成统一状态表初始化，并按 [Glossary Review 规范](GLOSSARY_REVIEW.md) 取得 current passed gate：

```bash
go run -mod=readonly ./cmd/tour-i18n status init --locale <locale>
go run -mod=readonly ./cmd/tour-i18n status check --locale <locale>
go run -mod=readonly ./cmd/tour-i18n glossary-review check --locale <locale>
```

只有 `status check` 与 Glossary Review check 都通过后，才进入首次 `retranslation export`。`status init` 只创建缺失的初始 `status.tsv`，不得用于重置或同步已有 locale；已有 locale 的 source 更新与状态迁移继续走现有正式流程。

使用 `retranslation export` 创建 batch。provider 为 ChatGPT 时必须显式传 `--generator chatgpt`；provider 为 Codex 时可显式传 `--generator codex`，未指定 generator 仍是向后兼容的 `codex`。下例展示 ChatGPT 路径：

Exporter 对第一次及后续正式 export 都执行同一个 current Glossary Review gate，并在创建 batch 前 fail closed。既有 live locale 仅通过固定、SHA-bound 的一次性 legacy migration coverage 保持兼容；未来 locale 不能凭任意 matching Locale Surface Review A-gate 动态绕过。

```bash
go run -mod=readonly ./cmd/tour-i18n retranslation export \
  --locale <locale> --generator chatgpt \
  --unit-kind page
```

正常未开始首轮省略 `--limit`，自动按 current eligible 同 kind 全集的稳定顺序选择。`--limit=0` 与省略相同。显式 `--id` 须准确覆盖同一个全集，仍按稳定顺序写入；subset、重复、foreign 或混合 kind 拒绝。既有同 kind export 或 ready/stale status、有界旧授权、revision / recovery 仍使用有界路径，`--limit` 可显式指定 1..60。Learn/Docs 有界历史分组与 glossary-stale 验证继续适用。

未传 `--batch-id` 时，batch 根据 generator 自动命名为 `codex-<locale>-NNN` 或 `chatgpt-<locale>-NNN`。两种 prefix 共享同一 numeric namespace；自动编号取实际最大序号后递增，重复 numeric suffix fail closed。同一 TranslationUnit 的 latest export/source revision 也按 numeric suffix 选择，不依赖 prefix 字典序。显式 `--batch-id` 的既有兼容行为、历史 batch 名称、manifest 和 evidence 均保持不变；manifest 不新增 provider/model/reasoning provenance。

开始翻译前，当前生成执行者必须读取当前 batch 的：

1. `manifest.json`；
2. manifest 列出的全部 `inputs/*`；
3. `locales/<locale>/glossary.yaml`。

这三部分不可拆分。initial Page / Example bulk Generation 仍由维护者 Local terminal 导出 `generation-bundle export` ZIP 并 handoff 给 ChatGPT 或 Codex；不得改用逐文件输入或模型自行扫描工作树。生成者将完整 TranslationUnit 成组保存到按 locale + batch 隔离的隐藏 staging；具备本机访问能力时默认由 `generation-bundle import --input-dir` 直接安装，不生成或下载 outputs ZIP。确需跨环境传输、目录不可访问时，兼容使用 outputs ZIP → `result-pack` → Result ZIP import。若 Generation/transport 在 import 前中断，先核对 formal state，再对仍 CURRENT 的 Generation Bundle 使用 `generation-bundle recover` 从 partial staging / interrupted tar/tar.gz 中逐 Unit 回收可验证完整成果，只重新生成其 `missing` scope；recovery staging 补齐 exact set 后仍走普通 import。Reviewer ZIP 继续由维护者上传给独立 Reviewer。目录与 ZIP importer、recovery preflight 都保留现有机器安全与 provenance gate，随后仍须执行 process / validation。完整命令、current/exact-set/no-overwrite/recovery 规则见 [翻译任务规范](TRANSLATION_TASK_SPEC.md)。TranslationUnit 是翻译、validation 和 review 的最小单位；Generation Bundle 仅运输输入，不是 batch authority 或审核 evidence。

**Generation Bundle package selector 必须延续。**上文未带 selector 的示例属于 native/default Tour scope。registered content package 的 `retranslation export` 及后续 `generation-bundle export` / `current-check` / `result-pack`（如使用）/ `import` 必须显式传同一个 `--content-package <registered-package>`；每步是独立 invocation，不从 Bundle、batch、receipt、路径或历史 invocation 推断 package。普通 registered Bundle 缺 selector 不会自动切换到 registered scope，scope mismatch 必须 fail closed。以下 Learn/Docs 示例仅用于实际 ChatGPT Sol High：

```sh
go run -mod=readonly ./cmd/tour-i18n generation-bundle export \
  --content-package learn-docs-v1 \
  --locale <locale> --batch-id <batch-id> \
  --output /tmp/<locale>-<batch-id>-generation.zip
go run -mod=readonly ./cmd/tour-i18n generation-bundle current-check \
  --content-package learn-docs-v1 \
  --bundle /tmp/<locale>-<batch-id>-generation.zip
go run -mod=readonly ./cmd/tour-i18n generation-bundle import \
  --content-package learn-docs-v1 \
  --bundle /tmp/<locale>-<batch-id>-generation.zip \
  --input-dir /tmp/.go-tour-i18n-generation/<locale>/<batch-id> \
  --provider chatgpt --model gpt-6.2-sol-high
```

current-validation export/current-check 的 native Tour selector 仍须按其合同显式传 `--content-package tour-v1`；native/default Tour import 可以不带 selector。目录 import 与 `import --result` 使用调用者选择的同一 complete package scope 重验 CURRENT Bundle；Result ZIP 路径的 `result-pack` 也须延续该 selector。既有 approved-interval frozen selection/proof 校验保持不变，显式 selector 与 frozen selection 冲突时拒绝，不覆盖调用者的选择。

### 首轮 export 的 CLI 行为

`retranslation export` 消费当前 native Tour 或显式注册的完整 package catalog，接受 locale、provider、kind 和可选 batch ID。普通首轮选择和历史继续使用上文规则，正式 manifest、inputs 及 summary / `--json` 保持原格式。收到 `AllExported` 时应核对实际目标资格。发布目标由 locale/batch 决定，复用 batch namespace lock、编号检查、staging 与写新约束；current Glossary Review、exact source 与授权先于发布。成功停止在已导出 batch；失败保留现有证据，未出现明确终态时先诊断实际 batch 状态所指的 path 与 identity。接续只消费同一已成立 batch 或另获合法授权。执行真实命令前遵守 [Formal Command Contract v3](WORKFLOW_HANDOFF.md#formal-command-contract-v3)。

已正式采用 source successor 后，普通显式 `--id` 命中该 package 的改版 Page 时，必须提供该 package 的完整正式 source delta。此路径核对现行 manifest、稳定顺序、精确 source、Glossary Review 和已有当前源码 export。在保留全 locale batch 编号与 manifest 结构检查的前提下，只解析所选 Unit 的 export 资格。全包 progress 和无关历史 Unit 的 invocation 重建不参与此决定。保持同一 selector 准备 Generation Bundle，并逐 Unit 完成 restore 与 validation。

## 3. Process 与 automatic validation

raw responses 完整后执行：

```bash
go run -mod=readonly ./cmd/tour-i18n retranslation process --locale <locale>
```

`process` 重新生成受保护输入、执行 restore、写入 batch candidate，并运行正式 automatic validation。结果保存在该 batch 的 `candidates/`、`validation/` 和 `result.json`，不会自动修改 canonical candidate 或 status。

Automatic validation 只负责结构、保护 token、代码、链接、source identity 等机器安全性，不能替代翻译质量检查。

候选的行尾空白检查以当前 source owner 的精确表示为准。HTML inline slot 中紧邻受保护换行 atom 的源属分隔空白，只有在 source/target slot 逆向映射、token 顺序及完整行尾空白字节一致时才取得 proof；物理行号、历史 A 或其他位置出现相同空白均不能作为证明。Process、retry、revalidate 复用这一检查，逐行拒绝所有未证明的尾随空白，并继续执行完整 current validator。原始 raw、candidate 和历史证据均不做 trim 或改写。

只要任一 Unit 为 `restore_failed` 或 `validation_failed`，`retranslation process` 在完整写出合法的 partial candidates、validation evidence 和 `result.json` 后返回 non-zero；human summary 仍显示 `FAILED`，`--json` 仍先输出完整结果再以 non-zero 结束。调用方必须同时保留输出 evidence 并按 shell status 判定失败，不得把已保存的 partial evidence 当成整批 PASS。

`retranslation export`、`retranslation process`、`retranslation revalidate`、`retranslation retry`、`quality-check scope` 与 `retranslation review scope` 默认输出适合复制的人类摘要；成功 Unit、reusable Unit 和 carry-forward Unit 不逐条展开，失败 Unit 保留原因与 evidence path。`quality-check scope` 的 human summary 最多显示本轮 60 个 pending Unit，并在 Page / Example 边界截断；legacy `retranslation review scope` 仍最多显示 30 个。已有机器调用方应显式传 `--json` 获取完整稳定 JSON；scope 的 JSON 始终包含完整 pending 列表，JSON 写 stdout，错误与诊断写 stderr。

### 提交前 whitespace 检查与 EOF 契约

`git diff --check` 是所有正式提交前的必做检查。Retranslation 文本 artifact 的统一 EOF 契约是：文件以**恰好一个 LF**结束，不得在 EOF 保留额外空行。不为 `data/retranslation-runs/` 设置 Git whitespace 豁免。

对于新增的 passed candidate，Git 的 `space before tab in indent` 可能来自 source-owned code block 的原始混合缩进。此类诊断仅由共享提交前只读命令逐文件、逐物理行证明后分类，不关闭 Git 规则、不改 source/candidate/validation、不豁免目录。其它所有 Git diagnostics 仍拒绝。必须绑定显式完整 package、当前 source SHA、batch manifest/result、passed validation 的 candidate SHA、实际 staged bytes、当前 validator 与 source adapter 的有序代码块 identity/skeleton/完整物理行缩进。每一条混合缩进须在相同 source code block 的同一物理行拥有完全相同的原始前缀；新增、移动、变更、未知、重叠或不可证明 ownership 均 fail closed。只有新增 candidate 文件可以取得此证明，其他 staged 文件仍按普通 Git 检查。不得把历史计数相同或普通 validator PASS 当作缩进证明。此提交检查与原 trailing-whitespace/EOF eligibility 及 Independent QC 分离，不建立新的生命周期、receipt、语言 rating 或历史 validator authority。

已暂存 exact scope 后执行：

```sh
go run -mod=readonly ./cmd/tour-i18n retranslation artifact-check \
  --content-package <registered-package> --locale <locale> --batch-id <batch-id>
```

| Formal Command Contract v3 | Contract |
| --- | --- |
| COMMAND / OPERATION | `retranslation artifact-check`，readonly Git commit hygiene |
| INPUT_KIND / PATH | 完整 Git index、显式当前 registered package、现有 processed batch；locale/package/batch 均为 identifier，不是 path |
| FLAGS | 三个必需 selector；不接受 positional、partial Unit scope、record/apply；重复 selector 拒绝 |
| STDOUT | JSON：staged_files、source_owned_indents、index_identity_sha256、proved_files、mutation=none |
| MUTATION / IDEMPOTENCE | 无 mutation；每次重新读 index 和 evidence，不写 receipt、不修改 Git config 或 artifact |
| CURRENTNESS / PRIOR / CAS | 当前 source、passed evidence、staged bytes 与完整 Git diagnostic；返回前重读 HEAD 和 staged diff identity；调用方仍须核对 exact staged scope，且仅在 index 未变化时提交 |
| SUCCESS_STOP / FAILURE_STOP | PASS 后停止供维护者提交；任意无法证明的 warning、其他 whitespace error、identity/scope drift 或 I/O error 立即停止；不提交、不自动修改、不降级 Git gate |
| RECOVERY / REPLAY | 保留原 evidence 与 index；只读诊断，不重写历史，不以更改 Git 配置取得 PASS |


新导出的 batch 在 manifest 中声明 `artifact_eof: single_lf`，并按以下边界执行：

- exporter 在写入 Page `.article` 和 Example `.txt` input 前规范化 EOF；`source_sha256` 仍绑定原始 TranslationUnit source 字节，`input_sha256` 绑定规范化后的 protected input；
- ChatGPT 或 Codex 生成的 `raw-responses/*` 与 `retries/*/attempt-NNN.*` 必须以恰好一个 LF 结束；
- `retranslation process` 和 `retranslation retry` 在 restore 前检查对应 raw artifact；EOF 不合规时直接失败，不自动改写 raw response，也不产生部分 candidate 或 validation evidence；
- restore 成功后，process/retry 在 validation 与写入前将 Page `.article` 和 Example `.go` candidate 规范化为恰好一个结尾 LF。

历史 manifest 没有 `artifact_eof` 字段时，流程仍按历史字节进行兼容验证；不得为追加新字段或消除历史 warning 而改写已提交的 batch artifact。该兼容边界不是新 batch 的 whitespace 例外；新 batch 必须满足上述 EOF 契约和 Git 提交检查合同，仅允许上述逐行 source-owned 证明分类。

## 4. Revalidate：validator 修复后重验或恢复同一 attempt

当已处理 Unit 的 restore 已成功、candidate 已存在，而旧 `validation_failed` 已确认来自 validator 规则错误或规则更新时，使用：

```bash
go run -mod=readonly ./cmd/tour-i18n retranslation revalidate \
  --locale <locale> \
  --batch-id <batch-id> \
  --unit-id <unit-id>
```

普通路径重新生成并核对 protected input，确认当前 validation、raw response、restore 结果、candidate、manifest 与 `result.json` 的 identity 一致，然后只用当前 canonical validator 重验现有 candidate。它不生成或修改 raw response/candidate，不增加 translation attempt；当前 validation 的 `attempt` 与 `raw_response_path` 原样保留。

对 `current_validation` feedback 的普通 successor（不含 transport recovery、representation bridge，且不含 installed approved-interval selection/proof），若已有 restore 成功的 candidate，revalidate 使用现有 sealed reopen 验证 exact Unit、source、package/scope、previous Snapshot 与 finding/lineage，核对 manifest/result/validation 和 saved input SHA，然后用当前 canonical validator 重验现有 candidate，不为此重建 historical Generation input 或 decoder。已有 candidate SHA binding 必须先 exact 匹配，不能借 revalidate 接受被替换的已绑定 candidate。旧 evidence 无 binding 时，新重验只证明本次实际验证的 bytes，不补称旧 invocation 曾绑定该 SHA，也不重建或改写旧 archive。`restore_failed` 的恢复及其它 feedback 路径仍执行原严格 restore/provenance 校验。若 initial imported Generation Bundle 含 approved-interval selection/proof，revalidate 仍按 [approved-interval migration contract](CURRENT_VALIDATION_APPROVED_INTERVAL_MIGRATION_DESIGN.md) 执行原 strict decoder/provenance preflight，不能刷新或绕过 stale installed proof；malformed selection、未选中的 extra proof 或 import/archive 读取错误均 fail closed。

每次更新前，旧 validation evidence 按原始字节归档到 `revalidation-history/<flattened-unit-id>/revalidation-NNN-validation.json`。这个连续编号只表示 validator revalidation 次数，不是 translation attempt。随后命令原子更新当前 `validation/<unit>.json` 和 `result.json`。默认 human summary 显示 attempt、revalidation 序号、前后状态和 history/current evidence path；`--json` 输出完整 revalidation result。

发现批次内的 `generation-imports/import.pending` 或 `.update-staging-*` 残留时，原操作的写入状态未确定。停止该批次的 Bundle 导出、当前检查、导入、处理、retry 与 revalidate，保留现场及旧文件备份。先只读核对 manifest、原响应、attempt、validation、result 与来源记录，不删除、不自动重放。本次调用尚未写入不表示上次操作无变更。

对于已确认的 adapter/validator 误报，`restore_failed` 且尚无 candidate 的 Unit 也使用上述共享命令恢复。原 manifest、source、protected input、完整 glossary、原 invocation context 与 raw response 必须仍 current；原 imported Generation Bundle archive 与 import provenance 必须精确绑定同一 Unit、raw bytes、provider/model 和 attempt（历史正式表示沿用已有 GenerationOrigin verifier）。仅允许 validator authority 代码变化，不重新执行语言 Generation，也不增加 attempt。pending import、stale input/glossary/provenance、现存不明 candidate 或再次 restore failure 均在 mutation 前停止。

恢复时从同一 raw response重新 restore，以既有 EOF 契约写 candidate，并执行当前 canonical validation。旧 validation **原始字节**保存在既有 `revalidation-history/<flattened-unit-id>/revalidation-NNN-validation.json`；旧 `result.json` 原始字节同时保存在同目录的 `revalidation-NNN-result.json`。candidate 与 current validation/result 使用既有 file-update transaction 一起落盘，历史 require-missing，不覆盖旧 evidence。真实 candidate defect 保留为新的 `validation_failed` evidence，CLI 在输出 evidence 后返回 non-zero，停止并决定 exact retry；不自动修改语言。

Candidate Snapshot 仍读取当前 `validation/` evidence，并绑定其 SHA-256；revalidation 后的 evidence 是最终 evidence，但 attempt 仍由未变的 raw-response provenance 决定。非 `restore_failed` Unit 缺 candidate 仍禁止恢复；真正需要新译文时使用 Retry，而不是借 revalidate 伪造 Generation。

Automatic validation schema v2 显式增加可选 `candidate_sha256`：process/retry/revalidate 在当前 validator PASS 后写入实际 candidate bytes（含既有 EOF 规则）的 SHA-256；新失败 evidence 不授予 PASS binding。严格 reader 拒绝 malformed SHA 或没有 candidate path 的 binding。它属于原 validation JSON，进入现有 validation bytes hash / Snapshot evidence identity，不引入新 authority、receipt 或 CLI。旧 v1/v2 evidence 没有该字段时不推断、不自动升级；历史 bytes 原样保留，显式 revalidate 仍按既有 transaction 将旧 validation 原字节归档后发布新 evidence。

Candidate Snapshot 仅对具有该 binding 的普通 `current_validation` successor 使用 current candidate eligibility 路径：candidate path/bytes/SHA、Unit/result/status/attempt、当前 source、active validator、完整 glossary Review、membership、exact reopen finding/scope/lineage 全部必须通过，commit 前重新检查。候选被替换成另一份同样通过 validator 的译文也会因 SHA mismatch 失败。此路径不为证明 candidate 未变而重放 historical raw/decoder/approved-interval implementation；历史 Generation/provenance 留作 audit/recovery 的独立 evidence。旧 unbound evidence、其它 feedback 与 transport-recovery/representation-bridge invocation 不取得该例外，继续原严格 reader；新 candidate 不继承旧 Reviewer A，后续 Independent QC、Surface 与 Production gate 不变。command currentness/consumer 语义已变化，首次真实 revalidation/Snapshot 前仍须完成 current docs → implementation → direct contract tests 的 first-real-use gate。

批次根目录、manifest、inputs、raw、validation、result 和目标父目录须为真实路径。拒绝符号链接、悬空占位、非普通文件、重复目标和含歧义成员的 JSON。单 Unit retry 和 revalidate 也会写回整份 `result.json`，写前必须核对完整的有序成员、计数、路径、状态与各自的 validation、attempt。保留未选 Unit 的原始证据，无须为它们运行新一轮语言工作。旧 v1 的 page 汇总本身不含 error 字段，原 validation 按历史格式验证和归档。

retry 和 revalidate 共用批次文件事务。先准备所有新文件，再按顺序替换。失败时逆序还原。若还原失败，错误列出保留备份的 staging 位置，此时必须按 `mutation=unknown` 停下并核对现场，禁止重放或清理备份。

## 5. Retry：只处理 restore/validation failure

Retry 只用于：

- `restore_failed`；
- `validation_failed`。

它不用于翻译质量修改。ChatGPT 或 Codex 读取失败 evidence 和原正式输入，生成下一份连续编号的原始译文：

```text
retries/<flattened-unit-id>/attempt-NNN.article
retries/<flattened-unit-id>/attempt-NNN.txt
```

`raw-responses/<unit>.*` 是正式 attempt 1，其初始 validation evidence 也记录 `attempt: 1`。因此首次 retry 必须写入 `attempt-002.*`，不得创建 `attempt-001.*`；之后从当前 validation 的 attempt 依次加一，且不得覆盖已有 attempt。`attempt-001-validation.json` 是 retry 命令归档的初始 validation evidence，不是需要模型生成的 retry raw response。ChatGPT retry 先写同目录隐藏 staging file，完整核对后再原子 rename 为正式 attempt 文件。

文件已存在后再执行：

```bash
go run -mod=readonly ./cmd/tour-i18n retranslation retry \
  --locale <locale> \
  --batch-id <batch-id> \
  --unit-id <unit-id>
```

`retranslation retry` 本身不调用模型、不生成或改写译文；它只处理已经存在的 retry raw response，归档前一份 validation，并更新目标 unit 的 candidate、validation 与 batch 汇总。

`retranslation retry` 默认只输出目标 Unit 的 PASS/FAILED、当前 attempt/status 和整个 batch 的 restore/validation 汇总，不展开 batch 中的全部成功 Unit；失败时同时显示当前失败原因及 candidate/validation evidence path。需要完整 `RetranslationProcessResult` JSON（包括 `units` 数组）的机器调用方必须显式传 `--json`。

### 同批次、同 attempt 的 exact-scope 批量 retry

```text
retranslation retry --content-package <registered-package|tour-v1> \
  --locale <locale> --batch-id <batch-id> --attempt <2..999> \
  --unit-id <id-1> --unit-id <id-2> [--unit-id <id-N> ...] [--json]
```

显式列出 2～60 个互异的 Unit ID。batch-id 是 repository 中已 process 的批次 ID，输入
是该 batch 内各 Unit 已就位的下一连续 retry raw 和原模式要求的 import evidence。每个
Unit 必须仍失败，且下一 attempt 与 `--attempt` 相同。缺少 selector、foreign Unit、
重复 ID、已通过、已消费的 attempt、历史间断或 provenance 不符均拒绝。单 Unit
调用继续从当前 validation 推导下一 attempt，不接受 `--attempt`。

同一 invocation 串行 restore/validate，复用完整 batch preflight 和 readonly 输入准备。
每个 Unit 沿原 ordinary、WS1 或 fresh Surface 语义校验。发布前重新验证批次 authority、
逐 Unit import/history 和当前目标文件及 result bytes。readonly guard 全部完成才进入现有
文件更新事务。调用期间由 Maintainer 保持该批次独占，不能同时执行 import/process/retry
或手工编辑。没有外部 PRIOR/CAS 参数。内部比较准备时读到的 bytes 和下一份 history 的
缺席状态。

正常 restore/validation FAILED 是已消费的 Unit 结果，继续处理后续目标。所有目标通过
完整性检查后，一次发布各目标的 current candidate/validation、前一份 validation 归档
和最终 `result.json`。历史归档仍 require-missing，raw/import 和未选 Unit 保持原样。
CLI 成功退出时逐目标打印原 retry summary，或用 `--json` 输出一份最终原 schema
`RetranslationProcessResult`。逐项核对状态与 attempt，停止于当前 batch 结果。

任何完整性或 currentness error 会停止且不发布本次准备的结果。写入阶段故障时事务尝试
回滚，mutation 可能 unknown，CLI 返回非零。若发布后输出失败，结果仍以磁盘证据为准。
先核对磁盘再做下一步，禁止自动 replay。此前已完成的 Unit 保留，命令没有幂等重放语义。
此次批量 CLI 合同须由 Coordinator 在正式使用前完成 [first-real-use gate](WORKFLOW_HANDOFF.md#formal-command-contract-v3)。

### Protected structural-whitespace 的 attempt-bound codec

对于 original task 为 `translation-unit-surface-fresh-generation`、已 restore 成功而
validation 失败的 exact Unit，若普通/representation transport 无法合法修复，可显式
使用同一 retry family 的 `--fresh-surface-retry`。它从当前 protected source/glossary
完整生成单 Unit，保留原 batch/reopen/finding 与下一连续 attempt，不编辑旧 target。
严格 admission、Bundle-local mode、no-overwrite 与 first-real-use 合同见
[fresh Surface retry](SURFACE_REVISION_TRANSPORT.md#已-process-的-fresh-surface-unit显式-source-only-retry)。
不得自动 fallback、改写旧 evidence、继承旧 A 或跳过 Independent re-QC。

`validation_failed` 本身不保证 ordinary retry 可执行。对 source-owned Page，若原 raw
的 exact token expansion 证明某个 whitespace-only 行全部来自 protected formatting atom，
且没有 editable bytes，ordinary export/preparation 拒绝并报告
`protected-response representation cannot express this validation repair`。有合法 editable
ASCII 行尾空格的普通 retry 保持原行为；不分析其它 validator failure 的可修复性。

普通 retry 若继承已导入的 representation lineage，先验证该 attempt 的 raw、import 与归档
lineage，再由该 invocation 的 decoder 严格复原并核对已记录的失败 candidate。仅当行尾空白
可逐字节映射到 editable raw，并且临时删除这些字节后精确 Restore 为预期 candidate 时，才
允许普通 retry。opaque bytes 和 WS1 的显式准入继续由各自的 proof 控制。

此 exact class 可显式使用 `generation-bundle export --protected-whitespace-repair`，
同时提供原 `--locale`、`--batch-id`、唯一失败 `--unit-id`、`--output`，registered package
仍必须显式提供同一 `--content-package`。不修改原 batch/input/Unit 或旧 attempt，不记录
reopen/bridge，不使用 `representation-machine` 的 duplicate-prose-literal authority。

codec schema 为 `go-tour-i18n/protected-structural-whitespace-attempt/v1`，仅封存在既有
Generation Bundle 的 `formal/whitespace-attempt/codec.json`。同目录保存 original raw /
candidate / validation、previous raw / validation 的 exact bytes 和 `response.article`；
不增加 repository receipt、pointer、通用 registry 或独立 recovery lifecycle。它绑定 locale、
batch、下一连续 attempt、完整原 Unit record/source/input/manifest、glossary、original decoder
identity、exact import/archive、source/token/candidate coordinates 与 expected repair SHA。

Generation **只能输出该 `response.article` 的 WS1 tokens 与 exposed ASCII whitespace**。
所有词句、code/link/API/directive/literal、LF 和结构均是 opaque copied slices；slots 只接受
原空白或删除，不接受任何新词句/空白、partial spelling、token 编辑/复制/换序或正文移动。
额外的原本 editable 行尾 ASCII 空格也仅收窄为原样/删除，不获得其它 prose editing 能力。
source proof 支持无 binding 的 prose formatting atom 中 LF 后的缩进，下文限定已封存
ordinary Page 的单个段落边界空格 proof。其余 boundary、code/pre、literal、attribute、
hard break、显式 whitespace styling 或不唯一 ownership 均 fail closed。
baseline 必须 exact restore 原 failed candidate；原 ordinary decoder 与 original raw 永久保留。

已导入的 bounded Surface revision 可显式进入同一 WS1 retry，但必须证明初始
import/archive、完整原 capability、exact Unit/reopen/finding、raw 和失败 candidate。
source-owned Surface ordinary inverse 必须 exact restore 该失败 candidate，再由既有
structural whitespace inspector 证明删除坐标。新的 retry 只含 WS1 编辑表示，不重建
已消费 Surface capability 的 current editor，也不授予其它 Surface/QC 编辑范围。
完整 current package、全部 formal source/input、glossary Review、失败 scope、连续 attempt、
immutable evidence 和 active validator 仍由原 export/import/retry gates 独立校验。
已导入并产生正式 result 的 exact QC bridge batch 在 retry 中消费初始 archive、原始
manifest/raw/import、冻结 bridge/finding 和当前完整 source/validator 资格。当前 retry
不重新准入已经消费的 predecessor revision；不得用该历史读取路径建立新 batch。
普通 QC revision 的 WS1 Bundle 同样只提供 exact 失败 attempt 的 deletion-only codec，
无需再次构造整批原 revision 的语言编辑输入；完整 batch、源、glossary 与导入证明仍校验。
已经由 imported ordinary bridge/lineage 精确封存的 private Page source mapping 可复用其
source-owner trace：重新解析必须证明相同 source identity、逐 slot 物理坐标和全部 token
metadata；仅旧合法 mapping 的 opaque atom values 可以不同。此 proof 不开放其内容。
唯一额外的边界空白 proof 复用既有 Markdown paragraph-tail space source predicate，
仅当其原 locked 单个 ASCII space 位于目标独立 whitespace-only 行、其余 boundary
字节不动，且整个删除结果通过结构与逐字节 rendered HTML 等价验证时准许 WS1 删除。
其它 structural boundary、hard break、code、literal、attribute、directive 与 styled
whitespace 仍拒绝。existing codec schema、attempt 与 Independent QC 不变。
后继普通表示从同一 sealed origin compose，保留已有 private mapping、teaching checks、
opaque payload 与旧 deletion，按新 proof 仅删除本次空白。没有 exact initial Surface
archive 或无法证明 inverse 时拒绝，不 fallback 到 canonical English mapping。

机器只构造 opaque slices/coordinates，不生成或修改目标语言内容，也不授予 QC/A 或 PASS。

| Formal Command Contract v3 字段 | Contract |
| --- | --- |
| COMMAND / OPERATION | 现有 `generation-bundle export` 的显式 bounded retry transport mode |
| INPUT / FLAGS | exact current failed Unit/batch；`--protected-whitespace-repair` 至多一次、必须配 `--unit-id`；不得与 approved-interval selection 混用；不支持未知 decoder/class |
| PATH / STDOUT | `--output` 是新 ZIP path，建议 repository 外；stdout 沿用 export 的 locale/batch/task/attempt/count/identity；`--current-check` 可组合 |
| MUTATION / IDEMPOTENCE | 只发布新 transport ZIP，不写 lifecycle；existing output/no-replace 冲突拒绝，不 overwrite/no-op |
| CURRENTNESS | complete package/batch、原 source/input、glossary/current authority、原/previous evidence/provenance 与 fresh codec reconstruction；standalone current-check 不接受此 override，只消费 ZIP 冻结 mode；不缓存 PASS |
| PRIOR / CAS | previous validation/result 必须仍是相同 current failure，attempt 连续；export 返回前重读 proof；import 保留 absence/pending/no-overwrite 与真实 provider/model |
| SUCCESS / FAILURE STOP | export 成功后停止交接；任何 scope/hash/codec/coordinate/currentness drift 不发布 ZIP。先 preserve/diagnose，不 replay/retrofit |

目录 import 与 Result ZIP path 共用 exact codec/attempt 绑定与 restore/hygiene/active validation。
process/retry 仍正式记录 automatic validation；revalidate 与 Snapshot/QC historical readers 从
该 exact attempt 的 import receipt/archive 重建，不读取 latest 作为 decoder fallback。旧 raw /
validation 仍按既有 retry history 原字节归档；后续 failed codec attempt 只能显式绑定同一
immutable origin，不能借 retry 换 scope。独立 re-QC/A-only 等后续 gate 不变。

这是修改后的 formal command/currentness/consumer contract。第一次真实使用前必须由
Maintainer Local 重新完成 current docs → implementation → direct CLI/contract tests gate。
工程测试不授权任何真实 export/import/process。已有 partial Generation outputs 保留真实
bytes 与 provenance，本 capability 不授权重生成、改写或隐式绑定到另一 invocation。

## 6. Candidate Snapshot

Candidate Snapshot 的 scope 必须由下述显式 contract 确定，不从 Snapshot ID、batch 名称或命令经验推导。省略 `--content-package` 的正式 CLI 固定选择 native Tour workflow（当前 103 Page + 19 eligible Example）；`site-v2-shell-*` 这样的 Snapshot ID **不会**选择 shell package。完整所选 scope 的所有 TranslationUnit 都有通过 automatic validation 的最终 candidate 后，才能生成 Snapshot。

approved-interval 的完整 historical PASS 按 [Snapshot admission 合同](TRANSLATION_TASK_SPEC.md)
核验：历史 result/validation/raw/import/archive/proof integrity 与当前 decoder/proof reproduction
分开。implementation SHA/producer/decoder drift 本身不撤销历史 PASS；仅在全部 typed semantic
evidence 和非 implementation dependencies exact、原批完整 PASS/最新选择无冲突、raw exact
还原 candidate 且当前 active validator/source/membership/eligibility 全通过时，允许 Snapshot
继续。tampered/missing evidence、semantic invalidation 或当前 validation failure 仍 fail closed。
不改历史 evidence、不刷新旧 invocation、不自动继承 A，且仍须实现后的 first-real-use gate。

Tour legacy/default 命令保持：

```bash
go run -mod=readonly ./cmd/tour-i18n quality-check snapshot \
  --locale <locale> \
  --snapshot-id <snapshot-id>
```

non-Tour 必须显式选择完整 registered package，先 readonly preflight：

```sh
go run -mod=readonly ./cmd/tour-i18n quality-check snapshot \
  --locale <locale> --snapshot-id <new-unused-id> \
  --content-package <registered-package> --preflight
```

`site-v2-shell` 选择当前 package authority 的完整 physical Page scope，Homepage 始终是一个 Page TU；protected slots 不是多个 Unit。preflight stdout 的 `manifest.content_package` 给出 `id`、`authority_sha256`、`scope_identity_sha256`、完整 ordered `unit_ids` 与当前 source/representation authority references；顶层 `recorded=false, mutation=none`。它不创建 Snapshot、QC result、finalization 或 authorization，也不预留 ID。

只有维护者另行授权后，才用同一 scope/new ID **去掉 `--preflight`** 创建；不是增加 `--apply`/`--record`。创建会重新计算全部当前 proof，不信任先前的 preflight stdout。package omission 不能继承 hidden caller scope；Snapshot 自己解析/传递 `QualityCheckSnapshotOptions.ContentPackage`，不会让 generic dispatcher 静默吞掉选择。原内部 API 的显式 catalog-scoped legacy callers 保持兼容，但不作为 formal CLI contract。

### Candidate Snapshot command contract

修改后的 CLI 第一次真实使用前，必须按 [Formal Command Contract v3](WORKFLOW_HANDOFF.md#formal-command-contract-v3) 在实现完成后顺序核对 current canonical docs、implementation、direct CLI tests；不沿用旧 contract verification。

| 字段 | Contract |
| --- | --- |
| COMMAND | `quality-check snapshot` |
| OPERATION | 默认 `create`；`--preflight` 为 readonly selection/currentness |
| INPUT_KIND | 当前 native Tour 或显式完整 registered package 的 validated workflow candidate set。source successor 模式另消费已封存 ready Current Translation Authorization 和当前 source manifest |
| INPUT_PATH_CONTRACT | `--locale`/`--snapshot-id`/`--content-package` 是 identifiers；路径型 Snapshot ID 如 `../x` 拒绝。`--source-predecessor` 仅接受已有 authorization 文件的仓库相对路径，absolute path、traversal 或 symlink 拒绝 |
| REQUIRED_FLAGS | `--locale`、新的 `--snapshot-id`；non-Tour 必须有单个非空 `--content-package` |
| FORBIDDEN_FLAGS | `--id`、`--unit-id`、`--unit-kind`、`--start-index`、`--limit`、`--apply`、`--record`；不支持 partial/mixed scope、重复 package flag 或 positional args |
| STDOUT | create 保留原 path/count 文本，显式 package 另打印 package/authority/scope identity；preflight 为 `{manifest,recorded:false,mutation:"none"}` JSON |
| MUTATION_EXPECTATION | create=known，仅新建 manifest；preflight=none |
| IDEMPOTENCE | write-once，不覆盖、不把重复 ID 当 success/no-op；已有 ID（包括空目录）preflight/create 均拒绝 |
| CURRENTNESS_CHECK | registry/package authority与完整ordered scope、source/adapter/representation authority、当前glossary review、latest candidate/input/raw/validation SHA及active validation；提交前重读selected evidence、source/context与mode，不复用旧PASS |
| PRIOR_OR_CAS | source successor 用单个 `--source-predecessor` 固定已验收前驱。完整独立复评根使用 `--full-rereview --previous-snapshot-id <finalized-id>` 选择机器 baseline，后续 exact revision Snapshot 使用 `--previous-snapshot-id <本轮直接前驱>`；两种均排除 `--source-predecessor`。默认模式无 predecessor 参数。preflight 不授权 CAS；destination 必须 absent，提交沿用 no-replace directory publication（当前 Linux amd64；不支持的平台 fail closed） |
| SUCCESS_STOP | preflight 后停止审阅scope；create后停止核对manifest，不自动执行QC |
| FAILURE_STOP | unknown/unregistered/missing-authority package、scope/identity/source/validation drift、existing ID或I/O失败立即停止，不回退Tour、不缩减范围、不覆盖 |
| RECOVERY / REPLAY | 保留既有manifest/evidence。create失败先只读核对是否已发布或存在staging；不盲重试、不复用已存在ID、不自动delete/repair。新的scope需新unused ID |

新 explicit package manifest 在 schema v1 中增加 optional `content_package`；旧 Tour 与无此字段的旧 package Snapshot 保持原 reader。新字段必须与当前/显式历史 registered descriptor、完整 Unit/source membership 对齐；current QC reader 还验证 current authority refs。后续 package 的 `quality-check scope` / Reviewer / record / finalize 仍须显式选同一 `--content-package`，不能让 package Snapshot 在默认 Tour catalog 下继续。历史 projection 只解析 exact bound package identity，不用路径相似性冒充 current authority。

source successor 模式使用 `quality-check snapshot --source-predecessor <repository-relative authorization.json>`，其余 flags 与前述完整 Snapshot 相同。使用已获批准的产品前驱，绑定 `current_revision.source_successor`、原 Snapshot manifest、当前 adopted source manifest，以及新机器结果的 exact delta。封存前驱需有完整原 A 和资格；registered package 在创建时核对 active closure 的 Page Finalization，Tour 核对已安装候选。未变 Unit 重新核对原候选、当前 source、protected input、validator 与 Unified Glossary Review。改版 Unit 必须使用正式旧新映射、新的完整机器结果和该次 Generation provenance。`quality-check scope` 默认消费绑定的前驱，显式提供的前驱须一致，Reviewer 只接收需要新 A 的范围。该证明随既有 Snapshot 保存，使用原历史引用读取旧版本。它不写入独立授权文件，也不重新开启已经消费的历史 Surface invocation。

完整独立复评根将 `current_revision.baseline` 绑定到 `current_reattestation` 内原 Finalization 的 manifest。若原选择全部未变，`delta` 为空。首次升级还可包含[有完整证明的混合候选](CURRENT_TRANSLATION_AUTHORIZATION.md#首次升级中的混合候选)，其非空 `delta` 逐项列出实际替代。当前选定集合必须完整通过，原评估中的历史失败和 stale 仅能由精确后继解决。复评根从零个语言判断开始。后续 exact revision 的 Snapshot 绑定本轮直接 predecessor 和非空 delta；冻结机器证明、当前 validator、真实 B/C/D、import/archive/attempt 和历史 bridge 证据继续核对。已完成 bridge revision 的 Snapshot 验证历史输入与实际 imported transport，不重复新 revision 的 successor admission。完整工作集、首组明确授权和其后新 A carry 见 [QC lineage preflight 与完整重审](TRANSLATION_QUALITY_REVIEW.md#qc-lineage-preflight完整重审与-surface-定向纠错)。

Source successor 原安装检查属于创建及其直接 native promotion 的准入。后续完整复评和合法 revision 可通过 sealed predecessor 证明原安装的 exact identity，并独立验证当前 source/candidate/validator；新的 A-only Finalization 升级为 current canonical authorization 时，使用本轮 accepted candidate 的实际安装 projection。详见 [共享 current authorization](CURRENT_TRANSLATION_AUTHORIZATION.md#executable-contract)。

错误 scope invocation 已创建的 Snapshot 也是 immutable artifact。例如 `site-v2-shell-qc-003` 实际保存 Tour scope，必须保留，不能删除/重写/复用该 ID；修复 contract 后需另用未使用的新 ID（如经核对未占用的 `site-v2-shell-qc-004`）。Snapshot 名称不能反向改变它已冻结的 scope。

Snapshot 命令本身只创建：

```text
data/quality-check-snapshots/<locale>/<snapshot-id>/manifest.json
```

Snapshot 按 Catalog 的 Page 顺序、再按 eligible Example inventory 顺序冻结完整 workflow。当前基线是 103 Page + 19 eligible Example = 122 TranslationUnit。每个 unit 先按 batch number 选择最新的一份结果，再要求它匹配当前 source revision 且状态为 `passed`；最新结果失败或 identity 不匹配时都禁止回退旧 batch。Snapshot 同时校验 manifest/source/input/candidate/validation identity、相关 SHA-256、restore 绑定和 retry 最终 attempt。

finalized A predecessor 保存旧 representation IDs 时，mixed Snapshot 可以复用既有 replacement resolver、applied reconciliation 与 successor verifier，将完整 baseline 投影为 current membership。每个 changed ID 必须有 exact source/package/stable index/route mapping；machine carry 必须绑定原 A 与当前 receipt/path/SHA，fresh successor 必须绑定同一 predecessor 的 representation-machine reopen、完整 Generation provenance 和当前 validation。未变 Unit 仍须通过当前 eligibility 与 frozen invocation integrity；不为 carry 重建历史 editing transport。baseline manifest、QC 与 finalization 保持 immutable。

该投影复用 schema v1：`current_revision.baseline` 绑定历史 finalized Snapshot，`current_revision.delta` 只包含 fresh language work；machine carry 位于 Unit 的 `representation_reconciliation`，不进入 Reviewer delta。原 baseline 没有 `current_reattestation` 时不补造该字段，current reader 必须重新验证完整投影，不能将任意 latest passed candidate 当成授权 replacement。fresh delta 不继承旧 A，仍须 independent re-QC 与 A-only finalization。

Manifest 只引用仓库中已有的 glossary、source、candidate 和 validation 文件，不复制这些文件，不创建 `_content`、ZIP 或 review artifact。该命令不修改 `locales/<locale>/status.tsv`，不执行 Quality Check、Final Review 或 promotion。后续 `quality-check record` 可以在同一 Snapshot 目录新增独立的 `quality-check-results.json`，但不改写 manifest。

新流程只使用 `quality-check scope --locale <locale> --snapshot-id <snapshot-id>`；revision 后另加 `--previous-snapshot-id <previous-snapshot-id>`，只 carry-forward 上一轮 A 且 source/candidate/validation/attempt identity 完全相同的 Unit。`retranslation review scope` 仅为 legacy Final Review evidence 的读取和验证保留，不属于新流程。glossary snapshot mismatch 是 scope 的整体 blocker，不是 unit pending。

实际 Reviewer 输入从同一 Snapshot 的 current scope 导出。正常首轮省略 `--limit`，Tour Page 和 Example 分别以 JIT 准备一份 Bundle。

```sh
go run -mod=readonly ./cmd/tour-i18n quality-check reviewer-bundle \
  --locale <locale> --snapshot-id <snapshot-id> \
  [--previous-snapshot-id <snapshot-id>] \
  [--start-index <next-stable-index>] \
  --output /tmp/<locale>-<snapshot-id>-qc-<stable-index>.zip

go run -mod=readonly ./cmd/tour-i18n quality-check reviewer-bundle-check \
  --bundle /tmp/<locale>-<snapshot-id>-qc-<stable-index>.zip
```

bundle 冻结工作集、Snapshot、完整 glossary、逐 Unit source/target/input/validation 和审核 scope。正常首轮回传同一份独立 Reviewer 的 evidence 与 judgments，使用 [Bundle-bound record](TRANSLATION_QUALITY_REVIEW.md#同一-reviewer-working-set-的异构结论记录)检查完整 exact-set 后一次记录。

## 7. Quality Check 与 revision batch

若已记录的 B/C/D finding 被原独立 Reviewer 因 exact source mismatch 正式撤回并纠正为 A，先按 [recorded judgment correction contract](TRANSLATION_QUALITY_REVIEW.md#已记录-quality-check-judgment-的-source-mismatch-correction) 使用 additive `quality-check correct`；不是 translation/retry，也不能用 legacy review supersede 或手改 results/candidate。原 QC bytes 冻结，effective scope 仅更新 exact Unit；先由 Maintainer Local 完成新 CLI first-real-use gate，record 后重新读取 scope，只对剩余 B/C/D 进入 revision。已失败的 zero-output Generation 保留原事实，不 replay/retrofit，correction 不创建 successor batch。

ChatGPT Quality Check 必须以同一份 Candidate Snapshot manifest 为审核范围，不得自行从各 batch 中重新挑选 candidate。首次 locale 没有历史 QC result 时，`quality-check scope` 必须返回全部 Unit pending。完成实际审核后用 `quality-check record` 或 `quality-check record-batch` 写入该 Snapshot 的 `quality-check-results.json`。全 A 后由 `quality-check finalize` 生成唯一 promotion authority。当前严格生产策略只接受 A：

- A：通过 Quality Check；
- B、C、D：未通过质量 gate，必须进入 revision batch。

正常首轮及旧分组按[共享调度](SHARED_TRANSLATION_UNIT_LIFECYCLE.md#首轮调度与独立审核)。每个 Unit 独立判断。revision re-QC 仍由 current pending scope 决定，每次最多 60 并区分 Page / Example。

Quality Check 的质量修改不得使用 retry。Revision 流程为：

```text
创建新的 revision batch
→ re-export 对应 TranslationUnit
→ 选定的生成执行者重新读取完整正式输入并重新翻译
→ process
→ automatic validation
→ 生成新的完整 locale Candidate Snapshot
→ `quality-check scope --previous-snapshot-id ...`
→ 只对 identity 变化、无有效 A 结果或旧结果非 A 的 Unit 执行 ChatGPT Quality Check
→ `quality-check record` 记录新结果
```

重复以上流程直到 Quality Check 为 A。旧 batch 及其 evidence 保持不可变。

正式 revision export 必须显式给出产生 revision evidence 的 previous Candidate Snapshot：

```bash
go run -mod=readonly ./cmd/tour-i18n retranslation export \
  --locale <locale> --generator <chatgpt|codex> --allow-reexport \
  --previous-snapshot-id <snapshot-id> \
  --id <unit-id> [--id <unit-id> ...]
```

命令使用该 locale 当前选定的 Generation provider；ChatGPT 必须显式使用 `chatgpt`，Codex 使用 `codex`。两种路径的 revision eligibility 与 manifest feedback 字段完全相同。

新正式 revision 模式只允许以下 Unit：

- 同一 Snapshot 中 Quality Check 为 B/C/D 且 finding 非空；

Exporter 验证 Snapshot、Unit、result 与当前 source/candidate/validation/attempt identity；Quality Check A、缺失或 identity 不匹配均不能创建新 revision。普通精确 QC revision 扫描全 locale 共用编号及历史 manifest 的结构和 provenance，但仅解析所选 Unit 的历史 export 资格；无关的旧 Unit 无须在当前 Catalog 重建。同一 Unit 与同一前驱已有 revision export 即拒绝，包括尚无结果或已终止的 batch；已证实旧 transport 不可消费且完整 export-only 的切换按下文 exact supersession 合同执行。已存在的 batch ID 或其他 provider 已占用的编号也拒绝。current Glossary Review 仍是发布前置条件。

manifest 固化 `previous_snapshot_id`、`revision_feedback_source=quality_check`、`previous_rating` 与 `previous_finding`。历史 `revision_feedback_source=final_review` 字段及 parser 仅为已有 manifest/provenance 解释保留，不能创建新 batch。每批默认且最多 60 个，Page / Example 不混合，也不得为凑满批次扩大 revision scope；Revision 的正式翻译输入仍是 manifest、manifest 全部 `inputs/*` 与 locale glossary 三者不可拆分。

Registered package 使用显式 `--content-package` 和完整 current package Catalog。Snapshot、Unit 与可选 batch 参数均为 identity。成功只通过现有 namespace lock、staging 和目标缺失检查发布一个新 batch，`--json` 返回既有 export result。成功停止于新 batch，后续用同一 package selector 准备 Generation Bundle。明确发布前失败可在修正原因后重试。若写入终态未知，保留现场并先核对实际 batch 目录、manifest 与 exact Unit identity，再决定是否继续。禁止覆盖或盲重放。

### 术语表换版后的普通 QC 返修

历史完整性回答原 attempt 能否还原已审候选。当前机器资格另按现行 validator、术语表和完整候选清单判定。逐 Unit Compatibility 可证明旧保护输入仍有合法来源，不能代替当前可编辑性或语言判断。普通 `quality_check` 仍要求所选 Snapshot 同一候选的独立 B/C/D、原 finding 和精确范围。受影响的术语约束、现行验证失败分别按 glossary-stale 和 current-validation 的既有入口判定。

原生普通响应能用当前 decoder 精确还原时直接沿用。否则仅允许同一 source 上完整撤销 keep 的情形。用已归档 glossary 重建已保存的 input，校验兼容链、原 validation、候选、所选 attempt 和 raw，已有导入还要核对 receipt 和 archive。按源字节区间、保护类型、边界和原值逐一对应。撤销处放回字面值，其余位置保留各自绑定。必须精确重建当前保护输入，且原 raw 和当前模板按各自 decoder 与既有 EOF 合同还原到同一已审候选。新增、重叠、歧义或无法证明的保护变化均停止。registered Page 的 current editor、受限表示及既有 bridge 仍走各自合同。

首次准备、CURRENT 和导入均核验现行证据。原 raw、兼容链引用和当前模板分别进入 [Generation 输入身份](TRANSLATION_TASK_SPEC.md)。导入后重放该表示只使用初始归档绑定的引用，重新核验 TU 源清单、历史目标和证据。失败 attempt 不能替代原候选。普通 retry 仍编辑失败响应，输出使用当前 tokens。successor 前若候选清单变化，重新检查 Compatibility，按需正式重评后再消费。新候选必须独立复评，不继承原评级。

### Current source-owned ordinary revision

已导入的普通 retry 必须与同 batch 的初始 Generation archive 保持逐字节相同的 current editor、原 reviewed candidate/template、predecessor validation/manifest 和直接证据 inventory。失败 attempt 的 raw 是独立 retry 编辑基线。即使重新构造 retry ZIP 与 import receipt 的 SHA，仍不得代替该初始 codec 绑定。历史 Surface 等消费者沿用这一 selected attempt reader。

支持 current revision projection 的 registered Page，普通 QC exact export 自动使用既有 manifest 的 `protection_mode=source-owned-current-revision/v1`。CLI flags、完整 scope、source Unit/protected input identity 与 B/C/D finding 不变。当前 source owner 消费 Snapshot 选定 candidate、validation、attempt 和完整机器资格，使用实际已导入的 response mapping。确有旧 ordinary manual invocation 且不存在 import receipt 时，仍可使用现行严格 original-input/candidate inverse。任何已有 receipt 的 archive 缺失或损坏、restricted invocation 缺少表示证明、或者已使用 current editor 却缺少 selected import 均拒绝。旧 restricted/approved/WS1 表示只在首次建立当前编辑基线时沿既有冻结 reader 组合，并验证 byte-exact inverse；不要求额外逐 Unit bridge record。旧调用的语言权限不会继承。合法当前编辑器保留 ordinary Page 的 block/token/markup/technical identity 保护，并以 source-owned 教学注释角色证明开放自然语言 occurrence。全 Unit 的 B/C/D finding 与 same-class closure 授权范围不变。

Bundle 的 `formal/current-revision-transport/<unit-id>.json` 使用已有 Page projection/codec，`formal/protected-candidates/<name>` 是唯一编辑基线。附有 teaching section 时，该 body 只能在其独立 boundary 中编辑，ordinary response 中的原 body 保留，以避免重复或冲突编辑。Source、reviewed candidate、persisted judgment、passed validation、exact import/attempt 绑定及当前独立 validator 保留。新 Bundle CURRENT 和 import 重建 exact 输入；已导入 invocation 消费该 immutable archive 与直接 evidence refs，后续 successor 使用其 own codec，无须逐代重新准入历史 bridge。累计不可变 Snapshot evidence 验证保留。已经封存同 source 的 current-editor ancestor 时，后续 current eligibility 检查实际选定的当前 source、protected input、candidate、validation、attempt 和 active validator，复用已验证的 raw/archive 关系。历史 Finalization/authorization 消费 current editor 的初始 archive 及直接 ref，不反向追查旧 bridge 准入。旧 result aggregate 在编辑器构造时验证并复核，正常 history 继续绑定所选 candidate/validation 与 actual import。Source-owned soft-wrap proof 与已通过的 deletion-only WS1 继续使用原保护语义。初次编辑不改变合法基线的 protected formatting；若现行 artifact hygiene 发现机器缺陷，普通 retry 以本次失败的 protected response 为唯一编辑基线，确有 protected-only whitespace 时由既有 WS1 精确证明。其后 ordinary QC 使用新的修复映射。成组 retry 的结果可由 `stage generation-land --retry-handoff` 一次消费，见[确定性阶段命令](DETERMINISTIC_STAGE_COMMANDS.md)。

历史 archive 同时封存 ancestor protected raw 与不同的 selected editor template 时，首次 current revision 通过既有 historical invocation reader 验证实际选定 editor 的 template、lineage 和 exact accepted response。历史 decoder 负责已通过 candidate 的原始还原证明；current source owner 将已证明的 formatting atom 删除固化在现有 ordinary Page mapping 中并重验 byte-exact candidate inverse。新的 ordinary editor 保留已接受的空白以及所有必需 source tokens，继续依据本次 B/C/D finding 建立语言编辑资格。

旧 `default` revision 若有未消费的整个 export-only branch，且新的 current editor 证明其中至少一条此前 restricted representation 需要合法接续，可以使用相同前驱和包含该完整旧 scope 的新 exact non-A scope、新 batch ID 重新 export。原 manifest 与 inputs 完整且逐行相同，当前正式 finding 与真正 source/Unit 一致，任何 raw、import、result、retry、未知文件状态、已有 current editor 或被终止的 branch 均拒绝。旧 batch 保留编号与 bytes。新 batch 通过现有 stage generation-prepare 取得 CURRENT 后停止于真实 Generation。native 普通 Unit、显式历史 bridge、独立 Surface reopen 与旧已导入 invocation 继续按原合同。

### Integrated Surface historical predecessor revision export

已记录的 Integrated Surface exact TU reopen 使用同一个 `retranslation export`，增加 `--surface-reopen-id <reopen-id>`，并显式传 `--content-package <current-registered-package>`、`--previous-snapshot-id <reviewed-finalized-predecessor-id>`、`--allow-reexport` 和完整 exact `--id` 集合；需要固定 batch 时传 `--batch-id <provider-locale-number>`。Snapshot/reopen/batch 参数都是 stable identity，不是 JSON 或目录路径。Page/Example 不混合，最多60，subset/superset/duplicate、structured finding 与错误 predecessor 均拒绝。

对[正式 membership composition](LEARN_DOCS_MEMBERSHIP.md) 的 package，current Catalog 仍是完整 current membership。先经 shared reopen reader 完整重验 FAILED Surface receipt/current scope、原 closure/membership composition、所有 sibling predecessor 的 current authorization、current glossary/full Unified Review、source/protector/validator、exact candidate/validation/attempt 和 latest selection。随后仅以指定 predecessor 的正式 historical descriptor/effective original A 验证本次 feedback，不能要求单个 historical Snapshot 等于 current package 全集。该历史 scope 只用于 predecessor evidence evaluation，不替换 current scheduling Catalog，也不授权 sibling Units；缺失/错误/tampered membership、closure、sibling finalization 或任一 affected/stale/unknown 都停止。普通 `AssessCurrentTranslation` 的 single-complete-scope invariant 不放宽。

合法 sibling predecessor 的历史 package ID 可以与显式 current owner 不同。该关系只从已验证的 current Surface closure/composition 与完整 historical scope 的 exact current-membership 子集取得；current Surface context 必须绑定该显式 owner 的 canonical closure，不能按名称、route 或 hash 猜 package。各 predecessor 使用自己的 Snapshot/reopen，A 的 export-only batch 不使不相交 B 的 reopen/export 失效。

export Unit 集必须 exact-match reopen receipt；manifest 保留原 `previous_snapshot_id`，并逐 Unit 固化 `revision_feedback_source=surface_review`、`revision_authorization_id=<reopen-id>`、`previous_rating=A`、原 exact finding 和 immutable Surface evidence。其余 predecessor Units 与 sibling Units 不导出；不会合成 Snapshot/QC、产生新 A 或修改已有 reopen/Surface/closure。已存在的 successor export（即使尚无 processed result）表示该 Unit 的 reopen 已消费或存在冲突，必须继续既有 lifecycle，不能换 batch ID 再次导出。

Surface branch 检查从已经验证的 Finalization immutable evidence 读取语言 lineage 及其封存的 machine baseline lineage。完整复评重置语言 carry 后，旧合法 Snapshot selection 仍可证明历史 branch 已被消费；核对选定 batch 的 immutable manifest，未封存该 manifest reference 的旧 ordinary invocation 则核对原 Snapshot 的 exact candidate/validation/attempt 与 batch record，不使用当前 source adapter。当前 candidate eligibility 由本次 Reopen 的 current authorization 负责，无需重建旧 candidate/representation 的当前资格。历史 QC 旧零输出 branch 若已有合法 exact replacement 被该 lineage 选中，且该后续 batch 的历史选择证明成立，Surface 消费其已通过的机器证据。旧 branch 必须完整包含在后续同一 QC predecessor/finding 的 batch 中，原 manifest/inputs 逐项匹配，合法 editor/bridge binding 有变化且旧 branch 仍为完整 export-only inventory。未完成、未被选中、范围不完整或已有输出的冲突 branch 仍停止。

成功只通过现有 staging + absence guard/rename 发布一个新 batch 的 manifest 与 exact protected inputs，human summary/`--json` 输出沿用原 contract。已有 batch ID 拒绝，不覆盖、不视为 no-op；所有 validation 在 publication 前完成，失败不发布 batch。I/O 或并发导致终态未知时先只读核对，不删除、不重放。此命令不执行 Generation/import/process/QC；历史 A/finalization、reopen 和 Surface receipt 保持 byte-identical。

### Glossary-induced protected-input stale recovery

candidate 已生成后若 glossary 合法变化，修改前先按 [Glossary Compatibility](GLOSSARY_COMPATIBILITY.md) 保存原 glossary bytes，再对完整当前 glossary 重新取得独立 Review CURRENT PASS。旧 Snapshot 不修改；没有逐 Unit compatibility proof 时 glossary mismatch 仍 stale。不得把 glossary 变化伪造成 Quality Check B/C/D、Surface Review finding、retry 或 revalidation。

只对当前 canonical source + 当前 glossary 经正式 protector 重建后，与该 Unit 最新已处理 numeric batch 中保存的 protected input 字节不同的 Unit 使用：

```sh
go run -mod=readonly ./cmd/tour-i18n retranslation export \
  --locale <locale> --generator <chatgpt|codex> \
  --allow-reexport --glossary-stale \
  --id <unit-id> [--id <unit-id> ...]
```

该模式不接受 `--previous-snapshot-id` 或 `--surface-reopen-id`。调用者显式列出本批 Unit；每个请求 Unit 都必须有 current-source、最新已处理且 `passed` 的 result/validation，旧 input 字节与 manifest hash 必须一致，并且当前 protected input 必须真实发生 drift，否则整批在创建前失败。Page / Example 仍不得混合，默认且硬性上限仍为 60。manifest 以 `reexport_reason=glossary_input_stale` 绑定 previous batch/input identity；Generation Bundle 使用独立 `translation-unit-glossary-stale-recovery` task kind，因此 audit 时不会与 initial、QC revision 或 Surface reopen 混淆。

新 batch 后仍走普通 `generation-bundle export → import → retranslation process → automatic validation`。未发生 protected-input drift 的可信 candidate 不重译；处理完成后创建当前 glossary 的 full Candidate Snapshot。verified compatibility + unchanged exact Unit identity 允许旧 A carry-forward；affected、identity changed 或 missing/stale lineage 仍须正式 QC，必要时由真实 finding 进入 revision。新 Generation transport 始终使用完整当前 glossary。

## 8. Machine finalization 与 promotion

只有完整语言满足以下条件，才能 machine finalization：

```text
A = 全部 TranslationUnit
B = 0
C = 0
D = 0
```

使用 `quality-check finalize --locale <locale> --snapshot-id <snapshot-id>`。该命令不再进行第二次语言审核；它 fail-closed 验证 full Snapshot 的 QC A-only lineage、glossary、rubric 与 source/candidate/validation/attempt identity，并写入 `finalization.json`。

以下 `retranslation review` 内容为 **legacy compatibility only**：它保留既有 Final Review evidence 的读取、验证与历史维护；不得用于新 locale、新 revision 或新 promotion：

```bash
go run -mod=readonly ./cmd/tour-i18n retranslation review record-batch \
  --locale <locale> \
  --snapshot-id <snapshot-id> \
  --start-index <Candidate-Snapshot-stable-index> \
  --rating A \
  --decision approved \
  --summary <summary> \
  --reviewer <reviewer> \
  --rubric translation-quality/v1
```

`--start-index N` 始终表示 Candidate Snapshot manifest 中固定的 `index=N`，不是当前 pending/processable 列表中的位置。`--limit M` 表示从 stable index N 开始连续最多 M 个 Snapshot Unit；仅当该固定范围越过 Snapshot 尾部时才截断，绝不会因为 pending gap 自动截断或跳过 Unit。incremental Final Review 的 pending Unit 可以稀疏，例如 index 17、37、94；不得以 `--start-index 17 --limit 30` 跨过其中的 reusable Unit。应将 `review_required` Unit 按 stable index 划分为连续、同一种 Unit kind、且范围内全部可普通 record 的 range，每个 range 最多 30 个；在 reusable、supersede、revision 或 Page/Example 边界前结束。稀疏 pending 可使用多个短 range，必要时使用 `--limit 1`。已有 evidence 不会被静默跳过，范围也不会向后漂移：请求范围内任何 Unit 已有有效 review、需要 supersede/revision，或因其他状态不可由普通 record 写入时，命令都会在写文件前失败，并报告具体 Snapshot index 与 `unit_id`。这是预期的安全行为，不要求程序自动截断或跳过。`--issue` 可以重复。命令按 Candidate Snapshot 自动使用每个 unit 的 `selected_batch_id`，即使一轮跨越多个 retranslation batch，也不要求调用者人工拆分或判断 batch。它对固定范围内的全部 Unit 先完成单 unit review schema、identity、attempt 与 hash preflight，并与 Snapshot evidence 对齐；全部通过后才写 evidence。任一 Unit 失败时本轮不产生部分 evidence，已有 review 不覆盖。相同 rating/decision/summary 等参数必须真实适用于本轮每个 Unit；若审核结论不同，应按适用的 stable index 连续范围分别记录。rubric 仅过期而 identity 未变时，实际复审后必须使用 Quality Review 规范中的显式 `review supersede`；这不重新翻译 candidate，也不新建 batch。

Legacy Review evidence 的 schema/validation 规则见 [Translation Quality Review 规范](TRANSLATION_QUALITY_REVIEW.md)。它们不改变新 promotion gate。

Promotion 默认 dry-run，必须指定已 finalization 的 Snapshot：

```bash
go run -mod=readonly ./cmd/tour-i18n retranslation promote --locale <locale> --snapshot-id <snapshot-id>
```

默认输出简洁的 human summary，包括 locale、dry-run/apply mode、Page/Example 与 review/changed/unchanged/EOF normalization 统计和 `can_apply`；blocked dry-run 只展开非空的 `missing_evidence`、`missing_review`、`rejected_review`、`invalid_review` 集合，不展开正常 Unit。机器调用方必须显式传 `--json` 获取完整且保持既有 schema 的 `RetranslationPromotionPlan` JSON（包括 `units` 数组）。

只有用户明确要求应用时才使用 `--apply`。成功 apply 默认同样输出简洁 human summary 并明确标记已应用；需要完整 JSON 时可同时传 `--json`。Promotion 会验证 finalization、最新 batch 的 manifest/source/input、glossary 重建结果、retry provenance、candidate 与 validation；最新结果失败时不得回退到旧 batch。

## 9. 阶段边界

### Zero-review incremental finalization

新 Snapshot 的 preflight/scope 若为 100% predecessor A carry-forward、0 Reviewer Unit、零 pending，可直接显式绑定 finalized predecessor 完成 finalization，不创建新 QC response：

```sh
go run -mod=readonly ./cmd/tour-i18n quality-check scope --locale zh-CN --snapshot-id qc-008 --previous-snapshot-id qc-007
go run -mod=readonly ./cmd/tour-i18n quality-check finalize --locale zh-CN --snapshot-id qc-008 --previous-snapshot-id qc-007
go run -mod=readonly ./cmd/tour-i18n quality-check authorization --locale zh-CN --snapshot-id qc-007
go run -mod=readonly ./cmd/tour-i18n site-content campaign-plan --locale zh-CN
```

只有 scope 为 complete A-only 且当前完整 Review、source/candidate/validation、逐 TU compatibility 与 predecessor finalization 全部合法时才保存新 finalization。`source_snapshot_id` 继续指向真实历史 Reviewer 来源，optional `previous_snapshot_id` 固定零 response 路径，输入只绑定真实历史 result 文件。已有 current result 与显式 predecessor 不一致必须停止，不能手改 results。历史 promotion/recovery 按原 glossary context 验证；当前语言授权另由 current compatibility + 新 finalized Snapshot 建立。遇到下一真实 derived-consumer stale 时停止，不重跑 promotion/recovery，不生成新的 Reviewer A。

### Native receipt 与缺失历史 receipt 的恢复

未来正式 apply 保存 `go-learning/native-promotion-receipt/v1`：完整 finalized A-only/source/glossary/selected-candidate/validation preflight → exclusive mkdir `.promotion-staging-transaction` → staged candidates/status/完整 receipt → 复核 old inputs/targets/status → 备份并安装 canonical/status → 复核 exact installed outputs、inputs 与 sealed receipt → exclusive link 发布 immutable receipt → 清理本次 staging。receipt 发布是 commit point，staging JSON 不是原始 apply success artifact。安装或发布失败时用 recoverable rename 恢复原 candidates/status；rollback 失败保留所有 backups/staging、报告 `mutation=unknown`，禁止盲目重放。mutation 开始后 panic/进程崩溃也保留 staging；任何 `.promotion-staging-*` 残留都会使 current authorization/campaign-plan/下一写操作 fail closed，必须先检查并恢复该事务。这是现有两处路径的 fail-safe 两阶段流程，不宣称跨路径 crash-atomic 或文件系统断电 durability。

receipt 内 `resulting_status_bytes` 与 SHA 绑定成功安装时的完整 status，exact membership/source/candidate/attempt/promotion note 校验仍保留。后续合法 `status.tsv` 更新不影响 TU successor authority，verifier 不再拿它的当前 SHA 与 receipt 永久比较；current canonical 仍必须 exact 等于 finalized selected candidate 的正式 promotion 输出。status 自身及其他消费者的 currentness 独立验证。

已存在 native receipt 的 Snapshot 不得再次 apply，也不得改用 historical recovery 重造事件。commit 后 staging cleanup 失败会显式报告 `mutation=known; committed=true` 并保留 guard，先检查/收口事务，不盲目重放已完成的 promotion。

旧实现未保存原始 receipt 时不得补造 apply event。`historical-promotion-recovery` 以稳定 reason `missing-original-promotion-receipt`，由 immutable closure-bound old bytes → finalized A-only Snapshot/carry-forward → selected batch/candidate → source/glossary/validation → exact current promotion output 构成历史 successor authority。Page output 沿用正式 EOF normalization，其原始 selected SHA 与输出 SHA 均绑定。完整 membership preflight，只记录 changed transitions，不给 unchanged Unit 编造事件。旧 closure、compatibility、QC/finalization 一律不改写。

```sh
go run -mod=readonly ./cmd/tour-i18n retranslation recover-promotion --locale zh-CN --snapshot-id qc-007
# 只有维护者显式授权并确认上述 preflight 后执行：
go run -mod=readonly ./cmd/tour-i18n retranslation recover-promotion --locale zh-CN --snapshot-id qc-007 --apply
go run -mod=readonly ./cmd/tour-i18n quality-check authorization --locale zh-CN --snapshot-id qc-007
go run -mod=readonly ./cmd/tour-i18n site-content campaign-plan --locale zh-CN
```

Recovery 默认只读，apply 只新增 content-addressed artifact、重复 apply 拒绝覆盖；不是重跑 promotion，也不是重审核。`quality-check authorization` 的历史 A 数量与 current canonical authorization 分开报告。即使 TU current，Course SEO / Surface 等 derived consumer 仍可 stale；下一个真实 blocker 暴露后停止，不用 successor 绕过其独立 gate。

阶段成功、FAILED、stale、额度耗尽或 mutation-unknown 的最终交接必须遵守 [正式阶段交接合同](WORKFLOW_HANDOFF.md)，包含真实数量/evidence、唯一下一步、执行者、停止条件，以及已验证附件或未执行的完整导出命令。

首次 bulk TranslationUnit Generation 仍以 Generation ZIP handoff 为输入阶段边界，不自动越过到语言审核。具备本地访问能力时，initial / revision / retry 结果均默认通过隐藏 staging 目录 import；进入 Generation / Reviewer 闭环后，export、bundle、目录 import（跨环境时 Result ZIP landing/import）、process / validation、Snapshot / scope / reviewer-bundle，以及 Reviewer 结论的 current-check / record / finalize，默认均由维护者 Local terminal 执行；AI 按[Call-Zero-First](WORKFLOW_HANDOFF.md#call-zero-first-交接合同)提供完整可复制命令并消费合法 terminal evidence，不以任务 duration 授权 remote call；正式 Quality Check 仍必须使用独立于本轮生成的 ChatGPT conversation/session，所有 A-only 与 identity gate 保持不变。`promote` 是闭环收口后的维护者 Local terminal 操作，不由 AI 自动执行。UI catalog 翻译是独立流程，不属于本手册。

## 10. QC lineage 与 Surface finding revision

普通 QC B/C/D revision 继续使用 `--previous-snapshot-id`。已 finalization 的 A 若由正式 Surface Review finding 定向纠错，必须使用 [Translation Quality Review](TRANSLATION_QUALITY_REVIEW.md) 定义的 `quality-check surface-reopen` + `retranslation export --surface-reopen-id`，不得伪造 B/C/D、修改旧结果或丢弃其余旧 A。新 QC lineage、第一次 record 和完整重新审核先运行 `quality-check preflight`；完整重审必须显式 `--full-rereview`。

同一个 FAILED Integrated Surface receipt 的多个独立 TU-language exact finding，可通过 repeatable `--finding` 建立一个 aggregate reopen，再用同一 reopen ID 一次导出集中 revision / Generation Bundle。条件为同 finalized predecessor、同 UnitKind、最多60、显式 UnitIDs exact-match 所选 findings 的 artifact union；逐 Unit 保留自己的 exact finding，不继承 initial partition。具体兼容表示与全部 fail-closed 校验见上述质量规范。

### QC B/C/D representation reconciliation → successor exact revision export

旧 protected representation 无法合法表达正式 B/C/D finding 时，先按 [Page replacement 合同](TRANSLATION_UNIT_REPLACEMENT.md#qc-bcd-的-representation-successor-authority)建立 `authority_source=quality-check` 的 immutable successor reopen。receipt 必须绑定原 Snapshot/results、原 candidate/validation/input、原 rating/finding、完整 frozen representations 和必要性 engineering proof。`surface-reopen` 是共享 receipt transport 名称；此分支不需要 Surface finding 或 finalized A，也不新增一次 initial language QC。

receipt 建立后，维护者 Local terminal 使用以下完整 export 模板。六个变量分别替换 locale、package、原 Snapshot、reconciliation/reopen ID、current successor Unit ID 和新 batch ID；generator 沿用该 locale 已选 provider（下例为 `chatgpt`）。不得传旧 Unit ID，不得改写旧 batch。多 Unit scope 必须显式重复 `--id`，exact-match receipt 全集，Page / Example 不混合且最多60。

```sh
(
  REVISION_LOCALE='<locale>'
  REVISION_PACKAGE='<package>'
  REVISION_SNAPSHOT='<predecessor-snapshot>'
  REVISION_REOPEN='<reconciliation-receipt-id>'
  REVISION_UNIT='<current-successor-unit-id>'
  REVISION_BATCH='<new-batch-id>'
  go run -mod=readonly ./cmd/tour-i18n retranslation export \
    --locale "$REVISION_LOCALE" --content-package "$REVISION_PACKAGE" \
    --generator chatgpt --batch-id "$REVISION_BATCH" --unit-kind page \
    --previous-snapshot-id "$REVISION_SNAPSHOT" \
    --surface-reopen-id "$REVISION_REOPEN" --allow-reexport \
    --id "$REVISION_UNIT"
)
```

`--surface-reopen-id`、`--previous-snapshot-id`、`--allow-reexport` 必须同时提供；`--content-package` 显式保留完整 package QC scope，`--id` 只限定此次 revision working set。共享 reader 对未指定 package 的 inventory 也会从已验证 replacement package 恢复完整 historical scope，不修改调用者、不扩大输出集，不覆盖显式 partial/wrong scope。随后仍执行完整初审覆盖检查，包含正确 package namespace 下已有 sealed A carry-forward；缺少初审的 ordinary Unit 仍被 gate 拦截。

export 成功后继续既有 Generation Bundle → exact finding revision → import/process/validation → 新 Snapshot → independent re-QC。successor 不继承旧 B/C/D 或 A 为新语言结论。若 export 失败，先只读检查目标 batch 目录；任何已落盘 artifact 均不得删除、覆盖或重放以掩盖失败。本模板不授权自动执行后续步骤。

qc-014 的 `chatgpt-zh-CN-046` 永久保留 immutable、0 output，不重放。已建立的 `learn-docs-qc014-representation-successor` receipt 消费同一个 qc-014 B finding；当前047已由维护者完成 import、restore PASS、validation PASS，不再执行047 export/Generation。本模板保持通用合同，实际下一步受下节 UNKNOWN 与独立 glossary gate 约束。

### Current-validation machine finding 的 shared reopen

current re-attestation 的 canonical `current_validation_failed` 使用独立 authority source `current-validation`；不是 Surface/Preview、原 QC B/C/D 或 representation change。它复用同一个 `data/quality-check-reopens` receipt 和现有 revision exporter，默认只读：

```sh
go run -mod=readonly ./cmd/tour-i18n quality-check current-validation-reopen \
  --content-package '<package>' --locale '<locale>' \
  --reopen-id '<stable-id>' \
  --previous-snapshot-id '<finalized-predecessor>' \
  --previous-snapshot-sha256 '<exact-manifest-sha256>' \
  --current-reattestation '<complete-assessment.json>' \
  --current-reattestation-sha256 '<exact-evidence-sha256>' \
  --current-reattestation-identity '<identity_sha256>'
```

`--content-package` 必填且只能提供一次：显式 `tour-v1` 选择 canonical Tour-native default complete scope（不是 registered descriptor），其它 package 必须选择完整 registered scope。Tour selector 要求原 Catalog 没有 explicit `TranslationScope`，保留完整 native Page + eligible Example ordered inventory；不得清空已有 partial/different scope 后隐式 widening，也不伪造 Tour registration。registered packages 继续通过 `UseTranslationPackage()` exact 选择，已有 explicit scope 必须一致；未知 package fail closed。完整 selector contract 见 [Current Translation Authorization](CURRENT_TRANSLATION_AUTHORIZATION.md#current-validation-的-affected-only-reopen-authority)。

所选 package 必须与 frozen assessment 的 `package` 及 predecessor Snapshot 的完整 ordered Unit set 一致，partial/wrong package fail closed。输出 `recorded=false / mutation=none`、planned receipt/path/identity 和精确逐 Unit machine finding。完整 assessment 必须由 current source/candidate、原 A、glossary/full Review 和当前 validator/adapter/policy 在同一 package scope 重算匹配；未解决的 stale、unknown、缺失或冲突的后继、wrong predecessor、hash/identity/scope drift 均 fail closed。Unit scope 只取仍选中原候选且能复现的全部机器失败，排除纯语义 affected 和已有合法机器后继的行；可重复的 `--unit-id` 只作 exact-set/order 约束，不提供额外 authority。同 kind、最多60，不复制 initial batching，也不 whole-package invalidation。

`--current-reattestation` 接受 repository-relative 文件（如 `evidence/assessment.json`）或绝对路径普通文件（如 `/tmp/assessment.json`），拒绝符号链接、目录、错误 SHA 或残缺 JSON。SHA 取 stdout 原始文件字节，identity 取该文件的 `identity_sha256`。禁止手传 finding、rating、`--apply` 或混合其他 authority。只读成功停在核对计划，不能把非零 reattest 当作整包授权。

只有 Coordinator 另行明确授权后，维护者才可在同一命令增加 `--record`。成功返回 `authority`、`receipt_path`、`recorded=true`、`mutation=known`，停在核对唯一的 `data/quality-check-reopens/<locale>/<reopen-id>.json`。预检不预留 ID，无覆盖 CAS，record 重读并独占新建。拒绝重复 ID。写入失败或结果不明时保留文件与日志，先只读核实实际状态，禁止删除或盲重放。它冻结原 evidence bytes，不改旧 A、Snapshot、finalization、authorization 或 target。之后仍用上文现有 `retranslation export --content-package <package> --previous-snapshot-id ... --surface-reopen-id ... --allow-reexport --id ... --unit-kind page`，exact-match receipt 全集。此 current-validation export 的正式调用须显式、只提供一次 package：`tour-v1` 保留 canonical Tour-native default complete Catalog，不伪造 registration；registered packages 仍取完整 descriptor，任何已有 partial/different explicit scope 都不可 widening。shared lifecycle dispatcher 消费 `--content-package`，`parseRetranslationExportOptions` 不拥有此 flag；选择后仍由原 current receipt reader 验证 package/predecessor/有序完整机器失败集与当前 authority。后续 Generation Bundle export/current-check 使用同一 complete selector，且是独立 invocation；详见 [Generation Bundle transport](TRANSLATION_TASK_SPEC.md#deterministic-generation-bundle-transport)。

按[确定性阶段命令](DETERMINISTIC_STAGE_COMMANDS.md)也可使用 `stage generation-prepare` 的 export 模式，传同一 package、前驱、reopen ID 与完整有序 ID。已有导出只续接原 batch。Generation Bundle CURRENT 后停在语言交接。获批导入后须核实 restore 和 validation。候选改变可能使原兼容性 inventory 失效，按 [Glossary handoff](GLOSSARY_COMPATIBILITY.md) 使用换版前 SHA 重新检查。若返回 `assess`，在获准后按当前完整 inventory 重新评估并核实 `consume`，保留原证据。不得把其他未改动 Unit 的旧输入证明失效当成语言 finding。核实 progress 全部 passed 后再预检完整复评根。

manifest 的 `revision_feedback_source=current_validation` 保留 machine finding 语义；Generation 只修该 Unit 的 exact affected comment bodies/其他列明失败和局部必要上下文，禁止整页重译。active validation、独立 re-QC、A-only 和 successor gates 保持不变。完整历史/current reader 边界见 [Current Translation Authorization](CURRENT_TRANSLATION_AUTHORIZATION.md#current-validation-的-affected-only-reopen-authority)。

对于 exact teaching-comment carry，Generation Bundle 在核验历史 raw/candidate 后生成 finding-authorized、candidate-specific transport 投影，令授权 body 在 `formal/protected-candidates` 中可编辑；其它区域仍 protected，原 raw 另存 `formal/historical-protected-candidates`，mapping 位于 `formal/comment-revision-transport`。import/process/retry 和后续 candidate evidence reader 共用同一 response decoder，source/input/Unit ID/reopen/batch manifest 不变；active validator 与独立 re-QC 不省略。若旧 ZIP 无法表达 finding 且没有正式 output，保留旧 ZIP、修复 transport contract 后重导同 batch，不重新 reopen/export revision、不新建 batch；见 [Generation Bundle contract](TRANSLATION_TASK_SPEC.md#deterministic-generation-bundle-transport)。

### reviewed A 的 representation-only successor reconciliation

这一路径消费旧正式 QC A，复用同一 replacement resolver、source/input identity、frozen-origin/attempt、current validator、Candidate selector 和 QC lineage。它不是 language revision、retry、Surface reopen 或 glossary-stale recovery。显式 package 必须是完整 registered scope；formal impact 只提供工程 mapping eligibility，不能单独授权 A 或绕过其它 gate。

维护者先执行只读 preflight；下例为 qc-014 的完整参数合同（不同 locale 替换 locale/package/ID/path/SHA，不改变 flags）：

```sh
go run -mod=readonly ./cmd/tour-i18n quality-check representation-reconcile \
  --content-package learn-docs-v1 --locale zh-CN \
  --reconciliation-id learn-docs-qc014-machine-successors \
  --previous-snapshot-id learn-docs-v1-qc-014 \
  --previous-snapshot-sha256 234a37330a348590ab3b46e30d720ad42718dc798cb3002e212b86ce47acb619 \
  --formal-impact docs/PROTECTED_REPRESENTATION_FORMAL_IMPACT.json \
  --formal-impact-sha256 8fb332e4ba2b8be55de91c057a3f174ac4bb922536c90e9d4e927e21e6b74e0e \
  --historical-documents docs/protected-representation-evidence/qc014-historical-representations.json \
  --historical-documents-sha256 e119897a3822d9abc42360c46889ac08c850c870f00ad51f250e3b71e91162e4
```

默认无写入，输出逐 Unit `ready / excluded-current-passed / blocked` 与完整 planned receipt。CLI 在 blocked 非零时退出失败；plan 不是正式 receipt，也不授予新 candidate。命令不接受手选 `--id` 来绕过 package exact-set。已有 current passed successor 自动排除；已有 failed/stale/current export 则拒绝覆盖。非 representation impact 的 Unit 不进入集合；尚未 revision 的 language defect 拒绝。`unknown=true` 只有在 adapter 重算唯一、字节不变的机器 proof 后才可在新证据中标记 resolved，原 impact 文件不被改写。缺失 literal、额外重复 literal、source/provenance/URL/binding drift、glossary affected/unknown 一律拒绝。

仅在全部 pending proof PASS、无 unresolved UNKNOWN、scope 已确认且维护者授权时，同一命令才可启用 `--apply`。apply 原子发布 `data/translation-unit-reconciliations/<locale>/<id>/receipt.json` 及其 bound raw/candidate/machine-validation；不写 `retranslation-runs`，不新增 batch、model provenance 或 translation attempt，不覆盖已有目录。Snapshot 中逐 Unit 增加显式 `representation_reconciliation` path/SHA，并保留真正旧 batch/attempt；selector 不按路径猜 candidate，有任何 current processed result 时优先保留它，包括失败结果，禁止退回机器副本。

current reader 重算 old/current protected input、原 raw restore、原 attempt/provenance、逐字节相同的 target、当前结构/机器 identities 与 glossary validation。QC 使用 receipt 绑定的原 Snapshot、old/current ID mapping 和真实独立 A 来源 carry-forward；不写新语言 A。已有真实 B/C/D revision successor 仍需 independent re-QC。后续 Snapshot 仍走既有 `quality-check snapshot --content-package <package> --locale <locale> --snapshot-id <new-id>`；新的 machine evidence 不能豁免未参与本 scope 的 glossary-stale Unit。

Shell Page 使用同一流程与 receipt schema。`--historical-documents` 也可直接绑定现有 `go-learning/shell-source-successor/v1` foundation 的 path/SHA；reader 必须验证 exact current adoption，并从该 immutable authority 读取完整 old Page，而非手工生成旧表示。`ShellPageAdapter` 保留 frozen slot encoding 与自己的 restore/结构校验，复用当前 source-owned slot/inline binding reader；原 raw 与 current raw 必须还原为逐字节相同的 reviewed candidate，且经过当前 glossary/validator。任何 source、binding、package/adoption 或历史 A/provenance 不匹配仍拒绝。

docs-entry 合并后的 event-time old inventory 可携带 [frozen composition](TRANSLATION_UNIT_REPLACEMENT.md#docs-entry-的-frozen-event-time-composition)。
`--historical-documents` 仍是 existing-format JSON 的 repository-relative path/SHA，
不是 adoption receipt 或 ZIP 本身；optional refs 由 reader 逐次独立验证。当前工程输入
为 `docs/protected-representation-evidence/docs-entry-qc028-historical-representations.json`
和 `docs/protected-representation-evidence/docs-entry-qc028-copypaste-formal-impact.json`。
只能描述 CopyPaste 1+7 aria-label delta；不能把 adoption old ID 当作 qc028 predecessor。

| Formal Command Contract v3 | docs-entry readonly reconciliation |
| --- | --- |
| COMMAND / OPERATION | `quality-check representation-reconcile`，重建 exact affected set 的 representation-only machine proof |
| INPUT_KIND / INPUT_PATH_CONTRACT | finalized Snapshot manifest SHA、formal-impact JSON、complete HistoricalPageRepresentations JSON；所有 authority refs 为 repository-relative path/SHA；`docs/protected-representation-evidence/foo.json` 合法，绝对路径即便位于仓库内也非法 |
| REQUIRED / FORBIDDEN | 原全部 locale/reconciliation/Snapshot/impact/historical path+SHA flags；显式 `--content-package learn-docs-v1`；无手选 `--id`；本阶段禁止 `--apply` |
| STDOUT | `RepresentationReconciliationPlan` JSON，`receipt/rows/ready/excluded/blocked/applied`；blocked row 的 reason 保留 exact failure；非零 blocked 使 CLI 返回 error |
| MUTATION_EXPECTATION | none；`applied=false`，不写任何 receipt、batch、candidate、Snapshot 或语言记录 |
| CURRENTNESS / IDEMPOTENCE | fresh source/package/membership、全部 composition refs、original QC/provenance/glossary、exact input/rebase/byte equality 和 current validation；重复 readonly 重算，不把旧 plan 当 current authority |
| PRIOR / CAS | 无新 CAS；Snapshot SHA、exact old/current mapping 及 immutable refs 为必须绑定；缺失、漂移或 conflicting successor fail closed |
| SUCCESS_STOP | 由 Maintainer Local 核对 exact two rows 和真实 disposition，停止在任何正式 apply/record/Generation 前 |
| FAILURE_STOP / RECOVERY | 保存原 artifacts 与日志；integrity failure 不可借语言 revision 修复；真实 language-revision-required 需后续正式 authority；不覆盖或 replay 旧 evidence |

此次 optional input/currentness 扩展后，真实使用前必须重新按顺序读取本合同、current
implementation（parsing/dispatch/readers）和 direct CLI/contract tests。工程 targeted API
proof 不算 first-real-use CLI gate；不得据此自动 apply、创建语言 finding 或启动 QC。

当前 qc-014 preflight 为44 impact：047排除1、ready41、blocked2；43 pending 中 UNKNOWN 只关闭 `managing-dependencies` 的唯一 `404` literal，json 与 vuln/database 仍 unresolved。**当前不提供 bulk apply 命令，不创建 qc-015，不启动 glossary-stale recovery。** 下一步先取得 json 的正式语言 authority 决定，并关闭 vuln/database 的唯一 binding proof 缺口，再重跑同一只读 preflight。完整 disposition 和 targeted proof 见 [replacement 合同](TRANSLATION_UNIT_REPLACEMENT.md#representation-only-machine-successor-contract)。

### Representation successor fresh Generation 的独立入口

本入口只消费 [exact composition 与封闭 machine failure admission](TRANSLATION_UNIT_REPLACEMENT.md#representation-successor-的-fresh-generation-admission)。
默认只读 inspection；没有 new A、语言 defect judgment、candidate 或 batch。

```sh
go run -mod=readonly ./cmd/tour-i18n quality-check representation-fresh-generation \
  --content-package '<complete-registered-package>' --locale '<locale>' \
  --reconciliation-id '<exact-reconciliation-id>' \
  --previous-snapshot-id '<finalized-predecessor>' \
  --previous-snapshot-sha256 '<exact-manifest-sha256>' \
  --formal-impact '<repository-relative-impact.json>' \
  --formal-impact-sha256 '<exact-impact-sha256>' \
  --historical-documents '<repository-relative-frozen-pages.json>' \
  --historical-documents-sha256 '<exact-frozen-pages-sha256>' \
  --id '<exact-current-successor-unit-id>' --reopen-id '<new-immutable-reopen-id>'
```

| Formal Command Contract v3 | 当前合同 |
| --- | --- |
| COMMAND / OPERATION | `quality-check representation-fresh-generation`；重算一个 exact current Page 的 fresh Generation admission；独立于 duplicate-prose-literal revision |
| INPUT_KIND | complete registered package、finalized Snapshot SHA、exact composition/frozen representations、formal impact、single current Unit/reopen ID |
| INPUT_PATH_CONTRACT | 全部 authority 为 repository-relative regular file + SHA；`docs/evidence.json` 合法，`/home/user/repo/docs/evidence.json` 非法；禁止 symlink/traversal |
| REQUIRED / FORBIDDEN | 上例全部 flags；package 只提供一次；single `--id`；禁止 `--apply`、自填 rating/finding、Surface/Reviewer authority 或 language review override |
| STDOUT | `{authority,receipt_path,recorded,mutation}`；inspection 为 `recorded=false,mutation=none`；authority 不是已经 record 的 receipt |
| MUTATION_EXPECTATION | 默认 none；另行明确授权的 `--record` 仅 write-once 写既有 `data/quality-check-reopens/<locale>/<reopen-id>.json`，不写 Generation/语言结果 |
| CURRENTNESS / IDEMPOTENCE | 重算 mapping/impact/A/integrity/import/actual machine failure；machine-ready 不得 fallback；当前 successor result 禁止新 admission；重复 inspection 重算；重复 record ID 拒绝 |
| PRIOR / CAS | Snapshot path/SHA、exact predecessor/attempt/current mapping、完整 frozen failure refs；复用原 write-new/no-overwrite 合同，无新 CAS/state |
| SUCCESS_STOP | 首次 inspection 后停止在正式 record/Generation 前；只有 Maintainer 另行授权才可 record/export |
| FAILURE_STOP / RECOVERY | preserve evidence；任意 unsupported/unknown/integrity failure 停止，不扩展 historical decoder，不自动修复/replay/覆盖 |

record 后复用现有 successor exact revision export，`--surface-reopen-id` 指向此 receipt、
`--previous-snapshot-id` 相同、仅一个 current `--id`、新 batch，`--allow-reexport` 和完整
package selector 必需。fresh Bundle 明确允许该 Page 从完整 source 生成，不把旧 raw
当可执行 baseline；不得让 install 或49个 carry Page 参与这次 Generation。

当前 architecture 的最小合法次序是：fresh Page validation PASS → readonly reconcile
将其 excluded、install ready 且 blocked=0 → 另行 apply install machine evidence → 完整
successor Snapshot → fresh Page independent re-QC → A-only finalization/closure/Surface。
install 尚无 current candidate 时完整 Snapshot 会拒绝，不能先行 formal QC。当前工程
不执行这些步骤；新 command/authority 和 Bundle semantics 的第一次真实使用必须重新
完成 Formal Command Contract v3，旧 gate 不可 carry。

### representation reconciliation 的 Independent Reviewer semantic transport

仅在确定性 proof 不足且能绑定一个完整旧 prose 区间时使用；不复用普通 QC rating，也不启动 Generation。机器已能唯一证明的 mapping 不送语言审核；重复 target-site 的任意选择仍 fail closed。详细 authority / receipt 边界见 [replacement 合同](TRANSLATION_UNIT_REPLACEMENT.md#unknown确定性机器证据或独立语义-authority)。

以下为真实 json 问题已执行的完整 Bundle export 合同。其它 locale 只替换 identity/path/SHA 值；flags 不变。`--output` 必须是不存在的文件，禁止覆盖旧 transport。**当前该 ZIP 已存在，不重放此 export。**

```sh
go run -mod=readonly ./cmd/tour-i18n quality-check representation-review-bundle \
  --content-package learn-docs-v1 --locale zh-CN \
  --reconciliation-id learn-docs-qc014-machine-successors \
  --previous-snapshot-id learn-docs-v1-qc-014 \
  --previous-snapshot-sha256 234a37330a348590ab3b46e30d720ad42718dc798cb3002e212b86ce47acb619 \
  --formal-impact docs/PROTECTED_REPRESENTATION_FORMAL_IMPACT.json \
  --formal-impact-sha256 8fb332e4ba2b8be55de91c057a3f174ac4bb922536c90e9d4e927e21e6b74e0e \
  --historical-documents docs/protected-representation-evidence/qc014-historical-representations.json \
  --historical-documents-sha256 e119897a3822d9abc42360c46889ac08c850c870f00ad51f250e3b71e91162e4 \
  --id b49d8e873a0f66f6803077eb534583a155d2bd209a032d7c00fba8fea856da5c \
  --review-id 20261016-zh-CN-learn-docs-json-reconciliation-001 \
  --output /tmp/zh-CN-learn-docs-qc014-json-representation-review-v2.zip

go run -mod=readonly ./cmd/tour-i18n quality-check representation-review-current-check \
  --content-package learn-docs-v1 \
  --bundle /tmp/zh-CN-learn-docs-qc014-json-representation-review-v2.zip
```

此示例的 decision template 绑定原 ChatGPT Sol High 身份。新极高任务在入口支持前暂停，见[正式模型身份](DETERMINISTIC_STAGE_COMMANDS.md#正式-generation-模型身份)。对于身份匹配的在途审核，把该 ZIP、命令输出的 identity 与 SHA 交给独立 ChatGPT Reviewer。Reviewer 仅凭 Bundle 的 `REVIEWER.md` / `question.json` / 全部 inventory inputs 判断。json 唯一问题是：旧 reviewed `自定义编组与解组` 能否在当前 source 的 Marshal / Unmarshal 实际上下文中保持可信对应、全部字节不变；不得混同 API identity 与普通概念。输出 `decision-template.json` 对应的严格 JSON：从 manifest 复制 Bundle identity、从 terminal handoff 复制 ZIP SHA，填写真实 session、独立性声明、唯一决定与 exact finding/reason。不得输出译文或 A/B/C/D。

**本次停止在 Reviewer invocation 前。** 以下是获得真实独立决定后、维护者另行执行的记录模板，当前禁止执行：

```sh
go run -mod=readonly ./cmd/tour-i18n quality-check representation-review-record \
  --content-package '<package>' \
  --bundle '<current-checked-reviewer-bundle.zip>' \
  --evidence '<exact-independent-reviewer-response.json>'
```

上述三条 `representation-review-*` 命令的单值参数不得重复。`--bundle` 和 `--evidence` 是本机普通文件，`--output` 是已存在真实目录下尚未占用的新路径。三者均可用绝对路径或相对当前目录的路径，不经过符号链接。导出保留 ZIP 字节和哈希，同目录暂存后独占安装，禁止覆盖。

record 只写独立语义 authority，不做 reconciliation apply；重复 record 拒绝。随后在本节前面的完整 `representation-reconcile` **只读** 命令中增加 `--language-authority-review-id '<review-id>'`，显式消费 exact immutable receipt。批准仅解除 json 的 unknown，不代表其它 blocked Unit 已关闭，更不绕过 glossary compatibility。要求 revision 则继续阻塞 machine apply，保留 exact finding，后续另行走正式 revision authority，不把它改写为 B/C/D。vuln/database 尚无唯一 machine mapping，当前无 bulk apply 命令；module-conclusion 的独立 glossary-stale 仍不属于本 scope。

### representation-unbindable 的 machine-authorized exact revision

前节记录的是 transport 初次交接。当前 json semantic authority 已真实记录，不重放其 review/record，不修改 receipt。最新完整 preflight 为 **42 ready / 1 excluded / 1 blocked**；唯一 blocked vuln/database 的重复 A/B 不符合 semantic Reviewer 例外。其不同 binding 虽然 restore 字节一致，但尚不能证明固定 target sites 的 protection / source-role assignment 与后续 exact revision locality 完全等价；保持 `unknown=true`，不进行任意 canonical selection。

对于这类“旧 A 无语言错误结论、current representation 无法唯一绑定”的情况，以下命令**默认只读**，在同一 replacement/reopen 生命周期重算 exact machine revision authority。所有 locale 替换相同 identity/path/SHA 参数，不新建另一种 batch 或 language rating。

```sh
go run -mod=readonly ./cmd/tour-i18n quality-check representation-revision \
  --content-package learn-docs-v1 --locale zh-CN \
  --reconciliation-id learn-docs-qc014-machine-successors \
  --previous-snapshot-id learn-docs-v1-qc-014 \
  --previous-snapshot-sha256 234a37330a348590ab3b46e30d720ad42718dc798cb3002e212b86ce47acb619 \
  --formal-impact docs/PROTECTED_REPRESENTATION_FORMAL_IMPACT.json \
  --formal-impact-sha256 8fb332e4ba2b8be55de91c057a3f174ac4bb922536c90e9d4e927e21e6b74e0e \
  --historical-documents docs/protected-representation-evidence/qc014-historical-representations.json \
  --historical-documents-sha256 e119897a3822d9abc42360c46889ac08c850c870f00ad51f250e3b71e91162e4 \
  --id a69694fb9c89d47440249dfd760d315586297f634d199b13532ac95cbced201f \
  --reopen-id learn-docs-qc014-vuln-database-representation-revision
```

输出 `recorded=false / mutation=none`，含 exact old/current replacement、Snapshot/A lineage、raw/validation/provenance/hash、machine finding、scope 与 source-only scaffold SHA；没有 candidate/model output 或新语言判断。该命令不消费 json 的 semantic receipt 来授权 vuln/database，也不接受 `--apply`、Surface/Preview/semantic finding 或自填 rating。

**当前停止在 formal revision 前。** 未来只有维护者确认这份 inspection 并明确授权时，才在同一命令末尾增加 `--record`。它仅写 `data/quality-check-reopens/<locale>/<reopen-id>.json`，`authority_source=representation-machine`；重复记录、缺 proof/hash drift、wrong Unit/source/Snapshot/A 或已有 successor result 均拒绝。随后使用上文同一个 successor exact revision export 模板：`--previous-snapshot-id`、`--surface-reopen-id`、`--allow-reexport`、exact current `--id`、`--unit-kind page` 和新的未使用 batch ID。不得编造 QC B/C/D，不插入 initial language QC；原 A 是 predecessor lineage，不是新语言结论。

新的 Generation Bundle 明确把 `formal/protected-candidates` 标记为 **INCOMPLETE revision scaffold**：只有 exact ambiguity interval 使用 verbatim source，区间外保留旧译文。真实旧 reviewed candidate / raw 独立冻结供对照；Generation 必须在 finding locality 内保留完整原意并消除绑定歧义，使用 normal current tokens 输出。scaffold 没有 Generation provenance 或 accepted candidate 资格，不能用机械复制冒充完成结果，也不得由工程端补中文。之后仍需真实 Generation provenance、restore、current validation、independent re-QC；新增候选不继承旧 A。细节与 fixture 见 [replacement 合同](TRANSLATION_UNIT_REPLACEMENT.md#representation-unbindable-的机器-finding-与-exact-revision)。

vuln/database 完成该正式 revision 后，bulk machine reconciliation 将因其已有 current passed candidate 自动排除它；其它42 ready Unit仍未 apply，json authority继续保留，module-conclusion glossary-stale依然走独立流程。当前不创建 qc-015、不执行以上 record/export/Generation 或 bulk apply。

本轮已测试的只读命令也保存为 `bash docs/protected-representation-evidence/vuln-database-next-canonical-command.sh`。真实 inspection、exact authority 与冻结历史 observation 的关联见 [engineering report](protected-representation-evidence/vuln-database-revision-closure.json)；该报告及 planned receipt 不能作为已 record 的 authority。

## Same-unit restricted transport → ordinary QC bridge

支持既有 restricted current-validation comment response、合法 imported/passed Surface-bounded response，以及被 Snapshot 精确选择的 passed WS1 retry。后两者只借用 immutable representation mapping，新的普通 QC B/C/D 与独立 Reviewer evidence 才授权 revision；不扩大旧 Surface regions 或 WS1 repair scope。机器构造独立 ordinary template 并证明 exact reviewed candidate restore，完整合同见 [Surface→QC bridge](TRANSLATION_UNIT_REPLACEMENT.md#surface-bounded-predecessor--independent-ordinary-qc-bridge) 与 [WS1→QC bridge](TRANSLATION_UNIT_REPLACEMENT.md#passed-ws1-retry--independent-ordinary-qc-bridge)。WS1 自身仍 deletion-only；必须分别证明 exact retry raw 经原 decoder、新 template 经 private ordinary decoder 均逐字节得到同一 passed candidate。exact attempt import/archive/input identity/output SHA、codec/response、source-owned deletion coordinates 和全部依赖不符即停止，不从 candidate 猜 mapping。缺 capability 的既有零输出 batch 不变；bridge record 后使用新 batch，不能 retrofit/replay。此次 currentness/construction semantics 扩展使旧 first-real-use verification 失效；下一次真实 preflight 前须核对 current docs、implementation、direct CLI/contract tests，preflight PASS 不自动授权 record。

formal Unit/source/input 均未变化时，不使用 replacement reconciliation。先由 Maintainer Local terminal 执行默认 readonly preflight，explicit package 必须与 predecessor 完整 registered scope 一致；`--unit-id` 列出同 kind、最多60的 exact B/C/D affected scope，不按 route 选择，不合并逐 Unit finding：

```sh
go run -mod=readonly ./cmd/tour-i18n quality-check representation-bridge \
  --content-package <registered-package> --locale <locale> \
  --bridge-id <immutable-bridge-id> \
  --previous-snapshot-id <reviewed-snapshot> \
  --previous-snapshot-sha256 <exact-manifest-sha256> \
  --reviewer-evidence <repository-review-evidence-path> \
  --reviewer-evidence-sha256 <exact-evidence-sha256> \
  --unit-id <same-formal-unit-id> [--unit-id <another-id> ...]
```

输出 `recorded=false, mutation=none`，包含 planned receipt path/SHA、完整 source scope、逐 Unit old/new representation identity、同一 candidate/validation/attempt 和 exact rating/finding。preflight 不创建 receipt/batch/candidate，不授权自动 record 或继续 Generation。preflight PASS 后，只有单独明确授权才使用**同一组参数追加 `--record`**；实现重新证明全部 authority，write-once 保存到既有 quality-check-reopens，重复 ID 拒绝，无 `--apply` 或隐式覆盖。

对于经 source-owned 有界机器 proof 确认的教学名词表示阻断，在同一 readonly preflight 参数中增加可重复的 `--qc-teaching-region <UnitID>:<regionSHA256>`；仅使用已证明的精确 body/noun region IDs，不根据 candidate 拼造坐标。未选教学区域与其它 Unit 保持原保护；bounded decoder 不属于 unrestricted。具体 immutable receipt、current/frozen reader 及后继 QC 合同见 [QC teaching projection v1](TRANSLATION_UNIT_REPLACEMENT.md#source-owned-qc-teaching-projection-v1)。旧零输出 batch 不刷新或 replay。

record 以后新 ordinary revision 的原 export 模板额外增加 `--representation-bridge-id <bridge-id>`；仍须 `--allow-reexport --previous-snapshot-id <same-snapshot>`、完整 package 和 receipt 全集的显式 `--id`。仅当完整接续既有 export-only QC branch 时，可同时列出该旧 branch 内仍用普通 decoder 的其余 Unit；所有旧行必须与新授权的 exact QC/input 一致，每个旧 batch 至少一个新 bridge 行，部分 scope、额外普通行及任何已落地 response/import/result/未知状态均拒绝。receipt 仍只绑定自己的 exact Unit，全新无冲突的 bridge export 仍要求 receipt 全集与 batch 集合一致。不能混用 `--surface-reopen-id` 或 `--glossary-stale`。batch ID 由届时正式 authority 确定；不改写失败的旧零输出 batch。feedback source 仍为 `quality_check`。后续普通 Bundle/current-check → Generation → import/process → 新 Snapshot/独立 re-QC 不变；retry 继续冻结相同 bridge authority/template/history。完整 invariant 与不支持场景见[bridge contract](TRANSLATION_UNIT_REPLACEMENT.md#同一-formal-unit-的受限-transport-bridge)。

### Current-validation predecessor representation readiness

`quality-check current-validation-reopen` 只接受今天 canonical validator 能重新复现的
真实 `current_validation_failed`。shared authorization 分开验证 historical A/provenance
integrity 与 active validation：已合法冻结的旧 response 不因今天 protector/decoder drift
被标成 machine failure；missing/tampered immutable evidence 则直接 fail closed，不能用
reopen/语言 replacement 修复。此 currentness 行为修改后，真实 authorization/reopen/
package closure 前必须由 Maintainer Local 重新完成 first-real-use contract gate。

独立 [`generation-bundle legacy-provenance` authority](LEGACY_GENERATION_PROVENANCE_AUTHORITY_DESIGN.md#正式-implementation-command-contract) 已实现；维护者已完成 json exact authority 的 first-real-use、inspection 和 write-once record，正式 path/SHA/identity 见 [approved-interval contract v2](CURRENT_VALIDATION_APPROVED_INTERVAL_MIGRATION_DESIGN.md#已记录-authority-与当前-case)。直接消费该交接，不重复 record，也不把下一阶段退回 legacy first-real-use。正常 lifecycle 执行者仍为 Maintainer Local terminal；`.pending` 或 `mutation=unknown` 继续 preserve/diagnose，禁止盲重放。

approved-interval representation transport 的 [contract v2 已实现](CURRENT_VALIDATION_APPROVED_INTERVAL_MIGRATION_DESIGN.md#derived-transport-command-contract-v2已实现真实使用待-gate)，真实使用仍待独立 gate：historical provenance 按 `NORMAL_ARCHIVE > EXPLICIT_RECORDED_LEGACY_PROVENANCE`；缺 archive 才可显式提供 exact recorded path/SHA、调用正式 verifier 并传 exact requested options，不扫描 latest 或按 Unit 自动发现。只消费 `historical-response/v1` allowlist；需要 explicit unknown facts 时停止。archive 后来出现必须 fresh compare covered facts，冲突 fail closed、匹配优先 normal，不删除 legacy receipt。legacy PASS 不授权 opaque parent、editable regions 或 response codec。

shared current authorization 的 historical integrity 同样消费已冻结在 bridge ancestry 中的
exact legacy request；不把全部 ancestor 的 original archive 设为无条件依赖，也不要求
普通 QC successor manifest 新增 selector。fresh verifier、normal archive 优先、covered-facts
冲突与 missing/tamper 停止线保持不变；无 explicit bound authority 不得自动 fallback。
ordinary same-unit attempt 1 的唯一补充是从 verified finalization Unit 的
`source_snapshot_id` 推导 exact historical A/options 与唯一 expected legacy receipt path。
缺 receipt 只报告 identity/path/options，不自动记录；source 自环、非 A、证据不一致或
zero-review source 无真实 A 时停止。详见 [same-unit contract](LEGACY_GENERATION_PROVENANCE_AUTHORITY_DESIGN.md#ordinary-same-unit-historical-a当前扩展合同)。

显式 selection、legacy refs 与 approved-interval proof 全部冻结在 derived Bundle graph，不修改064 manifest；`SAME_BATCH_064_REFRESH_POSSIBLE=yes` 是安装前的架构可能性，仍不代表 lifecycle authorization。whole parent 不可编辑、不拆 target atoms，typed finding nonoverlap、active validation/current glossary、独立 re-QC/A-only 均保留。原 migration 在 `current-validation-approved-interval-first-real-use-gate` 前不授权真实 selection、064 export/current-check 或 Generation；不因此重做后来已经完成的 invocation。current-check 不依赖 external selection 文件继续存在；后续 process/retry/Snapshot 沿真实 initial import archive 的 frozen request 重构 proof。retry 必须继承同一 request，不允许换 authority 或省略 opaque protection。

上述same-batch可能性只覆盖尚未installed的transport刷新。installed approved proof出现
implementation/dependency drift时，Snapshot 可仅按第6节的完整 historical-PASS admission
重新证明 eligibility；旧 proof 不因此变成 CURRENT。现有re-export、retry、revalidate和换
reopen ID的拒绝边界不变。确需新的 invocation 时，后续工程遵循
[Installed derived-transport stale recovery设计v1](INSTALLED_DERIVED_TRANSPORT_STALE_RECOVERY_DESIGN.md)：
恢复整个原batch decoder context，重新进行该完整scope的Generation，不carry其中未直接
drift的candidate；batch外仍走普通currentness/A-carry。实现的synthetic verification不能据此授权
真实record/export、创建successor或重放import；必须先独立first-real-use gate。

找到 exact historical implementation 副本不等于恢复资格已成立。外部 bytes 的未来正式采用
以 [Historical construction bytes formalization](HISTORICAL_CONSTRUCTION_BYTES_FORMALIZATION_DESIGN.md)
为独立合同：先 implementation/first-real-use，再 preflight/record/check supplemental evidence；
当前不得直接从 `/tmp` fallback。采用只解决 byte availability，后续 transport recovery 仍须
独立 fresh preflight；不得改旧 archive/receipt/proof 或据此创建 Snapshot。

已 record 的 current-validation revision batch 遇到 predecessor raw restore failure 时，先按完整 batch stable order 做只读 representation readiness diagnosis；impact report 的 labels 只是工程 evidence，不是 recovery authority。普通 restore PASS 不需新 authority；sealed Surface/inherited bridge 可按 [predecessor transport](TRANSLATION_UNIT_REPLACEMENT.md#current-validation-predecessor-representation-transport) 派生 Bundle-only representation capability，保留原 reopen/A/finding 与 batch bytes，不建立 QC bridge 或另一 lifecycle。exact raw/attempt/import/codec、current formal input/source/Unit 或 candidate 无法证明时停止；不得从 target prose 猜新增 token。新 transport acceptance/currentness semantics 的第一次真实使用必须重新经过 docs → implementation → direct contract tests；本工程阶段不授权真实 export/current-check/Generation，也不自动 record recovery。
