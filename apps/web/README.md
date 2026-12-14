# Witchup Hub PWA

From the repository root run `npm ci --ignore-scripts`, then `npm run build -w @witchup/web`. Vite builds the React entry in `src/calendar.tsx` and the service worker into `calendar-dist/`. Core serves the owner board at `/app/`. Run `npm test -w @witchup/web` for model tests.

Browser tests exercise the Go handler with disposable PostgreSQL. Set `WITCHUP_TEST_POSTGRES`, `WITCHUP_TEST_OWNER_BROWSER=1` and `WITCHUP_TEST_CALENDAR_BROWSER=1`, then run `go test -count=1 ./cmd/core`. Install Edge on Windows or Chrome on Linux.

The [archived desktop web client](https://github.com/zxy920319/Witchup-Hub/tree/witchup-legacy-final/apps/web) includes the old host and prototype build instructions.
