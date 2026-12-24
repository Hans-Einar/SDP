# C11 Recovery and sustained operation

## Session roadmap

T001 of Session 0028 authorized planning only. No Session turn or dispatch. Await the
[owner decision](../Decision.md) and C10 before selecting M1.
Sequence only. Equal slots show order without estimates.

```mermaid
gantt
    title C11 sequence only
    dateFormat YYYY-MM-DD
    section 05-Implementation
    PLANNED Interrupt effects :m1,2000-01-01,1d
    PLANNED Stress and restore :m2,after m1,1d
    PLANNED Runbook :m3,after m2,1d
```

| State | Step | Outcome | Requires | Evidence |
| --- | --- | --- | --- | --- |
| planned | [C11-M1](../../../05--Implementation/SDPTool/ProjectGovernance/Plan.md#c11-m1) | Interrupt effects | C10 | Pending |
| planned | [C11-M2](../../../05--Implementation/SDPTool/ProjectGovernance/Plan.md#c11-m2) | Stress and restore | M1 | Pending |
| planned | [C11-M3](../../../05--Implementation/SDPTool/ProjectGovernance/Plan.md#c11-m3) | Runbook | M2 | Pending |

| Field | Value |
| --- | --- |
| Session reference | SESSION-SDP-0038 |
| Status | planned |
| Primary card | [KB-SDP-052](../../../KanBan/active/%23052--Change--Project-Leader-and-SAD-orchestration.md) |
| Snapshot date | 2026-12-23 |
| Activity | ACTIVITY-SDP-0009 |
| Phase | 05-Implementation |
| Phase contributions | 05-Implementation |
| Plan | PLAN-SDP-0018 |
| Predecessor | SESSION-SDP-0037 |
| Milestones | PLAN-SDP-0018:C11-M1, PLAN-SDP-0018:C11-M2, PLAN-SDP-0018:C11-M3 |

## Goal

Extend PGF5-C1 and PGF6. Use disposable stores only. Save the fault matrix and bounded resource report alongside the runbook. Require Codex 0.164.0 plus selected later versions and document any unavailable host. Retain raw failure evidence with sensitive data excluded. Document every untested boundary. An abbreviated run cannot establish endurance. Planning only. Await explicit design acceptance, scope reconciliation and a separate execution grant.

## Linked records

- milestone: [PLAN-SDP-0018:C11-M1](../../../05--Implementation/SDPTool/ProjectGovernance/Plan.md#c11-m1)
- milestone: [PLAN-SDP-0018:C11-M2](../../../05--Implementation/SDPTool/ProjectGovernance/Plan.md#c11-m2)
- milestone: [PLAN-SDP-0018:C11-M3](../../../05--Implementation/SDPTool/ProjectGovernance/Plan.md#c11-m3)
- plan: [PLAN-SDP-0018](../../../05--Implementation/SDPTool/ProjectGovernance/Plan.md)
- predecessor: [SESSION-SDP-0037](session-%230037--C10-Admission-concurrency-and-migration.md)

## Inputs and handoff

Recovery lead with verifier leads the [written plan](../../../05--Implementation/SDPTool/ProjectGovernance/Plan.md#c11). Follow the
[baseline](../02-Study/Baseline.md), [case register](../06-Verification/Acceptance.md) and
[handoff rules](../Roadmap.md#handoff). Preserve the separate pilot decision.
Planning permits no code edits or model mutation.

| Contribution | Initial card state | Intended result |
| --- | --- | --- |
| [KB-SDP-037](../../../KanBan/backlog/%23037--Proposal--Observable-routine-state-machine.md) | backlog | Runbook within the linked scope |
| [KB-SDP-038](../../../KanBan/active/%23038--Proposal--Codex-app-server-development-client.md) | ready | Runbook within the linked scope |
| [KB-SDP-052](../../../KanBan/active/%23052--Change--Project-Leader-and-SAD-orchestration.md) | in-progress | Runbook within the linked scope |
| [KB-SDP-070](../../../KanBan/backlog/%23070--Proposal--Headless-PG-progression.md) | backlog | Runbook within the linked scope |

The Session is planned only. Check its plan lifecycle and Activity membership before any work.
Record actual results and open obligations before handoff to [C12](../06-Verification/Plan.md#c12).
First recheck the predecessor, scope and approvals. Preserve the
[creation snapshot](../../.sessions/9522597aead56b6108b27553e97fd2fe373816d6da2cf3623e6f3480ca45e49a.md).

## Proposed assignment boundary

Read the [reviewed inputs and admission prerequisites](../05-Implementation/Session-plans.md#before-the-first-assignment),
[WORK and Blueprint pins](../04-Design/Revision-evidence.md) and [technical design](../04-Design/Design.md).
An approved decision must replace these draft assumptions before launch.

- Proposed surfaces under SDPTool — governance, governancehost, governancecontroller and isolated fault fixtures. Narrow to actual files at selection.
- Scenarios — OwnerResumesAfterInterruption, SchedulerFindsUnknownAttempt, PromotionInterruptedBeforeBoard, OwnerRecoveryDetectsRecordConflict.
- Acceptance — PGF5–6, PG-A08–15, PG-A18, PG-A23, PG-A27, X11. Interrupt before and after host acknowledgement, card publication, model freeze and promotion. Exercise duplicate requests, exhausted capacity, archive and restore. Verify every original receipt and unresolved hold. Include 0.164.0 and an available later supported host.
- Stop and recover — Preserve raw failures privately. Stop on possible data loss, unidentified host or unconfirmed provider state. A short test cannot certify endurance.

At each milestone link failed and successful receipts, candidate, tool and
model pins, scope disposition and remaining work to the selected plan.
No execution result has been recorded.

2026-12-24 · C04 planning revision only. See [scenario outcomes](../04-Design/Revision-evidence.md#scenario-outcomes) and [sole admission](../05-Implementation/Session-plans.md#sole-execution-membership). Prove actual rollover, restoration and interrupted promotion.
