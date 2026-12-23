# zh-CN Integrated Surface 完整独立复评

| 字段 | 值 |
| --- | --- |
| 项目 | `shuijingwan/go-tour-i18n` |
| Locale / 角色 | `zh-CN` · Independent Reviewer |
| 审核日期 | 2026-12-23 |
| Review ID | `20261223-zh-CN-integrated-surface-full-rereview-006` |
| 前序 Review ID | `20261222-zh-CN-integrated-surface-full-rereview-005` |
| Reviewer session | `chatgpt-work-zh-CN-extra-high-full-rereview-20261221-001` |
| 模型与推理级别 | GPT-6.2 · Extra High，依据本 Work 审核会话已确认的配置。 |
| Full rereview | `true` |
| Tour Review ID | `20261222-zh-CN-tour-current-surface-015` |
| Decision | **`passed`** |
| 本轮 findings / exact_findings | **0 / 0** |
| STOP | `before-integrated-surface-record` |

## Mandatory Preflight

| 检查 | 实际结果 |
| --- | --- |
| DOCS_CHECK | `PASS`，已核对冻结 Reviewer 合同的输入、完整判断、精确字段和停止点条款。 |
| DOCS_READ | `docs/INTEGRATED_SURFACE_REVIEW.md`、`docs/PAGE_SEO.md`、`docs/LANGUAGE_DEFECT_EXHAUSTION.md`、`docs/TRANSLATION_TERMINOLOGY.md`、`docs/TERMINOLOGY_GUIDE.md`。本轮冻结字节与已读的 005 版本一致。 |
| MISSING | `none`，针对本轮独立只读审核。 |
| REMOTE_CALLS_USED | `0`。补充站点脚本上下文沿用 005 已核对的同一冻结 upstream ref。 |
| NEXT_ACTION | 交付两份 Reviewer 原件，停止在正式 record 前。 |
| Bundle | `zh-CN-integrated-surface-extra-high-full-rereview-006-reviewer.zip` |
| Bundle bytes | `35193482` |
| Bundle SHA-256 | `b8c6c85884de7eafb05a58d0d71bd8192eeb76a9c4fbac49d8640ddf9d39a538` |
| Scope identity SHA-256 | `5751ec8e16c94caf386a7765b5162d1ab734c0f7874816e734e01d598fbbdaca` |
| Scope 文件 SHA-256 | `615973a2418943303ca09fea21a37fc07111599916ce1cfad58dfcb908f4eba2` |
| 005 Markdown SHA-256 | `e2e190428c22e9878c415c75609beee2fc7aa5ee42b590905711f65e87506716` |
| 005 result SHA-256 | `445c8e10cc6d8ce46675007104dc9063588bb80bfed8a2d370b26d29c0180a25` |
| 006 冻结 render.go SHA-256 | `e5b1769078cb90375b5f5736c3f277bbbab0a40c84f0d280a98b0cbb55053cff` |
| 005 冻结 render.go SHA-256 | `bcafb8f7a0980d65ba08ab7f7a2726b8c56a6df17d8d96e191c87dcd9f0100b5` |

读取 496 个 ZIP 成员，核对 CRC 及 manifest 中 495 个成员的实际 SHA-256 和字节数。确认 template、scope、manifest 的正式 exact-set，复核所有 payload 引用、package closure、TU 候选与验证身份、结构化资产、Page SEO 和术语证据。术语表 SHA-256 为 `8274adcbf02829356d814a6bed6b77bf9e4508d850c0eed7efabd1fcbecbe54c`，独立术语审核为 `20261221-zh-CN-unified-glossary-privacy-001`。005 原件的 evidence SHA 与 JSON 引用一致。正式 record 的实时仓库重验仍留在停止点之后。

115 项 fresh 的源文、目标、表示及 provenance 均与 005 逐项一致。沿用身份一致的独立逐项证据及 52 个 Page 的合法 A-only 资格，分别绑定 `site-v2-shell-qc-007` 和 `learn-docs-v1-qc-045`。针对本轮唯一变化的当前组合代码重新检查三个布局路径、共享导航、目标属性、ARIA 引用、装饰图标及前序结论。证据来自冻结源码和输入的静态核对。

