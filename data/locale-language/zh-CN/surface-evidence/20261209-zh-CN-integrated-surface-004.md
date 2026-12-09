# zh-CN Integrated Surface 004 — Independent Reviewer Evidence

## Review identity

- PROJECT: `shuijingwan/go-tour-i18n`
- ROLE: `Independent Reviewer`
- LOCALE: `zh-CN`
- REVIEW_ID: `20261209-zh-CN-integrated-surface-004`
- REVIEWER_SESSION: `chatgpt-zh-CN-reviewer`
- MODEL_PROVENANCE: `gpt-5.6-sol-high`
- TASK: `successor-integrated-surface-review`
- SEMANTIC_RDC_CALLS: `0`

## Input Gate

- INPUT_GATE: `PASS`
- DOCS_CHECK: `PASS`
- BUNDLE_SHA256: `c323e644c837135d77a1e78af8e66f6f1e59814b294fc2439bb770c3f396bd87` — actual ZIP bytes matched.
- BUNDLE_BYTES: `34731292` — actual size matched.
- BUNDLE_IDENTITY_SHA256: `8e8c96338bd36b86525aad0b3c704135411c1e701c6cb20e4adf7f858c092f0f` — manifest identity matched invocation; complete inventory closure below passed.
- SCOPE_IDENTITY: `785aeebd8d63063e9fa22626650ac0700b2c70a37b74407544c6f9cda8855f56` — matched.
- SCOPE_SHA256: `17bd7fd352237b742d5df402b2b2c90396e7a4e6bf27878ac636d116cdf9700d` — actual `integrated-surface-scope.json` bytes matched.
- ZIP inventory: `339` files total = `manifest.json` + `338/338` manifest-governed members; no extra and no missing members.
- Per-file SHA-256/size: `338/338 PASS`.
- Fresh source/target/source-representation bindings: `43/43 PASS`.
- Fresh exact-set: `43` = Learn/Docs `39` + Site Shell `4`.
- Carried context: `491` = Tour `470` + Learn/Docs `19` + Site Shell `2`; not re-rated.
- Canonical routes: `158` = Tour `105` + Docs `50` + `/` + `/learn/` + `/translation/`.
- Glossary SHA-256: `8274adcbf02829356d814a6bed6b77bf9e4508d850c0eed7efabd1fcbecbe54c`.
- Unified Review SHA-256: `7e898f2421b12a53bbca5a27a741f546537a7adaf79cc9b9b72717ec88c2204e`; locale/glossary binding and decision were valid.
- MODEL_GATE: `PASS` — Bundle authority requires independent GPT-5.6 Sol High; actual reviewer provenance is `gpt-5.6-sol-high`.

### DOCS_READ

- `authority/docs/INTEGRATED_SURFACE_REVIEW.md`
- `authority/docs/LANGUAGE_DEFECT_EXHAUSTION.md`
- `authority/docs/TERMINOLOGY_GUIDE.md`
- `authority/docs/TRANSLATION_TERMINOLOGY.md`
- `evidence/locales/zh-CN/glossary.yaml`
- `evidence/data/unified-glossary-reviews/zh-CN/20261024-zh-CN-glossary-review-015.review.json`
- `integrated-surface-scope.json`, `manifest.json`, all 43 fresh source/target/source-representation payloads and their formal provenance.
- Integration context: canonical routes, effective/existing coverage, Site v2 runtime/rendering, Tour/publication policy, production identity and current shell successor evidence.

## Review method and scope boundary

All 43 `fresh_review_required` assets were reviewed independently against their current source, complete current target, source representation/protected identities, glossary, Unified Review, machine-attention candidates, provenance, and integration context. Machine validation or prior A judgments were not treated as language PASS. The 491 carried assets were used only where the Surface contract permits context comparison; they were not independently re-rated.

For teaching comments, protected atoms were verified from the bundled source representation rather than inferred from spelling. For UI/CLI examples, retained English was accepted only where the bundle showed an actual product/proper-name, code identity, command/output literal, or source-protected identity.

## Fresh exact-set judgments

