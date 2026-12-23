# Developing SDP

The first four [Activities](Activities/README.md) are completed: SDPTool
restructuring, Activity management, readable SDL browsing and one shared SDPTool
installation. Canonical SDPTool/gh-sdp2.3.0 and XFMD0.11 are publicly delivered;
[Activity4 verification](Activities/Activity-0004--Single-SDPTool-installation/06-Verification/Verification.md)
retains exact-source tests, independent review and public consumer evidence.
[Activity5](Activities/Activity-0005--SDP-2-3-1-release-and-HEOS-rollout/01-Mandate/Mandate.md)
is completed: signed SDP/gh-sdp2.3.1 is published and HEOS is upgraded from2.2.0.
[MAINT-SDP-0020](Maintenance/R231/Plan.md) retains qualification and live-upgrade
evidence. The [Activity catalog](Activities/README.md) now records
held 0008 and [active PG completion planning in 0009](Activities/Activity-0009--Complete-ProjectGovernance-from-owner-intent-to-verified-delivery/Decision.md).

The owner authorized integrating all SDP work into main on 2026-11-14.
[Development history](Development-Branch-Stack.md) records the preserved branch
stack and integration. Earlier planning and study records remain historical;
current Activity commands and record contracts are described in
[Activity records](ProjectManagement/Activity-records.md).

This area gathers development work for the SDP product itself.

## Current process structure

Owner application of KB-SDP-001, 2026-09-25: this project now uses the five
numbered phase directories. SDPTool is the first product feature designed through
them; code remains in SDPTool, with no nested SDP project.

| Phase | Responsibility / abstraction | First feature artifact |
| --- | --- | --- |
| 01--Mandate | Owner assignment and stakeholders; process input, not a new A-level | [Mandate](01--Mandate/Mandate.md) |
| 02--Requirements | Needs, goals and functional intent, A0/A1 | [SDPTool requirements](02--Requirements/SDPTool.md) |
| 03--Architecture | Containers and internal ownership, A2/A3 | [SDPTool architecture](03--Architecture/SDPTool.md) and [SDL model](03--Architecture/SDPTool.design) |
| 04--Design | Detailed behavior and contracts, A4 | [SDPTool contract work](04--Design/SDPTool.md) |
| 05--Implementation | Phases, milestones, realization and evidence, A5 | [SDPTool implementation plan](05--Implementation/SDPTool.md) |

Studies belong within the phase that needs them. One model can support viewpoints
at multiple levels; a folder does not assign every model fact the same level.
The shared records below remain project-wide. The later IU1–IU3 delivery
implements versioned profile installation and consumer discovery; this does not
mean every consuming project has been upgraded.

## Authored system sources

New system models follow [SDL source organization](SDL/README.md), under
SDP/SDL/<Ecosystem>/<System>/ with Containers, Shared, Contracts, Scenarios, Governance and
system-owned SDUI screens. Numbered folders remain homes for authored process
inputs, decisions, plans and generated reader views. Their earlier model links
above are still authoritative: no existing .design files were moved by this
convention update. KB-SDP-020 owns the remaining shared-model migration.
[Template maintenance](Maintenance/TS1/Plan.md) records distribution and limits.

The [ecosystem catalog](SDL/Catalog.md) indexes the new tool boundary models.
[PLAN-SDP-0008](03--Architecture/Ecosystems/Plan.md) records their scope, current
implementation evidence and reproducible SDL validation/navigation.

## Shared project records

- [KanBan](KanBan/README.md): conversation findings, prioritization and active assignments.
- [Card worklogs and Git diff](KanBan/History.md): content history during active work.
- [R1 housekeeping](Maintenance/R1/Plan.md): migration map, document inventory and verification.
- [R2 document consolidation](Maintenance/R2/Plan.md): active contracts, dated proposals and status corrections.
- [Traceability](Traceability/README.md): existing implementation ledger and relations.
- [Sprints](Sprints/README.md), [verification](Verification/README.md) and [review](CodeReview/README.md).
- [Usage study](Studies/UsageAnalysis/README.md): dated Issue #5 material.
- [Historical bootstrap](History/legacy-bootstrap/README.md): retired root copies, not installation sources.

Templates live in Template; language implementations have their own directories.
KanBan tracks proposal handling, not implementation evidence. KB-SDP-001 is the
accepted structure decision; KB-SDP-010 retains its separate editorial review.

The remaining structure/consolidation package is in [R3](Maintenance/R3/Plan.md).
Its five-phase profile is applied locally; installed consumer facts retain their
authority until that project selects a supported migration.
CardState distinguishes review from ongoing work.

## Shared management — PM1

[One KanBan board](KanBan/README.md) contains SDP, SDL and SDUI cards.
[ProjectManagement](ProjectManagement/README.md) owns their history together with
Scrums, Sprints, Maintenance, CodeReview and Refactor. [Scrum-0001](Agents/Scrum/Scrum--%230001--Backlog-and-project-management.md)
selects [MAINT-SDP-0001](Maintenance/PM1/Plan-and-Evidence.md), without a new wrapper
card or forced Sprint. Traceability records system changes and links to that history.

## Current planning and completed installation work

[MAINT-SDP-0003](Maintenance/IU1/Plan.md) completed versioned process configuration,
safe installation/upgrades and truthful target Maintenance reports. Live consumer
rollout remains separately selected.

[MAINT-SDP-0004](Maintenance/PL1/Plan.md) completed KB-SDP-029's typed plans,
scaled Git policy and Planning skill. Read [Plans](ProjectManagement/Plans.md)
for the shared contract; keep one authoritative plan per selected work item.

## Main integration and next studies

[MAINT-SDP-0005 MergePlan](Maintenance/MP1/MergePlan.md) integrated the verified
stack through sdp-vNow into main on 2026-09-26. Main promotion commit:
2f0256f7e822ef2965e8f3d287095f1d90eac46c. The old tag preserves the original
main; Issue #7-specific work remains excluded. [Evidence](Maintenance/MP1/Evidence.md)
records actual CI, merge identities and the administrative closeout boundary.
New working branches target main. Integration does not publish a Toolkit release
or upgrade any consuming project.

The shared backlog retains the owner's next studies: KB-SDP-031 for SDL-derived
assignment bundles/blueprints, KB-SDP-032 for practical viewpoint feedback through
XFMD, and KB-SDP-033 for gh-sdp/XFMD adoption with a bounded SDL design pilot.
These are unselected studies, not delivered features or automatic follow-up work.
