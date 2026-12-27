# PG completion roadmap · 2026-12-27

[Current owner review](Revision.md) · [Earlier review](Review.md) · [Authority](Decision.md) · [Mandate](01-Mandate/Mandate.md) · [Cards](01-Mandate/Cards.md) · [Baseline](02-Study/Baseline.md) · [Acceptance](06-Verification/Acceptance.md) · [Registration](01-Mandate/Registration.md)

**ACTIVITY-SDP-0009 is active through design and implementation planning.** Use one main agent in dependency order.
The link in each contribution opens the single written plan section with its
three deliverables, controls and recovery rule. Session numbers below come from
the catalog. One planned document gives no permission to dispatch an agent.
C00 ran in the existing context. C01–11 have a real predecessor chain. The owner selected
[implementation planning](05-Implementation/Session-plans.md). C12 and C13
remain conditional until candidate and trial selection.

| State | Contribution and phase | Session | Plan and milestone keys | Predecessor or required decision | Lead coverage |
| --- | --- | --- | --- | --- | --- |
| Completed | [C00 Baseline, ownership and transition](../../05--Implementation/SDPTool/ProjectGovernance/Plan.md#c00) · 01-Mandate | [SESSION-SDP-0007](../../Sessions/session-%230007--Project_governance.md) | PLAN-SDP-0018 · [C00-M1](../../05--Implementation/SDPTool/ProjectGovernance/Plan.md#c00-m1), [C00-M2](../../05--Implementation/SDPTool/ProjectGovernance/Plan.md#c00-m2), [C00-M3](../../05--Implementation/SDPTool/ProjectGovernance/Plan.md#c00-m3) | T060 under 0008 | Ownership map |
| Completed | [C01 Study and owner-led baseline](03-Requirements/Plan.md#c01) · 02-Study | [SESSION-SDP-0028](Sessions/session-%230028--C01-Study-and-owner-led-baseline.md) | PLAN-SDP-0031 · [C01-M1](03-Requirements/Plan.md#c01-m1), [C01-M2](03-Requirements/Plan.md#c01-m2), [C01-M3](03-Requirements/Plan.md#c01-m3) | C00 and transition decision | Path and cost baseline |
| Review pending | [C02 Requirements and acceptance contract](03-Requirements/Plan.md#c02) · 03-Requirements | [SESSION-SDP-0029](Sessions/session-%230029--C02-Requirements-and-acceptance-contract.md) | PLAN-SDP-0031 · [C02-M1](03-Requirements/Plan.md#c02-m1), [C02-M2](03-Requirements/Plan.md#c02-m2), [C02-M3](03-Requirements/Plan.md#c02-m3) | C01 study and hold boundaries | Original and proposed predicates |
| Review pending | [C03 Architecture and trust boundaries](04-Design/ArchitecturePlan.md#c03) · 04-Design | [SESSION-SDP-0030](Sessions/session-%230030--C03-Architecture-and-trust-boundaries.md) | PLAN-SDP-0032 · [C03-M1](04-Design/ArchitecturePlan.md#c03-m1), [C03-M2](04-Design/ArchitecturePlan.md#c03-m2), [C03-M3](04-Design/ArchitecturePlan.md#c03-m3) | C02 requirements selection | Trust and failure boundaries |
| Review pending | [C04 Detailed design and governed SDL delta](04-Design/DesignPlan.md#c04) · 04-Design | [SESSION-SDP-0031](Sessions/session-%230031--C04-Detailed-design-and-governed-SDL-delta.md) | PLAN-SDP-0033 · [C04-M1](04-Design/DesignPlan.md#c04-m1), [C04-M2](04-Design/DesignPlan.md#c04-m2), [C04-M3](04-Design/DesignPlan.md#c04-m3) | C03 architecture decision | X01 |
| Planned | [C05 Native handoff and first vertical slice](../../05--Implementation/SDPTool/ProjectGovernance/Plan.md#c05) · 05-Implementation | [SESSION-SDP-0032](Sessions/session-%230032--C05-Native-handoff-and-first-vertical-slice.md) | PLAN-SDP-0018 · [C05-M1](../../05--Implementation/SDPTool/ProjectGovernance/Plan.md#c05-m1), [C05-M2](../../05--Implementation/SDPTool/ProjectGovernance/Plan.md#c05-m2), [C05-M3](../../05--Implementation/SDPTool/ProjectGovernance/Plan.md#c05-m3) | C04 accepted, sole admission and read-only trial grant | PGF3, PG-A06, PG-A17, PG-A21 |
| Planned | [C06 Source facts and binding resolution](05-Implementation/Plan.md#c06) · 05-Implementation | [SESSION-SDP-0033](Sessions/session-%230033--C06-Source-facts-and-binding-resolution.md) | PLAN-SDP-0034 · [C06-M1](05-Implementation/Plan.md#c06-m1), [C06-M2](05-Implementation/Plan.md#c06-m2), [C06-M3](05-Implementation/Plan.md#c06-m3) | C04 contracts, isolated fixture grant and C05-M1 handoff or approved split | X02, X03 |
| Planned | [C07 Model-to-code conformance](05-Implementation/Plan.md#c07) · 05-Implementation | [SESSION-SDP-0034](Sessions/session-%230034--C07-Model-to-code-conformance.md) | PLAN-SDP-0034 · [C07-M1](05-Implementation/Plan.md#c07-m1), [C07-M2](05-Implementation/Plan.md#c07-m2), [C07-M3](05-Implementation/Plan.md#c07-m3) | C06 and independent sealed expectations | PG-A07, X04, X05 |
| Planned | [C08 Context compiler and agent delivery](05-Implementation/Plan.md#c08) · 05-Implementation | [SESSION-SDP-0035](Sessions/session-%230035--C08-Context-compiler-and-agent-delivery.md) | PLAN-SDP-0034 · [C08-M1](05-Implementation/Plan.md#c08-m1), [C08-M2](05-Implementation/Plan.md#c08-m2), [C08-M3](05-Implementation/Plan.md#c08-m3) | C06, C07 evidence, C04 instruction and narrow owner scope | X06, X07 |
| Planned | [C09 Typed execution and unattended progress](05-Implementation/Plan.md#c09) · 05-Implementation | [SESSION-SDP-0036](Sessions/session-%230036--C09-Typed-execution-and-unattended-progress.md) | PLAN-SDP-0034 · [C09-M1](05-Implementation/Plan.md#c09-m1), [C09-M2](05-Implementation/Plan.md#c09-m2), [C09-M3](05-Implementation/Plan.md#c09-m3) | C05-M1, C07, C08 and approved automation limits | X08, X09 |
| Planned | [C10 Admission, concurrency and migration](../../05--Implementation/SDPTool/ProjectGovernance/Plan.md#c10) · 05-Implementation | [SESSION-SDP-0037](Sessions/session-%230037--C10-Admission-concurrency-and-migration.md) | PLAN-SDP-0018 · [C10-M1](../../05--Implementation/SDPTool/ProjectGovernance/Plan.md#c10-m1), [C10-M2](../../05--Implementation/SDPTool/ProjectGovernance/Plan.md#c10-m2), [C10-M3](../../05--Implementation/SDPTool/ProjectGovernance/Plan.md#c10-m3) | C05, C09 | PGF1, PGF2, PGF4, PG-A01, PG-A02, PG-A03, PG-A04, PG-A05, PG-A10, PG-A12, PG-A19, PG-A20, PG-A22, PG-A24, PG-A26, PG-A28, PG-A29, X10 |
| Planned | [C11 Recovery and sustained operation](../../05--Implementation/SDPTool/ProjectGovernance/Plan.md#c11) · 05-Implementation | [SESSION-SDP-0038](Sessions/session-%230038--C11-Recovery-and-sustained-operation.md) | PLAN-SDP-0018 · [C11-M1](../../05--Implementation/SDPTool/ProjectGovernance/Plan.md#c11-m1), [C11-M2](../../05--Implementation/SDPTool/ProjectGovernance/Plan.md#c11-m2), [C11-M3](../../05--Implementation/SDPTool/ProjectGovernance/Plan.md#c11-m3) | C10 | PGF5, PGF6, PG-A08, PG-A09, PG-A11, PG-A13, PG-A14, PG-A15, PG-A18, PG-A23, PG-A27, X11 |
| Conditional | [C12 Integrated candidate verification](06-Verification/Plan.md#c12) · 06-Verification | Unallocated | PLAN-SDP-0035 · [C12-M1](06-Verification/Plan.md#c12-m1), [C12-M2](06-Verification/Plan.md#c12-m2), [C12-M3](06-Verification/Plan.md#c12-m3) | C11 and all selected functional scope | PGF7, PG-A25, PG-A30 |
| Conditional | [C13 Owner trial and closeout](06-Verification/Plan.md#c13) · 06-Verification | Unallocated | PLAN-SDP-0035 · [C13-M1](06-Verification/Plan.md#c13-m1), [C13-M2](06-Verification/Plan.md#c13-m2), [C13-M3](06-Verification/Plan.md#c13-m3) | C12 reviewed candidate | PGF8, PGF9, PG-A16, X12 |

[Sole execution proposal](05-Implementation/Session-plans.md#sole-execution-membership) · [Revised evidence](04-Design/Revision-evidence.md).
The documented predecessor chain is preserved. C05-M1 is a read-only
trial after separate selection. C05-M2 waits for a real pilot grant and
write enforcement. If C08 is needed first, explicitly approve the isolated
C06–08 handoff, preserve unfinished C05 scope and return to it before C10.

**C04-M3 update.** The [SDPHub handoff](04-Design/SDPHub.md) adds an
optional connector proposal to KB054. C05–11 retain the same seven
Sessions and 21 milestones. Remote Steering still requires evidence or
explicit transfer at C12–13. No Hub dependency on the local path.

## What each plan owns

- [PLAN-SDP-0018](../../05--Implementation/SDPTool/ProjectGovernance/Plan.md) is active with execution paused in held 0008. C00 indexes T060.
  C05, C10 and C11 refine PGF1–6 in place. PGF7–9 retain the original
  closeout criteria. The earlier Session 0007 steps S3/S6 map to native
  delivery and admission, S4 to recovery and verification. S5 rendering
  remains outside completion. No new execution has been assigned.
- [PLAN-SDP-0031](03-Requirements/Plan.md) is the active RequirementPlan for study and
  requirement selection. It uses the [RoutineGovernance synthesis](../../02--Requirements/RoutineGovernance/Synthesis.md)
  and the existing [acceptance contract](../../04--Design/SDPTool/ProjectGovernance/Acceptance.md).
- [PLAN-SDP-0032](04-Design/ArchitecturePlan.md) is the active ArchitecturePlan for review under 04-Design.
  [PLAN-SDP-0033](04-Design/DesignPlan.md) is the active DesignPlan for review. Keep SDL history
  in the [canonical model area](../../SDL/ProjectGovernance/SDPTool/README.md).
- [PLAN-SDP-0034](05-Implementation/Plan.md) is a planned ImplementationPlan for the five
  additional needs. No overlapping reimplementation of host or ModelGovernance.
- [PLAN-SDP-0035](06-Verification/Plan.md) is the planned VerificationPlan. It owns
  integrated results, review and owner-trial evidence for the original plan.
  Neither 0034 nor 0035 grants work through the current descriptor.

## Handoff

Use the pinned packet, live product and model revisions in the baseline as
initial references. Refresh the catalog, Activity pins, store inventory,
worktrees, cards, plans, predecessors and model heads before each selection.
Verify role, scope, claims, exact inputs, test oracle and any applicable
owner or reviewer grants. Record the permitted read set, write paths and
prohibited changes per assignment. Only admitted work may alter a target.
Split large increments before dispatch and retain one authority for each effect.

At each milestone record actual input and output digests, timings if observed,
skill and role, accepted and rejected evidence, candidate, changed assumptions,
remaining risk, invalidation triggers and the next permitted action in the plan.
Update the Session roadmap and journal, board and management history together.
Resolve shared-card scope explicitly. Keep unfinished contributions visible.
A changed design requires updated WORK, impact review and renewed approvals.
Close only after exact model disposition where required. Use independent review
for the defined acceptance gates. No merge, release or pilot decision is delegated.
