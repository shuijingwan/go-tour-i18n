# zh-CN Learn/Docs qc-044 Page 独立全量语言复评

2026-12-22 · Independent Reviewer · `translation-quality/v1`

**完整复评 51/51 个 Page，A 39、B 10、C 2、D 0。12 个 Page 有须修订的 findings。**

## 审核身份与冻结输入

| 项目 | 核实结果 |
| --- | --- |
| Project | `shuijingwan/go-tour-i18n` |
| Content package / locale | `learn-docs-v1` / `zh-CN` |
| Task | `full-rereview-page` |
| Reviewer session | `chatgpt-work-zh-CN-extra-high-full-rereview-20261221-001` |
| 模型与推理级别 | GPT-6.2 · Extra High。来源为维护者对该 Work 审核会话模型选择器的确认，本次请求沿用同一配置。 |
| Snapshot | `learn-docs-v1-qc-044` |
| Snapshot manifest SHA-256 | `6314037e9ea550452d9492fa9ec3334579678c4447bba4ca382347ac6b818e3c` |
| 机器基线 | `learn-docs-v1-qc-043` |
| 机器基线 manifest SHA-256 | `1bf9b3300ea0b2aed860870cc436e398dc908b09d493e7d1e90fb5bd6f080b28` |
| 语言前驱 | 无 |
| 工作集 | 稳定索引 1–51，51 个 Page，0 carry-forward |
| Reviewer Bundle | `zh-CN-learn-docs-qc-044-extra-high-page-reviewer.zip` |
| Bundle bytes | 8,350,582 |
| Bundle SHA-256 | `d5eb5e627cd0d9a1a79c3ba00827de601bb40da1276a92da036cdde82c449401` |
| Input identity SHA-256 | `de4fc252358eb00302c05cb940c2bc3f59958b063b822461fba85e82332a46a5` |
| Glossary SHA-256 | `8274adcbf02829356d814a6bed6b77bf9e4508d850c0eed7efabd1fcbecbe54c` |
| Language policy SHA-256 | `42e7081387691e93dc3547f2fc3b3d40a945435b97403f23c22909fbe3b73ee8` |
| Judgments | `20261222-zh-CN-learn-docs-qc-044-page-judgments.json` |
| Judgments bytes | 10,624 |
| Judgments SHA-256 | `8ca821c82f948948bb344041ebb5808c6916e68fb31573d2bd3f958206105ad1` |

## 输入核验与审核方法

读取 ZIP 清单和所列 141 个成员，校验 CRC、成员大小、SHA-256 和 UTF-8。逐项核对 51 个 Page 的稳定索引、来源、候选、验证证据和生成批次输入。50 个普通验证为 passed，索引 43 的表示法协调记录与归档原文和候选身份相符。冻结工作集的当期评级、有效评级和 carry 均为 0。qc-043 的 finalization 仅作为本轮机器基线。

逐页比对完整英文原文及当前译文，包括技术语义、教学步骤、代码注释、术语、Markdown、HTML、锚点、链接和受保护内容。Bundle 的 797 条机器提示用于定位复核。两条链接拆分提示位于索引 30，使用本地 CommonMark 解析器检查后，链接文字、目标和所在段落均保留。相同方法验证了索引 26、32、37 的注意事项显示字面星号。实时仓库 CURRENT 由正式记录入口核验。

## 逐 Page 判断

