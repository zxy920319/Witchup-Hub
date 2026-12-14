# Vault v1

The board works without a local installation. For local analysis install Witchup Vault 0.0.7 on Windows x64, open AI and enter the private Hub HTTPS origin. Copy the device UUID from Vault into Local devices on the board. Enter the five-minute single-use code in Vault, choose the project UUID shown on the board and a trusted independent Git repository. Enable Codex locally. Pairing alone grants no file access.

From a task in todo or in progress select the device bound to this project, enter one relative UTF-8 file path (64 KiB maximum) and a prompt. Confirm both the PWA request and the Vault approval. The prompt and file go to the configured model service. Read the answer locally in Vault. A finished process does not complete the ticket.

The authenticated owner uses GET/POST /app/board/vault (list, pair, revoke), POST /app/board/vault/dispatch, POST /app/board/vault/control and GET /app/board/vault/history/{task}. Owner mutations require same-origin JSON and the session CSRF header. The task UUID identifies the card, the execution UUID identifies a single request. A device accepts one active run. Reuse an identical request ID after ambiguous delivery. Names, file paths and prompts are stored privately in the Hub database. Never include secrets.

Vault uses HTTPS POST /api/vault/v1/pair with device and code, then /api/vault/v1/sync with device Bearer, project, agents and at most 50 events. Pairing secrets are stored as digests. Native calls do not use browser cookies. A heartbeat older than 15 seconds is offline. A queued request expires after 30 minutes. Events carry event, execution, task, project, state and Unix time. ACK order follows send order and event IDs deduplicate retries. Only device events confirm actual run state. Stop, pause and resume target one execution. A local pause requires a local resume. Revocation rejects the next sync and cannot confirm offline termination. Always check Vault locally after loss of contact.

Deploy migrations 27–29 after the existing project migrations. Preserve these tables on binary rollback. Only the authenticated private HTTPS endpoint should be reachable.
