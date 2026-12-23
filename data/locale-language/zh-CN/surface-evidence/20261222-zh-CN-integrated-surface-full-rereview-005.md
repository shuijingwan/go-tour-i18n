# zh-CN Integrated Surface 完整独立复评

| 字段 | 值 |
| --- | --- |
| 项目 | `shuijingwan/go-tour-i18n` |
| Locale / 角色 | `zh-CN` · Independent Reviewer |
| 日期 | 2026-12-22 |
| Review ID | `20261222-zh-CN-integrated-surface-full-rereview-005` |
| 前序 | `20261222-zh-CN-integrated-surface-full-rereview-004` |
| Reviewer session | `chatgpt-work-zh-CN-extra-high-full-rereview-20261221-001` |
| 实际模型与推理级别 | GPT-6.2 · Extra High，依据维护者已核对的本 Work 审核会话选择器。 |
| Full rereview | `true` |
| Tour Review ID | `20261222-zh-CN-tour-current-surface-015` |
| Decision | **`failed`** |
| 前序 findings | **6/6 原缺陷关闭** |
| 本轮 findings / exact findings | **4 / 4** |
| STOP | `before-integrated-surface-record` |

## Mandatory Preflight

| 检查 | 实际结果 |
| --- | --- |
| DOCS_CHECK | `PASS`，已核对现行 Reviewer 只读合同及本轮适用条款。 |
| DOCS_READ | 005 冻结 `docs/INTEGRATED_SURFACE_REVIEW.md`、`docs/PAGE_SEO.md`、`docs/LANGUAGE_DEFECT_EXHAUSTION.md`、`docs/TRANSLATION_TERMINOLOGY.md`、`docs/TERMINOLOGY_GUIDE.md`，均与已读的 004 合同逐字节一致。 |
| MISSING | `none`，针对本轮冻结输入和只读审查。 |
| REMOTE_CALLS_USED | `0` 次 RDC。补读冻结 upstream ref 上的菜单、页面脚本和齿轮 SVG。 |
| NEXT_ACTION | 交付 Reviewer 原件，停止于正式 record 前。 |
| Bundle | `zh-CN-integrated-surface-extra-high-full-rereview-005-reviewer.zip` |
| Bundle bytes | `35184468` |
| Bundle SHA-256 | `8f310cd3a06f8c1ead0ee1f85c2fe7f3f0d117a8182a7449f31890fcfd9d855c` |
| Scope identity SHA-256 | `3b4b880c32179c4a2583aec32a3ee588596df0e606bf84bf1893a2c8a61577b6` |
| Scope 文件 SHA-256 | `06633140698781ad68ae9de99ce2506480dfdd1bc534d7ac7cec7e07298934ff` |
| Glossary SHA-256 | `8274adcbf02829356d814a6bed6b77bf9e4508d850c0eed7efabd1fcbecbe54c` |
| 前序 004 Markdown SHA-256 | `324bcde9c166eed8c3ac8bd6ed07c214ee88db487b260ea69ff39af6e20a6de1` |
| 前序 004 result SHA-256 | `76a135b43f9ee7902e16e0f275ade382a4740ed0f3e6d468fc07b6bea847bb0d` |

实读 005 Bundle 全部 496 个 ZIP 成员，校验 CRC 及 manifest 中 495 个成员的实际 SHA-256 和字节数。Scope、manifest 与 result 模板的 115 项 fresh、475 项 carry 和 canonical routes 一致。核对两份 package closure、正式正文候选及验证引用、结构化证据、当前术语表及其独立审核 `20261221-zh-CN-unified-glossary-privacy-001`。Scope 的实时仓库重验属于正式 record。

005 相对 004 的 115 项英文输入均逐字节相同。目标变动为课程、引导式学习、精选教程和引语四份 Structured，另有 `internal/site/render.go` 组合修订。其余 111 项正文或元数据仍逐项作出本轮独立判断。Home 和 Learn/Docs 的 52 个 Page 继续绑定 A-only finalization `site-v2-shell-qc-007`、`learn-docs-v1-qc-045`，用于本轮完整组合语境。

## 完整覆盖

| 类别 | 覆盖 |
| --- | ---: |
| Homepage Page | 1/1 |
| Learn/Docs Page | 51/51 |
| 关于此项目 | 1/1，72/72 slots |
| 其余 Shell Structured | 4/4 |
| Learn Structured | 7/7 |
| Page SEO | 51/51，含已在 004 同批刷新绑定的 12 条 |
| **Fresh 合计** | **115/115** |
| **Tour carried context** | **475/475** |
| **Canonical routes** | **158/158** |

53 个正文资产的静态解析核对 929 个链接实例、44 个图像实例、标题与锚点。覆核模板展开所消费的菜单、卡片和资源字段，以及受覆盖 URL 的原链接与 canonical route。英中已声明链接目标的逐页多重集合一致。关于页 72 个 slots 与槽位间的 73 段冻结标记逐段对齐，隐私政策、站点反馈与联系、GA4 和百度统计的分别同意条件、广告资格、Cookie 设置按钮及政策链接均复查。关于页统计的 156 个实际内容页与冻结 scope 的 158 条 canonical routes 分别成立，后者另含 Tour 入口和关于页。

