# Code ticket delivery

Apply migration 30 before deploying both the PWA and Core. Existing captures retain their prior general type. New captures remember the default at creation. A downgrade refuses to drop code capture types. Restore a compatible backup when rolling back.

Use the board editor to select Code, a work branch and an optional target (defaults to the project integration branch). A general task remains available even in a code project. Publish instructions and bind GitHub in Projects & documents before preparing a code task. The repository URL alone is insufficient for verification.

Remote v1 uses the existing JSON stdin commands. Read overview for the bound numeric GitHub repository ID and context for ticket.work_branch and ticket.target_branch. Use the same version, snapshot, session and request ID rules as general tickets. Supply workspace_report on start, for example

    {"checkout":"isolated-worktree","github_id":42,"branch":"feature/demo","target_branch":"release","base_commit":"cccccccccccccccccccccccccccccccccccccccc","dirty":false}

The checkout is an agent report. The service validates its fields, not the contents of the local filesystem. Report progress normally. On complete include summary, criterion evidence and merges (one to ten distinct PRs for this work branch). For example

    [{"pr":7,"head":"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa","result":"bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"}]

Use the pushed PR head and the provider merge SHA. The last result is exposed to dependants. The server verifies each GitHub PR against the active repository, source and target branches, and checks current reachability from the remote target. Fork PRs are unsupported. Provider outages leave the task open. Retry uncertain deliveries using the original request and key. Never send provider credentials in these fields.
