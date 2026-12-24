# Resume one eligible PG action safely on a headless host

| Field | Value |
| --- | --- |
| id | KB-SDP-070 |
| project | SDP |
| type | Proposal |
| CardState | backlog |
| created | 2026-12-23T00:19:24.236487+00:00 |
| source | Owner request for PG completion planning, 2026-12-23 · [Session 0007 T060](../../Sessions/session-%230007--Project_governance.md#t060--pg-completion-planning-authority-and-preflight) |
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

Reuse KB-SDP-038/052 and [KB-SDP-069](%23069--Proposal--Bounded-Blueprint-program.md). Keep local inbox and reply authority. KB-SDP-054 owns the external coordination project. Do not start a daemon or enable a timer as a side effect of planning.

## Next action

Specify a transition table for idle, eligible, live, uncertain, waiting for owner, failed and complete using existing state names.

## Worklog and revisions

| Time (RFC3339) | Actor / event | Work, finding or decision | Evidence / remaining work |
| --- | --- | --- | --- |
| 2026-12-23T00:19:24.236487+00:00 | codex · EVT-KB-SDP-000485 | Registered for planning. Proposed contributions to C03, C04, C09–C11, checks X09, X11, X12. | T060. Bind the Activity and plan after allocation. |
| 2026-12-23T00:22:47.993432+00:00 | codex · EVT-KB-SDP-000501 | Reconcile one unattended action independently of KB037 observability. | [ACTIVITY-SDP-0009](../../Activities/Activity-0009--Complete-ProjectGovernance-from-owner-intent-to-verified-delivery/Roadmap.md) · [PLAN-SDP-0032](../../Activities/Activity-0009--Complete-ProjectGovernance-from-owner-intent-to-verified-delivery/04-Design/ArchitecturePlan.md), [PLAN-SDP-0033](../../Activities/Activity-0009--Complete-ProjectGovernance-from-owner-intent-to-verified-delivery/04-Design/DesignPlan.md), [PLAN-SDP-0034](../../Activities/Activity-0009--Complete-ProjectGovernance-from-owner-intent-to-verified-delivery/05-Implementation/Plan.md), [PLAN-SDP-0018](../../05--Implementation/SDPTool/ProjectGovernance/Plan.md), [PLAN-SDP-0035](../../Activities/Activity-0009--Complete-ProjectGovernance-from-owner-intent-to-verified-delivery/06-Verification/Plan.md). Await scope selection. |
| 2026-12-23T01:17:36.668700+00:00 | codex · EVT-KB-SDP-000510 | C04 models one scheduled pass and uncertain-host reconciliation. C09 and C11 retain actual runtime evidence obligations. | [Study and review](../../Activities/Activity-0009--Complete-ProjectGovernance-from-owner-intent-to-verified-delivery/05-Implementation/Session-plans.md) |
| 2026-12-24T00:53:58.244394+00:00 | codex · EVT-KB-SDP-000518 | C05 requires reservation before contact. C09 and C11 extend controller reconciliation, generation fencing and sustained recovery. No scheduler enabled. | [Study and review](../../Activities/Activity-0009--Complete-ProjectGovernance-from-owner-intent-to-verified-delivery/04-Design/Supervision.md) |
