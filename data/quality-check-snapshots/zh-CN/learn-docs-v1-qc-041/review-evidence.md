# Learn/Docs zh-CN 完整独立语言复评证据

| 身份 | 值 |
| --- | --- |
| 项目 | `shuijingwan/go-tour-i18n` |
| PROJECT_HEAD（交接提供） | `2f54fc2e` |
| 角色 | Independent Reviewer |
| 审核会话 | `chatgpt-work-zh-CN-full-rereview-20261218-001` |
| 正式模型 | `gpt-6.2-sol-high`，由本会话先前用户确认及 GPT‑6.2 Sol 高选择器截图核实 |
| Locale / package | `zh-CN` / `learn-docs-v1` |
| Snapshot | `learn-docs-v1-qc-041` |
| Snapshot Manifest SHA-256 | `6f46773c26bb52d6a68b4d9aeb091a9076dfc92c89e275888be31aa603956794` |
| Package authority SHA-256 | `e74cc7d6cad413ac99c0a440118e709a4b7438eef5a022200778c97aeaebf1d6` |
| Package scope SHA-256 | `19cca3742fc2b55984c00c8d06e0fef6c085c97bbe133ef198dbfa29cdc82e8f` |
| Reviewer Bundle | `zh-CN-learn-docs-qc-041-reviewer.zip` |
| Bundle SHA-256 | `1cef1a5b2cae3f5e61e6a3bfc802e4e2e9c677d3156359a0f1f66e847e96fc6c` |
| Bundle bytes | 8571790 |
| Input Identity SHA-256 | `bc323d35d51bfd36cac15da2eae3b66d606cb12618644039e13774e75aa45946` |
| 机器基线 | `learn-docs-v1-qc-040`，manifest SHA-256 `0ece866bae54914dbffc0103f8ef8ee64e017e2b04513dcaf209a3221301bb1d` |
| 语言前驱 / 历史 A 沿用 | 无 / 0 |
| 工作集 | 完整复评，Page，stable index 1–51，共 51 页 |
| 当前 glossary SHA-256 | `8274adcbf02829356d814a6bed6b77bf9e4508d850c0eed7efabd1fcbecbe54c` |
| 当前语言策略 SHA-256 | `42e7081387691e93dc3547f2fc3b3d40a945435b97403f23c22909fbe3b73ee8` |
| Judgments SHA-256 | `a97a3668dc64d514679b6ad7868eae8a19485957ce7af94839f775184681ef7d` |
| Judgments bytes | 19958 |

## 输入与审核范围

维护者随交接提供了正式 CURRENT 检查的 PASS。本轮对冻结 ZIP 做了本地独立校验。共完整读取 185 个成员，其中 184 个 manifest 条目逐字节校验 SHA-256 和大小，另校验 manifest 成员、ZIP CRC、UTF-8 和有序 Input Identity。

完整快照、待审列表与工作集均是同一有序的 51 个 Page。逐页核对了完整英文源、完整中文候选、批次与 attempt，以及 source、candidate、validation 和 protected input 身份。43 份普通验证和 8 份表示对账验证与当前选定项匹配。当前词汇表兼容性记录覆盖 51 项。

审核包括标题、正文、列表、表格、链接文字、可编辑代码注释和可访问文案。下划线问题使用冻结原文与候选在本地 CommonMark 解析中核实。机器语言候选用作定位线索。两处段落链接线索均位于 index 30 的链接列表，核对后确认各链接对应关系和列表结构完整。

### Bundle 内已核对的规范

- `AGENTS.md` · `72854f70d88c95361043da697649e3cbee4b75c68a6063ea14ed578014119545`
- `docs/CHATGPT_LANGUAGE_GENERATION.md` · `1b212770ad8e8459ca1a04139354f156c239da440b765ff8bff178dd0e3b4e55`
- `docs/GLOSSARY_REVIEW.md` · `64ca9879769721049c8c6583d0946b1f18e78e7c6b406d9f7fb99494cf7d9a5b`
- `docs/LANGUAGE_DEFECT_EXHAUSTION.md` · `fdc1e955f847463f6ab661360aa3e50f193db74e3e6b95d323ce022e8f90d071`
- `docs/SHARED_TRANSLATION_UNIT_LIFECYCLE.md` · `0f27a1bd40315aa99c1b11db5ceee6b501142e017b1cc458b65d43994a2249d9`
- `docs/TRANSLATION_QUALITY_REVIEW.md` · `16573d7efaaef80040180dcc61423e4037d71f51f86766c7cbe12209789d3011`
- `docs/TRANSLATION_TASK_SPEC.md` · `a9b6d2102a46e4051a8b682262e6a1013e9429f9d7bac0d6b92be4dac2ac78c2`
- `docs/WORKFLOW_HANDOFF.md` · `2f1d2a478391138692da3b960140cf64cf289a3464ef4ba0e6ad78d413332541`

## 评级统计

| A | B | C | D | 已审 | 缺失 | 重复 | 额外 |
| --- | --- | --- | --- | --- | --- | --- | --- |
| 20 | 26 | 5 | 0 | 51 | 0 | 0 | 0 |

5 个 C 的教学风险分别涉及模糊测试示例的函数归属及种子输入说明、接口值的动态具体类型、数据库连接的并发限制、模块分叉替换时的导入路径，以及工具依赖的 `require` 指令所在模块。B 级问题集中在局部术语、示例注释、强调边界和可访问文字等。

## 逐页结论与证据

以下数字为 Snapshot stable index。finding 中行号按相应冻结 source 或当前 candidate 的物理文本计数，自 1 起。每份 finding 均对应本页内的缺陷定位和修订范围。

### 01 · A · `_content/learn/index.md`

Unit ID `8426f1da8d90fc8a8717f7ba1d9879c9bcbb1d499c3cbdca65ba4b9c1783b2ef`

核对安装入口和下载控件、导航和各学习区块、Qwiklabs 专名、学分卡片及图书缩略图的可见文字和模板边界。

### 02 · B · `_content/doc/tutorial/add-a-test.html`

Unit ID `393fb67915a49876749590fd6480c9a3482597a9cebdd61e72c9a5f3d1449e2c`

核对测试命名、testing.T、有效问候与空输入测试、go test 输出及故意触发失败的步骤。

**Finding**

候选第 45–46 行 TestHelloName 教学注释。源文 “calls greetings.Hello with a name”，译文“调用 greetings.Hello，传入 name”。同一示例第 48 行声明 name，第 50 行却向 Hello 传入字符串字面量而非该变量。译文把普通名词变成了可误认作局部标识符的 name，混淆示例调用与构造正则时的变量用途。修订范围为该注释的实参描述。已核对全文其他 Hello 调用，其中规格说明引用 name 参数以及空字符串测试均无需同类修订。

### 03 · A · `_content/doc/tutorial/call-module-code.html`

Unit ID `69b4a569a5bf08fc858a3aee621392dcb718a11e39e1e53842b1dabf25de8a59`

核对同级目录、模块初始化、跨包调用、replace 仅用于定位本地依赖、tidy 生成 require 和伪版本号、发布模块对照及 go run。

