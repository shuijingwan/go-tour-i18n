# Integrated Surface 独立审核结果

## Invocation identity

| Field             | Value                                                              |
|-------------------|--------------------------------------------------------------------|
| PROJECT           | `shuijingwan/go-tour-i18n`                                         |
| ROLE              | `Independent Reviewer`                                             |
| LOCALE            | `zh-CN`                                                            |
| REVIEW_ID         | `20261204-zh-CN-integrated-surface-003`                            |
| REVIEWER_SESSION  | `chatgpt-zh-CN-reviewer`                                           |
| MODEL             | `GPT-5.6 High`（由用户提供的选择器状态）                           |
| FORMAL_PROVENANCE | `gpt-5.6-sol-high`                                                 |
| SCOPE_IDENTITY    | `576666e2d35a53a55143dade5597ec1f064556fbec398a65523c2405eb23895a` |
| BUNDLE_SHA256     | `a5a7db5602e367a95abaaa2505ff97c1df4b3eb43d3904005bca26a360840292` |

> 当前聊天无法读取模型选择器；`MODEL=GPT-5.6 High` 与
> `FORMAL_PROVENANCE=gpt-5.6-sol-high` 按本轮 invocation
> 声明记录，未声称已独立核实 UI。

## Input gate and authority

- `INPUT_GATE=PASS`
- `ZIP_SIZE=34,730,735 bytes`
- `ZIP_MEMBERS=339`（含 manifest）
- `MANIFEST_FILE_INVENTORY=338/338`；全部路径、大小和 SHA-256 匹配
- `ZIP_CRC=PASS`
- `MANIFEST_IDENTITY_RECALCULATED=3c74077ff6e6b2be9247ae7ae464c86a7643b910317fda3df33075d9521dbdad`（PASS）
- `SCOPE_IDENTITY_RECALCULATED=576666e2d35a53a55143dade5597ec1f064556fbec398a65523c2405eb23895a`（PASS）
- `FRESH_REVIEW_REQUIRED=43`；Manifest 与 Scope exact-set 一致
- `CARRIED=491`；仅使用必要上下文，不重新评级
- `GLOSSARY_SHA256=8274adcbf02829356d814a6bed6b77bf9e4508d850c0eed7efabd1fcbecbe54c`
- `UNIFIED_GLOSSARY_REVIEW=passed`
- `DOCS_CHECK=PASS`
- `DOCS_READ=INTEGRATED_SURFACE_REVIEW.md; LANGUAGE_DEFECT_EXHAUSTION.md; TRANSLATION_TERMINOLOGY.md; TERMINOLOGY_GUIDE.md`
- `MISSING=none`
- `REPOSITORY_ACCESS=NO`；`RDC=0`；`REMOTE_CALLS_USED=0`

## Review completion

| Result             |  Count |
|--------------------|-------:|
| `REVIEWED_COUNT`   |     43 |
| `UNREVIEWED_COUNT` |      0 |
| `A_COUNT`          |     32 |
| `B_COUNT`          |     11 |
| `C_COUNT`          |      0 |
| `A+B+C`            | **43** |
| `FINDING_COUNT`    |     11 |

Formal decision: **`failed`**。全部 43 项均已审核，但 11 项 B
级问题尚待修订，因此不满足 A-only 接受条件。这不是审核未完成的 BLOCKED
状态。

## Per-asset ratings

