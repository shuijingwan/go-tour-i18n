# zh-CN learn-docs-v1 QC-037 Independent re-QC evidence

## Review identity

- PROJECT: `shuijingwan/go-tour-i18n`
- ROLE: `Independent Reviewer`
- LOCALE: `zh-CN`
- CONTENT_PACKAGE: `learn-docs-v1`
- SNAPSHOT: `learn-docs-v1-qc-037`
- PREVIOUS_SNAPSHOT: `learn-docs-v1-qc-036`
- TASK: `independent-re-qc`
- BATCH: `chatgpt-zh-CN-093`
- REVIEWER_SESSION: `chatgpt-zh-CN-reviewer`
- Actual reviewer provenance: `ChatGPT / GPT-5.6 Sol / High reasoning`
- Bundle Reviewer Contract: independent ordinary ChatGPT `GPT-5.6 Sol + High`
- MODEL_GATE: `PASS`
- REMOTE_CALLS_USED: `0`

## Input Gate

- BUNDLE_SHA256: `6f912235d1b7c075a42ce43cb929f2e154fa0abf6b1e18a1138ff6028325884c` — `PASS` (actual uploaded ZIP bytes)
- INPUT_IDENTITY_SHA256: `977bb60c05c706475823619bda358c2756e239729011677a11c3bfc3383695c2` — `PASS` (manifest-declared identity exact-match; all 30 manifest inventory members independently size/SHA verified)
- SNAPSHOT_MANIFEST_SHA256: `02fa6da61103a3d8b2c543a8f999d065456b8186071b67c10ff0f45767a3a3ff` — `PASS` (actual bundled bytes)
- Bundle kind: `go-tour-i18n/translation-unit-quality-check-reviewer-bundle` — `PASS`
- Snapshot identity: `learn-docs-v1-qc-037` / predecessor `learn-docs-v1-qc-036` — `PASS`
- Full Snapshot scope: `51` Page TranslationUnits — `PASS`
- Carry-forward A: `43` — verified from bundled QC scope; not re-reviewed
- Re-QC required: `8` — exact indexes `2,6,12,17,18,22,44,51` — `PASS`
- Embedded source/current target identity: `8/8` SHA-256 recomputed from bundled text and matched QC/Snapshot identities — `PASS`
- Validation evidence: `8/8` bundled files SHA-verified; all report `status=passed` and exact candidate/attempt identity — `PASS` (not treated as language approval)
- Glossary: full `formal/glossary.yaml` read; glossary SHA is bound by Snapshot — `PASS`
- Machine language review candidates: read and treated only as review candidates, never automatic findings/ratings
- DOCS_CHECK: `PASS`
- DOCS_READ: `authority/AGENTS.md`; `TRANSLATION_QUALITY_REVIEW.md`; `LANGUAGE_DEFECT_EXHAUSTION.md`; `GLOSSARY_REVIEW.md`; `TRANSLATION_TASK_SPEC.md`; `SHARED_TRANSLATION_UNIT_LIFECYCLE.md`; `WORKFLOW_HANDOFF.md`; `CHATGPT_LANGUAGE_GENERATION.md`
- MISSING: `none`
- INPUT_GATE: `PASS`

> Note: the Bundle-provided `input_identity_sha256` was verified against the requested identity and the complete manifest-bound member inventory. No repository implementation/current-check was invoked, consistent with the complete Reviewer Bundle and `REMOTE_CALLS_USED=0` contract.

## Review method

Each of the eight pending Page TranslationUnits was judged from its formal Source and complete current target, with current glossary, language policy, automatic validation evidence, machine review candidates, persisted revision finding, and Reviewer rubric in scope. The 43 valid carry-forward A units were not re-reviewed. Automatic validation PASS, prior A, Coordinator expectations, and machine review-candidate counts were not used as language-quality approval. Successor re-QC checked both full-Unit fresh quality and closure of the persisted finding category, including same-class residual scans required by the current contract.

## Per-Unit judgments

### Index 2 — `B`

