# Locale Surface Review Evidence: zh-CN

## Mechanical identity

- locale: `zh-CN`
- review-id: `20261220-zh-CN-tour-current-surface-012`
- reviewer: `chatgpt-work-zh-CN-full-rereview-20261218-001`
- date: `2026-12-20`
- reviewer bundle SHA-256: `bbb90509f1ce3890e92910514006c012a176c6bb148099dfcd93f29c2cc6a8e1`
- review package SHA-256: `e7b3375f9bb024c64cabcdb8e30c66eb1bb04e8377e2d9e7b2640adb86d81f6b`
- coverage: pages=103, ui=118, articles=7, translation_units=122, other_surfaces=22
- production state at scaffold time: `live`
- public identity: `https://go-dev.shuijingwanwq.com/` (`go-dev.shuijingwanwq.com`)

## Reviewer conclusions

- language quality review result: `passed`
- findings: `none`
- preview acceptance result: `OPERATOR_TO_COMPLETE`

## Final decision

- decision: `passed`

## 输入身份与核验

独立复核使用两份冻结 ZIP、当前 scaffold 和 Surface 011 evidence。已逐成员核验 UTF-8、CRC、路径及唯一性、完整清单、manifest 的 package/authority/attention 引用和 SHA-256，并重算全部 Page 英中正文、glossary 原文及 22 份源码 SHA-256。原始 UI/metadata 文件的身份来自包内 inputs。独立 corpus、source manifest、receipt 及 finalization 资格采用维护者交接。

| 输入 | 证据 |
| --- | --- |
| 项目 / 范围 | `shuijingwan/go-tour-i18n` · `zh-CN / tour-v1` · `current-locale-surface-successor-review` |
| 审核 HEAD 与模型 | `564a52b0cc8452f9728e35e61a4adefed2c76581`（交接） · `gpt-6.2-sol-high`（同一 Work 会话已确认的高配置） |
| 当前 Reviewer ZIP | `zh-CN-tour-current-surface-20261220-012-reviewer.zip` · 1,016,461 bytes · 11 个成员 · bundle/package schema 2/2 |
| 原 scaffold | 843 bytes · SHA-256 `59013e36b35c19eb55e3a13e69774fa07752fcffaedf470693b0b0247c79279a`。保留机械字段和 Preview 操作方占位符。 |
| 前次审核 | `20261220-zh-CN-tour-current-surface-011` · `failed`，6 项 CLOSED，F05 两个实例尚未关闭。 |
| 前次 ZIP / package SHA-256 | `7ed2b6a7b36875ebb3f0de51e5f48d7d9baf46638c02a75fdb8681f8dcef8d04` / `d7875bd234ebdab394d79370c51661c91a4d0c0b3880bb6b4f7a158dbf6ac81d` |
| 前次 evidence | 113,195 bytes · SHA-256 `098aee67250c513e04927dc9e236d4e4596696a3c9626e6d2cd7bb524cc1d73c`。原件与逐项记录实际读回并核验。 |
| 英文 UI | `internal/tour/ui/en.json` · `043e10aa707ddf51693649a9850d4e8bd6aa922ff1d6d69a9acce94cc7169548` |
| 中文 UI | `internal/tour/ui/zh-CN.json` · `7bdebf6fe2f14dcd337b104bf72f6945d286b15ca94fc8bd0b67a7ec39fb5bcd` |
| Article metadata | `locales/zh-CN/article-metadata.json` · `b35eec52636238836fb9d904dbf03a627a2ccd95dc4279567e13001f32b836a6` |
| Course SEO | `locales/zh-CN/course-metadata.json` · `18e497723885d1ecfaabcb2475a249037b2d2e2c0ed1131e30ec6f116fa0c525` · schema v1 |
| Catalog / source 引用 | `649ffa97875e8f54eb2c77f4fd82eb1d9ee73d9c8a532a82dbd3522560ee3871`。103 个 route 与 Page ID 的对应及顺序逐项相同。 |
| 语言策略 | `locales/zh-CN/locale.json` · `42e7081387691e93dc3547f2fc3b3d40a945435b97403f23c22909fbe3b73ee8` |
| 完整 glossary | `locales/zh-CN/glossary.yaml` · `8274adcbf02829356d814a6bed6b77bf9e4508d850c0eed7efabd1fcbecbe54c` · 177 条 |
| Glossary Review | `20261220-zh-CN-unified-glossary-project-source-001` · `32ae8ae771512da953f2931bd828addfac37c223bb24446c6ea718e1507d4205`（交接） |
| Project source manifest identity | `4be2119f5b56136c2e995f58d1a6a9bee876c2058e5455c951fb1566411ac16f`（交接） |
| Current global identity / upstream | `2c72dbf390d0ccc9e637bab24c4928c4e2113ec952126ff6f89a141200094fe1` / `fda1870763c2d1c14862ea4943971afb20251f11`（交接） |
| Corpus 文件 SHA / 语义身份 | `b6f38f569078c4dba33e63dba066059788ed9062db0eb31434b28d93694901c5` / `f8aabe403347b834f3bc1897db69f839461ebaa8dfe5c44de43f892535a11a65`（交接） |
| TU Finalization | `qc-016` · `5e88a14f13193a5fcfa3b64f9e052533d70e5b0486a217f827c81d0fbcb08924`（交接） |
| 正式资格交接 | `CURRENT_CHECK=PASS`、`PROJECT_SOURCE_SUCCESSOR=PASS`、`SOURCE_CHANGED_UNIT_COUNT=0`、`SOURCE_CHECK=PASS`、`CORPUS_CHECK=PASS`、`GLOSSARY_REVIEW_CURRENT=PASS`。 |

## 冻结规范

当前八份 authority 与 011 相同。复用已读条款，并核实现行 Stage A、证据格式、schema v1 SEO、同类缺陷及职责边界。

| 规范 | SHA-256 |
| --- | --- |
| `docs/LANGUAGE_DEFECT_EXHAUSTION.md` | `fdc1e955f847463f6ab661360aa3e50f193db74e3e6b95d323ce022e8f90d071` |
| `AGENTS.md` | `a9f0c8fb15b0398b6274be6f11ebb1dadfd442ebf9b06e889ee201764567c4be` |
| `docs/WORKFLOW_HANDOFF.md` | `7f596cc7b1a23bca0a01138f6b3aaa0c432bd7eba1c6a02455c13cb4b7e4e83a` |
| `docs/CHATGPT_LANGUAGE_GENERATION.md` | `1b212770ad8e8459ca1a04139354f156c239da440b765ff8bff178dd0e3b4e55` |
| `docs/COURSE_SEO_METADATA.md` | `58b68775fcb88243deb4a00d9aa9b7d3a53ec1f51596d7a32532807497b4196e` |
| `docs/GLOSSARY_REVIEW.md` | `64ca9879769721049c8c6583d0946b1f18e78e7c6b406d9f7fb99494cf7d9a5b` |
| `docs/LOCALE_SURFACE_REVIEW.md` | `9f48aaf4c3361040c1fd7a3bd1859dc9bb062666f46f699519c966820755dbbb` |
| `docs/TRANSLATION_QUALITY_REVIEW.md` | `16573d7efaaef80040180dcc61423e4037d71f51f86766c7cbe12209789d3011` |

## 差异与完整覆盖

当前 package 与 011 的唯一不同字段为 `other_surfaces`。其中仅下列两份共享 presentation source 的源码字节和 SHA-256 改变。引用清单未变。英文 UI、中文 UI、Article metadata、SEO、glossary、locale policy、Catalog、103 对 Page 和 19 对 Example 的完整 source/target 及元数据均逐项相同。250 条 language attention 也相同，复用其已有判断。

| 范围 | 当前覆盖 | 证据复用及复审 |
| --- | --- | --- |
| UI | 118/118 | 逐项复用正式英中记录。重新核对 toc.title、两条方向名称和 footer.home 的当前组合。 |
| Article metadata | 7/7 | 正式标题、副标题和章节关系相同，复用 011。 |
| Course SEO | 103/103 | 全量 v1 记录、正文、glossary 与 route 均相同。复用 011 的语义比较与精确／规范化重复检查。 |
| Other surfaces | 22/22 | 20 份源码及引用逐项相同。controllers 与 editor 模板两项重审，并复核未改的目录和 SPA 消费路径。 |
| TU composition | 122/122 | 103 Page ＋ 19 Example，正文与身份全量复用。重新检查共享导航对全部课程页的组合影响。 |
| 当前非 TU 合计 | 250/250 | 248 项记录原文相同，2 项 presentation source 变更。没有增删、重复和遗漏。 |

| 实际变更文件 | 011 SHA-256 | 012 SHA-256 |
| --- | --- | --- |
| `_content/tour/static/js/controllers.js` | `0b053e2e95cd869cf52cf73a71a869139429d5791cfd324df40cb11e5d817618` | `37a6646c154a75f8cb9d1be717656cdc29a53c9a9825584cbf6cccd62c7570f4` |
| `_content/tour/static/partials/editor.html` | `59b9179150731891b193a599ed491205564e4551013d32ae13ff3418e166bad7` | `1398620dad1680ed5a709b93b756168cf7c735e691a5144326173ff14d779132` |

## 原 Findings 继承与关闭结论

| Finding | 012 结论 | 对 011 已关闭证据的核验 |
| --- | --- | --- |
| F01 | CLOSED | 三条工作流 UI 与 `home.tmpl` 相同。翻译、校验、独立审核、ready、投影和发布的关系未受导航修改影响。 |
| F02 | CLOSED | `moretypes/25` 的 source、accepted target、v1 description、route 和 glossary 相同。描述中独立 sum 变量仍限于 adder 示例。 |
| F03 | CLOSED | `playground.js`、bootstrap 与超时 UI 相同。已识别 HTTP 超时仍取完整本地化提示，原样输出与编译/诊断路径未受影响。 |
| F04 | CLOSED | 普通退出、带状态退出和超时三种完整 locale message、唯一 `{status}` 及中文标点组合相同。 |
| F05 | CLOSED | 两处课程边界均使用与实际目的地一致的目录名称。下文记录本轮独立复核。 |
| F06 | CLOSED | `action.tmpl`、唯一 `tree.png` 的课页引用与 `image.equivalent_binary_trees` 英中替代信息相同。编辑器模板仍消费同一课页内容。 |
| F07 | CLOSED | `feedback.open`、feedback directive、tooltip 和默认 GitHub Issues 列表目的地相同，目录及课页入口沿用已闭合链。 |

### F05 独立复核

`controllers.js:54–69` 从当前课节及页码求 `pageDestination`。存在相邻课页时使用 `navigation.previous_page` 或 `navigation.next_page`，若目录边界没有相邻课页则使用 `toc.title`。点击后的 `gotoPage` 在 `controllers.js:71–86` 消费同一结果，得到空值便走 `/tour/list`。冻结 `app.js:15–29` 明确将该路径绑定独立课程目录 `ListCtrl`，普通课页绑定 `EditorCtrl` 及 editor 模板。

`editor.html:11,13` 的两处 `aria-label` 分别调用 `navigationLabel(-1)`、`navigationLabel(1)`。从实际 DOM 模板属性声明取表达式，离线回放冻结 `EditorCtrl`、TOC 服务、模块目录与正式 Catalog，分别注入完整英文及中文 UI。先读取当页方向控件的名称，再调用同一个模板绑定的点击处理器，记录实际落点。以 103 个 Catalog route 的稳定序列为独立预期，每种语言各检查 206 个动作。复跑 011 的已存离线检查，确认目的地向量无变动，变化的可访问名称仅为两处目录回退。去掉对应 aria-label 后，对照新旧 editor 模板余下字节完全相同。视觉箭头、链接属性和点击绑定仍保持原意；真实 Chrome 检查由工程交接提供。

| 当前课页 | 方向 | 011 名称 | 012 英文／中文名称 | 冻结控制器目的地 | 结论 |
| --- | --- | --- | --- | --- | --- |
| `/tour/welcome/1` | 向前 | 上一页 | Table of Contents／目录 | `/tour/list` | F05 首课实例关闭 |
| `/tour/welcome/1` | 向后 | 下一页 | Next page／下一页 | `/tour/welcome/2` | 通过 |
| `/tour/welcome/2` | 向后 | 下一页 | Next page／下一页 | `/tour/welcome/3` | 普通页内通过 |
| `/tour/welcome/5` | 向后 | 下一页 | Next page／下一页 | `/tour/basics/1` | 跨课节通过 |
| `/tour/basics/1` | 向前 | 上一页 | Previous page／上一页 | `/tour/welcome/5` | 跨课节通过 |
| `/tour/concurrency/11` | 向前 | 上一页 | Previous page／上一页 | `/tour/concurrency/10` | 通过 |
| `/tour/concurrency/11` | 向后 | 下一页 | Table of Contents／目录 | `/tour/list` | F05 末课实例关闭 |

同一 scope 内，`welcome/1 → welcome/2 → welcome/1` 的前向名称依次为“目录 → 上一页 → 目录”。`concurrency/10 → concurrency/11 → concurrency/10` 的后向名称依次为“下一页 → 目录 → 下一页”。跨课节时以目的路由重新建立 `EditorCtrl` scope，前后页名称对应当前课节。目录走单独视图，重新进入课页后按该 route 查找边界。上述离线回放验证 scope 与实际路由配置衔接，工程报告的真实 Chrome 操作属于单独证据。

两个图片型首页入口保持 011 修复。 `home.tmpl:15` 的 site-logo 与 `index.tmpl:31` 的 go-logo 都是独立 `href="/"`，图片 `alt` 取 `footer.home`（Home／首页）。模板字节相同，名称和目的地复核通过。现行 Surface 规范要求名称和实达动作相符。本案普通翻页继续使用方向词，课程边界打开目录时用目录名称，符合两种实际动作。完整 206 个动作每种语言均通过，同类核查未见其他名称与目的地偏差。

本地离线复核使用冻结源码和包内数据。Maintainer 报告的 Chrome 结果未作为 Reviewer 自行执行的浏览器测试。

## UI · 118 项

当前完整英中值、kind、占位符和富文本结构逐项同 011。按本轮实际消费关系更新四个相关 key 的组合证据。