## 覆盖

| 检查对象 | 完成 |
| --- | ---: |
| Homepage Page | 1/1 |
| Learn/Docs Page | 51/51 |
| 关于此项目 | 1/1，72/72 slots |
| 其余 Shell Structured | 4/4 |
| Learn Structured | 7/7 |
| Page SEO | 51/51，含前序已绑定的 12 条刷新 |
| **Fresh 合计** | **115/115** |
| **Tour carried context** | **475/475** |
| **Canonical routes** | **158/158** |

静态重解析 53 个正文资产，核对 929 个链接和 44 个图像实例，以及英中目标、标题和锚点。逐个比对当前 SEO 的 ID、canonical route、原描述及正文绑定。关于页复核 72 个 slots、73 段槽位间保护内容和 Cookie 设置入口。canonical routes 由 Homepage 1 条、Learn/Docs 51 条、关于项目 1 条和 Tour 105 条组成，和原 scope exact-set 相同。两个 `gomod-ref` 机器链接提示对应的完整链接及落点仍成立。当前 Page SEO、关于页和结构化数据的有效证据均可复用。

## N01–N04 前序 findings 复核

| ID | 资产 | 状态 | 独立关闭依据 |
| --- | --- | --- | --- |
| N01 | `_content/site.tmpl` | 已关闭 | 桌面和移动各八个社交链接的目的地及图标精确对应。移动端先得到完整名称，普通打开分支再从两端的名称中移除与冻结文本匹配的打开方式后缀。名称仍含服务名称，移动社交图标使用空 alt。普通页脚导航移除错误的 footer-description 引用。实际带 target="_blank" 的隐私政策与报告问题链接保留该引用，目标 ID 仍存在且唯一。 |
| N02 | `_content/index.md` | 已关闭 | 首页符合旧问题的 14 处模板链接位置按实际 target 核对。入门、下载、学习锚点、普通案例、模块服务及配套普通链接移除其错误的新窗口描述引用。普通案例的名称保留公司及案例研究内容。显式 target="_blank" 的外部案例保留原提示与打开声明。编辑器的 editor-description 不在清理范围。 |
| N03 | `_content/doc/index.html` | 已关闭 | 文档概览中 90 处引用 index-description 且未声明新窗口目标的源链接按当前路径复核。删除的是同页打开链接的对应 IDREF。安装、教程与 Go 语言之旅的原目标和覆盖解析一致。`/doc/install` 的可见 span 同名 download-description 不满足隐藏说明的选择条件。 |
| N04 | `_content/resources.yaml` | 已关闭 | 四个资源卡片中的浅色和深色主题图标都位于 role="presentation" 的 WhyGo-reasonIcon 容器。当前输出为这些装饰图标设置空 alt，不再读出 DevOps 齿轮的错误名称。卡片原标题、说明、图标资源和链接保留；更多使用场景的双翼飞机图片由独立条件保留正确描述。 |

组合修订在 Project、Docs 或 Breadcrumb 布局之后执行，因此覆盖当页最终布局注入的链接。窗口提示的选择同时检查 ID、隐藏说明节点形态和有效 target。删除 IDREF 时保留同一列表中其他引用，真实新窗口分支保留已有提示。社交目的地、公司名称、有效描述节点和 href 均有对应的冻结来源。

桌面三个子菜单触发器和移动三个子菜单入口、三个返回控件均恢复同文档 `href="#"`。根导航的首页链接保持导航语义，学习、包及普通链接沿用各自目标。原版 resolver 对非空 fragment 的保留规则不变，首页到 Learn 的旧在线学习锚点仍映射到当前 `#tutorials`。冻结上游 ref `fda1870763c2d1c14862ea4943971afb20251f11` 的站点脚本提供同一套菜单交互语境。上述判断限于本轮静态组合证据。

## 更早的修订

