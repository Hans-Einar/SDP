# C03 · ProjectGovernance architecture for review

**Recommendation.** Keep the Session service as the only authority for
advancing a step. Build three read-only products from its selected inputs.
A program describes possible actions, a role view describes one permitted
action and an independent oracle describes the evidence required to accept it.
Recheck authority when a caller actually requests an effect.

[Scope and requirements](../03-Requirements/Requirements.md) · [System boundary](../../../03--Architecture/SDPTool.md) · [Earlier design](../../../04--Design/SDPTool/ProjectGovernance/Design.md) · [Remote coordination](../../../03--Architecture/ProjectGovernance/Attention-and-Remote-Coordination.md)

## M1 · Current and proposed boundaries

The current [application operations](../../../../SDPTool/governanceapp/operations.go)
and [MCP adapter](../../../../SDPTool/governancemcp/session.go) expose Session
operations. The [core](../../../../SDPTool/governance/session.go) projects
coverage and stage. [Session work](../../../../SDPTool/governance/session_work.go)
ties execution to claims. The [host controller](../../../../SDPTool/governancecontroller/session_host.go)
handles requests. A bounded [design brief](../../../../SDPTool/governance/session_design_decision.go)
can already travel with an assignment. Direct Session SAD dialogue and
compiler-confirmed endpoint coverage still need implementation.

The following TARGET diagram includes proposed logical units in the same
SDPTool system. Arrows express requests or data dependencies. Only the
trusted controller starts a host process.

```mermaid
flowchart LR
    CLI[Owner CLI] --> B[Local command boundary]
    MCP[Leader MCP] --> B
    T[Single scheduled invocation] --> B
    B --> S[SessionCoordinator]
    S --> R[RunRepository]
    S --> K[KanBanTransitionPlanner]
    K --> P[CanonicalEffectPublisher]
    S --> M[ModelGateAdapter]
    S --> D[StepProgramCompiler]
    S --> F[SourceFactResolver]
    S --> C[RoleContextCompiler]
    S --> V[ConformanceEvaluator]
    S --> H[HostActionGateway]
    H --> X[Trusted controller]
    X --> A[Isolated agent or registered test runner]
    F --> G[Capability adapters per build and language]
    G --> I[Compiler services or matching index]
    X --> Q[Read-only role and fenced mutation broker]
    X --> H
    H --> S
    V --> E[Independent oracle and trusted reports]
    M --> W[ModelGovernance and Blueprint catalogue]
    P --> L[Canonical project records]
    R --> O[ObservationProjector]
    O --> B
```

| State or derived product | Sole writer and boundary | Readers and failure response |
| --- | --- | --- |
| Owner decision and next permitted transition | SessionCoordinator through the existing service after principal, expected revision and claim checks | All entrypoints read the same view. Refuse a stale decision and show the new basis. |
| Session instance, operations, attempt mapping, pending effects | RunRepository through the existing durable store | Controller reconciles by durable identity. Unknown host state blocks another attempt. |
| Card state, plan and history | CanonicalEffectPublisher applies the checked intent prepared by KanBanTransitionPlanner | Compare preimages and postconditions. Preserve unrelated edits and shared scope. |
| WORK, conflicts, approved input and RELEASE evidence | ModelGovernance owns artifacts. ModelGateAdapter checks current pins against the owner decision. | SAD proposes edits. PG refuses stale approvals and unresolved model disposition. |
| Source facts | SourceFactResolver asks isolated language adapters for the selected build | Content-addressed, disposable cache. Report unsupported edges and refresh on drift. |
| Step program | StepProgramCompiler derives a schedule for one selected step | Service validates the next action. No separate execution cursor. |
| Agent first page and detail handles | RoleContextCompiler projects the current grant and known facts | Host gateway records delivery. Read-only queries recheck authorization. Expired handles reveal no paths. |
| Obligations and verdicts | ConformanceEvaluator compares compiled checks with independently sealed expectations | Trusted execution supplies observations. Fresh review and owner acceptance remain separate. |
| CLI, MCP and future remote readouts | ObservationProjector derives status, wait reasons, receipts and uncertainty | An adapter cannot persist a replacement decision. Local access remains available if a remote client fails. |

## M2 · Tradeoffs and trust

