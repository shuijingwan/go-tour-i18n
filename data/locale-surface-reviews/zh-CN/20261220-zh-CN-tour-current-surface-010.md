# Locale Surface Review Evidence: zh-CN

## Mechanical identity

- locale: `zh-CN`
- review-id: `20261220-zh-CN-tour-current-surface-010`
- reviewer: `chatgpt-work-zh-CN-full-rereview-20261218-001`
- date: `2026-12-20`
- reviewer bundle SHA-256: `42c4daa31f4f06b005bbe799d84b651a0be481698768f4fbfb308db8f6c8d85a`
- review package SHA-256: `773b94e608c40dfc1b08becd284a71978892db94326c8dd339de7191c78d9a94`
- coverage: pages=103, ui=113, articles=7, translation_units=122, other_surfaces=22
- production state at scaffold time: `live`
- public identity: `https://go-dev.shuijingwanwq.com/` (`go-dev.shuijingwanwq.com`)

## Reviewer conclusions

- language quality review result: `failed`
- findings: `F01, F02, F03, F04, F05, F06, F07`
- preview acceptance result: `OPERATOR_TO_COMPLETE`

本文件记录 Stage A。下方 failed 由本轮未解决的 Stage A findings 决定。

## Final decision

- decision: `failed`

## 审核输入与适用合同

| 输入 | 核验 |
| --- | --- |
| Package / task | `tour-v1 / full-independent-locale-surface-rereview` |
| PROJECT_HEAD（交接值） | `1c69df63` |
| 正式 provenance | `gpt-6.2-sol-high`，依据同一会话已确认的 GPT-6.2 Sol 高配置 |
| PREVIOUS_REVIEW_ID | `20261216-zh-CN-tour-current-surface-009` |
| Reviewer ZIP | `zh-CN-tour-current-surface-20261220-reviewer.zip` · 1,008,998 bytes · 11 个成员 |
| Bundle / package schema | `2 / 2` |
| 原 scaffold | 843 bytes · SHA-256 `7301b0ce51310ba4cd8d2eaee8616a7c34fbdfcf660e823c3bfdf440c06ee7ff` |
| Locale policy 引用 | `locales/zh-CN/locale.json` · `42e7081387691e93dc3547f2fc3b3d40a945435b97403f23c22909fbe3b73ee8` |
| Glossary | `locales/zh-CN/glossary.yaml` · `8274adcbf02829356d814a6bed6b77bf9e4508d850c0eed7efabd1fcbecbe54c` |
| 英文 UI catalog | `internal/tour/ui/en.json` · `a5af198a9eeae959486a4cb4d270cf0223fafb9835b9688091e36d6cf45e2fff` |
| 中文 UI catalog | `internal/tour/ui/zh-CN.json` · `5d0d23cdd44704760529d397418a149f8a2d51ffd57663fa96396dca2cbe9765` |
| Article metadata | `locales/zh-CN/article-metadata.json` · `b35eec52636238836fb9d904dbf03a627a2ccd95dc4279567e13001f32b836a6` |
| Course metadata | `locales/zh-CN/course-metadata.json` · `edadf83a9471dcb060fbeec2756d16e7db262280af6a5bdb80aea1fcb9e60757` · schema v1 |
| Catalog/source 引用 | `649ffa97875e8f54eb2c77f4fd82eb1d9ee73d9c8a532a82dbd3522560ee3871` |
| TU Finalization（交接） | `qc-016` · `5e88a14f13193a5fcfa3b64f9e052533d70e5b0486a217f827c81d0fbcb08924` |
| CURRENT_CHECK | `PASS`（维护者交接值） |

完整读取冻结 ZIP 与原 scaffold。ZIP 的 SHA-256、bytes、CRC、成员唯一性、inventory、authority、JSON schema、locale、coverage、22 份 runtime/source context 的 SHA-256、glossary 原文 SHA-256 及 103 对完整英中 Page 的 SHA-256 已核验。原始 catalog/metadata、独立 Glossary Review receipt 与 qc-016 Finalization 原件未作为独立成员封装。前置仓库 currentness 与生命周期资格采用交接值。当前 glossary 已全文读取，并与此前实际读取的同 SHA 正式 glossary 核对。组合审核直接依据当前冻结文本。

| 冻结规范 | SHA-256 |
| --- | --- |
| `docs/LANGUAGE_DEFECT_EXHAUSTION.md` | `fdc1e955f847463f6ab661360aa3e50f193db74e3e6b95d323ce022e8f90d071` |
| `AGENTS.md` | `a9f0c8fb15b0398b6274be6f11ebb1dadfd442ebf9b06e889ee201764567c4be` |
| `docs/WORKFLOW_HANDOFF.md` | `7f596cc7b1a23bca0a01138f6b3aaa0c432bd7eba1c6a02455c13cb4b7e4e83a` |
| `docs/CHATGPT_LANGUAGE_GENERATION.md` | `1b212770ad8e8459ca1a04139354f156c239da440b765ff8bff178dd0e3b4e55` |
| `docs/COURSE_SEO_METADATA.md` | `58b68775fcb88243deb4a00d9aa9b7d3a53ec1f51596d7a32532807497b4196e` |
| `docs/GLOSSARY_REVIEW.md` | `64ca9879769721049c8c6583d0946b1f18e78e7c6b406d9f7fb99494cf7d9a5b` |
| `docs/LOCALE_SURFACE_REVIEW.md` | `c9888245ece8e845febc60fb899886246dc17a8a4cf5a1cef227326f571cdd2d` |
| `docs/TRANSLATION_QUALITY_REVIEW.md` | `16573d7efaaef80040180dcc61423e4037d71f51f86766c7cbe12209789d3011` |

适用合同包括 Stage A 完整非 TU 独立复评、Present 语义、plain/rich UI 及变量、候选提示与缺陷穷尽、schema v1 Course SEO，以及 evidence 生命周期边界。Course SEO 依据各页完整英文原文、accepted Chinese target 和统一术语重做语义判断，各项绑定实际 Page ID 和 route。本轮全部语言结果重新取得。

## 覆盖结果

| 正式范围 | 已审 | 说明 |
| --- | --- | --- |
| UI | 113/113 | 109 项通过，3 项有工作流英文残留，1 项反馈入口有组合问题 |
| Article metadata | 7/7 | 均通过，逐项核对标题、副标题和实际课程范围 |
| Course SEO | 103/103 | 102 项通过，1 项扩大示例适用范围 |
| Other surfaces | 22/22 | 完整 source 文件、文件身份及用户可见路径核对 |
| TU context | 122/122 | 103 Page、19 Example 用于组合核对 |

各工作集缺失、重复均为 0。Course SEO Unicode 长度为 35–89 个 code point，全部通过 30–200 限制。纯文本、单行、首尾空白、精确重复和规范化重复均核对，重复数均为 0。103 个 route 跟随当前 Catalog，并由 Tour 发布组合加上 /tour 前缀。Stage A 核查包内可静态确定的用户可见语言绑定。Preview、HUMAN、Production 的结论由各自环节记录。

## Findings 与同类实例

### F01 · 项目流程的中文说明残留未解释的英文动作

- Owner：`internal/tour/ui/zh-CN.json`，三个 exact key 为 `site.workflow_process`、`site.workflow_publish`、`site.workflow_review`。
- 位置：`_content/tour/template/home.tmpl` 中项目运行机制区，对应三个独立的可见段落。完整英中原值见 UI 表第 80–82 项。
- 英中依据：`Each unit moves through translation, automatic validation, Translation Quality Review, promotion, ready, projection, and publish` 在译文中仍以相同的连续英文步骤呈现。后两段还有 `从 canonical ready candidates 构建完整的本地化 projection` 和 `才可 promotion`。同一组三段承担解释项目流程的作用，读者必须自行理解这些普通流程动作。
- 修订范围：三个 key 一并处理。中文说明应传达各步骤的作用、顺序和条件。原有的 `ready` 状态身份、`TranslationUnit`、`Page`、`Example`、`present` 及文件名可以在必要处保留。
- 同类复核：核查全部 113 条 UI、7 项 Article、103 条 SEO、22 个 source context 及 251 条 attention。命令、品牌、标识符、其他语言自称及上游诊断的合理保留均有上下文依据。运行时有一处同类的可理解英文残留归 F03。

### F02 · 闭包示例特性被扩大为通用规则

- Owner：`locales/zh-CN/course-metadata.json`，`page_id=moretypes/25`，Catalog index 61，`/tour/moretypes/25`。
- 位置：该条 description 后半句。源第 5 行及同一段的 accepted Chinese target。
- 英中依据：正文先说明闭包引用函数体外的变量，然后具体写 `For example, the adder function returns a closure. Each closure is bound to its own sum variable.`，中文正文同样首先限定到 `adder`。SEO 将示例的结论写成“每个返回的闭包都会绑定自己的变量”，省掉了 `adder` 及 `sum` 的指代范围。
- 影响与修订要求：读者可能误以为闭包一经返回就必然拥有各自独立的捕获变量。描述须把独立状态限定到本页的示例，或回到正文支持的闭包引用语义。
- 同类复核：检查全部 103 条摘要中的技术范围、转述限定和练习要求。相邻函数值、斐波那契闭包及泛型单链表摘要仍受各自示例或练习限定。

### F03 · Tour 超时分支将已识别的英文状态直接呈现给用户

- Owner：`playground-runtime`，`_content/js/playground.js` 87–90、138–149、226–229 行。
- 实际路径：Tour 编辑器经 `services.js` 的 `run`、`page.js` 的 transport 和 `PlaygroundOutput` 显示通知。HTTPTransport 明确识别 `process took too long`，再把该原文作为 end 消息拼到译文“程序已退出”后。按源代码组合，用户会看到 `程序已退出: process took too long.`。
- 影响与修订要求：读者看到了正常退出提示，却仍需阅读英文才能理解执行因超时结束。对这个已识别的产品状态补齐 locale 文案，保持远端错误判断和原有输出回放行为。一般编译／vet 诊断、用户程序输出和运行时数字状态的技术内容保持原样。
- 同类复核：沿等待、通信失败、构建失败、vet、单复数测试、普通退出、非零状态和超时的分支静态追踪。独立 Playground 的分享／选项脚本未被 Tour 初始化，其英文提示不计入 Tour 实际文案。production.go 的 HTTP 响应正文在正常 Tour 客户端错误路径上由已译的通信失败提示替代。

### F04 · Tour 退出通知拼接的 ASCII 句末标点违反简中语言策略

- Owner：`playground-runtime`，`_content/js/playground.js` 84–91、226–229 行。
- 英中依据：`execution.exited` 英文值为 `Program exited`，中文短语“程序已退出”正确。消息拼装直接添加 ASCII 标点，普通退出得到 `程序已退出.`，非零状态得到如 `程序已退出: 1.`，超时路径也以 ASCII 句点结尾。冻结的简中 policy 对有汉字的可见句末规定 `.` 对应 `。`。
- 影响与修订要求：最终输出违背 locale 可见句末规则。退出类消息的句末及状态分隔应随 locale 组合，状态码及上游诊断技术字符保持原样。覆盖无附加状态、数字状态和超时三种分支。
- 同类复核：等待、构建／vet、通信失败、测试结果均使用 catalog 中的完整本地化句末。反馈上下文说明和表单短标签中的冒号不属于该句末实例。

### F05 · 四个独立导航入口缺少能说明目的的可访问名称

- Owners 与位置：`tour-template/index` 的 `_content/tour/template/index.tmpl:31`，`tour-template/home` 的 `_content/tour/template/home.tmpl:15`，以及 `tour-partial/editor` 的 `_content/tour/static/partials/editor.html:11`、`:13`。
- 原文与当前结果：两个独立的 `href="/"` 图片链接分别没有 alt、使用空 alt，其链接本身也无名称。编辑器的前后页链接只有 `<` 和 `>`，没有把 `welcome/1` 英文的 “previous”／“next” 或正文已译的“上一页”／“下一页”作为可访问名称。此项是共享模板中的语言入口遗漏。
- 影响与修订要求：依赖读屏或链接名称浏览的学习者不能仅凭这四个控件获得目的地或动作。为四个控件提供与本地化导航用语相同、能区分目的的可访问名称，保留各自链接和动作。相邻文本链接不能给这四个独立控件命名。
- 同类复核：共确认两个图片型首页链接和两个符号翻页链接。语言选择、主题、项目说明、图像旁的文本入口、支持复制及目录／反馈 tooltip 的文案均已检查。控件角色、键盘焦点及目的地的实时行为属于渲染验收。

