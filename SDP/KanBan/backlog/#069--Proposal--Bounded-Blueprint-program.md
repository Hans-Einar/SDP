# Compile a bounded Blueprint program for one Session step

| Field | Value |
| --- | --- |
| id | KB-SDP-069 |
| project | SDP |
| type | Proposal |
| CardState | backlog |
| created | 2026-12-23T00:19:24.235659+00:00 |
| source | Owner request for PG completion planning, 2026-12-23 · [Session 0007 T060](../../Sessions/session-%230007--Project_governance.md#t060--pg-completion-planning-authority-and-preflight) |
| Systems | SDPTOOL |

## Need

A prose instruction does not reliably define order, authority, retries or proof. PG needs a typed representation of what the selected step can do and what it must return.

## Proposal

Derive a validated immutable instruction graph from the approved step, policy and Blueprint. Bind typed operands, dependencies, evidence, retry limits and role. Use existing Session operations for every effect.

## Decisions to make

Choose the smallest versioned instruction set, compatibility rules, digest inputs and which tasks require a fresh agent, trusted handler or owner decision.

## Acceptance

Compile identical inputs twice with identical results. Reject cycles, stale pins, arbitrary commands, unregistered handlers and grant expansion. Show a complete implementation, test, review and explicit decision with candidate-bound receipts.

## Dependencies and limits

Coordinate KB-SDP-037/038/052 and [KB-SDP-068](%23068--Proposal--Role-specific-assignment-context.md). Exclude a second durable scheduler, arbitrary bytecode, prompt-based approval and imperative reinterpretation of structural SDL.

## Next action

Compile one existing step on paper and identify which operations the Go core already owns.

## Worklog and revisions

| Time (RFC3339) | Actor / event | Work, finding or decision | Evidence / remaining work |
| --- | --- | --- | --- |
| 2026-12-23T00:19:24.235659+00:00 | codex · EVT-KB-SDP-000484 | Registered for planning. Proposed contributions to C03, C04, C09, checks X08, X10. | T060. Bind the Activity and plan after allocation. |
| 2026-12-23T00:22:47.992024+00:00 | codex · EVT-KB-SDP-000500 | Validate one bounded step without a second source of Session state. | [ACTIVITY-SDP-0009](../../Activities/Activity-0009--Complete-ProjectGovernance-from-owner-intent-to-verified-delivery/Roadmap.md) · [PLAN-SDP-0032](../../Activities/Activity-0009--Complete-ProjectGovernance-from-owner-intent-to-verified-delivery/04-Design/ArchitecturePlan.md), [PLAN-SDP-0033](../../Activities/Activity-0009--Complete-ProjectGovernance-from-owner-intent-to-verified-delivery/04-Design/DesignPlan.md), [PLAN-SDP-0034](../../Activities/Activity-0009--Complete-ProjectGovernance-from-owner-intent-to-verified-delivery/05-Implementation/Plan.md), [PLAN-SDP-0035](../../Activities/Activity-0009--Complete-ProjectGovernance-from-owner-intent-to-verified-delivery/06-Verification/Plan.md). Await scope selection. |
| 2026-12-23T01:17:36.667971+00:00 | codex · EVT-KB-SDP-000509 | C04 proposes one step projection. C09 must demonstrate deterministic compilation and privilege refusal before effects. | [Study and review](../../Activities/Activity-0009--Complete-ProjectGovernance-from-owner-intent-to-verified-delivery/05-Implementation/Session-plans.md) |
| 2026-12-24T00:53:58.243423+00:00 | codex · EVT-KB-SDP-000517 | C08 consumes the C04 example. C09 compiles it with deterministic selection, evidence and recompile rules. | [Study and review](../../Activities/Activity-0009--Complete-ProjectGovernance-from-owner-intent-to-verified-delivery/04-Design/Instruction.md) |
