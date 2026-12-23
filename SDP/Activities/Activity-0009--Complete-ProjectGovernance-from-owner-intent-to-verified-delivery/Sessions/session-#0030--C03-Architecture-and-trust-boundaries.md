# C03 Architecture and trust boundaries

## Session roadmap

T060 registration only. No Session turn or dispatch. Await the
[owner decision](../Decision.md) and C02 before selecting M1.
Sequence only. Equal slots show order without estimates.

```mermaid
gantt
    title C03 sequence only
    dateFormat YYYY-MM-DD
    section 04-Design
    PLANNED Trace responsibilities :m1,2000-01-01,1d
    PLANNED Compare boundaries :m2,after m1,1d
    PLANNED Choose contracts :m3,after m2,1d
```

| State | Step | Outcome | Requires | Evidence |
| --- | --- | --- | --- | --- |
| planned | [C03-M1](../04-Design/ArchitecturePlan.md#c03-m1) | Trace responsibilities | C02 | Pending |
| planned | [C03-M2](../04-Design/ArchitecturePlan.md#c03-m2) | Compare boundaries | M1 | Pending |
| planned | [C03-M3](../04-Design/ArchitecturePlan.md#c03-m3) | Choose contracts | M2 | Pending |

| Field | Value |
| --- | --- |
| Session reference | SESSION-SDP-0030 |
| Status | planned |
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
Planning permits no code edits or model mutation.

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

The plan document is ready for discussion and its lifecycle is planned.
Record actual results and open obligations before handoff to [C04](../04-Design/DesignPlan.md#c04).
First recheck the predecessor, scope and approvals. Preserve the
[creation snapshot](../../.sessions/abe47307a01d7aa6c1fe96919a5f04e30e53ba82b826ba59b2a17eb772ac32e3.md).