- UNIT_ID: `393fb67915a49876749590fd6480c9a3482597a9cebdd61e72c9a5f3d1449e2c`
- SOURCE_PATH: `_content/doc/tutorial/add-a-test.html`
- SOURCE_SHA256: `d5ea155f25736df5051fddc35df81af3600b57700972d8fde4c344345c9a0ca0`
- CANDIDATE_SHA256: `22d41071c12c41d2de96f548241abccfc00b8e9dd9ec1e9720c24dbd2b86ce44`
- VALIDATION_SHA256: `8c5cbbd733e27cee28a436774a9a1d4fa655f2d5ed9b24bf0a84e433ff6225b4`
- ATTEMPT: `1`
- VALIDATION_STATUS: `passed`
- Persisted finding closure / fresh review: Persisted finding 的指定 `error with a message` 已关闭；Hello 同一 teaching-comment scope 仍有普通名词 `message` 残留。
- FINDING: same-class residual：defect category=teaching-comment 中普通自然语言名词 message 未完整本地化；bounded scope=本 Page 的 Hello 教学注释。上一轮 `error with a message` 已修正为“错误消息”，但当前仍有 `// 使用随机格式创建一条 message。`；其 Source 为 `// Create a message using a random format.`，此处 message 承担普通“消息”概念，而非必须保留英文的代码身份。请在该 bounded teaching-comment scope 内完成同类普通名词的本地化，同时保持真实代码标识符、代码与结构不变。

### Index 6 — `A`

- UNIT_ID: `36346dcd0f2901eadeb8f4ec8c70dc4c0e709457e72ed30880c9e471e18c398a`
- SOURCE_PATH: `_content/doc/tutorial/database-access.md`
- SOURCE_SHA256: `006b82bedadb9fbf37ab24e3e7e09ae8f86abc8870d0b1df45e67b4d6ea337e1`
- CANDIDATE_SHA256: `69c1be354adff7996c65dce4c16d4eb98265afa5f22a2d9bc90851a737cd3a50`
- VALIDATION_SHA256: `e43f805a27c0d20288179f223c3c5ddbfb44682c6727b49ec62de2b88bd2c306`
- ATTEMPT: `1`
- VALIDATION_STATUS: `passed`
- Persisted finding closure / fresh review: `albumsByArtist` 的两处重复注释均已把普通名词 `albums` 译为“唱片”；`name` 作为参数身份保留。完整 Page fresh review 未发现其他真实语言缺陷。
- FINDING: none

### Index 12 — `B`

- UNIT_ID: `b49a0f38f79787a87a714c55b10e2987434ebdcd78c2c1cc0480e46523893493`
- SOURCE_PATH: `_content/doc/tutorial/greetings-multiple-people.html`
- SOURCE_SHA256: `8119036dcc03148e6bdadf5c5e5f39a1b01d1175b4875ff04ce9591636e3e84b`
- CANDIDATE_SHA256: `38c8e339e401c6de162f3f2c500e9900ca91938fb7e47c89401037dfa6ea7b60`
- VALIDATION_SHA256: `a6d600d82e8223dbb2c0b03184f4a30f1324931ca9df8246d395443620f965fe`
- ATTEMPT: `1`
- VALIDATION_STATUS: `passed`
- Persisted finding closure / fresh review: Persisted finding 明列的“错误消息”与 Hellos 顶部“问候消息”已关闭；同一 teaching-comment 类别仍有 3 处普通名词 `message` 残留。
- FINDING: same-class residual：defect category=teaching-comment 中普通自然语言名词 message 未完整本地化；bounded scope=本 Page 的 greetings/greetings.go 教学注释。上一轮明确指出的“错误消息”和 Hellos 顶部“问候消息”已关闭，但当前仍有 `// 使用随机格式创建一个 message。`、`// 该 Hello 函数，获取一个 message，用于每个 name。`、以及 `// 在映射中，将获取到的 message 与 ... 对应的 name 关联起来。`。这些位置的 message 对应 Source 中普通自然语言“a message / the retrieved message”概念；`name`、`names`、`messages` 等在明确引用代码身份时仍应保留。请仅对该 Page 教学注释内同类普通名词做完整 sweep，不改代码标识符或结构。

