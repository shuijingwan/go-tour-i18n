# zh-CN Tour Locale Surface Review — Stage A

- project: `shuijingwan/go-tour-i18n`
- locale: `zh-CN`
- content package: `tour-v1`
- review_id: `20261214-zh-CN-tour-current-surface-008`
- reviewer session: `chatgpt-zh-CN-reviewer`（本会话沿用的独立 Reviewer 标识）
- date: `2026-12-14`
- model: `GPT-6.2`；Bundle 要求 `GPT-6.2 Sol + High`；本会话不能独立读取 UI 选择器，Sol/High 档位未独立核实。不得将要求冒充已验证 provenance。
- reviewed input: current export，由 Maintainer 提供 `CURRENT_CHECK=PASS`；本轮未重新连接仓库。未提供当前 Git HEAD 或实际 preview/production release ID，故不虚构；以 exact Bundle/package bytes 标识本次静态审核。
- production public identity: `https://go-dev.shuijingwanwq.com/`（配置 identity，不代表本轮公网验收）
- bundle_sha256: `7597a03a4a91b75e91e81625cdfdcf27c007051305df5081778146459a99e8f8`
- bundle_bytes: `997118`
- package_sha256: `22a2206becf956194dab92829847b43f4c94f05af285609371b6d44b05b6a4bb`
- stage-a decision: `failed`
- language quality review result: `failed`；有真实未关闭 findings。
- preview acceptance result: `NOT RUN`（超出本轮授权）；production verification result: `NOT RUN`（超出本轮授权）。不产生最终发布通过结论。
- remote_calls_used: `0`
- repository mutation: `none`

## 1. Input Gate 与正式 authority

ZIP 原始 bytes、CRC、manifest exact-set（11 个成员，其中 10 个 hash-bound payload）、package、attention SHA、8 份 authority SHA、coverage、完整 glossary、103 页 source/target SHA、22 个 context SHA、独立 attention 与 package 内对象一致性均已验证。Input Gate 的 transport/identity 部分 PASS；CURRENT_CHECK 复用维护者提供的终态，不重新执行。

| authority | SHA-256 |
|---|---|
| `docs/LANGUAGE_DEFECT_EXHAUSTION.md` | `fdc1e955f847463f6ab661360aa3e50f193db74e3e6b95d323ce022e8f90d071` |
| `AGENTS.md` | `0140701246cdc45a70dd367327ba7b3907b44303bf58ca0dda610065bd185993` |
| `docs/WORKFLOW_HANDOFF.md` | `32c6a06d02aa266a7f6f66e7259aa12b44d724081800d1f6f186fbede3edaeac` |
| `docs/CHATGPT_LANGUAGE_GENERATION.md` | `89f558bd5f7313b4fc46d5b34917859012bbf0c1e41ad72894d24fefcbac9679` |
| `docs/COURSE_SEO_METADATA.md` | `db5d43d03b0ebe8ca2da12a79065daf1d3486d86fca0127571518b0135a0733b` |
| `docs/GLOSSARY_REVIEW.md` | `9fef70eb17dc8ab49e793ddd49d7beb402f12b154b4edbc14581783702baa803` |
| `docs/LOCALE_SURFACE_REVIEW.md` | `683414ea0d57b9696d12c4b4ae58b13d96e2fc71f657bae299df801a3defca41` |
| `docs/TRANSLATION_QUALITY_REVIEW.md` | `86788cb7275a0564868b74e0fd4d2d3cf19e017addeafbca4ab883e09df22884` |

DOCS_READ：已逐文件读取 UTF-8 bytes，并检查与本轮有关的 Stage A、角色、schema v1 SEO、glossary compatibility、language attention、finding 回流及 handoff 合同。完整文件的字节校验不等于执行所有文档里的其他 lifecycle。

本轮以 `LOCALE_SURFACE_REVIEW.md` Stage A 为准，不给 TU 重新评 A/B/C/D。当前 Course metadata 是 schema v1，因此逐页比较完整 English source、完整 canonical target、当前 glossary 与 localized description，不套用 schema v2 的 canonical English description gate。

### 绑定输入 identities

- `ui_english_sha256`: `a5af198a9eeae959486a4cb4d270cf0223fafb9835b9688091e36d6cf45e2fff`
- `ui_locale_sha256`: `e1cd547a295ed39752c1a45406118c05c2b1bee5f6d93923f7a84974b64f69d3`
- `glossary_sha256`: `8274adcbf02829356d814a6bed6b77bf9e4508d850c0eed7efabd1fcbecbe54c`
- `article_metadata_sha256`: `b35eec52636238836fb9d904dbf03a627a2ccd95dc4279567e13001f32b836a6`
- `course_metadata_sha256`: `45b34f33ba892c018700b9cc4ed78f871016e1959d2c731bc2c83d8cdf6d04ec`
- `catalog_source_sha256`: `88c11fabacffee1a3ed600f6f8fcb200e3c91a67d4c6eb8a68fd7a87e7989734`
- `languages_config_sha256`: `4d25c9c1883b1475b14a4f2b90c9d4acde272da263881e1d6e9f1c8bfc0fd345`
- `languages_review_projection_sha256`: `c011b96c62642154fe166758c7a0dd10437905c88f4757e4515770f631875086`
- `project_config_sha256`: `bd0e9c947ba8af07c11dc22edb4346a291a984eb56d11dc48f97a8d5f1a1612c`
- `seo_config_sha256`: `dc09d40a9c4a0d3aa9f9699b85a684feb104cb3642b71bca1f08750220397a64`
- `production_public_identity_sha256`: `5848326f01e7c7a7d0dc0c0143873318be8b3aec69de9bc1525557b2e0ac2518`
- glossary: `locales/zh-CN/glossary.yaml` / `8274adcbf02829356d814a6bed6b77bf9e4508d850c0eed7efabd1fcbecbe54c`
- attention: `machine/language-review-candidates.json` / `6ce391707c82bd51a99e514d7b6a862899b969e5797a0f155139f98827b82ae4`；253 项均为 source-prose-overlap review-candidate。

103 条 Course SEO 中 96 条历史 glossary SHA `0f8c5619ed8288ae9df2a380b2b98d34df1e05d36e846517de36f0b75f218e96`，6 条 `5c6f5666eb17e0563221259a560605b878ee7a9faf46112bd62c0debac2b6f63`，1 条 current SHA。Bundle 文档允许经正式独立 compatibility lineage 继续使用旧绑定；维护者 CURRENT_CHECK=PASS 为当前性输入，本轮不重建该链，也不将旧 SHA 本身判作语言缺陷。

## 2. Findings（未关闭；按真实 owner 分开）

### F01 — TranslationUnit Page / 操作名称组合一致性

- 位置：welcome/1，/tour/welcome/1，target 中 `.syntax-checkbox` 链接 label 后的段落
- Source / composition evidence：`syntax` button；同包 UI `editor.syntax` source=`Syntax`、target=`语法高亮`；controllers.js:29–37 绑定该 key；editor.html 的 `a.syntax-checkbox` 实际渲染 `{{editorUI.syntax}}`。
- 实际 target / 实现：`[[javascript:highlightAndClick(".syntax-checkbox")][语法]] 按钮`
- 问题：正文引用的按钮名称“语法”与实际界面“语法高亮”不一致。交互教程应该让读者能按实际标签识别控件。
- 修订要求：只修订该 link label，使其与现行 `editor.syntax` 一致；保持 JS href、其余结构及 UI key。通过正式 Page revision/QC/finalization 路径，不直接改 canonical。

### F02 — TranslationUnit Page / 技术语义

- 位置：moretypes/1，/tour/moretypes/1，target 末段
- Source / composition evidence：`Unlike C, Go has no pointer arithmetic.` 前文明确存在 `&` 和 `*` 运算，且 Example `moretypes/pointers.go` 有取地址和解引用。
- 实际 target / 实现：与 C 不同，Go 没有指针运算。
- 问题：pointer arithmetic 特指指针对地址进行算术运算；“没有指针运算”覆盖范围过宽，容易与本页已经介绍的取地址/解引用相矛盾。不是要求补写 unsafe 等源文未介绍内容。
- 修订要求：将否定范围限定为指针的算术运算；保留 C 比较、其余正文和代码结构。走正式 Page revision/QC/finalization。

### F03 — Course SEO schema v1 / 技术语义

- 位置：locales/zh-CN/course-metadata.json，page_id=moretypes/1，route=/moretypes/1，description
- Source / composition evidence：同一完整 Page source 的最后一句 `Go has no pointer arithmetic`，并在前文定义 `&` 与 `*`。
- 实际 target / 实现：介绍保存内存地址的指针、指针类型及其零值，以及取地址和解引用运算，并说明 Go 不支持指针运算。
- 问题：独立 SEO 摘要先列出两种指针相关运算，又概括为“不支持指针运算”，技术范围矛盾。
- 修订要求：保留摘要其他语义，准确限定不支持的是指针算术；待 Page target current 后依 schema v1 的实际 stale/revise 合同由 Generation 修订受影响 description，独立再审核。

### F04 — UI / 普通英文残留

- 位置：internal/tour/ui/zh-CN.json，site.architecture_upstream；home.tmpl 的架构说明
- Source / composition evidence：The project continuously records the official upstream commit, preserving a traceable baseline for future source updates. 同 UI 的 site.upstream_commit_time 已使用“上游提交时间”。
- 实际 target / 实现：项目持续记录官方 upstream commit，为后续同步官方源码保留可追踪的基线。
- 问题：upstream commit 在这里是叙述性名词，而非必须照录的 commit hash、Git 命令或仓库名。相邻 UI 已采用中文的上游提交表达。
- 修订要求：本地化普通叙述中的 upstream commit，保留官方上游、提交、可追踪基线、未来更新的含义。

