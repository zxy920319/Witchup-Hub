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

Check the requested device, execution, expiry and scope of the specific
desktop delegation. A Hub or Vault grant does not authorize Desktop. Verify
installed client support and the current project contract before using
`witchup desktop`. Do not infer completion from an offer, a receipt or a
cancel request. Reconcile the original attempt before retrying. Do not repeat
a one-shot action, change devices or claim an external process has stopped
without evidence. Report unavailable capabilities and proceed with independent
work within scope.
