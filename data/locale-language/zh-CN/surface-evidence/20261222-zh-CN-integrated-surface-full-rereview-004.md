# zh-CN Integrated Surface 完整独立复评

| 字段 | 值 |
| --- | --- |
| 项目 | `shuijingwan/go-tour-i18n` |
| 角色 | Independent Reviewer |
| 日期 | 2026-12-22 |
| Locale | `zh-CN` |
| Review ID | `20261222-zh-CN-integrated-surface-full-rereview-004` |
| 审核会话 | `chatgpt-work-zh-CN-extra-high-full-rereview-20261221-001` |
| 实际模型与推理级别 | GPT-6.2 · Extra High。依维护者在本 Work 审核会话核对的模型选择器。 |
| Full rereview | `true` |
| Tour Review ID | `20261222-zh-CN-tour-current-surface-015` |
| 判定 | **`failed`** |
| Findings / exact findings | **6 / 6** |
| STOP | `before-integrated-surface-record` |

## Mandatory Preflight

| 检查 | 实测结果 |
| --- | --- |
| DOCS_CHECK | `PASS`。读取冻结 Reviewer Contract、Page SEO 规范、语言缺陷核查规范及统一术语规范。 |
| DOCS_READ | `docs/INTEGRATED_SURFACE_REVIEW.md`、`docs/PAGE_SEO.md`、`docs/LANGUAGE_DEFECT_EXHAUSTION.md`、`docs/TRANSLATION_TERMINOLOGY.md`、`docs/TERMINOLOGY_GUIDE.md` |
| MISSING | `none`，针对本轮只读语言与冻结组合审核。 |
| REMOTE_CALLS_USED | `0` |
| NEXT_ACTION | 交付 Markdown 和合同 JSON，停在正式 record 前。 |
| Reviewer Bundle | `zh-CN-integrated-surface-extra-high-full-rereview-20261222-reviewer.zip` |
| Bundle bytes | `34944974` |
| Bundle SHA-256 | `ff092c169647fd6af617a61fd34ffb06bb556155da50fe4bfcf0a01ff45ed0a4` |
| Scope identity SHA-256 | `8c71d2faccc60c0e403a870e9fc064cb19459307b836fe5612b2b57b0ede1543` |
| Scope 文件 SHA-256 | `0fc7da26a0569dde3b1c9c45f8f39e246818ba771bbec3de1e7b8cd01451b00e` |
| 术语表 SHA-256 | `8274adcbf02829356d814a6bed6b77bf9e4508d850c0eed7efabd1fcbecbe54c` |
| 术语审核 | `20261221-zh-CN-unified-glossary-privacy-001`，通过，已核对冻结记录及 SHA-256。 |

实读 ZIP 中 495 个成员，校验 ZIP CRC 和 manifest 列出的 494 个成员的实际字节数及 SHA-256。核对全部 115 项的源文、译文、source representation、适用的候选和验证身份以及 package closure，校验 475 项 carried scope 绑定。Scope、manifest、result template 的授权范围一致。Currentness 覆盖本次冻结输入，正式 recorder 的实时重验留在停止点之后。

## 覆盖结果

| 类型 | 本轮完成 | 审核依据 |
| --- | ---: | --- |
| Homepage Page | 1/1 | 冻结 Homepage A-only 正文及当前共享资产、路由和无障碍标记的组合。 |
| Learn/Docs Page | 51/51 | 冻结英文及当前已验收译文。逐页核对组合、保护标记、目标和关联 SEO。 |
| 关于此项目 | 1/1 | `/translation/`，完整 72/72 slots，保留 73 段槽位间冻结字节。 |
| 其他 Shell Structured | 4/4 | 菜单、资源、共享模板、见证引语。 |
| Learn Structured | 7/7 | 七份完整数据，含当前卡片模板未取出的同一资产内条目。 |
| Learn/Docs Page SEO | 51/51 | canonical English description、本地化 description、同 closure 的完整 Page 语境，含 12 条刷新。 |
| **Fresh 小计** | **115/115** | 所有正式 fresh assets 均取得本轮独立判断。 |
| **Tour carried context** | **475/475** | 复用已通过的本会话 Extra High Tour 015，检查 exact identity 和跨 Surface 组合。 |
| **Canonical routes** | **158/158** | Homepage 1、Learn/Docs 51、关于项目 1、Tour 105。 |

