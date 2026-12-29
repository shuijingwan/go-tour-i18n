# Learn / Docs en-GB successor Snapshot re-QC

## 结论与审核身份

| 项目 | 实际值 |
| --- | --- |
| PROJECT | `shuijingwan/go-tour-i18n` |
| ROLE | Independent Reviewer |
| LOCALE / CONTENT_PACKAGE | `en-GB` / `learn-docs-v1` |
| TASK | `independent-re-qc` |
| REVIEWER_SESSION | `chatgpt-work-en-GB-reviewer-20261228-001` |
| GENERATION_SESSION | `01a2bb68-5d3d-7560-b79c-32f424caae08` |
| ACTUAL_MODEL / ACTUAL_EFFORT | GPT-6.2 Sol / Extra High (`xhigh`) |
| 身份依据 | 维护者此前核实的 Reviewer 会话选择器配置未变。Reviewer 与 Generation 的会话 ID 不同，本会话未参与候选生成或修订。 |
| RESULT | PASS，两页均为 A，原 B01 与 B02 完全关闭。 |
| DOCS_CHECK / DOCS_READ / MISSING | PASS / 8 / NONE |
| INPUT_GATE / CURRENT_CHECK | PASS / PASS，CURRENT 依据维护者 Local Terminal 的 `stage generation-land` 终态 |
| Snapshot lineage | `learn-docs-v1-qc-001` → `learn-docs-v1-qc-002` |
| Exact working set | `page`，稳定索引 `4,15`，共 2 个 |
| 复审评级 | REVIEWED=2，UNREVIEWED=0，A=2，B=0，C=0，D=0，NON_A=0 |
| 闭环统计 | PREVIOUS_B01_CLOSURE=CLOSED，PREVIOUS_B02_CLOSURE=CLOSED，SAME_CLASS_RESIDUAL=0，NEW_FINDINGS=0 |
| Carry-forward | 49 项，逐条核对冻结 scope 中的身份，单独计数。 |
| Language Attention | 68 条均为 `source-prose-overlap`，已审核 68，未审核 0。 |
| 上游反馈候选 | 4 项，1 项关联既有 U09，3 项为本轮新增上游观察。 |
| REMOTE_CALLS_USED / QUOTA_USED | 0 / NOT_MEASURED |

## 冻结输入、前驱与工作集

| 输入 | 身份 |
| --- | --- |
| Reviewer ZIP | `en-GB-learn-docs-qc-002-reviewer.zip` |
| Bundle bytes | `496562` |
| BUNDLE_SHA256 | `eada13cf9a3264214f789ad11b77fddc2c2ea34e47d93f499a42cb06af9bc3da` |
| Bundle manifest SHA256 | `0ad3befb2a0dcd3fab7c18dcb9e6b934a8ac4ae46f19e28649b2db85bcda42de` |
| Manifest schema / kind | `1 / go-tour-i18n/translation-unit-quality-check-reviewer-bundle` |
| INPUT_IDENTITY_SHA256 | `528ad904383c5537ae801490a64030f6415b1faa0bd622d4eb4453ee508296c2` |
| SNAPSHOT_MANIFEST_SHA256 | `31cccdd6a7578fd8069717138a4cf741e15ddecbf4f1959d57c24ba91a96315f` |
| Content package scope identity SHA256 | `19cca3742fc2b55984c00c8d06e0fef6c085c97bbe133ef198dbfa29cdc82e8f` |
| PREVIOUS_RESULTS_SHA256（维护者终态） | `7ada2f8fc04c1ff1d8699adf1e332d365e99fafa3daa515ebd8d31bd4a3b2307` |
| 前驱 Snapshot manifest SHA256 | `0504c938c773ea93ffb8c2a7895c41769b866ec6552d4cbc2d4346e7ca7033ca` |
| 前驱第 1 组 judgments SHA256 | `1fd6d821d6434fec9d0ddac5d4a7e39effb1c17a4ad246eb845ad3b14375f921` |
| Quality Check context SHA256 | `98c27c5cb263642c1144ee3c0833eaec2ac281ccd792fdd4bd017a1495399578` |
| Rubric | `translation-quality/v1` |
| Batch / attempt | `codex-en-GB-008 / 1` |
| Batch manifest SHA256 | `0c6d6dcd30bac4ac5af9dfb24195ede4d3f62f9fc2402ee4d2cf0a1cb0b8f6fe` |
| Unified glossary SHA256 | `bd6ef61add6de5c6f56372d24eee09c0cf581c39a39ee353a8007dd87014393a` |
| Locale language policy SHA256 | `34ecc9edffe066d3919898e7021664be2ad64b5e53122c3ade21b03983fa7b28` |
| Language Attention SHA256 | `700720b05d4750a14a6a9e6a0e3eb6d32c7aed07e51380ef6e7789cd1274279e` |
| Judgments SHA256 | `b6b6511f90269396608d51797b1bd74b50b98a6186f99a0a18d87e67cfaa1c9e` |
| Judgments bytes | `223` |

