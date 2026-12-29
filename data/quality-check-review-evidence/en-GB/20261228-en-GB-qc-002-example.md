# en-GB Tour v1 Example 独立全量复审

## 审核身份和正式输入

| 字段 | 值 |
| --- | --- |
| PROJECT / LOCALE / CONTENT_PACKAGE | `shuijingwan/go-tour-i18n` / `en-GB` / `tour-v1` |
| ROLE / TASK | Independent Reviewer / `independent-full-rereview-example` |
| PROJECT_HEAD | `3f6532cc46317e1941ee88aa81ce8094ff42ee55`，维护者交接 |
| REVIEWER_SESSION | `chatgpt-work-en-GB-reviewer-20261228-001` |
| ACTUAL_MODEL / ACTUAL_EFFORT | GPT-6.2 Sol / Extra High (xhigh)，沿用会话持有人已经核实的配置 |
| SNAPSHOT_ID | `20261228-en-GB-qc-002` |
| SNAPSHOT_MANIFEST_SHA256 | `63a26f47087e3a87ac1bc43cab77a79989f1a82541b51c16080c7ad837b3d1ed` |
| BUNDLE | `en-GB-qc-002-example-reviewer.zip`，519,834 字节 |
| BUNDLE_SHA256 | `dd222df968d140dcca5c5435dfdedaf0dafef8e236328fdaa1b95735c6fac6da` |
| INPUT_IDENTITY_SHA256 | `7bf28872f84efa51ee684b7f755a6a8ab8870122fe7b4b6fb822aee54106f460` |
| GLOSSARY_SHA256 | `bd6ef61add6de5c6f56372d24eee09c0cf581c39a39ee353a8007dd87014393a` |
| CURRENT_CHECK | PASS，依据 Maintainer Local Terminal 的正式 `stage review-record` 输出及 JIT 交接 |
| Rubric | `translation-quality/v1` |
| FULL_SNAPSHOT_COUNT / CURRENT_RESULT_COUNT / PENDING_COUNT | 122 / 103 / 19 |
| Working set | Example，stable index 104–122，共 19 项 |
| PREVIOUS_SNAPSHOT_ID / CARRY_FORWARD_COUNT | 空 / 0 |
| REMOTE_CALLS_USED | 0 |

`INPUT_GATE=PASS`。核验了 ZIP 字节、SHA-256 和 CRC，manifest 与维护者交接的 input identity 一致，52 个 inventory 成员的大小和 SHA-256 均匹配。19 组完整 .go 源文件和 restore 后候选的实际哈希与 Snapshot 一致，逐项绑定验证记录、批次、attempt 及保护输入。Reviewer 会话独立于 en-GB Generation。

`DOCS_CHECK=PASS`。本轮 Bundle 内已核对以下适用条款。

| Authority | 核对内容 |
| --- | --- |
| `AGENTS.md` | 独立 Reviewer、模型配置、完整同 kind 工作集 |
| `docs/WORKFLOW_HANDOFF.md` | 上游原文与本地质量责任、JIT、正式输入和 evidence 格式 |
| `docs/TRANSLATION_QUALITY_REVIEW.md` | 逐项 fresh judgment、A/B/C/D、same-class scan、judgments 合同 |
| `docs/TRANSLATION_TASK_SPEC.md` | Example 只开放教学注释、完整 .go 候选、保护 token 与结构 |
| `docs/SHARED_TRANSLATION_UNIT_LIFECYCLE.md` | Page 和 Example 分组、独立审核与角色移交 |
| `docs/CHATGPT_LANGUAGE_GENERATION.md` | Reviewer 会话独立、审核与修订边界 |
| `docs/GLOSSARY_REVIEW.md` | 当前术语权威及来源归属 |
| `docs/LANGUAGE_DEFECT_EXHAUSTION.md` | locale policy、机器提示及人工判断 |

## 覆盖范围与结果

- 逐项读取完整源码、当前候选、保护输入与验证证据，并对照每个 Example 的教学注释和代码行为。已审核 19 项，未审核 0 项。103 项 Page 仅作为 Snapshot 与 JIT 工作集状态核对。
- 19 份受保护输入合计 82 个 token，各文件的前缀及严格编号顺序均匹配批次和源身份。候选与源码对照结果为 18 份完全相同、1 份仅有一处教学注释措辞变化。Go 语法、包及导入、标识符、API、字符串、字面量、布局、注释分隔符和构建指令全部保留。受保护输入的 token 顺序由本轮逐项核验，raw response 的原工作流证明来自已绑定的正式验证。
- 已读取完整 glossary、locale policy 及机器提示，核对 7 个 Example 中的 9 条 `source-prose-overlap` 提示。每项都使用完整教学语境重新判断，所有无提示项也完成审核。
- 本轮结果为 A 19、B 0、C 0、D 0。正式本地 finding 为 0。上游反馈候选为 2 项。冻结材料中未发现需要暂停发布并交回裁决的严重风险。

## 逐 Example 评级

