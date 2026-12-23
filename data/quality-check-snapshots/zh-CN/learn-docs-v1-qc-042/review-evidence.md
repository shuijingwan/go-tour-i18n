# Learn/Docs zh-CN 独立复审 qc-042

| 正式身份 | 值 |
| --- | --- |
| 项目 | `shuijingwan/go-tour-i18n` |
| PROJECT_HEAD（交接提供） | `1c69df63` |
| 角色 | Independent Reviewer |
| REVIEWER_SESSION | `chatgpt-work-zh-CN-full-rereview-20261218-001` |
| FORMAL_PROVENANCE | `gpt-6.2-sol-high`，沿用本会话已确认的 GPT‑6.2 Sol 高选择器身份 |
| Locale / package | `zh-CN` / `learn-docs-v1` |
| Package authority SHA-256 | `e74cc7d6cad413ac99c0a440118e709a4b7438eef5a022200778c97aeaebf1d6` |
| Package scope SHA-256 | `19cca3742fc2b55984c00c8d06e0fef6c085c97bbe133ef198dbfa29cdc82e8f` |
| SNAPSHOT_ID | `learn-docs-v1-qc-042` |
| SNAPSHOT_MANIFEST_SHA256 | `7e06dfa7d25e398af25f3b1700dfc74f9dfbf7c475095df87b4533b44998fe18` |
| PREVIOUS_SNAPSHOT_ID | `learn-docs-v1-qc-041` |
| PREVIOUS_SNAPSHOT_MANIFEST_SHA256 | `6f46773c26bb52d6a68b4d9aeb091a9076dfc92c89e275888be31aa603956794` |
| Reviewer Bundle | `zh-CN-learn-docs-qc-042-reviewer.zip` |
| BUNDLE_SHA256 | `2df170bdaf697642910a1548f5fcd44766e2f43b69cc504b626ed30ad6dda905` |
| BUNDLE_BYTES | 2379380 |
| INPUT_IDENTITY | `46e16c0142b3dede07dfb609ab53014cd32da7806f3d1f3f358bc3990c2a256c` |
| GLOSSARY_SHA256 | `8274adcbf02829356d814a6bed6b77bf9e4508d850c0eed7efabd1fcbecbe54c` |
| 语言策略 SHA-256 | `42e7081387691e93dc3547f2fc3b3d40a945435b97403f23c22909fbe3b73ee8` |
| 修订批次 | `codex-zh-CN-104` |
| Judgments SHA-256 | `94848390b9a0cabdbf130f917871c1184692417147f997edf0302cfcb7ba7bf6` |
| Judgments bytes | 9284 |

## 输入与复审范围

采用维护者随交接提供的 CURRENT PASS，并独立读取冻结 Reviewer ZIP 的全部 77 个成员，核验 CRC、UTF-8、76 个 inventory 条目的路径、大小、SHA-256 和有序 Input Identity。Manifest、工作集、批次中的原 finding 和本会话 qc-041 judgments 逐项一致。词汇表和语言策略与 qc-041 已读版本逐字节一致。

两个 Snapshot 完整 membership 均为 51 个有序 Page。继承的 20 个 A 均与前驱的候选身份一致。31 个待审项均匹配修订批次、前驱、完整英文 source、当前完整中文 candidate、protected input、validation 和 attempt。审核逐页对照完整恢复候选、英文正文和原 finding，并检查缺陷同类实例以及独立语言问题。

9 个 attempt 2 的 index 为 4、8、11、13、19、25、36、39、47。核对当前文本无尾随 ASCII 空白。与 qc-041 对照，HTML 标签/属性结构及 Markdown 块层级、链接数、inline code 数和显式换行数保持，逐页未发现这九项空白修复引入语义或结构退化。29 处、76 字节为交接中提供的修复前后计量。

Markdown 适用 `LANGUAGE_DEFECT_EXHAUSTION.md` 中的 Goldmark AST 和当前渲染合同。以本地 markdown-it CommonMark 与 Pandoc CommonMark 核实星号定界行为。当前页与英文源比较，10 页共少 34 处粗体，逐一确认均对应正文中的字面星号，定位见各页 findings。两条机器段落链接线索均在 index 30，第523–526行源、译均解析为两条有正确链接目标的列表项。仓库渲染或正式记录由维护者阶段执行。

### 正式规范

