# C03 Architecture and trust boundaries

## Session roadmap

T002 · 2026-12-24. Revised for owner review under C04.
Sequence only. Equal slots represent order without duration estimates.

```mermaid
gantt
    title C03 sequence only
    dateFormat YYYY-MM-DD
    section 04-Design
    COMPLETED Trace responsibilities :done,m1,2000-01-01,1d
    COMPLETED Compare boundaries :done,m2,after m1,1d
    WAITING Choose contracts :m3,after m2,1d
```

| State | Step | Outcome | Requires | Evidence |
| --- | --- | --- | --- | --- |
| completed | [C03-M1](../04-Design/ArchitecturePlan.md#c03-m1) | Trace responsibilities | C02 draft | [Architecture](../04-Design/Architecture.md) · Responsibility map |
| completed | [C03-M2](../04-Design/ArchitecturePlan.md#c03-m2) | Compare boundaries | M1 | [Architecture](../04-Design/Architecture.md) · Trust alternatives |
| waiting | [C03-M3](../04-Design/ArchitecturePlan.md#c03-m3) | Choose contracts | M2 | [Architecture](../04-Design/Architecture.md) · Common transition review |

| Field | Value |
| --- | --- |
| Session reference | SESSION-SDP-0030 |
| Status | paused |
| Primary card | [KB-SDP-052](../../../KanBan/active/%23052--Change--Project-Leader-and-SAD-orchestration.md) |
| Snapshot date | 2026-12-23 |
| Activity | ACTIVITY-SDP-0009 |
| Phase | 04-Design |
| Phase contributions | 04-Design |
| Plan | PLAN-SDP-0032 |
| Predecessor | SESSION-SDP-0029 |
| Milestones | PLAN-SDP-0032:C03-M1, PLAN-SDP-0032:C03-M2, PLAN-SDP-0032:C03-M3 |

## Goal

Write the architecture delta under 04-Design. Map one owner request to one effect across service, controller, language adapter and model provider. Show exactly where a replay or forged grant stops. Reject designs with a second scheduler, ledger, model authority or privilege channel. Return ambiguous responsibilities to C02.

## Linked records

- milestone: [PLAN-SDP-0032:C03-M1](../04-Design/ArchitecturePlan.md#c03-m1)
- milestone: [PLAN-SDP-0032:C03-M2](../04-Design/ArchitecturePlan.md#c03-m2)
- milestone: [PLAN-SDP-0032:C03-M3](../04-Design/ArchitecturePlan.md#c03-m3)
- plan: [PLAN-SDP-0032](../04-Design/ArchitecturePlan.md)
- predecessor: [SESSION-SDP-0029](session-%230029--C02-Requirements-and-acceptance-contract.md)

## Inputs and handoff

SAD leads the [written plan](../04-Design/ArchitecturePlan.md#c03). Follow the
[baseline](../02-Study/Baseline.md), [case register](../06-Verification/Acceptance.md) and
[handoff rules](../Roadmap.md#handoff). Preserve the separate pilot decision.
Production edits are excluded. Only C04 may update the specifically authorized SDL WORK.

| Contribution | Initial card state | Intended result |
| --- | --- | --- |
| [KB-SDP-038](../../../KanBan/active/%23038--Proposal--Codex-app-server-development-client.md) | in-progress | Choose contracts within the linked scope |
| [KB-SDP-052](../../../KanBan/active/%23052--Change--Project-Leader-and-SAD-orchestration.md) | in-progress | Choose contracts within the linked scope |
| [KB-SDP-054](../../../KanBan/backlog/%23054--Proposal--PG-attention-and-remote-coordination.md) | backlog | Choose contracts within the linked scope |
| [KB-SDP-066](../../../KanBan/backlog/%23066--Proposal--Revision-bound-code-facts.md) | backlog | Choose contracts within the linked scope |
| [KB-SDP-068](../../../KanBan/backlog/%23068--Proposal--Role-specific-assignment-context.md) | backlog | Choose contracts within the linked scope |
| [KB-SDP-069](../../../KanBan/backlog/%23069--Proposal--Bounded-Blueprint-program.md) | backlog | Choose contracts within the linked scope |
| [KB-SDP-070](../../../KanBan/backlog/%23070--Proposal--Headless-PG-progression.md) | backlog | Choose contracts within the linked scope |
| [KB-SDP-067](../../../KanBan/backlog/%23067--Proposal--SDL-candidate-checks.md) | backlog | Choose contracts within the linked scope |

Plan active for review preparation. Approval remains open.
Record actual results and open obligations before handoff to [C04](../04-Design/DesignPlan.md#c04).
First recheck the predecessor, scope and approvals. Preserve the
[creation snapshot](../../.sessions/abe47307a01d7aa6c1fe96919a5f04e30e53ba82b826ba59b2a17eb772ac32e3.md).

## T001 — Draft for owner review

2026-12-23. The owner authorized preparation through design and
implementation planning for review. Applied SDP, Project Leader 1.1.0,
Planning, Architect and Traceability. One writer under
[the scope check](session-%230028--C01-Study-and-owner-led-baseline.md#extended-owner-authority-and-concurrent-work-check).
No product or pilot edits. Source contributions retained under the
[card map](../01-Mandate/Cards.md). EVT-PM-SDP-000289 records the plan action.

Mapped local control, four new logical units, source and model ownership and failure handling. M3 proposes one transition authority across three entrypoints. Architecture acceptance remains open. The next draft may use this input provisionally.
A change reopens affected downstream checks. No approval, implementation
grant or automatic advancement is implied.

## T002 — Review amendment

2026-12-24. The owner requested the complete follow-up for Activity 0009. Separated language adapters, independent verification, the live controller and write enforcement from sole Session authority. See [coordinating turn](session-%230031--C04-Detailed-design-and-governed-SDL-delta.md#t003--bounded-review-revision) for skills and preflight. M1–M2 revised, M3 awaits explicit owner disposition. No implementation selection.