### 04 · B · `_content/doc/tutorial/compile-install.html`

Unit ID `ac96ff288b73304d3c61dcee7965ec6e2ff3da2d71518b9b952b44af38ec8a22`

核对了 go run、go build、go install 的区别，当前目标查询、Linux/macOS 与 Windows 命令和安装后从其他目录执行。

**Finding**

搜索路径术语。第 102、131、153 行 “shell path” 均译作“shell 路径”。此处讲的是 shell 用来寻找可执行文件的 PATH 搜索列表，和示例的 PATH 赋值一致。“shell 路径”可能被读成 shell 程序本身所在的路径。修订限这三处可执行文件搜索路径表述，保留 PATH、GOBIN 命令和安装目标；全文同类实例已列全。

### 05 · A · `_content/doc/tutorial/create-module.html`

Unit ID `704fb9e2968f11379508a1f22a9837e154dd94ef14e4f781ecd7d7ed701a13a3`

核对七个教程环节、前提、模块路径与下载约束、go.mod 的版本记录，以及导出名、:=、Sprintf 和代码注释。

### 06 · B · `_content/doc/tutorial/database-access.md`

Unit ID `36346dcd0f2901eadeb8f4ec8c70dc4c0e709457e72ed30880c9e471e18c398a`

核对建库与初始化数据、驱动导入、Open/Ping、环境变量、单行与多行查询、参数绑定、关闭与错误处理、Exec 以及完整示例。英文源文本身在四列枚举和 Rows.Scan 指代上有出入，已与翻译判定区分。

**Finding**

候选第 580 行出现“执行_不_返回数据”。源文 “statements that _don't_ return data” 的否定词有有效强调。在中文紧邻汉字的环境中，CommonMark 不将这种下划线当作词内强调，页面会显示字面下划线并丢失否定词的强调。修订限 Add data 过渡段该强调边界，已检查本页同类强调。

### 07 · C · `_content/doc/tutorial/fuzz.md`

Unit ID `0ecf62b07a368ffb8b06193d58be2c23e812fcbb51bf4f5810c67ef31107d3ff`

核对前提、字节反转、种子单测、模糊目标、两次失败的诊断与修复、UTF-8 处理、测试命令、完成示例与资源链接。

**Finding**

① 候选第 118–119 行把 “the stringutil.Reverse function within golang.org/x/example” 译为“stringutil.Reverse 中的 golang.org/x/example 函数”，颠倒了模块路径与函数的包含关系，读者会找错被引用的函数。限该说明。② 第 275–276 行 “provided as seed corpus inputs using f.Add” 对应“会作为种子语料库输入，并通过 f.Add。” 中文缺少由 f.Add 提供输入的完整谓语。限该列表项，两处及完整代码中的 f.Add 注释均已复查。 ③ 同一注释英文第117–119行 `_Note:_ This code is based on ...`，中文第118行「_注意：_此代码基于」。闭标记的中文冒号与紧随其后的汉字使 CommonMark 将下划线作为字面字符，丢失提示强调。修订限该提示的强调边界，复查全页无其他同类实例。

### 08 · B · `_content/doc/tutorial/generics.md`

Unit ID `044093be1c7e66e84990fe9a66555c6915d8b7218335291cb5cc6badb6888292`

核对非泛型映射求和、两种数值类型、comparable 与联合约束、类型实参推断、Number 接口及完整代码。

**Finding**

强调标记在汉字间失效。英文 _type parameters_、_type arguments_、_type constraint_ 用下划线建立强调。候选第 192、195、197、341 行为“声明_类型参数_”“传入_类型实参_以及”“一个_类型约束_”“将_类型约束_声明”。这些词内下划线无法建立对应强调，导致裸标记。限本页四处原有术语强调边界，已检查全文同类实例。

### 09 · A · `_content/doc/tutorial/getting-started.html`

Unit ID `5b475205acbf5bd75bf05d04a110ff6d39bbc4e6b377943170aa2151ce86bed8`

核对安装、Hello World、go.mod 与可下载模块路径、包检索及外部界面标签、go mod tidy 和认证用校验和。

### 10 · B · `_content/doc/tutorial/govulncheck-ide.md`

Unit ID `019f0fdcf18ddaffbb42b88a1cd2aae11f9e7f8dddcb0f16916113933357fa5f`

核对编辑器设置、快捷键、两种诊断入口、代码操作、版本升级及截图替代文字。

**Finding**

① 第 24、76 行把英文句末点号并入引号内界面标签：“Go: Toggle Vulncheck.”、“run govulncheck to verify.”，随后又加中文句号。对应动作中的点号属于句子结尾，作为界面精确查找文字会误导。范围为这两处被引用动作。② 第 35–36 行 “takes language tags as command-line arguments” 译为“接收 language 标签作为命令行参数”，将普通的语言标签插入成 language 标识符，读者可能理解为名叫 language 的标签。限该示例注释。

### 11 · B · `_content/doc/tutorial/govulncheck.md`

Unit ID `1829c72166fe3d16154c3f36be4e436b51e8d5ff1725c426d2564bf6a4c44275`

核对工具安装、示例模块、报告释义、调用可达性、信息性报告、修复版本比较和重新扫描。

**Finding**

候选第 9–10 行把直接或间接调用的对象写成“这些漏洞位置”，对应 “direct or indirect calls to those vulnerabilities”。在本页语境实际追踪的是有漏洞的函数或符号，调用“位置”容易与调用栈报告位置混淆。限导言，全文第 195–203 行已正确解释函数层面的判断。

### 12 · B · `_content/doc/tutorial/greetings-multiple-people.html`

Unit ID `b49a0f38f79787a87a714c55b10e2987434ebdcd78c2c1cc0480e46523893493`

核对向后兼容、Hellos 的切片与映射、range 的两个值、错误返回、日志设置以及批量问候的示例。

**Finding**

局部代码注释误将普通名词当作标识符。第 59 行 “associate names with messages” 成了“将 names 与 messages 关联”，实际映射姓名和消息条目而不是两个变量；第 62、153、156 行分别用“用于每个 name”“一个 names 的切片”“问候 messages，用于 names”表达姓名或问候内容，混淆元素与集合；第 78、85 行的 “message formats” 译作“消息 formats”，弱化其格式串含义。范围为上述开放注释中的自然语言和真实代码身份区分，保留代码及确实引用标识符的注释。

### 13 · B · `_content/doc/tutorial/handle-errors.html`

Unit ID `66264496c6d846fefd6419e37c58df366152af07523cdd1f81088c8839f0e5ec`

核对两类返回值、空名称分支、errors.New、nil、log.Fatal、实际运行的退出结果及下一节导航。

**Finding**

第 101–103 行教学注释中，源文 “the log entry prefix” 被译成“日志项前缀（log）”。括注会让读者把 log 当作实际前缀，代码传入的前缀是下一行的 greetings: 。限该注释的日志前缀说明，后文描述前缀值的段落准确。

