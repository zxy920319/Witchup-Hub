---
name: witchup
description: Choose a Witchup project, check access, find the relevant skill or recover a connection. 用于项目选择、授权和恢复。
---
# Witchup

Choose the project from the user's intended outcome and checkout. Keep credentials private.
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

## Help and recovery

Run `witchup skill list` for bundled paths, digests and local status. Use
`witchup skill sync <name>` only when installation is requested. Installation
grants no access. Load only relevant installed entries, or open their guide
directly. For any request to continue work, handle a failed approach or judge delivery,
read the full witchup-tasks/guide.md before advising, even for non-code
work or a scenario without a ticket. If unavailable, say so and follow
published project instructions. For ideas use witchup-ideas,
retrospectives use witchup-review, Memory and Vault use witchup-memory,
and Desktop uses witchup-desktop. If a capability is absent, state the gap
and continue independent work. Never substitute another identity.

## Witchup Space charter

For projects using shared principles follow their current published instructions
and the charter procedure in witchup-memory. Each business guide includes the
access procedure so it can also be used alone.