- `AGENTS.md` · `a9f0c8fb15b0398b6274be6f11ebb1dadfd442ebf9b06e889ee201764567c4be`
- `docs/CHATGPT_LANGUAGE_GENERATION.md` · `1b212770ad8e8459ca1a04139354f156c239da440b765ff8bff178dd0e3b4e55`
- `docs/GLOSSARY_REVIEW.md` · `64ca9879769721049c8c6583d0946b1f18e78e7c6b406d9f7fb99494cf7d9a5b`
- `docs/LANGUAGE_DEFECT_EXHAUSTION.md` · `fdc1e955f847463f6ab661360aa3e50f193db74e3e6b95d323ce022e8f90d071`
- `docs/SHARED_TRANSLATION_UNIT_LIFECYCLE.md` · `6953d066e033e2ee3d8a29e5e7baffb75759dabb62c81fd871d8f9f1cdf93e2e`
- `docs/TRANSLATION_QUALITY_REVIEW.md` · `16573d7efaaef80040180dcc61423e4037d71f51f86766c7cbe12209789d3011`
- `docs/TRANSLATION_TASK_SPEC.md` · `408be778d5ea535a6fbad479f47d38bd6cc37694e9bf36e5a8165e2fc8102dd3`
- `docs/WORKFLOW_HANDOFF.md` · `7f596cc7b1a23bca0a01138f6b3aaa0c432bd7eba1c6a02455c13cb4b7e4e83a`

四份与前驱相同的规范沿用已核实条款。补读 AGENTS 与共享生命周期中的 Reviewer 模型和角色配置、翻译任务规范的 current source-owned editor 边界，以及交接中相关规范的变更与 Reviewer evidence 格式。

## 结论

| 覆盖 | A | B | C | D | 缺失 | 重复 | 额外 |
| --- | --- | --- | --- | --- | --- | --- | --- |
| 31/31 | 20 | 11 | 0 | 0 | 0 | 0 | 0 |

原 finding 页级关闭 30/31，部分关闭 1/31。原五个 C 级 Page 的记录定位修订均核实完成。Index 7 仍有粗体残余与一处既有测试范围歧义。Index 49 的反馈条目已修正动作指向，但对公开资格仍有局部范围偏差。Index 51 的七处辅助功能名称均已翻译。

### fuzz.md 粗体观察

第28、30、81、442行四处观察均确认。英文均生成 `strong`，中文保留字面 `**`。全页同类检查另发现先决条件第36、38、39、41行四处。第118行原斜体已经恢复，当前共八处不同位置的粗体残余形成 B 级 finding。

## 逐页证据

编号为 Snapshot stable index，行号从对应冻结文档第 1 行起计。每页列出前驱评级、原 finding 关闭情况及最终评级。

### 02 · A · `_content/doc/tutorial/add-a-test.html`

Unit ID `393fb67915a49876749590fd6480c9a3482597a9cebdd61e72c9a5f3d1449e2c` · attempt 1 · 原评级 B · 原 finding 关闭

第45–46行将 `with a name` 写为「传入一个姓名」，与第50行传入字符串字面量和第48–49行 `name` 用于构造正则相区分。复查空字符串测试、两种断言失败条件、`go test -v` 和故意破坏返回值的示例，未发现同类误指。

### 04 · A · `_content/doc/tutorial/compile-install.html`

Unit ID `ac96ff288b73304d3c61dcee7965ec6e2ff3da2d71518b9b952b44af38ec8a22` · attempt 2 · 原评级 B · 原 finding 关闭

三处 `shell path`（第102、130、153行）均准确说明为 shell 可执行文件搜索路径，与 Linux/Mac、Windows 各自的 `PATH` 命令及 `GOBIN` 场景相符。核对 `go run`、`go build` 与 `go install` 的区分。第162行变为空行，HTML 段落与导航顺序保留。

### 06 · B · `_content/doc/tutorial/database-access.md`

Unit ID `36346dcd0f2901eadeb8f4ec8c70dc4c0e709457e72ed30880c9e471e18c398a` · attempt 1 · 原评级 B · 原 finding 关闭

第580行 ` _不_ ` 已恢复原文否定强调。核对 MySQL 建表与驱动、连接句柄和 Ping、多行和单行扫描、`Exec` 与完整代码。单行节英文源本身把错误返回点写成 `Rows.Scan`，紧邻清楚列出 `Row.Scan`，该拼写在译文中按身份保留。本次检出的其他强调失效仍在。

**Finding**

同类残余，粗体结束标记失效。英文第34、40、42、43、90行分别以粗体呈现 `Note:`、`An installation of Go.`、`A tool to edit your code.`、`A command terminal.`、`Note:`。当前对应「**注意：**其他」「**已安装 Go。**有关」「**用于编辑代码的工具。**任意」「**命令行终端。**Go」「**注意：**在实际」。终止标记前为全角标点、后直接接正文，CommonMark 输出字面星号，削弱注意事项与先决条件的视觉区分。修订限这五处粗体与相邻正文的边界，保留链接和结构。

### 07 · B · `_content/doc/tutorial/fuzz.md`

Unit ID `0ecf62b07a368ffb8b06193d58be2c23e812fcbb51bf4f5810c67ef31107d3ff` · attempt 1 · 原评级 C · 原 finding 关闭

原 C 的三个定位均关闭。当前第118–119行正确指明 `stringutil.Reverse` 位于 `golang.org/x/example`，`_注意：_` 的强调已生效。第275–276行清楚说明通过 `f.Add` 提供种子输入。核对两轮 `Reverse` 修复的字节/rune 差异、通过有效 UTF-8 判断错误及完整示例。四处被报告的粗体缺陷均确认，另有四处同类残余。

