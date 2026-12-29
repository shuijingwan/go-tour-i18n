# en-GB Integrated Surface 完整独立复评

**DECISION=failed**。输入闸门通过。新审 115/115 项，处理 Language Attention 2,566/2,566 条。2 项正式 finding，25 组上游反馈候选。

## 审核身份和输入闸门

| 字段 | 核验结果 |
| --- | --- |
| PROJECT | shuijingwan/go-tour-i18n |
| LOCALE / ROLE | en-GB / Independent Reviewer |
| REVIEW_ID | `20261229-en-GB-integrated-surface-full-rereview-001` |
| REVIEW_DATE | 2026-12-29（Asia/Shanghai） |
| REVIEWER_SESSION | `chatgpt-work-en-GB-reviewer-20261228-001` |
| GENERATION_SESSION | `01a2bb68-5d3d-7560-b79c-32f424caae08` |
| ACTUAL_MODEL / ACTUAL_EFFORT | GPT-6.2 Sol / xhigh（维护者确认的同一 Reviewer 会话配置） |
| 独立性 | Independent Reviewer 与 Generation 会话标识不同，逐项判断来自本轮阅读 |
| DOCS_CHECK / DOCS_READ / MISSING | PASS / 5 of 5 / NONE |
| INPUT_GATE / CURRENT_CHECK | PASS / 维护者正式 bundle-prepare 及 current-check PASS |
| BUNDLE | `en-GB-integrated-surface-full-rereview-001.zip` |
| BUNDLE_BYTES | 35,366,520 |
| BUNDLE_SHA256 | `0e0ec1dc1c3ffe1de5618cf517e4fa039ed0c2e9814174a8bc2dc308ece6529f` |
| MANIFEST_SHA256 | `7584232df2c9f6c84f050992924a745b228c2ab94aeee82de702ed9c67bf230c` |
| MANIFEST_IDENTITY_SHA256 | `9495175e9ab7fe397ca97aa31cbd1bb9b0207cd307967f0e38f4c49e5a9f6b37` |
| SCOPE_SHA256 | `29f6186b1d7c418e6868461e13a9b8b545da703567ec32865feddf1efc5ac87b` |
| SCOPE_IDENTITY_SHA256 | `32d3a333dd07982195c5fdf69833e20d9e2bcf560d87b1dde262808a12375650` |
| manifest / kind / lifecycle | go-learning/integrated-surface-reviewer-bundle/v1 / integrated-surface-reviewer / go-learning/integrated-locale-surface/v1 |
| version / full_rereview | 1 / true |
| inventory | 清单 494/494 个成员验证路径、大小、SHA256 和 UTF-8（文本）；ZIP 共 495 个成员，含 manifest |
| PUBLIC_ORIGIN | `https://en-gb-go-dev.shuijingwanwq.com/` |
| REMOTE_CALLS_USED | 0（仓库及 RDC） |
| QUOTA_USED | NOT_MEASURED |

两份 Closure 的语义 identity 与原始文件 SHA256 各自核验。Scope 内 source identity 按合同可指向 package/source projection，payload SHA256 绑定具体源文件字节。Source representation、restored target、provenance、TU attempt、验证和 Finalization 已按 exact owner 对齐。Result template 的整个 scope 对象与原始 scope 相等。

| Package Closure | Identity SHA256 | Closure 文件 SHA256 |
| --- | --- | --- |
| learn-docs-v1 | `0fd387f42826fee2dc5ee2ad2083c7333396538e818891a9a5d0b898e25cb21d` | `1576800203618449093558ca308a7e850cb1cb30939255c1c7bf5b3ccdb7a1f3` |
| site-v2-shell | `4319fba02f895b52ae2cca032da5b182a567cf0275616e6aadacc1e85325a5dd` | `c2d4654ed435a95098e6dfdfb4f7a82d10ad5867f0a2ecd1106130df8d2416bf` |

### 已完整读取的规范

| ZIP 成员 | SHA256 |
| --- | --- |
| `authority/docs/LANGUAGE_DEFECT_EXHAUSTION.md` | `fdc1e955f847463f6ab661360aa3e50f193db74e3e6b95d323ce022e8f90d071` |
| `authority/docs/INTEGRATED_SURFACE_REVIEW.md` | `006ab85bdb6bab2c57aff3305ab67746c39828c28af497d715e2fae296de5ced` |
| `authority/docs/TRANSLATION_TERMINOLOGY.md` | `658ce72428d12aa910a75b898b851fc642d5233a6c3cb60c61115891d909982d` |
| `authority/docs/TERMINOLOGY_GUIDE.md` | `ea8789136105e27c05075c04dd644e882459510e7ce6e24ed0679dd864ff0d5a` |
| `authority/docs/PAGE_SEO.md` | `ce71bfa6134257db28cc07e089cdb6e8f0f27fba7f5f2cdd7a21ed691e4220fd` |

### 其他身份

| 正式输入 | SHA256 / 绑定 |
| --- | --- |
| 统一术语表 | `bd6ef61add6de5c6f56372d24eee09c0cf581c39a39ee353a8007dd87014393a` · mandatory 8, preferred 39, forbidden 0, keep 2 |
| Glossary Review | `20261229-en-GB-unified-glossary-004` · `60ef1189795b33176bca334640e2fe7f4c4e4cf70e9eec7426b1175fe25fe54d` · passed |
| Glossary 审核 ZIP | `ba7e57d09709b3718b8bbbdd229c0f396be88d0295e3074bb31e0b1dc44402bf` |
| locale policy | `34ecc9edffe066d3919898e7021664be2ad64b5e53122c3ade21b03983fa7b28` · en-GB-latin-v1 |
| canonical English Page SEO | `a9fbe05b5aea9bae17fcac8ccd96e09a6ac08cac656965719d7e1991273e22ee` |
| Learn/Docs Page SEO asset | `3b25f9129650b5ed80cdde48e421b650ed918c8c50769c2d1b38c364e9c974bc` |
| Tour Stage A | `20261229-en-GB-tour-surface-full-rereview-002` |
| Tour 组合上下文包 | `ba41934c76953d27d0cfc8ef23c3b56772a566d6484a258cdc307d4a2518d2a7` |
| 有效 registry identity | `0a2e3d93cc2ca7c96996d1824977e811799750e662ba786ac66ce9256668d8fe` |
| 有效 registry 冻结上游提交 | `fda1870763c2d1c14862ea4943971afb20251f11` |
| 现有 coverage | `798d7e72e9b2066c53a271d409786300225b03b196108da30c1231341bce4681` |
| prospective 路由清单 | `788e7d00aed322d9a86be706f658a3a61284dce291bcd0cdc387734c1f6c2db8` |
| production identity registry | `cb0897e4a37c4fe10999f2e905a7fb4e89e2ff26ee2fd84d51d5ad720eac392c` |
| language-attention inventory | `1591f25c971b59d7a28bcce21382b4d6ae0d814dc78eb6383a6a61212a49b33a` |

此报告绑定冻结 ZIP、scope 和工作树所选输入。上游提交是 registry 的来源身份。现有 coverage 中已完成的 package 为 Tour。两份 prospective Closure 合并后得到 158 个精确路由，分别为 Tour 105 个、Learn/Docs 51 个、Homepage 和 Translation 各 1 个。Translation 公布的是 156 个独立翻译页面，排除 Tour 入口别名和项目自有 Translation 页。

## 覆盖和组合检查

| 类别 | 完成数 | 分项结论 |
| --- | --- | --- |
| Homepage Page 组合 | 1/1 | 包含共享模板和数据，根路径与 carried Tour 组合有 F02 |
| Learn/Docs Page 组合 | 51/51 | 完整正文和链接已核对；F01 属于独立 Structured owner |
| Site Shell Structured | 5/5（239 槽） | 导航、模板、资源、见证与 Translation 已核对 |
| Learn Structured | 7/7（67 槽） | 第二张 quickstart 卡片有 F01 |
| Learn/Docs Page SEO | 51/51 | 逐页语义范围及正文对照完成 |
| 合计 | 115/115 | UNREVIEWED_COUNT=0 |
| Tour carried | 475 | 整组组合内容已消费，保持既有 Stage A 与 TU 资格 |

### Homepage、Learn 和 Translation

Homepage 的标题、介绍、下载入口、见证引语和四个应用场景按完整页面与其数据来源核对。运行时为镜像、装饰性图标、社交按钮、菜单 IDREF 和同窗口提示提供静态修复。Learn 的 Selected tutorials、guided、cloud、tutorials、training、books 逐一追到模板和资源。Coverage resolver 将 Homepage 的旧片段指向 Learn 的有效教程区，相邻章节和数据筛选保持。见 U01、U02。

Translation 的公开项目名、Go 官方来源和本地项目身份分得清楚。审核了覆盖所列的三组页面、开源链接、贡献与维护流程、联系入口、跨境处理提示、统计与广告选择文案。Privacy and cookie settings 的标签来自当前 Translation，静态代码将其传入共享 chrome。实际 CMP 配置、第三方数据保留及网络请求不属于本 transport 的实测结果。

### 路由、元数据和广告

核对 canonical 与 sitemap 使用 exact covered set、协议和主机。运行时针对本地覆盖路径保留本地站点，未覆盖导航按合约回到 go.dev，显式外站保持原目的地。同页锚点、历史后缀、斜杠与本地路由按当前 resolver 匹配。正式页描述绑定相同 route 和 Page ID，核对了 meta description 与 og:description 的实际消费路径。

语言切换显示 English (United Kingdom)，HTML lang 为 en-GB。Tour 历史项目名在 Tour 独立界面继续使用，站点公共名用于 Translation 与公共项目说明。present 在验证描述中指 Go 教程解析组件。模板、语言注册、编辑器 Run / Format / Reset、技术标识与自然语言分别依其功能使用。

冻结广告政策下 en-GB 属 standard。Homepage 与 Translation 无广告，Tour 和其他页面按注册 policy 判断。从 transport 核对 AdPolicy、Tour head 和站点渲染调用链。文案对四门全站无广告的语言和简体中文 Tour 的描述与静态 policy 一致。原始上游模板里的标签脚本与实际 delivery/chrome 输出存在不同阶段，第三方请求与隐私设置实际行为保留到相应验收。

### Tour carried 组合

读取 integration/context-only-tour.json 的完整 source/target、Tour UI、Article、Course SEO、Examples 与 22 个 runtime/template 上下文。475 项来自 scope 的 carried inventory。manifest 的 context_only_carried 列表实际为空，Tour 上下文通过独立成员提供。

| carried ID 分组 | 数量 | 集成判断 |
| --- | --- | --- |
| tu | 122 | 103 Page 与 19 Example。核对 .play、跳转和教学语言。F02 为组合 owner |
| ui | 118 | 核对目录、导航、反馈、编辑、执行、项目身份及相邻动态状态 |
| seo | 103 | 既有 canonical English / en-GB 元数据与对应课次含义一致地进入组合 |
| seo-page | 103 | 核对用作 SEO 语境的完整 Tour 课次与链接 |
| article | 7 | Welcome、Basics、Flow control、More types、Methods、Generics、Concurrency 的标题和层级与目录组合 |
| surface | 22 | 模板、页脚、语言、代码运行消息和 SEO/公开身份静态检查 |

/tour/list 的可见标题、浏览器标题和描述各自与当前 UI key 与目录模板对应。5 个模块及 7 个 Article 的衔接、富文本链接和课程入口已核对。旧 Basics 与 Using the tour 文案同源问题见 U25。本轮唯一 Tour 相关的本地阻断是 F02 的域名锚点组合。

| Tour 上下文区段 | 检查证据 |
| --- | --- |
| welcome | 5 页互链，14 个语言入口、离线安装、Go Playground 和工具栏。welcome/5 的域名锚点见 F02 |
| basics | 17 页，从 package、函数、变量到短声明、类型推断和课程回跳 |
| flowcontrol | 14 页，for、if、switch、defer 与平方根练习按顺序组合 |
| moretypes | 27 页，指针、结构体、数组、切片、map、range 与函数。greyscale 与代码标识区别明确 |
| methods | 26 页，值/指针接收者、接口、类型断言、错误、Reader、Image 跨教学页一致，colour 保留为自然语言 |
| generics | 3 页，type parameters、comparable、链表泛型和目录端点 |
| concurrency | 11 页，goroutine、通道、select、树练习和 mutex。Go Docs 路由与本地 Learn/Docs 连接 |
| Examples | 19 个，检查与教材的例子、标识、编译标记和术语组合，noughts-and-crosses 注释保留地区化 |

## 正式 findings

### F01 · structured-surface-language

Owner `_content/learn/quickstart.yaml`

Learn 的 Selected tutorials 第二张卡片在 `_content/learn/quickstart.yaml` L6（`url: /tour/` 同一条目，title 槽位 `637684dbcff4978e48fa7ac71e63cb2d5f07706552ada58c147e3dad05fd7471`）。冻结英文和 en-GB 都用 `Tour of Go`。`_content/learn/index.md` L81–84 及 learn-card 的 `.title` 消费使它成为独立课程标题。当前 mandatory 术语、Tour 的 `tour.title`、`/doc/tutorial/` 的正式课程链接及 Translation 页面都使用 `A Tour of Go`。这是 en-GB 对公开课程名的一致性义务。对全部 12 份 Structured Assets、52 份页面组合、51 条 Page SEO 和 Tour 对应标题/目录/课程介绍做同类扫描后，当前可修订工作集只确认此一处独立卡片标题。验收范围为该 `/tour/` 卡片的 title 一项，须与当前正式课程名一致。简短导航、Take a tour CTA、连贯正文的普通简称、目的地和受保护标记均不纳入。

### F02 · surface-integration

Owner `_content/index.md`

Homepage 根路径与 Tour 官方域名锚点的组合身份冲突。冻结官方源和 en-GB `welcome/5` L4 都使用 `[[/][golang.org]]`，正文以该标注指明 Go Playground 的官方服务归属。英文根路径与该官方标签相符。当前 scope 把 `/` 绑定至 en-GB 项目 Homepage；`internal/tour/tour.go` 的 `parseLesson` 渲染保留相对锚点，`internal/site/render.go` L101–114 将 `/tour/lesson/` 交给 Tour handler，`_content/tour/static/js/app.js` L43–49 按链接的 `/` 跳转，prospective 路由的 `/` 是 `_content/index.md`。因此课程中标注为 `golang.org` 的链接指往 `https://en-gb-go-dev.shuijingwanwq.com/`，将独立本地站点表述为官方域名。归属是项目运行时组合，不是 TU 译文。扫描了 103 个 Tour Page 的根路径、显式域名标签、Tour shell 导航及 52 份本地正文和 12 份 Structured 实际消费者。唯一同类错配为上述带显式官方域名标签的锚点；普通 Go 教程导航及项目 Homepage 图标的根路径都不适用。修订验收限此官方服务归属锚点，核对客户端和可预渲染路径的目标均为官方站点。范围排除冻结 `.article` 内容修改及普通本地导航。

