# 官方上游基线与同步原则

## 文档用途

本文档记录 `go-tour-i18n` 所基于的官方上游版本、首次 Tour 范围导入及后续同步规则。Site v2 增量 Content Scope 与版本边界见 [Site v2 Architecture authority](docs/SITE_V2_ARCHITECTURE.md)；public rename 不改变 module/repository/Production identity。

各语言提交或跟进官方 Issue 前，可查阅[上游反馈索引](docs/UPSTREAM_FEEDBACK.md)，按源码位置和具体问题核对已有记录。

## 当前上游信息

[源码清单](data/site-source-manifest.json) 的 `upstream_commit` 记录已经采用的官方提交。`adopted_projection.content_scope` 和 `page_registry` 分别以路径和 SHA-256 绑定合并后的 Content Scope 与稳定页面清单。当前读取及历史回查见[仓库内冻结来源](docs/REPO_LOCAL_FROZEN_SOURCE.md#现有-source-authority-的版本接续)。

上游仓库为 <https://github.com/golang/website.git>。本项目按批准的范围采用源码，不实时跟踪 `master`。逐文件核对 `classification`、`source_commit`、blob 和 SHA。未标记新来源的旧 upstream 行沿用最初冻结的 BASE，项目覆盖和自有文件按项目记录追溯。仓库中存在某个文件，不能据此推断该文件已登记为翻译单元或已发布。

## 导入范围

2026-08-02 首次确认并从 `master` 导入独立 Tour 运行、测试、解析和渲染所需的源码、英文课程、示例、模板、静态资源和测试辅助代码，尽量保留上游相对路径。当时使用 `go1.26.0 linux/amd64`。

Tour 逐文件的原样复制或改造关系记录在 [UPSTREAM_MANIFEST.tsv](UPSTREAM_MANIFEST.tsv)。其中 `exact` 表示逐字节一致，`adapted` 表示为独立 module、内部 import path 或 Tour 边界进行了最小改造。

## 当前英文基准

- [Tour Page 清单](data/tour-pages.tsv) 登记持久 `page_id`、route、article、section 和完整页面源 SHA。原 101 个普通页面与两个去除条件标记后投影的页面合计 103 页。[条件来源清单](data/tour-conditional-pages.tsv) 单独审计这两个 Section，不重复计数。同步不按位置重新编号，见[页面身份](PAGE_IDENTITY.md)。
- [Tour Example 清单](data/tour-examples.tsv) 按实际引用的唯一 Go 文件记录源码和 `eligible_translation`。完整文件哈希与 Tour 导入清单交叉核对。只有符合资格的示例进入独立 Example 组，见[共享首轮合同](docs/SHARED_TRANSLATION_UNIT_LIFECYCLE.md#首轮调度与独立审核)。
- Learn/Docs 按[登记范围及历史组合](docs/LEARN_DOCS_MEMBERSHIP.md)读取。页面、结构化数据、重定向和资源分别处理，不能按历史文件总数推算翻译范围。

## 基线原则

- 所有导入必须能够追溯到固定 commit。
- 上游提交时间（`upstream_commit_time`）统一取本机已正式选定并冻结的整个 `golang/website` 仓库 commit 的 Committer Time（`%cI`，持久化为 RFC 3339 UTC）。正常同步选定 checkout HEAD 为新基线时，使用该 HEAD 的时间，不按 Tour、Learn/Docs、已翻译页面或其他目录筛选；源码基线 SHA 与时间必须对应同一个 commit。Site v2 各 locale 共用这一规则，不单独追踪远程最新提交，也不增加运行时联网、定时刷新或 Production drift gate。
- 官方上游目录保持只读和干净，不在其中开发本项目功能。
- 原样文件按字节和 SHA-256 验证。
- 上游发生变化时，不自动覆盖未来译文。
- 每次同步只更新已经核验并纳入正式 content package 源码闭包的文件；既有 Tour scope 与持久 identity 继续保留。

## 后续同步

仅在维护者另行决定同步时，按[上游合同](docs/SITE_V2_ARCHITECTURE.md#10-上游来源与-v2-c1)在独立工作区固定新的 TARGET，计算精确差异并评估影响。采用前必须取得批准，并遵守[正式接续与 CAS](docs/REPO_LOCAL_FROZEN_SOURCE.md#现有-source-authority-的版本接续)。下列 Tour 检查只是其中一部分。

1. 记录并比较已采用的上游提交与新目标，结合逐文件来源和项目覆盖核对实际差异；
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

## 历史同步记录

以下命令和停止点描述各次同步当时的操作。已登记来源的后续接续遵守上文合同。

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

### 2026-12-17 Site v2 上游接续

项目提交 `0c96dd15` 正式采用 `golang/website@fda1870763c2d1c14862ea4943971afb20251f11` 的获批增量。上游提交时间为 `2026-12-17T02:38:56Z`。更新两份 Security 文档、Tour 的 `welcome.article` 和 `moretypes/slice-bounds.go`、首页公司数据 `uber.md`，删除 `solutions/x.md`。登记的 `source_changed_units` 为 `/doc/security/fips140`、`/doc/security/policy` 和 `/tour/welcome/2`。这份列表不涵盖全部文件和依赖变化。

首次 Site v2 冻结基线、曾评估但未采用的目标和本次接续的决策边界见[架构第 10 节](docs/SITE_V2_ARCHITECTURE.md#10-上游来源与-v2-c1)。保留原 [V2-A 范围](data/site-content-scope.json) 与开发态 [Tour metadata](_content/tour/site-metadata.json) 的历史 SHA。发布时按选定来源核对提交及其时间。

## 基线验证命令

仅在独立上游工作区核实拟评估的 checkout 时使用。其 HEAD 不会自动更新本项目来源。

```bash
cd "$HOME/code/go-website-upstream"
git branch --show-current
git rev-parse HEAD
git show -s --format="%H%n%cI" HEAD
git status --short --branch
go version
```
