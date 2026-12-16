# Owner board moves

The owner PWA sends placement-only requests to POST /app/board/edit. Keep the existing owner session, CSRF header, request UUID, project ID, ticket ID and row version. Placement contains SourceLane and Lane (todo, in_progress, done), Expected (ordered IDs of the entire destination lane including hidden cards), optional Anchor and After, and optional Note. Without an anchor the card goes last. The legacy same-state placement request remains supported.

The project lock, source version, lane snapshot, lifecycle checks, owner decision and position writes share one transaction. Same-column moves preserve the actual state, version, actor, parent and execution. Across columns the server requests a real state change. Starting manual work does not start an AI session. Owner moves require no reason. Agent lifecycle restrictions remain in force for agents. The owner can move assigned, archived, cancelled, gated and previously completed tickets. Archive visibility is independent of state. Moving a ticket does not stop an external process or certify delivery.

Starting a child through a confirmed owner move, agent start or resume advances its Todo and backlog ancestors to In progress in that transaction. This includes collection cards. Each changed row advances one version without creating a parent assignment, execution or manual decision. Traversal stops at closed or archived cards. Claim, assignment and blocking alone do not start ancestors. Blocking, pausing, moving back or cancelling a child leaves ancestor states intact. The board marks parents with blocked descendants.

Under P03, moving a parent to Todo with in-progress descendants contributes active_descendants to the single warning list. Confirmation moves only the parent, with no reason required. With no such descendants or other risks the move is immediate. A later child start can advance the parent again. These live transitions are independent of the one-time repair below.

## Existing parent cards

For an upgrade from schema 49, stop writers and take a verified database backup. Run the normal migration command before starting the new Hub. Migration 00050 applies once to existing data across non-archived projects. It resolves imported links, later board edits and transfers. An existing In progress card advances pending ancestors, including collections. A blocked card alone does not trigger a repair. Archived, cancelled and completed cards stop traversal. A current owner decision to return a parent to Todo survives the repair, including subsequent content-only edits. A future child start still follows the live rules.

Refresh the board and open a repaired parent’s activity to see the migration source, previous state, reason and an example descendant ID. The CLI history response also includes parent_backfills. Each changed parent advances one row version regardless of how many descendants are running. No assignment, execution, acceptance or completion is created.

For rollback, retain the database and audit records when reverting the binary. The down migration refuses to discard populated history. Restore a verified pre-upgrade backup in isolation and reconcile later writes before any database replacement.

## Completion and confirmation

When reopening a Done child to Todo or In progress, the 422 warning list includes one `<ancestor-id>:reopen_ancestor:<row-version>` entry per completed ancestor. Display the name, identifier, version and loss of current acceptance in the same confirmation as the other risks. Cancelling leaves the child and ancestors unchanged. Confirmation reopens those ancestors to In progress in the child move transaction, even if the child goes to Todo. A new task unrelated to that history belongs outside the completed subtree.

Prior completion and acceptance records remain historical. The child move records which ancestor versions the owner confirmed. No new execution, verification or acceptance is implied. Read back the project after the move. For creating a new child or moving a subtree see [the separate Reopen contract](../api/group-closure.md).

For a group moving to Done, send Placement.Descendants as a map of every descendant ID to its observed row version. A missing, extra or changed entry returns 409. Confirm the number of open descendants before submitting. Grouping cards with type code and gate work_completed can close as groups. Done and cancelled records stay intact. Other descendants close in the same transaction, subject to the same owner checks. A rejected member rolls back the move. Activity records the owner, timestamp and originating parent on cascaded moves. No agent completion or verification is inferred. The owner decision is visible in activity and does not manufacture execution evidence.

A successful move returns 204. A stale snapshot returns 409. A move without warnings commits immediately. Otherwise 422 returns Warnings, an ordered array of ticket ID, warning code and optional dependency ID and review sequence separated by colons. Present all warnings together, including affected descendants. Cancel sends nothing. On confirmation submit the same placement with Placement.ConfirmedWarnings set to the returned array and a new request ID. The server recomputes the warnings under lock before writing. A changed set requires fresh confirmation or refresh. No separate review request is needed. Reconcile uncertain outcomes by reloading the project. Reusing the request ID requires the identical payload.

Apply migration 00039_board_lane.sql before the updated server. The owner_board_moves table is the immutable manual decision history. Back it up with the workspace. Do not downgrade a populated history without a preservation plan.