| # | Key | Kind | English source | zh-CN target | 证据来源 | 判断 | 逐项依据 |
| --- | --- | --- | --- | --- | --- | --- | --- |
| 1 | `editor.format` | plain | `Format` | `格式化` | 复用 011 | 通过 | 格式化动作与快捷键、教程链接上的“格式化”一致。 |
| 2 | `editor.imports` | plain | `Imports` | `导入` | 复用 011 | 通过 | 导入开关对应格式化时处理导入项的选项，和独立运行按钮分开。 |
| 3 | `editor.kill` | plain | `Kill` | `终止` | 复用 011 | 通过 | 终止运行中的任务，按钮显示时有活动 job。 |
| 4 | `editor.off` | plain | `Off` | `关闭` | 复用 011 | 通过 | 与开启配对，表示语法高亮或导入选项关闭。 |
| 5 | `editor.on` | plain | `On` | `开启` | 复用 011 | 通过 | 与关闭配对，表示语法高亮或导入选项开启。 |
| 6 | `editor.reset` | plain | `Reset` | `重置` | 复用 011 | 通过 | 复原当前代码文件初始内容，遵守 Reset 的术语。 |
| 7 | `editor.run` | plain | `Run` | `运行` | 复用 011 | 通过 | 运行对应远程编译执行，和教程操作文案一致。 |
| 8 | `editor.syntax` | plain | `Syntax` | `语法高亮` | 复用 011 | 通过 | 控制语法着色，“语法高亮”比孤立的“语法”更准确。 |
| 9 | `error.not_found` | plain | `404 page not found` | `404 页面未找到` | 复用 011 | 通过 | 同时保留 404 状态和页面找不到的意思。 |
| 10 | `execution.build_failed` | plain | `Go build failed.` | `Go 构建失败。` | 复用 011 | 通过 | 保留 Go 技术身份，表明构建失败。 本轮重走，工具诊断与中文状态各自保留。 |
| 11 | `execution.communication_error` | plain | `Error communicating with remote server.` | `与远程服务器通信时出错。` | 复用 011 | 通过 | 对应编译和格式化的通信失败分支。 本轮重走，与已识别远端执行超时的消息分支分开。 |
| 12 | `execution.exited` | plain | `Program exited.` | `程序已退出。` | 复用 011 | 通过 | 与普通退出分支完整绑定，中文句末由 catalog 提供。 |
| 13 | `execution.exited_with_status` | plain | `Program exited: {status}.` | `程序已退出：{status}。` | 复用 011 | 通过 | 唯一 {status} 原样保留，数字本身和中文句末分别由运行数据及 locale 文案提供。 |
| 14 | `execution.test_failed` | plain | `{count} test failed.` | `{count} 个测试失败。` | 复用 011 | 通过 | 单数分支正确保留 {count}，中文不需变形。 |
| 15 | `execution.tests_failed` | plain | `{count} tests failed.` | `{count} 个测试失败。` | 复用 011 | 通过 | 复数分支正确保留 {count}，和单数分支可共享中文表达。 |
| 16 | `execution.tests_passed` | plain | `All tests passed.` | `所有测试均已通过。` | 复用 011 | 通过 | 明确是全部测试通过。 |
| 17 | `execution.timed_out` | plain | `Program exited: process took too long.` | `程序已退出：执行超时。` | 复用 011 | 通过 | 捕获输出回放后显示完整超时通知，英语内部状态仍仅用于分支识别。 |
| 18 | `execution.vet_failed` | plain | `Go vet failed.` | `Go vet 检查失败。` | 复用 011 | 通过 | 保留 vet 身份，区别于构建和测试失败。 本轮重走，技术诊断与中文状态各自保留。 |
| 19 | `execution.waiting` | plain | `Waiting for remote server...` | `正在等待远程服务器……` | 复用 011 | 通过 | 等待远程服务器的进行状态与中文省略号准确。 |
| 20 | `feedback.context` | plain | `Context` | `上下文` | 复用 011 | 通过 | 反馈上下文标签用于随后拼接的页面地址。 本轮确认仍供当前配置不会进入的预填分支。 |
| 21 | `feedback.issue_body` | plain | `Change the title above to describe your issue and add your feedback here, including code if necessary` | `请将上方标题改为对问题的简短描述，并在此添加你的反馈；如有必要请附上代码。` | 复用 011 | 通过 | 提示调整标题、添加反馈并在必要时附上代码，序列和条件保持。 本轮确认仍供当前配置不会进入的预填分支。 |
| 22 | `feedback.issue_title` | plain | `x/website/_content/tour: [REPLACE WITH SHORT DESCRIPTION]` | `x/website/_content/tour: [请替换为简短描述]` | 复用 011 | 通过 | GitHub issue 标题的仓库路径保持，方括号内为已本地化的填写提示。 本轮确认仍供当前配置不会进入的预填分支。 |
| 23 | `feedback.open` | plain | `Send feedback via GitHub Issues` | `通过 GitHub Issues 提交反馈` | 复用 011 | 通过 | 课页和目录的消费均进入项目通用 Issues 列表，目标说明相符。 |
| 24 | `footer.development_log` | plain | `Development log` | `开发记录` | 复用 011 | 通过 | 页脚指向开发记录，功能语义匹配。 |
| 25 | `footer.github` | plain | `GitHub` | `GitHub` | 复用 011 | 通过 | GitHub 品牌保留。 |
| 26 | `footer.home` | plain | `Home` | `首页` | 复用 011 | 通过 | 两个图片首页入口仍取 Home／首页，两个 href 均为 /。 |
| 27 | `footer.unofficial` | plain | `Yongye · Unofficial community multilingual translation project` | `永夜 · 非官方社区多语言翻译项目` | 复用 011 | 通过 | 保留永夜身份、社区、多语言和非官方属性。 |
| 28 | `header.about_project` | plain | `About this project` | `关于此项目` | 复用 011 | 通过 | 可见及辅助名称对应项目介绍入口意图。冻结 Tour 模板内 href 为 /。 |
| 29 | `image.equivalent_binary_trees` | plain | `Two binary trees with different shapes and the same in-order sequence: 1, 1, 2, 3, 5, 8, 13. The first has root 3, with children 1 and 8. Node 1 has children 1 and 2, and node 8 has children 5 and 13. The second has root 8, with children 3 and 13. Node 3 has children 1 and 5, and node 1 has children 1 and 2.` | `两棵二叉树的形状不同，但中序遍历序列相同：1、1、2、3、5、8、13。第一棵树的根节点为 3，子节点为 1 和 8。节点 1 的子节点为 1 和 2，节点 8 的子节点为 5 和 13。第二棵树的根节点为 8，子节点为 3 和 13。节点 3 的子节点为 1 和 5，节点 1 的子节点为 1 和 2。` | 复用 011 | 通过 | 实际模板只用于指定树图。所有节点、父子关系和遍历序列均与当前英文一致。 |
| 30 | `module.basics.description` | rich | `<p>The starting point, learn all the basics of the language.</p><p>Declaring variables, calling functions, and all the things you need to know before moving to the next lessons.</p>` | `<p>从这里开始，学习这门语言的基础知识。</p><p>声明变量、调用函数，以及进入下一课前需要了解的一切。</p>` | 复用 011 | 通过 | 两个 p 和模块顺序保持，涵盖变量、函数及后续课程的基础。 |
| 31 | `module.basics.title` | plain | `Basics` | `基础` | 复用 011 | 通过 | 模块名符合基础课程范围。 |
| 32 | `module.concurrency.description` | rich | `<p>Go provides concurrency features as part of the core language.</p><p>This module goes over goroutines and channels, and how they are used to implement different concurrency patterns.</p>` | `<p>Go 在语言层面提供了并发支持。</p><p>本模块介绍 goroutine 和通道，以及如何使用它们实现不同的并发模式。</p>` | 复用 011 | 通过 | 语言层面的并发、goroutine、通道和模式齐全。 |
| 33 | `module.concurrency.title` | plain | `Concurrency` | `并发` | 复用 011 | 通过 | 并发模块术语一致。 |
| 34 | `module.generics.description` | rich | `<p>Learn how to use type parameters in Go functions and structs.</p>` | `<p>学习如何在 Go 函数和结构体中使用类型参数。</p>` | 复用 011 | 通过 | 结构体、函数以及类型参数和泛型正文一致。 |
| 35 | `module.generics.title` | plain | `Generics` | `泛型` | 复用 011 | 通过 | 泛型模块用词准确。 |
| 36 | `module.methods.description` | rich | `<p>Learn how to define methods on types, how to declare interfaces, and how to put everything together.</p>` | `<p>学习如何为类型定义方法、如何声明接口，以及如何将它们组合起来。</p>` | 复用 011 | 通过 | 类型的方法、接口声明及组合关系保持。 |
| 37 | `module.methods.title` | plain | `Methods and interfaces` | `方法和接口` | 复用 011 | 通过 | 方法和接口与 Article 根标题一致。 |
| 38 | `module.using_tour.description` | rich | `<p>Welcome to a tour of the <a href="https://go.dev">Go programming language</a>. The tour covers the most important features of the language, mainly:</p>` | `<p>欢迎来到 <a href="https://go.dev">Go 编程语言</a>之旅。本教程主要介绍该语言最重要的特性：</p>` | 复用 011 | 通过 | 两个语义层次完整，源 Go 链接和富文本结构保持。 |
| 39 | `module.using_tour.title` | plain | `Using the tour` | `使用本教程` | 复用 011 | 通过 | 表达如何使用教程，区别于 Go 语言内容本身。 |
| 40 | `navigation.next_page` | plain | `Next page` | `下一页` | 复用 011 | 通过 | 正常后向翻页使用此名称。全课程末页后向进入课程目录，并使用 toc.title。 |
| 41 | `navigation.previous_page` | plain | `Previous page` | `上一页` | 复用 011 | 通过 | 正常前向翻页使用此名称。全课程首课前向进入课程目录，并使用 toc.title。 |
| 42 | `site.architecture_languages` | plain | `The server, templates, CSS, JavaScript, images, and fonts are shared where practical. Each language independently maintains course translations, UI text, terminology, and state. Simplified Chinese is the first delivered language, with room for more.` | `公共服务端、模板、CSS、JavaScript、图片和字体等尽量共享；各语言独立维护课程译文、UI 文案、术语与状态。简体中文是第一种交付语言，后续可扩展其他语言。` | 复用 011 | 通过 | 保留有条件地共享、逐语言维护和首个交付语言。 |
| 43 | `site.architecture_playground` | plain | `Go examples in the browser run through a controlled remote Playground proxy; production does not expose the local /socket code-execution endpoint.` | `浏览器中的 Go 示例通过受控的远程 Go 语言演练场代理运行；生产环境不直接开放本地 /socket 代码执行接口。` | 复用 011 | 通过 | 远程演练场代理与本地代码执行入口的角色明确。 |
| 44 | `site.architecture_title` | plain | `Traceable, controlled, and extensible architecture` | `可追踪、受控并可扩展的架构` | 复用 011 | 通过 | 三个架构特征均保留。 |
| 45 | `site.architecture_upstream` | plain | `The project continuously records the official upstream commit, preserving a traceable baseline for future source updates.` | `项目持续记录官方上游提交，为后续同步官方源码保留可追踪的基线。` | 复用 011 | 通过 | 表达持续记录上游提交及其为未来同步的基线用途。 |
| 46 | `site.browser_title` | plain | `Yongye · A Tour of Go Multilingual Translation Project` | `永夜 · Go 语言之旅多语言翻译项目` | 复用 011 | 通过 | 站点标题保留维护者名称和完整课程品牌。 |
| 47 | `site.community_version` | plain | `Community translation` | `社区翻译版本` | 复用 011 | 通过 | 社区版本与官方版本标签分工清楚。 |
| 48 | `site.continue_learning` | plain | `Continue learning at go.dev` | `继续在 go.dev 学习` | 复用 011 | 通过 | 保留 go.dev 目的地和继续学习动作。 |
| 49 | `site.continue_learning_description` | plain | `A Tour of Go is only the beginning. After completing it, visit go.dev for official documentation, tutorials, the standard library reference, the language specification, and more Go learning resources.` | `Go 语言之旅只是入门。完成本教程后，可以继续前往 go.dev 查阅 Go 官方文档、教程、标准库参考、语言规范和其他学习资源。` | 复用 011 | 通过 | 保留教程完成后的学习去向及四类具体资源。 |
| 50 | `site.continue_learning_title` | plain | `Continue learning Go` | `继续学习 Go` | 复用 011 | 通过 | 表达后续学习的区块目的。 |
| 51 | `site.course_pages` | plain | `Course pages` | `课程页面` | 复用 011 | 通过 | 页面数的标签与 metadata.Pages 一致。 |
| 52 | `site.current_language` | plain | `Current language` | `当前语言` | 复用 011 | 通过 | 语言选择器和状态区均可作当前语言标签。 |
| 53 | `site.current_projects` | plain | `Current translation project` | `当前翻译项目` | 复用 011 | 通过 | “当前翻译项目”符合英文单数及当前卡片内容。 |
| 54 | `site.development_environment` | plain | `Development environment` | `开发环境` | 复用 011 | 通过 | 与开发环境分支对应。 |
| 55 | `site.development_log` | plain | `Development log: A Tour of Go Multilingual Translation Project` | `开发记录：《Go 语言之旅多语言翻译项目》` | 复用 011 | 通过 | 引书号未改变开发记录标题及项目名。 |
| 56 | `site.enter_tour` | plain | `Enter the tour` | `进入教程` | 复用 011 | 通过 | 进入教程的动作与目的地一致。 |
| 57 | `site.environment` | plain | `Environment` | `环境` | 复用 011 | 通过 | 可与“开发环境”值组合。 |
| 58 | `site.how_it_works` | plain | `How the project works` | `项目如何工作` | 复用 011 | 通过 | 说明项目运行机制，词义成立。 |
| 59 | `site.how_it_works_intro` | plain | `Course localization is not sentence-by-sentence replacement. It is a workflow built around complete content units, traceable review states, and verifiable release artifacts.` | `课程本地化不是逐句文本替换，而是围绕完整内容单元、可追踪审核状态和可验证发布产物构建的工作流。` | 复用 011 | 通过 | 完整单元、审核状态及验证发布产物的对比关系保持。 |
| 60 | `site.intro` | plain | `A community-maintained translation project for official Go learning content. Simplified Chinese is the first available language, and the structure can grow to support more languages and Go content.` | `这是一个由社区维护的 Go 官方学习内容翻译项目。当前首先提供简体中文，后续可自然扩展至其他语言和其他 Go 内容。` | 复用 011 | 通过 | 社区维护、Go 官方学习内容和简中先行的范围保持。 |
| 61 | `site.issue_feedback` | plain | `GitHub Issues` | `GitHub Issues 问题反馈` | 复用 011 | 通过 | 平台名与反馈用途清楚。 与当前通用反馈入口的目的地一致。 |
| 62 | `site.language_versions` | plain | `Language versions` | `语言版本` | 复用 011 | 通过 | 语言列表和选择器同用该标签。 |
| 63 | `site.latest_release` | plain | `Latest release` | `最近发布` | 复用 011 | 通过 | 发布日期状态对应最近一版的发布信息。 |
| 64 | `site.no_affiliation` | plain | `This project is not affiliated with, authorized by, or endorsed by the Go project.` | `本项目与 Go 项目不存在隶属关系，未经 Go 项目授权，也未获得 Go 项目的认可或背书。` | 复用 011 | 通过 | 保留三类关系限制，和“社区翻译版本”不冲突。 |
| 65 | `site.official_upstream` | plain | `Official upstream` | `官方上游` | 复用 011 | 通过 | 源仓库确为官方上游。 |
| 66 | `site.official_version` | plain | `Official A Tour of Go` | `官方 Go 语言之旅` | 复用 011 | 通过 | 官方课程名称采用统一术语。 |
| 67 | `site.open_official_tour` | plain | `Open the official tour` | `打开官方教程` | 复用 011 | 通过 | 打开官方教程表达动作和对象。 |
| 68 | `site.operations_note` | plain | `This site may display advertising to help cover infrastructure costs such as servers, bandwidth, and CDN services, as well as the ongoing cost of maintaining the project. The source code remains public, and self-hosted deployments do not enable this site's advertising configuration by default.` | `本站可能展示广告，以帮助分担服务器、带宽、CDN 等基础设施费用和项目持续维护成本。项目源码保持公开，自行部署时默认不启用本站广告配置。` | 复用 011 | 通过 | 保留可能投放、用于分担费用以及自部署默认设置。 |
| 69 | `site.project_links` | plain | `Project links` | `项目链接` | 复用 011 | 通过 | 区块所列仓库、问题、开发记录和上游链接一致。 |
| 70 | `site.project_status` | plain | `Project status` | `项目状态` | 复用 011 | 通过 | 用于显示语言、页数、环境或时间等状态。 |
| 71 | `site.source_code` | plain | `GitHub source code` | `GitHub 项目源码` | 复用 011 | 通过 | GitHub 和项目源代码身份均保留。 |
| 72 | `site.start_learning` | plain | `Start learning` | `开始学习` | 复用 011 | 通过 | 进入学习流程的主要按钮。 |
| 73 | `site.title` | plain | `A Tour of Go Multilingual Translation Project` | `Go 语言之旅多语言翻译项目` | 复用 011 | 通过 | 全称符合 Go 语言之旅的正式名称。 |
| 74 | `site.tour_description` | plain | `An interactive introduction to the Go programming language.` | `面向 Go 编程语言的交互式入门课程。` | 复用 011 | 通过 | 保留 Go 入门与交互性。 |
| 75 | `site.translation_validation` | plain | `Translation and validation` | `翻译与校验` | 复用 011 | 通过 | 翻译和校验区块涵盖两个动作。 |
| 76 | `site.translation_validation_intro` | plain | `The project keeps the learning experience close to the official source while checking every release before publication.` | `项目尽量保持与官方源码一致的学习体验，并在每次发布前完成校验。` | 复用 011 | 通过 | 保留贴近上游及每次发布前校验。 |
| 77 | `site.unofficial` | plain | `Maintained by Yongye · Unofficial community multilingual translation project` | `永夜维护 · 非官方社区多语言翻译项目` | 复用 011 | 通过 | 保留维护者归属和非官方社区属性。 |
| 78 | `site.upstream_baseline` | plain | `Official source baseline` | `官方源码基线` | 复用 011 | 通过 | 指向冻结上游源码基线。 |
| 79 | `site.upstream_commit_time` | plain | `Upstream commit time` | `上游提交时间` | 复用 011 | 通过 | 区分上游提交时间与本站发布时间。 |
| 80 | `site.validation_examples` | plain | `Go examples with translatable natural-language comments also enter the unified validation workflow; all other examples continue to use the official source directly.` | `包含可翻译自然语言注释的 Go 示例也进入统一校验流程；其余示例继续直接使用官方源码。` | 复用 011 | 通过 | 保留 eligible 注释示例与其余官方原码的区分。 |
| 81 | `site.validation_page_unit` | plain | `Translations use complete course pages as their unit.` | `以完整课程页面作为翻译单位。` | 复用 011 | 通过 | 对象为完整课程页面这一翻译单位。 |
| 82 | `site.validation_present` | plain | `Each release is parsed with present.` | `每次发布都会经过 present 解析。` | 复用 011 | 通过 | present 是具体解析器名，按技术名保留。 |
| 83 | `site.validation_render` | plain | `Rendered pages are checked before release.` | `发布前会检查渲染后的页面。` | 复用 011 | 通过 | 说的是发布前验收已渲染页面。 |
| 84 | `site.validation_structure` | plain | `The page structure is compared with the official source.` | `页面结构会与官方源码进行比较。` | 复用 011 | 通过 | 表达校对页面结构及官方源的参照关系。 |
| 85 | `site.workflow_process` | plain | `Each unit moves through translation, automatic validation, Translation Quality Review, promotion, ready, projection, and publish; generated translations are never published directly.` | `每个翻译单元依次经过翻译、自动校验和翻译质量审核，随后将通过审核的候选译文提升为正式译文，单元进入 ready（就绪）状态，再构建本地化投影并发布。生成的译文绝不会直接发布。` | 复用 011 | 通过 | 顺序涵盖翻译、自动校验、质量审核、把通过审核的候选提升为正式译文、进入 ready、构建投影并发布。 |
| 86 | `site.workflow_publish` | plain | `Publishing builds a complete localized projection from canonical ready candidates, requires every workflow TranslationUnit to be ready, then creates the production binary, release.json, and SHA256SUMS and verifies the complete bundle.` | `发布时，要求工作流中的所有 TranslationUnit（翻译单元）均处于 ready（就绪）状态，并使用这些正式候选译文构建完整的本地化投影。随后生成用于生产环境的二进制文件、release.json 和 SHA256SUMS，并验证整个发布包的完整性。` | 复用 011 | 通过 | 全部单元 ready 为发布条件，随后构建正式投影、生成生产产物并验证整包。 |
| 87 | `site.workflow_review` | plain | `Automatic checks protect structure, parse present content, compare it with the official source, validate rendering and pages, and check Example Go content. An independent translation quality review is still required before promotion.` | `自动校验保护内容结构，使用 present 解析内容并与官方源码比较，验证渲染结果和页面，以及检查 Example（示例）中的 Go 内容。候选译文仍须经过独立的翻译质量审核，才可提升为正式译文。` | 复用 011 | 通过 | 准确描述自动校验内容与提升前必须执行的独立质量审核，保留技术名称。 |
| 88 | `site.workflow_title` | plain | `From TranslationUnit to production` | `从 TranslationUnit 到正式发布` | 复用 011 | 通过 | TranslationUnit 是正式内容单元类型，可以保留。 |
| 89 | `site.workflow_units` | plain | `TranslationUnit represents both complete Pages and eligible Examples: a Page is a complete present.Section, while an Example is a complete .go file containing translatable natural-language comments.` | `TranslationUnit 统一表示完整的 Page 和符合条件的 Example：Page 是完整的 present.Section，Example 是包含可翻译自然语言注释的完整 .go 文件。` | 复用 011 | 通过 | Page、Example、TranslationUnit、present.Section 与 .go 都是受保护的具体身份。 |
| 90 | `support.address` | plain | `Address` | `地址` | 复用 011 | 通过 | 对应收款地址字段。 |
| 91 | `support.advertising_title` | plain | `Advertising notice` | `广告说明` | 复用 011 | 通过 | 广告提示区标题。 |
| 92 | `support.asset` | plain | `Asset` | `资产` | 复用 011 | 通过 | 资产类别标签和网络字段分开。 |
| 93 | `support.copied` | plain | `Copied` | `已复制` | 复用 011 | 通过 | 复制成功后的提示，不会在失败分支显示。 |
| 94 | `support.copy_address` | plain | `Copy address` | `复制地址` | 复用 011 | 通过 | 复制的对象为地址，辅助名称正确。 |
| 95 | `support.copy_reference` | plain | `Copy reference` | `复制支持备注` | 复用 011 | 通过 | 辅助名称与支持备注字段对应。 |
| 96 | `support.copy_uid` | plain | `Copy UID` | `复制 UID` | 复用 011 | 通过 | UID 为被复制的账户标识。 |
| 97 | `support.intro` | plain | `You can also voluntarily support the continued maintenance of this language version. Your support helps this version continue to be maintained and developed.` | `您也可以自愿支持简体中文版本的持续维护。您的支持将帮助这一语言版本持续维护和发展。` | 复用 011 | 通过 | 自愿支持语义保持，当前语言限定为简体中文。 |
| 98 | `support.minimum_deposit` | plain | `Receiving-side minimum` | `收款侧最低金额` | 复用 011 | 通过 | 收款端最低金额的方向正确。 |
| 99 | `support.network` | plain | `Network` | `网络` | 复用 011 | 通过 | 技术网络标签，保留网络值本身。 |
| 100 | `support.platform_help` | plain | `Same-platform users can use an internal UID transfer. Check the platform for details.` | `同平台用户可使用 UID 站内转账，具体以平台显示为准。` | 复用 011 | 通过 | 保留同平台前提与实际平台为准。 |
| 101 | `support.platform_title` | plain | `Platform internal transfer (optional)` | `平台内转账（可选）` | 复用 011 | 通过 | 站内与可选属性均保持。 |
| 102 | `support.reference_help` | plain | `If your payment service supports a note or reference, you can use this value.` | `如果付款服务支持备注或付款参考信息，可以使用此值。` | 复用 011 | 通过 | 说明需要付款服务支持备注或参考字段。 |
| 103 | `support.reference_label` | plain | `Support reference` | `支持备注` | 复用 011 | 通过 | 辅助用途为支持备注，用词和复制按钮一致。 |
| 104 | `support.section_title` | plain | `Support & operating costs` | `支持与运营成本` | 复用 011 | 通过 | 支持和运营成本并列。 |
| 105 | `support.translation_title` | plain | `Support this language version` | `支持简体中文版本` | 复用 011 | 通过 | 限定是当前简体中文版本。 |
| 106 | `support.uid` | plain | `UID` | `UID` | 复用 011 | 通过 | 技术名 UID 保留。 |
| 107 | `support.usdc_network_only` | plain | `Send USDC only through the Base network.` | `仅通过 Base 网络发送 USDC。` | 复用 011 | 通过 | 保留资产与唯一网络的约束。 |
| 108 | `support.usdt_network_only` | plain | `Send USDT only through the Tron (TRC20) network.` | `仅通过 Tron (TRC20) 网络发送 USDT。` | 复用 011 | 通过 | 保留资产与唯一网络的约束。 |
| 109 | `support.wrong_network_warning` | plain | `Using the wrong asset or network may result in loss of funds.` | `使用错误的资产或网络可能导致资金损失。` | 复用 011 | 通过 | 准确保留用错资产或网络的资金损失风险。 |
| 110 | `theme.dark` | plain | `Dark theme` | `深色主题` | 复用 011 | 通过 | 对应深色状态图标。 |
| 111 | `theme.light` | plain | `Light theme` | `浅色主题` | 复用 011 | 通过 | 对应浅色状态图标。 |
| 112 | `theme.system` | plain | `System theme` | `跟随系统` | 复用 011 | 通过 | 表达采用系统的主题偏好。 |
| 113 | `theme.toggle` | plain | `Toggle theme` | `切换主题` | 复用 011 | 通过 | 主题按钮是切换动作。 |
| 114 | `toc.title` | plain | `Table of Contents` | `目录` | 复用 011 | 通过 | 沿用 Table of Contents／目录。两处边界都用它说明实际的课程目录目的地。 |
| 115 | `tour.list_description` | plain | `Browse the modules and lessons in A Tour of Go, an interactive introduction to the Go programming language.` | `浏览 Go 语言之旅的模块和课程：一门面向 Go 编程语言的交互式入门课程。` | 复用 011 | 通过 | 目录描述与教程、模块及课程范围一致。 |
| 116 | `tour.list_heading` | plain | `Welcome to a tour of Go` | `欢迎来到 Go 语言之旅` | 复用 011 | 通过 | 品牌、欢迎语与目录表意正确。 |
| 117 | `tour.list_title` | plain | `Course directory — A Tour of Go` | `课程目录 — Go 语言之旅` | 复用 011 | 通过 | 目录页 title 的栏目和站点身份正确。 |
| 118 | `tour.title` | plain | `A Tour of Go` | `Go 语言之旅` | 复用 011 | 通过 | Go 语言之旅符合 glossary 强制用词。 |