| ID | 本轮回归检查 |
| --- | --- |
| S01 | 首页双翼飞机仍取共享局部模板的「飞机中的 Go Gopher」。模块服务说明仍链接至 https://proxy.golang.org/，下载入口保有各自目标。 |
| S02 | 桌面五个主菜单中，三个子菜单保有同一个有效的 dropdown-description 引用，两个直达链接不带该引用。八个移动社交目的地均有名称。 |
| L01 | 四个课程条目逐项确认，三处 YAML 折行空格修订保持有效。 |
| L02 | 三个引导式学习卡片的显示句子、术语和目的地仍对应。 |
| L03 | 三个精选教程卡片的中文连贯，文档、Go 语言之旅、Go by Example 的入口及第三项斜体对应。 |
| L04 | 六条引语无原报告的词组断裂，第三条的「理想选择」仍在完整强调范围内。 |

## Tour 015 carried context

| 资产键类别 | 核对数 |
| --- | ---: |
| TU 组合上下文 | 122（103 Page、19 Example） |
| UI | 118 |
| Article metadata | 7 |
| Course SEO | 103 |
| Course SEO 对应 Page 的组合投影 | 103 |
| Other surfaces | 22 |
| 合计 | 475 |

逐键核对 475 项资产的类别、状态、范围、共同证据引用和可重算校验值。对适用 TU 复核 qc-018 候选身份，对 5 个 rich UI 项核对原包的规范化投影。006 内嵌 `integration/context-only-tour.json` 与 015 原 `surface-review.json` 字节一致，SHA-256 为 `56e52d9bb3abdb132aeaeeab8ff6a07f537c351a5ca4ba56708c6877572990ea`。015 通过 Markdown 的 SHA-256 为 `1b5f0e7ad07202f2ea5a4a01c9481a63fde5e0c25fb598986f38ca805b9aa181`。scope 绑定的 Stage A gate 引用 SHA-256 为 `5cb4f5bf274b2cfad645e6a3e6dae5d822263bc30d55106469b664f29eb086fb`。Tour 仍使用自身的组合与导航路径。跨区复核了 Go 语言之旅、Go 语言演练场、共享入口和广告资格。

## 逐项覆盖证据

### Homepage、Learn/Docs Page 和 Page SEO