完整读取随包 19 个成员，含 manifest 及其列出的 18 个输入文件。验证成员路径、CRC、字节数与 SHA256，按 `bundle_path` 排序，以路径、NUL、SHA256、NUL 拼接重算 input identity，结果与 manifest 和交接一致。

Snapshot 含 51 个 Page。冻结工作集的首尾稳定索引为 4 和 15，精确集合为 `{4,15}`。待审为 2，本 Snapshot 已登记结果为 0，前驱有效 A 继承 49。逐项比对前驱 manifest 与本轮 carry-forward 身份，49 项一致。本轮只产生两个 fresh judgment。

批次清单内的两项 `previous_finding` 与首次审核交付的 judgment 文本逐字相同，均是 `exact-instance-only`，修订反馈来源为 `quality_check`。前驱注册结果 SHA256 来自维护者已完成的正式终态，注册结果原件不在本轮 ZIP 清单。前驱 Reviewer ZIP 只用于校验身份、提取两页先前候选和比较修订边界。

本轮两项均绑定 `codex-en-GB-008`、attempt 1。分别重算 source、current target、validation 及受保护输入的 SHA256，并核对 381 个保护标记的顺序。两份验证记录均显示 `passed`，恢复与校验各 2/2 PASS 依据维护者终态。

## DOCS_READ

| Bundle 路径 | SHA256 | 条款 |
| --- | --- | --- |
| `authority/AGENTS.md` | `2191ba49ff53913415d54e3d4c6cdcbbf41e94d11df771af895191f707230afc` | 角色、Bundle-local 预检、权限与停止点 |
| `authority/docs/WORKFLOW_HANDOFF.md` | `ab381d0471ed5c6f406395f4151a3ca5616acc72f13ad6455f162cb365d3ebf6` | 上游和本地责任、风险裁决与正式终态 |
| `authority/docs/SHARED_TRANSLATION_UNIT_LIFECYCLE.md` | `2be20d0f3793679e234d0e6abb0b28d9dd67e54e9eae10b701858e53d69b91bc` | 不连续 exact pending scope、49 项 carry-forward、角色隔离 |
| `authority/docs/TRANSLATION_QUALITY_REVIEW.md` | `7e27b718a3ad24c57e3e2e0d75a5dca87947d17ee8fd45ab2e6fc9aa314cf1be` | A/B/C/D、judgments、successor re-QC 与 same-class residual |
| `authority/docs/TRANSLATION_TASK_SPEC.md` | `1a6f1e2f39d6e147a7a75db792b220955d881a1a9a87cadb887df325b4bcacf0` | 完整 Page、开放属性、保护结构与精确修订 |
| `authority/docs/CHATGPT_LANGUAGE_GENERATION.md` | `b088d54acbfed7f77b313ce5ff6b083dc007202221cfa89960fb391609ed9157` | 独立 Reviewer、合法会话复用、无 repository remote call |
| `authority/docs/GLOSSARY_REVIEW.md` | `cd451401ae80effa89dde2df2352dc0a35d36612119f7e370e6f79b11efdf884` | 统一术语及候选合规边界 |
| `authority/docs/LANGUAGE_DEFECT_EXHAUSTION.md` | `fdc1e955f847463f6ab661360aa3e50f193db74e3e6b95d323ce022e8f90d071` | source-prose-overlap 的处置与核对 |