## Article metadata · 7 项

每项英中标题和副标题身份相同，目录继续消费同一记录。

| # | Article | English 标题及副标题 | zh-CN 标题及副标题 | 判断 | 逐项依据 |
| --- | --- | --- | --- | --- | --- |
| 1 | `basics.article` | `Packages, variables, and functions.` <br> `Learn the basic components of any Go program.` | `包、变量和函数` <br> `学习任意 Go 程序的基本组成部分。` | 通过 · 复用 011 | 包、变量、函数的根标题和“基本组成部分”说明匹配实际章节。 |
| 2 | `concurrency.article` | `Concurrency` <br> `Go provides concurrency constructions as part of the core language. This lesson presents them and gives some examples on how they can be used.` | `并发` <br> `Go 在语言层面提供并发构造。本课介绍这些构造及其使用方式。` | 通过 · 复用 011 | 并发能力在 Go 语言层面提供，介绍其使用方式的副标题与 goroutine、通道和互斥示例一致。 |
| 3 | `flowcontrol.article` | `Flow control statements: for, if, else, switch and defer` <br> `Learn how to control the flow of your code with conditionals, loops, switches and defers.` | `流程控制语句：for、if、else、switch 和 defer` <br> `学习如何通过条件语句、循环、switch 和 defer 控制代码流程。` | 通过 · 复用 011 | for、if、else、switch、defer 标识与子主题一致，条件、循环及流程顺序准确。 |
| 4 | `generics.article` | `Generics` <br> `Go supports generic programming using type parameters. This lesson shows some examples for employing generics in your code.` | `泛型` <br> `Go 通过类型参数支持泛型编程。本课展示如何在代码中使用泛型。` | 通过 · 复用 011 | 类型参数支持泛型编程，例子包括泛型函数及泛型类型，与说明一致。 |
| 5 | `methods.article` | `Methods and interfaces` <br> `This lesson covers methods and interfaces, the constructs that define objects and their behavior.` | `方法和接口` <br> `本课介绍方法和接口，即用于定义对象及其行为的构造。` | 通过 · 复用 011 | 方法和接口连贯，副标题的对象与行为语义和正文一致。 |
| 6 | `moretypes.article` | `More types: structs, slices, and maps.` <br> `Learn how to define types based on existing ones: this lesson covers structs, arrays, slices, and maps.` | `更多类型：结构体、切片和映射` <br> `学习如何基于现有类型定义新类型：本课涵盖结构体、数组、切片和映射。` | 通过 · 复用 011 | 标题列结构体、切片、映射，副标题正确计入数组，与正文各章对应。 |
| 7 | `welcome.article` | `Welcome!` <br> `Learn how to use this tour: including how to navigate the different lessons and how to run code.` | `欢迎！` <br> `了解如何使用本教程：如何在不同课程之间导航，以及如何运行代码。` | 通过 · 复用 011 | 欢迎标题及导航和运行示例的说明与 welcome 首课实际功能配合。 |

## Course SEO · 103 项

完整 schema v1 记录逐项相同，保持原英语 source、accepted 中文正文和术语身份。公开 route 在 Catalog route 前加 /tour。

