# Learn / Docs en-GB 首轮独立 Quality Check

## 审核身份与结论

| 项目 | 实际记录 |
| --- | --- |
| Project | `shuijingwan/go-tour-i18n` |
| Locale / content package | `en-GB` / `learn-docs-v1` |
| Reviewer role | Independent Reviewer |
| Reviewer session | `chatgpt-work-en-GB-reviewer-20261228-001` |
| Generation session | `01a2bb68-5d3d-7560-b79c-32f424caae08` |
| Reviewer model / effort | GPT-6.2 Sol / Extra High (`xhigh`) |
| 身份核对依据 | 维护者已核实本 Reviewer 会话的选择器。本轮交接给出的两个会话 ID 不同，本次会话仅执行独立审核。会话身份来自交接，Bundle manifest 记录输入身份。 |
| Snapshot / working set | `learn-docs-v1-qc-001` / `page`，稳定索引 1–30 |
| Selected batch | `codex-en-GB-006` |
| DOCS_CHECK / DOCS_READ / MISSING | PASS / 8 / NONE |
| INPUT_GATE / CURRENT_CHECK | PASS / PASS，当前性依据 Maintainer Local Terminal 正式 `stage generation-land` 交接 |
| Rubric | `translation-quality/v1` |
| RESULT | FAILED，本组审核完成，2 个 B 需修订，未满足 A-only |
| 逐页评级汇总 | 30/30。A=28，B=2，C=0，D=0，非 A=2 |
| Language Attention | 1,140/1,140，1,138 条 source-prose-overlap，2 条 paragraph-link-split |
| Upstream feedback candidates | 20 项，分别记录，独立于本地评级 |
| Carry-forward / remote calls | 0 / 0 |
| Quota | NOT_MEASURED |

## 冻结输入身份

| 正式输入 | 实际 SHA256 或值 |
| --- | --- |
| Reviewer ZIP | `en-GB-learn-docs-qc-001-reviewer-001.zip` |
| ZIP SHA256 | `822c08a0c4391c0dc504e280865f374f64d5481b600eba7fdecdccd9898635a9` |
| ZIP bytes | `2054956` |
| Reviewer Bundle manifest SHA256 | `35e1e502c4da688f21561df744ff9470d492819303c50cc70cc2f5a350795601` |
| Bundle schema / kind | `1 / go-tour-i18n/translation-unit-quality-check-reviewer-bundle` |
| Input identity SHA256 | `f550f429d59c414b3fad863efc61793eeb30e6da517db368452d1044183f70d6` |
| Snapshot manifest SHA256 | `0504c938c773ea93ffb8c2a7895c41769b866ec6552d4cbc2d4346e7ca7033ca` |
| Content package scope identity SHA256 | `19cca3742fc2b55984c00c8d06e0fef6c085c97bbe133ef198dbfa29cdc82e8f` |
| Quality Check context SHA256 | `6adac6c1ef40ed67c15fb9553946d959576f90c4cfb482af790331c1aa484300` |
| Batch manifest SHA256 | `07b4d0aac7cfc855221f6664e6fb11ffc6dd83f8b4d8fdc84c5350c4ab742c18` |
| Unified glossary SHA256 | `bd6ef61add6de5c6f56372d24eee09c0cf581c39a39ee353a8007dd87014393a` |
| Locale language policy SHA256 | `34ecc9edffe066d3919898e7021664be2ad64b5e53122c3ade21b03983fa7b28` |
| Language Attention SHA256 | `57737e76566509f3ec5b790eb1873258ed6087810ad0965d6c1baf28c144e339` |
| Judgments SHA256 | `1fd6d821d6434fec9d0ddac5d4a7e39effb1c17a4ad246eb845ad3b14375f921` |
| Judgments bytes | `5404` |

Bundle 有 75 个成员，含 manifest 及其列出的 74 个文件。核对 ZIP CRC、成员唯一性及路径，逐文件核对 bytes 和 SHA256。按 `bundle_path` 排序，把每项的路径、NUL、SHA256、NUL 拼接后计算 input identity，实算结果与 manifest 及交接一致。

Snapshot 含 51 个 Page，上一语言 Snapshot 为空，冻结时已有结果 0、carry-forward 0、pending 51。逐一核对工作集 30 个完整 ID 与稳定顺序，重算每页 source、恢复后 current target、validation 及 protected input SHA256。所选批次均为 `codex-en-GB-006`，第 13、26 页使用 attempt 2，另 28 页使用 attempt 1。30 份 validation 均绑定同一候选并显示 `passed`，受保护输入含 6,065 个顺序标记。仓库当前性沿用维护者交接，本轮从冻结输入校验身份。

## 已读取的规范

| Bundle 成员 | SHA256 | 本轮适用条款 |
| --- | --- | --- |
| `authority/AGENTS.md` | `2191ba49ff53913415d54e3d4c6cdcbbf41e94d11df771af895191f707230afc` | 角色、只读输入、正式预检与停止点 |
| `authority/docs/CHATGPT_LANGUAGE_GENERATION.md` | `b088d54acbfed7f77b313ce5ff6b083dc007202221cfa89960fb391609ed9157` | Bundle 交接与会话独立性 |
| `authority/docs/GLOSSARY_REVIEW.md` | `cd451401ae80effa89dde2df2352dc0a35d36612119f7e370e6f79b11efdf884` | 统一术语表身份及应用边界 |
| `authority/docs/LANGUAGE_DEFECT_EXHAUSTION.md` | `fdc1e955f847463f6ab661360aa3e50f193db74e3e6b95d323ce022e8f90d071` | 语言候选、保护边界及缺陷完整性 |
| `authority/docs/SHARED_TRANSLATION_UNIT_LIFECYCLE.md` | `2be20d0f3793679e234d0e6abb0b28d9dd67e54e9eae10b701858e53d69b91bc` | 已验证候选、首轮工作集、JIT 及角色 |
| `authority/docs/TRANSLATION_QUALITY_REVIEW.md` | `7e27b718a3ad24c57e3e2e0d75a5dca87947d17ee8fd45ab2e6fc9aa314cf1be` | 逐页评级、A-only、judgments 和同类扫描 |
| `authority/docs/TRANSLATION_TASK_SPEC.md` | `1a6f1e2f39d6e147a7a75db792b220955d881a1a9a87cadb887df325b4bcacf0` | 可翻译区、技术身份及有界修订 |
| `authority/docs/WORKFLOW_HANDOFF.md` | `ab381d0471ed5c6f406395f4151a3ca5616acc72f13ad6455f162cb365d3ebf6` | 上游原文与本地质量责任、handoff |

## 完整审核范围

逐页对照完整冻结原文和恢复后的候选，包括相同区域、开放教学注释、代码上下文、界面文字、标题和 metadata、列表表格、链接和 protected identity。对照当前 glossary 的 8 mandatory、39 preferred、0 forbidden、2 keep，以及 en-GB policy。计算语境中的 `program`、`programming` 符合英国用法。技术标识、代码、URL、markup、锚点、模板和占位符按各自身份核对。对同一 Unit 的多个实例执行同类检查，以实际修订边界归并。

30 项在本轮均取得 fresh judgment。第 31–51 页的 21 个 Unit 属下一工作集。本组剩余未审核项为 0。

## 逐 Unit 结论

行号从冻结 Page 文件首行起算。评级与 decision 分列。此处的 `approved` 和 `rejected` 是独立审核判断，供 Coordinator 消费。

| 稳定索引 | 完整 Unit ID | Source path | Attempt | Rating | Decision | Attention | 独立审核依据 |
| --- | --- | --- | --- | --- | --- | --- | --- |
| 01 | `8426f1da8d90fc8a8717f7ba1d9879c9bcbb1d499c3cbdca65ba4b9c1783b2ef` | `_content/learn/index.md` | 1 | A | approved | 3 | 核对 Learn 页的安装说明、六个分区入口、Go Gopher 图片替代文本及模板卡片的可见文字。原文表达适用于英国读者，链接、模板变量与组合顺序保持一致。列表闭合问题见 U01。 |
| 02 | `393fb67915a49876749590fd6480c9a3482597a9cebdd61e72c9a5f3d1449e2c` | `_content/doc/tutorial/add-a-test.html` | 1 | A | approved | 25 | 测试说明、`testing.T`、`Errorf`、`go test -v` 和故意触发失败的结果一致。开头 `got ... stable point` 表达自然，保留开始编写测试时的条件。 |
| 03 | `69b4a569a5bf08fc858a3aee621392dcb718a11e39e1e53842b1dabf25de8a59` | `_content/doc/tutorial/call-module-code.html` | 1 | A | approved | 31 | 跨模块调用顺序完整，保留本地 `replace`、`require`、占位伪版本及模块路径。L170 的 `synchronise` 准确指依赖同步，调用结果和导航文字相符。 |
| 04 | `ac96ff288b73304d3c61dcee7965ec6e2ff3da2d71518b9b952b44af38ec8a22` | `_content/doc/tutorial/compile-install.html` | 1 | B | rejected | 23 | 开头数量短语有独立 en-GB 地区化缺项，见 B01。编译与安装的区分、`GOBIN`、各系统的 PATH 步骤、命令输出及续读导航均保持原义。 |
| 05 | `704fb9e2968f11379508a1f22a9837e154dd94ef14e4f781ecd7d7ed701a13a3` | `_content/doc/tutorial/create-module.html` | 1 | A | approved | 37 | 从模块命名、`go.mod` 到 `Hello`、导出名称及格式串的教学顺序完整。L236 的 `initialising` 准确，路径和函数图保持原身份。上游问题见 U02–U03。 |
| 06 | `36346dcd0f2901eadeb8f4ec8c70dc4c0e709457e72ed30880c9e471e18c398a` | `_content/doc/tutorial/database-access.md` | 1 | A | approved | 90 | 保留 MySQL 准备步骤、连接确认，以及查询多行、查询一行与插入数据的区别。`cancelling` 与数据库参考页的标题对应，`initialise` 用于 `sql.Open` 的讲解。上游问题见 U04。 |
| 07 | `0ecf62b07a368ffb8b06193d58be2c23e812fcbb51bf4f5810c67ef31107d3ff` | `_content/doc/tutorial/fuzz.md` | 1 | A | approved | 112 | 保留种子语料与生成语料的区别、反转不变量、UTF-8、有意失败与复现步骤。`initialise` 和 `different from` 符合语境，函数、标志和日志身份稳定。上游问题见 U05。 |
| 08 | `044093be1c7e66e84990fe9a66555c6915d8b7218335291cb5cc6badb6888292` | `_content/doc/tutorial/generics.md` | 1 | A | approved | 81 | 逐节核对具体函数到泛型函数的改写、类型约束、类型实参推断及 `comparable` 的引入。一般文字和开放注释的 `initialise` 一致，`Go Playground` 保留正式名称，类型及代码保留原义。 |
| 09 | `5b475205acbf5bd75bf05d04a110ff6d39bbc4e6b377943170aa2151ce86bed8` | `_content/doc/tutorial/getting-started.html` | 1 | A | approved | 36 | 核对安装先决条件、模块路径示例、`go mod init`、`go run` 与依赖发现。计算语境中的 `program` 和链接标签适用于英国读者，保留输出和站点名。 |
| 10 | `019f0fdcf18ddaffbb42b88a1cd2aae11f9e7f8dddcb0f16916113933357fa5f` | `_content/doc/tutorial/govulncheck-ide.md` | 1 | A | approved | 23 | VS Code 的命令标签、直接及间接依赖的诊断说明、截图替代文本与代码操作步骤一致。上游截图 markup 问题见 U06。 |
| 11 | `1829c72166fe3d16154c3f36be4e436b51e8d5ff1725c426d2564bf6a4c44275` | `_content/doc/tutorial/govulncheck.md` | 1 | A | approved | 34 | 逐步核对样例模块、工具安装、调用分析、诊断、升级与复查。`prioritise`、`initialise`、`analyse` 的地域化保持含义，保留模块、扫描命令和示例诊断。上游可复现性与标点见 U07。 |
| 12 | `b49a0f38f79787a87a714c55b10e2987434ebdcd78c2c1cc0480e46523893493` | `_content/doc/tutorial/greetings-multiple-people.html` | 1 | A | approved | 21 | 保留原 `Hello` 与新 `Hellos` 的兼容关系、切片输入与 map 输出、错误传播。`initialise` 对应 map 初始化，调用语义一致。上游参数个数表述见 U08。 |
| 13 | `66264496c6d846fefd6419e37c58df366152af07523cdd1f81088c8839f0e5ec` | `_content/doc/tutorial/handle-errors.html` | 2 | A | approved | 18 | 第 2 次尝试。核对输入为空时返回错误、调用侧检查及 `log.Fatal` 示例，保留 `nil`、导入与消息。行尾清理保持可见语义。 |
| 14 | `22e2b081cf7eb38b8a4bba0b99a2157e02e96f415f81f81e561b4aa42f15e957` | `_content/doc/tutorial/index.html` | 1 | A | approved | 13 | 教程索引的标题、说明及入口逐项对应，`A Tour of Go` 保留课程身份，页面结构、链接与导航顺序一致。 |
| 15 | `b49d8e873a0f66f6803077eb534583a155d2bd209a032d7c00fba8fea856da5c` | `_content/doc/tutorial/json.md` | 1 | B | rejected | 45 | 保留 JSON 编解码、流式接口、标签和自定义表示的范围与示例。L127、L310 的 `behaviour` 合适，开放说明中的 marshal 词族仍有英国拼写缺项，见 B02。上游示例另见 U09。 |
| 16 | `8eafdd7a23781d41ad01de6a5b46d597b781d0ef9c085dcba81918b0f2550991` | `_content/doc/tutorial/module-conclusion.html` | 1 | A | approved | 3 | 结语准确回顾模块、依赖、测试与安装，后续学习入口及链接与前文衔接，表达适用于英国读者。 |
| 17 | `0895c1f2bf020716e82386c738f1b63ff49194250cf4cf254f9cf346a453fc10` | `_content/doc/tutorial/random-greeting.html` | 1 | A | approved | 18 | 核对切片、`rand.Intn`、随机索引及错误检查，教学注释和命令输出保持。候选忠实传达原文，数组解释问题见 U02。 |
| 18 | `c3dfdb3d129df54ca09e79e21054c0afa5d3ec1bbd4e6cbeb227476bd8dcb0c3` | `_content/doc/tutorial/web-service-gin.md` | 1 | A | approved | 96 | 核对 Gin 路由、JSON 标签、状态码、GET/POST、按 ID 查找及完整示例。`serialise`、`capitalise`、`initialise` 及其派生形准确，代码和 API 身份保持。上游风险与教学说明见 U10。 |
| 19 | `b1d98230ae3df4fc789951b9434cebc92a097caf92e0493eb7d4e81f3135ea7e` | `_content/doc/tutorial/workspaces.md` | 1 | A | approved | 38 | 核对创建 workspace、加入模块、使用本地依赖与发布后版本解析。两处 `Initialise` 分别用于模块及工作区，命令及 `go.work` 指令保留。上游单复数问题见 U11。 |
| 20 | `d799614a9f1efd848505c615a88f2fb0f092ac22f743b3da042e12de1127fd8b` | `_content/doc/database/cancel-operations.md` | 1 | A | approved | 18 | 标题、段落与链接上下文中的取消词形使用 `cancelling`、`cancelled`，第三人称 `cancels` 及标识符 `cancel` 保持合适形式。超时、父子 Context 传播和 defer 语义一致。驱动前提见 U12。 |
| 21 | `710755b7111a6d99c424ec6d345cbbe68672a3dab3ba998432cd28fd258b42ce` | `_content/doc/database/change-data.md` | 1 | A | approved | 12 | `Exec` 与 `Query` 的适用分界、参数占位、插入 ID 和执行函数表完整对应。取消链接使用正确的地区化标题并保持目的地址。原文用词问题见 U13。 |
| 22 | `d61aeba25412a5486456e3e5f2d3910e0bf27381f71b37eba29853d462174a1b` | `_content/doc/database/execute-transactions.md` | 1 | A | approved | 21 | 事务的原子性、错误处理、延迟回滚及示例的顺序一致。取消术语、示例和表内链接身份保持，技术风险见 U14。 |
| 23 | `4708d52292821a7a838084e4407ab41f240bcfb3d77fc173497374f0e4788b70` | `_content/doc/database/index.md` | 1 | A | approved | 27 | 数据库入口页的 ORM、NoSQL、查询方式、事务、取消和连接池分支与源内容对应。取消入口使用相同 en-GB 标题，术语自然。驱动能力限定见 U12。 |
| 24 | `e1fb550acbf722fc3146f3acdf97ea9fc2a9bb5bfbef7742a40e0a02090d56c2` | `_content/doc/database/manage-connections.md` | 1 | A | approved | 27 | 逐条对照连接并发、池上限、空闲和生命周期设置、独占连接及 API 链接。`program` 是计算术语，清理尾部空白不改变语义。连接池解释及标题原文问题见 U15。 |
| 25 | `872da6c618956d7ff25dbe8db7d898808b6a78fc1b91244ffcda0f59ce2b1983` | `_content/doc/database/open-handle.md` | 1 | A | approved | 46 | 区分打开句柄、建立连接、凭据外置和释放资源。`customise` 与 `initialise` 用于开放正文，`sql.Open`、`sql.OpenDB`、`Ping` 与标识符保持。上游错误处理见 U16。 |
| 26 | `99bcfc67d240232a8ae7ad829fcd765e1343185e205b4e48c1f0605b72ed7be1` | `_content/doc/database/prepared-statements.md` | 2 | A | approved | 16 | 第 2 次尝试。`behaviour` 用于可见标题，`#behavior` 保留锚点身份。SQL 参数、事务绑定、独占连接与释放资源说明忠实。上游编译及表格问题见 U17。 |
| 27 | `21946bff61d8f7c52c444edcd122ea398ba80574a8095c37befa936541a9cd4c` | `_content/doc/database/querying.md` | 1 | A | approved | 49 | 单行和多行读取、`Scan`、无结果、错误检查、nullable 类型及多结果集语义保持。两处取消链接的地区化标题一致，API 和 SQL 保留。上游驱动条件见 U18。 |
| 28 | `ca5a4ed9af214836a5b317eb6961c46caa4daf529a5434b12251e58b94b36b16` | `_content/doc/database/sql-injection.md` | 1 | A | approved | 12 | 核对参数化查询的防御性讲解、占位符随驱动而异的说明、安全提示和示例身份。候选满足英国英语，源文对内部机制的限定见 U19。 |
| 29 | `83847dd2c9d2c76a864241e435e527d39c8697366d30bed775f4a77d2da50d9a` | `_content/doc/modules/developing.md` | 1 | A | approved | 39 | 核对发布流程、兼容性、模块发现和版本号。`decentralised`、`centralised`、`minimising`、`behaviour` 地区化准确，标题链接、锚点及模块身份保持。 |
| 30 | `61c3a8166079f2411ded5981623c0e2c7945ee164f8ac11b17d4f956b214174b` | `_content/doc/modules/gomod-ref.md` | 1 | A | approved | 126 | 完整核对 `module`、`go`、`toolchain`、`godebug`、`require`、`tool`、`replace`、`exclude`、`retract`、`ignore` 的适用范围和示例。英国拼写用于开放正文，`#synchronizing` 及代码保持原身份，两处段落链接提示见专项核对。上游命令表述见 U20。 |

## 本地 findings 与同类穷尽检查

### B01 · Snapshot 04 · B / rejected

Unit ID `ac96ff288b73304d3c61dcee7965ec6e2ff3da2d71518b9b952b44af38ec8a22`

Finding category — en-GB 地区用法遗漏（数量短语）。

Observed instances — _content/doc/tutorial/compile-install.html L7，开头段落的 `a couple new <code>go</code> commands` 在原文和候选中相同。此处 `a couple` 在形容词和复数名词前省去连接介词，是北美口语用法。按本页的英国英语教程语域，需要地区化数量结构。其含义仍指后续两个 Go 命令。

Same-class scan — 在当前 Unit 全部可见正文、标题、注释及导航核对 couple 数量用法及名词相邻形式，只有上述一处。

Revision scope — exact-instance-only，仅调整 L7 的数量短语，使其符合自然英国英语，保持“两个额外 Go 命令”的含义。

Out of scope — `<code>go</code>`、markup、其余编译和安装步骤、平台路径、命令及输出、导航和其他措辞。

### B02 · Snapshot 15 · B / rejected

Unit ID `b49d8e873a0f66f6803077eb534583a155d2bd209a032d7c00fba8fea856da5c`

