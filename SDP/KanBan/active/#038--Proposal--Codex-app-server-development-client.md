# SDP development client using Codex app-server

| Field | Value |
| --- | --- |
| id | KB-SDP-038 |
| project | SDP |
| type | Proposal |
| CardState | ready |
| created | 2026-09-28T15:10:13.034937+00:00 |
| source | Owner conversation 2026-09-28: register app-server-based system development and assess SDPTool MCP |
| next_review | Native SAD handoff, actual owner review, concurrent claims and promotion recovery |
| tags | codex, app-server, client, MCP, supervision, blueprints, observability |
| Systems | SDPTOOL |
| PlanId | PLAN-SDP-0018 |

## Current study entry point

[PLAN-SDP-0007 — shared StudyPlan](../../02--Requirements/RoutineGovernance/StudyPlan.md)
now coordinates governance, SDPTool MCP and Codex app-server research. It links
the existing RGS1 results and owns the result register for subsequent studies.
The selected studies and PGD1 design are complete. PLAN-SDP-0018 now owns the
delivered PGI1/PGI2 increments and remaining PGI3–PGI5; the full client capability remains open. Reuse the
existing study results before selecting additional study work. Earlier RGS1 work remains delivered under
PLAN-SDP-0006; this link does not reopen that completed plan.

## Owner intent

Explore using Codex app-server to develop systems with Codex through an
SDP-aware client. The owner needs coherent project dialogue, bounded assignments
and visible work state, including agent roles, skills, MCP activity and the
position in the work tree. A right-side panel is one presentation option, not
the whole capability. Preserve the ability to use ChatGPT Pro authentication.

The owner normally talks to Steering/Project Manager. A fresh Master coordinates
each bounded task, with Worker, independent Reviewer and appropriate Verifier
children. Carry forward the role clarification in the
[RGS1 study](../../02--Requirements/RoutineGovernance/Study.md); do not make the
project-facing conversation responsible for remembering every execution detail.

The initial request authorized backlog registration. The later PGD1 and PGI1
selections are recorded below; they do not authorize a Codex fork, account
configuration or automatic agent delegation.

## Proposed responsibility split

Recommendation: keep both app-server and an SDPTool MCP adapter, serving different
purposes. These are proposed boundaries, not delivered interfaces.

| Component | Responsibility |
| --- | --- |
| Codex app-server | Agent conversations/threads, model execution, authentication, host approvals and activity events |
| SDPTool core | Project discovery, current process/model context, selected work and validated routine/evidence operations as those capabilities are implemented |
| SDPTool MCP adapter | Let Codex agents query that context and invoke bounded SDPTool operations; reuse the same core as CLI |
| SDP-aware client | Owner dialogue, project/task navigation, role/thread association, observation and decision presentation |

App-server is the interface our client uses to operate Codex. SDPTool MCP is the
interface Codex agents use to access SDP. Neither replaces the other. A client
may also use an appropriate SDPTool snapshot/event API directly; it need not
pretend to be an agent or route every UI read through a model/MCP call.

Do not duplicate business rules in the client or MCP adapter. Keep durable SDP
routine/task identities separate from Codex thread/session identities. Link them
explicitly so replacement sessions and retries preserve the same work history.
MCP availability alone does not enforce procedure compliance or intercept arbitrary
shell/filesystem changes; retain RGS1's measured host-integration boundaries.

## Initial investigation and candidate scope

- Compare a separate Kitty observer, a small Codex TUI extension and a custom
  app-server client. Select presentation after a bounded prototype; do not assume
  a permanent Codex fork is necessary.
- Demonstrate project-facing supervision handing a bounded task to a fresh Master,
  with explicit context/blueprint references, child work and returned evidence.
  Respect actual host nesting/concurrency limits; a role tree need not map to
  unlimited recursively spawned agents.
- Correlate observed tool/agent events with SDP-owned plan, milestone, routine and
  gate state. Codex conversational plan completion is not SDP acceptance.
- Distinguish available skills, explicit invocation/loading and declared task use;
  unknown activation stays unknown. Separate available MCP tools from active calls
  and their results. Do not label instruction compliance as directly observed.
- Establish connection/session ownership and recovery. Do not assume passive
  attachment to an arbitrary running TUI, safe multi-client control or reliable
  event replay without testing the selected app-server version.
- Reuse Codex-managed ChatGPT sign-in for subscription access. Verify the active
  auth mode and applicable usage limits. Do not silently fall back to separately
  billed API-key use. Client/server transport authentication is a separate concern.
- Keep private project context scoped to the selected project and avoid exposing
  credentials, complete transcripts or unnecessary source material in the monitor.

## Existing findings and boundaries