Homepage 采用 `site-v2-shell-qc-007`，Learn/Docs 采用 `learn-docs-v1-qc-045`。52 份完整英中正文逐一匹配本会话 QC 读取过的冻结正文，其中 Learn/Docs 为 39 项未变正文和 12 项修订正文。Integrated Surface 本轮独立检查当前组合语境，沿用各 Page 已具备的正式 TU 资格。历史 High Integrated Surface 003 未用于赋予本轮任何 fresh 判断。

本轮以冻结页面、结构化数据、渲染消费者、路由和术语表判断。静态解析遍历 52 个 Page 与关于页的链接、标题、锚点和图像，抽取到 929 个链接及 44 个图像实例。英中静态链接目标的出现次数逐页一致，另核对模板展开时引用的数据链接。受覆盖的跨页链接按同一 canonical route 集核对，历史路径按冻结 resolver 的别名和 fallback 语义判定。首页 `/learn#online-learning` 对应 Learn 的 `#tutorials`，其余学习区块锚点对应现行 section。`/doc/tutorial/fuzz#top` 是页面顶部引用。外部目的地的实际响应留待运行验收。

逐条检查 SEO 的 Page ID、正文 source/target SHA、canonical route 及 localized generation。12 条刷新对应 `codex-zh-CN-108` 的 12 个 Page，另外 39 条也逐条进行了本轮独立复评。冻结渲染代码将同一已绑定描述用于标准 description 与 Open Graph description。51 条均未发现独立 SEO 缺陷。

## Tour 015 carry 身份

| 资产键类别 | 核对数 |
| --- | ---: |
| TranslationUnit 组合上下文 | 122（103 Page、19 Example） |
| UI | 118 |
| Article metadata | 7 |
| Course SEO | 103 |
| Course SEO 对应 Page 的组合投影 | 103 |
| Other surfaces | 22 |
| 合计 | 475 |

- 实际内嵌 `integration/context-only-tour.json` 与原 Tour 015 Reviewer ZIP 的 `surface-review.json` 字节一致。SHA-256 为 `56e52d9bb3abdb132aeaeeab8ff6a07f537c351a5ca4ba56708c6877572990ea`。
- 已读取并核对 015 的通过证据。Markdown SHA-256 为 `1b5f0e7ad07202f2ea5a4a01c9481a63fde5e0c25fb598986f38ca805b9aa181`。冻结 scope 绑定的 Stage A gate SHA-256 为 `5cb4f5bf274b2cfad645e6a3e6dae5d822263bc30d55106469b664f29eb086fb`，本轮直接检查的是 gate 引用和对应的通过 Markdown。
- 校验 475 个 exact keys、作用域状态和 015 共同证据引用，校验正文候选及其他可原样重算的投影。5 个 rich UI 项按同一 015 冻结包内的规范化投影核对。122 个 TU 源文与 qc-018 身份、原候选正文和 SHA 对应。
- 核对跨区入口的 Go 语言之旅、Go 语言演练场、Go 本地化目录和语言身份，继续采用 015 的课程锚点及键盘可访问性证据。103 个课程页与两条 Tour 汇总路由合计 105 条 canonical routes；关于页的 104 个 Tour 内容页包含独立目录，入口不另计一页。

## 关于此项目与隐私披露

在 72 个正式 slot 上逐一核对英中语义、链接和保护内容，包含介绍、覆盖、8 个语言版本的现有入口与申请状态、独立审核流程、维护、反馈、广告、项目身份与隐私。156 个内容页由 Homepage 1、Tour 内容 104、Learn/Docs 51 组成。冻结源码中的广告资格与披露中的中文 Tour、Learn/Docs 及四个全站无广告语言相符。

隐私段核对运营者和私密联系渠道、公开反馈边界、托管及内容分发、本地偏好与示例、演练场中继、GA4 基本同意模式、百度统计的独立同意条件、AdSense 与数据交换范围、第三方政策、数据保留及个人信息权利。冻结的 `#privacy` 标题、`data-project-privacy-revoke` 原生按钮与“隐私和 Cookie 设置”文案逐项对应。正文表述保留“按钮可用时”的条件。核对共享组合入口在源码中读取对应按钮标签，运行时的显示与撤回行为留待正式验收。

## Exact findings

### S01 · 首页有两处内容与实际目标不一致

资产 `_content/index.md` · `surface-integration`

首页「更多使用场景」分支在冻结 resources.yaml 的 4 个条目下成立。该卡片在第 254–255 行给 /images/gophers/biplane.svg 提供「Go Gopher 正在玩滑板。」的替代文本，同一个资源在共享模板第 317–318 行明确配对「飞机中的 Go Gopher」，两处关于同一资源的描述冲突。第 64 行模块镜像和校验和数据库说明后的「了解更多。」指向 /dl，与同页标为「下载」的入口是同一个目的地，无法引导读者阅读当前段落所说的模块下载和校验机制。两处对应关系在冻结英文源也存在。

