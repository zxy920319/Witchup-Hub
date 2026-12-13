# Engineering adoption matrix

仅为研究建议，不是正式批准的 Specification；所有新增实现仍走正常交付流程，研究不阻断 Calendar。

| ID | 主题 | 建议 | 理由 / 下一步 |
|---|---|---|---|
| R-LIFE-01 | 权威事务校验与原子副作用 | ADOPT | Witchup 已有 CAS、command receipt、outbox；优先核实生产路径，不重复构建 |
| R-LIFE-02 | 过期主体/权限竞态回归 | ADAPT | 以 session、epoch、snapshot、scope fencing 适配多 AI，而非复杂家庭角色 |
| R-LIFE-03 | 固定日期执行历史 | ADAPT | 保留既有 occurrence identity 和终态；验证并发完成与改期 |
| R-LIFE-04 | 通用软删除恢复、完成后重复 | DEFER | 根据实际产品需求另行设计 |
| R-LIFE-05 | 人类 Done 模型、ORM、角色层照搬 | REJECT | 不符合 evidence-driven orchestration |
| R-LIFE-06 | 提交后事件替代持久 outbox | REJECT | 不应削弱已存在的原子持久化能力 |

依据：[Task Lifecycle](../references/vikunja/task-lifecycle.md)。所有结论来自静态阅读；未执行测试或完成生产 wiring 审计。