Finding category — en-GB 地区拼写遗漏（JSON 开放说明中的 marshal 派生词）。

Observed instances — _content/doc/tutorial/json.md L252 `Unmarshaling`、L261 `unmarshaling`、L295 `marshaling` 和 `unmarshaling`、L326 `provides unmarshaling`、L346 `custom marshaling`、L365 `custom unmarshaling`。原文和候选在七处相同。这些以 -ing 结尾的词表示编解码过程，属于普通解释性正文。英国英语在这些派生形式中采用双 l。保留美式单 l 造成当前 en-GB 地区拼写遗漏。

Same-class scan — 核对整页标题、正文、列表和代码上下文中大小写不敏感的 `(un)?marshaling` 完整词，开放自然语言中共七处，均已列出。

Revision scope — exact-instance-only，仅对上述六行的七个开放正文词形作英国拼写调整，保持各处编解码方向、主语和技术含义。

Out of scope — 词干 `marshal`、第三人称 `marshals` / `unmarshals`、受保护的 `Marshal`、`Unmarshal`、`MarshalWrite`、`UnmarshalRead`、`MarshalerTo`、`UnmarshalerFrom`、`MarshalJSONTo`、`UnmarshalJSONFrom`，以及其他 Go API、代码、命令、链接、路径和上游示例问题。

## 上游反馈候选

以下各项源于冻结英文原文。en-GB 未新增、改变或扩大其含义，这些条目独立于 machine judgments。涉及严重技术误导、编译或运行风险的 U10、U12、U14、U16、U17 交 Coordinator / Maintainer 判断受影响范围与发布处理。证据来自冻结示例、说明和代码的对照，本轮未执行外部链接验收或示例运行。

| 候选 | Unit ID、路径及原文位置 | 原文依据与影响 |
| --- | --- | --- |
| U01 | `8426f1da8d90fc8a8717f7ba1d9879c9bcbb1d499c3cbdca65ba4b9c1783b2ef` `_content/learn/index.md` L117–122 | Qwiklabs 卡片循环每轮输出一个 `<li>` 起始标签和两个 `</li>` 结束标签。冻结原文和候选相同，额外结束标签使列表 markup 无效。未执行浏览器验收。 |
| U02 | `704fb9e2968f11379508a1f22a9837e154dd94ef14e4f781ecd7d7ed701a13a3` `_content/doc/tutorial/create-module.html` L39–40 <br> `0895c1f2bf020716e82386c738f1b63ff49194250cf4cf254f9cf346a453fc10` `_content/doc/tutorial/random-greeting.html` L17–19, L82–85 | 导航称 slice 是动态大小的数组，详细教程又明说底层数组的大小可动态改变。Go 数组长度固定。切片长度可以改变，扩容可能分配另一底层数组。原文与候选都保留了该教学说法，影响数组与切片的概念区分。 |
| U03 | `704fb9e2968f11379508a1f22a9837e154dd94ef14e4f781ecd7d7ed701a13a3` `_content/doc/tutorial/create-module.html` L221–229 | `function-syntax.png` 是讲解函数签名的图，原文和候选均没有 `alt` 属性。邻接文本已讲解参数和返回类型，图本身仍缺少文字替代。 |
| U04 | `36346dcd0f2901eadeb8f4ec8c70dc4c0e709457e72ed30880c9e471e18c398a` `_content/doc/tutorial/database-access.md` L523–533, L546–569 | 说明把 `QueryRow` 的错误归到 `Rows.Scan`，紧邻的链接和示例用的是 `Row.Scan`。后段又说打印 ID，实际 `%v` 输出整项专辑值。两处都可能让读者误读 API 或预期输出，候选沿用原文。 |
| U05 | `0ecf62b07a368ffb8b06193d58be2c23e812fcbb51bf4f5810c67ef31107d3ff` `_content/doc/tutorial/fuzz.md` L525–530, L553–564, L635–664, L795–810 | 原文把 `[]rune` 转换说成将字节切片编码为 UTF-8，实际是从字符串中按 UTF-8 解码并用替换 rune 表示非法编码。复现步骤说 `-run` 值是 hash，本页给出的语法和命令都带 fuzz target 名。测试代码在第二次 `Reverse` 返回错误后提前退出，可能跳过对合法输入产生非法 UTF-8 输出的检查。候选保留这些原有条件和流程。 |
| U06 | `019f0fdcf18ddaffbb42b88a1cd2aae11f9e7f8dddcb0f16916113933357fa5f` `_content/doc/tutorial/govulncheck-ide.md` L28, L80, L86, L96, L106 | 五张截图的 `width` 和 `height` 之间使用 U+200A，HTML 属性分隔要求 ASCII 空白。相同 markup 中还给 void 元素 `img` 写了结束标签。这是原文渲染语法问题，可能使预期的高度属性无法识别。未执行浏览器验收。 |
| U07 | `1829c72166fe3d16154c3f36be4e436b51e8d5ff1725c426d2564bf6a4c44275` `_content/doc/tutorial/govulncheck.md` L38–39, L80–104, L133–188, L257–275 | 步骤使用未固定的依赖解析和 `govulncheck@latest`，却要求看到固定版本及 2023 年漏洞数据库的特定输出，末步把单次示例结果写成确定结果。读者使用不同工具或漏洞数据时无法凭文中版本和输出判断结果是否符合预期。另有 L39 未闭合括号和 L141 的句读中断。候选保留技术范围，地区拼写修改与这些原有问题无关。 |
| U08 | `b49a0f38f79787a87a714c55b10e2987434ebdcd78c2c1cc0480e46523893493` `_content/doc/tutorial/greetings-multiple-people.html` L26–29, L56–62, L92–101 | 英文说新函数有多个参数，签名 `Hellos(names []string)` 接受的是一个参数，其值可以装多个名字。候选忠实保留原说明，问题会混淆参数个数和切片元素个数。 |
| U09 | `b49d8e873a0f66f6803077eb534583a155d2bd209a032d7c00fba8fea856da5c` `_content/doc/tutorial/json.md` L312–323, L338, L349–366 | Version 示例声明 `v` 却编码 `s`，仅按所列片段不能得到声称的 Version 输出。L338 有 `these method` 数一致错误。解码示例声称要求严格三段版本格式，但按 `%d.%d.%d` 的 `fmt.Sscanf` 调用后没有检验是否消费完整字符串。读者不能把该示例当成完整格式校验。候选保留原实现及说法。 |
| U10 | `c3dfdb3d129df54ca09e79e21054c0afa5d3ec1bbd4e6cbeb227476bd8dcb0c3` `_content/doc/tutorial/web-service-gin.md` L185–205, L233–241, L344–356, L616–656 | 获取所有专辑的处理函数把切片交给序列化，说明却称为 struct。原文还将 `getAlbums()` 描述成可以传递的调用结果，该处理函数实际需要 Context 参数且无返回值。完整示例在 HTTP 处理函数之间共用 `albums`，POST 修改切片，GET 读取且均未同步。示例的 localhost 顺序演示不呈现并发风险，同一服务并发读写可产生数据竞争。候选未扩大适用范围。并发风险交 Coordinator / Maintainer 裁决。 |
| U11 | `b1d98230ae3df4fc789951b9434cebc92a097caf92e0493eb7d4e81f3135ea7e` `_content/doc/tutorial/workspaces.md` L123–130 | 说明 `./hello` 的单个模块时用了复数 `main modules`。下一段使用复数指完整 workspace 则是合理的。候选保留了原文数一致问题，不改变 `use` 的指令语义。 |
| U12 | `d799614a9f1efd848505c615a88f2fb0f092ac22f743b3da042e12de1127fd8b` `_content/doc/database/cancel-operations.md` L24–32, L52–60 <br> `4708d52292821a7a838084e4407ab41f240bcfb3d77fc173497374f0e4788b70` `_content/doc/database/index.md` L63–74 | 冻结说明把 Context 取消和底层数据库操作及时停止写得过于确定。Context 可以传播取消，驱动能否及时停止实际工作仍有依赖条件。直接照原文理解可能对超时、连接及资源释放作出过强假定。候选只地区化拼写，未扩大保证。前提缺失的运行影响交 Coordinator / Maintainer 裁决。 |
| U13 | `710755b7111a6d99c424ec6d345cbbe68672a3dab3ba998432cd28fd258b42ce` `_content/doc/database/change-data.md` L16–19 | 原文和候选保留 `add a new record album` 的名词顺序。旁边的表名和 `AddAlbum` 示例足以判明意图，这是原文语法问题。 |
| U14 | `d61aeba25412a5486456e3e5f2d3910e0bf27381f71b37eba29853d462174a1b` `_content/doc/database/execute-transactions.md` L99–109, L121–143 | 下单示例用默认事务选项，先读取库存是否充足，再作无库存条件的递减。事务内的两步操作并不足以在所有数据库和隔离设定下防止两个并发订单一起通过库存判断。读者把示例当作并发库存控制时可遇到超卖。原文和候选都保留该教学代码，运行风险交 Coordinator / Maintainer 裁决。 |
| U15 | `e1fb550acbf722fc3146f3acdf97ea9fc2a9bb5bfbef7742a40e0a02090d56c2` `_content/doc/database/manage-connections.md` L30–41, L52–56, L69–78 | 连接达到上限时，说明称等操作完成后将创建另一个连接，忽略归还的连接可以重用。默认保留两个是空闲连接上限，文案 `at any given moment` 容易读成始终有两条。空闲时长标题中的 `amount a time` 亦为原文语法问题。 |
| U16 | `872da6c618956d7ff25dbe8db7d898808b6a78fc1b91244ffcda0f59ce2b1983` `_content/doc/database/open-handle.md` L162–186 | 紧邻文字要求检查 `sql.Open` 的错误，`Ping` 示例却继续使用 `db`，没有先处理本次 `sql.Open` 的 `err`。打开句柄失败时，示例可能在 `Ping` 处因无有效句柄而失败。候选忠实保留，运行风险交 Coordinator / Maintainer 裁决。 |
| U17 | `99bcfc67d240232a8ae7ad829fcd765e1343185e205b4e48c1f0605b72ed7be1` `_content/doc/database/prepared-statements.md` L33–55, L99–106 | 同一函数作用域先以 `stmt, err :=` 声明 `err`，随后以单独的 `err :=` 再声明已有变量，无新变量，Go 编译器会拒绝该片段。表格 `in-transaction'` 另有多余撇号。候选第 2 次尝试的标题和空白调整均没有改变两处。示例编译问题交 Coordinator / Maintainer 裁决。 |
| U18 | `21946bff61d8f7c52c444edcd122ea398ba80574a8095c37befa936541a9cd4c` `_content/doc/database/querying.md` L274–292 | 多结果集示例直接把两条语句交给同一次 `Query`，未交代后端及驱动需要支持一次执行多条语句并返回多结果集。环境不满足时，代码可能在打开结果集前失败。候选保留原示例和条件。 |
| U19 | `ca5a4ed9af214836a5b317eb6961c46caa4daf529a5434b12251e58b94b36b16` `_content/doc/database/sql-injection.md` L18–25 | 防御段把 `database/sql` 的参数绑定统一描述为必然先生成准备语句。参数应作为参数传入的建议依然成立，具体执行和预处理机制由驱动实现。候选忠实保留这条原有机制表述，没有添加安全保证。 |
| U20 | `61c3a8166079f2411ded5981623c0e2c7945ee164f8ac11b17d4f956b214174b` `_content/doc/modules/gomod-ref.md` L31–35 | 介绍把 `go mod edit` 与 `go get`、`go mod tidy` 一起描述为会确保依赖需求一致。编辑指令可改变 go.mod，而仅编辑文件不解析或验证依赖图。读者容易把编辑命令当成模块一致性校验。候选保留同一陈述。 |

## Language Attention 核对

逐条使用包内候选的 Unit ID、原始 locator 和完整 source/target 核对，以下保留按 JSON 中出现顺序计数的全局序号。对同词、截断及 markup 分隔情形，先定位提示涉及的可见词段，再结合完整段落及逐页审核判断。表内行号为候选正文定位，重复片段的等价位置一并保留。提示与本地或上游条目有直接对应时用条目编号标识。其余提示的相似文字在该上下文中适用。

两处 `paragraph-link-split` 均在第 30 页。#1054 对应 L523–524 的 fork 链接，L443–444 是同一可见标签及目的地址的另一处。#1056 对应 L525–526 的本地目录链接，L484–485 是同一标签及目的地址的另一处。四个位置的源码换行均发生在 Markdown 标签内部，完整原文和候选的标签、目标 URL 与锚点一致，保留链接语义。