### 14 · A · `_content/doc/tutorial/index.html`

Unit ID `22e2b081cf7eb38b8a4bba0b99a2157e02e96f415f81f81e561b4aa42f15e957`

逐项核对教程表里的入门、模块、工作区、JSON、关系型数据库、Gin、泛型、模糊测试、漏洞和 Tour 链接与说明。

### 15 · C · `_content/doc/tutorial/json.md`

Unit ID `b49d8e873a0f66f6803077eb534583a155d2bd209a032d7c00fba8fea856da5c`

核对编码、字段匹配优先序、缺失字段处理、any 容器、引用类型分配、流式 API 与自定义表示。保留源文示例的原有代码问题。

**Finding**

接口动态类型术语混淆。第 147、152、208 行分别把 “underlying concrete type”、“underlying type” 和 “f’s underlying map[string]any” 表述为“底层具体类型”“底层类型未知”“f 的底层 map[string]any”。这些位置讲接口值中持有的具体类型或值，底层类型在 Go 中另有含义。误读会影响理解断言和类型选择的匹配条件。范围为两节中的这三处指代，已核对同页其余类型选择说明。

### 16 · A · `_content/doc/tutorial/module-conclusion.html`

Unit ID `8eafdd7a23781d41ad01de6a5b46d597b781d0ef9c085dcba81918b0f2550991`

核对两个独立模块各自的职责，依赖管理、面向他人发布模块和 Go 语言之旅链接，以及返回上一节的导航。

### 17 · B · `_content/doc/tutorial/random-greeting.html`

Unit ID `0895c1f2bf020716e82386c738f1b63ff49194250cf4cf254f9cf346a453fc10`

核对随机格式、大小写可见性、错误处理、切片示例、运行结果和导航。底层数组大小可变的说法来自冻结源文。

**Finding**

① 候选第 63–64 行把 “a random index for the slice of formats” 译为“索引取自 formats 切片”，实际由 rand.Intn 按切片长度生成索引，切片存的是格式，容易混淆返回值与索引来源。限该两行注释。② 第 120–122 行把 “the log entry prefix” 写成“日志项前缀（log）”，括注容易误当作前缀值。限该注释，本页无其他同类位置。

### 18 · B · `_content/doc/tutorial/web-service-gin.md`

Unit ID `c3dfdb3d129df54ca09e79e21054c0afa5d3ec1bbd4e6cbeb227476bd8dcb0c3`

核对 REST 路由、平台前提、内存数据、JSON 标签、GET/POST/GET by ID、状态码、请求与响应及完整代码。

**Finding**

① 第 239–240 行“函数的_名称_”“函数的_结果_”把源文的两处强调变成汉字间的词内下划线，导致该对比丢失样式并显示标记。范围为这两处。② 第 135–138 行将 “capitalized field names” 写为“字段的大写名称”，可能让读者以为 JSON 键整词转为大写，而示例所指是保留首字母大写的 Go 字段名。限结构体标签说明。

### 19 · B · `_content/doc/tutorial/workspaces.md`

Unit ID `b1d98230ae3df4fc789951b9434cebc92a097caf92e0493eb7d4e81f3135ea7e`

核对创建 hello、go.work/use、工作区主模块、本地副本覆盖缓存、反转示例、发布及三个工作区子命令。

**Finding**

第 272–274 行 go work use 的说明写成“作为参数的目录不存在，则移除 use 目录”。在 “adds a use directive to the go.work file … removes the use directory” 上下文中，增删对象是 go.work 中的 use 项。中文容易被理解为删除目录，尤其在紧邻目录存在性条件时。限该子命令的移除分句。

### 20 · B · `_content/doc/database/cancel-operations.md`

Unit ID `d799614a9f1efd848505c615a88f2fb0f092ac22f743b3da042e12de1127fd8b`

核对取消传播、超时和截止时间、QueryContext 的五秒示例、HTTP/2 条件及释放上下文资源。

**Finding**

候选第 58–60 行把英文 _either_ 的强调放在“以下_任一_”中，开标记紧邻汉字，不构成有效强调，导致裸下划线。限该句的标记边界，同段两个取消条件语义均完整。

### 21 · B · `_content/doc/database/change-data.md`

Unit ID `710755b7111a6d99c424ec6d345cbbe68672a3dab3ba998432cd28fd258b42ce`

核对不返回行的 SQL、ExecContext、结果的新增 ID 与受影响行数、占位符及四类执行 API。

**Finding**

末表第 94–95 行 Conn.ExecContext 的 “For use with reserved connections” 译为“用于保留连接”，可读成 ExecContext 用来保留连接。原文限定它在已经专门取得的连接上使用。限该表项目说明，其余三类接收者的用途已核对。

### 22 · B · `_content/doc/database/execute-transactions.md`

Unit ID `d61aeba25412a5486456e3e5f2d3910e0bf27381f71b37eba29853d462174a1b`

核对事务原子性、单连接、提交/回滚和失败语义、执行 API、警告以及下单示例各步骤。

**Finding**

第 60 行“以下_一种_方式”和第 80–81 行“请_不要_直接使用”对应英文 _one_ 和 _not_ 的强调，汉字相邻使开标记不生效，显示裸下划线。第二处还丢失事务使用警告的强调。范围为这两个现有强调处。

### 23 · A · `_content/doc/database/index.md`

Unit ID `4708d52292821a7a838084e4407ab41f240bcfb3d77fc173497374f0e4788b70`

核对 database/sql 与 ORM/NoSQL 区别、数据库支持、查询与更改 API、事务、查询取消、内置连接池和专用连接的适用情形。

### 24 · C · `_content/doc/database/manage-connections.md`

Unit ID `e1fb550acbf722fc3146f3acdf97ea9fc2a9bb5bfbef7742a40e0a02090d56c2`

核对 sql.DB 并发安全、取还连接、四项连接池参数、连接上限的死锁提醒和专用连接释放。源文关于到达上限后创建连接的说法由译文承接。

**Finding**

并发限制误译。英文第 12–14 行 “connections that can only be used for one operation at a time” 译为中文第 12–14 行“基于只能用于一次操作的连接”。原文限制同一时刻只能有一项操作，译文表示连接只用一次，影响读者理解连接池为何支持并行及复用。限导言此处；后文连接返回池以及专用连接两部分未发现同类误译。

### 25 · B · `_content/doc/database/open-handle.md`

Unit ID `872da6c618956d7ff25dbe8db7d898808b6a78fc1b91244ffcda0f59ce2b1983`

核对驱动选择/空白导入、Open 与 OpenDB、连接参数、初始化错误和 Ping、数据库凭据外置及 Close。

**Finding**

存储数据库凭据节第 193、197–198 行把 secret keeper/manager、secrets 译为“密钥管理应用”“密钥”“密钥管理器”。该段的对象是通用秘密数据，实例明确包括数据库用户名与密码，密钥的专门含义会让读者误解秘密管理工具的管理范围。修订范围限该节三处同类术语及相连指代。

### 26 · A · `_content/doc/database/prepared-statements.md`