### F06 · 等价二叉树示意图在当前渲染路径缺少替代信息

- Owner：`tour-template/action`，`_content/tour/template/action.tmpl:38`–`:40`。受影响 Page context 为 `concurrency/7`，`/tour/concurrency/7`，具体图像为 `/tour/static/img/tree.png`。
- 英中依据：原文以 “here are two binary trees” 引入图像，中文对应“下面两棵二叉树”，明确把图作为教学例子的组成部分。source 与 target 的同一 `.image` 由共享模板生成没有 `alt` 的 `img`。两种语言的原文材料均保留了图像引用，缺失发生在呈现的辅助文本。
- 影响与修订要求：依赖读屏的学习者只能听到正文给出的相同数值序列，得不到图示的作用。需在此图的呈现中提供与原图对应的可访问替代信息，继续保留图片资源和练习语义。无需据此改写现有中文 Page 正文。
- 同类复核：103 个冻结 Page 中只有这一个 `.image` 指令。模板图标与导航图标按各自功能另核，两个没有可理解目的的图片型导航入口归 F05。

### F07 · 本页反馈文案与当前运行分支不一致

- Owners：`internal/tour/ui/zh-CN.json` 的 `feedback.open`，以及 `tour-runtime/values`、`tour-runtime/directives`。
- 位置：`_content/tour/static/js/values.js:46`–`:50`，`_content/tour/static/js/directives.js:263`–`:288`，以及 `feedback-button.html:1` 的 tooltip。
- 英中依据：该项是 `Send feedback about this page` → “发送本页反馈”。实际 click 处理优先使用非空的 `feedbackConfig.customURL`，打开项目 Issues 列表后立即返回。下方构造当前页面链接和预填 issue 标题、正文的分支未在此配置下执行。
- 影响与修订要求：从课程页或课程目录打开反馈时，用户会到达项目通用列表，当前页面上下文没有随入口传递。应使入口文案准确反映当前目的地，或使实际反馈入口带上当前课程页或目录上下文。英文源标签存在同一功能出入。
- 同类复核：同一个组件随 Tour shell 在课页和目录页加载。项目链接区 `site.issue_feedback` 已明确指向 GitHub Issues，不需更改。预填用的三个 UI key 语义成立，仅在未配置自定义目的地时使用。

## UI · 113 项

按正式 inventory 对照。富文本栏显示原始标签、链接及占位符。