F01 的 Structured owner 与 F02 的 fresh integration owner 均无 TU artifacts。当前没有独立 TU 或 Page SEO 文案 finding。

## 逐资产核对

每行使用实际 scope owner 或 Page ID，附 source、restored target 字节身份前缀。正文行 ID 为 exact Unit ID，SEO 行的同一 ID 使用正式 page-seo: 前缀。上游反馈单列。

| 序 | Page owner | Route | Unit ID | Source / target | 组合判断 |
| --- | --- | --- | --- | --- | --- |
| 1 | `_content/doc/database/cancel-operations.md` | `/doc/database/cancel-operations` | `d799614a9f1efd848505c615a88f2fb0f092ac22f743b3da042e12de1127fd8b` | `c71ef831003d` / `f32673461203` | 完成。Context、超时与取消的标题和交叉链接一致，英式双 l 用于正文。数据库驱动能否中止工作的上游限定不影响组合。 |
| 2 | `_content/doc/database/change-data.md` | `/doc/database/change-data` | `710755b7111a6d99c424ec6d345cbbe68672a3dab3ba998432cd28fd258b42ce` | `7d33ffb19044` / `7ae8cbcf11d7` | 完成。Exec、ExecContext、保留连接与预处理表按正确角色链接。 |
| 3 | `_content/doc/database/execute-transactions.md` | `/doc/database/execute-transactions` | `d61aeba25412a5486456e3e5f2d3910e0bf27381f71b37eba29853d462174a1b` | `3e8e4ee10717` / `9c1820e93231` | 完成。事务步骤、延迟回滚、上下文和取消链接一致。库存并发示例的限制属于上游。 |
| 4 | `_content/doc/database/index.md` | `/doc/database/` | `4708d52292821a7a838084e4407ab41f240bcfb3d77fc173497374f0e4788b70` | `8335626ef100` / `22e5f33dd331` | 完成。数据库目录的 ORM、驱动、事务、连接池与取消均有单独着陆内容。 |
| 5 | `_content/doc/database/manage-connections.md` | `/doc/database/manage-connections` | `e1fb550acbf722fc3146f3acdf97ea9fc2a9bb5bfbef7742a40e0a02090d56c2` | `c0af88c4644c` / `164ddd44650c` | 完成。连接池上限、统计和独占连接的区别保留。空闲连接数、连接生命周期及显式释放各有边界。 |
| 6 | `_content/doc/database/open-handle.md` | `/doc/database/open-handle` | `872da6c618956d7ff25dbe8db7d898808b6a78fc1b91244ffcda0f59ce2b1983` | `544c86d91896` / `f4101164e7be` | 完成。句柄、驱动、Ping、凭据和资源清理区分清楚。英式 initialise、customise 正确。 |
| 7 | `_content/doc/database/prepared-statements.md` | `/doc/database/prepared-statements` | `99bcfc67d240232a8ae7ad829fcd765e1343185e205b4e48c1f0605b72ed7be1` | `37854cb2a8e7` / `36cc3cd9345c` | 完成。API、表格及 behaviour 标题与 #behavior 锚点共存，未改标识。上游示例错误另列。 |
| 8 | `_content/doc/database/querying.md` | `/doc/database/querying` | `21946bff61d8f7c52c444edcd122ea398ba80574a8095c37befa936541a9cd4c` | `02e399c4e8b9` / `00bb02c986d4` | 完成。单行、多行、NULL、Scan 及错误处理的交叉链接一致。多个结果集按 NextResultSet 分次处理。 |
| 9 | `_content/doc/database/sql-injection.md` | `/doc/database/sql-injection` | `ca5a4ed9af214836a5b317eb6961c46caa4daf529a5434b12251e58b94b36b16` | `b8dac8aa9f02` / `d2979c7369d5` | 完成。防御性示例和参数化语义保留，链接与查询页的风险提示一致。 |
| 10 | `_content/doc/index.html` | `/doc/` | `43d6ed909ba63bed19612b52dadf0a1ba70d2e1231a25a381a7dfa49b3b2098c` | `1e1ec2ae02d5` / `b5dde34a44f0` | 完成。目录参考、教程、数据库、模块、工具与 Wiki 按覆盖路径及上游回退组合，动态去除虚假的新窗口提示。 |
| 11 | `_content/doc/install.html` | `/doc/install` | `66832f6ada78270be78ec2f96bb339767eb8df5190f1bd71acbc4ca623ebd527` | `bbebc94da105` / `bbebc94da105` | 完成。三操作系统标签、下载标识、路径和 go version 验证步骤完整。上游提示符和 GOBIN 条件另列。 |
| 12 | `_content/doc/modules/developing.md` | `/doc/modules/developing` | `83847dd2c9d2c76a864241e435e527d39c8697366d30bed775f4a77d2da50d9a` | `b536e0961890` / `90bae5d1a817` | 完成。发布流程、pkg.go.dev、兼容性、版本和分散发布的链接保持。 |
| 13 | `_content/doc/modules/gomod-ref.md` | `/doc/modules/gomod-ref` | `61c3a8166079f2411ded5981623c0e2c7945ee164f8ac11b17d4f956b214174b` | `f2d3e578640d` / `9d196570ca52` | 完成。核对全部 go.mod 指令、版本差异、工具、替换和回退作用域。两处折行链接及其锚点与目的段对应。 |
| 14 | `_content/doc/modules/layout.md` | `/doc/modules/layout` | `1f0b19526793895c0674f7c3c1e0dafd9f37247b4aa215d0e8be1c0b8c79de8f` | `3cf064a34e84` / `cc3d72b280cb` | 完成。目录树和 import path 的例子身份保持，organising 与容器化拼写正确。 |
| 15 | `_content/doc/modules/major-version.md` | `/doc/modules/major-version` | `7eb8c6d141170074062064dfc1367ae28002c16a1cd825ee5666fc73c0e3b8b5` | `7d052c1b96c1` / `7d052c1b96c1` | 完成。分支、稳定历史和模块路径例子对齐；v2 路径规则的上游表述范围另列。 |
| 16 | `_content/doc/modules/managing-dependencies.md` | `/doc/modules/managing-dependencies` | `82a1f9b16b20d60a538c1873daf9afb5c446aded1d2bff16e3b5650ed6bafb1e` | `0d0ba363e021` / `30118d44ddea` | 完成。定位包、版本选择、replace、预发布、工具依赖、代理与本地目录链接均核对，synchronising 可见标题和原锚点共存。 |
| 17 | `_content/doc/modules/managing-source.md` | `/doc/modules/managing-source` | `cb44a567ce61c076973f88f9dd2bbc98f7cc3bcff87106924270bdc9be6f78a6` | `9edc5cfdd586` / `83eed1113869` | 完成。licence 作名词、LICENSE 作文件身份。目录、版本标签和发布工作流连接相符。 |
| 18 | `_content/doc/modules/publishing.md` | `/doc/modules/publishing` | `5ee7bd778685db6b3885a35a607b0af28a81437f1677a05fdf55b659db33212f` | `b01eeb7a552c` / `b01eeb7a552c` | 完成。标签、测试、推送与模块代理定位保持，go get 以消费者角度验证发布。 |
| 19 | `_content/doc/modules/release-workflow.md` | `/doc/modules/release-workflow` | `886f502d9e4128efdf2e9582a3ec0cc0c0cd99e8135ecd7bb4452a1bc759894e` | `27cf24c2eb87` / `e36b73b3f0f0` | 完成。v0、预发布、v1、兼容及破坏性变更按顺序链接；上游结构体兼容性风险另列。 |
| 20 | `_content/doc/modules/version-numbers.md` | `/doc/modules/version-numbers` | `9386cbdb9abcc5044d6c66064f00ff3d2fcc864b8def7a63fdebf81e3a62980e` | `43668bda4143` / `43668bda4143` | 完成。伪版本、版本表及后缀说明与导航一致，原文 go.mod 例子无法解析，风险另列。 |
| 21 | `_content/doc/security/best-practices.md` | `/doc/security/best-practices` | `6ad2588c209947883baa68e81fcba2269136e3292b0f5aedd83b1923ad20192a` | `9f1184cde643` / `1f1a745f5c28` | 完成。安全检测、依赖、竞态与 vet 使用合适的 en-GB 动词。竞态检测器只提供对已执行路径的判断。 |
| 22 | `_content/doc/security/decisions.md` | `/doc/security/decisions` | `fc2d2f432e4c29e9438fbd05a98ef10e50076d18aa8717e60fef48bd12357d1e` | `6c15e82b42de` / `3510f97fb834` | 完成。defence、colour、behaviour、sanitisation 地区化一致。内存数值是原文风险。 |
| 23 | `_content/doc/security/fips140.md` | `/doc/security/fips140` | `ef70334443b30eda39eee1ed2c859902bc15188a4bfa169ce92eed494c8d1caa` | `d55a972d3019` / `d55a972d3019` | 完成。版本、模块、标志、证书编号和警示身份保持。引用的现行外部状态不在本轮验证范围。 |
| 24 | `_content/doc/security/fuzz/index.md` | `/doc/security/fuzz/` | `8042e585ed8b19f87a6b95c1e1a71bc43a9ab550e6308731005694a0dd6d061d` | `69bd18d0702c` / `b4e4489ec044` | 完成。fuzz test、fuzz target、语料、失败复现与技术细节的路径对应，英式派生词正确。 |
| 25 | `_content/doc/security/fuzz/technical.md` | `/doc/security/fuzz/technical` | `950eb43dcbeff65a683ee58307184e4e75652f9ee881cd046f1c4cf7529498d0` | `30f0008d41be` / `97af455aa8b2` | 完成。进程、覆盖计数、语料及最小化相互区分，minimisation 可见，固定锚点保留。 |
| 26 | `_content/doc/security/index.md` | `/doc/security/` | `af62754d826787432e6e62938ba1239da4705c0a9912b24f7fe0567949595dc8` | `272aa1d0fb5c` / `0dceb99a3464` | 完成。安全总入口按工具、政策、fuzzing 和 crypto 路由到相关页面，原文中重复的 crypto 链接独立列。 |
| 27 | `_content/doc/security/policy.md` | `/doc/security/policy` | `f29d6d91e08b3ab5bd6cddac5b6be3a3081957ba8d92d0c39a4f6858b802b3a9` | `36017dd3a399` / `e4a43890297e` | 完成。保密渠道、PUBLIC/PRIVATE/URGENT、历史标识和流程保持，categorised、labelled 正确。 |
| 28 | `_content/doc/security/threat-model.md` | `/doc/security/threat-model` | `18ee595e74730a6b822cd823b13063baa820dfdceeadaf41927406ff529314ff` | `c58e1f16eb68` / `bfb9aef72752` | 完成。构建、执行、内存、信任及包级模型边界保留，注意构建阶段与运行阶段的不同保障。 |
| 29 | `_content/doc/security/vuln/cna.md` | `/doc/security/vuln/cna` | `970d9162f36489ed1cea186c70428d536fe1f9485b2e255537b735e3c275cb00` | `baeefa9cc4fc` / `baeefa9cc4fc` | 完成。CNA 资格、适用范围和非公开问题须走正式安全渠道的强调保持。 |
| 30 | `_content/doc/security/vuln/database.md` | `/doc/security/vuln/database` | `a69694fb9c89d47440249dfd760d315586297f634d199b13532ac95cbced201f` | `57d52ce73fb1` / `d2346c688117` | 完成。OSV 字段、HTTP 端点、批量索引、版本映射、例外与审查状态可区分。术语 unrecognised 合适，字段数和审查矛盾见上游表。 |
| 31 | `_content/doc/security/vuln/editor.md` | `/doc/security/vuln/editor` | `8eb5e9ea7af00232ebd029ae5dd0682a2c956167f69d073d0bf16de21668e689` | `0b494da11a9a` / `0b494da11a9a` | 完成。gopls 的导入诊断和实际调用分析有各自设置与限制，命令显示名的上游差异另列。 |
| 32 | `_content/doc/security/vuln/index.md` | `/doc/security/vuln/` | `ff777d1f41091a8b8269f4787a6aa78f2097263412b0e01ba0c7cdd73fcf6775` | `67c5adf783fd` / `c23913b7a740` | 完成。数据库、报告管线、CNA、pkg.go.dev、编辑器与 govulncheck 入口对应；analyse、prioritise、Labelling 地区化自然。 |
| 33 | `_content/doc/tutorial/add-a-test.html` | `/doc/tutorial/add-a-test` | `393fb67915a49876749590fd6480c9a3482597a9cebdd61e72c9a5f3d1449e2c` | `d5ea155f2573` / `5881739c7ffd` | 完成。有效返回、空名错误及主动制造失败的测试顺序完整，testing、go test、函数名和相邻课程入口一致。 |
| 34 | `_content/doc/tutorial/call-module-code.html` | `/doc/tutorial/call-module-code` | `69b4a569a5bf08fc858a3aee621392dcb718a11e39e1e53842b1dabf25de8a59` | `e15097929f14` / `5deec2ece2d0` | 完成。require 与本地 replace 的不同作用、go mod tidy、两个模块路径均对应教程，synchronise 自然。 |
| 35 | `_content/doc/tutorial/compile-install.html` | `/doc/tutorial/compile-install` | `ac96ff288b73304d3c61dcee7965ec6e2ff3da2d71518b9b952b44af38ec8a22` | `207de8898cef` / `da52239432cb` | 完成。构建与安装步骤、GOBIN 路径和两类 shell 条件分开，a couple of new 地区表达自然。Windows 原文限制单列。 |
| 36 | `_content/doc/tutorial/create-module.html` | `/doc/tutorial/create-module` | `704fb9e2968f11379508a1f22a9837e154dd94ef14e4f781ecd7d7ed701a13a3` | `e86bbbcbb07d` / `6062a716b281` | 完成。module path、包、导出名、短声明和格式字符串对应例子，与 Tour Exported names 语义一致。 |
| 37 | `_content/doc/tutorial/database-access.md` | `/doc/tutorial/database-access` | `36346dcd0f2901eadeb8f4ec8c70dc4c0e709457e72ed30880c9e471e18c398a` | `006b82bedadb` / `e65a1284c5e6` | 完成。MySQL 环境、凭据、连接、单多行和 INSERT 流程完整，原文 Row/Rows 指代单列。 |
| 38 | `_content/doc/tutorial/fuzz.md` | `/doc/tutorial/fuzz` | `0ecf62b07a368ffb8b06193d58be2c23e812fcbb51bf4f5810c67ef31107d3ff` | `91f902e95484` / `7692d7c47fff` | 完成。UTF-8、字节和 rune、种子与失败回放分段一致。地区化保持 API 和测试输入。源示例的机制表述及测试风险单列。 |
| 39 | `_content/doc/tutorial/generics.md` | `/doc/tutorial/generics` | `044093be1c7e66e84990fe9a66555c6915d8b7218335291cb5cc6badb6888292` | `c15398a80cb6` / `586ab2edf710` | 完成。核对两种 map、类型参数与约束、可省略类型实参、Number 接口和 Run 链接。Go Playground 与 initialise 符合当前词表。 |
| 40 | `_content/doc/tutorial/getting-started.html` | `/doc/tutorial/getting-started` | `5b475205acbf5bd75bf05d04a110ff6d39bbc4e6b377943170aa2151ce86bed8` | `b4794678dc33` / `b4794678dc33` | 完成。安装、创建 hello 模块、fmt、外部 quote 依赖、go.mod 和 go.sum 的组合语义保持。英国英语自然。 |
| 41 | `_content/doc/tutorial/govulncheck-ide.md` | `/doc/tutorial/govulncheck-ide` | `019f0fdcf18ddaffbb42b88a1cd2aae11f9e7f8dddcb0f16916113933357fa5f` | `b0173a57e407` / `b0173a57e407` | 完成。四步诊断流程、VS Code Go 命令标识、截图说明、两个诊断层次及导航核对。 |
| 42 | `_content/doc/tutorial/govulncheck.md` | `/doc/tutorial/govulncheck` | `1829c72166fe3d16154c3f36be4e436b51e8d5ff1725c426d2564bf6a4c44275` | `6517f5eb2bc7` / `7c25fc15b34d` | 完成。验证样例依赖、报告解读、影响范围、修复选择及版本流程，prioritise、analyse、initialise 等地区词形自然，标识保持。 |
| 43 | `_content/doc/tutorial/greetings-multiple-people.html` | `/doc/tutorial/greetings-multiple-people` | `b49a0f38f79787a87a714c55b10e2987434ebdcd78c2c1cc0480e46523893493` | `8119036dcc03` / `3f4e21c06a35` | 完成。Hellos 的单个 slice 参数、map、空名错误及兼容性衔接完整。源句 multiple parameters 另列。 |
| 44 | `_content/doc/tutorial/handle-errors.html` | `/doc/tutorial/handle-errors` | `66264496c6d846fefd6419e37c58df366152af07523cdd1f81088c8839f0e5ec` | `10e61d7f5009` / `504849b5a8be` | 完成。空串、非 nil 错误、调用方日志和退出的行为与教程代码对齐，导航至随机问候。 |
| 45 | `_content/doc/tutorial/index.html` | `/doc/tutorial/` | `22e2b081cf7eb38b8a4bba0b99a2157e02e96f415f81f81e561b4aa42f15e957` | `c9ecfeee2bb8` / `c9ecfeee2bb8` | 完成。逐条核对教程表、标题与目标页面，A Tour of Go 在独立课程链接中使用正式名。 |
| 46 | `_content/doc/tutorial/json.md` | `/doc/tutorial/json` | `b49d8e873a0f66f6803077eb534583a155d2bd209a032d7c00fba8fea856da5c` | `9bb5bed860a7` / `b40ec3002e08` | 完成。从编码、解码、any 和引用类型到流式、自定义表示完整。七处 marshalling 系列地区词形适当，技术接口保持。上游样例错误单列。 |
| 47 | `_content/doc/tutorial/module-conclusion.html` | `/doc/tutorial/module-conclusion` | `8eafdd7a23781d41ad01de6a5b46d597b781d0ef9c085dcba81918b0f2550991` | `94311530fc64` / `94311530fc64` | 完成。总结两模块中的库与调用方，后续资源与多页教程衔接。句中 Tour of Go 是普通交叉引用。 |
| 48 | `_content/doc/tutorial/random-greeting.html` | `/doc/tutorial/random-greeting` | `0895c1f2bf020716e82386c738f1b63ff49194250cf4cf254f9cf346a453fc10` | `9951ede23629` / `9951ede23629` | 完成。随机格式、slice、math/rand、Gladys 参数和输出保持；关于底层数组大小的原文错误单列。 |
| 49 | `_content/doc/tutorial/web-service-gin.md` | `/doc/tutorial/web-service-gin` | `c3dfdb3d129df54ca09e79e21054c0afa5d3ec1bbd4e6cbeb227476bd8dcb0c3` | `3342ff17a8b0` / `70d47e9b7a3f` | 完成。逐段核对 GET、POST、按 ID、HTTP 状态、三个操作和完成代码。serialise 等地区化一致。上游并发风险单列。 |
| 50 | `_content/doc/tutorial/workspaces.md` | `/doc/tutorial/workspaces` | `b1d98230ae3df4fc789951b9434cebc92a097caf92e0493eb7d4e81f3135ea7e` | `4991323de780` / `98a184e074c8` | 完成。go.work、use、两个模块、clone 和跨模块本地变更按例子的运行顺序核对。模块单复数源问题单列。 |
| 51 | `_content/index.md` | `/` | `f4365d05fcff295676c0964f81058e6485bb0361f8440cbf243220a6acc1e97d` | `7765e289fc5a` / `20669cc46bb8` | 完成 · F02。首页 Get Started、下载、模块镜像连接、课程序言、Playground、见证引语和资源卡片与共享数据组成完整。页面选择器的图标和关联行为按渲染代码核对。 作为 prospectively covered 根路径，存在 F02 所述来自 Tour 的具体身份冲突。 |
| 52 | `_content/learn/index.md` | `/learn/` | `8426f1da8d90fc8a8717f7ba1d9879c9bcbb1d499c3cbdca65ba4b9c1783b2ef` | `0fde7be422a2` / `0fde7be422a2` | 完成 · 组合依赖 F01。完整核对安装、quickstart、guided、Qwiklabs、tutorials、training、books 的锚点、实际循环和共享标题。课程卡命名缺陷归 F01，仅在 Structured owner 计数。 |

