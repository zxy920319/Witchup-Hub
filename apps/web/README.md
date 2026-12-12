# Witchup web workspace

Run `npm run build -w @witchup/web` from the repository root. This generates TypeScript definitions from the local OpenAPI contract, type-checks the React workspace, and builds the browser assets. The existing authenticated client provides same-origin access and locale preferences.

## WU-023 preview

On an isolated test instance open `/projects/<project-uuid>?workspace=react` with an authenticated owner session. The preview reads the saved project and current task counts. The project links use the existing board, documents, retrospective and settings routes. The regular project URL remains the default. Remove the query parameter to return to the original board. No data migration, production cutover or new write capability is required.

The Node 26 clients CI job runs both browser workflows. Run `node --test apps/api/test/*.browser.ts` after building with Microsoft Edge installed. The test starts its own loopback API and temporary SQLite store and tests a populated project at 320, 390, 768 and 1440 pixels. Set `WU023_CAPTURE` to an existing directory to save test screenshots. The test exercises the local compatibility API. PostgreSQL-backed delivery and milestone acceptance remain separate checks.

`npm run dev:reference -w @witchup/web` opens the in-memory design prototype. Its demo data does not represent live projects.
