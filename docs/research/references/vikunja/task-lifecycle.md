# Vikunja — Task Lifecycle

日期：2026-12-13。状态：静态源码和测试审阅，未执行测试；采用决策均为建议。

## 1. Problem
多 AI 协作中的任务不是一个简单的 Done 标志。任务状态、执行所有权、证据和外部事件须一致；家庭日程则必须支持低摩擦共享和单次执行。研究目标是学习事务与状态转换模式，而非迁移 Vikunja 的人类协作产品模型。

## 2. Source evidence
固定版本：[Vikunja 7f6bf00](https://github.com/go-vikunja/vikunja/tree/7f6bf00e41c39ffd7b4f4404a4c35ec196e57956)，[Witchup ec4f63f](https://github.com/zxy920319/witchup/tree/ec4f63f64345fe033d5b79f7f01c39487a7748c4)。不同于最初记录的 67b981e / 663788c；未做全量差异审计。main 上未发现 docs/research/，已列出的分支没有现成研究分支。

- V1 [Vikunja v2 HTTP entry](https://github.com/go-vikunja/vikunja/blob/7f6bf00e41c39ffd7b4f4404a4c35ec196e57956/pkg/routes/api/v2/tasks.go#L245-L312)
- V2 [事务 handler](https://github.com/go-vikunja/vikunja/blob/7f6bf00e41c39ffd7b4f4404a4c35ec196e57956/pkg/web/handler/core.go)
- V3 [锁顺序与权限复核](https://github.com/go-vikunja/vikunja/blob/7f6bf00e41c39ffd7b4f4404a4c35ec196e57956/pkg/models/tasks.go#L435-L496)
- V4 [创建](https://github.com/go-vikunja/vikunja/blob/7f6bf00e41c39ffd7b4f4404a4c35ec196e57956/pkg/models/tasks.go#L1181-L1295)
- V5 [更新字段](https://github.com/go-vikunja/vikunja/blob/7f6bf00e41c39ffd7b4f4404a4c35ec196e57956/pkg/models/tasks.go#L1435-L1555)、[状态副作用](https://github.com/go-vikunja/vikunja/blob/7f6bf00e41c39ffd7b4f4404a4c35ec196e57956/pkg/models/tasks.go#L1640-L1699)、[批量统一入口](https://github.com/go-vikunja/vikunja/blob/7f6bf00e41c39ffd7b4f4404a4c35ec196e57956/pkg/models/tasks.go#L1842-L1910)
- V6 [完成规则](https://github.com/go-vikunja/vikunja/blob/7f6bf00e41c39ffd7b4f4404a4c35ec196e57956/pkg/models/tasks.go#L2206-L2236)、[软删除](https://github.com/go-vikunja/vikunja/blob/7f6bf00e41c39ffd7b4f4404a4c35ec196e57956/pkg/models/tasks.go#L2348-L2410)
- V7 [更新测试](https://github.com/go-vikunja/vikunja/blob/7f6bf00e41c39ffd7b4f4404a4c35ec196e57956/pkg/models/tasks_test.go#L236-L370)、[子资源竞态回归](https://github.com/go-vikunja/vikunja/blob/7f6bf00e41c39ffd7b4f4404a4c35ec196e57956/pkg/models/task_write_race_test.go#L294-L316)
- W1 [Witchup Start](https://github.com/zxy920319/witchup/blob/ec4f63f64345fe033d5b79f7f01c39487a7748c4/internal/core/board/execution.go#L63-L110)、[Complete](https://github.com/zxy920319/witchup/blob/ec4f63f64345fe033d5b79f7f01c39487a7748c4/internal/core/board/results.go#L110-L181)
- W2 [持久化工作 SQL](https://github.com/zxy920319/witchup/blob/ec4f63f64345fe033d5b79f7f01c39487a7748c4/internal/adapters/postgres/work.sql#L20-L83)、[ExecuteOnce](https://github.com/zxy920319/witchup/blob/ec4f63f64345fe033d5b79f7f01c39487a7748c4/internal/adapters/postgres/commands.go#L84-L154)
- W3 [真实双连接测试及回滚](https://github.com/zxy920319/witchup/blob/ec4f63f64345fe033d5b79f7f01c39487a7748c4/internal/adapters/postgres/work_test.go#L17-L216)
- W4 [Calendar recurrence README](https://github.com/zxy920319/witchup/blob/ec4f63f64345fe033d5b79f7f01c39487a7748c4/internal/core/calendar/README.md)、[Calendar SQL](https://github.com/zxy920319/witchup/blob/ec4f63f64345fe033d5b79f7f01c39487a7748c4/internal/adapters/postgres/calendar.sql)、[Occurrence materialization](https://github.com/zxy920319/witchup/blob/ec4f63f64345fe033d5b79f7f01c39487a7748c4/internal/adapters/postgres/occurrences.go#L17-L93)、[Occurrence tests](https://github.com/zxy920319/witchup/blob/ec4f63f64345fe033d5b79f7f01c39487a7748c4/internal/adapters/postgres/occurrences_test.go)

## 3. Implementation — 源码事实

### 创建
v2 tasksCreate → handler.DoCreate → CanCreate → Task.Create → createTask/createTasks → createTasksInViews → commit → DispatchPending。URL project 优先于请求体；模型先锁视图、校验、分配索引及 UID，再插入任务、视图位置、负责人和提醒；事件登记在 commit 前，handler 成功 commit 后 dispatch。出错 rollback 并清理待发送事件。HTTP 层 addPositionsToTasks 在 DoCreate 返回后独立读 session；因此不能假设响应组装失败代表创建未提交。

### 更新
tasksUpdate → DoUpdate → CanUpdate → Task.Update → updateSingleTask → updateTasks → lockViewsAndTasksForWrite → updateSingleTaskInViews → commit → DispatchPending。批量入口去重 ID，先获取项目视图锁，任务 ID 排序后逐个锁；PostgreSQL/MySQL 使用 FOR UPDATE。锁定后忘掉 session memo，复核当前项目写权限和项目是否改变。字段集合非空时用数据库当前值补足未更新字段，明确允许更新的列；默认路径仍更新一组列，不能由此推出完整请求或 AutoPatch 的端到端无丢失更新保障。完成状态改变会调整 bucket、提醒和时间字段，重复任务重新进入待办。计算产生的日期或 checklist 副作用显式加入列集合，防止算了却没保存。

### 完成与删除
完成由 updateDone 比较前后 Done 状态触发；非重复任务保存完成时间，取消完成清除时间；重复模式更新同一任务的日期并重新打开，可能重置 checklist。它适合某些完成后再安排的待办，不能直接代表每个固定日期的独立家庭执行历史。
Delete 先锁并复核，构造用于事件的快照，移除 view position/bucket、停止计时、记录删除者并软删除；其余关联数据保留到清理流程。删除事件在软删除时登记，不是硬删除时重复登记。

### 测试证据
TestTask_Update 包含权限预检之后任务搬到不可写项目、可写项目的分支，断言实际 DB 状态；TestTaskChildWrites_TaskMovedToForbiddenProject 对子资源执行同一思路。该后者在同一 session 依次执行检查、改变项目、写入，不等同于真实两个数据库连接的并发压力测试。没有执行这些测试，也未审查事件 dispatcher 内部持久化、失败重投或恢复机制。

## 4. Trade-offs — 工程推断
- 事务统一入口 + 提交后事件发布可减少回滚后的幽灵通知；但提交后进程崩溃是否丢事件，需单独审查。不能把 DispatchOnCommit 等同持久 outbox。
- 确定性锁顺序减少死锁机会，不保证所有跨资源路径无死锁；粗粒度视图锁可能降低吞吐。
- 状态变更与派生字段在同一事务写入，可减轻状态不一致；集中于一个庞大模型函数也会增加耦合，Witchup 不宜照搬。
- 软删除便于恢复，但需定义历史、提醒、查询可见性与清理边界。
- 单任务重置降低记录数量，却不天然表达独立 occurrence 的缺席、完成者及历史；重复提交完成命令可能推进下一次，须专门验证，不宣称 Vikunja 已存在该漏洞。

## 5. Witchup gap — 已有能力比初期预想更强
W1：Start 检查 ticket 状态、参与者、context 和 workspace，绑定 assignment epoch；Complete 检查活跃执行、阻塞、验收和证据，对外部证据返回后复核版本，完成后停止 peer executions。不是通用 Done toggle。
W2：ClaimTicket 使用 expected row version、未认领及活跃 session 条件，StartExecution 原子创建执行；submitResult SQL 在活跃 session/assignment epoch 条件下写入结果与 done 状态。ExecuteOnce 以事务内请求锁和 payload digest 实现重放/冲突识别，同时写 command receipt 与 outbox。注意这些是已读组件的能力，不证明所有生产 API 都接线到它们，也不证明持久化路径覆盖 W1 所有领域验收。
W3：已有两条独立数据库连接争抢同一 ticket（预期唯一 winner）、无效 snapshot FK 回滚、错误 session/重复结果拒绝，以及审计触发器回滚和并发 receipt 测试；不应重复造一套通用锁。
W4：已经实现自有有界 RRULE 子集及 DST 政策、series lock、确定性 occurrence ID、数据库冲突处理和 completed/skipped 终态。源码当前按 owner_id 过滤；是否已经支持家庭平等共享要沿 API 授权路径进一步验证。与固定日期家庭待办更匹配，不建议改用 Vikunja 原地重置；不要因早期 rrule-go 候选重新选型。
 
## 6. Adoption decisions — 建议而非批准
ADOPT：保留事务内权威校验、状态副作用及审计原子写入，推广现有 ExecuteOnce/outbox（先验证实际 wiring）。
ADAPT：针对 AI 采用 session + epoch + version + snapshot fencing；把权限改变测试改为 session 结束、重分配、过期证据以及跨 workspace 隔离。家庭仍不区分角色，但权限 scope 与身份验证不能省略。
ADAPT：复用现有 occurrence 终态及稳定身份，验证同一 occurrence 多人提交不会写入下一次；完成后重复仅在明确需求时引入。
DEFER：软删除/恢复的新增通用能力与完成后周期策略，直至明确产品需求。
REJECT：用单一 Done 布尔值取代执行、验收和证据；复制 Vikunja ORM、视图锁或多人角色层；用 commit 后 dispatch 替代已有 outbox。

## 7. Verification / 建议验收（尚未运行）
1. 两个 PostgreSQL 连接同一 expected version 争抢：一个成功、另一冲突；只有一条有效 claim 审计。W3 已有此类测试。
2. 完成命令与 EndSession/重新分配竞争：只允许线性化结果，旧 epoch 不得产生新结果或覆盖状态；核对已有 shutdown race 后补未覆盖的完成路径。
3. 同一命令 key + 同 payload 重放原结果；同 key 不同 payload 冲突；事务失败不留状态、receipt 或 outbox。确认 HTTP 到 ExecuteOnce 的实际调用关系再决定是否增加测试。
4. 外部验收证据读取过程中更换 snapshot 或 epoch：不得使用过期证据完成任务；验证生产持久化路径与 domain 一致。
5. 同一 occurrence 两个完成请求仅一个状态转换；重放不会改变下一次 occurrence；与 reschedule/withdraw 竞争不得破坏完成历史；两个成员能够在授权家庭范围内操作同一 occurrence，不能访问别的 scope。
6. 事件发送前/后模拟重启：检查 outbox 重投、去重与外部副作用；不假设 HA exactly-once。
7. 使用项目已有 PostgreSQL integration suite；Go race detector 仅补充进程内数据竞争检查，不能代替 DB 并发测试。运行命令及环境待后续确认。

## 8. License / 边界
Vikunja [LICENSE](https://github.com/go-vikunja/vikunja/blob/7f6bf00e41c39ffd7b4f4404a4c35ec196e57956/LICENSE) 为 GNU AGPL v3，已读文件头允许 v3 或后续版本。这里只记录设计行为、文件及符号链接，未复制源码；独立编写测试及实现，涉及源码复用另行进行许可证审查。未改变 main、正式 spec、ticket、业务代码，也不阻断 Calendar 开发。

下一主题：Recurrence，深入对比默认/按月/从完成日计算与 Witchup 已有 civil date、DST、occurrence、schedule segment 语义及边界测试。
