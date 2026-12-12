# Witchup web workspace

Run `npm run build -w @witchup/web` from the repository root. This generates TypeScript definitions from the local OpenAPI contract, type-checks the React workspace, and builds the browser assets. The existing authenticated client provides same-origin access and locale preferences.

## WU-023 and WU-024 preview

On an isolated test instance open `/projects/<project-uuid>?workspace=react` with an authenticated owner session. The preview reads the saved project, classifications and paginated ticket index. Search matches title, key or tag within the current level. The priority filter and archived history respect that same scope. Open a card for its nested board, archive or restore action and full details. Project links retain access to the existing board, documents, retrospective and settings routes.

Title-only capture writes to the selected category or parent through the existing API. Unconfirmed delivery retains the operation ID for retries in the mounted workspace. If you leave before confirmation, check the board for the title before entering it again. The preview stores no private draft in browser storage.
 The regular project URL remains the default. Remove the query parameter to return to the original board. Removing the preview parameter changes the UI only. Saved tickets remain available through the existing API.

The Node 26 clients CI job runs both browser workflows. Run `node --test apps/api/test/*.browser.ts` after building with Microsoft Edge installed. The test starts its own loopback API and temporary SQLite store and tests a populated project at 320, 390, 768 and 1440 pixels. Set `WU023_CAPTURE` to an existing directory to save test screenshots. The test exercises the local compatibility API. PostgreSQL-backed delivery and milestone acceptance remain separate checks.

`npm run dev:reference -w @witchup/web` opens the in-memory design prototype. Its demo data does not represent live projects.