| # | Page ID | Catalog route | 当前 description | 判断 | 正文依据 |
| --- | --- | --- | --- | --- | --- |
| 1 | `welcome/1` | `/welcome/1` | 介绍 Go 语言之旅的模块与目录导航，以及运行、编辑和格式化示例程序、切换语法高亮等交互式学习操作。 | 通过 · 复用 011 | 原文明确列出目录、运行、编辑、格式化和语法高亮，描述与实际控件和快捷操作对应。 |
| 2 | `welcome/2` | `/welcome/2` | 列出本教程提供的巴西葡萄牙语、日语、西班牙语等其他语言版本，并说明如何继续前往下一页。 | 通过 · 复用 011 | 原文列明多语入口及下一页操作，举出的三种语言都在正式清单中。 |
| 3 | `welcome/4` | `/welcome/3` | 说明如何安装 Go 并在自己的计算机上运行独立版教程，从而离线构建和执行代码示例，同时也可继续使用网站版本。 | 通过 · 复用 011 | 安装 Go 后运行独立版、在本机执行示例及继续使用网站，三者关系准确。 |
| 4 | `welcome/5` | `/welcome/4` | 介绍 Go 语言演练场在沙箱中编译、链接并运行程序的方式，以及时间、执行时长、CPU、内存和外部网络等限制。 | 通过 · 复用 011 | 沙箱编译、链接、执行和时间、CPU、内存、外网约束均有原文依据。 |
| 5 | `welcome/3` | `/welcome/5` | 确认本教程的第一个模块已经完成，并引导学习者查看其他 Go 学习内容或直接进入下一课。 | 通过 · 复用 011 | 首个模块完成，正文提供课程链接及下一课两个方向。 |
| 6 | `basics/1` | `/basics/1` | 讲解 Go 程序由包组成、程序从 main 包开始运行，以及导入路径最后一项通常与包名相同的惯例。 | 通过 · 复用 011 | main 是运行起点，导入路径末段与包名相同是惯例。 |
| 7 | `basics/2` | `/basics/2` | 比较分别编写多个导入语句与使用括号分组的写法，并说明分组导入语句是更好的 Go 代码风格。 | 通过 · 复用 011 | 多条 import 与括号内分组形式都在本页，分组属风格建议。 |
| 8 | `basics/3` | `/basics/3` | 说明大写字母开头的导出名如何决定包外访问权限，并通过将未导出的 pi 改为导出的 Pi 来理解包外访问限制。 | 通过 · 复用 011 | 大写导出名、包外访问和 pi/Pi 的示例修改保持。 |
| 9 | `basics/4` | `/basics/4` | 介绍 Go 函数可以接收任意数量的参数，并以 add 函数为例说明参数类型写在变量名之后的声明语法。 | 通过 · 复用 011 | 参数数目开放，add 示范参数名后写类型。 |
| 10 | `basics/5` | `/basics/5` | 讲解多个连续的具名函数参数具有相同类型时，如何仅在最后一个参数后保留类型，使声明更简洁。 | 通过 · 复用 011 | 连续同类型具名参数的条件与省略位置准确。 |
| 11 | `basics/6` | `/basics/6` | 通过返回两个字符串的 swap 函数，说明 Go 函数可以一次返回任意数量的返回值。 | 通过 · 复用 011 | swap 返回两个字符串，展示多返回值。 |
| 12 | `basics/7` | `/basics/7` | 介绍命名返回值及其说明作用、不带参数的裸返回，并解释为何裸返回只适合较短的函数以免影响可读性。 | 通过 · 复用 011 | 命名返回值解释语义，裸返回与短函数可读性条件均保留。 |
| 13 | `basics/8` | `/basics/8` | 讲解 var 语句如何声明一组变量、类型在列表中的位置，以及变量声明可以位于包级别或函数级别。 | 通过 · 复用 011 | var 声明列表、类型位置和两个声明级别保持。 |
| 14 | `basics/9` | `/basics/9` | 说明 var 声明可为每个变量提供初始值，并在有初始值时省略显式类型，让变量采用初始值的类型。 | 通过 · 复用 011 | 逐变量初始值以及可省略显式类型时的推断关系保持。 |
| 15 | `basics/10` | `/basics/10` | 介绍函数内部使用短变量声明替代隐式类型 var 声明的方式，并说明这种写法为何不能用于函数外部。 | 通过 · 复用 011 | 函数内短变量声明与函数外限制准确。 |
| 16 | `basics/11` | `/basics/11` | 概览 Go 的布尔、字符串、整数、浮点数和复数等基本类型，说明变量声明分组方式及整数类型的选择建议。 | 通过 · 复用 011 | 类型类别、像 import 那样分组声明和整数选择建议保持。 |
| 17 | `basics/12` | `/basics/12` | 讲解未显式指定初始值的变量会获得零值，并分别说明数值、布尔类型和字符串对应的零值。 | 通过 · 复用 011 | 数值、布尔值、字符串三个零值类别与正文一致。 |
| 18 | `basics/13` | `/basics/13` | 介绍将值转换为指定类型的表达式，并说明 Go 在不同类型的值之间赋值时需要进行显式转换。 | 通过 · 复用 011 | T(v) 的转换语义及显式转换的教学对比保持。 |
| 19 | `basics/14` | `/basics/14` | 讲解省略显式类型时的类型推断，比较右侧为有类型值与无类型数值常量时，新变量类型的确定方式。 | 通过 · 复用 011 | 有类型值与无类型数值常量的两条推断路径准确。 |
| 20 | `basics/15` | `/basics/15` | 说明使用 const 关键字声明字符、字符串、布尔值或数值常量，并指出短变量声明语法不能用于常量。 | 通过 · 复用 011 | const 的值分类和不可用 := 均覆盖。 |
| 21 | `basics/16` | `/basics/16` | 介绍数值常量是高精度值、无类型常量会根据上下文取得所需类型，并说明 int 可存储整数的范围限制。 | 通过 · 复用 011 | 高精度常量、上下文类型及 int 位宽限制均有原文依据。 |
| 22 | `basics/17` | `/basics/17` | 提示这一课已经完成，并说明可以返回模块列表选择后续学习内容，也可以直接继续下一课。 | 通过 · 复用 011 | 课程完成后返回模块或进入下一课，未增加教学内容。 |
| 23 | `flowcontrol/1` | `/flowcontrol/1` | 介绍 Go 唯一的循环结构 for，说明初始化语句、条件表达式和后置语句的执行时机、变量作用域、终止条件以及括号与花括号规则。 | 通过 · 复用 011 | 三个分号分隔的组成项、作用域及小括号和花括号规则准确。 |
| 24 | `flowcontrol/2` | `/flowcontrol/2` | 在基本 for 循环的基础上，说明初始化语句和后置语句都属于可选部分，可以根据需要省略。 | 通过 · 复用 011 | 初始化和后置语句均可省略。 |
| 25 | `flowcontrol/3` | `/flowcontrol/3` | 说明省去初始化语句和后置语句后还可以省略分号，此时 Go 的 for 就相当于 C 语言中的 while。 | 通过 · 复用 011 | 可省略分号的上下文与 C while 对照保持。 |
| 26 | `flowcontrol/4` | `/flowcontrol/4` | 讲解省略 for 的循环条件会让循环持续运行，从而用非常简洁的形式表达无限循环。 | 通过 · 复用 011 | 缺少循环条件时无限循环的教学含义准确。 |
| 27 | `flowcontrol/5` | `/flowcontrol/5` | 介绍 Go 的 if 语句与 for 循环相似的语法规则：条件表达式不需要括号，但大括号始终必需。 | 通过 · 复用 011 | 条件括号可省，大括号必需。 |
| 28 | `flowcontrol/6` | `/flowcontrol/6` | 讲解 if 可在判断条件前先执行一条简短语句，并说明其中声明的变量只在整个 if 语句内有效。 | 通过 · 复用 011 | 短语句执行时机、变量作用域都对应原文示例。 |
| 29 | `flowcontrol/7` | `/flowcontrol/7` | 说明 if 简短语句中声明的变量也可用于各个 else 代码块，并结合函数调用解释示例中的求值顺序。 | 通过 · 复用 011 | else 可见性和 pow 在 fmt.Println 前求值准确。 |
| 30 | `flowcontrol/8` | `/flowcontrol/8` | 练习使用循环和函数，以牛顿法反复改进猜测值来实现平方根计算，并比较停止条件、初始值与标准库结果。 | 通过 · 复用 011 | 牛顿迭代、初始猜测、停止条件、标准库比较均有正文依据。 |
| 31 | `flowcontrol/9` | `/flowcontrol/9` | 介绍 Go 的 switch 如何执行首个匹配分支并自动结束该分支，以及 case 值不必是常量、相关值也不必是整数。 | 通过 · 复用 011 | 首个匹配执行、默认不贯穿及 case 值限制准确。 |
| 32 | `flowcontrol/10` | `/flowcontrol/10` | 说明 switch 分支会从上到下依次求值，并在第一个匹配成功的分支处停止，不再计算后续条件。 | 通过 · 复用 011 | 按源代码顺序求值且匹配即停，和 f 调用示例对应。 |
| 33 | `flowcontrol/11` | `/flowcontrol/11` | 讲解不带条件的 switch 与以 true 为条件的写法等价，可用于简洁表达较长的 if-then-else 链。 | 通过 · 复用 011 | 无条件 switch 与 switch true 和长 if-then-else 的等价用途明确。 |
| 34 | `flowcontrol/12` | `/flowcontrol/12` | 介绍 defer 将函数调用推迟到外围函数返回时执行，但被延迟调用所使用的参数会立即求值。 | 通过 · 复用 011 | 函数调用延迟与参数立即求值区分正确。 |
| 35 | `flowcontrol/13` | `/flowcontrol/13` | 讲解多个 defer 调用会被压入栈中，并在外围函数返回时按照后进先出的顺序依次执行。 | 通过 · 复用 011 | 延迟调用按栈的后进先出次序执行。 |
| 36 | `flowcontrol/14` | `/flowcontrol/14` | 在课程结束后提供两种继续方式：回到模块列表寻找新的学习主题，或者紧接着进入下一课。 | 通过 · 复用 011 | 课程完成说明与两条继续路径完整。 |
| 37 | `moretypes/1` | `/moretypes/1` | 介绍保存内存地址的指针、指针类型及其零值，以及取地址和解引用运算，并说明 Go 不支持指针算术运算。 | 通过 · 复用 011 | 地址、零值、取地址、解引用和无指针算术齐全。 |
| 38 | `moretypes/2` | `/moretypes/2` | 通过简短示例介绍 Go 的 struct，说明结构体是一组相关字段组成的集合。 | 通过 · 复用 011 | 结构体介绍和字段集合的定义相符。 |
| 39 | `moretypes/3` | `/moretypes/3` | 说明如何使用点号选择并访问结构体中的字段，掌握结构体字段访问的基本方式。 | 通过 · 复用 011 | 点号字段访问与代码示例一致。 |
| 40 | `moretypes/4` | `/moretypes/4` | 讲解通过结构体指针访问字段时，可以使用与结构体值相同的点号写法，而不必显式进行解引用。 | 通过 · 复用 011 | 指针的点号简写不需显式解引用。 |
| 41 | `moretypes/5` | `/moretypes/5` | 介绍结构体字面量如何列出字段值、按名称选择部分字段且不受顺序限制，以及如何获得结构体值的指针。 | 通过 · 复用 011 | 部分命名字段初始化、顺序和 & 指针对应当前正文。 |
| 42 | `moretypes/6` | `/moretypes/6` | 讲解由元素数量和元素类型表示的 Go 数组，并说明数组长度属于类型的一部分，因此数组不能调整大小。 | 通过 · 复用 011 | 固定长度是数组类型的一部分，不可调整。 |
| 43 | `moretypes/7` | `/moretypes/7` | 介绍切片是数组元素的动态灵活视图，说明切片类型，以及下界包含、上界不包含的半开区间取值规则。 | 通过 · 复用 011 | 数组视图及下界包含、上界排除的范围准确。 |
| 44 | `moretypes/8` | `/moretypes/8` | 说明切片本身不存储数据，而是描述底层数组的一段；修改元素会影响底层数组及共享它的其他切片。 | 通过 · 复用 011 | 共享底层数组带来的修改可见性与正文一致。 |
| 45 | `moretypes/9` | `/moretypes/9` | 比较数组字面量与不指定长度的切片字面量，说明后者会创建数组并构建一个引用该数组的切片。 | 通过 · 复用 011 | 切片字面量省略长度并引用所建数组。 |
| 46 | `moretypes/10` | `/moretypes/10` | 讲解切片表达式省略下界或上界时采用的默认值，并比较多种表示同一完整范围的等价写法。 | 通过 · 复用 011 | 两个默认边界及同一数组区间的示例准确。 |
| 47 | `moretypes/11` | `/moretypes/11` | 说明切片长度与容量的含义和获取方式，以及在容量足够时通过重新切片扩展长度，并观察超出容量时的结果。 | 通过 · 复用 011 | 容量、长度、len/cap 与重切片边界均由正文支持。 |
| 48 | `moretypes/12` | `/moretypes/12` | 介绍切片的零值 nil，说明 nil 切片的长度和容量均为零，而且不存在底层数组。 | 通过 · 复用 011 | nil 切片、零长度零容量和无底层数组保持。 |
| 49 | `moretypes/13` | `/moretypes/13` | 讲解内置 make 函数如何分配零值数组并返回引用它的切片，以及如何分别指定切片的长度和容量。 | 通过 · 复用 011 | make 先分配零值数组，可分别指定长度及容量。 |
| 50 | `moretypes/14` | `/moretypes/14` | 说明切片可以容纳任意类型的元素，包括把其他切片作为元素来组织嵌套数据。 | 通过 · 复用 011 | 切片元素可为切片，允许组合出嵌套数据。 |
| 51 | `moretypes/15` | `/moretypes/15` | 介绍内置 append 函数如何向切片添加值，并说明底层数组容量不足时会分配更大的数组并返回新切片。 | 通过 · 复用 011 | append 的追加、容量不够时新数组及返回值准确。 |
| 52 | `moretypes/16` | `/moretypes/16` | 讲解使用 for 的 range 形式遍历切片或映射，以及遍历切片时每次迭代得到索引和元素副本的规则。 | 通过 · 复用 011 | range 可用于切片和映射，后半句的两项规则明确限于切片。 |
| 53 | `moretypes/17` | `/moretypes/17` | 说明 range 遍历时如何忽略不需要的索引或值，以及只需要索引时省略第二个变量的简化写法。 | 通过 · 复用 011 | 空白标识符和省略第二个循环变量的区别保持。 |
| 54 | `moretypes/18` | `/moretypes/18` | 练习实现 Pic 函数，创建由 8 位无符号整数切片组成的二维切片，并把计算出的数值解释为颜色来显示图片。 | 通过 · 复用 011 | Pic 返回嵌套的 8 位无符号整数切片，生成图像的语义完整。 |
| 55 | `moretypes/19` | `/moretypes/19` | 介绍将键关联到值的映射，说明 nil 映射不能添加键，以及如何使用 make 得到已初始化且可用的映射。 | 通过 · 复用 011 | nil 映射不可加键，make 返回可用映射。 |
| 56 | `moretypes/20` | `/moretypes/20` | 说明映射字面量的写法与结构体字面量相似，但映射中的每个元素都必须明确指定键。 | 通过 · 复用 011 | 映射字面量必须给出键，与结构体写法比较准确。 |
| 57 | `moretypes/21` | `/moretypes/21` | 讲解映射字面量的顶层类型只是类型名时，可以在各个元素中省略重复的类型名称。 | 通过 · 复用 011 | 顶层类型为类型名是省略元素重复类型的条件。 |
| 58 | `moretypes/22` | `/moretypes/22` | 介绍映射元素的插入、更新、获取和删除，并说明如何通过一次赋值同时获取元素值和存在性标志，以及键不存在时得到的零值。 | 通过 · 复用 011 | 四种映射操作、同一次赋值取两结果及缺键零值均准确。 |
| 59 | `moretypes/23` | `/moretypes/23` | 练习实现 WordCount，返回记录字符串中每个单词出现次数的映射，并使用提供的测试检查成功或失败。 | 通过 · 复用 011 | WordCount 返回单词计数映射，wc.Test 检查成败，摘要保留练习和验证两个动作。 |
| 60 | `moretypes/24` | `/moretypes/24` | 说明函数在 Go 中也是值，可以像其他值一样传递，并可作为另一个函数的参数或返回值。 | 通过 · 复用 011 | 函数可作值传递、作参数和返回值。 |
| 61 | `moretypes/25` | `/moretypes/25` | 介绍闭包如何引用、访问和修改函数体外的变量，并说明 adder 函数返回的各个闭包都绑定到各自的 sum 变量。 | 通过 · 复用 011 | 完整英中正文先解释一般闭包引用语义，再以 adder 返回值和各自的 sum 为示例。新描述将变量绑定准确限定于本例。 |
| 62 | `moretypes/26` | `/moretypes/26` | 练习实现 fibonacci 函数，让它返回一个闭包，并在后续调用中依次生成斐波那契数。 | 通过 · 复用 011 | 练习规定返回闭包并在后续调用依序产生斐波那契数。 |
| 63 | `moretypes/27` | `/moretypes/27` | 告知学习者本课已经结束，并引导其从模块列表寻找接下来的内容，或继续进入后续课程。 | 通过 · 复用 011 | 恭喜页提供回模块列表或继续下一课。 |
| 64 | `methods/1` | `/methods/1` | 说明没有类的 Go 如何为类型定义方法，并介绍位于 func 关键字和方法名之间的特殊接收者参数。 | 通过 · 复用 011 | Go 无类背景、类型上的方法及接收者位置准确。 |
| 65 | `methods/2` | `/methods/2` | 通过把 Vertex 的 Abs 方法改写为功能相同的普通函数，说明方法本质上是带接收者参数的函数。 | 通过 · 复用 011 | Abs 改写普通函数且功能不变，突出接收者。 |
| 66 | `methods/3` | `/methods/3` | 说明非结构体类型也可以声明方法，但接收者类型必须与方法定义在同一个包中，不能来自其他包或内置类型。 | 通过 · 复用 011 | 非结构体可声明方法与接收者本包限制准确。 |
| 67 | `methods/4` | `/methods/4` | 讲解指针接收者方法可以修改所指向的值，并通过 Scale 对比值接收者只操作原始 Vertex 副本的行为。 | 通过 · 复用 011 | Scale 的指针修改和对值副本的影响区分正确。 |
| 68 | `methods/5` | `/methods/5` | 将 Abs 和 Scale 方法改写成普通函数，通过移除指针标记来观察行为变化，并思考编译所需的其他调整。 | 通过 · 复用 011 | 移除指针记号、行为变化及编译思考是原练习步骤。 |
| 69 | `methods/6` | `/methods/6` | 比较函数与方法的指针间接引用：指针参数必须传入指针，而指针接收者方法可由值自动取地址后调用。 | 通过 · 复用 011 | 函数指针参数与方法调用自动取地址的对比准确。 |
| 70 | `methods/7` | `/methods/7` | 从相反方向说明值参数函数必须接收值，而值接收者方法也能通过指针调用，此时 Go 会自动进行解引用。 | 通过 · 复用 011 | 指针调用值接收者方法的自动解引用与例子一致。 |
| 71 | `methods/8` | `/methods/8` | 说明选择指针接收者的两个原因：修改所指向的值和避免每次调用复制数据，并给出同一类型统一接收者形式的建议。 | 通过 · 复用 011 | 修改所指向值、避免复制和统一接收者方式三点均保留。 |
| 72 | `methods/9` | `/methods/9` | 介绍由一组方法签名定义的接口类型，以及接口类型的值如何保存实现这些方法的值，并分析 Vertex 示例中的错误。 | 通过 · 复用 011 | 接口类型、方法签名及 Vertex 示例的错误都与当前页对应。 |
| 73 | `methods/10` | `/methods/10` | 讲解类型只需实现所需方法便会隐式实现接口，无需 implements 声明，从而让接口定义与具体实现彼此解耦。 | 通过 · 复用 011 | 隐式实现没有 implements，定义与实现解耦。 |
| 74 | `methods/11` | `/methods/11` | 将接口值理解为值与具体类型组成的元组，并说明在接口值上调用方法时会执行其所持有的具体类型上的同名方法。 | 通过 · 复用 011 | 元组及同名方法派发均指具体类型，未混同底层类型。 |
| 75 | `methods/12` | `/methods/12` | 说明接口内部的具体值为 nil 时仍会以 nil 接收者调用方法，同时该接口值本身并不等于 nil。 | 通过 · 复用 011 | 含 nil 具体值的接口本身非 nil，仍进行方法调用。 |
| 76 | `methods/13` | `/methods/13` | 讲解 nil 接口值既不保存值也不保存具体类型，因此无法确定要调用的方法，并会在方法调用时产生运行时错误。 | 通过 · 复用 011 | nil 接口没有值与具体类型，调用方法产生运行时错误。 |
| 77 | `methods/14` | `/methods/14` | 介绍零方法的空接口可保存任意类型值，说明 any 是 interface{} 的完全等价别名，并展示其处理未知类型值及 fmt.Print 参数的用途。 | 通过 · 复用 011 | 空接口与 any 的恒等关系、fmt.Print 使用情形准确。 |
| 78 | `methods/15` | `/methods/15` | 讲解类型断言如何访问接口值的底层具体值，以及断言失败时触发 panic 或用双返回值安全判断的两种方式。 | 通过 · 复用 011 | 单结果失败 panic 与双结果判定分工准确。 |
| 79 | `methods/16` | `/methods/16` | 介绍类型选择如何连续执行多个类型断言，根据接口值所保存值的类型进入不同分支，并确定分支变量的类型和值。 | 通过 · 复用 011 | 保留类型选择、分支匹配和值及类型绑定。 |
| 80 | `methods/17` | `/methods/17` | 介绍 fmt 包定义的 Stringer 接口，以及能够用字符串描述自身的类型如何被 fmt 等包用于打印值。 | 通过 · 复用 011 | fmt.Stringer 与按值使用字符串描述的关系准确。 |
| 81 | `methods/18` | `/methods/18` | 练习让 IPAddr 类型实现 fmt.Stringer，使四个数值组成的地址能够以点分四组的字符串形式打印。 | 通过 · 复用 011 | IPAddr 的四个数组元素按点分形式输出。 |
| 82 | `methods/19` | `/methods/19` | 介绍表示错误状态的内置 error 接口，并说明函数调用方如何通过 error 是否为 nil 来区分成功与失败。 | 通过 · 复用 011 | 内置 error 接口和 nil 检查的调用方职责准确。 |
| 83 | `methods/20` | `/methods/20` | 练习修改 Sqrt 以返回 error，为负数定义 ErrNegativeSqrt 错误类型，并分析 Error 方法中可能出现的无限循环。 | 通过 · 复用 011 | 负数错误、ErrNegativeSqrt 与 Error 方法的递归危险来自正文。 |
| 84 | `methods/21` | `/methods/21` | 介绍表示数据流读取端的 io.Reader 接口与 Read 方法，说明返回的读取字节数、错误值和流结束时的 io.EOF，并演示 strings.Reader 的分块读取。 | 通过 · 复用 011 | Reader 的字节数、错误、EOF 和按块读取示例准确。 |
| 85 | `methods/22` | `/methods/22` | 练习实现 Reader 类型，使其能够持续生成由 ASCII 字符 A 组成的无限数据流。 | 通过 · 复用 011 | 生成无限 ASCII A 数据流是练习目标。 |
| 86 | `methods/23` | `/methods/23` | 练习实现包装另一个 io.Reader 的 rot13Reader，通过 Read 方法对数据流中的所有字母应用 rot13 替换密码。 | 通过 · 复用 011 | 包装 Reader 和对字母做 rot13 的职责保持。 |
| 87 | `methods/24` | `/methods/24` | 介绍 image 包的 Image 接口及其颜色模型、边界和取色方法，并说明相关返回类型与预定义颜色实现。 | 通过 · 复用 011 | 颜色模型、边界、取色和预定义实现均为正文重点。 |
| 88 | `methods/25` | `/methods/25` | 练习定义自己的 Image 类型，实现 image.Image 所需的边界、颜色模型和取色方法，并将结果显示为图片。 | 通过 · 复用 011 | 练习实现 image.Image 并用 pic.ShowImage 显示结果。 |
| 89 | `methods/26` | `/methods/26` | 完成本课后，可以返回模块列表挑选新的学习方向，或者不离开当前学习流程而直接进入下一课。 | 通过 · 复用 011 | 课程结束，两个入口与正文相符。 |
| 90 | `generics/1` | `/generics/1` | 介绍函数的类型参数和内置 comparable 约束，借助可比较类型的 Index 函数在切片中逐项查找匹配值。 | 通过 · 复用 011 | 类型参数、内置 comparable 约束及 Index 搜索保持。 |
| 91 | `generics/2` | `/generics/2` | 讲解如何用类型参数定义泛型类型，并以可保存任意类型值的单链表说明泛型数据结构，再通过练习扩展其功能。 | 通过 · 复用 011 | 类型参数用于泛型类型，单链表示例及扩展练习齐备。 |
| 92 | `generics/3` | `/generics/3` | 确认当前课程内容已学完，并提供返回模块目录查找新主题或顺序继续下一课的导航选择。 | 通过 · 复用 011 | 课程已完和两项导航均有源依据。 |
| 93 | `concurrency/1` | `/concurrency/1` | 介绍由 Go 运行时管理的轻量级线程 goroutine，说明 go 语句的求值与执行发生在哪个 goroutine，以及共享内存访问为何必须同步。 | 通过 · 复用 011 | 求值发生在当前 goroutine、执行发生在新 goroutine，地址空间和同步前提保留。 |
| 94 | `concurrency/2` | `/concurrency/2` | 讲解通道作为带类型的通信通路，如何在 goroutine 之间发送和接收值，并通过默认阻塞行为实现无需显式锁的同步。 | 通过 · 复用 011 | 通道方向、默认阻塞和同步用途准确。 |
| 95 | `concurrency/3` | `/concurrency/3` | 介绍使用 make 指定容量来创建缓冲通道，并说明缓冲区满时发送会阻塞、缓冲区空时接收会阻塞。 | 通过 · 复用 011 | make 指定缓冲大小，分别保持满时阻塞发送和空时阻塞接收。 |
| 96 | `concurrency/4` | `/concurrency/4` | 讲解发送者关闭通道、接收者检测关闭状态及使用 range 持续接收的方法，并说明何时需要关闭以及误用会引发 panic。 | 通过 · 复用 011 | 关闭方、接收检测、range 和误送 panic 的教学主线准确。 |
| 97 | `concurrency/5` | `/concurrency/5` | 介绍 select 如何让 goroutine 等待多个通信操作，在某个分支可执行时选择它，并在多个分支就绪时随机选择。 | 通过 · 复用 011 | 等待通信、就绪分支及多分支随机选择保持。 |
| 98 | `concurrency/6` | `/concurrency/6` | 讲解 select 中的 default 分支会在其他分支均未就绪时执行，从而尝试不会阻塞的通道发送或接收。 | 通过 · 复用 011 | default 只在其他分支未准备好时执行，支持非阻塞尝试。 |
| 99 | `concurrency/7` | `/concurrency/7` | 以不同形状却保存相同序列的二叉树为背景，介绍利用 Go 并发机制和通道判断等价性的练习目标及 Tree 类型。 | 通过 · 复用 011 | 二叉树形状、相同序列和并发/通道练习目标准确。 |
| 100 | `concurrency/8` | `/concurrency/8` | 练习实现并测试 Walk 来遍历二叉树并向通道发送值，再实现 Same 判断两棵树是否保存相同的值。 | 通过 · 复用 011 | Walk 写通道与 Same 判断的实现、测试次序保持。 |
| 101 | `concurrency/9` | `/concurrency/9` | 介绍如何用互斥机制避免多个 goroutine 同时访问变量产生冲突，并通过 sync.Mutex、Lock、Unlock 与 defer 让代码块以互斥方式执行。 | 通过 · 复用 011 | 互斥、Lock/Unlock 和 defer 解锁来自实际示例。 |
| 102 | `concurrency/10` | `/concurrency/10` | 练习运用 Go 并发特性并行执行 Web 爬虫，在避免重复抓取同一 URL 的同时安全管理已抓取记录。 | 通过 · 复用 011 | 并行、禁止重复抓取及安全共享记录三个练习要求保持。 |
| 103 | `concurrency/11` | `/concurrency/11` | 汇总 Go 后续学习资源，包括 Go 文档、代码组织指南、标准库和语言规范，以及并发模式视频与幻灯片、通过通信共享内存代码导览、Web 应用教程、一等函数代码导览和 Go 博客。 | 通过 · 复用 011 | 文档、规范、代码导览、并发材料、Web 教程和 Go 博客范围都有对应来源。 |

