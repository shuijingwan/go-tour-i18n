# en-GB Tour Locale Surface Review · Stage A

| 字段 | 结果 |
| --- | --- |
| project | shuijingwan/go-tour-i18n |
| content package / locale | tour-v1 / en-GB |
| review ID | 20261229-en-GB-tour-surface-full-rereview-001 |
| reviewer / session | Independent Reviewer / chatgpt-work-en-GB-reviewer-20261228-001 |
| date | 2026-12-29（Asia/Shanghai） |
| actual model / effort | GPT-6.2 Sol / Extra High (xhigh)，依据维护者在本 Reviewer 会话的模型选择器核实 |
| reviewed commit | 3f6532cc46317e1941ee88aa81ce8094ff42ee55（维护者报告的导出 Git HEAD） |
| production state | live（维护者提供的本轮状态） |
| Stage A decision | failed |
| preview acceptance | NOT_RUN，本次无 preview release 或环境验收记录 |
| production verification | NOT_RUN，本次未读取公网实测或生产 release receipt |
| HUMAN acceptance | NOT_RUN |
| REMOTE_CALLS_USED | 0（项目远程调用 / RDC） |

审核身份以 ZIP 冻结的工作树输入和 package 为准，覆盖维护者说明的未提交语言资产。导出 HEAD 用于追溯。本会话承担独立语言判断，没有参与本轮候选生成或读取 Generation 自评。结论使用本轮冻结输入。

## Mandatory Preflight 与正式身份

**DOCS_CHECK = PASS · DOCS_READ = 8/8 · INPUT_GATE = PASS · MISSING = none。** 当前性依据为 Maintainer Local Terminal 本轮正式 `stage bundle-prepare --task tour-surface` 的 PASS。

| 传输成员 | 字节 | 实际 SHA-256 |
| --- | --- | --- |
| `manifest.json` | 2314 | `475f050c9227c6215f66a8cc1d5daa3b771df9d63ffb5a1765288da999e5f43f` |
| `surface-review.json` | 755681 | `215df3697b1d7398ea638950c0ae6a3671480e3560e2078af9a23a4d4669d12e` |
| `machine/language-review-candidates.json` | 205093 | `961e16b7f815d5efba0b0e81a7e75fd680646a45503d97aa708c21a8a99ab9b8` |
| `en-GB-tour-surface-full-rereview-001.zip` | 1288419 | `906ceb6a4a2288aaddbf169f84c534eab603a7065bbba1cc8d329cebfca2cf05` |

ZIP CRC、唯一成员路径、完整成员枚举与 SHA-256 均已核验。Schema v2 通过 package、language-attention 和 authority 的路径和哈希声明列出预期成员，实际集合为 manifest 加 10 个被声明成员。Bundle kind 为 `go-tour-i18n/locale-surface-review-reviewer-bundle`，package kind 为 `go-tour-i18n/locale-surface-review-package`，均为 en-GB。Course Metadata schema 为 2。内嵌与独立成员中的 attention 对象一致，manifest coverage 与实际资产集合及 package coverage 相符。

| 已完整读取的 authority | 字节 | 实际 SHA-256 |
| --- | --- | --- |
| `docs/LANGUAGE_DEFECT_EXHAUSTION.md` | 24112 | `fdc1e955f847463f6ab661360aa3e50f193db74e3e6b95d323ce022e8f90d071` |
| `AGENTS.md` | 29102 | `2191ba49ff53913415d54e3d4c6cdcbbf41e94d11df771af895191f707230afc` |
| `docs/WORKFLOW_HANDOFF.md` | 69731 | `ab381d0471ed5c6f406395f4151a3ca5616acc72f13ad6455f162cb365d3ebf6` |
| `docs/CHATGPT_LANGUAGE_GENERATION.md` | 41321 | `b088d54acbfed7f77b313ce5ff6b083dc007202221cfa89960fb391609ed9157` |
| `docs/COURSE_SEO_METADATA.md` | 44264 | `414c73a7bc18b5e0899276752be7523c05613b19696c79f8cd4b84bae0ad1578` |
| `docs/GLOSSARY_REVIEW.md` | 16907 | `cd451401ae80effa89dde2df2352dc0a35d36612119f7e370e6f79b11efdf884` |
| `docs/LOCALE_SURFACE_REVIEW.md` | 39459 | `ee3691a6d654b2cd2d38d5122c78af2f5cf26105c384f066c7c980660acad474` |
| `docs/TRANSLATION_QUALITY_REVIEW.md` | 58471 | `7e27b718a3ad24c57e3e2e0d75a5dca87947d17ee8fd45ab2e6fc9aa314cf1be` |

同时完整读取 `surface-review.json`、`machine/language-review-candidates.json`，以及包内的 glossary 全文、UI、Article、完整 Page 和 Example source/target、Other source/context 与 UI references。当前 glossary 的 49 条规则包括 mandatory 8、preferred 39、forbidden 0、keep 2；在对应正文与 UI 语境核对了地区词形、项目名和技术标识边界。

| 工作树输入身份 | SHA-256 |
| --- | --- |
| `internal/tour/ui/en.json` | `043e10aa707ddf51693649a9850d4e8bd6aa922ff1d6d69a9acce94cc7169548` |
| `internal/tour/ui/en-GB.json` | `69a872e0c69192f1fd3c765867f46a79dd53e8964302cc5a4c2ac5f41e94d419` |
| `locales/en-GB/glossary.yaml` | `bd6ef61add6de5c6f56372d24eee09c0cf581c39a39ee353a8007dd87014393a` |
| `locales/en-GB/article-metadata.json` | `e664713d9fa2c82e54e1a955441cac1db953ed313bad04776ae9102187d910c8` |
| `locales/en-GB/course-metadata.json` | `aa13c416e38a243df00bcbbbc5660b4a3b8780130a5970137ce3bad7e8a261b7` |
| `data/course-seo/source-descriptions.json` | `2e05772604e50ea88ac16a32a86530dc36b0c739216cfe25780aaec097f37889` |
| `共享英文 Course SEO current review authority` | `8bf841f6a3deb590348ab1f625291f9c4f733e8981dfd3e81d9cdb80cf500d46` |
| `正式 Tour catalog/source identity` | `649ffa97875e8f54eb2c77f4fd82eb1d9ee73d9c8a532a82dbd3522560ee3871` |
| `internal/tour/languages.go` | `4d25c9c1883b1475b14a4f2b90c9d4acde272da263881e1d6e9f1c8bfc0fd345` |
| `language registry 和 locale profile 投影` | `5b6c45203c06d9d582fc391331a659124239b653184dfd1ba3936a2faede3959` |
| `internal/tour/project.go` | `a38fdfd1e577cdfc8f28edae0a8a6b97cb0cff03ed00967b221982310bda3f5e` |
| `internal/tour/seo.go` | `dc09d40a9c4a0d3aa9f9699b85a684feb104cb3642b71bca1f08750220397a64` |
| `Production public identity 投影` | `6a4d6fbb18e3aa791c33fac95760db9e7ebd9da2212985cefbc277d3ae1eb78b` |
| `locales/en-GB/locale.json` 的 attention 绑定 | `34ecc9edffe066d3919898e7021664be2ad64b5e53122c3ade21b03983fa7b28` |
| language attention implementation identity | `9d3448e203a36c0eb2b9406c642a4cf2ccbc6609d59323b8a059ff76d26265f7` |

作为投影封装的仓库整文件身份取自冻结导出器。内嵌 glossary、22 个 Other source、103 组 Page source、ready target 和 canonical description 的 SHA-256 均已回算核对。103 个公开 route 均唯一。96 个保留先前 glossary provenance 的 Course SEO 条目及 7 个采用当前 glossary provenance 的条目均以当前完整 glossary 重作判断。

Production public identity 为 `en-GB`、`en-gb-go-dev.shuijingwanwq.com`、`https://en-gb-go-dev.shuijingwanwq.com/`。稳定 public identity 投影已回算，SHA-256 与工作树身份表一致。

## 全量覆盖

| 资产或组合上下文 | 应审 | 实审 | 本轮结果 |
| --- | --- | --- | --- |
| UI catalog | 118 | 118 | 113 plain，5 rich；F01–F03 |
| Article metadata | 7 | 7 | 7 组完整 title/subtitle；无本地阻断 |
| Course SEO | 103 | 103 | 103 组完整 source、canonical description、ready target、localized description；F04–F07 |
| Other surfaces | 22 | 22 | 22 组 source_text、context、path 与消费关系；关联位置见分项 |
| TU Page 组合上下文 | 103 | 103 | 与 Course SEO 及导航合并逐页记录 |
| TU Example 组合上下文 | 19 | 19 | 完整 source 和候选结合课堂任务检查 |
| Language attention | 420 | 420 | 回到完整资产判定，各类详见专节 |

