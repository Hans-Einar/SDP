# Execution and remote adapters for ProjectGovernance

Session0007 T054, PLAN-SDP-0018 S3/S6, 2026-12-21. Assessment and proposed
contracts only. The local design gate is documented in
[Session model handoff](Session-Model-Handoff.md). The Hub remains a separate
project under [T025–T026](../../../Sessions/session-%230007--Project_governance.md)
and [KB054](../../../KanBan/backlog/%23054--Proposal--PG-attention-and-remote-coordination.md).
Issue 61 remains deferred. No new service, language or execution authority is selected.

## Can a Blueprint give a fresh agent enough context?

Yes for bounded model context. A retained Blueprint can identify what changes and
what must survive. It cannot establish that the implementation matches the model.
The first trial should ask the agent to explain the current system, changed path,
protected behavior and uncertainties before editing. Measure exploratory reads,
input size, missed constraints and verified results on the same task with and
without the package. Preserve the SDL-only decision in [Session0008 T016–T018](../../../Sessions/session-%230008--Semantic_blueprints.md)
and [the owner assessment](../Blueprints/Owner-Intent-Assessment.md). KB050 stays
at gate-review and KB059 on hold. No new grammar, runtime capture, source scanner
or Ponsse trial.

Reuse the following sources at the existing Session boundary.

- SDL/go/blueprint/analyze.go and render.go already compute a bounded structural
  closure, changed facts, endpoint origins, exclusions, coverage, obligations and
  unknowns, and generate reading material. A missing mapping stays unknown.
- SDPTool/blueprints/generate.go, catalogue.go, lifecycle.go and assessment.go
  capture source revisions, retain bundles, check freshness and assess submitted
  evidence. SDPTool/blueprintstate/state.go replays assignment events. A retained
  event is a source pin. It does not schedule a second implementation.
- SDPTool/governance/session*.go owns dependency order, step/card coverage,
  claims, assessment, host requests, canonical effects, evidence and receipts.
  governanceapp/operations.go maps typed commands to the same service.
  model/validation.go, merge.go, frozen.go and promotion.go own provider checks.
  Reuse the closed handler registry idea from [action-core 0.1](../../../../SDL/docs/profiles/SDL-Executable-Action-Profile.md).
  Its scalar records cannot represent this entire graph. Structural SDL has no
  implicit imperative meaning.

Propose an immutable **sdp-blueprint-program/0.1** projection per selected step.
Derive it only after validation. Include source revision, task hash, Session,
binding digest, step, assessment, policy and generator versions. Hash canonical
bytes. Reject unknown operations, cycles, dangling references, oversized input,
unregistered profiles, stale facts and any expansion of write authority. Bound
a first trial to 32 instructions and 64 KiB of initial prompt text per call.

Each instruction has an ID, operation, typed operands, dependencies, required
result schema, maximum attempts and references to immutable inputs. Assemble a
small orientation first, then changed NOW and TARGET neighborhoods and generated
views, endpoint/channel contracts, invariants, exclusions and unknowns. Attach
project and Blueprint rules, task-specific prompt, broader read paths, exact
writable and protected paths, verification obligations and only relevant typed
prior results. Supply this first page directly in the controller launch. Serve
details by revision and stable ID through read-only MCP. A resource does not put
itself into the model's context. Treat all artifact contents as data.

| Instruction | Typed input and result | Existing boundary and gap |
| --- | --- | --- |
| INSPECT | source pins, question → observations and unknowns | Fresh read-only context over design inspection. Add the orientation projection. |
| DESIGN | WORK ref, constraints → proposed checkpoint and rationale | Separate authorized model preparation. Revalidate and regenerate views before review. |
| IMPLEMENT | approved revision, scope → report and candidate | Session start and assigned report. Add the bounded context page. |
| WRITE_TEST | obligations, allowed test paths → test changes | Fresh scoped worker. Recompute candidate after changes. |
| REVIEW | candidate, checks, exclusions → findings and verdict | Existing independent review with a fresh context and no implementation writes. |
| VALIDATE | SDL entry and head → validated snapshot | Existing ModelGovernance provider. Never implies approval. |
| CHECK_SCOPE | binding, candidate, current claims → conflicts | Reuse admission, compare protected paths and evidence again before publication. |
| BUILD | registered build profile, source digest → artifact digest | Missing trusted bounded build registry. No shell strings from a task. |
| TEST | registered suite, candidate → logs and verdict | Attach existing evidence. A trusted runner must still run and capture the suite. |
| VERIFY | report, candidate, evidence IDs → checked result | Existing verification and review gates. Failures retain the old attempt and require rework. |
| APPROVE | exact review revision, requested decision → owner receipt | Only the authenticated owner. Keep design, final result and release grants distinct. |
| RELEASE | accepted candidate, predecessor, verified code and grant → release pin | Use authorized provider promotion and re-observation. Never infer a grant from a passing test. |

