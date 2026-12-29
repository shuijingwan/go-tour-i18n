# en-GB Homepage 首轮独立 Quality Check

**评级 A，独立语言判断 approved。** 已完整审核 1 个 Page TranslationUnit 及 13 条 Language Attention。正式本地 finding 为 0。

| 字段 | 核对值 |
| --- | --- |
| Project | `shuijingwan/go-tour-i18n` |
| Locale / content package | `en-GB` / `site-v2-shell` |
| 日期 | 2026-12-29（Asia/Shanghai） |
| Reviewer session | `chatgpt-work-en-GB-reviewer-20261228-001` |
| Generation session | `01a2bb68-5d3d-7560-b79c-32f424caae08`，维护者提供 |
| 实际 Reviewer 模型 / 推理 | GPT-6.2 Sol / Extra High（xhigh），依据维护者已核实的同一会话模型选择器 |
| Snapshot ID | `site-v2-shell-qc-001` |
| Batch ID / attempt | `codex-en-GB-005` / 1 |
| 工作集 | page，stable index 1–1，pending 1，carry-forward 0 |
| Unit ID | `f4365d05fcff295676c0964f81058e6485bb0361f8440cbf243220a6acc1e97d` |
| Source | `_content/index.md` |
| Rubric | `translation-quality/v1` |

本会话承担独立审核，与所列 Generation session 分离。Snapshot 和工作集均只含当前 Homepage Page。初次 QC 的质量判断来自本轮对照。

## Mandatory Preflight 与输入证据

**DOCS_CHECK=PASS · DOCS_READ=8/8 · MISSING=none · INPUT_GATE=PASS · REMOTE_CALLS_USED=0**

当前性依据 Maintainer Local Terminal 的 `stage review-prepare` PASS，完成 `snapshot,reviewer_bundle_current,reviewer_bundle`。Reviewer Bundle 的 kind 及 quality-check context 明确限定为审核。核验 17 个 ZIP 成员的 CRC、路径和精确集合、16 个清单成员的大小与 SHA-256，以及 JSON 的唯一键、UTF-8 和正式身份。按清单顺序以 NUL 分隔 bundle path 与文件 SHA-256，独立回算 input identity。

| 身份 | SHA-256 或其他值 |
| --- | --- |
| Reviewer Bundle | `b9541ecd49e83a4b828c94bad521c7ce9f777f38c6347cb542059953b034345c` · 383274 bytes |
| Bundle manifest | `c781a6e4a900970e35601969c9792c7e1a0a7ab14f29d51ec7c701fb76bc4507` |
| Input identity | `c729e2bcfa4af0f0a06a902be3122541c22ef2e8a3dd7474a4cacc277348b0da` |
| Snapshot manifest | `81b66a1b203c8e0a95cd4390243fef88d7c27afeb98efacf1683dff2b53c9e1b` |
| Package authority identity | `7a9f828f78126f1fd8934a63927cf38230b4a7f3493908f3ef67f243397e31b6` |
| Package scope identity | `a03a8d8174fbafd8a01589a162af42f4c3adbb816f4131f2f2e0abbbe16d8ca2` |
| 原文 SHA-256 | `7765e289fc5abccf8b786fa408c9d60078e2c27168e66778d060590e3c6ba986` |
| 恢复后的 candidate SHA-256 | `20669cc46bb8544ccb210aff39ff9b527ee4802c2f912904482dd64d08538437` |
| 保护输入 SHA-256 | `730e4e0e65c7955bd14778719cdb6cdc94837a91946b0497f4e0d18c6fdc25d1` |
| Validation SHA-256 / 状态 | `fe9e276b6758b544146f366007238ebc47e3d901644d13260b3fc02fb18bac8a` / passed（attempt 1） |
| Current glossary | `bd6ef61add6de5c6f56372d24eee09c0cf581c39a39ee353a8007dd87014393a` |
| Language policy | `34ecc9edffe066d3919898e7021664be2ad64b5e53122c3ade21b03983fa7b28` |
| Quality Check context | `ee56545777b017b5c9e9c480c30e9f83d83b539231a158a5c2a04c9466743d26` |
| Language Attention | `b93ca6d70e3ced5590664116de2d9d3b53659079b8d34ff6f3a7488c5d58b631` |

在 Bundle manifest、Snapshot、工作集、batch manifest 和 validation 间交叉检查了 locale、stable index、Unit ID、source path、batch、attempt 及候选 hash。英文原文与还原后 candidate 的 SHA-256 从 quality-check.json 内全文重新计算。Snapshot 按内容 authority 锁定 Homepage 的 shell successor、representation successor 与 re-attestation 引用。

