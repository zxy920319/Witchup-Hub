# Private ARM64 package (WU-057)

From the repository root on a build machine with Go 1.26.8, Node 24, npm and Docker, run `IMAGE=witchup:$(git rev-parse --short HEAD) sh deploy/pi/build.sh`. Record the commit and image ID. Transfer the saved image and matching PostgreSQL 17 Alpine ARM64 image over SSH. Never build on the Pi. The isolated build context includes the static Go binary, timezone data, React workspace and calendar bundles. The Owner login page links to the installable calendar at /app/. The legacy desktop app and preview credentials are excluded.

## Prepare a fresh host

Use Linux and Compose v2. The current Pi 4 uses microSD by Owner decision. Check `findmnt -T "$PI_ROOT"` and the underlying device before startup. Keep PostgreSQL durability enabled and verify [daily encrypted backups](RECOVERY.md). If moving data to an external drive, require its mount before Docker starts. Never create an empty replacement when an expected volume is missing. Use a new directory outside the checkout for each environment. Use the root compose.yaml only for development. Do not mount its data, secrets or .env into this stack.

Set IMAGE, PI_ROOT (absolute), PI_WORKSPACE (UUID matching the intended workspace) PI_PROJECT (active project UUID in that workspace) and PI_ORIGIN (for example https://device.example.ts.net:9443). Keep the environment file outside Git. Set up these paths under PI_ROOT with restricted parent traversal.

* postgres/ is an empty data directory owned by uid 70, mode 0700. Existing databases require a verified restore or migration plan.
* admin is a random database admin password file readable only by uid 70. The app gets no admin secret. PostgreSQL uses peer authentication over a private socket volume, accepts no TCP, and maps uid 65534 to the non-superuser nobody. Never share the socket volume or Docker access with other services.
* secrets/device/ must be a dedicated 0700 directory owned by uid 65534 with exactly two independent random 32-byte binary files, verifier.key and signing.key (0400, uid 65534). Preserve them across restarts. Never mount the recovery key or import a Windows verifier. Reissue project-scoped grants in the owner UI.
* tls/cert.pem and tls/key.pem are a matching certificate chain and private key for the Tailscale DNS name, readable by Core uid 65534. Restrict key access and renew the certificate before expiry, then restart Core.

From this directory, with those five non-secret variables exported, use:

```sh
docker compose config -q
docker compose up -d --wait db
docker compose run --rm --no-deps core migrate
docker compose up -d --wait core
docker compose exec -T core /core healthcheck
```

### Imported tasks and remote CLI

Imported contexts stay immutable in legacy_records. A remote context request builds the current requirements from the ticket, ancestry, published versions and dependency results, even for a ticket never opened before export. The response carries live state, row_version, assigned_to_caller and the caller's active execution_id separately. Read it again after claim and start. A detached run that was in progress at export requires a new claim and start. A real block is preserved.

POST /remote/v1/complete (CLI complete) requires execution:complete, ticket_id, request_id, row_version, snapshot_id, execution_id, summary and an evidence object keyed by acceptance criterion ID. Only general leaf tickets with the work_completed gate and satisfied dependencies are eligible. Supply nonblank evidence for every required criterion. Retry the identical request after an uncertain response. A changed snapshot requires a fresh context review. This endpoint cannot confer owner acceptance or merge code.

### Owner board and installation

After login at `/owner/`, choose Open board (`/app/#board`), Open calendar or Install Witchup (`/app/#install`). Use the install button in a supported browser. Safari users can use Share → Add to Home Screen. The existing app identity, calendar launch URL and offline calendar drafts are preserved. The board requires network access. Only the public shell is cached.

With PI_PROJECT configured, the owner can browse active projects in the authorized workspace, search tickets, inspect parent and child relationships and add a title to the selected project's To do column. Imported metadata is read from the immutable archive and state from ticket_work. Captures are new work with a UUID, without an assigned agent or historical ticket number. This interface does not expose agent actions or acceptance decisions.

The private owner session API returns JSON arrays from GET /app/board (ID, Name) and GET /app/board/{project UUID} (ID, Parent, Key, Title, State, Description). POST /app/board requires the same origin, session cookie, X-CSRF-Token and application/json with ID (fresh UUID), Project (UUID), Title (1–200 characters). Retry uncertain saves with the same body. Matching retries return 204. Conflicting reuse returns 409. Never enable writes during read-only rehearsal. Migration 00017 refuses downgrade with captures present. Retain the schema when rolling back the binary and reconcile all new writes before restoring any older backup.

Migrations run explicitly against the selected database. Before upgrades take a verified backup and stop writers. Import or provision the authorized workspace and owner separately before enrollment. Do not run bootstrap against an unverified target. A healthy endpoint checks connectivity, not completed data import.

## Tailnet only

Check `tailscale serve status` and `tailscale funnel status`. Choose an unused tailnet-only port permitted by the ACL. Do not replace an existing route. After approval, for port 9443 run `tailscale serve --bg --tcp=9443 tcp://127.0.0.1:29457`. Use raw TCP so Core handles TLS, Host and origin checks. Confirm the new port is tailnet-only, test /api/v1/health/ready and /owner/ over HTTPS from an allowed peer, and check that no public route points to this listener. Never use Funnel for Core.

Remove only this new mapping with `tailscale serve --tcp=9443 off`. Stop this stack with `docker compose down`, retaining the SSD and volumes. Before new writes, revert to the verified previous image and matching backup if needed. After new writes freeze both sides and reconcile the delta before any rollback. Never enable two production writers.