| # | Exact owner | Package / state | Source SHA-256 | Target SHA-256 | Rating | Independent evidence |
|---:|---|---|---|---|:---:|---|
| 1 | `_content/doc/database/cancel-operations.md` | `learn-docs-v1` / `review-required` | `c71ef831003d93f55e7ffb503aadb883797e574b21d905caa42c783cf02ff683` | `106355f0bf6dcf50bc7120adbfd2e2446ab06e0e974ef3499dd818b6d0c97307` | **A** | Context 取消、超时传播与资源关闭语义准确；技术标识保持正确。 |
| 2 | `_content/doc/database/change-data.md` | `learn-docs-v1` / `review-required` | `7d33ffb1904495008147b115fbace5f82640e209c492b13f406363a61837bb55` | `1b5471f24ad710082bdfe3e7dae5bbf75fec5482b1cd0913909a16eafc2d47bf` | **A** | 数据修改、Exec/RowsAffected 示例及 Postgres/pq 技术身份处理准确。 |
| 3 | `_content/doc/database/execute-transactions.md` | `learn-docs-v1` / `review-required` | `3e8e4ee1071772b796cf0e467f4a2cc8065e866385604116a6ddd3d0b07ee59f` | `4a51d4e086bc4ced0078b3883a4fe47fc014387b9cb48091372a4ff5406326e9` | **A** | Tx/Commit/Rollback/defer 事务流程准确；当前教学注释中的库存表述已正确本地化。 |
| 4 | `_content/doc/database/index.md` | `learn-docs-v1` / `review-required` | `8335626ef100c20d927f52d02c60850eca7b0e9d4c097c796484529a7f3dd3c9` | `4ce5aff6dcabf901774d497f2ba8a9ed5f775360452dcf212537fa0d37858d57` | **A** | SQL/NoSQL、database/sql、驱动与 ORM 概览准确；schema 等技术术语有明确上下文。 |
| 5 | `_content/doc/database/manage-connections.md` | `learn-docs-v1` / `review-required` | `c0af88c4644c5118003126a32219fd786b47ae719f267d9b22cbc4954628ee0d` | `54f1084bf7d560dc322b0e7bfff266273a423936971cbc494be5cd1a9fa0f4b9` | **A** | 连接池、DB 句柄与连接生命周期说明准确。 |
| 6 | `_content/doc/database/open-handle.md` | `learn-docs-v1` / `review-required` | `544c86d9189672ad1008bed23999c977e1013042cb5d3d30a145b0efb6bcf58c` | `48d184661b7bac5aa2dd1fca94495f141238663608cadb0b29bfb399ebca4617` | **A** | 打开数据库句柄、Connector 与 MySQL 配置语义准确；技术 API 身份保持。 |
| 7 | `_content/doc/database/prepared-statements.md` | `learn-docs-v1` / `review-required` | `37854cb2a8e7ef640129566162422472821faadcbab8dd2a7514513d40eff004` | `41c5502012c19902d7701d39a00e8f92d59b9d948d54d2832da2f5a9d3be5765` | **A** | 预处理语句、参数占位及资源关闭说明准确。 |
| 8 | `_content/doc/database/querying.md` | `learn-docs-v1` / `review-required` | `02e399c4e8b9895689676f976ce052da6d6efa6f6bed3c7368314a47e3314864` | `be6c31809715e6053f14ac42be341ac690fd1a8ea2063bee56e541da138109f6` | **A** | Query/QueryRow、Rows、Scan 与 null 处理说明准确。 |
| 9 | `_content/doc/database/sql-injection.md` | `learn-docs-v1` / `review-required` | `b8dac8aa9f02e71bd0b5dda8f6e26706ff22e19c0a3149aae53946b2b10f864a` | `420eac44995243fc06468d22058b60de7f09619f484215fe5a4819dd8fde088d` | **A** | SQL 注入风险与参数化查询建议准确，示例身份保持。 |
| 10 | `_content/doc/index.html` | `learn-docs-v1` / `review-required` | `1e1ec2ae02d56739bc7491c64cc3d1d3e269423f22566d2a822b06c35c9470e3` | `0ce9f01c7816f91ca2aeca7357fe437586be994c23a81b75fe2b1a70ef649a99` | **A** | Docs 概览的栏目、链接、标题与说明文字完整自然；专名/页面名保留合理。 |
| 11 | `_content/doc/install.html` | `learn-docs-v1` / `review-required` | `bbebc94da105910fb6f002a31a97f859c47202417cba4a0a60d6b1093e731c5c` | `5a5aea80bd46b4957107833524000d590a8e828a30e6c6a2a28d4d8a2d1da003` | **A** | Linux/macOS/Windows 安装步骤完整；上一轮命令提示符周围异常空格在当前 bytes 中保持关闭。 |
| 12 | `_content/doc/modules/developing.md` | `learn-docs-v1` / `review-required` | `b536e09618906a025e579d4715c3218dd4cc32ba4b1a4554d8dd6e582a7f8ed8` | `24bf339f344077b37be88c17d0b9a45b6a5d77785436f2d5eb31021f83da1352` | **A** | 模块开发、发布、模块路径与 replace 等工作流说明准确。 |
| 13 | `_content/doc/modules/gomod-ref.md` | `learn-docs-v1` / `review-required` | `f2d3e578640d2a9522a9667b8a203e6a14d60509df1e5c04ad54ca14a6c3d8bd` | `1e60c8b568ff9aad5e3048ca16fec987a1dc29a4c95a408a85c2126f00d33d54` | **A** | go.mod 参考的 module/go/toolchain/godebug/require/tool/replace/exclude/retract/ignore 等 directive 身份保持，解释完整。 |
| 14 | `_content/doc/modules/major-version.md` | `learn-docs-v1` / `review-required` | `7d052c1b96c1d537cfede56c69dc92684344172ff03ef2bc87c33d2271c5d36c` | `aac2bf83587394167c475f2565fa918a4abb8256faee12b3e874cdd73e58ac92` | **A** | 主版本兼容规则与 /v2 模块路径语义准确。 |
| 15 | `_content/doc/modules/managing-dependencies.md` | `learn-docs-v1` / `review-required` | `0d0ba363e0214a23116f0d4e6e016968a31412674970839d0caa7957e17b1ee7` | `a038ca66867d8cf0af375367824455d7deb4e52306bb3c083084349ac49cdd53` | **A** | 依赖管理、版本选择、fork/replace、工具依赖与命令说明准确。 |
| 16 | `_content/doc/modules/managing-source.md` | `learn-docs-v1` / `review-required` | `9edc5cfdd586954d36a2851147eff163cf3e71aaebf3c3499a1a3934245b6a5b` | `96f26e4de572bdecf0d7df22a71f0e532f89d08ee85b64ebff11dbb724a61c03` | **A** | 源码仓库布局、模块目录和版本控制说明准确。 |
| 17 | `_content/doc/modules/version-numbers.md` | `learn-docs-v1` / `review-required` | `43668bda4143e7107f12dc3b3d9a49a1b15f96e1ba1c93c1a6a464b7fbfabbd5` | `56637dde6e01ac385649b78fb79a9231608bedd1bd2fbd6638fbef4db4ca37ac` | **A** | 语义化版本、pre-release/pseudo-version 与兼容性说明准确。 |
| 18 | `_content/doc/security/best-practices.md` | `learn-docs-v1` / `review-required` | `9f1184cde64388824a4d5cb19ee5938b3fe75ce5b5378ee2475552b8da6dcbe4` | `8035c7be02ee4bf7de24a41a37f038fa012de8092c74a881ee51e3c9014ac708` | **A** | 安全最佳实践、输入/输出、依赖与敏感信息处理表述准确。 |
| 19 | `_content/doc/security/fuzz/index.md` | `learn-docs-v1` / `review-required` | `69bd18d0702cab7d9f3a9a4e1fb20f316cbefc518d0e804c7e753a538bd15bbb` | `db81372714229c180ae62806951b153231261d786ed451f2275c82b952bd1645` | **A** | Fuzzing 概览、术语与 seed corpus 等概念准确。 |
| 20 | `_content/doc/security/fuzz/technical.md` | `learn-docs-v1` / `review-required` | `30f0008d41be96f888cf08aaa8b7cf9101b93d1438ad17d8838016f74fc263b6` | `21cf69052365689cc570660daf96ce6867459bc2a128ea2f4561c6ae04a77bfc` | **A** | 模糊测试技术实现、worker/coverage/语料库流程与受保护身份处理准确。 |
| 21 | `_content/doc/security/policy.md` | `learn-docs-v1` / `review-required` | `a5b5e3a901c57743ad9f6da63e0f73668273b1ca17cacd865e7becc32bc69d28` | `53faee6d37fd717b2b704c5f55eb0019876dabf75b90b8615140395883a50879` | **A** | 安全政策与披露流程忠实于 source；保留的 UI/引用原文属于正式上下文。 |
| 22 | `_content/doc/security/vuln/cna.md` | `learn-docs-v1` / `review-required` | `baeefa9cc4fcf4983062a2012ebdf4940357d7084333bf470a27a7d00f6e1a73` | `f4a64e3307170d155b79597ab198346fc9938a16351f5ddd48c8de3682ec2c19` | **A** | CNA/CVE 角色、申请与漏洞编号流程说明准确。 |
| 23 | `_content/doc/security/vuln/database.md` | `learn-docs-v1` / `review-required` | `57d52ce73fb1eb5d02a6889de1604bdd9e0edd8617d507a575acf401c228c1a7` | `7b0c733e12c2760e41a9450afa349f022b6d81c6f2c3bb56b27fed3c0065f3fe` | **A** | Go 漏洞数据库、OSV/schema 字段与数据流说明准确。 |
| 24 | `_content/doc/security/vuln/editor.md` | `learn-docs-v1` / `review-required` | `0b494da11a9af83183ed913e3c72f4bd8e9a7b7a9359a3b5d66a1abbf6145363` | `bc6accf37fefd0ccfb0342557141b8c4545d83d842f604c079668cec318fe616` | **A** | 编辑器/IDE 漏洞检查集成及 govulncheck 技术身份处理准确。 |
| 25 | `_content/doc/security/vuln/index.md` | `learn-docs-v1` / `review-required` | `67c5adf783fd88accf098042728568e8c9ad3e2a04fb390ba147678a38a2a823` | `c282d97c9437ff2a74a23af0732e285cf2fb32bb1ac6b57b7e18324152ca868d` | **A** | 漏洞管理概览、工具与数据库关系说明准确。 |
| 26 | `_content/doc/tutorial/add-a-test.html` | `learn-docs-v1` / `review-required` | `d5ea155f25736df5051fddc35df81af3600b57700972d8fde4c344345c9a0ca0` | `dabeb11476ff021f151d4f7503c545c4b601cbd6d7d2999fdfb2fbe3f4c0cb34` | **A** | 单元测试教程完整；教学注释已本地化，greetings/Name 等候选有包名或测试命名身份依据。 |
| 27 | `_content/doc/tutorial/call-module-code.html` | `learn-docs-v1` / `review-required` | `e15097929f143836d6b0ba6f7ed56b1a6f61fec64d8e4fbab78407af439a2460` | `1503eeea5b88454cdffe68a753a2b355176639e41c6df2d0da201ec47a98fe38` | **A** | 跨模块调用教程完整；教学注释中的 message 是 source 明确保护的变量身份。 |
| 28 | `_content/doc/tutorial/create-module.html` | `learn-docs-v1` / `review-required` | `e86bbbcbb07dbd6aa9a5e3e00ddf7525888f8f4298299818b9c7cf7b2407d144` | `90ecd1c0e1c24eac0834e54ac146003176b327fe4a75d412a9cfa85a3199ca50` | **A** | 创建模块教程完整；教学注释中的 name/message 均由 source-representation 明确绑定为 protected atom。 |
| 29 | `_content/doc/tutorial/database-access.md` | `learn-docs-v1` / `review-required` | `006b82bedadb9fbf37ab24e3e7e09ae8f86abc8870d0b1df45e67b4d6ea337e1` | `69c1be354adff7996c65dce4c16d4eb98265afa5f22a2d9bc90851a737cd3a50` | **A** | 数据库访问教程完整；album 等代码标识符与“唱片”等自然语言表述边界正确。 |
| 30 | `_content/doc/tutorial/fuzz.md` | `learn-docs-v1` / `review-required` | `91f902e95484e8320b35801d1bb22c12b90f08983a3a269ca373cce96c8cc903` | `40aff7bf5a6995ebb1b8c8f9a03ebb02fba4e597743d91d02eae85e2019a4a52` | **A** | 模糊测试教程完整；rune、FuzzXxx/TestXxx、CLI 输出与 new interesting 等均按技术/实际输出语境保留。 |
| 31 | `_content/doc/tutorial/getting-started.html` | `learn-docs-v1` / `review-required` | `b4794678dc335ab850ceb21bc7b3a9896a401717d906a5242758803b444d45bd` | `aa409ebd7f71e9380a1e813f6de971c4c56b03b0a307e699dc2898210a9f9d44` | **A** | Go 入门教程完整；pkg.go.dev 的 Other major versions、Documentation、Index 等界面原文按实际 UI 语境保留。 |
| 32 | `_content/doc/tutorial/govulncheck.md` | `learn-docs-v1` / `review-required` | `6517f5eb2bc73ca2e1befbb643fcc5cd4d381dbbf404acf03bc12395393809f9` | `acadca139583aa5d7e7df3328762f143328979d8fc932eedf613dd8a114c18dd` | **A** | govulncheck 教程完整；Informational、More info、fixed in 等为示例 CLI 输出，不构成漏译。 |
| 33 | `_content/doc/tutorial/greetings-multiple-people.html` | `learn-docs-v1` / `review-required` | `8119036dcc03148e6bdadf5c5e5f39a1b01d1175b4875ff04ce9591636e3e84b` | `2290aa2fd288059787349b98c12451235a9bff38492d5d0f9ada6487f8e6fd9a` | **A** | 多人问候教程完整；names/messages/formats 等教学注释 token 均有 source protected identity 依据。 |
| 34 | `_content/doc/tutorial/handle-errors.html` | `learn-docs-v1` / `review-required` | `10e61d7f50095845bd2e313add841500b189bb7ddda6c3b7fee248f8cdc53a89` | `d482e93990110a85314284c042d2988f83ffdfc1731f94a7f035d3039d4c064c` | **A** | 错误处理教程完整；error/nil/API 身份和教学注释自然语言处理正确。 |
| 35 | `_content/doc/tutorial/index.html` | `learn-docs-v1` / `review-required` | `c9ecfeee2bb8e450f8f30e38b997cd663b0d904021299d5cb400796e1b43eb55` | `9eb066be62d3428fb2530de5c2cf221a7d4366d852b46f54f0bafa6e99aabfa2` | **A** | 教程索引标题与说明完整；Gin、RESTful、VS Code、govulncheck 等专名/产品名保留合理。 |
| 36 | `_content/doc/tutorial/json.md` | `learn-docs-v1` / `review-required` | `9bb5bed860a71bdb4dc9776c9eff2e5f4a40f1ca9851851bfd1619c1793970be` | `1bee6181a8c3641a3430e01739fb15101f29aba82ad3a77de2246bd724634363` | **A** | JSON v2 编码/解码、any、引用类型、流式 API 与自定义 marshal/unmarshal 说明准确。 |
| 37 | `_content/doc/tutorial/random-greeting.html` | `learn-docs-v1` / `review-required` | `9951ede236291e2db0beaa868159e101bc2983f9754c587c3ab3954fa26cdfbe` | `1b4ffc02fc8434d2bc70c1077c315d25115e1714fb45e98030ca063d5c508949` | **A** | 随机问候教程完整；formats 等受保护变量身份与自然语言消息表述边界正确。 |
| 38 | `_content/doc/tutorial/web-service-gin.md` | `learn-docs-v1` / `review-required` | `3342ff17a8b087b5d5a2a3c03d3fbcf4197eafd943c65a05c62c43df0cf33cf4` | `e05f4cfd3fedd64c099398d8c10b2008ee97cfb153b2d154dbbfd622e7f13ae2` | **A** | Gin RESTful Web 服务教程完整；路由、album 标识符与自然语言“唱片”表述边界正确。 |
| 39 | `_content/doc/tutorial/workspaces.md` | `learn-docs-v1` / `review-required` | `4991323de780ed74be6286cb07f2b1cfae1c03d27aa80ff864a151782bd293de` | `6bbddaa61760331ee817dd9447c2201d4b1aebaa2d01ed94cce7084287b8a2e8` | **A** | 多模块工作区、go.work/use、Git 仓库与 replace 替代关系说明准确。 |
| 40 | `_content/index.md` | `site-v2-shell` / `context-review-required` | `7765e289fc5abccf8b786fa408c9d60078e2c27168e66778d060590e3c6ba986` | `354119aa0bead4addc65cebe64c656b3305f915d4f38ca799a1bb88f5b7b8ded` | **B** | B：Homepage 的“在线学习”链接仍为 `/learn#online-learning`，但当前 bundled `/learn/` target 不存在 `online-learning` fragment target；路由存在不等于 fragment 有效。其余已审核 Homepage 文案未发现新的真实缺陷。 |
| 41 | `_content/site.tmpl` | `site-v2-shell` / `review-required` | `88d7b52a319081fa9bf5a93143f152d83fc1f22465a39c5f553ff99c86ad754c` | `d439f4f0a776c470ad9ae8095369161268b5f531bb6e718371933bd7449c2089` | **B** | B：Open Graph og:title 的非首页后缀仍为英文 “The Go Programming Language”；这是对用户可见的社交分享 metadata，应本地化。其余共享模板可见文案与 metadata 未发现新的真实缺陷。 |
| 42 | `_content/testimonials.yaml` | `site-v2-shell` / `review-required` | `ac356b5080759a9d26aec839339263ad05fed58131a4ba9eeea174af6066e13a` | `b388229fdb04ce7b0286179dc9045700aad352e3b58b21b5b157fb2302400a2f` | **A** | Testimonials 三组结构化内容语义自然；Open Shift/Kubernetes 为专名。 |
| 43 | `data/site-shell/translation.html` | `site-v2-shell` / `review-required` | `232dc68b9a9115402c089469706ed9650aefc7567411274af844dfd6ee432ab5` | `62a27d0e78f4eb0334062b03fde948419eb9394453b8e3a161e9dc3faeb705aa` | **A** | 项目说明页的覆盖数量、Go Local 链接状态、工作流、质量、维护、反馈与支持文案一致准确。 |

