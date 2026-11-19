# Integrated Surface Independent Review Evidence

- Review ID: `20261119-zh-CN-integrated-surface-002`
- Locale: `zh-CN`
- Role: Independent Translation Quality Reviewer
- Provider: `chatgpt`
- Model / formal provenance: `gpt-5.6-sol-high`
- Repository checkpoint supplied by invocation: `93c7a20f602b84f7e54b19aee06910af88ef5505`
- Bundle SHA-256: `083116b0df3ded5564eda2a3d5f246145c03cdce8a3a1d8d221bc0970b9e5488`
- Integrated Surface scope identity: `d2558ca29f6fbe4cfb33ec544bb7a0fbb9ba11b4e3f58bd1ec114fd87af8f72c`
- Scope SHA-256: `cd9263e77bfc410d6f278a52167e65d222821b1f4fd0a8af990531c734c80c93`
- Bundled Reviewer authority SHA-256: `86d433e4989e126f46123ecc829fbdf6ae4460784256df62183f9afaf73ab14c`
- Semantic remote calls: `0`

## Input Gate

`INPUT_GATE=PASS`.

The frozen Bundle was validated before language judgment. The ZIP bytes/SHA matched the invocation; all 338 manifest inventory files matched their declared size and SHA-256; schema/kind/lifecycle/locale were consistent; the canonical scope object matched the result template scope; scope identity and scope SHA matched the invocation; the exact fresh set contained 43 assets; carried context contained 491 assets; canonical routes were 158; glossary/Unified Review, source/target payloads, representations/provenance, runtime/public integration context, authority documents, and the non-empty FAILED Reviewer result JSON wire contract were present and self-consistent.

No repository, RDC, Web, historical Reviewer Bundle, or previous invocation judgment was used as semantic review input.

## Review Boundary and Coverage

All 43 `fresh_review_required` assets were reviewed independently from the current Bundle. The 491 carried assets were used only as composition/context and were not re-rated. Homepage context review included the bundled Homepage source/target plus applicable shared template, menus/resources/testimonials, canonical/coverage/runtime/public/ads context.

| # | Fresh owner | Result |
|---:|---|---|
| 1 | `_content/doc/database/cancel-operations.md` | NO FORMAL FINDING |
| 2 | `_content/doc/database/change-data.md` | NO FORMAL FINDING |
| 3 | `_content/doc/database/execute-transactions.md` | NO FORMAL FINDING |
| 4 | `_content/doc/database/index.md` | NO FORMAL FINDING |
| 5 | `_content/doc/database/manage-connections.md` | FORMAL FINDING |
| 6 | `_content/doc/database/open-handle.md` | NO FORMAL FINDING |
| 7 | `_content/doc/database/prepared-statements.md` | FORMAL FINDING |
| 8 | `_content/doc/database/querying.md` | FORMAL FINDING |
| 9 | `_content/doc/database/sql-injection.md` | NO FORMAL FINDING |
| 10 | `_content/doc/index.html` | FORMAL FINDING |
| 11 | `_content/doc/install.html` | FORMAL FINDING |
| 12 | `_content/doc/modules/developing.md` | NO FORMAL FINDING |
| 13 | `_content/doc/modules/gomod-ref.md` | NO FORMAL FINDING |
| 14 | `_content/doc/modules/major-version.md` | FORMAL FINDING |
| 15 | `_content/doc/modules/managing-dependencies.md` | NO FORMAL FINDING |
| 16 | `_content/doc/modules/managing-source.md` | FORMAL FINDING |
| 17 | `_content/doc/modules/version-numbers.md` | FORMAL FINDING |
| 18 | `_content/doc/security/best-practices.md` | NO FORMAL FINDING |
| 19 | `_content/doc/security/fuzz/index.md` | NO FORMAL FINDING |
| 20 | `_content/doc/security/fuzz/technical.md` | NO FORMAL FINDING |
| 21 | `_content/doc/security/policy.md` | NO FORMAL FINDING |
| 22 | `_content/doc/security/vuln/cna.md` | NO FORMAL FINDING |
| 23 | `_content/doc/security/vuln/database.md` | NO FORMAL FINDING |
| 24 | `_content/doc/security/vuln/editor.md` | NO FORMAL FINDING |
| 25 | `_content/doc/security/vuln/index.md` | NO FORMAL FINDING |
| 26 | `_content/doc/tutorial/add-a-test.html` | NO FORMAL FINDING |
| 27 | `_content/doc/tutorial/call-module-code.html` | NO FORMAL FINDING |
| 28 | `_content/doc/tutorial/create-module.html` | FORMAL FINDING |
| 29 | `_content/doc/tutorial/database-access.md` | NO FORMAL FINDING |
| 30 | `_content/doc/tutorial/fuzz.md` | FORMAL FINDING |
| 31 | `_content/doc/tutorial/getting-started.html` | FORMAL FINDING |
| 32 | `_content/doc/tutorial/govulncheck.md` | NO FORMAL FINDING |
| 33 | `_content/doc/tutorial/greetings-multiple-people.html` | FORMAL FINDING |
| 34 | `_content/doc/tutorial/handle-errors.html` | NO FORMAL FINDING |
| 35 | `_content/doc/tutorial/index.html` | FORMAL FINDING |
| 36 | `_content/doc/tutorial/json.md` | NO FORMAL FINDING |
| 37 | `_content/doc/tutorial/random-greeting.html` | NO FORMAL FINDING |
| 38 | `_content/doc/tutorial/web-service-gin.md` | NO FORMAL FINDING |
| 39 | `_content/doc/tutorial/workspaces.md` | NO FORMAL FINDING |
| 40 | `_content/index.md` | NO FORMAL FINDING |
| 41 | `_content/site.tmpl` | FORMAL FINDING |
| 42 | `_content/testimonials.yaml` | NO FORMAL FINDING |
| 43 | `data/site-shell/translation.html` | FORMAL FINDING |

