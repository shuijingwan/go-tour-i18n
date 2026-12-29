# Learn / Docs en-GB 首轮独立 Quality Check · 第二组

## 身份与结论

| 项目 | 实际值 |
| --- | --- |
| PROJECT | `shuijingwan/go-tour-i18n` |
| ROLE | Independent Reviewer |
| LOCALE / CONTENT_PACKAGE | `en-GB` / `learn-docs-v1` |
| REVIEWER_SESSION | `chatgpt-work-en-GB-reviewer-20261228-001` |
| GENERATION_SESSION | `01a2bb68-5d3d-7560-b79c-32f424caae08` |
| ACTUAL_MODEL / ACTUAL_EFFORT | GPT-6.2 Sol / Extra High (`xhigh`) |
| 身份依据 | 维护者已核实本会话的选择器且配置未变化。两个会话 ID 来自交接，本 Reviewer 会话的工作仅为独立审核。 |
| SNAPSHOT_ID / 工作集 | `learn-docs-v1-qc-001` / `page`，31–51 |
| DOCS_CHECK / DOCS_READ / MISSING | PASS / 8 / NONE |
| INPUT_GATE / CURRENT_CHECK | PASS / PASS，当前性依据维护者的 `stage review-record` 终态 |
| RESULT | PASS，本工作集 21 个 Unit 均满足本地语言评级 A。 |
| 评级 | A 21，B 0，C 0，D 0，非 A 0，未审核 0，carry-forward 0 |
| Language Attention | 900 条，已核对 900，未核对 0，均为 `source-prose-overlap` |
| 上游反馈候选 | 24 项，另列 6 项需 Coordinator / Maintainer 裁决的风险。 |
| REMOTE_CALLS_USED / QUOTA_USED | 0 / NOT_MEASURED |

## 冻结输入和范围

| 输入 | 身份或实际值 |
| --- | --- |
| Reviewer ZIP | `en-GB-learn-docs-qc-001-reviewer-002.zip` |
| ZIP bytes | `1641284` |
| BUNDLE_SHA256 | `6f4e99bc124a33de056c26f0d789a2e177c04a5e070f7f65796323f02b1adacb` |
| ZIP 内 manifest SHA256 | `07498cdc04d0cba77e192bedec69dffc92441e0534786d63680fa8942e4fa0f0` |
| Manifest schema | `1` |
| Manifest kind | `go-tour-i18n/translation-unit-quality-check-reviewer-bundle` |
| INPUT_IDENTITY_SHA256 | `2362e27903e4d3e2f20c6bd7a5060dc2a2b554608b68f39d859dee029950f433` |
| SNAPSHOT_MANIFEST_SHA256 | `0504c938c773ea93ffb8c2a7895c41769b866ec6552d4cbc2d4346e7ca7033ca` |
| Content package scope identity | `19cca3742fc2b55984c00c8d06e0fef6c085c97bbe133ef198dbfa29cdc82e8f` |
| CURRENT_RESULTS_SHA256（维护者正式终态） | `209b7f1d7a9d7f277c3ca6b20aa9dc60191ac9bd8617a95de283ee54169d2e36` |
| Quality Check context SHA256 | `ab173f474fbdbd5bbefb728e6b8335e6337254dbecf22ec4c904c5bed44ee1d5` |
| Rubric | `translation-quality/v1` |
| Selected batch | `codex-en-GB-007` |
| Batch manifest SHA256 | `4c46b1ecaa1eaa4f4fcf52f9561c59bfbf4a5699dc596f2fcec93b69a7f5a6a7` |
| Glossary SHA256 | `bd6ef61add6de5c6f56372d24eee09c0cf581c39a39ee353a8007dd87014393a` |
| Language policy SHA256 | `34ecc9edffe066d3919898e7021664be2ad64b5e53122c3ade21b03983fa7b28` |
| Language Attention SHA256 | `a53b76e24953a4f78706a7a9951b558d800b86a42db1925e862ba3167757d7d2` |
| Judgments SHA256 | `aba290d00e45b0674203b02d13cb36264a3504240d05e6f751a9ae12401ad2a4` |
| Judgments bytes | `2313` |

实读 ZIP 57 个成员，含 manifest 和清单中的 56 个文件。核对成员路径唯一性、CRC、字节数与 SHA256。按 `bundle_path` 排序，将路径、NUL、SHA256、NUL 拼接后重算 input identity。核对 Snapshot 的 51 个 Page 与 content package membership，`PREVIOUS_SNAPSHOT_ID` 为空。

维护者已完成 `review_evidence`、`qc_record`、`reviewer_bundle_current` 和 `reviewer_bundle`。`CURRENT_RESULTS_SHA256` 来自该正式终态，结果原件未列入 ZIP。冻结的 `quality-check.json` 独立印证了 30 个已登记结果、其中 28 A 和 2 B、共 23 pending。两项先前 B 的坐标只出现在待修订清单，审核与 judgments 的精确范围是本轮剩余 21 个首审 Page。

逐 Unit 重算冻结 source、还原后 current target、validation 和受保护输入的 SHA256，并与 Snapshot 和批次输入交叉核对。`codex-en-GB-007` 的 21 个 Unit 均使用 attempt 1，随包机器验证状态均为 `passed`。顺序核对了受保护输入中的 4,367 个占位标记。会话独立性和模型依据维护者交接，仓库当前性依据维护者的正式 CURRENT 终态。

## 已读取的 authority

| Bundle 路径 | SHA256 | 适用条款 |
| --- | --- | --- |
| `authority/AGENTS.md` | `2191ba49ff53913415d54e3d4c6cdcbbf41e94d11df771af895191f707230afc` | Reviewer 职责、终态消费及停止点 |
| `authority/docs/WORKFLOW_HANDOFF.md` | `ab381d0471ed5c6f406395f4151a3ca5616acc72f13ad6455f162cb365d3ebf6` | 上游与本地质量责任、Current 终态、JIT 工作集 |
| `authority/docs/SHARED_TRANSLATION_UNIT_LIFECYCLE.md` | `2be20d0f3793679e234d0e6abb0b28d9dd67e54e9eae10b701858e53d69b91bc` | 历史 30+21 分组接续、独立会话及首轮 QC |
| `authority/docs/TRANSLATION_QUALITY_REVIEW.md` | `7e27b718a3ad24c57e3e2e0d75a5dca87947d17ee8fd45ab2e6fc9aa314cf1be` | A/B/C/D、相应 decision、严格 judgments 合同及同类扫描 |
| `authority/docs/TRANSLATION_TASK_SPEC.md` | `1a6f1e2f39d6e147a7a75db792b220955d881a1a9a87cadb887df325b4bcacf0` | 完整 Page、可编辑属性及受保护技术边界 |
| `authority/docs/CHATGPT_LANGUAGE_GENERATION.md` | `b088d54acbfed7f77b313ce5ff6b083dc007202221cfa89960fb391609ed9157` | Reviewer 独立性和 Bundle 本地审核 |
| `authority/docs/GLOSSARY_REVIEW.md` | `cd451401ae80effa89dde2df2352dc0a35d36612119f7e370e6f79b11efdf884` | 统一术语表与 TranslationUnit QC 的适用边界 |
| `authority/docs/LANGUAGE_DEFECT_EXHAUSTION.md` | `fdc1e955f847463f6ab661360aa3e50f193db74e3e6b95d323ce022e8f90d071` | 机器提示及同类问题核查 |

## 审核范围与本地 findings

逐页通读冻结英文原文和恢复后的 en-GB 候选，包括 7 份与原文逐字节相同的页面。检查语义、语言、教程顺序、代码及配置的解释、标题、注释、链接、导航和保护结构。对照 8 mandatory、39 preferred、0 forbidden、2 keep 规则及 en-GB policy。普通正文落实英国英语拼写，技术标识按其上下文保留，如 `LICENSE`、`#input-minimization`、命令参数及 CSS 属性值。

21 页均取得 fresh judgment。本组未发现需要修订的本地语言缺陷，非 A finding 和同类修订范围均为零。

## 逐 Unit 结论

下文行号以各冻结文件首行为 L1。文中 `approved` 指本组独立语言判定，发布风险交接见上游表。

| 稳定索引 | 完整 Unit ID | Source path | Attempt | Rating | Decision | Attention | 独立审核依据 |
| --- | --- | --- | --- | --- | --- | --- | --- |
| 31 | `1f0b19526793895c0674f7c3c1e0dafd9f37247b4aa215d0e8be1c0b8c79de8f` | `_content/doc/modules/layout.md` | 1 | A | approved | 34 | 核对从基本包、单命令到多模块结构中的目录树、导入路径和 `go install` 目标。`Organising`、`organise`、`containerisation` 对应标题和正文。`metrics-analyzer` 是示例路径，保留。`internal` 边界的上游表述见 U01。 |
| 32 | `7eb8c6d141170074062064dfc1367ae28002c16a1cd825ee5666fc73c0e3b8b5` | `_content/doc/modules/major-version.md` | 1 | A | approved | 19 | 核对发布取舍、旧版支持、分支命令、图示替代文本及 v2 模块和导入路径。文字符合英国英语。主版本路径适用条件的原文概括见 U02。 |
| 33 | `82a1f9b16b20d60a538c1873daf9afb5c446aded1d2bff16e3b5650ed6bafb1e` | `_content/doc/modules/managing-dependencies.md` | 1 | A | approved | 150 | 逐节核对包导入、依赖添加、版本选择、替换、工具指令和代理语义。`decentralised`、`Synchronising`、`behaviour` 自然，`#synchronizing` 及技术标识保持。上游命令及校验范围见 U03–U04。 |
| 34 | `cb44a567ce61c076973f88f9dd2bbc98f7cc3bcff87106924270bdc9be6f78a6` | `_content/doc/modules/managing-source.md` | 1 | A | approved | 35 | 核对仓库目录图、三个图示替代文本、文件表、单模块及多模块标签规则。表中名词 `licence` 地区化正确，文件名 `LICENSE` 保持。上游初次推送示例及 HTML 见 U05。 |
| 35 | `5ee7bd778685db6b3885a35a607b0af28a81437f1677a05fdf55b659db33212f` | `_content/doc/modules/publishing.md` | 1 | A | approved | 21 | 完整核对发布顺序、测试、Git 标签、代理查询、例子版本号及链接。英文表达适用于英国读者。空链接及前置步骤的上游问题见 U06。 |
| 36 | `886f502d9e4128efdf2e9582a3ec0cc0c0cd99e8135ecd7bb4452a1bc759894e` | `_content/doc/modules/release-workflow.md` | 1 | A | approved | 76 | 逐节核对本地开发、预发布、v0/v1 承诺、补丁与次版本规则、破坏性升级步骤。`organise`、`decentralised`、`towards`、`stabilised` 保留原义。上游范围及兼容性问题见 U02、U07–U08。 |
| 37 | `9386cbdb9abcc5044d6c66064f00ff3d2fcc864b8def7a63fdebf81e3a62980e` | `_content/doc/modules/version-numbers.md` | 1 | A | approved | 43 | 核对版本信号表、图示替代文本、伪版本格式、预发布和 v2 路径。`practice` 用作名词，英国英语拼写正确。源文示例及规则见 U08–U10。 |
| 38 | `6ad2588c209947883baa68e81fcba2269136e3292b0f5aedd83b1923ad20192a` | `_content/doc/security/best-practices.md` | 1 | A | approved | 27 | 核对扫描、更新、fuzzing、竞态检测与公告链接。`prioritising`、`analyse` 正确，命令与历史链接路径保持。上游术语、工具边界与公告范围见 U11、U16。 |
| 39 | `fc2d2f432e4c29e9438fbd05a98ef10e50076d18aa8717e60fef48bd12357d1e` | `_content/doc/security/decisions.md` | 1 | A | approved | 43 | 核对威胁分类、构建信任边界、资源消耗及重定向防御语义。`defence`、`colour`、`behaviour`、`sanitisation` 地区化正确。示例容量及拼写见 U12。 |
| 40 | `ef70334443b30eda39eee1ed2c859902bc15188a4bfa169ce92eed494c8d1caa` | `_content/doc/security/fips140.md` | 1 | A | approved | 42 | 核对合规限定、模块版本、启用选项、自检、平台、证书编号与不兼容范围。冻结说明忠实传达，`U.S. Government` 指实际机构辖区，专名和技术枚举保持。以 Bundle 为准，未独立验证外部认证的当前性。 |
| 41 | `8042e585ed8b19f87a6b95c1e1a71bc43a9ab550e6308731005694a0dd6d061d` | `_content/doc/security/fuzz/index.md` | 1 | A | approved | 81 | 核对目标签名、种子语料、覆盖提示、命令、输出、术语表及两种主题下的图片替代文本。`behaviour`、`minimise`、`minimisation` 符合语境，命令标志和路径保持。源文歧义见 U13。 |
| 42 | `950eb43dcbeff65a683ee58307184e4e75652f9ee881cd046f1c4cf7529498d0` | `_content/doc/security/fuzz/technical.md` | 1 | A | approved | 39 | 核对协调进程、工作进程、覆盖、语料及输入最小化的区别和步骤，附图替代文本与示例保持。`prioritisation`、`quantised`、`minimisation` 等正确，锚点 `#input-minimization` 保留。上游表述见 U14。 |
| 43 | `af62754d826787432e6e62938ba1239da4705c0a9912b24f7fe0567949595dc8` | `_content/doc/security/index.md` | 1 | A | approved | 16 | 核对安全入口、编辑器、报告渠道、fuzzing、密码库与合规说明。`prioritise` 准确，专名、外链与 FIPS 标识保持。重复链接源于原文，见 U15。 |
| 44 | `f29d6d91e08b3ab5bd6cddac5b6be3a3081957ba8d92d0c39a4f6858b802b3a9` | `_content/doc/security/policy.md` | 1 | A | approved | 51 | 核对保密报告、响应时限、CVE、PUBLIC/PRIVATE/URGENT、披露及订阅说明。`categorised`、`labelled` 用于普通正文，正式标签、邮件模板及引用照录。原文政策差异见 U16。 |
| 45 | `18ee595e74730a6b822cd823b13063baa820dfdceeadaf41927406ff529314ff` | `_content/doc/security/threat-model.md` | 1 | A | approved | 11 | 核对构建、运行、内存、信任边界和开发环境假设，以及 11 个包级模型链接。候选补足文件末尾 LF，正文一致且自然。构建安全措辞的上游范围见 U17。 |
| 46 | `970d9162f36489ed1cea186c70428d536fe1f9485b2e255537b735e3c275cb00` | `_content/doc/security/vuln/cna.md` | 1 | A | approved | 8 | 核对 CNA 身份、Go 官方项目与可导入模块的范围、公开请求条件及未披露漏洞的报告入口。CVE/CNA 专名、链接和强调保持，符合英国英语。 |
| 47 | `a69694fb9c89d47440249dfd760d315586297f634d199b13532ac95cbced201f` | `_content/doc/security/vuln/database.md` | 1 | A | approved | 64 | 核对端点、JSON 字段、压缩行为、OSV schema、版本映射和排除理由。`unrecognised` 准确，字段、示例、枚举和引号边界保持。上游文字和字段范围见 U18–U19。 |
| 48 | `8eb5e9ea7af00232ebd029ae5dd0682a2c956167f69d073d0bf16de21668e689` | `_content/doc/security/vuln/editor.md` | 1 | A | approved | 15 | 核对 imports-based 和 govulncheck 两种分析、VS Code/Vim 设置、图示替代文本及局限。命令、配置键及准确的冻结界面文字保持。原文命令标签不一致见 U20。 |
| 49 | `ff777d1f41091a8b8269f4787a6aa78f2097263412b0e01ba0c7cdd73fcf6775` | `_content/doc/security/vuln/index.md` | 1 | A | approved | 44 | 核对报告流水线、扫描可达性、数据库入口、CNA、报告边界及严重程度说明。`analyse`、`analyses`、`prioritise`、`Labelling` 均正确。上游审核状态、检测范围及图片标记见 U19、U21。 |
| 50 | `43d6ed909ba63bed19612b52dadf0a1ba70d2e1231a25a381a7dfa49b3b2098c` | `_content/doc/index.html` | 1 | A | approved | 58 | 逐卡片核对教程、参考、数据访问、模块、讲座、Codewalks 与 Wiki。`practise` 作动词，`optimisation`、`Cancelling`、`Organising`、`localised` 合适，API、`A Tour of Go`、链接和辅助文字保持。上游说明见 U02、U22–U23。 |
| 51 | `66832f6ada78270be78ec2f96bb339767eb8df5190f1bd71acbc4ca623ebd527` | `_content/doc/install.html` | 1 | A | approved | 23 | 核对下载入口、三平台安装流程、标签页、复制控件的辅助文字、环境变量、版本验证及续读链接。语言适用于英国读者，命令、文件名和控件结构保持。上游路径限定和 Windows 提示符见 U23–U24。 |

## 上游反馈候选

下列观测在冻结原文中已存在。候选忠实保留其技术含义和适用范围，均列为上游反馈。表中“需裁决”项涉及安全表述、技术误导或编译、运行风险，交 Coordinator / Maintainer 裁决受影响的发布决定。审核范围为冻结文本和示例的静态对照，外部服务、证书、链接的当前状态及实际运行未验证。