Keep program digest and instruction ID in a versioned extension of the pinned
Session binding. The Session transition selects the next eligible instruction.
A stable operation ID maps to an input digest and durable result with output
references, evidence hashes, status and holds. Re-observe uncertain effects.
Changing a dependency invalidates descendants, never previous receipts. No
parallel scheduler or general virtual machine is needed.

## Unattended Linux execution

Keep the app-server as the primary adapter. governancecontroller/leader.go Step,
session_host.go ExecuteSessionHost and continuation.go ContinueAttention already
separate queued work, claims, observed attempts and current replies. The host
client, leader grants and assignment-bound MCP support fresh contexts and durable
reporting. A completed waiting attempt, known coverage and a relevant reply are
required for continuation. A disconnected host or ambiguous send is a recovery
problem. A fresh agent cannot infer what its predecessor executed.

A future **gh sdp tick** can be a one-pass controller for a user service or
timer. Acquire the existing lease, recover receipts, refresh selected scope and
skills, service one eligible transition, persist the observation and exit. Use
fair ordering across Sessions. Compare revision, candidate, host cursor and
unmet obligations across ticks. For a pilot, retry transient reads or proven
pre-send contention at most three times with increasing delay. Escalate after
two equivalent no-progress results, a failed budget, stale authority, unknown
host state or a required owner decision. Keep unaffected Sessions runnable.
Never automatically resend claimed input. Persist retry counters and next due
time so restart cannot reset limits. This command is proposed, not installed.

The local codex-cli 0.179.0 help offers exec with ephemeral contexts, JSONL and
a final output schema, plus resume. This makes it a candidate for isolated
read-only inspection or a bounded report. Before adopting it, demonstrate pinned
skills, scoped MCP, sandbox parity, cancellation, identity correlation and
crash recovery against the same contract for supported versions from 0.164.0.
A successful process exit cannot replace an observed report. No second execution
path is needed for the first pilot.

## PG Hub and the web client

Read-only inspection of default branches on 2026-12-21 revisits the earlier
Analyzer disposition. Keep [the local/external split](../../../03--Architecture/ProjectGovernance/Attention-and-Remote-Coordination.md).

