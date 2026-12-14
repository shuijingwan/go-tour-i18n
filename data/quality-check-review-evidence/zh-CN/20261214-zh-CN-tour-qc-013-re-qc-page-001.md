# zh-CN Tour qc-013 独立 re-QC 审核证据

## 1. 本轮 identity block

```text
PROJECT=shuijingwan/go-tour-i18n
ROLE=Independent Reviewer
LOCALE=zh-CN
CONTENT_PACKAGE=tour-v1
TASK=independent-re-qc
SNAPSHOT_ID=qc-013
PREVIOUS_SNAPSHOT_ID=qc-012
REVIEWER_SESSION=chatgpt-zh-CN-reviewer
FORMAL_PROVENANCE=gpt-6.2-sol-high
BUNDLE_SHA256=ab84775a5fbced641959b1cbc95de1765817ceac8a5e862e1ed0e69f65d5b47d
BUNDLE_BYTES=446319
INPUT_IDENTITY_SHA256=ae0073c8fa291a9f75f55ac374736ccb01670b951af11aa3a832ccfd40cf35da
SNAPSHOT_MANIFEST_SHA256=6ad07b6451780f4c5ebe74ce1cac2ba1d92a89ca3d60661e0e3bec921db716cb
GLOSSARY_SHA256=8274adcbf02829356d814a6bed6b77bf9e4508d850c0eed7efabd1fcbecbe54c
LANGUAGE_POLICY_SHA256=42e7081387691e93dc3547f2fc3b3d40a945435b97403f23c22909fbe3b73ee8
RUBRIC=translation-quality/v1
TOTAL_UNIT_COUNT=122
CARRY_FORWARD_COUNT=121
QC_REQUIRED_COUNT=1
INDEX=37
UNIT_ID=moretypes/1
UNIT_KIND=page
SELECTED_BATCH_ID=chatgpt-zh-CN-098
ATTEMPT=1
SOURCE_SHA256=7706eaf0d46acc79fdad3b7953e5571bf404551d71aaefafd8ba79f5761f9806
CANDIDATE_SHA256=1b26c458409323a300953c92686561932980f03cc53d17abf4882079c67ab928
VALIDATION_SHA256=a363b9fc87ec6518e8cb1d37551bcc7f4f82c93c0888a887574bab3b21b20358
PROTECTED_INPUT_SHA256=b6b916daff7c87dfb9553a2c0e739f4ce3004aa40023a62d15e19ad5a693e67c
```

正式 provenance 与 Reviewer session 采用维护者本轮提供的身份，延续独立审核角色。当前模型家族为 GPT-6.2；会话不能独立读取模型选择器的 Sol/High 档位，不声明已独立实测该档位。

## 2. Mandatory Preflight / Input Gate

- INPUT_GATE=PASS（本地附件传输、精确范围及输入绑定）。
- CURRENT_CHECK=PASS（维护者交接；未重新调用仓库 checker）。
- DOCS_CHECK=PASS；MISSING=none（必要 Bundle 成员）。
- ZIP CRC 检查无错误；17 个成员（manifest 自身 + 16 个声明文件），无重复或额外成员；16/16 原始字节大小及 SHA-256 匹配。
- Input identity 与 manifest 声明、维护者交接完全一致；Bundle 未提供该 aggregate identity 重算算法，未声称独立重算。
- 完整 Snapshot 122 项（103 Page、19 Example）；121 项 carry-forward A 的 index/Unit ID/kind/selected batch 与 Snapshot 一致，未重新评级；pending exact set 仅 Index 37 moretypes/1。
- 完整 source/current target 直接从 quality-check.json 解码后重算 UTF-8 SHA-256；与 Snapshot、batch、validation 和本轮指定值一致。Protected input 原始字节 SHA-256 匹配，20 个 token 与 batch manifest 数量一致。
- validation status=passed；schema v2，attempt=1，与 batch、locale、Unit ID、source 和 candidate identity 对应。仅作为机器证据，不作为语言 A 的依据。
- 已读取完整 glossary、locale policy、machine attention（3 项），并核对 glossary/policy 引用哈希。

### DOCS_READ

8 份 authority 原始字节均已读取、解码并核验 hash/size；本轮适用的独立审核、评级、teaching comment、同类缺陷穷尽和 evidence 交付条款已检查。