| # | Key | Kind | English source | zh-CN target | 判断 | 证据 |
| --- | --- | --- | --- | --- | --- | --- |
| 1 | `editor.format` | plain | `Format` | `格式化` | 通过 | 格式化动作与快捷键、教程链接上的“格式化”一致。 |
| 2 | `editor.imports` | plain | `Imports` | `导入` | 通过 | 导入开关对应格式化时处理导入项的选项，和独立运行按钮分开。 |
| 3 | `editor.kill` | plain | `Kill` | `终止` | 通过 | 终止运行中的任务，按钮显示时有活动 job。 |
| 4 | `editor.off` | plain | `Off` | `关闭` | 通过 | 与开启配对，表示语法高亮或导入选项关闭。 |
| 5 | `editor.on` | plain | `On` | `开启` | 通过 | 与关闭配对，表示语法高亮或导入选项开启。 |
| 6 | `editor.reset` | plain | `Reset` | `重置` | 通过 | 复原当前代码文件初始内容，遵守 Reset 的术语。 |
| 7 | `editor.run` | plain | `Run` | `运行` | 通过 | 运行对应远程编译执行，和教程操作文案一致。 |
| 8 | `editor.syntax` | plain | `Syntax` | `语法高亮` | 通过 | 控制语法着色，“语法高亮”比孤立的“语法”更准确。 |
| 9 | `error.not_found` | plain | `404 page not found` | `404 页面未找到` | 通过 | 同时保留 404 状态和页面找不到的意思。 |
| 10 | `execution.build_failed` | plain | `Go build failed.` | `Go 构建失败。` | 通过 | 保留 Go 技术身份，表明构建失败。 |
| 11 | `execution.communication_error` | plain | `Error communicating with remote server.` | `与远程服务器通信时出错。` | 通过 | 对应编译和格式化的通信失败分支。 |
| 12 | `execution.exited` | plain | `Program exited` | `程序已退出` | 通过 | 本条短语准确，运行时拼接标点另见 F04。 |
| 13 | `execution.test_failed` | plain | `{count} test failed.` | `{count} 个测试失败。` | 通过 | 单数分支正确保留 {count}，中文不需变形。 |
| 14 | `execution.tests_failed` | plain | `{count} tests failed.` | `{count} 个测试失败。` | 通过 | 复数分支正确保留 {count}，和单数分支可共享中文表达。 |
| 15 | `execution.tests_passed` | plain | `All tests passed.` | `所有测试均已通过。` | 通过 | 明确是全部测试通过。 |
| 16 | `execution.vet_failed` | plain | `Go vet failed.` | `Go vet 检查失败。` | 通过 | 保留 vet 身份，区别于构建和测试失败。 |
| 17 | `execution.waiting` | plain | `Waiting for remote server...` | `正在等待远程服务器……` | 通过 | 等待远程服务器的进行状态与中文省略号准确。 |
| 18 | `feedback.context` | plain | `Context` | `上下文` | 通过 | 反馈上下文标签用于随后拼接的页面地址。 |
| 19 | `feedback.issue_body` | plain | `Change the title above to describe your issue and add your feedback here, including code if necessary` | `请将上方标题改为对问题的简短描述，并在此添加你的反馈；如有必要请附上代码。` | 通过 | 提示调整标题、添加反馈并在必要时附上代码，序列和条件保持。 |
| 20 | `feedback.issue_title` | plain | `x/website/_content/tour: [REPLACE WITH SHORT DESCRIPTION]` | `x/website/_content/tour: [请替换为简短描述]` | 通过 | GitHub issue 标题的仓库路径保持，方括号内为已本地化的填写提示。 |
| 21 | `feedback.open` | plain | `Send feedback about this page` | `发送本页反馈` | F07 | F07。原意为本页反馈，实际当前配置直接打开项目通用 Issues 列表。 |
| 22 | `footer.development_log` | plain | `Development log` | `开发记录` | 通过 | 页脚指向开发记录，功能语义匹配。 |
| 23 | `footer.github` | plain | `GitHub` | `GitHub` | 通过 | GitHub 品牌保留。 |
| 24 | `footer.home` | plain | `Home` | `首页` | 通过 | 页脚首页入口文案准确。 |
| 25 | `footer.unofficial` | plain | `Yongye · Unofficial community multilingual translation project` | `永夜 · 非官方社区多语言翻译项目` | 通过 | 保留永夜身份、社区、多语言和非官方属性。 |
| 26 | `header.about_project` | plain | `About this project` | `关于此项目` | 通过 | 可见及辅助名称对应项目介绍入口意图。冻结 Tour 模板内 href 为 /。 |
| 27 | `module.basics.description` | rich | `<p>The starting point, learn all the basics of the language.</p><p>Declaring variables, calling functions, and all the things you need to know before moving to the next lessons.</p>` | `<p>从这里开始，学习这门语言的基础知识。</p><p>声明变量、调用函数，以及进入下一课前需要了解的一切。</p>` | 通过 | 两个 p 和模块顺序保持，涵盖变量、函数及后续课程的基础。 |
| 28 | `module.basics.title` | plain | `Basics` | `基础` | 通过 | 模块名符合基础课程范围。 |
| 29 | `module.concurrency.description` | rich | `<p>Go provides concurrency features as part of the core language.</p><p>This module goes over goroutines and channels, and how they are used to implement different concurrency patterns.</p>` | `<p>Go 在语言层面提供了并发支持。</p><p>本模块介绍 goroutine 和通道，以及如何使用它们实现不同的并发模式。</p>` | 通过 | 语言层面的并发、goroutine、通道和模式齐全。 |
| 30 | `module.concurrency.title` | plain | `Concurrency` | `并发` | 通过 | 并发模块术语一致。 |
| 31 | `module.generics.description` | rich | `<p>Learn how to use type parameters in Go functions and structs.</p>` | `<p>学习如何在 Go 函数和结构体中使用类型参数。</p>` | 通过 | 结构体、函数以及类型参数和泛型正文一致。 |
| 32 | `module.generics.title` | plain | `Generics` | `泛型` | 通过 | 泛型模块用词准确。 |
| 33 | `module.methods.description` | rich | `<p>Learn how to define methods on types, how to declare interfaces, and how to put everything together.</p>` | `<p>学习如何为类型定义方法、如何声明接口，以及如何将它们组合起来。</p>` | 通过 | 类型的方法、接口声明及组合关系保持。 |
| 34 | `module.methods.title` | plain | `Methods and interfaces` | `方法和接口` | 通过 | 方法和接口与 Article 根标题一致。 |
| 35 | `module.using_tour.description` | rich | `<p>Welcome to a tour of the <a href="https://go.dev">Go programming language</a>. The tour covers the most important features of the language, mainly:</p>` | `<p>欢迎来到 <a href="https://go.dev">Go 编程语言</a>之旅。本教程主要介绍该语言最重要的特性：</p>` | 通过 | 两个语义层次完整，源 Go 链接和富文本结构保持。 |
| 36 | `module.using_tour.title` | plain | `Using the tour` | `使用本教程` | 通过 | 表达如何使用教程，区别于 Go 语言内容本身。 |
| 37 | `site.architecture_languages` | plain | `The server, templates, CSS, JavaScript, images, and fonts are shared where practical. Each language independently maintains course translations, UI text, terminology, and state. Simplified Chinese is the first delivered language, with room for more.` | `公共服务端、模板、CSS、JavaScript、图片和字体等尽量共享；各语言独立维护课程译文、UI 文案、术语与状态。简体中文是第一种交付语言，后续可扩展其他语言。` | 通过 | 保留有条件地共享、逐语言维护和首个交付语言。 |
| 38 | `site.architecture_playground` | plain | `Go examples in the browser run through a controlled remote Playground proxy; production does not expose the local /socket code-execution endpoint.` | `浏览器中的 Go 示例通过受控的远程 Go 语言演练场代理运行；生产环境不直接开放本地 /socket 代码执行接口。` | 通过 | 远程演练场代理与本地代码执行入口的角色明确。 |
| 39 | `site.architecture_title` | plain | `Traceable, controlled, and extensible architecture` | `可追踪、受控并可扩展的架构` | 通过 | 三个架构特征均保留。 |
| 40 | `site.architecture_upstream` | plain | `The project continuously records the official upstream commit, preserving a traceable baseline for future source updates.` | `项目持续记录官方上游提交，为后续同步官方源码保留可追踪的基线。` | 通过 | 表达持续记录上游提交及其为未来同步的基线用途。 |
| 41 | `site.browser_title` | plain | `Yongye · A Tour of Go Multilingual Translation Project` | `永夜 · Go 语言之旅多语言翻译项目` | 通过 | 站点标题保留维护者名称和完整课程品牌。 |
| 42 | `site.community_version` | plain | `Community translation` | `社区翻译版本` | 通过 | 社区版本与官方版本标签分工清楚。 |
| 43 | `site.continue_learning` | plain | `Continue learning at go.dev` | `继续在 go.dev 学习` | 通过 | 保留 go.dev 目的地和继续学习动作。 |
| 44 | `site.continue_learning_description` | plain | `A Tour of Go is only the beginning. After completing it, visit go.dev for official documentation, tutorials, the standard library reference, the language specification, and more Go learning resources.` | `Go 语言之旅只是入门。完成本教程后，可以继续前往 go.dev 查阅 Go 官方文档、教程、标准库参考、语言规范和其他学习资源。` | 通过 | 保留教程完成后的学习去向及四类具体资源。 |
| 45 | `site.continue_learning_title` | plain | `Continue learning Go` | `继续学习 Go` | 通过 | 表达后续学习的区块目的。 |
| 46 | `site.course_pages` | plain | `Course pages` | `课程页面` | 通过 | 页面数的标签与 metadata.Pages 一致。 |
| 47 | `site.current_language` | plain | `Current language` | `当前语言` | 通过 | 语言选择器和状态区均可作当前语言标签。 |
| 48 | `site.current_projects` | plain | `Current translation project` | `当前翻译项目` | 通过 | “当前翻译项目”符合英文单数及当前卡片内容。 |
| 49 | `site.development_environment` | plain | `Development environment` | `开发环境` | 通过 | 与开发环境分支对应。 |
| 50 | `site.development_log` | plain | `Development log: A Tour of Go Multilingual Translation Project` | `开发记录：《Go 语言之旅多语言翻译项目》` | 通过 | 引书号未改变开发记录标题及项目名。 |
| 51 | `site.enter_tour` | plain | `Enter the tour` | `进入教程` | 通过 | 进入教程的动作与目的地一致。 |
| 52 | `site.environment` | plain | `Environment` | `环境` | 通过 | 可与“开发环境”值组合。 |
| 53 | `site.how_it_works` | plain | `How the project works` | `项目如何工作` | 通过 | 说明项目运行机制，词义成立。 |
| 54 | `site.how_it_works_intro` | plain | `Course localization is not sentence-by-sentence replacement. It is a workflow built around complete content units, traceable review states, and verifiable release artifacts.` | `课程本地化不是逐句文本替换，而是围绕完整内容单元、可追踪审核状态和可验证发布产物构建的工作流。` | 通过 | 完整单元、审核状态及验证发布产物的对比关系保持。 |
| 55 | `site.intro` | plain | `A community-maintained translation project for official Go learning content. Simplified Chinese is the first available language, and the structure can grow to support more languages and Go content.` | `这是一个由社区维护的 Go 官方学习内容翻译项目。当前首先提供简体中文，后续可自然扩展至其他语言和其他 Go 内容。` | 通过 | 社区维护、Go 官方学习内容和简中先行的范围保持。 |
| 56 | `site.issue_feedback` | plain | `GitHub Issues` | `GitHub Issues 问题反馈` | 通过 | 平台名与反馈用途清楚。 |
| 57 | `site.language_versions` | plain | `Language versions` | `语言版本` | 通过 | 语言列表和选择器同用该标签。 |
| 58 | `site.latest_release` | plain | `Latest release` | `最近发布` | 通过 | 发布日期状态对应最近一版的发布信息。 |
| 59 | `site.no_affiliation` | plain | `This project is not affiliated with, authorized by, or endorsed by the Go project.` | `本项目与 Go 项目不存在隶属关系，未经 Go 项目授权，也未获得 Go 项目的认可或背书。` | 通过 | 保留三类关系限制，和“社区翻译版本”不冲突。 |
| 60 | `site.official_upstream` | plain | `Official upstream` | `官方上游` | 通过 | 源仓库确为官方上游。 |
| 61 | `site.official_version` | plain | `Official A Tour of Go` | `官方 Go 语言之旅` | 通过 | 官方课程名称采用统一术语。 |
| 62 | `site.open_official_tour` | plain | `Open the official tour` | `打开官方教程` | 通过 | 打开官方教程表达动作和对象。 |
| 63 | `site.operations_note` | plain | `This site may display advertising to help cover infrastructure costs such as servers, bandwidth, and CDN services, as well as the ongoing cost of maintaining the project. The source code remains public, and self-hosted deployments do not enable this site's advertising configuration by default.` | `本站可能展示广告，以帮助分担服务器、带宽、CDN 等基础设施费用和项目持续维护成本。项目源码保持公开，自行部署时默认不启用本站广告配置。` | 通过 | 保留可能投放、用于分担费用以及自部署默认设置。 |
| 64 | `site.project_links` | plain | `Project links` | `项目链接` | 通过 | 区块所列仓库、问题、开发记录和上游链接一致。 |
| 65 | `site.project_status` | plain | `Project status` | `项目状态` | 通过 | 用于显示语言、页数、环境或时间等状态。 |
| 66 | `site.source_code` | plain | `GitHub source code` | `GitHub 项目源码` | 通过 | GitHub 和项目源代码身份均保留。 |
| 67 | `site.start_learning` | plain | `Start learning` | `开始学习` | 通过 | 进入学习流程的主要按钮。 |
| 68 | `site.title` | plain | `A Tour of Go Multilingual Translation Project` | `Go 语言之旅多语言翻译项目` | 通过 | 全称符合 Go 语言之旅的正式名称。 |
| 69 | `site.tour_description` | plain | `An interactive introduction to the Go programming language.` | `面向 Go 编程语言的交互式入门课程。` | 通过 | 保留 Go 入门与交互性。 |
| 70 | `site.translation_validation` | plain | `Translation and validation` | `翻译与校验` | 通过 | 翻译和校验区块涵盖两个动作。 |
| 71 | `site.translation_validation_intro` | plain | `The project keeps the learning experience close to the official source while checking every release before publication.` | `项目尽量保持与官方源码一致的学习体验，并在每次发布前完成校验。` | 通过 | 保留贴近上游及每次发布前校验。 |
| 72 | `site.unofficial` | plain | `Maintained by Yongye · Unofficial community multilingual translation project` | `永夜维护 · 非官方社区多语言翻译项目` | 通过 | 保留维护者归属和非官方社区属性。 |
| 73 | `site.upstream_baseline` | plain | `Official source baseline` | `官方源码基线` | 通过 | 指向冻结上游源码基线。 |
| 74 | `site.upstream_commit_time` | plain | `Upstream commit time` | `上游提交时间` | 通过 | 区分上游提交时间与本站发布时间。 |
| 75 | `site.validation_examples` | plain | `Go examples with translatable natural-language comments also enter the unified validation workflow; all other examples continue to use the official source directly.` | `包含可翻译自然语言注释的 Go 示例也进入统一校验流程；其余示例继续直接使用官方源码。` | 通过 | 保留 eligible 注释示例与其余官方原码的区分。 |
| 76 | `site.validation_page_unit` | plain | `Translations use complete course pages as their unit.` | `以完整课程页面作为翻译单位。` | 通过 | 对象为完整课程页面这一翻译单位。 |
| 77 | `site.validation_present` | plain | `Each release is parsed with present.` | `每次发布都会经过 present 解析。` | 通过 | present 是具体解析器名，按技术名保留。 |
| 78 | `site.validation_render` | plain | `Rendered pages are checked before release.` | `发布前会检查渲染后的页面。` | 通过 | 说的是发布前验收已渲染页面。 |
| 79 | `site.validation_structure` | plain | `The page structure is compared with the official source.` | `页面结构会与官方源码进行比较。` | 通过 | 表达校对页面结构及官方源的参照关系。 |
| 80 | `site.workflow_process` | plain | `Each unit moves through translation, automatic validation, Translation Quality Review, promotion, ready, projection, and publish; generated translations are never published directly.` | `每个单元依次经过 translation、automatic validation、Translation Quality Review、promotion、ready、projection 和 publish；译文不会在生成后直接发布。` | F01 | F01。用户面前的工作流步骤保留成段未本地化普通英文。 |
| 81 | `site.workflow_publish` | plain | `Publishing builds a complete localized projection from canonical ready candidates, requires every workflow TranslationUnit to be ready, then creates the production binary, release.json, and SHA256SUMS and verifies the complete bundle.` | `发布时，从 canonical ready candidates 构建完整的本地化 projection，要求工作流中的所有 TranslationUnit 均为 ready，再生成生产二进制文件、release.json 和 SHA256SUMS，并验证整个发布包的完整性。` | F01 | F01。保留 canonical ready candidates、projection 等未解释的普通英文流程措辞。 |
| 82 | `site.workflow_review` | plain | `Automatic checks protect structure, parse present content, compare it with the official source, validate rendering and pages, and check Example Go content. An independent translation quality review is still required before promotion.` | `自动校验覆盖结构保护、present 解析、与官方源码的结构比较、渲染与页面验证，以及 Example Go 内容校验。通过这些检查后，仍须独立完成翻译质量审核，才可 promotion。` | F01 | F01。“才可 promotion”缺少中文动作表述。其余 present、Example 与自动校验项目身份成立。 |
| 83 | `site.workflow_title` | plain | `From TranslationUnit to production` | `从 TranslationUnit 到正式发布` | 通过 | TranslationUnit 是正式内容单元类型，可以保留。 |
| 84 | `site.workflow_units` | plain | `TranslationUnit represents both complete Pages and eligible Examples: a Page is a complete present.Section, while an Example is a complete .go file containing translatable natural-language comments.` | `TranslationUnit 统一表示完整的 Page 和符合条件的 Example：Page 是完整的 present.Section，Example 是包含可翻译自然语言注释的完整 .go 文件。` | 通过 | Page、Example、TranslationUnit、present.Section 与 .go 都是受保护的具体身份。 |
| 85 | `support.address` | plain | `Address` | `地址` | 通过 | 对应收款地址字段。 |
| 86 | `support.advertising_title` | plain | `Advertising notice` | `广告说明` | 通过 | 广告提示区标题。 |
| 87 | `support.asset` | plain | `Asset` | `资产` | 通过 | 资产类别标签和网络字段分开。 |
| 88 | `support.copied` | plain | `Copied` | `已复制` | 通过 | 复制成功后的提示，不会在失败分支显示。 |
| 89 | `support.copy_address` | plain | `Copy address` | `复制地址` | 通过 | 复制的对象为地址，辅助名称正确。 |
| 90 | `support.copy_reference` | plain | `Copy reference` | `复制支持备注` | 通过 | 辅助名称与支持备注字段对应。 |
| 91 | `support.copy_uid` | plain | `Copy UID` | `复制 UID` | 通过 | UID 为被复制的账户标识。 |
| 92 | `support.intro` | plain | `You can also voluntarily support the continued maintenance of this language version. Your support helps this version continue to be maintained and developed.` | `您也可以自愿支持简体中文版本的持续维护。您的支持将帮助这一语言版本持续维护和发展。` | 通过 | 自愿支持语义保持，当前语言限定为简体中文。 |
| 93 | `support.minimum_deposit` | plain | `Receiving-side minimum` | `收款侧最低金额` | 通过 | 收款端最低金额的方向正确。 |
| 94 | `support.network` | plain | `Network` | `网络` | 通过 | 技术网络标签，保留网络值本身。 |
| 95 | `support.platform_help` | plain | `Same-platform users can use an internal UID transfer. Check the platform for details.` | `同平台用户可使用 UID 站内转账，具体以平台显示为准。` | 通过 | 保留同平台前提与实际平台为准。 |
| 96 | `support.platform_title` | plain | `Platform internal transfer (optional)` | `平台内转账（可选）` | 通过 | 站内与可选属性均保持。 |
| 97 | `support.reference_help` | plain | `If your payment service supports a note or reference, you can use this value.` | `如果付款服务支持备注或付款参考信息，可以使用此值。` | 通过 | 说明需要付款服务支持备注或参考字段。 |
| 98 | `support.reference_label` | plain | `Support reference` | `支持备注` | 通过 | 辅助用途为支持备注，用词和复制按钮一致。 |
| 99 | `support.section_title` | plain | `Support & operating costs` | `支持与运营成本` | 通过 | 支持和运营成本并列。 |
| 100 | `support.translation_title` | plain | `Support this language version` | `支持简体中文版本` | 通过 | 限定是当前简体中文版本。 |
| 101 | `support.uid` | plain | `UID` | `UID` | 通过 | 技术名 UID 保留。 |
| 102 | `support.usdc_network_only` | plain | `Send USDC only through the Base network.` | `仅通过 Base 网络发送 USDC。` | 通过 | 保留资产与唯一网络的约束。 |
| 103 | `support.usdt_network_only` | plain | `Send USDT only through the Tron (TRC20) network.` | `仅通过 Tron (TRC20) 网络发送 USDT。` | 通过 | 保留资产与唯一网络的约束。 |
| 104 | `support.wrong_network_warning` | plain | `Using the wrong asset or network may result in loss of funds.` | `使用错误的资产或网络可能导致资金损失。` | 通过 | 准确保留用错资产或网络的资金损失风险。 |
| 105 | `theme.dark` | plain | `Dark theme` | `深色主题` | 通过 | 对应深色状态图标。 |
| 106 | `theme.light` | plain | `Light theme` | `浅色主题` | 通过 | 对应浅色状态图标。 |
| 107 | `theme.system` | plain | `System theme` | `跟随系统` | 通过 | 表达采用系统的主题偏好。 |
| 108 | `theme.toggle` | plain | `Toggle theme` | `切换主题` | 通过 | 主题按钮是切换动作。 |
| 109 | `toc.title` | plain | `Table of Contents` | `目录` | 通过 | 目录标签对应可展开页表。 |
| 110 | `tour.list_description` | plain | `Browse the modules and lessons in A Tour of Go, an interactive introduction to the Go programming language.` | `浏览 Go 语言之旅的模块和课程：一门面向 Go 编程语言的交互式入门课程。` | 通过 | 目录描述与教程、模块及课程范围一致。 |
| 111 | `tour.list_heading` | plain | `Welcome to a tour of Go` | `欢迎来到 Go 语言之旅` | 通过 | 品牌、欢迎语与目录表意正确。 |
| 112 | `tour.list_title` | plain | `Course directory — A Tour of Go` | `课程目录 — Go 语言之旅` | 通过 | 目录页 title 的栏目和站点身份正确。 |
| 113 | `tour.title` | plain | `A Tour of Go` | `Go 语言之旅` | 通过 | Go 语言之旅符合 glossary 强制用词。 |

