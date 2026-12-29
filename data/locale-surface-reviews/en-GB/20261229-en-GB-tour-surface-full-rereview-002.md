# en-GB Tour Surface Stage A 完整独立复评

| 字段 | 实际值 |
| --- | --- |
| Review ID | `20261229-en-GB-tour-surface-full-rereview-002` |
| Previous Review ID | `20261229-en-GB-tour-surface-full-rereview-001`，原结论 failed |
| 项目 / locale / package | `shuijingwan/go-tour-i18n` / `en-GB` / `tour-v1` |
| Reviewer session | `chatgpt-work-en-GB-reviewer-20261228-001` |
| Generation session | `01a2bb68-5d3d-7560-b79c-32f424caae08` |
| 日期 | 2026-12-29（Asia/Shanghai） |
| 实际模型与推理 | GPT-6.2 Sol / Extra High（xhigh），依据维护者对本 Reviewer 会话界面选择器的核实 |
| Reviewed commit | `01bc6c9b6c7c4ecccc1d6093ad11c1530a5c8648`，维护者提供的导出 HEAD |
| Working-tree identity | 本轮冻结 ZIP 与 review package，范围含未提交的正式工作树语言资产 |
| Stage A decision | **passed** |
| issues | 本地阻断 0。F01、F02 的上游问题仍可见。 |

Reviewer 与所列 Generation session 独立，本会话承担独立语言审核。对 F01–F07 的复核绑定本轮新 Review ID 和冻结输入。上一轮原始 failed 报告保留为历史证据。

## Mandatory Preflight 与 Input Gate

**DOCS_CHECK = PASS · DOCS_READ = 8/8 · MISSING = none · INPUT_GATE = PASS**

当前性依据维护者 Local Terminal 回传的 `stage=bundle-prepare task=tour-surface result=PASS stop=independent_reviewer mutation=none completed=bundle_current,bundle`。Reviewer Bundle、审核 package 和 Course Metadata 均为 schema v2，locale 为 en-GB。

| 文件 | 字节 | 实际 SHA-256 |
| --- | --- | --- |
| en-GB-tour-surface-full-rereview-002.zip | 1297060 | `71808df22d335b619e14ee43aaff866311cac494e7901e44730f72fbddf95dbe` |
| `manifest.json` | 2314 | `e3a8b4750853795f4465d53a9871f824aafe4963b7ce6f7c0a1c6df3de14490f` |
| `surface-review.json` | 756261 | `ba41934c76953d27d0cfc8ef23c3b56772a566d6484a258cdc307d4a2518d2a7` |
| `machine/language-review-candidates.json` | 205479 | `372af0b7582e9857f1ab8c3449269a9a625c75b027e1a0a392ca27ed34dd2246` |
| `20261229-en-GB-tour-surface-full-rereview-001.md`，历史 finding 对照 | 69159 | `130c686d284b8e7881faa8ad06bd27156813f060dc3e888e0977e0f364c27ced` |

已核验 ZIP CRC、实际 11 个成员的精确集合、唯一成员路径、成员大小及 SHA-256、JSON 严格解码及 UTF-8 全文。manifest 绑定 package、独立 attention 和 8 份 authority。attention 独立成员与 package 内嵌对象一致。历史原始报告已按用户给定的 69,159 字节及 SHA-256 核实。

| 已读 authority | 字节 | SHA-256 | 适用条款 |
| --- | --- | --- | --- |
| `docs/LANGUAGE_DEFECT_EXHAUSTION.md` | 24112 | `fdc1e955f847463f6ab661360aa3e50f193db74e3e6b95d323ce022e8f90d071` | 全量 attention 与候选处理 |
| `AGENTS.md` | 29102 | `2191ba49ff53913415d54e3d4c6cdcbbf41e94d11df771af895191f707230afc` | 角色分离、正式输入与阶段边界 |
| `docs/WORKFLOW_HANDOFF.md` | 69731 | `ab381d0471ed5c6f406395f4151a3ca5616acc72f13ad6455f162cb365d3ebf6` | 上游原文与本地质量责任 |
| `docs/CHATGPT_LANGUAGE_GENERATION.md` | 41321 | `b088d54acbfed7f77b313ce5ff6b083dc007202221cfa89960fb391609ed9157` | Generation 与 Reviewer 独立性 |
| `docs/COURSE_SEO_METADATA.md` | 51337 | `0a7460b572ad877a9f32b81c563caf7811e17282dc8c17f60161e82814cd000f` | canonical 语义范围与 source/ready target 全文 |
| `docs/GLOSSARY_REVIEW.md` | 16907 | `cd451401ae80effa89dde2df2352dc0a35d36612119f7e370e6f79b11efdf884` | 当前统一术语 authority 及职责 |
| `docs/LOCALE_SURFACE_REVIEW.md` | 40061 | `7531b0ca5b34a9b08ffd53a60195afb62224562e6dbb5a403459b8df643814e0` | Stage A 范围、Evidence 与缺陷回流 |
| `docs/TRANSLATION_QUALITY_REVIEW.md` | 58471 | `7e27b718a3ad24c57e3e2e0d75a5dca87947d17ee8fd45ab2e6fc9aa314cf1be` | TU 评级边界及 Present 可见内容 |

已读取完整 `surface-review.json`、`machine/language-review-candidates.json`、包内 glossary 及其对应上下文。Glossary 合计 49 条，mandatory 8、preferred 39、forbidden 0、keep 2。

## 正式工作树输入身份

| 输入 | SHA-256 |
| --- | --- |
| `internal/tour/ui/en.json` | `161bdeb0f2fa9fc9e4cbef59b11407411b681a51bc58276e6b4c52bba716f33c` |
| `internal/tour/ui/en-GB.json` | `d3b96243d1e0a2d913d8475491dfb76ee922c3f5c1522b0ac448d776839976ff` |
| `locales/en-GB/glossary.yaml` | `bd6ef61add6de5c6f56372d24eee09c0cf581c39a39ee353a8007dd87014393a` |
| `locales/en-GB/article-metadata.json` | `e664713d9fa2c82e54e1a955441cac1db953ed313bad04776ae9102187d910c8` |
| `locales/en-GB/course-metadata.json` | `b2e29685ea4e3b6dff8caba2b8425e10862a0dab0fbdd643e15b6d8e2c2d6587` |
| `data/course-seo/source-descriptions.json` | `e82c86ad86353161a5f1c23ee1e52fdf35df2113680d5ca27f53e4ccd96cc581` |
| `共享英文 Course SEO review authority` | `b1dac7b1687f9a7fb0d8274b853fe63c40b387d440035fc8592fd0cc39574919` |
| `Tour catalog/source identity` | `649ffa97875e8f54eb2c77f4fd82eb1d9ee73d9c8a532a82dbd3522560ee3871` |
| `internal/tour/languages.go` | `4d25c9c1883b1475b14a4f2b90c9d4acde272da263881e1d6e9f1c8bfc0fd345` |
| `locale registry/profile review projection` | `5b6c45203c06d9d582fc391331a659124239b653184dfd1ba3936a2faede3959` |
| `internal/tour/project.go` | `a38fdfd1e577cdfc8f28edae0a8a6b97cb0cff03ed00967b221982310bda3f5e` |
| `internal/tour/seo.go` | `dc09d40a9c4a0d3aa9f9699b85a684feb104cb3642b71bca1f08750220397a64` |
| `Production public identity projection` | `6a4d6fbb18e3aa791c33fac95760db9e7ebd9da2212985cefbc277d3ae1eb78b` |
| `locales/en-GB/locale.json`，language attention policy 绑定 | `34ecc9edffe066d3919898e7021664be2ad64b5e53122c3ade21b03983fa7b28` |
| Language attention implementation identity | `9d3448e203a36c0eb2b9406c642a4cf2ccbc6609d59323b8a059ff76d26265f7` |

整文件身份取自冻结导出器。内嵌 glossary、22 个 Other source_text 及 103 个 Page source、ready target 和 canonical description 的 SHA-256 均已逐一回算。103 个公开课页 route 唯一。11 个 SEO 条目记录当前 glossary provenance，92 个条目保留历史 glossary provenance。本轮对全部 103 条应用当前术语判断。

已回算 public identity 投影。绑定值为 `en-GB`、`en-gb-go-dev.shuijingwanwq.com`、`https://en-gb-go-dev.shuijingwanwq.com/`。Production 验收为 NOT_RUN。

## 全量审核范围与结果

| 类别 | 实审 / inventory | Stage A 结果 |
| --- | --- | --- |
| UI catalog | 118/118 | 113 plain、5 rich。本地阻断 0。 |
| Article metadata | 7/7 | 完整 title 与 subtitle。Welcome 上游标点单列。 |
| Course SEO | 103/103 | 完整 source、canonical description、ready target、当前 glossary、localized description。F04–F07 闭合。 |
| Other surfaces | 22/22 | 完整正式 source_text、context、UI reference 与实际消费语境。 |
| TU Page 组合 | 103/103 | 按 route 对照 Article、UI、其他 surface、SEO 和正文。 |
| TU Example 组合 | 19/19 | 完整 Go source/target、教学注释及与 Page 的组合。 |
| Language Attention | 421/421 | 全部关联到完整 source/target。 |

资产和 TU 组合上下文合计 372 项，未审 0。Course SEO 和 TU Page 分别检查。TU 组合检查遵循 Stage A 的边界。