### Learn/Docs Page SEO

逐页核对冻结英文 description、完整英文正文、完整现行 en-GB 正文、localized description、正式 route 和词表。源文技术问题仍按源责任单列。

| 序 | Exact Page SEO owner | Route | 当前 localized description | 交叉核对结果 |
| --- | --- | --- | --- | --- |
| 1 | `page-seo:d799614a9f1efd848505c615a88f2fb0f092ac22f743b3da042e12de1127fd8b` | `/doc/database/cancel-operations` | Cancel in-progress database operations in Go using context.Context, timeouts, deadlines, and QueryContext, and propagate cancellation from a parent request. | 父请求、超时、期限及 QueryContext 均有正文依据。 |
| 2 | `page-seo:710755b7111a6d99c424ec6d345cbbe68672a3dab3ba998432cd28fd258b42ce` | `/doc/database/change-data` | Execute SQL statements that do not return rows in Go with Exec and ExecContext, pass parameter values, and retrieve inserted IDs or affected row counts. | 独立于查询页，覆盖执行无返回行的语句、参数和 Result 输出。 |
| 3 | `page-seo:d61aeba25412a5486456e3e5f2d3910e0bf27381f71b37eba29853d462174a1b` | `/doc/database/execute-transactions` | Use database/sql transactions in Go to group queries and updates, commit changes atomically, roll back on errors, and maintain data integrity. | 查询、更新、提交及回滚概述与页面相符。 |
| 4 | `page-seo:4708d52292821a7a838084e4407ab41f240bcfb3d77fc173497374f0e4788b70` | `/doc/database/` | Explore relational database access in Go with database/sql, including supported drivers, queries, updates, transactions, cancellation, and connection pooling. | 与入口页的驱动、更新和连接池范围匹配。 |
| 5 | `page-seo:e1fb550acbf722fc3146f3acdf97ea9fc2a9bb5bfbef7742a40e0a02090d56c2` | `/doc/database/manage-connections` | Manage Go database connections with sql.DB pooling, tune open and idle connection limits and lifetimes, monitor statistics, and reserve dedicated connections. | 统计、空闲期限与专用连接对应不同小节。 |
| 6 | `page-seo:872da6c618956d7ff25dbe8db7d898808b6a78fc1b91244ffcda0f59ce2b1983` | `/doc/database/open-handle` | Open a Go database handle with sql.Open or sql.OpenDB, choose and import a driver, confirm connectivity, keep credentials out of source, and release resources. | 按正文的打开、连通性与凭据顺序，未混成安装资料。 |
| 7 | `page-seo:99bcfc67d240232a8ae7ad829fcd765e1343185e205b4e48c1f0605b72ed7be1` | `/doc/database/prepared-statements` | Prepare and reuse parameterised SQL statements in Go with sql.Stmt, execute them independently or within transactions, and release statement resources. | parameterised 地区化准确，sql.Stmt 和事务、资源释放俱在。 |
| 8 | `page-seo:21946bff61d8f7c52c444edcd122ea398ba80574a8095c37befa936541a9cd4c` | `/doc/database/querying` | Query single or multiple database rows in Go with QueryRow and Query, scan results into variables, handle null values and errors, and read multiple result sets. | 单行、多行、空值及多结果集均有相应段落。 |
| 9 | `page-seo:ca5a4ed9af214836a5b317eb6961c46caa4daf529a5434b12251e58b94b36b16` | `/doc/database/sql-injection` | Avoid SQL injection in Go by passing parameter values separately from SQL statements through database/sql rather than constructing queries with string formatting. | 仅概述独立传参和避免格式拼接，不扩大驱动能力。 |
| 10 | `page-seo:43d6ed909ba63bed19612b52dadf0a1ba70d2e1231a25a381a7dfa49b3b2098c` | `/doc/` | Explore Go documentation, from getting started and language references to database access, module development, tools, codewalks, talks, and community resources. | 目录摘要覆盖各版块，地区化和课程名称在正文中一致。 |
| 11 | `page-seo:66832f6ada78270be78ec2f96bb339767eb8df5190f1bd71acbc4ca623ebd527` | `/doc/install` | Download and install Go on Linux, macOS, or Windows, configure paths where needed, and verify your installation with the go version command. | 保留仅在需要时配置路径，并区分下载安装和版本检查。 |
| 12 | `page-seo:83847dd2c9d2c76a864241e435e527d39c8697366d30bed775f4a77d2da50d9a` | `/doc/modules/developing` | Explore the Go module development and publishing workflow, API design for backward compatibility, decentralised distribution, package discovery, and versioning. | decentralised 匹配本地拼写和源描述范围。 |
| 13 | `page-seo:61c3a8166079f2411ded5981623c0e2c7945ee164f8ac11b17d4f956b214174b` | `/doc/modules/gomod-ref` | Reference the directives in Go module files, including module paths, Go and toolchain versions, dependency requirements, tools, replacements, and retractions. | 覆盖关键指令与作用域，清单为选列语义。 |
| 14 | `page-seo:1f0b19526793895c0674f7c3c1e0dafd9f37247b4aa215d0e8be1c0b8c79de8f` | `/doc/modules/layout` | Organise Go modules and repositories with layouts for libraries, commands, multiple packages, and servers, including internal packages and cmd directories. | 准确区分库、命令、多包及服务器布局。 |
| 15 | `page-seo:7eb8c6d141170074062064dfc1367ae28002c16a1cd825ee5666fc73c0e3b8b5` | `/doc/modules/major-version` | Plan a breaking Go module release, manage support for older major versions, branch the repository, and update module and import paths for the new major version. | 描述聚焦破坏性升级，和分支及路径更新小节一致。 |
| 16 | `page-seo:82a1f9b16b20d60a538c1873daf9afb5c446aded1d2bff16e3b5650ed6bafb1e` | `/doc/modules/managing-dependencies` | Manage Go module dependencies by finding packages, tracking versions, upgrading or removing dependencies, testing local replacements, and configuring module proxies. | 涵盖依赖管理主要动作，未沿用正文有关校验的普遍保证。 |
| 17 | `page-seo:cb44a567ce61c076973f88f9dd2bbc98f7cc3bcff87106924270bdc9be6f78a6` | `/doc/modules/managing-source` | Organise Go module source repositories so Go tools can locate and download releases, using module paths, version tags, and single- or multi-module layouts. | 两种仓库组织及版本发布定位都有具体章节。 |
| 18 | `page-seo:5ee7bd778685db6b3885a35a607b0af28a81437f1677a05fdf55b659db33212f` | `/doc/modules/publishing` | Publish a Go module by tidying dependencies, running tests, tagging and pushing a new version, and making it discoverable through the Go module proxy. | 描述中的测试、tag、push 和模块代理是实际教学步骤。 |
| 19 | `page-seo:886f502d9e4128efdf2e9582a3ec0cc0c0cd99e8135ecd7bb4452a1bc759894e` | `/doc/modules/release-workflow` | Follow the Go module release workflow from local development and pre-releases through the first stable version, bug fixes, compatible updates, and major releases. | 遵守发布过程的不同版本阶段和概念粒度。 |
| 20 | `page-seo:9386cbdb9abcc5044d6c66064f00ff3d2fcc864b8def7a63fdebf81e3a62980e` | `/doc/modules/version-numbers` | Understand Go module semantic version numbers, including pseudo-versions, v0 releases, pre-releases, and how major, minor, and patch versions signal compatibility. | 准确概述版本信号，未复述错误的命令格式。 |
| 21 | `page-seo:6ad2588c209947883baa68e81fcba2269136e3292b0f5aedd83b1923ad20192a` | `/doc/security/best-practices` | Improve Go project security by scanning for vulnerabilities, reviewing dependency and Go updates, fuzz testing, detecting data races, and running go vet. | data races 避免扩大竞态检测能力，准确覆盖页面。 |
| 22 | `page-seo:fc2d2f432e4c29e9438fbd05a98ef10e50076d18aa8717e60fef48bd12357d1e` | `/doc/security/decisions` | Understand how the Go Security team classifies reported issues, including remote code execution, panics, resource exhaustion, build safety, and non-vulnerabilities. | 准确概述安全团队决策的分类主题，不把例子包装成安全保证。 |
| 23 | `page-seo:ef70334443b30eda39eee1ed2c859902bc15188a4bfa169ce92eed494c8d1caa` | `/doc/security/fips140` | Learn how Go facilitates FIPS 140-3 compliance through its native cryptographic module, approved algorithms, build and runtime settings, and module validation. | 用 facilitates 保留原文合规条件，无新增保证。 |
| 24 | `page-seo:8042e585ed8b19f87a6b95c1e1a71bc43a9ab550e6308731005694a0dd6d061d` | `/doc/security/fuzz/` | Learn to write and run coverage-guided Go fuzz tests, define seed corpora and fuzz targets, interpret results, reproduce failures, and configure fuzzing. | 面向实操，和 internal architecture 页的贡献者视角区分。 |
| 25 | `page-seo:950eb43dcbeff65a683ee58307184e4e75652f9ee881cd046f1c4cf7529498d0` | `/doc/security/fuzz/technical` | Explore the internals of Go fuzzing for contributors, including coordinator and worker processes, coverage counters, input mutation, and failure minimisation. | 贡献者视角正确，未扩大到某个攻击能力。 |
| 26 | `page-seo:af62754d826787432e6e62938ba1239da4705c0a9912b24f7fe0567949595dc8` | `/doc/security/` | Explore Go security resources for finding and fixing vulnerabilities, reporting security bugs, fuzz testing, and using cryptography and FIPS 140-3 mode. | 概览主题与正文覆盖一致，FIPS 被描述为模式。 |
| 27 | `page-seo:f29d6d91e08b3ab5bd6cddac5b6be3a3081957ba8d92d0c39a4f6858b802b3a9` | `/doc/security/policy` | Learn how to report Go security vulnerabilities, curate LLM-generated reports, understand PUBLIC, PRIVATE, and URGENT tracks, and follow disclosure and release processes. | 与报告、LLM curation、分类及披露流程相符。 |
| 28 | `page-seo:18ee595e74730a6b822cd823b13063baa820dfdceeadaf41927406ff529314ff` | `/doc/security/threat-model` | Understand the Go toolchain and standard library threat model, including build safety, runtime execution, memory safety, trust boundaries, and environment assumptions. | 五项模型维度和正式说明结构一致。 |
| 29 | `page-seo:970d9162f36489ed1cea186c70428d536fe1f9485b2e255537b735e3c275cb00` | `/doc/security/vuln/cna` | Understand the scope of the Go CVE Numbering Authority and how to request CVE IDs for public vulnerabilities in eligible Go packages without disclosing private issues. | 公开问题资格与不披露 private issues 限定清楚。 |
| 30 | `page-seo:a69694fb9c89d47440249dfd760d315586297f634d199b13532ac95cbced201f` | `/doc/security/vuln/database` | Explore the Go vulnerability database, its OSV report schema, HTTP API, bulk downloads, version mapping, excluded reports, and how to contribute vulnerability information. | 概述 schema、API、批量下载、版本和贡献链接，未声称所有记录人工审查。 |
| 31 | `page-seo:8eb5e9ea7af00232ebd029ae5dd0682a2c956167f69d073d0bf16de21668e689` | `/doc/security/vuln/editor` | Configure Go vulnerability scanning in VS Code or Vim with gopls, understand imports-based diagnostics and govulncheck analysis, and learn their limitations. | 正确描述编辑器、调用分析和已知限制。 |
| 32 | `page-seo:ff777d1f41091a8b8269f4787a6aa78f2097263412b0e01ba0c7cdd73fcf6775` | `/doc/security/vuln/` | Understand Go vulnerability management, from the curated vulnerability database and reporting pipeline to package discovery, editor integration, and govulncheck. | curated 指数据库整体维护，未加入所有条目均人工审查的断言。 |
| 33 | `page-seo:393fb67915a49876749590fd6480c9a3482597a9cebdd61e72c9a5f3d1449e2c` | `/doc/tutorial/add-a-test` | Write unit tests for a Go greeting function using the testing package, check valid results and error cases, and run go test to see passing and failing tests. | 涵盖通过与失败、错误条件和内置 testing 包。 |
| 34 | `page-seo:69b4a569a5bf08fc858a3aee621392dcb718a11e39e1e53842b1dabf25de8a59` | `/doc/tutorial/call-module-code` | Create a Go application that calls a function from another module, configure a local dependency with go mod edit, and synchronise dependencies with go mod tidy. | 区分调用其他模块和配置本地依赖，未增加发布步骤。 |
| 35 | `page-seo:ac96ff288b73304d3c61dcee7965ec6e2ff3da2d71518b9b952b44af38ec8a22` | `/doc/tutorial/compile-install` | Compile a Go application into an executable with go build, find the installation directory, configure your PATH, and install the program with go install. | 区分 go build、go install、PATH 和安装路径。 |
| 36 | `page-seo:704fb9e2968f11379508a1f22a9837e154dd94ef14e4f781ecd7d7ed701a13a3` | `/doc/tutorial/create-module` | Create a Go module with go mod init, write an exported greeting function, and learn how packages, variables, and formatted strings work in a reusable library. | 概述初始化和可复用 greeting 函数，没有引入未教过的接口。 |
| 37 | `page-seo:36346dcd0f2901eadeb8f4ec8c70dc4c0e709457e72ed30880c9e471e18c398a` | `/doc/tutorial/database-access` | Build a Go application that connects to a MySQL database using database/sql, queries single and multiple rows, and inserts records with parameterised SQL. | MySQL、database/sql、单多行与参数化插入均能回到对应小节。 |
| 38 | `page-seo:0ecf62b07a368ffb8b06193d58be2c23e812fcbb51bf4f5810c67ef31107d3ff` | `/doc/tutorial/fuzz` | Write and run a Go fuzz test for a string reversal function, reproduce failing inputs, and fix bugs involving multibyte characters and invalid UTF-8. | 多字节字符与无效 UTF-8 是实际问题，两类修复与教学顺序相符。 |
| 39 | `page-seo:044093be1c7e66e84990fe9a66555c6915d8b7218335291cb5cc6badb6888292` | `/doc/tutorial/generics` | Learn Go generics by combining integer and floating-point map sums in one generic function, using type parameters, type inference, and reusable constraints. | map 求和、类型推断、约束三个要点都有代码依据。 |
| 40 | `page-seo:5b475205acbf5bd75bf05d04a110ff6d39bbc4e6b377943170aa2151ce86bed8` | `/doc/tutorial/getting-started` | Get started with Go by writing and running a Hello, World program, initialising a module, discovering an external package, and managing its dependency. | 初始程序、模块、查找包和依赖跟踪与操作步骤一致。 |
| 41 | `page-seo:019f0fdcf18ddaffbb42b88a1cd2aae11f9e7f8dddcb0f16916113933357fa5f` | `/doc/tutorial/govulncheck-ide` | Find and fix vulnerable Go dependencies in VS Code using the Go extension, imports-based diagnostics, govulncheck code actions, and dependency upgrades. | 准确区分依赖诊断、code action 和升级步骤。 |
| 42 | `page-seo:1829c72166fe3d16154c3f36be4e436b51e8d5ff1725c426d2564bf6a4c44275` | `/doc/tutorial/govulncheck` | Use govulncheck to scan a Go project for known vulnerabilities, interpret call stacks and informational findings, prioritise fixes, and upgrade dependencies. | 正确覆盖已知漏洞、调用栈和信息项，未扩展检测能力。 |
| 43 | `page-seo:b49a0f38f79787a87a714c55b10e2987434ebdcd78c2c1cc0480e46523893493` | `/doc/tutorial/greetings-multiple-people` | Extend a Go greetings module to accept a slice of names and return a map of greeting messages while preserving backward compatibility with the original function. | 描述正确保留原函数并为多名输入返回映射。 |
| 44 | `page-seo:66264496c6d846fefd6419e37c58df366152af07523cdd1f81088c8839f0e5ec` | `/doc/tutorial/handle-errors` | Add error handling to a Go function with multiple return values and errors.New, then check for a non-nil error in the calling application and, if found, use log.Fatal to log it and exit. | errors.New、multiple return values、log.Fatal 和退出的条件准确。 |
| 45 | `page-seo:22e2b081cf7eb38b8a4bba0b99a2157e02e96f415f81f81e561b4aa42f15e957` | `/doc/tutorial/` | Find Go tutorials covering programming fundamentals, modules, workspaces, JSON, databases, REST APIs, generics, fuzzing, and vulnerability detection. | 目录描述选择有代表性的教程，不扩成完整课程清单。 |
| 46 | `page-seo:b49d8e873a0f66f6803077eb534583a155d2bd209a032d7c00fba8fea856da5c` | `/doc/tutorial/json` | Read and write JSON in Go with encoding/json/v2, using marshalling, unmarshalling, dynamic data, reference types, streaming, and custom JSON representations. | 匹配 encoding/json/v2、动态模型、流和自定义表示。 |
| 47 | `page-seo:8eafdd7a23781d41ad01de6a5b46d597b781d0ef9c085dcba81918b0f2550991` | `/doc/tutorial/module-conclusion` | Recap the two-module Go greetings tutorial and find further resources for managing dependencies, developing and publishing modules, and exploring Go features. | 两模块总结和后续依赖、发布以及 Go 功能链接一致。 |
| 48 | `page-seo:0895c1f2bf020716e82386c738f1b63ff49194250cf4cf254f9cf346a453fc10` | `/doc/tutorial/random-greeting` | Use Go slices and the math/rand package to select a random greeting format, personalise the message, and return it from a function in a greetings module. | 区别随机选择格式与个性化消息，personalise 自然。 |
| 49 | `page-seo:c3dfdb3d129df54ca09e79e21054c0afa5d3ec1bbd4e6cbeb227476bd8dcb0c3` | `/doc/tutorial/web-service-gin` | Build a RESTful API with Go and Gin that uses HTTP GET and POST handlers to list, retrieve, and add in-memory album records through JSON requests and responses. | 用 GET/POST 统括列出、获取和新增，保持内存数据及请求范围。 |
| 50 | `page-seo:b1d98230ae3df4fc789951b9434cebc92a097caf92e0493eb7d4e81f3135ea7e` | `/doc/tutorial/workspaces` | Create a multi-module Go workspace with go work init and go work use, modify a local dependency, and build and run code across modules using the workspace file. | 子模块作用、工作区文件和相邻路由一致，未将本地演示泛化。 |
| 51 | `page-seo:8426f1da8d90fc8a8717f7ba1d9879c9bcbb1d499c3cbdca65ba4b9c1783b2ef` | `/learn/` | Get started with Go by installing the latest version and exploring tutorials, guided learning journeys, hands-on labs, training resources, and books. | 入门、安装、教程、实践、培训、书籍均在页面或同页组合中。 |