Unit ID `99bcfc67d240232a8ae7ad829fcd765e1343185e205b4e48c1f0605b72ed7be1`

核对预处理语句的复用、占位符、参数值与 SQL 文本分别绑定，DB、Tx、Conn 的不同准备方式、Close 和 API 表。

### 27 · B · `_content/doc/database/querying.md`

Unit ID `21946bff61d8f7c52c444edcd122ea398ba80574a8095c37befa936541a9cd4c`

核对单行及多行、Context、查询错误、Scan 写入与值转换、空值、多结果集、Close 及两张 API 表。

**Finding**

第 127–130、140 行结果写入说明。源文 “copy column values into variables represented by pointers” 的指针是传给 Scan 的目的地址，译文“由指针表示的变量”弱化了间接写入，容易理解成变量本身是指针值。对应注释 “hold data from returned rows” 写成“保存返回 rows 数据”，混淆 rows 是查询行来源还是返回给调用方的输出。限这两处同一示例的扫描与存储数据描述。

### 28 · B · `_content/doc/database/sql-injection.md`

Unit ID `ca5a4ed9af214836a5b317eb6961c46caa4daf529a5434b12251e58b94b36b16`

核对 SQL 文本与实参分开传递、驱动占位符差异，以及直接拼接的风险警告和示例对照。

**Finding**

第 6–8 行将 “provide parameters for the SQL statement and for values to be used in that statement's parameters” 译为“既提供用于 SQL 语句的参数，也提供该语句参数所使用的值”。第二个「提供」的主语仍是包函数，把由调用方传入的绑定值写成函数提供。影响对正确防护接口调用方向的理解。限导言的参数角色，后续对参数与语句分开发送的描述准确。

### 29 · A · `_content/doc/modules/developing.md`

Unit ID `83847dd2c9d2c76a864241e435e527d39c8697366d30bed775f4a77d2da50d9a`

核对发布工作流、API 设计与兼容、replace 的本地开发用途、去中心化标签发布、通过模块路径检索和语义化版本。

### 30 · C · `_content/doc/modules/gomod-ref.md`

Unit ID `61c3a8166079f2411ded5981623c0e2c7945ee164f8ac11b17d4f956b214174b`

核对模块路径、Go 版本与 1.14/1.16/1.17/1.21 边界、工具链、godebug、require、tool、replace、exclude、retract、ignore 和对应命令。

**Finding**

replace 分叉示例第 440–441 行。英文 “do not change import statements for packages in the module you're replacing” 保留的是调用方导入该模块各包时使用的原路径，中文“不要修改被替换模块中各包的 import 语句”把范围说成依赖模块各包内部的导入。读者可能改写调用方导入路径，使 replace 示例失去作用。限该分叉示例提示，后面的 replace 说明已正确写明无需修改包的 import 路径。

### 31 · B · `_content/doc/modules/layout.md`

Unit ID `1f0b19526793895c0674f7c3c1e0dafd9f37247b4aa215d0e8be1c0b8c79de8f`

核对单包、可执行命令、辅助包与 internal、多个包、多个命令、混合仓库和服务器目录树及安装路径。

**Finding**

自然语言残留。第 29 行翻译“文件名和包名均可自行选择”后又加“（file/package）”，源文这两个普通词不指代码身份；第 49–50 行把 “e.g.:” 留为“（e.g）：”。两处都位于普通读者说明，影响衔接。复查范围为本页叙述中的两处残留，保留目录树和代码身份。

### 32 · A · `_content/doc/modules/major-version.md`

Unit ID `7eb8c6d141170074062064dfc1367ae28002c16a1cd825ee5666fc73c0e3b8b5`

核对破坏性变更时才发布主版本、支持旧版和移植修复的负担、主版本作为新模块，以及分支、v2 路径与导入更新。

### 33 · C · `_content/doc/modules/managing-dependencies.md`

Unit ID `82a1f9b16b20d60a538c1873daf9afb5c446aded1d2bff16e3b5650ed6bafb1e`

核对包发现、依赖项初始化、模块命名、校验和与认证、版本更新、本地/分叉替换、提交标识符、工具依赖、代理回退及私有前缀。

**Finding**

① 第 521–523 行 “there is a require directive for the module that defines the tool” 译为“定义该工具的模块存在 require 指令”。英文明示当前模块的 go.mod 需有一项针对工具所在模块的 require，中文却把指令位置写到了定义工具的模块，读者可能检查或修改错误的 go.mod。限 Tool dependencies 手工添加的要求。② 第 140、159 行“_前缀_通常”“对于_描述性文本_”在汉字相邻处使原英文强调失效，显示裸标记，限这两处。

### 34 · A · `_content/doc/modules/managing-source.md`

Unit ID `cb44a567ce61c076973f88f9dd2bbc98f7cc3bcff87106924270bdc9be6f78a6`

核对 VCS 支持、下载定位和标签、LICENSE/go.mod/go.sum 等文件说明、单模块和多模块仓库及子目录标签示例。

### 35 · B · `_content/doc/modules/publishing.md`

Unit ID `5ee7bd778685db6b3885a35a607b0af28a81437f1677a05fdf55b659db33212f`

核对版本不可改的安全说明、发布前清理与测试、标签推送、代理索引更新以及用户获取指定版本。

**Finding**

第 20–21 行把 “a high-level module development workflow” 写成“高级模块开发工作流”。链接指向概览层级的流程，译文误指较高级的技巧或难度，改变导航预期。范围限这条另请参阅的说明，链接本身保持。

### 36 · B · `_content/doc/modules/release-workflow.md`

Unit ID `886f502d9e4128efdf2e9582a3ec0cc0c0cd99e8135ecd7bb4452a1bc759894e`

核对未发布模块替换、预发布优先级、v0/v1 承诺、补丁/次版本/主版本的升级条件，以及标签与导入路径更新。

**Finding**

① 第 197、222、246 行“_补丁版本_只”“在_次_版本”“_主_版本”因相邻汉字使英文原强调丢失并露出标记，范围为这三处。② 第 201–204 行 “upgrade … by more than a patch release” 对应“升级超过一个补丁版本”，含混地把版本类型的边界说成计数，可能被理解为最多加一次补丁号。上下文关注避免引入更具侵入性的升级；限该备注中的依赖升级范围。

### 37 · A · `_content/doc/modules/version-numbers.md`

Unit ID `9386cbdb9abcc5044d6c66064f00ff3d2fcc864b8def7a63fdebf81e3a62980e`

核对版本号示意图和各表项、伪版本三组成部分、UTC 与 Git 提交时间、v0、预发布、次版本、补丁和主版本迁移。

### 38 · A · `_content/doc/security/best-practices.md`

Unit ID `6ad2588c209947883baa68e81fcba2269136e3292b0f5aedd83b1923ad20192a`

核对源代码与二进制扫描、CI/CD、更新审查、模糊测试、数据竞争检测范围、vet 和安全发布通知。原文的 minor Go version 表述按冻结源文判断。

### 39 · B · `_content/doc/security/decisions.md`

