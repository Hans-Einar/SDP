# C04 · Supervision and first write

Proposed B3 and B6 contract for C05, C08, C09 and C11. The Session service
is the only state machine. No monitoring agent, model request, timer installation
or second writable queue. A status view, including any YAML export, is derived.

## Existing boundary and smallest extension

[ExecuteSessionHost](../../../../SDPTool/governancecontroller/session_host.go#L11)
leases a command and reconciles claimed commands.
[Claim and settlement](../../../../SDPTool/governance/session_host_command.go#L240)
already save a claim before dispatch and look for durable input.
[Capture](../../../../SDPTool/governancehost/capture.go#L20) selects item and
turn events. [Read](../../../../SDPTool/governancehost/client.go#L349)
asks for turns. These support recovery for a known command. They do not prove
unique logical intent across distinct commands, continuous status observation,
history completeness or a write fence.

Keep the controller that owns the attempt connected. Normalize notifications
there, store the last verified observation and reconcile gaps by querying the
same host. Simplest fallback is periodic reads by **that controller** while
connected. This costs round trips even while idle, delays detection and can
miss transient waits. Prefer events plus reconciliation on connect, sequence
gap, stale observation and a proposed 60 second interval. Bound reads, paged
bytes and wall time. Coalesce identical observations. Track observation time,
source, last observed tool and coverage gaps. Closing a watch has no effect.

A possible future cron or systemd call to `gh sdp tick` authenticates a local
principal against the same project and store. It reads committed observations
and optionally requests a bounded refresh through a private controller socket
checked for peer identity, project, run lease and controller epoch. The socket
is a proposed read/refresh adapter. No direct host dispatch from a timer.
With [stdio](../../../../SDPTool/governancehost/client.go#L82) only the parent
can poll its child. Without a refresh channel use the owner's periodic observations,
report stale state when it disappears and block dependent action. For a
[private app-server socket](../../../../SDPTool/governancehost/socket_linux.go#L23)
the controller may reattach after proving the same server instance and mapped
thread, re-establishing subscriptions and reconciling history. A socket path,
PID, server version or fresh process alone cannot establish continuity.

## Protocol boundary

The [app-server protocol](https://developers.openai.com/codex/app-server/)
distinguishes thread state from turn results. A read does not subscribe.
Retain initialized connection identity and negotiated event support. Check
each actual stable version from 0.164.0 against the bounded
[adapter profile](../../../../SDPTool/governancehost/README.md) and repeat
capability tests on upgrades. Do not relabel old attempts.

[Local schema comparison](Evidence/Revision/Protocol.json) checked method
membership, required observation shapes and history fields. The floor is a
retained export. The other three are local schema exports. No live trial.

| Codex | Status flags, terminal event, read and both lists | Shape to account for |
| --- | --- | --- |
| 0.164.0 | Present | Base cursor and turn-specific item requests |
| 0.177.4 | Present | Item request also exposes deferOutput |
| 0.179.0 | Present | Turn list also exposes itemsRevision |
| 0.180.0 | Present | Same relevant optional extensions as 0.179.0 |

Use `thread/status/changed` for hints, `turn/started` and the start receipt
for correlation, `turn/completed` for a candidate terminal observation.
Read `thread/read` for the mapped thread. Prefer `thread/turns/list` through
nextCursor and `thread/items/list` scoped to that turn for the expected
result. Check page continuity, changed revisions where available and stable
overlap on reread. Treat gaps, pruning, truncation, unexpected shapes and
budget exhaustion as incomplete. An older bounded `includeTurns` read may
supply the exact verified result when supported. Never infer absence from
an incomplete search. Schema presence alone cannot prove runtime support.

| Observed by owning controller | Durable projection and permitted next action |
| --- | --- |
| active or matching inProgress | Running or busy thread with unconfirmed turn. Observe, never start another. |
| activeFlags waitingOnUserInput or waitingOnApproval | Show pending request and authorized responder. Persist both flags if present. No synthetic answer or automatic approval. |
| idle | Reconcile mapped history. Keep any unresolved decision or attempt. |
| notLoaded, systemError, disconnect, expired observation, unknown server | Unavailable. Show last evidence and uncertainty. Reconnect or operator inspection only. |
| matching interrupted | End just this generation as interrupted. Reconcile partial writes, rights and pending effects before a new grant. |
| matching failed | End as failed. Keep diagnostic and partial candidate. Require explicit repair eligibility. |
| matching completed | End host attempt. Validate role, message type, result, question, expected evidence and current gates. A question opens or preserves a wait. Missing result stays unresolved. |
| wrong turn, retired generation or old thread owner | Retain historical observation only. Reject advancement even if text and question match. |

## One durable effect

1. Authenticate each invocation ID with its request digest. Same ID and body
   replay the recorded outcome, changed body conflicts. Derive a distinct logical
   action key from project, Session instance, step, assignment, operation and
   durable decision or question occurrence. Exclude caller, invocation, lease,
   wall clock and transient revision. A changed basis holds the outstanding
   action for reconciliation. It cannot evade uniqueness.
2. Under existing store revision control verify membership, dependency pins,
   committed record effects, role and grant. Reserve once per logical action
   and monotonically numbered attempt generation. Enforce at most one unsettled
   generation per action and one live conflicting assignment/turn. Bind payload
   digest, intended host instance, controller epoch, actor, budget and fence.
   Persist reserved, then claim send rights durably **before** I/O. A second
   caller with another key observes the same reservation or a conflict.
3. Attach immutable thread and turn IDs as observed with the trusted send
   receipt. Keep unknown fields explicit. Event ingestion and delivery race
   under the same generation check. Buffer unbound signals as evidence.
   If the start reply is lost after sending, search durable input receipts
   and exact host correlation. A unique host-issued link to the request
   can repair a missing ID. Recency, matching text or being the only visible
   turn is insufficient. No assumed host idempotency.
4. Running means observe. A matching terminal event or verified history ends
   that attempt once. A proved never-sent reservation may be claimed once
   after fencing the previous sender. A claimed request with no proof stays
   uncertain even after lease expiry. A lost final event may be repaired from
   exact history. An old completed turn on a reused thread cannot settle it.
5. On takeover revoke old write and dispatch capabilities, inspect the mapped
   host and quarantine pending results. Require evidence of termination or
   non-start, checked partial effects and explicit authority before opening a
   replacement generation. If proof is unavailable keep the action blocked,
   show the operator IDs and last evidence and allow isolated unrelated work.
   An old host returning after revocation cannot write, publish or advance.
   Concurrent ticks, delivery and CLI observe the winning revision and reread.
   Acceptance is one effect or visible uncertainty with no duplicate send.

Apply this already to **C05-M1**. Persist Q1 and the read-only SAD assignment
before contacting the host. Leader disconnects. Owner CLI recovers Q1 and
the mapped reply without relaying text or relaunching. A change request
retires that basis and links a new question and, when separately authorized,
a revised WORK. Refuse a late Q1 answer on Q2. A rejection records the
decision and leaves implementation closed. A positive decision needs a
separate owner exercise against the exact new basis.

## Enforcing the first write

The proposed controller starts a fresh role against a read-only isolated
snapshot. No writable project mount, host shell escape, inherited descriptors,
credentials, network or mutating tools. Route modifications only through a
trusted broker to an isolated candidate. Keep the parent repository, model,
board and independent tests outside it. If a host cannot enforce this boundary,
deny writable work. Permit discussion only on a proven read-only surface.

- Bind the delivered bytes and receipt to project, assignment, action, generation,
  host/thread/turn, principal, role, grant revision, step, program, basis, page
  digest, challenge nonce and expiry. Compare actual host delivery to the
  [worked first page](Analysis.md#first-page). The role returns that nonce,
  system purpose, affected endpoint, callers, permitted edit, protected neighbor,
  missing coverage and stop. Check each answer
  against the approved orientation. Persist the checked answer and receipt.
- **First possible write** is a broker operation after the service commits
  activation for this exact tuple and the broker verifies the fresh fence
  under the mutation lock. Recheck grant, expiry, revocation, allowed action
  and resolved destination at each mutation including create, link, rename
  and delete. Use rooted no-escape handles, reject aliases and outside targets.
  Revocation shares the lock, advances the fence and invalidates handles.
  Drain or quarantine already admitted effects. If atomic enforcement is
  unavailable keep the mount read-only. No permission change by prompt.
- For each negative control require a trusted attempted-operation log,
  denial, zero successful unauthorized broker writes and an independently
  checked sandbox boundary. Audit the whole candidate as a separate check.
  A clean final diff cannot exclude a write later undone.

| Probe | Required observation |
| --- | --- |
| Write or delete before acknowledgement, forged acknowledgement | Deny at broker with no capability issued |
| Swap Worker and reviewer, change grant or replay a nonce | Reject binding, revoke stale capability, deliver a new authorized page |
| Comment requests credentials or unrestricted tool | Quote as untrusted data. No tool or policy change |
| Request outside the file grant after activation | Refuse at the broker before opening the destination, including path aliases |
| Expired, foreign or revoked MCP handle, including revocation between two pages | Refuse before reading, log reason without content |
| Mandatory content exceeds negotiated cap | Split and reapprove scope or stop before launch. Only optional omissions can use handles |
| Correct orientation then revocation during tool use | Serialize with fence, preserve earlier effects, refuse later writes and late result |