### F05 — UI / 普通英文残留

- 位置：internal/tour/ui/zh-CN.json，site.official_upstream；home.tmpl 的 .UpstreamURL 链接 label
- Source / composition evidence：Official upstream；project.go 的 UpstreamURL 指向 https://github.com/golang/website。
- 实际 target / 实现：官方 upstream
- 问题：这里是面向访客的官方上游链接说明，不是 Go 变量名 UpstreamURL 或 Git remote 名字；中文 label 的普通名词未本地化。
- 修订要求：将可见 label 中的 upstream 本地化，保留官方属性和链接 URL，与“官方源码基线”“上游提交时间”一致。

### F06 — UI / 普通英文残留

- 位置：internal/tour/ui/zh-CN.json，site.workflow_publish；home.tmpl 的发布流程段落
- Source / composition evidence：Publishing builds a complete localized projection from canonical ready candidates, requires every workflow TranslationUnit to be ready, then creates the production binary, release.json, and SHA256SUMS and verifies the complete bundle.
- 实际 target / 实现：发布从 canonical ready candidates 构建完整本地化 projection，要求所有 workflow TranslationUnit 均为 ready，再生成生产二进制、release.json 和 SHA256SUMS，并验证整个 bundle 的完整性。
- 问题：workflow 和 bundle 在该句中为普通描述性名词，并非文件名或精确机器状态。其他正式名称（TranslationUnit、ready、release.json、SHA256SUMS）有技术身份依据；不能因为保留这些身份就将普通名词一起豁免。
- 修订要求：至少将普通 workflow、bundle 本地化；保留正式状态、文件名、技术身份及完整发布顺序；可保留有明确工程术语依据的英文名称并使中文句法自然。

### F07 — Runtime / 可见错误消息组合（静态）

- 位置：_content/tour/static/js/controllers.js:104–117，services.js:127–142，Format HTTP 请求失败分支
- Source / composition evidence：Run 的 HTTP error 使用 `_content/js/playground.js:153–155` 中 `execution.communication_error`；该 key 的 source 是 `Error communicating with remote server.`，target 是 `与远程服务器通信时出错。`。
- 实际 target / 实现：`function(error) { log('stderr', error); }`；log:77–79 将 text 直接拼入可见 `<pre>`。
- 问题：Format 网络/HTTP 失败分支直接传递 $http rejection，而不是 locale message；静态可证该分支没有使用已有的中文通信错误文本，并可能将 rejection 对象显示为非本地化对象字符串。未实际触发 HTTP 失败，不宣称已观察到浏览器输出。
- 修订要求：由 Coordinator 交工程角色核实并修正用户可见错误消息路径，复用正确 locale key；保留真实 Go 编译/格式化诊断的 source identity。通过定向测试及后续正式 Surface 重审；本 Reviewer 不修改 JS。

Page 与 SEO 的 F02/F03 是同一语义问题的两个不同正式资产，分别需要检查与关闭，不是两个不相关根因。F07 为静态可见 runtime 消息组合问题，不是对公网或 Preview 结果的断言。

## 3. 逐页审核记录（103/103；无 TU QC 评级）

逐页检查完整 source/target、原始 localized description、route、当前 glossary；Page/Example 的检查用于 Stage A 组合与语义一致性，不生成 TU QC judgment。以下保留实际 Description；source/target 完整 bytes 以对应 package 内字段与逐页 hash 为准。