## Article metadata · 7 项

各项均通过。标题及副标题已与目录和所属 Page 核对。

| # | Article | English 标题及副标题 | zh-CN 标题及副标题 | 证据 |
| --- | --- | --- | --- | --- |
| 1 | `basics.article` | `Packages, variables, and functions.` <br> `Learn the basic components of any Go program.` | `包、变量和函数` <br> `学习任意 Go 程序的基本组成部分。` | 包、变量、函数的根标题和“基本组成部分”说明匹配实际章节。 |
| 2 | `concurrency.article` | `Concurrency` <br> `Go provides concurrency constructions as part of the core language. This lesson presents them and gives some examples on how they can be used.` | `并发` <br> `Go 在语言层面提供并发构造。本课介绍这些构造及其使用方式。` | 并发能力在 Go 语言层面提供，介绍其使用方式的副标题与 goroutine、通道和互斥示例一致。 |
| 3 | `flowcontrol.article` | `Flow control statements: for, if, else, switch and defer` <br> `Learn how to control the flow of your code with conditionals, loops, switches and defers.` | `流程控制语句：for、if、else、switch 和 defer` <br> `学习如何通过条件语句、循环、switch 和 defer 控制代码流程。` | for、if、else、switch、defer 标识与子主题一致，条件、循环及流程顺序准确。 |
| 4 | `generics.article` | `Generics` <br> `Go supports generic programming using type parameters. This lesson shows some examples for employing generics in your code.` | `泛型` <br> `Go 通过类型参数支持泛型编程。本课展示如何在代码中使用泛型。` | 类型参数支持泛型编程，例子包括泛型函数及泛型类型，与说明一致。 |
| 5 | `methods.article` | `Methods and interfaces` <br> `This lesson covers methods and interfaces, the constructs that define objects and their behavior.` | `方法和接口` <br> `本课介绍方法和接口，即用于定义对象及其行为的构造。` | 方法和接口连贯，副标题的对象与行为语义和正文一致。 |
| 6 | `moretypes.article` | `More types: structs, slices, and maps.` <br> `Learn how to define types based on existing ones: this lesson covers structs, arrays, slices, and maps.` | `更多类型：结构体、切片和映射` <br> `学习如何基于现有类型定义新类型：本课涵盖结构体、数组、切片和映射。` | 标题列结构体、切片、映射，副标题正确计入数组，与正文各章对应。 |
| 7 | `welcome.article` | `Welcome!` <br> `Learn how to use this tour: including how to navigate the different lessons and how to run code.` | `欢迎！` <br> `了解如何使用本教程：如何在不同课程之间导航，以及如何运行代码。` | 欢迎标题及导航和运行示例的说明与 welcome 首课实际功能配合。 |

## Course SEO · 103 项

依据 schema v1，逐页使用完整英文原文、accepted zh-CN target 和术语表。下表的判断对应 description。