### Index 17 — `B`

- UNIT_ID: `0895c1f2bf020716e82386c738f1b63ff49194250cf4cf254f9cf346a453fc10`
- SOURCE_PATH: `_content/doc/tutorial/random-greeting.html`
- SOURCE_SHA256: `9951ede236291e2db0beaa868159e101bc2983f9754c587c3ab3954fa26cdfbe`
- CANDIDATE_SHA256: `3341025f6e7af890c354fd030c73b4e0091fe107eab8643636bf7ff98fd2484d`
- VALIDATION_SHA256: `761793be8bb8580ba5d1ce90e985d216a5bbb78fd410b3f14e2c629103a3e47d`
- ATTEMPT: `2`
- VALIDATION_STATUS: `passed`
- Persisted finding closure / fresh review: Persisted finding 的错误消息注释已关闭；Hello 中仍有 1 处 same-class residual，fresh Page scan 又发现 main 教学注释 2 处同类普通名词残留。
- FINDING: same-class residual：defect category=teaching-comment 中普通自然语言名词 message 未完整本地化；bounded scope=本 Page 的教学注释。上一轮 `error with a message` 已修正为“错误消息”，但 Hello 注释仍有 `// 使用随机格式创建一条 message。`；fresh full-Unit scan 还发现 main 教学注释中的 `// 请求一条 message（问候消息）。` 与 `// 如果没有返回错误，则将返回的 message // 打印到控制台。`。这些 Source 分别是 `Create a message...`、`Request a greeting message.`、`the returned message`，属于自然语言消息概念。请在本 Page teaching-comment body 内完成该同类普通名词的本地化，保持实际变量 `message`、其他代码身份与结构不变。

### Index 18 — `A`

- UNIT_ID: `c3dfdb3d129df54ca09e79e21054c0afa5d3ec1bbd4e6cbeb227476bd8dcb0c3`
- SOURCE_PATH: `_content/doc/tutorial/web-service-gin.md`
- SOURCE_SHA256: `3342ff17a8b087b5d5a2a3c03d3fbcf4197eafd943c65a05c62c43df0cf33cf4`
- CANDIDATE_SHA256: `e05f4cfd3fedd64c099398d8c10b2008ee97cfb153b2d154dbbfd622e7f13ae2`
- VALIDATION_SHA256: `8530929facd9195457bed0c264afc3825600755a13216821ce2715b06ac91d49`
- ATTEMPT: `1`
- VALIDATION_STATUS: `passed`
- Persisted finding closure / fresh review: album/albums 仅在类型/变量身份处保留；普通名词位置已统一为“唱片”。完整 Page fresh review 未发现其他真实语言缺陷。
- FINDING: none

### Index 22 — `A`

- UNIT_ID: `d61aeba25412a5486456e3e5f2d3910e0bf27381f71b37eba29853d462174a1b`
- SOURCE_PATH: `_content/doc/database/execute-transactions.md`
- SOURCE_SHA256: `3e8e4ee1071772b796cf0e467f4a2cc8065e866385604116a6ddd3d0b07ee59f`
- CANDIDATE_SHA256: `4a51d4e086bc4ced0078b3883a4fe47fc014387b9cb48091372a4ff5406326e9`
- VALIDATION_SHA256: `92aa200bd94aa6daf1a115c425ddb866c2074c913cd2c10cbafb14591cd434d3`
- ATTEMPT: `2`
- VALIDATION_STATUS: `passed`
- Persisted finding closure / fresh review: Example 第 3 项已恢复为库存充足性说明，不再把变量 `enough` 注入普通 prose；对应教学注释也语义正确。完整 Page fresh review 未发现其他真实语言缺陷。
- FINDING: none

### Index 44 — `A`

