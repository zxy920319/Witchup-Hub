# Remote execution changes

Use the usual v1 ticket, snapshot, version, execution and request identifiers and a nonempty summary on stdin. Reread context after each operation. The Hub preserves the original workspace report and every decision in board activity.

- block requires execution:report. resume and ack require execution:start. A changed snapshot requires explicit ack after review.
- retarget requires plan:write on the executing session. Supply target_branch and explain the change in summary. Read context, then ack the new snapshot. The old branch no longer counts for delivery. Start, retarget and completion resolve the explicit ticket target first, then the nearest ancestor work branch or target, then the repository integration branch. The event records that effective previous target. A request for the same effective target is rejected.
- handoff requires execution:start. Supply recipient_session_id of a different live project session. The old run ends permanently. The recipient reads context and starts with its own grant and checkout.