Unit ID `fc2d2f432e4c29e9438fbd05a98ef10e50076d18aa8717e60fef48bd12357d1e`

核对一般原则、政策分类与例外、弃用 API、大型图像、资源消耗、构建与重定向政策。大型图像中的容量数值沿用冻结源文。

**Finding**

第 51–52、71–79 行把 PRIVATE-track/PUBLIC-track vulnerability 反复写成“PRIVATE 跟踪漏洞”“PUBLIC 跟踪漏洞”，第 116 行同页又写“归入 PRIVATE 轨道”。这里是漏洞处理渠道的归类，不是被跟踪与否。术语跳变使政策分类难以对应。修订限本页四处将轨道写成「跟踪漏洞」的分类短语，保留 PUBLIC、PRIVATE 标识。

### 40 · A · `_content/doc/security/fips140.md`

Unit ID `ef70334443b30eda39eee1ed2c859902bc15188a4bfa169ce92eed494c8d1caa`

核对合规范围和限制、模式自检与性能条件、支持平台、构建/运行时设置、证书与版本可用性及与旧机制的边界。

### 41 · B · `_content/doc/security/fuzz/index.md`

Unit ID `8042e585ed8b19f87a6b95c1e1a71bc43a9ab550e6308731005694a0dd6d061d`

核对模糊目标及种子类型要求、运行模式、基线覆盖、失败与回归、配置、语料库文件、插图和词汇表。

**Finding**

命令行输出释义第 129–131 行把括号里的 “total size of the entire corpus” 译成“整个语料库的总大小”。这里紧接 new interesting 的输入数，日志 total 表示条目总数，而“总大小”容易被读成磁盘或字节大小。限该输出字段的解释，复查了后续输入数与覆盖率段落。

### 42 · A · `_content/doc/security/fuzz/technical.md`

Unit ID `950eb43dcbeff65a683ee58307184e4e75652f9ee881cd046f1c4cf7529498d0`

核对协调器与 worker 的职责、RPC/共享内存、输入选择、覆盖率计数和噪声、输入变异与最小化的条件和步骤。

### 43 · A · `_content/doc/security/index.md`

Unit ID `af62754d826787432e6e62938ba1239da4705c0a9912b24f7fe0567949595dc8`

核对漏洞工具与版本级报告、编辑器和数据库入口、安全政策及支持版本范围、Go 1.18 模糊测试和密码库合规指引。

### 44 · A · `_content/doc/security/policy.md`

Unit ID `f29d6d91e08b3ab5bd6cddac5b6be3a3081957ba8d92d0c39a4f6858b802b3a9`

核对报告格式与时限、LLM 报告筛选和署名、三种轨道、CVE/CVSS 与第三方界限、发布和披露流程及公告订阅。

### 45 · B · `_content/doc/security/threat-model.md`

Unit ID `18ee595e74730a6b822cd823b13063baa820dfdceeadaf41927406ff529314ff`

核对信任边界、响应流程、扩展攻击面及工具链与标准库的输入假设。信任边界一处防护对象表达失真。

**Finding**

「信任边界」API 假设，英文第34–35行 `assumed to be hardened against panics and arbitrary resource consumption` 对应中文第34–35行「应当对 panic 和任意资源消耗进行加固」。原文的加固对象是接收不可信输入的 API，panic 和任意资源消耗是它须抵御的风险。中文把两个风险写成加固对象，并弱化了作为威胁模型前提的表述。影响是读者不易判断哪些接口须具备抗故障和抗资源消耗能力。本页同类实例复核后，修订限该处 API 的假设句。

### 46 · A · `_content/doc/security/vuln/cna.md`

Unit ID `970d9162f36489ed1cea186c70428d536fe1f9485b2e255537b735e3c275cb00`

核对 Go 团队的 CVE 编号范围、可导入包与不可导入 main 包的边界、申请表的公开和准备披露条件，以及未披露漏洞的报告渠道。

### 47 · B · `_content/doc/security/vuln/database.md`

Unit ID `a69694fb9c89d47440249dfd760d315586297f634d199b13532ac95cbced201f`

核对 OSV 报告结构、各时间字段、排除原因、受影响范围和 API。标准库与工具链的两处分类名缺少字段语义。

**Finding**

「Affected」的 Package 子项，英文第168–169行 `Importable packages in the standard library will have the name _stdlib_.`、`The go command will have the name _toolchain_.` 对应中文「标准库中可导入的包名称为 _stdlib_。」「go 命令的名称为 _toolchain_。」该段说明报告如何填写包对象的 `name` 字段。中文按包名和命令名来表述，读者可能把数据库约定值误认为实际可导入包名或命令名。同类复核覆盖该项三个列表条目，修订限两种特殊对象的 `name` 字段说明。

### 48 · A · `_content/doc/security/vuln/editor.md`

Unit ID `8eb5e9ea7af00232ebd029ae5dd0682a2c956167f69d073d0bf16de21668e689`

核对基于导入的快速分析与手动 govulncheck 的差异、诊断展示位置、设置键与界面命令名、私有信息处理和一小时失效限制。

### 49 · B · `_content/doc/security/vuln/index.md`

Unit ID `ff777d1f41091a8b8269f4787a6aa78f2097263412b0e01ba0c7cdd73fcf6775`

核对漏洞管理架构、各资源的职责、公开漏洞的提交流程及严重性标签的解释。数据库填充方向和反馈条目的公开状态表达失真。

**Finding**

两处。①「架构」第2项，英文第38–39行 `A vulnerability database is populated with reports using information from the data pipeline.` 对应中文「一个漏洞数据库使用数据流水线中的信息填充报告。」英文说明以报告填充数据库，报告的信息来自数据流水线。中文将填充对象写成报告，改变流程中数据库与报告的关系。②「反馈」第1项，英文第99–101行 `Contribute new ... and update existing ... information about public vulnerabilities for Go packages that you maintain`，中文第99–100行「[为你维护的 Go 包公开漏洞]…贡献新信息，并[更新现有]…信息」。「公开」落为动作，易被读成要求公开漏洞，原文限于已属公开范围的漏洞信息。串查本页架构与 FAQ 的同类说明。修订限这两处陈述和反馈链接相邻文字。

### 50 · A · `_content/doc/index.html`

Unit ID `43d6ed909ba63bed19612b52dadf0a1ba70d2e1231a25a381a7dfa49b3b2098c`

核对 HTML 元数据、卡片和链接、数据库方法和模块导航、演讲与导读、复制按钮及新窗口无障碍说明。技术关系、链接所指与界面语言均与原文相符。

### 51 · B · `_content/doc/install.html`

Unit ID `66832f6ada78270be78ec2f96bb339767eb8df5190f1bd71acbc4ca623ebd527`

核对 HTML 标题、下载入口、Linux、Mac、Windows 各步骤及权限、路径与会话刷新条件。安装命令旁的无障碍按钮名称有七处漏译。

**Finding**