[Official app-server documentation](https://learn.chatgpt.com/docs/app-server)
describes ChatGPT-managed authentication as well as API-key authentication, and
agent/tool event interfaces. ChatGPT Pro can be used; app-server does not require
switching to API-key billing. Applicable subscription limits still apply; see
[pricing](https://learn.chatgpt.com/docs/pricing). This records documentation checked
on 2026-09-28, not a tested local app-server session or account configuration.

[RGS1 Evidence E11](../../02--Requirements/RoutineGovernance/Evidence.md#e11--codex-panel-follow-up)
records existing Codex inspection commands and the limits of the panel inquiry.
The SDL assignment compiler, generic SDP routine engine and client proposed here
must not be described as existing functionality.

## Relationships and next action

- [KB-SDP-036](../backlog/%23036--Proposal--Request-routines-and-process-control.md) owns request
  routing, routine selection and entry guidance.
- [KB-SDP-037](../backlog/%23037--Proposal--Observable-routine-state-machine.md) owns durable
  routine execution, MCP-facing process operations and observation contracts.
  This card owns the Codex client/integration experience and consumes those
  contracts; it does not create a second workflow engine or duplicate MCP project.
- [KB-SDP-031](../completed/%23031--Study--SDL-assignment-bundles-and-blueprints.md)
  and planned [BP2](../../04--Design/SDPTool/Blueprints/Plan.md) own assignment context
  and blueprint design. Do not activate BP2 merely by linking it.

Next action: select a proportionate DesignPlan or bounded investigation together
with KB036/037, resolving presentation and lifecycle ownership. No new software
System or source directory is adopted by this registration.

A selected pilot should prove one small end-to-end assignment: context resolution,
supervision-to-Master handoff, permitted child execution/review, visible evidence
and a correct return disposition. Include scope escalation, stale candidate,
disconnection/reconnect, restart and missing-routine cases. Demonstrate actual
ChatGPT sign-in and telemetry without manufacturing owner approvals. A UI mock or
successful MCP connection alone does not complete the capability.

## Worklog and revisions

| Time (RFC3339) | Actor / event | Work, finding or decision | Evidence / remaining work |
| --- | --- | --- | --- |
| 2026-09-28T15:10:13.034937+00:00 | codex; EVT-KB-SDP-000215 | Registered the requested app-server client investigation and complementary SDPTool MCP boundary | Backlog only; plan, prototype and implementation unselected |

2026-09-28T15:20:29.600210+00:00: EVT-KB-SDP-000219 — linked the shared StudyPlan and result index; remaining research planned, CardState unchanged.

2026-09-28T21:31:58.382764+00:00: EVT-KB-SDP-000222 — owner starts RGS2 studies; backlog -> active/in-progress, implementation remains unselected.

2026-09-28T21:40:44.055216+00:00: EVT-KB-SDP-000225 — RGS2-C-M1 [app-server study](../../02--Requirements/RoutineGovernance/AppServer-Study.md) delivered with generated-schema evidence; report independently reviewed, synthesis/closeout continues.

## RGS2 study outcome

[PLAN-SDP-0007](../../02--Requirements/RoutineGovernance/StudyPlan.md) is complete.
Its result register links the governance, MCP, app-server and synthesis reports.
[Independent review and verification](../../02--Requirements/RoutineGovernance/RGS2-Verification.md)
support study delivery, not implemented runtime/client behavior. The recommended
next action is selection of the bounded DesignPlan described in
[Synthesis.md](../../02--Requirements/RoutineGovernance/Synthesis.md).

This card was active/in-progress during the authorized studies and now returns
to backlog because its proposed capability is not implemented. The completed
study plan remains linked as evidence; no implementation plan is activated here.

2026-09-28T21:42:41.640062+00:00: EVT-KB-SDP-000228 — selected RGS2 research complete; active/in-progress -> backlog for unimplemented capability, with concrete study results and next-plan brief.

## Ecosystem modeling outcome — 2026-09-29

[PLAN-SDP-0008](../../03--Architecture/Ecosystems/Plan.md) adds a [bounded CodexClient architecture](../../SDL/ProjectGovernance/CodexClient/README.md) and registered SDL model. It applies RGS2 findings as proposed responsibilities and illustrative contracts. The implementation remains unselected; this backlog card remains open. Select a bounded DesignPlan against the shared catalog rather than creating a rival process engine.

## Session proposal — 2026-09-30

[KB042](../backlog/%23042--Proposal--Goal-oriented-sessions-and-roadmaps.md) and
[proposed SDL Session](../../Sessions/session-%230001--SDL_expansion.md).

Client should capture submitted/steered prompts and completed visible final responses with thread/turn/item identity; preserve reconnect deduplication and distinguish observed activity from routine compliance.

EVT-KB-SDP-000245: Existing CardState and execution selection unchanged.

## ProjectGovernance workstream — 2026-10-03

The owner prioritizes starting this card and asks which capabilities should
precede it. Owner scope: ProjectGovernance covers method, methodology and tooling
for collaboration between the owner and Codex agents, including KB036/037/042/043.
Another agent is progressing ModelGovernance; it retains model artifact, revision,
checkpoint, merge and promotion ownership. This work references that contract
without taking over its implementation.

[Session 0007](../../Sessions/session-%230007--Project_governance.md) records the
assessment, recommended route and per-turn continuity for this goal. Reuse RGS2
instead of repeating the broad study. Recommendation: first design the minimum
KB036 routing contract with KB037 durable run/transition state and KB042 Session
identity; then exercise it through one bounded KB038 client workflow. The client
supplies the controlled request/capture surface, while SDPTool owns shared process
rules. Full completion of KB036 is not a prerequisite to starting client work.
Capture reliable activity identity/timing in the pilot so KB043 can later derive
its timeline; the complete timeline renderer is not an entry dependency.

The initial pilot can use explicit assignment/context/evidence references without
waiting for ModelGovernance, KB050 semantic blueprints or KB040's full KanBan TUI.
The shared DesignPlan is the next proposed bounded step. This turn delivers
dependency analysis, not a client implementation or activation of all five cards.
CardState remains backlog; PLAN-SDP-0007 remains completed study evidence until a
successor plan is actually registered.

2026-10-03T09:19:45.269241+00:00: EVT-KB-SDP-000286 — Record owner ProjectGovernance scope, KB038 priority and Session0007 dependency assessment; backlog state retained during preparation of the shared design.

2026-10-03T21:05:00.519753+00:00: EVT-KB-SDP-000287 — Owner continues Session0007 S2; activate bounded PGD1 design under [PLAN-SDP-0017](../../04--Design/SDPTool/ProjectGovernance/Plan.md). Related capability cards remain backlog.

## PGD1 shared design delivery — 2026-10-03

[Session 0007](../../Sessions/session-%230007--Project_governance.md) T002 records
the owner-selected design continuation. [PGD1 contract](../../04--Design/SDPTool/ProjectGovernance/Design.md)
and its acceptance cases now specify the minimum routing/run/Session/client
boundary. [PLAN-SDP-0018](../../05--Implementation/SDPTool/ProjectGovernance/Plan.md)
is the planned implementation handoff. Codex 0.160.0 schema export was inspected;
no live client, routine enforcement or integrated model execution is delivered.
The shared pilot covers a bounded contribution; broader card acceptance remains
open. ModelGovernance continues independently.

2026-10-03T21:14:27.153979+00:00: EVT-KB-SDP-000288 — PGD1 design delivered; return KB038 from in-progress to backlog for planned PGI implementation, preserving the completed design and unimplemented capability.

2026-10-06T01:27:08.375276+00:00: EVT-KB-SDP-000304 — PGI1-M1 core implementation started; Session0007 T003 records scope.

## PGI1 core and CLI delivery — 2026-10-06

[PGI1 evidence](../../05--Implementation/SDPTool/ProjectGovernance/Evidence-PGI1.md)
records read-only context/routing, explicit checkout binding, pinned Maintenance
runs, guarded transitions, durable receipts and restart tests through the compiled
CLI. Full SDPTool race tests and vet pass; the application schema matches 21
observed request/result captures. Project records and unrelated fixture edits are
preserved. No live Codex/MCP client, automatic Session capture, evidence completion
or independent product review is claimed.

At the PGI1 handoff, active/ready referred to the next PGI2 adapter
increment in the active plan. The complete capability card remains open. Related
KB036/037/042/043 retain their broader backlog scope; no ModelGovernance work is
absorbed. Session0007 T003/T004 records the interrupted/resumed implementation and
the host's Git restriction.

2026-10-06T01:55:03.342761+00:00: EVT-KB-SDP-000305 — in-progress -> ready at PGI1 delivery/handoff; PGI2 adapters are next, broader client scope remains open.

2026-10-07T06:52:01.769803+00:00: EVT-KB-SDP-000310 — Owner resumes Session0007; PGI2-M1 adapters and protocol negotiation selected, ready -> in-progress. PGI3–PGI5 remain planned.


## PGI2 adapter delivery — 2026-10-07

[PGI2 evidence](../../05--Implementation/SDPTool/ProjectGovernance/Evidence-PGI2.md)
records thin MCP/controller adapters, launch-bound authority, durable observed
attempts and bounded capture/reconciliation. Full isolated SDPTool race/vet and
24 observed wire-schema cases pass. Real Codex 0.160.1 initializes with ChatGPT
mode and discovers MCP tools through SDK v1.8.0 / protocol 2025-11-25 in an idle
ephemeral thread. No model turn, automatic journal publication or independent
integrated review is claimed. KB038 is ready for PGI3; the complete capability
remains open. Session0007 T006 records owner input, outcome and remaining gaps.

2026-10-07T07:24:37.995561+00:00: EVT-KB-SDP-000312 — PGI2-M1 delivered; in-progress -> ready for PGI3, broader client scope remains open.

2026-10-07T20:52:13.773912+00:00: EVT-KB-SDP-000313 — PGI3 selected by owner continuation; in-progress in isolated clone. Shared-workspace publication is unavailable under current filesystem permissions.


## PGI3 implementation checkpoint — 2026-10-07

[PGI3-M1-C1](../../05--Implementation/SDPTool/ProjectGovernance/Evidence-PGI3-C1.md)
implements durable dispatch and terminal control for existing covered Maintenance.
Final full race/vet, 28 application wire and four host RPC schema cases pass;
compiled owner workflow and recovery use a recorded fake host. The real probe exits
with EOF before initialization. Live task/steering/recovery and native role evidence
remain unavailable; ambiguous unmapped input cannot be resubmitted. Keep in-progress
for those remaining PGI3 obligations. All changes and T007 Session upkeep are in
the isolated clone; the shared worktree has not been updated under current permissions.

2026-10-07T21:09:17.833653+00:00: EVT-PM-SDP-000149 — PGI3 candidate checkpoint recorded; CardState stays in-progress. No delivery/acceptance transition.


## PGI3-C2 live checkpoint — 2026-10-08

[Live evidence](../../05--Implementation/SDPTool/ProjectGovernance/Evidence-PGI3-C2.md)
records actual managed-account execution and steering, observer closure,
interruption/recovery, a replacement attempt and exact lost-response correlation
without resubmission. Full Go race/vet and schema checks pass. Actual MCP reporting
requires approval under the unchanged never policy; the requested owner interaction
choice is unanswered. PGI3 remains in-progress for that runtime gap and executing-turn
reattachment/provenance obligations, with PGI4/PGI5 planned. Session0007 T008 and the
persistent ProjectGovernance worktree contain this checkpoint. Shared-history
integration must reconcile the recorded C1 event-ID collisions; no merge is claimed.
Broader KB036/037/042/043 remain separate; no ModelGovernance prerequisite is added.

2026-10-07T22:07:07.491506+00:00: EVT-KB-SDP-000315 — PGI3-C2 live checkpoint recorded; in-progress retained for actual approval interaction and remaining recovery/provenance work. PGI3 is not delivered; broader card remains open.


## PGI3-C3 explicit interaction — 2026-10-08

[Checkpoint evidence](../../05--Implementation/SDPTool/ProjectGovernance/Evidence-PGI3-C3.md)
records the owner-selected explicit MCP approval flow. The actual final-binary
trial presents one exact request, records its test-driver answer, observes closure
and reports to verifying through MCP. Default never remains; ask is explicit and
per request. Scope/CAS guards and lock contention regressions pass. PGI3 remains
in-progress for executing-turn reattachment and applicable provenance; PGI4/PGI5
are planned. Broader KB036/037/042/043 remain separate and unchanged. Session0007
T009 records the continuation and preserves the separate ModelGovernance workstream.

2026-10-07T23:07:29.127244+00:00: EVT-KB-SDP-000316 — PGI3-C3 actual approval/report checkpoint verified; in-progress retained for remaining PGI3 runtime obligations. No full milestone acceptance.

### 2026-10-08 — PGI3-C4 executing-turn checkpoint

EVT-KB-SDP-000318: PGI3-C4 checkpoint verified with original agent capability and same turn; next is applicable role/skill/context provenance. No full PGI3 acceptance.
[Evidence](../../05--Implementation/SDPTool/ProjectGovernance/Evidence-PGI3-C4.md)
records graceful and abrupt loss, same-host/turn reattachment, steering, approved
report and preserved exclusions. CardState remains in-progress. Skill/native role
provenance, PGI4 publication and PGI5 independent verification remain unfinished.

### 2026-10-09 — PGI3-C5 launch provenance checkpoint

EVT-KB-SDP-000319: PGI3-C5 actual context and skill availability snapshot verified; use remains unobserved. Card stays in-progress for remaining PGI3 and PGI4/PGI5.
[Evidence](../../05--Implementation/SDPTool/ProjectGovernance/Evidence-PGI3-C5.md)
records the actual skill-enabled fixture, host context, matching local digests and
offline projection. Skill availability is not invocation or compliance. Native
hierarchy and independent review remain unverified. An initial fixture exclusion
refused dot-prefixed paths; the fixture preserves discovery links separately without
changing the assignment contract. Any wider hidden-path contract change remains
outside this increment. CardState remains in-progress; no full pilot acceptance.

### 2026-10-09 — PGI3-C6 explicit skill checkpoint

EVT-KB-SDP-000320: PGI3-C6 actual explicit skill Maintenance and response-loss recovery pass; procedural compliance is not inferred. PGI3 native mapping and PGI4/PGI5 remain open.
[Evidence](../../05--Implementation/SDPTool/ProjectGovernance/Evidence-PGI3-C6.md)
retains final-binary Maintenance and deliberately lost response scenarios. Explicit
project-local selection and host-message identity are verified, with local hashes
and exact correlation. No native child/reviewer or procedural compliance is claimed.
CardState remains in-progress. Next: resolve applicable native mapping under current
host rules, then PGI4 candidate-bound evidence and checked publication; PGI5 still
owns independent integrated verification.

### 2026-10-09 — owner usability and development-trial correction

The owner reports that documents and agent-run verification do not provide enough
understanding of the emerging PG workflow to judge whether it fits their intent.
Prioritize a locally runnable owner trial and feedback loop before further feature
expansion. This is a concrete product-learning need, not a claim that the existing
technical evidence is invalid or that the owner has accepted the current workflow.

Prepare a release-independent candidate with explicit source/binary identity,
isolated project/state, readable controls and retained raw results. A dedicated
PG lab is recommended first; the existing sdui_widget_lab is a later real-consumer
trial after selecting a bounded task with its current owner. Reuse current PG
commands; do not introduce another governance core or assume a GUI exists.

KB-SDP-053 in the separate blueprint workstream owns the proposed shared action
catalogue/invoke contract and general consumer development testing. Coordinate by
contract reference; this PG trial does not implement that proposal, modify XFMD or
change installed gh-sdp/SDPTool. Owner observations must distinguish implementation
bugs, unsuitable workflow choices and newly clarified requirements, and drive a
plan/design correction before the next larger increment.

Owner disposition: dedicated PG lab first; test both work overview and actual
collaboration. Prepared at `/home/warloc/git/pg_lab` using pinned C6 engine sources
and a separate readable trial adapter. [Procedure](../../05--Implementation/SDPTool/ProjectGovernance/Owner-Trials.md)
and [evidence](../../05--Implementation/SDPTool/ProjectGovernance/Evidence-PGI3-U1.md)
distinguish preparation checks from the still-pending owner/model trial. CardState
remains in-progress; this is a concrete feedback checkpoint, not completed PG scope.

2026-10-09T10:02:29.063036+00:00: EVT-KB-SDP-000326 — Owner prioritizes local PG overview/interaction trial and feedback before feature expansion; dedicated lab prepared with pinned C6 engine. Owner experience remains pending.

2026-10-10: Owner Session0007 T014 prioritizes [KB052](%23052--Change--Project-Leader-and-SAD-orchestration.md)
after reported lab use. PLAN-SDP-0018 retains existing PGI evidence gaps and adds
PGL increments. PGL1 registered-work inspection is delivered; new Project Leader/SAD
orchestration owns the next route. No owner acceptance or full PGI closure is implied.


2026-10-24, T035 / EVT-KB-SDP-000404: [PGI4-C1 evidence and rework](../../05--Implementation/SDPTool/ProjectGovernance/Evidence-PGI4-C1.md)
implements exact candidate capture, attributed artifact receipts, current/historical
applicability and controller-only failed-evidence rework. Final full SDPTool race/vet,
30 wire schemas and the compiled pg_lab pass/fault/fail/rework/restore trial pass.
The original C8 native state and all 43 baseline regular files remain preserved.
Same Session continues; old agent capability is revoked on rework. No attachment
establishes independent review, and completion/publication remain unavailable.
CardState stays in-progress. Next: retained review/publication contract and evidence,
with SAD/owner, parallel/active-host/capacity and integrated verification still open.
Backlog/onHold reviewed; no Blueprint restart, Ponsse, hub, merge or release selected.


2026-10-24, T036 / EVT-KB-SDP-000406: [PGI4-C2 review evidence](../../05--Implementation/SDPTool/ProjectGovernance/Evidence-PGI4-C2.md)
delivers observed fresh-context read-only review of exact candidate/test evidence,
structured results, current qualification and strict original-turn recovery. Final
full race/vet, 24 schemas and actual gpt-6-astra/high positive/negative lab reviews
pass. The reviewer identified the deliberate separator defect; its finding returned
the same test Session to ready through C1 rework. Original C8 state and 51 baseline
regular files remain preserved. No independent review of the PG implementation,
owner acceptance or native child hierarchy is inferred. CardState remains in-progress.
Next: checked canonical publication/recovery and review-result leader delivery;
retain SAD/owner, parallel/active-host/capacity and independent integrated gates.
Backlog/onHold reviewed without changing SDL-only, Blueprint, Ponsse or hub scope.


### T037 — PGI4-C3 checked result publication and coordination

Delivered bounded canonical publication with durable intent and exact crash/retry/
conflict handling. Review/publication facts are exposed through existing coordinator
MCP/CLI and serialized leader notices. Full final race/vet, 13 wire objects, compiled
lab publication, canonical validation and actual MCP exchange pass. The new review
fixture is synthetic; earlier native reviews are inspected read-only.
[Evidence](../../05--Implementation/SDPTool/ProjectGovernance/Evidence-PGI4-C3.md) and
[Session0007 T037](../../Sessions/session-%230007--Project_governance.md) retain limits.
CardState remains in-progress: final run/lifecycle disposition, retained orchestration
and independent integrated verification still require delivery. No broader closeout.


### T038 — Completion plan consolidated

Owner requests a detailed completion plan. PLAN-SDP-0018 now maps remaining PGI/PGL
work to PGF1–9 with dependencies and exit conditions: final disposition, leader
execution, SDL handoff, owner dialogue, recovery/capacity, native integration,
independent review and scope closeout. Remote Steering needs verification or explicit
owner disposition; broader deferred capabilities are not silently included or closed.
CardState remains in-progress. This is planning, not a new implementation delivery.


### T039 — Mandatory PG supervision

Owner makes card-derived Session/plan admission, separate-goal routing, mandatory
SDL WORK for design changes, reasoned Blueprint applicability, model release and
model/code/plan conflict coordination explicit. Recorded in the existing KB052
scope, Orchestration contract, PG-A19–24 and PLAN-SDP-0018 PGF checkpoints.
Canonical Project Leader skill 1.1.0 and development distribution inventory now
state the detailed mandatory routine. This is requirement/skill maintenance;
runtime guards and native compliance evidence remain open. CardState remains
in-progress; next is PGF1 with refreshed preflight and required SDL design preparation.


### T041 — Selected Session/KanBan workflow concretization

Owner accepts the T040 direction and selects its bounded design. The
[Session execution contract](../../04--Design/SDPTool/ProjectGovernance/Session-Execution.md)
defines instance/binding ownership, stage transitions, mandatory card effects,
coverage/replan, shared CLI/MCP authority and recovery. SDL WORK and diagnostic
Blueprint validation are recorded in [evidence](../../04--Design/SDPTool/ProjectGovernance/Evidence-T041.md).
PG-A25–30 and PLAN-SDP-0018 PGF1-C1 onward define the implementation sequence.
This is design preparation; runtime acceptance and model release remain open.
Existing CardState is unchanged; broader KB037 scope is not activated wholesale.

### T042 — Durable Session binding and registration delivered

PGF1-C1 now validates an explicit card-derived Session binding, persists one pinned
instance, exposes stages/holds and recovers the exact registration journal through
CLI/JSON actions. Full SDPTool race/vet, strict wire captures, crash/stale/authority
checks and actual-process pg_lab trial pass. All 110 earlier lab paths are preserved.
[Evidence](../../05--Implementation/SDPTool/ProjectGovernance/Evidence-PGF1-C1.md)
records source identity and limits. The aggregate model target and independent
product review/release obligations remain open. No host dispatch or lifecycle
completion is implied. CardState stays in-progress for the substantial remaining
outcome; next is PGF1-C2 actual card effects and scoped reconciliation.


### T043 — Checked ready-card selection and recovery

PGF1-C2a delivers real queued/backlog-to-active/ready card moves and planned-plan
activation with journals, current links/index and append-only history. Prepared
record effects are applied by resume; partial moves recover without duplicate
transitions. Current cooperating PG/history/Blueprint writers honor a durable
reservation, and selected work claims reject conflicting Session scope. Valid
unrelated history is reconciled after commit; selected changes hold continuation.
[Evidence](../../05--Implementation/SDPTool/ProjectGovernance/Evidence-PGF1-C2a.md)
records final candidate checks and the isolated pg_lab trial. CardState remains
in-progress: start/progress, verified disposition, common leader/model gates and
independent review remain. Next is C2b; selection alone launches no agent and
completes no card or Session.


2026-10-24 / Session0007 T044: PGF1-C2b1 adds explicit design/Blueprint assessment,
required procedure/evidence snapshots, conservative routing, immutable assessment
records and checked canonical recovery. Unknown design holds admission; explicit
model scope requires design. CardState remains in-progress for the broader outcome.
[Evidence](../../05--Implementation/SDPTool/ProjectGovernance/Evidence-PGF1-C2b1.md)
records the exact candidate, actual CLI/lab journey and final checks. C2b2 recorded
start/progress, C2c verified disposition and privileged leader/model gates remain.
No native skill-consumption, independent review, owner acceptance or release claim.
EVT-KB-SDP-000423 records this unchanged-lifecycle work review.


2026-10-24 / Session0007 T045: PGF1-C2b2 delivers no-design Session start/progress
through the existing run/controller. Canonical in-progress records precede one ready
run; assigned report/current candidate evidence permits verification-stage progress.
All selected cards/contributions and exact required skill snapshots remain bound.
[Evidence](../../05--Implementation/SDPTool/ProjectGovernance/Evidence-PGF1-C2b2.md)
records full race/vet, fault/tamper/multi-card tests and the actual CLI/controller
protocol trial in pg_lab. No native Codex/model execution or independent PG review.
CardState remains in-progress: next C2c owns verified disposition, rework/dependencies
and claim release/replan; privileged leader/model gates and release remain open.
EVT-KB-SDP-000425 records this unchanged-lifecycle work review.


2026-10-25 / Session0007 T046: C2c1 binds exact passing test/review evidence to
Session stages and canonical records. Review follows committed verification and
retains all selected whole/contribution context. Current candidate/test/skill checks
and recovery prevent stale intake. Cards remain in-progress; no owner acceptance,
card completion or claim release is inferred. The compiled two-card pg_lab fixture
passes with synthetic report/review observations, not native execution or independent
PG review. [Evidence](../../05--Implementation/SDPTool/ProjectGovernance/Evidence-PGF1-C2c1.md)
records final candidate and checks. C2c2 owns actual disposition, owner decisions,
rework/dependencies and claim release; later leader/model/release gates remain open.
EVT-KB-SDP-000427 records this unchanged-lifecycle work review.


## T047 — Checked selected-step disposition

2026-10-25 / Session0007 T047: C2c2a completes an eligible no-design step after exact
current verification/review where owner acceptance is explicitly not required.
Whole-card completion moves records/metadata/selected links/index; contributions stay
active with explicit remaining work. Canonical disposition and management/system
evidence precede claim release and Run completion. Plan/Session closure is separate.
Required owner decisions, external edits and overlapping scope continue to hold work.

Final race/vet, every-effect recovery, malformed-state/currentness/authority checks
and compiled pg_lab evidence pass. All 264 earlier lab paths are preserved; the
final executable replays completed receipts without changing state or fixture bytes.
Synthetic report/test/review observations do not prove native execution or independent
PG review. [Evidence](../../05--Implementation/SDPTool/ProjectGovernance/Evidence-PGF1-C2c2a.md)
records exact candidate identities, corrections and limits.

This card remains in-progress for owner decisions, failed-result rework, dependency
progression/replan, overall closure and privileged leader/model gates. Existing WORK
:00002 remains TARGET, not accepted/released. Backlog/onHold review preserves the
related deferred cards; KB050/Session0008 is separately paused and MVP1 is deferred.


## T048 — C2c2b owner and continuation delivery

T048 PGF1-C2c2b delivers trusted exact-result owner gates, retained next-step/dependency progression, failed-test/review/owner-rejection rework and eligible whole-plan/Session closure. Full race, vet, recovery/tamper, wire and compiled lab checks pass. Transfer/rebind, leader scheduling, model integration and full PG acceptance remain; cards and plan stay active.
[Evidence](../../05--Implementation/SDPTool/ProjectGovernance/Evidence-PGF1-C2c2b.md).

The SDL WORK remains unreleased TARGET. Synthetic lab observations are not native
agent execution, independent PG review or actual owner acceptance. The same Session
continues; unrelated backlog/onHold and paused work retain their existing ownership.


## T048 — Common Session MCP adapter

T048 PGF2-C1a delivers an explicit one-instance Session MCP capability with twelve shared-core tools, pinned named Project Leader skill, strict scope/authority checks and unchanged default coordinator/worker rights. Final targeted race/vet, compiled lifecycle and durable replay checks pass. Host scheduling, transfer/rebind, model integration and native/owner acceptance remain; plan/cards stay active.
[Evidence](../../05--Implementation/SDPTool/ProjectGovernance/Evidence-PGF2-C1a.md).

Required native skill use, actual parallel Masters, model release and independent PG
review are still separate obligations; these protocol fixtures do not satisfy them.


## T048 — Session-selected owner host entry

T048 PGF2-C1b adds Session-selected owner host operations with exact committed assignment/skills, prepared or stale launch refusal and retained-run separation. Focused race/vet pass. A real Codex 0.164.0 lab turn changes only its assigned target and returns verifying; complete skill compliance and whole-PG acceptance are not inferred. Remaining transfer/rebind, scheduling, model and final workflow gates stay open.
[Evidence](../../05--Implementation/SDPTool/ProjectGovernance/Evidence-PGF2-C1b.md).


## T048 — Terminal Session workflow and native continuation

T048 PGF4-C1 delivers terminal Session inspection, checked record resume, step continuation/rework/completion, exact owner decisions and stdin question replies. Native testing found and corrected stale projection of a reply selected for the current continuation. The retained failing trial and corrected two-attempt native trial establish the bounded result; focused race, adapter suites and vet pass. Full PG scheduling, transfer/rebind, model lifecycle, sustained recovery and final review/owner gates remain open.
[Evidence](../../05--Implementation/SDPTool/ProjectGovernance/Evidence-PGF4-C1.md).


## T048 — Native no-design Session closeout verified

T048 PGF7-C1a verifies the native no-design lab task through actual question/reply continuation, external byte test, fresh native review, checked whole-card disposition and plan/Session completion. Final full SDPTool tests pass. The initial unsent review catalogue refusal is retained and handled through documented process-local isolation. Full SDL/multi-Master/recovery/capacity acceptance and PG product review remain open.
[Evidence](../../05--Implementation/SDPTool/ProjectGovernance/Evidence-PGF7-C1a.md);
[remaining completion gates](../../05--Implementation/SDPTool/ProjectGovernance/Completion-status-T048.md).


## T048 — Explicit remaining-scope successor

T048 PGF1-C2c3 delivers explicit remaining-scope transfer after all predecessor steps are disposed. Canonical effects close only the predecessor plan/Session and retain remaining cards ready under a planned manual successor; fresh adoption and assessment are required. CLI/JSON/MCP, per-effect/HEAD recovery, pending-adoption exclusion, final focused race/vet and complete per-package test coverage pass. Active rebind, in-flight transfer, autonomous scheduling, model gates and full PG acceptance remain open.
[Evidence](../../05--Implementation/SDPTool/ProjectGovernance/Evidence-PGF1-C2c3.md).


## T050 — Reviewed quiescent rebind

T050 PGF1-C2c4 delivers reviewed quiescent Session rebind with original adoption, completed steps and flat binding/evidence history retained. Fresh selection/assessment is required; policy weakening, unfinished selected work, conflicting claims and history edits refuse. Full SDPTool regression, focused race/vet, canonical recovery, retained-state checks and compiled CLI/JSON/MCP lab pass. In-flight disposition, autonomous leader scheduling, model gates, capacity and combined native/independent review/owner acceptance remain open.
[Evidence](../../05--Implementation/SDPTool/ProjectGovernance/Evidence-PGF1-C2c4.md);
[current remaining scope](../../05--Implementation/SDPTool/ProjectGovernance/Completion-status-T048.md).

This card remains in-progress. The synthetic review and protocol fixture do not
substitute for native integrated acceptance or independent PG implementation review.


## T053 — Durable leader-directed host execution

T053 PGF2-C1c delivers durable Session host requests, exact input correlation/no duplicate resend, explicit native Project Leader Session grants and trusted controller dispatch. Full SDPTool regression, focused race/vet, shared CLI/JSON/MCP and schema checks pass. A final-candidate Codex 0.166.0 leader/Master trial loads the leader skill, checks coverage and changes only its assigned target; run remains verifying. Full admission, multi-Master supervision, SDL/model lifecycle, in-flight recovery, capacity and final independent/owner acceptance remain open.
[Evidence](../../05--Implementation/SDPTool/ProjectGovernance/Evidence-PGF2-C1c.md);
[current remaining scope](../../05--Implementation/SDPTool/ProjectGovernance/Completion-status-T048.md).

This card remains in-progress for the selected full PG goal.

## T053 — Session design inspection and resource policy

T053 PGF3-C1a delivers read-only Session-bound SDL WORK/task/Blueprint inspection with current-source and pending-model-recovery holds. Focused model/core and compiled CLI/JSON/MCP checks pass; no design approval, dispatch or release is inferred. Integrated owner design disposition/start/model-release gates remain open. Owner quota policy consolidates reviews/regression and selects GPT-6.1 Sol/medium for useful bounded delegation.
[Evidence](../../05--Implementation/SDPTool/ProjectGovernance/Evidence-PGF3-C1a.md).
CardState remains in-progress.

## T054 PGF3-C1b under Activity0008

The controller now presents the selected design brief and enforces current inputs for launch and continuation. CLI and MCP inspect verified model evidence. Owner authority is separate.
[Evidence](../../05--Implementation/SDPTool/ProjectGovernance/Evidence-PGF3-C1b.md)
and [remaining obligations](../../05--Implementation/SDPTool/ProjectGovernance/Completion-status-T048.md)
keep native integration, recovery, review and real acceptance open. The
[Hub and execution assessment](../../04--Design/SDPTool/ProjectGovernance/Execution-and-Remote-Adapters.md)
does not activate external development.

## T055 — Native controller admission

[Consultation](../../05--Implementation/SDPTool/ProjectGovernance/Evidence-PGF3-T055.md).
Codex 0.179.0 negotiated inspection. The default leader connection exceeded
the scanner bound before send. The existing isolated launcher recovered the
same message with one completed delivery. Default-host compatibility is open.

### T060 — PG completion planning review

2026-12-23T00:22:47.981176+00:00 · codex · EVT-KB-SDP-000489 · [ACTIVITY-SDP-0009](../../Activities/Activity-0009--Complete-ProjectGovernance-from-owner-intent-to-verified-delivery/Roadmap.md) · [PLAN-SDP-0018](../../05--Implementation/SDPTool/ProjectGovernance/Plan.md), [PLAN-SDP-0031](../../Activities/Activity-0009--Complete-ProjectGovernance-from-owner-intent-to-verified-delivery/03-Requirements/Plan.md), [PLAN-SDP-0032](../../Activities/Activity-0009--Complete-ProjectGovernance-from-owner-intent-to-verified-delivery/04-Design/ArchitecturePlan.md), [PLAN-SDP-0034](../../Activities/Activity-0009--Complete-ProjectGovernance-from-owner-intent-to-verified-delivery/05-Implementation/Plan.md), [PLAN-SDP-0035](../../Activities/Activity-0009--Complete-ProjectGovernance-from-owner-intent-to-verified-delivery/06-Verification/Plan.md)

Carry forward the current app-server controller and common Go service. Reconcile native host compatibility, direct role dispatch, trusted context delivery, bounded headless progression and interrupted-host recovery against real evidence. C05 and C08–C12 contribute to PGF2 and PGF4–PGF7. Preserve each prior bounded delivery. Sessions 0028–0031 are planned documents only.

### C01 study handoff

2026-12-23T01:04:26.147971+00:00 · codex · EVT-KB-SDP-000502 · [Session 0028](../../Activities/Activity-0009--Complete-ProjectGovernance-from-owner-intent-to-verified-delivery/Sessions/session-%230028--C01-Study-and-owner-led-baseline.md)

in-progress → ready. Host execution paused in the 0008 handoff. Recheck scope and grants before resuming PLAN-SDP-0018.

2026-12-24T00:53:58.238378+00:00 · codex · EVT-KB-SDP-000512 · [Evidence](../../Activities/Activity-0009--Complete-ProjectGovernance-from-owner-intent-to-verified-delivery/04-Design/Supervision.md)

C05 and C11 require the original controller connection and concrete host capability evidence. Schema inspection only. No host trial.
