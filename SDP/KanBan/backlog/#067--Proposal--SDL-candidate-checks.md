# Check approved SDL obligations against a code candidate

| Field | Value |
| --- | --- |
| id | KB-SDP-067 |
| project | SDP |
| type | Proposal |
| CardState | backlog |
| created | 2026-12-23T00:19:24.233997+00:00 |
| source | Owner request for PG completion planning, 2026-12-23 · [Session 0007 T060](../../Sessions/session-%230007--Project_governance.md#t060--pg-completion-planning-authority-and-preflight) |
| Systems | SDL, SDPTOOL |

## Need

A change can pass all functional tests while bypassing an approved service boundary. Review needs a reproducible account of which design obligations were checked, violated or remain unknown.

## Proposal

Translate explicit approved bindings and required, preserved and prohibited relationships into candidate-specific checks. Combine compiler facts with trusted build and behavioral profiles. Attach evidence to the existing verification path.

## Decisions to make

Choose the minimum enforceable rule set, reachability limits and handling of generated or dynamic behavior. Keep manual findings distinguishable from compiler facts.

## Acceptance

Reject a direct forbidden dependency with successful functional tests. Reject a wrong behavioral result with correct types. Pass the corrected candidate and invalidate a reused result after relevant drift. Missing mandatory evidence blocks advancement.

## Dependencies and limits

Consume [KB-SDP-066](%23066--Proposal--Revision-bound-code-facts.md). Coordinate KB-SDP-004, KB-SDP-050 and KB-SDL-006. Exclude a claim of full semantic equivalence or hidden new SDL semantics.

## Next action

Write a two-case oracle for one allowed port and one forbidden direct call before implementing a checker.

## Worklog and revisions

| Time (RFC3339) | Actor / event | Work, finding or decision | Evidence / remaining work |
| --- | --- | --- | --- |
| 2026-12-23T00:19:24.233997+00:00 | codex · EVT-KB-SDP-000482 | Registered for planning. Proposed contributions to C02–C04, C07, C12, checks X04, X05, X10. | T060. Bind the Activity and plan after allocation. |
| 2026-12-23T00:22:47.989177+00:00 | codex · EVT-KB-SDP-000498 | Test structural and behavior failures separately from KB050 model assessment. | [ACTIVITY-SDP-0009](../../Activities/Activity-0009--Complete-ProjectGovernance-from-owner-intent-to-verified-delivery/Roadmap.md) · [PLAN-SDP-0031](../../Activities/Activity-0009--Complete-ProjectGovernance-from-owner-intent-to-verified-delivery/03-Requirements/Plan.md), [PLAN-SDP-0032](../../Activities/Activity-0009--Complete-ProjectGovernance-from-owner-intent-to-verified-delivery/04-Design/ArchitecturePlan.md), [PLAN-SDP-0033](../../Activities/Activity-0009--Complete-ProjectGovernance-from-owner-intent-to-verified-delivery/04-Design/DesignPlan.md), [PLAN-SDP-0034](../../Activities/Activity-0009--Complete-ProjectGovernance-from-owner-intent-to-verified-delivery/05-Implementation/Plan.md), [PLAN-SDP-0035](../../Activities/Activity-0009--Complete-ProjectGovernance-from-owner-intent-to-verified-delivery/06-Verification/Plan.md). Await scope selection. |
| 2026-12-23T01:17:36.666937+00:00 | codex · EVT-KB-SDP-000508 | C04 binds candidate checks to a separate conformance evaluator with X04 and X05 as independent negative controls. | [Study and review](../../Activities/Activity-0009--Complete-ProjectGovernance-from-owner-intent-to-verified-delivery/05-Implementation/Session-plans.md) |
| 2026-12-24T00:53:58.241497+00:00 | codex · EVT-KB-SDP-000515 | C07 requires an independently sealed E1–E5 set, missing obligation and weakened test controls before acceptance. | [Study and review](../../Activities/Activity-0009--Complete-ProjectGovernance-from-owner-intent-to-verified-delivery/04-Design/Analysis.md) |
