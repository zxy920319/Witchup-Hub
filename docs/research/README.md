# Witchup Engineering Research

状态：独立研究知识库，非正式 Specification；不阻断 Calendar 交付。
研究原则：逐主题审阅固定版本源码及测试，区分事实、推断和建议；独立实现，不复制 AGPL 源码。研究分支 docs/engineering-research，不直接修改 main、不自动合并或改变正式工单。
 
## 进度

| 主题 | 状态 | 文档 |
|---|---|---|
| Task Lifecycle | 首轮静态研究完成，未运行测试 | [报告](references/vikunja/task-lifecycle.md) |
| Recurrence | 首轮静态研究完成，未运行测试 | [报告](references/vikunja/recurrence.md) |
| Reminder | 待研究 | — |
| Persistence / Concurrent Writes | 待深入研究 | — |
| Events / Testing | 待研究 | — |
| iCal / CalDAV | 待研究 | — |
| Lightweight Go libraries | 待研究 | — |
| Multi-user permissions | 后续参考 | — |

[采用建议矩阵](decisions/adoption-matrix.md)

## 目录约定

- references/vikunja/：参考源码、调用链、测试和局限。
- libraries/：独立依赖评估；首篇实际调研后建立。
- decisions/：ADOPT / ADAPT / DEFER / REJECT 建议，不是批准的架构变更。

## 版本基准

2026-12-12 初始记录：Witchup 663788caa891936d547f292da32f08892ba8828f；Vikunja 67b981efa42438dffca27fb01fd4b68ea2a1ad1d。
2026-12-13 首轮研究：Witchup ec4f63f64345fe033d5b79f7f01c39487a7748c4；Vikunja 7f6bf00e41c39ffd7b4f4404a4c35ec196e57956。两者 main 均已推进；没有进行完整提交差异审计。
 
Witchup 已出现 Calendar recurrence、occurrence 与持久化实现，因此旧技术候选不是当前实现事实。研究与功能交付并行；以每次读取的源码为准。

2026-12-14 第二轮研究：Witchup f9f0cbc4bdefa4c993e0a71bd4ebbac43c44b536；Vikunja 3928390332ebaf3ff37a90932f56c0f16142a543。Witchup 仓库已重命名为 zxy920319/Witchup-Hub（稳定 repository ID 1478474222），仍使用原研究分支。下一主题 Reminder；重点关注无 UI 读取时的重复提醒、补齐和去重。
