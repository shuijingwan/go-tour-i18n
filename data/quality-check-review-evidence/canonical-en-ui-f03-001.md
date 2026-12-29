# 共享英文 Tour UI F03 独立审核

**独立审核通过。** 当前共享英文候选将 `present` 的解析对象准确限定为 Tour 课程内容，并将发布明确为检查的时间背景。118 条消息逐条对照后，唯一变化为 `site.validation_present` 的 `text`。本轮共享英文范围内 F03 已关闭。

## 审核身份与正式输入

| 字段 | 值 |
| --- | --- |
| PROJECT | `shuijingwan/go-tour-i18n` |
| TASK | `shared-english-tour-ui-quality-review` |
| ROLE | Shared Canonical English Independent Reviewer |
| REVIEW_ID | `canonical-en-ui-f03-001` |
| REVIEWER_SESSION | `chatgpt-work-canonical-en-reviewer-20261228-001` |
| GENERATION_SESSION | `01a2bff6-ba6e-7e01-9091-ad7d365ee041` |
| ACTUAL_MODEL | GPT-6.2 Sol |
| ACTUAL_EFFORT | Extra High（`xhigh`） |
| REVIEW_DATE | 2026-12-29（Asia/Shanghai） |
| PROJECT_BASE | `a462a837f6efce85aa1751e06a44a4fbcdbd5402` |
| BUNDLE | 交接名 `canonical-en-ui-f03-001-reviewer.zip`，实际附件名 `canonical-en-ui-f03-001-reviewer(1).zip` |
| BUNDLE_BYTES | 130664 |
| BUNDLE_SHA256 | `c069e711def180565ee0cbd8150c5ff41d351dce692ec9314b2c3eb9b6c98000` |
| SOURCE_SHA256 | `043e10aa707ddf51693649a9850d4e8bd6aa922ff1d6d69a9acce94cc7169548` |
| CANDIDATE_SHA256 | `161bdeb0f2fa9fc9e4cbef59b11407411b681a51bc58276e6b4c52bba716f33c` |
| FINDING_SHA256 | `130c686d284b8e7881faa8ad06bd27156813f060dc3e888e0977e0f364c27ced` |
| DOCS_CHECK | PASS |
| INPUT_GATE | PASS |
| MISSING | none |
| REMOTE_CALLS_USED | 0 |

模型与推理强度沿用维护者在本 Reviewer 会话中确认的实际配置。Generation 会话 ID 来自本次正式交接，与 Reviewer 会话不同。本会话未参与候选生成，判断来自对附件中原件、候选、原始 finding 和消费实现的独立对照。项目 base 来自维护者交接，复核对象为绑定到该 base 的附件副本。

### DOCS_READ

| 包内规范 | 适用条款 |
| --- | --- |
| `base/AGENTS.md` | Call-Zero-First、独立 Reviewer 职责、模型配置和冻结附件使用边界。 |
| `base/docs/WORKFLOW_HANDOFF.md` | 上游原文与本地质量责任、冻结输入、审核 Markdown。 |
| `base/docs/REPO_LOCAL_FROZEN_SOURCE.md` | 共享英文文案质量维护与共同登记，第 95–102 行。 |
| `base/docs/SHARED_TRANSLATION_UNIT_LIFECYCLE.md` | 五角色隔离、质量责任与正式模型身份，第 53–71 行。 |
| `base/docs/LOCALE_SURFACE_REVIEW.md` | 公共 UI 输入、组合语义、首页范围、共享英文缺陷回流与历史证据。 |

## 输入和完整 catalog 核验

| 检查 | 结果 |
| --- | --- |
| ZIP 完整读取 | 14/14 个清单成员均已读取并解码为 UTF-8。成员路径、唯一性、普通文件属性及 CRC 均通过。 |
| SHA256SUMS | 清单恰含除其自身之外的 13 个成员，全量重新计算 SHA-256 为 13/13 一致。 |
| 原件、候选、发现报告 | 复算 `base/internal/tour/ui/en.json`、`candidate/internal/tour/ui/en.json` 和 `findings/20261229-en-GB-tour-surface-full-rereview-001.md` 原始字节的摘要，三项与交接值一致。 |
| 两份 JSON | 检查了完整文件、成员唯一性和字段。两份的 `locale`、`html_lang` 都是 `en`，118 个消息 key 及顺序一致。 |
| Kind | 113 条 plain、5 条 rich。118 条 kind 完全相同。 |
| Markup、链接及占位符 | 逐条比较标签序列和属性。五条 rich 消息全文相同，`module.using_tour.description` 的 `https://go.dev` 链接与标签完整。`execution.exited_with_status` 的 `{status}`、`execution.test_failed` 和 `execution.tests_failed` 的 `{count}` 及反馈标题中的已有提示文字均保持原样。 |
| 改动及保留 | 实际对照 118/118，改动 1，完整保留 117。候选可由原件精确替换一处旧文本得到，替换后原始字节与交付候选完全一致。 |
| 精确差异 | 从原件和候选重新计算的 unified diff 与附件 `F03.diff` 字节级一致。 |

## 原始缺陷及精确差异

