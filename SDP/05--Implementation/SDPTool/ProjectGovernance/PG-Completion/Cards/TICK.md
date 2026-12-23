# Resume one eligible PG action safely on a headless host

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

An unattended machine must progress without duplicate dispatch, lost questions or endless no-op retries, even when the host or scheduler restarts.

## Proposal

Design a single-pass driver over the current controller. Check eligibility, lease and receipts, reconcile uncertain work and perform at most one admitted action. Emit a readable blocked, idle, waiting, progressed or terminal outcome.

## Decisions to make

Choose invocation, lease and time limits, retry semantics, meaningful progress criteria, operator controls and supported host profiles. Test app-server first. Additional launchers require equivalent guarantees.

## Acceptance

Race two invocations, interrupt a live attempt, drop an acknowledgement, hit a no-progress limit and reconnect through the CLI. Prove pending owner decisions stay pending, no duplicate action occurs and clear reasons reach the owner.

## Dependencies and limits

Reuse KB-SDP-038/052 and PROGRAM. Keep local inbox and reply authority. KB-SDP-054 owns the external coordination project. Do not start a daemon or enable a timer as a side effect of planning.

## Next action

Specify a transition table for idle, eligible, live, uncertain, waiting for owner, failed and complete using existing state names.

## Worklog

{{registration_time}} — {{ledger_event}} — Registered for planning. Proposed contributions to C03, C04, C09–C11, checks X09, X11, X12. {{activity_and_plan_links}}