资产和组合上下文覆盖计数合计 372，未审核 0。Course SEO 和 TU Page 的语义判断分别计数。源与目标相同的内容也逐项检查。按 plain、rich、Present、Go 注释及实际可见 runtime 语境判定。未发现须回流 TranslationUnit 的本地缺陷。

## `/tour/list` 专项

**TOUR_LIST_REVIEW_RESULT = failed（F01、F02）。** 以 `internal/tour/tour.go:212–241`、`_content/tour/static/js/controllers.js:12–17`、`_content/tour/static/js/values.js:15–41` 和 `_content/tour/static/partials/list.html:4–15` 核对组成。`tour.list_heading` 是 H1，`tour.list_title` 是独立目录标题，`tour.list_description` 是目录 SEO 描述。三项与课程入口及 canonical `/tour/list` 的用途相符。

| module title / description 的 key 前缀 | 按实际顺序显示的 Article | 组合结论 |
| --- | --- | --- |
| `module.using_tour` | welcome.article | 标题与导览相符，Go 链接名及目标相符；F02 |
| `module.basics` | basics.article、flowcontrol.article、moretypes.article | 标题适用，三课顺序与正文一致；F01 |
| `module.methods` | methods.article | Methods and interfaces 与 Article 及正文匹配 |
| `module.generics` | generics.article | Generics 与类型参数课程匹配 |
| `module.concurrency` | concurrency.article | Concurrency 与 goroutine/channel 课程匹配 |

核对七份 Article 的标题和副标题、lesson href、导航层级与课程先后、Go 富文本链接，以及服务端 metadata 与 Angular 目录切换。本结论基于冻结模板与运行时来源的静态组合。

## 正式 findings（issues）

### F01 Basics 卡片两段文案缺少完整的语法衔接

- **归属与类别**　项目自有共享英文 UI，en-GB 继承。可见文案句法和教学引导。
- **定位与范围**　`internal/tour/ui/en.json`、`internal/tour/ui/en-GB.json` → `module.basics.description`；`_content/tour/static/partials/list.html` 第 8–15 行；`_content/tour/static/js/values.js` 第 22–26 行。
- **source / target 依据**　source 与 target 均为 `<p>The starting point, learn all the basics of the language.</p><p>Declaring variables, calling functions, and all the things you need to know before moving to the next lessons.</p>`。运行时将其作为 Basics 的独立两段说明，下接 `basics`、`flowcontrol`、`moretypes` 三个条目。
- **影响**　首段以逗号把名词短语与祈使句硬接在一起，第二段是脱离主句的主题片段。两段作为项目自有的公开课程简介，读者会遇到两处未完成的句法衔接，第二段列出的学习内容与前一段的关系也没有落在句子上。
- **同类扫描**　同类扫描覆盖全部五个 rich 模块描述、各自后接的七个 Article 条目、目录标题和简介；该句法问题的完整实例是本 key 的两个段落。另有不同结构的未完成引导见 F02。
- **修订条件**　在共享英文与 en-GB 对应 key 中使两段组成完整、自然的课程导语，保持 Basics 涵盖的入门范围和现有 rich 文本合同。本项修订范围为卡片文案。

### F02 导览卡片承诺枚举 Go 特性，实际只接导览课程

- **归属与类别**　项目自有共享英文 UI，en-GB 继承。公开目录的相邻文案和层级语义。
- **定位与范围**　`internal/tour/ui/en.json`、`internal/tour/ui/en-GB.json` → `module.using_tour.description`；`_content/tour/static/partials/list.html` 第 8–15 行；`_content/tour/static/js/values.js` 第 16–20 行；`_content/tour/welcome.article` 根级 metadata。
- **source / target 依据**　两套 UI 均以 `The tour covers the most important features of the language, mainly:` 结束。卡片紧接 `Welcome!`，其 Article 副标题说明导航与运行代码。Basics、Methods and interfaces、Generics 与 Concurrency 均为后续同级卡片。
- **影响**　`mainly:` 要求同一卡片接上具体语言特性的清单，唯一子条目却是如何使用课程。可见列表将整个 Tour 的语言特性与当前导览模块的教学任务混在一起。
- **同类扫描**　读完五个卡片描述与实际子条目顺序，核对目录的 heading、title、description 与两个导航入口。该悬空枚举仅出现于 `module.using_tour.description`；其他卡片没有同样的跨层级指代。
- **修订条件**　使段尾与导览卡实际用途及下接课程匹配，保留 `Go programming language` 的链接名与 `https://go.dev` 链接目标。本项修订范围为导览卡片文案。

### F03 首页将整个 release 表述为 Present 的解析对象

- **归属与类别**　项目自有共享英文 UI，en-GB 继承。项目流程技术说明。
- **定位与范围**　`internal/tour/ui/en.json`、`internal/tour/ui/en-GB.json` → `site.validation_present`；`_content/tour/template/home.tmpl` 第 60–65 行；`internal/tour/tour.go` 的 `.article` 装载及 `present` 解析/渲染分支。
- **source / target 依据**　两套 UI 均为 `Each release is parsed with present.`。首页在 Page 单元、结构、渲染及 Example 校验旁展示这句话。`site.workflow_review` 的正文明确把解析对象称为 `present content`，`site.workflow_publish` 则把发布件作为另外的构建结果。
- **影响**　公开说明把发布件本身说成 Present 格式输入，读者会误解教程源内容解析的对象及其所处流程。
- **同类扫描**　已对照首页 `site.validation_*` 全部条目、`site.workflow_*` 的检验及发布说明和实际 `present` 消费。此项是唯一把整个 release 当作 parser 输入的可见文案。
- **修订条件**　使共享英文和 en-GB 说明明确指出 Present 所解析的教程内容，保留逐发布检查的语境。本项修订范围为当前流程说明 key。

### F04 短变量声明描述混淆隐式类型和声明本身

- **归属与类别**　项目自有共享英文 Course SEO，en-GB 忠实继承。Go 技术语义偏差。
- **定位与范围**　`data/course-seo/source-descriptions.json` 和 `locales/en-GB/course-metadata.json` 的 Page ID `basics/10`，route `/basics/10`；`_content/tour/basics.article` 的 `Short variable declarations`。
- **source / target 依据**　canonical 和 localized description 都写 `inside functions, where implicit var declarations are permitted`。冻结 Page source 的首段写 `in place of a var declaration with implicit type`，其中 `var` 是显式的声明形式，省略的是类型。Page target 保留该区别。
- **影响**　搜索摘要给学习者引入一种所谓隐式 `var` 声明，并把它描述成函数作用域的许可条件，掩盖了 `:=` 与由初始化值推断类型的 `var` 声明之间的实际关系。
- **同类扫描**　同类扫描覆盖 103 页的 Go 规则描述；重点对读 `/basics/7`–`/basics/16`、`/flowcontrol/6`、`/flowcontrol/7` 的声明、类型和作用域。只有本页将省略类型改写为隐式声明，另外的技术范围问题分列 F05、F06。
- **修订条件**　先在共享英文 Course SEO 流程修正语义，明确函数内的短变量声明和省略显式类型的 `var` 声明之间的关系；en-GB 随正式共享语义更新。正文历史措辞的反馈见上游章节。

### F05 类型推断描述把正文三个示例扩成通用的默认类型分类

- **归属与类别**　项目自有共享英文 Course SEO，en-GB 忠实继承。Go 技术规则的无依据泛化。
- **定位与范围**　`data/course-seo/source-descriptions.json` 和 `locales/en-GB/course-metadata.json` 的 Page ID `basics/14`，route `/basics/14`；`_content/tour/basics.article` 的 `Type inference`。
- **source / target 依据**　canonical 与 localized 均称 `chooses default types for untyped numeric constants based on whether they are integers, floating-point numbers, or complex numbers`。正文给 `42`、`3.142`、`0.867 + 0.5i` 三个例子，且用 `may be`。Go 还有 untyped rune constant，其默认类型为 `rune`，因此描述的三分法无法覆盖所声称的整个类型范围。
- **影响**　读者会把三个展示用例理解为未定类型数值常量的完整分类，并对字符常量的默认类型和常量种类形成错误推断。
- **同类扫描**　103 页全量语义范围对照，重点覆盖 `/basics/9` 和 `/basics/11`–`/basics/16` 的类型、数值和常量条目；其中只有 `/basics/14` 把这三个默认类型的例子写成通用分类。
- **修订条件**　先在共享英文 Course SEO 将表述限定为正文展示的默认类型用例，或用与本课范围相符且技术准确的概括。en-GB 应随修订后的 canonical 同步。

### F06 接口描述将方法签名概括为所有接口的定义

