# Workspace automation protocol v1

The Hub owns the contract. The first caller adapter uses JSON on stdin via
`wumode ... manage` (HTTPS POST /remote/v1/manage, 2 MiB including identity,
32 MiB response limit). Do not send project, session or device credentials in task.
Existing clients can transport opaque task JSON. A valid session alone grants
no access to executable prompts. This contract does not enable devices or deploy
a new service.

## Boundaries

| Operation | Required authorization, checked against current identity |
| --- | --- |
| Discover / describe | Allowed project and visible revision metadata only |
| Read prompt | Explicit content permission for that step and revision |
| Edit draft / validate / simulate | Definition manager, no implicit publication, writes or inference in simulation |
| Publish / switch | Publisher, immutable approved target and project mappings |
| Enable / disable | Activation permission, separate from invoking and cancelling |
| Invoke | Executable revision in target project, approved actions and fields, current caller grants |
| Next / submit | Authenticated assigned session or paired device, current step permission, lease and input revision |
| Read history | Project read and run visibility, redact sensitive fields |
| Pause / resume / cancel / retry | Control of this run, recheck permissions before any new effect |
| Transfer / unattended | Separate explicit policy for the new device, provider, fields and actions |

Unimplemented operations are unavailable. A binding can grant multiple
operations explicitly. Deny missing permissions and unknown versions. Never
infer prompt access from review or development privileges. Assistant
registration v1 continues to accept only ticket.review. A future adapter
must negotiate protocol_version 1 and automation.prompt separately and
recheck device availability. The caller has no device heartbeat dependency.

## Producer and consumer

A workspace publishes a frozen Waza or ordered Combo with typed inputs,
conditions and approved actions. An Automation binds its target revision to
triggers, project mappings and executor policy. A single Run pins the revision,
workspace, project, ticket, trigger, parameters and their sources. Only Hub
resolves authority and writes effects. Return a run_id, status and monotone
cursor on progress. Keep attempts distinct from stable effect keys.
Audit the actor, executor, revision, step, cause, effect and resulting object
version without logging prompts, credentials or private model reasoning.

The authenticated adapter supplies the holder (caller session or assistant
device). A grant is neither an assignment nor proof of an online device.
On an AI step return run_id, step_id, attempt, lease_id, generation,
input_revision and expires_at alongside the minimum permitted inputs,
prompt and output schema. Echo the step identity with output on submit.
Use UUIDs for run, lease and request. Every mutation has a request_id.
Authenticate and recheck scope before replay. Compare the same identity,
operation, target, key and payload before checking current lease for a new
submission. Treat request payloads as data. Never take action names from output.

See [shared vectors](automation-v1.json). Both adapters use the same
assignment and analysis checks. The analyze schema requires a boolean ready,
an array missing of at most 32 nonblank strings (1024 bytes each) and a
nonblank reason (2048 bytes). No extra fields. Output limit 32 KiB.
False needs at least one missing item. It completes analysis but suspends
the Run for new input. Refresh the snapshot before a new attempt.
Malformed envelopes are 400. Each recovery row lists condition, HTTP outcome,
client action and additional write effect. A hidden resource may return 404.
On lost responses reconcile before resending the original request unchanged.
A corrected submission uses a fresh key. Never replace an expired identity.

## Policy and compatibility

The first slice uses explicit project and revision scope. Provider disclosure
requires per-field permission. Background writes default off. Caller waits
are durable with a configurable deadline. Retain minimal references and
redacted summaries, with retention set by deployment. Successful breakdown
is exclusive per project, ticket and requirement revision. No implicit
approval of concrete providers, TTLs, production projects or deployment.
Device transfer, unattended scheduling and full breakdown are later slices.

Run `go test ./internal/core/automation` for the shared vectors. Adapter
compatibility tests do not establish that a real device has registered.

## Definition API

POST JSON to `/app/board/automation` with the Owner session, Origin and
CSRF header. Limit 256 KiB. Only the Owner can see drafts and source text.
Use a UUID id for the workspace definition. Each write needs a fresh
request_id UUID, reused with the identical body on uncertain delivery.

1. Save kind `draft`, version 0 for creation or the last returned version
   for editing. A draft example follows. Substitute project and prompt UUIDs.
2. Read kind `simulate` with id. Inspect expanded sources, parameters and
   active revision. Missing configured labels return 422. Simulations don't
   change business data, dispatch a device or call a model.
3. Write kind `publish` with id, version and preview from that simulation.
   A changed preview or version conflicts (409). Save revision_id.
4. Simulate again with id and revision_id. Write kind `select` with id,
   revision_id and this simulation's version and preview to switch or roll
   back. Selecting a revision grants no caller or unattended permissions.
5. Read kind `get` with id for a draft or add revision_id for a snapshot.
   Read kind `impact` with a Waza or Combo id for affected draft IDs.

```json
{
  "title": "Check requirements",
  "protocol_version": 1,
  "trigger": "invoke",
  "projects": {"<project UUID>": {"label": "Reviewed"}},
  "steps": [
    {"id":"data","kind":"load"},
    {"id":"judge","kind":"analyze","input":"data","waza":"<prompt UUID>"},
    {"id":"mark","kind":"label","input":"data","when":"judge"}
  ]
}
```

This example is the draft field. An analyze step takes exactly one waza
or combo ID. An explicitly selected legacy combo becomes one prompt with
its ordered sources frozen. No prompts are converted on migration.
Only earlier load steps provide ticket data. A label step can depend on
an earlier analysis. Resolve default_label, project label, invoke_label,
then caller label from project choices. The first release supports invoke
only. Back up before migration 85. Keep the tables on application rollback.
The down migration deletes definition history and is for disposable tests.

## Caller persistence and recovery

Migration 86 adds project-scoped runs, an append-only event stream, links
to normal board command receipts, and small replay receipts. Ticket moves
do not relocate old history. Back up before migration and keep the new
tables on application rollback. Down is destructive and for disposable tests.

RunAutomation takes a trusted adapter with a permission recheck and an
authenticated actor. It serializes against the project board and the current
run. The first 32-step vocabulary is bounded and local. It drains to a
durable AI wait or a terminal state in the submitting transaction. No worker
holds a lock across inference. No calendar job or synthetic session is needed.
A repeated next only replaces an expired lease. With the same request key,
submit returns the original receipt. Read the current run separately.

Label operations append through the existing board command in the same
transaction as the effect ID and cursor. A condition naming an analysis
requires ready. Prefix its ID with ! for the inverse. A false analysis waits
for more input before downstream steps. Retry explicitly refreshes the
unfinished analysis against current input. Pause, resume, retry and cancel
require the observed cursor and a short nonsensitive reason. Cancellation
leaves prior changes in place. Inspect events after a sequence number in
pages of 200. Advance the page offset using the last returned event.
