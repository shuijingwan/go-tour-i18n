# Locale Surface Review Evidence: zh-CN

## Mechanical identity

- locale: `zh-CN`
- review-id: `20261216-zh-CN-tour-current-surface-009`
- reviewer: `chatgpt-zh-CN-reviewer`
- date: `2026-12-16`
- reviewer bundle SHA-256: `e9d26aa4e65b9d2d19e7db22ed635b3f9b19821be2e9e4b52085287ebddefd32`
- review package SHA-256: `1cd44745bd031970ab56b64bc7e9c0f29ab6992d3baf9bb7161291cc61ae3d56`
- coverage: pages=103, ui=113, articles=7, translation_units=122, other_surfaces=22
- production state at scaffold time: `live`
- public identity: `https://go-dev.shuijingwanwq.com/` (`go-dev.shuijingwanwq.com`)

## 1. Input Gate / Mandatory Preflight

- PROJECT: `shuijingwan/go-tour-i18n`; CONTENT_PACKAGE: `tour-v1`; ROLE: Independent Reviewer; TASK: current-locale-surface-successor-review.
- Previous evidence: `20261214-zh-CN-tour-current-surface-008.md`（上传副本文件名带 (2)，以原件 SHA 核实）；SHA-256: `eee8acd37756437e9de7624f1698623c30ecc589379e19f0dc3c53adb227c47a`；bytes: 74755；原 Stage A decision = failed，7 个 finding。未将其视作 passed baseline。
- Evidence scaffold SHA-256: `e0c5de7a507bd1dc715406ef10e30389dc2d1405c8da8669b41af86de27e7993`；bytes: 820。本文件保留上方完整 mechanical identity 原文。
- Reviewer ZIP bytes: 998431；schema_version=2；kind=go-tour-i18n/locale-surface-review-reviewer-bundle；locale=zh-CN。ZIP CRC、成员路径、无重复、exact manifest inventory 11/11、10 个声明 payload SHA-256（含 attention size）全部相符；manifest 自身由外层 ZIP SHA 绑定。
- 正式 package schema_version=2；课程 metadata schema_version=1；package SHA 与 manifest、scaffold 和交接一致。103 个 Page 的完整 source/target 各自 SHA（206/206）及 22 个 other source/context SHA（22/22）、glossary 原文 SHA 均重新计算并核对通过；完整 attention 文件与 package 的 language_attention 对象相等。
- 唯一 Page ID、route、UI key、Article、Example ID 和 other surface path 集合及数量校验通过；103 Page + 19 eligible Example = 122 ready TU。coverage 三方一致。
- CURRENT_CHECK=PASS：消费 Maintainer 提供的正式 current-check 终态；本会话没有重新运行仓库 CLI。当前 Git HEAD、真实 preview/production release identity 未随包提供；本次以 exact current Bundle/package bytes 标识静态审核。inputs 中仅以引用提供的原始 UI/metadata/catalog/registry projection/production projection SHA 由 export/current-check 绑定，不声称脱离原始文件/正式算法重新计算。
- Input Gate: **PASS**。DOCS_CHECK: **PASS**；已通过 go-i18n-mandatory-preflight 技能，完整读取/解码下列八份 authority，核对 manifest SHA 及本任务适用条款；其余不属于本轮动作的 lifecycle 规范不执行。MISSING: 无本轮必要 Bundle authority/member 缺失。

| DOCS_READ（repository path） | 当前 SHA-256 | 本轮使用条款 |
| --- | --- | --- |
| `docs/LANGUAGE_DEFECT_EXHAUSTION.md` | `fdc1e955f847463f6ab661360aa3e50f193db74e3e6b95d323ce022e8f90d071` | Cross-surface Tour adapter；正式接入合同；review-candidate 非 judgment；完整材料、same-class residual。 |
| `AGENTS.md` | `3676ea574f11df7081e1b0e4482801cc45f8303c588b79e638f091a9ae0c8527` | Call-Zero-First；独立 Reviewer；模型与角色；阶段停止。 |
| `docs/WORKFLOW_HANDOFF.md` | `2684c49f21bbdee937b7aec1f6d0ee2fda4a09e12f2c93fdeeddcfa737b7227a` | 合法 current evidence 复用；Reviewer Markdown evidence 格式；Surface handoff。 |
| `docs/CHATGPT_LANGUAGE_GENERATION.md` | `89f558bd5f7313b4fc46d5b34917859012bbf0c1e41ad72894d24fefcbac9679` | Reviewer session、完整 Stage A、finding 回流与 0 semantic RDC。 |
| `docs/COURSE_SEO_METADATA.md` | `6f9f55691f61bfaee671f3a5b32c20b3907bde5460c57ade9b7f648605e8a6ea` | Schema v1 兼容边界（Page source/ready target/glossary、长度/重复/route）；不套 v2。 |
| `docs/GLOSSARY_REVIEW.md` | `9fef70eb17dc8ab49e793ddd49d7beb402f12b154b4edbc14581783702baa803` | Versionless locale authority；完整术语决策与独立 downstream review。 |
| `docs/LOCALE_SURFACE_REVIEW.md` | `683414ea0d57b9696d12c4b4ae58b13d96e2fc71f657bae299df801a3defca41` | Stage A coverage、shared shell/navigation、审核时点、evidence、freshness、缺陷回流、v2 attention。 |
| `docs/TRANSLATION_QUALITY_REVIEW.md` | `86788cb7275a0564868b74e0fd4d2d3cf19e017addeafbca4ab883e09df22884` | TU QC 与 Surface 边界；独立审核、same-class 扫描、Present 可见文本。 |

### 绑定输入 identities

- `ui_english_sha256`: `a5af198a9eeae959486a4cb4d270cf0223fafb9835b9688091e36d6cf45e2fff`
- `ui_locale_sha256`: `5d0d23cdd44704760529d397418a149f8a2d51ffd57663fa96396dca2cbe9765`
- `glossary_sha256`: `8274adcbf02829356d814a6bed6b77bf9e4508d850c0eed7efabd1fcbecbe54c`
- `article_metadata_sha256`: `b35eec52636238836fb9d904dbf03a627a2ccd95dc4279567e13001f32b836a6`
- `course_metadata_sha256`: `9ff59e3f17c09b67bf9b28993dad4533ac22bc5a1ffdc6c844fad6ea3640687e`
- `catalog_source_sha256`: `88c11fabacffee1a3ed600f6f8fcb200e3c91a67d4c6eb8a68fd7a87e7989734`
- `languages_config_sha256`: `4d25c9c1883b1475b14a4f2b90c9d4acde272da263881e1d6e9f1c8bfc0fd345`
- `languages_review_projection_sha256`: `c011b96c62642154fe166758c7a0dd10437905c88f4757e4515770f631875086`
- `project_config_sha256`: `bd0e9c947ba8af07c11dc22edb4346a291a984eb56d11dc48f97a8d5f1a1612c`
- `seo_config_sha256`: `dc09d40a9c4a0d3aa9f9699b85a684feb104cb3642b71bca1f08750220397a64`
- `production_public_identity_sha256`: `5848326f01e7c7a7d0dc0c0143873318be8b3aec69de9bc1525557b2e0ac2518`
- glossary: `locales/zh-CN/glossary.yaml`；完整 mandatory / preferred / forbidden / keep 已读取；SHA 同上。当前 103/103 个 Course SEO record 的 glossary_sha256 均等于当前 glossary SHA；旧 008 的混合历史绑定不再作为本轮的现状。
- attention: `machine/language-review-candidates.json` / `1526be42cc4bd88bf4ff1915101f5157fb493c16bd74bbe062841189ccd11dea`；bytes 97498；schema `go-learning/language-review-attention/v1`；locale zh-CN；policy Reference `locales/zh-CN/locale.json` / `42e7081387691e93dc3547f2fc3b3d40a945435b97403f23c22909fbe3b73ee8`；implementation identity `eb6dd0e5574a067ccf76830eb20a18e26f270ce1ce9eeadc4daaec223630dfd5`。Policy/implementation 是 export 已绑定的 machine reference，本轮不冒充独立重跑 scanner。

## 2. 实际审核范围、可信复用和 Stage A 判据

008 证据经过 exact SHA 绑定且保留逐项记录，允许复用明确相等的局部证据，但不允许从 008 FAILED 推导 A gate。此次实际读取全量 current source/target/glossary（包含当前 103 个完整 Page、19 个 eligible Example、113 个 UI source/target、7 个 Article pair 和 22 个源码 context），逐页重新比较 SEO。008 没有逐页列出 Page target SHA，因此不冒充能够从旧 evidence 证明其余 101 个完整 Page bytes 未变；本轮重新读取全部 103 个完整 Page，附上逐页 current hashes。

| 范围 | 当前数量 | 实际重新审核 / 证据复用 |
| --- | --- | --- |
| Page / schema v1 Course SEO | 103 | 103/103 当前完整 source/target/description/route 比较；其中 F01/F02 重点 Page 2 个，F03 description 1 个；与旧逐页记录比对，102 个 description 字符串相同，Index 37 的 1 条 description 更改。所有页当前 glossary binding 一致，不从 description 相等推导 Page target 相等。 |
| UI message | 113 | 113/113 exact key/kind/source/target 比较；110 个 source/target/kind 与旧逐 key evidence 相同，复用既有语言判断并审查当前组合；3 个目标 UI 新鲜判断（F04–F06）。5 个 rich markup 对比、全部 placeholder 集合对比通过。 |
| Article metadata | 7 | 7/7 source title/subtitle 与 target title/subtitle 与旧逐项记录 exact 相等；重新读取并结合模块/列表/课程导航检查；复用原语义判断。 |
| Eligible Example | 19 | 19/19 source/target 当前完整文本读取、逐文件双 SHA 与旧 evidence exact 相等；复用可信独立组合语义结论；尤其重查 pointers.go 和 teaching-comment/identifier attention；只作组合上下文，不重复 QC。 |
| Other surface | 22 | 22/22 当前完整 source bytes 核对；21 个 SHA 与旧逐文件证据相同，复用未变源的证据；controllers.js SHA 改变，fresh 静态审阅；共享 shell、目录、路由、UI binding、Format/Run 与 SEO 路径再次直接检查当前实际 source。 |
| TranslationUnit | 122 | Exporter 的 ready TU 集合 103 Page + 19 Example；全部有语义组合上下文，不生成任何 A/B/C/D，不重新审核 TU lifecycle。 |
| Language attention | 250 | 250/250 candidate locator/context 在完整 current source/target 和 glossary 下检查；无自动评级、无遗漏的确定阻断。 |

判断依据：忠实度、Go 技术语义、glossary、自然度、操作/导航命名组合、残留普通英文、富文本/变量/route identity、SEO 不扩大语义。政策候选只能帮助定位，旧工程 PASS 不能决定语言 passed；对 unchanged 证据只在可验证的内容身份上复用。

## 3. 原 F01–F07 独立关闭检查

### F01 — welcome/1 操作名称组合一致性：CLOSED

- 旧 target: `[[javascript:highlightAndClick(".syntax-checkbox")][语法]] 按钮`；source 结尾的交互段明确对应 syntax button 与 syntax highlighting。
- 当前完整 Page source 同位置：`[[javascript:highlightAndClick(".syntax-checkbox")][syntax]] button.`；当前 target：`[[javascript:highlightAndClick(".syntax-checkbox")][语法高亮]]按钮，即可开启或关闭语法高亮。`。
- 当前 UI `editor.syntax` = “语法高亮”；`editor.on/off` = “开启/关闭”；glossary preferred syntax highlighting = “语法高亮”。controllers.js:29–37 读取 editor keys，editor.html 的 a.syntax-checkbox 显示 editorUI.syntax + toggle-state。
- 链接 href 不变；同完整 welcome/1 的 `#run` = 运行、`#format` = 格式化、logo = Go 语言之旅、prev/next/right arrow、菜单及快捷键均与实际控件语义对应。当前 SEO 也明确“切换语法高亮”，无相邻不一致。
- 关闭依据：实际控件名称、正文 label 和语义相同；非仅比对改字。当前 Page source SHA `1f581133d7fa40e6490418c6789a60a2f5e1de26c9c86d7eb6120cb58b145857`，target SHA `5a16ea0699d966a81829e8bef039653e1326342766f93166199fcb00c9fd1573`.

### F02 — moretypes/1 指针技术语义：CLOSED

- 旧 target 末句：“与 C 不同，Go 没有指针运算。”；source: “Unlike C, Go has no pointer arithmetic.”。
- 当前 target 原句：“与 C 不同，Go 不支持指针算术运算。”将否定范围严格限定为 pointer arithmetic；前段仍解释 & 获得指针、* 得到所指值、nil 零值及解引用/间接引用。
- 同页嵌入教学注释精确为 `fmt.Println(*p) // 读取 i，使用指针 p` 与 `*p = 21         // 设置 i，使用指针 p`；对应 source read/set i through the pointer p；i 为值变量、p 为指针，无 ip 等错误身份。完整 Example moretypes/pointers.go 的 `*p = *p / 37` 是通过指针对 j 的值做除法而非地址算术，不与译文矛盾。
- 同类范围：完整 Page、指向结构体的指针、指针接收者/间接引用、相关 Example 和 SEO；没有另一个“Go 不支持指针运算”式错误泛化。
- 关闭依据：source、完整 target、教学代码及相邻概念一致。当前 Page source SHA `7706eaf0d46acc79fdad3b7953e5571bf404551d71aaefafd8ba79f5761f9806`，target SHA `1b26c458409323a300953c92686561932980f03cc53d17abf4882079c67ab928`.

### F03 — moretypes/1 Course SEO：CLOSED

- 位置：`locales/zh-CN/course-metadata.json`，page_id=moretypes/1，route=/moretypes/1（公开路由 /tour/moretypes/1）。
- 旧 description：“介绍保存内存地址的指针、指针类型及其零值，以及取地址和解引用运算，并说明 Go 不支持指针运算。”
- 当前 description：“介绍保存内存地址的指针、指针类型及其零值，以及取地址和解引用运算，并说明 Go 不支持指针算术运算。”
- 与当前完整 source 和 target 的取地址、解引用、零值及 pointer arithmetic 限定一致；未产生新的扩写、其他语义丢失或 route mismatch。当前 description 的 Page source、target、glossary SHA 绑定均已核对。

### F04 — UI / site.architecture_upstream：CLOSED