**Finding**

① 同类残余，粗体结束标记失效。英文第28、30、81、442行的 `**Note:**` 在中文对应「**注意：**其他」「**注意：**Go」「**注意：**对于」「**注意：**如果」；先决条件英文第36、38、39、41行的粗体条目名在中文对应「**Go。**建议」「**用于编辑代码的工具。**你」「**命令终端。**在」「**支持模糊测试的环境。**带」。8 处均由全角标点后紧邻正文导致未生成粗体，并显示字面星号。修订限这八个粗体边界。② 新发现的既有局部测试范围歧义。英文第301–302行以同一文件存在其他测试作为条件，`go test -run=FuzzReverse` 用于只选择所需测试；中文「这样会在该文件中只运行模糊测试」把文件限定转移到命令执行范围。读者可能把按测试名选择误解为按源文件筛选。修订限该句对 `-run` 范围的解释。

### 08 · B · `_content/doc/tutorial/generics.md`

Unit ID `044093be1c7e66e84990fe9a66555c6915d8b7218335291cb5cc6badb6888292` · attempt 2 · 原评级 B · 原 finding 关闭

第192、195、197、341行四处类型参数、类型实参及类型约束已实际生成斜体。核对非泛型求和、`comparable`、类型联合、推断、约束复用和完整代码。三处尾随空白修复未改变代码与段落形态。还发现五处既有粗体问题。

**Finding**

同类残余，粗体结束标记失效。英文第21、25、27、28、68行分别以粗体呈现 `Note:`、`Go.`、`A tool to edit your code.`、`A command terminal.`、`Note:`，当前对应「**注意：**其他」「**Go。**建议」「**用于编辑代码的工具。**任意」「**命令行终端。**Go」「**注意：**对于」。CommonMark 解析保留字面星号，五处提示和列表标签失去粗体。修订限上述五处粗体与后继正文边界。

### 10 · A · `_content/doc/tutorial/govulncheck-ide.md`

Unit ID `019f0fdcf18ddaffbb42b88a1cd2aae11f9e7f8dddcb0f16916113933357fa5f` · attempt 1 · 原评级 B · 原 finding 关闭

第24、76行的句点在界面命令引号之外，第35–36行使用普通名词「语言标签」，与 `language.Parse(arg)` 的调用相符。核对 IDE 步骤、快捷键、诊断范围、图片说明与升级步骤，相关界面词保留。

### 11 · A · `_content/doc/tutorial/govulncheck.md`

Unit ID `1829c72166fe3d16154c3f36be4e436b51e8d5ff1725c426d2564bf6a4c44275` · attempt 2 · 原评级 B · 原 finding 关闭

第9–10行将直接和间接调用的对象写明为有漏洞的函数，与第195–203行受影响和仅供参考的判定一致。复查版本关系、终端输出解释与升级验证。第二次尝试去掉第215行尾随空白后，下一行 `Parse` 仍在同一段落。

### 12 · A · `_content/doc/tutorial/greetings-multiple-people.html`

Unit ID `b49a0f38f79787a87a714c55b10e2987434ebdcd78c2c1cc0480e46523893493` · attempt 1 · 原评级 B · 原 finding 关闭

核对第59、61–62、78、85、153、156行。姓名、问候消息和格式串均用普通名词，实际 `name`、`names`、`messages` 仍按示例中扮演的角色出现。映射键值、空白标识符、错误返回和兼容性叙述均覆盖。英文原文称新函数接收多个 parameters，示例展示的是单个切片参数。该表述在英文源已存在，无译文新增偏差。

### 13 · A · `_content/doc/tutorial/handle-errors.html`

Unit ID `66264496c6d846fefd6419e37c58df366152af07523cdd1f81088c8839f0e5ec` · attempt 2 · 原评级 B · 原 finding 关闭

第101–105行分别说明 Logger 日志项前缀与输出标志，实际字符串 `greetings: ` 保留，不再把 `log` 写作前缀。核对空字符串条件、错误返回、`nil` 分支和调用方输出。第58、63、83、130行尾空白消除后，链接、段落和代码标记保持。

### 15 · A · `_content/doc/tutorial/json.md`

Unit ID `b49d8e873a0f66f6803077eb534583a155d2bd209a032d7c00fba8fea856da5c` · attempt 1 · 原评级 C · 原 finding 关闭

第147、152行明确类型断言和类型选择针对接口值所持有的具体类型，第208行说明取得 `f` 持有的 `map[string]any` 值。核对标记与导出字段、通用 JSON 的默认具体类型、指针与切片分配、流式 API 和自定义编组，未发现底层类型与动态具体类型的其他混淆。

### 17 · A · `_content/doc/tutorial/random-greeting.html`

Unit ID `0895c1f2bf020716e82386c738f1b63ff49194250cf4cf254f9cf346a453fc10` · attempt 1 · 原评级 B · 原 finding 关闭