同类检查覆盖 118 个 key 的地区用字、大小写、技术身份、占位符与 rich 结构，7 份 Article 题名和副标题，以及 103 个 SEO 描述的技术定义、语义扩展、重复、route 和课程导航。目录检查覆盖五个模块的 rich text、七个子课和目录 SEO。未发现同类的新本地缺陷。

Compatibility 统计来自维护者提供的 451 compatible、24 affected。24 项为 22 个 Other surface 和 `site.browser_title`、`site.development_log`。已逐项核对当前实际内容。两个 key 分别由 `home.tmpl:5`、`home.tmpl:56` 消费，均使用 glossary 保留的历史 Tour 项目全称。课程名 `A Tour of Go` 继续用于对应课页和目录。

## `/tour/list` 专项 · passed

目录 H1、浏览器标题及 SEO description 独立对应。`internal/tour/tour.go:212–241` 读取目录字段，`internal/tour/tour.go:732–749` 注入模块文案。`_content/tour/static/js/values.js:15–41` 提供五模块与实际子课顺序。`_content/tour/static/partials/list.html:4–15` 先呈现富文本，再列出子课的题名、摘要和入口。已核对七份 Article、链接的 label 与 href、目录及页边课程导航。

| 模块 ID | title/description key 前缀 | 子课顺序 | 组合结果 |
| --- | --- | --- | --- |
| `mechanics` | `module.using_tour` | welcome | 官方原有组合见 F02 / U02。 |
| `basics` | `module.basics` | basics → flowcontrol → moretypes | 官方原有句法问题见 F01 / U01。 |
| `methods` | `module.methods` | methods | 标题、说明及子课讲授范围对应。 |
| `generics` | `module.generics` | generics | 标题、类型参数说明及子课相符。 |
| `concurrency` | `module.concurrency` | concurrency | 标题、goroutine/channel 说明及子课相符。 |

F01、F02 的可见问题仍存在。官方模块数据已有相同文案、Go 链接和课程分组。官方模板也在模块说明之后列出子课，本项目对 H1 的本地化没有改变该顺序。冻结 source 与 target 保持两处官方问题的既有范围，且这些位置无独立 en-GB 义务。归属证据足以结清本轮判断。

