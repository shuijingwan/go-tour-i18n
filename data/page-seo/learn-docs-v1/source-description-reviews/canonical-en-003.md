# Learn/Docs canonical English Page SEO 独立复审

<!-- course-source-description-review:start -->
{
  "review_id": "canonical-en-003",
  "artifact_sha256": "a9fbe05b5aea9bae17fcac8ccd96e09a6ac08cac656965719d7e1991273e22ee",
  "catalog_source_sha256": "53842fa924abbf7b8fefd99a197ef643c6c21bf48b1c6f75a8de20f037948f8e",
  "source_description_schema_version": 1,
  "generator_contract": "course-seo-source-description-v1",
  "prompt_version": "course-seo-source-description-v1",
  "page_count": 51,
  "reviewer": "chatgpt-gpt-6.2-sol-high",
  "decision": "passed"
}
<!-- course-source-description-review:end -->

## 审核范围与输入

| 项目 | 实际核验 |
| --- | --- |
| 项目 / package | `shuijingwan/go-tour-i18n / learn-docs-v1` |
| PROJECT_HEAD（交接值） | `1c69df63` |
| Reviewer session | `chatgpt-work-zh-CN-full-rereview-20261218-001` |
| 角色与 provenance | Independent Reviewer · `gpt-6.2-sol-high`，沿用同一会话已确认的模型选择器 |
| 审核日期 | 2026-12-20，Asia/Shanghai |
| 对应 repository path | `data/page-seo/learn-docs-v1/source-description-reviews/canonical-en-003.md` |
| 本轮资产 | `source-descriptions(1).json`（上传名） · 31,721 bytes · SHA-256 `a9fbe05b5aea9bae17fcac8ccd96e09a6ac08cac656965719d7e1991273e22ee` |
| 正式英文 source 输入 | `learn-docs-page-seo-canonical-source-inputs.json` · 506,510 bytes · SHA-256 `da34e74dbf9eca7b76a97f2c485bb47bb179b4119df00481fc15e693028c8d4d` |
| 前次资产 | `source-descriptions.json` · 31,694 bytes · SHA-256 `4c13c097dde2fbf030437864c6fe603a7a564eab1b2d6fa0c047e790da926a05` |
| 前次独立 evidence | `canonical-en-002.md` · 37,873 bytes · SHA-256 `2aeb7e07b08ef596bec57c1ef604197ef02b6b88034d23ac90b7cd2f9bd91c58` · `failed` |
| 新资产 Generation | 全部 51 项为 `codex / gpt-6.2-sol-high / 2026-12-20T04:10:21Z` |
| 本轮复审 | 51 项，复用未变化证据 50 项，修订后独立复审 1 项 |
| 结论 | 51 项通过，0 项失败，0 项未关闭 finding |

读取本轮完整正式资产，复核前次已读的 source inputs、受审资产、独立 evidence 与规范实现的实际文件身份。维护者交接的 ASSEMBLE PASS 为前置背景。审核时逐项独立验证 51 个 Page ID、canonical route、stable order 和英文 source SHA-256。以前次独立证据的逐页记录核对 50 项不变描述的身份与语义依据，并重新对照第 13 页完整英文原文和本轮修订描述。

按实现的 coursePageCatalogIdentity 合同，对每页完整原文的 UTF-8 字节重算 source SHA-256，按 Catalog 顺序序列化含 page_id、route、source_sha256 的对象数组。对等同于 Go json.Marshal 输出的 10,068 字节重算 SHA-256，与前次和本轮提供的 Catalog identity 一致。新旧资产按 index、Page ID、route 和 source SHA-256 逐项关联，只有第 13 页的描述发生变化，其余 50 项描述的 UTF-8 字节完全一致。全资产的生成时间已更新，描述改动范围以实际文本对比为准。

全部 description 均为单行纯文本，无首尾空白、控制字符、HTML、Markdown fence 或 URL，长度为 140–186 个 Unicode code point，符合 30–200 限制。精确重复和移除 Unicode 空白、标点、符号并统一大小写后的重复均为 0。第 40、44 页的完整 source SHA-256、描述字节与前次受审条目一致，前次证据在本资产上仍适用。

### 合同依据

- `docs/PAGE_SEO.md` · 6,589 bytes · SHA-256 `ce71bfa6134257db28cc07e089cdb6e8f0f27fba7f5f2cdd7a21ed691e4220fd`。Learn/Docs registry 完整范围与 package 路径。
- `docs/COURSE_SEO_METADATA.md` · 30,372 bytes · SHA-256 `58b68775fcb88243deb4a00d9aa9b7d3a53ec1f51596d7a32532807497b4196e`。Stage 1、strict validation、独立审核和 machine-readable evidence 规则。
- `course_source_descriptions.go` · 21,383 bytes · SHA-256 `3bacf7c1e9ced049442dc970153435685e8316076c7fcebbf894eab8c379e50f`。Catalog identity、资产验证与严格 evidence block 解析。

## 逐页审核记录

按当前 Catalog 顺序。原文行号以各页完整英文 source 解码后为准。

### 01 · `/learn/` · passed

**证据来源**　复用 canonical-en-002 的逐页独立证据。本轮确认 Page ID、route、完整 source SHA-256 和 description 字节均一致。

- Page ID `8426f1da8d90fc8a8717f7ba1d9879c9bcbb1d499c3cbdca65ba4b9c1783b2ef`
- English source SHA-256 `0fde7be422a294f252116fe27325131192cd6931aa1ea84779f2e1d5c0fface9` · 8,228 bytes
- Description · 149 code points

> Get started with Go by installing the latest version and exploring tutorials, guided learning journeys, hands-on labs, training resources, and books.

**source 依据与判断（12–18, 73–183 行）**　首屏要求安装最新 Go，六个资源区实际包含教程、引导式学习、Qwiklabs、培训和图书。摘要保持入门入口层级，没有把卡片的外部内容说成本站教程。

### 02 · `/doc/tutorial/add-a-test` · passed

**证据来源**　复用 canonical-en-002 的逐页独立证据。本轮确认 Page ID、route、完整 source SHA-256 和 description 字节均一致。