- `AGENTS.md` — SHA-256 `0140701246cdc45a70dd367327ba7b3907b44303bf58ca0dda610065bd185993`；26674 bytes。
- `docs/CHATGPT_LANGUAGE_GENERATION.md` — SHA-256 `89f558bd5f7313b4fc46d5b34917859012bbf0c1e41ad72894d24fefcbac9679`；40310 bytes。
- `docs/GLOSSARY_REVIEW.md` — SHA-256 `9fef70eb17dc8ab49e793ddd49d7beb402f12b154b4edbc14581783702baa803`；15143 bytes。
- `docs/LANGUAGE_DEFECT_EXHAUSTION.md` — SHA-256 `fdc1e955f847463f6ab661360aa3e50f193db74e3e6b95d323ce022e8f90d071`；24112 bytes。
- `docs/SHARED_TRANSLATION_UNIT_LIFECYCLE.md` — SHA-256 `9f830d87337fe2226fdd1e10e49916720da06293acffcedd473dac6bababdd6e`；17024 bytes。
- `docs/TRANSLATION_QUALITY_REVIEW.md` — SHA-256 `86788cb7275a0564868b74e0fd4d2d3cf19e017addeafbca4ab883e09df22884`；57183 bytes。
- `docs/TRANSLATION_TASK_SPEC.md` — SHA-256 `06be71471d5f33264ef85c2634f74b7f88491c2193486f763808a6b71116f74e`；56777 bytes。
- `docs/WORKFLOW_HANDOFF.md` — SHA-256 `32c6a06d02aa266a7f6f66e7259aa12b44d724081800d1f6f186fbede3edaeac`；56803 bytes。

## 3. 完整独立 Unit 审核

### Index 37 — moretypes/1

- Route: `/moretypes/1`
- Candidate: `data/retranslation-runs/zh-CN/chatgpt-zh-CN-098/candidates/moretypes-1.article`
- Validation: `data/retranslation-runs/zh-CN/chatgpt-zh-CN-098/validation/moretypes-1.json`
- Source: `_content/tour/moretypes.article`，section 1。
- Rating: **A**
- Finding: 无（空字符串）。

### 完整 English source（原样，展示用）

```text
* Pointers

Go has pointers.
A pointer holds the memory address of a value.

The type `*T` is a pointer to a `T` value. Its zero value is `nil`.

	var p *int

The `&` operator generates a pointer to its operand.

	i := 42
	p = &i

The `*` operator denotes the pointer's underlying value.

	fmt.Println(*p) // read i through the pointer p
	*p = 21         // set i through the pointer p

This is known as "dereferencing" or "indirecting".

Unlike C, Go has no pointer arithmetic.

.play moretypes/pointers.go
```

### 完整 current target（原样，展示用）

```text
* 指针

Go 支持指针。
指针保存一个值的内存地址。

`*T` 类型表示指向 `T` 类型值的指针。其零值为 `nil`。

	var p *int

`&` 运算符生成指向其操作数的指针。

	i := 42
	p = &i

`*` 运算符表示指针所指向的值。

	fmt.Println(*p) // 读取 i，使用指针 p
	*p = 21         // 设置 i，使用指针 p

这称为“解引用”或“间接引用”。

与 C 不同，Go 不支持指针算术运算。

.play moretypes/pointers.go
```

上述代码块用于审核证据展示，文件原始字节身份以第 1 节的完整 SHA-256 为准。

### 全页逐段审核

| Source 范围 | 当前 target 核验与结论 |
|---|---|
| 第 1、3–4 行：Pointers；指针及其保存的内存地址 | “指针”“Go 支持指针”“指针保存一个值的内存地址”完整对应原意，术语和教程语气恰当。 |
| 第 6–8 行：`*T`、`T`、zero value、`nil`、`var p *int` | 指针类型、所指类型、零值与代码声明正确；glossary preferred 的“零值”已采用；inline code 原样。 |
| 第 10–13 行：`&` operator、operand、`i := 42`、`p = &i` | “生成指向其操作数的指针”准确传达取地址，代码及绑定关系不变。 |
| 第 15、17–18 行：`*` operator；两处教学注释 | “指针所指向的值”准确；两行注释分别正确区分读写对象 i 与指针 p，见 closure。 |
| 第 20 行：dereferencing / indirecting | “解引用”或“间接引用”保留两个等价术语，无语义缺失。 |
| 第 22 行：Unlike C, Go has no pointer arithmetic | “与 C 不同，Go 不支持指针算术运算。”准确限定算术操作，原 Surface finding 保持关闭。 |
| 第 24 行：`.play moretypes/pointers.go` | 引用及文件名原样，未改动。 |