| # | Page ID | Catalog route | 当前 description | 判断 | 正文依据 |
| --- | --- | --- | --- | --- | --- |
| 1 | `welcome/1` | `/welcome/1` | 介绍 Go 语言之旅的模块与目录导航，以及运行、编辑和格式化示例程序、切换语法高亮等交互式学习操作。 | 通过 | 原文明确列出目录、运行、编辑、格式化和语法高亮，描述与实际控件和快捷操作对应。 |
| 2 | `welcome/2` | `/welcome/2` | 列出本教程提供的巴西葡萄牙语、日语、西班牙语等其他语言版本，并说明如何继续前往下一页。 | 通过 | 原文列明多语入口及下一页操作，举出的三种语言都在正式清单中。 |
| 3 | `welcome/4` | `/welcome/3` | 说明如何安装 Go 并在自己的计算机上运行独立版教程，从而离线构建和执行代码示例，同时也可继续使用网站版本。 | 通过 | 安装 Go 后运行独立版、在本机执行示例及继续使用网站，三者关系准确。 |
| 4 | `welcome/5` | `/welcome/4` | 介绍 Go 语言演练场在沙箱中编译、链接并运行程序的方式，以及时间、执行时长、CPU、内存和外部网络等限制。 | 通过 | 沙箱编译、链接、执行和时间、CPU、内存、外网约束均有原文依据。 |
| 5 | `welcome/3` | `/welcome/5` | 确认本教程的第一个模块已经完成，并引导学习者查看其他 Go 学习内容或直接进入下一课。 | 通过 | 首个模块完成，正文提供课程链接及下一课两个方向。 |
| 6 | `basics/1` | `/basics/1` | 讲解 Go 程序由包组成、程序从 main 包开始运行，以及导入路径最后一项通常与包名相同的惯例。 | 通过 | main 是运行起点，导入路径末段与包名相同是惯例。 |
| 7 | `basics/2` | `/basics/2` | 比较分别编写多个导入语句与使用括号分组的写法，并说明分组导入语句是更好的 Go 代码风格。 | 通过 | 多条 import 与括号内分组形式都在本页，分组属风格建议。 |
| 8 | `basics/3` | `/basics/3` | 说明大写字母开头的导出名如何决定包外访问权限，并通过将未导出的 pi 改为导出的 Pi 来理解包外访问限制。 | 通过 | 大写导出名、包外访问和 pi/Pi 的示例修改保持。 |
| 9 | `basics/4` | `/basics/4` | 介绍 Go 函数可以接收任意数量的参数，并以 add 函数为例说明参数类型写在变量名之后的声明语法。 | 通过 | 参数数目开放，add 示范参数名后写类型。 |
| 10 | `basics/5` | `/basics/5` | 讲解多个连续的具名函数参数具有相同类型时，如何仅在最后一个参数后保留类型，使声明更简洁。 | 通过 | 连续同类型具名参数的条件与省略位置准确。 |
| 11 | `basics/6` | `/basics/6` | 通过返回两个字符串的 swap 函数，说明 Go 函数可以一次返回任意数量的返回值。 | 通过 | swap 返回两个字符串，展示多返回值。 |
| 12 | `basics/7` | `/basics/7` | 介绍命名返回值及其说明作用、不带参数的裸返回，并解释为何裸返回只适合较短的函数以免影响可读性。 | 通过 | 命名返回值解释语义，裸返回与短函数可读性条件均保留。 |
| 13 | `basics/8` | `/basics/8` | 讲解 var 语句如何声明一组变量、类型在列表中的位置，以及变量声明可以位于包级别或函数级别。 | 通过 | var 声明列表、类型位置和两个声明级别保持。 |
| 14 | `basics/9` | `/basics/9` | 说明 var 声明可为每个变量提供初始值，并在有初始值时省略显式类型，让变量采用初始值的类型。 | 通过 | 逐变量初始值以及可省略显式类型时的推断关系保持。 |
| 15 | `basics/10` | `/basics/10` | 介绍函数内部使用短变量声明替代隐式类型 var 声明的方式，并说明这种写法为何不能用于函数外部。 | 通过 | 函数内短变量声明与函数外限制准确。 |
| 16 | `basics/11` | `/basics/11` | 概览 Go 的布尔、字符串、整数、浮点数和复数等基本类型，说明变量声明分组方式及整数类型的选择建议。 | 通过 | 类型类别、像 import 那样分组声明和整数选择建议保持。 |
| 17 | `basics/12` | `/basics/12` | 讲解未显式指定初始值的变量会获得零值，并分别说明数值、布尔类型和字符串对应的零值。 | 通过 | 数值、布尔值、字符串三个零值类别与正文一致。 |
| 18 | `basics/13` | `/basics/13` | 介绍将值转换为指定类型的表达式，并说明 Go 在不同类型的值之间赋值时需要进行显式转换。 | 通过 | T(v) 的转换语义及显式转换的教学对比保持。 |
| 19 | `basics/14` | `/basics/14` | 讲解省略显式类型时的类型推断，比较右侧为有类型值与无类型数值常量时，新变量类型的确定方式。 | 通过 | 有类型值与无类型数值常量的两条推断路径准确。 |
| 20 | `basics/15` | `/basics/15` | 说明使用 const 关键字声明字符、字符串、布尔值或数值常量，并指出短变量声明语法不能用于常量。 | 通过 | const 的值分类和不可用 := 均覆盖。 |
| 21 | `basics/16` | `/basics/16` | 介绍数值常量是高精度值、无类型常量会根据上下文取得所需类型，并说明 int 可存储整数的范围限制。 | 通过 | 高精度常量、上下文类型及 int 位宽限制均有原文依据。 |
| 22 | `basics/17` | `/basics/17` | 提示这一课已经完成，并说明可以返回模块列表选择后续学习内容，也可以直接继续下一课。 | 通过 | 课程完成后返回模块或进入下一课，未增加教学内容。 |
| 23 | `flowcontrol/1` | `/flowcontrol/1` | 介绍 Go 唯一的循环结构 for，说明初始化语句、条件表达式和后置语句的执行时机、变量作用域、终止条件以及括号与花括号规则。 | 通过 | 三个分号分隔的组成项、作用域及小括号和花括号规则准确。 |
| 24 | `flowcontrol/2` | `/flowcontrol/2` | 在基本 for 循环的基础上，说明初始化语句和后置语句都属于可选部分，可以根据需要省略。 | 通过 | 初始化和后置语句均可省略。 |
| 25 | `flowcontrol/3` | `/flowcontrol/3` | 说明省去初始化语句和后置语句后还可以省略分号，此时 Go 的 for 就相当于 C 语言中的 while。 | 通过 | 可省略分号的上下文与 C while 对照保持。 |
| 26 | `flowcontrol/4` | `/flowcontrol/4` | 讲解省略 for 的循环条件会让循环持续运行，从而用非常简洁的形式表达无限循环。 | 通过 | 缺少循环条件时无限循环的教学含义准确。 |
| 27 | `flowcontrol/5` | `/flowcontrol/5` | 介绍 Go 的 if 语句与 for 循环相似的语法规则：条件表达式不需要括号，但大括号始终必需。 | 通过 | 条件括号可省，大括号必需。 |
| 28 | `flowcontrol/6` | `/flowcontrol/6` | 讲解 if 可在判断条件前先执行一条简短语句，并说明其中声明的变量只在整个 if 语句内有效。 | 通过 | 短语句执行时机、变量作用域都对应原文示例。 |
| 29 | `flowcontrol/7` | `/flowcontrol/7` | 说明 if 简短语句中声明的变量也可用于各个 else 代码块，并结合函数调用解释示例中的求值顺序。 | 通过 | else 可见性和 pow 在 fmt.Println 前求值准确。 |
| 30 | `flowcontrol/8` | `/flowcontrol/8` | 练习使用循环和函数，以牛顿法反复改进猜测值来实现平方根计算，并比较停止条件、初始值与标准库结果。 | 通过 | 牛顿迭代、初始猜测、停止条件、标准库比较均有正文依据。 |
| 31 | `flowcontrol/9` | `/flowcontrol/9` | 介绍 Go 的 switch 如何执行首个匹配分支并自动结束该分支，以及 case 值不必是常量、相关值也不必是整数。 | 通过 | 首个匹配执行、默认不贯穿及 case 值限制准确。 |
| 32 | `flowcontrol/10` | `/flowcontrol/10` | 说明 switch 分支会从上到下依次求值，并在第一个匹配成功的分支处停止，不再计算后续条件。 | 通过 | 按源代码顺序求值且匹配即停，和 f 调用示例对应。 |
| 33 | `flowcontrol/11` | `/flowcontrol/11` | 讲解不带条件的 switch 与以 true 为条件的写法等价，可用于简洁表达较长的 if-then-else 链。 | 通过 | 无条件 switch 与 switch true 和长 if-then-else 的等价用途明确。 |
| 34 | `flowcontrol/12` | `/flowcontrol/12` | 介绍 defer 将函数调用推迟到外围函数返回时执行，但被延迟调用所使用的参数会立即求值。 | 通过 | 函数调用延迟与参数立即求值区分正确。 |
| 35 | `flowcontrol/13` | `/flowcontrol/13` | 讲解多个 defer 调用会被压入栈中，并在外围函数返回时按照后进先出的顺序依次执行。 | 通过 | 延迟调用按栈的后进先出次序执行。 |
| 36 | `flowcontrol/14` | `/flowcontrol/14` | 在课程结束后提供两种继续方式：回到模块列表寻找新的学习主题，或者紧接着进入下一课。 | 通过 | 课程完成说明与两条继续路径完整。 |
| 37 | `moretypes/1` | `/moretypes/1` | 介绍保存内存地址的指针、指针类型及其零值，以及取地址和解引用运算，并说明 Go 不支持指针算术运算。 | 通过 | 地址、零值、取地址、解引用和无指针算术齐全。 |
| 38 | `moretypes/2` | `/moretypes/2` | 通过简短示例介绍 Go 的 struct，说明结构体是一组相关字段组成的集合。 | 通过 | 结构体介绍和字段集合的定义相符。 |
| 39 | `moretypes/3` | `/moretypes/3` | 说明如何使用点号选择并访问结构体中的字段，掌握结构体字段访问的基本方式。 | 通过 | 点号字段访问与代码示例一致。 |
| 40 | `moretypes/4` | `/moretypes/4` | 讲解通过结构体指针访问字段时，可以使用与结构体值相同的点号写法，而不必显式进行解引用。 | 通过 | 指针的点号简写不需显式解引用。 |
| 41 | `moretypes/5` | `/moretypes/5` | 介绍结构体字面量如何列出字段值、按名称选择部分字段且不受顺序限制，以及如何获得结构体值的指针。 | 通过 | 部分命名字段初始化、顺序和 & 指针对应当前正文。 |
| 42 | `moretypes/6` | `/moretypes/6` | 讲解由元素数量和元素类型表示的 Go 数组，并说明数组长度属于类型的一部分，因此数组不能调整大小。 | 通过 | 固定长度是数组类型的一部分，不可调整。 |
| 43 | `moretypes/7` | `/moretypes/7` | 介绍切片是数组元素的动态灵活视图，说明切片类型，以及下界包含、上界不包含的半开区间取值规则。 | 通过 | 数组视图及下界包含、上界排除的范围准确。 |
| 44 | `moretypes/8` | `/moretypes/8` | 说明切片本身不存储数据，而是描述底层数组的一段；修改元素会影响底层数组及共享它的其他切片。 | 通过 | 共享底层数组带来的修改可见性与正文一致。 |
| 45 | `moretypes/9` | `/moretypes/9` | 比较数组字面量与不指定长度的切片字面量，说明后者会创建数组并构建一个引用该数组的切片。 | 通过 | 切片字面量省略长度并引用所建数组。 |
| 46 | `moretypes/10` | `/moretypes/10` | 讲解切片表达式省略下界或上界时采用的默认值，并比较多种表示同一完整范围的等价写法。 | 通过 | 两个默认边界及同一数组区间的示例准确。 |
| 47 | `moretypes/11` | `/moretypes/11` | 说明切片长度与容量的含义和获取方式，以及在容量足够时通过重新切片扩展长度，并观察超出容量时的结果。 | 通过 | 容量、长度、len/cap 与重切片边界均由正文支持。 |
| 48 | `moretypes/12` | `/moretypes/12` | 介绍切片的零值 nil，说明 nil 切片的长度和容量均为零，而且不存在底层数组。 | 通过 | nil 切片、零长度零容量和无底层数组保持。 |
| 49 | `moretypes/13` | `/moretypes/13` | 讲解内置 make 函数如何分配零值数组并返回引用它的切片，以及如何分别指定切片的长度和容量。 | 通过 | make 先分配零值数组，可分别指定长度及容量。 |
| 50 | `moretypes/14` | `/moretypes/14` | 说明切片可以容纳任意类型的元素，包括把其他切片作为元素来组织嵌套数据。 | 通过 | 切片元素可为切片，允许组合出嵌套数据。 |
| 51 | `moretypes/15` | `/moretypes/15` | 介绍内置 append 函数如何向切片添加值，并说明底层数组容量不足时会分配更大的数组并返回新切片。 | 通过 | append 的追加、容量不够时新数组及返回值准确。 |
| 52 | `moretypes/16` | `/moretypes/16` | 讲解使用 for 的 range 形式遍历切片或映射，以及遍历切片时每次迭代得到索引和元素副本的规则。 | 通过 | range 可用于切片和映射，后半句的两项规则明确限于切片。 |
| 53 | `moretypes/17` | `/moretypes/17` | 说明 range 遍历时如何忽略不需要的索引或值，以及只需要索引时省略第二个变量的简化写法。 | 通过 | 空白标识符和省略第二个循环变量的区别保持。 |
| 54 | `moretypes/18` | `/moretypes/18` | 练习实现 Pic 函数，创建由 8 位无符号整数切片组成的二维切片，并把计算出的数值解释为颜色来显示图片。 | 通过 | Pic 返回嵌套的 8 位无符号整数切片，生成图像的语义完整。 |
| 55 | `moretypes/19` | `/moretypes/19` | 介绍将键关联到值的映射，说明 nil 映射不能添加键，以及如何使用 make 得到已初始化且可用的映射。 | 通过 | nil 映射不可加键，make 返回可用映射。 |
| 56 | `moretypes/20` | `/moretypes/20` | 说明映射字面量的写法与结构体字面量相似，但映射中的每个元素都必须明确指定键。 | 通过 | 映射字面量必须给出键，与结构体写法比较准确。 |
| 57 | `moretypes/21` | `/moretypes/21` | 讲解映射字面量的顶层类型只是类型名时，可以在各个元素中省略重复的类型名称。 | 通过 | 顶层类型为类型名是省略元素重复类型的条件。 |
| 58 | `moretypes/22` | `/moretypes/22` | 介绍映射元素的插入、更新、获取和删除，并说明如何通过一次赋值同时获取元素值和存在性标志，以及键不存在时得到的零值。 | 通过 | 四种映射操作、同一次赋值取两结果及缺键零值均准确。 |
| 59 | `moretypes/23` | `/moretypes/23` | 练习实现 WordCount，返回记录字符串中每个单词出现次数的映射，并使用提供的测试检查成功或失败。 | 通过 | WordCount 返回单词计数映射，wc.Test 检查成败，摘要保留练习和验证两个动作。 |
| 60 | `moretypes/24` | `/moretypes/24` | 说明函数在 Go 中也是值，可以像其他值一样传递，并可作为另一个函数的参数或返回值。 | 通过 | 函数可作值传递、作参数和返回值。 |
| 61 | `moretypes/25` | `/moretypes/25` | 介绍闭包如何引用、访问和修改函数体外的变量，并说明每个返回的闭包都会绑定自己的变量。 | F02 | F02。原文的独立 sum 是 adder 示例的属性，摘要将范围扩大到任意返回的闭包。 |
| 62 | `moretypes/26` | `/moretypes/26` | 练习实现 fibonacci 函数，让它返回一个闭包，并在后续调用中依次生成斐波那契数。 | 通过 | 练习规定返回闭包并在后续调用依序产生斐波那契数。 |
| 63 | `moretypes/27` | `/moretypes/27` | 告知学习者本课已经结束，并引导其从模块列表寻找接下来的内容，或继续进入后续课程。 | 通过 | 恭喜页提供回模块列表或继续下一课。 |
| 64 | `methods/1` | `/methods/1` | 说明没有类的 Go 如何为类型定义方法，并介绍位于 func 关键字和方法名之间的特殊接收者参数。 | 通过 | Go 无类背景、类型上的方法及接收者位置准确。 |
| 65 | `methods/2` | `/methods/2` | 通过把 Vertex 的 Abs 方法改写为功能相同的普通函数，说明方法本质上是带接收者参数的函数。 | 通过 | Abs 改写普通函数且功能不变，突出接收者。 |
| 66 | `methods/3` | `/methods/3` | 说明非结构体类型也可以声明方法，但接收者类型必须与方法定义在同一个包中，不能来自其他包或内置类型。 | 通过 | 非结构体可声明方法与接收者本包限制准确。 |
| 67 | `methods/4` | `/methods/4` | 讲解指针接收者方法可以修改所指向的值，并通过 Scale 对比值接收者只操作原始 Vertex 副本的行为。 | 通过 | Scale 的指针修改和对值副本的影响区分正确。 |
| 68 | `methods/5` | `/methods/5` | 将 Abs 和 Scale 方法改写成普通函数，通过移除指针标记来观察行为变化，并思考编译所需的其他调整。 | 通过 | 移除指针记号、行为变化及编译思考是原练习步骤。 |
| 69 | `methods/6` | `/methods/6` | 比较函数与方法的指针间接引用：指针参数必须传入指针，而指针接收者方法可由值自动取地址后调用。 | 通过 | 函数指针参数与方法调用自动取地址的对比准确。 |
| 70 | `methods/7` | `/methods/7` | 从相反方向说明值参数函数必须接收值，而值接收者方法也能通过指针调用，此时 Go 会自动进行解引用。 | 通过 | 指针调用值接收者方法的自动解引用与例子一致。 |
| 71 | `methods/8` | `/methods/8` | 说明选择指针接收者的两个原因：修改所指向的值和避免每次调用复制数据，并给出同一类型统一接收者形式的建议。 | 通过 | 修改所指向值、避免复制和统一接收者方式三点均保留。 |
| 72 | `methods/9` | `/methods/9` | 介绍由一组方法签名定义的接口类型，以及接口类型的值如何保存实现这些方法的值，并分析 Vertex 示例中的错误。 | 通过 | 接口类型、方法签名及 Vertex 示例的错误都与当前页对应。 |
| 73 | `methods/10` | `/methods/10` | 讲解类型只需实现所需方法便会隐式实现接口，无需 implements 声明，从而让接口定义与具体实现彼此解耦。 | 通过 | 隐式实现没有 implements，定义与实现解耦。 |
| 74 | `methods/11` | `/methods/11` | 将接口值理解为值与具体类型组成的元组，并说明在接口值上调用方法时会执行其所持有的具体类型上的同名方法。 | 通过 | 元组及同名方法派发均指具体类型，未混同底层类型。 |
| 75 | `methods/12` | `/methods/12` | 说明接口内部的具体值为 nil 时仍会以 nil 接收者调用方法，同时该接口值本身并不等于 nil。 | 通过 | 含 nil 具体值的接口本身非 nil，仍进行方法调用。 |
| 76 | `methods/13` | `/methods/13` | 讲解 nil 接口值既不保存值也不保存具体类型，因此无法确定要调用的方法，并会在方法调用时产生运行时错误。 | 通过 | nil 接口没有值与具体类型，调用方法产生运行时错误。 |
| 77 | `methods/14` | `/methods/14` | 介绍零方法的空接口可保存任意类型值，说明 any 是 interface{} 的完全等价别名，并展示其处理未知类型值及 fmt.Print 参数的用途。 | 通过 | 空接口与 any 的恒等关系、fmt.Print 使用情形准确。 |
| 78 | `methods/15` | `/methods/15` | 讲解类型断言如何访问接口值的底层具体值，以及断言失败时触发 panic 或用双返回值安全判断的两种方式。 | 通过 | 单结果失败 panic 与双结果判定分工准确。 |
| 79 | `methods/16` | `/methods/16` | 介绍类型选择如何连续执行多个类型断言，根据接口值所保存值的类型进入不同分支，并确定分支变量的类型和值。 | 通过 | 保留类型选择、分支匹配和值及类型绑定。 |
| 80 | `methods/17` | `/methods/17` | 介绍 fmt 包定义的 Stringer 接口，以及能够用字符串描述自身的类型如何被 fmt 等包用于打印值。 | 通过 | fmt.Stringer 与按值使用字符串描述的关系准确。 |
| 81 | `methods/18` | `/methods/18` | 练习让 IPAddr 类型实现 fmt.Stringer，使四个数值组成的地址能够以点分四组的字符串形式打印。 | 通过 | IPAddr 的四个数组元素按点分形式输出。 |
| 82 | `methods/19` | `/methods/19` | 介绍表示错误状态的内置 error 接口，并说明函数调用方如何通过 error 是否为 nil 来区分成功与失败。 | 通过 | 内置 error 接口和 nil 检查的调用方职责准确。 |
| 83 | `methods/20` | `/methods/20` | 练习修改 Sqrt 以返回 error，为负数定义 ErrNegativeSqrt 错误类型，并分析 Error 方法中可能出现的无限循环。 | 通过 | 负数错误、ErrNegativeSqrt 与 Error 方法的递归危险来自正文。 |
| 84 | `methods/21` | `/methods/21` | 介绍表示数据流读取端的 io.Reader 接口与 Read 方法，说明返回的读取字节数、错误值和流结束时的 io.EOF，并演示 strings.Reader 的分块读取。 | 通过 | Reader 的字节数、错误、EOF 和按块读取示例准确。 |
| 85 | `methods/22` | `/methods/22` | 练习实现 Reader 类型，使其能够持续生成由 ASCII 字符 A 组成的无限数据流。 | 通过 | 生成无限 ASCII A 数据流是练习目标。 |
| 86 | `methods/23` | `/methods/23` | 练习实现包装另一个 io.Reader 的 rot13Reader，通过 Read 方法对数据流中的所有字母应用 rot13 替换密码。 | 通过 | 包装 Reader 和对字母做 rot13 的职责保持。 |
| 87 | `methods/24` | `/methods/24` | 介绍 image 包的 Image 接口及其颜色模型、边界和取色方法，并说明相关返回类型与预定义颜色实现。 | 通过 | 颜色模型、边界、取色和预定义实现均为正文重点。 |
| 88 | `methods/25` | `/methods/25` | 练习定义自己的 Image 类型，实现 image.Image 所需的边界、颜色模型和取色方法，并将结果显示为图片。 | 通过 | 练习实现 image.Image 并用 pic.ShowImage 显示结果。 |
| 89 | `methods/26` | `/methods/26` | 完成本课后，可以返回模块列表挑选新的学习方向，或者不离开当前学习流程而直接进入下一课。 | 通过 | 课程结束，两个入口与正文相符。 |
| 90 | `generics/1` | `/generics/1` | 介绍函数的类型参数和内置 comparable 约束，借助可比较类型的 Index 函数在切片中逐项查找匹配值。 | 通过 | 类型参数、内置 comparable 约束及 Index 搜索保持。 |
| 91 | `generics/2` | `/generics/2` | 讲解如何用类型参数定义泛型类型，并以可保存任意类型值的单链表说明泛型数据结构，再通过练习扩展其功能。 | 通过 | 类型参数用于泛型类型，单链表示例及扩展练习齐备。 |
| 92 | `generics/3` | `/generics/3` | 确认当前课程内容已学完，并提供返回模块目录查找新主题或顺序继续下一课的导航选择。 | 通过 | 课程已完和两项导航均有源依据。 |
| 93 | `concurrency/1` | `/concurrency/1` | 介绍由 Go 运行时管理的轻量级线程 goroutine，说明 go 语句的求值与执行发生在哪个 goroutine，以及共享内存访问为何必须同步。 | 通过 | 求值发生在当前 goroutine、执行发生在新 goroutine，地址空间和同步前提保留。 |
| 94 | `concurrency/2` | `/concurrency/2` | 讲解通道作为带类型的通信通路，如何在 goroutine 之间发送和接收值，并通过默认阻塞行为实现无需显式锁的同步。 | 通过 | 通道方向、默认阻塞和同步用途准确。 |
| 95 | `concurrency/3` | `/concurrency/3` | 介绍使用 make 指定容量来创建缓冲通道，并说明缓冲区满时发送会阻塞、缓冲区空时接收会阻塞。 | 通过 | make 指定缓冲大小，分别保持满时阻塞发送和空时阻塞接收。 |
| 96 | `concurrency/4` | `/concurrency/4` | 讲解发送者关闭通道、接收者检测关闭状态及使用 range 持续接收的方法，并说明何时需要关闭以及误用会引发 panic。 | 通过 | 关闭方、接收检测、range 和误送 panic 的教学主线准确。 |
| 97 | `concurrency/5` | `/concurrency/5` | 介绍 select 如何让 goroutine 等待多个通信操作，在某个分支可执行时选择它，并在多个分支就绪时随机选择。 | 通过 | 等待通信、就绪分支及多分支随机选择保持。 |
| 98 | `concurrency/6` | `/concurrency/6` | 讲解 select 中的 default 分支会在其他分支均未就绪时执行，从而尝试不会阻塞的通道发送或接收。 | 通过 | default 只在其他分支未准备好时执行，支持非阻塞尝试。 |
| 99 | `concurrency/7` | `/concurrency/7` | 以不同形状却保存相同序列的二叉树为背景，介绍利用 Go 并发机制和通道判断等价性的练习目标及 Tree 类型。 | 通过 | 二叉树形状、相同序列和并发/通道练习目标准确。 |
| 100 | `concurrency/8` | `/concurrency/8` | 练习实现并测试 Walk 来遍历二叉树并向通道发送值，再实现 Same 判断两棵树是否保存相同的值。 | 通过 | Walk 写通道与 Same 判断的实现、测试次序保持。 |
| 101 | `concurrency/9` | `/concurrency/9` | 介绍如何用互斥机制避免多个 goroutine 同时访问变量产生冲突，并通过 sync.Mutex、Lock、Unlock 与 defer 让代码块以互斥方式执行。 | 通过 | 互斥、Lock/Unlock 和 defer 解锁来自实际示例。 |
| 102 | `concurrency/10` | `/concurrency/10` | 练习运用 Go 并发特性并行执行 Web 爬虫，在避免重复抓取同一 URL 的同时安全管理已抓取记录。 | 通过 | 并行、禁止重复抓取及安全共享记录三个练习要求保持。 |
| 103 | `concurrency/11` | `/concurrency/11` | 汇总 Go 后续学习资源，包括 Go 文档、代码组织指南、标准库和语言规范，以及并发模式视频与幻灯片、通过通信共享内存代码导览、Web 应用教程、一等函数代码导览和 Go 博客。 | 通过 | 文档、规范、代码导览、并发材料、Web 教程和 Go 博客范围都有对应来源。 |

