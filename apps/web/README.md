# WuMode Hub PWA

From the repository root run `npm ci --ignore-scripts`, then `npm run build -w @wumode/web`. Vite builds the React entry in `src/calendar.tsx` and the service worker into `calendar-dist/`. Core serves the owner board at `/app/`. Run `npm test -w @wumode/web` for model tests.

Browser tests exercise the Go handler with disposable PostgreSQL. Set `WUMODE_TEST_POSTGRES`, `WUMODE_TEST_OWNER_BROWSER=1` and `WUMODE_TEST_CALENDAR_BROWSER=1`, then run `go test -count=1 ./cmd/core`. Matching `WITCHUP_*` names remain accepted during upgrade. Install Edge on Windows or Chrome on Linux.

The [archived desktop web client](https://github.com/zxy920319/WuMode-Hub/tree/witchup-legacy-final/apps/web) includes the old host and prototype build instructions.

### Recovering a pending ticket edit

After a reload, retry sends the original request. The editor compares the returned card against the version in that request. A single increment confirms the save. A higher version also clears the pending draft and displays the latest card with a notice about subsequent changes. An unconfirmed response keeps the original request available for retry.
