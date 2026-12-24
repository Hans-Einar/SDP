# Revision-bound code facts for model endpoints

| Field | Value |
| --- | --- |
| id | KB-SDP-066 |
| project | SDP |
| type | Proposal |
| CardState | backlog |
| created | 2026-12-23T00:19:24.232860+00:00 |
| source | Owner request for PG completion planning, 2026-12-23 · [Session 0007 T060](../../Sessions/session-%230007--Project_governance.md#t060--pg-completion-planning-authority-and-preflight) |
| Systems | SDL, SDPTOOL |

## Need

An agent needs to find the actual declaration, callers and implementation sites for an SDL endpoint without searching the entire repository. A filename and a symbol string leave identity, build variant and evidence uncertain.

## Proposal

Expose a small, portable set of source facts with provenance through language adapters. Begin with one Go package graph. Compare indexed navigation via SCIP with direct compiler queries. Exercise a small TypeScript example before freezing the interface.

## Decisions to make

Choose supported build variants, index refresh policy, cache ownership and a fallback for absent or corrupt indexes. Preserve language-specific uncertainty and confidence limits.

## Acceptance

Rebuilding identical inputs yields the same normalized facts and stable references. Bind an interface, two implementations and a caller, then distinguish a rename, ambiguity, an excluded build and a missing target. Invalidate on relevant source, overlay, dependency, configuration or tool changes.

## Dependencies and limits

Feed [KB-SDP-067](%23067--Proposal--SDL-candidate-checks.md) and [KB-SDP-068](%23068--Proposal--Role-specific-assignment-context.md). KB-SDP-004 retains traceability policy. Exclude a universal parser, full runtime call graph and broad source ingestion.

## Next action

Compare the compiler and an available index on the same pinned endpoint and document precision, coverage and cost.

## Worklog and revisions

| Time (RFC3339) | Actor / event | Work, finding or decision | Evidence / remaining work |
| --- | --- | --- | --- |
| 2026-12-23T00:19:24.232860+00:00 | codex · EVT-KB-SDP-000481 | Registered for planning. Proposed contributions to C01–C04, C06, checks X02, X03. | T060. Bind the Activity and plan after allocation. |
| 2026-12-23T00:22:47.987506+00:00 | codex · EVT-KB-SDP-000497 | Measure declaration identity and stale variants independently of KB004 policy. | [ACTIVITY-SDP-0009](../../Activities/Activity-0009--Complete-ProjectGovernance-from-owner-intent-to-verified-delivery/Roadmap.md) · [PLAN-SDP-0031](../../Activities/Activity-0009--Complete-ProjectGovernance-from-owner-intent-to-verified-delivery/03-Requirements/Plan.md), [PLAN-SDP-0032](../../Activities/Activity-0009--Complete-ProjectGovernance-from-owner-intent-to-verified-delivery/04-Design/ArchitecturePlan.md), [PLAN-SDP-0033](../../Activities/Activity-0009--Complete-ProjectGovernance-from-owner-intent-to-verified-delivery/04-Design/DesignPlan.md), [PLAN-SDP-0034](../../Activities/Activity-0009--Complete-ProjectGovernance-from-owner-intent-to-verified-delivery/05-Implementation/Plan.md). Await scope selection. |
| 2026-12-23T01:07:38.994947+00:00 | codex · EVT-KB-SDP-000505 | C01 found the production Go method missing from the sampled SCIP implementation relationships. Require compiler confirmation for mandatory coverage. | [Study and review](../../Activities/Activity-0009--Complete-ProjectGovernance-from-owner-intent-to-verified-delivery/02-Study/Findings.md) |
| 2026-12-24T00:53:58.240536+00:00 | codex · EVT-KB-SDP-000514 | C06 proposes SourceFacts/1, independent build roots, wiring and mixed-language coverage. TypeScript remains feasibility only. | [Study and review](../../Activities/Activity-0009--Complete-ProjectGovernance-from-owner-intent-to-verified-delivery/04-Design/Analysis.md) |
