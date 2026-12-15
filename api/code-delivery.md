# Code ticket delivery

## Reading delivery evidence

Remote v1 `evidence` and the owner trace expose `Deliveries`. Match `Completion` to the execution result or group decision, then read `Git.Merges` for each PR, head, result and contribution. A group has an empty execution ID. `Current` requires a done ticket, latest snapshot and recorded repository binding revision. Ordinary results must match the assignment epoch and completion snapshot. Group decisions must match the ticket row version. Older proofs lacking these links remain historical.

`Observations` keeps the full ledger. `CurrentObservationIDs` selects records for the exact project, ticket, execution, snapshot and digest, repository binding and revision, target ref and final result SHA. Without a delivery only commit-free observations for the latest snapshot and execution can count. `Missing` lists dimensions without current evidence. A current merge supplies integration alone. Check each observation’s source and outcome separately. Missing CI, acceptance, deployment or runtime data is unknown. Remote v1 does not impose the in-process board policy as an additional completion gate.


Apply migration 30 before deploying both the PWA and Core. Existing captures retain their prior general type. New captures remember the default at creation. A downgrade refuses to drop code capture types. Restore a compatible backup when rolling back.

Use the board editor to select Code, a work branch and an optional target (defaults to the project integration branch). A general task remains available even in a code project. Publish instructions and bind GitHub in Projects & documents before preparing a code task. The repository URL alone is insufficient for verification.

Remote v1 uses the existing JSON stdin commands. Read overview for the bound numeric GitHub repository ID and context for ticket.work_branch and ticket.target_branch. Use the same version, snapshot, session and request ID rules as general tickets. Supply workspace_report on start, for example

    {"checkout":"isolated-worktree","github_id":42,"branch":"feature/demo","target_branch":"release","base_commit":"cccccccccccccccccccccccccccccccccccccccc","dirty":false}

The checkout is an agent report. The service validates its fields, not the contents of the local filesystem. Report progress normally. On complete include summary, criterion evidence and merges (one to ten distinct PRs for this work branch). For example

    [{"pr":7,"head":"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa","result":"bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"}]

Use the pushed PR head and the provider merge SHA. The last result is exposed to dependants. The server verifies each GitHub PR against the active repository, source and target branches, and checks current reachability from the remote target. Fork PRs are unsupported. Provider outages leave the task open. Retry uncertain deliveries using the original request and key. Never send provider credentials in these fields.