## 逐页独立结论

通读两个完整冻结英文 Page 与恢复后的 en-GB 候选，包括相同内容、行内代码、受保护示例、链接、标题、导航及注释。对照 locale policy 与统一 glossary 的 8 mandatory、39 preferred、0 forbidden、2 keep，核对技术术语及英式英语义务。比较 predecessor 与 current candidate 的完整字节，验证获批实例以外的文本和保护结构。

| 稳定索引 | 完整 Unit ID | Source path | 源码行数 | Rating | Decision | Attention | 独立审核依据 |
| --- | --- | --- | --- | --- | --- | --- | --- |
| 4 | `ac96ff288b73304d3c61dcee7965ec6e2ff3da2d71518b9b952b44af38ec8a22` | `_content/doc/tutorial/compile-install.html` | 180 | A | approved | 23 | 开头自然说明将学习两个新 Go 命令，与 L13 的数量相符。逐段核对 go run/build/install 的区别、执行及安装顺序、GOBIN、PATH、两平台命令、示例输出和前后导航。Windows shell/PATH 说明的原文范围另见上游表。 |
| 15 | `b49d8e873a0f66f6803077eb534583a155d2bd209a032d7c00fba8fea856da5c` | `_content/doc/tutorial/json.md` | 370 | A | approved | 45 | 逐节核对编码、字段标签、解码、any、类型断言和类型 switch、指针及切片、流式 API 及自定义版本表示。七处普通说明文字的英国拼写自然，编解码方向、类型、接口名、代码和链接保持原义。技术示例及少量原文问题见上游表。 |

## 前驱 finding closure

### B01 · CLOSED

`_content/doc/tutorial/compile-install.html` L7 的 `a couple new <code>go</code> commands` 已改为 `a couple of new <code>go</code> commands`。这符合英国英语用法，并与 L13 的两个额外命令一致。核对整页的 `couple` 及数量短语，只有 L7 这一处，原类别无残留。逐字节比较确认候选仅在该处增加 `of `。受保护的 `<code>go</code>`、标记、命令、平台路径、输出和导航保持。

### B02 · CLOSED

六行七处普通说明词形均已使用双 `l`。下表按冻结源与当前候选的相同物理行坐标核对每处。

| 位置 | 前驱词形 | 当前词形 | 上下文检查 |
| --- | --- | --- | --- |
| L252 | `Unmarshaling` | `Unmarshalling` | 指将 JSON 解码为 `FamilyMember`。 |
| L261 | `unmarshaling` | `unmarshalling` | 指将 JSON 解码到本段指针结构。 |
| L295，第 1 处 | `marshaling` | `marshalling` | 指向流写出 JSON。 |
| L295，第 2 处 | `unmarshaling` | `unmarshalling` | 指从流读入 JSON。 |
| L326 | `unmarshaling` | `unmarshalling` | 对应 `UnmarshalerFrom` 的自定义解码。 |
| L346 | `marshaling` | `marshalling` | 对应 Version 的自定义编码。 |
| L365 | `unmarshaling` | `unmarshalling` | 对应版本字符串的自定义解码。 |

整页对大小写不敏感的 `(un)?marshaling` 作完整词扫描，发现 0 项残留。七处双 `l` 词形的位置均与授权实例一致。前驱候选在 L127、L310 已使用 `behaviour`，这两处在本轮保持前驱字节。还原七处词形后与前驱候选逐字节一致。`MarshalWrite`、`UnmarshalRead`、`MarshalerTo`、`UnmarshalerFrom`、`MarshalJSONTo`、`UnmarshalJSONFrom`、词干 `marshal` 和第三人称 `marshals`、`unmarshals` 均保持。

