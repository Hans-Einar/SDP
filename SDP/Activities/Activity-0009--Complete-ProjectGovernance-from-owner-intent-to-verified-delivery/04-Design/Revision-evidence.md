# C04-M3 · Revision evidence

[Decision summary](../Revision.md) · [Design](Design.md) · [Previous evidence](Model-evidence.md) · [Exact task](Evidence/Revision/Task.json)

## Ancestry and observed checks

| Object | Pin and scope |
| --- | --- |
| Reviewed WORK | b4b3a440d1b4d32810b06db049a210567c52ac881eb284199cbb494887722879 at 29973936-d34d-4751-b15a-66c2d0f64a2b:00005 |
| Preserved source | [74c55063-16ec-431e-85f8-291c85b7e628:00000](../../../SDL/ProjectGovernance/SDPTool/SessionWorkflow/PROPOSAL--ReviewedCompletion--e628/System.design) · proposal ReviewedCompletion from 00005 |
| Current WORK | [29973936-d34d-4751-b15a-66c2d0f64a2b:00006](../../../SDL/ProjectGovernance/SDPTool/SessionWorkflow/WORK--SessionLifecycle/System.design) · 0bce4c7db6ca2cfdb2181d4508af0d3edf2ad729b4de99b15332d0015dab770b |
| Previous Blueprint 00004→00005 | 1ba183dc248a37bcc6fb044c931358b3ef593939f3d74e3c2697665595daf254 |
| [Revised Blueprint](Evidence/Revision/Blueprint-manifest.json) 00005→00006 | 39ac0d6553d234cae76916d7eb2a69df8913d1e32d35bfd3db765cc1bd488c5c |

The earlier proposal and ReviewedCompletion are design comparisons.
Neither establishes accepted software or an accepted RELEASE. Preserve
the initial WORK lineage. Require new disposition of affected requirements,
design, views, assignment, program, tests and approval pins. No inherited
implementation grant, candidate, release or pilot approval.

- [Before check](Evidence/Revision/before-check.json) · 73 diagrams and
  [174 verified outputs](Evidence/Revision/before-outputs.json).
- [Target check](Evidence/Revision/target-check.json) · 115 diagrams and
  [258 verified outputs](Evidence/Revision/target-outputs.json).
- Verified 28 Blueprint outputs. The task enumerates 633 differences from
  the authored delta and adds eleven structural predicates. All 644 pass.
  The [omission control](Evidence/Revision/Control.json) removed permission
  for the new write enforcement responsibility and produced one failed
  obligation. The comparison basis changed, so counts are not cumulative.
- Five unknowns persist. CODE_MAPPING spans both sides. CanonicalProjectHistoryLibrary
  and TrustedHostController each lack a verified runtime provider on both
  sides. The comparison authorizes no code paths and cannot establish the
  [independent E1–E5 obligations](Analysis.md), safe write enforcement,
  observed behavior, identity or timing.

## Scenario outcomes

Each scenario describes ordering on the stated branch. Advance means that
one transition committed. Value guards, races, waits, credentials, failures,
interruption points and concurrent writers require service tests.

