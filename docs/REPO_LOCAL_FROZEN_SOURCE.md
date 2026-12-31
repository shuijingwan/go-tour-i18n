# Repo-local frozen source authority

当前正式来源从 [`data/site-source-manifest.json`](../data/site-source-manifest.json) 的 `adopted_projection` 读取。V2-C1 本轮接续已经完成。历史基线、采用记录和下次同步的批准边界见[上游合同](SITE_V2_ARCHITECTURE.md#10-上游来源与-v2-c1)。日常语言升级直接使用已登记来源，不重做存储迁移、ZIP 退休或 source adoption。

`_content/**` 保存仓库内源码，`locales/<locale>/**` 保存本地化内容。文件存在不代表已注册 TranslationUnit、完成 package、local coverage、canonical 或 sitemap。项目自己的 Tour renderer、project-owned 文件与显式 override 不得被 upstream copy 覆盖。

manifest逐文件记录 path、size、SHA-256、Git mode、local mode、role、upstream exact / project override / project-owned分类。override同时保存 original upstream SHA/blob与本项目 commit/blob provenance。binary按原始 bytes校验；不改LF/EOF、不转码。strict JSON、固定排序、canonical encoding/self identity、重复路径、traversal、symlink和未知角色均 fail closed。

## Repository-reproducible file mode

持久化 mode 使用 regular non-executable / executable 的 repository 安全类别，不把 Git 无法保存的 owner/group write observation 当作 source semantic identity。解释规则只投影 owner/group write bits：`0444/0464/0644/0664 → 0644`，`0555/0575/0755/0775 → 0755`。其它 read/execute pattern、world-write、setuid/setgid/sticky、symlink 和 non-regular path 均拒绝；不得简单 mask 掉全部 permission bits。read/execute bits 的改变仍 fail closed，non-executable authority 不能接受 0755。移除 read/execute 权限的 umask 不在兼容范围内。

新 manifest 的 `local_mode` 写 canonical class，已有文件不 chmod；`git_mode` 仍保留其原 Git provenance，不能拿 upstream Git mode 覆盖明确的本地 executable authority。旧 manifest/receipt 的 raw `local_mode`（例如 436/0664）、原 JSON bytes、self identity 和物理 SHA 原样验证及保留，仅在比较 filesystem currentness 时投影为相同类别。path、presence、size、SHA 和 regular/no-symlink 检查不变；这不是语言、QC 或 Production authority。

同一规则适用于 Shell/shared representation 的 `mode`，由 `internal/sourcestorage/manifest.go` 的统一解释器实现。新 representation inputs 写 canonical mode；旧 envelope 原始 identity 先验证，再对 typed mode 字段比较，不能归一化旧 JSON 或忽略 SHA。invocation-local mutation guard 继续捕获实际 mode，执行中 chmod 即使类别不变也停止；跨 checkout 的 owner/group write 变化不构成 semantic drift。解释器和合同实现的 SHA 仍由现有 dependency re-attestation boundary 绑定；修改后必须重新完成 first-real-use verification，并由维护者另行授权现有 family 的 successor publication，不自动沿用旧 checker PASS。

10个目录外 exact frozen renderer/route contract位于 `data/site-source-contracts/`，仅作 source contract reference，不编译或启动 upstream server，不接管 `/dl`、Playground、deployment或未知 routes。manifest声明的 upstream path不变，通过显式mapping找到本地文件。

### 云端隔离检出

云端若以 `umask 0077` 检出，Git 的 `100644` / `100755` 可能落为 `0600` / `0700`。此时即使 Git 状态干净，冻结源 reader 也会拒绝。先比较 `git ls-tree HEAD -- <path>`、实际 mode 和 manifest 的两种 mode。只改变当前 umask 无法恢复已有文件。

优先在任务私有目录内以 `umask 0022` 初始化新检出。若工作区已受影响，可在核实仓库和批准的干净提交后运行下例。只在子进程中设置 umask，使用任务可用临时目录，原工作区保持不变。

```sh
(
  set -eu
  src=$(git rev-parse --show-toplevel)
  rev=$(git rev-parse --verify HEAD)
  state=$(git status --porcelain --untracked-files=all)
  test -z "$state"
  tmp=$(mktemp -d)
  umask 0022
  git clone --local --no-checkout --quiet "$src" "$tmp/repo"
  git -C "$tmp/repo" switch --quiet --detach "$rev"
  cd "$tmp/repo"
  test "$(git rev-parse HEAD)" = "$rev"
  state=$(git status --porcelain --untracked-files=all)
  test -z "$state"
  printf '%s\n' "$PWD" "$rev"
  stat -c '%a %n' _content/AUTHORS.md _content/blog/8years/image2.png
)
```

两个样本分别应为 `644` 和 `755`。样本仅供诊断，仍须在该副本使用正式 reader 和对应定向测试验证实际消费范围。此副本只含指定提交，不含未提交修改，origin 指向原工作区，仅供隔离验收，不从副本推送。验收时须确认待验文件身份。不得批量 chmod、改 executable bit、改 manifest 或放宽权限检查。若仍有 SHA 或内容差异，按下文区分完整来源审计与普通 registered projection，单独报告，不能把权限恢复当作内容通过。

## 离线迁移与检查

以下是最初存储迁移与退休检查的命令边界。前两条只适用于尚未迁移的原始基线。已采用新提交的仓库按[版本接续](#现有-source-authority-的版本接续)和文末 `source-check` 输出合同检查。普通 registered projection 与完整来源审计分开。

```sh
go run -mod=readonly ./cmd/tour-i18n site-content source-migrate --website-root "$HOME/code/go-website-upstream"
go run -mod=readonly ./cmd/tour-i18n site-content source-migrate --website-root "$HOME/code/go-website-upstream" --apply
go run -mod=readonly ./cmd/tour-i18n site-content source-check
go run -mod=readonly ./cmd/tour-i18n site-content source-retirement-check
```

迁移只读取 exact commit Git objects，先检查全部碰撞。same bytes安全保留；明确override必须与已提交HEAD bytes相同；未知差异停止。apply仅exclusive安装缺失文件，最后发布manifest；已有文件不覆盖。pending migration marker阻止current source reader。失败rollback仅移除本次新文件；无法完整rollback或进程中断则保留marker并报告mutation=unknown，不盲目重放。

current-check、PackageDocuments与RedirectContracts使用repo-local manifest及实际采用的source，不依赖仓库外checkout。完整adoption checker检查全部文件；package freshness只消费registered closure，不绑定整个mirror或manifestaggregate identity。无关mirror bytes漂移由完整integrity checker报告，不自动撤销未消费它们的package语言成果。

已采用 Content Scope 的普通 registered source projection 验证原 immutable scope、manifest provenance、registry，以及 Page、Example、data、frozen upstream asset 和全部 source dependencies 的 exact source bytes。登记为 repository asset 的 project-runtime（project-owned/override）以及既有 Tour Surface first-party presentation inventory 的实际 bytes 由 current Surface 和 delivery 消费者验证；其登记 SHA 保留已采用版本的 provenance。普通 projection 仍验证登记路径存在、regular/no-symlink、repository mode 及 manifest/Scope 身份，invocation guard 继续绑定本次实际 bytes。合法呈现修改无需重放 source adoption 才能继续独立语言工作。完整 `source-check`、显式 source successor 的 CAS 和历史 immutable evidence 继续验证各自绑定的 exact bytes。

初始存储迁移时，旧80-file inventory、直接dependency和3个contract组成原100-entry registered subset。manifest绑定其原path集合与原ZIPdigest；当时的 reader 从本地exact bytes在内存重建原deterministic encoding，并要求SHA完全一致。这是storage equivalence proof，不是新source或Reviewer PASS；原global JSON、package identities、65 locale sparse completion和历史receipts均保持byte-exact。旧fixture未迁移时保留原reader；已采用contract却缺manifest不能fallback。

## ZIP退休边界

仍引用 `data/site-content-sources.zip` 的历史 corpus 保留原 path/SHA。`go-learning/source-storage-compatibility/v1` 只证明物理存储承接，不能证明语言质量、coverage、completion 或 Reviewer PASS。当前已接续投影不依赖原位置存在 ZIP。原 ZIP 表达按登记 SHA 在 `data/site-source-history/` 中保留。

proof位于`data/source-storage-compatibility/<old-zip-sha256>/<proof-identity>.json`。它绑定原ZIP path/SHA、实际消费它的current/history corpus文件path/SHA及semantic identity、每个corpus的exact required entry set、逐entry old/new path/SHA/role、current manifest文件SHA及self identity和`byte-exact`结果。entry集合严格等于corpus requirements的union；不消费的其他ZIP entries不成为glossary dependency。路径只接受直接、无歧义的registered upstream-exact Page/data映射。严格JSON、canonical encoding、self-address、排序、重复、traversal、symlink、未知role及任何不等字节均fail closed。

`site-content source-storage-compatibility [--apply]`只从仍存在且SHA完全一致的旧ZIP建立proof；不从current source自行声称历史等价。相同输入产生相同proof，apply只写immutable新artifact。机器storage reader位于`internal/sourcestorage`，供两个corpus consumer共享。

ZIP仍存在时，原physical SHA gate优先；所有已有proof还必须与旧ZIP中的逐entry bytes一致。旧manifest proof不能授权退休。ZIP不存在时，只有exact匹配实际corpus path/SHA、semantic identity及完整entry set的strict current proof才能解析；缺proof、manifest stale、bytes改变或多个匹配都拒绝。禁止按同名文件fallback。archived corpus验证自己的binding及原有source refs，不依赖later current corpus文件bytes。

`source-retirement-check`检查完整repo-local adoption、原registered subset/global identity、所有current/history corpus的current proof和current projection；未覆盖返回`ZIP_RETIREMENT_BLOCKED`。它不删除ZIP。真正删除前必须先通过隔离ZIP-absent测试：current/history loader、逐context/contributor identity、Unified Glossary Review、package/global identity及65 sparse completion均不变；删除后再运行同一focused verification。proof不会触发glossary refresh或新的Review，corpus的semantic identity算法不变。其他source references仍使用原physical hash gate。

退休资格检查与退休后的 representation currentness 分开：checker 使用既有 source-level global 重建及 current source adoption/membership 校验，corpus projection 也依赖 source authority，不先套用 downstream Shell representation envelope。因此，即使 Shell historical base 冻结 ZIP `absent=true`，仍可在 physical ZIP 存在时检查其 exact SHA、完整 required entry set、current manifest/self identity 和 current/history corpus proof；ZIP 不存在时仍须同一 exact proof。corrupt ZIP 不得被 proof 替代，missing/stale/ambiguous proof、source/corpus drift 均 fail closed。普通 `LoadCurrent` 与 Shell currentness 继续严格验证 path/mode/presence，退休 checker 的 `READY` 不表示 representation、语言或上线 gate 已通过，也不授权删除或 publication。此 dependency/currentness 边界变更使旧 formal CLI verification 失效；维护者须在首次真实使用前依次复核 current docs、implementation、direct CLI contract tests 并完成 Formal Command Contract v3，之后才能另行执行 readonly retirement check。

## 现有 source authority 的版本接续

`data/site-source-manifest.json` 的 `adopted_projection` 已生效。其中的 `predecessor_manifest` 绑定发布前的完整文件 SHA，`content_scope` 指向当前已合并的 Content Scope，`source_changed_units` 保存 stable index、route、前后 Unit ID 及 source SHA。manifest 的 `upstream_commit` 记录本次选定的官方提交。逐文件的 `source_commit` 记录实际采用的 upstream blob 所属提交，旧 upstream 行未填写该字段时仍指向最初 BASE，不能一律套用顶层提交。本站保留的 override 使用其项目 commit/blob，批准的路径范围决定采用哪些文件。

`data/site-content-scope.json` 保留最初的历史 authority。[当前 reader](../internal/sitecontent/scope.go) 先按 [adopted scope](../internal/sitecontent/source_projection.go) 读取已合并的 scope，核对 manifest commit、registry 的路径与 SHA、登记的源及依赖，再处理 Structured source 接续和 Shell 表示。无需重放前驱 manifest 或再次合并历史 membership。历史 reader 按原 SHA 从 `data/site-source-history/` 解析需要的字节。首次接续保存与旧登记 SHA 完全一致的原 ZIP 表达，后续 current reader 不重建该 ZIP。历史 package 读取依据旧 package identity，必要时消费被替换的源文件字节；Shared Surface 和 Release 继续绑定自己的 source scope。Source 接续不会自动批准 glossary、语言、SEO、Surface、activation 或 Production。

| 合同 | `site-content source-successor` |
| --- | --- |
| 操作 | 默认只读预检。`--apply` 在现有 source mutation marker 内发布 repo-local source projection、相关 Tour catalog 和机器 corpus projection。 |
| 输入 | `--website-root` 为独立本地 Git 仓库绝对路径，`--target` 为完整 Git commit，`--prior-sha256` 为现行 manifest 的文件 SHA-256。逐个提供已批准的仓库相对 `--path`，重复路径拒绝。只读 Git objects。 |
| 写入许可 | `--apply` 必须同时提供 `--expect-manifest`，值为独立预检输出的 `manifest_identity`。只读预检拒绝该参数。实际执行需维护者另行批准。 |
| 输出 | JSON，包含 `predecessor_manifest`、`target`、`paths`、`current_content_scope`、`manifest_identity`、`source_changed_units`、`retained_project_overrides`、`mutation`。预检终态为 `none`，成功发布终态为 `applied`。 |
| CAS 与停止点 | 前驱 SHA、目标祖先关系、exact Git blob、source membership、stable order、输入字节或计划 identity 漂移即停止。正式 marker 已存在或回滚终态不确定时保留现场。已采用的 target 必须重新制定下一次计划。 |
| 下阶段 | 重新核对 current source 与 corpus，在现有 glossary review、Generation、Independent QC、Closure、Surface、activation 和发布合同下继续；仅调度实际受影响范围。 |

官方 upstream 接续范围覆盖已登记 Learn/Docs Markdown Page、Tour article 与不改变 eligible Example 集合的源文件，以及已有 Homepage 公司元数据。新增、移动或删除正式 Page、调整共享资源集合继续走各自的正式合同。首次真实使用前需要完成 [Formal Command Contract v3](WORKFLOW_HANDOFF.md#formal-command-contract-v3)。

### 已采用 source projection 的项目 Tour 文案和呈现维护

同一 `site-content source-successor` 支持项目 source 维护模式。它复用现行 manifest、source history、corpus 与 publication owner，保留官方 upstream commit、已登记 Content Scope、stable Page registry 与 source Unit mapping。适用于已登记的 Tour first-party JS/template/partial、共享 `_content/js/playground.js` 的项目 override/owned source，`internal/tour/ui/en.json` 的新增 key 或已有 kind 内的文案修改，以及已完成当前独立审核的 `data/course-seo/source-descriptions.json`。尚无项目 override 许可的 upstream 文件、Page/Example、资源集合、删除 UI key 或改变已有 key 的 kind 不属于此模式。

| Formal Command Contract | 项目维护模式 |
| --- | --- |
| COMMAND / OPERATION | `site-content source-successor`，以 `--project-base` 选择项目维护。默认 readonly preflight，`--apply` 发布 source/corpus 登记。只变更英文语料来源时，可在预检与 apply 中同时指定 `--corpus-only`，保持原 manifest。 |
| INPUT_KIND / PATH | 已提交项目 Git objects，现行 source manifest 与 corpus。使用完整 repository-relative `--path`（可重复），例如 `_content/tour/template/action.tmpl`、`internal/tour/ui/en.json`；须精确等于两个项目提交在 Tour、共享 Playground、英文 UI 和原生 Course 英文描述范围内的完整 diff。绝对路径（例如 `/_content/tour/template/action.tmpl`）、非登记范围、重复路径拒绝。 |
| REQUIRED_FLAGS | `--project-base <维护前项目完整 commit>`、`--target <已提交项目 HEAD 完整 commit>`、`--prior-sha256 <现行 manifest 文件 SHA>`、`--prior-corpus-sha256 <现行 corpus 文件 SHA>`、全部明确受影响的 `--path`。apply 另需 `--apply --expect-manifest <preflight manifest_identity> --expect-corpus <preflight corpus_sha256>`。 |
| FORBIDDEN_FLAGS | `--website-root`，readonly 时的 `--expect-manifest` / `--expect-corpus`，以及未登记范围的输入。upstream 模式禁止项目 corpus pins 及 `--corpus-only`。仅登记语料时禁止同时变更 Tour 呈现或共享 Playground。 |
| STDOUT | 原 result JSON 字段，项目模式增加 `project_base`、`prior_corpus_sha256`、`corpus_sha256`。`target` 为项目提交，`source_changed_units=[]`，`current_content_scope` 为同一原 scope，`retained_project_overrides` 为本次登记的项目呈现文件。 |
| MUTATION | preflight `none`。apply `applied` 只登记 manifest、必要 corpus 及 exact predecessor history；选定 source 文件已经是提交后的实际 bytes，作为 CAS 输入，保持原位。`--corpus-only` 只安装 corpus 与不可变历史，返回原 `manifest_identity`，不替换 manifest。 |
| CURRENTNESS / CAS | exact 当前 manifest/corpus SHA、target=项目 HEAD、base 为 target 祖先、Git blob 与 mode、选定源文件和完整当前注册 presentation 输入、原 Content Scope/Page registry/Catalog、原 corpus 物理引用、terminology、各受影响英文来源的原 contributor exact-set。Course 描述还要满足当前 Catalog 的完整校验和独立 source review。apply 重算 plan，要求两个预期结果 pin 一致。现有 source lock、安装前 bytes/mode CAS、安装后验证与 rollback 合同继续适用。 |
| IDEMPOTENCE / RECOVERY | 重复 readonly 预检同输入确定性。apply 后原 prior 不再有效，拒绝 replay；有新项目变更才从新 predecessor 建立下一 plan。失败且 `mutation=none` 可诊断后重新预检；pending marker 或 rollback/终态不确定时保留现场，禁止盲重放。 |
| SUCCESS_STOP / FAILURE_STOP | preflight 停在实际登记授权之前；apply 后执行当前 source/corpus 检查，停止于语言审核前。任一 gate 失败不进入后续 Generation/Surface。 |

只登记英文语料的 `--corpus-only` 要求完整 diff 限于英文 UI 或原生 Course 英文描述，可同时登记两者。它沿用上表的所有路径、前驱、提交和双重结果 pin。在两个提交之前已有的合法呈现变更，按 ordinary registered source projection 的职责验证。对该 projection 中由 Surface 负责的呈现文件，逐项核对项目 target 的 Git blob、mode 和工作树实际文件，加入安装前后 CAS。它不登记或批准任何呈现版本，不改变 override 范围，也不能混入两个提交间的呈现变更。缺少该选项时仍按原合同核对登记的 runtime 字节。

原生 Course 英文描述更新沿用同一个项目模式。先按 [Course SEO 的完整审核](COURSE_SEO_METADATA.md#canonical-source-description-人工审核-authority) 确认新的来源和审核证据，再由维护者固定项目提交。必须显式列出 `--path data/course-seo/source-descriptions.json`。该参数不能指向 locale 本地化结果、Page SEO 或审核文件。原已登记的描述必须与指定项目 base 中的 Git blob、原 corpus 来源 SHA 和每个 `seo:` contributor 的原投影都一致。允许前驱描述引用前一版 Page SHA。新描述必须完整匹配当前 Page 来源、顺序和路由，不能借此修改 Page 集合或换用其它 schema。

[英文增量组装](COURSE_SEO_METADATA.md#已登记英文描述的增量维护)复用 source successor 按原始 SHA 归档的 Tour section 和前驱审核。上游接续不会代写英文 description。项目登记仍要求完整新资产的当前独立审核，源码或正文变化的 Page 必须有晚于前驱的真实生成。跨多次 invocation 的混合资产还要验证旧完整审核，原样复用的 Page 禁止改写 generation。不得在两个项目提交间混入未经选择的项目来源或其他 locale 的在制成果。登记前原 corpus SHA 取自旧登记文件，前驱英文 SHA 取自项目 base，两者用途不同。

若独立审核失败，按[精确修订合同](COURSE_SEO_METADATA.md#共享英文独立审核失败后的精确修订)处理。期间 HEAD 保留已登记英文与 corpus，工作树候选尚不可登记。连续修订不产生项目 successor。只有最终完整审核通过、记录并核对之后，才从原登记版本接续到最终获批资产。

新旧英文正文的术语投影相同时，原文件及旧 corpus 仍按各自 SHA 归档，新 corpus 文件重新绑定物理来源，语义 identity 保持不变。若描述正文改变了术语投影，旧 unified receipt 即失去当前资格。此时停止在独立完整术语审核前，再按受影响范围重新评估各 locale。登记不授予 locale 描述、语言资格或 Surface 审核。登记后必须通过普通 registered source projection 和 `corpus-check`。完整来源维护仍须独立通过 `source-check`。该检查会报告已登记呈现字节与工作树的差异，仅登记语料不修复这种差异，也不能用来宣称完整来源检查通过。

项目维护前后的代码由维护者按既有 Git 合同提交。项目模式对旧 bytes 的证明来自已登记 SHA 与指定 predecessor Git blob 的精确匹配，源文件原始 upstream provenance 保留；新项目 override 绑定项目 target commit/blob。显式登记操作精确验证新 runtime bytes 并保存 provenance，Scope 继续约束原路径、role、依赖和 TU，用户可见组合由 current Surface 和 sealed release 验证。普通 registered source projection 按上述职责边界读取源内容。涉及 English UI 时，只用既有 UI contributor projector 重投影该资产，保留其他 contributor 与 scope refs；真正的 corpus 语义变化使旧 full Unified Glossary Review non-current。旧 corpus 和 English UI 原始 bytes 归档后仍可按各自原 SHA 读取。仅呈现工程变更且 English UI bytes 相同，corpus 不发生语义变化。所有历史语言证据仍按其原 identity 保留。

### 共享英文文案质量维护与共同登记

1. **先定责任和范围。** 保留发现证据、输入身份与历史 PASS。按[上游原文与本地质量责任](WORKFLOW_HANDOFF.md#上游原文与本地质量责任)核对冻结来源、引入历史、当前渲染、相邻内容及链接落点。原文沿用、项目重组和本地翻译分开判断。Coordinator 裁定项目责任并逐项授权，争议项暂停，严重发布风险上报。发现报告不替代新的独立审核。
2. **先收口 Course SEO。** 若有此项，按[共享英文维护入口选择](COURSE_SEO_METADATA.md#共享英文维护入口选择)完成真实生成、安装、检查、全量独立审核、记录和核对。期间保持登记 HEAD、corpus 和英文 UI 不动。待审 SEO 只在该 owner 的候选路径核验。提前安装 UI 会使其它 contributor 校验失败。审核再次失败仍在同一登记前驱下修订，禁止先提交候选或绕过 stale。
3. **再安装英文 UI。** 可提前在仓库外准备。共享英文 Generation 读取完整登记 catalog、真实消费上下文与获批 finding，输出只修改指定既有 key 的完整 `internal/tour/ui/en.json`。未参与生成的独立 Reviewer 对照完整 catalog、逐项差异、组合与实际使用范围审核，按既有 Markdown 交接记录原件、输入和输出 SHA、范围与结论。失败退回 Generation，保留原证据。UI 无 Course 审核 gate，不得代签 locale Surface。仅 UI 维护时省去上一步的修订，已有英文 SEO 仍须有效。
4. **维护者安装与核对。** 核对原件仍为已登记 Git blob，核对交付 SHA 与完整差异。仅允许获批文本变化，语言、key 全集、kind、其它消息、占位符、受保护标签顺序与链接保持不变。新增 key 另行授权。沿现有完整文件直接安装方式，在普通文件真实目录内暂存、复核字节和原件后同目录原子替换，复查 SHA 与 diff。项目预检用正式 English reader 解析完整新旧 catalog，并对既有项检查 kind、rich 标签与链接和占位符。精确文本授权由 Coordinator 和维护者对照 diff 确认，禁止用机器通过扩大范围。任一不符停止，不覆盖其它修改。
5. **一次登记。** 在候选安装前保留含原登记的项目 base。两项都合格后再固定一个 target，提交范围仅含本次共享来源和必要新审核证据。按[项目模式](#已采用-source-projection-的项目-tour-文案和呈现维护)用 `--corpus-only`，每项变化各传一个 `--path`，只维护一项则只列该项。预检、核对完整 diff 和两项预期结果、apply、复核、保存登记 checkpoint 依次进行。禁止在未登记间隙消费旧 corpus 或提前开展 locale 工作。缺项、漂移、结果不明即停，保留现场查证。
6. **逐 locale 恢复。** 遵循[共享来源先收口](SITE_V2_WORKFLOW.md#共享来源先收口)，比较各自可信版本以来的累计变化。语义变化先重获完整 Unified Review。按 owner 核对 UI、Compatibility、TU 当前授权与 Course SEO，依赖变化后复核，再导出当前 Surface 包独立审核。既有 Finalization、候选及已发布版本保留，按实际受影响范围维护。不得仅因共享文案更新重做全部 TU 或将一次性历史复评套入常规升级。

已接续版本的 `source-check` 输出 `manifest_identity`、`current_global_identity` 和 `upstream_commit`。初始 BASE 保留原输出合同。