- Page ID `393fb67915a49876749590fd6480c9a3482597a9cebdd61e72c9a5f3d1449e2c`
- English source SHA-256 `d5ea155f25736df5051fddc35df81af3600b57700972d8fde4c344345c9a0ca0` · 6,482 bytes
- Description · 157 code points

> Write unit tests for a Go greeting function using the testing package, check valid results and error cases, and run go test to see passing and failing tests.

**source 依据与判断（18–21, 37–103, 110–194 行）**　testing 包下分别验证正常名字和空字符串错误。go test 的默认、详细及故意破坏示例分别展示通过和失败。

### 03 · `/doc/tutorial/call-module-code` · passed

**证据来源**　复用 canonical-en-002 的逐页独立证据。本轮确认 Page ID、route、完整 source SHA-256 和 description 字节均一致。

- Page ID `69b4a569a5bf08fc858a3aee621392dcb718a11e39e1e53842b1dabf25de8a59`
- English source SHA-256 `e15097929f143836d6b0ba6f7ed56b1a6f61fec64d8e4fbab78407af439a2460` · 7,139 bytes
- Description · 160 code points

> Create a Go application that calls a function from another module, configure a local dependency with go mod edit, and synchronize dependencies with go mod tidy.

**source 依据与判断（6–11, 45–62, 71–115, 120–227 行）**　hello 应用调用 greetings.Hello。go mod edit 所建 replace 指向本地目录，go mod tidy 补记依赖，最终运行应用。

### 04 · `/doc/tutorial/compile-install` · passed

**证据来源**　复用 canonical-en-002 的逐页独立证据。本轮确认 Page ID、route、完整 source SHA-256 和 description 字节均一致。

- Page ID `ac96ff288b73304d3c61dcee7965ec6e2ff3da2d71518b9b952b44af38ec8a22`
- English source SHA-256 `207de8898ceffd8fe454d8d94ffabe348b1579dd0c5dbd31cd5625f39291d3a0` · 4,562 bytes
- Description · 153 code points

> Compile a Go application into an executable with go build, find the installation directory, configure your PATH, and install the program with go install.

**source 依据与判断（6–25, 33–170 行）**　go build 产生可运行二进制。go list 查询安装目标，原文随后解释 PATH/GOBIN，再以 go install 安装和验证。

### 05 · `/doc/tutorial/create-module` · passed

**证据来源**　复用 canonical-en-002 的逐页独立证据。本轮确认 Page ID、route、完整 source SHA-256 和 description 字节均一致。

- Page ID `704fb9e2968f11379508a1f22a9837e154dd94ef14e4f781ecd7d7ed701a13a3`
- English source SHA-256 `e86bbbcbb07dbd6aa9a5e3e00ddf7525888f8f4298299818b9c7cf7b2407d144` · 8,003 bytes
- Description · 158 code points

> Create a Go module with go mod init, write an exported greeting function, and learn how packages, variables, and formatted strings work in a reusable library.

**source 依据与判断（85–99, 146–200, 215–255 行）**　go mod init 建立模块，greetings 包里的 Hello 是导出函数，示例确有变量声明和 fmt.Sprintf 格式化。

### 06 · `/doc/tutorial/database-access` · passed

**证据来源**　复用 canonical-en-002 的逐页独立证据。本轮确认 Page ID、route、完整 source SHA-256 和 description 字节均一致。

- Page ID `36346dcd0f2901eadeb8f4ec8c70dc4c0e709457e72ed30880c9e471e18c398a`
- English source SHA-256 `006b82bedadb9fbf37ab24e3e7e09ae8f86abc8870d0b1df45e67b4d6ea337e1` · 23,719 bytes
- Description · 154 code points

> Build a Go application that connects to a MySQL database using database/sql, queries single and multiple rows, and inserts records with parameterized SQL.

**source 依据与判断（191–368, 370–572, 574–649 行）**　MySQL 驱动与 database/sql 建立并确认连接。Query、QueryRow 和 Exec 覆盖多行、单行与参数化插入，完整应用保留三项操作。

### 07 · `/doc/tutorial/fuzz` · passed

**证据来源**　复用 canonical-en-002 的逐页独立证据。本轮确认 Page ID、route、完整 source SHA-256 和 description 字节均一致。

- Page ID `0ecf62b07a368ffb8b06193d58be2c23e812fcbb51bf4f5810c67ef31107d3ff`
- English source SHA-256 `91f902e95484e8320b35801d1bb22c12b90f08983a3a269ca373cce96c8cc903` · 26,031 bytes
- Description · 149 code points

> Write and run a Go fuzz test for a string reversal function, reproduce failing inputs, and fix bugs involving multibyte characters and invalid UTF-8.

**source 依据与判断（87–214, 215–368, 370–507, 509–717 行）**　FuzzReverse 的目标是示例 Reverse。语料可重跑，两个修复分别针对按字节倒序破坏多字节字符和无效 UTF-8 输入。

### 08 · `/doc/tutorial/generics` · passed

**证据来源**　复用 canonical-en-002 的逐页独立证据。本轮确认 Page ID、route、完整 source SHA-256 和 description 字节均一致。

- Page ID `044093be1c7e66e84990fe9a66555c6915d8b7218335291cb5cc6badb6888292`
- English source SHA-256 `c15398a80cb69b1b0d486d14bb35ccb2a807a4fbcac6b7bd5319a997513aa67f` · 16,044 bytes
- Description · 156 code points

> Learn Go generics by combining integer and floating-point map sums in one generic function, using type parameters, type inference, and reusable constraints.

**source 依据与判断（74–180, 182–290, 292–329, 331–420 行）**　两套非泛型求和抽为一个适配 int64/float64 map 值的泛型函数，示范类型参数、推断和可复用 Number 接口约束。

### 09 · `/doc/tutorial/getting-started` · passed

**证据来源**　复用 canonical-en-002 的逐页独立证据。本轮确认 Page ID、route、完整 source SHA-256 和 description 字节均一致。

- Page ID `5b475205acbf5bd75bf05d04a110ff6d39bbc4e6b377943170aa2151ce86bed8`
- English source SHA-256 `b4794678dc335ab850ceb21bc7b3a9896a401717d906a5242758803b444d45bd` · 7,964 bytes
- Description · 151 code points

> Get started with Go by writing and running a Hello, World program, initializing a module, discovering an external package, and managing its dependency.

