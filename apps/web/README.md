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