### Structured 12 项与各语言槽

| Exact owner | 槽位 | Source / target | 审核结果 |
| --- | --- | --- | --- |
| `_content/learn/books.yaml` | 12 | `929aff40ecf9` / `929aff40ecf9` | 核对各书名、作者、发布者和外链。书名大小写与正式书目一致，项目地区规范适用于描述性文字。 |
| `_content/learn/cloud.yaml` | 4 | `7cdd8b50ec77` / `7cdd8b50ec77` | Qwiklabs/Google 云课程、活动标题和包含时长、积分的组合与实际卡片循环一致。 |
| `_content/learn/courses.yaml` | 11 | `41e32c513646` / `41e32c513646` | 核对注册的课程名称、交互式练习和外部目标。该文件是正式资产；随包 Learn 正文的直接数据调用未引用它。 |
| `_content/learn/guided.yaml` | 9 | `6df4750d39a3` / `6df4750d39a3` | 卡片标题、适合对象及 Web、CLI 等教学方向和引导式学习区一致。 |
| `_content/learn/quickstart.yaml` | 9 | `89e1c3cd9cce` / `6ea4ffd6fbe1` | Documentation、Tour、Go by Example 的顺序及三个目的地准确。第 4 槽课程标题触发 F01；CTA 和 practise 使用得当。 |
| `_content/learn/training.yaml` | 10 | `f471d8a25ff9` / `9e62185e532e` | 培训提供者与形式保持，customised、personalised、in-person 地区化自然。 |
| `_content/learn/tutorials.yaml` | 12 | `c6bcce772bcc` / `c6bcce772bcc` | 四张卡片的区分与真实外部资源保留，核对 REST 案例的两种路径与三种方法组合。Learn 的 first 3 限制来自冻结模板。 |
| `_content/menus.yaml` | 65 | `1bbfb89bdd57` / `1bbfb89bdd57` | 逐项核对菜单、页脚、社交标签和目标。简短导航名 Tour、Playground 不作为独立产品标题。查看桌面和移动菜单的标注及对未覆盖路由的回退。 |
| `_content/resources.yaml` | 12 | `03bf7818f86c` / `03bf7818f86c` | 四个应用场景、描述、图标标签和技术资源保持。图标在实际渲染边界按装饰性处理，资源路径保持。 |
| `_content/site.tmpl` | 79 | `88d7b52a3190` / `07eb89bb5e61` | 核对 Header、Footer、折叠菜单、aria 名称、条件片段和 SEO 标题镜像。模板分析用 analyse，站点能力以实际组合代码和受保护模板数据为依据。 |
| `_content/testimonials.yaml` | 11 | `ac356b508075` / `ac356b508075` | 逐条核对引语、姓名、职务、机构和实际轮播。带署名的引用保留原拼写和文意。 |
| `data/site-shell/translation.html` | 72 | `9c482c71f721` / `2a0fbc25b6fa` | 核对项目公共名、156 页构成、语言覆盖和欢迎联络、上游身份、审核流程、统计告知、广告及隐私选择。未把维护项目身份误称为官方。 |

<details>
<summary>_content/learn/books.yaml · 12 个槽位</summary>

| 槽位顺序 | Slot ID 前缀 | 可定位目标文字 | 判断 |
| --- | --- | --- | --- |
| 1 | `ac343dad415bd6bc` | The Go Programming Language | 核对保留文本 |
| 2 | `5a99d896ff7dbafc` | Alan A. A. Donovan, Brian W. Kernighan | 核对保留文本 |
| 3 | `82eb40a82fca4565` | PDF | 核对保留文本 |
| 4 | `da11a268ec2afbe4` | Get Programming with Go | 核对保留文本 |
| 5 | `abddfd28112538b1` | Nathan Youngman, Roger Peppé | 核对保留文本 |
| 6 | `b4d03aa8e3ebd351` | Go Programming Blueprints | 核对保留文本 |
| 7 | `9d2a9771f2eb0689` | This is the official source code repository for the book. | 核对保留文本 |
| 8 | `28c82eeb784eff38` | GitHub | 核对保留文本 |
| 9 | `5a5e3117b0559be2` | Introducing Go | 核对保留文本 |
| 10 | `eb9d40ed14db2738` | Caleb Doxsey | 核对保留文本 |
| 11 | `0d347df2a62f6068` | Concurrency in Go | 核对保留文本 |
| 12 | `c33684b3d2a1a36e` | Katherine Cox-Buday | 核对保留文本 |