Fresh reviewed: `43/43`. Carried context: `491`. Formal exact finding owners: `15`. Fresh owners without formal finding: `28`.

## Judgment

`decision=failed`.

The current Integrated Surface contains unresolved language/public-composition defects. This is a clean FAILED judgment: no replacement translation is generated and no “pass after repair” approval is given.

### 1. `_content/doc/database/manage-connections.md`

Class: `translation-unit-language`.

Problem: the current target inserts two blank Markdown paragraph boundaries inside source sentences. The first occurs after `[`sql.DB`] ... 可以由多个 goroutine 并发安全地使用`, before the parenthetical continuation `（也就是说，它相当于其他语言中所说的“线程安全”句柄）...`. The second occurs after `还可以设置`, before `` `DB.SetConnMaxIdleTime`，让系统...``.

Evidence/reason: the corresponding canonical source keeps both sequences inside continuous paragraphs/sentences. In current Chinese, each inserted blank line ends a Markdown paragraph while the preceding clause is syntactically unfinished, leaving a detached continuation.

Same-class scan: exact bounded predicate “non-final Chinese clause/introduction + blank paragraph + direct syntactic continuation” found exactly `2` instances in this Unit.

Required action: close this bounded paragraph-fracture category under the exact TU owner while preserving source meaning and protected technical literals. Reviewer provides no replacement text.

### 2. Chinese link-label line-break whitespace across 10 fresh TUs

Class: `translation-unit-language`.

Problem: current targets retain source-format line breaks between Han characters inside translated Markdown/HTML link labels. Under the bundled visible-view language authority, ordinary source newlines in visible content are preserved as whitespace for audit; these breaks therefore create unwanted whitespace inside Chinese link text.

Exact owners and same-class instances:

- `_content/doc/database/prepared-statements.md`: `1` — `执行\n                事务`
- `_content/doc/database/querying.md`: `1` — `使用预处理\n          语句`
- `_content/doc/modules/major-version.md`: `2` — `开发和发布\n  模块`; `模块发布与版本控制\n  工作流`
- `_content/doc/modules/managing-source.md`: `3` — `模块发布与版本控制\n工作流`; `开发和发布\n模块`; `管理\n          依赖项`
- `_content/doc/modules/version-numbers.md`: `1` — `模块发布与版本控制\n工作流`
- `_content/doc/tutorial/create-module.html`: `1` — `管理\n        依赖项`
- `_content/doc/tutorial/fuzz.md`: `3` — `Go 模糊测试\n术语表`; `管理\n   依赖项`; `字符串是\n只读字节切片`
- `_content/doc/tutorial/getting-started.html`: `1` — `管理\n            依赖项`
- `_content/doc/tutorial/greetings-multiple-people.html`: `2` — `空白\n        标识符`; `保持模块\n  兼容`
- `_content/doc/tutorial/index.html`: `1` — `访问关系型\n          数据库`

Same-class scan was completed independently for each exact TU owner. Link destinations and technical identities are not the defect.

Required action: close all listed same-class link-label whitespace instances within each exact TU owner without altering link destinations or technical identities. Reviewer provides no replacement text.

