# 官方上游基线与同步原则

## 文档用途

本文档记录 `go-tour-i18n` 所基于的官方上游版本、首次 Tour 范围导入及后续同步规则。Site v2 增量 Content Scope 与版本边界见 [Site v2 Architecture authority](docs/SITE_V2_ARCHITECTURE.md)；public rename 不改变 module/repository/Production identity。

各语言提交或跟进官方 Issue 前，可查阅[上游反馈索引](docs/UPSTREAM_FEEDBACK.md)，按源码位置和具体问题核对已有记录。

## 当前上游信息

- 仓库 URL：<https://github.com/golang/website.git>
- 示例本地只读目录：`$HOME/code/go-website-upstream`（可按实际环境调整）
- 历史导入分支：`master`（不实时跟踪）
- 固定 commit：`db076098077c07d3cef1b85a2cf56ff52777f587`
- Go 版本：`go1.26.0 linux/amd64`
- 首次确认日期：2026-08-02
- 首次 Tour 范围源码导入日期：2026-08-02

## 导入范围

本项目不是完整的 `golang/website` 镜像。首次导入只提取独立 Tour 运行、测试、解析和渲染所需的源码、英文课程、示例、模板、静态资源和测试辅助代码，并尽量保留上游相对路径。

逐文件的原样复制或改造关系记录在 [UPSTREAM_MANIFEST.tsv](UPSTREAM_MANIFEST.tsv)。其中 `exact` 表示逐字节一致，`adapted` 表示为独立 module、内部 import path 或 Tour 边界进行了最小改造。

## 当前英文基准

- 7 个一级 article；
- 101 个 standalone 普通课程页面；
- 92 个普通 `.play` 引用；
- 1 个 `.image` 引用；
- 2 个 `welcome.article` 中的 `#appengine:` 条件页面，不计入 101 个 standalone 页面。

[`data/tour-pages.tsv`](data/tour-pages.tsv) 基于上述固定 commit 生成。每个 standalone 页面都记录确定性的完整页面源 `source_sha256`，用于发现候选译文所对应英文页面是否已经变化。两个条件页面继续单独记录在 [`data/tour-conditional-pages.tsv`](data/tour-conditional-pages.tsv)。

[`data/tour-examples.tsv`](data/tour-examples.tsv) 记录当前正式课程经 `.play` 实际引用的唯一 Go 示例。example 的 `source_sha256` 由当前本地完整 `.go` 文件现场计算，并与 `UPSTREAM_MANIFEST.tsv` 的 `local_sha256` 交叉校验；前者表示 translation source version，后者表示固定上游导入完整性。当前仅建立 source/catalog 识别，示例尚未进入翻译、状态或发布流程。

当前 101 个 `page_id` 自本提交起冻结为持久身份。`route` 是当前访问路径，`article` 和 `section_number` 是当前上游位置；同步不得根据位置重新生成或重编号 ID。详细规则见 [PAGE_IDENTITY.md](PAGE_IDENTITY.md)。

## 基线原则

- 所有导入必须能够追溯到固定 commit。
- 上游提交时间（`upstream_commit_time`）统一取本机已正式选定并冻结的整个 `golang/website` 仓库 commit 的 Committer Time（`%cI`，持久化为 RFC 3339 UTC）。正常同步选定 checkout HEAD 为新基线时，使用该 HEAD 的时间，不按 Tour、Learn/Docs、已翻译页面或其他目录筛选；源码基线 SHA 与时间必须对应同一个 commit。Site v2 各 locale 共用这一规则，不单独追踪远程最新提交，也不增加运行时联网、定时刷新或 Production drift gate。
- 官方上游目录保持只读和干净，不在其中开发本项目功能。
- 原样文件按字节和 SHA-256 验证。
- 上游发生变化时，不自动覆盖未来译文。
- 每次同步只更新已经核验并纳入正式 content package 源码闭包的文件；既有 Tour scope 与持久 identity 继续保留。

后续每次同步必须：

1. 记录并比较旧 commit 与新 commit；
2. 比较逐文件 manifest 和哈希；
3. 检查课程页面数量、顺序和 present 结构；
4. 检查 `.play` 引用和示例文件哈希；
5. 先运行只读 `upstream preview`，比较页面目录和 `source_sha256`；
6. 在预览报告中明确列出新增、删除、移动、内容变化和 `ambiguous`；
7. 不根据位置重编号；新 ID 必须显式分配，`ambiguous` 必须人工映射；
8. 继续单独处理条件页面；
9. 记录同步结果，但不把尚未实现的工具或流程描述为已经存在。

预览命令：

```bash
go run -mod=readonly ./cmd/tour-i18n upstream preview \
  --source-root /path/to/website
```

### 2026-08-27 同步记录