## Exact findings

### B — `_content/index.md` — `surface-integration`

位置：`_content/index.md` Homepage target line 294，资源项“在线学习”的链接为 `href="/learn#online-learning"`。同一 Bundle 中 `/learn/` 的 current carried target（`_content/learn/index.md`）实际显式 section IDs 为 `selected-tutorials`、`guided-learning-journeys`、`self-paced-labs`、`tutorials`、`training`、`featured-books`，不存在 `online-learning`。Homepage 当前另外三个 `/learn#...` fragment（`featured-books`、`guided-learning-journeys`、`self-paced-labs`）均可在同一 Learn target 中找到 exact ID，只有 `online-learning` 缺失。`integration/canonical-routes.json` 仅包含 `/learn/` 路由，不能证明 fragment 存在；Bundle 的 runtime/render/composition evidence 也没有提供 `online-learning` alias、redirect 或 hash rewrite 的正式证明。因此点击该链接可以到达 `/learn/` 页面，但不能命中其声明的目标锚点，属于真实的 Surface 路由/组合缺陷。修订要求：在不改变本地化文案语义和无关结构的前提下，使 Homepage 链接指向当前 `/learn/` 中真实存在、语义对应的 fragment，或由 bounded repository engineering 建立并验证正式兼容 alias；随后重建 successor Integrated Surface 并独立复审。

