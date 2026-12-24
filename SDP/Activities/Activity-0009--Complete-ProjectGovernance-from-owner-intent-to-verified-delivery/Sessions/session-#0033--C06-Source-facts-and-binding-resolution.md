# C06 Source facts and binding resolution

## Session roadmap

T001 of Session 0028 authorized planning only. No Session turn or dispatch. Await the
[owner decision](../Decision.md) and C04 contracts, isolated fixture grant and C05-M1 handoff or approved split before selecting M1.
Sequence only. Equal slots show order without estimates.

```mermaid
gantt
    title C06 sequence only
    dateFormat YYYY-MM-DD
    section 05-Implementation
    PLANNED Go facts :m1,2000-01-01,1d
    PLANNED Resolve sites :m2,after m1,1d
    PLANNED Portability :m3,after m2,1d
```

| State | Step | Outcome | Requires | Evidence |
| --- | --- | --- | --- | --- |
| planned | [C06-M1](../05-Implementation/Plan.md#c06-m1) | Go facts | C04 contracts, isolated fixture grant and C05-M1 handoff or approved split | Pending |
| planned | [C06-M2](../05-Implementation/Plan.md#c06-m2) | Resolve sites | M1 | Pending |
| planned | [C06-M3](../05-Implementation/Plan.md#c06-m3) | Portability | M2 | Pending |

| Field | Value |
| --- | --- |
| Session reference | SESSION-SDP-0033 |
| Status | planned |
| Primary card | [KB-SDP-052](../../../KanBan/active/%23052--Change--Project-Leader-and-SAD-orchestration.md) |
| Snapshot date | 2026-12-23 |
| Activity | ACTIVITY-SDP-0009 |
| Phase | 05-Implementation |
| Phase contributions | 05-Implementation |
| Plan | PLAN-SDP-0034 |
| Predecessor | SESSION-SDP-0032 |
| Milestones | PLAN-SDP-0034:C06-M1, PLAN-SDP-0034:C06-M2, PLAN-SDP-0034:C06-M3 |

## Goal

Only selected adapter and fixture paths. Record source manifests, per-variant symbol differences, unsupported edges and independent repeat digests. Keep raw indexes out of the repository. Unknown build context or unsupported dynamic edge stays unresolved. Never infer identity from a filename or similar spelling alone. Planning only. Await explicit design acceptance, scope reconciliation and a separate execution grant.

## Linked records

- milestone: [PLAN-SDP-0034:C06-M1](../05-Implementation/Plan.md#c06-m1)
- milestone: [PLAN-SDP-0034:C06-M2](../05-Implementation/Plan.md#c06-m2)
- milestone: [PLAN-SDP-0034:C06-M3](../05-Implementation/Plan.md#c06-m3)
- plan: [PLAN-SDP-0034](../05-Implementation/Plan.md)
- predecessor: [SESSION-SDP-0032](session-%230032--C05-Native-handoff-and-first-vertical-slice.md)

## Inputs and handoff

Master with language adapter Worker leads the [written plan](../05-Implementation/Plan.md#c06). Follow the
[baseline](../02-Study/Baseline.md), [case register](../06-Verification/Acceptance.md) and
[handoff rules](../Roadmap.md#handoff). Preserve the separate pilot decision.
Planning permits no code edits or model mutation.

| Contribution | Initial card state | Intended result |
| --- | --- | --- |
| [KB-SDP-004](../../../KanBan/backlog/%23004--Proposal--Design-traceability.md) | backlog | Portability within the linked scope |
| [KB-SDP-066](../../../KanBan/backlog/%23066--Proposal--Revision-bound-code-facts.md) | backlog | Portability within the linked scope |

The Session is planned only. Check its plan lifecycle and Activity membership before any work.
Record actual results and open obligations before handoff to [C07](../05-Implementation/Plan.md#c07).
First recheck the predecessor, scope and approvals. Preserve the
[creation snapshot](../../.sessions/e8b57af26918f54c2ed873304a9a53ba71115c3137adc314218f1e61e6cc4947.md).

## Proposed assignment boundary

Read the [reviewed inputs and admission prerequisites](../05-Implementation/Session-plans.md#before-the-first-assignment),
[WORK and Blueprint pins](../04-Design/Revision-evidence.md) and [technical design](../04-Design/Design.md).
An approved decision must replace these draft assumptions before launch.

- Proposed surfaces under SDPTool — blueprints and a bounded provider interface in governance. Narrow to actual files at selection.
- Scenarios — MissingProductionBindingStopsWork, DeliverScopedAssignment.
- Acceptance — X02–03. Start with the C01 port. Assert two production callers and one production adapter distinct from the two test doubles. Vary build, overlay and generated source. Missing SCIP relationships must not suppress compiler results. Prove rename and ambiguous binding handling.
- Stop and recover — Invalidate only affected cache entries. Revert to an explicit unknown if the required compiler profile cannot run. No repository-wide indexing mandate.

At each milestone link failed and successful receipts, candidate, tool and
model pins, scope disposition and remaining work to the selected plan.
No execution result has been recorded.

2026-12-24 · C04 planning revision only. See [scenario outcomes](../04-Design/Revision-evidence.md#scenario-outcomes) and [sole admission](../05-Implementation/Session-plans.md#sole-execution-membership). An isolated sample cannot close the pilot.
