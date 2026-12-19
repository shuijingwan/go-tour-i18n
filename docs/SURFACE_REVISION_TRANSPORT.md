# Surface revision transport capability

本合同只处理 TranslationUnit Page 的 `surface_review` revision transport，不提供语言判断、QC A、replacement、closure 或 Surface PASS。`CURRENT_INPUTS` 证明 exact inputs/current authority；`REVISION_TRANSPORT_CAPABLE` 另外证明 persisted finding 已由显式 machine region request 绑定到可执行的编辑表示。前者不能推出后者。默认编辑模式没有 capability authority 时 Generation Bundle export/current-check fail closed；下述显式 fresh source 模式使用不同的现有 Bundle task，不能冒充编辑 capability。

## Unconsumed Surface batch 的 fresh current Generation

已存在且完全 unconsumed 的 Integrated Surface revision batch，或由 native Tour（`--content-package tour-v1`）正式 Markdown Surface reopen 授权的 revision batch，可显式选择
`generation-bundle export --fresh-surface-generation --content-package <package>`。
该 flag 不能与 `--unit-id`、approved selection 或 whitespace repair 合用；不能省略
package selector、传 false 或重复。现有 batch 不重导、不改 manifest、不换 ID。
任何 generation-imports、raw-responses、candidates、validation、result 或 retries
已存在均拒绝首次 admission，包括空目录；import pending 也拒绝。

此模式沿用 schema v1 的 `task_kind`，值为
`translation-unit-surface-fresh-generation`，在 manifest、context、result receipt
和 imported archive 中永久绑定。无新 schema、receipt family 或 partial package authorization。
必须重新验证完整 current package、Integrated Surface current owner/receipt、frozen
predecessor package membership/A audit（native Tour 则沿用 legacy reopen reader 的完整 current finalized predecessor 与原 Markdown path/SHA 验证，不伪造 registered owner；拒绝 preview/replacement、foreign/partial scope）、exact reopen/finding/Unit set、current Unit/source
identity、physical source、冻结 protected source input、Unified Review、glossary 及
protector/validator authority。不能因无关 sibling 的旧 representation 不再 current，
要求整个旧 package 重新成为 current。

Bundle 提供 `formal/inputs`、current glossary、`formal/current-source-authority` 与
`formal/surface-authority` audit references；不提供历史 candidate、protected candidate、
raw response 或 Surface projection 作为编辑基线。生成者必须从 source 生成完整 exact
scope，关闭所有授权 finding。旧 A 不 carry；输出仍需 import → process/restore →
current validation → successor Candidate Snapshot → independent re-QC，不能授予
package publication/closure。后续机器 retry 仅沿用已封存 source-only invocation，
普通 `--unit-id` retry 不需要且不得重新指定 fresh flag。

### 已 Process 的普通 Fresh Surface candidate reader

普通 successor Snapshot 对完整 passed attempt-1 Fresh Surface batch 使用既有
`freshSurfaceSemanticInputs`，与原 import receipt/archive、真实 manifest、完整
source/glossary/protected input、exact reopen/finding 和 frozen authority references 一起验证。
原 archive 的 `formal/current-source-authority` 成员仍必须是合法 SHA、进入原 inventory
与 identity；它描述原 invocation，不要求永久等于今天的 implementation fingerprint。
当前 result/validation identity、raw-to-candidate exact restore 和 active validator 独立校验；
Snapshot 返回及提交前重验必要引用、processed result/validation bytes、当前机器 authority
与 semantic inputs。普通已 Process candidate reader 及其 Snapshot revision provenance
读取沿用同一边界，不创建 receipt，不授予 A。未消费 Bundle、Generation current-check、
Import、首次 Process 和实际 Retry 继续完整 invocation currentness；不扩大其它 attempt
或特殊 representation 的 admission。独立 re-QC、A-only 与 publication gates 不变。
native Promotion receipt 的历史事件重验中，已通过完整 attempt-1 Process 的 native Fresh
Surface invocation 使用原 finalized A 的 historical integrity（含原完整 scope、exact
reopen/finding、manifest、candidate/validation 与 immutable references），不要求其 predecessor
的旧 canonical installation 永久 current。当前 source/glossary/protected input、import archive、
raw restore 及 receipt 的原事件验证保持不变。新 admission、未消费及非历史 event reader
继续原 current predecessor gate。