- **归属与类别**　项目自有共享英文 Course SEO，en-GB 忠实继承。Go 技术范围及正文对齐。
- **定位与范围**　`data/course-seo/source-descriptions.json` 和 `locales/en-GB/course-metadata.json` 的 Page ID `methods/9`，route `/methods/9`；`_content/tour/methods.article` 的 `Interfaces`，例 `methods/interfaces.go`。
- **source / target 依据**　两种 description 都以 `Define interfaces as sets of method signatures` 开头。正文沿用上游旧式简介，实际示例是方法接口 `Abser`，通过 `Vertex` 与 `*Vertex` 的 method set 差异展示实现关系。当前 Go 的接口定义涉及 type set，并可含非方法类型元素。
- **影响**　项目自己的摘要将特定教学例泛写成现行 Go 接口的通用定义，也无法与课程的 type-constraint 语境一致。第二句 receiver 的示例范围有依据。
- **同类扫描**　检查全部 103 页中关于接口和约束的描述，尤其 `/methods/1`–`/methods/16`、`/methods/17`、`/methods/21`、`/methods/24`、`/generics/1`。其余描述没有同一通用定义断言。
- **修订条件**　先在共享英文 Course SEO 将概述绑定到本页的基本方法接口和 receiver 示例，随后更新 en-GB 对应描述。上游正文问题独立交回。

### F07 两处课程完成页的 SEO 添加了正文没有的操作

- **归属与类别**　项目自有共享英文 Course SEO，en-GB 忠实继承。导航语义，新增用户操作。
- **定位与范围**　`data/course-seo/source-descriptions.json` 和 `locales/en-GB/course-metadata.json` 的 Page ID `basics/17`、`generics/3`，routes `/basics/17`、`/generics/3`；各自 `.article` 的 `Congratulations!` 段。
- **source / target 依据**　`basics/17` 的两个描述均说 `Mark the end of the current lesson, then return`，`generics/3` 均说 `Acknowledge completion of the lesson before returning`。两页 source 和 target 只有 `You finished this lesson!`，后接返回 modules 或前往 next lesson 的可选链接。
- **影响**　完成是已有状态，两条描述却以祈使语气引入标记或确认，并把它放在导航动作之前。读者可能预期有未出现的完成操作或前置步骤。
- **同类扫描**　覆盖全部 103 页的导航与动作说明，并逐项核对六个完成页 welcome/3、basics/17、flowcontrol/14、moretypes/27、methods/26、generics/3 及最终延伸阅读页 concurrency/11。其他完成页以完成状态或选择下一步为语境，最后一页提供延伸资源。两个实际增加动作的实例已全部列出。
- **修订条件**　先在共享英文 Course SEO 修改这两个 exact Page ID，保留完成状态及可选导航的原意。再依新的 canonical 更新 en-GB 对应项。本项只涉及两条描述。

F01–F03 对应三个 UI key。F04–F07 涉及五个 Course SEO Page ID，归属共享英文 canonical description；en-GB 忠实保留了当前共享语义。

## UI catalog 逐项记录

每项对读完整 source 与 target。三个明确的英式词形变化为 `site.how_it_works_intro`、`site.no_affiliation`、`site.workflow_publish`；其余 115 项文本相同。五个 rich key 的标签与链接、plain key 的词形及占位符均在消费语境复核。

| UI key | 类型 | 结论 | 核对依据 |
| --- | --- | --- | --- |
| `editor.format` | plain | 通过 | 格式化按钮与 Format 术语一致 |
| `editor.imports` | plain | 通过 | 导入选项标签对应格式化请求 |
| `editor.kill` | plain | 通过 | 运行时中止动作名清楚 |
| `editor.off` | plain | 通过 | 开关关闭与 Imports、Syntax 组合成立 |
| `editor.on` | plain | 通过 | 开关开启与对应控件组合成立 |
| `editor.reset` | plain | 通过 | 重置当前文件，标签与教学提示一致 |
| `editor.run` | plain | 通过 | 启动当前示例，标签与教学和目录入口一致 |
| `editor.syntax` | plain | 通过 | 语法开关标签明确 |
| `error.not_found` | plain | 通过 | 404 状态与未找到页面相符 |
| `execution.build_failed` | plain | 通过 | Go 构建失败系统输出，项目名保持 |
| `execution.communication_error` | plain | 通过 | 远端通信失败与 AJAX 错误分支相符 |
| `execution.exited` | plain | 通过 | 正常退出独立句，状态不重复 |
| `execution.exited_with_status` | plain | 通过 | {status} 保留，插入后显示退出状态 |
| `execution.test_failed` | plain | 通过 | {count} 保留，单个失败采用单数 |
| `execution.tests_failed` | plain | 通过 | {count} 保留，多个失败采用复数 |
| `execution.tests_passed` | plain | 通过 | 复数 tests 对应测试全通过 |
| `execution.timed_out` | plain | 通过 | 超时说明与退出分支一致 |
| `execution.vet_failed` | plain | 通过 | Go vet 技术身份保留 |
| `execution.waiting` | plain | 通过 | 等待远端，状态与运行和格式化共用 |
| `feedback.context` | plain | 通过 | 反馈正文的语境字段标签 |
| `feedback.issue_body` | plain | 通过 | 备用 issue 正文说明标题及可选代码 |
| `feedback.issue_title` | plain | 通过 | 备用 GitHub 预填标题，路径及括号提示保留，当前使用项目 Issues |
| `feedback.open` | plain | 通过 | 当前反馈按钮及无障碍名称说明去向 |
| `footer.development_log` | plain | 通过 | 页脚开发日志链接，标题简明 |
| `footer.github` | plain | 通过 | 品牌大小写及资源标签保持 |
| `footer.home` | plain | 通过 | 页脚返回项目首页 |
| `footer.unofficial` | plain | 通过 | 维护者与非官方身份可辨 |
| `header.about_project` | plain | 通过 | 项目说明入口与首页语义对应 |
| `image.equivalent_binary_trees` | plain | 通过 | 两棵树的节点、次序和重复值在文本中可辨 |
| `module.basics.description` | rich | F01 | F01 两段 Basics 卡片存在语法连接缺口 |
| `module.basics.title` | plain | 通过 | 与三份基础课 Article 分组对应 |
| `module.concurrency.description` | rich | 通过 | goroutines、channels 与并发模块内容对应 |
| `module.concurrency.title` | plain | 通过 | 并发模块标题与文章一致 |
| `module.generics.description` | rich | 通过 | type parameters、functions、structs 与两节正文对应 |
| `module.generics.title` | plain | 通过 | 与泛型模块及 Article 一致 |
| `module.methods.description` | rich | 通过 | methods、interfaces 的学习目标和课程对应 |
| `module.methods.title` | plain | 通过 | 与同名 Article 和正文一致 |
| `module.using_tour.description` | rich | F02 | F02 Go 链接保留，末尾 mainly: 的承诺未被实际列表满足 |
| `module.using_tour.title` | plain | 通过 | 对应导览课而非语言特性模块 |
| `navigation.next_page` | plain | 通过 | 前往下一页且最后一页可能进入下一课 |
| `navigation.previous_page` | plain | 通过 | 上一页标签与反向导航对应 |
| `site.architecture_languages` | plain | 通过 | 共享工程、各语言资产边界表述明确 |
| `site.architecture_playground` | plain | 通过 | 远端 Playground 与本地端点相区别 |
| `site.architecture_title` | plain | 通过 | 架构标题与下方说明匹配 |
| `site.architecture_upstream` | plain | 通过 | 官方 commit 与 source baseline 关系清楚 |
| `site.browser_title` | plain | 通过 | 历史 Tour 项目名和维护者用于项目浏览器标题 |
| `site.community_version` | plain | 通过 | 社区版本与官方链接区分 |
| `site.continue_learning` | plain | 通过 | go.dev 去向明确 |
| `site.continue_learning_description` | plain | 通过 | 文档、标准库、规范与学习延伸语境一致 |
| `site.continue_learning_title` | plain | 通过 | 继续学习区标题与下一段配合 |
| `site.course_pages` | plain | 通过 | 页面数量标签对应课程页而非 Example |
| `site.current_language` | plain | 通过 | 语言选择状态清楚 |
| `site.current_projects` | plain | 通过 | 当前翻译项目区标题和链接相符 |
| `site.development_environment` | plain | 通过 | 环境区说明标题 |
| `site.development_log` | plain | 通过 | 历史 Tour 项目名和 Development log 组合明确 |
| `site.enter_tour` | plain | 通过 | 首页按钮进入 Tour |
| `site.environment` | plain | 通过 | 运行环境标签与值构成 |
| `site.how_it_works` | plain | 通过 | 流程说明区标题 |
| `site.how_it_works_intro` | plain | 通过 | localisation 的英国拼写，句义忠实 |
| `site.intro` | plain | 通过 | 社区项目及首个语言的历史说明 |
| `site.issue_feedback` | plain | 通过 | GitHub Issues 品牌和链接目的 |
| `site.language_versions` | plain | 通过 | 语言列表区标题 |
| `site.latest_release` | plain | 通过 | 当前发布信息标签 |
| `site.no_affiliation` | plain | 通过 | authorised 为英式写法，保持三项非隶属声明 |
| `site.official_upstream` | plain | 通过 | 官方上游项目标签 |
| `site.official_version` | plain | 通过 | 与社区站点有明确区分 |
| `site.open_official_tour` | plain | 通过 | 官方课程入口动作名清楚 |
| `site.operations_note` | plain | 通过 | may display 保留条件，属于运营说明 |
| `site.project_links` | plain | 通过 | 导航聚合区标题 |
| `site.project_status` | plain | 通过 | 状态和展示字段匹配 |
| `site.source_code` | plain | 通过 | 代码源链接用途明确 |
| `site.start_learning` | plain | 通过 | 课程入门入口 |
| `site.title` | plain | 通过 | 历史 Tour 范围的项目全称稳定 |
| `site.tour_description` | plain | 通过 | interactive introduction 对应课程定位 |
| `site.translation_validation` | plain | 通过 | 验证区标签 |
| `site.translation_validation_intro` | plain | 通过 | 发布前检查与保持官方教学意图的说明 |
| `site.unofficial` | plain | 通过 | 署名和非官方身份 |
| `site.upstream_baseline` | plain | 通过 | 上游基线字段对应 commit |
| `site.upstream_commit_time` | plain | 通过 | 时间字段与 locale profile 组合 |
| `site.validation_examples` | plain | 通过 | 可翻译自然语言注释与保护示例区分 |
| `site.validation_page_unit` | plain | 通过 | 完整 Page 为翻译单元，流程用语一致 |
| `site.validation_present` | plain | F03 | F03 将 present 的解析对象写成整个 release |
| `site.validation_render` | plain | 通过 | Rendered pages 区分呈现和发布 |
| `site.validation_structure` | plain | 通过 | 结构校验对象与官方正文一致 |
| `site.workflow_process` | plain | 通过 | 质量审核、ready 和发布阶段对应 |
| `site.workflow_publish` | plain | 通过 | localised 的英国拼写；canonical ready、projection 和发布语义保留 |
| `site.workflow_review` | plain | 通过 | present、render 和 Example 的验证对象分开 |
| `site.workflow_title` | plain | 通过 | TranslationUnit 技术对象保持 |
| `site.workflow_units` | plain | 通过 | Page、present.Section 和 .go 技术身份清楚 |
| `support.address` | plain | 通过 | 对应收款地址字段 |
| `support.advertising_title` | plain | 通过 | 运营广告提示标题 |
| `support.asset` | plain | 通过 | 资产字段与 Network 分列 |
| `support.copied` | plain | 通过 | 复制操作的完成反馈简洁 |
| `support.copy_address` | plain | 通过 | 与 Address 和复制反馈相配 |
| `support.copy_reference` | plain | 通过 | 与 Support reference 和复制反馈相配 |
| `support.copy_uid` | plain | 通过 | 与 UID 及复制反馈相配 |
| `support.intro` | plain | 通过 | 自愿支持和维护目的语义明确 |
| `support.minimum_deposit` | plain | 通过 | 接收方最低限额标签清楚 |
| `support.network` | plain | 通过 | 网络字段与资产字段互补 |
| `support.platform_help` | plain | 通过 | 同平台 UID 转账说明与字段一致 |
| `support.platform_title` | plain | 通过 | 可选的平台内转账区标题 |
| `support.reference_help` | plain | 通过 | reference 的用途及条件保留 |
| `support.reference_label` | plain | 通过 | 支持识别标签与复制操作配套 |
| `support.section_title` | plain | 通过 | 运营成本及支持章节标题 |
| `support.translation_title` | plain | 通过 | 特定语言版本的自愿支持范围 |
| `support.uid` | plain | 通过 | 平台 UID 缩写保持 |
| `support.usdc_network_only` | plain | 通过 | USDC 与 Base 保持，限定语清楚 |
| `support.usdt_network_only` | plain | 通过 | USDT 与 Tron 和 TRC20 保持，限定语清楚 |
| `support.wrong_network_warning` | plain | 通过 | may 保留资产或网络选错的后果 |
| `theme.dark` | plain | 通过 | 深色主题选项 |
| `theme.light` | plain | 通过 | 浅色主题选项 |
| `theme.system` | plain | 通过 | 跟随系统的主题选项 |
| `theme.toggle` | plain | 通过 | 切换主题的无障碍名称和动作相符 |
| `toc.title` | plain | 通过 | TOC 按钮、页边导航和结束出口的名称一致 |
| `tour.list_description` | plain | 通过 | 目录 SEO 简述列出 modules 和 lessons |
| `tour.list_heading` | plain | 通过 | 可见欢迎题，句首与 Go 专名正常 |
| `tour.list_title` | plain | 通过 | 浏览器标题说明目录用途和官方课程名 |
| `tour.title` | plain | 通过 | 课程名保留并区别项目名 |