## Other surfaces · 22 项

逐份检查正式 source 文件及用户可见文案来源。表中的 findings 为文件直接负责或组合时涉及的事项。

| # | Owner | 实际 source 路径及 SHA-256 | 组合判断 |
| --- | --- | --- | --- |
| 1 | `language-registry-and-locale-profile` | `internal/tour/languages.go` <br> `4d25c9c1883b1475b14a4f2b90c9d4acde272da263881e1d6e9f1c8bfc0fd345` | 66 项 registry 与 profile 共用。英文名与自称语言成组展示，zh-CN 当前标识、北京时间、唯一 English 官方链接及 community 根 URL 的角色可从冻结 source 定位。 |
| 2 | `tour-shell-and-runtime` | `internal/tour/tour.go` <br> `e5d7bf8252abff3b024bc791114e7b18b5f532c8c02d5d9158482d2079875b40` | 英文和目标 UI 从同一 catalog 插入。parseLesson 将 Article 标题、副标题、Page 标题及代码文件送入目录和编辑器，脚本把操作、执行等字段注入对应 runtime。 |
| 3 | `production-runtime-transport` | `internal/tour/production.go` <br> `04eeecf58d42a55e515067396a25be9b43654232e45df4cc14d97949a2213f50` | Compile/format 是 HTTP 浏览器接口。HTTP 错误响应由 Tour 客户端显示已本地化通信提示，普通 Go 编译/运行诊断保留上游。包中的 execution.running、execution.error 是 context 提示引用，无客户端调用，实际可达键可从 JS 和 Bootstrap 逐个闭合。 |
| 4 | `project-visible-identity` | `internal/tour/project.go` <br> `bd0e9c947ba8af07c11dc22edb4346a291a984eb56d11dc48f97a8d5f1a1612c` | 机构、源码、上游链接和中文版权身份来自正式配置。zh-CN 使用 mainland 支持分支及中文支付品牌，标识符、金额、网络、UID 为配置值。 |
| 5 | `seo-visible-identity` | `internal/tour/seo.go` <br> `dc09d40a9c4a0d3aa9f9699b85a684feb104cb3642b71bca1f08750220397a64` | 投影按完整 lesson/page 路由绑定 description，与 canonical origin、list 结构一致；robots 和 sitemap 内容是机器数据。 |
| 6 | `playground-runtime` | `_content/js/playground.js` <br> `c0d45c117b044e8549b4118b46bbe0ca3f1c712c85cf21eecbc1d0d0a551cd14` | F03、F04。HTTPTransport 将已识别的超时原文和 ASCII 结尾符号带入 Tour 输出。共用独立 playground 的分享、版本和示例选择分支不由 Tour 编辑器调用。 |
| 7 | `tour-runtime/app` | `_content/tour/static/js/app.js` <br> `099aa1cca5d4e694fc1719411293ea5439dda8f4bbe45a40bf46213e981a51ed` | 路由分配指向欢迎页、列表和编辑器。旧 URL 自动跳转文字只入控制台，用户的标题和文案由组件绑定。 |
| 8 | `tour-runtime/controllers` | `_content/tour/static/js/controllers.js` <br> `c75d7baa777b516fd4f36fd5d61e3e5c3ac1d0efff0417bccbfd63f197112512` | Run/Format 等按钮与等待提示由 locale catalog 提供。格式化错误内容来自远端工具，连接失败则以 execution.communication_error 显示。 |
| 9 | `tour-runtime/directives` | `_content/tour/static/js/directives.js` <br> `2d1cc0a600ce3727ae0f9537f79b7500338688dae57737589f22d2bb3ebd0c95` | F07。PageUp/PageDown、目录和反馈模板及名称已核对。当前反馈动作的配置与本页标签不一致。广告生命周期和技术问题文字仅写 console。 |
| 10 | `tour-runtime/page` | `_content/tour/static/js/page.js` <br> `c95f29cdf827a5b288fa8296bf7b0b2711fbca0daf607098309825c52e189646` | 配置 transport、定位教程链接、主题切换及 Escape 关闭语言选单，无额外硬编码用户自然语言。 |
| 11 | `tour-runtime/services` | `_content/tour/static/js/services.js` <br> `f614587aeca0e46ccde10de9d1fbcb92ba3e558a2eb44ca111d67564c9e5ae73` | SPA 页面标题和 SEO 绑定完整 Page/Article/catalog 记录。错误兜底只在缺 key 分支，本包实际调用闭合。编译器输出、行号和内嵌 go.mod 属于教学或工具技术内容。 |
| 12 | `tour-runtime/support` | `_content/tour/static/js/support.js` <br> `2c6fb8da3271a29f19a1e6e0ddd76d5465991d746fcfa152e4b0690b1ebaef10` | 剪贴板成功提示走 support.copied 和 aria-live。copy command failed 走异常处理，没有显示为用户提示。 |
| 13 | `tour-runtime/values` | `_content/tour/static/js/values.js` <br> `adb346c81037d0c1a65a201ed6191c4f69a24d913ec0861f79b389581f6fed4f` | F07。模块及语言包来自 Bootstrap，Shift-Enter 和 Ctrl-Enter 分别调用运行和格式化。遗留路由表属兼容键。当前非空自定义反馈 URL 指向项目 Issues 列表。 |
| 14 | `tour-template/action` | `_content/tour/template/action.tmpl` <br> `db4cb2b06a009d226e7bc42388a4a1e61a31143a388daa36594e7c21314315e0` | F06。Present 标题、列表和强调走相应渲染节点。唯一有意义的树图在 image 模板缺少语言替代信息。 |
| 15 | `tour-template/home` | `_content/tour/template/home.tmpl` <br> `b4adce4d6cc8370424448467a1d6e017a24a33526874bdfea2e939150ffed401` | F01、F05。项目身份、说明、支持与费用、学习入口来自 catalog；流程段落和仅有空 alt 的首页 logo 链接见 findings。 |
| 16 | `tour-template/index` | `_content/tour/template/index.tmpl` <br> `161962d9073704b9ace70f7e77172e86818c67a52293be9ed6649b50da40168b` | F05。页眉、语言菜单、主题图标和公共页脚绑定已译 UI；图片单独作为首页链接而无可理解名称。 |
| 17 | `tour-partial/editor` | `_content/tour/static/partials/editor.html` <br> `1fc9e5eb93efcf3f3730f53a0fb6c6990f649a3b0f83602f30200da54685ece2` | F05。代码区、文件名、运行/终止/格式化/重置绑定准确，前后页链接只暴露符号 > 与 <。 |
| 18 | `tour-partial/feedback-button` | `_content/tour/static/partials/feedback-button.html` <br> `13c33a8869b9afeb14f7d6b6ca769d023e84343886e13a5e0c9504e23b449ed7` | F07。tooltip 从 feedback.open 取得，当前实际目的地无本页上下文。预填标题与正文仅用于配置未指定自定义 URL 的路径。 |
| 19 | `tour-partial/lesson` | `_content/tour/static/partials/lesson.html` <br> `a0a398aa091b075465a00c565bb9960180a278aee3343f6fd50deedf0cf94864` | 标题与说明采用 Article metadata 和课程目录提供的已译数据。 |
| 20 | `tour-partial/list` | `_content/tour/static/partials/list.html` <br> `89339f5288d56a145a6bd71fef1aa879cfd4e5591984050d7f75d3acab462742` | 目录页 heading、模块富文本、章节标题/说明来自本次已审条目；路由由对应 lesson ID 构成。 |
| 21 | `tour-partial/toc-button` | `_content/tour/static/partials/toc-button.html` <br> `58966d1f04de1bd90a8489efdec9232cb6f212a5ef6e1c260b4b1028bd95e604` | 目录入口 tooltip 用 toc.title，不夹杂硬编码语言。 |
| 22 | `tour-partial/toc` | `_content/tour/static/partials/toc.html` <br> `960edb464cc8c2b40b94c3c2db7bef777b69eba421bbdd08a922f3bf1deefaaf` | 目录内容组合模块、Article 与 Page 标题，并用当前 lesson/page 保持对应。 |