| 序号 | Unit 索引 | 原 locator | 候选行 | 处置 |
| --- | --- | --- | --- | --- |
| 1 | 01 | `markdown-rendered/html/paragraph/2` | L15–17 | 语境核对完成 |
| 2 | 01 | `markdown-rendered/html/paragraph/4` | L48–68 | 语境核对完成 |
| 3 | 01 | `markdown-rendered/html/paragraph/8` | L95 | 语境核对完成 |
| 4 | 02 | `html/paragraph/1` | L7–9 | 语境核对完成 |
| 5 | 02 | `html/paragraph/11` | L90–93 | 语境核对完成 |
| 6 | 02 | `html/paragraph/11` | L95, L103 | 语境核对完成 |
| 7 | 02 | `html/paragraph/12` | L98–101 | 语境核对完成 |
| 8 | 02 | `html/paragraph/12` | L95, L103 | 语境核对完成 |
| 9 | 02 | `html/paragraph/13` | L111 | 语境核对完成 |
| 10 | 02 | `html/paragraph/14` | L118–119 | 语境核对完成 |
| 11 | 02 | `html/paragraph/14` | L120–121 | 语境核对完成 |
| 12 | 02 | `html/paragraph/17` | L148–149 | 语境核对完成 |
| 13 | 02 | `html/paragraph/17` | L149–150 | 语境核对完成 |
| 14 | 02 | `html/paragraph/17` | L150–151 | 语境核对完成 |
| 15 | 02 | `html/paragraph/18` | L155 | 语境核对完成 |
| 16 | 02 | `html/paragraph/18` | L156–157 | 语境核对完成 |
| 17 | 02 | `html/paragraph/19` | L111, L177 | 语境核对完成 |
| 18 | 02 | `html/paragraph/2` | L14–15 | 语境核对完成 |
| 19 | 02 | `html/paragraph/20` | L181–183 | 语境核对完成 |
| 20 | 02 | `html/paragraph/21` | L200–201 | 语境核对完成 |
| 21 | 02 | `html/paragraph/22` | L206–209 | 语境核对完成 |
| 22 | 02 | `html/paragraph/3` | L19–20 | 语境核对完成 |
| 23 | 02 | `html/paragraph/3` | L21 | 语境核对完成 |
| 24 | 02 | `html/paragraph/4` | L26 | 语境核对完成 |
| 25 | 02 | `html/paragraph/6` | L35 | 语境核对完成 |
| 26 | 02 | `html/paragraph/8` | L73 | 语境核对完成 |
| 27 | 02 | `html/paragraph/9` | L78–79 | 语境核对完成 |
| 28 | 02 | `html/paragraph/9` | L81–82 | 语境核对完成 |
| 29 | 03 | `html/paragraph/1` | L8–9 | 语境核对完成 |
| 30 | 03 | `html/paragraph/1` | L9–10 | 语境核对完成 |
| 31 | 03 | `html/paragraph/10` | L72–73 | 语境核对完成 |
| 32 | 03 | `html/paragraph/11` | L76 | 语境核对完成 |
| 33 | 03 | `html/paragraph/13` | L101–102 | 语境核对完成 |
| 34 | 03 | `html/paragraph/14` | L106–107 | 语境核对完成 |
| 35 | 03 | `html/paragraph/14` | L108–109 | 语境核对完成 |
| 36 | 03 | `html/paragraph/14` | L110–111 | 语境核对完成 |
| 37 | 03 | `html/paragraph/17` | L126–127 | 语境核对完成 |
| 38 | 03 | `html/paragraph/17` | L127–129 | 语境核对完成 |
| 39 | 03 | `html/paragraph/18` | L137–138 | 语境核对完成 |
| 40 | 03 | `html/paragraph/19` | L143–144 | 语境核对完成 |
| 41 | 03 | `html/paragraph/2` | L15–16 | 语境核对完成 |
| 42 | 03 | `html/paragraph/20` | L152–153 | 语境核对完成 |
| 43 | 03 | `html/paragraph/20` | L153–154 | 语境核对完成 |
| 44 | 03 | `html/paragraph/21` | L143, L168 | 语境核对完成 |
| 45 | 03 | `html/paragraph/21` | L171–172 | 语境核对完成 |
| 46 | 03 | `html/paragraph/23` | L191–192 | 语境核对完成 |
| 47 | 03 | `html/paragraph/23` | L194–195 | 语境核对完成 |
| 48 | 03 | `html/paragraph/24` | L199–201 | 语境核对完成 |
| 49 | 03 | `html/paragraph/25` | L206 | 语境核对完成 |
| 50 | 03 | `html/paragraph/26` | L211–212 | 语境核对完成 |
| 51 | 03 | `html/paragraph/27` | L216–217 | 语境核对完成 |
| 52 | 03 | `html/paragraph/29` | L231 | 语境核对完成 |
| 53 | 03 | `html/paragraph/3` | L21–22 | 语境核对完成 |
| 54 | 03 | `html/paragraph/4` | L25–26 | 语境核对完成 |
| 55 | 03 | `html/paragraph/5` | L33–34 | 语境核对完成 |
| 56 | 03 | `html/paragraph/6` | L46 | 语境核对完成 |
| 57 | 03 | `html/paragraph/7` | L49 | 语境核对完成 |
| 58 | 03 | `html/paragraph/7` | L52–53 | 语境核对完成 |
| 59 | 03 | `html/paragraph/9` | L67–68 | 语境核对完成 |
| 60 | 04 | `html/paragraph/1` | L7 | B01 见证据 |
| 61 | 04 | `html/paragraph/1` | L8–10 | 语境核对完成 |
| 62 | 04 | `html/paragraph/11` | L70–72 | 语境核对完成 |
| 63 | 04 | `html/paragraph/12` | L75–76 | 语境核对完成 |
| 64 | 04 | `html/paragraph/14` | L85 | 语境核对完成 |
| 65 | 04 | `html/paragraph/15` | L95 | 语境核对完成 |
| 66 | 04 | `html/paragraph/15` | L96–97 | 语境核对完成 |
| 67 | 04 | `html/paragraph/16` | L102 | 语境核对完成 |
| 68 | 04 | `html/paragraph/17` | L105–106 | 语境核对完成 |
| 69 | 04 | `html/paragraph/18` | L111 | 语境核对完成 |
| 70 | 04 | `html/paragraph/2` | L13 | 语境核对完成 |
| 71 | 04 | `html/paragraph/20` | L130 | 语境核对完成 |
| 72 | 04 | `html/paragraph/20` | L131 | 语境核对完成 |
| 73 | 04 | `html/paragraph/20` | L132 | 语境核对完成 |
| 74 | 04 | `html/paragraph/22` | L153 | 语境核对完成 |
| 75 | 04 | `html/paragraph/23` | L160–161 | 语境核对完成 |
| 76 | 04 | `html/paragraph/25` | L177–179 | 语境核对完成 |
| 77 | 04 | `html/paragraph/3` | L19–20 | 语境核对完成 |
| 78 | 04 | `html/paragraph/5` | L29–30 | 语境核对完成 |
| 79 | 04 | `html/paragraph/6` | L35, L42 | 语境核对完成 |
| 80 | 04 | `html/paragraph/6` | L36 | 语境核对完成 |
| 81 | 04 | `html/paragraph/7` | L42 | 语境核对完成 |
| 82 | 04 | `html/paragraph/8` | L46–47 | 语境核对完成 |
| 83 | 05 | `html/paragraph/1` | L7–8 | 语境核对完成 |
| 84 | 05 | `html/paragraph/1` | L8 | 语境核对完成 |
| 85 | 05 | `html/paragraph/1` | L8–10 | 语境核对完成 |
| 86 | 05 | `html/paragraph/10` | L53–54 | 语境核对完成 |
| 87 | 05 | `html/paragraph/13` | L67–68 | 语境核对完成 |
| 88 | 05 | `html/paragraph/14` | L71–72 | 语境核对完成 |
| 89 | 05 | `html/paragraph/15` | L75–76 | 语境核对完成 |
| 90 | 05 | `html/paragraph/15` | L76–77 | 语境核对完成 |
| 91 | 05 | `html/paragraph/16` | L80–81 | 语境核对完成 |
| 92 | 05 | `html/paragraph/18` | L88–91 | 语境核对完成 |
| 93 | 05 | `html/paragraph/19` | L97–98 | 语境核对完成 |
| 94 | 05 | `html/paragraph/19` | L99 | 语境核对完成 |
| 95 | 05 | `html/paragraph/2` | L15–17 | 语境核对完成 |
| 96 | 05 | `html/paragraph/20` | L103–105 | 语境核对完成 |
| 97 | 05 | `html/paragraph/25` | L136 | 语境核对完成 |
| 98 | 05 | `html/paragraph/27` | L154–155 | 语境核对完成 |
| 99 | 05 | `html/paragraph/27` | L155–156 | 语境核对完成 |
| 100 | 05 | `html/paragraph/27` | L157 | 语境核对完成 |
| 101 | 05 | `html/paragraph/28` | L161–163 | 语境核对完成 |
| 102 | 05 | `html/paragraph/29` | L173–175 | 语境核对完成 |
| 103 | 05 | `html/paragraph/29` | L175–176 | 语境核对完成 |
| 104 | 05 | `html/paragraph/29` | L176–178 | 语境核对完成 |
| 105 | 05 | `html/paragraph/3` | L21–22 | 语境核对完成 |
| 106 | 05 | `html/paragraph/30` | L183 | 语境核对完成 |
| 107 | 05 | `html/paragraph/32` | L205–207 | 语境核对完成 |
| 108 | 05 | `html/paragraph/36` | L223–224 | U03 见证据 |
| 109 | 05 | `html/paragraph/36` | L224–226 | U03 见证据 |
| 110 | 05 | `html/paragraph/38` | L236–238 | 语境核对完成 |
| 111 | 05 | `html/paragraph/39` | L249–250 | 语境核对完成 |
| 112 | 05 | `html/paragraph/4` | L27–28 | 语境核对完成 |
| 113 | 05 | `html/paragraph/40` | L255 | 语境核对完成 |
| 114 | 05 | `html/paragraph/41` | L261 | 语境核对完成 |
| 115 | 05 | `html/paragraph/5` | L31–32 | 语境核对完成 |
| 116 | 05 | `html/paragraph/6` | L35–36 | 语境核对完成 |
| 117 | 05 | `html/paragraph/7` | L39–40 | U02 见证据 |
| 118 | 05 | `html/paragraph/8` | L44–46 | 语境核对完成 |
| 119 | 05 | `html/paragraph/9` | L49–50 | 语境核对完成 |
| 120 | 06 | `markdown-rendered/html/paragraph/1` | L6 | 语境核对完成 |
| 121 | 06 | `markdown-rendered/html/paragraph/100` | L445–446 | 语境核对完成 |
| 122 | 06 | `markdown-rendered/html/paragraph/101` | L448–449 | 语境核对完成 |
| 123 | 06 | `markdown-rendered/html/paragraph/101` | L451 | 语境核对完成 |
| 124 | 06 | `markdown-rendered/html/paragraph/102` | L453–454 | 语境核对完成 |
| 125 | 06 | `markdown-rendered/html/paragraph/104` | L458 | 语境核对完成 |
| 126 | 06 | `markdown-rendered/html/paragraph/104` | L459–460 | 语境核对完成 |
| 127 | 06 | `markdown-rendered/html/paragraph/108` | L476–477 | 语境核对完成 |
| 128 | 06 | `markdown-rendered/html/paragraph/111` | L359, L483, L562, L641 | U04 见证据 |
| 129 | 06 | `markdown-rendered/html/paragraph/112` | L491 | 语境核对完成 |
| 130 | 06 | `markdown-rendered/html/paragraph/114` | L495 | 语境核对完成 |
| 131 | 06 | `markdown-rendered/html/paragraph/115` | L497 | 语境核对完成 |
| 132 | 06 | `markdown-rendered/html/paragraph/119` | L524–525 | U04 见证据 |
| 133 | 06 | `markdown-rendered/html/paragraph/120` | L528–529 | U04 见证据 |
| 134 | 06 | `markdown-rendered/html/paragraph/123` | L537–539 | 语境核对完成 |
| 135 | 06 | `markdown-rendered/html/paragraph/130` | L359, L483, L562, L641 | U04 见证据 |
| 136 | 06 | `markdown-rendered/html/paragraph/131` | L572 | 语境核对完成 |
| 137 | 06 | `markdown-rendered/html/paragraph/133` | L576–577 | 语境核对完成 |
| 138 | 06 | `markdown-rendered/html/paragraph/134` | L580 | 语境核对完成 |
| 139 | 06 | `markdown-rendered/html/paragraph/136` | L584–585 | 语境核对完成 |
| 140 | 06 | `markdown-rendered/html/paragraph/140` | L611, L616 | 语境核对完成 |
| 141 | 06 | `markdown-rendered/html/paragraph/142` | L611–613, L616 | 语境核对完成 |
| 142 | 06 | `markdown-rendered/html/paragraph/146` | L636–637 | 语境核对完成 |
| 143 | 06 | `markdown-rendered/html/paragraph/148` | L359, L483, L562, L641 | U04 见证据 |
| 144 | 06 | `markdown-rendered/html/paragraph/15` | L38–39 | 语境核对完成 |
| 145 | 06 | `markdown-rendered/html/paragraph/150` | L653–654 | 语境核对完成 |
| 146 | 06 | `markdown-rendered/html/paragraph/152` | L658–659 | 语境核对完成 |
| 147 | 06 | `markdown-rendered/html/paragraph/153` | L661–662 | 语境核对完成 |
| 148 | 06 | `markdown-rendered/html/paragraph/154` | L664–665 | 语境核对完成 |
| 149 | 06 | `markdown-rendered/html/paragraph/156` | L669 | 语境核对完成 |
| 150 | 06 | `markdown-rendered/html/paragraph/17` | L42 | 语境核对完成 |
| 151 | 06 | `markdown-rendered/html/paragraph/18` | L43–44 | 语境核对完成 |
| 152 | 06 | `markdown-rendered/html/paragraph/2` | L9 | 语境核对完成 |
| 153 | 06 | `markdown-rendered/html/paragraph/2` | L10 | 语境核对完成 |
| 154 | 06 | `markdown-rendered/html/paragraph/20` | L48 | 语境核对完成 |
| 155 | 06 | `markdown-rendered/html/paragraph/21` | L50 | 语境核对完成 |
| 156 | 06 | `markdown-rendered/html/paragraph/24` | L64–65 | 语境核对完成 |
| 157 | 06 | `markdown-rendered/html/paragraph/25` | L67–68 | 语境核对完成 |
| 158 | 06 | `markdown-rendered/html/paragraph/26` | L76–77 | 语境核对完成 |
| 159 | 06 | `markdown-rendered/html/paragraph/27` | L79 | 语境核对完成 |
| 160 | 06 | `markdown-rendered/html/paragraph/28` | L86–88 | 语境核对完成 |
| 161 | 06 | `markdown-rendered/html/paragraph/29` | L90–92 | 语境核对完成 |
| 162 | 06 | `markdown-rendered/html/paragraph/3` | L14–16 | 语境核对完成 |
| 163 | 06 | `markdown-rendered/html/paragraph/3` | L16–18 | 语境核对完成 |
| 164 | 06 | `markdown-rendered/html/paragraph/32` | L98–99 | 语境核对完成 |
| 165 | 06 | `markdown-rendered/html/paragraph/32` | L99–100 | 语境核对完成 |
| 166 | 06 | `markdown-rendered/html/paragraph/33` | L102 | 语境核对完成 |
| 167 | 06 | `markdown-rendered/html/paragraph/38` | L124 | 语境核对完成 |
| 168 | 06 | `markdown-rendered/html/paragraph/39` | L131 | 语境核对完成 |
| 169 | 06 | `markdown-rendered/html/paragraph/4` | L20–22 | 语境核对完成 |
| 170 | 06 | `markdown-rendered/html/paragraph/42` | L156–158 | 语境核对完成 |
| 171 | 06 | `markdown-rendered/html/paragraph/45` | L165 | 语境核对完成 |
| 172 | 06 | `markdown-rendered/html/paragraph/47` | L173–174 | 语境核对完成 |
| 173 | 06 | `markdown-rendered/html/paragraph/5` | L24 | 语境核对完成 |
| 174 | 06 | `markdown-rendered/html/paragraph/50` | L193 | 语境核对完成 |
| 175 | 06 | `markdown-rendered/html/paragraph/51` | L195–196 | 语境核对完成 |
| 176 | 06 | `markdown-rendered/html/paragraph/52` | L199–200 | 语境核对完成 |
| 177 | 06 | `markdown-rendered/html/paragraph/53` | L202–203 | 语境核对完成 |
| 178 | 06 | `markdown-rendered/html/paragraph/54` | L206 | 语境核对完成 |
| 179 | 06 | `markdown-rendered/html/paragraph/55` | L208 | 语境核对完成 |
| 180 | 06 | `markdown-rendered/html/paragraph/55` | L209 | 语境核对完成 |
| 181 | 06 | `markdown-rendered/html/paragraph/56` | L211 | 语境核对完成 |
| 182 | 06 | `markdown-rendered/html/paragraph/60` | L225 | 语境核对完成 |
| 183 | 06 | `markdown-rendered/html/paragraph/62` | L229 | 语境核对完成 |
| 184 | 06 | `markdown-rendered/html/paragraph/63` | L231–232 | 语境核对完成 |
| 185 | 06 | `markdown-rendered/html/paragraph/68` | L271–273 | 语境核对完成 |
| 186 | 06 | `markdown-rendered/html/paragraph/69` | L277 | 语境核对完成 |
| 187 | 06 | `markdown-rendered/html/paragraph/70` | L279–280 | 语境核对完成 |
| 188 | 06 | `markdown-rendered/html/paragraph/72` | L286–287 | 语境核对完成 |
| 189 | 06 | `markdown-rendered/html/paragraph/73` | L289–291 | 语境核对完成 |
| 190 | 06 | `markdown-rendered/html/paragraph/74` | L293–294 | 语境核对完成 |
| 191 | 06 | `markdown-rendered/html/paragraph/74` | L295–296 | 语境核对完成 |
| 192 | 06 | `markdown-rendered/html/paragraph/77` | L303–304 | 语境核对完成 |
| 193 | 06 | `markdown-rendered/html/paragraph/78` | L306 | 语境核对完成 |
| 194 | 06 | `markdown-rendered/html/paragraph/81` | L325 | 语境核对完成 |
| 195 | 06 | `markdown-rendered/html/paragraph/82` | L328–330 | 语境核对完成 |
| 196 | 06 | `markdown-rendered/html/paragraph/83` | L338 | 语境核对完成 |
| 197 | 06 | `markdown-rendered/html/paragraph/83` | L339–340 | 语境核对完成 |
| 198 | 06 | `markdown-rendered/html/paragraph/87` | L359, L483, L562, L641 | U04 见证据 |
| 199 | 06 | `markdown-rendered/html/paragraph/87` | L360–361 | 语境核对完成 |
| 200 | 06 | `markdown-rendered/html/paragraph/88` | L368 | 语境核对完成 |
| 201 | 06 | `markdown-rendered/html/paragraph/91` | L375 | 语境核对完成 |
| 202 | 06 | `markdown-rendered/html/paragraph/91` | L376–378 | 语境核对完成 |
| 203 | 06 | `markdown-rendered/html/paragraph/93` | L382–383 | 语境核对完成 |
| 204 | 06 | `markdown-rendered/html/paragraph/96` | L425–427 | 语境核对完成 |
| 205 | 06 | `markdown-rendered/html/paragraph/97` | L430–431 | 语境核对完成 |
| 206 | 06 | `markdown-rendered/html/paragraph/98` | L433–435 | 语境核对完成 |
| 207 | 06 | `markdown-rendered/html/paragraph/98` | L436–437 | 语境核对完成 |
| 208 | 06 | `markdown-rendered/html/paragraph/98` | L438 | 语境核对完成 |
| 209 | 06 | `markdown-rendered/html/paragraph/99` | L441–442 | 语境核对完成 |
| 210 | 07 | `markdown-rendered/html/paragraph/1` | L8 | 语境核对完成 |
| 211 | 07 | `markdown-rendered/html/paragraph/1` | L8–10 | 语境核对完成 |
| 212 | 07 | `markdown-rendered/html/paragraph/1` | L11 | 语境核对完成 |
| 213 | 07 | `markdown-rendered/html/paragraph/100` | L451–452 | 语境核对完成 |
| 214 | 07 | `markdown-rendered/html/paragraph/102` | L456, L587–588 | 语境核对完成 |
| 215 | 07 | `markdown-rendered/html/paragraph/103` | L469–470 | 语境核对完成 |
| 216 | 07 | `markdown-rendered/html/paragraph/107` | L484 | 语境核对完成 |
| 217 | 07 | `markdown-rendered/html/paragraph/108` | L503–505 | 语境核对完成 |
| 218 | 07 | `markdown-rendered/html/paragraph/111` | L511 | 语境核对完成 |
| 219 | 07 | `markdown-rendered/html/paragraph/112` | L374–375, L513–514 | 语境核对完成 |
| 220 | 07 | `markdown-rendered/html/paragraph/114` | L518–521 | 语境核对完成 |
| 221 | 07 | `markdown-rendered/html/paragraph/115` | L523 | 语境核对完成 |
| 222 | 07 | `markdown-rendered/html/paragraph/116` | L525 | U05 见证据 |
| 223 | 07 | `markdown-rendered/html/paragraph/116` | L525–527 | U05 见证据 |
| 224 | 07 | `markdown-rendered/html/paragraph/116` | L527 | U05 见证据 |
| 225 | 07 | `markdown-rendered/html/paragraph/116` | L530 | U05 见证据 |
| 226 | 07 | `markdown-rendered/html/paragraph/119` | L548–549 | 语境核对完成 |
| 227 | 07 | `markdown-rendered/html/paragraph/12` | L30–31 | 语境核对完成 |
| 228 | 07 | `markdown-rendered/html/paragraph/12` | L31–32 | 语境核对完成 |
| 229 | 07 | `markdown-rendered/html/paragraph/121` | L553–554 | U05 见证据 |
| 230 | 07 | `markdown-rendered/html/paragraph/122` | L556–557 | U05 见证据 |
| 231 | 07 | `markdown-rendered/html/paragraph/122` | L557–558 | U05 见证据 |
| 232 | 07 | `markdown-rendered/html/paragraph/122` | L558–560 | U05 见证据 |
| 233 | 07 | `markdown-rendered/html/paragraph/123` | L577 | 语境核对完成 |
| 234 | 07 | `markdown-rendered/html/paragraph/125` | L582 | 语境核对完成 |
| 235 | 07 | `markdown-rendered/html/paragraph/128` | L603–604 | 语境核对完成 |
| 236 | 07 | `markdown-rendered/html/paragraph/129` | L606 | 语境核对完成 |
| 237 | 07 | `markdown-rendered/html/paragraph/129` | L606–607 | 语境核对完成 |
| 238 | 07 | `markdown-rendered/html/paragraph/130` | L621–622 | 语境核对完成 |
| 239 | 07 | `markdown-rendered/html/paragraph/131` | L624 | 语境核对完成 |
| 240 | 07 | `markdown-rendered/html/paragraph/132` | L635–636 | U05 见证据 |
| 241 | 07 | `markdown-rendered/html/paragraph/133` | L663–664 | U05 见证据 |
| 242 | 07 | `markdown-rendered/html/paragraph/136` | L676–677 | 语境核对完成 |
| 243 | 07 | `markdown-rendered/html/paragraph/136` | L677–678 | 语境核对完成 |
| 244 | 07 | `markdown-rendered/html/paragraph/136` | L678–679 | 语境核对完成 |
| 245 | 07 | `markdown-rendered/html/paragraph/137` | L695–696 | 语境核对完成 |
| 246 | 07 | `markdown-rendered/html/paragraph/139` | L719 | 语境核对完成 |
| 247 | 07 | `markdown-rendered/html/paragraph/14` | L36–37 | 语境核对完成 |
| 248 | 07 | `markdown-rendered/html/paragraph/140` | L722–725 | 语境核对完成 |
| 249 | 07 | `markdown-rendered/html/paragraph/142` | L731 | 语境核对完成 |
| 250 | 07 | `markdown-rendered/html/paragraph/143` | L733–735 | 语境核对完成 |
| 251 | 07 | `markdown-rendered/html/paragraph/144` | L737–738 | 语境核对完成 |
| 252 | 07 | `markdown-rendered/html/paragraph/145` | L740–742 | 语境核对完成 |
| 253 | 07 | `markdown-rendered/html/paragraph/15` | L38 | 语境核对完成 |
| 254 | 07 | `markdown-rendered/html/paragraph/16` | L39–40 | 语境核对完成 |
| 255 | 07 | `markdown-rendered/html/paragraph/17` | L41–42 | 语境核对完成 |
| 256 | 07 | `markdown-rendered/html/paragraph/19` | L46 | 语境核对完成 |
| 257 | 07 | `markdown-rendered/html/paragraph/2` | L13–14 | 语境核对完成 |
| 258 | 07 | `markdown-rendered/html/paragraph/20` | L48 | 语境核对完成 |
| 259 | 07 | `markdown-rendered/html/paragraph/23` | L62–63 | 语境核对完成 |
| 260 | 07 | `markdown-rendered/html/paragraph/24` | L65 | 语境核对完成 |
| 261 | 07 | `markdown-rendered/html/paragraph/26` | L74 | 语境核对完成 |
| 262 | 07 | `markdown-rendered/html/paragraph/27` | L81–83 | 语境核对完成 |
| 263 | 07 | `markdown-rendered/html/paragraph/28` | L85 | 语境核对完成 |
| 264 | 07 | `markdown-rendered/html/paragraph/3` | L16 | 语境核对完成 |
| 265 | 07 | `markdown-rendered/html/paragraph/30` | L89 | 语境核对完成 |
| 266 | 07 | `markdown-rendered/html/paragraph/32` | L93, L172 | 语境核对完成 |
| 267 | 07 | `markdown-rendered/html/paragraph/33` | L94–95 | 语境核对完成 |
| 268 | 07 | `markdown-rendered/html/paragraph/34` | L101 | 语境核对完成 |
| 269 | 07 | `markdown-rendered/html/paragraph/35` | L103 | 语境核对完成 |
| 270 | 07 | `markdown-rendered/html/paragraph/36` | L115–116 | 语境核对完成 |
| 271 | 07 | `markdown-rendered/html/paragraph/38` | L122–123 | 语境核对完成 |
| 272 | 07 | `markdown-rendered/html/paragraph/39` | L136–138 | 语境核对完成 |
| 273 | 07 | `markdown-rendered/html/paragraph/40` | L140 | 语境核对完成 |
| 274 | 07 | `markdown-rendered/html/paragraph/41` | L142 | 语境核对完成 |
| 275 | 07 | `markdown-rendered/html/paragraph/43` | L152 | 语境核对完成 |
| 276 | 07 | `markdown-rendered/html/paragraph/44` | L161–162 | 语境核对完成 |
| 277 | 07 | `markdown-rendered/html/paragraph/45` | L164 | 语境核对完成 |
| 278 | 07 | `markdown-rendered/html/paragraph/47` | L168 | 语境核对完成 |
| 279 | 07 | `markdown-rendered/html/paragraph/49` | L93, L172 | 语境核对完成 |
| 280 | 07 | `markdown-rendered/html/paragraph/51` | L200–201 | 语境核对完成 |
| 281 | 07 | `markdown-rendered/html/paragraph/54` | L213 | 语境核对完成 |
| 282 | 07 | `markdown-rendered/html/paragraph/56` | L217–220 | 语境核对完成 |
| 283 | 07 | `markdown-rendered/html/paragraph/57` | L222–223 | 语境核对完成 |
| 284 | 07 | `markdown-rendered/html/paragraph/58` | L225 | 语境核对完成 |
| 285 | 07 | `markdown-rendered/html/paragraph/58` | L226–227 | 语境核对完成 |
| 286 | 07 | `markdown-rendered/html/paragraph/60` | L231 | 语境核对完成 |
| 287 | 07 | `markdown-rendered/html/paragraph/61` | L253–254 | 语境核对完成 |
| 288 | 07 | `markdown-rendered/html/paragraph/61` | L254–255 | 语境核对完成 |
| 289 | 07 | `markdown-rendered/html/paragraph/63` | L260–261 | 语境核对完成 |
| 290 | 07 | `markdown-rendered/html/paragraph/64` | L263 | 语境核对完成 |
| 291 | 07 | `markdown-rendered/html/paragraph/64` | L263–264 | 语境核对完成 |
| 292 | 07 | `markdown-rendered/html/paragraph/65` | L266 | 语境核对完成 |
| 293 | 07 | `markdown-rendered/html/paragraph/66` | L267 | 语境核对完成 |
| 294 | 07 | `markdown-rendered/html/paragraph/67` | L269 | 语境核对完成 |
| 295 | 07 | `markdown-rendered/html/paragraph/68` | L271 | 语境核对完成 |
| 296 | 07 | `markdown-rendered/html/paragraph/69` | L274 | 语境核对完成 |
| 297 | 07 | `markdown-rendered/html/paragraph/69` | L274–276 | 语境核对完成 |
| 298 | 07 | `markdown-rendered/html/paragraph/71` | L289 | 语境核对完成 |
| 299 | 07 | `markdown-rendered/html/paragraph/73` | L293 | 语境核对完成 |
| 300 | 07 | `markdown-rendered/html/paragraph/74` | L301–302 | 语境核对完成 |
| 301 | 07 | `markdown-rendered/html/paragraph/75` | L304–305 | 语境核对完成 |
| 302 | 07 | `markdown-rendered/html/paragraph/76` | L312–313 | 语境核对完成 |
| 303 | 07 | `markdown-rendered/html/paragraph/76` | L313–317 | 语境核对完成 |
| 304 | 07 | `markdown-rendered/html/paragraph/78` | L338–339 | 语境核对完成 |
| 305 | 07 | `markdown-rendered/html/paragraph/78` | L340–343 | 语境核对完成 |
| 306 | 07 | `markdown-rendered/html/paragraph/79` | L350–353 | 语境核对完成 |
| 307 | 07 | `markdown-rendered/html/paragraph/80` | L355–356 | 语境核对完成 |
| 308 | 07 | `markdown-rendered/html/paragraph/81` | L368 | 语境核对完成 |
| 309 | 07 | `markdown-rendered/html/paragraph/83` | L372 | 语境核对完成 |
| 310 | 07 | `markdown-rendered/html/paragraph/84` | L374–375, L513–514 | 语境核对完成 |
| 311 | 07 | `markdown-rendered/html/paragraph/86` | L379–382 | 语境核对完成 |
| 312 | 07 | `markdown-rendered/html/paragraph/87` | L384 | 语境核对完成 |
| 313 | 07 | `markdown-rendered/html/paragraph/89` | L393–395 | 语境核对完成 |
| 314 | 07 | `markdown-rendered/html/paragraph/90` | L397 | 语境核对完成 |
| 315 | 07 | `markdown-rendered/html/paragraph/90` | L398–399 | 语境核对完成 |
| 316 | 07 | `markdown-rendered/html/paragraph/92` | L403 | 语境核对完成 |
| 317 | 07 | `markdown-rendered/html/paragraph/93` | L420–421 | 语境核对完成 |
| 318 | 07 | `markdown-rendered/html/paragraph/93` | L421 | 语境核对完成 |
| 319 | 07 | `markdown-rendered/html/paragraph/96` | L438–440 | 语境核对完成 |
| 320 | 07 | `markdown-rendered/html/paragraph/97` | L442–443 | 语境核对完成 |
| 321 | 07 | `markdown-rendered/html/paragraph/98` | L446 | 语境核对完成 |
| 322 | 08 | `markdown-rendered/html/heading/48` | L17, L182 | 语境核对完成 |
| 323 | 08 | `markdown-rendered/html/heading/73` | L18, L292 | 语境核对完成 |
| 324 | 08 | `markdown-rendered/html/paragraph/1` | L6 | 语境核对完成 |
| 325 | 08 | `markdown-rendered/html/paragraph/1` | L6–8 | 语境核对完成 |
| 326 | 08 | `markdown-rendered/html/paragraph/100` | L406–407 | 语境核对完成 |
| 327 | 08 | `markdown-rendered/html/paragraph/100` | L408 | 语境核对完成 |
| 328 | 08 | `markdown-rendered/html/paragraph/102` | L172, L276, L322, L412 | 语境核对完成 |
| 329 | 08 | `markdown-rendered/html/paragraph/104` | L424 | 语境核对完成 |
| 330 | 08 | `markdown-rendered/html/paragraph/106` | L428–429 | 语境核对完成 |
| 331 | 08 | `markdown-rendered/html/paragraph/109` | L437–438 | 语境核对完成 |
| 332 | 08 | `markdown-rendered/html/paragraph/11` | L25–26 | 语境核对完成 |
| 333 | 08 | `markdown-rendered/html/paragraph/12` | L27 | 语境核对完成 |
| 334 | 08 | `markdown-rendered/html/paragraph/13` | L28–29 | 语境核对完成 |
| 335 | 08 | `markdown-rendered/html/paragraph/15` | L33 | 语境核对完成 |
| 336 | 08 | `markdown-rendered/html/paragraph/16` | L35 | 语境核对完成 |
| 337 | 08 | `markdown-rendered/html/paragraph/19` | L49–50 | 语境核对完成 |
| 338 | 08 | `markdown-rendered/html/paragraph/2` | L10–11 | 语境核对完成 |
| 339 | 08 | `markdown-rendered/html/paragraph/20` | L52 | 语境核对完成 |
| 340 | 08 | `markdown-rendered/html/paragraph/22` | L61 | 语境核对完成 |
| 341 | 08 | `markdown-rendered/html/paragraph/23` | L68–70 | 语境核对完成 |
| 342 | 08 | `markdown-rendered/html/paragraph/24` | L72 | 语境核对完成 |
| 343 | 08 | `markdown-rendered/html/paragraph/26` | L76–77 | 语境核对完成 |
| 344 | 08 | `markdown-rendered/html/paragraph/27` | L79–80 | 语境核对完成 |
| 345 | 08 | `markdown-rendered/html/paragraph/29` | L84 | 语境核对完成 |
| 346 | 08 | `markdown-rendered/html/paragraph/29` | L84–85 | 语境核对完成 |
| 347 | 08 | `markdown-rendered/html/paragraph/30` | L86–87 | 语境核对完成 |
| 348 | 08 | `markdown-rendered/html/paragraph/31` | L93 | 语境核对完成 |
| 349 | 08 | `markdown-rendered/html/paragraph/32` | L95–96 | 语境核对完成 |
| 350 | 08 | `markdown-rendered/html/paragraph/34` | L120–121 | 语境核对完成 |
| 351 | 08 | `markdown-rendered/html/paragraph/37` | L126–127 | 语境核对完成 |
| 352 | 08 | `markdown-rendered/html/paragraph/40` | L153–154 | 语境核对完成 |
| 353 | 08 | `markdown-rendered/html/paragraph/42` | L157–158 | 语境核对完成 |
| 354 | 08 | `markdown-rendered/html/paragraph/43` | L160 | 语境核对完成 |
| 355 | 08 | `markdown-rendered/html/paragraph/46` | L172, L276, L322, L412 | 语境核对完成 |
| 356 | 08 | `markdown-rendered/html/paragraph/47` | L179–180 | 语境核对完成 |
| 357 | 08 | `markdown-rendered/html/paragraph/49` | L184–186 | 语境核对完成 |
| 358 | 08 | `markdown-rendered/html/paragraph/50` | L188–190 | 语境核对完成 |
| 359 | 08 | `markdown-rendered/html/paragraph/51` | L192–195 | 语境核对完成 |
| 360 | 08 | `markdown-rendered/html/paragraph/52` | L197–199 | 语境核对完成 |
| 361 | 08 | `markdown-rendered/html/paragraph/53` | L201–204 | 语境核对完成 |
| 362 | 08 | `markdown-rendered/html/paragraph/54` | L206–208 | 语境核对完成 |
| 363 | 08 | `markdown-rendered/html/paragraph/54` | L208–209 | 语境核对完成 |
| 364 | 08 | `markdown-rendered/html/paragraph/55` | L211–212 | 语境核对完成 |
| 365 | 08 | `markdown-rendered/html/paragraph/57` | L216–217 | 语境核对完成 |
| 366 | 08 | `markdown-rendered/html/paragraph/59` | L233–234 | 语境核对完成 |
| 367 | 08 | `markdown-rendered/html/paragraph/59` | L234–235 | 语境核对完成 |
| 368 | 08 | `markdown-rendered/html/paragraph/6` | L17, L182 | 语境核对完成 |
| 369 | 08 | `markdown-rendered/html/paragraph/60` | L239–240 | 语境核对完成 |
| 370 | 08 | `markdown-rendered/html/paragraph/60` | L240–241 | 语境核对完成 |
| 371 | 08 | `markdown-rendered/html/paragraph/60` | L242–243 | 语境核对完成 |
| 372 | 08 | `markdown-rendered/html/paragraph/61` | L244–245 | 语境核对完成 |
| 373 | 08 | `markdown-rendered/html/paragraph/61` | L245–247 | 语境核对完成 |
| 374 | 08 | `markdown-rendered/html/paragraph/62` | L249–250 | 语境核对完成 |
| 375 | 08 | `markdown-rendered/html/paragraph/62` | L250–251 | 语境核对完成 |
| 376 | 08 | `markdown-rendered/html/paragraph/62` | L251–252 | 语境核对完成 |
| 377 | 08 | `markdown-rendered/html/paragraph/63` | L254, L308, L393 | 语境核对完成 |
| 378 | 08 | `markdown-rendered/html/paragraph/65` | L264–265 | 语境核对完成 |
| 379 | 08 | `markdown-rendered/html/paragraph/66` | L266–268 | 语境核对完成 |
| 380 | 08 | `markdown-rendered/html/paragraph/67` | L270–271 | 语境核对完成 |
| 381 | 08 | `markdown-rendered/html/paragraph/7` | L18, L292 | 语境核对完成 |
| 382 | 08 | `markdown-rendered/html/paragraph/70` | L172, L276, L322, L412 | 语境核对完成 |
| 383 | 08 | `markdown-rendered/html/paragraph/71` | L284–285 | 语境核对完成 |
| 384 | 08 | `markdown-rendered/html/paragraph/72` | L287–290 | 语境核对完成 |
| 385 | 08 | `markdown-rendered/html/paragraph/74` | L294–296 | 语境核对完成 |
| 386 | 08 | `markdown-rendered/html/paragraph/75` | L298 | 语境核对完成 |
| 387 | 08 | `markdown-rendered/html/paragraph/75` | L298–300 | 语境核对完成 |
| 388 | 08 | `markdown-rendered/html/paragraph/76` | L302–304 | 语境核对完成 |
| 389 | 08 | `markdown-rendered/html/paragraph/78` | L254, L308, L393 | 语境核对完成 |
| 390 | 08 | `markdown-rendered/html/paragraph/80` | L318 | 语境核对完成 |
| 391 | 08 | `markdown-rendered/html/paragraph/82` | L172, L276, L322, L412 | 语境核对完成 |
| 392 | 08 | `markdown-rendered/html/paragraph/83` | L331–332 | 语境核对完成 |
| 393 | 08 | `markdown-rendered/html/paragraph/85` | L336–339 | 语境核对完成 |
| 394 | 08 | `markdown-rendered/html/paragraph/86` | L341–344 | 语境核对完成 |
| 395 | 08 | `markdown-rendered/html/paragraph/87` | L347–348 | 语境核对完成 |
| 396 | 08 | `markdown-rendered/html/paragraph/89` | L352–353 | 语境核对完成 |
| 397 | 08 | `markdown-rendered/html/paragraph/91` | L363 | 语境核对完成 |
| 398 | 08 | `markdown-rendered/html/paragraph/93` | L366–368 | 语境核对完成 |
| 399 | 08 | `markdown-rendered/html/paragraph/94` | L371 | 语境核对完成 |
| 400 | 08 | `markdown-rendered/html/paragraph/96` | L388–391 | 语境核对完成 |
| 401 | 08 | `markdown-rendered/html/paragraph/97` | L254, L308, L393 | 语境核对完成 |
| 402 | 08 | `markdown-rendered/html/paragraph/99` | L403–404 | 语境核对完成 |
| 403 | 09 | `html/paragraph/1` | L7 | 语境核对完成 |
| 404 | 09 | `html/paragraph/10` | L35–36 | 语境核对完成 |
| 405 | 09 | `html/paragraph/10` | L36–37 | 语境核对完成 |
| 406 | 09 | `html/paragraph/11` | L40–41 | 语境核对完成 |
| 407 | 09 | `html/paragraph/16` | L57 | 语境核对完成 |
| 408 | 09 | `html/paragraph/22` | L96–98 | 语境核对完成 |
| 409 | 09 | `html/paragraph/22` | L98 | 语境核对完成 |
| 410 | 09 | `html/paragraph/22` | L99–100 | 语境核对完成 |
| 411 | 09 | `html/paragraph/23` | L104 | 语境核对完成 |
| 412 | 09 | `html/paragraph/23` | L106–108 | 语境核对完成 |
| 413 | 09 | `html/paragraph/24` | L109–111 | 语境核对完成 |
| 414 | 09 | `html/paragraph/24` | L111–113 | 语境核对完成 |
| 415 | 09 | `html/paragraph/24` | L113–116 | 语境核对完成 |
| 416 | 09 | `html/paragraph/25` | L119 | 语境核对完成 |
| 417 | 09 | `html/paragraph/29` | L154–155 | 语境核对完成 |
| 418 | 09 | `html/paragraph/30` | L159–163 | 语境核对完成 |
| 419 | 09 | `html/paragraph/31` | L166–167 | 语境核对完成 |
| 420 | 09 | `html/paragraph/31` | L167–168 | 语境核对完成 |
| 421 | 09 | `html/paragraph/33` | L186 | 语境核对完成 |
| 422 | 09 | `html/paragraph/33` | L187 | 语境核对完成 |
| 423 | 09 | `html/paragraph/35` | L200–202 | 语境核对完成 |
| 424 | 09 | `html/paragraph/36` | L207–208 | 语境核对完成 |
| 425 | 09 | `html/paragraph/38` | L218 | 语境核对完成 |
| 426 | 09 | `html/paragraph/38` | L218–219 | 语境核对完成 |
| 427 | 09 | `html/paragraph/39` | L222–223 | 语境核对完成 |
| 428 | 09 | `html/paragraph/40` | L227 | 语境核对完成 |
| 429 | 09 | `html/paragraph/41` | L233–235 | 语境核对完成 |
| 430 | 09 | `html/paragraph/41` | L235–237 | 语境核对完成 |
| 431 | 09 | `html/paragraph/43` | L246–247 | 语境核对完成 |
| 432 | 09 | `html/paragraph/45` | L267 | 语境核对完成 |
| 433 | 09 | `html/paragraph/45` | L268–269 | 语境核对完成 |
| 434 | 09 | `html/paragraph/46` | L281 | 语境核对完成 |
| 435 | 09 | `html/paragraph/48` | L296–297 | 语境核对完成 |
| 436 | 09 | `html/paragraph/5` | L16–17 | 语境核对完成 |
| 437 | 09 | `html/paragraph/50` | L305–307 | 语境核对完成 |
| 438 | 09 | `html/paragraph/9` | L31–32 | 语境核对完成 |
| 439 | 10 | `markdown-rendered/html/heading/9` | L20 | 语境核对完成 |
| 440 | 10 | `markdown-rendered/html/paragraph/11` | L24 | 语境核对完成 |
| 441 | 10 | `markdown-rendered/html/paragraph/11` | L24 | 语境核对完成 |
| 442 | 10 | `markdown-rendered/html/paragraph/11` | L24 | 语境核对完成 |
| 443 | 10 | `markdown-rendered/html/paragraph/12` | L32 | 语境核对完成 |
| 444 | 10 | `markdown-rendered/html/paragraph/16` | L76 | 语境核对完成 |
| 445 | 10 | `markdown-rendered/html/paragraph/17` | L90 | 语境核对完成 |
| 446 | 10 | `markdown-rendered/html/paragraph/18` | L92 | 语境核对完成 |
| 447 | 10 | `markdown-rendered/html/paragraph/18` | L92 | 语境核对完成 |
| 448 | 10 | `markdown-rendered/html/paragraph/19` | L100 | 语境核对完成 |
| 449 | 10 | `markdown-rendered/html/paragraph/2` | L8 | 语境核对完成 |
| 450 | 10 | `markdown-rendered/html/paragraph/20` | L102 | 语境核对完成 |
| 451 | 10 | `markdown-rendered/html/paragraph/22` | L113 | 语境核对完成 |
| 452 | 10 | `markdown-rendered/html/paragraph/22` | L113 | 语境核对完成 |
| 453 | 10 | `markdown-rendered/html/paragraph/23` | L114 | 语境核对完成 |
| 454 | 10 | `markdown-rendered/html/paragraph/24` | L115 | 语境核对完成 |
| 455 | 10 | `markdown-rendered/html/paragraph/24` | L115 | 语境核对完成 |
| 456 | 10 | `markdown-rendered/html/paragraph/3` | L10 | 语境核对完成 |
| 457 | 10 | `markdown-rendered/html/paragraph/5` | L14 | 语境核对完成 |
| 458 | 10 | `markdown-rendered/html/paragraph/6` | L15 | 语境核对完成 |
| 459 | 10 | `markdown-rendered/html/paragraph/8` | L17 | 语境核对完成 |
| 460 | 10 | `markdown-rendered/html/paragraph/8` | L17 | 语境核对完成 |
| 461 | 10 | `metadata/metadata/title@18` | L2 | 语境核对完成 |
| 462 | 11 | `markdown-rendered/html/paragraph/1` | L7–8 | 语境核对完成 |
| 463 | 11 | `markdown-rendered/html/paragraph/1` | L8–10 | 语境核对完成 |
| 464 | 11 | `markdown-rendered/html/paragraph/14` | L38 | U07 见证据 |
| 465 | 11 | `markdown-rendered/html/paragraph/15` | L41 | 语境核对完成 |
| 466 | 11 | `markdown-rendered/html/paragraph/16` | L49–50 | 语境核对完成 |
| 467 | 11 | `markdown-rendered/html/paragraph/17` | L76–78 | 语境核对完成 |
| 468 | 11 | `markdown-rendered/html/paragraph/18` | L80–81 | U07 见证据 |
| 469 | 11 | `markdown-rendered/html/paragraph/2` | L12–13 | 语境核对完成 |
| 470 | 11 | `markdown-rendered/html/paragraph/2` | L13–15 | 语境核对完成 |
| 471 | 11 | `markdown-rendered/html/paragraph/21` | L97 | U07 见证据 |
| 472 | 11 | `markdown-rendered/html/paragraph/3` | L17–19 | 语境核对完成 |
| 473 | 11 | `markdown-rendered/html/paragraph/3` | L20 | 语境核对完成 |
| 474 | 11 | `markdown-rendered/html/paragraph/31` | L192 | 语境核对完成 |
| 475 | 11 | `markdown-rendered/html/paragraph/31` | L193 | 语境核对完成 |
| 476 | 11 | `markdown-rendered/html/paragraph/33` | L201–203 | 语境核对完成 |
| 477 | 11 | `markdown-rendered/html/paragraph/34` | L205 | 语境核对完成 |
| 478 | 11 | `markdown-rendered/html/paragraph/37` | L211–213 | 语境核对完成 |
| 479 | 11 | `markdown-rendered/html/paragraph/38` | L216–218 | 语境核对完成 |
| 480 | 11 | `markdown-rendered/html/paragraph/39` | L220–221 | 语境核对完成 |
| 481 | 11 | `markdown-rendered/html/paragraph/42` | L226–227 | 语境核对完成 |
| 482 | 11 | `markdown-rendered/html/paragraph/43` | L228–230 | 语境核对完成 |
| 483 | 11 | `markdown-rendered/html/paragraph/44` | L232 | 语境核对完成 |
| 484 | 11 | `markdown-rendered/html/paragraph/44` | L232–233 | 语境核对完成 |
| 485 | 11 | `markdown-rendered/html/paragraph/45` | L236 | 语境核对完成 |
| 486 | 11 | `markdown-rendered/html/paragraph/45` | L236 | 语境核对完成 |
| 487 | 11 | `markdown-rendered/html/paragraph/45` | L236–237 | 语境核对完成 |
| 488 | 11 | `markdown-rendered/html/paragraph/5` | L24–25 | 语境核对完成 |
| 489 | 11 | `markdown-rendered/html/paragraph/50` | L255 | 语境核对完成 |
| 490 | 11 | `markdown-rendered/html/paragraph/53` | L275 | U07 见证据 |
| 491 | 11 | `markdown-rendered/html/paragraph/54` | L277–278 | 语境核对完成 |
| 492 | 11 | `markdown-rendered/html/paragraph/6` | L26 | 语境核对完成 |
| 493 | 11 | `markdown-rendered/html/paragraph/7` | L27 | 语境核对完成 |
| 494 | 11 | `markdown-rendered/html/paragraph/8` | L29 | 语境核对完成 |
| 495 | 11 | `metadata/metadata/title@18` | L2 | 语境核对完成 |
| 496 | 12 | `html/paragraph/1` | L7–10 | 语境核对完成 |
| 497 | 12 | `html/paragraph/10` | L116–117 | 语境核对完成 |
| 498 | 12 | `html/paragraph/10` | L118–120 | 语境核对完成 |
| 499 | 12 | `html/paragraph/10` | L120–123 | 语境核对完成 |
| 500 | 12 | `html/paragraph/11` | L129–130 | 语境核对完成 |
| 501 | 12 | `html/paragraph/12` | L34, L133 | 语境核对完成 |
| 502 | 12 | `html/paragraph/14` | L173–174 | 语境核对完成 |
| 503 | 12 | `html/paragraph/16` | L184 | 语境核对完成 |
| 504 | 12 | `html/paragraph/17` | L188–189 | 语境核对完成 |
| 505 | 12 | `html/paragraph/18` | L201–204 | 语境核对完成 |
| 506 | 12 | `html/paragraph/19` | L209 | 语境核对完成 |
| 507 | 12 | `html/paragraph/2` | L15–16 | 语境核对完成 |
| 508 | 12 | `html/paragraph/3` | L20–22 | 语境核对完成 |
| 509 | 12 | `html/paragraph/3` | L23 | 语境核对完成 |
| 510 | 12 | `html/paragraph/4` | L27–29 | U08 见证据 |
| 511 | 12 | `html/paragraph/5` | L34, L133 | 语境核对完成 |
| 512 | 12 | `html/paragraph/7` | L96–98 | U08 见证据 |
| 513 | 12 | `html/paragraph/7` | L98–99 | U08 见证据 |
| 514 | 12 | `html/paragraph/8` | L103–104 | 语境核对完成 |
| 515 | 12 | `html/paragraph/9` | L107–108 | 语境核对完成 |
| 516 | 12 | `html/paragraph/9` | L111–112 | 语境核对完成 |
| 517 | 13 | `html/paragraph/1` | L7–9 | 语境核对完成 |
| 518 | 13 | `html/paragraph/10` | L83 | 语境核对完成 |
| 519 | 13 | `html/paragraph/13` | L128–130 | 语境核对完成 |
| 520 | 13 | `html/paragraph/15` | L137–138 | 语境核对完成 |
| 521 | 13 | `html/paragraph/16` | L141–142 | 语境核对完成 |
| 522 | 13 | `html/paragraph/17` | L145 | 语境核对完成 |
| 523 | 13 | `html/paragraph/17` | L145–146 | 语境核对完成 |
| 524 | 13 | `html/paragraph/17` | L149–151 | 语境核对完成 |
| 525 | 13 | `html/paragraph/19` | L161 | 语境核对完成 |
| 526 | 13 | `html/paragraph/2` | L13–14 | 语境核对完成 |
| 527 | 13 | `html/paragraph/20` | L174–175 | 语境核对完成 |
| 528 | 13 | `html/paragraph/22` | L184–187 | 语境核对完成 |
| 529 | 13 | `html/paragraph/4` | L22–24 | 语境核对完成 |
| 530 | 13 | `html/paragraph/6` | L55 | 语境核对完成 |
| 531 | 13 | `html/paragraph/6` | L56–57 | 语境核对完成 |
| 532 | 13 | `html/paragraph/6` | L57–59 | 语境核对完成 |
| 533 | 13 | `html/paragraph/8` | L69–71 | 语境核对完成 |
| 534 | 13 | `html/paragraph/9` | L75–77 | 语境核对完成 |
| 535 | 14 | `html/paragraph/1` | L6 | 语境核对完成 |
| 536 | 14 | `html/paragraph/1` | L6 | 语境核对完成 |
| 537 | 14 | `html/paragraph/10` | L41 | 语境核对完成 |
| 538 | 14 | `html/paragraph/10` | L42 | 语境核对完成 |
| 539 | 14 | `html/paragraph/14` | L59 | 语境核对完成 |
| 540 | 14 | `html/paragraph/16` | L68 | 语境核对完成 |
| 541 | 14 | `html/paragraph/18` | L78–80 | 语境核对完成 |
| 542 | 14 | `html/paragraph/20` | L89–90 | 语境核对完成 |
| 543 | 14 | `html/paragraph/22` | L98–99 | 语境核对完成 |
| 544 | 14 | `html/paragraph/23` | L105 | 语境核对完成 |
| 545 | 14 | `html/paragraph/24` | L108–109 | 语境核对完成 |
| 546 | 14 | `html/paragraph/26` | L117–118 | 语境核对完成 |
| 547 | 14 | `html/paragraph/8` | L32–33 | 语境核对完成 |
| 548 | 15 | `markdown-rendered/html/paragraph/1` | L6–8 | 语境核对完成 |
| 549 | 15 | `markdown-rendered/html/paragraph/1` | L8–10 | 语境核对完成 |
| 550 | 15 | `markdown-rendered/html/paragraph/1` | L11 | 语境核对完成 |
| 551 | 15 | `markdown-rendered/html/paragraph/10` | L56 | 语境核对完成 |
| 552 | 15 | `markdown-rendered/html/paragraph/11` | L58–59 | 语境核对完成 |
| 553 | 15 | `markdown-rendered/html/paragraph/11` | L59 | 语境核对完成 |
| 554 | 15 | `markdown-rendered/html/paragraph/12` | L63 | 语境核对完成 |
| 555 | 15 | `markdown-rendered/html/paragraph/15` | L69–71 | 语境核对完成 |
| 556 | 15 | `markdown-rendered/html/paragraph/18` | L81 | 语境核对完成 |
| 557 | 15 | `markdown-rendered/html/paragraph/2` | L13–14 | 语境核对完成 |
| 558 | 15 | `markdown-rendered/html/paragraph/21` | L106–107 | 语境核对完成 |
| 559 | 15 | `markdown-rendered/html/paragraph/21` | L108–109 | 语境核对完成 |
| 560 | 15 | `markdown-rendered/html/paragraph/25` | L124–125 | 语境核对完成 |
| 561 | 15 | `markdown-rendered/html/paragraph/25` | L127–128 | 语境核对完成 |
| 562 | 15 | `markdown-rendered/html/paragraph/25` | L128–130 | 语境核对完成 |
| 563 | 15 | `markdown-rendered/html/paragraph/26` | L132 | 语境核对完成 |
| 564 | 15 | `markdown-rendered/html/paragraph/28` | L137–138 | 语境核对完成 |
| 565 | 15 | `markdown-rendered/html/paragraph/28` | L138 | 语境核对完成 |
| 566 | 15 | `markdown-rendered/html/paragraph/30` | L147 | 语境核对完成 |
| 567 | 15 | `markdown-rendered/html/paragraph/31` | L152 | 语境核对完成 |
| 568 | 15 | `markdown-rendered/html/paragraph/32` | L167–168 | 语境核对完成 |
| 569 | 15 | `markdown-rendered/html/paragraph/39` | L187 | 语境核对完成 |
| 570 | 15 | `markdown-rendered/html/paragraph/40` | L194–195 | 语境核对完成 |
| 571 | 15 | `markdown-rendered/html/paragraph/41` | L208 | 语境核对完成 |
| 572 | 15 | `markdown-rendered/html/paragraph/42` | L214–215 | 语境核对完成 |
| 573 | 15 | `markdown-rendered/html/paragraph/43` | L235 | 语境核对完成 |
| 574 | 15 | `markdown-rendered/html/paragraph/43` | L235 | 语境核对完成 |
| 575 | 15 | `markdown-rendered/html/paragraph/45` | L239 | 语境核对完成 |
| 576 | 15 | `markdown-rendered/html/paragraph/46` | L252–254 | B02 见证据 |
| 577 | 15 | `markdown-rendered/html/paragraph/46` | L254–255 | 语境核对完成 |
| 578 | 15 | `markdown-rendered/html/paragraph/46` | L257–258 | 语境核对完成 |
| 579 | 15 | `markdown-rendered/html/paragraph/46` | L258–259 | 语境核对完成 |
| 580 | 15 | `markdown-rendered/html/paragraph/49` | L273–275 | 语境核对完成 |
| 581 | 15 | `markdown-rendered/html/paragraph/50` | L285–286 | 语境核对完成 |
| 582 | 15 | `markdown-rendered/html/paragraph/50` | L287–288 | 语境核对完成 |
| 583 | 15 | `markdown-rendered/html/paragraph/50` | L288–290 | 语境核对完成 |
| 584 | 15 | `markdown-rendered/html/paragraph/52` | L295 | B02 见证据 |
| 585 | 15 | `markdown-rendered/html/paragraph/53` | L302 | 语境核对完成 |
| 586 | 15 | `markdown-rendered/html/paragraph/56` | L312 | U09 见证据 |
| 587 | 15 | `markdown-rendered/html/paragraph/57` | L323 | U09 见证据 |
| 588 | 15 | `markdown-rendered/html/paragraph/59` | L338 | U09 见证据 |
| 589 | 15 | `markdown-rendered/html/paragraph/61` | L366 | U09 见证据 |
| 590 | 15 | `markdown-rendered/html/paragraph/63` | L370 | 语境核对完成 |
| 591 | 15 | `markdown-rendered/html/paragraph/7` | L42 | 语境核对完成 |
| 592 | 15 | `markdown-rendered/html/paragraph/9` | L54 | 语境核对完成 |
| 593 | 16 | `html/paragraph/1` | L8–9 | 语境核对完成 |
| 594 | 16 | `html/paragraph/2` | L13–14 | 语境核对完成 |
| 595 | 16 | `html/paragraph/3` | L18–21 | 语境核对完成 |
| 596 | 17 | `html/paragraph/1` | L7–8 | 语境核对完成 |
| 597 | 17 | `html/paragraph/10` | L95–96 | 语境核对完成 |
| 598 | 17 | `html/paragraph/11` | L99 | 语境核对完成 |
| 599 | 17 | `html/paragraph/12` | L31, L105 | 语境核对完成 |
| 600 | 17 | `html/paragraph/13` | L107–108 | 语境核对完成 |
| 601 | 17 | `html/paragraph/14` | L141 | 语境核对完成 |
| 602 | 17 | `html/paragraph/14` | L141–142 | 语境核对完成 |
| 603 | 17 | `html/paragraph/15` | L158 | 语境核对完成 |
| 604 | 17 | `html/paragraph/16` | L163–166 | 语境核对完成 |
| 605 | 17 | `html/paragraph/2` | L12–13 | 语境核对完成 |
| 606 | 17 | `html/paragraph/3` | L17–18 | U02 见证据 |
| 607 | 17 | `html/paragraph/4` | L23–25 | 语境核对完成 |
| 608 | 17 | `html/paragraph/5` | L31, L105 | 语境核对完成 |
| 609 | 17 | `html/paragraph/7` | L75–76 | 语境核对完成 |
| 610 | 17 | `html/paragraph/7` | L77–79 | 语境核对完成 |
| 611 | 17 | `html/paragraph/8` | L82–84 | U02 见证据 |
| 612 | 17 | `html/paragraph/8` | L84–85 | U02 见证据 |
| 613 | 17 | `html/paragraph/9` | L90–92 | 语境核对完成 |
| 614 | 18 | `markdown-rendered/html/heading/108` | L28, L469 | 语境核对完成 |
| 615 | 18 | `markdown-rendered/html/heading/84` | L27, L325 | 语境核对完成 |
| 616 | 18 | `markdown-rendered/html/paragraph/1` | L6 | 语境核对完成 |
| 617 | 18 | `markdown-rendered/html/paragraph/10` | L27, L325 | 语境核对完成 |
| 618 | 18 | `markdown-rendered/html/paragraph/101` | L393, L544 | 语境核对完成 |
| 619 | 18 | `markdown-rendered/html/paragraph/102` | L280, L394, L545 | 语境核对完成 |
| 620 | 18 | `markdown-rendered/html/paragraph/103` | L290–291, L400–401, L552–553 | 语境核对完成 |
| 621 | 18 | `markdown-rendered/html/paragraph/105` | L427–428 | 语境核对完成 |
| 622 | 18 | `markdown-rendered/html/paragraph/107` | L467 | 语境核对完成 |
| 623 | 18 | `markdown-rendered/html/paragraph/11` | L28, L469 | 语境核对完成 |
| 624 | 18 | `markdown-rendered/html/paragraph/114` | L481–482 | 语境核对完成 |
| 625 | 18 | `markdown-rendered/html/paragraph/115` | L484–485 | 语境核对完成 |
| 626 | 18 | `markdown-rendered/html/paragraph/117` | L508–510 | 语境核对完成 |
| 627 | 18 | `markdown-rendered/html/paragraph/118` | L511 | 语境核对完成 |
| 628 | 18 | `markdown-rendered/html/paragraph/118` | L513 | 语境核对完成 |
| 629 | 18 | `markdown-rendered/html/paragraph/119` | L516–517 | 语境核对完成 |
| 630 | 18 | `markdown-rendered/html/paragraph/121` | L522 | 语境核对完成 |
| 631 | 18 | `markdown-rendered/html/paragraph/123` | L538–540 | 语境核对完成 |
| 632 | 18 | `markdown-rendered/html/paragraph/125` | L393, L544 | 语境核对完成 |
| 633 | 18 | `markdown-rendered/html/paragraph/126` | L280, L394, L545 | 语境核对完成 |
| 634 | 18 | `markdown-rendered/html/paragraph/127` | L290–291, L400–401, L552–553 | 语境核对完成 |
| 635 | 18 | `markdown-rendered/html/paragraph/128` | L559–560 | 语境核对完成 |
| 636 | 18 | `markdown-rendered/html/paragraph/13` | L32–33 | 语境核对完成 |
| 637 | 18 | `markdown-rendered/html/paragraph/130` | L573–574 | 语境核对完成 |
| 638 | 18 | `markdown-rendered/html/paragraph/132` | L578–579 | 语境核对完成 |
| 639 | 18 | `markdown-rendered/html/paragraph/133` | L581–582 | 语境核对完成 |
| 640 | 18 | `markdown-rendered/html/paragraph/134` | L583–584 | 语境核对完成 |
| 641 | 18 | `markdown-rendered/html/paragraph/136` | L588 | 语境核对完成 |
| 642 | 18 | `markdown-rendered/html/paragraph/15` | L40–41 | 语境核对完成 |
| 643 | 18 | `markdown-rendered/html/paragraph/16` | L42 | 语境核对完成 |
| 644 | 18 | `markdown-rendered/html/paragraph/17` | L43–44 | 语境核对完成 |
| 645 | 18 | `markdown-rendered/html/paragraph/18` | L45–48 | 语境核对完成 |
| 646 | 18 | `markdown-rendered/html/paragraph/2` | L9 | 语境核对完成 |
| 647 | 18 | `markdown-rendered/html/paragraph/2` | L10 | 语境核对完成 |
| 648 | 18 | `markdown-rendered/html/paragraph/20` | L52–54 | 语境核对完成 |
| 649 | 18 | `markdown-rendered/html/paragraph/21` | L56 | 语境核对完成 |
| 650 | 18 | `markdown-rendered/html/paragraph/21` | L57 | 语境核对完成 |
| 651 | 18 | `markdown-rendered/html/paragraph/22` | L59 | 语境核对完成 |
| 652 | 18 | `markdown-rendered/html/paragraph/24` | L62 | 语境核对完成 |
| 653 | 18 | `markdown-rendered/html/paragraph/25` | L63 | 语境核对完成 |
| 654 | 18 | `markdown-rendered/html/paragraph/28` | L68 | 语境核对完成 |
| 655 | 18 | `markdown-rendered/html/paragraph/3` | L14–16 | 语境核对完成 |
| 656 | 18 | `markdown-rendered/html/paragraph/30` | L72 | 语境核对完成 |
| 657 | 18 | `markdown-rendered/html/paragraph/31` | L74 | 语境核对完成 |
| 658 | 18 | `markdown-rendered/html/paragraph/34` | L88–89 | 语境核对完成 |
| 659 | 18 | `markdown-rendered/html/paragraph/35` | L96 | 语境核对完成 |
| 660 | 18 | `markdown-rendered/html/paragraph/36` | L98–99 | 语境核对完成 |
| 661 | 18 | `markdown-rendered/html/paragraph/37` | L106–108 | 语境核对完成 |
| 662 | 18 | `markdown-rendered/html/paragraph/38` | L110 | 语境核对完成 |
| 663 | 18 | `markdown-rendered/html/paragraph/4` | L18 | 语境核对完成 |
| 664 | 18 | `markdown-rendered/html/paragraph/4` | L18–19 | 语境核对完成 |
| 665 | 18 | `markdown-rendered/html/paragraph/40` | L114–115 | 语境核对完成 |
| 666 | 18 | `markdown-rendered/html/paragraph/41` | L117–118 | 语境核对完成 |
| 667 | 18 | `markdown-rendered/html/paragraph/43` | L122 | 语境核对完成 |
| 668 | 18 | `markdown-rendered/html/paragraph/43` | L122–123 | 语境核对完成 |
| 669 | 18 | `markdown-rendered/html/paragraph/44` | L124 | 语境核对完成 |
| 670 | 18 | `markdown-rendered/html/paragraph/45` | L130 | 语境核对完成 |
| 671 | 18 | `markdown-rendered/html/paragraph/46` | L132 | 语境核对完成 |
| 672 | 18 | `markdown-rendered/html/paragraph/46` | L133 | 语境核对完成 |
| 673 | 18 | `markdown-rendered/html/paragraph/47` | L135–136 | 语境核对完成 |
| 674 | 18 | `markdown-rendered/html/paragraph/47` | L137 | 语境核对完成 |
| 675 | 18 | `markdown-rendered/html/paragraph/48` | L150 | 语境核对完成 |
| 676 | 18 | `markdown-rendered/html/paragraph/48` | L151 | 语境核对完成 |
| 677 | 18 | `markdown-rendered/html/paragraph/49` | L162 | 语境核对完成 |
| 678 | 18 | `markdown-rendered/html/paragraph/51` | L166–167 | 语境核对完成 |
| 679 | 18 | `markdown-rendered/html/paragraph/52` | L169, L330 | 语境核对完成 |
| 680 | 18 | `markdown-rendered/html/paragraph/54` | L172 | 语境核对完成 |
| 681 | 18 | `markdown-rendered/html/paragraph/55` | L174–175 | 语境核对完成 |
| 682 | 18 | `markdown-rendered/html/paragraph/57` | L179–180 | 语境核对完成 |
| 683 | 18 | `markdown-rendered/html/paragraph/60` | L196–197 | U10 见证据 |
| 684 | 18 | `markdown-rendered/html/paragraph/61` | L199–200 | U10 见证据 |
| 685 | 18 | `markdown-rendered/html/paragraph/61` | L200–201 | U10 见证据 |
| 686 | 18 | `markdown-rendered/html/paragraph/63` | L207–208 | 语境核对完成 |
| 687 | 18 | `markdown-rendered/html/paragraph/64` | L213–214 | 语境核对完成 |
| 688 | 18 | `markdown-rendered/html/paragraph/65` | L216–217 | 语境核对完成 |
| 689 | 18 | `markdown-rendered/html/paragraph/70` | L239 | U10 见证据 |
| 690 | 18 | `markdown-rendered/html/paragraph/70` | L239–241 | U10 见证据 |
| 691 | 18 | `markdown-rendered/html/paragraph/72` | L246–247 | 语境核对完成 |
| 692 | 18 | `markdown-rendered/html/paragraph/73` | L249 | 语境核对完成 |
| 693 | 18 | `markdown-rendered/html/paragraph/76` | L265 | 语境核对完成 |
| 694 | 18 | `markdown-rendered/html/paragraph/77` | L268–270 | 语境核对完成 |
| 695 | 18 | `markdown-rendered/html/paragraph/78` | L277 | 语境核对完成 |
| 696 | 18 | `markdown-rendered/html/paragraph/79` | L280, L394, L545 | 语境核对完成 |
| 697 | 18 | `markdown-rendered/html/paragraph/79` | L280–281 | 语境核对完成 |
| 698 | 18 | `markdown-rendered/html/paragraph/80` | L287 | 语境核对完成 |
| 699 | 18 | `markdown-rendered/html/paragraph/81` | L290–291, L400–401, L552–553 | 语境核对完成 |
| 700 | 18 | `markdown-rendered/html/paragraph/82` | L297 | 语境核对完成 |
| 701 | 18 | `markdown-rendered/html/paragraph/83` | L322–323 | 语境核对完成 |
| 702 | 18 | `markdown-rendered/html/paragraph/85` | L327–328 | 语境核对完成 |
| 703 | 18 | `markdown-rendered/html/paragraph/86` | L169, L330 | 语境核对完成 |
| 704 | 18 | `markdown-rendered/html/paragraph/87` | L332 | 语境核对完成 |
| 705 | 18 | `markdown-rendered/html/paragraph/90` | L337 | 语境核对完成 |
| 706 | 18 | `markdown-rendered/html/paragraph/91` | L339–340 | 语境核对完成 |
| 707 | 18 | `markdown-rendered/html/paragraph/91` | L340–341 | 语境核对完成 |
| 708 | 18 | `markdown-rendered/html/paragraph/99` | L387 | 语境核对完成 |
| 709 | 18 | `markdown-rendered/html/paragraph/99` | L387–389 | 语境核对完成 |
| 710 | 19 | `markdown-rendered/html/paragraph/1` | L6 | 语境核对完成 |
| 711 | 19 | `markdown-rendered/html/paragraph/1` | L7 | 语境核对完成 |
| 712 | 19 | `markdown-rendered/html/paragraph/1` | L7–9 | 语境核对完成 |
| 713 | 19 | `markdown-rendered/html/paragraph/10` | L31 | 语境核对完成 |
| 714 | 19 | `markdown-rendered/html/paragraph/13` | L45–46 | 语境核对完成 |
| 715 | 19 | `markdown-rendered/html/paragraph/14` | L48 | 语境核对完成 |
| 716 | 19 | `markdown-rendered/html/paragraph/19` | L74 | 语境核对完成 |
| 717 | 19 | `markdown-rendered/html/paragraph/2` | L11–13 | 语境核对完成 |
| 718 | 19 | `markdown-rendered/html/paragraph/22` | L99 | 语境核对完成 |
| 719 | 19 | `markdown-rendered/html/paragraph/25` | L109–110 | 语境核对完成 |
| 720 | 19 | `markdown-rendered/html/paragraph/28` | L123–124 | U11 见证据 |
| 721 | 19 | `markdown-rendered/html/paragraph/29` | L128 | U11 见证据 |
| 722 | 19 | `markdown-rendered/html/paragraph/33` | L141–142 | 语境核对完成 |
| 723 | 19 | `markdown-rendered/html/paragraph/33` | L142–143 | 语境核对完成 |
| 724 | 19 | `markdown-rendered/html/paragraph/33` | L143–144 | 语境核对完成 |
| 725 | 19 | `markdown-rendered/html/paragraph/34` | L146 | 语境核对完成 |
| 726 | 19 | `markdown-rendered/html/paragraph/34` | L146–147 | 语境核对完成 |
| 727 | 19 | `markdown-rendered/html/paragraph/34` | L147–148 | 语境核对完成 |
| 728 | 19 | `markdown-rendered/html/paragraph/36` | L152 | 语境核对完成 |
| 729 | 19 | `markdown-rendered/html/paragraph/36` | L152–153 | 语境核对完成 |
| 730 | 19 | `markdown-rendered/html/paragraph/40` | L169 | 语境核对完成 |
| 731 | 19 | `markdown-rendered/html/paragraph/43` | L191 | 语境核对完成 |
| 732 | 19 | `markdown-rendered/html/paragraph/43` | L191–193 | 语境核对完成 |
| 733 | 19 | `markdown-rendered/html/paragraph/45` | L197 | 语境核对完成 |
| 734 | 19 | `markdown-rendered/html/paragraph/47` | L213 | 语境核对完成 |
| 735 | 19 | `markdown-rendered/html/paragraph/5` | L21–22 | 语境核对完成 |
| 736 | 19 | `markdown-rendered/html/paragraph/51` | L240–241 | 语境核对完成 |
| 737 | 19 | `markdown-rendered/html/paragraph/53` | L248–249 | 语境核对完成 |
| 738 | 19 | `markdown-rendered/html/paragraph/55` | L253 | 语境核对完成 |
| 739 | 19 | `markdown-rendered/html/paragraph/55` | L254–257 | 语境核对完成 |
| 740 | 19 | `markdown-rendered/html/paragraph/56` | L265 | 语境核对完成 |
| 741 | 19 | `markdown-rendered/html/paragraph/58` | L269 | 语境核对完成 |
| 742 | 19 | `markdown-rendered/html/paragraph/59` | L273 | 语境核对完成 |
| 743 | 19 | `markdown-rendered/html/paragraph/6` | L23 | 语境核对完成 |
| 744 | 19 | `markdown-rendered/html/paragraph/61` | L276 | 语境核对完成 |
| 745 | 19 | `markdown-rendered/html/paragraph/62` | L278–279 | 语境核对完成 |
| 746 | 19 | `markdown-rendered/html/paragraph/7` | L24–25 | 语境核对完成 |
| 747 | 19 | `markdown-rendered/html/paragraph/9` | L29 | 语境核对完成 |
| 748 | 20 | `markdown-rendered/html/paragraph/1` | L5 | 语境核对完成 |
| 749 | 20 | `markdown-rendered/html/paragraph/1` | L7–8 | 语境核对完成 |
| 750 | 20 | `markdown-rendered/html/paragraph/1` | L8 | 语境核对完成 |
| 751 | 20 | `markdown-rendered/html/paragraph/1` | L9–11 | 语境核对完成 |
| 752 | 20 | `markdown-rendered/html/paragraph/10` | L62–63 | 语境核对完成 |
| 753 | 20 | `markdown-rendered/html/paragraph/10` | L63–64 | 语境核对完成 |
| 754 | 20 | `markdown-rendered/html/paragraph/10` | L64 | 语境核对完成 |
| 755 | 20 | `markdown-rendered/html/paragraph/10` | L65 | 语境核对完成 |
| 756 | 20 | `markdown-rendered/html/paragraph/3` | L16–17 | 语境核对完成 |
| 757 | 20 | `markdown-rendered/html/paragraph/4` | L18–19 | 语境核对完成 |
| 758 | 20 | `markdown-rendered/html/paragraph/5` | L21–22 | 语境核对完成 |
| 759 | 20 | `markdown-rendered/html/paragraph/7` | L26–27 | U12 见证据 |
| 760 | 20 | `markdown-rendered/html/paragraph/8` | L31 | U12 见证据 |
| 761 | 20 | `markdown-rendered/html/paragraph/9` | L52 | U12 见证据 |
| 762 | 20 | `markdown-rendered/html/paragraph/9` | L53 | U12 见证据 |
| 763 | 20 | `markdown-rendered/html/paragraph/9` | L55–56 | U12 见证据 |
| 764 | 20 | `markdown-rendered/html/paragraph/9` | L58–59 | U12 见证据 |
| 765 | 20 | `markdown-rendered/html/paragraph/9` | L59–60 | U12 见证据 |
| 766 | 21 | `markdown-rendered/html/paragraph/1` | L5 | 语境核对完成 |
| 767 | 21 | `markdown-rendered/html/paragraph/15` | L77–78 | 语境核对完成 |
| 768 | 21 | `markdown-rendered/html/paragraph/19` | L94–95 | 语境核对完成 |
| 769 | 21 | `markdown-rendered/html/paragraph/2` | L9 | 语境核对完成 |
| 770 | 21 | `markdown-rendered/html/paragraph/2` | L9–10 | 语境核对完成 |
| 771 | 21 | `markdown-rendered/html/paragraph/4` | L17–18 | U13 见证据 |
| 772 | 21 | `markdown-rendered/html/paragraph/5` | L39–40 | 语境核对完成 |
| 773 | 21 | `markdown-rendered/html/paragraph/6` | L42–43 | 语境核对完成 |
| 774 | 21 | `markdown-rendered/html/paragraph/6` | L43–45 | 语境核对完成 |
| 775 | 21 | `markdown-rendered/html/paragraph/7` | L47 | 语境核对完成 |
| 776 | 21 | `markdown-rendered/html/paragraph/7` | L48 | 语境核对完成 |
| 777 | 21 | `markdown-rendered/html/paragraph/8` | L51 | 语境核对完成 |
| 778 | 22 | `markdown-rendered/html/paragraph/1` | L8–9 | 语境核对完成 |
| 779 | 22 | `markdown-rendered/html/paragraph/11` | L33–34 | 语境核对完成 |
| 780 | 22 | `markdown-rendered/html/paragraph/18` | L60 | 语境核对完成 |
| 781 | 22 | `markdown-rendered/html/paragraph/2` | L11–14 | 语境核对完成 |
| 782 | 22 | `markdown-rendered/html/paragraph/20` | L64–66 | 语境核对完成 |
| 783 | 22 | `markdown-rendered/html/paragraph/22` | L72–73 | 语境核对完成 |
| 784 | 22 | `markdown-rendered/html/paragraph/24` | L77–78 | 语境核对完成 |
| 785 | 22 | `markdown-rendered/html/paragraph/25` | L80–81 | 语境核对完成 |
| 786 | 22 | `markdown-rendered/html/paragraph/25` | L82–83 | 语境核对完成 |
| 787 | 22 | `markdown-rendered/html/paragraph/26` | L84 | 语境核对完成 |
| 788 | 22 | `markdown-rendered/html/paragraph/26` | L85–87 | 语境核对完成 |
| 789 | 22 | `markdown-rendered/html/paragraph/28` | L91–92 | 语境核对完成 |
| 790 | 22 | `markdown-rendered/html/paragraph/30` | L95–98 | 语境核对完成 |
| 791 | 22 | `markdown-rendered/html/paragraph/31` | L99–100 | U14 见证据 |
| 792 | 22 | `markdown-rendered/html/paragraph/32` | L101–102 | U14 见证据 |
| 793 | 22 | `markdown-rendered/html/paragraph/33` | L103 | U14 见证据 |
| 794 | 22 | `markdown-rendered/html/paragraph/35` | L106–108 | U14 见证据 |
| 795 | 22 | `markdown-rendered/html/paragraph/35` | L108–109 | U14 见证据 |
| 796 | 22 | `markdown-rendered/html/paragraph/5` | L18 | 语境核对完成 |
| 797 | 22 | `markdown-rendered/html/paragraph/6` | L19–20 | 语境核对完成 |
| 798 | 22 | `markdown-rendered/html/paragraph/7` | L22–24 | 语境核对完成 |
| 799 | 23 | `markdown-rendered/html/heading/9` | L37 | 语境核对完成 |
| 800 | 23 | `markdown-rendered/html/paragraph/1` | L6–8 | 语境核对完成 |
| 801 | 23 | `markdown-rendered/html/paragraph/10` | L39–40 | 语境核对完成 |
| 802 | 23 | `markdown-rendered/html/paragraph/10` | L41–43 | 语境核对完成 |
| 803 | 23 | `markdown-rendered/html/paragraph/10` | L43 | 语境核对完成 |
| 804 | 23 | `markdown-rendered/html/paragraph/15` | L54–57 | 语境核对完成 |
| 805 | 23 | `markdown-rendered/html/paragraph/18` | L63–65 | U12 见证据 |
| 806 | 23 | `markdown-rendered/html/paragraph/19` | L67 | U12 见证据 |
| 807 | 23 | `markdown-rendered/html/paragraph/19` | L68–69 | U12 见证据 |
| 808 | 23 | `markdown-rendered/html/paragraph/19` | L69–71 | U12 见证据 |
| 809 | 23 | `markdown-rendered/html/paragraph/19` | L71–72 | U12 见证据 |
| 810 | 23 | `markdown-rendered/html/paragraph/2` | L11 | 语境核对完成 |
| 811 | 23 | `markdown-rendered/html/paragraph/22` | L78–80 | 语境核对完成 |
| 812 | 23 | `markdown-rendered/html/paragraph/22` | L80–81 | 语境核对完成 |
| 813 | 23 | `markdown-rendered/html/paragraph/23` | L84–86 | 语境核对完成 |
| 814 | 23 | `markdown-rendered/html/paragraph/24` | L88 | 语境核对完成 |
| 815 | 23 | `markdown-rendered/html/paragraph/26` | L95–96 | 语境核对完成 |
| 816 | 23 | `markdown-rendered/html/paragraph/26` | L97–98 | 语境核对完成 |
| 817 | 23 | `markdown-rendered/html/paragraph/27` | L99 | 语境核对完成 |
| 818 | 23 | `markdown-rendered/html/paragraph/3` | L14 | 语境核对完成 |
| 819 | 23 | `markdown-rendered/html/paragraph/3` | L14–16 | 语境核对完成 |
| 820 | 23 | `markdown-rendered/html/paragraph/4` | L19–20 | 语境核对完成 |
| 821 | 23 | `markdown-rendered/html/paragraph/4` | L20–21 | 语境核对完成 |
| 822 | 23 | `markdown-rendered/html/paragraph/4` | L21–23 | 语境核对完成 |
| 823 | 23 | `markdown-rendered/html/paragraph/5` | L24–27 | 语境核对完成 |
| 824 | 23 | `markdown-rendered/html/paragraph/7` | L31–32 | 语境核对完成 |
| 825 | 23 | `markdown-rendered/html/paragraph/8` | L34–35 | 语境核对完成 |
| 826 | 24 | `markdown-rendered/html/heading/12` | L56 | U15 见证据 |
| 827 | 24 | `markdown-rendered/html/paragraph/1` | L5 | 语境核对完成 |
| 828 | 24 | `markdown-rendered/html/paragraph/1` | L5–8 | 语境核对完成 |
| 829 | 24 | `markdown-rendered/html/paragraph/10` | L46 | 语境核对完成 |
| 830 | 24 | `markdown-rendered/html/paragraph/11` | L49–52 | U15 见证据 |
| 831 | 24 | `markdown-rendered/html/paragraph/11` | L52–54 | U15 见证据 |
| 832 | 24 | `markdown-rendered/html/paragraph/13` | L59–60 | 语境核对完成 |
| 833 | 24 | `markdown-rendered/html/paragraph/13` | L60–61 | 语境核对完成 |
| 834 | 24 | `markdown-rendered/html/paragraph/14` | L63–64 | 语境核对完成 |
| 835 | 24 | `markdown-rendered/html/paragraph/14` | L64–66 | 语境核对完成 |
| 836 | 24 | `markdown-rendered/html/paragraph/14` | L66–67 | 语境核对完成 |
| 837 | 24 | `markdown-rendered/html/paragraph/16` | L72–73 | U15 见证据 |
| 838 | 24 | `markdown-rendered/html/paragraph/17` | L75–77 | U15 见证据 |
| 839 | 24 | `markdown-rendered/html/paragraph/19` | L82–84 | 语境核对完成 |
| 840 | 24 | `markdown-rendered/html/paragraph/2` | L10–14 | 语境核对完成 |
| 841 | 24 | `markdown-rendered/html/paragraph/2` | L14–16 | 语境核对完成 |
| 842 | 24 | `markdown-rendered/html/paragraph/20` | L86 | 语境核对完成 |
| 843 | 24 | `markdown-rendered/html/paragraph/20` | L87–89 | 语境核对完成 |
| 844 | 24 | `markdown-rendered/html/paragraph/21` | L92–93 | 语境核对完成 |
| 845 | 24 | `markdown-rendered/html/paragraph/21` | L97–99 | 语境核对完成 |
| 846 | 24 | `markdown-rendered/html/paragraph/3` | L18 | 语境核对完成 |
| 847 | 24 | `markdown-rendered/html/paragraph/3` | L19–22 | 语境核对完成 |
| 848 | 24 | `markdown-rendered/html/paragraph/5` | L26 | 语境核对完成 |
| 849 | 24 | `markdown-rendered/html/paragraph/5` | L26–27 | 语境核对完成 |
| 850 | 24 | `markdown-rendered/html/paragraph/7` | L33–35 | U15 见证据 |
| 851 | 24 | `markdown-rendered/html/paragraph/7` | L35–37 | U15 见证据 |
| 852 | 24 | `markdown-rendered/html/paragraph/8` | L39–41 | U15 见证据 |
| 853 | 25 | `markdown-rendered/html/paragraph/1` | L6–8 | 语境核对完成 |
| 854 | 25 | `markdown-rendered/html/paragraph/1` | L9–12 | 语境核对完成 |
| 855 | 25 | `markdown-rendered/html/paragraph/1` | L12–13 | 语境核对完成 |
| 856 | 25 | `markdown-rendered/html/paragraph/11` | L44–45 | 语境核对完成 |
| 857 | 25 | `markdown-rendered/html/paragraph/12` | L47–49 | 语境核对完成 |
| 858 | 25 | `markdown-rendered/html/paragraph/12` | L49–50 | 语境核对完成 |
| 859 | 25 | `markdown-rendered/html/paragraph/14` | L54 | 语境核对完成 |
| 860 | 25 | `markdown-rendered/html/paragraph/14` | L54–55 | 语境核对完成 |
| 861 | 25 | `markdown-rendered/html/paragraph/15` | L57–58 | 语境核对完成 |
| 862 | 25 | `markdown-rendered/html/paragraph/16` | L64–65 | 语境核对完成 |
| 863 | 25 | `markdown-rendered/html/paragraph/16` | L65–67 | 语境核对完成 |
| 864 | 25 | `markdown-rendered/html/paragraph/17` | L74 | 语境核对完成 |
| 865 | 25 | `markdown-rendered/html/paragraph/17` | L75 | 语境核对完成 |
| 866 | 25 | `markdown-rendered/html/paragraph/17` | L76 | 语境核对完成 |
| 867 | 25 | `markdown-rendered/html/paragraph/17` | L77 | 语境核对完成 |
| 868 | 25 | `markdown-rendered/html/paragraph/19` | L81–82 | 语境核对完成 |
| 869 | 25 | `markdown-rendered/html/paragraph/2` | L15 | 语境核对完成 |
| 870 | 25 | `markdown-rendered/html/paragraph/2` | L16–20 | 语境核对完成 |
| 871 | 25 | `markdown-rendered/html/paragraph/20` | L84 | 语境核对完成 |
| 872 | 25 | `markdown-rendered/html/paragraph/21` | L88 | 语境核对完成 |
| 873 | 25 | `markdown-rendered/html/paragraph/23` | L93–95 | 语境核对完成 |
| 874 | 25 | `markdown-rendered/html/paragraph/25` | L106–108 | 语境核对完成 |
| 875 | 25 | `markdown-rendered/html/paragraph/26` | L110–111 | 语境核对完成 |
| 876 | 25 | `markdown-rendered/html/paragraph/28` | L134–137 | 语境核对完成 |
| 877 | 25 | `markdown-rendered/html/paragraph/29` | L140–141 | 语境核对完成 |
| 878 | 25 | `markdown-rendered/html/paragraph/3` | L22–24 | 语境核对完成 |
| 879 | 25 | `markdown-rendered/html/paragraph/31` | L164–165 | U16 见证据 |
| 880 | 25 | `markdown-rendered/html/paragraph/31` | L165–166 | U16 见证据 |
| 881 | 25 | `markdown-rendered/html/paragraph/31` | L166–167 | U16 见证据 |
| 882 | 25 | `markdown-rendered/html/paragraph/33` | L171–174 | U16 见证据 |
| 883 | 25 | `markdown-rendered/html/paragraph/34` | L178 | U16 见证据 |
| 884 | 25 | `markdown-rendered/html/paragraph/36` | L191–194 | 语境核对完成 |
| 885 | 25 | `markdown-rendered/html/paragraph/36` | L194–195 | 语境核对完成 |
| 886 | 25 | `markdown-rendered/html/paragraph/37` | L197–198 | 语境核对完成 |
| 887 | 25 | `markdown-rendered/html/paragraph/38` | L206–207 | 语境核对完成 |
| 888 | 25 | `markdown-rendered/html/paragraph/4` | L26 | 语境核对完成 |
| 889 | 25 | `markdown-rendered/html/paragraph/4` | L27–28 | 语境核对完成 |
| 890 | 25 | `markdown-rendered/html/paragraph/40` | L211 | 语境核对完成 |
| 891 | 25 | `markdown-rendered/html/paragraph/40` | L212–213 | 语境核对完成 |
| 892 | 25 | `markdown-rendered/html/paragraph/40` | L214 | 语境核对完成 |
| 893 | 25 | `markdown-rendered/html/paragraph/41` | L217 | 语境核对完成 |
| 894 | 25 | `markdown-rendered/html/paragraph/41` | L217–218 | 语境核对完成 |
| 895 | 25 | `markdown-rendered/html/paragraph/5` | L30 | 语境核对完成 |
| 896 | 25 | `markdown-rendered/html/paragraph/7` | L34 | 语境核对完成 |
| 897 | 25 | `markdown-rendered/html/paragraph/7` | L34–35 | 语境核对完成 |
| 898 | 25 | `markdown-rendered/html/paragraph/9` | L39–40 | 语境核对完成 |
| 899 | 26 | `markdown-rendered/html/paragraph/1` | L5–7 | 语境核对完成 |
| 900 | 26 | `markdown-rendered/html/paragraph/11` | L69–70 | 语境核对完成 |
| 901 | 26 | `markdown-rendered/html/paragraph/12` | L72–73 | 语境核对完成 |
| 902 | 26 | `markdown-rendered/html/paragraph/13` | L75–76 | 语境核对完成 |
| 903 | 26 | `markdown-rendered/html/paragraph/13` | L78–79 | 语境核对完成 |
| 904 | 26 | `markdown-rendered/html/paragraph/15` | L84–87 | 语境核对完成 |
| 905 | 26 | `markdown-rendered/html/paragraph/2` | L9–10 | 语境核对完成 |
| 906 | 26 | `markdown-rendered/html/paragraph/2` | L10–12 | 语境核对完成 |
| 907 | 26 | `markdown-rendered/html/paragraph/20` | L104–106 | U17 见证据 |
| 908 | 26 | `markdown-rendered/html/paragraph/22` | L115–118 | 语境核对完成 |
| 909 | 26 | `markdown-rendered/html/paragraph/24` | L125–127 | 语境核对完成 |
| 910 | 26 | `markdown-rendered/html/paragraph/4` | L16–18 | 语境核对完成 |
| 911 | 26 | `markdown-rendered/html/paragraph/6` | L23 | 语境核对完成 |
| 912 | 26 | `markdown-rendered/html/paragraph/7` | L25–26 | 语境核对完成 |
| 913 | 26 | `markdown-rendered/html/paragraph/7` | L28 | 语境核对完成 |
| 914 | 26 | `markdown-rendered/html/paragraph/9` | L61–63 | 语境核对完成 |
| 915 | 27 | `markdown-rendered/html/paragraph/1` | L5 | 语境核对完成 |
| 916 | 27 | `markdown-rendered/html/paragraph/1` | L7 | 语境核对完成 |
| 917 | 27 | `markdown-rendered/html/paragraph/1` | L7–8 | 语境核对完成 |
| 918 | 27 | `markdown-rendered/html/paragraph/11` | L39–40 | 语境核对完成 |
| 919 | 27 | `markdown-rendered/html/paragraph/12` | L59, L164–165 | 语境核对完成 |
| 920 | 27 | `markdown-rendered/html/paragraph/12` | L60–62, L165–167 | 语境核对完成 |
| 921 | 27 | `markdown-rendered/html/paragraph/14` | L66–67 | 语境核对完成 |
| 922 | 27 | `markdown-rendered/html/paragraph/2` | L10 | 语境核对完成 |
| 923 | 27 | `markdown-rendered/html/paragraph/2` | L11–12 | 语境核对完成 |
| 924 | 27 | `markdown-rendered/html/paragraph/21` | L93–94 | 语境核对完成 |
| 925 | 27 | `markdown-rendered/html/paragraph/23` | L102–103 | 语境核对完成 |
| 926 | 27 | `markdown-rendered/html/paragraph/25` | L110–111, L214–215 | 语境核对完成 |
| 927 | 27 | `markdown-rendered/html/paragraph/27` | L120–121 | 语境核对完成 |
| 928 | 27 | `markdown-rendered/html/paragraph/29` | L127–128 | 语境核对完成 |
| 929 | 27 | `markdown-rendered/html/paragraph/29` | L129–130 | 语境核对完成 |
| 930 | 27 | `markdown-rendered/html/paragraph/3` | L14 | 语境核对完成 |
| 931 | 27 | `markdown-rendered/html/paragraph/30` | L160–162 | 语境核对完成 |
| 932 | 27 | `markdown-rendered/html/paragraph/31` | L59, L164–165 | 语境核对完成 |
| 933 | 27 | `markdown-rendered/html/paragraph/31` | L60–62, L165–167 | 语境核对完成 |
| 934 | 27 | `markdown-rendered/html/paragraph/33` | L171 | 语境核对完成 |
| 935 | 27 | `markdown-rendered/html/paragraph/33` | L171–172 | 语境核对完成 |
| 936 | 27 | `markdown-rendered/html/paragraph/4` | L17 | 语境核对完成 |
| 937 | 27 | `markdown-rendered/html/paragraph/40` | L196–197 | 语境核对完成 |
| 938 | 27 | `markdown-rendered/html/paragraph/42` | L205–207 | 语境核对完成 |
| 939 | 27 | `markdown-rendered/html/paragraph/44` | L110–111, L214–215 | 语境核对完成 |
| 940 | 27 | `markdown-rendered/html/paragraph/46` | L223–224 | 语境核对完成 |
| 941 | 27 | `markdown-rendered/html/paragraph/46` | L224–225 | 语境核对完成 |
| 942 | 27 | `markdown-rendered/html/paragraph/46` | L225–226 | 语境核对完成 |
| 943 | 27 | `markdown-rendered/html/paragraph/47` | L228–229 | 语境核对完成 |
| 944 | 27 | `markdown-rendered/html/paragraph/5` | L19–20 | 语境核对完成 |
| 945 | 27 | `markdown-rendered/html/paragraph/56` | L256 | 语境核对完成 |
| 946 | 27 | `markdown-rendered/html/paragraph/56` | L256–257 | 语境核对完成 |
| 947 | 27 | `markdown-rendered/html/paragraph/57` | L260–261 | 语境核对完成 |
| 948 | 27 | `markdown-rendered/html/paragraph/57` | L261–262 | 语境核对完成 |
| 949 | 27 | `markdown-rendered/html/paragraph/58` | L267–268 | 语境核对完成 |
| 950 | 27 | `markdown-rendered/html/paragraph/58` | L268–269 | 语境核对完成 |
| 951 | 27 | `markdown-rendered/html/paragraph/59` | L272 | 语境核对完成 |
| 952 | 27 | `markdown-rendered/html/paragraph/6` | L22 | 语境核对完成 |
| 953 | 27 | `markdown-rendered/html/paragraph/6` | L22–24 | 语境核对完成 |
| 954 | 27 | `markdown-rendered/html/paragraph/61` | L276–277 | U18 见证据 |
| 955 | 27 | `markdown-rendered/html/paragraph/61` | L279 | U18 见证据 |
| 956 | 27 | `markdown-rendered/html/paragraph/61` | L279–280 | U18 见证据 |
| 957 | 27 | `markdown-rendered/html/paragraph/62` | L282 | U18 见证据 |
| 958 | 27 | `markdown-rendered/html/paragraph/62` | L283–284 | U18 见证据 |
| 959 | 27 | `markdown-rendered/html/paragraph/63` | L286–288 | U18 见证据 |
| 960 | 27 | `markdown-rendered/html/paragraph/63` | L288–289 | U18 见证据 |
| 961 | 27 | `markdown-rendered/html/paragraph/7` | L26 | 语境核对完成 |
| 962 | 27 | `markdown-rendered/html/paragraph/9` | L32–33 | 语境核对完成 |
| 963 | 27 | `markdown-rendered/html/paragraph/9` | L33 | 语境核对完成 |
| 964 | 28 | `markdown-rendered/html/paragraph/1` | L7–8 | 语境核对完成 |
| 965 | 28 | `markdown-rendered/html/paragraph/2` | L11 | 语境核对完成 |
| 966 | 28 | `markdown-rendered/html/paragraph/3` | L18–19 | U19 见证据 |
| 967 | 28 | `markdown-rendered/html/paragraph/3` | L20–21 | U19 见证据 |
| 968 | 28 | `markdown-rendered/html/paragraph/4` | L23–25 | U19 见证据 |
| 969 | 28 | `markdown-rendered/html/paragraph/5` | L27 | 语境核对完成 |
| 970 | 28 | `markdown-rendered/html/paragraph/5` | L28 | 语境核对完成 |
| 971 | 28 | `markdown-rendered/html/paragraph/6` | L35 | 语境核对完成 |
| 972 | 28 | `markdown-rendered/html/paragraph/6` | L36–37 | 语境核对完成 |
| 973 | 28 | `markdown-rendered/html/paragraph/6` | L38–39 | 语境核对完成 |
| 974 | 28 | `markdown-rendered/html/paragraph/6` | L40–41 | 语境核对完成 |
| 975 | 28 | `markdown-rendered/html/paragraph/7` | L43–44 | 语境核对完成 |
| 976 | 29 | `markdown-rendered/html/paragraph/1` | L5–7 | 语境核对完成 |
| 977 | 29 | `markdown-rendered/html/paragraph/10` | L31–33 | 语境核对完成 |
| 978 | 29 | `markdown-rendered/html/paragraph/11` | L34–35 | 语境核对完成 |
| 979 | 29 | `markdown-rendered/html/paragraph/13` | L39–40 | 语境核对完成 |
| 980 | 29 | `markdown-rendered/html/paragraph/14` | L42–43 | 语境核对完成 |
| 981 | 29 | `markdown-rendered/html/paragraph/15` | L45 | 语境核对完成 |
| 982 | 29 | `markdown-rendered/html/paragraph/16` | L46–47 | 语境核对完成 |
| 983 | 29 | `markdown-rendered/html/paragraph/17` | L48 | 语境核对完成 |
| 984 | 29 | `markdown-rendered/html/paragraph/18` | L49–50 | 语境核对完成 |
| 985 | 29 | `markdown-rendered/html/paragraph/2` | L9 | 语境核对完成 |
| 986 | 29 | `markdown-rendered/html/paragraph/20` | L54–55 | 语境核对完成 |
| 987 | 29 | `markdown-rendered/html/paragraph/20` | L56 | 语境核对完成 |
| 988 | 29 | `markdown-rendered/html/paragraph/21` | L58–59 | 语境核对完成 |
| 989 | 29 | `markdown-rendered/html/paragraph/21` | L59–62 | 语境核对完成 |
| 990 | 29 | `markdown-rendered/html/paragraph/22` | L64–66 | 语境核对完成 |
| 991 | 29 | `markdown-rendered/html/paragraph/24` | L72–73 | 语境核对完成 |
| 992 | 29 | `markdown-rendered/html/paragraph/24` | L74–75 | 语境核对完成 |
| 993 | 29 | `markdown-rendered/html/paragraph/24` | L75–76 | 语境核对完成 |
| 994 | 29 | `markdown-rendered/html/paragraph/25` | L78 | 语境核对完成 |
| 995 | 29 | `markdown-rendered/html/paragraph/25` | L79–80 | 语境核对完成 |
| 996 | 29 | `markdown-rendered/html/paragraph/25` | L81–82 | 语境核对完成 |
| 997 | 29 | `markdown-rendered/html/paragraph/25` | L82–84 | 语境核对完成 |
| 998 | 29 | `markdown-rendered/html/paragraph/26` | L86–87 | 语境核对完成 |
| 999 | 29 | `markdown-rendered/html/paragraph/27` | L89–90 | 语境核对完成 |
| 1000 | 29 | `markdown-rendered/html/paragraph/29` | L94 | 语境核对完成 |
| 1001 | 29 | `markdown-rendered/html/paragraph/29` | L96–97 | 语境核对完成 |
| 1002 | 29 | `markdown-rendered/html/paragraph/3` | L11–13 | 语境核对完成 |
| 1003 | 29 | `markdown-rendered/html/paragraph/30` | L99–100 | 语境核对完成 |
| 1004 | 29 | `markdown-rendered/html/paragraph/30` | L100 | 语境核对完成 |
| 1005 | 29 | `markdown-rendered/html/paragraph/31` | L102–103 | 语境核对完成 |
| 1006 | 29 | `markdown-rendered/html/paragraph/33` | L107–110 | 语境核对完成 |
| 1007 | 29 | `markdown-rendered/html/paragraph/33` | L111–112 | 语境核对完成 |
| 1008 | 29 | `markdown-rendered/html/paragraph/34` | L114–115 | 语境核对完成 |
| 1009 | 29 | `markdown-rendered/html/paragraph/35` | L117 | 语境核对完成 |
| 1010 | 29 | `markdown-rendered/html/paragraph/4` | L14–15 | 语境核对完成 |
| 1011 | 29 | `markdown-rendered/html/paragraph/5` | L16–18 | 语境核对完成 |
| 1012 | 29 | `markdown-rendered/html/paragraph/6` | L20–21 | 语境核对完成 |
| 1013 | 29 | `markdown-rendered/html/paragraph/7` | L22–24 | 语境核对完成 |
| 1014 | 29 | `markdown-rendered/html/paragraph/8` | L25–27 | 语境核对完成 |
| 1015 | 30 | `markdown-rendered/html/paragraph/1` | L5–6 | 语境核对完成 |
| 1016 | 30 | `markdown-rendered/html/paragraph/105` | L351 | 语境核对完成 |
| 1017 | 30 | `markdown-rendered/html/paragraph/105` | L351 | 语境核对完成 |
| 1018 | 30 | `markdown-rendered/html/paragraph/108` | L359–361 | 语境核对完成 |
| 1019 | 30 | `markdown-rendered/html/paragraph/11` | L43–44 | 语境核对完成 |
| 1020 | 30 | `markdown-rendered/html/paragraph/110` | L366 | 语境核对完成 |
| 1021 | 30 | `markdown-rendered/html/paragraph/111` | L372 | 语境核对完成 |
| 1022 | 30 | `markdown-rendered/html/paragraph/113` | L383–385 | 语境核对完成 |
| 1023 | 30 | `markdown-rendered/html/paragraph/114` | L387 | 语境核对完成 |
| 1024 | 30 | `markdown-rendered/html/paragraph/115` | L389 | 语境核对完成 |
| 1025 | 30 | `markdown-rendered/html/paragraph/115` | L390–391 | 语境核对完成 |
| 1026 | 30 | `markdown-rendered/html/paragraph/115` | L392 | 语境核对完成 |
| 1027 | 30 | `markdown-rendered/html/paragraph/118` | L398–399 | 语境核对完成 |
| 1028 | 30 | `markdown-rendered/html/paragraph/118` | L399–400 | 语境核对完成 |
| 1029 | 30 | `markdown-rendered/html/paragraph/122` | L411 | 语境核对完成 |
| 1030 | 30 | `markdown-rendered/html/paragraph/124` | L413–415 | 语境核对完成 |
| 1031 | 30 | `markdown-rendered/html/paragraph/126` | L417–420 | 语境核对完成 |
| 1032 | 30 | `markdown-rendered/html/paragraph/128` | L423–424 | 语境核对完成 |
| 1033 | 30 | `markdown-rendered/html/paragraph/130` | L429 | 语境核对完成 |
| 1034 | 30 | `markdown-rendered/html/paragraph/131` | L431–432 | 语境核对完成 |
| 1035 | 30 | `markdown-rendered/html/paragraph/132` | L440–441 | 语境核对完成 |
| 1036 | 30 | `markdown-rendered/html/paragraph/133` | L443–444 | 语境核对完成 |
| 1037 | 30 | `markdown-rendered/html/paragraph/135` | L448–449 | 语境核对完成 |
| 1038 | 30 | `markdown-rendered/html/paragraph/138` | L466–467 | 语境核对完成 |
| 1039 | 30 | `markdown-rendered/html/paragraph/139` | L466–467, L475–476 | 语境核对完成 |
| 1040 | 30 | `markdown-rendered/html/paragraph/14` | L50–51 | 语境核对完成 |
| 1041 | 30 | `markdown-rendered/html/paragraph/140` | L484–485 | 语境核对完成 |
| 1042 | 30 | `markdown-rendered/html/paragraph/142` | L489–490 | 语境核对完成 |
| 1043 | 30 | `markdown-rendered/html/paragraph/142` | L490–491 | 语境核对完成 |
| 1044 | 30 | `markdown-rendered/html/paragraph/142` | L491–493 | 语境核对完成 |
| 1045 | 30 | `markdown-rendered/html/paragraph/143` | L495–497 | 语境核对完成 |
| 1046 | 30 | `markdown-rendered/html/paragraph/144` | L499 | 语境核对完成 |
| 1047 | 30 | `markdown-rendered/html/paragraph/145` | L501–502 | 语境核对完成 |
| 1048 | 30 | `markdown-rendered/html/paragraph/146` | L503–504 | 语境核对完成 |
| 1049 | 30 | `markdown-rendered/html/paragraph/147` | L506–507 | 语境核对完成 |
| 1050 | 30 | `markdown-rendered/html/paragraph/147` | L507–509 | 语境核对完成 |
| 1051 | 30 | `markdown-rendered/html/paragraph/147` | L509–511 | 语境核对完成 |
| 1052 | 30 | `markdown-rendered/html/paragraph/147` | L512 | 语境核对完成 |
| 1053 | 30 | `markdown-rendered/html/paragraph/148` | L520 | 语境核对完成 |
| 1054 | 30 | `markdown-rendered/html/paragraph/149` | L443–444, L523–524 | 链接完整 |
| 1055 | 30 | `markdown-rendered/html/paragraph/149` | L443–444, L523–524 | 语境核对完成 |
| 1056 | 30 | `markdown-rendered/html/paragraph/150` | L484–485, L525–526 | 链接完整 |
| 1057 | 30 | `markdown-rendered/html/paragraph/151` | L339, L528–529, L575–576 | 语境核对完成 |
| 1058 | 30 | `markdown-rendered/html/paragraph/153` | L533–534 | 语境核对完成 |
| 1059 | 30 | `markdown-rendered/html/paragraph/157` | L545 | 语境核对完成 |
| 1060 | 30 | `markdown-rendered/html/paragraph/16` | L70–72 | 语境核对完成 |
| 1061 | 30 | `markdown-rendered/html/paragraph/163` | L560–562 | 语境核对完成 |
| 1062 | 30 | `markdown-rendered/html/paragraph/164` | L564–566 | 语境核对完成 |
| 1063 | 30 | `markdown-rendered/html/paragraph/165` | L568–569 | 语境核对完成 |
| 1064 | 30 | `markdown-rendered/html/paragraph/166` | L339, L528–529, L575–576 | 语境核对完成 |
| 1065 | 30 | `markdown-rendered/html/paragraph/168` | L580 | 语境核对完成 |
| 1066 | 30 | `markdown-rendered/html/paragraph/168` | L581–583 | 语境核对完成 |
| 1067 | 30 | `markdown-rendered/html/paragraph/174` | L599 | 语境核对完成 |
| 1068 | 30 | `markdown-rendered/html/paragraph/176` | L602 | 语境核对完成 |
| 1069 | 30 | `markdown-rendered/html/paragraph/178` | L607–608 | 语境核对完成 |
| 1070 | 30 | `markdown-rendered/html/paragraph/183` | L628–630 | 语境核对完成 |
| 1071 | 30 | `markdown-rendered/html/paragraph/183` | L630–631 | 语境核对完成 |
| 1072 | 30 | `markdown-rendered/html/paragraph/184` | L633–635 | 语境核对完成 |
| 1073 | 30 | `markdown-rendered/html/paragraph/184` | L636–637 | 语境核对完成 |
| 1074 | 30 | `markdown-rendered/html/paragraph/185` | L641–642 | 语境核对完成 |
| 1075 | 30 | `markdown-rendered/html/paragraph/188` | L646 | 语境核对完成 |
| 1076 | 30 | `markdown-rendered/html/paragraph/189` | L648–649 | 语境核对完成 |
| 1077 | 30 | `markdown-rendered/html/paragraph/190` | L651–652 | 语境核对完成 |
| 1078 | 30 | `markdown-rendered/html/paragraph/192` | L662–663 | 语境核对完成 |
| 1079 | 30 | `markdown-rendered/html/paragraph/193` | L667 | 语境核对完成 |
| 1080 | 30 | `markdown-rendered/html/paragraph/195` | L673 | 语境核对完成 |
| 1081 | 30 | `markdown-rendered/html/paragraph/199` | L688 | 语境核对完成 |
| 1082 | 30 | `markdown-rendered/html/paragraph/199` | L689–690 | 语境核对完成 |
| 1083 | 30 | `markdown-rendered/html/paragraph/20` | L83–84 | 语境核对完成 |
| 1084 | 30 | `markdown-rendered/html/paragraph/20` | L84–85 | 语境核对完成 |
| 1085 | 30 | `markdown-rendered/html/paragraph/201` | L696 | 语境核对完成 |
| 1086 | 30 | `markdown-rendered/html/paragraph/205` | L720–721 | 语境核对完成 |
| 1087 | 30 | `markdown-rendered/html/paragraph/205` | L722–724 | 语境核对完成 |
| 1088 | 30 | `markdown-rendered/html/paragraph/206` | L726 | 语境核对完成 |
| 1089 | 30 | `markdown-rendered/html/paragraph/22` | L91–92 | 语境核对完成 |
| 1090 | 30 | `markdown-rendered/html/paragraph/23` | L94 | 语境核对完成 |
| 1091 | 30 | `markdown-rendered/html/paragraph/26` | L105–106 | 语境核对完成 |
| 1092 | 30 | `markdown-rendered/html/paragraph/26` | L106–108 | 语境核对完成 |
| 1093 | 30 | `markdown-rendered/html/paragraph/26` | L109 | 语境核对完成 |
| 1094 | 30 | `markdown-rendered/html/paragraph/28` | L113–114 | 语境核对完成 |
| 1095 | 30 | `markdown-rendered/html/paragraph/28` | L114–116 | 语境核对完成 |
| 1096 | 30 | `markdown-rendered/html/paragraph/29` | L118–120 | 语境核对完成 |
| 1097 | 30 | `markdown-rendered/html/paragraph/3` | L10–11 | 语境核对完成 |
| 1098 | 30 | `markdown-rendered/html/paragraph/3` | L11–14 | 语境核对完成 |
| 1099 | 30 | `markdown-rendered/html/paragraph/30` | L122–125 | 语境核对完成 |
| 1100 | 30 | `markdown-rendered/html/paragraph/31` | L128 | 语境核对完成 |
| 1101 | 30 | `markdown-rendered/html/paragraph/31` | L129–130 | 语境核对完成 |
| 1102 | 30 | `markdown-rendered/html/paragraph/33` | L138 | 语境核对完成 |
| 1103 | 30 | `markdown-rendered/html/paragraph/41` | L163 | 语境核对完成 |
| 1104 | 30 | `markdown-rendered/html/paragraph/44` | L171–172 | 语境核对完成 |
| 1105 | 30 | `markdown-rendered/html/paragraph/44` | L172–173 | 语境核对完成 |
| 1106 | 30 | `markdown-rendered/html/paragraph/44` | L173–174 | 语境核对完成 |
| 1107 | 30 | `markdown-rendered/html/paragraph/45` | L175–176 | 语境核对完成 |
| 1108 | 30 | `markdown-rendered/html/paragraph/45` | L178–179 | 语境核对完成 |
| 1109 | 30 | `markdown-rendered/html/paragraph/47` | L183–184 | 语境核对完成 |
| 1110 | 30 | `markdown-rendered/html/paragraph/47` | L185 | 语境核对完成 |
| 1111 | 30 | `markdown-rendered/html/paragraph/48` | L186–189 | 语境核对完成 |
| 1112 | 30 | `markdown-rendered/html/paragraph/48` | L190–191 | 语境核对完成 |
| 1113 | 30 | `markdown-rendered/html/paragraph/5` | L17 | 语境核对完成 |
| 1114 | 30 | `markdown-rendered/html/paragraph/50` | L194–195 | 语境核对完成 |
| 1115 | 30 | `markdown-rendered/html/paragraph/50` | L196–200 | 语境核对完成 |
| 1116 | 30 | `markdown-rendered/html/paragraph/51` | L202–203 | 语境核对完成 |
| 1117 | 30 | `markdown-rendered/html/paragraph/52` | L204–205 | 语境核对完成 |
| 1118 | 30 | `markdown-rendered/html/paragraph/56` | L211 | 语境核对完成 |
| 1119 | 30 | `markdown-rendered/html/paragraph/57` | L212 | 语境核对完成 |
| 1120 | 30 | `markdown-rendered/html/paragraph/58` | L213 | 语境核对完成 |
| 1121 | 30 | `markdown-rendered/html/paragraph/6` | L18–21 | 语境核对完成 |
| 1122 | 30 | `markdown-rendered/html/paragraph/61` | L221–223 | 语境核对完成 |
| 1123 | 30 | `markdown-rendered/html/paragraph/65` | L235 | 语境核对完成 |
| 1124 | 30 | `markdown-rendered/html/paragraph/7` | L24–25 | 语境核对完成 |
| 1125 | 30 | `markdown-rendered/html/paragraph/71` | L255–256 | 语境核对完成 |
| 1126 | 30 | `markdown-rendered/html/paragraph/74` | L264–265 | 语境核对完成 |
| 1127 | 30 | `markdown-rendered/html/paragraph/76` | L269–270 | 语境核对完成 |
| 1128 | 30 | `markdown-rendered/html/paragraph/8` | L31–32 | U20 见证据 |
| 1129 | 30 | `markdown-rendered/html/paragraph/8` | L32–33 | U20 见证据 |
| 1130 | 30 | `markdown-rendered/html/paragraph/81` | L289–290 | 语境核对完成 |
| 1131 | 30 | `markdown-rendered/html/paragraph/84` | L296–297 | 语境核对完成 |
| 1132 | 30 | `markdown-rendered/html/paragraph/88` | L308–310 | 语境核对完成 |
| 1133 | 30 | `markdown-rendered/html/paragraph/9` | L37–38 | 语境核对完成 |
| 1134 | 30 | `markdown-rendered/html/paragraph/90` | L312–313 | 语境核对完成 |
| 1135 | 30 | `markdown-rendered/html/paragraph/93` | L323–324 | 语境核对完成 |
| 1136 | 30 | `markdown-rendered/html/paragraph/95` | L331–333 | 语境核对完成 |
| 1137 | 30 | `markdown-rendered/html/paragraph/95` | L333–334 | 语境核对完成 |
| 1138 | 30 | `markdown-rendered/html/paragraph/96` | L336–337 | 语境核对完成 |
| 1139 | 30 | `markdown-rendered/html/paragraph/97` | L339, L528–529, L575–576 | 语境核对完成 |
| 1140 | 30 | `markdown-rendered/html/paragraph/98` | L341 | 语境核对完成 |

