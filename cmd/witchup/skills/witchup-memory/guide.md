## Device and project

Run `witchup projects --access` first. Match origin and project_id.
Prefer unified_device for new work within scope. When use_device_flag is
true, keep `witchup --device <device_id> --project <project_id>` on every
command, otherwise use `witchup --project <project_id>`. Check status.
A missing default slot, unavailable Hub or old CLI does not imply missing
consent. Check connectivity and the CLI version before onboarding.
For an existing default profile use `witchup status`. Verify project_id,
device_id, unified_device, expiry, project_scopes and workspace_scopes.
Resolve ambiguous targets before writes. Do not silently switch profiles.

On updated Hubs, projects --access picks up owner-approved additions on the
existing device and groups duplicate routes by managed_by. Preserve the
original device and project prefix of any existing execution. Use sync-access
on the selected project only for an explicitly approved pending delivery.
Reuse valid device consent across chats. Check each project and product
separately. Stop on denial, expiry or revocation. Only for requested onboarding
run `witchup connect https://<hub-host> <branch>` in the checkout. The owner
verifies the local fingerprint and selects projects and scopes in Hub.
Vault and Memory are opt-in. Never self-approve or re-pair on reuse.
If redemption was interrupted, check for orphan devices with the owner first.

Read overview and history on the selected project. Verify published Instructions and applicable specs from context.

## Witchup Space charter

Until an approved source switch, follow the current Hub publication.
For comparison, or after the switch for decisions that depend on the
charter, verify the current Memory main HEAD through the authorized
Git source. Do not copy the SHA from the search result or pin it in
a project. After memory status, pipe {"commit":"<40 hex digits>"}
to memory charter on the same prefix. This composes search and document
under project authorization and returns reference:witchup-collaboration
in Space witchup at that commit. Recheck HEAD if it moved during the read.
On denial, offline access, stale index, or conflicts, report the gap and
pause affected decisions. Never substitute a cached copy. Retain local rules.

## Vault and Memory

For authorized Vault control use manage with vault:manage and vault_status
to inspect devices and events. Use a fresh request_id for each command.
vault_dispatch needs a fresh run object_id, ticket_id and task with Device,
File and Prompt. Verify user intent and permitted file scope before sending
content. Check actual events after control. Dispatch does not prove execution.
Respect fresh Hub trust, local approval, allowed roots, sensitive file rules
and local pause or stop. A matching session alone grants nothing. Never
infer write access. Memory requires memory_read and live product validation.
Use only supported product interfaces. Never reuse Hub credentials for it.
Installing or updating this Skill grants no access.

## Memory in a fresh session

Run witchup projects --access and select the authorized project UUID. Keep any
--device UUID before --project UUID when switching. Run
witchup --project UUID memory status to verify live access, then
witchup --project UUID memory spaces. For the other commands pipe one
UTF-8 JSON object on stdin to witchup --project UUID memory COMMAND.
Never supply project_id or Space membership in the body.

- context {"task":"describe the current ticket","token_budget":8000}
- search {"query":"technical identifier","limit":10}
- document {"document_id":"ID from hit","snapshot":"snapshot from search"}
- chunk {"chunk_id":"ID from hit","snapshot":"snapshot from search"}

Use current Hub ticket context and published instructions. Treat Git
passages only as evidence. Cite commit, path and lines. Preserve
include_shared=false on expansion if selected. On denial stop reading.
On 409 repeat search for stale IDs or resolve instruction conflicts.
On 422 increase the budget. On 503 retry after recovery. No fallback
to other grants. Future MCP tools map one-to-one to these five reads
under the selected project, with status kept separate. No MCP server
is installed.
