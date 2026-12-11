# zh-CN Integrated Surface Independent Review Evidence — Surface 005

- PROJECT: `shuijingwan/go-tour-i18n`
- ROLE: `Independent Reviewer`
- LOCALE: `zh-CN`
- REVIEW_ID: `20261210-zh-CN-integrated-surface-005`
- REVIEWER_SESSION: `chatgpt-zh-CN-reviewer`
- MODEL_PROVENANCE: `gpt-5.6-sol-high`
- REVIEW_DATE: `2026-12-10`
- SEMANTIC_RDC_CALLS: `0`

## 1. Input Gate

`INPUT_GATE=PASS`

| Gate | Result |
| --- | --- |
| Bundle SHA-256 | `39a16cfd79b82ad326b112fa31717a9967a34092643ea7a5cb88e7d97c16aea3` — PASS |
| Bundle bytes | `34944783` — PASS |
| Bundle identity | `ff23faf2e2bf8d114fa18eacefea9d68433c74f75e442ca68b1ca033743a2472` — PASS |
| Scope identity | `b86992503a26294851560e1bbdc22e4ee28f3aec0d0432c32ea5aebe01420834` — PASS |
| Scope SHA-256 | `3a0d9c198aa918cdb5a20615affaa88760727fdd003cdbd30aa259ba4ae98a4f` — PASS |
| Manifest inventory | `339/339` files present; exact SHA-256 and size PASS |
| Fresh exact-set | `43/43` (`learn-docs-v1=39`, `site-v2-shell=4`) — PASS |
| Carried inventory | `491` — PASS; not promoted into fresh rating scope |
| Prospective carried payload | `21` — PASS; context only |
| Canonical routes | `158` — PASS |
| Reviewer model contract | GPT-5.6 Sol + High reasoning — PASS |
| Missing formal input | none |

`manifest.json`、`integrated-surface-scope.json`、`independent-surface-result.template.json` 与全部 manifest inventory bytes 已实际读取并核验。完整 scope 保持 Bundle 原对象，不重建、不修改。

## 2. Authority / evidence actually read

- `authority/docs/INTEGRATED_SURFACE_REVIEW.md`
- `authority/docs/LANGUAGE_DEFECT_EXHAUSTION.md`
- `authority/docs/TERMINOLOGY_GUIDE.md`
- `authority/docs/TRANSLATION_TERMINOLOGY.md`
- `evidence/locales/zh-CN/glossary.yaml`（完整 current glossary）
- current Unified Glossary Review evidence
- 43 项 fresh asset 的完整 source、restored target、source representation 与 provenance
- 21 项 prospective carried payload（仅用于 composition/context comparison）
- `integration/canonical-routes.json`、effective coverage/runtime/public composition evidence
- `integration/internal/site/runtime.go`、`render.go`、`shell_render.go`
- 当前广告 policy/runtime authority
- machine language-review attention candidates（仅作 attention，不自动形成 finding）

## 3. Review method and exhaustion checks

全部 43 项 fresh assets 均按当前 source ↔ restored target 重新独立审核，检查：语义忠实度、完整性、zh-CN 自然度、glossary、protected code/identifier/UI/CLI identity、链接/markup 边界以及 Surface 组合语义。没有沿用 Surface 004 的 A/B/C 作为本轮判断。

额外完成以下遗漏缺陷检查：

- current target 中 residual English/Latin prose 扫描并逐项回到 source representation 判定；残留均为代码、CLI/UI 原文、专名或受保护技术 identity。
- current locale `language_audit` 的显式句末/spacing/clause policy 边界复核；未发现新的 deterministic language defect。
- glossary forbidden term 扫描：`本之旅`、`欢迎使用 Go 编程语言之旅` 均未出现。
- machine attention candidates 全部只作为注意项复核，不把候选自动升级为 finding。
- carried 491 项未重新逐项评级；仅使用正式允许的 carried context 做跨 Surface navigation/terminology/composition 检查。

## 4. Surface 004 finding successor verification

### 4.1 `_content/index.md` — historical `surface-integration`

Frozen Homepage source/target 仍含 `/learn#online-learning`。这本身不等于当前 runtime 导航仍失效。

当前 Bundle 证明：

1. canonical route exact set 包含 `/learn/`；prospective carried `_content/learn/index.md` 是当前本地 Learn target。
2. 当前 Learn target 存在 `id="tutorials"`，并不存在 `id="online-learning"`。
3. `integration/internal/site/runtime.go` 在 destination 解析后先把 `/learn` 对齐到已覆盖 canonical `/learn/`；仅当该 route 确实属于本地 coverage 时，才把 fragment `online-learning` 精确替换为 `tutorials`。
4. `render.go` 与 `shell_render.go` 对实际 `href`/`src` 都调用同一 `ResolveLink`；本地 origin 随后被裁剪为站内路径，因此实际本地导航为 `/learn/#tutorials`。
5. 映射只作用于 local covered `/learn/` + exact `online-learning` fragment；不改变其他 fragment、外部 URL 或 canonical coverage。

结论：Surface 004 的旧 integration finding 在 Surface 005 current runtime composition 中已真实解决，`_content/index.md = A`。