Source/target basis: Homepage source 与 zh-CN target 均保留 `/learn#online-learning`；当前 bundled Learn source/target 均没有 `online-learning` section。该问题不是翻译风格偏好，也不是 TranslationUnit 文案缺陷，而是当前 Surface 中链接声明与实际组合目标不一致。

No TU `artifacts` are attached because this is a `surface-integration` finding; the owner is the fresh reviewed integration anchor `_content/index.md`.

### B — `_content/site.tmpl` — `structured-surface-language`

位置：`_content/site.tmpl` 的 `<meta name="og:title">`（target line 35；machine locator `html/meta/og:title@1823`）。当前 zh-CN target 仍包含 `{{if ne .URL "/"}} - The Go Programming Language{{end}}`，而紧邻的普通 `<title>` 已本地化为 `{{if ne .URL "/"}} - Go 编程语言{{end}}`。Open Graph title 会作为社交分享/预览 metadata 对用户可见；`The Go Programming Language` 在此处是普通可见自然语言，不是代码标识符、命令、专名或 source-protected identity。修订要求：仅本地化该可见后缀（例如与 `<title>` 一致使用 `Go 编程语言`），保持 `.title`、URL/Wiki 条件、模板 action、HTML 结构及其他技术 identity 不变；随后重新验证共享模板的 current structured output 与 successor Surface。