### 已消费 Fresh Surface Bundle 的 Candidate Snapshot authority

`generation-bundle reattest-consumed-fresh-surface` 只处理
`zh-CN / learn-docs-v1 / chatgpt-zh-CN-079`。输入是既有已消费的 Fresh Surface
ZIP identity。命令通过 SHA 定位仓库内的 canonical archive，不接受 ZIP 路径或
外部文件。完整 51 Page owner 来自注册 package。11 个 Unit 从 batch manifest
和原 reopen 的 exact set 推导。禁止 Unit subset、force、替代 package 及重复 flag。

| Contract | 行为 |
|---|---|
| 输入 | 必填 `--locale`、`--content-package`、`--batch-id`、`--initial-bundle-sha256`。只有 record 模式接受 `--record`、`--dependency-sha256`、`--prior-sha256 absent`。 |
| Plan | 默认只读。stdout 为 JSON，包括 `operation=plan`、`classification=A`、`initial_bundle_sha256`、`dependency_sha256`、`prior_sha256`、预期 receipt path/SHA、scope counts、`recorded=false`、`mutation=none`。已存在且 exact 的 receipt 返回其 SHA 作为 prior。 |
| Record | 必须再次证明相同的完整依赖，以 plan 的 `dependency_sha256` 作 CAS，并证明目标 absent。以单文件原子不覆盖方式新增 `data/consumed-fresh-surface-authorities/zh-CN/<initial-bundle-sha256>.json`。stdout 字段同 Plan，成功为 `operation=record`、`recorded=true`、`mutation=known`。重复 record 拒绝。 |
| 历史完整性 | 按原始 Bundle SHA 验证已归档的 Page authority，并核对 Integrated Surface receipt、reopen、qc028 finalization、6 个 Reviewer origin manifests、38 个不可变 archive、完整 import/attempt provenance、逐 Unit protected source、raw output、candidate 和 validation。返回前重验制品 SHA 和 attempt inventory。旧 receipt 中的实现 SHA 与 Git commit/blob 保留为历史出处。 |
| 当前 Eligibility | 类别 A 要求完整的 registered package、当前 source、glossary、精确 reopen 授权与逐 Unit active validator PASS。合法 receipt 只授权普通 Candidate Snapshot eligibility，并以 path/SHA 进入 Snapshot 的 `consumed_fresh_surface_authority`。原始 QC 和 Surface provenance 保留，12 个替换候选仍需 Independent QC。 |
| Stop | Plan 成功停在 readonly proof，等待维护者另行授权 record。record 成功停在 Candidate Snapshot Preflight 前。任何失败停止。当报告 `mutation=unknown` 时保全目标和现场，人工核查路径及 SHA，禁止盲重跑或覆盖。 |

Plan、Record 和首次 Snapshot admission 均检查历史完整性及当前 Eligibility。已有 receipt 按原制品依赖比较，保持它的原始 SHA。读取已绑定该 receipt 的历史 Snapshot 时，按原 SHA 核对 receipt、完整 membership、attempt inventory、archive、原始输入、candidate、validation 和 Reviewer evidence。当前 QC 读取另外用 active validator 校验受该 receipt 覆盖的当前候选。单独绑定的语义输入与 decoder evidence 继续按原 SHA 核对。

后续 Candidate Snapshot 中仍直接选中的历史候选继续绑定原 receipt。普通 QC 替换以自身 Generation invocation 冻结的 predecessor Snapshot 为准。创建前及当前 QC 读取时核对其有效 B/C/D finding、精确候选身份及当前 import、archive 和最终 attempt。通过现有 QC lineage 继承的 finding 同样适用。首次 reviewed Snapshot 只用于证明原 receipt 的历史 admission。历史候选全部替换后，新 Candidate Snapshot 沿用普通合同。当前 source、protected input、glossary、validator 和独立 QC gate 继续适用；未消费 Bundle 的 canonical current-check 保持不变。

### 已 process 的 fresh Surface Unit：显式 source-only retry

