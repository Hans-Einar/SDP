# PG integrated verification and owner disposition

| Field | Value |
| --- | --- |
| id | PLAN-SDP-0035 |
| project | SDP |
| state | planned |
| PlanType | VerificationPlan |
| BranchPolicy | current |
| CommitPolicy | milestone |
| Systems | SDPTOOL, SDL |
| source | ACTIVITY-SDP-0009 · Session 0007 T060 · EVT-PM-SDP-000283 |

## Outcome and authority

Establish the exact support claim for one PG candidate. Use the original cases and any explicitly selected additions. Feed the existing PGF7–9 gates. Only the owner decides completion, exceptions and transfers.

Only [planning](../01-Mandate/Mandate.md) is authorized. Follow the
[owner gate](../Decision.md) and [roadmap](../Roadmap.md) before selection.
Use the [baseline](../02-Study/Baseline.md) and [existing PGF plan](../../../05--Implementation/SDPTool/ProjectGovernance/Plan.md)
as inputs. Keep prior decisions, existing claim boundaries and the separate
pilot gate. No Hub implementation, issue #61, Ponsse, external deployment or release.

## Git policy and verification

Use the current development line `sdp/pg-session-design` with scoped milestone
commits. Recheck concurrent work, grants, card selection and candidate pins
before execution. No direct development on main or the handoff branch.
A PR, merge or release needs its own authority.

All steps below are pending. Follow the [case register](Acceptance.md) for
checks and the [handoff rules](../Roadmap.md#handoff) for accepted inputs.
Record actual outputs, failed attempts, decisions and remaining risks under
the milestone with links to evidence in its phase. Refer design and code proof
to the affected system trace. Keep management transitions in the shared ledger.

## C12

**Integrated candidate verification** · 06-Verification · Conditional proposal

Lead — Independent verifier and fresh product reviewer. Inputs — C11 and all selected functional scope.

Contributions — [KB-SDP-038](../../../KanBan/active/%23038--Proposal--Codex-app-server-development-client.md), [KB-SDP-052](../../../KanBan/active/%23052--Change--Project-Leader-and-SAD-orchestration.md), [KB-SDP-067](../../../KanBan/backlog/%23067--Proposal--SDL-candidate-checks.md), [KB-SDP-068](../../../KanBan/backlog/%23068--Proposal--Role-specific-assignment-context.md), [KB-SDP-069](../../../KanBan/backlog/%23069--Proposal--Bounded-Blueprint-program.md), [KB-SDP-070](../../../KanBan/backlog/%23070--Proposal--Headless-PG-progression.md), [KB-SDP-054](../../../KanBan/backlog/%23054--Proposal--PG-attention-and-remote-coordination.md).

Supply PGF7-C1 and the technical part of PGF8. Save a candidate manifest, negative runs, matching reruns, per-case verdicts and independent PG findings under 06-Verification. No product edits inside verification.

### C12-M1

**Pin build.** Pin one PG build, supported hosts, test repositories, model lineage, policies and fixtures. Reconcile every PG-A case and added requirement with live plan state. Pin all 51 rows to the candidate and identify unsatisfied closure evidence.

### C12-M2

**Run combined matrix.** Execute the combined native matrix including owner rejection and change, repair, model drift, shared-card retention, real conflict, interruption, CLI takeover and exact release evidence. Exercise selected local/remote steering. Include actual owner review, both independent Sessions, interrupted promotion and C11 restoration.

### C12-M3

**Independent review.** Obtain independent review of PG itself. Record findings, fixes and affected reruns. Produce the final case-by-case verdict and residual risks on one candidate. Verify independence from implementation. Reopen affected cases on any material fix.

**Stop or recover.** Invalidate dependent results after any relevant change. Separate prior fixture evidence from the end-to-end verdict.

## C13

**Owner trial and closeout** · 06-Verification · Conditional proposal

Lead — Owner with Project Leader. Inputs — C12 reviewed candidate.

Contributions — [KB-SDP-038](../../../KanBan/active/%23038--Proposal--Codex-app-server-development-client.md), [KB-SDP-052](../../../KanBan/active/%23052--Change--Project-Leader-and-SAD-orchestration.md), [KB-SDP-054](../../../KanBan/backlog/%23054--Proposal--PG-attention-and-remote-coordination.md), [KB-SDP-070](../../../KanBan/backlog/%23070--Proposal--Headless-PG-progression.md).

Supply the owner part of PGF8 and PGF9. Record the real trial, owner decision and a disposition per obligation including remote Steering. Retain timeline rendering in KB043. Leave merge and distribution to separate decisions.

### C13-M1

**Real trial.** Owner runs a representative task, steers it, resumes it, checks the actual result and explains remaining work using only supported surfaces. Record friction and requested changes. Record a real owner decision and observed control after disconnect. Keep remote proof distinct.

### C13-M2

**Reconcile scope.** Resolve PGF9, remote Steering, old plan commitments, extension scope and remaining transfers explicitly. Reconcile milestones, cards, Sessions, model disposition and linked evidence with the ledger. Apply the remote trial or signed transfer rule. Preserve open scope and residual risk.

### C13-M3

**Owner verdict.** Record owner verdict and precise scope, documentation, known limitations and maintenance handoff. Prepare the agreed combined PR only when authorized and ready. Keep merge and publication separately controlled. Require explicit final acceptance and separate authority for any external action.

**Stop or recover.** A rejected result returns to the responsible milestone. Keep overall completion open if any mandatory outcome or owner decision is missing.

**2026-12-24 · Review revision** · EVT-PM-SDP-000298 · [Basis](Acceptance.md) · [Owner decision pending](../Revision.md)

C12–13 retain integrated evidence, independent review, actual owner trial and separate remote disposition. No candidate or trial selected.

**T006 · 2026-12-27** · EVT-PM-SDP-000303 · [KB-SDP-054](../../../KanBan/backlog/%23054--Proposal--PG-attention-and-remote-coordination.md) · [SDPTool integration handoff](../04-Design/SDPHub.md)

C12–13 preserve PGF9/X12. Require separate live evidence or explicit transfer even if the mailbox works.