Linux 第84、105、128、143行，Mac 第179、194行，Windows 第236行，英文与中文候选的复制按钮属性均为 `aria-label="Copy and paste the code."`。该用户可感知的自然语言属性为屏幕阅读器提供按钮名称，七处保留英文导致中文安装页面的辅助操作提示未本地化。同类复核覆盖三个操作系统选项卡内的全部命令按钮。修订限七处 `aria-label` 的语言值。

## 逐页冻结身份

此表绑定逐页证据与此次快照、工作集和机器校验所消费的原始字节。

| Index | 批次 / attempt | Source SHA-256 | Candidate SHA-256 | Validation SHA-256 |
| --- | --- | --- | --- | --- |
| 01 | `chatgpt-zh-CN-031` / 1 | `0fde7be422a294f252116fe27325131192cd6931aa1ea84779f2e1d5c0fface9` | `419f93afc36fff19eaa5dc3b30903124d9d77c9e5ca09381b6ed902f5305baaf` | `7c75377e5979b15b5d2c7b7c87611ec5158c474cdbecd3e45559902d2bf1b0f0` |
| 02 | `chatgpt-zh-CN-095` / 1 | `d5ea155f25736df5051fddc35df81af3600b57700972d8fde4c344345c9a0ca0` | `dabeb11476ff021f151d4f7503c545c4b601cbd6d7d2999fdfb2fbe3f4c0cb34` | `457b6997e08b70b1f3721689a4aecee3b63a1112366a979b6f9a43eda7215772` |
| 03 | `chatgpt-zh-CN-064` / 1 | `e15097929f143836d6b0ba6f7ed56b1a6f61fec64d8e4fbab78407af439a2460` | `1503eeea5b88454cdffe68a753a2b355176639e41c6df2d0da201ec47a98fe38` | `7214e40ef95f99b03b2daeeaeba3e51273885ad6ff629748290fff54e76f8559` |
| 04 | `chatgpt-zh-CN-043` / 1 | `207de8898ceffd8fe454d8d94ffabe348b1579dd0c5dbd31cd5625f39291d3a0` | `c66aad8f706b6e572e3a0f1284fcc4ce8a32b9679f025193ce75c13c182f7402` | `b17b49db13442e2914687bd127a5a7010afbc77e2fed5e60844f0b707852692e` |
| 05 | `chatgpt-zh-CN-079` / 2 | `e86bbbcbb07dbd6aa9a5e3e00ddf7525888f8f4298299818b9c7cf7b2407d144` | `90ecd1c0e1c24eac0834e54ac146003176b327fe4a75d412a9cfa85a3199ca50` | `b8fca8cedefbc537c4f084460e65c952d649740fb4422df2bda97c88c0567bc4` |
| 06 | `chatgpt-zh-CN-093` / 1 | `006b82bedadb9fbf37ab24e3e7e09ae8f86abc8870d0b1df45e67b4d6ea337e1` | `69c1be354adff7996c65dce4c16d4eb98265afa5f22a2d9bc90851a737cd3a50` | `e43f805a27c0d20288179f223c3c5ddbfb44682c6727b49ec62de2b88bd2c306` |
| 07 | `chatgpt-zh-CN-086` / 1 | `91f902e95484e8320b35801d1bb22c12b90f08983a3a269ca373cce96c8cc903` | `40aff7bf5a6995ebb1b8c8f9a03ebb02fba4e597743d91d02eae85e2019a4a52` | `ef17e13c036f6f73df47f1536984b0f6a7c9e5895d2104b3907a77122da8bd17` |
| 08 | `chatgpt-zh-CN-043` / 1 | `c15398a80cb69b1b0d486d14bb35ccb2a807a4fbcac6b7bd5319a997513aa67f` | `333f63e82b8f6ee92a6a37a2ec78edabd5286e6180d8a4d2755f6e68cf1ac85e` | `a9221457df7bf3f037f54b36863ec3848b089b3f44cf9fdea4b13e580819ab52` |
| 09 | `chatgpt-zh-CN-088` / 1 | `b4794678dc335ab850ceb21bc7b3a9896a401717d906a5242758803b444d45bd` | `aa409ebd7f71e9380a1e813f6de971c4c56b03b0a307e699dc2898210a9f9d44` | `3b424ee4d79a37a5f0912f9638a94e3e25e6aeeb99bfccb450f2b17318247326` |
| 10 | `chatgpt-zh-CN-041` / 1 | `b0173a57e407fe2937c85ed434dee7037eee0a9d91f495cb4d43a4e6f7dabd35` | `2b5c802e646cddffa778363cee3a8feda31634e1a5ab3b971729acb142cb409d` | `dbd3a44ec6bc19bea20a3ef93c588afa84820c7dd2b6bd7c3f597988e5327ca1` |
| 11 | `chatgpt-zh-CN-066` / 1 | `6517f5eb2bc73ca2e1befbb643fcc5cd4d381dbbf404acf03bc12395393809f9` | `acadca139583aa5d7e7df3328762f143328979d8fc932eedf613dd8a114c18dd` | `7f513d9273e9182884de2e4f688030adc1a18c6e878d4197a9a25b0c008d6f06` |
| 12 | `chatgpt-zh-CN-095` / 1 | `8119036dcc03148e6bdadf5c5e5f39a1b01d1175b4875ff04ce9591636e3e84b` | `2290aa2fd288059787349b98c12451235a9bff38492d5d0f9ada6487f8e6fd9a` | `cea80c8f70145d4eec3c1d2df3a21eb4f3dde9a19344b2451473cd87ed8b343c` |
| 13 | `chatgpt-zh-CN-060` / 1 | `10e61d7f50095845bd2e313add841500b189bb7ddda6c3b7fee248f8cdc53a89` | `d482e93990110a85314284c042d2988f83ffdfc1731f94a7f035d3039d4c064c` | `d867c88b715288a2bb9ff5c57f8d95bb7e5b59f320ce3d6c4a0fb0b997bb61cc` |
| 14 | `chatgpt-zh-CN-084` / 1 | `c9ecfeee2bb8e450f8f30e38b997cd663b0d904021299d5cb400796e1b43eb55` | `9eb066be62d3428fb2530de5c2cf221a7d4366d852b46f54f0bafa6e99aabfa2` | `9f73ff1808b17f6525adad042e1ce8b5c798979c0d98264e833128bc8cf60472` |
| 15 | `chatgpt-zh-CN-073` / 1 | `9bb5bed860a71bdb4dc9776c9eff2e5f4a40f1ca9851851bfd1619c1793970be` | `1bee6181a8c3641a3430e01739fb15101f29aba82ad3a77de2246bd724634363` | `a7cffd8c16a6adf5ba22dce92424843b374873d20248b6b27d908737a08e3c56` |
| 16 | `chatgpt-zh-CN-022` / 1 | `94311530fc64ba2d3f5d25e60f68df4d37248d255ecde743214d22d786f70f40` | `d897b4b8f1cf9969d99686579b92b7a524fabf5054caa48649bb2f1880fc31ad` | `788139b9f5663fc581a104aaf70020227d86d1ae8f60335a56b5c4fcbcc4ee1c` |
| 17 | `chatgpt-zh-CN-095` / 1 | `9951ede236291e2db0beaa868159e101bc2983f9754c587c3ab3954fa26cdfbe` | `1b4ffc02fc8434d2bc70c1077c315d25115e1714fb45e98030ca063d5c508949` | `67c86e76b913ca1382bbfc8fcf58bcf97fb13900ce81672a205b1fd6c38f605a` |
| 18 | `chatgpt-zh-CN-093` / 1 | `3342ff17a8b087b5d5a2a3c03d3fbcf4197eafd943c65a05c62c43df0cf33cf4` | `e05f4cfd3fedd64c099398d8c10b2008ee97cfb153b2d154dbbfd622e7f13ae2` | `8530929facd9195457bed0c264afc3825600755a13216821ce2715b06ac91d49` |
| 19 | `chatgpt-zh-CN-066` / 1 | `4991323de780ed74be6286cb07f2b1cfae1c03d27aa80ff864a151782bd293de` | `6bbddaa61760331ee817dd9447c2201d4b1aebaa2d01ed94cce7084287b8a2e8` | `cc6b3eb7274b15c297961e12fcafa8df5c2cffa7aa87f2a0b6e9f91cf751ea01` |
| 20 | `chatgpt-zh-CN-071` / 1 | `c71ef831003d93f55e7ffb503aadb883797e574b21d905caa42c783cf02ff683` | `106355f0bf6dcf50bc7120adbfd2e2446ab06e0e974ef3499dd818b6d0c97307` | `c7733c44f3765d7ed439d3ce19c1aec14971e107f839596d8531a6ee8d393b77` |
| 21 | `chatgpt-zh-CN-073` / 4 | `7d33ffb1904495008147b115fbace5f82640e209c492b13f406363a61837bb55` | `1b5471f24ad710082bdfe3e7dae5bbf75fec5482b1cd0913909a16eafc2d47bf` | `5a993beb16e06e452af96b9647efaaa95db12a615b6350c10c4743dc91d1d95e` |
| 22 | `chatgpt-zh-CN-093` / 2 | `3e8e4ee1071772b796cf0e467f4a2cc8065e866385604116a6ddd3d0b07ee59f` | `4a51d4e086bc4ced0078b3883a4fe47fc014387b9cb48091372a4ff5406326e9` | `92aa200bd94aa6daf1a115c425ddb866c2074c913cd2c10cbafb14591cd434d3` |
| 23 | `chatgpt-zh-CN-076` / 1 | `8335626ef100c20d927f52d02c60850eca7b0e9d4c097c796484529a7f3dd3c9` | `4ce5aff6dcabf901774d497f2ba8a9ed5f775360452dcf212537fa0d37858d57` | `2360c6b863c3dbfacc1676673631f8beb0240be4f209c06d904dbff55eebc6ec` |
| 24 | `chatgpt-zh-CN-084` / 1 | `c0af88c4644c5118003126a32219fd786b47ae719f267d9b22cbc4954628ee0d` | `54f1084bf7d560dc322b0e7bfff266273a423936971cbc494be5cd1a9fa0f4b9` | `fed1622b71f69e0d34143044a0510a63d059f2c7f1076d6abb4e613e7cbe2db5` |
| 25 | `chatgpt-zh-CN-062` / 1 | `544c86d9189672ad1008bed23999c977e1013042cb5d3d30a145b0efb6bcf58c` | `48d184661b7bac5aa2dd1fca94495f141238663608cadb0b29bfb399ebca4617` | `237426114ef4ef97dde944dd3b46ad666d211449c4b3d5cf39448d7359c98430` |
| 26 | `chatgpt-zh-CN-091` / 1 | `37854cb2a8e7ef640129566162422472821faadcbab8dd2a7514513d40eff004` | `41c5502012c19902d7701d39a00e8f92d59b9d948d54d2832da2f5a9d3be5765` | `557e22000f48c4653125341b625a0adf0cc389a7e922b252fd94f862ec0e4df6` |
| 27 | `chatgpt-zh-CN-087` / 1 | `02e399c4e8b9895689676f976ce052da6d6efa6f6bed3c7368314a47e3314864` | `be6c31809715e6053f14ac42be341ac690fd1a8ea2063bee56e541da138109f6` | `918ce62a3bef5bd40979f3c4f33a7f450c68703e40a61eb68b5b3960ea48434e` |
| 28 | `chatgpt-zh-CN-064` / 1 | `b8dac8aa9f02e71bd0b5dda8f6e26706ff22e19c0a3149aae53946b2b10f864a` | `420eac44995243fc06468d22058b60de7f09619f484215fe5a4819dd8fde088d` | `ee21e2e45098d1a7a1ee7e0b7a873aa22dde9e9b8c6bc658f52bc6a268061669` |
| 29 | `chatgpt-zh-CN-076` / 1 | `b536e09618906a025e579d4715c3218dd4cc32ba4b1a4554d8dd6e582a7f8ed8` | `24bf339f344077b37be88c17d0b9a45b6a5d77785436f2d5eb31021f83da1352` | `0ef6172b16c14043211a1e39d925055ce758c3801585d83ea95b40bc4db094d4` |
| 30 | `chatgpt-zh-CN-077` / 1 | `f2d3e578640d2a9522a9667b8a203e6a14d60509df1e5c04ad54ca14a6c3d8bd` | `1e60c8b568ff9aad5e3048ca16fec987a1dc29a4c95a408a85c2126f00d33d54` | `fc2c47b37393af5ef6320998ccb8022ff613d8a5f6886ed73054272bc0b0cc65` |
| 31 | `chatgpt-zh-CN-038` / 1 | `3cf064a34e84e48dc66ffdf9277fea2b2c9fdc52d0b5dd7d4de506fb8eeba4a5` | `22c50c9700c84228b900a1a08e72ad0008bb4073373e81bd311520f2756775d3` | `7ba821600a666db463a55d3d83bc271fa44c01b1da297c63be8c756e78f8a4c7` |
| 32 | `chatgpt-zh-CN-079` / 1 | `7d052c1b96c1d537cfede56c69dc92684344172ff03ef2bc87c33d2271c5d36c` | `aac2bf83587394167c475f2565fa918a4abb8256faee12b3e874cdd73e58ac92` | `364eecb626daaf5cfbe918446c661ed108634496d867c11b3d8ed309bb66fac1` |
| 33 | `chatgpt-zh-CN-078` / 1 | `0d0ba363e0214a23116f0d4e6e016968a31412674970839d0caa7957e17b1ee7` | `a038ca66867d8cf0af375367824455d7deb4e52306bb3c083084349ac49cdd53` | `4f2efe371b5eda38eb672278d2d8a7c78f621233618a3257bbf4c181fea945bb` |
| 34 | `chatgpt-zh-CN-087` / 1 | `9edc5cfdd586954d36a2851147eff163cf3e71aaebf3c3499a1a3934245b6a5b` | `96f26e4de572bdecf0d7df22a71f0e532f89d08ee85b64ebff11dbb724a61c03` | `0f78350bf845ce3938d1ea0bb8f4e1fcf96d20c13043670a089d14ab8134bbaa` |
| 35 | `chatgpt-zh-CN-038` / 1 | `b01eeb7a552c865ef4333be351060487e835185b1345b6d378e26f4e46c46b9f` | `774e1ab467290571a374f91275e7c65f9ff806203bb425b74e52bc8e60453938` | `2d2acd8a0da3da97efb9d10fb6186dae6e7af887acc317def7f562c07657742b` |
| 36 | `chatgpt-zh-CN-043` / 1 | `27cf24c2eb872b60acadfd57f3a39fffdd3bb01ef35880cb640a6724864b6b6d` | `ece00e3429cd2139c00a967eb2d596bac6f4a6240fc405b2c76591fdac0c78f0` | `c589ecb07deb2ad42b9106d356bf9ee1941a4dac8ddf82f692ed12a1e1f8271e` |
| 37 | `chatgpt-zh-CN-086` / 1 | `43668bda4143e7107f12dc3b3d9a49a1b15f96e1ba1c93c1a6a464b7fbfabbd5` | `56637dde6e01ac385649b78fb79a9231608bedd1bd2fbd6638fbef4db4ca37ac` | `90ccb97350b34de0053173df56b3982ad575844349e4d24d8ac5e64fcbe6e628` |
| 38 | `chatgpt-zh-CN-064` / 1 | `9f1184cde64388824a4d5cb19ee5938b3fe75ce5b5378ee2475552b8da6dcbe4` | `8035c7be02ee4bf7de24a41a37f038fa012de8092c74a881ee51e3c9014ac708` | `a56a19377d050601925e7e4edc2920985366610e309e040452fe2b810b6df5b8` |
| 39 | `chatgpt-zh-CN-038` / 1 | `6c15e82b42de1a7fa6b2984144570d2ded12f1b7df86e15a82fb54226be487b4` | `f301bb0a91a855aa35eea04684f77b7d417989a26b76d93cee449f2046b016e8` | `434be1c540044c1a0521aac81abd8c0d0bf14deb27b63501c7a6ae95fe56b598` |
| 40 | `codex-zh-CN-101` / 2 | `d55a972d3019079ff8b2494eee938f8c90c8b66dd7e365049f2ea4c6a54592fd` | `21af609e45474fc61752b45ce1ac9b0e23560bc3a95cad2b0cfeef2aca1c40e4` | `e888488f4fa5079ab96b6ce47a823fcf5d96156bb0cd3bfa776a14e5ae90ebc8` |
| 41 | `chatgpt-zh-CN-076` / 1 | `69bd18d0702cab7d9f3a9a4e1fb20f316cbefc518d0e804c7e753a538bd15bbb` | `db81372714229c180ae62806951b153231261d786ed451f2275c82b952bd1645` | `217e451395dfdcfcfcd7dde6619824da5af36c21c2bdd11dafe740a3546b09e3` |
| 42 | `chatgpt-zh-CN-066` / 1 | `30f0008d41be96f888cf08aaa8b7cf9101b93d1438ad17d8838016f74fc263b6` | `21cf69052365689cc570660daf96ce6867459bc2a128ea2f4561c6ae04a77bfc` | `ae422877d1daebf8d910a21a7b93890841ccb4b6eef36651243749e0593122a2` |
| 43 | `chatgpt-zh-CN-043` / 1 | `272aa1d0fb5c22f687b747955f1927a78be8ad0f19169096cb0437e9f7fb1b45` | `d2d0d76292a2960b81a5ccbe1600678aaec207d5cecc8089e8f3bc051f68b019` | `9efc949fb31f1ef36f614210f0c4850d9ea8ff9ab2aefb7c4e5255405adf5384` |
| 44 | `codex-zh-CN-101` / 1 | `36017dd3a399ae8f75dda4e8715184ad70cd865ef4bc043aa0b660e352d66ceb` | `b1de598184bf07966f5187a1a10ee631103bf3c77cdedb0a763489bd6a305966` | `8a67b6f3f4ff25b9a4a251698eacd05157d3a3b9778febf6b42a191bba1a4ff0` |
| 45 | `chatgpt-zh-CN-023` / 1 | `c58e1f16eb682643adc1d6a74502920aa1700b02463eca04f26949a0a6fd0b9d` | `216210f127959357746e578adcf29f9c6bf0337af6c1c3276391c5816c9c7c85` | `a70a71a8c86f9647179db903ab65222a5c04b2f7420d35ad0e5e1abfb6e00ac2` |
| 46 | `chatgpt-zh-CN-066` / 1 | `baeefa9cc4fcf4983062a2012ebdf4940357d7084333bf470a27a7d00f6e1a73` | `f4a64e3307170d155b79597ab198346fc9938a16351f5ddd48c8de3682ec2c19` | `41a3d8cb732f1646a952d1d2b435388275431923cdd200a74e21f9cd0b59616a` |
| 47 | `chatgpt-zh-CN-064` / 1 | `57d52ce73fb1eb5d02a6889de1604bdd9e0edd8617d507a575acf401c228c1a7` | `7b0c733e12c2760e41a9450afa349f022b6d81c6f2c3bb56b27fed3c0065f3fe` | `c70771ee77659997b1ae60e5e14846802902357649a8f17883e3e3af9c06091d` |
| 48 | `chatgpt-zh-CN-051` / 1 | `0b494da11a9af83183ed913e3c72f4bd8e9a7b7a9359a3b5d66a1abbf6145363` | `bc6accf37fefd0ccfb0342557141b8c4545d83d842f604c079668cec318fe616` | `ae92d6f16364803f27d086e05f2f453afb13deb3ea55462c3ab856e26f08a3d8` |
| 49 | `chatgpt-zh-CN-073` / 2 | `67c5adf783fd88accf098042728568e8c9ad3e2a04fb390ba147678a38a2a823` | `c282d97c9437ff2a74a23af0732e285cf2fb32bb1ac6b57b7e18324152ca868d` | `c52327938b0056927e4875a47eaf6d51df71480ba976eb76ab1cd88a819af505` |
| 50 | `chatgpt-zh-CN-087` / 1 | `1e1ec2ae02d56739bc7491c64cc3d1d3e269423f22566d2a822b06c35c9470e3` | `0ce9f01c7816f91ca2aeca7357fe437586be994c23a81b75fe2b1a70ef649a99` | `199c513774991fe89a36563a1da80e7cd4a0717934b9483a2ed369825d07777b` |
| 51 | `chatgpt-zh-CN-095` / 1 | `bbebc94da105910fb6f002a31a97f859c47202417cba4a0a60d6b1093e731c5c` | `5a5aea80bd46b4957107833524000d590a8e828a30e6c6a2a28d4d8a2d1da003` | `0dffda5895217db373025c7d23e894d5c72931e1ad50a4333a0debbc3c2bf2fa` |

## 交付边界

审核完成，停在 `before-formal-learn-docs-qc-record`。仓库内的正式 evidence 落地与记录由后续授权阶段执行。