51 条 SEO 各自比对完整英中摘要、对应正文和规则。用 Page ID、正文 SHA 和 route 核对 12 条刷新仍绑定 `codex-zh-CN-108` 对应页。标准及 Open Graph 采用同一绑定描述。文档概览的 N03 属于正文链接的组合缺陷。51 条 SEO 未发现独立缺陷。机器提示两条 paragraph-link-split 仍分别对应 `gomod-ref` 的外部分叉、本地目录链接，两个完整链接和锚点已核对。

## Tour 015 carried context

| 类型 | 核对 |
| --- | ---: |
| TU 组合上下文 | 122（103 Page、19 Example） |
| UI | 118 |
| Article metadata | 7 |
| Course SEO | 103 |
| Course SEO 对应 Page 的组合投影 | 103 |
| Other surfaces | 22 |
| 合计 | 475 |

005 carry exact-set 与 004 一致，逐键核实状态、类别、共同证据、内容校验值及适用的 qc-018 候选。内嵌 `integration/context-only-tour.json` 与 Tour 015 的原 `surface-review.json` 字节一致，SHA-256 为 `56e52d9bb3abdb132aeaeeab8ff6a07f537c351a5ca4ba56708c6877572990ea`。015 原通过 Markdown SHA-256 为 `1b5f0e7ad07202f2ea5a4a01c9481a63fde5e0c25fb598986f38ca805b9aa181`，冻结 scope 引用的 Stage A gate SHA-256 为 `5cb4f5bf274b2cfad645e6a3e6dae5d822263bc30d55106469b664f29eb086fb`。五个 rich UI context 通过原包中的规范化投影核对。122 个合法 TU 保留 015 的覆盖和资格。本轮检查了 Go 语言之旅和 Go 语言演练场命名、首页和学习入口、课程目录、冻结语言注册及广告策略的跨区组合。

## 前序 findings

| ID | 资产 | 状态 | 关闭依据 |
| --- | --- | --- | --- |
| S01 | `_content/index.md` | 已关闭 | 当前 render.go 在 Homepage 的资源卡片读取共享 gopher partial 的「飞机中的 Go Gopher」。模块说明末尾的链接在同一个 Hero-footnote 段落中按 go 代码标识定位，href 指向 https://proxy.golang.org/。页首下载按钮和更多平台入口仍保持 /dl 目的地。关于新窗口的独立问题见 N02。 |
| S02 | `_content/site.tmpl` | 原缺陷已关闭 | 8 个移动社交链接按目的地和图标取得具名标签。5 个桌面主菜单中，仅 3 个有子菜单的入口保留提示引用，学习和包两个直达入口移除引用，共享说明只保留一个 ID。移动链接的标签另有组合回归，见 N01。 |
| L01 | `_content/learn/courses.yaml` | 已关闭 | 完整读取 4 个课程条目，比较解析后的全部字段。第 1、2、4 项恢复连续中文，折行转到 Go 与中文的分隔处。标题、URL、图像及段落语义一致。 |
| L02 | `_content/learn/guided.yaml` | 已关闭 | 三个卡片恢复连续的「代码片段，展示」「CLI 应用，并在」「基本的编程原理」。显示分组、链接与原课程内容匹配。 |
| L03 | `_content/learn/quickstart.yaml` | 已关闭 | 三项描述在 YAML 折叠后连续。文档、Go 语言之旅、Go by Example 的目的地和第三项斜体保持对应。 |
| L04 | `_content/testimonials.yaml` | 已关闭 | 六组引语、署名及强调完整比对。第 1、2、5、6 条的词组断裂已消除。第 3 条强调整体覆盖「Go 成为企业构建微服务的理想选择」。第 6 条的现行 representation 释放原两处缩进折行，英文源字节和引语身份保持对应。 |

## 本轮 exact findings

N01 包含本轮修订引入的移动端传播。N02、N03、N04 属于本轮新登记的既有问题。四项均为冻结组合的导航或可访问描述缺陷。

### N01 · 移动社交链接新带入错误的新窗口提示，共享页脚也有同类提示

资产 `_content/site.tmpl` · `surface-integration`

共享模板第 97、160 行的桌面和移动 Header-socialIcon 都是普通 href 链接，均未声明新窗口目标。render.go 第 454–482 行按 href 和图标匹配后，把桌面 aria-label 连同「在新窗口中打开」原样复制到全部 8 个移动社交链接，只设置链接名称和图标 alt。冻结上游 site.js 的移动菜单事件处理只管理展开和焦点，社交链接没有配套的新窗口动作。原 S02 的无名称问题已经关闭，错误的操作结果提示则随修订扩展到了移动端。共享页脚第 188–215 行的菜单链接和版权、服务条款也共用 footer-description，提示新窗口，但这些普通导航链接无对应目标属性。

### N02 · 首页的页内导航与新窗口提示不一致

资产 `_content/index.md` · `surface-integration`