</details>

<details>
<summary>_content/learn/cloud.yaml · 4 个槽位</summary>

| 槽位顺序 | Slot ID 前缀 | 可定位目标文字 | 判断 |
| --- | --- | --- | --- |
| 1 | `a9dbf4db493cf05f` | Deploy Go Apps on Google Cloud Serverless Platforms | 核对保留文本 |
| 2 | `2ec457a1838eb68a` | Use Go Code to Work with Google Cloud Data Sources | 核对保留文本 |
| 3 | `a98c7c3d8364c2a0` | Getting Started with Go on App Engine | 核对保留文本 |
| 4 | `89212e3390a18e74` | Google Cloud Functions in Go | 核对保留文本 |

</details>

<details>
<summary>_content/learn/courses.yaml · 11 个槽位</summary>

| 槽位顺序 | Slot ID 前缀 | 可定位目标文字 | 判断 |
| --- | --- | --- | --- |
| 1 | `7323b9d54fbab45a` | Codecademy | 核对保留文本 |
| 2 | `d40e7198af87221b` | This course covers setting up a Go environment, the fundamentals of Go, and will walk you through… | 核对保留文本 |
| 3 | `7800fc3e9ceac28c` | Learn more | 核对保留文本 |
| 4 | `ab757ddb3f6a3cf9` | Tackle community-sourced Go challenges in this interactive course, working with other participant… | 核对保留文本 |
| 5 | `e0cc7aacc07c91d0` | Learn more | 核对保留文本 |
| 6 | `89a6f1d80169358b` | Google Developers Codelabs | 核对保留文本 |
| 7 | `775b41aac6785afa` | Get started with a free codelab that walks you through using Go to build and publish a Google Clo… | 核对保留文本 |
| 8 | `b6a18edcf445bfea` | Learn more | 核对保留文本 |
| 9 | `1bab0063fdbb748b` | Gophercises | 核对保留文本 |
| 10 | `f5c4ff992c5cc558` | Build your confidence in using Go with this course, where you’ll build roughly twenty different G… | 核对保留文本 |
| 11 | `fc8993c362369619` | Learn more | 核对保留文本 |

</details>

<details>
<summary>_content/learn/guided.yaml · 9 个槽位</summary>

| 槽位顺序 | Slot ID 前缀 | 可定位目标文字 | 判断 |
| --- | --- | --- | --- |
| 1 | `2e9af880a3dffad6` | Web Dev | 核对保留文本 |
| 2 | `a94736139f21fb58` | Go Web Examples provides easy to understand code snippets on how to use Go for web development. | 核对保留文本 |
| 3 | `eab9619663b2a6fa` | Learn more | 核对保留文本 |
| 4 | `28f1c2586e37c98b` | CLIs | 核对保留文本 |
| 5 | `8269f0c79740a505` | This workshop will walk you through building a app with Go, introducing you to basic Go principle… | 核对保留文本 |
| 6 | `2a967fa5d8707252` | Learn more | 核对保留文本 |
| 7 | `af584e9a907fdd8d` | New to coding? | 核对保留文本 |
| 8 | `aae50b1e45a563d1` | Get started with this introductory course covering basic programming principles and Go fundamentals. | 核对保留文本 |
| 9 | `57e59081f9bc72d7` | Learn more | 核对保留文本 |

</details>

<details>
<summary>_content/learn/quickstart.yaml · 9 个槽位</summary>

| 槽位顺序 | Slot ID 前缀 | 可定位目标文字 | 判断 |
| --- | --- | --- | --- |
| 1 | `14e779d70b81811a` | Documentation | 核对保留文本 |
| 2 | `e9cf1999bb5f83c3` | Everything there is to know about Go. Get started on a new project or brush up for your existing … | 核对保留文本 |
| 3 | `fce46bd26992deff` | View documentation | 核对保留文本 |
| 4 | `637684dbcff4978e` | Tour of Go | F01 |
| 5 | `e8c77505874e6c70` | An interactive introduction to Go in four sections. Each section concludes with a few exercises s… | 地区化 / 表述调整已核对 |
| 6 | `87a38adf2f139564` | Take a tour | 核对保留文本 |
| 7 | `fc263a3da1dabacf` | Go by example | 核对保留文本 |
| 8 | `d972d4672648a9a9` | Go by Example is a hands-on introduction to Go using annotated example programs. It’s a great sta… | 核对保留文本 |
| 9 | `055eba2449c62031` | View examples | 核对保留文本 |

</details>

<details>
<summary>_content/learn/training.yaml · 10 个槽位</summary>

| 槽位顺序 | Slot ID 前缀 | 可定位目标文字 | 判断 |
| --- | --- | --- | --- |
| 1 | `fc2c8c2423d2a240` | Ardan Labs | 核对保留文本 |
| 2 | `7388068388e2f973` | Offering customised on-site live training classes. | 地区化 / 表述调整已核对 |
| 3 | `0aaa02102edd4e96` | Gopher Guides | 核对保留文本 |
| 4 | `7577dc744c240076` | Customised in-person, remote, and online training classes. Training for Developers by Developers. | 地区化 / 表述调整已核对 |
| 5 | `f9a7cade9a7f42f8` | Boss Sauce Creative | 核对保留文本 |
| 6 | `3818b037343bb2dc` | Personalised or track-based Go training for teams. | 地区化 / 表述调整已核对 |
| 7 | `7eb0f3ab1294a59b` | Shiju Varghese | 核对保留文本 |
| 8 | `d7c204b382cf9a5d` | On-site classroom training on Go and consulting on distributed systems architectures, in India. | 核对保留文本 |
| 9 | `967422a066166931` | kkoehler | 核对保留文本 |
| 10 | `09ed221ebbb7085e` | In-person Go training classes in Germany, Austria and Switzerland. | 地区化 / 表述调整已核对 |

</details>

<details>
<summary>_content/learn/tutorials.yaml · 12 个槽位</summary>

| 槽位顺序 | Slot ID 前缀 | 可定位目标文字 | 判断 |
| --- | --- | --- | --- |
| 1 | `9ebdc09db4583ada` | Getting started | 核对保留文本 |
| 2 | `dc6e3b321bc96ef6` | In this tutorial, you'll get a brief introduction to Go programming. Along the way, you will inst… | 核对保留文本 |
| 3 | `dc314c4dd46d7b18` | Tutorial | 核对保留文本 |
| 4 | `ff9667b333429b2a` | Create a module | 核对保留文本 |
| 5 | `8f697ccf91e565ec` | This is the first part of a tutorial that introduces a few fundamental features of the Go languag… | 核对保留文本 |
| 6 | `33461b33a9e09cce` | Tutorial | 核对保留文本 |
| 7 | `642a52f75415af35` | Developing a web service | 核对保留文本 |
| 8 | `02aa79835c056786` | This tutorial introduces the basics of writing a RESTful web service with Go and the Gin Web Fram… | 核对保留文本 |
| 9 | `f5aecfee649ac399` | Interactive Tutorial | 核对保留文本 |
| 10 | `ba000ebf6166f2ac` | Accessing a relational database | 核对保留文本 |
| 11 | `1c149d1975ddc7d3` | This tutorial introduces the basics of accessing a relational database with Go and the package in… | 核对保留文本 |
| 12 | `7f53c88e02297932` | Tutorial | 核对保留文本 |

</details>

<details>
<summary>_content/menus.yaml · 65 个槽位</summary>

| 槽位顺序 | Slot ID 前缀 | 可定位目标文字 | 判断 |
| --- | --- | --- | --- |
| 1 | `241e0fe832816dc7` | Why Go | 核对保留文本 |
| 2 | `e82d64c52987f62e` | Case Studies | 核对保留文本 |
| 3 | `d39dc21af7329b63` | Common problems companies solve with Go | 核对保留文本 |
| 4 | `f8c727d368589f5c` | Use Cases | 核对保留文本 |
| 5 | `67794a42574be704` | Stories about how and why companies use Go | 核对保留文本 |
| 6 | `eb829f82a775c4be` | Security | 核对保留文本 |
| 7 | `e781c13f98410edd` | How Go can help keep you secure by default | 核对保留文本 |
| 8 | `89666a5637e34032` | Learn | 核对保留文本 |
| 9 | `5f053cc048c33ea9` | Docs | 核对保留文本 |
| 10 | `fddadd1822596726` | Go Spec | 核对保留文本 |
| 11 | `a94dc06397bcd0a6` | The official Go language specification | 核对保留文本 |
| 12 | `5f4bcc3ce58e0bdb` | Go User Manual | 核对保留文本 |
| 13 | `350e5bae027186ba` | A complete introduction to building software with Go | 核对保留文本 |
| 14 | `593358b972035bfa` | Standard library | 核对保留文本 |
| 15 | `a27af4eaef73aa45` | Reference documentation for Go's standard library | 核对保留文本 |
| 16 | `c92550bc44e628dd` | Release Notes | 核对保留文本 |
| 17 | `73eaff3cef3b0dbf` | Learn what's new in each Go release | 核对保留文本 |
| 18 | `4c1a9d8f592acd44` | Effective Go | 核对保留文本 |
| 19 | `14f93c5ad94922b8` | Tips for writing clear, performant, and idiomatic Go code | 核对保留文本 |
| 20 | `e8ad80756d789b35` | Packages | 核对保留文本 |
| 21 | `5c7df0edad89d290` | Community | 核对保留文本 |
| 22 | `7fd2cda82423c4e8` | Recorded Talks | 核对保留文本 |
| 23 | `f976dc1bc5eb9c06` | Videos from prior events | 核对保留文本 |
| 24 | `a6ce64710a89c57c` | Meetups | 核对保留文本 |
| 25 | `7a46e84259729527` | Meet other local Go developers | 核对保留文本 |
| 26 | `3c63bee3316551d8` | Conferences | 核对保留文本 |
| 27 | `9413cf507cf03060` | Learn and network with Go developers from around the world | 核对保留文本 |
| 28 | `17cce32a924c3a56` | Go blog | 核对保留文本 |
| 29 | `6036cea6c10ee63e` | The Go project's official blog. | 核对保留文本 |
| 30 | `04de962b9f200175` | Go project | 核对保留文本 |
| 31 | `923b59bd1d5ed5be` | Get help and stay informed from Go | 核对保留文本 |
| 32 | `2757311931305986` | Get connected | 核对保留文本 |
| 33 | `b764a7a580663f08` | google-groups | 核对保留文本 |
| 34 | `dc75b4e653a9a076` | github | 核对保留文本 |
| 35 | `128029d3ae856c3c` | bluesky | 核对保留文本 |
| 36 | `60e48cb8d37d72dc` | mastodon | 核对保留文本 |
| 37 | `5b1fd5f9618ec71e` | twitter | 核对保留文本 |
| 38 | `b74ddf4f150c01e0` | reddit | 核对保留文本 |
| 39 | `a77c511c4a1db9f0` | slack | 核对保留文本 |
| 40 | `c7e75ffe48ef6356` | stack-overflow | 核对保留文本 |
| 41 | `4022be5be07224d8` | Why Go | 核对保留文本 |
| 42 | `58c09ff482634cc9` | Use Cases | 核对保留文本 |
| 43 | `0be09da4a84ac6fe` | Case Studies | 核对保留文本 |
| 44 | `75b067ff7681dda7` | Get Started | 核对保留文本 |
| 45 | `496256e2c0cf6148` | Playground | 核对保留文本 |
| 46 | `25ea93b5e66b0f8a` | Tour | 核对保留文本 |
| 47 | `7a4e108e15cc6333` | Stack Overflow | 核对保留文本 |
| 48 | `977879cf39bcc39a` | Help | 核对保留文本 |
| 49 | `7b665e55e8ef43ea` | Packages | 核对保留文本 |
| 50 | `d27e05fe26bc5019` | Standard Library | 核对保留文本 |
| 51 | `8a8afc82581218f4` | About Go Packages | 核对保留文本 |
| 52 | `a232523d789d1ef2` | About | 核对保留文本 |
| 53 | `26fe27deb3a4e7a0` | Download | 核对保留文本 |
| 54 | `50c6a714e5451b51` | Blog | 核对保留文本 |
| 55 | `b230cc64253b583f` | Issue Tracker | 核对保留文本 |
| 56 | `dbad295a7a34bac7` | Release Notes | 核对保留文本 |
| 57 | `17072a845068fe1a` | Brand Guidelines | 核对保留文本 |
| 58 | `e26d597050339694` | Code of Conduct | 核对保留文本 |
| 59 | `12b10507b3a56a37` | Connect | 核对保留文本 |
| 60 | `c8744d7c8cc67dcb` | Bluesky | 核对保留文本 |
| 61 | `3b661024b783ebca` | Mastodon | 核对保留文本 |
| 62 | `b82acd9102c9395a` | Twitter | 核对保留文本 |
| 63 | `5f977c873add24bd` | Slack | 核对保留文本 |
| 64 | `2f72951bd2f454b5` | Meetup | 核对保留文本 |
| 65 | `6f528d27ca871100` | Golang Weekly | 核对保留文本 |

</details>

<details>
<summary>_content/resources.yaml · 12 个槽位</summary>

| 槽位顺序 | Slot ID 前缀 | 可定位目标文字 | 判断 |
| --- | --- | --- | --- |
| 1 | `b15082c341e737cf` | Cloud & Network Services | 核对保留文本 |
| 2 | `7af843b53918d0b7` | With a strong ecosystem of tools and APIs on major cloud providers, it is easier than ever to bui… | 核对保留文本 |
| 3 | `17bc181886d508f2` | Sphere | 核对保留文本 |
| 4 | `33609748e06583e8` | Command-line Interfaces | 核对保留文本 |
| 5 | `a14d473dfd8a0408` | With popular open source packages and a robust standard library, use Go to create fast and elegan… | 核对保留文本 |
| 6 | `5cb25cd96f50916f` | Command Line | 核对保留文本 |
| 7 | `6d385029d0010d72` | Web Development | 核对保留文本 |
| 8 | `04f304292ef59888` | With enhanced memory performance and support for several IDEs, Go powers fast and scalable web ap… | 核对保留文本 |
| 9 | `04933f042d6f2844` | Code | 核对保留文本 |
| 10 | `176bc6220596c9d5` | & Site Reliability | 核对保留文本 |
| 11 | `39f5c78d9ff4bbff` | With fast build times, lean syntax, an automatic formatter and doc generator, Go is built to supp… | 核对保留文本 |
| 12 | `dd7b6bb94f4e610b` | Sphere | 核对保留文本 |