## 本地 findings

两项前驱缺陷完全关闭，同类残留为 0。两页均未发现越权修改或新增本地缺陷，非 A finding 为 0。

## 上游反馈候选

下列问题来自相同的冻结原文，当前候选未新增、扩大或改变问题。本表独立于本地评级。U09 延续首轮编号，已知问题未重复计作新发现。示例及命令风险交 Coordinator / Maintainer 裁决受影响的发布决定。本轮采用冻结文本及示例的静态对照。

| 编号与来源 | 路径、Unit ID、原文位置 | 依据与影响 | 处置 |
| --- | --- | --- | --- |
| U09（首次审核已记） | `_content/doc/tutorial/json.md` `b49d8e873a0f66f6803077eb534583a155d2bd209a032d7c00fba8fea856da5c` L312–323、L338、L349–366 | Version 示例声明 `v` 却将 `s` 传给 `json.Marshal`，该片段不能据此编译并产生所述 Version 输出。`these method` 的数不一致仍在。解码示例用 `fmt.Sscanf` 读三个整数，未验证整串消耗，却宣称要求严格的三段格式。候选只地区化相关开放说明词形。 | 示例编译及格式验证风险，交 Coordinator / Maintainer 裁决。 |
| R01（本轮上游观察） | `_content/doc/tutorial/compile-install.html` `ac96ff288b73304d3c61dcee7965ec6e2ff3da2d71518b9b952b44af38ec8a22` L60–66、L101–125、L152–166 | Windows 小节未明确区分 cmd.exe 与 PowerShell，示例采用 cmd.exe 的 PATH 写法。临时 PATH 写入只影响当前 shell 及继承它的进程，但末步让读者另开命令提示符。若从桌面开启无继承的新 shell，刚安装的命令可能仍找不到。 | 命令及安装后验证风险，交 Coordinator / Maintainer 裁决。 |
| R02（本轮上游观察） | `_content/doc/tutorial/json.md` `b49d8e873a0f66f6803077eb534583a155d2bd209a032d7c00fba8fea856da5c` L261–271 | 原文说 JSON 对象只要有 `Bar` 字段就会分配并填充指针，没有限定字段值。`{"Bar":null}` 是反例，解码后该指针为 nil。会影响读者对分配条件的理解。 | 常规教学反馈。 |
| R03（本轮上游观察） | `_content/doc/tutorial/json.md` `b49d8e873a0f66f6803077eb534583a155d2bd209a032d7c00fba8fea856da5c` L273–275 | 原文 `define "receiver" structure` 缺少限定词。这一限定词问题随原文保留，struct 示例和变量含义清楚。 | 常规语言反馈。 |

## Language Attention 逐条核对

索引 4 共 23 条，索引 15 共 45 条。逐条用包内 locator 和完整段落核对，表内序号为机器 JSON 的出现顺序，行号为当前候选位置。与本地 closure 或上游问题相关的提示单独标记。