**source 依据与判断（45–49, 49–178, 197–297 行）**　安装后用 go mod init、fmt 和 go run 写出首个程序，再查找 quote 包、导入并用 go mod tidy 管理模块依赖。

### 10 · `/doc/tutorial/govulncheck-ide` · passed

**证据来源**　复用 canonical-en-002 的逐页独立证据。本轮确认 Page ID、route、完整 source SHA-256 和 description 字节均一致。

- Page ID `019f0fdcf18ddaffbb42b88a1cd2aae11f9e7f8dddcb0f16916113933357fa5f`
- English source SHA-256 `b0173a57e407fe2937c85ed434dee7037eee0a9d91f495cb4d43a4e6f7dabd35` · 5,190 bytes
- Description · 152 code points

> Find and fix vulnerable Go dependencies in VS Code using the Go extension, imports-based diagnostics, govulncheck code actions, and dependency upgrades.

**source 依据与判断（8–17, 20–24, 74–107 行）**　VS Code Go 扩展对模块依赖提供诊断。代码操作可运行 govulncheck 验证实际调用，随后升级到修复版本。

### 11 · `/doc/tutorial/govulncheck` · passed

**证据来源**　复用 canonical-en-002 的逐页独立证据。本轮确认 Page ID、route、完整 source SHA-256 和 description 字节均一致。

- Page ID `1829c72166fe3d16154c3f36be4e436b51e8d5ff1725c426d2564bf6a4c44275`
- English source SHA-256 `6517f5eb2bc73ca2e1befbb643fcc5cd4d381dbbf404acf03bc12395393809f9` · 8,727 bytes
- Description · 157 code points

> Use govulncheck to scan a Go project for known vulnerabilities, interpret call stacks and informational findings, prioritize fixes, and upgrade dependencies.

**source 依据与判断（7–15, 133–203, 207–275 行）**　教程从扫描已知依赖漏洞到读取调用栈、区分 informational 结果、判定修复优先级、升级模块及重新验证。

### 12 · `/doc/tutorial/greetings-multiple-people` · passed

**证据来源**　复用 canonical-en-002 的逐页独立证据。本轮确认 Page ID、route、完整 source SHA-256 和 description 字节均一致。

- Page ID `b49a0f38f79787a87a714c55b10e2987434ebdcd78c2c1cc0480e46523893493`
- English source SHA-256 `8119036dcc03148e6bdadf5c5e5f39a1b01d1175b4875ff04ce9591636e3e84b` · 6,707 bytes
- Description · 161 code points

> Extend a Go greetings module to accept a slice of names and return a map of greeting messages while preserving backward compatibility with the original function.

**source 依据与判断（7–29, 45–73, 96–123, 129–206 行）**　新增 Hellos 接受名字切片并返回姓名到问候语的 map，继续调用并保留原 Hello 签名，向后兼容表述准确。

### 13 · `/doc/tutorial/handle-errors` · passed

**证据来源**　本轮独立复审完整英文原文和修订后的描述。

- Page ID `66264496c6d846fefd6419e37c58df366152af07523cdd1f81088c8839f0e5ec`
- English source SHA-256 `10e61d7f50095845bd2e313add841500b189bb7ddda6c3b7fee248f8cdc53a89` · 5,193 bytes
- Description · 186 code points

> Add error handling to a Go function with multiple return values and errors.New, then check for a non-nil error in the calling application and, if found, use log.Fatal to log it and exit.

**原 finding F-01 已关闭。** canonical-en-002 指出旧描述把检查错误的手段归给了 log 包。现描述明确由调用者检查 non-nil error，并在发现错误时调用 log.Fatal 记录并退出。两项职责及其条件关系清楚。

- 原文第 35–46、55–76 行以 string/error 多返回值演示错误传播。空名称路径以 errors.New 构造错误，成功路径返回问候语和 nil。描述保留了这两个教学要点。
- 第 108–117 行先接收返回值，再由 `if err != nil` 判断并在错误分支调用 `log.Fatal(err)`。第 141–151 行明确解释两项职责，第 165–167 行展示日志和退出状态。描述准确概括了调用方行为。
- 英文表达自然，条件范围明确，无额外主张。描述为 186 个 Unicode code point，纯文本、单行和重复检查均通过。复审未发现新缺陷。

### 14 · `/doc/tutorial/` · passed

**证据来源**　复用 canonical-en-002 的逐页独立证据。本轮确认 Page ID、route、完整 source SHA-256 和 description 字节均一致。

- Page ID `22e2b081cf7eb38b8a4bba0b99a2157e02e96f415f81f81e561b4aa42f15e957`
- English source SHA-256 `c9ecfeee2bb8e450f8f30e38b997cd663b0d904021299d5cb400796e1b43eb55` · 4,164 bytes
- Description · 149 code points

> Find Go tutorials covering programming fundamentals, modules, workspaces, JSON, databases, REST APIs, generics, fuzzing, and vulnerability detection.

**source 依据与判断（6–10, 14–121 行）**　列表确含基础知识、模块和 workspace、JSON、数据库、Gin REST API、泛型、模糊测试和漏洞检测。列举式摘要适用于目录页。

### 15 · `/doc/tutorial/json` · passed

**证据来源**　复用 canonical-en-002 的逐页独立证据。本轮确认 Page ID、route、完整 source SHA-256 和 description 字节均一致。

- Page ID `b49d8e873a0f66f6803077eb534583a155d2bd209a032d7c00fba8fea856da5c`
- English source SHA-256 `9bb5bed860a71bdb4dc9776c9eff2e5f4a40f1ca9851851bfd1619c1793970be` · 10,516 bytes
- Description · 155 code points

> Read and write JSON in Go with encoding/json/v2, using marshaling, unmarshaling, dynamic data, reference types, streaming, and custom JSON representations.

**source 依据与判断（13–16, 18–129, 134–290, 292–366 行）**　明确是 encoding/json/v2，既有 Marshal/Unmarshal，也有动态 JSON、引用类型、流式 API 和自定义表示。

### 16 · `/doc/tutorial/module-conclusion` · passed

**证据来源**　复用 canonical-en-002 的逐页独立证据。本轮确认 Page ID、route、完整 source SHA-256 和 description 字节均一致。

