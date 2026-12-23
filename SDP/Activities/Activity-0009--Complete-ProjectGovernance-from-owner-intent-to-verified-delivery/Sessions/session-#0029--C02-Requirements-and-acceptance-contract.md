# C02 Requirements and acceptance contract

## Session roadmap

T060 registration only. No Session turn or dispatch. Await the
[owner decision](../Decision.md) and C01 study before selecting M1.
Sequence only. Equal slots show order without estimates.

```mermaid
gantt
    title C02 sequence only
    dateFormat YYYY-MM-DD
    section 03-Requirements
    PLANNED Reconcile needs :m1,2000-01-01,1d
    PLANNED Define oracles :m2,after m1,1d
    PLANNED Scope review :m3,after m2,1d
```

| State | Step | Outcome | Requires | Evidence |
| --- | --- | --- | --- | --- |
| planned | [C02-M1](../03-Requirements/Plan.md#c02-m1) | Reconcile needs | C01 study | Pending |
| planned | [C02-M2](../03-Requirements/Plan.md#c02-m2) | Define oracles | M1 | Pending |
| planned | [C02-M3](../03-Requirements/Plan.md#c02-m3) | Scope review | M2 | Pending |

| Field | Value |
| --- | --- |
| Session reference | SESSION-SDP-0029 |
| Status | planned |
| Primary card | [KB-SDP-052](../../../KanBan/active/%23052--Change--Project-Leader-and-SAD-orchestration.md) |
| Snapshot date | 2026-12-23 |
| Activity | ACTIVITY-SDP-0009 |
| Phase | 03-Requirements |
| Phase contributions | 03-Requirements |
| Plan | PLAN-SDP-0031 |
| Predecessor | SESSION-SDP-0028 |
| Milestones | PLAN-SDP-0031:C02-M1, PLAN-SDP-0031:C02-M2, PLAN-SDP-0031:C02-M3 |

## Goal

Write a requirements delta and case crosswalk under 03-Requirements. Preserve RoutineGovernance, explicit no-design assessment, 0.164.0 floor and later supported host probes. Record KB050 and KB059 dispositions separately. Resolve conflicting requirements through a recorded decision. Keep a deferred extension out of implementation.

## Linked records

- milestone: [PLAN-SDP-0031:C02-M1](../03-Requirements/Plan.md#c02-m1)
- milestone: [PLAN-SDP-0031:C02-M2](../03-Requirements/Plan.md#c02-m2)
- milestone: [PLAN-SDP-0031:C02-M3](../03-Requirements/Plan.md#c02-m3)
- plan: [PLAN-SDP-0031](../03-Requirements/Plan.md)
- predecessor: [SESSION-SDP-0028](session-%230028--C01-Study-and-owner-led-baseline.md)

## Inputs and handoff

Project Leader with requirements owner leads the [written plan](../03-Requirements/Plan.md#c02). Follow the
[baseline](../02-Study/Baseline.md), [case register](../06-Verification/Acceptance.md) and
[handoff rules](../Roadmap.md#handoff). Preserve the separate pilot decision.
Planning permits no code edits or model mutation.

| Contribution | Initial card state | Intended result |
| --- | --- | --- |
| [KB-SDP-036](../../../KanBan/backlog/%23036--Proposal--Request-routines-and-process-control.md) | backlog | Scope review within the linked scope |
| [KB-SDP-037](../../../KanBan/backlog/%23037--Proposal--Observable-routine-state-machine.md) | backlog | Scope review within the linked scope |
| [KB-SDP-038](../../../KanBan/active/%23038--Proposal--Codex-app-server-development-client.md) | in-progress | Scope review within the linked scope |
| [KB-SDP-042](../../../KanBan/backlog/%23042--Proposal--Goal-oriented-sessions-and-roadmaps.md) | backlog | Scope review within the linked scope |
| [KB-SDP-050](../../../KanBan/active/%23050--Proposal--Semantic-blueprints.md) | gate-review | Scope review within the linked scope |
| [KB-SDP-052](../../../KanBan/active/%23052--Change--Project-Leader-and-SAD-orchestration.md) | in-progress | Scope review within the linked scope |
| [KB-SDP-059](../../../KanBan/onHold/%23059--Proposal--Compiled-model-code-and-runtime-context.md) | onHold | Scope review within the linked scope |
| [KB-SDP-066](../../../KanBan/backlog/%23066--Proposal--Revision-bound-code-facts.md) | backlog | Scope review within the linked scope |
| [KB-SDP-067](../../../KanBan/backlog/%23067--Proposal--SDL-candidate-checks.md) | backlog | Scope review within the linked scope |
| [KB-SDP-068](../../../KanBan/backlog/%23068--Proposal--Role-specific-assignment-context.md) | backlog | Scope review within the linked scope |

The plan document is ready for discussion and its lifecycle is planned.
Record actual results and open obligations before handoff to [C03](../04-Design/ArchitecturePlan.md#c03).
First recheck the predecessor, scope and approvals. Preserve the
[creation snapshot](../../.sessions/14e23898bb506bbb82a9ed58777664cd324dad864bde1cf62d0835844547b95b.md).
