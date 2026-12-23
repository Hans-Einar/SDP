# C04 Detailed design and governed SDL delta

## Session roadmap

T060 registration only. No Session turn or dispatch. Await the
[owner decision](../Decision.md) and C03 before selecting M1.
Sequence only. Equal slots show order without estimates.

```mermaid
gantt
    title C04 sequence only
    dateFormat YYYY-MM-DD
    section 04-Design
    PLANNED Establish ancestry :m1,2000-01-01,1d
    PLANNED Model change :m2,after m1,1d
    PLANNED Review exact design :m3,after m2,1d
```

| State | Step | Outcome | Requires | Evidence |
| --- | --- | --- | --- | --- |
| planned | [C04-M1](../04-Design/DesignPlan.md#c04-m1) | Establish ancestry | C03 | Pending |
| planned | [C04-M2](../04-Design/DesignPlan.md#c04-m2) | Model change | M1 | Pending |
| planned | [C04-M3](../04-Design/DesignPlan.md#c04-m3) | Review exact design | M2 | Pending |

| Field | Value |
| --- | --- |
| Session reference | SESSION-SDP-0031 |
| Status | planned |
| Primary card | [KB-SDP-052](../../../KanBan/active/%23052--Change--Project-Leader-and-SAD-orchestration.md) |
| Snapshot date | 2026-12-23 |
| Activity | ACTIVITY-SDP-0009 |
| Phase | 04-Design |
| Phase contributions | 04-Design |
| Plan | PLAN-SDP-0033 |
| Predecessor | SESSION-SDP-0030 |
| Milestones | PLAN-SDP-0033:C04-M1, PLAN-SDP-0033:C04-M2, PLAN-SDP-0033:C04-M3 |

## Goal

Write design records here. Model changes require separate grants in canonical SDL WORK. Bind validation, reviewed merge ancestry, defects and approved scope by digest. Keep the pilot and PG approvals independent. No production edits before approval. Changes requested produce another WORK revision and impact review. Never invent a RELEASE for a first design.

## Linked records

- milestone: [PLAN-SDP-0033:C04-M1](../04-Design/DesignPlan.md#c04-m1)
- milestone: [PLAN-SDP-0033:C04-M2](../04-Design/DesignPlan.md#c04-m2)
- milestone: [PLAN-SDP-0033:C04-M3](../04-Design/DesignPlan.md#c04-m3)
- plan: [PLAN-SDP-0033](../04-Design/DesignPlan.md)
- predecessor: [SESSION-SDP-0030](session-%230030--C03-Architecture-and-trust-boundaries.md)

## Inputs and handoff

SAD with model custodian leads the [written plan](../04-Design/DesignPlan.md#c04). Follow the
[baseline](../02-Study/Baseline.md), [case register](../06-Verification/Acceptance.md) and
[handoff rules](../Roadmap.md#handoff). Preserve the separate pilot decision.
Planning permits no code edits or model mutation.

| Contribution | Initial card state | Intended result |
| --- | --- | --- |
| [KB-SDP-050](../../../KanBan/active/%23050--Proposal--Semantic-blueprints.md) | gate-review | Review exact design within the linked scope |
| [KB-SDP-052](../../../KanBan/active/%23052--Change--Project-Leader-and-SAD-orchestration.md) | in-progress | Review exact design within the linked scope |
| [KB-SDP-066](../../../KanBan/backlog/%23066--Proposal--Revision-bound-code-facts.md) | backlog | Review exact design within the linked scope |
| [KB-SDP-067](../../../KanBan/backlog/%23067--Proposal--SDL-candidate-checks.md) | backlog | Review exact design within the linked scope |
| [KB-SDP-068](../../../KanBan/backlog/%23068--Proposal--Role-specific-assignment-context.md) | backlog | Review exact design within the linked scope |
| [KB-SDP-069](../../../KanBan/backlog/%23069--Proposal--Bounded-Blueprint-program.md) | backlog | Review exact design within the linked scope |
| [KB-SDP-070](../../../KanBan/backlog/%23070--Proposal--Headless-PG-progression.md) | backlog | Review exact design within the linked scope |
| [KB-SDP-059](../../../KanBan/onHold/%23059--Proposal--Compiled-model-code-and-runtime-context.md) | onHold | Review exact design within the linked scope |

The plan document is ready for discussion and its lifecycle is planned.
Record actual results and open obligations before handoff to [C05](../../../05--Implementation/SDPTool/ProjectGovernance/Plan.md#c05).
First recheck the predecessor, scope and approvals. Preserve the
[creation snapshot](../../.sessions/2a4546042d4c6e74b288d476184152be4a3bf102df5595db27dfb20810d334dd.md).