公开来源用于归属追踪，Issue 仅证明已有反馈。证据为 [Go 官方模块数据](https://go.googlesource.com/website/+/HEAD/_content/tour/static/js/values.js)（blob adce8459be3d8a05dc00f6739f90aea29b65cf8e）、[Go 官方列表模板](https://go.googlesource.com/website/+/HEAD/_content/tour/static/partials/list.html)（blob 9d3bd3b616603e2d2c7ddd5b84602d2b8fabc9a4）、[Go 官方 Welcome Article](https://go.googlesource.com/website/+/HEAD/_content/tour/welcome.article) 与 [Go Issue #84476](https://github.com/golang/go/issues/84476)。

## 历史 F01–F07 逐项复核

依据 WORKFLOW_HANDOFF.md 的责任边界复核。F01、F02 以来源证据完成归属结清。F03–F07 以当前实际修订闭合。

### F01 · `module.basics.description`

- **原始问题**　两段开场存在断裂的语法衔接，上一轮将其归为项目自有 UI。
- **来源与责任**　官方 Tour 原有，当前 catalog 将原文移入 rich key。
- **当前依据与独立判断**　当前两个 catalog 字面相同，且与官方模块文案的两段和 HTML 结构相符。官方及本地卡片后都接 basics、flowcontrol、moretypes。原句法问题仍可见，项目未增加或放大，英式英语在此没有独立地区义务。
- **结论**　归属结清，本地阻断 0，单列 U01。

| 正式定位 | 当前英文 source / canonical description | 当前 en-GB target / localized description |
| --- | --- | --- |
| `module.basics.description` | `<p>The starting point, learn all the basics of the language.</p><p>Declaring variables, calling functions, and all the things you need to know before moving to the next lessons.</p>` | `<p>The starting point, learn all the basics of the language.</p><p>Declaring variables, calling functions, and all the things you need to know before moving to the next lessons.</p>` |

### F02 · `module.using_tour.description`

- **原始问题**　卡片末尾 mainly: 悬空，下接导览课而非语言特性清单，上一轮将其归为项目组合缺陷。
- **来源与责任**　官方 Tour 的原文及目录组合，当前 catalog 与本地列表忠实保留。
- **当前依据与独立判断**　已分别比对官方模块数据、官方列表模板和当前被冻结的本地 JS、模板、Article。当前与官方均为 Using the tour → Welcome!，其他 Go 特性模块都为同级。富文本 Go 链接的 href 及 label 一致。悬空引导仍可见，当前组合没有扩大，未见独立 en-GB 义务。
- **结论**　归属结清，本地阻断 0，单列 U02。

| 正式定位 | 当前英文 source / canonical description | 当前 en-GB target / localized description |
| --- | --- | --- |
| `module.using_tour.description` | `<p>Welcome to a tour of the <a href="https://go.dev">Go programming language</a>. The tour covers the most important features of the language, mainly:</p>` | `<p>Welcome to a tour of the <a href="https://go.dev">Go programming language</a>. The tour covers the most important features of the language, mainly:</p>` |

### F03 · `site.validation_present`

- **原始问题**　旧文案把整个 release 说成 Present 的解析对象。
- **来源与责任**　项目自有共享英文 UI，en-GB 对应更新。
- **当前依据与独立判断**　首页验证列表实际读取此 key。新版明确以课程 lesson content 为解析对象，时间语境是每次发布之前。与 .article 装载、present 解析及相邻渲染和结构检查逻辑一致。
- **结论**　修订闭合，无本地阻断。

| 正式定位 | 当前英文 source / canonical description | 当前 en-GB target / localized description |
| --- | --- | --- |
| `site.validation_present` | Before each release, present parses the tour’s lesson content. | Before each release, present parses the tour’s lesson content. |

### F04 · `basics/10`

- **原始问题**　旧 SEO 将带隐式类型的 var 声明写成所谓 implicit var declarations。
- **来源与责任**　项目自有共享英文 Course SEO，en-GB 对应更新。
- **当前依据与独立判断**　新版明确在函数内用 := 做短变量声明，替代省略显式类型的 var 声明，并指出两种写法都从初值推断类型。与当前完整 Page 及 ready target 的示例、标识符和作用域一致。正文原措辞另见 U05。
- **结论**　修订闭合，无本地阻断。

| 正式定位 | 当前英文 source / canonical description | 当前 en-GB target / localized description |
| --- | --- | --- |
| `basics/10` | Inside a function, use := for a short variable declaration in place of a var declaration that omits the type. In both forms, Go infers the type from the initial value. | Inside a function, use := for a short variable declaration in place of a var declaration that omits the type. In both forms, Go infers the type from the initial value. |

### F05 · `basics/14`

- **原始问题**　旧 SEO 把三个示例扩写成无类型数值常量的通用分类。
- **来源与责任**　项目自有共享英文 Course SEO，en-GB 对应更新。
- **当前依据与独立判断**　新版只陈述 typed value 推断以及 42、3.142、0.867 + 0.5i 三个正文示例，分别匹配 int、float64、complex128。没有把示例写成穷尽规则。正文旧 precision 说法见 U07。
- **结论**　修订闭合，无本地阻断。

| 正式定位 | 当前英文 source / canonical description | 当前 en-GB target / localized description |
| --- | --- | --- |
| `basics/14` | See how Go infers a variable’s type from a typed value and how the untyped constants 42, 3.142, and 0.867 + 0.5i default to int, float64, and complex128, respectively. | See how Go infers a variable’s type from a typed value and how the untyped constants 42, 3.142, and 0.867 + 0.5i default to int, float64, and complex128, respectively. |

### F06 · `methods/9`

- **原始问题**　旧 SEO 将基本接口的方法签名概括为所有接口的定义。
- **来源与责任**　项目自有共享英文 Course SEO，en-GB 对应更新。
- **当前依据与独立判断**　新版限于示例中 *Vertex、Vertex 与 Abser 的比较，以 Abs 的 method set 归属解释区别。与 Page 和完整 interfaces.go 的接收者及反例相符。正文概述另见 U14。
- **结论**　修订闭合，无本地阻断。

| 正式定位 | 当前英文 source / canonical description | 当前 en-GB target / localized description |
| --- | --- | --- |
| `methods/9` | See why *Vertex implements the Abser interface but Vertex does not. The required Abs method belongs to the method set of *Vertex alone. | See why *Vertex implements the Abser interface but Vertex does not. The required Abs method belongs to the method set of *Vertex alone. |

### F07 · `basics/17,generics/3`

- **原始问题**　旧 SEO 增加了完成标记或确认的前置操作。
- **来源与责任**　项目自有共享英文 Course SEO，en-GB 两页均更新。
- **当前依据与独立判断**　两个新版描述告知完成状态，只引导去目录或下一课。完整 source 与 target 也仅有完成提示和相应导航。两页的 route、课节主题和操作顺序相符。
- **结论**　两个实例均修订闭合，无本地阻断。

| 正式定位 | 当前英文 source / canonical description | 当前 en-GB target / localized description |
| --- | --- | --- |
| `basics/17` | You’ve finished the lesson on Go basics. You can go on to the next lesson or return to the module list to pick another topic. | You’ve finished the lesson on Go basics. You can go on to the next lesson or return to the module list to pick another topic. |
| `generics/3` | The lesson on generics is complete. What would you like to learn next? Browse the module list or go straight to the next lesson. | The lesson on generics is complete. What would you like to learn next? Browse the module list or go straight to the next lesson. |

PREVIOUS_FINDINGS_REVIEWED_COUNT = 7 · PREVIOUS_FINDINGS_REMAINING_COUNT = 0（本地） · NEW_FINDING_COUNT = 0 · FINDING_COUNT = 0。

## UI catalog 逐项记录

每项完整比较 source 与目标。115 个 key 文本相同，3 个 key 有地区拼写差异。已核对 plain/rich 类型、占位符、标签、链接和相邻文案。

| UI key | kind | 本轮结论 | 核对依据 |
| --- | --- | --- | --- |
| `editor.format` | plain | 通过 | 格式化动作，保持 Format 和快捷键说明对应 |
| `editor.imports` | plain | 通过 | Imports 选项，控制格式化时的导入处理 |
| `editor.kill` | plain | 通过 | Kill 对应中止当前程序及运行中状态 |
| `editor.off` | plain | 通过 | Off 与 Syntax、Imports 的关闭状态组合 |
| `editor.on` | plain | 通过 | On 与 Syntax、Imports 的开启状态组合 |
| `editor.reset` | plain | 通过 | Reset 对应恢复当前示例代码 |
| `editor.run` | plain | 通过 | Run 对应交互执行及正文教学按钮 |
| `editor.syntax` | plain | 通过 | Syntax 对应语法高亮，状态标签分开 |
| `error.not_found` | plain | 通过 | 404 状态与未找到页面相符 |
| `execution.build_failed` | plain | 通过 | Go build 诊断对象与运行停止一致 |
| `execution.communication_error` | plain | 通过 | AJAX 通信失败分支的完整消息 |
| `execution.exited` | plain | 通过 | 正常退出时的独立句 |
| `execution.exited_with_status` | plain | 通过 | 唯一 {status}，句末标点与退出码组合自然 |
| `execution.test_failed` | plain | 通过 | 唯一 {count}，单数符合 1 test |
| `execution.tests_failed` | plain | 通过 | 唯一 {count}，复数符合多个测试 |
| `execution.tests_passed` | plain | 通过 | 全部测试通过的系统提示 |
| `execution.timed_out` | plain | 通过 | 超时与正常退出及状态码的文案区分清楚 |
| `execution.vet_failed` | plain | 通过 | Go vet 的技术身份、大小写和动作相符 |
| `execution.waiting` | plain | 通过 | 等待远端，运行与格式化的共用状态 |
| `feedback.context` | plain | 通过 | 备用反馈表单的上下文标签 |
| `feedback.issue_body` | plain | 通过 | 备用反馈表单保留问题标题和可选代码的指引 |
| `feedback.issue_title` | plain | 通过 | 预填标题只用于备用分支，当前项目通用反馈入口不消费它 |
| `feedback.open` | plain | 通过 | 当前反馈按钮及可访问名称准确指出 GitHub Issues |
| `footer.development_log` | plain | 通过 | 页脚条件性项目开发日志入口 |
| `footer.github` | plain | 通过 | 品牌名和链接目的保留 |
| `footer.home` | plain | 通过 | 首页图片及页脚链接的一致可访问名称 |
| `footer.unofficial` | plain | 通过 | 维护者和非官方社区身份保持 |
| `header.about_project` | plain | 通过 | 项目说明按钮与首页目的吻合 |
| `image.equivalent_binary_trees` | plain | 通过 | 两树节点、左右次序、序列和重复值彼此对应 |
| `module.basics.description` | rich | 通过 · U01 | 上游句法问题忠实继承，详见 F01 和 U01 |
| `module.basics.title` | plain | 通过 | 三个基础课条目归组恰当 |
| `module.concurrency.description` | rich | 通过 | 并发简介涵盖 goroutine、channel 和 patterns |
| `module.concurrency.title` | plain | 通过 | 标题与 Article、课程及导航一致 |
| `module.generics.description` | rich | 通过 | 类型参数介绍与函数及结构体教学对应 |
| `module.generics.title` | plain | 通过 | 泛型模块标题与课程正文相符 |
| `module.methods.description` | rich | 通过 | methods 和 interfaces 的目标与两组教学相符 |
| `module.methods.title` | plain | 通过 | 与相应 Article 和导航语义一致 |
| `module.using_tour.description` | rich | 通过 · U02 | 官方原有 mainly: 与下接导览条目的落差，见 F02 和 U02 |
| `module.using_tour.title` | plain | 通过 | 导览模块与 Welcome 子课名区分清楚 |
| `navigation.next_page` | plain | 通过 | 符号箭头的下一页可访问名称，对应向前动作 |
| `navigation.previous_page` | plain | 通过 | 符号箭头的上一页可访问名称，对应向后动作 |
| `site.architecture_languages` | plain | 通过 | 共享工程和各 locale 维护边界清楚 |
| `site.architecture_playground` | plain | 通过 | 受控远端 Playground 和本机执行端点区分清楚 |
| `site.architecture_title` | plain | 通过 | 表明架构介绍范围 |
| `site.architecture_upstream` | plain | 通过 | 官方 commit 和可追溯 source baseline 对应 |
| `site.browser_title` | plain | 通过 · affected | 文档标题绑定旧 Tour 项目正式名与署名 |
| `site.community_version` | plain | 通过 | 社区译本标识与官方入口区分 |
| `site.continue_learning` | plain | 通过 | go.dev 继续学习链接明确 |
| `site.continue_learning_description` | plain | 通过 | 官方文档、教程、标准库及规范的学习扩展相符 |
| `site.continue_learning_title` | plain | 通过 | 学习扩展区标题和可见正文一致 |
| `site.course_pages` | plain | 通过 | 课程 Page 数量字段，与 Example 分开 |
| `site.current_language` | plain | 通过 | 当前语言标记与 locale profile 组合自然 |
| `site.current_projects` | plain | 通过 | 当前翻译项目卡片标签 |
| `site.development_environment` | plain | 通过 | 与开发时环境分支一一对应 |
| `site.development_log` | plain | 通过 · affected | 旧 Tour 项目名明确修饰开发日志入口 |
| `site.enter_tour` | plain | 通过 | 当前课程入口及目标相符 |
| `site.environment` | plain | 通过 | 开发环境标签和值构成 |
| `site.how_it_works` | plain | 通过 | 工作流说明标题明确 |
| `site.how_it_works_intro` | plain | 通过 | localisation 英式写法，术语结构保持 |
| `site.intro` | plain | 通过 | 首个可用语言指项目历史，当页选择器另列现有语言 |
| `site.issue_feedback` | plain | 通过 | 按当前配置指向 GitHub Issues |
| `site.language_versions` | plain | 通过 | 语言版本列表名清楚 |
| `site.latest_release` | plain | 通过 | 发布信息字段与时间显示匹配 |
| `site.no_affiliation` | plain | 通过 | authorised 英式拼写，保留三项非官方关系 |
| `site.official_upstream` | plain | 通过 | 上游正式项目链接标签 |
| `site.official_version` | plain | 通过 | 社区与官方 Tour 分区 |
| `site.open_official_tour` | plain | 通过 | 课程官方入口动词及对象清楚 |
| `site.operations_note` | plain | 通过 | 条件性广告运营说明与部署语境一致 |
| `site.project_links` | plain | 通过 | 项目链接集合标题 |
| `site.project_status` | plain | 通过 | 当前项目状态字段的聚合标题 |
| `site.source_code` | plain | 通过 | 源码链接语义和实际目的地对应 |
| `site.start_learning` | plain | 通过 | 首页课程学习入口 |
| `site.title` | plain | 通过 | 历史 Tour 项目名与首页及课程名各司其处 |
| `site.tour_description` | plain | 通过 | interactive introduction 对应当前课程 |
| `site.translation_validation` | plain | 通过 | 翻译与验证区名称和条目一致 |
| `site.translation_validation_intro` | plain | 通过 | 保留对原意和发布检查的项目说明 |
| `site.unofficial` | plain | 通过 | 维护者及社区身份自然组合 |
| `site.upstream_baseline` | plain | 通过 | 官方基线和链接的 commit 对象相符 |
| `site.upstream_commit_time` | plain | 通过 | 上游基线时间的标签与 profile 对应 |
| `site.validation_examples` | plain | 通过 | 可翻译注释和直接使用官方示例的策略 |
| `site.validation_page_unit` | plain | 通过 | 完整 Page 翻译单位定义明确 |
| `site.validation_present` | plain | 通过 · F03 | 解析对象现已明确为课程内容，见 F03 |
| `site.validation_render` | plain | 通过 | 呈现结果检查与发布前流程一致 |
| `site.validation_structure` | plain | 通过 | 页面结构与正式 source 对比的表述清楚 |
| `site.workflow_process` | plain | 通过 | 翻译、验证、审核及投影的顺序保留 |
| `site.workflow_publish` | plain | 通过 | localised 英式拼写，产物名称和校验含义保留 |
| `site.workflow_review` | plain | 通过 | present、渲染和 Example 验证对象清楚 |
| `site.workflow_title` | plain | 通过 | 保留项目的 TranslationUnit 技术名称 |
| `site.workflow_units` | plain | 通过 | Page、present.Section 和 .go 各自身份明确 |
| `support.address` | plain | 通过 | 支付地址字段，配合独立 Network |
| `support.advertising_title` | plain | 通过 | 广告运营提示标题 |
| `support.asset` | plain | 通过 | Asset 与 Network 分列 |
| `support.copied` | plain | 通过 | 复制成功反馈，配合 aria-live |
| `support.copy_address` | plain | 通过 | 地址复制动作及可访问名称 |
| `support.copy_reference` | plain | 通过 | 支持附言复制动作清楚 |
| `support.copy_uid` | plain | 通过 | UID 复制动作清楚 |
| `support.intro` | plain | 通过 | 自愿支持的范围和用途保留 |
| `support.minimum_deposit` | plain | 通过 | 接收端最低限额字段 |
| `support.network` | plain | 通过 | 网络与资产区分 |
| `support.platform_help` | plain | 通过 | 同平台内部 UID 转账语境准确 |
| `support.platform_title` | plain | 通过 | 标明平台内转账是可选项 |
| `support.reference_help` | plain | 通过 | 支持附言及适用条件相符 |
| `support.reference_label` | plain | 通过 | 附言字段及复制入口相符 |
| `support.section_title` | plain | 通过 | 运营费用及支持的章节含义 |
| `support.translation_title` | plain | 通过 | 自愿支持当前语言版本 |
| `support.uid` | plain | 通过 | 平台 UID 标识保持 |
| `support.usdc_network_only` | plain | 通过 | 币种和指定网络准确保留 |
| `support.usdt_network_only` | plain | 通过 | 币种和指定网络准确保留 |
| `support.wrong_network_warning` | plain | 通过 | 保留损失的条件性风险措辞 |
| `theme.dark` | plain | 通过 | 深色模式状态 |
| `theme.light` | plain | 通过 | 浅色模式状态 |
| `theme.system` | plain | 通过 | 系统主题状态 |
| `theme.toggle` | plain | 通过 | 切换主题的可访问名称 |
| `toc.title` | plain | 通过 | 目录按钮及课程边界出口用词一致 |
| `tour.list_description` | plain | 通过 | 目录 SEO 文案覆盖模块和课节 |
| `tour.list_heading` | plain | 通过 | 可见 H1 与课程目录目的相符 |
| `tour.list_title` | plain | 通过 | 浏览器题名区分课程目录及课程官方名 |
| `tour.title` | plain | 通过 | 课程名与项目名区分 |

## Article metadata 逐项记录

| Article | 正式路径 | 本轮结论 | title / subtitle 与组合核对 |
| --- | --- | --- | --- |
| `basics.article` | `_content/tour/basics.article` | 通过 | Basic components 与 Basics 模块的包、变量及函数入口一致，保留计算机 program |
| `concurrency.article` | `_content/tour/concurrency.article` | 通过 | 课程语境覆盖并发结构，接入 goroutines 和 channels |
| `flowcontrol.article` | `_content/tour/flowcontrol.article` | 通过 | 保留 for、if、else、switch、defer 及教学顺序 |
| `generics.article` | `_content/tour/generics.article` | 通过 | 类型参数贯穿函数、类型两项主题 |
| `methods.article` | `_content/tour/methods.article` | 通过 | behaviour 英式调整准确，方法与接口标题同模块及页面配合 |
| `moretypes.article` | `_content/tour/moretypes.article` | 通过 | 标题点明 struct/slice/map，副标题还保留数组 |
| `welcome.article` | `_content/tour/welcome.article` | 通过 · U23 | Welcome! 指向实际导览，副标题冒号原样继承，见 U23 |

## Course SEO 和 Page 组合逐项记录

每行绑定 Page ID 和 route。已完整对照英文 Page source、canonical English description、ready en-GB Page、当前 glossary 与 localized description，并检查正文、Article、导航、SEO 和示例的组合。103 条 localized description 中 88 条与 canonical 文本一致，15 条有地区词形差异。

| Page ID | Route | Course SEO | TU 组合 | 核对依据 |
| --- | --- | --- | --- | --- |
| `welcome/1` | `/welcome/1` | 通过 | 已核对 | 掌握目录、Run、Format 与快捷键。示例用远程执行 |
| `welcome/2` | `/welcome/2` | 通过 | 已核对 | 14 项语言链接与描述相符，Go in other languages 及 press 目标表达合适 |
| `welcome/4` | `/welcome/3` | 通过 | 已核对 · U03 | 安装独立版及离线教学，public route 与 Page ID 分别核对 |
| `welcome/5` | `/welcome/4` | 通过 | 已核对 | 沙箱、确定性时间与限制均来自正文 |
| `welcome/3` | `/welcome/5` | 通过 | 已核对 | 课程完成，目录或下一课两条导航均可选 |
| `basics/1` | `/basics/1` | 通过 | 已核对 | package main 与 import path 配套，organised 为地区选择 |
| `basics/2` | `/basics/2` | 通过 | 已核对 | 带括号的 factored import 对应示例 |
| `basics/3` | `/basics/3` | 通过 | 已核对 · U04 | 包级导出和 math.Pi 示例，SEO 保留包外可见性语境 |
| `basics/4` | `/basics/4` | 通过 | 已核对 | 零个或多个参数，类型跟在名字之后 |
| `basics/5` | `/basics/5` | 通过 | 已核对 | 连续的同型参数可省略重复类型 |
| `basics/6` | `/basics/6` | 通过 | 已核对 | swap 返回两个字符串 |
| `basics/7` | `/basics/7` | 通过 | 已核对 | 命名结果、裸 return 与短函数的可读性 |
| `basics/8` | `/basics/8` | 通过 | 已核对 | var 的类型位置与包级和函数级范围 |
| `basics/9` | `/basics/9` | 通过 | 已核对 | initializer 的类型推断，SEO 使用 initialise、initialiser |
| `basics/10` | `/basics/10` | 通过 · F04 | 已核对 · U05 | F04 已修，显式 var 省略类型与 := 的初值推断完整 |
| `basics/11` | `/basics/11` | 通过 | 已核对 | 类型分类与整型尺寸提醒，无额外类型承诺 |
| `basics/12` | `/basics/12` | 通过 | 已核对 | 各类型的零值及无初值条件 |
| `basics/13` | `/basics/13` | 通过 | 已核对 · U06 | SEO 限定数值转换，保留正文示例 |
| `basics/14` | `/basics/14` | 通过 · F05 | 已核对 · U07 | F05 已修，typed value 与三个具体 untyped 常量一一对应 |
| `basics/15` | `/basics/15` | 通过 | 已核对 | 常量分类及不能使用 := 的约束 |
| `basics/16` | `/basics/16` | 通过 | 已核对 | 高精度常量与上下文所要求类型 |
| `basics/17` | `/basics/17` | 通过 · F07 | 已核对 | F07 对应完成状态及下一课或目录的选择 |
| `flowcontrol/1` | `/flowcontrol/1` | 通过 | 已核对 | for 的三部分、作用域及花括号，对应 initialisation |
| `flowcontrol/2` | `/flowcontrol/2` | 通过 | 已核对 | 保留条件，省略 init 和 post |
| `flowcontrol/3` | `/flowcontrol/3` | 通过 | 已核对 | while 类比与分号省略，通过示例验证 |
| `flowcontrol/4` | `/flowcontrol/4` | 通过 | 已核对 | 省略循环条件的无限循环 |
| `flowcontrol/5` | `/flowcontrol/5` | 通过 | 已核对 | if 条件不需括号，块需要花括号 |
| `flowcontrol/6` | `/flowcontrol/6` | 通过 | 已核对 | if short statement 的变量范围 |
| `flowcontrol/7` | `/flowcontrol/7` | 通过 | 已核对 | 同一 if 内 else 的可见性 |
| `flowcontrol/8` | `/flowcontrol/8` | 通过 | 已核对 | 迭代平方根、收敛条件和初值试验 |
| `flowcontrol/9` | `/flowcontrol/9` | 通过 | 已核对 · U08 | switch 的默认终止规则及 case 表达式 |
| `flowcontrol/10` | `/flowcontrol/10` | 通过 | 已核对 · U09 | 从上至下直到命中，f 不一定执行 |
| `flowcontrol/11` | `/flowcontrol/11` | 通过 | 已核对 | 无条件 switch 对应 switch true |
| `flowcontrol/12` | `/flowcontrol/12` | 通过 | 已核对 | defer 的参数即刻求值，调用延至外层函数返回时 |
| `flowcontrol/13` | `/flowcontrol/13` | 通过 | 已核对 | 栈的 LIFO 调用时序 |
| `flowcontrol/14` | `/flowcontrol/14` | 通过 | 已核对 | 完成后两个现有去向，未添确认动作 |
| `moretypes/1` | `/moretypes/1` | 通过 | 已核对 | 指针取址与解引用，nil 和没有指针算术 |
| `moretypes/2` | `/moretypes/2` | 通过 | 已核对 | struct 由字段组成 |
| `moretypes/3` | `/moretypes/3` | 通过 | 已核对 | 点语法访问字段 |
| `moretypes/4` | `/moretypes/4` | 通过 | 已核对 | 结构体指针可隐式解引用字段 |
| `moretypes/5` | `/moretypes/5` | 通过 | 已核对 | 按字段名及任意顺序初始化，& 得指针 |
| `moretypes/6` | `/moretypes/6` | 通过 | 已核对 | 数组定长，长度进入类型 |
| `moretypes/7` | `/moretypes/7` | 通过 | 已核对 | slice 视图与半开范围 |
| `moretypes/8` | `/moretypes/8` | 通过 | 已核对 | 共享底层数组的写入可观察性 |
| `moretypes/9` | `/moretypes/9` | 通过 | 已核对 | slice 字面量省略数组长度 |
| `moretypes/10` | `/moretypes/10` | 通过 | 已核对 · U10 | 省略界限与被切对象长度的关系 |
| `moretypes/11` | `/moretypes/11` | 通过 | 已核对 | len、cap 和再次切片的容量条件 |
| `moretypes/12` | `/moretypes/12` | 通过 | 已核对 | nil slice，len 和 cap 为零且没有底层数组 |
| `moretypes/13` | `/moretypes/13` | 通过 | 已核对 | make 的分配和容量参数 |
| `moretypes/14` | `/moretypes/14` | 通过 | 已核对 | 元素是 slice 的数据结构，棋盘例相符 |
| `moretypes/15` | `/moretypes/15` | 通过 | 已核对 · U11 | append 只在现有空间不足时换底层数组 |
| `moretypes/16` | `/moretypes/16` | 通过 | 已核对 | range 可以遍历 map。副本及索引用于 slice |
| `moretypes/17` | `/moretypes/17` | 通过 | 已核对 | 空白标识符及只取索引的 slice 示例 |
| `moretypes/18` | `/moretypes/18` | 通过 | 已核对 | 二维 unsigned byte、greyscale 及生成练习对应 |
| `moretypes/19` | `/moretypes/19` | 通过 | 已核对 | nil map 的读写限制和 make |
| `moretypes/20` | `/moretypes/20` | 通过 | 已核对 | map 的显式 key 与初始化，Initialise |
| `moretypes/21` | `/moretypes/21` | 通过 | 已核对 | 具名元素类型时省略重复类型，例题范围明确 |
| `moretypes/22` | `/moretypes/22` | 通过 | 已核对 | 映射增删查与双值区分缺键 |
| `moretypes/23` | `/moretypes/23` | 通过 | 已核对 | WordCount 返回各词计数，未改分词条件 |
| `moretypes/24` | `/moretypes/24` | 通过 | 已核对 | 函数可作为变量、实参和结果 |
| `moretypes/25` | `/moretypes/25` | 通过 | 已核对 | 闭包的外部绑定及各实例独立状态 |
| `moretypes/26` | `/moretypes/26` | 通过 | 已核对 | 闭包依次生成 Fibonacci 数 |
| `moretypes/27` | `/moretypes/27` | 通过 | 已核对 | 已完成后选择另一模块或下一节 |
| `methods/1` | `/methods/1` | 通过 | 已核对 | 方法的 receiver 与无 class 的教学前提 |
| `methods/2` | `/methods/2` | 通过 | 已核对 | 等价的普通函数形式，SEO 使用 behaviour |
| `methods/3` | `/methods/3` | 通过 | 已核对 · U12 | 本包 receiver 类型和非 struct 的示例 |
| `methods/4` | `/methods/4` | 通过 | 已核对 | 值拷贝与指针修改，正文 behaviour |
| `methods/5` | `/methods/5` | 通过 | 已核对 | Abs、Scale 改为普通函数及编译，behaviour |
| `methods/6` | `/methods/6` | 通过 | 已核对 · U13 | SEO 明确保留可寻址前提和 &v 转换 |
| `methods/7` | `/methods/7` | 通过 | 已核对 | 值接收者的指针调用和解引用 |
| `methods/8` | `/methods/8` | 通过 | 已核对 | 可修改与少拷贝两个原因及一致选择接收者 |
| `methods/9` | `/methods/9` | 通过 · F06 | 已核对 · U14 | F06 已修，限于 Abser 与 Vertex、*Vertex 的实际方法集 |
| `methods/10` | `/methods/10` | 通过 | 已核对 | 普通方法接口的隐式实现及跨包解耦 |
| `methods/11` | `/methods/11` | 通过 | 已核对 | 具体值与类型及调用派发 |
| `methods/12` | `/methods/12` | 通过 | 已核对 · U15 | 非 nil 接口中持有 nil，示例方法接收者的对应关系 |
| `methods/13` | `/methods/13` | 通过 | 已核对 | 零接口的两部分缺失及调用错误 |
| `methods/14` | `/methods/14` | 通过 | 已核对 | any 与空接口保留技术身份 |
| `methods/15` | `/methods/15` | 通过 | 已核对 | 类型断言和双返回避免 panic |
| `methods/16` | `/methods/16` | 通过 | 已核对 · U16 | type switch 的具体类型与分支绑定 |
| `methods/17` | `/methods/17` | 通过 | 已核对 | Stringer 的格式化和显示用途 |
| `methods/18` | `/methods/18` | 通过 | 已核对 | IPAddr 与点分四段的输出要求 |
| `methods/19` | `/methods/19` | 通过 | 已核对 | return error 并与 nil 对比的流程 |
| `methods/20` | `/methods/20` | 通过 | 已核对 · U17 | 负输入和 Error 内递归的机制准确 |
| `methods/21` | `/methods/21` | 通过 | 已核对 | Reader 的字节、读取数、错误及 EOF |
| `methods/22` | `/methods/22` | 通过 | 已核对 | Read 的 ASCII A 与无限流要求 |
| `methods/23` | `/methods/23` | 通过 | 已核对 | Reader 包装及现有 ROT13 教学范围 |
| `methods/24` | `/methods/24` | 通过 | 已核对 | colour 为普通名词，ColorModel 和 color 为技术身份 |
| `methods/25` | `/methods/25` | 通过 | 已核对 · U18 | image.Image 方法及像素的 colour，标识符保持 |
| `methods/26` | `/methods/26` | 通过 | 已核对 | 完成后的目录或下节导航 |
| `generics/1` | `/generics/1` | 通过 | 已核对 | comparable 和相等性查找，正文 fulfils |
| `generics/2` | `/generics/2` | 通过 | 已核对 | 泛型单链表和元素类型参数 |
| `generics/3` | `/generics/3` | 通过 · F07 | 已核对 | F07 已修，完成状态与两个学习入口均有依据 |
| `concurrency/1` | `/concurrency/1` | 通过 | 已核对 | goroutine 参数求值时点及共享内存，synchronise |
| `concurrency/2` | `/concurrency/2` | 通过 | 已核对 | 通道阻塞与两个 goroutine 配合，behaviour |
| `concurrency/3` | `/concurrency/3` | 通过 | 已核对 | 开放缓冲通道满/空时的阻塞与容量 |
| `concurrency/4` | `/concurrency/4` | 通过 | 已核对 · U19 | 发送侧关闭、接收结果及耗尽已传值 |
| `concurrency/5` | `/concurrency/5` | 通过 | 已核对 | select 就绪分支与多分支时的随机选择 |
| `concurrency/6` | `/concurrency/6` | 通过 | 已核对 | default 提供非阻塞选择 |
| `concurrency/7` | `/concurrency/7` | 通过 | 已核对 · U20 | 两树形状、相同顺序及图像 alt 的组合 |
| `concurrency/8` | `/concurrency/8` | 通过 | 已核对 | Walk 通道序列和 Same 练习，保留步骤和预期值 |
| `concurrency/9` | `/concurrency/9` | 通过 | 已核对 | sync.Mutex、Lock、Unlock 与 defer 解锁 |
| `concurrency/10` | `/concurrency/10` | 通过 | 已核对 | 并发抓取、去重和共享缓存的条件建议，Parallelise |
| `concurrency/11` | `/concurrency/11` | 通过 | 已核对 | 后续资源与链接，保留标题的 Go 双关 |

## Example 组合逐项记录

19 项均按完整 Go source/target 对读，检查教学注释、Page 任务、保护标识及示例输出的组合。唯一地区用词差异在棋盘注释的 noughts-and-crosses。

| Example Unit ID | TU 组合 | 核对依据 |
| --- | --- | --- |
| `example:basics/numeric-constants.go` | 已核对 | Big 与 Small 的位移注释及结果准确 |
| `example:basics/type-inference.go` | 已核对 | change me 指向 v 的初值，可观察 %T 输出 |
| `example:concurrency/channels.go` | 已核对 | 并发求和两个分片，收发值的注释与代码一致 |
| `example:concurrency/exercise-equivalent-binary-trees.go` | 已核对 | Walk、Same stub 的注释与两页树练习相符 |
| `example:concurrency/exercise-web-crawler.go` | 已核对 · U21 | Fetch、Crawl 和去重 TODO 对应题目，旧注释问题见 U21 |
| `example:concurrency/mutex-counter.go` | 已核对 · U22 | 共享 map 的锁与返回值注释准确，完成等待见 U22 |
| `example:flowcontrol/if-and-else.go` | 已核对 | if 分支、else 和作用域之后的 v 示范准确 |
| `example:generics/index.go` | 已核对 | Index、comparable、命中索引和 -1 的说明一致 |
| `example:generics/list.go` | 已核对 | List[T] 的 singly-linked 注释对应 next 和 val |
| `example:methods/exercise-reader.go` | 已核对 | MyReader 的 TODO 与 ASCII A 无限读取练习对应 |
| `example:methods/exercise-stringer.go` | 已核对 | IPAddr、String 签名与点分四段要求对应 |
| `example:methods/interfaces-are-satisfied-implicitly.go` | 已核对 | T、I、M 展示隐式接口实现，注释保持 |
| `example:methods/interfaces.go` | 已核对 | Abser 样例中错误赋值是教学反例，标识符和注释完整 |
| `example:moretypes/append.go` | 已核对 | nil slice、增长和一次加多个元素的注释对应调用 |
| `example:moretypes/exercise-fibonacci-closure.go` | 已核对 | fibonacci stub 的返回函数和打印十项相符 |
| `example:moretypes/pointers.go` | 已核对 | 通过 *p 读写及重指向 j 的说明准确 |
| `example:moretypes/slice-len-cap.go` | 已核对 | 清空、扩展、丢前缀与 cap 练习相符 |
| `example:moretypes/slices-of-slice.go` | 已核对 | noughts-and-crosses 地区表达，二维棋盘及棋子不变 |
| `example:moretypes/struct-literals.go` | 已核对 | 具名和省略字段以及指针的注释对应字面量 |

## Other surface 逐项记录

以下 22 项全部属于维护者报告的 affected 范围。已对照完整 source_text、context、UI reference 和真实消费者。目录、首页和运行时以冻结模板及代码的实际绑定为准。

| Other surface ID | 正式路径 | 实际 source SHA-256 | 本轮判断及组合核对 |
| --- | --- | --- | --- |
| `language-registry-and-locale-profile` | `internal/tour/languages.go` | `4d25c9c1883b1475b14a4f2b90c9d4acde272da263881e1d6e9f1c8bfc0fd345` | 通过。en-GB 自称和英文名相同，无重复后缀。官方 en 单列，London 的 local time 和方向合适 |
| `tour-shell-and-runtime` | `internal/tour/tour.go` | `b68d696d259ddbc875190de61623329496e6b0069caf9413e2468e5d88f6113a` | 通过。目录、首页、课页和 404 分路，五模块的 UI bootstrap 与文章 parser 对应 |
| `production-runtime-transport` | `internal/tour/production.go` | `fe0d796a7bb9ac86818584fd69e7d2fdadbe6cac8f174798ae2453eca21c5463` | 通过。远端编译及格式诊断与前端通信错误有明确分工，production 禁用本地执行路由 |
| `project-visible-identity` | `internal/tour/project.go` | `a38fdfd1e577cdfc8f28edae0a8a6b97cb0cff03ed00967b221982310bda3f5e` | 通过。维护者、项目仓库、Go 上游、日志及国际支持对象的可见身份明确 |
| `seo-visible-identity` | `internal/tour/seo.go` | `dc09d40a9c4a0d3aa9f9699b85a684feb104cb3642b71bca1f08750220397a64` | 通过。origin、103 个提取描述和目录专用 metadata 的绑定一致，robots 与 sitemap 保持 URL 语义 |
| `playground-runtime` | `_content/js/playground.js` | `68adaabade79c24fa2a73b57ef075f3989f08735d2c60858e7aa8bf243e277fa` | 通过。核对运行、编译、vet、测试、退出、超时、通信及旧独立 widget 的文字和状态 |
| `tour-runtime/app` | `_content/tour/static/js/app.js` | `099aa1cca5d4e694fc1719411293ea5439dda8f4bbe45a40bf46213e981a51ed` | 通过。目录和课页路由、旧链接映射、入口及回退目的相符 |
| `tour-runtime/controllers` | `_content/tour/static/js/controllers.js` | `379b6f3e597151768a41209cc84cbcbd7a007b3b40c3056e2d7802eccee5f129` | 通过。目录 H1、翻页、边界 TOC、Run/Format/Reset 及其状态的文案消费正确 |
| `tour-runtime/directives` | `_content/tour/static/js/directives.js` | `e0d264c761d4bc70e687ea7124a8b673b2d34a80a52e541ffa6a8f45b9ccdd98` | 通过。TOC 与反馈按钮的名称、键盘交互、当前项目 Issues 优先及 fallback 区分清楚 |
| `tour-runtime/page` | `_content/tour/static/js/page.js` | `c95f29cdf827a5b288fa8296bf7b0b2711fbca0daf607098309825c52e189646` | 通过。主题状态转换、语言菜单关闭、Escape 和焦点返回的标签对应 |
| `tour-runtime/services` | `_content/tour/static/js/services.js` | `f614587aeca0e46ccde10de9d1fbcb92ba3e558a2eb44ca111d67564c9e5ae73` | 通过。catalog、课程标题和 SEO 组合，以及代码输出/编译诊断技术身份保持 |
| `tour-runtime/support` | `_content/tour/static/js/support.js` | `2c6fb8da3271a29f19a1e6e0ddd76d5465991d746fcfa152e4b0690b1ebaef10` | 通过。复制键与 aria-live 成功文字相符，地址及 UID 按身份传递 |
| `tour-runtime/values` | `_content/tour/static/js/values.js` | `414aa005422768e7875a789ff15736afe5aa1b90f2b04094f5a214a04c6966a7` | 通过。五模块顺序、welcome 子课与 Basics 三课实际分组保持，备用 issue 文案未替换当前入口 |
| `tour-template/action` | `_content/tour/template/action.tmpl` | `2604cc6e6aad74f0ffe40ab4716d1cc0ada1677202e9bbf2096ef211905c9913` | 通过。Present 渲染的可见段落、链接 label、页面内容和二叉树 alt 对项检查 |
| `tour-template/home` | `_content/tour/template/home.tmpl` | `60751ec7fe67dc4e4e33328387c0bc1dc74240e4bb48908556f7edf9ab9596ae` | 通过。首页标题为历史 Tour 项目，入口、署名与日志相符，F03 修订文字及其独立列表项已验 |
| `tour-template/index` | `_content/tour/template/index.tmpl` | `dce5c8a5482b8a62fefe319eddadd76eb69f4b9b13e125d4004c90c8c9ba3a5e` | 通过。页面 title、canonical、description、导航、语言、主题及页脚触发点相符 |
| `tour-partial/editor` | `_content/tour/static/partials/editor.html` | `6786126284d420243d1f55a19311c00d81ee50c2aae577589ba83e21be8471ec` | 通过。符号箭头可访问名、Syntax/Imports 开关及运行/中止/格式化/重置语境相符 |
| `tour-partial/feedback-button` | `_content/tour/static/partials/feedback-button.html` | `5f99e406ba323fb9bd280cc934e1242767f15baecd0de56e00331d32e42111df` | 通过。tooltip 和 aria-label 同为当前 GitHub Issues 反馈入口 |
| `tour-partial/lesson` | `_content/tour/static/partials/lesson.html` | `a0a398aa091b075465a00c565bb9960180a278aee3343f6fd50deedf0cf94864` | 通过。lesson 标题、描述和 /tour/<lesson> 目标与 Article 对应 |
| `tour-partial/list` | `_content/tour/static/partials/list.html` | `89339f5288d56a145a6bd71fef1aa879cfd4e5591984050d7f75d3acab462742` | 通过。模块说明先于子课呈现，保留官方层级及富文本关系，见 F01、F02 |
| `tour-partial/toc-button` | `_content/tour/static/partials/toc-button.html` | `8c94cc1d5cd2f6cb095595deeb6728e78a832e65dc78d3d14091527826776cde` | 通过。TOC 可访问名称、展开状态和 aria-controls 指向同一目录 |
| `tour-partial/toc` | `_content/tour/static/partials/toc.html` | `ad56cdd9f1cd20e0b5c8ddefe79b5febe37672f826a9970ee76ecb6a00b9fe3a` | 通过。模块、课节、Page 三层目录及当前激活状态清楚 |

## Language Attention 完整覆盖

本轮共 421 条 `source-prose-overlap`。按机器成员的原顺序编号，逐一绑定 owner、locator 和完整 source/target。字面重合的候选结合地区习惯、正式术语、技术身份及上下文判断。第 298 条绑定新版 `site.validation_present`，已按首页上下文复核。

| 类别 | 候选 | 已核对 |
| --- | --- | --- |
| UI | 34 | 34 |
| Article | 7 | 7 |
| SEO | 104 | 104 |
| page | 267 | 267 |
| example | 9 | 9 |

| 类别 | 精确资产 ID | 机器候选的原始序号（从 1 起） |
| --- | --- | --- |
| page | `basics/1` | 1, 2, 3 |
| page | `basics/10` | 4, 5 |
| page | `basics/11` | 6, 7, 8 |
| page | `basics/12` | 9 |
| page | `basics/13` | 10, 11 |
| page | `basics/14` | 12, 13, 14, 15, 16 |
| page | `basics/15` | 17, 18 |
| page | `basics/16` | 19, 20 |
| page | `basics/17` | 21 |
| page | `basics/2` | 22, 23, 24 |
| page | `basics/3` | 25, 26, 27 |
| page | `basics/4` | 28, 29, 30 |
| page | `basics/5` | 31 |
| page | `basics/6` | 32 |
| page | `basics/7` | 33, 34, 35, 36 |
| page | `basics/8` | 37, 38 |
| page | `basics/9` | 39 |
| page | `concurrency/1` | 40, 41, 42 |
| page | `concurrency/10` | 43, 44, 45 |
| page | `concurrency/11` | 46, 47, 48, 49, 50 |
| page | `concurrency/2` | 51, 52, 53, 54, 55 |
| page | `concurrency/3` | 56, 57, 58 |
| page | `concurrency/4` | 59, 60, 61, 62, 63 |
| page | `concurrency/5` | 64 |
| page | `concurrency/6` | 65, 66 |
| page | `concurrency/7` | 67, 68, 69 |
| page | `concurrency/8` | 70, 71 |
| page | `concurrency/9` | 72, 73, 74, 75, 76, 77 |
| example | `example:basics/numeric-constants.go` | 78, 79, 80 |
| example | `example:concurrency/exercise-web-crawler.go` | 81 |
| example | `example:concurrency/mutex-counter.go` | 82 |
| example | `example:methods/exercise-reader.go` | 83 |
| example | `example:methods/interfaces-are-satisfied-implicitly.go` | 84 |
| example | `example:moretypes/append.go` | 85 |
| example | `example:moretypes/slice-len-cap.go` | 86 |
| page | `flowcontrol/1` | 87, 88, 89, 90, 91 |
| page | `flowcontrol/10` | 92 |
| page | `flowcontrol/11` | 93, 94 |
| page | `flowcontrol/12` | 95, 96 |
| page | `flowcontrol/13` | 97, 98 |
| page | `flowcontrol/14` | 99 |
| page | `flowcontrol/3` | 100 |
| page | `flowcontrol/4` | 101 |
| page | `flowcontrol/5` | 102 |
| page | `flowcontrol/6` | 103, 104 |
| page | `flowcontrol/7` | 105 |
| page | `flowcontrol/8` | 106, 107, 108, 109, 110, 111, 112 |
| page | `flowcontrol/9` | 113, 114, 115, 116, 117, 118 |
| page | `generics/1` | 119, 120, 121, 122, 123 |
| page | `generics/2` | 124, 125, 126 |
| page | `generics/3` | 127 |
| page | `methods/1` | 128, 129, 130 |
| page | `methods/10` | 131, 132 |
| page | `methods/11` | 133, 134, 135 |
| page | `methods/12` | 136, 137, 138, 139 |
| page | `methods/13` | 140, 141 |
| page | `methods/14` | 142, 143, 144 |
| page | `methods/15` | 145, 146, 147 |
| page | `methods/16` | 148, 149, 150, 151, 152, 153 |
| page | `methods/17` | 154, 155 |
| page | `methods/18` | 156 |
| page | `methods/19` | 157, 158 |
| page | `methods/2` | 159, 160 |
| page | `methods/20` | 161, 162, 163 |
| page | `methods/21` | 164, 165, 166, 167 |
| page | `methods/22` | 168 |
| page | `methods/23` | 169, 170, 171 |
| page | `methods/24` | 172, 173 |
| page | `methods/25` | 174 |
| page | `methods/26` | 175 |
| page | `methods/3` | 176, 177, 178 |
| page | `methods/4` | 179, 180, 181, 182, 183, 184 |
| page | `methods/5` | 185, 186 |
| page | `methods/6` | 187, 188, 189 |
| page | `methods/7` | 190, 191, 192 |
| page | `methods/8` | 193, 194, 195, 196 |
| page | `methods/9` | 197, 198, 199 |
| page | `moretypes/1` | 200 |
| page | `moretypes/10` | 201, 202 |
| page | `moretypes/11` | 203, 204, 205, 206 |
| page | `moretypes/12` | 207 |
| page | `moretypes/13` | 208, 209, 210, 211 |
| page | `moretypes/14` | 212 |
| page | `moretypes/15` | 213, 214, 215, 216, 217 |
| page | `moretypes/16` | 218 |
| page | `moretypes/17` | 219, 220 |
| page | `moretypes/18` | 221, 222, 223, 224 |
| page | `moretypes/19` | 225, 226 |
| page | `moretypes/20` | 227 |
| page | `moretypes/21` | 228 |
| page | `moretypes/22` | 229, 230, 231 |
| page | `moretypes/23` | 232, 233 |
| page | `moretypes/24` | 234, 235 |
| page | `moretypes/25` | 236, 237 |
| page | `moretypes/26` | 238 |
| page | `moretypes/27` | 239 |
| page | `moretypes/4` | 240, 241, 242 |
| page | `moretypes/5` | 243, 244, 245 |
| page | `moretypes/6` | 246, 247 |
| page | `moretypes/7` | 248, 249, 250, 251 |
| page | `moretypes/8` | 252, 253, 254 |
| page | `moretypes/9` | 255, 256 |
| page | `welcome/1` | 257, 258, 259, 260, 261, 262, 263, 264 |
| page | `welcome/3` | 265, 266 |
| page | `welcome/4` | 267, 268, 269, 270 |
| page | `welcome/5` | 271, 272, 273, 274, 275, 276 |
| UI | `feedback.issue_body` | 277 |
| UI | `feedback.issue_title` | 278 |
| UI | `image.equivalent_binary_trees` | 279 |
| UI | `module.basics.description` | 280, 281 |
| UI | `module.concurrency.description` | 282, 283 |
| UI | `module.methods.description` | 284 |
| UI | `module.using_tour.description` | 285 |
| UI | `site.architecture_languages` | 286 |
| UI | `site.architecture_playground` | 287 |
| UI | `site.architecture_upstream` | 288 |
| UI | `site.continue_learning_description` | 289, 290 |
| UI | `site.how_it_works_intro` | 291 |
| UI | `site.intro` | 292 |
| UI | `site.operations_note` | 293 |
| UI | `site.translation_validation_intro` | 294 |
| UI | `site.unofficial` | 295 |
| UI | `site.validation_examples` | 296 |
| UI | `site.validation_page_unit` | 297 |
| UI | `site.validation_present` | 298 |
| UI | `site.validation_structure` | 299 |
| UI | `site.workflow_process` | 300 |
| UI | `site.workflow_publish` | 301 |
| UI | `site.workflow_review` | 302, 303 |
| UI | `site.workflow_units` | 304 |
| UI | `support.intro` | 305 |
| UI | `support.platform_help` | 306 |
| UI | `support.reference_help` | 307 |
| UI | `support.usdt_network_only` | 308 |
| UI | `support.wrong_network_warning` | 309 |
| UI | `tour.list_description` | 310 |
| Article | `concurrency.article` | 311 |
| Article | `flowcontrol.article` | 312, 313 |
| Article | `generics.article` | 314 |
| Article | `methods.article` | 315 |
| Article | `moretypes.article` | 316 |
| Article | `welcome.article` | 317 |
| SEO | `welcome/1` | 318 |
| SEO | `welcome/2` | 319 |
| SEO | `welcome/4` | 320 |
| SEO | `welcome/5` | 321 |
| SEO | `welcome/3` | 322 |
| SEO | `basics/1` | 323 |
| SEO | `basics/2` | 324 |
| SEO | `basics/3` | 325 |
| SEO | `basics/4` | 326 |
| SEO | `basics/5` | 327 |
| SEO | `basics/6` | 328 |
| SEO | `basics/7` | 329 |
| SEO | `basics/8` | 330 |
| SEO | `basics/10` | 331 |
| SEO | `basics/11` | 332 |
| SEO | `basics/12` | 333, 334 |
| SEO | `basics/13` | 335, 336 |
| SEO | `basics/14` | 337 |
| SEO | `basics/15` | 338 |
| SEO | `basics/16` | 339 |
| SEO | `basics/17` | 340 |
| SEO | `flowcontrol/1` | 341 |
| SEO | `flowcontrol/2` | 342 |
| SEO | `flowcontrol/4` | 343 |
| SEO | `flowcontrol/5` | 344 |
| SEO | `flowcontrol/6` | 345 |
| SEO | `flowcontrol/7` | 346 |
| SEO | `flowcontrol/8` | 347 |
| SEO | `flowcontrol/9` | 348 |
| SEO | `flowcontrol/10` | 349 |
| SEO | `flowcontrol/11` | 350 |
| SEO | `flowcontrol/12` | 351 |
| SEO | `flowcontrol/13` | 352 |
| SEO | `flowcontrol/14` | 353 |
| SEO | `moretypes/1` | 354 |
| SEO | `moretypes/2` | 355 |
| SEO | `moretypes/4` | 356 |
| SEO | `moretypes/5` | 357 |
| SEO | `moretypes/6` | 358 |
| SEO | `moretypes/7` | 359 |
| SEO | `moretypes/8` | 360 |
| SEO | `moretypes/9` | 361 |
| SEO | `moretypes/10` | 362 |
| SEO | `moretypes/11` | 363 |
| SEO | `moretypes/12` | 364 |
| SEO | `moretypes/13` | 365 |
| SEO | `moretypes/14` | 366 |
| SEO | `moretypes/15` | 367 |
| SEO | `moretypes/16` | 368 |
| SEO | `moretypes/17` | 369 |
| SEO | `moretypes/18` | 370 |
| SEO | `moretypes/19` | 371 |
| SEO | `moretypes/20` | 372 |
| SEO | `moretypes/21` | 373 |
| SEO | `moretypes/22` | 374 |
| SEO | `moretypes/23` | 375 |
| SEO | `moretypes/24` | 376 |
| SEO | `moretypes/25` | 377 |
| SEO | `moretypes/26` | 378 |
| SEO | `moretypes/27` | 379 |
| SEO | `methods/2` | 380 |
| SEO | `methods/3` | 381 |
| SEO | `methods/4` | 382 |
| SEO | `methods/5` | 383, 384 |
| SEO | `methods/6` | 385 |
| SEO | `methods/7` | 386, 387 |
| SEO | `methods/8` | 388 |
| SEO | `methods/9` | 389 |
| SEO | `methods/10` | 390 |
| SEO | `methods/11` | 391 |
| SEO | `methods/12` | 392 |
| SEO | `methods/13` | 393 |
| SEO | `methods/14` | 394 |
| SEO | `methods/15` | 395 |
| SEO | `methods/16` | 396 |
| SEO | `methods/17` | 397 |
| SEO | `methods/18` | 398 |
| SEO | `methods/19` | 399 |
| SEO | `methods/20` | 400 |
| SEO | `methods/21` | 401 |
| SEO | `methods/22` | 402 |
| SEO | `methods/23` | 403 |
| SEO | `methods/24` | 404 |
| SEO | `methods/25` | 405 |
| SEO | `methods/26` | 406 |
| SEO | `generics/1` | 407 |
| SEO | `generics/2` | 408 |
| SEO | `generics/3` | 409 |
| SEO | `concurrency/1` | 410, 411 |
| SEO | `concurrency/2` | 412 |
| SEO | `concurrency/3` | 413 |
| SEO | `concurrency/4` | 414 |
| SEO | `concurrency/5` | 415 |
| SEO | `concurrency/6` | 416 |
| SEO | `concurrency/7` | 417 |
| SEO | `concurrency/8` | 418 |
| SEO | `concurrency/9` | 419 |
| SEO | `concurrency/10` | 420 |
| SEO | `concurrency/11` | 421 |

候选序号 1–421 各出现一次，语言结论可与对应资产的逐项记录、F01–F07 和上游反馈交叉核对。

## 官方上游反馈候选

以下 23 项已用当前 Bundle 重新定位，其相应目标文字忠实保留上游内容。U01、U02 和 U23 已可由 #84476 追踪。Page 行号以 package 的完整 Page source 为起点。Example 行号以完整示例文件为起点。

| ID | 定位 | 实际原文 | 问题及影响 |
| --- | --- | --- | --- |
| U01 | `module.basics.description` · `internal/tour/ui/en.json / en-GB.json` | 见 F01 的冻结原文及官方模块源码对照 | 首段衔接不完整，第二段为未接续的主题片段。上游模块数据和课程目录已有这两段。本地的三个子课与官方相同。见 F01，已有 #84476。 |
| U02 | `module.using_tour.description` · `internal/tour/ui/en.json / en-GB.json` | 见 F02 的冻结原文及官方模块源码对照 | 末尾引导后仅接 Welcome! 导览，Go 特性在同级模块。上游模块数据和列表模板呈现同一关系。见 F02，已有 #84476。 |
| U03 | `welcome/4` · `_content/tour/welcome.article` | 第 12–13 行 `This will place a tour binary in your / [[/cmd/go/#hdr-GOPATH_and_Modules][GOPATH]]'s bin directory.` | 只给出 GOPATH/bin。设置 GOBIN 时安装位置可不同。 |
| U04 | `basics/3` · `_content/tour/basics.article` | 第 3 行 `In Go, a name is exported if it begins with a capital letter.` | 首字母大写并非包级导出的唯一条件。局部命名并不因此成为导出标识符。 |
| U05 | `basics/10` · `_content/tour/basics.article` | 第 3–5 行 `Inside a function, the := short assignment statement can be used in place of a var declaration with implicit type. / Outside a function, every statement begins with a keyword (var, func, and so on) and so the := construct is not available.` | short assignment 可能与赋值语句混淆。每条 statement 的概述把包级声明也称为语句。F04 的正文原问题。 |
| U06 | `basics/13` · `_content/tour/basics.article` | 第 17–18 行 `Unlike in C, in Go assignment between items of different type requires an / explicit conversion.` | 要求所有不同类型间赋值都显式转换过宽。当前 SEO 已明确处于不同数值类型的语境。 |
| U07 | `basics/14` · `_content/tour/basics.article` | 第 10 行 `But when the right hand side contains an untyped numeric constant, the new variable may be an int, float64, or complex128 depending on the precision of the constant:` | precision 暗示精度决定默认类型。此处起作用的是常量的种类，F05 对应 SEO 已限于例子。 |
| U08 | `flowcontrol/9` · `_content/tour/flowcontrol.article` | 第 6–9 行 `Go's switch is like the one in C, C++, Java, JavaScript, and PHP, / except that Go only runs the selected case, not all the cases that follow. / In effect, the break statement that is needed at the end of each case in those / languages is provided automatically in Go.` | 选中 case 之外不会执行的绝对措辞略过了显式 fallthrough。默认行为及示例保留。 |
| U09 | `flowcontrol/10` · `_content/tour/flowcontrol.article` | 第 3 行 `Switch cases evaluate cases from top to bottom, stopping when a case succeeds.` | Switch cases evaluate cases 的重复和主语关系使技术概述含混。 |
| U10 | `moretypes/10` · `_content/tour/moretypes.article` | 第 5 行 `The default is zero for the low bound and the length of the underlying slice or array for the high bound.` | underlying slice or array 可能被读为底层数组长度。取的是被切对象的长度。 |
| U11 | `moretypes/15` · `_content/tour/moretypes.article` | 第 7–10 行 `func append(s []T, vs ...T) []T / The first parameter s of append is a slice of type T, and the rest are / T values to append to the slice.` | a slice of type T 混淆元素类型 T 和切片类型 []T。签名给出正确形式。 |
| U12 | `methods/3` · `_content/tour/methods.article` | 第 7–10 行 `You can only declare a method with a receiver whose type is defined in the same / package as the method. / You cannot declare a method with a receiver whose type is defined in another / package (which includes the built-in types such as int).` | 将 int 归入另一个 package 不准确。它是预声明名称。 |
| U13 | `methods/6` · `_content/tour/methods.article` | 第 10–11 行 `while methods with pointer receivers take either a value or a pointer as the / receiver when they are called:` | 关于 value 的概述没有限定可寻址性。当前实例 v 及 SEO 均配合该前提。 |
| U14 | `methods/9` · `_content/tour/methods.article` | 第 3–5 行 `An _interface_type_ is defined as a set of method signatures. / A value of interface type can hold any value that implements those methods.` | 上游正文将接口概括为一组方法签名，适合 Abser 示例但非一般定义。当前 SEO 的 F06 已闭合。 |
| U15 | `methods/12` · `_content/tour/methods.article` | 第 6–8 行 `In some languages this would trigger a null pointer exception, / but in Go it is common to write methods that gracefully handle being called / with a nil receiver (as with the method M in this example.)` | 句末标点被放在闭括号前，造成括号附语与主句的标点关系不当。 |
| U16 | `methods/16` · `_content/tour/methods.article` | 第 5–7 行 `A type switch is like a regular switch statement, but the cases in a type / switch specify types (not values), and those values are compared against / the type of the value held by the given interface value.` | 先介绍 types，随后 those values 指代不一致。 |
| U17 | `methods/20` · `_content/tour/methods.article` | 第 17 行 `*Note:* A call to fmt.Sprint(e) inside the Error method will send the program into an infinite loop. You can avoid this by converting e first: fmt.Sprint(float64(e)). Why?` | infinite loop 对同一 Error 反复被格式化调用所致无界递归的机制不准确。 |
| U18 | `methods/25` · `_content/tour/methods.article` | 第 7 行 `Bounds should return a image.Rectangle, like image.Rect(0,0,w,h).` | a image.Rectangle 的冠词与读音不配。API 字面身份正常。 |
| U19 | `concurrency/4` · `_content/tour/concurrency.article` | 第 3、9 行 `A sender can close a channel to indicate that no more values will be sent. Receivers can test whether a channel has been closed by assigning a second parameter to the receive expression: after / The loop fori:=rangec receives values from the channel repeatedly until it is closed.` | 第二个值是接收结果。until it is closed 省略已关闭通道中剩余缓冲值的耗尽条件。 |
| U20 | `concurrency/7` · `_content/tour/concurrency.article` | 第 3 行 `There can be many different binary trees with the same sequence of values stored in it. For example, here are two binary trees storing the sequence 1, 1, 2, 3, 5, 8, 13.` | binary trees 后的 stored in it 数不匹配。 |
| U21 | `example:concurrency/exercise-web-crawler.go` · `_content/tour/concurrency/exercise-web-crawler.go` | 第 15–16、40 行 `// Crawl uses fetcher to recursively crawl / // pages starting with url, to a maximum of depth. / // fakeFetcher is Fetcher that returns canned results.` | Crawl 注释的 to a maximum of depth 结构生硬，fakeFetcher 注释缺少冠词。练习与代码含义正常。 |
| U22 | `example:concurrency/mutex-counter.go` · `_content/tour/concurrency/mutex-counter.go` | 第 39 行 `time.Sleep(time.Second)` | 固定等待一秒并不能保证一千次并发调用都已完成，最终打印的计数不获确定完成保证。互斥演示本身成立。 |
| U23 | `welcome.article` · `_content/tour/welcome.article` | 根级 subtitle Learn how to use this tour: including how to navigate the different lessons and how to run code. | 冒号把 including 短语与句干拆开。官方副标题原样继承，内容仍指导航和运行代码。已有 #84476。 |

## Stage A language quality review result

- **decision = passed**
- **issues = 本地阻断 0**
- 上轮 7 项复核完成，本地剩余 0，新 finding 0。F01、F02 原文问题以已确认的上游归属单列。
- PREVIEW_ACCEPTANCE = NOT_RUN，未取得 preview release 或环境验收记录。
- PRODUCTION_VERIFICATION = NOT_RUN，未取得生产 release 或公网验收记录。
- HUMAN_ACCEPTANCE = NOT_RUN。
- REMOTE_CALLS_USED = 0（RDC / 项目仓库远程调用）。公开资料读取仅用于官方归属及反馈追踪。
- QUOTA_USED = NOT_MEASURED。
- NEXT_ACTION = 交回 Coordinator / Architecture 接收 Stage A 证据。
