# C04 evidence · Structural review only

[Design](Design.md) · [Task](Evidence/Task.json) · [Canonical model](../../../SDL/ProjectGovernance/SDPTool/SessionWorkflow/README.md)

**Historical checkpoint.** This comparison targets 00005 at 36773b9.
Use that checkout for the reproduction commands. The same source bytes
are preserved in [ReviewedCompletion](../../../SDL/ProjectGovernance/SDPTool/SessionWorkflow/PROPOSAL--ReviewedCompletion--e628/System.design).
The [revision comparison](Revision-evidence.md) now covers the live WORK.

## Comparison and lineage

- [before](../../../SDL/ProjectGovernance/SDPTool/SessionWorkflow/PROPOSAL--BeforeCompletion--8991/System.design) · [check](Evidence/before-check.json) · 36 diagrams · 100 manifest outputs verified.
- [target](../../../SDL/ProjectGovernance/SDPTool/SessionWorkflow/PROPOSAL--ReviewedCompletion--e628/System.design) · [check](Evidence/target-check.json) · 73 diagrams · 174 manifest outputs verified.
- [Blueprint manifest](Evidence/Blueprint-manifest.json) · 22 outputs verified.

Baseline `48877a3e-1175-4a45-9092-da157fd48991:00000` is a frozen proposal from
SessionLifecycle 00004 at `a274d9dad652a83d8f6c7847eaa18a91ded136fd14b4bb80e0d85c4bbc8610ba`.
The proposal freezes the earlier design. The [study](../02-Study/Baseline.md)
distinguishes observed software and the older partial NOW. No accepted
RELEASE exists in this model area.

TARGET is the next checkpoint on the same WORK lineage,
`29973936-d34d-4751-b15a-66c2d0f64a2b:00005`, source digest
`b4b3a440d1b4d32810b06db049a210567c52ac881eb284199cbb494887722879`. Continue the existing initial WORK because
the local profile starts a single WORK from initial state or a RELEASE.
The predecessor is recoverable in the same model history and as an independent
comparison snapshot. Re-evaluate any earlier approval against the new digest.

Blueprint `1ba183dc248a37bcc6fb044c931358b3ef593939f3d74e3c2697665595daf254` is preliminary.
It reports **141 added declarations and 529 added facts**. All 111 existing
declarations and 342 facts remain. The review task explicitly enumerates
the proposed additions from the authored delta and adds six structural rules.
All 676 structural obligations passed. This is a consistency check of the
proposal, with no independent grant or behavioral acceptance. The task
carries no code write paths. Five unknowns remain.

- BOTH · CODE_MAPPING · all assignments — No code mappings, complete runtime dependencies or behavioral evidence supplied.
- NOW · RUNTIME_PROVIDER · CanonicalProjectHistoryLibrary — structural dependency does not establish an available runtime provider.
- NOW · RUNTIME_PROVIDER · TrustedHostController — structural dependency does not establish an available runtime provider.
- TARGET · RUNTIME_PROVIDER · CanonicalProjectHistoryLibrary — structural dependency does not establish an available runtime provider.
- TARGET · RUNTIME_PROVIDER · TrustedHostController — structural dependency does not establish an available runtime provider.

The generated model adds four internal units and an external scheduled caller,
eight channels and thirteen scenarios. The controller still owns effects.
The SDL text carries named reference fields. Stage guards, role privileges,
time, cryptographic identity verification, live provider behavior, concurrency
and recovery require independent tests. A successful structural check cannot
close those cases.

## Generated comparison

The sequence diagrams below are embedded verbatim from validated SDL
viewpoints. The scenario narrative explains the expected guard outcome.

### OwnerReconcilesExistingAttempt

Prior design. The owner can reconcile a mapped attempt.

```mermaid
sequenceDiagram
    participant n_ExternalOwnerCli as External Owner Cli
    participant n_SessionCoordinator as Session Coordinator
    participant n_HostActionGateway as Host Action Gateway
    n_ExternalOwnerCli->>n_SessionCoordinator: 1: Request Workflow Change (Workflow Commands)
    n_SessionCoordinator->>n_HostActionGateway: 2: Request Host Continuation (Host Actions)
    n_HostActionGateway-->>n_SessionCoordinator: 3: Host Attempt Observed (Host Actions) reply-to 2
    n_SessionCoordinator-->>n_ExternalOwnerCli: 4: Workflow Advanced (Workflow Commands) reply-to 1
```

### DeliverScopedAssignment

Current grant and source facts precede role delivery. Require observed delivery before starting work.

```mermaid
sequenceDiagram
    participant n_ExternalLeaderMcp as External Leader Mcp
    participant n_SessionCoordinator as Session Coordinator
    participant n_ModelGateAdapter as Model Gate Adapter
    participant n_SourceFactResolver as Source Fact Resolver
    participant n_StepProgramCompiler as Step Program Compiler
    participant n_RoleContextCompiler as Role Context Compiler
    participant n_CanonicalEffectPublisher as Canonical Effect Publisher
    participant n_HostActionGateway as Host Action Gateway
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
    n_SessionCoordinator->>n_HostActionGateway: 12: Deliver Granted Page (Page Delivery)
    n_HostActionGateway-->>n_SessionCoordinator: 13: Delivery Observed (Page Delivery) reply-to 12
    n_SessionCoordinator-->>n_ExternalLeaderMcp: 14: Workflow Advanced (Workflow Commands) reply-to 1
```