</details>

<details>
<summary>_content/site.tmpl · 79 个槽位</summary>

| 槽位顺序 | Slot ID 前缀 | 可定位目标文字 | 判断 |
| --- | --- | --- | --- |
| 1 | `80081ef1b8b4419b` | The Go Blog | 核对保留文本 |
| 2 | `c6832d3aef05e78f` | The Go Programming Language | 核对保留文本 |
| 3 | `81d129d63cf65051` | Go Wiki: - The Go Programming Language | 核对保留文本 |
| 4 | `df35de7308dda1ae` | Go | 核对保留文本 |
| 5 | `900b9dd9b0eea7e7` | Skip to main content | 核对保留文本 |
| 6 | `aaae06b2ec39684f` | Skip to Main Content | 核对保留文本 |
| 7 | `5194305654832324` | Press Enter to activate/deactivate dropdown | 核对保留文本 |
| 8 | `d1b52dfcf3cd8e81` | submenu | 核对保留文本 |
| 9 | `a0f0eb8df5e307d1` | Get connected with (Opens in new window) | 核对保留文本 |
| 10 | `5fc1eee0d9245a07` | Open navigation. | 核对保留文本 |
| 11 | `d7d043a4d86b930a` | Jump to | 核对保留文本 |
| 12 | `b823568dbd95a4ca` | Open menu icon | 核对保留文本 |
| 13 | `266baa97443f0ee6` | Go. | 核对保留文本 |
| 14 | `2386546f07186d69` | Opens in new window. | 核对保留文本 |
| 15 | `b585b94c6e72bbfe` | The Go Gopher | 核对保留文本 |
| 16 | `7e933946c86759dd` | Copyright | 核对保留文本 |
| 17 | `2085add1234ebfb2` | Terms of Service | 核对保留文本 |
| 18 | `39a88383b4740f58` | Privacy Policy | 核对保留文本 |
| 19 | `e987625f7b08e23e` | Report an Issue | 核对保留文本 |
| 20 | `62cca9210e903138` | Toggle theme | 核对保留文本 |
| 21 | `bdcd368b10e3f594` | System theme | 核对保留文本 |
| 22 | `9e0e668fad283ecc` | Dark theme | 核对保留文本 |
| 23 | `cf92d141acb88fec` | Light theme | 核对保留文本 |
| 24 | `98315f265244c6a2` | Google logo | 核对保留文本 |
| 25 | `7b8f13d0c27adf32` | uses cookies from Google to deliver and enhance the quality of its services and to analyse traffic. | 地区化 / 表述调整已核对 |
| 26 | `73fec224cbafb784` | Learn more. | 核对保留文本 |
| 27 | `adf65d4e1ac538ad` | Okay | 核对保留文本 |
| 28 | `8bf6fa8530434fca` | Go gophers with wrench | 核对保留文本 |
| 29 | `fc99bd73d8050fc9` | Go gopher in a plane | 核对保留文本 |
| 30 | `6a260454b8b27134` | Go gopher | 核对保留文本 |
| 31 | `38ffa3de5a5cb893` | Go gopher | 核对保留文本 |
| 32 | `57168614fb64ff18` | Go gopher graduating | 核对保留文本 |
| 33 | `6f8e9497407fc2c0` | Go gopher graduating | 核对保留文本 |
| 34 | `43fa30dc8cd386e8` | Go gopher | 核对保留文本 |
| 35 | `aa2e72e588fee617` | Go gopher | 核对保留文本 |
| 36 | `84b49f2ad4b07343` | Go gopher | 核对保留文本 |
| 37 | `328007a7bc027b64` | Go gopher with headlamp | 核对保留文本 |
| 38 | `b58e76cd82bd972b` | Go gopher with headlamp | 核对保留文本 |
| 39 | `e3293d0880606e8e` | Go gopher with ladder | 核对保留文本 |
| 40 | `1e9be20b7841a48d` | Go gophers with a machine | 核对保留文本 |
| 41 | `c010c5f32f441c2d` | Go gopher with a machine | 核对保留文本 |
| 42 | `43172832c9950948` | Go gopher with a megaphone | 核对保留文本 |
| 43 | `3b07785dab0bbc4e` | Go gopher | 核对保留文本 |
| 44 | `7ea6e54725487713` | Go gopher pilot | 核对保留文本 |
| 45 | `f1004da81b4b2519` | Go gopher | 核对保留文本 |
| 46 | `8a0254126a979608` | Go gopher running | 核对保留文本 |
| 47 | `6a30c4088caa31ec` | Go gopher | 核对保留文本 |
| 48 | `2e9d662f61e99dec` | gopher with a wrench | 核对保留文本 |
| 49 | `403b6e3fa59a5efc` | Go gopher | 核对保留文本 |
| 50 | `f6c1c3d886198330` | Go gopher | 核对保留文本 |
| 51 | `bbdda950201e1170` | Go gopher factory | 核对保留文本 |
| 52 | `aa575b11336a7c8b` | Go Wiki: | 核对保留文本 |
| 53 | `ea78b1d1659055c6` | Error | 核对保留文本 |
| 54 | `1e97685dbaaeda22` | Directory | 核对保留文本 |
| 55 | `22aa666aa2dba46f` | Source file | 核对保留文本 |
| 56 | `7d43f36b120ab956` | Text file | 核对保留文本 |
| 57 | `79102ac7b61eb7db` | This content is part of the | 核对保留文本 |
| 58 | `0d32b70d9f3044a0` | Go Wiki | 核对保留文本 |
| 59 | `e91a5c463456c578` | . | 核对保留文本 |
| 60 | `76473a5bafd2fc05` | The source files for this documentation can be found beneath | 核对保留文本 |
| 61 | `d63d6700335c2f8b` | . | 核对保留文本 |
| 62 | `f4c4ca13fd775996` | Report Issues | 核对保留文本 |
| 63 | `780342dec3634993` | If you spot bugs, mistakes, or inconsistencies in the Go project's code or documentation, please … | 核对保留文本 |
| 64 | `4dbc9daa36fbd08c` | issue tracker. | 核对保留文本 |
| 65 | `b3fab3411619d881` | Of course, you should check it's not an existing issue before creating a new one. | 核对保留文本 |
| 66 | `f7877b447cdde8a0` | Filing a ticket | 核对保留文本 |
| 67 | `7c958671b3f0691a` | Release Notes | 核对保留文本 |
| 68 | `e9016d0645c7db03` | Learn about what's new in each Go release. | 核对保留文本 |
| 69 | `7b0ff9bafdaae19e` | View release notes | 核对保留文本 |
| 70 | `f79844c636d710b6` | Code of Conduct | 核对保留文本 |
| 71 | `c5463843b78a50e4` | Guidelines for participating in Go community spaces and reporting process for handing issues. | 核对保留文本 |
| 72 | `8204c101daff8e7d` | View more | 核对保留文本 |
| 73 | `16725df0627d9381` | Brand Guidelines | 核对保留文本 |
| 74 | `fe95bdba88157342` | Guidance about reusing the Go logo, gopher mascot, etc. | 核对保留文本 |
| 75 | `344099369d1fcf0d` | View guidelines | 核对保留文本 |
| 76 | `f5083b5609493d7c` | Contribute Guide | 核对保留文本 |
| 77 | `470fb65e91545427` | Learn how to file bugs, pull requests, or otherwise contribute to the Go ecosystem. | 核对保留文本 |
| 78 | `4d48d9b0682ea8f0` | View guide | 核对保留文本 |
| 79 | `a5eb906a8d644b3d` | Get connected | 核对保留文本 |

</details>

<details>
<summary>_content/testimonials.yaml · 11 个槽位</summary>

| 槽位顺序 | Slot ID 前缀 | 可定位目标文字 | 判断 |
| --- | --- | --- | --- |
| 1 | `1b6a3f3995a0f0d4` | Senior Software Development Manager | 核对保留文本 |
| 2 | `0d312ebf1ed242c1` | “At the time, no single team member knew Go, but within a month, everyone was writing in Go and w… | 核对保留文本 |
| 3 | `8997c51b41c97f7e` | Lead Engineer, Open Shift | 核对保留文本 |
| 4 | `550a44009f8d7d93` | " A small language that compiles fast makes for a happy developer. The Go language is small, comp… | 核对保留文本 |
| 5 | `17425035e4229ae7` | Lead Software Engineer | 核对保留文本 |
| 6 | `a2a477922e5abf36` | “ Go has excellent characteristics for scalability and services written using it typically have v… | 核对保留文本 |
| 7 | `c40deec07237afb3` | Sr. Director of Engineering, Developer Experience | 核对保留文本 |
| 8 | `b5aa721fda7ced69` | "In our tightly managed environments where we run Go code, we have seen a reduction of approximat… | 核对保留文本 |
| 9 | `1cf1c75178904cad` | Vice President and Principal Engineer | 核对保留文本 |
| 10 | `d5d43b94c6efeb01` | "Tooling has always been a problem with our legacy code base... but we have found that Go has exc… | 核对保留文本 |
| 11 | `ab03194166c472e7` | "...when a programming language is designed for exactly the environment most of us use right now—… | 核对保留文本 |

</details>

<details>
<summary>data/site-shell/translation.html · 72 个槽位</summary>

| 槽位顺序 | Slot ID 前缀 | 可定位目标文字 | 判断 |
| --- | --- | --- | --- |
| 1 | `fd8209d365efe32e` | Go Learning &amp; Documentation Translations | 核对保留文本 |
| 2 | `94554646a4d79659` | Go is easier to learn when the explanations are accessible in your language. This community proje… | 地区化 / 表述调整已核对 |
| 3 | `e648948b1334b9fd` | What is included | 核对保留文本 |
| 4 | `36e946c3e4cfa5e2` | Explore the interactive lessons and runnable examples in A Tour of Go , learning resources, and p… | 地区化 / 表述调整已核对 |
| 5 | `16578befac074ae4` | 156 translated Go pages | 核对保留文本 |
| 6 | `77861d21a786fa6a` | The localised collection contains 156 independent Go content pages: the Go homepage, 104 pages in… | 地区化 / 表述调整已核对 |
| 7 | `73ed9bdf99236d00` | Go homepage | 核对保留文本 |
| 8 | `0f2ce285c4a0b232` | 1 page. An introduction to Go and a starting point for exploring the language. | 核对保留文本 |
| 9 | `a85c5caec558a82d` | Learn | 核对保留文本 |
| 10 | `d0b7de4da62115ad` | 1 page. Find resources for getting started and building your Go skills. | 核对保留文本 |
| 11 | `4552bdebdb2736cc` | A Tour of Go | 核对保留文本 |
| 12 | `107a70364560196e` | 104 pages. Explore interactive lessons and runnable examples covering language basics, methods, i… | 核对保留文本 |
| 13 | `9b52d34112308338` | Documentation overview | 核对保留文本 |
| 14 | `afd0d9afb4da93bb` | 1 page. Find your way around Go's documentation and its main topics. | 核对保留文本 |
| 15 | `ae4237fa321c73e4` | Installation | 核对保留文本 |
| 16 | `8720d02c821ac703` | 1 page. Download and install Go on your system. | 核对保留文本 |
| 17 | `69adfcab607b051b` | Tutorials | 核对保留文本 |
| 18 | `6361747b4319763e` | 18 pages. Follow practical guides to writing Go programs, using modules, working with data, testi… | 核对保留文本 |
| 19 | `9b22a6978168abfb` | Database | 核对保留文本 |
| 20 | `84f4ab2d43b6d202` | 9 pages. Learn to open database connections, query and change data, manage transactions, and canc… | 核对保留文本 |
| 21 | `8759f436e1adbc6a` | Modules | 核对保留文本 |
| 22 | `8355d7f68f4ffbdb` | 9 pages. Develop modules, manage dependencies, organise source code, and publish releases. | 地区化 / 表述调整已核对 |
| 23 | `0bd464aaf0283e31` | Security | 核对保留文本 |
| 24 | `b23dc033e4d69beb` | 12 pages. Read about secure development, security policy, fuzzing, and vulnerability management. | 核对保留文本 |
| 25 | `084d1553408263b5` | The Tour count includes 103 lesson pages and one independent contents page. Its entry route is no… | 核对保留文本 |
| 26 | `bbf2533c6e854bbb` | Languages and Go local links | 核对保留文本 |
| 27 | `c1c2aec64e0fe923` | The canonical Tour's Go local directory includes four links to this project's language editions. … | 核对保留文本 |
| 28 | `c691194439425eff` | Existing Go local links | 核对保留文本 |
| 29 | `8c8c864fea4f2641` | Simplified Chinese (zh-CN) — China — East Asia | 核对保留文本 |
| 30 | `d42804b5a5c359d2` | Korean (ko-KR) — South Korea — Northeast Asia | 核对保留文本 |
| 31 | `8deccbf5920c4958` | French (fr-FR) — France — Western Europe | 核对保留文本 |
| 32 | `59a0a23238a52518` | German (de-DE) — Germany — Central Europe | 核对保留文本 |
| 33 | `dc31afbd089068f2` | Submitted Go local link applications | 核对保留文本 |
| 34 | `fc1a275da5b14538` | Swahili (sw-TZ) — Tanzania — East Africa | 核对保留文本 |
| 35 | `997c05170b0d0a8a` | Kazakh (kk-KZ) — Kazakhstan — Central Asia | 核对保留文本 |
| 36 | `dd96ffbceebf7e00` | Persian (fa-IR) — Iran — West Asia | 核对保留文本 |
| 37 | `62fa429ec33de3df` | Amharic (am-ET) — Ethiopia — East Africa | 核对保留文本 |
| 38 | `c04030220c6049b3` | How translations are produced | 核对保留文本 |
| 39 | `1274ee7892b00366` | Work starts from the canonical Go source and a shared glossary for the language. | 核对保留文本 |
| 40 | `f03bea05c37c0913` | Language models assist with generating translations from those inputs. | 核对保留文本 |
| 41 | `f96685052176af64` | Machine checks validate structure and protected details such as code, identifiers, and link targets. | 核对保留文本 |
| 42 | `7f00a8cb5d53dcf6` | A separate language review checks meaning, clarity, and terminology. Findings return for focused … | 核对保留文本 |
| 43 | `07306574878fb5ba` | Accepted content is checked together across the site, then goes through preview, maintainer check… | 核对保留文本 |
| 44 | `92ca80f4e8b04bc2` | Quality and independent review | 核对保留文本 |
| 45 | `dfe608f518498c82` | Generating a translation and reviewing it are separate roles. The Reviewer does not write a repla… | 核对保留文本 |
| 46 | `41232aa73156dfb0` | Revisions address the reported problem and matching instances within its scope. Another review ch… | 核对保留文本 |
| 47 | `ddce630e15e00ee0` | Ongoing maintenance | 核对保留文本 |
| 48 | `54a10927230c12c2` | Each language uses one glossary across all surfaces. Source changes and reviewed glossary changes… | 核对保留文本 |
| 49 | `0ebe5e80aa88945d` | Translations follow a recorded version of the canonical source. Updates to that source are checke… | 核对保留文本 |
| 50 | `fbc16ef9104c121d` | Translations may differ from the latest official English website. Unavailable local pages link di… | 核对保留文本 |
| 51 | `f61b21ab8499bd90` | Feedback and project source | 核对保留文本 |
| 52 | `4c9461cc540a485f` | Report translation problems through the issue tracker, including the language, page, and relevant… | 核对保留文本 |
| 53 | `9a671862aecf4f92` | Project links | 核对保留文本 |
| 54 | `efdaaf7da1a52f53` | Source and development history Feedback and corrections Official Go website Learning and document… | 核对保留文本 |
| 55 | `beb674a79bc9ed41` | Support &amp; operating costs | 核对保留文本 |
| 56 | `75dd1eaa56d13eb5` | The project homepage and this page have no advertising. Tour advertising follows the locale publi… | 核对保留文本 |
| 57 | `81d02148967c087a` | An unofficial community project | 核对保留文本 |
| 58 | `8449a7e72663d4f9` | This is an unofficial community localisation project. Canonical Go content remains authoritative.… | 地区化 / 表述调整已核对 |
| 59 | `0f0d3e0e7762238c` | Privacy policy | 核对保留文本 |
| 60 | `065871452ad632d4` | This is a free Go learning website maintained by Yongye (永夜), the operator of this community proj… | 核对保留文本 |
| 61 | `16b3dae2c3fa37ac` | Website operation | 核对保留文本 |
| 62 | `d0b7c74f25898900` | Our hosting and delivery services, including Alibaba Cloud, Tencent Cloud EdgeOne and Cloudflare … | 核对保留文本 |
| 63 | `7abba39fdb157a27` | Website analytics | 核对保留文本 |
| 64 | `0ad859d8397deb36` | We use Google Analytics 4 (GA4) and Baidu Analytics to understand visits, page usage and traffic … | 核对保留文本 |
| 65 | `9f910f534dfc138e` | GA4 uses advanced Consent Mode. We set regional defaults, and Google updates them based on your c… | 核对保留文本 |
| 66 | `edbf943bd4ae3909` | Advertising and privacy choices | 核对保留文本 |
| 67 | `defa553f441c9342` | Google AdSense may display ads on eligible pages. The project homepage and this About page have n… | 地区化 / 表述调整已核对 |
| 68 | `cccbc07d5228c7df` | We use Google's consent management platform to record and apply privacy choices where its message… | 地区化 / 表述调整已核对 |
| 69 | `0b06a666bb227b98` | Privacy and cookie settings | 核对保留文本 |
| 70 | `89e1cca7058a6916` | Data retention and your rights | 核对保留文本 |
| 71 | `a99688c882d97296` | These services may process information in countries other than the one from which you visit. Goog… | 核对保留文本 |
| 72 | `fd55779d54addf9e` | Where applicable, you may request access to, correction or deletion of your personal information,… | 核对保留文本 |

