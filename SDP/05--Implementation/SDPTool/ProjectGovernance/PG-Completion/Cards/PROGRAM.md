# Compile a bounded Blueprint program for one Session step

| Field | Value |
| --- | --- |
| id | {{allocated_id}} |
| project | SDP |
| type | Proposal |
| CardState | backlog |
| created | {{registration_time}} |
| source | Owner request for PG completion planning, 2026-12-23 · {{local_source}} |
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

Coordinate KB-SDP-037/038/052 and CONTEXT. Exclude a second durable scheduler, arbitrary bytecode, prompt-based approval and imperative reinterpretation of structural SDL.

## Next action

Compile one existing step on paper and identify which operations the Go core already owns.

## Worklog

{{registration_time}} — {{ledger_event}} — Registered for planning. Proposed contributions to C03, C04, C09, checks X08, X10. {{activity_and_plan_links}}