对同一 imported `translation-unit-surface-fresh-generation` batch，若 exact Unit
已 restore 成功而当前状态为 `validation_failed`，维护者已确认普通编辑/representation
transport 无法合法表达修复时，可显式选择 `generation-bundle export --fresh-surface-retry`。
仍必填 `--content-package`、`--locale`、`--batch-id`、唯一 `--unit-id` 和 `--output`；
可用 `--current-check`，禁止与 fresh initial、approved selection、whitespace repair
合用，重复/false flag 拒绝。passed、restore_failed、未导入或非 fresh Surface batch
均拒绝；不根据 error 字符串自动 fallback，不将该模式扩展到其它 retry。
普通或现有 whitespace transport preparation 若成功，拒绝 fresh mode，继续该更小路径；
probe 的 error 本身不授予 authority，仍独立完成下述全部 integrity/currentness 证明。

它复用 `translation-unit-retry`、下一连续 attempt、单 Unit ExpectedOutputs、既有
receipt/archive、no-overwrite import 与 retry process。普通编辑 retry 与 source-only
retry 的 task/attempt/original batch metadata 相同，无法据此区分语义；因此只在现有
`generation-context.json` 增加 `fresh_surface_retry=true`，由 Files/input identity、
canonical CURRENT、Result/import archive 永久绑定本次 invocation。无新 schema
family、persistent authority 或 batch 字段；default/旧 Bundle 不出现该字段。

重新验证 complete current registered package、原 fresh import/完整 archive、current
source/input/glossary/Unified Review、protector/validator authority、sealed Surface
reopen/finding exact set。当前 validation/result 必须 exact/canonical；previous raw
须有 exact imported provenance，能用相同 current source protector byte-exact restore
当前 failed candidate，且 active validation 确实仍失败。缺失/损坏 evidence、source 或
machine authority drift、attempt gap、已有 next output/receipt 均 fail closed。

Generation 只从 `formal/inputs` 与 current glossary 完整生成该 Unit，保留原 Surface
finding closure 语义；不提供 `formal/retry/predecessor-response` 编辑基线。
`formal/retry/fresh-evidence` 冻结 failed candidate 与 initial/previous import，仅为
audit，不能作为编辑模板/target token mapping。旧 raw/import 不改写；retry process
沿原合同归档 previous validation、更新 current candidate/result，旧 failed candidate
的 exact bytes 保存在已导入的 retry Bundle archive 中。新输出仍须 restore、active
validation 与 Independent re-QC；无 A carry 或 partial package publication authority。

已导入 initial source-only invocation 的完整性与今天的 source eligibility 分别验证：
旧 archive/receipt/input/reopen/原 machine semantic identity 保持 exact；当前完整
package、source/protected input、glossary/Review、adapter/validator identity 独立重算。
过去的 transport implementation/docs bytes 不重写，也不因 transport 合同演进就要求
N 次完整 canonical initial ZIP export。原 ZIP 的公开 CURRENT 合同仍 byte-exact，
不会把已 stale 的旧 ZIP 宣称为新的 Generation Bundle。process 的一次 context 与
最终 fresh dependency guard 共享确定性构造，无 persistent cache 或旧 PASS 复用。

export 只 write-once 发布外部 ZIP，repository mutation=none；stdout 沿用 retry
summary，context 明确 source-only。已有 output 不覆盖，失败停止。该修改需要新的
first-real-use gate；工程测试不授权真实 export/import/retry/process。

`--current-check` 可与本模式合用，继续重构 canonical ZIP 并 byte-exact compare；
消费后只允许按 exact imported receipt/archive 验证原 invocation，不允许再次 fresh
export。repository mutation=none；仅 write-once 发布指定外部 ZIP，无 record/apply。
失败即停止，无自动 historical recovery、替代 batch 或 authority JSON。

本 additive mode 的 CLI 仍必填 `--locale`、`--batch-id`、`--output`，可追加
`--current-check`。batch-id 是已存在 manifest 的 ID，不是路径；output 是外部 ZIP
绝对路径或相对当前目录的路径，parent 必须存在，目标必须不存在，拒绝覆盖/symlink。
成功 stdout 沿用 `Generation bundle exported:` 和可选 `Generation bundle: CURRENT`
summary，task 显示 source-only TaskKind；不输出/记录新的 authority。成功后只交给
Generation，尚不 import/process/QC。PRIOR/CAS=none；entry/exit/current-check
重新证明 exact inputs，import 使用 existing no-overwrite receipt/archive。失败保留
batch 与已有 ZIP，先检查 mutation，禁止盲重放或覆盖。

