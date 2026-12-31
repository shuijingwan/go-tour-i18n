# 正式阶段交接合同

全项目执行共同遵守[共享翻译单元生命周期与五角色协作](SHARED_TRANSLATION_UNIT_LIFECYCLE.md)：所有内容表面复用同一生命周期；页面差异限于适配器；传输安全与逐单元机器校验分层；优先复用可信成果并走 current normal path，中文说明，交接只给一个执行者、动作和停止条件。本文中 Tour 的 present / Example 细节属于 Tour 适配边界，不另建 Learn/Docs 状态机。完整首轮、兼容批次及集中修订按共享生命周期调度。角色与工具分工不替代任何正式 machine authority 或语言质量 gate。

本合同适用于 Generation role/session、Reviewer role/session 和具备仓库终端能力的当前 AI execution environment。它统一阶段完成、失败与人工 handoff 的最终回复；不新增持久化状态，不替代 machine gate，也不扩大 AI 权限。

## Codex 主导工程与总体授权

**Coordinator / Architecture** 主导产品目标、架构原则、总体工程授权、重大决策、交付优先级与最终验收。复杂共享架构、CLI、schema、保护与还原、性能、跨模块及共享生命周期工程，默认由维护者明确总体目标、架构原则、授权范围和验收条件后交 Codex 连续实施。单一、独立且边界明确的问题仍可按单 blocker 授权。Coordinator 复用 Codex 的调查、方案和验收证据，不默认通过 RDC 逐个定位工程阻断、预设实现或反复交付局部修复授权。

