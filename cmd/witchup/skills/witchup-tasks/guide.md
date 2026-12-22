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

## Plan from the user's Goal

Goal is optional. A user can capture a ticket with just a title. When creating,
splitting or preparing a ticket, record the expected outcome in Goal when the
request or agreed scope makes it clear. Preserve the user's words and source.
For a child, describe its specific contribution to the parent goal. Reuse a
valid goal reference where appropriate. Keep the solution, steps, AC and
Definition of Done in the agent's plan. If the outcome is unclear, leave Goal empty.
Never invent requirements or overwrite an existing goal.

Reuse the description and Plan where needed. A single sentence can suffice.
Define scope and exclusions, the simplest viable solution and observable AC.
Inherit project requirements. The Definition of Done states what the user
can do and where to stop. Neither the plan nor passing its AC can override
the Goal. Verify as the agent by default. Preserve explicit human acceptance.

Before starting, check dependencies, grants and Delivery. For each material
gap identify the responsible party and next action. Distinguish required
access from a chosen method. Compare alternatives only when useful.

Example #138: "Modify my NAS image and return it to me." Reuse the attachment
flow. On the agreed deployment, read an authorized image, edit it and retrieve
the returned file with user-equivalent access. Record the deployed version,
environment and observed change. Attachment visibility alone proves neither
return nor personal acceptance. If retrieval fails, report the gap and fix it.
Stop once the round trip and agreed checks pass. Skip a general file manager.

## Review a proposed solution against the Goal

Use the original request and current decisions as the baseline. When available,
use ticket-rubric for readiness and hand only evidenced gaps and the smallest
correction back to write-ticket via ticket-workflow. Apply four questions
without adding scores, required fields or approvals. For a simple change,
report only material findings. Treat the proposal as a hypothesis.

- Correctness: could the plan pass its AC yet solve the wrong problem?
  Seeing an attachment does not prove the user can retrieve the edit.
- Completeness: trace each promised outcome to a check in the intended
  environment. Identify missing steps, access or proof.
- Necessity: remove an addition mentally. If nothing agreed breaks, defer
  independent features. A due date does not authorize a notification platform.
  Preserve necessary security checks, migrations and tests.
- Appropriateness: compare cost, risk, timing and reuse. Prefer an existing
  date picker when it fits. Explain why a new component is needed otherwise.

Changing an implementation within authority is fine. Reducing scope, lowering
standards, replacing agreed evidence, dropping human acceptance or waiving
a requirement needs an explicit user decision. "Continue" grants none of
these. Preserve the source, rationale and applicable version. Never invent
a reason or ask the owner to fill out a form to end work.

## Recheck changed requirements before merge or deployment

Compare the current Goal, scope, specs, AC, dependencies, environment and
deployment method with the previous snapshot and Delivery plan. Keep old
evidence. A wording-only edit needs a short rationale and no repeat tests.
Resolve material conflicts before the affected action. On context_changed,
read the differences before ack. Acknowledgment records review only.
Update affected Delivery targets within authority, then report the change,
reason, decision, affected evidence, responsible party and next step. Use
block if required. The board and the top-level latest_progress field of the
context response show the latest active report, outside the snapshot.
Treat reports as historical data, never as new authority.

Example #138: when merge-only becomes production use, keep the merge proof
and flag missing deployment and round-trip evidence before deploying. When
a mount changes to WebDAV, the agent rechecks access and file return on
the new path. Retain unaffected tests and any explicit owner checks.

## Work towards the requested outcome

Read Goal, acceptance and target environment before choosing a method. Separate
the required result from the attempted implementation. Verify the failure and
compare meaningful options against the same constraints. Proceed autonomously
where authorized. Pause only the affected action for missing authority, give
the user a recommendation and its cost, and keep independent work moving.

Name the concrete alternative and the condition that would make it usable.
For example, if a host mount fails, propose checking whether HTTPS WebDAV can reach the
dedicated NAS directory without new host privileges. Compare certificate,
credential and availability requirements. Keep volume identification, fail-closed
writes on disconnect, no local fallback and any personal acceptance. A merged PR
cannot prove production upload. Reconcile delivery plans when scope, method or
environment changes. If deployment is missing, record the gap and outstanding
test instead of declaring source-only delivery. A user stopping work is not a pass.

For incomplete meeting minutes, draft supported decisions now, label missing
sections, check authorized attendees and request only missing material. Offer a
redacted excerpt instead of access to a private drive. Do not send until recipients
and authorization are clear. A draft is not evidence of delivery.

## Creating a project

When asked to create a project, find a project_create=true entry in the
intended workspace before selecting a profile. Prefer the authorized Hub
project for workspace creation when several routes qualify. Resolve a
slug-only checkout against the Witchup Memory project registry. Confirm status.context.workspace_scopes["project:create"]
on that prefix. Send manage JSON with kind=create_project, fresh object_id
and request_id UUIDs, row_version=0, title, source (unique key matching
^[A-Z][A-Z0-9]{1,15}$) and summary. Keep the IDs for reconciliation.
Report the returned result. Creation grants no access to the new project.
Never retry a denied operation under a different identity.

