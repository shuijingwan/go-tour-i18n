# zh-CN 增量 Integrated Surface 独立审核

**正式结论：passed。** 本次完成两个 fresh assets 的完整审核，未发现阻断性语言或组合问题。480 项 carried 保留既有资格和评级。

## 输入身份

| 字段 | 核验值 |
| --- | --- |
| Project / locale | `shuijingwan/go-tour-i18n` / `zh-CN` |
| Review ID | `20261226-zh-CN-integrated-surface-privacy-001` |
| Reviewer session | `chatgpt-work-zh-CN-extra-high-full-rereview-20261221-001` |
| 实际 provider / model / effort | `chatgpt` / `gpt-6.2-sol` / `xhigh`（维护者确认选择 GPT-6.2 Sol 极高〔工作〕） |
| Reviewer ZIP | `zh-CN-integrated-surface-privacy-65-68-reviewer-20261226.zip` |
| ZIP bytes | `40633049` |
| ZIP SHA-256 | `efce95bd31484c3698aadbc17dc0c2756e5ee22e2d0fdc66c7e9589a8d407397` |
| Bundle identity | `854b21af486c0a4ae5b5a15f8ed7a3329c497b13bbd42d3f52929933200bd855` |
| Bundle schema / kind | `go-learning/integrated-surface-reviewer-bundle/v1` / `integrated-surface-reviewer` |
| Lifecycle / scope schema | `go-learning/integrated-locale-surface/v1` |
| Scope identity | `c9c9e2fdf0ab3b488494b023e9446b60006922d506b1a570a6b3f187a5ffbe88` |
| Scope bytes / SHA-256 | `11069520` / `771445061b0632f8ce7891c5096189162491dfb442840e8106fc5a17ece98517` |
| Prospective closure | `data/site-workflow/zh-CN/site-v2-shell/closure/dd6e7286565819c2f2f84c51366461bdc43235803672902df40963af9ccfb59c.json` |
| Closure SHA-256 | `c42283d5d3b559dfa94c8f04581ecd99313c7bb8b746a91f4ace37998e326177` |
| Glossary SHA-256 | `8274adcbf02829356d814a6bed6b77bf9e4508d850c0eed7efabd1fcbecbe54c` |
| Unified Glossary Review | `20261226-zh-CN-unified-glossary-privacy-002`，`passed`，receipt SHA-256 `35ed6775f4d8b0e029d7286552edea7014f6369b7e8db16b1a7d328c02523173` |

`INPUT_GATE=PASS`。直接读取原 ZIP，核验 CRC、59 个 ZIP members（manifest 加 58 个清单文件）的 exact set、路径、文件大小和 SHA-256。重算 manifest、正式 scope、prospective closure、Unified Review receipt、Structured Generation record 与 Plan 的 identity。校验 result template 的 scope 对象与独立 scope 文件完整相等。当前 glossary bytes 与 Unified Review 绑定的归档一致，归档内 manifest 绑定同一 corpus 和 input identity。

在包内前序正式 Surface receipt 核对原 Reviewer session。根据维护者确认及本轮会话记录核对执行身份和独立性，并与已提供的 Generation provenance 核对角色隔离。本轮 Structured Generation 的 provider 是 Codex，生成会话为 `01a2ab3e-0555-73d0-82e5-e83e9920db2b`。本次会话执行的是独立审核。

六个 payload 的 concrete source、restored target、source representation 与 SHA-256 均匹配 manifest，六个目标 bytes 均绑定 prospective closure。Scope 行上的 package/source projection identity 与 payload 的 concrete source SHA 分别保留。当前 shell source registry、adoption、source foundation、existing coverage、canonical-route inventory 和 runtime/public references 共同用于组合判断。

## 审核范围与依据