### S02 · 共享移动导航含无名称链接，普通桌面链接收到下拉菜单说明

资产 `_content/site.tmpl` · `surface-integration`

共享模板第 157–162 行的移动「加入交流」循环为 menus.yaml 中的 8 个社交目的地生成图像链接。链接本身没有可访问名称，唯一子元素 img 没有 alt。相同数据在第 94–99 行的桌面分支具有按目的地生成的 aria-label。第 73–78 行还在每次主导航循环中重复生成 id="dropdown-description"，并把「按 Enter 键可打开或关闭下拉菜单」同时挂到无 children、直接导航到 /learn/ 和 pkg.go.dev 的链接。静态标记使读屏用户在移动菜单缺少目的地名称，在桌面普通链接上得到与操作不符的说明。

### L01 · 课程描述的 YAML 折行将空格插入连贯中文

资产 `_content/learn/courses.yaml` · `structured-surface-language`

第 1、2、4 项 content 的普通 YAML 多行标量被折叠成可见空格，分别得到「Go 基础知识， 并将」「Go 题目， 并在」和「你将 构建」。第 4 项直接拆开助动词与谓语，前两项也出现相同折行产物。依该正式 Learn Structured 数据资产的解析值定位。

### L02 · 引导式学习路径卡片的中文在折行处出现可见断裂

资产 `_content/learn/guided.yaml` · `structured-surface-language`

Learn 的 learn-card 将 guided.yaml 的 content 作为卡片正文。第 1、2、3 项折叠后出现「代码片段， 展示」「CLI 应用， 并在」和「基本的 编程原理」。其中第 3 项拆开定语与中心词，另外两项在相同的数据折行边界出现多余间隔。

### L03 · 精选教程卡片的中文在折行处出现可见断裂

资产 `_content/learn/quickstart.yaml` · `structured-surface-language`

Learn 的 selected-tutorials 使用 quickstart.yaml 的 3 个条目。第 1、2、3 项 content 折叠后得到「新项目开始， 也可以」「每个部分 都以」和「带注释的 示例程序」。第 2 项拆开主语与后续副词，第 3 项拆开定语与中心词。各卡片链接目标和第三项的 <i> 标记保持对应。

### L04 · 首页引语将中文词组拆开，且强调范围截断了第三条引语的判断

资产 `_content/testimonials.yaml` · `structured-surface-language`

Homepage 以 {{raw .quote}} 输出引语。块标量内的换行在常规 HTML 文本排版中变成词组内的空格，出现在第 1 条「我们也在 构建」、第 2 条「你可以把 注意力」「自己并不是 在使用」、第 5 条「但我们 发现」「有韧性的 应用」「都不想 再回到」和第 6 条「大多数人 如今」「针对 性能优化」。第 3 条源文强调从 Go 到 ideal choice for companies building microservices 的完整判断，当前 </strong> 在「的理想选择」前结束，使视觉强调只读得出「Go 成为企业构建微服务」，判断核心落在强调范围之外。

## 逐项资产证据

### Homepage、Learn/Docs Page 和 Page SEO

下表每一行包含冻结 Page 正文的组合检查。Learn/Docs 行另列独立 SEO 判断，刷新标识来自冻结 Generation 时间与 Page 修订批次的精确交叉核验。