- 位置：`internal/tour/ui/zh-CN.json`，`site.architecture_upstream`，kind=plain。
- English source: The project continuously records the official upstream commit, preserving a traceable baseline for future source updates.
- 旧 target: 项目持续记录官方 upstream commit，为后续同步官方源码保留可追踪的基线。
- 当前 target: 项目持续记录官方上游提交，为后续同步官方源码保留可追踪的基线。
- “官方上游提交”准确表达 official upstream commit，与 site.upstream_commit_time “上游提交时间”及 site.upstream_baseline “官方源码基线”一致。home.tmpl:79 取该 key，保留持续记录、可追踪及后续更新目的。

### F05 — UI / site.official_upstream：CLOSED

- 位置：`internal/tour/ui/zh-CN.json`，`site.official_upstream`，kind=plain。
- English source: Official upstream
- 旧 target: 官方 upstream
- 当前 target: 官方上游
- “官方上游”忠实对应链接 label；home.tmpl:57 使用 ui key，.UpstreamURL 在 project.go 指向 https://github.com/golang/website；保留官方属性、链接位置与 destination。

### F06 — UI / site.workflow_publish：CLOSED

- 位置：`internal/tour/ui/zh-CN.json`，`site.workflow_publish`，kind=plain。
- English source: Publishing builds a complete localized projection from canonical ready candidates, requires every workflow TranslationUnit to be ready, then creates the production binary, release.json, and SHA256SUMS and verifies the complete bundle.
- 旧 target: 发布从 canonical ready candidates 构建完整本地化 projection，要求所有 workflow TranslationUnit 均为 ready，再生成生产二进制、release.json 和 SHA256SUMS，并验证整个 bundle 的完整性。
- 当前 target: 发布时，从 canonical ready candidates 构建完整的本地化 projection，要求工作流中的所有 TranslationUnit 均为 ready，再生成生产二进制文件、release.json 和 SHA256SUMS，并验证整个发布包的完整性。
- workflow → 工作流，bundle → 发布包，原完整顺序与 ready 前置条件无变化；canonical ready candidates、projection、TranslationUnit、ready 属此项目上下文中正式工程对象/状态名称，release.json、SHA256SUMS 是文件身份。home.tmpl:75 直接显示该文案，紧邻 workflow_units/process/review。其他 113 个 UI 中无 upstream/workflow/bundle 普通叙述残留。

### F07 — Format HTTP rejection 的用户可见 runtime 消息：CLOSED（静态 Stage A）

- 旧 008 定位：controllers.js 的 Format promise failure callback `function(error) { log('stderr', error); }`，log 直接拼接可见 pre；不是 Go 编译器自身诊断。
- 当前 `_content/tour/static/js/services.js:127–142` 的 fmt factory 仍返回 $http.post(playgroundURL('/_/fmt'), params, {headers: headers})。editor.html 的 #format 调用 format()，controllers.js:104–117 保留 success 分支 data.data.Error 与格式化 Body；reject 分支现在是 `function() { log('stderr', i18n.l('execution.communication_error')); }`。
- controllers.js:77–79 的 log 将实际字符串渲染到 output.active pre；services.js:18–28 i18n factory 从 translation 字典读取，values.js 将 translation 绑定 window.__tourUIMessages；ui key source = “Error communicating with remote server.”，完整 zh-CN target = “与远程服务器通信时出错。”。同 key 由 Run 的 HTTPTransport error 路径 _content/js/playground.js:154 使用。Format 失败不再输出 HTTP rejection 对象。真实格式化 Go 诊断仍由 success/error 字段原样显示，属于 source-owned diagnostic，不要求翻译。
- 当前 controllers.js SHA `c75d7baa777b516fd4f36fd5d61e3e5c3ac1d0efff0417bccbfd63f197112512`；旧 SHA 0807be157f002b5f91ff55ec1233c4dce6c5932fc5913b6bfde215b67e22308d。services.js、editor.html、values.js、playground.js 逐文件 SHA 与 008 相同。检查了完整新 controller 中 run/kill/format/reset 及导航分支，UI key 都存在。此为实际静态调用链证明，不声称触发过失败请求或浏览器已 PASS。

原 findings：7/7 CLOSED，残留 0。两个 Page 与一个 SEO 分属不同 owner；F04–F06 保持各自 UI key；F07 不扩大为工程或浏览器验收。

## 4. Page / Course SEO 完整逐页审核（103/103）

每行源/目标标题、description 和 route 来自当前真实 package；核查完整 source、target、schema v1 description；逐页的 source/target SHA 在下一表，便于以后精确复用。相同 description 不代表旧 Page target 已被证明相同。每页不是 TU 评级。

