# Locale Surface Review Evidence: zh-CN

## Mechanical identity

- locale: `zh-CN`
- review-id: `20261222-zh-CN-tour-current-surface-015`
- reviewer: `chatgpt-work-zh-CN-extra-high-full-rereview-20261221-001`
- date: `2026-12-22`
- reviewer bundle SHA-256: `8300c9afad2bc983bb22da65248df0878240578f61904885d1fa6a75e69013d4`
- review package SHA-256: `56e52d9bb3abdb132aeaeeab8ff6a07f537c351a5ca4ba56708c6877572990ea`
- coverage: pages=103, ui=118, articles=7, translation_units=122, other_surfaces=22
- production state at scaffold time: `live`
- public identity: `https://go-dev.shuijingwanwq.com/` (`go-dev.shuijingwanwq.com`)

## Reviewer conclusions

- language quality review result: `passed`
- findings: 0
- preview acceptance result: `NOT RUN`

## 复审身份与冻结输入

- 本轮模型为 GPT-6.2，推理级别为 Extra High。沿用维护者在同一 Independent Reviewer 会话核对的 Work 模型和推理配置。
- 前序 review 为 `20261222-zh-CN-tour-current-surface-014`，decision 为 `failed`，findings 数为 8。
- 前序 evidence SHA-256 为 `81e0bcea2ba6a6c77db0d76eb71b75ed4f7a6c58428ee0690e61b9f57b2ff79c`。原 8 项的定位与文字按该 evidence 核对。
- Reviewer Bundle 共 1,034,949 bytes，校验其清单中全部 10 个成员。原 scaffold SHA-256 为 `9e9fa5fe851100522550d3ed3bf74e30d703ad0f94f1f68e41eab438939e5669`。
- Tour finalization Snapshot 为 `qc-018`。本轮组合中的 103 个 Page 和 19 个 Example 源文、译文和配套身份均与 014 的冻结材料一致。沿用逐项核对所绑定的 Extra High 语言资格。
- 工程交接报告隔离副本已通过旧锚点和键盘交互 Chrome 验收。当前 evidence 的结论来自 015 冻结资产与源码复核。正式 Preview、浏览器及 HUMAN 验收为 NOT RUN。

## 正式资产身份与覆盖

| 资产 | 当前覆盖 | 本轮逐项复查 | 沿用 014 逐项证据 |
| --- | ---: | ---: | ---: |
| Page | 103/103 | 4 页与修订摘要的关联 | 103 页正文、标题、路由和标记身份匹配 |
| UI | 118/118 | 2 条修订文案及受影响控件的组合用法 | 116 条文案完整对象匹配 |
| Article metadata | 7/7 | 目录组合消费 | 7 条完整对象匹配 |
| Course SEO | 103/103 | 4 条 description 及对应 Page | 99 条完整对象匹配 |
| Other surfaces | 22/22 | 8 份变更源码及其相邻消费者 | 14 份完整对象匹配 |
| TU 组合上下文 | 122/122 | 导航与 UI、摘要组合 | 103 Page 和 19 Example 的原始语言和路由上下文匹配 |

完整覆盖沿用前序 Extra High 逐项 evidence 的精确资产身份。逐 key、page_id、article、surface id 和 Example unit_id 检查集合及顺序，核对实际内容而非仅比较数量。4 页的记录只变化 description 字段，2 个 UI 项只变化 target，8 项源码记录只变化内容与对应 SHA-256。

- 英文 UI SHA-256 为 `043e10aa707ddf51693649a9850d4e8bd6aa922ff1d6d69a9acce94cc7169548`，中文 UI SHA-256 为 `cff3dae0422f40d455ed93173c30f056a2a0e561f82b89c633ed6297f928296e`。
- `locales/zh-CN/article-metadata.json` SHA-256 为 `b35eec52636238836fb9d904dbf03a627a2ccd95dc4279567e13001f32b836a6`。
- `locales/zh-CN/course-metadata.json` schema v1，SHA-256 为 `49dddaef87ae139298bd03ec2f8ec0798c9990e251ca9c2eaf678f68d15bc23e`。
- 术语表 `locales/zh-CN/glossary.yaml` SHA-256 为 `8274adcbf02829356d814a6bed6b77bf9e4508d850c0eed7efabd1fcbecbe54c`，与前序一致。
- 本轮读到 Course SEO 规范只更新 v1 迁移顺序和精确 revise 传输合同。当前 015 仍以完整 Page 英文和 canonical 中文为 schema v1 语义边界。
- 机器提示从 264 项变为 266 项，新增两处分别对应 methods/3 的 int 和 methods/16 的 i.(type)，均为有意保留的 Go 代码身份。

