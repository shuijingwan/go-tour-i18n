# zh-CN site-v2-shell qc-007 Homepage 独立 re-QC

2026-12-22 · Independent Reviewer · `translation-quality/v1`

**完成 1/1 个 Homepage Page 的独立复审。A 1、B 0、C 0、D 0。前序两处 finding 均已关闭，同类残留及新 findings 均为 0。**

## 审核身份与冻结输入

| 项目 | 核实结果 |
| --- | --- |
| Project / locale / package | `shuijingwan/go-tour-i18n` / `zh-CN` / `site-v2-shell` |
| Task | `independent-re-qc` |
| Reviewer session | `chatgpt-work-zh-CN-extra-high-full-rereview-20261221-001` |
| 模型与推理级别 | GPT-6.2 · Extra High，沿用维护者已核对的本 Work 审核会话选择器配置。 |
| 当前 Snapshot | `site-v2-shell-qc-007` |
| 当前 Snapshot manifest SHA-256 | `c9e2a9a65fac5fec227b62e5c95d15d05606980fd1733b4e5a4803deb76dcb39` |
| 前序 Snapshot | `site-v2-shell-qc-006` |
| 前序 Snapshot manifest SHA-256 | `f28d0ad0a42f03043128a796d8cc7fc43dfde0c8a67ef6e0a39c1740a5faa1a9` |
| 前序 judgments SHA-256 | `fbfd2cb6474171089ec83f2d92b70df76844088427748542ad390ede341f3397` |
| 前序审核证据 SHA-256 | `28d8623d4ce6022accf2827ddf202083bf4ddd7a0d5085ab0b3aa23d9fc6b3a5` |
| Reviewer Bundle | `zh-CN-site-v2-shell-qc-007-extra-high-page-reviewer.zip` |
| Bundle bytes | 394,594 |
| Bundle SHA-256 | `b2d860dd878b0d87bb57c4ec07dc71d4cdde37f16aabdde7a4e16b77ec723dc7` |
| Input identity SHA-256 | `e4d00c638c1348b87aa40f62e2726aedcc647912ecbef579380f3e0637e0584b` |
| Glossary SHA-256 | `8274adcbf02829356d814a6bed6b77bf9e4508d850c0eed7efabd1fcbecbe54c` |
| 工作集 | 稳定索引 1，1 个待审 Page，0 carry-forward |
| 机器验证 | 冻结 Bundle 中 1/1 passed |
| Judgments | `20261222-zh-CN-site-v2-shell-qc-007-page-judgments.json` |
| Judgments bytes | 113 |
| Judgments SHA-256 | `957759a307d5f4a1510642e65a31d3840b0611741d26ed90ad417443816be861` |

读取 ZIP 全部 17 个成员，核对 CRC、UTF-8 和清单列出的 16 个成员的大小与 SHA-256。当前工作集与 Snapshot delta 精确匹配。修订批次保存的前序 B 和两处 finding 与 qc-006 judgments 逐字一致，原文及保护输入身份与前序相同，当前候选与验证记录已按此次修订绑定。

## 逐页判断

| 索引 | 来源路径 | Unit ID | 前序 → 本轮 |
| ---: | --- | --- | :-: |
| 1 | `_content/index.md` | `f4365d05fcff295676c0964f81058e6485bb0361f8440cbf243220a6acc1e97d` | B → A |

| 身份绑定 | 核实结果 |
| --- | --- |
| 修订批次和 attempt | `codex-zh-CN-109` · 1 |
| 原文 SHA-256 | `7765e289fc5abccf8b786fa408c9d60078e2c27168e66778d060590e3c6ba986` |
| 前序候选 SHA-256 | `354119aa0bead4addc65cebe64c656b3305f915d4f38ca799a1bb88f5b7b8ded` |
| 当前候选 SHA-256 | `467e39c3fd2400ca27c083e805e076a9e9f39324f355b9b997b34322015715e6` |
| 当前验证 SHA-256 | `73cc60d2397d35adfd242c73902cde8c8578427532c73afc0bbd172294965fe7` |
| 保护输入 SHA-256 | `730e4e0e65c7955bd14778719cdb6cdc94837a91946b0497f4e0d18c6fdc25d1` |

| 前序 finding | 关闭证据 |
| --- | --- |
| 首屏生态系统的并列范围 | **已关闭。** 第 36 行「由合作伙伴、社区和工具共同构成的庞大生态系统」明确三者共同构成一个生态系统，并保留原文对规模的描述。全页同类核对未见残留。 |
| 演练场旁特定教程入口的指向 | **已关闭。** 第 193 行的可见链接文字为「Go 语言之旅」，title 为「在浏览器中体验 Go 语言之旅」，均对应原有 `/tour/` 目标。全页该入口唯一，与 `/learn/` 入门入口可区分。 |

完整对照当前英文原文和 336 行候选，复核标题与摘要、首屏主张、平台下载及模块验证、案例与证言、演练场操作与示例、用例和学习资源入口。修订差异限第 36、193 行。45 个模板表达式、非语言 HTML 标签及属性和示例的可执行 Go 代码均与原文一致。10 条源文重叠提示在上下文中均属品牌、技术名称、平台名或快捷键。未发现需新增的 Page finding。

## 审核合同与停止点

在本 Bundle 核对逐 Unit judgments 和 successor re-QC 合同。以下冻结文件及术语表、语言策略与 qc-006 已读版本逐字节一致。

- `AGENTS.md`
- `docs/CHATGPT_LANGUAGE_GENERATION.md`
- `docs/GLOSSARY_REVIEW.md`
- `docs/LANGUAGE_DEFECT_EXHAUSTION.md`
- `docs/SHARED_TRANSLATION_UNIT_LIFECYCLE.md`
- `docs/TRANSLATION_QUALITY_REVIEW.md`
- `docs/TRANSLATION_TASK_SPEC.md`
- `docs/WORKFLOW_HANDOFF.md`

候选译文未修改，正式 review-record 未执行。实时仓库 CURRENT 由正式记录入口核验。

`STOP=before-review-record`