## Article metadata 逐项记录

| Article | 正式 source 路径 | 结论 | title / subtitle 与课程核对 |
| --- | --- | --- | --- |
| `basics.article` | `_content/tour/basics.article` | 通过 | 包、变量、函数标题和基础课程描述与 Basics 卡片及三课层级一致 |
| `concurrency.article` | `_content/tour/concurrency.article` | 通过 | concurrency constructions 与 goroutine/channel 正文范围一致 |
| `flowcontrol.article` | `_content/tour/flowcontrol.article` | 通过 | for、if、else、switch、defer 均保留，课程序与流控制模块相合 |
| `generics.article` | `_content/tour/generics.article` | 通过 | type parameters 与泛型函数和泛型类型教学相符 |
| `methods.article` | `_content/tour/methods.article` | 通过 | methods、interfaces 术语一致；behaviour 为适当英式用词 |
| `moretypes.article` | `_content/tour/moretypes.article` | 通过 | structs、arrays、slices、maps 在副标题和课程结构中齐全 |
| `welcome.article` | `_content/tour/welcome.article` | 通过 | 标题与导览用途相符；副标题冒号属忠实保留的上游标点 |

## 103 页 Course SEO 与 Page 组合上下文逐项记录

每行由 Page ID、route 和 package 中的四段全文定位。分别检查英文描述与英文正文、localized description 与 canonical 授权及当前目标正文，并核对目标正文与文章、导航、示例和 glossary 的组合。五个 SEO 页有共享描述问题。103 个 Page 组合上下文已全部复核。该列是 Stage A 上下文记录。

