# C04 Detailed design and governed SDL delta

## Session roadmap

T006 · 2026-12-27. Optional SDPHub boundary proposed. C04-M3 awaits owner disposition.
Sequence only. Equal slots represent order without duration estimates.

```mermaid
gantt
    title C04 sequence only
    dateFormat YYYY-MM-DD
    section 04-Design
    COMPLETED Establish ancestry :done,m1,2000-01-01,1d
    COMPLETED Model change :done,m2,after m1,1d
    WAITING Review exact design :m3,after m2,1d
```

| State | Step | Outcome | Requires | Evidence |
| --- | --- | --- | --- | --- |
| completed | [C04-M1](../04-Design/DesignPlan.md#c04-m1) | Establish ancestry | C03 draft | [Design](../04-Design/Design.md) · Ancestry recorded |
| completed | [C04-M2](../04-Design/DesignPlan.md#c04-m2) | Model change | M1 | [Design](../04-Design/Design.md) · Validated SDL |
| waiting | [C04-M3](../04-Design/DesignPlan.md#c04-m3) | Review exact design | M2 | [WORK 00006](../04-Design/Revision-evidence.md) · [Owner decisions](../Revision.md) |

| Field | Value |
| --- | --- |
| Session reference | SESSION-SDP-0031 |
| Status | active |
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
Production edits are excluded. Only C04 may update the specifically authorized SDL WORK.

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

Plan active for review preparation. Approval remains open.
Record actual results and open obligations before handoff to [C05](../../../05--Implementation/SDPTool/ProjectGovernance/Plan.md#c05).
First recheck the predecessor, scope and approvals. Preserve the
[creation snapshot](../../.sessions/2a4546042d4c6e74b288d476184152be4a3bf102df5595db27dfb20810d334dd.md).

## T001 — Draft for owner review

2026-12-23. The owner authorized preparation through design and
implementation planning for review. Applied SDP, Project Leader 1.1.0,
Planning, Architect and Traceability. One writer under
[the scope check](session-%230028--C01-Study-and-owner-led-baseline.md#extended-owner-authority-and-concurrent-work-check).
No product or pilot edits. Source contributions retained under the
[card map](../01-Mandate/Cards.md). EVT-PM-SDP-000290 records the plan action.

Validated SessionLifecycle WORK 00005 and produced a diagnostic Blueprint against the preserved 00004 design. M3 includes the review walkthrough. No owner acceptance or implementation authorization has been recorded. The next draft may use this input provisionally.
A change reopens affected downstream checks. No approval, implementation
grant or automatic advancement is implied.

### C04-M3 implementation planning

Registered [C05–C11 with milestone and predecessor references](../05-Implementation/Session-plans.md).
Keep C12–13 conditional. The owner requested an external ChatGPT review.
Await requirements, architecture and design disposition before selecting
any implementation work. Pilot scope and approval remain separate.

EVT-KB-SDP-000511 moves KB052 to gate-review for the specific [review package](../Review.md).
The implementation-plan proposals remain conditional. Next record owner
feedback against these pins, amend affected documents and WORK if needed,
and reconcile Activity membership before any execution decision.

Final preparation. Verified clean WORK status, management and Toolkit
checks, the Activity catalog, all snapshots, new predecessor and operation
pins, lifecycle holds and working links. A separate review export includes
the generated views and Blueprint. No external upload or product execution.

## T002 — Public review copy

2026-12-23. The owner requested GitHub access to the review documents
and a short prompt for ChatGPT. Applied the SDP and Project Leader
coordination rules for this C04-M3 handoff. Published the scoped
[review entrypoint](https://github.com/Hans-Einar/SDP/blob/99813d9656a375af2155df38809455a5b085ae57/PG-Review/Start.md)
on docs/pg-review-36773b9 from the 36773b9 export. The branch contains
the combined document, eleven smaller parts, comparison SDL and the ZIP.
Checked the entrypoint through GitHub and matched the public downloads
of Start.md, Review.md and the archive byte for byte without credentials.
The development branch, private pilot records and main were not pushed.
KB052 remains at gate-review. Await review findings and owner disposition
before changing the design or selecting execution.

## T003 — Bounded review revision

2026-12-24. The owner requested the complete [follow-up](https://github.com/Hans-Einar/SDP/blob/d56047836c8b51da62ac38b773f8ab86e293275a/PG-Review/PG-Codex-oppfolging-36773b9.md)
and [design review](https://github.com/Hans-Einar/SDP/blob/d56047836c8b51da62ac38b773f8ab86e293275a/PG-Review/PG-designgjennomgang-36773b9.md),
particularly supervision and portable analysis. Apply SDP, Project Leader
1.1.0, architecture, planning and traceability routines. Keep C02–04 under
owner review. Plan C05–11 only.

Preflight at bb337dba on sdp/pg-session-design. Since 36773b9 only the
review handoff changed. Matched the packet sources, WORK 00005 and
Blueprint output hashes. Seven worktrees checked including committed
ancestry and dirty state. Six older release checkouts have no competing
changes here. Exclude the local ledger lock. No competing identity found.
0008 held with 0007 paused, 0009 active, 052 at gate-review, separate
050 and held 059 untouched. Checked board, catalog, plans, model journals
and adopted store de5cb7e24d33 (no registered runs, Sessions, commands or
assignments). Separate pilot history 28909dfbd982 confers no grant.
Green for one writer revising these drafts and the clean SessionLifecycle
WORK only. Execution blocked by unresolved admission, host and owner gates.
No pilot, Hub, issue 61 or implementation changes.

Revised C02–C04 and the existing six plans, preserved the seven planned
implementation Sessions and amended their handoffs. Updated KB038, 052
and 066–070 without changing states. EVT-PM-SDP-000293 through 000298
and EVT-KB-SDP-000512 through 000518 record these amendments. The
[revision comparison](../04-Design/Revision-evidence.md) preserves
00005, validates WORK 00006 and records five unresolved mapping/provider
gaps. Checked local host schemas only. No runtime trial. See the
[decision list](../Revision.md) before any implementation selection.

Planning checks confirmed unchanged membership and historical prefixes,
51 register rows, 25 scenarios, seven planned boundaries and 21 revised
milestones. Management and Toolkit validation passed. Next obtain owner
disposition on C02–04. No transfer, launch, implementation or publication
until separately authorized.

## T004 — GitHub handoff of the completed revision

2026-12-26. The owner requested a local completion check and authorized
pushing existing work to GitHub. Applied SDP 1.2.0 and Project Leader 1.1.0.
The linked assignment still resolved to d560478. T003 had already delivered
the requested revision. Pushed the existing development history through
[25c861b](https://github.com/Hans-Einar/SDP/commit/25c861b4c4b7415829be26e408bb06c1457e8910)
to sdp/pg-session-design. Verified the remote ref and GitHub file identities
for the [decision memo](../Revision.md), supervision, analysis, model evidence
and Session plans. The unauthenticated memo download matched the local bytes.

KB052 remains at gate-review. Activity 0009 awaits owner disposition of
C02–C04 before any execution selection. No implementation, pilot activity,
merge or release was authorized by this handoff.

## T005 — Verified GitHub handoffs and a possible mailbox

2026-12-26. The owner requested routine pushes of finished work so the
next reviewer can find it, and suggested a small web interface for exchanges
between Codex and ChatGPT. The previous [handoff](https://github.com/Hans-Einar/SDP/commit/f4c90024c8664cd676e5de55e3afa6a0e5f6f3bd)
confirmed the [revision](../Revision.md). Updated the repository
[handoff instructions](../../../../AGENTS.md#required-github-handoff--owner-decision-2026-12-26)
to require a verified working-branch push and a link at each delivery.

The existing [KB054](../../../KanBan/backlog/%23054--Proposal--PG-attention-and-remote-coordination.md)
and [coordination design](../../../03--Architecture/ProjectGovernance/Attention-and-Remote-Coordination.md)
cover this need. A first exchange could use one GitHub discussion thread
per review through a dedicated issue, with a message ID, author, intended
recipient, Session, exact commit, review link, pending question and reply
reference. Show who is expected to act next. Keep replies advisory and
distinguish receipt from owner approval. A later authenticated web inbox
could project that exchange. No issue, listener or external service started.

Read the SDP entrypoint, document workflow, Project Leader and Architect
guidance, current board and review records. Remote-only coordination at
f4c9002. Local worktrees and running hosts were outside observation.
No change to WORK 00006, plan membership, selected scope or card states.
KB052 remains at gate-review. Next obtain owner disposition on C02–C04.

## T006 — Optional SDPHub integration review

2026-12-27. The owner selected a separate optional SDPHub project and
requested the [SDP-side contract](https://github.com/Hans-Einar/SDP/blob/d50ecfd5b4d20aad43281cfa55804fb96c8b30cc/PG-Review/SDP-Agent-SDPHub.md)
on GitHub before implementation. The Hub owns the mailbox independently
of GitHub. This supersedes the T005 Issues suggestion. GitHub still hosts
design handoffs. Applied SDP 1.2.0, Project Leader 1.1.0, Architect 2.1.0,
Planning 1.0.0, Traceability 2.0.0 and the concurrent-work preflight.

Recovered the development line from f4c9002 through d00c88a (T005 and
handoff policy only). Compared seven SDP worktrees, committed ancestry,
dirty inventory, active cards and Sessions, catalog, ID namespaces and
model heads. Six old release trees have deletions only and no unique
commits. Exclude the untracked history lock. 0008 held, 0009 active,
0029–0030 paused, 0031 active, KB052 at gate-review. Adopted generation
de5cb7e24d33 has no registered runs, assignments, Sessions or host commands.
Separate pilot state gives no grant. Clean SessionLifecycle 00006, 32
completed model journals. Reuse KB054 for the connector and KB052 for
local authority. No new identities or competing writers found.

Direct coordination with the existing Hub agent confirmed their local
design/mailbox-mvp at 1c755576391af142830128b6b96a4bd51402ac64, with
no remote at inspection. Their M1 is a separate single-project browser
demo. They own the wire proposal and fake client. Green for this agent's
SDP-only contract and planning records. Hold implementation and model
changes. Recheck the boundary and grants before any later selection.

[SDPTool handoff](../04-Design/SDPHub.md) and
[synthetic examples](../04-Design/Evidence/SDPHub/Examples.json)
refine C02–04 and the existing C12–13 evidence boundary. Updated
PLAN-SDP-0031–0035 under EVT-PM-SDP-000299–000303 and KB054/052
under EVT-KB-SDP-000519–000520. The prior control API remains historical.
No new board item, plan, membership, model or execution grant.

Management and Toolkit checks passed. Verified schema examples, source
and operation correlation, relative links, catalog and ledger continuity,
51 case owners, seven unchanged implementation Sessions, 21 milestones
and matching WORK/Blueprint pins. These are document and structural
checks only. Next review the interface and unresolved fixture decisions
with both maintainers. C05-M1 is independent and still requires owner
selection and admission. Remote Steering remains open.