## Other surfaces · 22 项

列出逐文件当前字节身份和组合判断。未变源码中与导航直接相关的消费路径也已复核。

| # | Owner | 实际 source 路径 | 当前文件 SHA-256 | 证据来源 | 组合判断 |
| --- | --- | --- | --- | --- | --- |
| 1 | `language-registry-and-locale-profile` | `internal/tour/languages.go` | `4d25c9c1883b1475b14a4f2b90c9d4acde272da263881e1d6e9f1c8bfc0fd345` | 复用 011 | 66 项 registry 与 profile 共用。英文名与自称语言成组展示，zh-CN 当前标识、北京时间、唯一 English 官方链接及 community 根 URL 的角色可从冻结 source 定位。 |
| 2 | `tour-shell-and-runtime` | `internal/tour/tour.go` | `ef36f869a96c989a7158809cb2a05dc13e1d010ee33a8bfea06b1f0bfeb740ab` | 复用 011 | 课页 action 模板注入当前 catalog.Plain。运行和导航四个新脚本 key 的入队、{status} 唯一性及 template 消费明确。 |
| 3 | `production-runtime-transport` | `internal/tour/production.go` | `04eeecf58d42a55e515067396a25be9b43654232e45df4cc14d97949a2213f50` | 复用 011 | 当前复核 HTTP 消费与本地 Socket 的边界，通信失败与超时分别走对应消息。 010 依据适用部分：Compile/format 是 HTTP 浏览器接口。HTTP 错误响应由 Tour 客户端显示已本地化通信提示，普通 Go 编译/运行诊断保留上游。包中的 execution.running、execution.error 是 context 提示引用，无客户端调用，实际可达键可从 JS 和 Bootstrap 逐个闭合。 |
| 4 | `project-visible-identity` | `internal/tour/project.go` | `bd0e9c947ba8af07c11dc22edb4346a291a984eb56d11dc48f97a8d5f1a1612c` | 复用 011 | 机构、源码、上游链接和中文版权身份来自正式配置。zh-CN 使用 mainland 支持分支及中文支付品牌，标识符、金额、网络、UID 为配置值。 |
| 5 | `seo-visible-identity` | `internal/tour/seo.go` | `dc09d40a9c4a0d3aa9f9699b85a684feb104cb3642b71bca1f08750220397a64` | 复用 011 | 投影按完整 lesson/page 路由绑定 description，与 canonical origin、list 结构一致；robots 和 sitemap 内容是机器数据。 |
| 6 | `playground-runtime` | `_content/js/playground.js` | `68adaabade79c24fa2a73b57ef075f3989f08735d2c60858e7aa8bf243e277fa` | 复用 011 | 三种退出通知改为完整 locale message。离线回放验证了普通退出、数字状态、超时和普通编译诊断。F03/F04 关闭。 |
| 7 | `tour-runtime/app` | `_content/tour/static/js/app.js` | `099aa1cca5d4e694fc1719411293ea5439dda8f4bbe45a40bf46213e981a51ed` | 复用 011 · 复核消费 | 课程目录仍由 ListCtrl 消费。路由切换后 EditorCtrl 用当前 params 初始化课节和页码。 |
| 8 | `tour-runtime/controllers` | `_content/tour/static/js/controllers.js` | `37a6646c154a75f8cb9d1be717656cdc29a53c9a9825584cbf6cccd62c7570f4` | 重审 · 源码变更 | 两个消费路径共用 pageDestination。全 103 页双方向的名称和落点一致，含跨课与课程首尾。 |
| 9 | `tour-runtime/directives` | `_content/tour/static/js/directives.js` | `2d1cc0a600ce3727ae0f9537f79b7500338688dae57737589f22d2bb3ebd0c95` | 复用 011 | 反馈以新 feedback.open 装载，非空指定 URL 优先返回。F07 关闭。目录交互和 PageUp/PageDown 绑定继续保持。 |
| 10 | `tour-runtime/page` | `_content/tour/static/js/page.js` | `c95f29cdf827a5b288fa8296bf7b0b2711fbca0daf607098309825c52e189646` | 复用 011 | 脚本初始化和 transport 配置相同，当前验证运行链经过新的 bootstrap。 010 依据适用部分：配置 transport、定位教程链接、主题切换及 Escape 关闭语言选单，无额外硬编码用户自然语言。 |
| 11 | `tour-runtime/services` | `_content/tour/static/js/services.js` | `f614587aeca0e46ccde10de9d1fbcb92ba3e558a2eb44ca111d67564c9e5ae73` | 复用 011 · 复核消费 | TOC 的邻课查询仍在首尾返回空课节，并保留跨课顺序。本轮使用该冻结服务离线核查全部方向动作。 |
| 12 | `tour-runtime/support` | `_content/tour/static/js/support.js` | `2c6fb8da3271a29f19a1e6e0ddd76d5465991d746fcfa152e4b0690b1ebaef10` | 复用 011 | 剪贴板成功提示走 support.copied 和 aria-live。copy command failed 走异常处理，没有显示为用户提示。 |
| 13 | `tour-runtime/values` | `_content/tour/static/js/values.js` | `adb346c81037d0c1a65a201ed6191c4f69a24d913ec0861f79b389581f6fed4f` | 复用 011 | 当前复核目录顺序、编译运行快捷键、指定 GitHub Issues URL 与当前反馈语义。 |
| 14 | `tour-template/action` | `_content/tour/template/action.tmpl` | `2604cc6e6aad74f0ffe40ab4716d1cc0ada1677202e9bbf2096ef211905c9913` | 复用 011 | 唯一的树图按 URL 取专用 alt。其他 Present 渲染分支保持。F06 关闭。 |
| 15 | `tour-template/home` | `_content/tour/template/home.tmpl` | `60751ec7fe67dc4e4e33328387c0bc1dc74240e4bb48908556f7edf9ab9596ae` | 复用 011 · 复核消费 | 图像首页链接以 footer.home 为名称，href=/。流程三段仍消费 011 已关闭的正式文案。 |
| 16 | `tour-template/index` | `_content/tour/template/index.tmpl` | `fdc9d4448f9925d4edb0bddec2d2de72989b48d97d6cbaf902c9f8ec0e571c29` | 复用 011 · 复核消费 | 独立图片链接以 footer.home 命名，href=/。相邻课程标题链接仍进入课程目录。 |
| 17 | `tour-partial/editor` | `_content/tour/static/partials/editor.html` | `1398620dad1680ed5a709b93b756168cf7c735e691a5144326173ff14d779132` | 重审 · 源码变更 | 两个 aria-label 按方向动态求值。方向符号、点击和其余模板相同。首尾目录动作使用目录名称。 |
| 18 | `tour-partial/feedback-button` | `_content/tour/static/partials/feedback-button.html` | `13c33a8869b9afeb14f7d6b6ca769d023e84343886e13a5e0c9504e23b449ed7` | 复用 011 | tooltip 使用当前反馈消息，目的地一致。F07 关闭。 |
| 19 | `tour-partial/lesson` | `_content/tour/static/partials/lesson.html` | `a0a398aa091b075465a00c565bb9960180a278aee3343f6fd50deedf0cf94864` | 复用 011 | 章节标题、说明来源不变。正文图像的变化来自 action 模板，已在 F06 复核。 010 依据适用部分：标题与说明采用 Article metadata 和课程目录提供的已译数据。 |
| 20 | `tour-partial/list` | `_content/tour/static/partials/list.html` | `89339f5288d56a145a6bd71fef1aa879cfd4e5591984050d7f75d3acab462742` | 复用 011 · 复核消费 | 两处课程边界的实际落点仍为此独立课程目录。目录页数据、标题和说明同 011。 |
| 21 | `tour-partial/toc-button` | `_content/tour/static/partials/toc-button.html` | `58966d1f04de1bd90a8489efdec9232cb6f212a5ef6e1c260b4b1028bd95e604` | 复用 011 | 目录入口 tooltip 用 toc.title，不夹杂硬编码语言。 |
| 22 | `tour-partial/toc` | `_content/tour/static/partials/toc.html` | `960edb464cc8c2b40b94c3c2db7bef777b69eba421bbdd08a922f3bf1deefaaf` | 复用 011 | 目录内容组合模块、Article 与 Page 标题，并用当前 lesson/page 保持对应。 |