| 索引 | 来源路径 | Unit ID | 评级 | 审核要点 |
| ---: | --- | --- | :-: | --- |
| 1 | `_content/learn/index.md` | `8426f1da8d90fc8a8717f7ba1d9879c9bcbb1d499c3cbdca65ba4b9c1783b2ef` | A | 核对安装入口、导航、学习路径与资源卡片文案，品牌、动态标题、属性和链接保持对应。 |
| 2 | `_content/doc/tutorial/add-a-test.html` | `393fb67915a49876749590fd6480c9a3482597a9cebdd61e72c9a5f3d1449e2c` | A | 测试命名、testing.T、姓名匹配与空串错误条件、故意失败的代码和导航均对应。 |
| 3 | `_content/doc/tutorial/call-module-code.html` | `69b4a569a5bf08fc858a3aee621392dcb718a11e39e1e53842b1dabf25de8a59` | A | 两模块关系、本地 replace、tidy 加入依赖项、伪版本号与运行步骤清楚。 |
| 4 | `_content/doc/tutorial/compile-install.html` | `ac96ff288b73304d3c61dcee7965ec6e2ff3da2d71518b9b952b44af38ec8a22` | A | go run/build/install 的区别、可执行文件位置、PATH/GOBIN 及平台步骤均保留。 |
| 5 | `_content/doc/tutorial/create-module.html` | `704fb9e2968f11379508a1f22a9837e154dd94ef14e4f781ecd7d7ed701a13a3` | A | 两模块分工、命名与版本、导出名称、短变量声明及格式化说明一致。 |
| 6 | `_content/doc/tutorial/database-access.md` | `36346dcd0f2901eadeb8f4ec8c70dc4c0e709457e72ed30880c9e471e18c398a` | A | SQL 建表、MySQL 配置、句柄与 Ping、单行/多行读取、插入和完整代码逐节核对。示例中的既有 API 字样按冻结原文核对。 |
| 7 | `_content/doc/tutorial/fuzz.md` | `0ecf62b07a368ffb8b06193d58be2c23e812fcbb51bf4f5810c67ef31107d3ff` | B | 逐节核对字节与 rune、UTF-8、语料库、命令、错误返回和两项不变量。第一个运行步骤存在模式歧义。 |
| 8 | `_content/doc/tutorial/generics.md` | `044093be1c7e66e84990fe9a66555c6915d8b7218335291cb5cc6badb6888292` | A | 分两阶段核对非泛型、K/V 约束、类型实参与推断、Number 接口和完整代码注释。 |
| 9 | `_content/doc/tutorial/getting-started.html` | `5b475205acbf5bd75bf05d04a110ff6d39bbc4e6b377943170aa2151ce86bed8` | B | 安装、模块路径、本地运行、外部包查找和 tidy 均对应。结果说明中有上下文术语错用。 |
| 10 | `_content/doc/tutorial/govulncheck-ide.md` | `019f0fdcf18ddaffbb42b88a1cd2aae11f9e7f8dddcb0f16916113933357fa5f` | A | 核对诊断范围、命令面板与实际菜单名称、扫描路径、升级选项和全部图片 alt。 |
| 11 | `_content/doc/tutorial/govulncheck.md` | `1829c72166fe3d16154c3f36be4e436b51e8d5ff1725c426d2564bf6a4c44275` | A | 命令、依赖项版本、可达性区分、升级选择与复扫结论对应冻结示例。CLI 输出保留。 |
| 12 | `_content/doc/tutorial/greetings-multiple-people.html` | `b49a0f38f79787a87a714c55b10e2987434ebdcd78c2c1cc0480e46523893493` | A | 函数兼容性、新函数的姓名切片和返回映射、遍历错误处理、注释和导航均对应。 |
| 13 | `_content/doc/tutorial/handle-errors.html` | `66264496c6d846fefd6419e37c58df366152af07523cdd1f81088c8839f0e5ec` | A | 双返回值、空输入分支、日志设置和调用方的非 nil 检查与代码和操作顺序一致。 |
| 14 | `_content/doc/tutorial/index.html` | `22e2b081cf7eb38b8a4bba0b99a2157e02e96f415f81f81e561b4aa42f15e957` | A | 逐行核对教程目录的名称、主题说明和链接，保留 Go 语言之旅及品牌身份。 |
| 15 | `_content/doc/tutorial/json.md` | `b49d8e873a0f66f6803077eb534583a155d2bd209a032d7c00fba8fea856da5c` | C | 完整核对 JSON 编组和解组、any、流式接口及自定义版本示例。三段正文被代码块从语法内部割开。 |
| 16 | `_content/doc/tutorial/module-conclusion.html` | `8eafdd7a23781d41ad01de6a5b46d597b781d0ef9c085dcba81918b0f2550991` | A | 两个模块的职责及继续学习的三个链接与源文对应。 |
| 17 | `_content/doc/tutorial/random-greeting.html` | `0895c1f2bf020716e82386c738f1b63ff49194250cf4cf254f9cf346a453fc10` | A | 随机格式、切片、未导出名称、随机索引与调用示例一致。 |
| 18 | `_content/doc/tutorial/web-service-gin.md` | `c3dfdb3d129df54ca09e79e21054c0afa5d3ec1bbd4e6cbeb227476bd8dcb0c3` | A | 核对 Gin 路由、请求正文绑定、HTTP 状态、路径参数、curl 命令及完整代码。 |
| 19 | `_content/doc/tutorial/workspaces.md` | `b1d98230ae3df4fc789951b9434cebc92a097caf92e0493eb7d4e81f3135ea7e` | A | 核对 go.work 指令、主模块、本地副本、替换关系、反转示例及发布步骤。 |
| 20 | `_content/doc/database/cancel-operations.md` | `d799614a9f1efd848505c615a88f2fb0f092ac22f743b3da042e12de1127fd8b` | A | 核对超时和截止时间、父子上下文取消传播及 defer cancel 的资源释放。 |
| 21 | `_content/doc/database/change-data.md` | `710755b7111a6d99c424ec6d345cbbe68672a3dab3ba998432cd28fd258b42ce` | A | 核对 Exec 与 Query 的边界、sql.Result、占位符、表格及 SQL 安全提示。 |
| 22 | `_content/doc/database/execute-transactions.md` | `d61aeba25412a5486456e3e5f2d3910e0bf27381f71b37eba29853d462174a1b` | A | 核对单连接事务、原子提交、回滚、事务外调用风险和整个订单示例。 |
| 23 | `_content/doc/database/index.md` | `4708d52292821a7a838084e4407ab41f240bcfb3d77fc173497374f0e4788b70` | B | 核对数据库入门、ORM、NoSQL、事务和连接池。总述句的修饰关系混淆两类技术。 |
| 24 | `_content/doc/database/manage-connections.md` | `e1fb550acbf722fc3146f3acdf97ea9fc2a9bb5bfbef7742a40e0a02090d56c2` | B | 核对连接池、连接数、空闲与生命周期上限、已保留连接的范围。最长生命周期小节重复了一条正文。 |
| 25 | `_content/doc/database/open-handle.md` | `872da6c618956d7ff25dbe8db7d898808b6a78fc1b91244ffcda0f59ce2b1983` | A | 核对数据库句柄、导入驱动程序、DSN、建立连接的验证时机、凭据管理和资源释放。 |
| 26 | `_content/doc/database/prepared-statements.md` | `99bcfc67d240232a8ae7ad829fcd765e1343185e205b4e48c1f0605b72ed7be1` | B | 核对参数绑定、DB/Tx/Conn 的预处理范围、Stmt.Close 和连接专用性。占位符注意事项未正确渲染加粗。 |
| 27 | `_content/doc/database/querying.md` | `21946bff61d8f7c52c444edcd122ea398ba80574a8095c37befa936541a9cd4c` | A | 核对单行和多行查询、错误、可为 null 的列值、转换、多结果集和代码注释。 |
| 28 | `_content/doc/database/sql-injection.md` | `ca5a4ed9af214836a5b317eb6961c46caa4daf529a5434b12251e58b94b36b16` | A | 核对参数与 SQL 文本分开传递、占位符及反例的安全警告。 |
| 29 | `_content/doc/modules/developing.md` | `83847dd2c9d2c76a864241e435e527d39c8697366d30bed775f4a77d2da50d9a` | A | 核对模块发布流程、兼容性、仓库与代理、标签及发现服务。 |
| 30 | `_content/doc/modules/gomod-ref.md` | `61c3a8166079f2411ded5981623c0e2c7945ee164f8ac11b17d4f956b214174b` | A | 核对 go.mod 指令、版本语义、工具链、依赖选择、模块替换撤回与忽略目录。两条链接换行提示经 CommonMark 复核，段落归属、链接文字和目标均保留。 |
| 31 | `_content/doc/modules/layout.md` | `1f0b19526793895c0674f7c3c1e0dafd9f37247b4aa215d0e8be1c0b8c79de8f` | A | 核对包、命令、internal 导入限制、目录示例和服务端项目组织。 |
| 32 | `_content/doc/modules/major-version.md` | `7eb8c6d141170074062064dfc1367ae28002c16a1cd825ee5666fc73c0e3b8b5` | B | 核对主版本兼容性、维护负担、版本分支、模块路径与导入路径。发布类型提示的加粗标记失效。 |
| 33 | `_content/doc/modules/managing-dependencies.md` | `82a1f9b16b20d60a538c1873daf9afb5c446aded1d2bff16e3b5650ed6bafb1e` | A | 核对依赖跟踪、模块命名、go get 与 go mod tidy、本地或 fork 替换、工具依赖及代理规则。 |
| 34 | `_content/doc/modules/managing-source.md` | `cb44a567ce61c076973f88f9dd2bbc98f7cc3bcff87106924270bdc9be6f78a6` | A | 核对模块查找流程、仓库根目录与多模块子目录、版本标签、go.sum 说明及替代文本。 |
| 35 | `_content/doc/modules/publishing.md` | `5ee7bd778685db6b3885a35a607b0af28a81437f1677a05fdf55b659db33212f` | A | 核对打标签、依赖清理与测试、代理索引、发布后不可变性及使用者获取模块的步骤。 |
| 36 | `_content/doc/modules/release-workflow.md` | `886f502d9e4128efdf2e9582a3ec0cc0c0cd99e8135ecd7bb4452a1bc759894e` | A | 核对未发布模块、预发布、稳定版、补丁、次版本及主版本发布流程与示例。 |
| 37 | `_content/doc/modules/version-numbers.md` | `9386cbdb9abcc5044d6c66064f00ff3d2fcc864b8def7a63fdebf81e3a62980e` | B | 核对 SemVer 各部分、伪版本、版本范围、HTML 表格和图示。伪版本注意事项失去加粗。 |
| 38 | `_content/doc/security/best-practices.md` | `6ad2588c209947883baa68e81fcba2269136e3292b0f5aedd83b1923ad20192a` | C | 核对防御性检查、依赖更新、模糊测试、数据竞争检测、Vet 与安全公告。Go 安全修复所需的更新层级被误译。 |
| 39 | `_content/doc/security/decisions.md` | `fc2d2f432e4c29e9438fbd05a98ef10e50076d18aa8717e60fef48bd12357d1e` | A | 核对安全问题判定、处理轨道、威胁模型边界、资源消耗和 HTTP 客户端兼容性，链接目标保留。 |
| 40 | `_content/doc/security/fips140.md` | `ef70334443b30eda39eee1ed2c859902bc15188a4bfa169ce92eed494c8d1caa` | A | 核对 Go 密码模块与合规模式、配置开关、测试用途、证书身份和版本适用范围。 |
| 41 | `_content/doc/security/fuzz/index.md` | `8042e585ed8b19f87a6b95c1e1a71bc43a9ab550e6308731005694a0dd6d061d` | B | 核对两种运行模式、测试目标形参、语料库、日志、失败原因和配置。要求段的参数归属须澄清。 |
| 42 | `_content/doc/security/fuzz/technical.md` | `950eb43dcbeff65a683ee58307184e4e75652f9ee881cd046f1c4cf7529498d0` | A | 核对协调器与 worker、跨进程通信、覆盖率计数、变异和输入最小化的职责及顺序。 |
| 43 | `_content/doc/security/index.md` | `af62754d826787432e6e62938ba1239da4705c0a9912b24f7fe0567949595dc8` | A | 核对漏洞检测工具、编辑器、数据库、报告入口、模糊测试和合规导航。对照表示法协调所归档的原文及候选身份。 |
| 44 | `_content/doc/security/policy.md` | `f29d6d91e08b3ab5bd6cddac5b6be3a3081957ba8d92d0c39a4f6858b802b3a9` | A | 核对报告格式、确认及披露时限、署名条件、处理轨道和维护版本说明。 |
| 45 | `_content/doc/security/threat-model.md` | `18ee595e74730a6b822cd823b13063baa820dfdceeadaf41927406ff529314ff` | A | 核对构建、运行时、内存安全、信任边界与本地环境假设及各包链接。 |
| 46 | `_content/doc/security/vuln/cna.md` | `970d9162f36489ed1cea186c70428d536fe1f9485b2e255537b735e3c275cb00` | A | 核对 Go CNA 角色、适用范围、公开表单限制与维护者准备披露的条件。 |
| 47 | `_content/doc/security/vuln/database.md` | `a69694fb9c89d47440249dfd760d315586297f634d199b13532ac95cbced201f` | A | 核对漏洞库端点、响应压缩、OSV 字段、版本映射、排除原因与代码块注释。 |
| 48 | `_content/doc/security/vuln/editor.md` | `8eb5e9ea7af00232ebd029ae5dd0682a2c956167f69d073d0bf16de21668e689` | A | 核对导入分析与 govulncheck 分析的差异、触发入口、配置字面量、过期行为和隐私描述。 |
| 49 | `_content/doc/security/vuln/index.md` | `ff777d1f41091a8b8269f4787a6aa78f2097263412b0e01ba0c7cdd73fcf6775` | A | 核对漏洞管理架构、已披露和准备披露的条件、各报告入口、排除原因及 FAQ。 |
| 50 | `_content/doc/index.html` | `43d6ed909ba63bed19612b52dadf0a1ba70d2e1231a25a381a7dfa49b3b2098c` | B | 核对文档入口、资源介绍、Go 语言之旅、代码示例和辅助技术文本。两处指代弱化了实际目标。 |
| 51 | `_content/doc/install.html` | `66832f6ada78270be78ec2f96bb339767eb8df5190f1bd71acbc4ca623ebd527` | B | 核对三个系统的安装、环境设置、终端验证、按钮文字与链接。Linux 配置生效步骤的命令位置不清楚。 |

