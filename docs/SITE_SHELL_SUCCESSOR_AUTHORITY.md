# Site v2 Shell successor language authority

后续新增 frozen Page package 与已接受 structured source 的正文扩展，使用[Source content adoption](SOURCE_CONTENT_ADOPTION.md)。本文件下述首轮 shell adoption 保持原始固定 scope；不能把它或 raw-unchanged structured-input-reopen 用来隐式采纳新的正文。

首次 zh-CN Site v2 发布已采用完整 Homepage。当前 `/` 的来源为已登记的 `_content/index.md`。一个物理页面对应一个完整正式 Page TU，沿用 `go-learning/page-translation-unit/v1`。内部 slots 仅负责保护、还原与影响分析。

沿用 `site-v2-shell`。原 foundation 的 `go-learning/shell-source-successor/v1` 和 `go-learning/shell-successor-affected-scope/v1` 保持 pending 时的原始身份。后续 `go-learning/shell-current-adoption/v1` 绑定 foundation、原 global authority、六份来源、package identity 和重建及运行依赖，留存于 `data/site-shell/successor/current.json` 所指的原件。现行 reader 从[已合并的来源投影](REPO_LOCAL_FROZEN_SOURCE.md#现有-source-authority-的版本接续)读取，再应用相应的表示更新。无需重复 adoption。

## Source 与提取边界

| Source | 语言职责 | 正式表示 |
| --- | --- | --- |
| `_content/index.md` | Homepage metadata、正文、可访问性属性与安全教学注释 | 1 个完整 Page TU |
| `_content/site.tmpl` | shared chrome 可见文本、可访问性属性、输出到图片 alt 的 `$alt` 字面量 | site-level structured slots |
| `_content/menus.yaml` | header/footer labels、explanations、social accessibility names | site-level structured slots |
| `_content/resources.yaml` | resource title、description、iconName | site-level structured slots |
| `_content/testimonials.yaml` | testimonial role title、quote | site-level structured slots |
| `data/site-shell/translation.html` | `/translation/` 项目自有正文 | structured 正文，按当前计划生成或精确复用 |

`data/site-shell/home.html` 仅 historical predecessor，不能成为本次 `/` 的 current publication source。旧 bytes、Generation、closure、Surface、activation evidence 不重写、不删除；historical closure reader 继续证明旧 judgment，但旧 completion 不满足新 source 的 current completion。Source adoption 本身不授权 activation 或上线。

模板先做 action/comment/quoted delimiter 词法隔离与 Go template 语法检查，不执行 template。named-template signatures 仅在语法检查的临时内存表示中归一化。原 function/name/control-flow、HTML/JS/CSS、URL、class、比较与 dispatch 字面量保持受保护代码；Material Icons ligature 不是语言。只有 frozen `$alt` 的可见 sink 字面量属于语言，其他赋值仍是代码。动态数据引用不会作为待翻译字符串重复投影。

Homepage 的 YAML title/summary 是可见 metadata，`template: true` 保持机器字段。源码 coordinates 保留原始 bytes，整个 Page 的 boundary/protected token 表示可逐字节还原 frozen source。textarea 中的代码、字符串与无法安全识别的注释保持 protected；可识别的自然教学注释复用现有 `SafeTeachingCommentBodies`，不扩大其保守规则。

YAML 使用标准库实现的 `internal/sitecontent/shellyaml` 严格冻结语法子集，输出带源坐标的 AST；覆盖本批实际使用的 nested mapping/sequence、flow mapping、quoted scalar 与 `|`/`|-` literal quote。它不是通用 YAML reader，额外语法必须显式扩展，不能近似解释。duplicate keys、alias/anchor、unknown fields/types、multiple documents、folded/multiline quoted scalar、unsupported escapes 与额外尾部均 fail closed。不新增 module dependency，不改正式 `go.mod`/`go.sum`，不做 tidy。package import-path display title、testimonial name/company 作为固定身份保留在 source 中，记录于 `locked_visible_identity_locators`，不成为译文生成槽位。quote 中的强调 markup 保持 protected。

## Exact carry 与 affected scope

下述为首次 zh-CN 接续的映射依据。scope 绑定 accepted predecessor completion 的 exact SHA、完整 shell/Learn-Docs closure、既有 independent Surface evidence、validated target SHA 及原 structured output。旧五槽位按原保护表示独立逐一映射，不拆开 bundled navigation block 后冒充已有逐 label 审核。仅规范化 source whitespace；不依据中文相似度、重复字词或包级 SHA 猜测 carry。每条 mapping 明示 old slot、exact-source candidates、唯一可接受 destination、carry/affected、原因和 evidence。source、role/context、encoding、protected structure 或 target 合法性无法证明均 affected；ambiguous destination 也不 carry。

当时的 `language_units` 分别列出 Homepage Page、四种 structured sources、translation body 与49个已接受 Learn/Docs Page。每个 source 的 `generation_required_slots` / `exact_carry_slots` 给出完整 exact ID set；Page 的 `formal_unit_id` 仍只有一个。Learn/Docs carry 保持原 physical source、Page ID、route、accepted target 与 closure/Surface evidence，不因 shared chrome 新增而使 Page 本身 stale。translation 正文 source/target 未变则 carry；shared chrome 是独立待完成语言 source，不要求重新生成正文。

## Foundation 时点的 terminology impact（历史事实）

foundation 当时只为五个新 source 提出 contributor contexts，剔除模板代码与机器字段，并记录新增、变更和退休的来源。随后五份来源已登记到统一语料，zh-CN Unified Glossary Review 012 覆盖当时的 corpus identity。原 pending artifact 未改动语言、审核或激活证据。各 locale 按[当前语料与审核合同](GLOSSARY_REVIEW.md)单独判断资格。

## Current adoption、六份原子 closure 与 JIT

以下是原来源登记入口的合同，已完成采用的站点不重跑。`site-content shell-adopt --input <frozen-foundation.json>` 只读构造 adoption；`--apply --prior-sha256 <原 GlobalPath 文件 SHA>` 执行 exact CAS、immutable adoption save 和 atomic no-overwrite current pointer。`shell-adoption-check --input <adoption.json>` 重建 source/manifest/parser/corpus projection、package/dependency identity。未知 parser、source/target/structure drift 或不完整 inventory fail closed。旧 foundation 和全部历史 evidence immutable，不 mass migrate。

Shell closure 要求完整的 Homepage A-only finalization，以及 site.tmpl、menus、resources、testimonials 和 translation.html 五份通过验证的结构化资产。按[正式计划](SITE_V2_WORKFLOW.md#unified-structured-assets)核对每项 Expected 和 carry。复用须有可接受的原始基线及当前证明，缺项不能用历史页面或其他 locale 的审核补齐。

两类生成都需要时，先完成 Homepage 的共享 TU 导入、还原与机器校验，再准备当时 CURRENT 的 Structured Bundle。Homepage 仍须独立 QC、必要的修订与再审、A-only 终结及当前授权。Learn/Docs 按[自身完整集合](LEARN_DOCS_MEMBERSHIP.md)收口。原 zh-CN 的 49 页与 `qc-012` 是当时可复用的前驱，其他升级按实际资格和复评授权判断。各包 closure 就绪后进入 Integrated Surface。

runtime `/` 消费 completed `_content/index.md`，所有正式 Site 页面共用 completed site.tmpl/menus；resources/testimonials 与 accepted Learn data 供完整 Homepage 模板消费。沿用冻结 upstream tmplfunc named-template semantics，不把模板或内部 slots 另造 TU。company grid 只读取 manifest-bound 的冻结 machine/brand metadata，不注册 solutions routes；未覆盖链接仍 go.dev，未覆盖 HTTP 仍 true 404。`/tour/**` 保持独立 renderer。Surface 检查组合质量和本次审核范围内的结构化资产，不在 Surface 中给 Homepage TU 重新评级。carry 保留真实审核身份。

## 离线命令与 currentness

下面保留 zh-CN 原 foundation 的命令和归档位置，供追溯原始证据。正常语言升级不重放。

```sh
# 只读 preflight，完整输出 pending affected scope：
go run -mod=readonly ./cmd/tour-i18n site-content shell-successor --locale zh-CN
# 只追加 immutable source/affected artifacts；不启动任何语言或 runtime 操作：
go run -mod=readonly ./cmd/tour-i18n site-content shell-successor --locale zh-CN --apply
# 使用上一条打印的真实 affected_scope_path：
go run -mod=readonly ./cmd/tour-i18n site-content shell-successor-check --input <affected_scope_path>
```

artifacts 位于 `data/site-shell/successor/sources/<identity>.json` 与 `affected/<locale>/<identity>.json`。current-check 重算 extraction、source/manifest bytes、predecessor evidence、mapping、terminology 与完整 exact scope，并要求 strict canonical JSON 与 self-addressed path 完全一致。parser dependencies 显式绑定 repository path/SHA，不绑定 whole repository SHA，不读取外部 checkout 或旧 physical source ZIP。不依赖 renderer、`/dl` 或联网服务。