## 分域与 source-owned regions

FAILED Integrated Surface receipt、独立 Reviewer/evidence、exact candidate artifacts 与 shared reopen 继续决定语言 finding/Unit/predecessor 授权。historical decoder 只重建旧 raw；QC-only `representation-bridge` 与 current-validation-only comment transport 的权限保持独立。Surface capability builder 复用这些已验证的 source-owned mappings，**不复用它们的语言 finding authority**。

machine discovery 只提供以下坐标，不从 finding prose 推断语义：

- source parser 已拥有的非 teaching-comment ordinary Page slot；坐标由 canonical Unit/source SHA、slot index 和 kind 确定。技术 atoms、HTML/Markdown/link structure、soft-wrap boundaries 保持原 mapping。
- 同一个普通 Page slot 的 `exact-prose` 坐标启用受限 codec，只打开选中 slot 的 prose gaps。需要保持其它正文逐字节不变的请求使用 `exact-prose`。现有 `ordinary-prose` 请求继续支持原普通表示。
- `teaching-comment` 只打开 source-selected 教学注释的正文，沿用 `CommentRevisionBodies` 的块坐标和注释位置。已有正式 slot 时从已验证 ordinary raw 复用原 protected token correspondence。slot 比提取的正文多出 literal edge whitespace 时，只有去掉边缘空白后的 protected slot 能精确恢复正文才打开；这些空白仍由原 ordinary slot 原样恢复。protected whitespace atom、内部空白和无法证明的边缘映射均不参与裁剪。注释位于 opaque code block 时按原块坐标和唯一原始 atom 映射，缺少证明或同名绑定有歧义时不暴露。
- `natural-language-atom` 只打开明确匹配源文自然语言结构、且能与 reviewed baseline 精确对应的 occurrence。注释正文 region 不隐式释放 atom。同一拼写的代码声明、真正的注释标识符引用、其他重复处保持保护。可见命令行窗口名称的证明限于普通 HTML prose 中已绑定的完整名称，不开放按钮、命令、属性或其它段落。
- 已被 source parser 识别为独立 inline-code atom 中的 API 描述词：严格形如 `identity method`、`identity function` 或 `package-identity package`。identity 必须有 Go 标准命名空间，或该 atom 所在的已绑定 source link 的 API fragment；package 必须为标准 Go package。只打开尾部自然语言描述词，identity、空格前缀、code delimiter、link destination/绑定不变。不能打开代码块、literal、directive、任意 opaque atom 或未经 namespace/binding 证明的单词。

首版实现限于提供该 source-coordinate interface 的 registered Page adapters；其它 kind/adapter 没有此 machine proof 就失败，不自动套用 Page 或 current-validation 规则。discovery 的 source/target preview 只来自已验证 token/slot correspondence，供准备显式 request 对照，不能把 preview lexical search 当作 exporter 的 scope inference。

维护者提供显式 request，将每个 persisted finding SHA 映射到 discovery 提供的非空、无重复 region ID exact-set。request 是 representation scope 提案，不是 Reviewer translation。机器逐项核对 source ownership、Unit/predecessor/reopen/finding identity 和完整 raw→candidate proof；它不声称理解自然语言 predicate 或替代 Reviewer 对修订内容/完整性的判断。region mapping 不明确时停止，由工程准备明确提案，不能由 exporter 猜测或静默打开全部 Page。

沿用 `ordinary-prose` 且原 ordinary representation 已能表达请求时保持原 raw/decoder 和 `kind=ordinary`。请求 `exact-prose`、注释正文或词位时使用既有 `surface-source-region-projection`，其它正文、注释及可执行代码保持 opaque。restricted current-validation predecessor 继续从原 import/archive 的普通 ancestor、精确 comment mapping 和 passed raw 组合 ordinary source mapping。已有 inherited bridge 只提供 old response decoder。 已通过普通 QC current source-owned editor 的候选由其实际 selected Generation archive 及 source mapping 提供后续 response inverse。合法 WS1 只在选中该 attempt 时消费既有 deletion proof。新 Surface region 仍独立按 source owner 与本轮 finding 选择。已封存但无 child correspondence 的 approved parent 继续作为完整 opaque payload，其余能够证明的普通区域仍可独立修订。