Source basis: upstream template contains the English brand-description suffix; the zh-CN localized surface already translates the same suffix in the ordinary `<title>`, so leaving the Open Graph counterpart in English creates a real locale metadata inconsistency rather than a stylistic preference.

No TU `artifacts` are attached because this is a registered shared structured owner, not a TranslationUnit finding.

## Machine-attention disposition

The attention auxiliary was treated only as review assistance. Examples accepted as non-defects include `Connector`, `SQLDrivers`, directive names such as `require`/`replace`, pkg.go.dev UI literals such as `Other major versions`, `Documentation` and `Index`, govulncheck example-output literals such as `Informational`/`More info`/`fixed in`, protected teaching-comment atoms such as `name`/`message`/`formats`/`names`/`messages`, and proper/product names such as Google, Gopher, Kubernetes, Gin, Windows and macOS.

The `site.tmpl` machine candidate `The Go Programming Language` was **not** dismissed: direct source/target and metadata-context review established the B finding above.

## Integration and runtime/public composition review

- Canonical route set: `158` and exact scope composition were internally consistent at route level, but route existence does not validate URL fragments.
- Homepage shared composition (`_content/index.md`, `_content/site.tmpl`, `_content/testimonials.yaml`, plus carried shared context) was reviewed as required for the `context-review-required` Page. A post-review clarification before `surface-record` rechecked the exact `/learn#online-learning` predicate against the same frozen Bundle and confirmed that the fragment is absent from the current `/learn/` target. The prior A judgment for Homepage was therefore an Independent Reviewer omission and is corrected to B in this evidence/result.
- Bounded consistency recheck of the Homepage `/learn#...` links found four fragment links: `featured-books`, `guided-learning-journeys`, `self-paced-labs`, and `online-learning`. The first three resolve to exact IDs in the bundled Learn target; only `online-learning` does not. No additional Site Shell fragment mismatch was found in the already-completed records. This was a correction/consistency check, not a new full 43-asset invocation.
- The four submitted Go-local-link locales `sw-TZ`, `kk-KZ`, `fa-IR`, `am-ET` are explicitly frozen in `adsUnsupportedLocales`. `AdvertisingForLocale` returns `AdsUnsupported` for them, and Site v2 `AdPolicy.Enabled` returns false for that policy before any Learn/Docs route eligibility check. Therefore the full-site no-ad constraint is satisfied by the current bundled runtime/public authority; no `surface-integration` finding is raised.
- For `zh-CN`, the project page statement that Homepage/Translation are ad-free and Tour advertising follows its locale publication policy is consistent with the bundled runtime authority.

## Result

- FRESH_REVIEW_COMPLETED: `43/43`
- A_COUNT: `41`
- B_COUNT: `2`
- C_COUNT: `0`
- DECISION: `failed`
- EXACT_FINDING_COUNT: `2`
- SEMANTIC_RDC_CALLS: `0`
- RESULT: `FAILED` — independent review completed successfully, but the Surface does not satisfy A-only acceptance because two real findings remain: one `surface-integration` finding and one `structured-surface-language` finding.

## Pre-record clarification correction

Before `surface-record`, the Coordinator requested an exact independent clarification of the Surface 003 `/learn#online-learning` integration predicate. Re-reading the same Surface 004 Bundle established that the earlier Surface 003 finding was real and remains unresolved in Surface 004. This corrected evidence supersedes the earlier Surface 004 Reviewer evidence bytes for the same `review_id`; scope, reviewer session, Bundle identity and all unaffected judgments are unchanged. No repository mutation occurred before this correction.

## Reviewer boundary

No candidate was modified. No Generation, repository record, revision export, activation, promotion, publication, or Production mutation was performed. This evidence stops at the Independent Reviewer boundary and is returned to the Coordinator.