| Canonical route | Page exact ID | Page 组合与 SEO 对照 | SEO |
| --- | --- | --- | --- |
| `/` | `_content/index.md` | 入门、下载、Go 语言之旅、共享资源、案例和引语。见 S01、S02、L04。 | — |
| `/learn/` | `_content/learn/index.md` | Learn 导航、安装入口、卡片和外部学习资源。卡片正文问题见 L02、L03 | 通过 |
| `/doc/tutorial/add-a-test` | `_content/doc/tutorial/add-a-test.html` | 测试正常结果与错误情况，go test | 通过 |
| `/doc/tutorial/call-module-code` | `_content/doc/tutorial/call-module-code.html` | 跨模块调用、go mod edit 与 go mod tidy | 通过 |
| `/doc/tutorial/compile-install` | `_content/doc/tutorial/compile-install.html` | go build、PATH 与 go install | 通过 |
| `/doc/tutorial/create-module` | `_content/doc/tutorial/create-module.html` | go mod init、导出函数和库的组织 | 通过 |
| `/doc/tutorial/database-access` | `_content/doc/tutorial/database-access.md` | MySQL、database/sql 和带参数的查询 | 通过 |
| `/doc/tutorial/fuzz` | `_content/doc/tutorial/fuzz.md` | 字符串反转、失败输入和 UTF-8 | 通过 · 刷新 |
| `/doc/tutorial/generics` | `_content/doc/tutorial/generics.md` | 整数和浮点数值映射、类型参数与约束 | 通过 |
| `/doc/tutorial/getting-started` | `_content/doc/tutorial/getting-started.html` | Hello, World、模块和外部依赖 | 通过 · 刷新 |
| `/doc/tutorial/govulncheck-ide` | `_content/doc/tutorial/govulncheck-ide.md` | 编辑器诊断、代码操作和依赖升级 | 通过 |
| `/doc/tutorial/govulncheck` | `_content/doc/tutorial/govulncheck.md` | 诊断报告、调用栈和修复优先级 | 通过 |
| `/doc/tutorial/greetings-multiple-people` | `_content/doc/tutorial/greetings-multiple-people.html` | 姓名切片、问候映射和 API 兼容性 | 通过 |
| `/doc/tutorial/handle-errors` | `_content/doc/tutorial/handle-errors.html` | 错误返回、nil 判断和 log.Fatal | 通过 |
| `/doc/tutorial/` | `_content/doc/tutorial/index.html` | 教程目录和各教程入口 | 通过 |
| `/doc/tutorial/json` | `_content/doc/tutorial/json.md` | encoding/json/v2、编组解组和自定义表示 | 通过 · 刷新 |
| `/doc/tutorial/module-conclusion` | `_content/doc/tutorial/module-conclusion.html` | 双模块教程回顾与延伸入口 | 通过 |
| `/doc/tutorial/random-greeting` | `_content/doc/tutorial/random-greeting.html` | 切片、随机选取格式与问候消息 | 通过 |
| `/doc/tutorial/web-service-gin` | `_content/doc/tutorial/web-service-gin.md` | Gin 路由、读写唱片数据和 JSON | 通过 |
| `/doc/tutorial/workspaces` | `_content/doc/tutorial/workspaces.md` | 多模块工作区与本地依赖 | 通过 |
| `/doc/database/cancel-operations` | `_content/doc/database/cancel-operations.md` | Context、请求取消与数据库调用 | 通过 |
| `/doc/database/change-data` | `_content/doc/database/change-data.md` | Exec/ExecContext、结果 ID 和行数 | 通过 |
| `/doc/database/execute-transactions` | `_content/doc/database/execute-transactions.md` | 事务的提交、回滚与原子性 | 通过 |
| `/doc/database/` | `_content/doc/database/index.md` | 数据库文档目录、驱动和操作分类 | 通过 · 刷新 |
| `/doc/database/manage-connections` | `_content/doc/database/manage-connections.md` | 连接池属性、统计与专用连接 | 通过 · 刷新 |
| `/doc/database/open-handle` | `_content/doc/database/open-handle.md` | 数据库句柄、驱动、连通性与资源释放 | 通过 |
| `/doc/database/prepared-statements` | `_content/doc/database/prepared-statements.md` | sql.Stmt、事务内外的使用和释放 | 通过 · 刷新 |
| `/doc/database/querying` | `_content/doc/database/querying.md` | 单行、多行、空值和多结果集 | 通过 |
| `/doc/database/sql-injection` | `_content/doc/database/sql-injection.md` | SQL 语句与参数值的边界 | 通过 |
| `/doc/modules/developing` | `_content/doc/modules/developing.md` | 模块开发、API 兼容性与分发 | 通过 |
| `/doc/modules/gomod-ref` | `_content/doc/modules/gomod-ref.md` | 指令参考、Go/工具链和替换撤回 | 通过 |
| `/doc/modules/layout` | `_content/doc/modules/layout.md` | 包、命令与服务器的仓库布局 | 通过 |
| `/doc/modules/major-version` | `_content/doc/modules/major-version.md` | 破坏性变更、分支与主版本路径 | 通过 · 刷新 |
| `/doc/modules/managing-dependencies` | `_content/doc/modules/managing-dependencies.md` | 依赖项查找、升级、替换和模块代理 | 通过 |
| `/doc/modules/managing-source` | `_content/doc/modules/managing-source.md` | 版本标签、仓库和模块目录布局 | 通过 |
| `/doc/modules/publishing` | `_content/doc/modules/publishing.md` | 依赖整理、测试、标签和发布 | 通过 |
| `/doc/modules/release-workflow` | `_content/doc/modules/release-workflow.md` | 预发布、稳定版、兼容及破坏性变更 | 通过 |
| `/doc/modules/version-numbers` | `_content/doc/modules/version-numbers.md` | 语义化版本、伪版本与兼容性信号 | 通过 · 刷新 |
| `/doc/security/best-practices` | `_content/doc/security/best-practices.md` | 依赖审查、测试和静态检查 | 通过 · 刷新 |
| `/doc/security/decisions` | `_content/doc/security/decisions.md` | 对报告问题的分类与范围 | 通过 |
| `/doc/security/fips140` | `_content/doc/security/fips140.md` | 合规模块、设置与模块验证的区别 | 通过 |
| `/doc/security/fuzz/` | `_content/doc/security/fuzz/index.md` | 覆盖率引导、种子语料库和失败结果 | 通过 · 刷新 |
| `/doc/security/fuzz/technical` | `_content/doc/security/fuzz/technical.md` | 协调器、worker 和模糊测试内部机制 | 通过 |
| `/doc/security/` | `_content/doc/security/index.md` | 安全文档目录及各主题入口 | 通过 |
| `/doc/security/policy` | `_content/doc/security/policy.md` | 公开、私下、紧急报告与披露流程 | 通过 |
| `/doc/security/threat-model` | `_content/doc/security/threat-model.md` | 信任边界、运行和环境假设 | 通过 |
| `/doc/security/vuln/cna` | `_content/doc/security/vuln/cna.md` | CNA 职责与公开漏洞请求 | 通过 |
| `/doc/security/vuln/database` | `_content/doc/security/vuln/database.md` | OSV、数据库接口、版本映射和排除报告 | 通过 |
| `/doc/security/vuln/editor` | `_content/doc/security/vuln/editor.md` | gopls、基于导入的诊断和分析限制 | 通过 |
| `/doc/security/vuln/` | `_content/doc/security/vuln/index.md` | 漏洞数据库、报告及发现工具 | 通过 |
| `/doc/` | `_content/doc/index.html` | 文档总入口、语言参考、工具与社区 | 通过 · 刷新 |
| `/doc/install` | `_content/doc/install.html` | 三种平台的安装和版本验证 | 通过 · 刷新 |

