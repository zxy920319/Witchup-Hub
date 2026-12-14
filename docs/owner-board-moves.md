# Owner board moves

The owner PWA sends placement-only requests to POST /app/board/edit. Keep the existing owner session, CSRF header, request UUID, project ID, ticket ID and row version. Placement contains SourceLane and Lane (todo, in_progress, done), Expected (ordered IDs of the entire destination lane including hidden cards), optional Anchor and After, and optional Note. Without an anchor the card goes last. The legacy same-state placement request remains supported.

The project lock, source version, lane snapshot, lifecycle checks, owner decision and position writes share one transaction. Same-column moves preserve the actual state, version, actor, parent and execution. Across columns the server requests a real state change. Starting manual work does not start an AI session. General tasks with acceptance checks require a completion note. A manual reopening requires a reason. Existing assigned work, closed ancestors, grouped work, unresolved dependencies and delivery gates must be handled through the appropriate lifecycle. Code cannot be completed by moving it. The owner decision is visible in activity and does not manufacture execution evidence.

A successful move returns 204. A stale snapshot returns 409. A lifecycle rejection returns 422 with a reason code (archived, parent, assigned, group, cancelled, lifecycle, gate, dependencies or note). Reconcile uncertain outcomes by reloading the project. Reusing the request ID requires the identical payload.

Apply migration 00038_board_lane.sql before the updated server. The owner_board_moves table is the immutable manual decision history. Back it up with the workspace. Do not downgrade a populated history without a preservation plan.