| Canonical route | Page exact ID | 当前组合核对 | Page SEO |
| --- | --- | --- | --- |
| `/` | `_content/index.md` | 首页 CTA、案例、模块服务、资源插图及导航。N01、N02、N04 已关闭。 | — |
| `/learn/` | `_content/learn/index.md` | Learn 导航、安装入口、卡片和外部学习资源 | 通过 |
| `/doc/tutorial/add-a-test` | `_content/doc/tutorial/add-a-test.html` | 测试正常结果与错误情况，go test | 通过 |
| `/doc/tutorial/call-module-code` | `_content/doc/tutorial/call-module-code.html` | 跨模块调用、go mod edit 与 go mod tidy | 通过 |
| `/doc/tutorial/compile-install` | `_content/doc/tutorial/compile-install.html` | go build、PATH 与 go install | 通过 |
| `/doc/tutorial/create-module` | `_content/doc/tutorial/create-module.html` | go mod init、导出函数和库的组织 | 通过 |
| `/doc/tutorial/database-access` | `_content/doc/tutorial/database-access.md` | MySQL、database/sql 和带参数的查询 | 通过 |
| `/doc/tutorial/fuzz` | `_content/doc/tutorial/fuzz.md` | 字符串反转、失败输入和 UTF-8 | 通过 · 已刷新 |
| `/doc/tutorial/generics` | `_content/doc/tutorial/generics.md` | 整数和浮点数值映射、类型参数与约束 | 通过 |
| `/doc/tutorial/getting-started` | `_content/doc/tutorial/getting-started.html` | Hello, World、模块和外部依赖 | 通过 · 已刷新 |
| `/doc/tutorial/govulncheck-ide` | `_content/doc/tutorial/govulncheck-ide.md` | 编辑器诊断、代码操作和依赖升级 | 通过 |
| `/doc/tutorial/govulncheck` | `_content/doc/tutorial/govulncheck.md` | 诊断报告、调用栈和修复优先级 | 通过 |
| `/doc/tutorial/greetings-multiple-people` | `_content/doc/tutorial/greetings-multiple-people.html` | 姓名切片、问候映射和 API 兼容性 | 通过 |
| `/doc/tutorial/handle-errors` | `_content/doc/tutorial/handle-errors.html` | 错误返回、nil 判断和 log.Fatal | 通过 |
| `/doc/tutorial/` | `_content/doc/tutorial/index.html` | 教程目录和各教程入口 | 通过 |
| `/doc/tutorial/json` | `_content/doc/tutorial/json.md` | encoding/json/v2、编组解组和自定义表示 | 通过 · 已刷新 |
| `/doc/tutorial/module-conclusion` | `_content/doc/tutorial/module-conclusion.html` | 双模块教程回顾与延伸入口 | 通过 |
| `/doc/tutorial/random-greeting` | `_content/doc/tutorial/random-greeting.html` | 切片、随机选取格式与问候消息 | 通过 |
| `/doc/tutorial/web-service-gin` | `_content/doc/tutorial/web-service-gin.md` | Gin 路由、读写唱片数据和 JSON | 通过 |
| `/doc/tutorial/workspaces` | `_content/doc/tutorial/workspaces.md` | 多模块工作区与本地依赖 | 通过 |
| `/doc/database/cancel-operations` | `_content/doc/database/cancel-operations.md` | Context、请求取消与数据库调用 | 通过 |
| `/doc/database/change-data` | `_content/doc/database/change-data.md` | Exec/ExecContext、结果 ID 和行数 | 通过 |
| `/doc/database/execute-transactions` | `_content/doc/database/execute-transactions.md` | 事务的提交、回滚与原子性 | 通过 |
| `/doc/database/` | `_content/doc/database/index.md` | 数据库文档目录、驱动和操作分类 | 通过 · 已刷新 |
| `/doc/database/manage-connections` | `_content/doc/database/manage-connections.md` | 连接池属性、统计与专用连接 | 通过 · 已刷新 |
| `/doc/database/open-handle` | `_content/doc/database/open-handle.md` | 数据库句柄、驱动、连通性与资源释放 | 通过 |
| `/doc/database/prepared-statements` | `_content/doc/database/prepared-statements.md` | sql.Stmt、事务内外的使用和释放 | 通过 · 已刷新 |
| `/doc/database/querying` | `_content/doc/database/querying.md` | 单行、多行、空值和多结果集 | 通过 |
| `/doc/database/sql-injection` | `_content/doc/database/sql-injection.md` | SQL 语句与参数值的边界 | 通过 |
| `/doc/modules/developing` | `_content/doc/modules/developing.md` | 模块开发、API 兼容性与分发 | 通过 |
| `/doc/modules/gomod-ref` | `_content/doc/modules/gomod-ref.md` | 指令参考、Go/工具链和替换撤回 | 通过 |
| `/doc/modules/layout` | `_content/doc/modules/layout.md` | 包、命令与服务器的仓库布局 | 通过 |
| `/doc/modules/major-version` | `_content/doc/modules/major-version.md` | 破坏性变更、分支与主版本路径 | 通过 · 已刷新 |
| `/doc/modules/managing-dependencies` | `_content/doc/modules/managing-dependencies.md` | 依赖项查找、升级、替换和模块代理 | 通过 |
| `/doc/modules/managing-source` | `_content/doc/modules/managing-source.md` | 版本标签、仓库和模块目录布局 | 通过 |
| `/doc/modules/publishing` | `_content/doc/modules/publishing.md` | 依赖整理、测试、标签和发布 | 通过 |
| `/doc/modules/release-workflow` | `_content/doc/modules/release-workflow.md` | 预发布、稳定版、兼容及破坏性变更 | 通过 |
| `/doc/modules/version-numbers` | `_content/doc/modules/version-numbers.md` | 语义化版本、伪版本与兼容性信号 | 通过 · 已刷新 |
| `/doc/security/best-practices` | `_content/doc/security/best-practices.md` | 依赖审查、测试和静态检查 | 通过 · 已刷新 |
| `/doc/security/decisions` | `_content/doc/security/decisions.md` | 对报告问题的分类与范围 | 通过 |
| `/doc/security/fips140` | `_content/doc/security/fips140.md` | 合规模块、设置与模块验证的区别 | 通过 |
| `/doc/security/fuzz/` | `_content/doc/security/fuzz/index.md` | 覆盖率引导、种子语料库和失败结果 | 通过 · 已刷新 |
| `/doc/security/fuzz/technical` | `_content/doc/security/fuzz/technical.md` | 协调器、worker 和模糊测试内部机制 | 通过 |
| `/doc/security/` | `_content/doc/security/index.md` | 安全文档目录及各主题入口 | 通过 |
| `/doc/security/policy` | `_content/doc/security/policy.md` | 公开、私下、紧急报告与披露流程 | 通过 |
| `/doc/security/threat-model` | `_content/doc/security/threat-model.md` | 信任边界、运行和环境假设 | 通过 |
| `/doc/security/vuln/cna` | `_content/doc/security/vuln/cna.md` | CNA 职责与公开漏洞请求 | 通过 |
| `/doc/security/vuln/database` | `_content/doc/security/vuln/database.md` | OSV、数据库接口、版本映射和排除报告 | 通过 |
| `/doc/security/vuln/editor` | `_content/doc/security/vuln/editor.md` | gopls、基于导入的诊断和分析限制 | 通过 |
| `/doc/security/vuln/` | `_content/doc/security/vuln/index.md` | 漏洞数据库、报告及发现工具 | 通过 |
| `/doc/` | `_content/doc/index.html` | 文档总入口、语言参考、工具与社区。N03 已关闭 | 通过 · 已刷新 |
| `/doc/install` | `_content/doc/install.html` | 三种平台的安装和版本验证 | 通过 · 已刷新 |