## 原 8 项 findings 关闭结果

| 原项 | 位置 | 关闭依据 |
| --- | --- | --- |
| F01 | `flowcontrol/8` Course SEO | 已关闭。准确分开调整停止条件后观察迭代次数、尝试初值和比较函数结果。比较对象明确为标准库 math.Sqrt 的结果，牛顿法及循环练习保持对应。 |
| F02 | `methods/3` Course SEO | 已关闭。分别说明接收者类型须在声明方法的包中定义，以及 int 等内置类型本身的限制。和该页 MyFloat 示例的定义方式相容。 |
| F03 | `methods/16` Course SEO | 已关闭。描述用 i.(type) 进行类型匹配，随后确定分支变量的类型和值，与 case T、case S、default 三个上下文一致。 |
| F04 | `concurrency/1` Course SEO | 已关闭。当前 goroutine 求值的是函数值和实参，新 goroutine 执行的是被调用函数，同时保留共享内存同步说明。 |
| F05 | `tour.list_description` | 已关闭。交互式入门课程明确指 Go 语言之旅。第二句引导浏览其模块和课程，搭配目录标题与正式 /tour/list 路由。 |
| F06 | `site.intro` | 已关闭。「首个推出」表述交付顺序，「项目架构可扩展」说明项目能力。首页正文、meta description 和现有多个语言入口在冻结源码中保持一致。 |
| S01 | 共享旧锚点 | 已关闭。逐项对照历史主题和现行课程，移除主题采用既有回退，详见下表。 |
| S02 | 共享键盘可访问性 | 已关闭。源码为原来仅点击的目录、反馈、课程展开和编辑器控件提供原生按钮。目录、状态、配套事件及焦点逻辑的闭环详见变更源码表。 |

## S01 实际课程落点

复核从旧 fragment 读取、映射到课程路由以及无映射时返回 Welcome 的组合。73 个键连续且去重，67 个现行目标均存在于冻结 Course Page 集合。6 个回退项为 #29、#49、#50、#58、#59、#63。历史 #32 的切片主题现落在说明切片上下界与省略写法的页面。

| 锚点 | 冻结历史主题 | 现行目标 | 目标课页或行为 |
| --- | --- | --- | --- |
| `#9` | Named results | `/tour/basics/7` | 命名返回值 |
| `#32` | Slicing slices | `/tour/moretypes/10` | 切片的默认边界 |
| `#33` | Making slices | `/tour/moretypes/13` | 使用 make 创建切片 |
| `#34` | Nil slices | `/tour/moretypes/12` | Nil 切片 |
| `#35` | Range | `/tour/moretypes/16` | Range |
| `#36` | Range continued | `/tour/moretypes/17` | Range（续） |
| `#37` | Exercise: Slices | `/tour/moretypes/18` | 练习：切片 |
| `#38` | Maps | `/tour/moretypes/19` | 映射 |
| `#39` | Map literals | `/tour/moretypes/20` | 映射字面量 |
| `#40` | Map literals continued | `/tour/moretypes/21` | 映射字面量（续） |
| `#41` | Mutating Maps | `/tour/moretypes/22` | 修改映射 |
| `#42` | Exercise: Maps | `/tour/moretypes/23` | 练习：映射 |
| `#43` | Function values | `/tour/moretypes/24` | 函数值 |
| `#44` | Function closures | `/tour/moretypes/25` | 函数闭包 |
| `#45` | Exercise: Fibonacci closure | `/tour/moretypes/26` | 练习：斐波那契闭包 |
| `#52` | Methods continued | `/tour/methods/3` | 方法（续） |
| `#53` | Methods with pointer receivers | `/tour/methods/4` | 指针接收者 |
| `#54` | Interfaces | `/tour/methods/9` | 接口 |
| `#55` | Interfaces are satisfied implicitly | `/tour/methods/10` | 接口是隐式实现的 |
| `#56` | Errors | `/tour/methods/19` | 错误 |
| `#57` | Exercise: Errors | `/tour/methods/20` | 练习：错误 |
| `#58` | Web servers | `/tour/welcome/1` | 原有无匹配回退 |
| `#59` | Exercise: HTTP Handlers | `/tour/welcome/1` | 原有无匹配回退 |
| `#60` | Images | `/tour/methods/24` | 图像 |
| `#61` | Exercise: Images | `/tour/methods/25` | 练习：图像 |
| `#62` | Exercise: Rot13 Reader | `/tour/methods/23` | 练习：rot13Reader |
| `#72` | Exercise: Web Crawler | `/tour/concurrency/10` | 练习：Web 爬虫 |
| `#73` | Where to Go from here... | `/tour/concurrency/11` | 接下来…… |