- **Capability-based analysis.** Keep language switches, subprocesses,
  paths specific to a build and raw provider types behind adapters. The
  service joins [SourceFacts/1](Analysis.md) by requested capability and
  variant. A matching SCIP index may supply sufficient facts directly.
  Supplement uncovered relations with existing compiler services. The
  [measured omission](../02-Study/Findings.md) motivates independent coverage.
  Go is the proposed first implementation. TypeScript is a feasibility case.
- **Keep projections in the Go core.** A separate daemon would need its own
  availability, storage, principal and retry protocol. Split only the bounded
  analysis process when resource isolation requires it. Use an explicit file
  manifest, read-only checkout, no credentials, no network by default, a time
  and memory limit and a validated response. Do not execute repository hooks
  or commands from source comments.
- **Reuse the local controller.** A one-pass caller is easier to interrupt and
  recover than a persistent queue manager with independent scheduling state.
  Keep the Codex 0.164.0 compatibility floor. Negotiate required capabilities,
  isolated role tools and actual delivery. Missing required capability produces
  an explicit unsupported outcome. Never silently broaden the tool set.
- **Keep review independent.** Never transfer hidden reasoning or unrelated
  conversation. Only the approved contract, observable decisions, necessary
  source context, candidate and check evidence cross the review boundary.
  Treat all retrieved source, host output and agent reports as untrusted data.

## M3 · One transition, three callers

Suppose the current step has one unresolved owner decision. CLI status and
MCP inspection return the same decision ID, basis and allowed actions. A
scheduled invocation reconciles live effects and returns waiting. An agent
may recommend a response. Only an authenticated owner can record the choice.
A later CLI or authorized leader request competes for the same operation on
the current revision. The service commits one assignment intent and its
effects, then releases it for controller observation. A competing scheduled
request sees the existing intent or a stale revision and re-reads. A lost
reply is resolved from the same operation. A host crash leaves uncertainty
until observed. No new agent may be started on lease expiry alone.

Retain the original routine version and frozen inputs for ongoing work.
Introduce optional typed records through a negotiated profile. Existing
sessions continue under their pinned semantics. Only quiescent reviewed
adoption or an explicitly reconciled successor can select new behavior.
Reject unsupported mandatory fields. Preserve failed and accepted attempts
and small durable receipts while any reference is live. Allow eviction of
derived indexes and unreferenced previews only. Exercise restoration before
compaction. At capacity stop with a visible reason.

**Decision pending.** Review local authority, the four proposed units,
read isolation, the first build matrix and retention limits. Remote Steering
must still be exercised or explicitly transferred before PGF9. The separate
Hub UI, service, deployment and general runtime capture stay outside scope.

## Revision · authority at each boundary

- SessionCoordinator checks the [execution join](../05-Implementation/Session-plans.md#sole-execution-membership)
  and routing table for every caller. RunRepository persists reservation,
  generation, question, actual host correlation, observations and cost.
  [Single-pass selection](Instruction.md) projects that state only.
- HostActionGateway reuses the live controller for [events and reconciliation](Supervision.md).
  The trusted broker owns the only candidate write capability. A timer
  can request reconciliation without a model call. A fresh server cannot
  establish another process's liveness by assumption.
- The independent runner reads protected expectations and a frozen candidate.
  The reviewer receives results under a distinct grant. The evaluator
  cannot declare its own emitted checks complete. [Publication](Design.md#7-publication-and-validity)
  serializes short effects separately from long assignment claims.
  The model provider guards the actual predecessor and the service
  reconciles promotion before applying remaining card effects.

## Optional SDPHub boundary

The [SDPTool handoff](SDPHub.md) adds a proposed outbound connector at the
project facade and trusted controller edges. Reuse discovery, explicit
command routing and typed local projections. No new PG writer or local
listener. Only the optional adapter knows a registration, device grant
and delivery spool. No Hub initialization on normal standalone paths.
The separate service owns persistent communication, authenticated API,
SharedUI client and simulated client. Observe availability independently
from host liveness, assignment eligibility and owner authority. The
[earlier architecture](../../../03--Architecture/ProjectGovernance/Attention-and-Remote-Coordination.md)
retains future ideas outside the v1 boundary.