**Codex Repository Engineering** 在总体授权内自主完成根因与共同职责分析、技术方案选择、Complexity Reassessment / Route Convergence、系统性减法重构、相关阻断修复、必要规范和 targeted tests、性能分析与必要优化，以及完整工程验收。凡为当前目标和验收所必需、符合现有架构原则的工程阻断，即使涉及不同模块或多个根因，也在总体授权内收敛，不逐项申请修复授权。新任务和超出总体授权的能力仍按 [Infrastructure Admission](#infrastructure-admission-gate-与-one-off-capability-rule) 论证及授权。额度充足不扩大范围。

工程优先删除重复约束、统一共享职责并复用现有生命周期、机器证明与可信成果，不为单个文件、locale、历史版本或偶然失败建立特例，不默认引入 schema、authority、checkpoint、bridge、wrapper、平行状态机或 generalized recovery。按下述 Historical PASS First、Complexity Reassessment 与 Route Convergence 做技术决策。验收覆盖获批目标的真实产品路径、必要下游消费、连续合法 successor、正常增量回归与非法输入拒绝，局部 PASS 不代表整体 PASS。

已授权工程可执行必要的隔离 machine workflow 与明确标记的 engineering fixture，验证相关产品前置条件和下游合同；不得以 fixture 代替真实语言判断或作为正式质量/发布证据。真实 Generation、Independent Reviewer 和 Maintainer Local terminal 的职责、正式生命周期 mutation 授权、Mandatory Preflight、Formal Command Contract v3、currentness/质量/安全 gate、不可变历史证据、Git 隔离、本机资源保护与最小必要测试原则保持不变。正式语言 mutation、Activation、正式 Build、Publish、Production 和这些工作的 Git 检查点由维护者本地执行。遇到必须交回的决策缺口按下述 Complexity Reassessment 处理。

## 执行位置与 GitHub 双向同步

### 交接时指定工作位置

Coordinator 按[共享五角色配置](SHARED_TRANSLATION_UNIT_LIFECYCLE.md#五角色与执行成本)给出一个执行者、动作和停止条件。发给 Codex 的任务分别写明工作位置、角色和模型。工程开发、修复或独立工程审计默认使用以下任务头，并附批准的仓库、完整基线 SHA、读写边界和验收范围。

```text
执行位置=云端
云端环境=go-tour-i18n
ROLE=Codex Repository Engineering
MODEL=GPT-6.3 Astra
EFFORT=xhigh
```

正式语言生成任务默认使用以下任务头，并交接正式 current Bundle、本机路径和隔离 staging。

```text
执行位置=此计算机
ROLE=Language Generation
MODEL=GPT-6.2 Sol
EFFORT=xhigh
```

维护者机械操作写明「本地终端」，生产服务器排障、操作和部署写明「维护者本机发起的本地 SSH」，独立语言审核写明「独立 ChatGPT Work」。云端不得获取或保存生产服务器凭据。任务头用于调度，正式语言身份以实际 invocation 为准。保留原 provider、模型、reasoning 和 provenance，切换工程位置本身不触发重译或重审。

### 同步顺序与写入边界

本地与 Codex Cloud 视为两台独立开发电脑，工作目录、运行环境、临时文件、缓存和计算资源各自独立。GitHub 的 `shuijingwan/go-tour-i18n` 是统一中转站。通过已提交的 Git 版本同步正式代码、文档、翻译资产与持久化审核证据。同一仓库串行写入，交接时释放写入权，同一时间只有一方获准写入。不同仓库可独立工作。

1. 维护者在本地完成正式语言阶段，按[精确审阅合同](DETERMINISTIC_STAGE_COMMANDS.md#git-候选路径与精确审阅)暂存、提交并推送。正式语言资产、正式审核证据及生产相关 Git 检查点始终归本地终端。
2. 云端开始工程前同步获批的 GitHub `main` 基线。已授权的工程开发和修复验收通过后，云端可精确暂存、独立提交并直接 fast-forward 推送 `main`。纯独立工程审计默认只读。工程授权不包含正式语言写入、Activation、生产服务器或部署权限。
3. 本地继续工作前按已核实的远端完整 SHA 安全快进。复用同一输入和实现下完整有效的云端验收。输入、消费路径或证据有变化时，仅补验受影响范围。

切换前核对实际仓库与 origin 的读取和推送目标、当前分支、HEAD、工作树（含未跟踪文件）、暂存区、获批远端基线、待提交文件及待推送提交范围。核对时不得披露凭据。同步端须干净且没有未交接的提交。出现 dirty、staged、冲突、远端漂移或归属不明时，先停止相关写入，查明归属和影响。禁止覆盖其他会话修改、自动合并未经审核的提交、盲目 rebase、force push、`git reset --hard` 和 `git clean`。

本地在已确认的 `main` 上优先执行 `git pull --ff-only origin main`。若需在移动 HEAD 前严格锁定目标，也可先 fetch，核对后只快进至批准的对象。下例要求按交接单预先设置 `approved` 为完整目标 SHA，并已核对仓库与 origin。

```sh
(
  set -eu
  test "$(git branch --show-current)" = main
  state=$(git status --porcelain --untracked-files=all)
  test -z "$state"
  git fetch --no-tags origin refs/heads/main:refs/remotes/origin/main
  test "$(git rev-parse refs/remotes/origin/main)" = "${approved:?}"
  git merge-base --is-ancestor HEAD "$approved"
  git merge --ff-only "$approved"
  test "$(git rev-parse HEAD)" = "$approved"
  git status --short --branch
  git branch -vv
)
```

两种路径完成后都要核实完整目标 SHA、当前分支、工作树、暂存区和远端跟踪状态。推送端逐项审阅新增文件、内容与 mode，仅暂存已核准路径，禁止 `git add -A` 和 `git add .`。检查 staged diff 并运行 `git diff --cached --check`。不得提交凭据、临时测试资产、私有缓存、临时日志或 staging。

推送前用 `git ls-remote --exit-code origin refs/heads/main` 核实实际远端仍为批准的起点，确认该起点是已验收 HEAD 的祖先，复核区间内每个提交和最终文件身份。只将已核准的范围快进到 `main`。推送后再查实际远端，完整 SHA 一致才交接。返回异常或结果未知时先只读查询实际 SHA。已到达目标则直接复用，无法确认或不一致则保留本地提交、查明原因，禁止盲目重复提交或推送。

正常同步省去 Git Patch 导出、附件下载、跨环境传递和重新应用，无需专为同步建 PR 或长期开发分支。正式 Generation Bundle、Reviewer ZIP、语言交付文件及必要的 Result ZIP 仍按原合同传递，逐项校验身份和 CURRENT。

### 环境与验收范围

云端使用任务自身运行环境和可用临时目录，按[冻结源检出规则](REPO_LOCAL_FROZEN_SOURCE.md#云端隔离检出)准备工程输入，无需复刻维护者的 Ubuntu 路径、SSD 或硬件。直接相关定向测试和必要隔离验收随工程执行。大型工程回归和集成测试仅在明确授权后优先云端执行，换位置不扩大测试授权。云端能力不足、资源受限或确有本机依赖时，经协调后可回退到本地工程环境。

正式生命周期、正式生产验证及本机专属操作留在本地。保留维护者的 `$HOME/下载/`、SSD 临时路径 `$HOME/.cache/go-tour-i18n/tmp/`、TMPDIR/GOTMPDIR、Swap、ZRAM 和 OOM 保护。生产 SSH socket 沿用[生产手册](PRODUCTION_RUNBOOK.md)的独立私有短目录规则。

## 上游原文与本地质量责任

**先判归属，再评级或授权修订。** 所有 locale、所有内容表面共用本节。逐项核对实际作者与来源、冻结的 exact canonical source、current candidate、完整上下文、当前 glossary 和正式目标语言规范（含 locale policy）。明确原文已有何问题、项目引入或扩大了什么、目标语言另有何义务。字节相同仍须审核，措辞不同也不能单独证明错译。

| 归属 | 判断与处理 |
| --- | --- |
| 官方上游 | 官方原有的技术事实或表述、教学结论、示例、歧义或不一致、链接与内容，以及语法、拼写、标点问题，均按同一标准判断。候选忠实传达原意，未新增、扩大或改变问题，且无独立本地化义务时，只列上游反馈候选。不得仅据此降为 B/C/D、提出本地 finding 或要求各语言重复修正。 |
| 本地翻译 | 新增技术错误，错译、漏译、多译，改变或扩大原意，把歧义断定成单一技术结论，违反目标语言语法、拼写、标点、自然表达、术语或地区规范，以及损坏代码、标识符、链接、markup、占位符或保护结构，均由项目负责。两类问题并存时拆分，只把本地缺陷交给对应 owner 修订。 |
| 项目自有内容 | 按来源逐项区分 UI、导航、站点说明、SEO 和其他文案。项目编写、生成、改写或维护时引入的问题由项目负责，包括 canonical English Course SEO 等英文摘要和描述，须按对应合同核实技术准确性并独立审核。共享描述有误应交共享 owner，禁止在 locale 中私改其含义。 |

英语地区变体（含 en-GB）须落实地区拼写、词汇、表达及正式 policy。通用英文已有的语言和技术问题按上表判断，地区化不承担全文校对、技术编辑或内容重写。非英语翻译须用目标语言正确自然的语法、拼写和标点，无须复制英语形式错误。自然转换表达时仍须保持官方技术事实、教学结论、示例要求和实质含义。

- **Generation** 在首译、重试及精确修订中都不得主动纠正官方内容。只修获授权的本地缺陷，同类扫描也不得夹带上游修改。发现上游问题通过既有交接单列位置、原文依据和影响，不写入译文或机器输出。已有正式 finding 涉及归属争议时，保留原件，停止争议项并交回，不自行撤销、改判或越权执行。
- **Independent Reviewer** 在普通 QC、re-QC、完整独立复评以及术语、SEO 和 Surface 审核中，按各阶段范围逐项完整判断，保留逐 Unit 审核、同类缺陷检查与修订闭环。只将项目负责的缺陷写入对应的正式 finding。上游反馈候选在允许的 Markdown evidence 中另列，或通过既有交接单独报告，不写入机器消费的 finding，不作为扣分理由或修订授权。责任实质不明时列明证据和待裁决点，停止受影响判断，不猜测、不擅改、不虚报通过。
- **Coordinator / Architecture** 处理归属争议，区分上游反馈、本地修订与真实发布风险，交维护者决定是否向官方提交 Issue。评级和复评仍归独立 Reviewer。保留原 Bundle、判断和证据，规则变化不能用 source-mismatch correction 处理，不得手改记录或将旧判断绑定到新输入。既有 B/C/D 仍按原合同处理，争议未决不得跳过 gate。

安全、严重技术误导、无法正常运行、法律风险或实际无法发布等问题须报告具体影响，暂停受影响的发布决定，交 Coordinator / Maintainer 裁决，不得自动放行或自行修补官方内容。普通反馈、提 Issue 和等待答复均不自动阻断发布。官方修订经正常上游同步、影响分析、翻译更新和审核采用。以上归属判断不豁免机器验证、独立审核、A-only 或任何发布要求。

## Call-Zero-First 交接合同

multi-locale campaign 中 remote tool calls 是有限、共享且会随 locale 数量线性放大的资源。项目采用长期 **Call-Zero-First**：默认 **RDC / repository remote calls = 0** 是成本/风险默认值，**不是 zero-call KPI，不机械追求 0**。先复用 current conversation、current Bundle 与 sufficient terminal evidence；已有信息足够时不调用。需要只读 discovery 时，以总人工成本和风险选择路径，不因 RDC 可用就调用，也不按某个月额度或任务 duration 决定执行者。

正式语言和生产的 deterministic repository / shell workflow、正常 workflow 的 readonly inspection / currentness reassessment / contract verification、formal command execution 与相应 Git checkpoint/push 默认由 **Maintainer Local terminal** 执行，**Codex=0**，与预计耗时无关：export、current-check、hash、import、process、validation、Snapshot、scope、Reviewer Bundle、evidence save/check、QC record、finalize、authorization、package closure、activation、build、preview、browser verifier、publish、Production verifier 均如此。复杂工程按[总体授权](#codex-主导工程与总体授权)默认由云端 Codex 主导调查、实现及验收；维护者明确授权的有界工程仍可由 Coordinator + RDC 实施。已授权工程的必要读取、修改、targeted tests 与隔离工程验收按任务边界执行，不将普通 readonly discovery 的 call 上限机械套用于实施。AI 提供完整可复制命令，包含已确认路径、ID、前置 gate、依赖顺序、结果检查和停止点。正常 workflow 的 targeted readonly discovery 按下列规则选择；不把“Local terminal 也能读”作为强制转交手工 discovery 的理由。

合法 targeted readonly RDC 场景包括：

1. 安全执行下一步必需的 exact machine fact 不在 current conversation、current checked Bundle 或 sufficient terminal evidence 中，使用 `missing-machine-fact`。
2. 真实 FAILED / unexpected state / mutation=unknown 需要 diagnosis，使用 `failure-diagnosis`。普通 workflow 复用已有 evidence 后仍缺事实时，优先一次合并 readonly RDC 读取所需 canonical docs + relevant implementation/tests，减少维护者手工 discovery；读取 tests 不代表运行测试。复杂工程的相关 blocker 调查由获授权的 Codex 接续，避免 Coordinator 与 Codex 重复定位。
3. 当前 conversation 未包含的 repo canonical docs / exact command contract 需要读取，且已有 Bundle / terminal evidence 也不足以满足该 discovery 时，使用正式合法理由 `canonical-doc-read`，不重复读取已有内容。
4. 一次 targeted readonly RDC 能明显减少维护者手工 discovery、重复粘贴或多轮只读命令时，允许并优先采用 RDC；按事实类型披露 `missing-machine-fact` 或 `canonical-doc-read`，不另造 reason。若 RDC 不可用或没有明显收益，再提供一个合并只读 Local terminal discovery command。
5. 维护者明确要求使用 remote tool，使用 `maintainer-request`；读取请求本身不授权写入。

对合法 FINAL PASS 做无意义 remote reverify、current Bundle 已完整仍重扫同一输入、对已知事实重复确认，仍然禁止。“再确认一次”“怕记错”、操作很短、AI 可自动完成或 RDC 可用本身都不是理由；减少**未知事实的只读 discovery**人工成本可以支持上述 bounded RDC，不能借“减少复制”重验已有事实或执行 mutation。

完整 current Generation / Reviewer Bundle 的 **Generation semantic RDC calls = 0，Reviewer semantic RDC calls = 0**；Coordinator 不为同一正式输入重新扫描 repo。用户返回以下终态，且 identity / SHA / counts / stop point 与合同一致时，直接作为当前 machine evidence 继续：

```text
===== FINAL =====
RESULT=PASS
```

除输出矛盾、缺项或之后发生相关 mutation 外，禁止 remote re-verification。相关变化先按下节 Historical PASS First 区分历史完整性与当前 eligibility，不把 implementation bytes drift 自动归为 semantic invalidation。这只是消费已执行的正式 machine evidence，不跳过下一阶段规定的 current-check、validation 或其他 gate；下一阶段的必要命令继续默认交 Local terminal 执行。

普通 workflow step 最多 **一个合并 readonly RDC call**，优先一次读取 canonical docs + relevant implementation/tests，以及必要的 raw/current-state facts，不拆成多轮 `rg/find/cat/sed/jq/stat/hash` discovery。第二 call **仅在第一 call 新暴露具体、阻塞安全推进的未知 fact 时允许**，不是固定预留的结果读取 call；不用 `start_process` + `read_process_output` 轮询可交 Local terminal 的任务。

**RDC readonly diagnosis 不等于 repository mutation。** readonly 授权不自动授权 write、Git mutation、activation、import、record、finalization、Production 或其他 lifecycle mutation。remote mutation 仍须维护者明确授权并遵守既有 workflow、角色与 mutation/recovery 边界；不能由缺事实、读文档或 diagnosis 推导写权限。

任一 step 实际使用 remote call 时，handoff 增加以下说明；它们是交接文本，不是 schema、state 或 receipt 字段。0 call 时无需增加噪音：

```text
REMOTE_CALLS_USED=<n>
REMOTE_CALL_REASON=<missing-machine-fact|failure-diagnosis|canonical-doc-read|maintainer-request>
```

本策略不降低 correctness、currentness、exact-set、provenance、machine validation、Independent QC、A-only、Surface、Production 或 HUMAN gate，也不改变 shared lifecycle、角色隔离、正式模型政策、initial batching、Reviewer JIT、exact revision、恢复/复用、current authorization 或 structured lifecycle。

## Historical PASS First 与 Recovery Decision Order

本节按 [Product Delivery priority](#translation-throughput--production-priority) 收敛恢复、复用与工程投入，不新增 lifecycle、schema、authority、receipt、CLI、persistent state 或 enforcement/recovery framework，也不新增运行权限。exact identity/hash、tamper/corruption detection、immutable evidence、Generation/Reviewer isolation、current scope/authorization、validator、Independent QC/A-only、Surface、activation、preview/Production security/correctness 与 HUMAN gate 均不变；不得忽略机器失败或把未通过的 current gate 报告为 PASS。

**Fail Closed != Automatic Recovery。**已证明 `mutation=none` 的失败可以停止、诊断、修复后按既有 precondition/currentness 合法重跑；不要求每类失败都有自动恢复，也不要求永久重放所有旧格式/implementation state。`mutation=unknown` 仍须 preserve/diagnose，禁止盲重放或 downstream mutation；不能凭失败或缺 stdout 推断 none。

### Historical PASS First

**Historical Evidence / Current Eligibility Separation：历史负责证明“过去发生过什么”；当前系统负责决定“现在能不能继续 lifecycle / 上线”。两者不得默认互相绑定。** 历史完整性、当前资格、运行正确性与新操作准入各有自己的证明职责。已消费的合法 invocation 及其历史完整性不因正常 successor 产生而撤销；新的操作仍须独立验证其必要 gate。

内容历史保存 canonical source、术语和已交付内容。生产证据历史保存实际 invocation、import、candidate、validation、Reviewer 判断及发布记录，并继续绑定所消费的原始 artifacts。工程历史由 Git 管理。生产证据可记录当时的 implementation identity。已经消费并绑定的证据用该 identity 说明当时的 admission，当前 producer、未消费 Bundle 和 current-check 仍验证各自 invocation 的完整依赖。

合法、完整且 identity / SHA / counts / stage / stop / provenance 与正式合同一致的 historical `FINAL=PASS` 默认可信，证明当时的 Generation、validation、Reviewer、finalization 或 lifecycle 成果真实存在且未被篡改，直接复用已确认 evidence。Current eligibility 优先依据当前 canonical source semantic state、current candidate、current scope/membership、current validator、必要的 current language authority 与 current Production gates。历史 invocation 的合法性不等于下一 consumer 的 current eligibility；当前不再 eligible 也不自动否定过去的合法成果。新阶段不能继承未获得的 QC/A 或跳过它必须消费的 gate。

只有明确证据才可否定对应历史 evidence 的完整性，或阻断其在当前 scope 的继续使用：source semantic change；candidate/hash/provenance tamper；membership/scope mismatch；active validator 对当前候选真实失败且该 failure 是当前 lifecycle 必须消费的 gate；conflicting formal successor；formal artifact corruption；或明确的 post-checkpoint semantic invalidation。结论必须绑定实际受影响的 Unit、artifact 和 consumer，不把 ancestor 仅作为 immutable historical evidence 的读取等同于重新选择它为 current candidate。

**Recovery 是 cold path，不是 deliverable。**没有 semantic invalidation、data corruption、unsafe/unknown mutation 或不可替代 Production correctness dependency 时，允许保留现场并停止 recovery，已可信 PASS 继续可信。前述 invalidation/integrity 问题仍须处理，但不自动要求 historical reconstruction；先按下述顺序比较 current normal path。只有当前判断不可替代的历史事实才进入 historical path；“recovery 自己缺历史事实”或其 consumer 失败不能证明恢复工程必要。单个 locale 的 historical edge 默认不建设 generalized recovery。

以下变化本身不得否定 trusted historical PASS，也不得自动触发 historical reconstruction：current implementation 无法重建 historical intermediate bytes；exporter/decoder/producer implementation SHA 改变；current code path 与 historical invocation 不同；mutable current pointer 合法推进；storage representation/storage form 改变；filesystem checkout mode、umask 或 local permission environment 改变且 semantic bytes 未变；以及其它 current implementation drift。**implementation drift ≠ semantic invalidation**。环境变化若触发现行 safety gate，仍须按该 gate 停止并诊断，不能由 bytes 未变推导为当前安全。

不得仅因这些变化撤销可信 PASS、改写旧 evidence 或直接启动 historical reconstruction。若既有 checker 仅因 reproduction drift 阻断，先确认 consumer 合同与 Production 必要性，再比较继续/重做 current work 的成本；发现真实 bug 本身不扩大工程授权，已获总体授权内必要的相关阻断由 Codex 收敛。fresh current work 不否定旧成果，也不能把历史事实误报为 current-authorized。Formal Command Contract v3 的 first-real-use gate 独立适用，其失效不等于旧内容 PASS 被撤销。

维护共享 lifecycle 时，先移除 normal path 中已证明只服务历史重放的依赖。Generation / Import / Restore / Machine Validation / Independent QC / A-only Finalization 各有完成边界；正式接受且证据充分后，机器来源作为不可变历史事实，由下游消费已验证成果，不默认重放其产生过程。现有 CurrentTranslationAuthorization 等可信基线应独立建立和消费，连续合法更新的正常执行依赖不随历史版本累积。继续验证必要历史 artifacts、真实 provenance 和当前 eligibility；Activation/Coverage/Surface/Release 的当前 gate 不因语言断点放宽。仍需历史构造的职责限于确有必要的 admission 或诊断路径。

### Recovery Decision Order

决策顺序固定为 **trusted/current checkpoint → existing normal lifecycle → exact affected scope fresh current work → smallest legal repair → bounded root fix → new infrastructure/recovery last**：

1. 从已有 exact evidence 找最近合法 trusted/current checkpoint，保留 identity、SHA、counts、stage、stop 与 mutation provenance；区分明确 semantic invalidation、historical integrity、implementation reproduction drift 和当前 consumer eligibility。
2. 优先从 checkpoint 继续 existing normal lifecycle，复用合法可信成果。existing capability 足够时直接使用，不要求先完成 historical replay。
3. 不能直接继续时，正式比较安全停止后按 current normal path 重做 exact affected scope，包括必要的 fresh Generation → validation → independent re-QC。重做 1～少量 Unit 通常比扩建 historical recovery 更便宜；避免重复 Generation/QC 不是绝对目标。
4. current-path restart 不可行或不划算时，先选 smallest legal repair；已有 recovery capability 可作为 existing-contract 选项比较，不因此获得优先于 current work 的地位。
5. 局部 repair 不足时，按 admission 与明确工程授权考虑 bounded root fix；不得借机扩大 scope。
6. 新 infrastructure/recovery 最后考虑，必须证明前述更小合法路径不足，并通过 A/B/C admission；无法证明必要性默认 DEFER。

fresh current work 仍须既有正式 authorization、current source/input/glossary 与完整质量 gate；exact affected scope 由现有 dependency/context 合同确定，不擅自缩减 batch decoder context 或扩大重做范围。新候选不继承旧 A，未受影响的合法成果继续复用；旧 raw/import/validation/QC/finalization 原样保留。不能伪造 finding、改写旧 invocation/identity，或用 re-Generation 绕过 missing/tampered immutable evidence、未知 mutation 或不可替代的 integrity dependency。没有合法路径时报告唯一 blocker 和停止点，不强行继续 consumer，也不默认扩建 recovery。该顺序用于选择当前合法执行路径；在前三门语言共享架构收敛窗口内，已证实的正常产品路径共享架构缺陷仍须按总体授权完成根因修复及完整验收。确有必要时允许有界 fresh current work 建立新的可信基线，须证明后继正常维护已消除相同历史负担，禁止反复重做充当根因修复。

shared current authorization 不得把 historical frozen-input/response reconstruction
failure 记成 `current_validation_failed`。原 A/integrity 与 exact imported provenance 已合法
证明且今天 canonical validator PASS 时，按 current source/glossary/semantic eligibility
继续判断；缺失或损坏的 immutable evidence 仍停止。`current-validation-reopen` 只消费
今天 canonical validator 可复现的真实 failure，不消费 implementation reproduction drift。
此行为修改后的真实 authorization/reopen/package closure 仍须重新 first-real-use gate。
historical provenance 沿既有 `NORMAL_ARCHIVE > EXPLICIT_RECORDED_LEGACY_PROVENANCE`
合同；bridge frozen lineage 中的 exact request 可交现有 verifier fresh 核验，不扫描或
补写 selector，不把 original archive 设为所有历史 A 的无条件依赖。archive 存在时的
covered-facts 冲突、缺少 bound fallback 或 immutable evidence 损坏仍 fail closed。

### Infrastructure Admission Gate 与 One-off Capability Rule

任何新工程任务前先回答下述 [Product Delivery admission questions](#translation-throughput--production-priority)。新增 schema、authority family、persistent receipt、recovery/reconstruction subsystem、AST/IR/static analysis、persistent cache、currentness/CAS mechanism 或 generalized decoder/proof framework，须先证明上述更小合法路径不足，再满足既有 A/B/C 至少一项：

- **A：长期复用收益。**有真实跨 locale/content package/多次 workflow 重复证据，累计收益显著；“通用设计”或推测未来使用不足以证明。
- **B：实际安全风险。**不实现且无法以更小合法路径规避，将造成具体 data loss、unsafe mutation 或 Production correctness/security 风险。
- **C：真实 NORMAL 主线硬 blocker。**当前 NORMAL lifecycle（Snapshot/QC/finalization/Surface）、activation、preview 或 Production 真正无法推进，且没有更小合法 current-path restart/re-generation/re-QC 或 bounded repair。historical/recovery consumer 被阻塞本身不满足 C；historical gate 位于当前命令依赖链上，也不能把完整历史恢复升级为 Production correctness 要求。必须证明所需 dependency 不可替代，不能只证明当前命令失败。

一次性 historical recovery、one-off command 或 synthetic fixture 默认不足以通过 gate。低频 capability 默认限于 readonly diagnosis、invocation-local helper、bounded one-off proof 或小型局部 patch；未通过 admission，不增加 persistent framework、generalized schema/authority、long-lived reconstruction subsystem 或 broad abstraction。

评估依据写入既有交接文本即可，不新增 checkpoint/receipt 格式。gate 通过不扩大当前任务授权或取消更窄的停止线；不能把获准局部 patch 自动升级为新 subsystem。总体工程授权内的必要相关阻断由 Codex 按现有能力和最小路径自主复评，不因每次实现或测试暴露新阻断而重新启动任务 admission 或逐项交回授权。

### Stable Maintenance Mode 与 Infrastructure Admission

工程投入服从 Product Delivery priority 与上述顺序，按共享架构收敛和已上线 locale 日常维护的实际职责安排必要修复与新能力：

- **MUST FIX：**已证明必须解决的当前 correctness/currentness、data loss、unsafe mutation、evidence/candidate/provenance corruption、Production security 风险，或满足 C 的主线 hard blocker；取最小合法修复。前三门语言共享架构收敛窗口内，经维护者总体授权且已证实影响正常产品路径的共享架构缺陷，须完成最小充分的共同根因修复及验收。unknown mutation 先停止并查明，不授权继续写入或建设自动恢复。
- **SHOULD BUILD：**满足 A、可用 bounded implementation 显著降低每 locale 人工步骤、failure probability 或 Codex/维护成本的能力。
- **DEFER：**必要性未证明、speculative capability、architecture perfection、单 locale historical edge 的 generalized recovery，以及只为统一、美观、去重或历史清债的重构。

**`BUG_EXISTS != PRODUCTION_BLOCKER_REQUIRES_FIX`，也不等于 `MUST_REFACTOR`。**真实 bug 不自动成为本轮或上线前必须修复项，更不自动授权 generalized fix。schema/authority/receipt/recovery family/AST/IR 不是 blacklist，但必要新能力仍须最小路径、A/B/C admission、bounded scope 和明确授权；通过 admission 不扩大任务或 formal mutation 权限。

**已上线 locale 的日常维护。**从 zh-CN 首次 Production 起，所上线 locale 的日常产品维护默认 fix-in-place、targeted regression、bounded change，保留已经稳定且满足产品要求的 workflow。各 locale 以高质量 Production 和可持续维护为 success metric，zh-CN 历史包袱不进入新 locale normal hot path。

**前三门语言共享架构收敛窗口。**从 zh-CN 起，前三门 Site v2 升级语言的升级及维护过程充分暴露并彻底解决已证实影响正常产品路径的共享架构缺陷。以真实产品路径、跨 package/多次 workflow 事实、根因及共同职责、长期成本与完整验收范围论证必要性，无需等待多个 locale 重复同类失败。维护者总体授权的系统性减法重构必须消除共同根因，禁止因预计耗时、额度成本或涉及多个模块而延期、规避、缩减必要验收或将已确认的正常路径缺陷留给后续语言。禁止以反复 fresh work、历史兼容、特殊 bridge 或其他补偿机制代替根因修复。新增 infrastructure 仍须 A/B/C admission，避免无产品必要性的重写、历史清债及 generalized recovery。

**第四门语言起原则上进入共享基础设施 Stable Maintenance Mode。**项目主要投入转向语言生成、独立审核、产品发布、流量和收入，使用前三门语言收敛的稳定主路径。此后仍按现有 admission 与授权修复真实 correctness、安全及产品阻断问题。日常维护与共享架构的投资阶段可以同时成立，均服从 Product Delivery First 和必要质量 gate。

持续增加 infrastructure/wrapper/receipt 而 lifecycle 不推进，须复评并优先删除重复职责。系统性减法重构可以按维护者明确决策暂缓正式交付，目标是恢复正常产品路径的可理解性、可预测性与长期可维护性；正常操作应无需反复进行复杂 RDC/Codex 调查。工程投入仍按 Codex Budget Rule，正式阶段未满足 gate 不得推进。

### Mandatory Complexity Reassessment 与 Sunk Cost Rule

下列情况触发复杂度复评，不以耗时、错误数量或调用层数直接判断独立 blocker：

- 单一 local blocker 累计约一个工作日未解，或 infrastructure 持续增长而 lifecycle 长时间停滞。
- 出现第二层 infrastructure blocker、recovery 又需 recovery，或 synthetic fixture 要求新 production capability。
- 需要新 formal schema/authority、AST/IR/static analysis 或 historical implementation reconstruction。
- 修复一个 gate 后又暴露历史依赖，或正常 FAILED 后多轮 discovery 才能确定合法下一步。

**Gate-chasing stop-line：**触发复评后，由 Codex 核实共同根因、产品必要性、已有能力、更小合法替代路径、证明职责、授权范围与长期成本，选择收敛的技术方案。复杂度信号只触发复评，约一工作日的耗时信号不构成工程时限或终止条件。总体授权内必要的相关阻断继续处理，无需拆分为单 blocker 或逐项交回授权。多个相关根因可以收敛于同一产品目标，独立历史/recovery failure 本身不自动成为新 C admission。独立产品前置条件可通过合法隔离 fixture 验证工程能力时，继续其它不受影响的工程验收。前三门语言收敛窗口内，对已证实的正常路径共享架构缺陷，时间、额度成本和跨模块复杂度用于选择最小充分的根因方案，禁止仅据此延期或缩减验收。所有阶段均须优先消除重复职责，禁止通过更多 wrapper/receipt 或逐层历史恢复代替根因修复。

系统性减法重构以最小充分的共同架构调整为目标：复用现有 Finalization / CurrentTranslationAuthorization 等 authority，验证可信基线的独立建立与消费、至少连续两次合法 successor、必要下游 Closure/Surface 消费、实际正常产品路径与正常增量回归；证明必要证据缺失、篡改、非法 Candidate、当前语言或工程 gate 失败继续拒绝。不以局部 PASS 或错误转移作为整体完成，不承诺所有历史可重放。

只有确有决策缺口或无法安全继续时，停止相应实施并交回 Coordinator / Maintainer：

- 超出总体授权或产品目标，或必须引入未经授权的新 authority、schema 或重大架构调整。
- 必要证据缺失、损坏、篡改或非法修改，或正式 mutation=unknown / unsafe。
- 需要真实语言判断、外部授权、HUMAN 操作或其它不能以合法 engineering fixture 替代的产品输入。
- 实际平台额度或本机资源不足，或无法找到符合既有架构原则、correctness 与 safety 要求的合法工程路线。

交接须绑定实际证据、具体决策缺口、已验证成果和剩余验收；受影响的正式 gate 继续 fail closed。保留现场，在安全及授权范围内继续不受该缺口影响的工作。

复评从最近 trusted/current checkpoint 出发，比较 fresh current work、最小合法修复与共同架构调整的当前及长期成本；已投入时间、代码、测试与 quota 不构成继续理由。可信成果保留，任何回退仍须 exact own-hunk、不改写 formal artifact、不广泛清理 worktree。当前 gate 未通过仍停止该 consumer，工程授权不替代语言或正式 mutation 授权。

### Codex Budget Rule

正式语言和生产的 deterministic workflow、readonly inspection、currentness reassessment、contract verification、formal command execution及相应 Git checkpoint/push 默认交 Maintainer Local terminal，Codex=0；Call-Zero-First 的 bounded readonly discovery 例外和已授权工程的必要读取、实施与隔离验收仍按原边界执行。复杂工程优先由获总体授权的 Codex 连续执行，减少 Chat、Work 与 Codex 之间重复调查、阅读、测试和机械交接，按跨角色总成本安排工作。

Codex 工程投入在上述必要性与 admission 判断后，按顺序用于 **1. 必须解决的 correctness/security/data-loss 风险；2. 满足 C 的当前 NORMAL lifecycle/Production blocker；3. 有现实跨 locale 复用价值的 bounded capability。**前三门语言期间已授权的共享架构根因修复及必要验收按上述收敛窗口执行。architecture perfection、speculative infrastructure、顺手重构、unrelated fixture 清债与 broad test cleanup 不纳入常规工程投入。

按 Settings → Usage 的实际剩余共享周额度、平台实际限额、模型能力、任务成本和产品优先级统筹 Chat、Work 与 Codex。获批的工程、正式语言 Generation 和 Independent QC 均按实际额度和任务需要安排。依据 4160b8c6 的政策及维护者已确认的长期收敛目标，工程不设置人为时限、额度预算、每日工程比例、hard cap 或固定应急储备。实际平台限额和本机资源保护继续适用；资源不足时保留可信现场、已完成成果与剩余验收，恢复后继续获批工作，不因此降低工程完成标准。工程复杂度仍按本合同复评，额度充足不扩大工程授权。

### Translation Throughput / Production Priority

**Fundamental goal / Product Delivery First：**本项目是一名维护者运营的多语言内容生产与发布项目。优先顺序是：

1. 在 2026-12-17 zh-CN Site v2 Production PASS 后高质量、正确稳定地维持上线；维护者明确授权的必要系统性减法重构可暂缓交付，以消除已证实的共享架构缺陷并降低长期维护成本。
2. 前三门语言的 Site v2 升级及维护纳入 [共享架构收敛窗口](#stable-maintenance-mode-与-infrastructure-admission)，使后续 locale 复用稳定 normal path。
3. 第四门语言起原则上稳定维护共享基础设施，主要投入语言生成、独立审核、产品发布、流量和收入，在保持必要质量/correctness 的前提下最小化长期工程时间、人工步骤、Codex 消耗与维护成本。
4. 真实上线、流量和收入优先于 infrastructure completeness。

**同仓库单写入方。** 按[同步顺序与写入边界](#同步顺序与写入边界)串行交接，明确命令顺序。能以 deterministic sequence + precondition + stop rule 解决的问题，不为多用户并发、分布式、无人值守或 automatic recovery 增加复杂度；既有 mutation/safety 检查不因此取消。

**Product Delivery admission questions：**任何新工程任务前，在既有交接文本中按事实回答，不新增表单/schema/enforcement：

- 它真正阻止当前 Production 吗？绑定哪个 NORMAL stage/consumer？
- existing capability 能完成吗？
- 能安全停止，并按 normal path 重做 exact affected scope（必要时 fresh Generation + validation + independent re-QC）吗？
- 有真实跨 locale/package/多次 workflow 重复证据吗？是否是共享职责边界而非单一历史特例？
- 新工程的实现、验证及长期维护成本，相对 fresh current work 是否值得？
- 不做的具体 correctness/security/data-loss 后果是什么？

逐项回答不等于全部必须答“是”；但无法证明必要性默认 **DEFER**，新 infrastructure 仍须 A/B/C admission。完整 historical replayability、避免重复 Generation/QC、补完已投入工程，都不是独立交付目标。

系统性减法重构完成后回到当前 zh-CN normal path，按既有前置关系与全部 gate 完成 **Candidate Snapshot → Independent QC → finalization → package closure → Integrated Surface → activation → preview → Production**；需要 fresh current work 时先走其正式授权与语言阶段。本节不授权执行真实 workflow。

### Workflow operability warning

Maintainer 或 Coordinator 在一次正常 FAILED 后，若需要连续多轮 exploratory commands 才能确定唯一下一步，应视为 workflow complexity warning，先重新评估当前路径。不能默认通过更多 command、wrapper、receipt 或 proof 解决 operability 问题。尤其多 locale workflow 必须尽量保持 machine-decidable、bounded、single-next-step；本原则不授权新增 orchestrator、schema、registry 或 framework。

#### Route Convergence

以 root cause、产品必要性、已有合法能力和总体授权验收范围判断收敛，不按错误消息数量或调用层数换路。单 blocker 授权限于其明确目标；复杂工程总体授权内为达到共同产品目标所需的相关阻断，由 Codex 统一判断和处理。

1. **Alternative-path selection：**优先比较 normal path、明显更小且已有合法 contract 支持的 alternative 与最小必要修复；由 Codex 在获批目标内比较当下与长期成本。不连续寻找 workaround 或逐条扩大历史恢复路线。
2. **Root-fix convergence：**日常修复实施最小合法修复；已获准复杂工程实施最小充分的共同架构调整。先明确证明职责及验收边界，再实施必要 docs/code/tests，按真实产品路径、连续合法更新和正常增量回归验收。总体授权内必要的相关实现、测试和依赖问题不重复申请工程授权，不靠临时 copy、chmod/umask workaround、补偿 proof 或 locale bypass 回避根因。
3. **范围与安全边界：**按 [Complexity Reassessment](#mandatory-complexity-reassessment-与-sunk-cost-rule) 的真实停止条件识别决策缺口。无关 blocker 或未获授权的范围扩大不纳入当前实施；受影响操作 fail closed，保存证据，继续安全且仍属于总体授权的其它工程与验收。

工程复评或停止不等于 consumer PASS，也不授权 bypass、formal mutation 或清理 evidence；预算、角色隔离及全部质量/safety gate 继续适用。

## Formal Command Contract v3

本节是 formal command 的通用交接标准，具体命令合同仍归各自 canonical docs；不新增 receipt schema、持久化 registry 或运行权限。集中字段说明见 [Package closure](SITE_V2_WORKFLOW.md#package-closure-canonical-command-contract)、[Surface scope](SITE_V2_WORKFLOW.md#surface-scope-canonical-command-contract) 与 [Shared re-attestation plan fields](SITE_V2_WORKFLOW.md#shared-re-attestation-plan-field-semantics)；其它实例见 [Activation](SITE_V2_WORKFLOW.md#activation-canonical-command-contract)、[Integrated Surface](SITE_V2_WORKFLOW.md#integrated-surface-reviewer-bundle) 与 [Shell representation command matrix](SHELL_REPRESENTATION_SUCCESSOR.md#command-matrix)。不要求机械迁移所有旧命令。

### New/modified formal CLI first-real-use gate

`NEW_OR_MODIFIED_FORMAL_CLI` 包括新 command/subcommand、新 mutation mode/`--apply`/`--record` 路径，以及 input type、path validation、flag semantics、stdout/result schema、currentness、idempotence、prior/CAS、concurrent mutation、recovery/replay semantics 的变化。**影响这些 contract 的 implementation changed → previous command-contract verification cannot be carried。**普通不改变 contract 的 bugfix 不机械重触发。

Coordinator/engineering 在实现完成后、第一次真实使用或 handoff 前，必须按顺序重新读取：

1. current canonical command docs；
2. current implementation（含 parsing、dispatch 与实际 reader/publisher）；
3. direct CLI parsing/contract tests。

canonical repo docs/code 是 authority，direct tests 是可执行 contract evidence。三者不一致时 **fail closed**，先修 contract drift；不能选择“更合理”的一方继续。读取 tests 不授权运行 broad regression。过去别的 formal CLI 已 harden、旧 session 记忆或相似命令经验，均不能跳过此 gate。无相关 contract 变化且有 current verified evidence 时继续复用，不要求每次 invocation 重读。

**命令名不能推导 operation。**`*-check`、`*-preflight`、`*-inspect`、`*-record`、`*-apply` 的名称不能代替 operation/input-kind/mutation contract；禁止用其它 family 的行为类比。尤其 Shell `shell-representation-successor --input <plan>` 是 plan inspection，`shell-representation-check --input <receipt>` 是 receipt verification。

**Package selector propagation：**lifecycle 一旦显式选择 registered content package，后续 shared TranslationUnit command 必须按各 command 的 current contract 显式携带同一 package selector，不得从 batch、receipt、路径或历史 invocation 推断。若某 command 明确不接受 package selector，则遵守该 command 的 current contract，不机械追加 flag。

`generation-bundle import`（目录与 Result ZIP）及兼容路径的 `result-pack` 均接受该 selector，必须与 export/current-check 的 registered package 一致；import 不是 propagation 的例外。普通 registered Bundle 缺 selector、错误或 foreign package 均 fail closed，不从 Bundle 自动选包；native/default Tour import 可不带 selector。canonical 示例与 import 的 mutation/stop 合同见[Generation Bundle transport](TRANSLATION_TASK_SPEC.md#deterministic-generation-bundle-transport)。

每个 command/mode 的 canonical contract 必须无歧义给出以下信息（字段可沿用各文档的既有名称，不强制统一表格）：

| 信息 | 必须说明 |
| --- | --- |
| COMMAND / OPERATION | exact family、mode 及真正操作 |
| INPUT_KIND / INPUT_PATH_CONTRACT | plan/receipt/closure/bundle/snapshot 等类型，以及 repository-relative 或 absolute-external 等路径合同 |
| REQUIRED_FLAGS / FORBIDDEN_FLAGS | 必填、互斥、禁止的 flags，以及 input-derived scope |
| STDOUT_KIND / SCHEMA | plain plan、receipt、result wrapper 等 exact 输出及字段含义 |
| MUTATION_EXPECTATION | none/known；写入的 exact scope，失败时 unknown 边界 |
| CURRENTNESS_BEHAVIOR / IDEMPOTENCE | 重算/校验哪些 authority；exact replay 与 no-op 条件 |
| PRIOR / CAS / CONCURRENT_MUTATION_BEHAVIOR | 不适用明确 none；适用时 exact 字段、absence 表达及 mutation 检测 |
| SUCCESS_NEXT_STEP / FAILURE_STOP | 成功唯一下一步/停止点，失败不得继续的边界 |
| RECOVERY / REPLAY | 保留哪些 evidence、可重试条件、禁止覆盖/自动修复的状态 |

路径不能只写 `repo-local`、`local file` 或 `input file`。实际要求 repository-relative path 时必须明确如此，并给正反例：`evidence/foo.json` 合法；`/home/user/repo/evidence/foo.json` 非法，即便 absolute path 位于 repository 内。其它路径类型按其实际 contract 写明，不能为文档方便放宽 safety validator。

第一次真实使用 new/modified formal CLI 的 Coordinator handoff 必须填完以下模板；这是 workflow 文本，不是正式 receipt schema：

```text
COMMAND_CONTRACT_VERIFIED=<yes|no>
COMMAND=<exact command family>
OPERATION=<exact operation>
INPUT_KIND=<exact input kind>
INPUT_PATH_CONTRACT=<repository-relative|absolute-external|none|exact other contract>
MUTATION_EXPECTATION=<none|known>
IDEMPOTENCE=<exact replay/no-op semantics>
CURRENTNESS_CHECK=<exact checks>
PRIOR_OR_CAS=<none|exact fields and absence semantics>
SUCCESS_STOP=<exact stop>
FAILURE_STOP=<exact stop>
```

任一信息无法由 current docs/implementation/tests 确定时，`COMMAND_CONTRACT_VERIFIED=no`，**禁止输出真实 mutation command**；先按 Call-Zero-First 做 bounded readonly contract discovery。first-real-use gate 是 workflow hard gate；focused regression 固定模板必填字段和 Shell concrete matrix，不声称能自动证明人已阅读或穷举所有 CLI。

### stdout 与 mutation provenance

`already_current=true` 只表示观察到 machine state 已绑定 expected result，不能推出本次 invocation 执行了 apply，也不能证明之前 handoff 的 mutation provenance 正确。`recorded=false`、`applied=false`、`mutation=none` 必须按当前 invocation/stage 的 contract 解释，不可跨阶段推导。machine state 与先前合法 FINAL 的 mutation/provenance 声明矛盾时，**STOP → mutation provenance diagnosis**，不得继续 downstream；不能用 idempotent no-op 掩盖未知历史写入。

### Wrapper / verifier 与 mutation provenance

Shell/Python wrapper 只能按 current canonical command/schema 验证字段；command name、flag name 或历史调用顺序不授权推导 schema 未规定的关系。operation、input kind、stdout schema 与正式 artifact bytes 分别核对；不得给现有 command 增加 wrapper 自创的 acceptance gate。

| 错误推导 | canonical 解释 |
| --- | --- |
| `structured_baseline_closure must equal previous successor closure` | must equal the exact frozen baseline selected by canonical closure reconstruction；[successor 运输 current exact delta set](SITE_V2_WORKFLOW.md#frozen-structured-baseline-与-successor-delta)，不按输出先后自动串联 baseline |
| `changed_dependencies must contain every changed re-attestation validation file` | currentness dependency drift and `validation_inputs` are separate fields/scopes；[两组 field semantics](SITE_V2_WORKFLOW.md#shared-re-attestation-plan-field-semantics) 不允许用 `CHANGED_DEPENDENCY_COUNT` 推断所有 validation bytes |

wrapper `POSTCONDITION` failure 不自动意味着 formal command failure。若 formal artifact 已成功发布，先保存 command exit/stdout、wrapper failure、artifact/inventory 与 provenance，再诊断真实 mutation；不得删除已发布 artifact 或盲重放。交接按以下含义报告，不能仅从 shell 最终 exit code 分类：

| 报告值 | 必须支持的事实 / 停止边界 |
| --- | --- |
| `MUTATION=none` | 同一 exact formal scope 的 before/after 完整 path set 与 bytes inventory 证明无新增、无删除、无 byte change；仅 command/wrapper FAILED 或缺 stdout 不能证明 none |
| `MUTATION=known` | 成功 publication 或可精确证明的 formal writes；报告真实写入 scope。repository bytes 已证明的 known mutation 不会被 wrapper verifier FAILED 覆盖，也不等于所有 downstream gates PASS |
| `MUTATION=unknown` | terminal state/evidence 无法证明真实写入终态；preserve/diagnose，禁止 replay 或 downstream mutation，不能猜 none |

`known` / `unknown` 的失败都保留原 formal evidence；修 wrapper 或补 diagnosis 不授权重写 receipt/closure、清理现场或自动重新执行 lifecycle。idempotent exact replay 的可能性不代替 mutation/provenance diagnosis。

### Formal artifact mutation accounting

声明 `FORMAL_ARTIFACTS_CHANGED=no` 必须有同一 exact scope 的 before/after **完整 path set 与 bytes** 对照：existing paths unchanged、new paths=0、removed paths=0。仅证明 N 个旧文件未变不足以覆盖新增文件。交接报告：

```text
FORMAL_ARTIFACT_PATHS_ADDED=<count>
FORMAL_ARTIFACT_PATHS_REMOVED=<count>
FORMAL_ARTIFACT_BYTES_CHANGED=<count of retained paths with changed bytes>
```

三个 count 全为 0 且 inventory scope 完整、读取成功，才能报告 unchanged；缺失任一侧 inventory/读取失败为 unknown，不得当空集。可复用 `contentidentity.CompareArtifactDigests` 比较已有完整 SHA-256 inventory；它只比较 exact path set/digests，不扫描或推测 scope，不是第二套 artifact inventory framework。48646 个旧文件不变加 2 个新 formal paths 仍是 mutation。symlink/非 regular file 等读取异常必须停止，不伪装成删除或 unchanged。

## 按交接边界成组执行

Coordinator 优先选择[正式确定性阶段命令](DETERMINISTIC_STAGE_COMMANDS.md)，提供真实路径、身份、scope、授权及停止点；维护者一次 Local terminal 执行并一次回传结构化阶段结果。程序沿现有合同串联当前已授权的机械步骤。已有独立完整正式入口的操作直接复用；缺少正式入口或真实异常时才使用有界 fail-fast subshell 诊断。正常 QC 的 bundle-bound record 自身重验 Reviewer ZIP currentness；临近交付给 Reviewer 的首次 check、记录前的 evidence 检查及逐 Unit 校验分别按其边界执行。

同时检查 exit status、正式 JSON、exact identity、scope/counts、authorization、mutation 和下一阶段资格。NoPendingBatches、predecessor-required、partial 和 unknown mutation 不构成目标 PASS。B/C/D 进入精确 revision；只有 fresh scope 的 ready_for_finalization=true 且全部前置 gate 合法才可 finalize。语言输出、独立判断、新授权、HUMAN、失败和正式语言或生产 Git 检查点 是交接边界。已批准的机械步骤可在同一块按真实分支连续执行。网页 Reviewer 使用维护者下载目录 `$HOME/下载/`；本地重型任务沿用 SSD `$HOME/.cache/go-tour-i18n/tmp/` 与现行 TMPDIR/GOTMPDIR 设置。

## Bundle 冻结输入与工具回退

revision Generation handoff 的完整性包括被审核的 predecessor candidate，而不仅是 protected English inputs 和 finding；候选必须由 exporter 按 predecessor Snapshot 精确冻结，见[Generation Bundle contract](TRANSLATION_TASK_SPEC.md#deterministic-generation-bundle-transport)。缺 candidate 的 Bundle 应 FAILED 且不生成 outputs；无正式 raw responses/import 时优先修复合同后重新导出同一 batch，不新建 batch、不手工 patch ZIP。本段不授权绕过 current-check 或覆盖已有 evidence。

revision/revision-origin retry handoff 还必须区分 restored candidate 与可编辑 protected predecessor baseline：前者对照 finding，后者来自正式 passed validation 绑定的原 raw response/attempt；Generation 输出始终为 protected raw response。machine retry 保留原 revision semantic inputs，不因 `task_kind=translation-unit-retry` 丢失。已 import/process 的 restore/validation failure 保留原 attempt 全部证据，按失败 Unit 导出下一连续 attempt 的单 Unit retry Bundle，不覆盖、不重做成功 Unit。

正式 Generation / Reviewer Bundle 完成对应 current-check 并上传到目标模型 session 后，是本次 invocation 的冻结完整正式输入。Bundle 已包含的 source、candidate、glossary、finding、manifest 与 authority 必须从上传附件或其本地解压内容完整读取；Generation 与 Reviewer semantic RDC calls = 0，Coordinator 也不得再次扫描同一 repo 输入。缺项或 currentness 真实变化时 fail closed；Coordinator 必要的 readonly diagnosis 按上节执行，正式检查、补齐或重导仍默认交 Local terminal，不通过 RDC 补读来绕过完整 Bundle 输入边界。transport/landing 与 machine validation 本身不是 remote call 理由。结果落地或记录前仍须由正式 checker 执行规定的 current-check，并直接消费其合法 terminal evidence。

Local terminal 是正常 deterministic workflow 的默认执行者，不只是 RDC 不可用或额度耗尽时的回退。ChatGPT Generation / Reviewer 使用完整 current Bundle 完成语言工作；会话协调提供完整可复制命令并消费维护者回传终态，仓库工程按[执行位置与 GitHub 双向同步](#执行位置与-github-双向同步)交接。RDC 不可用不改变这一默认路径，不降低任何 gate；已有可信 outputs/result/staging 优先复用，不重做。

structured-assets 不使用普通 TU `generation-bundle recover`。已完成真实 Generation 的 stale Bundle 按[Structured carry-forward](SITE_V2_WORKFLOW.md#structured-generation-stale-bundle-carry-forward)交给维护者 Local terminal：先 `site-content structured-recover` 只读 preflight，再对同一原输入、原 output SHA 与原 provenance 明确 `--apply`。交接区分 preflight PASS 与正式 evidence 已落盘，报告原/current Bundle identity、原 output SHA、9/9 等实际 validation counts 与 immutable generation evidence path；不能修改原 output 的 Bundle identity。任何语义漂移或当前 validator failure 均停止，不重做可信输出，不覆盖历史失败。

ChatGPT + RDC 的成本/风险默认值、readonly discovery 选择与调用预算见[具体执行约束](CHATGPT_LANGUAGE_GENERATION.md#rdc-调用预算与回退)。下文 deterministic 命令均默认由 Local terminal 执行；Reviewer Bundle 仍按 JIT 规则逐组导出。

## Reviewer Markdown evidence 格式

QC、re-QC 等新 Reviewer Markdown 必须先写入正式路径之外的临时 draft，再通过同一格式检查以原始字节、原子且不可覆盖地保存到正式目标：

```sh
go run -mod=readonly ./cmd/tour-i18n review-evidence save \
  --input /tmp/<review-draft>.md \
  --output <formal-review-evidence>.md
```

`surface-review evidence-scaffold` 已创建的正式待填写文件不另行复制或覆盖；Reviewer 完成填写后立即只读检查，`PASS` 后才执行正式 `surface-review record-a`：

```sh
go run -mod=readonly ./cmd/tour-i18n review-evidence check \
  --file data/locale-surface-reviews/<locale>/<review-id>.md
```

Glossary Review 如保存独立 Markdown，也使用 `review-evidence save`。两条命令只检查非空、UTF-8/BOM、LF、行尾空白和文件末尾换行格式，不修改 Markdown 内容、不作语言审核。格式失败时，只修复尚未被正式 receipt 绑定的当前 draft 或待审核文件；不得修改历史 evidence，不得自动重新审核。正式目标已存在时 `save` 必须失败，尤其不得覆盖已被 receipt 绑定 SHA-256 的 Markdown。

本文件是 Generation / Reviewer Bundle 的共享 authority。此 authority 修改后继续使用任何在途 ZIP 前，必须先执行该 bundle 对应的正式 current-check；只有检查真实判定 stale 时才按实际受影响范围重新导出。不得仅因本节新增格式规则而重译、重新审核、修改已有 A 结论或改写 finalization。

## Integrated Surface Reviewer handoff

维护者按[整站审核入口](SITE_V2_WORKFLOW.md#integrated-surface-reviewer-bundle)准备 `stage bundle-prepare --task integrated-surface`，审核后用 `stage integrated-surface-record`。单项入口保留 `site-content surface-reviewer-bundle` 对既有 current scope 或 prospective closures 的导出和对应检查。不得复用旧 `surface-review reviewer-bundle` 代替 Integrated payload。handoff 报告 Bundle path/SHA/bytes、scope identity/SHA、fresh/carried 实际 counts、CURRENT 结果与停止点；附件内直接读取完整 source/target、glossary、provenance 与 integration context，semantic RDC=0，carried 不重新 rating。输入不足返回 INPUT_GATE failure，不保存 language failed receipt 或 reopen；新输入使用新的 Reviewer invocation/review_id。正常 export/check/record 仍由 Maintainer Local terminal 执行，合法 FINAL PASS 直接消费。

Surface PASS 后的执行交接使用 [Activation canonical command contract](SITE_V2_WORKFLOW.md#activation-canonical-command-contract)：preflight 的 `--input` 是 package closure，stdout 为 ActivationPlan JSON；apply 只消费本包 fresh preflight 的 exact `prior_sha256`。该合同记录 flags、Surface binding、authority 顺序、真实 zh-CN 范例及失败恢复，不以 receipt 充当 closure，也不使用 transition 中的 coverage 猜顺序；交接止于 preflight 前时不得执行示例。

## QC / re-QC Reviewer Bundle 按需即时导出（JIT）

有顺序依赖的多组 QC / re-QC 只导出**当前下一次将交给 Reviewer 的一组**。首轮、在途旧组和修订后再审均不得预导后续工作集。

`quality-check reviewer-bundle` 包含导出时的当前完整 QC scope，不只绑定本组 Unit。前一组 `quality-check record` 后 machine scope 改变，提前导出的后一组 ZIP 会被 `quality-check reviewer-bundle-check` 正确判定为 stale or non-canonical；即使后一组 Unit bytes 未变，也不能沿用该 ZIP 或放宽 checker。

默认由维护者按[确定性阶段命令](DETERMINISTIC_STAGE_COMMANDS.md#formal-command-contract-v3)执行。阶段已完成的 scope、CURRENT 和 SHA 检查直接消费，不重复准备同一份输入。

1. 用 `stage review-prepare` 或上一阶段已授权的 Reviewer 输出，核实 Snapshot、predecessor、carry、完整 scope、当组 identity 和文件 SHA。只有当组 CURRENT 且停在独立审核时才交接。无可审项按返回的实际停止点处理。
2. 独立 Reviewer 交付完整 evidence 和 judgments。维护者按[原件格式](#reviewer-markdown-evidence-格式)用 `stage review-record` 绑定同一 ZIP、Markdown、真实 session 和判断集合。保存过的原件按原 SHA 续接。失败立即停止。
3. 仅在记录成功、仍有待审项且已授权下一组时，按新 scope 准备下一份 CURRENT ZIP。每组都需新的独立 Reviewer 请求和实际 invocation。

使用单项入口时仍按 `quality-check preflight`、导出当组、`reviewer-bundle-check`、核对 SHA、独立审核和 evidence save/check、记录的顺序执行。绑定 ZIP 的 record 内置 current-check。无 ZIP 的旧记录模式在记录前须另做相应检查。

正常首轮范围见[共享调度](SHARED_TRANSLATION_UNIT_LIFECYCLE.md#首轮调度与独立审核)。已有合法分组继续 JIT。successor Snapshot re-QC 按 current pending、stable index、同 kind、最多 60，Bundle selector 与 record 使用解析后的 lineage。

该调度减少无效 ZIP、重复 current-check/export 与 RDC/模型 calls；currentness、exact-set、A-only、Reviewer invocation 隔离及所有既有 gate 均保持不变，不新增 schema、state、receipt 或 CLI。

## 必填交接内容

current re-attestation/checkpoint 的交接另须区分 historical A 与 current machine eligibility，按[共享当前授权 contract](CURRENT_TRANSLATION_AUTHORIZATION.md)报告 exact compatible/affected/stale/unknown IDs、current validation 和是否真实落盘 authorization。affected 或 unknown 时不声称 current-authorized，不执行语言 replacement；返回协调角色处理 exact scope。checkpoint 不重写历史，也不代替 full Unified Review、独立 QC 或其他 consumer gate。

需要跨会话、交给维护者 Local terminal、等待明确继续、进入 HUMAN gate，或因失败停止时，最终回复依次提供：

1. 当前事实：locale、stage、`PASS` / `FAILED`，batch / review / Snapshot ID，真实完成数量，以及正式 evidence path 或 machine output。
2. 唯一下一步：根据当前 machine state 和正式 scope 指定一个动作、执行者与停止条件。有多个恢复选择时先说明阻塞，不猜测选择。
3. 附件 handoff：需要跨会话 ZIP 时，由 Local terminal 真实导出并执行 current-check，AI 消费合法 terminal evidence 后给出真实绝对路径、`sha256sum`、目标 session/role 和完整指令。尚未执行时先提供完整 Local terminal 命令，不 remote 代跑；禁止把占位路径、推测 hash 或未运行的检查写成事实。
4. Local terminal handoff：提供可直接粘贴的完整命令、前置 gate 与完成后的检查方法；不得在当前 shell 顶层设置 `set -e`、`set -u`、`set -o pipefail`，不得包含 `exit`。
5. 暂不能导出时：说明缺少终端、附件通道、current input 或其他真实原因，并给出正确的导出、current-check 与 SHA-256 命令，不能只写“请上传 ZIP”。
6. 失败交接：记录已完成事实、失败 stage、mutation 为 `none` / `known` / `unknown`、最小安全恢复路径。`mutation=unknown` 时禁止盲目重放写操作。
7. remote 调用披露：本 step 实际使用 remote call 时，报告 `REMOTE_CALLS_USED=<n>` 与 `REMOTE_CALL_REASON=<missing-machine-fact|failure-diagnosis|canonical-doc-read|maintainer-request>`；0 call 时省略。
8. TranslationUnit 语义任务指令：Reviewer handoff 必须提醒[先判归属](#上游原文与本地质量责任)、完整 current TU fresh judgment、B/C/D finding 前的 same-class scan，以及 category、可定位实例或 exact predicate + bounded scope；successor re-QC 还须检查 persisted category 的 scope 内完整 closure。revision Generation handoff 必须提醒 finding-anchored / locally complete 包含同一 category + bounded scope 内的 same-class complete sweep，examples 不默认穷尽修订边界，仅明确 exact-instance-only 时限于列举实例。禁止其他类别、无关润色及扩大正式 Unit/slot 或 protected representation 边界；不能确定是否同类或 scope 不清楚时 fail closed，保持不确定处并报告 ambiguity。细则分别见[Reviewer completeness](TRANSLATION_QUALITY_REVIEW.md#bcd-finding-完整性与-successor-re-qc)与[精确修订语义](TRANSLATION_TASK_SPEC.md#精确修订任务语义)。

Generation 遇到自然句法与 validator 冲突或疑似漏检而需要维护者决策时，失败交接还必须附上完整 source/candidate、protected token identity、真实 restore/validation evidence、预期 parser/render 或 Go 语义，以及至少一个 positive fixture 和保护现有边界的 negative fixtures；同时明确归类为译文缺陷、非法结构/代码变化、受保护内容破坏、validator 误报/漏报，或额外过度预检。只交付具体最小提案，不自行修改生产 validator。维护者未批准规则改造前不得以 retry、硬改自然译文或降低 gate 绕过；获批修复实施后，确定性规则误报按[共享 Revalidate 合同](RETRANSLATION_RUNBOOK.md#4-revalidatevalidator-修复后重验或恢复同一-attempt)重验原 candidate，或从仍 current 且原 invocation/provenance 精确绑定的同 attempt raw response恢复 `restore_failed` Unit。历史 failure 原 bytes 必须归档，不重新 Generation；真实译文缺陷仍停止并决定 exact retry。

闭环内外的正常 deterministic repository / shell workflow 默认均由维护者 Local terminal 按完整命令执行；AI 消费合法 FINAL PASS 后直接按既有顺序给出唯一下一步。附件上传、维护者决策、明确“继续”及 HUMAN gate 的停止边界保持不变；真实 FAILED / unexpected state / mutation=unknown 才进入 diagnosis，remote 调用遵守本合同必要性白名单并披露次数/理由。

## ZIP 交接模板

以下 `/tmp/<...>`、`<sha256>`、ID 与数量均为文档占位符，不是已生成附件：

```text
locale: <locale>
stage: <stage>
result: PASS
identity: batch=<batch-id> snapshot=<snapshot-id>
completed: <actual>/<scope>
evidence: <repository evidence path>
next: 把 <absolute-zip-path> 上传到独立 Reviewer session；完成该 ZIP 的一次独立 invocation 后停止。
bundle: <absolute-zip-path>
sha256: <sha256>
current-check: PASS
task: 对完整 current TU 做 fresh judgment，先判归属再评级，上游反馈单列；B/C/D finding 前做 same-class scan，尽量收全已观察实例，或给 exact predicate + bounded scope；successor re-QC 检查原 category 在 scope 内完整关闭，同类残留标为 same-class residual。
```

revision Generation handoff 在相同的真实 Bundle identity/path/SHA/current-check 与唯一停止点之后，使用以下对应角色指令；不得合并 Reviewer 与 Generation 职责。这些是交接文本，不是新增 machine 字段：

```text
task: 从正式 protected predecessor baseline 做 finding-anchored revision；locally complete 不等于只改列举实例。修复明列实例，并在 persisted category + bounded scope 内做 same-class complete sweep；仅明确 exact-instance-only 时限于列举实例。
boundary: 只修授权本地缺陷，归属争议交回，不扩 Unit/slot authorization，不改 protected 内容，不做其他类别或一般性润色，不整页重译；边界或同类归属不确定时保留不确定处并报告 ambiguity / blocker。输出仍为 tokens exact/unique 的 protected raw response，不重建 token mapping。
stop: 完成本次 exact revision 输出后交回既有 validation 与独立 re-QC；Generation 不给自己 rating 或通过决定。
```

以下仅为已有 predecessor 的 Tour 分组 re-QC 单项示例。不能用该上限截断正常首轮。占位命令必须标注“尚未执行”。

```sh
go run -mod=readonly ./cmd/tour-i18n quality-check reviewer-bundle \
  --locale <locale> --snapshot-id <snapshot-id> \
  --previous-snapshot-id <previous-snapshot-id> \
  --start-index <stable-index> --limit 60 \
  --output /tmp/<locale>-<snapshot-id>-qc-<stable-index>.zip
go run -mod=readonly ./cmd/tour-i18n quality-check reviewer-bundle-check \
  --bundle /tmp/<locale>-<snapshot-id>-qc-<stable-index>.zip
sha256sum /tmp/<locale>-<snapshot-id>-qc-<stable-index>.zip
```

## 真实流程示例

以下路径和 hash 仍是明确的占位示例；实际回复必须替换为已核验事实。

### Initial Generation validation PASS 后等待继续

```text
locale: <locale>
stage: initial TranslationUnit batch validation
result: PASS
batch: <batch-id>
completed: <actual>/<expected> validation passed
evidence: data/retranslation-runs/<locale>/<batch-id>/result.json
next: 按已授权的下一阶段与实际 scope 准备输入。
stop: 下一次独立语言 invocation 或新授权前。
```

### 每组 QC / re-QC record 后即时导出下一组

在同一预批准命令组内，先完成证据检查与本组 record，再读取 fresh scope。只有身份、counts、授权和下一步明确时，才即时导出下一组、检查并计算 SHA；记录后若进入 revision、需要新决定或出现失败即停止。每组仍由新的独立 Reviewer 请求执行。

### Revision 后导出 pending Reviewer ZIP

正常 Quality Check B/C/D revision 与 Surface reopen 精确 revision batch 默认且最多包含 60 个 TranslationUnits，Page / Example 分开，并只包含正式 finding 授权的精确 scope；legacy Final Review 的独立 30-Unit 审核限制不变。

按上文 JIT 合同消费新 Snapshot，核对实际 predecessor、carry-forward 和 pending 数量。使用单项入口时先做对应的 `quality-check preflight`。只交接当前一组，不能把 replacement 自动评为 A。

Glossary 变化前按 [Glossary Compatibility](GLOSSARY_COMPATIBILITY.md) 归档原 bytes；取得唯一 CURRENT Unified PASS 后，已有 Tour 先按[只读交接选择](GLOSSARY_COMPATIBILITY.md#只读交接选择)判断是否需要新证据。不得以会写入的 `assess` 探测。protected-input stale 使用 `retranslation export --allow-reexport --glossary-stale`，只导出有真实 input drift 的同 kind Unit，不伪造 QC/Surface finding。新 batch 普通 import/process 后建立当前 full Snapshot；交接列出实际 carried A 来源/compatibility chain、affected/pending exact-set，不能再笼统宣称全量重审或全部自动继承。

### Surface Review PASS 后移交 preview

以下是仅需 Tour 验收的预览示例。`record-a` 与 `check-a` 均通过后交维护者执行，停在 `PREVIEW SURFACE ACCEPTANCE: PASS`。Site v2 扩展须先通过适用的 Integrated Surface 与 Activation，再按[完整预览合同](SITE_V2_WORKFLOW.md#full-locale-preview-runtime-composition)交接。

```sh
go run -mod=readonly ./cmd/tour-i18n preview --locale <locale> --http 127.0.0.1:0
# 另一个终端使用上条命令打印的真实端口：
scripts/verify-preview-browser.py http://127.0.0.1:<port>/ <locale>
```

### 额度耗尽恢复

```text
locale: <locale>
stage: <stage>
result: FAILED
completed: <actual>/<scope>
last current evidence: <path>
failure: generation quota exhausted before <not-started unit/batch>
mutation: none
next: 额度恢复后由原 Generation role 从 <exact batch/staging/evidence> 继续；先核对 raw responses、result.json、validation、Snapshot/QC，禁止重复 import 或覆盖已有输出。
stop: 等待额度，或等待维护者批准安全批次边界上的 provider/model 变更。
```

额度耗尽不降低模型、A-only QC、current/exact-set、provenance 或任何 Production gate。

## 同 Unit representation bridge 的交接边界

restricted transport 的 ordinary QC capability failure 先按 [bridge Runbook](RETRANSLATION_RUNBOOK.md#same-unit-restricted-transport--ordinary-qc-bridge)交接 readonly preflight。报告 exact source/input/Unit identity、reviewed candidate SHA、原 Snapshot/QC evidence、逐 Unit 原 rating/finding、old/new representation identity、planned receipt path/SHA 与 `recorded=false, mutation=none`。工程 proof 不等于正式 receipt；Coordinator 单独授权 record 后才提供 Maintainer Local terminal 的 explicit `--record`。旧零输出 failure、raw、candidate、validation、QC 和 finalization 原样保留；record 后仍只允许新的 finding-anchored ordinary revision，不能重放旧失败 batch、替代语言 QC 或让 Generation 重建 token mapping。

此既有 bridge 也支持 exact Snapshot-selected passed WS1 retry，但 WS1 本身仍 deletion-only。
后续 fresh Independent ordinary QC B/C/D 与 exact Reviewer evidence 才授权新 revision；
原 WS1 raw/import/archive/codec/response 只提供 historical representation dependency。
必须分别证明旧 WS1 raw 与 source-owned 派生 ordinary template exact restore 同一 passed
candidate；不 Protect(candidate)、猜 target mapping 或扩大旧 repair scope。沿用现有
receipt/CLI/write-once contract，真实 preflight/record 前须重新完成 first-real-use gate，
无真实 record 授权时停止于 readonly planned receipt。