## TU composition · Page 103 项

逐页复用英中正文及交互绑定。最后两栏记录冻结控制器逐动作实际输出的中文名称和目标路径，英文同一目标序列也已核验。

| # | Page ID | 公开 route | English 标题 → 当前中文标题 | 代码或图像绑定 | 正文证据 | 向前名称及目的地 | 向后名称及目的地 |
| --- | --- | --- | --- | --- | --- | --- | --- |
| 1 | `welcome/1` | `/tour/welcome/1` | `Hello, 世界` → `你好，世界` | `welcome/hello.go` | 复用 011 正文与交互绑定。 F05 边界实例复审关闭。 | 目录 → `/tour/list` | 下一页 → `/tour/welcome/2` |
| 2 | `welcome/2` | `/tour/welcome/2` | `Go local` → `Go 本地化` | 无编辑器示例 | 复用 011 正文与交互绑定。 | 上一页 → `/tour/welcome/1` | 下一页 → `/tour/welcome/3` |
| 3 | `welcome/4` | `/tour/welcome/3` | `Go offline (optional)` → `Go 离线版（可选）` | 无编辑器示例 | 复用 011 正文与交互绑定。 | 上一页 → `/tour/welcome/2` | 下一页 → `/tour/welcome/4` |
| 4 | `welcome/5` | `/tour/welcome/4` | `The Go Playground` → `Go 语言演练场` | `welcome/sandbox.go` | 复用 011 正文与交互绑定。 | 上一页 → `/tour/welcome/3` | 下一页 → `/tour/welcome/5` |
| 5 | `welcome/3` | `/tour/welcome/5` | `Congratulations` → `恭喜` | 无编辑器示例 | 复用 011 正文与交互绑定。 | 上一页 → `/tour/welcome/4` | 下一页 → `/tour/basics/1` |
| 6 | `basics/1` | `/tour/basics/1` | `Packages` → `包` | `basics/packages.go` | 复用 011 正文与交互绑定。 | 上一页 → `/tour/welcome/5` | 下一页 → `/tour/basics/2` |
| 7 | `basics/2` | `/tour/basics/2` | `Imports` → `导入` | `basics/imports.go` | 复用 011 正文与交互绑定。 | 上一页 → `/tour/basics/1` | 下一页 → `/tour/basics/3` |
| 8 | `basics/3` | `/tour/basics/3` | `Exported names` → `导出名` | `basics/exported-names.go` | 复用 011 正文与交互绑定。 | 上一页 → `/tour/basics/2` | 下一页 → `/tour/basics/4` |
| 9 | `basics/4` | `/tour/basics/4` | `Functions` → `函数` | `basics/functions.go` | 复用 011 正文与交互绑定。 | 上一页 → `/tour/basics/3` | 下一页 → `/tour/basics/5` |
| 10 | `basics/5` | `/tour/basics/5` | `Functions continued` → `函数（续）` | `basics/functions-continued.go` | 复用 011 正文与交互绑定。 | 上一页 → `/tour/basics/4` | 下一页 → `/tour/basics/6` |
| 11 | `basics/6` | `/tour/basics/6` | `Multiple results` → `多个返回值` | `basics/multiple-results.go` | 复用 011 正文与交互绑定。 | 上一页 → `/tour/basics/5` | 下一页 → `/tour/basics/7` |
| 12 | `basics/7` | `/tour/basics/7` | `Named return values` → `命名返回值` | `basics/named-results.go` | 复用 011 正文与交互绑定。 | 上一页 → `/tour/basics/6` | 下一页 → `/tour/basics/8` |
| 13 | `basics/8` | `/tour/basics/8` | `Variables` → `变量` | `basics/variables.go` | 复用 011 正文与交互绑定。 | 上一页 → `/tour/basics/7` | 下一页 → `/tour/basics/9` |
| 14 | `basics/9` | `/tour/basics/9` | `Variables with initializers` → `带初始值的变量` | `basics/variables-with-initializers.go` | 复用 011 正文与交互绑定。 | 上一页 → `/tour/basics/8` | 下一页 → `/tour/basics/10` |
| 15 | `basics/10` | `/tour/basics/10` | `Short variable declarations` → `短变量声明` | `basics/short-variable-declarations.go` | 复用 011 正文与交互绑定。 | 上一页 → `/tour/basics/9` | 下一页 → `/tour/basics/11` |
| 16 | `basics/11` | `/tour/basics/11` | `Basic types` → `基本类型` | `basics/basic-types.go` | 复用 011 正文与交互绑定。 | 上一页 → `/tour/basics/10` | 下一页 → `/tour/basics/12` |
| 17 | `basics/12` | `/tour/basics/12` | `Zero values` → `零值` | `basics/zero.go` | 复用 011 正文与交互绑定。 | 上一页 → `/tour/basics/11` | 下一页 → `/tour/basics/13` |
| 18 | `basics/13` | `/tour/basics/13` | `Type conversions` → `类型转换` | `basics/type-conversions.go` | 复用 011 正文与交互绑定。 | 上一页 → `/tour/basics/12` | 下一页 → `/tour/basics/14` |
| 19 | `basics/14` | `/tour/basics/14` | `Type inference` → `类型推断` | `basics/type-inference.go`（eligible Example） | 复用 011 正文与交互绑定。 | 上一页 → `/tour/basics/13` | 下一页 → `/tour/basics/15` |
| 20 | `basics/15` | `/tour/basics/15` | `Constants` → `常量` | `basics/constants.go` | 复用 011 正文与交互绑定。 | 上一页 → `/tour/basics/14` | 下一页 → `/tour/basics/16` |
| 21 | `basics/16` | `/tour/basics/16` | `Numeric Constants` → `数值常量` | `basics/numeric-constants.go`（eligible Example） | 复用 011 正文与交互绑定。 | 上一页 → `/tour/basics/15` | 下一页 → `/tour/basics/17` |
| 22 | `basics/17` | `/tour/basics/17` | `Congratulations!` → `恭喜！` | 无编辑器示例 | 复用 011 正文与交互绑定。 | 上一页 → `/tour/basics/16` | 下一页 → `/tour/flowcontrol/1` |
| 23 | `flowcontrol/1` | `/tour/flowcontrol/1` | `For` → `For` | `flowcontrol/for.go` | 复用 011 正文与交互绑定。 | 上一页 → `/tour/basics/17` | 下一页 → `/tour/flowcontrol/2` |
| 24 | `flowcontrol/2` | `/tour/flowcontrol/2` | `For continued` → `For（续）` | `flowcontrol/for-continued.go` | 复用 011 正文与交互绑定。 | 上一页 → `/tour/flowcontrol/1` | 下一页 → `/tour/flowcontrol/3` |
| 25 | `flowcontrol/3` | `/tour/flowcontrol/3` | `For is Go's "while"` → `For 是 Go 中的“while”` | `flowcontrol/for-is-gos-while.go` | 复用 011 正文与交互绑定。 | 上一页 → `/tour/flowcontrol/2` | 下一页 → `/tour/flowcontrol/4` |
| 26 | `flowcontrol/4` | `/tour/flowcontrol/4` | `Forever` → `无限循环` | `flowcontrol/forever.go` | 复用 011 正文与交互绑定。 | 上一页 → `/tour/flowcontrol/3` | 下一页 → `/tour/flowcontrol/5` |
| 27 | `flowcontrol/5` | `/tour/flowcontrol/5` | `If` → `If` | `flowcontrol/if.go` | 复用 011 正文与交互绑定。 | 上一页 → `/tour/flowcontrol/4` | 下一页 → `/tour/flowcontrol/6` |
| 28 | `flowcontrol/6` | `/tour/flowcontrol/6` | `If with a short statement` → `带简短语句的 If` | `flowcontrol/if-with-a-short-statement.go` | 复用 011 正文与交互绑定。 | 上一页 → `/tour/flowcontrol/5` | 下一页 → `/tour/flowcontrol/7` |
| 29 | `flowcontrol/7` | `/tour/flowcontrol/7` | `If and else` → `if 和 else` | `flowcontrol/if-and-else.go`（eligible Example） | 复用 011 正文与交互绑定。 | 上一页 → `/tour/flowcontrol/6` | 下一页 → `/tour/flowcontrol/8` |
| 30 | `flowcontrol/8` | `/tour/flowcontrol/8` | `Exercise: Loops and Functions` → `练习：循环与函数` | `flowcontrol/exercise-loops-and-functions.go` | 复用 011 正文与交互绑定。 | 上一页 → `/tour/flowcontrol/7` | 下一页 → `/tour/flowcontrol/9` |
| 31 | `flowcontrol/9` | `/tour/flowcontrol/9` | `Switch` → `Switch` | `flowcontrol/switch.go` | 复用 011 正文与交互绑定。 | 上一页 → `/tour/flowcontrol/8` | 下一页 → `/tour/flowcontrol/10` |
| 32 | `flowcontrol/10` | `/tour/flowcontrol/10` | `Switch evaluation order` → `Switch 的求值顺序` | `flowcontrol/switch-evaluation-order.go` | 复用 011 正文与交互绑定。 | 上一页 → `/tour/flowcontrol/9` | 下一页 → `/tour/flowcontrol/11` |
| 33 | `flowcontrol/11` | `/tour/flowcontrol/11` | `Switch with no condition` → `没有条件的 Switch` | `flowcontrol/switch-with-no-condition.go` | 复用 011 正文与交互绑定。 | 上一页 → `/tour/flowcontrol/10` | 下一页 → `/tour/flowcontrol/12` |
| 34 | `flowcontrol/12` | `/tour/flowcontrol/12` | `Defer` → `Defer` | `flowcontrol/defer.go` | 复用 011 正文与交互绑定。 | 上一页 → `/tour/flowcontrol/11` | 下一页 → `/tour/flowcontrol/13` |
| 35 | `flowcontrol/13` | `/tour/flowcontrol/13` | `Stacking defers` → `堆叠 defer` | `flowcontrol/defer-multi.go` | 复用 011 正文与交互绑定。 | 上一页 → `/tour/flowcontrol/12` | 下一页 → `/tour/flowcontrol/14` |
| 36 | `flowcontrol/14` | `/tour/flowcontrol/14` | `Congratulations!` → `恭喜！` | 无编辑器示例 | 复用 011 正文与交互绑定。 | 上一页 → `/tour/flowcontrol/13` | 下一页 → `/tour/moretypes/1` |
| 37 | `moretypes/1` | `/tour/moretypes/1` | `Pointers` → `指针` | `moretypes/pointers.go`（eligible Example） | 复用 011 正文与交互绑定。 | 上一页 → `/tour/flowcontrol/14` | 下一页 → `/tour/moretypes/2` |
| 38 | `moretypes/2` | `/tour/moretypes/2` | `Structs` → `结构体` | `moretypes/structs.go` | 复用 011 正文与交互绑定。 | 上一页 → `/tour/moretypes/1` | 下一页 → `/tour/moretypes/3` |
| 39 | `moretypes/3` | `/tour/moretypes/3` | `Struct Fields` → `结构体字段` | `moretypes/struct-fields.go` | 复用 011 正文与交互绑定。 | 上一页 → `/tour/moretypes/2` | 下一页 → `/tour/moretypes/4` |
| 40 | `moretypes/4` | `/tour/moretypes/4` | `Pointers to structs` → `指向结构体的指针` | `moretypes/struct-pointers.go` | 复用 011 正文与交互绑定。 | 上一页 → `/tour/moretypes/3` | 下一页 → `/tour/moretypes/5` |
| 41 | `moretypes/5` | `/tour/moretypes/5` | `Struct Literals` → `结构体字面量` | `moretypes/struct-literals.go`（eligible Example） | 复用 011 正文与交互绑定。 | 上一页 → `/tour/moretypes/4` | 下一页 → `/tour/moretypes/6` |
| 42 | `moretypes/6` | `/tour/moretypes/6` | `Arrays` → `数组` | `moretypes/array.go` | 复用 011 正文与交互绑定。 | 上一页 → `/tour/moretypes/5` | 下一页 → `/tour/moretypes/7` |
| 43 | `moretypes/7` | `/tour/moretypes/7` | `Slices` → `切片` | `moretypes/slices.go` | 复用 011 正文与交互绑定。 | 上一页 → `/tour/moretypes/6` | 下一页 → `/tour/moretypes/8` |
| 44 | `moretypes/8` | `/tour/moretypes/8` | `Slices are like references to arrays` → `切片类似于数组的引用` | `moretypes/slices-pointers.go` | 复用 011 正文与交互绑定。 | 上一页 → `/tour/moretypes/7` | 下一页 → `/tour/moretypes/9` |
| 45 | `moretypes/9` | `/tour/moretypes/9` | `Slice literals` → `切片字面量` | `moretypes/slice-literals.go` | 复用 011 正文与交互绑定。 | 上一页 → `/tour/moretypes/8` | 下一页 → `/tour/moretypes/10` |
| 46 | `moretypes/10` | `/tour/moretypes/10` | `Slice defaults` → `切片的默认边界` | `moretypes/slice-bounds.go` | 复用 011 正文与交互绑定。 | 上一页 → `/tour/moretypes/9` | 下一页 → `/tour/moretypes/11` |
| 47 | `moretypes/11` | `/tour/moretypes/11` | `Slice length and capacity` → `切片的长度与容量` | `moretypes/slice-len-cap.go`（eligible Example） | 复用 011 正文与交互绑定。 | 上一页 → `/tour/moretypes/10` | 下一页 → `/tour/moretypes/12` |
| 48 | `moretypes/12` | `/tour/moretypes/12` | `Nil slices` → `Nil 切片` | `moretypes/nil-slices.go` | 复用 011 正文与交互绑定。 | 上一页 → `/tour/moretypes/11` | 下一页 → `/tour/moretypes/13` |
| 49 | `moretypes/13` | `/tour/moretypes/13` | `Creating a slice with make` → `使用 make 创建切片` | `moretypes/making-slices.go` | 复用 011 正文与交互绑定。 | 上一页 → `/tour/moretypes/12` | 下一页 → `/tour/moretypes/14` |
| 50 | `moretypes/14` | `/tour/moretypes/14` | `Slices of slices` → `切片的切片` | `moretypes/slices-of-slice.go`（eligible Example） | 复用 011 正文与交互绑定。 | 上一页 → `/tour/moretypes/13` | 下一页 → `/tour/moretypes/15` |
| 51 | `moretypes/15` | `/tour/moretypes/15` | `Appending to a slice` → `向切片追加元素` | `moretypes/append.go`（eligible Example） | 复用 011 正文与交互绑定。 | 上一页 → `/tour/moretypes/14` | 下一页 → `/tour/moretypes/16` |
| 52 | `moretypes/16` | `/tour/moretypes/16` | `Range` → `Range` | `moretypes/range.go` | 复用 011 正文与交互绑定。 | 上一页 → `/tour/moretypes/15` | 下一页 → `/tour/moretypes/17` |
| 53 | `moretypes/17` | `/tour/moretypes/17` | `Range continued` → `Range（续）` | `moretypes/range-continued.go` | 复用 011 正文与交互绑定。 | 上一页 → `/tour/moretypes/16` | 下一页 → `/tour/moretypes/18` |
| 54 | `moretypes/18` | `/tour/moretypes/18` | `Exercise: Slices` → `练习：切片` | `moretypes/exercise-slices.go` | 复用 011 正文与交互绑定。 | 上一页 → `/tour/moretypes/17` | 下一页 → `/tour/moretypes/19` |
| 55 | `moretypes/19` | `/tour/moretypes/19` | `Maps` → `映射` | `moretypes/maps.go` | 复用 011 正文与交互绑定。 | 上一页 → `/tour/moretypes/18` | 下一页 → `/tour/moretypes/20` |
| 56 | `moretypes/20` | `/tour/moretypes/20` | `Map literals` → `映射字面量` | `moretypes/map-literals.go` | 复用 011 正文与交互绑定。 | 上一页 → `/tour/moretypes/19` | 下一页 → `/tour/moretypes/21` |
| 57 | `moretypes/21` | `/tour/moretypes/21` | `Map literals continued` → `映射字面量（续）` | `moretypes/map-literals-continued.go` | 复用 011 正文与交互绑定。 | 上一页 → `/tour/moretypes/20` | 下一页 → `/tour/moretypes/22` |
| 58 | `moretypes/22` | `/tour/moretypes/22` | `Mutating Maps` → `修改映射` | `moretypes/mutating-maps.go` | 复用 011 正文与交互绑定。 | 上一页 → `/tour/moretypes/21` | 下一页 → `/tour/moretypes/23` |
| 59 | `moretypes/23` | `/tour/moretypes/23` | `Exercise: Maps` → `练习：映射` | `moretypes/exercise-maps.go` | 复用 011 正文与交互绑定。 | 上一页 → `/tour/moretypes/22` | 下一页 → `/tour/moretypes/24` |
| 60 | `moretypes/24` | `/tour/moretypes/24` | `Function values` → `函数值` | `moretypes/function-values.go` | 复用 011 正文与交互绑定。 | 上一页 → `/tour/moretypes/23` | 下一页 → `/tour/moretypes/25` |
| 61 | `moretypes/25` | `/tour/moretypes/25` | `Function closures` → `函数闭包` | `moretypes/function-closures.go` | 复用 011 正文与交互绑定。 | 上一页 → `/tour/moretypes/24` | 下一页 → `/tour/moretypes/26` |
| 62 | `moretypes/26` | `/tour/moretypes/26` | `Exercise: Fibonacci closure` → `练习：斐波那契闭包` | `moretypes/exercise-fibonacci-closure.go`（eligible Example） | 复用 011 正文与交互绑定。 | 上一页 → `/tour/moretypes/25` | 下一页 → `/tour/moretypes/27` |
| 63 | `moretypes/27` | `/tour/moretypes/27` | `Congratulations!` → `恭喜！` | 无编辑器示例 | 复用 011 正文与交互绑定。 | 上一页 → `/tour/moretypes/26` | 下一页 → `/tour/methods/1` |
| 64 | `methods/1` | `/tour/methods/1` | `Methods` → `方法` | `methods/methods.go` | 复用 011 正文与交互绑定。 | 上一页 → `/tour/moretypes/27` | 下一页 → `/tour/methods/2` |
| 65 | `methods/2` | `/tour/methods/2` | `Methods are functions` → `方法就是函数` | `methods/methods-funcs.go` | 复用 011 正文与交互绑定。 | 上一页 → `/tour/methods/1` | 下一页 → `/tour/methods/3` |
| 66 | `methods/3` | `/tour/methods/3` | `Methods continued` → `方法（续）` | `methods/methods-continued.go` | 复用 011 正文与交互绑定。 | 上一页 → `/tour/methods/2` | 下一页 → `/tour/methods/4` |
| 67 | `methods/4` | `/tour/methods/4` | `Pointer receivers` → `指针接收者` | `methods/methods-pointers.go` | 复用 011 正文与交互绑定。 | 上一页 → `/tour/methods/3` | 下一页 → `/tour/methods/5` |
| 68 | `methods/5` | `/tour/methods/5` | `Pointers and functions` → `指针与函数` | `methods/methods-pointers-explained.go` | 复用 011 正文与交互绑定。 | 上一页 → `/tour/methods/4` | 下一页 → `/tour/methods/6` |
| 69 | `methods/6` | `/tour/methods/6` | `Methods and pointer indirection` → `方法与指针间接引用` | `methods/indirection.go` | 复用 011 正文与交互绑定。 | 上一页 → `/tour/methods/5` | 下一页 → `/tour/methods/7` |
| 70 | `methods/7` | `/tour/methods/7` | `Methods and pointer indirection (2)` → `方法与指针间接引用（2）` | `methods/indirection-values.go` | 复用 011 正文与交互绑定。 | 上一页 → `/tour/methods/6` | 下一页 → `/tour/methods/8` |
| 71 | `methods/8` | `/tour/methods/8` | `Choosing a value or pointer receiver` → `选择值接收者还是指针接收者` | `methods/methods-with-pointer-receivers.go` | 复用 011 正文与交互绑定。 | 上一页 → `/tour/methods/7` | 下一页 → `/tour/methods/9` |
| 72 | `methods/9` | `/tour/methods/9` | `Interfaces` → `接口` | `methods/interfaces.go`（eligible Example） | 复用 011 正文与交互绑定。 | 上一页 → `/tour/methods/8` | 下一页 → `/tour/methods/10` |
| 73 | `methods/10` | `/tour/methods/10` | `Interfaces are implemented implicitly` → `接口是隐式实现的` | `methods/interfaces-are-satisfied-implicitly.go`（eligible Example） | 复用 011 正文与交互绑定。 | 上一页 → `/tour/methods/9` | 下一页 → `/tour/methods/11` |
| 74 | `methods/11` | `/tour/methods/11` | `Interface values` → `接口值` | `methods/interface-values.go` | 复用 011 正文与交互绑定。 | 上一页 → `/tour/methods/10` | 下一页 → `/tour/methods/12` |
| 75 | `methods/12` | `/tour/methods/12` | `Interface values with nil underlying values` → `底层值为 nil 的接口值` | `methods/interface-values-with-nil.go` | 复用 011 正文与交互绑定。 | 上一页 → `/tour/methods/11` | 下一页 → `/tour/methods/13` |
| 76 | `methods/13` | `/tour/methods/13` | `Nil interface values` → `nil 接口值` | `methods/nil-interface-values.go` | 复用 011 正文与交互绑定。 | 上一页 → `/tour/methods/12` | 下一页 → `/tour/methods/14` |
| 77 | `methods/14` | `/tour/methods/14` | `The empty interface` → `空接口` | `methods/empty-interface.go` | 复用 011 正文与交互绑定。 | 上一页 → `/tour/methods/13` | 下一页 → `/tour/methods/15` |
| 78 | `methods/15` | `/tour/methods/15` | `Type assertions` → `类型断言` | `methods/type-assertions.go` | 复用 011 正文与交互绑定。 | 上一页 → `/tour/methods/14` | 下一页 → `/tour/methods/16` |
| 79 | `methods/16` | `/tour/methods/16` | `Type switches` → `类型选择` | `methods/type-switches.go` | 复用 011 正文与交互绑定。 | 上一页 → `/tour/methods/15` | 下一页 → `/tour/methods/17` |
| 80 | `methods/17` | `/tour/methods/17` | `Stringers` → `Stringer` | `methods/stringer.go` | 复用 011 正文与交互绑定。 | 上一页 → `/tour/methods/16` | 下一页 → `/tour/methods/18` |
| 81 | `methods/18` | `/tour/methods/18` | `Exercise: Stringers` → `练习：Stringer` | `methods/exercise-stringer.go`（eligible Example） | 复用 011 正文与交互绑定。 | 上一页 → `/tour/methods/17` | 下一页 → `/tour/methods/19` |
| 82 | `methods/19` | `/tour/methods/19` | `Errors` → `错误` | `methods/errors.go` | 复用 011 正文与交互绑定。 | 上一页 → `/tour/methods/18` | 下一页 → `/tour/methods/20` |
| 83 | `methods/20` | `/tour/methods/20` | `Exercise: Errors` → `练习：错误` | `methods/exercise-errors.go` | 复用 011 正文与交互绑定。 | 上一页 → `/tour/methods/19` | 下一页 → `/tour/methods/21` |
| 84 | `methods/21` | `/tour/methods/21` | `Readers` → `Reader` | `methods/reader.go` | 复用 011 正文与交互绑定。 | 上一页 → `/tour/methods/20` | 下一页 → `/tour/methods/22` |
| 85 | `methods/22` | `/tour/methods/22` | `Exercise: Readers` → `练习：Reader` | `methods/exercise-reader.go`（eligible Example） | 复用 011 正文与交互绑定。 | 上一页 → `/tour/methods/21` | 下一页 → `/tour/methods/23` |
| 86 | `methods/23` | `/tour/methods/23` | `Exercise: rot13Reader` → `练习：rot13Reader` | `methods/exercise-rot-reader.go` | 复用 011 正文与交互绑定。 | 上一页 → `/tour/methods/22` | 下一页 → `/tour/methods/24` |
| 87 | `methods/24` | `/tour/methods/24` | `Images` → `图像` | `methods/images.go` | 复用 011 正文与交互绑定。 | 上一页 → `/tour/methods/23` | 下一页 → `/tour/methods/25` |
| 88 | `methods/25` | `/tour/methods/25` | `Exercise: Images` → `练习：图像` | `methods/exercise-images.go` | 复用 011 正文与交互绑定。 | 上一页 → `/tour/methods/24` | 下一页 → `/tour/methods/26` |
| 89 | `methods/26` | `/tour/methods/26` | `Congratulations!` → `恭喜！` | 无编辑器示例 | 复用 011 正文与交互绑定。 | 上一页 → `/tour/methods/25` | 下一页 → `/tour/generics/1` |
| 90 | `generics/1` | `/tour/generics/1` | `Type parameters` → `类型参数` | `generics/index.go`（eligible Example） | 复用 011 正文与交互绑定。 | 上一页 → `/tour/methods/26` | 下一页 → `/tour/generics/2` |
| 91 | `generics/2` | `/tour/generics/2` | `Generic types` → `泛型类型` | `generics/list.go`（eligible Example） | 复用 011 正文与交互绑定。 | 上一页 → `/tour/generics/1` | 下一页 → `/tour/generics/3` |
| 92 | `generics/3` | `/tour/generics/3` | `Congratulations!` → `恭喜！` | 无编辑器示例 | 复用 011 正文与交互绑定。 | 上一页 → `/tour/generics/2` | 下一页 → `/tour/concurrency/1` |
| 93 | `concurrency/1` | `/tour/concurrency/1` | `Goroutines` → `goroutine` | `concurrency/goroutines.go` | 复用 011 正文与交互绑定。 | 上一页 → `/tour/generics/3` | 下一页 → `/tour/concurrency/2` |
| 94 | `concurrency/2` | `/tour/concurrency/2` | `Channels` → `通道` | `concurrency/channels.go`（eligible Example） | 复用 011 正文与交互绑定。 | 上一页 → `/tour/concurrency/1` | 下一页 → `/tour/concurrency/3` |
| 95 | `concurrency/3` | `/tour/concurrency/3` | `Buffered Channels` → `缓冲通道` | `concurrency/buffered-channels.go` | 复用 011 正文与交互绑定。 | 上一页 → `/tour/concurrency/2` | 下一页 → `/tour/concurrency/4` |
| 96 | `concurrency/4` | `/tour/concurrency/4` | `Range and Close` → `range 和 close` | `concurrency/range-and-close.go` | 复用 011 正文与交互绑定。 | 上一页 → `/tour/concurrency/3` | 下一页 → `/tour/concurrency/5` |
| 97 | `concurrency/5` | `/tour/concurrency/5` | `Select` → `select` | `concurrency/select.go` | 复用 011 正文与交互绑定。 | 上一页 → `/tour/concurrency/4` | 下一页 → `/tour/concurrency/6` |
| 98 | `concurrency/6` | `/tour/concurrency/6` | `Default Selection` → `默认选择` | `concurrency/default-selection.go` | 复用 011 正文与交互绑定。 | 上一页 → `/tour/concurrency/5` | 下一页 → `/tour/concurrency/7` |
| 99 | `concurrency/7` | `/tour/concurrency/7` | `Exercise: Equivalent Binary Trees` → `练习：等价二叉树` | `/tour/static/img/tree.png` | 复用 011 正文与交互绑定。 | 上一页 → `/tour/concurrency/6` | 下一页 → `/tour/concurrency/8` |
| 100 | `concurrency/8` | `/tour/concurrency/8` | `Exercise: Equivalent Binary Trees` → `练习：等价二叉树` | `concurrency/exercise-equivalent-binary-trees.go`（eligible Example） | 复用 011 正文与交互绑定。 | 上一页 → `/tour/concurrency/7` | 下一页 → `/tour/concurrency/9` |
| 101 | `concurrency/9` | `/tour/concurrency/9` | `sync.Mutex` → `sync.Mutex` | `concurrency/mutex-counter.go`（eligible Example） | 复用 011 正文与交互绑定。 | 上一页 → `/tour/concurrency/8` | 下一页 → `/tour/concurrency/10` |
| 102 | `concurrency/10` | `/tour/concurrency/10` | `Exercise: Web Crawler` → `练习：Web 爬虫` | `concurrency/exercise-web-crawler.go`（eligible Example） | 复用 011 正文与交互绑定。 | 上一页 → `/tour/concurrency/9` | 下一页 → `/tour/concurrency/11` |
| 103 | `concurrency/11` | `/tour/concurrency/11` | `Where to Go from here...` → `接下来……` | 无编辑器示例 | 复用 011 正文与交互绑定。 F05 边界实例复审关闭。 | 上一页 → `/tour/concurrency/10` | 目录 → `/tour/list` |