- Page ID `8eafdd7a23781d41ad01de6a5b46d597b781d0ef9c085dcba81918b0f2550991`
- English source SHA-256 `94311530fc64ba2d3f5d25e60f68df4d37248d255ecde743214d22d786f70f40` · 982 bytes
- Description · 158 code points

> Recap the two-module Go greetings tutorial and find further resources for managing dependencies, developing and publishing modules, and exploring Go features.

**source 依据与判断（8–9, 18–25 行）**　结语回顾 greetings 库与调用程序两个模块，并链接依赖、开发发布和 Go Tour。

### 17 · `/doc/tutorial/random-greeting` · passed

**证据来源**　复用 canonical-en-002 的逐页独立证据。本轮确认 Page ID、route、完整 source SHA-256 和 description 字节均一致。

- Page ID `0895c1f2bf020716e82386c738f1b63ff49194250cf4cf254f9cf346a453fc10`
- English source SHA-256 `9951ede236291e2db0beaa868159e101bc2983f9754c587c3ab3954fa26cdfbe` · 4,655 bytes
- Description · 153 code points

> Use Go slices and the math/rand package to select a random greeting format, personalize the message, and return it from a function in a greetings module.

**source 依据与判断（17–26, 42–65, 75–99, 119–152 行）**　从切片通过 math/rand 选择格式，Hello 将名字插入并返回个性化问候。摘要没有把格式随机与姓名随机混淆。

### 18 · `/doc/tutorial/web-service-gin` · passed

**证据来源**　复用 canonical-en-002 的逐页独立证据。本轮确认 Page ID、route、完整 source SHA-256 和 description 字节均一致。

- Page ID `c3dfdb3d129df54ca09e79e21054c0afa5d3ec1bbd4e6cbeb227476bd8dcb0c3`
- English source SHA-256 `3342ff17a8b087b5d5a2a3c03d3fbcf4197eafd943c65a05c62c43df0cf33cf4` · 20,839 bytes
- Description · 160 code points

> Build a RESTful API with Go and Gin that uses HTTP GET and POST handlers to list, retrieve, and add in-memory album records through JSON requests and responses.

**source 依据与判断（50–66, 112–119, 164–188, 325–367, 469–520 行）**　两个 GET handler 列出专辑或按 ID 返回 JSON，POST 读取 JSON 请求体写入内存切片并返回 JSON。组合表述覆盖请求和响应的整体设计。

### 19 · `/doc/tutorial/workspaces` · passed

**证据来源**　复用 canonical-en-002 的逐页独立证据。本轮确认 Page ID、route、完整 source SHA-256 和 description 字节均一致。

- Page ID `b1d98230ae3df4fc789951b9434cebc92a097caf92e0493eb7d4e81f3135ea7e`
- English source SHA-256 `4991323de780ed74be6286cb07f2b1cfae1c03d27aa80ff864a151782bd293de` · 8,019 bytes
- Description · 160 code points

> Create a multi-module Go workspace with go work init and go work use, modify a local dependency, and build and run code across modules using the workspace file.

**source 依据与判断（97–144, 146–249, 251–279 行）**　go work init 创建 go.work，go work use 加入依赖模块的本地副本，从工作区调用新增代码并运行使用方。

### 20 · `/doc/database/cancel-operations` · passed

**证据来源**　复用 canonical-en-002 的逐页独立证据。本轮确认 Page ID、route、完整 source SHA-256 和 description 字节均一致。

- Page ID `d799614a9f1efd848505c615a88f2fb0f092ac22f743b3da042e12de1127fd8b`
- English source SHA-256 `c71ef831003d93f55e7ffb503aadb883797e574b21d905caa42c783cf02ff683` · 2,784 bytes
- Description · 156 code points

> Cancel in-progress database operations in Go using context.Context, timeouts, deadlines, and QueryContext, and propagate cancellation from a parent request.

**source 依据与判断（5–29, 31–66 行）**　WithTimeout/WithDeadline 派生 context，再交给 QueryContext。父请求取消和超时都可使查询停止，摘要准确覆盖两条路径。

### 21 · `/doc/database/change-data` · passed

**证据来源**　复用 canonical-en-002 的逐页独立证据。本轮确认 Page ID、route、完整 source SHA-256 和 description 字节均一致。

- Page ID `710755b7111a6d99c424ec6d345cbbe68672a3dab3ba998432cd28fd258b42ce`
- English source SHA-256 `7d33ffb1904495008147b115fbace5f82640e209c492b13f406363a61837bb55` · 4,140 bytes
- Description · 152 code points

> Execute SQL statements that do not return rows in Go with Exec and ExecContext, pass parameter values, and retrieve inserted IDs or affected row counts.

**source 依据与判断（5–53, 55–99 行）**　Exec/ExecContext 是不返回结果行的写操作入口，参数单独传递，成功后的 sql.Result 可用于读取插入 ID 或影响行数。

### 22 · `/doc/database/execute-transactions` · passed

**证据来源**　复用 canonical-en-002 的逐页独立证据。本轮确认 Page ID、route、完整 source SHA-256 和 description 字节均一致。

- Page ID `d61aeba25412a5486456e3e5f2d3910e0bf27381f71b37eba29853d462174a1b`
- English source SHA-256 `3e8e4ee1071772b796cf0e467f4a2cc8065e866385604116a6ddd3d0b07ee59f` · 6,862 bytes
- Description · 142 code points

> Use database/sql transactions in Go to group queries and updates, commit changes atomically, roll back on errors, and maintain data integrity.

**source 依据与判断（5–20, 26–73, 89–168 行）**　事务示例在同一 sql.Tx 查询库存、写入订单并提交。成功提交原子应用更新，错误路径回滚，数据完整性概括准确。

### 23 · `/doc/database/` · passed

**证据来源**　复用 canonical-en-002 的逐页独立证据。本轮确认 Page ID、route、完整 source SHA-256 和 description 字节均一致。

- Page ID `4708d52292821a7a838084e4407ab41f240bcfb3d77fc173497374f0e4788b70`
- English source SHA-256 `8335626ef100c20d927f52d02c60850eca7b0e9d4c097c796484529a7f3dd3c9` · 4,898 bytes
- Description · 158 code points

> Explore relational database access in Go with database/sql, including supported drivers, queries, updates, transactions, cancellation, and connection pooling.