- 基线从 `645042eb697eaf69e33a9af00c6b5b3fffdead5a` 更新至 `b3fc6537086f09e88cb3c1ecd09bd47c31c54241`。
- Tour 实际变更仅为 `flowcontrol.article` 的 init statement 措辞修订，以及 `methods.article` 的 `any` / `interface{}` 说明增补；93 个引用 Example 与两个条件源均未变化。
- preview 自动将 `flowcontrol/1` 判为 `content_changed`。`methods/14` 因保护结构变化被判为 `ambiguous`，经人工核对其 article、section、route、标题和 `.play` 引用均未变，明确映射回原持久 ID；未创建或重编号 page ID。
- 手工复制确认的 Tour source 后已运行 `catalog write --allow-source-change`，最终 preview 为 Page `unchanged=103`、Example `unchanged=93`、conditional `unchanged=2`。
- `flowcontrol/1` 与 `methods/14` 的既有译文 source hash 已过期。本轮未执行 TranslationUnit 翻译、状态提升或 Locale Surface Review；生产 release 仍使用旧基线，待后续 stale retranslation 完成后再发布。

### 2026-09-11 同步记录

- 基线从 `b3fc6537086f09e88cb3c1ecd09bd47c31c54241` 更新至 `db076098077c07d3cef1b85a2cf56ff52777f587`。Tour 范围实际变化为 `welcome.article` 新增四个社区语言链接，以及 `static/css/app.css` 新增 Playground 输出 span 换行规则；93 个 Example 与两个条件源均未变化。
- `welcome/2` 因新增链接改变 protected structure，被 preview 保守标为 `ambiguous`。人工核对确认其 article、section、route 与标题未变，仍是同一 “Go local” Section，明确保留持久 `page_id=welcome/2`；未创建、移动或重编号 ID。
- `welcome.article` 已逐字节同步。官方 CSS 修复的真实 DOM 是 `.output > pre > span`；本项目既有 `.output > pre` 规则通过可继承的 `white-space: pre-wrap` 与 `overflow-wrap: anywhere` 已覆盖同一溢出场景，并保留更完整的多语言布局改造，因此未机械覆盖或重复追加官方规则。浏览器回归测试直接覆盖 span DOM。
- `catalog write --allow-source-change` 重建三个 source catalog 后，最终 preview 为 Page 103、Example 93、conditional 2 全部 `unchanged`。所有 locale 的 `welcome/2` canonical status 保留旧 source hash，因而正确进入 stale；本轮未执行重译、Quality Check、promotion、发布或部署。

## Site v2 package source contract（V2-A）

当前 global frozen baseline 不变。`data/site-content-scope.json` 与仓库内离线 `data/site-content-sources.zip` 绑定 package/per-file SHA-256、role、canonical route、redirect、asset/data/contract dependencies。V2-A 只从 clean frozen checkout 生成 inventory snapshot，不导入 Learn/Docs runtime、不执行 source sync。`learn-docs-v1` 的真实 80-file closure 是 49 page、7 data、6 redirect、18 asset（56 localizable）；同时解析 YAML 与 HTML-comment JSON metadata，包括 `modules/pruning.md` 的 `Redirect`，redirect alias 不作为 canonical page。

Security 的 canonical family 是 `/doc/security/**`；`/security/**` 是向该 family 的 legacy redirect，不是反向 canonical。Tour 的 persistent page ID、present.Section/source stale contract不变；Markdown/HTML/YAML 使用 surface-specific content-unit/parser，不强迫使用 Tour Section identity。后续 sync 比较逐文件 role/route/content/dependency 和 package impact，遇到 ambiguous/unknown 必须人工映射；不能只用 whole commit 判定所有 package stale。

V2-C1 前，`golang/website@db076098077c07d3cef1b85a2cf56ff52777f587` 是主动选择并冻结的正式 English source authority，不代表今天最新 upstream。architecture/runtime/campaign/independent review/activation/Preview/Production 均可基于它推进；不增加 Production 前联网 drift gate，不 fetch/pull upstream，不临时同步判断 master 漂移。

V2-C1 唯一一次正式 sync 当前 **deferred**：[Site v2 Architecture 第 10 节](docs/SITE_V2_ARCHITECTURE.md#10-upstream-contract-与-deferred-v2-c1) 固化四个 tracked issue。四个 issue 全部达到维护者预期完成状态且维护者显式重开后才执行。调度为 V2-D → 正式模型 benchmark → 连续 locale campaign → frozen-baseline Preview/Production → 显式重开 V2-C1 → 一次 sync → exact reconciliation。sync 不阻塞第一批 campaign/Production。最终逐 package/file/route/dependency/content-unit 比较，只处理真实 affected/stale scope；unaffected translation/review/QC/SEO/Surface 结合 V2-B lineage 继续复用，不改历史 evidence，不因 whole commit 变化默认全量重译或全 locale stale。

## 基线验证命令

在官方上游只读目录中执行：

```bash
cd "$HOME/code/go-website-upstream"
git branch --show-current
git rev-parse HEAD
git show -s --format="%H%n%cI" HEAD
git status --short --branch
go version
```