| Scope | 数量 | 本次审阅方式 |
| --- | ---: | --- |
| Fresh `_content/index.md` | 1 | `context-review-required`，完整 source/target 及组合判断 |
| Fresh `data/site-shell/translation.html` | 1 | `review-required`，72 个 source units 所对应的整页 restored target |
| Carried inventory | 480 | 475 项 Tour、4 项 shell shared assets、1 项 Learn/Docs package；用于组合对照 |
| Context-only carried payloads | 4 | `_content/site.tmpl`、`_content/menus.yaml`、`_content/resources.yaml`、`_content/testimonials.yaml` |
| Prospective package closures | 1 | `site-v2-shell` |
| Canonical routes | 158 | 105 Tour + 51 Learn/Docs + 2 shell |

以包内 `authority/docs/INTEGRATED_SURFACE_REVIEW.md` 的输入、独立审核、shared composition owner 和 wire contract 为准。术语与质量依据为同包的 `TRANSLATION_TERMINOLOGY.md`、`TERMINOLOGY_GUIDE.md`、`LANGUAGE_DEFECT_EXHAUSTION.md`、已绑定的简体中文 glossary 和 locale language-audit policy。

对照 `integration/context-only-tour.json` 中的 Tour 课程、UI、article、SEO 与 runtime/template context，重点核对欢迎页、Go 本地化、Go 语言演练场、编辑器动作和主题标签。该包同时提供 103 课、19 个 Example、118 项 UI、7 个 article metadata 和 22 个其他 context entries。Scope 中全部 480 项 carried 均保留，4 个 shared payload 作为具体组合输入。

机器清单包含 347 项 `review-candidate`，其中首页 10 项、项目说明页 39 项，四个 shared payload 合计 32 项。核对相关 locator 后，重合项对应快捷键、品牌、技术词、语言代码、联系标识和其他有上下文依据的保留文本。机器提示用于定位，语言判断来自完整 source 与 target 对照。

## Fresh 1 · 首页 `_content/index.md`

具体英文 source SHA-256 为 `7765e289fc5abccf8b786fa408c9d60078e2c27168e66778d060590e3c6ba986`，restored target 为 `467e39c3fd2400ca27c083e805e076a9e9f39324f355b9b997b34322015715e6`。完整 336 行 source/target 均已读取。原 Homepage Unit `f4365d05fcff295676c0964f81058e6485bb0361f8440cbf243220a6acc1e97d` 与 `site-v2-shell-qc-007` finalization 中的 Snapshot Unit 完整相等，candidate、validation 和 attempt 1 对应一致。原 Page A 保持为独立 TU 判断。

| 范围 | 组合判断 |
| --- | --- |
| Front matter、Hero、下载与入门 | “Go 编程语言”、开源、安全、可扩展、内置并发、标准库等语义完整。入门、下载按钮与可访问名称、平台下载入口吻合。下载说明保留 Google 运营的 Go 模块镜像和校验和数据库，以及下载和验证模块的默认行为。 |
| 企业案例、引语 | 企业案例标题、正文和可访问标签一致，案例链接来源与动态公司名占位保持。实际引语由 carried testimonials 提供，核对署名、职务、公司、数字和强调关系；与首页 carousel 模板组合一致。 |
| 可运行示例 | 核对 Esc、Shift/Enter、编辑提示、八个示例名、运行、分享到 Go 语言演练场和 Go 语言之旅入口。代码与输出保持原身份，示例 `value`、模板动作、控件 ID、class 和脚本接线得到保留。与 Tour 的“运行／格式化／重置”和演练场名称一致。 |
| 使用场景与学习资源 | 资源卡片四类标题、简述、包引用、图标和访问目标与 carried resources 一致。入门区域保留引导式学习路线、在线学习、精选图书、云端实验和线下培训。Learn 和 Docs 入口与现行导航和 coverage 对应。 |
| 共享导航、模板和可访问性 | 对照菜单和页脚、共享主题菜单、社交链接、正文跳转和 Gopher 描述。现行 `render.go` 在组合阶段将模块服务链接指向模块镜像、为双翼机读取共享飞机描述、清空装饰图标 alt，并根据实际 target 去掉与打开方式不符的新窗口说明，同时修复移动子菜单与重复 IDREF 的组合。原模板中“滑板”和部分“新窗口”文案已按这些实际分支核对。 |
| 结构和资产接线 | 静态提取比较 292 个标签事件和 18 个 href 属性，source 与 restored target 的相应结构和链接相符。模板作用域内的菜单、引语、资源和代码标识保留，语言属性按其可见语义对照。 |

