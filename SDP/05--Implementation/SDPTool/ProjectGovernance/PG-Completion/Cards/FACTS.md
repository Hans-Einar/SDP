# Revision-bound code facts for model endpoints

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

An agent needs to find the actual declaration, callers and implementation sites for an SDL endpoint without searching the entire repository. A filename and a symbol string leave identity, build variant and evidence uncertain.

## Proposal

Expose a small, portable set of source facts with provenance through language adapters. Begin with one Go package graph. Compare indexed navigation via SCIP with direct compiler queries. Exercise a small TypeScript example before freezing the interface.

## Decisions to make

Choose supported build variants, index refresh policy, cache ownership and a fallback for absent or corrupt indexes. Preserve language-specific uncertainty and confidence limits.

## Acceptance

Rebuilding identical inputs yields the same normalized facts and stable references. Bind an interface, two implementations and a caller, then distinguish a rename, ambiguity, an excluded build and a missing target. Invalidate on relevant source, overlay, dependency, configuration or tool changes.

## Dependencies and limits

Feed CHECKS and CONTEXT. KB-SDP-004 retains traceability policy. Exclude a universal parser, full runtime call graph and broad source ingestion.

## Next action

Compare the compiler and an available index on the same pinned endpoint and document precision, coverage and cost.

## Worklog

{{registration_time}} — {{ledger_event}} — Registered for planning. Proposed contributions to C01–C04, C06, checks X02, X03. {{activity_and_plan_links}}