原始发现位于 `findings/20261229-en-GB-tour-surface-full-rereview-001.md` 第 117–124 行，归属项目自有共享英文 UI。原句将整个发布件当作 `present` 的输入，容易让读者把发布件理解为 Present 格式。修订条件是准确指出教程内容是解析对象，同时保留逐发布检查的背景。

`base/internal/tour/ui/en.json` 与 `candidate/internal/tour/ui/en.json` 第 80 行，key 为 `site.validation_present`，kind 为 `plain`。

```diff
- Each release is parsed with present.
+ Before each release, present parses the tour’s lesson content.
```

## 实际消费与相邻文案

| 证据 | 观察 |
| --- | --- |
| `base/internal/tour/tour.go` 第 60–79、93–104、312–340、366–373 行 | Tour 加载构建所选 UI catalog。首页通过 `renderHome` 使用 site 模板，并把 `ui` 绑定至 `catalog.Plain`。候选文本作为纯文本消息进入 HTML 模板。 |
| `base/_content/tour/template/home.tmpl` 第 60–75 行 | 在首页 Translation and validation 区块里，该 key 出现一次，作为第二个列表条目。检查整份首页模板的各区块和 65 个不同的静态 UI key，与完整候选 catalog 相符。 |
| `base/internal/tour/tour.go` 第 26、375–393、417–448 行 | 导入 `golang.org/x/tools/present`。`initLessons` 筛选 `.article`，`parseLesson` 打开对应课程文件，用 `present.Context.Parse` 读取预处理后的内容，然后渲染文档各 Section。 |
| `base/internal/i18n/validate.go` 第 60–119、459–468 行 | Page 候选进入 `parseSinglePage`。解析之后进行源文与候选的 directive、链接、代码、字体标记和 Section 结构对照。 |
| `base/internal/i18n/catalog.go` 第 108–115、120–168、390–393 行 | 从 Tour article 生成发布 Section，逐页解析并生成 Catalog，`parseSinglePage` 委托给 `parsePresentPage`。解析粒度与“lesson content”相符。 |

| 相邻 key | 组合复核 |
| --- | --- |
| `site.translation_validation_intro` | 已说明每次发布前检查。新句开头承接这项既有时序。 |
| `site.validation_page_unit` | 完整课程 Page 是翻译单元，和新句说明的课程内容解析互相补充。 |
| `site.validation_present` | 点明解析器 `present` 及其输入 Tour 课程内容。 |
| `site.validation_structure` | 单列与官方源内容的结构比较，与解析动作区分清楚。 |
| `site.validation_render` | 已渲染页面的发布前检查仍是独立步骤。 |
| `site.validation_examples` | 带有可翻译自然语言注释的 Go Example 进入自己的校验流程，可以和 Page 内容解析并列阅读。 |
| `site.workflow_review` | 流程卡说明解析 present 内容、与官方源对照并检查渲染与 Example，和新句对象一致。 |
| `site.workflow_publish` | 流程卡在 canonical ready 内容基础上另行说明 projection、生产二进制、`release.json` 及 `SHA256SUMS`。检查时序与发布产物职责一致。 |

## 技术与语言判断

- **解析对象准确。** “the tour’s lesson content” 能同时覆盖 Tour article 装载和 Page 校验中的内容解析，符合原 F03 的修订条件。
- **发布语境准确。** “Before each release” 是时间状语，与现有首页的逐发布检查叙述一致。句子表达的是已有内容检查，未增加每次发布必须重新翻译、另跑新检查或额外保证结果的承诺。
- **英文自然清晰。** 时间状语、主语、动词与宾语关系明确。小写 `present` 对应包名及流程卡已有用法，`tour’s` 的所有格为英文纯文本，适合列表句式。
- **同类核对完成。** 将全部 118 条新旧文本及首页相邻的验证和发布文案对照，未发现其他把发布件当成 `present` 输入的实例，也未见本次改动带来的流程语义冲突。

## 新增 findings 与范围外交接

本轮授权范围内新增 findings 为 0。

原报告中的 F01（第 99–106 行，`module.basics.description`）与 F02（第 108–115 行，`module.using_tour.description`）属于项目自有共享英文目录文案。原报告分别记录了 Basics 卡片句法衔接问题和导览卡片悬空枚举问题。此次两项 candidate 消息均与原件逐字相同，沿用其已有发现记录，交 Coordinator 按各自授权范围处理。

本结论只绑定当前共享英文 `en.json` 的候选 SHA-256 和获批的 `site.validation_present.text`。原 en-GB Stage A 报告的历史决定为 `failed`，其 Locale Surface 结论属于原审核。共享英文 Course SEO `canonical-en-005` 的 `passed` 为既有交接事实。本轮证据为附件源码及文案组合审核，正式安装、登记、Git、预览和发布均为 NOT_RUN。

## 最终决定

```text
RESULT=PASS
MESSAGE_COUNT=118
CHANGED_COUNT=1
PRESERVED_COUNT=117
F03_CLOSURE=CLOSED
FINDING_COUNT=0
DECISION=passed
```

共享英文 F03 已按原条件关闭。本次审核在交付 Markdown 后结束，证据交 Coordinator / Architecture 接收。