### ForbiddenDirectCallRequiresRework

Structural failure with passing behavior must retain the failed candidate and block promotion.

```mermaid
sequenceDiagram
    participant n_ExternalOwnerCli as External Owner Cli
    participant n_SessionCoordinator as Session Coordinator
    participant n_SourceFactResolver as Source Fact Resolver
    participant n_ConformanceEvaluator as Conformance Evaluator
    participant n_CanonicalEffectPublisher as Canonical Effect Publisher
    n_ExternalOwnerCli->>n_SessionCoordinator: 1: Request Workflow Change (Workflow Commands)
    n_SessionCoordinator->>n_SourceFactResolver: 2: Resolve Endpoint Set (Source Queries)
    n_SourceFactResolver-->>n_SessionCoordinator: 3: Endpoint Facts Observed (Source Queries) reply-to 2
    n_SessionCoordinator->>n_ConformanceEvaluator: 4: Check Bound Candidate (Candidate Checks)
    n_ConformanceEvaluator-->>n_SessionCoordinator: 5: Candidate Evaluated (Candidate Checks) reply-to 4
    n_SessionCoordinator->>n_CanonicalEffectPublisher: 6: Apply Record Intent (Canonical Effects)
    n_CanonicalEffectPublisher-->>n_SessionCoordinator: 7: Records Committed (Canonical Effects) reply-to 6
    n_SessionCoordinator-->>n_ExternalOwnerCli: 8: Workflow Blocked (Workflow Commands) reply-to 1
```

### StaleApprovalPreventsDispatch

The old decision cannot authorize changed inputs.

```mermaid
sequenceDiagram
    participant n_ExternalLeaderMcp as External Leader Mcp
    participant n_SessionCoordinator as Session Coordinator
    participant n_ModelGateAdapter as Model Gate Adapter
    n_ExternalLeaderMcp->>n_SessionCoordinator: 1: Request Workflow Change (Workflow Commands)
    n_SessionCoordinator->>n_ModelGateAdapter: 2: Check Current Design Basis (Session Model Checks)
    n_ModelGateAdapter-->>n_SessionCoordinator: 3: Session Design Basis Checked (Session Model Checks) reply-to 2
    n_SessionCoordinator-->>n_ExternalLeaderMcp: 4: Workflow Blocked (Workflow Commands) reply-to 1
```

### OwnerRejectsProposedDesign

Preserve the negative decision without triggering an implementation.

```mermaid
sequenceDiagram
    participant n_ExternalOwnerCli as External Owner Cli
    participant n_SessionCoordinator as Session Coordinator
    participant n_ModelGateAdapter as Model Gate Adapter
    participant n_CanonicalEffectPublisher as Canonical Effect Publisher
    n_ExternalOwnerCli->>n_SessionCoordinator: 1: Request Workflow Change (Workflow Commands)
    n_SessionCoordinator->>n_ModelGateAdapter: 2: Check Current Design Basis (Session Model Checks)
    n_ModelGateAdapter-->>n_SessionCoordinator: 3: Session Design Basis Checked (Session Model Checks) reply-to 2
    n_SessionCoordinator->>n_CanonicalEffectPublisher: 4: Apply Record Intent (Canonical Effects)
    n_CanonicalEffectPublisher-->>n_SessionCoordinator: 5: Records Committed (Canonical Effects) reply-to 4
    n_SessionCoordinator-->>n_ExternalOwnerCli: 6: Workflow Blocked (Workflow Commands) reply-to 1
```

### SchedulerFindsUnknownAttempt

Uncertain liveness returns a blocker. Never retry from elapsed time alone.

```mermaid
sequenceDiagram
    participant n_ExternalScheduler as External Scheduler
    participant n_SessionCoordinator as Session Coordinator
    participant n_HostActionGateway as Host Action Gateway
    n_ExternalScheduler->>n_SessionCoordinator: 1: Inspect Eligible Action (Scheduled Pass)
    n_SessionCoordinator->>n_HostActionGateway: 2: Observe Prior Attempt (Attempt Recovery)
    n_HostActionGateway-->>n_SessionCoordinator: 3: Attempt Reconciled (Attempt Recovery) reply-to 2
    n_SessionCoordinator-->>n_ExternalScheduler: 4: Pass Disposition (Scheduled Pass) reply-to 1
```

## Reproduction

Run from the repository root using the project SDL CLI and gh sdp 2.4.0.
Use an empty destination for each generation. The recorded WORK pins apply
only at this checkpoint.

```sh
area=SDP/SDL/ProjectGovernance/SDPTool/SessionWorkflow
sdl check "$area/PROPOSAL--BeforeCompletion--8991/System.design"
sdl check "$area/WORK--SessionLifecycle/System.design"
out=$(mktemp -d)
sdl viewpoints "$area/PROPOSAL--BeforeCompletion--8991/System.design" --format static --output "$out/before"
sdl viewpoints "$area/WORK--SessionLifecycle/System.design" --format static --output "$out/target"
gh sdp "$area" model create blueprint from proposal:BeforeCompletion to work:SessionLifecycle --entry System.design --task SDP/Activities/Activity-0009--Complete-ProjectGovernance-from-owner-intent-to-verified-delivery/04-Design/Evidence/Task.json --output "$out/Blueprint" --json
```

Review package folders Generated/before, Generated/target and Generated/Blueprint
hold the complete outputs. The recorded task and identities allow regeneration.
