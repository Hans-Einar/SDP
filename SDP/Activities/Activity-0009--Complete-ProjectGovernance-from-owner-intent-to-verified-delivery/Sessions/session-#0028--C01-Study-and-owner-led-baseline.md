# C01 Study and owner-led baseline

## Session roadmap

T001 · 2026-12-23. The owner selected drafting through implementation planning.
Sequence only. Equal slots represent order without duration estimates.

```mermaid
gantt
    title C01 sequence only
    dateFormat YYYY-MM-DD
    section 02-Study
    COMPLETED Replay and paths :done,m1,2000-01-01,1d
    COMPLETED Compare evidence :done,m2,after m1,1d
    COMPLETED Recommend slice :done,m3,after m2,1d
```

| State | Step | Outcome | Requires | Evidence |
| --- | --- | --- | --- | --- |
| completed | [C01-M1](../03-Requirements/Plan.md#c01-m1) | Replay and paths | C00 draft | [Read-only replay](../02-Study/Findings.md) |
| completed | [C01-M2](../03-Requirements/Plan.md#c01-m2) | Compare evidence | M1 | [Compiler and index](../02-Study/Findings.md) |
| completed | [C01-M3](../03-Requirements/Plan.md#c01-m3) | Recommend slice | M2 | [Recommendation](../02-Study/Findings.md) |

| Field | Value |
| --- | --- |
| Session reference | SESSION-SDP-0028 |
| Status | completed |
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
Production edits are excluded. Only C04 may update the specifically authorized SDL WORK.

| Contribution | Initial card state | Intended result |
| --- | --- | --- |
| [KB-SDP-050](../../../KanBan/active/%23050--Proposal--Semantic-blueprints.md) | gate-review | Recommend slice within the linked scope |
| [KB-SDP-052](../../../KanBan/active/%23052--Change--Project-Leader-and-SAD-orchestration.md) | in-progress | Recommend slice within the linked scope |
| [KB-SDP-058](../../../KanBan/backlog/%23058--Proposal--PG-usefulness-and-overhead-measures.md) | backlog | Recommend slice within the linked scope |
| [KB-SDP-059](../../../KanBan/onHold/%23059--Proposal--Compiled-model-code-and-runtime-context.md) | onHold | Recommend slice within the linked scope |
| [KB-SDP-066](../../../KanBan/backlog/%23066--Proposal--Revision-bound-code-facts.md) | backlog | Recommend slice within the linked scope |
| [KB-SDP-068](../../../KanBan/backlog/%23068--Proposal--Role-specific-assignment-context.md) | backlog | Recommend slice within the linked scope |

PLAN-SDP-0031 continues with the C02 draft.
Record actual results and open obligations before handoff to [C02](../03-Requirements/Plan.md#c02).
First recheck the predecessor, scope and approvals. Preserve the
[creation snapshot](../../.sessions/15c684c09a98a7ce5baa0ebaf4c1d57c9e5c938f5e94233e00a0dc614a76d48a.md).

## T001 — Owner starts the baseline study

2026-12-23. Owner approved holding 0008, activating 0009 and starting
C01. Preserve xhigh for the study and conserve quota. One accountable
agent, no delegation or separate review. Loaded SDP 1.2.0, Project Leader
1.1.0, Planning 1.0.0 and Architect 2.1.0. Applied the Session, KanBan,
typed planning and Activity routines. The [T061 preflight](../../../Sessions/session-%230007--Project_governance.md#t061--owner-selects-the-c01-study)
covers this transition. Study and decision records only. Inspect sources
in an isolated copy. No design or modeling activity is selected.

The [switch receipt](../01-Mandate/Operations/switch-0008-0009-result.json)
records operation `82d98219-c9d5-47b3-a19f-a6ca240c0474`. The pilot Session view matched the prior
revision 2 response byte for byte. No step selected, no model approval,
no host assignment. M1 retains the independent owner questions. Proceed
with M2 measurements under the study's independent-work provision.

### Extended owner authority and concurrent-work check

2026-12-23, same turn. The project-owner now requests the study,
requirements, architecture, detailed design including SDL, and implementation
Session plans for subsequent ChatGPT review. This extends C01 to preparation
of C02–C04 and C05–C11 planning. It authorizes one new revision of the
canonical PG SessionWorkflow WORK and derived review artifacts. It does
not constitute approval of the outputs, a pilot change, dispatch, model
release, implementation start, merge or publication. Keep role views distinct.

Rechecked T061 worktrees and scoped changes. The atomic switch left 0008
held with no running assignment. Preserve Session 0007, PLAN-SDP-0018,
KB050 and KB059 dispositions. The WORK is clean at 00004 and has no
competing local writer. Preserve its exact pre-change state. Re-evaluate
any old review on resumption. One writer for planning, model and shared
records. Green for a reviewed proposal and generated evidence only.
Use direct owner authority for draft sequencing across pending reviews.
Unknown external writers remain outside coverage. Loaded Traceability
2.0.0 and checked Versioning 2.0.0. No software version decision applies.

### Extended owner instruction and outcome

The study has delivered an evidence comparison and options. The two
production callers were found. The sampled SCIP relationships omitted the
production method. Require typed confirmation as a proposed control.
The pilot decision remains open. C02 receives the study, including missing
cost measurements and support questions. All source cards retain their
broader implementation or review work. This closes the study only.