|  \# | Source path / owner                                    | Exact Unit ID                                                      | Rating |
|----:|--------------------------------------------------------|--------------------------------------------------------------------|:------:|
|   1 | `_content/doc/database/cancel-operations.md`           | `d799614a9f1efd848505c615a88f2fb0f092ac22f743b3da042e12de1127fd8b` | **A**  |
|   2 | `_content/doc/database/change-data.md`                 | `710755b7111a6d99c424ec6d345cbbe68672a3dab3ba998432cd28fd258b42ce` | **A**  |
|   3 | `_content/doc/database/execute-transactions.md`        | `d61aeba25412a5486456e3e5f2d3910e0bf27381f71b37eba29853d462174a1b` | **B**  |
|   4 | `_content/doc/database/index.md`                       | `4708d52292821a7a838084e4407ab41f240bcfb3d77fc173497374f0e4788b70` | **A**  |
|   5 | `_content/doc/database/manage-connections.md`          | `e1fb550acbf722fc3146f3acdf97ea9fc2a9bb5bfbef7742a40e0a02090d56c2` | **A**  |
|   6 | `_content/doc/database/open-handle.md`                 | `872da6c618956d7ff25dbe8db7d898808b6a78fc1b91244ffcda0f59ce2b1983` | **A**  |
|   7 | `_content/doc/database/prepared-statements.md`         | `99bcfc67d240232a8ae7ad829fcd765e1343185e205b4e48c1f0605b72ed7be1` | **A**  |
|   8 | `_content/doc/database/querying.md`                    | `21946bff61d8f7c52c444edcd122ea398ba80574a8095c37befa936541a9cd4c` | **A**  |
|   9 | `_content/doc/database/sql-injection.md`               | `ca5a4ed9af214836a5b317eb6961c46caa4daf529a5434b12251e58b94b36b16` | **A**  |
|  10 | `_content/doc/index.html`                              | `43d6ed909ba63bed19612b52dadf0a1ba70d2e1231a25a381a7dfa49b3b2098c` | **A**  |
|  11 | `_content/doc/install.html`                            | `66832f6ada78270be78ec2f96bb339767eb8df5190f1bd71acbc4ca623ebd527` | **B**  |
|  12 | `_content/doc/modules/developing.md`                   | `83847dd2c9d2c76a864241e435e527d39c8697366d30bed775f4a77d2da50d9a` | **A**  |
|  13 | `_content/doc/modules/gomod-ref.md`                    | `61c3a8166079f2411ded5981623c0e2c7945ee164f8ac11b17d4f956b214174b` | **A**  |
|  14 | `_content/doc/modules/major-version.md`                | `7eb8c6d141170074062064dfc1367ae28002c16a1cd825ee5666fc73c0e3b8b5` | **A**  |
|  15 | `_content/doc/modules/managing-dependencies.md`        | `82a1f9b16b20d60a538c1873daf9afb5c446aded1d2bff16e3b5650ed6bafb1e` | **A**  |
|  16 | `_content/doc/modules/managing-source.md`              | `cb44a567ce61c076973f88f9dd2bbc98f7cc3bcff87106924270bdc9be6f78a6` | **A**  |
|  17 | `_content/doc/modules/version-numbers.md`              | `9386cbdb9abcc5044d6c66064f00ff3d2fcc864b8def7a63fdebf81e3a62980e` | **A**  |
|  18 | `_content/doc/security/best-practices.md`              | `6ad2588c209947883baa68e81fcba2269136e3292b0f5aedd83b1923ad20192a` | **A**  |
|  19 | `_content/doc/security/fuzz/index.md`                  | `8042e585ed8b19f87a6b95c1e1a71bc43a9ab550e6308731005694a0dd6d061d` | **A**  |
|  20 | `_content/doc/security/fuzz/technical.md`              | `950eb43dcbeff65a683ee58307184e4e75652f9ee881cd046f1c4cf7529498d0` | **A**  |
|  21 | `_content/doc/security/policy.md`                      | `78bb61869a1d012f449488964d8282dda51c0664f2cc8b65c00eec2054f1d166` | **B**  |
|  22 | `_content/doc/security/vuln/cna.md`                    | `970d9162f36489ed1cea186c70428d536fe1f9485b2e255537b735e3c275cb00` | **A**  |
|  23 | `_content/doc/security/vuln/database.md`               | `a69694fb9c89d47440249dfd760d315586297f634d199b13532ac95cbced201f` | **A**  |
|  24 | `_content/doc/security/vuln/editor.md`                 | `8eb5e9ea7af00232ebd029ae5dd0682a2c956167f69d073d0bf16de21668e689` | **A**  |
|  25 | `_content/doc/security/vuln/index.md`                  | `ff777d1f41091a8b8269f4787a6aa78f2097263412b0e01ba0c7cdd73fcf6775` | **A**  |
|  26 | `_content/doc/tutorial/add-a-test.html`                | `393fb67915a49876749590fd6480c9a3482597a9cebdd61e72c9a5f3d1449e2c` | **B**  |
|  27 | `_content/doc/tutorial/call-module-code.html`          | `69b4a569a5bf08fc858a3aee621392dcb718a11e39e1e53842b1dabf25de8a59` | **A**  |
|  28 | `_content/doc/tutorial/create-module.html`             | `704fb9e2968f11379508a1f22a9837e154dd94ef14e4f781ecd7d7ed701a13a3` | **A**  |
|  29 | `_content/doc/tutorial/database-access.md`             | `36346dcd0f2901eadeb8f4ec8c70dc4c0e709457e72ed30880c9e471e18c398a` | **B**  |
|  30 | `_content/doc/tutorial/fuzz.md`                        | `0ecf62b07a368ffb8b06193d58be2c23e812fcbb51bf4f5810c67ef31107d3ff` | **B**  |
|  31 | `_content/doc/tutorial/getting-started.html`           | `5b475205acbf5bd75bf05d04a110ff6d39bbc4e6b377943170aa2151ce86bed8` | **A**  |
|  32 | `_content/doc/tutorial/govulncheck.md`                 | `1829c72166fe3d16154c3f36be4e436b51e8d5ff1725c426d2564bf6a4c44275` | **A**  |
|  33 | `_content/doc/tutorial/greetings-multiple-people.html` | `b49a0f38f79787a87a714c55b10e2987434ebdcd78c2c1cc0480e46523893493` | **B**  |
|  34 | `_content/doc/tutorial/handle-errors.html`             | `66264496c6d846fefd6419e37c58df366152af07523cdd1f81088c8839f0e5ec` | **A**  |
|  35 | `_content/doc/tutorial/index.html`                     | `22e2b081cf7eb38b8a4bba0b99a2157e02e96f415f81f81e561b4aa42f15e957` | **A**  |
|  36 | `_content/doc/tutorial/json.md`                        | `b49d8e873a0f66f6803077eb534583a155d2bd209a032d7c00fba8fea856da5c` | **A**  |
|  37 | `_content/doc/tutorial/random-greeting.html`           | `0895c1f2bf020716e82386c738f1b63ff49194250cf4cf254f9cf346a453fc10` | **B**  |
|  38 | `_content/doc/tutorial/web-service-gin.md`             | `c3dfdb3d129df54ca09e79e21054c0afa5d3ec1bbd4e6cbeb227476bd8dcb0c3` | **B**  |
|  39 | `_content/doc/tutorial/workspaces.md`                  | `b1d98230ae3df4fc789951b9434cebc92a097caf92e0493eb7d4e81f3135ea7e` | **A**  |
|  40 | `_content/index.md`                                    | `f4365d05fcff295676c0964f81058e6485bb0361f8440cbf243220a6acc1e97d` | **B**  |
|  41 | `_content/site.tmpl`                                   | `—（结构化资产，无 TranslationUnit）`                              | **B**  |
|  42 | `_content/testimonials.yaml`                           | `—（结构化资产，无 TranslationUnit）`                              | **A**  |
|  43 | `data/site-shell/translation.html`                     | `—（结构化资产，无 TranslationUnit）`                              | **A**  |