## TU composition context · 122 项

### Page context · 103 项

上方 SEO 表记录每个 Page 的完整英中正文语义对照依据。下表补充目录标题及交互示例文件绑定。Page 内容仅作组合上下文。

| # | Page identity | English 标题 → 当前中文标题 | 现场文件绑定 |
| --- | --- | --- | --- |
| 1 | `welcome/1` | `Hello, 世界` → `你好，世界` | `welcome/hello.go`；运行／格式化及目录绑定已对照 |
| 2 | `welcome/2` | `Go local` → `Go 本地化` | 无编辑器文件 |
| 3 | `welcome/4` | `Go offline (optional)` → `Go 离线版（可选）` | 无编辑器文件 |
| 4 | `welcome/5` | `The Go Playground` → `Go 语言演练场` | `welcome/sandbox.go` |
| 5 | `welcome/3` | `Congratulations` → `恭喜` | 无编辑器文件 |
| 6 | `basics/1` | `Packages` → `包` | `basics/packages.go` |
| 7 | `basics/2` | `Imports` → `导入` | `basics/imports.go` |
| 8 | `basics/3` | `Exported names` → `导出名` | `basics/exported-names.go` |
| 9 | `basics/4` | `Functions` → `函数` | `basics/functions.go` |
| 10 | `basics/5` | `Functions continued` → `函数（续）` | `basics/functions-continued.go` |
| 11 | `basics/6` | `Multiple results` → `多个返回值` | `basics/multiple-results.go` |
| 12 | `basics/7` | `Named return values` → `命名返回值` | `basics/named-results.go` |
| 13 | `basics/8` | `Variables` → `变量` | `basics/variables.go` |
| 14 | `basics/9` | `Variables with initializers` → `带初始值的变量` | `basics/variables-with-initializers.go` |
| 15 | `basics/10` | `Short variable declarations` → `短变量声明` | `basics/short-variable-declarations.go` |
| 16 | `basics/11` | `Basic types` → `基本类型` | `basics/basic-types.go` |
| 17 | `basics/12` | `Zero values` → `零值` | `basics/zero.go` |
| 18 | `basics/13` | `Type conversions` → `类型转换` | `basics/type-conversions.go` |
| 19 | `basics/14` | `Type inference` → `类型推断` | `basics/type-inference.go`（Example context） |
| 20 | `basics/15` | `Constants` → `常量` | `basics/constants.go` |
| 21 | `basics/16` | `Numeric Constants` → `数值常量` | `basics/numeric-constants.go`（Example context） |
| 22 | `basics/17` | `Congratulations!` → `恭喜！` | 无编辑器文件 |
| 23 | `flowcontrol/1` | `For` → `For` | `flowcontrol/for.go` |
| 24 | `flowcontrol/2` | `For continued` → `For（续）` | `flowcontrol/for-continued.go` |
| 25 | `flowcontrol/3` | `For is Go's "while"` → `For 是 Go 中的“while”` | `flowcontrol/for-is-gos-while.go` |
| 26 | `flowcontrol/4` | `Forever` → `无限循环` | `flowcontrol/forever.go` |
| 27 | `flowcontrol/5` | `If` → `If` | `flowcontrol/if.go` |
| 28 | `flowcontrol/6` | `If with a short statement` → `带简短语句的 If` | `flowcontrol/if-with-a-short-statement.go` |
| 29 | `flowcontrol/7` | `If and else` → `if 和 else` | `flowcontrol/if-and-else.go`（Example context） |
| 30 | `flowcontrol/8` | `Exercise: Loops and Functions` → `练习：循环与函数` | `flowcontrol/exercise-loops-and-functions.go` |
| 31 | `flowcontrol/9` | `Switch` → `Switch` | `flowcontrol/switch.go` |
| 32 | `flowcontrol/10` | `Switch evaluation order` → `Switch 的求值顺序` | `flowcontrol/switch-evaluation-order.go` |
| 33 | `flowcontrol/11` | `Switch with no condition` → `没有条件的 Switch` | `flowcontrol/switch-with-no-condition.go` |
| 34 | `flowcontrol/12` | `Defer` → `Defer` | `flowcontrol/defer.go` |
| 35 | `flowcontrol/13` | `Stacking defers` → `堆叠 defer` | `flowcontrol/defer-multi.go` |
| 36 | `flowcontrol/14` | `Congratulations!` → `恭喜！` | 无编辑器文件 |
| 37 | `moretypes/1` | `Pointers` → `指针` | `moretypes/pointers.go`（Example context） |
| 38 | `moretypes/2` | `Structs` → `结构体` | `moretypes/structs.go` |
| 39 | `moretypes/3` | `Struct Fields` → `结构体字段` | `moretypes/struct-fields.go` |
| 40 | `moretypes/4` | `Pointers to structs` → `指向结构体的指针` | `moretypes/struct-pointers.go` |
| 41 | `moretypes/5` | `Struct Literals` → `结构体字面量` | `moretypes/struct-literals.go`（Example context） |
| 42 | `moretypes/6` | `Arrays` → `数组` | `moretypes/array.go` |
| 43 | `moretypes/7` | `Slices` → `切片` | `moretypes/slices.go` |
| 44 | `moretypes/8` | `Slices are like references to arrays` → `切片类似于数组的引用` | `moretypes/slices-pointers.go` |
| 45 | `moretypes/9` | `Slice literals` → `切片字面量` | `moretypes/slice-literals.go` |
| 46 | `moretypes/10` | `Slice defaults` → `切片的默认边界` | `moretypes/slice-bounds.go` |
| 47 | `moretypes/11` | `Slice length and capacity` → `切片的长度与容量` | `moretypes/slice-len-cap.go`（Example context） |
| 48 | `moretypes/12` | `Nil slices` → `Nil 切片` | `moretypes/nil-slices.go` |
| 49 | `moretypes/13` | `Creating a slice with make` → `使用 make 创建切片` | `moretypes/making-slices.go` |
| 50 | `moretypes/14` | `Slices of slices` → `切片的切片` | `moretypes/slices-of-slice.go`（Example context） |
| 51 | `moretypes/15` | `Appending to a slice` → `向切片追加元素` | `moretypes/append.go`（Example context） |
| 52 | `moretypes/16` | `Range` → `Range` | `moretypes/range.go` |
| 53 | `moretypes/17` | `Range continued` → `Range（续）` | `moretypes/range-continued.go` |
| 54 | `moretypes/18` | `Exercise: Slices` → `练习：切片` | `moretypes/exercise-slices.go` |
| 55 | `moretypes/19` | `Maps` → `映射` | `moretypes/maps.go` |
| 56 | `moretypes/20` | `Map literals` → `映射字面量` | `moretypes/map-literals.go` |
| 57 | `moretypes/21` | `Map literals continued` → `映射字面量（续）` | `moretypes/map-literals-continued.go` |
| 58 | `moretypes/22` | `Mutating Maps` → `修改映射` | `moretypes/mutating-maps.go` |
| 59 | `moretypes/23` | `Exercise: Maps` → `练习：映射` | `moretypes/exercise-maps.go` |
| 60 | `moretypes/24` | `Function values` → `函数值` | `moretypes/function-values.go` |
| 61 | `moretypes/25` | `Function closures` → `函数闭包` | `moretypes/function-closures.go` |
| 62 | `moretypes/26` | `Exercise: Fibonacci closure` → `练习：斐波那契闭包` | `moretypes/exercise-fibonacci-closure.go`（Example context） |
| 63 | `moretypes/27` | `Congratulations!` → `恭喜！` | 无编辑器文件 |
| 64 | `methods/1` | `Methods` → `方法` | `methods/methods.go` |
| 65 | `methods/2` | `Methods are functions` → `方法就是函数` | `methods/methods-funcs.go` |
| 66 | `methods/3` | `Methods continued` → `方法（续）` | `methods/methods-continued.go` |
| 67 | `methods/4` | `Pointer receivers` → `指针接收者` | `methods/methods-pointers.go` |
| 68 | `methods/5` | `Pointers and functions` → `指针与函数` | `methods/methods-pointers-explained.go` |
| 69 | `methods/6` | `Methods and pointer indirection` → `方法与指针间接引用` | `methods/indirection.go` |
| 70 | `methods/7` | `Methods and pointer indirection (2)` → `方法与指针间接引用（2）` | `methods/indirection-values.go` |
| 71 | `methods/8` | `Choosing a value or pointer receiver` → `选择值接收者还是指针接收者` | `methods/methods-with-pointer-receivers.go` |
| 72 | `methods/9` | `Interfaces` → `接口` | `methods/interfaces.go`（Example context） |
| 73 | `methods/10` | `Interfaces are implemented implicitly` → `接口是隐式实现的` | `methods/interfaces-are-satisfied-implicitly.go`（Example context） |
| 74 | `methods/11` | `Interface values` → `接口值` | `methods/interface-values.go` |
| 75 | `methods/12` | `Interface values with nil underlying values` → `底层值为 nil 的接口值` | `methods/interface-values-with-nil.go` |
| 76 | `methods/13` | `Nil interface values` → `nil 接口值` | `methods/nil-interface-values.go` |
| 77 | `methods/14` | `The empty interface` → `空接口` | `methods/empty-interface.go` |
| 78 | `methods/15` | `Type assertions` → `类型断言` | `methods/type-assertions.go` |
| 79 | `methods/16` | `Type switches` → `类型选择` | `methods/type-switches.go` |
| 80 | `methods/17` | `Stringers` → `Stringer` | `methods/stringer.go` |
| 81 | `methods/18` | `Exercise: Stringers` → `练习：Stringer` | `methods/exercise-stringer.go`（Example context） |
| 82 | `methods/19` | `Errors` → `错误` | `methods/errors.go` |
| 83 | `methods/20` | `Exercise: Errors` → `练习：错误` | `methods/exercise-errors.go` |
| 84 | `methods/21` | `Readers` → `Reader` | `methods/reader.go` |
| 85 | `methods/22` | `Exercise: Readers` → `练习：Reader` | `methods/exercise-reader.go`（Example context） |
| 86 | `methods/23` | `Exercise: rot13Reader` → `练习：rot13Reader` | `methods/exercise-rot-reader.go` |
| 87 | `methods/24` | `Images` → `图像` | `methods/images.go` |
| 88 | `methods/25` | `Exercise: Images` → `练习：图像` | `methods/exercise-images.go` |
| 89 | `methods/26` | `Congratulations!` → `恭喜！` | 无编辑器文件 |
| 90 | `generics/1` | `Type parameters` → `类型参数` | `generics/index.go`（Example context） |
| 91 | `generics/2` | `Generic types` → `泛型类型` | `generics/list.go`（Example context） |
| 92 | `generics/3` | `Congratulations!` → `恭喜！` | 无编辑器文件 |
| 93 | `concurrency/1` | `Goroutines` → `goroutine` | `concurrency/goroutines.go` |
| 94 | `concurrency/2` | `Channels` → `通道` | `concurrency/channels.go`（Example context） |
| 95 | `concurrency/3` | `Buffered Channels` → `缓冲通道` | `concurrency/buffered-channels.go` |
| 96 | `concurrency/4` | `Range and Close` → `range 和 close` | `concurrency/range-and-close.go` |
| 97 | `concurrency/5` | `Select` → `select` | `concurrency/select.go` |
| 98 | `concurrency/6` | `Default Selection` → `默认选择` | `concurrency/default-selection.go` |
| 99 | `concurrency/7` | `Exercise: Equivalent Binary Trees` → `练习：等价二叉树` | `/tour/static/img/tree.png`（F06） |
| 100 | `concurrency/8` | `Exercise: Equivalent Binary Trees` → `练习：等价二叉树` | `concurrency/exercise-equivalent-binary-trees.go`（Example context） |
| 101 | `concurrency/9` | `sync.Mutex` → `sync.Mutex` | `concurrency/mutex-counter.go`（Example context） |
| 102 | `concurrency/10` | `Exercise: Web Crawler` → `练习：Web 爬虫` | `concurrency/exercise-web-crawler.go`（Example context） |
| 103 | `concurrency/11` | `Where to Go from here...` → `接下来……` | 无编辑器文件 |