## 非 A findings

每个标题对应 judgments JSON 中的一条 Unit 评级。行号以冻结候选为准。

### 7 · `_content/doc/tutorial/fuzz.md` · B

操作步骤的模式表述歧义。「添加模糊测试 / 运行代码」第 1 步（候选第 293 行）的「先在不进行模糊测试的情况下运行模糊测试」用了同一名称指测试函数和输入生成模式，形成表面矛盾。原文和紧随的 go test 表明该步用已有种子运行 FuzzReverse，下一步才启用 -fuzz 生成新输入。限第 1 步的模式与对象表述。全文复查同类用法，后面的启用 -fuzz 与去掉 -fuzz 两处均已给出相应模式条件。

### 9 · `_content/doc/tutorial/getting-started.html` · B

上下文术语误译。「调用外部包中的代码」最后一步（候选第 284 行）的「关于沟通的巧妙消息」指上一行程序输出中的 Go 并发通信与共享内存格言。这里的 communication 是程序中的通信，“沟通”转成了人际语义。修订限该结果说明的技术术语，保持原输出及 Go 函数的身份。

### 15 · `_content/doc/tutorial/json.md` · C

Markdown 代码块前后的句法断裂。候选第 36 行「以及一个 Message」与第 42 行开头「实例」被实例代码块分开。第 87 行「以及指向 m」与第 93 行开头「的指针」被 Unmarshal 调用代码块分开，导致该调用在正文中没有完整说出目的参数。第 275 行「可以定义一个类似」与第 284 行开头「的“接收器”结构」同样被 IncomingMessage 定义分开。完整页同类核查定位这三处。修订限三个代码块邻接的可编辑说明，使名词短语在同一正文段落中完整，保持现有代码、标记和参数身份。

