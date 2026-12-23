# zh-CN site-v2-shell qc-006 Homepage 独立全量语言复评

2026-12-22 · Independent Reviewer · `translation-quality/v1`

**完成唯一 Homepage Page 的独立全量复评。A 0、B 1、C 0、D 0。该页有 2 处局部语言问题。**

## 审核身份与冻结输入

| 项目 | 核实结果 |
| --- | --- |
| Project / locale / package | `shuijingwan/go-tour-i18n` / `zh-CN` / `site-v2-shell` |
| Task | `full-rereview-page` |
| Reviewer session | `chatgpt-work-zh-CN-extra-high-full-rereview-20261221-001` |
| 模型与推理级别 | GPT-6.2 · Extra High。沿用维护者已核对的本 Work 审核会话选择器配置。 |
| Snapshot | `site-v2-shell-qc-006` |
| Snapshot manifest SHA-256 | `f28d0ad0a42f03043128a796d8cc7fc43dfde0c8a67ef6e0a39c1740a5faa1a9` |
| 机器基线 | `site-v2-shell-qc-005` |
| 机器基线 manifest SHA-256 | `8f31be123b7ec580a51b2e5f3103dd8e78a458655d4fff107d952cf01f867071` |
| 工作集 | 1 个 Page，稳定索引 1，0 carry-forward |
| Reviewer Bundle | `zh-CN-site-v2-shell-qc-006-extra-high-page-reviewer.zip` |
| Bundle bytes | 390,412 |
| Bundle SHA-256 | `f2ad94c512a02de166279d4caa2be564f4c92912e4a96b1daa8b57d623185ebf` |
| Input identity SHA-256 | `16f7487dc3f41d2c2af7bcf1b1820f9782516ba132cb76833ba8a57f9897feec` |
| Glossary SHA-256 | `8274adcbf02829356d814a6bed6b77bf9e4508d850c0eed7efabd1fcbecbe54c` |
| Judgments | `20261222-zh-CN-site-v2-shell-qc-006-page-judgments.json` |
| Judgments bytes | 926 |
| Judgments SHA-256 | `fbfd2cb6474171089ec83f2d92b70df76844088427748542ad390ede341f3397` |

读取 ZIP 全部 17 个成员，核验 CRC 和 UTF-8，核对清单列出的 16 个成员的大小和 SHA-256。冻结范围内当前评级、有效评级及 carry 均为 0。包内 qc-005 finalization 和 current re-attestation 与当前 Unit 身份一致，基线仅用于机器资格核验。当前 1 份机器验证记录为 passed。

## Page 判断

| 索引 | 来源 | Unit ID | 评级 |
| ---: | --- | --- | :-: |
| 1 | `_content/index.md` | `f4365d05fcff295676c0964f81058e6485bb0361f8440cbf243220a6acc1e97d` | B |

| 身份绑定 | 核实结果 |
| --- | --- |
| 生成批次和 attempt | `chatgpt-zh-CN-059` · 1 |
| Source SHA-256 | `7765e289fc5abccf8b786fa408c9d60078e2c27168e66778d060590e3c6ba986` |
| Candidate SHA-256 | `354119aa0bead4addc65cebe64c656b3305f915d4f38ca799a1bb88f5b7b8ded` |
| Validation SHA-256 | `ecd94c2fea44eab09cfe55bc0b1a4154238e0ed36fdcc282ddf9df51089b256e` |
| Protected input SHA-256 | `730e4e0e65c7955bd14778719cdb6cdc94837a91946b0497f4e0d18c6fdc25d1` |

逐行对照完整英文原文和当前译文。核对页面标题、摘要、首屏文案、下载与模块验证说明、公司案例、证言署名、演练场样例与操作提示、用例入口和学习资源。45 个模板表达式、非语言 HTML 标签和属性以及演练场示例中的可执行 Go 代码均与原文一致。10 条机器提示均为上下文允许的品牌、技术名称、平台名或快捷键。

## Findings

1. 生态系统的并列范围。候选第 36 行「丰富的合作伙伴、社区和工具生态系统」易读成合作伙伴、社区和工具生态系统三项，其中生态系统只与工具相连。原文用一个生态系统统括合作伙伴、社区和工具。页内同类核对仅发现首屏第四条卖点的这一实例，修订限该条文字。
2. 特定教程入口的指向。候选第 193 行的链接文字「教程」与 title「在浏览器中体验 Go 教程」均泛指 Go 学习教程。当前链接实际指向 /tour/ 的 Go 语言之旅，Home 同时有 /learn/ 的一般入门和学习资源入口。应让该链接文字及 title 清楚指向这一特定资源。全页只有这一处 /tour/ 入口，修订限这两处可编辑文字，保持链接及属性身份。

两处问题影响 Homepage 的局部文案与导航辨识，按 `translation-quality/v1` 判为 B。定位使用冻结候选行号。当前证据覆盖 Homepage Page TU，模板引用的外部内容、运行时行为及 Integrated Surface 由各自阶段核验。

## 审核合同与停止点

复用与前次实际已读版本逐字节一致的冻结规范、术语表及语言策略。本轮核对了 Homepage 全范围与零语言继承、逐页 A/B/C/D 评级、同类问题范围及 judgments-file 传输合同。

- `AGENTS.md`
- `docs/CHATGPT_LANGUAGE_GENERATION.md`
- `docs/GLOSSARY_REVIEW.md`
- `docs/LANGUAGE_DEFECT_EXHAUSTION.md`
- `docs/SHARED_TRANSLATION_UNIT_LIFECYCLE.md`
- `docs/TRANSLATION_QUALITY_REVIEW.md`
- `docs/TRANSLATION_TASK_SPEC.md`
- `docs/WORKFLOW_HANDOFF.md`

候选译文未修改，正式 review-record 未执行。实时仓库 CURRENT 留待正式记录入口核验。

`STOP=before-review-record`