### 4.2 `_content/site.tmpl` — historical `structured-surface-language`

当前 restored target 的 Open Graph title 为：

`{{if strings.HasPrefix .URL "/wiki/"}}Go Wiki: {{end}}{{.title}}{{if ne .URL "/"}} - Go 编程语言{{end}}`

原英文后缀 `The Go Programming Language` 已不存在于该用户可见 metadata 后缀。current closure `32c8852...` 将 `_content/site.tmpl` target 精确绑定到 SHA-256 `bd7adb8bb0dfe5446335d9af95c97f4c230e84fa7caa2183793592feaaa1c2d6`；current structured Generation `cda1e240...` 由 `chatgpt / gpt-5.6-sol-high / chatgpt-zh-CN-generation` 生成，并包含 `Go 编程语言` 与相应 title slot 输出。

结论：Surface 004 的 structured finding 已真实解决，`_content/site.tmpl = A`。

## 5. Other integration predicates

- 4 个申请 Go 官方链接的语言 `sw-TZ`、`kk-KZ`、`fa-IR`、`am-ET` 在 current shared advertising authority 中均为 `AdsUnsupported`；Site v2 `AdPolicy.Enabled` 对该 policy 在所有 Surface 返回 false，符合“全站无广告”约束。
- 本轮只依据 Bundle 中的 current runtime/public composition source 判断，不声称执行了 browser、preview、Production 或 HUMAN gate。
- canonical/public composition、prospective Learn/Docs closure 与 fresh shell context 未发现新的可复现 integration defect。

## 6. Fresh exact-set judgments