| 随包已读 authority | SHA-256 | 本阶段依据 |
| --- | --- | --- |
| `AGENTS.md` | `2191ba49ff53913415d54e3d4c6cdcbbf41e94d11df771af895191f707230afc` | 职责分离、正式输入和首轮审核边界 |
| `docs/WORKFLOW_HANDOFF.md` | `ab381d0471ed5c6f406395f4151a3ca5616acc72f13ad6455f162cb365d3ebf6` | 官方上游与本地责任、JIT 输入和 evidence 格式 |
| `docs/SHARED_TRANSLATION_UNIT_LIFECYCLE.md` | `2be20d0f3793679e234d0e6abb0b28d9dd67e54e9eae10b701858e53d69b91bc` | 完整 Page 单元、五角色及正式审核范围 |
| `docs/TRANSLATION_QUALITY_REVIEW.md` | `7e27b718a3ad24c57e3e2e0d75a5dca87947d17ee8fd45ab2e6fc9aa314cf1be` | translation-quality/v1、A-only、finding 和 judgments JSON |
| `docs/TRANSLATION_TASK_SPEC.md` | `1a6f1e2f39d6e147a7a75db792b220955d881a1a9a87cadb887df325b4bcacf0` | Page、quoted 语言属性、保护和还原边界 |
| `docs/LANGUAGE_DEFECT_EXHAUSTION.md` | `fdc1e955f847463f6ab661360aa3e50f193db74e3e6b95d323ce022e8f90d071` | Markdown/HTML 可见文本、机器提示和保护身份范围 |
| `docs/CHATGPT_LANGUAGE_GENERATION.md` | `b088d54acbfed7f77b313ce5ff6b083dc007202221cfa89960fb391609ed9157` | 独立 Reviewer、模型及完整工作集交付 |
| `docs/GLOSSARY_REVIEW.md` | `cd451401ae80effa89dde2df2352dc0a35d36612119f7e370e6f79b11efdf884` | 当前统一术语的语言 authority |

Site Shell 与 Site v2 专项规范在 Snapshot 中以 repository path 和 SHA-256 引用。随包的 8 份 authority 正文、Snapshot 内容包证据及完整单页材料提供本次 QC 的适用合同。

## 完整 Page 对照

完整英文原文 14,158 字节，恢复后的 en-GB candidate 14,157 字节。两者各 336 行，逐行对照定位到两处开放语言变化。已逐段独立审核沿用原文的区域、HTML 与模板中的可见语言、自然语言属性和可翻译教学注释。

| 行号 | source | en-GB candidate | 独立判断 |
| --- | --- | --- | --- |
| 80 | Organizations | Organisations | 合适的英式拼写，支持范围与后续案例链接语义完整。 |
| 320 | In-Person Trainings | In-Person Training | Training 在此作为培训项目的集合名词，标题、适用对象和实体都保持。 |

| 英文 / 候选行号 | 区域 | 核对结果 |
| --- | --- | --- |
| 1–7 | Front matter 与模板前导 | 站点标题和摘要语义完整。保留 Go 品牌、编程语境中自然的 programming，以及发布模板和分享条件。 |
| 9–75 | Hero、下载及无障碍文案 | 安全与可扩展系统的原有定位、并发和标准库、按钮和平台名、默认模块下载和校验，以及图片 alt 均逐项核对。新窗口提示的静态证据另见 U01。 |
| 76–122 | Companies using Go 与案例链接 | 第 80 行 Organisations 为合适的英式拼写。案例模板的外链和站内分支、公司占位、空 alt 和可见链接标签均保留。另见 U01、U02。 |
| 123–151 | Testimonials 轮播模板 | 逐项核对引文、作者、职务和公司插槽及控件标记。动态引文由其自身的数据资产提供。控件名称线索见 U03。 |
| 152–198 | Playground、编辑器和教学注释 | Esc 可见提示及描述一致。Try Go、Code examples、Run、Share 和 Tour 与操作对象相符，保留 Go Playground。八项例名及选项值配对核对，两条教程注释自然，代码、字符串和 noscript 输出原样保留。 |
| 199–267 | 使用场景 | 核对展现范围、动态图标与内容插槽、包列表、Learn More 及更多用例入口。图像 alt 与资源名疑点见 U04。 |
| 268–335 | 学习资源与培训 | 保留 Get Started、Download Go、四个资源类别和对应链接。get your feet wet 可用于英国英语。第 320 行 In-Person Training 自然地概括培训条目。入口原始属性分隔见 U05。 |
| 336 | 脚本边界 | 脚本路径与 defer 属性保持，审核范围覆盖本页源码及其提供的文字。 |

保护输入中的 193 个编号 token 完整且顺序一致。两处变更分别位于 P51/P52 和 P191/P192 之间的开放文本。其余行保持原字节，代码、模板、机器属性、占位符、URL、标签、脚本引用与技术身份均完整。已核对当前统一 glossary 的 8 mandatory、39 preferred、0 forbidden、2 keep，计算机语境的 program/programming、Go Playground、Run、built-in、concurrency 与 standard library 适用。

本 Unit 包含本页模板对动态资源的语言承接。其数据内容属于另行审核的 12 份 Structured Assets 的工作范围。本结论只覆盖 Homepage Page。

## Language Attention 逐项核对

读取全部 13 条 source-prose-overlap，按机器成员顺序核实 owner、locator 和 Unit ID，并回到完整原文及候选判断。全部候选已处理。

