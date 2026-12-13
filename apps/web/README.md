# Witchup web workspace

Run `npm run build -w @witchup/web` from the repository root. This generates TypeScript definitions from the local OpenAPI contract, type-checks the React workspace, and builds the browser assets. The existing authenticated client provides same-origin access and locale preferences.

## WU-023 and WU-024 preview

On an isolated test instance open `/projects/<project-uuid>?workspace=react` with an authenticated owner session. The preview reads the saved project, classifications and paginated ticket index. Search matches title, key or tag within the current level. The priority filter and archived history respect that same scope. Open a card for its nested board, archive or restore action and full details. Project links retain access to the existing board, documents, retrospective and settings routes.

Title-only capture writes to the selected category or parent through the existing API. Unconfirmed delivery retains the operation ID for retries in the mounted workspace. If you leave before confirmation, check the board for the title before entering it again. The preview stores no private draft in browser storage.
 The regular project URL remains the default. Remove the query parameter to return to the original board. Removing the preview parameter changes the UI only. Saved tickets remain available through the existing API.

## WU-025 project context

From the React preview, open Instructions or Specs. The project navigation also opens References and tool requirements. Published originals show their version and SHA-256. Select an earlier version to compare it with the current publication. Editing always targets the working draft. Review and confirm publication separately.

The React reader shares the compatibility UI's editor dialogs, permission checks, source links, attachments and tool manifest. Private draft persistence requires the existing native bridge. Removing the preview query returns to the classic UI (use project settings for tools). Saved changes remain in the same store. No schema or API migration is required.

## WU-026 owner review

Needs You is project-wide. Opening or dismissing a review leaves board filters and task state intact. Parent tasks with started descendants appear in the In progress lane while the compatibility API may still report To do. Expand API state to see that distinction. Review uses current assessments and descendant results. Explicit acceptance sends the task ETag, snapshot, version and evidence signature to the existing assessment endpoint. Refresh after conflicts. An uncertain submission can reuse its original operation while the queue stays mounted.

## WU-026b decisions

The same project queue includes attention reasons. Open an alert to inspect the blocker, assignment and observed session runtime. Marking it seen is local to this mounted queue. Saving a decision, provider acceptance and a human reading a reminder are separate events. The existing decision panel retains its native draft, binding and recovery rules. The conversation link opens the classic session controls.

## WU-027 retrospectives

Open Retrospectives from a project, category or task. The React workspace keeps the source report and its pinned revision visible during candidate review. Read the captured revision and audit history before applying a recommendation. Approval leaves implementation pending. Rejection retains the proposal history.

## WU-027b workspace and project settings

Project settings offer project metadata, tool requirements, diagnostics and project-only exports. Workspace settings at `/?workspace=react&section=settings` expose local connection and startup controls, full workspace export and the existing import preview. Restore requires the private draft service and an empty destination. Backup depends on native support. The isolated settings browser test downloads a real workspace bundle, previews and applies it in a second store, then verifies that a nonempty destination cannot import it again.

## Browser verification

The Node 26 clients CI job runs the browser workflows. Run `node --test apps/api/test/*.browser.ts` after building with Microsoft Edge installed. The test starts its own loopback API and temporary SQLite store and tests a populated project at 320, 390, 768 and 1440 pixels. Set `WU023_CAPTURE` to an existing directory to save test screenshots. Set `WU025_CAPTURE` for context screenshots. The context test uses the local compatibility API and a test vault in place of OS-protected storage. PostgreSQL-backed delivery and milestone acceptance remain separate checks.

`npm run dev:reference -w @witchup/web` opens the in-memory design prototype. Its demo data does not represent live projects.

## M6 local calendar preview (WU-050 and WU-051)

This React entry point uses the Go Core loopback server and a disposable
PostgreSQL database. The compatibility board still runs separately. Use the
repository root as the working directory. Build with
`npm run build -w @witchup/web`. Apply the embedded migrations through 00008
to the isolated database and provision a workspace with an owner and project.
Core never migrates or seeds data on startup.

The standalone calendar builds into `apps/web/calendar-dist/` outside the desktop package. Cancelled tickets keep their original due dates but are excluded from calendar reads and writes.

The calendar is disabled unless WITCHUP_CALENDAR_DATABASE is configured.
Supply the database URL, WITCHUP_CALENDAR_PROJECT (the project UUID) and a
separate random WITCHUP_CALENDAR_TOKEN of at least 32 characters through
protected process configuration. This token authorizes owner writes within the
preview. Never reuse the preview agent credential. Run `go run ./cmd/core`
and open `/calendar` on its loopback origin. The token stays in page memory.
Reload to clear it. Do not expose this fixture through a public or remote proxy.

The preview uses its own private, same-origin HTTP contract. It does not change
the published compatibility API. GET /calendar/data?from=YYYY-MM-DD returns
42 civil dates, plus undated project tickets. It materializes recurring slots.
POST /calendar/data accepts an Action and Row from the current view. The server
binds workspace, owner and project. Actions include create, edit, rename, delete,
due, complete, reopen, skip, move, future and remind. A successful write returns
204. A missing or stale target returns 409 and the editor keeps the unsaved
input while refreshing the underlying list. Invalid schedules return 422.
All-day ends are exclusive. Dates use the saved calendar zone. A ticket shows
its shortened ID because the Core work table has no title. Clear its date to
return it to the undated list. Deleting a series archives it with its history.

The test reminder button queues the saved timed entry or selected occurrence
at its start. The delivery state comes from the shared PostgreSQL outbox.
No notification provider or polling service is enabled. See the
[worker contract](../../internal/adapters/postgres/README.md) for adapter
and rollback details. Stop writers and back up before upgrade. Migration
00008 adds an archive flag. Dropping that flag would make archived rows
visible again. Restore the matching backup and binary for rollback.

### Reproduce the acceptance test

After building the web client, use a disposable WITCHUP_TEST_POSTGRES database
with schema creation permissions, set WITCHUP_TEST_CALENDAR_BROWSER to 1, and
run `go test -count=1 -v -run TestCalendar ./cmd/core` with Edge installed.
The test owns a temporary schema, loopback HTTP server and random fixture token.
It checks desktop and touch-sized layouts, Chinese and English, all four views,
concurrent edits, archive, completion, future rules, test reminders, filters
and a canonical ticket date write. No physical phone or live provider is used.
