# zh-CN Tour qc-012 独立 re-QC 审核证据

## 1. Invocation 与预检

- PROJECT: `shuijingwan/go-tour-i18n`
- ROLE: `Independent Reviewer`
- LOCALE: `zh-CN`
- CONTENT_PACKAGE: `tour-v1`
- TASK: `independent-re-QC`
- SNAPSHOT_ID: `qc-012`
- PREVIOUS_SNAPSHOT_ID: `qc-011`
- REVIEWER_SESSION: `chatgpt-zh-CN-reviewer`（沿用本会话原独立 Reviewer identity）
- PROVIDER: `chatgpt`
- MODEL: `gpt-6.2-sol-high`（维护者本轮指定；实际模型家族为 GPT-6.2，无法在会话内独立读取 Sol/High 选择器档位，不声明额外实测验证）
- BUNDLE_SHA256: `f7de229710378798a7bdc87a838b6a43000405982d1812996024af2ee04a6b87`
- BUNDLE_BYTES: `454214`
- INPUT_IDENTITY_SHA256: `f98046a8f234b3485a30b539bf45c83e70d2b260e01e875751386cff332ed12e`（manifest 声明与维护者交接值一致；未另行重算未提供算法的 aggregate identity）
- SNAPSHOT_MANIFEST_SHA256: `ad1f4790c0cd102e7f46669b649cbb5f6bbcef86668f22d304c570a13ddacc44`
- GLOSSARY_SHA256: `8274adcbf02829356d814a6bed6b77bf9e4508d850c0eed7efabd1fcbecbe54c`
- LANGUAGE_POLICY_SHA256: `42e7081387691e93dc3547f2fc3b3d40a945435b97403f23c22909fbe3b73ee8`
- INPUT_GATE: PASS（本地附件传输、完整 inventory、绑定及 scope 检查；currentness 采用维护者提供的 CURRENT_CHECK=PASS）
- DOCS_CHECK: PASS（Bundle 中全部 8 份 authority 文件实际读取、逐文件 hash/size 核实，并读取本轮适用条款）
- REMOTE_CALLS_USED: 0
- REPOSITORY_MUTATION: NONE
- LIFECYCLE_MUTATION: NONE
- MISSING: none（所需 Bundle 成员）

### Authority

- `AGENTS.md` — SHA-256 `0140701246cdc45a70dd367327ba7b3907b44303bf58ca0dda610065bd185993`; 26674 bytes.
- `docs/CHATGPT_LANGUAGE_GENERATION.md` — SHA-256 `89f558bd5f7313b4fc46d5b34917859012bbf0c1e41ad72894d24fefcbac9679`; 40310 bytes.
- `docs/GLOSSARY_REVIEW.md` — SHA-256 `9fef70eb17dc8ab49e793ddd49d7beb402f12b154b4edbc14581783702baa803`; 15143 bytes.
- `docs/LANGUAGE_DEFECT_EXHAUSTION.md` — SHA-256 `fdc1e955f847463f6ab661360aa3e50f193db74e3e6b95d323ce022e8f90d071`; 24112 bytes.
- `docs/SHARED_TRANSLATION_UNIT_LIFECYCLE.md` — SHA-256 `9f830d87337fe2226fdd1e10e49916720da06293acffcedd473dac6bababdd6e`; 17024 bytes.
- `docs/TRANSLATION_QUALITY_REVIEW.md` — SHA-256 `86788cb7275a0564868b74e0fd4d2d3cf19e017addeafbca4ab883e09df22884`; 57183 bytes.
- `docs/TRANSLATION_TASK_SPEC.md` — SHA-256 `06be71471d5f33264ef85c2634f74b7f88491c2193486f763808a6b71116f74e`; 56777 bytes.
- `docs/WORKFLOW_HANDOFF.md` — SHA-256 `32c6a06d02aa266a7f6f66e7259aa12b44d724081800d1f6f186fbede3edaeac`; 56803 bytes.

19/19 manifest inventory 文件（ZIP 共 20 个成员）逐项 size/SHA-256 匹配，成员名无重复且无未声明成员；完整 glossary、language policy、machine attention、Snapshot 与 quality-check context 已读取。120 项 carry-forward 只检查 inventory 身份和集合，不重新进行语言评级。当前 pending exact set 为 Index 1、37；两个 batch manifest、protected input、source、candidate、validation、attempt 和 Snapshot 对应身份一致。Validation status 均为 passed，不替代独立语言判断。

## 2. 完整逐 Unit 审核

### Index 1 — `welcome/1`

- Rating: **A**
- Batch: `chatgpt-zh-CN-096`; attempt: 1
- Source SHA-256: `1f581133d7fa40e6490418c6789a60a2f5e1de26c9c86d7eb6120cb58b145857`
- Candidate SHA-256: `5a16ea0699d966a81829e8bef039653e1326342766f93166199fcb00c9fd1573`
- Validation SHA-256: `8dfb09da4d9229d709a858018a35d4dc0f334533af347acf3c9560dbacf08434`
- Protected input SHA-256: `33cbc0e27afdd1478218f52f88d0a1ffbc68f442ef0333c26e2eb1f6a9fa649b`