| 序号 | 稳定索引 | 原 locator | 候选行 | 处置 |
| --- | --- | --- | --- | --- |
| 1 | 4 | `html/paragraph/1` | L7 | B01 已关闭，提示只覆盖改动前的共享词段 |
| 2 | 4 | `html/paragraph/1` | L8–10 | 语境核对通过 |
| 3 | 4 | `html/paragraph/11` | L70–72 | 语境核对通过 |
| 4 | 4 | `html/paragraph/12` | L75–76 | 语境核对通过 |
| 5 | 4 | `html/paragraph/14` | L85 | 语境核对通过 |
| 6 | 4 | `html/paragraph/15` | L95 | 语境核对通过 |
| 7 | 4 | `html/paragraph/15` | L96–97 | 语境核对通过 |
| 8 | 4 | `html/paragraph/16` | L102 | 语境核对通过 |
| 9 | 4 | `html/paragraph/17` | L105–106 | 语境核对通过 |
| 10 | 4 | `html/paragraph/18` | L111 | 语境核对通过 |
| 11 | 4 | `html/paragraph/2` | L13 | 语境核对通过 |
| 12 | 4 | `html/paragraph/20` | L130 | 语境核对通过 |
| 13 | 4 | `html/paragraph/20` | L131 | 语境核对通过 |
| 14 | 4 | `html/paragraph/20` | L132 | 语境核对通过 |
| 15 | 4 | `html/paragraph/22` | L153 | 联系 R01，PATH 与新进程原文条件 |
| 16 | 4 | `html/paragraph/23` | L160–161 | 联系 R01，PATH 与新进程原文条件 |
| 17 | 4 | `html/paragraph/25` | L177–179 | 语境核对通过 |
| 18 | 4 | `html/paragraph/3` | L19–20 | 语境核对通过 |
| 19 | 4 | `html/paragraph/5` | L29–30 | 语境核对通过 |
| 20 | 4 | `html/paragraph/6` | L35, L42 | 语境核对通过 |
| 21 | 4 | `html/paragraph/6` | L36 | 语境核对通过 |
| 22 | 4 | `html/paragraph/7` | L42 | 语境核对通过 |
| 23 | 4 | `html/paragraph/8` | L46–47 | 语境核对通过 |
| 24 | 15 | `markdown-rendered/html/paragraph/1` | L6–8 | 语境核对通过 |
| 25 | 15 | `markdown-rendered/html/paragraph/1` | L8–10 | 语境核对通过 |
| 26 | 15 | `markdown-rendered/html/paragraph/1` | L11 | 语境核对通过 |
| 27 | 15 | `markdown-rendered/html/paragraph/10` | L56 | 语境核对通过 |
| 28 | 15 | `markdown-rendered/html/paragraph/11` | L58–59 | 语境核对通过 |
| 29 | 15 | `markdown-rendered/html/paragraph/11` | L59 | 语境核对通过 |
| 30 | 15 | `markdown-rendered/html/paragraph/12` | L63 | 语境核对通过 |
| 31 | 15 | `markdown-rendered/html/paragraph/15` | L69–71 | 语境核对通过 |
| 32 | 15 | `markdown-rendered/html/paragraph/18` | L81 | 语境核对通过 |
| 33 | 15 | `markdown-rendered/html/paragraph/2` | L13–14 | 语境核对通过 |
| 34 | 15 | `markdown-rendered/html/paragraph/21` | L106–107 | 语境核对通过 |
| 35 | 15 | `markdown-rendered/html/paragraph/21` | L108–109 | 语境核对通过 |
| 36 | 15 | `markdown-rendered/html/paragraph/25` | L124–125 | 语境核对通过 |
| 37 | 15 | `markdown-rendered/html/paragraph/25` | L127–128 | 语境核对通过 |
| 38 | 15 | `markdown-rendered/html/paragraph/25` | L128–130 | 语境核对通过 |
| 39 | 15 | `markdown-rendered/html/paragraph/26` | L132 | 语境核对通过 |
| 40 | 15 | `markdown-rendered/html/paragraph/28` | L137–138 | 语境核对通过 |
| 41 | 15 | `markdown-rendered/html/paragraph/28` | L138 | 语境核对通过 |
| 42 | 15 | `markdown-rendered/html/paragraph/30` | L147 | 语境核对通过 |
| 43 | 15 | `markdown-rendered/html/paragraph/31` | L152 | 语境核对通过 |
| 44 | 15 | `markdown-rendered/html/paragraph/32` | L167–168 | 语境核对通过 |
| 45 | 15 | `markdown-rendered/html/paragraph/39` | L187 | 语境核对通过 |
| 46 | 15 | `markdown-rendered/html/paragraph/40` | L194–195 | 语境核对通过 |
| 47 | 15 | `markdown-rendered/html/paragraph/41` | L208 | 语境核对通过 |
| 48 | 15 | `markdown-rendered/html/paragraph/42` | L214–215 | 语境核对通过 |
| 49 | 15 | `markdown-rendered/html/paragraph/43` | L235 | 语境核对通过 |
| 50 | 15 | `markdown-rendered/html/paragraph/43` | L235 | 语境核对通过 |
| 51 | 15 | `markdown-rendered/html/paragraph/45` | L239 | 语境核对通过 |
| 52 | 15 | `markdown-rendered/html/paragraph/46` | L252–254 | B02 已关闭，邻接说明及流式 API 身份保持 |
| 53 | 15 | `markdown-rendered/html/paragraph/46` | L254–255 | 语境核对通过 |
| 54 | 15 | `markdown-rendered/html/paragraph/46` | L257–258 | 语境核对通过 |
| 55 | 15 | `markdown-rendered/html/paragraph/46` | L258–259 | 语境核对通过 |
| 56 | 15 | `markdown-rendered/html/paragraph/49` | L273–275 | 联系 R03，冻结原文语法 |
| 57 | 15 | `markdown-rendered/html/paragraph/50` | L285–286 | 语境核对通过 |
| 58 | 15 | `markdown-rendered/html/paragraph/50` | L287–288 | 语境核对通过 |
| 59 | 15 | `markdown-rendered/html/paragraph/50` | L288–290 | 语境核对通过 |
| 60 | 15 | `markdown-rendered/html/paragraph/52` | L295 | B02 已关闭，邻接说明及流式 API 身份保持 |
| 61 | 15 | `markdown-rendered/html/paragraph/53` | L302 | 语境核对通过 |
| 62 | 15 | `markdown-rendered/html/paragraph/56` | L312 | 联系 U09，冻结原文内容 |
| 63 | 15 | `markdown-rendered/html/paragraph/57` | L323 | 联系 U09，冻结原文内容 |
| 64 | 15 | `markdown-rendered/html/paragraph/59` | L338 | 联系 U09，冻结原文内容 |
| 65 | 15 | `markdown-rendered/html/paragraph/61` | L366 | 联系 U09，冻结原文内容 |
| 66 | 15 | `markdown-rendered/html/paragraph/63` | L370 | 语境核对通过 |
| 67 | 15 | `markdown-rendered/html/paragraph/7` | L42 | 语境核对通过 |
| 68 | 15 | `markdown-rendered/html/paragraph/9` | L54 | 语境核对通过 |