| 序号 | 机器定位 | 正文行号 | 独立判断 |
| --- | --- | --- | --- |
| 1 | `markdown-rendered/html/paragraph/10` | 61–65 | 结合默认限定、go 命令、Go module mirror 及 checksum database 读完段落。保留通用技术英语及原有链接关系。 |
| 2 | `markdown-rendered/html/paragraph/13` | 80–84 | 结合地区化后的 Organisations 和 View all stories 的完整段落核对。其余共享英文自然，案例入口语义一致。 |
| 3 | `markdown-rendered/html/paragraph/17` | 158–160 | 核对编辑器外显提示与输入区域，Esc 和编辑器焦点动作明确。 |
| 4 | `markdown-rendered/html/paragraph/18` | 170–172 | 核对由 textarea 的 aria-describedby 关联的隐藏说明，与外显提示语义一致。 |
| 5 | `markdown-rendered/html/paragraph/19` | 177–186 | 核对选择器名称、八项示例显示名、对应 .go 值与示例输出。合法保留英文。 |
| 6 | `markdown-rendered/html/paragraph/2` | 14–19 | 与 Hero 标题和其他三项卖点共同核查。Go、Google 和编程语言说明自然且忠实。 |
| 7 | `markdown-rendered/html/paragraph/28` | 270–274 | 与四个资源入口及其说明对应。guided journeys、courses 和 books 保留了原有范围。 |
| 8 | `markdown-rendered/html/paragraph/32` | 285–292 | 与 Guided learning journeys 入口对应。英式英语也使用 get your feet wet。 |
| 9 | `markdown-rendered/html/paragraph/34` | 293–300 | 与 Online learning 入口及其他学习方式对应，在自己的节奏学习的含义自然。 |
| 10 | `markdown-rendered/html/paragraph/4` | 26–31 | 与并发功能和标准库的卖点语境对应。built-in、concurrency 与 standard library 符合术语表。 |
| 11 | `markdown-rendered/html/paragraph/7` | 44–50 | 与 Get Started 主按钮及其 aria-describedby 对照。文本忠实继承，窗口行为疑点按上游归属记录为 U01。 |
| 12 | `markdown-rendered/html/paragraph/9` | 54–60 | 核对整条下载列表、平台名、连词与更多链接。Windows 64-bit、macOS 和 Linux 保持名称。 |
| 13 | `metadata/summary` | 3 | 结合 front matter 标题与 Hero 内容核对摘要。Go、编程语言和技术定位均完整。 |

## 上游反馈候选

以下 5 项按当前冻结 source 的原始位置单列。相关文字和结构在 en-GB 中忠实保留。U01、U03、U04 包含尚需运行或查看资源才能确认的影响。冻结证据未证实需要暂停本次 QC 的严重上游风险。

| ID | source 与候选行号 | 依据及影响 |
| --- | --- | --- |
| U01 | 44–50、59、64、68–70、81、106、239、258、276–277、286、294、302、310、324 | 多处可访问描述预告新窗口，但相应静态锚点没有声明 target=_blank。第 92 行的外部案例分支则明确声明。读屏提示可能与实际动作不同。静态证据足以提出上游核对候选，脚本或运行环境是否补充行为须由归属方另验。 |
| U02 | 92、106、114 | 两条案例 aria-label 中的 View CaseStudy of 采用连写并以逗号接括号提示，而可见文本用 View case study。读屏用户可能听到不自然的标签。公司占位及两分支在 source/target 中相同。 |
| U03 | 143–148 | 轮播的上一条、下一条按钮仅含 navigate_before / navigate_next 的图标字串，模板未提供可访问的动作名称。读屏可能读出图标技术名，实际名称计算需结合呈现确认。 |
| U04 | 249–255 | 更多用例配图的资源名是 biplane.svg，alt 描述滑滑板。文件名与替代文本的指向有疑，候选忠实继承。图像内容未随 Reviewer ZIP 封装，是否错配需查看实际 SVG。 |
| U05 | 276 | Get Started 锚点的 href 和 aria-describedby 之间缺少属性空白。两份正文相同，属于源 markup 的语法问题。浏览器实际恢复方式未在本轮验收。 |

## 正式评级与结论

- Unit ID = `f4365d05fcff295676c0964f81058e6485bb0361f8440cbf243220a6acc1e97d`
- RATING = A
- DECISION = approved（本次独立语言判断）
- 本地 findings = 0。地区化充分，完整语义、正式术语和保护边界符合当前 rubric。
- REVIEWED_COUNT = 1，UNREVIEWED_COUNT = 0，A_COUNT = 1，B_COUNT = 0，C_COUNT = 0，D_COUNT = 0，NON_A_UNIT_COUNT = 0。
- LANGUAGE_ATTENTION_REVIEWED_COUNT = 13/13，UPSTREAM_FINDING_COUNT = 5。
- JUDGMENTS_SHA256 = `957759a307d5f4a1510642e65a31d3840b0611741d26ed90ad417443816be861`，JUDGMENTS_BYTES = 113。
- QUOTA_USED = NOT_MEASURED。
- NEXT_ACTION = 交回 Coordinator / Architecture 接收此 Scope 的 judgments 和 Markdown evidence。
