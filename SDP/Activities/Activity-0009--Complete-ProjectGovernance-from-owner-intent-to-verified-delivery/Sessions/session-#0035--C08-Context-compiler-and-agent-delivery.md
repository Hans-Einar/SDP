# C08 Context compiler and agent delivery

## Session roadmap

T001 of Session 0028 authorized planning only. No Session turn or dispatch. Await the
[owner decision](../Decision.md) and C06, C07 evidence, C04 instruction and narrow owner scope before selecting M1.
Sequence only. Equal slots show order without estimates.

```mermaid
gantt
    title C08 sequence only
    dateFormat YYYY-MM-DD
    section 05-Implementation
    PLANNED Role projections :m1,2000-01-01,1d
    PLANNED Real injection :m2,after m1,1d
    PLANNED Matched comparison :m3,after m2,1d
```

| State | Step | Outcome | Requires | Evidence |
| --- | --- | --- | --- | --- |
| planned | [C08-M1](../05-Implementation/Plan.md#c08-m1) | Role projections | C06, C07 evidence, C04 instruction and narrow owner scope | Pending |
| planned | [C08-M2](../05-Implementation/Plan.md#c08-m2) | Real injection | M1 | Pending |
| planned | [C08-M3](../05-Implementation/Plan.md#c08-m3) | Matched comparison | M2 | Pending |

| Field | Value |
| --- | --- |
| Session reference | SESSION-SDP-0035 |
| Status | planned |
| Primary card | [KB-SDP-052](../../../KanBan/active/%23052--Change--Project-Leader-and-SAD-orchestration.md) |
| Snapshot date | 2026-12-23 |
| Activity | ACTIVITY-SDP-0009 |
| Phase | 05-Implementation |
| Phase contributions | 05-Implementation |
| Plan | PLAN-SDP-0034 |
| Predecessor | SESSION-SDP-0034 |
| Milestones | PLAN-SDP-0034:C08-M1, PLAN-SDP-0034:C08-M2, PLAN-SDP-0034:C08-M3 |

## Goal

Only selected context and launch paths after a scoped hold decision. Record a redacted receipt per Project Leader, SAD, Master, Worker and reviewer. A role swap must invalidate the grant and view. Verify the actual first prompt and scoped MCP lookup. Required material over budget blocks dispatch or prompts subdivision. Optional overflow uses named expansion handles. Never silently trim a guard. Planning only. Await explicit design acceptance, scope reconciliation and a separate execution grant.

## Linked records

- milestone: [PLAN-SDP-0034:C08-M1](../05-Implementation/Plan.md#c08-m1)
- milestone: [PLAN-SDP-0034:C08-M2](../05-Implementation/Plan.md#c08-m2)
- milestone: [PLAN-SDP-0034:C08-M3](../05-Implementation/Plan.md#c08-m3)
- plan: [PLAN-SDP-0034](../05-Implementation/Plan.md)
- predecessor: [SESSION-SDP-0034](session-%230034--C07-Model-to-code-conformance.md)

## Inputs and handoff

Master with controller verifier leads the [written plan](../05-Implementation/Plan.md#c08). Follow the
[baseline](../02-Study/Baseline.md), [case register](../06-Verification/Acceptance.md) and
[handoff rules](../Roadmap.md#handoff). Preserve the separate pilot decision.
Planning permits no code edits or model mutation.

| Contribution | Initial card state | Intended result |
| --- | --- | --- |
| [KB-SDP-050](../../../KanBan/active/%23050--Proposal--Semantic-blueprints.md) | gate-review | Matched comparison within the linked scope |
| [KB-SDP-058](../../../KanBan/backlog/%23058--Proposal--PG-usefulness-and-overhead-measures.md) | backlog | Matched comparison within the linked scope |
| [KB-SDP-059](../../../KanBan/onHold/%23059--Proposal--Compiled-model-code-and-runtime-context.md) | onHold | Matched comparison within the linked scope |
| [KB-SDP-068](../../../KanBan/backlog/%23068--Proposal--Role-specific-assignment-context.md) | backlog | Matched comparison within the linked scope |
| [KB-SDP-038](../../../KanBan/active/%23038--Proposal--Codex-app-server-development-client.md) | ready | Matched comparison within the linked scope |

The Session is planned only. Check its plan lifecycle and Activity membership before any work.
Record actual results and open obligations before handoff to [C09](../05-Implementation/Plan.md#c09).
First recheck the predecessor, scope and approvals. Preserve the
[creation snapshot](../../.sessions/a79d74a6c1f5a6d48c20e9226f75877ef24c2ba20091905ad052e83d2ab489af.md).

## Proposed assignment boundary

Read the [reviewed inputs and admission prerequisites](../05-Implementation/Session-plans.md#before-the-first-assignment),
[WORK and Blueprint pins](../04-Design/Revision-evidence.md) and [technical design](../04-Design/Design.md).
An approved decision must replace these draft assumptions before launch.

- Proposed surfaces under SDPTool — governance, governancecontroller, governancehost and governancemcp. Narrow to actual files at selection.
- Scenarios — DeliverScopedAssignment, ReceiptMismatchBlocksContinuation, OrientationBeforeWriteAccess, RevokedAttemptReturnsLate.
- Acceptance — X06–07. Compare five projections for one assignment. Verify delivery by observation and orientation. Swap roles, exceed the required bound, insert hostile comments and revoke a detail handle. Measure matched tasks under KB058.
- Stop and recover — Retain the original brief where its scope suffices. Split required overflow. Do not silently drop required caller or grant facts.

At each milestone link failed and successful receipts, candidate, tool and
model pins, scope disposition and remaining work to the selected plan.
No execution result has been recorded.

2026-12-24 · C04 planning revision only. See [scenario outcomes](../04-Design/Revision-evidence.md#scenario-outcomes) and [sole admission](../05-Implementation/Session-plans.md#sole-execution-membership). Use the [shared example](../04-Design/Instruction.md) and stop on an unenforceable write boundary.