## S02 与变更源码组合

| 文件 | 当前 SHA-256 | 复审依据 |
| --- | --- | --- |
| `_content/tour/static/js/controllers.js` | `379b6f3e597151768a41209cc84cbcbd7a007b3b40c3056e2d7802eccee5f129` | 依据真实页目的地保留翻页命名。运行与终止按钮互换时按原焦点及可见性转移焦点，已有 UI 文案继续消费。 |
| `_content/tour/static/js/directives.js` | `e0d264c761d4bc70e687ea7124a8b673b2d34a80a52e541ffa6a8f45b9ccdd98` | 目录以共享状态驱动面板和各课程展开。Escape 关目录并返回触发按钮。反馈按钮的原有 Issues 点击动作可以由原生按钮激活。 |
| `_content/tour/static/js/values.js` | `414aa005422768e7875a789ff15736afe5aa1b90f2b04094f5a214a04c6966a7` | 核对 #1 到 #73 全表，67 项指向有效现行课程，6 项采用既有 Welcome 回退。课程模块与快捷键配置保留。 |
| `_content/tour/template/index.tmpl` | `dce5c8a5482b8a62fefe319eddadd76eb69f4b9b13e125d4004c90c8c9ba3a5e` | 目录容器使用 tocOpen 同步组合状态，两个页首入口及主题、语言选择、首页链接继续使用原有身份。 |
| `_content/tour/static/partials/editor.html` | `6786126284d420243d1f55a19311c00d81ee50c2aae577589ba83e21be8471ec` | 文件、语法高亮、导入和执行工具使用原生按钮。文件与两个开关提供 aria-pressed，翻页链接仍按实际目标命名。 |
| `_content/tour/static/partials/feedback-button.html` | `5f99e406ba323fb9bd280cc934e1242767f15baecd0de56e00331d32e42111df` | 原生按钮以 feedback.open 提供本地化名称，图标为装饰，外层事件仍打开项目 Issues。 |
| `_content/tour/static/partials/toc-button.html` | `8c94cc1d5cd2f6cb095595deeb6728e78a832e65dc78d3d14091527826776cde` | 原生按钮以 toc.title 提供名称，aria-controls 指向 tour-toc，aria-expanded 对应 tocOpen。 |
| `_content/tour/static/partials/toc.html` | `ad56cdd9f1cd20e0b5c8ddefe79b5febe37672f826a9970ee76ecb6a00b9fe3a` | 面板的 id 与目录触发器一致，各课程展开按钮的可访问状态、受控列表 id、显示条件通过同一状态对应，课程链接保留。 |

本轮同时核对首页和 Tour 页首图片链接的「首页」、正常翻页的「上一页」「下一页」及边界回目录、教学二叉树替代文本、反馈真实目标及 Playground 退出文案。课页文章、示例和 canonical 消费绑定与前序一致。当前正式语言资产和冻结源码未发现本轮引入的组合回归。

## 决策与停止点

Stage A 基于 8/8 前序 findings 均已关闭、其余资产身份匹配及新发现 0 项判为 passed。本证据停在 Stage A 记录前。

- `docs/LANGUAGE_DEFECT_EXHAUSTION.md`
- `AGENTS.md`
- `docs/WORKFLOW_HANDOFF.md`
- `docs/CHATGPT_LANGUAGE_GENERATION.md`
- `docs/COURSE_SEO_METADATA.md`
- `docs/GLOSSARY_REVIEW.md`
- `docs/LOCALE_SURFACE_REVIEW.md`
- `docs/TRANSLATION_QUALITY_REVIEW.md`

`DOCS_CHECK=PASS` · `REMOTE_CALLS_USED=0` · `STOP=before-tour-surface-record`

## Final decision

- decision: `passed`
