# C09 Typed execution and unattended progress

## Session roadmap

T001 of Session 0028 authorized planning only. No Session turn or dispatch. Await the
[owner decision](../Decision.md) and C05-M1, C07, C08 and approved automation limits before selecting M1.
Sequence only. Equal slots show order without estimates.

```mermaid
gantt
    title C09 sequence only
    dateFormat YYYY-MM-DD
    section 05-Implementation
    PLANNED Validate step :m1,2000-01-01,1d
    PLANNED Single action :m2,after m1,1d
    PLANNED Repeat and recover :m3,after m2,1d
```

| State | Step | Outcome | Requires | Evidence |
| --- | --- | --- | --- | --- |
| planned | [C09-M1](../05-Implementation/Plan.md#c09-m1) | Validate step | C05-M1, C07, C08 and approved automation limits | Pending |
| planned | [C09-M2](../05-Implementation/Plan.md#c09-m2) | Single action | M1 | Pending |
| planned | [C09-M3](../05-Implementation/Plan.md#c09-m3) | Repeat and recover | M2 | Pending |

| Field | Value |
| --- | --- |
| Session reference | SESSION-SDP-0036 |
| Status | planned |
| Primary card | [KB-SDP-052](../../../KanBan/active/%23052--Change--Project-Leader-and-SAD-orchestration.md) |
| Snapshot date | 2026-12-23 |
| Activity | ACTIVITY-SDP-0009 |
| Phase | 05-Implementation |
| Phase contributions | 05-Implementation |
| Plan | PLAN-SDP-0034 |
| Predecessor | SESSION-SDP-0035 |
| Milestones | PLAN-SDP-0034:C09-M1, PLAN-SDP-0034:C09-M2, PLAN-SDP-0034:C09-M3 |

## Goal

Only selected step compiler, controller and operator entry. Write the transition and retry table with one receipt per effect. Show CLI and MCP see the same wait. No daemon or timer installation. An uncertain live effect forces reconcile or owner attention. Never relaunch merely because a lease expired. Planning only. Await explicit design acceptance, scope reconciliation and a separate execution grant.

## Linked records

- milestone: [PLAN-SDP-0034:C09-M1](../05-Implementation/Plan.md#c09-m1)
- milestone: [PLAN-SDP-0034:C09-M2](../05-Implementation/Plan.md#c09-m2)
- milestone: [PLAN-SDP-0034:C09-M3](../05-Implementation/Plan.md#c09-m3)
- plan: [PLAN-SDP-0034](../05-Implementation/Plan.md)
- predecessor: [SESSION-SDP-0035](session-%230035--C08-Context-compiler-and-agent-delivery.md)

## Inputs and handoff

Master with trusted runner leads the [written plan](../05-Implementation/Plan.md#c09). Follow the
[baseline](../02-Study/Baseline.md), [case register](../06-Verification/Acceptance.md) and
[handoff rules](../Roadmap.md#handoff). Preserve the separate pilot decision.
Planning permits no code edits or model mutation.

| Contribution | Initial card state | Intended result |
| --- | --- | --- |
| [KB-SDP-038](../../../KanBan/active/%23038--Proposal--Codex-app-server-development-client.md) | ready | Repeat and recover within the linked scope |
| [KB-SDP-052](../../../KanBan/active/%23052--Change--Project-Leader-and-SAD-orchestration.md) | in-progress | Repeat and recover within the linked scope |
| [KB-SDP-069](../../../KanBan/backlog/%23069--Proposal--Bounded-Blueprint-program.md) | backlog | Repeat and recover within the linked scope |
| [KB-SDP-070](../../../KanBan/backlog/%23070--Proposal--Headless-PG-progression.md) | backlog | Repeat and recover within the linked scope |

The Session is planned only. Check its plan lifecycle and Activity membership before any work.
Record actual results and open obligations before handoff to [C10](../../../05--Implementation/SDPTool/ProjectGovernance/Plan.md#c10).
First recheck the predecessor, scope and approvals. Preserve the
[creation snapshot](../../.sessions/8ed08b585cda0b7c42ac03dd85532fc0457ef007b88aa689390b050427589b8c.md).

## Proposed assignment boundary

Read the [reviewed inputs and admission prerequisites](../05-Implementation/Session-plans.md#before-the-first-assignment),
[WORK and Blueprint pins](../04-Design/Revision-evidence.md) and [technical design](../04-Design/Design.md).
An approved decision must replace these draft assumptions before launch.

- Proposed surfaces under SDPTool — governance, governanceapp, governancecontroller and cmd/sdp-controller. Narrow to actual files at selection.
- Scenarios — ScheduleOneGrantedAction, SchedulerFindsUnknownAttempt, ScheduledOwnerWait, ReconcileRunningAttempt, RevokedAttemptReturnsLate.
- Acceptance — X08–09, PG-A18, PG-A26. Check deterministic instruction digests and cycle rejection. Race two invocations for one grant, lose an acknowledgement and test identical no-progress results. CLI and MCP must show the same pending decision.
- Stop and recover — Disable the single-pass entry. Keep mapped host recovery observable. Never install a timer or relaunch an uncertain attempt.

At each milestone link failed and successful receipts, candidate, tool and
model pins, scope disposition and remaining work to the selected plan.
No execution result has been recorded.

2026-12-24 · C04 planning revision only. See [scenario outcomes](../04-Design/Revision-evidence.md#scenario-outcomes) and [sole admission](../05-Implementation/Session-plans.md#sole-execution-membership). Reconcile [host observations](../04-Design/Supervision.md) before one action.