## 逐 Unit 输入摘要绑定

| 稳定索引 | Source SHA256 | Current candidate SHA256 | Validation SHA256 | Protected input SHA256 |
| --- | --- | --- | --- | --- |
| 01 | `0fde7be422a294f252116fe27325131192cd6931aa1ea84779f2e1d5c0fface9` | `0fde7be422a294f252116fe27325131192cd6931aa1ea84779f2e1d5c0fface9` | `2378e1e4532bc19d35870424ed22127458db7ebe5fc65a5df7c860213525a2c4` | `1310c3fb86e2c398652788e552c558bcd3d2f58ee9d4ba2e0cc70dc0b40f1ee8` |
| 02 | `d5ea155f25736df5051fddc35df81af3600b57700972d8fde4c344345c9a0ca0` | `5881739c7ffd2456cdeff05f82182f5c289428bcc2d4e68203c6312ef99232ca` | `757568fa5550747b7838f536f667fda3d32184409f52ecf3c8ac5ea1f4278d7d` | `0ab958bd7e1505bd339c825cd67497a9908ea3e1275083354a087a13fdfdc45f` |
| 03 | `e15097929f143836d6b0ba6f7ed56b1a6f61fec64d8e4fbab78407af439a2460` | `5deec2ece2d04b506b2a2b8743e837e1e0c7826d1708029b3b13a0ebf906d2d6` | `d09ff8f955aaef3d8d30ae9338bdb70ac94699968bf946d5d124c56a68e4f67d` | `5c6e51759d7f33ebf5dd0e65b4306832fcec5bb388d5f8bc8a3b6770f83dc26b` |
| 04 | `207de8898ceffd8fe454d8d94ffabe348b1579dd0c5dbd31cd5625f39291d3a0` | `207de8898ceffd8fe454d8d94ffabe348b1579dd0c5dbd31cd5625f39291d3a0` | `c86aa321674094a4d0ec14040b3322cd20fc7b112eca7f4c6bf6e77e495b7136` | `4242c9e70ef87102c27cf6bba7e3b2a05add314e5d7668a5ea7b9121f1961973` |
| 05 | `e86bbbcbb07dbd6aa9a5e3e00ddf7525888f8f4298299818b9c7cf7b2407d144` | `6062a716b2816f20dacfe0d23bde5bf69fc833f1030e563b824d7fbe770d5c77` | `ab29b1a6f1a5364773b972b8f751b7c8cf040768bf55a7fe689a982b5793f7f2` | `2634c370b5a3b8a53f946020b4cba2de34079780cf77190191ddbd67fbddac5a` |
| 06 | `006b82bedadb9fbf37ab24e3e7e09ae8f86abc8870d0b1df45e67b4d6ea337e1` | `e65a1284c5e65dde380e4710913081a97d18af51e3c0a702abe37ec5fe60d707` | `cef7e94c890b6dfa2a035ed9126cc5fda9e1cc4041e43d60a938da7ada7d85d1` | `8efc889cafcb31f32acc1c3bfbb78fbcaf214f34e49f7b6b46007b752a94125c` |
| 07 | `91f902e95484e8320b35801d1bb22c12b90f08983a3a269ca373cce96c8cc903` | `7692d7c47fff9737c011a3425d3684093f6527bad130317026e14eb49fbd750f` | `bfb53fd371c287a9c0d78181438a9614b1c580912f450a9e56266e77e19843ae` | `0705d19d194aac51bdd6669e3462017bcd4c16d377aa5dd34147f505ba0d9e35` |
| 08 | `c15398a80cb69b1b0d486d14bb35ccb2a807a4fbcac6b7bd5319a997513aa67f` | `586ab2edf7109e342ffc7ce17e523538c2e725a29354c07ca585bb64311a326e` | `88608b3f7d33278b8761571c4864d0f3f0b59bbbfcdaf05e15dea45435f5d25f` | `20c45393680e4fbdae2456893ff1ba1ec8a2563f58cf2d5ea919994a337cc5cd` |
| 09 | `b4794678dc335ab850ceb21bc7b3a9896a401717d906a5242758803b444d45bd` | `b4794678dc335ab850ceb21bc7b3a9896a401717d906a5242758803b444d45bd` | `897c5c01395b857d563815f99b7cddc6f192e8261b02ad99f8463912f3c93b8a` | `dcd11586bc9fd9d71cccb3ab875619ab160f5088eec118050b4d0f1cbfa17baf` |
| 10 | `b0173a57e407fe2937c85ed434dee7037eee0a9d91f495cb4d43a4e6f7dabd35` | `b0173a57e407fe2937c85ed434dee7037eee0a9d91f495cb4d43a4e6f7dabd35` | `1f69a1d86d681b776472fae891a151d8eeb10f17a7c2e5fc12efb0dd6e7ecf59` | `b72193e1ee213f64c93e9c53402228ec64e083e885442d2b18ba6b0a6c209704` |
| 11 | `6517f5eb2bc73ca2e1befbb643fcc5cd4d381dbbf404acf03bc12395393809f9` | `7c25fc15b34d49b80399f48f86b412108b27071521796615c76d4c63242dc45e` | `380a149420d7ca414b34a970975a46c836b8f1e96b84ecbdcaaaa5c6202720dd` | `83300f19449da83417f573b47cbc42041f550353535b5176ab27a4e55b1f0af9` |
| 12 | `8119036dcc03148e6bdadf5c5e5f39a1b01d1175b4875ff04ce9591636e3e84b` | `3f4e21c06a356a5440f2e2c0db73145ba4741849f10eb690fb2e211a59e30434` | `ee3716cda9447ef66eb96b86eefd6bc85bfc1908f450cc90f590903d415546b7` | `5a31c753d029183f7323d47a17d7d98f1bdadb4407d4fc9953b73ebe10da3946` |
| 13 | `10e61d7f50095845bd2e313add841500b189bb7ddda6c3b7fee248f8cdc53a89` | `504849b5a8beee97d41d4af68fa35a1a8c811585c9ea60ff4dd19d0c43537534` | `f17fbbebb606bee985f31d4a7f192820c605515d5103fb2c87f825c700cf6aeb` | `811b1e940e44ef879cebb607ca190e9ae89a0afaf04e0ea034c59bc0ede7625c` |
| 14 | `c9ecfeee2bb8e450f8f30e38b997cd663b0d904021299d5cb400796e1b43eb55` | `c9ecfeee2bb8e450f8f30e38b997cd663b0d904021299d5cb400796e1b43eb55` | `d9a6dc04299f0a7e59be671df8075fd70bf75f68de6e63f294ce4f500e4c6edc` | `4be1074c3323d90d831024060e1ee0525b0ea73b1fd84bf2632e8d7e8027addd` |
| 15 | `9bb5bed860a71bdb4dc9776c9eff2e5f4a40f1ca9851851bfd1619c1793970be` | `2818b737e76139f78ce4659e5998f90f5346e18e3cbe318560113709959e2ebd` | `59b8de9bfbc9d12fe716ab827d532fb7261c870a1bc64cb1c1687ecf20d7a780` | `2bb5c43ced6e3a7c3c8b94f6be127793c6c6063429cbbcb09435cd412df6e059` |
| 16 | `94311530fc64ba2d3f5d25e60f68df4d37248d255ecde743214d22d786f70f40` | `94311530fc64ba2d3f5d25e60f68df4d37248d255ecde743214d22d786f70f40` | `5cf5152c4351c30d548080ff0913e9599a47a294d5e3b6d249234e7a50dff9bf` | `a435f080f97b984c40bda2665a5e7106151d6bf100c65fd3e4e19d179567038e` |
| 17 | `9951ede236291e2db0beaa868159e101bc2983f9754c587c3ab3954fa26cdfbe` | `9951ede236291e2db0beaa868159e101bc2983f9754c587c3ab3954fa26cdfbe` | `3c2f41af4152d31b1ff744634891a36aabddebe22e56344cb8403ec40b689adf` | `ba08c8c4608c30b732839055043b90f66391f6bc74fd1d29647e791cafa196d3` |
| 18 | `3342ff17a8b087b5d5a2a3c03d3fbcf4197eafd943c65a05c62c43df0cf33cf4` | `70d47e9b7a3fcc3d5cefd5e73dfb29e9f7e312d05403f4568e16e5e5db2e0852` | `e0a94ac1ad7fcbdb6fa61b0facaf1d6e155fab7c4fb3ce5cae61507218718fb7` | `401db623b4ed633d031a1dd8538263ef2c93805c43078c6c3090e68c6932d860` |
| 19 | `4991323de780ed74be6286cb07f2b1cfae1c03d27aa80ff864a151782bd293de` | `98a184e074c8fc024764d587f6efe829dc51ade1b4eee913f8fe1484ee12d932` | `417abe7d0d12a6c636e2ea4e0d62df9255e9517fc4551e463e7f75f663d17caf` | `6d68d8a0193261ebc1be562e1429d48bc104604e5218cf2eb68ff7e585a9e4e5` |
| 20 | `c71ef831003d93f55e7ffb503aadb883797e574b21d905caa42c783cf02ff683` | `f326734612032e997c4fa5a08296b220a38383506a421749190e7058bb221bf3` | `9f38a1211d9727ececd8f2e390cc211ff75a3c33943de6f9f293afa9f9672f27` | `bc0f0763e3ad12ab31c187c68c1536f3a628333f7955bf8f5d1f1967288aacb9` |
| 21 | `7d33ffb1904495008147b115fbace5f82640e209c492b13f406363a61837bb55` | `7ae8cbcf11d7439f4556a0dbb0a84b692678bd1fe09150262716b0db7e0d0a31` | `3e01017dc9e166c595e4f59f99062dbd8f557d7b6d14c96a51ff2bde68618829` | `fd531118bcf734124fbe933c3aad91987a376e2542651177c8e5e4332e641515` |
| 22 | `3e8e4ee1071772b796cf0e467f4a2cc8065e866385604116a6ddd3d0b07ee59f` | `9c1820e9323138dc9aaf586eedd9c1815593cab3ddb06a0702433e1aaf891704` | `05c5608e54a0e59a35883b09721ca57bd02742af1abef857bce44f1041887826` | `ba4e3c26e26af980a17b6c0378dca0363ac9fbc3a940cfa8f5a8e2e4d2ea8d91` |
| 23 | `8335626ef100c20d927f52d02c60850eca7b0e9d4c097c796484529a7f3dd3c9` | `22e5f33dd3318a0187759a1b756ba92c07c8fc0818a238f8fbe2532a99a7192f` | `d10099d25d470de6b8624ed2ee32fbac6a57a6288bed70f36df3b2892ff795ca` | `3d6d5923173e8a42cd97ec646d9a1fdfe91e5bebedf6953a17739bb7acd0448c` |
| 24 | `c0af88c4644c5118003126a32219fd786b47ae719f267d9b22cbc4954628ee0d` | `164ddd44650c4a0b02f8207be3abfecc5e2c4a0317d902e78f6c6e31686d5a51` | `5c9ac34f7890de2d2a2d1b587e041f61c34a57526ee8af5c4f58c9303eb95cf1` | `8d2a41efcf510cbefbc0ef253d80f9008088b6b2751ff537bbf6c98011941c6e` |
| 25 | `544c86d9189672ad1008bed23999c977e1013042cb5d3d30a145b0efb6bcf58c` | `f4101164e7be2c1d91434abe5588dd62c51bfde0959815c6e6926b7c9dd2b02b` | `97e1d3ef3a0f9e4046b39fb0d58a219e770ea21666bc28d3e52866ff6511a44b` | `df95ddcb0777c5e4b5ac65d6101aa89262b7f372dc431c1d82cd48fc65ca467b` |
| 26 | `37854cb2a8e7ef640129566162422472821faadcbab8dd2a7514513d40eff004` | `36cc3cd9345c7b1a45752845f19db318a937694c8b74f7afc896cbd9efc74efe` | `d32ac41f7d01e96234285d89fd07ebc75dcd6c486748d708affbb66432420f10` | `3d5a1ce346da1ce7341dbdee58c4f05432ea8ea4acb3c79dcd16aa637039caa3` |
| 27 | `02e399c4e8b9895689676f976ce052da6d6efa6f6bed3c7368314a47e3314864` | `00bb02c986d466b1e7fe8f1c25353fce67a8f59bbb24b85f6e09f145c23036fc` | `c26c529f79b32680b91912e8f740eb55aca7fa3eecdaee2ef86e9c33a4fc9bfd` | `3c8a3c50988a6cb6cf5b4944df597cef9a21bae02a62a555dab1a0e307f7ef64` |
| 28 | `b8dac8aa9f02e71bd0b5dda8f6e26706ff22e19c0a3149aae53946b2b10f864a` | `d2979c7369d511eb27a335be5b1b0ab5e883fb9fd0e5e37736ee8aeab70dd84f` | `e1abc297cb718f40da8f6e37c949f5dc7a31841468f51373f3ed477a205f0738` | `8802d9a36ba21dd3831482b67c6f8e4457822cb268ddfc05f3bf21c99319bb9a` |
| 29 | `b536e09618906a025e579d4715c3218dd4cc32ba4b1a4554d8dd6e582a7f8ed8` | `90bae5d1a817184ea1ff40057b2032f5c5ab3b84d69fc9e7a14681ee421eee05` | `2ac217d28bf3d0e5485df112a9b4b6eaf7231fca5caa6ae4ec90189ce2dd5744` | `cf29e1d75db856f827b8b082ff6ceb4348a4bd00bc91fe7edfed72cf24d0914f` |
| 30 | `f2d3e578640d2a9522a9667b8a203e6a14d60509df1e5c04ad54ca14a6c3d8bd` | `9d196570ca520990ad7cb1e4a3b2520768cfbd2f037e76917d5bba560a5e8414` | `7d153e61a022527ee6e04196dcbfd7b7aef9c699345f22f3fc85670daba293af` | `173f96ac2a425e878f929e21aa30fc1187833dd43e24fa87742ebf9625a3a916` |

## 交接

本组 30 个判断和证据交 Coordinator。B01 和 B02 的修订范围仅限已列实例。上游候选独立交接，编译、运行及严重误导风险需另行裁决。本次审核到文件交付为止。
