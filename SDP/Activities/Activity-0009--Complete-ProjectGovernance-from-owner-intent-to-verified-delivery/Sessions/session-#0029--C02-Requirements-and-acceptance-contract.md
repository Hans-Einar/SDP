# C02 Requirements and acceptance contract

## Session roadmap

T002 · 2026-12-24. Revised for owner review under C04.
Sequence only. Equal slots represent order without duration estimates.

```mermaid
gantt
    title C02 sequence only
    dateFormat YYYY-MM-DD
    section 03-Requirements
    COMPLETED Reconcile needs :done,m1,2000-01-01,1d
    COMPLETED Define oracles :done,m2,after m1,1d
    WAITING Scope review :m3,after m2,1d
```

| State | Step | Outcome | Requires | Evidence |
| --- | --- | --- | --- | --- |
| completed | [C02-M1](../03-Requirements/Plan.md#c02-m1) | Reconcile needs | C01 draft | [Requirements](../03-Requirements/Requirements.md) · Existing contract |
| completed | [C02-M2](../03-Requirements/Plan.md#c02-m2) | Define oracles | M1 | [Requirements](../03-Requirements/Requirements.md) · Addition oracles |
| waiting | [C02-M3](../03-Requirements/Plan.md#c02-m3) | Scope review | M2 | [Requirements](../03-Requirements/Requirements.md) · Scope decision outstanding |

| Field | Value |
| --- | --- |
| Session reference | SESSION-SDP-0029 |
| Status | paused |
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
Production edits are excluded. Only C04 may update the specifically authorized SDL WORK.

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

Plan active for review preparation. Approval remains open.
Record actual results and open obligations before handoff to [C03](../04-Design/ArchitecturePlan.md#c03).
First recheck the predecessor, scope and approvals. Preserve the
[creation snapshot](../../.sessions/14e23898bb506bbb82a9ed58777664cd324dad864bde1cf62d0835844547b95b.md).

## T001 — Draft for owner review

2026-12-23. The owner authorized preparation through design and
implementation planning for review. Applied SDP, Project Leader 1.1.0,
Planning, Architect and Traceability. One writer under
[the scope check](session-%230028--C01-Study-and-owner-led-baseline.md#extended-owner-authority-and-concurrent-work-check).
No product or pilot edits. Source contributions retained under the
[card map](../01-Mandate/Cards.md). EVT-PM-SDP-000288 records the plan action.

Reconciled the 30 original case predicates and twelve draft extensions with scope and evidence providers. M3 awaits owner review of the proposed requirements and support matrix. The next draft may use this input provisionally.
A change reopens affected downstream checks. No approval, implementation
grant or automatic advancement is implied.

## T002 — Review amendment

2026-12-24. The owner requested the complete follow-up for Activity 0009. Refined B1–B7 acceptance predicates, capability limits and composite evidence. See [coordinating turn](session-%230031--C04-Detailed-design-and-governed-SDL-delta.md#t003--bounded-review-revision) for skills and preflight. M1–M2 revised, M3 awaits explicit owner disposition. No implementation selection.