### 23 · `_content/doc/database/index.md` · B

候选第 14–16 行 ORM 与 NoSQL 总述。「包括 ORM 库，用于提供更高层次的关系型数据库访问能力，以及非关系型 NoSQL 数据存储」让「以及非关系型 NoSQL 数据存储」可读成「提供」的第二个宾语。源文把 ORM 库与 NoSQL 数据存储并列为 Go 支持的两类技术。下方两个项目已正确区分，页内混淆限这句总述。

### 24 · `_content/doc/database/manage-connections.md` · B

在 #max_connection_lifetime，候选第 73 行的「默认情况下，在遵守上述限制的前提下，一个连接可以被使用和重复使用任意长的时间」提前重复了紧接着第 75 行的默认行为说明。源文此处只在第二段说明默认行为。页内同类明确重复限此处。

### 26 · `_content/doc/database/prepared-statements.md` · B

候选第 9 行「`**注意：**`预处理语句」。闭合星号前是全角冒号，后方紧接汉字，CommonMark 不将星号解析为闭合加粗标记，页面会显示字面星号。原文的占位符注意事项是加粗标签。页内同类问题限这一处。

### 32 · `_content/doc/modules/major-version.md` · B

候选第 10 行引用块中的「`**注意：**`每种发布类型」。闭合星号前是全角冒号，后方紧接汉字，CommonMark 会显示字面星号，原有提示强调丢失。页内同类问题限这一处。

