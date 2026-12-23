# Session plans and milestone proposals

[Start](Start.md) · [Mandate](Mandate.md) · [Acceptance](Acceptance.md) · [Card map](KanBan.md)

C00–C13 are local planning labels. Resolve them to real Sessions, plan IDs, milestone keys and source records during registration. Merge into existing coverage where it fits. Each Session needs a written plan. Use a bounded slice of the authoritative typed plan with three milestone references or a dedicated typed plan for a separate outcome. Never maintain the same progress in two places.

The order below is a workable sequence for a single main agent. Dependencies indicate what is needed for acceptance. Independent study and documentation may continue while a decision is pending. Treat C00 as registration work in an authorized existing context until the new Activity can own it. C01 is a bounded study contribution. C02, C03 and C04 use RequirementPlan, ArchitecturePlan and DesignPlan respectively. C05–C11 use ImplementationPlan coverage and C12–C13 use VerificationPlan plus the existing closeout commitment. Architecture is explicit in 04-Design. SDL modeling starts with the inventory and evolves with every design change.

| Session | Outcome | Phase | Requires |
| --- | --- | --- | --- |
| [C00](#c00) | Baseline, ownership and transition | 01-Mandate | Registration |
| [C01](#c01) | Study and owner-led baseline | 02-Study | C00 |
| [C02](#c02) | Requirements and acceptance contract | 03-Requirements | C01 study |
| [C03](#c03) | Architecture and trust boundaries | 04-Design | C02 |
| [C04](#c04) | Detailed design and governed SDL delta | 04-Design | C03 |
| [C05](#c05) | Native handoff and first vertical slice | 05-Implementation | C04 approved scope plus independent pilot permission for lab edits |
| [C06](#c06) | Source facts and binding resolution | 05-Implementation | C04 approved contracts, C05 fixture for integration |
| [C07](#c07) | Model-to-code conformance | 05-Implementation | C06 |
| [C08](#c08) | Context compiler and agent delivery | 05-Implementation | C06, C07 evidence vocabulary |
| [C09](#c09) | Typed execution and unattended progress | 05-Implementation | C05, C07, C08 |
| [C10](#c10) | Admission, concurrency and migration | 05-Implementation | C05, C09 |
| [C11](#c11) | Recovery and sustained operation | 05-Implementation | C10 |
| [C12](#c12) | Integrated candidate verification | 06-Verification | C11 and all selected functional scope |
| [C13](#c13) | Owner trial and closeout | 06-Verification | C12 reviewed candidate |

## How to register and finish each Session

- Record objective, phase contributions, responsible role, actual predecessor and plan links, pinned inputs, read/write boundaries, selected cases and stop conditions. A planning dependency never grants execution rights.
- For each milestone record the deliverable below, its tests or review oracle, evidence location, observed result and remaining gaps. Split a large milestone into bounded assignments before dispatch. Keep open obligations visible. Use the original milestone identity for existing work.
- At handoff record input revisions, decisions, accepted and rejected results, exact candidate if applicable, remaining risks, next authorized action and invalidation triggers. Review scope and drift before starting the next Session.
- For new plans propose current working branch and milestone commits. Respect existing Git policies. No direct development on main or on the handoff branch. Use current skills and the current repository schema.
- Numeric card references below stand for KB-SDP identifiers. SDL-006 is a cross-project reference. Other names are [proposed card subjects](KanBan.md).

## C00

**Baseline, ownership and transition** · 01-Mandate

Inputs and dependencies — Registration. Card coverage — 038, 052, 042.

1. **C00-M1** Map live Activity, Session, plan, model, worktree and pilot state. Compare T054 with T055 or later and separate native, relayed, simulated and absent evidence.
2. **C00-M2** Resolve duplicates and record actual card relationships, contribution boundaries, blocked grants and the 0008 transition options. Preserve existing owners until a transition is recorded.
3. **C00-M3** Publish a gap register and a single coverage table. Each pending item has one plan home and one next action. Hand the owner an explicit selection decision if work overlaps.

**Stop or recover.** If a store or worktree is unseen, preserve it as unknown. Continue isolated study only within authority.

## C01

**Study and owner-led baseline** · 02-Study

Inputs and dependencies — C00. Card coverage — 050, 052, 058, 059.

1. **C01-M1** Replay the last valid pilot state read-only. With the owner, continue the outstanding SAD discussion. Trace one no-design and one design path and mark each real, manual or missing boundary.
2. **C01-M2** Compare existing SDL-only context against compiler and index options using the same small example. Record symbol accuracy, unresolved edges, startup cost, prompt size and exploratory reads where measurable.
3. **C01-M3** Deliver a reuse inventory, alternatives and cost table, failure examples, pilot decision state and a recommended first slice. Ask which profiles and earlier holds may change. Record unavailable measurements.

**Stop or recover.** A pending pilot decision blocks its implementation only. Study existing evidence and isolated examples without acting for the owner.

## C02

**Requirements and acceptance contract** · 03-Requirements

Inputs and dependencies — C01 study. Card coverage — 036, 037, 038, 042, 050, 052, 059.

1. **C02-M1** Reconcile RoutineGovernance, PG and earlier owner decisions. Specify actors, trust, normal paths, rejection, dependencies, recovery, accessibility of owner controls and no-design compatibility.
2. **C02-M2** Give each selected requirement a stable identity, observable result, negative case, scope, evidence provider and link to PG-A or an added case. Capture supported languages, build contexts, latency and cost criteria before measurement.
3. **C02-M3** Review the matrix with the owner. Record required versus advisory checks, support limits, residual scope and explicitly selected extensions. Publish a Requirements delta and the approved test oracle.

**Stop or recover.** Resolve conflicting requirements through a recorded decision. Keep a deferred extension out of implementation.

## C03

**Architecture and trust boundaries** · 04-Design

Inputs and dependencies — C02. Card coverage — 038, 052, 054, FACTS, CONTEXT, PROGRAM, TICK.

1. **C03-M1** Trace the real Go services, existing controller, model providers and persistence boundaries. Draw component, trust and failure boundaries for a complete assignment.
2. **C03-M2** Compare direct language adapters with optional SCIP acceleration. Specify source ownership, invalidation, portable facts, process isolation, grants, data exposure and the local steering API.
3. **C03-M3** Publish an ArchitecturePlan outcome with chosen interfaces and alternatives, failure boundaries, retention and upgrade rules. Demonstrate on paper that terminal, MCP and scheduled use share one transition path.

**Stop or recover.** Reject designs with a second scheduler, ledger, model authority or privilege channel. Return ambiguous responsibilities to C02.

## C04

**Detailed design and governed SDL delta** · 04-Design

Inputs and dependencies — C03. Card coverage — 050, 052, FACTS, CHECKS, CONTEXT, PROGRAM, TICK.

1. **C04-M1** Inventory actual RELEASE and WORK revisions, existing ProjectGovernance models and unresolved model gates. Record uncovered behavior. Branch WORK from known ancestry or declare a new baseline.
2. **C04-M2** Model relevant states, guards, channels, contract endpoints, owners, failure/recovery and handoffs. Generate validated NOW/TARGET views and a concrete Blueprint sample. Specify typed inputs, bindings, versioning, budgets, migration and approval invalidation.
3. **C04-M3** Walk one happy path, a shortcut, stale review, rejected design and interrupted attempt with SAD and the owner. Archive the exact decision and validated pins. Publish design delta, model coverage gaps and a proposed sequence of bounded ImplementationPlan milestones.

**Stop or recover.** No production edits before approval. Changes requested produce another WORK revision and impact review. Never invent a RELEASE for a first design.

## C05

**Native handoff and first vertical slice** · 05-Implementation

Inputs and dependencies — C04 approved scope plus independent pilot permission for lab edits. Card coverage — 038, 052, 050.

1. **C05-M1** Close the observed leader-to-SAD dispatch and bootstrap gaps on the supported host. Demonstrate direct dialogue, durable reply, changes requested, rejection, approval and reconnect without duplicate assignments.
2. **C05-M2** Run a bounded lab change with real Master and independent review. Force a real failure and repair, change the selected WORK and require replan. Check the no-design route remains usable.
3. **C05-M3** Capture version, actual role identities, sealed candidate, test failure and success, review, owner decision and gate outcomes. Produce a replayable case for later conformance testing.

**Stop or recover.** Block a stale approval and record any manual relay. A manual relay cannot pass direct-role acceptance.

## C06

**Source facts and binding resolution** · 05-Implementation

Inputs and dependencies — C04 approved contracts, C05 fixture for integration. Card coverage — 004, FACTS.

1. **C06-M1** Build the smallest selected Go adapter over existing compiler facilities. Resolve symbols and direct relationships against the exact workspace including overlays, build options, generated sources and tool versions.
2. **C06-M2** Resolve one model endpoint with multiple code sites, an added endpoint absent from the baseline, a removed symbol, a rename and an ambiguous match. Compare an available SCIP index against compiler facts.
3. **C06-M3** Deliver reproducible facts and diagnostics, invalidation tests and a TypeScript portability result with clearly marked support. Record fallback costs and stale-index behavior.

**Stop or recover.** Unknown build context or unsupported dynamic edge stays unresolved. Never infer identity from a filename or similar spelling alone.

## C07

**Model-to-code conformance** · 05-Implementation

Inputs and dependencies — C06. Card coverage — 004, CHECKS, SDL-006.

1. **C07-M1** Compile approved change, preserve and forbidden-dependency obligations. Bind to candidate facts and registered structural or behavioral checks. Establish an independent oracle before repair.
2. **C07-M2** Run a passing functional suite with a forbidden direct dependency. Require the structural gate to fail, explain its source and prove a conforming repair passes. Check a behavior-only fault separately.
3. **C07-M3** Publish an evidence report for every obligation with coverage and reasons. Recompute on a changed candidate and demonstrate missing evidence cannot pass.

**Stop or recover.** Report unknown coverage, contradictory evidence and unsupported checks separately. Escalate instead of weakening a required check.

## C08

**Context compiler and agent delivery** · 05-Implementation

Inputs and dependencies — C06, C07 evidence vocabulary. Card coverage — 050, 058, 059, CONTEXT.

1. **C08-M1** Generate a bounded role and operation view with changed endpoints, affected callers, preserved constraints, approved write set and uncertainties. Keep stable ordering and explicit omissions.
2. **C08-M2** Inject it into a fresh agent launch and verify visibility with a read-only orientation task. Expose pinned read-only expansion and deny out-of-scope or stale requests.
3. **C08-M3** Compare baseline and compiled runs on matched tasks. Report missed constraints, reads, tokens if observable, elapsed time and outcome. Retain a redacted manifest and selected fallback behavior.

**Stop or recover.** Required material over budget blocks dispatch or prompts subdivision. Optional overflow uses named expansion handles. Never silently trim a guard.

## C09

**Typed execution and unattended progress** · 05-Implementation

Inputs and dependencies — C05, C07, C08. Card coverage — 038, 052, PROGRAM, TICK.

1. **C09-M1** Compile and validate a bounded immutable program for one selected step. Bind operation, actor, privileges, budget, dependencies, profile and required result. Check unknown operations and cycles before effects.
2. **C09-M2** Run a fresh scoped implementation attempt, trusted build/test checks, independent review and an owner stop through the existing controller. Implement one-pass headless progression with identity, receipt and lease protection.
3. **C09-M3** Demonstrate concurrent triggers, repeated no-op, iteration/time limits, no eligible work, lost response and restart. Deliver an operator recipe and a truthful next-action view. Record any unsupported launcher separately.

**Stop or recover.** An uncertain live effect forces reconcile or owner attention. Never relaunch merely because a lease expired.

## C10

**Admission, concurrency and migration** · 05-Implementation

Inputs and dependencies — C05, C09. Card coverage — 036, 037, 038, 042, 052.

1. **C10-M1** Prove reuse, missing-coverage intake, distinct new work and authority refusal. Exercise two independent native Masters, disjoint grants and a conflicting third request.
2. **C10-M2** Exercise concurrent WORKs, semantic conflict, dirty external edits, in-flight scope change, removed steps, retirement, reviewed rebind and successor transfer. Verify old routines keep their pinned semantics.
3. **C10-M3** Record before/after coverage, ownership and receipts across CLI takeover, live dialogue, reconnect and no-design/design convergence. No selected step disappears or executes twice.

**Stop or recover.** Quiesce or reconcile uncertain assignments before transfer. Preserve unresolved work and partial cards.

## C11

**Recovery and sustained operation** · 05-Implementation

Inputs and dependencies — C10. Card coverage — 037, 038, 052, TICK.

1. **C11-M1** Inject interruptions before and after dispatch, host acknowledgement, review, canonical publication, model freeze and promotion. Kill an active host in a disposable environment and exercise recovery across stores.
2. **C11-M2** Exercise concurrent writers, duplicate delivery, malformed protocol input, exhausted capacity, rotation and restoration. Run a timed workload across selected actual bounds and host versions.
3. **C11-M3** Publish a fault table, resource measurements, retention checks and a recovery runbook. Reconcile all operations and prove restart does not orphan work or overwrite unrelated edits.

**Stop or recover.** Retain raw failure evidence with sensitive data excluded. Document every untested boundary. An abbreviated run cannot establish endurance.

## C12

**Integrated candidate verification** · 06-Verification

Inputs and dependencies — C11 and all selected functional scope. Card coverage — 038, 052, CHECKS, CONTEXT, PROGRAM, TICK.

1. **C12-M1** Pin one PG build, supported hosts, test repositories, model lineage, policies and fixtures. Reconcile every PG-A case and added requirement with live plan state.
2. **C12-M2** Execute the combined native matrix including owner rejection and change, repair, model drift, shared-card retention, real conflict, interruption, CLI takeover and exact release evidence. Exercise selected local/remote steering.
3. **C12-M3** Obtain independent review of PG itself. Record findings, fixes and affected reruns. Produce the final case-by-case verdict and residual risks on one candidate.

**Stop or recover.** Invalidate dependent results after any relevant change. Separate prior fixture evidence from the end-to-end verdict.

## C13

**Owner trial and closeout** · 06-Verification

Inputs and dependencies — C12 reviewed candidate. Card coverage — 038, 052, 054.

1. **C13-M1** Owner runs a representative task, steers it, resumes it, checks the actual result and explains remaining work using only supported surfaces. Record friction and requested changes.
2. **C13-M2** Resolve PGF9, remote Steering, old plan commitments, extension scope and remaining transfers explicitly. Reconcile milestones, cards, Sessions, model disposition and linked evidence with the ledger.
3. **C13-M3** Record owner verdict and precise scope, documentation, known limitations and maintenance handoff. Prepare the agreed combined PR only when authorized and ready. Keep merge and publication separately controlled.

**Stop or recover.** A rejected result returns to the responsible milestone. Keep overall completion open if any mandatory outcome or owner decision is missing.