第63–65行描述生成随机索引后访问格式切片，与 `rand.Intn(len(formats))` 一致。第120–124行正确区分日志前缀和 `log` 包。核查三格式、非导出函数、空名错误、打印分支及导航。底层数组大小的表述来自英文源自身，本轮译文未扩大该说法。

### 18 · B · `_content/doc/tutorial/web-service-gin.md`

Unit ID `c3dfdb3d129df54ca09e79e21054c0afa5d3ec1bbd4e6cbeb227476bd8dcb0c3` · attempt 1 · 原评级 B · 原 finding 关闭

第135–138行说明默认字段名保留首字母大写，第239–240行的「名称」「结果」均生成有效斜体。核对启动、路由、GET/POST、绑定、状态码与完整代码，发现五处既有提示和列表粗体缺陷。

**Finding**

同类残余，粗体结束标记失效。英文第30、40、42、43、45行的 `Note:`、`Go.`、`A tool to edit your code.`、`A command terminal.`、`The curl tool.` 均有粗体；当前对应「**注意：**其他」「**Go。**建议」「**用于编辑代码的工具。**任意」「**命令行终端。**Go」「**curl 工具。**Linux」。CommonMark 将五处定界符显示为字面星号，影响提示与先决条件术语辨识。修订限这五个定界边界。

### 19 · A · `_content/doc/tutorial/workspaces.md`

Unit ID `b1d98230ae3df4fc789951b9434cebc92a097caf92e0493eb7d4e81f3135ea7e` · attempt 2 · 原评级 B · 原 finding 关闭

第272–274行明确在目录不存在时移除 `go.work` 对应的 `use` 项，并准确保留 `-r` 递归行为。核对两个主模块的解析优先级、本地模块新增函数、正式版本要求和 `go work sync`。第二次尝试后的列表和相邻块完整。

### 20 · A · `_content/doc/database/cancel-operations.md`

Unit ID `d799614a9f1efd848505c615a88f2fb0f092ac22f743b3da042e12de1127fd8b` · attempt 1 · 原评级 B · 原 finding 关闭

第58行的 `_任一_` 可被解析为强调。核对上下文派生、HTTP 取消传播、五秒超时二选一、`defer cancel()` 和资源释放条件。

### 21 · B · `_content/doc/database/change-data.md`

Unit ID `710755b7111a6d99c424ec6d345cbbe68672a3dab3ba998432cd28fd258b42ce` · attempt 1 · 原评级 B · 原 finding 关闭

第94行明确 `Conn.ExecContext` 在已专门取得的连接上使用。其他方法接收者、非查询语句选择及参数占位符均匹配，另有两处既有注意提示格式问题。

**Finding**

新发现的既有格式缺陷。英文第42、51行分别为 `**Note:** Parameter placeholders` 与 `**Caution:** Don't use`，中文对应「**注意：**预处理语句」和「**注意：**不要使用」。两处均由结束标记前全角冒号并与正文紧邻而失效，页面会出现字面星号，尤其会降低安全警示辨识度。修订限这两处提示与正文的粗体边界。

### 22 · A · `_content/doc/database/execute-transactions.md`

Unit ID `d61aeba25412a5486456e3e5f2d3910e0bf27381f71b37eba29853d462174a1b` · attempt 1 · 原评级 B · 原 finding 关闭

第60和80行的「一种」「不要」均重新生成强调。核对 `Commit` 成功和失败、回滚结果、事务外调用的风险、原子更新与示例的延迟回滚顺序。

### 24 · A · `_content/doc/database/manage-connections.md`

Unit ID `e1fb550acbf722fc3146f3acdf97ea9fc2a9bb5bfbef7742a40e0a02090d56c2` · attempt 1 · 原评级 C · 原 finding 关闭

第13–14行恢复 `one operation at a time` 为「同一时刻只能用于一项操作」。核查连接返回池、最大打开和空闲数、连接寿命及专用连接释放，当前译文未把时序约束写成单次使用。

### 25 · B · `_content/doc/database/open-handle.md`

Unit ID `872da6c618956d7ff25dbe8db7d898808b6a78fc1b91244ffcda0f59ce2b1983` · attempt 2 · 原评级 B · 原 finding 关闭

第193、197、198行均以「机密信息」说明通用数据库凭据，示例用户名和密码符合其范围。核对驱动导入、句柄与连接、延迟建立连接、Ping 和关闭资源。尾空白修复后的当前段落完整。

**Finding**

新发现的既有格式缺陷。英文第22、74、88行分别以 `**Note:**` 引出专用连接、避免直接调用驱动程序 API 及凭据存储。中文是「**注意：**也可以」「**注意：**作为」「**注意：**务必」。三处普通文本紧贴粗体结束标记，CommonMark 不生成粗体并显示字面星号。修订限本页这三个提示的标记边界。

### 27 · B · `_content/doc/database/querying.md`

Unit ID `21946bff61d8f7c52c444edcd122ea398ba80574a8095c37befa936541a9cd4c` · attempt 1 · 原评级 B · 原 finding 关闭