</details>

## Language Attention

| 类别 | 总数 | 已核对 | 未核对 | 处置 |
| --- | --- | --- | --- | --- |
| integrated-surface | 2145 | 2145 | 0 | 2143 条同源提示逐项放回完整冻结语境，2 条折行链接另核实体 |
| tour | 276 | 276 | 0 | 核对 carried 段落与 lesson 组合 |
| tour-ui | 34 | 34 | 0 | 按 key 放回 UI 及消费位置 |
| tour-context | 111 | 111 | 0 | 按 Article 字段或 Course SEO 课次匹配完整上下文 |
| 合计 | 2566 | 2566 | 0 | 机器提示无独立判定权 |

2,564 条 source-prose-overlap 均能在已审原文与目标的对应语境中定位。空白、Markdown、HTML 属性、可见 Present 强调和词界仅用于定位，判断考虑整段及其实际消费者。两条 paragraph-link-split 为 gomod-ref.md L523–526 的原有软换行，标签各自完整，两条目标与实际 Managing dependencies 小节对应。Finding F01、F02 来自组合判断。

下表机器编号为 machine/language-review-candidates.json 原数组的 1-based 序号。区间包含首尾，各项均在其 owner 对应语境内核对。

| 范围 | 精确 Owner | 已审序号 | 数量 |
| --- | --- | --- | --- |
| integrated-surface | `_content/doc/database/cancel-operations.md` | 1–18 | 18 |
| integrated-surface | `_content/doc/database/change-data.md` | 19–30 | 12 |
| integrated-surface | `_content/doc/database/execute-transactions.md` | 31–51 | 21 |
| integrated-surface | `_content/doc/database/index.md` | 52–78 | 27 |
| integrated-surface | `_content/doc/database/manage-connections.md` | 79–105 | 27 |
| integrated-surface | `_content/doc/database/open-handle.md` | 106–151 | 46 |
| integrated-surface | `_content/doc/database/prepared-statements.md` | 152–167 | 16 |
| integrated-surface | `_content/doc/database/querying.md` | 168–216 | 49 |
| integrated-surface | `_content/doc/database/sql-injection.md` | 217–228 | 12 |
| integrated-surface | `_content/doc/index.html` | 229–286 | 58 |
| integrated-surface | `_content/doc/install.html` | 287–309 | 23 |
| integrated-surface | `_content/doc/modules/developing.md` | 310–348 | 39 |
| integrated-surface | `_content/doc/modules/gomod-ref.md` | 349–474 | 126 |
| integrated-surface | `_content/doc/modules/layout.md` | 475–508 | 34 |
| integrated-surface | `_content/doc/modules/major-version.md` | 509–527 | 19 |
| integrated-surface | `_content/doc/modules/managing-dependencies.md` | 528–677 | 150 |
| integrated-surface | `_content/doc/modules/managing-source.md` | 678–712 | 35 |
| integrated-surface | `_content/doc/modules/publishing.md` | 713–733 | 21 |
| integrated-surface | `_content/doc/modules/release-workflow.md` | 734–809 | 76 |
| integrated-surface | `_content/doc/modules/version-numbers.md` | 810–852 | 43 |
| integrated-surface | `_content/doc/security/best-practices.md` | 853–879 | 27 |
| integrated-surface | `_content/doc/security/decisions.md` | 880–922 | 43 |
| integrated-surface | `_content/doc/security/fips140.md` | 923–964 | 42 |
| integrated-surface | `_content/doc/security/fuzz/index.md` | 965–1045 | 81 |
| integrated-surface | `_content/doc/security/fuzz/technical.md` | 1046–1084 | 39 |
| integrated-surface | `_content/doc/security/index.md` | 1085–1100 | 16 |
| integrated-surface | `_content/doc/security/policy.md` | 1101–1151 | 51 |
| integrated-surface | `_content/doc/security/threat-model.md` | 1152–1162 | 11 |
| integrated-surface | `_content/doc/security/vuln/cna.md` | 1163–1170 | 8 |
| integrated-surface | `_content/doc/security/vuln/database.md` | 1171–1234 | 64 |
| integrated-surface | `_content/doc/security/vuln/editor.md` | 1235–1249 | 15 |
| integrated-surface | `_content/doc/security/vuln/index.md` | 1250–1293 | 44 |
| integrated-surface | `_content/doc/tutorial/add-a-test.html` | 1294–1318 | 25 |
| integrated-surface | `_content/doc/tutorial/call-module-code.html` | 1319–1349 | 31 |
| integrated-surface | `_content/doc/tutorial/compile-install.html` | 1350–1372 | 23 |
| integrated-surface | `_content/doc/tutorial/create-module.html` | 1373–1409 | 37 |
| integrated-surface | `_content/doc/tutorial/database-access.md` | 1410–1499 | 90 |
| integrated-surface | `_content/doc/tutorial/fuzz.md` | 1500–1611 | 112 |
| integrated-surface | `_content/doc/tutorial/generics.md` | 1612–1692 | 81 |
| integrated-surface | `_content/doc/tutorial/getting-started.html` | 1693–1728 | 36 |
| integrated-surface | `_content/doc/tutorial/govulncheck-ide.md` | 1729–1751 | 23 |
| integrated-surface | `_content/doc/tutorial/govulncheck.md` | 1752–1785 | 34 |
| integrated-surface | `_content/doc/tutorial/greetings-multiple-people.html` | 1786–1806 | 21 |
| integrated-surface | `_content/doc/tutorial/handle-errors.html` | 1807–1824 | 18 |
| integrated-surface | `_content/doc/tutorial/index.html` | 1825–1837 | 13 |
| integrated-surface | `_content/doc/tutorial/json.md` | 1838–1882 | 45 |
| integrated-surface | `_content/doc/tutorial/module-conclusion.html` | 1883–1885 | 3 |
| integrated-surface | `_content/doc/tutorial/random-greeting.html` | 1886–1903 | 18 |
| integrated-surface | `_content/doc/tutorial/web-service-gin.md` | 1904–1999 | 96 |
| integrated-surface | `_content/doc/tutorial/workspaces.md` | 2000–2037 | 38 |
| integrated-surface | `_content/index.md` | 2038–2050 | 13 |
| integrated-surface | `_content/learn/books.yaml` | 2051 | 1 |
| integrated-surface | `_content/learn/cloud.yaml` | 2052 | 1 |
| integrated-surface | `_content/learn/courses.yaml` | 2053–2057 | 5 |
| integrated-surface | `_content/learn/guided.yaml` | 2058–2060 | 3 |
| integrated-surface | `_content/learn/index.md` | 2061–2063 | 3 |
| integrated-surface | `_content/learn/quickstart.yaml` | 2064–2067 | 4 |
| integrated-surface | `_content/learn/training.yaml` | 2068–2069 | 2 |
| integrated-surface | `_content/learn/tutorials.yaml` | 2070–2078 | 9 |
| integrated-surface | `_content/resources.yaml` | 2079–2083 | 5 |
| integrated-surface | `_content/site.tmpl` | 2084–2089 | 6 |
| integrated-surface | `_content/testimonials.yaml` | 2090–2103 | 14 |
| integrated-surface | `data/site-shell/translation.html` | 2104–2145 | 42 |
| tour | `locales/en-GB/candidates/basics-1.article` | 2146–2148 | 3 |
| tour | `locales/en-GB/candidates/basics-10.article` | 2149–2150 | 2 |
| tour | `locales/en-GB/candidates/basics-11.article` | 2151–2153 | 3 |
| tour | `locales/en-GB/candidates/basics-12.article` | 2154 | 1 |
| tour | `locales/en-GB/candidates/basics-13.article` | 2155–2156 | 2 |
| tour | `locales/en-GB/candidates/basics-14.article` | 2157–2161 | 5 |
| tour | `locales/en-GB/candidates/basics-15.article` | 2162–2163 | 2 |
| tour | `locales/en-GB/candidates/basics-16.article` | 2164–2165 | 2 |
| tour | `locales/en-GB/candidates/basics-17.article` | 2166 | 1 |
| tour | `locales/en-GB/candidates/basics-2.article` | 2167–2169 | 3 |
| tour | `locales/en-GB/candidates/basics-3.article` | 2170–2172 | 3 |
| tour | `locales/en-GB/candidates/basics-4.article` | 2173–2175 | 3 |
| tour | `locales/en-GB/candidates/basics-5.article` | 2176 | 1 |
| tour | `locales/en-GB/candidates/basics-6.article` | 2177 | 1 |
| tour | `locales/en-GB/candidates/basics-7.article` | 2178–2181 | 4 |
| tour | `locales/en-GB/candidates/basics-8.article` | 2182–2183 | 2 |
| tour | `locales/en-GB/candidates/basics-9.article` | 2184 | 1 |
| tour | `locales/en-GB/candidates/concurrency-1.article` | 2185–2187 | 3 |
| tour | `locales/en-GB/candidates/concurrency-10.article` | 2188–2190 | 3 |
| tour | `locales/en-GB/candidates/concurrency-11.article` | 2191–2195 | 5 |
| tour | `locales/en-GB/candidates/concurrency-2.article` | 2196–2200 | 5 |
| tour | `locales/en-GB/candidates/concurrency-3.article` | 2201–2203 | 3 |
| tour | `locales/en-GB/candidates/concurrency-4.article` | 2204–2208 | 5 |
| tour | `locales/en-GB/candidates/concurrency-5.article` | 2209 | 1 |
| tour | `locales/en-GB/candidates/concurrency-6.article` | 2210–2211 | 2 |
| tour | `locales/en-GB/candidates/concurrency-7.article` | 2212–2214 | 3 |
| tour | `locales/en-GB/candidates/concurrency-8.article` | 2215–2216 | 2 |
| tour | `locales/en-GB/candidates/concurrency-9.article` | 2217–2222 | 6 |
| tour | `locales/en-GB/candidates/basics-numeric-constants.go` | 2223–2225 | 3 |
| tour | `locales/en-GB/candidates/concurrency-exercise-web-crawler.go` | 2226 | 1 |
| tour | `locales/en-GB/candidates/concurrency-mutex-counter.go` | 2227 | 1 |
| tour | `locales/en-GB/candidates/methods-exercise-reader.go` | 2228 | 1 |
| tour | `locales/en-GB/candidates/methods-interfaces-are-satisfied-implicitly.go` | 2229 | 1 |
| tour | `locales/en-GB/candidates/moretypes-append.go` | 2230 | 1 |
| tour | `locales/en-GB/candidates/moretypes-slice-len-cap.go` | 2231 | 1 |
| tour | `locales/en-GB/candidates/flowcontrol-1.article` | 2232–2236 | 5 |
| tour | `locales/en-GB/candidates/flowcontrol-10.article` | 2237 | 1 |
| tour | `locales/en-GB/candidates/flowcontrol-11.article` | 2238–2239 | 2 |
| tour | `locales/en-GB/candidates/flowcontrol-12.article` | 2240–2241 | 2 |
| tour | `locales/en-GB/candidates/flowcontrol-13.article` | 2242–2243 | 2 |
| tour | `locales/en-GB/candidates/flowcontrol-14.article` | 2244 | 1 |
| tour | `locales/en-GB/candidates/flowcontrol-3.article` | 2245 | 1 |
| tour | `locales/en-GB/candidates/flowcontrol-4.article` | 2246 | 1 |
| tour | `locales/en-GB/candidates/flowcontrol-5.article` | 2247 | 1 |
| tour | `locales/en-GB/candidates/flowcontrol-6.article` | 2248–2249 | 2 |
| tour | `locales/en-GB/candidates/flowcontrol-7.article` | 2250 | 1 |
| tour | `locales/en-GB/candidates/flowcontrol-8.article` | 2251–2257 | 7 |
| tour | `locales/en-GB/candidates/flowcontrol-9.article` | 2258–2263 | 6 |
| tour | `locales/en-GB/candidates/generics-1.article` | 2264–2268 | 5 |
| tour | `locales/en-GB/candidates/generics-2.article` | 2269–2271 | 3 |
| tour | `locales/en-GB/candidates/generics-3.article` | 2272 | 1 |
| tour | `locales/en-GB/candidates/methods-1.article` | 2273–2275 | 3 |
| tour | `locales/en-GB/candidates/methods-10.article` | 2276–2277 | 2 |
| tour | `locales/en-GB/candidates/methods-11.article` | 2278–2280 | 3 |
| tour | `locales/en-GB/candidates/methods-12.article` | 2281–2284 | 4 |
| tour | `locales/en-GB/candidates/methods-13.article` | 2285–2286 | 2 |
| tour | `locales/en-GB/candidates/methods-14.article` | 2287–2289 | 3 |
| tour | `locales/en-GB/candidates/methods-15.article` | 2290–2292 | 3 |
| tour | `locales/en-GB/candidates/methods-16.article` | 2293–2298 | 6 |
| tour | `locales/en-GB/candidates/methods-17.article` | 2299–2300 | 2 |
| tour | `locales/en-GB/candidates/methods-18.article` | 2301 | 1 |
| tour | `locales/en-GB/candidates/methods-19.article` | 2302–2303 | 2 |
| tour | `locales/en-GB/candidates/methods-2.article` | 2304–2305 | 2 |
| tour | `locales/en-GB/candidates/methods-20.article` | 2306–2308 | 3 |
| tour | `locales/en-GB/candidates/methods-21.article` | 2309–2312 | 4 |
| tour | `locales/en-GB/candidates/methods-22.article` | 2313 | 1 |
| tour | `locales/en-GB/candidates/methods-23.article` | 2314–2316 | 3 |
| tour | `locales/en-GB/candidates/methods-24.article` | 2317–2318 | 2 |
| tour | `locales/en-GB/candidates/methods-25.article` | 2319 | 1 |
| tour | `locales/en-GB/candidates/methods-26.article` | 2320 | 1 |
| tour | `locales/en-GB/candidates/methods-3.article` | 2321–2323 | 3 |
| tour | `locales/en-GB/candidates/methods-4.article` | 2324–2329 | 6 |
| tour | `locales/en-GB/candidates/methods-5.article` | 2330–2331 | 2 |
| tour | `locales/en-GB/candidates/methods-6.article` | 2332–2334 | 3 |
| tour | `locales/en-GB/candidates/methods-7.article` | 2335–2337 | 3 |
| tour | `locales/en-GB/candidates/methods-8.article` | 2338–2341 | 4 |
| tour | `locales/en-GB/candidates/methods-9.article` | 2342–2344 | 3 |
| tour | `locales/en-GB/candidates/moretypes-1.article` | 2345 | 1 |
| tour | `locales/en-GB/candidates/moretypes-10.article` | 2346–2347 | 2 |
| tour | `locales/en-GB/candidates/moretypes-11.article` | 2348–2351 | 4 |
| tour | `locales/en-GB/candidates/moretypes-12.article` | 2352 | 1 |
| tour | `locales/en-GB/candidates/moretypes-13.article` | 2353–2356 | 4 |
| tour | `locales/en-GB/candidates/moretypes-14.article` | 2357 | 1 |
| tour | `locales/en-GB/candidates/moretypes-15.article` | 2358–2362 | 5 |
| tour | `locales/en-GB/candidates/moretypes-16.article` | 2363 | 1 |
| tour | `locales/en-GB/candidates/moretypes-17.article` | 2364–2365 | 2 |
| tour | `locales/en-GB/candidates/moretypes-18.article` | 2366–2369 | 4 |
| tour | `locales/en-GB/candidates/moretypes-19.article` | 2370–2371 | 2 |
| tour | `locales/en-GB/candidates/moretypes-20.article` | 2372 | 1 |
| tour | `locales/en-GB/candidates/moretypes-21.article` | 2373 | 1 |
| tour | `locales/en-GB/candidates/moretypes-22.article` | 2374–2376 | 3 |
| tour | `locales/en-GB/candidates/moretypes-23.article` | 2377–2378 | 2 |
| tour | `locales/en-GB/candidates/moretypes-24.article` | 2379–2380 | 2 |
| tour | `locales/en-GB/candidates/moretypes-25.article` | 2381–2382 | 2 |
| tour | `locales/en-GB/candidates/moretypes-26.article` | 2383 | 1 |
| tour | `locales/en-GB/candidates/moretypes-27.article` | 2384 | 1 |
| tour | `locales/en-GB/candidates/moretypes-4.article` | 2385–2387 | 3 |
| tour | `locales/en-GB/candidates/moretypes-5.article` | 2388–2390 | 3 |
| tour | `locales/en-GB/candidates/moretypes-6.article` | 2391–2392 | 2 |
| tour | `locales/en-GB/candidates/moretypes-7.article` | 2393–2396 | 4 |
| tour | `locales/en-GB/candidates/moretypes-8.article` | 2397–2399 | 3 |
| tour | `locales/en-GB/candidates/moretypes-9.article` | 2400–2401 | 2 |
| tour | `locales/en-GB/candidates/welcome-1.article` | 2402–2409 | 8 |
| tour | `locales/en-GB/candidates/welcome-3.article` | 2410–2411 | 2 |
| tour | `locales/en-GB/candidates/welcome-4.article` | 2412–2415 | 4 |
| tour | `locales/en-GB/candidates/welcome-5.article` | 2416–2421 | 6 |
| tour-ui | `internal/tour/ui/en-GB.json` | 2422–2455 | 34 |
| tour-context | `locales/en-GB/article-metadata.json` | 2456–2462 | 7 |
| tour-context | `locales/en-GB/course-metadata.json` | 2463–2566 | 104 |

