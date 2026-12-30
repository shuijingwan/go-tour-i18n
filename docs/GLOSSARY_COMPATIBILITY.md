# Glossary Compatibility / Freshness Gates（Site v2-B）

## Versionless locale authority（V2-D 收敛）

v1/v2/v3 是 implementation/content-package milestone，不是 locale language governance namespace。Content package 可以版本化；Locale language system 不版本化。全站只有 `locales/<locale>/glossary.yaml`，不得 Tour/Docs/v2 split。current executable migration、统一 corpus、一次完整 glossary generation/refresh、统一 structured assets、完整 Page TU 与 delta-aware integrated Surface contract 见 [Site v2 Workflow](SITE_V2_WORKFLOW.md)。本节是全站扩展入口；下文旧 Tour workflow/evidence 保持兼容，不授权重复初始化 locale 或改写历史证据。

已有 Tour-complete locale 首次扩展按[已上线 Tour 首次升级](SITE_V2_WORKFLOW.md#已上线-tour-首次升级)执行。先处理共享来源，取得当前统一术语审核后按各 owner 补齐 Compatibility 输入。已有 locale 不重复初始化。Course SEO 按自己的 canonical source 和 ready target 合同单列。Learn/Docs 缺少 canonical SEO authority 时不创建 SEO target。

新 unified receipt `go-learning/unified-glossary-review/v1` 与 old v1/Tour legacy coverage additive 共存。新 Generation 要求 current unified coverage；旧 completion仍按旧 evidence合法验证。unified current exact优先；多个 current unified receipts、glossary/corpus mismatch fail closed。旧 receipt immutable，不 retroactively upgrade corpus coverage。glossary bytes不变但 corpus变了仍需一次 full unified Review；不猜造 corpus compatibility shortcut。新 glossary byte change须 full unified PASS后才用 V2-B semantic delta/精确 lineage复用旧结果。


本规范是 downstream compatibility 的正式执行入口。唯一全站术语表仍为 `locales/<locale>/glossary.yaml`；不创建 Tour、Learn、Docs 或其他 surface 的 override。兼容性分析只复用历史已审核成果，不作语言审核，也不授权新的 Generation 使用旧术语表。正式语言 Generation / 独立 Reviewer 模型政策见[共享五角色配置](SHARED_TRANSLATION_UNIT_LIFECYCLE.md#五角色与执行成本)。

## 不可变 bytes 与完整 Review

每次修改已审核 glossary **之前**，先保全原始字节。已有精确不可变归档时由 `stage glossary-land` 复核原件、原审核依据和归档，允许同字节的历史 Unified 审核在 corpus 变化后证明原件，也允许已保存的失败决定用于该次 finding 修订。该证明只用于保全，不能授予下游 current PASS。没有原始归档时须在原件尚在、原审核仍有效时执行 prepare/archive。

```sh
go run -mod=readonly ./cmd/tour-i18n glossary-compatibility archive --locale <locale>
```

它要求原 `RequireCurrentGlossaryReview` 的完整 byte-current PASS，保存 exact bytes 到 `data/glossary-history/<locale>/<sha256>.yaml`。locale 由路径及正式 Review authority 绑定；文件名 SHA 必须与实际内容一致。相同 bytes 幂等复用，不同 bytes 拒绝覆盖；路径 traversal、父目录/文件 symlink、非普通文件拒绝。不依赖 Git history、网络或聊天。旧 bytes 缺失时 assess/resolver fail closed，不允许仅凭 SHA 重建。

之后才由 Generation session 交付完整 glossary 并由维护者按[换版合同](DETERMINISTIC_STAGE_COMMANDS.md#已上线-tour-换版与提交检查点)安装，并由独立 Reviewer **重新完整审核**。comment/order/format 等任意 byte change 也使旧 receipt stale；Glossary Reviewer Bundle 始终包含当前完整 bytes。新 `glossary-review record --decision passed` 会先归档本次完整已审核 bytes，再保存原格式 receipt；旧 receipt 不变。这个自动归档不能找回修改前丢失的版本，不能替代 prepare。

V2-B 的当前 cohort bootstrap 使用正式 Go CLI：

```sh
go run -mod=readonly ./cmd/tour-i18n glossary-compatibility archive --all
go run -mod=readonly ./cmd/tour-i18n glossary-compatibility config-baseline --all
```

`--all` 从现有 live authority 确定 65 locale，先预检整个请求集合。此次生成 65 份 glossary baseline archive，以及覆盖 65 locale 的 83 份可证明原 config bytes 的独立 baseline；另 25 个无法证明原 config bytes 的历史 gate 不补造 baseline。所有动态 evidence 按 locale 独立，shared config 原始 bytes 只存入 content-addressed immutable common archive。上述 bootstrap 不改变任何 glossary、Review、QC、Surface 或 content completion 文件。

## 正式 evidence 与 current-check

已上线 Tour 首次升级先完成[共享来源及各 owner 前置](SITE_V2_WORKFLOW.md#已上线-tour-首次升级)。`campaign-plan` 识别待办，未取得 canonical 资格时 Course 行可为 pending。它不能证明当前 inventory 可读。`assess` 会先归档当前 glossary，还可能发布前驱 lineage，不能用作只读探测。

### 只读交接选择

已有换版前 SHA 时，使用 `go run -mod=readonly ./cmd/tour-i18n glossary-compatibility handoff --locale <locale> --old-sha256 <sha>`。只接受上述两个单值参数，无路径输入。保留该轮开始时的真实原件 SHA，不能按历史文件名、时间或候选数猜测。每次重读当前唯一 Unified PASS、双端原件归档、正式 inventory 和现有证据。与下述 inventory 二选一，无需先后执行。两者均只读，无 prior 写入或 CAS。

stdout 为 JSON，包含 locale、inventory、current_sha256 和 next。按 next 只做对应动作。

- `no_edge` 表示本轮同 SHA 且没有现有入边，直接回当前 campaign 和 TU 资格检查，不造自环。
- `assess` 时用返回的 `edge_old_sha256`，经授权后执行下文 assess，保留 path。需要精简影响清单时用同参数 handoff 复核该 path，或用原 check 复核并消费 assess 的完整结果。该命令可能写入正式证据和前驱，禁止探测性执行。
- `consume` 时已用与 check 相同的完整 inventory 和 lineage 验证匹配的 evidence，核对返回的仓库相对路径后消费，无需重复 check。非空 affected_scopes 为这一条边的真实影响清单。历史链由各正式 consumer 逐 scope 验证。

同 SHA 也会检查真实入边。候选、UI、Article、canonical 或 SEO 绑定变化后，回到 handoff，重用当前证据或复核原边。没有换版前可信 SHA 时只用 inventory 查缺。任何缺件、冲突、身份或完整性错误非零退出，停止相应消费并按 owner 诊断。只读步骤可在修复后重跑。assess 失败先查明已发布范围，禁止覆盖、盲重放或把缺失证据当无工作。

### 只读 inventory 合同

`go run -mod=readonly ./cmd/tour-i18n glossary-compatibility inventory --locale <locale>` 仅接收一次 locale。拒绝路径、old-sha256、scope、evidence、review-id、all、额外参数或写入选项。输入均为仓库内对应 locale 的固定正式文件，不接受外部输入。重复读取会重算，mutation=none，无 CAS、归档或发布。成功退出 0，stdout 为按 scope 类型计数的 JSON 对象，使用 `tu`、`ui`、`article`、`seo-page`、`seo`、`surface`，无上下文的类型不输出。按实际 membership 比较，不能把行数相加当作 TU 总数。

要求源锁、已注册 adapter 和当前唯一 Unified Review。直接使用 assess 的完整 context reader，核对 latest 已通过候选的 source、绑定的 validation 及已有 candidate SHA、严格 UI、Article、locale Course base 基础集合、canonical 目标和其它表面。v2 必须有完整 current 英文和独立英文审核。历史 validation 无 candidate SHA 时仍依赖正式 restore 与当前机器验证。这里不要求通过依赖该兼容边的当前验证、promotion 或 locale Course refresh。输出仅说明 inventory 能构造，不证明旧 glossary、lineage、A、兼容分类、独立审核或发布资格。任何失败停止并定位 owner，未知变更保留现场。成功后只有确需跨不同 SHA 时才进入 assess。

### 保存与消费

取得新 full Glossary Review CURRENT PASS 且所需前置已满足后，按原合同执行。

```sh
go run -mod=readonly ./cmd/tour-i18n glossary-compatibility assess \
  --locale <locale> --old-sha256 <archived-old-sha256>
go run -mod=readonly ./cmd/tour-i18n glossary-compatibility check \
  --locale <locale> --evidence data/glossary-compatibility/<locale>/<identity>.json
go run -mod=readonly ./cmd/tour-i18n glossary-compatibility status \
  --locale <locale> --old-sha256 <archived-old-sha256> --scope tu:<unit-id>
```

CLI 输出 JSON；`status` 为 `exact`、`compatible`、`affected`、`missing evidence` 或 `stale evidence`，附 enum reason 与有序 chain。`exact` 仅表示调用方两个 glossary identity 相等，消费者仍须验证自己的 source/candidate/provenance/full Review gates。只有 `exact` / `compatible` 可以接受；其他结果不授予复用权限。

Schema identity 为 `go-learning/glossary-compatibility/v1`，JSON Schema 为 `data/glossary-compatibility.schema.json`。正式文件在 `data/glossary-compatibility/<locale>/<evidence_identity_sha256>.json`，不可覆盖。old/new archive refs 各自含真实 path/SHA；new full Review ref 绑定完整 passed receipt 的 path/file SHA；另外包含 normalization/algorithm version、normalized delta、exact context inventory、affected/compatible scope、prior lineage 和 self identity。self identity 是 `evidence_identity_sha256` 置空后的 Go contract JSON SHA，file reference SHA 则是保存后的完整原始 JSON bytes SHA，两者用途不同。

共享 Go API `ResolveGlossaryCompatibility` 重建当前 formal inventory、delta、classification 与 self identity，严格比较全部 evidence。unknown fields、duplicate JSON keys、trailing JSON、错误 locale/version/path/hash、missing archive/review、空/重复/遗漏 scope、overlap、tampered reason、断链/循环/分支及 context mismatch 都 fail closed。未知版本不会部分容忍。

## Semantic delta 与影响规则

Normalization `tour-glossary-normalization/v1` 使用当前 glossary loader 的窄行格式，保留其实际消费的 literal key/value；支持 `mandatory`、`preferred`、`forbidden`、`keep`。排序后比较 category/term/old/new，新增/删除分别保留 null。full-line comments、section/entry order、表示空白不算语义变化，但不降低完整 Review 的 byte gate。重复 section/entry、locale mismatch、encoding ambiguity、unsupported legacy `terms` 或不支持的语法均拒绝 normalization。

Impact algorithm `tour-visible-glossary-impact/v2` 复用 validator 的 `visibleCandidateTextBytes`、present program-font/link/directive/preformatted 保护语义、Go Example comment parser，以及 forbidden 的 Unicode/apostrophe boundary。rich UI 使用现有 markup whitelist 提取 label 文本并去掉 link target；plain UI 保留 literal 可见文字。v2 只增加一条窄的 existing-target compliance 证明：避免“把历史 target 早已稳定使用的首选术语正式登记进 glossary”机械等价为语言内容变化；它不执行新的语言审核。

- Delta 为空：`semantic_delta_empty`，所有 exact context compatible。
- 只有约束删除：`constraint_removed`，不机械要求重译。
- 新增 `preferred`：source 不出现时仍为 `changed_source_term_absent`；source 出现、同一 formal target 已逐字包含新增 target literal，且 target 中没有继续残留该 source term（source 与 target literal 相同的规则除外）时，以 `preferred_target_already_present` 证明 compatible。该证明只复用已有 accepted target，不表示 preferred 是无条件字符串替换，也不授权新 Generation 跳过当前 glossary。source 出现但 target 无该 literal 时仍 `preferred_source_term_present` affected。
- 新增 `mandatory`：只有 formal context 本身就是 exact source label，且现有 target 与新增 mandatory target exact 相等时，以 `mandatory_exact_target_already_present` 证明 compatible；普通 Page/段落中出现该 source term 仍 `mandatory_source_term_present` affected。
- 已存在的 `mandatory` / `preferred` 映射发生 target 变化时，只要 source 命中仍 affected；不得因为新 target 碰巧出现就把真正的规则变更当成 carry。新增/改变 `keep` 仍不尝试语言 compliant 判断，source 命中即 affected，因为它会改变 protector / protected input 语义。
- 新增 forbidden：visible target 的现有 boundary 规则命中时 affected；URL、link target、program font、directive、protected preformatted/Go code 不作为译文命中。可翻译 Go comments 和 link labels 仍检查。
- 无可靠 source→target mapping 的 mixed Go/JS/template surface：任何新增/改变约束均为 `unknown_parser` affected；不扫描 raw source 后宣称 absent。空 delta/纯放宽仍 compatible。

`preferred_target_already_present` 是保守的历史复用证据，不是目标语言 NLP 判断：只做 whitespace-normalized exact literal containment；target literal 以 ASCII 字母/数字/下划线起止时还要求对应完整词边界，因此 `goroutines` 不能冒充已符合 `goroutine`。若 target 使用其他同义表达、语序变化后不再包含 literal、仍残留该 source term、或 parser 无法给出可靠 source→target pair，则 fail closed 为 affected。`mandatory_exact_target_already_present` 更严格，只接受 exact label pair。

Inventory 精确包含 `tu:<UnitID>`、`seo-page:<page-id>`（完整 source/canonical target）、`seo:<page-id>`（v2 canonical English description + localized description）、`ui:<key>`、`article:<article-file>`、`surface:<surface-id>`，保存 source/target 与实际文件 refs/hash。每类 formal exact-set 由现有 Catalog/UI/article/Course/surface parser 确定。UI、article、Course asset 的 whole-file refs 是保守的当前性绑定：其中任一改变需重新 assess；不在扫描遗漏时默认 compatible。

## Lineage、QC 与恢复

本节逐 edge lineage 是旧 reader 与未建立 checkpoint 的 compatibility/recovery 合同。新 shared current authorization 按[历史/当前解耦 contract](CURRENT_TRANSLATION_AUTHORIZATION.md)从 original Reviewer glossary 直接评估 actual current endpoint；它仍复用本文件的 semantic algorithm、完整 current Unified Review、exact source/candidate 与 current validator，不接受 unknown，不制造 A。checkpoint 的正常 downstream 不再要求恢复中间 compatibility/mutable states；既有 chain 和其他 derived consumer 的独立 gates 保留原 bytes 与严格边界。

100% predecessor A carry-forward、0 新 Reviewer Unit 是合法 incremental finalization：`quality-check finalize --locale <locale> --snapshot-id <current> --previous-snapshot-id <finalized-predecessor>` 使用与 scope 完全相同的 effective scope，要求全部 A、零 pending/B/C/D，并验证 predecessor finalized authority。无需也不得创建空/假的 current `quality-check-results.json`。finalization 的 additive optional `previous_snapshot_id` 固定该选择，`predecessor_finalization` 绑定其 exact path/file SHA；`quality_check_results` 只列真实参与 lineage 的历史文件。Unit 保留真实 `source_snapshot_id` 与 exact `compatibility_chain`，当前 manifest/glossary 和完整 CURRENT Review gate 不变。已有 results 的 persisted predecessor 与显式参数冲突时拒绝；旧 finalization bytes 不修改。

Resolver 从原 SHA 沿唯一连续 old→new chain 到实际当前 glossary；每一跳对请求 scope compatible、receipt/archives/context/self identity 可验证才放行。历史中间 glossary 的完整 passed Review 仍绑定其 immutable bytes，链末端必须有当前完整 Review PASS。检查历史中间 Snapshot 时也验证它后面的路径能安全到达当前 glossary。不同 new SHA 分支一律 ambiguous，不猜路径；同一边的 stale context 版本不能替代唯一 current 版本。

Artifact repair 后原 inventory stale，重新 assess 产生新的 immutable evidence。同一历史边可对新 exact inventory重新分析，必要时递归保存新的 predecessor evidence；旧 evidence 不覆盖。重新评估使用真实 archived old/new bytes 与原 full Review，不生成 Reviewer 结论。修改过 candidate/source 的 Unit 仍因精确 identity 改变而不能继承旧 A。各历史边仍逐跳检查，不能跳过曾受影响的中间约束选择快捷路径。

新 Snapshot 仍完整、绑定当前 glossary bytes，并要求完整 Review CURRENT。旧 Snapshot 不修改。QC scope 比较 source/candidate/batch/validation/attempt/page identity；跨 SHA 只有 scope compatibility 成功的 A 可 carry-forward。affected/missing/stale Unit 进入 pending；发生 protector drift 时走原 `--glossary-stale` 精确同 kind recovery，否则先建立当前 Snapshot，再由正式 QC 的 B/C/D finding 授权 revision。Page/Example 分离、每批最多 60、protected validation、A-only finalization 不变。

新 finalization 绑定当前 Snapshot/glossary，Unit 中保留原 `source_snapshot_id`、当前 exact Snapshot identity，以及 optional `compatibility_chain` refs；原 QC response 不伪造。QC Reviewer Bundle 保存实际 scope、当前完整 glossary、相关 immutable evidence/archive/Review bytes。历史 finalization 保持原 bytes；若原链本身已 stale，不假装其 current，使用新的当前 Snapshot/finalization 收口。

约束删除导致 protector 输出变化时，只能经绑定历史 Snapshot/真实 input/candidate/validation 的 archived glossary 恢复原 protected input；随后仍验证原 raw response restore 以及当前 canonical validator。不能据此处理受影响 Unit或让 retry/new Generation 使用旧输入。

## Course SEO、Surface 与 config projection

新 v4 `record-a` 先把本次 project/seo exact bytes 保存到 `data/surface-config-history/<sha>.go`，再写新 gate；检查时重建这些原始 bytes 的 projection，要求与 gate 内 projection 一致。schema v4 自己保存的 AST/hash 不能脱离真实 archived config bytes 单独放行。

Course SEO loader/refresh/revise 对每 page 的历史 `glossary_sha256`，要求 exact current SHA 或同时通过 `seo:` 与 `seo-page:` lineage。其余 source、canonical description、target、route、schema、provenance gates 不变。refresh 只替换实际 stale pages，保留其余 page 的历史 SHA/provenance；同一个文件可以合法包含不同 generation glossary SHA。asset 修改后必须重新 assess 原 glossary 边，才能重新证明未修改 pages 的 context 当前。

Surface A 的 glossary mismatch 只有 `scope=*` 全部 context compatible 才接受；任何 TU/UI/article/SEO/other surface affected、或后续文案 identity 改变都会 stale。新 v4 另外绑定 `tour-language-context/v1` identity：formal source/canonical target exact-set，以及 Tour/runtime/first-party JS/template/partial 原文；registry/project/SEO 由各自 semantic projection 验证，避免 raw-file hash 重新引入 debt。历史 v1/v2/v3 没有此字段，跨 glossary 必须用不可改写的 V2-A completion 原 refs + 完整 package/context digest 证明原 source/public 文案未变；缺少可恢复完整 closure 时 fail closed。`internal/contentidentity` 共享原 wire DTO，`sitecontent` 使用 type aliases，未改原 schema/JSON encoding。重新 assess 不能把后来修改的 other-surface 文案变成旧 Surface A。修复后按原 Surface workflow 取得必要独立审核。

新 Surface `record-a` 写 schema v4，保留历史 whole config SHA，并嵌入 `tour-surface-config-projection/v1`。中性 helper 使用 Go AST/gofmt 提取原 declarations（含 values/fields/function bodies），忽略普通 comment/format/order；旧 declaration 必须逐项原样存在。仅允许未被旧 declarations 引用的新增普通函数和 literal constants。新 variables/types/imports/methods/init、compiler directive 或未知 AST 不证明安全；原 canonical/SEO/public values或函数语义变化都 stale。这是保守的 Tour semantic contract，不是简单忽略 shared file hash。

历史 v1/v2/v3 可在原 project/seo whole SHA 仍 exact 时记录：

```sh
go run -mod=readonly ./cmd/tour-i18n glossary-compatibility config-baseline \
  --locale <locale> --review-id <historical-review-id>
```

独立文件 `data/locale-surface-reviews/<locale>/<review-id>.config-baseline.json` 使用 `go-learning/tour-surface-config-baseline/v1`，绑定原 gate path/file SHA、原 whole-file SHA、原 config bytes（`data/surface-config-history/<sha>.go`）、结构化 projections/self identity。current-check 重建原/当前 projection 并比较；无法取得真实原 bytes 时保持 stale。既有 v1/v2/v3 registry/English UI/Production compatibility 继续按原 gate schema组合，不产生新的 registry兼容权限。

Surface Reviewer transport 继续导出真实完整当前文件。无 exact-current schema-v4 full Surface A checkpoint 时，历史 completion 仍走原 archive/baseline 与完整 context digest fail-closed 路径。合法 historical completion root 加上 exact-current v4 Surface A、current Unified Review、glossary-bound finalized A-only TU、canonical authorization 和 strict Course SEO，可组成一次 modern current Tour checkpoint，不改旧 closure、不新增 checkpoint schema、不恢复所有旧 mutable bytes。后续 Site v2 仍 delta-aware；unchanged Tour carry，new/changed/affected 精确审核，不把这次 baseline reset 规定为长期全量重审。

## 执行与验证边界

### TranslationUnit successor 与 derived consumer 边界

Course SEO history/recovery WIP 保留但停止扩展且不得 apply，不再是 current checkpoint 主路径。TU receipt 不授权 SEO；当前 inventory/assessment/strict loader 始终使用 current bytes 与 `seo:`/`seo-page:` 双 scope。旧 compatibility、closure、Surface gate 不修改；later derived consumer 不因 TU successor 自动 carry。

Native promotion receipt 与 historical promotion recovery 的区别及 identity contract 见 [Site v2 Architecture](SITE_V2_ARCHITECTURE.md#accepted-translationunit-target-successor-authority)。schema/identity/proof_inputs exact-set 与原 compatibility evidence 永不修改。historical TU event 重新验证原 finalized QC/carry-forward，以及 immutable inventory 的 schema/self identity/delta/classification/lineage；只把 TU context exact-set 重新绑定到 source/selected candidate bytes，不要求 non-TU mutable historical refs 今日仍 exact。完整 source/glossary/candidate/validation/finalization/current-target 链不可省略。历史 A judgment 不等于 current target 授权。

多段 historical TU compatibility chain 逐 edge 使用自身 recorded inventory，不把 latest selected candidate 或后继 edge 的 inventory 套到 predecessor。每条 edge 的 TU scope 仍必须匹配完整 formal membership、parser、source 与 exact source ref；记录的 selected candidate path 必须可读，bytes 与 target/ref SHA 必须 exact。后续合法 revision/promotion/reassessment 不改写旧 A；missing/tampered evidence、断链或 affected classification 仍不授权 carry。此重绑定仅用于 TU historical verification，ordinary SEO/Surface inventory 继续使用完整 current world。

current successor selection 验证 receipt 绑定的完整 finalized Snapshot membership 对应的 canonical bytes，不只比较 changed transitions。旧 recovery 的 changed targets 即使仍匹配，其 unchanged Unit 如已由后续正式 promotion 替换，该 receipt 也只是 historical event，不能冒充 current authorization。

历史 successor event 按原 Snapshot 的 archived glossary、原 finalized QC/compatibility 和 validation context 验证，不要求原 glossary SHA 永远等于未来 current glossary。后续 glossary refresh 的 current authorization 则另须逐 TU 的 current verified compatibility、完整 CURRENT Review、exact source/candidate identity，以及绑定当前 glossary 的 A-only finalized Snapshot。缺少此新 finalization 时报告 current authorization blocked，历史 A 数量不变。历史 context override 不用于新的 compatibility assessment 或任何 derived consumer。

recorded status bytes 仅绑定 promotion/recovery 完成时的 projection，合法 mutable status 更新不使 TU proof stale；canonical 的 exact-SHA 校验不变。存在 pending/unrecovered promotion staging 时共享 verifier 拒绝 authority，不能利用旧 receipt 或 compatibility 绕过中间态。

TU event 的历史验证不授权 `seo-page:*`、`seo:*`、UI、Surface、runtime/config。它们的普通 consumer 继续验证完整 current inventory、affected-scope 与 semantic delta；Page target 更新后的 Course SEO 仍可 stale，必须独立正式 refresh/review。non-TU recorded history 不是其 current authorization；TU-critical immutable evidence 与 current canonical exact-SHA 规则不放宽。

评估和 current-check 是本地 deterministic Go workflow，无语言生成、无网络、无 Production。新 Generation Bundle、initial/revision/retry、locale assets、Course localization/maintenance仍要求完整 CURRENT Glossary Review + 当前完整 bytes，旧 artifact compatible 不使旧 transport current。批量 bootstrap 只保存 immutable machine baseline，不代表重新审核。

测试只运行新增 compatibility tests、直接相关历史 gate/validator/CLI focused tests，以及一次允许的 `content-scope check --all`。不运行 repository-wide、browser、build、preview、publish、deploy 或 upstream sync。本阶段完成即停止，不进入 V2-C/V2-D，不 commit/push。
