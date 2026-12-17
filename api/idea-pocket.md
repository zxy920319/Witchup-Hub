# Idea Pocket metadata

Use the existing authenticated remote manage endpoint. The project selects the session. All readers in the workspace share the same Idea IDs, including archived items. No project membership check applies to individual Ideas. This endpoint neither reads referenced resources nor creates tickets.

- Send `kind=idea_get` and `object_id` with read access. An unknown ID returns 404.
- Send `kind=idea_write` with plan:write, a client-generated UUID as object_id, a fresh request_id and row_version 0. Example task payload is `{"original":"My first idea","tags":["draft"]}`. The first nonblank line supplies up to 80 Unicode characters for a missing title. Keep the original unchanged.
- For updates use the returned version as row_version. Send only changed task fields from title, summary, tags, pinned and status. Status accepts Inbox, Active, Parked, Realized or Archived. These values do not trigger work. Original cannot be replaced.
- Success returns context with id, version, original, title, summary, tags, pinned and status. Retry an uncertain write in the same session with the identical request. A reused key with different content returns 409. On version conflict use the returned version and read current data before reconciling. Invalid patches return 400.

## Storage

Back up PostgreSQL before applying migration 57. Current metadata and an event snapshot commit in the same command transaction. The event records the request ID, session and actor. Roll back application code while retaining the additive tables if data exists. The down migration refuses to discard populated records. Verify restoration on an isolated database before any production upgrade.