结构化资产没有 TranslationUnit，因此 Unit ID 显示为 N/A；其 exact owner
仍按 Bundle Scope 保留。

## Exact findings and recommendations

以下是最终有效的 11 项 finding。此前对 Index 4 的 `schema` 和 Index 12
的 URL `scheme` 的候选判断，经术语政策复核后撤回，不进入正式结果。

### F001 — \_content/doc/database/execute-transactions.md — `translation-unit-language` — B

- Finding: Index 3 / Unit
  d61aeba25412a5486456e3e5f2d3910e0bf27381f71b37eba29853d462174a1b；位置为
  \### Example 有序列表第 3 项。Target 将代码变量 enough
  插入普通说明文字，形成“确认唱片库存变量 enough
  表明库存足以满足订单”，偏离 Source
  的库存充足性确认。建议改为“确认客户订购的唱片库存充足”。
- Summary: Index 3：普通译文中错误插入代码变量
  enough，导致句意不成立；应改为自然表达“确认客户订购的唱片库存充足”。

### F002 — \_content/doc/install.html — `translation-unit-language` — B

- Finding: Index 11 / Unit
  66832f6ada78270be78ec2f96bb339767eb8df5190f1bd71acbc4ca623ebd527；位置为
  Windows 安装步骤的命令行窗口说明。Target 使用“Command Prompt
  窗口”，而同页普通 command prompt
  已译为“命令提示符”。建议改为“在出现的命令提示符窗口中输入以下命令”。