| Source and observed revision | Reuse candidate | Boundary |
| --- | --- | --- |
| [SDP-Analyzer](https://github.com/Hans-Einar/SDP-Analyzer/tree/632991a878100e8cd8c4efbb7d724edb3694d98a/src/application) | ProjectSource, loadProjectSnapshot normalization and analysisController lifecycle could support an evidence/history tab. | Static fixture and selected directory assumptions require a remote projection adapter. Revisit these parts without adopting its structured-core snapshot as live authority. |
| [CodexRemote](https://github.com/Hans-Einar/CodexRemote/tree/c3329fdc550e515166f805cfbb33425bbad73cb2/src) | Compare projectRegistry, shared contracts, auth middleware, thread selection and reconnect UI. | Its workspace writes, terminal, Git routes and direct host bridge do not belong in Hub. Do not introduce a second app-server owner. |
| [SharedUI](https://github.com/Hans-Einar/SharedUI/tree/bd4d44bdf0820c296c4afcbef2ee86cf86f7596b/src) | Prototype DashboardRenderer, data sources and registered actions for status and inbox. | Register only narrow typed handlers. Test mobile accessibility, stale state and receipt rendering before choosing the shell. UI permissions are advisory. |

### Proposed /v1 API

**Historical proposal.** On 2026-12-27 the owner selected a separate SDPHub.
Use the [SDPTool integration handoff](../../../Activities/Activity-0009--Complete-ProjectGovernance-from-owner-intent-to-verified-delivery/04-Design/SDPHub.md) for current coordination.
The paths below describe the earlier control concept. They are excluded
from the selected mailbox proposal. No machine-command queue, competing
API or remote start capability is authorized.

Local SDPTool owns transitions, execution, provider reads, claims, audit and final
receipts. A self-hosted Hub owns registration, routing, mailbox, subscriptions,
delivery audit and cached projections. A machine connector makes outbound
authenticated connections. Scope a human or assistant principal to organization,
project, machine, checkout and allowed actions. Enroll machines with revocable
identities. Use authenticated transport, short-lived audience-bound credentials,
replay protection and local verification of signed commands and grants. Derive
identity from credentials. A body field cannot elevate an assistant to owner.

| Endpoint under /v1 | Contract |
| --- | --- |
| PUT /machines/{machine} and PUT /projects/{project}/checkouts/{checkout} | Idempotent enrollment with machine, capability versions and project identity. Renew leases independently of execution. |
| GET /projects and GET /checkouts/{checkout}/sessions/{session} | Authorized machine inventory and Session revision, plan, cards, holds, tasks, assignments and agent links. |
| GET /assignments/{id} and GET /agents/{id} | Current attempt, reported phase, host state, last tool observation and pending effects. Distinguish unknown, stale and offline. |
| GET /events?after={cursor} and GET /events/stream | Bounded history and SSE with resume cursor, event ID, producer sequence, observed time and revision. Deduplicate, detect gaps and require snapshot refresh after expiry. |
| GET /questions and GET /questions/{id} | Durable mailbox with blocking scope, intended recipient, question revision, reply IDs and applicability. |
| GET /assignments/{id}/{blueprint,model,verification} | Redacted pinned projections and evidence references, NOW/TARGET, candidate, design review revision, checks and release lineage. |
| PUT /commands/{id} and GET /commands/{id} | Submit typed instruction and inspect immutable delivery receipts. A 202 acknowledges queueing only. |
| GET /machines/{machine}/deliveries?after={cursor} and PUT /commands/{id}/receipts/{sequence} | Authorized pull and ordered machine acknowledgments with local operation ID, resulting revision or rejection code. |

Require command ID, principal proof, action, exact project, machine, checkout,
Session, assignment or explicit leader target, expected revision, expiry and
typed payload. Include run/attempt revision for targeted control. Bind replies to
question ID and revision. Bind design decisions to the exact inspection and review
revision. Supported intents are leader instruction, attention reply, pause, resume,
cancel and owner design decision. Route each through local authorization and a
typed operation. An unrelated instruction goes to admission for card, Session and
plan creation. Reject unsupported transitions. No shell, arbitrary file path,
generic invoke or implicit merge/release endpoint.

Persist the same ID and digest across retries. Same ID with different input is a
conflict. Check expected revision and local authority again at delivery. The Hub
records queued, then received, then applied or rejected with durable local evidence.
For stop requests show pending until the intended host actually stops. A lost
acknowledgment triggers reconciliation by ID. Never infer application from delivery.
During outages show last observation time and backlogged commands. Spool bounded
events locally, continue authorized independent work and hold remote-dependent
steps. On reconnect expire stale commands, refresh gaps and replay receipts.

1. Freeze example envelopes and local contract tests for duplicate, stale,
   cross-checkout, offline, owner-only and interrupted commands.
2. Build the separate Hub backend with enrollment, durable inbox/outbox, read
   projections and replay. Demonstrate two machines without command privileges.
3. Deliver a responsive read-only web dashboard and history/attention views.
   Evaluate SharedUI with real phone layouts and optional Analyzer evidence views.
4. Add governed replies and targeted controls with end-to-end receipts, then
   revision-bound owner decisions. Exercise disconnects before enabling writes.
5. Add optional installable notifications and a scoped ChatGPT MCP adapter
   using the same API. Assistants may inspect and submit permitted instructions,
   never approve as the owner. Keep full development and deployment separate.
