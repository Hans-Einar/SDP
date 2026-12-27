# PG code facts, checks, context and bounded execution

| Field | Value |
| --- | --- |
| id | PLAN-SDP-0034 |
| project | SDP |
| state | planned |
| PlanType | ImplementationPlan |
| BranchPolicy | current |
| CommitPolicy | milestone |
| Systems | SDPTOOL, SDL |
| source | ACTIVITY-SDP-0009 · Session 0007 T060 · EVT-PM-SDP-000282 |

## Outcome and authority

Deliver only the extensions selected at C02 and approved at C04. Reuse the current controller, shared Go service and model provider. PLAN-SDP-0018 retains native handoff, admission, migration and recovery. No new scheduler, general instruction VM or runtime capture.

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

All steps below are pending. Follow the [case register](../06-Verification/Acceptance.md) for
checks and the [handoff rules](../Roadmap.md#handoff) for accepted inputs.
Record actual outputs, failed attempts, decisions and remaining risks under
the milestone with links to evidence in its phase. Refer design and code proof
to the affected system trace. Keep management transitions in the shared ledger.

## C06

**Source facts and binding resolution** · 05-Implementation · Conditional proposal

Lead — Master with language adapter Worker. Inputs — C04 contracts, isolated fixture grant and C05-M1 handoff or approved split.

Contributions — [KB-SDP-004](../../../KanBan/backlog/%23004--Proposal--Design-traceability.md), [KB-SDP-066](../../../KanBan/backlog/%23066--Proposal--Revision-bound-code-facts.md).

Only selected adapter and fixture paths. Record source manifests, per-variant symbol differences, unsupported edges and independent repeat digests. Keep raw indexes out of the repository.

### C06-M1

**Portable facts and first Go adapter.** Build the smallest selected Go adapter over existing compiler facilities. Resolve symbols and direct relationships against the exact workspace including overlays, build options, generated sources and tool versions. Keep compiler and build choices behind SourceFacts/1. Pin production roots independently of index hits. Separate test inputs. Use ledger-demo/1 without pilot access.

### C06-M2

**Resolve sites.** Resolve one model endpoint with multiple code sites, an added endpoint absent from the baseline, a removed symbol, a rename and an ambiguous match. Compare an available SCIP index against compiler facts. Replay the C01 omitted edge. Switch constructor, add a consumer and remove a root. Compare implementation, actual wiring and reverse calls separately.

### C06-M3

**Portability.** Deliver reproducible facts and diagnostics, invalidation tests and a TypeScript portability result with clearly marked support. Record fallback costs and stale-index behavior. Use the same contract for a TypeScript feasibility result and mixed binding. Report absent capabilities per check. Preserve independent navigation.

**Stop or recover.** Unknown build context or unsupported dynamic edge stays unresolved. Never infer identity from a filename or similar spelling alone.

## C07

**Model-to-code conformance** · 05-Implementation · Conditional proposal

Lead — Master with independent verifier. Inputs — C06 and independent sealed expectations.

Contributions — [KB-SDP-004](../../../KanBan/backlog/%23004--Proposal--Design-traceability.md), [KB-SDP-067](../../../KanBan/backlog/%23067--Proposal--SDL-candidate-checks.md), [KB-SDL-006](../../../KanBan/backlog/%23006--SDL--Study--Executable-channel-tests-and-unit-bindings.md), [KB-SDP-052](../../../KanBan/active/%23052--Change--Project-Leader-and-SAD-orchestration.md).

Only selected checks and fixtures. Record binding, candidate and oracle digests with independent structural and behavioral verdicts for both faults and the repair.

### C07-M1

**Independent oracles.** Compile approved change, preserve and forbidden-dependency obligations. Bind to candidate facts and registered structural or behavioral checks. Establish an independent oracle before repair. Seal E1–E5 before the first attempt. Remove an obligation and weaken a test in separate negative controls. Both must refuse.

### C07-M2

**Two faults.** Run a passing functional suite with a forbidden direct dependency. Require the structural gate to fail, explain its source and prove a conforming repair passes. Check a behavior-only fault separately. Add the indirect helper bypass to the direct control and verify the valid adapter. Run the identical-intent replay with insertion count.

### C07-M3

**Fresh verdict.** Publish an evidence report for every obligation with coverage and reasons. Recompute on a changed candidate and demonstrate missing evidence cannot pass. Verify the frozen candidate, sealed runner and fresh reviewer identities. Revalidate dependencies after repair.

**Stop or recover.** Report unknown coverage, contradictory evidence and unsupported checks separately. Escalate instead of weakening a required check.

## C08

**Context compiler and agent delivery** · 05-Implementation · Conditional proposal

Lead — Master with controller verifier. Inputs — C06, C07 evidence, C04 instruction and narrow owner scope.

Contributions — [KB-SDP-050](../../../KanBan/active/%23050--Proposal--Semantic-blueprints.md), [KB-SDP-058](../../../KanBan/backlog/%23058--Proposal--PG-usefulness-and-overhead-measures.md), [KB-SDP-059](../../../KanBan/onHold/%23059--Proposal--Compiled-model-code-and-runtime-context.md), [KB-SDP-068](../../../KanBan/backlog/%23068--Proposal--Role-specific-assignment-context.md), [KB-SDP-038](../../../KanBan/active/%23038--Proposal--Codex-app-server-development-client.md).

Only selected context and launch paths after a scoped hold decision. Record a redacted receipt per Project Leader, SAD, Master, Worker and reviewer. A role swap must invalidate the grant and view. Verify the actual first prompt and scoped MCP lookup.

### C08-M1

**Role projections.** Generate a bounded role and operation view with changed endpoints, affected callers, preserved constraints, approved write set and uncertainties. Keep stable ordering and explicit omissions. Consume the C04 StepProgram/1 example without the C09 compiler. Match program and first-page digests, five role boundaries and expected omissions.

### C08-M2

**Real injection.** Inject it into a fresh agent launch and verify visibility with a read-only orientation task. Expose pinned read-only expansion and deny out-of-scope or stale requests. Deny writes before verified orientation. Test write then undo, swapped role, hostile comment, expiry, mandatory overflow, revoked fence and unsupported isolation. Require broker and isolation evidence.

### C08-M3

**Matched comparison.** Compare baseline and compiled runs on matched tasks. Report missed constraints, reads, tokens if observable, elapsed time and outcome. Retain a redacted manifest and selected fallback behavior. Compare three proposed matched repetitions per role and task. Retain the prior brief on missed protections or unaccepted cost.

**Stop or recover.** Required material over budget blocks dispatch or prompts subdivision. Optional overflow uses named expansion handles. Never silently trim a guard.

## C09

**Typed execution and unattended progress** · 05-Implementation · Conditional proposal

Lead — Master with trusted runner. Inputs — C05-M1, C07, C08 and approved automation limits.

Contributions — [KB-SDP-038](../../../KanBan/active/%23038--Proposal--Codex-app-server-development-client.md), [KB-SDP-052](../../../KanBan/active/%23052--Change--Project-Leader-and-SAD-orchestration.md), [KB-SDP-069](../../../KanBan/backlog/%23069--Proposal--Bounded-Blueprint-program.md), [KB-SDP-070](../../../KanBan/backlog/%23070--Proposal--Headless-PG-progression.md).

Only selected step compiler, controller and operator entry. Write the transition and retry table with one receipt per effect. Show CLI and MCP see the same wait. No daemon or timer installation.

### C09-M1

**Validate step.** Compile and validate a bounded immutable program for one selected step. Bind operation, actor, privileges, budget, dependencies, profile and required result. Check unknown operations and cycles before effects. Match the C04 example. Select 10 before 20 on a tie. Recompile after changed SAD answer, grant, approval or WORK. Never store a parallel cursor.

### C09-M2

**Single action.** Run a fresh scoped implementation attempt, trusted build/test checks, independent review and an owner stop through the existing controller. Implement one-pass headless progression with identity, receipt and lease protection. One invocation admits at most one action. Reuse the owning host connection, test status and history fallback and distinguish a completed question from a valid result.

### C09-M3

**Repeat and recover.** Demonstrate concurrent triggers, repeated no-op, iteration/time limits, no eligible work, lost response and restart. Deliver an operator recipe and a truthful next-action view. Record any unsupported launcher separately. Race different invocation IDs. Drop start and final replies separately, expire a lease and return an old generation. Exercise A–B–A–B across restart, repeated logs, verified new facts, valid waits and total budget exhaustion.

**Stop or recover.** An uncertain live effect forces reconcile or owner attention. Never relaunch merely because a lease expired.

## Planned Sessions

EVT-PM-SDP-000291 · [Registration, per-Session controls and dependencies](Session-plans.md). All milestones remain pending.

**2026-12-24 · Review revision** · EVT-PM-SDP-000297 · [Basis](../04-Design/Instruction.md) · [Owner decision pending](../Revision.md)

C06–09 now share isolated binding, oracle and instruction examples. Require live delivery enforcement and bounded reconciliation. No activation.

**T006 · 2026-12-27** · EVT-PM-SDP-000302 · [KB-SDP-054](../../../KanBan/backlog/%23054--Proposal--PG-attention-and-remote-coordination.md) · [SDPTool integration handoff](../04-Design/SDPHub.md)

C06–09 retain their original scope. No connector dependency, new implementation milestone or activation.