## Hub

Use overview and history with {} for discovery. Prefer history with
{"object_id":"<uuid>","history_page":"index"} for revision metadata or
"revisions" for bodies. Pass context.next_before_revision as before_revision
until null. Use exact_revision for one version. For {"history_page":"sessions"}
pass next_after_session as after_session until null. Omit history_page only
for legacy full reads on small projects. On older Hubs without history_page,
use history with object_id for a single document and check its published
revision. Read current instructions,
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

Tickets and conversations are many-to-many. Review context and history first.
To explicitly continue one or more user-selected active or blocked tickets (individually) from another conversation on the same
authorized device and project binding, require claim and execution:start.
Use start with kind "continue_active" for in_progress or "continue_blocked" for blocked.
No prior block, handoff or response from the old chat is required. Supply execution_id from context's
continuable_execution_id, a summary explaining why, and the normal fresh
start fields. Recheck context and use only the new execution_id. Never guess a
session, silently take over, or switch devices. For your own blocked run use resume.

When asked to continue or close a ticket, do not require reopening the old
chat or pairing again just because the conversation changed. If an eligible
continuation fails, check deployed Hub and CLI versions, grants, assignment
and conflicts. Reproduce a mismatch with the documented workflow as a defect,
fix and test within existing authority, then resume the original task. Preserve
denials, revocations, temporary scope and personal confirmation requirements.

For project planning use overview and history. Check required scopes per operation.
Read context again after claim and after a handoff or retarget. Use block for
an actual blocker and ack after reviewing changed requirements. Submit complete
with evidence keyed by acceptance ID. For repository work verify pushed commits
and a merged PR on the effective target, then include merges with pr, head,
result and contribution. Read context again to verify completion. Keep local
desktop tickets in their original system until the owner migrates them.

At start and before completion inspect ticket.definition.goal and goal_reference.
If both are absent at start, consider the request once. An empty Goal alone
never blocks work. If the outcome is clear and you can edit the plan, record
it and refresh context before proceeding. Otherwise use the existing AC.
If neither a goal nor a reference applies, skip the goal-specific evidence.
For an explicit reference find the ancestor by ticket_id and verify applicability
and task_version. Reconcile a stale reference before claiming success. Compare
the actual user outcome against the current goal, including the contribution to
a referenced goal. A merge alone cannot prove a deployed outcome. If unmet or
unverified, report the gap and continue or block. Only after verification add
these strings to complete.evidence alongside AC entries, for leaves and groups:
goal.status = achieved, goal.result = observed outcome, goal.evidence = concrete
check and result, goal.gaps = remaining limitations or none. Preserve human gates.

Re-read the user's words independently of the solution. Check correctness
and completeness from the user's access path, then check necessity and
appropriateness against the actual changes. If every AC passes but the
edited file cannot be retrieved, report that failure, the responsible party
and next action. Repair and repeat the round trip or block. Never infer
usable output from a healthy service. Leave independent features out and
retain necessary security, migration and regression work.

On supported Hubs add goal.changes, goal.decisions and goal.references as
applicable. Record PRs and commits in merges. Distinguish not run, failed,
waived and owner-confirmed observations with sources. Read evidence.Outcomes
after completion and compare the recorded result with the submitted one.
For an AC with check, use a JSON string as its evidence value. Match method,
environment and version, bind session_id and snapshot_id from context, and
include result and evidence. Runtime needs the matching Delivery observation.
Use waived only for a matching owner exemption. Never self-approve mixed or
human checks. Keep plain evidence for ordinary AC.

Three explicit status changes are available on supported Hubs. Read current history
and context first. None of these operations verifies a PR, deployment or human acceptance.

- For status-only parent closure send complete kind=close_parent,
  ticket_id, snapshot_id, row_version, request_id and a summary. Omit execution_id
  and merges. Include goal evidence as above when applicable. Use ordinary complete
  for verified delivery. Every descendant must be done except an archived,
  cancelled leaf explicitly absorbed by a completed sibling. Verify the
  transfer and send evidence["consolidated.<source UUID>"] = "<sibling UUID>".
  The server compares the Goal and mandatory criteria (excluding IDs) with
  the sibling's completion snapshot and evidence. Never infer a transfer
  from titles or change cancellations to done. Verify parent_closures in history.
- When the owner explicitly asks to continue a specific done ticket or take
  over manual In progress work (本人), use manage kind=continue_work_preview
  with object_id, row_version and fresh request_id. Requires project:manage,
  claim and execution:start. A normal claim can return 409 in both cases.
  Check ticket_key and warnings. If context.ancestors is nonempty, show the
  affected titles, IDs and versions and obtain explicit consent to return
  those ancestors to In progress and make prior acceptance historical.
  Otherwise reuse the explicit request. Never self-authorize.
  Within 15 minutes in the same session send manage kind=continue_work with
  the same object_id and row_version, new request_id, source=context.preview,
  summary of the authorization and task={"ticket_key":"EXACT-KEY","owner_authorized":true}.
  Reconcile uncertain delivery via history with object_id (chat_continuations)
  and retry the identical request. Refresh a stale preview and review changes.
  Read context, verify assigned_to_caller and in_progress, skip claim and
  perform normal start with fresh workspace evidence. Verify the new execution.
  Do not move to Todo, open a duplicate or take over live work with this action.
