# 共享 TranslationUnit 的历史完整性与当前授权

current package membership扩大但已存在多个 disjoint finalized predecessor时，closure可消费 [finalization composition](LEARN_DOCS_MEMBERSHIP.md)：每个原 scope分别完整 historical integrity与 current re-attestation，再以 current descriptor做 exact union。它不是合成 Snapshot、复制 A或新的 authorization checkpoint；任何 affected/stale/unknown继续拒绝。single-Snapshot的 complete scope合同不变。组合按 current registry顺序投影，但每个原 Snapshot Unit内的 index、batch/attempt、candidate/validation及独立 Reviewer provenance保持原坐标，不把历史 index改成新的 stable index。

本能力属于 `internal/i18n` 共享生命周期，不增加 Generation、Reviewer、QC 或 package 专属状态机。旧 Snapshot、Reviewer、finalization、compatibility、successor、Surface 与 Production evidence 保持原 bytes。

独立 Reviewer 对已记录 source-mismatch finding 的纠错使用 [Quality Check judgment correction](TRANSLATION_QUALITY_REVIEW.md#已记录-quality-check-judgment-的-source-mismatch-correction)。原 results 不改写；effective A 的来源是 exact 原 judgment 加原独立 Reviewer 的 immutable correction，不能由 machine re-attestation 自行产生。新 finalization 的既有 QC input references 同时绑定原 results 和 correction；historical integrity 验证两者 exact bytes/inventory，之后 current eligibility 仍独立执行 source/candidate/validator/scope gates。无 correction 的旧 schema、proof 和 checkpoint 不迁移。

## 实施前 coupling inventory

| 分类 | 现有 authority / 函数 | 耦合与处理边界 |
| --- | --- | --- |
| immutable historical evidence | Snapshot manifest、candidate、validation、protected input/raw response、QC results、finalization、archived glossary、Generation origin | 保留真实 A 的 exact source/candidate/attempt 与 Reviewer refs；历史 reader 不要求 current glossary 或 current mutable projection 等于过去 |
| historical mutable projection debt | `verifySuccessorFinalization`、`historicalCanonicalTargetsScoped`、`compatibleLegacyCompletion`、Course SEO recovery | 原 glossary/config/status/UI/SEO whole-file 重建属于 migration/recovery；不成为已建立 checkpoint 的 ordinary TU current oracle |
| current semantic authority | `RequireUnifiedGlossaryReview`、`glossarySemanticDelta`、`classifyGlossaryContext`、registered descriptor/source | 完整独立 Unified Review 仍 byte/corpus-current；逐 TU 从原 Reviewer glossary 到当前 glossary 做同一 semantic delta，不默认 compatible |
| current machine validation | `readSnapshotUnitRepositoryEvidence`、`validateUnifiedPromotionEvidence`、`ValidateTranslationUnitCandidate`、adapter | 当前 source/accepted candidate 必须 exact；原 input/provenance 完整性与当前 validator PASS 分开，parser/adapter contract 不明则 unknown |
| derived consumer freshness | `FinalizedTranslationPackageCandidates`、`CheckPackageClosure`、`checkPackageCompletion`、Integrated Surface carry | 使用同一 current authorization；TU checkpoint 不授权 structured assets、Course SEO、UI 或新 Surface judgment，各自 gate 保留 |
| runtime/public identity | Content Scope routes、Resolver、Production identity、Integrated Surface runtime refs | 独立 current authority；不纳入 TU language judgment，不改变 public identity 或65-locale Production lifecycle |

`VerifyQualityCheckFinalization` 当前先调用 `RequireCurrentGlossaryReview`，然后用 current evaluation 重新构建原 finalization；Snapshot reader 的 compatibility resolver 又依赖完整 current global inventory。`qualityCheckEvaluation.loadEffectiveQualityCheckResults` 递归 predecessor 并重新解析 glossary chain。它们把历史 A 的真实性与今日可用性混在一起。

`FinalizedTranslationPackageCandidates` 和 package closure 继承上述耦合；`finalizationMatchesLatestPromotionCandidates` 通过 current-glossary Snapshot reader 做纯 identity 检查，亦混入历史 glossary。`target_successor` 已区分历史事件与 current canonical，但 current path 仍扫描 current-glossary finalized snapshots、恢复 baseline targets 和逐 edge context。Course SEO history 已明确停止扩展，其旧 archive/recovery 不能作为 TU checkpoint 的 derived authority。legacy Tour checkpoint 另要求 exact-current Surface A 与 strict Course SEO，这些独立 gate 必须保留。`validateHistoricalIntegratedSurface` 已做 immutable judgment verification；`currentReviewedScope` 的 activation/CAS/public context freshness 是另一职责，不由 TU checkpoint放宽。

## 必要性与兼容边界

现有 finalization wire schema 表达当时的 A-only 与 carry lineage，不能表达针对今日 adapter、glossary、full Unified Review 和 complete scope 的重新机械确证。旧 compatibility artifact 绑定跨 consumer 的完整 inventory，不能作为 package-neutral、scope-local steady-state checkpoint。扩展这些旧 artifact 会改写历史或把 derived consumer 的 mutable state 再带回 TU 判断。因此新增 additive、immutable 的共享 current authorization；不修改旧 schema、不执行 mass migration。没有 checkpoint 的 legacy consumers 保留原严格 reader；新注册 package 使用同一能力，不按 package 名称选择政策。

历史完整性与当前授权分别提供 API。机械 re-attestation 不能产生 Reviewer A：只携带已 hash-bound、exact identity 相同的原 A；任何 source/candidate drift、affected、unknown 或 current validation failure 均不能建立 complete authorization。affected-only scope 回既有 revision/re-QC/successor finalization，不生成空 Reviewer response。

## Executable contract

`quality-check authorization --locale <locale> --snapshot-id <finalized Snapshot>` 对 registered package 按 finalization 绑定的 Snapshot package authority（legacy Snapshot 使用完整 ordered source coordinates）自动选择该 package，读取同一共享 current authorization，并输出完整逐 TU classification/counts 和原 checkpoint identity。此命令可省略 `--content-package`；显式提供时由 `main.go` 的共享 dispatcher 解析，所选 scope 必须与 Snapshot exact-match，不能覆盖 Snapshot 的 package binding。native Tour 继续使用原 canonical installation diagnosis；package language authorization 与 canonical installation authority 分别保留各自 gate。诊断只读，不创建或改写 checkpoint。

- `VerifyHistoricalQualityCheckFinalization` 验证原 Snapshot/finalization exact-set、original Reviewer A、candidate/validation/attempt、archived glossary/full Review、protected input/raw 和必要的原 Surface/replacement/Generation refs。它不调用 current glossary gate 或 global compatibility inventory。optional Catalog 只提供 representation-owned historical finding/mapping reader，不把当前 package whole SHA 当成历史语言证明。
- `AssessCurrentTranslation` 按原 Reviewer 的 glossary 到当前 glossary 直接调用既有 normalization / impact algorithm。source exact unchanged、accepted candidate exact unchanged、当前 protector 可构造、当前 validator 通过和 visibility adapter 已知才可 carry；source drift 为 stale，semantic impact/validator failure 为 affected，unknown adapter/parser 为 unknown。每 Unit 绑定 current validation identity；complete scope 不能部分授权。

active canonical validation 与 historical representation integrity 分开：只有今天
`validateTranslationUnitWithGlossary` 的真实 failure 才序列化为 `current_validation=failed`
及 `current_validation_failed`。已验证的原 A/validation、unchanged source/candidate 与
exact imported invocation 共同证明历史 relation；复用现有 receipt/archive reader 核对
locale/batch/Unit/attempt、formal manifest/input、provider/model、input identity、output
SHA/size 与 archive inventory/hash，import/archive refs 纳入本次 invocation 的 enriched
consumer context，不扩充已经 sealed 的 original historical A proof。
此 enrichment 只针对当前 accepted set，不把 original archive 重新加成所有 ancestor A
reader 的无条件依赖。其 frozen bridge lineage 显式绑定的 approved-interval legacy
request 继续遵守 `NORMAL_ARCHIVE > EXPLICIT_RECORDED_LEGACY_PROVENANCE`：从 exact
transport、language Snapshot、reconciliation 与 surviving import 独立导出 requested
options，fresh 调用 `VerifyLegacyGenerationProvenance`，将 exact authority/ref 与 verified
dependencies 纳入临时 consumer proof。不扫描 provenance namespace、按 Unit/batch 猜 selector 或要求
successor manifest 重写 ancestry。archive 缺失且无合法 bound authority 时停止；archive
存在（含后来出现）时仍验证 normal archive，并与 legacy covered facts fresh compare，
冲突或损坏不可降级 fallback。
ordinary same-unit Page attempt 1 没有 bridge 时，缺 archive 的 selector 只能由已验证
A-only finalization 的 Unit 沿 `source_snapshot_id` 确定性导出：source 不得为空或等于
当前 Snapshot，必须有真实独立 A row、finalization hash-bound Snapshot/QC，以及 exact
Unit/source/batch/attempt/candidate/validation。调用现有 v1 same-unit builder 算出唯一
expected authority identity/path/options，只读取这个 path；缺失明确报错，不扫描目录、
复用 unrelated authority 或自动 record。存在时 fresh verifier 通过才消费，current active
validation 与 glossary eligibility 仍独立检查。没有新的 persistent linkage 或 output schema。
已验证原 A proof 中，exact package-bound、byte-identical machine successor 的
receipt / Snapshot / 原 input/raw / Candidate / Validation 等既有事实足够时，
current authorization assessment 复用 original-A machine fact reader；不再次执行
旧 reconciliation producer。receipt 内的 exact QC input refs 仍逐项核验 physical SHA，
与外层 proof 冲突时拒绝，不要求重复枚举同一已绑定引用。revision transport 仍额外绑定
其实际 archived raw；首次 machine proof、尚未接受的结果及不满足该既有 fact reader
合同的 representation 继续严格验证。当前 source/protector/validator/glossary 独立校验。
不拿今天的 protector/decoder 重新解释旧 response；implementation representation drift
本身不制造 affected/current-validation finding。语义 delta、当前 protector/visibility/
authority/validator 与完整 current Review 仍独立检查，不默认 compatible。

historical raw/input/candidate/validation、所需 provenance source 或 Reviewer/finalization 缺失、
损坏、identity 不符仍直接使 assessment fail closed，不伪装成可 reopen 的 machine finding。
没有 imported frozen representation 的 legacy/manual 路径仍保留严格 original inverse；
不可证明时停止，不能猜 mapping。此 current-authorization 行为修改使旧 first-real-use
verification 失效；真实 authorization/reopen/package closure 前须由 Maintainer Local
重新核对 current docs、implementation 和 direct contract tests。

- `EstablishCurrentTranslationAuthorization` 保存 `go-learning/current-translation-authorization/v1` 到 `data/translation-authorizations/<locale>/<scope-sha>/<snapshot-id>/<identity>.json`。绑定 registered package authority、exact scope、原 A proof、当前 source/candidate/validation、glossary、完整 independent Unified Review、adapter/algorithm authority 与 self identity。只有全 compatible 才 immutable/no-overwrite 落盘；不改旧 wire schemas 或 locale completion。
- `CheckCurrentTranslationAuthorization` 校验 sealed flat immutable refs，并在当前 world 重验 exact candidate。保留原 Reviewer/validation/finalization 的 hash 检查；不执行 pre-checkpoint QC predecessor evaluation、global compatibility chain 或 mutable status/UI/SEO/runtime replay。原 Reviewer/finalization evidence 缺失或损坏仍 fail closed。新 glossary 必须重新 re-attest；corpus append 且 glossary byte-identical 时仍需新的 full Unified Review，但 unchanged package 的既有 checkpoint 可继续使用。

`RequireCurrentTranslationAuthorization` 的语言资格 consumer 与确需已落盘 current checkpoint 的 `Find` / `Check` 分开。已有 receipt 的原 A、exact history、原 Review、receipt identity 均验证通过，当前完整 assessment 重新通过，且除 machine authority/validation identity 或已独立验证的 current package authority 外其余语言事实（完整 ordered TU scope、source、candidate、protected input、glossary、classification 等）保持 exact 时，可以直接消费本次 fresh assessment。同一 package 的非 TU source successor 可改变 package identity，完整 TU scope 的原 A 和当前资格仍分别验证。旧 receipt 继续保持原 identity，`Find` / `Check` 仍拒绝其 stale epoch。确需 canonical checkpoint 的 Promotion / Activation / delivery gate 仍须验证真实 current canonical authority。任何历史损坏、真实当前 validation failure、affected/stale/unknown 或其它 identity drift 仍拒绝。adopted Page 的语言 authority 复用同一 Page parser/protector/validator；其 corpus/source admission 仍独立严格验证，corpus publication 实现代码不纳入 Page 语言 validator identity。 current canonical selector 先检查同一 scope 的 receipt identity、当前 glossary/package authority 和实际 canonical target SHA，只对可能 current 的已安装 checkpoint 从最新独立 Finalization 开始执行 exact proof 与完整 current assessment。旧 Snapshot 的其它机器图不需重放，缺失或不符合当前 canonical authority 仍 fail closed。已验证 Finalization 的 latest-selection consumer 使用其 exact manifest path/SHA 进行选中 batch/Unit 对比。


### checkpoint 中的历史 representation context

历史 Finalization 的平铺证明可能同时绑定 `locales/<locale>/glossary.yaml` 的原 SHA 和对应的 `data/glossary-history/<locale>/<sha>.yaml`。历史读取复用 bridge 的精确归档解析。原路径必须属于该 Finalization 的 locale，同一证明内必须有对应归档引用。即使今天的文件字节相同，也必须核对归档路径、文件类型和内容。后续 re-attestation 保留原始引用，consumer 额外读取的证据仅在本次调用内使用。当前术语表、完整 Unified Review 和逐 Unit 资格仍独立重验。Closure 分开观察当前路径和历史引用，复用及返回前均检查漂移。

后续 A-only Finalization 核验已落盘的 predecessor 时，以及历史 A 读取核验零审核接续或经完整 membership 绑定的 sibling Reviewer 来源时，复用同一 scope / Snapshot 的已封存历史证明。仍独立核验原 Finalization path/SHA、接续 lineage、member mapping 与 Reviewer 来源。没有适用 checkpoint 时保留严格历史重建；已找到的 checkpoint 若损坏则拒绝。此处只证明历史事实，当前 scope、glossary 和 active validation 继续由当前资格路径判断。

已验证 original-A proof 的 materialization 只消费该 proof 明确绑定的 canonical Snapshot manifest path/SHA、结构、package membership 与完整 A-only Unit identity，不再次运行 historical Snapshot decoder。 原独立 Reviewer origin 的读取使用 Finalization QC input exact path/SHA、QC 记录绑定的 Snapshot manifest SHA、结构与 package membership、原 QC 及既有 correction reader；封存 proof 内精确绑定的 origin manifest 直接提供原 Reviewer glossary，不重新验证该 origin 的其他 Unit 或执行环境。原 A 与当前 accepted selection 的 exact identity、原机器/修订 provenance、correction inventory、finalization lineage 及当前资格仍由其各自的 gate 独立验证。未绑定 origin 的既有严格历史读取边界不放宽。此处不建立或重新验证 original-A authority，也不授予 current eligibility；调用者仍负责原 proof 的完整验证和最终引用复核。尚未验证的历史证据、当前资格与确需旧 decoder 的操作保留原严格 reader。

同一 locale/scope/Snapshot 已有合法 sealed epoch 后，re-attestation 复用其 verified
original `HistoricalFinalizationIntegrity`。current machine authority、validation identity、
glossary/full Unified Review 和 authorization identity 可以更新，persistent `Historical`
不得吸收 consumer enrichment。enriched proof/provenance 仅在 invocation 内参与 exact
import/archive/legacy verification，并在返回 assessment 前重新检查全部临时 refs；原 core
的 integrity 与今天 active validation/current eligibility 也继续独立 fail closed。

兼容此前已写入 consumer enrichment 的 immutable epochs 时，先验证每个 receipt 的
identity、full historical refs 和原 Review。只有存在唯一已 sealed core，且 fresh
`bindHistoricalInvocationProvenance(core)` 的完整结果 exact 等于每个差异 epoch 的
historical proof，才能在内存中复用该 core。严格 `DeepEqual` 保留；仅 ref 数量增加、
subset/superset、顺序变化或 unrelated ref 都不是兼容证明。没有现存 core 可证明时不
猜测剥离 refs；genuinely different A histories 仍报 `conflicting sealed original A proof`。
旧 epoch 原 bytes/identity 不改写，也不按 filename、时间或 latest 选择。后续新 epoch
只保存原 core。本次读取/currentness 修改使旧 first-real-use verification 失效，真实
reattest/Surface scope 前仍须由 Maintainer Local 核对 docs、implementation 和 direct tests。

sealed historical proof 可能同时保存当时的可变 context pointer Reference 和它指向的 immutable receipt。两者不能混为一谈：后续合法 publication 可以替换 pointer，但不能改写 checkpoint 的原 path/SHA，也不能将今日 successor 当作原 evidence。flat historical reader 复用 Catalog 的 `HistoricalContextReader`；直接读取仍必须 exact SHA，只有 representation-owned 的明确 lifecycle proof 才能提供同一 frozen SHA 的历史 context bytes。

对于 [Shell dependency re-attestation](SHELL_REPRESENTATION_REATTESTATION.md) 的 repository-relative `data/site-shell/representation-reattestations/current/<base-identity>.json`，历史 reader 验证当前 pointer 的 canonical Reference、immutable base receipt 的 identity/content-address，以及完整 `previous` lineage 的每个 receipt hash、identity、同一 base/package/source/representation、允许的 dependency delta、cycle/depth 边界。只允许将这条 lineage 中某个 exact receipt Reference 按原 canonical JSON encoding 在**内存中**编码，并要求其 bytes SHA 与 checkpoint 原 pointer SHA 完全一致；不扫描 latest、orphan 或 sibling，不恢复、复制或覆盖任何文件。整个 proof 返回前重验观察到的 bytes/mode/absence，并拒绝 pending/lock、missing、tamper 或 ambiguous lineage。

这只验证历史 context，不声明当前 head/dependency 或语言仍有效；current source、glossary、完整 Unified Review、adapter/validator 与 candidate eligibility 继续独立验证。原 Reviewer、candidate、validation、finalization 仍按原 path/SHA 验证，不能使用 context reader 替代。没有上述精确 lifecycle proof 的其他 dependency 仍要求物理文件 exact SHA；immutable receipt 缺失或历史 pointer SHA 无法从合法 lineage 精确证明时 fail closed，禁止伪造旧文件或改用 successor bytes。

historical structured closure 消费 `ReadHistoricalTranslationIntegrity` 返回的完整 proof 时，使用 `ReadHistoricalTranslationReference` 重验该 proof 内的 exact Reference。dependency graph 分别保留 frozen path/SHA 与当前 physical observation：旧 SHA 仍由 canonical historical reader 的完整 immutable lineage 证明，当前物理 bytes/mode 则按 invocation 初始观察值监控。不能把已验证的历史 pointer 再交给普通 `bind`，要求它等于当前 pointer；普通 current `bind`/`readReference` 仍严格检查 physical SHA。缓存复用和最终 verify 都重新验证历史 context，不缓存 PASS；缺失 receipt、断链、wrong SHA 或 invocation 内 physical drift 均拒绝。不改旧 proof/receipt/pointer，不产生新的语言 authority。

已消费的 Integrated Surface invocation 已有真实 Generation archive 时，原 reopen 的 exact Surface Context 中已安装的可变 locale projection 可直接消费原 archive 中的 exact RepositoryPath / BundlePath / SHA / size，绑定原 consumed receipt、initial import、locale/batch/task/attempt、原 Surface receipt、Reviewer evidence、Finalization 与 reopen 原件。不得以相同 SHA 猜 member，不扫描其他 archive，不恢复物理文件，不重建后续 Activation 或无关 TU finding。Package/source authority、HistoricalReferences、Archives、ReviewerOrigins 仍要求原件 exact SHA；缺失物理 context、错误或损坏 archive/receipt/evidence 拒绝。历史 projection bytes 不授权当前安装状态；当前 Coverage、canonical target、Closure、Surface 和 Release 继续独立校验。其他确需历史 Tour canonical projection 的 consumer 仍使用既有精确 checkpoint/Candidate/EOF 证明，正式 finding reader 与 current Surface gate 保留完整校验。

### Activation 消费已审核的 machine authorization epoch

Site Content Activation 在完整重建当前 Integrated Surface scope 并验证既有 coverage transition 后，可以对 carry 资产引用的 canonical authorization 做 machine epoch 等价比较。这是 Activation 对 Surface exact scope 比较的一项窄例外。普通 Surface currentness、record、Reviewer Bundle 和 finding 消费继续使用其原合同。

封存引用与当前引用各自验证原文件 SHA、receipt identity 和 canonical 路径。封存授权的原始独立 A 证据继续验证，当前授权继续执行完整 current eligibility、validator 和 canonical 安装检查。两个授权必须具有相同的 locale、package、scope、Snapshot、完整有序 Unit 集合、历史 A proof、source、candidate、protected input、glossary、Unified Review、canonical targets 和其余字段。仅 adapter machine authority、current validation identity 及派生的 authorization identity 可以不同。缺失、不完整、篡改、stale 或任何其他差异均停止。

Activation 只在内存中用已经证明等价的封存引用进行最终 scope 比较。其他证据、资产、runtime、route 和 coverage 校验继续严格执行。成功时沿用原 Surface receipt 及其 scope identity，Apply 仍对实际 prior coverage bytes 执行原 CAS。

`TranslationMachineAuthority` 绑定已声明的实际语言实现与 Go dependency versions，不再隐式追加 `translation_authorization.go` 或 `bridge_successor.go` 的整文件 SHA。当前 eligibility 仍完整执行 source/candidate identity、protected input、当前 validator、glossary semantic assessment、原独立 A integrity 和 invocation exit guards。已声明的 Go 语言实现使用有序 token identity（保留 literal、自动分号和声明顺序，忽略普通注释与等价排版）；含 compiler/source-sensitive directives 或 cgo 的文件保留原始 bytes。不能推断无关的 executable declaration 继续保守绑定；不增加函数调用图。已声明非 Go dependencies（包括 go.mod/go.sum）仍 exact SHA。原 type/method adapter projection 保留。

既有 current-validation reopen、selected predecessor transport、same-unit bridge 的 construction implementation 字段继续使用明确声明的完整文件 SHA；实际消费历史 bridge decoder 的构造调用显式绑定其实现，不将此 construction dependency 传给所有持久化语言资格。Language Attention 仍重验当前 policy/glossary/语言实现。所有原 receipt、archive、Generation/QC authority、current source/candidate 及 invocation artifact refs 的 exact byte 检查保持不变。普通历史 reader、注释或无关工程文件的变更不再仅因上述隐式绑定而制造 language epoch。此次身份合同收敛允许一次按现有 reattest 建立的新 epoch；不兼容伪造旧 identity，不改旧 evidence。真实执行仍须通过 current gate；active transport 若因必要的 construction identity 或当前语言 authority 变化而 stale，按既有 currentness/安全边界处理。

`quality-check reattest` 使用调用方已选好的 Catalog，不按 Snapshot 自动选包。registered package 的正式 CLI 必须保留下例的 `--content-package`：它是已有共享 dispatcher selector，由 `parseTranslationContentPackageArgs` 提取，再经 `SelectCurrentValidationReopenPackage` 选择完整 scope。子命令 `translationReattestationCommand` 因而只解析去掉该 selector 后的 `--locale`、`--snapshot-id`、`--apply`、`--canonical`；direct tests 向它传入已选包的 Catalog。native Tour 默认完整 scope 可省略 selector。后续 assessment 仍核对完整 historical/current scope、source/candidate 与当前 eligibility；错误 package、partial scope 或 stale authority 不会因选包而获准。

```sh
go run -mod=readonly ./cmd/tour-i18n quality-check reattest \
  --locale <locale> --snapshot-id <accepted-finalization> --content-package <registered-package>
# 全 compatible 后，显式建立正式 machine checkpoint；不产生新的 Reviewer A：
go run -mod=readonly ./cmd/tour-i18n quality-check reattest \
  --locale <locale> --snapshot-id <accepted-finalization> --content-package <registered-package> --apply
```

Tour 和任何已安装 canonical target 的 registered scope 可加 `--apply --canonical`：另将 installed bytes 精确绑定到 accepted A candidate 的正式 EOF 投影。这个独立 current target binding 不把 current bytes 当成自己的 A 证明；原 A refs 和 full current Review 仍必需。后续 `RequireCurrentCanonicalQualityCheck` 优先使用同一个 shared checkpoint，不再为 current target 重放旧 successor event；native promotion/recovery records 仍用于 audit/recovery，不删除、不改写。没有此 canonical binding 的 language-only checkpoint不能冒充 installation authority。TU checkpoint 不授权 Course SEO、structured assets、UI、Surface 或 Production identity。

Source successor 的 sealed predecessor canonical refs 证明原安装 identity，必须与原 accepted candidate 的正式 EOF 投影及 exact source mapping 一致。创建 source successor Snapshot 和该 Snapshot 的直接 native promotion 时，未变 Unit 的原安装仍须 exact-current。后续对 source successor 的机器证明复用独立验证原 hash、source/protected input、candidate、validation 和 Generation provenance。合法 revision/re-QC、Finalization 和 Promotion 后，`--apply --canonical` 重新绑定本轮完整 accepted A 与实际安装 bytes；旧 canonical checkpoint 可因合法更新不再 current，原 sealed 历史证据继续可信。当前安装被篡改仍由 exact-current canonical target gate 拒绝。

已经 A-only Finalization 的 source successor、完整独立复评及其 revision Snapshot，按封存历史证明核对原 manifest、predecessor、source projection 和机器 evidence，再使用现行 Catalog 逐 Unit 执行 source/candidate identity、当前 protector、validator 与 glossary eligibility 检查。原 Snapshot 的 source projection 从 immutable source history 读取。后续合法 Project Source Successor 即使改变 live manifest 内容，只要实际 Unit source 和其它当前资格仍成立，就可继续消费该历史 A。新 Snapshot 创建及未 Finalization 的 QC 准入继续核对 exact current projection。机器 authority 的实际变化仍需经既有 `reattest` 建立当前 epoch。教学注释分析的机器依赖由 `teaching_comment.go` 持有，source/corpus publication 本身不改变该分析的机器指纹。

完整独立复评在原机器候选未改变时仍产生新的 A-only Finalization。多个已验证 checkpoint 绑定相同完整 canonical targets 时，current scope consumer 选择 `finalized_at` 最新的已验证独立语言 invocation；Snapshot ID 是标识符，不能用于推导审核时间。不同 canonical target binding 的歧义仍拒绝，指定 Snapshot 的 history/current 查询继续按其 exact identity 执行。机器 proof 可继承，本轮语言评级不得继承旧 Finalization 的 A。Native promotion 对完整 machine-bound Snapshot 复用 source successor 已有的已验证候选安装 projection，同时保留 exact latest selection、A-only、receipt、precommit 和 transaction checks。

JSON 中 canonical refs 的正式字段是 `current_canonical_targets`（Go 字段 `Canonical`），不是 `canonical`。检查该数组的长度；不能因不存在的字段返回默认空数组，就判断 checkpoint 为 language-only。`--apply` 保存 language-only epoch；对同一 current state 重复请求为 immutable 幂等。`--apply --canonical` 每次 fresh 验证完整 current assessment 与 installed targets；已有 language-only epoch 不满足请求，必须保存具有不同 identity/path 的 canonical sibling，旧 epoch 原 bytes 保留。已有 exact canonical epoch 时返回该 canonical epoch，零新增 artifact。所有 sibling 的 sealed original proof 仍验证，corrupt sibling 不能被新 epoch 遮蔽。

native Tour 的 `quality-check authorization` 同样优先验证请求的 exact Snapshot 的 shared checkpoint。存在 current canonical binding 时输出其 canonical authorization；language-only checkpoint 仍 blocked。没有 shared checkpoint 时才走原 legacy promotion diagnosis，不要求已有合法 checkpoint 再通过旧 glossary-bound Snapshot discovery。

`FinalizedTranslationPackageCandidates` 是所有 registered package 的统一 current consumer；package closure、completion、Integrated Surface carry、completed-content loading 通过现有调用链复用它。QC evaluation 到达 sealed scope 时逐 TU re-attest，只继承 compatible A；affected/stale/unknown 保持 pending。registered package 首次迁移若尚无 checkpoint，也可从原完整 finalization integrity 使用同一逐 TU assessment规划 affected-only scope；不要求先建立无法全通过的 checkpoint，不写部分 authorization。原 B/C/D finding、exact revision、独立 re-QC、A-only 和原 initial batching 规则不变。未来新增 package 不扫描或恢复其他 package 的 QC history；adapter 可声明自己的 visibility 与 executable authority，未知表示绝不默认 compatible。Page adapter authority 按自身 type/method AST 与 parser dependencies绑定，无关 loader/helper 追加不改变旧 adapter contract。

### 首次 affected migration 的 Candidate Snapshot

`CreateQualityCheckCandidateSnapshot` 对原生 Tour 和注册包先按既有 latest selection 比对完整有序的 accepted candidate set；只有匹配原 finalized scope 才调用共享 historical integrity / current re-attestation。它不以 accepted candidate 默认替代当前校验：exact source/candidate、真实原 A、当前 full Unified Review 和每 Unit 当前 validation PASS 都必须成立，classification 只能是 compatible 或 affected。stale、unknown、validation failure、原 judgment 缺失/损坏均拒绝，不回退到旧 candidate。

术语表换版后，若当前完整选择与已完成的 Finalization 精确相同，使用最新匹配的原 A 和本轮 `current_reattestation`。已消费的 Surface 操作和 representation receipt 由历史证明绑定。无需让已替换的前驱重新成为 canonical，也不把旧 receipt 的包当作当前包。仍核对完整成员、当前包 authority、已安装的原生候选、最终 attempt 与冻结证据。QC 使用该 Finalization 作为语言前驱，仅 compatible 且当前校验通过的项可继承 A。affected 需要独立 QC。没有替换时不生成 `current_revision`。新 reopen、实际替换与来源变化仍须通过各自的授权和校验。

比对候选和查找 mixed baseline 时，先检查 Snapshot 的结构、身份和有序 scope，只对选中的证明执行历史 reader。进入审核、Finalization 或封存时，必要的原件、Reviewer 及 machine/provenance 仍按原合同验证。重新取得独立 A 可以替代旧质量判断的继承。仍以 reconciliation 作为 Candidate 来源的 Unit 继续要求该来源的机器证明。

旧 Snapshot 的 `validation_path`/SHA 表达原 passed attempt，不能真实表达今天的新 glossary、validator 和 semantic assessment；把新结果写回旧 validation 会改写历史，且 affected scope 不能保存为 complete authorization。因此只对新 Snapshot 添加可选 `current_reattestation`，直接嵌入既有 assessment wire format，不增加 schema version、平行 receipt 或新 QC 状态。旧 Snapshot/finalization 保持原 bytes。该字段冻结 current machine proof，允许 affected 进入独立 QC，但不是 current complete authorization，也不是 Reviewer finding/rating。当前 scope/preflight/Reviewer Bundle reader 重验该绑定和当前 assessment；历史 reader只检查其冻结结构。

此路径不调用旧 Generation-origin CURRENT glossary equality 或 global compatibility inventory。compatible Unit 可 carry 原 A；affected Unit保持 `quality_check_required`，不要求先有 replacement 或 `--glossary-stale` Generation。preflight 通过后按既有 JIT 合同只导出当前同 kind、最多60的 pending Reviewer Bundle；独立 Reviewer decision 之前不得生成 replacement。

### Current baseline 与 authorized revision delta

以上 complete-set first re-attestation 建立 current machine baseline。后续独立 QC 的 B/C/D finding 或正式 Surface reopen 可以授权 exact revision；latest complete set 此时由 unchanged baseline candidates 与 processed revision delta 组成，不再要求整套 latest candidates 等于某个 historical finalized Snapshot。

新 Snapshot 可另带 `current_revision`：绑定 predecessor manifest path/SHA、ordered exact delta、immutable finding/manifest/input/output/validation/provenance refs 和 self identity，`current_reattestation` 保留 baseline 的 sealed assessment。这是 existing Snapshot 的 additive machine proof，不修改旧 Snapshot，不增加 Generation/QC/finalization 状态机，不 mass migrate。当前 reader 重新验证完整 baseline、合法 revision authorization、当前 source/glossary/adapter/restore/validator、formal provider/model/input identity 与 exact processed bytes，再证明 baseline + delta 等于整个 Snapshot。stale/unknown、source drift、未经授权的 latest replacement、缺 finding、wrong predecessor、hash/input/provenance drift 或 machine failure 都拒绝；任意 passed batch 不构成 revision authority。

unchanged candidates 复用 current baseline eligibility，不回到 pre-checkpoint compatibility inventory。delta 只具有 machine eligibility，不能继承旧 A；successor scope 使用绑定的 predecessor，由独立 re-QC 审核 exact revised pending set。完成独立 A-only finalization 后，才建立最终 complete current authorization。分别区分 first re-attestation、baseline + authorized delta、successor independent re-QC 与 final authorization，不能用任一步替代后一步。

Candidate Snapshot 对同一 current-validation revision batch 复用既有 `prepareProcessOutputContext`：本次 invocation 只准备一次 finding-authorized response projection，逐 Unit 的 input/source/attempt/provenance、restore/candidate equality、automatic validation 仍完整执行。commit 前重新验证该 context 的全部 authority，并 fresh reselect ordered package membership，核对 source、candidate、validation、manifest/result/input、当前 glossary/full Review 与 validation 指向的实际 raw response（含 retry path）没有漂移。先前的 PASS 或已解析对象不能替代这些 disk checks；失败则清理本次 staging，不发布 Snapshot。没有跨 invocation cache，不改变 manifest bytes/schema、历史 A 或 write-once 语义，也不替代独立 re-QC。

普通 Quality Check B/C/D concentrated revision 同样沿用共享 invocation-local 边界。每次 command 新建的 registered Catalog 复用既有 Page replacement projection：每次仍读取并核对 frozen representation 的 exact bytes，只有完整 typed Catalog 与引用一致才复用纯计算结果；Shell adoption 或未知 adapter 仍走原 reader，不缓存 QC/currentness 的 PASS。若 reviewed predecessor 来自 current-validation batch，Generation Bundle 按 batch/Catalog scope 只准备一次既有 process output context，逐 Unit 仍保留自己的 rating、exact finding、candidate/validation/attempt 和 protected raw 绑定。返回前执行该 context 的完整 fresh authority reconstruction，再核对 QC lineage refs 与实际装入的 predecessor bytes；任何并发漂移均拒绝。没有跨 command cache，不改变 Bundle files inventory、aggregate identity、正式 schemas 或历史 A；current-check 始终在自己的新 invocation 中重建 canonical Bundle。

原 Generation invocation 是 provenance，不要求原 `authority/**` 与今天 docs 的 mutable equality；当前 source、glossary、formal input、predecessor candidate/finding 与机器 gate 仍严格重验。import receipt 的 Bundle/manifest/input SHA 只有配合实际原 transport bytes 才能核验。因此新 shared import 原样保存 Bundle 到既有 `data/generation-archives/<locale>/<sha>.zip`；旧已导入 batch 若未留 archive，可用 `generation-bundle archive-imported --bundle <original-imported.zip>` 对照现有 receipt 原样归档，immutable/no-overwrite，不重新 export/Generation/import/process。缺失或损坏原 Bundle/receipt 时 fail closed；禁止用今日 exporter 重建 bytes 冒充原 invocation。mixed proof 在 finalization integrity 中被 flatten/hash-bound，最终 checkpoint 的 ordinary consumers 不重放这些前置 mutable states。

Snapshot 的 archived candidate selector 同样区分原 invocation integrity 与 current eligibility：原 glossary 不同于当前 bytes 时，只有 sealed complete authorization 绑定的 exact candidate/validation/attempt、当前逐 Unit compatible assessment、完整 current Unified Review 和 unchanged formal input 才能使用 frozen-origin verifier。完整 scope 中其它 Unit 已有正式 revision 或 representation successor，不会使该 unchanged Unit 回到 current-only invocation glossary equality；latest processed selection 与 machine successor 优先级保持不变。formal input 真实变化、缺失或 stale authorization、affected/unknown 或当前 validation failure 均拒绝 carry，不改原 glossary/provenance，也不产生 Reviewer A。

普通 successor Snapshot 的 native Page 和 eligible Go Example 复用相同证明。先按实际
Catalog、来源路径、内容 SHA、可翻译注释资格和原生表示确认 Example。仅有 `example:`
前缀不能证明归属。适用范围为 source-owned native Unit 的普通 initial/glossary-stale
或 QC revision attempt 1，且无特殊 decoder/transport lineage 时，从既有 finalized Snapshot
discovery 中选择最新完整 ordered scope 的 Finalization，证明真实 A-only 历史完整性，并要求
当前 latest processed selection 与原 Unit/source/candidate/validation/attempt 完全一致、
当前 glossary 与该 Finalization 一致。复用现有 native accepted import verifier（存在正式 import 时）、frozen
input/response exact inverse、current per-Unit glossary assessment 和 active validator；必须
compatible/validation passed。存留 import 逐项验证 task、attempt、provider/model、完整
输出路径集合和所选 raw 的长度及 SHA。此操作不 stat/read/hash 原 Generation ZIP，也不因 ZIP 缺失、
存在、损坏或再次出现改变所需证明。返回及提交前重验必要历史引用、存留 import receipt、
attempt/transaction 状态、current glossary/full Review、validator authority 和最新候选。
合法旧 manual/legacy attempt 1 无 import receipt 且当前 protector 无法重现原 input 时，
同一 Snapshot selector 使用已验证的 finalized A、原 Reviewer glossary 和原 input/raw exact inverse，
不重放整个最新 candidate inventory 的 glossary compatibility chain；未变化 Unit 仍须独立
current semantic compatibility 与 active validation PASS。原 input 可由当前 protector 重现的 manual
候选保留普通严格路径；不伪造 import receipt，退出前核对 manual receipt absence。
旧 Page 若在行首额外保护了词表中同时列出大小写形式的 keep 词，允许按原始 source 与
历史 glossary 成组重建该差异。仍要求原 token 编号、完整 input、raw 还原后的 candidate
及证据字节全部一致。禁止从译文猜测缺失的 token，现行保护器与新输入合同不变。
其他 derived consumer 的完整 context exact-set 合同不变。
正式 native Promotion dry-run / apply preflight 对显式 finalized Snapshot 中的 carried A
复用同一 ordinary native reader（不另行 discovery）；当轮 fresh Reviewer A、特殊 transport
及 retry 保留原严格路径。native receipt preparation 继续绑定原 full Snapshot、QC、input/raw、
candidate/validation、old/new canonical 与 status；receipt verifier 在该事件的 archived glossary
中复用相同 exact inverse 和逐 Unit semantic delta，保持历史 representation validation，不要求
事件与今天 glossary 或完整 context inventory 相等。显式绑定旧 compatibility chain 的 event
保留原 frozen resolver 与 exact reference 合同，不使用未绑定的新 edge 替代。原 receipt exact-set/immutable references、
transaction/precommit/installed-output 校验不变；current canonical eligibility 仍独立判断。
同一 ordinary native accepted-input 选择由既有 historical invocation enrichment 与 current
eligibility reader 共享；新 Surface invocation 校验其前驱 A 时亦使用该历史证明，不因此免除
新 Surface 自身 Bundle/decoder 的完整验证。不证明原 ZIP inventory 或原 invocation CURRENT，
不创建 authority/receipt，不授权新 Generation、retry、历史编辑或新的 A。未获原 A 的新候选、
其他 representation、特殊 lineage、retry 及
需要原 invocation 的操作继续各自严格合同；必要 evidence 缺失或损坏仍拒绝。正式 Snapshot
保持完整 scope，Independent QC 仍按既有 predecessor carry 与 pending 规则处理。

## Current validation 的 affected-only reopen authority

`quality-check current-validation-reopen` 是既有 `quality-check-reopens` 的薄 authority 入口，默认只读，不创建第二套 revision/QC 生命周期。`authority_source=current-validation` 只授权 canonical validator 在 current re-attestation 中可重现的 `affected / current_validation_failed`；仅有术语语义影响且机器通过的 Unit 留给语言审核。未解决的 stale、unknown、缺失历史 A 或不完整 scope 均阻断。它不伪造 Surface/Preview finding、QC B/C/D 或 representation replacement，也不把历史 A 改成当前语言质量结论。

必须显式提供且只提供一次 `--content-package <package>`、predecessor manifest SHA，以及完整 re-attestation JSON 的 path/SHA/identity；不隐式选择 package。合法 selector 分为：

- 显式 canonical Tour-native `tour-v1`：只接受 `TranslationScope` 为空的 native default complete Catalog。保留其完整 Page + eligible Example workflow ordered scope，经 `translationAuthorizationScope()` 重新证明 package identity、scope 与当前 source authority；不伪造 registration，不将任何已有 explicit scope（包括 partial、foreign 或人为枚举的 native IDs）清空或扩大。
- registered content packages（如 Learn/Docs、Site shell 与 future packages）：继续在 Catalog 副本上通过既有 `UseTranslationPackage()` 选择完整 descriptor scope；调用者已有 explicit scope 必须 exact-match。未知 non-Tour package 拒绝。

两者都必须与 frozen assessment 的 `package` 及 predecessor Snapshot 完整 ordered exact set 一致，不与 global locale inventory 比 count。每次 preflight、未来 record 和未消费的 export check 都在同一完整 package scope 重算 `AssessCurrentTranslation`，要求 compatible/affected counts、每 Unit source/candidate、原 A lineage、glossary/full Review、adapter/policy/current validation identities 与 evidence 完全一致；拒绝已存在的冲突 candidate/export。scope 自动来自当前仍选中原候选的全部可复现机器失败，显式 UnitIDs 只能 exact-match，仍为同 kind、最多60，不能通过 route allowlist 或 subset 扩大/缩小 authority。native selector 不绕过 assessment/predecessor/package binding，不授权另一套 Tour reopen lifecycle。

### 首次升级中的混合候选

`quality-check reattest` 评估原完整 A，可能在输出完整 JSON 后因 affected、stale 或 unknown 非零退出。分别保存 stdout、stderr 和退出状态。只有完整、身份匹配且可重新计算的原评估可供检查。该输出本身不授予 current authorization。

reopen 与完整复评共用逐 Unit 选择。先验证原 Finalization、A 和完整有序成员，再对照 latest processed 和当前导出。不得回退到较旧的 passed。重复、冲突在途批次、未授权替换、缺失或损坏证据直接阻断。

- 原选择保留 source、candidate、batch、attempt 与 validation 绑定。仅 `affected` 且当前 validator 确实失败的原候选可以产生 finding。语义 affected 且机器通过的原候选不进入修复。
- 首次升级遇到原 source 已改变的 Page，须有已采纳的旧新 source 映射、稳定位置和匹配的新批次。原样保留旧行的 stale 结论。已有 installed source checkpoint 按既有 `--source-predecessor` 合同处理。
- `glossary_input_stale` 只承认从原选择发生真实 protected input 变化且精确绑定原输入的合法恢复。即使被替代的旧候选也有当前失败，已成功恢复的 Unit 不重复导出。
- 每个新选择必须通过当前 source、protected input、术语、候选 SHA、原始 response 恢复、validation 和精确导入回执及归档验证。完整复评还接受该次 reopen 的完整机器修复批次，重新核对其原 assessment、其他后继与每项 finding。普通 B/C/D 仍须使用本轮直接前驱。

有上述先行后继时，原 receipt 的 `current_validation.selected_successors` 使用已有 Snapshot revision 结构，绑定原 manifest、按原索引排列的替代行和不可变引用。无替代时省略，旧 receipt 不改写。这里的 delta 不包含语言判断。完整复评根绑定同一原评估及最终选定的全部变化，旧失败记录不能使未修复的候选获得资格。

future record 仍由明确授权的维护者调用既有 `RecordQualityCheckSurfaceReopen`，只写 `data/quality-check-reopens/<locale>/<id>.json`。additive `current_validation` 字段冻结原 re-attestation **exact bytes**、其原 path/SHA/identity、predecessor、authority dependencies、逐 Unit validation finding 和适用的 exact comment slots，并绑定完整 receipt identity。临时 evidence 只作为显式导入来源；消费后的历史 reader 检查 receipt 内冻结 bytes 与原 A/manifest/hash refs，不依赖 `/tmp` 持续存在，也不要求旧 failed candidate 重新成为 current passed。

未消费 receipt 的 current verification 同样使用 `frozen_reattestation_json`，先验证其 SHA、strict JSON 与 assessment identity/package，再完整重算当前 assessment、active validator finding 和 receipt 并 exact-match；不重读原 evidence path。首次 inspection/record 仍必须从显式 regular、non-symlink 文件按 SHA 导入。删除原临时文件不影响 recorded authority；冻结 evidence 损坏、历史 lineage 或当前 source/candidate/affected set/finding/implementation authority 漂移仍 fail closed。

既有 exporter 继续使用 `--surface-reopen-id`，并显式提供一次 `--content-package`。`retranslation export` 的 shared CLI dispatcher 复用上述 complete selector：native `tour-v1` 无需 registration，registered package 继续 exact descriptor 路径；禁止清空 explicit partial/different scope。此 flag 由 shared parser 提取，不归 export options parser，也不能按 flag 名推断 registry membership。recorded receipt 仍由原 current reader 全量验证，wrong package/reopen/predecessor 或不匹配的剩余失败集合或顺序 继续拒绝。

exporter 保留历史 `previous_rating=A` 与 `revision_feedback_source=current_validation`，逐 Unit 携带自己的 machine finding；这不是新的 Reviewer A。只在该 authority 分支用 original-A evaluation 读取 predecessor，新 candidate 始终执行 active canonical validation，之后仍须 independent re-QC/A-only。preflight 不 record、不 export、不创建 authorization、Snapshot 或任何语言结果。

## 真实 integration proof 与停止条件

`zh-CN / learn-docs-v1 / learn-docs-v1-qc-010` 的只读 proof 完整检查49 Units：current machine validation 49/49 PASS、compatible36、affected13、stale0、unknown0。原 global inventory 缺 adapted scope 的 glossary mismatch 不再参与该 current assessment；13个 semantic affected 不能建立 complete authorization，不能让 Preview/Production 因此通过。机械输出不替代 Reviewer finding或产生 replacement；返回协调角色按 exact scope 进入既有语言闭环。本次不修改 glossary、candidate、Snapshot、QC、Surface 或 completion，不自动执行 revision。


### 同 Unit bridge 的 command-local reconstruction

bridge-backed export、Bundle current-check、result-pack/import 与 process/retry 共用已有 registered Catalog 的 invocation-local projection context。每次 command 都新建 context；只有 immutable Page adapter 与完整 typed Catalog 输入相同，才复用一次 canonical bridge reconstruction 派生的私有 response adapters。没有跨 invocation/global/persistent cache，不缓存 currentness 或 PASS。

每次消费仍重新读取 receipt、全部 current/frozen dependencies 并核对 SHA，验证完整 registered package ordered scope 与 source bytes、当前 glossary/full Unified Review 选择，以及当前 adapter/validator identity；返回前再次检查，任何 drift 均 fail closed。完整 canonical rebuild 已证明的 per-Unit QC rating/finding、Snapshot/candidate/validation/attempt、原 import/raw/transport 与 exact restore 可以由同 invocation 的调用方共同消费，不重复扫描同一 historical lineage；消费时仍重读原始文件并对照 exact binding。普通非 bridge QC/current-validation/Surface/initial 路径保留原读法。

历史 bridge receipt 与原 transport 实现的 SHA 不因性能优化重写；provider-neutral Bundle files、aggregate identity、raw/template mapping 与 serialized semantics 保持不变。已有 passed candidates 与 successor QC 的 frozen-history reader 仍按既有 immutable-history/current-eligibility 边界执行，不把 generation currentness 的完整重建错误地重放为历史 A 判断。

bridge binding 的 `CurrentAuthority` 是创建时冻结的 adapter/validator provenance，必须是合法 SHA 并由 immutable receipt/ref 绑定，但不是永久要求与今天 authority byte-equal。frozen historical current-validation predecessor reconstruction 仍验证完整 typed semantic equivalence、source/input、transport、raw/candidate exact restore 与 provenance；Snapshot/current re-attestation 独立执行今天的 source/glossary/authority/active validation。新 bridge construction、revision export、Generation Bundle current-check、result-pack/import/process 的 active reader 仍 fresh 重建并严格比较今天 authority；历史 decoder 成功不能让未消费的 stale bridge 获得 CURRENT。

### Bridge revision 之后的普通 QC 连续性

bridge-backed candidate 经独立 QC 成为下一轮 predecessor 后，普通 B/C/D revision 沿该 Snapshot 选定的 batch/attempt 读取历史 response representation。原 bridge 只解释历史 raw bytes，不再授权新的语言修改；新 revision 的 rating、逐 Unit finding 与 exact scope 仍唯一来自新 Snapshot 的 QC。same Unit/source/formal input 的连续链无需再次 record bridge，也不向新 manifest 补写旧 bridge finding 或引用。replacement/machine reconciliation 与 restricted current-validation revision 继续使用各自的既有 reader，不自动取得普通 prose 编辑能力。

共享 resolver 重新验证选定 candidate、validation、manifest/result/input、原 import/archive 与 final raw 的 identity，使用原 bridge 的 source-owned decoder 证明 raw 精确恢复 reviewed candidate。后续 revision 直接编辑这个 passed raw；禁止重保护 candidate、猜 token mapping 或返回原 bridge 的初始 template。Bundle 的内部 `formal/representation-lineage/<unit-id>.json` 冻结原 receipt 与 exact dependency refs，属于 transport proof，不是新的 Unit、QC authority 或 lifecycle receipt。current-check、import、process、retry、Snapshot 和 current re-attestation 使用相同解释；retry 保留同一 historical decoder、protected baseline 与本轮 QC finding。

历史 decoder 与新 bridge authorization 在既有 command-local resolver 中使用不同复用域。每次仍 fresh 验证历史 receipt/frozen dependencies、所选 attempt 的 provenance 与 raw/candidate equality；只有纯 adapter reconstruction 在同 invocation 复用。新 revision 仍完整执行当前 source/input、package scope、glossary/full Review、validator 和 finding/currentness gates，输出或 commit 前重新核对依赖。历史 A 绑定实际 imported lineage proof 与 frozen history，不重放今天的 glossary/command policy；历史 representation proof 不授予当前 eligibility。缺失链、错误 receipt/ref、tamper、source/input delta 或任何 restore 差异均 fail closed。

历史 representation lineage 中的 `locales/<locale>/glossary.yaml` + frozen SHA 仅在 historical read domain 按既有 `readArchivedGlossary` 解析为 `data/glossary-history/<locale>/<frozen-sha>.yaml`，并重新校验 exact bytes。原 receipt、imported lineage path/SHA 与 transport bytes 不变；展平 historical proof 绑定实际 immutable archive ref，不能继续把 current path 当作旧 SHA oracle。archive 的 locale、文件名、SHA、路径安全必须一致；缺失、tamper、非法 scope 或 symlink 均拒绝，不扫描其他同 SHA 文件。除上文明确的 checkpoint historical context proof 外，其他 dependency 保留原 path/exact SHA 检查。current authorization、新 Generation 与完整 Unified Review 仍读取今天 current glossary，不使用此历史解析。

## 未选中 Revision 分支的终止

A-only Finalization 确定选中的候选及其独立 Reviewer 证据。维护者可以另行终止一个完整、未选中的普通 QC Revision batch。终止记录绑定原 batch 全部目录、路径、文件字节及锚定的 Finalization，不改变原 manifest、结果、候选或其他历史证据。Batch 序号留作身份和分配检查。它不决定是否已终止。

命令复用既有历史 Finalization integrity（有 sealed proof 时走既有 reader）。签发要求 batch 每个 Unit 的普通 QC B/C/D export 与该 Finalization 的严格 predecessor lineage、原 finding、protected input 和适用的 frozen bridge 一致。该 A-only Finalization 必须为每个分支 Unit 覆盖 exact Unit 的同 kind、同 canonical source path、同 source SHA 候选。content-addressed Unit 更换 representation ID 时，要求唯一的同 kind、同 path、同 source SHA 候选，只用于确认完整覆盖。Anchor、其 lineage 或其他已落盘 Finalization 选中过此 batch、普通 QC provenance 缺失、导出尚有不完整处理文件、存在未提交 Import 或未 Process 的 Retry output、证据不可验证，均拒绝签发。可签发状态只有 export-only 或完整 processed batch，含已处理的 restore/validation failure。维护者的明确决定覆盖整批。

读到终止记录后，Export、Generation Bundle/Retry Handoff、Import、Process/Retry/Revalidate、当前候选选择和新 Finalization 都使用同一状态。读取只检查 exact batch inventory、记录身份和 hash-bound Finalization/Snapshot；无需重跑已终止分支的 predecessor QC、历史 bridge 或 protector。自动 Process 跳过已终止批次。Integrated Surface Export 保留 exact Reopen 检查、已选 lineage 的原证据检查和同一 predecessor/Reopen 的消费限制。活跃的重叠分支继续拒绝；已经消费的事件不会因终止而重新获准导出。历史 A reader 仍可读取原证据。

已 export 的 Integrated Surface finding 因原独立 Reviewer 误判被撤回时，使用[精确撤回与一次性 successor 合同](INTEGRATED_SURFACE_REVIEW.md#已消费-surface-finding-的精确撤回)。它复用同一终止 namespace 与 reader。

### `retranslation terminate` 命令合同

```sh
go run -mod=readonly ./cmd/tour-i18n retranslation terminate \
  --locale <locale> --content-package <registered-package> \
  --batch-id <batch-id> --snapshot-id <finalization-snapshot-id>
```

默认只读检查。维护者确认要终止该整批时，在相同命令加 `--record`。两种模式都要求 `--locale`、`--batch-id`、`--snapshot-id`，registered package 还必须显式传入 `--content-package`。native Tour 使用默认 scope。输入是 stable ID，没有输入路径或位置参数。绝对或仓库相对的 JSON 路径、`--apply` 和 Unit 子集均不接受。

stdout 为单个 JSON 对象。`termination` 包含 `schema_version=1`、`locale`、`batch_id`、`snapshot_id`、`content_package`、`finalization_sha256`、`inventory_sha256`、`unit_count`。`recorded=true` 表示本次首次签发。`recorded=false` 表示只读检查或已存在相同且可验证的终止结果。

`--record` 首次成功只原子新增 `data/retranslation-terminations/<locale>/<batch-id>.json`。既有 batch namespace lock 让签发与 Export、Import、Process、Retry、Revalidate 和新 Finalization publication 串行。首次签发复核 Finalization 引用及整批 inventory，目的文件须缺席，发布使用 no-overwrite。相同 locale/batch/snapshot/package 的已有记录只有在其锚点与整批字节仍一致时才返回 no-op。既有记录不匹配、证据漂移或锁被占用时停止，保留记录及原证据。发布/输出异常后先用相同 ID 只读核对文件及证据，确认状态前不重跑或继续 Export。成功且本轮所有重叠分支都已明确终止后，回原 Reopen 的既有 exact Revision Export gate。
