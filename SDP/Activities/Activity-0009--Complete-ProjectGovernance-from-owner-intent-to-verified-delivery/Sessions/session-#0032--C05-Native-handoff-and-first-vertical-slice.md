# C05 Native handoff and first vertical slice

## Session roadmap

T001 of Session 0028 authorized planning only. No Session turn or dispatch. Await the
[owner decision](../Decision.md) and C04 accepted, sole admission and read-only trial grant before selecting M1.
Sequence only. Equal slots show order without estimates.

```mermaid
gantt
    title C05 sequence only
    dateFormat YYYY-MM-DD
    section 05-Implementation
    PLANNED Read-only dialogue :m1,2000-01-01,1d
    PLANNED Failure and repair :m2,after m1,1d
    PLANNED Bound evidence :m3,after m2,1d
```

| State | Step | Outcome | Requires | Evidence |
| --- | --- | --- | --- | --- |
| planned | [C05-M1](../../../05--Implementation/SDPTool/ProjectGovernance/Plan.md#c05-m1) | Read-only dialogue | C04 accepted, sole admission and read-only trial grant | Pending |
| planned | [C05-M2](../../../05--Implementation/SDPTool/ProjectGovernance/Plan.md#c05-m2) | Failure and repair | M1 and separate pilot write decision | Pending |
| planned | [C05-M3](../../../05--Implementation/SDPTool/ProjectGovernance/Plan.md#c05-m3) | Bound evidence | M2 | Pending |

| Field | Value |
| --- | --- |
| Session reference | SESSION-SDP-0032 |
| Status | planned |
| Primary card | [KB-SDP-052](../../../KanBan/active/%23052--Change--Project-Leader-and-SAD-orchestration.md) |
| Snapshot date | 2026-12-23 |
| Activity | ACTIVITY-SDP-0009 |
| Phase | 05-Implementation |
| Phase contributions | 05-Implementation |
| Plan | PLAN-SDP-0018 |
| Predecessor | SESSION-SDP-0031 |
| Milestones | PLAN-SDP-0018:C05-M1, PLAN-SDP-0018:C05-M2, PLAN-SDP-0018:C05-M3 |

## Goal

Extend PGF2-C1, PGF3-C1 and PGF4-C1. Use only selected controller and Session paths. Keep a redacted journey report under 05-Implementation. Private lab evidence stays with its owner. Block a stale approval and record any manual relay. A manual relay cannot pass direct-role acceptance. Planning only. Await explicit design acceptance, scope reconciliation and a separate execution grant.

## Linked records

- milestone: [PLAN-SDP-0018:C05-M1](../../../05--Implementation/SDPTool/ProjectGovernance/Plan.md#c05-m1)
- milestone: [PLAN-SDP-0018:C05-M2](../../../05--Implementation/SDPTool/ProjectGovernance/Plan.md#c05-m2)
- milestone: [PLAN-SDP-0018:C05-M3](../../../05--Implementation/SDPTool/ProjectGovernance/Plan.md#c05-m3)
- plan: [PLAN-SDP-0018](../../../05--Implementation/SDPTool/ProjectGovernance/Plan.md)
- predecessor: [SESSION-SDP-0031](session-%230031--C04-Detailed-design-and-governed-SDL-delta.md)

## Inputs and handoff

Project Leader with SAD for M1 and a separately granted Master for M2 leads the [written plan](../../../05--Implementation/SDPTool/ProjectGovernance/Plan.md#c05). Follow the
[baseline](../02-Study/Baseline.md), [case register](../06-Verification/Acceptance.md) and
[handoff rules](../Roadmap.md#handoff). Preserve the separate pilot decision.
Planning permits no code edits or model mutation.

| Contribution | Initial card state | Intended result |
| --- | --- | --- |
| [KB-SDP-038](../../../KanBan/active/%23038--Proposal--Codex-app-server-development-client.md) | ready | Bound evidence within the linked scope |
| [KB-SDP-052](../../../KanBan/active/%23052--Change--Project-Leader-and-SAD-orchestration.md) | in-progress | Bound evidence within the linked scope |
| [KB-SDP-050](../../../KanBan/active/%23050--Proposal--Semantic-blueprints.md) | gate-review | Bound evidence within the linked scope |
| [KB-SDP-068](../../../KanBan/backlog/%23068--Proposal--Role-specific-assignment-context.md) | backlog | Bound evidence within the linked scope |

The Session is planned only. Check its plan lifecycle and Activity membership before any work.
Record actual results and open obligations before handoff to [C06](../05-Implementation/Plan.md#c06).
First recheck the predecessor, scope and approvals. Preserve the
[creation snapshot](../../.sessions/1a7d6639bc5842d85206571cb41eebd4ff23ffe833cb9d9c599a81fa204666b7.md).

## Proposed assignment boundary

Read the [reviewed inputs and admission prerequisites](../05-Implementation/Session-plans.md#before-the-first-assignment),
[WORK and Blueprint pins](../04-Design/Revision-evidence.md) and [technical design](../04-Design/Design.md).
An approved decision must replace these draft assumptions before launch.

- Proposed surfaces under SDPTool — governance, governanceapp, governancemcp, governancecontroller, governancehost, cmd/sdp-controller. Narrow to actual files at selection.
- Scenarios — LeaderRequestsArchitectInput, OwnerRejectsProposedDesign, StaleApprovalPreventsDispatch, ArchitectReplyAndOwnerRevision, ReconcileRunningAttempt, RevokedAttemptReturnsLate.
- Acceptance — PGF2–4, PG-A06, PG-A12–13, PG-A17, PG-A21, PG-A24. One scoped native role exchange returns the same question ID after disconnect. Exercise a rejected reply, a stale approval and rework. Native Master, fresh reviewer and real owner actions must be attributable. A manual relay fails the direct route.
- Stop and recover — Reconcile the pending request and retain the previous terminal workflow. Do not launch a detached SAD run to fabricate success.

At each milestone link failed and successful receipts, candidate, tool and
model pins, scope disposition and remaining work to the selected plan.
No execution result has been recorded.

2026-12-24 · C04 planning revision only. See [scenario outcomes](../04-Design/Revision-evidence.md#scenario-outcomes) and [sole admission](../05-Implementation/Session-plans.md#sole-execution-membership). M1 allows discussion only. M2 waits for the pilot and write fence.