**本次 Homepage 组合判断通过。** 与 Homepage 组合的四个 shared structured owner 无须回流 finding。

## Fresh 2 · 项目说明 `data/site-shell/translation.html`

具体英文 source SHA-256 为 `9c482c71f72196c00bd052621e3056ce57c96298e73348bbaab82d70470d9996`，restored target 为 `8c49dd2fa1668fddba361489f39c544e316249ed3c7eb5304653b6a58f571e77`。两者均完整读取，共各 126 行。Source representation 的 72 个 units 与 Structured Plan 内冻结 Document 一致。当前 Plan 的 70 个继承槽和 2 个生成槽共同构成完整审阅对象。

| Section | Source ↔ restored target 判断 |
| --- | --- |
| `introduction` | 项目标题、社区项目身份、通过本地语言帮助学习、以权威内容为依据均传达。 |
| `included` | 交互式课程、可运行示例、学习资源、实用文档和公共内容齐全，保留未来扩展的翻译审核条件。 |
| `coverage` | 156 个内容页面的口径、九个覆盖入口及各自说明完整。保留不同语言覆盖可能不同、Tour 入口不额外计为内容页、项目说明页不计入 156 的限定。 |
| `go-local` | 已收录四种语言与另外四项申请清楚分开。编号 `golang/go#81958`、未接受或合并的冻结状态、语言标签与地区对应保留。 |
| `workflow` | 从权威源内容与术语表开始，模型辅助、机器检查、独立语言审核、修订复审、预览与发布验证关系完整。 |
| `language-quality` | 生成与审核角色分离，保护结构的机器检查和语言质量判断职责准确。修订范围、后续复核以及读者反馈均保留。 |
| `maintenance` | 单语言单术语表、只重开受影响内容、有验证证据的复用、源版本和持续维护完整。保留导航到官方缺失内容与直接请求本地缺页返回未找到的区别。 |
| `feedback` | 报错所需语言、页面和文本，项目仓库、反馈、Go 官方站点和站点首页四个目的地及 nav 可访问名称对应。 |
| `support` | 首页及本页无广告，Tour 按语言发布协议，文档广告由明确站点政策决定。 |
| `project-status` | 保留非官方社区项目定位、Go 权威来源和无隶属或认可声称。 |
| `privacy` | 按下表完成具体披露语义与链接逐项对照。 |

### 隐私与统计逐项核对

| Target 行 | 核对结果 |
| --- | --- |
| 111–112 隐私政策与联系 | 免费学习站、运营者身份、隐私及个人信息请求邮箱、公开 GitHub Issues 的用途和勿发布个人信息的提示完整。 |
| 113–114 网站运营 | 保留“视适用情况”的供应商范围、IP／URL／浏览器信息、本地偏好和编辑过的示例。运行或格式化时经项目中继把代码发至 Go 语言演练场的路径与敏感信息提示均完整。 |
| 115–116 统计服务 | Google Analytics 4 与百度统计区分明确。统计目的、可能处理的数据类别、Cookie 标识符、访问与会话衡量及两处第三方披露链接均对应。 |
| 117 GA4 与拒绝 | 高级同意模式、按地区设定的默认值、选择前可能加载、拒绝分析存储时 GA4 仍可能发送不使用分析 Cookie 的衡量数据，均保留条件或可能性。 |
| 117 百度统计 | 保留默认运行、拒绝设备存取或内容效果衡量二者任一时收到选择即停止后续收集。在可能时记忆关闭状态。首次选择前及再次访问尚未检测到先前拒绝时，仍可能设置 Cookie 并发送页面浏览数据。 |
| 118–119 广告 | AdSense 仅可能在符合条件页面展示，zh-CN Tour 与首页／本页无广告，符合条件的 Learn/Docs 页面可能展示，另四种语言全站无广告。GA4 与 Google Ads 的关联用于衡量和报告，关联的个性化广告已关闭；广告提供商使用 Cookie 或类似标识符仍保留资格与用户选择约束。 |
| 120–121 更改、撤回与 Cookie | 保留 CMP 适用和按钮可用条件，按钮文案与正文完全一致。重新打开会清除先前选择，百度统计恢复默认且可能在再次选择前恢复收集。拒绝个性化广告不保证所有广告停止，已经存储的 Cookie 可能继续保留，可在受支持浏览器使用停用组件。 |
| 122–123 数据保留 | 保留可能跨境处理、中国境内存储披露、GA4 事件数据 2 个月与用户数据 14 个月、新活动重置标识符保留期、汇总报告不受影响。百度统计报告界面的统计数据默认期限与个人信息政策分别表达。日志保留由实际配置和运营安全目的限定。 |
| 124 个人信息权利 | 访问、更正、删除、反对或请求限制处理、撤回同意、邮箱联系及按适用规则和可用信息／控制手段评估请求均对应。 |