### Structured 资产

| Exact ID | 当前组合核对 |
| --- | --- |
| `data/site-shell/translation.html` | 72/72 slots，11 个章节。覆盖、反馈、项目及隐私身份、第三方链接和 Cookie 设置入口。 |
| `_content/menus.yaml` | 桌面、移动和页脚共享数据。菜单分组、社交目的地、Go 语言演练场与 Go 语言之旅。 |
| `_content/resources.yaml` | 4 个使用场景、包链接和两套配色图标。装饰图标以空 alt 输出，N04 已关闭。 |
| `_content/site.tmpl` | 共享页眉、导航、页脚、无障碍标记及标题。N01 与 S02 均已关闭。 |
| `_content/testimonials.yaml` | 6 组引语和署名，逐组核对折行与强调，L04 无回归。 |
| `_content/learn/books.yaml` | 5 个图书条目及卡片说明、缩略图和外链。 |
| `_content/learn/cloud.yaml` | 4 个实验条目。当前模板使用前 3 个，全部 4 个均复评。 |
| `_content/learn/courses.yaml` | 4 项课程与解析后的显示句子，L01 无回归。 |
| `_content/learn/guided.yaml` | 3 项引导式学习路径，核对卡片、CTA 和链接，L02 无回归。 |
| `_content/learn/quickstart.yaml` | 3 项精选教程、正常中文折行和目的地，L03 无回归。 |
| `_content/learn/training.yaml` | 5 个培训条目的标题、说明和目的地。首页与 Learn 当前各使用前 4 个。 |
| `_content/learn/tutorials.yaml` | 4 个教程条目。当前模板使用前 3 个，全部 4 个均复评。 |

## 判断与停止点

- N01–N04 全部关闭，S01–S02 与 L01–L04 无回归。新增 findings 为 0。
- Integrated Surface 独立判断为 `passed`。正式 Preview、浏览器运行、Production、HUMAN 和 Integrated Surface record 均为 `NOT RUN`。
- `STOP=before-integrated-surface-record`
