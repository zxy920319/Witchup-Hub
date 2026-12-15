---
name: witchup
description: Use Witchup Hub, Vault and Memory on Windows for authorized project planning, tickets, progress, evidence, device access and Vault requests. 用于 Witchup 项目、待办、授权和无界面操作。
---

# Witchup

Use witchup.exe in the native Codex session. Never request, print or copy
credentials, protected files or owner approval codes.

## Device and project

Run `witchup projects` to discover local slots. Check live
`witchup --project <uuid> status` and keep that prefix on commands.
For a separate device use `witchup --device <device-uuid> projects` and
`witchup --device <device-uuid> --project <uuid> status`. Keep both flags.
For an existing default profile use `witchup status`. Verify project_id,
device_id, unified_device, expiry, project_scopes and workspace_scopes.
Resolve ambiguous targets before writes. Do not silently switch profiles.

Reuse valid device consent across chats. Check each project and product
separately. Stop on denial, expiry or revocation. Only for requested onboarding
run `witchup connect https://<hub-host> <branch>` in the checkout. The owner
verifies the local fingerprint and selects projects and scopes in Hub.
Vault and Memory are opt-in. Never self-approve or re-pair on reuse.
If redemption was interrupted, check for orphan devices with the owner first.

## Hub

Use overview and history with {} for discovery. Use history with
{"object_id":"<uuid>"} for published revisions. Read current instructions,
specs, parent constraints, dependencies and context. Respect direct work
without inventing tickets. For planning changes verify operation-specific
permissions, use a fresh request_id and read back the object and parent.

Pass one JSON object on stdin. For context provide ticket_id. For claim include
the same ticket_id plus snapshot_id and row_version from context and a fresh
request_id UUID. Claim only establishes assignment. Use start with updated
row_version, a new request_id and a nonempty workspace_report after checking
the workspace. Confirm the active execution before modifying files. Use report
with ticket_id, snapshot_id, execution_id, current row_version, summary and a
new request_id. Progress does not close work. Retry uncertain writes with the
original ID and payload. On conflict reread context. On revoked access stop.

For project planning use overview and history. Check required scopes per operation.
Read context again after claim and after a handoff or retarget. Use block for
an actual blocker and ack after reviewing changed requirements. Submit complete
with evidence keyed by acceptance ID. For repository work verify pushed commits
and a merged PR on the effective target, then include merges with pr, head,
result and contribution. Read context again to verify completion. Keep local
desktop tickets in their original system until the owner migrates them.

Before completion reread context and verify actual evidence, tests and gaps.
Distinguish acceptance, merge and deployment. During outages preserve factual
progress and reconcile before retrying. Never claim new work offline.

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

Run witchup projects and select the authorized project UUID. Keep any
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
