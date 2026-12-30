# 课程页正式 SEO Metadata 规范

本文定义课程页 SEO description 的两阶段正式架构、identity、人工审核 authority、stale 传播和发布边界。相关资产不属于 TranslationUnit candidate、status、Quality Check、machine finalization 或 promotion evidence。

## 两阶段架构

正式数据流为：

```text
完整 English Page source
→ 每页一次 canonical English semantic extraction
→ ChatGPT 对全部 Page 做 source ↔ canonical description 人工审核
→ canonical source-description review gate
→ canonical English description 固定 semantic scope
→ 结合当前 Page 完整 source/ready target + 完整 locale glossary 忠实本地化
→ schema v2 localized description
→ metadata validation / build
→ 完整 source + canonical description + target + glossary + localized description 的 Locale Surface Review
→ preview / publish / production
```

第一阶段为所有 locale 共享。首次完整生成，后续按源码变化或独立审核 finding 精确维护，每版均须独立全量英文审核通过。第二阶段忠实本地化同一语义范围，不重新摘要或选择重点。生成优化不减少最终 Locale Surface Review 的完整上下文。

AI 只能作为离线维护步骤产生 `page_id → description` 文本。浏览器 runtime、HTTP 请求、服务启动、projection、build、preview、publish、prerender 和 production 均不得调用模型，也不得自动生成、补齐或刷新 description。禁止 `plainText`、正文截取、标题、其他 locale 或旧 description fallback。

## Stage 1：canonical English source descriptions