### Structured 资产

| Exact ID | 本轮核对 |
| --- | --- |
| `data/site-shell/translation.html` | 72 slots 全核对。范围与发布说明、11 个 section 的锚点、隐私政策及按钮。 |
| `_content/menus.yaml` | 桌面、移动和页脚共享数据。菜单分组、社交目的地、Go 语言演练场与 Go 语言之旅。 |
| `_content/resources.yaml` | 4 个使用场景。卡片标题、说明、包链接和图标字段。首页由此决定是否显示额外卡片。 |
| `_content/site.tmpl` | 79 个正式文本 slots。共享导航、跳到主要内容、页脚、标题和图片替代文本。见 S02。 |
| `_content/testimonials.yaml` | 6 组引语、署名和强调。见 L04。 |
| `_content/learn/books.yaml` | 5 个图书条目及卡片说明、缩略图和外链。 |
| `_content/learn/cloud.yaml` | 4 个实验条目。当前模板使用前 3 个，全部 4 个均复评。 |
| `_content/learn/courses.yaml` | 4 个课程条目的课程内容和链接。见 L01。 |
| `_content/learn/guided.yaml` | 3 个引导式学习路径条目、卡片正文和链接。见 L02。 |
| `_content/learn/quickstart.yaml` | 3 个精选教程条目，分别通往文档、Go 语言之旅和 Go by Example。见 L03。 |
| `_content/learn/training.yaml` | 5 个培训条目的标题、说明和目的地。首页与 Learn 当前各使用前 4 个。 |
| `_content/learn/tutorials.yaml` | 4 个教程条目。当前模板使用前 3 个，全部 4 个均复评。 |

机器提示用于定位。两个 `paragraph-link-split` 提示落在 `gomod-ref` 的外部分叉和本地目录链接，静态复核保留两条完整链接及对应片段。英语产品名、单独的 Go 标识符和受保护字面量按各自语境核实。

## 停止点

- Integrated Surface 独立复评为 `failed`，6 项 exact findings 对应 6 个正式资产。
- 正式 Preview、浏览器运行、Production 和 HUMAN 验收均为 `NOT RUN`。
- 候选译文、正式资产和生命周期状态保持原样。正式 Integrated Surface record 为 `NOT RUN`。
- `STOP=before-integrated-surface-record`