## TU composition · Example 19 项

完整英中 Example、关联课页及交互文件绑定逐项相同。导航变化不改变编辑器运行消息和程序输出职责。

| # | Example ID | 关联 Page | Source / target SHA-256 | 证据来源 | 当前组合证据 |
| --- | --- | --- | --- | --- | --- |
| 1 | `example:basics/numeric-constants.go` | `basics/16` | `338906e7c0e0d5e81312c97b37638442b48a621d59e69215be78eed6bd003544` <br> `27fedddb430619798e50fdd0cbafc78743b2166e167e5b37775d55c22d77aa1b` | 复用 011 | 100 位左移、99 位右移和两个常量与数值常量页相符，字面量保留。 |
| 2 | `example:basics/type-inference.go` | `basics/14` | `fb638103bfaf5990d88398765cf801cee94cd8e199cace94740cebe562afc33d` <br> `2581ea52485a51eed438dc72585d702948ea68dd2d80e072956d41527840e32e` | 复用 011 | 修改 v 的说明对应类型推断练习，输出字面量保持。 |
| 3 | `example:concurrency/channels.go` | `concurrency/2` | `8c3ce8583c8274e42ee0522989bf4cf2003b6f8045bcb6b16a6a79364f97aa70` <br> `2db4d19d1c3a1ff490b202eb1c1463079e61c7db6c361fc3010d0392948b022e` | 复用 011 | 通道发送 sum、从 c 接收和教程方向一致。 |
| 4 | `example:concurrency/exercise-equivalent-binary-trees.go` | `concurrency/8` | `184cbbd1e662b64de6e6928d4af6f2469c7bccdbc9a8b5f477c1b694b9ab02b1` <br> `7e9342acc36e7480b78c731fac5e52342624b3ec9c539abf3d3937ab25aab081` | 复用 011 | Walk 遍历 t 并向 ch 发送，Same 比较 t1/t2，和两课练习描述一致。 |
| 5 | `example:concurrency/exercise-web-crawler.go` | `concurrency/10` | `bd6226dcae3b663a3aa1cbf502d840357ac0efb6de46e7a66612ca2834cf5e37` <br> `3cf48de43fe78d8691853860517551629fff5b88cf46013755e701241a7a7174` | 复用 011 | Fetcher 的正文及 URL 列表、递归深度和两个 TODO 均对应教学目标，预设字符串保留。 |
| 6 | `example:concurrency/mutex-counter.go` | `concurrency/9` | `74488ecc347a123c8538069175ffeef5ea38577bb37b2c7a9ceb6bba47ab02b4` <br> `4a2696b4934fbeb497de2551949e7ea868d919aff206bf3a7894482a7e43bfb8` | 复用 011 | SafeCounter、Inc、Value 与持锁访问映射的中文注释对应各自行代码。 |
| 7 | `example:flowcontrol/if-and-else.go` | `flowcontrol/7` | `9d3030966f45fb90105c0325c9a090e8ac3fce2e7c4b10106d8f75caf0e536cf` <br> `0cdc1c2a8c77f71638d3183d1d0fd5a4fba73f1852ad7c996e02784ff91e109a` | 复用 011 | v 在 if 外不可用的注释与 if/else 作用域讲解一致。 |
| 8 | `example:generics/index.go` | `generics/1` | `398dd72a4b01efa279d571667bedbcccd1bbbceaeb77218635db48edf38fd983` <br> `221bed57ef9b29cbcfe36c690220eb2557c41e7785790846702f2576acc4280c` | 复用 011 | Index 的索引及 -1 约定、comparable 和 int/string 切片都与泛型页对应。 |
| 9 | `example:generics/list.go` | `generics/2` | `ab72fc4fd321f507abde796abe0830876e0f8bcd8661d9ce4ac34c3da2f68060` <br> `da99d4364204250f673995a42deb4423d2f53745805f8c5103f9ad7d8bcde65e` | 复用 011 | 单向链表 List 的泛型说明与类型参数及 next、val 结构一致。 |
| 10 | `example:methods/exercise-reader.go` | `methods/22` | `7f5acb25434e41b1641fffd602725903cd2e217fb7f8809596c4369ac0900137` <br> `eaeb6666f8fcf804f3dfdd1ba20900a2750538a38097326549dc549031905820` | 复用 011 | MyReader 上待实现的 Read 签名与题目一致。 |
| 11 | `example:methods/exercise-stringer.go` | `methods/18` | `b5bd782b7e0e7cd9541df782ccac827e8373a0867011f3fc998b8895fb470efc` <br> `ffcaf5ccbd52b6e088416614ad10e7e46af8bacefac29211e89bd515716c03b5` | 复用 011 | IPAddr 的 String() string 待办和四字节地址练习一致。 |
| 12 | `example:methods/interfaces-are-satisfied-implicitly.go` | `methods/10` | `44e0699af42c651abaa67a36b4c48143d33a8651adb0a6bb8e285b65ec058dc2` <br> `0e719925f60f127be033ec587ff34d5607ad6eb73c9ca59970aa2ea4eb9ff917` | 复用 011 | T 的 M 方法和 I 接口满足关系与隐式实现课程一致。 |
| 13 | `example:methods/interfaces.go` | `methods/9` | `2530ef039212284377a46fe1063db6206d8db3a42a8138c6eed44275bb7eb10b` <br> `5879a71a6159014671192e1e85320489cdc73700c17ec903b9cf363da2e318ee` | 复用 011 | Abser 的 MyFloat、*Vertex 与 Vertex 区分对应源码中的编译示范。 |
| 14 | `example:moretypes/append.go` | `moretypes/15` | `655ee5085fec61bcb38c9f029741bb1a06a414f94b8b36ed0362055b0d6b10bb` <br> `94d5c2878fb7f6d21f50a9961b196942cd4ca73564e3f853ffa0ff361b305a03` | 复用 011 | append 可用于 nil、按需增长、可追加多个元素，和切片教学一致。 |
| 15 | `example:moretypes/exercise-fibonacci-closure.go` | `moretypes/26` | `a04ba02819628af3c95c045330a5ce733f9f182e755e6ba74e78c0aea602530c` <br> `1ec4b47beb1768dfd102b64d67b14dba067b36805fb1a699ae64fd76d8049f0d` | 复用 011 | 返回一个再返回 int 的函数，符合闭包练习。 |
| 16 | `example:moretypes/pointers.go` | `moretypes/1` | `bbc4a25d868979e959aa383f0de7894135e7f8ae4b2d766e653a033178a9a378` <br> `1e4746e0f45fbf670110c4f34f4b6fcf25452b163e2c91d79755e15a369588bf` | 复用 011 | p 先后指向 i 和 j，中文位置对应取值、设置和间接除法。 |
| 17 | `example:moretypes/slice-len-cap.go` | `moretypes/11` | `b2e5f7a96c8a04998c150ebe6ce344bc198db8b18f4826e6a85ff75ae3033f98` <br> `46819860d2bf3a99eb124948e4169f612c1987c05a7f0e3e8522a895c6ecc2d7` | 复用 011 | 重新切片归零长度、扩展和跳过前两项与 len/cap 课程一致。 |
| 18 | `example:moretypes/slices-of-slice.go` | `moretypes/14` | `545cde9f9bc3ec940adbdcac0a801f5e834b6ee3cd5bf1b780f6f81d556562b3` <br> `51279a906ccd7a630bed63f289e057d236301ff4a21e9308fa29fe4acf9e1de2` | 复用 011 | 井字棋初始化与轮流落子注释对应实际切片和程序。 |
| 19 | `example:moretypes/struct-literals.go` | `moretypes/5` | `c54fd1b039d00a926550fd74ac26c6ed6388c8ca6fe043e64ebdaad921ba2761` <br> `7d209a9cdd6f69f0bb249ababce7cbe62df1855da959a92665e50275649e3d27` | 复用 011 | 四个字面量注释分别覆盖命名、默认零值及指针身份。 |

## Stage A 完成状态

`F01=CLOSED` · `F02=CLOSED` · `F03=CLOSED` · `F04=CLOSED` · `F05=CLOSED` · `F06=CLOSED` · `F07=CLOSED`

250 项当前非 TU 资产和 122 项 TU 组合上下文均已覆盖。F05 尚存的两个实例关闭，前次六项 CLOSED 结论仍成立，新增阻断数为 0。Stage A 通过。正式路径为 `data/locale-surface-reviews/zh-CN/20261220-zh-CN-tour-current-surface-012.md`。Preview 仍保留操作方占位符。010 和 011 的 failed 原件各自保留。

STOP=before-tour-surface-record-a