| Index | Page ID / route | Source title → target title | 当前 localized description | 本轮核查依据及结论 |
| --- | --- | --- | --- | --- |
| 1 | `welcome/1` / `/welcome/1` | Hello, 世界 → 你好，世界 | 介绍 Go 语言之旅的模块与目录导航，以及运行、编辑和格式化示例程序、切换语法高亮等交互式学习操作。 | 模块/目录、运行/格式化/语法高亮及快捷键、代码输出与当前 UI 一致；F01 CLOSED。 无未关闭 finding。 |
| 2 | `welcome/2` / `/welcome/2` | Go local → Go 本地化 | 列出本教程提供的巴西葡萄牙语、日语、西班牙语等其他语言版本，并说明如何继续前往下一页。 | 其他语言列表与继续导航；welcome/2 源与目标链接一致，语言自称保留。 无未关闭 finding。 |
| 3 | `welcome/4` / `/welcome/3` | Go offline (optional) → Go 离线版（可选） | 说明如何安装 Go 并在自己的计算机上运行独立版教程，从而离线构建和执行代码示例，同时也可继续使用网站版本。 | 安装命令、离线执行、本地浏览器；page ID welcome/4 对应 /welcome/3，按 Catalog 而非编号猜测。 无未关闭 finding。 |
| 4 | `welcome/5` / `/welcome/4` | The Go Playground → Go 语言演练场 | 介绍 Go 语言演练场在沙箱中编译、链接并运行程序的方式，以及时间、执行时长、CPU、内存和外部网络等限制。 | 沙箱、编译链接执行、固定时间、资源与网络限制；page ID welcome/5 对应 /welcome/4。 无未关闭 finding。 |
| 5 | `welcome/3` / `/welcome/5` | Congratulations → 恭喜 | 确认本教程的第一个模块已经完成，并引导学习者查看其他 Go 学习内容或直接进入下一课。 | 仅完成首模块与后续导航，无跨页扩写；page ID welcome/3 对应 /welcome/5。 无未关闭 finding。 |
| 6 | `basics/1` / `/basics/1` | Packages → 包 | 讲解 Go 程序由包组成、程序从 main 包开始运行，以及导入路径最后一项通常与包名相同的惯例。 | 包、main、导入路径末项与包名惯例。 无未关闭 finding。 |
| 7 | `basics/2` / `/basics/2` | Imports → 导入 | 比较分别编写多个导入语句与使用括号分组的写法，并说明分组导入语句是更好的 Go 代码风格。 | 括号分组导入与多个 import 的代码风格比较。 无未关闭 finding。 |
| 8 | `basics/3` / `/basics/3` | Exported names → 导出名 | 说明大写字母开头的导出名如何决定包外访问权限，并通过将未导出的 pi 改为导出的 Pi 来理解包外访问限制。 | 导出名与包外访问，pi/Pi 对比例。 无未关闭 finding。 |
| 9 | `basics/4` / `/basics/4` | Functions → 函数 | 介绍 Go 函数可以接收任意数量的参数，并以 add 函数为例说明参数类型写在变量名之后的声明语法。 | 函数实参与参数类型后置；add 标识保留。 无未关闭 finding。 |
| 10 | `basics/5` / `/basics/5` | Functions continued → 函数（续） | 讲解多个连续的具名函数参数具有相同类型时，如何仅在最后一个参数后保留类型，使声明更简洁。 | 相同类型的连续具名参数可省略前面类型。 无未关闭 finding。 |
| 11 | `basics/6` / `/basics/6` | Multiple results → 多个返回值 | 通过返回两个字符串的 swap 函数，说明 Go 函数可以一次返回任意数量的返回值。 | 多个返回值及 swap 双字符串例。 无未关闭 finding。 |
| 12 | `basics/7` / `/basics/7` | Named return values → 命名返回值 | 介绍命名返回值及其说明作用、不带参数的裸返回，并解释为何裸返回只适合较短的函数以免影响可读性。 | 命名返回值、裸返回及短函数可读性限制。 无未关闭 finding。 |
| 13 | `basics/8` / `/basics/8` | Variables → 变量 | 讲解 var 语句如何声明一组变量、类型在列表中的位置，以及变量声明可以位于包级别或函数级别。 | var 声明、类型后置、包级和函数级。 无未关闭 finding。 |
| 14 | `basics/9` / `/basics/9` | Variables with initializers → 带初始值的变量 | 说明 var 声明可为每个变量提供初始值，并在有初始值时省略显式类型，让变量采用初始值的类型。 | 初始值与省略显式类型的推断关系。 无未关闭 finding。 |
| 15 | `basics/10` / `/basics/10` | Short variable declarations → 短变量声明 | 介绍函数内部使用短变量声明替代隐式类型 var 声明的方式，并说明这种写法为何不能用于函数外部。 | := 在函数内的简写及函数外限制。 无未关闭 finding。 |
| 16 | `basics/11` / `/basics/11` | Basic types → 基本类型 | 概览 Go 的布尔、字符串、整数、浮点数和复数等基本类型，说明变量声明分组方式及整数类型的选择建议。 | 基本类型集合、变量分组、整数位宽与选型；Unicode 是技术名称。 无未关闭 finding。 |
| 17 | `basics/12` / `/basics/12` | Zero values → 零值 | 讲解未显式指定初始值的变量会获得零值，并分别说明数值、布尔类型和字符串对应的零值。 | 数值、布尔、字符串的零值对应。 无未关闭 finding。 |
| 18 | `basics/13` / `/basics/13` | Type conversions → 类型转换 | 介绍将值转换为指定类型的表达式，并说明 Go 在不同类型的值之间赋值时需要进行显式转换。 | T(v) 数值转换和显式转换示例；不把上游简化说法当作译文扩写。 无未关闭 finding。 |
| 19 | `basics/14` / `/basics/14` | Type inference → 类型推断 | 讲解省略显式类型时的类型推断，比较右侧为有类型值与无类型数值常量时，新变量类型的确定方式。 | 有类型值与无类型数值常量的类型推断。 无未关闭 finding。 |
| 20 | `basics/15` / `/basics/15` | Constants → 常量 | 说明使用 const 关键字声明字符、字符串、布尔值或数值常量，并指出短变量声明语法不能用于常量。 | const 的常量类型、不能使用 :=。 无未关闭 finding。 |
| 21 | `basics/16` / `/basics/16` | Numeric Constants → 数值常量 | 介绍数值常量是高精度值、无类型常量会根据上下文取得所需类型，并说明 int 可存储整数的范围限制。 | 高精度常量、上下文类型、int 位宽限制。 无未关闭 finding。 |
| 22 | `basics/17` / `/basics/17` | Congratulations! → 恭喜！ | 提示这一课已经完成，并说明可以返回模块列表选择后续学习内容，也可以直接继续下一课。 | 本课结束及模块列表/下一课，无额外教程内容。 无未关闭 finding。 |
| 23 | `flowcontrol/1` / `/flowcontrol/1` | For → For | 介绍 Go 唯一的循环结构 for，说明初始化语句、条件表达式和后置语句的执行时机、变量作用域、终止条件以及括号与花括号规则。 | for 三部分、求值时机、作用域、结束条件及括号。 无未关闭 finding。 |
| 24 | `flowcontrol/2` / `/flowcontrol/2` | For continued → For（续） | 在基本 for 循环的基础上，说明初始化语句和后置语句都属于可选部分，可以根据需要省略。 | init/post 可选。 无未关闭 finding。 |
| 25 | `flowcontrol/3` / `/flowcontrol/3` | For is Go's "while" → For 是 Go 中的“while” | 说明省去初始化语句和后置语句后还可以省略分号，此时 Go 的 for 就相当于 C 语言中的 while。 | 省略分号、for 对应 C 的 while。 无未关闭 finding。 |
| 26 | `flowcontrol/4` / `/flowcontrol/4` | Forever → 无限循环 | 讲解省略 for 的循环条件会让循环持续运行，从而用非常简洁的形式表达无限循环。 | 省略循环条件形成无限循环。 无未关闭 finding。 |
| 27 | `flowcontrol/5` / `/flowcontrol/5` | If → If | 介绍 Go 的 if 语句与 for 循环相似的语法规则：条件表达式不需要括号，但大括号始终必需。 | if 条件不要求圆括号、需要花括号。 无未关闭 finding。 |
| 28 | `flowcontrol/6` / `/flowcontrol/6` | If with a short statement → 带简短语句的 If | 讲解 if 可在判断条件前先执行一条简短语句，并说明其中声明的变量只在整个 if 语句内有效。 | if 前置简短语句与局部作用域。 无未关闭 finding。 |
| 29 | `flowcontrol/7` / `/flowcontrol/7` | If and else → if 和 else | 说明 if 简短语句中声明的变量也可用于各个 else 代码块，并结合函数调用解释示例中的求值顺序。 | else 内可用变量和 pow 求值顺序。 无未关闭 finding。 |
| 30 | `flowcontrol/8` / `/flowcontrol/8` | Exercise: Loops and Functions → 练习：循环与函数 | 练习使用循环和函数，以牛顿法反复改进猜测值来实现平方根计算，并比较停止条件、初始值与标准库结果。 | 牛顿法迭代平方根、初始值、停止条件及 math.Sqrt 比较；保持练习语气。 无未关闭 finding。 |
| 31 | `flowcontrol/9` / `/flowcontrol/9` | Switch → Switch | 介绍 Go 的 switch 如何执行首个匹配分支并自动结束该分支，以及 case 值不必是常量、相关值也不必是整数。 | switch 首个匹配、无自动贯穿、case 值不限整数常量。 无未关闭 finding。 |
| 32 | `flowcontrol/10` / `/flowcontrol/10` | Switch evaluation order → Switch 的求值顺序 | 说明 switch 分支会从上到下依次求值，并在第一个匹配成功的分支处停止，不再计算后续条件。 | 按序求值与首个成功分支停止。 无未关闭 finding。 |
| 33 | `flowcontrol/11` / `/flowcontrol/11` | Switch with no condition → 没有条件的 Switch | 讲解不带条件的 switch 与以 true 为条件的写法等价，可用于简洁表达较长的 if-then-else 链。 | 无条件 switch 等同 switch true、长 if-then-else 链。 无未关闭 finding。 |
| 34 | `flowcontrol/12` / `/flowcontrol/12` | Defer → Defer | 介绍 defer 将函数调用推迟到外围函数返回时执行，但被延迟调用所使用的参数会立即求值。 | defer 推迟执行而实参立即求值。 无未关闭 finding。 |
| 35 | `flowcontrol/13` / `/flowcontrol/13` | Stacking defers → 堆叠 defer | 讲解多个 defer 调用会被压入栈中，并在外围函数返回时按照后进先出的顺序依次执行。 | defer 栈与后进先出。 无未关闭 finding。 |
| 36 | `flowcontrol/14` / `/flowcontrol/14` | Congratulations! → 恭喜！ | 在课程结束后提供两种继续方式：回到模块列表寻找新的学习主题，或者紧接着进入下一课。 | 本课结束与导航，未附加学习内容。 无未关闭 finding。 |
| 37 | `moretypes/1` / `/moretypes/1` | Pointers → 指针 | 介绍保存内存地址的指针、指针类型及其零值，以及取地址和解引用运算，并说明 Go 不支持指针算术运算。 | nil、&、*、i/p 注释、解引用及指针算术否定范围相符；F02/F03 CLOSED。 无未关闭 finding。 |
| 38 | `moretypes/2` / `/moretypes/2` | Structs → 结构体 | 通过简短示例介绍 Go 的 struct，说明结构体是一组相关字段组成的集合。 | struct 字段集合，简短定义。 无未关闭 finding。 |
| 39 | `moretypes/3` / `/moretypes/3` | Struct Fields → 结构体字段 | 说明如何使用点号选择并访问结构体中的字段，掌握结构体字段访问的基本方式。 | 点号访问结构体字段。 无未关闭 finding。 |
| 40 | `moretypes/4` / `/moretypes/4` | Pointers to structs → 指向结构体的指针 | 讲解通过结构体指针访问字段时，可以使用与结构体值相同的点号写法，而不必显式进行解引用。 | 结构体指针字段访问、隐式解引用。 无未关闭 finding。 |
| 41 | `moretypes/5` / `/moretypes/5` | Struct Literals → 结构体字面量 | 介绍结构体字面量如何列出字段值、按名称选择部分字段且不受顺序限制，以及如何获得结构体值的指针。 | 结构体字面量、命名字段和 & 前缀。 无未关闭 finding。 |
| 42 | `moretypes/6` / `/moretypes/6` | Arrays → 数组 | 讲解由元素数量和元素类型表示的 Go 数组，并说明数组长度属于类型的一部分，因此数组不能调整大小。 | 数组元素类型、长度为类型的一部分、不可调整大小。 无未关闭 finding。 |
| 43 | `moretypes/7` / `/moretypes/7` | Slices → 切片 | 介绍切片是数组元素的动态灵活视图，说明切片类型，以及下界包含、上界不包含的半开区间取值规则。 | 切片类型、动态视图和半开区间。 无未关闭 finding。 |
| 44 | `moretypes/8` / `/moretypes/8` | Slices are like references to arrays → 切片类似于数组的引用 | 说明切片本身不存储数据，而是描述底层数组的一段；修改元素会影响底层数组及共享它的其他切片。 | 共享底层数组与修改可见性。 无未关闭 finding。 |
| 45 | `moretypes/9` / `/moretypes/9` | Slice literals → 切片字面量 | 比较数组字面量与不指定长度的切片字面量，说明后者会创建数组并构建一个引用该数组的切片。 | 切片字面量与数组字面量及引用关系。 无未关闭 finding。 |
| 46 | `moretypes/10` / `/moretypes/10` | Slice defaults → 切片的默认边界 | 讲解切片表达式省略下界或上界时采用的默认值，并比较多种表示同一完整范围的等价写法。 | 省略切片上下界、默认值和等价写法。 无未关闭 finding。 |
| 47 | `moretypes/11` / `/moretypes/11` | Slice length and capacity → 切片的长度与容量 | 说明切片长度与容量的含义和获取方式，以及在容量足够时通过重新切片扩展长度，并观察超出容量时的结果。 | 切片长度容量、len/cap 与重新切片边界。 无未关闭 finding。 |
| 48 | `moretypes/12` / `/moretypes/12` | Nil slices → Nil 切片 | 介绍切片的零值 nil，说明 nil 切片的长度和容量均为零，而且不存在底层数组。 | nil 切片长度容量为零且无底层数组。 无未关闭 finding。 |
| 49 | `moretypes/13` / `/moretypes/13` | Creating a slice with make → 使用 make 创建切片 | 讲解内置 make 函数如何分配零值数组并返回引用它的切片，以及如何分别指定切片的长度和容量。 | make 分配零值数组、指定长度容量。 无未关闭 finding。 |
| 50 | `moretypes/14` / `/moretypes/14` | Slices of slices → 切片的切片 | 说明切片可以容纳任意类型的元素，包括把其他切片作为元素来组织嵌套数据。 | 嵌套切片允许其他切片作为元素。 无未关闭 finding。 |
| 51 | `moretypes/15` / `/moretypes/15` | Appending to a slice → 向切片追加元素 | 介绍内置 append 函数如何向切片添加值，并说明底层数组容量不足时会分配更大的数组并返回新切片。 | append 返回切片及底层数组不足时重新分配。 无未关闭 finding。 |
| 52 | `moretypes/16` / `/moretypes/16` | Range → Range | 讲解使用 for 的 range 形式遍历切片或映射，以及遍历切片时每次迭代得到索引和元素副本的规则。 | range 遍历切片/映射、索引及元素副本。 无未关闭 finding。 |
| 53 | `moretypes/17` / `/moretypes/17` | Range continued → Range（续） | 说明 range 遍历时如何忽略不需要的索引或值，以及只需要索引时省略第二个变量的简化写法。 | 用 _ 忽略索引或值、只需索引可省略第二变量。 无未关闭 finding。 |
| 54 | `moretypes/18` / `/moretypes/18` | Exercise: Slices → 练习：切片 | 练习实现 Pic 函数，创建由 8 位无符号整数切片组成的二维切片，并把计算出的数值解释为颜色来显示图片。 | Pic 二维 uint8 切片与图像显示练习。 无未关闭 finding。 |
| 55 | `moretypes/19` / `/moretypes/19` | Maps → 映射 | 介绍将键关联到值的映射，说明 nil 映射不能添加键，以及如何使用 make 得到已初始化且可用的映射。 | 映射键值、nil 映射与 make 初始化。 无未关闭 finding。 |
| 56 | `moretypes/20` / `/moretypes/20` | Map literals → 映射字面量 | 说明映射字面量的写法与结构体字面量相似，但映射中的每个元素都必须明确指定键。 | 映射字面量必须指定键。 无未关闭 finding。 |
| 57 | `moretypes/21` / `/moretypes/21` | Map literals continued → 映射字面量（续） | 讲解映射字面量的顶层类型只是类型名时，可以在各个元素中省略重复的类型名称。 | 映射字面量元素省略重复类型。 无未关闭 finding。 |
| 58 | `moretypes/22` / `/moretypes/22` | Mutating Maps → 修改映射 | 介绍映射元素的插入、更新、获取和删除，并通过双赋值判断键是否存在及处理不存在时的零值。 | 映射增改查删、双值判断、零值与短声明。 无未关闭 finding。 |
| 59 | `moretypes/23` / `/moretypes/23` | Exercise: Maps → 练习：映射 | 练习实现 WordCount，返回记录字符串中每个单词出现次数的映射，并使用提供的测试检查成功或失败。 | WordCount 计数、测试与 strings.Fields 提示。 无未关闭 finding。 |
| 60 | `moretypes/24` / `/moretypes/24` | Function values → 函数值 | 说明函数在 Go 中也是值，可以像其他值一样传递，并可作为另一个函数的参数或返回值。 | 函数值可传递并作为参数或返回值。 无未关闭 finding。 |
| 61 | `moretypes/25` / `/moretypes/25` | Function closures → 函数闭包 | 介绍闭包如何引用、访问和修改函数体外的变量，并说明每个返回的闭包都会绑定自己的变量。 | 闭包引用外部变量及各自 sum。 无未关闭 finding。 |
| 62 | `moretypes/26` / `/moretypes/26` | Exercise: Fibonacci closure → 练习：斐波那契闭包 | 练习实现 fibonacci 函数，让它返回一个闭包，并在后续调用中依次生成斐波那契数。 | fibonacci 返回闭包、依次生成数值。 无未关闭 finding。 |
| 63 | `moretypes/27` / `/moretypes/27` | Congratulations! → 恭喜！ | 告知学习者本课已经结束，并引导其从模块列表寻找接下来的内容，或继续进入后续课程。 | 本课结束与导航。 无未关闭 finding。 |
| 64 | `methods/1` / `/methods/1` | Methods → 方法 | 说明没有类的 Go 如何为类型定义方法，并介绍位于 func 关键字和方法名之间的特殊接收者参数。 | Go 无类、方法与特殊接收者的位置。 无未关闭 finding。 |
| 65 | `methods/2` / `/methods/2` | Methods are functions → 方法就是函数 | 通过把 Vertex 的 Abs 方法改写为功能相同的普通函数，说明方法本质上是带接收者参数的函数。 | Abs 方法改写普通函数，Vertex 为该教程示例上下文，非新增行为。 无未关闭 finding。 |
| 66 | `methods/3` / `/methods/3` | Methods continued → 方法（续） | 说明非结构体类型也可以声明方法，但接收者类型必须与方法定义在同一个包中，不能来自其他包或内置类型。 | 非结构体接收者、同包定义限制。 无未关闭 finding。 |
| 67 | `methods/4` / `/methods/4` | Pointer receivers → 指针接收者 | 讲解指针接收者方法可以修改所指向的值，并通过 Scale 对比值接收者只操作原始 Vertex 副本的行为。 | 指针接收者修改原值、值接收者副本。 无未关闭 finding。 |
| 68 | `methods/5` / `/methods/5` | Pointers and functions → 指针与函数 | 将 Abs 和 Scale 方法改写成普通函数，通过移除指针标记来观察行为变化，并思考编译所需的其他调整。 | Abs/Scale 改写函数及删除指针标记练习。 无未关闭 finding。 |
| 69 | `methods/6` / `/methods/6` | Methods and pointer indirection → 方法与指针间接引用 | 比较函数与方法的指针间接引用：指针参数必须传入指针，而指针接收者方法可由值自动取地址后调用。 | 指针实参要求和指针接收者的自动取地址。 无未关闭 finding。 |
| 70 | `methods/7` / `/methods/7` | Methods and pointer indirection (2) → 方法与指针间接引用（2） | 从相反方向说明值参数函数必须接收值，而值接收者方法也能通过指针调用，此时 Go 会自动进行解引用。 | 值实参要求及值接收者自动解引用。 无未关闭 finding。 |
| 71 | `methods/8` / `/methods/8` | Choosing a value or pointer receiver → 选择值接收者还是指针接收者 | 说明选择指针接收者的两个原因：修改所指向的值和避免每次调用复制数据，并给出同一类型统一接收者形式的建议。 | 指针接收者的修改与避免复制，统一选择建议。 无未关闭 finding。 |
| 72 | `methods/9` / `/methods/9` | Interfaces → 接口 | 介绍由一组方法签名定义的接口类型，以及接口类型的值如何保存实现这些方法的值，并分析 Vertex 示例中的错误。 | 接口类型、方法签名和 Vertex/*Vertex 示例。 无未关闭 finding。 |
| 73 | `methods/10` / `/methods/10` | Interfaces are implemented implicitly → 接口是隐式实现的 | 讲解类型只需实现所需方法便会隐式实现接口，无需 implements 声明，从而让接口定义与具体实现彼此解耦。 | 接口隐式实现，无 implements 关键字。 无未关闭 finding。 |
| 74 | `methods/11` / `/methods/11` | Interface values → 接口值 | 将接口值理解为值与具体类型组成的元组，并说明在接口值上调用方法时会执行其底层类型的同名方法。 | 接口值为值和具体类型的元组，方法调用。 无未关闭 finding。 |
| 75 | `methods/12` / `/methods/12` | Interface values with nil underlying values → 底层值为 nil 的接口值 | 说明接口内部的具体值为 nil 时仍会以 nil 接收者调用方法，同时该接口值本身并不等于 nil。 | nil 具体值的接口并非 nil，nil 接收者处理。 无未关闭 finding。 |
| 76 | `methods/13` / `/methods/13` | Nil interface values → nil 接口值 | 讲解 nil 接口值既不保存值也不保存具体类型，因此无法确定要调用的方法，并会在方法调用时产生运行时错误。 | nil 接口值无类型无值，方法调用运行时错误。 无未关闭 finding。 |
| 77 | `methods/14` / `/methods/14` | The empty interface → 空接口 | 介绍零方法的空接口可保存任意类型值，说明 any 是 interface{} 的完全等价别名，并展示其处理未知类型值及 fmt.Print 参数的用途。 | 空接口、any 别名及 fmt.Print 用途。 无未关闭 finding。 |
| 78 | `methods/15` / `/methods/15` | Type assertions → 类型断言 | 讲解类型断言如何访问接口值的底层具体值，以及断言失败时触发 panic 或用双返回值安全判断的两种方式。 | 类型断言、失败 panic 或双值判断，零值。 无未关闭 finding。 |
| 79 | `methods/16` / `/methods/16` | Type switches → 类型选择 | 介绍类型选择如何连续执行多个类型断言，根据接口值所保存值的类型进入不同分支，并确定分支变量的类型和值。 | 类型选择、分支类型与值、default 接口类型。 无未关闭 finding。 |
| 80 | `methods/17` / `/methods/17` | Stringers → Stringer | 介绍 fmt 包定义的 Stringer 接口，以及能够用字符串描述自身的类型如何被 fmt 等包用于打印值。 | Stringer、fmt 调用与字符串表示。 无未关闭 finding。 |
| 81 | `methods/18` / `/methods/18` | Exercise: Stringers → 练习：Stringer | 练习让 IPAddr 类型实现 fmt.Stringer，使四个数值组成的地址能够以点分四组的字符串形式打印。 | IPAddr 实现 fmt.Stringer、点分四组地址。 无未关闭 finding。 |
| 82 | `methods/19` / `/methods/19` | Errors → 错误 | 介绍表示错误状态的内置 error 接口，并说明函数调用方如何通过 error 是否为 nil 来区分成功与失败。 | error 接口、nil 成功与非 nil 失败。 无未关闭 finding。 |
| 83 | `methods/20` / `/methods/20` | Exercise: Errors → 练习：错误 | 练习修改 Sqrt 以返回 error，为负数定义 ErrNegativeSqrt 错误类型，并分析 Error 方法中可能出现的无限循环。 | Sqrt 负数 error、ErrNegativeSqrt 与 Error 无限递归提示。 无未关闭 finding。 |
| 84 | `methods/21` / `/methods/21` | Readers → Reader | 介绍表示数据流读取端的 io.Reader 接口与 Read 方法，说明返回的读取字节数、错误值和流结束时的 io.EOF，并演示 strings.Reader 的分块读取。 | io.Reader、Read、io.EOF 和八字节读取。 无未关闭 finding。 |
| 85 | `methods/22` / `/methods/22` | Exercise: Readers → 练习：Reader | 练习实现 Reader 类型，使其能够持续生成由 ASCII 字符 A 组成的无限数据流。 | Reader 生成无限 ASCII A。 无未关闭 finding。 |
| 86 | `methods/23` / `/methods/23` | Exercise: rot13Reader → 练习：rot13Reader | 练习实现包装另一个 io.Reader 的 rot13Reader，通过 Read 方法对数据流中的所有字母应用 rot13 替换密码。 | 包装 io.Reader、rot13 字母替换。 无未关闭 finding。 |
| 87 | `methods/24` / `/methods/24` | Images → 图像 | 介绍 image 包的 Image 接口及其颜色模型、边界和取色方法，并说明相关返回类型与预定义颜色实现。 | image.Image、颜色模型、边界与 At。 无未关闭 finding。 |
| 88 | `methods/25` / `/methods/25` | Exercise: Images → 练习：图像 | 练习定义自己的 Image 类型，实现 image.Image 所需的边界、颜色模型和取色方法，并将结果显示为图片。 | 自定义 Image 实现及 pic.ShowImage。 无未关闭 finding。 |
| 89 | `methods/26` / `/methods/26` | Congratulations! → 恭喜！ | 完成本课后，可以返回模块列表挑选新的学习方向，或者不离开当前学习流程而直接进入下一课。 | 本课结束与导航，不补写其他方法内容。 无未关闭 finding。 |
| 90 | `generics/1` / `/generics/1` | Type parameters → 类型参数 | 介绍函数的类型参数和内置 comparable 约束，借助可比较类型的 Index 函数在切片中逐项查找匹配值。 | 类型参数、comparable 约束、Index 查找。 无未关闭 finding。 |
| 91 | `generics/2` / `/generics/2` | Generic types → 泛型类型 | 讲解如何用类型参数定义泛型类型，并以可保存任意类型值的单链表说明泛型数据结构，再通过练习扩展其功能。 | 泛型类型与单链表练习。 无未关闭 finding。 |
| 92 | `generics/3` / `/generics/3` | Congratulations! → 恭喜！ | 确认当前课程内容已学完，并提供返回模块目录查找新主题或顺序继续下一课的导航选择。 | 本课结束与导航。 无未关闭 finding。 |
| 93 | `concurrency/1` / `/concurrency/1` | Goroutines → goroutine | 介绍由 Go 运行时管理的轻量级线程 goroutine，说明 go 语句的求值与执行发生在哪个 goroutine，以及共享内存访问为何必须同步。 | goroutine 轻量线程、调用求值与执行、共享内存同步。 无未关闭 finding。 |
| 94 | `concurrency/2` / `/concurrency/2` | Channels → 通道 | 讲解通道作为带类型的通信通路，如何在 goroutine 之间发送和接收值，并通过默认阻塞行为实现无需显式锁的同步。 | 通道发送接收、默认阻塞与两个 goroutine 协作。 无未关闭 finding。 |
| 95 | `concurrency/3` / `/concurrency/3` | Buffered Channels → 缓冲通道 | 介绍使用 make 指定容量来创建缓冲通道，并说明缓冲区满时发送会阻塞、缓冲区空时接收会阻塞。 | 缓冲通道容量、满/空阻塞。 无未关闭 finding。 |
| 96 | `concurrency/4` / `/concurrency/4` | Range and Close → range 和 close | 讲解发送者关闭通道、接收者检测关闭状态及使用 range 持续接收的方法，并说明何时需要关闭以及误用会引发 panic。 | close、双值接收、range、发送者关闭和 panic。 无未关闭 finding。 |
| 97 | `concurrency/5` / `/concurrency/5` | Select → select | 介绍 select 如何让 goroutine 等待多个通信操作，在某个分支可执行时选择它，并在多个分支就绪时随机选择。 | select 等待、多个就绪时随机选择。 无未关闭 finding。 |
| 98 | `concurrency/6` / `/concurrency/6` | Default Selection → 默认选择 | 讲解 select 中的 default 分支会在其他分支均未就绪时执行，从而尝试不会阻塞的通道发送或接收。 | default 非阻塞发送或接收。 无未关闭 finding。 |
| 99 | `concurrency/7` / `/concurrency/7` | Exercise: Equivalent Binary Trees → 练习：等价二叉树 | 以不同形状却保存相同序列的二叉树为背景，介绍利用 Go 并发机制和通道判断等价性的练习目标及 Tree 类型。 | 等价二叉树、并发与通道练习背景。 无未关闭 finding。 |
| 100 | `concurrency/8` / `/concurrency/8` | Exercise: Equivalent Binary Trees → 练习：等价二叉树 | 练习实现并测试 Walk 来遍历二叉树并向通道发送值，再实现 Same 判断两棵树是否保存相同的值。 | Walk 与 Same 实现测试、序列验证。 无未关闭 finding。 |
| 101 | `concurrency/9` / `/concurrency/9` | sync.Mutex → sync.Mutex | 介绍如何用互斥机制避免多个 goroutine 同时访问变量产生冲突，并通过 sync.Mutex、Lock、Unlock 与 defer 让代码块以互斥方式执行。 | 互斥机制与 sync.Mutex、Lock/Unlock/defer。 无未关闭 finding。 |
| 102 | `concurrency/10` / `/concurrency/10` | Exercise: Web Crawler → 练习：Web 爬虫 | 练习运用 Go 并发特性并行执行 Web 爬虫，在避免重复抓取同一 URL 的同时安全管理已抓取记录。 | Web 爬虫并行与去重、映射并发安全提示。 无未关闭 finding。 |
| 103 | `concurrency/11` / `/concurrency/11` | Where to Go from here... → 接下来…… | 汇总 Go 后续学习资源，包括 Go 文档、代码组织指南、标准库和语言规范，以及并发模式视频与幻灯片、通过通信共享内存代码导览、Web 应用教程、一等函数代码导览和 Go 博客。 | 后续文档、规范、并发、Web、函数和博客资源。 无未关闭 finding。 |

### 当前逐页 identity（重算与 package 字段全匹配）

| Index | Page ID | source_sha256 | target_sha256 |
| --- | --- | --- | --- |
| 1 | `welcome/1` | `1f581133d7fa40e6490418c6789a60a2f5e1de26c9c86d7eb6120cb58b145857` | `5a16ea0699d966a81829e8bef039653e1326342766f93166199fcb00c9fd1573` |
| 2 | `welcome/2` | `709f808ec4cdf683411f349cab7a4886fcae532d1c4e4cc66c8ed68cfb2dd2d3` | `f57934da8d9e0be279d47515f21d32a380d7a521981d3a3104e787880649cd1b` |
| 3 | `welcome/4` | `bb517d4b577fdb446fd029c2998d2426663b94a68f4b4e494c59af421508f683` | `33f08511d176e78fbab565b066cce4af7f6af616ff5f809cabf97559db55ba24` |
| 4 | `welcome/5` | `19e6d7da57ca1d191c485754f3dd4ac87775c651b8c0ae8e05c03cbd9b225897` | `198c97c8b0dae67877e0069b6f14a462c82cdf469985e17da995c1ab0dbbd0a1` |
| 5 | `welcome/3` | `9a6983b2e50b2fa78ff4f65683210714aea1c1575418e36796c156950ec6330d` | `eaafbe5d64e69b22a2aeebf43357eec68173f5f01dfa608d427ab74989eba5a5` |
| 6 | `basics/1` | `f769f12c0a028b2f0cd403d89ff39dd150405e9f2e4155875321522f08619fe0` | `672173f5500327fe8328c4d06ba8ba134021c4305d8ca0a2b8c7a9cc002bafec` |
| 7 | `basics/2` | `3329c9bff5f7e2b9b1e161fdebfb3804ff57cf1fb11bd4327d228328bcfb3fd0` | `0c68200f68fb6ad38d026b3e86dc6fd14b2c6c971d93e835496fe2d62e099568` |
| 8 | `basics/3` | `38b9c70e49184a24f63f6b12f8ba78e64c0b874ad2a6f9a5fe86267615fd1bf6` | `40aec67490a1600156039539e5c138ecec20483f252ec5bbc1263737cb4f6041` |
| 9 | `basics/4` | `accf0562d9b759c9735500d5df0d74e8f90142ed96fe5ab2f5eedc6fbd6cf6f2` | `caf0c035f9b86f4ee6c9bc46587aae135e0983bb5b2b9efe3d7fb1b0d475ac6d` |
| 10 | `basics/5` | `02e7feb341329e18143e18d533fe45381883a6ba6425abb09a847e2f0edf228a` | `31343e1227ae717d4474d567625309d95e8d1e8c1cb7e7e6890b5333b635a9ef` |
| 11 | `basics/6` | `b3cb4b40115066443f265e3e5ebb9fc0fd6d080784c887328fce4d6b7891ba41` | `524cc7d6399dfc778acf91f9db34acf1354f09533a6fa5ac37dfe1f327334760` |
| 12 | `basics/7` | `1db20ae87ce5d9d4b20f15e4638ba2a3295a7ce781c961ef618982890fc562fa` | `4573a99f5d9208cb7ba7d566e67bf5e52af4c39fbfad13a627b96189d61813e3` |
| 13 | `basics/8` | `bcb1b5e17ed9dff3d46a7cd8119c0d2f9c3afbb70ca94d35fadeb4f75b4a9d13` | `0423a428a90f4ae14042bda9c70689b86c9dc5ee8897aa6c29c3e05ea19994e3` |
| 14 | `basics/9` | `d51c17ba355753484b96c0eefda9fcce9f6f041a8ae2bf3e96fd0ad0c44680cc` | `cd585236910d39b9851db5cf4a4643eff3e339d05dde5c956749887fd96339b2` |
| 15 | `basics/10` | `f402e8e89a186d3208df5e4d983604730e71ef6c68354755f72e4580d3d7f359` | `ef1ab03b8eb14d303e9a5fd49fdd00b5cedacb9f6f48d39929d5352ad08010e1` |
| 16 | `basics/11` | `836ab1dd659798dcf5e90f283c4ee794aed1d2cf0766c2ccc268fa91684e9d05` | `f5d0ce6118f0e6fc93b28e01e22509c0c12db4691799957849943ee2e37fe214` |
| 17 | `basics/12` | `d9ad62501c05359e7b2ac445fa92d629e11d6d378c2701b767abab76012a558e` | `5441fff1dacedd15645b5fa362a4e5cc1685f4ee4395829a419486deb4442880` |
| 18 | `basics/13` | `88e0e168f4c95fa4134198a32440b2d2fb1fac9aae535a9ee7148dbcda37e1b3` | `28c61a7f4073f8f7df1189bb770abb7e5887a1c2c72ca991ed33635c72f86468` |
| 19 | `basics/14` | `21c4077c25629545dee0313b8b6b03e709edc4a74e1d73d9f4c9b0a49e46f6b3` | `a0a09dbf054e6757b7d9fbbb33aa8da493b7c4877b5a9e1dae5e426693ac7a7c` |
| 20 | `basics/15` | `964ac515c0860a54b3a7780d77c7b4862ca38b744ae1f6be4b155a4386e2a229` | `8bc9e06295202446fd2b44f5c2eb54480da8c2ef140196ca013c8c433db36be2` |
| 21 | `basics/16` | `0d502d48a15f7a70e257079d7db1ddafe088607110c1c06b17b4be50b362394a` | `06bfc11ec15f5cba49cb1df300a10e743bc94e5fe70876f697a4d8c7d362f11b` |
| 22 | `basics/17` | `f565674b974c053924bf69ef83b709dc50931526ae7fa88e71543a5cd872a190` | `c07d3240c402b7af2f714f7c845f65de6f9b1cb13682aa8211b2467e248738a2` |
| 23 | `flowcontrol/1` | `c6cd458bda99bffc7b753e122c56575a59508586054180be1f8d7bb1fe2391df` | `c541d84b0b17dcf4dec3c71012692350efc229bf5b6a1328410c9b4e388c1914` |
| 24 | `flowcontrol/2` | `24a97abbb6db2b6a88017bf326a5968097263d8ba637805f2cf44c9fed25f9fe` | `d9a954155d2cf7504e9cae8223ce7ff9236e340a7a66a36f642ffa6960d57b92` |
| 25 | `flowcontrol/3` | `3ed791cc935287ba6f5da4ba41f6ad84fdcbaef108ee364f769ae5204316bbb7` | `6d27f5b422681f4bca60b6677b05ef077d4d44635269d8c8535d6d8dbfe5fd49` |
| 26 | `flowcontrol/4` | `5456c129ef71c60b7502efde65c81020aaf1fa8b9178086e99223a21f6207dc6` | `ff65c60ec8c073356865bf9ebce23c6f5648bc8b92922e37c1febbdd425d5037` |
| 27 | `flowcontrol/5` | `ce49f916c1ceb7296576ec6b8ec92524b9827be168e3f5eb2040c61fee70f639` | `8c66f3d65d07bd9ea8f1059da7430dee5c3803eece7c06a0413709a8f48bbadb` |
| 28 | `flowcontrol/6` | `02e310262214f3c5ceca8bf63ecf2ec3934641a7e2638050479b739ce077031e` | `99f3b25117254585eea3bcc9596fd172177a342053e4b47168e62b4105c9a375` |
| 29 | `flowcontrol/7` | `8666746573ce7d0ea1c12ff24c4c8170a1961eedb0600ed73ab849b4758f797c` | `ec170cca8da1941a012a53a43f4a5ec4c90deaefa77d7d6ae402dd7e07572be6` |
| 30 | `flowcontrol/8` | `d8bbee8455ff59212ef432a08312f7c7703360367325a80df3719157200316e9` | `3622e848a8615281156cd6eae46c3b610b461853ba78b2524a88386129e85c19` |
| 31 | `flowcontrol/9` | `abdc4c295fa7b4aec2616acf83badbbf2b581a9f62e41d03ca2ff984ebb6f7ed` | `57cd8b0ba41a8e47a076fa761cecc8857d23e98854a07ea92d2ed7a5990cd73b` |
| 32 | `flowcontrol/10` | `e1479cae56a87cddb9c447fc9fd32b0ee1f983058f7ee76554965abd21975ef4` | `8ce9c36ba900ad72eebd0439ce2fe786a47ec736d903463ee606c542887abd2c` |
| 33 | `flowcontrol/11` | `714b67f479583e47080cd0f38489f465a28c002938390c4155af6dfeebb9225b` | `ee398a6a8ef82a240e12365661ea6bff3db0d330ad6d2c4a42e33239ca519fb9` |
| 34 | `flowcontrol/12` | `fa23a1d6ebf12f11843d38fe79c413a9c19bfcaf305ae64b75c360db24a436ec` | `932d9a02dde09e38a8009cc5d11434464085b1148264c93705e993711d3d8a9f` |
| 35 | `flowcontrol/13` | `73a02c24eb14597b3c5f53a09fc572f1a1f0c941adfc337c79fb14b492985fc1` | `8beb516979e53bfa9f4a5b754dd8a1c9b5d1933b5926a09b01b782c31717c63c` |
| 36 | `flowcontrol/14` | `f565674b974c053924bf69ef83b709dc50931526ae7fa88e71543a5cd872a190` | `c07d3240c402b7af2f714f7c845f65de6f9b1cb13682aa8211b2467e248738a2` |
| 37 | `moretypes/1` | `7706eaf0d46acc79fdad3b7953e5571bf404551d71aaefafd8ba79f5761f9806` | `1b26c458409323a300953c92686561932980f03cc53d17abf4882079c67ab928` |
| 38 | `moretypes/2` | `a18dfdaadb9739387cc9886b67e9bf920bf52ada62397a1812cfd302c64aed9b` | `272b523d57e93a8271e0e1242454c38bcaa885446dc05c5728b1717f555e6248` |
| 39 | `moretypes/3` | `0be9cb4a59a0d95526c208e5d8d96ebe6a15fd84b6e3a2ff9a07963226cb7b58` | `aba03bfc581a658b13c5fe23ea651762702b5dcb1bde4379c86cf0303af35272` |
| 40 | `moretypes/4` | `29695d334b6ff809e84ae8caeb7b9dc493143236783c07c16a83ecc64514c310` | `e9fc7a592c8ea06c7bd4ede69f1c12e110058f793e43380a118f31fb39420981` |
| 41 | `moretypes/5` | `cf9282456e2a91274c1b135a68fce58dd1590f6a2d7153f0619c97ded8bd00d1` | `9588fea22f7b360aec5ba4e7a1c0c0e16e674066a505987add2d057c3e8b9343` |
| 42 | `moretypes/6` | `0ec503e46281eb8ff25ceba5b92c9f9c3b40517aeea77cf4878760ed0da9d29c` | `de763da4c5434abbe8776cf6c80218e18a14d8ba126ca957b482ab33b4acf543` |
| 43 | `moretypes/7` | `a169cf48dd659510ff7f1f8adfdbed5a247b51a1f7c3a45ae972f18921925033` | `7be482c6aa24c8206f82933b0434a32258ed27d9dc09da0d80d225e364fcb59c` |
| 44 | `moretypes/8` | `e577f9e98a9c871cdc6f39ecca1bdd0965c26da3b9ab6c2a7cab42b3b0f3a568` | `52a24bbf24e3734616b0ad9b918b684a83672fdede3db25b545180977006acbc` |
| 45 | `moretypes/9` | `fb79cf8caed7abc7dfd92e90cf1bcc11d547b8af96d224f30fefc995f98dbb0b` | `d46657706f8ec2068a7b6fbcddafe519d417eab0d9140b7f940eead65bde4712` |
| 46 | `moretypes/10` | `36d1f92fc5e51cddcd26be7f74a875e60bf24633dd7c8689672fa23a6720e2a1` | `e3b598e1cb6af3de96998023e849da7754688411db7aae77bd278603e5bf7a97` |
| 47 | `moretypes/11` | `e2d7d69c946e5a01d8d0eab2e07a2bf35e23453a617d5e7602ff0af5c5866d8f` | `28547a9c0c75e0638843ba218b2916db95922a040c4be52897e1d8a509e7aa0e` |
| 48 | `moretypes/12` | `e7a4bb0d5e7928c2da06312d983eba2adb533b30299025f507df183f00fefc89` | `5748a52aee9dd561d6cc8d680c17ddf809a1f8536cc52bd2b80c52c86a9da9e0` |
| 49 | `moretypes/13` | `d057e6bf75421597d430ff52f844499b5828ab2c4b4c5148ad88b6b89326ac20` | `8e7c532038bf9301ebb28f14d4ef703e9d7af75ae1e7e345cd343812c0afea7e` |
| 50 | `moretypes/14` | `d8bee22c0382cf5fd5647c4d7106165d153cb15aaed8ec82e1f06e12ad0c73d1` | `d1d0a3510bfef543351f029293dc658a72a63e92875d9a12b8aba715c025af18` |
| 51 | `moretypes/15` | `f2fc257e7c5f118321acc3b75e946053601532d411e8540534280d7fba795289` | `7f3fbc16e01c85fdb0ca5c2b62b5e1493f3887657242afc2413a3fcf690eebf3` |
| 52 | `moretypes/16` | `73fc46a2e049ce2ff4a4fc0595d717ed5d6e15b7093a6014509a48f501253186` | `e1e1531aa21eab521f3766d36944eed1ff649b23690c0b0143af8fef44dbfb69` |
| 53 | `moretypes/17` | `b52cca070f62a3ffeab3adf20f2745e1dd9aa2644a3985c23ac295e81e2c3bc9` | `ecfbd986f012e802e63258c2f60a10a5892d285497a87ba17f7e81effbaf545c` |
| 54 | `moretypes/18` | `9c5fd763eaedec8e8bfb60f52713417ff247bc4467aa8a94412c55ab83c781ba` | `d30384dc942c1499efc075556ad28efbfe45a86371351f03e0d87814cd8519d5` |
| 55 | `moretypes/19` | `39107d53feaffd26d7bb13103fe6e40746e9844d9b37bbf84559f7b91db312f3` | `6d312f9bcbc44f716ae93ba848b605e2f39caeec73f98d61583fe2adc0fb34a7` |
| 56 | `moretypes/20` | `1d3caa45093f65b50d5ebcff6a57559c3fe70faba85f3a0bb41db38c5375a507` | `690804fc7e97510c3513d1b51841d7c4b95b2381beb7dca021237a0ebee7ccdb` |
| 57 | `moretypes/21` | `0493179c2396f2e755fa5f1e579ce6f4cc716842ef5ee77a0b1c742210c15f9f` | `216af2e7627088840b84844ae7b0b3bcc24bf98a579a8b7c2fc0c1253047b0fc` |
| 58 | `moretypes/22` | `f6963bc620184c7fbea7b04c309ccf64d508a4e835500fa7dd4188e60204019f` | `49dec739105fb70d11a2a3b66d746e56502ec7d1aefd908219bd49a2023aaa36` |
| 59 | `moretypes/23` | `3214968207b659c3fb6bf92ee3d1ba0858bf7d3240dfad30fada7c5d8bddea69` | `e34b048947dabdd51e3179e3914b794df5633d27b9c8da52338054f1929a6c2c` |
| 60 | `moretypes/24` | `91b508ec19d3baf6fd1b2382e54b0f4ec226e9af99d027e86d734cf081d9c897` | `8b2e45ebc1886e010425f86b1b37f4f3627e227b73252714989c6a9c102db8af` |
| 61 | `moretypes/25` | `570e535e9c2b2d1978534eb3b42f226102b11da36a3f9e61620dc5eafdb6be5f` | `b5f38ea4e503f5527164833307c6ea7716552d151db4a06de31e445d1688e0ee` |
| 62 | `moretypes/26` | `24f01440a7b0d638694c6cb275bf92e79e1fb2463ea2eb7d40a68cc4d6a0ed29` | `db33ad2b5dabcabdc058a65b1fc63bbe4b09641000c1ae4deb1b9e50a0812aa1` |
| 63 | `moretypes/27` | `f565674b974c053924bf69ef83b709dc50931526ae7fa88e71543a5cd872a190` | `c07d3240c402b7af2f714f7c845f65de6f9b1cb13682aa8211b2467e248738a2` |
| 64 | `methods/1` | `8a62096b755332ede134c87493abe49231a52ce60abebcdc107bb6a64434fc72` | `446dcac952b79d76e041242d70e9be3515c64b06bc9e320aa8ec98ffa13c5eca` |
| 65 | `methods/2` | `ade066728f85cc93e75c2472b80d532b62259a7e08e42ef36e3d05c6cfa5476d` | `8c1f6a58643b123572098b3ac3a2526a5336f1b1ea3a2a9f0227efcbd5d28ba1` |
| 66 | `methods/3` | `31c4fd0d80c8f1d96cf3efb1ecc1f9d3c0d1b5b70bb5c23bf7227b7007469588` | `16f7dd846e5fe10975ca5b5148a39ac8aeb9498f27bdbd6681b2dd27b43061e2` |
| 67 | `methods/4` | `99f9fa4e5c4dd46d393f40b417d0430c4e27e56f40146f5f192f55ccda4e2db3` | `7879779cf5f9bee03b0c0bcba59aab196c16747460140499da3f0fc019333450` |
| 68 | `methods/5` | `cac8affc7a8fd7bc1c0003d8cbf5bd7c85433faea45ea1b39f3b80c2fbc5eae9` | `897909cf8501ac72f905d180674a5d0f7ab1a483b3297ee1e4e54bdd1aca3cc5` |
| 69 | `methods/6` | `39fb725b0a084ce3634dc973c215ff7a0f034c5f7b51c2ffe25934088072ebf6` | `387ea5d1cd48fb06bede7c58cb5fd870eecb60e89c4c807c912fc892b97d90b3` |
| 70 | `methods/7` | `61a9cb8411e6ce15dce3383a68a52c6644599e84269b3faf240129277d238f7e` | `a53509e9feb31c3de1c4826cba5d69c688c58acb148e57a8bbcb346f81d5bb77` |
| 71 | `methods/8` | `357424f2a76613085184054178042b442331b5689d156ac9c37e09e57c436dae` | `e4052339ee4c480a434e948dff04539440ef7f6dee10425b19f4ae6f9bdc1fdd` |
| 72 | `methods/9` | `39efc19ed01619130489d21e421f2c0d8947b20f408580f4ceaabce6a0feb099` | `17be820c3cfe55f48a62d471adf0c90e1ce69401c7e0ecb70521e81dcbc4b3d2` |
| 73 | `methods/10` | `11ca99e6e83d93827daf02b177156fcb6f3c94ac8c202491dfffc5840ce4e39f` | `e29cb4d71db66baff1f278b7a1eb36dadd32b721ca26f0f4b8c5b9933588ff1d` |
| 74 | `methods/11` | `ccb2ed709b887724d22fb93714702fed5de4b7a83ca976876864045ff4752270` | `377d5f7d889df13dfaa2a517f3c5daa9c819d717a3acd98c81b32cf40591ffc8` |
| 75 | `methods/12` | `9487ca3c9872972d42af8cfa389755678fe8a7cca110b592aac2a762332febf5` | `3761f1bac2e9407f748c55696dc3aff39dc1a6d43365e4f00a6ca441f8473567` |
| 76 | `methods/13` | `2897922c0b088ccd46b3e42a442aeecda0787c4162db1329d0e8f39d05735547` | `125524e9df52e0146b2b1a2495b14b7dad62c117aad22a7aba1a4daf9f25b498` |
| 77 | `methods/14` | `7a09a7654c8b6ac6d96a1a8ddaafac368782f89ec2e6e61f323d40eb01cbf750` | `e8b423ab945184b032614eef0c2d7fede932667e1896f55e0e6fa70e8d9fd1bc` |
| 78 | `methods/15` | `c205b4eb940358edea6321cfa422c3c00a560e9a6a71b08c8b3fa3ab9e4926ae` | `d7ee24a4f6aa7b5e09e06a840b8d9968bbe5c337e878bfdde184091b08c2de9e` |
| 79 | `methods/16` | `26e4da09e80d30b06368691c76ee2940139b0f6fc40cad47bb6d1d2947933c27` | `cf949fc4456d4ee8d1b08e86a3e2aa28d8fd557c2943c0e8dd220e78fa67453c` |
| 80 | `methods/17` | `0363038e64b6f186e1bbd55c3323a5d7770a2b728605d8e3f01ae234aff6a444` | `1a96860ae59e5992156892f1ea62794cf0dc8dfd5eb1039b4c217159e43de60d` |
| 81 | `methods/18` | `ad118644f53755586f14409e203bccfb5ac4cff7c01734157032a45648fb06d3` | `e2bd8af33b230895d165706e82ccdcc24041be56a8c7340f4a95e17c9e95394b` |
| 82 | `methods/19` | `9eaab1fde2076c1376f78ceec0f84766c4c3b8062867436d73cef0bc77f16bd5` | `49c97f946f670eef7af25744cf46b04916ae1785c15001b389b897d254c58322` |
| 83 | `methods/20` | `41f1f73320fde60ee5ff30d5927a19ff22d6da6a336bb776e15f2499e4f421d8` | `51222d7d4bd3b35c59a9f31de053a322d3f6769af3bd0becef72143cbd6e8aca` |
| 84 | `methods/21` | `120c3fc9f67579cf78605cf0c9f006fc28d3569043a08079ddb645ca9c3fc3b1` | `59aba9b26cc40a1fd9980063d00d0f63e0ab4a77424f91e44b2d298f0ef03b26` |
| 85 | `methods/22` | `0df444d989996a06d6dd50f4b109af4ae1cb2302b8dd867bcbe9bf98e424d230` | `01f135b91d4822c814a609050a53590c10d273b27a0d3932f2780003d26ea942` |
| 86 | `methods/23` | `11d876145fae980b2e283e3fac7357a950eb20f022b7da48cc58efed5b1e8e04` | `1def01537526baa45f800aa61461303749b98ef12126ccdd1b13ae9c014b40c1` |
| 87 | `methods/24` | `d80f0d46796ad415a7ded4d0cefdef6cdb58deb38d050a61eb64abb25caf27ee` | `5f901f6d2413ab67deac1111cb03969112c564664d37ec1ffa784218b61323af` |
| 88 | `methods/25` | `a196bc59d96602c3fe72cf765419366094a5c1e96de0d24dd140887ebd1826b5` | `22a44e9894ef48eacf7c9429b2d375b191382a0fbd54f60e87e6783ee1933688` |
| 89 | `methods/26` | `f565674b974c053924bf69ef83b709dc50931526ae7fa88e71543a5cd872a190` | `c07d3240c402b7af2f714f7c845f65de6f9b1cb13682aa8211b2467e248738a2` |
| 90 | `generics/1` | `01a045105dc8c12fb1709f122d363235c19a6464d5de7587d579524aec270dd6` | `0105eb18df3d6399bd36e8cb3409df3a3a6068696aec258ca56e19d203ef4d00` |
| 91 | `generics/2` | `08486351895e62792a84bc3eeab6aa85df7b1658735b7239040d219812f63277` | `3e3e3dd915820d3f5e6807946a6a7ef37bfd21a499f35daf8b676126de9c3ade` |
| 92 | `generics/3` | `f565674b974c053924bf69ef83b709dc50931526ae7fa88e71543a5cd872a190` | `c07d3240c402b7af2f714f7c845f65de6f9b1cb13682aa8211b2467e248738a2` |
| 93 | `concurrency/1` | `d0a9c45078c2255540cfffe48744a07fa04ab5c2113e8880068b5a400ae0ebdc` | `b703bbb23f51488b63599a82c6d82cbba5f4c290421d9d23e387d481b05e175f` |
| 94 | `concurrency/2` | `a35e3af26b51f8c2c2a6dfaf09f9c7cab0fdb4b1b56f9e4dc9b793f1dac1e295` | `a6bfc23635bdb7f109ef4a452caf52b4b3d1a0005fd311d37e0078f107719878` |
| 95 | `concurrency/3` | `caef0893a54c61f192be397f6b27a039d81dc007f98f2d203a5a287383c0682e` | `f20a2e5e23cca56a8b44878fd43777217074cc50d96f96edecfc53366bf6b995` |
| 96 | `concurrency/4` | `3e925c6745255a443c61f25cd8131d538dc8677938f1c5021ce798465020b42e` | `3286a405a06ad1a844a09adbe98c7334744ef054b01dce0a4ec584993ed3ea05` |
| 97 | `concurrency/5` | `8d8de56f080d4f702ac455aa60cb13b745472bedc9755000e8b5d6a2a898577d` | `7bb830c3df7f181cae18f73068dc490707f8671d9fa4eaa77c170f9709429170` |
| 98 | `concurrency/6` | `82e9cd932e14e6c4852fc8f865f4c45dc75845bd1a306649152ebc045f0c3b2c` | `5c507919a0a7f959d96c4e7e3145bd09a4714b2e9ffd85805279490855dad070` |
| 99 | `concurrency/7` | `7c5d3fc7bb2540285d746242f8a1d16075639648eec8909c1df52239297d2917` | `cc4b732c2a766054ce9dc5ce51a627fe7dc84a93aec7beff66ee21e9deb2d329` |
| 100 | `concurrency/8` | `b362cc15a26324acd311f7cab18a628dc1d7d9ac6d455add7d651d41acf15e9a` | `0be60a11505c2df26e83ad391d82848d4b799c0b7011e0048c1cdf7252def2e3` |
| 101 | `concurrency/9` | `49f727794604c2ef8a8dda9508d0f412d7015cea77754c675a02b166dd9bfc93` | `95365b2e09fbc9adcabdc3f5a6f5ce2b74c0942d6d0562f8017c0045699e50ee` |
| 102 | `concurrency/10` | `bb686393225ef2335e627819a1664a84456f00b64af133af64920d43f0abdb94` | `19ad543d40054c902db1495e0525d57c9fcfdc15a0bf8912054c3734b1a5db9d` |
| 103 | `concurrency/11` | `45ef131ede663b1355c0a5933634d46c393f66be8a6450b184f86a62e928a64e` | `10f9699f6c67a0258d03e18fd9acd11b686f49111245513f97f64cee765cb931` |

## 5. UI catalog（113/113）

逐 key exact 比对所有 source/target/kind，110 条与旧记录相同；3 条修改后独立复核。不依赖模板 ui_references 的宽泛覆盖标签：基于实际 ui "key"、i18n.l 及 __tourUIMessages 字面引用提取的 95 个不同 key 全部存在；动态模板/模块/支付/反馈 key 另见实际组合检查。全部 placeholder multiset 相符，5 个 rich 的 tag/attribute 序列相符。

| key | kind | English source | zh-CN target | 结果 |
| --- | --- | --- | --- | --- |
| `editor.format` | plain | Format | 格式化 | 原 pair/kind exact 相等，当前组合无阻断 |
| `editor.imports` | plain | Imports | 导入 | 原 pair/kind exact 相等，当前组合无阻断 |
| `editor.kill` | plain | Kill | 终止 | 原 pair/kind exact 相等，当前组合无阻断 |
| `editor.off` | plain | Off | 关闭 | 原 pair/kind exact 相等，当前组合无阻断 |
| `editor.on` | plain | On | 开启 | 原 pair/kind exact 相等，当前组合无阻断 |
| `editor.reset` | plain | Reset | 重置 | 原 pair/kind exact 相等，当前组合无阻断 |
| `editor.run` | plain | Run | 运行 | 原 pair/kind exact 相等，当前组合无阻断 |
| `editor.syntax` | plain | Syntax | 语法高亮 | 原 pair/kind exact 相等，当前组合无阻断 |
| `error.not_found` | plain | 404 page not found | 404 页面未找到 | 原 pair/kind exact 相等，当前组合无阻断 |
| `execution.build_failed` | plain | Go build failed. | Go 构建失败。 | 原 pair/kind exact 相等，当前组合无阻断 |
| `execution.communication_error` | plain | Error communicating with remote server. | 与远程服务器通信时出错。 | 原 pair/kind exact 相等，当前组合无阻断 |
| `execution.exited` | plain | Program exited | 程序已退出 | 原 pair/kind exact 相等，当前组合无阻断 |
| `execution.test_failed` | plain | {count} test failed. | {count} 个测试失败。 | 原 pair/kind exact 相等，当前组合无阻断 |
| `execution.tests_failed` | plain | {count} tests failed. | {count} 个测试失败。 | 原 pair/kind exact 相等，当前组合无阻断 |
| `execution.tests_passed` | plain | All tests passed. | 所有测试均已通过。 | 原 pair/kind exact 相等，当前组合无阻断 |
| `execution.vet_failed` | plain | Go vet failed. | Go vet 检查失败。 | 原 pair/kind exact 相等，当前组合无阻断 |
| `execution.waiting` | plain | Waiting for remote server... | 正在等待远程服务器…… | 原 pair/kind exact 相等，当前组合无阻断 |
| `feedback.context` | plain | Context | 上下文 | 原 pair/kind exact 相等，当前组合无阻断 |
| `feedback.issue_body` | plain | Change the title above to describe your issue and add your feedback here, including code if necessary | 请将上方标题改为对问题的简短描述，并在此添加你的反馈；如有必要请附上代码。 | 原 pair/kind exact 相等，当前组合无阻断 |
| `feedback.issue_title` | plain | x/website/_content/tour: [REPLACE WITH SHORT DESCRIPTION] | x/website/_content/tour: [请替换为简短描述] | 原 pair/kind exact 相等，当前组合无阻断 |
| `feedback.open` | plain | Send feedback about this page | 发送本页反馈 | 原 pair/kind exact 相等，当前组合无阻断 |
| `footer.development_log` | plain | Development log | 开发记录 | 原 pair/kind exact 相等，当前组合无阻断 |
| `footer.github` | plain | GitHub | GitHub | 原 pair/kind exact 相等，当前组合无阻断 |
| `footer.home` | plain | Home | 首页 | 原 pair/kind exact 相等，当前组合无阻断 |
| `footer.unofficial` | plain | Yongye · Unofficial community multilingual translation project | 永夜 · 非官方社区多语言翻译项目 | 原 pair/kind exact 相等，当前组合无阻断 |
| `header.about_project` | plain | About this project | 关于此项目 | 原 pair/kind exact 相等，当前组合无阻断 |
| `module.basics.description` | rich | <p>The starting point, learn all the basics of the language.</p><p>Declaring variables, calling functions, and all the things you need to know before moving to the next lessons.</p> | <p>从这里开始，学习这门语言的基础知识。</p><p>声明变量、调用函数，以及进入下一课前需要了解的一切。</p> | 原 pair/kind exact 相等，当前组合无阻断 |
| `module.basics.title` | plain | Basics | 基础 | 原 pair/kind exact 相等，当前组合无阻断 |
| `module.concurrency.description` | rich | <p>Go provides concurrency features as part of the core language.</p><p>This module goes over goroutines and channels, and how they are used to implement different concurrency patterns.</p> | <p>Go 在语言层面提供了并发支持。</p><p>本模块介绍 goroutine 和通道，以及如何使用它们实现不同的并发模式。</p> | 原 pair/kind exact 相等，当前组合无阻断 |
| `module.concurrency.title` | plain | Concurrency | 并发 | 原 pair/kind exact 相等，当前组合无阻断 |
| `module.generics.description` | rich | <p>Learn how to use type parameters in Go functions and structs.</p> | <p>学习如何在 Go 函数和结构体中使用类型参数。</p> | 原 pair/kind exact 相等，当前组合无阻断 |
| `module.generics.title` | plain | Generics | 泛型 | 原 pair/kind exact 相等，当前组合无阻断 |
| `module.methods.description` | rich | <p>Learn how to define methods on types, how to declare interfaces, and how to put everything together.</p> | <p>学习如何为类型定义方法、如何声明接口，以及如何将它们组合起来。</p> | 原 pair/kind exact 相等，当前组合无阻断 |
| `module.methods.title` | plain | Methods and interfaces | 方法和接口 | 原 pair/kind exact 相等，当前组合无阻断 |
| `module.using_tour.description` | rich | <p>Welcome to a tour of the <a href="https://go.dev">Go programming language</a>. The tour covers the most important features of the language, mainly:</p> | <p>欢迎来到 <a href="https://go.dev">Go 编程语言</a>之旅。本教程主要介绍该语言最重要的特性：</p> | 原 pair/kind exact 相等，当前组合无阻断 |
| `module.using_tour.title` | plain | Using the tour | 使用本教程 | 原 pair/kind exact 相等，当前组合无阻断 |
| `site.architecture_languages` | plain | The server, templates, CSS, JavaScript, images, and fonts are shared where practical. Each language independently maintains course translations, UI text, terminology, and state. Simplified Chinese is the first delivered language, with room for more. | 公共服务端、模板、CSS、JavaScript、图片和字体等尽量共享；各语言独立维护课程译文、UI 文案、术语与状态。简体中文是第一种交付语言，后续可扩展其他语言。 | 原 pair/kind exact 相等，当前组合无阻断 |
| `site.architecture_playground` | plain | Go examples in the browser run through a controlled remote Playground proxy; production does not expose the local /socket code-execution endpoint. | 浏览器中的 Go 示例通过受控的远程 Go 语言演练场代理运行；生产环境不直接开放本地 /socket 代码执行接口。 | 原 pair/kind exact 相等，当前组合无阻断 |
| `site.architecture_title` | plain | Traceable, controlled, and extensible architecture | 可追踪、受控并可扩展的架构 | 原 pair/kind exact 相等，当前组合无阻断 |
| `site.architecture_upstream` | plain | The project continuously records the official upstream commit, preserving a traceable baseline for future source updates. | 项目持续记录官方上游提交，为后续同步官方源码保留可追踪的基线。 | 重新审核；F04 CLOSED |
| `site.browser_title` | plain | Yongye · A Tour of Go Multilingual Translation Project | 永夜 · Go 语言之旅多语言翻译项目 | 原 pair/kind exact 相等，当前组合无阻断 |
| `site.community_version` | plain | Community translation | 社区翻译版本 | 原 pair/kind exact 相等，当前组合无阻断 |
| `site.continue_learning` | plain | Continue learning at go.dev | 继续在 go.dev 学习 | 原 pair/kind exact 相等，当前组合无阻断 |
| `site.continue_learning_description` | plain | A Tour of Go is only the beginning. After completing it, visit go.dev for official documentation, tutorials, the standard library reference, the language specification, and more Go learning resources. | Go 语言之旅只是入门。完成本教程后，可以继续前往 go.dev 查阅 Go 官方文档、教程、标准库参考、语言规范和其他学习资源。 | 原 pair/kind exact 相等，当前组合无阻断 |
| `site.continue_learning_title` | plain | Continue learning Go | 继续学习 Go | 原 pair/kind exact 相等，当前组合无阻断 |
| `site.course_pages` | plain | Course pages | 课程页面 | 原 pair/kind exact 相等，当前组合无阻断 |
| `site.current_language` | plain | Current language | 当前语言 | 原 pair/kind exact 相等，当前组合无阻断 |
| `site.current_projects` | plain | Current translation project | 当前翻译项目 | 原 pair/kind exact 相等，当前组合无阻断 |
| `site.development_environment` | plain | Development environment | 开发环境 | 原 pair/kind exact 相等，当前组合无阻断 |
| `site.development_log` | plain | Development log: A Tour of Go Multilingual Translation Project | 开发记录：《Go 语言之旅多语言翻译项目》 | 原 pair/kind exact 相等，当前组合无阻断 |
| `site.enter_tour` | plain | Enter the tour | 进入教程 | 原 pair/kind exact 相等，当前组合无阻断 |
| `site.environment` | plain | Environment | 环境 | 原 pair/kind exact 相等，当前组合无阻断 |
| `site.how_it_works` | plain | How the project works | 项目如何工作 | 原 pair/kind exact 相等，当前组合无阻断 |
| `site.how_it_works_intro` | plain | Course localization is not sentence-by-sentence replacement. It is a workflow built around complete content units, traceable review states, and verifiable release artifacts. | 课程本地化不是逐句文本替换，而是围绕完整内容单元、可追踪审核状态和可验证发布产物构建的工作流。 | 原 pair/kind exact 相等，当前组合无阻断 |
| `site.intro` | plain | A community-maintained translation project for official Go learning content. Simplified Chinese is the first available language, and the structure can grow to support more languages and Go content. | 这是一个由社区维护的 Go 官方学习内容翻译项目。当前首先提供简体中文，后续可自然扩展至其他语言和其他 Go 内容。 | 原 pair/kind exact 相等，当前组合无阻断 |
| `site.issue_feedback` | plain | GitHub Issues | GitHub Issues 问题反馈 | 原 pair/kind exact 相等，当前组合无阻断 |
| `site.language_versions` | plain | Language versions | 语言版本 | 原 pair/kind exact 相等，当前组合无阻断 |
| `site.latest_release` | plain | Latest release | 最近发布 | 原 pair/kind exact 相等，当前组合无阻断 |
| `site.no_affiliation` | plain | This project is not affiliated with, authorized by, or endorsed by the Go project. | 本项目与 Go 项目不存在隶属关系，未经 Go 项目授权，也未获得 Go 项目的认可或背书。 | 原 pair/kind exact 相等，当前组合无阻断 |
| `site.official_upstream` | plain | Official upstream | 官方上游 | 重新审核；F05 CLOSED |
| `site.official_version` | plain | Official A Tour of Go | 官方 Go 语言之旅 | 原 pair/kind exact 相等，当前组合无阻断 |
| `site.open_official_tour` | plain | Open the official tour | 打开官方教程 | 原 pair/kind exact 相等，当前组合无阻断 |
| `site.operations_note` | plain | This site may display advertising to help cover infrastructure costs such as servers, bandwidth, and CDN services, as well as the ongoing cost of maintaining the project. The source code remains public, and self-hosted deployments do not enable this site's advertising configuration by default. | 本站可能展示广告，以帮助分担服务器、带宽、CDN 等基础设施费用和项目持续维护成本。项目源码保持公开，自行部署时默认不启用本站广告配置。 | 原 pair/kind exact 相等，当前组合无阻断 |
| `site.project_links` | plain | Project links | 项目链接 | 原 pair/kind exact 相等，当前组合无阻断 |
| `site.project_status` | plain | Project status | 项目状态 | 原 pair/kind exact 相等，当前组合无阻断 |
| `site.source_code` | plain | GitHub source code | GitHub 项目源码 | 原 pair/kind exact 相等，当前组合无阻断 |
| `site.start_learning` | plain | Start learning | 开始学习 | 原 pair/kind exact 相等，当前组合无阻断 |
| `site.title` | plain | A Tour of Go Multilingual Translation Project | Go 语言之旅多语言翻译项目 | 原 pair/kind exact 相等，当前组合无阻断 |
| `site.tour_description` | plain | An interactive introduction to the Go programming language. | 面向 Go 编程语言的交互式入门课程。 | 原 pair/kind exact 相等，当前组合无阻断 |
| `site.translation_validation` | plain | Translation and validation | 翻译与校验 | 原 pair/kind exact 相等，当前组合无阻断 |
| `site.translation_validation_intro` | plain | The project keeps the learning experience close to the official source while checking every release before publication. | 项目尽量保持与官方源码一致的学习体验，并在每次发布前完成校验。 | 原 pair/kind exact 相等，当前组合无阻断 |
| `site.unofficial` | plain | Maintained by Yongye · Unofficial community multilingual translation project | 永夜维护 · 非官方社区多语言翻译项目 | 原 pair/kind exact 相等，当前组合无阻断 |
| `site.upstream_baseline` | plain | Official source baseline | 官方源码基线 | 原 pair/kind exact 相等，当前组合无阻断 |
| `site.upstream_commit_time` | plain | Upstream commit time | 上游提交时间 | 原 pair/kind exact 相等，当前组合无阻断 |
| `site.validation_examples` | plain | Go examples with translatable natural-language comments also enter the unified validation workflow; all other examples continue to use the official source directly. | 包含可翻译自然语言注释的 Go 示例也进入统一校验流程；其余示例继续直接使用官方源码。 | 原 pair/kind exact 相等，当前组合无阻断 |
| `site.validation_page_unit` | plain | Translations use complete course pages as their unit. | 以完整课程页面作为翻译单位。 | 原 pair/kind exact 相等，当前组合无阻断 |
| `site.validation_present` | plain | Each release is parsed with present. | 每次发布都会经过 present 解析。 | 原 pair/kind exact 相等，当前组合无阻断 |
| `site.validation_render` | plain | Rendered pages are checked before release. | 发布前会检查渲染后的页面。 | 原 pair/kind exact 相等，当前组合无阻断 |
| `site.validation_structure` | plain | The page structure is compared with the official source. | 页面结构会与官方源码进行比较。 | 原 pair/kind exact 相等，当前组合无阻断 |
| `site.workflow_process` | plain | Each unit moves through translation, automatic validation, Translation Quality Review, promotion, ready, projection, and publish; generated translations are never published directly. | 每个单元依次经过 translation、automatic validation、Translation Quality Review、promotion、ready、projection 和 publish；译文不会在生成后直接发布。 | 原 pair/kind exact 相等，当前组合无阻断 |
| `site.workflow_publish` | plain | Publishing builds a complete localized projection from canonical ready candidates, requires every workflow TranslationUnit to be ready, then creates the production binary, release.json, and SHA256SUMS and verifies the complete bundle. | 发布时，从 canonical ready candidates 构建完整的本地化 projection，要求工作流中的所有 TranslationUnit 均为 ready，再生成生产二进制文件、release.json 和 SHA256SUMS，并验证整个发布包的完整性。 | 重新审核；F06 CLOSED |
| `site.workflow_review` | plain | Automatic checks protect structure, parse present content, compare it with the official source, validate rendering and pages, and check Example Go content. An independent translation quality review is still required before promotion. | 自动校验覆盖结构保护、present 解析、与官方源码的结构比较、渲染与页面验证，以及 Example Go 内容校验。通过这些检查后，仍须独立完成翻译质量审核，才可 promotion。 | 原 pair/kind exact 相等，当前组合无阻断 |
| `site.workflow_title` | plain | From TranslationUnit to production | 从 TranslationUnit 到正式发布 | 原 pair/kind exact 相等，当前组合无阻断 |
| `site.workflow_units` | plain | TranslationUnit represents both complete Pages and eligible Examples: a Page is a complete present.Section, while an Example is a complete .go file containing translatable natural-language comments. | TranslationUnit 统一表示完整的 Page 和符合条件的 Example：Page 是完整的 present.Section，Example 是包含可翻译自然语言注释的完整 .go 文件。 | 原 pair/kind exact 相等，当前组合无阻断 |
| `support.address` | plain | Address | 地址 | 原 pair/kind exact 相等，当前组合无阻断 |
| `support.advertising_title` | plain | Advertising notice | 广告说明 | 原 pair/kind exact 相等，当前组合无阻断 |
| `support.asset` | plain | Asset | 资产 | 原 pair/kind exact 相等，当前组合无阻断 |
| `support.copied` | plain | Copied | 已复制 | 原 pair/kind exact 相等，当前组合无阻断 |
| `support.copy_address` | plain | Copy address | 复制地址 | 原 pair/kind exact 相等，当前组合无阻断 |
| `support.copy_reference` | plain | Copy reference | 复制支持备注 | 原 pair/kind exact 相等，当前组合无阻断 |
| `support.copy_uid` | plain | Copy UID | 复制 UID | 原 pair/kind exact 相等，当前组合无阻断 |
| `support.intro` | plain | You can also voluntarily support the continued maintenance of this language version. Your support helps this version continue to be maintained and developed. | 您也可以自愿支持简体中文版本的持续维护。您的支持将帮助这一语言版本持续维护和发展。 | 原 pair/kind exact 相等，当前组合无阻断 |
| `support.minimum_deposit` | plain | Receiving-side minimum | 收款侧最低金额 | 原 pair/kind exact 相等，当前组合无阻断 |
| `support.network` | plain | Network | 网络 | 原 pair/kind exact 相等，当前组合无阻断 |
| `support.platform_help` | plain | Same-platform users can use an internal UID transfer. Check the platform for details. | 同平台用户可使用 UID 站内转账，具体以平台显示为准。 | 原 pair/kind exact 相等，当前组合无阻断 |
| `support.platform_title` | plain | Platform internal transfer (optional) | 平台内转账（可选） | 原 pair/kind exact 相等，当前组合无阻断 |
| `support.reference_help` | plain | If your payment service supports a note or reference, you can use this value. | 如果付款服务支持备注或付款参考信息，可以使用此值。 | 原 pair/kind exact 相等，当前组合无阻断 |
| `support.reference_label` | plain | Support reference | 支持备注 | 原 pair/kind exact 相等，当前组合无阻断 |
| `support.section_title` | plain | Support & operating costs | 支持与运营成本 | 原 pair/kind exact 相等，当前组合无阻断 |
| `support.translation_title` | plain | Support this language version | 支持简体中文版本 | 原 pair/kind exact 相等，当前组合无阻断 |
| `support.uid` | plain | UID | UID | 原 pair/kind exact 相等，当前组合无阻断 |
| `support.usdc_network_only` | plain | Send USDC only through the Base network. | 仅通过 Base 网络发送 USDC。 | 原 pair/kind exact 相等，当前组合无阻断 |
| `support.usdt_network_only` | plain | Send USDT only through the Tron (TRC20) network. | 仅通过 Tron (TRC20) 网络发送 USDT。 | 原 pair/kind exact 相等，当前组合无阻断 |
| `support.wrong_network_warning` | plain | Using the wrong asset or network may result in loss of funds. | 使用错误的资产或网络可能导致资金损失。 | 原 pair/kind exact 相等，当前组合无阻断 |
| `theme.dark` | plain | Dark theme | 深色主题 | 原 pair/kind exact 相等，当前组合无阻断 |
| `theme.light` | plain | Light theme | 浅色主题 | 原 pair/kind exact 相等，当前组合无阻断 |
| `theme.system` | plain | System theme | 跟随系统 | 原 pair/kind exact 相等，当前组合无阻断 |
| `theme.toggle` | plain | Toggle theme | 切换主题 | 原 pair/kind exact 相等，当前组合无阻断 |
| `toc.title` | plain | Table of Contents | 目录 | 原 pair/kind exact 相等，当前组合无阻断 |
| `tour.list_description` | plain | Browse the modules and lessons in A Tour of Go, an interactive introduction to the Go programming language. | 浏览 Go 语言之旅的模块和课程：一门面向 Go 编程语言的交互式入门课程。 | 原 pair/kind exact 相等，当前组合无阻断 |
| `tour.list_heading` | plain | Welcome to a tour of Go | 欢迎来到 Go 语言之旅 | 原 pair/kind exact 相等，当前组合无阻断 |
| `tour.list_title` | plain | Course directory — A Tour of Go | 课程目录 — Go 语言之旅 | 原 pair/kind exact 相等，当前组合无阻断 |
| `tour.title` | plain | A Tour of Go | Go 语言之旅 | 原 pair/kind exact 相等，当前组合无阻断 |

## 6. Article metadata（7/7）

| Article | English title / subtitle | zh-CN title / subtitle | 结果 |
| --- | --- | --- | --- |
| basics.article | Packages, variables, and functions. / Learn the basic components of any Go program. | 包、变量和函数 / 学习任意 Go 程序的基本组成部分。 | 完整 pair 与 008 exact 相等；当前模块与 lesson 语义一致，无阻断 |
| concurrency.article | Concurrency / Go provides concurrency constructions as part of the core language. This lesson presents them and gives some examples on how they can be used. | 并发 / Go 在语言层面提供并发构造。本课介绍这些构造及其使用方式。 | 完整 pair 与 008 exact 相等；当前模块与 lesson 语义一致，无阻断 |
| flowcontrol.article | Flow control statements: for, if, else, switch and defer / Learn how to control the flow of your code with conditionals, loops, switches and defers. | 流程控制语句：for、if、else、switch 和 defer / 学习如何通过条件语句、循环、switch 和 defer 控制代码流程。 | 完整 pair 与 008 exact 相等；当前模块与 lesson 语义一致，无阻断 |
| generics.article | Generics / Go supports generic programming using type parameters. This lesson shows some examples for employing generics in your code. | 泛型 / Go 通过类型参数支持泛型编程。本课展示如何在代码中使用泛型。 | 完整 pair 与 008 exact 相等；当前模块与 lesson 语义一致，无阻断 |
| methods.article | Methods and interfaces / This lesson covers methods and interfaces, the constructs that define objects and their behavior. | 方法和接口 / 本课介绍方法和接口，即用于定义对象及其行为的构造。 | 完整 pair 与 008 exact 相等；当前模块与 lesson 语义一致，无阻断 |
| moretypes.article | More types: structs, slices, and maps. / Learn how to define types based on existing ones: this lesson covers structs, arrays, slices, and maps. | 更多类型：结构体、切片和映射 / 学习如何基于现有类型定义新类型：本课涵盖结构体、数组、切片和映射。 | 完整 pair 与 008 exact 相等；当前模块与 lesson 语义一致，无阻断 |
| welcome.article | Welcome! / Learn how to use this tour: including how to navigate the different lessons and how to run code. | 欢迎！ / 了解如何使用本教程：如何在不同课程之间导航，以及如何运行代码。 | 完整 pair 与 008 exact 相等；当前模块与 lesson 语义一致，无阻断 |

## 7. Eligible Example context（19/19）

全部 source/target 双 SHA 与上一轮证据中同一 Example 的 identity 相等；当前完整内容及教学注释也已读取。保持代码构造、字符串/字符字面量、build tags、API 名称及 TODO 的 source-owned 边界。以下仅为 Stage A 组合语义，不是新的 TU QC。

| Example identity | source SHA-256 | target SHA-256 | 组合语义记录 |
| --- | --- | --- | --- |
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
| `example:moretypes/pointers.go` | `bbc4a25d868979e959aa383f0de7894135e7f8ae4b2d766e653a033178a9a378` | `1e4746e0f45fbf670110c4f34f4b6fcf25452b163e2c91d79755e15a369588bf` | 读取/设置 i、指向 j 和通过指针对 j 的值做除法，与当前 Page/SEO 的指针算术限定相容；无新 finding。 |
| `example:moretypes/slice-len-cap.go` | `b2e5f7a96c8a04998c150ebe6ce344bc198db8b18f4826e6a85ff75ae3033f98` | `46819860d2bf3a99eb124948e4169f612c1987c05a7f0e3e8522a895c6ecc2d7` | 重新切片、长度与元素范围；未发现独立 Example finding |
| `example:moretypes/slices-of-slice.go` | `545cde9f9bc3ec940adbdcac0a801f5e834b6ee3cd5bf1b780f6f81d556562b3` | `51279a906ccd7a630bed63f289e057d236301ff4a21e9308fa29fe4acf9e1de2` | 井字棋与轮流落子；未发现独立 Example finding |
| `example:moretypes/struct-literals.go` | `c54fd1b039d00a926550fd74ac26c6ed6388c8ca6fe043e64ebdaad921ba2761` | `7d209a9cdd6f69f0bb249ababce7cbe62df1855da959a92665e50275649e3d27` | 结构体字面量类型和零值注释；未发现独立 Example finding |

## 8. Other surfaces（22/22）与共享组合

22 个完整 source/context bytes 已核对；21 个与 008 逐文件证据相同，仅 controllers.js 不同。以下结合当前共享 shell 和 navigation 重新核查，复用可验证的未变 context，不把静态源码当浏览器验收。

| path | current SHA-256 | identity disposition | 实际组合检查 |
| --- | --- | --- | --- |
| `internal/tour/languages.go` | `4d25c9c1883b1475b14a4f2b90c9d4acde272da263881e1d6e9f1c8bfc0fd345` | exact-match 008 | registry 英文名+autonym 为明确展示身份，zh-CN=简体中文，Current 按 locale 设置，官方 English 及本地 public URL 由 registry 绑定；北京时间/UTC+8/ltr 为当前 profile。其他 locale 非语言评级范围。 |
| `internal/tour/tour.go` | `e5d7bf8252abff3b024bc791114e7b18b5f532c8c02d5d9158482d2079875b40` | exact-match 008 | initTour 加载 catalog/SEO，list title/description/heading 各自按 UI key；jsBootstrap 与模板使用选定 locale；当前 public identity 与 package 一致。 |
| `internal/tour/production.go` | `04eeecf58d42a55e515067396a25be9b43654232e45df4cc14d97949a2213f50` | exact-match 008 | Production/Preview HTTP transport 分离且无本地 socket；服务端诊断不等同 UI 文案。inventory 的 execution.running/error 引用没有对应 catalog key，检查实际源码未发现该二者的活跃 UI 调用；不将引用标签本身认作运行时缺陷。 |
| `internal/tour/project.go` | `bd0e9c947ba8af07c11dc22edb4346a291a984eb56d11dc48f97a8d5f1a1612c` | exact-match 008 | Project 与 UpstreamURL、备案/版权、支持方式和时间格式来自固定配置；中文支付品牌与币种/网络为身份，不能将配置数据当普通文案。 |
| `internal/tour/seo.go` | `dc09d40a9c4a0d3aa9f9699b85a684feb104cb3642b71bca1f08750220397a64` | exact-match 008 | SEO 路由/description 来自正式投影，list 由独立 UI key 生成；不存在按 Page ID 猜测 route 的必要；公网实际响应未验证。 |
| `_content/js/playground.js` | `c0d45c117b044e8549b4118b46bbe0ca3f1c712c85cf21eecbc1d0d0a551cd14` | exact-match 008 | HTTPTransport 的 Run、build/vet/test/通信错误由 __tourUIMessages 绑定，原始编译器诊断/程序输出保持技术身份；同文件通用 playground(opts) 不作为已证实 Tour 调用路径。结束标点由共享输出格式拼接，属终端样式，未升为独立语言阻断。 |
| `_content/tour/static/js/app.js` | `099aa1cca5d4e694fc1719411293ea5439dda8f4bbe45a40bf46213e981a51ed` | exact-match 008 | Angular /tour/、list、课程路由及控制器入口，路径和 redirect 技术身份不翻译。 |
| `_content/tour/static/js/controllers.js` | `c75d7baa777b516fd4f36fd5d61e3e5c3ac1d0efff0417bccbfd63f197112512` | fresh | 当前新 SHA；完整 controller 已重新检查。Run、Format、Reset、导航与 i18n；F01/F07 CLOSED。 |
| `_content/tour/static/js/directives.js` | `2d1cc0a600ce3727ae0f9537f79b7500338688dae57737589f22d2bb3ebd0c95` | exact-match 008 | 目录/反馈控件绑定 toc.title/feedback.open；自定义反馈 URL 为项目仓库，ad lifecycle 日志不是用户文案。 |
| `_content/tour/static/js/page.js` | `c95f29cdf827a5b288fa8296bf7b0b2711fbca0daf607098309825c52e189646` | exact-match 008 | 初始化 HTTP transport 及主题/cookie 逻辑，无独立需本地化的可见自然语言；不作运行测试。 |
| `_content/tour/static/js/services.js` | `f614587aeca0e46ccde10de9d1fbcb92ba3e558a2eb44ca111d67564c9e5ae73` | exact-match 008 | i18n 从 translation 字典取 key；SEO 按实际 lesson/page route 及正式 description；Format $http rejection 由当前 controller 消费（F07 CLOSED）。 |
| `_content/tour/static/js/support.js` | `2c6fb8da3271a29f19a1e6e0ddd76d5465991d746fcfa152e4b0690b1ebaef10` | exact-match 008 | 复制操作使用 data-copy-success 与本地化提示；异常为程序诊断，未发现独立可见普通英文。 |
| `_content/tour/static/js/values.js` | `adb346c81037d0c1a65a201ed6191c4f69a24d913ec0861f79b389581f6fed4f` | exact-match 008 | 五个模块 title/description 使用 bootstrap；反馈目的地为项目 URL；编辑器快捷键及历史 route 映射为技术身份。 |
| `_content/tour/template/action.tmpl` | `db4cb2b06a009d226e7bc42388a4a1e61a31143a388daa36594e7c21314315e0` | exact-match 008 | present section/list/text/code/image/link/html 模板负责既有 source/target 组合；不改格式或链接。 |
| `_content/tour/template/home.tmpl` | `b4adce4d6cc8370424448467a1d6e017a24a33526874bdfea2e939150ffed401` | exact-match 008 | 当前 UI 连接完整，title/intro/身份/项目状态、链接与流程支持说明读取 catalog；F04/F05/F06 CLOSED。 |
| `_content/tour/template/index.tmpl` | `161962d9073704b9ace70f7e77172e86818c67a52293be9ed6649b50da40168b` | exact-match 008 | Tour shell title/description、主题、语言选择器、footer 均使用本地化 key 与项目固定身份；课程 metadata 由 SPA 路由更新。 |
| `_content/tour/static/partials/editor.html` | `1fc9e5eb93efcf3f3730f53a0fb6c6990f649a3b0f83602f30200da54685ece2` | exact-match 008 | 运行、终止、格式化、重置、语法高亮/导入与 on/off 绑定当前 editorUI；F01 CLOSED。 |
| `_content/tour/static/partials/feedback-button.html` | `13c33a8869b9afeb14f7d6b6ca769d023e84343886e13a5e0c9504e23b449ed7` | exact-match 008 | 反馈 SVG 的 title 来自 feedbackMessage；没有独立硬编码自然语言。 |
| `_content/tour/static/partials/lesson.html` | `a0a398aa091b075465a00c565bb9960180a278aee3343f6fd50deedf0cf94864` | exact-match 008 | 课程链接的 title/description 来自正式 article/module 数据。 |
| `_content/tour/static/partials/list.html` | `89339f5288d56a145a6bd71fef1aa879cfd4e5591984050d7f75d3acab462742` | exact-match 008 | 目录 heading、模块/课程名称与描述均由正式数据组合，无另加英文文案。 |
| `_content/tour/static/partials/toc-button.html` | `58966d1f04de1bd90a8489efdec9232cb6f212a5ef6e1c260b4b1028bd95e604` | exact-match 008 | 目录按钮 title 使用 tocMessage，实际 SVG 为图形。 |
| `_content/tour/static/partials/toc.html` | `960edb464cc8c2b40b94c3c2db7bef777b69eba421bbdd08a922f3bf1deefaaf` | exact-match 008 | 目录条目由模块、article、Page title 组合；链接使用 lesson id 与序号。 |

### 当前共享 shell / 导航 / runtime 复核

- Tour header/logo 来自 index.tmpl 的 tour.title，“Go 语言之旅”，实际目标 /tour/list；.nav 目录 title 取 toc.title，“目录”；教程中的菜单称谓描述图标动作（并非相冲突的文本按钮名）。上一页/下一页为箭头控件，PageUp/PageDown 与 editor.html、values.js 及 controllers.js 的导航逻辑相配；app.js /tour/ → /tour/welcome/1，lesson/page route 按实际顺序生成。welcome 的 Unit ID/route 非同号映射（welcome/4 → /welcome/3、welcome/5 → /welcome/4、welcome/3 → /welcome/5）按 package/Catalog 使用。
- list 独立 title/description/heading 均取 tour.list_*；newListRoute、renderIndexForPath、ListCtrl、services.js seo.list() 及 list/toc partials 均使用同一 locale UI/module/article/Page identity。services.js seo.page() 以 /tour/<lesson>/<pageNumber> 查找 config.descriptions，并将 Page 标题、Lesson 标题及 siteTitle 组合；没有把 Page ID 数字当 canonical route。
- languages.go 目标 registry entry zh-CN / 简体中文 / https://go-dev.shuijingwanwq.com/，profile 为北京时间（UTC+8）、ltr。官方 English entry 指向 https://go.dev/tour/；Autonym、EnglishName、链接 destination 属明确 registry 显示身份，不能把其他语言自称误报为未译英文。index/home 模板依据 Current 与 Official 状态展示语言，当前语言与选择器 label 一致。
- home.tmpl 与 index.tmpl 的项目身份为非官方社区翻译，site.no_affiliation 保留未隶属、未授权、未认可/背书三重边界；项目/备案/版权配置、语言身份与 locale 绑定。支持 UI 的地址、币种/网络与 UID 等是固定技术身份；project.go 对 zh-CN 使用 mainland audience 微信支付、支付宝，未把其他 audience 文案当成本 locale 实际渲染内容；但 catalog 仍完整审核。
- Runtime Run 状态 waiting、build/vet/test、communication_error、exited 由本地化 UI 字典消费。Format 与 Run network error 使用一致中文；Go compiler/程序 stdout、编译格式化诊断、日志及错误行定位保留 source-owned 技术语义。没有用 UI 未引用候选或纯 console log 冒充可见文案。原 context 的宽泛 execution.running/error 引用标签非已存在活跃 literal call；不构造新 missing-key finding。
- 上述都是 current source-context 比较；没有检查真实 HTTP 失败/点击、布局、preview/production HTML、资源或线路，不延伸到独立 Site Shell 或 Learn/Docs 独立 Review。

## 9. Language defect exhaustion / 新问题结论

250 条 review-candidate 全部为 source-prose-overlap：120 条 Page/Example（tour），95 条 metadata（tour-context：93 Course SEO + 2 Article），35 条 UI（tour-ui）。原 008 为 253 条；减少 3 条不能作为自动 closure，已按完整上下文逐项检查。

- 操作名称同类：检查 welcome/1/2/3、各 Congratulations 上下页、模块列表、editor keys 与实际 partial/JS binding；未发现另一实际标签错配。
- 指针技术语义同类：检查全部 current Page 与 SEO（含 moretypes/1、moretypes/4、methods/4–8）、pointers.go 上下文及本页 i/p 注释；原泛化已限定，其他间接引用或值运算未误称为 pointer arithmetic。
- 普通英文残留：检查 113 个完整 UI、103 个完整 description、Article 与 Page/Example 可见 prose。候选中的 Go/语言名、ASCII/Unicode、关键字、API、变量、数学表达式、TODO、文件名、literal、正式项目阶段/object/state identity，以及双语明确解释的 length（长度）/capacity（容量）有正面语义依据，不因 overlap 自动阻断；普通 upstream/workflow/bundle 在原 UI 的三处已本地化。site.workflow_process 的阶段序列、site.workflow_review 的 promotion 与 site.workflow_publish 的 canonical ready candidates/projection/ready 是同一项目正式工程概念，不能将其与缺失中文的普通名词混同。
- 技术身份同类：逐页保留源码关键字、变量与符号，尤其指针、接口、泛型、通道、互斥、练习要求与 Hint 的可能性语义；没有将代码字面量或合法 Present marker 误判为中文缺陷。未将首字母大小写、同义表达或自然摘要的精简本身升级为阻断。
- glossary：核对全量 mandatory/preferred/forbidden/keep，重点 A Tour of Go/Go Playground、Reset/Format/Run、syntax highlighting、type switch/assertion、interface type/value、concrete type、type parameter/constraint、map/channel/goroutine、nil 等在相邻正文、description、模块与 UI 的实际用法。未发现需要正式回流的 glossary inconsistency。
- SEO schema v1：103 个实际 description 字符长度范围 35–89 Unicode code points，符合 30–200；exact duplicates=0，NFKC+casefold+移除空白后 duplicates=0。逐页主题与当前 route/source/target 一致；Congratulation pages 不添加其他模块技术内容。重复引导句在真实重复 source 的范围内，description 并未 exact/normalized duplicate。未发现 unsupported expansion 或误导性技术语义。
- Language attention 为 auxiliary evidence，分类均为 review-candidate；此次独立判断并非据机器候选、先前 PASS 或工程修复预设结果。无未关闭同类残留；新独立真实阻断 finding=0。

## Reviewer conclusions

- language quality review result: `passed`
- findings: 无未关闭 finding；原 008 F01–F07 均已独立关闭；新增真实阻断 finding=0。
- issues: none（本轮 Stage A）。
- preview acceptance result: `NOT RUN`（本轮未执行；没有 preview identity/result）。
- production verification result: `NOT RUN`（本轮未执行；配置 production state=live/public identity 不代表新的 Production 验收）。
- Stage A coverage: pages=103/103, ui=113/113, articles=7/7, translation_units=122 context only（103 Page + 19 eligible Example，0 TU QC 评级）, other_surfaces=22/22; language attention=250/250。
- reviewer session: `chatgpt-zh-CN-reviewer`（沿用原独立 Reviewer，本轮未参与 replacement generation）。
- formal provenance: `gpt-6.2-sol-high`（Maintainer 本轮明确指定，当前实际模型为 GPT-6.2；Sol/High 选择器档位无法由本会话独立读取，不伪造额外 UI 核验）。
- INPUT_GATE=PASS; DOCS_CHECK=PASS; REMOTE_CALLS_USED=0; REMOTE_CALL_REASON=none; CODEX_USAGE=0（无 Codex 仓库工程调用）；REPOSITORY_MUTATION=none; LIFECYCLE_MUTATION=none。
- STOP=before-record-a；回交 Coordinator 正式接收。未执行 review-evidence check 仓库 CLI、record-a、activation、Build、Preview、Production 或 publication。

## Final decision

- decision: `passed`

该 decision 仅对应本次授权的 current locale Stage A language quality review；不是 Preview、Production、release acceptance 或任何 lifecycle mutation 的通过证明。Production state 在 scaffold 时为 live，本轮不填写 first-production finalization block。