| Page ID | Route | Course SEO | TU 组合 | 核对依据 |
| --- | --- | --- | --- | --- |
| `welcome/1` | `/welcome/1` | 通过 | 已审核 | 编辑、运行、Format 和键盘快捷键均有正文依据 |
| `welcome/2` | `/welcome/2` | 通过 | 已审核 | 14 语言指正文列出的入口，Next 和 PageDown 同步保留 |
| `welcome/4` | `/welcome/3` | 通过 | 已审核 · U01 | 本机独立 Tour 安装及离线目的对应；Page ID 与公开 route 有意错位 |
| `welcome/5` | `/welcome/4` | 通过 | 已审核 | sandbox、确定性时间及资源限制对应 Playground 正文 |
| `welcome/3` | `/welcome/5` | 通过 | 已审核 | 祝贺及目录或下节均有链接，旧 Page ID 的 route 正确 |
| `basics/1` | `/basics/1` | 通过 | 已审核 | package main 和导入路径对应两个包的例子；organised |
| `basics/2` | `/basics/2` | 通过 | 已审核 | 分组导入的括号及推荐地位；parenthesised |
| `basics/3` | `/basics/3` | 通过 | 已审核 · U02 | 首字母大小写及包外可见性，保留 identifier 范围；capitalisation |
| `basics/4` | `/basics/4` | 通过 | 已审核 | 参数名后放类型，支持零个到多个，教学例同一范围 |
| `basics/5` | `/basics/5` | 通过 | 已审核 | 相邻同类型参数，合并写法的边界准确 |
| `basics/6` | `/basics/6` | 通过 | 已审核 | 交换两个 string 的函数确实返回两个结果 |
| `basics/7` | `/basics/7` | 通过 | 已审核 | 命名结果及 naked return 对可读性的双向影响保留 |
| `basics/8` | `/basics/8` | 通过 | 已审核 | var 的包级与函数级作用域和 name-before-type 对应 |
| `basics/9` | `/basics/9` | 通过 | 已审核 | 带 initializer 的 var 推断，initialise、initialiser 符合地区写法 |
| `basics/10` | `/basics/10` | F04 | 已审核 · U03 | F04 隐式类型被写成 implicit var declarations；Page 仍对应原意 |
| `basics/11` | `/basics/11` | 通过 | 已审核 | 基本类型和整数位数提示；byte、rune 技术标识不改 |
| `basics/12` | `/basics/12` | 通过 | 已审核 | 数值零、false、空字符串，无 initializer 时成立；uninitialised |
| `basics/13` | `/basics/13` | 通过 | 已审核 · U04 | 正文示例是 numeric 转换；SEO 用 numeric 限定说明 |
| `basics/14` | `/basics/14` | F05 | 已审核 · U05 | F05 共享描述将三个示例变成通用分类，正文旧表述另列 |
| `basics/15` | `/basics/15` | 通过 | 已审核 | const 可声明列出的常量，:= 禁用条件保留 |
| `basics/16` | `/basics/16` | 通过 | 已审核 | 高精度数值常量，未定类型由使用语境决定 |
| `basics/17` | `/basics/17` | F07 | 已审核 | F07 目录和下节两条可选链接，正文无额外标记动作 |
| `flowcontrol/1` | `/flowcontrol/1` | 通过 | 已审核 | for 的 init、condition、post、作用域与花括号均对应；initialisation |
| `flowcontrol/2` | `/flowcontrol/2` | 通过 | 已审核 | 省略 init 和 post 保留 condition，条目配合上一页；initialisation |
| `flowcontrol/3` | `/flowcontrol/3` | 通过 | 已审核 | 仅条件时连分号省略，while 只作类比；initialisation |
| `flowcontrol/4` | `/flowcontrol/4` | 通过 | 已审核 | 省略 condition 的无限循环，与示例注释相符 |
| `flowcontrol/5` | `/flowcontrol/5` | 通过 | 已审核 | 条件无需括号、语句块要花括号 |
| `flowcontrol/6` | `/flowcontrol/6` | 通过 | 已审核 | if 的 short statement 边界延伸至该条件语句结束 |
| `flowcontrol/7` | `/flowcontrol/7` | 通过 | 已审核 | if 声明变量在其 else 分支也可用 |
| `flowcontrol/8` | `/flowcontrol/8` | 通过 | 已审核 | 平方根迭代、停止条件、初值比较均为习题任务 |
| `flowcontrol/9` | `/flowcontrol/9` | 通过 | 已审核 · U06 | switch 默认结束 case 与值不用常量或整数，对应正文 |
| `flowcontrol/10` | `/flowcontrol/10` | 通过 | 已审核 · U07 | 自上而下遇首个匹配停止，有正文示例 |
| `flowcontrol/11` | `/flowcontrol/11` | 通过 | 已审核 | 无表达式 switch 等价 switch true；if-then-else 对照成立 |
| `flowcontrol/12` | `/flowcontrol/12` | 通过 | 已审核 | defer 延后调用，立即计算参数，前后时点一致 |
| `flowcontrol/13` | `/flowcontrol/13` | 通过 | 已审核 | defer 调用栈及 LIFO 顺序符合示例 |
| `flowcontrol/14` | `/flowcontrol/14` | 通过 | 已审核 | 从完成页选择模块或下一课，与两条链接匹配 |
| `moretypes/1` | `/moretypes/1` | 通过 | 已审核 | 取址、解引用、nil 与无指针运算相符 |
| `moretypes/2` | `/moretypes/2` | 通过 | 已审核 | struct 聚合字段，范围与正文简述匹配 |
| `moretypes/3` | `/moretypes/3` | 通过 | 已审核 | 字段用点访问，对应 Vertex 示例 |
| `moretypes/4` | `/moretypes/4` | 通过 | 已审核 | 结构体指针的点表示省去显式解引用 |
| `moretypes/5` | `/moretypes/5` | 通过 | 已审核 | 具名字段顺序、部分初始化和 & 指针；initialise |
| `moretypes/6` | `/moretypes/6` | 通过 | 已审核 | 数组定长，长度是类型组成部分 |
| `moretypes/7` | `/moretypes/7` | 通过 | 已审核 | slice 指向现有数组，low 包含、high 排除 |
| `moretypes/8` | `/moretypes/8` | 通过 | 已审核 | 共享底层数组与通过其它切片观察写入一致 |
| `moretypes/9` | `/moretypes/9` | 通过 | 已审核 | slice literal 省略数组长度，与示例配合 |
| `moretypes/10` | `/moretypes/10` | 通过 | 已审核 · U08 | low 为零，high 为所切对象长度，描述明确 |
| `moretypes/11` | `/moretypes/11` | 通过 | 已审核 | len、cap 及受容量限制的 reslice |
| `moretypes/12` | `/moretypes/12` | 通过 | 已审核 | nil 零值、无底层数组、len/cap 为零；Recognise |
| `moretypes/13` | `/moretypes/13` | 通过 | 已审核 | make 分配和可另给容量对应正文 |
| `moretypes/14` | `/moretypes/14` | 通过 | 已审核 | 元素自身为切片，和 noughts-and-crosses 示例配合 |
| `moretypes/15` | `/moretypes/15` | 通过 | 已审核 · U09 | 空间不足才换更大的底层数组 |
| `moretypes/16` | `/moretypes/16` | 通过 | 已审核 | range 遍历 slice 或 map；索引加副本就 slice 而言 |
| `moretypes/17` | `/moretypes/17` | 通过 | 已审核 | 空白标识符忽略位置，单变量只取 index 的 slice 语境 |
| `moretypes/18` | `/moretypes/18` | 通过 | 已审核 | 二维 uint8 生成显示图像；正文 greyscale 保留算法和通道术语 |
| `moretypes/19` | `/moretypes/19` | 通过 | 已审核 | make 建 map，nil map 无 key 且不能增加 |
| `moretypes/20` | `/moretypes/20` | 通过 | 已审核 | map literal 每个值必须有对应 key；Initialise |
| `moretypes/21` | `/moretypes/21` | 通过 | 已审核 | 省略重复元素类型，与正文 named type 示例相符；限制的上游表述见候选 |
| `moretypes/22` | `/moretypes/22` | 通过 | 已审核 | 插入、修改、读取、删除及双返回区分缺失 |
| `moretypes/23` | `/moretypes/23` | 通过 | 已审核 | WordCount 的 map 记录每个词的次数，未增分词算法条件 |
| `moretypes/24` | `/moretypes/24` | 通过 | 已审核 | 函数可赋值、传入和返回 |
| `moretypes/25` | `/moretypes/25` | 通过 | 已审核 | 闭包引用函数体外的变量，各实例持有自己的状态 |
| `moretypes/26` | `/moretypes/26` | 通过 | 已审核 | 返回闭包产生连续 Fibonacci 数，未改练习约束 |
| `moretypes/27` | `/moretypes/27` | 通过 | 已审核 | 完成后去目录或下一课，语义无额外操作 |
| `methods/1` | `/methods/1` | 通过 | 已审核 | receiver 参数，非 class 语境；behaviour |
| `methods/2` | `/methods/2` | 通过 | 已审核 | receiver 转函数参数，示例行为等价；behaviour |
| `methods/3` | `/methods/3` | 通过 | 已审核 · U10 | 本包定义的非 struct 类型对应 receiver，旧例措辞见上游 |
| `methods/4` | `/methods/4` | 通过 | 已审核 | 指针接收者可改原值，值接收者处理副本；正文 behaviour |
| `methods/5` | `/methods/5` | 通过 | 已审核 | Abs、Scale 改为普通函数及重新编译，正文和描述 behaviour |
| `methods/6` | `/methods/6` | 通过 | 已审核 · U11 | 可寻址值的 v.Scale(5) 等价写法注明前提 |
| `methods/7` | `/methods/7` | 通过 | 已审核 | 指针调用值接收者方法的隐式解引用 |
| `methods/8` | `/methods/8` | 通过 | 已审核 | 修改值和避免大拷贝两个原因，以及一致使用接收者类型 |
| `methods/9` | `/methods/9` | F06 | 已审核 · U12 | F06 页面是基本接口及 Vertex 反例，canonical 对接口概念范围过宽 |
| `methods/10` | `/methods/10` | 通过 | 已审核 | 隐式满足接口和跨包解耦对应原文 |
| `methods/11` | `/methods/11` | 通过 | 已审核 | interface value 的 concrete type/value 对和派发语义 |
| `methods/12` | `/methods/12` | 通过 | 已审核 · U13 | 持有 nil 具体值时 interface 非 nil，可由方法处理 nil |
| `methods/13` | `/methods/13` | 通过 | 已审核 | nil interface 缺两部分，调用产生运行时错误 |
| `methods/14` | `/methods/14` | 通过 | 已审核 | empty interface、any 与任意类型值，对应正文 |
| `methods/15` | `/methods/15` | 通过 | 已审核 | type assertion 及双返回失败不 panic |
| `methods/16` | `/methods/16` | 通过 | 已审核 · U14 | type switch 按具体类型分支并绑定，示例比原导语明确 |
| `methods/17` | `/methods/17` | 通过 | 已审核 | Stringer 文本表示用途，名称与接口一致 |
| `methods/18` | `/methods/18` | 通过 | 已审核 | IPAddr 的 Stringer 及点分四段，与要求一致 |
| `methods/19` | `/methods/19` | 通过 | 已审核 | 内建 error、返回并检查 nil 的工作流 |
| `methods/20` | `/methods/20` | 通过 | 已审核 · U15 | 负平方根返回自定义 error，SEO 准确称递归 |
| `methods/21` | `/methods/21` | 通过 | 已审核 | io.Reader 的字节计数、错误和 EOF 准确 |
| `methods/22` | `/methods/22` | 通过 | 已审核 | Read 方法无限送 ASCII A，不改输出字符 |
| `methods/23` | `/methods/23` | 通过 | 已审核 | 另一个 Reader 的包装用途及 ROT13 标识符保留 |
| `methods/24` | `/methods/24` | 通过 | 已审核 | Image 方法与 colour 类型，API 中 Color 保持 |
| `methods/25` | `/methods/25` | 通过 | 已审核 · U16 | ColorModel、color.RGBAModel、Bounds、At 完整；普通名词 colour |
| `methods/26` | `/methods/26` | 通过 | 已审核 | 完成课节后去目录或下一课，无增加步骤 |
| `generics/1` | `/generics/1` | 通过 | 已审核 | 类型参数、comparable 与相等性搜索；正文 fulfils |
| `generics/2` | `/generics/2` | 通过 | 已审核 | 通用单链表存储任意类型的值，教学范围保留 |
| `generics/3` | `/generics/3` | F07 | 已审核 | F07 正文仅告知完成并给两条链接，无确认步骤 |
| `concurrency/1` | `/concurrency/1` | 通过 | 已审核 | goroutine、调用参数所在位置与共享内存同步；synchronise |
| `concurrency/2` | `/concurrency/2` | 通过 | 已审核 | 通道同步，发送和接收的默认阻塞条件；behaviour |
| `concurrency/3` | `/concurrency/3` | 通过 | 已审核 | 缓冲容量、满则发送阻塞、空则接收阻塞与示例语境相符 |
| `concurrency/4` | `/concurrency/4` | 通过 | 已审核 · U17 | 由发送方关闭、检查接收状态和耗尽已发值；正文细节见上游 |
| `concurrency/5` | `/concurrency/5` | 通过 | 已审核 | select 等待多个操作，就绪分支及多者可运行时随机选择 |
| `concurrency/6` | `/concurrency/6` | 通过 | 已审核 | default 用于不阻塞的发送或接收尝试 |
| `concurrency/7` | `/concurrency/7` | 通过 | 已审核 · U18 | 同顺序的树示例与 alt 文本一致 |
| `concurrency/8` | `/concurrency/8` | 通过 | 已审核 | Walk 用 channel 输出，Same 比较序列，符合两步练习 |
| `concurrency/9` | `/concurrency/9` | 通过 | 已审核 | mutex 锁、解锁、defer 的互斥说明对应 |
| `concurrency/10` | `/concurrency/10` | 通过 | 已审核 | 并发抓取、避免重复 URL，共享缓存建议为条件式；Parallelise |
| `concurrency/11` | `/concurrency/11` | 通过 | 已审核 | 后续学习资源范围与页面链接区一致 |

