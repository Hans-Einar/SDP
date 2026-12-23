# Check approved SDL obligations against a code candidate

| Field | Value |
| --- | --- |
| id | {{allocated_id}} |
| project | SDP |
| type | Proposal |
| CardState | backlog |
| created | {{registration_time}} |
| source | Owner request for PG completion planning, 2026-12-23 · {{local_source}} |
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

Consume FACTS. Coordinate KB-SDP-004, KB-SDP-050 and KB-SDL-006. Exclude a claim of full semantic equivalence or hidden new SDL semantics.

## Next action

Write a two-case oracle for one allowed port and one forbidden direct call before implementing a checker.

## Worklog

{{registration_time}} — {{ledger_event}} — Registered for planning. Proposed contributions to C02–C04, C07, C12, checks X04, X05, X10. {{activity_and_plan_links}}