第127–130行明确列值写入传入指针所指向的变量，第140行说明切片保存查询返回的行数据。用 `Scan` 示例复核单行和多行行为，核对可空列、类型转换和多结果集。安全提示仍有一处既有格式缺陷。

**Finding**

新发现的既有格式缺陷。英文第26行 `**Caution:** Don't use string formatting functions` 对应中文「**注意：**不要使用」。全角冒号后紧连正文使粗体结束标记失效，CommonMark 输出字面星号，安全警示与正文的层次变弱。复查本页其余提示，第59、164行有明确边界，粗体有效。修订限第26行提示边界。

### 28 · A · `_content/doc/database/sql-injection.md`

Unit ID `ca5a4ed9af214836a5b317eb6961c46caa4daf529a5434b12251e58b94b36b16` · attempt 1 · 原评级 B · 原 finding 关闭

第5–8行注明绑定值由调用方传入，相关函数负责接收。核对 `?` 与 `$1` 的占位符区别及其后说明。代码示例中的英文警示未出现在本次开放语言输入，当前专用警告段以中文呈现。

### 30 · A · `_content/doc/modules/gomod-ref.md`

Unit ID `61c3a8166079f2411ded5981623c0e2c7945ee164f8ac11b17d4f956b214174b` · attempt 1 · 原评级 C · 原 finding 关闭

第440–441行明确保持调用方用于导入被替换模块各包的 `import` 语句，例中 `require` 和 `replace` 的左右身份保持。与第489–492行互证。逐节核对 `module`、`go`、`toolchain`、`godebug`、`require`、`tool`、`replace`、`exclude`、`retract` 和 `ignore` 的版本、适用模块与示例。

### 31 · A · `_content/doc/modules/layout.md`

Unit ID `1f0b19526793895c0674f7c3c1e0dafd9f37247b4aa215d0e8be1c0b8c79de8f` · attempt 1 · 原评级 B · 原 finding 关闭

第29行普通说明已完整译为「本文示例中的文件名和包名均可自行选择」，第49–50行恢复自然的举例引导语。对照包、命令、`internal`、`cmd`、模块路径和目录树，示例中的技术身份和布局区别保持。

### 33 · A · `_content/doc/modules/managing-dependencies.md`

Unit ID `82a1f9b16b20d60a538c1873daf9afb5c446aded1d2bff16e3b5650ed6bafb1e` · attempt 1 · 原评级 C · 原 finding 关闭

第521–523行「其中」明确回指使用工具的当前模块 `go.mod`，`require` 的对象是定义工具的模块。第140和159行的「前缀」「描述性文本」已实际生成斜体。复查依赖发现、版本解析、替换、工具指令的版本条件、代理及私有模块范围。

### 35 · A · `_content/doc/modules/publishing.md`

Unit ID `5ee7bd778685db6b3885a35a607b0af28a81437f1677a05fdf55b659db33212f` · attempt 1 · 原评级 B · 原 finding 关闭

第20–21行将 `high-level` 对应为整体工作流，并指向包含发布环节的概览。核对版本标签不可更改、清理依赖、测试、推送与模块可见性步骤，命令及参数保持。

### 36 · B · `_content/doc/modules/release-workflow.md`

Unit ID `886f502d9e4128efdf2e9582a3ec0cc0c0cd99e8135ecd7bb4452a1bc759894e` · attempt 2 · 原评级 B · 原 finding 关闭

第197、222、246行三类版本术语均生成斜体。第201–204行准确将传递依赖项升级限定在补丁版本级别。核对 v0/v1 兼容承诺、版本递增、主版本模块路径和重标记条件。第二次尝试使第42行成为无尾随空白的空行，原列表层级保持。

**Finding**

新发现的既有语义缺陷。导言第5–7行 `This topic describes the high-level steps in that workflow.` 对应第7行「本主题介绍这套工作流中的高级步骤」。原文说明内容为流程层级的总体步骤，译文表示步骤复杂或面向高级读者，与后面列出常见流程及入门模块的内容不符。核对本页其他 `high-level` 无同类实例，修订限导言该句。

### 39 · A · `_content/doc/security/decisions.md`

Unit ID `fc2d2f432e4c29e9438fbd05a98ef10e50076d18aa8717e60fef48bd12357d1e` · attempt 2 · 原评级 B · 原 finding 关闭

当前第52、72、74–75、79行四处都准确表达 PRIVATE/PUBLIC 轨道归属，与第116行政策分类一致。核对默认政策、弃用 API、图像和重定向例外，九项重试范围内本页三处尾空白删除未改变相应语义。图像体积示例中的数值照录英文源，本轮未改动原有数据。

### 41 · B · `_content/doc/security/fuzz/index.md`

Unit ID `8042e585ed8b19f87a6b95c1e1a71bc43a9ab550e6308731005694a0dd6d061d` · attempt 1 · 原评级 B · 原 finding 关闭