### 37 · `_content/doc/modules/version-numbers.md` · B

候选第 106 行「`**注意：**`最佳做法」。闭合星号前是全角冒号，后方紧接汉字，CommonMark 会显示字面星号，原文强调的伪版本生成注意事项失去加粗。页内同类问题限这一处。

### 38 · `_content/doc/security/best-practices.md` · C

候选第 42–44 行将 Go 发布周期内的 point releases 泛化为「小版本」，紧接着把获取最新安全修复所需的 latest minor Go version 写成「最新的 Go 次版本」。此处指同一 Go 发布系列内包含安全修复的维护版本。冻结包内《Go 安全政策》在 PUBLIC 和 PRIVATE 轨道同样将此语境中的 minor releases 表述为「维护版本」。当前译法可能让读者误判何时需要安装安全更新。页内同类范围限这两句。

### 41 · `_content/doc/security/fuzz/index.md` · B

候选第 44–47 行先把模糊测试目标说成 Fuzz 的「方法调用」，随后说「其第一个参数接受一个 *testing.T」，使没有返回值及后续模糊测试实参的归属也容易被读作方法签名。第 227 行示例与第 283–286 行术语表明确了形参和返回值属于传入 Fuzz 的回调。须使要求段与这两处一致。另在第 147–148 行，译文「会调用」把已发生的失败触发条件写成了预期动作。两处均属局部说明问题，页内同类核对还确认第 227 行示例及术语表的归属可保留。

