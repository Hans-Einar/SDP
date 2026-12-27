# PG design and model review

| Field | Value |
| --- | --- |
| id | PLAN-SDP-0033 |
| project | SDP |
| state | active |
| PlanType | DesignPlan |
| BranchPolicy | current |
| CommitPolicy | milestone |
| Systems | SDPTOOL, SDL |
| source | ACTIVITY-SDP-0009 · Session 0007 T060 · EVT-PM-SDP-000281 |

## Outcome and authority

Demonstrate one approved change, its preserved contracts and its invalidation rules. Derive views from validated SDL facts. Keep proposed bindings and instruction profiles outside SDL semantics pending review.

The owner authorized design preparation for review under the [mandate](../01-Mandate/Mandate.md). Follow the
[owner gate](../Decision.md) and [roadmap](../Roadmap.md) before selection.
Use the [baseline](../02-Study/Baseline.md) and [existing PGF plan](../../../05--Implementation/SDPTool/ProjectGovernance/Plan.md)
as inputs. Keep prior decisions, existing claim boundaries and the separate
pilot gate. No Hub implementation, issue #61, Ponsse, external deployment or release.

## Git policy and verification

Use the current development line `sdp/pg-session-design` with scoped milestone
commits. Recheck concurrent work, grants, card selection and candidate pins
before execution. No direct development on main or the handoff branch.
A PR, merge or release needs its own authority.

Draft delivered. The owner decision remains open. Follow the [case register](../06-Verification/Acceptance.md) for
checks and the [handoff rules](../Roadmap.md#handoff) for accepted inputs.
Record actual outputs, failed attempts, decisions and remaining risks under
the milestone with links to evidence in its phase. Refer design and code proof
to the affected system trace. Keep management transitions in the shared ledger.

## C04

**Detailed design and governed SDL delta** · 04-Design · Review draft

Lead — SAD with model custodian. Inputs — C03.

Contributions — [KB-SDP-050](../../../KanBan/active/%23050--Proposal--Semantic-blueprints.md), [KB-SDP-052](../../../KanBan/active/%23052--Change--Project-Leader-and-SAD-orchestration.md), [KB-SDP-066](../../../KanBan/backlog/%23066--Proposal--Revision-bound-code-facts.md), [KB-SDP-067](../../../KanBan/backlog/%23067--Proposal--SDL-candidate-checks.md), [KB-SDP-068](../../../KanBan/backlog/%23068--Proposal--Role-specific-assignment-context.md), [KB-SDP-069](../../../KanBan/backlog/%23069--Proposal--Bounded-Blueprint-program.md), [KB-SDP-070](../../../KanBan/backlog/%23070--Proposal--Headless-PG-progression.md), [KB-SDP-059](../../../KanBan/onHold/%23059--Proposal--Compiled-model-code-and-runtime-context.md).

Write design records here. Model changes require separate grants in canonical SDL WORK. Bind validation, reviewed merge ancestry, defects and approved scope by digest. Keep the pilot and PG approvals independent.

**Progress** · EVT-PM-SDP-000290 · [Design](Design.md) · [SESSION-SDP-0031](../Sessions/session-%230031--C04-Detailed-design-and-governed-SDL-delta.md)

Validated SessionLifecycle WORK 00005 and produced a diagnostic Blueprint against the preserved 00004 design. M3 includes the review walkthrough. No owner acceptance or implementation authorization has been recorded.

### C04-M1

**Establish ancestry.** Inventory actual RELEASE and WORK revisions, existing ProjectGovernance models and unresolved model gates. Record uncovered behavior. Branch WORK from known ancestry or declare a new baseline.

### C04-M2

**Model change.** Model relevant states, guards, channels, contract endpoints, owners, failure/recovery and handoffs. Generate validated NOW/TARGET views and a concrete Blueprint sample. Specify typed inputs, bindings, versioning, budgets, migration and approval invalidation.

### C04-M3

**Review exact design.** Walk one happy path, a shortcut, stale review, rejected design and interrupted attempt with SAD and the owner. Archive the exact decision and validated pins. Publish design delta, model coverage gaps and a proposed sequence of bounded ImplementationPlan milestones.

**Stop or recover.** No production edits before approval. Changes requested produce another WORK revision and impact review. Never invent a RELEASE for a first design.

[Generated views, model pins and open obligations](Model-evidence.md).

**2026-12-24 · Review revision** · EVT-PM-SDP-000295 · [Basis](Revision-evidence.md) · [Owner decision pending](../Revision.md)

C04-M3 revised WORK to 00006 after review. Verified the structural delta and omission control. Runtime evidence and owner approval remain open.

**T006 · 2026-12-27** · EVT-PM-SDP-000301 · [KB-SDP-054](../../../KanBan/backlog/%23054--Proposal--PG-attention-and-remote-coordination.md) · [SDPTool integration handoff](SDPHub.md)

C04-M3 compares the peer draft, records the optional boundary and proposes fixtures without changing WORK 00006.
