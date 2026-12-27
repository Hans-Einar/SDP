# SDPTool integration handoff for SDPHub

**Review proposal 1 · 2026-12-27 · Activity 0009 · C04-M3 · KB-SDP-054**

[Owner review](../Revision.md) · [Synthetic exchanges](Evidence/SDPHub/Examples.json) · [Local PG design](Design.md) · [Acceptance](../06-Verification/Acceptance.md#closure-evidence)

**Decision requested from both maintainers.** Agree on the field names,
actor boundaries and examples below before implementing interoperability.
The owner selected an optional, separate SDPHub with its own mailbox.
GitHub hosts this document. Mail delivery has no GitHub dependency.
No connector command, grant, new PG capability or deployment is delivered here.

| Fact | Sole authority |
| --- | --- |
| Project mailbox, message bodies, immutable thread history, request handling, audience, delivery and private read positions | SDPHub, including its authenticated API, SharedUI client and simulated SDPTool client. One mailbox per Hub project, usable without PG. |
| Local registration, device credential access, checkout binding, connection observations, outbound transport and bounded retry | SDPTool. No message history or second inbox in any checkout. |
| Run, attention, checked local input, report processing, admission, execution and evidence | Existing PG service and trusted controller. No required Hub account, discovery, DNS, credential access or synchronization on the standalone path. |
| Exact design approval, grant expansion, exceptions, pilot permission and final acceptance | Owner through the applicable independent gates. A delivered, read or resolved request grants none of these. |

## Compatibility basis

Inspected SDP [d00c88a](https://github.com/Hans-Einar/SDP/commit/d00c88a0574237a705589099f78f7dd0a0bad716),
the [revised mailbox concept](https://github.com/Hans-Einar/SDP/blob/5ccd07b0390f400472424ee70f306606b0e1803a/docs/SDPHub/SDPHub-Mailbox-Concept.md)
and SDPHub `design/mailbox-mvp` at **`1c755576391af142830128b6b96a4bd51402ac64`**.
The other maintainer confirmed the local revision. No Hub remote was available.
Resolve each path below with `git show 1c755576391af142830128b6b96a4bd51402ac64:<path>`
in that repository. Do not substitute a moving branch.

| SDPHub path at that commit | Meaning |
| --- | --- |
| `SDP/04--Design/SDPTool.md` | Maintainer proposal for commands, pairing, grants, replay and PG suggestions |
| `SDP/04--Design/README.md` | Hub-owned proposed v1 routes, events, fields and errors |
| `SDP/Verification/M1.md` | Local single-project SQLite demo with browser sessions only. Pairing, device grants, event feed and PG are absent. |
| `hub/store_test.go` and `hub/web/browser.mjs` | M1 fixtures for that local subset only. No shared interoperability result. |

Use the Hub's proposed v1 as the **single wire target**. This handoff
maps it to SDPTool and identifies gaps. SDPTool owns its CLI output.
SDPHub owns HTTP revisions. The parties must pin an agreed Hub revision and
the [review-1 examples](Evidence/SDPHub/Examples.json) at this document's
commit before claiming compatibility. Any field marked proposed below is
a request to the Hub maintainer, never an implicit extension to a closed
message. Reject unsupported required fields or operations. Negotiate a new
profile for incompatible changes and keep outstanding operations pinned.

## SDPTool command boundary

Future syntax, following the installed command order.

```sh
gh sdp hub connect --url https://hub.example.org --project pA
gh sdp hub status --json
gh sdp hub disconnect
gh sdp ./worktree/SDP hub status --json
```

Use [RunWithInput and cliCommands](../../../../SDPTool/cli.go#L19).
The optional leading path selects the **local** root or SDP area, default
`.`. The required `--project` on connect names only an opaque **Hub**
project. [Discovery](../../../../SDPTool/discovery.go#L59) resolves the
physical directory or direct SDP child. Refuse incomplete or ambiguous
installations. A name-derived inventory ID is unsuitable as a trust key.
Register `hub` once, keep `./hub` available as a local path and protect
both `url` and `project` as value-taking options in
[outputArguments](../../../../SDPTool/output_arguments.go#L11). Check wrapper
and direct binary parity. The inspected CLI has no `hub` command.

Follow [SDPTool ownership](../../../../SDPTool/README.md#architecture-and-operation-ownership).
A typed connector service accepts Connect, Status and Disconnect with the
resolved project and trusted caller. The adapter handles flags, prompts
and output. No internal CLI parsing, new generic Invoke grant or extra
MCP tools. Only the registration owner can pair or remove a binding.
Authorized readers get redacted local status. Require interactive owner
confirmation even with `--json`. Never take a secret on the command line.

### CLI field agreement

Use the Hub maintainer's `sdp-hub/1` examples for machine output. One
UTF-8 object on stdout with `--json`, human prompts on a protected terminal
and redacted diagnostics on stderr. Use the command-specific argument
error hook for recognized Hub requests. Global CLI failures before routing
keep their existing framing. Never serialize a raw transport response.

| Fields | Agreed interpretation proposed for SDPTool |
| --- | --- |
| `schema, operation, state` | `sdp-hub/1`, `connect / status / disconnect`, case-sensitive state below. Separate from HTTP v1 and local PG schema versions. |
| `hub, project, device, grant` | Opaque IDs only when linked. Map `hubId → hub`, selected route project → `project`, `deviceId → device`, `grantId → grant`. No bearer data. |
| `capabilities, lastKnown` | Effective intersection with Hub version, grant and local selection. Empty effective list when unusable. Optional last observed scopes are historical. |
| `lastSuccess, stale, pending` | UTC time of last verified exchange or null, observation staleness and nonnegative count of unresolved outbound records. Reads do not refresh time. |
| `gap, discarded` | Proposed additive local fields. Sticky observed delivery gap and count discarded on disconnect. A zero queue can coexist with a gap. |
| `localCredential, serverRevocation` | `removed` only after deletion, otherwise `removal-pending`. `confirmed` requires server proof, otherwise `unconfirmed`. Local disablement is immediate. |
| `code, retryable` | Stable refusal code and retry advice, no secret or message content. Exit 1 for refused action, failed exchange or partial disconnect. A completed local inspection exits 0 even when it reports offline. |

| Observation | Output |
| --- | --- |
| No prior enrollment | `unlinked`. No discovery of a Hub, key lookup, binding creation or network. |
| Successful connect | `linked`. Repeating the same authorized connect inspects the existing grant. |
| Fresh verified reachability | `online`. Status reads cached facts only. Show the time, never imply continuous connectivity. |
| Failed contact or expired observation | `offline` with `stale=true`. Trial freshness window 120 seconds. An unknown clock or missing evidence is stale. |
| Changed identity, missing base version or mandatory capability | `incompatible`. Disable exchange. A failed first connect returns `refused` without installing a binding. Missing optional PG scopes disable only those features. |
| Confirmed revoked grant | `revoked`. Fence immediately and suppress retries. A timeout or transient authentication error cannot prove revocation. |
| Local disconnect | `disconnected` with the two revocation fields retained in a private tombstone. No automatic reconnect. |

Revocation, incompatibility and local disablement take precedence over a
cached online observation. An expired observation permits only an authorized
refresh before further delivery. Use the [status examples](Evidence/SDPHub/Examples.json)
for each state, including a disconnected client with unconfirmed revocation.

## Pairing, ownership and recovery

1. On explicit connect verify the HTTPS origin, reject redirects and URL
   credentials, compare Hub identity and negotiate v1 before any data
   exchange. A Hub administrator selects the project. Confirm the verified
   Hub and project ID/name, local root, device, audience and scopes on
   both sides. Use the administrator's authenticated selection to
   bootstrap pairing. The administrator authorizes creation for that
   project before any project metadata is returned to the device.
   No anonymous project directory. Never pair by folder name.
2. Assign a private random registration for this user, verified Git common
   directory and filesystem identity plus the selected project within it.
   Bind each authorized worktree separately by worktree identity and
   physical project root. Use a separate opaque checkout alias even before
   PG adoption. If PG exists bind the alias to the actual store `checkoutId`
   after verification. A copied config, replacement, ambiguous move or
   independent clone must enroll afresh. Two enrolled worktrees of A see
   one conversation. Separate clone A2 needs another registration. Project
   B with the same basename has no access. Branch changes never retarget a reply.
3. Persist binding metadata only in private per-user application state.
   Keep the device key and revocable credential in protected OS storage.
   Refuse insecure fallback. Use a protected device proof and single-use
   challenge with a five-minute lifetime as proposed by Hub. Bind Hub,
   project, registration, key, device, authorized principal, scopes and
   audience. Never expose proof material through Git, diagnostics or history.
   Initial scope is at most `mail.read` and `mail.send` for the selected
   audience. `pg.project` and `pg.proposals` each require separate opt-in.
4. On disconnect atomically stop scheduling, invalidate the binding epoch
   and fence delayed responses before attempting bounded remote revocation.
   Report the pending count before discarding payloads and cursors. Keep
   non-content outcome and gap metadata. Delete credentials even when
   offline. If deletion fails, remain disabled. A Hub admin can revoke
   independently. Previously committed Hub history survives. Re-enrollment
   always creates a new epoch and empty queues, even for the same project.
   Repeating disconnect without a live binding is a local no-op that
   preserves any unconfirmed outcome. Switching Hub or project requires
   explicit disconnect and new confirmation.
   Never transfer an old action, key, callback or cursor into a new binding.

### Wire comparison and proposed completions

Paths use `P = /v1/projects/{project}` and `M = P/mailbox`. Every mutation
carries `operationId`. The peer specifies the semantics but leaves several
JSON names open. Those names in the examples are provisional until agreed.

| Peer surface | Mapping and remaining decision |
| --- | --- |
| `GET /v1/identity` | Use `hubId, versions, capabilities`. Propose string `v1`. Check origin and identity on reattach. `GET /v1/projects` only for an authorized principal. |
| `POST P/pairings` | Propose `registrationId, deviceId, devicePublicKey, requestedScopes` and response `pairingId, project, projectName, challenge, expiresAt`. Return project metadata only in an authorized pairing ceremony. Verify the matching challenge in both trusted UIs. |
| `POST P/pairings/{id}/approve` and `/complete` | Administrator supplies `approvedScopes`. Device supplies fresh protected `proof`. Propose `grantId, deviceId, scopes` on completion. Credentials travel only through protected handling. Use different IDs for create, approve and complete. Reserve peer replay example `p1` for complete. |
| `GET P/grants/{g}` and `POST P/grants/{g}/revoke` | Holder or administrator reads `grantId, state, scopes`. Recheck current authorization even on retry. Confirm revocation by matching receipt or authorized inspection. |
| `GET M/context`, `/threads`, `/threads/{id}/messages` and `/messages/{id}` | Optional authorized reads. Preserve server audience, thread, message, reply links and snapshot. Context `workspace, activity, session, branch, commit, work, plan, card, run, attempt, blueprintDigest, changeRequest` is optional discussion metadata. No local authority. |
| `POST M/messages` | Keep `kind, to, body` and `subject` for new threads or `thread, replyTo, request` for answers. Derive sender on Hub. Request ID is the opening message ID. Retain receipt `operationId, project, thread, message, event, seq, status` and optional `requestRevision`. |
| `POST M/messages/{id}/delivery`, `/threads/{id}/read`, `/requests/{id}/transitions` | Hub clients only in this slice. Delivery is recipient-specific. `through, displayToken` advance private reads. `action, expectedRevision` and transition details govern communication only. SDPTool never marks read by polling. |
| `POST M/projections` | Peer proposes source, reviewed fields and basis. Propose `source:{registrationId,checkoutId,runId,kind,nativeId}, basisRef, to, fields`. Use `pg.project`. Source includes the native checkout UUID for PG. Question creates one thread message and request. Report/status create informational messages only. Deduplicate by source as well as operation. |
| `GET M/events?after={opaqueCursor}` | Preserve `schema=sdp-mailbox/1, project, seq, id, operationId, actor, recordedAt, type, thread, data`. Propose `events,nextCursor` page. Only an explicit authenticated suggestion may emit proposed `pg.proposed` under `pg.proposals`. A normal `message.sent` never does. |
| Outcome for a suggestion | Propose the same projection route with `kind=proposal-outcome` and stable `nativeId=proposalId`. Use `fields.thread, proposalId, result` and one authorized `receiptRef` or safe `code`. Hub records `pg.observed` or `pg.refused`. No second status API. |

Use the peer's strict JSON limits of 32 KiB per command, 8 KiB per
body, 160 subject characters, 16 recipients and 50 records per page.
Reject duplicate keys, unexpected fields, invalid encoding or path-shaped IDs.
Use `code, correlationId, retryable` for proposed v1 errors. Handle 401
by stopping for authentication, 403 by refusing the prohibited action,
404 by disclosing nothing about hidden resources, 409 by distinguishing
`operation_conflict` from `stale_revision`, 410 by authorized snapshot
refresh, 422 by correcting the input and 503 by bounded retry. Never use
the M1 local browser cookie or its smaller error shape for device access.

## Local PG mapping

No new PG writer. Use typed calls inside the trusted process. Keep the
[controller contract](../../../../SDPTool/governancecontroller/README.md#pgl3-c3-durable-attention),
[attention definitions](../../../../SDPTool/governance/schema.json),
[inbox schemas](../../../../SDPTool/governance/inbox.schema.json) and
[coordination view](../../../../SDPTool/governance/coordination.schema.json)
as local types. Do not deserialize an external message into a PG command.

| Local operation | Allowlisted source and boundary |
| --- | --- |
| [Service.Coordination](../../../../SDPTool/governance/coordination.go#L64), [ReadSession](../../../../SDPTool/governance/session.go#L721) | Read status, hold category and observation time. Use the exact coordination revision as a status snapshot key per run. Keep project, Session instance, step and grant mapping locally. A controller heartbeat is a separate observation. |
| [Transition](../../../../SDPTool/governance/run.go#L282) with `report`, [ReportInbox](../../../../SDPTool/governance/inbox.go#L37) | The verifying transition's `operationId` is the report ID. Forward only an approved summary, reported revision and coverage. No automatic forwarding of `text`, assignment outcome, conditions or evidence paths. |
| [AcknowledgeReport](../../../../SDPTool/governance/report_acknowledgement.go#L47) | Controller-only processing with its own operation ID and inspected revision/generation. Inbox v1 has no acknowledgement. v2 separates it. Reading mail cannot trigger this. |
| [RequestAttention](../../../../SDPTool/governance/attention.go#L190), [AttentionInbox](../../../../SDPTool/governance/attention.go#L341) | `question.id` equals the request operation UUID. Forward a reviewed prompt, allowed option labels and IDs, and blocking flag. Keep source `basis, inputRevision, raisedRevision, attemptId` and observed generation. Unshared questions remain local. |
| [ReplyAttention and WithdrawAttention](../../../../SDPTool/governance/attention.go#L251) | Controller-only distinct disposition operation UUIDs. Project the outcome category if selected. Existing caller attribution alone does not authenticate a human. Never withdraw from Hub. |
| [OwnerSession](../../../../SDPTool/governance/session_owner.go#L329), [DecideSessionDesign](../../../../SDPTool/governance/session_design_decision.go#L38), [DisposeSession](../../../../SDPTool/governance/session_disposition.go#L488) | Remain separate local decisions. A deliberately shared receipt reference is read-only. Messages cannot accept a design, complete work, change cards, advance a Session, start a turn or release a model. |

**Correlation.** Resolve `basisRef` to an immutable private mapping under
the full binding and checkout. Include PG `projectRef`, store `checkoutId`,
run and selection, Session instance/step and prepared assignment ID when
present, attempt and generation, question/report ID, input revision,
question basis, selected model/task pins, branch observation, exact commit
and relevant dirty-input digest. Use [InspectAssignments](../../../../SDPTool/governance/preparation.go#L317)
only for an actual prepared identity. [Run.Assignment](../../../../SDPTool/governance/types.go#L124)
is a scope value. Do not invent an ID or send its paths. Preserve local
source, delivery, proposal and disposition operation IDs separately.
Missing or ambiguous required mappings disable action. Share only the
agreed source IDs and opaque reference after audience and policy review.
Exclude raw transcripts, credentials, tools, full diffs, private reasoning
and attachments. A changed audience requires a new sharing decision.

**Exchange.** On an explicitly enabled link, a bounded outbound pass
in the existing controller observes committed local reports and status
first. A future opted-in question path uses the same adapter. Run only
at an authorized sync opportunity while the controller is present.
The connector service handles explicit pairing and disconnect even without
PG. There is no mandatory background process. When absent, status ages.
No ordinary CLI, MCP, install, recovery or closure step waits on this path.
The [local supervision loop](Supervision.md) keeps its own host connection.
No monitoring agent, listening endpoint, remote shell or direct file edits.

- Persist selected redacted outbound data and stable IDs **before sending**.
  Partition the private spool by Hub, project, registration, device, principal,
  epoch and checkout target. Limit it to 100 items, 1 MiB total and 24 hours,
  whichever binds first. Back off with bounded time and attempts. Recheck
  current grant, audience and target on retry. Never spool approvals.
  On quota, retention or storage failure, expose a pending count and gap,
  stop further export for that scope and permit normal local work. If state
  cannot be read show unknown, never a false zero. Require fresh selection
  to recover a gap. Preserve the local source of record.
- Authenticate and authorize before receipt lookup. Within Hub, project
  and principal bind `operationId` to method, resource, normalized payload
  and preconditions. Identical retry recovers the same receipt even after
  loss. Changed intent conflicts. Deduplicate a projection independently
  by immutable source tuple. An identical source under a new operation
  returns the existing message reference. Different content conflicts.
  For pairing completion repeat `p1` only with proof for the identical
  binding. Proof renewal is transport authentication, outside intent
  equality. A consumed challenge cannot authorize another grant.
- Keep `queued`, Hub `committed`, recipient `delivered`, private `read`
  and PG `locally-applied / rejected / uncertain` independent. Persist
  outcomes before advancing each project/principal/scope/filter cursor.
  One reader per authorized subscription routes to exact checkouts.
  Missing or out-of-order pages require reconciliation. Never infer loss
  from sequence gaps hidden by filtering. On 410 refresh the authorized
  snapshot at a stable watermark. If unresolved proposals cannot be
  recovered, expose a gap and require inspection before resuming.

### One answer, two authority levels

1. The Hub authenticates the human independently from the receiving
   device. An ordinary answer stays discussion. Only an explicit human
   suggestion, authorized in the original project, audience and thread,
   may yield a typed `pg.proposed` event. Require a Hub-issued proposal
   ID and authenticated actor reference. Fetch the referenced message
   under the original grant. Never trust a supplied sender label.
2. In the first proposal phase require local controller inspection and
   **fresh local owner input**. No scripted stdin. Resolve the exact
   local question, compare the original source, branch, assignment, input
   revision, generation and basis, and require current `open / known / current`
   status, coverage and rights. Re-read on drift. A changed selected
   branch, basis or expired authority refuses the old suggestion. Keep the
   conversation visible. The consultation cannot unblock a different task.
3. Only an authorized local answer uses `AttentionDisposition` plus separate
   `OwnerAttentionInput` from the trusted controller. The service rechecks
   the exact question under lock. Save a stable local operation UUID before
   applying and bind the resulting receipt to the proposal. A simultaneous
   local answer may win. Map already resolved to rejection, wrong basis
   to stale and missing human rights to unauthorized. Preserve both messages.
   If acknowledgement is lost inspect the exact operation and question
   reply before reporting an outcome. Unresolved evidence stays uncertain.
   Never synthesize a new operation from a retry. A recorded answer still
   needs the ordinary continuation gates.
4. **Later direct remote reply** requires separately approved, verifiable
   human authorization for one unexpired question, action, audience,
   checkout and basis, bound to the exact reply and operation. Verify
   authentication, delegation, revocation and replay locally at the
   mutation boundary. No human credential is derived from a device grant.
   The present [local input type](../../../../SDPTool/governance/attention.go#L65)
   cannot establish this. Leave remote application disabled until the
   local trust boundary, model and end-to-end trial are reviewed.

## Shared examples and verification order

The [synthetic cases](Evidence/SDPHub/Examples.json) are non-executable.
The two histories are independent. `g1` only pairs for mail. `g2` represents
a different enrollment with both optional scopes. No example authorizes
upgrading a grant. Protected fields are placeholders. Local-only inputs
and the receipt excerpt never go on the wire. The CLI snapshots are
independent observations, not a single timeline. The proposal event is
a separate human action after the ordinary message. Its creation route
remains a Hub decision. Do not infer it from message text.

| Case | Request → expected response |
| --- | --- |
| Pair | `p0` requests mail scopes on pA, admin approves, `p1` completes and returns `g1`. Drop response and repeat `p1`. Exactly the same grant. |
| Inspect | `gh sdp hub status --json` returns `unlinked` with zero pending on a fresh machine. The offline example retains one pending and no usable scopes. |
| Question | `q1` exports one selected blocking question on basis `b1`. Receipt `m1/t1/e1`. Identical retry returns the original receipt. Changed content is 409. |
| Reply | Human Bea answers `m1` with `s2`. Message `m2` exists independently. An explicit suggestion `pr1` plus fresh local owner choice can result in `attention.reply` and an opaque receipt `rc1`. |
| Negative branches | Local answer first, branch change or unauthorized suggestion yields one safe rejection and no second effect. Unrelated B cannot see A. Unknown local outcome prevents resubmission. |

**Before M2** agree on pairing bootstrap and proof transport, proposal
event creation, scope names, safe errors, snapshot watermark and fixture
revision. SDPHub supplies its simulated client with two device identities,
two projects, virtual time and response loss against the Hub-owned HTTP
profile. SDPTool's future fake Hub serves the same agreed responses,
including expiry, invalid versions, wrong project, conflicting retry,
lost receipt and revocation. Exchange redacted operation counts and
fixture hashes. A mismatch blocks only that feature.

| Future proof | Required observations |
| --- | --- |
| Clean standalone | In a disposable install and empty profile observe startup, discovery, plans, model check, local report, blocking question, unrelated task, local answer, recovery and closure via CLI/MCP. Unlinked status is local. Instrument adapter creation, DNS, dial, credential access and Hub writes. Require zero Hub activity and no mailbox files. Positive control with explicit pairing exercises instrumentation. |
| Identity | Two authorized worktrees share thread t1 with distinct target IDs. Enroll another clone separately. Deny project B, including after copying config or reusing a basename. |
| Outage and capacity | Drop transport, fill and expire the spool, observe stale time and gap. Complete a local answer. The remaining real unanswered question blocks only its dependents. |
| Race | Race local reply, proposal retry and branch switch. Recover the winner's exact receipt or show uncertainty. Verify one applicable reply at most and no retargeting. |
| Disconnect | Revoke online and offline, drop the revoke receipt, return an in-flight result and relink elsewhere. No old queue, cursor or action crosses epochs. History survives. |
| Remote Steering | In a separately approved live environment use two authenticated clients on distinct devices, an actual linked controller and the selected PG build. Show exact commit versus dirty inputs, authorized reply, reconnect, same receipt, stale and wrong-principal refusal and uninterrupted local control. Record versions, identities, operation IDs, redacted evidence and owner disposition. |

C05-M1 remains independent of SDPHub. No additional implementation Session
is selected. Optional deployment and the mandatory PGF9/X12 disposition
are separate. M1, simulated clients, a mailbox and local confirmation alone
cannot close remote Steering. Require the live evidence or explicit owner
transfer with named successor, accountable recipient, risk and resume
condition. No such transfer is recorded.

## What was checked in this review

Compared the three peer documents at the local Hub pin. Matched all five
example CLI records on their supplied fields, checked six local status
states, source and reply correlation, operation IDs and refusal branches.
Validated the synthetic AttentionRequest and AttentionDisposition against
the local JSON Schema and checked each included Result field. The receipt
excerpt omits the Run and is intentionally incomplete. The examples file
has SHA-256 `8250339dcdd6f71ee0764e4bc858f36effdea6a221c8214aa8a06c8dc5e85c3d`.
No shared HTTP schema is approved. No device enrollment, runtime
integration, outage experiment or live Steering trial took place.