### Example context · 19 项

完整 source 和 target 已与对应 Page 的交互示例绑定核对。两项 SHA-256 顺序为英文原件和中文候选，由包内字节重算。

| # | Example identity | 关联 Page | Source / target SHA-256 | 组合判断 |
| --- | --- | --- | --- | --- |
| 1 | `example:basics/numeric-constants.go` | `basics/16` | `338906e7c0e0d5e81312c97b37638442b48a621d59e69215be78eed6bd003544` <br> `27fedddb430619798e50fdd0cbafc78743b2166e167e5b37775d55c22d77aa1b` | 100 位左移、99 位右移和两个常量与数值常量页相符，字面量保留。 |
| 2 | `example:basics/type-inference.go` | `basics/14` | `fb638103bfaf5990d88398765cf801cee94cd8e199cace94740cebe562afc33d` <br> `2581ea52485a51eed438dc72585d702948ea68dd2d80e072956d41527840e32e` | 修改 v 的说明对应类型推断练习，输出字面量保持。 |
| 3 | `example:concurrency/channels.go` | `concurrency/2` | `8c3ce8583c8274e42ee0522989bf4cf2003b6f8045bcb6b16a6a79364f97aa70` <br> `2db4d19d1c3a1ff490b202eb1c1463079e61c7db6c361fc3010d0392948b022e` | 通道发送 sum、从 c 接收和教程方向一致。 |
| 4 | `example:concurrency/exercise-equivalent-binary-trees.go` | `concurrency/8` | `184cbbd1e662b64de6e6928d4af6f2469c7bccdbc9a8b5f477c1b694b9ab02b1` <br> `7e9342acc36e7480b78c731fac5e52342624b3ec9c539abf3d3937ab25aab081` | Walk 遍历 t 并向 ch 发送，Same 比较 t1/t2，和两课练习描述一致。 |
| 5 | `example:concurrency/exercise-web-crawler.go` | `concurrency/10` | `bd6226dcae3b663a3aa1cbf502d840357ac0efb6de46e7a66612ca2834cf5e37` <br> `3cf48de43fe78d8691853860517551629fff5b88cf46013755e701241a7a7174` | Fetcher 的正文及 URL 列表、递归深度和两个 TODO 均对应教学目标，预设字符串保留。 |
| 6 | `example:concurrency/mutex-counter.go` | `concurrency/9` | `74488ecc347a123c8538069175ffeef5ea38577bb37b2c7a9ceb6bba47ab02b4` <br> `4a2696b4934fbeb497de2551949e7ea868d919aff206bf3a7894482a7e43bfb8` | SafeCounter、Inc、Value 与持锁访问映射的中文注释对应各自行代码。 |
| 7 | `example:flowcontrol/if-and-else.go` | `flowcontrol/7` | `9d3030966f45fb90105c0325c9a090e8ac3fce2e7c4b10106d8f75caf0e536cf` <br> `0cdc1c2a8c77f71638d3183d1d0fd5a4fba73f1852ad7c996e02784ff91e109a` | v 在 if 外不可用的注释与 if/else 作用域讲解一致。 |
| 8 | `example:generics/index.go` | `generics/1` | `398dd72a4b01efa279d571667bedbcccd1bbbceaeb77218635db48edf38fd983` <br> `221bed57ef9b29cbcfe36c690220eb2557c41e7785790846702f2576acc4280c` | Index 的索引及 -1 约定、comparable 和 int/string 切片都与泛型页对应。 |
| 9 | `example:generics/list.go` | `generics/2` | `ab72fc4fd321f507abde796abe0830876e0f8bcd8661d9ce4ac34c3da2f68060` <br> `da99d4364204250f673995a42deb4423d2f53745805f8c5103f9ad7d8bcde65e` | 单向链表 List 的泛型说明与类型参数及 next、val 结构一致。 |
| 10 | `example:methods/exercise-reader.go` | `methods/22` | `7f5acb25434e41b1641fffd602725903cd2e217fb7f8809596c4369ac0900137` <br> `eaeb6666f8fcf804f3dfdd1ba20900a2750538a38097326549dc549031905820` | MyReader 上待实现的 Read 签名与题目一致。 |
| 11 | `example:methods/exercise-stringer.go` | `methods/18` | `b5bd782b7e0e7cd9541df782ccac827e8373a0867011f3fc998b8895fb470efc` <br> `ffcaf5ccbd52b6e088416614ad10e7e46af8bacefac29211e89bd515716c03b5` | IPAddr 的 String() string 待办和四字节地址练习一致。 |
| 12 | `example:methods/interfaces-are-satisfied-implicitly.go` | `methods/10` | `44e0699af42c651abaa67a36b4c48143d33a8651adb0a6bb8e285b65ec058dc2` <br> `0e719925f60f127be033ec587ff34d5607ad6eb73c9ca59970aa2ea4eb9ff917` | T 的 M 方法和 I 接口满足关系与隐式实现课程一致。 |
| 13 | `example:methods/interfaces.go` | `methods/9` | `2530ef039212284377a46fe1063db6206d8db3a42a8138c6eed44275bb7eb10b` <br> `5879a71a6159014671192e1e85320489cdc73700c17ec903b9cf363da2e318ee` | Abser 的 MyFloat、*Vertex 与 Vertex 区分对应源码中的编译示范。 |
| 14 | `example:moretypes/append.go` | `moretypes/15` | `655ee5085fec61bcb38c9f029741bb1a06a414f94b8b36ed0362055b0d6b10bb` <br> `94d5c2878fb7f6d21f50a9961b196942cd4ca73564e3f853ffa0ff361b305a03` | append 可用于 nil、按需增长、可追加多个元素，和切片教学一致。 |
| 15 | `example:moretypes/exercise-fibonacci-closure.go` | `moretypes/26` | `a04ba02819628af3c95c045330a5ce733f9f182e755e6ba74e78c0aea602530c` <br> `1ec4b47beb1768dfd102b64d67b14dba067b36805fb1a699ae64fd76d8049f0d` | 返回一个再返回 int 的函数，符合闭包练习。 |
| 16 | `example:moretypes/pointers.go` | `moretypes/1` | `bbc4a25d868979e959aa383f0de7894135e7f8ae4b2d766e653a033178a9a378` <br> `1e4746e0f45fbf670110c4f34f4b6fcf25452b163e2c91d79755e15a369588bf` | p 先后指向 i 和 j，中文位置对应取值、设置和间接除法。 |
| 17 | `example:moretypes/slice-len-cap.go` | `moretypes/11` | `b2e5f7a96c8a04998c150ebe6ce344bc198db8b18f4826e6a85ff75ae3033f98` <br> `46819860d2bf3a99eb124948e4169f612c1987c05a7f0e3e8522a895c6ecc2d7` | 重新切片归零长度、扩展和跳过前两项与 len/cap 课程一致。 |
| 18 | `example:moretypes/slices-of-slice.go` | `moretypes/14` | `545cde9f9bc3ec940adbdcac0a801f5e834b6ee3cd5bf1b780f6f81d556562b3` <br> `51279a906ccd7a630bed63f289e057d236301ff4a21e9308fa29fe4acf9e1de2` | 井字棋初始化与轮流落子注释对应实际切片和程序。 |
| 19 | `example:moretypes/struct-literals.go` | `moretypes/5` | `c54fd1b039d00a926550fd74ac26c6ed6388c8ca6fe043e64ebdaad921ba2761` <br> `7d209a9cdd6f69f0bb249ababce7cbe62df1855da959a92665e50275649e3d27` | 四个字面量注释分别覆盖命名、默认零值及指针身份。 |

## 复核说明

- 已结合完整上下文核查 251 条机器 attention，包含 121 条 Page／Example、35 条 UI、95 条 metadata 提示。技术名、命令、键位、类型和方法、示例输出字面量及各语言自称均按语义和源身份核查。实际语言遗漏、限制范围和呈现问题见 findings。
- 所有富文本 UI 的标签、属性、链接及占位符保持。当前语言身份、唯一英语官方链接和 66 个 registry／profile 的关联已核对。运行、导航、反馈和图像以冻结材料的实际调用或呈现链为依据。
- Stage A 为 failed，共 7 个 findings。Preview 保留 scaffold 的操作方 placeholder。

STOP=before-tour-surface-record-a