| Index | Page ID / route | 源标题 → 目标标题 | 原始 SEO Description | 核查依据 / 结果 |
|---:|---|---|---|---|
| 1 | `welcome/1` / `/welcome/1` | Hello, 世界 → 你好，世界 | 介绍 Go 语言之旅的模块与目录导航，以及运行、编辑和格式化示例程序、切换语法高亮等交互式学习操作。 | 模块与目录、Run/Format、远程运行、编辑及语法高亮；正文按钮名称存在 F01，SEO 内容本身符合。 |
| 2 | `welcome/2` / `/welcome/2` | Go local → Go 本地化 | 列出本教程提供的巴西葡萄牙语、日语、西班牙语等其他语言版本，并说明如何继续前往下一页。 | 其他语言列表与继续导航；welcome/2 源与目标链接一致，语言自称保留。 |
| 3 | `welcome/4` / `/welcome/3` | Go offline (optional) → Go 离线版（可选） | 说明如何安装 Go 并在自己的计算机上运行独立版教程，从而离线构建和执行代码示例，同时也可继续使用网站版本。 | 安装命令、离线执行、本地浏览器；page ID welcome/4 对应 /welcome/3，按 Catalog 而非编号猜测。 |
| 4 | `welcome/5` / `/welcome/4` | The Go Playground → Go 语言演练场 | 介绍 Go 语言演练场在沙箱中编译、链接并运行程序的方式，以及时间、执行时长、CPU、内存和外部网络等限制。 | 沙箱、编译链接执行、固定时间、资源与网络限制；page ID welcome/5 对应 /welcome/4。 |
| 5 | `welcome/3` / `/welcome/5` | Congratulations → 恭喜 | 确认本教程的第一个模块已经完成，并引导学习者查看其他 Go 学习内容或直接进入下一课。 | 仅完成首模块与后续导航，无跨页扩写；page ID welcome/3 对应 /welcome/5。 |
| 6 | `basics/1` / `/basics/1` | Packages → 包 | 讲解 Go 程序由包组成、程序从 main 包开始运行，以及导入路径最后一项通常与包名相同的惯例。 | 包、main、导入路径末项与包名惯例。 |
| 7 | `basics/2` / `/basics/2` | Imports → 导入 | 比较分别编写多个导入语句与使用括号分组的写法，并说明分组导入语句是更好的 Go 代码风格。 | 括号分组导入与多个 import 的代码风格比较。 |
| 8 | `basics/3` / `/basics/3` | Exported names → 导出名 | 说明大写字母开头的导出名如何决定包外访问权限，并通过将未导出的 pi 改为导出的 Pi 来理解包外访问限制。 | 导出名与包外访问，pi/Pi 对比例。 |
| 9 | `basics/4` / `/basics/4` | Functions → 函数 | 介绍 Go 函数可以接收任意数量的参数，并以 add 函数为例说明参数类型写在变量名之后的声明语法。 | 函数实参与参数类型后置；add 标识保留。 |
| 10 | `basics/5` / `/basics/5` | Functions continued → 函数（续） | 讲解多个连续的具名函数参数具有相同类型时，如何仅在最后一个参数后保留类型，使声明更简洁。 | 相同类型的连续具名参数可省略前面类型。 |
| 11 | `basics/6` / `/basics/6` | Multiple results → 多个返回值 | 通过返回两个字符串的 swap 函数，说明 Go 函数可以一次返回任意数量的返回值。 | 多个返回值及 swap 双字符串例。 |
| 12 | `basics/7` / `/basics/7` | Named return values → 命名返回值 | 介绍命名返回值及其说明作用、不带参数的裸返回，并解释为何裸返回只适合较短的函数以免影响可读性。 | 命名返回值、裸返回及短函数可读性限制。 |
| 13 | `basics/8` / `/basics/8` | Variables → 变量 | 讲解 var 语句如何声明一组变量、类型在列表中的位置，以及变量声明可以位于包级别或函数级别。 | var 声明、类型后置、包级和函数级。 |
| 14 | `basics/9` / `/basics/9` | Variables with initializers → 带初始值的变量 | 说明 var 声明可为每个变量提供初始值，并在有初始值时省略显式类型，让变量采用初始值的类型。 | 初始值与省略显式类型的推断关系。 |
| 15 | `basics/10` / `/basics/10` | Short variable declarations → 短变量声明 | 介绍函数内部使用短变量声明替代隐式类型 var 声明的方式，并说明这种写法为何不能用于函数外部。 | := 在函数内的简写及函数外限制。 |
| 16 | `basics/11` / `/basics/11` | Basic types → 基本类型 | 概览 Go 的布尔、字符串、整数、浮点数和复数等基本类型，说明变量声明分组方式及整数类型的选择建议。 | 基本类型集合、变量分组、整数位宽与选型；Unicode 是技术名称。 |
| 17 | `basics/12` / `/basics/12` | Zero values → 零值 | 讲解未显式指定初始值的变量会获得零值，并分别说明数值、布尔类型和字符串对应的零值。 | 数值、布尔、字符串的零值对应。 |
| 18 | `basics/13` / `/basics/13` | Type conversions → 类型转换 | 介绍将值转换为指定类型的表达式，并说明 Go 在不同类型的值之间赋值时需要进行显式转换。 | T(v) 数值转换和显式转换示例；不把上游简化说法当作译文扩写。 |
| 19 | `basics/14` / `/basics/14` | Type inference → 类型推断 | 讲解省略显式类型时的类型推断，比较右侧为有类型值与无类型数值常量时，新变量类型的确定方式。 | 有类型值与无类型数值常量的类型推断。 |
| 20 | `basics/15` / `/basics/15` | Constants → 常量 | 说明使用 const 关键字声明字符、字符串、布尔值或数值常量，并指出短变量声明语法不能用于常量。 | const 的常量类型、不能使用 :=。 |
| 21 | `basics/16` / `/basics/16` | Numeric Constants → 数值常量 | 介绍数值常量是高精度值、无类型常量会根据上下文取得所需类型，并说明 int 可存储整数的范围限制。 | 高精度常量、上下文类型、int 位宽限制。 |
| 22 | `basics/17` / `/basics/17` | Congratulations! → 恭喜！ | 提示这一课已经完成，并说明可以返回模块列表选择后续学习内容，也可以直接继续下一课。 | 本课结束及模块列表/下一课，无额外教程内容。 |
| 23 | `flowcontrol/1` / `/flowcontrol/1` | For → For | 介绍 Go 唯一的循环结构 for，说明初始化语句、条件表达式和后置语句的执行时机、变量作用域、终止条件以及括号与花括号规则。 | for 三部分、求值时机、作用域、结束条件及括号。 |
| 24 | `flowcontrol/2` / `/flowcontrol/2` | For continued → For（续） | 在基本 for 循环的基础上，说明初始化语句和后置语句都属于可选部分，可以根据需要省略。 | init/post 可选。 |
| 25 | `flowcontrol/3` / `/flowcontrol/3` | For is Go's "while" → For 是 Go 中的“while” | 说明省去初始化语句和后置语句后还可以省略分号，此时 Go 的 for 就相当于 C 语言中的 while。 | 省略分号、for 对应 C 的 while。 |
| 26 | `flowcontrol/4` / `/flowcontrol/4` | Forever → 无限循环 | 讲解省略 for 的循环条件会让循环持续运行，从而用非常简洁的形式表达无限循环。 | 省略循环条件形成无限循环。 |
| 27 | `flowcontrol/5` / `/flowcontrol/5` | If → If | 介绍 Go 的 if 语句与 for 循环相似的语法规则：条件表达式不需要括号，但大括号始终必需。 | if 条件不要求圆括号、需要花括号。 |
| 28 | `flowcontrol/6` / `/flowcontrol/6` | If with a short statement → 带简短语句的 If | 讲解 if 可在判断条件前先执行一条简短语句，并说明其中声明的变量只在整个 if 语句内有效。 | if 前置简短语句与局部作用域。 |
| 29 | `flowcontrol/7` / `/flowcontrol/7` | If and else → if 和 else | 说明 if 简短语句中声明的变量也可用于各个 else 代码块，并结合函数调用解释示例中的求值顺序。 | else 内可用变量和 pow 求值顺序。 |
| 30 | `flowcontrol/8` / `/flowcontrol/8` | Exercise: Loops and Functions → 练习：循环与函数 | 练习使用循环和函数，以牛顿法反复改进猜测值来实现平方根计算，并比较停止条件、初始值与标准库结果。 | 牛顿法迭代平方根、初始值、停止条件及 math.Sqrt 比较；保持练习语气。 |
| 31 | `flowcontrol/9` / `/flowcontrol/9` | Switch → Switch | 介绍 Go 的 switch 如何执行首个匹配分支并自动结束该分支，以及 case 值不必是常量、相关值也不必是整数。 | switch 首个匹配、无自动贯穿、case 值不限整数常量。 |
| 32 | `flowcontrol/10` / `/flowcontrol/10` | Switch evaluation order → Switch 的求值顺序 | 说明 switch 分支会从上到下依次求值，并在第一个匹配成功的分支处停止，不再计算后续条件。 | 按序求值与首个成功分支停止。 |
| 33 | `flowcontrol/11` / `/flowcontrol/11` | Switch with no condition → 没有条件的 Switch | 讲解不带条件的 switch 与以 true 为条件的写法等价，可用于简洁表达较长的 if-then-else 链。 | 无条件 switch 等同 switch true、长 if-then-else 链。 |
| 34 | `flowcontrol/12` / `/flowcontrol/12` | Defer → Defer | 介绍 defer 将函数调用推迟到外围函数返回时执行，但被延迟调用所使用的参数会立即求值。 | defer 推迟执行而实参立即求值。 |
| 35 | `flowcontrol/13` / `/flowcontrol/13` | Stacking defers → 堆叠 defer | 讲解多个 defer 调用会被压入栈中，并在外围函数返回时按照后进先出的顺序依次执行。 | defer 栈与后进先出。 |
| 36 | `flowcontrol/14` / `/flowcontrol/14` | Congratulations! → 恭喜！ | 在课程结束后提供两种继续方式：回到模块列表寻找新的学习主题，或者紧接着进入下一课。 | 本课结束与导航，未附加学习内容。 |
| 37 | `moretypes/1` / `/moretypes/1` | Pointers → 指针 | 介绍保存内存地址的指针、指针类型及其零值，以及取地址和解引用运算，并说明 Go 不支持指针运算。 | 指针内存地址、nil、取地址与解引用；pointer arithmetic 被过度泛化为指针运算（F02/F03）。 |
| 38 | `moretypes/2` / `/moretypes/2` | Structs → 结构体 | 通过简短示例介绍 Go 的 struct，说明结构体是一组相关字段组成的集合。 | struct 字段集合，简短定义。 |
| 39 | `moretypes/3` / `/moretypes/3` | Struct Fields → 结构体字段 | 说明如何使用点号选择并访问结构体中的字段，掌握结构体字段访问的基本方式。 | 点号访问结构体字段。 |
| 40 | `moretypes/4` / `/moretypes/4` | Pointers to structs → 指向结构体的指针 | 讲解通过结构体指针访问字段时，可以使用与结构体值相同的点号写法，而不必显式进行解引用。 | 结构体指针字段访问、隐式解引用。 |
| 41 | `moretypes/5` / `/moretypes/5` | Struct Literals → 结构体字面量 | 介绍结构体字面量如何列出字段值、按名称选择部分字段且不受顺序限制，以及如何获得结构体值的指针。 | 结构体字面量、命名字段和 & 前缀。 |
| 42 | `moretypes/6` / `/moretypes/6` | Arrays → 数组 | 讲解由元素数量和元素类型表示的 Go 数组，并说明数组长度属于类型的一部分，因此数组不能调整大小。 | 数组元素类型、长度为类型的一部分、不可调整大小。 |
| 43 | `moretypes/7` / `/moretypes/7` | Slices → 切片 | 介绍切片是数组元素的动态灵活视图，说明切片类型，以及下界包含、上界不包含的半开区间取值规则。 | 切片类型、动态视图和半开区间。 |
| 44 | `moretypes/8` / `/moretypes/8` | Slices are like references to arrays → 切片类似于数组的引用 | 说明切片本身不存储数据，而是描述底层数组的一段；修改元素会影响底层数组及共享它的其他切片。 | 共享底层数组与修改可见性。 |
| 45 | `moretypes/9` / `/moretypes/9` | Slice literals → 切片字面量 | 比较数组字面量与不指定长度的切片字面量，说明后者会创建数组并构建一个引用该数组的切片。 | 切片字面量与数组字面量及引用关系。 |
| 46 | `moretypes/10` / `/moretypes/10` | Slice defaults → 切片的默认边界 | 讲解切片表达式省略下界或上界时采用的默认值，并比较多种表示同一完整范围的等价写法。 | 省略切片上下界、默认值和等价写法。 |
| 47 | `moretypes/11` / `/moretypes/11` | Slice length and capacity → 切片的长度与容量 | 说明切片长度与容量的含义和获取方式，以及在容量足够时通过重新切片扩展长度，并观察超出容量时的结果。 | 切片长度容量、len/cap 与重新切片边界。 |
| 48 | `moretypes/12` / `/moretypes/12` | Nil slices → Nil 切片 | 介绍切片的零值 nil，说明 nil 切片的长度和容量均为零，而且不存在底层数组。 | nil 切片长度容量为零且无底层数组。 |
| 49 | `moretypes/13` / `/moretypes/13` | Creating a slice with make → 使用 make 创建切片 | 讲解内置 make 函数如何分配零值数组并返回引用它的切片，以及如何分别指定切片的长度和容量。 | make 分配零值数组、指定长度容量。 |
| 50 | `moretypes/14` / `/moretypes/14` | Slices of slices → 切片的切片 | 说明切片可以容纳任意类型的元素，包括把其他切片作为元素来组织嵌套数据。 | 嵌套切片允许其他切片作为元素。 |
| 51 | `moretypes/15` / `/moretypes/15` | Appending to a slice → 向切片追加元素 | 介绍内置 append 函数如何向切片添加值，并说明底层数组容量不足时会分配更大的数组并返回新切片。 | append 返回切片及底层数组不足时重新分配。 |
| 52 | `moretypes/16` / `/moretypes/16` | Range → Range | 讲解使用 for 的 range 形式遍历切片或映射，以及遍历切片时每次迭代得到索引和元素副本的规则。 | range 遍历切片/映射、索引及元素副本。 |
| 53 | `moretypes/17` / `/moretypes/17` | Range continued → Range（续） | 说明 range 遍历时如何忽略不需要的索引或值，以及只需要索引时省略第二个变量的简化写法。 | 用 _ 忽略索引或值、只需索引可省略第二变量。 |
| 54 | `moretypes/18` / `/moretypes/18` | Exercise: Slices → 练习：切片 | 练习实现 Pic 函数，创建由 8 位无符号整数切片组成的二维切片，并把计算出的数值解释为颜色来显示图片。 | Pic 二维 uint8 切片与图像显示练习。 |
| 55 | `moretypes/19` / `/moretypes/19` | Maps → 映射 | 介绍将键关联到值的映射，说明 nil 映射不能添加键，以及如何使用 make 得到已初始化且可用的映射。 | 映射键值、nil 映射与 make 初始化。 |
| 56 | `moretypes/20` / `/moretypes/20` | Map literals → 映射字面量 | 说明映射字面量的写法与结构体字面量相似，但映射中的每个元素都必须明确指定键。 | 映射字面量必须指定键。 |
| 57 | `moretypes/21` / `/moretypes/21` | Map literals continued → 映射字面量（续） | 讲解映射字面量的顶层类型只是类型名时，可以在各个元素中省略重复的类型名称。 | 映射字面量元素省略重复类型。 |
| 58 | `moretypes/22` / `/moretypes/22` | Mutating Maps → 修改映射 | 介绍映射元素的插入、更新、获取和删除，并通过双赋值判断键是否存在及处理不存在时的零值。 | 映射增改查删、双值判断、零值与短声明。 |
| 59 | `moretypes/23` / `/moretypes/23` | Exercise: Maps → 练习：映射 | 练习实现 WordCount，返回记录字符串中每个单词出现次数的映射，并使用提供的测试检查成功或失败。 | WordCount 计数、测试与 strings.Fields 提示。 |
| 60 | `moretypes/24` / `/moretypes/24` | Function values → 函数值 | 说明函数在 Go 中也是值，可以像其他值一样传递，并可作为另一个函数的参数或返回值。 | 函数值可传递并作为参数或返回值。 |
| 61 | `moretypes/25` / `/moretypes/25` | Function closures → 函数闭包 | 介绍闭包如何引用、访问和修改函数体外的变量，并说明每个返回的闭包都会绑定自己的变量。 | 闭包引用外部变量及各自 sum。 |
| 62 | `moretypes/26` / `/moretypes/26` | Exercise: Fibonacci closure → 练习：斐波那契闭包 | 练习实现 fibonacci 函数，让它返回一个闭包，并在后续调用中依次生成斐波那契数。 | fibonacci 返回闭包、依次生成数值。 |
| 63 | `moretypes/27` / `/moretypes/27` | Congratulations! → 恭喜！ | 告知学习者本课已经结束，并引导其从模块列表寻找接下来的内容，或继续进入后续课程。 | 本课结束与导航。 |
| 64 | `methods/1` / `/methods/1` | Methods → 方法 | 说明没有类的 Go 如何为类型定义方法，并介绍位于 func 关键字和方法名之间的特殊接收者参数。 | Go 无类、方法与特殊接收者的位置。 |
| 65 | `methods/2` / `/methods/2` | Methods are functions → 方法就是函数 | 通过把 Vertex 的 Abs 方法改写为功能相同的普通函数，说明方法本质上是带接收者参数的函数。 | Abs 方法改写普通函数，Vertex 为该教程示例上下文，非新增行为。 |
| 66 | `methods/3` / `/methods/3` | Methods continued → 方法（续） | 说明非结构体类型也可以声明方法，但接收者类型必须与方法定义在同一个包中，不能来自其他包或内置类型。 | 非结构体接收者、同包定义限制。 |
| 67 | `methods/4` / `/methods/4` | Pointer receivers → 指针接收者 | 讲解指针接收者方法可以修改所指向的值，并通过 Scale 对比值接收者只操作原始 Vertex 副本的行为。 | 指针接收者修改原值、值接收者副本。 |
| 68 | `methods/5` / `/methods/5` | Pointers and functions → 指针与函数 | 将 Abs 和 Scale 方法改写成普通函数，通过移除指针标记来观察行为变化，并思考编译所需的其他调整。 | Abs/Scale 改写函数及删除指针标记练习。 |
| 69 | `methods/6` / `/methods/6` | Methods and pointer indirection → 方法与指针间接引用 | 比较函数与方法的指针间接引用：指针参数必须传入指针，而指针接收者方法可由值自动取地址后调用。 | 指针实参要求和指针接收者的自动取地址。 |
| 70 | `methods/7` / `/methods/7` | Methods and pointer indirection (2) → 方法与指针间接引用（2） | 从相反方向说明值参数函数必须接收值，而值接收者方法也能通过指针调用，此时 Go 会自动进行解引用。 | 值实参要求及值接收者自动解引用。 |
| 71 | `methods/8` / `/methods/8` | Choosing a value or pointer receiver → 选择值接收者还是指针接收者 | 说明选择指针接收者的两个原因：修改所指向的值和避免每次调用复制数据，并给出同一类型统一接收者形式的建议。 | 指针接收者的修改与避免复制，统一选择建议。 |
| 72 | `methods/9` / `/methods/9` | Interfaces → 接口 | 介绍由一组方法签名定义的接口类型，以及接口类型的值如何保存实现这些方法的值，并分析 Vertex 示例中的错误。 | 接口类型、方法签名和 Vertex/*Vertex 示例。 |
| 73 | `methods/10` / `/methods/10` | Interfaces are implemented implicitly → 接口是隐式实现的 | 讲解类型只需实现所需方法便会隐式实现接口，无需 implements 声明，从而让接口定义与具体实现彼此解耦。 | 接口隐式实现，无 implements 关键字。 |
| 74 | `methods/11` / `/methods/11` | Interface values → 接口值 | 将接口值理解为值与具体类型组成的元组，并说明在接口值上调用方法时会执行其底层类型的同名方法。 | 接口值为值和具体类型的元组，方法调用。 |
| 75 | `methods/12` / `/methods/12` | Interface values with nil underlying values → 底层值为 nil 的接口值 | 说明接口内部的具体值为 nil 时仍会以 nil 接收者调用方法，同时该接口值本身并不等于 nil。 | nil 具体值的接口并非 nil，nil 接收者处理。 |
| 76 | `methods/13` / `/methods/13` | Nil interface values → nil 接口值 | 讲解 nil 接口值既不保存值也不保存具体类型，因此无法确定要调用的方法，并会在方法调用时产生运行时错误。 | nil 接口值无类型无值，方法调用运行时错误。 |
| 77 | `methods/14` / `/methods/14` | The empty interface → 空接口 | 介绍零方法的空接口可保存任意类型值，说明 any 是 interface{} 的完全等价别名，并展示其处理未知类型值及 fmt.Print 参数的用途。 | 空接口、any 别名及 fmt.Print 用途。 |
| 78 | `methods/15` / `/methods/15` | Type assertions → 类型断言 | 讲解类型断言如何访问接口值的底层具体值，以及断言失败时触发 panic 或用双返回值安全判断的两种方式。 | 类型断言、失败 panic 或双值判断，零值。 |
| 79 | `methods/16` / `/methods/16` | Type switches → 类型选择 | 介绍类型选择如何连续执行多个类型断言，根据接口值所保存值的类型进入不同分支，并确定分支变量的类型和值。 | 类型选择、分支类型与值、default 接口类型。 |
| 80 | `methods/17` / `/methods/17` | Stringers → Stringer | 介绍 fmt 包定义的 Stringer 接口，以及能够用字符串描述自身的类型如何被 fmt 等包用于打印值。 | Stringer、fmt 调用与字符串表示。 |
| 81 | `methods/18` / `/methods/18` | Exercise: Stringers → 练习：Stringer | 练习让 IPAddr 类型实现 fmt.Stringer，使四个数值组成的地址能够以点分四组的字符串形式打印。 | IPAddr 实现 fmt.Stringer、点分四组地址。 |
| 82 | `methods/19` / `/methods/19` | Errors → 错误 | 介绍表示错误状态的内置 error 接口，并说明函数调用方如何通过 error 是否为 nil 来区分成功与失败。 | error 接口、nil 成功与非 nil 失败。 |
| 83 | `methods/20` / `/methods/20` | Exercise: Errors → 练习：错误 | 练习修改 Sqrt 以返回 error，为负数定义 ErrNegativeSqrt 错误类型，并分析 Error 方法中可能出现的无限循环。 | Sqrt 负数 error、ErrNegativeSqrt 与 Error 无限递归提示。 |
| 84 | `methods/21` / `/methods/21` | Readers → Reader | 介绍表示数据流读取端的 io.Reader 接口与 Read 方法，说明返回的读取字节数、错误值和流结束时的 io.EOF，并演示 strings.Reader 的分块读取。 | io.Reader、Read、io.EOF 和八字节读取。 |
| 85 | `methods/22` / `/methods/22` | Exercise: Readers → 练习：Reader | 练习实现 Reader 类型，使其能够持续生成由 ASCII 字符 A 组成的无限数据流。 | Reader 生成无限 ASCII A。 |
| 86 | `methods/23` / `/methods/23` | Exercise: rot13Reader → 练习：rot13Reader | 练习实现包装另一个 io.Reader 的 rot13Reader，通过 Read 方法对数据流中的所有字母应用 rot13 替换密码。 | 包装 io.Reader、rot13 字母替换。 |
| 87 | `methods/24` / `/methods/24` | Images → 图像 | 介绍 image 包的 Image 接口及其颜色模型、边界和取色方法，并说明相关返回类型与预定义颜色实现。 | image.Image、颜色模型、边界与 At。 |
| 88 | `methods/25` / `/methods/25` | Exercise: Images → 练习：图像 | 练习定义自己的 Image 类型，实现 image.Image 所需的边界、颜色模型和取色方法，并将结果显示为图片。 | 自定义 Image 实现及 pic.ShowImage。 |
| 89 | `methods/26` / `/methods/26` | Congratulations! → 恭喜！ | 完成本课后，可以返回模块列表挑选新的学习方向，或者不离开当前学习流程而直接进入下一课。 | 本课结束与导航，不补写其他方法内容。 |
| 90 | `generics/1` / `/generics/1` | Type parameters → 类型参数 | 介绍函数的类型参数和内置 comparable 约束，借助可比较类型的 Index 函数在切片中逐项查找匹配值。 | 类型参数、comparable 约束、Index 查找。 |
| 91 | `generics/2` / `/generics/2` | Generic types → 泛型类型 | 讲解如何用类型参数定义泛型类型，并以可保存任意类型值的单链表说明泛型数据结构，再通过练习扩展其功能。 | 泛型类型与单链表练习。 |
| 92 | `generics/3` / `/generics/3` | Congratulations! → 恭喜！ | 确认当前课程内容已学完，并提供返回模块目录查找新主题或顺序继续下一课的导航选择。 | 本课结束与导航。 |
| 93 | `concurrency/1` / `/concurrency/1` | Goroutines → goroutine | 介绍由 Go 运行时管理的轻量级线程 goroutine，说明 go 语句的求值与执行发生在哪个 goroutine，以及共享内存访问为何必须同步。 | goroutine 轻量线程、调用求值与执行、共享内存同步。 |
| 94 | `concurrency/2` / `/concurrency/2` | Channels → 通道 | 讲解通道作为带类型的通信通路，如何在 goroutine 之间发送和接收值，并通过默认阻塞行为实现无需显式锁的同步。 | 通道发送接收、默认阻塞与两个 goroutine 协作。 |
| 95 | `concurrency/3` / `/concurrency/3` | Buffered Channels → 缓冲通道 | 介绍使用 make 指定容量来创建缓冲通道，并说明缓冲区满时发送会阻塞、缓冲区空时接收会阻塞。 | 缓冲通道容量、满/空阻塞。 |
| 96 | `concurrency/4` / `/concurrency/4` | Range and Close → range 和 close | 讲解发送者关闭通道、接收者检测关闭状态及使用 range 持续接收的方法，并说明何时需要关闭以及误用会引发 panic。 | close、双值接收、range、发送者关闭和 panic。 |
| 97 | `concurrency/5` / `/concurrency/5` | Select → select | 介绍 select 如何让 goroutine 等待多个通信操作，在某个分支可执行时选择它，并在多个分支就绪时随机选择。 | select 等待、多个就绪时随机选择。 |
| 98 | `concurrency/6` / `/concurrency/6` | Default Selection → 默认选择 | 讲解 select 中的 default 分支会在其他分支均未就绪时执行，从而尝试不会阻塞的通道发送或接收。 | default 非阻塞发送或接收。 |
| 99 | `concurrency/7` / `/concurrency/7` | Exercise: Equivalent Binary Trees → 练习：等价二叉树 | 以不同形状却保存相同序列的二叉树为背景，介绍利用 Go 并发机制和通道判断等价性的练习目标及 Tree 类型。 | 等价二叉树、并发与通道练习背景。 |
| 100 | `concurrency/8` / `/concurrency/8` | Exercise: Equivalent Binary Trees → 练习：等价二叉树 | 练习实现并测试 Walk 来遍历二叉树并向通道发送值，再实现 Same 判断两棵树是否保存相同的值。 | Walk 与 Same 实现测试、序列验证。 |
| 101 | `concurrency/9` / `/concurrency/9` | sync.Mutex → sync.Mutex | 介绍如何用互斥机制避免多个 goroutine 同时访问变量产生冲突，并通过 sync.Mutex、Lock、Unlock 与 defer 让代码块以互斥方式执行。 | 互斥机制与 sync.Mutex、Lock/Unlock/defer。 |
| 102 | `concurrency/10` / `/concurrency/10` | Exercise: Web Crawler → 练习：Web 爬虫 | 练习运用 Go 并发特性并行执行 Web 爬虫，在避免重复抓取同一 URL 的同时安全管理已抓取记录。 | Web 爬虫并行与去重、映射并发安全提示。 |
| 103 | `concurrency/11` / `/concurrency/11` | Where to Go from here... → 接下来…… | 汇总 Go 后续学习资源，包括 Go 文档、代码组织指南、标准库和语言规范，以及并发模式视频与幻灯片、通过通信共享内存代码导览、Web 应用教程、一等函数代码导览和 Go 博客。 | 后续文档、规范、并发、Web、函数和博客资源。 |

## 4. UI catalog（113/113）

逐 key 核对完整 source/target、kind、变量占位符以及实际模板引用。普通英文与正式技术身份区分；保留代码、产品名、文件名、币种与状态名。

| Key | Kind | English source | zh-CN target | 结果 |
|---|---|---|---|---|
| `editor.format` | plain | Format | 格式化 | 未发现独立 UI finding |
| `editor.imports` | plain | Imports | 导入 | 未发现独立 UI finding |
| `editor.kill` | plain | Kill | 终止 | 未发现独立 UI finding |
| `editor.off` | plain | Off | 关闭 | 未发现独立 UI finding |
| `editor.on` | plain | On | 开启 | 未发现独立 UI finding |
| `editor.reset` | plain | Reset | 重置 | 未发现独立 UI finding |
| `editor.run` | plain | Run | 运行 | 未发现独立 UI finding |
| `editor.syntax` | plain | Syntax | 语法高亮 | 未发现独立 UI finding |
| `error.not_found` | plain | 404 page not found | 404 页面未找到 | 未发现独立 UI finding |
| `execution.build_failed` | plain | Go build failed. | Go 构建失败。 | 未发现独立 UI finding |
| `execution.communication_error` | plain | Error communicating with remote server. | 与远程服务器通信时出错。 | 未发现独立 UI finding |
| `execution.exited` | plain | Program exited | 程序已退出 | 未发现独立 UI finding |
| `execution.test_failed` | plain | {count} test failed. | {count} 个测试失败。 | 未发现独立 UI finding |
| `execution.tests_failed` | plain | {count} tests failed. | {count} 个测试失败。 | 未发现独立 UI finding |
| `execution.tests_passed` | plain | All tests passed. | 所有测试均已通过。 | 未发现独立 UI finding |
| `execution.vet_failed` | plain | Go vet failed. | Go vet 检查失败。 | 未发现独立 UI finding |
| `execution.waiting` | plain | Waiting for remote server... | 正在等待远程服务器…… | 未发现独立 UI finding |
| `feedback.context` | plain | Context | 上下文 | 未发现独立 UI finding |
| `feedback.issue_body` | plain | Change the title above to describe your issue and add your feedback here, including code if necessary | 请将上方标题改为对问题的简短描述，并在此添加你的反馈；如有必要请附上代码。 | 未发现独立 UI finding |
| `feedback.issue_title` | plain | x/website/_content/tour: [REPLACE WITH SHORT DESCRIPTION] | x/website/_content/tour: [请替换为简短描述] | 未发现独立 UI finding |
| `feedback.open` | plain | Send feedback about this page | 发送本页反馈 | 未发现独立 UI finding |
| `footer.development_log` | plain | Development log | 开发记录 | 未发现独立 UI finding |
| `footer.github` | plain | GitHub | GitHub | 未发现独立 UI finding |
| `footer.home` | plain | Home | 首页 | 未发现独立 UI finding |
| `footer.unofficial` | plain | Yongye · Unofficial community multilingual translation project | 永夜 · 非官方社区多语言翻译项目 | 未发现独立 UI finding |
| `header.about_project` | plain | About this project | 关于此项目 | 未发现独立 UI finding |
| `module.basics.description` | rich | <p>The starting point, learn all the basics of the language.</p><p>Declaring variables, calling functions, and all the things you need to know before moving to the next lessons.</p> | <p>从这里开始，学习这门语言的基础知识。</p><p>声明变量、调用函数，以及进入下一课前需要了解的一切。</p> | 未发现独立 UI finding |
| `module.basics.title` | plain | Basics | 基础 | 未发现独立 UI finding |
| `module.concurrency.description` | rich | <p>Go provides concurrency features as part of the core language.</p><p>This module goes over goroutines and channels, and how they are used to implement different concurrency patterns.</p> | <p>Go 在语言层面提供了并发支持。</p><p>本模块介绍 goroutine 和通道，以及如何使用它们实现不同的并发模式。</p> | 未发现独立 UI finding |
| `module.concurrency.title` | plain | Concurrency | 并发 | 未发现独立 UI finding |
| `module.generics.description` | rich | <p>Learn how to use type parameters in Go functions and structs.</p> | <p>学习如何在 Go 函数和结构体中使用类型参数。</p> | 未发现独立 UI finding |
| `module.generics.title` | plain | Generics | 泛型 | 未发现独立 UI finding |
| `module.methods.description` | rich | <p>Learn how to define methods on types, how to declare interfaces, and how to put everything together.</p> | <p>学习如何为类型定义方法、如何声明接口，以及如何将它们组合起来。</p> | 未发现独立 UI finding |
| `module.methods.title` | plain | Methods and interfaces | 方法和接口 | 未发现独立 UI finding |
| `module.using_tour.description` | rich | <p>Welcome to a tour of the <a href="https://go.dev">Go programming language</a>. The tour covers the most important features of the language, mainly:</p> | <p>欢迎来到 <a href="https://go.dev">Go 编程语言</a>之旅。本教程主要介绍该语言最重要的特性：</p> | 未发现独立 UI finding |
| `module.using_tour.title` | plain | Using the tour | 使用本教程 | 未发现独立 UI finding |
| `site.architecture_languages` | plain | The server, templates, CSS, JavaScript, images, and fonts are shared where practical. Each language independently maintains course translations, UI text, terminology, and state. Simplified Chinese is the first delivered language, with room for more. | 公共服务端、模板、CSS、JavaScript、图片和字体等尽量共享；各语言独立维护课程译文、UI 文案、术语与状态。简体中文是第一种交付语言，后续可扩展其他语言。 | 未发现独立 UI finding |
| `site.architecture_playground` | plain | Go examples in the browser run through a controlled remote Playground proxy; production does not expose the local /socket code-execution endpoint. | 浏览器中的 Go 示例通过受控的远程 Go 语言演练场代理运行；生产环境不直接开放本地 /socket 代码执行接口。 | 未发现独立 UI finding |
| `site.architecture_title` | plain | Traceable, controlled, and extensible architecture | 可追踪、受控并可扩展的架构 | 未发现独立 UI finding |
| `site.architecture_upstream` | plain | The project continuously records the official upstream commit, preserving a traceable baseline for future source updates. | 项目持续记录官方 upstream commit，为后续同步官方源码保留可追踪的基线。 | F04 |
| `site.browser_title` | plain | Yongye · A Tour of Go Multilingual Translation Project | 永夜 · Go 语言之旅多语言翻译项目 | 未发现独立 UI finding |
| `site.community_version` | plain | Community translation | 社区翻译版本 | 未发现独立 UI finding |
| `site.continue_learning` | plain | Continue learning at go.dev | 继续在 go.dev 学习 | 未发现独立 UI finding |
| `site.continue_learning_description` | plain | A Tour of Go is only the beginning. After completing it, visit go.dev for official documentation, tutorials, the standard library reference, the language specification, and more Go learning resources. | Go 语言之旅只是入门。完成本教程后，可以继续前往 go.dev 查阅 Go 官方文档、教程、标准库参考、语言规范和其他学习资源。 | 未发现独立 UI finding |
| `site.continue_learning_title` | plain | Continue learning Go | 继续学习 Go | 未发现独立 UI finding |
| `site.course_pages` | plain | Course pages | 课程页面 | 未发现独立 UI finding |
| `site.current_language` | plain | Current language | 当前语言 | 未发现独立 UI finding |
| `site.current_projects` | plain | Current translation project | 当前翻译项目 | 未发现独立 UI finding |
| `site.development_environment` | plain | Development environment | 开发环境 | 未发现独立 UI finding |
| `site.development_log` | plain | Development log: A Tour of Go Multilingual Translation Project | 开发记录：《Go 语言之旅多语言翻译项目》 | 未发现独立 UI finding |
| `site.enter_tour` | plain | Enter the tour | 进入教程 | 未发现独立 UI finding |
| `site.environment` | plain | Environment | 环境 | 未发现独立 UI finding |
| `site.how_it_works` | plain | How the project works | 项目如何工作 | 未发现独立 UI finding |
| `site.how_it_works_intro` | plain | Course localization is not sentence-by-sentence replacement. It is a workflow built around complete content units, traceable review states, and verifiable release artifacts. | 课程本地化不是逐句文本替换，而是围绕完整内容单元、可追踪审核状态和可验证发布产物构建的工作流。 | 未发现独立 UI finding |
| `site.intro` | plain | A community-maintained translation project for official Go learning content. Simplified Chinese is the first available language, and the structure can grow to support more languages and Go content. | 这是一个由社区维护的 Go 官方学习内容翻译项目。当前首先提供简体中文，后续可自然扩展至其他语言和其他 Go 内容。 | 未发现独立 UI finding |
| `site.issue_feedback` | plain | GitHub Issues | GitHub Issues 问题反馈 | 未发现独立 UI finding |
| `site.language_versions` | plain | Language versions | 语言版本 | 未发现独立 UI finding |
| `site.latest_release` | plain | Latest release | 最近发布 | 未发现独立 UI finding |
| `site.no_affiliation` | plain | This project is not affiliated with, authorized by, or endorsed by the Go project. | 本项目与 Go 项目不存在隶属关系，未经 Go 项目授权，也未获得 Go 项目的认可或背书。 | 未发现独立 UI finding |
| `site.official_upstream` | plain | Official upstream | 官方 upstream | F05 |
| `site.official_version` | plain | Official A Tour of Go | 官方 Go 语言之旅 | 未发现独立 UI finding |
| `site.open_official_tour` | plain | Open the official tour | 打开官方教程 | 未发现独立 UI finding |
| `site.operations_note` | plain | This site may display advertising to help cover infrastructure costs such as servers, bandwidth, and CDN services, as well as the ongoing cost of maintaining the project. The source code remains public, and self-hosted deployments do not enable this site's advertising configuration by default. | 本站可能展示广告，以帮助分担服务器、带宽、CDN 等基础设施费用和项目持续维护成本。项目源码保持公开，自行部署时默认不启用本站广告配置。 | 未发现独立 UI finding |
| `site.project_links` | plain | Project links | 项目链接 | 未发现独立 UI finding |
| `site.project_status` | plain | Project status | 项目状态 | 未发现独立 UI finding |
| `site.source_code` | plain | GitHub source code | GitHub 项目源码 | 未发现独立 UI finding |
| `site.start_learning` | plain | Start learning | 开始学习 | 未发现独立 UI finding |
| `site.title` | plain | A Tour of Go Multilingual Translation Project | Go 语言之旅多语言翻译项目 | 未发现独立 UI finding |
| `site.tour_description` | plain | An interactive introduction to the Go programming language. | 面向 Go 编程语言的交互式入门课程。 | 未发现独立 UI finding |
| `site.translation_validation` | plain | Translation and validation | 翻译与校验 | 未发现独立 UI finding |
| `site.translation_validation_intro` | plain | The project keeps the learning experience close to the official source while checking every release before publication. | 项目尽量保持与官方源码一致的学习体验，并在每次发布前完成校验。 | 未发现独立 UI finding |
| `site.unofficial` | plain | Maintained by Yongye · Unofficial community multilingual translation project | 永夜维护 · 非官方社区多语言翻译项目 | 未发现独立 UI finding |
| `site.upstream_baseline` | plain | Official source baseline | 官方源码基线 | 未发现独立 UI finding |
| `site.upstream_commit_time` | plain | Upstream commit time | 上游提交时间 | 未发现独立 UI finding |
| `site.validation_examples` | plain | Go examples with translatable natural-language comments also enter the unified validation workflow; all other examples continue to use the official source directly. | 包含可翻译自然语言注释的 Go 示例也进入统一校验流程；其余示例继续直接使用官方源码。 | 未发现独立 UI finding |
| `site.validation_page_unit` | plain | Translations use complete course pages as their unit. | 以完整课程页面作为翻译单位。 | 未发现独立 UI finding |
| `site.validation_present` | plain | Each release is parsed with present. | 每次发布都会经过 present 解析。 | 未发现独立 UI finding |
| `site.validation_render` | plain | Rendered pages are checked before release. | 发布前会检查渲染后的页面。 | 未发现独立 UI finding |
| `site.validation_structure` | plain | The page structure is compared with the official source. | 页面结构会与官方源码进行比较。 | 未发现独立 UI finding |
| `site.workflow_process` | plain | Each unit moves through translation, automatic validation, Translation Quality Review, promotion, ready, projection, and publish; generated translations are never published directly. | 每个单元依次经过 translation、automatic validation、Translation Quality Review、promotion、ready、projection 和 publish；译文不会在生成后直接发布。 | 未发现独立 UI finding |
| `site.workflow_publish` | plain | Publishing builds a complete localized projection from canonical ready candidates, requires every workflow TranslationUnit to be ready, then creates the production binary, release.json, and SHA256SUMS and verifies the complete bundle. | 发布从 canonical ready candidates 构建完整本地化 projection，要求所有 workflow TranslationUnit 均为 ready，再生成生产二进制、release.json 和 SHA256SUMS，并验证整个 bundle 的完整性。 | F06 |
| `site.workflow_review` | plain | Automatic checks protect structure, parse present content, compare it with the official source, validate rendering and pages, and check Example Go content. An independent translation quality review is still required before promotion. | 自动校验覆盖结构保护、present 解析、与官方源码的结构比较、渲染与页面验证，以及 Example Go 内容校验。通过这些检查后，仍须独立完成翻译质量审核，才可 promotion。 | 未发现独立 UI finding |
| `site.workflow_title` | plain | From TranslationUnit to production | 从 TranslationUnit 到正式发布 | 未发现独立 UI finding |
| `site.workflow_units` | plain | TranslationUnit represents both complete Pages and eligible Examples: a Page is a complete present.Section, while an Example is a complete .go file containing translatable natural-language comments. | TranslationUnit 统一表示完整的 Page 和符合条件的 Example：Page 是完整的 present.Section，Example 是包含可翻译自然语言注释的完整 .go 文件。 | 未发现独立 UI finding |
| `support.address` | plain | Address | 地址 | 未发现独立 UI finding |
| `support.advertising_title` | plain | Advertising notice | 广告说明 | 未发现独立 UI finding |
| `support.asset` | plain | Asset | 资产 | 未发现独立 UI finding |
| `support.copied` | plain | Copied | 已复制 | 未发现独立 UI finding |
| `support.copy_address` | plain | Copy address | 复制地址 | 未发现独立 UI finding |
| `support.copy_reference` | plain | Copy reference | 复制支持备注 | 未发现独立 UI finding |
| `support.copy_uid` | plain | Copy UID | 复制 UID | 未发现独立 UI finding |
| `support.intro` | plain | You can also voluntarily support the continued maintenance of this language version. Your support helps this version continue to be maintained and developed. | 您也可以自愿支持简体中文版本的持续维护。您的支持将帮助这一语言版本持续维护和发展。 | 未发现独立 UI finding |
| `support.minimum_deposit` | plain | Receiving-side minimum | 收款侧最低金额 | 未发现独立 UI finding |
| `support.network` | plain | Network | 网络 | 未发现独立 UI finding |
| `support.platform_help` | plain | Same-platform users can use an internal UID transfer. Check the platform for details. | 同平台用户可使用 UID 站内转账，具体以平台显示为准。 | 未发现独立 UI finding |
| `support.platform_title` | plain | Platform internal transfer (optional) | 平台内转账（可选） | 未发现独立 UI finding |
| `support.reference_help` | plain | If your payment service supports a note or reference, you can use this value. | 如果付款服务支持备注或付款参考信息，可以使用此值。 | 未发现独立 UI finding |
| `support.reference_label` | plain | Support reference | 支持备注 | 未发现独立 UI finding |
| `support.section_title` | plain | Support & operating costs | 支持与运营成本 | 未发现独立 UI finding |
| `support.translation_title` | plain | Support this language version | 支持简体中文版本 | 未发现独立 UI finding |
| `support.uid` | plain | UID | UID | 未发现独立 UI finding |
| `support.usdc_network_only` | plain | Send USDC only through the Base network. | 仅通过 Base 网络发送 USDC。 | 未发现独立 UI finding |
| `support.usdt_network_only` | plain | Send USDT only through the Tron (TRC20) network. | 仅通过 Tron (TRC20) 网络发送 USDT。 | 未发现独立 UI finding |
| `support.wrong_network_warning` | plain | Using the wrong asset or network may result in loss of funds. | 使用错误的资产或网络可能导致资金损失。 | 未发现独立 UI finding |
| `theme.dark` | plain | Dark theme | 深色主题 | 未发现独立 UI finding |
| `theme.light` | plain | Light theme | 浅色主题 | 未发现独立 UI finding |
| `theme.system` | plain | System theme | 跟随系统 | 未发现独立 UI finding |
| `theme.toggle` | plain | Toggle theme | 切换主题 | 未发现独立 UI finding |
| `toc.title` | plain | Table of Contents | 目录 | 未发现独立 UI finding |
| `tour.list_description` | plain | Browse the modules and lessons in A Tour of Go, an interactive introduction to the Go programming language. | 浏览 Go 语言之旅的模块和课程：一门面向 Go 编程语言的交互式入门课程。 | 未发现独立 UI finding |
| `tour.list_heading` | plain | Welcome to a tour of Go | 欢迎来到 Go 语言之旅 | 未发现独立 UI finding |
| `tour.list_title` | plain | Course directory — A Tour of Go | 课程目录 — Go 语言之旅 | 未发现独立 UI finding |
| `tour.title` | plain | A Tour of Go | Go 语言之旅 | 未发现独立 UI finding |

## 5. Article metadata（7/7）

| Article | English title / subtitle | zh-CN title / subtitle | 结果 |
|---|---|---|---|
| basics.article | Packages, variables, and functions. / Learn the basic components of any Go program. | 包、变量和函数 / 学习任意 Go 程序的基本组成部分。 | 模块/课程主题及描述对应，未发现独立 finding |
| concurrency.article | Concurrency / Go provides concurrency constructions as part of the core language. This lesson presents them and gives some examples on how they can be used. | 并发 / Go 在语言层面提供并发构造。本课介绍这些构造及其使用方式。 | 模块/课程主题及描述对应，未发现独立 finding |
| flowcontrol.article | Flow control statements: for, if, else, switch and defer / Learn how to control the flow of your code with conditionals, loops, switches and defers. | 流程控制语句：for、if、else、switch 和 defer / 学习如何通过条件语句、循环、switch 和 defer 控制代码流程。 | 模块/课程主题及描述对应，未发现独立 finding |
| generics.article | Generics / Go supports generic programming using type parameters. This lesson shows some examples for employing generics in your code. | 泛型 / Go 通过类型参数支持泛型编程。本课展示如何在代码中使用泛型。 | 模块/课程主题及描述对应，未发现独立 finding |
| methods.article | Methods and interfaces / This lesson covers methods and interfaces, the constructs that define objects and their behavior. | 方法和接口 / 本课介绍方法和接口，即用于定义对象及其行为的构造。 | 模块/课程主题及描述对应，未发现独立 finding |
| moretypes.article | More types: structs, slices, and maps. / Learn how to define types based on existing ones: this lesson covers structs, arrays, slices, and maps. | 更多类型：结构体、切片和映射 / 学习如何基于现有类型定义新类型：本课涵盖结构体、数组、切片和映射。 | 模块/课程主题及描述对应，未发现独立 finding |
| welcome.article | Welcome! / Learn how to use this tour: including how to navigate the different lessons and how to run code. | 欢迎！ / 了解如何使用本教程：如何在不同课程之间导航，以及如何运行代码。 | 模块/课程主题及描述对应，未发现独立 finding |

## 6. Eligible Example context（19/19）

19 个 eligible Example 与 103 个 Page 构成 exporter 的 122 个 ready TU；本轮只核对组合语言和技术身份，不重复 TU QC，也不生成新的 A-only evidence。

| Example | Source SHA-256 | Target SHA-256 | 组合检查 |
|---|---|---|---|
| `example:basics/numeric-constants.go` | `338906e7c0e0d5e81312c97b37638442b48a621d59e69215be78eed6bd003544` | `27fedddb430619798e50fdd0cbafc78743b2166e167e5b37775d55c22d77aa1b` | 位移及二进制数注释保留数值与运算方向；未发现独立 Example finding |
| `example:basics/type-inference.go` | `fb638103bfaf5990d88398765cf801cee94cd8e199cace94740cebe562afc33d` | `2581ea52485a51eed438dc72585d702948ea68dd2d80e072956d41527840e32e` | 变量 v 修改提示与输出字面量边界；未发现独立 Example finding |
| `example:concurrency/channels.go` | `8c3ce8583c8274e42ee0522989bf4cf2003b6f8045bcb6b16a6a79364f97aa70` | `2db4d19d1c3a1ff490b202eb1c1463079e61c7db6c361fc3010d0392948b022e` | 通道发送/接收注释与变量身份；未发现独立 Example finding |
| `example:concurrency/exercise-equivalent-binary-trees.go` | `184cbbd1e662b64de6e6928d4af6f2469c7bccdbc9a8b5f477c1b694b9ab02b1` | `7e9342acc36e7480b78c731fac5e52342624b3ec9c539abf3d3937ab25aab081` | Walk/Same 说明与树和通道身份；未发现独立 Example finding |
| `example:concurrency/exercise-web-crawler.go` | `bd6226dcae3b663a3aa1cbf502d840357ac0efb6de46e7a66612ca2834cf5e37` | `3cf48de43fe78d8691853860517551629fff5b88cf46013755e701241a7a7174` | 递归抓取及 TODO、fakeFetcher 的教学注释；示例输出/字符串不作为普通文案；未发现独立 Example finding |
| `example:concurrency/mutex-counter.go` | `74488ecc347a123c8538069175ffeef5ea38577bb37b2c7a9ceb6bba47ab02b4` | `4a2696b4934fbeb497de2551949e7ea868d919aff206bf3a7894482a7e43bfb8` | 互斥锁、计数器、映射注释；未发现独立 Example finding |
| `example:flowcontrol/if-and-else.go` | `9d3030966f45fb90105c0325c9a090e8ac3fce2e7c4b10106d8f75caf0e536cf` | `0cdc1c2a8c77f71638d3183d1d0fd5a4fba73f1852ad7c996e02784ff91e109a` | if 短语句的 v 作用域注释；未发现独立 Example finding |
| `example:generics/index.go` | `398dd72a4b01efa279d571667bedbcccd1bbbceaeb77218635db48edf38fd983` | `221bed57ef9b29cbcfe36c690220eb2557c41e7785790846702f2576acc4280c` | Index、comparable 约束与切片类型注释；未发现独立 Example finding |
| `example:generics/list.go` | `ab72fc4fd321f507abde796abe0830876e0f8bcd8661d9ce4ac34c3da2f68060` | `da99d4364204250f673995a42deb4423d2f53745805f8c5103f9ad7d8bcde65e` | 单向链表和任意类型；未发现独立 Example finding |
| `example:methods/exercise-reader.go` | `7f5acb25434e41b1641fffd602725903cd2e217fb7f8809596c4369ac0900137` | `eaeb6666f8fcf804f3dfdd1ba20900a2750538a38097326549dc549031905820` | TODO Read 签名及 MyReader；未发现独立 Example finding |
| `example:methods/exercise-stringer.go` | `b5bd782b7e0e7cd9541df782ccac827e8373a0867011f3fc998b8895fb470efc` | `ffcaf5ccbd52b6e088416614ad10e7e46af8bacefac29211e89bd515716c03b5` | TODO String 签名与 IPAddr；未发现独立 Example finding |
| `example:methods/interfaces-are-satisfied-implicitly.go` | `44e0699af42c651abaa67a36b4c48143d33a8651adb0a6bb8e285b65ec058dc2` | `0e719925f60f127be033ec587ff34d5607ad6eb73c9ca59970aa2ea4eb9ff917` | 接口隐式实现的注释；未发现独立 Example finding |
| `example:methods/interfaces.go` | `2530ef039212284377a46fe1063db6206d8db3a42a8138c6eed44275bb7eb10b` | `5879a71a6159014671192e1e85320489cdc73700c17ec903b9cf363da2e318ee` | Abser 实现及指针/值区别；未发现独立 Example finding |
| `example:moretypes/append.go` | `655ee5085fec61bcb38c9f029741bb1a06a414f94b8b36ed0362055b0d6b10bb` | `94d5c2878fb7f6d21f50a9961b196942cd4ca73564e3f853ffa0ff361b305a03` | append 对 nil 切片及增长注释；未发现独立 Example finding |
| `example:moretypes/exercise-fibonacci-closure.go` | `a04ba02819628af3c95c045330a5ce733f9f182e755e6ba74e78c0aea602530c` | `1ec4b47beb1768dfd102b64d67b14dba067b36805fb1a699ae64fd76d8049f0d` | fibonacci 返回函数的注释；未发现独立 Example finding |
| `example:moretypes/pointers.go` | `bbc4a25d868979e959aa383f0de7894135e7f8ae4b2d766e653a033178a9a378` | `1e4746e0f45fbf670110c4f34f4b6fcf25452b163e2c91d79755e15a369588bf` | 指向/取值/通过指针运算的注释保留；F02/F03 位于 Page/SEO 而非 Example；未发现独立 Example finding |
| `example:moretypes/slice-len-cap.go` | `b2e5f7a96c8a04998c150ebe6ce344bc198db8b18f4826e6a85ff75ae3033f98` | `46819860d2bf3a99eb124948e4169f612c1987c05a7f0e3e8522a895c6ecc2d7` | 重新切片、长度与元素范围；未发现独立 Example finding |
| `example:moretypes/slices-of-slice.go` | `545cde9f9bc3ec940adbdcac0a801f5e834b6ee3cd5bf1b780f6f81d556562b3` | `51279a906ccd7a630bed63f289e057d236301ff4a21e9308fa29fe4acf9e1de2` | 井字棋与轮流落子；未发现独立 Example finding |
| `example:moretypes/struct-literals.go` | `c54fd1b039d00a926550fd74ac26c6ed6388c8ca6fe043e64ebdaad921ba2761` | `7d209a9cdd6f69f0bb249ababce7cbe62df1855da959a92665e50275649e3d27` | 结构体字面量类型和零值注释；未发现独立 Example finding |

## 7. Other surfaces（22/22 source context）

完整源码的 bytes 均已读取与验证；静态审查聚焦实际可见文案、路由/配置身份、catalog binding 及运行时调用链，不声称已执行代码或验证任意浏览器状态。

| Owner/path | SHA-256 | 静态组合检查 |
|---|---|---|
| `internal/tour/languages.go` | `4d25c9c1883b1475b14a4f2b90c9d4acde272da263881e1d6e9f1c8bfc0fd345` | registry 英文名+autonym 为明确展示身份，zh-CN=简体中文，Current 按 locale 设置，官方 English 及本地 public URL 由 registry 绑定；北京时间/UTC+8/ltr 为当前 profile。其他 locale 非语言评级范围。 |
| `internal/tour/tour.go` | `e5d7bf8252abff3b024bc791114e7b18b5f532c8c02d5d9158482d2079875b40` | initTour 加载 catalog/SEO，list title/description/heading 各自按 UI key；jsBootstrap 与模板使用选定 locale；当前 public identity 与 package 一致。 |
| `internal/tour/production.go` | `04eeecf58d42a55e515067396a25be9b43654232e45df4cc14d97949a2213f50` | Production/Preview HTTP transport 分离且无本地 socket；服务端诊断不等同 UI 文案。inventory 的 execution.running/error 引用没有对应 catalog key，检查实际源码未发现该二者的活跃 UI 调用；不将引用标签本身认作运行时缺陷。 |
| `internal/tour/project.go` | `bd0e9c947ba8af07c11dc22edb4346a291a984eb56d11dc48f97a8d5f1a1612c` | Project 与 UpstreamURL、备案/版权、支持方式和时间格式来自固定配置；中文支付品牌与币种/网络为身份，不能将配置数据当普通文案。 |
| `internal/tour/seo.go` | `dc09d40a9c4a0d3aa9f9699b85a684feb104cb3642b71bca1f08750220397a64` | SEO 路由/description 来自正式投影，list 由独立 UI key 生成；不存在按 Page ID 猜测 route 的必要；公网实际响应未验证。 |
| `_content/js/playground.js` | `c0d45c117b044e8549b4118b46bbe0ca3f1c712c85cf21eecbc1d0d0a551cd14` | HTTPTransport 的 Run、build/vet/test/通信错误由 __tourUIMessages 绑定，原始编译器诊断/程序输出保持技术身份；同文件通用 playground(opts) 不作为已证实 Tour 调用路径。结束标点由共享输出格式拼接，属终端样式，未升为独立语言阻断。 |
| `_content/tour/static/js/app.js` | `099aa1cca5d4e694fc1719411293ea5439dda8f4bbe45a40bf46213e981a51ed` | Angular /tour/、list、课程路由及控制器入口，路径和 redirect 技术身份不翻译。 |
| `_content/tour/static/js/controllers.js` | `0807be157f002b5f91ff55ec1233c4dce6c5932fc5913b6bfde215b67e22308d` | editorUI 与 catalog key 一致；syntax label 与 welcome/1 的组合见 F01；Format 失败分支见 F07。 |
| `_content/tour/static/js/directives.js` | `2d1cc0a600ce3727ae0f9537f79b7500338688dae57737589f22d2bb3ebd0c95` | 目录/反馈控件绑定 toc.title/feedback.open；自定义反馈 URL 为项目仓库，ad lifecycle 日志不是用户文案。 |
| `_content/tour/static/js/page.js` | `c95f29cdf827a5b288fa8296bf7b0b2711fbca0daf607098309825c52e189646` | 初始化 HTTP transport 及主题/cookie 逻辑，无独立需本地化的可见自然语言；不作运行测试。 |
| `_content/tour/static/js/services.js` | `f614587aeca0e46ccde10de9d1fbcb92ba3e558a2eb44ca111d67564c9e5ae73` | 读取 UI 字典、SEO title/description、Run/Format 服务；missing-key 英文诊断是 fallback 分支，未证实 current used key 缺失；$http Format rejection 路径见 F07。 |
| `_content/tour/static/js/support.js` | `2c6fb8da3271a29f19a1e6e0ddd76d5465991d746fcfa152e4b0690b1ebaef10` | 复制操作使用 data-copy-success 与本地化提示；异常为程序诊断，未发现独立可见普通英文。 |
| `_content/tour/static/js/values.js` | `adb346c81037d0c1a65a201ed6191c4f69a24d913ec0861f79b389581f6fed4f` | 五个模块 title/description 使用 bootstrap；反馈目的地为项目 URL；编辑器快捷键及历史 route 映射为技术身份。 |
| `_content/tour/template/action.tmpl` | `db4cb2b06a009d226e7bc42388a4a1e61a31143a388daa36594e7c21314315e0` | present section/list/text/code/image/link/html 模板负责既有 source/target 组合；不改格式或链接。 |
| `_content/tour/template/home.tmpl` | `b4adce4d6cc8370424448467a1d6e017a24a33526874bdfea2e939150ffed401` | 首页 title/intro、项目身份、状态、registry、项目链接、流程与支持说明均取 catalog；F04/F05/F06 确认为实际模板使用的 key。 |
| `_content/tour/template/index.tmpl` | `161962d9073704b9ace70f7e77172e86818c67a52293be9ed6649b50da40168b` | Tour shell title/description、主题、语言选择器、footer 均使用本地化 key 与项目固定身份；课程 metadata 由 SPA 路由更新。 |
| `_content/tour/static/partials/editor.html` | `1fc9e5eb93efcf3f3730f53a0fb6c6990f649a3b0f83602f30200da54685ece2` | 语法高亮、导入、运行、终止、格式化、重置及 on/off 均取 editorUI；确认 F01 的实际控件 label。 |
| `_content/tour/static/partials/feedback-button.html` | `13c33a8869b9afeb14f7d6b6ca769d023e84343886e13a5e0c9504e23b449ed7` | 反馈 SVG 的 title 来自 feedbackMessage；没有独立硬编码自然语言。 |
| `_content/tour/static/partials/lesson.html` | `a0a398aa091b075465a00c565bb9960180a278aee3343f6fd50deedf0cf94864` | 课程链接的 title/description 来自正式 article/module 数据。 |
| `_content/tour/static/partials/list.html` | `89339f5288d56a145a6bd71fef1aa879cfd4e5591984050d7f75d3acab462742` | 目录 heading、模块/课程名称与描述均由正式数据组合，无另加英文文案。 |
| `_content/tour/static/partials/toc-button.html` | `58966d1f04de1bd90a8489efdec9232cb6f212a5ef6e1c260b4b1028bd95e604` | 目录按钮 title 使用 tocMessage，实际 SVG 为图形。 |
| `_content/tour/static/partials/toc.html` | `960edb464cc8c2b40b94c3c2db7bef777b69eba421bbdd08a922f3bf1deefaaf` | 目录条目由模块、article、Page title 组合；链接使用 lesson id 与序号。 |

## 8. Language defect exhaustion

253 项候选均为 source-prose-overlap：93 条 Course SEO、38 条 UI、2 条 Article，其余 120 条 Page/Example context。按完整 source/target 与 glossary 判断：代码关键字、标识符、UI 中有真实身份的产品/文件/状态名、语言自称、URL、数值/变量及 TODO 不直接作为未译缺陷。UI 普通英文残留 F04–F06 来自对当前实际可见自然语言的判断，而不是仅依据机器候选；F01–F03 与 F07 来自完整上下文及组合比较。

本轮检查 mandatory（如 Go 语言之旅、重置、Go 语言演练场、约束、类型选择、类型断言、接口值/类型、具体类型、类型参数）、preferred、forbidden、keep 的现行术语；对常见代码身份/品牌/自称不误判。`site.workflow_process` 中的完整生命周期阶段名与 `site.workflow_review` 中 promotion 作为明确项目术语处理，未把保留工程名称本身当成阻断。上下文明确的“演练场”简称及标题中关键字大小写不单独升级为缺陷。

UI 占位符集合核对通过；Course SEO exact duplicate / normalized duplicate 检查如下：

- exact duplicates: `0`；normalized duplicates: `0`；长度范围 `35–89` Unicode code points。

## 9. 交付与停止

- INPUT_GATE (transport / package identities): PASS
- DOCS_CHECK: PASS（必要 authority 已包含并读取）
- MISSING: 无缺失 Bundle 成员；独立模型选择器档位、当前 Git HEAD、实际 preview/production release identity 未提供/不可核验，后两者不属于本轮 Stage A 静态输入。
- COVERAGE: Page SEO / context 103/103; UI 113/113; Article 7/7; Example context 19/19; Other source context 22/22; exporter TU 122（不重新评级）。
- EXACT_FINDING_COUNT: 7（Page 2，Course SEO 1，UI 3，runtime 1）。
- STAGE_A_DECISION: failed
- RESULT: FAILED — findings unresolved; no passed A baseline.
- STOP_STATUS: return-to-coordinator; do not record-a.
- REMOTE_CALLS_USED: 0
- 未修改 Candidate、UI、SEO、源码或仓库；未执行 record-a、activation、build、preview、publication。

唯一下一步：Coordinator 接收本证据，按实际 owner 核实并决定精确修订范围：F01/F02 进入 Page 正常 revision 生命周期，F03 由 schema v1 SEO 合同判断 currentness 后处理，F04–F06 为 UI 精确修订，F07 交工程角色做有界诊断。不扩大为 122 个 TU 全量重新 QC，不记录 Stage A PASS。