第129–131行已把日志 `total` 说明为整个语料库的输入总数，与条目计数一致。核对覆盖率、构建目标参数、超时设置、种子语料库、语料文件与术语表。两处既有粗体边界失效。

**Finding**

新发现的既有格式缺陷。英文第91行 `**Note:** Fuzzing should be run`、第331行 `**vulnerability:** A security-sensitive weakness`，中文分别为「**注意：**应在」和「**漏洞：**代码中」。两处全角冒号与紧邻正文使结束定界符失效，解析后留下字面星号，平台限制提示与术语表标签不能正常突出。其余有可疑定界的段落均已复查。修订限这两处强调边界。

### 45 · A · `_content/doc/security/threat-model.md`

Unit ID `18ee595e74730a6b822cd823b13063baa820dfdceeadaf41927406ff529314ff` · attempt 1 · 原评级 B · 原 finding 关闭

第34–35行明确接受任意用户输入的 API 是加固对象，抵御 panic 和不受限制的资源消耗是其预设能力。核对环境控制、`unsafe` 前提及各包自身威胁模型，责任主体与边界均清楚。

### 47 · B · `_content/doc/security/vuln/database.md`

Unit ID `a69694fb9c89d47440249dfd760d315586297f634d199b13532ac95cbced201f` · attempt 2 · 原评级 B · 原 finding 关闭

第167–169行准确把 `_stdlib_` 与 `_toolchain_` 作为 `affected[].package` 对象的 `name` 约定值。核对 API 索引和压缩后缀、审核状态、版本匹配和排除条件。第二次尝试后的空行、列表和链接段落无结构退化。两个相邻字段仍有既有格式缺陷。

**Finding**

新发现的既有格式缺陷。英文第187、188行使用 `**path:** a string`、`**symbols:** a string array`。中文第187、188行是「**path：**字符串」与「**symbols：**字符串数组」。普通正文直接紧接全角冒号后的粗体结束标记，使两处字段名出现字面星号，失去表项层次。修订限这两个字段说明的粗体边界，保留字段名、列表和相邻字段。

### 49 · B · `_content/doc/security/vuln/index.md`

Unit ID `ff777d1f41091a8b8269f4787a6aa78f2097263412b0e01ba0c7cdd73fcf6775` · attempt 1 · 原评级 B · 原 finding 部分关闭

第38–39行已准确说明数据库收录数据流水线提供信息所编成的报告。反馈项已将贡献对象改回漏洞信息，但目前把资格收窄为「已公开」。并行复查资源段、FAQ、CNA 引导及严重性解释。

**Finding**

① 原问题部分关闭后的同类范围偏差。英文第67–68、99–101行均为 `public vulnerabilities`，中文第68行「已公开漏洞」、第99行「已公开的漏洞」。同页第119–120行说明已公开披露与维护者已准备披露两种情形均可视为 public。前两处用「已」遗漏准备披露这一情形，可能让符合条件的维护者误以为必须另行完成公开。修订限资源与反馈两处对提交对象的称呼，保留 FAQ 的两项条件和链接。② 新发现的既有格式缺陷。英文第22行的 `**NOTE**:` 在中文成为「**注意：**要报告」，粗体未生效，星号显示为字面字符，降低安全政策链接前提示的可辨识度。范围限该粗体结束边界。

### 51 · A · `_content/doc/install.html`

Unit ID `66832f6ada78270be78ec2f96bb339767eb8df5190f1bd71acbc4ca623ebd527` · attempt 1 · 原评级 B · 原 finding 关闭

7/7。Linux 第84、105、128、143行，Mac 第179、194行，Windows 第236行，`Copy and paste the code.` 均对应中文 `aria-label`「复制并粘贴代码。」。检查三个标签页全部 `pre.CopyPaste` 控件，确认命令、图片及其属性结构不变。核对下载链接、安装目录、命令权限、会话刷新与版本验证。

## 逐页冻结身份