| 编号 | 类别 | 完整路径、Unit ID、冻结原文位置 | 原文依据与影响 | 风险处置 |
| --- | --- | --- | --- | --- |
| U01 | 教学术语 | `_content/doc/modules/layout.md` `1f0b19526793895c0674f7c3c1e0dafd9f37247b4aa215d0e8be1c0b8c79de8f` L101–108, L181–182 | 原文用“其他模块”及“模块之外”界定 `internal` 的导入限制。约束由 `internal` 上一级目录所界定的导入范围决定，模块边界只是本文示例中的常见布局。将两者等同可能误导拆分模块或目录的读者。 | 常规反馈 |
| U02 | 版本规则 | `_content/doc/modules/major-version.md` `7eb8c6d141170074062064dfc1367ae28002c16a1cd825ee5666fc73c0e3b8b5` L5–8, L41–52, L74–85 <br> `_content/doc/modules/release-workflow.md` `886f502d9e4128efdf2e9582a3ec0cc0c0cd99e8135ecd7bb4452a1bc759894e` L175–178, L269–285 <br> `_content/doc/modules/version-numbers.md` `9386cbdb9abcc5044d6c66064f00ff3d2fcc864b8def7a63fdebf81e3a62980e` L214–227 <br> `_content/doc/index.html` `43d6ed909ba63bed19612b52dadf0a1ba70d2e1231a25a381a7dfa49b3b2098c` L284–286 | 几处说明将每次主版本升级概括为更改模块路径和新建模块。v2 示例能说明 v2 及以上的常见 Go 模块路径约定，但 v0 到 v1 不因此增加路径后缀。另一处已区分 v0 的稳定性承诺。概括过宽会误导首次稳定版本的发布者和使用者。 | 常规反馈 |
| U03 | 工具说明 | `_content/doc/modules/managing-dependencies.md` `82a1f9b16b20d60a538c1873daf9afb5c446aded1d2bff16e3b5650ed6bafb1e` L307–316 | 原文称 `go mod tidy` 只有 `-v` 一个标志。该命令还支持其他选项，例如 `-e`。教程给出的无参数示例本身不受影响，但命令能力的表述过窄。 | 常规反馈 |
| U04 | 依赖校验说明 | `_content/doc/modules/managing-dependencies.md` `82a1f9b16b20d60a538c1873daf9afb5c446aded1d2bff16e3b5650ed6bafb1e` L217–221, L350–376, L403–431, L548–554, L592–600 | 正文把下载模块的校验写成普遍的发布者身份验证，又对本地目录和远端 fork 的 `replace` 都附上不认证的同一说法。完整性核对、来源身份以及本地目录与远端下载是不同的条件。读者可能误以为任何替换均无完整性核对，或把校验结果当成发布者身份背书。具体安全表述交 Coordinator / Maintainer 核实。 | 需裁决 |
| U05 | 示例前置及标记 | `_content/doc/modules/managing-source.md` `cb44a567ce61c076973f88f9dd2bbc98f7cc3bcff87106924270bdc9be6f78a6` L90–96, L107–117 | 文件表有关 `go.sum` 的首段以新的 `<p>` 标签起头来结束视觉上的上一段，并紧接另一处 `<p>`，会产生额外的空段落。另一个示例从本地新仓库 `git init` 开始，推送前未交代目标远端如何设置。读者按示例操作时可能无法推送。 | 常规反馈 |
| U06 | 发布步骤与链接 | `_content/doc/modules/publishing.md` `5ee7bd778685db6b3885a35a607b0af28a81437f1677a05fdf55b659db33212f` L46–60, L63–78 | 版本提交命令没有说明需要先暂存拟提交的文件。步骤还把代理查询概括为更新模块索引，读者容易将该查询当作模块公开发布的必要步骤。最后两处 go get 文档链接的目标为空，无法从该链接标签打开命令参考。 | 常规反馈 |
| U07 | 预发布与例子 | `_content/doc/modules/release-workflow.md` `886f502d9e4128efdf2e9582a3ec0cc0c0cd99e8135ecd7bb4452a1bc759894e` L92–95, L113–121, L134–143 | 原文把显式指定预发布版写成必需，理由却只是默认优先选正式版。没有正式版本的模块存在默认选择预发布版的情形。未发布模块的说明另有 `see in` 冗余，v0 例子把 `v0.0.0` 多写一个点。版本选择条件及示例的精确性受影响。 | 常规反馈 |
| U08 | 兼容性说明 | `_content/doc/modules/release-workflow.md` `886f502d9e4128efdf2e9582a3ec0cc0c0cd99e8135ecd7bb4452a1bc759894e` L164–174, L197–204, L219–228 <br> `_content/doc/modules/version-numbers.md` `9386cbdb9abcc5044d6c66064f00ff3d2fcc864b8def7a63fdebf81e3a62980e` L67–71, L163–175, L181–194 | 原文将增加结构体字段当作普遍兼容的 API 变更，但既有调用者使用未加键名的结构体字面量时，可以因新增字段而编译失败。补丁表又说依赖不会变，而流程页允许在补丁版更新传递依赖。发布者可能按这些泛化判断错误选择版本级别。兼容性风险交 Coordinator / Maintainer 裁决。 | 需裁决 |
| U09 | 伪版本格式 | `_content/doc/modules/version-numbers.md` `9386cbdb9abcc5044d6c66064f00ff3d2fcc864b8def7a63fdebf81e3a62980e` L93–95, L109–130 | 原文时间字段写为 `yymmddhhmmss`，同一页的伪版本示例使用四位年份与 14 位 UTC 时间字段。基版本说明也只列了部分前缀形式，容易被读成穷尽式定义。 | 常规反馈 |
| U10 | 命令配置语法 | `_content/doc/modules/version-numbers.md` `9386cbdb9abcc5044d6c66064f00ff3d2fcc864b8def7a63fdebf81e3a62980e` L221–227 | 标作 `module` 指令的示例在模块路径后又附版本号 `v2.0.0`。`module` 指令只接受模块路径，版本值不能放在该指令后。按示例写入 go.mod 会导致解析失败。编译和运行前置风险交 Coordinator / Maintainer 裁决。 | 需裁决 |
| U11 | 防御工具说明 | `_content/doc/security/best-practices.md` `6ad2588c209947883baa68e81fcba2269136e3292b0f5aedd83b1923ad20192a` L56–62, L66–87, L88–97 | 原文把拒绝服务写成 `denial or service`，用宽泛的 race condition 指代此处竞态检测器检查的数据竞争，并把普通未使用局部变量当成 `go vet` 的示例。该变量情形通常由编译器报错。会影响读者理解安全测试工具的覆盖面。 | 常规反馈 |
| U12 | 资源量级 | `_content/doc/security/decisions.md` `fc2d2f432e4c29e9438fbd05a98ef10e50076d18aa8717e60fef48bd12357d1e` L77–79, L109–112, L146–158 | 冻结原文和候选均称 65,536 × 65,536 的 32 位图像只需 16 MiB 未压缩存储。仅像素数据需 65,536 × 65,536 × 4 = 17,179,869,184 字节，即 16 GiB，相差 1,024 倍。可能导致读者严重低估不可信图像解码的内存需求。另有 `vulnerablity` 和 `exfiltation` 两处上游拼写错误。容量风险交 Coordinator / Maintainer 裁决。 | 需裁决 |
| U13 | 教学接口与支持措辞 | `_content/doc/security/fuzz/index.md` `8042e585ed8b19f87a6b95c1e1a71bc43a9ab550e6308731005694a0dd6d061d` L7–8, L39–48, L81–93, L222–234, L282–286 | 原文把 callback 的首参 `*testing.T` 写成了 `(*testing.F).Fuzz` 方法调用本身的首参，而本页代码实际把 callback 作为传入值。另有开头称 OSS-Fuzz 已支持原生 Go fuzz tests，后文仍用将来时描述持续运行的支持，时间范围需要统一。 | 常规反馈 |
| U14 | 覆盖文档 | `_content/doc/security/fuzz/technical.md` `950eb43dcbeff65a683ee58307184e4e75652f9ee881cd046f1c4cf7529498d0` L36–44 | 量化描述称按最近的二次幂取值，紧接着给出的按达到固定阈值置位定义容易让读者产生不同理解。阅读时应以明示阈值区分计数表示和覆盖判定。L42 的句子末尾也缺标点，两点均在原文。 | 常规反馈 |
| U15 | 资源链接 | `_content/doc/security/index.md` `af62754d826787432e6e62938ba1239da4705c0a9912b24f7fe0567949595dc8` L81–85 | 原文为 `crypto packages` 和 `golang.org/x/crypto/` 提供了同一个 URL。读者看见两个资源入口，实际得到相同的扩展模块页面，不能借此分别访问标准库与扩展库。 | 常规反馈 |
| U16 | 安全公告及流程 | `_content/doc/security/best-practices.md` `6ad2588c209947883baa68e81fcba2269136e3292b0f5aedd83b1923ad20192a` L104–108 <br> `_content/doc/security/policy.md` `f29d6d91e08b3ab5bd6cddac5b6be3a3081957ba8d92d0c39a4f6858b802b3a9` L74–85, L101–132, L146–155, L164–182 | 最佳实践称发布前会提前公告安全修复，但政策中 PUBLIC 明确没有预告，URGENT 也可能没有。政策总述称所有问题均获 CVE，披露步骤却说先确定是否需要 CVE。第 5 步还重复陈述补丁及主分支合并。读者可能据此错误预期通知、编号或修复时间。 | 常规反馈 |
| U17 | 构建安全范围 | `_content/doc/security/decisions.md` `fc2d2f432e4c29e9438fbd05a98ef10e50076d18aa8717e60fef48bd12357d1e` L100–112 <br> `_content/doc/security/threat-model.md` `18ee595e74730a6b822cd823b13063baa820dfdceeadaf41927406ff529314ff` L14–20 | 威胁模型以无副作用概括安全构建，例子只限定了意外执行。配套决策页进一步澄清输出可能含本地文件内容，因此不能将该短句理解为不读环境、不写文件或无信息披露。源码忠实照录。文案的安全保证边界交 Coordinator / Maintainer 裁决。 | 需裁决 |
| U18 | OSV 字段说明 | `_content/doc/security/vuln/database.md` `a69694fb9c89d47440249dfd760d315586297f634d199b13532ac95cbced201f` L128–134, L153–157, L181–190, L222–229 | 原文称 imports 对象有两个字段，随即列出 `path`、`symbols` 与两项已知情况下可给出的平台字段，必需字段与可选字段的层级不清。`all Go versions` 在第三方模块一节也可能被读成 Go 工具链版本。另有逗号后缺空格和 `objects that describes`，均源自原文。 | 常规反馈 |
| U19 | 报告审核状态 | `_content/doc/security/vuln/database.md` `a69694fb9c89d47440249dfd760d315586297f634d199b13532ac95cbced201f` L201–210 <br> `_content/doc/security/vuln/index.md` `ff777d1f41091a8b8269f4787a6aa78f2097263412b0e01ba0c7cdd73fcf6775` L34–42, L54–61 | 概览两次称数据库所有条目都经过人工审核，schema 却明示 `UNREVIEWED` 及其未获验证的含义。概览会使读者高估自动生成报告的证据质量，影响安全决策。审核状态范围交 Coordinator / Maintainer 裁决。 | 需裁决 |
| U20 | 编辑器命令标签 | `_content/doc/security/vuln/editor.md` `8eb5e9ea7af00232ebd029ae5dd0682a2c956167f69d073d0bf16de21668e689` L15–21, L37–39 | 同页图示使用 `Go: Toggle Vulncheck`，正文链接标签没有冒号。冻结原文同样不一致，会造成按名称在命令面板查找时的疑问。 | 常规反馈 |
| U21 | 概览的技术和图片说明 | `_content/doc/security/vuln/index.md` `ff777d1f41091a8b8269f4787a6aa78f2097263412b0e01ba0c7cdd73fcf6775` L26–29, L43–50, L149–167 | 架构图 `width` 与 `height` 间以 U+200A 分隔，不是 HTML 属性分隔空白，另有 void `img` 结束标签。扫描说明将静态可达性写成完全等于实际影响，严重程度段又将打分公式归入 CVE 计划，和政策区分 CVE 编号及 CVSS 评分的表述不一致。 | 常规反馈 |
| U22 | 导航正文和 HTML | `_content/doc/index.html` `43d6ed909ba63bed19612b52dadf0a1ba70d2e1231a25a381a7dfa49b3b2098c` L218–222, L315–318, L390–391, L412–419 | 数据库查询摘要是只有 `using` 的句子片段，讲座摘要有 `describes ... and then use` 的主谓不一致，Gopls 摘要的 `getting the most out your editor` 缺少介词。Non-English Documentation 段末有 `</p>`，段首没有相应起始标签。均为冻结原文现象。 | 常规反馈 |
| U23 | 安装路径条件 | `_content/doc/index.html` `43d6ed909ba63bed19612b52dadf0a1ba70d2e1231a25a381a7dfa49b3b2098c` L66–78 <br> `_content/doc/install.html` `66832f6ada78270be78ec2f96bb339767eb8df5190f1bd71acbc4ca623ebd527` L118–132, L169–182 | 目录页把 tour 二进制目的地写成固定的 GOPATH/bin，Linux 和 Mac 安装页也只描述默认工具路径。配置 `GOBIN` 时，工具可以安装到另一目录。默认路径本身合理，但读者在自定义环境中照做可能找不到已安装的工具。 | 常规反馈 |
| U24 | Windows 命令提示符 | `_content/doc/install.html` `66832f6ada78270be78ec2f96bb339767eb8df5190f1bd71acbc4ca623ebd527` L221–242 | Windows 的 Command Prompt 步骤显示 Unix 风格的 `$` 提示符，却让读者直接输入所示命令。初学者可能把 `$` 视为命令的一部分。冻结原文与候选相同，实际复制控件行为未经浏览器验证。 | 常规反馈 |

## Language Attention 逐条核对

随包 900 条提示均与相应 Unit 的完整段落或属性对照。提示是原文措辞重合，页内上下文决定其适用性。按原 JSON 出现顺序保留序号与 locator。位置为恢复后候选行号。短提示匹配多个相同片段时列出对应行，原 locator 可供复核。截断提示以已完整出现的词定位，再阅读完整上下文。表中若引用上游编号，表示位置覆盖该条上游现象。