## 19 个 Example 组合上下文逐项记录

各 Example 均以完整 Go source 和 target 对读，结合相应 Page 的练习要求、代码行为、保护标识与自然语言注释。唯一地区词形差异在 `example:moretypes/slices-of-slice.go` 的棋盘注释。

| Unit ID | TU 组合 | 核对依据 |
| --- | --- | --- |
| `example:basics/numeric-constants.go` | 已审核 | Big、Small 的位移解释与 1<<1 结果一致；数值字面量及代码保留 |
| `example:basics/type-inference.go` | 已审核 | 更改 v 后观察类型，注释和变量标识符保持 |
| `example:concurrency/channels.go` | 已审核 | goroutine 输出和阻塞接收配合两个 sum，注释未改变同步含义 |
| `example:concurrency/exercise-equivalent-binary-trees.go` | 已审核 | Walk/Same 两个任务及 tree 引用保留，和两树图说明相合 |
| `example:concurrency/exercise-web-crawler.go` | 已审核 · U19 | 并发 Fetch、避免重复、假实现和 fakeFetcher 数据保持，建议措辞与习题一致 |
| `example:concurrency/mutex-counter.go` | 已审核 · U20 | SafeCounter 的锁和 map 注释保持；固定等待的局限为上游候选 |
| `example:flowcontrol/if-and-else.go` | 已审核 | if 的短声明作用域与 else 对照，注释及程序结构保留 |
| `example:generics/index.go` | 已审核 | Index 的 comparable 类型参数和返回条件不漂移 |
| `example:generics/list.go` | 已审核 | List[T] 单链表注释与 next、val 定义相符 |
| `example:methods/exercise-reader.go` | 已审核 | MyReader 的 TODO 与 ASCII A 教学目标对应 |
| `example:methods/exercise-stringer.go` | 已审核 | IPAddr 的 TODO 及 %v 输出格式保持 |
| `example:methods/interfaces-are-satisfied-implicitly.go` | 已审核 | 隐式实现的 method 与 interface 身份不变，注释符合包解耦语境 |
| `example:methods/interfaces.go` | 已审核 | Abser 的值接收者反例为故意编译错误，练习注释及代码保持 |
| `example:moretypes/append.go` | 已审核 | 三个 append 步骤与 len/cap 控制台顺序相合 |
| `example:moretypes/exercise-fibonacci-closure.go` | 已审核 | fibonacci 返回函数的签名与 TODO 保留，和闭包题对应 |
| `example:moretypes/pointers.go` | 已审核 | 读取指针、通过 *p 修改、指向 j 的注释同代码对应 |
| `example:moretypes/slice-len-cap.go` | 已审核 | 截断、扩展、丢弃前缀的注释对应各 slice 操作 |
| `example:moretypes/slices-of-slice.go` | 已审核 | 棋盘注释采用英式 noughts-and-crosses；标识符、棋子、二维数据和轮流下棋注释保持 |
| `example:moretypes/struct-literals.go` | 已审核 | 具名字段、零值和结构体指针的行内注释配合结构体字面量 |

## 22 项 Other surface 逐项记录

每项核对 source_text、context、path、UI references 和实际引用分支。Production transport 的 `execution.running` 和 `execution.error` 是描述性引用，实际等待和通信失败分支使用 `execution.waiting` 和 `execution.communication_error`。

