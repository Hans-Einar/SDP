# C07 Model-to-code conformance

## Session roadmap

T001 of Session 0028 authorized planning only. No Session turn or dispatch. Await the
[owner decision](../Decision.md) and C06 and independent sealed expectations before selecting M1.
Sequence only. Equal slots show order without estimates.

```mermaid
gantt
    title C07 sequence only
    dateFormat YYYY-MM-DD
    section 05-Implementation
    PLANNED Independent oracles :m1,2000-01-01,1d
    PLANNED Two faults :m2,after m1,1d
    PLANNED Fresh verdict :m3,after m2,1d
```

| State | Step | Outcome | Requires | Evidence |
| --- | --- | --- | --- | --- |
| planned | [C07-M1](../05-Implementation/Plan.md#c07-m1) | Independent oracles | C06 and independent sealed expectations | Pending |
| planned | [C07-M2](../05-Implementation/Plan.md#c07-m2) | Two faults | M1 | Pending |
| planned | [C07-M3](../05-Implementation/Plan.md#c07-m3) | Fresh verdict | M2 | Pending |

| Field | Value |
| --- | --- |
| Session reference | SESSION-SDP-0034 |
| Status | planned |
| Primary card | [KB-SDP-052](../../../KanBan/active/%23052--Change--Project-Leader-and-SAD-orchestration.md) |
| Snapshot date | 2026-12-23 |
| Activity | ACTIVITY-SDP-0009 |
| Phase | 05-Implementation |
| Phase contributions | 05-Implementation |
| Plan | PLAN-SDP-0034 |
| Predecessor | SESSION-SDP-0033 |
| Milestones | PLAN-SDP-0034:C07-M1, PLAN-SDP-0034:C07-M2, PLAN-SDP-0034:C07-M3 |

## Goal

Only selected checks and fixtures. Record binding, candidate and oracle digests with independent structural and behavioral verdicts for both faults and the repair. Report unknown coverage, contradictory evidence and unsupported checks separately. Escalate instead of weakening a required check. Planning only. Await explicit design acceptance, scope reconciliation and a separate execution grant.

## Linked records

- milestone: [PLAN-SDP-0034:C07-M1](../05-Implementation/Plan.md#c07-m1)
- milestone: [PLAN-SDP-0034:C07-M2](../05-Implementation/Plan.md#c07-m2)
- milestone: [PLAN-SDP-0034:C07-M3](../05-Implementation/Plan.md#c07-m3)
- plan: [PLAN-SDP-0034](../05-Implementation/Plan.md)
- predecessor: [SESSION-SDP-0033](session-%230033--C06-Source-facts-and-binding-resolution.md)

## Inputs and handoff

Master with independent verifier leads the [written plan](../05-Implementation/Plan.md#c07). Follow the
[baseline](../02-Study/Baseline.md), [case register](../06-Verification/Acceptance.md) and
[handoff rules](../Roadmap.md#handoff). Preserve the separate pilot decision.
Planning permits no code edits or model mutation.

| Contribution | Initial card state | Intended result |
| --- | --- | --- |
| [KB-SDP-004](../../../KanBan/backlog/%23004--Proposal--Design-traceability.md) | backlog | Fresh verdict within the linked scope |
| [KB-SDP-067](../../../KanBan/backlog/%23067--Proposal--SDL-candidate-checks.md) | backlog | Fresh verdict within the linked scope |
| [KB-SDL-006](../../../KanBan/backlog/%23006--SDL--Study--Executable-channel-tests-and-unit-bindings.md) | backlog | Fresh verdict within the linked scope |
| [KB-SDP-052](../../../KanBan/active/%23052--Change--Project-Leader-and-SAD-orchestration.md) | in-progress | Fresh verdict within the linked scope |

The Session is planned only. Check its plan lifecycle and Activity membership before any work.
Record actual results and open obligations before handoff to [C08](../05-Implementation/Plan.md#c08).
First recheck the predecessor, scope and approvals. Preserve the
[creation snapshot](../../.sessions/af2b0eb7dd68afb19530cd0b6f7e1f43373a55f6eac19a26abb5a4f2bb5685db.md).

## Proposed assignment boundary

Read the [reviewed inputs and admission prerequisites](../05-Implementation/Session-plans.md#before-the-first-assignment),
[WORK and Blueprint pins](../04-Design/Revision-evidence.md) and [technical design](../04-Design/Design.md).
An approved decision must replace these draft assumptions before launch.

- Proposed surfaces under SDPTool — blueprints and governance verification boundary. Narrow to actual files at selection.
- Scenarios — ForbiddenDirectCallRequiresRework, CheckedRepairReturnsForReview, VerifyFrozenCandidate.
- Acceptance — X04–05, X10, PG-A07. Seal the independent oracle before the first attempt. Preserve the passing-functional forbidden-edge candidate and the type-correct wrong-receipt candidate. Require separate negative reports, then a clean repair on fresh pins.
- Stop and recover — Keep both failure receipts. No skip or manual pass when evidence is absent. Re-evaluate a stale baseline before reuse.

At each milestone link failed and successful receipts, candidate, tool and
model pins, scope disposition and remaining work to the selected plan.
No execution result has been recorded.

2026-12-24 · C04 planning revision only. See [scenario outcomes](../04-Design/Revision-evidence.md#scenario-outcomes) and [sole admission](../05-Implementation/Session-plans.md#sole-execution-membership). Hold on any E1–E5 discrepancy.