| 序号 | Unit 索引 | 原 locator | 候选位置 | 处置 |
| --- | --- | --- | --- | --- |
| 1 | 31 | `markdown-rendered/html/paragraph/1` | L6–8 | 原文措辞适用于本地语境 |
| 2 | 31 | `markdown-rendered/html/paragraph/1` | L9–10 | 原文措辞适用于本地语境 |
| 3 | 31 | `markdown-rendered/html/paragraph/12` | L67–68 | 原文措辞适用于本地语境 |
| 4 | 31 | `markdown-rendered/html/paragraph/12` | L69–70 | 原文措辞适用于本地语境 |
| 5 | 31 | `markdown-rendered/html/paragraph/13` | L81–82 | 原文措辞适用于本地语境 |
| 6 | 31 | `markdown-rendered/html/paragraph/14` | L31, L85 | 原文措辞适用于本地语境 |
| 7 | 31 | `markdown-rendered/html/paragraph/15` | L93 | 原文措辞适用于本地语境 |
| 8 | 31 | `markdown-rendered/html/paragraph/17` | L101–103 | 上游 U01 |
| 9 | 31 | `markdown-rendered/html/paragraph/17` | L104–106 | 上游 U01 |
| 10 | 31 | `markdown-rendered/html/paragraph/17` | L107–109 | 上游 U01 |
| 11 | 31 | `markdown-rendered/html/paragraph/19` | L132 | 原文措辞适用于本地语境 |
| 12 | 31 | `markdown-rendered/html/paragraph/19` | L132–133 | 原文措辞适用于本地语境 |
| 13 | 31 | `markdown-rendered/html/paragraph/2` | L12–13 | 原文措辞适用于本地语境 |
| 14 | 31 | `markdown-rendered/html/paragraph/21` | L138–140 | 原文措辞适用于本地语境 |
| 15 | 31 | `markdown-rendered/html/paragraph/24` | L173 | 原文措辞适用于本地语境 |
| 16 | 31 | `markdown-rendered/html/paragraph/25` | L181–182 | 上游 U01 |
| 17 | 31 | `markdown-rendered/html/paragraph/27` | L186 | 原文措辞适用于本地语境 |
| 18 | 31 | `markdown-rendered/html/paragraph/28` | L200–201 | 原文措辞适用于本地语境 |
| 19 | 31 | `markdown-rendered/html/paragraph/30` | L210 | 原文措辞适用于本地语境 |
| 20 | 31 | `markdown-rendered/html/paragraph/30` | L211–213 | 原文措辞适用于本地语境 |
| 21 | 31 | `markdown-rendered/html/paragraph/32` | L217–219 | 原文措辞适用于本地语境 |
| 22 | 31 | `markdown-rendered/html/paragraph/33` | L238–239 | 原文措辞适用于本地语境 |
| 23 | 31 | `markdown-rendered/html/paragraph/36` | L255–257 | 原文措辞适用于本地语境 |
| 24 | 31 | `markdown-rendered/html/paragraph/36` | L258–259 | 原文措辞适用于本地语境 |
| 25 | 31 | `markdown-rendered/html/paragraph/37` | L261–263 | 原文措辞适用于本地语境 |
| 26 | 31 | `markdown-rendered/html/paragraph/37` | L263 | 原文措辞适用于本地语境 |
| 27 | 31 | `markdown-rendered/html/paragraph/37` | L264–265 | 原文措辞适用于本地语境 |
| 28 | 31 | `markdown-rendered/html/paragraph/37` | L265 | 原文措辞适用于本地语境 |
| 29 | 31 | `markdown-rendered/html/paragraph/38` | L287–288 | 原文措辞适用于本地语境 |
| 30 | 31 | `markdown-rendered/html/paragraph/4` | L17–20 | 原文措辞适用于本地语境 |
| 31 | 31 | `markdown-rendered/html/paragraph/5` | L29 | 原文措辞适用于本地语境 |
| 32 | 31 | `markdown-rendered/html/paragraph/6` | L31, L85 | 原文措辞适用于本地语境 |
| 33 | 31 | `markdown-rendered/html/paragraph/8` | L43 | 原文措辞适用于本地语境 |
| 34 | 31 | `markdown-rendered/html/paragraph/9` | L49–50 | 原文措辞适用于本地语境 |
| 35 | 32 | `markdown-rendered/html/attribute/img/alt@3150` | L70 | 原文措辞适用于本地语境 |
| 36 | 32 | `markdown-rendered/html/paragraph/1` | L5–7 | 上游 U02 |
| 37 | 32 | `markdown-rendered/html/paragraph/1` | L7–8 | 上游 U02 |
| 38 | 32 | `markdown-rendered/html/paragraph/10` | L37–39 | 原文措辞适用于本地语境 |
| 39 | 32 | `markdown-rendered/html/paragraph/11` | L41–43 | 上游 U02 |
| 40 | 32 | `markdown-rendered/html/paragraph/12` | L45–46 | 上游 U02 |
| 41 | 32 | `markdown-rendered/html/paragraph/12` | L47 | 上游 U02 |
| 42 | 32 | `markdown-rendered/html/paragraph/13` | L50–52 | 上游 U02 |
| 43 | 32 | `markdown-rendered/html/paragraph/15` | L56–58 | 原文措辞适用于本地语境 |
| 44 | 32 | `markdown-rendered/html/paragraph/16` | L60–61 | 原文措辞适用于本地语境 |
| 45 | 32 | `markdown-rendered/html/paragraph/17` | L74–75 | 上游 U02 |
| 46 | 32 | `markdown-rendered/html/paragraph/18` | L77–78 | 上游 U02 |
| 47 | 32 | `markdown-rendered/html/paragraph/2` | L10–13 | 原文措辞适用于本地语境 |
| 48 | 32 | `markdown-rendered/html/paragraph/21` | L82–83 | 上游 U02 |
| 49 | 32 | `markdown-rendered/html/paragraph/4` | L19–20 | 原文措辞适用于本地语境 |
| 50 | 32 | `markdown-rendered/html/paragraph/5` | L21–22 | 原文措辞适用于本地语境 |
| 51 | 32 | `markdown-rendered/html/paragraph/7` | L26–29 | 原文措辞适用于本地语境 |
| 52 | 32 | `markdown-rendered/html/paragraph/8` | L31–32 | 原文措辞适用于本地语境 |
| 53 | 32 | `markdown-rendered/html/paragraph/9` | L34–35 | 原文措辞适用于本地语境 |
| 54 | 33 | `markdown-rendered/html/heading/103` | L342–343, L385 | 原文措辞适用于本地语境 |
| 55 | 33 | `markdown-rendered/html/heading/111` | L435 | 原文措辞适用于本地语境 |
| 56 | 33 | `markdown-rendered/html/paragraph/1` | L5–6 | 原文措辞适用于本地语境 |
| 57 | 33 | `markdown-rendered/html/paragraph/1` | L7 | 原文措辞适用于本地语境 |
| 58 | 33 | `markdown-rendered/html/paragraph/10` | L36 | 原文措辞适用于本地语境 |
| 59 | 33 | `markdown-rendered/html/paragraph/10` | L37–38 | 原文措辞适用于本地语境 |
| 60 | 33 | `markdown-rendered/html/paragraph/10` | L38–39 | 原文措辞适用于本地语境 |
| 61 | 33 | `markdown-rendered/html/paragraph/100` | L376–377, L430–431 | 上游 U04 |
| 62 | 33 | `markdown-rendered/html/paragraph/101` | L379, L433 | 原文措辞适用于本地语境 |
| 63 | 33 | `markdown-rendered/html/paragraph/102` | L381–383 | 原文措辞适用于本地语境 |
| 64 | 33 | `markdown-rendered/html/paragraph/104` | L387–388 | 原文措辞适用于本地语境 |
| 65 | 33 | `markdown-rendered/html/paragraph/104` | L388–391 | 原文措辞适用于本地语境 |
| 66 | 33 | `markdown-rendered/html/paragraph/105` | L394–396 | 原文措辞适用于本地语境 |
| 67 | 33 | `markdown-rendered/html/paragraph/105` | L396–397 | 原文措辞适用于本地语境 |
| 68 | 33 | `markdown-rendered/html/paragraph/107` | L350–351, L403–404 | 上游 U04 |
| 69 | 33 | `markdown-rendered/html/paragraph/107` | L353, L404–405 | 上游 U04 |
| 70 | 33 | `markdown-rendered/html/paragraph/107` | L405–406 | 上游 U04 |
| 71 | 33 | `markdown-rendered/html/paragraph/108` | L418–419 | 上游 U04 |
| 72 | 33 | `markdown-rendered/html/paragraph/108` | L420–421 | 上游 U04 |
| 73 | 33 | `markdown-rendered/html/paragraph/108` | L421–422 | 上游 U04 |
| 74 | 33 | `markdown-rendered/html/paragraph/109` | L376–377, L430–431 | 上游 U04 |
| 75 | 33 | `markdown-rendered/html/paragraph/11` | L41–42 | 原文措辞适用于本地语境 |
| 76 | 33 | `markdown-rendered/html/paragraph/110` | L379, L433 | 原文措辞适用于本地语境 |
| 77 | 33 | `markdown-rendered/html/paragraph/112` | L437–438 | 原文措辞适用于本地语境 |
| 78 | 33 | `markdown-rendered/html/paragraph/113` | L440 | 原文措辞适用于本地语境 |
| 79 | 33 | `markdown-rendered/html/paragraph/113` | L442–443 | 原文措辞适用于本地语境 |
| 80 | 33 | `markdown-rendered/html/paragraph/114` | L445–446 | 原文措辞适用于本地语境 |
| 81 | 33 | `markdown-rendered/html/paragraph/115` | L448 | 原文措辞适用于本地语境 |
| 82 | 33 | `markdown-rendered/html/paragraph/116` | L454 | 原文措辞适用于本地语境 |
| 83 | 33 | `markdown-rendered/html/paragraph/118` | L462–463 | 原文措辞适用于本地语境 |
| 84 | 33 | `markdown-rendered/html/paragraph/119` | L465 | 原文措辞适用于本地语境 |
| 85 | 33 | `markdown-rendered/html/paragraph/119` | L466–467 | 原文措辞适用于本地语境 |
| 86 | 33 | `markdown-rendered/html/paragraph/120` | L474 | 原文措辞适用于本地语境 |
| 87 | 33 | `markdown-rendered/html/paragraph/121` | L481–482 | 原文措辞适用于本地语境 |
| 88 | 33 | `markdown-rendered/html/paragraph/123` | L486 | 原文措辞适用于本地语境 |
| 89 | 33 | `markdown-rendered/html/paragraph/123` | L486–487 | 原文措辞适用于本地语境 |
| 90 | 33 | `markdown-rendered/html/paragraph/123` | L489–490 | 原文措辞适用于本地语境 |
| 91 | 33 | `markdown-rendered/html/paragraph/124` | L492 | 原文措辞适用于本地语境 |
| 92 | 33 | `markdown-rendered/html/paragraph/125` | L498–501 | 原文措辞适用于本地语境 |
| 93 | 33 | `markdown-rendered/html/paragraph/126` | L507–508 | 原文措辞适用于本地语境 |
| 94 | 33 | `markdown-rendered/html/paragraph/126` | L508–509 | 原文措辞适用于本地语境 |
| 95 | 33 | `markdown-rendered/html/paragraph/127` | L515 | 原文措辞适用于本地语境 |
| 96 | 33 | `markdown-rendered/html/paragraph/128` | L521–522 | 原文措辞适用于本地语境 |
| 97 | 33 | `markdown-rendered/html/paragraph/128` | L522–523 | 原文措辞适用于本地语境 |
| 98 | 33 | `markdown-rendered/html/paragraph/129` | L529–532 | 原文措辞适用于本地语境 |
| 99 | 33 | `markdown-rendered/html/paragraph/129` | L532–535 | 原文措辞适用于本地语境 |
| 100 | 33 | `markdown-rendered/html/paragraph/13` | L45 | 原文措辞适用于本地语境 |
| 101 | 33 | `markdown-rendered/html/paragraph/130` | L537–538 | 原文措辞适用于本地语境 |
| 102 | 33 | `markdown-rendered/html/paragraph/131` | L542 | 原文措辞适用于本地语境 |
| 103 | 33 | `markdown-rendered/html/paragraph/131` | L543–546 | 原文措辞适用于本地语境 |
| 104 | 33 | `markdown-rendered/html/paragraph/131` | L546 | 原文措辞适用于本地语境 |
| 105 | 33 | `markdown-rendered/html/paragraph/133` | L550–551 | 上游 U04 |
| 106 | 33 | `markdown-rendered/html/paragraph/133` | L551–552 | 上游 U04 |
| 107 | 33 | `markdown-rendered/html/paragraph/133` | L552–553 | 上游 U04 |
| 108 | 33 | `markdown-rendered/html/paragraph/134` | L555–558 | 原文措辞适用于本地语境 |
| 109 | 33 | `markdown-rendered/html/paragraph/135` | L562–564 | 原文措辞适用于本地语境 |
| 110 | 33 | `markdown-rendered/html/paragraph/137` | L574–575 | 原文措辞适用于本地语境 |
| 111 | 33 | `markdown-rendered/html/paragraph/14` | L46–47 | 原文措辞适用于本地语境 |
| 112 | 33 | `markdown-rendered/html/paragraph/140` | L592–593 | 上游 U04 |
| 113 | 33 | `markdown-rendered/html/paragraph/140` | L594–596 | 上游 U04 |
| 114 | 33 | `markdown-rendered/html/paragraph/141` | L598–600 | 上游 U04 |
| 115 | 33 | `markdown-rendered/html/paragraph/15` | L48–49 | 原文措辞适用于本地语境 |
| 116 | 33 | `markdown-rendered/html/paragraph/16` | L50 | 原文措辞适用于本地语境 |
| 117 | 33 | `markdown-rendered/html/paragraph/18` | L54–55 | 原文措辞适用于本地语境 |
| 118 | 33 | `markdown-rendered/html/paragraph/19` | L57–59 | 原文措辞适用于本地语境 |
| 119 | 33 | `markdown-rendered/html/paragraph/2` | L10–11 | 原文措辞适用于本地语境 |
| 120 | 33 | `markdown-rendered/html/paragraph/2` | L11–13 | 原文措辞适用于本地语境 |
| 121 | 33 | `markdown-rendered/html/paragraph/20` | L60–61 | 原文措辞适用于本地语境 |
| 122 | 33 | `markdown-rendered/html/paragraph/21` | L62–64 | 原文措辞适用于本地语境 |
| 123 | 33 | `markdown-rendered/html/paragraph/22` | L65–67 | 原文措辞适用于本地语境 |
| 124 | 33 | `markdown-rendered/html/paragraph/24` | L71–72 | 原文措辞适用于本地语境 |
| 125 | 33 | `markdown-rendered/html/paragraph/25` | L74–77 | 原文措辞适用于本地语境 |
| 126 | 33 | `markdown-rendered/html/paragraph/26` | L83–85 | 原文措辞适用于本地语境 |
| 127 | 33 | `markdown-rendered/html/paragraph/28` | L89–90 | 原文措辞适用于本地语境 |
| 128 | 33 | `markdown-rendered/html/paragraph/28` | L90–91 | 原文措辞适用于本地语境 |
| 129 | 33 | `markdown-rendered/html/paragraph/29` | L93 | 原文措辞适用于本地语境 |
| 130 | 33 | `markdown-rendered/html/paragraph/29` | L94–96 | 原文措辞适用于本地语境 |
| 131 | 33 | `markdown-rendered/html/paragraph/30` | L102–103 | 原文措辞适用于本地语境 |
| 132 | 33 | `markdown-rendered/html/paragraph/31` | L105–108 | 原文措辞适用于本地语境 |
| 133 | 33 | `markdown-rendered/html/paragraph/32` | L111 | 原文措辞适用于本地语境 |
| 134 | 33 | `markdown-rendered/html/paragraph/32` | L111–112 | 原文措辞适用于本地语境 |
| 135 | 33 | `markdown-rendered/html/paragraph/33` | L114–115 | 原文措辞适用于本地语境 |
| 136 | 33 | `markdown-rendered/html/paragraph/33` | L115–117 | 原文措辞适用于本地语境 |
| 137 | 33 | `markdown-rendered/html/paragraph/37` | L125–128 | 原文措辞适用于本地语境 |
| 138 | 33 | `markdown-rendered/html/paragraph/38` | L130–132 | 原文措辞适用于本地语境 |
| 139 | 33 | `markdown-rendered/html/paragraph/39` | L134 | 原文措辞适用于本地语境 |
| 140 | 33 | `markdown-rendered/html/paragraph/4` | L17–19 | 原文措辞适用于本地语境 |
| 141 | 33 | `markdown-rendered/html/paragraph/40` | L140–141 | 原文措辞适用于本地语境 |
| 142 | 33 | `markdown-rendered/html/paragraph/41` | L143–144 | 原文措辞适用于本地语境 |
| 143 | 33 | `markdown-rendered/html/paragraph/43` | L148–150 | 原文措辞适用于本地语境 |
| 144 | 33 | `markdown-rendered/html/paragraph/45` | L154–156 | 原文措辞适用于本地语境 |
| 145 | 33 | `markdown-rendered/html/paragraph/46` | L159–161 | 原文措辞适用于本地语境 |
| 146 | 33 | `markdown-rendered/html/paragraph/48` | L165 | 原文措辞适用于本地语境 |
| 147 | 33 | `markdown-rendered/html/paragraph/49` | L167–168 | 原文措辞适用于本地语境 |
| 148 | 33 | `markdown-rendered/html/paragraph/5` | L20–21 | 原文措辞适用于本地语境 |
| 149 | 33 | `markdown-rendered/html/paragraph/5` | L21–23 | 原文措辞适用于本地语境 |
| 150 | 33 | `markdown-rendered/html/paragraph/50` | L170–171 | 原文措辞适用于本地语境 |
| 151 | 33 | `markdown-rendered/html/paragraph/50` | L171–172 | 原文措辞适用于本地语境 |
| 152 | 33 | `markdown-rendered/html/paragraph/51` | L175 | 原文措辞适用于本地语境 |
| 153 | 33 | `markdown-rendered/html/paragraph/51` | L175–176 | 原文措辞适用于本地语境 |
| 154 | 33 | `markdown-rendered/html/paragraph/52` | L178–179 | 原文措辞适用于本地语境 |
| 155 | 33 | `markdown-rendered/html/paragraph/54` | L183–184 | 原文措辞适用于本地语境 |
| 156 | 33 | `markdown-rendered/html/paragraph/56` | L189–190 | 原文措辞适用于本地语境 |
| 157 | 33 | `markdown-rendered/html/paragraph/56` | L190–191 | 原文措辞适用于本地语境 |
| 158 | 33 | `markdown-rendered/html/paragraph/57` | L193–194 | 原文措辞适用于本地语境 |
| 159 | 33 | `markdown-rendered/html/paragraph/57` | L195–196 | 原文措辞适用于本地语境 |
| 160 | 33 | `markdown-rendered/html/paragraph/58` | L198–199 | 原文措辞适用于本地语境 |
| 161 | 33 | `markdown-rendered/html/paragraph/6` | L25 | 原文措辞适用于本地语境 |
| 162 | 33 | `markdown-rendered/html/paragraph/6` | L25–26 | 原文措辞适用于本地语境 |
| 163 | 33 | `markdown-rendered/html/paragraph/60` | L203–204 | 原文措辞适用于本地语境 |
| 164 | 33 | `markdown-rendered/html/paragraph/61` | L210–211 | 原文措辞适用于本地语境 |
| 165 | 33 | `markdown-rendered/html/paragraph/62` | L217–219 | 上游 U04 |
| 166 | 33 | `markdown-rendered/html/paragraph/62` | L220–221 | 上游 U04 |
| 167 | 33 | `markdown-rendered/html/paragraph/64` | L225–226 | 原文措辞适用于本地语境 |
| 168 | 33 | `markdown-rendered/html/paragraph/64` | L227 | 原文措辞适用于本地语境 |
| 169 | 33 | `markdown-rendered/html/paragraph/66` | L231 | 原文措辞适用于本地语境 |
| 170 | 33 | `markdown-rendered/html/paragraph/67` | L232–233 | 原文措辞适用于本地语境 |
| 171 | 33 | `markdown-rendered/html/paragraph/68` | L234 | 原文措辞适用于本地语境 |
| 172 | 33 | `markdown-rendered/html/paragraph/7` | L27–28 | 原文措辞适用于本地语境 |
| 173 | 33 | `markdown-rendered/html/paragraph/70` | L239–240 | 原文措辞适用于本地语境 |
| 174 | 33 | `markdown-rendered/html/paragraph/71` | L246 | 原文措辞适用于本地语境 |
| 175 | 33 | `markdown-rendered/html/paragraph/72` | L253–254 | 原文措辞适用于本地语境 |
| 176 | 33 | `markdown-rendered/html/paragraph/74` | L262–263 | 原文措辞适用于本地语境 |
| 177 | 33 | `markdown-rendered/html/paragraph/74` | L263–266 | 原文措辞适用于本地语境 |
| 178 | 33 | `markdown-rendered/html/paragraph/77` | L272–273 | 原文措辞适用于本地语境 |
| 179 | 33 | `markdown-rendered/html/paragraph/78` | L279 | 原文措辞适用于本地语境 |
| 180 | 33 | `markdown-rendered/html/paragraph/8` | L30–32 | 原文措辞适用于本地语境 |
| 181 | 33 | `markdown-rendered/html/paragraph/80` | L287 | 原文措辞适用于本地语境 |
| 182 | 33 | `markdown-rendered/html/paragraph/80` | L287–288 | 原文措辞适用于本地语境 |
| 183 | 33 | `markdown-rendered/html/paragraph/82` | L293 | 原文措辞适用于本地语境 |
| 184 | 33 | `markdown-rendered/html/paragraph/82` | L293–294 | 原文措辞适用于本地语境 |
| 185 | 33 | `markdown-rendered/html/paragraph/84` | L298–300 | 原文措辞适用于本地语境 |
| 186 | 33 | `markdown-rendered/html/paragraph/85` | L302–305 | 原文措辞适用于本地语境 |
| 187 | 33 | `markdown-rendered/html/paragraph/86` | L307 | 上游 U03 |
| 188 | 33 | `markdown-rendered/html/paragraph/86` | L307–308 | 上游 U03 |
| 189 | 33 | `markdown-rendered/html/paragraph/86` | L308–310 | 上游 U03 |
| 190 | 33 | `markdown-rendered/html/paragraph/87` | L312–313 | 上游 U03 |
| 191 | 33 | `markdown-rendered/html/paragraph/89` | L321–323 | 原文措辞适用于本地语境 |
| 192 | 33 | `markdown-rendered/html/paragraph/91` | L328–330 | 原文措辞适用于本地语境 |
| 193 | 33 | `markdown-rendered/html/paragraph/92` | L331–332 | 原文措辞适用于本地语境 |
| 194 | 33 | `markdown-rendered/html/paragraph/94` | L336–337 | 原文措辞适用于本地语境 |
| 195 | 33 | `markdown-rendered/html/paragraph/95` | L339 | 原文措辞适用于本地语境 |
| 196 | 33 | `markdown-rendered/html/paragraph/96` | L340–343 | 原文措辞适用于本地语境 |
| 197 | 33 | `markdown-rendered/html/paragraph/97` | L345 | 原文措辞适用于本地语境 |
| 198 | 33 | `markdown-rendered/html/paragraph/97` | L346 | 原文措辞适用于本地语境 |
| 199 | 33 | `markdown-rendered/html/paragraph/98` | L350–351, L403–404 | 上游 U04 |
| 200 | 33 | `markdown-rendered/html/paragraph/98` | L352 | 上游 U04 |
| 201 | 33 | `markdown-rendered/html/paragraph/98` | L353, L404–405 | 上游 U04 |
| 202 | 33 | `markdown-rendered/html/paragraph/98` | L354–355 | 上游 U04 |
| 203 | 33 | `markdown-rendered/html/paragraph/99` | L368–369, L418–419 | 上游 U04 |
| 204 | 34 | `markdown-rendered/html/attribute/img/alt@6163` | L141 | 原文措辞适用于本地语境 |
| 205 | 34 | `markdown-rendered/html/attribute/img/alt@7497` | L166 | 原文措辞适用于本地语境 |
| 206 | 34 | `markdown-rendered/html/paragraph/1` | L5–7 | 原文措辞适用于本地语境 |
| 207 | 34 | `markdown-rendered/html/paragraph/10` | L39–40 | 原文措辞适用于本地语境 |
| 208 | 34 | `markdown-rendered/html/paragraph/11` | L41–43 | 原文措辞适用于本地语境 |
| 209 | 34 | `markdown-rendered/html/paragraph/12` | L45 | 原文措辞适用于本地语境 |
| 210 | 34 | `markdown-rendered/html/paragraph/14` | L49–51 | 原文措辞适用于本地语境 |
| 211 | 34 | `markdown-rendered/html/paragraph/15` | L53–54 | 原文措辞适用于本地语境 |
| 212 | 34 | `markdown-rendered/html/paragraph/16` | L60 | 原文措辞适用于本地语境 |
| 213 | 34 | `markdown-rendered/html/paragraph/2` | L9–12 | 原文措辞适用于本地语境 |
| 214 | 34 | `markdown-rendered/html/paragraph/22` | L76–77 | 原文措辞适用于本地语境 |
| 215 | 34 | `markdown-rendered/html/paragraph/23` | L79 | 原文措辞适用于本地语境 |
| 216 | 34 | `markdown-rendered/html/paragraph/24` | L81–83 | 原文措辞适用于本地语境 |
| 217 | 34 | `markdown-rendered/html/paragraph/25` | L84–85 | 原文措辞适用于本地语境 |
| 218 | 34 | `markdown-rendered/html/paragraph/27` | L90–91 | 上游 U05 |
| 219 | 34 | `markdown-rendered/html/paragraph/27` | L91–93 | 上游 U05 |
| 220 | 34 | `markdown-rendered/html/paragraph/28` | L94–95 | 上游 U05 |
| 221 | 34 | `markdown-rendered/html/paragraph/3` | L14–16 | 原文措辞适用于本地语境 |
| 222 | 34 | `markdown-rendered/html/paragraph/31` | L107–109 | 上游 U05 |
| 223 | 34 | `markdown-rendered/html/paragraph/33` | L121–122 | 原文措辞适用于本地语境 |
| 224 | 34 | `markdown-rendered/html/paragraph/34` | L124–126 | 原文措辞适用于本地语境 |
| 225 | 34 | `markdown-rendered/html/paragraph/36` | L132–133 | 原文措辞适用于本地语境 |
| 226 | 34 | `markdown-rendered/html/paragraph/36` | L133–134 | 原文措辞适用于本地语境 |
| 227 | 34 | `markdown-rendered/html/paragraph/37` | L136–138 | 原文措辞适用于本地语境 |
| 228 | 34 | `markdown-rendered/html/paragraph/39` | L146–148 | 原文措辞适用于本地语境 |
| 229 | 34 | `markdown-rendered/html/paragraph/4` | L18–19 | 原文措辞适用于本地语境 |
| 230 | 34 | `markdown-rendered/html/paragraph/40` | L150 | 原文措辞适用于本地语境 |
| 231 | 34 | `markdown-rendered/html/paragraph/41` | L152–155 | 原文措辞适用于本地语境 |
| 232 | 34 | `markdown-rendered/html/paragraph/42` | L157–158 | 原文措辞适用于本地语境 |
| 233 | 34 | `markdown-rendered/html/paragraph/46` | L163 | 原文措辞适用于本地语境 |
| 234 | 34 | `markdown-rendered/html/paragraph/5` | L21–22 | 原文措辞适用于本地语境 |
| 235 | 34 | `markdown-rendered/html/paragraph/7` | L26–27 | 原文措辞适用于本地语境 |
| 236 | 34 | `markdown-rendered/html/paragraph/7` | L27–30 | 原文措辞适用于本地语境 |
| 237 | 34 | `markdown-rendered/html/paragraph/8` | L34–35 | 原文措辞适用于本地语境 |
| 238 | 34 | `markdown-rendered/html/paragraph/9` | L37–38 | 原文措辞适用于本地语境 |
| 239 | 35 | `markdown-rendered/html/paragraph/1` | L5–6 | 原文措辞适用于本地语境 |
| 240 | 35 | `markdown-rendered/html/paragraph/1` | L6–8 | 原文措辞适用于本地语境 |
| 241 | 35 | `markdown-rendered/html/paragraph/10` | L37 | 原文措辞适用于本地语境 |
| 242 | 35 | `markdown-rendered/html/paragraph/11` | L39 | 原文措辞适用于本地语境 |
| 243 | 35 | `markdown-rendered/html/paragraph/12` | L46 | 上游 U06 |
| 244 | 35 | `markdown-rendered/html/paragraph/13` | L48–50 | 上游 U06 |
| 245 | 35 | `markdown-rendered/html/paragraph/14` | L57 | 上游 U06 |
| 246 | 35 | `markdown-rendered/html/paragraph/15` | L65–66 | 上游 U06 |
| 247 | 35 | `markdown-rendered/html/paragraph/16` | L68 | 上游 U06 |
| 248 | 35 | `markdown-rendered/html/paragraph/16` | L69–70 | 上游 U06 |
| 249 | 35 | `markdown-rendered/html/paragraph/17` | L76 | 上游 U06 |
| 250 | 35 | `markdown-rendered/html/paragraph/17` | L77 | 上游 U06 |
| 251 | 35 | `markdown-rendered/html/paragraph/17` | L78–79 | 上游 U06 |
| 252 | 35 | `markdown-rendered/html/paragraph/2` | L10–11 | 原文措辞适用于本地语境 |
| 253 | 35 | `markdown-rendered/html/paragraph/2` | L11–12 | 原文措辞适用于本地语境 |
| 254 | 35 | `markdown-rendered/html/paragraph/2` | L12–14 | 原文措辞适用于本地语境 |
| 255 | 35 | `markdown-rendered/html/paragraph/4` | L18–19 | 原文措辞适用于本地语境 |
| 256 | 35 | `markdown-rendered/html/paragraph/5` | L20–21 | 原文措辞适用于本地语境 |
| 257 | 35 | `markdown-rendered/html/paragraph/7` | L25 | 原文措辞适用于本地语境 |
| 258 | 35 | `markdown-rendered/html/paragraph/8` | L27–28 | 原文措辞适用于本地语境 |
| 259 | 35 | `markdown-rendered/html/paragraph/9` | L30–31 | 原文措辞适用于本地语境 |
| 260 | 36 | `markdown-rendered/html/paragraph/1` | L5–7 | 原文措辞适用于本地语境 |
| 261 | 36 | `markdown-rendered/html/paragraph/10` | L30–31 | 原文措辞适用于本地语境 |
| 262 | 36 | `markdown-rendered/html/paragraph/11` | L33–34 | 原文措辞适用于本地语境 |
| 263 | 36 | `markdown-rendered/html/paragraph/12` | L36–37 | 原文措辞适用于本地语境 |
| 264 | 36 | `markdown-rendered/html/paragraph/12` | L37–39 | 原文措辞适用于本地语境 |
| 265 | 36 | `markdown-rendered/html/paragraph/13` | L41–42 | 原文措辞适用于本地语境 |
| 266 | 36 | `markdown-rendered/html/paragraph/14` | L44–46 | 原文措辞适用于本地语境 |
| 267 | 36 | `markdown-rendered/html/paragraph/15` | L48–49 | 原文措辞适用于本地语境 |
| 268 | 36 | `markdown-rendered/html/paragraph/16` | L51–52 | 原文措辞适用于本地语境 |
| 269 | 36 | `markdown-rendered/html/paragraph/17` | L54–55 | 原文措辞适用于本地语境 |
| 270 | 36 | `markdown-rendered/html/paragraph/17` | L55–57 | 原文措辞适用于本地语境 |
| 271 | 36 | `markdown-rendered/html/paragraph/18` | L59–60, L75–76 | 原文措辞适用于本地语境 |
| 272 | 36 | `markdown-rendered/html/paragraph/19` | L62–64 | 原文措辞适用于本地语境 |
| 273 | 36 | `markdown-rendered/html/paragraph/2` | L9–10 | 原文措辞适用于本地语境 |
| 274 | 36 | `markdown-rendered/html/paragraph/20` | L66 | 原文措辞适用于本地语境 |
| 275 | 36 | `markdown-rendered/html/paragraph/21` | L68–70 | 原文措辞适用于本地语境 |
| 276 | 36 | `markdown-rendered/html/paragraph/22` | L72–73 | 原文措辞适用于本地语境 |
| 277 | 36 | `markdown-rendered/html/paragraph/23` | L59–60, L75–76 | 原文措辞适用于本地语境 |
| 278 | 36 | `markdown-rendered/html/paragraph/24` | L78 | 原文措辞适用于本地语境 |
| 279 | 36 | `markdown-rendered/html/paragraph/25` | L80–82 | 原文措辞适用于本地语境 |
| 280 | 36 | `markdown-rendered/html/paragraph/27` | L86–87 | 原文措辞适用于本地语境 |
| 281 | 36 | `markdown-rendered/html/paragraph/27` | L88–90 | 原文措辞适用于本地语境 |
| 282 | 36 | `markdown-rendered/html/paragraph/28` | L92 | 上游 U07 |
| 283 | 36 | `markdown-rendered/html/paragraph/28` | L93–95 | 上游 U07 |
| 284 | 36 | `markdown-rendered/html/paragraph/30` | L99–101 | 原文措辞适用于本地语境 |
| 285 | 36 | `markdown-rendered/html/paragraph/31` | L103–104 | 原文措辞适用于本地语境 |
| 286 | 36 | `markdown-rendered/html/paragraph/33` | L113–114 | 上游 U07 |
| 287 | 36 | `markdown-rendered/html/paragraph/33` | L115–118 | 上游 U07 |
| 288 | 36 | `markdown-rendered/html/paragraph/34` | L124–126 | 原文措辞适用于本地语境 |
| 289 | 36 | `markdown-rendered/html/paragraph/36` | L130–132 | 原文措辞适用于本地语境 |
| 290 | 36 | `markdown-rendered/html/paragraph/37` | L134 | 上游 U07 |
| 291 | 36 | `markdown-rendered/html/paragraph/37` | L134–136 | 上游 U07 |
| 292 | 36 | `markdown-rendered/html/paragraph/37` | L136–138 | 上游 U07 |
| 293 | 36 | `markdown-rendered/html/paragraph/38` | L140–141 | 上游 U07 |
| 294 | 36 | `markdown-rendered/html/paragraph/38` | L141–142 | 上游 U07 |
| 295 | 36 | `markdown-rendered/html/paragraph/4` | L14–15 | 原文措辞适用于本地语境 |
| 296 | 36 | `markdown-rendered/html/paragraph/40` | L151–153 | 原文措辞适用于本地语境 |
| 297 | 36 | `markdown-rendered/html/paragraph/42` | L157–159 | 原文措辞适用于本地语境 |
| 298 | 36 | `markdown-rendered/html/paragraph/43` | L161–162 | 原文措辞适用于本地语境 |
| 299 | 36 | `markdown-rendered/html/paragraph/44` | L164–165 | 上游 U08 |
| 300 | 36 | `markdown-rendered/html/paragraph/45` | L166 | 上游 U08 |
| 301 | 36 | `markdown-rendered/html/paragraph/45` | L166–167 | 上游 U08 |
| 302 | 36 | `markdown-rendered/html/paragraph/46` | L168–169 | 上游 U08 |
| 303 | 36 | `markdown-rendered/html/paragraph/47` | L170–171 | 上游 U08 |
| 304 | 36 | `markdown-rendered/html/paragraph/48` | L172–173 | 上游 U08 |
| 305 | 36 | `markdown-rendered/html/paragraph/49` | L175–177 | 上游 U02 |
| 306 | 36 | `markdown-rendered/html/paragraph/5` | L16–17 | 原文措辞适用于本地语境 |
| 307 | 36 | `markdown-rendered/html/paragraph/50` | L180 | 原文措辞适用于本地语境 |
| 308 | 36 | `markdown-rendered/html/paragraph/51` | L182 | 原文措辞适用于本地语境 |
| 309 | 36 | `markdown-rendered/html/paragraph/52` | L188–190 | 原文措辞适用于本地语境 |
| 310 | 36 | `markdown-rendered/html/paragraph/54` | L194–195 | 原文措辞适用于本地语境 |
| 311 | 36 | `markdown-rendered/html/paragraph/55` | L197–198 | 上游 U08 |
| 312 | 36 | `markdown-rendered/html/paragraph/55` | L198–199 | 上游 U08 |
| 313 | 36 | `markdown-rendered/html/paragraph/56` | L201–204 | 上游 U08 |
| 314 | 36 | `markdown-rendered/html/paragraph/57` | L206–207 | 原文措辞适用于本地语境 |
| 315 | 36 | `markdown-rendered/html/paragraph/61` | L215–217 | 原文措辞适用于本地语境 |
| 316 | 36 | `markdown-rendered/html/paragraph/63` | L221 | 上游 U08 |
| 317 | 36 | `markdown-rendered/html/paragraph/63` | L221–222 | 上游 U08 |
| 318 | 36 | `markdown-rendered/html/paragraph/64` | L224–227 | 上游 U08 |
| 319 | 36 | `markdown-rendered/html/paragraph/65` | L230–231 | 原文措辞适用于本地语境 |
| 320 | 36 | `markdown-rendered/html/paragraph/69` | L239–241 | 原文措辞适用于本地语境 |
| 321 | 36 | `markdown-rendered/html/paragraph/7` | L21–22 | 原文措辞适用于本地语境 |
| 322 | 36 | `markdown-rendered/html/paragraph/71` | L245–246 | 原文措辞适用于本地语境 |
| 323 | 36 | `markdown-rendered/html/paragraph/72` | L248–249 | 原文措辞适用于本地语境 |
| 324 | 36 | `markdown-rendered/html/paragraph/72` | L249–250 | 原文措辞适用于本地语境 |
| 325 | 36 | `markdown-rendered/html/paragraph/73` | L252–255 | 原文措辞适用于本地语境 |
| 326 | 36 | `markdown-rendered/html/paragraph/74` | L258–260 | 原文措辞适用于本地语境 |
| 327 | 36 | `markdown-rendered/html/paragraph/75` | L262–263 | 原文措辞适用于本地语境 |
| 328 | 36 | `markdown-rendered/html/paragraph/76` | L265–267 | 原文措辞适用于本地语境 |
| 329 | 36 | `markdown-rendered/html/paragraph/77` | L269–270 | 上游 U02 |
| 330 | 36 | `markdown-rendered/html/paragraph/78` | L276–279 | 上游 U02 |
| 331 | 36 | `markdown-rendered/html/paragraph/79` | L282–284 | 上游 U02 |
| 332 | 36 | `markdown-rendered/html/paragraph/8` | L24–25 | 原文措辞适用于本地语境 |
| 333 | 36 | `markdown-rendered/html/paragraph/80` | L286–287 | 原文措辞适用于本地语境 |
| 334 | 36 | `markdown-rendered/html/paragraph/81` | L289–290 | 原文措辞适用于本地语境 |
| 335 | 36 | `markdown-rendered/html/paragraph/9` | L27 | 原文措辞适用于本地语境 |
| 336 | 37 | `markdown-rendered/html/attribute/img/alt@1296` | L29 | 原文措辞适用于本地语境 |
| 337 | 37 | `markdown-rendered/html/paragraph/1` | L5–8 | 原文措辞适用于本地语境 |
| 338 | 37 | `markdown-rendered/html/paragraph/15` | L48–50, L86–87 | 原文措辞适用于本地语境 |
| 339 | 37 | `markdown-rendered/html/paragraph/18` | L56–57 | 原文措辞适用于本地语境 |
| 340 | 37 | `markdown-rendered/html/paragraph/2` | L10–12 | 原文措辞适用于本地语境 |
| 341 | 37 | `markdown-rendered/html/paragraph/21` | L63–64 | 原文措辞适用于本地语境 |
| 342 | 37 | `markdown-rendered/html/paragraph/24` | L69–70, L183 | 上游 U08 |
| 343 | 37 | `markdown-rendered/html/paragraph/24` | L70–71, L183–184 | 上游 U08 |
| 344 | 37 | `markdown-rendered/html/paragraph/27` | L76–78, L148–149 | 原文措辞适用于本地语境 |
| 345 | 37 | `markdown-rendered/html/paragraph/29` | L48–50, L86–87 | 原文措辞适用于本地语境 |
| 346 | 37 | `markdown-rendered/html/paragraph/3` | L15 | 原文措辞适用于本地语境 |
| 347 | 37 | `markdown-rendered/html/paragraph/30` | L89 | 原文措辞适用于本地语境 |
| 348 | 37 | `markdown-rendered/html/paragraph/36` | L102 | 原文措辞适用于本地语境 |
| 349 | 37 | `markdown-rendered/html/paragraph/36` | L102–103 | 原文措辞适用于本地语境 |
| 350 | 37 | `markdown-rendered/html/paragraph/36` | L103–104 | 原文措辞适用于本地语境 |
| 351 | 37 | `markdown-rendered/html/paragraph/37` | L106–107 | 原文措辞适用于本地语境 |
| 352 | 37 | `markdown-rendered/html/paragraph/38` | L109–111 | 上游 U09 |
| 353 | 37 | `markdown-rendered/html/paragraph/39` | L113–114 | 上游 U09 |
| 354 | 37 | `markdown-rendered/html/paragraph/43` | L122–123 | 上游 U09 |
| 355 | 37 | `markdown-rendered/html/paragraph/44` | L126–127 | 上游 U09 |
| 356 | 37 | `markdown-rendered/html/paragraph/45` | L129–130 | 上游 U09 |
| 357 | 37 | `markdown-rendered/html/paragraph/47` | L135–137 | 原文措辞适用于本地语境 |
| 358 | 37 | `markdown-rendered/html/paragraph/48` | L139–141 | 原文措辞适用于本地语境 |
| 359 | 37 | `markdown-rendered/html/paragraph/5` | L19–20 | 原文措辞适用于本地语境 |
| 360 | 37 | `markdown-rendered/html/paragraph/50` | L76–78, L148–149 | 原文措辞适用于本地语境 |
| 361 | 37 | `markdown-rendered/html/paragraph/52` | L157–158 | 原文措辞适用于本地语境 |
| 362 | 37 | `markdown-rendered/html/paragraph/54` | L163 | 上游 U08 |
| 363 | 37 | `markdown-rendered/html/paragraph/56` | L172–174 | 上游 U08 |
| 364 | 37 | `markdown-rendered/html/paragraph/57` | L176–178 | 原文措辞适用于本地语境 |
| 365 | 37 | `markdown-rendered/html/paragraph/59` | L69–70, L183 | 上游 U08 |
| 366 | 37 | `markdown-rendered/html/paragraph/59` | L70–71, L183–184 | 上游 U08 |
| 367 | 37 | `markdown-rendered/html/paragraph/6` | L21–23 | 原文措辞适用于本地语境 |
| 368 | 37 | `markdown-rendered/html/paragraph/61` | L192–194 | 上游 U08 |
| 369 | 37 | `markdown-rendered/html/paragraph/63` | L199 | 原文措辞适用于本地语境 |
| 370 | 37 | `markdown-rendered/html/paragraph/63` | L56–57, L199–201 | 原文措辞适用于本地语境 |
| 371 | 37 | `markdown-rendered/html/paragraph/66` | L207–208 | 原文措辞适用于本地语境 |
| 372 | 37 | `markdown-rendered/html/paragraph/67` | L210–212 | 原文措辞适用于本地语境 |
| 373 | 37 | `markdown-rendered/html/paragraph/68` | L214–217 | 上游 U02 |
| 374 | 37 | `markdown-rendered/html/paragraph/68` | L217–219 | 上游 U02 |
| 375 | 37 | `markdown-rendered/html/paragraph/69` | L221–223 | 上游 U02, U10 |
| 376 | 37 | `markdown-rendered/html/paragraph/7` | L25–26 | 原文措辞适用于本地语境 |
| 377 | 37 | `markdown-rendered/html/paragraph/70` | L229–231 | 原文措辞适用于本地语境 |
| 378 | 37 | `markdown-rendered/html/paragraph/8` | L32–33 | 原文措辞适用于本地语境 |
| 379 | 38 | `markdown-rendered/html/heading/10` | L56 | 上游 U11 |
| 380 | 38 | `markdown-rendered/html/heading/17` | L104 | 上游 U16 |
| 381 | 38 | `markdown-rendered/html/paragraph/11` | L58–60 | 上游 U11 |
| 382 | 38 | `markdown-rendered/html/paragraph/11` | L60–64 | 上游 U11 |
| 383 | 38 | `markdown-rendered/html/paragraph/13` | L68–72 | 上游 U11 |
| 384 | 38 | `markdown-rendered/html/paragraph/13` | L72–76 | 上游 U11 |
| 385 | 38 | `markdown-rendered/html/paragraph/14` | L78–80 | 上游 U11 |
| 386 | 38 | `markdown-rendered/html/paragraph/14` | L81–85 | 上游 U11 |
| 387 | 38 | `markdown-rendered/html/paragraph/16` | L91–94 | 上游 U11 |
| 388 | 38 | `markdown-rendered/html/paragraph/18` | L106–107 | 上游 U16 |
| 389 | 38 | `markdown-rendered/html/paragraph/18` | L108 | 上游 U16 |
| 390 | 38 | `markdown-rendered/html/paragraph/2` | L8–11 | 原文措辞适用于本地语境 |
| 391 | 38 | `markdown-rendered/html/paragraph/4` | L15–18 | 原文措辞适用于本地语境 |
| 392 | 38 | `markdown-rendered/html/paragraph/4` | L18–19 | 原文措辞适用于本地语境 |
| 393 | 38 | `markdown-rendered/html/paragraph/4` | L19–20 | 原文措辞适用于本地语境 |
| 394 | 38 | `markdown-rendered/html/paragraph/5` | L22–23 | 原文措辞适用于本地语境 |
| 395 | 38 | `markdown-rendered/html/paragraph/5` | L23–26 | 原文措辞适用于本地语境 |
| 396 | 38 | `markdown-rendered/html/paragraph/5` | L26–27 | 原文措辞适用于本地语境 |
| 397 | 38 | `markdown-rendered/html/paragraph/6` | L29–30 | 原文措辞适用于本地语境 |
| 398 | 38 | `markdown-rendered/html/paragraph/6` | L30–31 | 原文措辞适用于本地语境 |
| 399 | 38 | `markdown-rendered/html/paragraph/8` | L35–38 | 原文措辞适用于本地语境 |
| 400 | 38 | `markdown-rendered/html/paragraph/8` | L38–40 | 原文措辞适用于本地语境 |
| 401 | 38 | `markdown-rendered/html/paragraph/8` | L40–41 | 原文措辞适用于本地语境 |
| 402 | 38 | `markdown-rendered/html/paragraph/8` | L42–43 | 原文措辞适用于本地语境 |
| 403 | 38 | `markdown-rendered/html/paragraph/8` | L43–44 | 原文措辞适用于本地语境 |
| 404 | 38 | `markdown-rendered/html/paragraph/9` | L46–47 | 原文措辞适用于本地语境 |
| 405 | 38 | `markdown-rendered/html/paragraph/9` | L47–52 | 原文措辞适用于本地语境 |
| 406 | 39 | `markdown-rendered/html/paragraph/10` | L43–45 | 原文措辞适用于本地语境 |
| 407 | 39 | `markdown-rendered/html/paragraph/13` | L51–53 | 原文措辞适用于本地语境 |
| 408 | 39 | `markdown-rendered/html/paragraph/14` | L55 | 原文措辞适用于本地语境 |
| 409 | 39 | `markdown-rendered/html/paragraph/16` | L59 | 原文措辞适用于本地语境 |
| 410 | 39 | `markdown-rendered/html/paragraph/19` | L64–65 | 原文措辞适用于本地语境 |
| 411 | 39 | `markdown-rendered/html/paragraph/2` | L9–11 | 原文措辞适用于本地语境 |
| 412 | 39 | `markdown-rendered/html/paragraph/21` | L69 | 原文措辞适用于本地语境 |
| 413 | 39 | `markdown-rendered/html/paragraph/22` | L71–72 | 原文措辞适用于本地语境 |
| 414 | 39 | `markdown-rendered/html/paragraph/23` | L74 | 原文措辞适用于本地语境 |
| 415 | 39 | `markdown-rendered/html/paragraph/24` | L77–78 | 上游 U12 |
| 416 | 39 | `markdown-rendered/html/paragraph/25` | L81–82 | 原文措辞适用于本地语境 |
| 417 | 39 | `markdown-rendered/html/paragraph/26` | L84–87 | 原文措辞适用于本地语境 |
| 418 | 39 | `markdown-rendered/html/paragraph/27` | L91–92 | 原文措辞适用于本地语境 |
| 419 | 39 | `markdown-rendered/html/paragraph/29` | L96–98 | 原文措辞适用于本地语境 |
| 420 | 39 | `markdown-rendered/html/paragraph/31` | L102–105 | 上游 U17 |
| 421 | 39 | `markdown-rendered/html/paragraph/31` | L106–107 | 上游 U17 |
| 422 | 39 | `markdown-rendered/html/paragraph/32` | L109–111 | 上游 U12, U17 |
| 423 | 39 | `markdown-rendered/html/paragraph/33` | L113–114 | 原文措辞适用于本地语境 |
| 424 | 39 | `markdown-rendered/html/paragraph/35` | L118 | 原文措辞适用于本地语境 |
| 425 | 39 | `markdown-rendered/html/paragraph/37` | L122 | 原文措辞适用于本地语境 |
| 426 | 39 | `markdown-rendered/html/paragraph/38` | L123 | 原文措辞适用于本地语境 |
| 427 | 39 | `markdown-rendered/html/paragraph/39` | L124 | 原文措辞适用于本地语境 |
| 428 | 39 | `markdown-rendered/html/paragraph/43` | L131–132 | 原文措辞适用于本地语境 |
| 429 | 39 | `markdown-rendered/html/paragraph/44` | L134–135 | 原文措辞适用于本地语境 |
| 430 | 39 | `markdown-rendered/html/paragraph/46` | L139 | 原文措辞适用于本地语境 |
| 431 | 39 | `markdown-rendered/html/paragraph/46` | L139–140 | 原文措辞适用于本地语境 |
| 432 | 39 | `markdown-rendered/html/paragraph/47` | L142 | 原文措辞适用于本地语境 |
| 433 | 39 | `markdown-rendered/html/paragraph/47` | L143–144 | 原文措辞适用于本地语境 |
| 434 | 39 | `markdown-rendered/html/paragraph/49` | L148–149 | 上游 U12 |
| 435 | 39 | `markdown-rendered/html/paragraph/50` | L152–154 | 上游 U12 |
| 436 | 39 | `markdown-rendered/html/paragraph/51` | L156–157 | 上游 U12 |
| 437 | 39 | `markdown-rendered/html/paragraph/52` | L160–161 | 原文措辞适用于本地语境 |
| 438 | 39 | `markdown-rendered/html/paragraph/54` | L166–169 | 原文措辞适用于本地语境 |
| 439 | 39 | `markdown-rendered/html/paragraph/55` | L171–175 | 原文措辞适用于本地语境 |
| 440 | 39 | `markdown-rendered/html/paragraph/56` | L181–182 | 原文措辞适用于本地语境 |
| 441 | 39 | `markdown-rendered/html/paragraph/56` | L183–184 | 原文措辞适用于本地语境 |
| 442 | 39 | `markdown-rendered/html/paragraph/56` | L185–188 | 原文措辞适用于本地语境 |
| 443 | 39 | `markdown-rendered/html/paragraph/57` | L190–192 | 原文措辞适用于本地语境 |
| 444 | 39 | `markdown-rendered/html/paragraph/57` | L192–193 | 原文措辞适用于本地语境 |
| 445 | 39 | `markdown-rendered/html/paragraph/6` | L19–20 | 原文措辞适用于本地语境 |
| 446 | 39 | `markdown-rendered/html/paragraph/7` | L22–25 | 原文措辞适用于本地语境 |
| 447 | 39 | `markdown-rendered/html/paragraph/8` | L31–34 | 原文措辞适用于本地语境 |
| 448 | 39 | `markdown-rendered/html/paragraph/9` | L38–41 | 原文措辞适用于本地语境 |
| 449 | 40 | `markdown-rendered/html/paragraph/1` | L6–7 | 原文措辞适用于本地语境 |
| 450 | 40 | `markdown-rendered/html/paragraph/1` | L7–8 | 原文措辞适用于本地语境 |
| 451 | 40 | `markdown-rendered/html/paragraph/12` | L44 | 原文措辞适用于本地语境 |
| 452 | 40 | `markdown-rendered/html/paragraph/12` | L45–46 | 原文措辞适用于本地语境 |
| 453 | 40 | `markdown-rendered/html/paragraph/13` | L48 | 原文措辞适用于本地语境 |
| 454 | 40 | `markdown-rendered/html/paragraph/14` | L51–53 | 原文措辞适用于本地语境 |
| 455 | 40 | `markdown-rendered/html/paragraph/15` | L56–57 | 原文措辞适用于本地语境 |
| 456 | 40 | `markdown-rendered/html/paragraph/15` | L57 | 原文措辞适用于本地语境 |
| 457 | 40 | `markdown-rendered/html/paragraph/15` | L58–59 | 原文措辞适用于本地语境 |
| 458 | 40 | `markdown-rendered/html/paragraph/16` | L61 | 原文措辞适用于本地语境 |
| 459 | 40 | `markdown-rendered/html/paragraph/17` | L64–66 | 原文措辞适用于本地语境 |
| 460 | 40 | `markdown-rendered/html/paragraph/17` | L66–67 | 原文措辞适用于本地语境 |
| 461 | 40 | `markdown-rendered/html/paragraph/18` | L70–71 | 原文措辞适用于本地语境 |
| 462 | 40 | `markdown-rendered/html/paragraph/24` | L86–87 | 原文措辞适用于本地语境 |
| 463 | 40 | `markdown-rendered/html/paragraph/25` | L89–90 | 原文措辞适用于本地语境 |
| 464 | 40 | `markdown-rendered/html/paragraph/28` | L97–98 | 原文措辞适用于本地语境 |
| 465 | 40 | `markdown-rendered/html/paragraph/28` | L98–99 | 原文措辞适用于本地语境 |
| 466 | 40 | `markdown-rendered/html/paragraph/28` | L99–100 | 原文措辞适用于本地语境 |
| 467 | 40 | `markdown-rendered/html/paragraph/3` | L13–15 | 原文措辞适用于本地语境 |
| 468 | 40 | `markdown-rendered/html/paragraph/3` | L16–17 | 原文措辞适用于本地语境 |
| 469 | 40 | `markdown-rendered/html/paragraph/30` | L108–109 | 原文措辞适用于本地语境 |
| 470 | 40 | `markdown-rendered/html/paragraph/32` | L113 | 原文措辞适用于本地语境 |
| 471 | 40 | `markdown-rendered/html/paragraph/33` | L116–120 | 原文措辞适用于本地语境 |
| 472 | 40 | `markdown-rendered/html/paragraph/34` | L123 | 原文措辞适用于本地语境 |
| 473 | 40 | `markdown-rendered/html/paragraph/36` | L128–129 | 原文措辞适用于本地语境 |
| 474 | 40 | `markdown-rendered/html/paragraph/36` | L129–130 | 原文措辞适用于本地语境 |
| 475 | 40 | `markdown-rendered/html/paragraph/36` | L130–131 | 原文措辞适用于本地语境 |
| 476 | 40 | `markdown-rendered/html/paragraph/37` | L133–135 | 原文措辞适用于本地语境 |
| 477 | 40 | `markdown-rendered/html/paragraph/38` | L137–138 | 原文措辞适用于本地语境 |
| 478 | 40 | `markdown-rendered/html/paragraph/38` | L138–139 | 原文措辞适用于本地语境 |
| 479 | 40 | `markdown-rendered/html/paragraph/39` | L142 | 原文措辞适用于本地语境 |
| 480 | 40 | `markdown-rendered/html/paragraph/39` | L143 | 原文措辞适用于本地语境 |
| 481 | 40 | `markdown-rendered/html/paragraph/4` | L19 | 原文措辞适用于本地语境 |
| 482 | 40 | `markdown-rendered/html/paragraph/48` | L163–165 | 原文措辞适用于本地语境 |
| 483 | 40 | `markdown-rendered/html/paragraph/48` | L166 | 原文措辞适用于本地语境 |
| 484 | 40 | `markdown-rendered/html/paragraph/5` | L21–22 | 原文措辞适用于本地语境 |
| 485 | 40 | `markdown-rendered/html/paragraph/55` | L182 | 原文措辞适用于本地语境 |
| 486 | 40 | `markdown-rendered/html/paragraph/55` | L183–185 | 原文措辞适用于本地语境 |
| 487 | 40 | `markdown-rendered/html/paragraph/6` | L24–25 | 原文措辞适用于本地语境 |
| 488 | 40 | `markdown-rendered/html/paragraph/6` | L25–26 | 原文措辞适用于本地语境 |
| 489 | 40 | `markdown-rendered/html/paragraph/6` | L27–29 | 原文措辞适用于本地语境 |
| 490 | 40 | `markdown-rendered/html/paragraph/8` | L33 | 原文措辞适用于本地语境 |
| 491 | 41 | `markdown-rendered/html/attribute/img/alt@1185` | L24–26, L29–31 | 原文措辞适用于本地语境 |
| 492 | 41 | `markdown-rendered/html/attribute/img/alt@867` | L24–26, L29–31 | 原文措辞适用于本地语境 |
| 493 | 41 | `markdown-rendered/html/paragraph/1` | L7 | 上游 U13 |
| 494 | 41 | `markdown-rendered/html/paragraph/11` | L44 | 上游 U13 |
| 495 | 41 | `markdown-rendered/html/paragraph/11` | L46–47 | 上游 U13 |
| 496 | 41 | `markdown-rendered/html/paragraph/12` | L48 | 上游 U13 |
| 497 | 41 | `markdown-rendered/html/paragraph/13` | L49–51 | 原文措辞适用于本地语境 |
| 498 | 41 | `markdown-rendered/html/paragraph/13` | L52–53 | 原文措辞适用于本地语境 |
| 499 | 41 | `markdown-rendered/html/paragraph/14` | L54 | 原文措辞适用于本地语境 |
| 500 | 41 | `markdown-rendered/html/paragraph/21` | L63 | 原文措辞适用于本地语境 |
| 501 | 41 | `markdown-rendered/html/paragraph/22` | L65–66 | 原文措辞适用于本地语境 |
| 502 | 41 | `markdown-rendered/html/paragraph/23` | L67–69 | 原文措辞适用于本地语境 |
| 503 | 41 | `markdown-rendered/html/paragraph/23` | L69–70 | 原文措辞适用于本地语境 |
| 504 | 41 | `markdown-rendered/html/paragraph/25` | L74 | 原文措辞适用于本地语境 |
| 505 | 41 | `markdown-rendered/html/paragraph/26` | L77–79 | 原文措辞适用于本地语境 |
| 506 | 41 | `markdown-rendered/html/paragraph/27` | L81–84 | 上游 U13 |
| 507 | 41 | `markdown-rendered/html/paragraph/28` | L86–88 | 上游 U13 |
| 508 | 41 | `markdown-rendered/html/paragraph/29` | L91–92 | 上游 U13 |
| 509 | 41 | `markdown-rendered/html/paragraph/29` | L92–93 | 上游 U13 |
| 510 | 41 | `markdown-rendered/html/paragraph/31` | L97–100 | 原文措辞适用于本地语境 |
| 511 | 41 | `markdown-rendered/html/paragraph/33` | L116–117 | 原文措辞适用于本地语境 |
| 512 | 41 | `markdown-rendered/html/paragraph/34` | L119–122 | 原文措辞适用于本地语境 |
| 513 | 41 | `markdown-rendered/html/paragraph/35` | L124 | 原文措辞适用于本地语境 |
| 514 | 41 | `markdown-rendered/html/paragraph/36` | L126 | 原文措辞适用于本地语境 |
| 515 | 41 | `markdown-rendered/html/paragraph/37` | L127–128 | 原文措辞适用于本地语境 |
| 516 | 41 | `markdown-rendered/html/paragraph/38` | L129–131 | 原文措辞适用于本地语境 |
| 517 | 41 | `markdown-rendered/html/paragraph/39` | L133–135 | 原文措辞适用于本地语境 |
| 518 | 41 | `markdown-rendered/html/paragraph/4` | L15–16 | 原文措辞适用于本地语境 |
| 519 | 41 | `markdown-rendered/html/paragraph/4` | L16–19 | 原文措辞适用于本地语境 |
| 520 | 41 | `markdown-rendered/html/paragraph/40` | L138–140 | 原文措辞适用于本地语境 |
| 521 | 41 | `markdown-rendered/html/paragraph/42` | L144 | 原文措辞适用于本地语境 |
| 522 | 41 | `markdown-rendered/html/paragraph/43` | L146 | 原文措辞适用于本地语境 |
| 523 | 41 | `markdown-rendered/html/paragraph/45` | L149 | 原文措辞适用于本地语境 |
| 524 | 41 | `markdown-rendered/html/paragraph/46` | L150–152 | 原文措辞适用于本地语境 |
| 525 | 41 | `markdown-rendered/html/paragraph/46` | L152–153 | 原文措辞适用于本地语境 |
| 526 | 41 | `markdown-rendered/html/paragraph/47` | L155 | 原文措辞适用于本地语境 |
| 527 | 41 | `markdown-rendered/html/paragraph/47` | L155–157 | 原文措辞适用于本地语境 |
| 528 | 41 | `markdown-rendered/html/paragraph/48` | L159–160 | 原文措辞适用于本地语境 |
| 529 | 41 | `markdown-rendered/html/paragraph/49` | L171–172 | 原文措辞适用于本地语境 |
| 530 | 41 | `markdown-rendered/html/paragraph/49` | L173 | 原文措辞适用于本地语境 |
| 531 | 41 | `markdown-rendered/html/paragraph/5` | L21–22 | 原文措辞适用于本地语境 |
| 532 | 41 | `markdown-rendered/html/paragraph/50` | L175–176 | 原文措辞适用于本地语境 |
| 533 | 41 | `markdown-rendered/html/paragraph/50` | L176–177 | 原文措辞适用于本地语境 |
| 534 | 41 | `markdown-rendered/html/paragraph/52` | L181–182 | 原文措辞适用于本地语境 |
| 535 | 41 | `markdown-rendered/html/paragraph/53` | L188–189 | 原文措辞适用于本地语境 |
| 536 | 41 | `markdown-rendered/html/paragraph/55` | L193–194 | 原文措辞适用于本地语境 |
| 537 | 41 | `markdown-rendered/html/paragraph/56` | L195–196 | 原文措辞适用于本地语境 |
| 538 | 41 | `markdown-rendered/html/paragraph/57` | L198 | 原文措辞适用于本地语境 |
| 539 | 41 | `markdown-rendered/html/paragraph/57` | L199 | 原文措辞适用于本地语境 |
| 540 | 41 | `markdown-rendered/html/paragraph/59` | L203–205 | 原文措辞适用于本地语境 |
| 541 | 41 | `markdown-rendered/html/paragraph/60` | L207 | 原文措辞适用于本地语境 |
| 542 | 41 | `markdown-rendered/html/paragraph/61` | L215–217 | 原文措辞适用于本地语境 |
| 543 | 41 | `markdown-rendered/html/paragraph/62` | L219–220 | 原文措辞适用于本地语境 |
| 544 | 41 | `markdown-rendered/html/paragraph/63` | L222–224 | 上游 U13 |
| 545 | 41 | `markdown-rendered/html/paragraph/64` | L230 | 上游 U13 |
| 546 | 41 | `markdown-rendered/html/paragraph/64` | L231 | 上游 U13 |
| 547 | 41 | `markdown-rendered/html/paragraph/65` | L237–239 | 原文措辞适用于本地语境 |
| 548 | 41 | `markdown-rendered/html/paragraph/65` | L241–242 | 原文措辞适用于本地语境 |
| 549 | 41 | `markdown-rendered/html/paragraph/69` | L254–255 | 原文措辞适用于本地语境 |
| 550 | 41 | `markdown-rendered/html/paragraph/70` | L256 | 原文措辞适用于本地语境 |
| 551 | 41 | `markdown-rendered/html/paragraph/72` | L260 | 原文措辞适用于本地语境 |
| 552 | 41 | `markdown-rendered/html/paragraph/73` | L261–262 | 原文措辞适用于本地语境 |
| 553 | 41 | `markdown-rendered/html/paragraph/78` | L270–271 | 原文措辞适用于本地语境 |
| 554 | 41 | `markdown-rendered/html/paragraph/79` | L275–276 | 原文措辞适用于本地语境 |
| 555 | 41 | `markdown-rendered/html/paragraph/8` | L39 | 上游 U13 |
| 556 | 41 | `markdown-rendered/html/paragraph/80` | L279–280 | 原文措辞适用于本地语境 |
| 557 | 41 | `markdown-rendered/html/paragraph/81` | L283–285 | 上游 U13 |
| 558 | 41 | `markdown-rendered/html/paragraph/82` | L289 | 原文措辞适用于本地语境 |
| 559 | 41 | `markdown-rendered/html/paragraph/83` | L293–295 | 原文措辞适用于本地语境 |
| 560 | 41 | `markdown-rendered/html/paragraph/84` | L298–299 | 原文措辞适用于本地语境 |
| 561 | 41 | `markdown-rendered/html/paragraph/85` | L302–303 | 原文措辞适用于本地语境 |
| 562 | 41 | `markdown-rendered/html/paragraph/86` | L306–307 | 原文措辞适用于本地语境 |
| 563 | 41 | `markdown-rendered/html/paragraph/86` | L307–308 | 原文措辞适用于本地语境 |
| 564 | 41 | `markdown-rendered/html/paragraph/87` | L311–312 | 原文措辞适用于本地语境 |
| 565 | 41 | `markdown-rendered/html/paragraph/88` | L315–316 | 原文措辞适用于本地语境 |
| 566 | 41 | `markdown-rendered/html/paragraph/89` | L320–322 | 原文措辞适用于本地语境 |
| 567 | 41 | `markdown-rendered/html/paragraph/9` | L41 | 上游 U13 |
| 568 | 41 | `markdown-rendered/html/paragraph/90` | L327–328 | 原文措辞适用于本地语境 |
| 569 | 41 | `markdown-rendered/html/paragraph/91` | L331–332 | 原文措辞适用于本地语境 |
| 570 | 41 | `markdown-rendered/html/paragraph/93` | L336–337 | 原文措辞适用于本地语境 |
| 571 | 41 | `markdown-rendered/html/paragraph/94` | L339–341 | 原文措辞适用于本地语境 |
| 572 | 42 | `markdown-rendered/html/attribute/img/alt@1999` | L20 | 原文措辞适用于本地语境 |
| 573 | 42 | `markdown-rendered/html/paragraph/1` | L6 | 原文措辞适用于本地语境 |
| 574 | 42 | `markdown-rendered/html/paragraph/10` | L26 | 原文措辞适用于本地语境 |
| 575 | 42 | `markdown-rendered/html/paragraph/10` | L26 | 原文措辞适用于本地语境 |
| 576 | 42 | `markdown-rendered/html/paragraph/11` | L28 | 原文措辞适用于本地语境 |
| 577 | 42 | `markdown-rendered/html/paragraph/11` | L28 | 原文措辞适用于本地语境 |
| 578 | 42 | `markdown-rendered/html/paragraph/13` | L32 | 原文措辞适用于本地语境 |
| 579 | 42 | `markdown-rendered/html/paragraph/13` | L32 | 原文措辞适用于本地语境 |
| 580 | 42 | `markdown-rendered/html/paragraph/14` | L34 | 原文措辞适用于本地语境 |
| 581 | 42 | `markdown-rendered/html/paragraph/16` | L38 | 上游 U14 |
| 582 | 42 | `markdown-rendered/html/paragraph/17` | L40 | 上游 U14 |
| 583 | 42 | `markdown-rendered/html/paragraph/17` | L40 | 上游 U14 |
| 584 | 42 | `markdown-rendered/html/paragraph/17` | L40 | 上游 U14 |
| 585 | 42 | `markdown-rendered/html/paragraph/18` | L42 | 上游 U14 |
| 586 | 42 | `markdown-rendered/html/paragraph/18` | L42 | 上游 U14 |
| 587 | 42 | `markdown-rendered/html/paragraph/19` | L44 | 上游 U14 |
| 588 | 42 | `markdown-rendered/html/paragraph/3` | L10 | 原文措辞适用于本地语境 |
| 589 | 42 | `markdown-rendered/html/paragraph/30` | L58 | 原文措辞适用于本地语境 |
| 590 | 42 | `markdown-rendered/html/paragraph/30` | L58 | 原文措辞适用于本地语境 |
| 591 | 42 | `markdown-rendered/html/paragraph/31` | L71 | 原文措辞适用于本地语境 |
| 592 | 42 | `markdown-rendered/html/paragraph/32` | L73 | 原文措辞适用于本地语境 |
| 593 | 42 | `markdown-rendered/html/paragraph/33` | L75 | 原文措辞适用于本地语境 |
| 594 | 42 | `markdown-rendered/html/paragraph/35` | L79 | 原文措辞适用于本地语境 |
| 595 | 42 | `markdown-rendered/html/paragraph/35` | L79 | 原文措辞适用于本地语境 |
| 596 | 42 | `markdown-rendered/html/paragraph/35` | L79 | 原文措辞适用于本地语境 |
| 597 | 42 | `markdown-rendered/html/paragraph/35` | L79 | 原文措辞适用于本地语境 |
| 598 | 42 | `markdown-rendered/html/paragraph/36` | L81 | 原文措辞适用于本地语境 |
| 599 | 42 | `markdown-rendered/html/paragraph/38` | L83 | 原文措辞适用于本地语境 |
| 600 | 42 | `markdown-rendered/html/paragraph/39` | L84 | 原文措辞适用于本地语境 |
| 601 | 42 | `markdown-rendered/html/paragraph/4` | L12 | 原文措辞适用于本地语境 |
| 602 | 42 | `markdown-rendered/html/paragraph/4` | L12 | 原文措辞适用于本地语境 |
| 603 | 42 | `markdown-rendered/html/paragraph/5` | L14 | 原文措辞适用于本地语境 |
| 604 | 42 | `markdown-rendered/html/paragraph/6` | L16 | 原文措辞适用于本地语境 |
| 605 | 42 | `markdown-rendered/html/paragraph/6` | L16 | 原文措辞适用于本地语境 |
| 606 | 42 | `markdown-rendered/html/paragraph/7` | L18 | 原文措辞适用于本地语境 |
| 607 | 42 | `markdown-rendered/html/paragraph/7` | L18 | 原文措辞适用于本地语境 |
| 608 | 42 | `markdown-rendered/html/paragraph/9` | L24 | 原文措辞适用于本地语境 |
| 609 | 42 | `markdown-rendered/html/paragraph/9` | L24 | 原文措辞适用于本地语境 |
| 610 | 42 | `markdown-rendered/html/paragraph/9` | L24 | 原文措辞适用于本地语境 |
| 611 | 43 | `markdown-rendered/html/paragraph/10` | L30 | 原文措辞适用于本地语境 |
| 612 | 43 | `markdown-rendered/html/paragraph/15` | L38–39 | 原文措辞适用于本地语境 |
| 613 | 43 | `markdown-rendered/html/paragraph/15` | L39–40 | 原文措辞适用于本地语境 |
| 614 | 43 | `markdown-rendered/html/paragraph/15` | L40–44 | 原文措辞适用于本地语境 |
| 615 | 43 | `markdown-rendered/html/paragraph/17` | L48–50 | 原文措辞适用于本地语境 |
| 616 | 43 | `markdown-rendered/html/paragraph/23` | L61–62 | 原文措辞适用于本地语境 |
| 617 | 43 | `markdown-rendered/html/paragraph/23` | L63–67 | 原文措辞适用于本地语境 |
| 618 | 43 | `markdown-rendered/html/paragraph/26` | L73–74 | 原文措辞适用于本地语境 |
| 619 | 43 | `markdown-rendered/html/paragraph/26` | L74–75 | 原文措辞适用于本地语境 |
| 620 | 43 | `markdown-rendered/html/paragraph/30` | L83–85 | 上游 U15 |
| 621 | 43 | `markdown-rendered/html/paragraph/32` | L89 | 原文措辞适用于本地语境 |
| 622 | 43 | `markdown-rendered/html/paragraph/32` | L89–90 | 原文措辞适用于本地语境 |
| 623 | 43 | `markdown-rendered/html/paragraph/4` | L13–16 | 原文措辞适用于本地语境 |
| 624 | 43 | `markdown-rendered/html/paragraph/4` | L16–17 | 原文措辞适用于本地语境 |
| 625 | 43 | `markdown-rendered/html/paragraph/6` | L21–22 | 原文措辞适用于本地语境 |
| 626 | 43 | `markdown-rendered/html/paragraph/6` | L22–23 | 原文措辞适用于本地语境 |
| 627 | 44 | `markdown-rendered/html/paragraph/10` | L38–41 | 原文措辞适用于本地语境 |
| 628 | 44 | `markdown-rendered/html/paragraph/11` | L44–45 | 原文措辞适用于本地语境 |
| 629 | 44 | `markdown-rendered/html/paragraph/12` | L47–48 | 原文措辞适用于本地语境 |
| 630 | 44 | `markdown-rendered/html/paragraph/14` | L52 | 原文措辞适用于本地语境 |
| 631 | 44 | `markdown-rendered/html/paragraph/15` | L54–57 | 原文措辞适用于本地语境 |
| 632 | 44 | `markdown-rendered/html/paragraph/16` | L60–62 | 原文措辞适用于本地语境 |
| 633 | 44 | `markdown-rendered/html/paragraph/16` | L63–64 | 原文措辞适用于本地语境 |
| 634 | 44 | `markdown-rendered/html/paragraph/17` | L66–68 | 原文措辞适用于本地语境 |
| 635 | 44 | `markdown-rendered/html/paragraph/19` | L76 | 上游 U16 |
| 636 | 44 | `markdown-rendered/html/paragraph/19` | L77 | 上游 U16 |
| 637 | 44 | `markdown-rendered/html/paragraph/2` | L9–10 | 原文措辞适用于本地语境 |
| 638 | 44 | `markdown-rendered/html/paragraph/20` | L80–82 | 上游 U16 |
| 639 | 44 | `markdown-rendered/html/paragraph/20` | L83–84 | 上游 U16 |
| 640 | 44 | `markdown-rendered/html/paragraph/20` | L84–85 | 上游 U16 |
| 641 | 44 | `markdown-rendered/html/paragraph/20` | L86–87 | 原文措辞适用于本地语境 |
| 642 | 44 | `markdown-rendered/html/paragraph/21` | L89 | 原文措辞适用于本地语境 |
| 643 | 44 | `markdown-rendered/html/paragraph/21` | L90 | 原文措辞适用于本地语境 |
| 644 | 44 | `markdown-rendered/html/paragraph/21` | L91–92 | 原文措辞适用于本地语境 |
| 645 | 44 | `markdown-rendered/html/paragraph/21` | L92–93 | 原文措辞适用于本地语境 |
| 646 | 44 | `markdown-rendered/html/paragraph/22` | L95–97 | 原文措辞适用于本地语境 |
| 647 | 44 | `markdown-rendered/html/paragraph/22` | L97–99 | 原文措辞适用于本地语境 |
| 648 | 44 | `markdown-rendered/html/paragraph/24` | L103–104 | 上游 U16 |
| 649 | 44 | `markdown-rendered/html/paragraph/25` | L109–112 | 上游 U16 |
| 650 | 44 | `markdown-rendered/html/paragraph/31` | L120 | 上游 U16 |
| 651 | 44 | `markdown-rendered/html/paragraph/35` | L127–128 | 上游 U16 |
| 652 | 44 | `markdown-rendered/html/paragraph/36` | L130–133 | 上游 U16 |
| 653 | 44 | `markdown-rendered/html/paragraph/37` | L135–137 | 原文措辞适用于本地语境 |
| 654 | 44 | `markdown-rendered/html/paragraph/4` | L14–15 | 原文措辞适用于本地语境 |
| 655 | 44 | `markdown-rendered/html/paragraph/44` | L148–150 | 上游 U16 |
| 656 | 44 | `markdown-rendered/html/paragraph/44` | L150–151 | 上游 U16 |
| 657 | 44 | `markdown-rendered/html/paragraph/45` | L154–155 | 上游 U16 |
| 658 | 44 | `markdown-rendered/html/paragraph/47` | L159–160 | 原文措辞适用于本地语境 |
| 659 | 44 | `markdown-rendered/html/paragraph/47` | L161–162 | 原文措辞适用于本地语境 |
| 660 | 44 | `markdown-rendered/html/paragraph/5` | L18–21 | 原文措辞适用于本地语境 |
| 661 | 44 | `markdown-rendered/html/paragraph/50` | L168–169 | 上游 U16 |
| 662 | 44 | `markdown-rendered/html/paragraph/51` | L171 | 上游 U16 |
| 663 | 44 | `markdown-rendered/html/paragraph/52` | L173 | 上游 U16 |
| 664 | 44 | `markdown-rendered/html/paragraph/53` | L175 | 上游 U16 |
| 665 | 44 | `markdown-rendered/html/paragraph/53` | L175–176 | 上游 U16 |
| 666 | 44 | `markdown-rendered/html/paragraph/54` | L178–180 | 上游 U16 |
| 667 | 44 | `markdown-rendered/html/paragraph/55` | L182–185 | 上游 U16 |
| 668 | 44 | `markdown-rendered/html/paragraph/56` | L187–190 | 原文措辞适用于本地语境 |
| 669 | 44 | `markdown-rendered/html/paragraph/57` | L192 | 原文措辞适用于本地语境 |
| 670 | 44 | `markdown-rendered/html/paragraph/57` | L192–196 | 原文措辞适用于本地语境 |
| 671 | 44 | `markdown-rendered/html/paragraph/59` | L200–202 | 原文措辞适用于本地语境 |
| 672 | 44 | `markdown-rendered/html/paragraph/6` | L23–24 | 原文措辞适用于本地语境 |
| 673 | 44 | `markdown-rendered/html/paragraph/61` | L207–208 | 原文措辞适用于本地语境 |
| 674 | 44 | `markdown-rendered/html/paragraph/7` | L26–28 | 原文措辞适用于本地语境 |
| 675 | 44 | `markdown-rendered/html/paragraph/8` | L30–31 | 原文措辞适用于本地语境 |
| 676 | 44 | `markdown-rendered/html/paragraph/9` | L33–34 | 原文措辞适用于本地语境 |
| 677 | 44 | `markdown-rendered/html/paragraph/9` | L35–36 | 原文措辞适用于本地语境 |
| 678 | 45 | `markdown-rendered/html/paragraph/11` | L34–35 | 原文措辞适用于本地语境 |
| 679 | 45 | `markdown-rendered/html/paragraph/12` | L37–38 | 原文措辞适用于本地语境 |
| 680 | 45 | `markdown-rendered/html/paragraph/14` | L42 | 原文措辞适用于本地语境 |
| 681 | 45 | `markdown-rendered/html/paragraph/14` | L42–45 | 原文措辞适用于本地语境 |
| 682 | 45 | `markdown-rendered/html/paragraph/2` | L9 | 原文措辞适用于本地语境 |
| 683 | 45 | `markdown-rendered/html/paragraph/2` | L9–12 | 原文措辞适用于本地语境 |
| 684 | 45 | `markdown-rendered/html/paragraph/5` | L18–19 | 上游 U17 |
| 685 | 45 | `markdown-rendered/html/paragraph/7` | L23–24 | 原文措辞适用于本地语境 |
| 686 | 45 | `markdown-rendered/html/paragraph/7` | L24–25 | 原文措辞适用于本地语境 |
| 687 | 45 | `markdown-rendered/html/paragraph/9` | L29 | 原文措辞适用于本地语境 |
| 688 | 45 | `markdown-rendered/html/paragraph/9` | L29–30 | 原文措辞适用于本地语境 |
| 689 | 46 | `markdown-rendered/html/paragraph/11` | L40–41 | 原文措辞适用于本地语境 |
| 690 | 46 | `markdown-rendered/html/paragraph/3` | L14 | 原文措辞适用于本地语境 |
| 691 | 46 | `markdown-rendered/html/paragraph/5` | L19–21 | 原文措辞适用于本地语境 |
| 692 | 46 | `markdown-rendered/html/paragraph/5` | L21 | 原文措辞适用于本地语境 |
| 693 | 46 | `markdown-rendered/html/paragraph/6` | L23–24 | 原文措辞适用于本地语境 |
| 694 | 46 | `markdown-rendered/html/paragraph/6` | L24–25 | 原文措辞适用于本地语境 |
| 695 | 46 | `markdown-rendered/html/paragraph/9` | L32–33 | 原文措辞适用于本地语境 |
| 696 | 46 | `markdown-rendered/html/paragraph/9` | L33–35 | 原文措辞适用于本地语境 |
| 697 | 47 | `markdown-rendered/html/paragraph/11` | L38 | 原文措辞适用于本地语境 |
| 698 | 47 | `markdown-rendered/html/paragraph/12` | L40–41 | 原文措辞适用于本地语境 |
| 699 | 47 | `markdown-rendered/html/paragraph/13` | L44–45 | 原文措辞适用于本地语境 |
| 700 | 47 | `markdown-rendered/html/paragraph/17` | L62–64 | 原文措辞适用于本地语境 |
| 701 | 47 | `markdown-rendered/html/paragraph/20` | L70 | 原文措辞适用于本地语境 |
| 702 | 47 | `markdown-rendered/html/paragraph/23` | L97 | 原文措辞适用于本地语境 |
| 703 | 47 | `markdown-rendered/html/paragraph/26` | L116 | 原文措辞适用于本地语境 |
| 704 | 47 | `markdown-rendered/html/paragraph/29` | L124 | 原文措辞适用于本地语境 |
| 705 | 47 | `markdown-rendered/html/paragraph/29` | L124–125 | 原文措辞适用于本地语境 |
| 706 | 47 | `markdown-rendered/html/paragraph/32` | L132 | 上游 U18 |
| 707 | 47 | `markdown-rendered/html/paragraph/33` | L134 | 上游 U18 |
| 708 | 47 | `markdown-rendered/html/paragraph/35` | L138 | 原文措辞适用于本地语境 |
| 709 | 47 | `markdown-rendered/html/paragraph/35` | L139 | 原文措辞适用于本地语境 |
| 710 | 47 | `markdown-rendered/html/paragraph/35` | L140 | 原文措辞适用于本地语境 |
| 711 | 47 | `markdown-rendered/html/paragraph/37` | L146 | 原文措辞适用于本地语境 |
| 712 | 47 | `markdown-rendered/html/paragraph/39` | L150–151 | 原文措辞适用于本地语境 |
| 713 | 47 | `markdown-rendered/html/paragraph/4` | L14 | 原文措辞适用于本地语境 |
| 714 | 47 | `markdown-rendered/html/paragraph/41` | L156–157 | 上游 U18 |
| 715 | 47 | `markdown-rendered/html/paragraph/43` | L163–164 | 原文措辞适用于本地语境 |
| 716 | 47 | `markdown-rendered/html/paragraph/46` | L168 | 原文措辞适用于本地语境 |
| 717 | 47 | `markdown-rendered/html/paragraph/47` | L169 | 原文措辞适用于本地语境 |
| 718 | 47 | `markdown-rendered/html/paragraph/49` | L175–176 | 原文措辞适用于本地语境 |
| 719 | 47 | `markdown-rendered/html/paragraph/5` | L16 | 原文措辞适用于本地语境 |
| 720 | 47 | `markdown-rendered/html/paragraph/5` | L16–18 | 原文措辞适用于本地语境 |
| 721 | 47 | `markdown-rendered/html/paragraph/50` | L178 | 原文措辞适用于本地语境 |
| 722 | 47 | `markdown-rendered/html/paragraph/52` | L183–185 | 上游 U18 |
| 723 | 47 | `markdown-rendered/html/paragraph/53` | L187 | 上游 U18 |
| 724 | 47 | `markdown-rendered/html/paragraph/54` | L188 | 上游 U18 |
| 725 | 47 | `markdown-rendered/html/paragraph/55` | L189 | 上游 U18 |
| 726 | 47 | `markdown-rendered/html/paragraph/56` | L190 | 上游 U18 |
| 727 | 47 | `markdown-rendered/html/paragraph/60` | L198 | 原文措辞适用于本地语境 |
| 728 | 47 | `markdown-rendered/html/paragraph/62` | L203–205 | 上游 U19 |
| 729 | 47 | `markdown-rendered/html/paragraph/63` | L207–208 | 上游 U19 |
| 730 | 47 | `markdown-rendered/html/paragraph/63` | L208 | 上游 U19 |
| 731 | 47 | `markdown-rendered/html/paragraph/64` | L209–210 | 上游 U19 |
| 732 | 47 | `markdown-rendered/html/paragraph/64` | L210 | 上游 U19 |
| 733 | 47 | `markdown-rendered/html/paragraph/65` | L212 | 原文措辞适用于本地语境 |
| 734 | 47 | `markdown-rendered/html/paragraph/67` | L216–217 | 原文措辞适用于本地语境 |
| 735 | 47 | `markdown-rendered/html/paragraph/67` | L219–220 | 原文措辞适用于本地语境 |
| 736 | 47 | `markdown-rendered/html/paragraph/67` | L220 | 原文措辞适用于本地语境 |
| 737 | 47 | `markdown-rendered/html/paragraph/68` | L222–223 | 上游 U18 |
| 738 | 47 | `markdown-rendered/html/paragraph/68` | L224–225 | 上游 U18 |
| 739 | 47 | `markdown-rendered/html/paragraph/68` | L225–226 | 上游 U18 |
| 740 | 47 | `markdown-rendered/html/paragraph/68` | L226–229 | 上游 U18 |
| 741 | 47 | `markdown-rendered/html/paragraph/69` | L231–234 | 原文措辞适用于本地语境 |
| 742 | 47 | `markdown-rendered/html/paragraph/7` | L22–25 | 原文措辞适用于本地语境 |
| 743 | 47 | `markdown-rendered/html/paragraph/72` | L241 | 原文措辞适用于本地语境 |
| 744 | 47 | `markdown-rendered/html/paragraph/77` | L255–256 | 原文措辞适用于本地语境 |
| 745 | 47 | `markdown-rendered/html/paragraph/77` | L256–257 | 原文措辞适用于本地语境 |
| 746 | 47 | `markdown-rendered/html/paragraph/77` | L257–260 | 原文措辞适用于本地语境 |
| 747 | 47 | `markdown-rendered/html/paragraph/79` | L264–265 | 原文措辞适用于本地语境 |
| 748 | 47 | `markdown-rendered/html/paragraph/79` | L265–266 | 原文措辞适用于本地语境 |
| 749 | 47 | `markdown-rendered/html/paragraph/79` | L267 | 原文措辞适用于本地语境 |
| 750 | 47 | `markdown-rendered/html/paragraph/8` | L27–28 | 原文措辞适用于本地语境 |
| 751 | 47 | `markdown-rendered/html/paragraph/80` | L269–270 | 原文措辞适用于本地语境 |
| 752 | 47 | `markdown-rendered/html/paragraph/81` | L271–274 | 原文措辞适用于本地语境 |
| 753 | 47 | `markdown-rendered/html/paragraph/82` | L275–277 | 原文措辞适用于本地语境 |
| 754 | 47 | `markdown-rendered/html/paragraph/82` | L277–279 | 原文措辞适用于本地语境 |
| 755 | 47 | `markdown-rendered/html/paragraph/83` | L280–281 | 原文措辞适用于本地语境 |
| 756 | 47 | `markdown-rendered/html/paragraph/84` | L282 | 原文措辞适用于本地语境 |
| 757 | 47 | `markdown-rendered/html/paragraph/85` | L284 | 原文措辞适用于本地语境 |
| 758 | 47 | `markdown-rendered/html/paragraph/85` | L285–287 | 原文措辞适用于本地语境 |
| 759 | 47 | `markdown-rendered/html/paragraph/9` | L30 | 原文措辞适用于本地语境 |
| 760 | 47 | `markdown-rendered/html/paragraph/9` | L31–32 | 原文措辞适用于本地语境 |
| 761 | 48 | `markdown-rendered/html/paragraph/10` | L27 | 原文措辞适用于本地语境 |
| 762 | 48 | `markdown-rendered/html/paragraph/11` | L38 | 上游 U20 |
| 763 | 48 | `markdown-rendered/html/paragraph/13` | L42 | 原文措辞适用于本地语境 |
| 764 | 48 | `markdown-rendered/html/paragraph/15` | L61 | 原文措辞适用于本地语境 |
| 765 | 48 | `markdown-rendered/html/paragraph/15` | L61 | 原文措辞适用于本地语境 |
| 766 | 48 | `markdown-rendered/html/paragraph/16` | L62 | 原文措辞适用于本地语境 |
| 767 | 48 | `markdown-rendered/html/paragraph/17` | L63 | 原文措辞适用于本地语境 |
| 768 | 48 | `markdown-rendered/html/paragraph/17` | L63 | 原文措辞适用于本地语境 |
| 769 | 48 | `markdown-rendered/html/paragraph/17` | L63 | 原文措辞适用于本地语境 |
| 770 | 48 | `markdown-rendered/html/paragraph/18` | L64 | 原文措辞适用于本地语境 |
| 771 | 48 | `markdown-rendered/html/paragraph/2` | L8 | 原文措辞适用于本地语境 |
| 772 | 48 | `markdown-rendered/html/paragraph/3` | L10 | 原文措辞适用于本地语境 |
| 773 | 48 | `markdown-rendered/html/paragraph/4` | L12 | 原文措辞适用于本地语境 |
| 774 | 48 | `markdown-rendered/html/paragraph/4` | L12 | 原文措辞适用于本地语境 |
| 775 | 48 | `markdown-rendered/html/paragraph/5` | L13 | 原文措辞适用于本地语境 |
| 776 | 49 | `markdown-rendered/html/paragraph/10` | L44–46 | 上游 U21 |
| 777 | 49 | `markdown-rendered/html/paragraph/10` | L47–50 | 上游 U21 |
| 778 | 49 | `markdown-rendered/html/paragraph/13` | L56–57 | 上游 U19 |
| 779 | 49 | `markdown-rendered/html/paragraph/13` | L58–60 | 上游 U19 |
| 780 | 49 | `markdown-rendered/html/paragraph/14` | L64–65 | 原文措辞适用于本地语境 |
| 781 | 49 | `markdown-rendered/html/paragraph/15` | L67–70 | 原文措辞适用于本地语境 |
| 782 | 49 | `markdown-rendered/html/paragraph/17` | L74 | 原文措辞适用于本地语境 |
| 783 | 49 | `markdown-rendered/html/paragraph/17` | L75–76 | 原文措辞适用于本地语境 |
| 784 | 49 | `markdown-rendered/html/paragraph/17` | L76–78 | 原文措辞适用于本地语境 |
| 785 | 49 | `markdown-rendered/html/paragraph/17` | L78 | 原文措辞适用于本地语境 |
| 786 | 49 | `markdown-rendered/html/paragraph/18` | L80 | 原文措辞适用于本地语境 |
| 787 | 49 | `markdown-rendered/html/paragraph/19` | L87 | 原文措辞适用于本地语境 |
| 788 | 49 | `markdown-rendered/html/paragraph/23` | L96–97 | 原文措辞适用于本地语境 |
| 789 | 49 | `markdown-rendered/html/paragraph/24` | L99–101 | 原文措辞适用于本地语境 |
| 790 | 49 | `markdown-rendered/html/paragraph/25` | L102–103 | 原文措辞适用于本地语境 |
| 791 | 49 | `markdown-rendered/html/paragraph/26` | L104–105 | 原文措辞适用于本地语境 |
| 792 | 49 | `markdown-rendered/html/paragraph/28` | L109 | 原文措辞适用于本地语境 |
| 793 | 49 | `markdown-rendered/html/paragraph/29` | L112 | 原文措辞适用于本地语境 |
| 794 | 49 | `markdown-rendered/html/paragraph/3` | L10–11 | 原文措辞适用于本地语境 |
| 795 | 49 | `markdown-rendered/html/paragraph/3` | L11–12 | 原文措辞适用于本地语境 |
| 796 | 49 | `markdown-rendered/html/paragraph/3` | L13 | 原文措辞适用于本地语境 |
| 797 | 49 | `markdown-rendered/html/paragraph/3` | L13–15 | 原文措辞适用于本地语境 |
| 798 | 49 | `markdown-rendered/html/paragraph/30` | L114 | 原文措辞适用于本地语境 |
| 799 | 49 | `markdown-rendered/html/paragraph/31` | L116 | 原文措辞适用于本地语境 |
| 800 | 49 | `markdown-rendered/html/paragraph/32` | L119–121 | 原文措辞适用于本地语境 |
| 801 | 49 | `markdown-rendered/html/paragraph/33` | L125 | 原文措辞适用于本地语境 |
| 802 | 49 | `markdown-rendered/html/paragraph/34` | L128 | 原文措辞适用于本地语境 |
| 803 | 49 | `markdown-rendered/html/paragraph/35` | L130 | 原文措辞适用于本地语境 |
| 804 | 49 | `markdown-rendered/html/paragraph/36` | L133 | 原文措辞适用于本地语境 |
| 805 | 49 | `markdown-rendered/html/paragraph/38` | L137 | 原文措辞适用于本地语境 |
| 806 | 49 | `markdown-rendered/html/paragraph/39` | L139–140 | 原文措辞适用于本地语境 |
| 807 | 49 | `markdown-rendered/html/paragraph/39` | L140–144 | 原文措辞适用于本地语境 |
| 808 | 49 | `markdown-rendered/html/paragraph/39` | L144–146 | 原文措辞适用于本地语境 |
| 809 | 49 | `markdown-rendered/html/paragraph/4` | L19–20 | 原文措辞适用于本地语境 |
| 810 | 49 | `markdown-rendered/html/paragraph/41` | L151–153 | 上游 U21 |
| 811 | 49 | `markdown-rendered/html/paragraph/42` | L156–159 | 上游 U21 |
| 812 | 49 | `markdown-rendered/html/paragraph/42` | L159–161 | 上游 U21 |
| 813 | 49 | `markdown-rendered/html/paragraph/43` | L163–164 | 上游 U21 |
| 814 | 49 | `markdown-rendered/html/paragraph/43` | L164–167 | 上游 U21 |
| 815 | 49 | `markdown-rendered/html/paragraph/44` | L169–172 | 原文措辞适用于本地语境 |
| 816 | 49 | `markdown-rendered/html/paragraph/45` | L174–175 | 原文措辞适用于本地语境 |
| 817 | 49 | `markdown-rendered/html/paragraph/8` | L34–35 | 上游 U19 |
| 818 | 49 | `markdown-rendered/html/paragraph/9` | L38–40 | 上游 U19 |
| 819 | 49 | `markdown-rendered/html/paragraph/9` | L40–41 | 上游 U19 |
| 820 | 50 | `html/paragraph/1` | L7–8 | 原文措辞适用于本地语境 |
| 821 | 50 | `html/paragraph/101` | L310–312 | 原文措辞适用于本地语境 |
| 822 | 50 | `html/paragraph/103` | L317 | 上游 U22 |
| 823 | 50 | `html/paragraph/103` | L317 | 上游 U22 |
| 824 | 50 | `html/paragraph/103` | L317 | 上游 U22 |
| 825 | 50 | `html/paragraph/105` | L322 | 原文措辞适用于本地语境 |
| 826 | 50 | `html/paragraph/105` | L322 | 原文措辞适用于本地语境 |
| 827 | 50 | `html/paragraph/11` | L37 | 原文措辞适用于本地语境 |
| 828 | 50 | `html/paragraph/11` | L37 | 原文措辞适用于本地语境 |
| 829 | 50 | `html/paragraph/125` | L365 | 原文措辞适用于本地语境 |
| 830 | 50 | `html/paragraph/126` | L366 | 原文措辞适用于本地语境 |
| 831 | 50 | `html/paragraph/127` | L367 | 原文措辞适用于本地语境 |
| 832 | 50 | `html/paragraph/13` | L40 | 原文措辞适用于本地语境 |
| 833 | 50 | `html/paragraph/130` | L373 | 原文措辞适用于本地语境 |
| 834 | 50 | `html/paragraph/131` | L374 | 原文措辞适用于本地语境 |
| 835 | 50 | `html/paragraph/132` | L375 | 原文措辞适用于本地语境 |
| 836 | 50 | `html/paragraph/133` | L376 | 原文措辞适用于本地语境 |
| 837 | 50 | `html/paragraph/134` | L377 | 原文措辞适用于本地语境 |
| 838 | 50 | `html/paragraph/136` | L382 | 原文措辞适用于本地语境 |
| 839 | 50 | `html/paragraph/139` | L385 | 原文措辞适用于本地语境 |
| 840 | 50 | `html/paragraph/140` | L386 | 原文措辞适用于本地语境 |
| 841 | 50 | `html/paragraph/143` | L389 | 原文措辞适用于本地语境 |
| 842 | 50 | `html/paragraph/144` | L391 | 上游 U22 |
| 843 | 50 | `html/paragraph/147` | L405–406 | 原文措辞适用于本地语境 |
| 844 | 50 | `html/paragraph/149` | L415–416 | 上游 U22 |
| 845 | 50 | `html/paragraph/15` | L43 | 原文措辞适用于本地语境 |
| 846 | 50 | `html/paragraph/17` | L46 | 原文措辞适用于本地语境 |
| 847 | 50 | `html/paragraph/2` | L12–15 | 原文措辞适用于本地语境 |
| 848 | 50 | `html/paragraph/2` | L15–18 | 原文措辞适用于本地语境 |
| 849 | 50 | `html/paragraph/21` | L53 | 原文措辞适用于本地语境 |
| 850 | 50 | `html/paragraph/21` | L53–54 | 原文措辞适用于本地语境 |
| 851 | 50 | `html/paragraph/23` | L60–62 | 原文措辞适用于本地语境 |
| 852 | 50 | `html/paragraph/23` | L62–63 | 原文措辞适用于本地语境 |
| 853 | 50 | `html/paragraph/23` | L63–64 | 原文措辞适用于本地语境 |
| 854 | 50 | `html/paragraph/27` | L89 | 原文措辞适用于本地语境 |
| 855 | 50 | `html/paragraph/27` | L90–91 | 原文措辞适用于本地语境 |
| 856 | 50 | `html/paragraph/35` | L113 | 原文措辞适用于本地语境 |
| 857 | 50 | `html/paragraph/37` | L118 | 原文措辞适用于本地语境 |
| 858 | 50 | `html/paragraph/45` | L138 | 原文措辞适用于本地语境 |
| 859 | 50 | `html/paragraph/58` | L175–176 | 原文措辞适用于本地语境 |
| 860 | 50 | `html/paragraph/58` | L176–177 | 原文措辞适用于本地语境 |
| 861 | 50 | `html/paragraph/65` | L195 | 原文措辞适用于本地语境 |
| 862 | 50 | `html/paragraph/69` | L206–208 | 原文措辞适用于本地语境 |
| 863 | 50 | `html/paragraph/7` | L31 | 原文措辞适用于本地语境 |
| 864 | 50 | `html/paragraph/73` | L220 | 上游 U22 |
| 865 | 50 | `html/paragraph/75` | L226–228 | 原文措辞适用于本地语境 |
| 866 | 50 | `html/paragraph/77` | L234–235 | 原文措辞适用于本地语境 |
| 867 | 50 | `html/paragraph/79` | L240–242 | 原文措辞适用于本地语境 |
| 868 | 50 | `html/paragraph/81` | L247–248 | 原文措辞适用于本地语境 |
| 869 | 50 | `html/paragraph/86` | L266 | 原文措辞适用于本地语境 |
| 870 | 50 | `html/paragraph/88` | L271 | 原文措辞适用于本地语境 |
| 871 | 50 | `html/paragraph/9` | L34 | 原文措辞适用于本地语境 |
| 872 | 50 | `html/paragraph/90` | L276 | 原文措辞适用于本地语境 |
| 873 | 50 | `html/paragraph/92` | L281 | 原文措辞适用于本地语境 |
| 874 | 50 | `html/paragraph/94` | L286 | 上游 U02 |
| 875 | 50 | `html/paragraph/96` | L292 | 原文措辞适用于本地语境 |
| 876 | 50 | `html/paragraph/96` | L292 | 原文措辞适用于本地语境 |
| 877 | 50 | `html/paragraph/98` | L298 | 原文措辞适用于本地语境 |
| 878 | 51 | `html/paragraph/10` | L90 | 原文措辞适用于本地语境 |
| 879 | 51 | `html/paragraph/11` | L93 | 原文措辞适用于本地语境 |
| 880 | 51 | `html/paragraph/13` | L100, L124, L175 | 上游 U23 |
| 881 | 51 | `html/paragraph/14` | L111–114 | 原文措辞适用于本地语境 |
| 882 | 51 | `html/paragraph/16` | L100, L124, L175 | 上游 U23 |
| 883 | 51 | `html/paragraph/17` | L135, L186 | 原文措辞适用于本地语境 |
| 884 | 51 | `html/paragraph/18` | L139–140 | 原文措辞适用于本地语境 |
| 885 | 51 | `html/paragraph/19` | L149, L200, L242 | 上游 U24 |
| 886 | 51 | `html/paragraph/2` | L11 | 原文措辞适用于本地语境 |
| 887 | 51 | `html/paragraph/20` | L161 | 原文措辞适用于本地语境 |
| 888 | 51 | `html/paragraph/23` | L100, L124, L175 | 上游 U23 |
| 889 | 51 | `html/paragraph/24` | L135, L186 | 原文措辞适用于本地语境 |
| 890 | 51 | `html/paragraph/25` | L190–191 | 原文措辞适用于本地语境 |
| 891 | 51 | `html/paragraph/26` | L149, L200, L242 | 上游 U24 |
| 892 | 51 | `html/paragraph/27` | L212 | 原文措辞适用于本地语境 |
| 893 | 51 | `html/paragraph/28` | L215–218 | 原文措辞适用于本地语境 |
| 894 | 51 | `html/paragraph/3` | L14–15 | 原文措辞适用于本地语境 |
| 895 | 51 | `html/paragraph/32` | L232–233 | 上游 U24 |
| 896 | 51 | `html/paragraph/33` | L149, L200, L242 | 上游 U24 |
| 897 | 51 | `html/paragraph/35` | L250–252 | 原文措辞适用于本地语境 |
| 898 | 51 | `html/paragraph/4` | L18–19 | 原文措辞适用于本地语境 |
| 899 | 51 | `html/paragraph/7` | L32–33 | 原文措辞适用于本地语境 |
| 900 | 51 | `html/paragraph/9` | L79–80 | 原文措辞适用于本地语境 |