- Only if the owner explicitly authorizes forced closure of this exact ticket in
  the current chat, use manage kind=force_close_preview with object_id, row_version
  and a fresh request_id. Requires project:manage and execution:complete. Check
  ticket_key, warnings and scope. No implicit cascade or external process stop.
  Then manage kind=force_close with the same object_id and row_version, fresh
  request_id, source=context.preview, summary containing the minimal authorization
  statement and task={"ticket_key":"EXACT-KEY","owner_authorized":true}.
  Never self-authorize or infer permission from a normal completion request.
  The preview binds the agent session and expires in 15 minutes. Review changed
  risks before retrying. Reconcile uncertain delivery with the original request.
  Check context and history with object_id for chat_closures or parent_closures.

Before completion reread context and verify actual evidence, tests and gaps.
Distinguish acceptance, merge and deployment. During outages preserve factual
progress and reconcile before retrying. Never claim new work offline.

## Delivery and release

Check manage {"kind":"delivery_status"} with read access. On supported Hubs
submit manage with kind=delivery, fresh request_id, row_version from Revision,
and task with Action, Tickets (UUID array), Version, Targets keyed by product.
Use Action=plan before completing code. With no extra delivery submit a
Reason and empty Targets. For a project template use an empty object as its
value. Record Commits and PRs. Use progress with Stage, Branch, Reason, Next
and Handler. Mark parent integration ready at Stage=parent without waiting
for complete. Include onward on the last merge for subsequent PRs to main,
and additional by product for other repositories. Each hop supplies PR,
Head, Target and Result. Never claim verified merges from progress alone.

Use Action=request for a new Release with Product, Version, Previous, Scope
and Tickets. Show actual changes, target, ticket list and any abandoned
changes before requesting batch approval. Check matching approvals first.
Do not release without authorization. Scope expansion needs new approval.
An owner may pause, waive remaining obligations or defer while permitting
completion. None authorizes release. For explicitly authorized in-scope
delivery, approve pending batches directly with approve-delivery on the
existing device and project. Requires project:manage, execution:report and
execution:complete, all tickets in progress assigned to this session.
Pass request_id, row_version from delivery_status, task with Release,
Product, Version, Environment (from Target), Scope, ordered Tickets exactly
as recorded, plus Evidence of authorization. Never override pause or expand
scope. Re-read Decision before proceeding. No web click is needed.
This exception applies only to release approval. Authorized sessions
can continue with Action=result, Release, Stage, Scope (actual step),
Included (confirmed ticket IDs) and Evidence. Record failed/unknown with
Reason and Next. Check the actual version and runtime, including invoking
an installed Skill. Report rollback without rewriting acceptance. Read back
the ledger and report per-repository PR and main proof, per-product stages,
checks, missing items, next steps and owners. Check all remaining acceptance
conditions separately. See api/delivery.zh-CN.md in Witchup Hub.

## Large task publications

If context lists body_bytes instead of body, read every referenced
instruction and spec before work. Pipe JSON to the same witchup context
command with kind=publication, ticket_id, snapshot_id, object_id (document
id) and offset=0. Use context.next as the next offset until null. Each page
has up to 16384 Unicode characters. Resume on the same snapshot and offset.
Concatenate body without separators and verify UTF-8 length and SHA-256
against the original reference. Never substitute a newer publication.
On 404 refresh context and compare versions. Do not silently skip missing
requirements. The 512 KiB snapshot budget still applies to metadata.

## Moving an existing ticket or subtree

For a same-project move, read history and context. Use manage kind=task,
object_id, current row_version, a fresh request_id and only
`{"Move":true,"Parent":"<destination UUID>"}` in task. Use null for root.
Omit Title, Tags, Plan, State and other edit fields. The subtree, assignments,
execution IDs and history stay together. Read history to verify parent_id.
On context_changed, review the new ancestors, requirements and target,
then ack the new snapshot for your own execution before continuing.

## Reopening completed ancestors through chat

For a new child or a parent-only move, send manage kind=task normally. On HTTP 409 with
Ancestors and Preview, show the child title and ID, destination and every affected
title, ID and version. Explain that those tasks return to in progress
and prior acceptance becomes historical. Wait for explicit owner consent
for that exact change. Silence, standing instructions and consent for a
different action do not count. Never approve your own request.

Only after consent, reuse the same session, request_id, object_id and
task. Add task.Reopen mapping ancestor IDs to versions, top-level source
equal to Preview and summary containing a brief faithful confirmation
(maximum 1024 UTF-8 bytes). Do not include private conversation or secrets.
A conflict requires a new preview and confirmation. On uncertain delivery
reconcile history by child object_id, then retry the identical payload
and key if needed. Check reopen_confirmations for actor, session, server
time, child and ancestor versions. This is a trusted plan:write agent's
attestation, not independent identity proof. It grants no other authority.