### 50 · `_content/doc/index.html` · B

候选第 64 行 Go 语言之旅卡片链接，以及第 90–91 行 Effective Go 的阅读顺序，都将 the tour 写为「本教程」。文档索引包含多个教程入口，第二处容易被理解为 Effective Go 或其他教程。两处原文均明确指向 Go 语言之旅，页内同类误指限这两处。

### 51 · `_content/doc/install.html` · B

Linux 安装中候选第 111–115 行写成「从配置文件中使用类似 source $HOME/.profile 的命令来执行这些命令」。原文让读者在当前 shell 中执行配置文件里的命令；译文把执行方式写成「从配置文件中使用」该命令，可能被理解为把 source 调用写进配置文件，导致配置文件引用自身。页内同类问题限 Linux 的即时生效提示，macOS 和 Windows 的重开终端步骤语义清楚。

## 正式合同与停止点

从 Bundle 内冻结文档复用逐字节一致的已读条款，并核对本轮完整复评、评级和交付规范。

- `AGENTS.md`
- `docs/CHATGPT_LANGUAGE_GENERATION.md`
- `docs/GLOSSARY_REVIEW.md`
- `docs/LANGUAGE_DEFECT_EXHAUSTION.md`
- `docs/SHARED_TRANSLATION_UNIT_LIFECYCLE.md`
- `docs/TRANSLATION_QUALITY_REVIEW.md`
- `docs/TRANSLATION_TASK_SPEC.md`
- `docs/WORKFLOW_HANDOFF.md`

已交付独立判断与证据，正式记录留在授权停止点之前。此次仅写入两份 Reviewer 交付件。

`STOP=before-review-record`