- Summary: Index 11：Windows 安装步骤将 Command Prompt 留作英文 UI
  名称，与同页“命令提示符”译法不一致。

### F003 — \_content/doc/security/policy.md — `translation-unit-language` — B

- Finding: Index 21 / Unit
  78bb61869a1d012f449488964d8282dda51c0664f2cc8b65c00eec2054f1d166；位置为
  PRIVATE 轨道说明及 Disclosure Process。Target
  使用“主要版本候选版”“最新的两个主要版本”；术语 authority 将 major
  version 定为“主版本”，Index 14
  也使用“主版本”。建议统一为“主版本候选版”及“最新的两个主版本发布”。
- Summary: Index 21：major version 译为“主要版本”，与正式 preferred
  术语“主版本”及同包文档不一致。

### F004 — \_content/doc/tutorial/add-a-test.html — `translation-unit-language` — B

- Finding: Index 26 / Unit
  393fb67915a49876749590fd6480c9a3482597a9cebdd61e72c9a5f3d1449e2c；位置为
  Hello 函数教学注释
  `// 如果未提供 name，则返回一个带有 message 的 error。`。name
  是代码标识符应保留；message 在此处是普通名词，应译为“错误消息”。error
  可作为 Go 类型身份保留，但应改善句式。建议
  `// 如果未提供 name，则返回一个带有错误消息的 error 值。`
- Summary: Index 26：教学注释把普通名词 message
  留为英文，造成不自然混杂；应译为“错误消息”。

### F005 — \_content/doc/tutorial/database-access.md — `translation-unit-language` — B

- Finding: Index 29 / Unit
  36346dcd0f2901eadeb8f4ec8c70dc4c0e709457e72ed30880c9e471e18c398a；位置为
  albumsByArtist 函数注释及完整代码中的重复注释。Target
  `// albumsByArtist 查询艺术家 name 对应的 albums。` 中 name
  是参数标识符，albums 是普通名词，指唱片。建议
  `// albumsByArtist 查询指定艺术家的唱片。`，并同步重复注释。
- Summary: Index 29：albumsByArtist 注释中的普通名词 albums
  未翻译；应与参数标识符 name 区分。

### F006 — \_content/doc/tutorial/fuzz.md — `translation-unit-language` — B

- Finding: Index 30 / Unit
  0ecf62b07a368ffb8b06193d58be2c23e812fcbb51bf4f5810c67ef31107d3ff；位置为页面末尾
  Completed code 的 reverse_test.go。Target 保留
  `// Use f.Add to provide a seed corpus`，而前面的同一代码注释已译为中文。建议统一为
  `// 使用 f.Add 提供种子语料库`。
- Summary: Index 30：Completed code
  中保留英文注释，而同页前面的相同示例已翻译，造成明确的漏译和页面内不一致。

### F007 — \_content/doc/tutorial/greetings-multiple-people.html — `translation-unit-language` — B

