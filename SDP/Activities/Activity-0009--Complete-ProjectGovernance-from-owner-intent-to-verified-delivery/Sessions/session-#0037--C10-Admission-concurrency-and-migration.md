# C10 Admission, concurrency and migration

## Session roadmap

T001 of Session 0028 authorized planning only. No Session turn or dispatch. Await the
[owner decision](../Decision.md) and C05, C09 before selecting M1.
Sequence only. Equal slots show order without estimates.

```mermaid
gantt
    title C10 sequence only
    dateFormat YYYY-MM-DD
    section 05-Implementation
    PLANNED Intake and claims :m1,2000-01-01,1d
    PLANNED Replan and migrate :m2,after m1,1d
    PLANNED Convergence :m3,after m2,1d
```

| State | Step | Outcome | Requires | Evidence |
| --- | --- | --- | --- | --- |
| planned | [C10-M1](../../../05--Implementation/SDPTool/ProjectGovernance/Plan.md#c10-m1) | Intake and claims | C05, C09 | Pending |
| planned | [C10-M2](../../../05--Implementation/SDPTool/ProjectGovernance/Plan.md#c10-m2) | Replan and migrate | M1 | Pending |
| planned | [C10-M3](../../../05--Implementation/SDPTool/ProjectGovernance/Plan.md#c10-m3) | Convergence | M2 | Pending |

| Field | Value |
| --- | --- |
| Session reference | SESSION-SDP-0037 |
| Status | planned |
| Primary card | [KB-SDP-052](../../../KanBan/active/%23052--Change--Project-Leader-and-SAD-orchestration.md) |
| Snapshot date | 2026-12-23 |
| Activity | ACTIVITY-SDP-0009 |
| Phase | 05-Implementation |
| Phase contributions | 05-Implementation |
| Plan | PLAN-SDP-0018 |
| Predecessor | SESSION-SDP-0036 |
| Milestones | PLAN-SDP-0018:C10-M1, PLAN-SDP-0018:C10-M2, PLAN-SDP-0018:C10-M3 |

## Goal

Extend PGF1-C2 and PGF2-C1. Limit writes to admitted service and fixture scopes. Record card, claim, model, Session and plan comparisons with the refused third grant and preserved successor scope. Quiesce or reconcile uncertain assignments before transfer. Preserve unresolved work and partial cards. Planning only. Await explicit design acceptance, scope reconciliation and a separate execution grant.

## Linked records

- milestone: [PLAN-SDP-0018:C10-M1](../../../05--Implementation/SDPTool/ProjectGovernance/Plan.md#c10-m1)
- milestone: [PLAN-SDP-0018:C10-M2](../../../05--Implementation/SDPTool/ProjectGovernance/Plan.md#c10-m2)
- milestone: [PLAN-SDP-0018:C10-M3](../../../05--Implementation/SDPTool/ProjectGovernance/Plan.md#c10-m3)
- plan: [PLAN-SDP-0018](../../../05--Implementation/SDPTool/ProjectGovernance/Plan.md)
- predecessor: [SESSION-SDP-0036](session-%230036--C09-Typed-execution-and-unattended-progress.md)

## Inputs and handoff

Project Leader with independent Masters leads the [written plan](../../../05--Implementation/SDPTool/ProjectGovernance/Plan.md#c10). Follow the
[baseline](../02-Study/Baseline.md), [case register](../06-Verification/Acceptance.md) and
[handoff rules](../Roadmap.md#handoff). Preserve the separate pilot decision.
Planning permits no code edits or model mutation.

| Contribution | Initial card state | Intended result |
| --- | --- | --- |
| [KB-SDP-036](../../../KanBan/backlog/%23036--Proposal--Request-routines-and-process-control.md) | backlog | Convergence within the linked scope |
| [KB-SDP-037](../../../KanBan/backlog/%23037--Proposal--Observable-routine-state-machine.md) | backlog | Convergence within the linked scope |
| [KB-SDP-038](../../../KanBan/active/%23038--Proposal--Codex-app-server-development-client.md) | ready | Convergence within the linked scope |
| [KB-SDP-042](../../../KanBan/backlog/%23042--Proposal--Goal-oriented-sessions-and-roadmaps.md) | backlog | Convergence within the linked scope |
| [KB-SDP-052](../../../KanBan/active/%23052--Change--Project-Leader-and-SAD-orchestration.md) | in-progress | Convergence within the linked scope |
| [KB-SDP-070](../../../KanBan/backlog/%23070--Proposal--Headless-PG-progression.md) | backlog | Convergence within the linked scope |

The Session is planned only. Check its plan lifecycle and Activity membership before any work.
Record actual results and open obligations before handoff to [C11](../../../05--Implementation/SDPTool/ProjectGovernance/Plan.md#c11).
First recheck the predecessor, scope and approvals. Preserve the
[creation snapshot](../../.sessions/1df841bb302302182e94706bc3875810f4c980fb3bc93851a84a911507e326ae.md).

## Proposed assignment boundary

Read the [reviewed inputs and admission prerequisites](../05-Implementation/Session-plans.md#before-the-first-assignment),
[WORK and Blueprint pins](../04-Design/Revision-evidence.md) and [technical design](../04-Design/Design.md).
An approved decision must replace these draft assumptions before launch.

- Proposed surfaces under SDPTool — governance, governanceapp, governancemcp and cmd/sdp-controller. Narrow to actual files at selection.
- Scenarios — StaleApprovalPreventsDispatch, ChangedCandidatePreventsPromotion, LeaderUsesSameWorkflowBoundary, OwnerDecidesOnInspectedDesign.
- Acceptance — PGF1–4, PG-A01–05, PG-A19–22, PG-A24, PG-A28–29, X10. Exercise question, reuse, amendment, uncovered work and skill failure. Admit two disjoint Masters. Refuse a third on semantic, path or ledger overlap. Demonstrate drift at review, removed work and directed transfer without duplicate membership.
- Stop and recover — Freeze new admission on ambiguous state. Preserve claim owners, original routine, partial cards, uncommitted edits and outstanding scope.

At each milestone link failed and successful receipts, candidate, tool and
model pins, scope disposition and remaining work to the selected plan.
No execution result has been recorded.

2026-12-24 · C04 planning revision only. See [scenario outcomes](../04-Design/Revision-evidence.md#scenario-outcomes) and [sole admission](../05-Implementation/Session-plans.md#sole-execution-membership). Require distinct admission and short publication locks.