原 finding F01 已关闭：第29行的 `.syntax-checkbox` 链接标签为“语法高亮”，与同句功能名及 Bundle glossary `syntax highlighting: 语法高亮` 一致。原 batch manifest 明确引用实际界面“语法高亮”；本次不另做实际 UI/browser 验证。完整 source/target 核查了标题、教程与模块导航、菜单/目录、上下页链接及快捷键、远程编译运行和输出、示例实验、格式化及最后翻页。A Tour of Go、Run、Format、Go programming language、tour、module 等按 glossary 处理，`Go`、`gofmt`、`PageUp`、`PageDown`、`Ctrl`、`Shift`、`Enter` 为技术身份，链接 action 和 `.play` 保持对应。标题中的“世界”由 source 原样提供且为中文，machine attention 不构成漏译。原 UI 控件名称同类问题在当前全文未发现其他残留；没有把语序与措辞选择提升为阻断。

**Finding**

无。

### Index 37 — `moretypes/1`

- Rating: **C**
- Batch: `chatgpt-zh-CN-097`; attempt: 1
- Source SHA-256: `7706eaf0d46acc79fdad3b7953e5571bf404551d71aaefafd8ba79f5761f9806`
- Candidate SHA-256: `2b2a34bbb16b9a4b201034c314df427a58702f7b8e97ed19c4afa9b2e39ef78f`
- Validation SHA-256: `80062cde9d23a67a981a0ed37e343f69ee66dcddb0937fc5dc4edd55dd2d80f0`
- Protected input SHA-256: `b6b916daff7c87dfb9553a2c0e739f4ce3004aa40023a62d15e19ad5a693e67c`

原 finding F02 已关闭：第22行“与 C 不同，Go 不支持指针算术运算。”准确限定 pointer arithmetic，不否定本页取地址或解引用，全文未见同类过度泛化残留。完整 source/target 核查了指针定义、内存地址、`*T`/`T`/`nil`、`&` 和 `*` 的含义、示例代码、解引用/间接引用及 `.play`。机器 attention 的 `C` 为语言专名，应保留。第17、18行却把原变量 `i` 写成 `ip`，两处均为当前技术身份错误。代码本身未改变；教学注释与代码对象矛盾，不应直接发布，故按 rubric 判 C（局部修订可解决，未达到 D 所要求的大幅修订程度）。当前 Bundle 不含上一轮 restored target，因此仅认定本轮新发现的独立类别，不推断错误首次引入时间。

**Finding**

Finding category: teaching-comment-code-identity（教学注释中的代码标识符错误及其技术语义偏差；本轮新发现的独立类别，不是原 pointer arithmetic finding 的 same-class residual）。
Observed instances: moretypes/1 当前完整 candidate 第17行 `fmt.Println(*p) // 通过指针 p 读取 ip` 对应 source `fmt.Println(*p) // read i through the pointer p`；第18行 `*p = 21         // 通过指针 p 设置 ip` 对应 source `*p = 21         // set i through the pointer p`。原例定义 `i := 42`、`p = &i`，两个注释描述通过指针 p 读写变量 i，而非不存在的标识符 ip。当前两处均将对象 i 错写为 ip，误导对解引用的理解。Protected input 对应的两个教学注释片段分别含 `read i through the pointer` 和 `set i through the pointer`，其后的 protected token 对应 source 中的 p；这不改变 source 对 i 与 p 的语义区分。
Revision scope: 当前 moretypes/1 Page 的 preformatted teaching comments 中上述同类代码身份错误；已完成全 Unit same-class scan，实际匹配仅这两处。要求两处均准确指向变量 i，保持指针 p 身份，并保持合法中文技术身份间隔及所有保护结构。不提供 replacement artifact。
Out of scope: 已关闭的“指针算术运算”、其他正文、Go 代码、缩进、comment delimiter、换行、protected tokens、.play 及其他 Unit。

## 3. 汇总与交付边界

- FULL_SCOPE: 122
- CARRY_FORWARD_A: 120（未重新 QC）
- REVIEWED: 2/2（exact stable indexes 1,37）
- A=1; B=0; C=1; D=0
- 原 Surface finding F01、F02 均在 Page candidate 范围关闭；不代表 Course SEO/UI/runtime 或整站 Surface 已通过。
- 非 A Unit: `moretypes/1`；1 个独立 finding category，2 个具体实例。
- A_ONLY_READY: NO
- RESULT: FAILED（语言质量未全 A；本次独立审核及交付已完成）
- JUDGMENTS_FILE: `zh-CN-tour-qc-012-judgments.json`
- JUDGMENTS_SHA256: `0a8e4eefd2ef529690e53d08e12dfecc348b8fd4172846fb98fdd1650728f842`
- JUDGMENTS_BYTES: 1577
- STOP_STATUS: return-to-coordinator

本轮未修改候选、未生成 replacement、未执行 record/finalize/promotion/publication。正式 current-check、evidence save/check、record 及后续精确 revision 由 Coordinator 和 Maintainer 按当前合同另行授权。Reviewer session 与模型档位由维护者在正式记录前核实。