**source 依据与判断（6–34, 37–101 行）**　页面总览实际覆盖关系数据库驱动、Query/Exec、事务、context 取消及 sql.DB 连接池，摘要保持 relational 范围。

### 24 · `/doc/database/manage-connections` · passed

**证据来源**　复用 canonical-en-002 的逐页独立证据。本轮确认 Page ID、route、完整 source SHA-256 和 description 字节均一致。

- Page ID `e1fb550acbf722fc3146f3acdf97ea9fc2a9bb5bfbef7742a40e0a02090d56c2`
- English source SHA-256 `c0af88c4644c5118003126a32219fd786b47ae719f267d9b22cbc4954628ee0d` · 5,128 bytes
- Description · 158 code points

> Manage Go database connections with sql.DB pooling, tune open and idle connection limits and lifetimes, monitor statistics, and reserve dedicated connections.

**source 依据与判断（5–28, 30–78, 80–99 行）**　sql.DB 的连接池监控有 DB.Stats 依据，正文分别给出打开数、空闲数、空闲时长和连接寿命设置，并讲解 DB.Conn。

### 25 · `/doc/database/open-handle` · passed

**证据来源**　复用 canonical-en-002 的逐页独立证据。本轮确认 Page ID、route、完整 source SHA-256 和 description 字节均一致。

- Page ID `872da6c618956d7ff25dbe8db7d898808b6a78fc1b91244ffcda0f59ce2b1983`
- English source SHA-256 `544c86d9189672ad1008bed23999c977e1013042cb5d3d30a145b0efb6bcf58c` · 8,321 bytes
- Description · 159 code points

> Open a Go database handle with sql.Open or sql.OpenDB, choose and import a driver, confirm connectivity, keep credentials out of source, and release resources.

**source 依据与判断（30–50, 52–89, 91–187, 189–231 行）**　sql.Open 与 sql.OpenDB 创建句柄，Ping 单独核实连通性。驱动导入、凭据放到源码之外及关闭 Rows/Stmt 均有直接依据。

### 26 · `/doc/database/prepared-statements` · passed

**证据来源**　复用 canonical-en-002 的逐页独立证据。本轮确认 Page ID、route、完整 source SHA-256 和 description 字节均一致。

- Page ID `99bcfc67d240232a8ae7ad829fcd765e1343185e205b4e48c1f0605b72ed7be1`
- English source SHA-256 `37854cb2a8e7ef640129566162422472821faadcbab8dd2a7514513d40eff004` · 5,814 bytes
- Description · 151 code points

> Prepare and reuse parameterized SQL statements in Go with sql.Stmt, execute them independently or within transactions, and release statement resources.

**source 依据与判断（14–54, 58–87, 89–131 行）**　DB.Prepare 返回 sql.Stmt，执行时带入参数。正文区分独立和事务内使用，也给出 stmt.Close 的资源释放要求。

### 27 · `/doc/database/querying` · passed

**证据来源**　复用 canonical-en-002 的逐页独立证据。本轮确认 Page ID、route、完整 source SHA-256 和 description 字节均一致。

- Page ID `21946bff61d8f7c52c444edcd122ea398ba80574a8095c37befa936541a9cd4c`
- English source SHA-256 `02e399c4e8b9895689676f976ce052da6d6efa6f6bed3c7368314a47e3314864` · 12,581 bytes
- Description · 160 code points

> Query single or multiple database rows in Go with QueryRow and Query, scan results into variables, handle null values and errors, and read multiple result sets.

**source 依据与判断（14–69, 117–172, 221–315 行）**　QueryRow/Query 对应单行和多行，Scan 负责写入变量，另有空值类型、扫描及迭代错误处理和 NextResultSet。

### 28 · `/doc/database/sql-injection` · passed

**证据来源**　复用 canonical-en-002 的逐页独立证据。本轮确认 Page ID、route、完整 source SHA-256 和 description 字节均一致。

- Page ID `ca5a4ed9af214836a5b317eb6961c46caa4daf529a5434b12251e58b94b36b16`
- English source SHA-256 `b8dac8aa9f02e71bd0b5dda8f6e26706ff22e19c0a3149aae53946b2b10f864a` · 2,010 bytes
- Description · 162 code points

> Avoid SQL injection in Go by passing parameter values separately from SQL statements through database/sql rather than constructing queries with string formatting.

**source 依据与判断（5–25, 27–41 行）**　准确提取防护目的和 database/sql 的值与语句分离原则，并保留正文对用字符串格式化拼接查询的警示。

### 29 · `/doc/modules/developing` · passed

**证据来源**　复用 canonical-en-002 的逐页独立证据。本轮确认 Page ID、route、完整 source SHA-256 和 description 字节均一致。

- Page ID `83847dd2c9d2c76a864241e435e527d39c8697366d30bed775f4a77d2da50d9a`
- English source SHA-256 `b536e09618906a025e579d4715c3218dd4cc32ba4b1a4554d8dd6e582a7f8ed8` · 5,779 bytes
- Description · 160 code points

> Explore the Go module development and publishing workflow, API design for backward compatibility, decentralized distribution, package discovery, and versioning.

**source 依据与判断（9–27, 37–68, 70–118 行）**　模块开发概览涵盖发布工作流、公有 API 向后兼容、去中心化下载、包发现和版本号传达的兼容性。

### 30 · `/doc/modules/gomod-ref` · passed

**证据来源**　复用 canonical-en-002 的逐页独立证据。本轮确认 Page ID、route、完整 source SHA-256 和 description 字节均一致。

- Page ID `61c3a8166079f2411ded5981623c0e2c7945ee164f8ac11b17d4f956b214174b`
- English source SHA-256 `f2d3e578640d2a9522a9667b8a203e6a14d60509df1e5c04ad54ca14a6c3d8bd` · 26,058 bytes
- Description · 158 code points

> Reference the directives in Go module files, including module paths, Go and toolchain versions, dependency requirements, tools, replacements, and retractions.

**source 依据与判断（5–35, 68–163, 219–392, 396–727 行）**　正文是 go.mod 指令参考。go 最低版本、toolchain 建议项、require、tool、replace 与 retract 各有专节，摘要用 including 保留非穷举范围。

### 31 · `/doc/modules/layout` · passed