按[上游原文与本地质量责任](WORKFLOW_HANDOFF.md#上游原文与本地质量责任)，项目生成的英文描述由共享 Generation 与独立英文 Reviewer 对技术准确性和表达质量负责。官方正文疑点单列反馈，不能用摘要擅改教学结论。描述自身有误走共享英文审核与修订，禁止留给各 locale 自行改写。

正式 Git 资产固定为：

```text
data/course-seo/source-descriptions.json
```

schema 与 prompt contract 均为 `course-seo-source-description-v1`。顶层为：

```json
{
  "schema_version": 1,
  "generator_contract": "course-seo-source-description-v1",
  "pages": []
}
```

每个 Page 按正式 Catalog 顺序记录：

```json
{
  "page_id": "welcome/4",
  "route": "/welcome/3",
  "description": "Canonical English description.",
  "source_sha256": "<完整 English Page source SHA-256>",
  "generation": {
    "provider": "<provider>",
    "model": "<model>",
    "prompt_version": "course-seo-source-description-v1",
    "generated_at": "<RFC3339 UTC>"
  }
}
```

模型必须逐 Page 读取完整 English Page TranslationUnit source，只输出该页的 `page_id → description`。不得读取其他 Page 后跨页补充，也不得加入 source 不支持的信息。首次完整组装使用全量真实生成结果。命令不调用模型，语言结果不能携带 route、hash、schema 或 provenance。

```sh
go run -mod=readonly ./cmd/tour-i18n course-metadata source assemble \
  --descriptions <canonical-english-descriptions.json> \
  --provider <provider> \
  --model <model> \
  --generated-at <RFC3339-UTC> \
  --output data/course-seo/source-descriptions.json

go run -mod=readonly ./cmd/tour-i18n course-metadata source check
```

`assemble` 从当前 Catalog 自动派生顺序、route、source SHA 与 generation contract，在内存中通过正式 validator 后原子写入。无两个增量参数时仍要求全量，禁止把历史描述拼进一次新 invocation。首次建库或明确批准的真实全量重做才用完整组装。已登记资产先按下节选择入口。

### 共享英文维护入口选择

在各 locale 工作前先确定当前对象及责任。官方原文疑点、项目自有英文摘要缺陷与 locale 翻译缺陷分开处理。核对登记提交、实际文件、Catalog、完整英文审核和 corpus，不从下游报告推断登记状态。

| 状态 | 维护入口 | 依据 |
| --- | --- | --- |
| 已登记前驱，采用的 Page source 有变化 | 无参数 `source inputs` → 增量 `source assemble` | 只取源码变化页。先处理该变化，禁止混用质量选页。 |
| 候选未登记，当前全量英文独立审核明确失败 | [失败候选修订](#共享英文独立审核失败后的精确修订) | 原登记前驱、失败候选、独立英文 failed 原件与另行授权的 Page 集合。 |
| 当前已登记、已审核通过、Page source 全部未变，后续发现项目质量缺陷 | [已登记质量修订](#已登记英文描述的精确质量修订) | 最新登记前驱与对应 PASS、发现证据、Coordinator 重新授权的精确 Page 集合。 |

已安装候选尚未全量审核时先审核。已通过但尚未登记时先处理登记，不以另一分支绕过。基线、范围或归属不明即停。独立语言角色和维护者 Local terminal 分工不变。

### 已登记英文描述的增量维护

共享英文由独立于 locale 的 Generation 和英文 Reviewer 承担。维护者在已采用 upstream 和项目英文来源后、各 locale 的 glossary 工作前处理一次。先执行 `course-metadata source check` 和 `course-metadata source review-check`。两者均 current、登记一致且没有待处理质量问题时直接复用。Page 源码发生变化时，普通 loader 继续拒绝旧资产，使用 `course-metadata source inputs` 核定范围。缺少审核、归档损坏、现行文件与登记不符、改路由或改集合要停下查明原因，不能当成普通增量。

| Formal Command Contract v3 | 原生 Tour 英文增量 |
| --- | --- |
| COMMAND / OPERATION | `course-metadata source inputs` 只读选页。既有 `course-metadata source assemble` 同时指定两个 SHA 才切换为增量组装。Learn/Docs 的 `page-seo source` 有自己的 inputs 和全量组装合同。 |
| INPUT_KIND / INPUT_PATH_CONTRACT | inputs 只用仓库内现行文件与历史 authority，无参数。assemble 使用独立、绝对路径、无 symlink 的普通 JSON 文件，如 `/tmp/work/descriptions.json`，拒绝相对输入。输出必须逐字为仓库相对 `data/course-seo/source-descriptions.json`，拒绝绝对输出、别名、其它资产及 staging。 |
| REQUIRED_FLAGS / FORBIDDEN_FLAGS | 增量 assemble 需要 `--descriptions`、`--provider`、`--model`、`--generated-at`、`--output`、`--prior-sha256` 和 `--catalog-source-sha256` 各一次。后两者原样来自同一份 inputs。拒绝空值、缺一、重复、位置参数、手选 Page、locale、package 和 apply。 |
| STDOUT_KIND / SUCCESS_STOP | inputs 返回 JSON，`prior_sha256` 是整个旧文件 SHA，`prior_review_sha256` 是旧审核 authority，`catalog_source_sha256` 是当前完整 Catalog 身份，`page_count` 为完整数量，`pages` 按 Catalog 顺序仅含变更页的 `page_id`、`route`、`source_sha256` 和完整 `english_source`。空数组不写。assemble 退出 0 打印 `assembled canonical English course source descriptions: <output> (pages=<完整数量>)`，停在完整机器核对和新独立审核之前。 |
| CURRENTNESS_CHECK / PRIOR_OR_CAS | 校验 adopted scope、registry、实际 Catalog、corpus 物理引用和原 seo: 投影。由稳定 ID、顺序、route 和每个原始 SHA 还原旧 Catalog，变化的完整 section 取自 source history。用旧 Catalog 严格验证旧文件和对应 passed gate、Markdown 与 page_count。重新计算增量，不信任传回的清单。写前重读输入、基线和审核，目标已存在且匹配 prior 才经原 CAS 原子替换。单人串行冻结源、语料、输入与审核写入。 |
| MUTATION_EXPECTATION / IDEMPOTENCE | inputs 为 none，可重复。增量 assemble 为 known，只替换原生英文完整文件，不写 Review、历史、corpus 或 locale。前驱已变化、没有变化页或重复安装均拒绝。 |
| FAILURE_STOP / RECOVERY | 非零或结果不明立即停止。保留旧提交、输入、实存候选及失败证据，先只读比对文件和摘要。已证实未写才可修复后重试。已写待审时禁止重放、覆盖历史或跳过登记。审核有 finding 时由 Generation 修订，不得将未过审文件提升为可信基线。 |

Generation 逐页读取所选的完整 source，只交付 `{"pages":[{"page_id":"…","description":"…"}]}`，集合精确相等。由维护者传入真实的正式 Generation provider、model 与 RFC3339 UTC 时间，必须晚于该页前驱。新调用可以独立得到相同文本，仍须有真实 invocation 和新审核。禁止只换 SHA、复用旧时间、重标旧身份或用 locale refresh 替代。机器不能证明模型实际读过或生成过内容。未选中条目逐字段保留，最终一律按完整 Catalog 重新验证，包括跨新旧条目的重复检查。此前全部英文 Review 和已提交前驱原样保留。

新候选须通过 `source check`，按下节对**全部 Page**独立审核，使用新的 review ID，记录并复核后按项目模式登记。旧审核只证明前驱。若输入未变且仅缺当前审核，先核实真实生成与资产 provenance 后补足独立审核，不运行空增量。登记期间暂停依赖此 corpus 的语言工作。

### Strict validation

source-description validator 拒绝非法 UTF-8、重名成员、字段名大小写变体、未知字段与额外 JSON value，并要求：

- Page set、顺序、`page_id`、route 与当前 Catalog 精确一致；
- `source_sha256` 与完整当前 English Page source 精确一致；
- schema、generator contract、prompt version 精确受支持；
- provider/model 非空，`generated_at` 为 RFC 3339 UTC；
- description trim 后不变、单行、plain text、无 control character、HTML、Markdown fence 或 URL；
- Unicode code point 长度为 30–200；
- exact duplicate 和移除 Unicode whitespace/punctuation/symbol、统一大小写后的 normalized duplicate 均为 0。

完整性不硬编码页数，而是与当前 Catalog exact-set 比较；当前正式 Catalog 因此必须得到 `103/103`。English Page source、route、Page set/order 或 contract 改变都会使旧 asset stale 并 fail closed。

## Canonical source-description 人工审核 authority

canonical English descriptions 是全部 schema v2 locale 的共同语义来源，machine validation 不能替代语言与语义审核。ChatGPT 必须对 Catalog 全部 Page 逐页读取完整 English source 与 canonical description，检查忠实度、完整性、技术准确性、unsupported expansion、generic/duplicate 表达和 route identity；不允许 sampling。

该审核不属于 TranslationUnit Quality Check，不使用 A/B/C/D，不生成 TranslationUnit QC/finalization evidence。人工 evidence 固定为：

```text
data/course-seo/source-description-reviews/<review-id>.md
```

Markdown prose 可自由记录逐页全量审核范围、日期与 issues，但必须且只能包含一个下列 machine-readable identity block；block 使用 strict JSON，未知字段、任意层级重复的 JSON object member name、额外 JSON value、缺字段、重复/缺失 marker 或 malformed JSON 均 fail closed：

```markdown
<!-- course-source-description-review:start -->
{
  "review_id": "<review-id>",
  "artifact_sha256": "<source-descriptions.json 原始字节 SHA-256>",
  "catalog_source_sha256": "<当前完整 English Page Catalog/source identity>",
  "source_description_schema_version": 1,
  "generator_contract": "course-seo-source-description-v1",
  "prompt_version": "course-seo-source-description-v1",
  "page_count": 103,
  "reviewer": "<reviewer>",
  "decision": "passed"
}
<!-- course-source-description-review:end -->
```

`review_id`、`reviewer` 必须分别与 `review-record --review-id`、`--reviewer` 精确一致；artifact、Catalog/source、schema、contract、prompt 和 Page count 必须与命令读取的当前正式输入精确一致。`decision` 只有精确为 `passed` 才能生成 passed gate；任一 Page 未通过时 evidence 必须记录 `failed`，且 `review-record` 必须拒绝生成 gate。

完成全量审核并明确通过后，才由维护者记录 machine-readable receipt：

```sh
go run -mod=readonly ./cmd/tour-i18n course-metadata source review-record \
  --review-id <review-id> \
  --reviewer <reviewer>

go run -mod=readonly ./cmd/tour-i18n course-metadata source review-check
```

receipt 写入同目录的 `<review-id>.gate.json`。`review-record` 严格解析并核对上述 block 后，固定记录 `decision = passed`、reviewer、stage、程序计算的完整 source-description artifact SHA、English Page Catalog/source identity、schema、generator contract、prompt version，以及 Markdown evidence 原始字节的 `evidence_sha256`。Gate JSON 顶层及嵌套 `inputs` 同样拒绝重复的 object member name。不得仅凭 Markdown 非空生成 passed receipt。

`review-check` 对候选 current gate 重新读取 `<review-id>.md`，核对 `evidence_sha256`，再次严格解析 block，并验证 block、gate 与当前正式输入三者一致。当前 evidence 缺失、被修改、malformed、non-passed 或 stale 时均 fail closed；任何绑定输入改变后旧 gate stale，missing、unknown、malformed、non-passed 或没有 current gate 也均 fail closed。命令不会自行进行审核，也不会自动声称审核通过。本架构任务不生成实际 asset、人工 evidence 或 passed receipt。

### 共享英文独立审核失败后的精确修订

适用于已有可信登记、增量组装或质量修订候选尚未登记且当前全量英文审核明确失败的原生 Tour。源码未变的历史描述也可能被选中。正常源码换版继续使用 `source inputs` 和增量 `source assemble`。本节不用于 locale SEO、Learn/Docs Page SEO 或缺少独立审核的任意改写。

1. 保留原登记提交、历史审核和失败原件。维护者在覆盖前另存失败资产原始字节，按失败审核的 artifact SHA 核对，留作本轮查证。工作树保留该候选，项目 HEAD 仍含已登记英文和 corpus。此时 `source check` 应通过，失败审核不得执行 `review-record`，暂停登记和依赖此 corpus 的语言工作。
2. Coordinator 核对独立 Reviewer 的完整 Markdown、原始文件 SHA 与全部 finding，逐项确定并授权非空 Page ID 集合。机器只核验上节唯一严格 JSON 块的身份、整份文件摘要和 `decision=failed`。块中没有 finding 集合。不得解析自然语言正文来决定授权，不能仅从生成结果倒推范围。有歧义先停止并交回 Coordinator。
3. 原共享 Generation 读取每个授权页的完整当前英文源码、失败描述与 finding，仅返回精确集合的 `{"pages":[{"page_id":"…","description":"…"}]}`。记录真实调用身份、时间与原始 JSON 的 SHA。独立 Reviewer 不产生 replacement。维护者在仓库根按下表安装，逐项核对输入与已获授权的交接值。

| Formal Command Contract v3 | 原生英文失败修订 |
| --- | --- |
| COMMAND / OPERATION | `go run -mod=readonly ./cmd/tour-i18n course-metadata source revise` 直接替换待修订的完整英文文件。 |
| INPUT_KIND / INPUT_PATH_CONTRACT | `--descriptions` 为仓库外、已规范化的绝对普通文件路径，例 `/tmp/review/replacements.json`。拒绝相对路径、仓库内文件、含 `..` 的路径及符号链接。审核固定读 `data/course-seo/source-description-reviews/<review-id>.md`。 |
| REQUIRED_FLAGS | `--registered-sha256` 为 HEAD 已登记英文文件 SHA，`--prior-sha256` 为工作树失败资产 SHA，`--catalog-source-sha256` 为当前完整 Catalog 身份。`--review-id`、`--reviewer`、`--review-sha256` 绑定失败审核 ID、Reviewer 身份和完整 Markdown。`--descriptions`、`--descriptions-sha256`、`--provider`、`--model`、`--generated-at` 绑定本次生成。每个授权页独立一个 `--page-id`，顺序不限。五个 SHA 均为 64 位小写十六进制。 |
| FORBIDDEN_FLAGS | 不得携带已登记质量修订分支的 `--registered-review-sha256`、`--corpus-sha256`、`--finding` 或 `--finding-sha256`。除 `--page-id` 外每项恰好一次。拒绝重复页、空集合、漏页、多页、未知页、位置参数、`--output`、`--apply`、locale 和 package。 |
| CURRENTNESS_CHECK | 从 HEAD 取得已登记英文与 corpus，复核实际 corpus 和其余来源、adopted scope、registry、源码锁、旧 section、完整前驱审核与原投影。独立验证当前失败文件及失败审核，要求该 ID 无 gate，当前资产也无有效 passed gate。不得将失败候选用作已审核前驱。 |
| PRIOR_OR_CAS | 维护者单机串行，冻结 Git、源、审核与生成输入。写前重新读取并重算，比较前驱审核身份与完整结果，原子安装前复核已存在的目标与 prior SHA。缺失或漂移即停。 |
| MUTATION_EXPECTATION / IDEMPOTENCE | known。只替换 `data/course-seo/source-descriptions.json`，只改授权页 description 与 generation，拒绝原文不变的重标及旧 prior 重放。使用正式生成身份，RFC3339 UTC 时间须晚于失败资产中全部既有调用。原样保留其他条目、顺序、route、source SHA 和合同，重新验证完整文件。 |
| STDOUT_KIND / SUCCESS_STOP | 退出 0 且输出 `revised canonical English course source descriptions: review_id=<失败 ID> revised=<修订数> sha256=<新文件 SHA>`。核对实际文件和数量，下一步仅执行完整 `course-metadata source check`。 |
| FAILURE_STOP / RECOVERY | 非零、结果不明或任何核对不符立即停止。保留失败审核、原件、输入、实际文件与输出。先按 SHA 判断写入状态，已证实未写才可纠正后重试。已写或状态不明时禁止重放和自动回退。 |

4. 机器校验通过后，以**新 review ID** 独立重审全部 Page。再次失败则以新失败文件、对应审核和新授权重走本节，已登记前驱保持不变，无须逐版重放。完整通过后才由维护者对新 ID 执行 `source review-record` 和 `source review-check`，随后按[统一语料登记](#共享英文来源与统一术语语料)执行。只有完成登记的版本可作为下一次正常增量前驱。历史证据保持不可变。

### 已登记英文描述的精确质量修订

下游 Surface、后续独立质量检查等发现的是问题线索。保留对应原件、原始输入身份与 SHA。Coordinator 对照实际来源、当前英文和完整上下文，逐项确认仍然成立的项目责任，单独授权非空 Page ID 集合。待裁决项不进入授权。禁止把下游结论写为共享英文 failed，禁止删除历史 gate。原审核只证明登记前驱。此入口限原生 Tour，不接受 locale 或 Learn/Docs SEO。

维护者在仓库根执行。HEAD 仍须含最新已登记英文和已登记 corpus，实际文件与 HEAD 一致。先核对 `source check`、`source review-check`、`site-content corpus-check`，如有共同维护的英文 UI，保持其登记原件直到英文 SEO 审核闭环。下列变量均须取自本轮真实交接。选页和安装都使用原生 Course Page Catalog 身份，禁止替换成 Surface 包中的同名摘要。`page_args` 是 Bash 数组，每页独立一对 `--page-id` 和 ID，两步使用相同集合。

```bash
(( ${#page_args[@]} > 0 )) && go run -mod=readonly ./cmd/tour-i18n course-metadata source inputs "${page_args[@]}"
```

共享英文 Generation 读取完整授权页的 `english_source`、`current_description`、route、对应原始 finding 和本规范。只交付已授权页的 `{"pages":[{"page_id":"…","description":"…"}]}`。维护者核对调用身份、真实 UTC 时间、原始 JSON 和报告摘要，不从输出反推 scope。机器验证字节、身份合同和集合，无法代替 Coordinator 的归属与授权、真实 invocation 或语言判断。

```sh
go run -mod=readonly ./cmd/tour-i18n course-metadata source revise \
  --registered-sha256 "$prior_sha256" --catalog-source-sha256 "$catalog_source_sha256" \
  --registered-review-sha256 "$prior_review_sha256" --corpus-sha256 "$prior_corpus_sha256" \
  --finding "$finding" --finding-sha256 "$finding_sha256" "${page_args[@]}" \
  --descriptions "$descriptions" --descriptions-sha256 "$descriptions_sha256" \
  --provider "$provider" --model "$model" --generated-at "$generated_at"
```

| Formal Command Contract v3 | 已登记质量修订 |
| --- | --- |
| COMMAND / OPERATION | `course-metadata source inputs` 加 `--page-id` 只读选页。`course-metadata source revise` 使用上述登记参数直接安装待审候选。 |
| INPUT_KIND / INPUT_PATH_CONTRACT | `--finding` 是规范化绝对路径的原始 Markdown 普通文件，允许仓库内或外，校验既有 evidence 格式和完整 SHA，不解析正文、不授予审核资格，报告不得与生成结果同一摘要。`--descriptions` 是仓库外规范化绝对路径的普通 JSON 文件。例 `/work/report.md`、`/work/changes.json`，拒绝相对路径、`..`、符号链接及不安全父目录。目标固定为仓库内 `data/course-seo/source-descriptions.json`。 |
| REQUIRED_FLAGS / FORBIDDEN_FLAGS | 选页仅用可重复的 `--page-id`。安装命令所列参数全部必需，只有 `--page-id` 可重复，拒绝重复 ID、未知页、缺页或额外页。六个摘要均为 64 位小写十六进制。禁止失败分支的 `--prior-sha256`、`--review-id`、`--reviewer`、`--review-sha256`，反向也禁止混用。无位置参数、`--output`、`--apply`、locale 或 package。 |
| STDOUT_KIND / SCHEMA | 选页输出 JSON，`prior_sha256`、`catalog_source_sha256`、`prior_review_sha256`、`prior_corpus_sha256`（物理文件摘要）、`page_count`（完整总数）和按 Catalog 顺序的 `pages`（`page_id`、`route`、`source_sha256`、`english_source`、`current_description`）。审核摘要使用 `review-check` 的 authority，不能替换为 gate 文件 SHA 或 Markdown SHA。安装输出 `revised registered English course source descriptions: revised=<数量> sha256=<新文件 SHA>`。 |
| CURRENTNESS_CHECK / PRIOR_OR_CAS | 对照 HEAD 英文及 corpus、实际登记引用、全部其它来源、Content Scope、registry、Catalog、原 SEO 投影和完整 PASS。源码有变化即拒绝。单机串行冻结输入，安装前重读报告、生成结果与全部前驱，重算并比较完整结果及审核身份。原子替换前再核已存在目标 SHA。只读清单不能回传作 authority。 |
| MUTATION_EXPECTATION / IDEMPOTENCE | 选页 none，可重复。安装 known，只改授权页 description 与真实 generation，prompt_version 由原合同写入。时间必须是 RFC3339 UTC，晚于前驱全部调用。拒绝原文不变重标、非法身份、重复文案与旧 prior 重放。完整有序集合、route、源码、未选中条目逐字段保留，全文件重新验证。 |
| SUCCESS_STOP / FAILURE_STOP / RECOVERY | 只读成功停在真实 Generation 前。安装退出 0 后校对数量与 SHA，下一步仅完整 `source check`。异常即停，保留输入、原始报告、输出和现场，按 SHA 诊断。确认未写才可修正重试，已写不得重放，状态不明不得自动覆盖或回退。 |

校验后用新 review ID 独立审核**整个 Catalog**。失败时保留本次候选和新失败审核，转上节失败候选修订，原始登记提交仍是前驱。通过后才按 `source review-record` 和 `source review-check` 记录及核对，再按下节登记。下次质量修订只消费最近可信登记及其审核，无须重演中间版本。后续真实源码变化仍走无参数选页和增量组装。

### 共享英文来源与统一术语语料

已登记项目的原生 Course 英文描述同时是统一术语语料的来源。需要同时维护 UI 时先按[共享英文文案质量维护与共同登记](REPO_LOCAL_FROZEN_SOURCE.md#共享英文文案质量维护与共同登记)确定安装与 checkpoint 顺序。更新完整资产后，先完成上述独立全量审核。维护者再按[项目 source 维护模式](REPO_LOCAL_FROZEN_SOURCE.md#已采用-source-projection-的项目-tour-文案和呈现维护)使用已有 source successor 登记精确的旧、新项目提交及路径，保留先前的英文原文和 corpus。单独变更英文语料来源时，预检和执行均使用 `--corpus-only`，只登记语料并核对已提交的呈现文件，保留原 source manifest。登记之前，原 corpus 指向的是旧文件，`corpus source stale` 必须停止后续语言操作。仅靠新英文审核不能解除该冲突，也不能用旧 corpus、修改历史证据或忽略来源 SHA 来绕过。

登记后，只有术语语义 identity 未变时，原有的精确 unified receipt 才能保持 current。缺少有效统一审核的 locale 仍须由独立 Reviewer 覆盖完整 glossary。v2 locale 描述逐页比较当前正文、来源、描述文本和术语。英文文件或独立审核证据变更还须重验 Surface 的精确输入绑定。Learn/Docs 的 Page SEO 保留独立入口。

## Locale course metadata

正式路径保持不变：

```text
locales/<locale>/course-metadata.json
```

### Schema v1：兼容边界

已上线 locale 按[首次升级路径](SITE_V2_WORKFLOW.md#已上线-tour-首次升级)准备，维护者明确批准迁移后按[完整本地化](DETERMINISTIC_STAGE_COMMANDS.md#course-seo-完整本地化)一次处理完整 Page 集合。共享 canonical 英文及完整独立英文审核 current 时跨语言直接复用。每门语言仍需真实完整本地化、当前 glossary、ready targets、独立 Stage A、适用的 Integrated Surface 和实际交付验收。不得把 v1 描述换版本号，也不得对已有 v2 重做全量。安装后重验受影响的 compatibility，再用 course-refresh 处理精确 stale 集，全部 current 且有独立 finding 时用 course-revise 精确改写。迁移前的合法 v1 维护继续走原 schema。删除正常 v1 writer 的条件和库存见 [DI-20261222-001](DEFERRED_ISSUES.md#di-20261222-001course-seo-schema-v1v2-正常写入路径收敛)。

schema v1 的 `course-seo-description-v1` contract、字段、strict validation、stale 语义和 runtime 消费保持原样。它继续绑定完整 English Page source、完整 canonical locale target、完整 locale glossary 和 v1 provenance；旧 v1 asset 不读取或绑定新的 canonical source-description asset/review gate。

```json
{
  "schema_version": 1,
  "locale": "<locale>",
  "generator_contract": "course-seo-description-v1",
  "pages": [{
    "page_id": "welcome/4",
    "route": "/welcome/3",
    "description": "目标语言 description",
    "source_sha256": "<完整 English Page source SHA-256>",
    "target_sha256": "<完整 canonical locale Page target SHA-256>",
    "glossary_sha256": "<完整 glossary SHA-256>",
    "generation": {
      "provider": "<provider>",
      "model": "<model>",
      "prompt_version": "course-seo-description-v1",
      "generated_at": "<RFC3339 UTC>"
    }
  }]
}
```

v1 模型生成输入仍是每页完整 English source、完整最终 canonical locale target 与完整 locale glossary；v1 validator 仍拒绝未知字段、错误 page set/route/source/target/glossary identity、错误 contract/provenance，以及不满足同一 30–200 code point、plain-text、无重复约束的 description。原 `course-metadata assemble` 默认仍生成 v1，原 `refresh` 对 v1 base 仍按旧 identity 精确刷新 stale subset；`revise` 也可在整个 v1 base identity current 且通过 strict validation 时只修订明确 subset，不改变 schema 或 v1 输入边界。

现有 live locale 的 v1 metadata 与 Locale Surface Review A gate 按各自现行 authority 验证。维护者已批准分阶段收敛至 v2。当前 zh-CN 保持 v1 完成精确 revise、完整 Extra High 复评与统一发布；接下来两门语言的 Site v2 升级采用 v2，验证共同正常路径。前三门语言 Site v2 架构收敛完成后，再对仍为 v1 的当前资产执行获批的迁移。迁移前核实实际 inventory、语义影响、合法 carry、必要语言工作与验收范围。全部当前 v1 资产完成合法迁移后，v2 成为唯一正常写入路径，删除已无消费者的 v1 正常写入逻辑，同时保留 immutable v1 evidence 与必要历史读取能力。顺序和核销条件见 [DI-20261222-001](DEFERRED_ISSUES.md#di-20261222-001course-seo-schema-v1v2-正常写入路径收敛)。

### Schema v2：faithful localization

顶层为：

```json
{
  "schema_version": 2,
  "locale": "<locale>",
  "generator_contract": "course-seo-localization-v2",
  "pages": []
}
```

每页为：

```json
{
  "page_id": "welcome/4",
  "route": "/welcome/3",
  "description": "目标语言 description",
  "source_sha256": "<完整 English Page source SHA-256>",
  "source_description_sha256": "<canonical English description 精确文本 SHA-256>",
  "target_sha256": "<完整最终 canonical locale Page target SHA-256>",
  "glossary_sha256": "<完整 locale glossary 文件 SHA-256>",
  "generation": {
    "provider": "<provider>",
    "model": "<model>",
    "prompt_version": "course-seo-localization-v2",
    "generated_at": "<RFC3339 UTC>"
  }
}
```

schema v2 localization 允许并推荐向生成 session 提供当前 Page 的完整上下文：

- canonical English description；
- 完整 English Page source；
- 完整最终 ready canonical locale target；
- 完整 `locales/<locale>/glossary.yaml`；
- 目标 locale identity；
- `course-seo-localization-v2` contract/constraints。

canonical English description 是 localized description 唯一的 semantic-scope authority。完整 source 与 target 只用于核对技术语义、glossary/正文术语一致性、自然的目标语言表达和当前 Page 实际内容一致性，不是重新摘要或重新选择重点的 authority。即使上下文提供了更多细节，localized description 仍必须完整保留 canonical description 的关键语义，不得增加其未授权的语义、删除关键语义或 keyword stuffing。

同一 generation session 或 batch 可以处理多个 Page；每个 Page 必须独立使用自己的 canonical description 决定 semantic scope，不得从同 batch 的其他 Page 补充、混合或推断语义，也不得混淆 Page identity。

为避免 Generation provider 重复读取 103 Page full context，首次 schema v2 localization 对 ChatGPT 与 Codex 提供同一个 provider-neutral deterministic transport：

```sh
go run -mod=readonly ./cmd/tour-i18n course-metadata localization-bundle \
  --locale <locale> \
  --output /tmp/<locale>-course-seo-localization-generation.zip

go run -mod=readonly ./cmd/tour-i18n course-metadata localization-bundle-check \
  --locale <locale> \
  --bundle /tmp/<locale>-course-seo-localization-generation.zip
```

命令只读当前正式输入，不调用模型、不生成 localized description、不修改 `course-metadata.json`，也不新增 gate。它要求 current canonical source-description review authority、完整 ready Page set、当前 glossary 与 locale identity 均可验证，然后生成 deterministic ZIP：`manifest.json` 绑定所有成员 SHA-256；`course-seo-localization.json` 逐 Page 包含 canonical description、完整 English source、完整 ready target 与对应 identity；`formal/source-descriptions.json` 保留 canonical asset 原始正式字节，`formal/` 还包含完整 glossary 和 `locale.json`；`authority/` 包含当前 `AGENTS.md`、ChatGPT/Codex generation 规范、workflow 与本规范。输入变化后必须重新导出，不得复用旧 ZIP。

当 ZIP 来自未变化的正式 working tree 且 manifest/hash 完整时，ChatGPT 或 Codex Generation session 对附件的完整读取即满足这批首次 localization context 的传输要求，不再重复读取相同 Page/source/target/glossary。该 ZIP 只改变传输；canonical description 仍是唯一 semantic-scope authority，103/103 Page coverage、正式 provenance、assemble validator 和后续 Locale Surface Review 均不变。

按[共享五角色配置](SHARED_TRANSLATION_UNIT_LIFECYCLE.md#五角色与执行成本)选择模型。ChatGPT 和 Codex 都是 schema v2 localized description 的正式生成环境，实际使用该 locale 开始正式 generation 前选定并原则上持续使用的 provider。两者都必须遵守相同的 `course-seo-localization-v2` semantic-scope、bundle contract 与上下文使用边界。按[正式模型身份](DETERMINISTIC_STAGE_COMMANDS.md#正式-generation-模型身份)记录实际 provider/model；已开始的 `mr-IN` Luna Generation 按实际身份记录 `model=gpt-6-luna-high`，并都使用真实 RFC 3339 UTC `generated_at`。Generation session 只生成 strict description 输入，不得直接手写正式 `course-metadata.json`；维护者 Local terminal 默认负责结果落盘，并调用下述 assemble / refresh / revise CLI 机械生成正式资产。

生成 session 与最终独立 ChatGPT Locale Surface Review session 必须分离，包括语言质量 revision：发现缺陷的审核 session 不得同时生成替换译文并批准自己的输出。这一独立性要求不要求 Course SEO generation session 是从未读取过 Page source/target 的新 conversation；同一 locale generation session 可在 TranslationUnit generation/revision 后继续执行 Course SEO localization/refresh/revision。本项不改变 schema、canonical source-description review authority 或 Locale Surface Review gate。

本地化可调整语序、句法、必要形态和 glossary 术语，但必须保持 canonical description 的 semantic scope：不删除关键语义、不增加信息、不 keyword stuffing、不根据 Page body 重新选重点。`target_sha256` 仍由工具读取完整 ready canonical target 自动计算，只负责正式资产的 identity/freshness；target body 作为生成上下文的作用与该 hash 绑定职责互不替代。

v2 同样使用唯一 strict loader：拒绝未知字段与额外 JSON value，要求 exact Page set、Catalog order、route、source/source-description/target/glossary identity、受支持 contract/provenance，以及相同的 description 文本安全、长度和 duplicate 约束。

上述变更只调整离线 generation context，不把额外上下文写入 schema 或 stale identity。`schema_version`、generator/prompt contract、四类 hash 与 provenance 均不变，因此不会仅因本规则调整而使现有 schema v2 asset stale。

### Assemble、refresh 与 revise

首次交付或明确批准的完整 v1 → v2 本地化优先使用 [确定性阶段命令](DETERMINISTIC_STAGE_COMMANDS.md#course-seo-完整本地化)。先确认全部英文描述与独立 source review 当前有效、完整 locale 正文已 ready、统一术语审核通过。v1 描述不能充当 v2 输入，也不通过 refresh 或 revise 自动升级。完整 v2 输出必须来自原 Generation 角色的实际调用，保留真实身份和时间。复用已有 v2 时先按 exact stale subset 判断，不将单页变化扩大为全量本地化。

直接命令的 `--descriptions` 必须指向普通文件。仓库内 `--output` 限本任务指定的正式资产、根目录全新的暂存 JSON 或 `tmp/` 中的暂存文件。根目录可能已有正式 plan 或 evidence，所以只允许新建。`tmp/` 与仓库外的明确暂存路径保留原子替换语义。输入与目标不得同路径，路径上的目录不得为符号链接。直接 `course-metadata assemble` 不接收阶段命令的 `--base-sha256`，对 canonical 输出在调用内读取 prior 并在发布时复核。完整 v1 → v2 替换先检查原 v1 的 locale、合同、完整 Page 集合和路由、各项哈希格式、描述、去重与生成记录，拒绝 v2 专用绑定。旧 source、target 或 glossary 的实际 SHA 可以已过期，不据此授予当前资格。检查通过后按旧文件 SHA 原样归档到 `data/course-seo/history/<locale>/<sha256>.json`。旧 bytes 不构成 refresh transition 或 Surface A，后续照常取得 exact-current 独立 Tour Surface 审核。历史 archive 不同字节、未收口事务、降级或 prior 漂移都必须停止。`course-metadata source review-record` 和 Page SEO 的对应入口只允许新 review ID 的 gate 文件，不能覆盖已有审核。

本地化输入、当前资产和维护 base 采用相同的严格 JSON 成员检查。`revise` 的 finding 必须是仓库内的非空普通文件。无 stale Page 时仍验证全部文本、唯一性和 provenance。若出现损坏证据或待处理事务，不能返回 `NO_WORK`。v2 英文审核集合发生变化但逐页身份未变时，保留有效描述，按新的精确审核身份重新核对 Surface 资格。

首次生成 schema v2：

```sh
go run -mod=readonly ./cmd/tour-i18n course-metadata assemble \
  --schema-version 2 \
  --locale <locale> \
  --descriptions <localized-descriptions.json> \
  --provider <provider> \
  --model <model> \
  --generated-at <RFC3339-UTC> \
  --output <output>
```

增量维护 schema v2：

```sh
go run -mod=readonly ./cmd/tour-i18n course-metadata refresh \
  --schema-version 2 \
  --locale <locale> \
  --descriptions <stale-localized-descriptions.json> \
  --provider <provider> \
  --model <model> \
  --generated-at <RFC3339-UTC> \
  --output <output>
```

当 Locale Surface Review 判定某些 localized description 语言质量不合格、但整个正式 metadata asset 的 identity 仍 current 时，只修订明确 subset：

```sh
go run -mod=readonly ./cmd/tour-i18n course-metadata revise \
  --schema-version 2 \
  --locale <locale> \
  --descriptions <revised-localized-descriptions.json> \
  --provider <provider> \
  --model <model> \
  --generated-at <RFC3339-UTC> \
  --output <output>
```

refresh/revise 的语言生成输入使用独立 maintenance bundle，而不把两个不同语义塞入首次 localization schema：

```sh
go run -mod=readonly ./cmd/tour-i18n course-metadata generation-bundle \
  --locale <locale> --task refresh \
  --output /tmp/<locale>-course-seo-refresh.zip

go run -mod=readonly ./cmd/tour-i18n course-metadata generation-bundle \
  --locale <locale> --task revise \
  --page-id <page-id> [--page-id <page-id> ...] \
  --finding data/locale-surface-reviews/<locale>/<review-id>.md \
  --output /tmp/<locale>-course-seo-revise-<review-id>.zip

go run -mod=readonly ./cmd/tour-i18n course-metadata generation-bundle-check \
  --bundle /tmp/<locale>-course-seo-<task>.zip
```

maintenance Generation Bundle 的 `refresh` 同时支持 schema-v1/v2 base，复用正式 refresh 的同一 stale-entry predicate、prepared glossary compatibility 与 exact subset selector；调用者不得另选 Page，无 stale Page 时拒绝导出。v1 不迁移为 v2，每个 selected Page 在 `generation-context.json` 中包含完整 English source、完整 ready canonical locale target、当前 identity/route 与原 base entry/description，另封装完整 current glossary、原始 v1 base 和 authority docs。其 semantic scope 保持 `course-seo-description-v1`，不读取或绑定 canonical `source-descriptions.json` / source-description review / v2-only fields，模型仍只输出 strict `page_id`/`description` JSON，不填写 schema、hash、route 或 provenance。

v2 refresh/revise 继续封装完整首次 localization context、当前 base 与 task context，以 canonical English description 为唯一 semantic-scope authority。maintenance Bundle 的 `revise` 接受 strict-current v1/v2 base、显式去重 Page subset 与 repository 内 Reviewer finding。v1 revise 与 v1 refresh 共用完整 source/ready target/current glossary/base entry context，并绑定 exact finding；仅修订指定质量缺陷，继续使用 `course-seo-description-v1`。registered Page SEO 仍要求 v2。两种 schema 共用同一 maintenance transport，v1 context 字段仅在 v1 使用，v2 的 context 表示保持原样。同一输入重复导出 byte-stable，current-check 验证完整 inventory/hash、refresh 的 exact stale subset 或 revise 的 exact current base/selected subset/finding，再逐字节重导比较。source/target/glossary/base drift、缺失或额外成员均 fail closed。`stage seo-land --task revise --schema-version <base version>` 独立重验 CURRENT Bundle、exact descriptions set 及完整 metadata validator，在原 schema 中机械更新所选条目。Bundle 本身只提供生成输入，后续继续通过独立 Surface gate。

schema v2 的三个入口都要求 current canonical source-description asset 与 current passed source review gate。模型输出严格仍为：

```json
{"pages":[{"page_id":"welcome/1","description":"目标语言 description"}]}
```

调用者不得填写 hash、route、schema 或 provenance。输入顶层只能有 `pages`，每项只能有 `page_id` 与 `description`；unknown field、duplicate `page_id`、unknown `page_id`、malformed/额外 JSON value 和空 revision subset 均 fail closed。工具从 Catalog、canonical source descriptions、ready canonical target 和 glossary 自动派生全部 identity，正式验证后原子写入。`assemble` 要求完整 Page set；`refresh` 从 base schema 推断版本，并在显式 `--schema-version 2` 时核对一致，只接受精确 stale subset。

refresh 对 non-stale entry 原样保留 description 与真实 generation provenance；只对 stale entry 写入新 description、当前 identity 和本轮 provenance。catalog Page set/order 与 base 不一致时 fail closed，不把 partial output 当正式资产。v1 的原命令保持可用：`assemble` 未指定 schema 时仍为 v1，`refresh` 未指定时沿用 base schema。

`revise` 与 `refresh` 的语义不可互换：identity stale 时必须使用 `refresh`；只有人工语言审核判定 description 需要改写、且 base 全部 identity current 时才使用 `revise`。`revise` 在任何 Page identity stale、base malformed/incomplete 或 schema v2 source-description/review authority non-current 时整体 fail closed，不顺带刷新 identity。它只替换输入中所选 Page 的 description，按当前正式输入重新派生该 Page identity，并写入本轮真实 generation provenance；未选 Page 的 description、identity 与原 generation provenance 原样保留。命令沿用 base schema，显式 `--schema-version` 只做一致性核对，不自动迁移 v1/v2；最终完整 asset 必须通过同一 strict validator。

schema v2 局部 revision 的每个被选 Page 使用与首次生成相同的当前 Page 上下文，并可额外提供 current localized description 与独立 reviewer 的 finding/defect description。current description 和 finding 只用于定位并修复语言质量问题；它们不是 semantic-scope authority，reviewer finding 也不得授权增加 canonical description 之外的语义。明确 subset 可在同一 generation session/batch 处理，但每页仍必须保持独立 semantic scope 和 Page identity。生成 session 只写上述 strict description 输入；维护者 Local terminal 默认随后运行 `course-metadata revise` 机械更新正式 JSON 并记录真实 provenance。发现缺陷的 reviewer session 不得生成 replacement 后再审核自己的修复，之后仍由独立 Locale Surface Review session 重审受影响范围。

上述落盘与 assemble / refresh / revise，以及 promotion、build、preview / publish、Production 与最终 Git，均按[Call-Zero-First](WORKFLOW_HANDOFF.md#call-zero-first-交接合同)默认由维护者 Local terminal 执行；AI 提供完整命令并消费合法 FINAL PASS，不按 duration 授权 remote call。任何 CLI failure、stale input 或 mutation-unknown 都必须 fail closed，不得以手写正式 JSON 绕过。

## v2 stale graph

v2 只有全部 identity 当前时才合法：

- English Page source 改变 → canonical source description stale → source review gate stale → dependent v2 metadata 不得 current；
- canonical English description 改变 → 对应 `source_description_sha256` 改变 → 对应 locale Page stale；
- canonical locale target 改变 → 对应 `target_sha256` stale；
- locale glossary 任意 byte change → 原完整 Glossary Review stale；新 full PASS 后，每 page 要求 exact current SHA 或 [Glossary Compatibility](GLOSSARY_COMPATIBILITY.md) 的 `seo:` + `seo-page:` verified lineage，affected/missing/stale page 才刷新；不改写 unaffected page 的历史 generation SHA/provenance；
- Page set/order、route 或 catalog identity 不一致 → fail closed；
- schema、generator contract 或 prompt version 不受支持 → fail closed。

source review gate 过期时不能执行 v2 assemble/refresh/revise，且任何 v2 loader/consumer 都会 fail closed。工具不伪造 generation provenance。

## Locale Surface Review 与 runtime

### 历史 Course SEO archive / transition（实现恢复中，尚未完成交接）

TU promotion receipt/recovery 不授权 Course SEO。新增独立 Go contract 位于 `internal/i18n/course_history.go`：`go-learning/historical-course-seo-recovery/v1` 明确标记 `missing-original-refresh-receipt`，不能冒称旧 refresh 的原始事件；`go-learning/native-course-seo-refresh/v1` 用于未来 canonical refresh。两者不迁移 metadata schema v1/v2，不产生语言生成或 Surface A。

旧 bytes 必须真实存在：维护者显式提供 `course-metadata recover-history --locale <locale> --input <regular-file>`，默认 dry-run，显式 `--apply` 才保存。一次性的 supplied source 可以来自 Git index，但程序不读取 Git；其 SHA 必须 exact 等于 immutable legacy closure 的 CourseMetadata ref。正式 archive 在 `data/course-seo/history/<locale>/<sha>.json`，transition 在 `data/course-seo/transitions/<locale>/<identity>.json`。后续只读 repository artifact；严格 JSON、路径/symlink、self identity、exact membership 与 no-overwrite 验证不变。

重建使用旧 bytes、当前 source/ready canonical/glossary、独立 finalized QC/target authority、pre-refresh `seo:` 与 `seo-page:` compatibility world，以及 current changed entries 的原有 description/provenance，调用同一个 stale-subset refresh 实现；必须得到 exact current file bytes。non-stale entry 不得修改，missing/stale compatibility 不得当作 affected。当前 strict loader 仍另行验证，不自动授予 UI/article/Surface currentness。

native canonical refresh 使用与 Generation Bundle 和普通 refresh 相同的 exact stale-subset selector。对于无法获得旧 compatibility carry 资格、且由完整 current Generation replacement 替换的 entry，不要求先恢复其旧 context；原 resolution 仍为 missing/stale，而不是 affected/compatible。未替换 entry 必须继续通过 exact current identity 或原严格 compatibility，malformed inventory、已检测的 evidence integrity failure 仍拒绝。receipt preparation 与重验均使用同一 deterministic reconstruction、原 old/new archive、exact selected set、完整 current strict validator、真实 generation provenance 和独立 canonical TU gate；不新增 receipt 字段，不改变历史 recovery 的严格前置条件或其他 derived consumer 的授权。

native `course-metadata refresh` 的 TU target 资格复用 `RequireCurrentCanonicalQualityCheck`：已有 current canonical checkpoint 时 fresh 验证其 exact scope、历史 A 完整性、今天的 source/glossary/validator/authority 及 canonical bytes 与 accepted A candidate 的一致性，不再为此重放旧 promotion/protected-input compatibility。现有 `CurrentFinalization` 绑定该 current authorization 的 exact finalized Snapshot，返回的 authorization/canonical refs 沿用 `Inputs` 冻结并在 publication 前复验；没有合法 current canonical authority 仍拒绝。尚未建立 checkpoint 的 native 调用保留原 strict finalized/canonical proof；已有 checkpoint stale/affected/unknown 不得降级到该旧路径。此 gate 只证明 Page target，不授权 SEO description：exact stale subset、description Generation/provenance、strict identity/validation、closure 与 Independent Surface gate 均保持。`recover-history` 继续原 strict historical proof，不使用该 native shortcut。此 native currentness 修改使旧 first-real-use verification 失效；真实 refresh 前须重新核对 current docs → implementation → direct contract tests。

未来写入 canonical path 的 refresh 先保存 old/new immutable archives，再建立 per-locale exclusive staging（backup、完整 result、sealed receipt），复验输入后原子安装 metadata，最后 exclusive 发布 receipt。发布失败 rollback 并复验 old bytes；panic/crash 或 rollback unknown 保留 `.course-refresh-staging-*`，strict loader/planner/下一写操作 fail closed。不宣称跨文件 crash-atomic 或断电 durability。

canonical `course-metadata refresh` 与 `course-metadata recover-history` 在命令入口注册 `sitecontent.AttachIntegratedSurfaceAuthority`，复用 representation-owned historical context reader。当 `content-scope.json` 已经由正式 reviewed activation 演进，旧 reference 只能通过 immutable Integrated Surface receipt 的 `ExistingCoverage` 和 exact activation transition proof 重建，重建 bytes 仍必须匹配原 SHA。missing/stale/tampered receipt 继续 fail closed；current scope 不能替代旧 bytes。该接线不扩大 Tour TU inventory，不授权 TU、package completion 或 Surface，不改变 Generation Bundle 合同。

canonical `refresh` 另复用 adopted source history reader 的既有接线，保持 native Tour完整 scope，无须注册其他 current package 或重建其 Global scope。这样 current canonical checkpoint 的 source successor proof 仍验证真实 projection、exact delta 和原始 Finalization。transition preparation 与共享 canonical gate 使用同一个 checkpoint reader，每次 preparation 完整校验一次，原 authorization/canonical refs 的 publication 前后 hash 检查保持不变。

**历史恢复 WIP 保留、停止扩展且不 apply**。此前隔离 fixture 的完整 original Tour context digest 未闭合，不将局部 transition proof 冒充历史 Surface PASS；不再要求恢复所有旧 bytes 才继续 Site v2。主路径改为合法 legacy completion root + 重新独立审核的 exact-current schema-v4 full Surface A + current Unified Glossary Review、finalized A-only TU、canonical authorization 和 strict-current Course SEO，组合出只读 current Tour checkpoint，无新持久化 schema。Course SEO loader 及 `seo:`/`seo-page:` compatibility 仍独立严格验证，TU successor 不授权 SEO。此 checkpoint 是一次 baseline reset，后续 Integrated Surface 只审核真实 new/changed/affected scope，unchanged Tour carry。

schema v2 审核包按 Catalog 顺序为每页包含：完整 English Page source、canonical English description、完整最终 canonical locale target、完整 glossary、localized description，以及 source/source-description/target/glossary identity。审核者必须判断本地化是否忠实于 canonical description、canonical description 是否与完整 source 对齐、localized description 是否与实际 target 一致、术语是否正确、表达是否自然，以及是否存在 unsupported expansion、generic/duplicate 或 route 错配。

schema v2 的 Locale Surface Review A freshness 额外绑定 canonical source-description artifact 与当前 source-review authority；任一改变都会 stale。schema v1 的 Surface Review input/freshness 不绑定这些新全局输入。

所有正式消费者继续只通过 strict `LoadCourseMetadata` 取得相同 runtime semantic surface：course route → 目标语言 description。projection、preview、publish、prerender 和 production 不需要知道模型过程；v1/v2 malformed、incomplete 或 stale 均 fail closed，不新增 English、正文截取或 runtime fallback。
