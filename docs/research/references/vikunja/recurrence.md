# Recurrence Engine — Vikunja vs Witchup (Day 02)

日期：2026-12-14；状态：静态源码与测试审阅，尚未执行测试；研究不阻断 Calendar 交付。本报告不修改正式 Spec/Tickets。

## 1. 证据和版本

- Vikunja main: [3928390332ebaf3ff37a90932f56c0f16142a543](https://github.com/go-vikunja/vikunja/tree/3928390332ebaf3ff37a90932f56c0f16142a543)，上一轮 7f6bf00e41c39ffd7b4f4404a4c35ec196e57956。
- Witchup main: [f9f0cbc4bdefa4c993e0a71bd4ebbac43c44b536](https://github.com/zxy920319/Witchup-Hub/tree/f9f0cbc4bdefa4c993e0a71bd4ebbac43c44b536)，上一轮 ec4f63f64345fe033d5b79f7f01c39487a7748c4。原 zxy920319/witchup API 返回重定向，按稳定 repository ID 1478474222 查询得到当前名称 Witchup-Hub；研究分支和既有 README、adoption matrix 可读取。未审计两轮之间所有差异。
- [Vikunja LICENSE](https://github.com/go-vikunja/vikunja/blob/3928390332ebaf3ff37a90932f56c0f16142a543/LICENSE)：AGPLv3；[Witchup LICENSE](https://github.com/zxy920319/Witchup-Hub/blob/f9f0cbc4bdefa4c993e0a71bd4ebbac43c44b536/LICENSE)：MIT。仅独立概括模式与提出测试，不复制 AGPL 实现；如未来复用代码须单独审查许可。

## 2. Vikunja：完成触发重新调度

证据：[Task fields and limits](https://github.com/go-vikunja/vikunja/blob/3928390332ebaf3ff37a90932f56c0f16142a543/pkg/models/tasks.go#L49-L75)、[Update path](https://github.com/go-vikunja/vikunja/blob/3928390332ebaf3ff37a90932f56c0f16142a543/pkg/models/tasks.go#L1650-L1697)、[arithmetic and modes](https://github.com/go-vikunja/vikunja/blob/3928390332ebaf3ff37a90932f56c0f16142a543/pkg/models/tasks.go#L2002-L2172)、[updateDone](https://github.com/go-vikunja/vikunja/blob/3928390332ebaf3ff37a90932f56c0f16142a543/pkg/models/tasks.go#L2192-L2234)。

事实：Task Update 在原任务为未完成且新请求要求完成时，调用 updateDone；从旧任务读取 RepeatMode/RepeatAfter，根据模式更新日期及提醒，重复任务重新变为未完成、更新 DoneAt，并重置描述中的 checklist。局部更新字段列表会补入重复逻辑改写的 due/start/end/description，随后持久化提醒。不是创建独立的下一条 occurrence；不能据此推断系统完全没有其他历史记录。

| 模式 | 当前代码行为 | 取舍 |
|---|---|---|
| 默认 | 对旧 due/start/end 与各提醒分别按固定秒间隔推进，至少一次且推进至 now 之后 | 紧凑；漏期被跨过；固定秒数不等于本地每天同一时刻；独立推进字段可能改变相对间隔 |
| Monthly | 各自推进一个月，目标月没有该日则截到月末；start/end 同时存在时保留时长 | 1 月 31 日→2 月 28 日→3 月 28 日（静态推导）；不会自动连续追赶多个漏月 |
| FromCurrentDate | 基于同一次 now，加间隔；有 due 时 start/end 相对 due 平移；最早提醒另以 now+间隔为基准，其他提醒相对它平移 | 适合完成后维护；若旧提醒早于 due，新 earliest reminder 不再保持旧的提前量（绝对提醒路径推导，另有 relative reminder 处理，不作整体 bug 结论） |

特别值得学习：默认模式的历史追赶由原逐次循环改为常数时间算术，含 duration 饱和/乘法溢出保护；输入 repeat_after 上限 10×365 天。测试 [cap and ancient due date](https://github.com/go-vikunja/vikunja/blob/3928390332ebaf3ff37a90932f56c0f16142a543/pkg/models/tasks_test.go#L1467-L1552)、[arithmetic boundaries](https://github.com/go-vikunja/vikunja/blob/3928390332ebaf3ff37a90932f56c0f16142a543/pkg/models/tasks_test.go#L1554-L1636) 覆盖极老日期、极小间隔、零/负间隔、精确边界和溢出；测试源码存在，不代表本次实测通过。推断：重复完成请求若不绑定 occurrence 或幂等键，理论上可能再次推进刚重开的任务；尚未核查全部入口的幂等保护，不认定 Vikunja 有此缺陷。

## 3. Witchup：固定日历规则 + 持久化执行实例

[Core README](https://github.com/zxy920319/Witchup-Hub/blob/f9f0cbc4bdefa4c993e0a71bd4ebbac43c44b536/internal/core/calendar/README.md)、[rule parser](https://github.com/zxy920319/Witchup-Hub/blob/f9f0cbc4bdefa4c993e0a71bd4ebbac43c44b536/internal/core/calendar/rule.go#L22-L93)、[rule matching](https://github.com/zxy920319/Witchup-Hub/blob/f9f0cbc4bdefa4c993e0a71bd4ebbac43c44b536/internal/core/calendar/rule.go#L138-L154)、[Expand and timezone](https://github.com/zxy920319/Witchup-Hub/blob/f9f0cbc4bdefa4c993e0a71bd4ebbac43c44b536/internal/core/calendar/expand.go#L15-L116)。

事实：纯计算 Entry.Expand 使用原始 civil date 与时区，支持 DAILY/WEEKLY/MONTHLY、INTERVAL、COUNT、UNTIL、BYDAY（含月内 ordinal），未知规则拒绝，窗口 1–366 天（默认 30），有 COUNT 的历史跨度限制 36600 天，无 COUNT 直接跳到请求窗口而不丢失规则相位；输入最大 1024 字节。没有匹配日期时跳过且不消耗 COUNT。DST gap 向前移动实际偏移量、fold 选第一个 instant；后续回到原始墙钟时间。全天记录仅日期，UTC 零值。该规则子集不是完整 RFC 5545，尤其 gap 行为应在协议研究单独验证。

调用链：
1. [AddEntry/ChangeEntry](https://github.com/zxy920319/Witchup-Hub/blob/f9f0cbc4bdefa4c993e0a71bd4ebbac43c44b536/internal/adapters/postgres/calendar.go#L19-L51) 验证并保存 series。
2. [Calendar GET](https://github.com/zxy920319/Witchup-Hub/blob/f9f0cbc4bdefa4c993e0a71bd4ebbac43c44b536/cmd/core/calendar.go#L232-L281) → [scopedList](https://github.com/zxy920319/Witchup-Hub/blob/f9f0cbc4bdefa4c993e0a71bd4ebbac43c44b536/cmd/core/calendar.go#L89-L149) → [SeriesScope.Agenda](https://github.com/zxy920319/Witchup-Hub/blob/f9f0cbc4bdefa4c993e0a71bd4ebbac43c44b536/internal/adapters/postgres/occurrences.go#L21-L90)：事务内锁 series，依时间段选择规则，计算 slots、按原始日期生成确定性 UUID，再按有效日程查询。
3. [EnsureSlot](https://github.com/zxy920319/Witchup-Hub/blob/f9f0cbc4bdefa4c993e0a71bd4ebbac43c44b536/internal/adapters/postgres/calendar.sql#L51-L86) 唯一键为 workspace/owner/series/recurrence_key，冲突时仅恢复 withdrawn 的行；已完成、已跳过及已移动行不被普通生成覆盖。
4. [Complete/skip](https://github.com/zxy920319/Witchup-Hub/blob/f9f0cbc4bdefa4c993e0a71bd4ebbac43c44b536/cmd/core/calendar.go#L308-L370) → [SetOccurrenceStatus](https://github.com/zxy920319/Witchup-Hub/blob/f9f0cbc4bdefa4c993e0a71bd4ebbac43c44b536/internal/adapters/postgres/calendar.sql#L36-L40)：限定 pending、未撤回、精确 row version；重复提交同一旧版本不推进到下一实例，API 返回 409，而非重复成功的幂等回执。
5. [Reschedule](https://github.com/zxy920319/Witchup-Hub/blob/f9f0cbc4bdefa4c993e0a71bd4ebbac43c44b536/internal/adapters/postgres/occurrences.go#L92-L153) 锁 series，检查 series 与 slot version；仅改本次保留原始 key；未来规则从所选原日期开始，更新 segments，撤回符合条件的未来 pending 实例、保留终态和已移动例外。[迁移](https://github.com/zxy920319/Witchup-Hub/blob/f9f0cbc4bdefa4c993e0a71bd4ebbac43c44b536/migrations/00006_occurrences.sql) 定义 moved/withdrawn 及 segments。

取舍：多一层 occurrence 持久化与索引成本，但可独立完成/跳过、保留历史及防止 stale Agent 完成下一次任务；目前每 series 每日最多一原始 slot，不能直接加入 BYHOUR、多次遛狗等单 series 一日多次规则而不改身份模型；当前可以分两个 series。

## 4. 差异与 Witchup gap

| 案例 | Vikunja | Witchup 当前语义 |
|---|---|---|
| 固定每日 18:00 Dublin | 24h elapsed 可能跨 DST 漂移 | civil time 保持 18:00 |
| 每月 31 日 | 截至月末，后续可能沿截断日 | 缺失日期跳过，保持 31 日相位 |
| 漏做 3 天 | 默认模式完成后跨至未来 | 下次日历槽独立；仅被 materialize 的历史有实体 |
| 一次改期 | 同一个 Task 重新排期 | occurrence ID 不变；有效日期可变 |
| 双击完成 | 需核查调用者幂等性 | 同一旧 row version 第二次拒绝，下一槽不受影响 |
| 完成后 90 天维护 | 原生支持完成后间隔 | 本轮检查的 RRULE 实现不支持；保留为独立策略候选 |

新增发现 A（P1 运行风险、非确认事故）：Agenda 是有副作用的查询路径，每次 GET 可锁 series 并为请求日期 materialize。单窗口 366 天限制不等于单系列/全局历史总量限制；历史是否完整取决于是否有访问或独立 worker 生成。需要明确无 MagicMirror/无浏览器、Pi 重启、HA 断线期间的补齐和漏执行策略。不能直接把“尚未生成”当成“已跳过”；也不能把所有旧槽补发 HA 提醒。测试历史窗口、重复轮询、并发读写和多 series 延迟；先验证现有调度调用链，不贸然加 worker。

新增发现 B（P1 并发验证）：API change 首先读取 series 和检查版本，随后 Complete/Skip 走单条 occurrence CAS，而非 SeriesScope.locked；SQL 保护 occurrence 当前版本/状态，但不直接比较 series version 或 archived。需要测试 archive/规则调整与完成竞争、明确是否允许完成已移出视图的历史实例；这是静态 TOCTOU 候选，不是已确认可重现缺陷。若产品要求 strict series fencing，使用统一事务内校验和一致锁顺序；不要盲目将所有 completion 串行化。

新增发现 C（语义边界）：已有 owner scope 的 GET/POST，当前 preview handler 明确校验 owner role；家庭成员平权共享未由该路径证明。独立追踪共享 scope，不将角色体系带入 recurrence；研究不阻断交付。已发现仓库存在 web calendar UI 和 preview handler，不将早期「仅 MagicMirror」目标误报成当前实现事实。

## 5. 已存在测试与新增验证标准

- [Core recurrence tests](https://github.com/zxy920319/Witchup-Hub/blob/f9f0cbc4bdefa4c993e0a71bd4ebbac43c44b536/internal/core/calendar/recurrence_test.go#L19-L110)：COUNT 跨窗口、隔周、UNTIL、月末/闰日、Dublin gap/fold、Lord Howe 半小时 gap、全天、非法规则及古老 COUNT 窗口。
- [Postgres occurrence tests](https://github.com/zxy920319/Witchup-Hub/blob/f9f0cbc4bdefa4c993e0a71bd4ebbac43c44b536/internal/adapters/postgres/occurrences_test.go#L16-L140)：双 goroutine 生成相同窗口、稳定 ID、终态不可修改、单次/未来改期、失效版本拒绝、无效规则不改 series、scope 隔离、全天无虚构 instant。需另查 suite 执行条件及运行结果。
- 建议用固定 clock 及表驱动测试补齐：每日 18:00 跨春秋 DST UTC 相差 23/25h；错过三日后依需求补齐原始槽且不发送过期通知；两客户端对相同 occurrence 重复完成，状态只变化一次且次日 pending；独立连接并发 complete/skip/move/archive 与 future rule，明确胜负及回滚；空闲无读取 72h 后重启验证补齐/提醒策略；在 Pi 4 对 20 series×42 天冷/热读取与提醒 worker 同时运行，记录 p50/p95、锁等待、数据库增量，性能阈值待实测确定；property/fuzz: 相邻窗口拼接等价、原始 identity 唯一、非法规则拒绝、无 COUNT 古老 DTSTART 不线性扫描历史。建议运行 go test ./internal/core/calendar 及按仓库 postgres README 启动集成测试；本轮未运行，不给虚构 benchmark 数值。

## 6. 采用建议

| ID | 决策 | 理由 |
|---|---|---|
| R-REC-01 | ADOPT | 保留既有 civil recurrence + occurrence；当前不替换为第三方库，不引入 Vikunja 原地重开语义 |
| R-REC-02 | ADAPT | 参考 Vikunja 的有界工作量/溢出回归测试；验证单请求及累计材料化成本 |
| R-REC-03 | ADAPT | 明确 missed occurrence、catch-up、stale reminder 与重复完成合同；独立于 UI 读取验证 |
| R-REC-04 | ADAPT | 扩展真实 PostgreSQL 并发测试，检查 series archive/future edit vs occurrence completion；需求明确后决定是否加 fencing |
| R-REC-05 | DEFER | Completion-relative maintenance 单独策略；不改变固定日历规则，不在 MVP 强加完整 RFC 5545 或一日多 slot |
| R-REC-06 | REJECT | 用固定秒数替代本地日历时间、原地重开替代独立执行记录 |

下一主题：Reminder Engine，比较 Vikunja 定时扫描/通知与 Witchup reminder/outbox 的调度、去重、取消、重启恢复，重点核查无 UI 读取是否触发 recurring reminder 及 stale target suppression。所有建议不是批准的架构改动。