**证据来源**　复用 canonical-en-002 的逐页独立证据。本轮确认 Page ID、route、完整 source SHA-256 和 description 字节均一致。

- Page ID `1f0b19526793895c0674f7c3c1e0dafd9f37247b4aa215d0e8be1c0b8c79de8f`
- English source SHA-256 `3cf064a34e84e48dc66ffdf9277fea2b2c9fdc52d0b5dd7d4de506fb8eeba4a5` · 7,633 bytes
- Description · 155 code points

> Organize Go modules and repositories with layouts for libraries, commands, multiple packages, and servers, including internal packages and cmd directories.

**source 依据与判断（12–21, 65–108, 136–218, 253–288 行）**　正文按项目类型组织，对包、命令、多包和服务器都有目录示例，解释 internal 的导入边界和 cmd 的约定用途。

### 32 · `/doc/modules/major-version` · passed

**证据来源**　复用 canonical-en-002 的逐页独立证据。本轮确认 Page ID、route、完整 source SHA-256 和 description 字节均一致。

- Page ID `7eb8c6d141170074062064dfc1367ae28002c16a1cd825ee5666fc73c0e3b8b5`
- English source SHA-256 `7d052c1b96c1d537cfede56c69dc92684344172ff03ef2bc87c33d2271c5d36c` · 3,715 bytes
- Description · 160 code points

> Plan a breaking Go module release, manage support for older major versions, branch the repository, and update module and import paths for the new major version.

**source 依据与判断（5–15, 24–52, 54–87 行）**　不兼容的 API 演进须规划新主版本，还要考虑旧版支持、分支开发、模块路径后缀和导入路径迁移。

### 33 · `/doc/modules/managing-dependencies` · passed

**证据来源**　复用 canonical-en-002 的逐页独立证据。本轮确认 Page ID、route、完整 source SHA-256 和 description 字节均一致。

- Page ID `82a1f9b16b20d60a538c1873daf9afb5c446aded1d2bff16e3b5650ed6bafb1e`
- English source SHA-256 `0d0ba363e0214a23116f0d4e6e016968a31412674970839d0caa7957e17b1ee7` · 24,597 bytes
- Description · 165 code points

> Manage Go module dependencies by finding packages, tracking versions, upgrading or removing dependencies, testing local replacements, and configuring module proxies.

**source 依据与判断（34–50, 69–119, 223–317, 319–383, 460–481, 548–604 行）**　查找包后以模块跟踪依赖，说明升降级和移除，对未发布本地模块使用 replace 测试，并明确用 GOPROXY 配置代理。

### 34 · `/doc/modules/managing-source` · passed

**证据来源**　复用 canonical-en-002 的逐页独立证据。本轮确认 Page ID、route、完整 source SHA-256 和 description 字节均一致。

- Page ID `cb44a567ce61c076973f88f9dd2bbc98f7cc3bcff87106924270bdc9be6f78a6`
- English source SHA-256 `9edc5cfdd586954d36a2851147eff163cf3e71aaebf3c3499a1a3934245b6a5b` · 7,231 bytes
- Description · 155 code points

> Organize Go module source repositories so Go tools can locate and download releases, using module paths, version tags, and single- or multi-module layouts.

**source 依据与判断（24–45, 47–104, 119–168 行）**　发布版本的发现依靠模块路径和仓库标签。单模块与多模块仓库都有布局说明，多模块子目录的标签前缀规则明确。

### 35 · `/doc/modules/publishing` · passed

**证据来源**　复用 canonical-en-002 的逐页独立证据。本轮确认 Page ID、route、完整 source SHA-256 和 description 字节均一致。

- Page ID `5ee7bd778685db6b3885a35a607b0af28a81437f1677a05fdf55b659db33212f`
- English source SHA-256 `b01eeb7a552c865ef4333be351060487e835185b1345b6d378e26f4e46c46b9f` · 2,653 bytes
- Description · 150 code points

> Publish a Go module by tidying dependencies, running tests, tagging and pushing a new version, and making it discoverable through the Go module proxy.

**source 依据与判断（5–14, 23–83 行）**　发布步骤包括 tidy、测试、打标签、推送标签和经代理触发索引。摘要没有将代理描述成代码托管位置。

### 36 · `/doc/modules/release-workflow` · passed

**证据来源**　复用 canonical-en-002 的逐页独立证据。本轮确认 Page ID、route、完整 source SHA-256 和 description 字节均一致。

- Page ID `886f502d9e4128efdf2e9582a3ec0cc0c0cd99e8135ecd7bb4452a1bc759894e`
- English source SHA-256 `27cf24c2eb872b60acadfd57f3a39fffdd3bb01ef35880cb640a6724864b6b6d` · 12,447 bytes
- Description · 162 code points

> Follow the Go module release workflow from local development and pre-releases through the first stable version, bug fixes, compatible updates, and major releases.

**source 依据与判断（19–82, 84–126, 128–190, 192–293 行）**　高层工作流依次包含本地开发、预发布、首个稳定版、补丁、兼容 API 更新和不兼容主版本发布。

### 37 · `/doc/modules/version-numbers` · passed

**证据来源**　复用 canonical-en-002 的逐页独立证据。本轮确认 Page ID、route、完整 source SHA-256 和 description 字节均一致。

- Page ID `9386cbdb9abcc5044d6c66064f00ff3d2fcc864b8def7a63fdebf81e3a62980e`
- English source SHA-256 `43668bda4143e7107f12dc3b3d9a49a1b15f96e1ba1c93c1a6a464b7fbfabbd5` · 8,684 bytes
- Description · 163 code points

> Understand Go module semantic version numbers, including pseudo-versions, v0 releases, pre-releases, and how major, minor, and patch versions signal compatibility.

**source 依据与判断（5–15, 32–80, 84–158, 161–234 行）**　正式语义版本与伪版本、v0、预发行均有说明，主、次和补丁版本表达的兼容性也有明确区分。

### 38 · `/doc/security/best-practices` · passed

**证据来源**　复用 canonical-en-002 的逐页独立证据。本轮确认 Page ID、route、完整 source SHA-256 和 description 字节均一致。

