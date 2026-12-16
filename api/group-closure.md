# Explicit parent decisions

Completing a child never completes an ancestor. An authorized agent submits complete for one group with its current snapshot, version, summary and evidence. A review marker records owner intent only. It never substitutes for owner approval. Preserve every prior decision.

Keep completion, owner cancellation and owner closure as-is distinct in progress counts. Only an owner can decide to drop original requirements. Creating unfinished work under a completed parent reopens completed ancestors in the same transaction. The old decisions remain immutable.

A downstream dependency on a completed group resolves the decision ID
for that exact work version, including reconciled or still-current legacy
acceptance. Reopening invalidates it. A new decision changes the dependent
snapshot. A former leaf result or closing as-is cannot stand in for it.

## Reopening a completed child

For a board placement from Done to Todo or In progress, use the [owner move warning protocol](../docs/owner-board-moves.md). The server locks the effective ancestor chain and returns each affected completed ancestor as `<id>:reopen_ancestor:<version>` in the combined 422 response. After explicit confirmation, those ancestors return to In progress and their prior acceptance becomes historical. Read the updated board and retain earlier evidence. Agent planning access cannot confirm owner placement warnings.

## Confirming new children

A create beneath completed ancestors returns HTTP 409 with Ancestors
(ID, Title, Version) and rolls back the whole create. Display every affected
task and explain that its previous acceptance becomes historical. On cancel
send nothing. The authenticated owner client can resubmit the same board
edit at POST /app/board/edit with Reopen mapping exactly those IDs to their
versions. A changed set or stale version requires a fresh review. Keep the
same Request and payload across ambiguous delivery retries. Successful replay
returns 204. No confirmation is needed when no completed ancestor is affected.

## Reopening completed ancestors through chat

For a new child, send manage kind=task normally. On HTTP 409 with
Ancestors and Preview, show the proposed child, parent and every affected
title, ID and version. Explain that those tasks return to in progress
and prior acceptance becomes historical. Wait for explicit owner consent
for that exact change. Silence, standing instructions and consent for a
different action do not count. Never approve your own request.

Only after consent, reuse the same session, request_id, object_id and
task. Add task.Reopen mapping ancestor IDs to versions, top-level source
equal to Preview and summary containing a brief faithful confirmation
(maximum 1024 UTF-8 bytes). Do not include private conversation or secrets.
A conflict requires a new preview and confirmation. On uncertain delivery
reconcile history by child object_id, then retry the identical payload
and key if needed. Check reopen_confirmations for actor, session, server
time, child and ancestor versions. This is a trusted plan:write agent's
attestation, not independent identity proof. It grants no other authority.

## 等待环校验

新建、移动或更新计划时，服务端按写入后的关系检查等待环。父卡等待子卡，任务等待显式依赖。若沿两类关系能回到本卡，整次写入回滚。兄弟任务之间的单向依赖仍然允许。

## 叶子任务的人工归属

Owner 将叶子任务拖到进行中后，即使任务已就绪，Agent 也不能认领。Owner 拖回待办后，Agent 可按最新版本认领。当前版本的人工移动记录区分人工进行中和会话中断后的进行中，后者仍允许符合条件的 Agent 接手。

## 并发收口

分组上下文的 child_results_sha256 按直属子卡 ID 汇总版本和当前成果。提交时锁定项目、父卡和子卡，再核对父卡版本与快照。冲突返回 409，重新读取受影响的要求和成果后再提交。叶子快照不增加此字段。

## Code groups

With schema 46, a code group with the merged gate uses complete with its current version, snapshot, summary, criterion evidence and merges. Omit execution_id. The group has no leaf checkout. Each parent PR must originate on the parent work branch and land on the resolved upper target. List the final integration PR last. Its head must contain every recorded merge result from the direct code children, including nested code groups. A missing child result, changed snapshot or wrong target prevents closure.

GitHub checks run outside the transaction. The final transaction rechecks authorization, binding, versions and children. The immutable decision stores the repository, binding revision, branches, snapshot, PRs and commit alongside child outcomes. Read group_deliveries with history by ticket ID. Old decisions remain unchanged. Downgrade is refused once group Git evidence exists.