| Stable index | Unit ID | 评级 | 判断依据 |
| ---: | --- | --- | --- |
| 104 | `example:basics/numeric-constants.go` | A | Big 左移 100 位、Small 右移 99 位得到 2，三段注释与移位表达一致。zeroes 为自然英式写法，常量和类型转换示例完整。 |
| 105 | `example:basics/type-inference.go` | A | change me 直接指向初始化为 42 的 v。短声明、%T 格式串和换行原样保留，能按课程意图观察推断类型。 |
| 106 | `example:concurrency/channels.go` | A | 两处行尾注释正确分别指向发送 sum 与从 c 接收。切片分工、两个 goroutine 和两次接收的代码完整。 |
| 107 | `example:concurrency/exercise-equivalent-binary-trees.go` | A | Walk 向指定 channel 传树值，Same 比较两棵树的值。保留构建标记、导入以及待学生填写的函数骨架。 |
| 108 | `example:concurrency/exercise-web-crawler.go` | A | 注释和串行递归、深度边界及假数据相符。并行处理和避免重复抓取仍列为 TODO，未将它们写成现有行为。上游注释措辞另列。 |
| 109 | `example:concurrency/mutex-counter.go` | A | Inc、Value 及两处锁说明对应实际对 map 的互斥访问，goroutine 术语保持。固定等待的教学限定属于原示例。 |
| 110 | `example:flowcontrol/if-and-else.go` | A | can't use v here 指向 if/else 之外，符合 v 的作用域。math.Pow、else 分支中的 v 和输出字符串均保持。 |
| 111 | `example:generics/index.go` | A | 注释正确传达匹配索引、未找到为 -1、comparable 允许相等比较，以及 int 和 string 两个演示。 |
| 112 | `example:generics/list.go` | A | 单向链表描述与 next 指针及 val 类型一致，任意类型通过 List[T any] 参数化，两个注释行及布局保持。 |
| 113 | `example:methods/exercise-reader.go` | A | 保留 Add 的作业语气和 Read([]byte) (int, error) 的完整签名。MyReader、验证调用及待补方法的骨架保持。 |
| 114 | `example:methods/exercise-stringer.go` | A | TODO 正确将 String() string 方法关联到 IPAddr。地址字节、map 键和格式串保留。 |
| 115 | `example:methods/interfaces-are-satisfied-implicitly.go` | A | 注释说明 T 通过实现 M 隐式实现 I，和类型声明、接口赋值及调用完全对应。 |
| 116 | `example:methods/interfaces.go` | A | 三类赋值的注释保持区别。MyFloat 和 *Vertex 实现 Abser，值 Vertex 的赋值是带明确说明的故意类型错误。 |
| 117 | `example:moretypes/append.go` | A | 对 nil slice 的第一次 append、按需增长及一次追加多项的说明与三次调用及长度容量输出对应。 |
| 118 | `example:moretypes/exercise-fibonacci-closure.go` | A | 准确说明 fibonacci 返回一个返回 int 的函数。函数体空缺属于练习骨架，后续重复调用以观察结果的代码保持。 |
| 119 | `example:moretypes/pointers.go` | A | 七条注释与指向 i、读取和改写 i、切换到 j、通过解引用执行除法及两处观察结果相符。 |
| 120 | `example:moretypes/slice-len-cap.go` | A | 三段依次说明缩到零长度、延长和丢弃前两项，与切片表达式及每步长度容量输出一致。 |
| 121 | `example:moretypes/slices-of-slice.go` | A | noughts-and-crosses 是该游戏的自然英式名称。仅改变首条教学注释中的名称，棋盘、落子顺序、字符串和输出全部保持。 |
| 122 | `example:moretypes/struct-literals.go` | A | 四条行尾注释与 Vertex 及 *Vertex 的类型、具名字段省略后取零值、空字面量两个字段取零值的语义一致。 |

## 正式本地 findings

无。机器消费的 judgments 只包含本轮 19 个 Example 的 Unit ID 与评级。

## 上游反馈候选

以下定位使用对应冻结源 .go 文件的行号。两项均是普通上游反馈候选，当前候选保持了相同教学含义和程序行为。

| Unit ID | 位置 | 原文依据 | 问题及影响 |
| --- | --- | --- | --- |
| `example:concurrency/exercise-web-crawler.go` | `_content/tour/concurrency/exercise-web-crawler.go` 第 10、40 行 | `Fetch returns the body of URL`、`fakeFetcher is Fetcher that returns canned results.` | 两处上游教学注释需要补足通用英文的名词短语。Fetch 注释对实际响应正文和 URL 参数的关系也可说得更明确。代码行为与两项练习要求未受影响。 |
| `example:concurrency/mutex-counter.go` | `_content/tour/concurrency/mutex-counter.go` 第 35、39 行 | `for i := 0; i < 1000; i++`、`time.Sleep(time.Second)` | 固定等待没有同步 1,000 次 Inc 的完成，示例可能在部分调用尚未执行时读取计数。Value 的注释正确说明读取当前值。这里的反馈是演示可补充完成时机的限定，互斥访问本身成立。 |

独立审核完成，等待 Coordinator 接收本轮两份交付。