### 3. `_content/doc/index.html`

Class: `surface-integration`.

Problem: the zh-CN public `/doc/` surface exposes the English accessibility text `aria-label="Copy and paste the code."` on the copy button.

Evidence/reason: bundled language-defect authority explicitly treats quoted `aria-label` text as an independent visible/auditable language block. In this Page representation the phrase is contained inside protected boundary material rather than editable TU prose, so attaching a TU replacement request would violate the representation boundary.

Same-class scan: exactly `1` current occurrence.

Required action: close the bounded zh-CN public accessibility-language defect through the existing integration/representation engineering path. Reviewer provides no replacement text.

### 4. `_content/doc/install.html`

Class: `surface-integration`.

Problem: the zh-CN `/doc/install` surface exposes the same English accessibility text `aria-label="Copy and paste the code."` on copy buttons.

Evidence/reason: all occurrences remain in current target composition and are protected representation content rather than editable TU prose. The accessibility label is user-perceivable/auditable language according to bundled authority.

Same-class scan: exactly `7` current occurrences across the Linux/Mac/Windows installation command blocks.

Required action: close all seven bounded zh-CN public accessibility-label occurrences through the existing integration/representation engineering path. Reviewer provides no replacement text.

### 5. `_content/site.tmpl`

Class: `structured-surface-language`.

Problem: the shared zh-CN template leaves public Open Graph title composition in English: `<meta name="og:title">` retains `Go Wiki:` and, for non-root pages, ` - The Go Programming Language`, while the adjacent document `<title>` is localized as `Go Wiki：` / ` - Go 编程语言`.

Evidence/reason: bundled runtime composition rewrites the document `lang`, canonical URL and `og:url`, but does not rewrite `og:title`. The English Open Graph title therefore survives on the public zh-CN surface and conflicts with the localized page title.

Same-class scan: one public `og:title` composition in this structured owner.

Required action: close the public metadata-language inconsistency under the exact shared structured owner while preserving template actions. Reviewer provides no replacement text.

### 6. `data/site-shell/translation.html`

Class: `surface-integration`.

Problem: two current Chinese public headings retain the source ampersand connective: `Go 学习 & 文档多语言本地化项目` and `支持 & 运营成本`.

Evidence/reason: the bundled zh-CN language policy explicitly places heading `&` in Reviewer attention. In these otherwise Chinese headings the symbol is not a protected technical identity and produces mixed-language heading punctuation inconsistent with the surrounding Mainland-Chinese UI style.

Same-class scan: exactly `2` heading instances in this fresh owner.

Required action: close this bounded public heading-composition defect through the owner’s existing integration path without changing unrelated page content. Reviewer provides no replacement text.

## Candidate Attention That Was Not Promoted

Machine language-review candidates were treated only as attention. Technical identities, product/project names, fixed command output and contextually justified terms such as Go, govulncheck, worker, bug, fork, issue, PUBLIC/PRIVATE, CVE identifiers, database product names, CLI text and external UI labels were not automatically promoted. The shared template’s raw `<html lang="en">` was also not reported because the bundled runtime composition explicitly rewrites the final `lang` attribute to the active locale. No carried asset was re-rated on stylistic preference.

## Formal Result / Landing Boundary

The machine-readable result uses the exact Bundle scope object unchanged, `review_id=20261119-zh-CN-integrated-surface-002`, `reviewer_session=chatgpt-zh-CN-reviewer`, `decision=failed`, `5` summary findings and `15` unique exact findings. Each `translation-unit-language` finding copies the exact owner’s `candidate_artifacts` object from the canonical scope without modification. New findings use only the allowed classes.

`reviewer_markdown.path` and `reviewer_markdown.sha256` remain empty in the pre-landing result because the repository-relative landing path and final landed bytes SHA-256 belong to Maintainer Local’s landing step. `identity_sha256` remains `""` as required before `surface-record`.

## Role Isolation

- Replacement translation generated: `no`
- Repository mutation: `none`
- Bundle mutation: `none`
- Surface record: `not executed`
- Reopen/revision: `not executed`
- Activation: `not executed`
- Preview/Production: `not claimed`
- Semantic remote calls: `0`

## Final

`INPUT_GATE=PASS`  
`LANGUAGE_JUDGMENT=COMPLETED`  
`DECISION=failed`  
`FRESH_REVIEWED=43/43`  
`CARRIED_CONTEXT=491`  
`EXACT_FINDING_COUNT=15`  
`SUMMARY_FINDING_COUNT=5`  
`REMOTE_CALLS_USED=0`