| # | Asset | Package | Rating | Evidence summary |
| ---: | --- | --- | :---: | --- |
| 1 | `_content/doc/database/cancel-operations.md` | learn-docs-v1 | A | 取消与 Context 语义、超时示例、教学注释及 protected code identity 完整；无语言缺陷。 |
| 2 | `_content/doc/database/change-data.md` | learn-docs-v1 | A | Exec/Result、参数与示例语义完整；SQL/标识符边界正确。 |
| 3 | `_content/doc/database/execute-transactions.md` | learn-docs-v1 | A | 事务 workflow、Commit/Rollback、Tx 方法及教学注释完整；无遗漏或误译。 |
| 4 | `_content/doc/database/index.md` | learn-docs-v1 | A | 数据库总览、ORM/NoSQL、查询/事务/连接池及专用连接段落完整；术语一致。 |
| 5 | `_content/doc/database/manage-connections.md` | learn-docs-v1 | A | 连接池参数、idle/open/lifetime 行为与 dedicated connection 说明完整。 |
| 6 | `_content/doc/database/open-handle.md` | learn-docs-v1 | A | DB handle、driver、Ping/DSN、连接确认与专用连接语义准确。 |
| 7 | `_content/doc/database/prepared-statements.md` | learn-docs-v1 | A | 预处理语句、Stmt 生命周期及事务/独立执行差异完整。 |
| 8 | `_content/doc/database/querying.md` | learn-docs-v1 | A | 单行/多行查询、Scan、Rows、NULL 与错误处理语义完整。 |
| 9 | `_content/doc/database/sql-injection.md` | learn-docs-v1 | A | 参数化查询与 SQL 注入风险说明准确；代码与 SQL identity 保持正确。 |
| 10 | `_content/doc/index.html` | learn-docs-v1 | A | Docs 首页各主题入口、说明、链接标签与术语完整；无 residual prose defect。 |
| 11 | `_content/doc/install.html` | learn-docs-v1 | A | Linux/macOS/Windows 安装步骤、命令提示符文本及命令边界完整；上一轮空格类问题未复现。 |
| 12 | `_content/doc/modules/developing.md` | learn-docs-v1 | A | 模块开发/发布工作流、设计、版本与依赖管理概览完整。 |
| 13 | `_content/doc/modules/gomod-ref.md` | learn-docs-v1 | A | go.mod 指令参考、语义、示例、metavariable 与 directive identity 完整。 |
| 14 | `_content/doc/modules/major-version.md` | learn-docs-v1 | A | 主版本兼容、导入路径、分支/目录策略完整。 |
| 15 | `_content/doc/modules/managing-dependencies.md` | learn-docs-v1 | A | 依赖添加/升级/替换/本地目录、go get/tidy 等流程完整。 |
| 16 | `_content/doc/modules/managing-source.md` | learn-docs-v1 | A | 仓库/模块布局、单模块/多模块组织与版本控制语义完整。 |
| 17 | `_content/doc/modules/version-numbers.md` | learn-docs-v1 | A | 语义版本、伪版本、预发布与兼容性说明完整。 |
| 18 | `_content/doc/security/best-practices.md` | learn-docs-v1 | A | 安全开发最佳实践、依赖/输入/密码学等说明完整。 |
| 19 | `_content/doc/security/fuzz/index.md` | learn-docs-v1 | A | 模糊测试入口、示例、seed corpus、执行流程与术语完整。 |
| 20 | `_content/doc/security/fuzz/technical.md` | learn-docs-v1 | A | fuzz engine、语料库、变异、覆盖与资源行为说明完整。 |
| 21 | `_content/doc/security/policy.md` | learn-docs-v1 | A | 报告流程、PUBLIC/PRIVATE/URGENT、CVE 与公告流程完整；要求用户选择的英文 UI 文案按实际界面保留。 |
| 22 | `_content/doc/security/vuln/cna.md` | learn-docs-v1 | A | CNA 范围、公开漏洞条件与 CVE 处理说明完整。 |
| 23 | `_content/doc/security/vuln/database.md` | learn-docs-v1 | A | 漏洞数据库、legacy API、OSV schema 与字段定义完整；技术 schema/field identity 保持正确。 |
| 24 | `_content/doc/security/vuln/editor.md` | learn-docs-v1 | A | 编辑器/gopls 漏洞扫描模式、设置与隐私说明完整。 |
| 25 | `_content/doc/security/vuln/index.md` | learn-docs-v1 | A | Go 漏洞管理组件、数据库、govulncheck 与贡献流程完整。 |
| 26 | `_content/doc/tutorial/add-a-test.html` | learn-docs-v1 | A | 测试编写、regex/错误检查、失败/通过输出及导航完整。 |
| 27 | `_content/doc/tutorial/call-module-code.html` | learn-docs-v1 | A | 模块调用、replace/require/go mod tidy 流程及命令输出完整。 |
| 28 | `_content/doc/tutorial/create-module.html` | learn-docs-v1 | A | 模块创建、目录/命令、Hello 示例与 protected name/message identity 正确。 |
| 29 | `_content/doc/tutorial/database-access.md` | learn-docs-v1 | A | 关系型数据库教程从连接、查询到修改/事务的完整流程与示例一致。 |
| 30 | `_content/doc/tutorial/fuzz.md` | learn-docs-v1 | A | fuzz tutorial 的测试、seed、运行、故障复现与修复流程完整。 |
| 31 | `_content/doc/tutorial/getting-started.html` | learn-docs-v1 | A | Hello/quote 模块入门、命令与 CLI 输出完整；英文 proverb 属程序输出，不是漏译 prose。 |
| 32 | `_content/doc/tutorial/govulncheck.md` | learn-docs-v1 | A | govulncheck 教程、CLI 输出及 Informational/More info/fixed in 等实际输出保持正确。 |
| 33 | `_content/doc/tutorial/greetings-multiple-people.html` | learn-docs-v1 | A | map、多姓名问候、兼容性说明与代码 identity 完整。 |
| 34 | `_content/doc/tutorial/handle-errors.html` | learn-docs-v1 | A | 错误返回、errors.New、调用方处理流程完整。 |
| 35 | `_content/doc/tutorial/index.html` | learn-docs-v1 | A | 教程目录、入口与说明完整。 |
| 36 | `_content/doc/tutorial/json.md` | learn-docs-v1 | A | JSON v2 编解码、generic JSON、引用类型、stream/custom marshal 段落完整；代码字符串保持原样。 |
| 37 | `_content/doc/tutorial/random-greeting.html` | learn-docs-v1 | A | 随机问候、formats/rand 与调用示例完整；代码标识符保持正确。 |
| 38 | `_content/doc/tutorial/web-service-gin.md` | learn-docs-v1 | A | Gin REST API 教程端点、handler、JSON、CRUD 与运行测试流程完整。 |
| 39 | `_content/doc/tutorial/workspaces.md` | learn-docs-v1 | A | go.work、use、workspace module replacement 与命令流程完整。 |
| 40 | `_content/index.md` | site-v2-shell | A | Homepage 文案完整；旧 /learn#online-learning 在当前本地 coverage 下由共享 ResolveLink 精确映射到有效 /learn/#tutorials，integration predicate 已解决。 |
| 41 | `_content/site.tmpl` | site-v2-shell | A | 共享 shell 文案完整；og:title 非首页后缀已恢复为“Go 编程语言”，并由 current structured Generation/closure 精确绑定。 |
| 42 | `_content/testimonials.yaml` | site-v2-shell | A | 6 组 testimonial 的职位、公司与引述语义完整；专名保持正确。 |
| 43 | `data/site-shell/translation.html` | site-v2-shell | A | Translation 页面覆盖、workflow、质量、维护、反馈、广告与项目状态文案完整；组合计数/链接语义一致。 |

## 7. Final judgment

- FRESH_REVIEW_COMPLETED: `43/43`
- CARRIED_COUNT: `491`（context only; not re-rated）
- A_COUNT: `43`
- B_COUNT: `0`
- C_COUNT: `0`
- EXACT_FINDING_COUNT: `0`
- DECISION: `passed`
- `findings=[]`
- `exact_findings=[]`

未发现真实未解决语言、structured-surface-language 或 surface-integration finding。按照 current Reviewer Contract，本轮允许 `decision=passed`。

## 8. Reviewer boundary

Reviewer 未修改 candidate，未执行 repository `surface-record`、activation、publication、revision export 或其他 lifecycle mutation。`identity_sha256` 留空，等待正式 recorder 在后续独立步骤生成。
