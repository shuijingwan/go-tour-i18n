# 项目状态

## 当前交付状态

2026-12-31 核对，工程基线 `484fe428`。65 个社区 locale 的 Tour 均已上线。[生产身份](../production/identity.json) 记录各站点身份与 live 状态。每站可用的内容包另查 `locales/<locale>/content-scope.json`。仓库 Activation、Preview、Production 及维护者 HUMAN 各自需要对应证据。

- **zh-CN** 已完成 Site v2 生产验收。2026-12-17 在原 BASE 上取得的 PASS 保留原身份。后续完整复评和统一发布资产见 `f786d33c`，12 月 24 日的发布验收及仍待人工确认的视觉项见[延期记录](DEFERRED_ISSUES.md#di-20261212-002中文-docs-目录型标题与简介分隔符视觉拥挤)。
- **en-GB** 已完成 Site v2 升级。仓库激活见 `ad370525`，2026-12-30 Production 和维护者人工验收见 `400158d0` 的[发布记录](DEFERRED_ISSUES.md#di-20261224-002已有站点统计同意配置的一次性标准化迁移)。
- **ja-JP** 是下一门，已上线 Tour，尚未启动 Site v2 升级。`97e47902` 与 `484fe428` 对应的工程结论 `READY_FOR_AUTHORIZED_UPGRADE` 仅表示工程已就绪。尚未执行该升级的语言生成、审核、SEO 迁移、激活或发布。调度与后续维护按[逐站升级路线](LOCALE_ROADMAP.md#site-v2-逐站升级)。

维护者决定所有站点只使用 GA4，取消百度统计及原 V6 候选。[生产统计合同](PRODUCTION_RUNBOOK.md#生产统计配置)已改为 GA4 Advanced Consent Mode、Google CMP 和独立广告输入。仓库工程未部署。仅确认 zh-CN、en-GB 已加载 V5，其余站点待盘点。两站已消费的共享隐私正文第 64、65、68、71 槽仍含旧说明。上线前须完成独立工程复审、另批正式正文修订与语言审核、逐站配置授权、迁移及真实验收。见 DI-20261224-002、DI-20261213-002。

## 从哪里继续

- **来源**　从[源码清单](../data/site-source-manifest.json) 的 `adopted_projection` 读取 Content Scope 和 Page registry，逐文件核对来源。V2-C1 本轮已采用，见[上游决策与同步边界](SITE_V2_ARCHITECTURE.md#10-上游来源与-v2-c1)。后续共享英文 Tour UI 和课程 SEO 已在 `01bc6c9b` 登记。
- **语言**　同一 locale 沿用一份全站术语表。以[统一语料](../data/glossary-source-corpus.json) 的 v2 投影、实际 contributors 和 contexts 为准。按[共享生命周期](SHARED_TRANSLATION_UNIT_LIFECYCLE.md)区分首次完整生成、在途批次、日常增量和获批的完整独立复评。
- **执行**　已上线站点从[首次升级](SITE_V2_WORKFLOW.md#已上线-tour-首次升级)核对现有成果和当前授权。由维护者按[确定性阶段命令](DETERMINISTIC_STAGE_COMMANDS.md)操作，语言生成与审核分属独立会话。工程验收不能替代语言或发布验收。待办与核销依据见[延期事项](DEFERRED_ISSUES.md)。

## 历史记录 · 基线与架构

**自此至文末均为历史记录。** 各节的“当前”、待办、命令、模型、规模和停止点仅指当时的工作。原决策、故障、修复和 SHA 用于追溯，恢复工作从上方入口核对当前资格。

### 2026-12-13 V2-C1 Complexity Reassessment 与交付优先

- 决策前驱 `b0375f97`；BASE `db076098077c07d3cef1b85a2cf56ff52777f587`，固定 TARGET `560077d51958213ba3e68f647ceaaff2addfb977`。154 文件差异评估完成，未采用新 source。
- 维护者接受先完成 BASE 上 zh-CN SEO 独立审核与必要正式 gate、六项产品修复增量发布及 Production acceptance，再独立评估并授权持续增量同步优化，最后按固定 TARGET 正式同步。当时 `SOURCE_SUCCESSOR=DEFERRED`，保留重开授权，不恢复 Issue 等待条件。
- Codex readonly preflight 报告的首个 blocker 为 source storage/current package authority 绑定 BASE，另有真实 Page source 和 SEO ID 接续缺口。未来优化使用本轮真实差异验收，优先复用现有机制和未受影响成果，不默认全量重译、重审、历史重建或新增 authority；重点减少重复耗时验证。当时没有授权实施架构改造。
- 差异证据位于 SSD 临时目录 `$HOME/.cache/go-tour-i18n/tmp/v2-c1-assessment.kZlZ7DkQ/`；name-status SHA256 `c16e6959dcfb50ba751943cc49320a80b82f85c5e8a2a37d7d8315c6b30337c6`；若临时目录已清理，可用固定 BASE/TARGET Git objects 重算，不以临时文件替代正式 source authority。无 source、corpus、语言或 Production mutation。


### 2026-12-13 V2-C1 维护者重新授权

- 维护者决定重开本轮一次 upstream sync，不再等待 #81596、#81958 合并；#81336、#81482 已关闭。此项替代 2026-10-06 的四个 Issue 全部完成前置条件，canonical gate 见 Architecture 第 10 节。
- 该次起初只授权 upstream workspace fetch、固定目标与 exact diff 评估；正式 source successor 尚未批准或执行，原 frozen baseline、历史语言证据、现有 Production 保持有效。
- 仅处理真实受影响 source/package/Unit；不默认全量重新翻译、不自动随 upstream master 漂移、不因剩余 Issue 以后合并自动再同步。


### 2026-10-07 AdsUnsupported 正式冻结与 golang/go#81958 production 修复

- 维护者根据 `golang/go#81958` 的官方链接要求正式冻结 `AdsUnsupported` exact set：`sw-TZ`、`kk-KZ`、`fa-IR`、`am-ET`；四门 publication 继续为 `Standard`，不得加入 `GoLocal`。`GoLocal` 仍且仅为 `zh-CN`、`fr-FR`、`de-DE`、`ko-KR`。
- `internal/tourpolicy` 现在同时承载彼此独立的 publication / advertising classification；Site v2、旧 Tour runtime、policy CLI、Production browser 与 first-production preflight 复用同一 advertising authority，不从 tag/语言名/广告平台列表推断，也不在 `production/identity.json` 保存 policy。
- `AdsUnsupported` 对 `/`、`/translation/`、`/tour/**`、Learn、Docs 与 future Site v2 surfaces 全站禁用广告；GoLocal 仍只限制 Tour 广告并保持既有 owner-content/navigation semantics；Standard 维持原广告能力。原“unsupported explicit locale set 尚未冻结”的 Site v2 Production blocker 已解除。
- 本轮 repository 修复不执行 Preview/Production/deploy/browser 全量 regression，也不向 `golang/go#81958` 自动回复；四门 production 实际部署并完成正式 machine/browser verification 后，再由维护者回复 Go maintainer。

### 2026-10-06 跨项目 66-locale pre-real-data commercial execution order 已冻结

- 唯一 planning authority 为 [Locale 路线图](LOCALE_ROADMAP.md#5-跨项目-66-locale-广告收入潜力默认执行顺序)：当前 Go project 仍为 **65 个 `production_state=live` community locale**；跨项目 commercial target pool 为当前 65 + `en-US`，共 **66** 个目标。
- 官方 Go English source authority 仍是 <https://go.dev/tour/> 的 generic `lang="en"`；仅在 commercial scheduling 层视为覆盖 `en-US`。不新增 `en-US` Go locale、hostname 或 Production identity，不作 source identity conversion。当前 Site v2 / future Go content package campaign 跳过 rank 1 `en-US`，从 rank 2 `zh-CN` 开始；其他项目按 canonical source covered → skip 规则保持其余相对顺序。
- 基础 ranking 唯一最终目标是长期广告收入潜力；proxy 只用于估计。ad-platform support、GoLocal、official-link 不进入基础商业 ranking。`sw-TZ` / `kk-KZ` / `fa-IR` / `am-ET` 保留维护者明确授权的项目级生态 override，只改变该项目实施顺序，不改变 66-locale base order。
- 当前冻结顺序立即用于 Site v2 campaign、future content package 和未来多语言项目，不重新开放全球候选研究。future one-time empirical re-ranking 仍等待 V2-C1 后足够真实运行数据，与当前执行顺序分离；在此之前不按 CPM 文章或单一平台 policy 反复调整。
- 该轮仅更新 docs / planning authority，没有修改 production identity、locale registry、language assets 或 review evidence；V2-C1 当时仍暂缓，未执行 benchmark、翻译、Production 或 Git commit/push。

### 2026-10-06 Site v2-D Runtime / Localization Workflow Foundation

- 新 authority：[Site v2 workflow](SITE_V2_WORKFLOW.md)。neutral `internal/site` 提供 opt-in coverage resolver、真实 missing-route 404、直接官方 navigation fallback、frozen redirect exact/subtree semantics、local canonical/sitemap 与 advertising policy；现有 Tour runtime/Playground/SEO/publish 入口没有切换。
- shell 两个独立 English source 与 parser contract 已通过受限静态升级正式绑定 global Content Scope；原 Tour package identity 保持 `926ee5bf113ecc24d9128ed4531e740092f2ca88f6f154cf101f6b8478ed83a9`。Learn/Docs 从未变的 frozen ZIP 提取 49 page + 7 data，共 56 localizable sources、2,646 internal linguistic slots（v2 parser；formal Page TU=49，structured data=7）；6 redirect/18 asset 不生成语言单元。
- 当时的 full glossary Generation transport、独立 Reviewer transport/QC、A-only finalization、V2-B semantic compatibility lineage、package-atomic activation 与 read-only exact reconciliation hook 已建立。Versionless Locale Architecture 与 shared corpus/structured-assets contract 已收敛；formal Page stable index 1–49，当时 Generation/QC 固定 30/19 两组，slot packing仅internal diagnostic。旧Tour completion与历史 evidence保持兼容，新Generation必须unified corpus Review PASS。
- final architecture focused tests PASS；统一 corpus 为 373,363 projected UTF-8 bytes，identity 为 `c7fd8d5aff9593c04dbc5e03f3e6a4976ccb263eb444dc4a4015de05bfcf6822`。隔离扩展 fixture 证明旧 Tour 122 TU carry、新 Learn/Docs 56 文件进入 integrated Surface reviewed scope，不重新审核旧 Page。最终一次 `content-scope check --all` 为 `CURRENT locales=65`，global identity 为 `4549ffd8ef832d38968e9118661160c7cfc2207f9fe83fb08a2f5ae36868b212`。当时 65 locale 仅持有 Tour completion，shell/learn-docs 均 incomplete；现有 glossary、语言、Snapshot/QC/Surface/SEO evidence、Production identity/live state 均未改写。
- V2-D foundation 当时保留的唯一 advertising blocker 是维护者尚未冻结 unsupported locale explicit set；该 blocker 已于 2026-10-07 通过正式冻结 sw-TZ/kk-KZ/fa-IR/am-ET 解除，见[广告与发布合同](SITE_V2_ARCHITECTURE.md#9-advertising--publication)。该历史 foundation 阶段仍未执行翻译、benchmark、V2-C1、upstream fetch/pull、Preview/Production、commit/push。

### 2026-10-06 pre-V2-C1 正式冻结与调度更新

- `golang/website@db076098077c07d3cef1b85a2cf56ff52777f587` 是当时冻结的正式英文来源，后续已完成接续。V2-D → 模型 benchmark → 连续 learn-docs-v1 campaign → independent review/atomic activation → frozen-baseline Preview/Production 均获调度允许；本轮不执行语言生成或 Production。
- 当时暂缓 V2-C1，不阻塞 campaign/Production，不增加联网 drift gate。四个 Issue 的等待条件已于 2026-12-13 取消。
- 最终 sync 逐 package/file/route/dependency/content-unit reconciliation，仅真实 affected scope stale/revision/re-QC/Surface refresh；unaffected 成果结合 V2-B lineage 复用，历史 evidence 不改写，whole commit 不等价于全 locale stale。当时保留的未来真实数据排序原则现明确为一次 empirical re-ranking；当前 campaign 已按上述同日新决策使用冻结的 66-locale pre-real-data 商业顺序，Go 跳过 `en-US`，从 `zh-CN` 开始。

### 2026-10-06 Site v2-A Architecture / Content Scope

- 正式架构 authority：[Site v2 Architecture](SITE_V2_ARCHITECTURE.md)。public naming 冻结为 `Go Learning & Documentation Translations`，legacy repository/module/Production identity 保持；`site-v1`、`site-v2` 与增量 `learn-docs-v1` 分离。
- `data/site-content-scope.json`、离线 frozen inventory snapshot、65 个独立 `locales/<locale>/content-scope.json` 已建立。bootstrap 只读复用/验证真实历史 Surface / A-only QC finalization、完整 candidate/source identity、canonical ready candidates、metadata/SEO、glossary gate 与 live registry/deployment identity；sparse completion authority 只持久记录 `tour-v1=complete`，另外两个 package 从缺席推导 incomplete，不绑定未完成 package identity。Tour public canonical routes 为 `/tour/`、`/tour/list` 与 103 个 `/tour/<article>/<section>`，共 105 个；内部 catalog identity 未变。
- Surface evidence 真实区分为 36 个 `current` 与 29 个 `historical-verified`；后者仅证明可信 Site v1 completion，不冒称新的 current Surface A 或 Production 授权。shared English UI / registry whole-identity freshness debt 与 glossary/config compatibility implementation 已纳入 V2-B，历史 evidence 未改写。
- V2-A 的 frozen baseline 为 `db076098077c07d3cef1b85a2cf56ff52777f587`，exact inventory 80 files：49 page + 7 data（56 localizable）、6 redirect、18 asset。YAML 与 HTML-comment JSON Redirect 均纳入 inventory；`modules/pruning.md` 是 redirect-only，不作为 canonical page。Security canonical 为 `/doc/security/**`；本轮没有 upstream sync、runtime activation、翻译、Production、publish/deploy 或 Git commit/push。
- V2-A 当时交接于完成停点。原同步等待条件已撤销，后续采用记录见[上游历史](../UPSTREAM.md)。

### 2026-10-06 剩余 IndexNow closeout 全部完成

- 维护者重新执行正式 `scripts/indexnow-closeout.sh` 恢复此前 deferred 的 `et-EE`、`de-CH`、`en-GB`、`en-AU` 与 `he`，全部复用既有 locale-specific key，未重新生成 key、未修改 Production 配置。
- `et-EE`、`de-CH`、`en-GB`、`en-AU` 均在首次 probe HTTP 202 后按正式 bounded policy 复用同一 key/payload 重试，最终分别取得 `IndexNow bootstrap: PASS (sitemap_urls=105 submitted_urls=105)` 与 `IndexNow closeout: PASS`。
- Hebrew 第一次恢复仍在 public key verification 返回 `EOF`；随后再次使用同一正式入口与现有 key，取得 `IndexNow bootstrap: PASS (locale=he sitemap_urls=105 submitted_urls=105)` 与 `IndexNow closeout: PASS (locale=he)`。
- 对应 deferred issues `DI-20260929-002`、`DI-20261003-001`、`DI-20261004-001`、`DI-20261005-001`、`DI-20261005-002` 均已核销为 `resolved`。仓库记录中的剩余 IndexNow closeout 已全部完成；后续调度以 `docs/LOCALE_ROADMAP.md` 更新后的 V2-A / V2-B / deferred V2-C 顺序为准，不因此自动执行 upstream source sync。

### 2026-10-05 Hebrew 第 65 门 locale 正式 live，IndexNow closeout 暂缓

- Hebrew（`he` / עברית）已完成 Glossary Review、122/122 TranslationUnit 独立 QC A-only、Surface finding 定向 revision / re-QC、promotion、schema v2 Course SEO、Locale Surface Review `20261005-he-stage-a-002` PASS、preview automated acceptance 与 visual HUMAN gate，并完成首次 Production machine/browser acceptance；`first-production finalize` 已 PASS，当前 `production_state=live`，public URL 为 <https://he-go-dev.shuijingwanwq.com/>。
- `production/identity.json` 当前验证为 `production identity: PASS (65 locales)`；Hebrew 是固定 65 门 community locale 中最后完成正式 Production lifecycle 的 locale。
- Google Search Console 与 Bing Webmaster Tools 的正式 sitemap `https://he-go-dev.shuijingwanwq.com/sitemap.xml` 已由维护者提交。
- Hebrew IndexNow closeout 尚未完成：第一次 `scripts/indexnow-closeout.sh --locale he` 生成 locale-specific key 并取得 `PROVISIONING PASS`，随后 public key verification 返回 `EOF`；第二次执行正确复用同一 key 并再次取得 `PROVISIONING PASS`，随后同一 public key verification 返回 `read: connection reset by peer`。两次均未取得 `IndexNow bootstrap: PASS` 或 `IndexNow closeout: PASS`。
- 本次 IndexNow failure 不回滚或改变 Hebrew 已完成的 Production、Surface Review、Google/Bing sitemap submission 结论；现有 key 与 provisioning 保留。维护者明确决定后续有空时再继续正式 IndexNow closeout，不重新生成 key、不重复修改 Production 配置。对应 deferred issue：`DI-20261005-002`。

### 2026-10-05 en-ZA 首次 Production 与 search closeout 完成

- en-ZA（English (South Africa)）已完成 Glossary Review、122/122 TranslationUnit 独立 QC A-only、promotion、schema v2 Course SEO、Locale Surface Review `20261005-en-ZA-stage-a-001` PASS、preview automated acceptance 与 visual HUMAN gate，并完成首次 Production machine/browser acceptance；`first-production finalize` 已 PASS，当前 `production_state=live`，public URL 为 <https://en-za-go-dev.shuijingwanwq.com/>。
- Google Search Console 与 Bing Webmaster Tools 的正式 sitemap `https://en-za-go-dev.shuijingwanwq.com/sitemap.xml` 已由维护者提交。
- `scripts/indexnow-closeout.sh --locale en-ZA` 已完成：首次生成 locale-specific key，provisioning PASS；probe 首次返回 HTTP 202 后按正式 bounded policy 复用同一 key/payload 重试，最终 `IndexNow bootstrap: PASS (sitemap_urls=105 submitted_urls=105)`，`IndexNow closeout: PASS`。

### 2026-10-05 en-AU 首次 Production 完成，IndexNow closeout 暂缓

- en-AU（English (Australia)）已完成 Glossary Review、122/122 TranslationUnit 独立 QC A-only、promotion、schema v2 Course SEO、Locale Surface Review `20261005-en-AU-stage-a-001` PASS、preview automated acceptance 与 visual HUMAN gate，并完成首次 Production machine/browser acceptance；`first-production finalize` 已 PASS，当前 `production_state=live`，public URL 为 <https://en-au-go-dev.shuijingwanwq.com/>。
- Google Search Console 与 Bing Webmaster Tools 的正式 sitemap `https://en-au-go-dev.shuijingwanwq.com/sitemap.xml` 已由维护者提交。
- en-AU IndexNow closeout 尚未完成：首次 `scripts/indexnow-closeout.sh --locale en-AU` 生成 locale-specific key，后续两次均正确复用同一 key；三次均为 `PROVISIONING PASS` 后在 public key verification 对 `https://en-au-go-dev.shuijingwanwq.com/<key>.txt` 返回 `EOF`，因此未取得 `IndexNow bootstrap: PASS` 或 `IndexNow closeout: PASS`。
- 本次 IndexNow failure 不回滚或改变 en-AU 已完成的 Production、Surface Review、Google/Bing sitemap submission 结论；现有 key 与 provisioning 保留。后续有空时仅使用正式入口与现有 key 恢复，不重新生成 key、不重复修改 Production 配置。对应 deferred issue：`DI-20261005-001`。

### 2026-09-20 动态选择语言生成提供方

- 每个新 locale 在正式 generation 开始前，根据当时真实资源状况选择普通 ChatGPT 或 Codex 作为 Generation provider，两者均使用 GPT-5.6 Sol + High，并原则上在整个 locale generation 中保持不变；Codex 同时继续承担 repository code/docs/config/schema/workflow/tooling 与复杂诊断职责。
- 独立 ChatGPT GPT-5.6 Sol + High Reviewer session 继续负责 Glossary Review、TranslationUnit QC / re-QC 与 Locale Surface Review。provider selection 不新增 schema、receipt、machine gate 或 locale state 字段，现有全部质量与 Production gate 保持不变。
- schema v2 Course SEO 按实际 provider 记录 `provider=chatgpt|codex` 与 `model=gpt-5.6-sol-high`；`course-metadata localization-bundle` 是两种 Generation provider 共用的 deterministic transport，semantic authority 与正式 mutation 仍属于现有 Course SEO workflow。

### 2026-09-16 ChatGPT 正式语言生成执行路径

- 普通 ChatGPT GPT-5.6 Sol + High + Remote Desktop Commander 当时成为正式支持且推荐的语言生成环境，覆盖 locale glossary、UI catalog、article metadata、TranslationUnit initial/revision/真实 retry 和 schema v2 Course SEO localization；Codex GPT-5.6 Sol + High 当时保留为语言生成 fallback，并主要用于 repository code/docs/config 修改与复杂诊断。
- TranslationUnit workflow、manifest schema、validation、Candidate Snapshot、逐 Unit Quality Check A-only、machine finalization、promotion、Locale Surface Review 与 Production gate 均未改变。生成与正式 ChatGPT review 使用不同 conversation/session。
- `retranslation export --generator codex|chatgpt` 只在未显式给出 `--batch-id` 时选择自动 prefix；默认仍为 `codex`。`chatgpt-<locale>-NNN` 与 `codex-<locale>-NNN` 共享 numeric namespace，latest export 与 next number 按 numeric suffix 决定，跨 prefix 重复 suffix fail closed。
- ChatGPT TranslationUnit 执行先在 batch 内隐藏 staging directory 完成整批 raw responses 和格式/术语/token 检查，再整体原子 rename 为 `raw-responses/`；现有 process/retry 继续承担正式 restore、validation 与 attempt provenance。未新增 importer，也未修改任何历史 batch/evidence 或正式语言资产。
- schema v2 Course SEO 结构不变；普通 ChatGPT localization 记录 `provider=chatgpt`、`model=gpt-5.6-sol-high`，正式 `course-metadata.json` 仍仅由 assemble/refresh CLI 机械生成。

### 2026-09-11 upstream source 同步

- upstream 基线已由 `b3fc6537086f09e88cb3c1ecd09bd47c31c54241` 更新至 `master@db076098077c07d3cef1b85a2cf56ff52777f587`。Tour 范围实际只变化 `welcome.article` 与 `static/css/app.css`；93 个 Example 与两个条件源均未变化。
- `welcome/2` 的 “Go local” 列表新增法语、德语、韩语和简体中文链接，protected structure 因此变化。人工确认 article、section、route 和标题均未变化后，使用正式 source-change reconciliation 保留原持久 ID；catalog 重建后的最终 preview 为 103 个 Page、93 个 Example 和 2 条条件源全部 unchanged。
- 官方 CSS 为真实 `.output > pre > span` DOM 新增 `text-wrap: wrap`。本项目现有 `.output > pre` 上的 `white-space: pre-wrap` 与 `overflow-wrap: anywhere` 会由 span 继承，已经覆盖官方溢出场景且保留更完整的多语言布局修复；本轮不机械覆盖或重复添加 CSS，并以真实 span DOM 浏览器测试回归。
- 全部 10 个 locale 的 `welcome/2` status 仍绑定旧 source hash `c1c8c34d…`，与新 catalog source hash `709f808e…` 不同，已正确进入 stale。本轮未执行 TranslationUnit 重译、Quality Check、promotion、Locale Surface Review、build、publish、deploy 或 Production；现有 production release 不变。

### 2026-08-28 production CDN 整站缓存统一

- `go-dev.shuijingwanwq.com` 的 EdgeOne 新增整站规则：节点缓存 TTL 30 天、强制缓存关闭。首页 `/` 与课程页 `/tour/welcome/1` 已实际确认 `MISS → HIT`。
- Cloudflare 现有 shared-assets Cache Rule 扩展为同时匹配 `assets-go-dev.shuijingwanwq.com` 与 `ja-go-dev.shuijingwanwq.com`，规则名为 `assets + ja-go-dev 缓存 1 个月`；两者 Edge Cache TTL 均为 1 个月。
- `ja-go-dev.shuijingwanwq.com` 首页和课程页均已实际确认 `MISS → HIT`；响应继续保留现有 Browser Cache 行为，不把浏览器缓存强制设为 1 个月。
- shared-assets 已完成正式 11 文件 production deployment；`SHA256SUMS`、`course-ad.css`、`course-ad.js` 精确 Custom Purge 后均确认 `MISS → HIT`，公网 SHA-256 为 11/11 一致，三个非 allowlist boundary 路径均保持 404。
- 后续 language production release 更新后必须主动刷新对应 hostname CDN 缓存：zh-CN 使用 EdgeOne Hostname 刷新 `go-dev.shuijingwanwq.com`，ja-JP 使用 Cloudflare Custom Purge by Hostname 刷新 `ja-go-dev.shuijingwanwq.com`。shared-assets 继续按部署脚本输出的实际 changed URLs 精确 purge。
### 2026-08-28 课程广告 ABCD 自然流量实验上线

- 共享课程广告实现提交：`b6551ac32aed6c145dc7407290c46641a0202b59`。
- 四组均为 Responsive AdSense：A=`3362554728` / max-width 336px，B=`1260537939` / 468px，C=`4220340824` / 728px，D=`4728596962` / unrestricted Responsive control；自然流量各 25%。
- 同一浏览器 tab session 使用 `sessionStorage` 保持稳定分组；存储不可用时回退当前 window 内存。Angular SPA mount/unmount、Auto Ads、局部 layout protection 与无全局 DOM observer 的共享架构保持不变。
- shared-assets 已更新 production origin；Cloudflare 对 `SHA256SUMS`、`course-ad.css`、`course-ad.js` 执行精确 Custom Purge，随后三个 URL 均确认 MISS → HIT，公网 allowlist SHA-256 11/11 通过，三个非 allowlist boundary 均保持 404。
- zh-CN 已部署 `/data/go-tour/releases/20260828-zh-CN-b6551ac`，连续 3 次 localhost health 与 public acceptance 均通过；EdgeOne 对 `course-ad.css`、`course-ad.js` 执行精确缓存清除。
- ja-JP 无需重新部署 language release；其 production 课程广告 CSS/JS 来自已更新的 shared-assets。
- production 浏览器验证：zh-CN 实际分到 C，`welcome/1 → welcome/2` 后仍为 C / `4220340824` / max-728；ja-JP 实际分到 A，SPA 下一页后仍为 A / `3362554728` / max-336。两站均保持 responsive `auto` 行为。
- 不为验证实验而人工刷齐四组；后续直接使用自然流量和 AdSense Ad unit 报表比较各组表现。


### 2026-08-27 upstream source 同步

- upstream 基线已由 `645042eb697eaf69e33a9af00c6b5b3fffdead5a` 更新至 `master@b3fc6537086f09e88cb3c1ecd09bd47c31c54241`。Tour 实际仅更新 `flowcontrol.article` 的 init statement 措辞，以及 `methods.article` 中 `any` 是 `interface{}` 别名的说明；93 个引用 Example 与两个条件源无变化。
- `flowcontrol/1` 自动保持身份；`methods/14` 因保护结构变化被 preview 标为 ambiguous，人工核对 article、section、route、标题和 `.play` 引用不变后映射回原 ID。catalog 重建后最终 preview 为 103 个 Page、93 个 Example 和 2 条条件源全部 unchanged，未新增、删除、移动或重编号 ID。
- 本轮未翻译 TranslationUnit、未进行 Locale Surface Review、未执行 promotion 或发布。`flowcontrol/1` 与 `methods/14` 的 canonical status 保留历史 source hash，因而为 stale；现有 production release 仍使用 `645042e…`，待二者完成 stale retranslation 后再推进生产基线。

### 2026-08-24 ja-JP Tour production 上线

- ja-JP 已在 <https://ja-go-dev.shuijingwanwq.com/> 正式上线，公网使用 Cloudflare Free；data root 为 `/data/go-tour-ja-JP`，服务为 `go-tour-ja-JP.service`，监听 `127.0.0.1:4000`。
- 当前 ja-JP release 为 `/data/go-tour-ja-JP/releases/20260824-ja-JP-164fecdd`。
- 非中文 production 共享静态资源由 <https://assets-go-dev.shuijingwanwq.com/> 提供；旧 `assets.go-dev.shuijingwanwq.com` 已废弃并清理。
- Playground 已允许 `https://go-dev.shuijingwanwq.com` 与 `https://ja-go-dev.shuijingwanwq.com` 两个正式 Origin。ja-JP compile、fmt 和浏览器实际运行均已通过。
- ja-JP sitemap 已验证 105/105，host mismatch=0、HTTP failure=0；`robots.txt` 正确指向 <https://ja-go-dev.shuijingwanwq.com/sitemap.xml>。

- 当时的 upstream 基线为 `golang/website` 的 `master` 分支 commit `db076098077c07d3cef1b85a2cf56ff52777f587`；翻译运行时使用仓库内固定的最小 Tour 源码闭包，外部 checkout 仅用于同步与校验。
- 当前目录包含 103 个正式发布页面和 2 条单独保留的 `#appengine:` 条件源审计记录；两个条件 Section 去标记后同时投影为 `welcome/4`、`welcome/5`。
- 唯一维护 CLI 是 `cmd/tour-i18n`。
- 页面身份使用 `data/tour-pages.tsv` 中冻结的持久 `page_id`，不会以页面位置或临时语义 key 替代。
- 项目根 `.env` 的安全加载已完成：系统环境变量优先，`.env` 不覆盖已有值；`/.env` 被 Git 忽略，`.env.example` 可提交。

## 历史记录 · 翻译执行与校验

- 2026-09-16 起，正式 TranslationUnit 翻译支持 `export → ChatGPT GPT-5.6 Sol High staged generation → raw-responses/ → process → automatic validation`，Codex GPT-5.6 Sol High 保留为 fallback；逐 TranslationUnit Quality Check 由独立 ChatGPT session 执行。仓库根 `AGENTS.md` 是自动导航入口，`docs/CHATGPT_LANGUAGE_GENERATION.md` 与 `docs/CODEX_TRANSLATION.md` 分别定义两种执行环境。
- 正式模型输入由 batch `manifest.json`、manifest 列出的全部 `inputs/*` 与 `locales/<locale>/glossary.yaml` 共同构成，缺一不可；glossary 必须在生成译文前读取。
- Retry 只用于 `restore_failed`、`validation_failed`；validation 通过后的 Quality Check B/C/D 使用新的 revision batch。当前 production gate 是 QC 全 A 后的 machine finalization。
- 历史上 zh-CN 103 页由 ChatGPT 完成、提升并发布的事实不变；本次调整只增加后续正式生成执行路径，不重写历史 evidence。

- GLM-5.2 单页完整 `present.Section` 翻译执行器已完成；request、response 和 validation 按 locale、page_id、source hash 与 attempt 编号保留。
- 正式模式对一个 source 最多执行 3 次完整页面 attempt；失败后进入 `blocked`，blocked 页面不能继续正式重试。
- `translate run -dev` 仅用于单页开发校准：每条命令只执行 1 次 attempt，可从 pending 或 blocked 继续且不受正式三次上限约束；失败回到 pending，成功进入 ready。正式批量翻译不得使用 dev 模式。
- 正式发布投影中，`welcome/1` 使用去除条件标记后的 `a remote server.` 分支，本地原始 Tour 仍使用 `your computer.` 分支；`welcome/4`、`welcome/5` 使用去除 `#appengine:` 标记后的完整 Section。candidate validator 会拒绝 projected source/candidate 中残留的 appengine 标记，并继续校验 present 结构、directive、链接 target、行内代码和预格式化代码。
- legacy present 程序字体语法已按官方语义保护：例如 `` `package`rand` `` 作为一个完整代码单元，语义内容为 `package rand`，token 恢复后仍逐字保持原始 present 源写法。
- 固定 zh-CN 翻译提示词与 glossary 控制说明已统一为简体中文；protected token 必须完整、唯一，且不得修改、删除、复制或伪造。为适应目标语言自然语序可以调整 token 位置，但不得破坏链接、代码、directive、预格式化等结构关系；这是面向后续多语言扩展的结构安全原则，不是中文特例。
- protected token 已记录 kind 元数据。恢复前严格检查总数、未知 token、缺失和重复，不再要求全部 token 保持一条全局原始顺序；随后按模型响应中的实际 token 顺序确定性规范化独立 inline-code token 的外部边界。`` `package`rand` `` 等 legacy 单一代码 span 继续作为完整单元保护，不会被拆分。
- 预格式化 Go 教学代码已支持安全翻译自然语言行注释：所有非注释代码逐字保护，注释内引用的 Go 标识符单独保护；candidate validator 会独立检查注释结构、非注释字节及标识符的数量、大小写和顺序。
- candidate validator 基于 present 解析结果校验斜体、粗体和 program span 的类型与结构。inline-code 校验内容和数量（多重集合）及 program span 安全，但不再根据跨语言出现顺序判断技术语义；legacy program span 继续完整保护。跨语言技术语义是否正确不伪装成静态结构校验能力，仍须由提示词与人工审核把关。
- link target 继续严格校验内容、数量和自身顺序；preformatted block 继续严格校验内容、块顺序和代码安全；directive 继续严格校验内容、数量、自身顺序和 Section 归属。Section 拓扑、预格式化块与 directive 的 Section 归属均受校验；源中位于 Section 尾部的 directive 在候选中仍必须位于尾部。
- zh-CN glossary 对强制链接 label 使用 protected token 确定性恢复，例如 `A Tour of Go` → `Go 语言之旅`、`previous` → `上一页`、`next` → `下一页`、`Run` → `运行`、`Format` → `格式化`；validator 仍执行防御性术语与禁用译法检查。
- 已支持 ready candidate 单页本地预览。运行 `go run ./cmd/tour-i18n preview -id welcome/1 -locale zh-CN` 会在 `/tmp` 创建临时 Tour 内容副本，只替换目标 Section，不修改仓库正式 `_content`。

### 2026-08-10 翻译输入架构实验

- 已提交 `62b1b1a feat: 增加翻译输入实验与最小保护能力`，新增 `--raw-input`、`--minimal-protect` 和受控同进程开发重试 `--dev-attempts`。
- `--raw-input` 将完整 production 页面直接发送给 GLM-5.2，不执行 protected token/restore；`flowcontrol/6` 首次真实 raw-input 请求即通过统一 validator，usage 为 1,403 tokens。该页旧默认 protected-token attempts 1～3 的失败，属于完整 inline-code 结构为适应中文语序换位后被旧保护/恢复逻辑误判。
- `methods/24` 两次纯 raw-input 均真实破坏 present 结构：模型会为 `.play methods/images.go` 追加参数，并将链接普通标签中的 `image`、`image/color` 自行改为新的 inline code；完全 raw 当前不足以作为默认生产方案。
- `--minimal-protect` 当前只保护完整 `.play` directive。`methods/24` 的唯一 `.play` token 被模型原样且恰好一次保留，并精确 restore，directive 问题消失；但链接普通标签新增 inline code 仍存在。随后已增加该失败的针对性 retry feedback 与同进程 `--dev-attempts`，后续实验又出现 font span count mismatch，说明当前 minimal-protect 尚不足以稳定替代默认完整保护流程。
- 当前结论是：大量 protected token 并非越多越好，会增加提示上下文、restore 复杂度，并可能妨碍符合中文习惯的自然语序调整；完全 raw 又不能稳定保护 present 机器结构。长期方向应为“原始页面优先 + 少量真正高风险机器结构保护 + 严格统一 validator + 针对性 retry feedback”。目前暂停继续扩大 minimal-protect，不主动为每种潜在结构增加保护规则；成熟的默认 protected-token 流程继续作为正式翻译路径。
- 正式翻译状态与 candidate 已恢复至实验前状态；真实实验 attempts 审计继续保留在 `data/translation-runs`。

### 2026-08-17 翻译质量与 Translation Engine 评估

- 对 7 个代表页的 Default protected-token 信息损失审计确认：157 个保护标记没有隐藏任何需要翻译的英文自然语言，hidden translatable English 为 0 项、0.00%。Default 与 minimal-v1 都保留完整页面级自然语言上下文。
- 5 个固定页面的重复实验确认，GLM-5.2 在实际 API Request 相同的情况下 response 仍存在运行间波动，且波动可能改变 validator pass / fail；项目不推测服务端原因。
- 5 页 × 2 模式 × 3 次的重复实验中，Static Context 未显示稳定优势：Default usable/planned 为 12/15，Static Context 为 9/15。Default protected-token 继续作为当前正式翻译执行路径，不再优先投入 minimal-protect / Static Context 的细微调优。
- 已完成 `methods/24`、`concurrency/7`、`concurrency/11` 三页，ChatGPT、Codex、GLM-5.2 三种候选来源，ChatGPT、DeepSeek、GLM-5.2、豆包四个 judge 的 12 次匿名评审。ChatGPT 获得 8/12 第一名；排除 ChatGPT self-judge 后仍获得 5/9 第一名，当前是下一阶段最值得优先验证的高质量翻译来源。
- 截至 2026-08-17 本轮实验结束时，zh-CN 103/103 ready、canonical candidates 与 production 均保持不变；本轮实验不意味着现有 103 页必须重翻，也不表示 ChatGPT 已接入正式 Translation Engine。
- 当时确定的下一阶段是设计尽可能自动化的 ChatGPT retranslation staging，先保存独立候选并与现有 canonical candidate 比较，达到替换标准后才考虑正式切换，不立即覆盖现有译文。
- 完整实验设计、排名、统计、质量观察和工程决策见 [TRANSLATION_QUALITY_EXPERIMENTS.md](TRANSLATION_QUALITY_EXPERIMENTS.md)。

### 2026-08-18 ChatGPT 全量重译、canonical promotion 与最终验收

- 已完成 zh-CN 全部 103 个正式页面的 ChatGPT 整页重译、批次 process/retry、统一 validator、独立语义审计和正式 canonical promotion。最终语义质量审计为 A=103、B/C/D=0；当前仓库 canonical candidates 103/103 均为本轮正式提升后的 ChatGPT 译文。
- 重译历史封存在 `data/retranslation-runs/zh-CN/chatgpt-zh-CN-001` 至 `011`，作为不可变 evidence。最终 revision 包括 Batch 009、010、011；`methods/17`、`methods/19` 最终来自 Batch 011。两个正式 retry 页面为 `moretypes/1` attempt-002 和 `concurrency/1` attempt-002。
- retranslation workflow 已完整实现 export/process/retry/promote。process 重新生成 Default protected input，并完成 raw response → restore → batch candidate → validator；retry 要求连续 raw attempt 和 validation history。promotion 默认 dry-run，只有显式 `--apply` 才修改 canonical/status；每页优先使用包含该页的最新批次，最新批次失败时禁止回退旧成功候选。
- promotion preflight 验证 Catalog 与 manifest metadata、source/input hash、saved input、当前 glossary 重建的 protected input、最终 raw attempt 的连续 provenance、restore 与历史 batch candidate 的字节一致性，以及 locale-aware canonical validator。历史 batch candidate 不会被修改；plan 分开记录原始 `source_candidate_sha256` 和最终 `candidate_sha256`。
- batch candidate → canonical candidate 边界采用唯一允许的确定性 EOF normalization：只移除多余尾部 LF，最终保证恰好一个 LF，不改变正文、中间空行、尾部空格或其他字节。正式 apply 结果为 103 pages、102 changed、1 unchanged、EOF normalized=80；apply 后 dry-run 为 0 changed、103 unchanged。
- promotion 后 103/103 状态均为 `ready`，原 `Attempts` 与 `SourceSHA256` 保留，canonical path 正确，note 记录来源 ChatGPT batch。promotion 数据一致性审计与 `status check` 均通过；正式 canonical promotion 数据提交为 `bfa9f929dd0f425adc97ba4b6ae390a8a50e071a`，验收测试基线提交为 `d2595f3d57cc2ea8c7a4df3034fb03e8c4c325b0`。
- `go test -mod=readonly -count=1 ./...` 全部通过。临时 production publish bundle 成功，结果为 `ready=103`、`pending=0`、`blocked=0`、`pages=103`、`articles=7`；`release.json` 正确，`SHA256SUMS` 全部通过，bundle 不含 status、candidates、retranslation-runs 等开发态数据。
- 临时 production binary HTTP 验收通过：103/103 正式课程路由与 7/7 article endpoint 均返回 HTTP 200；首页、`/tour/`、`/tour/list`、robots、sitemap、script 正常；`welcome/1` 使用 remote execution 分支；HTTP transport 正常且 SocketTransport 未启用；`/socket` 和保留路径按设计禁用。sitemap 仍为 104 个唯一 URL（首页 + 103 页），是否加入 `/tour/list` 使其变为 105 是独立 SEO 后续事项。
- 本轮 ChatGPT canonical 已生成正式 production release `/data/go-tour/releases/20260818-zh-CN-45f4cad`，对应仓库 commit `45f4cad98e67c01dac705559781e2311b75b0948`，`published_at=2026-08-18T13:22:48Z`。production deployment 脚本执行成功并以退出码 0 结束，`/data/go-tour/current` 已切换至该 release；service 为 active，origin 与 public acceptance 均为 HTTP 200，deploy lock 已清理。
- 最终线上验收全部通过：首页、`/tour/`、`/tour/list`、`robots.txt`、`sitemap.xml`、`tour/script.js` 均返回 HTTP 200；103/103 正式课程路由返回 HTTP 200；7/7 `/tour/lesson/<article>` 公网响应与本次正式 release 本地 binary 响应逐字节完全一致。新 canonical marker“每个 Go 程序都是由包组成的。”已在线，旧 marker“每个 Go 程序都由包构成。”已不再出现。
- production runtime 验收确认 `HTTPTransport=true`、`socketAddr` 为空、Playground base 为 `https://play.go-dev.shuijingwanwq.com:8443`，SocketTransport 未启用；`/socket`、`/socket/anything`、`/_/share` 均按设计返回 404。真实 Run 成功并输出 `ONLINE_RUN_OK`，真实 Format 成功且输出包含 `ONLINE_FMT_OK`。sitemap 当前仍为 104 个唯一 URL。

## 历史记录 · zh-CN 课程正文完成状态

- 当前仓库／当前 production 的统一 TranslationUnit workflow 共 122 个 unit：103 个 Page 与 19 个 eligible Example；另保留 93 个 referenced Example source inventory 和 2 条条件源页面审计记录。当前状态为 `ready=122`、`pending=0`、`blocked=0`。
- 103 个正式发布页面均已完成翻译；当前 canonical 103/103 为 2026-08-18 正式提升后的 ChatGPT 整页译文，状态为 `ready`。最终语义质量审计为 A=103、B/C/D=0，缺失、重复和额外页面均为 0。
- 此前第一阶段译文及其全局质量审计仍是重要历史基线；本轮 ChatGPT 重译通过 Batch 001–011 保留完整 evidence，并经独立语义审核、全量 promotion preflight 与 production bundle/HTTP 验收后完成 canonical 切换。
- 特殊投影已纳入上述审计：`welcome/1` 使用 appengine remote 分支 `a remote server.`；`welcome/4`、`welcome/5` 使用完整 `#appengine:` 条件 Section 去前缀后的投影。
- 已形成的翻译执行结论继续有效：Protected Token 保护 payload 与结构角色，允许为目标语言自然语序调整位置但不得破坏 present 结构；静态校验持续覆盖链接、代码、directive、预格式化块及其拓扑关系。`flowcontrol/10`、`moretypes/1` 的校准和 raw-input/minimal-protect 实验均已形成结论，不是当前待办。

本阶段 glossary 已新增 preferred 术语：`standard library` → `标准库`、`iteration` → `迭代`、`loop condition` → `循环条件`。新增 mandatory 术语：`type switch`、`type switches` → `类型选择`，`type assertion`、`type assertions` → `类型断言`，`interface value` → `接口值`，`interface type` → `接口类型`，`concrete type` → `具体类型`。`square root`、`Newton's method`、`derivative` 等单页术语暂不加入。

`generics/1` attempt-004 与 `methods/20` attempt-001 共同证明，全局 protected token 顺序要求会误伤正确的跨语言自然语序；该调整是通用多语言恢复与候选校验修复，而非单页特例。

## 历史记录 · 公共 UI 本地化完成状态

- 第一阶段公共 UI 本地化已经完成。UI 文案与课程 `.article` 翻译继续分开维护，且未将官方英文 UI 直接硬编码替换为中文。
- 统一 locale UI catalog 位于 `internal/tour/ui/`：`en.json` 是冻结 upstream UI source/canonical catalog，`zh-CN.json` 是第一阶段正式中文 UI catalog。实现使用 JSON locale 数据、Go `embed` 和标准库加载，并严格校验 key coverage 与 message kind；正式 locale 缺 key 会初始化失败，不提供英文 fallback。
- 当前为一个构建/进程选择一个 locale 的构建时单语言体系，不实现运行时动态语言切换；未引入数据库、Web 审校平台或第三方复杂 i18n 框架。新增语言原则上只需增加合法 locale JSON 并通过完整性校验，无需修改 catalog loader 注册代码。
- 已完成的 consumer 包括：
  - 页面框架：`html lang`、页面 title、顶栏“Go 语言之旅”及主题切换的 `aria-label` / `alt`。
  - JavaScript 公共 UI：TOC、`Waiting for remote server...`、feedback 入口及 feedback issue 模板。
  - 课程列表：`欢迎来到 Go 语言之旅`、5 个模块标题和 5 个模块说明。模块 title 为 plain message；description 保持冻结 upstream 的 rich HTML 语义并受严格受限 markup 校验，第一项保留 go.dev 链接。
  - 编辑器：`Syntax` → “语法高亮”、`Imports` → “导入”、`Run` → “运行”、`Kill` → “终止”、`Format` → “格式化”、`Reset` → “重置”。
  - 执行状态：`Program exited` → “程序已退出”。
- 已通过 `tour-i18n preview --locale zh-CN --id basics/6` 的实际浏览器检查：强制刷新后页面框架、`/tour/list`、模块标题和说明、go.dev 链接及编辑器已接入文案均正常；中文长度未造成明显布局问题，保留英文的 on/off 实际观感可接受。单页 preview 只替换目标 Section，因此列表页和 TOC 中其他课程 title / description 仍显示英文是该 preview 机制的既定行为，不是公共 UI 本地化遗漏。

### 第一阶段主动保留项与部署边界

- CSS 生成的 `on` / `off` 继续保持 upstream 原样；不为两个状态词修改 CSS、DOM 或 Angular。
- `404 page not found` 继续使用 Go 标准库 `http.NotFound`。这是低频异常路径，第一阶段不为本地化接管标准库 404 行为。
- playground 动态技术状态（例如 `killed`、`status N.`）继续保持 upstream / 技术状态原样。
- HTTPTransport 部署变体的 `Go vet failed.`、`Go build failed.`、`Error communicating with remote server.` 对应 message 继续保留在 catalog；production runtime 已确定使用 HTTPTransport，当前运行链路保持 upstream 的技术错误文案边界。

### Upstream 同步维护结论

- UI consumer 开始前的基准为 `519cc38`。经 SHA-256 / 文件核对，以下 upstream-facing 文件在该基准时与冻结 upstream `e11dacba76c5aae474746e9eedee19693f492803` 一致：`_content/tour/template/index.tmpl`、`_content/tour/static/js/app.js`、`_content/tour/static/js/controllers.js`、`_content/tour/static/js/directives.js`、`_content/tour/static/js/values.js`、`_content/tour/static/partials/list.html`、`_content/tour/static/partials/editor.html`。
- 当前 UI 本地化对 upstream 的改动集中于文案绑定、少量 i18n 接线和数据来源替换，未进行明显 UI 结构性重构。未来 upstream 同步时重点复核上述少量 consumer 文件；继续遵守“低收益 + 高侵入的边缘文案宁可保留 upstream，不为零英文扩大维护面”的原则。
- 已提供受限的人工 source 同步维护入口：先以 `upstream preview --source-root <website>` 只读检查，再人工复制已确认的 `_content/tour` 变化；当 Page route 与 conditional identity 保持不变时，使用 `catalog write --allow-source-change` 重建三个 source catalog。该命令不修改 locale status、candidate、review evidence 或 translation runs；Page 新增、删除、移动和无法识别的身份变化仍会拒绝。

#### 2026-08-20 upstream source 同步、stale retranslation 与生产验收

- active frozen upstream baseline 已从 `e11dacba76c5aae474746e9eedee19693f492803` 更新至 `645042eb697eaf69e33a9af00c6b5b3fffdead5a`。
- 本次官方 Tour source 的实际变化为：`welcome.article` 删除旧的简体中文社区翻译链接；`basics.article` 将 `var` 改为 inline code 标记；93 个 referenced Example source 均无内容变化。
- 同步流程为：`upstream preview --source-root ~/code/go-website-upstream` → 人工复制并确认 source 变化 → `catalog write --allow-source-change`。最终 preview 为 Page `unchanged=103`、`content_changed=0`；Example `unchanged=93`、`content_changed=0`；conditional `unchanged=2`；`safe for catalog write=true`、`manual mapping required=false`。
- catalog source hash 更新后，`welcome/2` 与 `basics/9` 的既有 `ready` status 因 source revision 变化进入 stale。`retranslation export` 已支持将 `ready + stale` 的当前 source revision 重新导出，而不会因历史 `unit_id` 已存在而永久跳过。
- 已生成 Batch `chatgpt-zh-CN-013`，包含 2 个 Page unit：`welcome/2`、`basics/9`。两页均完成 `export → ChatGPT raw response → process → restore → validation → Translation Quality Review → promotion`；process 结果为 `restore_passed=2`、`restore_failed=0`、`validation_passed=2`、`validation_failed=0`；review 为 2/2 approved，均为 A。
- promotion preflight 结果为：`unit_count=122`、`page_count=103`、`example_count=19`、`changed_count=2`、`unchanged_count=120`、`review_approved_count=122`、`can_apply=true`。apply 后状态为：`status OK: 122 translation units for zh-CN (103 pages, 19 examples)`。
- 本次真实 upstream revision 场景修复了两个 promotion 问题：历史 batch 属于旧 source revision 时，不应阻塞当前 Catalog，也绝不能 fallback 为当前 source 的 promotion evidence；stale canonical status 是“当前 source 需要重新 promotion”的合法过渡状态，只要当前 source revision 已有完整的 passed validation 和 approved review evidence，promotion 应允许原子更新 candidate/status。
- 修复后的规则为：历史 batch 保持不可变；promotion 仅在 source metadata 与当前 Catalog revision 匹配的 batch 中选择最高 batch number；旧 source revision evidence 被保留但不参与当前 revision promotion；当前 revision 没有 evidence 时进入 MissingEvidence；stale status 仅在当前 revision 的 preflighted promotion evidence 覆盖该 unit 时允许 apply；apply 后恢复严格 `CheckStatus`。对应正式提交为 `a1112043fd82234f2c2ba91e9a119719dbc7e7f7`（`fix: 支持 upstream 变更后的重译 promotion`）。
- 2026-08-20 当时仓库／production 的统一 workflow 状态为：translation units=122、Pages=103、eligible Examples=19、referenced Example source inventory=93、conditional source records=2、`ready=122`、`pending=0`、`blocked=0`、articles=7。93 个 Example 是被引用的 source inventory，不是 93 个需要翻译的 Example；只有当前 upstream source 含普通自然语言注释的 19 个 eligible Example 进入 locale translation/status/review/promotion workflow，其余 74 个直接继承 upstream source。
- 最终本地验收已完成：`go test ./...` 全部通过；`tour-i18n build --locale zh-CN` 输出 `ready=122 pending=0 blocked=0 pages=103 articles=7`；production publish bundle 在本地成功。其 `release.json` 为 `schema_version=2`、`upstream_commit=645042eb697eaf69e33a9af00c6b5b3fffdead5a`、`translation_units=122`、`pages=103`、`eligible_examples=19`、`articles=7`、`execution_transport=http-playground-proxy`、`execution_provider=play.golang.org`、`local_socket_enabled=false`。
- 本次 upstream revision 与 Batch 013 的 stale retranslation 已于 2026-08-20 正式部署。当前线上 production release 为 `/data/go-tour/releases/20260820-zh-CN-6ae139c`，`current` 已原子切换至该 release；`deploy-production.sh`、service health 与公网 acceptance 均通过。当前 production workflow 为 `ready=122`、`pending=0`、`blocked=0`、`pages=103`、`eligible_examples=19`、`articles=7`，upstream 为 `645042eb697eaf69e33a9af00c6b5b3fffdead5a`。

## 历史记录 · 完整语言正式投影与本地预览完成状态

- 当时的 upstream 为 `master@db076098077c07d3cef1b85a2cf56ff52777f587`。
- 当前 production release 的 zh-CN workflow 仍为 `ready=122`、`pending=0`、`blocked=0`。仓库已切换至新 source baseline，`welcome/2` 在完成正式 stale retranslation 与 promotion 前不再满足当前 source 的 ready gate；catalog 仍为 103 个 published pages、19 个 eligible Example 和 2 条 conditional source records（另有 93 个 referenced Example source inventory）。
- 已完成全部 103 页 canonical candidate、全局翻译质量审计、zh-CN 公共 UI 本地化、完整语言正式投影与完整语言本地预览。
- `tour-i18n build --locale <locale>` 从 catalog、locale status 与 canonical ready candidate 构建完整正式投影；它拒绝 pending、blocked、缺失、额外或非 canonical candidate，不回退到英文或旧译文，也不修改 candidate、status 或 catalog。
- `tour-i18n preview --locale <locale>` 直接复用完整投影能力启动本地预览；带 `--id <page_id>` 时继续是单页 candidate preview。
- zh-CN 完整投影验收结果为 `articles=7`、`pages=103`、HTTP `103/103`。全部 catalog page_id 的 `/tour/<page_id>` 页面返回正常 zh-CN Tour HTML，且对应 lesson Section 可渲染。
- `welcome/1` 的 remote server 分支、`welcome/4` 与 `welcome/5` 的完整条件 Section 去前缀投影均已在完整正式投影和 HTTP 验收中通过；zh-CN 公共 UI 与关键静态资源也已验证。

## 历史记录 · Article/lesson metadata 多语言本地化完成状态

- 在 103/103 HTTP 验收后的人工浏览器截图中，发现 7 个 article 的课程导航主标题仍直接使用 upstream 英文。进一步审计确认同一文档层还存在 7 个 `present.Doc.Subtitle`。
- 根因是当前 103 个 `page_id` catalog 只覆盖顶层 `present.Section`，不覆盖 article 文档根级的 `present.Doc.Title` 与 `present.Doc.Subtitle`；因此 Section candidate 校验、状态以及 103/103 HTTP 页面状态验收均不会定义或校验这一层译文。
- 已新增独立的 locale article metadata 资源：`locales/<locale>/article-metadata.json`。该资源不属于 Section candidate、公共 UI 或 status；每个正式 article 单独维护 `title` 和 `subtitle`。
- metadata loader 由 catalog 动态推导正式 article 集合并严格校验：article 集合必须精确一致，title/subtitle 必须非空；缺失、额外、重复或无法解析的 metadata 都会失败，不允许 fallback 到 upstream 英文。
- 完整 projection 与单页 candidate preview 共用 metadata 应用路径。完整 projection 最终重新解析每个 article，并断言 `Doc.Title`、`Doc.Subtitle` 与 locale metadata 完全一致，同时继续校验全部 103 个 canonical Section。
- 当前仓库／当前 production 的 zh-CN 状态为：103/103 Section Page candidate ready、19/19 eligible Example ready（合计 `ready=122`、`pending=0`、`blocked=0`）；article metadata 7/7；title localized 7/7；subtitle localized 7/7；公共 UI 已本地化。
- 修复后完整预览确认课程导航 lesson title 与 lesson description 均已中文化；全部 103 页 HTTP 验收继续为 103/103，且未发现同类根级 upstream 英文 metadata 残留。article metadata 不计入正式页面数，catalog 仍为 103 个 published pages。

## 历史记录 · Production runtime、publish bundle 与上线验收

- production runtime 已完成并正式部署：正常浏览器 Run / Format 使用 `HTTPTransport` 直连自建 ZgoCloud 固定代理的 `/compile` 和 `/fmt`，由其转发到官方 Playground `play.golang.org`；不再经过阿里云 Go 服务端。旧的 `/_/compile` 和 `/_/fmt` 服务端代理仍保留作为兼容/回滚路径，并按 go.dev 要求保留 form 编码；不注册本地 `SocketTransport` 或 `socket.NewHandler`。
- production runtime 的 `/socket` 普通请求和 WebSocket Upgrade 均返回 404；`/_/share` 当前未启用并返回 404；未知 `/_/` 路径不会落入 Tour SPA。production 主机不执行用户提交的 Go 程序，真实 Run / Format 已完成公网验收。
- production publish bundle 已在 commit `e4a8fe0 feat: 增加确定性的生产发布包生成` 中完成。正式命令为 `go run -mod=readonly ./cmd/tour-i18n publish --locale zh-CN --output <directory>`，输出包含 `bin/tour`、`_content/`、`release.json` 和 `SHA256SUMS`。
- publish 构建时将 locale 固定进 production binary；binary 从自身相邻的 `../_content` 定位内容，不依赖当前工作目录，不需要运行时 `--locale` 或 `--content`。bundle 不包含 candidate、status、translation-runs 等开发期数据。
- 2026-08-18 历史 release bundle 的验收结果为：`ready=103`、`pending=0`、`blocked=0`、`pages=103`、`articles=7`；103/103 课程页面、7/7 lesson JSON、103 个 Section、title/subtitle 和公共中文 UI 均通过验收。
- 两次 publish 在相同源码、Go 工具链和 GOOS/GOARCH 下逐文件一致；185 个 bundle 文件 SHA-256 校验全部通过。真实 Run / Format、`/socket` 404、WebSocket `/socket` 404、`/_/share` 404 及未知 `/_/` 404 均已验证。
- 当前正式上线状态：production release 为 `/data/go-tour/releases/20260820-zh-CN-6ae139c`，`current` 已指向该 release；release manifest 为 `schema_version=2`、`locale=zh-CN`、`published_at=2026-08-20T15:04:14Z`、`upstream_commit=645042eb697eaf69e33a9af00c6b5b3fffdead5a`、`upstream_commit_time=2026-08-20T05:56:11Z`、`translation_units=122`、`pages=103`、`eligible_examples=19`、`articles=7`、`execution_transport=http-playground-proxy`、`execution_provider=play.golang.org`、`local_socket_enabled=false`、`goos=linux`、`goarch=amd64`。`deploy-production.sh` 已完整成功执行：本地 bundle preflight、远端 permissions 与 SHA-256 verification、staging → final release、current 原子切换和 service restart 均通过；`go-tour.service` 为 active (running)，日志确认以 remote Playground execution 在 `http://127.0.0.1:3999` 服务 zh-CN，连续 3 次 localhost HTTP health check 均为 200，首页 `https://go-dev.shuijingwanwq.com/` 的 public acceptance 为 HTTP 200，且 `/`、`/tour/welcome/2`、`/tour/basics/9` 均为 HTTP 200。部署未发生自动回滚。页面访问链路为浏览器 → EdgeOne → 阿里云 Nginx → Go Tour；正常 Run / Format 链路分别为浏览器 → `https://play.go-dev.shuijingwanwq.com:8443/compile` 或 `/fmt` → ZgoCloud Nginx → `https://play.golang.org/compile` 或 `/fmt`。ZgoCloud 是本项目自建固定反向代理，不是 Go 官方服务；`play.golang.org` 才是最终官方 Playground provider。正常生产 Run / Format 不再经过阿里云 Go 服务端，旧 `/_/compile`、`/_/fmt` 仍保留为兼容/回滚路径。`go-tour.service` 监听 `127.0.0.1:3999`；remote Playground execution 保持，`local_socket_enabled=false`，production `/socket` 与 `/socket/` 仍为 404，生产服务器不执行用户提交的 Go 程序。
- ZgoCloud 正式接口已完成真实验收：`/compile` POST 返回 HTTP 200，`/fmt` POST 返回 HTTP 200，CORS OPTIONS 返回 204，错误 Origin 返回 403，GET `/compile` 返回 405，未知路径返回 404，旧 `/_/compile` 与 `/_/fmt` 返回 404；HTTP/2 正常。443 继续由 Wstunnel 使用，8443 由 Nginx 使用，WireGuard 与 Wstunnel 未受此次部署影响。
- 桌面 Firefox 已完成真实生产浏览器验收：Run 实际请求为 `POST https://play.go-dev.shuijingwanwq.com:8443/compile?backend=...` 并返回 HTTP 200，示例输出为 `Hello, 世界` 和 `程序已退出。`；Format 已切换至 `https://play.go-dev.shuijingwanwq.com:8443/fmt`，响应 CORS 允许来源为 `https://go-dev.shuijingwanwq.com`。
- 本次发布发现重要的 EdgeOne 缓存运维问题：新 release 切换后，缓存的 `/tour/script.js` 仍可能使浏览器继续请求旧的 `/_/compile`。定向刷新 `https://go-dev.shuijingwanwq.com/tour/script.js` 并重新加载页面后，Run / Format 立即切换到 ZgoCloud 新接口。今后涉及前端执行路径变化时，发布验收必须检查 Network 中的实际请求目标，必要时定向刷新该脚本缓存。
- 2026-08-13 手机端在未开启 VPN 的真实网络环境下完成生产 Run 验收：页面正常使用，点击“运行”后结果很快返回，用户体感明显优于迁移前阿里云 → Google/Playground 路线偶发卡顿的情况。该实测证明新浏览器 → ZgoCloud → `play.golang.org` 链路在该公网环境下可用且响应快速；结合此前 ZgoCloud → `play.golang.org` 连续测试和桌面浏览器验收，多层证据支持本次迁移方向有效，但不据此推断所有中国大陆运营商和所有时间均稳定。
- “生产 Playground 执行链路迁移至 ZgoCloud 固定代理”已完成生产部署和真实用户验收。后续仅进行运维观察（包括 ZgoCloud 执行稳定性）；是否删除阿里云旧 `/_/compile`、`/_/fmt` 兼容代理，留待后续评估，不作为当前必须执行事项。
- 旧 release `/data/go-tour/releases/20260811-zh-CN-925d59d` 继续保留用于回滚；临时 4005 smoke 实例已停止，服务器上传压缩包已清理。此次 smoke 中远程 Playground 曾返回上游 502，属于已知外部依赖波动，不视为本次发布失败。
- 2026-08-13 已完成 production 自动部署脚本首次真实生产验证。脚本提交为 `3852bc1c2b001ed1fa3c640c28aaa696f6ab9c80 feat: 添加生产发布自动部署脚本`；基于 release `/tmp/go-tour-release-20260813-zh-CN-3852bc1`（`locale=zh-CN`、`ready=103`、`pending=0`、`blocked=0`、`pages=103`、`articles=7`）完成上传、权限归一化、SHA-256 校验、权限验证、current 原子切换、服务重启、连续健康检查和公网验收。首次健康探测为 `active + HTTP 000`，随后连续 3 次 `active + HTTP 200` 后才判定成功，验证了连续 localhost 健康检查的必要性。最终 current 为 `/data/go-tour/releases/20260813-zh-CN-3852bc1`，deployment lock 已释放，service 与 localhost 均正常，正式域名返回 HTTP 200；未发生回滚、人工恢复或 staging/lock 残留。
- 2026-08-12 已完成生产入口域名迁移：正式生产域名为 <https://go-dev.shuijingwanwq.com/>，A Tour of Go 继续使用 `/tour/` 路径。迁移原因是避免 `go-tour.../tour/...` 中 Tour 语义重复，并为未来可能扩展 go.dev 的其他翻译内容保留更宽泛的站点入口；此次仅迁移生产入口，不是应用重新部署，既有 release、commit、`go-tour.service`、`/data/go-tour/` 和生产链路均不变。
- 旧域名 <https://go-tour.shuijingwanwq.com/> 继续保留 Cloudflare DNS 与 EdgeOne 接入，但仅作为 EdgeOne 永久 301 入口：`go-tour.shuijingwanwq.com/*` 重定向至 `go-dev.shuijingwanwq.com` 同路径并保留查询参数；不再回源。实测 `/tour/welcome/1` 返回 HTTP/2 301，Location 正确指向新域名。
- 新域名已完成 Cloudflare CNAME → EdgeOne、HTTPS 证书、HTTPS 回源及回源 Host 切换；源站为 `121.40.248.29`，正式回源 Host 为 `go-dev.shuijingwanwq.com`。Nginx 使用 `/usr/local/nginx/conf/vhost/go-dev.shuijingwanwq.com.conf` 和对应新证书，反向代理仍为 `http://127.0.0.1:3999`；旧 go-tour 虚拟主机、证书及备份配置已从源站清理。
- 服务器 OneinStack 正式维护目录统一为 `/root/oneinstack`；旧版已在完成验收后清理。新虚拟主机通过当前 OneinStack 的 `./vhost.sh --proxy --dnsapi` 创建，使用 Cloudflare DNS provider、Let's Encrypt、HTTP → HTTPS 和 `proxy_pass http://127.0.0.1:3999`。敏感 API 凭据不记录于本文档。acme.sh 当前仅保留 `go-dev.shuijingwanwq.com` 的 `ec-256` Let's Encrypt 记录，旧域名续期记录及证书已清理。
- OneinStack 自动生成配置中会截获 Tour 静态资源的两段 `location` 已删除；`/tour/static/css/app.css` 和 `/tour/static/lib/codemirror/lib/codemirror.css` 均已验证返回 200。当前环境使用 `nginx -t && service nginx reload` 使配置生效；`service nginx configtest` 不可用，仅支持基础 LSB 动作。
- 最终验收：新页面 `/tour/welcome/1` 返回 200，新静态资源返回 200，旧域名按预期 301 至新域名；浏览器中文页面、HTTPS、地址栏保持 go-dev 及 Go 示例远程运行均已验证。此前一次远程运行超时为偶发问题，随后运行成功，不属于本次域名迁移阻塞项。
- 部署期间已解决动态链接 glibc 兼容、release 目录权限和 Nginx systemd 接管问题。Cloudflare 仅负责 DNS，正式流量经过 EdgeOne，不采用 Cloudflare 双层代理。

## 历史记录 · 第一阶段上线冻结

- Section：103/103 ready；article metadata：7/7；公共 UI：已完成；production publish：已实现并正式部署；production 自动部署脚本：首次真实生产验证通过；浏览器最终验收：通过；生产 Playground 执行链路迁移至 ZgoCloud 固定代理：已完成生产部署和真实用户验收。
- 本轮 ChatGPT 全量重译、canonical promotion、upstream revision stale retranslation、正式 production release、生产部署和线上最终验收均已完成。当前在线 release 为 `/data/go-tour/releases/20260820-zh-CN-6ae139c`，正式服务内容已切换至 upstream `645042eb697eaf69e33a9af00c6b5b3fffdead5a` 的 122-unit workflow（103 Pages、19 eligible Examples）。

## 历史记录 · 第一阶段原计划（已被后续状态取代）

- `/tour/list` 是否加入 sitemap（104 → 105）作为独立 SEO 完整性事项评估；当前 sitemap 仍为 104 个唯一 URL，不将该事项混入已完成的重译与上线状态。
- 按冻结 upstream 基线与现有同步规则继续评估后续 upstream 同步。
- 在复用现有 locale catalog、validator、projection、publish 与 deployment 能力的基础上，评估未来其他语言扩展。

## 历史记录 · 站点首页、公共页脚与项目互链

- 根路径 `/` 已从课程自动跳转改为 locale 化的项目首页；`/tour/` 继续承载 A Tour of Go，当前没有 `/about` 页面。
- 首页以构建时选定的 UI locale 渲染项目介绍、当前翻译项目、项目状态、语言版本、项目链接及面向读者的翻译与校验说明；不实现运行时语言切换。
- `internal/tour/project.go` 是稳定项目配置的单一来源，包含正式站点、官方 Tour、GitHub、Issues、开发记录、upstream、备案和版权主体 URL/标识。
- publish 在 bundle 内 `_content/tour/site-metadata.json` 生成 locale、显式 production bundle 发布时间、upstream commit / UTC 时间、课程页数和 article 数；运行时首页读取该文件。发布时间由 `publish --published-at <RFC3339 UTC>` 显式提供，因此不是 Git commit、服务启动或请求时间。
- production 发布时间只属于生成出的 release metadata：源码 `_content/tour/site-metadata.json` 是 `go run ./tour` 与 preview 使用的开发态 metadata，不保存或回写真实 production `published_at`，开发态首页显示“开发环境”；publish 仍在 bundle `_content/tour/site-metadata.json` 和根 `release.json` 写入同一真实发布时间，production 首页继续显示该发布时间。
- 所有主模板页面都使用公共页脚：项目身份、首页、GitHub、开发记录、版权和 ICP 备案入口。页脚采用普通自然文档流，非 fixed、非 sticky：首页正常显示 footer；`/tour/list` 的 footer 位于课程列表自然末尾并横跨页面；`/tour/<page>` 的 footer 位于课程主体和翻页导航之后，并横跨整个 Tour 页面。footer 不属于左侧 `.slide-content`，不再存在 fixed footer 的永久底部预留、`--site-footer-height` 一类高度补偿或 JavaScript 滚动监听；课程内容超过一屏时，footer 会在自然页面滚动到末尾后出现。
- 右侧 editor 的底部越界已修复：`#explorer + div` 原本同时使用 `top: 32px` 和 `height: 100%`，导致 wrapper 下移后仍保持完整高度并进入 footer 区域；现调整为 `top: 32px` 与 `height: calc(100% - 32px)`。人工验收确认 editor 在 footer 上方自然结束、footer 全宽完整显示且无遮挡，editor 内部纵向滚动正常。
- 正式生产域名为 <https://go-dev.shuijingwanwq.com/>；公开页面不展示旧 go-tour 域名。博客 → go-dev / GitHub 的反向链接仍属于仓库外待办，需由博客侧另行维护。