- Page ID `6ad2588c209947883baa68e81fcba2269136e3292b0f5aedd83b1923ad20192a`
- English source SHA-256 `9f1184cde64388824a4d5cb19ee5938b3fe75ce5b5378ee2475552b8da6dcbe4` · 5,004 bytes
- Description · 153 code points

> Improve Go project security by scanning for vulnerabilities, reviewing dependency and Go updates, fuzz testing, detecting data races, and running go vet.

**source 依据与判断（13–54, 56–108 行）**　安全实践页建议用 govulncheck、审查与采用更新、模糊测试、竞态检测和 go vet。订阅公告是有限篇幅下可省略的辅助建议。

### 39 · `/doc/security/decisions` · passed

**证据来源**　复用 canonical-en-002 的逐页独立证据。本轮确认 Page ID、route、完整 source SHA-256 和 description 字节均一致。

- Page ID `fc2d2f432e4c29e9438fbd05a98ef10e50076d18aa8717e60fef48bd12357d1e`
- English source SHA-256 `6c15e82b42de1a7fa6b2984144570d2ded12f1b7df86e15a82fb54226be487b4` · 7,548 bytes
- Description · 164 code points

> Understand how the Go Security team classifies reported issues, including remote code execution, panics, resource exhaustion, build safety, and non-vulnerabilities.

**source 依据与判断（7–45, 47–125, 127–193 行）**　页面是 Go Security 团队的分类决定，覆盖意外代码执行、panic、过度资源消耗、构建安全及非漏洞边界。描述未断言所有 panic 都是漏洞。

### 40 · `/doc/security/fips140` · passed

**证据来源**　复用 canonical-en-002 的逐页独立证据。本轮确认 Page ID、route、完整 source SHA-256 和 description 字节均一致。

- Page ID `ef70334443b30eda39eee1ed2c859902bc15188a4bfa169ce92eed494c8d1caa`
- English source SHA-256 `d55a972d3019079ff8b2494eee938f8c90c8b66dd7e365049f2ea4c6a54592fd` · 8,691 bytes
- Description · 159 code points

> Learn how Go facilitates FIPS 140-3 compliance through its native cryptographic module, approved algorithms, build and runtime settings, and module validation.

**source 依据与判断（6–29, 31–81, 83–124, 126–187 行）**　当前正文仍以原生 Go Cryptographic Module、批准算法、构建和运行控制及 CMVP 验证为主。当前的版本别名、v1.26.0 变更与受支持版本细节均落在摘要范围内。facilitates 保留辅助合规的限定，不承诺单靠模块即可满足监管要求。

### 41 · `/doc/security/fuzz/` · passed

**证据来源**　复用 canonical-en-002 的逐页独立证据。本轮确认 Page ID、route、完整 source SHA-256 和 description 字节均一致。

- Page ID `8042e585ed8b19f87a6b95c1e1a71bc43a9ab550e6308731005694a0dd6d061d`
- English source SHA-256 `69bd18d0702cab7d9f3a9a4e1fb20f316cbefc518d0e804c7e753a538bd15bbb` · 14,292 bytes
- Description · 153 code points

> Learn to write and run coverage-guided Go fuzz tests, define seed corpora and fuzz targets, interpret results, reproduce failures, and configure fuzzing.

**source 依据与判断（13–70, 72–199, 201–249, 267–324 行）**　用户文档覆盖测试编写与运行、覆盖引导、seed corpus/target、输出判读、失败重跑和参数配置，可与字符串反转教程及贡献者内核说明区分。

### 42 · `/doc/security/fuzz/technical` · passed

**证据来源**　复用 canonical-en-002 的逐页独立证据。本轮确认 Page ID、route、完整 source SHA-256 和 description 字节均一致。

- Page ID `950eb43dcbeff65a683ee58307184e4e75652f9ee881cd046f1c4cf7529498d0`
- English source SHA-256 `30f0008d41be96f888cf08aaa8b7cf9101b93d1438ad17d8838016f74fc263b6` · 7,704 bytes
- Description · 158 code points

> Explore the internals of Go fuzzing for contributors, including coordinator and worker processes, coverage counters, input mutation, and failure minimization.

**source 依据与判断（6–28, 30–54, 56–84 行）**　文档面向贡献者，解释 coordinator/workers、覆盖计数、输入变异及失败相关输入最小化。摘要概括的是实现内核，无针对具体漏洞的复现指引。

### 43 · `/doc/security/` · passed

**证据来源**　复用 canonical-en-002 的逐页独立证据。本轮确认 Page ID、route、完整 source SHA-256 和 description 字节均一致。

- Page ID `af62754d826787432e6e62938ba1239da4705c0a9912b24f7fe0567949595dc8`
- English source SHA-256 `272aa1d0fb5c22f687b747955f1927a78be8ad0f19169096cb0437e9f7fb1b45` · 4,046 bytes
- Description · 152 code points

> Explore Go security resources for finding and fixing vulnerabilities, reporting security bugs, fuzz testing, and using cryptography and FIPS 140-3 mode.

**source 依据与判断（6–17, 19–56, 57–78, 81–91 行）**　安全资源目录覆盖查找修复已知漏洞、报告 Go 项目问题、模糊测试以及密码库与 FIPS 140-3 模式。

### 44 · `/doc/security/policy` · passed

**证据来源**　复用 canonical-en-002 的逐页独立证据。本轮确认 Page ID、route、完整 source SHA-256 和 description 字节均一致。

- Page ID `f29d6d91e08b3ab5bd6cddac5b6be3a3081957ba8d92d0c39a4f6858b802b3a9`
- English source SHA-256 `36017dd3a399ae8f75dda4e8715184ad70cd865ef4bc043aa0b660e352d66ceb` · 9,792 bytes
- Description · 170 code points

> Learn how to report Go security vulnerabilities, curate LLM-generated reports, understand PUBLIC, PRIVATE, and URGENT tracks, and follow disclosure and release processes.

**source 依据与判断（7–50, 50–72, 74–155, 157–203 行）**　当前正文明确给出提交规则、LLM 报告人工筛选、PUBLIC/PRIVATE/URGENT 三条处理路径、披露和发布流程。正文中的确认时限、归因条件与紧急发布示例属于细节，摘要没有扩大报告资格或承诺处理结果。

### 45 · `/doc/security/threat-model` · passed

