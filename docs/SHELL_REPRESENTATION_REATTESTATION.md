# Site shell representation dependency re-attestation

这是独立的 dependency/currentness authority，**不授权 canonical representation mutation**。原 [representation successor](SHELL_REPRESENTATION_SUCCESSOR.md) receipt 与 pointer 保持 immutable。普通 `shell-representation-check` 仍按原 receipt 合同验证 exact dependencies。current selection 每次使用现行 parser 重建完整表示，遇到需授权的 contract dependency 漂移时还须验证 additive re-attestation。

## Eligibility 与绑定

schema 为 `go-learning/shell-representation-dependency-reattestation/v1`，plan schema 加 `/plan`。scope 仍是 all-locales / site-v2-shell / 一个 physical Homepage Page TU。

Preflight 从当前 exact representation pointer、content-addressed base receipt 与完整 predecessor lineage 重建。它验证原 receipt schema/self-identity/path/SHA，比较 current deterministic reconstruction 与 base 的 **全部非 dependency 字段**：source/foundation/adoption/heads/package、raw SHA、old/new ShellLanguageSource、representation identity、protected input、Page Unit、slots/roles/coordinates、released teaching bodies 均必须相同。不会通过去掉某些 prose/slot 字段来声称 equivalence。

已被合法 structured source replacement 演进的 enclosing source package 通过现有 source current registry 和 exact replacement ancestry 验证。当前 Homepage raw source、adoption/foundation、representation 及 package contract 必须一致；以已验证的历史 source head/body 重建原 source-package context 和 canonical pointer bytes，保持原 receipt 的全部 frozen fields。pointer 的实际 bytes、mode、目录及完整来源仍由 current registry guard 复验；普通未授权 pointer/source drift 继续拒绝。具体 source-owned 过渡与 current projection 见 [source replacement 合同](SOURCE_CONTENT_ADOPTION.md#已消费-structured-source-的-replacement-successor)。

`shellRepresentationParserPaths` 中已声明的 Go parser 实现 SHA 保留为 provenance。仅有这些 Go 文件的 SHA 演进时，以完整重建证明 current eligibility，preflight 返回 `base_receipt_current=true, reattestation_eligible=false`。`docs/SHELL_REPRESENTATION_SUCCESSOR.md` 属于独立 contract dependency，SHA 演进仍需 additive re-attestation。path set、mode、absence 继续校验，其它 source/adoption/foundation/manifest/head/authority dependency 漂移仍拒绝。重建输出发生 topology/content/identity 变化时，须走 representation successor。

此处 mode 继续使用 [repository-reproducible safety class](REPO_LOCAL_FROZEN_SOURCE.md#repository-reproducible-file-mode)。普通 regular file 的 0664/0644 write observation 可等价，read/execute、file type 和 path/absence 保持严格。mode-only 等价不进入 `changed_dependencies`。旧 receipt 的 `old_dependencies` 与 base envelope 仍逐字段原样绑定，self identity/physical SHA 按原 JSON 验证。`validation_inputs` 记录 checker 实现与本操作合同的 provenance。安装后继续校验它们的 path、presence 和 mode，并执行现行 checker。未发布计划仍按原合同绑定每个 input SHA。

Re-attestation receipt 冻结 base pointer path/SHA、base receipt path/SHA/identity、source authority、完整 representation、released ranges、old/current exact dependencies、逐项 changed paths/SHA/mode，以及本机制 implementation/contract 的 SHA/mode。它不包含 locale candidate、QC 或语言判断。

Immutable receipts 位于 `data/site-shell/representation-reattestations/receipts/<identity>.json`。每个 base identity 有独立 pointer `data/site-shell/representation-reattestations/current/<base-identity>.json`。重复演进绑定 exact previous receipt，lineage 无 cycle 且 depth≤32。current head 先验原始 bytes、self identity 和完整 lineage，再验当前重建、依赖路径和 mode，以及仍需 currentness 绑定的 contract SHA。

## Formal Command Contract v3

新建/contract-modified command 的第一次真实使用，按 [first-real-use gate](WORKFLOW_HANDOFF.md#formal-command-contract-v3) 在实现完成后读取 current docs → implementation → direct CLI tests；三者一致并填完 handoff 字段后才能交接 mutation。下面是稳定合同，命令示例不授权真实 apply。

所有命令以前缀 `go run -mod=readonly ./cmd/tour-i18n site-content` 执行。

| COMMAND / mode | OPERATION | INPUT_KIND | INPUT_PATH_CONTRACT | MUTATION_EXPECTATION | STDOUT / SUCCESS_STOP |
| --- | --- | --- | --- | --- | --- |
| `shell-representation-reattest` | prospective-preflight | current installed authority（无 input flag） | none | none | plain `ShellRepresentationReattestationPlan`；停止于审阅 |
| `shell-representation-reattest --input <plan> --input-sha256 <sha>` | plan-inspection | re-attestation plan | repository-relative | none | `{plan,already_current,applied,mutation}`；停止于 inspection |
| 同一 input 加 `--apply --prior-pointer-sha256 <plan.prior_pointer_sha256>` | apply | re-attestation plan | repository-relative | known；publication 不明时 unknown | 同一 result wrapper；停止并交还 Coordinator，不开始语言 lifecycle |

CLI 无 `--locale`、`--package`、`--source`、`--parser`、`--output`、`--record` 或 `--prior-identity`；scope/base 从 exact current authority 推导。未知 flags/positional args 拒绝。无 input 时禁止任何其它 flag；有 input 必填 exact file `--input-sha256`，只在 apply 时允许且必须提供 prior-pointer flag。input 不能是 base plan、successor receipt 或 semantic review。

合法 input：`evidence/shell-dependency-plan.json`；非法 input：`/home/user/repo/evidence/shell-dependency-plan.json`，即使 absolute path 位于 repository 内仍拒绝。preflight stdout 可以先只读保存到 `/tmp`；由维护者另行授权落地为新的 repository-relative evidence、计算 exact SHA，不覆盖旧 plan。

Plan 包含 authority、planned receipt、current path、prior pointer SHA、eligibility/base-current 状态、`state=generation-required` 与 plan identity。authority 的 `changed_dependencies` 给 old/current Reference 与 mode；representation/source 均是 exact invariant，因此没有伪造的“representation changed”授权字段。

## CAS、idempotence 与 recovery

apply 绑定 exact plan file SHA 与 exact prior re-attestation pointer SHA（absence=SHA256(empty)，不是空字符串），同时由 plan 绑定 immutable base pointer SHA。shared `data/.glossary-corpus.lock` 排他锁下重新验证全部 authority/dependencies，使用第二独立 graph 在提交前复验，并执行 aggregate mutation guard。base successor pointer/receipt 不在写入集合内。

先保存 immutable receipt 并 fsync directory，再准备/fsync pointer temp；pending marker `data/.shell-representation-reattestation-pending` 绑定 input plan、prior、current path、result。再次 guard/CAS 后 atomic rename 新 pointer、fsync、verify installed bytes，最后删除 owned pending/lock。跨 invocation 的 preflight→apply 比较 repository mode class；bytes、mode class、absence、directory、pointer 或 source drift 均失败。单一 invocation 内 guard 对其观察到的实际 mode 仍严格复验，不因 write-bit compatibility 忽略并发 chmod。

同一 base 和 contract 依赖已 current 时，不创建第二 receipt。新 preflight 要求检查原 exact plan。对已安装的原 plan，inspection 检查完整原计划、原 receipt 和当前 eligibility，并返回 `already_current=true, applied=false, mutation=none`。原计划的 apply replay 同样为 no-op。未发布计划仍要求所有依赖 SHA 及 prior pointer CAS 一致。`base_receipt_current=true` 的计划不可 apply。

Byte-identical immutable receipt 可以复用，不覆盖不同 bytes/identity。提交前留下的 exact orphan receipt inert；无 pending/lock 且 prior 未变、原 plan 仍 exact current 时，只有维护者另行明确授权才可重试。pending/lock 或 durability/rename 结果不明即 `mutation=unknown`，保留 marker/lock，停止 diagnosis；没有自动 repair/delete/replay。stale prior、tamper、missing/ambiguous lineage 或 representation/source drift 一律停止，不 fallback 到 current parser 的新 topology。

## Current selection 与下游

当前 parser 每次完整重建 **同一个** base representation。只有需要 re-attestation 的 contract SHA 演进才使用 additive authority。Generation representation context 在使用该证明时绑定 re-attestation pointer/receipt。每次 invocation 都重读依赖并保留同次调用的磁盘复核。

Page Unit、protected input 与旧 successor identity 均不变；恢复的 Unit 仍是 `generation-required`，不继承旧 Page A。后续仍需正式 Generation → validation → Independent QC → A-only finalization。re-attestation 不产生语言 output、review、authorization、closure 或 activation。

`RepresentationSemanticReview` 和 `RepresentationReconciliation` 仍遵守各自的 scope。Canonical representation 的变更继续走 representation successor。需要 re-attestation 的 contract 变更继续走本合同。