| Surface ID | 正式资产路径 | 实际 source SHA-256 | 结论及实际消费关系 |
| --- | --- | --- | --- |
| `language-registry-and-locale-profile` | `internal/tour/languages.go` | `4d25c9c1883b1475b14a4f2b90c9d4acde272da263881e1d6e9f1c8bfc0fd345` | 通过。66 个 registry entry 与 66 个 profile 的冻结投影；en-GB 英文名、自称、独立官方 en、公共 host 及 London 的 local time 可组合 |
| `tour-shell-and-runtime` | `internal/tour/tour.go` | `b68d696d259ddbc875190de61623329496e6b0069caf9413e2468e5d88f6113a` | F01、F02。五个模块的传输、文章装载、目录和页面路由、UI catalog 及回退分支；模块问题对应 F01、F02 |
| `production-runtime-transport` | `internal/tour/production.go` | `fe0d796a7bb9ac86818584fd69e7d2fdadbe6cac8f174798ae2453eca21c5463` | 通过。编译及格式化 HTTP 响应、直接诊断及生产 transport；页面端通信失败从 catalog 取文案 |
| `project-visible-identity` | `internal/tour/project.go` | `a38fdfd1e577cdfc8f28edae0a8a6b97cb0cff03ed00967b221982310bda3f5e` | 通过。Yongye、历史 Tour 项目名、官方上游和项目社区入口作用域相符；支付字段保持身份 |
| `seo-visible-identity` | `internal/tour/seo.go` | `dc09d40a9c4a0d3aa9f9699b85a684feb104cb3642b71bca1f08750220397a64` | F04–F07。103 路由的 SEO 查找、目录专用 metadata、canonical origin、sitemap 与 robots 的职责清楚；SEO 缺陷按页面归属 |
| `playground-runtime` | `_content/js/playground.js` | `68adaabade79c24fa2a73b57ef075f3989f08735d2c60858e7aa8bf243e277fa` | 通过。Tour transport 的失败、等待、退出和测试分支；测试 count、状态替换与硬编码备用 widget 分开检查 |
| `tour-runtime/app` | `_content/tour/static/js/app.js` | `099aa1cca5d4e694fc1719411293ea5439dda8f4bbe45a40bf46213e981a51ed` | 通过。旧链接重定向与 list/editor 路由；保持 lesson ID、页码及入口语义 |
| `tour-runtime/controllers` | `_content/tour/static/js/controllers.js` | `379b6f3e597151768a41209cc84cbcbd7a007b3b40c3056e2d7802eccee5f129` | 通过。目录设置、上一页和下一页、运行和格式化等待、回退和 TOC 出口上下文 |
| `tour-runtime/directives` | `_content/tour/static/js/directives.js` | `e0d264c761d4bc70e687ea7124a8b673b2d34a80a52e541ffa6a8f45b9ccdd98` | 通过。反馈按钮标题和上下文、当前项目 Issue URL 优先、备用表单及 TOC 键盘行为 |
| `tour-runtime/page` | `_content/tour/static/js/page.js` | `c95f29cdf827a5b288fa8296bf7b0b2711fbca0daf607098309825c52e189646` | 通过。主题、菜单关闭、焦点及偏好存储与已有标签一致 |
| `tour-runtime/services` | `_content/tour/static/js/services.js` | `f614587aeca0e46ccde10de9d1fbcb92ba3e558a2eb44ca111d67564c9e5ae73` | 通过。i18n 取值、TOC 的课程/页连接、SEO 的 title、description 和 canonical 更新与页面状态对应 |
| `tour-runtime/support` | `_content/tour/static/js/support.js` | `2c6fb8da3271a29f19a1e6e0ddd76d5465991d746fcfa152e4b0690b1ebaef10` | 通过。复制成功取 data-copy-success；地址、reference、UID 值不作语言转换 |
| `tour-runtime/values` | `_content/tour/static/js/values.js` | `414aa005422768e7875a789ff15736afe5aa1b90f2b04094f5a214a04c6966a7` | F01、F02。模块实际顺序、三课组成的 Basics、旧页映射及反馈配置核对 |
| `tour-template/action` | `_content/tour/template/action.tmpl` | `2604cc6e6aad74f0ffe40ab4716d1cc0ada1677202e9bbf2096ef211905c9913` | 通过。Present 段落、代码、富链接、图像及当前二叉树 alt 的组合语境 |
| `tour-template/home` | `_content/tour/template/home.tmpl` | `60751ec7fe67dc4e4e33328387c0bc1dc74240e4bb48908556f7edf9ab9596ae` | F03。首页项目页、入门入口、验证、隐私提示、支持与署名；验证流程错误见 F03 |
| `tour-template/index` | `_content/tour/template/index.tmpl` | `dce5c8a5482b8a62fefe319eddadd76eb69f4b9b13e125d4004c90c8c9ba3a5e` | 通过。页面 title、meta description、canonical、项目和语言对象及脚本消息注入 |
| `tour-partial/editor` | `_content/tour/static/partials/editor.html` | `6786126284d420243d1f55a19311c00d81ee50c2aae577589ba83e21be8471ec` | 通过。编辑器按钮、状态及页面导航；Run、Format、Reset 技术语义一致 |
| `tour-partial/feedback-button` | `_content/tour/static/partials/feedback-button.html` | `5f99e406ba323fb9bd280cc934e1242767f15baecd0de56e00331d32e42111df` | 通过。反馈链接文本、title 与无障碍名称指向当前项目 Issues |
| `tour-partial/lesson` | `_content/tour/static/partials/lesson.html` | `a0a398aa091b075465a00c565bb9960180a278aee3343f6fd50deedf0cf94864` | 通过。课程标题、描述及 href 由 Article 和当前课数据组合 |
| `tour-partial/list` | `_content/tour/static/partials/list.html` | `89339f5288d56a145a6bd71fef1aa879cfd4e5591984050d7f75d3acab462742` | F01、F02。目录 heading、五卡片描述和下联 Article；F01、F02 |
| `tour-partial/toc-button` | `_content/tour/static/partials/toc-button.html` | `8c94cc1d5cd2f6cb095595deeb6728e78a832e65dc78d3d14091527826776cde` | 通过。TOC title、aria-expanded 与按钮状态一致 |
| `tour-partial/toc` | `_content/tour/static/partials/toc.html` | `ad56cdd9f1cd20e0b5c8ddefe79b5febe37672f826a9970ee76ecb6a00b9fe3a` | 通过。TOC 的模块、Article、Page 的显示层级和活动状态一致 |

## Language attention

共 420 条 `source-prose-overlap`，按机器成员原始顺序编号 1–420。全部定位于各自的完整 source 与 target，按 Present 或 HTML 的可见文字核准链接和格式。相同字面命中本身不构成地区本地化义务。下表可与逐项记录及 findings 交叉核对。

| 类别 | 候选 | 已处理 |
| --- | --- | --- |
| UI | 33 | 33 |
| Article | 7 | 7 |
| SEO | 104 | 104 |
| page | 267 | 267 |
| example | 9 | 9 |

| 类别 | 资产 ID | 机器候选序号 |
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
| UI | `site.validation_structure` | 298 |
| UI | `site.workflow_process` | 299 |
| UI | `site.workflow_publish` | 300 |
| UI | `site.workflow_review` | 301, 302 |
| UI | `site.workflow_units` | 303 |
| UI | `support.intro` | 304 |
| UI | `support.platform_help` | 305 |
| UI | `support.reference_help` | 306 |
| UI | `support.usdt_network_only` | 307 |
| UI | `support.wrong_network_warning` | 308 |
| UI | `tour.list_description` | 309 |
| Article | `concurrency.article` | 310 |
| Article | `flowcontrol.article` | 311, 312 |
| Article | `generics.article` | 313 |
| Article | `methods.article` | 314 |
| Article | `moretypes.article` | 315 |
| Article | `welcome.article` | 316 |
| SEO | `welcome/1` | 317 |
| SEO | `welcome/2` | 318 |
| SEO | `welcome/4` | 319 |
| SEO | `welcome/5` | 320 |
| SEO | `welcome/3` | 321 |
| SEO | `basics/1` | 322 |
| SEO | `basics/2` | 323 |
| SEO | `basics/3` | 324 |
| SEO | `basics/4` | 325 |
| SEO | `basics/5` | 326 |
| SEO | `basics/6` | 327 |
| SEO | `basics/7` | 328 |
| SEO | `basics/8` | 329 |
| SEO | `basics/10` | 330 |
| SEO | `basics/11` | 331 |
| SEO | `basics/12` | 332, 333 |
| SEO | `basics/13` | 334, 335 |
| SEO | `basics/14` | 336 |
| SEO | `basics/15` | 337 |
| SEO | `basics/16` | 338 |
| SEO | `basics/17` | 339 |
| SEO | `flowcontrol/1` | 340 |
| SEO | `flowcontrol/2` | 341 |
| SEO | `flowcontrol/4` | 342 |
| SEO | `flowcontrol/5` | 343 |
| SEO | `flowcontrol/6` | 344 |
| SEO | `flowcontrol/7` | 345 |
| SEO | `flowcontrol/8` | 346 |
| SEO | `flowcontrol/9` | 347 |
| SEO | `flowcontrol/10` | 348 |
| SEO | `flowcontrol/11` | 349 |
| SEO | `flowcontrol/12` | 350 |
| SEO | `flowcontrol/13` | 351 |
| SEO | `flowcontrol/14` | 352 |
| SEO | `moretypes/1` | 353 |
| SEO | `moretypes/2` | 354 |
| SEO | `moretypes/4` | 355 |
| SEO | `moretypes/5` | 356 |
| SEO | `moretypes/6` | 357 |
| SEO | `moretypes/7` | 358 |
| SEO | `moretypes/8` | 359 |
| SEO | `moretypes/9` | 360 |
| SEO | `moretypes/10` | 361 |
| SEO | `moretypes/11` | 362 |
| SEO | `moretypes/12` | 363 |
| SEO | `moretypes/13` | 364 |
| SEO | `moretypes/14` | 365 |
| SEO | `moretypes/15` | 366 |
| SEO | `moretypes/16` | 367 |
| SEO | `moretypes/17` | 368 |
| SEO | `moretypes/18` | 369 |
| SEO | `moretypes/19` | 370 |
| SEO | `moretypes/20` | 371 |
| SEO | `moretypes/21` | 372 |
| SEO | `moretypes/22` | 373 |
| SEO | `moretypes/23` | 374 |
| SEO | `moretypes/24` | 375 |
| SEO | `moretypes/25` | 376 |
| SEO | `moretypes/26` | 377 |
| SEO | `moretypes/27` | 378 |
| SEO | `methods/2` | 379 |
| SEO | `methods/3` | 380 |
| SEO | `methods/4` | 381 |
| SEO | `methods/5` | 382, 383 |
| SEO | `methods/6` | 384 |
| SEO | `methods/7` | 385, 386 |
| SEO | `methods/8` | 387 |
| SEO | `methods/9` | 388 |
| SEO | `methods/10` | 389 |
| SEO | `methods/11` | 390 |
| SEO | `methods/12` | 391 |
| SEO | `methods/13` | 392 |
| SEO | `methods/14` | 393 |
| SEO | `methods/15` | 394 |
| SEO | `methods/16` | 395 |
| SEO | `methods/17` | 396 |
| SEO | `methods/18` | 397 |
| SEO | `methods/19` | 398 |
| SEO | `methods/20` | 399 |
| SEO | `methods/21` | 400 |
| SEO | `methods/22` | 401 |
| SEO | `methods/23` | 402 |
| SEO | `methods/24` | 403 |
| SEO | `methods/25` | 404 |
| SEO | `methods/26` | 405 |
| SEO | `generics/1` | 406 |
| SEO | `generics/2` | 407 |
| SEO | `generics/3` | 408 |
| SEO | `concurrency/1` | 409, 410 |
| SEO | `concurrency/2` | 411 |
| SEO | `concurrency/3` | 412 |
| SEO | `concurrency/4` | 413 |
| SEO | `concurrency/5` | 414 |
| SEO | `concurrency/6` | 415 |
| SEO | `concurrency/7` | 416 |
| SEO | `concurrency/8` | 417 |
| SEO | `concurrency/9` | 418 |
| SEO | `concurrency/10` | 419 |
| SEO | `concurrency/11` | 420 |