Homepage 的第 44–50 行把「在新窗口中打开入门指南」「在新窗口中打开 Go 下载页面」挂到原生入门和下载链接。第 68–70 行通用 newwindow-description 继续关联第 276–310 行通往本地 /learn/、安装文档和 Learn 区块锚点的普通链接，也关联第 64 行修订后指向模块服务的链接。这些链接缺少新窗口目标，当前 render.go 第 419–422 行只改模块服务 href。冻结上游的首页和站点脚本也没有为这些入口实现新窗口操作。读屏提示因此与普通激活语义不一致。该提示早于本轮修订，S01 所要求的目的地修正已成立。

### N03 · 文档概览把普通导航链接描述成新窗口

资产 `_content/doc/index.html` · `surface-integration`

在 /doc/ 的冻结 Page 中，index-description 文案为「在新窗口中打开。」。静态解析有 90 个引用它且没有 target 的链接。至少第 27 行「安装 Go」、第 30–45 行的本地教程入口及第 58、64 行的两条 /tour/ 导航为普通同页签链接。canonical resolver 只调整目的地，当前共享修复只处理导航下拉菜单和社交链接，冻结上游 godocs.js 也未为这些链接指定新窗口动作。该批量提示会给读屏用户错误的导航预期，源文已有相同问题。

### N04 · DevOps 资源卡片的齿轮图标被描述为球体

资产 `_content/resources.yaml` · `surface-integration`

resources.yaml 第 4 项 DevOps 与站点可靠性使用 /images/icons/gear.svg 与 /images/icons/gear-dark.svg，两种配色都是齿轮图形。该项 iconName 却是「球体」，与第 1 项实际的球体图标共用名称。Homepage 第 208–213 行会取前 4 项并以 iconName 作为两种配色下的图像 alt。冻结上游两份齿轮 SVG 外轮廓一致，差异在配色。冻结英文第 4 项同样使用 Sphere，故问题在资源与可访问描述的绑定。

冻结上游补读以 scope 中 `fda1870763c2d1c14862ea4943971afb20251f11` 为准。导航处理见 `_content/js/site.js` 和 `_content/js/misc.js`，页面处理见 `_content/js/index.js` 及 `_content/js/godocs.js`。齿轮资源见同一 ref 的 `_content/images/icons/gear.svg`、`_content/images/icons/gear-dark.svg`。上述结论基于冻结源码、当前 render 修订和对应资产。未进行浏览器交互复现。

## 逐项覆盖记录

### Homepage、Learn/Docs Page 与 Page SEO

| Canonical route | Page exact ID | 本轮组合对照 | Page SEO |
| --- | --- | --- | --- |
| `/` | `_content/index.md` | 首页 CTA、资源、案例、引语及共享导航。S01 已关闭，见 N01、N02、N04。 | — |
| `/learn/` | `_content/learn/index.md` | Learn 导航、安装入口、卡片和外部学习资源。重新核对精选、引导式卡片和导航标题 | 通过 |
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
| `/doc/` | `_content/doc/index.html` | 文档总入口、语言参考、工具与社区。链接说明问题见 N03 | 通过 · 已刷新 |
| `/doc/install` | `_content/doc/install.html` | 三种平台的安装和版本验证 | 通过 · 已刷新 |

### Structured 资产

| Exact ID | 本轮组合对照 |
| --- | --- |
| `data/site-shell/translation.html` | 72/72 slots，11 个章节，核对翻译覆盖、项目身份、隐私来源与设置入口。 |
| `_content/menus.yaml` | 桌面、移动和页脚共享数据。菜单分组、社交目的地、Go 语言演练场与 Go 语言之旅。 |
| `_content/resources.yaml` | 4 条使用场景及链接、包推荐和两种图标配色，见 N04。 |
| `_content/site.tmpl` | 79 个文本 slots。核对页眉、导航、页脚、跳过链接、图像与元信息。S02 原缺陷已关闭，见 N01。 |
| `_content/testimonials.yaml` | 6 条引语，含完整署名、原措辞和强调。L04 已关闭。 |
| `_content/learn/books.yaml` | 5 个图书条目及卡片说明、缩略图和外链。 |
| `_content/learn/cloud.yaml` | 4 个实验条目。当前模板使用前 3 个，全部 4 个均复评。 |
| `_content/learn/courses.yaml` | 4 条课程，查验完整显示文案、目的地和图像。L01 已关闭。 |
| `_content/learn/guided.yaml` | 3 条引导式学习路径及 Learn 实际卡片组合。L02 已关闭。 |
| `_content/learn/quickstart.yaml` | 3 项精选教程和目标页面。L03 已关闭。 |
| `_content/learn/training.yaml` | 5 个培训条目的标题、说明和目的地。首页与 Learn 当前各使用前 4 个。 |
| `_content/learn/tutorials.yaml` | 4 个教程条目。当前模板使用前 3 个，全部 4 个均复评。 |

## 停止点

- 本轮 Integrated Surface 独立复评为 `failed`。
- 正式 Preview、浏览器运行、Production、HUMAN 和 Integrated Surface record 均为 `NOT RUN`。
- 候选及正式仓库资产保持原样。交付为 Reviewer evidence 与 result 输入。
- `STOP=before-integrated-surface-record`
