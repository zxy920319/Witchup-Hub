# Vault v1

## Find your device first

The board works without Vault. For local analysis, use the same Windows account as the installed CLI. Run `witchup projects --access`, then match the private Hub HTTPS origin and exact project UUID. If the list is incomplete, check connectivity, the CLI version and known devices before requesting consent. An offline profile can disappear from this list.

### Current Vault on Windows

1. Open Vault's **执行与权限** panel. Run `vault hub_status`. If the local service is offline, start it and check again. For an existing connection check the project, device and online status before making changes.
2. In a real Codex session with a checked-out branch, use the [Vault connection guide](https://github.com/zxy920319/Witchup-Vault#p13-统一设备连接). For an installation without a local binding, select a trusted repository with its own Git directory. Supply the actual origin, project UUID and approved local root in PowerShell.

   ```powershell
   vault hub_connect '{"origin":"https://your-hub","project":"PROJECT_UUID","root":"D:/repo"}'
   ```

3. **Already authorized.** Reuse the matching unified device. If multiple devices are available, specify the returned UUID in the JSON field `device`. Never request a pairing code. If the result is `already_configured`, inspect the saved connection with `vault hub_status` and preserve it.
4. **First consent only.** Only after `consent_required`, and with the owner's intent to authorize, add `"authorize":true` to that same JSON object and repeat the command. Verify the 12-character fingerprint locally and in Hub, then select the intended projects, Vault and the expiry. See [device consent](device-consent.md). Stop on denial. After interrupted redemption check the owner page for an orphaned device before trying again.
5. Repeat `witchup projects --access`. When `use_device_flag` is true use `witchup --device <device_id> --project <project_id> status`. Otherwise use `witchup --project <project_id> status`. Check the device, project, scopes and expiry. A project grant alone does not establish Vault access. Check `vault hub_status` and **Menu → Settings → Device management** on the board for the project, online status and last heartbeat. No file dispatch is needed.

### Legacy connections and migration

The current client can inspect, recover or disconnect an existing legacy connection. It does not create independent pairings or accept codes. Only historical clients and compatible owner interfaces used a five-minute, single-use code for the legacy device UUID. For migration, verify the intended Hub project and preserve the original configuration until the owner chooses to disconnect it. Use the current flow above after disconnecting. Verify sync before revoking any obsolete pairing. Never copy a token or local credential file between devices. Local `vault hub_disconnect` does not revoke the Hub device.

Revoking a legacy pairing disconnects Vault only. Revoking a unified device affects all its grants. Revoking a project grant disables its product access. After revocation verify the next sync is denied and check any running process locally. A disconnected device cannot confirm termination.

## Run a local analysis

Choose a trusted independent Git repository and enable Codex locally. From a task in todo or in progress select the device bound to this project, enter one relative UTF-8 file path (64 KiB maximum) and a prompt. Confirm the PWA request. Follow the [local approval rules](device-consent.md#local-product-integration) in Vault. Device consent alone grants no file access. The prompt and file go to the configured model service. Read the answer locally in Vault. A finished process does not complete the ticket.

## Protocol

The authenticated owner uses GET/POST /app/board/vault (list, pair, revoke), POST /app/board/vault/dispatch, POST /app/board/vault/control and GET /app/board/vault/history/{task}. Owner mutations require same-origin JSON and the session CSRF header. The task UUID identifies the card, the execution UUID identifies a single request. A device accepts one active run. Reuse an identical request ID after ambiguous delivery. Names, file paths and prompts are stored privately in the Hub database. Never include secrets.

Only legacy enrollment uses HTTPS POST /api/vault/v1/pair with device and code. Both paths use POST /api/vault/v1/sync with device Bearer, project, agents and at most 50 events. Pairing secrets are stored as digests. Native calls do not use browser cookies. A heartbeat older than 15 seconds is offline. A queued request expires after 30 minutes. Events carry event, execution, task, project, state and Unix time. ACK order follows send order and event IDs deduplicate retries. Only device events confirm actual run state. Stop, pause and resume target one execution. A local pause requires a local resume. Revocation rejects the next sync and cannot confirm offline termination. Always check Vault locally after loss of contact.

Deploy migrations 27–29 after the existing project migrations. Preserve these tables on binary rollback. Only the authenticated private HTTPS endpoint should be reachable.