Snapshot 精确选择的 passed WS1 retry 也可作为 historical predecessor：先由既有 exact imported-attempt reader 验证 attempt/import/archive/codec、source/input、raw 和 validation history，并证明 WS1 raw 逐字节恢复 reviewed candidate。再复用 source-owned `BridgeWhitespaceRevision` primitive，构造同一 candidate 的私有 ordinary-capable origin；不建立或推断 QC bridge，不消费旧 QC B/C/D 作为本轮语言授权。WS1 自身仍永久 deletion-only，旧 raw/codec 不改写；只有当前 Surface reopen/finding 与 explicit region request 决定本轮编辑范围，未选 region、technical/code/link/directive/literal 继续 opaque。discovery 仍仅列 available coordinates、`editable=[]`，不 record、不授予 capability。普通/manual non-WS1 retry 保留原 reader 行为，不能仅因 attempt>1 或 token 外观取得 WS1 authority；缺失/损坏的正式 WS1 evidence 不 fallback。current proof 绑定 shared construction、source adapter 的 implementation dependencies 与完整 immutable invocation refs，返回前 fresh 重读。此 acceptance/currentness 修改后的首次真实 discovery 须重新执行 first-real-use contract gate。

已封存的 Surface response 通过共享 `BridgeSurfaceRevision` 组合后续 ordinary QC 和新 Surface 使用的 response。已有正式 teaching slot 的修订按封存 part 与 native slot token 的对应关系回填，保留边缘空白、技术 token 和 token 所属 slot。已修订的自然语言 atom 在 ordinary response 中作为固定 opaque 值，后续语法校验沿用 canonical source 中该位置的原 binding。opaque 区域里的已审核注释复用 restricted composition 的 private scaffold，只替换 canonical source 选中、仍完全位于 opaque 区间的正文坐标。其余内容与 source-owned slots 按原映射恢复。后续 discovery 从 canonical source 确定可用坐标，再与 private scaffold 和已验 candidate 绑定。任何新 Surface 编辑均由其自己的 finding 和显式 region request 授权。

封存 raw 与组合后的 ordinary template 必须分别逐字节恢复 reviewed candidate，沿用原有 single-LF framing。封存 codec 的原 template 也独立验证 ordinary ancestor inverse。整个组合只派生 response representation，沿用现有 codec schema、正式 Unit、protected input、旧 Surface 证据和 QC authority。WS1 的 `whitespace_teaching` 仍绑定 canonical source 坐标与原 article release，私有 scaffold 导致位移时按同一 source slot 映射到恢复坐标。已应用的 WS1 deletion 和原 teaching 检查随普通 decoder 保留。旧 codec 无该字段时沿用原非 WS1 路径。machine reconciliation predecessor 继续消费经共享 evidence reader 验证的 receipt-bound `current_raw` 和 current protected input，并重验全部 machine references 与 exact candidate inverse。

需要新投影时，codec 从已验证 raw 的既有 source token/slot correspondence 组合；不调用 Protect(candidate)，不 reverse-protect restored candidate，不猜 translated token occurrence。普通 prose 按已有 token 边界分段；inline descriptor 只分解 source-owned atom 的已证明 descriptor payload。所有其它字节通过 opaque tokens 恢复。新增 token、跨 segment、外部文字、markup/code injection、scope superset 或 descriptor identity 改动均失败。

这是 **revision-only** response codec：canonical source、Page parser 输出、formal Unit ID、saved protected English input 和 batch manifest 均不变，codec 不安装为 canonical source。restore 后仍执行 active canonical validator、glossary/Review、独立 QC。若需要改变 canonical parser/protected input、formal Unit identity、技术身份或不支持的结构，则此 contract 拒绝，走现有 replacement/reconciliation successor。

## 正式 CLI contract

