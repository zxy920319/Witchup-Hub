<img src="assets/wumode-hub.svg" alt="WuMode Hub" height="76">

# WuMode Hub

WuMode keeps project decisions, tasks and delivery evidence together. The Go service stores durable state in PostgreSQL. The React PWA is served by Core. Windows agents use the Go CLI from [WuMode-Cli](https://github.com/zxy920319/WuMode-Cli).

## Develop

Use Go 1.26.8, Node.js 24 or 26, and Python 3.

```sh
npm ci --ignore-scripts
npm run check
npm run dev
```

With no owner configuration the development server exposes a memory-backed preview at `127.0.0.1:8080`. Check `/api/v1/health/ready`. See [Core configuration](api/README.md) for owner mode, HTTPS and database settings. The [Pi build](deploy/pi/build.sh) packages the Go binary and [PWA](apps/web/README.md).

- [CLI and native session access](docs/external-agent-login.zh-CN.md)
- [Project guidance and historical records](docs/README.md)
- [Offline SQLite migration](cmd/legacy-import/README.md)
- [Isolated Hub database restore](deploy/pi/workspace-transfer.sh)
- [Pi recovery including private files](deploy/pi/recovery.sh)

## Verification

`npm run check` builds the PWA and Go packages, runs Go, web, migration and MagicMirror tests, then checks the historical specification. Integration cases opt in. Use a disposable PostgreSQL 17 database via `WUMODE_TEST_POSTGRES`. During upgrade, `WITCHUP_TEST_POSTGRES` is still accepted. See [CI](.github/workflows/go-core.yml) for browser, migration and restore flags. The Windows remote CLI test lives in WuMode-Cli and runs with Docker Linux containers, `WUMODE_TEST_REMOTE=1` and `WUMODE_TEST_HUB_ROOT` pointing at this checkout. Memory archive acceptance with `MI_ACCEPTANCE` also requires `WUMODE_TEST_CLIENT_ROOT` as an absolute path to a WuMode-Cli checkout that contains `cmd/wumode`, or a legacy client checkout that contains `cmd/witchup`. During upgrade, `WITCHUP_TEST_CLIENT_ROOT` is still accepted.

## Reference the former desktop product

[witchup-legacy-final](https://github.com/zxy920319/WuMode-Hub/tree/witchup-legacy-final) preserves the complete tree at `9a44915`, including the Node API, Electron installer, CLI, design prototypes and historical tests. Inspect files without changing branches.

```sh
git fetch origin tag witchup-legacy-final
git show witchup-legacy-final:apps/api/src/local/store.ts
git ls-tree -r --name-only witchup-legacy-final -- apps/desktop
git grep -n "parent_ticket_id" witchup-legacy-final -- apps/api/src
```

Use current WuMode instructions for behavior. Keep the archived code available for design comparisons and migration investigation. The tag contains tracked files only. Installed databases, credentials and user files stay on their original machines.
