# PGF3-C1b Session design and verified model handoff

Session0007 T054, 2026-12-21, ACTIVITY-SDP-0008. Scoped implementation and
verification under PLAN-SDP-0018. See the [operator sequence](../../../../SDPTool/governance/README.md#session-design-decisions-and-model-promotion-pgf3-c1b),
[handoff contract](../../../04--Design/SDPTool/ProjectGovernance/Session-Model-Handoff.md)
and [completion map](Completion-status-T048.md).

## What changed

- A trusted owner can approve, request changes or reject a specific review
  revision. The canonical record retains the underlying assessment, binding,
  task bytes digest, writable and protected scope, WORK history and required
  Blueprint. Only approval can admit the exact task. Repeated requests share
  receipts. Controller-only callers cannot submit or replay decisions.
- Start, resume, host dispatch, evidence gates and disposition recheck live
  sources. The launch view includes a bounded design brief, not an independent
  assignment. A stopped assignment can be retired by owner-directed design
  rework. The previous assessment and failed evidence remain addressable.
- Model promotion uses existing explicit provider operations. The checked
  code result supplies the evidence reference. When required, the owner gate
  pins the candidate before release. Disposition requires owner confirmation
  of exact lineage and current provider state. The CLI and JSON action catalog
  add two operations. MCP provides inspection only for model promotion, with
  17 tools or 20 under the explicit host grant.

## Candidate and model

[Manifest](evidence-T054/candidate.json) pins the product changes against 863b592,
the [diagnostic task](evidence-T054/design-task.json), source and lab identities.
ModelGovernance created SessionLifecycle checkpoint 00004. SDL check and static
viewpoints yielded 36 diagrams in 101 files. Blueprint constraints pass against
proposal ObservedBaseline. Neither that proposal nor this project WORK is a
released design. No project model acceptance or product release occurred.

## pg_lab journey

[Focused Go output](evidence-T054/model-journey.log) records the final exercise
under session-pgf3-t054-verified at lab commit
`a2872072dfd5567d2e2e9385309ff2f0d7411604`. Earlier tracked lab paths were unchanged.
The lab Session stays active because a broader contribution remains open.

1. Freeze a synthetic baseline, branch two WORK models from it and integrate
   their disjoint SDL changes into a third WORK. Check the combined graph and
   generate the retained NOW/TARGET Blueprint after the Session assessment.
   Checked static views for the combined revision contain two diagrams in 33
   files. The review brief identifies eight allowed changes and one unknown.
2. Simulate authenticated roles through the service test boundary. Start from
   the approved revision. Run the actual Go test `TestReadAfterWrite` with an
   intentionally ineffective write. The test fails and verification refuses.
   Rework retires the run. Reselect, reassess, obtain fresh fixture approval,
   implement storage and rerun the same test. Both test logs are retained.
3. Check the passing candidate and simulate independent review. Freeze a
   CANDIDATE and refuse missing or substituted model pins. Accept the exact
   result and candidate with a fixture owner. Unreleased closure refuses.
   Promote fixture RELEASE 0.2.0 with the verified code digest and checks path.
4. Refuse a controller-only release confirmation and a changed candidate.
   Interrupt disposition after a file effect, replay the same resume request
   and verify card metadata, links, ledger, trace and claim release.
   KB-SDP-002 completes. KB-SDP-001 stays active with remaining scope.
   Reopening from private state through the compiled CLI reports current
   coverage and step done. Twelve observed wire objects pass schema validation.

Reproduce the service exercise from SDPTool with Go 1.27.1 using
`go test ./governance -run '^TestSessionModelJourney$' -count=1 -v`.
For a retained lab, set PG_DESIGN_LAB_ROOT to a new project path and
PG_DESIGN_LAB_STATE to an isolated directory outside it. The final private
state, local CLI, model views and diagnostic Blueprint are retained outside Git
under `~/.cache/sdp-workstation/T054/`. This is machine-local evidence.

## Additional checks and limits

Targeted checks exercised stale tasks, WORK and Blueprint events, partial start,
owner-only decisions, changed duplicate requests, no-design behavior, rework,
CLI/JSON/MCP parity and the original owner route. A separate full disposition
test requires a Blueprint for context while preserving unchanged design. It
retains review checks without manufacturing a model release. After this final
distinction the design and unchanged journeys passed again in temporary
fixtures, and the compiled CLI reproduced the saved lab view byte-for-byte. Model tests reject identical
source from a different parent, stale accepted heads, model-only evidence and
a textual merge introducing duplicate SDL identities. Model, Blueprint, controller,
MCP, presentation and application package checks passed. The migration contract
test initially reported the two additions. Comparison found zero modified
original descriptors. The frozen fixture is unchanged and focused architecture
and compiled consumer checks pass. Vet passed for the affected Go packages.

This evidence does not establish native SAD participation, a real owner decision,
independent product review, two simultaneous native Sessions, an interrupted
model promotion or a full supported-version matrix. No new native agent was
launched and no claim is made about full PG completion. The
[adapter assessment](../../../04--Design/SDPTool/ProjectGovernance/Execution-and-Remote-Adapters.md)
is design input only.