- UNIT_ID: `78bb61869a1d012f449488964d8282dda51c0664f2cc8b65c00eec2054f1d166`
- SOURCE_PATH: `_content/doc/security/policy.md`
- SOURCE_SHA256: `a5b5e3a901c57743ad9f6da63e0f73668273b1ca17cacd865e7becc32bc69d28`
- CANDIDATE_SHA256: `53faee6d37fd717b2b704c5f55eb0019876dabf75b90b8615140395883a50879`
- VALIDATION_SHA256: `0425f50404e2b05ebc2fcb7d9b59788e5c22dff4b86991e6da7e42134ffe8121`
- ATTEMPT: `1`
- VALIDATION_STATUS: `passed`
- Persisted finding closure / fresh review: PRIVATE 轨道与 Disclosure Process 中的 `major version` 已统一为 glossary authority 的“主版本”。PUBLIC/PRIVATE/URGENT、LLM、CVE/CVSS、NVD、issue 等保留均有技术/专名依据。完整 Page fresh review 未发现其他真实语言缺陷。
- FINDING: none

### Index 51 — `B`

- UNIT_ID: `66832f6ada78270be78ec2f96bb339767eb8df5190f1bd71acbc4ca623ebd527`
- SOURCE_PATH: `_content/doc/install.html`
- SOURCE_SHA256: `bbebc94da105910fb6f002a31a97f859c47202417cba4a0a60d6b1093e731c5c`
- CANDIDATE_SHA256: `c8f77499f606ee6d13dadb10b264a737f094127b2b63a2888162b7efd9daabd6`
- VALIDATION_SHA256: `85a3f77b4fd0940019b93c202634fc0bcde7116b951e19011871fe81199b6e94`
- ATTEMPT: `1`
- VALIDATION_STATUS: `passed`
- Persisted finding closure / fresh review: `Command Prompt` 已本地化为“命令提示符”，但修订后在该词两侧留下异常 ASCII 空格，形成新的局部可见排版缺陷。完整 Page 其余内容未发现 C/D 级问题。
- FINDING: fresh finding：defect category=中文正文中的异常 ASCII 空格；exact location=Windows → 验证 Go → 第 3 步。当前为 `在出现的 命令提示符 窗口中输入以下`，`命令提示符` 两侧各残留一个不应存在的 ASCII 空格，造成连续中文词组被可见分隔。上一轮 Command Prompt 未本地化问题本身已关闭；本轮应只删除这两个异常空格，使中文词组连续，保持 HTML 结构不变。

## Result

- REVIEW_COVERAGE: `8/8` pending Page TranslationUnits
- CARRY_FORWARD_REVIEWED: `0/43` (correctly excluded)
- A: `4`
- B: `4`
- C: `0`
- D: `0`
- A_ONLY_READY: `NO`
- REVIEW_RESULT: `FAILED` (strict production policy requires all A; B units require revision and later independent re-QC)
- REPOSITORY_MUTATION: `none`
- LIFECYCLE_MUTATION: `none`
- STOP_STATUS: `Independent Reviewer complete; return exact artifacts to Coordinator; do not record/finalize/promote from this Reviewer session.`

## Exact non-A scope

- Index 2 — `393fb67915a49876749590fd6480c9a3482597a9cebdd61e72c9a5f3d1449e2c` — B — same-class teaching-comment `message` residual.
- Index 12 — `b49a0f38f79787a87a714c55b10e2987434ebdcd78c2c1cc0480e46523893493` — B — same-class teaching-comment `message` residuals.
- Index 17 — `0895c1f2bf020716e82386c738f1b63ff49194250cf4cf254f9cf346a453fc10` — B — same-class/fresh same-category teaching-comment `message` residuals.
- Index 51 — `66832f6ada78270be78ec2f96bb339767eb8df5190f1bd71acbc4ca623ebd527` — B — fresh visible ASCII spacing defect around localized “命令提示符”.

No C or D finding was identified. No replacement candidate text was generated; findings describe the defect category, exact/bounded location, and revision boundary only.