| Index | Source SHA-256 | Candidate SHA-256 | Validation SHA-256 |
| --- | --- | --- | --- |
| 02 | `d5ea155f25736df5051fddc35df81af3600b57700972d8fde4c344345c9a0ca0` | `73d7ee5ebee6867c5282b421ac23acdf76f8df55293a691139e538d384e9958a` | `c72266f652c6b73f0bcdd2ed2ed618c4dfca8adcc6a2c20ffc44df32b821c230` |
| 04 | `207de8898ceffd8fe454d8d94ffabe348b1579dd0c5dbd31cd5625f39291d3a0` | `0d186f90ddbb60b0de65319660b1484ef479a0521cfad47f948c0e0e1d8f7a51` | `1debe9475115542b520aa98501d6f13d59b9f04f7306bc49f8c96249cdc931c5` |
| 06 | `006b82bedadb9fbf37ab24e3e7e09ae8f86abc8870d0b1df45e67b4d6ea337e1` | `dbdfabe4179ac854109f0c810124c9b99af6d6595578ff9d592fcada66d91e38` | `c39c0003b2a0cec55a73b9f83e526392419ab89f721c544558ccb574142ee191` |
| 07 | `91f902e95484e8320b35801d1bb22c12b90f08983a3a269ca373cce96c8cc903` | `2cfd686504a52c560bb155fba527e11073a0807784a7ea5bda0cd2d0ff35b473` | `0e34d8ac3017f5ec041c52f7f92a3531761cae98d0942fce656b9d18af8063e8` |
| 08 | `c15398a80cb69b1b0d486d14bb35ccb2a807a4fbcac6b7bd5319a997513aa67f` | `e06de8748eff643880e440a427c2c554095d95a99c6816f5cd895ea34c343496` | `b5e000f969d0a769c8259d72ca4d0827891ad8cceb699ba900d392878e8caabe` |
| 10 | `b0173a57e407fe2937c85ed434dee7037eee0a9d91f495cb4d43a4e6f7dabd35` | `c5d770334208022cc969234145a1e896faa44f673aa1c95a2ba1d2524a34e9f7` | `d4451ba3d279e3760334291eb1d308bec525cb4c94251e3591bdbf25026f9b87` |
| 11 | `6517f5eb2bc73ca2e1befbb643fcc5cd4d381dbbf404acf03bc12395393809f9` | `c4e411bf497ae7f5da40f128c7fc89deefc475b55c287214a280ab42072de5e9` | `30e1b8627960bd02528dbecb979e29025ec750344f7c8ea9fb88688724f59207` |
| 12 | `8119036dcc03148e6bdadf5c5e5f39a1b01d1175b4875ff04ce9591636e3e84b` | `f49cb2f3048b4f79dcf35ea978aa846b4bd61bb373beef19849443effaa60fc7` | `64746f2fee58c901dc47093fe1eb114f7953c81d4f22cc5a39d82fc86edfd7df` |
| 13 | `10e61d7f50095845bd2e313add841500b189bb7ddda6c3b7fee248f8cdc53a89` | `88311d72988ab3ac9667b9842bbec08e056f026bb2c7bf77b54e457eb5b03da6` | `335a32da93d0ca719bffbc5177b29169f35930027e07bf77164c6faaf0008f0d` |
| 15 | `9bb5bed860a71bdb4dc9776c9eff2e5f4a40f1ca9851851bfd1619c1793970be` | `ff2b25b237587d7808ec68029ca3a325e2dccf160bae93897807b322ceb4093b` | `452d3178b8220df233785f56ca14e89ceda14c8a7cb1d27b5a07c79af6ca83d0` |
| 17 | `9951ede236291e2db0beaa868159e101bc2983f9754c587c3ab3954fa26cdfbe` | `9e63d79ccb4075545393266c96afde9b592842e6cfbc464bc00e6855b3932dd7` | `d2fc287bb6223655868cd8b5a0fbe5ef62fa2c5645c47dac94993263c1b30025` |
| 18 | `3342ff17a8b087b5d5a2a3c03d3fbcf4197eafd943c65a05c62c43df0cf33cf4` | `8219484becd554ce62f7e9db0329bbb1d804d772b81b9cef7b9dfc8da8bc78a6` | `b270de0e8c426e06cf6e2daae7bfd20c179cf697987f246a00eb84f6e61c34a4` |
| 19 | `4991323de780ed74be6286cb07f2b1cfae1c03d27aa80ff864a151782bd293de` | `be85b4ba5041ea5fc3ddf73517178c5c65aaf6972de761e0ea3140b7a82299aa` | `69b93e9537d8bebb535ce0f4367b46f1bedffc46829ba3126df5e2f16e48ff78` |
| 20 | `c71ef831003d93f55e7ffb503aadb883797e574b21d905caa42c783cf02ff683` | `094bc64c38a8e28d117fa4878c84a90fc23c563535968fd44595788b5c498320` | `96d9c03725571cfc548d68102fcb9dc7a41928607f7785f4432274c54d9e8d20` |
| 21 | `7d33ffb1904495008147b115fbace5f82640e209c492b13f406363a61837bb55` | `63834a99a8632245fe442b5c3f3a988b7f50de55eccf35329466c16fa7a3488d` | `16f5393c517c79a3adf5a9b60cfdb5266644e1261fb39c7cba996219497ff93a` |
| 22 | `3e8e4ee1071772b796cf0e467f4a2cc8065e866385604116a6ddd3d0b07ee59f` | `662db199abaf9ac8424c51f5b829cce439d60cf992f5d7f81262bd36be1b4d0b` | `9505bcfd60c1249ea9d2ddfaf3a638ef485a6a89c94f4183c1eea628a440f257` |
| 24 | `c0af88c4644c5118003126a32219fd786b47ae719f267d9b22cbc4954628ee0d` | `6b1564d80448021b6e6aca06bd8c9c41ee90e2aef6016d3e5e2d9367206689c1` | `321901b2dfe7c8111598174d7071af0cade289f009cc3c21da6c83b148cfc790` |
| 25 | `544c86d9189672ad1008bed23999c977e1013042cb5d3d30a145b0efb6bcf58c` | `1775566009a6cc4da8dfa468e9f6cd7ce4b4a474fb4c071d0c0e4ace6d9057b3` | `fb7d7fe47fba681bb8128189f8c309c86fbf244ef6987d296d8fd8bdc339dc7f` |
| 27 | `02e399c4e8b9895689676f976ce052da6d6efa6f6bed3c7368314a47e3314864` | `b0bfb101e2ac6051e781fbf945a69a0da093b1e331147e809e77e8a080db4c0f` | `12e50afb5437d398696a6a27089665e9545735ce0ddcd953abc60062b636c32e` |
| 28 | `b8dac8aa9f02e71bd0b5dda8f6e26706ff22e19c0a3149aae53946b2b10f864a` | `b98199951f2e4aa893b06ac31c00a5cafdda6bb560197875bf687764e81c0991` | `76094265a7131302f9fd74145fc2d75861f5a408d7e576ca2a8d447c23357ec5` |
| 30 | `f2d3e578640d2a9522a9667b8a203e6a14d60509df1e5c04ad54ca14a6c3d8bd` | `5386286ffcb103faaaa97fc8c8d5c7dffc72be6b4cc3c987c5c9258741b53dd2` | `3d6b2bb1e8716349f1f982a82c14b739af7fdff8fe2b26b56786292b7e0431c2` |
| 31 | `3cf064a34e84e48dc66ffdf9277fea2b2c9fdc52d0b5dd7d4de506fb8eeba4a5` | `479a61af6aa1d327f2e8c584d5b15f5f32e1b0948cb9a033aef6ac27ee2f85bb` | `09062b652f47b2e7d56424adf67d019baa1f70fc7b382605c50d90fb5cdfb3a2` |
| 33 | `0d0ba363e0214a23116f0d4e6e016968a31412674970839d0caa7957e17b1ee7` | `abd00d37299892d20727718b6f77752a9bfae4f775b1632b508848772a4e6687` | `aba59ae7f42b0b477b5dc42c40d001353ec25e36b03bf898c5d9beb81d410132` |
| 35 | `b01eeb7a552c865ef4333be351060487e835185b1345b6d378e26f4e46c46b9f` | `66fb0e4fe11429cc581ce461242ed257258a8bab1f2f75e7a285c9e7b5c20676` | `df06c4d93407bc81c170af29cc6cc9bbb6bddb0a6c11aec576e313630588333a` |
| 36 | `27cf24c2eb872b60acadfd57f3a39fffdd3bb01ef35880cb640a6724864b6b6d` | `f16abc03d75c48c0d70a92651a4e521aa5f2770006dd1bb6a3626dad9856b9e6` | `14fb2871f0f72a4a4f641110dfbe617ea9d6b139ab2fe8ee917de92d174b8925` |
| 39 | `6c15e82b42de1a7fa6b2984144570d2ded12f1b7df86e15a82fb54226be487b4` | `d0603ed3a1b469338b00f433b9bb11d49c4040240f28a6e46a3d260818df21fc` | `afbcc30a8d2f9ee279c5ae4f97c3947eaf0bc20b11d878c3de8076cb8f8aab4b` |
| 41 | `69bd18d0702cab7d9f3a9a4e1fb20f316cbefc518d0e804c7e753a538bd15bbb` | `f4ac28f3d5657b7f71bd27eabc3837342b5a6720495978f0eaa362ffd84810c9` | `c1c5f0a57d6fe1996b4e92692bf5b42b15ac64659e4e794346955d0214bedb3a` |
| 45 | `c58e1f16eb682643adc1d6a74502920aa1700b02463eca04f26949a0a6fd0b9d` | `e5b8715ea071c16c1bc9130ee22eebfacdb968dc66bac2ff3ea5b43220f5bb07` | `0eecf536081b5bd9acb68e6a4081caf14d25a11398101c58a1dada42a1236b4a` |
| 47 | `57d52ce73fb1eb5d02a6889de1604bdd9e0edd8617d507a575acf401c228c1a7` | `ce51cd10d5c2e9379e0adeea45659372b2a7705511bb47e40125c08a81e71ed6` | `f293ce86d16e25f6fa1322d2a3d74cdd707fa0de0ad980276531b34f49c5ce01` |
| 49 | `67c5adf783fd88accf098042728568e8c9ad3e2a04fb390ba147678a38a2a823` | `16f421612cb11f9b696c10d9a144c294c01080801fbd41d4571d09768d066153` | `f45a71cb103ca1cd516d83cbff8e78365649365d7601608ac93b0434d37be8fd` |
| 51 | `bbebc94da105910fb6f002a31a97f859c47202417cba4a0a60d6b1093e731c5c` | `13358968fcb1c53fceca8bbbe7a27acc1c0b811baa7ca3b4b4eccbe864bc0270` | `656301054901129cdfcbb5b11dc3a6a1ca1d27eb375ce53d00081117c529e08e` |

## 停止点

`STOP=before-review-record`