| SDL scenario | Expected branch or stop | Evidence home |
| --- | --- | --- |
| LeaderUsesSameWorkflowBoundary | Leader receives the same unmet guard as CLI | [C10-M1](../../../05--Implementation/SDPTool/ProjectGovernance/Plan.md#c10-m1) |
| OwnerReconcilesExistingAttempt | Recover only the exact mapped attempt | [C10-M3](../../../05--Implementation/SDPTool/ProjectGovernance/Plan.md#c10-m3) |
| OwnerRecoveryDetectsRecordConflict | Preserve conflicting preimage and stop | [C11-M1](../../../05--Implementation/SDPTool/ProjectGovernance/Plan.md#c11-m1) |
| OwnerStartsAfterRecordsCommit | Committed effects first, host request under reservation only | [C05-M1](../../../05--Implementation/SDPTool/ProjectGovernance/Plan.md#c05-m1) |
| InspectDesignBeforeOwnerDisposition | Return inspected pins, no acceptance | [C05-M1](../../../05--Implementation/SDPTool/ProjectGovernance/Plan.md#c05-m1) |
| OwnerDecidesOnInspectedDesign | Owner binds disposition to current revision | [C05-M2](../../../05--Implementation/SDPTool/ProjectGovernance/Plan.md#c05-m2) |
| LeaderRequestsArchitectInput | Record question and reservation before direct SAD request | [C05-M1](../../../05--Implementation/SDPTool/ProjectGovernance/Plan.md#c05-m1) |
| ArchitectReplyAndOwnerRevision | SAD answers Q1. Owner requests change. Between requests prepare a separately authorized new WORK. Inspect it and require a fresh owner decision. No writes during the M1 trial. | [C05-M1](../../../05--Implementation/SDPTool/ProjectGovernance/Plan.md#c05-m1) and [C05-M2](../../../05--Implementation/SDPTool/ProjectGovernance/Plan.md#c05-m2) |
| OwnerRejectsProposedDesign | Persist rejection, no implementation | [C05-M1](../../../05--Implementation/SDPTool/ProjectGovernance/Plan.md#c05-m1) |
| StaleApprovalPreventsDispatch | Changed basis blocks old consent | [C05-M2](../../../05--Implementation/SDPTool/ProjectGovernance/Plan.md#c05-m2) |
| MissingProductionBindingStopsWork | Missing mandatory relationship holds only dependent action | [C06-M2](../05-Implementation/Plan.md#c06-m2) |
| DeliverScopedAssignment | Delivery after durable reservation. Remain read-only | [C08-M1](../05-Implementation/Plan.md#c08-m1) |
| OrientationBeforeWriteAccess | Delivery, role response, verified receipt and live fence must precede mutation | [C08-M2](../05-Implementation/Plan.md#c08-m2) |
| ReceiptMismatchBlocksContinuation | Wrong delivery or expired binding refuses access | [C08-M2](../05-Implementation/Plan.md#c08-m2) |
| ForbiddenDirectCallRequiresRework | Behavior passes, forbidden edge fails independently | [C07-M2](../05-Implementation/Plan.md#c07-m2) |
| CheckedRepairReturnsForReview | Complete current evidence permits review only | [C07-M3](../05-Implementation/Plan.md#c07-m3) |
| VerifyFrozenCandidate | Independent runner and reviewer produce distinct reports before disposition | [C07-M3](../05-Implementation/Plan.md#c07-m3) |
| SchedulerFindsUnknownAttempt | Ambiguous host state prevents another send | [C09-M3](../05-Implementation/Plan.md#c09-m3) |
| ScheduledOwnerWait | Preserve decision and budget, no automatic reply | [C09-M3](../05-Implementation/Plan.md#c09-m3) |
| ScheduleOneGrantedAction | Only proven eligible action reserved, no implied write on delivery | [C09-M2](../05-Implementation/Plan.md#c09-m2) |
| ReconcileRunningAttempt | Observe mapped live turn, no relaunch. Proven non-start allows original send after fencing. Terminal result requires validation. | [C09-M3](../05-Implementation/Plan.md#c09-m3) |
| RevokedAttemptReturnsLate | Fence old generation. Historical reply cannot advance. | [C11-M1](../../../05--Implementation/SDPTool/ProjectGovernance/Plan.md#c11-m1) |
| OwnerResumesAfterInterruption | Reconcile prior effects and preserve assignment identity | [C10-M3](../../../05--Implementation/SDPTool/ProjectGovernance/Plan.md#c10-m3) |
| ChangedCandidatePreventsPromotion | Invalidate scoped approvals, rerun affected checks | [C10-M2](../../../05--Implementation/SDPTool/ProjectGovernance/Plan.md#c10-m2) |
| PromotionInterruptedBeforeBoard | Step 10 acknowledges promotion only. Interrupt before board update. Recover exact RELEASE, apply missing effects once, keep partial card open. | [C11-M1](../../../05--Implementation/SDPTool/ProjectGovernance/Plan.md#c11-m1) |

## Reference contract

design-core 0.6 carries text references. The following is the proposed
typed service lookup for every field. Resolve the full field name within
its listed versioned body. Each suffix below denotes exactly the named
member of that record, for example DeliveryObservedBodyObservedDigest
is the observed bytes digest on DeliveryObservedBody/1. No free-form
instruction, untyped authority or permission derives from text. Resolve
against the authenticated project, Session, step, current basis and origin
listed below, with immutable evidence by digest. The named producer owns
the payload. Only SessionCoordinator decides progression.

- IDs and references resolve to existing domain objects of the declared
  kind. Digest fields are SHA-256 of canonical bytes. Revisions and
  generations compare exactly. Lists of claims, obligations, handles or
  unknowns are bounded ordered references. Grant and fence lookups also
  require current actor, expiry and operation. A missing ID is an explicit
  unknown **inside** a valid observation, never a wildcard.
- Apply [service routing and validity](Design.md), [correlation and access](Supervision.md),
  [source and verdict shapes](Analysis.md) and [step ordering](Instruction.md).
  Outcomes are closed per linked decision table. Wrong type, unresolved
  mandatory member, duplicate, ambiguous, expired or cross-basis reference
  holds the affected operation. Preserve unknown evidence and diagnose
  unsupported versions before effects. Legacy Sessions retain their pinned
  semantics until reviewed adoption.

| Typed record | Required member suffixes | Authoritative lookup and additional binding |
| --- | --- | --- |
| AccessObservedBody/1 | Fence, Outcome | Broker and controller · delivery tuple, challenge, role answer and live fence |
| ActivateScopedAccessBody/1 | Delivery, Grant, Orientation, Reservation | Broker and controller · delivery tuple, challenge, role answer and live fence |
| AgentPagePreparedBody/1 | Handles, Omissions, PageDigest, Required | Context compiler · operation, role, program and limits |
| ArchitectAnswerBody/1 | Proposal, Question | Controller · reservation, role, question and SAD provenance |
| AskBoundQuestionBody/1 | Question, Reservation | Controller · reservation, role, question and SAD provenance |
| AttemptReconciledBody/1 | Liveness, Receipt, Uncertainty | Controller · assignment, logical action, generation and observed host |
| CandidateEvaluatedBody/1 | Evidence, Unknowns, Verdict | Evaluator · candidate, independent oracle and reports |
| CheckBoundCandidateBody/1 | Candidate, Facts, Obligations, TrustedReports | Evaluator · candidate, independent oracle and reports |
| CompareAndPromoteBody/1 | Intent, Predecessor | Model gate and provider · promotion intent, predecessor and history |
| ConsultationObservedBody/1 | Attempt, Provenance, Reply | Controller · reservation, role, question and SAD provenance |
| DeliverGrantedPageBody/1 | Attempt, Digest, Grant, Role | Broker and controller · delivery tuple, challenge, role answer and live fence |
| DeliveryObservedBody/1 | Attempt, ObservedDigest, Outcome | Broker and controller · delivery tuple, challenge, role answer and live fence |
| DesignBasisQuery/1 | Assessment, Blueprint, Session, Task, Work | Model gate · WORK, assessment, task and decision |
| DesignBasisResult/1 | Holds, Revision | Model gate · WORK, assessment, task and decision |
| DispositionObservedBody/1 | Next, Receipt | Session service · instance, revision, caller and operation |
| EffectRequest/1 | Intent, Postconditions, Preimages | Record publisher · intent, preimages and durable outcome |
| EffectResult/1 | Disposition, Intent | Record publisher · intent, preimages and durable outcome |
| EndpointFactsObservedBody/1 | Coverage, FactsDigest, Unknowns | Source resolver · binding, build manifest, capabilities and evidence |
| FencePriorAccessBody/1 | Reservation | Broker and controller · delivery tuple, challenge, role answer and live fence |
| HostRequest/1 | Assignment, Dispatch, ExpectedAttempt | Controller · assignment, logical action, generation and observed host |
| HostResult/1 | Attempt, ObservedStatus | Controller · assignment, logical action, generation and observed host |
| InspectEligibleActionBody/1 | Invocation, Revision, Scope | Session service · instance, revision, caller and operation |
| InspectPromotionBody/1 | Intent | Model gate and provider · promotion intent, predecessor and history |
| ObservationRecordedBody/1 | Disposition | Controller · assignment, logical action, generation and observed host |
| ObservePriorAttemptBody/1 | Attempt, Lease, Operation | Controller · assignment, logical action, generation and observed host |
| OrientationReturnedBody/1 | Answer, Delivery | Broker and controller · delivery tuple, challenge, role answer and live fence |
| PassDispositionBody/1 | Action, Reason, Receipt | Session service · instance, revision, caller and operation |
| PresentReadOnlyContextBody/1 | Challenge, Delivery | Broker and controller · delivery tuple, challenge, role answer and live fence |
| ProfileReportBody/1 | Coverage, Evidence | Trusted runner · candidate, sealed profile and expected coverage |
| ProgramInspectedBody/1 | Compatibility, Holds, ProgramDigest | Step compiler · selected step, policy and grants |
| ProjectAgentPageBody/1 | Attempt, Budget, Facts, Grant, Obligations, Program, Role | Context compiler · operation, role, program and limits |
| ProjectSelectedStepBody/1 | Basis, Grant, Policy, Step | Step compiler · selected step, policy and grants |
| PromotionObservedBody/1 | Outcome, Receipt | Model gate and provider · promotion intent, predecessor and history |
| PromotionResultBody/1 | Outcome, Receipt | Model gate and provider · promotion intent, predecessor and history |
| ReleaseHistoryBody/1 | Observation | Model gate and provider · promotion intent, predecessor and history |
| ReportTurnObservationBody/1 | Correlation, Observation | Controller · assignment, logical action, generation and observed host |
| RequestDesignConsultationBody/1 | Question, Role, Scope, Session | Controller · reservation, role, question and SAD provenance |
| RequestIndependentReviewBody/1 | Candidate, Reports | Independent reviewer · distinct principal, frozen candidate and reports |
| ReservationObservedBody/1 | Outcome, Reservation | Run repository · action, generation and committed basis |
| ReserveActionBody/1 | Action, Basis, Generation | Run repository · action, generation and committed basis |
| ResolveEndpointSetBody/1 | Binding, Policy, Tree, Variant | Source resolver · binding, build manifest, capabilities and evidence |
| ResolvePromotionBody/1 | Intent | Model gate and provider · promotion intent, predecessor and history |
| ReviewReportBody/1 | Findings, Verdict | Independent reviewer · distinct principal, frozen candidate and reports |
| RevocationObservedBody/1 | Fence, Outcome | Broker and controller · delivery tuple, challenge, role answer and live fence |
| RunPinnedProfileBody/1 | Candidate, Oracle | Trusted runner · candidate, sealed profile and expected coverage |
| SubmitOwnerDispositionBody/1 | Basis, Decision | Session service · instance, revision, caller and operation |
| WorkflowCommand/1 | Action, Basis, ExpectedRevision, Instance, Operation | Session service · instance, revision, caller and operation |
| WorkflowResult/1 | Holds, NextActions, Receipt, Revision, Stage | Session service · instance, revision, caller and operation |

## Generated interactions

Verbatim from the checked target viewpoints.

### ArchitectReplyAndOwnerRevision

```mermaid
sequenceDiagram
    participant n_ExternalLeaderMcp as External Leader Mcp
    participant n_SessionCoordinator as Session Coordinator
    participant n_CanonicalEffectPublisher as Canonical Effect Publisher
    participant n_RunRepository as Run Repository
    participant n_HostActionGateway as Host Action Gateway
    participant n_ExternalSAD as External SAD
    participant n_ExternalOwnerCli as External Owner Cli
    participant n_ModelGateAdapter as Model Gate Adapter
    n_ExternalLeaderMcp->>n_SessionCoordinator: 1: Request Workflow Change (Workflow Commands)
    n_SessionCoordinator->>n_CanonicalEffectPublisher: 2: Apply Record Intent (Canonical Effects)
    n_CanonicalEffectPublisher-->>n_SessionCoordinator: 3: Records Committed (Canonical Effects) reply-to 2
    n_SessionCoordinator->>n_RunRepository: 4: Reserve Action (Action Reservations)
    n_RunRepository-->>n_SessionCoordinator: 5: Reservation Observed (Action Reservations) reply-to 4
    n_SessionCoordinator->>n_HostActionGateway: 6: Request Design Consultation (Architect Dialogue)
    n_HostActionGateway->>n_ExternalSAD: 7: Ask Bound Question (Architect Questions)
    n_ExternalSAD-->>n_HostActionGateway: 8: Architect Answer (Architect Questions) reply-to 7
    n_HostActionGateway-->>n_SessionCoordinator: 9: Consultation Observed (Architect Dialogue) reply-to 6
    n_SessionCoordinator->>n_CanonicalEffectPublisher: 10: Apply Record Intent (Canonical Effects)
    n_CanonicalEffectPublisher-->>n_SessionCoordinator: 11: Records Committed (Canonical Effects) reply-to 10
    n_SessionCoordinator-->>n_ExternalLeaderMcp: 12: Workflow Advanced (Workflow Commands) reply-to 1
    n_ExternalOwnerCli->>n_SessionCoordinator: 13: Submit Owner Disposition (Owner Decisions)
    n_SessionCoordinator->>n_CanonicalEffectPublisher: 14: Apply Record Intent (Canonical Effects)
    n_CanonicalEffectPublisher-->>n_SessionCoordinator: 15: Records Committed (Canonical Effects) reply-to 14
    n_SessionCoordinator-->>n_ExternalOwnerCli: 16: Disposition Observed (Owner Decisions) reply-to 13
    n_ExternalLeaderMcp->>n_SessionCoordinator: 17: Request Workflow Change (Workflow Commands)
    n_SessionCoordinator->>n_ModelGateAdapter: 18: Check Current Design Basis (Session Model Checks)
    n_ModelGateAdapter-->>n_SessionCoordinator: 19: Session Design Basis Checked (Session Model Checks) reply-to 18
    n_SessionCoordinator->>n_CanonicalEffectPublisher: 20: Apply Record Intent (Canonical Effects)
    n_CanonicalEffectPublisher-->>n_SessionCoordinator: 21: Records Committed (Canonical Effects) reply-to 20
    n_SessionCoordinator-->>n_ExternalLeaderMcp: 22: Workflow Advanced (Workflow Commands) reply-to 17
    n_ExternalOwnerCli->>n_SessionCoordinator: 23: Submit Owner Disposition (Owner Decisions)
    n_SessionCoordinator->>n_ModelGateAdapter: 24: Check Current Design Basis (Session Model Checks)
    n_ModelGateAdapter-->>n_SessionCoordinator: 25: Session Design Basis Checked (Session Model Checks) reply-to 24
    n_SessionCoordinator->>n_CanonicalEffectPublisher: 26: Apply Record Intent (Canonical Effects)
    n_CanonicalEffectPublisher-->>n_SessionCoordinator: 27: Records Committed (Canonical Effects) reply-to 26
    n_SessionCoordinator-->>n_ExternalOwnerCli: 28: Disposition Observed (Owner Decisions) reply-to 23
```

### OrientationBeforeWriteAccess

```mermaid
sequenceDiagram
    participant n_ExternalLeaderMcp as External Leader Mcp
    participant n_SessionCoordinator as Session Coordinator
    participant n_ModelGateAdapter as Model Gate Adapter
    participant n_SourceFactResolver as Source Fact Resolver
    participant n_StepProgramCompiler as Step Program Compiler
    participant n_RoleContextCompiler as Role Context Compiler
    participant n_CanonicalEffectPublisher as Canonical Effect Publisher
    participant n_RunRepository as Run Repository
    participant n_HostActionGateway as Host Action Gateway
    participant n_ExternalAssignedRole as External Assigned Role
    n_ExternalLeaderMcp->>n_SessionCoordinator: 1: Request Workflow Change (Workflow Commands)
    n_SessionCoordinator->>n_ModelGateAdapter: 2: Check Current Design Basis (Session Model Checks)
    n_ModelGateAdapter-->>n_SessionCoordinator: 3: Session Design Basis Checked (Session Model Checks) reply-to 2
    n_SessionCoordinator->>n_SourceFactResolver: 4: Resolve Endpoint Set (Source Queries)
    n_SourceFactResolver-->>n_SessionCoordinator: 5: Endpoint Facts Observed (Source Queries) reply-to 4
    n_SessionCoordinator->>n_StepProgramCompiler: 6: Project Selected Step (Program Queries)
    n_StepProgramCompiler-->>n_SessionCoordinator: 7: Program Inspected (Program Queries) reply-to 6
    n_SessionCoordinator->>n_RoleContextCompiler: 8: Project Agent Page (Role Queries)
    n_RoleContextCompiler-->>n_SessionCoordinator: 9: Agent Page Prepared (Role Queries) reply-to 8
    n_SessionCoordinator->>n_CanonicalEffectPublisher: 10: Apply Record Intent (Canonical Effects)
    n_CanonicalEffectPublisher-->>n_SessionCoordinator: 11: Records Committed (Canonical Effects) reply-to 10
    n_SessionCoordinator->>n_RunRepository: 12: Reserve Action (Action Reservations)
    n_RunRepository-->>n_SessionCoordinator: 13: Reservation Observed (Action Reservations) reply-to 12
    n_SessionCoordinator->>n_HostActionGateway: 14: Deliver Granted Page (Page Delivery)
    n_HostActionGateway->>n_ExternalAssignedRole: 15: Present Read Only Context (Role Orientation)
    n_ExternalAssignedRole-->>n_HostActionGateway: 16: Orientation Returned (Role Orientation) reply-to 15
    n_HostActionGateway-->>n_SessionCoordinator: 17: Delivery Observed (Page Delivery) reply-to 14
    n_SessionCoordinator->>n_CanonicalEffectPublisher: 18: Apply Record Intent (Canonical Effects)
    n_CanonicalEffectPublisher-->>n_SessionCoordinator: 19: Records Committed (Canonical Effects) reply-to 18
    n_SessionCoordinator->>n_HostActionGateway: 20: Activate Scoped Access (Write Gate)
    n_HostActionGateway-->>n_SessionCoordinator: 21: Access Observed (Write Gate) reply-to 20
    n_SessionCoordinator-->>n_ExternalLeaderMcp: 22: Workflow Advanced (Workflow Commands) reply-to 1
```

### ReconcileRunningAttempt

```mermaid
sequenceDiagram
    participant n_HostActionGateway as Host Action Gateway
    participant n_SessionCoordinator as Session Coordinator
    participant n_ExternalScheduler as External Scheduler
    n_HostActionGateway->>n_SessionCoordinator: 1: Report Turn Observation (Host Signals)
    n_SessionCoordinator-->>n_HostActionGateway: 2: Observation Recorded (Host Signals) reply-to 1
    n_ExternalScheduler->>n_SessionCoordinator: 3: Inspect Eligible Action (Scheduled Pass)
    n_SessionCoordinator->>n_HostActionGateway: 4: Observe Prior Attempt (Attempt Recovery)
    n_HostActionGateway-->>n_SessionCoordinator: 5: Attempt Reconciled (Attempt Recovery) reply-to 4
    n_SessionCoordinator-->>n_ExternalScheduler: 6: Pass Disposition (Scheduled Pass) reply-to 3
```

### RevokedAttemptReturnsLate

```mermaid
sequenceDiagram
    participant n_ExternalOwnerCli as External Owner Cli
    participant n_SessionCoordinator as Session Coordinator
    participant n_HostActionGateway as Host Action Gateway
    participant n_CanonicalEffectPublisher as Canonical Effect Publisher
    n_ExternalOwnerCli->>n_SessionCoordinator: 1: Request Workflow Change (Workflow Commands)
    n_SessionCoordinator->>n_HostActionGateway: 2: Fence Prior Access (Revocations)
    n_HostActionGateway-->>n_SessionCoordinator: 3: Revocation Observed (Revocations) reply-to 2
    n_SessionCoordinator->>n_CanonicalEffectPublisher: 4: Apply Record Intent (Canonical Effects)
    n_CanonicalEffectPublisher-->>n_SessionCoordinator: 5: Records Committed (Canonical Effects) reply-to 4
    n_SessionCoordinator-->>n_ExternalOwnerCli: 6: Workflow Blocked (Workflow Commands) reply-to 1
    n_HostActionGateway->>n_SessionCoordinator: 7: Report Turn Observation (Host Signals)
    n_SessionCoordinator-->>n_HostActionGateway: 8: Observation Recorded (Host Signals) reply-to 7
```

### VerifyFrozenCandidate

```mermaid
sequenceDiagram
    participant n_ExternalOwnerCli as External Owner Cli
    participant n_SessionCoordinator as Session Coordinator
    participant n_ModelGateAdapter as Model Gate Adapter
    participant n_TrustedProfileRunner as Trusted Profile Runner
    participant n_SourceFactResolver as Source Fact Resolver
    participant n_ConformanceEvaluator as Conformance Evaluator
    participant n_IndependentReviewer as Independent Reviewer
    participant n_CanonicalEffectPublisher as Canonical Effect Publisher
    n_ExternalOwnerCli->>n_SessionCoordinator: 1: Request Workflow Change (Workflow Commands)
    n_SessionCoordinator->>n_ModelGateAdapter: 2: Check Current Design Basis (Session Model Checks)
    n_ModelGateAdapter-->>n_SessionCoordinator: 3: Session Design Basis Checked (Session Model Checks) reply-to 2
    n_SessionCoordinator->>n_TrustedProfileRunner: 4: Run Pinned Profile (Trusted Checks)
    n_TrustedProfileRunner-->>n_SessionCoordinator: 5: Profile Report (Trusted Checks) reply-to 4
    n_SessionCoordinator->>n_SourceFactResolver: 6: Resolve Endpoint Set (Source Queries)
    n_SourceFactResolver-->>n_SessionCoordinator: 7: Endpoint Facts Observed (Source Queries) reply-to 6
    n_SessionCoordinator->>n_ConformanceEvaluator: 8: Check Bound Candidate (Candidate Checks)
    n_ConformanceEvaluator-->>n_SessionCoordinator: 9: Candidate Evaluated (Candidate Checks) reply-to 8
    n_SessionCoordinator->>n_IndependentReviewer: 10: Request Independent Review (Fresh Review)
    n_IndependentReviewer-->>n_SessionCoordinator: 11: Review Report (Fresh Review) reply-to 10
    n_SessionCoordinator->>n_CanonicalEffectPublisher: 12: Apply Record Intent (Canonical Effects)
    n_CanonicalEffectPublisher-->>n_SessionCoordinator: 13: Records Committed (Canonical Effects) reply-to 12
    n_SessionCoordinator-->>n_ExternalOwnerCli: 14: Workflow Advanced (Workflow Commands) reply-to 1
```

### PromotionInterruptedBeforeBoard

```mermaid
sequenceDiagram
    participant n_ExternalOwnerCli as External Owner Cli
    participant n_SessionCoordinator as Session Coordinator
    participant n_ModelGateAdapter as Model Gate Adapter
    participant n_CanonicalEffectPublisher as Canonical Effect Publisher
    participant n_ModelReleaseProvider as Model Release Provider
    n_ExternalOwnerCli->>n_SessionCoordinator: 1: Request Workflow Change (Workflow Commands)
    n_SessionCoordinator->>n_ModelGateAdapter: 2: Check Current Design Basis (Session Model Checks)
    n_ModelGateAdapter-->>n_SessionCoordinator: 3: Session Design Basis Checked (Session Model Checks) reply-to 2
    n_SessionCoordinator->>n_CanonicalEffectPublisher: 4: Apply Record Intent (Canonical Effects)
    n_CanonicalEffectPublisher-->>n_SessionCoordinator: 5: Records Committed (Canonical Effects) reply-to 4
    n_SessionCoordinator->>n_ModelGateAdapter: 6: Resolve Promotion (Promotion Checks)
    n_ModelGateAdapter->>n_ModelReleaseProvider: 7: Compare And Promote (Release Boundary)
    n_ModelReleaseProvider-->>n_ModelGateAdapter: 8: Promotion Result (Release Boundary) reply-to 7
    n_ModelGateAdapter-->>n_SessionCoordinator: 9: Promotion Observed (Promotion Checks) reply-to 6
    n_SessionCoordinator-->>n_ExternalOwnerCli: 10: Workflow Advanced (Workflow Commands) reply-to 1
    n_ExternalOwnerCli->>n_SessionCoordinator: 11: Request Workflow Change (Workflow Commands)
    n_SessionCoordinator->>n_ModelGateAdapter: 12: Resolve Promotion (Promotion Checks)
    n_ModelGateAdapter->>n_ModelReleaseProvider: 13: Inspect Promotion (Release Lookup)
    n_ModelReleaseProvider-->>n_ModelGateAdapter: 14: Release History (Release Lookup) reply-to 13
    n_ModelGateAdapter-->>n_SessionCoordinator: 15: Promotion Observed (Promotion Checks) reply-to 12
    n_SessionCoordinator->>n_CanonicalEffectPublisher: 16: Apply Record Intent (Canonical Effects)
    n_CanonicalEffectPublisher-->>n_SessionCoordinator: 17: Records Committed (Canonical Effects) reply-to 16
    n_SessionCoordinator-->>n_ExternalOwnerCli: 18: Workflow Advanced (Workflow Commands) reply-to 11
```

## Reproduction

At this checkpoint run from the repository root with the project SDL CLI
and gh sdp. Verify source digests first and use empty output directories.

```sh
area=SDP/SDL/ProjectGovernance/SDPTool/SessionWorkflow
out=$(mktemp -d)
sdl check "$area/PROPOSAL--ReviewedCompletion--e628/System.design"
sdl check "$area/WORK--SessionLifecycle/System.design"
sdl viewpoints "$area/PROPOSAL--ReviewedCompletion--e628/System.design" --format static --output "$out/before"
sdl viewpoints "$area/WORK--SessionLifecycle/System.design" --format static --output "$out/target"
gh sdp "$area" model create blueprint from proposal:ReviewedCompletion to work:SessionLifecycle --entry System.design --task SDP/Activities/Activity-0009--Complete-ProjectGovernance-from-owner-intent-to-verified-delivery/04-Design/Evidence/Revision/Task.json --output "$out/Blueprint" --json
```

For the negative comparison remove just the allowed fact in Control.json
from a temporary task copy. Keep its predicate and use a new output.

## Planning checks

Compared the 51 unique lead references with the original register and actual
plan headings. Verified the prior management and trace ledger prefixes,
unchanged descriptors, eleven creation snapshots, seven predecessor and
registration receipts, 33 registered keys and all 42 plan headings. Checked
seven planned boundaries and the 21 changed implementation milestones,
all 25 scenario outcomes and Session references, local links and anchors.
The fixture digest and order check is independent of the future compiler.
Activity validation, ProjectManagement validation (85 cards, 63 records,
930 events), Toolkit validation and clean WORK and proposal status passed.
No native runtime, production index, pilot or promotion trial was performed.