## 逐 Unit 字节身份

| 索引 | Source SHA256 | Previous candidate SHA256 | Current candidate SHA256 | Validation SHA256 | Protected input SHA256 |
| --- | --- | --- | --- | --- | --- |
| 4 | `207de8898ceffd8fe454d8d94ffabe348b1579dd0c5dbd31cd5625f39291d3a0` | `207de8898ceffd8fe454d8d94ffabe348b1579dd0c5dbd31cd5625f39291d3a0` | `da52239432cbc5720ef8fb98a9b816a95d88aba3f0cd84377bb3cf21241b2967` | `f1de66939eb4fb7b0ad095eace16b4967e8eb8ff0dc18a46a700b8da7cbaa2c9` | `4242c9e70ef87102c27cf6bba7e3b2a05add314e5d7668a5ea7b9121f1961973` |
| 15 | `9bb5bed860a71bdb4dc9776c9eff2e5f4a40f1ca9851851bfd1619c1793970be` | `2818b737e76139f78ce4659e5998f90f5346e18e3cbe318560113709959e2ebd` | `b40ec3002e0888180ac01d61eef351b6adc8d42325803b7e3913f28d00a40bfb` | `b2c5d37f64665b8bdfd4174977ac595e558d7d70db95edef966ef9306ee98379` | `2bb5c43ced6e3a7c3c8b94f6be127793c6c6063429cbbcb09435cd412df6e059` |

## 交接

两项本地语言判断及本证据交 Coordinator / Architecture。已识别的上游编译、格式验证与安装示例风险一并交接。本次到文件交付为止。