- Finding: Index 33 / Unit
  b49a0f38f79787a87a714c55b10e2987434ebdcd78c2c1cc0480e46523893493；位置为
  Hello 和 Hellos 函数教学注释。Target 出现“带有 message 的
  error”“一条问候语 message”。name 等变量名应保留，但此处 message
  是普通自然语言中的消息概念。建议译为“错误消息”“问候消息”，例如
  `// 如果没有提供 name，则返回一个带有错误消息的 error 值。`
  和“与一条问候消息关联起来”。
- Summary: Index 33：Hello/Hellos 教学注释把普通名词 message
  留作英文，需与 name、messages 等标识符区分。

### F008 — \_content/doc/tutorial/random-greeting.html — `translation-unit-language` — B

- Finding: Index 37 / Unit
  0895c1f2bf020716e82386c738f1b63ff49194250cf4cf254f9cf346a453fc10；位置为
  Hello 函数教学注释
  `// 如果未提供 name，则返回一个带有 message 的 error。`。name
  是标识符应保留；message 是普通名词。建议
  `// 如果未提供 name，则返回一个带有错误消息的 error 值。`
- Summary: Index 37：Hello 函数教学注释把普通名词 message
  留作英文，应译为“错误消息”。

### F009 — \_content/doc/tutorial/web-service-gin.md — `translation-unit-language` — B

- Finding: Index 38 / Unit
  c3dfdb3d129df54ca09e79e21054c0afa5d3ec1bbd4e6cbeb227476bd8dcb0c3；位置为
  album 类型、postAlbums、getAlbumByID 及完整代码注释。Target
  `查找 album 中 ID 值...匹配的 album`
  将普通名词误处理为容器关系。应只在类型/变量身份处保留
  album/albums，普通名词译为“唱片”。建议
  `// getAlbumByID 查找 ID 值与客户端发送的 id 参数匹配的唱片，然后将该唱片作为响应返回。`，并统一其他注释中的“album
  唱片记录”等混合表达。
- Summary: Index 38：代码注释混淆 album
  类型标识符与普通名词，getAlbumByID 的译文还引入了错误的“album
  中”容器关系。

### F010 — \_content/index.md — `surface-integration` — B

- Finding: Homepage / Unit
  f4365d05fcff295676c0964f81058e6485bb0361f8440cbf243220a6acc1e97d；位置为
  Online learning 链接。Target href `/learn#online-learning`，但 Learn
  页面没有 online-learning 的 id 或 name；实际锚点为
  selected-tutorials、guided-learning-journeys、self-paced-labs、tutorials、training、featured-books。运行时会规范化
  /learn 路由并保留 fragment，不会映射缺失锚点。此问题在 source
  中也存在，属于当前 public composition
  集成缺陷。建议改用语义匹配的现有锚点，或提供 online-learning 锚点。
- Summary: Homepage 的 /learn#online-learning 链接指向不存在的 Learn
  锚点，无法跳转到目标区块。

### F011 — \_content/site.tmpl — `structured-surface-language` — B

- Finding: Site Shell / owner \_content/site.tmpl，无
  TranslationUnit；位置为 Open Graph og:title。Target 的 og:title 使用
  `- The Go Programming Language`，而同一模板的浏览器 title 已使用
  `- Go 编程语言`。当前 shell_render.go 会改写 html lang 为运行时 locale
  并更新 canonical/og:url，但不会改写
  og:title，因此英文后缀会进入社交分享元数据。建议将该后缀译为
  `Go 编程语言`。
- Summary: Site Shell 的 Open Graph og:title 仍使用英文后缀 The Go
  Programming Language，与同一模板的中文浏览器标题不一致。

## Integrated composition checks

- `site-v2-shell` closure 的 localized file SHA 与本次 Bundle target SHA
  匹配；Homepage、site template、testimonials、translation page
  均绑定同一 shell closure。
- 静态模板中的 `<html lang="en">` 会由当前 `shell_render.go`
  改写为运行时 locale `zh-CN`，因此不作为 finding。
