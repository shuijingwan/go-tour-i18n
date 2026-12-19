# Learn/Docs 正式 Page SEO

Course SEO 的共用 wire contract 与生成要求见 [课程页正式 SEO Metadata](COURSE_SEO_METADATA.md)。

`learn-docs-v1` 复用 canonical English source review、schema v2 localization、refresh、revise 与 description validator。其 Page 身份和顺序来自当前正式 Page registry，当前为 **51/51 个 Page**。七份 Learn resource data 继续按自身合同发布。Tour 继续使用原 103 页 Catalog、路径、证据和 runtime。

- `page-seo source inputs --package learn-docs-v1` 输出逐页完整 English source、正式 Page ID 与 canonical route。使用该精确集合生成一次 canonical English description，由跨 locale 的独立 Reviewer 一次审核全部 Page。各 locale 的 Generation 复用同一 reviewed source。
- `page-seo source assemble|check|review-record|review-check` 使用课程 SEO 规范列出的相应参数，另加 `--package learn-docs-v1`。正式 source assemble 的 `--output` 固定为 `data/page-seo/learn-docs-v1/source-descriptions.json`。审核 Markdown 和 gate 同样复用 Course SEO review wire contract，存于该 package 的 `source-description-reviews/`，审核 block 的 `page_count` 取当前完整 Page 数。
- `page-seo localization-bundle|localization-bundle-check|assemble` 复用相应的 Course 参数，另加 `--package learn-docs-v1 --closure <body-closure.json>`。首次先通过现有 A-only Page 和 Learn data gates 组装 body closure。已安装的 locale 可用原 closure，通过同一 current body 验证后沿用已验收完整正文。输出始终为 schema v2，CLI 自动选择版本。Locale output 使用仓库相对 `tmp/…`。
- `page-seo generation-bundle|generation-bundle-check|refresh|revise|check` 同时要求 `--base <immutable-page-seo-asset.json>`。Refresh 精确选出 source、canonical description、accepted target 或 glossary SHA 变化的 Page。Revise 沿用显式 Page ID 与 finding 文件选择，并要求 base 的全部输入 current。生成实际 provider/model 与 UTC 时间由维护者传入。每条结果绑定完整 Page、源 description、已验收正文和完整 glossary。
- 已采用的 source successor 可以使 registered Page 的内容寻址 ID 变化。Refresh 读取同一 current body closure 和已采用 source manifest，只接受 stable index、canonical route、旧 Page ID/旧 source SHA 与新 Page ID/新 source SHA 全部一致的 predecessor entry；这些 Page 必须进入新 ID 的 exact stale subset。Bundle 在确实消费旧 ID 时包含 exact `formal/source-successor-manifest.json`，CURRENT 同样绑定该文件。无合法 mapping、错误 membership 或 wrong scope 仍拒绝。已是当前 Page ID 的正常 maintenance 不依赖历史 mapping。
- `site-content package-closure` 的 `--page-seo <staged-v2.json>` 模式使用 `--input <body-closure.json>`、`--locale` 和 `--package learn-docs-v1`。命令重验正文和 SEO 后，将元数据保存到 `data/page-seo/learn-docs-v1/locales/<locale>/<sha256>.json`，并保存绑定该 asset 的现有 Package Closure。首次仍走普通完成路径。已有 locale 以 exact active closure 为 predecessor，保留原 Page finalization、正文和七份 data。

### Page SEO 命令合同

| 入口 | 输入及 stdout | Mutation 与停止点 |
| --- | --- | --- |
| `page-seo source inputs` | `--package`，stdout 为完整 `pages` JSON | 只读。inventory 失败停止生成 |
| `page-seo source assemble/check/review-record/review-check` | `--package` 加对应 Course 输入。stdout 为结果或当前审核 identity | 沿用 Course 组装、缺证据拒绝、同名审核 gate 禁止覆盖。合法 source 变更须重新独立审核 |
| `page-seo localization-bundle[-check]`、`generation-bundle[-check]` | `--package --locale --closure`，维护另加 `--base`。其余 flags 同 Course 对应入口。stdout 为 ZIP 或 CURRENT 摘要 | export 只写新 ZIP，check 只读。重新校验 Page、approved source、accepted target、glossary 和 transport SHA |
| `page-seo assemble/refresh/revise/check` | 同上。Refresh、revise 和 check 需要 immutable `--base`。Assemble、refresh、revise 输出调用者指定的 `tmp/…` JSON。Check 只输出 current 摘要 | 只产生 staging asset，无正式 coverage mutation。校验失败停止。变更别处输入后须重新 current-check |
| `site-content package-closure --page-seo` | 需要 `--locale --package --input <body closure> --page-seo <staged metadata>`。拒绝 `--generation`、`--page-finalization`。stdout 为新 closure 路径 JSON | 保存 immutable SEO asset 后保存 closure。同字节可重试，异字节禁止覆盖。已安装 predecessor 必须仍是 exact active closure。失败可保留已写入的 content-addressed SEO asset。停止在 Integrated Surface 之前 |

`page-seo generation-bundle-check --package learn-docs-v1 --locale <locale> --closure <repository-relative closure> --base <repository-relative immutable asset> --bundle <generation.zip>` 首先建立显式 locale/package 的 current catalog，再由共用 checker 消费 Bundle 内绑定的 locale、task、exact Page IDs 与 finding。禁止重复提供 `--task`、`--page-id` 或 `--finding`；Bundle locale 与显式 catalog 不一致时拒绝。成功只输出 CURRENT 摘要，mutation=none；失败保持原 Bundle 和 evidence，不进入 revise。该参数贯通修正按 Formal Command Contract v3 核对。

正式发布继续通过 [Site v2 Integrated Surface 与 activation](SITE_V2_WORKFLOW.md#locale-plan--integrated-delta-aware-surface--activation)。已有正文的有效 A-only 和历史 Surface PASS 供 carry，Reviewer 只重新判断新增或实际变化的 SEO description。渲染读取 activated closure 的 exact metadata，为相同 canonical route 输出 HTML `description` 和 Open Graph `og:description`。首个 SEO successor 激活前，现有已完成正文仍按原覆盖提供服务。

显式完整独立复评使用 [Integrated Surface full-rereview scope](SITE_V2_WORKFLOW.md#surface-scope-canonical-command-contract)。已合法采用的当前 Page SEO 全量进入 fresh scope，包含每条 canonical English description 与 localized description、正式 Page identity 和同一 closure 中完整 Page source/target context；历史 Surface A 不代替本轮判断。发现缺陷仍记录 `page-seo-language` 和 exact `page-seo:<page-id>`，维护者沿用该 Page 的既有精确 `generation-bundle`/`revise`、validation、closure 和独立 Surface successor，未发现缺陷的 description 复用原 bytes。