## 逐 Unit 冻结身份

| 索引 | Source SHA256 | Current candidate SHA256 | Validation SHA256 | Protected input SHA256 |
| --- | --- | --- | --- | --- |
| 31 | `3cf064a34e84e48dc66ffdf9277fea2b2c9fdc52d0b5dd7d4de506fb8eeba4a5` | `cc3d72b280cb7df88fbb6f2a50dbd54225689aba4da1785d5759d9f88d12d387` | `0d1af1d9a4c9178029ba6d8860a01852e6d0bb997b54a7823d75d98ab87435d5` | `ebff78409a935c973755c83422d84ce46cf4cb952e10354ded43bff7dadcc62c` |
| 32 | `7d052c1b96c1d537cfede56c69dc92684344172ff03ef2bc87c33d2271c5d36c` | `7d052c1b96c1d537cfede56c69dc92684344172ff03ef2bc87c33d2271c5d36c` | `abf70d6111aeb00b3124f40a0bc1b71c20becacfe6f7d4d0356e397cbdafbec6` | `9d82ce14c2675956c2365042887ab099aa1ab5f33af654a1a627efe92d83be47` |
| 33 | `0d0ba363e0214a23116f0d4e6e016968a31412674970839d0caa7957e17b1ee7` | `30118d44ddea3fb464319ab758190d670d728163dd1f35749a49d34cc32c0be8` | `ef7bdc8788a71128da81f3b7020b245a1fc56ec371f6fc35a421860e8a60cc8f` | `481c4ce88a48408eabb57c39e9873f851a4cda5d1ca812564bd104e9d4ad7609` |
| 34 | `9edc5cfdd586954d36a2851147eff163cf3e71aaebf3c3499a1a3934245b6a5b` | `83eed1113869026e63ee4a37af43f4c672541527f1dde630f65c48788c4a9ace` | `1c511d4a05dc451bb2a3971def87580e336f475ea0b52221655333c4da7fa1e7` | `ca77e85dabd329127a5607214ba663ec71afbe03cf83fef2a490e88507f924d8` |
| 35 | `b01eeb7a552c865ef4333be351060487e835185b1345b6d378e26f4e46c46b9f` | `b01eeb7a552c865ef4333be351060487e835185b1345b6d378e26f4e46c46b9f` | `d9b39c80d4a1df12930140770d9a844da75c8fa251539bc84a2d334c930b57be` | `b9b7b499037113b4f90e8c4e98322ceabd0ddc2baa846a320df0062f7335ab69` |
| 36 | `27cf24c2eb872b60acadfd57f3a39fffdd3bb01ef35880cb640a6724864b6b6d` | `e36b73b3f0f071f61c2e1f3f79d2b8e28c7f6e2a90d78c79496368781341bd81` | `b15eff147e96c1d66fa86f9a382c550ba74e6241d0738b12665dc31264e6b289` | `83707ab14814d42a01b56dee9953b8b53f285437470af802226adfd9ed162361` |
| 37 | `43668bda4143e7107f12dc3b3d9a49a1b15f96e1ba1c93c1a6a464b7fbfabbd5` | `43668bda4143e7107f12dc3b3d9a49a1b15f96e1ba1c93c1a6a464b7fbfabbd5` | `19c2cc851dd45542f7354f3d58043ffe1ce41314875c7ed121ee28d3e86412e2` | `881f06533650444cb08cab513de71346fa66c7d10b20832b04bdefabfe9c1b8b` |
| 38 | `9f1184cde64388824a4d5cb19ee5938b3fe75ce5b5378ee2475552b8da6dcbe4` | `1f1a745f5c28c959c8ac93c88901cf866d1ad875d851d66fa902306daa3503cd` | `766ee10e5de82af0871c1d77e553e881fbb188a600bbac91721230936baf5d42` | `c2afa5d348a274fab449645ce1f94790652b9236eb68a14114b1e0c822022261` |
| 39 | `6c15e82b42de1a7fa6b2984144570d2ded12f1b7df86e15a82fb54226be487b4` | `3510f97fb834524db14e1ee59e176285dfcab815a80fabbf941d842cba8e2f68` | `355e4c3a2b86e635b77e277278bb7e6abeb8878d2fe7a9fa0ae935ef3f3a08b1` | `e5db0e7d1985d52bca479aece36f93374e3642f636eda57c1d3923182dc84608` |
| 40 | `d55a972d3019079ff8b2494eee938f8c90c8b66dd7e365049f2ea4c6a54592fd` | `d55a972d3019079ff8b2494eee938f8c90c8b66dd7e365049f2ea4c6a54592fd` | `757bae1b61ab0d3c294da52f630f8e59be7af4af75acbb7dc55286417ba1b4fc` | `c7b4e6144954ef03ebf5f40fff4f1d7e9385177fec089e89be6fb76778391caa` |
| 41 | `69bd18d0702cab7d9f3a9a4e1fb20f316cbefc518d0e804c7e753a538bd15bbb` | `b4e4489ec0441f4904d18e8ed64788e65e326546a9a1ca8bb5ebd42bc2b7789d` | `55acf54841c798032de7e8e3e6f25fe8ad4cd7f0b1e7ba5cba43ce3b58699fb0` | `7dedcbe5b0fe2fa4bb17a4fadc158d5800122247ca7691a9e6ef05078261360f` |
| 42 | `30f0008d41be96f888cf08aaa8b7cf9101b93d1438ad17d8838016f74fc263b6` | `97af455aa8b22c3229f5b51daef1f717d2e75ed0ffc690f20bbed9cadbd2fc0e` | `8c15fdca308253fd8bee0959cdeb4026347fbe75b25f73363cf1cf25558d7cae` | `cd130eb6b20a89cfb4326c6bb2b49fb3353d7a1fbf68e1344982c1ec06a63ab0` |
| 43 | `272aa1d0fb5c22f687b747955f1927a78be8ad0f19169096cb0437e9f7fb1b45` | `0dceb99a34645a10bd3f0743f47d06560ba2be4854d34e8ac4a8035d4f6c6513` | `1a0a3a21de8a7299739a94fb23ac21c78d99582a681ff4bbf347fcab22ed4dfc` | `0602767581f85c6260fe65f06cd2c0acbafd76e45bcb391fd3c32c48022bd730` |
| 44 | `36017dd3a399ae8f75dda4e8715184ad70cd865ef4bc043aa0b660e352d66ceb` | `e4a43890297ec4126ae8322b1cac6bdf3c8e099ebe6058fd96129f09d3520052` | `3f3c2cfeef02044f3bd0927c9caa642677a77922fca0a90b09fd377dd8c18beb` | `c6b4a51f9e169c5facee610c74a6ddda7d307ee49e1fb24c97483d3c43563ab3` |
| 45 | `c58e1f16eb682643adc1d6a74502920aa1700b02463eca04f26949a0a6fd0b9d` | `bfb9aef72752a269314169116ca2d497edcc9d69079915d3746b96b4390eeb25` | `5659900387794335ae7a28500eea5ce8b1c9c9549758b5dc6ffd72a676ce0331` | `37fb1cb5e2d2108fda5f9e381521b6ef4619fe042dbb68df3ac0d93b814ee1d1` |
| 46 | `baeefa9cc4fcf4983062a2012ebdf4940357d7084333bf470a27a7d00f6e1a73` | `baeefa9cc4fcf4983062a2012ebdf4940357d7084333bf470a27a7d00f6e1a73` | `81963d7ab0d9c65e55ba7e2538ca4bd0e8ae5715b078d6a1a832428ef6af316d` | `4aa86617c511dae1e03cd05d8c6f509967fd84280bf8f4164b2fd73a7258ba86` |
| 47 | `57d52ce73fb1eb5d02a6889de1604bdd9e0edd8617d507a575acf401c228c1a7` | `d2346c68811799eb31e4babd61ab2270b68cfc4cf404dc0023b269a2b74c9c92` | `bc827b88f9a27aef08bd242a38da2090aaf868fab9f0a98a462bf61f72683a03` | `ae6c673af48a9455e132101146d4a7fcfbaf9082fa5bc76a0ffa01a4c0fae885` |
| 48 | `0b494da11a9af83183ed913e3c72f4bd8e9a7b7a9359a3b5d66a1abbf6145363` | `0b494da11a9af83183ed913e3c72f4bd8e9a7b7a9359a3b5d66a1abbf6145363` | `6016a75dc234c09209243c0f85c2b54050dac9c7f10bfec78a102bfe48c452b9` | `818a7ff410ca2d1408a4e3812ac057dbe3fb6a2965db02832d8692843dd1f9aa` |
| 49 | `67c5adf783fd88accf098042728568e8c9ad3e2a04fb390ba147678a38a2a823` | `c23913b7a74064f1a5ebadc18d713e3611e24cadb853a8dbd40f90bfa814fd98` | `b2abc3422448f54c26f21e02aedb43aaa9469a754722d582c3d04daa015dbff7` | `fb02e751f61ed45b8e85fb8a097a1851d3927341cbbd88c703a66369fd50552a` |
| 50 | `1e1ec2ae02d56739bc7491c64cc3d1d3e269423f22566d2a822b06c35c9470e3` | `b5dde34a44f06e80b23050c092e3810e7486d76dcbfb080a0ca2da47a4a93a86` | `72c9d3ad7f06e4c5c33fceefbc228063d2699892066f94109db7825ac858e400` | `08a37a0f6e2d266be968935a3fca127f3e2ac31c9a33b3f081ef8a8ccec04c76` |
| 51 | `bbebc94da105910fb6f002a31a97f859c47202417cba4a0a60d6b1093e731c5c` | `bbebc94da105910fb6f002a31a97f859c47202417cba4a0a60d6b1093e731c5c` | `e22b032028d650e225c7dbda9adf6793b17176a8b5d979c55a4e7124cadec060` | `42e102b10741edb0115ee3de72e22e37c237eee0a383bea04c6c4cecab3ee539` |

## 交接

将本组的 21 项 judgments、审核证据和上游风险交 Coordinator / Architecture。此前登记的 28 A、2 B 属第一组。本文的 PASS 适用于本次 21 页的本地语言审核。