**证据来源**　复用 canonical-en-002 的逐页独立证据。本轮确认 Page ID、route、完整 source SHA-256 和 description 字节均一致。

- Page ID `18ee595e74730a6b822cd823b13063baa820dfdceeadaf41927406ff529314ff`
- English source SHA-256 `c58e1f16eb682643adc1d6a74502920aa1700b02463eca04f26949a0a6fd0b9d` · 2,055 bytes
- Description · 167 code points

> Understand the Go toolchain and standard library threat model, including build safety, runtime execution, memory safety, trust boundaries, and environment assumptions.

**source 依据与判断（9–12, 16–45, 47–59 行）**　五个核心栏目分别是构建、执行、内存安全、信任边界和环境控制，摘要将其呈现为工具链与标准库的威胁模型。

### 46 · `/doc/security/vuln/cna` · passed

**证据来源**　复用 canonical-en-002 的逐页独立证据。本轮确认 Page ID、route、完整 source SHA-256 和 description 字节均一致。

- Page ID `970d9162f36489ed1cea186c70428d536fe1f9485b2e255537b735e3c275cb00`
- English source SHA-256 `baeefa9cc4fcf4983062a2012ebdf4940357d7084333bf470a27a7d00f6e1a73` · 1,759 bytes
- Description · 167 code points

> Understand the scope of the Go CVE Numbering Authority and how to request CVE IDs for public vulnerabilities in eligible Go packages without disclosing private issues.

**source 依据与判断（10–28, 30–41 行）**　Go CNA 的范围、已有公开或维护者准备公开时的申请资格、公开号表单及未公开 Go 漏洞的单独报告路径均清楚。摘要限定于公开漏洞和合资格 Go 包。

### 47 · `/doc/security/vuln/database` · passed

**证据来源**　复用 canonical-en-002 的逐页独立证据。本轮确认 Page ID、route、完整 source SHA-256 和 description 字节均一致。

- Page ID `a69694fb9c89d47440249dfd760d315586297f634d199b13532ac95cbced201f`
- English source SHA-256 `57d52ce73fb1eb5d02a6889de1604bdd9e0edd8617d507a575acf401c228c1a7` · 11,763 bytes
- Description · 171 code points

> Explore the Go vulnerability database, its OSV report schema, HTTP API, bulk downloads, version mapping, excluded reports, and how to contribute vulnerability information.

**source 依据与判断（8–33, 35–140, 142–234, 253–288 行）**　确有 OSV schema、HTTP API、ZIP 批量下载、版本映射、排除规则及贡献/更新说明。摘要将贡献对象概括为漏洞信息，未扩大表单的适用范围。

### 48 · `/doc/security/vuln/editor` · passed

**证据来源**　复用 canonical-en-002 的逐页独立证据。本轮确认 Page ID、route、完整 source SHA-256 和 description 字节均一致。

- Page ID `8eb5e9ea7af00232ebd029ae5dd0682a2c956167f69d073d0bf16de21668e689`
- English source SHA-256 `0b494da11a9af83183ed913e3c72f4bd8e9a7b7a9359a3b5d66a1abbf6145363` · 4,106 bytes
- Description · 157 code points

> Configure Go vulnerability scanning in VS Code or Vim with gopls, understand imports-based diagnostics and govulncheck analysis, and learn their limitations.

**source 依据与判断（8–21, 23–57, 59–64 行）**　VS Code 和 Vim/NeoVim 均有配置，gopls 的 imports 诊断与手动 govulncheck 分析有独立解释，正文也具体列出结果失效和覆盖限制。

### 49 · `/doc/security/vuln/` · passed

**证据来源**　复用 canonical-en-002 的逐页独立证据。本轮确认 Page ID、route、完整 source SHA-256 和 description 字节均一致。

- Page ID `ff777d1f41091a8b8269f4787a6aa78f2097263412b0e01ba0c7cdd73fcf6775`
- English source SHA-256 `67c5adf783fd88accf098042728568e8c9ad3e2a04fb390ba147678a38a2a823` · 7,770 bytes
- Description · 161 code points

> Understand Go vulnerability management, from the curated vulnerability database and reporting pipeline to package discovery, editor integration, and govulncheck.

**source 依据与判断（8–50, 52–105, 107–175 行）**　数据管道收录和整理报告，数据库供 pkg.go.dev、编辑器和 govulncheck 使用。描述传达的是体系入口，和数据库规范或单项工具教程的重心不同。

### 50 · `/doc/` · passed

**证据来源**　复用 canonical-en-002 的逐页独立证据。本轮确认 Page ID、route、完整 source SHA-256 和 description 字节均一致。

- Page ID `43d6ed909ba63bed19612b52dadf0a1ba70d2e1231a25a381a7dfa49b3b2098c`
- English source SHA-256 `1e1ec2ae02d56739bc7491c64cc3d1d3e269423f22566d2a822b06c35c9470e3` · 20,957 bytes
- Description · 160 code points

> Explore Go documentation, from getting started and language references to database access, module development, tools, codewalks, talks, and community resources.

**source 依据与判断（25–83, 85–185, 191–300, 306–425 行）**　文档入口包含入门、语言及模块参考、数据库、开发工具、Codewalks、演讲和社区 Wiki，摘要与目录层级一致。

### 51 · `/doc/install` · passed

**证据来源**　复用 canonical-en-002 的逐页独立证据。本轮确认 Page ID、route、完整 source SHA-256 和 description 字节均一致。

- Page ID `66832f6ada78270be78ec2f96bb339767eb8df5190f1bd71acbc4ca623ebd527`
- English source SHA-256 `bbebc94da105910fb6f002a31a97f859c47202417cba4a0a60d6b1093e731c5c` · 9,570 bytes
- Description · 140 code points

> Download and install Go on Linux, macOS, or Windows, configure paths where needed, and verify your installation with the go version command.

**source 依据与判断（25–67, 71–149, 152–200, 203–242 行）**　三种系统均提供安装及 go version 验证。where needed 准确涵盖 Linux 手配路径、macOS 部分自动配置及 Windows 安装器改环境后的差异。

## 结论

完整审核 51/51。50 项证据在身份和文本不变的前提下复用，第 13 项修订通过，原 finding F-01 已关闭。当前资产结论为 passed。

STOP=before-canonical-source-review-record