Go 代码（移除 teaching comment body 后比较）、inline code 和 `.play` 的精确内容均保持对应。当前所有实际教学注释的自然语言已本地化；不存在漏译的普通英文词。技术身份与汉字的间隔、中文句末标点、引号、禁止的 clause punctuation、glossary mandatory/preferred/forbidden/keep 均按本页适用范围检查；未发现真实违反。

### qc-012 C finding closure：teaching-comment-code-identity

本轮 batch manifest 明确绑定 previous_snapshot_id=qc-012、previous_rating=C、revision_feedback_source=quality_check，完整 previous_finding 指出第 17/18 行变量 i 被误写为 ip。当前完整 source/target 对照如下：

| 位置 | Source comment | Current target comment | 结果 |
|---|---|---|---|
| 第 17 行 / `present/3/comment/1/text` | `read i through the pointer p` | `读取 i，使用指针 p` | CLOSED：通过 p 读取 i。 |
| 第 18 行 / `present/3/comment/2/text` | `set i through the pointer p` | `设置 i，使用指针 p` | CLOSED：通过 p 设置 i。 |

当前例中 `i := 42`、`p = &i` 明确了对象和指针的身份；两个注释均完整保留读写动作及变量/指针身份，未产生其他对象或改变技术含义。两个注释的表达次序是可接受的中文教学表达，不构成需要修订的问题。完整 current Unit 内只有这两个 teaching comment；逐处检查对应 source 标识符 i、p、语义角色、ASCII 标识符边界及中文技术身份间隔，原错误 ip 独立标识符扫描为 0，未发现同类残留。

PREVIOUS_C_FINDING_CLOSED=2/2；SAME_CLASS_RESIDUAL_COUNT=0。

### 原 pointer arithmetic Surface finding closure

第 22 行与本轮 source 对照，“指针算术运算”准确限制不支持的操作类别，不否定取地址或解引用；完整 Unit 其他指针操作说明无同类过度泛化。该 Page 内原 Surface finding 仍关闭，不代表其他 Surface 或 Course SEO 资产已通过。

### Machine attention 逐项判断

| Locator | Bounded context | 独立判断 |
|---|---|---|
| `present/3/comment/1/text` | `i` | 非缺陷：变量 i 是该 source 教学注释实际引用的代码身份，且与当前示例定义相符。 |
| `present/3/comment/2/text` | `i` | 非缺陷：变量 i 是该 source 教学注释实际引用的代码身份，且与当前示例定义相符。 |
| `section/1/element/9/html/paragraph/1` | `C` | 非缺陷：C 是原文与 Go 对比的编程语言名称，保留正确。 |

3/3 已作判断；不把 review-candidate 作为 finding 或自动评级。完整当前 Unit 已独立复审，不仅检查原修改位置。

## 4. 评级和正式结果

依据 translation-quality/v1：语义完整，技术准确，术语正确，表达达到发布质量，不需要修订，评级 A。无 B/C/D finding。

```text
REVIEWED_COUNT=1
EXACT_INDEXES=37
CARRY_FORWARD_COUNT=121
A=1
B=0
C=0
D=0
FINDING_COUNT=0
PREVIOUS_C_FINDING_CLOSED=2/2
SAME_CLASS_RESIDUAL_COUNT=0
RESULT=PASS
REMOTE_CALLS_USED=0
CODEX_USAGE=0
REPOSITORY_MUTATION=NONE
LIFECYCLE_MUTATION=NONE
STOP=before-review-record
```

## 5. 交付边界

本 Markdown 是独立 Reviewer evidence，不是 QC receipt。当前 authority 对 QC Markdown 规定原始字节格式与保存边界，并未规定专用 JSON identity-block wire schema；第 1 节明确记录身份，不自创 machine gate。机器可消费结果另见同一 ZIP 内 `zh-CN-tour-qc-013-judgments.json`，使用正式 judgments-file 数组格式。未执行仓库 reviewer-bundle-check、review-evidence save/check、quality-check record、finalization、promotion 或 publication。维护者记录前须遵守现行 current-check 与 evidence save/check 合同。