`quality-check surface-transport` 消费 locale、已经存在的 Surface revision batch ID，以及可选的 explicit region request；**batch ID 不是 manifest 文件路径**。package、predecessor 和 reopen 从该 batch 读取，不能另指定或猜 latest。与共享 CLI 一样，显式 `--content-package` 不能指定 partial/wrong package。

三种互斥操作：

1. `--discover`：readonly source coordinate discovery；stdout 为 plan，`revision_transport_capable=false`。发现坐标不是 capability PASS，不可据此 handoff。
2. `--input <request.json>`：readonly capability preflight；request 路径可为绝对路径或相对当前目录的普通文件，拒绝 symlink/非法 JSON。输出 `current_inputs=true`、`revision_transport_capable=true` 才是 preflight PASS；无法证明即 nonzero。
3. `--input <request.json> --record`：重建两次相同 exact proof，fresh recheck 后 write-once 发布 `data/surface-revision-transports/<locale>/<reopen-id>.json`。必须是未产生 outputs/import/process/retry 的 batch；重复 ID（即使相同 bytes）拒绝。不能覆盖 batch、旧 reopen 或任何原 evidence。

request schema 是 `go-learning/surface-revision-transport/v1`：`locale`、`batch_id`、`manifest_sha256`、ordered `units[]`；每项含 `unit_id`、`finding_sha256`、非空 `regions[]`。按 manifest 完整 ordered Unit set，不能 partial、superset、跨 predecessor 或 mixed kind。discovery authority 中的 request metadata 和每项 binding 的 finding SHA 可用于准备 request；**选择 region 是显式工程/维护者 scope decision，discovery 不自动授权它**。

