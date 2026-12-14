# Frozen SQLite compatibility adapter

The snapshot at [witchup-legacy-final](https://github.com/zxy920319/Witchup-Hub/tree/witchup-legacy-final/apps/api/src/local) supplies the original SQLite migrations and export semantics. Keep SQL bytes stable because the source database stores migration checksums. The adapter runs from an offline checkout with locked npm dependencies. Fastify validates the historical schemas in memory. This package has no service launcher.

The synthetic [rows](../../../cmd/legacy-import/testdata/rows.json) came from the archived export fixture, omitting session secrets, grants, token tables, idempotency records, local paths and generated columns. The test reconstructs SQLite and generates corrupt variants separately. Never replace these rows with an installation backup.

Run `npm run test:migration` and the [offline import test](../../../cmd/legacy-import/README.md). Historical attachments and decisions are evidence only. Preserve them on import.