## 上游反馈候选和重大风险

下表是冻结官方源的反馈候选，目标忠实继承相关问题。带编译、运行、数据完整性、安全或无障碍影响的事项交 Coordinator / Maintainer 裁决。风险来自静态审核。

| ID | 源路径或 Tour scope | 精确位置 | 依据和影响 | 风险类型 |
| --- | --- | --- | --- | --- |
| U01 | `_content/index.md` | L143–148，`navigate_before` / `navigate_next` | 原始见证轮播上一项、下一项只含图标字体标识，无语义名称。冻结目标保留。没有看到该轮播标注修复的静态证据，辅助技术实际读法留待裁决。 | 无障碍 |
| U02 | `_content/learn/index.md` | L112–124，Qwiklabs 循环 | 同一列表项在分支结束后出现多余的 `</li>`。目标忠实保留，解析通常修复，实际 DOM 留给验收。 | 结构 |
| U03 | `_content/doc/database/cancel-operations.md` | L53–60，`would cause the database query to stop early`；数据库目录取消小节 | 源文把 context 的取消信号描述为查询必然提前终止，驱动不支持取消时无法得出此保证。 | 可能误导实际取消机制 |
| U04 | `_content/doc/database/execute-transactions.md` | L101–105、L121–145，`BeginTx(ctx, nil)` 和库存检查与更新 | 示例两步检查及更新未说明并发安全依赖适用的隔离、约束或防竞态写法。不宜把提交的原子性当作库存检查在任意隔离级别下的保证。 | 数据完整性风险 |
| U05 | `_content/doc/database/open-handle.md` | L178–186，`sql.Open` 后直接 `db.Ping()` | 未先检查打开句柄错误，初始化失败时可能在 nil 句柄上调用方法。 | 运行风险 |
| U06 | `_content/doc/database/prepared-statements.md` | L37、L47 两个短声明 | 如果按该段示例逐行置于同一块中，第二个 `err :=` 没有新变量，会编译失败。 | 编译风险 |
| U07 | `_content/doc/modules/major-version.md` | L41–49，新主版本与 module path | 没有就 v0→v1 和具有专用路径约定的情形限制一般性叙述。正文 v2 演示路径本身与范围相符。 | 教学表述 |
| U08 | `_content/doc/modules/managing-dependencies.md` | L213–223 及 L370–380、L422–435 | 下载即完成真实性校验的笼统说明缺少 Go 校验设置与适用条件；同页本地 replace 说明体现边界。 | 安全解释 |
| U09 | `_content/doc/modules/release-workflow.md` | L169–173，`adding a new field to a struct`；L225–228 | 为组件添加字段并非无条件向后兼容。已有使用无键结构体字面量的消费者可能无法编译。 | 兼容性风险 |
| U10 | `_content/doc/modules/version-numbers.md` | L226，`module example.com/mymodule/v2 v2.0.0` | 冻结示例把版本号写在 `module` 指令中，无法作为有效 go.mod 指令使用。 | 解析与后续构建风险 |
| U11 | `_content/doc/security/decisions.md` | L146–158，`65536x65536 32-bit color image requires 16MiB` | 按该尺寸和位深计算原始像素应占 16 GiB。单位错误低估内存规模，en-GB 的 colour 只改变地区拼写。 | 重大内存风险表述 |
| U12 | `_content/doc/security/index.md` | L81–85，两条加密库参考链接 | 两种可见标签均落到 `golang.org/x/crypto`，没有区分不同范围的资源。 | 导航说明 |
| U13 | `_content/doc/security/vuln/index.md` | L28、40、59；`vuln/database.md` L183–190、201–210 | 架构图 width 与 height 间使用非 HTML 分隔空白。管理页的所有报告均审核与 schema 中 `UNREVIEWED` 冲突。schema 另将 2 个字段和 4 个字段的实际清单写在一起。 | 数据库能力与标记 |
| U14 | `_content/doc/security/vuln/editor.md` | L17、38，`Go: Toggle Vulncheck` / `Go Toggle Vulncheck` | 一个命令显示名称出现两种写法，按正文前一处及 VS Code 教程对照，后者缺冒号。 | 查找命令 |
| U15 | `_content/doc/tutorial/compile-install.html` | L109–147，Windows `set PATH` 步骤 | 命令是 cmd 语法，源文只写 Windows。若读者沿用入门声明允许的 PowerShell，将无法按该行设置 PATH。 | 运行说明 |
| U16 | `_content/doc/tutorial/create-module.html` | L40、229；`random-greeting.html` L16–19 和 `underlying the slice` | 原文把切片描述成动态尺寸的数组，还写可改变底层数组大小。长度固定的是数组；切片长度和追加时更换底层数组应区分。函数语法图另缺 alt。 | 数据结构教学与无障碍 |
| U17 | `_content/doc/tutorial/database-access.md` | L445、511、530–533 | 单行结果段将错误来源写为 `Rows.Scan`，实际代码和随后链接指向 `Row.Scan`。 | 错误诊断 |
| U18 | `_content/doc/tutorial/fuzz.md` | L301、525–530、L651–658 与 L802–811 | 过滤命令可能匹配第一段示例之外的名称。原文把 `string` 转成 rune 序列描述为编码字节为 UTF-8；示例实际解码并替换无效序列。UTF-8 判定还受前一分支终止测试的顺序影响。 | 教学与验收边界 |
| U19 | `_content/doc/tutorial/greetings-multiple-people.html` | L28 与 L96 | 实参是一份名称切片，源引言写 `multiple parameters`。后文和当前 SEO 的签名范围准确。 | API 教学 |
| U20 | `_content/doc/tutorial/json.md` | L319–320、L338、L360–366 | 展示的版本变量是 `v`，随后使用 `json.Marshal(s)`。`these method` 缺复数，`fmt.Sscanf` 示例未证明完整消费输入，不能确保严格的版本字符串格式。 | 编译与格式验收风险 |
| U21 | `_content/doc/tutorial/web-service-gin.md` | L155、239–241、354–356 及完成代码 L608、639 | 传的是函数值，源文称传函数名。内存样例的读写处理器并发访问共享 albums，无串行化证据。 | 并发运行风险 |
| U22 | `_content/doc/tutorial/workspaces.md` | L127–128，`the module ... should be main modules` | 该句把单个 hello 模块和多个 main modules 混用，教学步骤及 go.work 内容仍可确定。 | 教学语法 |
| U23 | `_content/learn/quickstart.yaml` | L7–8，`four sections` / `Each section ... a few exercises`；Tour 目录和 `generics/2–3` | 四个内容模块另加一个 Using the tour 入门模块。在 Generics 下只看到一个开放练习，源文对每节练习数量的概括偏强。译文未扩大该断言。 | 课程说明 |
| U24 | `Tour carried &#96;basics/14&#96;, &#96;moretypes/13&#96;, &#96;methods/19&#96;` | `depending on the precision of the constant`、`dynamically-sized arrays`、`A nil error denotes success` | 数值常量的默认类型按种类判断；make 返回切片，类型本身并非动态数组；nil error 的成功含义应由 API 契约决定。当前正文忠实继承原有说法。 | Tour 既有教学反馈 |
| U25 | `Tour carried &#96;/tour/list&#96;` | `module.basics.description`、`module.using_tour.description` | Basics 英文的 `The starting point, learn ...` 混合名词片语和祈使句。Using the tour 的 `mainly:` 与实际目录标题、各自介绍之间没有同一段内的列举。冻结目标忠实继承官方两段的措辞和目录组合。 | Tour 既有反馈 |

## 决定与停止点

decision=failed。受阻项是 F01 的独立课程卡正式标题和 F02 的官方域名链接组合。Scope 确认与结果对象精确相等，Markdown 的实际字节身份由结果 JSON 引用。

ACTIVATION=NOT_RUN · BUILD=NOT_RUN · PREVIEW_ACCEPTANCE=NOT_RUN · PRODUCTION_VERIFICATION=NOT_RUN · HUMAN_ACCEPTANCE=NOT_RUN

交回 Coordinator / Architecture。记录和工程或语言修订由各自角色按正式合同处理。
