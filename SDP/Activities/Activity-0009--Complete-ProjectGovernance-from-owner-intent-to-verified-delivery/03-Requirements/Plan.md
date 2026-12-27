# PG scope and testable requirements

| Field | Value |
| --- | --- |
| id | PLAN-SDP-0031 |
| project | SDP |
| state | active |
| PlanType | RequirementPlan |
| BranchPolicy | current |
| CommitPolicy | milestone |
| Systems | SDPTOOL, SDL |
| source | ACTIVITY-SDP-0009 · Session 0007 T060 · EVT-PM-SDP-000279 |

## Outcome and authority

Turn the observed owner journeys into selected requirements. Compare the existing SDL-only brief with code-assisted options before proposing a support matrix. The owner decides required additions, thresholds and deferrals.

Owner selection EVT-PM-SDP-000285 initially selected the [C01 study](../Sessions/session-%230028--C01-Study-and-owner-led-baseline.md) only.
Use the [mandate](../01-Mandate/Mandate.md), [decision](../Decision.md) and [roadmap](../Roadmap.md) before proceeding to C02.
Use the [baseline](../02-Study/Baseline.md) and [existing PGF plan](../../../05--Implementation/SDPTool/ProjectGovernance/Plan.md)
as inputs. Keep prior decisions, existing claim boundaries and the separate
pilot gate. No Hub implementation, issue #61, Ponsse, external deployment or release.

## Git policy and verification

Use the current development line `sdp/pg-session-design` with scoped milestone
commits. Recheck concurrent work, grants, card selection and candidate pins
before execution. No direct development on main or the handoff branch.
A PR, merge or release needs its own authority.

C01 study delivered. The owner selected the C02 draft for review. Follow the [case register](../06-Verification/Acceptance.md) for
checks and the [handoff rules](../Roadmap.md#handoff) for accepted inputs.
Record actual outputs, failed attempts, decisions and remaining risks under
the milestone with links to evidence in its phase. Refer design and code proof
to the affected system trace. Keep management transitions in the shared ledger.

## C01

**Study and owner-led baseline** · 02-Study · Study delivered

Lead — Project Leader with owner and SAD. Inputs — C00.

Contributions — [KB-SDP-050](../../../KanBan/active/%23050--Proposal--Semantic-blueprints.md), [KB-SDP-052](../../../KanBan/active/%23052--Change--Project-Leader-and-SAD-orchestration.md), [KB-SDP-058](../../../KanBan/backlog/%23058--Proposal--PG-usefulness-and-overhead-measures.md), [KB-SDP-059](../../../KanBan/onHold/%23059--Proposal--Compiled-model-code-and-runtime-context.md), [KB-SDP-066](../../../KanBan/backlog/%23066--Proposal--Revision-bound-code-facts.md), [KB-SDP-068](../../../KanBan/backlog/%23068--Proposal--Role-specific-assignment-context.md).

Write only the study and decision log. Compare PGF7-C1a, PGF3-C1b and the later consultation without reproducing private inputs. Record an actual owner response or show the wait.

[EVT-PM-SDP-000287 · Evidence for M1–M3](../02-Study/Findings.md). Pilot questions remain with the owner. No approval inferred.

### C01-M1

**Replay and paths.** Replay the last valid pilot state read-only. With the owner, continue the outstanding SAD discussion. Trace one no-design and one design path and mark each real, manual or missing boundary.

### C01-M2

**Compare evidence.** Compare existing SDL-only context against compiler and index options using the same small example. Record symbol accuracy, unresolved edges, startup cost, prompt size and exploratory reads where measurable.

### C01-M3

**Recommend slice.** Deliver a reuse inventory, alternatives and cost table, failure examples, pilot decision state and a recommended first slice. Ask which profiles and earlier holds may change. Record unavailable measurements.

**Stop or recover.** A pending pilot decision blocks its implementation only. Study existing evidence and isolated examples without acting for the owner.

## C02

**Requirements and acceptance contract** · 03-Requirements · Review draft

Lead — Project Leader with requirements owner. Inputs — C01 study.

Contributions — [KB-SDP-036](../../../KanBan/backlog/%23036--Proposal--Request-routines-and-process-control.md), [KB-SDP-037](../../../KanBan/backlog/%23037--Proposal--Observable-routine-state-machine.md), [KB-SDP-038](../../../KanBan/active/%23038--Proposal--Codex-app-server-development-client.md), [KB-SDP-042](../../../KanBan/backlog/%23042--Proposal--Goal-oriented-sessions-and-roadmaps.md), [KB-SDP-050](../../../KanBan/active/%23050--Proposal--Semantic-blueprints.md), [KB-SDP-052](../../../KanBan/active/%23052--Change--Project-Leader-and-SAD-orchestration.md), [KB-SDP-059](../../../KanBan/onHold/%23059--Proposal--Compiled-model-code-and-runtime-context.md), [KB-SDP-066](../../../KanBan/backlog/%23066--Proposal--Revision-bound-code-facts.md), [KB-SDP-067](../../../KanBan/backlog/%23067--Proposal--SDL-candidate-checks.md), [KB-SDP-068](../../../KanBan/backlog/%23068--Proposal--Role-specific-assignment-context.md).

Write a requirements delta and case crosswalk under 03-Requirements. Preserve RoutineGovernance, explicit no-design assessment, 0.164.0 floor and later supported host probes. Record KB050 and KB059 dispositions separately.

**Progress** · EVT-PM-SDP-000288 · [Requirements](Requirements.md) · [SESSION-SDP-0029](../Sessions/session-%230029--C02-Requirements-and-acceptance-contract.md)

Reconciled the 30 original case predicates and twelve draft extensions with scope and evidence providers. M3 awaits owner review of the proposed requirements and support matrix.

### C02-M1

**Reconcile needs.** Reconcile RoutineGovernance, PG and earlier owner decisions. Specify actors, trust, normal paths, rejection, dependencies, recovery, accessibility of owner controls and no-design compatibility.

### C02-M2

**Define oracles.** Give each selected requirement a stable identity, observable result, negative case, scope, evidence provider and link to PG-A or an added case. Capture supported languages, build contexts, latency and cost criteria before measurement.

### C02-M3

**Scope review.** Review the matrix with the owner. Record required versus advisory checks, support limits, residual scope and explicitly selected extensions. Publish a Requirements delta and the approved test oracle.

**Stop or recover.** Resolve conflicting requirements through a recorded decision. Keep a deferred extension out of implementation.

**2026-12-24 · Review revision** · EVT-PM-SDP-000293 · [Basis](Requirements.md) · [Owner decision pending](../Revision.md)

C02 refined existing predicates for admission, per-turn routing, write control, provider coverage, supervision and recovery. Scope approval remains open.

**T006 · 2026-12-27** · EVT-PM-SDP-000299 · [KB-SDP-054](../../../KanBan/backlog/%23054--Proposal--PG-attention-and-remote-coordination.md) · [SDPTool integration handoff](../04-Design/SDPHub.md)

C02 preserves the standalone path and scopes failure and identity checks to optional exchange.
