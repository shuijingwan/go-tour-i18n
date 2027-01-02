# 确定性阶段命令

维护者 Local terminal 执行 `go run -mod=readonly ./cmd/tour-i18n stage <operation> ...`。Coordinator 选择 explicit scope、operation、输入及授权，按[实际停点](#按实际停点交接)一次执行并回传 stdout JSON。程序完成该交接内的机械操作，继续使用原正式生命周期、独立审核角色、A-only、currentness 及 publication gate。各 operation 直接使用现有 Go reader/writer，不调用子进程重建 Catalog。阶段结果是本次运行输出，不需保存为新的治理记录。

## Formal Command Contract v3

下表命令均使用 `--locale <locale>`。共享 TU 与 Page SEO 的 registered package 必须显式传递 `--content-package <id>`；省略选择 native Tour。current-validation reopen 及其 Bundle/import 按原合同必须显式传入 `--content-package`，包括 `tour-v1`。所有 formal write 明确用 `--apply`，其余准备阶段只发布 transport。所有 `--output`、`--reviewer-output`、`--course-output` 是调用者指定的新文件，父目录已存在，支持绝对本地临时路径；Page SEO 输出使用 repository-relative `tmp/`，registered closure/evidence/generation refs 使用精确 repository-relative path。不是任意 shell command 接口。公共可选 `--report` 和 Tour 的 `--assess-compatibility-from` 见[交接规则](#按实际停点交接)。其余 flags 如下，未列出的 flags 禁止使用。

| Operation | Input / required flags | 成功停止点 |
| --- | --- | --- |
| `generation-prepare` | `--mode export --apply --unit-kind page\|example --output <zip>`。`--generator` 默认 `codex`；实际不同 provider 必须显式传入。新 batch 可选 `--batch-id`、重复 `--id`、`--limit`（正常完整首轮省略）、exact revision 给 `--previous-snapshot-id` 和 IDs，合法 bridge/reopen 同时需要 exact predecessor 和 IDs，并给 `--representation-bridge-id` / `--surface-reopen-id`，glossary revision 给 `--glossary-stale` 和 IDs。已有 batch 使用 `--mode existing --batch-id --unit-kind --output`，不再 export。retry 使用 `--mode retry --batch-id --unit-kind --retry-unit --output`，按原合同使用 `--protected-whitespace-repair` 或 `--fresh-surface-retry`，existing Surface 可显式 `--fresh-surface-generation`。同一 batch 的 grouped retry 使用 `--mode retry --content-package <package> --batch-id --unit-kind --attempt <2..999> --target ordinary:<id> / ws1:<id> / fresh-surface:<id>`（重复 explicit target）及 `--output <zip>`，省略 apply 和 single retry flags，发布原 canonical Retry Handoff。 | `language_generation`，exact Bundle CURRENT；全部已 export 时 `NO_WORK/no_new_batch`，不证明已验证 |
| `generation-land` | `--apply --bundle <zip> --bundle-sha256 <sha> --batch-id <id> --unit-kind <kind> --attempt <n>` + `--input-dir <dir> --provider <provider> --model <model>` 或 `--result <zip>`（其 provenance 来自 result）。由前一阶段或既有 `generation-bundle retry-handoff --target ...` 建立的同 batch/same-attempt Handoff，显式 `--content-package`、用 `--retry-handoff <zip>` 替换 `--bundle`，SHA 仍为整个 Handoff 的 `--bundle-sha256`，仅接受 `--input-dir --provider --model` 或 `--process-only`，不接受 Result ZIP。程序按原成员身份执行 grouped import + exact grouped retry。完成 import 后可显式 `--process-only`，消费 receipt 与 archive、已安装 raw bytes，不重复 import。 | `batch_validated`，仅该 batch 的正式验证；失败返回 exact result/失败 Unit。可显式指定下行 Snapshot 与 Reviewer flags，只有全部机器集合合法才准备 Reviewer |
| `review-prepare` | `--snapshot-id <new> --apply --reviewer-output <zip>`；普通增量用 `--previous-snapshot-id` 或 `--source-predecessor <authorization>`，full rereview 根用 `--full-rereview --previous-snapshot-id <finalized>`。既有 Snapshot 用 `--existing-snapshot`，不使用 apply；首次 full working set 仍需 `--full-rereview`，此时不传语言 predecessor。可选 `--start-index`、`--review-limit` 沿既有 JIT、同 kind 和容量合同。 | `independent_reviewer`，完整 scope counts、单组 identity、Bundle CURRENT；无 reviewable pending 时 `NO_WORK` 并给 fresh scope |
| `review-record` | `--apply --snapshot-id --reviewer-bundle --bundle-sha256 --judgments-file --reviewer-session --evidence <repository-relative .md> --evidence-sha256 <sha>`；新 Markdown 另传 `--evidence-draft <local>`（SHA 属于原始 draft），已落盘 evidence 直接核对 SHA。ordinary successor 使用 `--previous-snapshot-id`。full rereview 根的第一组 record 必须显式 `--full-rereview`，后面 JIT 组沿已记录 lineage 省略该 flag 和语言 predecessor。可显式 `--next-reviewer-output <zip>` 或 `--revision-output <zip> --revision-unit-kind page\|example --revision-id <id>`（重复 ID；可选 `--revision-generator`、`--revision-batch-id`） | `ready_for_finalization` / `review_pending` / `revision_required`；获明确下一组授权且 reviewable 时仅导出下一组 CURRENT ZIP；获明确 revision 授权则仅导出 current exact B/C/D 的 Generation Bundle CURRENT |
| `finalize` | `--apply --snapshot-id <id>`、必要的 `--previous-snapshot-id`；可选 `--current-authorization`（明确授权建立 candidate current checkpoint），以及 `--promotion-preflight`（Tour readonly plan）或 `--closure`（registered body Closure，重复 `--generation <repo-relative structured evidence>`）。已有 Finalization 传 `--existing-finalization-sha256`，仅 closure/authorization mutation 需 apply | `finalization_ready` / `current_authorization_ready` / `promotion_authorization` / `body_closure_ready`。获另行批准后 Promotion apply 可用原 `retranslation promote --apply --json` 或下一行显式 `--promote` |
| `canonical-prepare` | `--snapshot-id <id> --finalization-sha256 <sha> --apply` 建立已安装 A-only 当前 canonical authorization。已有 exact authorization 使用 `--authorization <repository-relative path>` 且省略 apply。Tour 在已经取得另行 Promotion apply 授权时可显式加 `--promote`（原事务、不可重复 receipt）；已完成 Promotion 时省略。Tour 可选 `--course-output <zip>`，选择 exact stale Page 并验证 CURRENT | `canonical_authorization_ready` 或 `language_generation`；无 stale Page 为 `NO_WORK/course_metadata_current`。当前安装独立验证，已安装场景无 Promotion 或 Finalization replay |
| `bundle-prepare` | `--task <task> --output <zip>`。task: `glossary-generation`、`glossary-review`、`structured-initial`、`structured-revision` + `--finding`、`surface-replacement` + `--review-id`、`course-localization`、`course-refresh`、`course-revise` + `--finding`/重复 `--page-id`、`page-seo-localization\|page-seo-refresh\|page-seo-revise`（明确 package、`--closure`；maintenance 加 `--base`，revise 加 finding/IDs）、`tour-surface`（需要正式 evidence scaffold 时明确加 `--apply --review-id --reviewer --date YYYY-MM-DD`）、`integrated-surface`（重复 `--generation <prospective closure>`，full rereview 加 `--full-rereview`，包含 Tour 时另加 `--tour-review-id <exact A>`）。 | 对应 Generation/Reviewer，Bundle CURRENT；未生成任何语言结论 |
| `seo-land` | `--apply --task localization\|refresh\|revise --bundle --bundle-sha256 --descriptions --provider --model --generated-at --schema-version 1\|2`。native 直接使用 canonical Course metadata；localization 需要 schema 2，默认要求目标不存在。获批的完整 v1 → v2 替换还须给 `--base-sha256 <v1 文件 SHA>`，见[完整本地化](#course-seo-完整本地化)。Page SEO schema 2 需 package、`--closure --output tmp/...`、maintenance `--base`，显式授权可加 `--page-seo-closure` | `seo_ready_for_surface`；exact selected output 及 native refresh transaction，必要 Page SEO immutable asset 与 Closure（回传后续 `--base` exact ref） |
| `structured-land` | `--apply --bundle --bundle-sha256 --input --provider --model --session --generated-at` | `structured_generation_ready`，复用正式 import 的 CURRENT 和 exact output gate |
| `tour-surface-record-a` | 明确独立 A 判断后 `--apply --review-id --reviewer --evidence-sha256 --reviewer-bundle --bundle-sha256`，正式 Markdown 按现有 evidence-scaffold/填写合同；新 evidence 可加 `--evidence-draft`，仅在正式目标尚不存在时保存原始字节。先校验 SHA、非空 UTF-8、无待填 Reviewer 标记及首次上线 placeholder，再落盘。已有文件按同一标准只读核对。 | `tour_surface_a_ready` |
| `glossary-record` | `--reviewer-bundle --bundle-sha256 --review-id --reviewer --generation-session --decision passed\|failed`，failed 必须提供重复 `--finding`。正式写入须 `--apply`；locale-wide，禁止 package selector。 | `glossary_ready`（新 receipt 为唯一 CURRENT authority）或 `glossary_revision_required`（只完成独立 finding record） |
| `integrated-surface-record` | `--apply --reviewer-bundle --bundle-sha256 --input <Reviewer JSON> --input-sha256`，若 JSON 所绑定的正式 Markdown 尚未保存则加 `--evidence-draft <local>`，原 JSON 中 `reviewer_markdown` 必须绑定 actual path/SHA。以上五项文件或 SHA 参数给定时各限一个非空值。判断按 [Integrated Surface](INTEGRATED_SURFACE_REVIEW.md) 的现有字段和分类核对。Markdown 使用 `data/locale-language/<locale>/surface-evidence/<review-id>.md` 等 receipt 目录之外的合法路径，保存 draft 前拒绝 `data/locale-language/<locale>/surface/`。 | `integrated_surface_ready` 或 `surface_revision_required`，原正式 reviewer scope、CURRENT、decision 与 exact finding owner gate；停止于另行 Activation/revision 授权 |

| Operation | Mutation、currentness、prior/CAS、续接 |
| --- | --- |
| `generation-prepare` | export 写新的完整 batch（known）；existing/retry 仅生成 transport（none）。原 locale namespace/编号、exact scope、previous finding/reopen/bridge、retry attempt与输出目标 absence 共同约束 publication。失败后优先对已确认的新 batch 使用 existing，不重复 export。具备 current source-owned revision 的 registered Page 使用 ordinary QC exact flags 自动建立当前编辑基线。现有旧 export-only branch 只有满足 [Runbook 的完整 exact supersession 合同](RETRANSLATION_RUNBOOK.md#current-source-owned-ordinary-revision)时，才用 export 模式和新 batch ID 接续；旧 batch 保留。历史显式 bridge 按原 receipt 合同消费。 |
| `generation-land` | known：原 Generation receipt/archive/raw 与正式 process/result，获准时另写必要的 Tour compatibility evidence 和新 Snapshot。Bundle exact SHA、batch/attempt/expected set、原 pending/validation gates；`--process-only` 只消费已确认的原 import，已通过 process 的结果从 review-prepare 续接。Grouped retry 的完整成员身份在写入前检查；只按原 Handoff 顺序发布，已成功成员的实际 receipt/archive/raw、失败步骤及原 importer 的 none/known/unknown 分类随 JSON 回传。只有全部 exact import 已成立才可对同一 Handoff 使用 process-only。NoPendingBatches、机器失败均停止，不能当作完成。 |
| `review-prepare` | 新 Snapshot known，existing none。原 manifest/predecessor identity 与完整 membership、source/glossary/machine eligibility、same-kind JIT 与容量 gate。目标 Snapshot/ZIP 必须 absent；保存已创建的 Snapshot，下一次显式 existing。 |
| `review-record` | known：draft 原始字节、对应 Snapshot 累积 judgments，获准时另准备 exact revision。Markdown SHA/absence（新 evidence parent 由现有安全 writer 创建）、Reviewer Bundle SHA、原 record CURRENT、独立 session、exact judgments 与 persisted lineage；重复 record 拒绝，已保存 Markdown 用 exact SHA 直接续接。 |
| `finalize` | 新 A-only Finalization known、existing exact SHA 读取 none；显式 `--current-authorization` 或 `--closure` 可写原正式不可变产物，完全相同的已有 Closure 不重复写入且本步骤 mutation 为 none。完整 A-only gate、predecessor、现行 current candidate eligibility、active closure prior。Promotion preflight 本身只读。新 Finalization 路径须 absent，后续以明确 SHA 复用。 |
| `canonical-prepare` | known：新的 current canonical authorization；exact existing authority/no-op 则 none。Finalization SHA、完整 canonical binding、明确批准的 Promotion 事务（如指定）以及 Course exact stale selector/current gate。已有 Promotion 直接消费；existing authorization 只读续接，新 transport 使用 absent 路径。 |
| `bundle-prepare` | 普通 transport none，显式 Tour scaffold known。现有 Bundle 当前 authority、scope 与完整输入读取。无新语言工作用 NO_WORK；已存 ZIP/scaffold 保留，新准备使用新路径或 review ID。 |
| `seo-land` | known：原 native canonical 文件/refresh transaction，或新 Page SEO staging asset 和显式 Closure。原 Bundle SHA 与 CURRENT、exact descriptions/provenance，native refresh 原 CAS 与 archive/transition、revise 完整 current base、Page SEO immutable base 和 active closure prior。失败保留正式结果；新 closure 可通过原单项入口消费合法 staging asset。 |
| `structured-land` | known：新 Structured Generation与原 archive；完全同字节 receipt/archive 已存在为 none。原 Bundle SHA/CURRENT、expected asset/slot set、真实 Generation provenance、独立角色 collision 检查与唯一 CURRENT PASSED Unified Review。获授权的接续 session 可直接消费既有 Review，其历史 `generation_session` 保持原样；现有成功 evidence 可直接用原 current-generation reader。 |
| `glossary-record` | locale-wide Unified Reviewer Bundle 独立于 TU Catalog 构造。原 ZIP path 支持 absolute external 或 repository-relative regular file，精确 SHA；验证完整 CURRENT Bundle、locale、独立 reviewer/generation session 与 decision/findings，review ID 必须未使用。省略 `--apply` 时以 FAILED/none 停在 `glossary_apply_authorization`，facts 绑定当前 input/glossary/corpus identity，该结果只证明输入资格。显式 apply 为 known：新独立 Review、原 archive；passed 必须成为唯一 current authority。非 passed 停在 revision，已合法 current receipt 直接消费。 |
| `tour-surface-record-a` | known：新 native A receipt，必要时新 Markdown。原 native Catalog、Bundle SHA/CURRENT、Markdown SHA、独立 Reviewer、第一期 placeholder；receipt 必须 absent，保留已有合法 A gate。 |
| `integrated-surface-record` | known：新 receipt，必要时新 Markdown。原 Reviewer JSON/Bundle SHA、exact scope/owner/decision、独立 session、Markdown SHA；已有 receipt 拒绝覆盖。保存 draft 前拒绝与已有 PASS 共享任一 closure 的新 PASS，重建 CURRENT Bundle，核对原 ZIP 的完整字节、独立角色和判断。任一项失败且本次未落盘时为 `FAILED / none`。保存 immutable receipt 前再核对依赖。若 Markdown 已成功写入但 receipt 未完成，则保留 Markdown，按 `PARTIAL / known` 核对现场，不重放。 |


locale-wide task 先解析实际 task，再由对应 authority reader 建立输入资格。glossary-generation/review 消费统一 corpus，structured-initial/revision 消费 Structured source/owner，integrated-surface 消费 exact prospective closures；structured-land 和 integrated-surface-record 消费各自 exact immutable transport。上述路径不预构造 TranslationUnit Catalog。Tour Surface/SEO 与明确的 Page SEO task 仍按自身 Catalog/closure 合同验证。locale-wide stage 禁止 package selector，Page SEO 必须显式选择 package。原单项 locale-export/locale-check 和统一 glossary commands 同样按 task/Bundle identity 确定必要 Catalog。Tour surface-replacement 的 stage 与单项导出、检查均使用 native Tour Catalog，并执行完整 Bundle currentness 校验。Tour Stage A 的 Reviewer Bundle 准备与 `tour-surface-record-a` 同样使用完整 native Tour Catalog；record 独立重验原 Reviewer Bundle 的 exact-current bytes 和正式 evidence，不提前装载无关 registered package source projection。source adoption、registered package 与后续交付仍由各自的 source/currentness gate 验证。

Structured initial/delta Generation 与完整 Tour Surface checkpoint 的职责边界见 [Structured current language scope](STRUCTURED_GENERATION_TRANSPORT.md#current-language-scope-与交付资格)。Tour runtime 或无关 package pending 不要求提前取得完整 Surface/Closure；正式交付继续验证自身 currentness 和独立 A。

新 Structured transport 复用原 exporter 已有的严格 ZIP inventory 校验与最终 readonly dependency guard，普通及完整复评 Surface finding 的 current scope、Structured plan 和 exact output validator 共享同一次 source/closure observation。Import 仍独立重建 current 输入，publication 前重查观察的依赖。新 Integrated Surface transport 在同一次调用内由 canonical exporter 重建完整 current scope、核对最终 source/closure/依赖观察，并校验新生成 ZIP 的 inventory 与 identity 后发布。已有或跨会话的 ZIP 继续使用现有独立 CURRENT checker；Integrated Surface record 自身仍重新构造原 Bundle 的完整 current scope 与 transport，保留 record 前 currentness gate。

`stage` 和直接的 `glossary-review record`、`quality-check record`、`surface-review record-a` 都要求单值参数至多给一次。同名选项即使值相同或混用 `--name value`、`--name=value` 也不能重复。适用于 `--locale`、`--apply`、身份、文件、判断与模型等各命令实际支持的单值参数。列表仍按原命令的集合规则传递，例如逐项 `--unit-id`、`--revision-id` 或词表逐条 `--finding`。歧义输入在写入前拒绝。

同一单值规则也适用于直接记录和交接的下列入口。已单列的列表、恢复专用参数、模式互斥、授权身份和已退役入口的限制照旧。

- `quality-check record-batch`、`backfill-finding`、`representation-review-bundle`、`representation-review-current-check`、`representation-review-record`，以及 `surface-review evidence-scaffold` 和 `course-metadata source review-record`。原 `retranslation review record`、`record-batch`、`supersede` 的 `--issue` 仍可按原合同逐条提供。
- `generation-bundle result-pack` 和 `import`，`site-content structured-import`、`generation-import`、`structured-recover`，`course-metadata source assemble` 以及 `course-metadata assemble`、`refresh`、`revise`。不得用同一选项的最后一个值覆盖前面的 provider、model、时间、session、输入或输出。
- [已登记英文质量修订](COURSE_SEO_METADATA.md#已登记英文描述的精确质量修订)用 `course-metadata source inputs` 加重复的 `--page-id` 只读选页，用 `course-metadata source revise` 绑定登记审核、corpus 和原始发现报告。两种修订参数互斥，下游报告不能替代英文独立审核。
- [共享英文审核失败修订](COURSE_SEO_METADATA.md#共享英文独立审核失败后的精确修订)使用 `course-metadata source revise`。仅 `--page-id` 按 Coordinator 授权逐项列出，所有单值参数均必填且不得重复。该入口只安装待重审的英文文件。后续完整机器校验、全量独立审核和项目登记仍分别执行。

新 Reviewer Markdown 沿用 [共享格式规则](WORKFLOW_HANDOFF.md#reviewer-markdown-evidence-格式)。`review-evidence check` 的 `--file`，以及 `review-evidence save` 的 `--input` 和 `--output` 均须各给一个非空路径。相对路径从当前工作目录解析，也可使用本地绝对路径。输入为普通文件，父目录须真实存在，不经过符号链接。输出必须不存在。新证据不能只有空白，不能包含 NUL、BOM 或 CR，使用 UTF-8、LF，无行尾空格和制表符，文件末尾恰好一个 LF。成功时 `check` 只打印格式检查结果，`save` 以原字节原子新建并打印保存路径。失败停止，禁止覆盖正式证据。历史凭证继续按原始字节与 SHA 验证。

Scope、source/candidate、attempt、provenance、Glossary Review、独立 Reviewer、finalization、closure、CAS 由各现有正式 reader/writer 验证。Generation land 不把单 batch PASS 当完整 Snapshot PASS。准备新 Reviewer 时 fresh scope 随 Bundle transport 产生；record 自身重新验证 CURRENT。同一次 QC scope 的已验证 Snapshot 可直接供 Reviewer Bundle 和 Finalization 使用，最终 Manifest bytes 必须一致。JIT 禁止提前导出后组。只在已经明确授权的情况下串联 downstream 准备。

### 按实际停点交接

Coordinator 先选已批准的起点与终点。维护者核对仓库、分支、授权、独立身份和原件来源，执行一个阶段或同块内已授权的相邻步骤。每次核对退出码、result、stop、mutation、completed、身份、范围与计数。新判断、新授权、Git 审批、异常或不明确的写入都要停。正常成功只回传一次所需事实，完整输出留在本机。以下规则也属于 Formal Command Contract v3。

- **成功回报**　每个 `stage` 可加一次 `--report "$work/<step>.json"`。用仓库外私有工作目录中全新、规范、绝对的 `.json` 路径，真实父目录已存在，不经链接，不与本次 transport 输出共用路径。成功（含 NO_WORK）用原无覆盖 writer 保存完整阶段 JSON，权限 0600。stdout 为交接用 JSON，含 report 路径、stage、locale、content_package、result、stop、mutation、completed、关键 artifacts 及按操作展开的 facts。省去成功逐项机器明细和原始回复清单，保留当前工作集 ID、scope 计数、按 kind/rating 分组的 revision_required，未导包时列出 review_pending。完整 pending、逐项路径和 SHA 查 report。审批所需完整范围仍须审阅。省略此选项时 stdout 维持完整格式。只有完整结果能作 `git-checkpoint --result` 输入。
- **失败回报**　阶段失败仍向 stdout 输出完整失败 JSON，另保留 stderr 和退出状态。报告发布失败给 `PARTIAL / failed_step=report`，之前已完成的发布保持原 mutation。报告文件和 ZIP 自身不计正式写入。缺失、截断或矛盾的 stdout、非零退出、unknown 一律停止，按[写入边界](#输入结果与写入边界)核对已产生的原件，不能因未收到回报重放。用新路径续接。报告仅供交接，不授予后续写入资格。
- **术语与原生资产**　按需保全旧 glossary → glossary-generation → Generation → glossary-land → glossary-review → 独立 Reviewer → glossary-record。failed 保留原判断，按 finding 返修完整文件再重新独立审核，唯一 current PASS 才继续。UI 与 Article 分开 native-prepare，NO_WORK 直接复用。已授权且无中间判断的不同资产准备可同块执行。Glossary stale、current-validation reopen、普通 B/C/D、机器 retry 各用上表相应选择器，不能混用。
- **生成与机器处理**　按同 kind 执行 generation-prepare → Generation → generation-land。直接消费 Bundle 的 CURRENT、身份、SHA、批次和 attempt。land 自行验证原 ZIP、完整输出集和 provenance，并 import、restore、validation。不要再用 shell 解包、复算同一输入、逐项重做机器验证或重复 process。机器失败按精确 Unit 处理。Page 与 Example 分批，后批准备不消费新兼容边时，可直接接在前批成功之后，等最后一批落地后再按最终 inventory 做一次 handoff。遇到中间消费者要求 current 边必须先收口。
- **兼容性**　仅 Tour 的 `stage generation-land --apply` 可另给一次 `--assess-compatibility-from <换版前原件 SHA-256>`（64 位小写十六进制），明确授权在本批通过后按需正式 assess 这一条边，适用原有 import 或 process-only 模式。程序先按[原合同](GLOSSARY_COMPATIBILITY.md#只读交接选择)重建 inventory。consume/no_edge 直接消费。只有 assess 且返回的 edge_old_sha256 等于给定 SHA 才写入，随后以当前 inventory 重验同一新路径与端点，返回 compatibility 和新证据 artifact。旧值必须来自可信换版交接，不从目录选取。可能同时发布原合同的不可变前驱。失败保留批次，assess 内写入不明按 unknown 诊断。未授权时省略，用只读 handoff 选路。已验证批次后若兼容性或 Snapshot 失败，核对实际产物，再从独立 handoff 或 review-prepare 续接，不重跑 land。候选或其他绑定资产再次变化后旧结论不能代替当前检查。
- **Snapshot 与审核**　完整机器集合及选择已明确获批时，直接 review-prepare，或在最后一次 generation-land 追加 Snapshot 和 Reviewer 参数。create 自身执行与只读预检相同的完整选择并在发布前重验。若要先人工审阅 selection、解决前驱歧义或确认授权，单独运行 [snapshot --preflight](RETRANSLATION_RUNBOOK.md#candidate-snapshot-command-contract)，保存明细后停。无需为相同选择例行重跑 progress 和预检。首次完整复评只在新根与首次 record 给 full-rereview，后续遵循已保存 lineage。
- **JIT 与收口**　review-record 自身先查 Reviewer ZIP CURRENT、独立 session、原件 SHA、严格 judgments 精确集合与可写性，再保存 Markdown 并累积判断。用下例在 Page 成功后才导出 Example。不得预导，旧 scope ZIP 不能续用。若还有待审项，先按 JIT 收齐判断。全部判断结束，有 B/C/D 时按新 scope 精确返修。已明确获批且知道完整 ID 时可将下例的下一组参数换为 `--revision-output "$work/revision.zip" --revision-unit-kind page --revision-id "$id"`（多项重复 ID），否则停在 revision_required。只有 ready_for_finalization=true 且另获批准才 finalize，可同次显式加 current-authorization 和适用的只读 promotion-preflight 或 registered closure。Promotion apply、Activation、Build、发布及 HUMAN 分别授权。

以下为已获授权的普通 Tour 后继。变量来自原始交接，`work` 与 `download` 是已存在的私有工作目录和维护者下载目录的绝对路径。先建[干净 Git 起点](#git-候选路径与精确审阅)。参数由已核实的交接提供，示例使用 Bash。本例假定最后一批恰为 Example，普通同批首次导入，两个后续范围分别是 Page 与 Example。若要先完成批次 Git 检查点，去掉 Snapshot 与 Reviewer 参数，获批后再单独 review-prepare。

```sh
go run -mod=readonly ./cmd/tour-i18n stage generation-land \
  --locale "$locale" --content-package tour-v1 --apply \
  --batch-id "$batch" --unit-kind example --attempt 1 \
  --bundle "$generation" --bundle-sha256 "$generation_sha" \
  --input-dir "$outputs" --provider "$provider" --model "$model" \
  --assess-compatibility-from "$old_sha" \
  --snapshot-id "$snapshot" --previous-snapshot-id "$previous" \
  --reviewer-output "$download/page.zip" --report "$work/land.json"
```

仅 PASS / independent_reviewer 后把指定 ZIP 交给独立 Reviewer。拿到真实结果并核准下一组后执行以下命令。下一组交回时换用新原件与路径，末组去掉 next-reviewer-output。

```sh
go run -mod=readonly ./cmd/tour-i18n stage review-record \
  --locale "$locale" --content-package tour-v1 --apply \
  --snapshot-id "$snapshot" --previous-snapshot-id "$previous" \
  --reviewer-bundle "$download/page.zip" --bundle-sha256 "$page_sha" \
  --reviewer-session "$reviewer" --judgments-file "$judgments" \
  --evidence-draft "$draft" --evidence "$page_evidence" --evidence-sha256 "$draft_sha" \
  --next-reviewer-output "$download/example.zip" --report "$work/page.json"
```

### 输入、结果与写入边界

注册包的普通首轮按当前完整同 kind 清单和稳定顺序调度。Generation 和首次同批完整 QC 均省略 limit。已有分组、部分判断、增量与 revision 走原边界。详见 [Learn/Docs 在途接续](LEARN_DOCS_MEMBERSHIP.md#首轮调度与在途接续)。

若 `export` 已完成而 `generation_bundle_current` 失败，`PARTIAL / known` 表示原 batch 已发布。保全 manifest、全部 inputs 和原 Git checkpoint，核对逐文件身份及无后续写入。先解决阻断，再按下段接续，禁止重复 export。[术语表换版后的普通 QC 返修](RETRANSLATION_RUNBOOK.md#术语表换版后的普通-qc-返修)也适用此规则。

尚未生成的正式批次重新准备 transport 用 `stage generation-prepare --locale <locale> --content-package <pkg> --mode existing --batch-id <id> --unit-kind page --output <new.zip>`。仅使用原 batch 的 manifest 和全部 inputs，不传 `--apply`、新 export 的选择器、revision 或 retry 参数。核对真实 provider、输入身份、current glossary、包和 [Page 候选合同](SHARED_TRANSLATION_UNIT_CONFORMANCE.md#page-段落边界的候选字节合同)。重建并验证 CURRENT 后只写新路径，旧目标不可覆盖。相同输入可用另一新路径重建相同 ZIP。`mutation=none` 指仓库内正式资产未变。仅在 `PASS / language_generation` 且精确 batch、attempt、kind、数量和输出 SHA 均符合时交 Generation。失败、输入漂移或已有消费迹象时保留证据，停止交接。

- 本地 Bundle、judgments 等文件和输出目录的现有父目录必须是真实目录。按任务检查普通文件或目标缺席。ZIP 路径和 JSON 成员必须无歧义。`generation-land` 在预检即可拒绝的错误返回 `mutation=none`。单次导入一旦进入安装，无法证明结果时仍返回 `unknown`，立即保留现场。Grouped retry 保留已确认成功前缀。不得据单批验证推断其他批次或正式 QC 通过。
- 普通增量 `--previous-snapshot-id` 选择原语言判断。术语表换版且候选未变时，`stage review-prepare` 传入最新匹配的完整 Finalization ID，即使它含旧的 `current_revision`，本轮也按当前术语表重新评估。只对实际替换或 full rereview 使用机器基线。已有 `current_reattestation` 的本轮 Snapshot 可以承接首批 B/C/D 的精确修订。底层 `quality-check snapshot` 的 `--previous-snapshot-id` 专用于显式机器基线，普通换版预检省略它。首次升级若有旧来源的完整原生 Finalization 且没有相应已安装 canonical checkpoint，必须先证明其完整原始成员和历史完整性，再从当前已验证候选创建 Snapshot。已安装的来源前驱必须走 `--source-predecessor`，QC 从新 Snapshot 的绑定读取。该 flag 不能与 previous、full 或 existing 混用。已有 Snapshot 续接走 `--existing-snapshot` 并沿用其 lineage。旧来源中发生变化的 Unit 不得 carry。
- 首次升级的[混合机器集合](CURRENT_TRANSLATION_AUTHORIZATION.md#首次升级中的混合候选)沿用上述 full rereview 入口。`stage generation-prepare` 的 `--surface-reopen-id` 只消费已记录的完整有序机器失败集。先核对所有当前候选均合格，再用 `review-prepare` 创建新根。首组与后续各组都应读取同一 Snapshot 的实际候选，按同 kind 分组，不能扣除历史 A。
- `review-record` 在新 Markdown 写入前核验 Reviewer ZIP、原 session、判断的精确集合、逐项 evidence 和可写状态。拒绝重复或大小写混淆的字段。已有 correction 绑定的原结果及已完成的 Finalization 保持只读。Markdown 与 judgments 是两份产物，部分完成时分别按磁盘 SHA 与终态核对，不得重放。
- `bundle-prepare --task glossary-review` 与 `glossary-record` 复用[统一术语审核](GLOSSARY_REVIEW.md#receipt-与-current-gate)的双重解析和角色检查。相同 current 输入仅允许一个有效 PASS。新的真实 FAILED 会阻断当前资格。

### 已上线 Tour 换版与提交检查点

以下同属 Formal Command Contract v3。命令前缀均为 `go run -mod=readonly ./cmd/tour-i18n`，从仓库根调用。除 `git-checkpoint --start` 外，每次只指定一个 `--locale <L>`，不用 `--content-package`。除注明可重复外，单值只传一次，未列参数禁用。所有 SHA 都绑定原始文件字节。先确认维护者单机串行、无未决事务、冻结输入及授权范围。语言判断和实际 Generation 身份仍按[共享职责](SHARED_TRANSLATION_UNIT_LIFECYCLE.md)执行。

| COMMAND / OPERATION | 必填参数及输入 | 成功停止点 |
| --- | --- | --- |
| `stage glossary-land` 安装已有 locale 的完整术语表 | 以下 land 公共参数。原 ZIP 来自 `stage bundle-prepare --task glossary-generation`，prior 取换版前已验证的 glossary 归档 SHA。 | `glossary_review_required`，先消费唯一当前 Unified PASS。仅在需要时按新 corpus 和完整安装文件重新独立审核。 |
| `stage native-prepare` 比较已安装的 Tour 资产 | `--asset tour-ui` 或 `--asset article-metadata`，另给 `--output <新 ZIP>`。可选下面的基线或 finding 参数。禁止 apply。 | `language_generation`，交付对应单个完整文件的 Generation 上下文。无变化且原件通过当前校验，返回 `NO_WORK/native_source_unchanged`，不写 ZIP。 |
| `stage native-land` 安装完整 catalog 或 metadata | 同一 asset、基线或 finding 参数及 land 公共参数。prior 取准备结果的 `facts.prior_sha256`。禁止 output。 | `native_ready_for_inventory`，继续其余必要原生资产和只读 inventory，保留实际 Structured Expected 及独立 Surface gate。 |
| `glossary-compatibility handoff` 只读选择下一步 | `--old-sha256 <换版前归档 SHA>`，未换版用原 SHA。禁止 apply、all、scope、evidence、review-id。 | [Compatibility 分支](GLOSSARY_COMPATIBILITY.md#正式-evidence-与-current-check)。 |
| `git-checkpoint` 只读列出或重验候选路径 | `--scope policy\|tour\|packages\|activation --before <原始状态文件>`，可选下述清单参数。 | 审阅 JSON，批准后单独重验路径。不会写 Git。 |

**land 公共参数**为 `--apply --bundle <原 ZIP> --bundle-sha256 <SHA> --input <完整文件> --input-sha256 <SHA> --prior-sha256 <既有目标 SHA>`。三个 stage 都沿用 stage JSON 和退出状态，准备只写新的 transport，正式 mutation 为 none。输入 ZIP、完整文件及下述 Git 状态或结果文件可以是本地绝对或相对路径，要求普通文件及真实父目录，输出要有父目录且文件缺席。用仓库外 SSD 暂存，禁止自行改写正式文件。目标由 locale 和 asset 唯一确定。成功的 land 返回 `facts.prior_sha256/bundle_sha256/input_sha256` 和最终文件 artifact。需要写入时仅替换该文件，mutation 为 known。完全相同返回 `NO_WORK`、none，保留相同 stop，不产生 Generation、审核、兼容边或授权。native 输出仅重新排版也拒绝。

**原生基线与范围**默认用 Tour completion 中的 Stage A、Markdown 和目标摘要。已有后续正式 A 时显式给 `--review-id <已验收 ID>`，校验所选 gate 和已安装目标。UI 以该 gate 的英文 SHA 取当前文件或 source history，登记前尚未归档的原文只允许从本地 HEAD 历史按完整 SHA 取回。已有损坏归档不回退。Article 以冻结 article header 和当前完整源作比较。准备和落盘输出 `facts.scope`，核对 added、changed、removed、原件和审核引用。Generation 完整读取 ZIP 中的 source、原目标、glossary、执行规范和消费上下文，只在实际批准的差集工作，范围不符停止。送审后修订独立使用 `--surface-sha256 <本次 Tour Reviewer ZIP SHA> --finding data/locale-surface-reviews/<L>/<id>.md --key <key>`，重复 key 参数列出全部批准项，禁止同时给 review-id。路径必须是上述仓库相对路径，绝对路径即使指向仓库内也拒绝。机器重建整份送审 Bundle，核对非空 finding，限定到现有 UI key 或 `<文件名>.article/title`、`<文件名>.article/subtitle`，每个指定项均须变化。审核结论和 finding 与 key 的对应关系由维护者按独立 evidence 确认。输入发生变化需重新确定有效送审范围。

**重验和失败**。glossary-land 重验完整 Generation Bundle、语料、locale、policy、原版本审核依据与原始归档，按现行 glossary 和兼容解析器双重检查。native-land 重建 exact ZIP，要求当前 Unified Review，核对完整覆盖、kind、placeholder、markup、语言检查及未选字段。两者都要求目标已存在，在固定目录锁内重新验证输入、先前目标身份及字节，复核暂存文件后原子替换、同步并回读。已换版的旧 prior 不可重放。错误、FAILED、PARTIAL 立即停，保留 stdout、原 ZIP、输入、原件与归档。none 查因后仅重做失败步骤，known 核对已完成 artifact 后续接，rename 或同步、回读、清理无法确认时按 unknown 保留现场诊断。无自动还原或覆盖重试。

#### Git 候选路径与精确审阅

本节用于维护者本地终端的正式语言与发布检查点，云端工程提交按[执行位置与 GitHub 双向同步](WORKFLOW_HANDOFF.md#执行位置与-github-双向同步)办理。每个独立检查点开始前，确认当前 worktree 和分支正确、无其他会话写入，保存一份原始 Git 状态至仓库外全新文件。完成后只传本次涉及的 locale 和 scope。

检查点必须从干净状态开始。先核实下文 `--start` 成功，保留含 `# branch.oid` 的原始 NUL 分隔字节。空文件、缺少 HEAD 身份、已有 dirty 或 staged 都不能作为起点。不要用 porcelain v1、shell 变量承接二进制输出或事后状态补造基线。开始后 HEAD 必须不变。`--before` 和 `--result` 读取本地普通文件，可用绝对路径或相对当前目录的路径，不接受符号链接。检查点用 `--scope`，不传 `--content-package`。

- policy 限 locale.json，activation 限 content-scope.json。tour 与 packages 分开检查。两者用可重复的 `--batch-id` 逐项指定本次已完成 TU 批次，依 manifest、result、validation 和 import receipt 展开 inputs、raw、retry、candidate、validation 及 Generation archive，拒绝未选或跨范围批次。Tour Example 的输入、原始回复及重试用 `.txt`，还原候选用 `.go`。Page 用 `.article`。
- 正式 reopen 修订从所选批次的 `revision_authorization_id` 推导唯一的 `data/quality-check-reopens/<locale>/<id>.json`。以 initial import 绑定的 Generation archive 核对批次 manifest 和冻结的收据成员。每个 Unit 必须对应同一授权、前驱 Snapshot、反馈来源、finding 和原审核引用。[current-validation](RETRANSLATION_RUNBOOK.md#current-validation-machine-finding-的-shared-reopen) 的 `previous_review_path` 和 `previous_review_sha256` 直接绑定收据，还要核对收据自身身份及有序范围。Surface、Preview 和表示修订的原审核引用可指向其各自的原始证据，收据仍由归档中的授权成员绑定。只查已导入原件，不重放生命周期或重新授予语言资格。
- 多个 Unit 共用的收据只列一次。新增收据列为候选。已跟踪、未变且 SHA 一致的收据和归档可复用，不重复暂存。缺失、改写、链接、非法路径、跨 locale、跨范围、跨批次冲突或 SHA 漂移均停止。额外收据属于冲突，不能用 `--expect` 或 `--result` 单独选入。另有本次新建的 Glossary Compatibility evidence 时追加 `--expect "data/glossary-compatibility/$locale/$compatibility_id.json"`，按实际相对路径声明，核对独立文件 SHA。文件名中的身份与文件 SHA 分别核实。
- 用可重复的 `--result` 传入当前终态对应的同 locale、PASS、known 的完整 stage JSON（默认 stdout 或 `--report` 文件），绑定仓库产物及 SHA，排除绝对路径 transport 和 tmp/。tour 接受 tour-v1，packages 接受 site-v2-shell 和 learn-docs-v1。前后更换同一路径时只传最终写入结果。没有 stage 结果的必需改动用可重复的 `--expect <仓库相对路径>`，如 `locales/ja-JP/content-scope.json`，不接受绝对路径。重复使用的已跟踪同 SHA 归档无需重提。
- stdout JSON 为 `head/locale/scope/candidates/untracked/unbound/conflicts`，候选含 path、sha256、bytes。unbound 单列符合路径规则但未由批次、结果或 expect 声明的额外文件，逐个确认归属，有疑问即停。非空且无冲突才有 `review_sha256`。基线已有变更、当前 staged、缺项、越界、删除、受保护历史改写或摘要不符均停止。HEAD 或检查中 Git 状态漂移、非法输入等可直接报错退出。无改动无需提交。Git 无法推断同一阶段内合法文件名的作者，也无法推断未声明且完全没有产物的工作。单人冻结写入，对照授权、完整批次、阶段输出及应有证据逐项检查候选，不能将候选等同于提交授权。
- 维护者核准后原参数追加 `--review-sha256 <已审摘要>`，仅当重算结果完全相同才向 stdout 输出按路径排序、NUL 分隔的精确清单。输出到仓库外全新文件，成功后才允许维护者用 Git 的 `--pathspec-from-file=<清单> --pathspec-file-nul` 精确暂存并复核 staged diff。两种模式均为 none，无 CAS 写入，无自动暂存、提交、推送。冲突、失败、并发改动或摘要变化时禁止消费旧清单，先隔离并重新审核，不能用事后状态冒充开始基线。

**短命令与审批边界**　以下为同一检查点的三个停点。只读 `git-checkpoint --start` 单独使用，不给 locale、scope 或其它参数。它检查已有提交、无 staged/dirty/untracked/conflict，成功向 stdout 原样输出`git --no-optional-locks -c core.fsmonitor=false status --porcelain=v2 --branch --no-renames --untracked-files=all -z` 的原始数据，失败不输出可用起点。工作树与 branch 须由维护者确认。用仓库外新路径并防止重定向覆盖。非零退出不得使用重定向留下的文件。

```sh
( set -C; go run -mod=readonly ./cmd/tour-i18n git-checkpoint --start > "$work/git-before.z" )
```

完成工作后，正常用 `--require-bound`，额外允许路径也必须逐项声明。未声明项列为冲突且不签发摘要。该选项的 JSON 另含与 candidates 一一对应的 modes。摘要绑定 HEAD、候选身份、实际权限、未跟踪与未绑定集合，权限变化须重新审阅。旧版审阅须按当前实现重新建立。维护者在本机审阅完整文件内容、mode、清单和授权，审批前到此停止。无需把数十个路径重复贴回会话。

以下示例中检查点只含新 Snapshot、两份新 Markdown 和最终 results。prepare.json 为独立 review-prepare 的完整结果，example.json 为末组完整结果。Page 的早期 results SHA 已被同轮合法追加取代，故只声明其独立 Markdown，核对原件 SHA。不得把两轮 results 一起传入或任意选择最后一个 SHA。已跟踪的历史 Snapshot 文件改写仍拒绝。若与生成合并在同一检查点，按实际写入把 prepare.json 换为包含 Snapshot 的 land.json，并追加每个批次的 batch-id 及其余最终结果。单独批次检查点使用各 `--batch-id "$batch" --result "$work/land.json"`，独立 assess 新建的每个证据另给 expect。不得重复声明已由最终结果绑定的旧归档。

```sh
checkpoint=(go run -mod=readonly ./cmd/tour-i18n git-checkpoint
  --locale "$locale" --scope tour --before "$work/git-before.z" --require-bound
  --result "$work/prepare.json" --result "$work/example.json" --expect "$page_evidence")
"${checkpoint[@]}"
```

人工批准后，`approved_review` 必须来自刚才审阅的 review_sha256。复用原参数和原始起点。额外 `--verify-staged` 必须与 `--review-sha256` 同用，只接受全部精确暂存且无未绑定项的 A/M，检查 Git 100644、原工作树权限、索引 blob 字节、状态稳定及原审批摘要。成功只输出 result=PASS、mutation=none、head、review_sha256 和 staged_count 的 JSON，不再发 NUL 清单。失败停止，保留现场，不自动撤销暂存。

```sh
(
  set -euC
  "${checkpoint[@]}" --review-sha256 "$approved_review" > "$work/approved.z"
  git --literal-pathspecs add --pathspec-from-file="$work/approved.z" --pathspec-file-nul
  git diff --cached --check
  "${checkpoint[@]}" --review-sha256 "$approved_review" --verify-staged
  git diff --cached
)
```

Git 写入仍由维护者执行。核对 staged 内容无漂移后才按批准范围提交，按[同步顺序](WORKFLOW_HANDOFF.md#同步顺序与写入边界)检查快进关系、提交区间与推送前后实际远端 SHA。失败、冲突或权限变化不沿用旧审批。

### Course SEO 完整本地化

适用于 native Tour。准备完整本地化 Bundle 时省略 `--content-package`，禁止为该任务显式指定 package。先按 [Course SEO](COURSE_SEO_METADATA.md#assemblerefresh-与-revise) 核实语言工作授权，再使用 `bundle-prepare --task course-localization`。输出为新的 Generation ZIP，停止于 `language_generation`。已有合法 v1 时同时返回 `facts.base_schema_version=1` 与 `facts.base_sha256`。保留该值和原 ZIP 身份。已有 v2 走 `course-refresh` 或 `course-revise`。Learn/Docs 沿用 [Page SEO](PAGE_SEO.md) 自身的 body closure 和 immutable base。

收到完整结果后，`seo-land --task localization --schema-version 2` 沿用表中全部公共参数。首次写入要求目标缺席。明确批准 v1 → v2 时仅额外指定一次 `--base-sha256`，必须为上一步所见原文件的 SHA-256，不能传给 Page SEO、refresh 或 revise。语言 ZIP 不授权覆盖文件。先验证原 Bundle SHA 与 CURRENT、全部输入、完整 descriptions 和真实 provenance，再核对并原样归档旧 v1，按精确 prior 原子安装新文件。成功返回归档和新资产的路径、大小及 SHA，`mutation=known`，停止于 `seo_ready_for_surface`。重复、缺失、漂移或冲突在预检时拒绝。写入中断按终态检查归档和 canonical 文件，`unknown` 时保全现场，不自动重试。后续必须独立审核，不生成 refresh receipt。

### 正式 Generation 模型身份

新任务按[共享五角色配置](SHARED_TRANSLATION_UNIT_LIFECYCLE.md#五角色与执行成本)选择模型。CLI 的缺省值和 Bundle 内置身份仍按实际实现解释。仅当 Generation 实际为 Codex GPT-6.2 Sol、`effort=xhigh` 时，在支持的入口显式使用 `--provider codex --model gpt-6.2-sol-xhigh`。实际 Sol High 继续记录 `gpt-6.2-sol-high`。已开始任务和合法历史证据按原身份处理。

| 入口 | 当前身份合同 |
| --- | --- |
| TU 首轮、revision、retry | `stage generation-land` 和 `generation-bundle import` 的目录输入显式传真实 provider/model，与 batch 相符。`generation-bundle result-pack` 省略 `--model` 对两种 provider 都会填 High，极高必须显式传入。Result ZIP import 消费原 manifest，禁止另传身份。 |
| `stage seo-land` | 实际 Codex 极高可显式记录。Page SEO 校验 provider/model 组合。原生 Course SEO 接收实际非空身份和 UTC 时间，模型选择仍按正式授权。 |
| `stage structured-land`、`site-content structured-import` | 按[正式语义规范](STRUCTURED_GENERATION_SEMANTICS.md)显式传实际 Codex 极高身份。ChatGPT 不能使用 Codex 极高标识。 |
| `stage bundle-prepare --task glossary-generation` 或 `glossary-review` | [Unified Bundle](GLOSSARY_REVIEW.md) 分别绑定 Generation 的两种 provider 身份与独立 ChatGPT Reviewer 的 `gpt-6.2-sol`、`effort=xhigh`。`glossary-record` 的 session 参数不能更改 Bundle 身份。 |
| `quality-check representation-review-bundle`、`representation-review-current-check`、`representation-review-record` | 独立 `chatgpt` 模板绑定 High，检查和记录要求原模型匹配。暂缓新极高判断的正式写入。 |
| 普通 QC / re-QC、Tour 和 Integrated Surface | 按现有 reviewer/session 和独立 evidence 合同记录。模型与 reasoning 据实写在允许的审核证据或交接中，严格 JSON 和 CLI 不增字段。 |

TU、Page SEO 及 Structured 的共享 Sol Generation 校验不接受 ChatGPT 使用 Codex 专属极高标识。Reviewer 同样不能借用。缺少可如实表达的身份时停在相应写入前，禁止改填 High 或修改历史 Bundle。

stdout 是一次阶段 JSON，`stage/locale/content_package/result/stop/mutation/completed/failed_step/error/artifacts/facts`。artifacts 含实际 path/SHA256/bytes。facts 按 operation 包含真正的 batch、attempt、input identity、selected IDs、scope、provenance 或授权/closure。PASS 表达该 operation 完成；NO_WORK 表达已验证的无需工作分支；PARTIAL 表达已完成的步骤以及未完成的目标（非零 exit）；FAILED 表达失败（非零 exit）。任何 unknown mutation 必须保留现场、停止 downstream，缺失 stdout 不能推定 none。mutation=known 表达本次已有可确认的正式 lifecycle 写入；单纯 transport publication 的 path/hash 由 artifacts 表达，formal mutation 为 none。exact existing receipt 续接不声称写入。失败步骤若不能确定写入情况则报告 unknown。真实语言判断、另行授权、HUMAN 与 Production 停止点仍由 Coordinator 判断。

各正式输入路径、output no-replace、native refresh CAS、record 原有累积写入、Finalization immutable destination、promotion/activation prior/CAS 与异常处理沿用构成命令的原合同。阶段没有额外 resume state；已完成的 batch、import、Snapshot、Finalization、authorization 通过明确 existing/readonly 模式续接。用新输出路径消费 existing evidence；不重放有 unknown mutation 的阶段。Promotion 只有明确的 `--promote --apply` 授权时执行。Activation、Git、Build、Publish 继续原独立入口。

已审核 glossary 在新 Generation 前需要的 `glossary-compatibility archive --locale <locale>` 仍使用原明确 preservation gate。当前 Site v2 的 structured finding 直接使用 `structured-revision` 与 `structured-land`；legacy Surface replacement 的各 owner 继续使用原精确修订/validator 合同。单项已成熟的 `site-content package-closure`（composed、structured-only）、`site-content activation-preflight/activation-apply`、`build`、Preview/HUMAN、Release 及现行 Production scripts 继续按各自合同一次执行。它们已有独立完整的 input authority、result 和安全停止点。维护者在真实输入已确定时可直接提供本节命令，无须临时编写外围 JSON 检查或 shell 流程。

首次真实调用按 [Formal Command Contract v3](WORKFLOW_HANDOFF.md#formal-command-contract-v3) 顺序核实本表、`cmd/tour-i18n/lifecycle_stage.go` 与 `lifecycle_stage_surfaces.go`、`lifecycle_stage_test.go` 及各组成操作的 direct contract tests。使用已落盘证据续接时先选择明确的 existing 模式；Structured 已完成的 Generation 可直接使用现有 `site-content structured-generation-check --input <evidence> --input-sha256 <sha>` 检查。

### Locale campaign work inventory

`site-content campaign-plan --locale <locale>` 为只读 locale-wide 工作清单，输入为当前 repository locale 与各 registered source/语言 authority，不接受 package selector、apply、output 或 receipt path。stdout 为 `go-learning/locale-language-work-plan/v1`，包含 exact locale/glossary SHA、按 ID 排序的 work 与 plan identity。每个 work row 的 state 只表达该 scope 的当前语言工作（carry、generation-required、review-required、stale/reopen 或共享机器失败状态）。Tour 的完整 Surface 资格单独报告，未取得资格仍可计算独立 TU 与 Structured 工作。合法 pending 不授予 A 或交付许可；非法 source、receipt、hash 或 unknown publication mutation 仍 fail closed。stale current authorization 只能按本次独立 current assessment 表达仍待完成的工作；未获真实 current canonical checkpoint 不报告完整 Tour Surface carry。每次 fresh 读取 current input，无 formal mutation、prior/CAS 或 checkpoint publication；PASS 后仅选择实际 pending work，FAILED 保留现有 evidence。

### 已验收 Build 作为新发布的输入

此处只定义本地发布的输入合同。正式发布的选择、授权、共享资源和人工验收沿用 [Production Runbook](PRODUCTION_RUNBOOK.md)。本节不授权执行发布。首次真实使用前由维护者核对合入后的 runbook、实现与直接 CLI 测试。

- 单 locale 的 `publish` 必须同时给出且各给一次 `--input-build <directory>` 和 `--build-identity <SHA>`，或两者都省略。SHA 是已验收目录中 `SHA256SUMS` 原始字节的 SHA-256，使用 64 位小写十六进制。
- `publish-batch` 或 `production-release-batch.sh` 的新发布选择可重复指定 `--sealed-build <locale>=<SHA>=<directory>`。显式复用时每个已选 locale 必须恰好一项，按原 locale 顺序串行处理。缺项、重复、越界、空目录参数或身份不合法一律拒绝。省略整组时保留原行为。输入目录必须真实、各不相同且不经过符号链接。首次写入前逐一核对，批次输出根必须位于所有输入树外。不要据该参数修改任何既有执行状态。
- 校验已验收目录和实际复制的内容、kind、locale、清单、当前代码与内容资格。复用已生成的 Site 内容。原发布编译、课程预渲染、运行时检查、最终 currentness 和共享资源校验仍须通过。最终安装前重查外部 Build。批次 JSON 在使用该输入时逐项返回 `input_build_sha256`。Python 新发布在写入状态前将该字段和实际 `release.json` 分别与所选 SHA 核对。`--resume`、`--resume-maintenance` 需要非空状态路径，拒绝同时选择新输入，沿用原 v1 状态中的 Release 与共享资源身份。输出目录不得覆盖，若中途失败，保留已完成的 release 及原输入，先核实磁盘中的实际产物。

### 生产统计引用命令合同

这是 [Production Runbook 的站点级配置步骤](PRODUCTION_RUNBOOK.md#站点级统计引用)，只由维护者在获批范围内执行。它不发起发布。以下是 Formal Command Contract v3。直接证据见 [CLI 与隔离源站测试](../scripts/production-analytics-test.py)、[切换与回滚测试](../scripts/release-path-audit-test.py) 和 [首次上线测试](../scripts/first-production-test.py)。

**COMMAND** 为仓库根目录的 `python3 -B scripts/production_analytics.py <operation> --locale <locale>`。每项都要求唯一 live profile。没有默认操作。四项均可另给一次 `--overlay <basename>`，默认 `analytics-site-v2-ga4.env`。旧 V5 盘点须显式指定 `analytics-site-v2.env`。所有 SHA 和 token 均为 64 位小写十六进制。

| OPERATION | REQUIRED_FLAGS 与 INPUT_KIND | MUTATION_EXPECTATION、IDEMPOTENCE 与 SUCCESS_STOP |
| --- | --- | --- |
| `check` | 只读现场。可同时加 `--build <dir> --build-identity <sha>`，校验拟接入的已验收 Build，取得本次 `binding` | none，不建锁。可重复观察。READY 等待人工核准，PENDING 核对原安装结果，ACTIVE 无需接入 |
| `install` | 必须同时给上述 Build 二元组、`--expect <binding>` 和 `--apply`。只接受已批准的同站同版检查值 | READY 时 known。无前驱时只创建目标服务引用及必要目录，指定前驱时原子交换该引用并保留旧 inode。INSTALLED_PENDING 即停，保留 token。按新检查确认的 PENDING 或 ACTIVE 返回 NO_CHANGE、none，不补发 token。旧 binding 失效后不得重放 |
| `verify` | 只读实际生效状态，不接收 Build | none。仅 ACTIVE 成功，可重复核验。仍需核对新 Release、页面与 HUMAN 证据 |
| `withdraw` | 必须给 `--token <新安装成功时的 token> --apply`，须另获撤销批准 | 仅同次 PENDING 可执行。known，将本次新增物移出加载路径，切换时须原子恢复原引用，保留归档。WITHDRAWN 即停，目标回到 READY。旧 token 不能重用 |

**INPUT_PATH_CONTRACT / FORBIDDEN_FLAGS**。Build 是仓库外已存在、规范绝对路径的真实目录，路径各层均不得为符号链接。允许 `/home/maintainer/cache/reviewed-build`，拒绝 `./build`、仓库内目录和 Release。SHA 取 Build 的原始 SHA256SUMS 文件摘要。覆盖参数只允许基础配置同目录下的 GA4 默认名、在其 `.env` 前加 `-` 和 1 至 8 位无前导零的正整数的版本名（如 `analytics-site-v2-ga4-2.env`），以及受限的 V5 原名。`--overlay` 和 `--from-overlay` 均在参数解析时校验，拒绝 V6 候选名、非法编号、绝对路径、穿越及其他文件名。V5 目标与 Build 或 install 不兼容。其余参数、缩写、重复项、单独的 Build 参数、越模式的写参数、host、service、identity、配置内容和强制覆盖一律禁止。

**升级已有 ACTIVE**。只有 `check` 和 `install` 可指定一次 `--from-overlay <旧 basename>`，与目标同目录、同名校验规则且必须不同。只有现有准确的已生效前驱才可切换。省略前驱不得替换引用。按[共享版本合同](PRODUCTION_RUNBOOK.md#共享版本与旧统计退役)整件校验版本、本站 GA4、CMP 和广告，要求目标与前驱的生效值可区分。V5 只允许无 Build 的盘点、ACTIVE 身份核实、作为准确前驱和原 token 的未加载撤销。V5 目标不签发 binding，不安装、不发布。升级时先用原名 verify，再对新名称带前驱和 Build 做 check，按独立批准的 binding 和相同输入 install。只有准备切换的 READY 允许带前驱。PENDING、撤销和加载后的核验只给目标名称。PENDING 时沿用旧前驱属于现场不符，check 不签发 binding，install 不作为 NO_CHANGE 接受。只给目标、按同一 Build 重新检查取得的 binding 仍可作幂等确认。已生效后原切换输入失效，不能重放。没有本次切换或撤销授权时停在只读检查。

**STDOUT_KIND**。正常处理只输出一个脱敏 JSON 对象，进度在 stderr。退出 0 且 `stop` 与上表相符才算成功。成功字段含 `locale/hostname/service/state/stop/mutation`、`pid/start`（MainPID 与内核启动时钟 ticks）、`unit/base/overlay/template/prior/reference`（分别为 unit、基础文件、覆盖文件、选定版本模板（替换标识和 CMP 前）、当前封包 SHA256SUMS、引用的整件 SHA，引用缺失为 null）、`reload`（NeedDaemonReload）、`runtime`（overlay、base、other）和 `consumers`（管理器已加载该覆盖文件的登记服务）。PENDING 另有 `build` 和 `created`（D 表示新目录，F 表示仅文件，S 表示切换已有引用）。切换的 READY、PENDING 与撤销结果另含 previous（旧 basename）、previous_overlay 和 previous_template（旧整件及模板 SHA）。reference 始终对应磁盘上的实际引用，consumers 只列目标版本。只有带 Build 的 check 返回 binding，只有新安装成功返回 token。参数错误退出 2，在读取站点、传输和写入前拒绝，诊断在 stderr，stdout 为空。实际 Build、站点身份或现场状态等运行错误退出 1，`stop=FAILED`、`reason` 和 `mutation=none|unknown`，已取得可信源站响应时附站点和模板身份。none 只说明本次请求。任何非零退出、缺失、截断或矛盾都不能按成功消费。

**CURRENTNESS_CHECK / PRIOR_OR_CAS / CONCURRENT_MUTATION_BEHAVIOR**。复用 production identity、Go policy publication、Build 的 release-contract check --current（含 locale、origin、SHA、披露与撤回入口、共享清单）及现有 schema 2/3 live predecessor 检查。比较实际 unit、drop-in 顺序、配置身份与字节、文件类型与权限、PID、启动时间、exe、进程环境、boot 和管理器代次。binding 还绑定其他 live 服务的磁盘 unit、基础 drop-in 和覆盖引用身份。签发前、锁内复验、写入前 CAS、首发及部署检查均按[全局重载窗口](PRODUCTION_RUNBOOK.md#站点级统计引用)拒绝未批准的 `service.d` 类型级配置和连字符前缀目录，旧 binding 不豁免。不能把相同内容当作撤销权。以路径不存在表达新增前提。切换还须逐项核对原覆盖字节、原模板、旧进程实际环境和前驱引用。写操作使用已有 systemd 目录上的非阻塞 flock 和目标 deployment_lock 独占目录，拒绝资产锁、其他站点待重载和不明暂存。锁内复验、提交前 CAS、同文件系统 renameat2 新增无覆盖或原子交换、fsync、读回、释放本人锁后复验。切换归档以新引用 inode 定位，PENDING 绑定旧配置与旧引用的设备、inode、mode、属主、链接数、大小、mtime 和 SHA（交换改变 ctime），撤销 token 还绑定交换后的现场。管理器所载版本与磁盘版本不一致时，仅允许本次可验证 PENDING。详细归属与异常处置见 Runbook。

**FAILURE_STOP / RECOVERY / REPLAY**。立即停止所有下游步骤。断线、超时、部分写入或未知结果仅做只读诊断，保留现场，不补写、不强制解锁、不推算 token。已证明无变更且原因解除后，重新检查并按新现场授权。配置已加载、已生效、管理器或进程身份变化时不能简单撤销。

**现有入口的附加合同**。first-production 的 infrastructure 与 deploy-production.sh 的切换阶段均在自身原 SSH 事务内串行检查全局重载影响，前者禁止 enable 隐式重载。maintenance 单站和批次仍调用同一 deploy。输入仍为各自原 sealed Release 及原有参数，无新增外部开关，stdout、currentness、prior CAS、共享依赖、幂等续接及各终态沿用 [首次上线](PRODUCTION_RUNBOOK.md#新-locale-首次生产部署) 和 [已有站点维护](PRODUCTION_RUNBOOK.md#已有-locale-日常维护部署)。

首次建 unit 及全局重载前、部署切换 current 前和健康检查后，对其他 live 服务逐站读取磁盘 unit、基础 drop-in 与覆盖引用，按 identity 比较实际声明、管理器加载路径和顺序。即使 mtime 不变也拒绝未批准的声明变化或待重载，其他服务仍可保留旧基础或 V5。目标为 live 且无覆盖引用时，要求 `NeedDaemonReload=no`、管理器与磁盘的主 unit 路径及 drop-in 顺序一致，并从主 unit 或单个基础 drop-in 核实仅有管理器所加载的必需基础 EnvironmentFile。检查失败不执行 daemon-reload 或 restart，按[全局重载窗口](PRODUCTION_RUNBOOK.md#站点级统计引用)处理暂存和锁。无覆盖时校验 GA4 基础模板、独立 CMP、publisher 和适用广告，内部 `BASE_ONLY-<摘要>` 在重启前后必须一致。live 前后、首发重启后比对管理器、磁盘与实际进程。首发另在 preflight 和 infrastructure 核验同一基础输入合同。旧基础或 V5 ACTIVE 必须先完成获批的单站 GA4 引用安装，禁止直接作为本次发布目标。仅托管的本站 PENDING 可带待重载标志，必须使用安装后新 Publish、同一 input_build_sha256 和原现场。健康检查后复核基础配置或引用与实际生效值。如切换前为 PENDING，即使应用回滚成功也输出 MUTATION_STATUS=UNKNOWN，须核实配置实际加载情况。其他异常按原 mutation 边界停下，禁止借重放旧 PASS 激活配置。