标签顺序、11 个 section IDs、22 个 href、按钮 `type="button"`、`data-project-privacy-revoke` 和初始 `hidden` 属性保持。核对 236 个标签事件，`nav` 的可见可访问名称已本地化。复核两个新生成 slot 使用冻结 unit IDs，停用插件链接的保护标记恢复为原始成对锚点。所用“Go 语言之旅”“Go 语言演练场”“隐私政策”“问题跟踪系统”“模糊测试”等术语符合本次 Unified Review 绑定的 glossary。**本次项目说明页通过。**

## 整合证据与执行边界

- **覆盖和路由。** `effective-content-scope.json` 三个 package 的注册 routes 并集与正式 canonical 清单的 158 项完全相等。Tour 的 105 routes 包含 103 课、目录及入口。51 Learn/Docs 包含 1 学习页、文档概览、安装及 18 教程、9 数据库、9 模块、12 安全页。计入首页后得到 156 个内容页面。Scope 比较按 prospective closure 的完成态组合。
- **导航、canonical、sitemap 及站点身份。** `shell_render.go` 以当前注册 Homepage 替代旧 home，按 serving origin 与 exact coverage 处理本地链接和 canonical/og:url。由 `runtime.go` 的 resolver 构造覆盖内 canonical/sitemap、保留显式外链，并在导航时对未覆盖路径使用 Go 官方目标。直接请求无可用本地覆盖或有效本地别名的路径进入 404 分支。核对 `/learn/`、`/doc/`、`/doc/install`、`/tour/`、`/translation/` 及 Learn fragment alias。正式 zh-CN identity 与 Tour context 绑定同一生产 hostname `go-dev.shuijingwanwq.com`。非官方项目身份、Tour 名称和官方 Go 入口各有明确指称。
- **广告与运行时接线。** `runtime.go` 排除首页和项目说明页，`tourpolicy` 将 zh-CN 置于 Go local Tour 广告政策，另将 `sw-TZ`、`kk-KZ`、`fa-IR`、`am-ET` 置于全站不支持广告的集合。符合条件的 Learn/Docs 路径和实际可展示广告的条件，与说明页文案相符。包内 `AnalyticsHTMLForPage` 按广告 loader 区分 standalone CMP，`Compose` 获取项目隐私标签并传入 Site 和 Tour 的 shared chrome；按钮与文案语义按这套组合证据审阅。
- **验收范围。** 上述为原 ZIP 的静态语言、结构及组合审核。浏览器、第三方标签实发与 consent 状态转换、Production 和 HUMAN 验收均未执行。关于 GA4、百度统计、Cookie 等行为的判断限于正式 source、译文及包内可见的接线和策略，未测量第三方脚本行为。

## Findings 与停止点

```text
INPUT_GATE=PASS
LANGUAGE_JUDGMENT=PERFORMED
REVIEW_REQUIRED=2
REVIEWED=2
CARRIED=480
DECISION=passed
FINDINGS_COUNT=0
FINDINGS=[]
EXACT_FINDINGS=[]
DOCS_CHECK=PASS
REMOTE_CALLS_USED=0
STOP=before-integrated-surface-record
RESULT=PASS
```

两项正式判断均已完成。交付停在独立审核 Markdown 和待记录的 result JSON。