## 官方上游反馈候选

以下 21 项均已对照冻结原文与当前目标的相应内容。候选忠实继承原文表述，没有增加地区本地化责任。单列供 Coordinator 评估。Page 行号相对于 package 内完整 Page source，Example 行号相对于完整 .go 文件。

| ID | 位置 | 原文依据 | 问题及影响 |
| --- | --- | --- | --- |
| U01 | `welcome/4` · `_content/tour/welcome.article` | 第 12–13 行 `This will place a tour binary in your / [[/cmd/go/#hdr-GOPATH_and_Modules][GOPATH]]'s bin directory.` | 关于安装位置的说明只给 GOPATH/bin；设置 GOBIN 时实际位置可不同，可能使学习者去错目录。 |
| U02 | `basics/3` · `_content/tour/basics.article` | 第 3 行 `In Go, a name is exported if it begins with a capital letter.` | 首字母只是导出条件之一，尚涉及标识符的声明范围；局部大写名称不会因此变成包的导出成员。 |
| U03 | `basics/10` · `_content/tour/basics.article` | 第 3–5 行 `Inside a function, the := short assignment statement can be used in place of a var declaration with implicit type. / Outside a function, every statement begins with a keyword (var, func, and so on) and so the := construct is not available.` | `short assignment statement` 容易混淆声明与赋值，`every statement` 也将包级声明称作语句。正文的上游措辞独立于 SEO 的 F04。 |
| U04 | `basics/13` · `_content/tour/basics.article` | 第 17–18 行 `Unlike in C, in Go assignment between items of different type requires an / explicit conversion.` | 将所有不同类型之间的赋值都描述为必须显式转换，超出此处数值示例；例如具体值可赋给其实现的接口。 |
| U05 | `basics/14` · `_content/tour/basics.article` | 第 10 行 `But when the right hand side contains an untyped numeric constant, the new variable may be an int, float64, or complex128 depending on the precision of the constant:` | `precision` 让读者以为按数值精度选择默认类型。这里起作用的是未定类型常量的种类。共享 SEO 的独立泛化见 F05。 |
| U06 | `flowcontrol/9` · `_content/tour/flowcontrol.article` | 第 6–9 行 `Go's switch is like the one in C, C++, Java, JavaScript, and PHP, / except that Go only runs the selected case, not all the cases that follow. / In effect, the break statement that is needed at the end of each case in those / languages is provided automatically in Go.` | 这段适合解释默认行为；`only runs` 的绝对说法蔓延到显式的 `fallthrough` 情形。 |
| U07 | `flowcontrol/10` · `_content/tour/flowcontrol.article` | 第 3 行 `Switch cases evaluate cases from top to bottom, stopping when a case succeeds.` | `Switch cases evaluate cases` 把 case 作评估动作的主语，形成重复且模糊的技术句。示例仍正确。 |
| U08 | `moretypes/10` · `_content/tour/moretypes.article` | 第 5 行 `The default is zero for the low bound and the length of the underlying slice or array for the high bound.` | `underlying slice or array` 可能被读为底层数组的长度。对 slice 的默认 high 取被切对象的 len。 |
| U09 | `moretypes/15` · `_content/tour/moretypes.article` | 第 7–10 行 `func append(s []T, vs ...T) []T / The first parameter s of append is a slice of type T, and the rest are / T values to append to the slice.` | 签名使用 `[]T`，解释却把第一个实参说成 `a slice of type T`；易混淆 slice 类型与元素类型。 |
| U10 | `methods/3` · `_content/tour/methods.article` | 第 7–10 行 `You can only declare a method with a receiver whose type is defined in the same / package as the method. / You cannot declare a method with a receiver whose type is defined in another / package (which includes the built-in types such as int).` | 括号称 `int` 等 built-in 类型属于另一个 package。`int` 是预声明标识符；方法接收者涉及本包定义类型及方法声明规则。 |
| U11 | `methods/6` · `_content/tour/methods.article` | 第 10–11 行 `while methods with pointer receivers take either a value or a pointer as the / receiver when they are called:` | 示例的 `v` 可寻址，概述却将自动取址讲成对任意值适用，调用不可寻址表达式时会误导。 |
| U12 | `methods/9` · `_content/tour/methods.article` | 第 3–5 行 `An _interface_type_ is defined as a set of method signatures. / A value of interface type can hold any value that implements those methods.` | 正文继承了以方法签名定义所有接口的旧式简介。基本接口示例的实现关系成立；项目自有 SEO 的范围问题独立见 F06。 |
| U13 | `methods/12` · `_content/tour/methods.article` | 第 6–8 行 `In some languages this would trigger a null pointer exception, / but in Go it is common to write methods that gracefully handle being called / with a nil receiver (as with the method M in this example.)` | 括号内 `example.)` 将句号放到闭括号之前，本段句子在括号外开始。 |
| U14 | `methods/16` · `_content/tour/methods.article` | 第 5–7 行 `A type switch is like a regular switch statement, but the cases in a type / switch specify types (not values), and those values are compared against / the type of the value held by the given interface value.` | 先说 cases 指定 types，紧接着称 `those values`，误指的是 case 的类型。 |
| U15 | `methods/20` · `_content/tour/methods.article` | 第 17 行 `*Note:* A call to fmt.Sprint(e) inside the Error method will send the program into an infinite loop. You can avoid this by converting e first: fmt.Sprint(float64(e)). Why?` | Error 内再次对同一值调用 `fmt.Sprint` 的问题是重复调用导致无界递归，`infinite loop` 对故障机制的说明不准确。 |
| U16 | `methods/25` · `_content/tour/methods.article` | 第 7 行 `Bounds should return a image.Rectangle, like image.Rect(0,0,w,h).` | 普通英文冠词 `a` 与 `image.Rectangle` 的读音不搭配；保护的 API 名称无需改。 |
| U17 | `concurrency/4` · `_content/tour/concurrency.article` | 第 3、9 行 `A sender can close a channel to indicate that no more values will be sent. Receivers can test whether a channel has been closed by assigning a second parameter to the receive expression: after / The loop fori:=rangec receives values from the channel repeatedly until it is closed.` | `second parameter` 实际是接收表达式的第二个结果；`until it is closed` 在通道已关闭但仍有缓冲值时会误导 range 的结束条件。 |
| U18 | `concurrency/7` · `_content/tour/concurrency.article` | 第 3 行 `There can be many different binary trees with the same sequence of values stored in it. For example, here are two binary trees storing the sequence 1, 1, 2, 3, 5, 8, 13.` | 复数 `binary trees` 后用 `stored in it`，回指的数不一致。 |
| U19 | `example:concurrency/exercise-web-crawler.go` · `_content/tour/concurrency/exercise-web-crawler.go` | 第 15–16、40 行 `// Crawl uses fetcher to recursively crawl / // pages starting with url, to a maximum of depth. / // fakeFetcher is Fetcher that returns canned results.` | 第 15–16 行 to a maximum of depth 语法关系生硬，第 40 行 fakeFetcher is Fetcher 缺少冠词。两处均是上游注释。 |
| U20 | `example:concurrency/mutex-counter.go` · `_content/tour/concurrency/mutex-counter.go` | 第 39 行 `time.Sleep(time.Second)` | 示例睡眠一秒后读当前值，睡眠不保证前面启动的 goroutine 全部完成。锁的教学示例仍成立，输出计数缺少完成同步保证。 |
| U21 | `welcome.article` · `_content/tour/welcome.article` | 根级 subtitle Learn how to use this tour: including how to navigate the different lessons and how to run code. | `Learn how to use this tour: including ...` 用冒号把后接的 including 短语与其句干拆开。导览含义保持，作为官方 Article 源标点反馈。 |

## Stage A language quality review result

- decision = failed
- issues = F01、F02、F03、F04、F05、F06、F07
- Scope completion = 118 UI、7 Article、103 Course SEO、22 Other、122 TU 组合上下文；未审核 0。
- Language attention = 420/420；单列上游反馈候选 = 21。
- Preview acceptance result = NOT_RUN。
- Production verification result = NOT_RUN；public identity 已核验，live 状态来自维护者。
- HUMAN acceptance result = NOT_RUN。
- NEXT_ACTION = 交回 Coordinator 接收本轮 Stage A 结论与缺陷归属。