新坐标复用原 request、receipt 和私有 Page codec；新增的注释 mapping 只随已有 projection 保存。preflight 必须恢复 reviewed baseline 的全部字节。输出仍用原 exact token set，先还原普通响应，再按相同 parser-owned 坐标核对并替换仅选中的注释 payload，最后沿用当前 canonical validator。篡改、越界、重复或伪造坐标均拒绝。现有无注释 mapping 的 archive 仍由原 decoder 行为读取。此变更影响 capability eligibility，首次实际 record 前按 [Formal Command Contract v3](WORKFLOW_HANDOFF.md#formal-command-contract-v3) 核对 CLI、实现和直接合同测试。

receipt 保存 request、exact reopen SHA、Snapshot candidate/validation/attempt、passed raw path/SHA、current adapter authority、private projection/codec、完整 current dependencies、frozen historical dependencies 与 identity。record 是新 immutable authority mutation，不是 language result。新/修改 formal CLI first-real-use gate 通过前禁止交接真实 `--record` 命令。

## Bundle 与 response consumers

新 Surface Bundle export 必须读取 exact reopen 对应的 capability receipt，并独立重建完整 proof；与 stored bytes 不同即 stale/tampered。不能 carry export PASS，current-check 重新执行同一 builder。Bundle 将 capability receipt 和每 Unit projection 放入 `formal/surface-transport-authority/`、`formal/surface-transport/`，进入 Files inventory/hash、aggregate identity；`formal/protected-candidates` 为可执行 baseline，`formal/historical-protected-candidates` 原样保留 passed raw，`formal/candidates` 保留 reviewed restored candidate。`generation-context.json` 分别给出 `current_inputs` 与 `revision_transport_capable`。

当前 entry 验证已记录的 exact reviewed Surface scope/artifact 与 reopen immutable integrity，另以 shared predecessor selector 与下述 current eligibility gate 证明今天的 exact TU eligibility；current registered owner/membership 仍完整保留，不能用 49 predecessor 降低 51 current owner。它不重放旧 Site-wide lifecycle，也不把 49-A proof 宣称为整个 51-Page package 或 Surface PASS。source、saved/current protected input、glossary/full Review、active machine authority 均重验；readonly registration guard 跨 projection construction 保持，观察 current heads、目录新增和依赖变化，current Review selection 与全部 references 在返回前重读。Bundle serialization 后再次独立构造 capability proof。callback、目录存在或过去 CURRENT 不授权 capability。新 receipt 不赋予其它 Unit、structured finding、QC/Preview/current-validation 权限。

已封存的 Integrated Surface reopen 只对其 exact affected Units 检查 current predecessor eligibility：复用完整 historical A integrity，并逐 Unit 用 shared `assessCurrentTranslationUnit` 验证 accepted candidate 在当前 source/glossary/validator 下为 compatible 且 validation PASS；current authority、冻结 Generation input 与完整 current owner 仍独立核对。未选中 Unit 的合法 representation successor 不要求旧 predecessor 整包重新取得 current authorization。此检查仅授权本轮 Surface Generation transport，不创建 partial `CurrentTranslationAuthorization`，不把旧 Snapshot 标成 Ready，也不授予 package closure、activation 或 Production 资格；最终完整 successor Snapshot、Independent QC、A-only finalization 与 publication gates 不变。legacy Surface 输入继续原 whole-package current authorization gate。

Surface revision input builder 消费 reopen 已证明的 original A；同一次 invocation 的 exact Reopen/历史 A proof 与 scoped evaluation 只构造一次，Transport 将已验证的 proof 直接传入该 builder。返回前 fresh 重读原 Reopen、撤回授权、Surface references、历史 preparation references 与完整 original A integrity；独立 CLI/Bundle current-check 仍独立验证，不跨 invocation 保存 verdict。不为选中的 correction 再对整个 predecessor Snapshot 做 current assessment。historical response reconstruction 也只处理 exact manifest/reopen Units：已能 byte-exact restore 的 response 不重建旧 batch；restricted current-validation response 复用该 Unit 的 sealed archive/source-owned Surface origin，不调用整个旧 batch 的 process output reconstruction。已封存的 multi-Unit same-unit bridge 也按实际请求的 Unit 重建历史 decoder；完整原 receipt、原 manifest/record identity、全部 frozen dependencies 及 selected raw→candidate proof 仍逐项验证。当前 bridge 授权仍要求完整 scope，历史 decoder 不要求未选 sibling 按今天的 parser 重建。完整 Snapshot/package membership、shared immutable authority/dependencies 及 selected raw→candidate proof 仍逐项验证；此范围约束不授权 subset publication，也不放宽任何 selected decoder failure。

import 后的 response decoder 属于 historical representation domain：必须由该 batch 的实际 imported Generation archive 精确封存同一 capability bytes；重验 frozen refs、raw/candidate/validation/attempt，不能因已经 consumed 的旧 Surface review 再要求其 reviewed candidate 成为最新输出。process/Snapshot/current assessment 仍独立执行 fresh current source/glossary/validator guards。旧 archive 中没有此 authority 的 legacy historical decoding 不被改写。

historical bridge successor 消费 imported archive 时，`formal/surface-authority/<sha256>.txt` 的历史输入由原 import receipt、archive/manifest identity 与 member SHA/size 证明；其 `repository_path` 仅记录当时来源，不要求今天的 mutable canonical candidate 投影仍等于旧 bytes。该边界只适用于 archive 中按内容 SHA 命名且完整验证的 Surface context members；immutable bridge/lineage dependencies、selected raw→historical candidate equality 仍独立严格验证，当前 Surface caller 仍执行自己的 source、scope 与 current eligibility gates。不得据此忽略 archive 或历史依赖损坏，也不授予新的 revision scope。

Surface-bounded projection 不自动成为后续任意 QC finding 的 editor；不能表达的新 QC finding 继续 fail closed，要求合法 representation recovery，不能把旧 Surface scope 扩成全 Page。普通未受限 representation 的现有 QC 行为保持。

后续独立 QC B/C/D 可按 [same-Unit Surface→ordinary QC bridge](TRANSLATION_UNIT_REPLACEMENT.md#surface-bounded-predecessor--independent-ordinary-qc-bridge) 建立新的 machine construction receipt。原 Surface codec/raw/reopen 仅作为 frozen historical dependencies；新 ordinary template、独立 QC finding 和 write-once bridge 是不同 authority。没有 recorded/current bridge 的 ordinary QC handoff 仍失败，原 Surface transport 的区域和 decoder 不改变。

成功停点：capability proof/record 可 review；新的 canonical Generation ZIP handoff 前另按 export contract 验证。失败停点：保留所有旧 evidence、batch、transport；不自动 record、re-export、retry、reopen 或 Generation。本轮工程 proof 不授权真实 mutation。
