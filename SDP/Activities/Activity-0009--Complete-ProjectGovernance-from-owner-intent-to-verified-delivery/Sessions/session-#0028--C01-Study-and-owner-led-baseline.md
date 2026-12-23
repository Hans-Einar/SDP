# C01 Study and owner-led baseline

## Session roadmap

T060 registration only. No Session turn or dispatch. Await the
[owner decision](../Decision.md) and C00 before selecting M1.
Sequence only. Equal slots show order without estimates.

```mermaid
gantt
    title C01 sequence only
    dateFormat YYYY-MM-DD
    section 02-Study
    PLANNED Replay and paths :m1,2000-01-01,1d
    PLANNED Compare evidence :m2,after m1,1d
    PLANNED Recommend slice :m3,after m2,1d
```

| State | Step | Outcome | Requires | Evidence |
| --- | --- | --- | --- | --- |
| planned | [C01-M1](../03-Requirements/Plan.md#c01-m1) | Replay and paths | C00 | Pending |
| planned | [C01-M2](../03-Requirements/Plan.md#c01-m2) | Compare evidence | M1 | Pending |
| planned | [C01-M3](../03-Requirements/Plan.md#c01-m3) | Recommend slice | M2 | Pending |

| Field | Value |
| --- | --- |
| Session reference | SESSION-SDP-0028 |
| Status | planned |
| Primary card | [KB-SDP-052](../../../KanBan/active/%23052--Change--Project-Leader-and-SAD-orchestration.md) |
| Snapshot date | 2026-12-23 |
| Activity | ACTIVITY-SDP-0009 |
| Phase | 02-Study |
| Phase contributions | 02-Study, 03-Requirements |
| Plan | PLAN-SDP-0031 |
| Predecessor | SESSION-SDP-0007 |
| Milestones | PLAN-SDP-0031:C01-M1, PLAN-SDP-0031:C01-M2, PLAN-SDP-0031:C01-M3 |

## Goal

Write only the study and decision log. Compare PGF7-C1a, PGF3-C1b and the later consultation without reproducing private inputs. Record an actual owner response or show the wait. A pending pilot decision blocks its implementation only. Study existing evidence and isolated examples without acting for the owner.

## Linked records

- milestone: [PLAN-SDP-0031:C01-M1](../03-Requirements/Plan.md#c01-m1)
- milestone: [PLAN-SDP-0031:C01-M2](../03-Requirements/Plan.md#c01-m2)
- milestone: [PLAN-SDP-0031:C01-M3](../03-Requirements/Plan.md#c01-m3)
- plan: [PLAN-SDP-0031](../03-Requirements/Plan.md)
- predecessor: [SESSION-SDP-0007](../../../Sessions/session-%230007--Project_governance.md)

## Inputs and handoff

Project Leader with owner and SAD leads the [written plan](../03-Requirements/Plan.md#c01). Follow the
[baseline](../02-Study/Baseline.md), [case register](../06-Verification/Acceptance.md) and
[handoff rules](../Roadmap.md#handoff). Preserve the separate pilot decision.
Planning permits no code edits or model mutation.

| Contribution | Initial card state | Intended result |
| --- | --- | --- |
| [KB-SDP-050](../../../KanBan/active/%23050--Proposal--Semantic-blueprints.md) | gate-review | Recommend slice within the linked scope |
| [KB-SDP-052](../../../KanBan/active/%23052--Change--Project-Leader-and-SAD-orchestration.md) | in-progress | Recommend slice within the linked scope |
| [KB-SDP-058](../../../KanBan/backlog/%23058--Proposal--PG-usefulness-and-overhead-measures.md) | backlog | Recommend slice within the linked scope |
| [KB-SDP-059](../../../KanBan/onHold/%23059--Proposal--Compiled-model-code-and-runtime-context.md) | onHold | Recommend slice within the linked scope |
| [KB-SDP-066](../../../KanBan/backlog/%23066--Proposal--Revision-bound-code-facts.md) | backlog | Recommend slice within the linked scope |
| [KB-SDP-068](../../../KanBan/backlog/%23068--Proposal--Role-specific-assignment-context.md) | backlog | Recommend slice within the linked scope |

The plan document is ready for discussion and its lifecycle is planned.
Record actual results and open obligations before handoff to [C02](../03-Requirements/Plan.md#c02).
First recheck the predecessor, scope and approvals. Preserve the
[creation snapshot](../../.sessions/15c684c09a98a7ce5baa0ebaf4c1d57c9e5c938f5e94233e00a0dc614a76d48a.md).