- `og:title` 不会被该运行时重写，因此保留英文后缀，已作为 F011。
- Homepage 的 `#online-learning` 不存在于 Learn 页面锚点集合中，已作为
  F010。
- Canonical route inventory 共 158 条：156 个内容页，加 `/tour/` 入口和
  `/translation/` 项目页面；其中 Tour 104 个内容页（103 节课及 1
  个目录页），Learn 1 页，Docs 50 页，Homepage 1 页。页面中的 156
  统计一致。
- Go Local 已有链接语言 `zh-CN`、`ko-KR`、`fr-FR`、`de-DE`
  与冻结语言策略一致；4 个提交申请的语言
  `sw-TZ`、`kk-KZ`、`fa-IR`、`am-ET` 与 `AdsUnsupported` 集合一致。
- 运行时广告策略确认 `/` 和 `/translation/` 不投放广告；`AdsUnsupported`
  语言在所有项目 surface 禁止广告；Tour 与 Docs
  按各自明确策略控制。Translation Page 的相关描述与当前运行时策略一致。
- `_content/testimonials.yaml`
  的人名、组织名、职务和引述翻译未发现需要阻断的缺陷。
- `menus.yaml`、`resources.yaml`、Learn 页面及培训数据仅作为必要的
  Carried 上下文使用，没有重新评级 491 项 Carried。

## Withdrawn candidate judgments

- Index 4 的
  `schema`：依据术语政策允许社区通用技术术语保留英文，撤回，不构成
  finding，评级 A。
- Index 12 的 URL `scheme`：同样属于可接受的 URL 技术术语，撤回，不构成
  finding，评级 A。
- `worker`、`fork`、`pull request`、`linter`
  等按技术社区用法审查，不因英文形式本身自动判为漏译。
- `fuzz test` 与 `fuzzing` 使用同一中文词形，符合当前正式
  glossary，结合定义与上下文没有升级为 finding。

## Final result

- `REVIEWED_COUNT=43`
- `UNREVIEWED_COUNT=0`
- `A_COUNT=32`
- `B_COUNT=11`
- `C_COUNT=0`
- `A+B+C=43`
- `CARRIED=491`；`CARRIED_RE_RATED=0`
- `FINDING_COUNT=11`
- `DECISION=failed`
- `A_ONLY=NO`
- `REPOSITORY_ACCESS=NO`
- `RDC=0`
- `REMOTE_CALLS_USED=0`
- `IMPORT=NOT_RUN`；`RECORD=NOT_RUN`；`RE_QC=NOT_RUN`；`ACTIVATION=NOT_RUN`；`PUBLICATION=NOT_RUN`

## Recording and landing status

- This JSON is an Independent Reviewer result input, not a recorded
  Integrated Surface receipt.
- `identity_sha256` is intentionally empty, as required before
  `surface-record`.
- `reviewer_markdown.path` is the intended repository-relative path:
  `data/locale-language/zh-CN/surface-evidence/20261204-zh-CN-integrated-surface-003.md`.
- `reviewer_markdown.sha256` is the SHA-256 of this exact Markdown file.
- `REVIEWER_MARKDOWN_LANDING=NOT_RUN` and `SURFACE_RECORD=NOT_RUN`
  because this invocation was explicitly prohibited from accessing the
  repository or RDC.
- Before recording, Maintainer must perform the current first-real-use
  docs → implementation → direct CLI/contract tests gate. The review
  result must remain `failed`; it must not be transformed into PASS or
  used to authorize revision/activation by itself.

唯一下一步：Maintainer Local Terminal 在完成当前仓库的 first-real-use
gate 后，将这两个文件放入上述 repository-relative 路径，并运行
`site-content surface-record --input data/locale-language/zh-CN/surface-evidence/20261204-zh-CN-integrated-surface-003.json`。预期仅记录一份
FAILED 独立审核 receipt；若 exact scope、owner、artifact、session 或
Markdown SHA 不匹配，立即停止并保留原文件。
