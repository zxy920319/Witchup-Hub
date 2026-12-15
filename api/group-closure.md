# Explicit parent decisions

Completing a child never completes an ancestor. An authorized agent submits complete for one general group with its current snapshot, version, summary and evidence. A review marker records owner intent only. It never substitutes for owner approval. Preserve every prior decision.

Keep completion, owner cancellation and owner closure as-is distinct in progress counts. Only an owner can decide to drop original requirements. Creating unfinished work under a completed parent reopens completed ancestors in the same transaction. The old decisions remain immutable.

A downstream dependency on a completed group resolves the decision ID
for that exact work version, including reconciled or still-current legacy
acceptance. Reopening invalidates it. A new decision changes the dependent
snapshot. A former leaf result or closing as-is cannot stand in for it.

## Confirming new children

A create beneath completed ancestors returns HTTP 409 with Ancestors
(ID, Title, Version) and rolls back the whole create. Display every affected
task and explain that its previous acceptance becomes historical. On cancel
send nothing. The authenticated owner client can resubmit the same board
edit at POST /app/board/edit with Reopen mapping exactly those IDs to their
versions. A changed set or stale version requires a fresh review. Keep the
same Request and payload across ambiguous delivery retries. Successful replay
returns 204. No confirmation is needed when no completed ancestor is affected.

Remote manage task can discover this conflict but cannot self-approve it.
A trusted conversation client must perform the confirmed owner operation
under its own owner session. Do not send owner credentials to an agent.
